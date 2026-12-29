//go:build !arm64 && !amd64

package p184
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p183"
"math"
"unsafe"
)
func Fn650(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,I,J,K,d,L,r,N,s,b,j,g,O,P,k,t int32
var Q,R,S,T,U,V,W,X,Y,u,Z,aa,ab,l,v,w int32
var x,ac,ad,y,e,h,ae,af,z,ag,f,c,n,i,ah,ai int32
var o,A,aj,ak,al,am,an,ao,ap,aq,ar,B,as,at,au,p int32
var av,C,D,aw,E,F,ax,ay,G,az,H int32
q=0
I=m.G0
J=m.G4
if I-J<65536{goto n
}
K=m.G0
d=K-16
m.G0=d
*_i32(a,uint32(l1))= -2
L=int32(*_u8(a,uint32(l0)))
r=(L+119)&255
if uint32(r)<=6{goto o
}
s=q
p:b=s+l0+3
b:j=int32(*_u8(a,uint32(b)))
switch j-4{case 0,1,165,166:goto f
default:case 114,141,142,143,144,145,146:goto f
case 115:goto q
case 124,125,126,128:goto r
case 135,140:goto s
case 150,152,154,156,158:goto t
case 163:goto u
}
g:l=int32(*_u8(a,uint32(b)))
switch l-29{case 0,6,7,14:x=b
goto h
case 1,19,20,27:v=b
goto i
default:case 12:goto v
case 25:goto w
case 98,102,104,105,106,107,108,109,113,114:goto x
}
a:H=0
y:m.G0=d+16
return H
n:base.Wasm_trap_unreachable()
for{}
d:ae=int32(*_u8(a,uint32(l0)+2))
af=int32(*_u8(a,uint32(l0)+1))
z=ae+(l0+af<<8)
ag=int32(*_u8(a,uint32(z)))
if ag==120{goto z
}
A: *_i32(a,uint32(l1))=h
H=e
goto y
x:ad=Fn650(m,b,d+12,l2+(base.B2i32(l==127)|base.B2i32(l==131)))
a=m.M
y= *_i32(a,uint32(d)+12)
if 4294967293<uint32(y){goto a
}
e=ad
h=y
goto d
h:if l2==0{goto a
}
ac=int32(*_u8(a,uint32(x)+1))
e=ac
h=q
goto d
v:x=b+2
goto h
i:if l2==0{goto a
}
w=int32(*_i8(a,uint32(v)+1))
if w<0{goto a
}
e=w
h=1
goto d
w:v=b+2
goto i
o:N=int32(*_u8(a,uint32(r)+uint32(_consts[0])))
s=N
goto p
t:aa=int32(*_u8(a,uint32(j)+uint32(_consts[1])))
ab=int32(*_u8(a,uint32(b)+1))
b=aa+(b+ab)
goto b
s:W=int32(*_u8(a,uint32(b)+3))
if W!=149{goto g
}
X=int32(*_u8(a,uint32(b)+2))
Y=int32(*_u8(a,uint32(b)+1))
u=X+(b+Y<<8)
Z=int32(*_u8(a,uint32(u)))
if Z!=121{goto g
}
b=u+3
goto b
u:U=int32(*_u8(a,uint32(b)+3))
V=int32(*_u8(a,uint32(b)+2))
b=U+(b+V<<8)+4
goto b
q:S=int32(*_u8(a,uint32(b)+6))
T=int32(*_u8(a,uint32(b)+5))
b=S+(b+T<<8)
goto b
f:R=int32(*_u8(a,uint32(j)+uint32(_consts[1])))
b=b+R
goto b
r:g=b
B:O=int32(*_u8(a,uint32(g)+2))
P=int32(*_u8(a,uint32(g)+1))
k=O+(g+P<<8)
t=int32(*_u8(a,uint32(k)))
if t==120{g=k
goto B
}
Q=int32(*_u8(a,uint32(t)+uint32(_consts[1])))
b=k+Q
goto b
z:f=z
C:c=f+3
c:n=int32(*_u8(a,uint32(c)))
switch n-4{case 0,1,165,166:goto j
default:case 114,141,142,143,144,145,146:goto j
case 115:goto D
case 124,125,126,128:goto E
case 135,140:goto F
case 150,152,154,156,158:goto G
case 163:goto H
}
k:p=int32(*_u8(a,uint32(c)))
switch p-29{case 0,6,7,14:D=c
goto l
case 1,19,20,27:E=c
goto m
default:goto a
case 12:goto I
case 25:goto J
case 98,102,104,105,106,107,108,109,113,114:goto K
}
L:goto A
e:ax=int32(*_u8(a,uint32(f)+2))
ay=int32(*_u8(a,uint32(f)+1))
G=ax+(f+ay<<8)
az=int32(*_u8(a,uint32(G)))
if az==120{f=G
goto C
}
goto L
m:if l2==0{goto a
}
F=int32(*_i8(a,uint32(E)+1))
if F<0{goto a
}
if e!=F&255{goto a
}
goto e
J:E=c+2
goto m
l:if l2==0{goto a
}
aw=int32(*_u8(a,uint32(D)+1))
if e!=aw{goto a
}
goto e
I:D=c+2
goto l
K:av=Fn650(m,c,d+12,l2+(base.B2i32(p==127)|base.B2i32(p==131)))
a=m.M
C= *_i32(a,uint32(d)+12)
if 4294967293<uint32(C){goto a
}
if av!=e{goto a
}
if C==h{goto e
}
goto a
G:at=int32(*_u8(a,uint32(n)+uint32(_consts[1])))
au=int32(*_u8(a,uint32(c)+1))
c=at+(c+au)
goto c
F:ap=int32(*_u8(a,uint32(c)+3))
if ap!=149{goto k
}
aq=int32(*_u8(a,uint32(c)+2))
ar=int32(*_u8(a,uint32(c)+1))
B=aq+(c+ar<<8)
as=int32(*_u8(a,uint32(B)))
if as!=121{goto k
}
c=B+3
goto c
H:an=int32(*_u8(a,uint32(c)+3))
ao=int32(*_u8(a,uint32(c)+2))
c=an+(c+ao<<8)+4
goto c
D:al=int32(*_u8(a,uint32(c)+6))
am=int32(*_u8(a,uint32(c)+5))
c=al+(c+am<<8)
goto c
j:ak=int32(*_u8(a,uint32(n)+uint32(_consts[1])))
c=c+ak
goto c
E:i=c
M:ah=int32(*_u8(a,uint32(i)+2))
ai=int32(*_u8(a,uint32(i)+1))
o=ah+(i+ai<<8)
A=int32(*_u8(a,uint32(o)))
if A==120{i=o
goto M
}
aj=int32(*_u8(a,uint32(A)+uint32(_consts[1])))
c=o+aj
goto c
}
func Fn861(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var o,H,p,I,J,b,j,K,L,N,O,q,P,r,s,g int32
var Q,R,S,T,t,u,v,w,U,x,f,V,y,z,W int32
var e,X,Y,A,c,Z,aa,ab,B,ac,C,ad,k,ae,af,h int64
var D,i,ag,E,F,ah,l,G,d,n int64
if l2==2{goto d
}
e= -1
J= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(J))
if b==0{d=e
goto a
}
j= *_i32(a,uint32(b)+16)
if base.B2i32(j!=31153)&base.B2i32(j!=7247)!=0{d=e
goto a
}
K= *_i32(a,uint32(b)+104)
switch K+5{case 0,5:goto e
default:d=e
}
a:n=d
f:if n<0{goto g
}
*_i64(a,uint32(l3))=n
return 0
d:o= *_i32(a,uint32(l0)+116)
if o!=0{goto h
}
p=0
i:Fn11192(m,0,p,8,2,1,6,9030282,0)
a=m.M
I=m.ExcPending
if I!=0{goto j
}
return-1
h:H= *_i32(a,uint32(o)+20)
p=H
goto i
j:return 0
e:if 1<uint32(l2){d=e
goto a
}
if l2==0{goto k
}
L= *_i32(a,uint32(b)+76)
if L==0{goto l
}
A=0
m: *_i64(a,uint32(b)+96)=0
c=l1+A
n:if j==7247{goto o
}
if c<0{d=e
goto a
}
F=c
p:ah= *_i64(a,uint32(b)+8)
l=F
G=ah
q: *_i64(a,uint32(b)+96)=l
d=l+G
goto a
k:X= *_i64(a,uint32(b)+8)
c=l1-X
goto n
l:Y= *_i64(a,uint32(b)+96)
A=Y
goto m
o:N= *_i32(a,uint32(b)+52)
if N!=1{goto c
}
Z= *_i64(a,uint32(b)+8)
if Z+c<0{goto c
}
O= *_i32(a,uint32(b)+20)
aa=int64(*_u32(a,uint32(b)))
ab=Fn14067(m,O,c-aa,1)
a=m.M
if ab== -1{d=e
goto a
}
B=0
*_i64(a,uint32(b)+96)=B
*_i64(a,uint32(b)+72)=B
*_i32(a,uint32(b))=0
q= *_i32(a,uint32(b)+108)
if q!=0{goto r
}
s:r=0
*_i32(a,uint32(b)+116)=r
*_i32(a,uint32(b)+104)=r
ac= *_i64(a,uint32(b)+8)
C=ac+c
*_i64(a,uint32(b)+8)=C
n=C
goto f
c:if c<0{goto t
}
h=c
u:y= *_i32(a,uint32(b))
D=base.I64_extend_i32_u(y)
if uint64(h)<uint64(D){goto v
}
i=D
w:ag= *_i64(a,uint32(b)+8)
E=i+ag
*_i64(a,uint32(b)+8)=E
z=base.I32_wrap_i64(i)
*_i32(a,uint32(b))=y-z
W= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=W+z
l=h-i
G=E
goto q
r:P= *_i32(a,uint32(b)+104)
if P!= -4{goto x
}
y: *_i32(a,uint32(b)+108)=0
goto s
x:Fn38023(m,q)
a=m.M
goto y
t:ad= *_i64(a,uint32(b)+8)
k=ad+c
if k<0{d=e
goto a
}
s=0
g= -1
if b==s{f=g
goto b
}
Q= *_i32(a,uint32(b)+16)
if Q!=7247{f=g
goto b
}
R= *_i32(a,uint32(b)+104)
switch R+5{case 0,5:goto z
default:f=g
}
b:if f== -1{d=e
goto a
}
V= *_i32(a,uint32(b)+16)
if V!=7247{F=k
goto p
}
h=k
goto u
z:S= *_i32(a,uint32(b)+20)
ae= *_i64(a,uint32(b)+64)
af=Fn14067(m,S,ae,0)
a=m.M
if af== -1{f=g
goto b
}
*_i32(a,uint32(b))=0
T= *_i32(a,uint32(b)+16)
if T==7247{goto A
}
t=s
u=88
B: *_i32(a,uint32(u+b))=t
*_i64(a,uint32(b)+96)=0
v=0
*_i32(a,uint32(b)+56)=v
w= *_i32(a,uint32(b)+108)
if w!=0{goto C
}
D:x=0
*_i32(a,uint32(b)+116)=x
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+104)=x
f=v
goto b
A: *_i32(a,uint32(b)+52)=0
*_i64(a,uint32(b)+72)=0
t= -1
u=48
goto B
C:U= *_i32(a,uint32(b)+104)
if U!= -4{goto E
}
F: *_i32(a,uint32(b)+108)=0
goto D
E:Fn38023(m,w)
a=m.M
goto F
v:i=h
goto w
g:return-1
}
func Fn1185(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,e,ab,y,ac,f,ad,g,d,ae,af,h,ag,z,ah,l int32
var n,A,B,C,i,D,j,E,ai,o,aj,p,ak,al,am,F int32
var an,ao,ap,aq,b,G,ar,c,as,at,au,av,H,I,aw,ax int32
var q,r,ay,J,K,L,N,s,t,az,O,P,u,Q,R,S int32
var aA,v,aB,w,aC,T,U,aD,aE,aF,aG,aH,aI,V,aJ,aK int32
var aL,W,X,x,k,aM,aN,aO,aP int32
var Y,aQ,Z int64
aa=m.G0
e=aa-16
m.G0=e
ab= *_i32(a,uint32(l0)+28)
if ab!=2{goto n
}
g=l0+48
d= *(*int32)(unsafe.Add(a,_consts[2]))
ae=int32(*_u8(a,uint32(l0)+56))
if ae==8{goto o
}
o=d
p:if o!=0{goto q
}
Fn11503(m,9,1,0,18,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:m.G0=e+16
return
n:y=2
Fn11502(m,y,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
ad=m.ExcPending
if ad==0{goto c
}
a:return
i:aq= *_i32(a,uint32(g))
b= *_i32(a,uint32(aq-504))
G=base.I32_wrap_i64(Z)
ar=m.G0
c=ar-16
m.G0=c
*_i32(a,uint32(c)+4)=0
as=Fn24343(m,c+8,b,5,c+4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if b==0{goto b
}
if as==0{goto b
}
au= *_i32(a,uint32(b)+16)
if au!=0{goto r
}
W=43
s: *_i32(a,uint32(c)+4)=W
b:X=c+8
x=int32(*_u16(a,uint32(X)+4))
if x==0{goto d
}
k= *_i32(a,uint32(X))
if k==0{goto d
}
aM= *_i32(a,uint32(k))
if aM!= -1059136595{goto d
}
aN=int32(*_u16(a,uint32(k)+24))
if uint32(aN)<uint32(x){goto d
}
aO=x-1
*_u16(a,uint32(k)+24)=uint16(aO)
d:aP= *_i32(a,uint32(c)+4)
m.G0=c+16
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(aP)
goto c
t:aQ= *_i64(a,uint32(e)+8)
Z=aQ
goto i
q:ao= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,ao+20,0,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
f:p=l0- -64
ak=int32(*_u8(a,uint32(l0)+72))
if ak==4{goto u
}
al=Fn11526(m,p,e+8,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto t
}
F=0
Fn11503(m,9,2,F,F,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
o:if d==0{goto f
}
af= *_i32(a,uint32(g))
h= *_i32(a,uint32(af)+16)
if h==d{goto f
}
ag=int32(*_u8(a,uint32(d)+16))
if ag&1!=0{goto v
}
C=h
w:i= *_i32(a,uint32(C)+8)
D=base.B2i32(i==d)
if i==d{j=D
goto g
}
if i!=0{C=i
goto w
}
j=D
g:E=j
x:if E!=0{goto f
}
ai= *(*int32)(unsafe.Add(a,_consts[2]))
o=ai
goto p
v:z= *_i32(a,uint32(h)+312)
if z==0{goto y
}
ah= *_i32(a,uint32(h)+328)
l=ah
n=z-1
z:A= *_i32(a,uint32(l))
B=base.B2i32(A==d)
if A==d{j=B
goto g
}
if n!=0{l=l+4
n=n-1
goto z
}
j=B
goto g
y:E=0
goto x
u:Y= *_i64(a,uint32(p))
*_i64(a,uint32(e)+8)=Y
Z=Y
goto i
r:av=Fn24960(m,b+1256)
a=m.M
H=G&4
I=Fn24960(m,b+1152)
a=m.M
if int32(uint32(H)>>2)==I{goto A
}
B:q= *_i32(a,uint32(c)+4)
r=Fn25149(m,b,base.B2i32(H!=0))
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if q!=0{goto C
}
J=0
D:if J!=0{goto j
}
if r==81{goto j
}
if r!=0{K=r
goto E
}
j:K=q
E: *_i32(a,uint32(c)+4)=K
L=1
F:N=G&1
if N!=av{goto G
}
u=L
H:Q=int32(*_u8(a,uint32(b)+199))
R=Q&1
if Q&2==0{goto I
}
S=1152
if R==0{v=S
goto h
}
aA=int32(*_u8(a,uint32(b+1256)+72))
if aA&1!=0{v=S
goto h
}
w=0
k:if w!=0{goto e
}
*_i64(a,uint32(b)+1584)=0
aC= *_i32(a,uint32(b)+20)
if aC==0{goto e
}
T= *_i32(a,uint32(b)+20)
if T==0{goto l
}
U= *_i32(a,uint32(b)+4)
if U== -1{goto l
}
Fn25155(m,T+48,U)
a=m.M
l:if u==0{goto b
}
aD= *_i32(a,uint32(b)+20)
aE=Fn24742(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto e
}
aG= *_i32(a,uint32(c)+4)
if aG!=0{goto e
}
*_i32(a,uint32(c)+4)=42
e:aH= *_i32(a,uint32(c)+4)
if aH|(u^1)!=0{goto b
}
aI=int32(*_u8(a,uint32(b)+2165))
if aI&8!=0{goto b
}
V= *_i32(a,uint32(b)+20)
if V==0{goto b
}
aJ=Fn24775(m,V,b,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto b
}
aL= *_i32(a,uint32(c)+4)
if aL!=0{goto b
}
W=42
goto s
A:aw=Fn25039(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==I{L=0
goto F
}
goto B
C:J=base.B2i32(q!=81)
goto D
G:s= *_i32(a,uint32(c)+4)
t=Fn25150(m,b,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if s!=0{goto J
}
O=0
K:if O!=0{goto m
}
if t==81{goto m
}
if t!=0{P=t
goto L
}
m:P=s
L: *_i32(a,uint32(c)+4)=P
u=1
goto H
J:O=base.B2i32(s!=81)
goto K
h:aB=int32(*_u8(a,uint32(b+v)+72))
w=aB&1
goto k
I:if R!=0{v=1256
goto h
}
w=0
goto k
}
func Fn1432(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,D,E,F,b,e,G,H,I,J,r,s,t,u,v,K int32
var L,N,j,O,P,Q,R,g,d,w,S,k,T,l,U,x int32
var V,y,W,z,X,h,i,n,Y,Z,A,aa,ab,ac,o,c int32
var ad,B,ae,af,ag,C,p,ah,q,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av int32
f=0
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
b=F-80
m.G0=b
e=0
*_i32(a,uint32(b)+76)=e
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=e
*_i32(a,uint32(b)+60)=e
*_i32(a,uint32(b)+56)=e
G= *_i32(a,uint32(l0)+28)
H= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b+36))=H
*_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b+32))=b+76
*_i32(a,uint32(b)+28)=b+68
*_i32(a,uint32(b)+24)=b+60
*_i32(a,uint32(b)+20)=b+72
*_i32(a,uint32(b)+16)=b- -64
I=Fn11538(m,G,9602956,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto b
}
r=0
s= *_i32(a,uint32(b)+76)
if s==r{g=r
d=f
goto c
}
t= *_i32(a,uint32(s))
u=t-16
v= *_i32(a,uint32(u))
if v==0{goto g
}
j= *_i32(a,uint32(v))
O= *_i32(a,uint32(j)+4)
if O==10{goto h
}
Q= *_i32(a,uint32(j)+32)
if Q==0{g=u
d=j
goto c
}
Fn1428(m,4,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+80
return
f:base.Wasm_trap_unreachable()
for{}
a:return
c:w= *_i32(a,uint32(b)+68)
if w==0{o=f
goto d
}
S= *_i32(a,uint32(b)+60)
k=Fn1779(m,S,b+52,b+56,1,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l= *_i32(a,uint32(b)+56)
if k!=0{h=k
i=l
n=f
goto e
}
U= *_i32(a,uint32(b)+72)
if U==0{h=k
i=l
n=f
goto e
}
x=0
V= *_i32(a,uint32(b)+64)
y=Fn15353(m,x,V,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if y!=0{goto i
}
z=14
j:X= *_i32(a,uint32(b)+56)
h=z
i=X
n=y
e:if i!=0{goto k
}
l:if h==0{o=n
goto d
}
A= *_i32(a,uint32(b)+52)
if A!=0{goto m
}
n:Fn1428(m,h,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
g:K= *_i32(a,uint32(t)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b))=L
Fn13876(m,0,9202913,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:Fn11511(m,3,8521947,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
d:c=Fn15365(m,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c==0{goto o
}
if d!=0{goto p
}
q:C= *_i32(a,uint32(b)+52)
if C!=0{goto r
}
s:Fn1735(m,c,l1,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if g==0{goto b
}
as= *_i32(a,uint32(c))
at= *_i32(a,uint32(as)+8)
au= *_i32(a,uint32(at)+4)
*_i32(a,uint32(g)+4)=au
Fn445(m,g,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
i:z=x
goto j
k:Y= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[Y].(func(*base.Module,int32))(m,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto l
m:aa= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aa].(func(*base.Module,int32))(m,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto n
o:B= *_i32(a,uint32(b)+52)
if B!=0{goto t
}
u:Fn1428(m,11,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
t:ae= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[ae].(func(*base.Module,int32))(m,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto u
p: *_i32(a,uint32(d)+32)=c
*_i32(a,uint32(d)+20)=c
*_i32(a,uint32(c)+44)=d
*_i32(a,uint32(c)+16)=d
*_i32(a,uint32(c)+12)=d
goto q
r:p=Fn15378(m,c,o,C,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if p==0{goto v
}
*_i32(a,uint32(p)+48)=o
Fn15419(m,c,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+52)
ap= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[ap].(func(*base.Module,int32))(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto s
v:if d!=0{goto w
}
x:Fn15366(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+52)
ak= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[ak].(func(*base.Module,int32))(m,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn1428(m,11,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
w:q=0
*_i32(a,uint32(d)+32)=q
*_i32(a,uint32(d)+20)=q
*_i32(a,uint32(c)+44)=q
*_i64(a,uint32(c)+12)=0
goto x
}
func Fn1928(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var A,e,B,l,C,D,E,b,F,G,H,I,J,c,K,L int32
var N,O,P,n,d,Q,R,S,o,T,p,q,U,r,V int32
var f,W,X,i,s,g,Y,Z,aa,t,u,ab,v,ac,ad,w int64
var j,ae,af,h,ag,x,ah,y,ai,aj,z,k,ak int64
A=m.G0
e=A-16
m.G0=e
f= *_i64(a,uint32(l0)+32)
if base.B2i32(l1<f)&base.B2i32(0<=l1)==0{goto f
}
if l1==0{goto g
}
aa= *_i64(a,uint32(l0)+8)
t=1
u=aa-t
if f-t==l1{goto h
}
P= *_i32(a,uint32(l0))
af= *_i64(a,uint32(l0)+16)
h=u&(af+l1)
n=base.I32_wrap_i64(h)
d=P+n<<4
if l2!=0{goto i
}
R=int32(*_u8(a,uint32(d)+8))
if R==0{goto c
}
Fn13803(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(d)+8)=0
c:x= *_i64(a,uint32(l0)+24)
if h<x{goto j
}
y= *_i64(a,uint32(l0)+16)
q=base.I32_wrap_i64(h-y)<<4
if q!=0{goto k
}
l:ai= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=ai+1
m:aj= *_i64(a,uint32(l0)+32)
z=aj-1
*_i64(a,uint32(l0)+32)=z
k= *_i64(a,uint32(l0)+8)
ak=base.I64_div_s(k,int64(4))
if k<16{goto a
}
if ak<z{goto a
}
Fn1925(m,l0,int64(uint64(k)>>1))
a=m.M
V=m.ExcPending
if V!=0{goto b
}
a:m.G0=e+16
return
f: *_i64(a,uint32(e))=l1
*_i64(a,uint32(e)+8)=f-1
B= *(*int32)(unsafe.Add(a,_consts[5]))
if f==0{goto n
}
l=9012659
o:Fn1920(m,B,l,e)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
n:l=9012897
goto o
b:return
g:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l0)+16)
b=D+E<<4
if l2!=0{goto p
}
G=int32(*_u8(a,uint32(b)+8))
if G==0{goto d
}
Fn13803(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(b)+8)=0
d:X= *_i64(a,uint32(l0)+32)
i=1
s=X-i
*_i64(a,uint32(l0)+32)=s
g= *_i64(a,uint32(l0)+8)
Y= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=(g-i)&(Y+i)
Z=base.I64_div_s(g,int64(4))
if g<16{goto a
}
if Z<s{goto a
}
Fn1925(m,l0,int64(uint64(g)>>1))
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto a
p:W= *_i64(a,uint32(b))
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2)+8)=F
*_i64(a,uint32(l2))=W
*_i32(a,uint32(b)+8)=0
goto d
h:ab= *_i64(a,uint32(l0)+24)
v=u&(ab-1)
*_i64(a,uint32(l0)+24)=v
J= *_i32(a,uint32(l0))
c=J+base.I32_wrap_i64(v)<<4
if l2!=0{goto q
}
L=int32(*_u8(a,uint32(c)+8))
if L==0{goto e
}
Fn13803(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(c)+8)=0
e:ad= *_i64(a,uint32(l0)+32)
w=ad-1
*_i64(a,uint32(l0)+32)=w
j= *_i64(a,uint32(l0)+8)
ae=base.I64_div_s(j,int64(4))
if j<16{goto a
}
if ae<w{goto a
}
Fn1925(m,l0,int64(uint64(j)>>1))
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
q:ac= *_i64(a,uint32(c))
K= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+8)=K
*_i64(a,uint32(l2))=ac
*_i32(a,uint32(c)+8)=0
goto e
i:ag= *_i64(a,uint32(d))
Q= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l2)+8)=Q
*_i64(a,uint32(l2))=ag
*_i32(a,uint32(d)+8)=0
goto c
j:o=base.I32_wrap_i64(x-h)<<4
if o!=0{goto r
}
s:ah= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=ah-1
goto m
r:T= *_i32(a,uint32(l0))
p=T+n<<4
base.MemoryCopy(m,p,p+16,o)
goto s
k:U= *_i32(a,uint32(l0))
r=U+base.I32_wrap_i64(y)<<4
base.MemoryCopy(m,r+16,r,q)
goto l
}
func Fn2797(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,bO,b,af,bP,D,p,bQ,bR,bS,ag,ah,bT,ai,aj,bU int32
var bV,bW,ak,c,bX,T,q,bY,bZ,b0,al,am,b1,an,ao,b2 int32
var b3,b4,ap,d,b5,U,b6,aq,b7,b8,r,s,t,ar,b9,E int32
var ca,e,F,as,cb,cc,cd,l,ce,cf,u,cg,V,ch,at,G int32
var W,ci,au,cj,ck,av,H,aw,cl,v,w,ax,cm,X,ay,az int32
var cn,aA,co,aB,aC,aD,I,aE,J,aF,aG,aH,aI,aJ,aK,f int32
var g,aL,aM,aN,aO,aP,aQ,aR,aS,cp,cq,cr,n,cs,ct,x int32
var cu,Y,cv,aT,K,Z,cw,aU,cx,cy,aV,L,aW,cz,y,z int32
var aX,cA,aa,aY,aZ,cB,a0,cC,a1,a2,a3,N,a4,O,a5,a6 int32
var a7,a8,a9,ba,h,i,bb,bc,bd,be,bf,bg,bh,bi,cD,cE int32
var cF,o,cG,cH,A,cI,ab,cJ,bj,P,ac,cK,bk,cL,cM,bl int32
var Q,bm,cN,B,C,bn,cO,ad,bo,bp,cP,bq,cQ,br,bs,bt int32
var R,bu,S,bv,bw,bx,by,bz,bA,j,k,bB,bC,bD,bE,bF int32
var bG,bH,bI,cR,cS,cT,cU int32
var cV,bJ,bK,bL,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,bM,c6 int64
var c7,c8,c9,da,db,dc,dd,de,df,bN,dg,dh,di,dj,dk,dl int64
var dm,dn,do,dp int64
ae=0
bO=m.G0
b=bO-48
m.G0=b
*_i64(a,uint32(b)+32)=0
af= *_i32(a,uint32(l0)+28)
if af&-2!=2{goto m
}
D=1
p=l0+48
bQ=Fn2785(m,p,b+44,D,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto n
}
T=2
q=l0- -64
bY=Fn2785(m,q,b+40,T,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY==0{goto o
}
if af==2{goto f
}
U=l0+80
b6=int32(*_u8(a,uint32(l0)+88))
if b6==4{goto p
}
aq=3
b7=Fn11526(m,U,b+32,aq)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto f
}
r=U
s=9
t=aq
d:ar=0
Fn11503(m,s,t,ar,ar,r)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
e:m.G0=b+48
return
f:E= *_i32(a,uint32(b)+40)
bJ=0
ca=m.G0
e=ca-32
m.G0=e
*_i64(a,uint32(e)+8)=3
F=base.I32_wrap_i64(bJ)&268435455
*_i32(a,uint32(e)+20)=F
*_i32(a,uint32(e)+24)=F
*_u32(a,uint32(e)+28)=uint32(bJ)
if F!=0{goto q
}
as=base.B2i32(F!=0)
r: *_i32(a,uint32(e)+4)=as
*_i32(a,uint32(e)+16)=e+20
cb=Fn31598(m,E,e+4)
a=m.M
m.G0=e+32
if cb==0{goto s
}
bK= *_i64(a,uint32(b)+32)
if uint64(bK)<=2{goto t
}
Fn11511(m,3,9285142,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto e
m:Fn11502(m,2,3)
a=m.M
bP=m.ExcPending
if bP==0{r=ae
s=1
t=ae
goto d
}
a:return
n:bS= *(*int32)(unsafe.Add(a,_consts[6]))
if bS!=0{goto u
}
ag=int32(*_u8(a,uint32(p)+8))
if ag==10{goto v
}
ai=p
aj=ag
w:switch aj&255-2{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
case 6:goto D
case 7:goto E
case 8,9,13,15:goto F
case 10:goto G
case 11:goto H
case 12:goto I
case 14:goto J
case 16:goto K
case 17:goto L
default:ak=8793884
}
M:c=ak
b: *_i32(a,uint32(b)+16)=c
Fn11510(m,1,8752155,b+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
r=p
s=D
t=1
goto d
u:r=p
s=D
t=1
goto d
K:ak=8787396
goto M
y:c=8879606
goto b
x:c=8905609
goto b
F:base.Wasm_trap_unreachable()
for{}
L:c=8524527
goto b
J:c=9023364
goto b
I:c=9017202
goto b
C:c=8423666
goto b
H:c=8952703
goto b
G:c=8952984
goto b
E:c=8987399
goto b
B:c=8850815
goto b
A:c=8524692
goto b
z:c=8482294
goto b
D:bU= *_i32(a,uint32(ai))
bV= *_i32(a,uint32(bU)+16)
bW= *_i32(a,uint32(bV)+4)
c=bW+20
goto b
v:ah= *_i32(a,uint32(p))
bT=int32(*_u8(a,uint32(ah)+16))
ai=ah+8
aj=bT
goto w
o:b0= *(*int32)(unsafe.Add(a,_consts[6]))
if b0!=0{r=q
s=D
t=T
goto d
}
al=int32(*_u8(a,uint32(q)+8))
if al==10{goto N
}
an=q
ao=al
O:switch ao&255-2{case 0:goto P
case 1:goto Q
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
case 16:goto ac
case 17:goto ad
default:ap=8793884
}
ae:d=ap
c: *_i32(a,uint32(b))=d
Fn11510(m,2,8752155,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
r=q
s=D
t=T
goto d
ac:ap=8787396
goto ae
Q:d=8879606
goto c
P:d=8905609
goto c
X:base.Wasm_trap_unreachable()
for{}
ad:d=8524527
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
V:b2= *_i32(a,uint32(an))
b3= *_i32(a,uint32(b2)+16)
b4= *_i32(a,uint32(b3)+4)
d=b4+20
goto c
N:am= *_i32(a,uint32(q))
b1=int32(*_u8(a,uint32(am)+16))
an=am+8
ao=b1
goto O
p:cV= *_i64(a,uint32(U))
*_i64(a,uint32(b)+32)=cV
goto f
q:as=2
goto r
s:cc= *(*int32)(unsafe.Add(a,_consts[7]))
Fn11514(m,cc,2,8698491,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto e
t:switch base.I32_wrap_i64(bK)-1{case 0:goto af
case 1:goto ag
default:}
l= *(*int32)(unsafe.Add(a,_consts[8]))
ce= *_i32(a,uint32(l)+24)
cf= *_i32(a,uint32(l)+16)
u=Fn11462(m,(ce-int32(uint32(cf^-1)>>30)&1)<<4- -64)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
bL=0
*_i64(a,uint32(u)+8)=bL
*_i64(a,uint32(u))=bL
V=u+16
Fn13598(m,V,l)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
at=0
*_i32(a,uint32(V)+24)=at
G= *_i32(a,uint32(l)+24)
if G==at{goto g
}
W=u+48
ci=int32(*_u8(a,uint32(l)+19))
if ci&2==0{goto j
}
au= *_i32(a,uint32(l)+216)
if au==0{goto j
}
cj= *(*int32)(unsafe.Add(a,_consts[9]))
ck= *_i32(a,uint32(cj+au))
av=ck
ah:H= *_i32(a,uint32(av))
aw=H+G<<4
cl=int32(*_u8(a,uint32(l)))
if cl!=1{goto ai
}
aD=G&3
if aD!=0{goto aj
}
aJ=W
aK=H
ak:if uint32((G-1)&268435455)<3{goto g
}
f=aJ
g=aK
al:cY= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=cY
cZ= *_i64(a,uint32(g))
*_i64(a,uint32(f))=cZ
aL=24
c0= *_i64(a,uint32(g+aL))
*_i64(a,uint32(f+aL))=c0
aM=16
c1= *_i64(a,uint32(g+aM))
*_i64(a,uint32(f+aM))=c1
aN=40
c2= *_i64(a,uint32(g+aN))
*_i64(a,uint32(f+aN))=c2
aO=32
c3= *_i64(a,uint32(g+aO))
*_i64(a,uint32(f+aO))=c3
aP=48
c4= *_i64(a,uint32(g+aP))
*_i64(a,uint32(f+aP))=c4
aQ=56
c5= *_i64(a,uint32(g+aQ))
*_i64(a,uint32(f+aQ))=c5
aR= -64
aS=g-aR
if aS!=aw{f=f-aR
g=aS
goto al
}
g:Fn14160(m,u)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=V
cq= *_i32(a,uint32(b)+44)
Fn14152(m,u,cq,E)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto e
ag:o= *(*int32)(unsafe.Add(a,_consts[8]))
cG= *_i32(a,uint32(o)+24)
cH= *_i32(a,uint32(o)+16)
A=Fn11462(m,(cG-int32(uint32(cH^-1)>>30)&1)<<4- -64)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bN=0
*_i64(a,uint32(A)+8)=bN
*_i64(a,uint32(A))=bN
ab=A+16
Fn13598(m,ab,o)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
bj=0
*_i32(a,uint32(ab)+24)=bj
P= *_i32(a,uint32(o)+24)
if P==bj{goto h
}
ac=A+48
cK=int32(*_u8(a,uint32(o)+19))
if cK&2==0{goto k
}
bk= *_i32(a,uint32(o)+216)
if bk==0{goto k
}
cL= *(*int32)(unsafe.Add(a,_consts[9]))
cM= *_i32(a,uint32(cL+bk))
bl=cM
am:Q= *_i32(a,uint32(bl))
bm=Q+P<<4
cN=int32(*_u8(a,uint32(o)))
if cN!=1{goto an
}
bt=P&3
if bt!=0{goto ao
}
bz=ac
bA=Q
ap:if uint32((P-1)&268435455)<3{goto h
}
j=bz
k=bA
aq:di= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=di
dj= *_i64(a,uint32(k))
*_i64(a,uint32(j))=dj
bB=24
dk= *_i64(a,uint32(k+bB))
*_i64(a,uint32(j+bB))=dk
bC=16
dl= *_i64(a,uint32(k+bC))
*_i64(a,uint32(j+bC))=dl
bD=40
dm= *_i64(a,uint32(k+bD))
*_i64(a,uint32(j+bD))=dm
bE=32
dn= *_i64(a,uint32(k+bE))
*_i64(a,uint32(j+bE))=dn
bF=48
do= *_i64(a,uint32(k+bF))
*_i64(a,uint32(j+bF))=do
bG=56
dp= *_i64(a,uint32(k+bG))
*_i64(a,uint32(j+bG))=dp
bH= -64
bI=k-bH
if bI!=bm{j=j-bH
k=bI
goto aq
}
h:Fn14160(m,A)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ab
cS= *_i32(a,uint32(b)+44)
Fn14155(m,A,0,cS,E,1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto e
af:n= *(*int32)(unsafe.Add(a,_consts[8]))
cs= *_i32(a,uint32(n)+24)
ct= *_i32(a,uint32(n)+16)
x=Fn11462(m,(cs-int32(uint32(ct^-1)>>30)&1)<<4- -64)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
bM=0
*_i64(a,uint32(x)+8)=bM
*_i64(a,uint32(x))=bM
Y=x+16
Fn13598(m,Y,n)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aT=0
*_i32(a,uint32(Y)+24)=aT
K= *_i32(a,uint32(n)+24)
if K==aT{goto i
}
Z=x+48
cw=int32(*_u8(a,uint32(n)+19))
if cw&2==0{goto l
}
aU= *_i32(a,uint32(n)+216)
if aU==0{goto l
}
cx= *(*int32)(unsafe.Add(a,_consts[9]))
cy= *_i32(a,uint32(cx+aU))
aV=cy
ar:L= *_i32(a,uint32(aV))
aW=L+K<<4
cz=int32(*_u8(a,uint32(n)))
if cz!=1{goto as
}
a3=K&3
if a3!=0{goto at
}
a9=Z
ba=L
au:if uint32((K-1)&268435455)<3{goto i
}
h=a9
i=ba
av:c8= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=c8
c9= *_i64(a,uint32(i))
*_i64(a,uint32(h))=c9
bb=24
da= *_i64(a,uint32(i+bb))
*_i64(a,uint32(h+bb))=da
bc=16
db= *_i64(a,uint32(i+bc))
*_i64(a,uint32(h+bc))=db
bd=40
dc= *_i64(a,uint32(i+bd))
*_i64(a,uint32(h+bd))=dc
be=32
dd= *_i64(a,uint32(i+be))
*_i64(a,uint32(h+be))=dd
bf=48
de= *_i64(a,uint32(i+bf))
*_i64(a,uint32(h+bf))=de
bg=56
df= *_i64(a,uint32(i+bg))
*_i64(a,uint32(h+bg))=df
bh= -64
bi=i-bh
if bi!=aW{h=h-bh
i=bi
goto av
}
i:Fn14160(m,x)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=Y
cE= *_i32(a,uint32(b)+44)
Fn14155(m,x,0,cE,E,2)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto e
j:av=l+32
goto ah
ai:v=W
w=H
aw:ax=4
cm= *_i32(a,uint32(w+ax))
X= *_i32(a,uint32(w))
ay=8
az= *_i32(a,uint32(w+ay))
*_i32(a,uint32(v+ay))=az
*_i32(a,uint32(v+ax))=cm
*_i32(a,uint32(v))=X
if az&65280!=0{goto ax
}
ay:aA=12
co= *_i32(a,uint32(w+aA))
*_i32(a,uint32(v+aA))=co
aB=16
aC=w+aB
if aC!=aw{v=v+aB
w=aC
goto aw
}
goto g
ax:cn= *_i32(a,uint32(X))
*_i32(a,uint32(X))=cn+1
goto ay
aj:I=W
aE=aD
J=H
az:cW= *_i64(a,uint32(J)+8)
*_i64(a,uint32(I)+8)=cW
cX= *_i64(a,uint32(J))
*_i64(a,uint32(I))=cX
aF=16
aG=I+aF
aH=J+aF
aI=aE-1
if aI!=0{I=aG
aE=aI
J=aH
goto az
}
aJ=aG
aK=aH
goto ak
l:aV=n+32
goto ar
as:y=Z
z=L
aA:aX=4
cA= *_i32(a,uint32(z+aX))
aa= *_i32(a,uint32(z))
aY=8
aZ= *_i32(a,uint32(z+aY))
*_i32(a,uint32(y+aY))=aZ
*_i32(a,uint32(y+aX))=cA
*_i32(a,uint32(y))=aa
if aZ&65280!=0{goto aB
}
aC:a0=12
cC= *_i32(a,uint32(z+a0))
*_i32(a,uint32(y+a0))=cC
a1=16
a2=z+a1
if a2!=aW{y=y+a1
z=a2
goto aA
}
goto i
aB:cB= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=cB+1
goto aC
at:N=Z
a4=a3
O=L
aD:c6= *_i64(a,uint32(O)+8)
*_i64(a,uint32(N)+8)=c6
c7= *_i64(a,uint32(O))
*_i64(a,uint32(N))=c7
a5=16
a6=N+a5
a7=O+a5
a8=a4-1
if a8!=0{N=a6
a4=a8
O=a7
goto aD
}
a9=a6
ba=a7
goto au
k:bl=o+32
goto am
an:B=ac
C=Q
aE:bn=4
cO= *_i32(a,uint32(C+bn))
ad= *_i32(a,uint32(C))
bo=8
bp= *_i32(a,uint32(C+bo))
*_i32(a,uint32(B+bo))=bp
*_i32(a,uint32(B+bn))=cO
*_i32(a,uint32(B))=ad
if bp&65280!=0{goto aF
}
aG:bq=12
cQ= *_i32(a,uint32(C+bq))
*_i32(a,uint32(B+bq))=cQ
br=16
bs=C+br
if bs!=bm{B=B+br
C=bs
goto aE
}
goto h
aF:cP= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=cP+1
goto aG
ao:R=ac
bu=bt
S=Q
aH:dg= *_i64(a,uint32(S)+8)
*_i64(a,uint32(R)+8)=dg
dh= *_i64(a,uint32(S))
*_i64(a,uint32(R))=dh
bv=16
bw=R+bv
bx=S+bv
by=bu-1
if by!=0{R=bw
bu=by
S=bx
goto aH
}
bz=bw
bA=bx
goto ap
}
func Fn3191(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,h,j,t,k,u,i,v,l,w,x,n,o,p,q,y int32
var z,b,A,B,C,c,D,E,d,F,G,e,H,I,J,f int32
var K,L,N,g,O,P,Q,R int32
var S,r,T,U,V,W,X,Y,Z,aa,ab int64
s=m.G0
h=s-16
m.G0=h
j=1
t= *_i32(a,uint32(l0)+28)
if t!=j{goto d
}
i=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto e
}
l=1
w=Fn11526(m,i,h+8,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto c
}
n=l
o=i
p=9
f:q=0
Fn11503(m,p,n,q,q,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=h+16
return
c:Fn3096(m,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
r= *_i64(a,uint32(h)+8)
if uint64(r)<=5{goto g
}
Fn11511(m,1,8494617,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
d:k=1
Fn11502(m,k,k)
a=m.M
u=m.ExcPending
if u==0{n=0
o=0
p=j
goto f
}
a:return
e:S= *_i64(a,uint32(i))
*_i64(a,uint32(h)+8)=S
goto c
g:switch base.I32_wrap_i64(r)-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
default:}
b=Fn11438(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+16)=17
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
B=0
*_u8(a,uint32(b)+37)=uint8(B)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
T= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(b)+20)=T
U= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(b)+28)=U
C=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
*_u8(a,uint32(b)+36)=uint8(C)
goto b
l:g=Fn11438(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(g)+16)=12
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
P=0
*_u8(a,uint32(g)+32)=uint8(P)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
ab= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(g)+20)=ab
Q= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(g)+28)=Q
goto b
k:f=Fn11438(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(f)+16)=12
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
L=0
*_u8(a,uint32(f)+32)=uint8(L)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
aa= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(f)+20)=aa
N= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(f)+28)=N
goto b
j:e=Fn11438(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e)+16)=12
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
I=0
*_u8(a,uint32(e)+32)=uint8(I)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
Z= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(e)+20)=Z
J= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(e)+28)=J
goto b
i:d=Fn11438(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(d)+16)=16
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
G=0
*_u8(a,uint32(d)+36)=uint8(G)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
X= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(d)+20)=X
Y= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(d)+28)=Y
goto b
h:c=Fn11438(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(c)+16)=14
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
E=0
*_u8(a,uint32(c)+34)=uint8(E)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
V= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(c)+20)=V
W= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(c)+26)=W
goto b
}
func Fn4190(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,s,t,u,v,h,w,x,y,i,z,A,c,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T int32
var U,V,W,X,Y,g,Z,j,aa,ab,k,ac,l,n,ad,ae int32
var o,af,ag,d,ah,ai,aj,ak,al,p,am,b,an int32
var e,f int64
q=m.G0
r=m.G4
if q-r<65536{goto c
}
s=m.G0
m.G0=s-32
t=int32(*_u8(a,uint32(l1)))
switch t{case 0:goto d
default:case 9,10,12,13,32:goto e
case 34:goto f
case 39:goto g
case 62:goto h
}
i:ak= *_i32(a,uint32(l0)+44)
Fn3912(m,ak,l1,27)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0))=3109
p= *_i32(a,uint32(l0)+32)
am= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=am|4
b=l1
b:an=m.G0
m.G0=an+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:V=int32(*_u8(a,uint32(l0)+128))
if V!=1{goto i
}
W= *_i32(a,uint32(l0)+44)
X= *_i32(a,uint32(l0)+80)
Fn3912(m,W,X,14)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(g)+44)
j=Z|4
*_i32(a,uint32(g)+44)=j
aa=int32(*_u8(a,uint32(l0)+120))
if aa&16!=0{goto j
}
Fn4163(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(k)+44)
l=k
n=ac
k:if n&1!=0{goto l
}
o=l
m:af= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(l0)+8)
d=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,l0,o,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto n
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
aj= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aj
b=l2
goto b
g:N= *_i32(a,uint32(l0)+44)
Fn3912(m,N,l1,33)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(l0)+120))
if P&16==0{goto o
}
p:R= *_i32(a,uint32(l0)+32)
S= *_i32(a,uint32(l0)+40)
T=Fn4150(m,R,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto q
}
*_i32(a,uint32(l0))=3115
b=l1+1
goto b
f:E= *_i32(a,uint32(l0)+44)
Fn3912(m,E,l1,33)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*_u8(a,uint32(l0)+120))
if G&16==0{goto r
}
s:I= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(l0)+40)
K=Fn4150(m,I,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto t
}
*_i32(a,uint32(l0))=3114
b=l1+1
goto b
h: *_i32(a,uint32(l0))=3087
u=int32(*_u8(a,uint32(l0)+120))
if u&16==0{goto u
}
v:h= *_i32(a,uint32(l0)+32)
w=int32(*_u8(a,uint32(h)+44))
if w&1!=0{goto w
}
i=h
x:z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
c=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto y
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
D= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=D
b=l1+1
goto b
e: *_i32(a,uint32(l0))=3118
b=l1+1
goto b
u:Fn4163(m,l0)
a=m.M
v=m.ExcPending
if v==0{goto v
}
a:return 0
w:Fn4164(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
i=y
goto x
y:C= *_i32(a,uint32(l0)+124)
if C==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
r:Fn4163(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto s
t: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
o:Fn4163(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto p
q: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
j:l=g
n=j
goto k
l:Fn4164(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+32)
o=ae
goto m
n:ai= *_i32(a,uint32(l0)+124)
if ai==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn4501(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,b,I,J,K,L,N,g,r,O,P,h,Q,f,R,S int32
var T,s,U,V,W,X,Y,Z,aa,ab,t,ac,ad,i,ae,d int32
var af,o,c,u,ag,ah,ai,aj,ak,v,al,am,an,ao,ap,w int32
var aq,ar,x,p,as,at,au,j,y,av,k,aw,q,ax,ay,az int32
var z,aA,A,aB,aC,aD,aE,l,aF,B,C,D int32
var E,F,G,n,H,aG int64
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-48))=e+ -4
*_i32(a,uint32(b)+12)=e+ -20
*_i32(a,uint32(b)+8)=e+ -12
*_i32(a,uint32(b)+4)=e+ -16
*_i32(a,uint32(b))=e+ -8
J=Fn11538(m,I,8391109,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto b
}
L= *_i32(a,uint32(b)+48)
if L==0{goto e
}
g= *_i32(a,uint32(b)+60)
if g!=0{goto f
}
g:U= *_i32(a,uint32(b)+52)
V= *_i32(a,uint32(b)+44)
W= *(*int32)(unsafe.Add(a,_consts[23]))
X= *_i32(a,uint32(W)+8)
Y=Fn4448(m,U,V,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto h
}
aa= *_i32(a,uint32(b)+56)
ab= *_i32(a,uint32(b)+48)
t= *(*int32)(unsafe.Add(a,_consts[23]))
ac= *_i32(a,uint32(t)+104)
ad= *_i32(a,uint32(t)+108)
i=Fn4502(m,aa,ab,ac|l2,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if i==0{goto i
}
d=Fn38022(m,20)
a=m.M
if d!=0{goto j
}
k:af= *_i32(a,uint32(b)+44)
o= *_i32(a,uint32(b)+52)
c=Fn38022(m,36)
a=m.M
if c!=0{goto l
}
m:v=0
*_i32(a,uint32(c)+12)=v
*_i32(a,uint32(c)+32)=v
*_i64(a,uint32(c)+24)=0
al= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(c))=al
am= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(c)+4)=am
an= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(c)+8)=an
ao= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(c)+16)=ao
ap= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c)+20)=ap
F= *(*int64)(unsafe.Add(a,_consts[29]))
if uint64(F)<=4294967295{goto n
}
o:w=o+af
G= *(*int64)(unsafe.Add(a,_consts[30]))
if uint64(G)<=4294967295{goto p
}
q:aq=Fn36232(m,i,o,w,o,w,d,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c!=0{goto r
}
s:if aq<0{goto t
}
p=3
as= *_i32(a,uint32(b)+60)
if as==0{l=p
goto c
}
at= *_i32(a,uint32(d)+4)
if 0<at{goto u
}
v:z= *_i32(a,uint32(i)+84)
if z==0{goto w
}
aA= *_i32(a,uint32(z)+8)
A=aA
x:if A<=0{l=p
goto c
}
aB= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+28)=aB
aC= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+32)=aC
*_i32(a,uint32(b)+40)=d
aD= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+36)=aD
Fn36124(m,i,e+-36)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=p
c: *_i32(a,uint32(l1)+8)=l
if d==0{goto b
}
if d==0{goto b
}
aF= *_i32(a,uint32(d))
if 0<aF{goto y
}
z:D= *_i32(a,uint32(d)+16)
if D!=0{goto A
}
B:Fn38023(m,d)
a=m.M
b:m.G0=b- -64
return
a:return
e:Fn11516(m,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
f:r=Fn13254(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(g)+8))
if P==10{goto C
}
f=g
D:Fn13804(m,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=r
s=f
E: *_i32(a,uint32(b)+60)=s
goto g
F:S=Fn11622(m,h,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto b
}
s=h+8
goto E
C:h= *_i32(a,uint32(g))
Q= *_i32(a,uint32(h)+24)
if Q!=0{goto F
}
f=h+8
goto D
h: *_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(d)+16)=0
E=0
*_i64(a,uint32(d)+8)=E
*_i64(a,uint32(d))=E
goto k
l:u=0
*_i32(a,uint32(c)+12)=u
*_i32(a,uint32(c)+32)=u
*_i64(a,uint32(c)+24)=0
ag= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(c))=ag
ah= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(c)+4)=ah
ai= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(c)+8)=ai
aj= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(c)+16)=aj
ak= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c)+20)=ak
goto m
n: *_u32(a,uint32(c))=uint32(F)
goto o
p: *_u32(a,uint32(c)+4)=uint32(G)
goto q
r:x= *_i32(a,uint32(c)+28)
if x!=0{goto G
}
H:Fn38023(m,c)
a=m.M
goto s
G:Fn38023(m,x)
a=m.M
goto H
t:l=2
goto c
u:au= *_i32(a,uint32(b)+52)
j=0
n=0
I:y= *_i32(a,uint32(b)+60)
av= *_i32(a,uint32(d)+8)
k= *_i32(a,uint32(av+j))
if k<0{goto d
}
aw= *_i32(a,uint32(d)+12)
q= *_i32(a,uint32(aw+j))
if q<=k{goto d
}
ax= *_i32(a,uint32(b)+44)
if uint32(ax)<uint32(q){goto d
}
Fn11564(m,y,n,k+au,q-k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
J:H=n+1
aG=int64(*_i32(a,uint32(d)+4))
if H<aG{j=j+4
n=H
goto I
}
goto v
d:Fn11560(m,y,n,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto J
w:A=0
goto x
y:B= *_i32(a,uint32(d)+8)
if B!=0{goto K
}
L:C= *_i32(a,uint32(d)+12)
if C!=0{goto M
}
N: *_i32(a,uint32(d))=0
goto z
K:Fn38023(m,B)
a=m.M
goto L
M:Fn38023(m,C)
a=m.M
goto N
A:Fn36221(m,D)
a=m.M
*_i32(a,uint32(d)+16)=0
goto B
}
func Fn4984(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,b,j,w,x,y,k,z,A,B,f,g,C,D int32
var E,F,G,H,I,c,J,K,L,N,e,O,P,l,Q,R int32
var d,S,T,U,V,W,X,Y,Z,aa,h,n,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,o,ao,ap,aq,ar,as,p int32
var at,au,av,aw,ax,q,ay,az,aA,aB,aC,r,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,i,aO,aP,s,aQ int32
_=ad
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
b=v-640
m.G0=b
j=0
*_i32(a,uint32(b)+636)=j
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+52)=y
*_i32(a,uint32(b)+48)=b+628
*_i32(a,uint32(b)+56)=b+636
*_i32(a,uint32(b)+60)=b+632
if x==8{goto f
}
k=j
g:z=Fn11539(m,w,k,8603560,b+48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+628)
f= *_i32(a,uint32(B))
g= *_i32(a,uint32(f-8))
if g==0{goto h
}
F= *_i32(a,uint32(g)+8)
if uint32(F)<=1{goto i
}
c= *_i32(a,uint32(g))
J= *_i32(a,uint32(c))
if J==0{goto j
}
e=Fn11470(m,1,8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(c))
l= *_i32(a,uint32(P))
Q= *_i32(a,uint32(l)+864)
R= *_i32(a,uint32(Q)+40)
d=m.T0[R].(func(*base.Module,int32)int32)(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e))=d
if d!=0{goto k
}
l:am=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if am&1==0{goto c
}
an= *_i32(a,uint32(c))
o= *_i32(a,uint32(an))
ao= *_i32(a,uint32(o)+864)
ap= *_i32(a,uint32(ao)+68)
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto c
}
as= *_i32(a,uint32(c))
p= *_i32(a,uint32(as))
at= *_i32(a,uint32(p)+864)
au= *_i32(a,uint32(at)+76)
av=m.T0[au].(func(*base.Module,int32)int32)(m,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c))
q= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(q)+864)
az= *_i32(a,uint32(ay)+68)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,q)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(c))
r= *_i32(a,uint32(aC))
aD= *_i32(a,uint32(r)+864)
aE= *_i32(a,uint32(aD)+72)
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,r)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn5089(m,av,aA,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c:Fn11415(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+640
return
e:base.Wasm_trap_unreachable()
for{}
f:k=l0+16
goto g
a:return
h:C= *_i32(a,uint32(f)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b))=D
Fn13876(m,0,9048228,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:G= *_i32(a,uint32(f)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+16)=H
Fn13876(m,0,9022407,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
j:K= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b)+32)=L
Fn13876(m,0,9022407,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
m:aJ= *_i32(a,uint32(b)+632)
if aJ==0{goto d
}
aK=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if aK&4==0{goto d
}
aL= *_i32(a,uint32(b)+636)
aM=Fn11471(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(e)+4)=aM
d:i=Fn11470(m,1,12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(i)+8)=2
*_i32(a,uint32(i))=e
aP= *(*int32)(unsafe.Add(a,_consts[33]))
s=Fn5112(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
*_i32(a,uint32(s-8))=i
goto b
k:T= *_i32(a,uint32(b)+636)
U= *_i32(a,uint32(b)+632)
V= *_i32(a,uint32(d)+4)
W= *_i32(a,uint32(V))
X=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,d,T,U)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto m
}
Z= *_i32(a,uint32(c))
aa= *_i32(a,uint32(Z))
h= *_i32(a,uint32(aa)+136)
base.MemoryCopy(m,b+68,h,int32(560))
n=0
*_i32(a,uint32(h)+532)=n
*_i64(a,uint32(h)+524)=0
ab= *_i32(a,uint32(d)+4)
ac= *_i32(a,uint32(ab)+48)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,d,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(e))=0
af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(af))
ah= *_i32(a,uint32(ag)+136)
Fn13518(m,ah+524)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(c))
ak= *_i32(a,uint32(aj))
al= *_i32(a,uint32(ak)+136)
base.MemoryCopy(m,al,b+68,int32(560))
goto l
}
func Fn5384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,x,y,c,z,A,B,C,D,E,F,j,e,G,H,I int32
var J,K,k,L,N,l,b,n,O,f,P,Q,R,g,S,o int32
var T,p,U,V,W,X,Y,Z,h,aa,ab,q,ac,r,ad,ae int32
var af,ag,s,ah,ai,aj,i,ak,al,t,am,u,an,ao,ap,aq int32
var ar,as,at,v,au,d,av int32
_=E
w=m.G0
x=m.G4
if w-x<65536{goto j
}
y=m.G0
c=y-16
m.G0=c
if l2<0{goto k
}
A= *_i32(a,uint32(l0)+32)
if A<=l2{goto l
}
*_i32(a,uint32(l1)+8)=1
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+16)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,l1,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=int32(*_u8(a,uint32(l1)+8))
if j!=6{b=j
goto e
}
e= *_i32(a,uint32(l1))
G= *_i32(a,uint32(e)+16)
if G!=0{goto m
}
H= *_i32(a,uint32(l0)+64)
I=int32(*_u8(a,uint32(H)+19))
if I!=1{b=6
goto e
}
J=int32(*_u8(a,uint32(l1)+9))
if J==0{goto f
}
K= *_i32(a,uint32(e))
k=K-1
*_i32(a,uint32(e))=k
if k!=0{goto f
}
L= *_i32(a,uint32(l1))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f:l=1
*_i32(a,uint32(l1)+8)=l
b=l
e: *_i32(a,uint32(c)+12)=2
n= *_i32(a,uint32(l0)+64)
O=int32(*_u8(a,uint32(n)+16))
if O&32!=0{goto n
}
f=l3
o:if f==0{goto b
}
if b==1{v=n
goto g
}
P= *_i32(a,uint32(f))
switch P{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
default:case 5:goto t
}
c:m.G0=c+16
return
j:base.Wasm_trap_unreachable()
for{}
k:Fn13880(m,9434436,0)
a=m.M
z=m.ExcPending
if z==0{*_i32(a,uint32(l1)+8)=1
goto c
}
a:return
l:Fn13880(m,8428696,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
m:b=6
goto e
d:av= *_i32(a,uint32(d))
*_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=av
goto c
g:au=int32(*_u8(a,uint32(v)+19))
if au!=2{goto c
}
d=28094516
goto d
b:as=int32(*_u8(a,uint32(l1)+8))
if as!=1{goto c
}
at= *_i32(a,uint32(l0)+64)
v=at
goto g
n:f=c+12
goto o
s:if b!=6{goto b
}
aj= *_i32(a,uint32(l1))
i=Fn11147(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(l1)+9))
if al==0{goto h
}
t= *_i32(a,uint32(l1))
am= *_i32(a,uint32(t))
u=am-1
*_i32(a,uint32(t))=u
if u!=0{goto h
}
an= *_i32(a,uint32(l1))
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h:ap= *_i32(a,uint32(i)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ap
aq=int32(*_u16(a,uint32(i)+80))
ar=aq|16
*_u16(a,uint32(i)+80)=uint16(ar)
goto b
p:Fn13643(m,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
r:switch b-2{case 0:goto u
default:case 4:goto b
case 7:goto v
}
Fn13646(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:Fn13645(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
q:Fn13640(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
v:W= *(*int32)(unsafe.Add(a,_consts[34]))
X= *(*int32)(unsafe.Add(a,_consts[35]))
Y=Fn13506(m,l1,8783558,W,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=Fn11229(m,Y,-1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(l1)+9))
if ab==0{goto i
}
q= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(q))
r=ac-1
*_i32(a,uint32(q))=r
if r!=0{goto i
}
ad= *_i32(a,uint32(l1))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i:if h==0{goto w
}
*_i32(a,uint32(l1))=h
ag=int32(*_u8(a,uint32(h)+4))
if ag&64!=0{goto x
}
s=262
y: *_i32(a,uint32(l1)+8)=s
goto b
u:g=28094800
S=int32(*_u8(a,uint32(l1)+9))
if S==0{d=g
goto d
}
o= *_i32(a,uint32(l1))
T= *_i32(a,uint32(o))
p=T-1
*_i32(a,uint32(o))=p
if p!=0{d=g
goto d
}
U= *_i32(a,uint32(l1))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=g
goto d
w:af= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l1))=af
*_i32(a,uint32(l1)+8)=6
goto b
x:s=6
goto y
}
func Fn5780(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,g,v,w,c,d,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,e,h,R int32
var S,T,U,V,W,i,X,Y,Z,aa,j,ab,ac,ad,k,ae int32
var af,ag,ah,l,n,ai,f,aj,ak,al,am,an,o,ao,ap,aq int32
var ar,as,p,at,au,av,aw,ax int32
var q int64
_,_,_,_,_,_,_,_,_,_,_,_=y,D,H,L,P,T,X,Z,ag,ak,ar,au
r=m.G0
b=r-80
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+56
t=Fn11538(m,s,8805266,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
g= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(g)+20)
w= *_i32(a,uint32(v))
c=g-w
d= *_i32(a,uint32(c))
if d==0{goto f
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if A!=1{goto c
}
B=int32(*_u8(a,uint32(d)+268))
if B&128!=0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[37]))
D=Fn11991(m,C,0,8739381,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b+80
return
a:return
f:x= *(*int32)(unsafe.Add(a,_consts[37]))
y=Fn11991(m,x,0,8520894,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
c:q= *_i64(a,uint32(b)+56)
if q!=8192{goto g
}
J=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if J!=0{goto h
}
K= *(*int32)(unsafe.Add(a,_consts[37]))
L=Fn11991(m,K,0,8815552,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
d:R=int32(*_u8(a,uint32(d)+268))
if R&64!=0{goto i
}
*_i32(a,uint32(b)+68)=1
Fn13319(m,d+40,4335,b+68)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+68)
if W==0{goto j
}
j= *_i32(a,uint32(c))
ab=int32(*_u8(a,uint32(j)+269))
if ab&1==0{l=j
goto e
}
ac=Fn5895(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k= *_i32(a,uint32(c))
if ac!= -1{l=k
goto e
}
ae= *_i32(a,uint32(k))
*_i32(a,uint32(b)+32)=ae
af= *(*int32)(unsafe.Add(a,_consts[40]))
ag=Fn11991(m,af,0,8889906,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
k:O= *(*int32)(unsafe.Add(a,_consts[37]))
P=Fn11991(m,O,0,9404884,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
g:if q!=4096{goto k
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if F!=0{goto l
}
G= *(*int32)(unsafe.Add(a,_consts[37]))
H=Fn11991(m,G,0,8815408,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
l:e=4096
h=1
goto d
h:e=8192
h=0
goto d
i:S= *(*int32)(unsafe.Add(a,_consts[37]))
T=Fn11991(m,S,0,8878944,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
j:i= *(*int32)(unsafe.Add(a,_consts[37]))
if h!=0{goto m
}
Z=Fn11991(m,i,0,9046398,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:X=Fn11991(m,i,0,9046582,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
e: *_i32(a,uint32(b)+76)=e
*_i32(a,uint32(b)+72)=0
*_i32(a,uint32(b)+68)=e
n=l+40
Fn13319(m,n,4336,b+68)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f= *_i32(a,uint32(b)+72)
if f!=0{goto n
}
Fn13319(m,n,4337,b+76)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
o= *_i32(a,uint32(c))
ao=int32(*_u16(a,uint32(o)+268))
ap=ao|2
*_u16(a,uint32(o)+268)=uint16(ap)
aq= *_i32(a,uint32(c))
ar=Fn5833(m,aq,b+68)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
p= *_i32(a,uint32(b)+68)
if p==0{goto b
}
*_i32(a,uint32(b))=p
at= *(*int32)(unsafe.Add(a,_consts[37]))
au=Fn11991(m,at,0,8635152,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+68)
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
n: *_i32(a,uint32(b)+16)=f
aj= *(*int32)(unsafe.Add(a,_consts[37]))
ak=Fn11991(m,aj,0,8635152,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn11415(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
goto b
}
func Fn5787(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,i,x,y,d,j,z,A,B,k,C,f int32
var D,E,g,l,n,F,G,H,I,J,K,L,c,o,N,O int32
var P,Q,R,S,T,U,V,W,X,p,q,h,Y,Z,r,aa int32
var ab,ac,ad,ae,e,af,ag,ah,ai,aj,ak,s,al int32
var am,an,ao,ap int64
_,_,_,_,_,_=A,G,Q,V,ab,ah
t=m.G0
b=t-96
m.G0=b
*_i32(a,uint32(b)+88)=0
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+88
v=Fn11538(m,u,9240643,b- -64)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(i)+20)
y= *_i32(a,uint32(x))
d=i-y
j= *_i32(a,uint32(d))
if j==0{goto f
}
k= *_i32(a,uint32(b)+88)
C= *_i32(a,uint32(k)+16)
f=Fn5894(m,j,k+20,C,1,b+92,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{goto g
}
I=int32(*_u8(a,uint32(f)+122))
if I&32!=0{goto h
}
i:c= *_i32(a,uint32(b)+88)
o= *_i32(a,uint32(c)+16)
switch o{case 0:goto c
default:case 14:goto j
case 15:goto k
}
d:X=int32(*_u8(a,uint32(c)+20))
p=base.B2i32(X==47)
q=o-p
if uint32(q)<5{goto c
}
h=c+20+p
Y= *_i32(a,uint32(h))
Z=int32(*_u8(a,uint32(h+4)))
if Y^1634234414|(Z^114)!=0{goto c
}
if q==5{goto e
}
r=int32(*_u8(a,uint32(h)+5))
if r==92{goto e
}
if r!=47{goto c
}
e:aa= *(*int32)(unsafe.Add(a,_consts[37]))
ab=Fn11991(m,aa,0,8401540,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+96
return
a:return
f:z= *(*int32)(unsafe.Add(a,_consts[37]))
A=Fn11991(m,z,0,8520894,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:E= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b))=E
g= *_i32(a,uint32(b)+92)
if g!=0{goto l
}
l=9844351
m: *_i32(a,uint32(b)+4)=l
if g!=0{goto n
}
n=9844351
o: *_i32(a,uint32(b)+8)=n
F= *(*int32)(unsafe.Add(a,_consts[37]))
G=Fn11991(m,F,0,8605538,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
l:l=9716809
goto m
n:n=g
goto o
h:J= *_i32(a,uint32(f)+48)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11415(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto i
c:ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(ad))
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=ae
e=Fn13852(m,0,9199108,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+80)=262
*_i32(a,uint32(b)+72)=e
ag= *_i32(a,uint32(d)+36)
ah=Fn11548(m,l1,ag,1,b+72,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(e)+4))
if aj&64!=0{goto b
}
ak= *_i32(a,uint32(e))
s=ak-1
*_i32(a,uint32(e))=s
if s!=0{goto b
}
Fn11415(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
k:ao= *_i64(a,uint32(c)+20)
ap= *_i64(a,uint32(c+27))
if ao^7809575397144162350|(ap^8392585648458000748)!=0{goto d
}
S= *_i32(a,uint32(d))
T= *_i32(a,uint32(S))
*_i32(a,uint32(b)+48)=T
U= *(*int32)(unsafe.Add(a,_consts[37]))
V=Fn11991(m,U,0,8603063,b+48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j:am= *_i64(a,uint32(c)+20)
an= *_i64(a,uint32(c+26))
if am^8391102699028377646|(an^8099847274348508275)!=0{goto d
}
N= *_i32(a,uint32(d))
O= *_i32(a,uint32(N))
*_i32(a,uint32(b)+32)=O
P= *(*int32)(unsafe.Add(a,_consts[37]))
Q=Fn11991(m,P,0,9136491,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn5810(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,b,P,Q,R,s,S,T,c,d,U,V,W,t,X,Y int32
var Z,aa,ab,u,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,v,ar,e,k,as,w,l,x,h,i,y,at,au int32
var z,n,A,o,j,av,p,q,aw,B,ax,C,ay,az,D,aA int32
var E,aB,F,aC,aD,f,G,aE,H,aF,g,I,aG,J,aH,aI int32
var aJ,aK,aL,K,aM,aN,aO,aP,aQ int32
var L,aR,aS,r,aT,aU,N int64
_,_,_,_,_,_,_=V,Z,ag,ao,aK,aN,aR
O=m.G0
b=O-96
m.G0=b
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+80
Q=Fn11538(m,P,8805266,b- -64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
s= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(s)+20)
T= *_i32(a,uint32(S))
c=s-T
d= *_i32(a,uint32(c))
if d==0{goto i
}
t=int32(*_u16(a,uint32(d)+122))
if t&32!=0{goto j
}
ab=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if ab!=1{goto f
}
u= *_i32(a,uint32(d)+104)
ac=int32(*_u8(a,uint32(u)+268))
if ac&128!=0{goto f
}
ad= *_i32(a,uint32(u))
ae= *_i32(a,uint32(d)+48)
*_i32(a,uint32(b))=ae
*_i32(a,uint32(b)+4)=ad
af= *(*int32)(unsafe.Add(a,_consts[40]))
ag=Fn11991(m,af,0,9035846,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:m.G0=b+96
return
a:return
i:U= *(*int32)(unsafe.Add(a,_consts[37]))
V=Fn11991(m,U,0,8521345,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j:X= *_i32(a,uint32(d)+48)
*_i32(a,uint32(b)+48)=X
Y= *(*int32)(unsafe.Add(a,_consts[37]))
Z=Fn11991(m,Y,0,9000451,b+48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
f:if t&256!=0{goto k
}
q=d
l:aw= *_i32(a,uint32(q)+16)
*_i32(a,uint32(q)+16)=aw& -512
aU= *_i64(a,uint32(b)+80)
N=aU&511
*_i64(a,uint32(b)+80)=N
B= *_i32(a,uint32(c))
ax= *_i32(a,uint32(B)+16)
*_i32(a,uint32(B)+16)=ax|base.I32_wrap_i64(N)
C= *_i32(a,uint32(c))
ay= *_i32(a,uint32(C)+16)
*_i32(a,uint32(C)+20)=ay
az= *_i32(a,uint32(c))
D= *_i32(a,uint32(az)+104)
aA=int32(*_u16(a,uint32(D)+268))
E=2
aB=aA|E
*_u16(a,uint32(D)+268)=uint16(aB)
F= *_i32(a,uint32(c))
aC=int32(*_u16(a,uint32(F)+122))
aD=aC|E
*_u16(a,uint32(F)+122)=uint16(aD)
f= *(*int32)(unsafe.Add(a,_consts[42]))
if f==0{goto c
}
G= *_i32(a,uint32(f)+4)
if G&64!=0{goto c
}
aE= *_i32(a,uint32(f))
H=aE-1
*_i32(a,uint32(f))=H
if H!=0{goto c
}
if G&128!=0{goto m
}
Fn11415(m,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c:g= *(*int32)(unsafe.Add(a,_consts[43]))
if g==0{goto d
}
I= *_i32(a,uint32(g)+4)
if I&64!=0{goto d
}
aG= *_i32(a,uint32(g))
J=aG-1
*_i32(a,uint32(g))=J
if J!=0{goto d
}
if I&128!=0{goto n
}
Fn11415(m,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d: *(*int64)(unsafe.Add(a,_consts[43]))=0
aI= *_i32(a,uint32(c))
aJ= *_i32(a,uint32(aI)+104)
aK=Fn5833(m,aJ,b+92)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
K= *_i32(a,uint32(b)+92)
if K==0{goto b
}
*_i32(a,uint32(b)+16)=K
aM= *(*int32)(unsafe.Add(a,_consts[40]))
aN=Fn11991(m,aM,0,8635152,b+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+92)
Fn11415(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
k:ai= *_i32(a,uint32(d)+104)
*_i32(a,uint32(b)+92)=ai
aj=Fn5895(m,b+92)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto o
}
aq= *_i32(a,uint32(b)+92)
v=aq+40
ar= *_i32(a,uint32(c))
e= *_i32(a,uint32(ar)+48)
L= *_i64(a,uint32(e)+8)
if L==0{goto p
}
r=L
q:k= *_i32(a,uint32(v)+16)
as= *_i32(a,uint32(v)+12)
w= *_i32(a,uint32(k+(as|base.I32_wrap_i64(r))<<2))
if w== -1{goto r
}
l=w+k
x= *_i32(a,uint32(l)+24)
if x==e{o=l
goto g
}
h=l
i=x
s:aT= *_i64(a,uint32(h)+16)
if aT!=r{goto e
}
if i==0{goto e
}
y= *_i32(a,uint32(i)+16)
at= *_i32(a,uint32(e)+16)
if y!=at{goto e
}
au=Fn37983(m,i+20,e+20,y)
a=m.M
if au==0{o=h
goto g
}
e:z= *_i32(a,uint32(h)+12)
if z== -1{goto t
}
n=z+k
A= *_i32(a,uint32(n)+24)
if A!=e{h=n
i=A
goto s
}
o=n
g:j=o
h:if j!=0{goto u
}
p=0
v: *_i32(a,uint32(c))=p
q=p
goto l
o:al= *_i32(a,uint32(b)+92)
am= *_i32(a,uint32(al))
*_i32(a,uint32(b)+32)=am
an= *(*int32)(unsafe.Add(a,_consts[40]))
ao=Fn11991(m,an,0,8889906,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
p:aR=Fn13772(m,e)
a=m.M
aS= *_i64(a,uint32(e)+8)
r=aS
goto q
r:j=0
goto h
t:j=0
goto h
u:av= *_i32(a,uint32(j))
p=av
goto v
m:Fn38023(m,f)
a=m.M
goto c
n:Fn38023(m,g)
a=m.M
goto d
}
func Fn6072(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,d,I,J,b,K,L,N,O,P,Q,R,c,S,T,U int32
var V,W,X,Y,t,e,i,Z,u,aa,v,ab,ac,ad,n,w int32
var ae,af,ag,ah,x,ai,aj,ak,j,al,y,z,o,f,p,h int32
var A,q,B,C,k,l,D,E,am,an,ao,r,ap,aq,g,ar int32
var as,F,at,s,au,G,av int32
_,_=L,aj
H=m.G0
d=H-16
m.G0=d
*_i32(a,uint32(d)+8)=0
I=int32(*_u8(a,uint32(l0)+24))
if I==8{goto f
}
g:K= *(*int32)(unsafe.Add(a,_consts[44]))
L=Fn11970(m,K,8421528,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
i:R=m.G0
c=R-32
m.G0=c
S= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+20)=c+24
*_i32(a,uint32(c)+16)=c+28
T=Fn11538(m,S,8635180,c+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!= -1{goto j
}
t= -1
k:m.G0=c+32
if t== -1{goto l
}
e= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d))
Z=int32(*_u8(a,uint32(b)+148))
if Z&2!=0{goto m
}
ae=Fn6489(m,b,i,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<=ae{goto d
}
Fn11415(m,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:O=Fn6590(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if 0<=O{goto i
}
Fn6055(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto h
f:J= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(J-8))
if b!=0{goto n
}
goto g
a:return
j:V= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c))=V
W= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+4)=W
X=Fn6514(m,b,0,d,9241605,8635180,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d+4))=X
t=0
goto k
l: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
x=int32(*_u16(a,uint32(b)+148))
if x==0{goto o
}
if x&2!=0{goto e
}
j=Fn6501(m,b,d+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if j!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=2
goto b
m:u= *_i32(a,uint32(b)+164)
if u!=0{goto r
}
s:Fn13748(m,b+164,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+164)
ad= *_i32(a,uint32(b)+168)
n=ad
w=ac
t:if e!=0{goto u
}
v: *_i32(a,uint32(b)+168)=e+n
goto d
r:aa= *_i32(a,uint32(b)+172)
v= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(aa-v){n=v
w=u
goto t
}
goto s
u:base.MemoryCopy(m,n+w,i,e)
goto v
o:ai= *_i32(a,uint32(d)+8)
aj=Fn6535(m,l0,l1,b,0,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
e:ao= *_i32(a,uint32(d)+8)
r=Fn6595(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(r)+8)=ao
*_i32(a,uint32(r))=4579
aq=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(r)+4)=uint8(aq)
g= *_i32(a,uint32(l0)+16)
ar=int32(*_u8(a,uint32(l0)+24))
if ar!=10{goto w
}
s= *_i32(a,uint32(g)+8)
au= *_i32(a,uint32(g)+12)
G= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=G
*_i32(a,uint32(l1)+4)=au
*_i32(a,uint32(l1))=s
if G&65280==0{goto b
}
av= *_i32(a,uint32(s))
*_i32(a,uint32(s))=av+1
goto b
p:y=9314852
z=int32(*_u8(a,uint32(j)))
if z==0{goto x
}
o=j+1
f=y
p=6
h=z
y:A=int32(*_u8(a,uint32(f)))
if h!=A{k=f
l=h
goto c
}
if A==0{k=f
l=h
goto c
}
if p==0{k=f
l=h
goto c
}
q=1
B=f+q
C=int32(*_u8(a,uint32(o)))
if C!=0{o=o+q
f=B
p=p-q
h=C
goto y
}
k=B
l=0
c:D=k
E=l
z:am=int32(*_u8(a,uint32(D)))
Fn11415(m,j)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if E-am==0{goto e
}
goto q
x:D=y
E=0
goto z
w:as= *_i32(a,uint32(l0)+20)
F= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=F
*_i32(a,uint32(l1)+4)=as
*_i32(a,uint32(l1))=g
if F&65280==0{goto b
}
at= *_i32(a,uint32(g))
*_i32(a,uint32(g))=at+1
goto b
}
func Fn6381(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,R,b,o,v,S,p,T,U,w,x,V,y,z,A,B int32
var C,W,q,r,X,D,Y,Z,j,k,l,n,aa,E,f,ab int32
var ac,ad,ae,af,ag,ah,F,ai,aj,g,G,e,H,I,ak,al int32
var c,s,am,t,an,ao,J,ap,K,aq,ar,d,as,at,L,au int32
var h,N,av,aw,u int32
var O,ax,ay,az,P,Q int64
_=ag
i=0
O=0
R=m.G0
b=R-32
m.G0=b
*_i64(a,uint32(b)+24)=O
*_i32(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=O
o= *_i32(a,uint32(l0)+28)
if uint32(o-4)<=4294967292{goto j
}
p=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==6{goto k
}
w=1
x=Fn11520(m,p,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x!=0{y=x
goto g
}
j=p
k=4
l=w
n=9
c:Fn11503(m,n,l,0,k,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u= -1
h:m.G0=b+32
return u
i:ab= *_i32(a,uint32(f)+24)
ac=Fn37997(m,l2)
a=m.M
Fn6483(m,b+8,ab+2,l2,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn6524(m,b+8,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
ay= *_i64(a,uint32(b)+24)
Fn6521(m,b+8,ay)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l5!=0{goto l
}
m:F= *_i32(a,uint32(f)+20)
if F!=0{goto n
}
o:av= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=av
aw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l4))=aw
u=0
goto h
d:if q!=0{goto p
}
E=23707240
q:f=E
goto i
j:v=1
Fn11502(m,v,3)
a=m.M
S=m.ExcPending
if S==0{j=i
k=i
l=i
n=v
goto c
}
a:return 0
g:if o==1{f=23707240
goto i
}
z=l0- -64
A=7
B=9
C=int32(*_u8(a,uint32(l0)+72))
if C!=A{goto r
}
W= *_i32(a,uint32(z))
q=W
s:if o!=3{goto d
}
r=l0+80
X=int32(*_u8(a,uint32(l0)+88))
if X==4{goto t
}
D=3
Y=Fn11526(m,r,b+24,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto d
}
j=r
k=0
l=D
n=B
goto c
k:U= *_i32(a,uint32(p))
y=U
goto g
r:if C==1{q=0
goto s
}
j=z
k=A
l=2
n=B
goto c
t:ax= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=ax
goto d
p:E=q
goto q
l:ag=28255512
az= *(*int64)(unsafe.Add(a,_consts[45]))
P=az*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[45]))=P
ah=base.I32_rem_s(base.I32_wrap_i64(int64(uint64(P)>>33)),int32(16383))
*_u16(a,uint32(l5))=uint16(ah)
goto m
n:ai= *_i32(a,uint32(f)+8)
aj= *_i32(a,uint32(f)+16)
g=aj
G=F
e=65535
u:H=int32(*_u8(a,uint32(g+8)))
if H!=6{goto v
}
al= *_i32(a,uint32(g))
c=0
s=al
w:Q= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=Q-1
if 0<Q{goto x
}
Fn6524(m,b+8,s)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=e
e:if c==0{h=d
goto b
}
as=int32(*_u8(a,uint32(c)+4))
if as&64!=0{h=d
goto b
}
at= *_i32(a,uint32(c))
L=at-1
*_i32(a,uint32(c))=L
if L!=0{h=d
goto b
}
Fn11415(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
h=d
b:N=G-1
if N!=0{g=g+(32-ai<<2&16)
G=N
e=h
goto u
}
goto o
v:if H==0{h=e
goto b
}
I=Fn13655(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=I
s=I
goto w
x:Fn6526(m,b+8,s,l1,l5)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if l5==0{d=e
goto e
}
t=int32(*_u16(a,uint32(l5)))
if e==65535{d=t
goto e
}
if e==t{d=t
goto e
}
if c==0{goto f
}
an=int32(*_u8(a,uint32(c)+4))
if an&64!=0{goto f
}
ao= *_i32(a,uint32(c))
J=ao-1
*_i32(a,uint32(c))=J
if J!=0{goto f
}
Fn11415(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f:K=0
Fn10898(m,K,2,8476310,K)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
u= -1
goto h
}
func Fn6426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,aU,b,c,O,aV,P,d,aW,Q,aX,r,R,S,s,t int32
var T,U,aY,V,W,X,Y,Z,aa,ab,e,f,ac,ad,aZ,ae int32
var af,a0,ag,ah,a1,ai,aj,a2,ak,al,u,a3,w,am,a4,an int32
var a5,a6,x,ao,ap,a7,a8,n,aq,k,h,ar,as,a9,at,o int32
var au,ba,av,aw,y,z,ax,bb,ay,bc,az,A,aA,B,aB,bd int32
var aC,aD,C,D,aE,be,aF,bf,aG,E,aH,F,bg,aI,bh,aJ int32
var aK,G,H,aL,bi,aM,bj,aN,I,aO,J,i,j,aP,K,p int32
var L,bk,bl,q,bm,bn,bo,bp,g,bq,br,aQ,bs,aR,bt,bu int32
var bv,bw,N,aS,bx,aT,by,bz,bA,v int32
var bB,bC,bD,bE,bF int64
l=0
aU=m.G0
b=aU-16
m.G0=b
*_i32(a,uint32(b)+8)=l
*_i64(a,uint32(b))=0
c= *_i32(a,uint32(l0)+28)
if 4<=c{goto k
}
l:Fn11495(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
v= -1
c:m.G0=b+16
return v
m:P= -1
d=Fn11470(m,c,16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[46]))
aX= *_i32(a,uint32(Q)+28)
if uint32(aX)<uint32(c){u= -1
goto d
}
r=0
if c==r{u=r
goto d
}
R=Q+48
S=c&3
if S==0{goto n
}
s=d
t=R
T=S
o:bB= *_i64(a,uint32(t))
U=8
aY= *_i32(a,uint32(t+U))
*_i32(a,uint32(s+U))=aY
*_i64(a,uint32(s))=bB
V=16
W=t+V
X=s+V
Y=T-1
if Y!=0{s=X
t=W
T=Y
goto o
}
Z=X
aa=W
ab=c& -4
p:if uint32(c)<4{u=r
goto d
}
e=Z
f=aa
ac=ab
q:bC= *_i64(a,uint32(f))
ad=8
aZ= *_i32(a,uint32(f+ad))
*_i32(a,uint32(e+ad))=aZ
*_i64(a,uint32(e))=bC
ae=16
bD= *_i64(a,uint32(f+ae))
af=24
a0= *_i32(a,uint32(f+af))
*_i32(a,uint32(e+af))=a0
*_i64(a,uint32(e+ae))=bD
ag=32
bE= *_i64(a,uint32(f+ag))
ah=40
a1= *_i32(a,uint32(f+ah))
*_i32(a,uint32(e+ah))=a1
*_i64(a,uint32(e+ag))=bE
ai=48
bF= *_i64(a,uint32(f+ai))
aj=56
a2= *_i32(a,uint32(f+aj))
*_i32(a,uint32(e+aj))=a2
*_i64(a,uint32(e+ai))=bF
ak= -64
al=ac-4
if al!=0{e=e-ak
f=f-ak
ac=al
goto q
}
u=r
d:if u== -1{goto r
}
if O==2{goto s
}
ap=c
t:K=ap
p=l
L=l
u:Fn6483(m,b,K+L&1+base.B2i32(p!=0),9319197,6)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=int32(*_u8(a,uint32(d)+8))
if bl==6{goto v
}
bo=Fn13655(m,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
g=bo
f:bq= *_i32(a,uint32(g)+16)
Fn6525(m,b,g+20,bq,l1,l4)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aQ= *_i32(a,uint32(g)+4)
if aQ&64!=0{goto e
}
bs= *_i32(a,uint32(g))
aR=bs-1
*_i32(a,uint32(g))=aR
if aR!=0{goto e
}
if aQ&128!=0{goto w
}
Fn11415(m,g)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
e:if p!=0{goto x
}
y:if L&1!=0{goto z
}
g:N=d+16
aS=K-1
A:Fn6523(m,b,N,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aT=aS-1
if aT!=0{N=N+16
aS=aT
goto A
}
Fn11415(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=bz
bA= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=bA
v=0
goto c
k:O=base.I32_rem_u_s(c,int32(3))
if O!=0{goto m
}
goto l
a:return 0
n:Z=d
aa=R
ab=c
goto p
r:Fn11415(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
v=P
goto c
B:a7= *_i32(a,uint32(x)+8)
a8= *_i32(a,uint32(x)+16)
n=a8
aq=ao
k=l
h=l
C:ar=int32(*_u8(a,uint32(n+8)))
switch ar{case 0:i=k
j=h
goto b
default:at=ar
o=n
case 10:goto D
}
E:if at&255!=6{i=k
j=h
goto b
}
au= *_i32(a,uint32(o))
ba= *_i32(a,uint32(au)+16)
if ba!=2{i=k
j=h
goto b
}
av=au+20
aw=9174092
if av==aw{goto F
}
y=av
z=aw
ax=2
G:bb=int32(*_u8(a,uint32(y)))
ay=int32(*_u8(a,uint32(bb)+uint32(_consts[47])))
bc=int32(*_u8(a,uint32(z)))
az=int32(*_u8(a,uint32(bc)+uint32(_consts[47])))
if ay==az{goto H
}
B=ay-az
h:if B!=0{goto I
}
J:bg= *_i32(a,uint32(o))
i=bg+20
j=h
b:aP=aq-1
if aP!=0{n=n+(32-a7<<2&16)
aq=aP
k=i
h=j
goto C
}
K=w
p=i
L=j
goto u
s:w=c-1
am=d+w<<4
a4=int32(*_u8(a,uint32(am)+8))
if a4!=7{goto K
}
x= *_i32(a,uint32(am))
ao= *_i32(a,uint32(x)+20)
if ao!=0{goto B
}
ap=w
goto t
K:an=0
Fn10898(m,an,2,8881865,an)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn11415(m,d)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
v=P
goto c
D:as= *_i32(a,uint32(n))
a9=int32(*_u8(a,uint32(as)+16))
at=a9
o=as+8
goto E
L:aI= *_i32(a,uint32(o))
bh= *_i32(a,uint32(aI)+16)
if bh!=2{i=k
j=h
goto b
}
aJ=aI+20
aK=9277314
if aJ==aK{goto M
}
G=aJ
H=aK
aL=2
N:bi=int32(*_u8(a,uint32(G)))
aM=int32(*_u8(a,uint32(bi)+uint32(_consts[47])))
bj=int32(*_u8(a,uint32(H)))
aN=int32(*_u8(a,uint32(bj)+uint32(_consts[47])))
if aM==aN{goto O
}
J=aM-aN
i:i=k
j=base.B2i32(J==0)|h
goto b
F:B=0
goto h
P:B=0
goto h
H:A=1
aA=ax-A
if aA!=0{y=y+A
z=z+A
ax=aA
goto G
}
goto P
I:aB= *_i32(a,uint32(o))
bd= *_i32(a,uint32(aB)+16)
if bd!=2{i=k
j=h
goto b
}
aC=aB+20
aD=9173865
if aC==aD{goto Q
}
C=aC
D=aD
aE=2
R:be=int32(*_u8(a,uint32(C)))
aF=int32(*_u8(a,uint32(be)+uint32(_consts[47])))
bf=int32(*_u8(a,uint32(D)))
aG=int32(*_u8(a,uint32(bf)+uint32(_consts[47])))
if aF==aG{goto S
}
F=aF-aG
j:if F!=0{goto L
}
goto J
Q:F=0
goto j
T:F=0
goto j
S:E=1
aH=aE-E
if aH!=0{C=C+E
D=D+E
aE=aH
goto R
}
goto T
M:J=0
goto i
U:J=0
goto i
O:I=1
aO=aL-I
if aO!=0{G=G+I
H=H+I
aL=aO
goto N
}
goto U
v:q= *_i32(a,uint32(d))
bm=int32(*_u8(a,uint32(q)+4))
if bm&64!=0{g=q
goto f
}
bn= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bn+1
g=q
goto f
w:Fn38023(m,g)
a=m.M
goto e
x:bu=Fn37997(m,p)
a=m.M
Fn6484(m,b,p,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto y
z:Fn6484(m,b,9277314,2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto g
goto g
}
func Fn6518(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,aD,aE,aF,aG,N,O,aH,d,P,Q,R,s,t,aI,aJ int32
var S,b,aK,T,l,aL,c,e,u,U,v,V,W,f,h,n int32
var w,x,o,X,y,Y,j,i,Z,aa,aM,ab,ac,p,z,ad int32
var aN,aO,A,ae,B,af,ag,ah,ai,aj,ak,al,am,an,ao,C int32
var D,aP,ap,E,aQ,aq,ar,as,at,F,au,G,av,aR,aw,aS int32
var aT,q,aU,ax,H,ay,aV,aW,aX,aY,aZ,I,J,K,a0 int32
var g,az,r,aA,aB,aC,a1,a2,a3,a4,k int64
L=0
aD=m.G0
aE=m.G4
if aD-aE<65536{goto i
}
aF=m.G0
m.G0=aF-32
aG= *_i32(a,uint32(l0)+120)
if aG!=2{I=l3
J=l4
K=L
goto c
}
N= *_i32(a,uint32(l0)+124)
if N<=0{d=3
goto d
}
O=22
if O<N{d=O
goto d
}
aH= *_i32(a,uint32(l0)+124)
d=aH
d:if uint32(l4)<=4278255359{goto j
}
k:s= -72
l:t=Fn11462(m,s)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=m.G0
S=3808
b=aJ-S
m.G0=b
base.MemoryFill(m,b,int32(0),S)
Fn14812(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
T=8
l=0
base.MemoryFill(m,b+T,l,int32(180))
*_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+52)=3
aL=m.G0
c=aL-48
m.G0=c
e=c+T
g=base.I64_extend_i32_u(l4)
if 1&base.B2i32(g== -1)==0{goto m
}
r= -1
n:u=644
U=0
if U<d{goto o
}
v=U
p:if 22<=v{goto q
}
V=v
r:if d!=0{goto s
}
W=3
t:f=base.B2i32(uint64(r)<262145)*u+24030032+base.B2i32(uint64(r)<131073)*u+base.B2i32(uint64(r)<16385)*u+W*28
switch int32(-1){case 0:goto u
case 1:goto v
default:h=l
}
e:n= *_i32(a,uint32(f)+24)
w= *_i32(a,uint32(f)+8)
x= *_i32(a,uint32(f)+4)
o= *_i32(a,uint32(f))
if 536870912<uint32(h){goto f
}
if 536870912<uint64(g){goto f
}
X=h+base.I32_wrap_i64(g)
if uint32(X)<64{goto w
}
y=32-base.I32_clz(X-1)
x:if uint32(o)<uint32(y){goto y
}
Y=y
z:j=Y
A:if h==0{i=j
goto b
}
aA=int64(1)<<(uint(base.I64_extend_i32_u(j))%64)
aB=base.I64_extend_i32_u(h)
if uint64(g+aB)<=uint64(aA){i=j
goto b
}
aC=aA+aB
if 1073741823<uint64(aC){i=30
goto b
}
i=32-base.I32_clz(base.I32_wrap_i64(aC)-1)
b:Z=i+1
if uint32(w)<uint32(Z){goto B
}
aa=Z
C:aM=base.B2i32(5<uint32(n))
if 5<uint32(n){goto D
}
ab=0
E:if uint32(i)<uint32(x-aM){goto F
}
ac=x
G:p=aa
z=j
ad=ac
H:aN= *_i32(a,uint32(f)+20)
aO= *_i32(a,uint32(f)+16)
A= *_i32(a,uint32(f)+12)
if uint32(n-6)<4294967293{ai=p
goto I
}
ae=4
if uint32(A)<=uint32(ae){goto J
}
B=A
K:if 6<=uint32(B){goto L
}
af=B
M:ag=af|24
if uint32(p)<uint32(ag){goto N
}
ah=ag
O:ai=ah
I: *_i32(a,uint32(e)+24)=n
*_i32(a,uint32(e)+16)=aO
*_i32(a,uint32(e)+12)=A
*_i32(a,uint32(e)+8)=ai
*_i32(a,uint32(e)+4)=ad
aj=10
if uint32(z)<=uint32(aj){goto P
}
ak=z
Q: *_i32(a,uint32(e))=ak
al= -131072
if uint32(d)<=uint32(al){goto R
}
am=d
S:if d<0{goto T
}
an=aN
U: *_i32(a,uint32(e)+20)=an
*_i32(a,uint32(c)+36)=1
*_i64(a,uint32(c)+40)=0
ao=b+368
base.MemoryFill(m,ao,int32(0),int32(176))
if d!=0{goto V
}
C=3
W: *_i32(a,uint32(b)+412)=C
D= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+396)=D
a1= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+388)=a1
a2= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+380)=a2
a3= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+372)=a3
a4= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b)+400)=a4
aP= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+408)=aP
if uint32(D-6)<=4294967292{goto X
}
E=2
*_i32(a,uint32(b)+496)=E
aQ= *_i32(a,uint32(c)+8)
if 14<uint32(aQ){goto Y
}
aq=E
Z: *_i32(a,uint32(b)+508)=aq
F=E
g: *_i32(a,uint32(b)+504)=131072
*_i32(a,uint32(b)+452)=F
if C<10{goto aa
}
au=1
ab: *_i32(a,uint32(b)+544)=au
G=0
av=Fn14825(m,b,ao,base.I64_extend_i32_u(l4),G,G,G)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if uint32(av)<=4294967176{goto ac
}
q=av
ad:m.G0=c+48
Fn14812(m,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
k=0
*_i64(a,uint32(b)+564)=k
*_i64(a,uint32(b)+572)=k
*_i64(a,uint32(b)+580)=k
*_i64(a,uint32(b)+588)=k
ax=0
*_i32(a,uint32(b)+596)=ax
H= *_i32(a,uint32(b)+556)
*_i64(a,uint32(b)+556)=k
if H==ax{goto h
}
ay= *_i32(a,uint32(b)+724)
if ay!=0{goto ae
}
Fn38023(m,H)
a=m.M
h:m.G0=b+3808
if 4294967176<uint32(q){goto af
}
aY=Fn11463(m,t,q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
I=aY
J=q
K=1
c: *_i32(a,uint32(l2))=J
*_i32(a,uint32(l1))=I
a0=m.G0
m.G0=a0+32
return K
i:base.Wasm_trap_unreachable()
for{}
j:P=131072
if uint32(l4)<uint32(P){goto ag
}
Q=0
ah:R=int32(uint32(l4)>>8)+l4+Q
if R!=0{s=R
goto l
}
goto k
ag:Q=int32(uint32(P-l4)>>11)
goto ah
a:return 0
m:if g== -1{goto ai
}
az=0
aj:r=g+base.I64_extend_i32_u(l)+az
goto n
ai:az=0
goto aj
o:v=d
goto p
q:V=22
goto r
s:W=V
goto t
u:h=0
goto e
v:h=l
goto e
f:if g== -1{p=w
z=o
ad=x
goto H
}
j=o
goto A
w:y=6
goto x
y:Y=o
goto z
B:aa=w
goto C
D:ab= -1
goto E
F:ac=i-ab
goto G
J:B=ae
goto K
L:af=6
goto M
N:ah=p
goto O
P:ak=aj
goto Q
R:am=al
goto S
T:an=0-am
goto U
V:C=d
goto W
ak:ar= *_i32(a,uint32(c)+8)
if 16<uint32(ar){goto al
}
as=2
am: *_i32(a,uint32(b)+496)=as
if 26<uint32(ar){goto an
}
at=2
ao:F=at
goto g
X:ap=2
*_i32(a,uint32(b)+508)=ap
if 6<uint32(D){goto ak
}
*_i32(a,uint32(b)+496)=2
F=ap
goto g
Y:aq=1
goto Z
al:as=1
goto am
an:at=1
goto ao
aa:au=2
goto ab
ac:aw=0
*_i32(a,uint32(b)+552)=aw
*_i32(a,uint32(b)+548)=aw
aS=Fn14828(m,b,t,s,l3,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=aS
goto ad
ae:aV= *_i32(a,uint32(b)+728)
m.T0[ay].(func(*base.Module,int32,int32))(m,aV,H)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto h
af:Fn11415(m,t)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
I=l3
J=l4
K=L
goto c
}
func Fn6663(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,y,b,z,A,B,j,k,C,D,l,E,F,n,o,G int32
var p,H,q,I,r,J,s,d,K,t,L,g,N,u,c,O int32
var P,Q,R,S,T,U,V,v,W,w,X,Y,f,e,Z,h int32
var aa,x,ab,ac int32
var ad,ae,af int64
_=T
i=0
y=m.G0
b=y-128
m.G0=b
*_i32(a,uint32(b)+120)=i
*_i64(a,uint32(b)+24)=0
z= *_i32(a,uint32(l0)+28)
A=int32(*_u8(a,uint32(l0)+24))
B= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+4)=B
j=16
*_i32(a,uint32(b+j))=b+120
*_i32(a,uint32(b+20))=b+24
*_i32(a,uint32(b))=b+116
*_i32(a,uint32(b)+8)=b+124
*_i32(a,uint32(b)+12)=b+112
if A==8{goto d
}
k=i
e:C=Fn11539(m,z,k,8805247,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto f
}
l= *_i32(a,uint32(b)+116)
E=int32(*_u8(a,uint32(l)+8))
if E==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
d:k=l0+j
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
i:o= *_i32(a,uint32(b)+124)
G= *_i32(a,uint32(o)+16)
p=Fn6673(m,n,o+20,G,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p==0{goto j
}
r= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+32)=r
J= *_i32(a,uint32(r)+4)
if J&64!=0{goto k
}
s=262
l: *_i32(a,uint32(b)+40)=s
d=Fn11437(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i64(a,uint32(d))=111669149697
t= *_i32(a,uint32(b)+112)
ad= *_i64(a,uint32(t))
L= *_i32(a,uint32(t)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=L
*_i64(a,uint32(d)+8)=ad
*_i32(a,uint32(b)+56)=778
*_i32(a,uint32(b)+48)=d
g= *_i32(a,uint32(b)+120)
if g!=0{goto m
}
n: *_i32(a,uint32(b)+88)=4
ae= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+80)=ae
c=Fn11437(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
P=0
*_u8(a,uint32(c)+25)=uint8(P)
Q= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+20)=Q
R=int32(*_u8(a,uint32(l2)+4))
*_u8(a,uint32(c)+24)=uint8(R)
*_i32(a,uint32(b)+104)=262
*_i32(a,uint32(b)+96)=c
S= *_i32(a,uint32(l0)+28)
T=Fn12020(m,p,b+96,l1,S,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(b)+105))
if V==0{goto c
}
v= *_i32(a,uint32(b)+96)
W= *_i32(a,uint32(v))
w=W-1
*_i32(a,uint32(v))=w
if w!=0{goto c
}
X= *_i32(a,uint32(b)+96)
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:f= *_i32(a,uint32(b)+48)
e= *_i32(a,uint32(b)+112)
Z=int32(*_u8(a,uint32(b)+56))
if Z!=10{goto o
}
h= *_i32(a,uint32(f)+8)
aa= *_i32(a,uint32(f)+12)
x= *_i32(a,uint32(f)+16)
*_i32(a,uint32(e)+8)=x
*_i32(a,uint32(e)+4)=aa
*_i32(a,uint32(e))=h
if x&65280!=0{goto p
}
q:Fn13803(m,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
g:F= *_i32(a,uint32(l))
n= *_i32(a,uint32(F-8))
if n!=0{goto i
}
goto h
j:q=0
Fn10898(m,q,1,9441631,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:s=6
goto l
m: *_i32(a,uint32(b)+64)=g
N= *_i32(a,uint32(g)+4)
if N&64!=0{goto r
}
u=262
s: *_i32(a,uint32(b)+72)=u
goto n
r:u=6
goto s
o:af= *_i64(a,uint32(b)+52)
*_i64(a,uint32(e)+4)=af
*_i32(a,uint32(e))=f
goto b
p:ab= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ab+1
goto q
}
func Fn7257(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,am,an,ao,L,i,N,ap,aq,O,ar,as,P,at,Q,j int32
var u,d,au,v,k,av,R,aw,w,x,S,T,U,l,V,n int32
var W,ax,ay,g,h,o,c,X,az,p,aA,aB,aC,aD,q,aE int32
var b,Y,aF,Z,y,aG,aa,z,ab,r,s,ac,aH,aI,ad,A int32
var ae,B,t,aJ,e,aK,aL,aM,f,af,ag,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,C,aX,ah,aY,aZ,a0,a1,a2,a3,a4,ai int32
var a5,aj,a6,a7,D,ak,a8,E,F,G,H,I,a9,ba int32
var bb,al,bc,bd,J,be,bf int64
_,_,_=aO,aS,bc
K=0
am=m.G0
an=m.G4
if am-an<65536{goto m
}
ao=m.G0
m.G0=ao-32
L= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(L-16))
if i==0{goto n
}
as= *_i32(a,uint32(l0)+28)
if as!=2{goto o
}
j=l0+48
u=L-12
d= *_i32(a,uint32(u))
au=int32(*_u8(a,uint32(l0)+56))
if au==8{goto p
}
D=d
q:ak=1
if D==0{goto r
}
a8= *_i32(a,uint32(D)+4)
E=0
F=ak
G=a8+20
H=j
I=3
h:Fn11503(m,I,F,G,E,H)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c:ba=m.G0
m.G0=ba+32
return
m:base.Wasm_trap_unreachable()
for{}
n:N= *(*int32)(unsafe.Add(a,_consts[6]))
if N!=0{goto s
}
t:O=0
Fn13876(m,O,8521472,O)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
s:ap= *_i32(a,uint32(N)+16)
aq= *(*int32)(unsafe.Add(a,_consts[49]))
if ap==aq{goto c
}
goto t
a:return
o:P=2
Fn11502(m,P,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Q=0
E=Q
F=K
G=Q
H=K
I=1
goto h
p:v= *_i32(a,uint32(j))
if d==0{goto u
}
k= *_i32(a,uint32(v)+16)
if k==d{g=d
h=v
goto i
}
av=int32(*_u8(a,uint32(d)+16))
if av&1!=0{goto v
}
U=k
w:l= *_i32(a,uint32(U)+8)
V=base.B2i32(l==d)
if l==d{n=V
goto d
}
if l!=0{U=l
goto w
}
n=V
d:W=n
x:if W==0{goto y
}
ax= *_i32(a,uint32(u))
ay= *_i32(a,uint32(j))
g=ax
h=ay
i:o= *_i32(a,uint32(i))
c= *_i32(a,uint32(i)+4)
X=l0- -64
az= *_i32(a,uint32(h)+12)
if az&-1073741824==1073741824{goto z
}
b=h
A:Y= *_i32(a,uint32(b)+16)
if g==Y{e=o
goto e
}
if o!=0{goto B
}
C:Z=Y+104
al= *_i64(a,uint32(c)+8)
if al==0{goto D
}
J=al
E:y= *_i32(a,uint32(Z)+16)
aG= *_i32(a,uint32(Z)+12)
aa= *_i32(a,uint32(y+(aG|base.I32_wrap_i64(J))<<2))
if aa== -1{goto F
}
z=aa+y
ab= *_i32(a,uint32(z)+24)
if ab==c{B=z
goto j
}
r=z
s=ab
G:be= *_i64(a,uint32(r)+16)
if be!=J{goto f
}
if s==0{goto f
}
ac= *_i32(a,uint32(s)+16)
aH= *_i32(a,uint32(c)+16)
if ac!=aH{goto f
}
aI=Fn37983(m,s+20,c+20,ac)
a=m.M
if aI==0{B=r
goto j
}
f:ad= *_i32(a,uint32(r)+12)
if ad== -1{goto H
}
A=ad+y
ae= *_i32(a,uint32(A)+24)
if ae!=c{r=A
s=ae
goto G
}
B=A
j:t=B
k:if t==0{goto I
}
aJ= *_i32(a,uint32(t))
e=aJ
e:aK=Fn7256(m,e,c,g,b,8726758)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto b
}
aM= *_i32(a,uint32(e))
f=b+aM
af= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=af& -5
ag= *_i32(a,uint32(e)+36)
if ag!=0{goto J
}
K:aO=28089396
aP= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=g
aQ= *_i32(a,uint32(b)+20)
aR= *_i32(a,uint32(aQ)+24)
aS=m.T0[aR].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,c,X,i+8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[50]))=aP
L:ah=af&4
aY= *(*int32)(unsafe.Add(a,_consts[6]))
if aY==0{goto l
}
if ah==0{goto l
}
aZ=int32(*_u8(a,uint32(f)+8))
if aZ!=0{goto g
}
a0= *_i32(a,uint32(b)+12)
if 0<=a0{goto g
}
a1= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=a1|4
g:a2=int32(*_u8(a,uint32(f)+12))
if a2&4!=0{goto b
}
a3= *_i32(a,uint32(b)+12)
if 0<=a3{goto b
}
bf=int64(*_u32(a,uint32(b)+8))
a4=Fn13327(m,28089768,bf)
a=m.M
ai= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(ai)+44)
aj=a5-1
*_i32(a,uint32(ai)+44)=aj
if base.B2i32(aj==0)==0{goto b
}
Fn13496(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b:goto c
y:a7= *_i32(a,uint32(u))
D=a7
goto q
u:g=0
h=v
goto i
v:R= *_i32(a,uint32(k)+312)
if R==0{goto M
}
aw= *_i32(a,uint32(k)+328)
w=aw
x=R-1
N:S= *_i32(a,uint32(w))
T=base.B2i32(S==d)
if S==d{n=T
goto d
}
if x!=0{w=w+4
x=x-1
goto N
}
n=T
goto d
M:W=0
goto x
z:p=h
O:aA=int32(*_u8(a,uint32(p)+15))
if aA&64!=0{goto P
}
q=p
Q:aE= *_i32(a,uint32(q)+12)
if aE&-1073741824==1073741824{p=q
goto O
}
b=q
goto A
P:bb=int64(*_u32(a,uint32(p)+8))
aB=Fn13327(m,28089768,bb)
a=m.M
aC= *_i32(a,uint32(aB))
aD= *_i32(a,uint32(aC))
q=aD
goto Q
B:aF=int32(*_u8(a,uint32(o)+4))
if aF&4!=0{e=o
goto e
}
goto C
D:bc=Fn13772(m,c)
a=m.M
bd= *_i64(a,uint32(c)+8)
J=bd
goto E
F:t=0
goto k
H:t=0
goto k
I:e=0
goto e
R:aU=Fn13574(m,e,1,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+16)
C=0
Fn12023(m,aU,b,aW,C,1,X,C,C)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto L
J:aN= *_i32(a,uint32(ag)+4)
if aN!=0{goto R
}
goto K
l:if ah==0{goto b
}
goto g
r:E=18
F=ak
G=0
H=j
I=9
goto h
}
func Fn7823(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,e,b,B,C,r,D,E,h,F,k,G,s,H,I,t int32
var J,K,l,L,n,N,O,P,g,u,Q,R,S,o,T,U int32
var V,i,W,X,Y,Z,v,aa,p,ab,ac,ad,j,ae,af,ag int32
var ah,w,ai,x,aj,ak,al,f,am,an,ao,ap,aq,y,ar,z int32
var c,d int32
var A int64
q=0
e=m.G0
b=e+ -64
m.G0=b
B=int32(*_u8(a,uint32(l0)+8))
if B!=7{goto g
}
r=Fn13251(m,l2,8681544,13)
a=m.M
if r!=0{goto h
}
h=0
i:F= *_i32(a,uint32(l0))
k=Fn13251(m,F,8409561,6)
a=m.M
if k==0{goto c
}
G=int32(*_u8(a,uint32(k)+8))
if G==1{goto c
}
*_i32(a,uint32(b)+60)=8409561
s=l2+72
Fn13516(m,s,e+-4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
A=Fn7817(m,k,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
t=0
J= *_i32(a,uint32(l2)+56)
if J!=0{l=t
goto d
}
if uint64(A-2147483648)<=18446744069414584319{goto j
}
l=base.I32_wrap_i64(A)
d:Fn13519(m,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n=0
N= *_i32(a,uint32(l2)+56)
if N==n{g=n
u=l
goto e
}
c=t
d=n
b: *_i32(a,uint32(l1)+4)=d
*_i32(a,uint32(l1))=c
m.G0=b- -64
return
f:c=0
d=z
goto b
g: *_i32(a,uint32(b)+48)=8913584
Fn7818(m,l2,8635152,e+-16)
a=m.M
C=m.ExcPending
if C==0{z=q
goto f
}
a:return
h:D= *_i32(a,uint32(r))
E= *_i32(a,uint32(D))
h=base.B2i32(E==0)
goto i
e:switch u-1{case 0:goto k
case 1:goto l
case 2:goto m
default:}
*_i32(a,uint32(b))=9174152
Fn7818(m,l2,8635152,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=0
d=g
goto b
c:O= *_i32(a,uint32(l2)+128)
P= *_i32(a,uint32(O)+4)
g=q
u=P
goto e
j: *_i32(a,uint32(b)+32)=8482089
Fn7818(m,l2,8635152,e+-32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
goto d
m:ag= *_i32(a,uint32(l2)+128)
ah= *_i32(a,uint32(ag)+4)
if ah!=3{goto n
}
x=112
aj=Fn11470(m,1,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+60)=aj
Fn13516(m,l2+100,e+-4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f= *_i32(a,uint32(b)+60)
if h!=0{c=f
d=x
goto b
}
Fn7822(m,l0,f,23386576,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=3
*_u16(a,uint32(f))=uint16(an)
ao=int32(*_u8(a,uint32(f)+2))
if ao==0{goto o
}
aq=Fn37997(m,f+2)
a=m.M
y=aq
p:c=f
d=y+2
goto b
l:Y= *_i32(a,uint32(l2)+128)
Z= *_i32(a,uint32(Y)+4)
if Z!=2{goto q
}
p=32
ab=Fn11470(m,1,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+60)=ab
Fn13516(m,l2+100,e+-4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
j= *_i32(a,uint32(b)+60)
if h!=0{c=j
d=p
goto b
}
Fn7822(m,l0,j,23386432,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=2
*_u16(a,uint32(j))=uint16(af)
c=j
d=p
goto b
k:Q= *_i32(a,uint32(l2)+128)
R= *_i32(a,uint32(Q)+4)
if 2<=uint32(R-1){goto r
}
o=16
T=Fn11470(m,1,o)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+60)=T
Fn13516(m,l2+100,e+-4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i= *_i32(a,uint32(b)+60)
if h!=0{c=i
d=o
goto b
}
Fn7822(m,l0,i,23386336,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=1
*_u16(a,uint32(i))=uint16(X)
c=i
d=o
goto b
r: *_i32(a,uint32(b)+16)=1
Fn7818(m,l2,8511460,e+-48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
z=g
goto f
q:v=0
Fn7818(m,l2,8511588,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=v
d=g
goto b
n:w=0
Fn7818(m,l2,8511525,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=w
d=g
goto b
o:ap=Fn37997(m,f+3)
a=m.M
y=ap+1
goto p
}
func Fn8598(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,W,D,X,E,Y,Z,b,F,G,H,aa,g,ab,I int32
var ac,ad,ae,af,ag,e,ah,d,ai,aj,ak,J,f,al,K,L int32
var am,n,an,N,ao,O,c,ap,P,Q,aq,k,ar,as,o,at int32
var h,p,i,au,av,q,r,aw,R,ax,s,t,ay,S,u,az int32
var j,T,aA,aB,v,w,aC,U,aD,x,y,z,A,aE int32
var l,aF,aG,aH,V,aI,aJ int64
B=0
C=1
W= *_i32(a,uint32(l0)+28)
if W!=C{goto h
}
E=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==10{goto i
}
b=E
j:F=1
G=6
H=9
aa=int32(*_u8(a,uint32(b)+8))
if aa!=7{x=G
y=b
z=H
A=F
goto c
}
g= *_i32(a,uint32(b))
ab= *_i32(a,uint32(g))
if 2<=uint32(ab){goto k
}
l:ag= *_i32(a,uint32(b))
e=ag
m:ah= *_i32(a,uint32(e)+24)
if ah==0{goto a
}
d= *_i32(a,uint32(e)+20)
ai=int32(*_u8(a,uint32(e)+8))
if ai&4!=0{goto n
}
if d==0{goto a
}
ak= *_i32(a,uint32(e)+16)
O=d
c=ak+d<<5-32
o:ap=int32(*_u8(a,uint32(c+8)))
if ap==0{goto p
}
aH= *_i64(a,uint32(c))
Q=c+8
aq= *_i32(a,uint32(Q))
*_i32(a,uint32(l1)+8)=aq
*_i64(a,uint32(l1))=aH
*_i32(a,uint32(Q))=0
k= *_i32(a,uint32(b))
ar= *_i32(a,uint32(c+24))
if ar!=0{o=k
goto e
}
V= *_i64(a,uint32(c+16))
aI= *_i64(a,uint32(k)+40)
if V!=aI-1{o=k
goto e
}
*_i64(a,uint32(k)+40)=V
as= *_i32(a,uint32(b))
o=as
e:Fn13308(m,o,c)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
q:h= *_i32(a,uint32(b))
p=h+32
i= *_i32(a,uint32(h)+20)
au=int32(*_u8(a,uint32(h)+8))
if au&4!=0{goto r
}
if i!=0{goto s
}
*_i32(a,uint32(p))=0
f:az=int32(*_u8(a,uint32(l1)+8))
if az!=10{goto a
}
j= *_i32(a,uint32(l1))
T= *_i32(a,uint32(j))
if T==1{goto t
}
*_i32(a,uint32(j))=T-1
v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+8)
aC= *_i32(a,uint32(v)+12)
U= *_i32(a,uint32(v)+16)
*_i32(a,uint32(l1)+8)=U
*_i32(a,uint32(l1)+4)=aC
*_i32(a,uint32(l1))=w
if U&65280==0{goto a
}
aD= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aD+1
a:return
c:Fn11503(m,z,A,0,x,y)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
return
h:D=1
Fn11502(m,D,D)
a=m.M
X=m.ExcPending
if X==0{x=0
y=B
z=C
A=B
goto c
}
b:return
i:Z= *_i32(a,uint32(E))
b=Z+8
goto j
k:I=Fn13279(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=I
ad=int32(*_u8(a,uint32(g)+4))
if ad&64!=0{e=I
goto m
}
ae= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ae-1
af=int32(*_u8(a,uint32(b)+8))
if af!=7{x=G
y=b
z=H
A=F
goto c
}
goto l
u:J=d
f=aj+d<<4-16
l=base.I64_extend_i32_u(d-1)
v:al=int32(*_u8(a,uint32(f+8)))
if al==0{goto w
}
aF= *_i64(a,uint32(f))
L=f+8
am= *_i32(a,uint32(L))
*_i32(a,uint32(l1)+8)=am
*_i64(a,uint32(l1))=aF
*_i32(a,uint32(L))=0
n= *_i32(a,uint32(b))
aG= *_i64(a,uint32(n)+40)
if l==aG-1{goto x
}
N=n
y:Fn13307(m,N,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto q
n:if d==0{goto a
}
aj= *_i32(a,uint32(e)+16)
goto u
w:K=J-1
if K!=0{J=K
f=f-16
l=l-1
goto v
}
goto a
x: *_i64(a,uint32(n)+40)=l
an= *_i32(a,uint32(b))
N=an
goto y
p:P=O-1
if P!=0{O=P
c=c-32
goto o
}
goto a
d: *_i32(a,uint32(p))=u
goto f
g:u=i
goto d
s:ax= *_i32(a,uint32(h)+16)
s=0
t=ax+8
z:ay=int32(*_u8(a,uint32(t)))
if ay!=0{u=s
goto d
}
S=s+1
if i!=S{s=S
t=t+32
goto z
}
goto g
A:av= *_i32(a,uint32(h)+16)
q=0
r=av+8
B:aw=int32(*_u8(a,uint32(r)))
if aw!=0{u=q
goto d
}
R=q+1
if i!=R{q=R
r=r+16
goto B
}
goto g
r:if i!=0{goto A
}
*_i32(a,uint32(p))=0
goto f
t:aJ= *_i64(a,uint32(j)+8)
aA= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=aA
*_i64(a,uint32(l1))=aJ
Fn11458(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
return
}
func Fn9170(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,Z,aa,ab,c,x,ac,y,ad,n,ae,af,z,A,ag,B int32
var C,D,E,ah,d,ai,aj,ak,al,am,e,F,G,an,o,f int32
var b,ao,H,ap,aq,p,ar,I,q,J,j,k,K,as,at,L int32
var r,N,s,g,au,l,O,av,aw,P,ax,Q,ay,az,aA,aB int32
var R,aC,S,T,aD,t,h,i,aE,U,aF,u,aG,V,aH,W int32
var aI,aJ,aK,X,aL,aM,aN int32
var Y,aO,aP,v,aQ int64
_,_,_=aq,aL,aO
w=0
Z=m.G0
aa=m.G4
if Z-aa<65536{goto m
}
ab=m.G0
c=ab-16
m.G0=c
x=1
ac= *_i32(a,uint32(l0)+28)
if ac!=x{goto n
}
n=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto o
}
z=1
A=Fn11520(m,n,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if A!=0{d=A
goto f
}
B=n
C=9
D=z
E=4
p:Fn11503(m,C,D,0,E,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g:m.G0=c+16
return
m:base.Wasm_trap_unreachable()
for{}
f:ai=Fn13254(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ai
ak=Fn13254(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=ak
if d==0{goto b
}
am= *_i32(a,uint32(d)+16)
if uint32(am)<3{goto b
}
e=d+21
F=36
G=Fn37989(m,e,F)
a=m.M
an=int32(*_u8(a,uint32(G)))
if an==F{goto q
}
o=0
r:if o==0{goto b
}
f=o-e
b=Fn11462(m,(f+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
H=b+20
if f!=0{goto s
}
t:ap=0
*_u8(a,uint32(f+H))=uint8(ap)
aq=28010648
Y= *_i64(a,uint32(b)+8)
if Y==0{goto u
}
v=Y
v:p= *(*int32)(unsafe.Add(a,_consts[51]))
ar= *(*int32)(unsafe.Add(a,_consts[52]))
I= *_i32(a,uint32(p+(ar|base.I32_wrap_i64(v))<<2))
if I== -1{goto w
}
q=I+p
J= *_i32(a,uint32(q)+24)
if J==b{s=q
goto h
}
j=q
k=J
x:aQ= *_i64(a,uint32(j)+16)
if aQ!=v{goto c
}
if k==0{goto c
}
K= *_i32(a,uint32(k)+16)
as= *_i32(a,uint32(b)+16)
if K!=as{goto c
}
at=Fn37983(m,k+20,b+20,K)
a=m.M
if at==0{s=j
goto h
}
c:L= *_i32(a,uint32(j)+12)
if L== -1{goto y
}
r=L+p
N= *_i32(a,uint32(r)+24)
if N!=b{j=r
k=N
goto x
}
s=r
h:g=s
i:if g==0{goto d
}
au=int32(*_u8(a,uint32(g)+8))
if au!=13{goto d
}
l= *_i32(a,uint32(g))
if l==0{goto d
}
O= *_i32(a,uint32(l)+20)
if O==0{goto j
}
av=m.T0[O].(func(*base.Module,int32)int32)(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto j
}
d:P= *_i32(a,uint32(b)+4)
if P&64!=0{goto b
}
ax= *_i32(a,uint32(b))
Q=ax-1
*_i32(a,uint32(b))=Q
if Q!=0{goto b
}
if P&128!=0{goto z
}
Fn11415(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:Fn11551(m,l1,8701213,4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn11555(m,l1,8940039,8,8707918)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn11557(m,l1,8561775,7,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto g
n:y=1
Fn11502(m,y,y)
a=m.M
ad=m.ExcPending
if ad==0{B=w
C=x
D=w
E=0
goto p
}
a:return
o:af= *_i32(a,uint32(n))
d=af
goto f
j:R=0
aC= *_i32(a,uint32(d)+16)
if uint32(aC)<3{u=R
goto k
}
S=36
T=Fn37989(m,e,S)
a=m.M
aD=int32(*_u8(a,uint32(T)))
if aD==S{goto A
}
t=0
B:if t==0{u=R
goto k
}
h=t-e
i=Fn11462(m,(h+28)&-8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
U=i+20
if h!=0{goto C
}
D:aF=0
*_u8(a,uint32(h+U))=uint8(aF)
u=i
k:Fn11554(m,l1,8701213,4,u)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
V= *_i32(a,uint32(b)+4)
if V&64!=0{goto e
}
aH= *_i32(a,uint32(b))
W=aH-1
*_i32(a,uint32(b))=W
if W!=0{goto e
}
if V&128!=0{goto E
}
Fn11415(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e:aJ= *_i32(a,uint32(l))
Fn11555(m,l1,8940039,8,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
X= *_i32(a,uint32(l)+16)
if X!=0{goto F
}
l:Fn11557(m,l1,8561775,7,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto g
q:o=G
goto r
s:base.MemoryCopy(m,H,e,f)
goto t
u:aO=Fn13772(m,b)
a=m.M
aP= *_i64(a,uint32(b)+8)
v=aP
goto v
w:g=0
goto i
y:g=0
goto i
z:Fn38023(m,b)
a=m.M
goto b
A:t=T
goto B
C:base.MemoryCopy(m,U,e,h)
goto D
E:Fn38023(m,b)
a=m.M
goto e
F:aL=m.T0[X].(func(*base.Module,int32,int32)int32)(m,c,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto l
goto l
}
func Fn9282(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,X,aH,z,aI,aJ,Y,Z,aK,u,A,aL,aM,aa,ab,aN int32
var l,ac,ad,ae,af,ag,aO,v,ah,n,o,c,b,aP,aQ,B int32
var ai,aj,ak,aR,al,aS,C,p,aT,D,E,F,am,an,ao,G int32
var ap,H,aq,I,aU,d,ar,e,J,f,as,at,au,h,K,w int32
var aV,i,av,aW,aX,aw,aY,ax,L,N,O,P,ay,aZ,Q,az int32
var R,g,q,a0,a1,aA,aB,a2,a3,aC,j,S,x,k,r,a4 int32
var aD,a5,a6,s,t,a7,aE,a8,aF,aG,T,U,V,W,a9 int32
y=0
X= *_i32(a,uint32(l0)+28)
if X&-2!=2{goto i
}
z=l0+48
aI=int32(*_u8(a,uint32(l0)+56))
if aI==6{goto j
}
Y=1
Z=Fn11520(m,z,Y)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if Z==0{aF=z
aG=Y
goto g
}
u=Z
k:A=l0- -64
aL=int32(*_u8(a,uint32(l0)+72))
if aL==6{goto l
}
aa=2
ab=Fn11520(m,A,aa)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if ab==0{aF=A
aG=aa
goto g
}
l=ab
m:if X==2{v=0
goto d
}
ac=int32(*_u8(a,uint32(l0)+88))
if ac==3{v=1
goto d
}
ad=2
if ac!=ad{goto n
}
v=0
d:ah=20
n=l+ah
o= *_i32(a,uint32(u)+16)
c=u+ah
b= *_i32(a,uint32(l)+16)
switch b{case 0:x=c
goto e
case 1:goto o
default:}
if uint32(o)<uint32(b){goto c
}
B=c+o
if base.B2i32(1023<uint32(o))&base.B2i32(9<=uint32(b))==0{goto p
}
I=0
aU=m.G0
d=aU-1024
m.G0=d
ar=b-1
if uint32(B-c)<=uint32(ar){goto q
}
e=b+1
J= -1024
r:f=d+J
*_i32(a,uint32(f+1052))=e
*_i32(a,uint32(f+1048))=e
*_i32(a,uint32(f+1044))=e
*_i32(a,uint32(f+1040))=e
*_i32(a,uint32(f+1036))=e
*_i32(a,uint32(f+1032))=e
*_i32(a,uint32(f+1028))=e
*_i32(a,uint32(f+1024))=e
as=J+32
if as!=0{J=as
goto r
}
at=3
au=b&at
if uint32(at)<=uint32(ar){goto s
}
N=I
t:O=b-N
P=n+N
ay=au
u:aZ=int32(*_u8(a,uint32(P)))
*_i32(a,uint32(d+aZ<<2))=O
Q=1
az=ay-Q
if az!=0{O=O-Q
P=P+Q
ay=az
goto u
}
v:R=B-b
if uint32(R)<uint32(c){goto w
}
g=c
x:q=0
y:a0=int32(*_u8(a,uint32(n+q)))
a1=int32(*_u8(a,uint32(g+q)))
if a0!=a1{goto z
}
aA=q+1
if b!=aA{q=aA
goto y
}
j=g
b:m.G0=d+1024
S=j
A:if S!=0{x=S
goto e
}
c: *_i32(a,uint32(l1)+8)=2
return
f:Fn11503(m,W,U,0,V,T)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
return
i:Fn11502(m,2,3)
a=m.M
aH=m.ExcPending
if aH==0{T=y
U=y
V=y
W=1
goto f
}
a:return
g:T=aF
U=aG
V=4
W=9
goto f
j:aJ= *_i32(a,uint32(z))
u=aJ
goto k
l:aM= *_i32(a,uint32(A))
l=aM
goto m
B:v=base.B2i32(ag!=0)
goto d
n:ae=3
af=l0+80
ag=Fn11523(m,af,ae)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if ag!=2{goto B
}
T=af
U=ae
V=ad
W=9
goto f
e:k=x-c
if v!=0{goto C
}
a6= *_i32(a,uint32(u)+16)
s=a6-k
t=Fn11462(m,(s+28)&-8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
aE=t+20
if s!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
a8=0
*_u8(a,uint32(aE+s))=uint8(a8)
return
o:aP=int32(*_i8(a,uint32(n)))
aQ=Fn37982(m,c,aP,o)
a=m.M
S=aQ
goto A
p:if o-b<0{goto c
}
ai=b-2
aj=B-b
ak=1
aR=int32(*_i8(a,uint32(l)+20))
al=b-ak
aS=int32(*_u8(a,uint32(n+al)))
C=c
F:p=Fn37982(m,C,aR,aj+ak-C)
a=m.M
if p==0{goto c
}
aT=int32(*_u8(a,uint32(p+al)))
if aT==aS{goto G
}
H:aq=p+1
if uint32(aq)<=uint32(aj){C=aq
goto F
}
goto c
G:D=0
if ai==D{H=D
goto h
}
E=l+21
F=p+1
am=ai
I:an=int32(*_u8(a,uint32(E)))
ao=int32(*_u8(a,uint32(F)))
if an==ao{goto J
}
H=an-ao
h:if H==0{x=p
goto e
}
goto H
J:G=1
ap=am-G
if ap!=0{E=E+G
F=F+G
am=ap
goto I
}
H=D
goto h
q:j=I
goto b
s:h=b
K=I
K:w=n+K
aV=int32(*_u8(a,uint32(w)))
i=2
*_i32(a,uint32(d+aV<<(uint(i)%32)))=h
av=1
aW=int32(*_u8(a,uint32(w+av)))
*_i32(a,uint32(d+aW<<(uint(i)%32)))=h-av
aX=int32(*_u8(a,uint32(w+i)))
*_i32(a,uint32(d+aX<<(uint(i)%32)))=h-i
aw=3
aY=int32(*_u8(a,uint32(w+aw)))
*_i32(a,uint32(d+aY<<(uint(i)%32)))=h-aw
ax=4
L=K+ax
if b&-4!=L{h=h-ax
K=L
goto K
}
if au==0{goto v
}
N=L
goto t
w:j=0
goto b
L:j=aB
goto b
z:if b==q{goto M
}
aB=0
if g==R{j=aB
goto b
}
a2=int32(*_u8(a,uint32(g+b)))
a3= *_i32(a,uint32(d+a2<<2))
aC=g+a3
if uint32(aC)<=uint32(R){g=aC
goto x
}
goto L
M:j=g
goto b
C:r=Fn11462(m,(k+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(r)+16)=k
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
aD=r+20
if k!=0{goto N
}
O: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=r
a5=0
*_u8(a,uint32(k+aD))=uint8(a5)
return
N:base.MemoryCopy(m,aD,c,k)
goto O
D:base.MemoryCopy(m,aE,x,s)
goto E
}
func Fn9295(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,aV,n,V,aW,A,aX,aY,W,X,aZ,i,B,a0,a1,Y int32
var Z,a2,o,a3,C,a4,aa,a5,a6,ab,a7,ac,a8,D,ad,t int32
var ae,af,a9,e,c,b,r,ba,ag,E,u,bb,ah,F,G,ai int32
var aj,ak,al,bc,am,bd,an,ao,H,v,be,ap,f,bf,I,J int32
var K,aq,ar,as,L,at,N,w,bg,d,x,g,O,h,au,av int32
var y,aw,bh,ax,P,ay,az,aA,aB,Q,j,R,z,aC,bi,p int32
var bj,aD,bk,bl,aE,aF,k,s,bm,bn,aG,bo,bp,aH,q,S int32
var T,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,bq int32
var aR,aS,br,l,aT,aU int64
U=0
aR=0
aV=m.G0
n=aV-16
m.G0=n
*_i64(a,uint32(n)+8)=aR
V= *_i32(a,uint32(l0)+28)
if V&-2!=2{goto o
}
A=l0+48
aX=int32(*_u8(a,uint32(l0)+56))
if aX==6{goto p
}
W=1
X=Fn11520(m,A,W)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if X==0{aI=A
aJ=W
goto g
}
i=X
q:B=l0- -64
a0=int32(*_u8(a,uint32(l0)+72))
if a0==6{goto r
}
Y=2
Z=Fn11520(m,B,Y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if Z==0{aI=B
aJ=Y
goto g
}
o=Z
s:if V==2{goto t
}
C=l0+80
a4=int32(*_u8(a,uint32(l0)+88))
if a4==4{goto u
}
aa=3
a5=Fn11526(m,C,n+8,aa)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{aK=C
aL=aa
aM=0
goto h
}
br= *_i64(a,uint32(n)+8)
l=br
v:if 0<=l{goto w
}
if l!=int64(-9223372036854775807-1){goto x
}
y:Fn11511(m,3,9526658,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c:m.G0=n+16
return
i:Fn11503(m,aQ,aP,0,aN,aO)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto c
o:Fn11502(m,2,3)
a=m.M
aW=m.ExcPending
if aW==0{aN=0
aO=U
aP=U
aQ=1
goto i
}
a:return
h:aN=aM
aO=aK
aP=aL
aQ=9
goto i
g:aK=aI
aL=aJ
aM=4
goto h
p:aY= *_i32(a,uint32(A))
i=aY
goto q
r:a1= *_i32(a,uint32(B))
o=a1
goto s
d:r=o+20
switch b{case 0:T=e
goto e
case 1:goto z
default:}
G=e-c
ai=0
if ai<G{goto A
}
aj=ai
B:if uint32(aj)<uint32(b){goto f
}
if base.B2i32(1023<G)&base.B2i32(3<=uint32(b))==0{goto C
}
w=0
bg=m.G0
d=bg-1024
m.G0=d
x=b-1
if uint32(e-c)<=uint32(x){q=w
goto b
}
g=b+1
O= -1024
D:h=O+d
*_i32(a,uint32(h+1052))=g
*_i32(a,uint32(h+1048))=g
*_i32(a,uint32(h+1044))=g
*_i32(a,uint32(h+1040))=g
*_i32(a,uint32(h+1036))=g
*_i32(a,uint32(h+1032))=g
*_i32(a,uint32(h+1028))=g
*_i32(a,uint32(h+1024))=g
au=O+32
if au!=0{O=au
goto D
}
if x<0{goto j
}
av=b&3
if av!=0{goto E
}
az=b
aA=x
F:if uint32(x)<3{goto j
}
Q=az
R=aA-3
aB=Q
j=R
G:z=r+j
aC=3
bi=int32(*_u8(a,uint32(z+aC)))
p=2
*_i32(a,uint32(d+bi<<(uint(p)%32)))=aB
bj=int32(*_u8(a,uint32(z+p)))
*_i32(a,uint32(d+bj<<(uint(p)%32)))=j+aC
aD=1
bk=int32(*_u8(a,uint32(z+aD)))
*_i32(a,uint32(d+bk<<(uint(p)%32)))=j+p
bl=int32(*_u8(a,uint32(z)))
*_i32(a,uint32(d+bl<<(uint(p)%32)))=j+aD
aE=j-4
if aE!= -4{Q=j
R=aE
aB=Q
j=R
goto G
}
j:aF=e-b
if uint32(aF)<uint32(c){q=w
goto b
}
k=aF
H:s=0
I:bm=int32(*_u8(a,uint32(r+s)))
bn=int32(*_u8(a,uint32(s+k)))
if bm!=bn{goto J
}
aG=s+1
if b!=aG{s=aG
goto I
}
q=k
b:m.G0=d+1024
S=q
K:if S!=0{T=S
goto e
}
f: *_i32(a,uint32(l1)+8)=2
goto c
k:af=i+20
a9= *_i32(a,uint32(o)+16)
e=af+ae
c=af+base.I32_wrap_i64(aU)
b=a9
goto d
t:a3= *_i32(a,uint32(i)+16)
ae=a3
aU=aR
goto k
u:aS= *_i64(a,uint32(C))
*_i64(a,uint32(n)+8)=aS
l=aS
goto v
w:ab= *_i32(a,uint32(i)+16)
if uint64(l)<=uint64(base.I64_extend_i32_u(ab)){ae=ab
aU=l
goto k
}
Fn11511(m,3,9526658,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
L:D=i+20
ad=D+ac
t= *_i32(a,uint32(o)+16)
if uint64(aT)<uint64(base.I64_extend_i32_u(t)){e=ad
c=D
b=t
goto d
}
e=ad+base.I32_wrap_i64(l)+t
c=D
b=t
goto d
x:aT=0-l
ac= *_i32(a,uint32(i)+16)
if uint64(aT)<=uint64(base.I64_extend_i32_u(ac)){goto L
}
goto y
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(T-i-20)
goto c
z:ba=int32(*_i8(a,uint32(r)))
ag=e-c
E=0
if ag==E{F=E
goto l
}
u=ag
M:bb=int32(*_u8(a,uint32(u+(c-1))))
if ba&255!=bb{goto N
}
F=c+u-1
l:S=F
goto K
N:ah=u-1
if ah!=0{u=ah
goto M
}
F=E
goto l
A:aj=G
goto B
C:ak=1
al=b-2
bc=int32(*_i8(a,uint32(o)+20))
am=b-ak
bd=int32(*_u8(a,uint32(r+am)))
an=e-b
O:ao=an+(ak-c)
H=0
if ao==H{f=H
goto m
}
v=ao
P:be=int32(*_u8(a,uint32(v+(c-1))))
if bc&255!=be{goto Q
}
f=c+v-1
m:if f==0{goto f
}
bf=int32(*_u8(a,uint32(f+am)))
if bf==bd{goto R
}
S:if uint32(c)<=uint32(f){an=f-1
goto O
}
goto f
Q:ap=v-1
if ap!=0{v=ap
goto P
}
f=H
goto m
R:I=0
if al==I{N=I
goto n
}
J=o+21
K=f+1
aq=al
T:ar=int32(*_u8(a,uint32(J)))
as=int32(*_u8(a,uint32(K)))
if ar==as{goto U
}
N=ar-as
n:if N==0{T=f
goto e
}
goto S
U:L=1
at=aq-L
if at!=0{J=J+L
K=K+L
aq=at
goto T
}
N=I
goto n
E:y=b
aw=av
V:bh=int32(*_u8(a,uint32(y+(r-1))))
*_i32(a,uint32(d+bh<<2))=y
ax=1
P=y-ax
ay=aw-ax
if ay!=0{y=P
aw=ay
goto V
}
az=P
aA=P-1
goto F
W:q=w
goto b
J:if b==s{goto X
}
if c==k{q=w
goto b
}
bo=int32(*_u8(a,uint32(k-1)))
bp= *_i32(a,uint32(d+bo<<2))
aH=k-bp
if uint32(c)<=uint32(aH){k=aH
goto H
}
goto W
X:q=k
goto b
}
func Fn9431(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,Y,E,Z,p,aa,ab,F,G,ac,H,I,J,K,ad int32
var q,L,h,N,d,ae,r,s,i,j,t,u,af,v,k,w int32
var O,b,g,P,ag,x,Q,y,ah,l,ai,R,aj,ak,al,am int32
var an,ao,S,T,z,n,A,B,c,f,e,ap,aq,U,ar,as int32
var V,at,au,av,aw,ax,ay,az,o,W,aA,aB,X int32
C=0
D=1
Y= *_i32(a,uint32(l0)+28)
if Y!=D{goto f
}
p=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa==6{goto g
}
F=1
G=Fn11520(m,p,F)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if G!=0{q=G
goto d
}
H=p
I=9
J=F
K=4
h:Fn11503(m,I,J,0,K,H)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
d:L=q+20
h= *_i32(a,uint32(q)+16)
if h!=0{goto i
}
j:o=0
k:if o==0{goto l
}
*_i32(a,uint32(l1))=o
aB= *_i32(a,uint32(o)+4)
if aB&64!=0{goto m
}
X=262
n: *_i32(a,uint32(l1)+8)=X
return
f:E=1
Fn11502(m,E,E)
a=m.M
Z=m.ExcPending
if Z==0{H=C
I=D
J=C
K=0
goto h
}
a:return
g:ab= *_i32(a,uint32(p))
q=ab
goto d
i:N=base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(h),float64(0.75))))
d=Fn11462(m,(N+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(d)+16)=N
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
r=L+h
s=d+20
i=L
j=s
t=0
o:u=i+1
af=int32(*_u8(a,uint32(i)))
v=af&63
if v==32{goto p
}
k=v^32
if uint32(h)<uint32(k){goto b
}
if v==13{goto q
}
w=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(k),float64(1.33))))
r:O=u+w
if uint32(r)<uint32(O){goto b
}
if 0<w{goto s
}
z=u
n=j
t:A=t+k
if uint32(k)<45{goto u
}
B=z+1
if uint32(B)<uint32(r){i=B
j=n
t=A
goto o
}
c=B
f=n
e=A
e:if uint32(e)<=uint32(f-s){goto c
}
ap=int32(*_u8(a,uint32(c)+1))
aq=int32(*_u8(a,uint32(c)))
U=2
ar=int32(uint32(ap)>>4)&3|aq<<(uint(U)%32)^130
*_u8(a,uint32(f))=uint8(ar)
if uint32(e)<uint32(U){goto c
}
as=int32(*_u8(a,uint32(c)+2))
V=2
at=int32(*_u8(a,uint32(c)+1))
au=int32(uint32(as)>>(uint(V)%32))&15|at<<4^8
*_u8(a,uint32(f)+1)=uint8(au)
if e==V{goto c
}
av=int32(*_u8(a,uint32(c)+3))
aw=int32(*_u8(a,uint32(c)+2))
ax=av&63|aw<<6^32
*_u8(a,uint32(f)+2)=uint8(ax)
c: *_i32(a,uint32(d)+16)=e
ay=0
*_u8(a,uint32(e+s))=uint8(ay)
o=d
goto k
b:Fn11415(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto j
p:c=u
f=j
e=t
goto e
q:w=60
goto r
s:b=i+2
g=j
v:P=b+3
if uint32(r)<uint32(P){goto b
}
ag=int32(*_u8(a,uint32(b)))
x=4
Q=3
y=1
ah=int32(*_u8(a,uint32(b-y)))
l=2
ai=int32(uint32(ag)>>(uint(x)%32))&Q|ah<<(uint(l)%32)^130
*_u8(a,uint32(g))=uint8(ai)
R=b+y
aj=int32(*_u8(a,uint32(R)))
ak=int32(*_u8(a,uint32(b)))
al=int32(uint32(aj)>>(uint(l)%32))&15|ak<<(uint(x)%32)^8
*_u8(a,uint32(g+y))=uint8(al)
am=int32(*_u8(a,uint32(b+l)))
an=int32(*_u8(a,uint32(R)))
ao=am&63|an<<6^32
*_u8(a,uint32(g+l))=uint8(ao)
S=b+x
T=g+Q
if uint32(P)<uint32(O){b=S
g=T
goto v
}
z=S-1
n=T
goto t
u:c=z
f=n
e=A
goto e
l:W=0
Fn10898(m,W,2,8849479,W)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
m:X=6
goto n
}
func Fn9532(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,Y,p,q,w,Z,r,aa,x,y,ab,z,s,ac,ad,A int32
var t,B,ae,C,D,af,ag,c,d,E,u,F,G,H,I,ah int32
var J,K,g,L,N,O,P,Q,R,ai,h,i,j,k,aj,e int32
var l,n,o,S,T,v,ak,U,al,am,an,ao,f,V,ap,aq int32
var ar,as,W,at,au,av,aw,ax,ay,az,aA,aB,X,aC int32
_,_=an,ar
b=0
Y=m.G0
p=Y-16
m.G0=p
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967291{goto i
}
r=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa!=6{goto j
}
z= *_i32(a,uint32(r))
if z!=0{s=z
goto f
}
A=0
k:if q==1{goto l
}
t=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B!=6{goto m
}
ag= *_i32(a,uint32(t))
c=b
d=ag
e:if uint32(q)<3{goto n
}
u=l0+80
F=0
G=int32(*_u8(a,uint32(l0)+88))
if G!=6{goto o
}
J= *_i32(a,uint32(u))
if J==0{g=F
goto g
}
K=J
p:g=K+20
g:L=0
if q!=4{e=L
l=g
n=c
o=d
goto b
}
N=int32(*_u8(a,uint32(l0)+104))
if N==3{goto q
}
O=2
if N==O{e=L
l=g
n=c
o=d
goto b
}
P=4
Q=l0+96
R=Fn11523(m,Q,P)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if R!=2{goto r
}
h=9
i=Q
j=O
k=P
c:Fn11503(m,h,k,0,j,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:m.G0=p+16
return
b:S=A+20
T=0
v=Fn11241(m,S,9137603,e,T,T)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if v!=0{goto s
}
t: *_i32(a,uint32(p))=S
if e!=0{goto u
}
V=9844351
v: *_i32(a,uint32(p)+4)=V
Fn10898(m,0,2,8605347,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
r:e=base.B2i32(R!=0)
l=g
n=c
o=d
goto b
i:w=1
Fn11502(m,w,4)
a=m.M
Z=m.ExcPending
if Z==0{h=w
i=b
j=b
k=b
goto c
}
a:return
f:ac= *_i32(a,uint32(s)+16)
ad=Fn37997(m,s+20)
a=m.M
if ac==ad{A=s
goto k
}
h=9
i=r
j=16
k=1
goto c
j:x=1
y=Fn11520(m,r,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if y!=0{s=y
goto f
}
h=9
i=r
j=16
k=x
goto c
l:e=0
l=b
n=b
o=b
goto b
m:switch B-1{case 0:c=b
d=b
goto e
default:case 6:goto w
}
C=2
D=Fn11520(m,t,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D!=0{c=b
d=D
goto e
}
h=9
i=t
j=27
k=C
goto c
w:ae= *_i32(a,uint32(t))
c=ae
d=b
goto e
n:E=0
e=E
l=E
n=c
o=d
goto b
o:if G==1{g=F
goto g
}
H=3
I=Fn11520(m,u,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if I!=0{K=I
goto p
}
h=9
i=u
j=5
k=H
goto c
q:e=1
l=g
n=c
o=d
goto b
x:aq= *(*int32)(unsafe.Add(a,_consts[53]))
ar=Fn11547(m,l1,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
W= *_i32(a,uint32(l1))
at= *_i32(a,uint32(W-4))
au= *_i32(a,uint32(at))
av=Fn9527(m,au,o,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto y
}
h:Fn13803(m,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
z:aA=int32(*_u8(a,uint32(f)+4))
if aA&64!=0{goto d
}
aB= *_i32(a,uint32(f))
X=aB-1
*_i32(a,uint32(f))=X
if X!=0{goto d
}
Fn11415(m,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
s:U=Fn11229(m,v,-1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[36]))
an=Fn11207(m,v,3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if U!=0{goto A
}
f=am
B:if f!=0{goto x
}
goto t
A:f=U
goto B
u:V=9527026
goto v
y:ax=Fn9528(m,W-16,f,l)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto z
}
goto h
goto h
}
func Fn10376(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,b,D,E,F,G,p,H,I,J,q,l,r,K,d,L int32
var s,t,N,O,n,f,P,Q,u,c,e,R,S,T,j,U int32
var V,g,W,v,w,x,y,X,Y,o,z,Z,k,aa,A,h int32
var i,ab,B,ac,ad int32
C=m.G0
b=C-32
m.G0=b
D=1
*_u8(a,uint32(b)+31)=uint8(D)
E= *_i32(a,uint32(l0)+28)
F=int32(*_u8(a,uint32(l0)+24))
G= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+31
if F==8{goto i
}
p=0
j:H=Fn11539(m,E,p,9136265,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H== -1{goto a
}
J= *_i32(a,uint32(b)+24)
q= *_i32(a,uint32(J))
l= *_i32(a,uint32(q-8))
if l==0{goto k
}
d= *_i32(a,uint32(q-4))
if l2==0{goto c
}
if d!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
L= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l1))=L
a:m.G0=b+32
return
i:p=l0+16
goto j
b:return
k:r=0
Fn13876(m,r,8520852,r)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto a
c:if l==0{n= -1
goto d
}
s=0
t= *_i32(a,uint32(l))
if t==s{n=s
goto d
}
N=Fn15551(m,t)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
n=N
d:if d==0{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(n)
goto a
}
f= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(b)+31))
if P==1{goto l
}
if f==0{goto e
}
h= *_i32(a,uint32(f)+16)
if h==0{goto e
}
i=Fn11476(m,h,1,24)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if i==0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if h!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
ac=0
*_u8(a,uint32(h+B))=uint8(ac)
goto a
l:if f!=0{goto o
}
Z= *(*int32)(unsafe.Add(a,_consts[36]))
k=Z
f: *_i32(a,uint32(l1))=k
aa= *_i32(a,uint32(k)+4)
if aa&64!=0{goto p
}
A=262
q: *_i32(a,uint32(l1)+8)=A
goto a
o:Q= *_i32(a,uint32(f)+16)
u=0
*_u8(a,uint32(f+Q)+20)=uint8(u)
c= *_i32(a,uint32(d))
if c!=0{goto r
}
z=u
s: *_i32(a,uint32(d))=0
k=z
goto f
r:e= *_i32(a,uint32(c)+16)
R= *_i32(a,uint32(d)+4)
if uint32(R)<=uint32(e){goto t
}
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{goto g
}
T= *_i32(a,uint32(c))
if T!=1{goto g
}
j=Fn11467(m,c,1,e,24)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=e
V= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=V& -513
o=j
h: *_i32(a,uint32(d)+4)=e
z=o
goto s
t: *_i32(a,uint32(d))=0
k=c
goto f
g:g=Fn11462(m,(e+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
v= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(v){goto u
}
w=v
v:x=w+1
if x!=0{goto w
}
x:X=int32(*_u8(a,uint32(c)+4))
if X&64!=0{o=g
goto h
}
Y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=Y-1
o=g
goto h
u:w=e
goto v
w:y=20
base.MemoryCopy(m,g+y,c+y,x)
goto x
p:A=6
goto q
e: *_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(l1))=ad
goto a
m:base.MemoryCopy(m,B,f+20,h)
goto n
}
func Fn11429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,f,k,g,O,b,t,u,l,P,v,Q,d,h,R,w int32
var n,x,S,T,U,y,V,z,i,W,A,B,e,X,Y,o int32
var C,Z,p,aa,ab,ac,D,q,E,ad,ae,af,r,ag,s,F int32
var G,H,I,J,j,ah,K,L,ai,aj,c,ak,al int32
_=X
N=m.G0
f=N-16
m.G0=f
k= *_i32(a,uint32(l0)+176)
if k!=0{goto f
}
g:Fn11412(m,9034478)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn11421(m,l0,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn11412(m,9034478)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:if uint32(l2)<2093057{goto c
}
d=(l2+u)&(0-t)
if b==d{goto j
}
if uint32(d)<uint32(b){goto k
}
B= *_i32(a,uint32(l0)+148)
e=d-b
if base.B2i32(uint32(l)<=uint32(B))&base.B2i32(uint32(e)<=uint32(B-l))!=0{goto e
}
X=Fn11416(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
o= *_i32(a,uint32(l0)+148)
C=int32(*_u8(a,uint32(l0)+172))
Z= *_i32(a,uint32(l0)+152)
p= *_i32(a,uint32(l0)+140)
if base.B2i32(C&1==0)&base.B2i32(uint32(Z-p)<uint32(e))!=0{goto h
}
if base.B2i32(uint32(e)<=uint32(o-p))&base.B2i32(uint32(p)<=uint32(o))!=0{goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[55]))
if aa==0{goto l
}
D=C
m:if D!=0{c=0
goto b
}
e:q= *_i32(a,uint32(l0)+4)
if q==0{goto c
}
E= *_i32(a,uint32(q)+12)
if E==0{goto c
}
ad=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,q,l1,b,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto c
}
af= *_i32(a,uint32(l0)+140)
r=af+e
*_i32(a,uint32(l0)+140)=r
ag= *_i32(a,uint32(l0)+8)
s=ag+e
*_i32(a,uint32(l0)+8)=s
F= *_i32(a,uint32(l0)+144)
if uint32(r)<uint32(F){goto n
}
G=r
o: *_i32(a,uint32(l0)+144)=G
H= *_i32(a,uint32(l0)+12)
if uint32(s)<uint32(H){goto p
}
I=s
q: *_i32(a,uint32(l0)+12)=I
J= *_i32(a,uint32(l0)+176)
if J==0{c=l1
goto b
}
j=J
r:ah= *_i32(a,uint32(j))
if l1==ah{goto s
}
K= *_i32(a,uint32(j)+8)
if K!=0{j=K
goto r
}
c=l1
b:m.G0=f+16
return c
f:g=k
t:O= *_i32(a,uint32(g))
if l1==O{goto u
}
v= *_i32(a,uint32(g)+8)
if v!=0{g=v
goto t
}
goto g
u:b= *_i32(a,uint32(g)+4)
if b==0{goto d
}
t= *(*int32)(unsafe.Add(a,_consts[56]))
u=t-1
if u&b!=0{goto d
}
l= *_i32(a,uint32(l0)+140)
if uint32(b)<=uint32(l){goto i
}
Fn11412(m,9034478)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
c:if uint32(b)<uint32(l3){goto v
}
L=l3
w:ai=Fn11430(m,l0,l1,l2,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
goto b
j:h=k
x:R= *_i32(a,uint32(h))
if l1==R{goto y
}
w= *_i32(a,uint32(h)+8)
if w!=0{h=w
goto x
}
c=l1
goto b
y: *_i32(a,uint32(h)+4)=b
c=l1
goto b
k:n= *_i32(a,uint32(l0)+4)
if n==0{goto c
}
x= *_i32(a,uint32(n)+8)
if x==0{goto c
}
S=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,l1,b,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto c
}
U= *_i32(a,uint32(l0)+140)
y=b-d
*_i32(a,uint32(l0)+140)=U-y
V= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=V-y
z= *_i32(a,uint32(l0)+176)
if z==0{c=l1
goto b
}
i=z
z:W= *_i32(a,uint32(i))
if l1==W{goto A
}
A= *_i32(a,uint32(i)+8)
if A!=0{i=A
goto z
}
c=l1
goto b
A: *_i32(a,uint32(i)+4)=d
c=l1
goto b
l: *_i32(a,uint32(f)+4)=e
*_i32(a,uint32(f))=o
Fn11419(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(l0)+172))
D=ac
goto m
n:G=F
goto o
p:I=H
goto q
s: *_i32(a,uint32(j)+4)=d
c=l1
goto b
v:L=b
goto w
}
func Fn11799(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,b,W,C,X,i,Y,p,Z,D,j,d,aa,E,ab,q int32
var r,F,G,H,k,I,l,J,ac,n,ad,K,ae,s,af,ag int32
var c,t,ah,e,ai,aj,u,ak,v,w,al,L,x,y,z,N int32
var O,P,A,Q,B,am,an,f,ao,ap,aq,ar,as,at,o,R int32
var au,av,aw,g,ax,ay,az,h,S,aA,T,aB,U,aC,aD,aE int32
var aF int32
V=m.G0
b=V-128
m.G0=b
*_i32(a,uint32(b)+12)=0
W= *_i32(a,uint32(l0)+28)
if W!=1{goto i
}
p=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z!=8{goto f
}
D= *_i32(a,uint32(p))
j= *_i32(a,uint32(D)+16)
d= *(*int32)(unsafe.Add(a,_consts[57]))
if j!=d{goto j
}
n=D
k:ad= *_i32(a,uint32(l0)+52)
K= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=K
*_i32(a,uint32(l1)+4)=ad
*_i32(a,uint32(l1))=n
if K&65280==0{goto a
}
ae= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ae+1
a:m.G0=b+128
return
i:C=1
Fn11502(m,C,C)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
Y=m.ExcPending
if Y==0{goto a
}
b:return
f:s=0
af=Fn11607(m,p,s,s,s,b+108,b+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af==0{goto c
}
c= *_i32(a,uint32(b)+108)
t= *_i32(a,uint32(c)+4)
if t&262144==0{goto l
}
e= *_i32(a,uint32(b)+120)
if e==0{goto d
}
ai= *_i32(a,uint32(e)+16)
aj= *(*int32)(unsafe.Add(a,_consts[57]))
if ai!=aj{goto d
}
u= *_i32(a,uint32(c)+8)
ak= *(*int32)(unsafe.Add(a,_consts[58]))
v= *_i32(a,uint32(ak)+100)
if u!=v{goto m
}
n:am= *_i32(a,uint32(e))
*_i32(a,uint32(e))=am+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
Fn13573(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
j:aa=int32(*_u8(a,uint32(d)+16))
if aa&1!=0{goto o
}
H=j
p:k= *_i32(a,uint32(H)+8)
I=base.B2i32(k==d)
if k==d{l=I
goto e
}
if k!=0{H=k
goto p
}
l=I
e:J=l
q:if J==0{goto f
}
ac= *_i32(a,uint32(p))
n=ac
goto k
o:E= *_i32(a,uint32(j)+312)
if E==0{goto r
}
ab= *_i32(a,uint32(j)+328)
q=ab
r=E-1
s:F= *_i32(a,uint32(q))
G=base.B2i32(F==d)
if F==d{l=G
goto e
}
if r!=0{q=q+4
r=r-1
goto s
}
l=G
goto e
r:J=0
goto q
c:U= *_i32(a,uint32(b)+12)
if U!=0{goto t
}
Fn13878(m,8952954,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto a
g:au= *_i32(a,uint32(b)+116)
av= *_i32(a,uint32(b)+120)
Fn11794(m,l1,o,R,au,av,1,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
g= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(g)+52)
*_i32(a,uint32(g)+52)=ax|8388608
ay= *_i32(a,uint32(g)+204)
if ay==0{goto u
}
v:if o!=b+16{goto a
}
h= *_i32(a,uint32(o)+8)
S= *_i32(a,uint32(h)+4)
if S&64!=0{goto a
}
aA= *_i32(a,uint32(h))
T=aA-1
*_i32(a,uint32(h))=T
if T!=0{goto a
}
if S&128!=0{goto w
}
Fn11415(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto a
l:ah= *_i32(a,uint32(c)+12)
o=c
R=ah
goto g
d:f= *_i32(a,uint32(c)+12)
if f==0{goto c
}
if t&16!=0{goto x
}
ap= *_i32(a,uint32(f)+256)
if ap==0{goto c
}
y:base.MemoryFill(m,b+16,int32(0),int32(92))
*_i32(a,uint32(b)+72)=8738
*_i32(a,uint32(b)+20)=t&2064
aq=1
*_u8(a,uint32(b)+16)=uint8(aq)
*_i32(a,uint32(b)+28)=f
ar= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=ar
as= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+48)=as
Fn13573(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
o=b+16
R=f
goto g
m:w= *_i32(a,uint32(u)+16)
al= *_i32(a,uint32(v)+16)
if w!=al{goto d
}
L=20
x=0
if w==x{B=x
goto h
}
y=u+L
z=v+L
N=w
z:O=int32(*_u8(a,uint32(y)))
P=int32(*_u8(a,uint32(z)))
if O==P{goto A
}
B=O-P
h:if B!=0{goto d
}
goto n
A:A=1
Q=N-A
if Q!=0{y=y+A
z=z+A
N=Q
goto z
}
B=x
goto h
x:ao= *_i32(a,uint32(f)+260)
if ao!=0{goto y
}
goto c
u:az= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=az|16
goto v
w:Fn38023(m,h)
a=m.M
goto a
t: *_i32(a,uint32(b))=U
Fn13878(m,8627918,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(b)+12)
Fn11415(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto a
goto a
}
func Fn12098(m*base.Module,l0 int32){a:=m.M
var h,k,T,j,n,U,b,V,o,W,p,X,q,Y,r,s int32
var Z,t,u,aa,e,v,ab,ac,c,ad,w,ae,x,af,y,ag int32
var z,A,ah,f,B,ai,C,aj,D,E,i,F,ak,d,al,G int32
var am,H,an,I,ao,J,K,ap,g,L,aq,N,ar,O,P,Q int32
var as,R,S,at,l,au,av int32
h= *_i32(a,uint32(l0)+20)
if h==0{goto g
}
k= *_i32(a,uint32(l0)+16)
T=int32(*_u8(a,uint32(l0)+8))
if T&16!=0{goto i
}
aa= *_i32(a,uint32(l0)+24)
if aa!=h{goto j
}
i=k
F=h<<5
k:ak=int32(*_u8(a,uint32(i+9)))
if ak==0{goto c
}
d= *_i32(a,uint32(i))
al= *_i32(a,uint32(d))
G=al-1
*_i32(a,uint32(d))=G
if G==0{goto l
}
H= *_i32(a,uint32(d)+4)
if H==26{goto m
}
J=d
K=H
n:if K&-1008!=0{goto c
}
Fn13207(m,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:g= *_i32(a,uint32(i+24))
if g==0{goto d
}
L= *_i32(a,uint32(g)+4)
if L&64!=0{goto d
}
aq= *_i32(a,uint32(g))
N=aq-1
*_i32(a,uint32(g))=N
if N!=0{goto d
}
if L&128!=0{goto o
}
Fn11415(m,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d:O=32
P=F-O
if P!=0{i=i+O
F=P
goto k
}
h:Q=0
as= *_i32(a,uint32(l0)+12)
R=as<<2
S=Q-R
if S==Q{goto g
}
at= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,at+R,int32(255),S)
g: *_i64(a,uint32(l0)+40)=int64(-9223372036854775807-1)
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+32)=0
l= *(*int32)(unsafe.Add(a,_consts[59]))
au= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(au)<=uint32(l){goto p
}
*_i32(a,uint32(l))=l0
*(*int32)(unsafe.Add(a,_consts[59]))=l+4
return
i:j=k
n=h<<5
q:U=int32(*_u8(a,uint32(j+9)))
if U==0{goto e
}
b= *_i32(a,uint32(j))
V= *_i32(a,uint32(b))
o=V-1
*_i32(a,uint32(b))=o
if o==0{goto r
}
p= *_i32(a,uint32(b)+4)
if p==26{goto s
}
r=b
s=p
t:if s&-1008!=0{goto e
}
Fn13207(m,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:t=32
u=n-t
if u!=0{j=j+t
n=u
goto q
}
goto h
r:Fn13802(m,b)
a=m.M
W=m.ExcPending
if W==0{goto e
}
a:return
s:X=int32(*_u8(a,uint32(b)+17))
if X&2==0{goto e
}
q= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(q)+4)
r=q
s=Y
goto t
j:e=k
v=h<<5
u:ab=int32(*_u8(a,uint32(e+8)))
if ab==0{goto b
}
ac=int32(*_u8(a,uint32(e+9)))
if ac==0{goto f
}
c= *_i32(a,uint32(e))
ad= *_i32(a,uint32(c))
w=ad-1
*_i32(a,uint32(c))=w
if w==0{goto v
}
x= *_i32(a,uint32(c)+4)
if x==26{goto w
}
z=c
A=x
x:if A&-1008!=0{goto f
}
Fn13207(m,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f:f= *_i32(a,uint32(e+24))
if f==0{goto b
}
B= *_i32(a,uint32(f)+4)
if B&64!=0{goto b
}
ai= *_i32(a,uint32(f))
C=ai-1
*_i32(a,uint32(f))=C
if C!=0{goto b
}
if B&128!=0{goto y
}
Fn11415(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:D=32
E=v-D
if E!=0{e=e+D
v=E
goto u
}
goto h
v:Fn13802(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto f
w:af=int32(*_u8(a,uint32(c)+17))
if af&2==0{goto f
}
y= *_i32(a,uint32(c)+8)
ag= *_i32(a,uint32(y)+4)
z=y
A=ag
goto x
y:Fn38023(m,f)
a=m.M
goto b
l:Fn13802(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
m:an=int32(*_u8(a,uint32(d)+17))
if an&2==0{goto c
}
I= *_i32(a,uint32(d)+8)
ao= *_i32(a,uint32(I)+4)
J=I
K=ao
goto n
o:Fn38023(m,g)
a=m.M
goto d
p:Fn13315(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return
}
func Fn12104(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,q,g,e,k,R,S,T,f,U,V,W,X,Y int32
var Z,b,r,l,s,t,u,h,i,v,w,aa,x,y,z,A int32
var B,C,D,c,d,E,F,ab,G,H,ac,I,J,ad,K,L int32
var ae,N,O,P,j,af,ag int32
var Q,ah,ai,aj,ak,al,am,an,ao,ap,aq int64
_,_=S,W
n= *(*int32)(unsafe.Add(a,_consts[61]))
o= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(n))=o
p=o-l0+l2<<4
q=p& -16
g= *(*int32)(unsafe.Add(a,_consts[63]))
if uint32(g-16)<=uint32(q){goto f
}
e=g
g:if e==16384{goto h
}
f= *(*int32)(unsafe.Add(a,_consts[66]))
if f==0{goto a
}
U= *_i32(a,uint32(f)+4)
if U-f!=e{goto a
}
V= *_i32(a,uint32(f)+8)
*(*int32)(unsafe.Add(a,_consts[66]))=V
W=28090644
X= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=X-1
b=f
b: *_i32(a,uint32(b)+8)=n
*(*int32)(unsafe.Add(a,_consts[61]))=b
r=b+e
*_i32(a,uint32(b)+4)=r
l=b+16
*_i32(a,uint32(b))=l
*(*int32)(unsafe.Add(a,_consts[65]))=r
*(*int32)(unsafe.Add(a,_consts[62]))=q+l
Q= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+40)=Q
ah= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+56)=ah
ai= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+48)=ai
aj= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+32)=aj
ak= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=ak
al= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+16)=al
*_i32(a,uint32(b)+40)=base.I32_wrap_i64(Q)|262144
if l1==0{goto c
}
s=b- -64
t=l0+48
u=l1&3
if u==0{goto i
}
h=s
i=t
v=u
j:am= *_i64(a,uint32(i))
w=8
aa= *_i32(a,uint32(i+w))
*_i32(a,uint32(h+w))=aa
*_i64(a,uint32(h))=am
x=16
y=h+x
z=i+x
A=v-1
if A!=0{h=y
i=z
v=A
goto j
}
B=y
C=z
D=l1& -4
k:if uint32(l1)<4{goto c
}
c=B
d=C
E=D
l:an= *_i64(a,uint32(d))
F=8
ab= *_i32(a,uint32(d+F))
*_i32(a,uint32(c+F))=ab
*_i64(a,uint32(c))=an
G=16
ao= *_i64(a,uint32(d+G))
H=24
ac= *_i32(a,uint32(d+H))
*_i32(a,uint32(c+H))=ac
*_i64(a,uint32(c+G))=ao
I=32
ap= *_i64(a,uint32(d+I))
J=40
ad= *_i32(a,uint32(d+J))
*_i32(a,uint32(c+J))=ad
*_i64(a,uint32(c+I))=ap
K=48
aq= *_i64(a,uint32(d+K))
L=56
ae= *_i32(a,uint32(d+L))
*_i32(a,uint32(c+L))=ae
*_i64(a,uint32(c+K))=aq
N= -64
O=E-4
if O!=0{c=c-N
d=d-N
E=O
goto l
}
c:P= *(*int32)(unsafe.Add(a,_consts[61]))
j= *_i32(a,uint32(P)+8)
*_i32(a,uint32(j))=l0
if j+16==l0{goto m
}
d:return l
f:e=(p|15+g)&(0-g)
goto g
a:Y=Fn11462(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto e
}
b=Y
goto b
h:k= *(*int32)(unsafe.Add(a,_consts[64]))
if k==0{goto a
}
R= *_i32(a,uint32(k)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=R
S=28090652
T= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=T-1
b=k
goto b
e:return 0
i:B=s
C=t
D=l1
goto k
m:af= *_i32(a,uint32(j)+8)
*_i32(a,uint32(P)+8)=af
Fn11415(m,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto e
}
goto d
goto d
}
func Fn12287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,j,q,r,G,h,i,s,t,u,v,b,k,w,H,I int32
var J,d,K,L,N,O,x,P,y,Q,R,S,T,U,e,V int32
var W,X,Y,Z,z,aa,ab,c,f,ac,A,ad,ae,af,ag,l int32
var ah,g,ai,aj,ak,B,al,am,n,an,ao,o,C,ap,aq,ar int32
var as,p,at,D,au,E,av,aw,ax int32
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l1)+4)
j=l0+F
q=int32(*_u8(a,uint32(j)+8))
if q==12{goto h
}
h=j
i=q
i:s=i&255
if s==7{goto j
}
if s==10{goto k
}
b=h
k=i
l:w=k&255
if w!=8{goto m
}
d= *_i32(a,uint32(b))
K= *_i32(a,uint32(d))
*_i32(a,uint32(d))=K+1
L= *_i32(a,uint32(l1)+32)
Fn12278(m,d,0,L,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(d))
x=O-1
*_i32(a,uint32(d))=x
if x!=0{goto b
}
Fn13596(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:as= *_i32(a,uint32(l1)+4)
p=l0+as
at=int32(*_u8(a,uint32(p)+9))
if at==0{goto f
}
D= *_i32(a,uint32(p))
au= *_i32(a,uint32(D))
E=au-1
*_i32(a,uint32(D))=E
if E!=0{goto f
}
av= *_i32(a,uint32(p))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:ax= *_i32(a,uint32(l0))
return ax+56
h:r= *_i32(a,uint32(j))
G=int32(*_u8(a,uint32(r)+8))
h=r
i=G
goto i
d:aq=int32(*_u8(a,uint32(l1)+27))
if aq==0{goto b
}
ar= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ar)+8)=1
goto b
c:f= *_i32(a,uint32(c))
ac= *_i32(a,uint32(f))
if uint32(ac)<2{goto n
}
A=Fn13279(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=A
ae=int32(*_u8(a,uint32(f)+4))
if ae&64!=0{l=A
goto g
}
af= *_i32(a,uint32(f))
*_i32(a,uint32(f))=af-1
ag= *_i32(a,uint32(c))
l=ag
g:ah= *_i32(a,uint32(l1)+32)
g=Fn13301(m,l,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if g==0{goto o
}
ak=int32(*_u8(a,uint32(g)+9))
if ak!=0{goto p
}
q:am=int32(*_u8(a,uint32(l1)+27))
if am==0{goto b
}
n= *_i32(a,uint32(g))
an= *_i32(a,uint32(g)+4)
ao= *_i32(a,uint32(l1)+12)
o=l0+ao
C= *_i32(a,uint32(g)+8)
*_i32(a,uint32(o)+8)=C
*_i32(a,uint32(o)+4)=an
*_i32(a,uint32(o))=n
if C&65280==0{goto b
}
ap= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ap+1
goto b
j:c=h
goto c
k:t= *_i32(a,uint32(h))
u=t+8
v=int32(*_u8(a,uint32(t)+16))
if v==7{c=u
goto c
}
b=u
k=v
goto l
r:if uint32(k&255)<=2{goto s
}
Fn12279(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
m:if w!=6{goto r
}
Fn12288(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(l1)+27))
if I&6==0{goto b
}
J= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+J)+8)=0
goto b
a:return 0
s:if i&255!=10{goto e
}
y= *_i32(a,uint32(h))
Q= *_i32(a,uint32(y)+24)
if Q==0{goto e
}
R=Fn12087(m,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto e
}
T=int32(*_u8(a,uint32(l1)+27))
if T&6==0{goto b
}
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=0
goto b
e:e=Fn13254(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b))=e
W=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if W!=2{c=b
goto c
}
X= *_i32(a,uint32(e))
*_i32(a,uint32(e))=X+1
Fn13870(m,8192,9041323,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(e))
z=Z-1
*_i32(a,uint32(e))=z
if z!=0{c=b
goto c
}
Fn13315(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
n:l=f
goto g
o:Fn12079(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto d
p:B= *_i32(a,uint32(g))
al= *_i32(a,uint32(B))
*_i32(a,uint32(B))=al+1
goto q
}
func Fn12818(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var at,I,v,w,au,av,x,J,aw,K,i,ax,b,ay,az,L int32
var y,N,O,f,aA,aB,aC,aD,aE,aF,j,aG,aH,P,aI,Q int32
var R,aJ,S,aK,c,aL,k,aM,T,aN,z,A,U,V,W,l int32
var X,n,Y,Z,o,aO,aP,aa,aQ,ab,ac,aR,ad,aS,d,aT int32
var p,aU,ae,aV,B,C,af,ag,ah,q,ai,r,aj,D,g,aW int32
var aX,aY,ak,h,E,aZ,a0,F,a1,a2,al,am,e,a3,s,a4 int32
var an,a5,G,H,ao,ap,aq,t,ar,u,as,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh int32
at= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(at)+28)
v= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(v))
au= *_i32(a,uint32(v)+4)
av= *_i32(a,uint32(l1)+12)
x=l0+av
J= *_i32(a,uint32(v)+8)
*_i32(a,uint32(x)+8)=J
*_i32(a,uint32(x)+4)=au
*_i32(a,uint32(x))=w
if J&65280!=0{goto l
}
m:K=I-12
i= *_i32(a,uint32(K))
ax= *_i32(a,uint32(l1)+12)
b=l0+ax
ay=int32(*_u8(a,uint32(b)+8))
if int32(uint32(i)>>(uint(ay)%32))&1!=0{goto n
}
*_i32(a,uint32(l0))=l1
if i&29360128==0{goto c
}
az=int32(*_u8(a,uint32(b)+8))
if az!=8{goto c
}
L=I-16
if i&4194304!=0{goto o
}
o= *_i32(a,uint32(L))
aO=int32(*_u8(a,uint32(o)+4))
if aO&32!=0{goto p
}
ad=Fn12035(m,o,388)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if ad==0{goto c
}
d=ad
j:aT= *_i32(a,uint32(b))
p= *_i32(a,uint32(aT)+16)
if p==d{goto a
}
aU=int32(*_u8(a,uint32(d)+16))
if aU&1!=0{goto q
}
ah=p
r:q= *_i32(a,uint32(ah)+8)
ai=base.B2i32(q==d)
if q==d{r=ai
goto d
}
if q!=0{ah=q
goto r
}
r=ai
d:aj=r
s:if aj!=0{goto a
}
c:D= *_i32(a,uint32(K))
if D&4096!=0{goto t
}
u:if D&32768==0{goto e
}
aY=int32(*_u8(a,uint32(b)+8))
if aY!=8{goto e
}
ak= *(*int32)(unsafe.Add(a,_consts[46]))
if ak==0{goto f
}
h=ak
v:E= *_i32(a,uint32(h)+16)
aZ=int32(*_u8(a,uint32(h)+24))
if aZ==8{goto w
}
if E!=0{am=E
goto x
}
F= *_i32(a,uint32(h)+12)
if F!=0{goto y
}
z:al= *_i32(a,uint32(h)+32)
if al!=0{h=al
goto v
}
f:am=0
x:e=am
A:if e==0{goto e
}
a3= *_i32(a,uint32(b))
s= *_i32(a,uint32(a3)+16)
if s==e{goto a
}
a4=int32(*_u8(a,uint32(e)+16))
if a4&1!=0{goto B
}
aq=s
C:t= *_i32(a,uint32(aq)+8)
ar=base.B2i32(t==e)
if t==e{u=ar
goto g
}
if t!=0{aq=t
goto C
}
u=ar
g:as=u
D:if as!=0{goto a
}
e:a6= *(*int32)(unsafe.Add(a,_consts[46]))
a7= *_i32(a,uint32(a6)+12)
a8= *_i32(a,uint32(a7)+4)
a9=Fn12049(m,D,b,int32(uint32(a8)>>31),0)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if a9!=0{goto a
}
E:bf= *_i32(a,uint32(l0)+12)
Fn12063(m,bf,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
bh= *_i32(a,uint32(l0))
return bh
l:aw= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aw+1
goto m
n:return l1+28
a:return l1+28
F:bb= *_i32(a,uint32(b))
bc= *_i32(a,uint32(bb)+16)
bd=Fn12061(m,y,bc)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd==0{goto E
}
goto a
o:y= *_i32(a,uint32(L))
if i&524288!=0{goto F
}
N= *_i32(a,uint32(y))
if N==0{goto c
}
O=y+4
f=O
G:aA=int32(*_u8(a,uint32(f+6)))
if aA&8!=0{goto H
}
j= *_i32(a,uint32(f))
aG=int32(*_u8(a,uint32(j)+4))
if aG&32!=0{goto I
}
S=Fn12035(m,j,388)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if S==0{goto h
}
c=S
k:aL= *_i32(a,uint32(b))
k= *_i32(a,uint32(aL)+16)
if k==c{goto a
}
aM=int32(*_u8(a,uint32(c)+16))
if aM&1!=0{goto J
}
W=k
K:l= *_i32(a,uint32(W)+8)
X=base.B2i32(l==c)
if l==c{n=X
goto i
}
if l!=0{W=l
goto K
}
n=X
i:Y=n
L:if Y!=0{goto a
}
h:Z=f+8
if uint32(Z)<uint32(O+N<<3){f=Z
goto G
}
goto c
H:aB= *_i32(a,uint32(f))
aC= *_i32(a,uint32(b))
aD= *_i32(a,uint32(aC)+16)
aE=Fn12061(m,aB,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{goto h
}
goto a
b:return 0
I:aH= *(*int32)(unsafe.Add(a,_consts[69]))
P= *_i32(a,uint32(j))
if uint32(int32(uint32(P-1)>>2))<uint32(aH){goto M
}
N:R=Fn12027(m,j,0,128)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if R!=0{c=R
goto k
}
goto h
M:aI= *(*int32)(unsafe.Add(a,_consts[9]))
Q= *_i32(a,uint32(aI+P))
if Q!=0{c=Q
goto k
}
goto N
J:T= *_i32(a,uint32(k)+312)
if T==0{goto O
}
aN= *_i32(a,uint32(k)+328)
z=aN
A=T-1
P:U= *_i32(a,uint32(z))
V=base.B2i32(U==c)
if U==c{n=V
goto i
}
if A!=0{z=z+4
A=A-1
goto P
}
n=V
goto i
O:Y=0
goto L
p:aP= *(*int32)(unsafe.Add(a,_consts[69]))
aa= *_i32(a,uint32(o))
if uint32(int32(uint32(aa-1)>>2))<uint32(aP){goto Q
}
R:ac=Fn12027(m,o,0,128)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if ac!=0{d=ac
goto j
}
goto c
Q:aQ= *(*int32)(unsafe.Add(a,_consts[9]))
ab= *_i32(a,uint32(aQ+aa))
if ab!=0{d=ab
goto j
}
goto R
q:ae= *_i32(a,uint32(p)+312)
if ae==0{goto S
}
aV= *_i32(a,uint32(p)+328)
B=aV
C=ae-1
T:af= *_i32(a,uint32(B))
ag=base.B2i32(af==d)
if af==d{r=ag
goto d
}
if C!=0{B=B+4
C=C-1
goto T
}
r=ag
goto d
S:aj=0
goto s
t:g=0
aW=Fn11607(m,b,g,g,g,g,g)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aW!=0{goto a
}
goto u
w:a0= *_i32(a,uint32(E)+16)
e=a0
goto A
y:a1=int32(*_u8(a,uint32(F)))
if a1!=1{goto f
}
a2= *_i32(a,uint32(F)+12)
if a2!=0{goto f
}
goto z
B:an= *_i32(a,uint32(s)+312)
if an==0{goto U
}
a5= *_i32(a,uint32(s)+328)
G=a5
H=an-1
V:ao= *_i32(a,uint32(G))
ap=base.B2i32(ao==e)
if ao==e{u=ap
goto g
}
if H!=0{G=G+4
H=H-1
goto V
}
u=ap
goto g
U:as=0
goto D
}
func Fn12835(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,e,b,D,E,F,G,H,I,j,J,K,k,f int32
var l,L,n,N,o,O,P,p,g,Q,R,S,c,q,T,r int32
var s,U,V,W,t,X,Y,Z,aa,ab,d,ac,u,ad,v,ae int32
var w,af,x,y,ag,ah,h,ai,z,i int32
var aj int64
_,_,_,_=H,S,U,Y
A=m.G0
B=m.G4
if A-B<65536{goto g
}
C=m.G0
e=C-16
m.G0=e
b= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[46]))=b
D= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
E= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(l0)+4)=E
*_i32(a,uint32(e)+8)=1
F= *_i32(a,uint32(D)+56)
m.T0[F].(func(*base.Module,int32,int32))(m,b,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=27830836
I= *(*int32)(unsafe.Add(a,_consts[70]))
j=I-1
*(*int32)(unsafe.Add(a,_consts[70]))=j
if j==0{goto h
}
i:J=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if J==1{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[46]))=l0
k= *_i32(a,uint32(b)+28)
if k!=0{goto l
}
m:g= *_i32(a,uint32(b)+24)
if g&134479872!=0{goto n
}
*(*int32)(unsafe.Add(a,_consts[62]))=b
b:ab=int32(*_u8(a,uint32(e)+9))
if ab==0{goto c
}
d= *_i32(a,uint32(e))
ac= *_i32(a,uint32(d))
u=ac-1
*_i32(a,uint32(d))=u
if u==0{goto o
}
v= *_i32(a,uint32(d)+4)
if v==26{goto p
}
x=d
y=v
q:if y&-1008!=0{goto c
}
Fn13207(m,x)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:ah= *(*int32)(unsafe.Add(a,_consts[6]))
if ah!=0{goto r
}
i=l1+28
d:m.G0=e+16
return i
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h: *(*int32)(unsafe.Add(a,_consts[70]))=65536
m.Gophper.Yield(m)
a=m.M
goto i
j:Fn12099(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto k
l:f=b+48
l=k
s:L=int32(*_u8(a,uint32(f+9)))
if L==0{goto e
}
n= *_i32(a,uint32(f))
N= *_i32(a,uint32(n))
o=N-1
*_i32(a,uint32(n))=o
if o!=0{goto e
}
O= *_i32(a,uint32(f))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e:p=l-1
if p!=0{f=f+16
l=p
goto s
}
goto m
n:if g&134217728!=0{goto t
}
u:if g&262144!=0{goto v
}
*(*int32)(unsafe.Add(a,_consts[62]))=b
goto b
t:Q= *_i32(a,uint32(b)+44)
Fn12107(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto u
v:S=28089384
c= *(*int32)(unsafe.Add(a,_consts[61]))
q= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[61]))=q
aj= *_i64(a,uint32(q))
*(*int64)(unsafe.Add(a,_consts[62]))=aj
T= *_i32(a,uint32(c)+4)
r=T-c
if r==16384{goto w
}
t= *(*int32)(unsafe.Add(a,_consts[67]))
if 31<uint32(t){goto f
}
X= *(*int32)(unsafe.Add(a,_consts[63]))
if r!=X{goto f
}
Y=28090640
Z= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(c)+8)=Z
*(*int32)(unsafe.Add(a,_consts[67]))=t+1
*(*int32)(unsafe.Add(a,_consts[66]))=c
goto b
w:s= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(s)<=31{goto x
}
Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
x:U=28090648
V= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(c)+8)=V
*(*int32)(unsafe.Add(a,_consts[68]))=s+1
*(*int32)(unsafe.Add(a,_consts[64]))=c
goto b
f:Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
o:Fn13802(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
p:ae=int32(*_u8(a,uint32(d)+17))
if ae&2==0{goto c
}
w= *_i32(a,uint32(d)+8)
af= *_i32(a,uint32(w)+4)
x=w
y=af
goto q
r:h= *_i32(a,uint32(l0))
ai=int32(*_u8(a,uint32(h)+24))
if ai==149{i=h
goto d
}
*(*int32)(unsafe.Add(a,_consts[72]))=h
z=28089832
*_i32(a,uint32(l0))=z
i=z
goto d
}
func Fn12973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,g,j,k,E,F,G,l,H,n,o,I,p,f,q,r int32
var J,K,b,s,L,N,t,u,h,O,P,Q,R,S,T,U int32
var V,W,c,d,X,Y,v,Z,w,aa,ab,x,y,ac,ad,ae int32
var z,A,af,B,ag,ah,e int32
var ai,aj int64
var i,ak,C float64
_,_=aa,ad
D=m.G0
g=D-16
m.G0=g
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+16)
k=j& -2
E=int32(*_u8(a,uint32(l1)+25))
if E!=1{goto f
}
F=int32(*_u8(a,uint32(l1)+26))
switch F{case 0:goto i
case 1:goto g
default:}
f:o=Fn12088(m,g+12,k,3,l1,l0)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
p= *_i32(a,uint32(l1)+16)
if o==0{d=p
goto d
}
f=o
q=p
j:if q&1==0{goto k
}
b=f
l:s=int32(*_u8(a,uint32(b)+8))
if base.B2i32(s!=10)==0{goto m
}
switch s-3{case 0:goto e
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
t:c=0
a:d=c^1
d:X= *(*int32)(unsafe.Add(a,_consts[6]))
if X!=0{goto u
}
v=int32(*_u8(a,uint32(l1)+27))
if v!=18{goto v
}
if d&1!=0{goto w
}
aa=27830836
ab= *(*int32)(unsafe.Add(a,_consts[70]))
x=ab-1
*(*int32)(unsafe.Add(a,_consts[70]))=x
y= *_i32(a,uint32(l1)+36)
if x==0{goto x
}
y:ac=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if ac==1{B=y
goto h
}
e=y
b:m.G0=g+16
return e
g:H= *_i32(a,uint32(l0)+40)
n= *_i32(a,uint32(H+k+4))
if n!=0{f=n
q=j
goto j
}
goto f
i:G= *_i32(a,uint32(l1)+8)
l=1
if uint32(l)<uint32(G&15-l){goto f
}
goto g
c:return 0
k:r=int32(*_u8(a,uint32(f)+8))
if uint32(r)<2{d=0
goto d
}
if r!=10{d=1
goto d
}
J= *_i32(a,uint32(f))
K=int32(*_u8(a,uint32(J)+16))
d=base.B2i32(K!=1)
goto d
m:L= *_i32(a,uint32(b))
b=L+8
goto l
s:W= *_i32(a,uint32(b))
aj= *_i64(a,uint32(W)+8)
c=base.B2i32(aj!=0)
goto a
r:R= *_i32(a,uint32(b))
S= *_i32(a,uint32(R)+20)
T= *_i32(a,uint32(S)+72)
if T==3658{goto z
}
U=Fn13669(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
c=U
goto a
q:P= *_i32(a,uint32(b))
Q= *_i32(a,uint32(P)+24)
c=base.B2i32(Q!=0)
goto a
e:c=1
goto a
p:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+16)
if 1<uint32(u){goto e
}
h=0
if u==h{c=h
goto a
}
O=int32(*_u8(a,uint32(t)+20))
if O==48{c=h
goto a
}
goto e
o:i= *_f64(a,uint32(b))
if base.F64_ne(i,i)!=0{goto A
}
C=i
B:if base.F64_ne(C,float64(0))!=0{goto e
}
goto t
n:ai= *_i64(a,uint32(b))
c=base.B2i32(ai!=0)
goto a
A:Fn13644(m,18)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
ak= *_f64(a,uint32(b))
C=ak
goto B
z:c=1
goto a
u:Y= *_i32(a,uint32(l0))
e=Y
goto b
h:ag=Fn12112(m,l0,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
e=ag
goto b
C:if d&1==0{goto D
}
ad=27830836
ae= *(*int32)(unsafe.Add(a,_consts[70]))
z=ae-1
*(*int32)(unsafe.Add(a,_consts[70]))=z
A= *_i32(a,uint32(l1)+36)
if z==0{goto E
}
F:af=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if af!=1{e=A
goto b
}
B=A
goto h
v:if v==34{goto C
}
Z= *_i32(a,uint32(l1)+12)
if d&1!=0{goto G
}
w=2
H: *_i32(a,uint32(l0+Z)+8)=w
e=l1+28
goto b
G:w=3
goto H
w:e=l1+56
goto b
x: *(*int32)(unsafe.Add(a,_consts[70]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
D:e=l1+56
goto b
E: *(*int32)(unsafe.Add(a,_consts[70]))=65536
m.Gophper.Yield(m)
a=m.M
goto F
}
func Fn13389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ad,G,c,r,s,ae,H,t,I,k,l,J,af,ag,K,u int32
var L,v,n,f,ah,ai,aj,w,ak,al,am,x,i,an,N,O int32
var ao,P,ap,aq,ar,as,Q,y,at,e,z,j,R,au,S,T int32
var A,g,av,o,aw,U,V,B,h,ax,p,ay,C,D,W,d int32
var az,E,aA,X,q,aB,aC,aD,aE,b,aF,aG,aH,aI,Y,aJ int32
var Z,aK,aa,aL,ab,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var ac,a7,a8,F,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int64
var bl,bm,bn int64
_=a7
ad=m.G0
G=48
c=ad-G
m.G0=c
r=l0+G
ac= *_i64(a,uint32(l2)+8)
if ac==0{goto i
}
F=ac
j:s= *_i32(a,uint32(r)+16)
ae= *_i32(a,uint32(r)+12)
H= *_i32(a,uint32(s+(ae|base.I32_wrap_i64(F))<<2))
if H== -1{goto k
}
t=H+s
I= *_i32(a,uint32(t)+24)
if I==l2{v=t
goto d
}
k=t
l=I
l:a9= *_i64(a,uint32(k)+16)
if a9!=F{goto c
}
if l==0{goto c
}
J= *_i32(a,uint32(l)+16)
af= *_i32(a,uint32(l2)+16)
if J!=af{goto c
}
ag=Fn37983(m,l+20,l2+20,J)
a=m.M
if ag==0{v=k
goto d
}
c:K= *_i32(a,uint32(k)+12)
if K== -1{goto m
}
u=K+s
L= *_i32(a,uint32(u)+24)
if L!=l2{k=u
l=L
goto l
}
v=u
d:n=v
e:if n==0{goto f
}
f= *_i32(a,uint32(n))
ah= *_i32(a,uint32(f)+68)
ai= *_i32(a,uint32(l3)+68)
if ah!=ai{goto n
}
w= *_i32(a,uint32(l3)+4)
ak= *_i32(a,uint32(f)+4)
if(w^ak)&7!=0{x=w
goto g
}
al= *_i32(a,uint32(f)+12)
am=int32(*_u8(a,uint32(al)+16))
if am&2!=0{goto a
}
x=w
g:i= *_i32(a,uint32(f)+12)
if x&64!=0{goto o
}
if l0==i{goto a
}
aq=int32(*_u8(a,uint32(i)+16))
if aq&2==0{goto f
}
ar=int32(*_u8(a,uint32(f)+4))
if ar&64==0{goto p
}
f:as=int32(*_u8(a,uint32(l0)))
if as==1{goto q
}
e= *(*int32)(unsafe.Add(a,_consts[73]))
z= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e))
R=z-j
au=int32(*_u8(a,uint32(l3)))
if au==1{goto r
}
if 160<=uint32(R){goto s
}
U=176
V=z-e
if uint32(V)<=uint32(U){goto t
}
B=V
u:h=Fn11462(m,B)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(h)+8)=e
*(*int32)(unsafe.Add(a,_consts[73]))=h
*_i32(a,uint32(h)+4)=h+B
*_i32(a,uint32(h))=h+176
p=h+16
v:base.MemoryCopy(m,p,l3,int32(156))
ay= *_i32(a,uint32(p)+4)
C=p
D=ay& -129
w: *_i32(a,uint32(C)+4)=D
W=D
d=C
x: *_i32(a,uint32(d)+8)=l1
*_i32(a,uint32(d)+4)=W|1048576
az=int32(*_u8(a,uint32(d)))
if az==2{goto y
}
z:q= *_i32(a,uint32(d)+8)
if q==0{goto h
}
aB=int32(*_u8(a,uint32(q)+4))
if aB&64!=0{goto h
}
aC= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aC+1
h: *_i32(a,uint32(c)+40)=13
*_i32(a,uint32(c)+32)=d
aD=Fn13286(m,r,l2,c+32)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
b= *_i32(a,uint32(aD))
aF=int32(*_u8(a,uint32(l2)+20))
if aF!=95{goto a
}
aG=int32(*_u8(a,uint32(l2)+21))
if aG!=95{goto a
}
aH= *_i32(a,uint32(l2)+16)
switch aH-5{case 0:goto A
case 1:goto B
case 2:goto C
default:case 5:goto D
case 6:goto E
case 7:goto F
case 8:goto G
}
a:m.G0=c+48
return
p:a0= *_i32(a,uint32(l3)+12)
a1= *_i32(a,uint32(a0)+4)
a2= *_i32(a,uint32(l3)+8)
a3= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(i)+4)
a5= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c+20))=a5
*_i32(a,uint32(c+16))=a4
*_i32(a,uint32(c)+12)=l1
*_i32(a,uint32(c)+8)=a3
*_i32(a,uint32(c)+4)=a2
*_i32(a,uint32(c))=a1
Fn13872(m,64,9198944,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:a7=Fn13772(m,l2)
a=m.M
a8= *_i64(a,uint32(l2)+8)
F=a8
goto j
k:n=0
goto e
m:n=0
goto e
n:aj= *_i32(a,uint32(l3)+4)
x=aj
goto g
o:an= *_i32(a,uint32(i)+16)
if an&2!=0{goto H
}
N=i
I:O= *_i32(a,uint32(l3)+12)
ao= *_i32(a,uint32(O)+16)
if ao&2!=0{goto J
}
P=O
K:Fn13367(m,f,N,l3,P,l0,0,68)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto a
H:N=l0
goto I
J:P=l0
goto K
b:return
q:Q=92
y=Fn38022(m,Q)
a=m.M
base.MemoryCopy(m,y,l3,Q)
at= *_i32(a,uint32(y)+4)
W=at
d=y
goto x
r:if 96<=uint32(R){goto L
}
S=112
T=z-e
if uint32(T)<=uint32(S){goto M
}
A=T
N:g=Fn11462(m,A)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i32(a,uint32(g)+8)=e
*(*int32)(unsafe.Add(a,_consts[73]))=g
*_i32(a,uint32(g)+4)=g+A
*_i32(a,uint32(g))=g+112
o=g+16
O:base.MemoryCopy(m,o,l3,int32(92))
aw= *_i32(a,uint32(o)+4)
C=o
D=aw|33554432
goto w
L: *_i32(a,uint32(e))=j+96
o=j
goto O
M:A=S
goto N
s: *_i32(a,uint32(e))=j+160
p=j
goto v
t:B=U
goto u
y:E= *_i32(a,uint32(d)+84)
if E!=0{goto P
}
Q:X=0
*_i32(a,uint32(d)+72)=X
*_i32(a,uint32(d)+36)=X
goto z
P:aA= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aA+1
goto Q
G:bm= *_i64(a,uint32(l2)+20)
bn= *_i64(a,uint32(l2+25))
if bm^7598247067776278367|(bn^7312272859201106533)!=0{goto a
}
*_i32(a,uint32(l0)+276)=b
goto a
R:bi= *_i64(a,uint32(l2)+20)
bj= *_i64(a,uint32(Z))
if bi^7595168362051952479|(bj^8027224784820855397)==0{goto S
}
bk= *_i64(a,uint32(l2)+20)
bl= *_i64(a,uint32(l2+23))
if bk^7809639168886398815|(bl^7312272859201106533)!=0{goto a
}
*_i32(a,uint32(l0)+272)=b
goto a
T:bg= *_i64(a,uint32(l2)+20)
bh=int64(*_u16(a,uint32(aa)))
if bg^7598263560467406687|(bh^26478)!=0{goto a
}
*_i32(a,uint32(l0)+264)=b
goto a
F:be= *_i64(a,uint32(l2)+20)
bf=int64(*_u32(a,uint32(l2+28)))
if be^8391169743467536223|(bf^1667855457)!=0{goto a
}
*_i32(a,uint32(l0)+260)=b
goto a
U:aT= *_i32(a,uint32(l2)+20)
aU= *_i32(a,uint32(Y))
if aT^1853185887|(aU^1952805742)==0{goto V
}
aW= *_i32(a,uint32(l2)+20)
aX= *_i32(a,uint32(l2+23))
if aW^1936285535|(aX^1952805747)!=0{goto a
}
*_i32(a,uint32(l0)+252)=b
aY= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aY|1073741824
goto a
B:aR= *_i32(a,uint32(l2)+20)
aS=int32(*_u16(a,uint32(l2+24)))
if aR^1633902431|(aS^27756)!=0{goto a
}
*_i32(a,uint32(l0)+256)=b
goto a
A:aL= *_i32(a,uint32(l2)+20)
ab=l2+24
aM=int32(*_u8(a,uint32(ab)))
if aL^1701273439|(aM^116)==0{goto W
}
aO= *_i32(a,uint32(l2)+20)
aP=int32(*_u8(a,uint32(ab)))
if aO^1702059871|(aP^116)!=0{goto a
}
*_i32(a,uint32(l0)+244)=b
aQ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aQ|1073741824
goto a
D:bc= *_i64(a,uint32(l2)+20)
aa=l2+28
bd=int64(*_u16(a,uint32(aa)))
if bc^8462954688753721183|(bd^29795)!=0{goto T
}
*_i32(a,uint32(l0)+232)=b
goto a
E:ba= *_i64(a,uint32(l2)+20)
Z=l2+23
bb= *_i64(a,uint32(Z))
if ba^8247343735774601055|(bb^8386676065534439023)!=0{goto R
}
*_i32(a,uint32(l0)+228)=b
aK= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aK|2097152
goto a
C:aI= *_i32(a,uint32(l2)+20)
Y=l2+23
aJ= *_i32(a,uint32(Y))
if aI^1818451807|(aJ^1701736300)!=0{goto U
}
*_i32(a,uint32(l0)+236)=b
goto a
W: *_i32(a,uint32(l0)+240)=b
aN= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aN|1073741824
goto a
V: *_i32(a,uint32(l0)+248)=b
aV= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aV|1073741824
goto a
S: *_i32(a,uint32(l0)+268)=b
aZ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aZ|1073741824
goto a
}
func Fn14853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,o,k,b,Z,x,y,aa,p,ab,ac,z,A,l,B,ad int32
var C,c,D,E,ae,F,G,H,I,q,J,r,K,d,e,L int32
var s,N,af,ag,O,P,n,Q,t,R,S,T,f,j,ah,ai int32
var U,g,u,aj,ak,V,h,i,W,X,v int32
var Y,al,am int64
w= *_i32(a,uint32(l0)+188)
o= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+4)
b=l1-k
Z= *_i32(a,uint32(l0)+184)
x=int32(1)<<(uint(Z)%32)
if uint32(x)<uint32(b-o){goto g
}
y=o
h:aa= *_i32(a,uint32(l0)+24)
if aa!=0{goto i
}
p=y
j:ab= *_i32(a,uint32(l0)+196)
ac= *_i32(a,uint32(l0)+192)
Y=base.I64_extend_i32_u(64-ac)
z= *_i32(a,uint32(l0)+92)
A= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(l){goto a
}
B= -1
ad= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(l){goto k
}
C=b
l:c=l
m:D=2
al= *_i64(a,uint32(c+k))
E=z+base.I32_wrap_i64(int64(uint64(al*-3523014627271114752)>>(uint(Y)%64)))<<(uint(D)%32)
ae= *_i32(a,uint32(E))
*_i32(a,uint32(A+c&int32(int64(B<<(uint(w)%32))^int64(B))<<(uint(D)%32)))=ae
*_i32(a,uint32(E))=c
if ad!=0{goto a
}
if c!=C-1{c=c+1
goto m
}
a: *_i32(a,uint32(l0)+28)=b
am= *_i64(a,uint32(l1))
F= *_i32(a,uint32(z+base.I32_wrap_i64(int64(uint64(am*-3523014627271114752)>>(uint(Y)%64)))<<2))
if uint32(F)<uint32(p){v=3
goto b
}
G=int32(1)<<(uint(w)%32)
H=b-G
if uint32(H)<=uint32(b){goto n
}
I=0
o:q=1
J=4
r=3
K=l2-r
d=r
e=F
L=q<<(uint(ab)%32)
p:s=e+k
N=3
af= *_i32(a,uint32(s+d-N))
ag= *_i32(a,uint32(l1+d-N))
if af!=ag{i=d
goto c
}
if uint32(K)<=uint32(l1){goto q
}
O= *_i32(a,uint32(s))
P= *_i32(a,uint32(l1))
if O==P{goto r
}
h=int32(uint32(base.I32_ctz(O^P))>>3)
d:if uint32(h)<=uint32(d){i=d
goto c
}
*_i32(a,uint32(l3))=b+r-e
if l1+h==l2{v=h
goto b
}
i=h
c:if uint32(e)<=uint32(I){goto s
}
W=L-1
if W==0{goto t
}
X= *_i32(a,uint32(A+e&(G-q)<<2))
if uint32(p)<=uint32(X){d=i
e=X
L=W
goto p
}
v=i
b:return v
g:y=b-x
goto h
i:p=o
goto j
k:C=l
goto l
n:I=H
goto o
e:if uint32(l2-q)<=uint32(f){g=f
u=j
goto f
}
ah=int32(*_u16(a,uint32(j)))
ai=int32(*_u16(a,uint32(f)))
if ah!=ai{g=f
u=j
goto f
}
U=2
g=f+U
u=j+U
f:if uint32(g)<uint32(l2){goto u
}
V=g
v:h=V-l1
goto d
q:f=l1
j=s
goto e
r:n=0
w:Q=e+(k+J)+n
t=n+(l1+J)
if uint32(K)<=uint32(t){f=t
j=Q
goto e
}
R=n+4
S= *_i32(a,uint32(Q))
T= *_i32(a,uint32(t))
if S==T{n=R
goto w
}
h=int32(uint32(base.I32_ctz(T^S))>>3)+R
goto d
u:aj=int32(*_u8(a,uint32(u)))
ak=int32(*_u8(a,uint32(g)))
V=g+base.B2i32(aj==ak)
goto v
s:return i
t:return i
}
func Fn14854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,o,k,b,Z,x,y,aa,p,ab,ac,z,A,l,B,ad int32
var C,c,D,E,ae,F,G,H,I,q,J,r,K,d,e,L int32
var s,N,af,ag,O,P,n,Q,t,R,S,T,f,j,ah,ai int32
var U,g,u,aj,ak,V,h,i,W,X,v int32
var Y,al,am int64
w= *_i32(a,uint32(l0)+188)
o= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+4)
b=l1-k
Z= *_i32(a,uint32(l0)+184)
x=int32(1)<<(uint(Z)%32)
if uint32(x)<uint32(b-o){goto g
}
y=o
h:aa= *_i32(a,uint32(l0)+24)
if aa!=0{goto i
}
p=y
j:ab= *_i32(a,uint32(l0)+196)
ac= *_i32(a,uint32(l0)+192)
Y=base.I64_extend_i32_u(64-ac)
z= *_i32(a,uint32(l0)+92)
A= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(l){goto a
}
B= -1
ad= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(l){goto k
}
C=b
l:c=l
m:D=2
al= *_i64(a,uint32(c+k))
E=z+base.I32_wrap_i64(int64(uint64(al*-3523014627193847808)>>(uint(Y)%64)))<<(uint(D)%32)
ae= *_i32(a,uint32(E))
*_i32(a,uint32(A+c&int32(int64(B<<(uint(w)%32))^int64(B))<<(uint(D)%32)))=ae
*_i32(a,uint32(E))=c
if ad!=0{goto a
}
if c!=C-1{c=c+1
goto m
}
a: *_i32(a,uint32(l0)+28)=b
am= *_i64(a,uint32(l1))
F= *_i32(a,uint32(z+base.I32_wrap_i64(int64(uint64(am*-3523014627193847808)>>(uint(Y)%64)))<<2))
if uint32(F)<uint32(p){v=3
goto b
}
G=int32(1)<<(uint(w)%32)
H=b-G
if uint32(H)<=uint32(b){goto n
}
I=0
o:q=1
J=4
r=3
K=l2-r
d=r
e=F
L=q<<(uint(ab)%32)
p:s=e+k
N=3
af= *_i32(a,uint32(s+d-N))
ag= *_i32(a,uint32(l1+d-N))
if af!=ag{i=d
goto c
}
if uint32(K)<=uint32(l1){goto q
}
O= *_i32(a,uint32(s))
P= *_i32(a,uint32(l1))
if O==P{goto r
}
h=int32(uint32(base.I32_ctz(O^P))>>3)
d:if uint32(h)<=uint32(d){i=d
goto c
}
*_i32(a,uint32(l3))=b+r-e
if l1+h==l2{v=h
goto b
}
i=h
c:if uint32(e)<=uint32(I){goto s
}
W=L-1
if W==0{goto t
}
X= *_i32(a,uint32(A+e&(G-q)<<2))
if uint32(p)<=uint32(X){d=i
e=X
L=W
goto p
}
v=i
b:return v
g:y=b-x
goto h
i:p=o
goto j
k:C=l
goto l
n:I=H
goto o
e:if uint32(l2-q)<=uint32(f){g=f
u=j
goto f
}
ah=int32(*_u16(a,uint32(j)))
ai=int32(*_u16(a,uint32(f)))
if ah!=ai{g=f
u=j
goto f
}
U=2
g=f+U
u=j+U
f:if uint32(g)<uint32(l2){goto u
}
V=g
v:h=V-l1
goto d
q:f=l1
j=s
goto e
r:n=0
w:Q=e+(k+J)+n
t=n+(l1+J)
if uint32(K)<=uint32(t){f=t
j=Q
goto e
}
R=n+4
S= *_i32(a,uint32(Q))
T= *_i32(a,uint32(t))
if S==T{n=R
goto w
}
h=int32(uint32(base.I32_ctz(T^S))>>3)+R
goto d
u:aj=int32(*_u8(a,uint32(u)))
ak=int32(*_u8(a,uint32(g)))
V=g+base.B2i32(aj==ak)
goto v
s:return i
t:return i
}
func Fn15637(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var X,e,B,u,Y,C,Z,f,b,k,n,o,aa,ab,ac,g int32
var v,ad,ae,p,af,w,D,E,F,G,ag,ah,ai,H,aj,I int32
var J,c,h,x,y,d,K,ak,al,L,am,N,an,i,O,q int32
var ao,ap,aq,j,z,ar,as,r,at,A,P,Q,R,S,au,av int32
var aw,ax,T,ay,az,U,V,s,l,t int32
var W int64
_=ah
X=m.G0
e=X-128
m.G0=e
if l2!=0{goto k
}
B=32
l:u= *_i32(a,uint32(l1)+36)
Y= *_i32(a,uint32(u)+20)
C= *_i32(a,uint32(u)+16)
Z= *_i32(a,uint32(u)+52)
f=C
b=0
k=Y-C
n=Z&64
m:if n!=0{goto n
}
if 31<uint32(k){goto o
}
o= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(o)+16)=f
aa=int32(*_u8(a,uint32(o)+52))
if aa&64!=0{goto a
}
ab= *_i32(a,uint32(o)+12)
if f-ab<501{goto a
}
ac= *_i32(a,uint32(o)+20)
if 499<ac-f{goto a
}
g= *_i32(a,uint32(l1)+36)
v= *_i32(a,uint32(g))
if v==0{goto a
}
ad= *_i32(a,uint32(g)+16)
ae= *_i32(a,uint32(g)+12)
p=ad-ae
if uint32(p)<81{goto a
}
af= *_i32(a,uint32(v)+16)
w=Fn15074(m,af,p-80)
a=m.M
if w!=0{goto p
}
G=p
q:ag= *_i32(a,uint32(v)+16)
Fn15086(m,ag,g,G)
a=m.M
a:ah=Fn15280(m,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
H= *_i32(a,uint32(l1)+36)
aj= *_i32(a,uint32(H)+20)
I= *_i32(a,uint32(H)+16)
J=aj-I
c=I
h=J
x=base.B2i32(k==J)
g:if h==0{goto c
}
y=int32(*_u8(a,uint32(c)))
d=base.I32_extend8_s(y)
if b!=0{goto r
}
if d!=0{goto s
}
t:K=e+16+b
ak=49135
*_u16(a,uint32(K))=uint16(ak)
al=189
*_u8(a,uint32(K+2))=uint8(al)
u:s=b+3
e:l=1
t=s
f:f=c+l
b=t
k=h-l
n=x
goto m
k:B=61
goto l
n:c=f
h=k
x=n
goto g
o:c=f
h=k
x=n
goto g
p:D= *_i32(a,uint32(g)+36)
E=D+w
if uint32(E)<uint32(D){goto v
}
F=E
w: *_i32(a,uint32(g)+36)=F
G=p-w
goto q
v:F= -1
goto w
b:return
h:if uint32((d-65)&255)<26{goto x
}
U=d
y: *_u8(a,uint32(e+16+b))=uint8(U)
V=1
l=V
t=b+V
goto f
z:if 99<b{s=b
goto e
}
goto h
i:T=e+16+b
ay=49135
*_u16(a,uint32(T))=uint16(ay)
az=189
*_u8(a,uint32(T+2))=uint8(az)
goto u
c:q= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(q)+16)=c
ao=int32(*_u8(a,uint32(q)+52))
if ao&64!=0{goto d
}
ap= *_i32(a,uint32(q)+12)
if c-ap<501{goto d
}
aq= *_i32(a,uint32(q)+20)
if 499<aq-c{goto d
}
j= *_i32(a,uint32(l1)+36)
z= *_i32(a,uint32(j))
if z==0{goto d
}
ar= *_i32(a,uint32(j)+16)
as= *_i32(a,uint32(j)+12)
r=ar-as
if uint32(r)<81{goto d
}
at= *_i32(a,uint32(z)+16)
A=Fn15074(m,at,r-80)
a=m.M
if A!=0{goto A
}
S=r
B:au= *_i32(a,uint32(z)+16)
Fn15086(m,au,j,S)
a=m.M
d:av= *_i32(a,uint32(l1)+296)
Fn15104(m,e+8,av,e+16,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
W= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l0))=W
if uint64(W)<=4294967295{goto C
}
D:m.G0=e+128
return
j:O=i+b
if 100<O{l=i
t=b
goto f
}
if i!=0{goto E
}
F:l=i
t=O
goto f
G:N=Fn15650(m,l1,c,h)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if N<=0{goto i
}
i=N
goto j
H:if 0<=d{goto z
}
L=Fn15650(m,l1,c,h)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if 0<L{i=L
goto j
}
if 97<b{s=b
goto e
}
goto i
s:if d<0{goto G
}
goto h
r:switch y-47{case 0,15:goto c
default:}
if d==32{goto c
}
if y==B{goto c
}
if d!=11{goto I
}
J:if d!=0{goto H
}
if b<=97{goto t
}
s=b
goto e
I:if uint32((d-9)&255)<5{goto c
}
goto J
E:base.MemoryCopy(m,e+16+b,c,i)
goto F
A:P= *_i32(a,uint32(j)+36)
Q=P+A
if uint32(Q)<uint32(P){goto K
}
R=Q
L: *_i32(a,uint32(j)+36)=R
S=r-A
goto B
K:R= -1
goto L
C:Fn15273(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto D
x:U=d|32
goto y
}
func Fn15996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,i,b,j,k,l,n,o,p,q,r,s,t,c,u,d int32
var v,w,x,y,z,A,B,C,D,g,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,f int32
var h int64
e=0
if l0==e{f=e
goto b
}
if l1==0{f=e
goto b
}
i= *(*int32)(unsafe.Add(a,_consts[74]))
b=m.T0[i].(func(*base.Module,int32)int32)(m,120)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b==0{goto g
}
base.MemoryFill(m,b+4,int32(0),int32(116))
*_i32(a,uint32(b)+112)=l4
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+36)=l5
if l6!=0{goto h
}
P= *_i32(a,uint32(l0)+28)
Q= *_i32(a,uint32(P)+16)
R=Fn15932(m,Q+48,10,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<=R{goto c
}
*_i32(a,uint32(l0)+16)=2
T= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=T+1
U= *_i32(a,uint32(l0)+24)
V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l0)+4)
Fn15147(m,U,V,W,16,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[Y].(func(*base.Module,int32))(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
b:return f
a:return 0
g: *_i32(a,uint32(l0)+16)=2
k= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=k+1
l= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0)+4)
Fn15147(m,l,n,o,16,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return 0
c:aa= *_i32(a,uint32(l0)+28)
ab=Fn15932(m,aa+20,10,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<0{goto i
}
d:f=b
goto b
h:q= *_i32(a,uint32(l0)+100)
if q==0{goto j
}
s= *_i32(a,uint32(l0)+116)
t= *(*int32)(unsafe.Add(a,_consts[74]))
c=m.T0[t].(func(*base.Module,int32)int32)(m,28)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c!=0{goto k
}
*_i32(a,uint32(l0)+16)=2
w= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=w+1
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+8)
z= *_i32(a,uint32(l0)+4)
Fn15147(m,x,y,z,16,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+120)=0
B= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
e:E= *_i32(a,uint32(g)+16)
F=Fn15932(m,E+44,5,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<=F{goto c
}
*_i32(a,uint32(l0)+16)=2
H= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=H+1
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(l0)+4)
Fn15147(m,I,J,K,16,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
j:r= *_i32(a,uint32(l0)+28)
g=r
goto e
f: *_i32(a,uint32(l0)+124)=0
*_i32(a,uint32(l0)+120)=c
*_i32(a,uint32(d)+32)=c
g=d
goto e
l:D= *_i32(a,uint32(d)+32)
*_i32(a,uint32(D))=c
goto f
k:h=0
*_i64(a,uint32(c))=h
*_i64(a,uint32(c)+8)=h
*_i32(a,uint32(c)+24)=s
*_i32(a,uint32(c)+20)=l4
*_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+4)=b
d= *_i32(a,uint32(l0)+28)
v= *_i32(a,uint32(d)+28)
if v!=0{goto l
}
*_i32(a,uint32(d)+28)=c
goto f
i: *_i32(a,uint32(l0)+16)=2
ad= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ad+1
ae= *_i32(a,uint32(l0)+24)
af= *_i32(a,uint32(l0)+8)
ag= *_i32(a,uint32(l0)+4)
Fn15147(m,ae,af,ag,16,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
goto d
}
func Fn16002(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,aR,b,Y,f,aS,u,Z,v,w,aa,aT,ab,i,ac,ad int32
var aU,aV,ae,af,aW,ag,aX,aY,aZ,a0,ah,a1,a2,x,a3,y int32
var a4,ai,d,aj,z,ak,A,B,al,a5,am,j,C,an,D,E int32
var ao,a6,ap,k,F,aq,G,H,ar,a7,as,l,I,at,J,K int32
var au,a8,av,n,L,aw,N,O,ax,a9,ay,o,ba,az,aA,h int32
var bb,P,aB,Q,R,aC,bc,aD,p,aE,bd,be,q,bf,bg,bh int32
var bi,bj,c,bk,S,aF,T,U,aG,bl,aH,r,bm,V,aI,W int32
var X,aJ,bn,aK,s,bo,bp,aL,t,aM,bq,br,aN,aO,bs,aP int32
var bt,bu,aQ,g int32
_,_,_,_=aU,a1,bd,bq
e=0
aR=m.G0
b=aR-48
m.G0=b
if l2==e{g=e
goto b
}
Y= *_i32(a,uint32(l2)+44)
if Y!=0{goto p
}
q:ad=0
*_i32(a,uint32(b)+44)=ad
aU=Fn15902(m,b+44,ad,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ae=8867817
*_i32(a,uint32(b)+4)=ae
af= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=af
Fn15910(m,l0,l2,3036,2,af,ae,0,9808324,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ag= *_i32(a,uint32(b)+44)
if ag==0{g=e
goto b
}
aX= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aX].(func(*base.Module,int32))(m,ag)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
g=e
b:m.G0=b+48
return g
r:aZ=Fn15926(m,l0,l1,f,b+36,b+40)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{g=e
goto b
}
ah= *_i32(a,uint32(b)+36)
a1=Fn16010(m,l0,l2,f,ah)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
x=Fn16006(m,l0,l2,-1,8669004)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
y=Fn16007(m,l0,l2,0,1073741824,9533890)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ai= *_i32(a,uint32(l2)+44)
if ai==0{goto d
}
d=ai
s:aj= *_i32(a,uint32(d)+36)
if aj==0{goto t
}
L= *_i32(a,uint32(aj)+8)
aw=9151943
if L==aw{goto u
}
if L==0{goto v
}
N=L
O=aw
w:ax=int32(*_u8(a,uint32(N)))
a9=int32(*_u8(a,uint32(O)))
if ax!=a9{goto x
}
ay=1
if ax!=0{N=N+ay
O=O+ay
goto w
}
o=1
e:if o==0{goto c
}
y:Fn15917(m,l0,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c:az= *_i32(a,uint32(d)+24)
if az!=0{d=az
goto s
}
aA= *_i32(a,uint32(l2)+44)
if aA==0{goto d
}
h=aA
z:bb= *_i32(a,uint32(h)+36)
if bb==0{goto A
}
B:aE= *_i32(a,uint32(h)+24)
if aE!=0{h=aE
goto z
}
d:q=Fn16009(m,l0,l2,x,y)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if q==0{g=e
goto b
}
bg= *_i32(a,uint32(b)+40)
bh=Fn16011(m,l0,17,bg,ah)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(q)+12)=bh
Fn16008(m,l0,l2,x,y)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c= *_i32(a,uint32(l2)+12)
if c==0{goto f
}
bk= *_i32(a,uint32(c)+36)
if bk==0{t=c
goto g
}
S= *_i32(a,uint32(c)+8)
aF=8727185
if S==aF{goto C
}
if S==0{goto D
}
T=S
U=aF
E:aG=int32(*_u8(a,uint32(T)))
bl=int32(*_u8(a,uint32(U)))
if aG!=bl{goto F
}
aH=1
if aG!=0{T=T+aH
U=U+aH
goto E
}
r=1
h:if r==0{t=c
goto g
}
bm= *_i32(a,uint32(c)+36)
V= *_i32(a,uint32(bm)+8)
aI=9151943
if V==aI{goto G
}
if V==0{goto H
}
W=V
X=aI
I:aJ=int32(*_u8(a,uint32(W)))
bn=int32(*_u8(a,uint32(X)))
if aJ!=bn{goto J
}
aK=1
if aJ!=0{W=W+aK
X=X+aK
goto I
}
s=1
i:if s==0{t=c
goto g
}
bo=Fn15916(m,l0,c,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(q)+4)=bo
aL= *_i32(a,uint32(c)+24)
if aL==0{goto f
}
t=aL
g:aM=0
*_i32(a,uint32(b)+44)=aM
bq=Fn15902(m,b+44,aM,l2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aN=9543348
*_i32(a,uint32(b)+20)=aN
aO= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+16)=aO
Fn15910(m,l0,t,3033,2,aO,aN,0,9801735,b+16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aP= *_i32(a,uint32(b)+44)
if aP==0{goto f
}
bt= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[bt].(func(*base.Module,int32))(m,aP)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
f:if x|y!=0{goto K
}
aQ=0
L:g=aQ
goto b
p:f=Y
M:aS= *_i32(a,uint32(f)+36)
if aS==0{goto N
}
O:ac= *_i32(a,uint32(f)+24)
if ac!=0{f=ac
goto M
}
goto q
N:u= *_i32(a,uint32(f)+8)
Z=8867817
if u==Z{goto P
}
if u==0{goto Q
}
v=u
w=Z
R:aa=int32(*_u8(a,uint32(v)))
aT=int32(*_u8(a,uint32(w)))
if aa!=aT{goto S
}
ab=1
if aa!=0{v=v+ab
w=w+ab
goto R
}
i=1
j:if i!=0{goto r
}
goto O
P:i=1
goto j
Q:i=0
goto j
S:i=0
goto j
a:return 0
t:z= *_i32(a,uint32(d)+8)
ak=8867817
if z==ak{goto T
}
if z==0{goto U
}
A=z
B=ak
V:al=int32(*_u8(a,uint32(A)))
a5=int32(*_u8(a,uint32(B)))
if al!=a5{goto W
}
am=1
if al!=0{A=A+am
B=B+am
goto V
}
j=1
k:if j!=0{goto c
}
C= *_i32(a,uint32(d)+8)
an=9021539
if C==an{goto X
}
if C==0{goto Y
}
D=C
E=an
Z:ao=int32(*_u8(a,uint32(D)))
a6=int32(*_u8(a,uint32(E)))
if ao!=a6{goto aa
}
ap=1
if ao!=0{D=D+ap
E=E+ap
goto Z
}
k=1
l:if k!=0{goto c
}
F= *_i32(a,uint32(d)+8)
aq=8549618
if F==aq{goto ab
}
if F==0{goto ac
}
G=F
H=aq
ad:ar=int32(*_u8(a,uint32(G)))
a7=int32(*_u8(a,uint32(H)))
if ar!=a7{goto ae
}
as=1
if ar!=0{G=G+as
H=H+as
goto ad
}
l=1
m:if l!=0{goto c
}
I= *_i32(a,uint32(d)+8)
at=8549608
if I==at{goto af
}
if I==0{goto ag
}
J=I
K=at
ah:au=int32(*_u8(a,uint32(J)))
a8=int32(*_u8(a,uint32(K)))
if au!=a8{goto ai
}
av=1
if au!=0{J=J+av
K=K+av
goto ah
}
n=1
n:if n==0{goto y
}
goto c
T:j=1
goto k
U:j=0
goto k
W:j=0
goto k
X:k=1
goto l
Y:k=0
goto l
aa:k=0
goto l
ab:l=1
goto m
ac:l=0
goto m
ae:l=0
goto m
af:n=1
goto n
ag:n=0
goto n
ai:n=0
goto n
u:o=1
goto e
v:o=0
goto e
x:o=0
goto e
aj:bd=Fn15912(m,l0,h)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto d
A:P= *_i32(a,uint32(h)+8)
aB=9021539
if P==aB{goto ak
}
if P==0{goto al
}
Q=P
R=aB
am:aC=int32(*_u8(a,uint32(Q)))
bc=int32(*_u8(a,uint32(R)))
if aC!=bc{goto an
}
aD=1
if aC!=0{Q=Q+aD
R=R+aD
goto am
}
p=1
o:if p!=0{goto aj
}
goto B
ak:p=1
goto o
al:p=0
goto o
an:p=0
goto o
C:r=1
goto h
D:r=0
goto h
F:r=0
goto h
G:s=1
goto i
H:s=0
goto i
J:s=0
goto i
K:aQ=q
goto L
}
func Fn16135(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,ao,b,G,H,k,r,s,g,I,J,h,K,L,ap,N int32
var O,t,c,u,aq,P,Q,R,S,v,T,U,l,d,n,o int32
var ar,w,V,W,p,as,at,au,av,aw,ax,x,e,X,y,Y int32
var Z,ay,az,aA,q,z,f,aa,A,ab,i,ac,ad,B,C,aB int32
var ae,af,aC,aD,ag,ah,ai,aj,ak,aE,D,al,j,aF,aG int32
var am,E,an,aH int64
F=0
ao=m.G0
b=ao-1056
m.G0=b
*_i32(a,uint32(b)+12)=F
*_i32(a,uint32(b)+8)=F
if uint32(l1)<2{goto b
}
if uint32(l1)<=63{goto m
}
am=0
*_i64(a,uint32(b)+1048)=am
E=base.I64_extend_i32_u(l1)
an=base.I64_clz(E)
p=base.B2i32(E<<(uint(an)%64)&288230376151711743!=am)+base.I32_wrap_i64(int64(uint64(E)>>(uint(58-an)%64)))
as=Fn16136(m,l0,l1,b+1048,p,b+16,b+12,b+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto b
}
au=Fn16136(m,l0,l1,b+1048,p,b+16,b+12,b+8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto b
}
aw=Fn16136(m,l0,l1,b+1048,p,b+16,b+12,b+8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto b
}
n:x= *_i32(a,uint32(b)+12)
if x<2{goto o
}
e=x
p:if e!=2{goto q
}
az= *_i32(a,uint32(b)+20)
aA= *_i32(a,uint32(b)+28)
if uint32(aA)<uint32(az){j=e
goto c
}
r:ai= *_i32(a,uint32(b)+28)
aj= *_i32(a,uint32(b)+20)
ak=ai+aj
if uint32(ai)<uint32(aj){goto s
}
e:Fn16137(m,l0,b+16,2,b+1048)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+20)=ak
j=1
c: *_i32(a,uint32(b)+12)=j
aF=Fn16136(m,l0,l1,b+1048,p,b+16,b+12,b+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto n
}
b:m.G0=b+1056
return
m:G=1
if uint32(G)<uint32(l1){goto t
}
u:goto b
t:H=4
k=G
r= -1
s=H+l0-H
v:g=k-1
I=2
J= *_i32(a,uint32(l0+g<<(uint(I)%32)))
h= *_i32(a,uint32(l0+k<<(uint(I)%32)))
K=Fn16134(m,J,h)
a=m.M
if K== -2{goto f
}
if 0<=K{goto f
}
L=0
ap= *_i32(a,uint32(l0))
N=Fn16134(m,h,ap)
a=m.M
if N== -2{d=L
goto d
}
if 0<N{d=L
goto d
}
O=Fn16134(m,h,J)
a=m.M
if O== -2{goto g
}
if 0<=O{goto g
}
d=g
d:n=s
o=r
w:ar= *_i32(a,uint32(n))
*_i32(a,uint32(n+4))=ar
if o== -1{w=d
goto h
}
if uint32(d)<=uint32(o){n=n-4
o=o-1
goto w
}
w=d
h: *_i32(a,uint32(l0+w<<2))=h
f:V=1
W=k+V
if W!=l1{k=W
r=r+V
s=s+4
goto v
}
goto u
g:t=0
c=int32(uint32(g)>>1)
u=g
x:aq= *_i32(a,uint32(l0+c<<2))
P=Fn16134(m,h,aq)
a=m.M
Q=0
if base.B2i32(P!= -2)&base.B2i32(P<=Q)==Q{goto y
}
S=u-c
if uint32(S)<=1{goto z
}
v=c
T=u
U=S
A:t=v
c=int32(uint32(U)>>1)+v
u=T
goto x
i:if uint32(g)<uint32(l){w=l
goto h
}
d=l
goto d
z:l=c+1
goto i
y:R=c-t
if 2<=uint32(R){v=t
T=c
U=R
goto A
}
l=c
goto i
a:return
o:j=x
goto c
B:j=al
goto c
j:al=1
if al<D{e=D
goto p
}
goto B
k:q=e-1
z=X
C:f=b+16+z
aa=4
A= *_i32(a,uint32(f-aa))
ab=f-12
i= *_i32(a,uint32(ab))
ac=A+i
ad=f-20
B= *_i32(a,uint32(ad))
C=q+1
if uint32(aa)<=uint32(C){goto D
}
ae=0
E:af=base.B2i32(uint32(B)<=uint32(ac))|ae
if base.B2i32(af==0)&base.B2i32(uint32(A)<uint32(i))!=0{D=C
goto j
}
if af==0{goto l
}
if uint32(i)<=uint32(A){goto l
}
Fn16137(m,l0,b+16,q,b+1048)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(ad))=i+B
aH= *_i64(a,uint32(f-8))
*_i64(a,uint32(f-16))=aH
F:ag=1
ah=q-ag
if ah!=ag{q=ah
z=z-8
goto C
}
goto r
q:X=e<<3
y=X+(b+16)
Y= *_i32(a,uint32(y-12))
Z= *_i32(a,uint32(y-4))
if uint32(Y)<=uint32(Z){goto k
}
ay= *_i32(a,uint32(y-20))
if uint32(ay)<=uint32(Y+Z){goto k
}
j=e
goto c
D:aB= *_i32(a,uint32(f-28))
ae=base.B2i32(uint32(aB)<=uint32(i+B))
goto E
l:Fn16137(m,l0,b+16,C,b+1048)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(ab))=ac
goto F
s:if l1!=ak{D=2
goto j
}
goto e
goto e
}
func Fn16225(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,G,c,H,I,h,J,i,K,L,N,t,f,g,O int32
var P,u,Q,b,R,S,T,j,U,V,W,k,X,Y,Z,n int32
var aa,ab,o,ac,ad,v,p,l,w,x,y,q,r,d,z,ae int32
var af,A,s,B,C,D,ag,ah,ai int32
var e int64
E=m.G0
F=m.G4
if E-F<65536{goto h
}
G=m.G0
c=G-48
m.G0=c
if l0==0{goto b
}
switch l1{case 0:goto i
case 1:goto e
default:}
*_i32(a,uint32(c))=8536904
Fn16140(m,l0,12,9742251,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=c+48
return
h:base.Wasm_trap_unreachable()
for{}
e:Y= *_i32(a,uint32(l0)+20)
if Y<=0{goto j
}
n= *_i32(a,uint32(l0)+16)
if n==0{goto f
}
aa= *_i32(a,uint32(n))
if aa==4{v=n
goto g
}
Fn16215(m,l0,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
o= *_i32(a,uint32(l0)+16)
if o==0{goto f
}
ac= *_i32(a,uint32(o))
if ac==4{v=o
goto g
}
f: *_i32(a,uint32(c)+32)=8922361
Fn16140(m,l0,11,9742251,c+32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
i:H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H)+4)
h=Fn15408(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if h==0{goto k
}
l:t= *_i32(a,uint32(l0)+12)
if t==0{goto c
}
f= *_i32(a,uint32(t)+200)
if f==0{goto c
}
g= *_i32(a,uint32(f)+4)
if g==0{goto c
}
*_i32(a,uint32(g))=4
O= *_i32(a,uint32(g)+24)
*_i32(a,uint32(f)+4)=O
*_i32(a,uint32(g)+24)=h
P= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=P-1
k=g
d:Fn16145(m,l0,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
c:u=0
Q= *(*int32)(unsafe.Add(a,_consts[74]))
b=m.T0[Q].(func(*base.Module,int32)int32)(m,48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b!=0{goto m
}
S= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[S].(func(*base.Module,int32))(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
j= *_i32(a,uint32(l0)+12)
if j==0{k=u
goto d
}
U= *_i32(a,uint32(j)+132)
V= *_i32(a,uint32(j)+128)
Fn15147(m,U,0,V,12,j+136)
a=m.M
W=m.ExcPending
if W==0{k=u
goto d
}
a:return
k: *_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{goto c
}
K= *_i32(a,uint32(i)+132)
L= *_i32(a,uint32(i)+128)
Fn15147(m,K,0,L,12,i+136)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto l
m:e=0
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b)+24)=h
*_i32(a,uint32(b))=4
k=b
goto d
j: *_i32(a,uint32(c)+16)=8648501
Fn16140(m,l0,23,9742251,c+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
g:p= *_i32(a,uint32(v)+24)
if p==0{goto b
}
l=p
n:w=int32(*_u8(a,uint32(l)))
x=w-9
if int32(1)<<(uint(x)%32)&8388627!=0{goto o
}
y=0
p:if y!=0{goto q
}
q=l
r=w
d=p
z=0
r:switch r&255{case 0:goto s
default:case 9,10,13,32:B=1
C=d
goto t
}
if z!=0{goto u
}
A=r
s=d
v: *_u8(a,uint32(s))=uint8(A)
B=0
C=s+1
t:D=q+1
ag=int32(*_u8(a,uint32(D)))
q=D
r=ag
d=C
z=B
goto r
o:y=base.B2i32(uint32(x)<=23)
goto p
q:l=l+1
goto n
s:ah=0
*_u8(a,uint32(d))=uint8(ah)
goto b
u:ae=32
*_u8(a,uint32(d))=uint8(ae)
af=int32(*_u8(a,uint32(q)))
A=af
s=d+1
goto v
}
func Fn18349(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var A,h,k,p,B,C,D,q,E,r,F,G,s,H,f,t int32
var i,I,J,l,K,b,u,n,d,L,N,O,o,P,c,Q int32
var v,w,g,j,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var x,y,ad,ae,z,af,ag,e int32
A=m.G0
h=A-16
m.G0=h
if l4==2{b=l3
goto h
}
if l0==0{f=l3
goto e
}
k=h+12
if k==0{goto i
}
p= *_i32(a,uint32(l0)+4)
if p==0{goto l
}
B= *_i32(a,uint32(p))
*_i32(a,uint32(k))=B
i:C= *_i32(a,uint32(h)+12)
if C!= -1{goto m
}
D= *_i32(a,uint32(l0))
q=Fn19065(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l3==0{goto n
}
if q==l3{f=l3
goto e
}
r=169
o:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9132372,r,8690158)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s=0
Fn17930(m,16,102,s,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
b:m.G0=h+16
return e
h:switch b-1034{case 0:goto p
case 1:n=1
goto j
default:}
if b!=1087{goto q
}
p:if b!=1034{goto r
}
u=0
s:n=u
j:d=Fn18342(m,l5,n,1,l6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto t
}
if l4==0{goto u
}
c=Fn18344(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if c==0{goto v
}
if l4==2{goto w
}
w=32
switch b-1034{case 0:g=w
goto f
case 1:goto x
default:}
if b==1087{g=w
goto f
}
g=57
f:if g==0{goto c
}
base.MemoryCopy(m,c,l1,g)
c:ab=Fn18346(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{e=d
goto b
}
x=212
y=166
y:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9132372,x,8690158)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
z=0
Fn17930(m,16,y,z,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
z:Fn18343(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=0
goto b
e:if l1==0{goto k
}
if f==0{goto k
}
t=32
switch f-1034{case 0:i=t
goto g
case 1:goto A
default:}
if f==1087{i=t
goto g
}
i=57
g:if l2==i{b=f
goto h
}
k:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9132372,175,8690158)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=0
Fn17930(m,16,102,l,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=l
goto b
l: *_i32(a,uint32(k))= -1
goto i
m:r=163
goto o
a:return 0
n:f=q
goto e
A:i=56
goto g
q:n=3
goto j
r:u=2
goto s
t:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9132372,182,8690158)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
Fn17930(m,16,524304,o,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=o
goto b
u:if l2==0{e=d
goto b
}
base.MemoryCopy(m,d+9,l1,l2)
e=d
goto b
v:x=192
y=524304
goto y
d:R=Fn19278(m,l5,c,j,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<=0{goto z
}
if b==1034{goto B
}
if b!=1035{goto c
}
X=int32(*_u8(a,uint32(c)))
Y=X&252
*_u8(a,uint32(c))=uint8(Y)
Z=int32(*_u8(a,uint32(c)+55))
aa=Z|128
*_u8(a,uint32(c)+55)=uint8(aa)
goto c
C:j=56
goto d
w:v=32
switch b-1034{case 0:j=v
goto d
case 1:goto C
default:}
if b==0{goto c
}
if b==1087{j=v
goto d
}
j=57
goto d
x:g=56
goto f
B:T=int32(*_u8(a,uint32(c)))
U=T&248
*_u8(a,uint32(c))=uint8(U)
V=int32(*_u8(a,uint32(c)+31))
W=V&63|64
*_u8(a,uint32(c)+31)=uint8(W)
goto c
}
func Fn19756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,X,d,Y,z,f,r,Z,aa,ab,g,v,ac,e,ad,ae int32
var af,A,ag,s,h,ah,ai,B,aj,C,ak,al,D,am,E,F int32
var t,an,ao,ap,aq,b,G,ar,H,i,w,u,as,at,au,j int32
var I,av,J,x,aw,K,L,N,O,P,Q,ax,R,ay,az,aA int32
var S,aB,aC,aD,T,c,aE,aF,aG,aH,aI,aJ,aK,k,l,n int32
var o,aL,aM,U,aN,aO,aP,aQ,aR,aS,p,V,aT,W,aU,aV int32
var aW,aX,y int32
q=0
X=m.G0
d=X-16
m.G0=d
*_i32(a,uint32(d)+12)=q
if l2==q{goto k
}
Y= *_i32(a,uint32(l2))
z=Y
l:if z<=0{y=q
goto g
}
f=q
m:r=0
if l2==r{g=r
goto d
}
if f<0{g=r
goto d
}
Z= *_i32(a,uint32(l2))
if Z<=f{g=r
goto d
}
aa= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(aa+f<<2))
g=ab
d:v= *_i32(a,uint32(g)+8)
ac= *_i32(a,uint32(g)+4)
e=Fn19786(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if e==0{goto n
}
s=0
h=d+12
if h==s{goto h
}
if e==0{goto h
}
if v!=0{goto o
}
h:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9122411,167,9232609)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
B=0
Fn17930(m,34,107,B,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
p=0
b:if p!=0{goto p
}
Fn17052(m,e)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
q:aV= *_i32(a,uint32(d)+12)
Fn17094(m,aV,24358376)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
y=0
g:m.G0=d+16
return y
k:z= -1
goto l
r:aX= *_i32(a,uint32(d)+12)
y=aX
goto g
a:return 0
n:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9122411,125,9106954)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A=0
Fn17930(m,34,131,A,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto q
o:C=Fn37997(m,v)
a=m.M
if 65<=C{goto s
}
E= *_i32(a,uint32(h))
if E!=0{b=E
goto i
}
F=524301
t=Fn17099(m,24358376)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if t==0{goto t
}
ao= *_i32(a,uint32(t))
ap=Fn17000(m,ao,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{b=t
goto i
}
k=s
l=t
n=F
o=182
c:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9122411,o,9232609)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
U=0
Fn17930(m,34,n,U,U)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17094(m,k,24358296)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(h))
if aP!=0{goto j
}
Fn17094(m,l,24358376)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j:p=0
goto b
s:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9122411,173,9232609)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
Fn17930(m,34,132,D,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
p=0
goto b
u:aR= *_i32(a,uint32(c))
Fn17052(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(h))=b
*_i32(a,uint32(c))=e
p=1
goto b
i:G= *_i32(a,uint32(b)+4)
if G==0{goto v
}
ar= *_i32(a,uint32(G))
H=ar
w:if H<=0{goto e
}
i=s
x:w= *_i32(a,uint32(b)+4)
u=0
if w==u{j=u
goto f
}
if i<0{j=u
goto f
}
as= *_i32(a,uint32(w))
if as<=i{j=u
goto f
}
at= *_i32(a,uint32(w)+4)
au= *_i32(a,uint32(at+i<<2))
j=au
f:I= *_i32(a,uint32(j))
av= *_i32(a,uint32(I)+4)
J=256
x=av&J
aw= *_i32(a,uint32(e)+4)
if x!=aw&J{goto y
}
L=Fn17056(m,I,e)
a=m.M
if x!=0{goto z
}
N=L
A:O=N
B:if O!=0{goto C
}
ay= *_i32(a,uint32(j)+4)
if ay==0{goto e
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9122411,188,9232609)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
S=0
Fn17930(m,34,133,S,S)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(h))
if aC!=0{goto j
}
Fn17094(m,b,24358376)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
p=0
goto b
t:k=s
l=0
n=F
o=178
goto c
e:T=524301
c=Fn17099(m,24358296)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c==0{goto D
}
aF= *_i32(a,uint32(c)+4)
aG=Fn17049(m,aF,v,C)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{k=c
l=b
n=T
o=200
goto c
}
aI= *_i32(a,uint32(b)+4)
aJ=Fn19448(m,aI,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto u
}
k=c
l=b
n=524303
o=204
goto c
v:H= -1
goto w
y:if x!=0{goto E
}
K=1
F:O=K
goto B
E:K= -1
goto F
z:N=0-L
goto A
C:P=i+1
Q= *_i32(a,uint32(b)+4)
if Q==0{goto G
}
ax= *_i32(a,uint32(Q))
R=ax
H:if P<R{i=P
goto x
}
goto e
G:R= -1
goto H
D:k=0
l=b
n=T
o=195
goto c
p:V=f+1
if l2==0{goto I
}
aT= *_i32(a,uint32(l2))
W=aT
J:if W<=V{goto r
}
f=V
goto m
I:W= -1
goto J
}
func Fn21649(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,q,b,j,g,d,c,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,k,G,H,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X,e,l,n,o,Y,p,Z,aa int32
var f int32
var h int64
i=0
q=m.G0
b=q-128
m.G0=b
if l0==i{f=i
goto c
}
h=0
*_i64(a,uint32(b)+120)=h
*_i64(a,uint32(b)+112)=h
*_i64(a,uint32(b)+104)=h
*_i64(a,uint32(b)+96)=h
*_i64(a,uint32(b)+88)=h
*_i64(a,uint32(b)+80)=h
if l1==0{goto d
}
j= *_i32(a,uint32(l1))
if j==0{goto d
}
g=l1
d=j
c=i
f:r=int32(*_u8(a,uint32(d)))
switch r-100{case 0:goto g
default:e=c
case 5:goto h
case 7:goto i
case 12:goto j
case 15:goto k
}
a:l=g+20
n= *_i32(a,uint32(l))
if n!=0{g=l
d=n
c=e
goto f
}
d:o= *_i32(a,uint32(l0))
if o==0{goto l
}
Y= *_i32(a,uint32(o)+4)
p=Y
m:Z=Fn21645(m,l0,b+80,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
f=Z
c:m.G0=b+128
return f
e: *_i32(a,uint32(b)+80)=g
e=c
goto a
k:T=Fn37990(m,8510782,d+1)
a=m.M
if T!=0{e=c
goto a
}
U= *_i32(a,uint32(b)+80)
if U==0{goto e
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
Fn17929(m,9112094,232,8673523)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(b)+64)=d
Fn17930(m,57,252,9040380,b- -64)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
f=0
goto c
j:O=Fn37990(m,8594314,d+1)
a=m.M
if O!=0{e=c
goto a
}
P= *_i32(a,uint32(b)+84)
if P!=0{goto n
}
*_i32(a,uint32(b)+84)=g
e=c
goto a
i:G=int32(*_u8(a,uint32(d)+1))
if G!=101{e=c
goto a
}
H=int32(*_u8(a,uint32(d)+2))
if H!=121{e=c
goto a
}
I=int32(*_u8(a,uint32(d)+3))
if I!=0{e=c
goto a
}
J= *_i32(a,uint32(b)+80)
if J==0{goto e
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
Fn17929(m,9112094,208,8673523)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(b)+32)=d
Fn17930(m,57,252,9040380,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f=0
goto c
h:C=Fn37990(m,8706198,d+1)
a=m.M
if C!=0{e=c
goto a
}
if 5<=c{goto o
}
*_i32(a,uint32(b+104+c<<2))=g
k=c+1
*_i32(a,uint32(b)+124)=k
e=k
goto a
g:s=int32(*_u8(a,uint32(d)+1))
if s!=105{e=c
goto a
}
t=int32(*_u8(a,uint32(d)+2))
if t!=103{e=c
goto a
}
u=int32(*_u8(a,uint32(d)+3))
if u!=101{e=c
goto a
}
v=int32(*_u8(a,uint32(d)+4))
if v!=115{e=c
goto a
}
w=int32(*_u8(a,uint32(d)+5))
if w!=116{e=c
goto a
}
x=int32(*_u8(a,uint32(d)+6))
if x!=0{e=c
goto a
}
y= *_i32(a,uint32(b)+88)
if y==0{*_i32(a,uint32(b)+88)=g
e=c
goto a
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
Fn17929(m,9112094,158,8673523)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(b))=d
Fn17930(m,57,252,9040380,b)
a=m.M
B=m.ExcPending
if B==0{f=0
goto c
}
b:return 0
o:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn17929(m,9112094,174,8673523)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(b)+20)=5
*_i32(a,uint32(b)+16)=d
Fn17930(m,57,126,8590149,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
f=0
goto c
n:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
Fn17929(m,9112094,221,8673523)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(b)+48)=d
Fn17930(m,57,252,9040380,b+48)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
f=0
goto c
l:p=0
goto m
}
func Fn22097(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,L,j,B,d,b,k,p,q,l,n,o,r,s,N,O int32
var P,Q,R,S,C,D,T,y,x,U,V,W,t,e,f,u int32
var v,w,h,i,E,F,X,Y,z,Z,aa,G,ab,ac,H,ad int32
var I,ae,af,ag,ah,ai,A,aj,J,ak,al,K,am,an,ao,ap int32
var c int32
g=0
L=m.G0
j=L-16
m.G0=j
if l0==g{goto i
}
if l1==0{goto e
}
B= *_i32(a,uint32(l1))
if B==0{goto e
}
d=l1
b=B
k=g
p=g
q=g
l=g
n=g
o=g
r=g
s=g
j:N=int32(*_u8(a,uint32(b)))
switch N-99{case 0:goto k
default:t=k
e=p
f=q
u=l
v=n
w=o
h=r
i=s
case 8:goto l
case 16:goto m
case 21:goto n
}
d:E=d+20
F= *_i32(a,uint32(E))
if F!=0{d=E
b=F
k=t
p=e
q=f
l=u
n=v
o=w
r=h
s=i
goto j
}
if i==0{goto g
}
X=Fn18895(m,i,l0+28)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto g
}
c=0
b:m.G0=j+16
return c
i:c=0
goto b
e:c=1
goto b
c:t=k
e=p
f=q
u=l
v=n
w=o
h=r
i=s
goto d
f:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9109053,x,8673679)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(j))=b
Fn17930(m,57,252,9040380,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=0
goto b
n:C=int32(*_u8(a,uint32(b)+1))
if C!=111{goto o
}
D=int32(*_u8(a,uint32(b)+2))
if D!=102{goto p
}
T=int32(*_u8(a,uint32(b)+3))
y=T
h:if y!=0{goto c
}
if o==0{t=k
e=p
f=q
u=l
v=n
w=d
h=r
i=d
goto d
}
x=260
goto f
m:S=Fn37990(m,8873217,b+1)
a=m.M
if S!=0{goto c
}
if l==0{t=k
e=p
f=q
u=d
v=n
w=o
h=d
i=s
goto d
}
x=249
goto f
l:P=int32(*_u8(a,uint32(b)+1))
if P!=101{goto c
}
Q=int32(*_u8(a,uint32(b)+2))
if Q!=121{goto c
}
R=int32(*_u8(a,uint32(b)+3))
if R!=0{goto c
}
if n==0{t=k
e=p
f=d
u=l
v=d
w=o
h=r
i=s
goto d
}
x=223
goto f
k:O=Fn37990(m,8773235,b+1)
a=m.M
if O!=0{goto c
}
if k==0{t=d
e=d
f=q
u=l
v=n
w=o
h=r
i=s
goto d
}
x=189
goto f
o:y=111-C
goto h
p:y=102-D
goto h
a:return 0
g:if h!=0{goto q
}
r:if f!=0{goto s
}
t:if e==0{goto e
}
A=0
aj= *_i32(a,uint32(e)+4)
if aj!=5{c=A
goto b
}
J= *_i32(a,uint32(e)+12)
if 513<=uint32(J){goto u
}
an= *_i32(a,uint32(e)+8)
ao=Fn20601(m,l0+704,l0+24,an,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=A
goto b
}
goto e
q:z=0
*_i32(a,uint32(j)+12)=z
Z=Fn18900(m,h,j+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{c=z
goto b
}
G= *_i32(a,uint32(j)+12)
if!(2097152<=uint32(G)){*_i32(a,uint32(l0)+16)=G
goto r
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9119955,457,8568254)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
H=0
Fn17930(m,57,217,H,H)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=z
goto b
s:I=0
ae= *_i32(a,uint32(f)+4)
if ae!=5{c=I
goto b
}
af= *_i32(a,uint32(f)+8)
ag= *_i32(a,uint32(f)+12)
ah=Fn22098(m,l0,af,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{c=I
goto b
}
goto t
u:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9119955,484,8568254)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
K=0
Fn17930(m,57,111,K,K)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=A
goto b
}
func Fn22695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var hT,f,b7,b,b8,b9,d,j,P,k,Q,ca,R,e,S,hU int32
var cb,hV,c,cc,cd,l,n,T,U,ce,V,o,cf,g,W,p int32
var cg,ch,ci,cj,X,ck,cl,Y,hW,cm,hX,cn,co,Z,cp,cq int32
var aa,cr,cs,ct,ab,cu,cv,ac,cw,cx,ad,cy,cz,q,cA,cB int32
var cC,ae,cD,cE,af,hY,cF,hZ,cG,cH,ag,cI,cJ,ah,cK,cL int32
var cM,ai,cN,cO,aj,cP,cQ,ak,cR,cS,r,cT,cU,cV,al,cW int32
var cX,am,h0,cY,h1,cZ,c0,an,c1,c2,ao,c3,c4,c5,ap,c6 int32
var c7,aq,c8,c9,ar,da,db,s,dc,dd,de,as,df,dg,at,h2 int32
var dh,h3,di,dj,au,dk,dl,av,dm,dn,do,aw,dp,dq,ax,dr int32
var ds,ay,dt,du,t,dv,dw,dx,az,dy,dz,aA,h4,dA,h5,dB int32
var dC,aB,dD,dE,aC,dF,dG,dH,aD,dI,dJ,aE,dK,dL,aF,dM int32
var dN,u,dO,dP,dQ,aG,dR,dS,aH,h6,dT,h7,dU,dV,aI,dW int32
var dX,aJ,dY,dZ,d0,aK,d1,d2,aL,d3,d4,aM,d5,d6,v,d7 int32
var d8,d9,aN,ea,eb,aO,h8,ec,h9,ed,ee,aP,ef,eg,aQ,eh int32
var ei,ej,aR,ek,el,aS,em,en,aT,eo,ep,w,eq,er,es,aU int32
var et,eu,aV,ia,ev,ib,ew,ex,aW,ey,ez,aX,eA,eB,eC,aY int32
var eD,eE,aZ,eF,eG,a0,eH,eI,x,eJ,eK,eL,a1,eM,eN,eO int32
var ic,id,eP,eQ,a2,eR,eS,eT,eU,eV,a3,eW,eX,y,a4,eY int32
var ie,ig,eZ,z,e0,e1,A,a5,a6,e2,a7,B,e3,h,a8,C int32
var e4,e5,e6,e7,a9,e8,e9,ba,ih,fa,ii,fb,fc,bb,fd,fe int32
var bc,ff,fg,fh,bd,fi,fj,be,fk,fl,bf,fm,fn,D,fo,fp int32
var fq,bg,fr,fs,bh,ij,ft,ik,fu,fv,bi,fw,fx,bj,fy,fz int32
var fA,bk,fB,fC,bl,fD,fE,bm,fF,fG,E,fH,fI,fJ,bn,fK int32
var fL,bo,il,fM,im,fN,fO,bp,fP,fQ,bq,fR,fS,fT,br,fU int32
var fV,bs,fW,fX,bt,fY,fZ,F,f0,f1,f2,bu,f3,f4,bv,in int32
var f5,io,f6,f7,bw,f8,f9,bx,ga,gb,gc,by,gd,ge,bz,gf int32
var gg,bA,gh,gi,G,gj,gk,gl,bB,gm,gn,bC,ip,gp,iq,gq int32
var gr,bD,gs,gt,bE,gu,gv,gw,bF,gx,gy,bG,gz,gA,bH,gB int32
var gC,H,gD,gE,gF,bI,gG,gH,bJ,ir,gI,is,gJ,gK,bK,gL int32
var gM,bL,gN,gO,gP,bM,gQ,gR,bN,gS,gT,bO,gU,gV,I,gW int32
var gX,gY,bP,gZ,g0,bQ,it,g1,iu,g2,g3,bR,g4,g5,bS,g6 int32
var g7,g8,bT,g9,ha,bU,hb,hc,bV,hd,he,J,hf,hg,hh,bW int32
var hi,hj,bX,iv,hk,iw,hl,hm,bY,hn,ho,bZ,hp,hq,hr,b0 int32
var hs,ht,b1,hu,hv,b2,hw,hx,K,hy,hz,hA,b3,hB,hC,hD int32
var ix,iy,hE,hF,b4,hG,hH,hI,hJ,hK,b5,hL,hM,L,b6,hN int32
var iz,hO,iA,N,hP,hQ,i,O,hR,iB,hS int32
hT=m.G0
f=hT-16
m.G0=f
b7= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(f)+12)=b7
if l3!=0{b=l0+128
b8=1073741824
if uint32(b8)<=uint32(l3){b9=b8
}else{b9=l3
}
d=l0+32
P=l1
Q=l2
R=l3
S=b9
j=P
k=Q
ca=R
e=S
for{hU=int32(*_u8(a,uint32(l0)+80))
cb=1
hV=m.G0
c=hV-16
m.G0=c
cc=f+12
cd= *_i32(a,uint32(cc))
if cd<0{i= -1
}else{l=cd&7
if int32(uint32(hU)>>(uint(cb)%32))&cb!=0{if e==0{i=l
}else{n=l
T=k
U=j
ce=e
for{if n==0{V= *_i32(a,uint32(d))
o=16
cf= -16711936
g=8
*_i32(a,uint32(c)+8)=int32(uint32((V^base.I32_rotr(V,o))&cf)>>(uint(g)%32))^base.I32_rotr(V,g)
W= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+12)=int32(uint32((W^base.I32_rotr(W,o))&cf)>>(uint(g)%32))^base.I32_rotr(W,g)
p=c+g
cg= *_i32(a,uint32(p)+4)
ch= *_i32(a,uint32(b))
ci= *_i32(a,uint32(p))
cj=int32(uint32(ci)>>(uint(o)%32))
X=ch*cj
if X!=0{ck=16
cl=X&65535-int32(uint32(X)>>(uint(ck)%32))
Y=cl-int32(uint32(cl)>>(uint(ck)%32))
}else{Y=1-(cj+ch)
}
hW= *_i32(a,uint32(b)+8)
cm=hW+int32(uint32(cg)>>(uint(o)%32))
hX= *_i32(a,uint32(b)+4)
cn= *_i32(a,uint32(b)+12)
co=cg&65535
Z=cn*co
if Z!=0{cp=16
cq=Z&65535-int32(uint32(Z)>>(uint(cp)%32))
aa=cq-int32(uint32(cq)>>(uint(cp)%32))
}else{aa=1-(cn+co)
}
cr=hX+ci
cs= *_i32(a,uint32(b)+16)
ct=(Y^cm)&65535
ab=cs*ct
if ab!=0{cu=16
cv=ab&65535-int32(uint32(ab)>>(uint(cu)%32))
ac=cv-int32(uint32(cv)>>(uint(cu)%32))
}else{ac=1-(cs+ct)
}
cw=(aa^cr+ac)&65535
cx= *_i32(a,uint32(b)+20)
ad=cw*cx
if ad!=0{cy=16
cz=ad&65535-int32(uint32(ad)>>(uint(cy)%32))
q=cz-int32(uint32(cz)>>(uint(cy)%32))
}else{q=1-(cw+cx)
}
cA=q+ac
cB=(q^Y)&65535
cC= *_i32(a,uint32(b)+24)
ae=cB*cC
if ae!=0{cD=16
cE=ae&65535-int32(uint32(ae)>>(uint(cD)%32))
af=cE-int32(uint32(cE)>>(uint(cD)%32))
}else{af=1-(cB+cC)
}
hY= *_i32(a,uint32(b)+32)
cF=hY+(cA^cr)
hZ= *_i32(a,uint32(b)+28)
cG= *_i32(a,uint32(b)+36)
cH=(cA^aa)&65535
ag=cG*cH
if ag!=0{cI=16
cJ=ag&65535-int32(uint32(ag)>>(uint(cI)%32))
ah=cJ-int32(uint32(cJ)>>(uint(cI)%32))
}else{ah=1-(cG+cH)
}
cK=q^cm+hZ
cL= *_i32(a,uint32(b)+40)
cM=(af^cF)&65535
ai=cL*cM
if ai!=0{cN=16
cO=ai&65535-int32(uint32(ai)>>(uint(cN)%32))
aj=cO-int32(uint32(cO)>>(uint(cN)%32))
}else{aj=1-(cL+cM)
}
cP=(ah^cK+aj)&65535
cQ= *_i32(a,uint32(b)+44)
ak=cP*cQ
if ak!=0{cR=16
cS=ak&65535-int32(uint32(ak)>>(uint(cR)%32))
r=cS-int32(uint32(cS)>>(uint(cR)%32))
}else{r=1-(cP+cQ)
}
cT=r+aj
cU=(r^af)&65535
cV= *_i32(a,uint32(b)+48)
al=cU*cV
if al!=0{cW=16
cX=al&65535-int32(uint32(al)>>(uint(cW)%32))
am=cX-int32(uint32(cX)>>(uint(cW)%32))
}else{am=1-(cU+cV)
}
h0= *_i32(a,uint32(b)+56)
cY=h0+(cT^cK)
h1= *_i32(a,uint32(b)+52)
cZ= *_i32(a,uint32(b)+60)
c0=(cT^ah)&65535
an=cZ*c0
if an!=0{c1=16
c2=an&65535-int32(uint32(an)>>(uint(c1)%32))
ao=c2-int32(uint32(c2)>>(uint(c1)%32))
}else{ao=1-(cZ+c0)
}
c3=r^cF+h1
c4= *_i32(a,uint32(b)+64)
c5=(am^cY)&65535
ap=c4*c5
if ap!=0{c6=16
c7=ap&65535-int32(uint32(ap)>>(uint(c6)%32))
aq=c7-int32(uint32(c7)>>(uint(c6)%32))
}else{aq=1-(c4+c5)
}
c8=(ao^c3+aq)&65535
c9= *_i32(a,uint32(b)+68)
ar=c8*c9
if ar!=0{da=16
db=ar&65535-int32(uint32(ar)>>(uint(da)%32))
s=db-int32(uint32(db)>>(uint(da)%32))
}else{s=1-(c8+c9)
}
dc=s+aq
dd=(s^am)&65535
de= *_i32(a,uint32(b)+72)
as=dd*de
if as!=0{df=16
dg=as&65535-int32(uint32(as)>>(uint(df)%32))
at=dg-int32(uint32(dg)>>(uint(df)%32))
}else{at=1-(dd+de)
}
h2= *_i32(a,uint32(b)+80)
dh=h2+(dc^c3)
h3= *_i32(a,uint32(b)+76)
di= *_i32(a,uint32(b)+84)
dj=(dc^ao)&65535
au=di*dj
if au!=0{dk=16
dl=au&65535-int32(uint32(au)>>(uint(dk)%32))
av=dl-int32(uint32(dl)>>(uint(dk)%32))
}else{av=1-(di+dj)
}
dm=s^cY+h3
dn= *_i32(a,uint32(b)+88)
do=(at^dh)&65535
aw=dn*do
if aw!=0{dp=16
dq=aw&65535-int32(uint32(aw)>>(uint(dp)%32))
ax=dq-int32(uint32(dq)>>(uint(dp)%32))
}else{ax=1-(dn+do)
}
dr=(av^dm+ax)&65535
ds= *_i32(a,uint32(b)+92)
ay=dr*ds
if ay!=0{dt=16
du=ay&65535-int32(uint32(ay)>>(uint(dt)%32))
t=du-int32(uint32(du)>>(uint(dt)%32))
}else{t=1-(dr+ds)
}
dv=t+ax
dw=(t^at)&65535
dx= *_i32(a,uint32(b)+96)
az=dw*dx
if az!=0{dy=16
dz=az&65535-int32(uint32(az)>>(uint(dy)%32))
aA=dz-int32(uint32(dz)>>(uint(dy)%32))
}else{aA=1-(dw+dx)
}
h4= *_i32(a,uint32(b)+104)
dA=h4+(dv^dm)
h5= *_i32(a,uint32(b)+100)
dB= *_i32(a,uint32(b)+108)
dC=(dv^av)&65535
aB=dB*dC
if aB!=0{dD=16
dE=aB&65535-int32(uint32(aB)>>(uint(dD)%32))
aC=dE-int32(uint32(dE)>>(uint(dD)%32))
}else{aC=1-(dB+dC)
}
dF=t^dh+h5
dG= *_i32(a,uint32(b)+112)
dH=(aA^dA)&65535
aD=dG*dH
if aD!=0{dI=16
dJ=aD&65535-int32(uint32(aD)>>(uint(dI)%32))
aE=dJ-int32(uint32(dJ)>>(uint(dI)%32))
}else{aE=1-(dG+dH)
}
dK=(aC^dF+aE)&65535
dL= *_i32(a,uint32(b)+116)
aF=dK*dL
if aF!=0{dM=16
dN=aF&65535-int32(uint32(aF)>>(uint(dM)%32))
u=dN-int32(uint32(dN)>>(uint(dM)%32))
}else{u=1-(dK+dL)
}
dO=u+aE
dP=(u^aA)&65535
dQ= *_i32(a,uint32(b)+120)
aG=dP*dQ
if aG!=0{dR=16
dS=aG&65535-int32(uint32(aG)>>(uint(dR)%32))
aH=dS-int32(uint32(dS)>>(uint(dR)%32))
}else{aH=1-(dP+dQ)
}
h6= *_i32(a,uint32(b)+128)
dT=h6+(dO^dF)
h7= *_i32(a,uint32(b)+124)
dU= *_i32(a,uint32(b)+132)
dV=(dO^aC)&65535
aI=dU*dV
if aI!=0{dW=16
dX=aI&65535-int32(uint32(aI)>>(uint(dW)%32))
aJ=dX-int32(uint32(dX)>>(uint(dW)%32))
}else{aJ=1-(dU+dV)
}
dY=u^dA+h7
dZ= *_i32(a,uint32(b)+136)
d0=(aH^dT)&65535
aK=dZ*d0
if aK!=0{d1=16
d2=aK&65535-int32(uint32(aK)>>(uint(d1)%32))
aL=d2-int32(uint32(d2)>>(uint(d1)%32))
}else{aL=1-(dZ+d0)
}
d3=(aJ^dY+aL)&65535
d4= *_i32(a,uint32(b)+140)
aM=d3*d4
if aM!=0{d5=16
d6=aM&65535-int32(uint32(aM)>>(uint(d5)%32))
v=d6-int32(uint32(d6)>>(uint(d5)%32))
}else{v=1-(d3+d4)
}
d7=v+aL
d8=(v^aH)&65535
d9= *_i32(a,uint32(b)+144)
aN=d8*d9
if aN!=0{ea=16
eb=aN&65535-int32(uint32(aN)>>(uint(ea)%32))
aO=eb-int32(uint32(eb)>>(uint(ea)%32))
}else{aO=1-(d8+d9)
}
h8= *_i32(a,uint32(b)+152)
ec=h8+(d7^dY)
h9= *_i32(a,uint32(b)+148)
ed= *_i32(a,uint32(b)+156)
ee=(d7^aJ)&65535
aP=ed*ee
if aP!=0{ef=16
eg=aP&65535-int32(uint32(aP)>>(uint(ef)%32))
aQ=eg-int32(uint32(eg)>>(uint(ef)%32))
}else{aQ=1-(ed+ee)
}
eh=v^dT+h9
ei= *_i32(a,uint32(b)+160)
ej=(aO^ec)&65535
aR=ei*ej
if aR!=0{ek=16
el=aR&65535-int32(uint32(aR)>>(uint(ek)%32))
aS=el-int32(uint32(el)>>(uint(ek)%32))
}else{aS=1-(ei+ej)
}
em=(aQ^eh+aS)&65535
en= *_i32(a,uint32(b)+164)
aT=em*en
if aT!=0{eo=16
ep=aT&65535-int32(uint32(aT)>>(uint(eo)%32))
w=ep-int32(uint32(ep)>>(uint(eo)%32))
}else{w=1-(em+en)
}
eq=w+aS
er=(w^aO)&65535
es= *_i32(a,uint32(b)+168)
aU=er*es
if aU!=0{et=16
eu=aU&65535-int32(uint32(aU)>>(uint(et)%32))
aV=eu-int32(uint32(eu)>>(uint(et)%32))
}else{aV=1-(er+es)
}
ia= *_i32(a,uint32(b)+176)
ev=ia+(eq^eh)
ib= *_i32(a,uint32(b)+172)
ew= *_i32(a,uint32(b)+180)
ex=(eq^aQ)&65535
aW=ew*ex
if aW!=0{ey=16
ez=aW&65535-int32(uint32(aW)>>(uint(ey)%32))
aX=ez-int32(uint32(ez)>>(uint(ey)%32))
}else{aX=1-(ew+ex)
}
eA=w^ec+ib
eB= *_i32(a,uint32(b)+184)
eC=(aV^ev)&65535
aY=eB*eC
if aY!=0{eD=16
eE=aY&65535-int32(uint32(aY)>>(uint(eD)%32))
aZ=eE-int32(uint32(eE)>>(uint(eD)%32))
}else{aZ=1-(eB+eC)
}
eF=(aX^eA+aZ)&65535
eG= *_i32(a,uint32(b)+188)
a0=eF*eG
if a0!=0{eH=16
eI=a0&65535-int32(uint32(a0)>>(uint(eH)%32))
x=eI-int32(uint32(eI)>>(uint(eH)%32))
}else{x=1-(eF+eG)
}
eJ=x+aZ
eK=(x^aV)&65535
eL= *_i32(a,uint32(b)+192)
a1=eK*eL
if a1!=0{eM=16
eN=a1&65535-int32(uint32(a1)>>(uint(eM)%32))
eO=eN-int32(uint32(eN)>>(uint(eM)%32))
}else{eO=1-(eK+eL)
}
ic= *_i32(a,uint32(b)+200)
id= *_i32(a,uint32(b)+196)
eP= *_i32(a,uint32(b)+204)
eQ=(eJ^aX)&65535
a2=eP*eQ
if a2!=0{eR=16
eS=a2&65535-int32(uint32(a2)>>(uint(eR)%32))
eT=eS-int32(uint32(eS)>>(uint(eR)%32))
}else{eT=1-(eQ+eP)
}
eU=65535
eV=16
*_i32(a,uint32(p)+4)=eT&eU|(ic+(x^ev))<<(uint(eV)%32)
*_i32(a,uint32(p))=(id+(eJ^eA))&eU|eO<<(uint(eV)%32)
a3= *_i32(a,uint32(c)+8)
eW=16
eX= -16711936
y=8
*_i32(a,uint32(d))=int32(uint32((a3^base.I32_rotr(a3,eW))&eX)>>(uint(y)%32))^base.I32_rotr(a3,y)
a4= *_i32(a,uint32(c)+12)
*_i32(a,uint32(d)+4)=int32(uint32((a4^base.I32_rotr(a4,eW))&eX)>>(uint(y)%32))^base.I32_rotr(a4,y)
}else{}
eY=n+d
ie=int32(*_u8(a,uint32(eY)))
ig=int32(*_u8(a,uint32(T)))
eZ=ie^ig
*_u8(a,uint32(U))=uint8(eZ)
*_u8(a,uint32(eY))=uint8(eZ)
z=1
e0=(n+z)&7
e1=ce-z
if e1!=0{n=e0
T=T+z
U=U+z
ce=e1
continue
}
break
break
}
i=e0
}
}else{if e==0{i=l
}else{A=l
a5=k
a6=j
e2=e
for{if A==0{a7= *_i32(a,uint32(d))
B=16
e3= -16711936
h=8
*_i32(a,uint32(c)+8)=int32(uint32((a7^base.I32_rotr(a7,B))&e3)>>(uint(h)%32))^base.I32_rotr(a7,h)
a8= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+12)=int32(uint32((a8^base.I32_rotr(a8,B))&e3)>>(uint(h)%32))^base.I32_rotr(a8,h)
C=c+h
e4= *_i32(a,uint32(C)+4)
e5= *_i32(a,uint32(b))
e6= *_i32(a,uint32(C))
e7=int32(uint32(e6)>>(uint(B)%32))
a9=e5*e7
if a9!=0{e8=16
e9=a9&65535-int32(uint32(a9)>>(uint(e8)%32))
ba=e9-int32(uint32(e9)>>(uint(e8)%32))
}else{ba=1-(e7+e5)
}
ih= *_i32(a,uint32(b)+8)
fa=ih+int32(uint32(e4)>>(uint(B)%32))
ii= *_i32(a,uint32(b)+4)
fb= *_i32(a,uint32(b)+12)
fc=e4&65535
bb=fb*fc
if bb!=0{fd=16
fe=bb&65535-int32(uint32(bb)>>(uint(fd)%32))
bc=fe-int32(uint32(fe)>>(uint(fd)%32))
}else{bc=1-(fb+fc)
}
ff=ii+e6
fg= *_i32(a,uint32(b)+16)
fh=(ba^fa)&65535
bd=fg*fh
if bd!=0{fi=16
fj=bd&65535-int32(uint32(bd)>>(uint(fi)%32))
be=fj-int32(uint32(fj)>>(uint(fi)%32))
}else{be=1-(fg+fh)
}
fk=(bc^ff+be)&65535
fl= *_i32(a,uint32(b)+20)
bf=fk*fl
if bf!=0{fm=16
fn=bf&65535-int32(uint32(bf)>>(uint(fm)%32))
D=fn-int32(uint32(fn)>>(uint(fm)%32))
}else{D=1-(fk+fl)
}
fo=D+be
fp=(D^ba)&65535
fq= *_i32(a,uint32(b)+24)
bg=fp*fq
if bg!=0{fr=16
fs=bg&65535-int32(uint32(bg)>>(uint(fr)%32))
bh=fs-int32(uint32(fs)>>(uint(fr)%32))
}else{bh=1-(fp+fq)
}
ij= *_i32(a,uint32(b)+32)
ft=ij+(fo^ff)
ik= *_i32(a,uint32(b)+28)
fu= *_i32(a,uint32(b)+36)
fv=(fo^bc)&65535
bi=fu*fv
if bi!=0{fw=16
fx=bi&65535-int32(uint32(bi)>>(uint(fw)%32))
bj=fx-int32(uint32(fx)>>(uint(fw)%32))
}else{bj=1-(fu+fv)
}
fy=D^fa+ik
fz= *_i32(a,uint32(b)+40)
fA=(bh^ft)&65535
bk=fz*fA
if bk!=0{fB=16
fC=bk&65535-int32(uint32(bk)>>(uint(fB)%32))
bl=fC-int32(uint32(fC)>>(uint(fB)%32))
}else{bl=1-(fz+fA)
}
fD=(bj^fy+bl)&65535
fE= *_i32(a,uint32(b)+44)
bm=fD*fE
if bm!=0{fF=16
fG=bm&65535-int32(uint32(bm)>>(uint(fF)%32))
E=fG-int32(uint32(fG)>>(uint(fF)%32))
}else{E=1-(fD+fE)
}
fH=E+bl
fI=(E^bh)&65535
fJ= *_i32(a,uint32(b)+48)
bn=fI*fJ
if bn!=0{fK=16
fL=bn&65535-int32(uint32(bn)>>(uint(fK)%32))
bo=fL-int32(uint32(fL)>>(uint(fK)%32))
}else{bo=1-(fI+fJ)
}
il= *_i32(a,uint32(b)+56)
fM=il+(fH^fy)
im= *_i32(a,uint32(b)+52)
fN= *_i32(a,uint32(b)+60)
fO=(fH^bj)&65535
bp=fN*fO
if bp!=0{fP=16
fQ=bp&65535-int32(uint32(bp)>>(uint(fP)%32))
bq=fQ-int32(uint32(fQ)>>(uint(fP)%32))
}else{bq=1-(fN+fO)
}
fR=E^ft+im
fS= *_i32(a,uint32(b)+64)
fT=(bo^fM)&65535
br=fS*fT
if br!=0{fU=16
fV=br&65535-int32(uint32(br)>>(uint(fU)%32))
bs=fV-int32(uint32(fV)>>(uint(fU)%32))
}else{bs=1-(fS+fT)
}
fW=(bq^fR+bs)&65535
fX= *_i32(a,uint32(b)+68)
bt=fW*fX
if bt!=0{fY=16
fZ=bt&65535-int32(uint32(bt)>>(uint(fY)%32))
F=fZ-int32(uint32(fZ)>>(uint(fY)%32))
}else{F=1-(fW+fX)
}
f0=F+bs
f1=(F^bo)&65535
f2= *_i32(a,uint32(b)+72)
bu=f1*f2
if bu!=0{f3=16
f4=bu&65535-int32(uint32(bu)>>(uint(f3)%32))
bv=f4-int32(uint32(f4)>>(uint(f3)%32))
}else{bv=1-(f1+f2)
}
in= *_i32(a,uint32(b)+80)
f5=in+(f0^fR)
io= *_i32(a,uint32(b)+76)
f6= *_i32(a,uint32(b)+84)
f7=(f0^bq)&65535
bw=f6*f7
if bw!=0{f8=16
f9=bw&65535-int32(uint32(bw)>>(uint(f8)%32))
bx=f9-int32(uint32(f9)>>(uint(f8)%32))
}else{bx=1-(f6+f7)
}
ga=F^fM+io
gb= *_i32(a,uint32(b)+88)
gc=(bv^f5)&65535
by=gb*gc
if by!=0{gd=16
ge=by&65535-int32(uint32(by)>>(uint(gd)%32))
bz=ge-int32(uint32(ge)>>(uint(gd)%32))
}else{bz=1-(gb+gc)
}
gf=(bx^ga+bz)&65535
gg= *_i32(a,uint32(b)+92)
bA=gf*gg
if bA!=0{gh=16
gi=bA&65535-int32(uint32(bA)>>(uint(gh)%32))
G=gi-int32(uint32(gi)>>(uint(gh)%32))
}else{G=1-(gf+gg)
}
gj=G+bz
gk=(G^bv)&65535
gl= *_i32(a,uint32(b)+96)
bB=gk*gl
if bB!=0{gm=16
gn=bB&65535-int32(uint32(bB)>>(uint(gm)%32))
bC=gn-int32(uint32(gn)>>(uint(gm)%32))
}else{bC=1-(gk+gl)
}
ip= *_i32(a,uint32(b)+104)
gp=ip+(gj^ga)
iq= *_i32(a,uint32(b)+100)
gq= *_i32(a,uint32(b)+108)
gr=(gj^bx)&65535
bD=gq*gr
if bD!=0{gs=16
gt=bD&65535-int32(uint32(bD)>>(uint(gs)%32))
bE=gt-int32(uint32(gt)>>(uint(gs)%32))
}else{bE=1-(gq+gr)
}
gu=G^f5+iq
gv= *_i32(a,uint32(b)+112)
gw=(bC^gp)&65535
bF=gv*gw
if bF!=0{gx=16
gy=bF&65535-int32(uint32(bF)>>(uint(gx)%32))
bG=gy-int32(uint32(gy)>>(uint(gx)%32))
}else{bG=1-(gv+gw)
}
gz=(bE^gu+bG)&65535
gA= *_i32(a,uint32(b)+116)
bH=gz*gA
if bH!=0{gB=16
gC=bH&65535-int32(uint32(bH)>>(uint(gB)%32))
H=gC-int32(uint32(gC)>>(uint(gB)%32))
}else{H=1-(gz+gA)
}
gD=H+bG
gE=(H^bC)&65535
gF= *_i32(a,uint32(b)+120)
bI=gE*gF
if bI!=0{gG=16
gH=bI&65535-int32(uint32(bI)>>(uint(gG)%32))
bJ=gH-int32(uint32(gH)>>(uint(gG)%32))
}else{bJ=1-(gE+gF)
}
ir= *_i32(a,uint32(b)+128)
gI=ir+(gD^gu)
is= *_i32(a,uint32(b)+124)
gJ= *_i32(a,uint32(b)+132)
gK=(gD^bE)&65535
bK=gJ*gK
if bK!=0{gL=16
gM=bK&65535-int32(uint32(bK)>>(uint(gL)%32))
bL=gM-int32(uint32(gM)>>(uint(gL)%32))
}else{bL=1-(gJ+gK)
}
gN=H^gp+is
gO= *_i32(a,uint32(b)+136)
gP=(bJ^gI)&65535
bM=gO*gP
if bM!=0{gQ=16
gR=bM&65535-int32(uint32(bM)>>(uint(gQ)%32))
bN=gR-int32(uint32(gR)>>(uint(gQ)%32))
}else{bN=1-(gO+gP)
}
gS=(bL^gN+bN)&65535
gT= *_i32(a,uint32(b)+140)
bO=gS*gT
if bO!=0{gU=16
gV=bO&65535-int32(uint32(bO)>>(uint(gU)%32))
I=gV-int32(uint32(gV)>>(uint(gU)%32))
}else{I=1-(gS+gT)
}
gW=I+bN
gX=(I^bJ)&65535
gY= *_i32(a,uint32(b)+144)
bP=gX*gY
if bP!=0{gZ=16
g0=bP&65535-int32(uint32(bP)>>(uint(gZ)%32))
bQ=g0-int32(uint32(g0)>>(uint(gZ)%32))
}else{bQ=1-(gX+gY)
}
it= *_i32(a,uint32(b)+152)
g1=it+(gW^gN)
iu= *_i32(a,uint32(b)+148)
g2= *_i32(a,uint32(b)+156)
g3=(gW^bL)&65535
bR=g2*g3
if bR!=0{g4=16
g5=bR&65535-int32(uint32(bR)>>(uint(g4)%32))
bS=g5-int32(uint32(g5)>>(uint(g4)%32))
}else{bS=1-(g2+g3)
}
g6=I^gI+iu
g7= *_i32(a,uint32(b)+160)
g8=(bQ^g1)&65535
bT=g7*g8
if bT!=0{g9=16
ha=bT&65535-int32(uint32(bT)>>(uint(g9)%32))
bU=ha-int32(uint32(ha)>>(uint(g9)%32))
}else{bU=1-(g7+g8)
}
hb=(bS^g6+bU)&65535
hc= *_i32(a,uint32(b)+164)
bV=hb*hc
if bV!=0{hd=16
he=bV&65535-int32(uint32(bV)>>(uint(hd)%32))
J=he-int32(uint32(he)>>(uint(hd)%32))
}else{J=1-(hb+hc)
}
hf=J+bU
hg=(J^bQ)&65535
hh= *_i32(a,uint32(b)+168)
bW=hg*hh
if bW!=0{hi=16
hj=bW&65535-int32(uint32(bW)>>(uint(hi)%32))
bX=hj-int32(uint32(hj)>>(uint(hi)%32))
}else{bX=1-(hg+hh)
}
iv= *_i32(a,uint32(b)+176)
hk=iv+(hf^g6)
iw= *_i32(a,uint32(b)+172)
hl= *_i32(a,uint32(b)+180)
hm=(hf^bS)&65535
bY=hl*hm
if bY!=0{hn=16
ho=bY&65535-int32(uint32(bY)>>(uint(hn)%32))
bZ=ho-int32(uint32(ho)>>(uint(hn)%32))
}else{bZ=1-(hl+hm)
}
hp=J^g1+iw
hq= *_i32(a,uint32(b)+184)
hr=(bX^hk)&65535
b0=hq*hr
if b0!=0{hs=16
ht=b0&65535-int32(uint32(b0)>>(uint(hs)%32))
b1=ht-int32(uint32(ht)>>(uint(hs)%32))
}else{b1=1-(hq+hr)
}
hu=(bZ^hp+b1)&65535
hv= *_i32(a,uint32(b)+188)
b2=hu*hv
if b2!=0{hw=16
hx=b2&65535-int32(uint32(b2)>>(uint(hw)%32))
K=hx-int32(uint32(hx)>>(uint(hw)%32))
}else{K=1-(hu+hv)
}
hy=K+b1
hz=(K^bX)&65535
hA= *_i32(a,uint32(b)+192)
b3=hz*hA
if b3!=0{hB=16
hC=b3&65535-int32(uint32(b3)>>(uint(hB)%32))
hD=hC-int32(uint32(hC)>>(uint(hB)%32))
}else{hD=1-(hz+hA)
}
ix= *_i32(a,uint32(b)+200)
iy= *_i32(a,uint32(b)+196)
hE= *_i32(a,uint32(b)+204)
hF=(hy^bZ)&65535
b4=hE*hF
if b4!=0{hG=16
hH=b4&65535-int32(uint32(b4)>>(uint(hG)%32))
hI=hH-int32(uint32(hH)>>(uint(hG)%32))
}else{hI=1-(hF+hE)
}
hJ=65535
hK=16
*_i32(a,uint32(C)+4)=hI&hJ|(ix+(K^hk))<<(uint(hK)%32)
*_i32(a,uint32(C))=(iy+(hy^hp))&hJ|hD<<(uint(hK)%32)
b5= *_i32(a,uint32(c)+8)
hL=16
hM= -16711936
L=8
*_i32(a,uint32(d))=int32(uint32((b5^base.I32_rotr(b5,hL))&hM)>>(uint(L)%32))^base.I32_rotr(b5,L)
b6= *_i32(a,uint32(c)+12)
*_i32(a,uint32(d)+4)=int32(uint32((b6^base.I32_rotr(b6,hL))&hM)>>(uint(L)%32))^base.I32_rotr(b6,L)
}else{}
hN=A+d
iz=int32(*_u8(a,uint32(hN)))
hO=int32(*_u8(a,uint32(a5)))
*_u8(a,uint32(hN))=uint8(hO)
iA=hO^iz
*_u8(a,uint32(a6))=uint8(iA)
N=1
hP=(A+N)&7
hQ=e2-N
if hQ!=0{A=hP
a5=a5+N
a6=a6+N
e2=hQ
continue
}
break
break
}
i=hP
}
}
}
*_i32(a,uint32(cc))=i
m.G0=c+16
O=ca-e
if uint32(O)<uint32(e){hR=O
}else{hR=e
}
if O!=0{P=j+e
Q=k+e
R=O
S=hR
j=P
k=Q
ca=R
e=S
continue
}
break
break
}
iB= *_i32(a,uint32(f)+12)
hS=iB
}else{hS=b7
}
*_i32(a,uint32(l0)+108)=hS
m.G0=f+16
return 1
}
func Fn22810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Q,y,E,c,d,e,o,p,f,g,h,q,r,R,S int32
var T,F,G,U,B,V,W,z,X,Y,Z,s,i,j,t,u int32
var v,k,l,H,I,w,x,C,D,J,aa,K,ab,ac,ad,ae int32
var af,L,ag,N,ah,ai,aj,ak,A,al,am,an,O,ao,P,ap int32
var aq,ar,as,n int32
b=0
Q=m.G0
y=Q-16
m.G0=y
if l0==b{goto f
}
if l1==0{w=b
x=b
C=b
D=b
goto h
}
E= *_i32(a,uint32(l1))
if E==0{w=b
x=b
C=b
D=b
goto h
}
c=l1
d=E
e=b
o=b
p=b
f=b
g=b
h=b
q=b
r=b
j:R=int32(*_u8(a,uint32(d)))
switch R-100{case 0:goto k
default:s=e
i=o
j=p
t=f
u=g
v=h
k=q
l=r
case 12:goto l
case 15:goto m
}
c:H=c+20
I= *_i32(a,uint32(H))
if I!=0{c=H
d=I
e=s
o=i
p=j
f=t
g=u
h=v
q=k
r=l
goto j
}
w=i
x=j
C=k
D=l
h:J= *_i32(a,uint32(l0))
if J==0{goto n
}
aa= *_i32(a,uint32(J)+4)
K=aa
o:ab=Fn20070(m,l0+20,C,D,K)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{n=b
goto b
}
if w==0{goto g
}
ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(l0)+8)
Fn18831(m,ad,ae,9130771,122)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(l0)+4)=0
L=l0+4
ag= *_i32(a,uint32(w)+12)
if ag==0{goto p
}
ai= *_i32(a,uint32(w)+8)
if ai==0{goto g
}
aj=Fn18914(m,w,L,0,l0+8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{n=b
goto b
}
g:A=1
if x==0{n=A
goto b
}
al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l0)+16)
Fn18831(m,al,am,9130771,122)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
O=l0+12
ao= *_i32(a,uint32(x)+12)
if ao==0{goto q
}
aq= *_i32(a,uint32(x)+8)
if aq==0{n=A
goto b
}
ar=Fn18914(m,x,O,0,l0+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{n=A
goto b
}
f:n=0
b:m.G0=y+16
return n
d:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9111838,z,8672976)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(y))=d
Fn17930(m,57,252,9040380,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto f
r:if h==0{s=e
i=o
j=c
t=f
u=g
v=c
k=q
l=r
goto c
}
z=86
goto d
e:s=e
i=o
j=p
t=f
u=g
v=h
k=q
l=r
goto c
m:W=Fn37990(m,8498094,d+1)
a=m.M
if W==0{goto r
}
goto e
l:T=int32(*_u8(a,uint32(d)+1))
switch T-97{case 0:goto s
default:s=e
i=o
j=p
t=f
u=g
v=h
k=q
l=r
goto c
case 17:goto t
}
k:S=Fn37990(m,8464904,d+1)
a=m.M
if S!=0{goto e
}
if e==0{s=c
i=o
j=p
t=f
u=g
v=h
k=c
l=r
goto c
}
z=48
goto d
t:V=Fn37990(m,8594315,d+2)
a=m.M
if V!=0{goto e
}
if g==0{s=e
i=o
j=p
t=f
u=c
v=h
k=q
l=c
goto c
}
z=74
goto d
s:F=int32(*_u8(a,uint32(d)+2))
if F!=115{goto u
}
G=int32(*_u8(a,uint32(d)+3))
if G!=115{goto v
}
U=int32(*_u8(a,uint32(d)+4))
B=U
i:if B!=0{goto e
}
if f==0{s=e
i=c
j=p
t=c
u=g
v=h
k=q
l=r
goto c
}
z=63
goto d
u:B=115-F
goto i
v:B=115-G
goto i
a:return 0
n:K=0
goto o
p:N=Fn18826(m,1,9130771,127)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(L))=N
if N!=0{goto g
}
n=b
goto b
q:P=Fn18826(m,1,9130771,127)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(O))=P
if P==0{goto f
}
n=A
goto b
}
func Fn23197(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,b,s,e,X,Y,t,j,Z,u,k,l,g,n,o,h int32
var v,w,x,aa,p,y,d,ab,ac,z,A,ad,ae,B,af,C int32
var D,q,E,F,f,r,c,ag,ah,ai,aj,ak,al,am,an,G int32
var H,I,J,K,ao,L,N,O,P,Q,ap,R,S,T,aq,U int32
var V,i int32
W=m.G0
b=W-48
m.G0=b
s=l1+33
e=int32(uint32(s)>>12)
X= *_i32(a,uint32(l0)+24)
if e<X{goto g
}
h:j=Fn23190(m,l0,e,b+28)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
u= *_i32(a,uint32(b)+28)
if u==0{goto i
}
k=j
l=u
j:if e!=0{goto k
}
g=0
l: *_i32(a,uint32(b)+32)=g
if k!=0{i=k
goto c
}
if e!=0{goto m
}
n=136
n:o=l+n
h=l1-g
if h!=1{goto d
}
v=32768-n
if v==0{goto d
}
base.MemoryFill(m,o,int32(0),v)
d:w=l+16384
x=h-1
aa= *_i32(a,uint32(o+x<<2))
if aa==0{goto a
}
p= *_i32(a,uint32(l0)+68)
if p==0{goto a
}
y=p+33
d=int32(uint32(y)>>12)
ab= *_i32(a,uint32(l0)+24)
if ab<=d{goto e
}
ac= *_i32(a,uint32(l0)+32)
z= *_i32(a,uint32(ac+d<<2))
if z==0{goto e
}
if d!=0{goto o
}
A=136
p:D=p
q=z
E=A
q:if d!=0{goto r
}
F=0
s:f=D-F
r=0
t:c=r+q
ag=int32(*_u16(a,uint32(c)+uint32(_consts[75])))
if f<ag{goto u
}
v:ai=int32(*_u16(a,uint32(c)+uint32(_consts[76])))
if f<ai{goto w
}
x:ak=int32(*_u16(a,uint32(c)+uint32(_consts[77])))
if f<ak{goto y
}
z:am=int32(*_u16(a,uint32(c)+uint32(_consts[78])))
if f<am{goto A
}
B:G=r+8
if G!=16384{r=G
goto t
}
H=f<<2+E
I=16384-H
if I==0{goto a
}
base.MemoryFill(m,H+q,int32(0),I)
a:J=l2*383&8191
K=w+J<<1
ao=int32(*_u16(a,uint32(K)))
if ao==0{S=K
goto f
}
if h==0{goto C
}
L=g-l1
N=J
D:O=1
P=(N+O)&8191
Q=w+P<<(uint(O)%32)
ap=int32(*_u16(a,uint32(Q)))
if ap==0{S=Q
goto f
}
R=L+1
if R!=0{L=R
N=P
goto D
}
C: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=68858
*_i32(a,uint32(b))=8713303
T=11
Fn22847(m,T,9158234,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
i=T
c:m.G0=b+48
return i
i:U=1
if uint32(j)<=uint32(U){goto E
}
V=j
F:i=V
goto c
g:Y= *_i32(a,uint32(l0)+32)
t= *_i32(a,uint32(Y+e<<2))
if t!=0{k=0
l=t
goto j
}
goto h
b:return 0
k:g=s&-4096-34
goto l
m:n=0
goto n
e:ad=Fn23190(m,l0,d,b+40)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
B= *_i32(a,uint32(b)+40)
if B==0{goto a
}
if ad!=0{goto a
}
af= *_i32(a,uint32(l0)+68)
if d!=0{goto G
}
C=136
H:D=af
q=B
E=C
goto q
o:A=0
goto p
G:C=0
goto H
r:F=y&-4096-34
goto s
u:ah=0
*_u16(a,uint32(c)+uint32(_consts[75]))=uint16(ah)
goto v
w:aj=0
*_u16(a,uint32(c)+uint32(_consts[76]))=uint16(aj)
goto x
y:al=0
*_u16(a,uint32(c)+uint32(_consts[77]))=uint16(al)
goto z
A:an=0
*_u16(a,uint32(c)+uint32(_consts[78]))=uint16(an)
goto B
f: *_i32(a,uint32(o+x&4095<<2))=l2
*_u16(a,uint32(S))=uint16(h)
i=0
goto c
E:V=U
goto F
}
func Fn23248(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,y,z,A,b,B,l,C,D,E,F,G,n,f,H,I int32
var J,K,L,c,N,O,P,g,Q,R,S,o,j,T,U,p int32
var V,W,h,X,q,r,Y,Z,aa,s,ab,ac,ad,t,u,ae int32
var af,ag,ah,ai,v,aj int32
var w,ak,al,d,am,x int64
var k,an,ao,i float64
_=K
e=l2
w=0
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
m.G0=A-32
b=int32(*_u16(a,uint32(l0)+16))
if b&1!=0{goto a
}
switch l1-65{case 0:goto h
default:case 2:goto i
case 3:goto j
case 4:goto k
}
R=int32(uint32(b)>>3)&2|b
*_u16(a,uint32(l0)+16)=uint16(R)
Fn23247(m,l0,66,e)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
o=int32(*_u16(a,uint32(l0)+16))
j=o& -1085
*_u16(a,uint32(l0)+16)=uint16(j)
if e!=1{goto l
}
m:if o&2==0{goto n
}
U=int32(*_u8(a,uint32(l0)+18))
if e==U{h=j
goto e
}
p=Fn22994(m,l0,e)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if p!=0{v=p
goto o
}
W=int32(*_u16(a,uint32(l0)+16))
h=W
e:if h&25090!=2{goto a
}
X=int32(*_u8(a,uint32(l0)+18))
if X!=1{goto a
}
if h&4096!=0{goto p
}
u= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(l0)+24)
if ae<=u{goto a
}
af= *_i32(a,uint32(l0)+8)
ag=0
*_u8(a,uint32(af+u))=uint8(ag)
f:ah=int32(*_u16(a,uint32(l0)+16))
ai=ah|512
*_u16(a,uint32(l0)+16)=uint16(ai)
a:v=0
o:aj=m.G0
m.G0=aj+32
return v
g:base.Wasm_trap_unreachable()
for{}
k:if b&8!=0{goto q
}
if b&36!=0{goto r
}
if b&18==0{goto s
}
ao=Fn22865(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=int32(*_u16(a,uint32(l0)+16))
g=P
i=ao
d: *_f64(a,uint32(l0))=i
Q=g&62016|8
*_u16(a,uint32(l0)+16)=uint16(Q)
goto a
j:if b&36!=0{goto t
}
if b&8!=0{goto u
}
if b&18==0{c=b
d=w
goto c
}
F= *_i32(a,uint32(l0)+8)
if F==0{c=b
d=w
goto c
}
G=m.G0
n=16
f=G-n
m.G0=f
*_i64(a,uint32(f)+8)=0
H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(l0)+12)
J=int32(*_u8(a,uint32(l0)+18))
K=Fn23037(m,H,f+8,I,J)
a=m.M
al= *_i64(a,uint32(f)+8)
m.G0=f+n
L=int32(*_u16(a,uint32(l0)+16))
c=L
d=al
c: *_i64(a,uint32(l0))=d
N=c&62016|4
*_u16(a,uint32(l0)+16)=uint16(N)
goto a
i:Fn23288(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto a
h:if b&16!=0{D=b&62032
*_u16(a,uint32(l0)+16)=uint16(D)
goto a
}
Fn23247(m,l0,66,e)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
l=int32(*_u16(a,uint32(l0)+16))
if l&2==0{goto a
}
C=l&62016|16
*_u16(a,uint32(l0)+16)=uint16(C)
goto a
b:return 0
t:ak= *_i64(a,uint32(l0))
c=b
d=ak
goto c
u:k= *_f64(a,uint32(l0))
if base.F64_lt(k,float64(-9.223372036854775e+18))!=0{goto v
}
if base.F64_gt(k,float64(9.223372036854775e+18))!=0{goto w
}
c=b
d=base.I64_trunc_sat_f64_s(k)
goto c
v:c=b
d=int64(-9223372036854775807-1)
goto c
w:c=b
d=9223372036854775807
goto c
q:an= *_f64(a,uint32(l0))
g=b
i=an
goto d
r:am= *_i64(a,uint32(l0))
g=b
i=base.F64_convert_i64_s(am)
goto d
s:g=b
i=float64(0)
goto d
l:T= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=T& -2
goto m
n: *_u8(a,uint32(l0)+18)=uint8(e)
h=j
goto e
p:q= *_i32(a,uint32(l0)+36)
if q==15565{goto x
}
t=q
y:if t==15566{goto f
}
goto a
x:r= *_i32(a,uint32(l0)+8)
if r!=0{goto z
}
x=0
A:s= *_i32(a,uint32(l0)+12)
if uint64(base.I64_extend_i32_s(s+1))<=uint64(x){goto B
}
ad= *_i32(a,uint32(l0)+36)
t=ad
goto y
z:Y= *(*int32)(unsafe.Add(a,_consts[79]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
x=base.I64_extend_i32_s(Z)
goto A
B:ab= *_i32(a,uint32(l0)+8)
ac=0
*_u8(a,uint32(ab+s))=uint8(ac)
goto f
}
func Fn23272(m*base.Module,l0 int32)int32{a:=m.M
var F,c,g,i,s,G,H,t,j,I,d,u,J,K,L,N int32
var v,O,k,P,l,Q,R,w,x,S,T,y,U,V,e,W int32
var h,X,Y,Z,aa,n,z,ab,o,A,ac,ad,ae,af,ag,ah int32
var ai,aj,B,ak,p,al,q,C,am,f,an,ao,ap,r,aq,D int32
var E,ar,as,at,b int32
F=m.G0
c=F-16
m.G0=c
g=l0+70
f:i=int32(*_u8(a,uint32(l0)))
if i==0{goto c
}
if 3<=uint32(i){goto g
}
t=i
h:switch t&255-1{case 0:b=101
goto a
case 1:goto i
default:}
c:d= *_i32(a,uint32(l0)+116)
u= *(*int32)(unsafe.Add(a,_consts[80]))
if u==0{goto d
}
J=m.T0[u].(func(*base.Module,int32)int32)(m,412)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{goto d
}
L=0
*_u8(a,uint32(d))=uint8(L)
j: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=79673
*_i32(a,uint32(c))=8713303
v=11
Fn22847(m,v,9158234,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
b=v
a:m.G0=c+16
return b
k:ah= *_i32(a,uint32(d)+56)
ai=int32(*_u16(a,uint32(d)+26))
aj= *_i32(a,uint32(d)+64)
B=aj+k<<1
ak=int32(*_u8(a,uint32(B)))
p=8
al=int32(*_u8(a,uint32(B)+1))
q= *_i32(a,uint32(ah+ai&(ak<<(uint(p)%32)|al)))
C=Fn23290(m,l0,int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(q,p))
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if C!=0{b=C
goto a
}
l:f= *_i32(a,uint32(l0)+116)
an=int32(*_u8(a,uint32(f)+8))
if an==0{goto m
}
as=int32(*_u16(a,uint32(f)+24))
at=as-1
*_u16(a,uint32(g))=uint16(at)
b=0
goto a
g:s=Fn23068(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if s!=0{b=s
goto a
}
H=int32(*_u8(a,uint32(l0)))
t=H
goto h
b:return 0
i:j=0
*_u8(a,uint32(l0))=uint8(j)
I= *_i32(a,uint32(l0)+4)
if I<j{b=j
goto a
}
goto c
n:k=int32(*_u16(a,uint32(g)))
P=int32(*_u8(a,uint32(d)+8))
if P!=0{goto o
}
goto k
d:N=int32(*_u8(a,uint32(d)))
if N!=0{goto n
}
goto j
o:if k==0{goto e
}
z=k
p:ab=z-1
*_u16(a,uint32(l0)+70)=uint16(ab)
o=0
A= *_i32(a,uint32(l0)+116)
ac=int32(*_u8(a,uint32(A)+1))
if ac==o{b=o
goto a
}
ad=int32(*_u8(a,uint32(A)+8))
if ad!=0{b=o
goto a
}
ae=0
*_u16(a,uint32(l0)+50)=uint16(ae)
af=int32(*_u8(a,uint32(l0)+1))
ag=af&241
*_u8(a,uint32(l0)+1)=uint8(ag)
goto f
e:l=int32(*_u8(a,uint32(l0)+68))
if l==0{goto q
}
R=0
*_u16(a,uint32(l0)+50)=uint16(R)
w=1
x=l-w
*_u8(a,uint32(l0)+68)=uint8(x)
S=int32(*_u8(a,uint32(l0)+1))
T=S&249
*_u8(a,uint32(l0)+1)=uint8(T)
y=int32(*_u16(a,uint32(g+base.I32_extend8_s(l)<<(uint(w)%32))))
*_u16(a,uint32(l0)+70)=uint16(y)
U= *_i32(a,uint32(l0)+116)
V= *_i32(a,uint32(l0+120+base.I32_extend8_s(x)<<2))
*_i32(a,uint32(l0)+116)=V
e= *_i32(a,uint32(U)+72)
W=int32(*_u8(a,uint32(e)+28))
if W&32!=0{goto r
}
Fn22906(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa=int32(*_u16(a,uint32(g)))
n=aa
s:if n&65535==0{goto e
}
z=n
goto p
q:Q=1
*_u8(a,uint32(l0))=uint8(Q)
b=101
goto a
r:h= *_i32(a,uint32(e)+20)
X= *_i32(a,uint32(h)+144)
*_i32(a,uint32(h)+144)=e
*_i32(a,uint32(e)+16)=X
Y= *_i32(a,uint32(h)+128)
*_i32(a,uint32(h)+128)=Y-1
n=y
goto s
m:ao= *_i32(a,uint32(f)+56)
ap=int32(*_u8(a,uint32(f)+9))
r= *_i32(a,uint32(ao+ap)+8)
aq=int32(*_u16(a,uint32(f)+24))
*_u16(a,uint32(l0)+70)=uint16(aq)
D=8
E=Fn23290(m,l0,int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r,D))
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if E==0{goto l
}
b=E
goto a
}
func Fn23389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,w,x int64
var l,h,n,T,y,z,A,f,b,i,U,V,j,B,o,p int32
var C,D,E,F,G,H,I,k,q,J,K,c,L,r,N,O int32
var s,g,d,W,X,Y,Z,aa,ab,ac,ad,t,ae,u,af,ag int32
var ah,v,P,Q,R,S,ai,aj,ak int32
e=base.I64_extend_i32_u(l4)-base.I64_extend_i32_u(l2)
if l3==0{goto a
}
if uint64(e)<18446744073709551608{goto a
}
l=int32(*_u8(a,uint32(l3)))
if uint32(l&15)<3{goto a
}
h=base.I32_wrap_i64(e)
n=0-h
T= *_i32(a,uint32(l0))
switch int32(uint32(l)>>4)-12{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto a
default:}
y=1
if y<<(uint(n)%32)&278==0{goto a
}
f=y
b=1-h
c:i=l1+T
U=int32(*_u8(a,uint32(b)+uint32(_consts[81])))
V=U|l&15
*_u8(a,uint32(i))=uint8(V)
j=l4-f
if j!=0{goto i
}
j:B=(b-1)&3
if B!=0{goto k
}
H=j
I=b
l:if uint32(b-2)<3{goto b
}
k=H
q=I
m:J=8
*_i32(a,uint32(q+(i-4)))=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(k,J)
K=q-4
if K!=1{k=0
q=K
goto m
}
b:return
a:if l2!=l4{goto n
}
o:if l3==0{goto b
}
if l4==0{goto b
}
if l4==0{goto b
}
ak= *_i32(a,uint32(l0))
base.MemoryCopy(m,ak+l1,l3,l4)
goto b
h:if e!= -4{goto a
}
f=5
b=9
goto c
g:if n&11!=2{goto a
}
A=3
f=A
b=A-h
goto c
f:if int32(1)<<(uint(n)%32)&138==0{goto a
}
z=2
f=z
b=z-h
goto c
i:base.MemoryCopy(m,i+b,l3+f,j)
goto j
k:o=j
p=b
C=B
p: *_u8(a,uint32(p+(i-1)))=uint8(o)
D=int32(uint32(o)>>8)
E=1
F=p-E
G=C-E
if G!=0{o=D
p=F
C=G
goto p
}
H=D
I=F
goto l
n:c= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l0)+4)
w=e+base.I64_extend_i32_u(L)
r= *_i32(a,uint32(l0)+8)
if base.I64_extend_i32_u(r)<w{goto q
}
v=c
P=L
r:Q=l1+l2
R=P-Q
if R!=0{goto s
}
t:S=base.I32_wrap_i64(e)
ai= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=S+ai
aj= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=aj+S
goto o
q:N=base.I32_wrap_i64(w)
O=100
if r!=0{goto u
}
s=O
v:if uint32(s)<uint32(N){goto w
}
g=s
x:x=base.I64_extend_i32_u(g)
d= *_i32(a,uint32(l0)+16)
if c==0{goto y
}
Y= *_i32(a,uint32(d)+356)
if uint32(Y)<=uint32(c){goto d
}
Z= *_i32(a,uint32(d)+348)
if uint32(Z)<=uint32(c){goto z
}
aa= *_i32(a,uint32(d)+352)
if uint32(c)<uint32(aa){goto d
}
ab=int32(*_u16(a,uint32(d)+310))
if uint32(g)<=uint32(ab){u=c
goto e
}
d:ac=Fn22873(m,d,c,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto A
}
t=ac
B:if t!=0{u=t
goto e
}
ae=1
*_u8(a,uint32(l0)+35)=uint8(ae)
goto b
u:s=r<<1
goto v
w:g=N+O
goto x
e: *_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l0))=u
af=int32(*_u8(a,uint32(l0)+35))
if af!=0{goto b
}
ag= *_i32(a,uint32(l0)+4)
ah= *_i32(a,uint32(l0))
v=ah
P=ag
goto r
y:W=Fn22872(m,d,x)
a=m.M
X=m.ExcPending
if X==0{t=W
goto B
}
A:return
z:if 129<=uint32(g){goto d
}
u=c
goto e
s:base.MemoryCopy(m,l1+v+l4,Q+v,R)
goto t
}
func Fn23403(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,v,w,x,h,c,y,z,A,B,C,D,E,F int32
var G,j,k,H,I,J,d,l,n,K,L,N,O,e,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,o,p,ac,ad,ae int32
var af,ag,f,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var i,at,au,b,av,aw,g,ax,q,r int64
_,_,_,_,_=T,V,ad,al,an
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
m.G0=u-32
i= *_i64(a,uint32(l0)+16)
at= *_i64(a,uint32(l0)+8)
if uint64(at)<=uint64(i){goto g
}
*_i64(a,uint32(l0)+16)=i+1
w= *_i32(a,uint32(l0)+4)
x=0
*_u8(a,uint32(w+base.I32_wrap_i64(i)))=uint8(x)
h:h=int32(*_u8(a,uint32(l0)+25))
if h==0{goto i
}
if h&1!=0{goto j
}
if h&6!=2{goto b
}
o= *_i32(a,uint32(l0))
p=1
*_i32(a,uint32(o)+20)=p
ac= *_i32(a,uint32(o))
ad=Fn22917(m,ac,9243949,-1,p,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:af=int32(*_u8(a,uint32(l0)+24))
if af!=0{goto d
}
ag= *_i32(a,uint32(l0)+4)
f=ag-8
r= *_i64(a,uint32(f))
if 2<=uint64(r){goto k
}
ah= *(*int32)(unsafe.Add(a,_consts[82]))
if ah!=0{goto l
}
m:ap= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[ap].(func(*base.Module,int32))(m,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d:ar=1
*_u8(a,uint32(l0)+24)=uint8(ar)
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=100
*_i32(a,uint32(l0)+4)=l0+26
n:as=m.G0
m.G0=as+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn23405(m,l0,0)
a=m.M
v=m.ExcPending
if v==0{goto h
}
a:return
i:au= *_i64(a,uint32(l0)+16)
b=au-1
*_i64(a,uint32(l0)+16)=b
c= *_i32(a,uint32(l0))
y= *_i32(a,uint32(c)+4)
z=int32(*_u8(a,uint32(y)+8))
if z&16!=0{goto o
}
B=int32(*_u8(a,uint32(l0)+24))
if B!=0{goto p
}
if l1==0{d=c
g=b
goto c
}
E=int32(*_u8(a,uint32(l1)+36))
if E!=0{d=c
g=b
goto c
}
F= *_i32(a,uint32(l1)+8)
if F==0{d=c
g=b
goto c
}
G=1
*_u8(a,uint32(l1)+36)=uint8(G)
*_u32(a,uint32(l1)+20)=uint32(b)
j= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+12)=j
k=j-8
av= *_i64(a,uint32(k))
*_i64(a,uint32(k))=av+1
H=Fn23409(m,l2,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==7{goto q
}
aw= *_i64(a,uint32(l0)+16)
J= *_i32(a,uint32(l0))
d=J
g=aw
c:l= *_i32(a,uint32(l0)+4)
n=l-8
ax= *_i64(a,uint32(n))
*_i64(a,uint32(n))=ax+1
Fn23000(m,d,l,g,15566,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
o:Fn23408(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
p:C= *_i32(a,uint32(l0)+4)
Fn23000(m,c,C,b,-1,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
q:Fn22993(m,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(l0)+24))
if N!=0{goto e
}
O= *_i32(a,uint32(l0)+4)
e=O-8
q= *_i64(a,uint32(e))
if 2<=uint64(q){goto r
}
P= *(*int32)(unsafe.Add(a,_consts[82]))
if P!=0{goto s
}
t:X= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[X].(func(*base.Module,int32))(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e:Z=1
*_u8(a,uint32(l0)+24)=uint8(Z)
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=100
*_i32(a,uint32(l0)+4)=l0+26
goto n
r: *_i64(a,uint32(e))=q-1
goto e
s:Q= *(*int32)(unsafe.Add(a,_consts[79]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=W-1
goto t
j:aa= *_i32(a,uint32(l0))
Fn22993(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
k: *_i64(a,uint32(f))=r-1
goto d
l:ai= *(*int32)(unsafe.Add(a,_consts[79]))
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=28166848
am= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=am-aj
an=28166884
ao= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=ao-1
goto m
}
func Fn23634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,i,r,s,D,c,j,b,ap,E,t,aq,k,l,n,F int32
var G,ar,H,I,J,as,o,K,L,N,u,at,O,P,p,au int32
var Q,R,S,T,av,aw,v,w,x,U,ax,ay,V,W,X,Y int32
var q,Z,az,aA,y,z,A,aa,aB,aC,ab,ac,e,ad,ae,B int32
var af,ag,aD,ah,h,C,ai,aE,aF,aG,aH,aI,aJ,aK,aL,aj int32
var aM,ak,al,aN,aO,am,d,aP,aQ,aR,aS,aT,aU,aV,an,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,f,g int32
_,_=a0,a2
ao=m.G0
i=ao-16
m.G0=i
r=7
s= -1
if l2==0{f=r
g=s
goto a
}
D= *_i32(a,uint32(l2))
if D==0{f=r
g=s
goto a
}
c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l2)+4)
b=Fn22872(m,c,base.I64_extend_i32_u(j)+1)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if b==0{f=r
g=s
goto a
}
if j!=0{goto j
}
k:E=0
*_u8(a,uint32(j+b))=uint8(E)
t=int32(*_u8(a,uint32(b)))
aq=int32(*_i8(a,uint32(t)+uint32(_consts[86])))
if aq<E{goto l
}
m:o=0
if b==o{p=o
goto e
}
K=int32(*_u8(a,uint32(b)))
if K==0{p=o
goto e
}
L=K
N=o
u=b+1
n:at=int32(*_u8(a,uint32(L&255)+uint32(_consts[87])))
O=at+N
P=int32(*_u8(a,uint32(u)))
if P!=0{L=P
N=O
u=u+1
goto n
}
p=O
e:au=int32(*_u16(a,uint32(l1)+34))
Q=p&255
R= *_i32(a,uint32(l1)+4)
S=int32(*_u8(a,uint32(l1+p&15)+64))
T=R+S*12
av=int32(*_u8(a,uint32(T)+7))
if Q!=av{goto f
}
aw= *_i32(a,uint32(T))
v=aw
w=b
o:x=int32(*_u8(a,uint32(v)))
U=int32(*_u8(a,uint32(w)))
if x==U{goto p
}
ax=int32(*_u8(a,uint32(x)+uint32(_consts[87])))
ay=int32(*_u8(a,uint32(U)+uint32(_consts[87])))
if ax!=ay{goto f
}
q:V=1
v=v+V
w=w+V
goto o
a: *_i32(a,uint32(l3))=g
m.G0=i+16
return f
b:return 0
j:base.MemoryCopy(m,b,D,j)
goto k
l:if t==91{goto r
}
k=t
s:l=1
n=b
t:F=int32(*_u8(a,uint32(l+b)))
if k==F{goto u
}
H=l
I=F
v: *_u8(a,uint32(n))=uint8(I)
J=1
l=H+J
n=n+J
goto t
r:k=93
goto s
w:as=0
*_u8(a,uint32(n))=uint8(as)
goto m
u:G=l+1
ar=int32(*_u8(a,uint32(b+G)))
if ar!=k{goto w
}
H=G
I=k
goto v
g:aW= *(*int32)(unsafe.Add(a,_consts[82]))
if aW!=0{goto x
}
y:a4= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[a4].(func(*base.Module,int32))(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
f=an
g=e
goto a
c:aP= *_i32(a,uint32(c)+356)
if uint32(aP)<=uint32(b){goto h
}
aQ= *_i32(a,uint32(c)+348)
if uint32(aQ)<=uint32(b){goto z
}
aS= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(aS){goto h
}
aT= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=aT
*_i32(a,uint32(c)+336)=b
f=d
g=e
goto a
A:if 0<=e{goto B
}
*_i32(a,uint32(i))=b
Fn22913(m,l0,8625481,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
am=1
if c==0{an=am
goto g
}
d=am
goto c
d:goto A
f:W=1
X=base.I32_extend16_s(au)
if X<=W{goto C
}
Y=X
D:q=0
E:Z=R+q*12
az=int32(*_u8(a,uint32(Z)+7))
if az!=Q{goto i
}
aA= *_i32(a,uint32(Z))
y=aA
z=b
F:A=int32(*_u8(a,uint32(y)))
aa=int32(*_u8(a,uint32(z)))
if A==aa{goto G
}
aB=int32(*_u8(a,uint32(A)+uint32(_consts[87])))
aC=int32(*_u8(a,uint32(aa)+uint32(_consts[87])))
if aB!=aC{goto i
}
H:ab=1
y=y+ab
z=z+ab
goto F
p:if x!=0{goto q
}
e=S
goto d
C:Y=W
goto D
I:e= -1
goto d
i:ac=q+1
if ac!=Y{q=ac
goto E
}
goto I
G:if A!=0{goto H
}
e=q
goto d
B:ad= *_i32(a,uint32(c)+16)
ae= *_i32(a,uint32(l1)+60)
if ae==0{goto J
}
B=ad+12
af= -1
K:ag=af+1
aD= *_i32(a,uint32(B))
if aD!=ae{B=B+16
af=ag
goto K
}
ah=ag
L:h=0
C= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(C)+364)
if ai==h{d=h
goto c
}
aE=int32(*_u8(a,uint32(C)+181))
if aE!=0{d=h
goto c
}
aF=int32(*_u8(a,uint32(l0)+220))
if aF!=0{d=h
goto c
}
aG= *_i32(a,uint32(C)+368)
aH= *_i32(a,uint32(ad+ah<<4))
aI= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(l1)+4)
aK= *_i32(a,uint32(aJ+e*12))
aL= *_i32(a,uint32(l0)+260)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aG,26,aH,aI,aK,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if aj==1{goto M
}
if aj&-3==0{d=h
goto c
}
ak=1
al=8720278
N:Fn22913(m,l0,al,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l0)+12)=ak
d=h
goto c
J:ah= -32768
goto L
M:ak=23
al=9021922
goto N
h:aU= *_i32(a,uint32(c)+528)
if aU==0{an=d
goto g
}
Fn22852(m,c,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
f=d
g=e
goto a
z:aR= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=aR
*_i32(a,uint32(c)+344)=b
f=d
g=e
goto a
x:aX= *(*int32)(unsafe.Add(a,_consts[79]))
aY=m.T0[aX].(func(*base.Module,int32)int32)(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
a0=28166848
a1= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=a1-aY
a2=28166884
a3= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=a3-1
goto y
}
func Fn24016(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,i,g,u,j,F,v,G,H,I,b,J,K,L,N int32
var w,x,y,p,k,O,l,P,Q,q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,z,r,n,A,s,ac,B,o,C,ad,d int32
var ae,e,t,af,D,h int32
var E,ag,ah,ai,aj,ak,al,am,an,ao int64
_,_=W,Y
f=0
c= *_i32(a,uint32(l1)+24)
if c==f{h=f
goto b
}
i= *_i32(a,uint32(l1)+28)
if 0<i{goto f
}
g:G= *_i32(a,uint32(l0)+44)
if G!=0{h=f
goto b
}
H=Fn22857(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto h
}
i:if i< -4{h=f
goto b
}
*_i32(a,uint32(l0)+44)=7
return 0
b:return h
j:w=base.I32_wrap_i64(E)
if w!=0{goto k
}
l:ag= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=ag
x= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b))=1
y=63
if y<=x{goto m
}
p=x
n: *_i32(a,uint32(b)+28)=p+1
ah= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=ah
k=p*12+b+32
O= *_i32(a,uint32(l0)+44)
if O!=0{goto d
}
l=c*56
P=Fn22857(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto o
}
p:if l==0{goto d
}
*_i32(a,uint32(l0)+44)=7
d: *_i32(a,uint32(k)+8)=0
S= *(*int32)(unsafe.Add(a,_consts[82]))
if S!=0{goto q
}
r:aa= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[aa].(func(*base.Module,int32))(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return 0
c:N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+1
return l1
s:if c!=1{goto c
}
K= *_i32(a,uint32(g))
L= *_i32(a,uint32(K)+32)
if L==0{h=f
goto b
}
goto c
f:g=l1+40
u=i
t:j= *_i32(a,uint32(g-4))
if j<=0{goto e
}
if j==c{goto s
}
if j!=c-1{goto e
}
F= *_i32(a,uint32(g-8))
if F==j{goto c
}
e:v=u-1
if v!=0{g=g+12
u=v
goto t
}
goto g
a:return 0
h:E=base.I64_extend_i32_s(i)*12+56
b=Fn22859(m,E)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b!=0{goto j
}
goto i
k:base.MemoryFill(m,b,int32(0),w)
goto l
m:p=y
goto n
u:if l!=0{goto v
}
w: *_i32(a,uint32(k)+8)=q
z= *_i32(a,uint32(l1)+28)
if 0<z{goto x
}
y: *_i32(a,uint32(k)+4)=c
*_i32(a,uint32(b)+24)=c
h=b
goto b
o:q=Fn22859(m,base.I64_extend_i32_u(l))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if q!=0{goto u
}
goto p
q:T= *(*int32)(unsafe.Add(a,_consts[79]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=28166848
X= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=X-U
Y=28166884
Z= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=Z-1
goto r
v:base.MemoryFill(m,q,int32(0),l)
goto w
x:r=z
n=f
z:A=r-1
s=l1+32+A*12
ac= *_i32(a,uint32(s)+4)
if 0<ac{goto A
}
D=n
B:if 2<=uint32(r){r=A
n=D
goto z
}
goto y
A:B=0
o=B
C=B
C:ad= *_i32(a,uint32(k)+8)
d=ad+n*56+o
ae= *_i32(a,uint32(s)+8)
e=ae+o
ai= *_i64(a,uint32(e)+48)
*_i64(a,uint32(d)+48)=ai
aj= *_i64(a,uint32(e)+40)
*_i64(a,uint32(d)+40)=aj
ak= *_i64(a,uint32(e)+32)
*_i64(a,uint32(d)+32)=ak
al= *_i64(a,uint32(e)+24)
*_i64(a,uint32(d)+24)=al
am= *_i64(a,uint32(e)+16)
*_i64(a,uint32(d)+16)=am
an= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=an
ao= *_i64(a,uint32(e))
*_i64(a,uint32(d))=ao
t=C+1
af= *_i32(a,uint32(s)+4)
if t<af{o=o+56
C=t
goto C
}
D=t+n
goto B
}
func Fn24059(m*base.Module,l0 int32){a:=m.M
var t,e,f,g,u,v,w,x,y,z,A,B,C,D,c,h int32
var E,F,G,l,H,I,n,b,o,d,i,J,K,L,p,N int32
var O,j,P,Q,R,S,T,U,V,W,X,Y,q,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,r,aj,ak,s,k,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
_,_,_,_,_,_,_,_,_,_,_,_=y,A,H,N,T,V,ad,af,ap,ar,az,aB
if l0!=0{goto b
}
c:return
b:t= *_i32(a,uint32(l0)+16)
if 0<t{goto d
}
e:ak= *_i32(a,uint32(l0)+12)
if 0<ak{goto f
}
g:av= *(*int32)(unsafe.Add(a,_consts[82]))
if av!=0{goto h
}
i:aD= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[aD].(func(*base.Module,int32))(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
d:e=0
j:f=l0+20+e*24
g= *_i32(a,uint32(f)+4)
if g!=0{goto k
}
l:c= *_i32(a,uint32(f)+16)
if c!=0{goto m
}
n:n= *_i32(a,uint32(f)+20)
if n!=0{goto o
}
p:r=e+1
aj= *_i32(a,uint32(l0)+16)
if r<aj{e=r
goto j
}
goto e
k:u= *(*int32)(unsafe.Add(a,_consts[82]))
if u!=0{goto q
}
r:C= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[C].(func(*base.Module,int32))(m,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto l
q:v= *(*int32)(unsafe.Add(a,_consts[79]))
w=m.T0[v].(func(*base.Module,int32)int32)(m,g)
a=m.M
x=m.ExcPending
if x==0{y=28166848
z= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=z-w
A=28166884
B= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=B-1
goto r
}
a:return
m:h= *_i32(a,uint32(c)+28)
E= *_i32(a,uint32(c)+24)
Fn24060(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn24061(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l= *_i32(a,uint32(h)+52)
if l!=0{goto s
}
t: *_i32(a,uint32(h)+44)=0
goto n
s: *_i32(a,uint32(h)+52)=0
H=Fn23062(m,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto t
o:b=n
u:o= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(b)+16)
if d!=0{goto v
}
w:j= *_i32(a,uint32(b)+24)
if j!=0{goto x
}
y:q=b+24
*_i32(a,uint32(q)+8)=0
*_i64(a,uint32(q))=0
Z= *(*int32)(unsafe.Add(a,_consts[82]))
if Z!=0{goto z
}
A:ah= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[ah].(func(*base.Module,int32))(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if o!=0{b=o
goto u
}
goto p
v:i= *_i32(a,uint32(d)+28)
J= *_i32(a,uint32(d)+24)
Fn24060(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn24061(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(i)+52)
if p!=0{goto B
}
C: *_i32(a,uint32(i)+44)=0
goto w
B: *_i32(a,uint32(i)+52)=0
N=Fn23062(m,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto C
x:P= *(*int32)(unsafe.Add(a,_consts[82]))
if P!=0{goto D
}
E:X= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[X].(func(*base.Module,int32))(m,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto y
D:Q= *(*int32)(unsafe.Add(a,_consts[79]))
R=m.T0[Q].(func(*base.Module,int32)int32)(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28166848
U= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=U-R
V=28166884
W= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=W-1
goto E
z:aa= *(*int32)(unsafe.Add(a,_consts[79]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=ag-1
goto A
f:s=l0+4
k= *_i32(a,uint32(l0)+4)
if k!=0{goto F
}
G: *_i32(a,uint32(s)+8)=0
*_i64(a,uint32(s))=0
goto g
F:al= *(*int32)(unsafe.Add(a,_consts[82]))
if al!=0{goto H
}
I:at= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[at].(func(*base.Module,int32))(m,k)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto G
H:am= *(*int32)(unsafe.Add(a,_consts[79]))
an=m.T0[am].(func(*base.Module,int32)int32)(m,k)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=28166848
aq= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=aq-an
ar=28166884
as= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=as-1
goto I
h:aw= *(*int32)(unsafe.Add(a,_consts[79]))
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=28166848
aA= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=aA-ax
aB=28166884
aC= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=aC-1
goto i
}
func Fn24156(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,N,O,P,c,u,b,Q,R,v,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,w,ad,x,j,k,ae,af,ag,l,y,z int32
var ah,e,g,ai,A,aj,ak,n,al,am,B,an,o,ao,C,ap int32
var D,aq,E,F,ar,as,at,au,av,aw,ax,ay,az,aA,aB,f int32
var p,d,aC,h,q,aD,aE,G,r,H,aF,I,J,aG,aH,aI int32
var aJ,K,L,s int32
var aK,aL,aM,t int64
i=0
N=m.G0
O=m.G4
if N-O<65536{goto f
}
P=m.G0
c=P-16
m.G0=c
u= *_i32(a,uint32(l0))
b= *_i32(a,uint32(u)+12)
Q=int32(*_u8(a,uint32(l0)+60))
if Q&4!=0{goto g
}
h=i
h:if l1<0{goto i
}
aH= *_i32(a,uint32(b)+16)
if aH<=l1{goto j
}
aI= *_i32(a,uint32(l0)+8)
aJ= *_i32(a,uint32(aI+l1<<2))
K=h
L=aJ
k: *_i32(a,uint32(l2))=L
s=K
d:m.G0=c+16
return s
f:base.Wasm_trap_unreachable()
for{}
g:R= *_i32(a,uint32(b)+56)
if R!=0{goto l
}
ab= *_i32(a,uint32(b)+48)
if ab!=0{goto m
}
n:w= *_i32(a,uint32(b)+16)
if w<=0{goto o
}
ad= *_i32(a,uint32(b)+24)
x=w
j=0
k=i
p:ae=int32(*_u8(a,uint32(j+ad)))
if ae==0{goto q
}
l=x
r:y=j+1
if y<l{x=l
j=y
k=k+4
goto p
}
d=0
b:aC= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aC& -5
h=d
goto h
l:v= *_i32(a,uint32(l0)+56)
if v!=0{goto s
}
S= *_i32(a,uint32(l0)+24)
if 5<=S{goto t
}
V= *_i32(a,uint32(l0)+52)
W= *_i32(a,uint32(V)+8)
aM= *_i64(a,uint32(W)+24)
t=aM
e:X= *_i32(a,uint32(u)+20)
Y= *_i32(a,uint32(l0)+8)
Z=Fn24157(m,X,t,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=Z
goto b
s:aK= *_i64(a,uint32(v)+8)
t=aK
goto e
t:T= *_i32(a,uint32(l0)+48)
aL=Fn22902(m,T,0)
a=m.M
U=m.ExcPending
if U==0{t=aL
goto e
}
a:return 0
u:z=Fn24007(m,l0,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if z!=0{d=z
goto b
}
e=0
g=i
v:ai= *_i32(a,uint32(b)+16)
if ai<=e{goto w
}
A=0
aj= *_i32(a,uint32(b)+24)
ak=int32(*_u8(a,uint32(aj+e)))
if ak==A{goto x
}
p=A
y:if p==0{e=e+1
g=g+4
goto v
}
d=p
goto b
m:ac= *_i32(a,uint32(b)+36)
if ac!=3{goto u
}
goto n
o:d=0
goto b
q:af= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(af+k))= -1
ag= *_i32(a,uint32(b)+16)
l=ag
goto r
w:d=0
goto b
x:n=0
*_i32(a,uint32(c)+12)=n
al= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(al+g))=n
*_i32(a,uint32(c)+8)=n
am= *_i32(a,uint32(l0)+48)
B=Fn24008(m,b,am,e,c+12,c+8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if B!=0{f=B
goto c
}
o= *_i32(a,uint32(c)+12)
if o==0{goto z
}
ao= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(c)+8)
ap= *_i32(a,uint32(b)+76)
if ap==0{goto A
}
B:E=g+ao
F= *_i32(a,uint32(b)+84)
if F!=0{goto C
}
av= *_i32(a,uint32(b)+76)
aw= *_i32(a,uint32(b)+100)
ax= *_i32(a,uint32(b)+104)
ay= *_i32(a,uint32(b)+80)
az= *_i32(a,uint32(ay)+12)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,av,E,8,o,C,aw,ax,15722)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f=aA
c: *_i64(a,uint32(b)+100)=0
p=f
goto y
z:f=0
goto c
A:D=Fn24023(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D!=0{f=D
goto c
}
goto B
C:ar= *_i32(a,uint32(b)+76)
as= *_i32(a,uint32(F)+8)
at=m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,ar,E,8,o,C,15722)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f=at
goto c
i:q=0
*_i32(a,uint32(l2))=q
aD= *_i32(a,uint32(b)+16)
if aD<=q{s=h
goto d
}
aE= *_i32(a,uint32(l0)+8)
G=0
r=aE
H=q
D:aF= *_i32(a,uint32(r))
I=H+aF
*_i32(a,uint32(l2))=I
J=G+1
aG= *_i32(a,uint32(b)+16)
if J<aG{G=J
r=r+4
H=I
goto D
}
s=h
goto d
j:K=25
L=0
goto k
}
func Fn24933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ao,ap,d,I,aq,ar,J,K,as,L,at,h,N,O,P,au int32
var Q,R,S,av,aw,s,T,U,ax,t,u,V,ay,W,v,w int32
var X,Y,az,aA,aB,Z,aC,aD,i,aE,x,aF,y,aG,aH,j int32
var z,aI,aa,b,aJ,aK,aL,aM,aN,A,aO,ab,aP,g,B,k int32
var f,l,C,D,E,ac,aQ,aR,aS,ad,F,G,n,ae,o,p int32
var q,aT,aU,aV,af,r,ag,aW,ah,ai,aX,aY,aj,ak,aZ,al int32
var a0,a1,a2,a3,H,a4,am,a5,a6,a7,an,a8,a9,c int32
var e int64
ao=0
ap=m.G0
d=ap-32
m.G0=d
*_u8(a,uint32(l1))=uint8(ao)
I=Fn24524(m,l0,8398684)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if I==0{goto j
}
ar= *_i32(a,uint32(l0)+1952)
J=0
K=Fn24527(m,ar+1,J,I+4,J,3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if K!=0{c=K
goto b
}
L=Fn24524(m,l0,8398684)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h=l0+804
N=28
O=0
P= *_i32(a,uint32(h))
au=int32(*_u8(a,uint32(h)+62))
Q=int32(*_u8(a,uint32(au)+uint32(_consts[88])))
R=Q&N
S= *_i32(a,uint32(P+R<<2))
if S==O{goto k
}
av= *_i32(a,uint32(h)+4)
aw= *_i32(a,uint32(h)+8)
s=R
T=S
U=O
l:ax=int32(*_u8(a,uint32(s+av)))
if ax==N{v=T
goto f
}
t=0
u=(s+1)&Q
V= *_i32(a,uint32(P+u<<2))
if V==t{v=t
goto f
}
ay=int32(*_u8(a,uint32(u+aw)))
W=U+1
if uint32(W&255)<=uint32(ay){s=u
T=V
U=W
goto l
}
v=t
f:w=v
m:if L==0{goto n
}
if w!=0{goto o
}
p: *_i64(a,uint32(l0)+120)= -1
e=0
*_i64(a,uint32(l0)+1128)=e
*_i64(a,uint32(l0)+1240)=e
*_i64(a,uint32(l0)+1136)=e
*_i64(a,uint32(l0)+1232)=e
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1584)=e
*_i64(a,uint32(l0)+1336)=e
*_i64(a,uint32(l0)+1592)=e
aA=int32(*_u8(a,uint32(l0)+1564))
aB=aA&249
*_u8(a,uint32(l0)+1564)=uint8(aB)
Z=Fn24524(m,l0,8398684)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if Z==0{goto q
}
aD= *_i32(a,uint32(l0)+16)
i=Fn24524(m,l0,8398684)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
x=Fn25192(m,aD,8746280)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if i==0{goto r
}
if x==0{c=2
goto b
}
y= *_i32(a,uint32(i)+4)
aG=int32(*_u8(a,uint32(y)))
if aG==0{j=9183177
goto g
}
aH=int32(*_u8(a,uint32(l0)+1073))
if aH&128==0{j=9223966
goto g
}
*_i32(a,uint32(i))=1
j=9183177
g:z= *_i32(a,uint32(i)+8)
if z!=0{goto s
}
b=j
t:aJ=int32(*_u8(a,uint32(y)))
if aJ!=0{goto u
}
*_i32(a,uint32(d))=b
aM=Fn24833(m,l0,x,8635152,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
A=aM
v:if A!=0{c=A
goto b
}
aO= *_i32(a,uint32(l0)+16)
ab=Fn25192(m,aO,8746280)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ab!=0{goto w
}
x:g=24603456
B=0
y:k= *_i32(a,uint32(g))
f=int32(*_u16(a,uint32(g+4)))
if k==0{goto h
}
if b==0{goto h
}
l=int32(*_u8(a,uint32(k)))
if f==0{goto z
}
if l==0{goto A
}
C=k+1
D=b
E=f
ac=l
B:aQ=int32(*_u8(a,uint32(ac)+uint32(_consts[89])))
aR=int32(*_u8(a,uint32(D)))
aS=int32(*_u8(a,uint32(aR)+uint32(_consts[89])))
if aQ!=aS{goto C
}
ad=1
F=D+ad
G=E-ad
n=int32(*_u8(a,uint32(C)))
if n==0{o=F
p=n
q=G
goto c
}
ae=1
if E!=ae{C=C+ae
D=F
E=G
ac=n
goto B
}
o=F
p=n
q=G
c:if q==0{goto D
}
aT=int32(*_u8(a,uint32(p)+uint32(_consts[89])))
aU=int32(*_u8(a,uint32(o)))
aV=int32(*_u8(a,uint32(aU)+uint32(_consts[89])))
r=base.B2i32(aT==aV)
d:if r==0{goto i
}
ag=int32(*_u8(a,uint32(b+f)))
if ag!=0{goto E
}
aY=int32(*_u8(a,uint32(l0)+279))
aj=int32(*_u8(a,uint32(g+6)))
ak=1
aZ=aY&254|(aj^-1)&ak
*_u8(a,uint32(l0)+279)=uint8(aZ)
if aj&ak!=0{goto e
}
F: *_i32(a,uint32(Z))=1
e:a2=0
*_u8(a,uint32(l1))=uint8(a2)
a3= *_i32(a,uint32(l0)+16)
H=Fn25192(m,a3,8746280)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if H==0{goto G
}
am=0
a5=Fn24830(m,l0,H,am,am)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(H)+88)
*_u8(a,uint32(l1))=uint8(base.B2i32(a7==0))
an=a5
H:a8= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(a8+0)+192)
if a9==0{}
I:c=an
b:m.G0=d+32
return c
a:return 0
j:c=2
goto b
k:w=0
goto m
n:c=2
goto b
o:X=0
Y=Fn24527(m,w,X,L+8,X,3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if Y!=0{c=Y
goto b
}
goto p
q:c=2
goto b
r:c=2
goto b
s:aI=int32(*_u8(a,uint32(z)))
if aI!=0{goto J
}
aa=j
K:b=aa
goto t
J:aa=z
goto K
u: *_i32(a,uint32(d)+20)=y
*_i32(a,uint32(d)+16)=b
aK=Fn24833(m,l0,x,8612938,d+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
A=aK
goto v
w: *_i32(a,uint32(ab)+88)=9
goto x
L:a0=int32(*_u8(a,uint32(l0)+279))
a1=a0&254
*_u8(a,uint32(l0)+279)=uint8(a1)
goto e
i:al=B+1
if al!=18{g=g+8
B=al
goto y
}
goto L
h:af=0
r=base.B2i32(k|b==af)&base.B2i32(f!=af)
goto d
z:o=b
p=l
q=f
goto c
A:o=b
p=l
q=f
goto c
C:r=0
goto d
D:r=1
goto d
E:if ag!=32{goto i
}
aW=int32(*_u8(a,uint32(l0)+279))
ah=int32(base.Ui32(int32(139812))>>(uint(B)%32))
ai=1
aX=aW&254|(ah^-1)&ai
*_u8(a,uint32(l0)+279)=uint8(aX)
if ah&ai==0{goto F
}
goto e
G:an=2
goto H
goto I
}
func Fn24996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,p,G,H,I,h,e,J,b,i,K,L,q,N,O,P int32
var r,Q,R,s,S,T,n,t,U,u,V,v,W,w,X,x int32
var y,j,d,z,A,f,Y,B,Z,aa,ab,ac,ad,g,ae,k int32
var af,ag,o,ah,ai,aj,ak,C,al,D,am,E,an,ao,F,ap int32
var aq,ar,as,c int32
l=l3
p=0
G=m.G0
H=m.G4
if G-H<65536{goto f
}
I=m.G0
h=I-16
m.G0=h
if l2<0{goto g
}
e= *_i32(a,uint32(l1)+8)
if e!=0{goto h
}
i:j=0
if l==j{c=j
goto a
}
d= *_i32(a,uint32(l1)+12)
if uint32(e)<uint32(d){goto d
}
z=8
A=d<<1
if uint32(A)<=uint32(z){goto j
}
f=A
k:if l0==0{g=d
goto c
}
Y=int32(*_u8(a,uint32(l0)+1075))
if Y&64==0{g=d
goto c
}
B= *_i32(a,uint32(l0)+2064)
if B!=0{goto l
}
ab= *(*int32)(unsafe.Add(a,_consts[90]))
if ab<=0{g=d
goto c
}
m: *_i32(a,uint32(h)+4)=f
*_i32(a,uint32(h))=d
Fn24494(m,l0,8445322,h)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(l1)+12)
g=ad
c:if uint32(f)<=uint32(g){goto n
}
ae= *(*int32)(unsafe.Add(a,_consts[91]))
k=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,f,4)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if k==0{goto o
}
ag= *(*int32)(unsafe.Add(a,_consts[91]))
o=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,f,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if o==0{goto p
}
ak= *_i32(a,uint32(l1)+12)
C=ak<<2
if C!=0{goto q
}
r:D= *_i32(a,uint32(l1)+12)
if D!=0{goto s
}
t:E= *_i32(a,uint32(l1))
if E!=l1+16{goto u
}
v: *_i32(a,uint32(l1))=k
F= *_i32(a,uint32(l1)+4)
if F!=l1+24{goto w
}
e: *_i32(a,uint32(l1)+12)=f
*_i32(a,uint32(l1)+4)=o
if uint32(e)<uint32(f){goto d
}
c=j
a:m.G0=h+16
return c
f:base.Wasm_trap_unreachable()
for{}
g:c=43
goto a
h:J= *_i32(a,uint32(l1))
b=p
i=p
x:K= *_i32(a,uint32(i+J))
if l2==K{goto y
}
y=b+1
if e!=y{b=y
i=i+4
goto x
}
goto i
y:L= *_i32(a,uint32(l1)+4)
q=L+b
N=int32(*_u8(a,uint32(q)))
O=N&(l4^ -1)
*_u8(a,uint32(q))=uint8(O)
P= *_i32(a,uint32(l1)+4)
r=P+b
Q=int32(*_u8(a,uint32(r)))
R=Q|l
*_u8(a,uint32(r))=uint8(R)
s=0
S= *_i32(a,uint32(l1)+4)
T=int32(*_u8(a,uint32(S+b)))
if T!=0{c=s
goto a
}
n= *_i32(a,uint32(l1)+8)
if uint32(b+1)<uint32(n){goto z
}
x=n
A: *_i32(a,uint32(l1)+8)=x-1
c=s
goto a
z:t=(n-b)<<2-4
if t!=0{goto B
}
C:V= *_i32(a,uint32(l1)+8)
v=V+(b^ -1)
if v!=0{goto D
}
E:X= *_i32(a,uint32(l1)+8)
x=X
goto A
B:U= *_i32(a,uint32(l1))
u=U+i
base.MemoryCopy(m,u,u+4,t)
goto C
D:W= *_i32(a,uint32(l1)+4)
w=W+b
base.MemoryCopy(m,w,w+1,v)
goto E
d:ar= *_i32(a,uint32(l1))
*_i32(a,uint32(ar+e<<2))=l2
as= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(as+e))=uint8(l)
*_i32(a,uint32(l1)+8)=e+1
c=j
goto a
j:f=z
goto k
l:Z= *_i32(a,uint32(B)+4)
if Z<=0{g=d
goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[90]))
if 0<aa{goto m
}
g=d
goto c
b:return 0
n:c=27
goto a
o:c=27
goto a
p:ai= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[ai].(func(*base.Module,int32))(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
c=27
goto a
q:al= *_i32(a,uint32(l1))
base.MemoryCopy(m,k,al,C)
goto r
s:am= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,o,am,D)
goto t
u:an= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[an].(func(*base.Module,int32))(m,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto v
w:ap= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[ap].(func(*base.Module,int32))(m,F)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto e
goto e
}
func Fn25303(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,b,G,H,g,I,o,J,p,K,q,L,h,e,N,r int32
var i,O,s,c,j,P,Q,R,k,S,T,U,V,W,t,u int32
var l,X,Y,Z,v,w,aa,ab,x,ac,y,ad,f,ae,z,af int32
var ag,ah,ai,A,aj,B,ak,al,am,C,an,ao,ap,aq,ar,as int32
var D,at,E,au,av,d,aw,n int32
F=m.G0
b=F-176
m.G0=b
G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(G+l1<<2+192))
g=H
h:I= *_i32(a,uint32(g))
o= *_i32(a,uint32(I))
if o!=0{goto i
}
j:p= *_i32(a,uint32(g)+4)
if p!=0{g=p
goto h
}
k:Fn24486(m,l0,8658199,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n=43
e:m.G0=b+176
return n
l:h= *_i32(a,uint32(q)+4)
e=0
if h==e{c=e
goto d
}
N= *_i32(a,uint32(h))
if N!=0{c=e
goto d
}
r= *_i32(a,uint32(h)+1896)
if r==0{c=e
goto d
}
i= *_i32(a,uint32(r)+672)
if i==0{c=e
goto d
}
O=Fn16428(m,i)
a=m.M
if O!=0{goto m
}
s=0
n:c=s
d:if c==0{goto o
}
j=Fn19828(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn19873(m,c,b+172,b+168,b+164,b+160)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto p
}
Fn24486(m,l0,9021937,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=91
c:Fn20024(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
n=d
goto e
q:K= *_i32(a,uint32(g)+8)
q= *_i32(a,uint32(K)+32)
if q!=0{goto l
}
goto k
i:J=Fn37990(m,o,9256496)
a=m.M
if J==0{goto q
}
goto j
a:return 0
m:s=i
goto n
o:n=0
goto e
b:as= *_i32(a,uint32(b)+172)
D=Fn19057(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if D!=0{goto r
}
E=9526282
s: *_i32(a,uint32(b))=E
au= *_i32(a,uint32(b)+172)
*_i32(a,uint32(b)+4)=au
Fn24486(m,l0,8858336,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=91
goto c
p:k= *_i32(a,uint32(b)+172)
switch k{case 0:goto t
case 1,2,3:goto f
case 4:goto u
default:}
if k!=64{goto f
}
u:B=24236444
v:ak=Fn19956(m,c,B,b+32,b+168)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto w
}
C=Fn25394(m,l2,24608800,21)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if C!=0{d=C
goto c
}
ao= *_i32(a,uint32(b)+168)
ap=Fn25394(m,l2,b+32,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d=ap
goto c
f:ah=Fn19057(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
A=Fn18477(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if A==0{goto b
}
B=A
goto v
t:if j==0{goto b
}
S= *_i32(a,uint32(b)+168)
T=Fn19057(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn18588(m,j,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto g
}
t=b+32
u=128
base.MemoryFill(m,t,int32(0),u)
l=Fn18591(m,j,t,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+32)
Z=int32(*_u16(a,uint32(b)+36))
v=0
w=base.B2i32(Y^1162104405|(Z^70)!=v)
if base.B2i32(l==2)&base.B2i32(w==v)!=0{goto g
}
if l0==0{goto b
}
if l<=0{goto b
}
aa=int32(*_u8(a,uint32(b)+32))
if aa==0{goto b
}
if w==0{goto b
}
ab=int32(*_u8(a,uint32(l0)+1075))
if ab&64==0{goto b
}
x= *_i32(a,uint32(l0)+2064)
if x!=0{goto x
}
y:if l==2{goto z
}
y=9155675
A: *_i32(a,uint32(b)+20)=y
*_i32(a,uint32(b)+16)=b+32
Fn24489(m,l0,8953062,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
g:f=0
if l0==f{d=f
goto c
}
ae=int32(*_u8(a,uint32(l0)+1075))
if ae&64==0{d=f
goto c
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto B
}
C:Fn24489(m,l0,8858400,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=f
goto c
x:ac= *_i32(a,uint32(x)+4)
if ac<=0{goto b
}
goto y
z:y=9155662
goto A
B:af= *_i32(a,uint32(z)+4)
if af<=0{d=f
goto c
}
goto C
w:Fn24486(m,l0,8858295,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=91
goto c
r:E=D
goto s
}
func Fn25689(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var at,au,av,b,E,aw,ax,ay,az,aA,aB,t,F,u,G,v int32
var H,I,J,K,h,aC,aD,aE,i,aF,aG,aH,L,aI,aJ,N int32
var O,d,P,j,w,aK,Q,x,R,y,k,S,T,l,U,n int32
var z,aL,V,W,X,Y,Z,aa,aM,e,aN,aO,ab,f,ac,o int32
var A,aP,ad,B,ae,C,p,af,ag,q,ah,r,D,aQ,ai,aj int32
var ak,al,am,an,aR,g,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,ao,bc,ap,bd,c,be int32
var aq,ar,bf,bg,bh,bi,as,bj,bk,bl,bm,s int32
at=m.G0
au=m.G4
if at-au<65536{goto j
}
av=m.G0
b=av-32
m.G0=b
E= *_i32(a,uint32(l1))
switch E{case 0:goto k
default:aq=E
ar=0
case 2:goto l
case 3:goto f
case 4:goto g
}
m:if aq!=0{goto n
}
o:bl= *_i32(a,uint32(l1)+24)
if bl!=0{goto p
}
h:s=ar
e:m.G0=b+32
return s
j:base.Wasm_trap_unreachable()
for{}
b:be= *_i32(a,uint32(l1))
aq=be
ar=c
goto m
g:L= *_i32(a,uint32(l1)+464)
if uint32(L)<=8{goto q
}
*_i32(a,uint32(b)+12)=L
N= *_i32(a,uint32(l1)+456)
*_i32(a,uint32(b)+4)=N
*_i32(a,uint32(b)+8)=N+1
O=4
d=b+O
P=b+20
j= -1
w= *_i32(a,uint32(d)+8)
aK= *_i32(a,uint32(d))
Q=w+aK
x= *_i32(a,uint32(d)+4)
R=Q-x
if uint32(R)<uint32(O){e=j
goto c
}
if uint32(w)<uint32(R){e=j
goto c
}
y= *_i32(a,uint32(x))
k=x+4
*_i32(a,uint32(d)+4)=k
S=Q-k
if uint32(w)<uint32(S){e=j
goto c
}
T=8
l=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(y,T)
if uint32(S)<uint32(l){e=j
goto c
}
U=0
if l!=0{goto r
}
Y=k
s:Z=Y
aa=0
t: *_i32(a,uint32(b+28))=Z
aM= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aM+l
if P==0{e=U
goto c
}
*_i32(a,uint32(P))=aa
e=U
c:if e!=0{goto u
}
ab=4
f=b+ab
ac=b+16
o= -1
A= *_i32(a,uint32(f)+8)
aP= *_i32(a,uint32(f))
ad=A+aP
B= *_i32(a,uint32(f)+4)
ae=ad-B
if uint32(ae)<uint32(ab){g=o
goto d
}
if uint32(A)<uint32(ae){g=o
goto d
}
C= *_i32(a,uint32(B))
p=B+4
*_i32(a,uint32(f)+4)=p
af=ad-p
if uint32(A)<uint32(af){g=o
goto d
}
ag=8
q=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(ag)%32))^base.I32_rotr(C,ag)
if uint32(af)<uint32(q){g=o
goto d
}
ah=0
if q!=0{goto v
}
al=p
w:am=al
an=0
x: *_i32(a,uint32(b+24))=am
aR= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aR+q
if ac==0{g=ah
goto d
}
*_i32(a,uint32(ac))=an
g=ah
d:if g!=0{goto y
}
aU= *_i32(a,uint32(l1)+192)
aV= *_i32(a,uint32(b)+20)
aW= *_i32(a,uint32(b)+28)
aX=Fn25633(m,aU,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto z
}
a1= *_i32(a,uint32(l1)+196)
a2= *_i32(a,uint32(b)+16)
a3= *_i32(a,uint32(b)+24)
a4=Fn25633(m,a1,a2,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto A
}
a8= *_i32(a,uint32(l1)+196)
a9= *_i32(a,uint32(l1)+192)
ba= *_i32(a,uint32(b)+20)
bb= *_i32(a,uint32(l1)+456)
ao=1
bc= *_i32(a,uint32(l1)+464)
ap=Fn25690(m,l0,a8,a9,ba,256,b,32,33,bb+ao,bc-ao,l1+24)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ap== -37{s= -37
goto e
}
c=ap
goto b
f:i=Fn25734(m,l0,31,l1+456,l1+464,l1+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if i== -37{s=i
goto e
}
if i!=0{goto B
}
*_i32(a,uint32(l1))=4
goto g
i:K=0
h=Fn25764(m,l0,l1+200,J,K,K)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if h== -37{s=h
goto e
}
if h!=0{goto C
}
*_i32(a,uint32(l1))=3
goto f
k:ax=Fn17308(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+192)=ax
az=Fn17308(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=34
*_u8(a,uint32(l1)+200)=uint8(aB)
*_i32(a,uint32(l1)+196)=az
t=2048
F=8
*_i32(a,uint32(l1+201))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(F)%32))^base.I32_rotr(t,F)
u=4096
G=8
*_i32(a,uint32(l1+205))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(u,G)
v=8192
H=8
*_i32(a,uint32(l1+209))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(v,H)
*_i32(a,uint32(l1))=2
I=13
*_i32(a,uint32(l1)+460)=I
J=I
goto i
l:aw= *_i32(a,uint32(l1)+460)
J=aw
goto i
a:return 0
C:aD=Fn25714(m,l0,h,9380333)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=aD
goto b
B:aG=Fn25714(m,l0,i,9380290)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=aG
goto b
q:aI=Fn25714(m,l0,-14,9379679)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=aI
goto b
r:n=k
z=l
D:aL=int32(*_u8(a,uint32(n)))
if aL!=0{Z=n
aa=z
goto t
}
V=1
W=n+V
X=z-V
if X!=0{n=W
z=X
goto D
}
Y=W
goto s
u:aN=Fn25714(m,l0,-14,8696522)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=aN
goto b
v:r=p
D=q
E:aQ=int32(*_u8(a,uint32(r)))
if aQ!=0{am=r
an=D
goto x
}
ai=1
aj=r+ai
ak=D-ai
if ak!=0{r=aj
D=ak
goto E
}
al=aj
goto w
y:aS=Fn25714(m,l0,-14,8863105)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=aS
goto b
z:aZ=Fn25714(m,l0,-14,8696551)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=aZ
goto b
A:a6=Fn25714(m,l0,-14,8863134)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=a6
goto b
n:bf= *_i32(a,uint32(l1)+192)
Fn17305(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
bh= *_i32(a,uint32(l1)+196)
Fn17305(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
as= *_i32(a,uint32(l1)+456)
if as!=0{goto F
}
G: *_i32(a,uint32(l1))=0
goto o
F:bj= *_i32(a,uint32(l0)+12)
m.T0[bj].(func(*base.Module,int32,int32))(m,as,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto G
p:Fn25691(m,l0,l1+24)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto h
goto h
}
func Fn25701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var at,au,av,b,F,aw,ax,ay,az,aA,aB,t,G,u,H,v int32
var I,J,K,L,h,aC,aD,aE,i,aF,aG,aH,N,aI,aJ,O int32
var P,d,Q,j,w,aK,R,x,S,y,k,T,U,l,V,n int32
var z,aL,W,X,Y,Z,aa,ab,aM,e,aN,aO,ac,f,ad,o int32
var A,aP,ae,B,af,C,p,ag,ah,q,ai,r,D,aQ,aj,ak int32
var al,am,an,ao,aR,g,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,E,bb,bc,ap,bd,c,be int32
var aq,ar,bf,bg,bh,bi,as,bj,bk,bl,bm,s int32
at=m.G0
au=m.G4
if at-au<65536{goto j
}
av=m.G0
b=av-32
m.G0=b
F= *_i32(a,uint32(l1))
switch F{case 0:goto k
default:aq=F
ar=0
case 2:goto l
case 3:goto f
case 4:goto g
}
m:if aq!=0{goto n
}
o:bl= *_i32(a,uint32(l1)+24)
if bl!=0{goto p
}
h:s=ar
e:m.G0=b+32
return s
j:base.Wasm_trap_unreachable()
for{}
b:be= *_i32(a,uint32(l1))
aq=be
ar=c
goto m
g:N= *_i32(a,uint32(l1)+464)
if uint32(N)<=8{goto q
}
*_i32(a,uint32(b)+12)=N
O= *_i32(a,uint32(l1)+456)
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b)+8)=O+1
P=4
d=b+P
Q=b+28
j= -1
w= *_i32(a,uint32(d)+8)
aK= *_i32(a,uint32(d))
R=w+aK
x= *_i32(a,uint32(d)+4)
S=R-x
if uint32(S)<uint32(P){e=j
goto c
}
if uint32(w)<uint32(S){e=j
goto c
}
y= *_i32(a,uint32(x))
k=x+4
*_i32(a,uint32(d)+4)=k
T=R-k
if uint32(w)<uint32(T){e=j
goto c
}
U=8
l=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(y,U)
if uint32(T)<uint32(l){e=j
goto c
}
V=0
if l!=0{goto r
}
Z=k
s:aa=Z
ab=0
t: *_i32(a,uint32(b+20))=aa
aM= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aM+l
if Q==0{e=V
goto c
}
*_i32(a,uint32(Q))=ab
e=V
c:if e!=0{goto u
}
ac=4
f=b+ac
ad=b+24
o= -1
A= *_i32(a,uint32(f)+8)
aP= *_i32(a,uint32(f))
ae=A+aP
B= *_i32(a,uint32(f)+4)
af=ae-B
if uint32(af)<uint32(ac){g=o
goto d
}
if uint32(A)<uint32(af){g=o
goto d
}
C= *_i32(a,uint32(B))
p=B+4
*_i32(a,uint32(f)+4)=p
ag=ae-p
if uint32(A)<uint32(ag){g=o
goto d
}
ah=8
q=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(ah)%32))^base.I32_rotr(C,ah)
if uint32(ag)<uint32(q){g=o
goto d
}
ai=0
if q!=0{goto v
}
am=p
w:an=am
ao=0
x: *_i32(a,uint32(b+16))=an
aR= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aR+q
if ad==0{g=ai
goto d
}
*_i32(a,uint32(ad))=ao
g=ai
d:if g!=0{goto y
}
aU= *_i32(a,uint32(l1)+192)
aV= *_i32(a,uint32(b)+28)
aW= *_i32(a,uint32(b)+20)
aX=Fn25633(m,aU,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto z
}
a1= *_i32(a,uint32(l1)+196)
a2= *_i32(a,uint32(b)+24)
a3= *_i32(a,uint32(b)+16)
a4=Fn25633(m,a1,a2,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto A
}
a8= *_i32(a,uint32(l1)+196)
a9= *_i32(a,uint32(l1)+192)
ba= *_i32(a,uint32(b)+28)
E=1
bb= *_i32(a,uint32(l1)+456)
bc= *_i32(a,uint32(l1)+464)
ap=Fn25690(m,l0,a8,a9,ba,E,b,32,33,bb+E,bc-E,l1+24)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ap== -37{s= -37
goto e
}
c=ap
goto b
f:i=Fn25734(m,l0,31,l1+456,l1+464,l1+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if i== -37{s=i
goto e
}
if i!=0{goto B
}
*_i32(a,uint32(l1))=4
goto g
i:L=0
h=Fn25764(m,l0,l1+200,K,L,L)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if h== -37{s=h
goto e
}
if h!=0{goto C
}
*_i32(a,uint32(l1))=3
goto f
k:ax=Fn17308(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+192)=ax
az=Fn17308(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=34
*_u8(a,uint32(l1)+200)=uint8(aB)
*_i32(a,uint32(l1)+196)=az
t=2048
G=8
*_i32(a,uint32(l1+201))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(t,G)
u=4096
H=8
*_i32(a,uint32(l1+205))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(u,H)
v=8192
I=8
*_i32(a,uint32(l1+209))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(v,I)
*_i32(a,uint32(l1))=2
J=13
*_i32(a,uint32(l1)+460)=J
K=J
goto i
l:aw= *_i32(a,uint32(l1)+460)
K=aw
goto i
a:return 0
C:aD=Fn25714(m,l0,h,8463972)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=aD
goto b
B:aG=Fn25714(m,l0,i,8407030)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=aG
goto b
q:aI=Fn25714(m,l0,-14,9420080)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=aI
goto b
r:n=k
z=l
D:aL=int32(*_u8(a,uint32(n)))
if aL!=0{aa=n
ab=z
goto t
}
W=1
X=n+W
Y=z-W
if Y!=0{n=X
z=Y
goto D
}
Z=X
goto s
u:aN=Fn25714(m,l0,-14,8696571)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=aN
goto b
v:r=p
D=q
E:aQ=int32(*_u8(a,uint32(r)))
if aQ!=0{an=r
ao=D
goto x
}
aj=1
ak=r+aj
al=D-aj
if al!=0{r=ak
D=al
goto E
}
am=ak
goto w
y:aS=Fn25714(m,l0,-14,8863154)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=aS
goto b
z:aZ=Fn25714(m,l0,-14,8696598)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=aZ
goto b
A:a6=Fn25714(m,l0,-14,8863181)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=a6
goto b
n:bf= *_i32(a,uint32(l1)+192)
Fn17305(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
bh= *_i32(a,uint32(l1)+196)
Fn17305(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+196)=0
as= *_i32(a,uint32(l1)+456)
if as!=0{goto F
}
G: *_i32(a,uint32(l1))=0
goto o
F:bj= *_i32(a,uint32(l0)+12)
m.T0[bj].(func(*base.Module,int32,int32))(m,as,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+456)=0
goto G
p:Fn25691(m,l0,l1+24)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto h
goto h
}
func Fn25759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,X,h,Y,z,c,p,A,B,n,C,Z,q,aa,ab int32
var ac,r,D,s,ad,E,ae,F,G,af,i,t,ag,H,ah,j int32
var ai,I,aj,J,ak,u,d,al,e,am,K,an,v,L,ao,ap int32
var aq,w,ar,as,N,O,at,au,av,P,aw,ax,o,Q,ay,az int32
var aA,aB,aC,aD,x,aE,aF,aG,aH,aI,aJ,aK,aL,aM,R,y int32
var S,T,aN,aO,aP,aQ,g,aR,U,aS,V,aT,k int32
var W,aU,aV,l,aW int64
_=Y
f=m.G0
b=f+ -64
m.G0=b
if l0==0{goto e
}
X=m.G0
h=X-16
m.G0=h
*_i64(a,uint32(h)+8)=0
W=1000000000
Y=Fn37745(m,0,W,h+8)
a=m.M
aU= *_i64(a,uint32(h)+8)
aV=base.I64_div_u_s(aU,W)
m.G0=h+16
f:z= *_i32(a,uint32(l0))
c= *_i32(a,uint32(z)+76)
l=0
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+48)=l
*_i64(a,uint32(b)+40)=l
*_i64(a,uint32(b)+32)=l
*_i64(a,uint32(b)+24)=l
p=0
*_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+12)=p
if l3== -1{goto g
}
*_i32(a,uint32(b)+48)=l3|16384
A=4
*_i32(a,uint32(b)+24)=A
B=A
h:n=B+(l2+17)
C= *_i32(a,uint32(l0)+212)
if C==0{goto i
}
if C!=2{goto j
}
ax= *_i32(a,uint32(l0)+216)
o=ax
k:Q=Fn25601(m,z,o,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if Q== -37{goto l
}
az= *_i32(a,uint32(c)+12)
m.T0[az].(func(*base.Module,int32,int32))(m,o,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if n!=Q{goto m
}
*_i64(a,uint32(l0)+212)=3
j:aD= *_i32(a,uint32(l0)+220)
x=Fn25749(m,l0,101,aD,f+-52,f+-44,9)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
switch x+38{case 0:goto n
case 1:goto d
default:}
if x!=0{goto o
}
*_i32(a,uint32(l0)+212)=0
R= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(R+5))
S=8
T=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(y,S)
aN= *_i32(a,uint32(c)+12)
m.T0[aN].(func(*base.Module,int32,int32))(m,R,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if T==0{goto p
}
*_i32(a,uint32(l0)+40)=T
aP=Fn25714(m,c,-31,8650140)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=aP
b:if g!= -37{k=g
goto c
}
d:aR= *_i32(a,uint32(l0))
U= *_i32(a,uint32(aR)+76)
aS= *_i32(a,uint32(U)+96)
if aS==0{goto q
}
V=Fn25744(m,U,aV)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if V==0{goto f
}
k=V
c:m.G0=b- -64
return k
e:k= -39
goto c
g:B=p
goto h
i: *_i32(a,uint32(l0)+40)=0
Z= *_i32(a,uint32(c)+4)
q=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,n,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+16)=q
if q==0{goto r
}
r=f+ -48
D=4
s=n-D
ad= *_i32(a,uint32(r))
E=8
*_i32(a,uint32(ad))=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(s,E)
ae= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ae+D
F= *_i32(a,uint32(b)+16)
G=1
*_i32(a,uint32(b)+16)=F+G
af=14
*_u8(a,uint32(F))=uint8(af)
i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+220)=i
*_i32(a,uint32(l0)+4)=i+G
t=f+ -48
ag= *_i32(a,uint32(t))
H=8
*_i32(a,uint32(ag))=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(i,H)
ah= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ah+4
j=f+ -48
ai= *_i32(a,uint32(j))
I=8
*_i32(a,uint32(ai))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(l2,I)
aj= *_i32(a,uint32(j))
J=aj+4
*_i32(a,uint32(j))=J
if l2!=0{goto s
}
t:u= *_i32(a,uint32(b)+16)
d=f+ -40
al=m.G0
e=al-16
m.G0=e
*_i32(a,uint32(e)+12)=u
if d==0{goto u
}
am= *_i32(a,uint32(d))
Fn25718(m,e+12,am&15)
a=m.M
K= *_i32(a,uint32(d))
if K&1!=0{goto v
}
v=K
w:if v&2!=0{goto x
}
w=v
y:if w&4!=0{goto z
}
N=w
A:if N&8!=0{goto B
}
C:av= *_i32(a,uint32(e)+12)
P=av-u
D:m.G0=e+16
*_i32(a,uint32(l0)+212)=2
aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=P+aw
o=q
goto k
a:return 0
r:ab=Fn25714(m,c,-6,8514249)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=ab
goto b
s:if l2!=0{goto E
}
F:ak= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ak+l2
goto t
E:base.MemoryCopy(m,J,l1,l2)
goto F
u:Fn20854(m,u,0)
a=m.M
P=4
goto D
v:aW= *_i64(a,uint32(d)+8)
Fn25719(m,e+12,aW)
a=m.M
an= *_i32(a,uint32(d))
v=an
goto w
x:L=e+12
ao= *_i32(a,uint32(d)+16)
Fn25718(m,L,ao)
a=m.M
ap= *_i32(a,uint32(d)+20)
Fn25718(m,L,ap)
a=m.M
aq= *_i32(a,uint32(d))
w=aq
goto y
z:ar= *_i32(a,uint32(d)+24)
Fn25718(m,e+12,ar)
a=m.M
as= *_i32(a,uint32(d))
N=as
goto A
B:O=e+12
at= *_i32(a,uint32(d)+28)
Fn25718(m,O,at)
a=m.M
au= *_i32(a,uint32(d)+32)
Fn25718(m,O,au)
a=m.M
goto C
l: *_i32(a,uint32(l0)+216)=o
goto d
m: *_i32(a,uint32(l0)+212)=0
aB=Fn25714(m,c,-7,9064433)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=aB
goto b
n:aF= *_i32(a,uint32(b)+20)
if aF!=0{goto G
}
H:aJ=Fn25714(m,c,-31,8468854)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=aJ
goto b
G:aG= *_i32(a,uint32(b)+12)
aH= *_i32(a,uint32(c)+12)
m.T0[aH].(func(*base.Module,int32,int32))(m,aG,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto H
o: *_i32(a,uint32(l0)+212)=0
aL=Fn25714(m,c,x,9205591)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=aL
goto b
p:k=0
goto c
q:k= -37
goto c
}
func Fn25811(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,h,E,F,G,t,e,n,u,i,H,I,v,J,K,f int32
var o,w,j,L,N,x,O,P,g,y,k,Q,R,z,S,A int32
var T,d,p,U,V,c,q,B,r,C,D,s,l,W int32
b= *_i32(a,uint32(l0)+388)
h=int32(uint32(b)>>24)
if base.B2i32(4294967238<=uint32(h-123))&base.B2i32(5<uint32(h-91))==0{goto e
}
t=h
e=1
f: *_u8(a,uint32(l1))=uint8(t)
n=int32(uint32(b)>>16)
u=n&255
if uint32(u-123)<4294967238{goto b
}
if uint32(u-91)<6{goto b
}
*_u8(a,uint32(l1+e))=uint8(n)
f=e+1
g:o=int32(uint32(b)>>8)
w=o&255
if uint32(w-123)<4294967238{goto c
}
if uint32(w-91)<6{goto c
}
*_u8(a,uint32(l1+f))=uint8(o)
g=f+1
h:y=b&255
if uint32(y-123)<4294967238{goto d
}
if uint32(y-91)<6{goto d
}
*_u8(a,uint32(l1+g))=uint8(b)
d=g+1
i:p=d+l1
if l2==0{goto j
}
V=8250
*_u16(a,uint32(p))=uint16(V)
c= -195
k:q=c+l2
B=int32(*_u8(a,uint32(q+195)))
if B==0{goto l
}
r=c+p
*_u8(a,uint32(r+197))=uint8(B)
C=int32(*_u8(a,uint32(q+196)))
if C==0{goto m
}
*_u8(a,uint32(r+198))=uint8(C)
D=int32(*_u8(a,uint32(q+197)))
if D==0{goto n
}
*_u8(a,uint32(r+199))=uint8(D)
s=c+3
if s!=0{c=s
goto k
}
l=s+d+197
a:W=0
*_u8(a,uint32(l+l1))=uint8(W)
return
e:E=93
*_u8(a,uint32(l1+3))=uint8(E)
F=int32(*_u8(a,uint32(h&15)+uint32(_consts[93])))
*_u8(a,uint32(l1+2))=uint8(F)
G=int32(*_u8(a,uint32(int32(uint32(b)>>28))+uint32(_consts[93])))
*_u8(a,uint32(l1+1))=uint8(G)
t=91
e=4
goto f
b:i=l1+e
H=91
*_u8(a,uint32(i))=uint8(H)
I=93
*_u8(a,uint32(i+3))=uint8(I)
v=15
J=int32(*_u8(a,uint32(n&v)+uint32(_consts[93])))
*_u8(a,uint32(i+2))=uint8(J)
K=int32(*_u8(a,uint32(int32(uint32(b)>>20)&v)+uint32(_consts[93])))
*_u8(a,uint32(i+1))=uint8(K)
f=e+4
goto g
c:j=l1+f
L=91
*_u8(a,uint32(j))=uint8(L)
N=93
*_u8(a,uint32(j+3))=uint8(N)
x=15
O=int32(*_u8(a,uint32(o&x)+uint32(_consts[93])))
*_u8(a,uint32(j+2))=uint8(O)
P=int32(*_u8(a,uint32(int32(uint32(b)>>12)&x)+uint32(_consts[93])))
*_u8(a,uint32(j+1))=uint8(P)
g=f+4
goto h
d:k=l1+g
Q=91
*_u8(a,uint32(k))=uint8(Q)
R=93
*_u8(a,uint32(k+3))=uint8(R)
z=15
S=int32(*_u8(a,uint32(b&z)+uint32(_consts[93])))
*_u8(a,uint32(k+2))=uint8(S)
A=4
T=int32(*_u8(a,uint32(int32(uint32(b)>>(uint(A)%32))&z)+uint32(_consts[93])))
*_u8(a,uint32(k+1))=uint8(T)
d=g+A
goto i
j:U=0
*_u8(a,uint32(p))=uint8(U)
return
l:l=c+d+197
goto a
n:l=c+d+199
goto a
m:l=c+d+198
goto a
}
func Fn25874(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,b,D,t,u,E,v,F,G,w,H,I,J,c,K,d int32
var i,L,N,j,O,P,k,Q,R,l,S,T,n,U,V,o int32
var W,X,p,Y,Z,q,r,x,y,h,z,s,A,e,aa,ab int32
var ac,ad,ae,af,ag,ah,f,g,ai,aj,ak,B int32
C=m.G0
b=C-32
m.G0=b
if l0!=0{goto d
}
e:w=0
H=Fn25846(m,l0,w,w)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==0{goto f
}
B=0
g:m.G0=b+32
return B
d:Fn25836(m,l0,b,24)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
t= *_i32(a,uint32(l0)+220)
u=768
E=int32(*_u8(a,uint32(l0)+391))
if E&32!=0{goto h
}
v=base.B2i32(t&2048==0)
i:if v==0{goto j
}
F= *_i32(a,uint32(l0)+416)
G=Fn14991(m,F,b,24)
a=m.M
*_i32(a,uint32(l0)+416)=G
j:goto e
b:return 0
h:v=base.B2i32(t&u!=u)
goto i
f:J=int32(*_u8(a,uint32(b)+13))
c=1
K=int32(*_u8(a,uint32(b)+12))
d=9
i=J<<(uint(c)%32)|K<<(uint(d)%32)
L=int32(*_u8(a,uint32(b)+15))
N=int32(*_u8(a,uint32(b)+14))
j=L<<(uint(c)%32)|N<<(uint(d)%32)
O=int32(*_u8(a,uint32(b)+1))
P=int32(*_u8(a,uint32(b)))
k=O<<(uint(c)%32)|P<<(uint(d)%32)
Q=int32(*_u8(a,uint32(b)+3))
R=int32(*_u8(a,uint32(b)+2))
l=Q<<(uint(c)%32)|R<<(uint(d)%32)
S=int32(*_u8(a,uint32(b)+5))
T=int32(*_u8(a,uint32(b)+4))
n=S<<(uint(c)%32)|T<<(uint(d)%32)
U=int32(*_u8(a,uint32(b)+7))
V=int32(*_u8(a,uint32(b)+6))
o=U<<(uint(c)%32)|V<<(uint(d)%32)
W=int32(*_u8(a,uint32(b)+9))
X=int32(*_u8(a,uint32(b)+8))
p=W<<(uint(c)%32)|X<<(uint(d)%32)
Y=int32(*_u8(a,uint32(b)+11))
Z=int32(*_u8(a,uint32(b)+10))
q=Y<<(uint(c)%32)|Z<<(uint(d)%32)
r= *_i32(a,uint32(b)+16)
x=16
y= -16711936
h=8
z=int32(uint32((r^base.I32_rotr(r,x))&y)>>(uint(h)%32))^base.I32_rotr(r,h)
s= *_i32(a,uint32(b)+20)
A=int32(uint32((s^base.I32_rotr(s,x))&y)>>(uint(h)%32))^base.I32_rotr(s,h)
if l0==0{goto a
}
if l1==0{goto a
}
e=1
aa=int32(uint32(q)>>(uint(e)%32))
ab=int32(uint32(p)>>(uint(e)%32))
ac=int32(uint32(o)>>(uint(e)%32))
ad=int32(uint32(n)>>(uint(e)%32))
ae=int32(uint32(l)>>(uint(e)%32))
af=int32(uint32(k)>>(uint(e)%32))
if uint32(i-131072)<4294836223{goto c
}
ag=base.I32_div_s(i,int32(2))
if uint32(j-131072)<4294836223{goto c
}
ah=base.I32_div_s(j,int32(2))
f=131072
g= -131073
if base.B2i32(uint32(k-f)<uint32(g))|base.B2i32(uint32(l-f)<uint32(g))|base.B2i32(uint32(n-f)<uint32(g))|base.B2i32(uint32(o-f)<uint32(g))|base.B2i32(uint32(p-f)<uint32(g))|base.B2i32(uint32(q-f)<uint32(g))==0{goto k
}
c:Fn25817(m,l0,8962046)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
a: *_i32(a,uint32(l0)+520)=j
*_i32(a,uint32(l0)+516)=i
*_i32(a,uint32(l0)+512)=q
*_i32(a,uint32(l0)+508)=p
*_i32(a,uint32(l0)+504)=o
*_i32(a,uint32(l0)+500)=n
*_i32(a,uint32(l0)+496)=l
*_i32(a,uint32(l0)+492)=k
B=3
goto g
k:if!(A|z<0){*_i32(a,uint32(l1)+84)=A
*_i32(a,uint32(l1)+80)=z
*_u16(a,uint32(l1)+78)=uint16(ah)
*_u16(a,uint32(l1)+76)=uint16(ag)
*_u16(a,uint32(l1)+74)=uint16(aa)
*_u16(a,uint32(l1)+72)=uint16(ab)
*_u16(a,uint32(l1)+70)=uint16(ac)
*_u16(a,uint32(l1)+68)=uint16(ad)
*_u16(a,uint32(l1)+66)=uint16(ae)
*_u16(a,uint32(l1)+64)=uint16(af)
ak= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=ak|524288
goto a
}
Fn25817(m,l0,8501029)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto a
goto a
}
func Fn26038(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,b,g,h,o,p,q,r,e,f,i,j,k,l,s,t int32
var u,v,d,w,x,y,n,z,A,B,K,L,N,C,O,P int32
var Q,R,S,T,U,D,V,W,E,X,Y,Z,aa,ab,ac,F int32
var G,H,ad,I,ae,c int32
J=m.G0
b=J-80
m.G0=b
g= *_i32(a,uint32(l0))
if l1!=0{goto f
}
e=g
f=g
g:i= *_i32(a,uint32(e)+4)
j= *_i32(a,uint32(e))
if 65536<uint32(j){goto d
}
if 65536<uint32(i){goto d
}
k=l0
l=0
h:s= *_i32(a,uint32(k))
if l1!=0{goto i
}
d=s
j:w= *_i32(a,uint32(f)+4)
x= *_i32(a,uint32(d)+4)
y=l+1
n= *_i32(a,uint32(f))
z= *_i32(a,uint32(d))
if n==z{goto k
}
A=z
l: *_i32(a,uint32(b+68))=x
*_i32(a,uint32(b- -64))=A
*_i32(a,uint32(b)+60)=w
*_i32(a,uint32(b)+56)=n
*_i32(a,uint32(b)+52)=l
if l1!=0{goto m
}
B=8966687
n: *_i32(a,uint32(b)+48)=B
Fn25952(m,l2,8443431,b+48)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
c=18
a:m.G0=b+80
return c
f:h=29
o= *_i32(a,uint32(g)+160)
if o==0{c=h
goto a
}
p= *_i32(a,uint32(o))
if p==0{c=h
goto a
}
q= *_i32(a,uint32(g)+160)
if q==0{c=h
goto a
}
r= *_i32(a,uint32(q))
if r==0{c=h
goto a
}
e=p
f=r
goto g
d: *_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=j
if l1!=0{goto o
}
I=8966687
p: *_i32(a,uint32(b))=I
Fn25952(m,l2,8443590,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
c=24
goto a
q:F= *_i32(a,uint32(f))
G= *_i32(a,uint32(f)+4)
if base.B2i32(uint32(F)<=uint32(j))&base.B2i32(uint32(G)<=uint32(i))==0{goto r
}
c=0
goto a
i:t=29
u= *_i32(a,uint32(s)+160)
if u==0{c=t
goto a
}
v= *_i32(a,uint32(u))
if v==0{c=t
goto a
}
d=v
goto j
s:L= *_i32(a,uint32(d)+8)
N= *_i32(a,uint32(e)+8)
if L!=N{goto b
}
C= *_i32(a,uint32(d)+12)
O= *_i32(a,uint32(e)+12)
if C!=O{goto b
}
P= *_i32(a,uint32(d)+16)
Q= *_i32(a,uint32(e)+16)
if P!=Q{goto b
}
R=int32(*_u16(a,uint32(d)+76))
S=int32(*_u16(a,uint32(e)+76))
if R!=S{goto b
}
T=int32(*_u16(a,uint32(d)+78))
U=int32(*_u16(a,uint32(e)+78))
if T!=U{goto b
}
D=int32(*_u16(a,uint32(d)+80))
V=int32(*_u16(a,uint32(e)+80))
if D!=V{goto b
}
W= *_i32(a,uint32(e)+52)
E=0
X= *_i32(a,uint32(d)+52)
if base.B2i32(W==E)==base.B2i32(X!=E){goto b
}
Y= *_i32(a,uint32(d)+64)
Z= *_i32(a,uint32(e)+64)
if Y==Z{goto t
}
b:Fn25952(m,l2,9068220,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
c=18
goto a
k:if w==x{goto s
}
A=n
goto l
m:B=8695488
goto n
c:return 0
t:if C==1{goto e
}
if D!=0{goto e
}
Fn25952(m,l2,8538746,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
c=24
goto a
e:ac= *_i32(a,uint32(d)+24)
if ac==0{goto u
}
if y!=1{k=k+4
l=y
goto h
}
goto q
u:c=3
goto a
r: *_i32(a,uint32(b+32))=G
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+20)=j
if l1!=0{goto v
}
H=8966687
w: *_i32(a,uint32(b)+16)=H
Fn25952(m,l2,8443493,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
c=18
goto a
v:H=8695488
goto w
o:I=8695488
goto p
}
func Fn26802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var ac,ad,k,ae,J,l,K,n,d,o,b,L,p,af,e,N int32
var ag,q,ah,ai,O,aj,P,r,c,Q,R,ak,f,al,am,s int32
var S,T,U,g,V,W,t,u,v,h,X,w,x,y,z,an int32
var ao,ap,A,B,Y,Z,aa,C,D,i,E,ab,F,G,H,I int32
var aq,ar,as,j int32
ac= *_i32(a,uint32(l0)+4048)
ad= *_i32(a,uint32(ac))
k=int32(*_u8(a,uint32(ad)))
if int32(1)<<(uint(k)%32)&3083263!=0{ae=int32(*_u8(a,uint32(k)+uint32(_consts[94])))
J=int32(uint32(ae)>>1)
}else{J=32
}
l=0
if l<l7{K=l7
}else{K=l
}
n=2
d=l
o=K
b=l0+44
for{if o!=0{L= *_i32(a,uint32(b-20))
p= *_i32(a,uint32(b-24))
af=int32(*_u8(a,uint32(L+(k<<(uint(n)%32)+24791040+p<<1))))
if uint32(af)<3{}else{e=int32(uint32(l3<<(uint(n)%32))>>(uint(p)%32))
N=l2<<(uint(n)%32)>>(uint(p)%32)
ag= *_i32(a,uint32(b-16))
q=N+ag
ah= *_i32(a,uint32(l6))
ai= *_i32(a,uint32(ah+d))
O=ai+N
aj= *_i32(a,uint32(l6)+4)
P= *_i32(a,uint32(aj+d))
r= *_i32(a,uint32(b))
c=int32(uint32(J)>>(uint(L)%32))
Q=0
if base.I32_popcnt(c)!=1{f=Q
}else{R=base.I32_ctz(c)
if 6<uint32(R){f=Q
}else{ak= *_i32(a,uint32(R<<2)+uint32(_consts[95]))
f=ak
}
}
al= *_i32(a,uint32(l0)+uint32(_consts[96]))
am=int32(*_u8(a,uint32(al)+140))
if am&8!=0{s=0
if s<c{S=c
}else{S=s
}
T=0
if T<e{U=e
}else{U=T
}
g=1
V=r<<(uint(g)%32)
W=q<<(uint(g)%32)
t=W
u=W
v=O<<(uint(g)%32)
h=s
for{if S!=h{X=int32(*_u8(a,uint32(f+h)))
w=v
x=t
y=u
z=U
for{if z!=0{an=int32(*_u16(a,uint32(y)))
ao=int32(*_u16(a,uint32(w)))
ap=int32(uint32(an*X+(64-X)*ao+32)>>6)
*_u16(a,uint32(x))=uint16(ap)
A=2
w=w+A
x=x+A
y=y+A
z=z-1
continue
}
break
break
}
t=t+V
u=u+V
v=v+P<<(uint(g)%32)
h=h+1
continue
}
break
break
}
}else{B=0
if B<c{Y=c
}else{Y=B
}
Z=0
if Z<e{aa=e
}else{aa=Z
}
C=q
D=O
i=B
E=q
for{if i!=Y{ab=int32(*_u8(a,uint32(f+i)))
F=aa
G=E
H=D
I=C
for{if F!=0{aq=int32(*_u8(a,uint32(I)))
ar=int32(*_u8(a,uint32(H)))
as=int32(uint32(aq*ab+(64-ab)*ar+32)>>6)
*_u8(a,uint32(G))=uint8(as)
j=1
F=F-j
G=G+j
H=H+j
I=I+j
continue
}
break
break
}
C=C+r
D=D+P
i=i+1
E=E+r
continue
}
break
break
}
}
}
d=d+4
o=o-1
b=b+1336
continue
}
break
break
}
return
}
func Fn26832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32){a:=m.M
var i,j,k,d,e,f,t,z,u,A,B,o,b,C,Q,R int32
var v,S,w,l,T,g,c,ag,D,U,ah,p,V,E,ai,F int32
var W,aj,G,ak,H,al,I,X,am,J,an,Y,K,ao,Z,L int32
var ap,aa,ab,aq,ar,x,y,q,r,ac,ad,N,O,h,P,n int32
var s,as,ae,at,au,av,af,aw,ax int32
if l0==0{goto a
}
if l2==0{goto a
}
if l3!=0{i=int32(*_u8(a,uint32(l17)))
j=int32(*_u8(a,uint32(l16)))
k=int32(*_u8(a,uint32(l15)))
d=int32(*_u8(a,uint32(l14)))
e=int32(*_u8(a,uint32(l13)))
f=int32(*_u8(a,uint32(l12)))
t=int32(*_u8(a,uint32(l7)))
z=int32(*_u8(a,uint32(l8)))
u=int32(*_u8(a,uint32(l9)))
A=z+u
B=t+A
o=int32(*_u8(a,uint32(l6)))
b=1
C=o<<(uint(b)%32)
Q=int32(*_u8(a,uint32(l5)))
R=Q<<(uint(b)%32)
v=int32(*_u8(a,uint32(l10)))
S=8
w=v+S
l=int32(*_u8(a,uint32(l4)))
T=7
g=int32(*_u8(a,uint32(l11)))
c=4
ag=int32(uint32(B+(C+(R+(w+l*T)))+g)>>(uint(c)%32))
*_u8(a,uint32(l5))=uint8(ag)
D=t<<(uint(b)%32)
U=5
ah=int32(uint32(f+(g+(A+(D+(w+l*U+R+C)))))>>(uint(c)%32))
*_u8(a,uint32(l6))=uint8(ah)
p=Q+S
V=2
E=z<<(uint(b)%32)
ai=int32(uint32(e+(f+(g+(v+(u+(p+l<<(uint(V)%32)+C+D+E))))))>>(uint(c)%32))
*_u8(a,uint32(l7))=uint8(ai)
F=u<<(uint(b)%32)
W=3
aj=int32(uint32(d+(e+(f+(g+(v+(F+(o+(p+l*W)+D+E)))))))>>(uint(c)%32))
*_u8(a,uint32(l8))=uint8(aj)
G=v<<(uint(b)%32)
ak=int32(uint32(k+(d+(e+(f+(g+(G+(t+(o+(p+l<<(uint(b)%32)))+E+F)))))))>>(uint(c)%32))
*_u8(a,uint32(l9))=uint8(ak)
H=g<<(uint(b)%32)
al=int32(uint32(j+(k+(d+(e+(f+(z+(t+(o+(p+l)))+F+G+H))))))>>(uint(c)%32))
*_u8(a,uint32(l10))=uint8(al)
I=f<<(uint(b)%32)
X=o+B
am=int32(uint32(i+(j+(k+(d+(e+(I+(X+p+G+H)))))))>>(uint(c)%32))
*_u8(a,uint32(l11))=uint8(am)
J=e<<(uint(b)%32)
an=int32(uint32(j+(k+(d+(X+w+H+I+J)))+i<<(uint(b)%32))>>(uint(c)%32))
*_u8(a,uint32(l12))=uint8(an)
Y=g+w
K=d<<(uint(b)%32)
ao=int32(uint32(j+(k+(Y+B+I+J+K))+i*W)>>(uint(c)%32))
*_u8(a,uint32(l13))=uint8(ao)
Z=f+Y
L=k<<(uint(b)%32)
ap=int32(uint32(j+(Z+A+J+K+L)+i<<(uint(V)%32))>>(uint(c)%32))
*_u8(a,uint32(l14))=uint8(ap)
aa=j<<(uint(b)%32)
ab=e+Z
aq=int32(uint32(aa+(u+ab+K+L)+i*U)>>(uint(c)%32))
*_u8(a,uint32(l15))=uint8(aq)
ar=int32(uint32(d+ab+L+aa+i*T)>>(uint(c)%32))
*_u8(a,uint32(l16))=uint8(ar)
return
}
a:if l0==0{goto b
}
if l2==0{goto b
}
x=int32(*_u8(a,uint32(l14)))
y=int32(*_u8(a,uint32(l13)))
q=int32(*_u8(a,uint32(l12)))
r=int32(*_u8(a,uint32(l11)))
ac=int32(*_u8(a,uint32(l10)))
ad=4
N=ac+ad
O=int32(*_u8(a,uint32(l7)))
h=3
P=int32(*_u8(a,uint32(l8)))
n=1
s=int32(*_u8(a,uint32(l9)))
as=int32(uint32(r+(N+O*h+P<<(uint(n)%32)+s))>>(uint(h)%32))
*_u8(a,uint32(l8))=uint8(as)
ae=N+P
at=int32(uint32(q+(r+(ae+(s+O)<<(uint(n)%32))))>>(uint(h)%32))
*_u8(a,uint32(l9))=uint8(at)
au=int32(uint32(y+(q+(s+(P+(r+O))+ac<<(uint(n)%32)))+ad)>>(uint(h)%32))
*_u8(a,uint32(l10))=uint8(au)
av=int32(uint32(x+(y+(q+(s+ae+r<<(uint(n)%32)))))>>(uint(h)%32))
*_u8(a,uint32(l11))=uint8(av)
af=r+N
aw=int32(uint32(y+(s+af)+(q+x)<<(uint(n)%32))>>(uint(h)%32))
*_u8(a,uint32(l12))=uint8(aw)
ax=int32(uint32(x+(q+af)+(x+y)<<(uint(n)%32))>>(uint(h)%32))
*_u8(a,uint32(l13))=uint8(ax)
c:return
b:Fn26811(m,l0,l1,l9,l10,l11,l12)
a=m.M
goto c
}
func Fn26856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32){a:=m.M
var i,j,k,d,e,f,t,z,u,A,B,o,b,C,Q,R int32
var v,S,w,l,T,g,c,ag,D,U,ah,p,V,E,ai,F int32
var W,aj,G,ak,H,al,I,X,am,J,an,Y,K,ao,Z,L int32
var ap,aa,ab,aq,ar,x,y,q,r,ac,ad,N,O,h,P,n int32
var s,as,ae,at,au,av,af,aw,ax int32
if l0==0{goto a
}
if l2==0{goto a
}
if l3!=0{i=int32(*_u16(a,uint32(l17)))
j=int32(*_u16(a,uint32(l16)))
k=int32(*_u16(a,uint32(l15)))
d=int32(*_u16(a,uint32(l14)))
e=int32(*_u16(a,uint32(l13)))
f=int32(*_u16(a,uint32(l12)))
t=int32(*_u16(a,uint32(l7)))
z=int32(*_u16(a,uint32(l8)))
u=int32(*_u16(a,uint32(l9)))
A=z+u
B=t+A
o=int32(*_u16(a,uint32(l6)))
b=1
C=o<<(uint(b)%32)
Q=int32(*_u16(a,uint32(l5)))
R=Q<<(uint(b)%32)
v=int32(*_u16(a,uint32(l10)))
S=8
w=v+S
l=int32(*_u16(a,uint32(l4)))
T=7
g=int32(*_u16(a,uint32(l11)))
c=4
ag=int32(uint32(B+(C+(R+(w+l*T)))+g)>>(uint(c)%32))
*_u16(a,uint32(l5))=uint16(ag)
D=t<<(uint(b)%32)
U=5
ah=int32(uint32(f+(g+(A+(D+(w+l*U+R+C)))))>>(uint(c)%32))
*_u16(a,uint32(l6))=uint16(ah)
p=Q+S
V=2
E=z<<(uint(b)%32)
ai=int32(uint32(e+(f+(g+(v+(u+(p+l<<(uint(V)%32)+C+D+E))))))>>(uint(c)%32))
*_u16(a,uint32(l7))=uint16(ai)
F=u<<(uint(b)%32)
W=3
aj=int32(uint32(d+(e+(f+(g+(v+(F+(o+(p+l*W)+D+E)))))))>>(uint(c)%32))
*_u16(a,uint32(l8))=uint16(aj)
G=v<<(uint(b)%32)
ak=int32(uint32(k+(d+(e+(f+(g+(G+(t+(o+(p+l<<(uint(b)%32)))+E+F)))))))>>(uint(c)%32))
*_u16(a,uint32(l9))=uint16(ak)
H=g<<(uint(b)%32)
al=int32(uint32(j+(k+(d+(e+(f+(z+(t+(o+(p+l)))+F+G+H))))))>>(uint(c)%32))
*_u16(a,uint32(l10))=uint16(al)
I=f<<(uint(b)%32)
X=o+B
am=int32(uint32(i+(j+(k+(d+(e+(I+(X+p+G+H)))))))>>(uint(c)%32))
*_u16(a,uint32(l11))=uint16(am)
J=e<<(uint(b)%32)
an=int32(uint32(j+(k+(d+(X+w+H+I+J)))+i<<(uint(b)%32))>>(uint(c)%32))
*_u16(a,uint32(l12))=uint16(an)
Y=g+w
K=d<<(uint(b)%32)
ao=int32(uint32(j+(k+(Y+B+I+J+K))+i*W)>>(uint(c)%32))
*_u16(a,uint32(l13))=uint16(ao)
Z=f+Y
L=k<<(uint(b)%32)
ap=int32(uint32(j+(Z+A+J+K+L)+i<<(uint(V)%32))>>(uint(c)%32))
*_u16(a,uint32(l14))=uint16(ap)
aa=j<<(uint(b)%32)
ab=e+Z
aq=int32(uint32(aa+(u+ab+K+L)+i*U)>>(uint(c)%32))
*_u16(a,uint32(l15))=uint16(aq)
ar=int32(uint32(d+ab+L+aa+i*T)>>(uint(c)%32))
*_u16(a,uint32(l16))=uint16(ar)
return
}
a:if l0==0{goto b
}
if l2==0{goto b
}
x=int32(*_u16(a,uint32(l14)))
y=int32(*_u16(a,uint32(l13)))
q=int32(*_u16(a,uint32(l12)))
r=int32(*_u16(a,uint32(l9)))
ac=int32(*_u16(a,uint32(l10)))
ad=4
N=ac+ad
O=int32(*_u16(a,uint32(l7)))
h=3
P=int32(*_u16(a,uint32(l8)))
n=1
s=int32(*_u16(a,uint32(l11)))
as=int32(uint32(r+(N+O*h+P<<(uint(n)%32))+s)>>(uint(h)%32))
*_u16(a,uint32(l8))=uint16(as)
ae=N+P
at=int32(uint32(q+(s+(ae+(r+O)<<(uint(n)%32))))>>(uint(h)%32))
*_u16(a,uint32(l9))=uint16(at)
au=int32(uint32(y+(q+(r+(P+(s+O))+ac<<(uint(n)%32)))+ad)>>(uint(h)%32))
*_u16(a,uint32(l10))=uint16(au)
av=int32(uint32(x+(y+(q+(ae+r+s<<(uint(n)%32)))))>>(uint(h)%32))
*_u16(a,uint32(l11))=uint16(av)
af=N+s
aw=int32(uint32(y+(r+af)+(q+x)<<(uint(n)%32))>>(uint(h)%32))
*_u16(a,uint32(l12))=uint16(aw)
ax=int32(uint32(x+(q+af)+(x+y)<<(uint(n)%32))>>(uint(h)%32))
*_u16(a,uint32(l13))=uint16(ax)
c:return
b:Fn26836(m,l0,l1,l9,l10,l11,l12,l18)
a=m.M
goto c
}
func Fn29145(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,aA,aB,aC,b,L,N,O,P,Q,R,aD,aE,aF,c,S int32
var s,t,u,T,U,v,V,W,X,aG,p,q,aH,j,aI,aJ int32
var Y,Z,aK,w,x,aL,aM,aN,aa,f,aO,ab,aP,aQ,g,ac int32
var aR,aS,ad,aT,ae,af,k,ag,ah,r,ai,aj,l,ak,al,y int32
var z,A,e,n,d,o,B,C,am,aU,h,an,ao,ap,aV,aW int32
var D,aX,E,aq,ar,as,at,F,G,H,au,aY,aZ,a0,a1,a2 int32
var av,I,a3,a4,a5,a6,aw,a7,ax,ay,J,az,a8,K,a9 int32
var ba int64
_,_=aX,aZ
i=0
aA=m.G0
aB=m.G4
if aA-aB<65536{goto f
}
aC=m.G0
b=aC-16
m.G0=b
L=l0+224
N=i
O=i
P= -1
Q=i
R=i
g:if P!=1{goto h
}
c=N
S=O
s=Q
t=R
i:if S!=0{goto j
}
*_i32(a,uint32(l0)+220)=1
aa= *_i32(a,uint32(c+s<<2)+uint32(_consts[97]))
*_i32(a,uint32(b)+12)=aa
f=int32(*_u8(a,uint32(c)+uint32(_consts[98])))
*_i32(a,uint32(b)+8)=0
aO=int32(*_u8(a,uint32(f)+uint32(_consts[99])))
ab=aa
k: *_i32(a,uint32(b)+4)= -1
aP=int32(*_u8(a,uint32(c)+uint32(_consts[100])))
if aP!=0{goto a
}
aQ= *_i32(a,uint32(c)+uint32(_consts[101]))
g=aQ+ab*23792
ac= *_i32(a,uint32(g)+uint32(_consts[102]))
aR= *_i32(a,uint32(g)+4)
if ac<aR{goto l
}
ae=0
m:if ae==0{goto n
}
o:a1= *_i32(a,uint32(t))
a2= *_i32(a,uint32(c)+uint32(_consts[101]))
av= *_i32(a,uint32(b)+12)
I=a2+av*23792
a3= *_i32(a,uint32(b)+4)
a4=int32(*_u8(a,uint32(f)+uint32(_consts[103])))
Fn29167(m,c,a1,I,a3>>(uint(a4)%32),f)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(I)+uint32(_consts[104]))
*_i32(a,uint32(I)+uint32(_consts[104]))=a6-1
ab=av
goto k
f:base.Wasm_trap_unreachable()
for{}
h:aD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aD)+uint32(_consts[105]))=l0+12
aE= *_i32(a,uint32(l0)+400)
aF= *_i32(a,uint32(l0))
if b!=0{*_i32(a,uint32(L)+4)=1
*_i32(a,uint32(L))=b
c=aF
S=0
s=aE
t=l0+4
goto i
}
base.Wasm_trap_unreachable()
for{}
b:a7=int32(m.ExcTag)
ba=int64(m.ExcVals[0])
m.ExcPending=0
if a7==0{goto p
}
m.ExcPending=1
q:return 0
c:m.G0=b+16
return aw
j:u=0
*_i32(a,uint32(l0)+220)=u
T= *_i32(a,uint32(c)+uint32(_consts[106]))
if u<T{goto r
}
U=u
s:v= *_i32(a,uint32(c)+uint32(_consts[107]))
V=0
if V<v{goto t
}
W=V
u:X=int32(*_u8(a,uint32(c)+uint32(_consts[98])))
aG=int32(*_u8(a,uint32(X)+uint32(_consts[99])))
p=0
v:if p==U{aw=i
goto c
}
q=0
w:if q==W{goto x
}
aH= *_i32(a,uint32(c)+uint32(_consts[101]))
j=aH+p*v*23792+q*23792
aI= *_i32(a,uint32(j)+12)
aJ= *_i32(a,uint32(j)+8)
Y=int32(*_u8(a,uint32(X)+uint32(_consts[108])))
Z=int32(int64(aI+(aJ^-1))+int64(int32(1)<<(uint(Y)%32)))>>(uint(Y)%32)
aK= *_i32(a,uint32(j))
w=aK
x=0
y:aL= *_i32(a,uint32(j)+4)
if aL<=w{goto z
}
aM= *_i32(a,uint32(c)+uint32(_consts[109]))
m.T0[aM].(func(*base.Module,int32,int32,int32,int32))(m,j+23760,x,Z-1,Z)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
w=w+aG
x=x+1
goto y
r:U=T
goto s
t:W=v
goto u
x:p=p+1
goto v
z:q=q+1
goto w
A: *_i32(a,uint32(l0)+220)=0
aw=1
goto c
a:goto A
l: *_i32(a,uint32(b+4))=ac
aS= *_i32(a,uint32(g)+uint32(_consts[104]))
ad=1
*_i32(a,uint32(g)+uint32(_consts[104]))=aS+ad
aT= *_i32(a,uint32(g)+uint32(_consts[102]))
*_i32(a,uint32(g)+uint32(_consts[102]))=aT+aO
ae=ad
goto m
n:af= *_i32(a,uint32(c)+uint32(_consts[101]))
k=0
ag= *_i32(a,uint32(c)+uint32(_consts[106]))
if k<ag{goto B
}
ah=k
C:r= *_i32(a,uint32(c)+uint32(_consts[107]))
ai=0
if ai<r{goto D
}
aj=ai
E:l= -1
ak=2147483647
al=k
y=af
z=k
A=k
F:if A!=ah{goto G
}
if l!= -1{goto H
}
*_i32(a,uint32(b+8))=1
I:a0= *_i32(a,uint32(b)+8)
if a0!=0{goto a
}
goto o
B:ah=ag
goto C
D:aj=r
goto E
G:e=y
n=l
d=ak
o=al
B=aj
C=z
J:if B==0{goto K
}
am=Fn29165(m,e,f)
a=m.M
aU=Fn29166(m,e,f)
a=m.M
h= *_i32(a,uint32(e)+uint32(_consts[104]))
an=1
ao=(aU+an)>>(uint(an)%32)
if ao<am{goto L
}
ap=am
M:if ap<=h{F=n
G=d
H=o
goto d
}
aV= *_i32(a,uint32(e+4))
aW= *_i32(a,uint32(e)+uint32(_consts[102]))
D=aV-aW
if D<=0{F=n
G=d
H=o
goto d
}
aX=base.B2i32(h<d)
if h<d{goto N
}
E=o
O:aq=base.B2i32(E<D)&base.B2i32(h<=d)
if aq!=0{goto P
}
ar=n
Q:if aq!=0{goto R
}
as=E
S:if h<d{goto T
}
at=d
U:F=ar
G=at
H=as
d:au=1
e=e+23792
n=F
d=G
o=H
B=B-au
C=C+au
goto J
K:l=n
ak=d
al=o
y=y+r*23792
z=r+z
A=A+1
goto F
L:ap=ao
goto M
N:E=0
goto O
P:ar=C
goto Q
R:as=D
goto S
T:at=h
goto U
H: *_i32(a,uint32(b+12))=l
aY=int32(*_u8(a,uint32(f)+uint32(_consts[99])))
aZ=Fn29143(m,af+l*23792,b+4,aY)
a=m.M
goto I
p:ax=int32(ba)
m.G0=b
ay= *_i32(a,uint32(ax+4))
J= *_i32(a,uint32(ax))
az= *_i32(a,uint32(J)+4)
if az==0{goto e
}
if b==0{goto e
}
a8= *_i32(a,uint32(J))
if a8==b{goto V
}
K=0
W:if K==0{goto X
}
N=c
O=ay
P=K
Q=s
R=t
goto g
e:base.Wasm_trap_unreachable()
for{}
V:K=az
goto W
X:Fn14365(m,J,ay)
a=m.M
a9=m.ExcPending
if a9!=0{goto q
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,aA,aB,aC,F,aD,aE,d,c,G,H,aF,I,J,K,aG int32
var L,N,O,P,Q,aH,aI,aJ,R,S,T,n,o,aK,U,V int32
var p,q,aL,aM,aN,W,aO,aP,X,aQ,aR,r,s,Y,t,u int32
var Z,aa,aS,aT,e,ab,ac,ad,ae,f,v,g,af,ag,aU,aV int32
var aW,aX,ah,ai,aj,aY,aZ,ak,a0,a1,w,x,al,y,z,am int32
var an,ao,a2,a3,a4,h,ap,aq,ar,i,A,j,as,at,a5,a6 int32
var a7,au,av,a8,k,a9,l,aw,ba,bb,bc,bd,ax,be,bf,B int32
var C,ay,D,E,az,bg int32
b=l2
aA=m.G0
aB=m.G4
if aA-aB<65536{goto c
}
aC=m.G0
m.G0=aC-32
F=b<<2
aD=int32(*_u8(a,uint32(F)+uint32(_consts[110])))
aE= *_i32(a,uint32(l1)+4048)
d= *_i32(a,uint32(aE))
c=int32(*_u8(a,uint32(d)))
G=int32(*_u8(a,uint32(c)+uint32(_consts[111])))
H= *_i32(a,uint32(l1)+4092)
if H<0{goto d
}
I=G
e:J=int32(*_u8(a,uint32(c)+uint32(_consts[112])))
K= *_i32(a,uint32(l1)+4084)
if K<0{goto f
}
L=J
g:N= *_i32(a,uint32(l1)+uint32(_consts[113]))
O=N+l4
P= *_i32(a,uint32(l1)+uint32(_consts[114]))
Q=P+l5
if b!=0{goto h
}
q=0
i:aL=int32(*_u8(a,uint32(c)+uint32(_consts[117])))
aM=int32(*_u8(a,uint32(c)+uint32(_consts[118])))
aN=int32(*_u8(a,uint32(c)+uint32(_consts[119])))
if I>>2<=l4{goto a
}
if L>>2<=l5{goto a
}
if l3==2{goto j
}
aa=int32(int64(l4>>(uint(aL)%32)<<(uint(aM)%32))+int64(l5>>(uint(aN)%32)))+d+134
aS=int32(*_u8(a,uint32(aa)))
if aS==b{goto k
}
an=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
ao=an<<2
a2= *_i32(a,uint32(ao)+uint32(_consts[121]))
a3= *_i32(a,uint32(ao)+uint32(_consts[122]))
if l6!=0{goto l
}
m:a7= *_i32(a,uint32(l0)+uint32(_consts[123]))
au=1
*_i32(a,uint32(l0)+uint32(_consts[123]))=a7+au
if au<<(uint(b)%32)&99==0{goto n
}
aw=0
*_u8(a,uint32(aa))=uint8(aw)
*_u8(a,uint32(d)+133)=uint8(aw)
ba= *_i32(a,uint32(l1)+uint32(_consts[114]))
bb= *_i32(a,uint32(l1)+uint32(_consts[113]))
bc= *(*int32)(unsafe.Add(a,_consts[110]))
bd= *(*int32)(unsafe.Add(a,_consts[115]))
ax=int32(*_u8(a,uint32(b)+uint32(_consts[124])))
be=int32(*_u8(a,uint32(ax)+uint32(_consts[125])))
bf=int32(*_u8(a,uint32(ax)+uint32(_consts[126])))
B=bb+l4
C=bf
o:if C!=0{goto p
}
D=ba+l5
E=be
q:if E!=0{goto r
}
a:bg=m.G0
m.G0=bg+32
return
c:base.Wasm_trap_unreachable()
for{}
d:aF= *_i32(a,uint32(l1)+24)
I=H>>(uint(aF+3)%32)+G
goto e
f:aG= *_i32(a,uint32(l1)+20)
L=K>>(uint(aG+3)%32)+J
goto g
h:aH=int32(*_u8(a,uint32(O)))
aI=int32(*_u8(a,uint32(F)+uint32(_consts[115])))
aJ=int32(*_u8(a,uint32(Q)))
R=63
S=int32(*_u8(a,uint32(c)+uint32(_consts[112])))
T=int32(*_u8(a,uint32(c)+uint32(_consts[111])))
if uint32(T)<uint32(S){goto s
}
n=T
t:if base.I32_popcnt(n)!=1{p=R
goto b
}
o=base.I32_ctz(n)-3
if 4<uint32(o){p=R
goto b
}
aK=int32(*_u8(a,uint32(b)+uint32(_consts[116])))
U=3
V=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(o<<(uint(U)%32)))%64)))
p=((base.B2i32(o!=0)&base.B2i32(aK!=V&7)-V<<1)*U+24)&255
b:q=base.B2i32(uint32(aH)<uint32(aD))+base.B2i32(uint32(aJ)<uint32(aI))+p
goto i
s:n=S
goto t
j: *_u8(a,uint32(d)+133)=uint8(b)
W=b<<2
aO= *_i32(a,uint32(W)+uint32(_consts[110]))
aP= *_i32(a,uint32(W)+uint32(_consts[115]))
X=int32(*_u8(a,uint32(b)+uint32(_consts[124])))
aQ=int32(*_u8(a,uint32(X)+uint32(_consts[125])))
aR=int32(*_u8(a,uint32(X)+uint32(_consts[126])))
r=O
s=aR
u:if s!=0{goto v
}
t=Q
u=aQ
w:if u!=0{goto x
}
goto a
v: *_u8(a,uint32(r))=uint8(aO)
Y=1
r=r+Y
s=s-Y
goto u
x: *_u8(a,uint32(t))=uint8(aP)
Z=1
t=t+Z
u=u-Z
goto w
k:if l6!=0{goto y
}
ah=N
ai=P
z: *_u8(a,uint32(d)+133)=uint8(b)
aj=b<<2
aY= *_i32(a,uint32(aj)+uint32(_consts[110]))
aZ= *_i32(a,uint32(aj)+uint32(_consts[115]))
ak=int32(*_u8(a,uint32(b)+uint32(_consts[124])))
a0=int32(*_u8(a,uint32(ak)+uint32(_consts[125])))
a1=int32(*_u8(a,uint32(ak)+uint32(_consts[126])))
w=l4+ah
x=a1
A:if x!=0{goto B
}
y=l5+ai
z=a0
C:if z!=0{goto D
}
goto a
y:aT= *_i32(a,uint32(l1)+uint32(_consts[127]))
e=aT+q*6
ab=0
ac=4
ad=int32(*_u16(a,uint32(e)+uint32(_consts[128])))
ae=int32(uint32(ad)>>(uint(ac)%32))+ac
f=e+11654
v=ab
E:g=int32(*_u16(a,uint32(f)))
if v<ab{goto F
}
af=g-int32(uint32(g)>>(uint(ae)%32))
G: *_u16(a,uint32(f))=uint16(af)
ag=v+1
if 1!=ag{f=f+2
v=ag
goto E
}
aU=int32(*_u16(a,uint32(e)+uint32(_consts[128])))
aV=aU+base.B2i32(uint32(ad)<32)
*_u16(a,uint32(e)+uint32(_consts[128]))=uint16(aV)
aW= *_i32(a,uint32(l1)+uint32(_consts[114]))
aX= *_i32(a,uint32(l1)+uint32(_consts[113]))
ah=aX
ai=aW
goto z
F:af=g+(32768-g)>>(uint(ae)%32)
goto G
B: *_u8(a,uint32(w))=uint8(aY)
al=1
w=w+al
x=x-al
goto A
D: *_u8(a,uint32(y))=uint8(aZ)
am=1
y=y+am
z=z-am
goto C
l:a4= *_i32(a,uint32(l1)+uint32(_consts[127]))
h=a4+q*6
ap=4
aq=int32(*_u16(a,uint32(h)+uint32(_consts[128])))
ar=int32(uint32(aq)>>(uint(ap)%32))+ap
i=h+11654
A=0
H:j=int32(*_u16(a,uint32(i)))
if A<1{goto I
}
as=j-int32(uint32(j)>>(uint(ar)%32))
J: *_u16(a,uint32(i))=uint16(as)
at=A+1
if 1!=at{i=i+2
A=at
goto H
}
a5=int32(*_u16(a,uint32(h)+uint32(_consts[128])))
a6=a5+base.B2i32(uint32(aq)<32)
*_u16(a,uint32(h)+uint32(_consts[128]))=uint16(a6)
goto m
I:as=j+(32768-j)>>(uint(ar)%32)
goto J
n:av=b<<2
a8= *_i32(a,uint32(av)+uint32(_consts[121]))
k=0
K:if a8<=k{goto a
}
a9= *_i32(a,uint32(av)+uint32(_consts[122]))
l=0
L:if!(a9<=l){Fn29365(m,l0,l1,an,l3+1,l4+k,l+l5,l6)
a=m.M
l=l+a3
goto L
}
k=k+a2
goto K
p: *_u8(a,uint32(B))=uint8(bc)
ay=1
B=B+ay
C=C-ay
goto o
r: *_u8(a,uint32(D))=uint8(bd)
az=1
D=D+az
E=E-az
goto q
}
func Fn29885(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,v,n,b,c,o,d,e,N,O,w,P,x,p,y int32
var q,Q,R,h,z,S,T,U,V,A,B,f,W,X,C,Y int32
var D,r,E,s,Z,aa,i,F,ab,ac,ad,ae,G,g,af,ag int32
var H,ah,I,t,J,u,ai,aj,j,K,ak,al,am,an,L int32
k=1
l=l1<<2
v=l0+l
n=l2<<(uint(k)%32)|k
b= *(*int32)(unsafe.Add(a,_consts[129]))
c= *(*int32)(unsafe.Add(a,_consts[130]))
o= *(*int32)(unsafe.Add(a,_consts[131]))
d= *(*int32)(unsafe.Add(a,_consts[132]))
e=0
for{N=int32(*_u8(a,uint32(e+(l0+l1<<(uint(k)%32)))))
O=int32(*_u8(a,uint32(e+(l0+l1*5))))
w=N-O
P=int32(*_u8(a,uint32(d+w)))
x=e+(l0+l1*3)
p=int32(*_u8(a,uint32(x)))
y=e+v
q=int32(*_u8(a,uint32(y)))
Q=int32(*_u8(a,uint32(d+(p-q))))
if P+Q<<2<=n{R=int32(*_i8(a,uint32(w+o)))
h=3
z=R+(q-p)*h
S=int32(*_i8(a,uint32(c+(z+4)>>(uint(h)%32))))
T=int32(*_i8(a,uint32(c+(z+h)>>(uint(h)%32))))
U=int32(*_u8(a,uint32(T+(p+b))))
*_u8(a,uint32(x))=uint8(U)
V=int32(*_u8(a,uint32(b+(q-S))))
*_u8(a,uint32(y))=uint8(V)
}else{}
A=e+1
if A!=16{e=A
continue
}
break
break
}
B=v+l
f=0
for{W=int32(*_u8(a,uint32(f+(l0+l1*6))))
X=int32(*_u8(a,uint32(f+(l0+l1*9))))
C=W-X
Y=int32(*_u8(a,uint32(d+C)))
D=f+(l0+l1*7)
r=int32(*_u8(a,uint32(D)))
E=f+B
s=int32(*_u8(a,uint32(E)))
Z=int32(*_u8(a,uint32(d+(r-s))))
if Y+Z<<2<=n{aa=int32(*_i8(a,uint32(C+o)))
i=3
F=aa+(s-r)*i
ab=int32(*_i8(a,uint32(c+(F+4)>>(uint(i)%32))))
ac=int32(*_i8(a,uint32(c+(F+i)>>(uint(i)%32))))
ad=int32(*_u8(a,uint32(ac+(r+b))))
*_u8(a,uint32(D))=uint8(ad)
ae=int32(*_u8(a,uint32(b+(s-ab))))
*_u8(a,uint32(E))=uint8(ae)
}else{}
G=f+1
if G!=16{f=G
continue
}
break
break
}
g=0
for{af=int32(*_u8(a,uint32(g+(l0+l1*10))))
ag=int32(*_u8(a,uint32(g+(l0+l1*13))))
H=af-ag
ah=int32(*_u8(a,uint32(d+H)))
I=g+(l0+l1*11)
t=int32(*_u8(a,uint32(I)))
J=g+(B+l)
u=int32(*_u8(a,uint32(J)))
ai=int32(*_u8(a,uint32(d+(t-u))))
if ah+ai<<2<=n{aj=int32(*_i8(a,uint32(H+o)))
j=3
K=aj+(u-t)*j
ak=int32(*_i8(a,uint32(c+(K+4)>>(uint(j)%32))))
al=int32(*_i8(a,uint32(c+(K+j)>>(uint(j)%32))))
am=int32(*_u8(a,uint32(al+(t+b))))
*_u8(a,uint32(I))=uint8(am)
an=int32(*_u8(a,uint32(b+(u-ak))))
*_u8(a,uint32(J))=uint8(an)
}else{}
L=g+1
if L!=16{g=L
continue
}
break
break
}
return
}
func Fn30141(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bB,K,bC,F,L,bD,N,O,P,bE,e,bF,bG,Q,bH,R int32
var c,d,S,G,bI,f,bJ,bK,T,U,V,bL,g,bM,bN,W int32
var bO,X,bP,bQ,Y,Z,b,bR,bS,aa,ab,ac,bT,h,bU,bV int32
var ad,bW,ae,bX,bY,af,ag,ah,bZ,i,b0,b1,ai,b2,aj,ak int32
var b3,b4,al,am,an,b5,j,b6,b7,ao,b8,ap,b9,aq,ar,as int32
var ca,k,cb,cc,at,cd,au,ce,cf,av,aw,ax,cg,l,ch,ci int32
var ay,cj,az,ck,cl,aA,aB,aC,cm,n,cn,co,aD,cp,aE,aF int32
var aG,aH,cq,o,cr,cs,aI,ct,aJ,aK,aL,aM,aN,cu,p,cv int32
var cw,aO,cx,aP,aQ,aR,aS,cy,q,cz,cA,aT,cB,aU,cC,cD int32
var t,cE,cF,aV,cG,aW,cH,cI,u,cJ,cK,aX,cL,aY,cM,cN int32
var v,cO,cP,aZ,cQ,a0,cR,a1,a2,cS,w,cT,cU,a3,cV,a4 int32
var cW,a5,a6,cX,x,cY,cZ,a7,c0,a8,a9,c1,y,c2,c3,ba int32
var c4,bb,bc,bd,c5,z,c6,c7,be,c8,bf,A,B,C,H,I int32
var c9,bg,bh,bi,da,r,db,dc,bj,dd,bk,bl,bm,D,de,bn int32
var bo,bp,df,E,dg,dh,bq,br,bs,bt,di,dj,bu,dk,bv,bw int32
var bx,dl,s,dm,dn,by,do,bz,bA,J int32
bB= *_i32(a,uint32(l2)+4)
K=int32(uint32(bB^-1)>>31)
bC= *_i32(a,uint32(l2)+16)
F= *_i32(a,uint32(l2))
L=bC+F*33+l1*11
bD=int32(*_u8(a,uint32(L)))
N= *_i32(a,uint32(l0))
O=N*bD>>8
if K!=0{goto z
}
e=O
A: *_i32(a,uint32(l0))=e
if 126<e{goto c
}
bF=int32(*_u8(a,uint32(e)+uint32(_consts[133])))
*_i32(a,uint32(l0))=bF
bG= *_i32(a,uint32(l0)+4)
Q=int32(*_u8(a,uint32(e)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=bG<<(uint(Q)%32)
bH= *_i32(a,uint32(l0)+12)
R=Q+bH
*_i32(a,uint32(l0)+12)=R
if R<=0{goto c
}
Fn30157(m,l0)
a=m.M
c:if K==0{goto B
}
if F<=15{goto C
}
D:J=1
d:return J
z:P=O+1
bE= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=P+bE
e=N-P
goto A
B:return 0
C:c=L
d=F
E:S=1
G=d+S
bI= *_i32(a,uint32(l2)+8)
f=int32(*_u16(a,uint32(bI+d<<(uint(S)%32))))
bJ=base.B2i32(f!=0)
bK=int32(*_u8(a,uint32(c)+1))
T= *_i32(a,uint32(l0))
U=T*bK>>8
if f!=0{goto F
}
g=U
G: *_i32(a,uint32(l0))=g
if 126<g{goto e
}
bM=int32(*_u8(a,uint32(g)+uint32(_consts[133])))
*_i32(a,uint32(l0))=bM
bN= *_i32(a,uint32(l0)+4)
W=int32(*_u8(a,uint32(g)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=bN<<(uint(W)%32)
bO= *_i32(a,uint32(l0)+12)
X=W+bO
*_i32(a,uint32(l0)+12)=X
if X<=0{goto e
}
Fn30157(m,l0)
a=m.M
e:if bJ==0{goto H
}
Y=15
Z=base.I32_extend16_s(f)>>(uint(Y)%32)
b=(f^Z-Z)&65535
bR=base.B2i32(1<uint32(b))
bS=int32(*_u8(a,uint32(c)+2))
aa= *_i32(a,uint32(l0))
ab=aa*bS>>8
if 1<uint32(b){goto I
}
h=ab
J: *_i32(a,uint32(l0))=h
if 126<h{goto f
}
bU=int32(*_u8(a,uint32(h)+uint32(_consts[133])))
*_i32(a,uint32(l0))=bU
bV= *_i32(a,uint32(l0)+4)
ad=int32(*_u8(a,uint32(h)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=bV<<(uint(ad)%32)
bW= *_i32(a,uint32(l0)+12)
ae=ad+bW
*_i32(a,uint32(l0)+12)=ae
if ae<=0{goto f
}
Fn30157(m,l0)
a=m.M
f:if bR==0{goto K
}
bX=base.B2i32(4<uint32(b))
bY=int32(*_u8(a,uint32(c)+3))
af= *_i32(a,uint32(l0))
ag=af*bY>>8
if 4<uint32(b){goto L
}
i=ag
M: *_i32(a,uint32(l0))=i
if 126<i{goto g
}
b0=int32(*_u8(a,uint32(i)+uint32(_consts[133])))
*_i32(a,uint32(l0))=b0
b1= *_i32(a,uint32(l0)+4)
ai=int32(*_u8(a,uint32(i)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=b1<<(uint(ai)%32)
b2= *_i32(a,uint32(l0)+12)
aj=ai+b2
*_i32(a,uint32(l0)+12)=aj
if aj<=0{goto g
}
Fn30157(m,l0)
a=m.M
g:if bX==0{goto N
}
ce=base.B2i32(10<uint32(b))
cf=int32(*_u8(a,uint32(c)+6))
av= *_i32(a,uint32(l0))
aw=av*cf>>8
if 10<uint32(b){goto O
}
l=aw
P: *_i32(a,uint32(l0))=l
if 126<l{goto h
}
ch=int32(*_u8(a,uint32(l)+uint32(_consts[133])))
*_i32(a,uint32(l0))=ch
ci= *_i32(a,uint32(l0)+4)
ay=int32(*_u8(a,uint32(l)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=ci<<(uint(ay)%32)
cj= *_i32(a,uint32(l0)+12)
az=ay+cj
*_i32(a,uint32(l0)+12)=az
if az<=0{goto h
}
Fn30157(m,l0)
a=m.M
h:if ce==0{goto Q
}
if uint32(b)<=18{goto R
}
if uint32(b)<=34{goto S
}
cW=int32(*_u8(a,uint32(c)+8))
a5= *_i32(a,uint32(l0))
a6=a5*cW>>8+1
cX= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a6+cX
x=a5-a6
*_i32(a,uint32(l0))=x
if 126<x{goto i
}
cY=int32(*_u8(a,uint32(x)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cY
cZ= *_i32(a,uint32(l0)+4)
a7=int32(*_u8(a,uint32(x)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cZ<<(uint(a7)%32)
c0= *_i32(a,uint32(l0)+12)
a8=a7+c0
*_i32(a,uint32(l0)+12)=a8
if a8<=0{goto i
}
Fn30157(m,l0)
a=m.M
i:a9=int32(*_u8(a,uint32(c)+10))
if uint32(b)<=66{goto T
}
bc= *_i32(a,uint32(l0))
bd=bc*a9>>8+1
c5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bd+c5
z=bc-bd
*_i32(a,uint32(l0))=z
if 126<z{goto j
}
c6=int32(*_u8(a,uint32(z)+uint32(_consts[133])))
*_i32(a,uint32(l0))=c6
c7= *_i32(a,uint32(l0)+4)
be=int32(*_u8(a,uint32(z)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=c7<<(uint(be)%32)
c8= *_i32(a,uint32(l0)+12)
bf=be+c8
*_i32(a,uint32(l0)+12)=bf
if bf<=0{goto j
}
Fn30157(m,l0)
a=m.M
j:A=1024
B= -67
C=25650638
a:H=C
I=A
U:c9=int32(*_u8(a,uint32(H)))
bg= *_i32(a,uint32(l0))
bh=bg*c9>>8
if(b+B)&I!=0{goto V
}
r=bh
W: *_i32(a,uint32(l0))=r
if 126<r{goto k
}
db=int32(*_u8(a,uint32(r)+uint32(_consts[133])))
*_i32(a,uint32(l0))=db
dc= *_i32(a,uint32(l0)+4)
bj=int32(*_u8(a,uint32(r)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=dc<<(uint(bj)%32)
dd= *_i32(a,uint32(l0)+12)
bk=bj+dd
*_i32(a,uint32(l0)+12)=bk
if bk<=0{goto k
}
Fn30157(m,l0)
a=m.M
k:bl=1
bm=int32(uint32(I)>>(uint(bl)%32))
if bm!=0{H=H+bl
I=bm
goto U
}
l:D=22
b:de= *_i32(a,uint32(l2)+16)
bn= *_i32(a,uint32(l0))
bo=bn>>1
if int32(uint32(f)>>(uint(Y)%32))!=0{goto X
}
E=bo
Y: *_i32(a,uint32(l0))=E
if 126<E{goto m
}
dg=int32(*_u8(a,uint32(E)+uint32(_consts[133])))
*_i32(a,uint32(l0))=dg
dh= *_i32(a,uint32(l0)+4)
bq=1
*_i32(a,uint32(l0)+4)=dh<<(uint(bq)%32)
br= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=br+bq
if br<0{goto m
}
Fn30157(m,l0)
a=m.M
m:bs=1
if G==16{J=bs
goto d
}
bt= *_i32(a,uint32(l2)+4)
di=base.B2i32(d<bt)
dj=int32(*_u8(a,uint32(d)+uint32(_consts[135])))
bu=de+dj*33+D
dk=int32(*_u8(a,uint32(bu)))
bv= *_i32(a,uint32(l0))
bw=bv*dk>>8
if d<bt{goto Z
}
s=bw
aa: *_i32(a,uint32(l0))=s
if 126<s{goto n
}
dm=int32(*_u8(a,uint32(s)+uint32(_consts[133])))
*_i32(a,uint32(l0))=dm
dn= *_i32(a,uint32(l0)+4)
by=int32(*_u8(a,uint32(s)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=dn<<(uint(by)%32)
do= *_i32(a,uint32(l0)+12)
bz=by+do
*_i32(a,uint32(l0)+12)=bz
if bz<=0{goto n
}
Fn30157(m,l0)
a=m.M
n:if di==0{J=bs
goto d
}
bA=bu
ab:if G!=16{c=bA
d=G
goto E
}
goto D
F:V=U+1
bL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=V+bL
g=T-V
goto G
H:bP= *_i32(a,uint32(l2)+16)
bQ=int32(*_u8(a,uint32(d)+uint32(_consts[135])))
bA=bP+bQ*33
goto ab
I:ac=ab+1
bT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ac+bT
h=aa-ac
goto J
K:D=11
goto b
L:ah=ag+1
bZ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ah+bZ
i=af-ah
goto M
N:ak=22
b3=base.B2i32(b!=2)
b4=int32(*_u8(a,uint32(c)+4))
al= *_i32(a,uint32(l0))
am=al*b4>>8
if b!=2{goto ac
}
j=am
ad: *_i32(a,uint32(l0))=j
if 126<j{goto o
}
b6=int32(*_u8(a,uint32(j)+uint32(_consts[133])))
*_i32(a,uint32(l0))=b6
b7= *_i32(a,uint32(l0)+4)
ao=int32(*_u8(a,uint32(j)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=b7<<(uint(ao)%32)
b8= *_i32(a,uint32(l0)+12)
ap=ao+b8
*_i32(a,uint32(l0)+12)=ap
if ap<=0{goto o
}
Fn30157(m,l0)
a=m.M
o:if b3==0{D=ak
goto b
}
b9=int32(*_u8(a,uint32(c)+5))
aq= *_i32(a,uint32(l0))
ar=aq*b9>>8
if b==4{goto ae
}
k=ar
af: *_i32(a,uint32(l0))=k
if 126<k{goto p
}
cb=int32(*_u8(a,uint32(k)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cb
cc= *_i32(a,uint32(l0)+4)
at=int32(*_u8(a,uint32(k)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cc<<(uint(at)%32)
cd= *_i32(a,uint32(l0)+12)
au=at+cd
*_i32(a,uint32(l0)+12)=au
if au<=0{goto p
}
Fn30157(m,l0)
a=m.M
p:D=ak
goto b
ac:an=am+1
b5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=an+b5
j=al-an
goto ad
ae:as=ar+1
ca= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=as+ca
k=aq-as
goto af
O:ax=aw+1
cg= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ax+cg
l=av-ax
goto P
Q:ck=base.B2i32(6<uint32(b))
cl=int32(*_u8(a,uint32(c)+7))
aA= *_i32(a,uint32(l0))
aB=aA*cl>>8
if 6<uint32(b){goto ag
}
n=aB
ah: *_i32(a,uint32(l0))=n
if 126<n{goto q
}
cn=int32(*_u8(a,uint32(n)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cn
co= *_i32(a,uint32(l0)+4)
aD=int32(*_u8(a,uint32(n)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=co<<(uint(aD)%32)
cp= *_i32(a,uint32(l0)+12)
aE=aD+cp
*_i32(a,uint32(l0)+12)=aE
if aE<=0{goto q
}
Fn30157(m,l0)
a=m.M
q:if ck==0{goto ai
}
aK=8
aL= *_i32(a,uint32(l0))
aM=aL*165>>(uint(aK)%32)
if uint32(aK)<uint32(b){goto aj
}
p=aM
ak: *_i32(a,uint32(l0))=p
if 126<p{goto r
}
cv=int32(*_u8(a,uint32(p)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cv
cw= *_i32(a,uint32(l0)+4)
aO=int32(*_u8(a,uint32(p)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cw<<(uint(aO)%32)
cx= *_i32(a,uint32(l0)+12)
aP=aO+cx
*_i32(a,uint32(l0)+12)=aP
if aP<=0{goto r
}
Fn30157(m,l0)
a=m.M
r:aQ= *_i32(a,uint32(l0))
aR=aQ*145>>8
if(b^-1)&1!=0{goto al
}
q=aR
am: *_i32(a,uint32(l0))=q
if 126<q{goto s
}
cz=int32(*_u8(a,uint32(q)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cz
cA= *_i32(a,uint32(l0)+4)
aT=int32(*_u8(a,uint32(q)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cA<<(uint(aT)%32)
cB= *_i32(a,uint32(l0)+12)
aU=aT+cB
*_i32(a,uint32(l0)+12)=aU
if aU<=0{goto s
}
Fn30157(m,l0)
a=m.M
s:goto l
ag:aC=aB+1
cm= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aC+cm
n=aA-aC
goto ah
ai:aF= *_i32(a,uint32(l0))
aG=aF*159>>8
if b==6{goto an
}
o=aG
ao: *_i32(a,uint32(l0))=o
if 126<o{goto t
}
cr=int32(*_u8(a,uint32(o)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cr
cs= *_i32(a,uint32(l0)+4)
aI=int32(*_u8(a,uint32(o)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cs<<(uint(aI)%32)
ct= *_i32(a,uint32(l0)+12)
aJ=aI+ct
*_i32(a,uint32(l0)+12)=aJ
if aJ<=0{goto t
}
Fn30157(m,l0)
a=m.M
t:goto l
an:aH=aG+1
cq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aH+cq
o=aF-aH
goto ao
aj:aN=aM+1
cu= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aN+cu
p=aL-aN
goto ak
al:aS=aR+1
cy= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aS+cy
q=aQ-aS
goto am
R:cC=int32(*_u8(a,uint32(c)+8))
cD= *_i32(a,uint32(l0))
t=cD*cC>>8
*_i32(a,uint32(l0))=t
if 126<t{goto u
}
cE=int32(*_u8(a,uint32(t)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cE
cF= *_i32(a,uint32(l0)+4)
aV=int32(*_u8(a,uint32(t)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cF<<(uint(aV)%32)
cG= *_i32(a,uint32(l0)+12)
aW=aV+cG
*_i32(a,uint32(l0)+12)=aW
if aW<=0{goto u
}
Fn30157(m,l0)
a=m.M
u:cH=int32(*_u8(a,uint32(c)+9))
cI= *_i32(a,uint32(l0))
u=cI*cH>>8
*_i32(a,uint32(l0))=u
if 126<u{goto v
}
cJ=int32(*_u8(a,uint32(u)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cJ
cK= *_i32(a,uint32(l0)+4)
aX=int32(*_u8(a,uint32(u)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cK<<(uint(aX)%32)
cL= *_i32(a,uint32(l0)+12)
aY=aX+cL
*_i32(a,uint32(l0)+12)=aY
if aY<=0{goto v
}
Fn30157(m,l0)
a=m.M
v:A=4
B= -11
C=25650626
goto a
S:cM=int32(*_u8(a,uint32(c)+8))
cN= *_i32(a,uint32(l0))
v=cN*cM>>8
*_i32(a,uint32(l0))=v
if 126<v{goto w
}
cO=int32(*_u8(a,uint32(v)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cO
cP= *_i32(a,uint32(l0)+4)
aZ=int32(*_u8(a,uint32(v)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cP<<(uint(aZ)%32)
cQ= *_i32(a,uint32(l0)+12)
a0=aZ+cQ
*_i32(a,uint32(l0)+12)=a0
if a0<=0{goto w
}
Fn30157(m,l0)
a=m.M
w:cR=int32(*_u8(a,uint32(c)+9))
a1= *_i32(a,uint32(l0))
a2=a1*cR>>8+1
cS= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a2+cS
w=a1-a2
*_i32(a,uint32(l0))=w
if 126<w{goto x
}
cT=int32(*_u8(a,uint32(w)+uint32(_consts[133])))
*_i32(a,uint32(l0))=cT
cU= *_i32(a,uint32(l0)+4)
a3=int32(*_u8(a,uint32(w)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=cU<<(uint(a3)%32)
cV= *_i32(a,uint32(l0)+12)
a4=a3+cV
*_i32(a,uint32(l0)+12)=a4
if a4<=0{goto x
}
Fn30157(m,l0)
a=m.M
x:A=8
B= -19
C=25650629
goto a
T:c1= *_i32(a,uint32(l0))
y=c1*a9>>8
*_i32(a,uint32(l0))=y
if 126<y{goto y
}
c2=int32(*_u8(a,uint32(y)+uint32(_consts[133])))
*_i32(a,uint32(l0))=c2
c3= *_i32(a,uint32(l0)+4)
ba=int32(*_u8(a,uint32(y)+uint32(_consts[134])))
*_i32(a,uint32(l0)+4)=c3<<(uint(ba)%32)
c4= *_i32(a,uint32(l0)+12)
bb=ba+c4
*_i32(a,uint32(l0)+12)=bb
if bb<=0{goto y
}
Fn30157(m,l0)
a=m.M
y:A=16
B= -35
C=25650633
goto a
V:bi=bh+1
da= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bi+da
r=bg-bi
goto W
X:bp=bo+1
df= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bp+df
E=bn-bp
goto Y
Z:bx=bw+1
dl= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bx+dl
s=bv-bx
goto aa
}
func Fn30147(m*base.Module,l0 int32){a:=m.M
var bv,b,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,ay,E,F,az,bR,aA,G,H,aB int32
var aC,I,J,aD,aE,K,L,aF,aG,N,O,aH,bS,bT,bU,bV int32
var P,c,d,aI,aJ,Q,R,y,e,aK,aL,S,T,f,aM,aN int64
var U,aO,aP,g,aQ,aR,V,aS,h,aT,aU,W int64
var X,Y,Z,aa,ab,ac,aV,ad float32
var i,aW,aX,j,ae,af,aY,aZ,a0,ag,ah,k,a1,a2,z,l float64
var a3,a4,n,ai,aj,a5,a6,a7,ak,al,o,a8,a9,A,p,ba float64
var bb,q,am,an,bc,bd,be,ao,ap,r,bf,bg,B,s,bh,bi float64
var t,aq,ar,bj,bk,bl,as,at,u,bm,bn,C,v,bo,bp,w float64
var au,av,bq,br,bs,aw,ax,x,bt,bu,D float64
_,_=bQ,bR
bv= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(bv)+88)
if b!=0{goto u
}
v:return
u:bw= *_i32(a,uint32(l0)+1092)
*_i32(a,uint32(b)+124)=bw
bx= *_i32(a,uint32(l0)+1088)
*_i32(a,uint32(b)+108)=bx
by= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(b)+44)=by
bz= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i32(a,uint32(b)+60)=bz
bA= *_i32(a,uint32(l0)+uint32(_consts[138]))
*_i32(a,uint32(b)+76)=bA
bB= *_i32(a,uint32(l0)+1836)
*_i32(a,uint32(b)+128)=bB
bC= *_i32(a,uint32(l0)+1832)
*_i32(a,uint32(b)+112)=bC
bD= *_i32(a,uint32(l0)+uint32(_consts[139]))
*_i32(a,uint32(b)+48)=bD
bE= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(b)+64)=bE
bF= *_i32(a,uint32(l0)+uint32(_consts[141]))
*_i32(a,uint32(b)+80)=bF
bG= *_i32(a,uint32(l0)+2580)
*_i32(a,uint32(b)+132)=bG
bH= *_i32(a,uint32(l0)+2576)
*_i32(a,uint32(b)+116)=bH
bI= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(b)+52)=bI
bJ= *_i32(a,uint32(l0)+uint32(_consts[143]))
*_i32(a,uint32(b)+68)=bJ
bK= *_i32(a,uint32(l0)+uint32(_consts[144]))
*_i32(a,uint32(b)+84)=bK
bL= *_i32(a,uint32(l0)+3324)
*_i32(a,uint32(b)+136)=bL
bM= *_i32(a,uint32(l0)+3320)
*_i32(a,uint32(b)+120)=bM
bN= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(b)+56)=bN
bO= *_i32(a,uint32(l0)+uint32(_consts[146]))
*_i32(a,uint32(b)+72)=bO
bP= *_i32(a,uint32(l0)+uint32(_consts[147]))
*_i32(a,uint32(b)+88)=bP
P= *_i64(a,uint32(l0)+uint32(_consts[148]))
X=float32(99)
c= *_i64(a,uint32(l0)+uint32(_consts[149]))
bQ=base.B2i32(c==0)
if c==0{Y=X
goto k
}
if P==0{Y=float32(99)
goto k
}
i=base.F64_div(base.F64_mul(base.F64_convert_i64_u(c),float64(65025)),base.F64_convert_i64_u(P))
d=base.I64_reinterpret_f64(i)
if d<=4503599627370495{goto w
}
if 9218868437227405311<uint64(d){a2=i
goto l
}
ay= -1023
aI=int64(uint64(d)>>32)
if aI!=1072693248{goto x
}
if base.I32_wrap_i64(d)!=0{Q=d
E=ay
F=1072693248
goto a
}
z=float64(0)
b:Y=base.F32_demote_f64(base.F64_mul(z,float64(10)))
k: *_f32(a,uint32(b)+4)=Y
R= *_i64(a,uint32(l0)+uint32(_consts[150]))
y=int64(uint64(c)>>2)
bR=base.B2i32(y==0)
if y==0{Z=X
goto m
}
if R==0{Z=X
goto m
}
l=base.F64_div(base.F64_mul(base.F64_convert_i64_u(y),float64(65025)),base.F64_convert_i64_u(R))
e=base.I64_reinterpret_f64(l)
if e<=4503599627370495{goto y
}
if 9218868437227405311<uint64(e){a9=l
goto n
}
aA= -1023
aK=int64(uint64(e)>>32)
if aK!=1072693248{goto z
}
if base.I32_wrap_i64(e)!=0{S=e
G=aA
H=1072693248
goto c
}
A=float64(0)
d:Z=base.F32_demote_f64(base.F64_mul(A,float64(10)))
m: *_f32(a,uint32(b)+8)=Z
T= *_i64(a,uint32(l0)+uint32(_consts[151]))
aa=float32(99)
if y==0{ab=aa
goto o
}
if T==0{ab=float32(99)
goto o
}
p=base.F64_div(base.F64_mul(base.F64_convert_i64_u(y),float64(65025)),base.F64_convert_i64_u(T))
f=base.I64_reinterpret_f64(p)
if f<=4503599627370495{goto A
}
if 9218868437227405311<uint64(f){bg=p
goto p
}
aC= -1023
aM=int64(uint64(f)>>32)
if aM!=1072693248{goto B
}
if base.I32_wrap_i64(f)!=0{U=f
I=aC
J=1072693248
goto e
}
B=float64(0)
f:ab=base.F32_demote_f64(base.F64_mul(B,float64(10)))
o: *_f32(a,uint32(b)+12)=ab
aO=int64(uint64(c*3)>>1)
if aO==0{ac=aa
goto q
}
aP=P+R+T
if aP==0{ac=aa
goto q
}
s=base.F64_div(base.F64_mul(base.F64_convert_i64_u(aO),float64(65025)),base.F64_convert_i64_u(aP))
g=base.I64_reinterpret_f64(s)
if g<=4503599627370495{goto C
}
if 9218868437227405311<uint64(g){bn=s
goto r
}
aE= -1023
aQ=int64(uint64(g)>>32)
if aQ!=1072693248{goto D
}
if base.I32_wrap_i64(g)!=0{V=g
K=aE
L=1072693248
goto g
}
C=float64(0)
h:ac=base.F32_demote_f64(base.F64_mul(C,float64(10)))
q: *_f32(a,uint32(b)+16)=ac
aV=float32(99)
if c==0{ad=aV
goto s
}
aS= *_i64(a,uint32(l0)+uint32(_consts[152]))
if aS==0{ad=aV
goto s
}
v=base.F64_div(base.F64_mul(base.F64_convert_i64_u(c),float64(65025)),base.F64_convert_i64_u(aS))
h=base.I64_reinterpret_f64(v)
if h<=4503599627370495{goto E
}
if 9218868437227405311<uint64(h){bu=v
goto t
}
aG= -1023
aT=int64(uint64(h)>>32)
if aT!=1072693248{goto F
}
if base.I32_wrap_i64(h)!=0{W=h
N=aG
O=1072693248
goto i
}
D=float64(0)
j:ad=base.F32_demote_f64(base.F64_mul(D,float64(10)))
s:bS= *_i32(a,uint32(l0)+uint32(_consts[153]))
*_i32(a,uint32(b))=bS
bT= *_i32(a,uint32(l0)+uint32(_consts[154]))
*_i32(a,uint32(b)+24)=bT
bU= *_i32(a,uint32(l0)+uint32(_consts[155]))
*_i32(a,uint32(b)+28)=bU
*_f32(a,uint32(b)+20)=ad
bV= *_i32(a,uint32(l0)+uint32(_consts[156]))
*_i32(a,uint32(b)+32)=bV
goto v
l:z=a2
goto b
a:az=F+614242
aW=base.F64_convert_i32_s(int32(uint32(az)>>20)+E)
aX=base.F64_mul(aW,float64(0.30102999566361177))
j=base.F64_add(base.F64_reinterpret_i64(Q&4294967295|base.I64_extend_i32_u(az&1048575+1072079006)<<32),float64(-1))
ae=base.F64_mul(j,base.F64_mul(j,float64(0.5)))
af=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(j,ae))& -4294967296)
aY=float64(0.4342944818781689)
aZ=base.F64_mul(af,aY)
a0=base.F64_add(aX,aZ)
ag=base.F64_div(j,base.F64_add(j,float64(2)))
ah=base.F64_mul(ag,ag)
k=base.F64_mul(ah,ah)
a1=base.F64_add(base.F64_mul(ag,base.F64_add(ae,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(ah,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(j,af),ae))
a2=base.F64_add(a0,base.F64_add(base.F64_add(aZ,base.F64_sub(aX,a0)),base.F64_add(base.F64_mul(a1,aY),base.F64_add(base.F64_mul(aW,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(a1,af),float64(2.5082946711645275e-11))))))
goto l
G:aJ=base.I64_reinterpret_f64(base.F64_mul(i,float64(1.8014398509481984e+16)))
Q=aJ
E= -1077
F=base.I32_wrap_i64(int64(uint64(aJ)>>32))
goto a
w:if base.F64_eq(i,float64(0))!=0{goto H
}
if 0<=d{goto G
}
z=base.F64_div(base.F64_sub(i,i),float64(0))
goto b
H:z=math.Float64frombits(uint64(0xfff0000000000000))
goto b
x:Q=d
E=ay
F=base.I32_wrap_i64(aI)
goto a
n:A=a9
goto d
c:aB=H+614242
a3=base.F64_convert_i32_s(int32(uint32(aB)>>20)+G)
a4=base.F64_mul(a3,float64(0.30102999566361177))
n=base.F64_add(base.F64_reinterpret_i64(S&4294967295|base.I64_extend_i32_u(aB&1048575+1072079006)<<32),float64(-1))
ai=base.F64_mul(n,base.F64_mul(n,float64(0.5)))
aj=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(n,ai))& -4294967296)
a5=float64(0.4342944818781689)
a6=base.F64_mul(aj,a5)
a7=base.F64_add(a4,a6)
ak=base.F64_div(n,base.F64_add(n,float64(2)))
al=base.F64_mul(ak,ak)
o=base.F64_mul(al,al)
a8=base.F64_add(base.F64_mul(ak,base.F64_add(ai,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(al,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,base.F64_add(base.F64_mul(o,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(n,aj),ai))
a9=base.F64_add(a7,base.F64_add(base.F64_add(a6,base.F64_sub(a4,a7)),base.F64_add(base.F64_mul(a8,a5),base.F64_add(base.F64_mul(a3,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(a8,aj),float64(2.5082946711645275e-11))))))
goto n
I:aL=base.I64_reinterpret_f64(base.F64_mul(l,float64(1.8014398509481984e+16)))
S=aL
G= -1077
H=base.I32_wrap_i64(int64(uint64(aL)>>32))
goto c
y:if base.F64_eq(l,float64(0))!=0{goto J
}
if 0<=e{goto I
}
A=base.F64_div(base.F64_sub(l,l),float64(0))
goto d
J:A=math.Float64frombits(uint64(0xfff0000000000000))
goto d
z:S=e
G=aA
H=base.I32_wrap_i64(aK)
goto c
p:B=bg
goto f
e:aD=J+614242
ba=base.F64_convert_i32_s(int32(uint32(aD)>>20)+I)
bb=base.F64_mul(ba,float64(0.30102999566361177))
q=base.F64_add(base.F64_reinterpret_i64(U&4294967295|base.I64_extend_i32_u(aD&1048575+1072079006)<<32),float64(-1))
am=base.F64_mul(q,base.F64_mul(q,float64(0.5)))
an=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(q,am))& -4294967296)
bc=float64(0.4342944818781689)
bd=base.F64_mul(an,bc)
be=base.F64_add(bb,bd)
ao=base.F64_div(q,base.F64_add(q,float64(2)))
ap=base.F64_mul(ao,ao)
r=base.F64_mul(ap,ap)
bf=base.F64_add(base.F64_mul(ao,base.F64_add(am,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(ap,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(q,an),am))
bg=base.F64_add(be,base.F64_add(base.F64_add(bd,base.F64_sub(bb,be)),base.F64_add(base.F64_mul(bf,bc),base.F64_add(base.F64_mul(ba,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(bf,an),float64(2.5082946711645275e-11))))))
goto p
K:aN=base.I64_reinterpret_f64(base.F64_mul(p,float64(1.8014398509481984e+16)))
U=aN
I= -1077
J=base.I32_wrap_i64(int64(uint64(aN)>>32))
goto e
A:if base.F64_eq(p,float64(0))!=0{goto L
}
if 0<=f{goto K
}
B=base.F64_div(base.F64_sub(p,p),float64(0))
goto f
L:B=math.Float64frombits(uint64(0xfff0000000000000))
goto f
B:U=f
I=aC
J=base.I32_wrap_i64(aM)
goto e
r:C=bn
goto h
g:aF=L+614242
bh=base.F64_convert_i32_s(int32(uint32(aF)>>20)+K)
bi=base.F64_mul(bh,float64(0.30102999566361177))
t=base.F64_add(base.F64_reinterpret_i64(V&4294967295|base.I64_extend_i32_u(aF&1048575+1072079006)<<32),float64(-1))
aq=base.F64_mul(t,base.F64_mul(t,float64(0.5)))
ar=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(t,aq))& -4294967296)
bj=float64(0.4342944818781689)
bk=base.F64_mul(ar,bj)
bl=base.F64_add(bi,bk)
as=base.F64_div(t,base.F64_add(t,float64(2)))
at=base.F64_mul(as,as)
u=base.F64_mul(at,at)
bm=base.F64_add(base.F64_mul(as,base.F64_add(aq,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(at,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(t,ar),aq))
bn=base.F64_add(bl,base.F64_add(base.F64_add(bk,base.F64_sub(bi,bl)),base.F64_add(base.F64_mul(bm,bj),base.F64_add(base.F64_mul(bh,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(bm,ar),float64(2.5082946711645275e-11))))))
goto r
M:aR=base.I64_reinterpret_f64(base.F64_mul(s,float64(1.8014398509481984e+16)))
V=aR
K= -1077
L=base.I32_wrap_i64(int64(uint64(aR)>>32))
goto g
C:if base.F64_eq(s,float64(0))!=0{goto N
}
if 0<=g{goto M
}
C=base.F64_div(base.F64_sub(s,s),float64(0))
goto h
N:C=math.Float64frombits(uint64(0xfff0000000000000))
goto h
D:V=g
K=aE
L=base.I32_wrap_i64(aQ)
goto g
t:D=bu
goto j
i:aH=O+614242
bo=base.F64_convert_i32_s(int32(uint32(aH)>>20)+N)
bp=base.F64_mul(bo,float64(0.30102999566361177))
w=base.F64_add(base.F64_reinterpret_i64(W&4294967295|base.I64_extend_i32_u(aH&1048575+1072079006)<<32),float64(-1))
au=base.F64_mul(w,base.F64_mul(w,float64(0.5)))
av=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(w,au))& -4294967296)
bq=float64(0.4342944818781689)
br=base.F64_mul(av,bq)
bs=base.F64_add(bp,br)
aw=base.F64_div(w,base.F64_add(w,float64(2)))
ax=base.F64_mul(aw,aw)
x=base.F64_mul(ax,ax)
bt=base.F64_add(base.F64_mul(aw,base.F64_add(au,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(ax,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(w,av),au))
bu=base.F64_add(bs,base.F64_add(base.F64_add(br,base.F64_sub(bp,bs)),base.F64_add(base.F64_mul(bt,bq),base.F64_add(base.F64_mul(bo,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(bt,av),float64(2.5082946711645275e-11))))))
goto t
O:aU=base.I64_reinterpret_f64(base.F64_mul(v,float64(1.8014398509481984e+16)))
W=aU
N= -1077
O=base.I32_wrap_i64(int64(uint64(aU)>>32))
goto i
E:if base.F64_eq(v,float64(0))!=0{goto P
}
if 0<=h{goto O
}
D=base.F64_div(base.F64_sub(v,v),float64(0))
goto j
P:D=math.Float64frombits(uint64(0xfff0000000000000))
goto j
F:W=h
N=aG
O=base.I32_wrap_i64(aT)
goto i
}
func Fn30559(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,am,A,an,B,ao,C,D,E,F,G,f,h,H,I,J int32
var K,L,N,b,c,i,j,r,s,O,ap,aq,d,P,ar,e int32
var k,as,t,at,au,Q,av,l,aw,n,ax,o,ay,R,az,u int32
var aA,S,aB,T,aC,aD,v,aE,aF,aG,aH,w,aI,aJ,aK,U int32
var V,W,X,Y,Z,aa,ab,p,q,ac,ad,ae,af,aL,aM,ag int32
var ah,aN,g,ai,aO,x,aP,aQ,aj,aR,ak,aS,aT,al,aU,aV int32
var y,aW,aX,aY int32
z=l2<<2
am= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(z+am))
an= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(an+z))
ao= *_i32(a,uint32(l1))
C=ao+l2<<3
D= *_i32(a,uint32(C)+4)
E= *_i32(a,uint32(C))
F= *_i32(a,uint32(l3)+4)
G= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l0)+324)
h= *_i32(a,uint32(l0)+452)
H= *_i32(a,uint32(h)+52)
I= *_i32(a,uint32(h)+48)
J= *_i32(a,uint32(h)+44)
K= *_i32(a,uint32(h)+40)
L= *_i32(a,uint32(l0)+112)
N=int32(uint32(L)>>1)
if N!=0{b=F
c=G
i=E
j=D
r=A
s=B
O=N
for{ap=int32(*_i16(a,uint32(s)))
aq=int32(*_i16(a,uint32(r)))
d=2
P=aq<<(uint(d)%32)
ar= *_i32(a,uint32(K+P))
e=1
k=f+ar<<(uint(e)%32)
as=int32(*_i16(a,uint32(i)))
t=as<<(uint(e)%32)
at=int32(*_u16(a,uint32(k+t)))
*_u16(a,uint32(c))=uint16(at)
au= *_i32(a,uint32(P+I))
Q=ap<<(uint(d)%32)
av= *_i32(a,uint32(H+Q))
l=f+(au+av)>>16<<(uint(e)%32)
aw=int32(*_u16(a,uint32(l+t)))
*_u16(a,uint32(c+d))=uint16(aw)
n=4
ax= *_i32(a,uint32(Q+J))
o=f+ax<<(uint(e)%32)
ay=int32(*_u16(a,uint32(o+t)))
*_u16(a,uint32(c+n))=uint16(ay)
R=6
az=int32(*_i16(a,uint32(i+d)))
u=az<<(uint(e)%32)
aA=int32(*_u16(a,uint32(k+u)))
*_u16(a,uint32(c+R))=uint16(aA)
S=8
aB=int32(*_u16(a,uint32(l+u)))
*_u16(a,uint32(c+S))=uint16(aB)
T=10
aC=int32(*_u16(a,uint32(u+o)))
*_u16(a,uint32(c+T))=uint16(aC)
aD=int32(*_i16(a,uint32(j)))
v=aD<<(uint(e)%32)
aE=int32(*_u16(a,uint32(k+v)))
*_u16(a,uint32(b))=uint16(aE)
aF=int32(*_u16(a,uint32(l+v)))
*_u16(a,uint32(b+d))=uint16(aF)
aG=int32(*_u16(a,uint32(v+o)))
*_u16(a,uint32(b+n))=uint16(aG)
aH=int32(*_i16(a,uint32(j+d)))
w=aH<<(uint(e)%32)
aI=int32(*_u16(a,uint32(k+w)))
*_u16(a,uint32(b+R))=uint16(aI)
aJ=int32(*_u16(a,uint32(l+w)))
*_u16(a,uint32(b+S))=uint16(aJ)
aK=int32(*_u16(a,uint32(w+o)))
*_u16(a,uint32(b+T))=uint16(aK)
U=j+n
V=12
W=c+V
X=i+n
Y=b+V
Z=r+d
aa=s+d
ab=O-e
if ab!=0{b=Y
c=W
i=X
j=U
r=Z
s=aa
O=ab
continue
}
break
break
}
p=Y
q=W
ac=X
ad=U
ae=Z
af=aa
}else{p=F
q=G
ac=E
ad=D
ae=A
af=B
}
if L&1!=0{aL=int32(*_i16(a,uint32(af)))
aM=int32(*_i16(a,uint32(ae)))
ag=2
ah=aM<<(uint(ag)%32)
aN= *_i32(a,uint32(K+ah))
g=1
ai=f+aN<<(uint(g)%32)
aO=int32(*_i16(a,uint32(ac)))
x=aO<<(uint(g)%32)
aP=int32(*_u16(a,uint32(ai+x)))
*_u16(a,uint32(q))=uint16(aP)
aQ= *_i32(a,uint32(ah+I))
aj=aL<<(uint(ag)%32)
aR= *_i32(a,uint32(H+aj))
ak=f+(aQ+aR)>>16<<(uint(g)%32)
aS=int32(*_u16(a,uint32(ak+x)))
*_u16(a,uint32(q)+2)=uint16(aS)
aT= *_i32(a,uint32(aj+J))
al=f+aT<<(uint(g)%32)
aU=int32(*_u16(a,uint32(al+x)))
*_u16(a,uint32(q)+4)=uint16(aU)
aV=int32(*_i16(a,uint32(ad)))
y=aV<<(uint(g)%32)
aW=int32(*_u16(a,uint32(ai+y)))
*_u16(a,uint32(p))=uint16(aW)
aX=int32(*_u16(a,uint32(y+ak)))
*_u16(a,uint32(p)+2)=uint16(aX)
aY=int32(*_u16(a,uint32(al+y)))
*_u16(a,uint32(p)+4)=uint16(aY)
}else{}
return
}
func Fn30626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ad,k,ae,af,b,l,d,w,e,ag,x,ah,y,ai,aj,o int32
var z,j,A,B,ak,al,p,am,C,an,q,ao,ap,r,D,E int32
var F,aq,ar,G,H,I,J,K,L,N,O,f,c,s,as,g int32
var t,P,u,Q,v,n,R,at,S,T,U,au,V,W,h,i int32
var av,aw,X,Y,ax,ay,Z,aa,az,aA,ab,ac int32
ad=m.G0
k=ad-144
m.G0=k
ae= *_i32(a,uint32(l0)+324)
af= *_i32(a,uint32(l1)+80)
b=l2
l=0
for{d=l+k
w=96
e=l+af
ag= *_i32(a,uint32(e+128))
x= -64
ah=int32(*_i16(a,uint32(b-x)))
y=ag*ah
ai=int32(*_i16(a,uint32(b)))
aj= *_i32(a,uint32(e))
o=13
z=ai*aj<<(uint(o)%32)|1024
j=11
A=(y*-11586+z)>>(uint(j)%32)
B=32
ak= *_i32(a,uint32(e+B))
al=int32(*_i16(a,uint32(b+16)))
p=ak*al
am= *_i32(a,uint32(e+w))
C=48
an=int32(*_i16(a,uint32(b+C)))
q=am*an
ao= *_i32(a,uint32(e+160))
ap=int32(*_i16(a,uint32(b+80)))
r=ao*ap
D=2
E=(p-(q+r))<<(uint(D)%32)
*_i32(a,uint32(d+w))=A-E
F=24
*_i32(a,uint32(d+F))=A+E
aq=int32(*_i16(a,uint32(b+B)))
ar= *_i32(a,uint32(e-x))
G=aq*ar*10033
H=y*5793+z
I=G+H
J=(p+r)*2998
K=J+(p+q)<<(uint(o)%32)
*_i32(a,uint32(d+120))=(I-K)>>(uint(j)%32)
*_i32(a,uint32(d))=(K+I)>>(uint(j)%32)
L=H-G
N=J+(r-q)<<(uint(o)%32)
*_i32(a,uint32(d+72))=(L-N)>>(uint(j)%32)
*_i32(a,uint32(d+C))=(L+N)>>(uint(j)%32)
O=l+4
if O!=F{b=b+D
l=O
continue
}
break
break
}
f=ae+128
c=k
s=0
for{as= *_i32(a,uint32(l3+s))
g=as+l4
t= *_i32(a,uint32(c+20))
P=4
u= *_i32(a,uint32(c+P))
Q=(t+u)*2998
v= *_i32(a,uint32(c+12))
n=13
R=Q+(v+u)<<(uint(n)%32)
at= *_i32(a,uint32(c))
S=at<<(uint(n)%32)+131072
T= *_i32(a,uint32(c+16))
U=S+T*5793
au= *_i32(a,uint32(c+8))
V=au*10033
W=U+V
h=18
i=1023
av=int32(*_u8(a,uint32(f+int32(uint32(R+W)>>(uint(h)%32))&i)))
*_u8(a,uint32(g))=uint8(av)
aw=int32(*_u8(a,uint32(f+int32(uint32(W-R)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+5)=uint8(aw)
X=(u-(t+v))<<(uint(n)%32)
Y=T*-11586+S
ax=int32(*_u8(a,uint32(f+int32(uint32(X+Y)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+1)=uint8(ax)
ay=int32(*_u8(a,uint32(f+int32(uint32(Y-X)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+4)=uint8(ay)
Z=Q+(t-v)<<(uint(n)%32)
aa=U-V
az=int32(*_u8(a,uint32(f+int32(uint32(Z+aa)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+2)=uint8(az)
aA=int32(*_u8(a,uint32(f+int32(uint32(aa-Z)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+3)=uint8(aA)
ab=24
ac=s+P
if ac!=ab{c=c+ab
s=ac
continue
}
break
break
}
m.G0=k+144
return
}
func Fn30641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var W,X,Y,Z,v,f,i,l,aa,n,b,c,ab,j,o,ac int32
var w,ad,p,ae,q,x,af,ag,y,g,z,r,s,A,ah,ai int32
var B,aj,ak,C,al,am,D,E,h,F,G,an,ao,H,ap,aq int32
var I,ar,as,J,K,L,d,e,at,au,k,av,aw,t,N,O int32
var P,Q,R,ax,ay,az,aA,u,S,T,U,V,aB,aC,aD int32
W= *_i32(a,uint32(l0)+324)
X= *_i32(a,uint32(l0)+420)
Y= *_i32(a,uint32(X)+124)
if Y==8{Z= *_i32(a,uint32(l0)+212)
if Z==12{v=16
}else{v=1
}
f=v
}else{f=1
}
i=1
l=l4<<(uint(i)%32)
aa= *_i32(a,uint32(l3))
n=l+aa
b=W+4096
c= *_i32(a,uint32(l1)+80)
ab= *_i32(a,uint32(c)+32)
j=10033
o=f*j
ac=int32(*_i16(a,uint32(l2)+16))
w=ab*(o*ac)
ad= *_i32(a,uint32(c))
p=f<<13
ae=int32(*_i16(a,uint32(l2)))
q=2048
x=ad*(p*ae)|q
af= *_i32(a,uint32(c)+64)
ag=int32(*_i16(a,uint32(l2)+32))
y=af*(f*ag)
g=5793
z=x+y*g
r= -8192
s=65536
A=(w+z)<<(uint(i)%32)&r+s
ah= *_i32(a,uint32(c)+40)
ai=int32(*_i16(a,uint32(l2)+20))
B=ah*(o*ai)
aj= *_i32(a,uint32(c)+8)
ak=int32(*_i16(a,uint32(l2)+4))
C=aj*(p*ak)|q
al= *_i32(a,uint32(c)+72)
am=int32(*_i16(a,uint32(l2)+36))
D=al*(f*am)
E=C+D*g
h=12
F=(B+E)>>(uint(h)%32)
G=A+F*g
an= *_i32(a,uint32(c)+36)
ao=int32(*_i16(a,uint32(l2)+18))
H=an*(o*ao)
ap= *_i32(a,uint32(c)+68)
aq=int32(*_i16(a,uint32(l2)+34))
I=ap*(f*aq)
ar= *_i32(a,uint32(c)+4)
as=int32(*_i16(a,uint32(l2)+2))
J=ar*(p*as)|q
K=I*g+J
L=(H+K)>>(uint(h)%32)*j
d=16
e=32766
at=int32(*_u16(a,uint32(b+int32(uint32(G+L)>>(uint(d)%32))&e)))
*_u16(a,uint32(n))=uint16(at)
au=int32(*_u16(a,uint32(b+int32(uint32(G-L)>>(uint(d)%32))&e)))
*_u16(a,uint32(n)+4)=uint16(au)
k=2147472062
av=int32(*_u16(a,uint32(b+int32(uint32(F*k+A)>>(uint(d)%32))&e)))
*_u16(a,uint32(n)+2)=uint16(av)
aw= *_i32(a,uint32(l3)+4)
t=aw+l
N=(y*k+x)<<(uint(i)%32)&r+s
O= -11586
P=(D*O+C)>>(uint(h)%32)
Q=N+P*g
R=(I*O+J)>>(uint(h)%32)*j
ax=int32(*_u16(a,uint32(b+int32(uint32(Q+R)>>(uint(d)%32))&e)))
*_u16(a,uint32(t))=uint16(ax)
ay=int32(*_u16(a,uint32(b+int32(uint32(Q-R)>>(uint(d)%32))&e)))
*_u16(a,uint32(t)+4)=uint16(ay)
az=int32(*_u16(a,uint32(b+int32(uint32(P*k+N)>>(uint(d)%32))&e)))
*_u16(a,uint32(t)+2)=uint16(az)
aA= *_i32(a,uint32(l3)+8)
u=aA+l
S=(z-w)<<(uint(i)%32)&r+s
T=(E-B)>>(uint(h)%32)
U=S+T*g
V=(K-H)>>(uint(h)%32)*j
aB=int32(*_u16(a,uint32(b+int32(uint32(U+V)>>(uint(d)%32))&e)))
*_u16(a,uint32(u))=uint16(aB)
aC=int32(*_u16(a,uint32(b+int32(uint32(U-V)>>(uint(d)%32))&e)))
*_u16(a,uint32(u)+4)=uint16(aC)
aD=int32(*_u16(a,uint32(b+int32(uint32(T*k+S)>>(uint(d)%32))&e)))
*_u16(a,uint32(u)+2)=uint16(aD)
return
}
func Fn31250(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Z,f,i,aa,z,ab,A,B,C,j,ac,ad,D,ae,af,g int32
var E,b,F,c,ag,ah,ai,k,l,G,H,aj,I,n,J,K int32
var o,p,q,h,ak,al,am,L,an,r,s,N,O,ao,P,t int32
var Q,R,u,v,w,d,ap,aq,ar,S,x,y,T,U,as,V int32
var e,W,X,Y int32
Z=m.G0
f=Z-16
m.G0=f
i= *_i32(a,uint32(l0)+32)
aa= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l0)+24)
if z!=0{goto d
}
ab= *_i32(a,uint32(l0)+12)
A=ab
e:B= *_i32(a,uint32(A)+40)
C= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(f)+12)=0
j=i+1
if uint32(j)<=uint32(C){goto f
}
*_i32(a,uint32(l0)+44)=l1
ad= *_i32(a,uint32(l0)+40)
D=Fn30786(m,l1,4,C,j,ad,f+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto g
}
*_i32(a,uint32(l0)+40)=D
af= *_i32(a,uint32(f)+12)
if af!=0{goto h
}
*_i32(a,uint32(l0)+36)=j
g=D
i:if i!=0{goto j
}
X=g
k: *_i32(a,uint32(X))=0
Y=g
l:m.G0=f+16
return Y
d:A=z
goto e
h:Y=0
goto l
f:ac= *_i32(a,uint32(l0)+40)
g=ac
goto i
g:return 0
j:if B==15{goto m
}
E=5
n:b=aa+10
F=i
c=g
o:ag=int32(*_u8(a,uint32(b)))
ah=int32(*_u8(a,uint32(b)+1))
ai=int32(*_u8(a,uint32(b)+2))
k= *_i32(a,uint32(b)+7)
l= *_i32(a,uint32(b)+3)
G=8
H=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(l,G)
if H==0{goto b
}
aj= *_i32(a,uint32(l0)+16)
I=aj+H
n= *_i32(a,uint32(I))
J=8
K=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(n,J)
if K==0{goto b
}
o=K
p=0
p:q=int32(uint32(o+p)>>1)
h=I+q<<2
ak=int32(*_u8(a,uint32(h)+5))
al=int32(*_u8(a,uint32(h)+4))
am=int32(*_u8(a,uint32(h)+6))
L=ak<<8|al<<16|am
if uint32(l2)<uint32(L){goto q
}
an=int32(*_u8(a,uint32(h)+7))
if uint32(l2)<=uint32(L+an){goto c
}
r=o
s=q+1
r:if uint32(s)<uint32(r){o=r
p=s
goto p
}
b:N=8
O=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(k,N)
if O==0{e=c
goto a
}
ao= *_i32(a,uint32(l0)+16)
P=ao+O
t= *_i32(a,uint32(P))
Q=8
R=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(Q)%32))^base.I32_rotr(t,Q)
if R==0{e=c
goto a
}
u=R
v=0
s:w=int32(uint32(u+v)>>1)
d=P+w*E
ap=int32(*_u8(a,uint32(d)+5))
aq=int32(*_u8(a,uint32(d)+4))
ar=int32(*_u8(a,uint32(d)+6))
S=ap<<8|aq<<16|ar
if uint32(l2)<uint32(S){goto t
}
if uint32(l2)<=uint32(S){goto u
}
x=u
y=w+1
v:if uint32(y)<uint32(x){u=x
v=y
goto s
}
e=c
a:W=F-1
if W!=0{b=b+11
F=W
c=e
goto o
}
X=e
goto k
m:E=6
goto n
c: *_i32(a,uint32(c))=ah<<8|ag<<16|ai
e=c+4
goto a
q:r=q
s=p
goto r
u:T=int32(*_u8(a,uint32(d)+8))
U=int32(*_u8(a,uint32(d)+7))
if B==15{goto w
}
V=U<<8|T
x:if V==0{e=c
goto a
}
goto c
t:x=w
y=v
goto v
w:as=int32(*_u8(a,uint32(d)+9))
V=as|(T<<8|U<<16)
goto x
}
func Fn31365(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var t,h,u,i,v,a,ac,p,w,x,q,y,z,j,k,e int32
var A,B,C,D,E,F,l,G,H,I,n,ad,f,ae,r,J int32
var o,s,K,L,N,O,P,Q,R,g,S,T,U,V,W,c int32
var X,Y,b,Z,aa,ab int32
_,_=ad,ae
t=0
h= *(*int32)(unsafe.Add(d,uint32(l0)+2752))
if h&4!=0{goto f
}
ab=l2
g:return ab
f:u= *(*int32)(unsafe.Add(d,uint32(l0)+2756))
i=u+l1*452+48
v=l2>>31
a=l2^v-v
if l1!=0{goto h
}
if h&1!=0{goto b
}
i:ac= *(*int32)(unsafe.Add(d,uint32(i)+8))
if ac==0{goto c
}
p= *(*int32)(unsafe.Add(d,uint32(i)+16))
if 78<uint32(a-p+39){goto c
}
w=48
if p<=w{goto j
}
x=p
k:b=x
a:Z=0
if l2<Z{goto l
}
aa=b
m:ab=aa
goto g
b:j= *(*int32)(unsafe.Add(d,uint32(i)+8))
if j!=0{goto n
}
T=(a+32)&2147483584
U=a
o:if a<T|48{goto p
}
V=a
q:c=V
r:if l1!=0{goto s
}
if h&8!=0{goto t
}
if c<=47{goto u
}
if uint32(c)<=127{goto v
}
b=(c+32)&2147483584
goto a
h:if h&2==0{goto i
}
goto b
c:if uint32(a)<=53{goto w
}
if 191<uint32(a){b=a
goto a
}
q=a&63
if uint32(q)<10{b=a
goto a
}
y=a&192
if uint32(q)<=21{goto x
}
if uint32(q-42)<12{goto y
}
z=a
z:b=z
goto a
j:x=w
goto k
w:b=int32(uint32(54-a)>>1)+a
goto a
x:b=y|10
goto a
y:z=y|54
goto z
A:if S-48<a{goto B
}
W=a
C:c=W
goto r
d:S=(g+32)& -64
if a<g{goto A
}
T=S
U=g
goto o
e:O= *(*int32)(unsafe.Add(d,uint32(i+N*12)+16))
P=a-O
Q=P>>31
if uint32(P^Q-Q)<uint32(K){goto D
}
R=L
E:g=R
goto d
F:k=l1*452+u+76
e=98
A=a
B=t
G:C= *(*int32)(unsafe.Add(d,uint32(k)))
D=a-C
E=31
F=D>>(uint(E)%32)
l=D^F-F
G= *(*int32)(unsafe.Add(d,uint32(k-12)))
H=a-G
I=H>>(uint(E)%32)
n=H^I-I
ad=base.B2i32(uint32(n)<uint32(e))
if uint32(n)<uint32(e){goto H
}
f=e
I:ae=base.B2i32(uint32(l)<uint32(f))
if uint32(l)<uint32(f){goto J
}
r=f
K:if uint32(n)<uint32(e){goto L
}
J=A
M:if uint32(l)<uint32(f){goto N
}
o=J
O:s=B+2
if j&-2!=s{k=k+24
e=r
A=o
B=s
goto G
}
if j&1==0{g=o
goto d
}
K=r
L=o
N=s
goto e
n:if j!=1{goto F
}
K=98
L=a
N=t
goto e
H:f=n
goto I
J:r=l
goto K
L:J=G
goto M
N:o=C
goto O
D:R=O
goto E
p:V=U
goto q
B:W=g
goto C
s:X=64
if c<X{b=X
goto a
}
b=(c+16)&2147483584
goto a
t:Y=64
if c<Y{b=Y
goto a
}
b=(c+32)&2147483584
goto a
u:b=c>>1+32
goto a
v:b=(c+22)&192
goto a
l:aa=Z-b
goto m
}
func Fn31376(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var al,o,p,C,c,D,i,am,an,ao,ap,E,F,G,g,H int32
var q,aq,d,b,j,ar,I,as,r,J,e,s,K,L,f,N int32
var O,P,at,k,Q,au,R,av,S,aw,t,T,U,V,W,X int32
var Y,l,Z,aa,ax,ab,ac,ad,u,v,ay,ae,az,w,x,y int32
var af,ag,h,n,ah,ai,aA,aj,aB,aC,z,A,ak,B int32
var aD,aE,aF int64
al= *_i32(a,uint32(l0))
switch al{case 0:B=1
goto a
case 1:goto e
default:}
o= -1
p=l1
C=1
f:c=p
D=o
g:i=c+12
am= *_i32(a,uint32(i))
an= *_i32(a,uint32(c))
if am<an{goto h
}
i:F=1
G=C+F
g= *_i32(a,uint32(l0))
if uint32(G)<uint32(g){o=o-F
p=p+12
C=G
goto f
}
if uint32(g)<2{goto j
}
H=1
q=g-H
aq= *_i32(a,uint32(l1))
d=H
b=0
j=aq
k:ar= *_i32(a,uint32(l1+d*12))
I=ar-j
as=base.B2i32(d==q)
if d==q{goto b
}
if l2<I{goto b
}
w=b
x=d
y=j
c:af=x+1
if uint32(af)<uint32(g){d=af
b=w
j=y
goto k
}
ag=1
h=l1+12
n=ag
ah=ag
ai=g
l:aA= *_i32(a,uint32(h))
if aA!=0{goto m
}
z=n
A=ai
n:ak=ah+1
if uint32(ak)<uint32(A){h=h+12
n=z
ah=ak
ai=A
goto l
}
B=z
a: *_i32(a,uint32(l0))=B
e:return
h:aD= *_i64(a,uint32(c))
aE= *_i64(a,uint32(i))
*_i64(a,uint32(c))=aE
ao= *_i32(a,uint32(c)+8)
ap= *_i32(a,uint32(c+20))
*_i32(a,uint32(c)+8)=ap
*_i32(a,uint32(i)+8)=ao
*_i64(a,uint32(i))=aD
E=D+1
if E!=0{c=c-12
D=E
goto g
}
goto i
j:B=1
goto a
b:r=0
J=as&base.B2i32(I<=l2)
e=d+J
if uint32(e)<=uint32(b){u=r
v=b
goto d
}
s=d+J-b
K=3
L=s&K
if uint32(K)<=uint32(s-1){goto o
}
W=r
X=b
p:Y=12
l=l1+X*Y
Z=W
aa=L*Y
q:ax= *_i32(a,uint32(l))
*_i32(a,uint32(l))=0
ab=12
ac=Z+ax
ad=aa-ab
if ad!=0{l=l+ab
Z=ac
aa=ad
goto q
}
u=ac
v=e
d:ay=base.I32_div_s(u,v)
*_i32(a,uint32(l1+b*12))=ay
if uint32(q)<=uint32(e){w=b
x=e
y=j
goto c
}
ae=e+1
az= *_i32(a,uint32(l1+ae*12))
w=ae
x=e
y=az
goto c
o:f=l1+b*12
N=r
O=s& -4
P=b
r:at= *_i32(a,uint32(f))
k=0
*_i32(a,uint32(f))=k
Q=f+12
au= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=k
R=f+24
av= *_i32(a,uint32(R))
*_i32(a,uint32(R))=k
S=f+36
aw= *_i32(a,uint32(S))
*_i32(a,uint32(S))=k
t=aw+(av+(au+(N+at)))
T=4
U=P+T
V=O-T
if V!=0{f=f+48
N=t
O=V
P=U
goto r
}
if L==0{u=t
v=e
goto d
}
W=t
X=U
goto p
m:aj=l1+n*12
aB= *_i32(a,uint32(h)+8)
*_i32(a,uint32(aj)+8)=aB
aF= *_i64(a,uint32(h))
*_i64(a,uint32(aj))=aF
aC= *_i32(a,uint32(l0))
z=n+1
A=aC
goto n
}
func Fn31437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bT,c,aG,ap,bU,u,aq,aH,aI,bV,aJ,aK,bW,aL,ar,aM int32
var aN,U,aO,as,at,V,b,g,W,E,bX,bY,bZ,F,X,d int32
var b0,b1,Y,aP,q,v,e,f,aQ,G,aR,w,Z,r,h,b2 int32
var b3,b4,b5,aS,aT,aU,aV,H,aW,aa,aX,aY,au,l,b6,b7 int32
var aZ,av,b8,I,ab,aw,b9,ca,ax,cb,cc,cd,a0,a1,a2,a3 int32
var J,ac,a4,a5,a6,ay,n,ce,cf,x,a7,a8,a9,y,s,z int32
var A,ad,ba,bb,cg,ch,ae,bc,ci,cj,bd,af,be,bf,ck,cl int32
var ag,cm,cn,bg,i,j,B,C,co,cp,cq,bh,bi,bj,bk,K int32
var ah,bl,bm,bn,az,o,cr,cs,L,ct,N,aA,bo,cu,cv,O int32
var cw,cx,cy,bp,bq,br,bs,P,ai,bt,bu,bv,aB,p,cz,cA int32
var D,t,aj,ak,bw,bx,cB,cC,by,cD,Q,R,al,bz,am,bA int32
var bB,bC,bD,bE,bF,bG,an,bH,bI,bJ,bK,bL,bM,ao,bN,cE int32
var cF,cG int32
var bO,bP,bQ,cH,aC,cI,aD,aE,bR,k,S,bS,aF,T int64
bT=m.G0
c=bT-400
m.G0=c
aG= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(c)+24)=aG
ap= *_i32(a,uint32(l3)+44)
*_i32(a,uint32(c)+28)=ap
bU= *_i32(a,uint32(l2))
u=2
aq=bU<<(uint(u)%32)
*_i32(a,uint32(c))=aq
aH= *_i32(a,uint32(l2)+4)
aI=aH<<(uint(u)%32)
*_i32(a,uint32(c)+4)=aI
bV= *_i32(a,uint32(l1))
aJ=bV<<(uint(u)%32)
*_i32(a,uint32(c)+8)=aJ
aK= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+12)=aK<<(uint(u)%32)
bW= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+16)=bW<<(uint(u)%32)
aL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+20)=aL<<(uint(u)%32)
ar=6
aM=aL>>(uint(ar)%32)
aN=aH>>(uint(ar)%32)
U= *_i32(a,uint32(l3)+12)
aO=aK>>(uint(ar)%32)
if base.B2i32(U<=aN)&base.B2i32(U<=aO)==0{goto s
}
as=ap>>8
if aM<U{at=as
goto i
}
if U<=as{goto j
}
at=as
i:V= *_i32(a,uint32(l3)+4)
if V<=aN{goto c
}
if V<=aO{goto c
}
if V<=aM{goto c
}
if at<V{goto j
}
c:b=c
g=aq
W=aJ
E=aG
t:if uint32(E+W*-3+g<<1-129)<=4294967038{goto u
}
F= *_i32(a,uint32(b)+28)
X= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(b)+4)
if uint32(F+(X*-3+d<<1)-129)<4294967039{Q=F
R=X
al=d
goto b
}
b0= *_i32(a,uint32(b)+16)
if uint32(E<<1+g+b0*-3-129)<4294967039{Q=F
R=X
al=d
goto b
}
b1= *_i32(a,uint32(b)+20)
if uint32(d+F<<1+b1*-3-129)<4294967039{Q=F
R=X
al=d
goto b
}
bO=0
Y= *_i32(a,uint32(l3)+44)
aP=8
q=Y>>(uint(aP)%32)
v= *_i32(a,uint32(l3)+12)
e=d>>(uint(aP)%32)
if base.B2i32(v<=q)&base.B2i32(v<=e)!=0{goto a
}
f= *_i32(a,uint32(l3)+4)
if base.B2i32(q<f)&base.B2i32(e<f)!=0{goto a
}
aQ=255
G=Y&aQ
aR=8
w=g>>(uint(aR)%32)
Z= *_i32(a,uint32(l3)+40)
r=Z&aQ
h=Z>>(uint(aR)%32)
if q!=e{goto k
}
if h!=w{goto k
}
b2= *_i32(a,uint32(l3)+28)
t=b2
aj=G
ak=r
d:bw=255
bx=d&bw-aj
cB= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=bx+cB
cC= *_i32(a,uint32(t)+8)
*_i32(a,uint32(t)+8)=cC+(ak+g&bw)*bx
a: *_i32(a,uint32(l3)+44)=d
*_i32(a,uint32(l3)+40)=g
if b==c{goto l
}
by=b-24
cD= *_i32(a,uint32(by))
ao=by
bN=cD
v:cE= *_i32(a,uint32(ao)+24)
cF= *_i32(a,uint32(ao)+8)
b=ao
g=bN
W=cF
E=cE
goto t
l:cG= *_i32(a,uint32(l3)+16)
m.G0=c+400
return cG
j: *_i32(a,uint32(l3)+44)=aI
*_i32(a,uint32(l3)+40)=aq
goto l
s:at=ap>>8
goto i
b: *_i32(a,uint32(b)+48)=E
*_i32(a,uint32(b)+52)=Q
bz=g+W
am=1
*_i32(a,uint32(b)+8)=bz>>(uint(am)%32)
bA=R+al
*_i32(a,uint32(b)+12)=bA>>(uint(am)%32)
bB= *_i32(a,uint32(b)+16)
bC=bB+E
*_i32(a,uint32(b)+40)=bC>>(uint(am)%32)
bD= *_i32(a,uint32(b)+20)
bE=bD+Q
*_i32(a,uint32(b)+44)=bE>>(uint(am)%32)
bF=W+bB
bG=bF+bz
an=2
*_i32(a,uint32(b)+16)=bG>>(uint(an)%32)
bH=bF+bC
*_i32(a,uint32(b)+32)=bH>>(uint(an)%32)
bI=R+bD
bJ=bI+bA
*_i32(a,uint32(b)+20)=bJ>>(uint(an)%32)
bK=bE+bI
*_i32(a,uint32(b)+36)=bK>>(uint(an)%32)
bL=3
bM=(bG+bH)>>(uint(bL)%32)
*_i32(a,uint32(b)+24)=bM
*_i32(a,uint32(b)+28)=(bJ+bK)>>(uint(bL)%32)
ao=b+24
bN=bM
goto v
u:bX= *_i32(a,uint32(b)+12)
bY= *_i32(a,uint32(b)+4)
bZ= *_i32(a,uint32(b)+28)
Q=bZ
R=bX
al=bY
goto b
k:if d==Y{goto w
}
av=d-Y
if g==Z{goto x
}
bP=base.I64_extend_i32_s(av)
a8=g-Z
bQ=base.I64_extend_i32_s(a8)
if h!=w{goto y
}
aC=bO
z:if q!=e{goto A
}
aD=bO
B:a9=8
aE=base.I64_extend_i32_s(av<<(uint(a9)%32))
bR=base.I64_extend_i32_s(a8<<(uint(a9)%32))
y=q
s=G
z=h
k=bQ*base.I64_extend_i32_u(G)-bP*base.I64_extend_i32_u(r)
A=r
m:S=k-bR
if 0<k{goto n
}
if S<=0{goto n
}
ad= *_i32(a,uint32(l3)+28)
ba=base.I32_wrap_i64(int64(uint64(k*aC)>>32))
bb=ba-s
cg= *_i32(a,uint32(ad)+4)
*_i32(a,uint32(ad)+4)=bb+cg
ch= *_i32(a,uint32(ad)+8)
*_i32(a,uint32(ad)+8)=ch+bb*A
i=y
j=z-1
T=k-aE
B=256
C=ba
e:if i<f{goto o
}
if v<=i{goto o
}
co= *_i32(a,uint32(l3)+8)
if j<co{goto C
}
o:cp= *_i32(a,uint32(l3)+24)
L=cp
f: *_i32(a,uint32(l3)+28)=L
if j!=w{y=i
s=C
z=j
k=T
A=B
goto m
}
if i!=e{y=i
s=C
z=j
k=T
A=B
goto m
}
t=L
aj=C
ak=B
goto d
w:if e<f{goto p
}
if v<=e{goto p
}
b3= *_i32(a,uint32(l3)+8)
if w<b3{goto D
}
p:b4= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(l3)+28)=b4
goto a
D:b5= *_i32(a,uint32(l3)+36)
aS=b5+(e-f)<<2
aT= *_i32(a,uint32(aS))
aU= *_i32(a,uint32(aT))
aV= *_i32(a,uint32(l3))
if w<aV{goto E
}
H=w
F:if aU<=H{goto G
}
au=aS
H:l= *_i32(a,uint32(l3)+32)
b6= *_i32(a,uint32(l3)+24)
if l==b6{goto I
}
*_i32(a,uint32(l3)+32)=l+16
b7= *_i32(a,uint32(au))
*_i32(a,uint32(l)+12)=b7
*_i32(a,uint32(l))=H
*_i64(a,uint32(l)+4)=0
*_i32(a,uint32(au))=l
aZ=l
J: *_i32(a,uint32(l3)+28)=aZ
goto a
E:H=aV-1
goto F
G:aW=aU
aa=aT
K:if aW==H{aZ=aa
goto J
}
aX= *_i32(a,uint32(aa)+12)
aY= *_i32(a,uint32(aX))
if aY<=H{aW=aY
aa=aX
goto K
}
au=aa+12
goto H
I: *_i32(a,uint32(l3)+16)=98
*_i32(a,uint32(l3)+28)=l
goto a
L:ct= *_i32(a,uint32(l3)+28)
N=ct
aA=256-G
bo=q
M:cu= *_i32(a,uint32(N)+4)
*_i32(a,uint32(N)+4)=cu+aA
cv= *_i32(a,uint32(N)+8)
*_i32(a,uint32(N)+8)=cv+aA*(r<<1)
O=bo+1
if O<f{goto q
}
if v<=O{goto q
}
cw= *_i32(a,uint32(l3)+8)
if h<cw{goto N
}
q:cx= *_i32(a,uint32(l3)+24)
D=cx
g: *_i32(a,uint32(l3)+28)=D
if O!=e{N=D
aA=256
bo=O
goto M
}
t=D
aj=0
ak=r
goto d
x:if 0<av{goto L
}
b8= *_i32(a,uint32(l3)+28)
I=b8
ab=q
aw=G
O:b9= *_i32(a,uint32(I)+4)
*_i32(a,uint32(I)+4)=b9-aw
ca= *_i32(a,uint32(I)+8)
*_i32(a,uint32(I)+8)=ca+aw*(0-r<<1)
ax=ab-1
if ab<=f{goto r
}
if v<ab{goto r
}
cb= *_i32(a,uint32(l3)+8)
if h<cb{goto P
}
r:cc= *_i32(a,uint32(l3)+24)
x=cc
h: *_i32(a,uint32(l3)+28)=x
a7=256
if ax!=e{I=x
ab=ax
aw=a7
goto O
}
t=x
aj=a7
ak=r
goto d
P:cd= *_i32(a,uint32(l3)+36)
a0=cd+(ax-f)<<2
a1= *_i32(a,uint32(a0))
a2= *_i32(a,uint32(a1))
a3= *_i32(a,uint32(l3))
if h<a3{goto Q
}
J=h
R:if a2<=J{goto S
}
ay=a0
T:n= *_i32(a,uint32(l3)+32)
ce= *_i32(a,uint32(l3)+24)
if n==ce{goto U
}
*_i32(a,uint32(l3)+32)=n+16
cf= *_i32(a,uint32(ay))
*_i32(a,uint32(n)+12)=cf
*_i32(a,uint32(n))=J
*_i64(a,uint32(n)+4)=0
*_i32(a,uint32(ay))=n
x=n
goto h
Q:J=a3-1
goto R
S:ac=a1
a4=a2
V:if J==a4{x=ac
goto h
}
a5= *_i32(a,uint32(ac)+12)
a6= *_i32(a,uint32(a5))
if a6<=J{ac=a5
a4=a6
goto V
}
ay=ac+12
goto T
U: *_i32(a,uint32(l3)+16)=98
x=n
goto h
y:cH=base.I64_div_s(int64(4294967295),bQ)
aC=cH
goto z
A:cI=base.I64_div_s(int64(4294967295),bP)
aD=cI
goto B
n:bS=S+aE
if 0<S{goto W
}
if!(bS<=0){ae= *_i32(a,uint32(l3)+28)
bc=256-s
ci= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(ae)+4)=bc+ci
cj= *_i32(a,uint32(ae)+8)
bd=base.I32_wrap_i64(int64(uint64(0-S*aD)>>32))
*_i32(a,uint32(ae)+8)=cj+(A+bd)*bc
i=y+1
j=z
T=S
B=bd
C=0
goto e
}
W:aF=k+aE
if aF<0{goto X
}
if!(0<bS){af= *_i32(a,uint32(l3)+28)
be=base.I32_wrap_i64(int64(uint64(aF*aC)>>32))
bf=be-s
ck= *_i32(a,uint32(af)+4)
*_i32(a,uint32(af)+4)=bf+ck
cl= *_i32(a,uint32(af)+8)
*_i32(a,uint32(af)+8)=cl+bf*(A+256)
i=y
j=z+1
T=aF
B=0
C=be
goto e
}
X:ag= *_i32(a,uint32(l3)+28)
cm= *_i32(a,uint32(ag)+4)
*_i32(a,uint32(ag)+4)=cm-s
cn= *_i32(a,uint32(ag)+8)
bg=base.I32_wrap_i64(int64(uint64(0-k*aD)>>32))
*_i32(a,uint32(ag)+8)=cn-(A+bg)*s
i=y-1
j=z
T=k+bR
B=bg
C=256
goto e
C:cq= *_i32(a,uint32(l3)+36)
bh=cq+(i-f)<<2
bi= *_i32(a,uint32(bh))
bj= *_i32(a,uint32(bi))
bk= *_i32(a,uint32(l3))
if j<bk{goto Y
}
K=j
Z:if bj<=K{goto aa
}
az=bh
ab:o= *_i32(a,uint32(l3)+32)
cr= *_i32(a,uint32(l3)+24)
if o==cr{goto ac
}
*_i32(a,uint32(l3)+32)=o+16
cs= *_i32(a,uint32(az))
*_i32(a,uint32(o)+12)=cs
*_i32(a,uint32(o))=K
*_i64(a,uint32(o)+4)=0
*_i32(a,uint32(az))=o
L=o
goto f
Y:K=bk-1
goto Z
aa:ah=bi
bl=bj
ad:if K==bl{L=ah
goto f
}
bm= *_i32(a,uint32(ah)+12)
bn= *_i32(a,uint32(bm))
if bn<=K{ah=bm
bl=bn
goto ad
}
az=ah+12
goto ab
ac: *_i32(a,uint32(l3)+16)=98
L=o
goto f
N:cy= *_i32(a,uint32(l3)+36)
bp=cy+(O-f)<<2
bq= *_i32(a,uint32(bp))
br= *_i32(a,uint32(bq))
bs= *_i32(a,uint32(l3))
if h<bs{goto ae
}
P=h
af:if br<=P{goto ag
}
aB=bp
ah:p= *_i32(a,uint32(l3)+32)
cz= *_i32(a,uint32(l3)+24)
if p==cz{goto ai
}
*_i32(a,uint32(l3)+32)=p+16
cA= *_i32(a,uint32(aB))
*_i32(a,uint32(p)+12)=cA
*_i32(a,uint32(p))=P
*_i64(a,uint32(p)+4)=0
*_i32(a,uint32(aB))=p
D=p
goto g
ae:P=bs-1
goto af
ag:ai=bq
bt=br
aj:if P==bt{D=ai
goto g
}
bu= *_i32(a,uint32(ai)+12)
bv= *_i32(a,uint32(bu))
if bv<=P{ai=bu
bt=bv
goto aj
}
aB=ai+12
goto ah
ai: *_i32(a,uint32(l3)+16)=98
D=p
goto g
}
func Fn33703(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,ab,b,ac,ad,D,E,F,G,ae,i,e,af,f,ag,r int32
var ah,j,ai,H,I,aj,J,ak,al,K,am,g,an,ao,d,c int32
var ap,L,s,t,u,v,N,w,aq,O,ar,as,at,au,x,y int32
var P,Q,k,l,R,S,av,n,aw,z,o,A,T,U,V,p int32
var ax,W,ay,X,az,Y,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,Z,aM,aa,q int32
var B,C int64
_,_=ay,aA
h=0
ab=m.G0
b=ab-320
m.G0=b
ac= *_i32(a,uint32(l2))
if h<ac{q=h
goto b
}
ad= *_i32(a,uint32(l1)+8)
D=int32(*_i16(a,uint32(l1)+4))
if D<0{goto f
}
E=D>>5
g:if 129<=E{goto h
}
*_i32(a,uint32(b)+44)=b+48
F=b+44
G=128
ae= *_i32(a,uint32(l1)+8)
i=int32(*_i16(a,uint32(l1)+4))
if i<0{goto i
}
e=i>>5
j:af= *_i32(a,uint32(l2))
if af<=0{goto k
}
H=e
l:I=H
m:aj= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+8)=aj
J=b+48
ak=0
*_u16(a,uint32(J+I<<1))=uint16(ak)
al= *_i32(a,uint32(l0)+44)
K=Fn35250(m,al,J)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if K!=0{q=K
goto b
}
B=0
*_i64(a,uint32(b)+16)=B
*_i32(a,uint32(b)+12)=25887008
*_i64(a,uint32(b)+24)=B
*_i64(a,uint32(b)+32)=B
*_i32(a,uint32(b)+40)=0
g=b+12
an= *_i32(a,uint32(l0)+40)
ao=m.G0
d=ao-208
m.G0=d
c=Fn35514(m,d+140,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
L= *_i32(a,uint32(c)+8)
s=int32(*_i16(a,uint32(c)+4))
if s<0{goto n
}
t=s>>5
o:if t<=0{l=t
goto d
}
u=0
v=s
N=L
w=h
p:aq= *_i32(a,uint32(c)+16)
if v&2!=0{goto q
}
O=aq
r:ar=int32(*_u16(a,uint32(O+u)))
if ar==47{goto s
}
x=v
y=N
t:P=w+1
Q=base.I32_extend16_s(x)
if Q<0{goto u
}
k=Q>>5
v:if P<k{u=u+2
v=x
N=y
w=P
goto p
}
if k<=128{l=k
goto d
}
*_i32(a,uint32(l2))=5
e:aA=Fn35521(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
m.G0=d+208
aC= *_i32(a,uint32(b)+16)
if aC==25887386{goto w
}
x:aD= *_i32(a,uint32(b)+20)
if aD==25887386{goto y
}
z:aE= *_i32(a,uint32(b)+24)
if aE==25887386{goto A
}
B:aF= *_i32(a,uint32(b)+28)
if aF==25887386{goto C
}
D:aG= *_i32(a,uint32(b)+32)
if aG==25887386{goto E
}
F:aH= *_i32(a,uint32(b)+36)
if aH==25887386{goto G
}
H:aI= *_i32(a,uint32(l0)+44)
aJ= *_i32(a,uint32(b)+40)
if aJ==25887386{goto I
}
J:aK=Fn33705(m,aI,b+16,l1,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Z=0
aM= *_i32(a,uint32(l2))
if aM<=Z{goto K
}
aa=Z
L:q=aa
b:m.G0=b+320
return q
f:E=ad
goto g
h: *_i32(a,uint32(l2))=5
q=h
goto b
i:e=ae
goto j
k:if i&1!=0{goto M
}
f= *_i32(a,uint32(F))
if f!=0{goto N
}
M: *_i32(a,uint32(l2))=1
I=e
goto m
N:if e<=0{j=f
goto c
}
if G<e{j=f
goto c
}
ag= *_i32(a,uint32(l1)+16)
if i&2!=0{goto O
}
r=ag
P:if r==f{j=f
goto c
}
Fn35776(m,f,r,e)
a=m.M
ah= *_i32(a,uint32(F))
j=ah
c:ai=Fn35780(m,j,G,e,l2)
a=m.M
H=ai
goto l
O:r=l1+6
goto P
a:return 0
d:R=0
S=129
av=m.G0
n=av-16
m.G0=n
if d==0{goto Q
}
aw= *_i32(a,uint32(c)+8)
z=int32(*_i16(a,uint32(c)+4))
if z<0{goto R
}
o=z>>5
S:if R<o{goto T
}
A=o
U:T=o-A
if l<T{goto V
}
U=T
W:V=0
if V<=l{goto X
}
p=V
Y:if p<=S{goto Z
}
aa: *_i32(a,uint32(n)+12)=0
ay=Fn35781(m,d,S,p,n+12)
a=m.M
Q:m.G0=n+16
C=0
*_i64(a,uint32(g)+4)=C
*_i64(a,uint32(g)+12)=C
*_i64(a,uint32(g)+20)=C
X=0
*_i32(a,uint32(g)+28)=X
*_i32(a,uint32(d)+204)=X
Fn35664(m,an,d,g,d+204)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Y= *_i32(a,uint32(d)+204)
if 0<Y{goto e
}
*_i32(a,uint32(l2))=Y
goto e
n:t=L
goto o
q:O=c+6
goto r
s:Fn35556(m,c,w,58)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c)+8)
au=int32(*_u16(a,uint32(c)+4))
x=au
y=at
goto t
u:k=y
goto v
R:o=aw
goto S
T:A=R
goto U
V:U=l
goto W
X:p=U
goto Y
Z:ax= *_i32(a,uint32(c)+16)
if z&2!=0{goto ab
}
W=ax
ac:Fn35272(m,A<<1+W,d,p)
a=m.M
goto aa
ab:W=c+6
goto ac
w: *_i32(a,uint32(b)+16)=0
goto x
y: *_i32(a,uint32(b)+20)=0
goto z
A: *_i32(a,uint32(b)+24)=0
goto B
C: *_i32(a,uint32(b)+28)=0
goto D
E: *_i32(a,uint32(b)+32)=0
goto F
G: *_i32(a,uint32(b)+36)=0
goto H
I: *_i32(a,uint32(b)+40)=0
goto J
K:aa=aK
goto L
}
func Fn33805(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,af,b,ag,ah,ai,aj,ak,al,am,y,an,z,ao,f,ap int32
var aq,ar,A,B,C,k,as,at,au,c,av,l,aw,ax,ay,az int32
var d,aA,g,aB,aC,aD,D,E,F,G,n,aE,H,o,p,aF int32
var aG,I,J,K,L,aH,q,N,aI,aJ,aK,aL,aM,aN,e,O int32
var aO,aP,P,Q,R,r,s,h,i,S,T,U,V,W,X,Y int32
var Z,aa,ab,t,aQ,j,u,v,aR,ac,ad,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,w,ae int32
_,_,_,_,_,_=ay,aJ,aL,aX,a5,a7
x=0
af=m.G0
b=af-192
m.G0=b
ag= *_i32(a,uint32(l1))
if x<ag{goto c
}
ah= *(*int32)(unsafe.Add(a,_consts[157]))
if ah==2{goto f
}
ai=Fn35370(m,28248180)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto f
}
Fn33169(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[158]))=al
Fn35371(m,28248180)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:an= *(*int32)(unsafe.Add(a,_consts[159]))
z=0
ao= *_i32(a,uint32(l1))
if ao<=z{goto m
}
f=z
n:ap= *_i32(a,uint32(l1))
if 0<ap{w=x
goto d
}
aq=int32(*_u8(a,uint32(l0)+4))
switch aq{case 0:C=9844351
goto g
case 1:goto o
case 2:goto p
default:}
base.Wasm_trap_unreachable()
for{}
f:y= *(*int32)(unsafe.Add(a,_consts[158]))
if y<=0{goto c
}
*_i32(a,uint32(l1))=y
goto c
a:return 0
m:f=an
goto n
d:m.G0=b+192
return w
q: *_i32(a,uint32(l1))=0
c=b+8
av=m.G0
l=av-48
m.G0=l
aw=Fn35390(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=aw
ae=16
ay=Fn34402(m,b+ae,f+ae)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=Fn34402(m,b+52,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=0
*_u8(a,uint32(c)+96)=uint8(g)
*_u8(a,uint32(c)+80)=uint8(g)
*_i32(a,uint32(c)+128)=g
*_i64(a,uint32(c)+120)=0
*_u8(a,uint32(c)+116)=uint8(g)
*_i32(a,uint32(c)+112)=g
aB= *_i32(a,uint32(l1))
if g<aB{goto b
}
aC=int32(*_u8(a,uint32(c)+48))
if aC==0{goto r
}
aD=int32(*_u8(a,uint32(d)+4))
switch aD{case 0:o=9844351
goto e
case 1:goto s
case 2:goto t
default:}
base.Wasm_trap_unreachable()
for{}
h:as=int32(*_u8(a,uint32(k)))
if as!=0{goto u
}
v:au= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=au+1
w=f
goto d
g:k=C
goto h
o:C=l0+19
goto g
p:ar= *_i32(a,uint32(l0)+28)
A= *_i32(a,uint32(ar)+4)
if A!=0{goto w
}
B=9844351
x:k=B
goto h
w:B=A
goto x
u:at=Fn37990(m,k,8476035)
a=m.M
if at!=0{goto q
}
goto v
b:m.G0=l+48
ac=0
*_u8(a,uint32(b)+152)=uint8(ac)
*_i32(a,uint32(b)+148)=ac
*_i32(a,uint32(b)+144)=25888124
ad=b+52
aS=Fn34402(m,b+156,ad)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+140)=0
aU= *_i32(a,uint32(c))
Fn31671(m,aU,b+144,c,b+140,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+144)=25888124
aW= *_i32(a,uint32(b)+140)
aX=Fn34397(m,aS)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(c)+128)
Fn35641(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(c)+124)
Fn35641(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(c)+120)
Fn35641(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn34397(m,ad)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn34397(m,b+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
w=aW
goto d
r: *_i32(a,uint32(l1))=1
goto b
i:aF=int32(*_u8(a,uint32(d)+4))
switch aF{case 0:K=9844351
goto j
case 1:goto y
case 2:goto z
default:}
base.Wasm_trap_unreachable()
for{}
e:p=o
goto i
s:o=d+19
goto e
t:D= *_i32(a,uint32(d)+28)
E= *_i32(a,uint32(D)+8)
if E!=0{o=E
goto e
}
F=9844351
G= *_i32(a,uint32(D)+4)
if G!=0{goto A
}
n=F
B:aE=int32(*_u8(a,uint32(n)))
if aE==64{goto C
}
H=n
D:p=H
goto i
A:n=G
goto B
C:H=F
goto D
k:aH=Fn37990(m,L,p)
a=m.M
if aH==0{goto b
}
q=0
N=Fn34401(m,l+12,p,q,q,q)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn34405(m,d,N)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn34397(m,N)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(c)+48))
if aN==0{goto E
}
e=b+88
O=Fn34420(m,l0,8733193,e,15,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l1))
if 0<aP{goto F
}
P=0
*_u8(a,uint32(O+e))=uint8(P)
if O==P{goto b
}
if e==0{goto G
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[160])))
R=int32(*_u8(a,uint32(e)))
if R!=0{goto H
}
Z=Q
I:if Z&255!=0{goto J
}
aa=0
K:ab=aa
L:t=ab
l:if t==0{goto M
}
if e!=0{goto N
}
O:Fn33806(m,d,8733193,e,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
j:L=K
goto k
y:K=d+19
goto j
z:aG= *_i32(a,uint32(d)+28)
I= *_i32(a,uint32(aG)+4)
if I!=0{goto P
}
J=9844351
Q:L=J
goto k
P:J=I
goto Q
E: *_i32(a,uint32(l1))=1
goto b
F: *_i32(a,uint32(l1))=1
goto b
G:t= -1
goto l
H:r=b+89
s=8497426
h=Q
i=R
R:if h&255==0{goto S
}
if uint32((i-65)&255)<26{goto T
}
S=i
U:T=255
if uint32((h-65)&T)<26{goto V
}
U=h
W:V=S&T-U&255
if V!=0{ab=V
goto L
}
W=int32(*_u8(a,uint32(s)))
X=int32(*_u8(a,uint32(r)))
Y=1
if X!=0{r=r+Y
s=s+Y
h=W
i=X
goto R
}
Z=W
goto I
S:t=1
goto l
T:S=i|32
goto U
V:U=h|32
goto W
J:aa= -1
goto K
M:aQ=0
*_u8(a,uint32(e))=uint8(aQ)
goto b
N:j=e
X:u=int32(*_u8(a,uint32(j)))
if uint32((u-65)&255)<26{goto Y
}
v=u
Z: *_u8(a,uint32(j))=uint8(v)
if v&255!=0{j=j+1
goto X
}
goto O
Y:v=u|32
goto Z
}
func Fn34264(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var as,at,au,b,av,aw,z,A,B,C,ax,D,E,ay,F,h int32
var n,G,H,az,I,aA,aB,aC,aD,o,aE,aF,aG,aH,aI,J int32
var p,aJ,aK,aL,aM,aN,K,L,f,aO,q,r,aP,s,N,c int32
var O,P,Q,g,d,t,aQ,aR,aS,aT,aU,R,u,aV,aW,aX int32
var aY,S,T,U,V,W,aZ,X,i,v,a0,Y,j,Z,w,e int32
var a1,a2,a3,aa,ab,ac,ad,a4,ae,af,a5,a6,a7,x,a8,a9 int32
var ba,bb,ag,ah,ai,aj,ak,bc,al,k,y,bd,am,l,be,bf int32
var an,ao,bg,ap,aq,bh,bi,ar,bj int32
_,_,_,_,_=aF,a5,a9,be,bh
as=m.G0
at=m.G4
if as-at<65536{goto j
}
au=m.G0
b=au-128
m.G0=b
av= *_i32(a,uint32(l3))
if 0<av{goto b
}
if 9<=l4{goto k
}
aw= *_i32(a,uint32(l0)+8)
z=int32(*_i16(a,uint32(l0)+4))
if z<0{goto l
}
A=z>>5
m:if 3<=A{goto n
}
B=0
C=2147483647
ax= *_i32(a,uint32(l0)+16)
D=int32(*_u16(a,uint32(l0)+4))
if D&2!=0{goto o
}
E=ax
p:ay= *_i32(a,uint32(l0)+8)
F=base.I32_extend16_s(D)
if F<0{goto q
}
h=F>>5
r:if B<h{goto s
}
n=h
t:G=h-n
if C<G{goto u
}
H=G
v:az=Fn35775(m,E+n<<1,H)
a=m.M
if az<=1{goto w
}
aI= *_i32(a,uint32(l3))
J=0
*_i32(a,uint32(b)+72)=J
if J<aI{goto b
}
x:p=b+76
Fn35243(m,p,20637,20638,0,l3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l3))
if 0<aK{goto d
}
*_i32(a,uint32(b)+72)=p
*_i32(a,uint32(p)+16)=20621
aL= *_i32(a,uint32(l3))
if 0<aL{goto d
}
aM= *_i32(a,uint32(b)+72)
*_i32(a,uint32(aM)+20)=20621
aN= *_i32(a,uint32(l0)+8)
K=int32(*_i16(a,uint32(l0)+4))
if K<0{goto y
}
L=K>>5
z:if L<=0{goto d
}
f=0
A:aO= *_i32(a,uint32(l0)+8)
q=int32(*_i16(a,uint32(l0)+4))
if q<0{goto B
}
r=q>>5
C:if uint32(r)<=uint32(f){g=65535
goto c
}
aP= *_i32(a,uint32(l0)+16)
if q&2!=0{goto D
}
s=aP
E:N=s+f<<1
c=int32(*_u16(a,uint32(N)))
if c&63488!=55296{g=c
goto c
}
if c&1024==0{goto F
}
if f<=0{g=c
goto c
}
Q=int32(*_u16(a,uint32(N-2)))
if Q&64512!=55296{g=c
goto c
}
g=c+Q<<10-56613888
c:d=g
G: *_i32(a,uint32(b)+68)= -1
t=Fn35514(m,b+4,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if l1==0{goto e
}
if f==0{goto e
}
aR=Fn34501(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto f
}
e:aT= *_i32(a,uint32(b)+72)
Fn35260(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if uint32(d)<65536{goto H
}
R=2
I:u=0
aV=Fn35518(m,t,f,R,u,u,u)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn34264(m,aV,l1,b+72,l3,l4+1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l3))
if 0<aY{goto g
}
S= *_i32(a,uint32(b)+72)
T=b+68
U= *_i32(a,uint32(T))
V=U+1
W= *_i32(a,uint32(S)+28)
if W<=V{goto J
}
aZ= *_i32(a,uint32(S))
X=12
i=aZ+U*X+X
v=V
K:a0= *_i32(a,uint32(i))
if 0<=a0{goto L
}
Y=v+1
if Y<W{i=i+12
v=Y
goto K
}
j=0
h:if j==0{goto f
}
Z=j
M:w= *_i32(a,uint32(Z)+4)
e=Fn34278(m,64)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if e==0{goto N
}
a2=2
*_u16(a,uint32(e)+4)=uint16(a2)
*_i32(a,uint32(e))=26254004
if uint32(d)<=65535{goto O
}
if 1114111<uint32(d){goto P
}
a3=int32(uint32(d)>>10)-10304
*_u16(a,uint32(e)+6)=uint16(a3)
aa=d&1023| -9216
ab=8
ac=66
Q: *_u16(a,uint32(e+ab))=uint16(aa)
*_u16(a,uint32(e)+4)=uint16(ac)
P:ad=0
a4= *_i32(a,uint32(w)+8)
ae=int32(*_i16(a,uint32(w)+4))
if ae<ad{goto R
}
af=ae>>5
S:a5=Fn35560(m,e,w,ad,af)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l2))
x=Fn34278(m,64)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if x!=0{goto T
}
U:Fn35252(m,a7,x,e,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ag= *_i32(a,uint32(b)+72)
ah=b+68
ai= *_i32(a,uint32(ah))
aj=ai+1
ak= *_i32(a,uint32(ag)+28)
if ak<=aj{goto V
}
bc= *_i32(a,uint32(ag))
al=12
k=bc+ai*al+al
y=aj
W:bd= *_i32(a,uint32(k))
if 0<=bd{goto X
}
am=y+1
if am<ak{k=k+12
y=am
goto W
}
l=0
i:if l!=0{Z=l
goto M
}
f:be=Fn35521(m,t)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if uint32(d)<65536{goto Y
}
an=2
Z:ao=an+f
bg= *_i32(a,uint32(l0)+8)
ap=int32(*_i16(a,uint32(l0)+4))
if ap<0{goto aa
}
aq=ap>>5
ab:if ao<aq{f=ao
goto A
}
d:ar= *_i32(a,uint32(b)+72)
if ar==0{goto b
}
Fn35245(m,ar)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
b:m.G0=b+128
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l3))=16
goto b
l:A=aw
goto m
n: *_i32(a,uint32(b)+72)=0
goto x
o:E=l0+6
goto p
q:h=ay
goto r
s:n=B
goto t
u:H=C
goto v
w:I=Fn34278(m,64)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if I==0{goto ac
}
aB=Fn35514(m,I,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l2))
o=Fn34278(m,64)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if o!=0{goto ad
}
ae:Fn35252(m,aD,o,aB,l3)
a=m.M
aH=m.ExcPending
if aH==0{goto b
}
a:return
ac: *_i32(a,uint32(l3))=7
goto b
ad:aF=Fn35514(m,o,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto ae
y:L=aN
goto z
af:bh=Fn35521(m,t)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto d
g:goto af
B:r=aO
goto C
D:s=l0+6
goto E
F:O=f+1
if O==r{g=c
goto c
}
P=int32(*_u16(a,uint32(s+O<<1)))
if P&64512!=56320{g=c
goto c
}
d=c<<10+P-56613888
goto G
H:R=1
goto I
J:j=0
goto h
L: *_i32(a,uint32(T))=v
j=i
goto h
N: *_i32(a,uint32(l3))=7
goto g
O:aa=d
ab=6
ac=34
goto Q
R:af=a4
goto S
T:a9=Fn35514(m,x,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto U
V:l=0
goto i
X: *_i32(a,uint32(ah))=y
l=k
goto i
Y:an=1
goto Z
aa:aq=bg
goto ab
}
func Fn34946(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ap,b,aq,ar,G,H,I,J,as,at,K,c,au,av,aw,k int32
var ax,l,L,ay,N,az,f,n,aA,d,aB,O,o,g,P,Q int32
var p,R,S,T,q,U,r,s,aC,aD,aE,t,V,aF,u,aG int32
var v,W,aH,X,aI,h,w,aJ,e,aK,Y,x,i,Z,aa,y int32
var ab,ac,ad,z,ae,A,B,aL,aM,af,aN,ag,aO,ah,C,aP int32
var D,ai,E,aQ,aj,aR,aS,ak,aT,aU,aV,aW,aX,al,aY,aZ int32
var a0,F,am,an,a1,j,a2,a3,a4,ao,a5,a6,a7,a8,a9,ba int32
var bb,bc int32
_,_,_,_,_,_,_=aC,aL,aU,aW,aZ,a9,bb
ap=m.G0
b=ap-128
m.G0=b
aq= *_i32(a,uint32(l2))
if 0<aq{goto b
}
ar= *_i32(a,uint32(l0)+84)
G=0
H= *_i32(a,uint32(l0)+92)
if G<H{goto g
}
I=G
h:if I!=0{goto b
}
if H==0{goto i
}
j: *_i32(a,uint32(l0)+92)=0
F=1024
am= *_i32(a,uint32(l0)+16)
if am<=F{goto k
}
an=am
l:a1=int32(*_i16(a,uint32(l0)+12))
if 0<=a1{goto m
}
j=an
n:a2= *_i32(a,uint32(l0)+88)
if a2<j{goto o
}
p:a6= *_i32(a,uint32(l0)+80)
Fn34848(m,l0,l1,a6,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+84)
if a8!=0{goto b
}
*_i32(a,uint32(l2))=7
b:m.G0=b+128
return
g:I=ar
goto h
d: *_i32(a,uint32(l2))=1
a9=Fn35521(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn35521(m,b- -64)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
i:J= *_i32(a,uint32(l0)+80)
if J==0{goto q
}
as=int32(*_u8(a,uint32(l0)+12))
if as&1!=0{goto r
}
at= *_i32(a,uint32(l0)+72)
K=8
c=l0+K
Fn34868(m,at,J,K,22638,c,0,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l2))
if 0<av{goto b
}
aw= *_i32(a,uint32(l0)+72)
k= *_i32(a,uint32(aw))
ax= *_i32(a,uint32(c)+8)
l=int32(*_i16(a,uint32(c)+4))
if l<0{goto s
}
L=l>>5
t:if uint32(k)<uint32(L){goto u
}
f=65535
v:n=k+1
aA=m.G0
d=aA-16
m.G0=d
aB= *_i32(a,uint32(c)+8)
O=int32(*_u16(a,uint32(c)+4))
o=base.I32_extend16_s(O)
if o<0{goto w
}
g=o>>5
x:if n<g{goto y
}
P=g
z:Q=0
if Q<=n{goto A
}
p=Q
B:if O&17==0{goto C
}
D:r= -2
s=l0+14
e: *_i32(a,uint32(d)+12)=s+p<<1
aC=Fn35510(m,b- -64,0,d+12,r)
a=m.M
aD= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=aD
m.G0=d+16
aE= *_i32(a,uint32(l0)+80)
if 2<=aE{goto E
}
F:aZ=Fn35521(m,b- -64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto j
q: *_i32(a,uint32(l2))=8
goto b
r: *_i32(a,uint32(l2))=7
goto b
a:return
s:L=ax
goto t
u:ay= *_i32(a,uint32(c)+16)
if l&2!=0{goto G
}
N=ay
H:az=int32(*_u16(a,uint32(k<<1+N)))
f=az
goto v
G:N=l0+14
goto H
w:g=aB
goto x
y:P=n
goto z
A:p=P
goto B
C:R=g-p
if f<R{goto I
}
S=R
J:T=0
if T<=f{goto K
}
q=T
L:if o&2!=0{goto M
}
U= *_i32(a,uint32(c)+16)
if U!=0{r=q
s=U
goto e
}
goto D
I:S=f
goto J
K:q=S
goto L
M:r=q
s=l0+14
goto e
E:t=8
V=1
N:aF= *_i32(a,uint32(l0)+72)
u= *_i32(a,uint32(aF+t))
aG= *_i32(a,uint32(l0)+16)
v=int32(*_i16(a,uint32(l0)+12))
if v<0{goto O
}
W=v>>5
P:if uint32(u)<uint32(W){goto Q
}
h=65535
R:w=u+1
aJ=m.G0
e=aJ-16
m.G0=e
aK= *_i32(a,uint32(c)+8)
Y=int32(*_u16(a,uint32(c)+4))
x=base.I32_extend16_s(Y)
if x<0{goto S
}
i=x>>5
T:if w<i{goto U
}
Z=i
V:aa=0
if aa<=w{goto W
}
y=aa
X:if Y&17==0{goto Y
}
Z:A= -2
B=l0+14
f: *_i32(a,uint32(e)+12)=B+y<<1
aL=Fn35510(m,b,0,e+12,A)
a=m.M
aM= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=aM
m.G0=e+16
af=int32(*_u16(a,uint32(b)+68))
if af&1!=0{goto aa
}
ag=int32(*_u16(a,uint32(b)+4))
if ag&1!=0{goto c
}
aO= *_i32(a,uint32(b)+72)
ah=base.I32_extend16_s(af)
if ah<0{goto ab
}
C=ah>>5
ac:aP= *_i32(a,uint32(b)+8)
D=base.I32_extend16_s(ag)
if D<0{goto ad
}
ai=D>>5
ae:if C!=ai{goto c
}
E=b- -64
aQ= *_i32(a,uint32(b)+16)
if D&2!=0{goto af
}
aj=aQ
ag:aR= *_i32(a,uint32(E)+16)
aS=int32(*_u16(a,uint32(E)+4))
if aS&2!=0{goto ah
}
ak=aR
ai:aT=Fn37983(m,ak,aj,C<<1)
a=m.M
if aT==0{goto d
}
c:aU=Fn35528(m,b- -64,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn35521(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
al=V+1
aY= *_i32(a,uint32(l0)+80)
if al<aY{t=t+8
V=al
goto N
}
goto F
O:W=aG
goto P
Q:aH= *_i32(a,uint32(l0)+24)
if v&2!=0{goto aj
}
X=aH
ak:aI=int32(*_u16(a,uint32(u<<1+X)))
h=aI
goto R
aj:X=l0+14
goto ak
S:i=aK
goto T
U:Z=w
goto V
W:y=Z
goto X
Y:ab=i-y
if h<ab{goto al
}
ac=ab
am:ad=0
if ad<=h{goto an
}
z=ad
ao:if x&2!=0{goto ap
}
ae= *_i32(a,uint32(c)+16)
if ae!=0{A=z
B=ae
goto f
}
goto Z
al:ac=h
goto am
an:z=ac
goto ao
ap:A=z
B=l0+14
goto f
aa:aN=int32(*_u16(a,uint32(b)+4))
if aN&1==0{goto c
}
goto d
ab:C=aO
goto ac
ad:ai=aP
goto ae
af:aj=b+6
goto ag
ah:ak=E+6
goto ai
k:an=F
goto l
m:j=F
goto n
o:a3= *_i32(a,uint32(l0)+84)
Fn34280(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ao=Fn34278(m,j<<1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0)+84)=ao
if ao!=0{*_i32(a,uint32(l0)+88)=j
goto p
}
*_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(l2))=7
goto b
}
func Fn35102(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,k,n,o,g,D,X,E,F,Y,G,H,s,l,b,e int32
var c,I,J,K,t,u,v,L,N,w,x,y,O,P,z,A int32
var B,p,q,r,Q,R,S,d,f,h,Z,T,U,V,aa,ab int32
var i,j,ac,W int32
C=0
k= *_i32(a,uint32(l0)+4)
n=k+37
o= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(l0)+8)
E=int32(*_i8(a,uint32(k)+36))
if E<=C{goto e
}
if uint32(o)<=uint32(D){goto e
}
F=0
*_u8(a,uint32(k)+36)=uint8(F)
Y= *_i32(a,uint32(k)+44)
*_i32(a,uint32(k)+44)=F
G=Y-1
H=1
i:s=H
l=G
b=X
e=E
c=D
f:if s==0{goto j
}
if 3<uint32(e){d=l
f=b
h=e
goto a
}
if uint32(g)<=uint32(b){p=l
q=b
r=e
goto c
}
J=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(e+n))=uint8(J)
K=1
t=b+K
u=J|l<<8
v=e+K
if v==4{goto k
}
if uint32(g)<=uint32(t){goto l
}
L=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(v+n))=uint8(L)
N=2
w=b+N
x=L|u<<8
y=e+N
if y==4{goto m
}
if uint32(g)<=uint32(w){goto n
}
O=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(y+n))=uint8(O)
P=3
z=b+P
A=O|x<<8
B=e+P
if B==4{goto o
}
if uint32(z)<uint32(g){goto p
}
p=A
q=z
r=B
c:Q= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(Q)+44)=p+1
*_u8(a,uint32(Q)+36)=uint8(r)
i=q
j=c
b:if uint32(g)<=uint32(i){goto d
}
if uint32(j)<uint32(o){goto d
}
ac= *_i32(a,uint32(l1))
if 0<ac{goto d
}
*_i32(a,uint32(l1))=15
d: *_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+16)=j
return
e:G=C
H=0
goto i
g:s=0
l=d
b=f
e=h
c=W
goto f
j:if uint32(g)<=uint32(b){i=b
j=c
goto b
}
I=0
if uint32(o)<=uint32(c){i=b
j=c
goto b
}
s=1
l=I
e=I
goto f
a:if 1114111<uint32(d){goto h
}
if d&2095104==55296{goto h
}
if uint32(d)<=65535{goto q
}
Z=int32(uint32(d)>>10)-10304
*_u16(a,uint32(c))=uint16(Z)
T=d&1023| -9216
U=c+2
if uint32(U)<uint32(o){goto r
}
*_i32(a,uint32(l1))=15
V= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(V)+116)=uint16(T)
aa=1
*_u8(a,uint32(V)+65)=uint8(aa)
i=f
j=U
goto b
p:R=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(B+n))=uint8(R)
S=4
d=R|A<<8
f=b+S
h=S
goto a
k:d=u
f=t
h=4
goto a
l:p=u
q=t
r=v
goto c
m:d=x
f=w
h=4
goto a
n:p=x
q=w
r=y
goto c
o:d=A
f=z
h=4
goto a
h: *_i32(a,uint32(l1))=12
ab= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ab)+36)=uint8(h)
i=f
j=c
goto b
q: *_u16(a,uint32(c))=uint16(d)
W=c+2
goto g
r: *_u16(a,uint32(c)+2)=uint16(T)
W=c+4
goto g
}
func Fn35253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,N,O,b,P,w,n,x,Q,h,R,S,T,U,d,V int32
var W,X,y,i,z,o,j,p,q,e,r,k,Y,A,Z,aa int32
var ab,s,f,g,B,ac,t,C,u,c,ad,D,E,ae,F,G int32
var af,H,I,ag,l,J,v,ah,K,ai int32
L=m.G0
N=m.G4
if L-N<65536{goto l
}
O=m.G0
b=O-32
m.G0=b
P= *_i32(a,uint32(l5))
if 0<P{goto b
}
if l4&2!=0{goto m
}
n= *_i32(a,uint32(l3))
if n!=0{h=n
goto c
}
if 3<uint32(l4){h=n
goto c
}
n:x= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+20)=x
*_i32(a,uint32(b))=x
Fn35254(m,l0,l1,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e:m.G0=b+32
return
l:base.Wasm_trap_unreachable()
for{}
o:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0))=l
J= *_i32(a,uint32(l1)+16)
if J==0{goto d
}
v= *_i32(a,uint32(c)+8)
if v==0{goto d
}
if v==d{goto d
}
m.T0[J].(func(*base.Module,int32))(m,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:K= *_i32(a,uint32(l1)+20)
if K!=0{goto p
}
q: *_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(c))=i
goto e
b:F= *_i32(a,uint32(l1)+16)
if F==0{goto g
}
G= *_i32(a,uint32(l2))
if G==0{goto g
}
m.T0[F].(func(*base.Module,int32))(m,G)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g:H= *_i32(a,uint32(l1)+20)
if H==0{goto h
}
I= *_i32(a,uint32(l3))
if I==0{goto h
}
m.T0[H].(func(*base.Module,int32))(m,I)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
h: *_i32(a,uint32(l0))=0
goto e
c:R= *_i32(a,uint32(l1)+24)
S= *_i32(a,uint32(l1)+32)
if S<R{goto r
}
s:d= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+16)=d
V= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+12)=d
W=m.T0[V].(func(*base.Module,int32)int32)(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y= *_i32(a,uint32(l1))
i=W&2147483647
z= *_i32(a,uint32(l1)+28)
o=base.I32_rem_s(i^67108864,z)
j=o
p=0
q=z
e= -1
t:r=y+j*12
k= *_i32(a,uint32(r))
if i==k{goto u
}
if 0<=k{f=q
g=e
goto i
}
if e<0{goto v
}
s=e
w:if k== -2147483647{u=s
goto j
}
f=q
g=s
i:if p==0{goto x
}
t=p
y:C=base.I32_rem_s(j+t,f)
if C!=o{j=C
p=t
q=f
e=g
goto t
}
if 0<=g{u=g
goto j
}
if k!= -2147483647{goto o
}
u=o
j:c=y+u*12
z:ad= *_i32(a,uint32(c))
if 0<=ad{goto f
}
D= *_i32(a,uint32(l1)+24)
E=D+1
*_i32(a,uint32(l1)+24)=E
ae= *_i32(a,uint32(l1)+28)
if E!=ae{goto f
}
*_i32(a,uint32(l5))=7
*_i32(a,uint32(l1)+24)=D
goto b
m:w= *_i32(a,uint32(l3))
if w==0{goto n
}
h=w
goto c
a:return
r:Fn35249(m,l1,l5)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l5))
if 0<U{goto b
}
goto s
u: *_i32(a,uint32(b)+28)=d
Y= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(r)+8)
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+24)=A
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,b+8,b+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{c=r
goto z
}
ab= *_i32(a,uint32(l1)+28)
f=ab
g=e
goto i
v:s=j
goto w
x:B=1
ac=base.I32_rem_s(i,f-B)
t=ac+B
goto y
p:if l==0{goto k
}
if l==h{goto k
}
m.T0[K].(func(*base.Module,int32))(m,l)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k: *_i32(a,uint32(l0))=0
goto q
}
func Fn35935(m*base.Module,l0 int32){a:=m.M
var Z,aa,ab,e,p,q,ac,r,ad,s,ae,af,ag,ah,f,t int32
var u,v,ai,w,x,g,y,h,z,aj,ak,i,A,al,B,C int32
var am,an,ao,D,ap,E,b,F,G,aq,ar,as,H,at,I,au int32
var J,av,K,L,aw,N,j,O,ax,P,k,Q,ay,c,az,l int32
var R,aA,S,T,aB,U,V,aC,W,n,X,aD,Y,o,aE,aF int32
var aG,aH int32
var d int64
_=ag
Z=m.G0
aa=m.G4
if Z-aa<65536{goto c
}
ab=m.G0
m.G0=ab-32
e= *_i32(a,uint32(l0))
p= *_i32(a,uint32(e)+44)
if 2<=uint32(p){goto d
}
af= *_i32(a,uint32(e)+12)
ag=Fn36053(m,af,23091)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=0
t= *_i32(a,uint32(f)+36)
if t!=0{goto e
}
g=f
f:y= *_i32(a,uint32(g)+16)
if y!=0{goto g
}
i=g
h:A= *_i32(a,uint32(i)+24)
if A!=0{goto i
}
C=i
j:am= *_i32(a,uint32(C))
Fn36099(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0))
D= *_i32(a,uint32(ao))
if D!=0{goto k
}
l:ap= *_i32(a,uint32(l0))
E= *_i32(a,uint32(ap)+172)
if E!=0{goto m
}
n:H= *_i32(a,uint32(l0)+8)
if H!=0{goto o
}
p:I= *_i32(a,uint32(l0)+12)
if I!=0{goto q
}
r:J= *_i32(a,uint32(l0)+16)
if J!=0{goto s
}
t:K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K)+40)
if L!=0{goto u
}
j=K
v:O= *_i32(a,uint32(j)+104)
if O!=0{goto w
}
k=j
x:Q= *_i32(a,uint32(k)+180)
if Q!=0{goto y
}
l=k
z:R= *_i32(a,uint32(l)+112)
if R!=0{goto A
}
T=l
B:Fn36007(m,T+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+140)
if V!=0{goto C
}
n=U
D:X= *_i32(a,uint32(n)+144)
if X!=0{goto E
}
o=n
F:aE=255
*_u16(a,uint32(o)+48)=uint16(aE)
Fn36083(m,o,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b:Fn36083(m,l0,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=m.G0
m.G0=aH+32
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(e)+44)=p-1
q= *_i32(a,uint32(l0)+8)
if q!=0{goto G
}
H:r= *_i32(a,uint32(l0)+12)
if r!=0{goto I
}
J:s= *_i32(a,uint32(l0)+16)
if s==0{goto b
}
Fn36084(m,s,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto b
G:Fn36083(m,q,0)
a=m.M
ac=m.ExcPending
if ac==0{*_i32(a,uint32(l0)+8)=0
goto H
}
a:return
I:Fn36083(m,r,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto J
e:u=t
K:v=1
Fn35970(m,l0,u,v,v)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+36)
if x!=0{u=x
goto K
}
g=w
goto f
g:h=y
L:z= *_i32(a,uint32(h)+20)
Fn35911(m,h)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if z!=0{h=z
goto L
}
ak= *_i32(a,uint32(l0))
i=ak
goto h
i:Fn36083(m,A,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+24)=0
C=B
goto j
k:Fn38023(m,D)
a=m.M
goto l
m:b=E
M:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(G)+4)
m.T0[aq].(func(*base.Module,int32,int32,int32))(m,l0,0,G)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn36083(m,b,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if F!=0{b=F
goto M
}
goto n
o:Fn36083(m,H,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto p
q:Fn36083(m,I,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto r
s:Fn36084(m,J,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
goto t
u:Fn35945(m,L)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+40)=0
j=N
goto v
w:Fn35991(m,O)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
P= *_i32(a,uint32(l0))
*_i32(a,uint32(P)+104)=0
k=P
goto x
y:Fn36083(m,Q,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c= *_i32(a,uint32(l0))
d=0
*_i64(a,uint32(c)+204)=d
*_i64(a,uint32(c)+196)=d
*_i64(a,uint32(c)+188)=d
*_i64(a,uint32(c)+180)=d
az= *_i32(a,uint32(l0))
l=az
goto z
A:Fn36083(m,R,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
S= *_i32(a,uint32(l0))
*_i32(a,uint32(S)+112)=0
T=S
goto B
C:Fn35918(m,V)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+140)=0
n=W
goto D
E:Fn35918(m,X)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+144)=0
o=Y
goto F
}
func Fn36214(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,Y,Z,aa,b,e,ab,z,A,i,B,j,ac,ad,C,ae int32
var k,l,D,af,ag,E,n,F,ah,o,ai,aj,p,f,g,ak int32
var q,G,H,r,I,h,s,al,t,J,u,K,am,an,ao,ap int32
var L,v,N,aq,O,P,w,ar,as,at,au,x,av,Q,aw,ax int32
var R,S,ay,y,T,U,az,V,c,W,X,aA int32
d=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto c
}
aa=m.G0
m.G0=aa-32
b=l0
e= -1
b:ab= *_i32(a,uint32(b))
switch ab{case 0:goto d
case 1,2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
default:c=d
case 7:goto i
case 8:goto j
case 9:goto k
case 10:goto l
}
a:if uint32(e)<uint32(c){goto m
}
W=c
n:X=W
o:aA=m.G0
m.G0=aA+32
return X
c:base.Wasm_trap_unreachable()
for{}
l:az= *_i32(a,uint32(b)+12)
if az!=0{goto p
}
V= -1
q:c=V
goto a
r:ax= *_i32(a,uint32(b)+12)
R=Fn36214(m,ax,l1)
a=m.M
S= *_i32(a,uint32(b)+20)
if S!=0{goto s
}
y=R
t:T= *_i32(a,uint32(b)+24)
if T==0{c=d
goto a
}
if uint32(e)<uint32(y){goto u
}
U=y
v:b=T
e=U
goto b
w:aw= *_i32(a,uint32(b)+12)
b=aw
goto b
x:if w&8!=0{c=d
goto a
}
*_i32(a,uint32(b)+4)=w|8
au= *_i32(a,uint32(b)+12)
x=Fn36214(m,au,l1)
a=m.M
*_i32(a,uint32(b)+36)=x
av= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=av&-10|1
if uint32(e)<uint32(x){goto y
}
Q=x
z:X=Q
goto o
d:as= *_i32(a,uint32(b)+16)
at= *_i32(a,uint32(b)+12)
c=as-at
goto a
h:P= *_i32(a,uint32(b)+16)
if uint32(P-1)<2{goto w
}
switch P{case 0:goto A
default:c=d
goto a
case 3:goto r
}
g:ao= *_i32(a,uint32(b)+16)
if ao<=0{c=d
goto a
}
ap= *_i32(a,uint32(b)+12)
L=Fn36214(m,ap,l1)
a=m.M
v= *_i32(a,uint32(b)+16)
if v==0{c=d
goto a
}
N= -1
aq=base.I32_div_u_s(N,v)
if uint32(aq)<=uint32(L){goto B
}
O=v*L
C:c=O
goto a
e:am= *_i32(a,uint32(l1)+8)
an= *_i32(a,uint32(am)+12)
c=an
goto a
j:h=b
s=d
D:al= *_i32(a,uint32(h)+12)
t=Fn36214(m,al,l1)
a=m.M
if uint32(s)<uint32(t){goto E
}
J=t
F:if b==h{goto G
}
u=J
H:K= *_i32(a,uint32(h)+16)
if K!=0{h=K
s=u
goto D
}
c=u
goto a
i:p=b
f=d
I:g= -1
ak= *_i32(a,uint32(p)+12)
q=Fn36214(m,ak,l1)
a=m.M
if q==g{goto J
}
G=q+f
K:if f== -1{goto L
}
H=G
M:if uint32(q^-1)<uint32(f){goto N
}
r=H
O:I= *_i32(a,uint32(p)+16)
if I!=0{p=I
f=r
goto I
}
c=r
goto a
k:o= *_i32(a,uint32(b)+12)
ai=int32(*_u8(a,uint32(o)+4))
if ai&1==0{b=o
goto b
}
aj= *_i32(a,uint32(o)+36)
c=aj
goto a
f:z= *_i32(a,uint32(b)+4)
if z&131072!=0{c=d
goto a
}
if z&64!=0{c=d
goto a
}
A= *_i32(a,uint32(l1)+128)
if A!=0{goto P
}
i=l1- -64
Q:B= *_i32(a,uint32(b)+40)
if B!=0{goto R
}
j=b+16
S:ac= *_i32(a,uint32(j))
ad= *_i32(a,uint32(i+ac<<3))
C=Fn36214(m,ad,l1)
a=m.M
ae= *_i32(a,uint32(b)+12)
if ae<2{c=C
goto a
}
k=j+4
l=C
D=1
T:af= *_i32(a,uint32(k))
ag= *_i32(a,uint32(i+af<<3))
E=Fn36214(m,ag,l1)
a=m.M
if uint32(l)<uint32(E){goto U
}
n=E
V:F=D+1
ah= *_i32(a,uint32(b)+12)
if F<ah{k=k+4
l=n
D=F
goto T
}
c=n
goto a
P:i=A
goto Q
R:j=B
goto S
U:n=l
goto V
J:G=g
goto K
L:H=g
goto M
N:r=g
goto O
E:J=s
goto F
G:u=t
goto H
B:O=N
goto C
A:w= *_i32(a,uint32(b)+4)
if w&1==0{goto x
}
ar= *_i32(a,uint32(b)+36)
c=ar
goto a
y:Q=e
goto z
s:ay=Fn36214(m,S,l1)
a=m.M
y=ay+R
goto t
u:U=e
goto v
p:V=0
goto q
m:W=e
goto n
}
func Fn36219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,aa,ab,ac,b,e,d,ad,l,f,g,ae,n,B,C,o int32
var D,p,q,af,E,r,F,ag,ah,s,ai,G,H,I,J,t int32
var u,K,aj,ak,L,v,N,al,am,an,ao,w,h,O,ap,P int32
var Q,x,aq,ar,as,at,y,au,R,av,i,S,j,z,T,U int32
var V,k,W,X,c,Y,aw,Z,ax int32
A=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto d
}
ac=m.G0
m.G0=ac-32
b=l0
e=A
b:d=0
ad= *_i32(a,uint32(b))
switch ad{case 0:goto e
case 1,2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
default:c=d
case 7:goto j
case 8:goto k
case 9:goto l
}
a:if uint32(c)<uint32(e){goto m
}
Y=c
n:Z=Y
o:ax=m.G0
m.G0=ax+32
return Z
d:base.Wasm_trap_unreachable()
for{}
c:aw= *_i32(a,uint32(b)+12)
b=aw
goto b
p:av= *_i32(a,uint32(b)+12)
i=Fn36219(m,av,l1)
a=m.M
S= *_i32(a,uint32(b)+20)
if S!=0{goto q
}
k=i
r:W= *_i32(a,uint32(b)+24)
if W==0{c=k
goto a
}
if uint32(k)<uint32(e){goto s
}
X=k
t:b=W
e=X
goto b
u: *_i32(a,uint32(b)+4)=x|8
at= *_i32(a,uint32(b)+12)
y=Fn36219(m,at,l1)
a=m.M
*_i32(a,uint32(b)+40)=y
au= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=au&-11|2
if uint32(y)<uint32(e){goto v
}
R=y
w:Z=R
goto o
e:ar= *_i32(a,uint32(b)+16)
as= *_i32(a,uint32(b)+12)
c=ar-as
goto a
i:Q= *_i32(a,uint32(b)+16)
if uint32(Q-1)<2{goto c
}
switch Q{case 0:goto x
default:c=d
goto a
case 3:goto p
}
h:an= *_i32(a,uint32(b)+20)
if an==0{c=d
goto a
}
ao= *_i32(a,uint32(b)+12)
w=Fn36219(m,ao,l1)
a=m.M
if w==0{c=d
goto a
}
h= *_i32(a,uint32(b)+20)
if 4294967293<uint32(h-1){c=h
goto a
}
O= -1
ap=base.I32_div_u_s(O,h)
if uint32(ap)<=uint32(w){goto y
}
P=h*w
z:c=P
goto a
l:am=int32(*_u8(a,uint32(b)+4))
if am&64==0{goto c
}
c= -1
goto a
g:s= *_i32(a,uint32(b)+4)
if s&131072!=0{c=d
goto a
}
if s&64!=0{goto A
}
ai= *_i32(a,uint32(b)+12)
if ai<=0{c=d
goto a
}
G= *_i32(a,uint32(l1)+128)
if G!=0{goto B
}
H=l1- -64
C:I= *_i32(a,uint32(b)+40)
if I!=0{goto D
}
J=b+16
E:t=0
u=J
K=A
F:aj= *_i32(a,uint32(u))
ak= *_i32(a,uint32(H+aj<<3))
L=Fn36219(m,ak,l1)
a=m.M
if uint32(L)<uint32(t){goto G
}
v=L
H:N=K+1
al= *_i32(a,uint32(b)+12)
if N<al{t=v
u=u+4
K=N
goto F
}
c=v
goto a
f:ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(ag)+8)
c=ah
goto a
k:p=b
q=d
I:af= *_i32(a,uint32(p)+12)
E=Fn36219(m,af,l1)
a=m.M
if uint32(E)<uint32(q){goto J
}
r=E
K:F= *_i32(a,uint32(p)+16)
if F!=0{p=F
q=r
goto I
}
c=r
goto a
j:l=b
f=d
L:g= -1
ae= *_i32(a,uint32(l)+12)
n=Fn36219(m,ae,l1)
a=m.M
if n==g{goto M
}
B=n+f
N:if f== -1{goto O
}
C=B
P:if uint32(n^-1)<uint32(f){goto Q
}
o=C
R:D= *_i32(a,uint32(l)+16)
if D!=0{l=D
f=o
goto L
}
c=o
goto a
M:B=g
goto N
O:C=g
goto P
Q:o=g
goto R
J:r=q
goto K
A:c=s<<18>>31
goto a
B:H=G
goto C
D:J=I
goto E
G:v=t
goto H
y:P=O
goto z
x:x= *_i32(a,uint32(b)+4)
if x&2!=0{goto S
}
if x&8==0{goto u
}
c= -1
goto a
S:aq= *_i32(a,uint32(b)+40)
c=aq
goto a
v:R=e
goto w
q:j= -1
z=Fn36219(m,S,l1)
a=m.M
if z==j{goto T
}
T=z+i
U:if i== -1{goto V
}
U=T
W:if uint32(z^-1)<uint32(i){goto X
}
V=U
Y:k=V
goto r
T:T=j
goto U
V:U=j
goto W
X:V=j
goto Y
s:X=e
goto t
m:Y=e
goto n
}
func Fn36685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var P,j,l,k,d,n,z,o,A,B,C,D,g,E,F,p int32
var q,G,r,s,h,Q,t,R,u,H,v,I,b,c,S,T int32
var U,e,V,J,w,W,X,Y,Z,aa,x,ab,f,K,L,N int32
var ac,y,ad,O,ae,i int32
P=m.G0
j=P-16
m.G0=j
l=1
if l4!=0{goto g
}
k=2
h:if l5==0{goto i
}
G=k+2
r=G+l2
if uint32(r)<uint32(G){goto a
}
s=l2+r
if uint32(s)<uint32(r){goto a
}
*_i32(a,uint32(l3))=s
h=Fn38022(m,s)
a=m.M
if h==0{goto e
}
if l4==0{goto j
}
t=h
k:R=30812
*_u16(a,uint32(t))=uint16(R)
u=t+2
H=h
l:if l2!=0{goto m
}
N=u
n:ac=0
*_u8(a,uint32(N))=uint8(ac)
i=H
b:m.G0=j+16
return i
g:k=l
goto h
e:if l0==0{goto o
}
O=0
Fn36713(m,l0,8402340,O)
a=m.M
ae=m.ExcPending
if ae!=0{goto f
}
i=O
goto b
a:y=0
if l0==y{i=y
goto b
}
*_i32(a,uint32(j))= -1
Fn36713(m,l0,9513572,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto f
}
i=y
goto b
i:if l2!=0{goto p
}
p=l
q: *_i32(a,uint32(l3))=p
q=Fn38022(m,p)
a=m.M
if q!=0{u=q
H=q
goto l
}
goto e
p:d=l
n=l1
z=l2
r:o=int32(*_u8(a,uint32(n)))
if uint32((o-127)&255)<=160{goto s
}
if o!=92{goto t
}
D=d+k<<1
if uint32(D)<uint32(d){goto a
}
g=D
d:E=1
F=z-E
if F!=0{d=g
n=n+E
z=F
goto r
}
p=g
goto q
s:A=d+(k+3)
if base.B2i32(uint32(A)<uint32(d))==0{g=A
goto d
}
goto a
t:if o==39{goto u
}
C=d+1
if C==0{goto a
}
g=C
goto d
u:B=d+2
if base.B2i32(uint32(B)<uint32(d))==0{g=B
goto d
}
goto a
j:Q=92
*_u8(a,uint32(h))=uint8(Q)
t=h+1
goto k
m:v=l1
I=l2
b=u
v:c=int32(*_u8(a,uint32(v)))
if l5!=0{goto w
}
if uint32((c-127)&255)<=160{goto x
}
if c!=92{goto y
}
if l4==0{goto z
}
x=b
A:ab=23644
*_u16(a,uint32(x))=uint16(ab)
f=x+2
c:K=1
L=I-K
if L!=0{v=v+K
I=L
b=f
goto v
}
N=f
goto n
w:S=int32(*_u8(a,uint32(c&15)+uint32(_consts[161])))
*_u8(a,uint32(b)+1)=uint8(S)
T=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[161])))
*_u8(a,uint32(b))=uint8(T)
f=b+2
goto c
x:if l4==0{goto B
}
e=b
C:V=92
*_u8(a,uint32(e))=uint8(V)
J=7
w=48
W=c&J|w
*_u8(a,uint32(e)+3)=uint8(W)
X=int32(uint32(c)>>6)|w
*_u8(a,uint32(e)+1)=uint8(X)
Y=int32(uint32(c)>>3)&J|w
*_u8(a,uint32(e)+2)=uint8(Y)
f=e+4
goto c
B:U=92
*_u8(a,uint32(b))=uint8(U)
e=b+1
goto C
D: *_u8(a,uint32(b))=uint8(c)
f=b+1
goto c
y:if c!=39{goto D
}
Z=10023
*_u16(a,uint32(b))=uint16(Z)
f=b+2
goto c
z:aa=23644
*_u16(a,uint32(b))=uint16(aa)
x=b+2
goto A
f:return 0
o:i=0
goto b
}
func Fn37199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,z,b,h,A,B,C,i,j,D,r,s,o,t,E,k int32
var u,F,G,f,H,e,g,c,p,v,l,w,I,J,K,L int32
var N,O,P,Q,n,R,x,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,d,y,al,am,an,ao int32
q=0
z=m.G0
b=z-32
m.G0=b
*_i32(a,uint32(l5))=q
*_i32(a,uint32(l6))=q
if l4!=0{goto f
}
g:h=Fn37094(m,l0,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+28)=h
if h==0{goto h
}
if h==0{goto i
}
i=1
j=Fn15204(m,h,-1,i)
a=m.M
if j==0{k=i
goto d
}
if h==j{k=i
goto d
}
D=int32(*_u8(a,uint32(j)))
if D==58{goto j
}
t=j
k:E=int32(*_u8(a,uint32(t)))
k=base.B2i32(E&255!=0)
d:u=k
l:if u!=0{goto m
}
f=0
H=m.G0
e=H-48
m.G0=e
g=b+28
if g==f{d=f
goto b
}
c= *_i32(a,uint32(g))
if c==0{d=f
goto b
}
p=int32(*_u8(a,uint32(c)))
if p==0{d=f
goto b
}
if l1!=0{goto n
}
*_i32(a,uint32(e))=c
ai= *(*int32)(unsafe.Add(a,_consts[162]))
aj= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[aj].(func(*base.Module,int32,int32,int32))(m,ai,9736439,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(g))=0
d=f
b:m.G0=e+48
y= *_i32(a,uint32(b)+28)
if y==0{goto o
}
*_i32(a,uint32(l6))=y
if l4!=0{goto p
}
q:if d==0{goto c
}
am= *_i32(a,uint32(l0)+184)
an=Fn15102(m,am,d,-1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l5))=an
c:m.G0=b+32
return
f: *_i32(a,uint32(l4))=0
goto g
a:return
h:if l3==0{goto c
}
*_i32(a,uint32(b))=l2
Fn37099(m,0,l0,l1,9808373,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=C+1
goto c
i:u= -1
goto l
j:r=1
s=j+r
o=Fn15204(m,s,-1,r)
a=m.M
if o==0{k=i
goto d
}
if s==o{k=i
goto d
}
t=o
goto k
m: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=h
Fn37099(m,0,l0,l1,9811509,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=G+1
goto c
n:v=p
l=1
r:w=v&255
if w==0{d=f
goto b
}
if w!=58{goto s
}
if p!=120{goto e
}
J=int32(*_u8(a,uint32(c)+1))
if J!=109{goto e
}
K=int32(*_u8(a,uint32(c)+2))
if K!=108{goto e
}
L=int32(*_u8(a,uint32(c)+3))
if L!=58{goto e
}
N=int32(*_u8(a,uint32(c)+4))
if N==0{d=f
goto b
}
O= *_i32(a,uint32(l0)+184)
P=Fn15102(m,O,c+4,-1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(g))=P
d=8994066
goto b
s:I=int32(*_u8(a,uint32(c+l)))
v=I
l=l+1
goto r
e:n=Fn15577(m,c,l-1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=Fn15433(m,l1,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if x==0{goto t
}
ab= *_i32(a,uint32(l0)+184)
ac= *_i32(a,uint32(g))
ad=Fn15102(m,ab,ac+l,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(g))=ad
af= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[af].(func(*base.Module,int32))(m,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(x)+8)
d=ah
goto b
t:if l0!=0{goto u
}
V= *_i32(a,uint32(g))
*_i32(a,uint32(e)+16)=V
*_i32(a,uint32(e)+20)=n
W= *(*int32)(unsafe.Add(a,_consts[162]))
X= *(*int32)(unsafe.Add(a,_consts[163]))
m.T0[X].(func(*base.Module,int32,int32,int32))(m,W,9734318,e+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v: *_i32(a,uint32(g))=0
Z= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[Z].(func(*base.Module,int32))(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=f
goto b
u: *_i32(a,uint32(e)+32)=n
Fn37099(m,0,l0,l1,9821839,e+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=U+1
goto v
o:al= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=al+1
goto c
p: *_i32(a,uint32(l4))=1
goto q
}
func Fn37851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,E,b,ag,e,d,h,F,i,G,j,H,k,I,J int32
var K,l,L,ah,n,o,N,w,ai,O,P,x,Q,R,y,S int32
var T,U,aj,p,V,W,q,X,ak,r,s,Y,z,Z,al,aa int32
var am,A,B,ab,C,ac,t,ad,u,v,ae,D,f,af int32
_,_,_,_,_=ag,ah,ai,ak,am
if l1==0{goto c
}
c= *_i32(a,uint32(l1))
g= *_i32(a,uint32(c)+8)
E=8
b= *_i32(a,uint32(c))
ag=base.B2i32(b== -1794895138)
if b== -1794895138{goto d
}
e=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(g,E)
e:d= *_i32(a,uint32(l1)+4)
if uint32(int32(uint32(d)>>2))<=uint32(e){goto a
}
h= *_i32(a,uint32(c)+12)
F=8
if b== -1794895138{goto f
}
i=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(F)%32))^base.I32_rotr(h,F)
g:G=d-e<<2
if uint32(G)<=uint32(i){goto a
}
j= *_i32(a,uint32(c)+16)
H=8
if b== -1794895138{goto h
}
k=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(j,H)
i:if uint32(G)<=uint32(k){goto a
}
if(i|k)&3!=0{goto a
}
I=c+i&-4
J=e& -2
K=I+J<<2
l= *_i32(a,uint32(K+4))
L=8
ah=base.B2i32(b== -1794895138)
if b== -1794895138{goto j
}
n=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(l,L)
k:if uint32(d)<=uint32(n){goto a
}
o= *_i32(a,uint32(K))
N=8
if b== -1794895138{goto l
}
w=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(o,N)
m:if uint32(d-n)<=uint32(w){goto a
}
ai=base.B2i32(b== -1794895138)
O=int32(uint32(e)>>1)
P=w
x=e
Q=n
R=O
y=O
S=0
T=J
n:U=c+Q
aj=int32(*_u8(a,uint32(P+U)))
if aj!=0{f=0
goto b
}
p=Fn37990(m,l0,U)
a=m.M
if p==0{goto o
}
if x==1{f=0
goto b
}
am=base.B2i32(p<0)
if p<0{goto p
}
A=R
q:if p<0{goto r
}
B=x-y
s:ab=int32(uint32(B)>>1)
C=A+ab
ac=I+C<<3
t= *_i32(a,uint32(ac+4))
ad=8
if b== -1794895138{goto t
}
u=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(t,ad)
u:if uint32(d)<=uint32(u){goto a
}
v= *_i32(a,uint32(ac))
ae=8
if b== -1794895138{goto v
}
D=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(v,ae)
w:if uint32(D)<uint32(d-u){P=D
x=B
Q=u
R=C
y=ab
S=A
T=C<<1
goto n
}
a:f=0
b:if f!=0{goto x
}
af=l0
y:return af
c:return l0
d:e=g
goto e
f:i=h
goto g
h:k=j
goto i
j:n=l
goto k
l:w=o
goto m
o:V=2
W=c+int32(uint32(k)>>2)<<(uint(V)%32)+T<<(uint(V)%32)
q= *_i32(a,uint32(W+4))
X=8
ak=base.B2i32(b== -1794895138)
if b== -1794895138{goto z
}
r=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(X)%32))^base.I32_rotr(q,X)
A:if uint32(d)<=uint32(r){f=0
goto b
}
s= *_i32(a,uint32(W))
Y=8
if b== -1794895138{goto B
}
z=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(Y)%32))^base.I32_rotr(s,Y)
C:if uint32(d-r)<=uint32(z){goto a
}
Z=r+c
al=int32(*_u8(a,uint32(z+Z)))
if al!=0{goto D
}
aa=Z
E:f=aa
goto b
z:r=q
goto A
B:z=s
goto C
D:aa=0
goto E
p:A=S
goto q
r:B=y
goto s
t:u=t
goto u
v:D=v
goto w
x:af=f
goto y
}
func Fn37853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,y,b,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,z,A,e,B,v,C,D,E,F,G,H,w,x,f,c int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int64
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int64
_=A
d=0
y=m.G0
b=y-32
m.G0=b
if l0&1!=0{g=l1
}else{g=9844351
}
h=Fn37852(m,0,g)
a=m.M
*_i32(a,uint32(b)+8)=h
if h== -1{c=d
}else{if l0&2!=0{i=l1
}else{i=9844351
}
j=Fn37852(m,1,i)
a=m.M
*_i32(a,uint32(b)+12)=j
if j== -1{c=d
}else{if l0&4!=0{k=l1
}else{k=9844351
}
l=Fn37852(m,2,k)
a=m.M
*_i32(a,uint32(b)+16)=l
if l== -1{c=d
}else{if l0&8!=0{n=l1
}else{n=9844351
}
o=Fn37852(m,3,n)
a=m.M
*_i32(a,uint32(b)+20)=o
if o== -1{c=d
}else{if l0&16!=0{p=l1
}else{p=9844351
}
q=Fn37852(m,4,p)
a=m.M
*_i32(a,uint32(b)+24)=q
if q== -1{c=d
}else{if l0&32!=0{r=l1
}else{r=9844351
}
s=Fn37852(m,5,r)
a=m.M
*_i32(a,uint32(b)+28)=s
if s== -1{c=d
}else{I= *_i64(a,uint32(b)+8)
J= *(*int64)(unsafe.Add(a,_consts[164]))
t=b+16
K= *_i64(a,uint32(t))
L= *(*int64)(unsafe.Add(a,_consts[165]))
u=b+24
N= *_i64(a,uint32(u))
O= *(*int64)(unsafe.Add(a,_consts[166]))
if I^J|(K^L)|(N^O)==0{c=26797160
}else{P= *_i64(a,uint32(b)+8)
Q= *(*int64)(unsafe.Add(a,_consts[167]))
R= *_i64(a,uint32(t))
S= *(*int64)(unsafe.Add(a,_consts[168]))
T= *_i64(a,uint32(u))
U= *(*int64)(unsafe.Add(a,_consts[169]))
if P^Q|(R^S)|(T^U)==0{c=26797184
}else{z=int32(*(*uint8)(unsafe.Add(a,_consts[170])))
if z==0{A=28255296
e=9844351
B=Fn37852(m,0,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[171]))=B
v=1
C=Fn37852(m,v,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[172]))=C
D=Fn37852(m,2,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[173]))=D
E=Fn37852(m,3,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[174]))=E
F=Fn37852(m,4,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[175]))=F
G=Fn37852(m,5,e)
a=m.M
*(*int32)(unsafe.Add(a,_consts[176]))=G
*(*uint8)(unsafe.Add(a,_consts[170]))=uint8(v)
H= *(*int32)(unsafe.Add(a,_consts[171]))
*(*int32)(unsafe.Add(a,_consts[177]))=H
}else{}
V= *_i64(a,uint32(b)+8)
W= *(*int64)(unsafe.Add(a,_consts[171]))
w=b+16
X= *_i64(a,uint32(w))
Y= *(*int64)(unsafe.Add(a,_consts[173]))
x=b+24
Z= *_i64(a,uint32(x))
aa= *(*int64)(unsafe.Add(a,_consts[175]))
if V^W|(X^Y)|(Z^aa)==0{c=28255296
}else{ab= *_i64(a,uint32(b)+8)
ac= *(*int64)(unsafe.Add(a,_consts[177]))
ad= *_i64(a,uint32(w))
ae= *(*int64)(unsafe.Add(a,_consts[178]))
af= *_i64(a,uint32(x))
ag= *(*int64)(unsafe.Add(a,_consts[179]))
if ab^ac|(ad^ae)|(af^ag)==0{c=28255320
}else{f=Fn38022(m,24)
a=m.M
if f==0{c=d
}else{ah= *_i64(a,uint32(b)+24)
*_i64(a,uint32(f)+16)=ah
ai= *_i64(a,uint32(b)+16)
*_i64(a,uint32(f)+8)=ai
aj= *_i64(a,uint32(b)+8)
*_i64(a,uint32(f))=aj
c=f
}
}
}
}
}
}
}
}
}
}
}
m.G0=b+32
return c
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
