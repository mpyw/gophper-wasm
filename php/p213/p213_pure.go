//go:build !arm64 && !amd64

package p213
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p212"
"math"
"unsafe"
)
func Fn191(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,W,u,n,X,Y,v,w,Z,x,o,aa,y,z,ab int32
var A,ac,h,B,ad,C,D,E,i,F,b,ae,j,af,G,ag int32
var p,q,H,I,J,k,K,l,L,ah,N,O,P,Q,ai,r int32
var R,aj,S,ak,al,am,T,an,ao,ap,U,V,c,d,e,f int32
var g,aq int32
s=0
t= *_i32(a,uint32(l0)+28)
if t&-2!=2{goto j
}
n=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X==6{goto k
}
v=1
w=Fn11520(m,n,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w!=0{x=w
goto f
}
c=0
d=9
e=n
f=v
g=4
b:Fn11503(m,d,f,c,g,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g:return
j:Fn11502(m,2,3)
a=m.M
W=m.ExcPending
if W==0{u=0
c=u
d=1
e=s
f=s
g=u
goto b
}
a:return
f:o=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa!=6{goto l
}
A= *_i32(a,uint32(o))
if A!=0{h=A
goto h
}
ac= *_i32(a,16)
C=0
D=ac
m:E=0
if t==2{r=E
goto c
}
i=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F==8{goto n
}
N=F
o:if N&255==1{r=E
goto c
}
O=0
P=3
Q= *(*int32)(unsafe.Add(a,_consts[0]))
if Q==O{goto p
}
ai= *_i32(a,uint32(Q)+4)
c=ai+20
d=4
e=i
f=P
g=0
goto b
k:Y= *_i32(a,uint32(n))
x=Y
goto f
i:c=0
d=U
e=o
f=V
g=16
goto b
h:B= *_i32(a,uint32(h)+16)
ad=Fn37997(m,h+20)
a=m.M
if B==ad{C=h
D=B
goto m
}
U=9
V=2
goto i
l:y=2
z=Fn11520(m,o,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if z!=0{h=z
goto h
}
U=9
V=y
goto i
c:R= *_i32(a,uint32(l0)+16)
aj= *(*int32)(unsafe.Add(a,_consts[1]))
if R!=0{goto q
}
S=aj
r:ak=Fn11547(m,l1,S)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto g
}
am= *_i32(a,uint32(l1))
T=20
an=Fn187(m,am-8,C+T,D,x+T,r,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto g
}
Fn13803(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:r=i
goto c
n:b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{goto d
}
ae= *_i32(a,uint32(i))
j= *_i32(a,uint32(ae)+16)
if j==b{goto d
}
af=int32(*_u8(a,uint32(b)+16))
if af&1!=0{goto s
}
J=j
t:k= *_i32(a,uint32(J)+8)
K=base.B2i32(k==b)
if k==b{l=K
goto e
}
if k!=0{J=k
goto t
}
l=K
e:L=l
u:if L!=0{goto d
}
ah=int32(*_u8(a,uint32(l0)+88))
N=ah
goto o
s:G= *_i32(a,uint32(j)+312)
if G==0{goto v
}
ag= *_i32(a,uint32(j)+328)
p=ag
q=G-1
w:H= *_i32(a,uint32(p))
I=base.B2i32(H==b)
if H==b{l=I
goto e
}
if q!=0{p=p+4
q=q-1
goto w
}
l=I
goto e
v:L=0
goto u
p:c=O
d=9
e=i
f=P
g=19
goto b
q:S=R
goto r
}
func Fn192(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,W,u,n,X,Y,v,w,Z,x,o,aa,y,z,ab int32
var A,ac,h,B,ad,C,D,E,i,F,b,ae,j,af,G,ag int32
var p,q,H,I,J,k,K,l,L,ah,N,O,P,Q,ai,r int32
var R,aj,S,ak,al,am,T,an,ao,ap,U,V,c,d,e,f int32
var g,aq int32
s=0
t= *_i32(a,uint32(l0)+28)
if t&-2!=2{goto j
}
n=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X==6{goto k
}
v=1
w=Fn11520(m,n,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w!=0{x=w
goto f
}
c=0
d=9
e=n
f=v
g=4
b:Fn11503(m,d,f,c,g,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g:return
j:Fn11502(m,2,3)
a=m.M
W=m.ExcPending
if W==0{u=0
c=u
d=1
e=s
f=s
g=u
goto b
}
a:return
f:o=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa!=6{goto l
}
A= *_i32(a,uint32(o))
if A!=0{h=A
goto h
}
ac= *_i32(a,16)
C=0
D=ac
m:E=0
if t==2{r=E
goto c
}
i=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F==8{goto n
}
N=F
o:if N&255==1{r=E
goto c
}
O=0
P=3
Q= *(*int32)(unsafe.Add(a,_consts[0]))
if Q==O{goto p
}
ai= *_i32(a,uint32(Q)+4)
c=ai+20
d=4
e=i
f=P
g=0
goto b
k:Y= *_i32(a,uint32(n))
x=Y
goto f
i:c=0
d=U
e=o
f=V
g=16
goto b
h:B= *_i32(a,uint32(h)+16)
ad=Fn37997(m,h+20)
a=m.M
if B==ad{C=h
D=B
goto m
}
U=9
V=2
goto i
l:y=2
z=Fn11520(m,o,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if z!=0{h=z
goto h
}
U=9
V=y
goto i
c:R= *_i32(a,uint32(l0)+16)
aj= *(*int32)(unsafe.Add(a,_consts[2]))
if R!=0{goto q
}
S=aj
r:ak=Fn11547(m,l1,S)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto g
}
am= *_i32(a,uint32(l1))
T=20
an=Fn187(m,am-8,C+T,D,x+T,r,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto g
}
Fn13803(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:r=i
goto c
n:b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{goto d
}
ae= *_i32(a,uint32(i))
j= *_i32(a,uint32(ae)+16)
if j==b{goto d
}
af=int32(*_u8(a,uint32(b)+16))
if af&1!=0{goto s
}
J=j
t:k= *_i32(a,uint32(J)+8)
K=base.B2i32(k==b)
if k==b{l=K
goto e
}
if k!=0{J=k
goto t
}
l=K
e:L=l
u:if L!=0{goto d
}
ah=int32(*_u8(a,uint32(l0)+88))
N=ah
goto o
s:G= *_i32(a,uint32(j)+312)
if G==0{goto v
}
ag= *_i32(a,uint32(j)+328)
p=ag
q=G-1
w:H= *_i32(a,uint32(p))
I=base.B2i32(H==b)
if H==b{l=I
goto e
}
if q!=0{p=p+4
q=q-1
goto w
}
l=I
goto e
v:L=0
goto u
p:c=O
d=9
e=i
f=P
g=19
goto b
q:S=R
goto r
}
func Fn678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var a,r,e,s,t,g,u,v,f,h,w,i,x,j,y,c int32
var k,z,l,n,A,o,p,d,q int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if l4==0{c=a
goto b
}
if uint32(a)<192{c=a
goto b
}
r=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
e=r&63
if a&32==0{goto d
}
if a&16==0{goto e
}
if a&8==0{goto f
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
f=63
h=v&f
w=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
i=w&f
x=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
j=x&f
if a&4==0{goto g
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+5)))
c=y&63|(a<<30&1073741824|e<<24|j<<18|i<<12|h<<6)
b:if l1==2{goto h
}
n=1
switch c-10{case 0,1,2:d=n
goto a
case 3:goto i
default:}
if uint32(c-8232)<2{goto j
}
if c==133{goto k
}
return 0
d:c=a<<6&1984|e
goto b
e:s=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
c=s&63|(a<<12&61440|e<<6)
goto b
f:t=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
g=63
u=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
c=t&g|(a<<18&1835008|e<<12|u&g<<6)
goto b
g:c=a<<24&50331648|e<<18|j<<12|i<<6|h
goto b
c:return q
a: *(*int32)(unsafe.Add(b,uint32(l3)))=d
q=1
goto c
h:k=1
switch c-10{case 0:d=k
goto a
default:q=0
goto c
case 3:}
if uint32(l2-1)<=uint32(l0){d=k
goto a
}
z=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if z==10{goto l
}
l=1
m:d=l
goto a
l:l=2
goto m
j:d=3
goto a
k:if l4!=0{goto n
}
p=1
o:d=p
goto a
i:if uint32(l2-1)<=uint32(l0){d=n
goto a
}
A=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if A==10{goto p
}
o=1
q:d=o
goto a
p:o=2
goto q
n:p=2
goto o
}
func Fn1003(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,A,b,i,j,B,d,C,D,k,l,E,e,f,n,o int32
var p,F,G,q,r,s,t,u,v,w,H,I,J,g,x,K int32
var y,L,N,O,P,Q,R,S,T,U,V int32
var z,W,h int64
c=0
A=m.G0
b=A-288
m.G0=b
*_i32(a,uint32(b)+276)=c
i= *_i32(a,uint32(l0)+28)
if uint32(i-3)<=4294967293{goto h
}
d=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto i
}
k=1
l=Fn11520(m,d,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l!=0{e=l
goto b
}
q=d
r=4
s=k
j:t=9
u=q
v=r
w=s
k:Fn11503(m,t,w,0,v,u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:m.G0=b+288
return
d: *(*int32)(unsafe.Add(a,_consts[3]))=b+16
x=e+20
K= *_i32(a,uint32(e)+16)
y=0
L=Fn1060(m,b+276,x,x+K,y,y,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto l
}
P=Fn1059(m,b+276,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto m
}
Fn11511(m,1,9434711,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:Fn1045(m,b+276)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[3]))=0
goto c
f:J= *(*int32)(unsafe.Add(a,_consts[4]))
g=J
goto d
g:if 2147483648<=uint64(h){goto n
}
g=base.I32_wrap_i64(h)
goto d
o:W= *_i64(a,uint32(b)+280)
h=W
goto g
p:z= *_i64(a,uint32(f))
*_i64(a,uint32(b)+280)=z
h=z
goto g
h:j=1
Fn11502(m,j,2)
a=m.M
B=m.ExcPending
if B==0{t=j
u=c
v=0
w=c
goto k
}
a:return
b:if i==1{goto f
}
f=l0- -64
n=int32(*_u8(a,uint32(l0)+72))
if n==4{goto p
}
o=1
if n==o{goto q
}
p=2
F=Fn11526(m,f,b+280,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto o
}
q=f
r=o
s=p
goto j
i:D= *_i32(a,uint32(d))
e=D
goto b
q: *_i64(a,uint32(b)+280)=0
goto f
n: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9102204,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
l:Fn11511(m,1,9057686,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
m:R= *_i32(a,uint32(b)+276)
S=Fn1051(m,R,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=S
goto e
}
func Fn1156(m*base.Module,l0 int32){a:=m.M
var o,b,p,q,r,s,t,u,v,w,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S,T int32
var U,V,W,X,g,Y,h,Z,i,e,c,aa,ab,j,ac,k int32
var ad,l,f,d,ae,n,af,ag,ah int32
_,_,_,_,_,_,_,_,_,_,_,_=q,t,w,z,C,F,I,L,P,S,V,ag
o=m.G0
b=o-192
m.G0=b
p= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+176)=1
q=Fn25061(m,p,43,b+176)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+160)=0
t=Fn25061(m,s,41,b+160)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+144)=l0+192
w=Fn25061(m,v,10010,b+144)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+128)=697
z=Fn25061(m,y,20011,b+128)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+112)=l0
C=Fn25061(m,B,10001,b+112)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+96)=698
F=Fn25061(m,E,20012,b+96)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+80)=l0
I=Fn25061(m,H,10009,b+80)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=699
L=Fn25061(m,K,20079,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=l0
P=Fn25061(m,O,10029,b+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=120
S=Fn25061(m,R,92,b+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=20
V=Fn25061(m,U,68,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[5]))
g=Fn13251(m,X,8943049,14)
a=m.M
if g!=0{goto c
}
e=0
d:if e!=0{goto e
}
c=0
f:if c!=0{goto g
}
h:ab= *(*int32)(unsafe.Add(a,_consts[5]))
j=Fn13251(m,ab,8701733,11)
a=m.M
if j!=0{goto i
}
f=0
j:if f!=0{goto k
}
d=0
l:if d==0{goto b
}
ae=int32(*_u8(a,uint32(d)))
if ae==0{goto b
}
n=d
m:af= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=n
ag=Fn25061(m,af,10065,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:m.G0=b+192
return
a:return
c:Y= *_i32(a,uint32(g))
h= *_i32(a,uint32(Y+20))
Z= *(*int32)(unsafe.Add(a,_consts[6]))
if h!=0{goto n
}
i=Z
o:e=i
goto d
n:i=h
goto o
e:c=e+20
goto f
g:aa=int32(*_u8(a,uint32(c)))
if aa!=0{n=c
goto m
}
goto h
i:ac= *_i32(a,uint32(j))
k= *_i32(a,uint32(ac+20))
ad= *(*int32)(unsafe.Add(a,_consts[6]))
if k!=0{goto p
}
l=ad
q:f=l
goto j
p:l=k
goto q
k:d=f+20
goto l
}
func Fn1325(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,b,R,S,T,i,t,U,V,W,u,v,d,w,x,e int32
var f,y,z,j,X,A,B,Y,C,Z,g,r,D,E,F,h int32
var k,G,H,I,aa,ab,l,ac,J,K,ad,ae,af,ag,L,N int32
var ah,ai,n,aj,ak,al,O,am,an,ao,ap,aq,ar int32
var o,p,s,as,q,P,Q int64
c=m.G0
b=c+ -64
m.G0=b
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=c+ -28
*_i32(a,uint32(b)+24)=c+ -4
*_i32(a,uint32(b)+20)=c+ -24
*_i32(a,uint32(b)+16)=c+ -16
S=Fn11538(m,R,8571139,c+-48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(i-16))
if t==0{goto i
}
u= *_i32(a,uint32(t))
v= *_i32(a,uint32(u)+40)
if v!=0{goto j
}
d=9844351
k:w=0
if d==w{goto l
}
x=int32(*_u8(a,uint32(d)))
if x==0{goto m
}
e=d
f=x
y=w
n:z=e+1
if 0<=base.I32_extend8_s(f){g=z
goto d
}
j= -1
X=int32(*_i8(a,uint32(z)))
if-65<X{h=j
goto c
}
A=e+2
B=224
if f&B!=B{g=A
goto d
}
Y=int32(*_i8(a,uint32(A)))
if-65<Y{h=j
goto c
}
C=240
if f&C==C{goto o
}
g=e+3
d:r=y+1
D=int32(*_u8(a,uint32(g)))
if D!=0{e=g
f=D
y=r
goto n
}
E=0
if E<r{goto p
}
F=E
q:h=F
c:k=h
e:o= *_i64(a,uint32(b)+48)
if 2147483647<uint64(o){goto f
}
p= *_i64(a,uint32(b)+40)
if 2147483647<p{goto f
}
s=base.I64_extend_i32_s(k)
if o<=s{goto r
}
f:G= *_i32(a,uint32(i-12))
if G!=0{goto s
}
t:I=10401464
u:aa=int32(*_u8(a,uint32(I)+9))
Fn1428(m,1,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b- -64
return
a:return
i:U= *_i32(a,uint32(i)+16)
V= *_i32(a,uint32(U)+4)
*_i32(a,uint32(b))=V
Fn13876(m,0,9202913,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j:d=v
goto k
l:k= -1
goto e
m:k=0
goto e
o:if f&248!=240{h=j
goto c
}
Z=int32(*_i8(a,uint32(e)+3))
if-65<Z{h=j
goto c
}
g=e+4
goto d
p:F=r
goto q
r:if 0<=p{goto g
}
l= *_i32(a,uint32(i-12))
if l!=0{goto v
}
w:if l!=0{goto x
}
y:K=10401464
z:ad=int32(*_u8(a,uint32(K)+9))
Fn1428(m,1,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:H= *_i32(a,uint32(G)+4)
if H!=0{I=H
goto u
}
goto t
g:if o==0{goto A
}
af=Fn15601(m,d,0,base.I32_wrap_i64(o))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
as= *_i64(a,uint32(b)+48)
L=af
q=as
B:if q<s{goto C
}
n=0
D:aj= *_i32(a,uint32(b)+60)
ak=Fn15592(m,L,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
O=Fn15592(m,ak,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn15427(m,u,O)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if n!=0{goto E
}
h:aq= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aq].(func(*base.Module,int32))(m,O)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if l2==0{goto b
}
*_i32(a,uint32(l1)+8)=3
goto b
v:ac=int32(*_u8(a,uint32(l)+24))
if ac==2{goto g
}
goto w
x:J= *_i32(a,uint32(l)+4)
if J!=0{K=J
goto z
}
goto y
A:L=0
q=0
goto B
C:N=base.I32_wrap_i64(q)
P=s-q
if P<p&4294967295{goto F
}
Q=p
G:ah=Fn15601(m,d,N+base.I32_wrap_i64(Q),k-N)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=ah
goto D
F:Q=P
goto G
E:ao= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ao].(func(*base.Module,int32))(m,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto h
goto h
}
func Fn1371(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,J,K,L,b,N,o,O,e,p,q,r,P,Q,d,f int32
var R,S,s,t,T,g,h,i,j,U,u,k,l,v,V,W int32
var X,w,x,y,Y,Z,aa,n,z,A,B,C,ab,ac,ad,ae int32
var D,af,ag,ah,ai,aj,E,F,ak,al,am,G,H,I,an,ao int32
var ap,aq,ar,as,at,au int32
c=0
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
b=L-16
m.G0=b
N= *_i32(a,uint32(l0)+28)
if N!=2{goto i
}
e=l0+48
p=int32(*_u8(a,uint32(l0)+56))
if p!=6{goto j
}
Q= *_i32(a,uint32(e))
d=Q
b:f=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==6{goto k
}
s=2
t=Fn11520(m,f,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{u=t
goto c
}
g=4
h=f
i=s
j=9
d:Fn11503(m,j,i,0,g,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:m.G0=b+16
return
h:base.Wasm_trap_unreachable()
for{}
c:k= *_i32(a,uint32(l0)+16)
l=k-16
v= *_i32(a,uint32(l))
if v==0{goto l
}
w= *_i32(a,uint32(v))
x=0
*_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+8)=x
y=Fn1778(m,d,u,b+12,b+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if y==0{goto m
}
G= *_i32(a,uint32(k-12))
if G!=0{goto n
}
f:I=10401464
o:an=int32(*_u8(a,uint32(I)+9))
Fn1428(m,y,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
aq= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aq].(func(*base.Module,int32))(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
g:as= *_i32(a,uint32(b)+8)
at= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[at].(func(*base.Module,int32))(m,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto e
i:o=2
Fn11502(m,o,o)
a=m.M
O=m.ExcPending
if O==0{g=c
h=c
i=c
j=1
goto d
}
a:return
j:q=1
if p==q{d=c
goto b
}
r=Fn11520(m,e,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r!=0{d=r
goto b
}
g=5
h=e
i=q
j=9
goto d
k:S= *_i32(a,uint32(f))
u=S
goto c
l:V= *_i32(a,uint32(k)+16)
W= *_i32(a,uint32(V)+4)
*_i32(a,uint32(b))=W
Fn13876(m,0,9202913,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
m:Z= *_i32(a,uint32(l)+4)
aa= *_i32(a,uint32(Z)+12)
n= *_i32(a,uint32(b)+8)
if n==0{goto p
}
z=Fn37997(m,n)
a=m.M
A=0
if A<z{goto q
}
B=A
r:C=B
s:ab=Fn1573(m,aa+8,n,C,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(w)+80)
ae= *_i32(a,uint32(b)+12)
D=Fn15102(m,ad,ae,-1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D==0{goto t
}
ah= *_i32(a,uint32(b)+12)
ai= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ai].(func(*base.Module,int32))(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
E=D
u:F=Fn15379(m,w,ab,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if F==0{goto v
}
Fn1735(m,F,l1,l)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto g
p:C=0
goto s
q:B=z
goto r
t:ag= *_i32(a,uint32(b)+12)
E=ag
goto u
v:Fn1428(m,11,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto g
n:H= *_i32(a,uint32(G)+4)
if H!=0{I=H
goto o
}
goto f
goto f
}
func Fn1731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aq,ar,as,c,x,f,at,y,z,au,N,A,O,i,j,P int32
var av,aw,Q,B,R,C,k,ax,D,ay,S,E,T,l,n,U int32
var az,aA,V,F,W,G,o,aB,p,aC,X,aD,Y,Z,aE,aF int32
var g,q,aa,aG,r,aH,ab,aI,aJ,aK,aL,e,aM,ac,ad,ae int32
var s,aN,af,aO,ag,ah,aP,aQ,h,t,ai,aR,u,aS,aj,aT int32
var aU,aV,aW,d,b,v,aX,aY,ak,aZ,H,a0,a1,a2,a3,a4 int32
var I,a5,a6,a7,al,a8,am,a9,J,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,an,bj,bk,bl,w int32
var ao,bm,bn,K,bo,ap,bp,bq,L,br int64
_,_,_=bh,bm,bp
aq=m.G0
ar=m.G4
if aq-ar<65536{goto t
}
as=m.G0
c=as-16
m.G0=c
x=l0-8
f= *_i32(a,uint32(x))
if f==0{goto d
}
if l3!=0{goto u
}
ap= *_i64(a,uint32(l1)+8)
if ap==0{goto v
}
L=ap
w:D= *_i32(a,uint32(f)+16)
ay= *_i32(a,uint32(f)+12)
S= *_i32(a,uint32(D+(ay|base.I32_wrap_i64(L))<<2))
if S== -1{goto x
}
E=S+D
T= *_i32(a,uint32(E)+24)
if T==l1{G=E
goto k
}
l=E
n=T
y:br= *_i64(a,uint32(l)+16)
if br!=L{goto e
}
if n==0{goto e
}
U= *_i32(a,uint32(n)+16)
az= *_i32(a,uint32(l1)+16)
if U!=az{goto e
}
aA=Fn37983(m,n+20,l1+20,U)
a=m.M
if aA==0{G=l
goto k
}
e:V= *_i32(a,uint32(l)+12)
if V== -1{goto z
}
F=V+D
W= *_i32(a,uint32(F)+24)
if W!=l1{l=F
n=W
goto y
}
G=F
k:o=G
l:if o==0{goto d
}
aB= *_i32(a,uint32(o))
p= *_i32(a,uint32(l0)+16)
aC=m.G0
X=aC-16
m.G0=X
aD= *_i32(a,uint32(p)+128)
if aD!=0{goto A
}
B:Z=0
aE=int32(*_u8(a,uint32(l1)+20))
if aE!=0{e=Z
goto a
}
aF= *_i32(a,uint32(l1)+16)
if aF==0{e=Z
goto a
}
e= -1
a:m.G0=X+16
b=e
v=aB
m:aX= *_i32(a,uint32(v)+4)
if aX==0{goto C
}
am= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+8)=am
a9= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+4)=a9
J= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=J
if am&65280!=0{goto D
}
E:bb= *(*int32)(unsafe.Add(a,_consts[8]))
bc= *_i32(a,uint32(bb)+12)
bd= *_i32(a,uint32(bc)+4)
be=Fn12057(m,b,c,int32(uint32(bd)>>31))
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be==0{goto F
}
bg= *_i32(a,uint32(v)+4)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,l0-16,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
an=l2
G:Fn13803(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
w=an
f:m.G0=c+16
return w
t:base.Wasm_trap_unreachable()
for{}
d:bk=Fn13558(m,l0,l1,l2,l3)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
w=bk
goto f
n:s= *_i32(a,uint32(l0)+16)
aN=m.G0
af=aN-16
m.G0=af
aO= *_i32(a,uint32(s)+128)
if aO!=0{goto H
}
I:ah=0
aP=int32(*_u8(a,uint32(l1)+20))
if aP!=0{d=ah
goto c
}
aQ= *_i32(a,uint32(l1)+16)
if aQ==0{d=ah
goto c
}
d= -1
c:m.G0=af+16
*_i32(a,uint32(l3)+8)=d
b=d
v=ae
goto m
J:ad= *_i32(a,uint32(l3)+8)
if ad!=0{b=ad
v=y
goto m
}
ae=y
goto n
K:aM= *_i32(a,uint32(x))
ac= *_i32(a,uint32(k))
*_i32(a,uint32(l3)+8)=0
*_i32(a,uint32(l3)+4)=ac
*_i32(a,uint32(l3))=aM
ae=ac
goto n
u:at= *_i32(a,uint32(l3))
if f==at{goto L
}
M:ao= *_i64(a,uint32(l1)+8)
if ao==0{goto N
}
K=ao
O:z= *_i32(a,uint32(f)+16)
au= *_i32(a,uint32(f)+12)
N= *_i32(a,uint32(z+(au|base.I32_wrap_i64(K))<<2))
if N== -1{goto P
}
A=N+z
O= *_i32(a,uint32(A)+24)
if O==l1{C=A
goto o
}
i=A
j=O
Q:bo= *_i64(a,uint32(i)+16)
if bo!=K{goto g
}
if j==0{goto g
}
P= *_i32(a,uint32(j)+16)
av= *_i32(a,uint32(l1)+16)
if P!=av{goto g
}
aw=Fn37983(m,j+20,l1+20,P)
a=m.M
if aw==0{C=i
goto o
}
g:Q= *_i32(a,uint32(i)+12)
if Q== -1{goto R
}
B=Q+z
R= *_i32(a,uint32(B)+24)
if R!=l1{i=B
j=R
goto Q
}
C=B
o:k=C
p:if k!=0{goto K
}
ax= *_i32(a,uint32(x))
*_i64(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=ax
goto d
L:y= *_i32(a,uint32(l3)+4)
if y!=0{goto J
}
goto M
N:bm=Fn13772(m,l1)
a=m.M
bn= *_i64(a,uint32(l1)+8)
K=bn
goto O
P:k=0
goto p
R:k=0
goto p
v:bp=Fn13772(m,l1)
a=m.M
bq= *_i64(a,uint32(l1)+8)
L=bq
goto w
x:o=0
goto l
z:o=0
goto l
S:g= *_i32(a,uint32(Y))
q= *_i32(a,uint32(g)+4)
if q&14==0{goto h
}
aa= *(*int32)(unsafe.Add(a,_consts[9]))
if aa==0{goto T
}
r=aa
U:aH= *_i32(a,uint32(g)+20)
if aH==r{goto h
}
if q&8!=0{goto V
}
W:if q&4!=0{goto X
}
aJ= *_i32(a,uint32(g)+32)
aK= *_i32(a,uint32(aJ)+20)
aL=Fn13547(m,aK,r)
a=m.M
if aL==0{goto q
}
h:e=g
goto a
A:Y=Fn13325(m,p+104,l1)
a=m.M
if Y!=0{goto S
}
goto B
q:e= -1
goto a
T:aG=Fn12017(m)
a=m.M
r=aG
goto U
V:ab=Fn13546(m,r,p,l1)
a=m.M
if ab!=0{goto Y
}
if q&1!=0{goto h
}
goto W
Y:e=ab
goto a
X:aI= *_i32(a,uint32(g)+20)
if aI!=p{e=0
goto a
}
goto q
Z:h= *_i32(a,uint32(ag))
t= *_i32(a,uint32(h)+4)
if t&14==0{goto i
}
ai= *(*int32)(unsafe.Add(a,_consts[9]))
if ai==0{goto aa
}
u=ai
ab:aS= *_i32(a,uint32(h)+20)
if aS==u{goto i
}
if t&8!=0{goto ac
}
ad:if t&4!=0{goto ae
}
aU= *_i32(a,uint32(h)+32)
aV= *_i32(a,uint32(aU)+20)
aW=Fn13547(m,aV,u)
a=m.M
if aW==0{goto r
}
i:d=h
goto c
H:ag=Fn13325(m,s+104,l1)
a=m.M
if ag!=0{goto Z
}
goto I
r:d= -1
goto c
aa:aR=Fn12017(m)
a=m.M
u=aR
goto ab
ac:aj=Fn13546(m,u,s,l1)
a=m.M
if aj!=0{goto af
}
if t&1!=0{goto i
}
goto ad
af:d=aj
goto c
ae:aT= *_i32(a,uint32(h)+20)
if aT!=s{d=0
goto c
}
goto r
C:if b==0{goto j
}
aY=int32(*_u8(a,uint32(b)+5))
if aY&28==0{goto j
}
ak= *(*int32)(unsafe.Add(a,_consts[9]))
if ak==0{goto ag
}
H=ak
ah:a0= *_i32(a,uint32(b)+20)
if H==a0{goto ai
}
a1=int32(*_u8(a,uint32(b)+5))
if a1&8==0{goto aj
}
a2= *_i32(a,uint32(b)+32)
a3= *_i32(a,uint32(a2)+20)
a4=Fn13547(m,a3,H)
a=m.M
I=a4
s:if I!=0{goto j
}
Fn12056(m,b,8411328)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
w=28089064
goto f
j:a6= *_i32(a,uint32(l0)+16)
a7= *_i32(a,uint32(a6)+4)
al=20
Fn12053(m,a7+al,l1+al)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
w=28089064
goto f
ag:aZ=Fn12017(m)
a=m.M
H=aZ
goto ah
ai:I=1
goto s
aj:I=0
goto s
b:return 0
D:ba= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ba+1
goto E
F:an=28089064
goto G
}
func Fn1753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var L,e,N,O,w,P,c,x,y,Q,f,z,d,o,j,R int32
var p,q,i,A,r,B,C,D,s,S,E,F,G,T,g,U int32
var k,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,h int32
var H,t,I,u,l,al,n,am int64
var b,J,v,K float64
L=m.G0
e=L-16
m.G0=e
if l1==0{goto g
}
c= *_i32(a,uint32(l0-16))
x=int32(*_u8(a,uint32(l1)+8))
if x==10{goto h
}
f=l1
z=x
i:switch z&255-4{case 0:goto j
case 1:goto k
case 2:goto l
default:}
af= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(af)+4)
Fn13877(m,ag,f,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=0
b:m.G0=e+16
return h
g:N= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(N)+4)
*_i32(a,uint32(e))=O
w=0
Fn13876(m,w,9202082,e)
a=m.M
P=m.ExcPending
if P==0{h=w
goto b
}
a:return 0
m:am= *_i64(a,uint32(e)+8)
ai= *_i32(a,uint32(c)+52)
aj= *_i32(a,uint32(ai)+4)
m.T0[aj].(func(*base.Module,int32,int64,int32))(m,c,am,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=l3
goto b
k:Z= *_i32(a,uint32(c)+52)
aa= *_i32(a,uint32(Z)+4)
b= *_f64(a,uint32(f))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto n
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto o
}
n=base.I64_trunc_sat_f64_s(b)
f:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(b,base.F64_convert_i64_s(n))!=0{goto d
}
Fn13652(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:m.T0[aa].(func(*base.Module,int32,int64,int32))(m,c,n,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h=l3
goto b
j:al= *_i64(a,uint32(f))
W= *_i32(a,uint32(c)+52)
X= *_i32(a,uint32(W)+4)
m.T0[X].(func(*base.Module,int32,int64,int32))(m,c,al,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=l3
goto b
l:d= *_i32(a,uint32(f))
o=int32(*_i8(a,uint32(d)+20))
if 57<o{k=d
goto e
}
j= *_i32(a,uint32(d)+16)
if o<=47{goto p
}
q:p=d+20
q=e+8
i=0
A=int32(*_u8(a,uint32(p)))
r=base.B2i32(A==45)
B=p+r
H=int64(*_i8(a,uint32(B)))
if base.B2i32(1<uint32(j))&base.B2i32(H==48)!=0{g=i
goto c
}
if 19<j-r{g=i
goto c
}
t=H-48
*_i64(a,uint32(q))=t
if A==45{goto r
}
C=1
s:if j!=C{goto t
}
l=t
u:T=int32(*_u8(a,uint32(p)))
if T==45{goto v
}
if l<0{g=i
goto c
}
w:g=1
c:if g!=0{goto m
}
U= *_i32(a,uint32(f))
k=U
e:Fn1674(m,c,k,0,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=l3
goto b
h:y= *_i32(a,uint32(l1))
Q=int32(*_u8(a,uint32(y)+16))
f=y+8
z=Q
goto i
p:if o!=45{k=d
goto e
}
R=int32(*_u8(a,uint32(d)+21))
if uint32((R-58)&255)<246{k=d
goto e
}
goto q
r:C=2
goto s
t:D=r^ -1+j
I=t
s=B+1
x:S=int32(*_u8(a,uint32(s)))
E=S-48
if 9<uint32(E&255){g=i
goto c
}
u=I*10+base.I64_extend_i32_u(E)&255
*_i64(a,uint32(q))=u
F=1
G=D-F
if G!=0{D=G
I=u
s=s+F
goto x
}
l=u
goto u
v:if l-1<0{g=i
goto c
}
*_i64(a,uint32(q))=0-l
goto w
n:Fn13653(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=0
goto f
o:Fn13653(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
J=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),J)),b)
if base.F64_lt(v,float64(0))!=0{goto y
}
K=v
z:n=base.I64_trunc_sat_f64_u(K)
goto f
y:K=base.F64_add(v,J)
goto z
}
func Fn2079(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,o,p,q,r,s,t,u,v,i,w,x,h,j,y,k int64
var l int64
var z,b,A,B,C,D,E,F,n,e,G,f,H,d,I,g int32
var J,K,L,N,O int32
c=0
z=m.G0
b=z-160
m.G0=b
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=c
*_i64(a,uint32(b)+88)=c
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
B=Fn11538(m,A,8869253,b+80)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!= -1{goto c
}
d:m.G0=b+160
return
a:return
c:D= *_i32(a,uint32(l0)+16)
Fn1922(m,D-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+16)
n=8
e= *_i32(a,uint32(F-n))
o= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=o
p= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=p
q= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=q
r= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=r
s= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=s
t= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=t
u= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=u
v= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=v
G= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=G
f=b+32
H=m.G0
d=H-16
m.G0=d
i= *_i64(a,uint32(e)+32)
if i<=0{goto b
}
w= *_i64(a,uint32(e)+8)
x= *_i64(a,uint32(e)+16)
h=x
j=i
e: *_i32(a,uint32(f)+36)=1
I= *_i32(a,uint32(e))
g=I+base.I32_wrap_i64(h&(w+4294967295))<<4
*_i32(a,uint32(f)+28)=g
*_i32(a,uint32(f)+24)=d
J=Fn12021(m,f,b+n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto b
}
L=int32(*_u8(a,uint32(d)+8))
if L==0{goto b
}
Fn13803(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
y= *_i64(a,uint32(d))
O= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=O
*_i64(a,uint32(g))=y
k=1
l=j-k
if l!=0{h=h+k
j=l
goto e
}
b:m.G0=d+16
goto d
}
func Fn2238(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,u,b,v,w,x,i,j,y,z,A,B,c,k,C,D int32
var E,F,l,G,n,H,I,J,o,p,K,g,q,L,r,N int32
var h,O,d,e,P,s,Q int32
var t,R int64
f=0
u=m.G0
b=u-48
m.G0=b
*_i32(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=f
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=x
i=16
*_i32(a,uint32(b+i))=b+28
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+32
if w==8{goto c
}
j=f
d:y=Fn11539(m,v,j,9600442,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+44)
B= *_i32(a,uint32(A))
c= *_i32(a,uint32(B-8))
if c==0{goto e
}
D= *_i32(a,uint32(b)+40)
E= *_i32(a,uint32(D)+16)
if E==0{goto f
}
n= *_i32(a,uint32(b)+28)
if n!=0{goto g
}
o= *(*int32)(unsafe.Add(a,_consts[11]))
if o!=0{q=o
goto h
}
p=Fn11243(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[11]))=p
g=p
i:if g==0{goto b
}
q=g
h:if c==0{goto j
}
L= *_i32(a,uint32(c)+40)
r=L
k:t= *_i64(a,uint32(b)+32)
if t!=0{goto l
}
m:N= *_i32(a,uint32(b)+40)
h=Fn2239(m,c,N,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
R= *_i64(a,uint32(b)+32)
if R!=0{goto n
}
o:if h==0{goto p
}
d=Fn37997(m,h)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
s=e+20
if d!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
Q=0
*_u8(a,uint32(d+s))=uint8(Q)
b:m.G0=b+48
return
c:j=l0+i
goto d
a:return
e:k=0
Fn13876(m,k,8521324,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
f:F=int32(*_u8(a,uint32(l0)+24))
if F==8{goto s
}
l=2
t:Fn11516(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
s:l=1
goto t
g:H= *(*int32)(unsafe.Add(a,_consts[12]))
I=Fn13505(m,n,8450230,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=I
goto i
j:r= -1
goto k
l:if c==0{goto u
}
*_i32(a,uint32(c)+40)=base.I32_wrap_i64(t)
u:goto m
n:if c==0{goto v
}
*_i32(a,uint32(c)+40)=r
v:goto o
p: *_i32(a,uint32(l1)+8)=2
goto b
q:base.MemoryCopy(m,s,h,d)
goto r
}
func Fn2314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var n,c,o,p,q,r,s,t,u,v,w,x,y,d,z,A int32
var B,C,D,E,F,G,g,h,k,H,i,j,l,I,e,J int32
var K,f int32
b= *_i64(a,uint32(l1)+24)
n=int32(*_u8(a,uint32(l1)))
if n&8!=0{goto e
}
if b!=0{goto f
}
g:J=int32(*_u8(a,uint32(l1)+9))
if J&64==0{goto d
}
h:K= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=K^ -1
d:f=0
c:return f
e:if b!=0{goto i
}
j:z=int32(*_u8(a,uint32(l1)+9))
if z&64!=0{goto h
}
goto d
i:c=base.I32_wrap_i64(b)
o=int32(*_u8(a,uint32(l1)+9))
switch o&7-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
default:}
p= *_i32(a,uint32(l0))
d=p&c
a: *_i32(a,uint32(l0))=d
goto j
q:if c==0{goto r
}
x= *_i32(a,uint32(l0))
y=base.I32_rem_u_s(x,c)
d=y
goto a
p:if c==0{goto s
}
v= *_i32(a,uint32(l0))
w=base.I32_div_u_s(v,c)
d=w
goto a
o:u= *_i32(a,uint32(l0))
d=u*c
goto a
n:t= *_i32(a,uint32(l0))
d=t-c
goto a
m:s= *_i32(a,uint32(l0))
d=s+c
goto a
l:r= *_i32(a,uint32(l0))
d=r^c
goto a
k:q= *_i32(a,uint32(l0))
d=q|c
goto a
s:return-1
r:return-1
f:A=int32(*_u8(a,uint32(l1)+9))
switch A&7-1{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
default:}
B= *_i32(a,uint32(l0))
e=B&base.I32_wrap_i64(b)
b: *_i32(a,uint32(l0))=e
goto g
z:i= -1
j=base.I32_wrap_i64(b)
l= *_i32(a,uint32(l0))
if base.B2i32(j==i)&base.B2i32(l== -2147483648)!=0{f=i
goto c
}
if j==0{f=i
goto c
}
I=base.I32_rem_s(l,j)
e=I
goto b
y:g= -1
h=base.I32_wrap_i64(b)
k= *_i32(a,uint32(l0))
if base.B2i32(h==g)&base.B2i32(k== -2147483648)!=0{f=g
goto c
}
if h==0{f=g
goto c
}
H=base.I32_div_s(k,h)
e=H
goto b
x:G= *_i32(a,uint32(l0))
e=G*base.I32_wrap_i64(b)
goto b
w:F= *_i32(a,uint32(l0))
e=F-base.I32_wrap_i64(b)
goto b
v:E= *_i32(a,uint32(l0))
e=E+base.I32_wrap_i64(b)
goto b
u:D= *_i32(a,uint32(l0))
e=D^base.I32_wrap_i64(b)
goto b
t:C= *_i32(a,uint32(l0))
e=C|base.I32_wrap_i64(b)
goto b
}
func Fn2377(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,n,c,o,p,q,r,s,t,b,u,v,w,x,y,f int32
var z,A,B,C,D,g,h,i,j,E,F,G,k,l,d,H int32
var I int32
_=v
e=0
n=m.G0
c=n-48
m.G0=c
o= *_i32(a,uint32(l0)+28)
p= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(c)+20)=p
*_i32(a,uint32(c)+16)=c+44
*_i32(a,uint32(c)+24)=c+40
*_i32(a,uint32(c)+28)=c+36
q=Fn11538(m,o,8603560,c+16)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
s= *_i32(a,uint32(c)+44)
t= *_i32(a,uint32(s))
b= *_i32(a,uint32(t-8))
if b==0{goto f
}
x= *_i32(a,uint32(c)+40)
y= *_i32(a,uint32(c)+36)
if b==0{d=e
goto b
}
f= *_i32(a,uint32(b)+uint32(_consts[14]))
if f!=0{goto g
}
h:A=Fn2415(m,b,9310163,3,x,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{d=e
goto b
}
*_i32(a,uint32(b)+144)=0
C=Fn2408(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{d=e
goto b
}
g=b+148
i:h=int32(*_u8(a,uint32(g)))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+149))
if 9<uint32((i-48)&255){goto d
}
j=int32(*_u8(a,uint32(b)+150))
if 9<uint32((j-48)&255){goto d
}
E=int32(*_u8(a,uint32(b)+151))
if E==32{goto j
}
d:F=Fn2408(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto i
}
d=e
b:if d==0{goto k
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
f:u= *(*int32)(unsafe.Add(a,_consts[15]))
v=Fn11970(m,u,9048492,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
g:Fn11415(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[14]))=0
goto h
j:k=h*100+i*10+j-5328
*_i32(a,uint32(b)+144)=k
base.MemoryCopy(m,g,b+152,int32(4092))
l= *_i32(a,uint32(b)+uint32(_consts[16]))
if l!=0{goto l
}
m:d=base.B2i32(k==250)
goto b
l: *_i32(a,uint32(b)+uint32(_consts[16]))=l-4
goto m
k:H=int32(*_u8(a,uint32(b)+148))
if H!=0{goto n
}
e: *_i32(a,uint32(l1)+8)=2
goto c
n: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto e
goto e
}
func Fn2430(m*base.Module,l0 int32)int32{a:=m.M
var r,b,s,e,t,u,v,f,w,x,g,h,y,z,i,A int32
var j,B,C,D,E,F,G,H,I,J,K,L,N,k,l,n int32
var o,O,P,Q,d,p,R,S,q,c int32
r=m.G0
b=r-272
m.G0=b
s=int32(*_u8(a,uint32(l0)+uint32(_consts[17])))
if s==1{goto e
}
u= *_i32(a,uint32(l0)+uint32(_consts[18]))
v= *_i32(a,uint32(u)+4)
f=Fn2413(m,v,2,1000)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f<=0{goto f
}
j=1
*_u8(a,uint32(l0)+uint32(_consts[17]))=uint8(j)
B= *_i32(a,uint32(l0)+uint32(_consts[18]))
C= *_i32(a,uint32(l0)+uint32(_consts[19]))
D= *_i32(a,uint32(l0)+uint32(_consts[20]))
E=Fn2425(m,l0,B,C,D,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
G= *_i32(a,uint32(l0)+uint32(_consts[19]))
H=Fn11213(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto g
}
Fn2411(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
L=Fn2408(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto c
}
k=l0+148
h:l=int32(*_u8(a,uint32(k)))
if 9<uint32((l-48)&255){goto d
}
n=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((n-48)&255){goto d
}
o=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((o-48)&255){goto d
}
O=int32(*_u8(a,uint32(l0)+151))
if O==32{goto i
}
d:P=Fn2408(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto h
}
c:Fn2411(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=0
*_u16(a,uint32(l0)+uint32(_consts[21]))=uint16(q)
c=q
b:m.G0=b+272
return c
e:e=0
Fn10898(m,e,2,8901525,e)
a=m.M
t=m.ExcPending
if t==0{c=0
goto b
}
a:return 0
f:if f!=0{goto j
}
g=73
*(*int32)(unsafe.Add(a,_consts[22]))=g
h=g
k:y=Fn10949(m,h,b+16,256)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b))=y
i=2
Fn10898(m,0,i,8635152,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=i
goto b
j:x= *(*int32)(unsafe.Add(a,_consts[22]))
h=x
goto k
g:J=0
*_u8(a,uint32(l0)+uint32(_consts[17]))=uint8(J)
c=2
goto b
i:d=l*100+n*10+o-5328
*_i32(a,uint32(l0)+144)=d
base.MemoryCopy(m,k,l0+152,int32(4092))
p= *_i32(a,uint32(l0)+uint32(_consts[16]))
if p!=0{goto l
}
m:if base.B2i32(d!=250)&base.B2i32(d!=226)!=0{goto c
}
R=0
*_u16(a,uint32(l0)+uint32(_consts[21]))=uint16(R)
c=1
goto b
l: *_i32(a,uint32(l0)+uint32(_consts[16]))=p-4
goto m
}
func Fn2555(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,I,j,J,v,K,k,c,L,N,l,O,w,P,p,q int32
var x,y,z,n,A,o,B,Q,r,C,R,s,S,D,T,U int32
var t,V,E,W,e,f,g,h,i,X,Y,Z,aa,b,ab,ac int32
var ad,F int32
var ae,af,ag,ah,ai int64
var aj,u,G float64
var H float32
d=0
I=m.G0
j=I-16
m.G0=j
J= *_i32(a,uint32(l0)+28)
if J!=3{goto g
}
k=l0+48
c= *(*int32)(unsafe.Add(a,_consts[23]))
L=int32(*_u8(a,uint32(l0)+56))
if L==8{goto h
}
r=c
i:C=1
if r==0{goto j
}
R= *_i32(a,uint32(r)+4)
e=0
f=k
g=C
h=R+20
i=3
a:Fn11503(m,i,g,h,e,f)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
k:m.G0=j+16
return
e:Y= *_i32(a,uint32(k))
Z= *_i32(a,uint32(Y-8))
aa=m.G0
b=aa-48
m.G0=b
af= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(b)+16)=af
ab= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+32)=ab
ag= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(b)+24)=ag
ah= *(*int64)(unsafe.Add(a,_consts[27]))
*_i64(a,uint32(b)+8)=ah
ai= *(*int64)(unsafe.Add(a,_consts[28]))
*_i64(a,uint32(b))=ai
H=base.F32_demote_f64(G)
*_f32(a,uint32(b)+16)=H
ac=Fn2582(m,Z,b,base.F32_add(H,float32(8)),float32(0))
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
m.G0=b+48
if ac==1{goto l
}
F=2
m: *_i32(a,uint32(l1)+8)=F
goto k
g:v=3
Fn11502(m,v,v)
a=m.M
K=m.ExcPending
if K==0{e=0
f=d
g=d
h=d
i=1
goto a
}
b:return
c:s=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==4{goto n
}
D=2
T=Fn11526(m,s,j+8,D)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T!=0{goto f
}
e=0
f=s
g=D
h=d
i=9
goto a
h:if c==0{goto c
}
N= *_i32(a,uint32(k))
l= *_i32(a,uint32(N)+16)
if l==c{goto c
}
O=int32(*_u8(a,uint32(c)+16))
if O&1!=0{goto o
}
z=l
p:n= *_i32(a,uint32(z)+8)
A=base.B2i32(n==c)
if n==c{o=A
goto d
}
if n!=0{z=n
goto p
}
o=A
d:B=o
q:if B!=0{goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[23]))
r=Q
goto i
o:w= *_i32(a,uint32(l)+312)
if w==0{goto r
}
P= *_i32(a,uint32(l)+328)
p=P
q=w-1
s:x= *_i32(a,uint32(p))
y=base.B2i32(x==c)
if x==c{o=y
goto d
}
if q!=0{p=p+4
q=q-1
goto s
}
o=y
goto d
r:B=0
goto q
j:e=18
f=k
g=C
h=d
i=9
goto a
f:t=l0+80
V=int32(*_u8(a,uint32(l0)+88))
if V==5{goto t
}
E=3
u=Fn11529(m,t,E)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if base.F64_eq(u,u)!=0{G=u
goto e
}
e=20
f=t
g=E
h=d
i=9
goto a
n:ae= *_i64(a,uint32(s))
*_i64(a,uint32(j)+8)=ae
goto f
t:aj= *_f64(a,uint32(t))
G=aj
goto e
l:F=3
goto m
}
func Fn2776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,z,A,aN,B,aO,C,D,E,c,aP,F,aQ,G,H,aR int32
var aS,n,I,o,J,aT,i,K,L,N,p,j,O,aU,P,d int32
var q,r,s,Q,aV,b,R,S,T,aW,U,V,W,aX,X,t int32
var Y,Z,aa,u,ab,aY,ac,ad,ae,v,k,af,aZ,ag,e,w int32
var x,y,ah,a0,ai,a1,aj,a2,ak,al,am,an int32
var a3,ao,ap,aq,ar,as,at float64
var au,av,a4,aw,a5,f,ax,ay,az,aA,aB,aC,aD,a6,aE,a7 int64
var l,aF,aG,a8,aH,a9,g,aI,aJ,aK,aL,aM int64
switch l2-4{case 0:goto f
case 1:goto g
case 2:goto h
default:an= -1
case 14:goto i
case 15:goto j
}
k:return an
a:an=0
goto k
i:ai=l0-16
a1= *_i32(a,uint32(ai))
if a1==0{goto l
}
aj=1
a2= *_i32(a,uint32(ai)+8)
if a2==aj{goto m
}
ak=aj
n:al=ak
o:if al!=0{goto p
}
am=2
q: *_i32(a,uint32(l1)+8)=am
goto a
j:b=l0-16
R= *_i32(a,uint32(b))
if R==0{goto r
}
S=R-1
T=S*28
aW= *_i32(a,uint32(b)+12)
U= *_i32(a,uint32(aW+S<<2))
if U!=0{goto s
}
V=T
t:W=V
u:if W<=64{goto v
}
Z=0
w:if Z!=0{goto x
}
ac=53
ad=Fn31602(m,b)
a=m.M
if ad<=ac{goto y
}
ae=ad
z:v=ae-53
k=base.I32_div_u_s(v,int32(28))
af= *_i32(a,uint32(b))
if k<af{goto A
}
ar=float64(0)
B:a0= *_i32(a,uint32(b)+8)
as=Fn37891(m,ar,v)
a=m.M
if a0==1{goto C
}
at=as
D: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=at
goto a
g:i=l0-16
K=53
L=Fn31602(m,i)
a=m.M
if L<=K{goto E
}
N=L
F:p=N-53
j=base.I32_div_u_s(p,int32(28))
O= *_i32(a,uint32(i))
if j<O{goto G
}
ao=float64(0)
H:aV= *_i32(a,uint32(i)+8)
ap=Fn37891(m,ao,p)
a=m.M
if aV==1{goto I
}
aq=ap
J: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=aq
goto a
f:n=l0-16
au=0
I= *_i32(a,uint32(n))
if I<=0{f=au
goto b
}
o= *_i32(a,uint32(n)+12)
av=int64(*_u32(a,uint32(o)))
J=I-1
if J==0{f=av
goto b
}
a4=int64(*_u32(a,uint32(o)+4))
aw=a4<<28|av
if J==1{f=aw
goto b
}
a5=int64(*_u32(a,uint32(o)+8))
f=a5<<56|aw
b:aT= *_i32(a,uint32(n)+8)
if aT==1{goto K
}
ax=f&9223372036854775807
L: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ax
goto a
h:h=l0-16
z=Fn31602(m,h)
a=m.M
if z==0{goto M
}
a3=Fn37884(m,base.F64_convert_i32_s(int32(10)))
a=m.M
A=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(z),a3),float64(1e-06)))+1
N:aN= *_i32(a,uint32(h))
if aN==0{goto O
}
B=1
aO= *_i32(a,uint32(h)+8)
if aO==B{goto P
}
C=B
Q:D=C
R:E=A+int32(uint32(D)>>31)
c=Fn11462(m,(E+28)&-8)
a=m.M
aP=m.ExcPending
if aP!=0{goto e
}
*_i32(a,uint32(c)+16)=E
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
F=c+20
Fn14169(m,F,10,h)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto e
}
G= *_i32(a,uint32(c)+16)
H=F+G
aR=int32(*_u8(a,uint32(H-1)))
if aR==0{goto S
}
aS=0
*_u8(a,uint32(H))=uint8(aS)
T: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
goto a
M:A=1
goto N
O:D=0
goto R
P:C= -1
goto Q
e:return 0
S: *_i32(a,uint32(c)+16)=G-1
goto T
K:ax=au-f|int64(-9223372036854775807-1)
goto L
E:N=K
goto F
G:aU= *_i32(a,uint32(i)+12)
P=p-j*28
d=0-P
ay=0
q=j+1
r=aU+j<<2
s=P
U:az=int64(*_u32(a,uint32(r)))
if d<0{goto V
}
aA=az<<(uint(base.I64_extend_i32_u(d))%64)
W:aB=ay|aA
if d<=35{goto X
}
Y:ao=base.F64_convert_i64_u(aB&9007199254740991)
goto H
V:aA=int64(uint64(az)>>(uint(base.I64_extend_i32_u(s))%64))
goto W
X:Q=28
if q<O{d=d+Q
ay=aB
q=q+1
r=r+4
s=s-Q
goto U
}
goto Y
I:aq=base.F64_neg(ap)
goto J
r:W=0
goto u
s:V=T-base.I32_clz(U)+32
goto t
v:aX= *_i32(a,uint32(b)+8)
if aX==1{goto Z
}
aC=9223372036854775807
aa:X= *_i32(a,uint32(b))
if X<=0{l=0
goto c
}
t= *_i32(a,uint32(b)+12)
aD=int64(*_u32(a,uint32(t)))
Y=X-1
if Y==0{l=aD
goto c
}
a6=int64(*_u32(a,uint32(t)+4))
aE=a6<<28|aD
if Y==1{l=aE
goto c
}
a7=int64(*_u32(a,uint32(t)+8))
l=a7<<56|aE
c:Z=base.B2i32(uint64(l)<=uint64(aC))
goto w
Z:aC=int64(-9223372036854775807-1)
goto aa
x:aF=0
aa= *_i32(a,uint32(b))
if aa<=0{g=aF
goto d
}
u= *_i32(a,uint32(b)+12)
aG=int64(*_u32(a,uint32(u)))
ab=aa-1
if ab==0{g=aG
goto d
}
a8=int64(*_u32(a,uint32(u)+4))
aH=a8<<28|aG
if ab==1{g=aH
goto d
}
a9=int64(*_u32(a,uint32(u)+8))
g=a9<<56|aH
d:aY= *_i32(a,uint32(b)+8)
if aY==1{goto ab
}
aI=g&9223372036854775807
ac: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aI
goto a
ab:aI=aF-g|int64(-9223372036854775807-1)
goto ac
y:ae=ac
goto z
A:aZ= *_i32(a,uint32(b)+12)
ag=v-k*28
e=0-ag
aJ=0
w=k+1
x=aZ+k<<2
y=ag
ad:aK=int64(*_u32(a,uint32(x)))
if e<0{goto ae
}
aL=aK<<(uint(base.I64_extend_i32_u(e))%64)
af:aM=aJ|aL
if e<=35{goto ag
}
ah:ar=base.F64_convert_i64_u(aM&9007199254740991)
goto B
ae:aL=int64(uint64(aK)>>(uint(base.I64_extend_i32_u(y))%64))
goto af
ag:ah=28
if w<af{e=e+ah
aJ=aM
w=w+1
x=x+4
y=y-ah
goto ad
}
goto ah
C:at=base.F64_neg(as)
goto D
l:al=0
goto o
m:ak= -1
goto n
p:am=3
goto q
}
func Fn2974(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,c,h,b,i,t,j,k,u,v,Z,w,x,y,aa,z int32
var A,B,C,ab,l,D,n,E,F,ac,G,H,I,e,J,K int32
var L,N,o,f,O,ad,P,ae,Q,R,S,T,p,af,U,V int32
var q,d,W,X,Y,r,g int64
s=0
c=l0+104
h= *_i32(a,uint32(l0)+100)
b=h&7
i= *_i32(a,uint32(l0)+96)
t=l2<<3
q=base.I64_extend_i32_u(t)
j=s
k=s
d=q
b:if base.B2i32(j==0)&base.B2i32(d==0)!=0{goto a
}
u=l0+k
v=u+95
Z=int32(*_u8(a,uint32(v)))
w=Z+(base.I32_wrap_i64(d)&255+j)
*_u8(a,uint32(v))=uint8(w)
x=int32(uint32(w)>>8)
W=int64(uint64(d)>>8)
if base.B2i32(x==0)&base.B2i32(W==0)!=0{goto a
}
y=u+94
aa=int32(*_u8(a,uint32(y)))
z=aa+(base.I32_wrap_i64(W)&255+x)
*_u8(a,uint32(y))=uint8(z)
A=k-2
if A!= -32{j=int32(uint32(z)>>8)
k=A
d=int64(uint64(d)>>16)
goto b
}
a:B=0
if 9<=uint32(t){goto c
}
N=B
o=h
f=i
g=q
d:if g!=0{goto e
}
f:U=f
V=o+base.I32_wrap_i64(g)
g: *_i32(a,uint32(l0)+96)=U
*_i32(a,uint32(l0)+100)=V
return
c:C=8-b
ab=int32(*_u8(a,uint32(i+c)))
l=B
D=h
n=i
E=ab
X=q
h:F=int32(*_u8(a,uint32(l1+l)))
ac=E|int32(uint32(F)>>(uint(b)%32))
*_u8(a,uint32(n+c))=uint8(ac)
G=D+C
if G!=512{goto i
}
Fn2975(m,l0)
a=m.M
H=0
I=H
e=H
j:J=F<<(uint(C)%32)
*_u8(a,uint32(e+c))=uint8(J)
K=l+1
L=I+b
Y=8
r=X-Y
if uint64(Y)<uint64(r){l=K
D=L
n=e
E=J
X=r
goto h
}
N=K
o=L
f=e
g=r
goto d
i:I=G
e=n+1
goto j
k:Q=8-b
R=o+Q
if R!=512{goto l
}
Fn2975(m,l0)
a=m.M
S=0
T=S
p=S
m:af=P<<(uint(Q)%32)
*_u8(a,uint32(p+c))=uint8(af)
U=p
V=T+b
goto g
e:O=f+c
ad=int32(*_u8(a,uint32(O)))
P=int32(*_u8(a,uint32(l1+N)))
ae=ad|int32(uint32(P)>>(uint(b)%32))
*_u8(a,uint32(O))=uint8(ae)
if g==8{goto k
}
goto f
l:T=R
p=f+1
goto m
}
func Fn3022(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,b,f,q,r,s,t,e,g,u,i,v,w,x int32
var j,c,d,y,k,z,A,B,C,D,E,F,G,H,I,J int32
var K,l,L,N,O,P,Q,R,S,T,U,h,V,W,X,Y int32
var Z int32
var aa,ab int64
_,_,_,_,_,_,_=w,B,E,N,Q,T,Y
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-32
m.G0=b
f= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+24)=0
q= *_i32(a,uint32(l0)+28)
if q!=0{goto d
}
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=s
e=f-24
g= *_i32(a,uint32(e))
u= *_i32(a,uint32(g)+20)
if u!=0{goto e
}
l=g
f:L= *_i32(a,uint32(l))
*_i32(a,uint32(b))=L
N=Fn11991(m,0,0,9023084,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
r=m.ExcPending
if r==0{goto b
}
a:return
g:P= *_i32(a,uint32(l1))
Q=Fn13301(m,P,b+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+16)=4
ab= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=ab
S= *_i32(a,uint32(l1))
T=Fn13301(m,S,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=Fn13540(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=h
W= *_i32(a,uint32(h))
*_i32(a,uint32(h))=W+1
X= *_i32(a,uint32(l1))
Y=Fn13301(m,X,b+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
e:i=f-16
v=int32(*_u8(a,uint32(i)))
if v&1!=0{goto h
}
j= *_i32(a,uint32(g))
c=Fn37997(m,j)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto i
}
j:z=0
*_u8(a,uint32(c+k))=uint8(z)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=d
A= *_i32(a,uint32(l1))
B=Fn13301(m,A,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
aa= *_i64(a,uint32(i))
*_i32(a,uint32(b)+16)=4
*_i64(a,uint32(b)+8)=aa
D= *_i32(a,uint32(l1))
E=Fn13301(m,D,b+8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(e))
H= *_i32(a,uint32(G)+20)
I=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,e,b+24,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto g
}
K= *_i32(a,uint32(e))
l=K
goto f
h:w=Fn11970(m,0,9023029,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
i:base.MemoryCopy(m,k,j,c)
goto j
}
func Fn3128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,c,y,z,f,A,g,h,B,i,C,D,j,E,k,l int32
var n,F,o,p,G,q,H,r,e,I,s,b,J,t,K,u int32
var v,d int32
var w,L,N,O,P,Q int64
var R float64
x=m.G0
c=x-16
m.G0=c
y=int32(*_u8(a,uint32(l0)+8))
if y!=6{goto e
}
w=0
*_i64(a,uint32(c)+8)=w
*_i64(a,uint32(c))=w
g=c+8
h= *_i32(a,uint32(l0))
B= *_i32(a,uint32(h)+16)
i=Fn3134(m,h+20,int32(uint32(B)>>1),g,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
switch i{case 0:goto f
default:case 4:k=i
l=g
goto c
case 5:goto g
}
h:if l0==l1{n=l1
goto d
}
d=l1
b:m.G0=c+16
return d
e:z=int32(*_u8(a,uint32(l0)+9))
if z==0{d=l0
goto b
}
f= *_i32(a,uint32(l0))
A= *_i32(a,uint32(f))
*_i32(a,uint32(f))=A+1
d=l0
goto b
d:Fn13803(m,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+8)=0
o=1
p= *_i32(a,uint32(l0))
G= *_i32(a,uint32(p)+16)
q=Fn3090(m,p+20,int32(uint32(G)>>(uint(o)%32)),c+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if q==0{goto i
}
*_i32(a,uint32(l1))=q
u=262
v=l1
j: *_i32(a,uint32(l1)+8)=u
d=v
goto b
c: *_i32(a,uint32(l1)+8)=k
R= *_f64(a,uint32(l))
*_f64(a,uint32(l1))=R
goto h
g:k=5
l=c
goto c
f:D=int32(*_u8(a,uint32(l0)+9))
if D!=0{goto k
}
l:n=l0
goto d
a:return 0
k:j= *_i32(a,uint32(l0))
E= *_i32(a,uint32(j))
*_i32(a,uint32(j))=E+1
goto l
i:r= *_i32(a,uint32(c)+8)
e= *(*int32)(unsafe.Add(a,_consts[29]))
Fn3096(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if r<=0{goto m
}
s=r
n: *_i32(a,uint32(e)+4)=s
b=Fn11442(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(b))=94489280513
t=0
*_u8(a,uint32(b)+64)=uint8(t)
L= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(b)+20)=L
N= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(b)+28)=N
O= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(b)+36)=O
P= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(b)+44)=P
Q= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(b)+52)=Q
K= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(b)+60)=K
*_i32(a,uint32(b)+16)=44
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(e))=b
u=o
v=t
goto j
m:s=7
goto n
}
func Fn3338(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,c,b,i,x,y,z,A,j,B,C,D,d,k,E int32
var l,F,n,G,H,o,I,e,f,p,J,K,q,L,r,N int32
var s,O,g,P,Q,R,S,T,U int32
var V,W,X,h,t,u int64
v=m.G0
w=m.G4
if v-w<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
i=0
*_i32(a,uint32(b)+44)=i
Fn3096(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=c+ -20
*_i32(a,uint32(b)+24)=c+ -16
*_i32(a,uint32(b)+28)=c+ -4
if z==8{goto d
}
j=0
e:B=Fn11539(m,y,j,8391713,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D= *_i32(a,uint32(b)+44)
d= *_i32(a,uint32(D))
k=d-16
Fn3096(m,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l=d-8
F= *_i32(a,uint32(l))
if F==0{goto f
}
V= *_i64(a,uint32(b)+48)
if 24<=uint64(V){goto g
}
e= *_i32(a,uint32(b)+60)
f=int32(*_u8(a,uint32(e)+8))
p=2
if uint32(p)<=uint32(f-p){goto h
}
r=0
Fn10898(m,r,8192,9083688,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==3{goto i
}
t= -1
j:u=t
k:s= *_i32(a,uint32(l))
O= *_i32(a,uint32(b)+48)
g=d-12
P= *_i32(a,uint32(s))
Q= *_i32(a,uint32(P)+36)
m.T0[Q].(func(*base.Module,int32,int32,int32,int32))(m,s,O,base.I32_wrap_i64(u),g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[37]))=S
T= *_i32(a,uint32(g))
if 0<T{goto l
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:j=l0+16
goto e
f:n=0
Fn13876(m,n,8684739,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
g:H=int32(*_u8(a,uint32(l0)+24))
if H==8{goto m
}
o=2
n:Fn11511(m,o,9015892,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
m:o=1
goto n
h:if f==4{goto o
}
X=Fn13641(m,e,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=X
p:if 18446744069414584319<uint64(h-2147483648){u=h
goto k
}
K=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if K==8{goto q
}
q=3
r:Fn11511(m,q,9101494,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
o:W= *_i64(a,uint32(e))
h=W
goto p
q:q=2
goto r
i:t=1
goto j
l:Fn3104(m,k,8794290)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3385(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,x,b,y,z,A,B,p,C,D,h,E,F,i,j,G int32
var q,r,s,H,c,e,I,k,l,t,u,n,J,K,v,L int32
var w,N,O,f,g,d,P,Q,R,S,T,U,V,W int32
o=0
x=m.G0
b=x-32
m.G0=b
*_i32(a,uint32(b)+12)=o
Fn3096(m,o)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+28)
A=int32(*_u8(a,uint32(l0)+24))
B= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+8)=b+24
if A==8{goto d
}
p=0
e:C=Fn11539(m,z,p,8805101,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
h= *_i32(a,uint32(b)+24)
if 29<=uint32(h){goto f
}
F= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(F))
j=i-16
Fn3096(m,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=i-8
r= *_i32(a,uint32(q))
if r==0{goto g
}
c=i-12
e=Fn33869(m,r,h,b+16,4,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=b+16
l= *_i32(a,uint32(c))
if l!=15{f=e
g=l
d=k
goto c
}
if uint32(e)<4{f=e
g=l
d=k
goto c
}
t=0
*_i32(a,uint32(c))=t
u=e+1
n=Fn11465(m,u,2,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(q))
v=Fn33869(m,K,h,n,u,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
w= *_i32(a,uint32(c))
if w<=0{goto h
}
Fn11415(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c))
f=v
g=O
d=k
c: *(*int32)(unsafe.Add(a,_consts[37]))=g
P= *_i32(a,uint32(c))
if 0<P{goto i
}
R=Fn3090(m,d,f,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d!=b+16{goto j
}
k:U= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[37]))=U
V= *_i32(a,uint32(c))
if 0<V{goto l
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=R
b:m.G0=b+32
return
a:return
d:p=l0+16
goto e
f:Fn3101(m,1,8882684)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:s=0
Fn13876(m,s,8656183,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
h:f=v
g=w
d=n
goto c
i:Fn3104(m,j,8882657)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto k
l:Fn3104(m,j,9370580)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3856(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,I,b,J,K,i,g,j,L,p,N,q,O,P,r,Q int32
var R,k,d,S,T,U,s,V,W,t,u,h,v,w,X,Y int32
var x,y,l,Z,e,z,aa,ab,n,A,B,f,ac,ad,ae,af int32
var ag,C,ah,ai,D,E,F,o,G,aj,ak,al,am,an,ao,H int32
c= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(c)+4)
b=Fn3826(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{goto f
}
i= *_i32(a,uint32(c)+4)
g= *_i32(a,uint32(i)+4)
if g!=0{goto g
}
*_i32(a,uint32(i))=b
p=i
h: *_i32(a,uint32(p)+4)=b
*_i32(a,uint32(b))=7
N= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=N
q=b+8
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(O)+4)
r=Fn3909(m,l1,q,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r!=0{goto i
}
R=21372016
k= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
S=int32(*_u8(a,uint32(k+d-1)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[39])))
U=int32(*_u8(a,uint32(k)))
s=int32(*_u8(a,uint32(U)+uint32(_consts[39])))
V= *(*int32)(unsafe.Add(a,_consts[40]))
W=base.I32_rem_u_s(T*(s*s)+d,V)
t=W<<4
u= *_i32(a,uint32(t)+uint32(_consts[41]))
if u==0{goto d
}
h=t+21372032
v=u
j:w= *_i32(a,uint32(h)+8)
if d==w{goto k
}
if uint32(d)<uint32(w){goto d
}
l:Y= *_i32(a,uint32(h)+12)
x=Y<<4
y= *_i32(a,uint32(x)+uint32(_consts[42]))
if y!=0{h=R+x
v=y
goto j
}
d:l=0
m:if l!=0{goto n
}
e=0
o:if e==0{goto p
}
n= *_i32(a,uint32(e)+8)
if 11<uint32(n){goto b
}
A=int32(1)<<(uint(n)%32)
if A&2596==0{goto q
}
ad= *_i32(a,uint32(l0)+132)
ae= *_i32(a,uint32(q))
af=Fn3806(m,ad,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto e
}
C=12
*_i32(a,uint32(l0)+164)=C
ah= *_i32(a,uint32(l0)+20)
ai=1
*_u8(a,uint32(ah)+51)=uint8(ai)
return C
a:return 0
f:K=0
*_u8(a,uint32(l0)+160)=uint8(K)
*_i32(a,uint32(l0)+164)=2
return 1
g:j= *_i32(a,uint32(g)+40)
if j!=0{goto r
}
s: *_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+44)=g
*_i32(a,uint32(g)+40)=b
L= *_i32(a,uint32(c)+4)
p=L
goto h
r: *_i32(a,uint32(j)+44)=b
goto s
i:H=r
t:return H
k:X=Fn3799(m,v,k,d)
a=m.M
if X==0{goto l
}
l=h
goto m
n:Z= *_i32(a,uint32(l)+4)
e=Z
goto o
p:z=12
*_i32(a,uint32(l0)+164)=z
aa= *_i32(a,uint32(l0)+20)
ab=1
*_u8(a,uint32(aa)+51)=uint8(ab)
return z
e:an=0
*_u8(a,uint32(l0)+160)=uint8(an)
*_i32(a,uint32(l0)+164)=2
ao= *_i32(a,uint32(l0)+164)
H=ao
goto t
b: *_i32(a,uint32(b)+28)=0
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(c)+8)=b
G= *_i32(a,uint32(e)+16)
*_i32(a,uint32(c)+16)=G
*_i32(a,uint32(c)+12)=G
aj= *_i32(a,uint32(c)+4)
ak=Fn3905(m,l0,l1,e+20,l2,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto e
}
Fn3865(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return 0
c: *_i32(a,uint32(B)+24)=o
goto b
u:D= *_i32(a,uint32(c)+12)
if 262144<=uint32(f){goto v
}
E=512
if D!=1{goto w
}
F=f&511|E
x:o=F
goto c
q:if A&1280==0{goto b
}
B= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(B)+24)
ac= *_i32(a,uint32(c)+8)
if ac!=0{goto u
}
o=f&261632+512|f&-261633
goto c
v:if D!=1{goto b
}
o=f&-261633|512
goto c
w:F=E
goto x
}
func Fn4034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,b,e,s,t,c,d,f,l,u,g,n,v,w,x int32
var y,h,o,z,p,q,A,r,B,C,D,i int32
j= *_i32(a,uint32(l1))
if uint32(j)<uint32(l2){goto d
}
e:return 0
d:k=j
f:b= *_i32(a,uint32(k))
if uint32(b)<=127{goto g
}
if 65511<uint32(b){goto a
}
if uint32(b)<=13277{goto h
}
if uint32(b)<19968{goto a
}
if uint32(b)<55204{goto i
}
if uint32(b)<63744{goto a
}
if b==65511{goto a
}
c=27665424
d= -127488
b:f=int32(*_u16(a,uint32(d+(c+b<<1))))
if f!=65535{goto j
}
a:l= *_i32(a,uint32(l0)+16)
if l==0{goto k
}
u= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+20)
n= *_i32(a,uint32(l0)+12)
if uint32(u)<uint32(g+n){goto l
}
if g!=0{goto m
}
n:w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=w+x
c:D= *_i32(a,uint32(l1))
i=D+4
*_i32(a,uint32(l1))=i
if uint32(i)<uint32(l2){k=i
goto f
}
goto e
g:e= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+8)
if e!=s{*_i32(a,uint32(l0)+12)=e+1
t= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(t+e))=uint8(b)
goto c
}
return 15
j:y= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+12)
if uint32(y)<uint32(h+2){goto o
}
o=1
*_i32(a,uint32(l0)+12)=h+o
z= *_i32(a,uint32(l0)+4)
p=190
q=base.I32_div_u_s(f&65535,p)
A=q-127
*_u8(a,uint32(z+h))=uint8(A)
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=r+o
B= *_i32(a,uint32(l0)+4)
C=f-q*p+65
*_u8(a,uint32(r+B))=uint8(C)
goto c
h:if uint32(b-161)<945{goto p
}
if uint32(b)<=8212{goto a
}
c=27584800
d= -16426
goto b
p:c=27582896
d= -322
goto b
i:c=27594944
d= -39936
goto b
k:return 1
l:return 15
m:v= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,v+n,l,g)
goto n
o:return 15
}
func Fn4402(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,g,k,l,A,n,h,o,p,q,B,r,s,t,u,C int32
var v,c,D,E,F,G,H,I,J,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,d,ab,i,e,f,ac,w int32
var ad,j,b,ae,af,ag,ah,ai,aj,ak,al,x,am,an,y,ao int32
var ap,aq int64
z=m.G0
g=z-16
m.G0=g
k= *_i32(a,uint32(l0)+28)
if 2<=uint32(k){goto f
}
if k==0{goto d
}
h=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==6{goto g
}
p=1
if o==p{goto d
}
q=Fn11520(m,h,1)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if q!=0{j=q
goto e
}
r=9
s=h
t=p
u=5
h:Fn11503(m,r,t,0,u,s)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c:m.G0=g+16
return
e:b=Fn11438(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(b)+16)=17
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
af=0
*_u8(a,uint32(b)+37)=uint8(af)
ap= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(b)+20)=ap
aq= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+28)=aq
ag=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(b)+36)=uint8(ag)
ah=Fn13409(m,b,j,1,16)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah== -1{goto i
}
*_i32(a,uint32(l1)+8)=3
am=int32(*_u8(a,uint32(b)+4))
if am&64!=0{goto c
}
an= *_i32(a,uint32(b))
y=an-1
*_i32(a,uint32(b))=y
if y!=0{goto c
}
j:Fn11415(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto c
d:c= *(*int32)(unsafe.Add(a,_consts[46]))
D=23255276
E= *(*int32)(unsafe.Add(a,_consts[47]))
if c==E{d=D
goto a
}
F=23255164
G= *(*int32)(unsafe.Add(a,_consts[48]))
if c==G{d=F
goto a
}
H=23255192
I= *(*int32)(unsafe.Add(a,_consts[49]))
if c==I{d=H
goto a
}
J=23255304
K= *(*int32)(unsafe.Add(a,_consts[50]))
if c==K{d=J
goto a
}
L=23255332
N= *(*int32)(unsafe.Add(a,_consts[51]))
if c==N{d=L
goto a
}
O=23255136
P= *(*int32)(unsafe.Add(a,_consts[52]))
if c==P{d=O
goto a
}
Q=23255108
R= *(*int32)(unsafe.Add(a,_consts[53]))
if c==R{d=Q
goto a
}
S=23255248
T= *(*int32)(unsafe.Add(a,_consts[54]))
if c==T{d=S
goto a
}
U=23255416
V= *(*int32)(unsafe.Add(a,_consts[55]))
if c==V{d=U
goto a
}
W=23255360
X= *(*int32)(unsafe.Add(a,_consts[56]))
if c==X{d=W
goto a
}
Y=23255388
Z= *(*int32)(unsafe.Add(a,_consts[57]))
if c==Z{d=Y
goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[58]))
if aa!=c{i=9844351
goto k
}
d=23255220
a:ab= *_i32(a,uint32(d)+4)
i=ab
k:e=Fn37997(m,i)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
w=f+20
if e!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ad=0
*_u8(a,uint32(e+w))=uint8(ad)
goto c
g:v= *_i32(a,uint32(h))
if v!=0{j=v
goto e
}
goto d
f:l=1
Fn11502(m,0,l)
a=m.M
A=m.ExcPending
if A==0{n=0
r=l
s=n
t=0
u=n
goto h
}
b:return
l:base.MemoryCopy(m,w,i,e)
goto m
i: *_i32(a,uint32(g))=j+20
Fn11511(m,1,8760153,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{goto c
}
al= *_i32(a,uint32(b))
x=al-1
*_i32(a,uint32(b))=x
if x==0{goto j
}
goto c
goto c
}
func Fn4840(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,N,d,n,O,o,P,h,Q,R,p,q,S,r,s,t int32
var u,T,b,v,e,w,x,U,y,z,A,B,f,C,D,V int32
var c,W,X,i,Y,Z,E,aa,ab,g,j,F,ac,G,H,k int32
var I,J,K,L,ad,ae int32
var af,ag int64
l=0
N=m.G0
d=N-16
m.G0=d
n=1
O= *_i32(a,uint32(l0)+28)
if O!=n{goto i
}
h=l0+48
Q=int32(*_u8(a,uint32(l0)+56))
if Q==6{goto j
}
p=1
q=Fn11520(m,h,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if q!=0{b=q
goto f
}
r=9
s=h
t=p
u=4
k:Fn11503(m,r,t,0,u,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:m.G0=d+16
return
f:v= *_i32(a,uint32(l0)+16)
e=v-16
w= *_i32(a,uint32(e))
if w==0{goto l
}
if w!=0{}
y=v-8
*_i64(a,uint32(y))=0
z= *_i32(a,uint32(b)+16)
if z==0{goto b
}
A=250
B= *_i32(a,uint32(e))
f=d+12
if B==0{goto m
}
if f!=0{goto n
}
o:D= *_i32(a,uint32(B)+544)
if D==0{goto p
}
V=Fn1794(m,D)
a=m.M
c=V
e:W= *_i32(a,uint32(d)+12)
if W!=0{i=A
goto g
}
if c==0{i=A
goto g
}
X=Fn37997(m,c)
a=m.M
i=250-X
g:if uint32(i)<uint32(z){goto b
}
Y= *_i32(a,uint32(e))
af=Fn36448(m,Y,18)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if af==0{goto q
}
ad= *_i32(a,uint32(b)+16)
ae=Fn37982(m,b+20,10,ad)
a=m.M
if ae==0{goto c
}
b: *_i32(a,uint32(y))=33
*_i32(a,uint32(l1)+8)=2
goto d
i:o=1
Fn11502(m,o,o)
a=m.M
P=m.ExcPending
if P==0{r=n
s=l
t=l
u=0
goto k
}
a:return
j:R= *_i32(a,uint32(h))
b=R
goto f
l:x=0
Fn13876(m,x,9058008,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
c: *_i32(a,uint32(l1)+8)=3
goto d
r:c=C
goto e
m:C=0
if f==C{goto r
}
*_i32(a,uint32(f))=38
c=0
goto e
n: *_i32(a,uint32(f))=0
goto o
p:c=0
goto e
q:E=b+20
aa= *_i32(a,uint32(e))
ag=Fn36448(m,aa,13)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g= *_i32(a,uint32(b)+16)
if ag!=0{goto s
}
if g==0{goto c
}
k=E
I=g
t:J=int32(*_i8(a,uint32(k)))
if J==32{goto b
}
if 4294967291<=uint32(J-14){goto b
}
K=1
L=I-K
if L!=0{k=k+K
I=L
goto t
}
goto c
h:j=E
F=g
u:ac=int32(*_i8(a,uint32(j)))
if 94<=uint32(ac-33){goto b
}
G=1
H=F-G
if H!=0{j=j+G
F=H
goto u
}
goto c
s:if g==0{goto c
}
goto h
goto h
}
func Fn5266(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,b,I,J,K,n,e,f,o,L,N,p,q,r,O,s int32
var g,t,u,d,h,v,P,w,Q,i,R,x,y,z,A,B int32
var j,S,T,U,V,C,W,X,c,Y,Z,aa,ab,ac,k,D int32
var ad,ae,E,af,ag,F,ah,G,H int32
l= *_i32(a,uint32(l0)+220)
if l==0{goto g
}
b=l
a:I= *_i32(a,uint32(b)+8)
if I!=l1{goto c
}
J= *_i32(a,uint32(l0)+312)
K= *_i32(a,uint32(l0)+316)
n=J+K
if n!=0{goto h
}
i:r= *_i32(a,uint32(b)+12)
if r==0{goto d
}
O= *_i32(a,uint32(b)+16)
if O==0{goto d
}
s=0
g=s
t=r
u=s
j:d=g<<3
h=g
v=t
k:P= *_i32(a,uint32(d+v))
w=Fn12027(m,P,0,128)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
i= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(i+d+4))
if w==R{goto l
}
if w!=0{goto c
}
z=1
A=h+z
B= *_i32(a,uint32(b)+16)
if uint32(A)<uint32(B){g=A
t=i
u=z
goto j
}
if B==0{goto a
}
m:j=0
k=j
D=j
n:ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(ad+k))
E=0
af=Fn12027(m,ae,E,E)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af==0{G=j
goto e
}
F=D+1
ah= *_i32(a,uint32(b)+16)
if uint32(F)<uint32(ah){k=k+8
D=F
goto n
}
goto a
g:return 0
o:return 0
c:H= *_i32(a,uint32(b))
if H!=0{b=H
goto a
}
goto o
p:return G
h:e=l2
f=b+28
o=n
q:L= *_i32(a,uint32(f))
N= *_i32(a,uint32(e))
if L!=N{goto c
}
p=4
q=o-1
if q!=0{e=e+p
f=f+p
o=q
goto q
}
goto i
e:goto p
d:S= *_i32(a,uint32(b)+20)
T= *_i32(a,uint32(b)+24)
Fn13866(m,S,T)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
V= *(*int32)(unsafe.Add(a,_consts[59]))
C= *_i32(a,uint32(V)+68)
W= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(W)<uint32(C){goto r
}
f:c= *_i32(a,uint32(b)+4)
Y= *_i32(a,uint32(c)+4)
Z=int32(*_u8(a,uint32(Y)+4))
if Z&32==0{G=c
goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[61]))
ab= *_i32(a,uint32(c)+4)
ac= *_i32(a,uint32(ab))
*_i32(a,uint32(aa+ac))=c
return c
s:if u==0{goto d
}
if y==0{goto a
}
goto m
b:return 0
l:x=h+1
y= *_i32(a,uint32(b)+16)
if uint32(x)<uint32(y){d=d+8
h=x
v=i
goto k
}
goto s
r:Fn13885(m,C)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto f
goto f
}
func Fn5386(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,z,b,f,q,A,g,r,B,C,s,t,D,h,i,j int32
var k,E,F,d,c,u,G,H,I,J,l,K,L,n,N,o int32
var O,v,w,p,P,Q,R,x,y,S,T,U,V,W int32
e=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=e
f= *_i32(a,uint32(l0)+28)
if 3<=uint32(f){goto g
}
if f==0{d=e
goto b
}
g=1
r=l0+48
B=Fn11519(m,r,b+12,g,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto h
}
s=2
if f!=s{goto i
}
t=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==7{goto j
}
h=6
i=t
j=s
k=9
e:Fn11503(m,k,j,0,h,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:m.G0=b+16
return
b:c= *_i32(a,uint32(l0)+16)
u=c-32
G= *_i32(a,uint32(u))
if G==0{goto k
}
l=c-88
K= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(l))=K
L=int32(*(*uint16)(unsafe.Add(a,_consts[63])))
*_u16(a,uint32(l)+4)=uint16(L)
n=c-56
N= *_i32(a,uint32(n))
o=c-52
O= *_i32(a,uint32(o))
v= *_i32(a,uint32(b)+12)
if v==0{goto l
}
p=v
m:if d==0{goto d
}
P= *_i32(a,uint32(d)+24)
if P==0{goto d
}
Q= *_i32(a,uint32(p)+228)
if Q!=0{goto d
}
Fn11511(m,2,8639311,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
j:F= *_i32(a,uint32(t))
d=F
goto b
g:q=0
Fn11502(m,q,2)
a=m.M
A=m.ExcPending
if A==0{h=q
i=e
j=e
k=1
goto e
}
a:return
h:h=0
i=r
j=1
k=g
goto e
i:d=0
goto b
k:H= *_i32(a,uint32(c)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I+20
Fn13876(m,0,9022203,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
l:w= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+12)=w
p=w
goto m
d: *_i32(a,uint32(n))=d
*_i32(a,uint32(o))=p
x=c-96
y=0
S=Fn5382(m,x,l1,8,y,0,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto n
}
o: *_i32(a,uint32(n))=N
*_i32(a,uint32(o))=O
goto c
n:U=Fn37990(m,l,9432357)
a=m.M
if U!=0{goto p
}
f: *_i32(a,uint32(l1)+8)=2
goto o
p:V= *_i32(a,uint32(u))
Fn5343(m,V,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
goto f
}
func Fn5522(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,o,b,i,j,p,q,r,s,t,u,v,w,k,x,y int32
var z,A,B,C,D,E,c,F,d,e,G,H,g,l,f,I int32
var J,K,L int32
var N,O,n,P int64
h=0
o=m.G0
b=o-112
m.G0=b
*_i32(a,uint32(b)+100)=8749315
*_i64(a,uint32(b)+72)=1
*_i32(a,uint32(b)+68)=h
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i-8))
p= *_i32(a,uint32(j)+60)
if p==h{goto d
}
t= *_i32(a,uint32(j)+4)
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+60))=b+72
*_i32(a,uint32(b+56))=b+88
*_i32(a,uint32(b+52))=b+100
*_i32(a,uint32(b+48))=b+80
*_i32(a,uint32(b)+44)=b+92
*_i32(a,uint32(b)+40)=b+104
*_i32(a,uint32(b)+36)=b+96
*_i32(a,uint32(b)+32)=b+108
v=Fn11538(m,u,8786573,b+32)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
k= *_i32(a,uint32(t))
x= *_i32(a,uint32(b)+100)
y= *_i32(a,uint32(b)+108)
z= *_i32(a,uint32(b)+104)
N= *_i64(a,uint32(b)+80)
O= *_i64(a,uint32(b)+72)
n=O&2
A=Fn23039(m,k,x,y,z,N,base.I32_wrap_i64(int64(uint64(n)>>1)),b+68)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto e
}
c=Fn11435(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
*_i32(a,uint32(c)+4)=d
e= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c))=e
P= *_i64(a,uint32(b)+72)
*_u32(a,uint32(c)+12)=uint32(P)
if e==d{g=d
goto c
}
G= *_i32(a,uint32(e)+16)
if G==0{g=d
goto c
}
H= *_i32(a,uint32(e))
g=H
c: *_i32(a,uint32(c)+8)=g
if n==0{goto f
}
l=9140525
g:f=Fn11205(m,23286476,c,0,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+112
return
d:q= *_i32(a,uint32(i)+16)
r= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b))=r+20
Fn13876(m,0,9022203,b)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
e:C=Fn22924(m,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+16)=C
Fn13870(m,2,8631369,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:l=9137603
goto g
h:J= *_i32(a,uint32(f)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=J
K=int32(*_u16(a,uint32(f)+80))
L=K|16
*_u16(a,uint32(f)+80)=uint16(L)
goto b
}
func Fn5617(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int64)int32{a:=m.M
var d,z,f,A,B,i,b,o,C,D,p,E,q,j,k,F int32
var r,G,l,H,I,J,n,e,K,L,N,s,O,P,Q,g int32
var R,t,S,u,T,U,V,v,c int32
var W,w,x,h,y int64
d=0
z=m.G0
f=z-16
m.G0=f
if 0<=l2{goto d
}
if l3!=0{goto d
}
Fn11511(m,2,9434711,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=d
b:m.G0=f+16
return c
d:if l4&3==0{goto f
}
i= *_i32(a,uint32(l1))
b= *_i32(a,uint32(i-12))
if b==0{goto g
}
if l3==0{goto h
}
j=i-8
k= *_i32(a,uint32(j))
if k<0{c=d
goto b
}
if b==0{goto i
}
F= *_i32(a,uint32(b))
r=F
j:if r<=k{c=d
goto b
}
G= *_i32(a,uint32(j))
*_i32(a,uint32(j))=G+1
l=k
k:H=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=H
if b==0{goto l
}
J= *_i32(a,uint32(b)+4)
n=J
m:if n<=0{c=1
goto b
}
w=l4&1
x=l4&2
h=0
e=0
n:K=Fn36675(m,b,l,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto o
}
g=Fn36673(m,b,l,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if g==0{goto c
}
t=Fn37997(m,g)
a=m.M
if x!=0{goto p
}
e:if w==0{goto c
}
u=Fn36666(m,b,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn37997(m,u)
a=m.M
Fn11556(m,l0,u,U,g,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:v=1
y=h+1
if base.I64_extend_i32_u(n)!=y{h=y
e=e+v
goto n
}
c=v
goto b
a:return 0
f:Fn11511(m,3,9272937,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=d
goto b
g:o=0
Fn13876(m,o,9048848,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=d
goto b
h:if b==0{goto q
}
D= *_i32(a,uint32(b))
p=D
r:if base.I64_extend_i32_s(p)<=l2{goto s
}
q=base.I32_wrap_i64(l2)
*_i32(a,uint32(i-8))=q
l=q
goto k
q:p=0
goto r
s:W= *_i64(a,uint32(l1))
*_i64(a,uint32(f)+8)=W
*_i64(a,uint32(f))=l2
Fn10898(m,0,2,9011157,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=d
goto b
i:r=0
goto j
l:n=0
goto m
o:if x!=0{goto t
}
u:if w==0{goto c
}
s=Fn36666(m,b,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn37997(m,s)
a=m.M
Fn11551(m,l0,s,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
t:Fn11559(m,l0,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto u
p:Fn11564(m,l0,h,g,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
goto e
}
func Fn6016(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,y,e,l,z,n,A,B,i,C,D,o,p,E,q,r int32
var s,t,F,b,c,G,H,d,I,f,J,u,K,L,g,N int32
var O,P,Q,v,R int32
var S,j,h,w,x int64
k=0
y=m.G0
e=y-16
m.G0=e
l=1
z= *_i32(a,uint32(l0)+28)
if z!=l{goto e
}
B= *_i32(a,uint32(l0)+16)
i=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto f
}
o=1
p=Fn11520(m,i,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if p!=0{b=p
goto c
}
q=i
r=9
s=o
t=4
g:Fn11503(m,r,s,0,t,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=e+16
return
c:c= *_i32(a,uint32(b)+16)
if uint32(c)<=1{goto h
}
d=Fn11462(m,(c+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(c+f))=uint8(J)
S= *_i64(a,uint32(B-16))
*_i64(a,uint32(e)+8)=S
u=e+8
j=base.I64_extend_i32_u(c)
if uint64(j)<2{goto d
}
K= *_i32(a,uint32(u)+4)
L= *_i32(a,uint32(u))
g=base.I32_wrap_i64(j)+f-1
h=j-1
k:N= *_i32(a,uint32(L)+8)
w=m.T0[N].(func(*base.Module,int32,int64,int64)int64)(m,K,0,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[65]))
if P!=0{goto d
}
if w!=h{goto l
}
m:x=h-1
if x!=0{g=g-1
h=x
goto k
}
d:goto b
e:n=1
Fn11502(m,n,n)
a=m.M
A=m.ExcPending
if A==0{q=k
r=l
s=k
t=0
goto g
}
a:return
f:D= *_i32(a,uint32(i))
b=D
goto c
h: *_i32(a,uint32(l1))=b
G=int32(*_u8(a,uint32(b)+4))
if G&64==0{H= *_i32(a,uint32(b))
*_i32(a,uint32(b))=H+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
i:base.MemoryCopy(m,f,b+20,c)
goto j
l:Q=int32(*_u8(a,uint32(g)))
v=f+base.I32_wrap_i64(w)
R=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(g))=uint8(R)
*_u8(a,uint32(v))=uint8(Q)
goto m
}
func Fn6438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,E,b,F,o,G,i,H,I,p,q,J,r,s,K,j int32
var k,l,n,L,t,N,u,O,c,P,v,Q,R,S,T,U int32
var V,w,W,x,d,y,z,e,X,Y,f,A,B,Z,aa,ab int32
var C,ac,ad,g int32
var ae,af,D int64
h=0
E=m.G0
b=E-16
m.G0=b
*_i32(a,uint32(b)+8)=h
*_i64(a,uint32(b))=0
F= *_i32(a,uint32(l0)+28)
if F!=2{goto f
}
i=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto g
}
p=1
q=Fn11520(m,i,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if q!=0{r=q
goto d
}
j=4
k=i
l=p
n=9
e:Fn11503(m,n,l,0,j,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g= -1
b:m.G0=b+16
return g
h:t= *_i32(a,uint32(s))
N= *_i32(a,uint32(t)+24)
if N==0{goto i
}
c=Fn6399(m,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if c==0{goto j
}
R= *_i32(a,uint32(c)+24)
Fn6483(m,b,R+3,9263293,7)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn6526(m,b,r,l1,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn6484(m,b,9221794,6)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
ae=int64(*_u32(a,uint32(c)+24))
Fn6521(m,b,ae)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w= *_i32(a,uint32(c)+20)
if w!=0{goto k
}
l:ac= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=ac
ad= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=ad
*_i32(a,uint32(l5))=c
g=0
goto b
f:o=2
Fn11502(m,o,o)
a=m.M
G=m.ExcPending
if G==0{j=0
k=h
l=h
n=1
goto e
}
a:return 0
d:s=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==7{goto h
}
j=6
k=s
l=2
n=9
goto e
g:I= *_i32(a,uint32(i))
r=I
goto d
i:u=0
Fn10898(m,u,2,9014891,u)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g= -1
goto b
j:v=0
Fn10898(m,v,2,8951723,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g= -1
goto b
k:W= *_i32(a,uint32(c)+16)
x=0
d=W
y=w
z=x
e=x
m:X=int32(*_u8(a,uint32(c)+8))
if X&4!=0{goto n
}
Y= *_i32(a,uint32(d)+24)
af= *_i64(a,uint32(d)+16)
f=Y
A=e
D=af
B=d+32
o:Z=int32(*_u8(a,uint32(d)+8))
if Z==0{goto c
}
if f!=0{goto p
}
Fn6521(m,b,D)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:C=y-1
if C!=0{d=B
y=C
z=f
e=A
goto m
}
goto l
n:f=z
A=e+1
D=base.I64_extend_i32_u(e)
B=d+16
goto o
p:Fn6524(m,b,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
goto c
}
func Fn6460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,H,b,e,p,f,I,g,J,K,q,r,L,s,h,N int32
var O,t,u,P,v,i,Q,w,R,S,x,y,z,j,A,B int32
var C,T,U,c,D,V,W,X,Y,Z,aa,ab,E,F,k,l int32
var n,o,ac,G int32
var ad,ae int64
d=0
H=m.G0
b=H-32
m.G0=b
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=0
e= *_i32(a,uint32(l0)+28)
p=3
if l4!=0{goto g
}
f=p
h:if base.B2i32(uint32(p)<=uint32(e))&base.B2i32(uint32(e)<=uint32(f))==0{goto i
}
g=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto j
}
q=1
r=Fn11520(m,g,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r==0{E=g
F=q
goto c
}
s=r
k:h=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==6{goto l
}
t=2
u=Fn11520(m,h,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if u==0{E=h
F=t
goto c
}
v=u
m:i=l0+80
Q=int32(*_u8(a,uint32(l0)+88))
if Q==4{goto n
}
w=3
R=Fn11526(m,i,b+8,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto d
}
x=i
y=w
z=9
o:k=z
l=x
n=y
o=0
e:Fn11503(m,k,n,0,o,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
G= -1
p:m.G0=b+32
return G
c:k=9
l=E
n=F
o=4
goto e
d:if l4==0{c=d
goto b
}
if e==3{c=d
goto b
}
j=l0+96
A=int32(*_u8(a,uint32(l0)+104))
if A!=6{goto q
}
U= *_i32(a,uint32(j))
c=U
b:if c!=0{goto r
}
D=3
s:Fn6483(m,b+16,D,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn6526(m,b+16,s,l1,l7)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn6524(m,b+16,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ae= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,ae)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c!=0{goto t
}
f:aa= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l5))=aa
ab= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l6))=ab
G=0
goto p
g:f=4
goto h
i:Fn11502(m,3,f)
a=m.M
I=m.ExcPending
if I==0{x=0
y=d
z=1
goto o
}
a:return 0
j:K= *_i32(a,uint32(g))
s=K
goto k
l:O= *_i32(a,uint32(h))
v=O
goto m
n:ad= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=ad
goto d
q:if A==1{c=d
goto b
}
B=4
C=Fn11520(m,j,B)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if C!=0{c=C
goto b
}
k=9
l=j
n=B
o=5
goto e
r:D=4
goto s
t:Fn6524(m,b+16,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto f
goto f
}
func Fn6649(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,t,b,u,v,w,j,x,y,k,z,A,c,d,e,B int32
var l,C,D,n,E,F,G,f,o,g,h,H,I,J,K,p int32
var L,N,q,O,P,r,Q,s,R,S int32
_=I
i=0
t=m.G0
b=t-80
m.G0=b
u= *_i32(a,uint32(l0)+28)
v=int32(*_u8(a,uint32(l0)+24))
*_u8(a,uint32(b)+15)=uint8(i)
w= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=b+60
*_i32(a,uint32(b)+8)=b+15
if v==8{goto d
}
j=i
e:x=Fn11539(m,u,j,9136265,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto f
}
k= *_i32(a,uint32(b)+60)
z=int32(*_u8(a,uint32(k)+8))
if z==8{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+80
return
d:j=l0+16
goto e
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
i:d=Fn37997(m,l2)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
l=e+20
if d!=0{goto j
}
k:C=0
*_u8(a,uint32(d+l))=uint8(C)
*_i32(a,uint32(b)+48)=262
*_i32(a,uint32(b)+40)=e
D=int32(*_u8(a,uint32(b)+15))
if D!=0{goto l
}
n=2
m: *_i32(a,uint32(b)+24)=n
E=Fn13254(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
G= *_i32(a,uint32(c))
if 0<G{goto n
}
c:r= *_i32(a,uint32(b)+40)
Q= *_i32(a,uint32(r))
s=Q-1
*_i32(a,uint32(r))=s
if s!=0{goto b
}
R= *_i32(a,uint32(b)+40)
Fn13802(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
g:A= *_i32(a,uint32(k))
c= *_i32(a,uint32(A-8))
if c!=0{goto i
}
goto h
j:base.MemoryCopy(m,l,l2,d)
goto k
l:n=3
goto m
n:f=0
o=f
g=f
h=f
o:H= *_i32(a,uint32(c)+8)
I=Fn12020(m,H+g,b+40,b- -64,1,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(c)+4)
p= *_i32(a,uint32(K+h))
L= *_i32(a,uint32(p)+16)
Fn11557(m,l1,p+20,L,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=o+1
O= *_i32(a,uint32(c))
if q<O{o=q
g=g+16
h=h+4
goto o
}
P=int32(*_u8(a,uint32(b)+49))
if P==0{goto b
}
goto c
goto c
}
func Fn6677(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,b,d,q,r,c,s,t,e,u,g,v,w,x,y,h int32
var z,i,A,B,C,j,D,k,E,F,G,l,H,n,I,J int32
var K,o,L,p,N,O int32
var P,Q,R int64
_=w
f=m.G0
b=f+ -64
m.G0=b
d=Fn11437(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=0
*_u8(a,uint32(d)+24)=uint8(r)
*_i64(a,uint32(d)+16)=4919128517733515268
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=d
c=Fn11439(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(c)+16)=24
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
t=0
*_u8(a,uint32(c)+44)=uint8(t)
P= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(c)+20)=P
Q= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(c)+28)=Q
R= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(c)+36)=R
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
e=Fn11462(m,(l1+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(e)+16)=l1
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
g=e+20
if l1!=0{goto f
}
g:v=0
*_u8(a,uint32(l1+g))=uint8(v)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=e
w=Fn12020(m,l2,f+-16,f+-32,2,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=int32(*_u8(a,uint32(b)+57))
if y==0{goto b
}
h= *_i32(a,uint32(b)+48)
z= *_i32(a,uint32(h))
i=z-1
*_i32(a,uint32(h))=i
if i!=0{goto b
}
A= *_i32(a,uint32(b)+48)
Fn13802(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=int32(*_u8(a,uint32(b)+25))
if C==0{goto c
}
j= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(j))
k=D-1
*_i32(a,uint32(j))=k
if k!=0{goto c
}
E= *_i32(a,uint32(b)+16)
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G=int32(*_u8(a,uint32(b)+9))
if G==0{goto d
}
l= *_i32(a,uint32(b))
H= *_i32(a,uint32(l))
n=H-1
*_i32(a,uint32(l))=n
if n!=0{goto d
}
I= *_i32(a,uint32(b))
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:K=int32(*_u8(a,uint32(b)+41))
if K==0{goto e
}
o= *_i32(a,uint32(b)+32)
L= *_i32(a,uint32(o))
p=L-1
*_i32(a,uint32(o))=p
if p!=0{goto e
}
N= *_i32(a,uint32(b)+32)
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e:m.G0=b- -64
return
a:return
f:base.MemoryCopy(m,g,l0,l1)
goto g
}
func Fn7228(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,d,U,s,V,g,W,e,t,c,u,h,X,v,Y,o int32
var p,w,x,y,i,z,j,A,Z,B,aa,C,ab,D,ac,ad int32
var ae,E,F,G,H,af,k,I,ag,ah,ai,aj,b,ak,al,am int32
var an,ao,ap,f,J,aq,ar,K,as,at,L,au,q,r,N,O int32
var P,l,Q,n,R,S int32
_,_=ai,an
T=m.G0
d=T-32
m.G0=d
U= *_i32(a,uint32(l0)+28)
if U!=1{goto i
}
e=l0+48
t=int32(*_u8(a,uint32(l0)+56))
if t==8{goto j
}
B=t
k:if B&255==6{goto l
}
C=Fn11520(m,e,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if C!=0{k=C
goto c
}
D= *(*int32)(unsafe.Add(a,_consts[70]))
if D==0{goto m
}
ad= *_i32(a,uint32(D)+4)
Fn11503(m,5,1,ad+20,0,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=d+32
return
i:s=1
Fn11502(m,s,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return
f:ak=int32(*_u8(a,uint32(b)+16))
if ak&1==0{goto n
}
ap= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(ap-16))
if f==0{goto o
}
if f!=b{goto p
}
q:S=3
r: *_i32(a,uint32(l1)+8)=S
goto b
c:I=Fn12028(m,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if I!=0{b=I
goto f
}
*_i32(a,uint32(d))=k
ah= *(*int32)(unsafe.Add(a,_consts[71]))
ai=Fn11991(m,ah,0,8457359,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
g:G= *_i32(a,uint32(F-16))
if G!=0{b=G
goto f
}
H=0
Fn13876(m,H,8521404,H)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
h:E= *_i32(a,uint32(e))
if E!=0{F=E
goto g
}
k=0
goto c
j:c= *(*int32)(unsafe.Add(a,_consts[70]))
if c==0{goto h
}
u= *_i32(a,uint32(e))
h= *_i32(a,uint32(u)+16)
if h==c{F=u
goto g
}
X=int32(*_u8(a,uint32(c)+16))
if X&1!=0{goto s
}
y=h
t:i= *_i32(a,uint32(y)+8)
z=base.B2i32(i==c)
if i==c{j=z
goto d
}
if i!=0{y=i
goto t
}
j=z
d:A=j
u:if A!=0{goto h
}
Z=int32(*_u8(a,uint32(l0)+56))
B=Z
goto k
s:v= *_i32(a,uint32(h)+312)
if v==0{goto v
}
Y= *_i32(a,uint32(h)+328)
o=Y
p=v-1
w:w= *_i32(a,uint32(o))
x=base.B2i32(w==c)
if w==c{j=x
goto d
}
if p!=0{o=o+4
p=p-1
goto w
}
j=x
goto d
v:A=0
goto u
l:aa= *_i32(a,uint32(e))
k=aa
goto c
m:Fn11503(m,9,1,0,34,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
n:al= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+16)=al
am= *(*int32)(unsafe.Add(a,_consts[71]))
an=Fn11991(m,am,0,8995579,d+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
o:J= *(*int32)(unsafe.Add(a,_consts[65]))
if J!=0{goto x
}
y:K=0
Fn13876(m,K,8521472,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
x:aq= *_i32(a,uint32(J)+16)
ar= *(*int32)(unsafe.Add(a,_consts[71]))
if aq==ar{goto b
}
goto y
p:at=int32(*_u8(a,uint32(b)+16))
if at&1!=0{goto z
}
P=f
A:l= *_i32(a,uint32(P)+8)
Q=base.B2i32(l==b)
if l==b{n=Q
goto e
}
if l!=0{P=l
goto A
}
n=Q
e:R=n
B:if R==0{S=2
goto r
}
goto q
z:L= *_i32(a,uint32(f)+312)
if L==0{goto C
}
au= *_i32(a,uint32(f)+328)
q=au
r=L-1
D:N= *_i32(a,uint32(q))
O=base.B2i32(N==b)
if N==b{n=O
goto e
}
if r!=0{q=q+4
r=r-1
goto D
}
n=O
goto e
C:R=0
goto B
}
func Fn7751(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,b,aa,ab,ac,e,f,ad,ae,af,ag,ah,ai,E,g,q int32
var k,aj,r,s,h,F,t,G,H,I,u,ak,J,K,L,al int32
var c,am,an,ao,ap,aq,ar,l,as,at,au,N,i,v,n,av int32
var w,x,j,O,y,P,Q,R,z,aw,S,T,U,ax,d,ay int32
var az,aA,aB int32
var V,A,W,B,o,aC,X,C,Y,D,p,aD int64
_,_,_,_=am,ao,ay,aA
Z=m.G0
b=Z-48
m.G0=b
*_i32(a,uint32(b)+32)=0
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+36
*_i32(a,uint32(b)+4)=b+32
ab=Fn11538(m,aa,9602879,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab== -1{goto d
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e)+480)
ad= *_i32(a,uint32(f))
if uint32(ad)<2{goto g
}
ae=Fn13279(m,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(e)+488)=775
*_i32(a,uint32(e)+480)=ae
ag=int32(*_u8(a,uint32(f)+4))
if ag&64!=0{goto g
}
ah= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ah-1
g:ai= *_i32(a,uint32(b)+32)
if ai==0{goto h
}
aq=Fn13254(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=aq
l= *_i32(a,uint32(b)+32)
as=int32(*_u8(a,uint32(l)+4))
if as&64==0{goto i
}
j:Fn11562(m,b+16,0,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
N= *_i32(a,uint32(e)+480)
i= *_i32(a,uint32(b)+36)
v=int32(*_i8(a,uint32(i)+20))
if 57<v{goto e
}
n= *_i32(a,uint32(i)+16)
if v<=47{goto k
}
l:w=i+20
x=b+40
j=0
O=int32(*_u8(a,uint32(w)))
y=base.B2i32(O==45)
P=w+y
X=int64(*_i8(a,uint32(P)))
if base.B2i32(1<uint32(n))&base.B2i32(X==48)!=0{d=j
goto b
}
if 19<n-y{d=j
goto b
}
C=X-48
*_i64(a,uint32(x))=C
if O==45{goto m
}
Q=1
n:if n!=Q{goto o
}
p=C
p:ax=int32(*_u8(a,uint32(w)))
if ax==45{goto q
}
if p<0{d=j
goto b
}
r:d=1
b:if d==0{goto e
}
aD= *_i64(a,uint32(b)+40)
ay=Fn13303(m,N,aD,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d:m.G0=b+48
return
a:return
h:E= *_i32(a,uint32(e)+480)
g= *_i32(a,uint32(b)+36)
q=int32(*_i8(a,uint32(g)+20))
if 57<q{goto f
}
k= *_i32(a,uint32(g)+16)
if q<=47{goto s
}
t:r=g+20
s=b+16
h=0
F=int32(*_u8(a,uint32(r)))
t=base.B2i32(F==45)
G=r+t
V=int64(*_i8(a,uint32(G)))
if base.B2i32(1<uint32(k))&base.B2i32(V==48)!=0{c=h
goto c
}
if 19<k-t{c=h
goto c
}
A=V-48
*_i64(a,uint32(s))=A
if F==45{goto u
}
H=1
v:if k!=H{goto w
}
o=A
x:al=int32(*_u8(a,uint32(r)))
if al==45{goto y
}
if o<0{c=h
goto c
}
z:c=1
c:if c==0{goto f
}
aC= *_i64(a,uint32(b)+16)
am=Fn13312(m,E,aC)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto d
f:ao=Fn13309(m,E,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
s:if q!=45{goto f
}
aj=int32(*_u8(a,uint32(g)+21))
if uint32((aj-58)&255)<246{goto f
}
goto t
u:H=2
goto v
w:I=t^ -1+k
W=A
u=G+1
A:ak=int32(*_u8(a,uint32(u)))
J=ak-48
if 9<uint32(J&255){c=h
goto c
}
B=W*10+base.I64_extend_i32_u(J)&255
*_i64(a,uint32(s))=B
K=1
L=I-K
if L!=0{I=L
W=B
u=u+K
goto A
}
o=B
goto x
y:if o-1<0{c=h
goto c
}
*_i64(a,uint32(s))=0-o
goto z
i:at= *_i32(a,uint32(l))
*_i32(a,uint32(l))=at+1
goto j
e:aA=Fn13286(m,N,i,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto d
k:if v!=45{goto e
}
av=int32(*_u8(a,uint32(i)+21))
if uint32((av-58)&255)<246{goto e
}
goto l
m:Q=2
goto n
o:R=y^ -1+n
Y=C
z=P+1
B:aw=int32(*_u8(a,uint32(z)))
S=aw-48
if 9<uint32(S&255){d=j
goto b
}
D=Y*10+base.I64_extend_i32_u(S)&255
*_i64(a,uint32(x))=D
T=1
U=R-T
if U!=0{R=U
Y=D
z=z+T
goto B
}
p=D
goto p
q:if p-1<0{d=j
goto b
}
*_i64(a,uint32(x))=0-p
goto r
}
func Fn8014(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,d,y,l,z,A,B,b,C,n,e,o,g,D,E,F int32
var G,h,p,H,q,r,I,J,s,j,t,f,K,u,L,v int32
var N,w,O,c int32
var k,i int64
x=m.G0
d=x-16
m.G0=d
y= *_i32(a,uint32(l0)+16)
if y== -1{goto e
}
A=Fn8017(m,l1,d+8,d+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto f
}
b=Fn11446(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=127
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
n=20
e=b+n
o=l0+n
k=int64(*_u32(a,uint32(l0)+16))
i=int64(*_u32(a,uint32(d)+12))
g= *_i32(a,uint32(d)+8)
switch l2-1{case 0:goto g
case 1:goto h
default:}
Fn37036(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=d+16
return c
e:l=0
Fn13880(m,8841631,l)
a=m.M
z=m.ExcPending
if z==0{c=l
goto b
}
a:return 0
f:c=0
goto b
c:if t!=0{goto i
}
w=Fn37997(m,e)
a=m.M
*_i32(a,uint32(b)+16)=w
O=0
*_u8(a,uint32(w+e))=uint8(O)
c=b
goto b
g:G=m.G0
h=G-16
m.G0=h
p=0
base.MemoryFill(m,e,p,int32(128))
if base.B2i32(uint32(g)<2147483649)&base.B2i32(uint64(i|k)<=4294967295)==p{goto j
}
if base.B2i32(8191<uint32(g))&base.B2i32(3<=uint64(i))==0{goto k
}
Fn37028(m,h,16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
q=0
r=1
I=Fn36959(m,base.I32_wrap_i64(i),int32(uint32(g)>>10),r,o,base.I32_wrap_i64(k),h,16,q,32,e,128,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto l
}
s=q
m:j=s
d:m.G0=h+16
t=j
goto c
h:D=Fn36962(m,e,o,k,i,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t=D
goto c
j: *(*int32)(unsafe.Add(a,_consts[22]))=22
j= -1
goto d
k: *(*int32)(unsafe.Add(a,_consts[22]))=28
j= -1
goto d
l:s= -1
goto m
i:f=0
Fn13880(m,8998743,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
u= *_i32(a,uint32(b)+4)
if u&64!=0{c=f
goto b
}
L= *_i32(a,uint32(b))
v=L-1
*_i32(a,uint32(b))=v
if v!=0{c=f
goto b
}
if u&128!=0{goto n
}
Fn11415(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=f
goto b
n:Fn38023(m,b)
a=m.M
c=f
goto b
}
func Fn8710(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,w,x,y,b,n,z,o,j,p,c,A,B,e,q,r int32
var C,k,d,s,f,D,E,F,G,g,H,t,I,h,i,J int32
var K,L,N,O,P,Q,R,S,T,U,V,u int32
var W,v int64
_,_=N,U
l=0
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-16
m.G0=b
n= *_i32(a,uint32(l0)+20)
if n!=0{goto e
}
f:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
e:z= *_i32(a,uint32(l0)+16)
o=l
j=l
p=n
c=z
g:A=int32(*_u8(a,uint32(l0)+8))
if A&4!=0{goto h
}
B= *_i32(a,uint32(c)+24)
W= *_i64(a,uint32(c)+16)
e=B
q=j
v=W
r=c+32
i:C=int32(*_u8(a,uint32(c)+8))
switch C-6{case 0:goto j
case 1:goto k
default:}
b:u=p-1
if u!=0{o=e
j=q
p=u
c=r
goto g
}
goto f
h:e=o
q=j+1
v=base.I64_extend_i32_u(j)
r=c+16
goto i
k:P=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=P
R= *_i32(a,uint32(c))
Fn8710(m,R,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l1))
U=Fn13286(m,T,e,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
j:k=6
d= *_i32(a,uint32(c))
s= *_i32(a,uint32(d)+4)
if s&64!=0{goto l
}
f= *_i32(a,uint32(d)+16)
switch f{case 0:goto m
case 1:goto n
default:}
if s&128==0{goto o
}
g=Fn11462(m,(f+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
t=g+20
if f!=0{goto p
}
q:I=0
*_u8(a,uint32(t+f))=uint8(I)
h=g
i=262
c: *_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b))=h
if e!=0{goto r
}
L= *_i32(a,uint32(l1))
N=Fn13303(m,L,v,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
l:h=d
i=k
goto c
n:E=int32(*_u8(a,uint32(d)+20))
F= *_i32(a,uint32(E<<2)+uint32(_consts[72]))
h=F
i=k
goto c
m:D= *(*int32)(unsafe.Add(a,_consts[6]))
h=D
i=k
goto c
o:G= *_i32(a,uint32(d))
*_i32(a,uint32(d))=G+1
h=d
i=262
goto c
a:return
p:base.MemoryCopy(m,t,d+20,f)
goto q
r:J= *_i32(a,uint32(e)+16)
Fn11557(m,l1,e+20,J,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
goto b
}
func Fn8954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,t,R,S,T,U,V,W,X,Y,e,u,c,Z,v,aa int64
var w,ab,x,ac,y,ad,z,ae,A,af,B,ag,ah int64
var b,C,D,E,F,g,d,G,h,i,j,k,l,H,ai,I int32
var J,f,K,aj,n,o,p,L,N,O,q,P,r,ak,al,Q int32
s=5381
if 8<=uint32(l1){goto h
}
d=l0
c=s
G=l1
i:switch G-1{case 0:H=d
A=c
goto a
case 1:l=d
z=c
goto b
case 2:k=d
y=c
goto c
case 3:j=d
x=c
goto d
case 4:i=d
w=c
goto e
case 5:h=d
v=c
goto f
case 6:goto j
default:B=c
}
k:ai= *_i32(a,uint32(l2)+4)
ag=int64(*_u32(a,uint32(l2)))
ah=base.I64_rem_u_s(B|int64(-9223372036854775807-1),ag)
I= *_i32(a,uint32(ai+base.I32_wrap_i64(ah)<<2))
J= *_i32(a,uint32(I))
if J!=0{goto l
}
m:return-1
h:b=l0
t=s
C=l1
n:D=7
R=int64(*_i8(a,uint32(b+D)))
S=int64(*_i8(a,uint32(b+6)))
T=int64(*_i8(a,uint32(b+5)))
U=int64(*_i8(a,uint32(b+4)))
V=int64(*_i8(a,uint32(b+3)))
W=int64(*_i8(a,uint32(b+2)))
X=int64(*_i8(a,uint32(b+1)))
Y=int64(*_i8(a,uint32(b)))
e=33
u=R+(S+(T+(U+(V+(W+(X+(Y+t*e)*e)*e)*e)*e)*e)*e)*e
E=8
F=b+E
g=C-E
if uint32(D)<uint32(g){b=F
t=u
C=g
goto n
}
d=F
c=u
G=g
goto i
a:af=int64(*_i8(a,uint32(H)))
B=af+A*33
goto k
b:ae=int64(*_i8(a,uint32(l)))
H=l+1
A=ae+z*33
goto a
c:ad=int64(*_i8(a,uint32(k)))
l=k+1
z=ad+y*33
goto b
d:ac=int64(*_i8(a,uint32(j)))
k=j+1
y=ac+x*33
goto c
e:ab=int64(*_i8(a,uint32(i)))
j=i+1
x=ab+w*33
goto d
f:aa=int64(*_i8(a,uint32(h)))
i=h+1
w=aa+v*33
goto e
j:Z=int64(*_i8(a,uint32(d)))
h=d+1
v=Z+c*33
goto f
l:f=I+16
K=J
o:aj=int32(*_u16(a,uint32(f-12)))
if l1!=aj{goto p
}
n=0
if l1==n{r=n
goto g
}
o=l0
p=K
L=l1
q:N=int32(*_u8(a,uint32(o)))
O=int32(*_u8(a,uint32(p)))
if N==O{goto r
}
r=N-O
g:if r==0{ak= *_i32(a,uint32(f-8))
*_i32(a,uint32(l3))=ak
al= *_i32(a,uint32(f-4))
*_i32(a,uint32(l4))=al
return 0
}
p:Q= *_i32(a,uint32(f))
if Q!=0{f=f+16
K=Q
goto o
}
goto m
r:q=1
P=L-q
if P!=0{o=o+q
p=p+q
L=P
goto q
}
r=n
goto g
}
func Fn8965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aa,b,ab,ac,ad,k,ae,l,af,ag,h,n,y,g,z,ah int32
var A,ai,c,B,C,D,e,o,p,q,r,s,t,E,F,G int32
var aj,i,u,ak,H,v,w,I,J,K,x,L,N,O,P,Q int32
var al,am,an,R,ao,ap,aq,j,ar int32
var S,as,at,au,av,aw,ax,ay,az,f,d,aA,T,aB,U,aC int64
var V,aD,W,aE,X,aF,Y,aG,Z,aH,aI,aJ int64
_=ap
aa=m.G0
b=aa-16
m.G0=b
*_i32(a,uint32(b)+8)=0
ab=Fn8966(m,l0,l1,l2,l3,l5,20,1,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn13803(m,28000880)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[73]))=k
ae= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[74]))=ae
l= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[75]))=l
if k&65280!=0{goto k
}
l:if k&255==0{goto d
}
ag=m.G0
h=ag-16
m.G0=h
n= -1
y= *(*int32)(unsafe.Add(a,_consts[8]))
if y==0{j=n
goto b
}
g=y
m:z= *_i32(a,uint32(g)+12)
if z!=0{goto n
}
o:A= *_i32(a,uint32(g)+32)
if A!=0{g=A
goto m
}
j=n
b:m.G0=h+16
if j!= -1{goto d
}
Fn13803(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d:m.G0=b+16
return ab
a:return 0
k:af= *_i32(a,uint32(l))
*_i32(a,uint32(l))=af+1
goto l
p:ai=int32(*_u8(a,uint32(g)+26))
if ai&16==0{goto q
}
ao= *_i32(a,uint32(g)+36)
ap=Fn13294(m,ao,8677643,20,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
r:j=0
goto b
n:ah=int32(*_u8(a,uint32(z)))
if ah!=1{goto p
}
goto o
q:c=8677643
B=20
S=5381
s:C=7
as=int64(*_i8(a,uint32(c+C)))
at=int64(*_i8(a,uint32(c+6)))
au=int64(*_i8(a,uint32(c+5)))
av=int64(*_i8(a,uint32(c+4)))
aw=int64(*_i8(a,uint32(c+3)))
ax=int64(*_i8(a,uint32(c+2)))
ay=int64(*_i8(a,uint32(c+1)))
az=int64(*_i8(a,uint32(c)))
f=33
d=as+(at+(au+(av+(aw+(ax+(ay+(az+S*f)*f)*f)*f)*f)*f)*f)*f
D=8
e=c+D
o=B-D
if uint32(C)<uint32(o){c=e
B=o
S=d
goto s
}
switch o-1{case 0:E=e
Y=d
goto e
case 1:t=e
X=d
goto f
case 2:s=e
W=d
goto g
case 3:r=e
V=d
goto h
case 4:q=e
U=d
goto i
case 5:p=e
T=d
goto j
case 6:goto t
default:Z=d
}
u:F= *_i32(a,uint32(g)+12)
G= *_i32(a,uint32(F)+60)
if G!=0{goto v
}
w:j=n
goto b
e:aG=int64(*_i8(a,uint32(E)))
Z=aG+Y*33
goto u
f:aF=int64(*_i8(a,uint32(t)))
E=t+1
Y=aF+X*33
goto e
g:aE=int64(*_i8(a,uint32(s)))
t=s+1
X=aE+W*33
goto f
h:aD=int64(*_i8(a,uint32(r)))
s=r+1
W=aD+V*33
goto g
i:aC=int64(*_i8(a,uint32(q)))
r=q+1
V=aC+U*33
goto h
j:aB=int64(*_i8(a,uint32(p)))
q=p+1
U=aB+T*33
goto i
t:aA=int64(*_i8(a,uint32(e)))
p=c+9
T=aA+d*33
goto j
v:aj= *_i32(a,uint32(F)+80)
i=0
x:u= *_i32(a,uint32(i+aj))
aH= *_i64(a,uint32(u)+8)
if aH!=Z|int64(-9223372036854775807-1){goto c
}
ak= *_i32(a,uint32(u)+16)
if ak!=20{goto c
}
H=20
v=u+H
w=8677643
I=H
y:J=int32(*_u8(a,uint32(v)))
K=int32(*_u8(a,uint32(w)))
if J==K{goto z
}
N=J-K
A:if N!=0{goto c
}
O=g+i<<2
P=O+48
aI= *_i64(a,uint32(P))
Q=O+56
al= *_i32(a,uint32(Q))
*_i32(a,uint32(h)+8)=al
*_i64(a,uint32(h))=aI
aJ= *_i64(a,uint32(b))
am= *_i32(a,uint32(b)+8)
*_i32(a,uint32(Q))=am
*_i64(a,uint32(P))=aJ
Fn13803(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto r
c:R=i+4
if G<<2!=R{i=R
goto x
}
goto w
z:x=1
L=I-x
if L!=0{v=v+x
w=w+x
I=L
goto y
}
N=0
goto A
}
func Fn9157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,f,t,c,u,g,h,i,v,w,x,y,d,z,j,b int32
var A,B,k,e,l,n,o,p,q,C,D,E,F,G,r,H int32
var I,J,K int32
if l1==0{goto c
}
s=Fn13251(m,l1,8498039,4)
a=m.M
if s==0{goto c
}
f=0
Fn10898(m,f,2,9032741,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:c=Fn11438(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
g=1
h=int32(uint32(l0*3)>>2)+g
*_i32(a,uint32(c)+16)=h
i=c+20
v=Fn5951(m,i,h,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto e
}
d=Fn11462(m,(l0+28)&56)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d)+16)=l0
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j= *_i32(a,uint32(c)+16)
if j<0{goto b
}
b=Fn8685(m,i,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+16)
if uint32(l0)<=uint32(B){goto f
}
F=int32(*_u8(a,uint32(b)+4))
if F&64!=0{goto b
}
G= *_i32(a,uint32(b))
r=G-1
*_i32(a,uint32(b))=r
if r!=0{goto b
}
g:Fn11415(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:Fn13880(m,8468746,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11415(m,d)
a=m.M
K=m.ExcPending
if K==0{return 0
}
a:return 0
e:Fn13880(m,8497948,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn11415(m,c)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
f:k=20
e=k
h:l=int32(*_u8(a,uint32(e+b)))
switch l-43{case 0:o=46
goto i
default:case 18:goto j
}
o=l
i: *_u8(a,uint32(e+d))=uint8(o)
p=e+1
if 0-l0+p!=20{e=p
goto h
}
q= *_i32(a,uint32(b)+4)
if q&64!=0{goto d
}
if q&128!=0{goto k
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=0
*_u8(a,uint32(l0+(d+k)))=uint8(E)
return d
j:n= *_i32(a,uint32(b)+4)
if n&64!=0{goto b
}
if n&128==0{goto g
}
Fn38023(m,b)
a=m.M
goto b
k:Fn38023(m,b)
a=m.M
goto d
}
func Fn9445(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,W,b,X,o,Y,Z,aa,ab,A,ac,B,ad,ae,p,e int32
var d,q,af,C,r,D,h,i,E,ag,ah,F,s,G,t,j int32
var ai,aj,ak,H,u,I,v,f,g,w,al,am,J,K,L,k int32
var l,an,ao,ap,aq,ar,N,O,x,as,at,P,au,Q,av,aw int32
var n,ax,R,ay,az,aA,aB,aC,aD,S,T,aE,U,aF,aG,c int32
var V,aH,aI,y,aJ int64
_=aH
z=0
W=m.G0
b=W-32
m.G0=b
X= *_i32(a,uint32(l0)+128)
if X==z{goto k
}
*_i32(a,uint32(b)+28)=0
o= -1
Y= *_i32(a,uint32(l1))
Z=Fn11837(m,Y,b+28,b+24,b+20)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z== -1{goto l
}
p=l0+104
e= *_i32(a,uint32(b)+28)
if e==0{goto m
}
ai=int32(*_u8(a,uint32(e)))
if ai==42{goto n
}
o:ak= *_i32(a,uint32(l0)+4)
H=ak+20
u=0
I=int32(*_u8(a,uint32(e)))
if I==u{k=H
l=u
goto c
}
v=e+1
f=H
g=I
p:w=int32(*_u8(a,uint32(f)))
if w==0{goto q
}
if g==w{goto e
}
al=Fn37838(m,g)
a=m.M
am=Fn37838(m,w)
a=m.M
if al==am{goto e
}
k=f
l=g
c:an=Fn37838(m,l)
a=m.M
ao=int32(*_u8(a,uint32(k)))
ap=Fn37838(m,ao)
a=m.M
if an-ap==0{goto f
}
c=0
a:m.G0=b+32
return c
k:c=z
goto a
b:return 0
l:ab=int32(*_u8(a,uint32(l1)+9))
if ab==0{c=o
goto a
}
A= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(A))
B=ac-1
*_i32(a,uint32(A))=B
if B!=0{c=o
goto a
}
ad= *_i32(a,uint32(l1))
Fn11415(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
c=o
goto a
g:x= *_i32(a,uint32(O))
as=int32(*_u8(a,uint32(x)+5))
if as&2==0{goto r
}
az= *_i32(a,uint32(x)+20)
aA= *_i32(a,uint32(az)+4)
aB= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+4)=aB
*_i32(a,uint32(b))=aA
Fn10898(m,0,2,9199840,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD=int32(*_u8(a,uint32(l1)+9))
if aD==0{goto s
}
S= -1
T= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(T))
U=aE-1
*_i32(a,uint32(T))=U
if U!=0{c=S
goto a
}
aF= *_i32(a,uint32(l1))
Fn11415(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
c=S
goto a
m:d= *_i32(a,uint32(l1))
V= *_i64(a,uint32(d)+8)
if V==0{goto t
}
y=V
u:q= *_i32(a,uint32(p)+16)
af= *_i32(a,uint32(p)+12)
C= *_i32(a,uint32(q+(af|base.I32_wrap_i64(y))<<2))
if C== -1{goto v
}
r=C+q
D= *_i32(a,uint32(r)+24)
if D==d{t=r
goto h
}
h=r
i=D
w:aJ= *_i64(a,uint32(h)+16)
if aJ!=y{goto d
}
if i==0{goto d
}
E= *_i32(a,uint32(i)+16)
ag= *_i32(a,uint32(d)+16)
if E!=ag{goto d
}
ah=Fn37983(m,i+20,d+20,E)
a=m.M
if ah==0{t=h
goto h
}
d:F= *_i32(a,uint32(h)+12)
if F== -1{goto x
}
s=F+q
G= *_i32(a,uint32(s)+24)
if G!=d{h=s
i=G
goto w
}
t=s
h:j=t
i:if j!=0{O=j
goto g
}
c=0
goto a
t:aH=Fn13772(m,d)
a=m.M
aI= *_i64(a,uint32(d)+8)
y=aI
goto u
v:j=0
goto i
x:j=0
goto i
f:aq= *_i32(a,uint32(b)+24)
ar= *_i32(a,uint32(b)+20)
N=Fn13251(m,p,aq,ar)
a=m.M
if N!=0{O=N
goto g
}
c=0
goto a
n:aj=int32(*_u8(a,uint32(e)+1))
if aj==0{goto f
}
goto o
y:k=K
l=u
goto c
q:k=f
l=g
goto c
e:J=1
K=f+J
L=int32(*_u8(a,uint32(v)))
if L!=0{v=v+J
f=K
g=L
goto p
}
goto y
r:at=int32(*_u8(a,uint32(l1)+9))
if at==0{goto j
}
P= *_i32(a,uint32(l1))
au= *_i32(a,uint32(P))
Q=au-1
*_i32(a,uint32(P))=Q
if Q!=0{goto j
}
av= *_i32(a,uint32(l1))
Fn11415(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
j:n= *_i32(a,uint32(x)+8)
*_i32(a,uint32(l1))=n
ax=int32(*_u8(a,uint32(n)+4))
if ax&64==0{R=1
ay= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ay+R
*_i32(a,uint32(l1)+8)=262
c=R
goto a
}
*_i32(a,uint32(l1)+8)=6
c=1
goto a
s:c= -1
goto a
}
func Fn9578(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,e,C,c,f,D,l,E,F,g,G,H,n,o,I int32
var d,h,J,p,K,L,i,N,q,O,P,j,k,r,s,t int32
var u,v,w,x,Q,R,S,T,y,z int32
var A,U,V,W,X,Y,Z int64
B=m.G0
b=B-32
m.G0=b
A= -1
*_i64(a,uint32(b)+16)=A
*_i64(a,uint32(b)+8)=A
e= *_i32(a,uint32(l0)+28)
if uint32(e-5)<=4294967292{goto f
}
c= *_i32(a,uint32(l0)+16)
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto g
}
l=1
E=Fn11526(m,f,b+24,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{j=f
k=l
goto c
}
h:g=l0- -64
G=int32(*_u8(a,uint32(l0)+72))
if G==6{goto i
}
n=2
o=Fn11520(m,g,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if o!=0{d=o
goto d
}
u=9
v=g
w=n
x=4
j:Fn11503(m,u,w,0,x,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k:m.G0=b+32
return
b: *_i32(a,uint32(c)+40)=4
X= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+32)=X
Fn13803(m,c+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+48)=d
S=int32(*_u8(a,uint32(d)+4))
if S&64!=0{goto l
}
T= *_i32(a,uint32(d))
*_i32(a,uint32(d))=T+1
y=262
m: *_i32(a,uint32(c)+56)=y
z=4
*_i32(a,uint32(c)+72)=z
Y= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+64)=Y
*_i32(a,uint32(c)+88)=z
Z= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+80)=Z
goto k
e:u=t
v=r
w=s
x=0
goto j
f:Fn11502(m,2,4)
a=m.M
C=m.ExcPending
if C==0{r=0
s=0
t=1
goto e
}
a:return
c:r=j
s=k
t=9
goto e
g:U= *_i64(a,uint32(f))
*_i64(a,uint32(b)+24)=U
goto h
d:if e==2{goto b
}
h=l0+80
J=int32(*_u8(a,uint32(l0)+88))
if J==4{goto n
}
p=3
K=Fn11526(m,h,b+16,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{j=h
k=p
goto c
}
o:if e!=4{goto b
}
i=l0+96
N=int32(*_u8(a,uint32(l0)+104))
if N==4{goto p
}
q=4
O=Fn11526(m,i,b+8,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto b
}
j=i
k=q
goto c
i:H= *_i32(a,uint32(g))
d=H
goto d
n:V= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=V
goto o
p:W= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=W
goto b
l:y=6
goto m
}
func Fn9647(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,K,v,L,k,w,x,y,N,z,A,B,C,O,D int32
var E,P,Q,b,f,R,i,l,c,d,S,n,T,U,V,W int32
var X,Y,o,Z,p,aa,q,e,r,ab,ac,ad,F,G,H,h int32
var j,ae,af,ag,g,I,ah,ai,s,aj,J,ak int32
_=af
t=0
u=1
K= *_i32(a,uint32(l0)+28)
if K!=u{goto m
}
k=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==6{goto n
}
x=1
if w==x{goto g
}
y=Fn11520(m,k,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if y!=0{b=y
goto h
}
z=9
A=k
B=x
C=5
o:Fn11503(m,z,B,0,C,A)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
d:return
i:s= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=J
*_i32(a,uint32(l1)+4)=aj
*_i32(a,uint32(l1))=s
if J&65280==0{goto d
}
ak= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ak+1
goto d
h:f=0
R=m.G0
i=R-16
m.G0=i
l= *_i32(a,uint32(b)+16)
if l==f{g=f
goto b
}
c=b+20
d=c+l
S=int32(*_u8(a,uint32(c)))
if S==91{goto p
}
o=0
Z=m.G0
p=Z-16
m.G0=p
if c==o{q=o
goto j
}
if d==0{q=o
goto j
}
aa=Fn9754(m,p+12,c,d)
a=m.M
q=base.B2i32(aa==0)
j:m.G0=p+16
if q==1{g=f
goto b
}
if c==0{goto q
}
if d==0{goto r
}
if uint32(d)<=uint32(c){h=1
goto c
}
e=c
s:r=0
ab=int32(*_u8(a,uint32(e)))
switch ab-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:F=e
goto k
default:h=r
case 4:goto t
}
c:j=h
e:if j==1{g=f
goto b
}
f: *_i32(a,uint32(i))=8455570
ae= *(*int32)(unsafe.Add(a,_consts[76]))
af=Fn11991(m,ae,0,9057210,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g= -1
b:m.G0=i+16
if g== -1{goto d
}
I= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(I)+16)
Fn11636(m,ah,I,8455570,4,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto i
g:E= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(E)+16)
Fn11632(m,P,E,8455570,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
n:D= *_i32(a,uint32(k))
if D!=0{b=D
goto h
}
goto g
m:v=1
Fn11502(m,v,v)
a=m.M
L=m.ExcPending
if L==0{z=u
A=t
B=t
C=0
goto o
}
a:return
p:n=d-1
T=int32(*_u8(a,uint32(n)))
if T!=93{goto f
}
if l==1{goto l
}
U=int32(*_u8(a,uint32(b)+21))
if U|32!=118{goto l
}
V=Fn9799(m,b+21,n,23633176)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto f
}
g=f
goto b
l:X=Fn9798(m,b+21,n,23633176)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto f
}
g=f
goto b
q:j=0
goto e
r:j=0
goto e
u:h=G
goto c
k:G=1
H=F+G
if uint32(H)<uint32(d){e=H
goto s
}
goto u
t:if d-e<3{goto v
}
ac=int32(*_u8(a,uint32(e)+1))
switch ac-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto w
default:h=r
goto c
}
v:j=0
goto e
w:ad=int32(*_u8(a,uint32(e)+2))
switch ad-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:F=e+2
goto k
default:h=r
goto c
}
}
func Fn10125(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aj,f,J,K,L,ak,l,al,am,an,n,q,u,N,ao,ap int32
var b,c,O,aq,v,r,P,ar,as,g,at,au,av,w,aw,ax int32
var Q,h,ay,x,R,y,S,az,z,T,aA,s,A,d,e,aB int32
var aC,U,aD,V,i,aE,B,W,aF,aG,X,aH,Y,j,aI,C int32
var Z,D,aJ,aK,aa,k,aL,E,ab,aM,F,o,aN,p,t,aO int32
var ac,aP,G,ad,H,aQ,I,ae int32
var af,ag,ah,ai int64
aj=m.G0
f=aj-32
m.G0=f
J= *_i32(a,uint32(l2)+12)
if J==0{goto g
}
K=9018704
L=301
ak= *_i32(a,uint32(J)+8)
l=Fn37981(m,ak,0,10)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if l<0{s=K
A=L
goto c
}
am= *(*int32)(unsafe.Add(a,_consts[77]))
an= *_i32(a,uint32(am)+4)
if an<=l{s=K
A=L
goto c
}
n=0
if l<n{b=n
goto a
}
q= *(*int32)(unsafe.Add(a,_consts[77]))
if q==0{b=n
goto a
}
u= *_i32(a,uint32(q)+4)
if uint32(u)<=uint32(l){b=n
goto a
}
N=u+(l^ -1)
if uint32(u)<=uint32(N){b=n
goto a
}
ao= *_i32(a,uint32(q)+12)
ap= *_i32(a,uint32(q)+8)
b=ao+ap*N
a:c=Fn38022(m,24)
a=m.M
af=0
*_i64(a,uint32(c)+4)=af
*_i32(a,uint32(c))=8589633
*_i64(a,uint32(c)+12)=af
*_i32(a,uint32(c)+20)=0
O= *_i32(a,uint32(b)+148)
aq= *_i32(a,uint32(O)+64)
if aq==0{H=c
goto d
}
v=O
r=20
P=0
h:ar= *_i32(a,uint32(v)+68)
as=int32(*_u8(a,uint32(ar+r+4)))
if as==101{goto i
}
z=v
j:T=P+1
aA= *_i32(a,uint32(z)+64)
if uint32(T)<uint32(aA){v=z
r=r+28
P=T
goto h
}
H=c
d:aQ= *_i32(a,uint32(l0))
I=aQ+12
k:ae= *_i32(a,uint32(I))
if ae!=0{I=ae+16
goto k
}
*_i32(a,uint32(I))=H
m.G0=f+32
return
c:d=Fn38022(m,24)
a=m.M
ah=0
*_i64(a,uint32(d)+4)=ah
*_i32(a,uint32(d))=8649546
*_i64(a,uint32(d)+12)=ah
*_i32(a,uint32(d)+20)=0
e=Fn38022(m,24)
a=m.M
ai=0
*_i64(a,uint32(e)+4)=ai
*_i32(a,uint32(e))=8965495
*_i64(a,uint32(e)+12)=ai
*_i32(a,uint32(e)+20)=0
aB= *_i32(a,uint32(l0))
aC= *(*int32)(unsafe.Add(a,_consts[78]))
U= *_i32(a,uint32(aC<<2)+uint32(_consts[79]))
aD=Fn37997(m,U)
a=m.M
V=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=6
*_i32(a,uint32(i))=8530283
aE=Fn9952(m,U,aD)
a=m.M
*_i32(a,uint32(i)+16)=V
*_i32(a,uint32(i)+12)=V
*_i32(a,uint32(i)+8)=aE
B=aB+8
l:W= *_i32(a,uint32(B))
if W!=0{B=W+12
goto l
}
*_i32(a,uint32(B))=i
aF= *_i32(a,uint32(l0))
aG= *(*int32)(unsafe.Add(a,_consts[80]))
X= *_i32(a,uint32(aG<<2)+uint32(_consts[81]))
aH=Fn37997(m,X)
a=m.M
Y=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=6
*_i32(a,uint32(j))=8711517
aI=Fn9952(m,X,aH)
a=m.M
*_i32(a,uint32(j)+16)=Y
*_i32(a,uint32(j)+12)=Y
*_i32(a,uint32(j)+8)=aI
C=aF+8
m:Z= *_i32(a,uint32(C))
if Z!=0{C=Z+12
goto m
}
*_i32(a,uint32(C))=j
*_i32(a,uint32(f))=A
D=Fn9949(m,8447544,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
aK=Fn37997(m,D)
a=m.M
aa=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=4
*_i32(a,uint32(k))=8984818
aL=Fn9952(m,D,aK)
a=m.M
*_i32(a,uint32(k)+16)=aa
*_i32(a,uint32(k)+12)=aa
*_i32(a,uint32(k)+8)=aL
Fn38023(m,D)
a=m.M
E=d+8
n:ab= *_i32(a,uint32(E))
if ab!=0{E=ab+12
goto n
}
*_i32(a,uint32(E))=k
aM=Fn37997(m,s)
a=m.M
F=aM+1
o=Fn38022(m,F)
a=m.M
if o==0{goto e
}
if F==0{goto e
}
base.MemoryCopy(m,o,s,F)
e:aN=Fn37997(m,o)
a=m.M
p=Fn38022(m,16)
a=m.M
*_i64(a,uint32(p)+4)=1
t= *_i32(a,uint32(e)+4)
if t!=0{goto o
}
p: *_i32(a,uint32(p)+12)=aN
*_i32(a,uint32(p))=o
*_i32(a,uint32(e)+4)=p
aP=Fn38006(m,o,9357596)
a=m.M
if aP!=0{goto q
}
r:G=d+12
s:ad= *_i32(a,uint32(G))
if ad!=0{G=ad+16
goto s
}
*_i32(a,uint32(G))=e
H=d
goto d
g:s=8561648
A=3
goto c
b:return
i:g=Fn38022(m,24)
a=m.M
ag=0
*_i64(a,uint32(g)+4)=ag
*_i32(a,uint32(g))=8928212
*_i64(a,uint32(g)+12)=ag
*_i32(a,uint32(g)+20)=0
at= *_i32(a,uint32(b)+148)
au= *_i32(a,uint32(at)+68)
av= *_i32(a,uint32(au+r))
*_i32(a,uint32(f)+16)=av
w=Fn9949(m,8442666,f+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax=Fn37997(m,w)
a=m.M
Q=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=6
*_i32(a,uint32(h))=8699416
ay=Fn9952(m,w,ax)
a=m.M
*_i32(a,uint32(h)+16)=Q
*_i32(a,uint32(h)+12)=Q
*_i32(a,uint32(h)+8)=ay
Fn38023(m,w)
a=m.M
x=g+8
t:R= *_i32(a,uint32(x))
if R!=0{x=R+12
goto t
}
*_i32(a,uint32(x))=h
y=c+12
u:S= *_i32(a,uint32(y))
if S!=0{y=S+16
goto u
}
*_i32(a,uint32(y))=g
az= *_i32(a,uint32(b)+148)
z=az
goto j
o:aO= *_i32(a,uint32(t)+4)
if aO==0{goto f
}
ac= *_i32(a,uint32(t))
if ac==0{goto f
}
Fn38023(m,ac)
a=m.M
f:Fn38023(m,t)
a=m.M
goto p
q: *_i32(a,uint32(p)+8)=1
goto r
}
func Fn10170(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,t,b,f,u,k,d,v,w,x,y,g,h,l,n,z int32
var A,B,o,C,D,E,F,G,H,e,i,p,I,J,q,r int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,s int32
var c int32
_,_,_,_,_=L,P,S,V,Y
j=0
t=m.G0
b=t-48
m.G0=b
*_i32(a,uint32(b)+44)=j
f= *(*int32)(unsafe.Add(a,_consts[82]))
if f==j{goto f
}
u=int32(*_u8(a,uint32(f)))
if u!=0{goto g
}
k=0
h:d=k
i:v=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if v==0{goto j
}
if l0==0{goto c
}
x=int32(*_u8(a,uint32(l0)))
if x==0{goto c
}
y=Fn37997(m,l0)
a=m.M
g=y+1
h=Fn38022(m,g)
a=m.M
if h==0{goto d
}
if g==0{goto d
}
base.MemoryCopy(m,h,l0,g)
d:e=h
e:i=0
p=Fn9863(m,e,8437053,i,28082504)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=p
if p==0{goto k
}
Fn38023(m,e)
a=m.M
K= *(*int32)(unsafe.Add(a,_consts[85]))
L=Fn37951(m,9725555,26,1,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b))=8438485
*_i32(a,uint32(b)+4)=9432964
O= *(*int32)(unsafe.Add(a,_consts[85]))
P=Fn37939(m,O,9843126,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[85]))
S=Fn37939(m,R,9744686,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[85]))
V=Fn37951(m,9822935,90,1,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[85]))
Y=Fn37926(m,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *_i32(a,uint32(b)+44)
if s==0{c=i
goto b
}
Fn38023(m,s)
a=m.M
c=i
b:m.G0=b+48
return c
f:d=0
goto i
g:k=f
goto h
j:Fn9927(m,3,1,9317785,9065713,0)
a=m.M
w=m.ExcPending
if w==0{c= -1
goto b
}
a:return 0
c:l= -1
n= *(*int32)(unsafe.Add(a,_consts[84]))
z=int32(*_u8(a,uint32(n)))
if z==0{c=l
goto b
}
A=Fn9864(m,b+44,n,l1+20)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{c=l
goto b
}
o= *_i32(a,uint32(b)+44)
C=Fn37997(m,d)
a=m.M
D=int32(*_u8(a,uint32(C+d-1)))
if D==47{goto l
}
*_i32(a,uint32(b)+40)=o
*_i32(a,uint32(b)+36)=47
*_i32(a,uint32(b)+32)=d
G=Fn9949(m,8607028,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=G
goto e
l: *_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)=d
E=Fn9949(m,8606821,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=E
goto e
k:Fn9928(m,3,d,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn38023(m,e)
a=m.M
q= -1
r= *_i32(a,uint32(b)+44)
if r==0{c=q
goto b
}
Fn38023(m,r)
a=m.M
c=q
goto b
}
func Fn10403(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,n,E,d,F,e,G,o,p,H,q,f,I int32
var J,c,g,K,r,s,L,t,h,N,O,u,v,P,Q,i int32
var w,x,R,S,T,U,y,V,W,X,z,A,j,k,l,Y int32
var Z,aa,ab int64
B=m.G0
b=B-80
m.G0=b
C= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if D!=3{goto h
}
e=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G!=6{goto i
}
q= *_i32(a,uint32(e))
if q!=0{f=q
goto d
}
c=0
j:g=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K!=6{goto k
}
t= *_i32(a,uint32(g))
if t!=0{h=t
goto e
}
u=0
l:v=l0+80
P=Fn11608(m,v,b+32,b+12,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto m
}
S= *_i32(a,uint32(c)+16)
if S!=18{goto f
}
Z= *_i64(a,uint32(c)+20)
aa= *_i64(a,uint32(c+28))
ab=int64(*_u16(a,uint32(c+36)))
if Z^8083731784194618472|(aa^8660268587445809256)|(ab^27763)!=0{goto f
}
Fn11603(m,b+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn11511(m,1,9239421,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=b+80
return
h:n=3
Fn11502(m,n,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
F=m.ExcPending
if F==0{goto b
}
a:return
c:Fn11503(m,l,k,0,16,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
g:j=z
k=A
l=9
goto c
d:I= *_i32(a,uint32(f)+16)
J=Fn37997(m,f+20)
a=m.M
if I==J{c=f
goto j
}
j=e
k=1
l=9
goto c
i:o=1
p=Fn11520(m,e,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p!=0{f=p
goto d
}
z=e
A=o
goto g
e:N= *_i32(a,uint32(h)+16)
O=Fn37997(m,h+20)
a=m.M
if N==O{u=h
goto l
}
j=g
k=2
l=9
goto c
k:r=2
s=Fn11520(m,g,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if s==0{z=g
A=r
goto g
}
h=s
goto e
m:i= *_i32(a,uint32(b)+8)
if i!=0{goto n
}
w=9
o:if i!=0{goto p
}
x=12
q:Fn11503(m,w,3,i,x,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
n:w=2
goto o
p:x=0
goto q
f:y=0
V=Fn1862(m,C-24,y,c,u,b+12,y)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
Fn11603(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn10716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,B,b,C,c,o,p,q,D,r,E,s,F,e,G,H int32
var I,J,K,t,h,i,j,k,l,u,L,N,v,w,O,P int32
var x int32
var y,z,A,Q float64
var g,R,S,T,U,V,f,d,W int64
n=0
y=float64(0)
B=m.G0
b=B-48
m.G0=b
C= *_i32(a,uint32(l3))
g= -2
if l2==n{f=g
goto a
}
c= *_i32(a,uint32(l3))
o=int32(*_u8(a,uint32(c)))
if uint32(o)<=250{goto g
}
switch o-251{case 0:goto h
case 1:goto i
case 2:goto j
default:}
if uint32(l2)<9{f=g
goto a
}
*_i32(a,uint32(l3))=c+9
V=int64(*_u32(a,uint32(c)+1))
f=V
a:d=f
b:if d==0{goto k
}
q=base.I32_wrap_i64(d)
if l2==0{goto e
}
D= *_i32(a,uint32(l3))
if uint32(q)<=uint32(l2+(C-D)){goto e
}
r=0
Fn10898(m,r,2,8513877,r)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
*_i32(a,uint32(l3))=0
d:m.G0=b+48
return
f:l= *_i32(a,uint32(l1)+88)
if uint32(l-1)<=5{goto l
}
*_i32(a,uint32(b)+44)=i
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b)+36)=k
*_i32(a,uint32(b)+32)=h
w=Fn13852(m,0,8443243,b+32)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
*_i32(a,uint32(l0))=w
P= *_i32(a,uint32(w)+4)
if P&64!=0{goto m
}
x=262
n: *_i32(a,uint32(l0)+8)=x
goto d
g: *_i32(a,uint32(l3))=c+1
R=int64(*_u8(a,uint32(c)))
d=R
goto b
j:if uint32(l2)<4{f=g
goto a
}
*_i32(a,uint32(l3))=c+4
T=int64(*_u16(a,uint32(c)+1))
U=int64(*_u8(a,uint32(c)+3))
d=T|U<<16
goto b
i:if uint32(l2)<3{f=g
goto a
}
*_i32(a,uint32(l3))=c+3
S=int64(*_u16(a,uint32(c)+1))
d=S
goto b
h: *_i32(a,uint32(l3))=c+1
d= -1
goto b
k:p=0
h=9844351
i=p
A=y
j=n
k=p
goto f
e:if uint64(d)<=7{goto o
}
e= *_i32(a,uint32(l3))
G=int32(*_u8(a,uint32(e)+5))
H= *_i32(a,uint32(e)+1)
I=int32(*_u8(a,uint32(e)))
if 12<=uint64(d){goto p
}
z=y
q:J=int32(*_u8(a,uint32(e)+7))
K=int32(*_u8(a,uint32(e)+6))
*_i32(a,uint32(l3))=e+q
if I!=0{goto r
}
t=9844351
s:h=t
i=J
A=z
j=K
k=H*24+G
goto f
c:return
o:s=0
Fn10898(m,s,2,8922278,s)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
*_i32(a,uint32(l3))=0
goto d
p:W=int64(*_i32(a,uint32(e)+8))
z=base.F64_convert_i64_u(W)
goto q
r:t=9510599
goto s
l: *_i32(a,uint32(b+16))=l
Q=Fn37887(m,float64(10),base.F64_convert_i32_u(6-l))
a=m.M
*_i32(a,uint32(b+20))=base.I32_trunc_sat_f64_u(base.F64_div(A,Q))
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=h
u=Fn13852(m,0,8443374,b)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
*_i32(a,uint32(l0))=u
N= *_i32(a,uint32(u)+4)
if N&64!=0{goto t
}
v=262
u: *_i32(a,uint32(l0)+8)=v
goto d
t:v=6
goto u
m:x=6
goto n
}
func Fn11187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,s,t,u,v,l,w,c,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,N,n,o,O,P,p,Q int32
var R,S,h,T,f,U,V,q,W,X,Y,r,Z,g,aa,ab int32
var i,ac,ad,j,ae,af,k,ag,ah int32
var ai int64
_=y
d=m.G0
b=d+ -64
m.G0=b
switch l2{case 0:goto f
case 1:goto g
default:}
b:if l0==0{goto d
}
n=8783558
o=8663540
O= *_i32(a,uint32(l0)+8)
P=Fn37997(m,n)
a=m.M
p=Fn13251(m,O,n,P)
a=m.M
if p==0{goto h
}
Q= *_i32(a,uint32(p))
R=Fn37997(m,o)
a=m.M
S=Fn13251(m,Q,o,R)
a=m.M
h=S
i:if h==0{goto d
}
Fn11184(m,d+-40,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=0
*_i32(a,uint32(b)+40)=f
U=Fn11607(m,h,f,f,f,d+-20,d+-24)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto j
}
r= *_i32(a,uint32(b)+44)
Z=int32(*_u8(a,uint32(r)+6))
if Z&4==0{j=r
goto e
}
g=Fn11446(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+44)
base.MemoryCopy(m,g,ab,int32(156))
i= *_i32(a,uint32(g)+8)
ac=int32(*_u8(a,uint32(i)+4))
if ac&64!=0{j=g
goto e
}
ad= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ad+1
j=g
e:ae= *_i32(a,uint32(b)+56)
af= *_i32(a,uint32(b)+52)
k=0
Fn12023(m,j,ae,af,k,1,d+-40,k,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:Fn13803(m,d+-40)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:m.G0=b- -64
return
g:if l3==0{goto b
}
w=m.G0
c=w-32
m.G0=c
x= *(*int32)(unsafe.Add(a,_consts[86]))
y=Fn11547(m,c+16,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[86]))
B= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(l1))
Fn11636(m,A,B,8965495,7,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[86]))
F= *_i32(a,uint32(c)+16)
ai=int64(*_u32(a,uint32(l1)+4))
Fn11635(m,E,F,8984818,4,ai)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn11184(m,c,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[86]))
J= *_i32(a,uint32(c)+16)
Fn11631(m,I,J,8551057,6,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn13803(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn11994(m,c+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
m.G0=c+32
goto b
f:e=l1
k:s= *_i32(a,uint32(e)+16)
t= *_i32(a,uint32(e)+12)
u= *_i32(a,uint32(e))
*_i32(a,uint32(b)+16)=u+20
Fn10898(m,t,s,8635152,d+-48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l= *_i32(a,uint32(e)+24)
if l!=0{e=l
goto k
}
goto b
a:return
h:h=0
goto i
j:q= *_i32(a,uint32(b)+40)
if q==0{goto c
}
*_i32(a,uint32(b))=q
Fn13878(m,8633886,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+40)
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
goto c
}
func Fn11604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,K,L,N,O,P,g,Q,R,c,S,u,T,U,v int32
var V,w,W,x,y,j,X,z,q,d,Y,Z,e,h,A,aa int32
var ab,B,ac,C,ad,D,E,k,ae,F,r,f,af,ag,l,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,G int32
var H,ax,n,ay,I,az,aA,aB,aC,i,aD,aE,J,aF,aG,aH int32
var aI,aJ,aK,s int32
var o,aL,aM,p,aN,aO int64
b=l0
l:t=int32(*_u8(a,uint32(b)+8))
if t!=10{goto m
}
aI= *_i32(a,uint32(b))
b=aI+8
goto l
b:return s
n:aJ=Fn13655(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
s=aJ
goto b
m:switch t-6{case 0:goto o
case 1:goto p
case 2:goto q
default:}
goto n
q:G= *_i32(a,uint32(b))
H= *_i32(a,uint32(G)+16)
ax= *(*int32)(unsafe.Add(a,_consts[87]))
if H==ax{goto r
}
J= *_i32(a,uint32(H)+4)
aF= *_i32(a,uint32(J)+16)
aG=Fn13785(m,J+20,aF,8956831,10)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return aG
p:c= *_i32(a,uint32(b))
S= *_i32(a,uint32(c)+24)
if S!=2{goto c
}
o=0
u=0
T=int32(*_u8(a,uint32(c)+8))
if T&4!=0{goto s
}
w= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(w+(W|base.I32_wrap_i64(o))<<2))
if x== -1{q=u
goto d
}
y=x
t:j=y+w
aM= *_i64(a,uint32(j)+16)
if aM!=o{goto f
}
X= *_i32(a,uint32(j)+24)
if X!=0{goto f
}
d=j
g:if d==0{goto u
}
Y=int32(*_u8(a,uint32(d)+8))
if Y!=10{e=d
goto h
}
Z= *_i32(a,uint32(d))
e=Z+8
h:h= *_i32(a,uint32(b))
p=1
A=0
aa=int32(*_u8(a,uint32(h)+8))
if aa&4!=0{goto v
}
C= *_i32(a,uint32(h)+16)
ad= *_i32(a,uint32(h)+12)
D= *_i32(a,uint32(C+(ad|base.I32_wrap_i64(p))<<2))
if D== -1{r=A
goto e
}
E=D
w:k=E+C
aO= *_i64(a,uint32(k)+16)
if aO!=p{goto i
}
ae= *_i32(a,uint32(k)+24)
if ae!=0{goto i
}
f=k
j:if f==0{goto c
}
af=int32(*_u8(a,uint32(f)+8))
if af==10{goto x
}
l=f
y:if e==0{goto c
}
ah=int32(*_u8(a,uint32(l)+8))
if ah==6{goto z
}
c:ai= *(*int32)(unsafe.Add(a,_consts[88]))
aj= *_i32(a,uint32(ai)+208)
return aj
o:if l1!=0{goto A
}
g= *_i32(a,uint32(b))
Q=int32(*_u8(a,uint32(g)+4))
if Q&64!=0{s=g
goto b
}
R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+1
return g
A:K= *_i32(a,uint32(l1)+16)
L= *_i32(a,uint32(K)+4)
N= *_i32(a,uint32(b))
O=Fn11828(m,L,N)
a=m.M
P=m.ExcPending
if P==0{return O
}
a:return 0
z:ak=int32(*_u8(a,uint32(e)+8))
switch ak-6{case 0:goto B
default:case 2:goto C
}
av= *(*int32)(unsafe.Add(a,_consts[88]))
aw= *_i32(a,uint32(av)+208)
return aw
d:d=q
goto g
s:aL=int64(*_u32(a,uint32(c)+20))
if uint64(o)<uint64(aL){goto D
}
E:d=0
goto g
D:U= *_i32(a,uint32(c)+16)
v=U+base.I32_wrap_i64(o)<<4
V=int32(*_u8(a,uint32(v)+8))
if V!=0{q=v
goto d
}
goto E
F:q=u
goto d
f:z= *_i32(a,uint32(j)+12)
if z!= -1{y=z
goto t
}
goto F
u:e=0
goto h
e:f=r
goto j
v:aN=int64(*_u32(a,uint32(h)+20))
if uint64(p)<uint64(aN){goto G
}
H:f=0
goto j
G:ab= *_i32(a,uint32(h)+16)
B=ab+base.I32_wrap_i64(p)<<4
ac=int32(*_u8(a,uint32(B)+8))
if ac!=0{r=B
goto e
}
goto H
I:r=A
goto e
i:F= *_i32(a,uint32(k)+12)
if F!= -1{E=F
goto w
}
goto I
x:ag= *_i32(a,uint32(f))
l=ag+8
goto y
C:ap= *_i32(a,uint32(e))
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(aq)+4)
as= *_i32(a,uint32(l))
at=Fn11828(m,ar,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return at
B:al= *_i32(a,uint32(e))
am= *_i32(a,uint32(l))
an=Fn11828(m,al,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return an
r:n=G+48
ay=int32(*_u8(a,uint32(n)+6))
if ay&128==0{goto k
}
I= *_i32(a,uint32(n)+12)
if I==0{goto k
}
az= *_i32(a,uint32(I)+4)
aA= *_i32(a,uint32(n)+8)
aB=Fn11828(m,az,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
return aB
k:i= *_i32(a,uint32(n)+8)
aD=int32(*_u8(a,uint32(i)+4))
if aD&64!=0{s=i
goto b
}
aE= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aE+1
return i
}
func Fn11913(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,b,o,p,e,f,q,r,s,t,u,v,w,c,x,y int32
var z,A,B,C,g,D,E,F,h,G,H,I,J,K,L,d int32
var N,i,j,O,P,Q,R,S,T,U,k,l,V,W int32
n=m.G0
b=n-48
m.G0=b
Fn11853(m,l1+8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn11853(m,l1+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l1)+8)
q=int32(*_u16(a,uint32(f)))
if q!=64{goto b
}
r=int32(*_u16(a,uint32(e)))
if r!=64{goto b
}
s=int32(*_u8(a,uint32(e)+16))
if s!=6{goto b
}
t=int32(*_u8(a,uint32(f)+16))
if t!=6{goto d
}
u= *_i32(a,uint32(e)+8)
v= *_i32(a,uint32(f)+8)
w=int32(*_u16(a,uint32(f)+2))
c=Fn11865(m,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn11860(m,l0+8,c,u)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto e
}
E=int32(*_u8(a,uint32(c)+4))
if E&64!=0{goto b
}
F= *_i32(a,uint32(c))
h=F-1
*_i32(a,uint32(c))=h
if h!=0{goto b
}
Fn11415(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:Fn11909(m,b+24,f,512)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[89]))
if uint32(b)<=uint32(I){goto f
}
J= *(*int32)(unsafe.Add(a,_consts[90]))
Fn11891(m,b,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11892(m,J,b,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=Fn11847(m,l0,181,0,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
switch l2{case 0,3:goto g
default:}
h:j=int32(*_u8(a,uint32(b)+24))
if j!=1{goto i
}
P=1
*_u8(a,uint32(d)+25)=uint8(P)
Q= *_i32(a,uint32(b)+32)
R=Fn11904(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(d)+4)=R
T=int32(*_u8(a,uint32(d)+25))
if T==1{goto j
}
k:U=int32(*_u8(a,uint32(d)+26))
if U!=1{goto c
}
j:k= *(*int32)(unsafe.Add(a,_consts[91]))
l= *_i32(a,uint32(k)+56)
*_i32(a,uint32(d)+16)=l
*_i32(a,uint32(k)+56)=l+8
c:m.G0=b+48
return
a:return
f:Fn11863(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn13872(m,64,8937478,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:A=1
*_u8(a,uint32(l0))=uint8(A)
B=int32(*_u8(a,uint32(c)+4))
if B&64!=0{goto c
}
C= *_i32(a,uint32(c))
g=C-1
*_i32(a,uint32(c))=g
if g!=0{goto c
}
Fn11415(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
g:i=2
*_u8(a,uint32(l0))=uint8(i)
*_u8(a,uint32(d)+27)=uint8(i)
goto h
i: *_u8(a,uint32(d)+25)=uint8(j)
O= *_i32(a,uint32(b)+32)
*_i32(a,uint32(d)+4)=O
goto k
}
func Fn12069(m*base.Module,l0 int32){a:=m.M
var e,G,n,b,f,H,I,c,o,J,p,q,K,g,r,L int32
var j,N,s,O,P,t,u,h,Q,R,v,S,T,U,V,W int32
var X,Y,w,x,Z,aa,ab,k,ac,y,z,ad,ae,A,af,i int32
var ag,l,B,ah,ai,C,aj,ak,D,al,d,E,am,F,an int32
e=0
G=m.G0
n=32
b=G-n
m.G0=b
f= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(l0)+12)
I=m.G0
c=I-n
m.G0=c
o=b+28
J= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(o))=J
if f==e{i=e
goto c
}
p=9
if f==0{goto e
}
q= *_i32(a,uint32(f)+20)
if q==0{goto e
}
K= *_i32(a,uint32(f)+16)
g=K
r=q<<4
f:L=int32(*_u8(a,uint32(g+8)))
if L==0{goto d
}
j= *_i32(a,uint32(g))
N= *_i32(a,uint32(j)+20)
if N!=0{goto d
}
s= *_i32(a,uint32(j)+4)
O= *_i32(a,uint32(s)+16)
if O!=p{goto d
}
P=Fn37983(m,s+20,8999868,p)
a=m.M
if P==0{h=j
goto g
}
d:t=16
u=r-t
if u!=0{g=g+t
r=u
goto f
}
e:h=0
g:if h==0{i=e
goto c
}
Q= *_i32(a,uint32(h)+24)
if Q==0{i=e
goto c
}
R= *(*int32)(unsafe.Add(a,_consts[6]))
v=0
*_i32(a,uint32(c)+24)=v
S= *(*int32)(unsafe.Add(a,_consts[92]))
T=Fn11705(m,c+16,S,h,H,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!= -1{goto h
}
A= -1
i:Fn13803(m,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
i=A
c:m.G0=c+32
if i== -1{goto b
}
ag=int32(*_u8(a,uint32(l0)))
if ag==1{goto j
}
l=512
k:B= *_i32(a,uint32(l0)+12)
if B!=0{goto l
}
ak= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=ak
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+4)=D
Fn13870(m,l,9199246,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=D
m:E= *_i32(a,uint32(d)+4)
if E&64!=0{goto b
}
am= *_i32(a,uint32(d))
F=am-1
*_i32(a,uint32(d))=F
if F!=0{goto b
}
if E&128!=0{goto n
}
Fn11415(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=b+32
return
a:return
h:V= *(*int32)(unsafe.Add(a,_consts[92]))
W= *_i32(a,uint32(c)+16)
X= *(*int32)(unsafe.Add(a,_consts[88]))
Y= *_i32(a,uint32(X)+112)
w=0
x=Fn11639(m,V,W,Y,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(x)+8))
if aa==6{goto o
}
k=R
p:ac= *_i32(a,uint32(k)+16)
*_i32(a,uint32(c)+4)=k
if ac!=0{goto q
}
y=9844351
r: *_i32(a,uint32(c))=y
z=0
ad=Fn13852(m,z,9198538,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(o))=ad
A=z
goto i
o:ab= *_i32(a,uint32(x))
k=ab
goto p
q:y=9716809
goto r
j:l=2
goto k
l:ah= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b)+16)=ai
*_i32(a,uint32(b)+20)=ah
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=C
Fn13870(m,l,9199134,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=C
goto m
n:Fn38023(m,d)
a=m.M
goto b
}
func Fn12812(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,d,x,c,y,z,A,h,B,i,C,j,D,E,F,G int32
var H,I,J,k,K,L,l,N,e,O,n,P,Q,o,R,S int32
var T,p,q,U,r,s,V,W,X,t,b,Y,Z,aa,f,ab int32
var u,ac,v,ad,ae,af,g int32
var ag,ah int64
w=m.G0
d=w-32
m.G0=d
x= *_i32(a,uint32(l1)+4)
c=l0+x
y=int32(*_u8(a,uint32(c)+8))
if y==6{goto g
}
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(F)+4)
if 0<=G{goto h
}
i:T= *(*int32)(unsafe.Add(a,_consts[65]))
if T==0{goto j
}
k:Z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Z)+8)=0
c:aa= *_i32(a,uint32(l1)+4)
f=l0+aa
ab=int32(*_u8(a,uint32(f)+9))
if ab==0{goto d
}
u= *_i32(a,uint32(f))
ac= *_i32(a,uint32(u))
v=ac-1
*_i32(a,uint32(u))=v
if v!=0{goto d
}
ad= *_i32(a,uint32(f))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
d:af= *_i32(a,uint32(l0))
g=af+28
e:m.G0=d+32
return g
g:z= *_i32(a,uint32(c))
ag=int64(*_u32(a,uint32(z)+16))
A= *_i32(a,uint32(l1)+12)
h=l0+A
*_i32(a,uint32(h)+8)=4
*_i64(a,uint32(h))=ag
B=int32(*_u8(a,uint32(c)+9))
if B==0{goto f
}
i= *_i32(a,uint32(c))
C= *_i32(a,uint32(i))
j=C-1
*_i32(a,uint32(i))=j
if j!=0{goto f
}
D= *_i32(a,uint32(c))
Fn11415(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
f:g=l1+28
goto e
b:return 0
h:H=int32(*_u8(a,uint32(c)+8))
if H==1{goto l
}
l= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=l
N= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+20)=N
e= *_i32(a,uint32(c))
*_i32(a,uint32(d)+16)=e
if l&65280!=0{goto m
}
n:n=Fn11521(m,d+16,1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if n!=0{goto o
}
Fn13803(m,d+16)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto i
l:Fn13870(m,8192,9043864,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l1)+12)
k=l0+J
*_i32(a,uint32(k)+8)=4
*_i64(a,uint32(k))=0
K= *(*int32)(unsafe.Add(a,_consts[65]))
if K==0{goto c
}
L= *_i32(a,uint32(l0))
g=L
goto e
m:O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
goto n
o:ah=int64(*_u32(a,uint32(n)+16))
Q= *_i32(a,uint32(l1)+12)
o=l0+Q
*_i32(a,uint32(o)+8)=4
*_i64(a,uint32(o))=ah
Fn13803(m,d+16)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto c
j:p=int32(*_u8(a,uint32(c)+8))
if p==10{goto p
}
r=c
s=p
q:switch s&255-2{case 0:goto r
case 1:goto s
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
case 16:goto E
case 17:goto F
default:t=8793884
}
G:b=t
a: *_i32(a,uint32(d))=b
Fn13878(m,8756592,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto k
E:t=8787396
goto G
s:b=8879606
goto a
r:b=8905609
goto a
z:base.Wasm_trap_unreachable()
for{}
F:b=8524527
goto a
D:b=9023364
goto a
C:b=9017202
goto a
w:b=8423666
goto a
B:b=8952703
goto a
A:b=8952984
goto a
y:b=8987399
goto a
v:b=8850815
goto a
u:b=8524692
goto a
t:b=8482294
goto a
x:V= *_i32(a,uint32(r))
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
b=X+20
goto a
p:q= *_i32(a,uint32(c))
U=int32(*_u8(a,uint32(q)+16))
r=q+8
s=U
goto q
}
func Fn12845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,b,q,r,s,c,t,u,v,h,w,x,y,z,A,i int32
var j,k,B,e,l,C,d,D,E,F,G,H,I,J,K,f int32
var n,L,g,N,O,P,Q,R,S,o,T,U,V,W,X int32
_=Q
p=m.G0
b=p-32
m.G0=b
q= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=q+1
r= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(r)+20)
c=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,0,l2,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[65]))
if u!=0{goto g
}
i= *_i32(a,uint32(c)+8)
if i&65280==0{d=c
goto d
}
if i&255==10{goto h
}
e=c
i:l= *_i32(a,uint32(e))
C= *_i32(a,uint32(l))
*_i32(a,uint32(l))=C+1
d=e
d:D= *_i32(a,uint32(d))
E= *_i32(a,uint32(d)+4)
F= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=E
*_i32(a,uint32(b))=D
G=int32(*_u8(a,uint32(l3)+24))
if G&1==0{goto j
}
Fn13704(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k:J=int32(*_u8(a,uint32(l3)+27))
if J==0{goto e
}
K= *_i32(a,uint32(l3)+12)
f=l4+K
n= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+8)=n
L= *_i32(a,uint32(b)+4)
*_i32(a,uint32(f)+4)=L
g= *_i32(a,uint32(b))
*_i32(a,uint32(f))=g
if n&65280==0{goto e
}
N= *_i32(a,uint32(g))
*_i32(a,uint32(g))=N+1
e:O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(O)+24)
Q=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,b,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0))
o=S-1
*_i32(a,uint32(l0))=o
if o==0{goto l
}
U= *_i32(a,uint32(l0)+4)
if U&-1008!=0{goto b
}
Fn13207(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:Fn13803(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c!=b+16{goto c
}
Fn13803(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:m.G0=b+32
return
a:return
g:v= *_i32(a,uint32(l0))
h=v-1
*_i32(a,uint32(l0))=h
if h==0{goto m
}
x= *_i32(a,uint32(l0)+4)
if x&-1008!=0{goto f
}
Fn13207(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f:z=int32(*_u8(a,uint32(l3)+27))
if z==0{goto c
}
A= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l4+A)+8)=1
goto c
m:Fn13596(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto f
h:j= *_i32(a,uint32(c))
k=j+8
B=int32(*_u8(a,uint32(j)+17))
if B==0{d=k
goto d
}
e=k
goto i
j:Fn13702(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto k
l:Fn13596(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
goto b
}
func Fn12862(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,w,d,x,e,l,n,y,o,g,z,A,B int32
var C,h,D,E,c,i,F,G,f,H,I,J,j,K,L,p int32
var N,O,P,Q,q,R,S,k,T,r,U,s,V,W,X int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
w= *_i32(a,uint32(l1)+8)
d=l0+w
x= *_i32(a,uint32(l1)+4)
e=l0+x
l=int32(*_u8(a,uint32(e)+8))
if l!=8{goto g
}
o=e
h:g= *_i32(a,uint32(o))
z=int32(*_u8(a,uint32(d)+8))
if z!=6{goto i
}
A= *_i32(a,uint32(d))
c=0
i=A
j:F= *_i32(a,uint32(g)+20)
G= *_i32(a,uint32(F)+36)
f=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,i,2,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if f!=0{goto k
}
Fn12855(m,g,i,b,l1,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:if c==0{goto b
}
P=int32(*_u8(a,uint32(c)+4))
if P&64!=0{goto b
}
Q= *_i32(a,uint32(c))
q=Q-1
*_i32(a,uint32(c))=q
if q!=0{goto b
}
Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:S= *_i32(a,uint32(l1)+8)
k=l0+S
T=int32(*_u8(a,uint32(k)+9))
if T==0{goto e
}
r= *_i32(a,uint32(k))
U= *_i32(a,uint32(r))
s=U-1
*_i32(a,uint32(r))=s
if s!=0{goto e
}
V= *_i32(a,uint32(k))
Fn13802(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e:X= *_i32(a,uint32(l0))
m.G0=b+16
return X+28
f:base.Wasm_trap_unreachable()
for{}
i:h=Fn13649(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h!=0{c=h
i=h
goto j
}
E= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+E)+8)=0
goto b
d:Fn12307(m,e,d,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
l:Fn12084(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
g:switch l{case 0:goto l
default:goto d
case 10:}
n= *_i32(a,uint32(e))
y=int32(*_u8(a,uint32(n)+16))
if y!=8{goto d
}
o=n+8
goto h
a:return 0
k:I=int32(*_u8(a,uint32(f)+8))
if I==15{goto m
}
j= *_i32(a,uint32(b)+8)
if j==0{goto n
}
L= *_i32(a,uint32(j)+28)
if L&33554431!=0{goto o
}
p=0
p:Fn12421(m,f,p,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
m:J= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+J)+8)=1
goto c
n:Fn12421(m,f,0,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
o:p=j
goto p
}
func Fn13032(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,i,c,d,e,u,v,f,w,x,y,b,z int32
var A,B,g,C,j,D,k,E,F,G,H,I,J,K,L,N int32
var h,O,l,P,n,Q,R,S,T,o,U,V,W,p,X int32
_=S
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
*_i32(a,uint32(l0))=l1
t= *_i32(a,uint32(l1)+12)
i=l0+t
*_i32(a,uint32(i)+8)=1
c= *_i32(a,uint32(l1)+4)
d=int32(*_u8(a,uint32(l1)+25))
if d&6!=0{goto g
}
switch d-1{case 0:goto h
default:b=0
case 7:goto i
}
a:z= *(*int32)(unsafe.Add(a,_consts[65]))
if z!=0{goto j
}
H= *(*int32)(unsafe.Add(a,_consts[93]))
I= *_i32(a,uint32(l1)+16)
J= *_i32(a,uint32(H+I<<2))
m.T0[J].(func(*base.Module,int32,int32))(m,i,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L=int32(*_u8(a,uint32(l1)+25))
if L&6==0{goto c
}
N= *_i32(a,uint32(l1)+4)
h=l0+N
O=int32(*_u8(a,uint32(h)+9))
if O==0{goto c
}
l= *_i32(a,uint32(h))
P= *_i32(a,uint32(l))
n=P-1
*_i32(a,uint32(l))=n
if n!=0{goto c
}
Q= *_i32(a,uint32(h))
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
c:S=27830836
T= *(*int32)(unsafe.Add(a,_consts[94]))
o=T-1
*(*int32)(unsafe.Add(a,_consts[94]))=o
if o==0{goto k
}
l:U=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if U==1{goto m
}
e:W= *_i32(a,uint32(l0))
p=W+28
n:X=m.G0
m.G0=X+32
return p
f:base.Wasm_trap_unreachable()
for{}
g:if d==2{goto o
}
e=l0+c
u=int32(*_u8(a,uint32(e)+8))
if u!=10{b=e
goto a
}
v= *_i32(a,uint32(e))
b=v+8
goto a
o:b=l0+c
goto a
i:f=l0+c
w=int32(*_u8(a,uint32(f)+8))
switch w{case 0:goto p
default:b=f
goto a
case 10:goto q
}
h:b=c
goto a
q:y= *_i32(a,uint32(f))
b=y+8
goto a
p:Fn12090(m,c,l0)
a=m.M
x=m.ExcPending
if x==0{b=28089048
goto a
}
b:return 0
j:A=int32(*_u8(a,uint32(l1)+25))
if A&6==0{goto d
}
B= *_i32(a,uint32(l1)+4)
g=l0+B
C=int32(*_u8(a,uint32(g)+9))
if C==0{goto d
}
j= *_i32(a,uint32(g))
D= *_i32(a,uint32(j))
k=D-1
*_i32(a,uint32(j))=k
if k!=0{goto d
}
E= *_i32(a,uint32(g))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
d:G= *_i32(a,uint32(l0))
p=G
goto n
k: *(*int32)(unsafe.Add(a,_consts[94]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
m:Fn12099(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto e
goto e
}
func Fn13664(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var O,P,Q,c,R,S,b,T,U,d,V,W,q,r,s,o int32
var g,X,Y,Z,t,aa,ab,ac,ad,ae,u,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,v,e,h,aq,ar,w,x,y,p,i int32
var as,at,au,av,f int32
var j,z,A,B,aw,k,C,D,ax,ay,az,l,E,F,G,aA int64
var n,H,I,aB,aC int64
var J,aD,aE,K,L,aF,aG,N float64
O=m.G0
P=m.G4
if O-P<65536{goto m
}
Q=m.G0
c=Q-48
m.G0=c
R=int32(*_u8(a,uint32(l1)+8))
if R==10{goto n
}
b=l1
o:T=int32(*_u8(a,uint32(l2)+8))
if T==10{goto p
}
d=l2
q:V=int32(*_u8(a,uint32(d)+8))
W=int32(*_u8(a,uint32(b)+8))
q=V|W<<4&240
if q!=68{goto r
}
j= *_i64(a,uint32(d))
z=1
A=j+z
if uint64(A)<=uint64(z){goto s
}
aw= *_i64(a,uint32(b))
k=aw
t:C=base.I64_div_s(k,j)
if C*j==k{goto u
}
*_f64(a,uint32(l0))=base.F64_div(base.F64_convert_i64_s(k),base.F64_convert_i64_s(j))
c:s=5
v: *_i32(a,uint32(l0)+8)=s
o=0
h:g=o
f:if g==0{f=g
goto b
}
if g==1{goto i
}
X=int32(*_u8(a,uint32(b)+8))
if X!=8{goto j
}
Y= *_i32(a,uint32(b))
Z= *_i32(a,uint32(Y)+20)
t= *_i32(a,uint32(Z)+92)
if t==0{goto j
}
aa=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,4,l0,b,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
f=0
b:m.G0=c+48
return f
m:base.Wasm_trap_unreachable()
for{}
n:S= *_i32(a,uint32(l1))
b=S+8
goto o
p:U= *_i32(a,uint32(l2))
d=U+8
goto q
w:K= *_f64(a,uint32(d))
if base.F64_eq(K,float64(0))!=0{goto x
}
ax= *_i64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_div(base.F64_convert_i64_s(ax),K)
goto c
y:D= *_i64(a,uint32(d))
if D==0{goto z
}
aE= *_f64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_div(aE,base.F64_convert_i64_s(D))
goto c
A:J= *_f64(a,uint32(d))
if base.F64_eq(J,float64(0))!=0{goto B
}
aD= *_f64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_div(aD,J)
goto c
r:switch q-69{case 0:goto w
default:o=2
goto h
case 15:goto y
case 16:goto A
}
s:r=1
if base.I32_wrap_i64(A)==r{o=r
goto h
}
B= *_i64(a,uint32(b))
if B!=int64(-9223372036854775807-1){k=B
goto t
}
*_i64(a,uint32(l0))=4890909195324358656
goto c
u: *_i64(a,uint32(l0))=C
s=4
goto v
B:g=1
goto f
z:g=1
goto f
x:g=1
goto f
i:if l0!=b{goto C
}
D:au= *(*int32)(unsafe.Add(a,_consts[96]))
Fn13876(m,au,8698491,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f= -1
goto b
d:ah=int32(*_u8(a,uint32(b)+8))
if ah&254==4{goto E
}
aj=Fn13658(m,b,c+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto F
}
G:al=int32(*_u8(a,uint32(d)+8))
if al&254==4{goto H
}
an=Fn13658(m,d,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!= -1{goto k
}
F:Fn13659(m,9440401,b,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
v= -1
if l0==b{f=v
goto b
}
*_i32(a,uint32(l0)+8)=0
f=v
goto b
j:ac=int32(*_u8(a,uint32(d)+8))
if ac!=8{goto d
}
ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(ad)+20)
u= *_i32(a,uint32(ae)+92)
if u==0{goto d
}
af=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,4,l0,b,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto d
}
f=0
goto b
a:return 0
k:e=c+32
h=c+16
aq=int32(*_u8(a,uint32(c)+8))
ar=int32(*_u8(a,uint32(h)+8))
w=aq|ar<<4&240
if w!=68{goto I
}
l= *_i64(a,uint32(c))
E=1
F=l+E
if uint64(F)<=uint64(E){goto J
}
aA= *_i64(a,uint32(h))
n=aA
K:H=base.I64_div_s(n,l)
if H*l==n{goto L
}
*_f64(a,uint32(e))=base.F64_div(base.F64_convert_i64_s(n),base.F64_convert_i64_s(l))
e:y=5
M: *_i32(a,uint32(e)+8)=y
p=0
l:i=p
g:if i!=0{goto i
}
if l0==b{goto N
}
O:at= *_i32(a,uint32(c)+40)
*_i32(a,uint32(l0)+8)=at
aC= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l0))=aC
f=0
goto b
E:ay= *_i64(a,uint32(b))
ai= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=ai
*_i64(a,uint32(c)+16)=ay
goto G
H:az= *_i64(a,uint32(d))
am= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+8)=am
*_i64(a,uint32(c))=az
goto k
P:N= *_f64(a,uint32(c))
if base.F64_eq(N,float64(0))!=0{goto Q
}
aB= *_i64(a,uint32(h))
*_f64(a,uint32(e))=base.F64_div(base.F64_convert_i64_s(aB),N)
goto e
R:I= *_i64(a,uint32(c))
if I==0{goto S
}
aG= *_f64(a,uint32(h))
*_f64(a,uint32(e))=base.F64_div(aG,base.F64_convert_i64_s(I))
goto e
T:L= *_f64(a,uint32(c))
if base.F64_eq(L,float64(0))!=0{goto U
}
aF= *_f64(a,uint32(h))
*_f64(a,uint32(e))=base.F64_div(aF,L)
goto e
I:switch w-69{case 0:goto P
default:p=2
goto l
case 15:goto R
case 16:goto T
}
J:x=1
if base.I32_wrap_i64(F)==x{p=x
goto l
}
G= *_i64(a,uint32(h))
if G!=int64(-9223372036854775807-1){n=G
goto K
}
*_i64(a,uint32(e))=4890909195324358656
goto e
L: *_i64(a,uint32(e))=H
y=4
goto M
U:i=1
goto g
S:i=1
goto g
Q:i=1
goto g
N:Fn13803(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto O
C: *_i32(a,uint32(l0)+8)=0
goto D
}
func Fn13681(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,N,d,O,l,e,f,P,n,x,o,y,p,Q,z,R int32
var A,q,B,g,S,T,C,D,E,U,V,h,b,c,i,j int32
var k,W,r,F,s,G,t,X,H,Y,I,u,J,v,Z,aa int32
var K,ab,ac,ad,L,ae int32
w=0
N=int32(*_u8(a,uint32(l0)+8))
if N==6{goto g
}
g=Fn13655(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(l1)+8))
if T==6{goto h
}
C=g
D=g
i:E=Fn13655(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=C
b=D
c=E
i=E
j:if i==h{v=w
goto e
}
j= *_i32(a,uint32(h)+16)
k= *_i32(a,uint32(i)+16)
W=base.B2i32(uint32(j)<uint32(k))
if uint32(j)<uint32(k){goto k
}
r=k
l:if r==0{goto b
}
F=20
s=i+F
G=r
t=h+F
m:X=int32(*_u8(a,uint32(t)))
H=int32(*_u8(a,uint32(X)+uint32(_consts[97])))
Y=int32(*_u8(a,uint32(s)))
I=int32(*_u8(a,uint32(Y)+uint32(_consts[97])))
if H==I{goto n
}
v=H-I
e:if b==0{goto c
}
Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{goto c
}
aa= *_i32(a,uint32(b))
K=aa-1
*_i32(a,uint32(b))=K
if K!=0{goto c
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:if c==0{goto d
}
ac=int32(*_u8(a,uint32(c)+4))
if ac&64!=0{goto d
}
ad= *_i32(a,uint32(c))
L=ad-1
*_i32(a,uint32(c))=L
if L!=0{goto d
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d:return v
h:V= *_i32(a,uint32(l1))
h=g
b=g
c=w
i=V
goto j
g:d= *_i32(a,uint32(l0))
O=int32(*_u8(a,uint32(l1)+8))
if O!=6{C=d
D=0
goto i
}
l= *_i32(a,uint32(l1))
if l==d{goto o
}
e= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(l)+16)
P=base.B2i32(uint32(e)<uint32(f))
if uint32(e)<uint32(f){goto p
}
n=f
q:if n==0{goto f
}
x=20
o=l+x
y=n
p=d+x
r:Q=int32(*_u8(a,uint32(p)))
z=int32(*_u8(a,uint32(Q)+uint32(_consts[97])))
R=int32(*_u8(a,uint32(o)))
A=int32(*_u8(a,uint32(R)+uint32(_consts[97])))
if z==A{goto s
}
return z-A
o:return 0
f:return base.B2i32(uint32(f)<uint32(e))-P
p:n=e
goto q
s:q=1
B=y-q
if B!=0{o=o+q
y=B
p=p+q
goto r
}
goto f
a:return 0
b:v=base.B2i32(uint32(k)<uint32(j))-W
goto e
k:r=j
goto l
n:u=1
J=G-u
if J!=0{s=s+u
G=J
t=t+u
goto m
}
goto b
goto b
}
func Fn14255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,z,A,B,j,b,C,d,k,l,n,e,D,f,o,p int32
var E,c,q,r,s,F,g,h,t,i,G,u,v,H,w,I int32
var J,K,x,L,N,O,P,Q,R,S,T,U int32
var V int64
_,_=Q,T
y=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if y!=1{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[99]))
A= *_i32(a,uint32(l0)+40)
if A+l1<=z{goto a
}
*_i32(a,uint32(l0)+40)=0
B= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=B+1
a:j= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(l0)+8)
if b==C{goto d
}
f=b
o=j
e:p=1
*_i32(a,uint32(l0)+4)=f+p
E= *_i32(a,uint32(l0)+16)
c=o+f*20
*_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+12)=E
V= *_i64(a,uint32(l0)+36)
*_i32(a,uint32(c)+8)=l1
*_i64(a,uint32(c))=V
q= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+16)
s=l3+r+p
F= *_i32(a,uint32(l0)+20)
if uint32(F)<uint32(s){goto f
}
u=q
v=r
g:if l3!=0{goto h
}
i:H= *_i32(a,uint32(l0)+16)
w=H+l3
*_i32(a,uint32(l0)+16)=w
I= *_i32(a,uint32(l0)+12)
J=0
*_u8(a,uint32(I+w))=uint8(J)
K= *_i32(a,uint32(l0)+40)
x=K+l1
*_i32(a,uint32(l0)+40)=x
L=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if L!=1{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[99]))
if x<N{goto b
}
*_i32(a,uint32(l0)+40)=0
O= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=O+1
b:return
j:S= *(*int32)(unsafe.Add(a,_consts[100]))
T=Fn37951(m,9722571,24,1,S)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
k:P= *(*int32)(unsafe.Add(a,_consts[100]))
Q=Fn37951(m,9722571,24,1,P)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
d:if b!=0{goto l
}
d=256
m: *_i32(a,uint32(l0)+8)=d
k=1
l=d*20
if uint32(l)<=uint32(k){goto n
}
n=l
o:e=Fn38025(m,j,n)
a=m.M
if e==0{goto k
}
*_i32(a,uint32(l0))=e
D= *_i32(a,uint32(l0)+4)
f=D
o=e
goto e
l:d=b<<1
goto m
n:n=k
goto o
f:g=1
h=s<<(uint(g)%32)
*_i32(a,uint32(l0)+20)=h
if uint32(h)<=uint32(g){goto p
}
t=h
q:i=Fn38025(m,q,t)
a=m.M
if i==0{goto j
}
*_i32(a,uint32(l0)+12)=i
G= *_i32(a,uint32(l0)+16)
u=i
v=G
goto g
p:t=g
goto q
h:base.MemoryCopy(m,u+v,l2,l3)
goto i
c:return
}
func Fn14288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var j,b,E,o,p,q,i,c,F,r,k,d,s,l,f,G int32
var H,t,u,v,w,g,e,x,n,h,I,J,y,z,A,K int32
var L,B,C int32
var D int64
_,_,_=G,I,K
j=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(32)))
b=Fn38022(m,j)
a=m.M
if b==0{goto a
}
E=int32(*_u8(a,uint32(b-4)))
if E&3==0{goto a
}
if j==0{goto a
}
base.MemoryFill(m,b,int32(0),j)
a:o=2
D=base.I64_extend_i32_u(o)*base.I64_extend_i32_u(l1)
p=base.I32_wrap_i64(D)
if uint32(o|l1)<65536{i=p
goto h
}
if base.I32_wrap_i64(int64(uint64(D)>>32))!=0{goto i
}
q=p
j:i=q
h:c=Fn38022(m,i)
a=m.M
if c==0{goto b
}
F=int32(*_u8(a,uint32(c-4)))
if F&3==0{goto b
}
if i==0{goto b
}
base.MemoryFill(m,c,int32(0),i)
b:if c!=0{goto k
}
r=0
l:if r==0{goto m
}
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=l5
*_i32(a,uint32(b)+4)=l4
k=l1+c
*_i32(a,uint32(b)+24)=k
if l5!=0{g=0
goto n
}
d=0
o:if 119<uint32(d){goto c
}
s=d+c
l=120-d
f=Fn37739(m,l4,s,l,base.I64_extend_i32_u(d))
a=m.M
G=base.B2i32(f<0)
if f<0{goto p
}
if f!=0{goto q
}
if l==0{goto c
}
base.MemoryFill(m,s,int32(0),l)
c:base.MemoryCopy(m,k,c,int32(120))
g=128
n:e=g
r:if uint32(l1)<=uint32(e){goto d
}
x=e+c
n=l1-e
h=Fn37739(m,l4,x,n,l5+base.I64_extend_i32_u(e))
a=m.M
I=base.B2i32(h<0)
if h<0{goto s
}
if h!=0{goto t
}
if n==0{goto d
}
base.MemoryFill(m,x,int32(0),n)
d:A=l1-g
if A!=0{goto u
}
v:K=28158944
L= *(*int32)(unsafe.Add(a,_consts[101]))
*_i32(a,uint32(b))=L
*(*int32)(unsafe.Add(a,_consts[101]))=b
return c
i:q= -1
goto j
k:r=b
goto l
m:Fn38023(m,b)
a=m.M
Fn38023(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[22]))=48
return-1
e:Fn38023(m,b)
a=m.M
Fn38023(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[22]))=29
return-1
f:if w!=1{d=v
goto o
}
goto e
q:v=d+f
w=0
goto f
p:H= *(*int32)(unsafe.Add(a,_consts[22]))
if H==27{goto w
}
t=1
x:if f<0{goto y
}
u=1
z:v=d
w=u
goto f
w:t=2
goto x
y:u=t
goto z
g:if C!=1{e=B
goto r
}
goto e
t:B=e+h
C=0
goto g
s:J= *(*int32)(unsafe.Add(a,_consts[22]))
if J==27{goto A
}
y=1
B:if h<0{goto C
}
z=1
D:B=e
C=z
goto g
A:y=2
goto B
C:z=y
goto D
u:base.MemoryCopy(m,g+k,g+c,A)
goto v
}
func Fn14359(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,I,c,g,j,u,J,K,h,L,N,v,O,P,d,Q int32
var k,w,x,R,e,l,i,n,S,o,T,p,q,r,y,z int32
var A,s,B,t,U,C,D,E,V,F,G,W,X,H,Y,Z int32
var b int32
f=0
I=m.G0
c=I-16
m.G0=c
if l0==l1{b=f
goto a
}
g=l0
g:j= *_i32(a,uint32(g)+24)
if j&16777216!=0{goto h
}
h= *_i32(a,uint32(g)+32)
if j&131072==0{goto c
}
if h==l1{goto i
}
d= *_i32(a,uint32(h)+12)
if d==0{goto e
}
Q=int32(*_u8(a,uint32(d)))
if Q!=1{goto e
}
k= *_i32(a,uint32(d)+8)
if k!=0{goto j
}
k:D= *_i32(a,uint32(d)+12)
if D==0{goto l
}
V= *_i32(a,uint32(D)+4)
F=V+20
G=9362338
m: *_i32(a,uint32(c)+4)=G
*_i32(a,uint32(c))=F
*_i32(a,uint32(c)+8)=k+20
W=Fn13852(m,0,9552939,c)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
b=W
a:m.G0=c+16
return b
n:b=f
goto a
h:u=0
J=Fn13852(m,u,8642769,u)
a=m.M
K=m.ExcPending
if K==0{b=J
goto a
}
d:return 0
c:if h!=l1{g=h
goto g
}
goto n
i:if l1!=0{goto o
}
if j&65536!=0{b=f
goto a
}
v=9007234
p:O=Fn13852(m,0,v,0)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
b=O
goto a
o:L= *_i32(a,uint32(g)+12)
N=int32(*_u8(a,uint32(L)))
if N!=1{b=f
goto a
}
v=8721267
goto p
e:H=0
Y=Fn13852(m,H,8865500,H)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
b=Y
goto a
j:w=k+20
x= *_i32(a,uint32(d)+12)
if x!=0{goto q
}
e=0
r:l= -24
s:i= *_i32(a,uint32(l)+uint32(_consts[102]))
n=Fn38006(m,i,9362338)
a=m.M
if n==0{goto t
}
if e==0{goto b
}
o=n-i
T= *_i32(a,uint32(e)+16)
if o!=T{goto b
}
p=0
if o==p{t=p
goto f
}
q=e+20
r=i
y=o
u:z=int32(*_u8(a,uint32(q)))
A=int32(*_u8(a,uint32(r)))
if z==A{goto v
}
t=z-A
f:if t!=0{goto b
}
U=Fn37990(m,w,n+2)
a=m.M
if U==0{goto c
}
b:C=l+4
if C!=0{l=C
goto s
}
goto k
q:R= *_i32(a,uint32(x)+4)
e=R
goto r
t:if e!=0{goto b
}
S=Fn37990(m,w,i)
a=m.M
if S!=0{goto b
}
goto c
v:s=1
B=y-s
if B!=0{q=q+s
r=r+s
y=B
goto u
}
t=p
goto f
l:E=9844351
F=E
G=E
goto m
}
func Fn14647(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,d,P,q,Q,R,bX,S,T,U,bY,bZ,b0,b1,e,V int32
var r,W,b2,X,Y,b3,s,f,Z,aa,b4,b5,b6,ab,ac,ad int32
var ae,t,af,b7,u,b8,b9,ag,ah,ca,cb,ai,aj,c,g,ak int32
var al,cc,cd,ce,am,an,ao,ap,v,aq,cf,w,cg,ch,ar,as int32
var ci,cj,at,au,h,av,aw,ck,cl,cm,ax,ay,az,aA,x,aB int32
var cn,y,co,cp,aC,aD,cq,cr,aE,aF,i,aG,aH,cs,ct,cu int32
var aI,aJ,aK,aL,z,aM,cv,A,cw,cx,aN,aO,cy,cz,aP,aQ int32
var j,aR,aS,cA,cB,cC,aT,aU,aV,aW,B,aX,cD,C,cE,cF int32
var aY,aZ,cG,cH,a0,a1,k,a2,a3,cI,cJ,cK,a4,a5,a6,a7 int32
var D,a8,cL,E,cM,cN,a9,ba,cO,cP,bb,bc,l,bd,be,cQ int32
var cR,cS,bf,bg,bh,bi,F,bj,cT,G,cU,cV,bk,bl,cW,cX int32
var bm,bn,n,bo,bp,cY,cZ,c0,bq,br,bs,bt,H,bu,c1,I int32
var c2,c3,bv,bw,c4,c5,bx,by,o,bz,bA,c6,c7,c8,bB,bC int32
var bD,bE,J,bF,c9,K,da,db,bG,bH,dc,dd,bI,bJ,p,bK int32
var bL,de,df,dg,bM,bN,bO,bP,L,bQ,dh,N,di,dj,bR,bS int32
var dk,dl,bT,bU,bV,dm,bW,dn,b,do int32
O=598
if l2==0{b=O
goto a
}
d= *_i32(a,uint32(l2)+24)
if d==0{b=O
goto a
}
P=int32(*_u8(a,uint32(d)))
if P==0{f=d
goto d
}
q=d+1
Q=P
h:R=base.I32_extend8_s(Q)
if uint32(R)<=127{goto i
}
S=0
j:if S==0{goto k
}
U= *_i32(a,uint32(l0)+68)
bY= *_i32(a,uint32(U)+28)
if bY!=0{goto l
}
m:b1= *_i32(a,uint32(l0)+256)
if b1==0{goto e
}
n:e= *_i32(a,uint32(l2)+24)
V=int32(*_u8(a,uint32(e)))
if V!=0{goto o
}
p: *_i32(a,uint32(l2)+24)=e
s=e
q:if s!=0{f=s
goto d
}
b=555
a:Fn14611(m,l0,l1,l2,b)
a=m.M
do=m.ExcPending
if do!=0{goto f
}
b:return
d:Z=8689807
aa=int32(*_i8(a,uint32(f)))
b4=Fn14713(m,aa)
a=m.M
b5=int32(*(*int8)(unsafe.Add(a,_consts[103])))
b6=Fn14713(m,b5)
a=m.M
if b4==b6{goto r
}
ag=f
ah=Z
s:ca=int32(*_i8(a,uint32(ag)))
cb=int32(*_i8(a,uint32(ah)))
if cb<ca{goto t
}
ai= -1
u:aj=ai
v:if aj==0{goto b
}
c=555
g= *_i32(a,uint32(l2)+24)
if g==0{b=c
goto a
}
ak=8949370
al=int32(*_i8(a,uint32(g)))
cc=Fn14713(m,al)
a=m.M
cd=int32(*(*int8)(unsafe.Add(a,_consts[104])))
ce=Fn14713(m,cd)
a=m.M
if cc==ce{goto w
}
ar=g
as=ak
x:ci=int32(*_i8(a,uint32(ar)))
cj=int32(*_i8(a,uint32(as)))
if cj<ci{goto y
}
at= -1
z:au=at
A:if au==0{goto b
}
h= *_i32(a,uint32(l2)+24)
if h==0{b=c
goto a
}
av=8773227
aw=int32(*_i8(a,uint32(h)))
ck=Fn14713(m,aw)
a=m.M
cl=int32(*(*int8)(unsafe.Add(a,_consts[105])))
cm=Fn14713(m,cl)
a=m.M
if ck==cm{goto B
}
aC=h
aD=av
C:cq=int32(*_i8(a,uint32(aC)))
cr=int32(*_i8(a,uint32(aD)))
if cr<cq{goto D
}
aE= -1
E:aF=aE
F:if aF==0{goto b
}
i= *_i32(a,uint32(l2)+24)
if i==0{b=c
goto a
}
aG=8927910
aH=int32(*_i8(a,uint32(i)))
cs=Fn14713(m,aH)
a=m.M
ct=int32(*(*int8)(unsafe.Add(a,_consts[106])))
cu=Fn14713(m,ct)
a=m.M
if cs==cu{goto G
}
aN=i
aO=aG
H:cy=int32(*_i8(a,uint32(aN)))
cz=int32(*_i8(a,uint32(aO)))
if cz<cy{goto I
}
aP= -1
J:aQ=aP
K:if aQ==0{goto b
}
j= *_i32(a,uint32(l2)+24)
if j==0{b=c
goto a
}
aR=8505263
aS=int32(*_i8(a,uint32(j)))
cA=Fn14713(m,aS)
a=m.M
cB=int32(*(*int8)(unsafe.Add(a,_consts[107])))
cC=Fn14713(m,cB)
a=m.M
if cA==cC{goto L
}
aY=j
aZ=aR
M:cG=int32(*_i8(a,uint32(aY)))
cH=int32(*_i8(a,uint32(aZ)))
if cH<cG{goto N
}
a0= -1
O:a1=a0
P:if a1==0{goto g
}
k= *_i32(a,uint32(l2)+24)
if k==0{b=c
goto a
}
a2=8504015
a3=int32(*_i8(a,uint32(k)))
cI=Fn14713(m,a3)
a=m.M
cJ=int32(*(*int8)(unsafe.Add(a,_consts[108])))
cK=Fn14713(m,cJ)
a=m.M
if cI==cK{goto Q
}
a9=k
ba=a2
R:cO=int32(*_i8(a,uint32(a9)))
cP=int32(*_i8(a,uint32(ba)))
if cP<cO{goto S
}
bb= -1
T:bc=bb
U:if bc==0{goto g
}
l= *_i32(a,uint32(l2)+24)
if l==0{b=c
goto a
}
bd=8689614
be=int32(*_i8(a,uint32(l)))
cQ=Fn14713(m,be)
a=m.M
cR=int32(*(*int8)(unsafe.Add(a,_consts[109])))
cS=Fn14713(m,cR)
a=m.M
if cQ==cS{goto V
}
bk=l
bl=bd
W:cW=int32(*_i8(a,uint32(bk)))
cX=int32(*_i8(a,uint32(bl)))
if cX<cW{goto X
}
bm= -1
Y:bn=bm
Z:if bn==0{goto c
}
n= *_i32(a,uint32(l2)+24)
if n==0{b=c
goto a
}
bo=8949352
bp=int32(*_i8(a,uint32(n)))
cY=Fn14713(m,bp)
a=m.M
cZ=int32(*(*int8)(unsafe.Add(a,_consts[110])))
c0=Fn14713(m,cZ)
a=m.M
if cY==c0{goto aa
}
bv=n
bw=bo
ab:c4=int32(*_i8(a,uint32(bv)))
c5=int32(*_i8(a,uint32(bw)))
if c5<c4{goto ac
}
bx= -1
ad:by=bx
ae:if by==0{goto c
}
o= *_i32(a,uint32(l2)+24)
if o==0{b=c
goto a
}
bz=8773224
bA=int32(*_i8(a,uint32(o)))
c6=Fn14713(m,bA)
a=m.M
c7=int32(*(*int8)(unsafe.Add(a,_consts[111])))
c8=Fn14713(m,c7)
a=m.M
if c6==c8{goto af
}
bG=o
bH=bz
ag:dc=int32(*_i8(a,uint32(bG)))
dd=int32(*_i8(a,uint32(bH)))
if dd<dc{goto ah
}
bI= -1
ai:bJ=bI
aj:if bJ==0{goto c
}
p= *_i32(a,uint32(l2)+24)
if p==0{b=c
goto a
}
bK=8773213
bL=int32(*_i8(a,uint32(p)))
de=Fn14713(m,bL)
a=m.M
df=int32(*(*int8)(unsafe.Add(a,_consts[112])))
dg=Fn14713(m,df)
a=m.M
if de==dg{goto ak
}
bR=p
bS=bK
al:dk=int32(*_i8(a,uint32(bR)))
dl=int32(*_i8(a,uint32(bS)))
if dl<dk{goto am
}
bT= -1
an:bU=bT
ao:if bU!=0{b=c
goto a
}
c:bV= *_i32(a,uint32(l0)+68)
dm= *_i32(a,uint32(bV)+32)
*_i32(a,uint32(bV)+32)=dm&57344
b=622
goto a
e:b3= *_i32(a,uint32(l2)+24)
s=b3
goto q
i:bX= *_i32(a,uint32(R<<2)+uint32(_consts[113]))
S=int32(uint32(bX)>>6)&1
goto j
k:T=int32(*_u8(a,uint32(q)))
if T!=0{q=q+1
Q=T
goto h
}
goto e
l:Fn14611(m,l0,l1,l2,550)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto f
}
b0= *_i32(a,uint32(U)+28)
if b0!=0{goto n
}
goto m
f:return
o:r=e
W=V
ap:b2=Fn14713(m,base.I32_extend8_s(W))
a=m.M
*_u8(a,uint32(r))=uint8(b2)
X=r+1
Y=int32(*_u8(a,uint32(X)))
if Y!=0{r=X
W=Y
goto ap
}
goto p
r:ab=f
ac=Z
ad=aa
aq:if ad&255==0{goto ar
}
ae=1
t=ab+ae
af=int32(*_i8(a,uint32(t)))
b7=Fn14713(m,af)
a=m.M
u=ac+ae
b8=int32(*_i8(a,uint32(u)))
b9=Fn14713(m,b8)
a=m.M
if b7==b9{ab=t
ac=u
ad=af
goto aq
}
ag=t
ah=u
goto s
ar:aj=0
goto v
t:ai=1
goto u
w:am=g
an=ak
ao=al
as:if ao&255==0{goto at
}
ap=1
v=am+ap
aq=int32(*_i8(a,uint32(v)))
cf=Fn14713(m,aq)
a=m.M
w=an+ap
cg=int32(*_i8(a,uint32(w)))
ch=Fn14713(m,cg)
a=m.M
if cf==ch{am=v
an=w
ao=aq
goto as
}
ar=v
as=w
goto x
at:au=0
goto A
y:at=1
goto z
B:ax=h
ay=av
az=aw
au:if az&255==0{goto av
}
aA=1
x=ax+aA
aB=int32(*_i8(a,uint32(x)))
cn=Fn14713(m,aB)
a=m.M
y=ay+aA
co=int32(*_i8(a,uint32(y)))
cp=Fn14713(m,co)
a=m.M
if cn==cp{ax=x
ay=y
az=aB
goto au
}
aC=x
aD=y
goto C
av:aF=0
goto F
D:aE=1
goto E
G:aI=i
aJ=aG
aK=aH
aw:if aK&255==0{goto ax
}
aL=1
z=aI+aL
aM=int32(*_i8(a,uint32(z)))
cv=Fn14713(m,aM)
a=m.M
A=aJ+aL
cw=int32(*_i8(a,uint32(A)))
cx=Fn14713(m,cw)
a=m.M
if cv==cx{aI=z
aJ=A
aK=aM
goto aw
}
aN=z
aO=A
goto H
ax:aQ=0
goto K
I:aP=1
goto J
g:bW= *_i32(a,uint32(l1)+28)
if bW==0{b=c
goto a
}
dn=int32(*_u8(a,uint32(bW)+18))
if dn&1!=0{goto b
}
b=c
goto a
L:aT=j
aU=aR
aV=aS
ay:if aV&255==0{goto az
}
aW=1
B=aT+aW
aX=int32(*_i8(a,uint32(B)))
cD=Fn14713(m,aX)
a=m.M
C=aU+aW
cE=int32(*_i8(a,uint32(C)))
cF=Fn14713(m,cE)
a=m.M
if cD==cF{aT=B
aU=C
aV=aX
goto ay
}
aY=B
aZ=C
goto M
az:a1=0
goto P
N:a0=1
goto O
Q:a4=k
a5=a2
a6=a3
aA:if a6&255==0{goto aB
}
a7=1
D=a4+a7
a8=int32(*_i8(a,uint32(D)))
cL=Fn14713(m,a8)
a=m.M
E=a5+a7
cM=int32(*_i8(a,uint32(E)))
cN=Fn14713(m,cM)
a=m.M
if cL==cN{a4=D
a5=E
a6=a8
goto aA
}
a9=D
ba=E
goto R
aB:bc=0
goto U
S:bb=1
goto T
V:bf=l
bg=bd
bh=be
aC:if bh&255==0{goto aD
}
bi=1
F=bf+bi
bj=int32(*_i8(a,uint32(F)))
cT=Fn14713(m,bj)
a=m.M
G=bg+bi
cU=int32(*_i8(a,uint32(G)))
cV=Fn14713(m,cU)
a=m.M
if cT==cV{bf=F
bg=G
bh=bj
goto aC
}
bk=F
bl=G
goto W
aD:bn=0
goto Z
X:bm=1
goto Y
aa:bq=n
br=bo
bs=bp
aE:if bs&255==0{goto aF
}
bt=1
H=bq+bt
bu=int32(*_i8(a,uint32(H)))
c1=Fn14713(m,bu)
a=m.M
I=br+bt
c2=int32(*_i8(a,uint32(I)))
c3=Fn14713(m,c2)
a=m.M
if c1==c3{bq=H
br=I
bs=bu
goto aE
}
bv=H
bw=I
goto ab
aF:by=0
goto ae
ac:bx=1
goto ad
af:bB=o
bC=bz
bD=bA
aG:if bD&255==0{goto aH
}
bE=1
J=bB+bE
bF=int32(*_i8(a,uint32(J)))
c9=Fn14713(m,bF)
a=m.M
K=bC+bE
da=int32(*_i8(a,uint32(K)))
db=Fn14713(m,da)
a=m.M
if c9==db{bB=J
bC=K
bD=bF
goto aG
}
bG=J
bH=K
goto ag
aH:bJ=0
goto aj
ah:bI=1
goto ai
ak:bM=p
bN=bK
bO=bL
aI:if bO&255==0{goto aJ
}
bP=1
L=bM+bP
bQ=int32(*_i8(a,uint32(L)))
dh=Fn14713(m,bQ)
a=m.M
N=bN+bP
di=int32(*_i8(a,uint32(N)))
dj=Fn14713(m,di)
a=m.M
if dh==dj{bM=L
bN=N
bO=bQ
goto aI
}
bR=L
bS=N
goto al
aJ:bU=0
goto ao
am:bT=1
goto an
}
func Fn15005(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,d,v,j,e,w,x,k,h,f,l,n,o,y int32
var z,A,p,B,C,b,D,E,g,q,i,c,F int32
var r int64
s=m.G0
t=m.G4
if s-t<65536{goto b
}
u=m.G0
m.G0=u-32
d= -2
if l0==0{c=d
goto a
}
v= *_i32(a,uint32(l0)+32)
if v==0{c=d
goto a
}
j= *_i32(a,uint32(l0)+36)
if j==0{c=d
goto a
}
e= *_i32(a,uint32(l0)+28)
if e==0{c=d
goto a
}
w= *_i32(a,uint32(e))
if w!=l0{c=d
goto a
}
x= *_i32(a,uint32(e)+4)
if 31<uint32(x-16180){c=d
goto a
}
if l1<0{goto c
}
if uint32(l1)<48{goto d
}
k=l1
e:h=int32(uint32(l1)>>4)+5
f=k
f:l=8
if f!=0{goto g
}
n=0
h:if n!=0{c=d
goto a
}
o= *_i32(a,uint32(e)+56)
if o!=0{goto i
}
j: *_i32(a,uint32(e)+40)=f
*_i32(a,uint32(e)+12)=h
k:C= *_i32(a,uint32(l0)+36)
if C==0{c=d
goto a
}
b= *_i32(a,uint32(l0)+28)
if b==0{c=d
goto a
}
D= *_i32(a,uint32(b))
if D!=l0{c=d
goto a
}
E= *_i32(a,uint32(b)+4)
if 31<uint32(E-16180){c=d
goto a
}
g=0
*_i32(a,uint32(b)+52)=g
r=0
*_i64(a,uint32(b)+44)=r
*_i32(a,uint32(b)+32)=g
*_i32(a,uint32(l0)+44)=g
*_i64(a,uint32(l0)+20)=r
*_i32(a,uint32(l0)+8)=g
q= *_i32(a,uint32(b)+12)
if q!=0{goto l
}
m: *_i64(a,uint32(b)+60)=0
*_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+24)=32768
*_i64(a,uint32(b)+16)= -4294967296
*_i64(a,uint32(b)+4)=16180
*_i64(a,uint32(b)+uint32(_consts[114]))= -4294967295
i=b+1332
*_i32(a,uint32(b)+112)=i
*_i32(a,uint32(b)+84)=i
*_i32(a,uint32(b)+80)=i
c=g
a:F=m.G0
m.G0=F+32
return c
b:base.Wasm_trap_unreachable()
for{}
c:if uint32(l1)<4294967281{c=d
goto a
}
h=0
f=0-l1
goto f
d:k=l1&15
goto e
g:n=base.B2i32(uint32(l)<=uint32(f-l))
goto h
n:z= *_i32(a,uint32(l0)+40)
m.T0[j].(func(*base.Module,int32,int32))(m,z,o)
a=m.M
A=m.ExcPending
if A!=0{goto o
}
p=0
*_i32(a,uint32(e)+56)=p
*_i32(a,uint32(e)+40)=f
*_i32(a,uint32(e)+12)=h
B= *_i32(a,uint32(l0)+32)
if B==p{c=d
goto a
}
goto k
i:y= *_i32(a,uint32(e)+40)
if y!=f{goto n
}
goto j
o:return 0
l: *_i32(a,uint32(l0)+48)=q&1
goto m
}
func Fn15242(m*base.Module,l0 int32){a:=m.M
var s,e,f,C,D,t,E,F,G,H,b,I,J,K,g,u int32
var v,w,L,x,N,O,k,l,P,n,h,y,i,o,d,Q int32
var p,q,z,A,r,R,B,S,c,j,T,U,V,W int32
_,_=G,Q
s= *_i32(a,uint32(l0)+188)
if s<=0{goto f
}
b= *_i32(a,uint32(l0)+52)
I= *_i32(a,uint32(l0)+324)
if I!=0{goto g
}
Fn15238(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
d:if b==0{goto a
}
O= *_i32(a,uint32(l0)+68)
if O==0{goto a
}
k=0
if l0==k{c=k
goto b
}
if b==0{c=k
goto b
}
l= *_i32(a,uint32(l0)+76)
if l!=0{goto h
}
r=0
i:if uint32(r)<uint32(l){goto j
}
e:c=0
b:if c==0{goto a
}
j= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(j)+28)
*_i32(a,uint32(c)+16)=T
U= *_i32(a,uint32(j)+36)
V= *_i32(a,uint32(j)+16)
W= *_i32(a,uint32(j)+12)
*_i32(a,uint32(c)+12)=U+V-W
a:return
f:e= *_i32(a,uint32(l0)+36)
f= *_i32(a,uint32(e)+16)
C=int32(*_u8(a,uint32(f)))
if C!=60{goto a
}
D=int32(*_u8(a,uint32(f)+1))
if D!=47{goto a
}
t=2
*_i32(a,uint32(e)+16)=f+t
E= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=E+t
F=int32(*_u8(a,uint32(f)+2))
if F!=0{goto a
}
G=Fn15280(m,l0)
a=m.M
H=m.ExcPending
if H==0{return
}
c:return
g:J= *_i32(a,uint32(l0)+344)
Fn15246(m,l0,J+s<<4-16)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
g= *_i32(a,uint32(l0)+188)
if g<=0{goto d
}
u=1
v=g-u
*_i32(a,uint32(l0)+188)=v
w= *_i32(a,uint32(l0)+196)
if g!=u{goto k
}
x=0
l: *_i32(a,uint32(l0)+184)=x
*_i32(a,uint32(w+v<<2))=0
goto d
k:L= *_i32(a,uint32(w+g<<2-8))
x=L
goto l
h:P= *_i32(a,uint32(l0)+80)
n=l
h=1
m:y=1
i=int32(uint32(n-h)>>(uint(y)%32))+h
o=i-y
d= *_i32(a,uint32(P+o*20))
Q=base.B2i32(uint32(d)<uint32(b))
if b==d{goto n
}
if uint32(d)<uint32(b){goto o
}
p=h
p:if uint32(b)<uint32(d){goto q
}
q=n
r:if uint32(p)<=uint32(q){n=q
h=p
goto m
}
n:if uint32(d)<uint32(b){goto s
}
z=o
t:if i!=0{goto u
}
A=0
v:r=A
goto i
o:p=i+1
goto p
q:q=o
goto r
s:z=i
goto t
u:A=z
goto v
j:R= *_i32(a,uint32(l0)+80)
B=R+r*20
S= *_i32(a,uint32(B))
if S==b{c=B
goto b
}
goto e
goto e
}
func Fn15264(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var l,d,n,o,p,D,q,r,E,F,s,G,H,I,J,K int32
var c,L,N,O,P,g,h,e,Q,R,t,a,S,u,i,T int32
var U,V,v,j,w,f,x,y,z,W,A,B,X,Y,C,Z int32
var aa,k int32
_=I
if l0==0{goto d
}
if l1==0{goto d
}
l= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if 0<l{goto i
}
j:G=Fn15192(m,l0,l1)
b=m.M
H=m.ExcPending
if H!=0{goto b
}
if G<0{goto e
}
I=Fn15249(m,l0)
b=m.M
J=m.ExcPending
if J!=0{goto b
}
K=m.G0
c=K-16
m.G0=c
if l0!=0{goto k
}
j=0
l:m.G0=c+16
w= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if w<=0{k=j
goto f
}
f=w
m:x=1
y=f-x
*(*int32)(unsafe.Add(b,uint32(l0)+40))=y
z= *(*int32)(unsafe.Add(b,uint32(l0)+48))
if f!=x{goto n
}
A=0
o: *(*int32)(unsafe.Add(b,uint32(l0)+36))=A
B=z+y<<2
X= *(*int32)(unsafe.Add(b,uint32(B)))
*(*int32)(unsafe.Add(b,uint32(B)))=0
Fn15292(m,X)
b=m.M
Y=m.ExcPending
if Y!=0{goto b
}
C= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if 0<C{f=C
goto m
}
k=j
f:return k
e:Fn15292(m,l1)
b=m.M
aa=m.ExcPending
if aa!=0{goto b
}
k=0
goto f
d:Fn15278(m,l0,115,0)
b=m.M
Z=m.ExcPending
if Z!=0{goto b
}
goto e
i:d=l
p:n=1
o=d-n
*(*int32)(unsafe.Add(b,uint32(l0)+40))=o
p= *(*int32)(unsafe.Add(b,uint32(l0)+48))
if d!=n{goto q
}
q=0
r: *(*int32)(unsafe.Add(b,uint32(l0)+36))=q
r=p+o<<2
E= *(*int32)(unsafe.Add(b,uint32(r)))
*(*int32)(unsafe.Add(b,uint32(r)))=0
Fn15292(m,E)
b=m.M
F=m.ExcPending
if F!=0{goto b
}
s= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if 0<s{d=s
goto p
}
goto j
q:D= *(*int32)(unsafe.Add(b,uint32(p+d<<2-8)))
q=D
goto r
b:return 0
k:L= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if L==0{goto s
}
t:Q= *(*int32)(unsafe.Add(b,uint32(l0)+8))
v=Q
u: *(*int32)(unsafe.Add(b,uint32(l0)+8))=0
j=v
goto l
g:R= *(*int32)(unsafe.Add(b,uint32(l0)+84))
if R==0{goto v
}
w:U= *(*int32)(unsafe.Add(b,uint32(l0)+8))
Fn15366(m,U)
b=m.M
V=m.ExcPending
if V!=0{goto b
}
v=0
goto u
s:N= *(*int32)(unsafe.Add(b,uint32(l0)+288))
if N==0{goto x
}
y:P= *(*int32)(unsafe.Add(b,uint32(l0)+396))
g= *(*int32)(unsafe.Add(b,uint32(l0)+388))
if P!=3{e=0
goto c
}
h=1
if uint32(g-h)<2{e=h
goto c
}
if uint32(g-115)<2{e=h
goto c
}
e=base.B2i32(uint32(g-1500)<100)
c:if e!=0{goto g
}
goto t
x:O= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if O==0{goto g
}
goto y
v:switch int32(0){case 0:goto z
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto A
case 3:goto B
case 4:goto C
case 5:t=8883099
goto D
case 6:goto E
case 7:goto F
case 8:goto G
case 17:goto H
case 18:goto I
case 19:goto J
case 20:goto K
case 22:goto L
case 23:goto M
case 24:goto N
case 31:goto O
case 32:goto P
case 33:goto Q
case 35,36:goto R
case 37:goto S
case 38:goto T
case 42:goto U
case 43:goto V
case 45:goto W
case 47:goto X
case 48:goto Y
case 49:goto Z
case 50:goto aa
case 51:goto ab
case 53:goto ac
case 54:goto ad
case 55:goto ae
case 56:goto af
case 58:goto ag
case 59:goto ah
case 60:goto ai
case 61:goto aj
case 63:goto ak
case 66:goto al
case 68:goto am
case 69:goto an
case 70:goto ao
case 72:goto ap
case 73:goto aq
case 74:goto ar
case 77:goto as
case 78:goto at
case 79:goto au
case 80:goto av
case 81:goto aw
case 82:goto ax
case 83:goto ay
case 84:goto az
case 85:goto aA
case 87:goto aB
case 88:goto aC
case 91:goto aD
case 94:goto aE
case 95:goto aF
case 109:goto aG
case 113:goto aH
case 114:goto h
case 115:goto aI
case 116:goto aJ
case 117:goto aK
default:}
switch int32(-1499){case 0:goto aL
case 1:goto aM
case 2:goto aN
case 3:goto aO
case 4:goto aP
case 5:goto aQ
case 6:goto aR
case 7:goto aS
case 8:goto aT
case 9:goto aU
case 10:goto aV
case 11:goto aW
case 12:goto aX
case 13:goto aY
case 14:goto aZ
case 15:goto h
case 16:goto a0
case 17:goto a1
case 18:goto a2
case 19:goto a3
case 20:goto a4
case 21:goto a5
case 22:goto a6
case 23:goto a7
case 24:goto a8
case 25:goto a9
case 26:goto ba
case 27:goto bb
case 28:goto bc
case 29:goto bd
case 30:goto be
case 31:goto bf
case 32:goto bg
case 33:goto bh
case 34:goto bi
case 35:goto bj
case 36:goto bk
case 37:goto bl
case 38:goto bm
case 39:goto bn
case 40:goto bo
case 41:goto bp
case 42:goto bq
case 43:goto br
case 44:goto bs
case 45:goto bt
case 46:goto bu
case 47:goto bv
case 48:goto bw
case 49:goto bx
case 50:goto by
case 51:goto bz
case 52:goto bA
case 53:goto bB
case 54:goto bC
case 55:goto bD
case 56:goto bE
case 57:goto bF
default:}
A:t=8965022
D:a=t
a:S= *(*int32)(unsafe.Add(b,uint32(l0)+32))
*(*int32)(unsafe.Add(b,uint32(c)+4))=8646069
*(*int32)(unsafe.Add(b,uint32(c)))=a
if S!=0{goto bG
}
u=1
bH:i=0
Fn15275(m,l0,u,1,3,8646069,i,i,i,9740193,c)
b=m.M
T=m.ExcPending
if T!=0{goto b
}
goto w
bF:a=8787806
goto a
bE:a=8409473
goto a
bD:a=8901728
goto a
bC:a=8901802
goto a
bB:a=8806164
goto a
bA:a=9045684
goto a
bz:a=9039155
goto a
by:a=8512433
goto a
bx:a=8647886
goto a
bw:a=8794115
goto a
bv:a=8452425
goto a
bu:a=8647964
goto a
bt:a=8647644
goto a
bs:a=8645848
goto a
br:a=8396465
goto a
bq:a=8807967
goto a
bp:a=8453898
goto a
bo:a=8546509
goto a
bn:a=8808976
goto a
bm:a=8778283
goto a
bl:a=8959337
goto a
bk:a=8925436
goto a
bj:a=9027454
goto a
bi:a=8545182
goto a
bh:a=8730351
goto a
bg:a=9032687
goto a
bf:a=8394202
goto a
be:a=8400999
goto a
bd:a=9035292
goto a
bc:a=8992767
goto a
bb:a=8994910
goto a
ba:a=8954023
goto a
a9:a=8645244
goto a
a8:a=8400506
goto a
a7:a=8992791
goto a
a6:a=8778210
goto a
a5:a=8842196
goto a
a4:a=8825046
goto a
a3:a=8572677
goto a
a2:a=8592207
goto a
a1:a=8401125
goto a
a0:a=8644837
goto a
aZ:a=8796114
goto a
aY:a=8544986
goto a
aX:a=8959873
goto a
aW:a=8545393
goto a
aV:a=8533453
goto a
aU:a=8646801
goto a
aT:a=9074315
goto a
aS:a=8586881
goto a
aR:a=9065352
goto a
aQ:a=8398486
goto a
aP:a=8965354
goto a
aO:a=8638062
goto a
aN:a=8953029
goto a
aM:a=9067831
goto a
aL:a=8649245
goto a
G:a=8661031
goto a
O:a=8857146
goto a
aJ:a=8396496
goto a
aI:a=8597662
goto a
h:a=8487519
goto a
aH:a=9074777
goto a
av:a=8856671
goto a
aG:a=8842295
goto a
aF:a=8741849
goto a
aA:a=8807405
goto a
az:a=9076110
goto a
C:a=8488001
goto a
B:a=8394469
goto a
as:a=9572346
goto a
at:a=8938641
goto a
P:a=9599145
goto a
Q:a=9581444
goto a
ar:a=9576886
goto a
aq:a=9002826
goto a
ai:a=9039574
goto a
L:a=9577189
goto a
aw:a=8926623
goto a
af:a=9038780
goto a
ae:a=9051539
goto a
ag:a=9048598
goto a
aE:a=9038396
goto a
ah:a=8507841
goto a
aK:a=8507981
goto a
ax:a=9038705
goto a
ap:a=9576873
goto a
K:a=8507920
goto a
ad:a=9038859
goto a
ac:a=9038897
goto a
am:a=9038742
goto a
ab:a=9038819
goto a
aa:a=8730860
goto a
al:a=8730820
goto a
Z:a=8730778
goto a
aD:a=9023870
goto a
ay:a=9051353
goto a
Y:a=8731552
goto a
X:a=8913724
goto a
ak:a=8939402
goto a
W:a=8937370
goto a
au:a=9525911
goto a
ao:a=8845089
goto a
an:a=8845402
goto a
aj:a=8482982
goto a
V:a=9038962
goto a
U:a=9038932
goto a
S:a=8580054
goto a
T:a=9039038
goto a
aB:a=8507878
goto a
R:a=9039009
goto a
aC:a=8690002
goto a
N:a=9577214
goto a
M:a=8938179
goto a
J:a=8836639
goto a
I:a=8836601
goto a
H:a=8487946
goto a
z:a=8647430
goto a
F:a=8884539
goto a
E:a=8883134
goto a
bG:u=5
goto bH
n:W= *(*int32)(unsafe.Add(b,uint32(z+f<<2-8)))
A=W
goto o
}
func Fn15266(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,w,j,x,y,k,c,l,z,n,o,A,B,C,d int32
var D,E,F,G,p,H,q,r,e,I,s,J,f,g,h,K int32
var L,t,u,N,O,i,P,Q,R,S int32
b=Fn15305(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto g
}
w= *_i32(a,uint32(b)+32)
if w!=0{goto h
}
c=1
*_i32(a,uint32(b)+288)=l1&c
l=int32(uint32(l1)>>(uint(c)%32))
*_i32(a,uint32(b)+16)=l&c
*_i32(a,uint32(b)+268)=int32(uint32(l1)>>7)&c
*_i32(a,uint32(b)+104)=int32(uint32(l1)>>4)&c
z= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+360)=z&8087648|l1&133921791
n=8
*_i32(a,uint32(b)+276)=l&6|int32(uint32(l1)>>24)&n
o=l1^ -1
*_i32(a,uint32(b)+364)=int32(uint32(o)>>12)&c
*_i32(a,uint32(b)+208)=int32(uint32(o)>>(uint(n)%32))&c
i:if l0==0{goto b
}
A=int32(*_u8(a,uint32(l0)))
if A!=45{goto b
}
B=int32(*_u8(a,uint32(l0)+1))
if B!=0{goto b
}
if b!=0{goto j
}
t=0
k:u=t
l:i=u
m:if i==0{goto n
}
Q=Fn15264(m,b,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn15304(m,b)
a=m.M
S=m.ExcPending
if S==0{return Q
}
a:return 0
g:return 0
h:if b==0{goto o
}
*_i32(a,uint32(b)+288)=1
j=l1&256
*_i32(a,uint32(b)+208)=base.B2i32(int32(uint32(j)>>8)==0)
x= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+360)=x&6889572|l1&74000869
if j!=0{goto p
}
q:if l1&524288==0{goto c
}
k= *_i32(a,uint32(b)+296)
if k==0{goto c
}
Fn15099(m,k,0)
a=m.M
c: *_i32(a,uint32(b)+364)=0
o:goto i
p:y= *_i32(a,uint32(b))
*_i32(a,uint32(y)+72)=10349
goto q
b:N=Fn15293(m,b,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=N
goto m
j:C= *_i32(a,uint32(b)+360)
d=Fn15547(m,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==0{goto d
}
E=Fn15542(m,d,0,int32(uint32(C)>>21)&8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto r
}
p=Fn15296(m,d,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p!=0{goto s
}
d: *_i32(a,uint32(b)+172)= -1
q=2
*_i32(a,uint32(b)+84)=q
*_i32(a,uint32(b)+212)=q
*_i32(a,uint32(b)+12)=0
r= *_i32(a,uint32(b)+496)
if r!=0{goto t
}
e= *_i32(a,uint32(b))
I= *_i32(a,uint32(e)+108)
if I!= -554844497{goto e
}
s= *_i32(a,uint32(e)+124)
if s==0{goto e
}
f=0
g=s
h=4
f:K= *_i32(a,uint32(h+b))
Fn15147(m,g,f,K,1,b+384)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
u=0
goto l
s:t=p
goto k
r:Fn15548(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
t:f=0
g=r
h=500
goto f
e:J= *_i32(a,uint32(e)+88)
f=J
g=0
h=4
goto f
n:Fn15304(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
}
func Fn15498(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,i,D,b,E,j,e,g,k,l,F,d,G,n int32
var H,I,J,f,o,K,L,N,O,P,h,p,q,r,Q,s int32
var t,R,u,v,S,w,x,T,y,U,z,V int32
var c,W int64
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
i=0
D= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[D].(func(*base.Module,int32)int32)(m,64)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b!=0{goto f
}
y=i
g:z=y
h:V=m.G0
m.G0=V+32
return z
e:base.Wasm_trap_unreachable()
for{}
b:Fn15496(m,b)
a=m.M
U=m.ExcPending
if U==0{z=0
goto h
}
a:return 0
f:c=0
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=16
W= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=W
j= *_i32(a,uint32(l0)+52)
if j!=0{goto i
}
j:q= *_i32(a,uint32(l0)+60)
if q!=0{goto k
}
l:s= *_i32(a,uint32(l0)+8)
if s!=0{goto m
}
n:u= *_i32(a,uint32(l0)+56)
if u!=0{goto o
}
p:w= *_i32(a,uint32(l0)+48)
if w!=0{goto q
}
c:y=b
goto g
i:e=i
g=j
k=0
r:l= *_i32(a,uint32(g)+4)
F= *(*int32)(unsafe.Add(a,_consts[115]))
d=m.T0[F].(func(*base.Module,int32)int32)(m,8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if d!=0{goto s
}
t:if e!=0{goto u
}
v: *_i32(a,uint32(b)+52)=0
goto b
w: *_i32(a,uint32(b)+52)=h
goto j
d:if e!=0{goto x
}
h=d
y:p= *_i32(a,uint32(g))
if p!=0{e=h
g=p
k=d
goto r
}
goto w
s: *_i64(a,uint32(d))=0
if l==0{goto d
}
n=Fn15578(m,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d)+4)=n
if n!=0{goto d
}
I= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[I].(func(*base.Module,int32))(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto t
u:f=e
z:o= *_i32(a,uint32(f))
K= *_i32(a,uint32(f)+4)
L= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[L].(func(*base.Module,int32))(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[O].(func(*base.Module,int32))(m,f)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if o!=0{f=o
goto z
}
goto v
x: *_i32(a,uint32(k))=d
h=e
goto y
k:r=Fn15578(m,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+60)=r
if r==0{goto b
}
goto l
m:t=Fn15578(m,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+8)=t
if t==0{goto b
}
goto n
o:v=Fn15578(m,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+56)=v
if v==0{goto b
}
goto p
q:x=Fn15578(m,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+48)=x
if x==0{goto b
}
goto c
goto c
}
func Fn15718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,J,b,u,K,L,f,N,v,O,h,P,i,w,o,p int32
var x,Q,y,j,z,A,k,R,S,T,U,V,W,X,B,q int32
var r,C,Y,D,l,E,Z,e,n,s,t,F,aa,G,g,ab int32
var ac,ad,ae,af,ag,ah,ai,H,aj,ak,al,am,an,I,ao,ap int32
var aq,d int32
c=0
J=m.G0
b=J-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=c
if l0==c{d=c
goto b
}
if l1==0{d=c
goto b
}
u= *_i32(a,uint32(l0)+64)
if u==0{d=c
goto b
}
K= *_i32(a,uint32(l0)+68)
if K!=0{d=c
goto b
}
L= *_i32(a,uint32(u)+4)
if L!=1{d=c
goto b
}
f=Fn15349(m,l1,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==0{goto j
}
i= *_i32(a,uint32(b)+12)
if i==0{goto k
}
B=8565601
if i==B{goto l
}
if i==0{goto m
}
q=i
r=B
n:C=int32(*_u8(a,uint32(q)))
Y=int32(*_u8(a,uint32(r)))
if C!=Y{goto o
}
D=1
if C!=0{q=q+D
r=r+D
goto n
}
l=1
e:E= *_i32(a,uint32(l0)+64)
if l!=0{goto p
}
af= *_i32(a,uint32(b)+12)
ag=Fn15405(m,E,af,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{goto q
}
h:H= *_i32(a,uint32(b)+8)
if H==0{goto c
}
aj= *_i32(a,uint32(l0)+64)
ak= *_i32(a,uint32(H)+8)
al=Fn15422(m,aj,f,ak,b+4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=al{goto c
}
Fn15697(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:I= *_i32(a,uint32(b)+12)
if I==0{goto f
}
ao= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[ao].(func(*base.Module,int32))(m,I)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f:aq= *_i32(a,uint32(b)+4)
d=aq
b:m.G0=b+16
return d
a:return 0
j:v= *_i32(a,uint32(l0)+20)
if v!=0{goto r
}
h=0
Fn15147(m,h,h,h,1,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
d=c
goto b
r:Fn15273(m,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto s
k:w=8565601
if l1==w{goto t
}
if l1==0{goto u
}
o=l1
p=w
v:x=int32(*_u8(a,uint32(o)))
Q=int32(*_u8(a,uint32(p)))
if x!=Q{goto w
}
y=1
if x!=0{o=o+y
p=p+y
goto v
}
j=1
g:z= *_i32(a,uint32(l0)+64)
if j!=0{goto x
}
V=Fn15422(m,z,l1,0,b+4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 0<=V{goto f
}
Fn15697(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto f
t:j=1
goto g
u:j=0
goto g
w:j=0
goto g
x:A=z+48
y:k= *_i32(a,uint32(A))
if k==0{d=c
goto b
}
R= *_i32(a,uint32(k)+12)
if R!=0{A=k
goto y
}
S= *_i32(a,uint32(k)+8)
T=Fn15717(m,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=T
goto b
l:l=1
goto e
m:l=0
goto e
o:l=0
goto e
p:Z= *_i32(a,uint32(E)+48)
e=Z
z: *_i32(a,uint32(b)+8)=e
if e==0{goto c
}
n= *_i32(a,uint32(e)+12)
if n==0{goto i
}
if n==f{goto A
}
if n==0{goto B
}
if f==0{goto C
}
s=n
t=f
D:F=int32(*_u8(a,uint32(s)))
aa=int32(*_u8(a,uint32(t)))
if F!=aa{goto E
}
G=1
if F!=0{s=s+G
t=t+G
goto D
}
g=1
d:if g==0{goto i
}
ab= *_i32(a,uint32(e)+8)
ac=Fn15717(m,l0,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+4)=ac
goto c
i:ae= *_i32(a,uint32(e))
e=ae
goto z
A:g=1
goto d
B:g=0
goto d
C:g=0
goto d
E:g=0
goto d
q:Fn15697(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto h
goto h
}
func Fn15895(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Q,b,R,S,T,U,V,o,W,v,X,w,f,Y,Z,aa int32
var g,ab,x,h,i,ac,y,z,p,A,q,B,C,j,r,d int32
var ad,k,ae,af,D,ag,ah,e,ai,aj,ak,al,am,an,E,ao int32
var ap,aq,F,G,ar,as,at,s,l,H,au,av,aw,ax,I,ay int32
var J,t,az,aA,aB,aC,aD,K,aE,aF,aG,L,aH,aI,aJ,N int32
var aK,aL,aM,u,n,aN,aO,aP,aQ,aR,aS,O,aT,P,c int32
Q=m.G0
b=Q-16
m.G0=b
if l0==0{goto f
}
R= *_i32(a,uint32(l0)+20)
if R!=0{goto f
}
S=Fn15578(m,9716496)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn15592(m,S,8449148)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
o=Fn15592(m,U,9822789)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v= -1
X= *_i32(a,uint32(l0))
switch X-1{case 0:goto p
case 1:w=1818
goto g
default:}
q:if o==0{c=v
goto b
}
Z= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[Z].(func(*base.Module,int32))(m,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=v
b:m.G0=b+16
return c
f:if l3==0{goto r
}
g=l3
s:ab=int32(*_u8(a,uint32(g)))
x=ab-9
if 23<uint32(x){goto h
}
if int32(1)<<(uint(x)%32)&8388627==0{goto h
}
g=g+1
goto s
a:return 0
g:f=0
Fn15894(m,l0,2,w,f,f,o,8727205,f,f,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto q
p:w=3069
goto g
i:if r!=0{c=r
goto b
}
*_i32(a,uint32(b)+12)=0
d=Fn15347(m,l3,b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k= *_i32(a,uint32(b)+12)
if k!=0{goto t
}
K=0
if l1==K{goto u
}
if l3==0{goto v
}
aE= *_i32(a,uint32(l1)+4)
aF=Fn15581(m,K,aE)
a=m.M
if aF!=0{goto w
}
x:aH= *_i32(a,uint32(l1)+48)
aI=Fn15184(m,aH)
a=m.M
if aI<2{goto y
}
aJ= *_i32(a,uint32(l1)+48)
N=Fn15177(m,aJ,9582942)
a=m.M
if N==0{u=0
goto j
}
aK= *_i32(a,uint32(N)+52)
aL= *_i32(a,uint32(aK)+44)
aM=Fn15177(m,aL,l3)
a=m.M
u=aM
j:n=u
d:if n==0{goto k
}
if l5!=0{goto z
}
c=0
goto b
r:r= -1
goto i
h:h=1
i=Fn15204(m,g,-1,h)
a=m.M
if i==0{j=h
goto c
}
if g==i{j=h
goto c
}
ac=int32(*_u8(a,uint32(i)))
if ac==58{goto A
}
A=i
B:q=A
C:B=int32(*_u8(a,uint32(q)))
C=B-9
if 23<uint32(C){goto l
}
if int32(1)<<(uint(C)%32)&8388627==0{goto l
}
q=q+1
goto C
c:r=j
goto i
A:y=1
z=i+y
p=Fn15204(m,z,-1,y)
a=m.M
if p==0{j=h
goto c
}
if z==p{j=h
goto c
}
A=p
goto B
l:j=base.B2i32(B&255!=0)
goto c
z:aR=Fn15578(m,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
O=Fn16056(m,aR,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l4))=O
if O!=0{goto D
}
P= -1
E:c=P
goto b
k:c=1
goto b
m:aP= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aP].(func(*base.Module,int32))(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto k
F:aN= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aN].(func(*base.Module,int32))(m,k)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto m
t:if l0!=0{goto G
}
if l2==0{goto F
}
D=Fn15433(m,l2,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if D==0{goto H
}
ah= *_i32(a,uint32(D)+8)
e=ah
I:if e!=0{goto J
}
H:ai= *_i32(a,uint32(b)+12)
aj= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aj].(func(*base.Module,int32))(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto m
J:if l1==0{goto K
}
if d==0{goto L
}
al= *_i32(a,uint32(l1)+4)
am=Fn15581(m,e,al)
a=m.M
if am!=0{goto M
}
N:ao= *_i32(a,uint32(l1)+48)
ap=Fn15184(m,ao)
a=m.M
if ap<2{goto O
}
aq= *_i32(a,uint32(l1)+48)
if e!=0{goto P
}
F=9582942
Q:G=Fn15177(m,aq,F)
a=m.M
if G==0{s=0
goto n
}
ar= *_i32(a,uint32(G)+52)
as= *_i32(a,uint32(ar)+44)
at=Fn15177(m,as,d)
a=m.M
s=at
n:l=s
e:if l==0{t=1
goto o
}
H=0
if l5==H{t=H
goto o
}
au=Fn15578(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn15578(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
I=Fn16056(m,au,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l4))=I
if I!=0{goto R
}
J= -1
S:t=J
o:az= *_i32(a,uint32(b)+12)
aA= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aA].(func(*base.Module,int32))(m,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aC].(func(*base.Module,int32))(m,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=t
goto b
G:ae=Fn15896(m,l0,k)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=ae
goto I
K:l=0
goto e
L:l=0
goto e
M:an= *_i32(a,uint32(l1)+44)
E=Fn15177(m,an,d)
a=m.M
if E!=0{s=E
goto n
}
goto N
O:l=0
goto e
P:F=e
goto Q
R:J=0
goto S
u:n=0
goto d
v:n=0
goto d
w:aG= *_i32(a,uint32(l1)+44)
L=Fn15177(m,aG,l3)
a=m.M
if L!=0{u=L
goto j
}
goto x
y:n=0
goto d
D:P=0
goto E
}
func Fn15995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,s,t,u,v,f,w,x,j,b,y,z,A,k,l,n int32
var B,C,D,E,F,g,G,H,I,J,K,L,h,N,O,o int32
var c,P,Q,R,p,d,S,T,U,V,i,q,W,e int32
if l3==0{goto g
}
r= *_i32(a,uint32(l3))
if r!=1{goto h
}
k= *_i32(a,uint32(l3)+88)
if 29<uint32(k){goto c
}
if int32(1)<<(uint(k)%32)&543358976==0{goto c
}
l=0
n=Fn16062(m,l3,l2,l,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if 0<=n{goto i
}
C=Fn15578(m,9716496)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn15592(m,C,8884144)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=Fn15592(m,E,9822789)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0))
switch H-1{case 0:goto j
case 1:p=1818
goto d
default:}
k:if g==0{e= -1
goto b
}
T= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[T].(func(*base.Module,int32))(m,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return-1
g:return-1
b:return e
h:s=Fn15578(m,9716496)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn15592(m,s,8919917)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=Fn15592(m,u,9822789)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0))
switch x-1{case 0:goto l
case 1:j=1818
goto e
default:}
m:if f==0{e= -1
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[z].(func(*base.Module,int32))(m,f)
a=m.M
A=m.ExcPending
if A==0{return-1
}
a:return 0
e:b=0
Fn15894(m,l0,2,j,b,b,f,8885440,b,b,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto m
l:j=3069
goto e
i:if n==0{e=l
goto b
}
V= *_i32(a,uint32(l3)+48)
if V&64!=0{goto n
}
i=1824
o:q=0
Fn15914(m,l0,i,l1,l3,q,l2,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=i
goto b
d:d=0
Fn15894(m,l0,2,p,d,d,g,8885440,d,d,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto k
j:p=3069
goto d
c:I=Fn15578(m,9716496)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn15592(m,I,9151816)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=Fn15592(m,K,9822789)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0))
switch O-1{case 0:goto p
case 1:o=1818
goto f
default:}
q:if h==0{e= -1
goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[Q].(func(*base.Module,int32))(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return-1
f:c=0
Fn15894(m,l0,2,o,c,c,h,8885440,c,c,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto q
p:o=3069
goto f
n:i=1825
goto o
}
func Fn16041(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,f,A,B,d,C,g,D,b,r,s,E,t,l,F,e int32
var h,u,G,c,H,I,n,J,v,w,i,x,y,K,L,N int32
var O,j,o,P,z,Q int32
var k,p int64
q=0
f= *_i32(a,uint32(l0)+120)
if f!=0{goto d
}
B= *(*int32)(unsafe.Add(a,_consts[115]))
d=m.T0[B].(func(*base.Module,int32)int32)(m,36)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if d==0{goto e
}
*_i32(a,uint32(d)+32)=0
k=0
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
b=d
f:r= *_i32(a,uint32(l0)+116)
if r!=0{goto g
}
h: *_i32(a,uint32(l0)+116)=b
s= *_i32(a,uint32(b)+32)
if s!=0{goto i
}
j:t=0
l= *_i32(a,uint32(l2)+16)
if l==t{j=q
goto b
}
F= *_i32(a,uint32(l)+32)
if F==0{j=q
goto b
}
e=t
h=l
k:u= *_i32(a,uint32(h)+32)
if u==0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[115]))
c=m.T0[G].(func(*base.Module,int32)int32)(m,32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if c==0{goto c
}
p=0
*_i64(a,uint32(c))=p
*_i64(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c)+24)= -4294967296
*_i32(a,uint32(c)+4)=u
if e!=0{goto l
}
n=c
m:J= *_i32(a,uint32(h)+16)
*_i32(a,uint32(c)+24)=J
v= *_i32(a,uint32(h)+8)
if v!=0{e=n
h=v
goto k
}
j=n
b:o=j
n: *_i32(a,uint32(b)+32)=o
if o==0{goto o
}
*_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+28)=l2
*_i32(a,uint32(b)+24)=l1
z=0
*_i32(a,uint32(b)+16)=z
Q= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+8)=Q
return z
d:A= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l0)+120)=A
*_i32(a,uint32(f)+4)=0
b=f
goto f
a:return 0
e:g=0
Fn15147(m,g,g,g,17,g)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return-1
g: *_i32(a,uint32(b)+4)=r
goto h
i:Fn15687(m,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto j
p:w=0
if e==w{o=w
goto n
}
i=e
q:x= *_i32(a,uint32(i))
y= *_i32(a,uint32(i)+20)
if y!=0{goto r
}
s:N= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[N].(func(*base.Module,int32))(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if x!=0{i=x
goto q
}
j=0
goto b
c:goto p
l:I= *_i32(a,uint32(e))
*_i32(a,uint32(c))=I
*_i32(a,uint32(e))=c
n=e
goto m
r:K= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[K].(func(*base.Module,int32))(m,y)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto s
o:Fn15891(m,l0,8522819,8449103)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return-1
}
func Fn16045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,c,j,w,e,f,x,y,z,k,l,g,A,h,n,d int32
var o,b,B,C,D,E,p,F,G,H,I,J,K,L,N,i int32
var q,O,P,r,Q,R,s,S,t,u,T int32
v=m.G0
c=v-16
m.G0=c
*_i32(a,uint32(c)+12)=0
j=Fn15578(m,9165946)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1))=j
if 0<l3{goto c
}
t=j
d:u=Fn15592(m,t,9165802)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(l1))=u
m.G0=c+16
return u
}
a:return 0
c:e=l2
f=0
e:x= *_i32(a,uint32(l1))
y=Fn15592(m,x,9582284)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1))=y
k= *_i32(a,uint32(e))
l= *_i32(a,uint32(k)+4)
if l4==0{goto f
}
D=Fn16036(m,l,3,c+12,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=D
g:if p==0{goto h
}
Fn15891(m,l0,8988944,8883165)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l1))
L=Fn15592(m,K,9335120)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=L
i: *_i32(a,uint32(l1))=i
if f<l3-1{goto j
}
q=9582284
k:O=Fn15592(m,i,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1))=O
r= *_i32(a,uint32(c)+12)
if r!=0{goto l
}
m:s=f+1
if l3!=s{e=e+4
f=s
goto e
}
S= *_i32(a,uint32(l1))
t=S
goto d
f:g= *_i32(a,uint32(k))
A= *_i32(a,uint32(g))
if A==1{goto n
}
d= *_i32(a,uint32(g)+48)
if d&64!=0{goto o
}
if d&128!=0{goto p
}
if d&256==0{goto q
}
if d&16777216!=0{goto r
}
if d&33554432!=0{goto s
}
o=3
t:b=o
b:B=Fn16036(m,l,b,c+12,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=B
goto g
n:h=1
n= *_i32(a,uint32(g)+88)
switch n-h{case 0:b=h
goto b
case 1:goto u
default:}
if n==46{b=h
goto b
}
b=3
goto b
u:b=2
goto b
o:b=3
goto b
p:b=0
goto b
q:b= -1
goto b
r:b=1
goto b
s:o=2
goto t
h:F= *_i32(a,uint32(l1))
G= *_i32(a,uint32(c)+12)
H=Fn15592(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i=H
goto i
j:q=9716804
goto k
l:Q= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[Q].(func(*base.Module,int32))(m,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+12)=0
goto m
}
func Fn16078(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,g,q,r,s,h,i,d,j,k,t,u,e,H,v,w int32
var x,l,y,z,A,c,B,C,D,n,o,p,E,I,F,f int32
var G int32
b=l1
e:g=int32(*_u8(a,uint32(b)))
q=g-9
if int32(1)<<(uint(q)%32)&8388627!=0{goto f
}
r=0
g:if r!=0{goto h
}
s=int32(*_u8(a,uint32(l0)))
if s!=0{goto i
}
D=b
n=g
j:o=0
if n&255==o{f=o
goto a
}
p=D+1
E=n
k:switch E&255{case 0:f=o
goto a
default:case 9,10,13,32:goto l
}
if l2!=0{goto m
}
F= -1
n:f=F
a:return f
o:if l2!=0{goto p
}
G=1
q:return G
f:r=base.B2i32(uint32(q)<=23)
goto g
h:b=b+1
goto e
i:h=l0
i=b
d=s
j=g
r:k=j&255
switch k{case 0:goto o
default:case 9,10,13,32:goto s
}
l=d&255
y=l-9
if 23<uint32(y){goto c
}
if int32(1)<<(uint(y)%32)&8388627==0{goto c
}
if 33<=uint32(j&255){goto t
}
if l2!=0{goto u
}
A=1
v:return A
w:D=c
n=B
goto j
b:B=int32(*_u8(a,uint32(c)))
C=int32(*_u8(a,uint32(h)+1))
if C!=0{h=h+1
i=c
d=C
j=B
goto r
}
goto w
s:t=d&255-9
if 23<uint32(t){goto d
}
if int32(1)<<(uint(t)%32)&8388627==0{goto d
}
u=i
x:e=u+1
H=int32(*_u8(a,uint32(e)))
v=H-9
if 23<uint32(v){c=e
goto b
}
if int32(1)<<(uint(v)%32)&8388627!=0{u=e
goto x
}
c=e
goto b
d:if uint32(d&255)<=31{goto y
}
if l2!=0{goto z
}
x=1
A:return x
y:if l2!=0{goto B
}
w= -1
C:return w
B:w=1
goto C
z:x= -1
goto A
c:if uint32(l)<uint32(k){goto D
}
if l!=k{f=1
goto a
}
c=i+1
goto b
t:if l2!=0{goto E
}
z= -1
F:return z
E:z=1
goto F
u:A= -1
goto v
D:return-1
l:I=int32(*_u8(a,uint32(p)))
p=p+1
E=I
goto k
m:F=1
goto n
p:G= -1
goto q
}
func Fn16097(m*base.Module,l0 int32)int32{a:=m.M
var g,F,e,b,G,H,n,I,J,h,K,i,j,L,o,N int32
var O,p,P,q,Q,R,r,S,s,f,T,l,U,V,d,W int32
var X,Y,Z,aa,ab,t,u,v,w,x,y,k,z,A,ac,ad int32
var ae,af,B,C,D,ag,E,ah,c int32
_,_,_=G,W,Z
g=0
F=m.G0
e=F-32
m.G0=e
if l0==g{goto d
}
n= *_i32(a,uint32(l0)+4)
if n==0{goto e
}
I= *_i32(a,uint32(n))
J= *_i32(a,uint32(I))
h=J
f:if h==0{f=g
goto c
}
if h==0{goto g
}
K= *_i32(a,uint32(h)+8)
i=K
h:if i==0{f=g
goto c
}
j= -1
L= *_i32(a,uint32(i)+4)
switch L{case 0,3:f=g
goto c
case 1:goto i
default:c=j
}
a:m.G0=e+32
return c
d: *_i32(a,uint32(e))=9831347
b=0
G=Fn15158(m,b,b,b,b,b,25,1,3,b,b,b,b,b,8635152,e)
a=m.M
H=m.ExcPending
if H==0{c= -1
goto a
}
b:return 0
c:T= *(*int32)(unsafe.Add(a,_consts[115]))
l=m.T0[T].(func(*base.Module,int32)int32)(m,8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if l==0{goto j
}
*_i64(a,uint32(l))=68719476736
Y= *_i32(a,uint32(l0)+4)
Z=Fn15480(m,Y,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l0)+16)
if ab!=0{goto k
}
D=f
l:ag= *_i32(a,uint32(l0))
E=Fn15573(m,ag,9510581)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if E<0{goto m
}
c=E+D
goto a
e:h=0
goto f
g:i=0
goto h
i:o=Fn16093(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if o<0{c=j
goto a
}
O= *_i32(a,uint32(l0))
p=Fn15573(m,O,9358281)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if p<0{c=j
goto a
}
q=o+p
Q= *_i32(a,uint32(l0)+16)
if Q!=0{goto n
}
s=q
o: *_i32(a,uint32(i)+4)=3
f=s
goto c
n:R= *_i32(a,uint32(l0))
r=Fn15573(m,R,9843598)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if r<0{c=j
goto a
}
s=q+r
goto o
j:V= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e)+16)=9830400
d=0
W=Fn15158(m,d,d,d,V,d,25,2,3,d,d,d,d,d,8635152,e+16)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c= -1
goto a
k:t= *_i32(a,uint32(l0)+4)
if t==0{goto p
}
u= *_i32(a,uint32(t))
v=u
w= -1
q:x=w+1
y= *_i32(a,uint32(v))
if y!=u{v=y
w=x
goto q
}
k=x
r:if k<=0{goto s
}
if k!=1{goto t
}
C=0
u:D=f+C
goto l
p:k= -1
goto r
s:c= -1
goto a
t:z=k-1
A=z
v:ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+24)
ae=Fn15573(m,ac,ad)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae== -1{c= -1
goto a
}
B=A-1
if B!=0{A=B
goto v
}
C=z
goto u
m:c= -1
goto a
}
func Fn16161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,e,c,z,k,l,n,o,f,A,B,p,C,D int32
var g,E,F,b,G,q,r,H,I,J,s,t,K,L,N,O int32
var P,Q,h,u,R,v,S,d,i,T int32
var j int64
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
m.G0=y-32
e= -1
if l0==0{d=e
goto b
}
if l1==0{d=e
goto b
}
c= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0))
if c<=z{goto h
}
i:D= *_i32(a,uint32(l1)+4)
if D==18{goto j
}
v= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=v+1
S= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(S+v<<2))=l1
k:d=0
b:i=d
d:T=m.G0
m.G0=T+32
return i
g:base.Wasm_trap_unreachable()
for{}
h:if c<=0{goto l
}
if 9999999<uint32(c){d=e
goto b
}
k=10000000
l=1
n=int32(uint32(c+l)>>(uint(l)%32))
if uint32(k-n)<uint32(c){goto m
}
o=n+c
n:f=o
o:A= *_i32(a,uint32(l0)+8)
B= *(*int32)(unsafe.Add(a,_consts[116]))
p=m.T0[B].(func(*base.Module,int32,int32)int32)(m,A,f<<2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if p==0{d=e
goto b
}
*_i32(a,uint32(l0)+8)=p
*_i32(a,uint32(l0)+4)=f
goto i
l:f=10
goto o
m:o=k
goto n
a:return 0
j:g= *_i32(a,uint32(l1))
if g==0{goto p
}
E= *_i32(a,uint32(g)+4)
if E==18{goto q
}
F= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[F].(func(*base.Module,int32)int32)(m,24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{d=e
goto b
}
j=0
*_i64(a,uint32(b))=j
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=18
q= *_i32(a,uint32(l1)+8)
if q==0{goto e
}
r=Fn15578(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=r
if r!=0{goto e
}
I= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i= -1
goto d
c:u= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=u+1
R= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(R+u<<2))=h
goto k
p:h=l1
goto c
q:h=l1
goto c
e:s= *_i32(a,uint32(l1)+12)
if s==0{goto f
}
t=Fn15578(m,s)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+12)=t
if t!=0{goto f
}
L= *_i32(a,uint32(b)+8)
N= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[N].(func(*base.Module,int32))(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[P].(func(*base.Module,int32))(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i= -1
goto d
f: *_i32(a,uint32(b))=g
h=b
goto c
}
func Fn16358(m*base.Module,l0 int32){a:=m.M
var g,h,i,w,x,y,e,j,z,d,k,A,B,l,C,D int32
var n,E,F,o,G,H,p,I,J,K,L,N,O,P,Q,R int32
var S,T,b,q,r,c,s,t,U,V,W,X,Y,Z,f,u int32
var aa,v,ab,ac,ad,ae,af,ag int32
g=0
if l0==g{goto b
}
h= *_i32(a,uint32(l0)+92)
i=1
*_i32(a,uint32(l0)+92)=h-i
if i<h{goto b
}
w= *_i32(a,uint32(l0)+4)
Fn18570(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+24)
if y!=0{goto c
}
d:J= *_i32(a,uint32(l0)+36)
Fn18829(m,J,9121103,285)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+44)
Fn18829(m,L,9121103,286)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+28)
Fn18829(m,O,9121103,287)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+64)
Fn19852(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+60)
Fn19852(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=l0+68
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b)+4)
if r!=0{goto e
}
v=q
f:Fn18829(m,v,9120936,453)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i64(a,uint32(b))=0
ac= *_i32(a,uint32(l0)+88)
Fn18829(m,ac,9121103,292)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+20)
Fn18829(m,ae,9121103,294)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn18829(m,l0,9121103,296)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:return
a:return
c:e=16
j=g
g:z= *_i32(a,uint32(l0)+20)
d=z+e
k=d-16
A= *_i32(a,uint32(k))
Fn20024(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(k))=0
l=d-12
C= *_i32(a,uint32(l))
Fn18570(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l))=0
n=d-8
E= *_i32(a,uint32(n))
Fn19522(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(n))=0
o=d-4
G= *_i32(a,uint32(o))
Fn18829(m,G,9121103,257)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i64(a,uint32(o))=0
p=j+1
I= *_i32(a,uint32(l0)+24)
if uint32(p)<uint32(I){e=e+20
j=p
goto g
}
goto d
e:c=q+16
s=0
t=r
h:U= *_i32(a,uint32(c))
if U==10861{goto i
}
f=t
j:u=s+1
if uint32(u)<uint32(f){c=c+36
s=u
t=f
goto h
}
aa= *_i32(a,uint32(b))
v=aa
goto f
i:V= *_i32(a,uint32(c+8))
Fn18829(m,V,9120936,450)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(c+16))
Fn18829(m,X,9120936,451)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+4)
f=Z
goto j
}
func Fn16579(m*base.Module,l0 int32)int32{a:=m.M
var k,s,b,t,u,v,w,x,y,z,A,B,C,D,E,F int32
var G,H,l,c,I,n,J,o,K,e,L,N,f,O,g,P int32
var Q,R,S,h,i,T,U,V,j,W,p,q,r,X,Y,Z int32
var d int32
k=0
s=m.G0
b=s-32
m.G0=b
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+12)=k
t= *_i32(a,uint32(l0)+660)
if t!=0{d=1
goto b
}
u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0)+1896)
w= *_i32(a,uint32(l0)+2228)
x=Fn16389(m,u,v,b+28,b+24,b+16,b+12,b+20,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto d
}
A= *_i32(a,uint32(l0)+668)
Fn16474(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+668)=C
D= *_i32(a,uint32(l0)+672)
Fn16473(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+672)=F
G= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+676)=G
H= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+680)=H
l=4
c= *_i32(a,uint32(b)+28)
if c==0{goto e
}
I= *_i32(a,uint32(c)+16)
n=I&983047
f:if n==6{g=l
goto c
}
if c==0{goto g
}
J= *_i32(a,uint32(c)+16)
o=J&983047
h:if o==7{g=l
goto c
}
if c==0{goto i
}
K= *_i32(a,uint32(c)+12)
e=K
j:if 0<=e{g=e
goto c
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133275,295,8809410)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=f
b:m.G0=b+32
return d
a:return 0
d:Fn16898(m,l0,80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=0
goto b
c:P= *_i32(a,uint32(b)+12)
Q= *_i32(a,uint32(b)+28)
R= *_i32(a,uint32(Q)+8)
Fn16313(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=(R+(g+P))<<1
i=Fn18826(m,h,9133275,303)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if i==0{goto k
}
*_i32(a,uint32(l0)+664)=i
*_i32(a,uint32(l0)+660)=h
p=32
q=0
r= *_i32(a,uint32(l0)+1896)
X= *_i32(a,uint32(r)+4)
Y=Fn16580(m,l0,8745112,13,l0+228,p,l0+260,p,q,q,r+72,X,i,h,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=Y
goto b
e:n=0
goto f
g:o=0
goto h
i:e=0
goto j
k:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9133275,304,8809410)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
j=0
Fn16899(m,l0,80,524303,j,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=j
goto b
}
func Fn16843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var b,e,l,v,f,w,x,h,g,n,j,i,o,y,p,q int32
var r,k,z,A,c,s,t,u,B,d int32
b=l2
e=0
if l5!=0{goto e
}
l=1
f:if l==0{d=e
goto a
}
v= *_i32(a,uint32(l0)+216)
f=v+68
w=base.B2i32(b!=18)
if b!=18{goto c
}
if l0==0{goto c
}
if l3&128==0{goto c
}
x= *_i32(a,uint32(l0)+296)
if x!=0{d=e
goto a
}
c:h=1
if b<=13171{goto g
}
if b<=65036{goto h
}
if b==65037{g=h
goto b
}
if b==65281{g=h
goto b
}
d:g=0
b:if 65535<uint32(b){d=e
goto a
}
if w&g!=0{d=e
goto a
}
n= *_i32(a,uint32(f))
j= *_i32(a,uint32(f)+4)
if j!=0{goto i
}
j:r=36
k=Fn18828(m,n,j*r+r,9120936,515)
a=m.M
z=m.ExcPending
if z!=0{goto k
}
if k==0{d=e
goto a
}
*_i32(a,uint32(f))=k
A= *_i32(a,uint32(f)+4)
c=k+A*36
s=0
*_i32(a,uint32(c))=s
*_i32(a,uint32(c)+28)=l7
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c)+20)=l5
*_i32(a,uint32(c)+16)=l4
*_i32(a,uint32(c)+32)=l8
*_i32(a,uint32(c)+24)=l6
if l0!=0{goto l
}
t=4
m: *_i32(a,uint32(c)+12)=t
*_u16(a,uint32(c))=uint16(b)
u=1
B= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=B+u
d=u
a:return d
e:l=l4
goto f
g:switch b{case 0,1,5,10,11,12,13,14,16,18,19,20,21,22,23,27,35,41,42,43,44,45,47,49,51:g=h
goto b
default:goto d
}
h:if b==13172{g=h
goto b
}
if b!=64768{goto d
}
g=h
goto b
i:i=n
o=j
n:y=int32(*_u16(a,uint32(i)))
if y==b{goto o
}
p:q=o-1
if q!=0{i=i+36
o=q
goto n
}
goto j
o:if l1==2{d=e
goto a
}
p= *_i32(a,uint32(i+4))
if l1==p{d=e
goto a
}
if p==2{d=e
goto a
}
goto p
k:return 0
l:t=s
goto m
}
func Fn17063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,s,t,c,u,k,l,v,w,x,h,y,b,z,A,B int32
var C,n,D,E,F,o,p,G,H,I,i,J,K,j,L,N int32
var O,e,P,Q,R,S,T,U,V,W,q,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,d,ah,ai,f,aj,g int32
_,_,_,_,_,_=E,N,R,T,Y,ab
r=m.G0
s=m.G4
if r-s<65536{goto g
}
t=m.G0
c=t-16
m.G0=c
u= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+12)=u
if l1!=0{goto h
}
i:l=Fn18566(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if l!=0{b=l
goto d
}
Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123975,106,8420869)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,13,524294,h,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=h
c:m.G0=c+16
return g
g:base.Wasm_trap_unreachable()
for{}
d:z=Fn18567(m,b,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto j
}
E=Fn17932(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= *_i32(a,uint32(b)+8)
p= *_i32(a,uint32(o)+96)
if p!=0{goto k
}
i=o
l:J= *_i32(a,uint32(i)+36)
if J==0{goto m
}
n:j=Fn17069(m,c+12,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if j==0{goto o
}
e=Fn18386(m,j,l4,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17071(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if e!=0{goto p
}
R=Fn17935(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=b
b:if l1!=0{goto q
}
e:Fn18570(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
r:g=0
goto c
h:k= *_i32(a,uint32(l1))
if k!=0{b=k
goto d
}
goto i
a:return 0
f:aj= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=aj
if l1==0{g=f
goto c
}
*_i32(a,uint32(l1))=f
g=f
goto c
j:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9123975,114,8420869)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=0
Fn17930(m,13,163,n,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=b
goto b
p:Fn18570(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn17933(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn18392(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn18585(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if ad==af{f=e
goto f
}
d=e
goto b
s:Y=Fn17935(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=b
goto f
k:G=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,b,c+12,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto s
}
I= *_i32(a,uint32(b)+8)
i=I
goto l
t:T=Fn17935(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9123975,142,8420869)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=0
Fn17930(m,13,524301,q,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=b
goto b
m:K= *_i32(a,uint32(i)+160)
if K==0{goto t
}
goto n
o:N=Fn17935(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=b
goto b
q:ah= *_i32(a,uint32(l1))
if ah==d{goto r
}
goto e
goto e
}
func Fn17242(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,f,p,q,r,s,t,u,g,v,w,h,d,b,x int32
var y,i,z,A,j,k,B,C,D,E,F,G,H,c,I,J int32
var e,K,l int32
if l2<0{goto d
}
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(q)+40)
s= *_i32(a,uint32(r))
if base.B2i32(s==1)==0{goto e
}
w=m.G0
h=240
d=w-h
m.G0=d
b= *_i32(a,uint32(l0)+40)
base.MemoryFill(m,d,int32(0),h)
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=x& -16
y= *_i32(a,uint32(l0)+20)
if y==0{goto f
}
i= -104
if b==0{c=i
goto b
}
z= *_i32(a,uint32(b)+4)
if z==0{c=i
goto b
}
if l1!=0{goto c
}
if l2==0{goto c
}
c= -125
b:m.G0=d+240
if 0<=c{goto g
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9124117,1294,8889740)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=0
Fn17930(m,32,e-c,e,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l= -1
h:return l
d:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9124117,1283,8889740)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=0
Fn17930(m,32,125,f,f)
a=m.M
p=m.ExcPending
if p==0{return-1
}
a:return 0
e:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9124117,1288,8889740)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,32,786704,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return-1
f:c= -120
goto b
c:A= *_i32(a,uint32(b))
if A==0{}
*_i32(a,uint32(d))=l2
base.MemoryFill(m,d+128,int32(0),int32(112))
j=d+16
k= *_i32(a,uint32(b)+36)
if k!=0{goto i
}
base.MemoryFill(m,j,int32(0),int32(112))
j:B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+16)
D=Fn17246(m,b,d,240)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==240{goto k
}
l: *_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b)+16)=C
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=H|10
c= -112
goto b
i:base.MemoryCopy(m,j,k,int32(112))
goto j
k:F=Fn17246(m,b,l1,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==l2{c=l2
goto b
}
goto l
g:l=c
goto h
}
func Fn17278(m*base.Module,l0 int32)int32{a:=m.M
var e,av,f,l,n,aw,J,ax,o,g,K,L,N,p,O,P int32
var q,r,Q,R,s,t,S,u,v,T,w,x,U,V,W,X int32
var Y,Z,aa,ab,ay,y,ac,ad,z,ae,A,B,af,C,D,ag int32
var E,F,ah,ai,G,aj,az,aA,ak,al,b,aB,am,c,aC,d int32
var aD,aE,aF,aG,aH,h,aI,i,an,aJ,ao,aK,ap,H,aL,aq int32
var ar,aM,j,as,I,aN,at,aO,aP,aQ,k,aR,aS,aT,au int32
e=0
av=m.G0
f=av-32
m.G0=f
l= *_i32(a,uint32(l0)+4)
n=l-1
aw=int32(*_u8(a,uint32(l0)+16))
if aw&4!=0{goto f
}
if l==0{goto g
}
ay= *_i32(a,uint32(l0))
y= *_i32(a,uint32(ay+n<<2))
ac=0
ad=16
z=int32(uint32(y)>>(uint(ad)%32))
if z!=0{goto h
}
ae=ac
i:if z!=0{goto j
}
A=y
k:B=int32(uint32(A)>>8)
if B!=0{goto l
}
af=0
m:if B!=0{goto n
}
C=A
o:D=int32(uint32(C)>>4)
if D!=0{goto p
}
ag=0
q:if D!=0{goto r
}
E=C
s:F=int32(uint32(E)>>2)
if F!=0{goto t
}
ah=0
u:if F!=0{goto v
}
ai=E
w:G=n<<5|base.B2i32(y!=ac)|ae|af|ag|ah+base.B2i32(1<uint32(ai))
d:aj=G*3
az=base.I32_div_s(aj,int32(10))
aA=base.I32_div_s(aj,int32(1000))
ak=az+aA
al=base.I32_div_s(ak+2,int32(9))
b=Fn18720(m,al+1,4,9120571,66)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
am=ak+5
c=Fn18826(m,am,9120571,67)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if c==0{k=e
goto b
}
if b==0{k=e
goto b
}
d=Fn17311(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if d==0{k=e
goto b
}
aE= *_i32(a,uint32(d)+4)
if aE==0{goto x
}
aG= *_i32(a,uint32(d)+12)
if aG!=0{goto y
}
h=c
z:aI= *_i32(a,uint32(d)+4)
if aI==0{goto A
}
i=0
B:if al<i>>2{goto c
}
an=Fn17396(m,d,1000000000)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(i+b))=an
if an== -1{goto c
}
ao=i+4
aK= *_i32(a,uint32(d)+4)
if base.B2i32(aK==0)==0{i=ao
goto B
}
ap=ao+b
C:H=ap-4
aL= *_i32(a,uint32(H))
*_i32(a,uint32(f)+16)=aL
aq=c+am
ar=Fn17239(m,h,aq-h,8447544,f+16)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if ar<0{goto c
}
if b==H{goto e
}
j=ar+h
as=H
D:I=as-4
aN= *_i32(a,uint32(I))
*_i32(a,uint32(f))=aN
at=Fn17239(m,j,aq-j,8443157,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if at<0{goto c
}
if b!=I{j=j+at
as=I
goto D
}
e:Fn18829(m,b,9120571,110)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17307(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
au=c
E:m.G0=f+32
return au
f:J= *_i32(a,uint32(l0)+8)
if 0<J{goto F
}
aa=e
G:if l!=0{goto H
}
ab=0
I:G=ab
goto d
F:ax= *_i32(a,uint32(l0))
o=ax
g=n
K=e
L=J
N=e
J:if g!=0{goto K
}
p= -1
L:O=0
P=16
q= *_i32(a,uint32(o))
r=int32(uint32(q)>>(uint(P)%32))
if r!=0{goto M
}
Q=O
N:R=0
if r!=0{goto O
}
s=q
P:t=int32(uint32(s)>>8)
if t!=0{goto Q
}
S=R
R:if t!=0{goto S
}
u=s
T:v=int32(uint32(u)>>4)
if v!=0{goto U
}
T=0
V:if v!=0{goto W
}
w=u
X:x=int32(uint32(w)>>2)
if x!=0{goto Y
}
U=0
Z:if x!=0{goto aa
}
V=w
ab:if g!=0{goto ac
}
W=Q|base.B2i32(q!=R)|S|T|U+base.B2i32(1<uint32(V))
ad:X=(p^-1)&32+K+W
Y=1
Z=L-Y
if Z!=0{o=o+4
g=g-Y
K=X
L=Z
N=p
goto J
}
aa=X
goto G
K:p=N
goto L
M:Q=P
goto N
O:s=r
goto P
Q:S=8
goto R
S:u=t
goto T
U:T=4
goto V
W:w=v
goto X
Y:U=2
goto Z
aa:V=x
goto ab
ac:W=O
goto ad
H:ab=aa
goto I
g:G=0
goto d
h:ae=ad
goto i
j:A=z
goto k
l:af=8
goto m
n:C=B
goto o
p:ag=4
goto q
r:E=D
goto s
t:ah=2
goto u
v:ai=F
goto w
a:return 0
b:Fn18829(m,b,9120571,110)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17307(m,k)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn18829(m,c,9120571,114)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
au=e
goto E
c:k=d
goto b
x:aF=48
*_u16(a,uint32(c))=uint16(aF)
goto e
y:aH=45
*_u8(a,uint32(c))=uint8(aH)
h=c+1
goto z
A:ap=b
goto C
}
func Fn17293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,b,c,d,E,q,F,G,H,I,f,J,r,K,s,L int32
var t,N,u,O,v,P,w,x,Q,R,S,g,h,i,j,e int32
var k,T,U,V,y,W,X,Y,z,Z,l,n,o,A,aa,ab int32
var ac,ad,B,ae,af,ag,ah,ai,C,aj,D int32
p=0
if l3<=p{goto b
}
if 4<=uint32(l3){goto c
}
h=l0
i=l1
j=l2
e=l3
k=p
d:if e&1!=0{goto e
}
W=h
X=i
Y=j
z=k
Z=e
f:if e==1{D=z
goto a
}
l=W
n=X
o=Y
A=z
aa=Z
g:ab= *_i32(a,uint32(n))
ac=ab-A
ad= *_i32(a,uint32(o))
*_i32(a,uint32(l))=ac-ad
B=4
ae= *_i32(a,uint32(n+B))
af=base.B2i32(uint32(ac)<uint32(ad))+base.B2i32(uint32(ab)<uint32(A))
ag=ae-af
ah= *_i32(a,uint32(o+B))
*_i32(a,uint32(l+B))=ag-ah
ai=base.B2i32(uint32(ag)<uint32(ah))+base.B2i32(uint32(ae)<uint32(af))
C=8
aj=aa-2
if aj!=0{l=l+C
n=n+C
o=o+C
A=ai
aa=aj
goto g
}
D=ai
a:return D
b:return 0
c:b=l0
c=l1
d=l2
E=l3
q=p
h:F= *_i32(a,uint32(c))
G=F-q
H= *_i32(a,uint32(d))
*_i32(a,uint32(b))=G-H
if uint32(F)<uint32(q){goto i
}
I=0
j:f=4
J= *_i32(a,uint32(c+f))
r=I-base.B2i32(uint32(G)<uint32(H))+J
K= *_i32(a,uint32(d+f))
*_i32(a,uint32(b+4))=r-K
s=8
L= *_i32(a,uint32(c+s))
t=L-base.B2i32(uint32(r)<uint32(K))-base.B2i32(uint32(J)<uint32(r))
N= *_i32(a,uint32(d+s))
*_i32(a,uint32(b+s))=t-N
u=12
O= *_i32(a,uint32(c+u))
v=O-base.B2i32(uint32(t)<uint32(N))-base.B2i32(uint32(L)<uint32(t))
P= *_i32(a,uint32(d+u))
*_i32(a,uint32(b+u))=v-P
w=base.B2i32(uint32(v)<uint32(P))+base.B2i32(uint32(O)<uint32(v))
x=16
Q=b+x
R=d+x
S=c+x
g=E-f
if uint32(f)<=uint32(g){b=Q
c=S
d=R
E=g
q=w
goto h
}
if g==0{D=w
goto a
}
h=Q
i=S
j=R
e=g
k=w
goto d
i:I= -1
goto j
e:T= *_i32(a,uint32(i))
U=T-k
V= *_i32(a,uint32(j))
*_i32(a,uint32(h))=U-V
y=4
W=h+y
X=i+y
Y=j+y
z=base.B2i32(uint32(U)<uint32(V))+base.B2i32(uint32(T)<uint32(k))
Z=e-1
goto f
}
func Fn17533(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,A,p,B,C,q,D,f,r,E,s,c,k,g,F int32
var G,H,d,I,J,K,L,N,t,u,O,v,P,w,Q,R int32
var x,S,h,T,i,U,j,V,W,X,Y,Z,aa,ab,y,ac int32
var b,ad,ae,z,af,e,ag,l int32
n=0
o= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l1)+112)=o+1
if base.B2i32(n<o)==0{l=n
goto e
}
A= *_i32(a,uint32(l0))
p=Fn19065(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
switch p-22{case 0:goto k
case 1:goto l
default:}
if p!=1059{goto m
}
l:C= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(C)+4)
if q!=0{f=q
goto f
}
e=0
b:if e!=0{l=1
goto e
}
Fn20024(m,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=0
e:return l
m:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9133598,507,8598288)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
z=0
Fn17930(m,46,152,z,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=0
goto b
f:r= *_i32(a,uint32(f))
if r==0{goto n
}
E= *_i32(a,uint32(r))
s=E
o:if 0<s{goto p
}
q:P= *_i32(a,uint32(l0))
w=Fn19065(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
switch w-22{case 0:goto r
case 1:goto s
default:}
if w!=1059{goto t
}
s:R= *_i32(a,uint32(l0)+4)
x= *_i32(a,uint32(R)+4)
if x!=0{h=x
goto g
}
b=0
c:if b==0{e=0
goto b
}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=0
e=1
goto b
k:D= *_i32(a,uint32(l0)+4)
f=D+12
goto f
a:return 0
n:s= -1
goto o
p:c=0
u:k= *_i32(a,uint32(f))
g=0
if k==g{d=g
goto d
}
if c<0{d=g
goto d
}
F= *_i32(a,uint32(k))
if F<=c{d=g
goto d
}
G= *_i32(a,uint32(k)+4)
H= *_i32(a,uint32(G+c<<2))
d=H
d:I= *_i32(a,uint32(d))
if I!=0{goto h
}
J= *_i32(a,uint32(d)+4)
K=Fn19822(m,J,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto h
}
Fn20024(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=1
goto b
h:t=c+1
u= *_i32(a,uint32(f))
if u==0{goto v
}
O= *_i32(a,uint32(u))
v=O
w:if t<v{c=t
goto u
}
goto q
v:v= -1
goto w
t:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9133598,507,8598288)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
y=0
Fn17930(m,46,152,y,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=0
goto c
g:T= *_i32(a,uint32(h))
if T!=0{goto i
}
i=Fn19435(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if i!=0{goto x
}
y: *_i32(a,uint32(h))=i
if i!=0{goto i
}
b=0
goto c
r:S= *_i32(a,uint32(l0)+4)
h=S+12
goto g
i:j=Fn17099(m,24142376)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j!=0{goto z
}
j:b=0
goto c
x: *_i32(a,uint32(i)+24)=11083
goto y
z:W= *_i32(a,uint32(h))
X=Fn19448(m,W,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{b=j
goto c
}
Fn17094(m,j,24142376)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto j
goto j
}
func Fn18325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,B,e,C,b,D,f,E,F,g,G,H,h,I,J,i int64
var K,L,j,N,O,k,P,Q,l,R,S,n,T,U,o,V int64
var W,p,X,Y,q,Z,aa,r,ab,ac,s,t,ad,u,ae,v int64
var w int64
var x,c,d,af,y,ag,z int32
A=int64(*_u32(a,uint32(l1)))
B=int64(*_u32(a,uint32(l2)))
e=A-B
*_u32(a,uint32(l0))=uint32(e)
C=int64(*_u32(a,uint32(l1)+4))
b=32
D=int64(*_u32(a,uint32(l2)+4))
f=C+e>>(uint(b)%64)-D
*_u32(a,uint32(l0)+4)=uint32(f)
E=int64(*_u32(a,uint32(l1)+8))
F=int64(*_u32(a,uint32(l2)+8))
g=E+f>>(uint(b)%64)-F
*_u32(a,uint32(l0)+8)=uint32(g)
G=int64(*_u32(a,uint32(l1)+12))
H=int64(*_u32(a,uint32(l2)+12))
h=G+g>>(uint(b)%64)-H
*_u32(a,uint32(l0)+12)=uint32(h)
I=int64(*_u32(a,uint32(l1)+16))
J=int64(*_u32(a,uint32(l2)+16))
i=I+h>>(uint(b)%64)-J
*_u32(a,uint32(l0)+16)=uint32(i)
K=int64(*_u32(a,uint32(l1)+20))
L=int64(*_u32(a,uint32(l2)+20))
j=K+i>>(uint(b)%64)-L
*_u32(a,uint32(l0)+20)=uint32(j)
N=int64(*_u32(a,uint32(l1)+24))
O=int64(*_u32(a,uint32(l2)+24))
k=N+j>>(uint(b)%64)-O
*_u32(a,uint32(l0)+24)=uint32(k)
P=int64(*_u32(a,uint32(l1)+28))
Q=int64(*_u32(a,uint32(l2)+28))
l=P+k>>(uint(b)%64)-Q
*_u32(a,uint32(l0)+28)=uint32(l)
R=int64(*_u32(a,uint32(l1)+32))
S=int64(*_u32(a,uint32(l2)+32))
n=R+l>>(uint(b)%64)-S
*_u32(a,uint32(l0)+32)=uint32(n)
T=int64(*_u32(a,uint32(l1)+36))
U=int64(*_u32(a,uint32(l2)+36))
o=T+n>>(uint(b)%64)-U
*_u32(a,uint32(l0)+36)=uint32(o)
V=int64(*_u32(a,uint32(l1)+40))
W=int64(*_u32(a,uint32(l2)+40))
p=V+o>>(uint(b)%64)-W
*_u32(a,uint32(l0)+40)=uint32(p)
X=int64(*_u32(a,uint32(l1)+44))
Y=int64(*_u32(a,uint32(l2)+44))
q=X+p>>(uint(b)%64)-Y
*_u32(a,uint32(l0)+44)=uint32(q)
Z=int64(*_u32(a,uint32(l1)+48))
aa=int64(*_u32(a,uint32(l2)+48))
r=Z+q>>(uint(b)%64)-aa
*_u32(a,uint32(l0)+48)=uint32(r)
ab=int64(*_u32(a,uint32(l1)+52))
ac=int64(*_u32(a,uint32(l2)+52))
s=ab+r>>(uint(b)%64)-ac
*_u32(a,uint32(l0)+52)=uint32(s)
x=l3+base.I32_wrap_i64(int64(uint64(s)>>(uint(b)%64)))
c=0
t=0
for{d=l0+c
af= *_i32(a,uint32(c)+uint32(_consts[117]))
ad=int64(*_u32(a,uint32(d)))
u=base.I64_extend_i32_u(af&x)+(t+ad)
*_u32(a,uint32(d))=uint32(u)
y=d+4
ag= *_i32(a,uint32(c)+uint32(_consts[118]))
ae=int64(*_u32(a,uint32(y)))
v=32
w=base.I64_extend_i32_u(ag&x)+(ae+int64(uint64(u)>>(uint(v)%64)))
*_u32(a,uint32(y))=uint32(w)
z=c+8
if z!=56{c=z
t=int64(uint64(w)>>(uint(v)%64))
continue
}
break
break
}
return
}
func Fn18464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,u,b,k,v,w,g,x,y,z,A,h,B,d,C int32
var f,l,n,o,p,D,E,F,G,H,I,e,J,K,i,L int32
var N,O,j,P,Q,R,S,q,T,U,c int32
var r int64
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
b=u-80
m.G0=b
*_i32(a,uint32(b)+28)=0
if l0!=0{goto e
}
f:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9134155,150,8803212)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=0
Fn17930(m,6,218,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=g
b:m.G0=b+80
return c
d:base.Wasm_trap_unreachable()
for{}
g:y= *_i32(a,uint32(k)+40)
if y==0{goto h
}
d=0
*_i32(a,uint32(b)+8)=d
C= *_i32(a,uint32(l0)+4)
if C==d{e=d
goto c
}
f=b+32
*_i64(a,uint32(f)+12)= -4294967292
*_i32(a,uint32(f)+8)=b+8
*_i32(a,uint32(f)+4)=2
*_i32(a,uint32(f))=8872313
l=0
*_i32(a,uint32(b)+68)=l
r=0
*_i64(a,uint32(b)+60)=r
*_i64(a,uint32(b)+52)=r
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+60)
if o==l{goto i
}
F= *_i32(a,uint32(l0)+4)
G=m.T0[o].(func(*base.Module,int32,int32)int32)(m,F,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{e=d
goto c
}
j:I= *_i32(a,uint32(b)+8)
e=I
c:if l1==0{goto k
}
if uint32(l3)<uint32(e){goto l
}
Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+40)
q=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,Q,l1,b+8,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l2==0{c=q
goto b
}
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l2))=U
c=q
goto b
e:k= *_i32(a,uint32(l0))
if k!=0{goto g
}
goto f
a:return 0
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9134155,154,8803212)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=0
Fn17930(m,6,188,h,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=h
goto b
i:p= *_i32(a,uint32(n)+56)
if p==0{e=d
goto c
}
D=m.T0[p].(func(*base.Module,int32)int32)(m,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto j
}
e=d
goto c
k:if l2!=0{*_i32(a,uint32(l2))=e
c=1
goto b
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134155,161,8803212)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=0
Fn17930(m,6,786690,i,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=i
goto b
l:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9134155,168,8803212)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn17930(m,6,155,j,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=j
goto b
}
func Fn18637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,l,c,n,b,o,p,q,r,s,d,t,u,e,v,w int32
var x,y,z,A,B,f,C,D,E,g,F,G,H,I,h,J int32
var K,L,N,O,i,P,Q,j,R int32
if l3!=15{goto f
}
if l1== -1{goto d
}
b= *_i32(a,uint32(l0))
if b==0{goto c
}
if b&2048!=0{goto g
}
h:if b&49648!=0{goto i
}
j:if b&1536!=0{goto k
}
l:if b&6!=0{goto m
}
n:if b&12288==0{goto c
}
s= *_i32(a,uint32(l0)+24)
if s==0{goto c
}
b:d= *_i32(a,uint32(l0)+16)
if d==0{goto o
}
w=Fn18587(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn18436(m,d,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto d
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9134002,1196,9143746)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
Fn17930(m,6,148,f,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return-1
f:Fn17928(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn17929(m,9134002,1183,9143746)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c=0
Fn17930(m,6,147,c,c)
a=m.M
n=m.ExcPending
if n==0{return-2
}
a:return 0
d:if l2== -1{goto e
}
G= *_i32(a,uint32(l0))
if G&l2!=0{goto e
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9134002,1207,9143746)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h=0
Fn17930(m,6,148,h,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return-1
c:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9134002,1202,9143746)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=0
Fn17930(m,6,147,g,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return-2
g:o= *_i32(a,uint32(l0)+24)
if o!=0{goto b
}
goto h
i:p= *_i32(a,uint32(l0)+24)
if p!=0{goto b
}
goto j
k:q= *_i32(a,uint32(l0)+24)
if q!=0{goto b
}
goto l
m:r= *_i32(a,uint32(l0)+20)
if r!=0{goto b
}
goto n
o:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9134002,1191,9143746)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=0
Fn17930(m,6,147,e,e)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return-2
e:K= *_i32(a,uint32(l0)+32)
Fn18829(m,K,9134002,1237)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+28)
Fn18829(m,N,9134002,1238)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i64(a,uint32(l0)+28)=0
if l4==0{goto p
}
i=Fn18843(m,l4,l5,9134002,1220)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+32)=i
if i==0{return 0
}
p: *_i32(a,uint32(l0)+36)=l5
Q=int32(*_u8(a,uint32(l0)+40))
j=1
R=Q|j
*_u8(a,uint32(l0)+40)=uint8(R)
return j
}
func Fn18789(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,f,G,o,H,I,J,u,K,v,L,w,x,N,b,y int32
var O,c,d,g,p,h,P,Q,R,i,z,S,j,A,e,T int32
var B,q,r,k,U,C,s,l,V,W,X,n,t,Y,Z,aa int32
var ab,ac,D,E,ad,ae,af int32
F=m.G0
f=F-80
m.G0=f
G= *_i32(a,uint32(l2))
o=Fn18740(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if o==0{goto b
}
if 18<=uint32(l0){goto h
}
v= *_i32(a,uint32(o))
if v==0{goto b
}
L= *_i32(a,uint32(v))
if base.B2i32(L==1)==0{goto b
}
w=o+l0<<2
x= *_i32(a,uint32(w)+4)
if x==0{goto i
}
N= *_i32(a,uint32(x))
b=N
j:if b<=0{goto e
}
if 10<=uint32(b){goto k
}
c=f
l:d=0
g=c
m:p= *_i32(a,uint32(w+4))
h=0
if p==h{i=h
goto c
}
if d<0{i=h
goto c
}
P= *_i32(a,uint32(p))
if P<=d{i=h
goto c
}
Q= *_i32(a,uint32(p)+4)
R= *_i32(a,uint32(Q+d<<2))
i=R
c: *_i32(a,uint32(g+4))=d
*_i32(a,uint32(g))=i
z=d+1
if b!=z{d=z
g=g+8
goto m
}
Fn37972(m,c,b,8,11624)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j=c
A=b
n:e= *_i32(a,uint32(j))
if e==0{goto f
}
T= *_i32(a,uint32(e)+16)
if T==0{goto f
}
B=j+4
q=0
r= *_i32(a,uint32(l2)+4)
if r==q{t=q
goto g
}
k= *_i32(a,uint32(B))
if r==0{goto o
}
U= *_i32(a,uint32(r))
C=U
p:if C<=k{t=q
goto g
}
s= *_i32(a,uint32(l2)+4)
l=0
if s==l{n=l
goto d
}
if k<0{n=l
goto d
}
V= *_i32(a,uint32(s))
if V<=k{n=l
goto d
}
W= *_i32(a,uint32(s)+4)
X= *_i32(a,uint32(W+k<<2))
n=X
d:t=n
g:Y= *_i32(a,uint32(B))
Z= *_i32(a,uint32(e))
aa= *_i32(a,uint32(e)+4)
ab= *_i32(a,uint32(e)+16)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l1,t,l2,Y,Z,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:D=A-1
if D!=0{j=j+8
A=D
goto n
}
if c==f{goto b
}
E=c
q:Fn18829(m,E,9134398,411)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:ae= *_i32(a,uint32(l2)+4)
Fn19439(m,ae)
a=m.M
af=m.ExcPending
if af==0{*_i64(a,uint32(l2))=0
m.G0=f+80
return
}
a:return
h:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9134398,37,8809639)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
u=0
Fn17930(m,15,524550,u,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
e:E=0
goto q
i:b= -1
goto j
k:y=Fn18720(m,b,8,9134398,388)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if y==0{goto e
}
c=y
goto l
o:C= -1
goto p
}
func Fn18910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ar,as,C,at,D,au,av,E,aw,ax,ay,az,aA,F,aB,G int32
var e,f,g,aC,H,aD,h,c,I,J,K,i,L,N,j,k int32
var O,P,l,n,Q,o,p,R,q,r,S,T,U,V,W,X int32
var Y,Z,aE,s,aa,ab,t,ac,u,v,ad,w,x,ae,y,z int32
var af,ag,A,aF,ah,ai,aj,d,B,b,ak,aG,al,aH,aI,am int32
var aJ,aK,an,aL,aM,ao,aN,aO,aP,ap,aQ,aR,aS,aT,aq,aU int32
if l0==0{goto e
}
D=0
*_i32(a,uint32(l0)+16)=D
if l1==D{goto f
}
ax= *_i32(a,uint32(l0)+4)
if ax!=2{goto b
}
ay= *_i32(a,uint32(l1)+12)
if base.B2i32(ay!=0)==0{goto b
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9123201,1127,9251656)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
F=0
Fn17930(m,15,129,F,F)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9123201,1118,9251656)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
C=0
Fn17930(m,15,786690,C,C)
a=m.M
at=m.ExcPending
if at==0{return 0
}
a:return 0
f:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9123201,1123,9251656)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=0
Fn17930(m,15,786690,E,E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return 0
b:G=1
e=0
f= *_i32(a,uint32(l1)+4)
g=f-G
aC=int32(*_u8(a,uint32(l1)+16))
if aC&4!=0{goto g
}
if f==0{goto h
}
aE= *_i32(a,uint32(l1))
s= *_i32(a,uint32(aE+g<<2))
aa=0
ab=16
t=int32(uint32(s)>>(uint(ab)%32))
if t!=0{goto i
}
ac=aa
j:if t!=0{goto k
}
u=s
l:v=int32(uint32(u)>>8)
if v!=0{goto m
}
ad=0
n:if v!=0{goto o
}
w=u
p:x=int32(uint32(w)>>4)
if x!=0{goto q
}
ae=0
r:if x!=0{goto s
}
y=w
t:z=int32(uint32(y)>>2)
if z!=0{goto u
}
af=0
v:if z!=0{goto w
}
ag=y
x:A=g<<5|base.B2i32(s!=aa)|ac|ad|ae|af+base.B2i32(1<uint32(ag))
c:aF=base.I32_div_s(A+7,int32(8))
ah= *_i32(a,uint32(l0)+4)
ai=1
aj=aF+base.B2i32(ah==ai)
if uint32(aj)<=uint32(ai){goto y
}
d=aj
z:B= *_i32(a,uint32(l0)+8)
if B==0{goto A
}
b= *_i32(a,uint32(l0)+12)
if uint32(d)<=uint32(b){goto B
}
*_i32(a,uint32(l0)+16)=d
Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9123201,1166,9251656)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aq=0
Fn17930(m,15,116,aq,aq)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
return 0
g:H= *_i32(a,uint32(l1)+8)
if 0<H{goto C
}
Y=e
D:if f!=0{goto E
}
Z=0
F:A=Z
goto c
C:aD= *_i32(a,uint32(l1))
h=aD
c=g
I=e
J=H
K=e
G:if c!=0{goto H
}
i= -1
I:L=0
N=16
j= *_i32(a,uint32(h))
k=int32(uint32(j)>>(uint(N)%32))
if k!=0{goto J
}
O=L
K:P=0
if k!=0{goto L
}
l=j
M:n=int32(uint32(l)>>8)
if n!=0{goto N
}
Q=P
O:if n!=0{goto P
}
o=l
Q:p=int32(uint32(o)>>4)
if p!=0{goto R
}
R=0
S:if p!=0{goto T
}
q=o
U:r=int32(uint32(q)>>2)
if r!=0{goto V
}
S=0
W:if r!=0{goto X
}
T=q
Y:if c!=0{goto Z
}
U=O|base.B2i32(j!=P)|Q|R|S+base.B2i32(1<uint32(T))
aa:V=(i^-1)&32+I+U
W=1
X=J-W
if X!=0{h=h+4
c=c-W
I=V
J=X
K=i
goto G
}
Y=V
goto D
H:i=K
goto I
J:O=N
goto K
L:l=k
goto M
N:Q=8
goto O
P:o=n
goto Q
R:R=4
goto S
T:q=p
goto U
V:S=2
goto W
X:T=r
goto Y
Z:U=L
goto aa
E:Z=Y
goto F
h:A=0
goto c
i:ac=ab
goto j
k:u=t
goto l
m:ad=8
goto n
o:w=v
goto p
q:ae=4
goto r
s:y=x
goto t
u:af=2
goto v
w:ag=z
goto x
y:d=G
goto z
A: *_i32(a,uint32(l0)+16)=d
return 1
B:switch ah-1{case 0:goto ab
case 1:goto ac
default:}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9123201,1159,9251656)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ap=0
Fn17930(m,15,129,ap,ap)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
return 0
d:aR= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=aR
return 1
ab:if b<0{goto ad
}
aK=Fn17320(m,l1,B,b,1,0)
a=m.M
an=aK
ae:if 0<=an{goto d
}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9123201,1154,9251656)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ao=0
Fn17930(m,15,127,ao,ao)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
return 0
ac:if b<0{goto af
}
ak=1
aG=Fn17320(m,l1,B,b,ak,ak)
a=m.M
al=aG
ag:if 0<=al{goto d
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9123201,1148,9251656)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
am=0
Fn17930(m,15,127,am,am)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
return 0
af:al= -1
goto ag
ad:an= -1
goto ae
}
func Fn19248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,I,c,g,q,d,r,J,s,i,t,u,e,v,w,f int32
var j,k,x,y,K,z,L,l,N,O,A,h,B,b,P,Q int32
var R,C,D,E,S,T,F,U,n,G,V,W,X,Y,Z,o int32
var H,aa int32
p=0
I= *_i32(a,uint32(l3))
c=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(l3))=I+c
if c!=0{goto c
}
f=p
d:j= *_i32(a,uint32(l2))
k=f&255
x=base.B2i32(k!=0)
if uint32(j)<=uint32(x){goto e
}
if k!=0{goto f
}
h=j
g:B=1
if uint32(h)<uint32(x+c+B){goto h
}
b=c
i:if b!=0{goto j
}
D=h
k:if f&255!=0{goto l
}
m:if uint32(c)<=uint32(b){goto b
}
W= *_i32(a,uint32(l2))
if W!=1{goto b
}
X= *_i32(a,uint32(l1))
Y=0
*_u8(a,uint32(X))=uint8(Y)
Z= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=Z+1
o=l2
H= -1
n:aa= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aa+H
b:return
c:g=l0
q=c
d=p
o:r=int32(*_i8(a,uint32(g)))
if uint32(r)<=127{goto p
}
s=0
q:if s!=0{e=d
goto a
}
i=int32(*_u8(a,uint32(g)))
if i==46{e=d
goto a
}
if i==95{e=d
goto a
}
if d&255!=0{goto r
}
t=39
s:if i==39{goto t
}
u=t
u:e=u
a:v=1
w=q-v
if w!=0{g=g+v
q=w
d=e
goto o
}
f=e
goto d
p:J=int32(*_u16(a,uint32(r<<1)+uint32(_consts[119])))
s=base.B2i32(7&J!=0)
goto q
r:t=d
goto s
t:u=34
goto u
e:if k!=0{goto v
}
y=0
w:o=l3
H=y
goto n
v:y=2
goto w
f:K= *_i32(a,uint32(l1))
if j!=1{goto x
}
z=0
y: *_u8(a,uint32(K))=uint8(z)
L= *_i32(a,uint32(l3))
l=1
*_i32(a,uint32(l3))=L+l
N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+l
O= *_i32(a,uint32(l2))
A=O-l
*_i32(a,uint32(l2))=A
h=A
goto g
x:z=f
goto y
h:b=h-B
goto i
j:if b!=0{goto z
}
A:Q= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=Q+b
R= *_i32(a,uint32(l2))
C=R-b
*_i32(a,uint32(l2))=C
D=C
goto k
z:P= *_i32(a,uint32(l1))
base.MemoryCopy(m,P,l0,b)
goto A
l:switch D{case 0:n=l3
G=1
goto B
case 1:E=0
goto C
default:}
E=f
C:S= *_i32(a,uint32(l1))
*_u8(a,uint32(S))=uint8(E)
T= *_i32(a,uint32(l1))
F=1
*_i32(a,uint32(l1))=T+F
U= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=U+F
n=l2
G= -1
B:V= *_i32(a,uint32(n))
*_i32(a,uint32(n))=V+G
goto m
}
func Fn19308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,q,b,r,s,t,u,v,e,w,f,x,y,z,A,B int32
var g,h,C,D,i,E,F,G,j,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,k,V,l,n,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,o,c,ag,p int32
d=0
q=m.G0
b=q-32
m.G0=b
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+12)=d
r= *_i32(a,uint32(l2))
s=Fn19065(m,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=912{goto e
}
f=Fn19352(m,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+28)=0
y=Fn19353(m,f,b+12,b+16,b+20,b+28)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto f
}
g:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9128779,558,8425436)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=0
Fn17930(m,4,149,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:c= -1
c:Fn19337(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=c
h:m.G0=b+32
return p
a:return 0
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9128779,551,8425436)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e=0
Fn17930(m,4,155,e,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
p= -1
goto h
d:n= -1
W=Fn19386(m,l,6)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<=0{c=n
goto c
}
Y= *_i32(a,uint32(b)+24)
Z= *_i32(a,uint32(b)+20)
aa=Fn19391(m,Y,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa<=0{c=n
goto c
}
ac= *_i32(a,uint32(b)+24)
ad= *_i32(a,uint32(b)+16)
ae=Fn19389(m,ac,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{goto i
}
o=1
j:c=o
goto c
k:if l3!=0{goto l
}
N=Fn18634(m,l1,b+28)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<=0{goto b
}
P= *_i32(a,uint32(b)+12)
Q= *_i32(a,uint32(P))
R= *_i32(a,uint32(b)+28)
S= *_i32(a,uint32(R))
if Q==S{l=l1
goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9128779,571,8425436)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k=0
Fn17930(m,4,158,k,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
f:A= *_i32(a,uint32(b)+20)
if A<0{goto m
}
B= *_i32(a,uint32(b)+28)
if B==1{goto k
}
g=139
h=604
n:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9128779,h,8780798)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
Fn17930(m,4,g,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto g
m:g=150
h=596
goto n
l:I= *_i32(a,uint32(b)+12)
J=Fn18451(m,l0,b+24,I,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
L= *_i32(a,uint32(b)+24)
l=L
goto d
i:o= -1
goto j
}
func Fn19583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,d,c,q,r,i,e,g,s,t,u,b,v,f,j,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,k int32
var N,l,O,P,n,Q,R,S,o,T,U,V,W,X,h int32
p=m.G0
d=p-16
m.G0=d
c=Fn17099(m,24350892)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto f
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9132534,380,8694061)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=0
Fn17930(m,34,524301,n,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:Fn17094(m,c,24350892)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
h=0
e:m.G0=d+16
return h
g:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9132534,408,8694061)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=0
Fn17930(m,34,106,o,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+12)=V
*_i32(a,uint32(d)+8)=9358681
*_i32(a,uint32(d)+4)=U
*_i32(a,uint32(d))=9358730
Fn17926(m,4,d)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return 0
f:if l2==0{goto h
}
r= *_i32(a,uint32(l2))
i=r
i:if i<=0{h=c
goto e
}
e=0
j:g=0
if l2==g{b=g
goto d
}
if e<0{b=g
goto d
}
s= *_i32(a,uint32(l2))
if s<=e{b=g
goto d
}
t= *_i32(a,uint32(l2)+4)
u= *_i32(a,uint32(t+e<<2))
b=u
d:v= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(b)+4)
j=Fn19571(m,c,l1,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<j{goto c
}
if j<0{goto b
}
x=Fn37990(m,f,8661348)
a=m.M
if x==0{goto k
}
A=Fn37990(m,f,9332133)
a=m.M
if A==0{goto l
}
D=Fn37990(m,f,9332322)
a=m.M
if D==0{goto m
}
G=Fn37990(m,f,9257114)
a=m.M
if G==0{goto n
}
J=Fn37990(m,f,8560894)
a=m.M
if J!=0{goto g
}
K=Fn19572(m,c+12,v)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto b
}
c:k=e+1
if l2==0{goto o
}
N= *_i32(a,uint32(l2))
l=N
p:if k<l{e=k
goto j
}
h=c
goto e
h:i= -1
goto i
k:y=Fn19788(m,b,c+4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
goto b
l:B=Fn19788(m,b,c+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto c
}
goto b
m:E=Fn19788(m,b,c+20)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
goto b
n:H=Fn19788(m,b,c+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto c
}
goto b
o:l= -1
goto p
}
func Fn19691(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,v,ab,ac,ad,ae,b,w,af,x,h,f,l,i,ag,ah int32
var ai,c,y,aj,ak,z,al,A,n,am,B,an,ao,ap,C,D int32
var aq,E,F,o,ar,as,G,at,H,au,p,av,e,I,J,aw int32
var K,L,ax,N,g,q,j,ay,az,aA,d,O,aB,aC,P,aD int32
var Q,r,aE,R,aF,aG,aH,S,T,aI,U,V,s,aJ,aK,W int32
var aL,X,aM,t,aN,Y,Z,aO,aa,u int32
k=0
v= *_i32(a,uint32(l0))
if v==k{goto h
}
b=v
i:w= *_i32(a,uint32(l1))
if w==0{goto j
}
af= *_i32(a,uint32(w))
x=af
k:if x<=0{goto g
}
h=k
f=k
l:l= *_i32(a,uint32(l1))
i=0
if l==i{c=i
goto c
}
if f<0{c=i
goto c
}
ag= *_i32(a,uint32(l))
if ag<=f{c=i
goto c
}
ah= *_i32(a,uint32(l)+4)
ai= *_i32(a,uint32(ah+f<<2))
c=ai
c:y= *_i32(a,uint32(c))
aj= *_i32(a,uint32(y))
if b!=aj{e=h
goto b
}
if b==0{goto m
}
n:aq= *_i32(a,uint32(c)+8)
E=base.B2i32(aq==0)
F= *_i32(a,uint32(c)+4)
if F!=0{goto o
}
H=E
p:if H==0{goto q
}
if h==2{goto r
}
au= *_i32(a,uint32(c))
p=Fn19692(m,b,l0,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if p==0{e=2
goto b
}
if p!=47{u=p
goto d
}
e=1
b:I=f+1
J= *_i32(a,uint32(l1))
if J==0{goto s
}
aw= *_i32(a,uint32(J))
K=aw
t:if I<K{h=e
f=I
goto l
}
if e!=1{goto g
}
return 47
h:ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(ab))
ad=Fn19065(m,ac)
a=m.M
ae=m.ExcPending
if ae==0{b=base.B2i32(ad==1208)
goto i
}
a:return 0
d:return u
g:L= *_i32(a,uint32(l1)+4)
if L==0{goto u
}
ax= *_i32(a,uint32(L))
N=ax
v:if 0<N{goto w
}
x:u=0
goto d
j:x= -1
goto k
m:ak= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(ak))
al= *_i32(a,uint32(y)+4)
A= *_i32(a,uint32(al))
n= *_i32(a,uint32(z)+12)
am= *_i32(a,uint32(A)+12)
B=n-am
if B!=0{goto y
}
if n==0{goto z
}
an= *_i32(a,uint32(z)+16)
ao= *_i32(a,uint32(A)+16)
ap=Fn37983(m,an,ao,n)
a=m.M
C=ap
A:D=C
B:if D!=0{e=h
goto b
}
goto n
y:C=B
goto A
z:D=0
goto B
o:o=Fn17003(m,F,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if o!=0{goto C
}
D:G=0
E:Fn17307(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
H=G
goto p
C:as= *_i32(a,uint32(o)+4)
if as==0{G=E
goto E
}
goto D
q:return 49
r:e=2
goto b
s:K= -1
goto t
u:N= -1
goto v
w:g=0
F:q= *_i32(a,uint32(l1)+4)
j=0
if q==j{d=j
goto e
}
if g<0{d=j
goto e
}
ay= *_i32(a,uint32(q))
if ay<=g{d=j
goto e
}
az= *_i32(a,uint32(q)+4)
aA= *_i32(a,uint32(az+g<<2))
d=aA
e:O= *_i32(a,uint32(d))
aB= *_i32(a,uint32(O))
if b!=aB{goto f
}
if b==0{goto G
}
H:aI= *_i32(a,uint32(d)+8)
U=base.B2i32(aI==0)
V= *_i32(a,uint32(d)+4)
if V!=0{goto I
}
X=U
J:if X==0{goto K
}
aM= *_i32(a,uint32(d))
t=Fn19692(m,b,l0,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if t==47{goto f
}
if t!=0{u=t
goto d
}
return 48
f:Y=g+1
Z= *_i32(a,uint32(l1)+4)
if Z==0{goto L
}
aO= *_i32(a,uint32(Z))
aa=aO
M:if Y<aa{g=Y
goto F
}
goto x
G:aC= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(aC))
aD= *_i32(a,uint32(O)+4)
Q= *_i32(a,uint32(aD))
r= *_i32(a,uint32(P)+12)
aE= *_i32(a,uint32(Q)+12)
R=r-aE
if R!=0{goto N
}
if r==0{goto O
}
aF= *_i32(a,uint32(P)+16)
aG= *_i32(a,uint32(Q)+16)
aH=Fn37983(m,aF,aG,r)
a=m.M
S=aH
P:T=S
Q:if T!=0{goto f
}
goto H
N:S=R
goto P
O:T=0
goto Q
I:s=Fn17003(m,V,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if s!=0{goto R
}
S:W=0
T:Fn17307(m,s)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
X=W
goto J
R:aK= *_i32(a,uint32(s)+4)
if aK==0{W=U
goto T
}
goto S
K:return 49
L:aa= -1
goto M
}
func Fn19738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,k,b,g,f,l,i,n,o,j,p,q,h,r,s,t int32
var e,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,d int32
c=0
k=m.G0
b=k-80
m.G0=b
g=l3+4
f=c
f:if l1==0{goto g
}
l= *_i32(a,uint32(l1))
i=l
h:if i<=f{goto i
}
if f==0{goto d
}
n=Fn17213(m,l2,9843598)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 0<n{goto d
}
d=c
b:m.G0=b+80
return d
g:i= -1
goto h
i:d=1
goto b
d: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
j=f+1
*_i32(a,uint32(b)+72)=j
p=Fn17237(m,l2,9792728,b- -64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{d=c
goto b
}
h=0
if l1==h{e=h
goto c
}
if f<0{e=h
goto c
}
r= *_i32(a,uint32(l1))
if r<=f{e=h
goto c
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(s+f<<2))
e=t
c: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=g
u=Fn17237(m,l2,9613991,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{d=c
goto b
}
w= *_i32(a,uint32(e))
x=Fn19745(m,l2,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{d=c
goto b
}
z=Fn17213(m,l2,9843598)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<=0{d=c
goto b
}
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=g
B=Fn17237(m,l2,9612843,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<=0{d=c
goto b
}
D= *_i32(a,uint32(e)+4)
E=Fn19745(m,l2,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<=0{d=c
goto b
}
G= *_i32(a,uint32(e)+8)
if G!=0{goto j
}
k:P= *_i32(a,uint32(e)+12)
if P!=0{goto l
}
e:X=Fn17213(m,l2,9843598)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==1{f=j
goto f
}
d=c
goto b
a:return 0
j:H=Fn17213(m,l2,9843598)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{d=c
goto b
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=g
J=Fn17237(m,l2,9361158,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<=0{d=c
goto b
}
L= *_i32(a,uint32(e)+8)
N=Fn19524(m,l2,L,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{d=c
goto b
}
goto k
l:Q=Fn17213(m,l2,9843598)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<=0{d=c
goto b
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=g
S=Fn17237(m,l2,9792239,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<=0{d=c
goto b
}
U= *_i32(a,uint32(e)+12)
V=Fn19803(m,l2,U,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<=0{d=c
goto b
}
goto e
goto e
}
func Fn20532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,i,t,u,v,w,x,j,y,z,A,B,k,C,l int32
var D,E,F,G,d,H,n,I,J,K,L,e,N,o,p,O int32
var P,q,Q,r,R,S,f,T,U,V,g,W,X,Y,h,Z int32
var c int32
s=m.G0
b=s-16
m.G0=b
i= *_i32(a,uint32(l1))
if i!=0{goto e
}
f:j= *_i32(a,uint32(l1)+8)
if j!=0{goto g
}
h:l= *_i32(a,uint32(l1)+12)
if l==0{goto c
}
D=Fn18900(m,l,l0+84)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto c
}
Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9125473,634,8567821)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=0
Fn17930(m,57,103,d,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=d
b:m.G0=b+16
return c
i:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9125473,626,8567821)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=0
Fn17930(m,57,103,h,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=h
goto b
j:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9125473,616,8567821)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=0
Fn17930(m,57,103,g,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=g
goto b
e:t=Fn18900(m,i,b+12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto j
}
v=int32(*_u8(a,uint32(l0)+80))
w= *_i32(a,uint32(b)+12)
x=v&254|base.B2i32(w!=0)
*_u8(a,uint32(l0)+80)=uint8(x)
goto f
a:return 0
g:y=Fn18900(m,j,b+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto i
}
A=int32(*_u8(a,uint32(l0)+80))
B= *_i32(a,uint32(b)+8)
if B!=0{goto k
}
k=0
l:C=A&127|k
*_u8(a,uint32(l0)+80)=uint8(C)
goto h
k:k= -128
goto l
c:n= *_i32(a,uint32(l1)+16)
if n==0{goto d
}
I=Fn18900(m,n,l0+96)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto d
}
Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9125473,641,8567821)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=0
Fn17930(m,57,103,e,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=e
goto b
d:o=1
p= *_i32(a,uint32(l1)+4)
if p==0{c=o
goto b
}
O=Fn18900(m,p,b+4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto m
}
r=650
n:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9125473,r,8567821)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=0
Fn17930(m,57,103,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=f
goto b
o: *_i32(a,uint32(l0)+108)=q
c=o
goto b
m:q= *_i32(a,uint32(b)+4)
Q= *_i32(a,uint32(l0)+68)
if uint32(q)<=uint32(Q-1){goto o
}
r=654
goto n
}
func Fn21702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,e,q,f,r,s,t,u,v,i,w,x,y,z,j,A int32
var g,d,B,C,D,E,c,F,k,G,H,I,l,J,K,L int32
var N,h,O,P,n,Q,R,S,T,U,V,W,X,o,Y,b int32
p=m.G0
e=p-32
m.G0=e
q= *_i32(a,uint32(l0)+16)
if q==1{goto c
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9126375,675,8893284)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
o=0
Fn17930(m,57,125,o,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b= -2
b:m.G0=e+32
return b
c:f= *_i32(a,uint32(l0)+36)
if l1==0{goto d
}
s= *_i32(a,uint32(l2))
t= *_i32(a,uint32(f)+16)
if uint32(s)<uint32(t){goto e
}
x= *_i32(a,uint32(f)+20)
if x!=l4{goto f
}
g= *_i32(a,uint32(l0))
d=e+12
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=l4
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=9137268
B= *_i32(a,uint32(l0)+8)
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+76)
E= *_i32(a,uint32(l0)+12)
c=Fn18342(m,B,D,1,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c!=0{goto g
}
h:l=0
Fn18343(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=l
goto b
d:r= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l2))=r
b=1
goto b
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9126375,622,8695925)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,57,142,8795603,i)
a=m.M
w=m.ExcPending
if w==0{b=i
goto b
}
a:return 0
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9126375,626,8695925)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
Fn17930(m,57,158,8417222,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=j
goto b
i:if g!=0{goto j
}
k:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9126375,153,8413069)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=0
Fn17930(m,57,220,h,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18343(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=h
goto b
g:k=0
G=Fn18347(m,c,e+12,k,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<G{goto i
}
Fn18343(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto h
l:n= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
R=Fn21700(m,l0,l1,n,c,n,Q,l3,g+9)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto m
}
U= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l2))=U
Fn18343(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=1
goto b
j:K=int32(*_u8(a,uint32(g)+8))
if K&1!=0{goto l
}
goto k
m:Fn18343(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=0
goto b
}
func Fn21796(m*base.Module,l0 int32)int32{a:=m.M
var e,b,r,g,s,t,h,u,v,i,w,x,j,y,z,k int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,l,P int32
var Q,n,R,S,T,o,U,V,W,f,X,Y,p,Z,aa,ab int32
var q,c,d,ac,ad int32
e=0
b=Fn18877(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto f
}
g= *_i32(a,uint32(l0)+8)
if g==0{goto d
}
s=Fn18885(m,b,8857443,g,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto d
}
c=0
d=e
c:Fn18935(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn18878(m,b)
a=m.M
ad=m.ExcPending
if ad==0{return d
}
a:return 0
f:return 0
d:h= *_i32(a,uint32(l0)+12)
if h==0{goto g
}
u=Fn18885(m,b,8525067,h,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{c=0
d=e
goto c
}
g:i= *_i32(a,uint32(l0)+4)
if i!=0{goto h
}
j= *_i32(a,uint32(l0)+20)
if j==0{goto b
}
y=Fn18885(m,b,8916760,j,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto i
}
k= *_i32(a,uint32(l0)+24)
if k==0{goto b
}
A= *_i32(a,uint32(l0)+28)
if A==0{goto b
}
B= *_i32(a,uint32(l0)+32)
if B==0{goto b
}
C= *_i32(a,uint32(l0)+36)
if C==0{goto b
}
D=Fn18882(m,b,8696614,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
F= *_i32(a,uint32(l0)+28)
G=Fn18882(m,b,9154951,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
I= *_i32(a,uint32(l0)+32)
J=Fn18882(m,b,9140555,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
L= *_i32(a,uint32(l0)+36)
N=Fn18882(m,b,8671881,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto b
}
l= *_i32(a,uint32(l0)+40)
if l!=0{goto j
}
k:n= *_i32(a,uint32(l0)+48)
if n!=0{goto l
}
e:o= *_i32(a,uint32(l0)+44)
if o==0{goto b
}
U= *_i32(a,uint32(l0)+52)
V=Fn18886(m,b,8642778,o,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
m:f=Fn18887(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if f==0{goto b
}
Y= *_i32(a,uint32(l0))
p=Fn17788(m,f,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if p==0{c=f
d=0
goto c
}
aa= *_i32(a,uint32(l0)+68)
Fn17755(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+68)=p
c=f
d=1
goto c
b:q=0
c=q
d=q
goto c
h:w=Fn18885(m,b,8687675,i,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto m
}
c=0
d=e
goto c
i:c=0
d=e
goto c
j:P=Fn18882(m,b,8640207,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto b
}
goto k
l:R= *_i32(a,uint32(l0)+56)
S=Fn18886(m,b,9072615,n,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto b
}
goto e
goto e
}
func Fn21831(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,y,e,p,q,f,h,i,k,l,j,z,A,B,r,C int32
var D,E,n,c,d,o,s,t,F,G,H,I,J,K,L,N int32
var O,u,P,v,Q,R,w,x,S,b int32
g=0
y=m.G0
e=y-16
m.G0=e
if l0==g{b=g
goto a
}
p=1
if l1==0{b=p
goto a
}
q= *_i32(a,uint32(l1))
if q==0{b=p
goto a
}
f=l1
h=0
i=q
k=g
l=g
j=g
g:z=int32(*_u8(a,uint32(i)))
switch z-101{case 0:goto h
default:n=h
c=k
d=l
o=j
case 11:goto i
}
c:s=f+20
t= *_i32(a,uint32(s))
if t!=0{f=s
h=n
i=t
k=c
l=d
j=o
goto g
}
if c!=0{goto j
}
k:u=1
if d==0{b=u
goto a
}
P= *_i32(a,uint32(d)+4)
if P==4{goto l
}
b=0
a:m.G0=e+16
return b
l:v= *_i32(a,uint32(d)+8)
Q= *_i32(a,uint32(l0)+4)
Fn18829(m,Q,9121762,427)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
w=0
*_i32(a,uint32(l0)+4)=w
if v==w{b=u
goto a
}
x=Fn18840(m,v,9121762,430)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(l0)+4)=x
b=base.B2i32(x!=0)
goto a
d:b=0
goto a
e:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
Fn17929(m,9109731,r,8675690)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
*_i32(a,uint32(e))=i
Fn17930(m,57,252,9040380,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
goto d
m:if j==0{n=h
c=k
d=f
o=f
goto c
}
r=484
goto e
f:n=h
c=k
d=l
o=j
goto c
i:B=Fn37990(m,8594314,i+1)
a=m.M
if B==0{goto m
}
goto f
h:A=Fn37990(m,8414208,i+1)
a=m.M
if A!=0{goto f
}
if h==0{n=f
c=f
d=l
o=j
goto c
}
r=473
goto e
b:return 0
j: *_i32(a,uint32(e)+12)=l0+9
F= *_i32(a,uint32(c)+12)
G= *_i32(a,uint32(l0)+72)
if F!=G{goto d
}
H=Fn18914(m,c,e+12,57,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H==0{goto d
}
J= *_i32(a,uint32(l0)+68)
K= *_i32(a,uint32(l0)+72)
Fn18831(m,J,K,9121762,452)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l0)+68)=0
N=int32(*_u8(a,uint32(l0)+8))
O=N|1
*_u8(a,uint32(l0)+8)=uint8(O)
goto k
}
func Fn21931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,b,l,e,d,i,f,g,j,r,s,h,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,n,S,T,U,o,V,W,k,X,Y,p int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int64
q=m.G0
c=q-80
m.G0=c
if l1!=4{k=0
goto c
}
b= *_i32(a,uint32(l0))
l=0
*_i32(a,uint32(l0))=l
e= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+124)=l
if e!=0{goto i
}
v= *_i32(a,uint32(b)+48)
if v==0{goto d
}
w=Fn20916(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto b
}
d:O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+4)
Fn18836(m,e,P,9121808,537)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn18832(m,c+16,64)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p=b
j:m.G0=c+80
return p
c:Fn18832(m,c+16,64)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn20907(m,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=0
goto j
b:o= *_i32(a,uint32(b))
if o==0{k=b
goto c
}
V= *_i32(a,uint32(o)+4)
Fn18836(m,e,V,9121808,544)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
k=b
goto c
e:S= *_i32(a,uint32(b))
T= *_i32(a,uint32(S))
*_i32(a,uint32(c))=T
Fn17930(m,57,158,n,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
f:y= *_i32(a,uint32(b)+48)
if y==0{goto g
}
z=int32(*_u8(a,uint32(b)+52))
if z&4==0{goto g
}
A=Fn20916(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
C=Fn21932(m,e,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto d
}
goto b
i:d=c+16
i=0
if b==i{j=i
goto h
}
f= *_i32(a,uint32(b)+48)
if f==0{j=i
goto h
}
Z= *_i64(a,uint32(f)+24)
*_i64(a,uint32(d)+24)=Z
aa= *_i64(a,uint32(f)+16)
*_i64(a,uint32(d)+16)=aa
ab= *_i64(a,uint32(f)+8)
*_i64(a,uint32(d)+8)=ab
ac= *_i64(a,uint32(f))
*_i64(a,uint32(d))=ac
g= *_i32(a,uint32(b)+44)
ad= *_i64(a,uint32(g)+8)
*_i64(a,uint32(d)+40)=ad
ae= *_i64(a,uint32(g)+16)
*_i64(a,uint32(d)+48)=ae
af= *_i64(a,uint32(g)+24)
*_i64(a,uint32(d)+56)=af
ag= *_i64(a,uint32(g))
*_i64(a,uint32(d)+32)=ag
j=1
h:if j==0{goto f
}
ah= *_i64(a,uint32(c)+48)
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+4)
h=e+s-32
ai= *_i64(a,uint32(h))
aj= *_i64(a,uint32(c+56))
ak= *_i64(a,uint32(h+8))
al= *_i64(a,uint32(c- -64))
am= *_i64(a,uint32(h+16))
an= *_i64(a,uint32(c+72))
ao= *_i64(a,uint32(h+24))
if ah^ai|(aj^ak)|(al^am|(an^ao))==0{goto f
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9121808,361,9072275)
a=m.M
u=m.ExcPending
if u==0{n=9072479
goto e
}
a:return 0
g:E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+4)
G=Fn20915(m,e,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto k
}
K= *_i32(a,uint32(b)+52)
L=Fn21924(m,b,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
goto d
k:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9121808,529,9077730)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=8415130
goto e
}
func Fn22626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var al,H,d,am,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,I,J,ac,ad,ae,C,K,b,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,l,e,c,aD,f,aE,g int32
var aF,h,i,aG,aH,aI,n,aJ,aK,aL,aM,o,aN,aO,aP,aQ int32
var p,aR,aS,aT,aU,q,aV,aW,aX,aY,r,aZ,a0,a1,a2,s int32
var a3,a4,a5,a6,t,a7,a8,a9,ba,u,bb,bc,bd,be,v,bf int32
var bg,bh,bi,w,bj,bk,bl,bm,x,bn,bo,bp,bq,y,br,bs int32
var bt,bu,z,bv,bw,bx,by,A,bz,bA,bB,bC,B,bD,bE,bF int32
var bG,bH,bI,D,af,ag,E,F,j,k,L,bJ,bK,bL,G,N int32
var ah,ai,bM,aj,bN,ak,bO,bP,bQ,bR,O int32
al=m.G0
H=16
d=al-H
m.G0=d
am= *_i32(a,uint32(l5))
P=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(d)+15)=uint8(P)
Q=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(d)+14)=uint8(Q)
R=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(d)+13)=uint8(R)
S=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(d)+12)=uint8(S)
T=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(d)+11)=uint8(T)
U=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(d)+10)=uint8(U)
V=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(d)+9)=uint8(V)
W=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(d)+8)=uint8(W)
X=24
Y=8
Z=P|(R<<(uint(H)%32)|S<<(uint(X)%32)|Q<<(uint(Y)%32))
*_i32(a,uint32(d)+4)=Z
aa=T|(V<<(uint(H)%32)|W<<(uint(X)%32)|U<<(uint(Y)%32))
*_i32(a,uint32(d))=aa
ab=am&7
if l2==0{O=ab
}else{I=l0
J=l1
ac=l2
ad=Z
ae=aa
C=ab
K=0
for{if C==0{b=l3+72
an= *_i32(a,uint32(l3)+60)
ao= *_i32(a,uint32(l3)+56)
ap= *_i32(a,uint32(l3)+52)
aq= *_i32(a,uint32(l3)+48)
ar= *_i32(a,uint32(l3)+44)
as= *_i32(a,uint32(l3)+40)
at= *_i32(a,uint32(l3)+36)
au= *_i32(a,uint32(l3)+32)
av= *_i32(a,uint32(l3)+28)
aw= *_i32(a,uint32(l3)+24)
ax= *_i32(a,uint32(l3)+20)
ay= *_i32(a,uint32(l3)+16)
az= *_i32(a,uint32(l3)+12)
aA= *_i32(a,uint32(l3)+8)
aB= *_i32(a,uint32(l3))
aC= *_i32(a,uint32(d))
l=aB^aC
e=14
c=1020
aD= *_i32(a,uint32(b+int32(uint32(l)>>(uint(e)%32))&c)+1024)
f=22
aE= *_i32(a,uint32(b+int32(uint32(l)>>(uint(f)%32))&c))
g=6
aF= *_i32(a,uint32(b+int32(uint32(l)>>(uint(g)%32))&c)+2048)
h=255
i=2
aG= *_i32(a,uint32(b+l&h<<(uint(i)%32))+3072)
aH= *_i32(a,uint32(l3)+4)
aI= *_i32(a,uint32(d)+4)
n=aD+aE^aF+aG^(aH^aI)
aJ= *_i32(a,uint32(b+int32(uint32(n)>>(uint(e)%32))&c)+1024)
aK= *_i32(a,uint32(b+int32(uint32(n)>>(uint(f)%32))&c))
aL= *_i32(a,uint32(b+int32(uint32(n)>>(uint(g)%32))&c)+2048)
aM= *_i32(a,uint32(b+n&h<<(uint(i)%32))+3072)
o=aA^(aJ+aK^aL+aM)^l
aN= *_i32(a,uint32(b+int32(uint32(o)>>(uint(e)%32))&c)+1024)
aO= *_i32(a,uint32(b+int32(uint32(o)>>(uint(f)%32))&c))
aP= *_i32(a,uint32(b+int32(uint32(o)>>(uint(g)%32))&c)+2048)
aQ= *_i32(a,uint32(b+o&h<<(uint(i)%32))+3072)
p=az^(aN+aO^aP+aQ)^n
aR= *_i32(a,uint32(b+int32(uint32(p)>>(uint(e)%32))&c)+1024)
aS= *_i32(a,uint32(b+int32(uint32(p)>>(uint(f)%32))&c))
aT= *_i32(a,uint32(b+int32(uint32(p)>>(uint(g)%32))&c)+2048)
aU= *_i32(a,uint32(b+p&h<<(uint(i)%32))+3072)
q=ay^(aR+aS^aT+aU)^o
aV= *_i32(a,uint32(b+int32(uint32(q)>>(uint(e)%32))&c)+1024)
aW= *_i32(a,uint32(b+int32(uint32(q)>>(uint(f)%32))&c))
aX= *_i32(a,uint32(b+int32(uint32(q)>>(uint(g)%32))&c)+2048)
aY= *_i32(a,uint32(b+q&h<<(uint(i)%32))+3072)
r=ax^(aV+aW^aX+aY)^p
aZ= *_i32(a,uint32(b+int32(uint32(r)>>(uint(e)%32))&c)+1024)
a0= *_i32(a,uint32(b+int32(uint32(r)>>(uint(f)%32))&c))
a1= *_i32(a,uint32(b+int32(uint32(r)>>(uint(g)%32))&c)+2048)
a2= *_i32(a,uint32(b+r&h<<(uint(i)%32))+3072)
s=aw^(aZ+a0^a1+a2)^q
a3= *_i32(a,uint32(b+int32(uint32(s)>>(uint(e)%32))&c)+1024)
a4= *_i32(a,uint32(b+int32(uint32(s)>>(uint(f)%32))&c))
a5= *_i32(a,uint32(b+int32(uint32(s)>>(uint(g)%32))&c)+2048)
a6= *_i32(a,uint32(b+s&h<<(uint(i)%32))+3072)
t=av^(a3+a4^a5+a6)^r
a7= *_i32(a,uint32(b+int32(uint32(t)>>(uint(e)%32))&c)+1024)
a8= *_i32(a,uint32(b+int32(uint32(t)>>(uint(f)%32))&c))
a9= *_i32(a,uint32(b+int32(uint32(t)>>(uint(g)%32))&c)+2048)
ba= *_i32(a,uint32(b+t&h<<(uint(i)%32))+3072)
u=au^(a7+a8^a9+ba)^s
bb= *_i32(a,uint32(b+int32(uint32(u)>>(uint(e)%32))&c)+1024)
bc= *_i32(a,uint32(b+int32(uint32(u)>>(uint(f)%32))&c))
bd= *_i32(a,uint32(b+int32(uint32(u)>>(uint(g)%32))&c)+2048)
be= *_i32(a,uint32(b+u&h<<(uint(i)%32))+3072)
v=at^(bb+bc^bd+be)^t
bf= *_i32(a,uint32(b+int32(uint32(v)>>(uint(e)%32))&c)+1024)
bg= *_i32(a,uint32(b+int32(uint32(v)>>(uint(f)%32))&c))
bh= *_i32(a,uint32(b+int32(uint32(v)>>(uint(g)%32))&c)+2048)
bi= *_i32(a,uint32(b+v&h<<(uint(i)%32))+3072)
w=as^(bf+bg^bh+bi)^u
bj= *_i32(a,uint32(b+int32(uint32(w)>>(uint(e)%32))&c)+1024)
bk= *_i32(a,uint32(b+int32(uint32(w)>>(uint(f)%32))&c))
bl= *_i32(a,uint32(b+int32(uint32(w)>>(uint(g)%32))&c)+2048)
bm= *_i32(a,uint32(b+w&h<<(uint(i)%32))+3072)
x=ar^(bj+bk^bl+bm)^v
bn= *_i32(a,uint32(b+int32(uint32(x)>>(uint(e)%32))&c)+1024)
bo= *_i32(a,uint32(b+int32(uint32(x)>>(uint(f)%32))&c))
bp= *_i32(a,uint32(b+int32(uint32(x)>>(uint(g)%32))&c)+2048)
bq= *_i32(a,uint32(b+x&h<<(uint(i)%32))+3072)
y=aq^(bn+bo^bp+bq)^w
br= *_i32(a,uint32(b+int32(uint32(y)>>(uint(e)%32))&c)+1024)
bs= *_i32(a,uint32(b+int32(uint32(y)>>(uint(f)%32))&c))
bt= *_i32(a,uint32(b+int32(uint32(y)>>(uint(g)%32))&c)+2048)
bu= *_i32(a,uint32(b+y&h<<(uint(i)%32))+3072)
z=ap^(br+bs^bt+bu)^x
bv= *_i32(a,uint32(b+int32(uint32(z)>>(uint(e)%32))&c)+1024)
bw= *_i32(a,uint32(b+int32(uint32(z)>>(uint(f)%32))&c))
bx= *_i32(a,uint32(b+int32(uint32(z)>>(uint(g)%32))&c)+2048)
by= *_i32(a,uint32(b+z&h<<(uint(i)%32))+3072)
A=ao^(bv+bw^bx+by)^y
bz= *_i32(a,uint32(b+int32(uint32(A)>>(uint(e)%32))&c)+1024)
bA= *_i32(a,uint32(b+int32(uint32(A)>>(uint(f)%32))&c))
bB= *_i32(a,uint32(b+int32(uint32(A)>>(uint(g)%32))&c)+2048)
bC= *_i32(a,uint32(b+A&h<<(uint(i)%32))+3072)
B=an^(bz+bA^bB+bC)^z
bD= *_i32(a,uint32(b+B&h<<(uint(i)%32))+3072)
bE= *_i32(a,uint32(b+int32(uint32(B)>>(uint(g)%32))&c)+2048)
bF= *_i32(a,uint32(b+int32(uint32(B)>>(uint(e)%32))&c)+1024)
bG= *_i32(a,uint32(b+int32(uint32(B)>>(uint(f)%32))&c))
bH= *_i32(a,uint32(l3)+64)
bI= *_i32(a,uint32(l3)+68)
*_i32(a,uint32(d))=bI^B
*_i32(a,uint32(d)+4)=bH^(bD+(bE^(bG+bF)))^A
D= *_i32(a,uint32(d))
af=16
ag= -16711936
E=8
*_i32(a,uint32(d)+8)=int32(uint32((D^base.I32_rotr(D,af))&ag)>>(uint(E)%32))^base.I32_rotr(D,E)
F= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=int32(uint32((F^base.I32_rotr(F,af))&ag)>>(uint(E)%32))^base.I32_rotr(F,E)
j=F
k=D
L=K+1
}else{j=ad
k=ae
L=K
}
bJ=int32(*_u8(a,uint32(d+8+C)))
bK=int32(*_u8(a,uint32(I)))
bL=bJ^bK
*_u8(a,uint32(J))=uint8(bL)
G=1
N=(C+G)&7
ah=ac-G
if ah!=0{I=I+G
J=J+G
ac=ah
ad=j
ae=k
C=N
K=L
continue
}
break
break
}
if L==0{O=N
}else{*_u8(a,uint32(l4)+7)=uint8(j)
*_u8(a,uint32(l4)+3)=uint8(k)
ai=8
bM=int32(uint32(j)>>(uint(ai)%32))
*_u8(a,uint32(l4)+6)=uint8(bM)
aj=16
bN=int32(uint32(j)>>(uint(aj)%32))
*_u8(a,uint32(l4)+5)=uint8(bN)
ak=24
bO=int32(uint32(j)>>(uint(ak)%32))
*_u8(a,uint32(l4)+4)=uint8(bO)
bP=int32(uint32(k)>>(uint(ai)%32))
*_u8(a,uint32(l4)+2)=uint8(bP)
bQ=int32(uint32(k)>>(uint(aj)%32))
*_u8(a,uint32(l4)+1)=uint8(bQ)
bR=int32(uint32(k)>>(uint(ak)%32))
*_u8(a,uint32(l4))=uint8(bR)
O=N
}
}
*_i32(a,uint32(l5))=O
m.G0=d+16
return
}
func Fn22627(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dz,x,b,do,dp,c7,di,dj,dq,dA,dr,dk,dB,dC,ds,dl int32
var dD,dt,dm,dE,du,dv,dw,c8,c,dF,dG,dH,dI,dJ,dK,dL int32
var dM,dN,dO,dP,dQ,dR,dS,dT,dU,ax,y,n,dV,z,dW,A int32
var dX,B,C,dY,dZ,d0,ay,d1,d2,d3,d4,az,d5,d6,d7,d8 int32
var aA,d9,ea,eb,ec,aB,ed,ee,ef,eg,aC,eh,ei,ej,ek,aD int32
var el,em,en,eo,aE,ep,eq,er,es,aF,et,eu,ev,ew,aG,ex int32
var ey,ez,eA,aH,eB,eC,eD,eE,aI,eF,eG,eH,eI,aJ,eJ,eK int32
var eL,eM,aK,eN,eO,eP,eQ,aL,eR,eS,eT,eU,aM,eV,eW,eX int32
var eY,eZ,e0,c9,d,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ff,fg,aN,D,o,fh,E,fi,F,fj,G,H,fk int32
var fl,fm,aO,fn,fo,fp,fq,aP,fr,fs,ft,fu,aQ,fv,fw,fx int32
var fy,aR,fz,fA,fB,fC,aS,fD,fE,fF,fG,aT,fH,fI,fJ,fK int32
var aU,fL,fM,fN,fO,aV,fP,fQ,fR,fS,aW,fT,fU,fV,fW,aX int32
var fX,fY,fZ,f0,aY,f1,f2,f3,f4,aZ,f5,f6,f7,f8,a0,f9 int32
var ga,gb,gc,a1,gd,ge,gf,gg,a2,gh,gi,gj,gk,gl,gm,da int32
var e,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC int32
var gD,a3,I,p,gE,J,gF,K,gG,L,N,gH,gI,gJ,a4,gK int32
var gL,gM,gN,a5,gO,gP,gQ,gR,a6,gS,gT,gU,gV,a7,gW,gX int32
var gY,gZ,a8,g0,g1,g2,g3,a9,g4,g5,g6,g7,ba,g8,g9,ha int32
var hb,bb,hc,hd,he,hf,bc,hg,hh,hi,hj,bd,hk,hl,hm,hn int32
var be,ho,hp,hq,hr,bf,hs,ht,hu,hv,bg,hw,hx,hy,hz,bh int32
var hA,hB,hC,hD,bi,hE,hF,hG,hH,hI,hJ,db,f,hK,hL,hM int32
var hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW,hX,hY,hZ,bj,O,q int32
var h0,P,h1,Q,h2,R,S,h3,h4,h5,bk,h6,h7,h8,h9,bl int32
var ia,ib,ic,id,bm,ie,ig,ih,ii,bn,ij,ik,il,im,bo,in int32
var io,ip,iq,bp,ir,is,it,iu,bq,iv,iw,ix,iy,br,iz,iA int32
var iB,iC,bs,iD,iE,iF,iG,bt,iH,iI,iJ,iK,bu,iL,iM,iN int32
var iO,bv,iP,iQ,iR,iS,bw,iT,iU,iV,iW,bx,iX,iY,iZ,i0 int32
var by,i1,i2,i3,i4,i5,i6,dc,g,i7,i8,i9,ja,jb,jc,jd int32
var je,jf,jg,jh,ji,jj,jk,jl,jm,bz,T,r,jn,U,jo,V int32
var jp,W,X,jq,jr,js,bA,jt,ju,jv,jw,bB,jx,jy,jz,jA int32
var bC,jB,jC,jD,jE,bD,jF,jG,jH,jI,bE,jJ,jK,jL,jM,bF int32
var jN,jO,jP,jQ,bG,jR,jS,jT,jU,bH,jV,jW,jX,jY,bI,jZ int32
var j0,j1,j2,bJ,j3,j4,j5,j6,bK,j7,j8,j9,ka,bL,kb,kc int32
var kd,ke,bM,kf,kg,kh,ki,bN,kj,kk,kl,km,bO,kn,ko,kp int32
var kq,kr,ks,dd,h,kt,ku,kv,kw,kx,ky,kz,kA,kB,kC,kD int32
var kE,kF,kG,kH,kI,bP,Y,s,kJ,Z,kK,aa,kL,ab,ac,kM int32
var kN,kO,bQ,kP,kQ,kR,kS,bR,kT,kU,kV,kW,bS,kX,kY,kZ int32
var k0,bT,k1,k2,k3,k4,bU,k5,k6,k7,k8,bV,k9,la,lb,lc int32
var bW,ld,le,lf,lg,bX,lh,li,lj,lk,bY,ll,lm,ln,lo,bZ int32
var lp,lq,lr,ls,b0,lt,lu,lv,lw,b1,lx,ly,lz,lA,b2,lB int32
var lC,lD,lE,b3,lF,lG,lH,lI,b4,lJ,lK,lL,lM,lN,lO,de int32
var i,lP,lQ,lR,lS,lT,lU,lV,lW,lX,lY,lZ,l3,l4,l5,l6 int32
var l7,b5,ad,t,l8,ae,l9,af,ma,ag,ah,mb,mc,md,b6,me int32
var mf,mg,mh,b7,mi,mj,mk,ml,b8,mm,mn,mo,mp,b9,mq,mr int32
var ms,mt,ca,mu,mv,mw,mx,cb,my,mz,mA,mB,cc,mC,mD,mE int32
var mF,cd,mG,mH,mI,mJ,ce,mK,mL,mM,mN,cf,mO,mP,mQ,mR int32
var cg,mS,mT,mU,mV,ch,mW,mX,mY,mZ,ci,m0,m1,m2,m3,cj int32
var m4,m5,m6,m7,ck,m8,m9,na,nb,nc,nd,df,j,ne,nf,ng int32
var nh,ni,nj,nk,nl,nm,nn,no,np,nq,nr,ns,nt,cl,ai,u int32
var nu,aj,nv,ak,nw,al,am,nx,ny,nz,cm,nA,nB,nC,nD,cn int32
var nE,nF,nG,nH,co,nI,nJ,nK,nL,cp,nM,nN,nO,nP,cq,nQ int32
var nR,nS,nT,cr,nU,nV,nW,nX,cs,nY,nZ,n0,n1,ct,n2,n3 int32
var n4,n5,cu,n6,n7,n8,n9,cv,oa,ob,oc,od,cw,oe,of,og int32
var oh,cx,oi,oj,ok,ol,cy,om,on,oo,op,cz,oq,or,os,ot int32
var cA,ou,ov,ow,ox,oy,oz,dg,k,oA,oB,oC,oD,oE,oF,oG int32
var oH,oI,oJ,oK,oL,oM,oN,oO,oP,cB,an,v,oQ,ao,oR,ap int32
var oS,aq,ar,oT,oU,oV,cC,oW,oX,oY,oZ,cD,o0,o1,o2,o3 int32
var cE,o4,o5,o6,o7,cF,o8,o9,pa,pb,cG,pc,pd,pe,pf,cH int32
var pg,ph,pi,pj,cI,pk,pl,pm,pn,cJ,po,pp,pq,pr,cK,ps int32
var pt,pu,pv,cL,pw,px,py,pz,cM,pA,pB,pC,pD,cN,pE,pF int32
var pG,pH,cO,pI,pJ,pK,pL,cP,pM,pN,pO,pP,cQ,pQ,pR,pS int32
var pT,pU,pV,dn,dx,dh,l,pW,pX,pY,pZ,p0,p1,p2,p3,p4 int32
var p5,p6,p7,p8,p9,qa,qb,cR,as,w,qc,at,qd,au,qe,av int32
var aw,qf,qg,qh,cS,qi,qj,qk,ql,cT,qm,qn,qo,qp,cU,qq int32
var qr,qs,qt,cV,qu,qv,qw,qx,cW,qy,qz,qA,qB,cX,qC,qD int32
var qE,qF,cY,qG,qH,qI,qJ,cZ,qK,qL,qM,qN,c0,qO,qP,qQ int32
var qR,c1,qS,qT,qU,qV,c2,qW,qX,qY,qZ,c3,q0,q1,q2,q3 int32
var c4,q4,q5,q6,q7,c5,q8,q9,ra,rb,c6,rc,rd,re,rf,rg int32
var rh,dy int32
var ri,rj,rk,rl,rm,rn,ro,rp,rq,rr int64
dz=m.G0
x=dz-16
m.G0=x
b=l0+128
base.MemoryCopy(m,b,int32(24518824),int32(4168))
do=72
if do<=l2{dp=do
}else{dp=l2
}
c7=l1+dp
di=l1
dj=0
for{dq=b+dj
dA= *_i32(a,uint32(dq))
dr=di+1
if uint32(dr)<uint32(c7){dk=dr
}else{dk=l1
}
dB=int32(*_u8(a,uint32(dk)))
dC=int32(*_u8(a,uint32(di)))
ds=dk+1
if uint32(ds)<uint32(c7){dl=ds
}else{dl=l1
}
dD=int32(*_u8(a,uint32(dl)))
dt=dl+1
if uint32(dt)<uint32(c7){dm=dt
}else{dm=l1
}
dE=int32(*_u8(a,uint32(dm)))
*_i32(a,uint32(dq))=dA^((dB<<8|dC<<16|dD)<<8|dE)
du=dm+1
if uint32(du)<uint32(c7){dv=du
}else{dv=l1
}
dw=dj+4
if dw!=72{di=dv
dj=dw
continue
}
break
break
}
*_i64(a,uint32(x)+8)=0
c8=x+8
c=l0+200
dF= *_i32(a,uint32(b)+60)
dG= *_i32(a,uint32(b)+56)
dH= *_i32(a,uint32(b)+52)
dI= *_i32(a,uint32(b)+48)
dJ= *_i32(a,uint32(b)+44)
dK= *_i32(a,uint32(b)+40)
dL= *_i32(a,uint32(b)+36)
dM= *_i32(a,uint32(b)+32)
dN= *_i32(a,uint32(b)+28)
dO= *_i32(a,uint32(b)+24)
dP= *_i32(a,uint32(b)+20)
dQ= *_i32(a,uint32(b)+16)
dR= *_i32(a,uint32(b)+12)
dS= *_i32(a,uint32(b)+8)
dT= *_i32(a,uint32(b))
dU= *_i32(a,uint32(c8))
ax=dT^dU
y=14
n=1020
dV= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(y)%32))&n)+1024)
z=22
dW= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(z)%32))&n))
A=6
dX= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(A)%32))&n)+2048)
B=255
C=2
dY= *_i32(a,uint32(c+ax&B<<(uint(C)%32))+3072)
dZ= *_i32(a,uint32(b)+4)
d0= *_i32(a,uint32(c8)+4)
ay=dV+dW^dX+dY^(dZ^d0)
d1= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(y)%32))&n)+1024)
d2= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(z)%32))&n))
d3= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(A)%32))&n)+2048)
d4= *_i32(a,uint32(c+ay&B<<(uint(C)%32))+3072)
az=dS^(d1+d2^d3+d4)^ax
d5= *_i32(a,uint32(c+int32(uint32(az)>>(uint(y)%32))&n)+1024)
d6= *_i32(a,uint32(c+int32(uint32(az)>>(uint(z)%32))&n))
d7= *_i32(a,uint32(c+int32(uint32(az)>>(uint(A)%32))&n)+2048)
d8= *_i32(a,uint32(c+az&B<<(uint(C)%32))+3072)
aA=dR^(d5+d6^d7+d8)^ay
d9= *_i32(a,uint32(c+int32(uint32(aA)>>(uint(y)%32))&n)+1024)
ea= *_i32(a,uint32(c+int32(uint32(aA)>>(uint(z)%32))&n))
eb= *_i32(a,uint32(c+int32(uint32(aA)>>(uint(A)%32))&n)+2048)
ec= *_i32(a,uint32(c+aA&B<<(uint(C)%32))+3072)
aB=dQ^(d9+ea^eb+ec)^az
ed= *_i32(a,uint32(c+int32(uint32(aB)>>(uint(y)%32))&n)+1024)
ee= *_i32(a,uint32(c+int32(uint32(aB)>>(uint(z)%32))&n))
ef= *_i32(a,uint32(c+int32(uint32(aB)>>(uint(A)%32))&n)+2048)
eg= *_i32(a,uint32(c+aB&B<<(uint(C)%32))+3072)
aC=dP^(ed+ee^ef+eg)^aA
eh= *_i32(a,uint32(c+int32(uint32(aC)>>(uint(y)%32))&n)+1024)
ei= *_i32(a,uint32(c+int32(uint32(aC)>>(uint(z)%32))&n))
ej= *_i32(a,uint32(c+int32(uint32(aC)>>(uint(A)%32))&n)+2048)
ek= *_i32(a,uint32(c+aC&B<<(uint(C)%32))+3072)
aD=dO^(eh+ei^ej+ek)^aB
el= *_i32(a,uint32(c+int32(uint32(aD)>>(uint(y)%32))&n)+1024)
em= *_i32(a,uint32(c+int32(uint32(aD)>>(uint(z)%32))&n))
en= *_i32(a,uint32(c+int32(uint32(aD)>>(uint(A)%32))&n)+2048)
eo= *_i32(a,uint32(c+aD&B<<(uint(C)%32))+3072)
aE=dN^(el+em^en+eo)^aC
ep= *_i32(a,uint32(c+int32(uint32(aE)>>(uint(y)%32))&n)+1024)
eq= *_i32(a,uint32(c+int32(uint32(aE)>>(uint(z)%32))&n))
er= *_i32(a,uint32(c+int32(uint32(aE)>>(uint(A)%32))&n)+2048)
es= *_i32(a,uint32(c+aE&B<<(uint(C)%32))+3072)
aF=dM^(ep+eq^er+es)^aD
et= *_i32(a,uint32(c+int32(uint32(aF)>>(uint(y)%32))&n)+1024)
eu= *_i32(a,uint32(c+int32(uint32(aF)>>(uint(z)%32))&n))
ev= *_i32(a,uint32(c+int32(uint32(aF)>>(uint(A)%32))&n)+2048)
ew= *_i32(a,uint32(c+aF&B<<(uint(C)%32))+3072)
aG=dL^(et+eu^ev+ew)^aE
ex= *_i32(a,uint32(c+int32(uint32(aG)>>(uint(y)%32))&n)+1024)
ey= *_i32(a,uint32(c+int32(uint32(aG)>>(uint(z)%32))&n))
ez= *_i32(a,uint32(c+int32(uint32(aG)>>(uint(A)%32))&n)+2048)
eA= *_i32(a,uint32(c+aG&B<<(uint(C)%32))+3072)
aH=dK^(ex+ey^ez+eA)^aF
eB= *_i32(a,uint32(c+int32(uint32(aH)>>(uint(y)%32))&n)+1024)
eC= *_i32(a,uint32(c+int32(uint32(aH)>>(uint(z)%32))&n))
eD= *_i32(a,uint32(c+int32(uint32(aH)>>(uint(A)%32))&n)+2048)
eE= *_i32(a,uint32(c+aH&B<<(uint(C)%32))+3072)
aI=dJ^(eB+eC^eD+eE)^aG
eF= *_i32(a,uint32(c+int32(uint32(aI)>>(uint(y)%32))&n)+1024)
eG= *_i32(a,uint32(c+int32(uint32(aI)>>(uint(z)%32))&n))
eH= *_i32(a,uint32(c+int32(uint32(aI)>>(uint(A)%32))&n)+2048)
eI= *_i32(a,uint32(c+aI&B<<(uint(C)%32))+3072)
aJ=dI^(eF+eG^eH+eI)^aH
eJ= *_i32(a,uint32(c+int32(uint32(aJ)>>(uint(y)%32))&n)+1024)
eK= *_i32(a,uint32(c+int32(uint32(aJ)>>(uint(z)%32))&n))
eL= *_i32(a,uint32(c+int32(uint32(aJ)>>(uint(A)%32))&n)+2048)
eM= *_i32(a,uint32(c+aJ&B<<(uint(C)%32))+3072)
aK=dH^(eJ+eK^eL+eM)^aI
eN= *_i32(a,uint32(c+int32(uint32(aK)>>(uint(y)%32))&n)+1024)
eO= *_i32(a,uint32(c+int32(uint32(aK)>>(uint(z)%32))&n))
eP= *_i32(a,uint32(c+int32(uint32(aK)>>(uint(A)%32))&n)+2048)
eQ= *_i32(a,uint32(c+aK&B<<(uint(C)%32))+3072)
aL=dG^(eN+eO^eP+eQ)^aJ
eR= *_i32(a,uint32(c+int32(uint32(aL)>>(uint(y)%32))&n)+1024)
eS= *_i32(a,uint32(c+int32(uint32(aL)>>(uint(z)%32))&n))
eT= *_i32(a,uint32(c+int32(uint32(aL)>>(uint(A)%32))&n)+2048)
eU= *_i32(a,uint32(c+aL&B<<(uint(C)%32))+3072)
aM=dF^(eR+eS^eT+eU)^aK
eV= *_i32(a,uint32(c+aM&B<<(uint(C)%32))+3072)
eW= *_i32(a,uint32(c+int32(uint32(aM)>>(uint(A)%32))&n)+2048)
eX= *_i32(a,uint32(c+int32(uint32(aM)>>(uint(y)%32))&n)+1024)
eY= *_i32(a,uint32(c+int32(uint32(aM)>>(uint(z)%32))&n))
eZ= *_i32(a,uint32(b)+64)
e0= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c8))=e0^aM
*_i32(a,uint32(c8)+4)=eZ^(eV+(eW^(eY+eX)))^aL
ri= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b))=ri
c9=x+8
d=l0+200
e1= *_i32(a,uint32(b)+60)
e2= *_i32(a,uint32(b)+56)
e3= *_i32(a,uint32(b)+52)
e4= *_i32(a,uint32(b)+48)
e5= *_i32(a,uint32(b)+44)
e6= *_i32(a,uint32(b)+40)
e7= *_i32(a,uint32(b)+36)
e8= *_i32(a,uint32(b)+32)
e9= *_i32(a,uint32(b)+28)
fa= *_i32(a,uint32(b)+24)
fb= *_i32(a,uint32(b)+20)
fc= *_i32(a,uint32(b)+16)
fd= *_i32(a,uint32(b)+12)
fe= *_i32(a,uint32(b)+8)
ff= *_i32(a,uint32(b))
fg= *_i32(a,uint32(c9))
aN=ff^fg
D=14
o=1020
fh= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(D)%32))&o)+1024)
E=22
fi= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(E)%32))&o))
F=6
fj= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(F)%32))&o)+2048)
G=255
H=2
fk= *_i32(a,uint32(d+aN&G<<(uint(H)%32))+3072)
fl= *_i32(a,uint32(b)+4)
fm= *_i32(a,uint32(c9)+4)
aO=fh+fi^fj+fk^(fl^fm)
fn= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(D)%32))&o)+1024)
fo= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(E)%32))&o))
fp= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(F)%32))&o)+2048)
fq= *_i32(a,uint32(d+aO&G<<(uint(H)%32))+3072)
aP=fe^(fn+fo^fp+fq)^aN
fr= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(D)%32))&o)+1024)
fs= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(E)%32))&o))
ft= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(F)%32))&o)+2048)
fu= *_i32(a,uint32(d+aP&G<<(uint(H)%32))+3072)
aQ=fd^(fr+fs^ft+fu)^aO
fv= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(D)%32))&o)+1024)
fw= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(E)%32))&o))
fx= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(F)%32))&o)+2048)
fy= *_i32(a,uint32(d+aQ&G<<(uint(H)%32))+3072)
aR=fc^(fv+fw^fx+fy)^aP
fz= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(D)%32))&o)+1024)
fA= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(E)%32))&o))
fB= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(F)%32))&o)+2048)
fC= *_i32(a,uint32(d+aR&G<<(uint(H)%32))+3072)
aS=fb^(fz+fA^fB+fC)^aQ
fD= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(D)%32))&o)+1024)
fE= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(E)%32))&o))
fF= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(F)%32))&o)+2048)
fG= *_i32(a,uint32(d+aS&G<<(uint(H)%32))+3072)
aT=fa^(fD+fE^fF+fG)^aR
fH= *_i32(a,uint32(d+int32(uint32(aT)>>(uint(D)%32))&o)+1024)
fI= *_i32(a,uint32(d+int32(uint32(aT)>>(uint(E)%32))&o))
fJ= *_i32(a,uint32(d+int32(uint32(aT)>>(uint(F)%32))&o)+2048)
fK= *_i32(a,uint32(d+aT&G<<(uint(H)%32))+3072)
aU=e9^(fH+fI^fJ+fK)^aS
fL= *_i32(a,uint32(d+int32(uint32(aU)>>(uint(D)%32))&o)+1024)
fM= *_i32(a,uint32(d+int32(uint32(aU)>>(uint(E)%32))&o))
fN= *_i32(a,uint32(d+int32(uint32(aU)>>(uint(F)%32))&o)+2048)
fO= *_i32(a,uint32(d+aU&G<<(uint(H)%32))+3072)
aV=e8^(fL+fM^fN+fO)^aT
fP= *_i32(a,uint32(d+int32(uint32(aV)>>(uint(D)%32))&o)+1024)
fQ= *_i32(a,uint32(d+int32(uint32(aV)>>(uint(E)%32))&o))
fR= *_i32(a,uint32(d+int32(uint32(aV)>>(uint(F)%32))&o)+2048)
fS= *_i32(a,uint32(d+aV&G<<(uint(H)%32))+3072)
aW=e7^(fP+fQ^fR+fS)^aU
fT= *_i32(a,uint32(d+int32(uint32(aW)>>(uint(D)%32))&o)+1024)
fU= *_i32(a,uint32(d+int32(uint32(aW)>>(uint(E)%32))&o))
fV= *_i32(a,uint32(d+int32(uint32(aW)>>(uint(F)%32))&o)+2048)
fW= *_i32(a,uint32(d+aW&G<<(uint(H)%32))+3072)
aX=e6^(fT+fU^fV+fW)^aV
fX= *_i32(a,uint32(d+int32(uint32(aX)>>(uint(D)%32))&o)+1024)
fY= *_i32(a,uint32(d+int32(uint32(aX)>>(uint(E)%32))&o))
fZ= *_i32(a,uint32(d+int32(uint32(aX)>>(uint(F)%32))&o)+2048)
f0= *_i32(a,uint32(d+aX&G<<(uint(H)%32))+3072)
aY=e5^(fX+fY^fZ+f0)^aW
f1= *_i32(a,uint32(d+int32(uint32(aY)>>(uint(D)%32))&o)+1024)
f2= *_i32(a,uint32(d+int32(uint32(aY)>>(uint(E)%32))&o))
f3= *_i32(a,uint32(d+int32(uint32(aY)>>(uint(F)%32))&o)+2048)
f4= *_i32(a,uint32(d+aY&G<<(uint(H)%32))+3072)
aZ=e4^(f1+f2^f3+f4)^aX
f5= *_i32(a,uint32(d+int32(uint32(aZ)>>(uint(D)%32))&o)+1024)
f6= *_i32(a,uint32(d+int32(uint32(aZ)>>(uint(E)%32))&o))
f7= *_i32(a,uint32(d+int32(uint32(aZ)>>(uint(F)%32))&o)+2048)
f8= *_i32(a,uint32(d+aZ&G<<(uint(H)%32))+3072)
a0=e3^(f5+f6^f7+f8)^aY
f9= *_i32(a,uint32(d+int32(uint32(a0)>>(uint(D)%32))&o)+1024)
ga= *_i32(a,uint32(d+int32(uint32(a0)>>(uint(E)%32))&o))
gb= *_i32(a,uint32(d+int32(uint32(a0)>>(uint(F)%32))&o)+2048)
gc= *_i32(a,uint32(d+a0&G<<(uint(H)%32))+3072)
a1=e2^(f9+ga^gb+gc)^aZ
gd= *_i32(a,uint32(d+int32(uint32(a1)>>(uint(D)%32))&o)+1024)
ge= *_i32(a,uint32(d+int32(uint32(a1)>>(uint(E)%32))&o))
gf= *_i32(a,uint32(d+int32(uint32(a1)>>(uint(F)%32))&o)+2048)
gg= *_i32(a,uint32(d+a1&G<<(uint(H)%32))+3072)
a2=e1^(gd+ge^gf+gg)^a0
gh= *_i32(a,uint32(d+a2&G<<(uint(H)%32))+3072)
gi= *_i32(a,uint32(d+int32(uint32(a2)>>(uint(F)%32))&o)+2048)
gj= *_i32(a,uint32(d+int32(uint32(a2)>>(uint(D)%32))&o)+1024)
gk= *_i32(a,uint32(d+int32(uint32(a2)>>(uint(E)%32))&o))
gl= *_i32(a,uint32(b)+64)
gm= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c9))=gm^a2
*_i32(a,uint32(c9)+4)=gl^(gh+(gi^(gk+gj)))^a1
rj= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+8)=rj
da=x+8
e=l0+200
gn= *_i32(a,uint32(b)+60)
gp= *_i32(a,uint32(b)+56)
gq= *_i32(a,uint32(b)+52)
gr= *_i32(a,uint32(b)+48)
gs= *_i32(a,uint32(b)+44)
gt= *_i32(a,uint32(b)+40)
gu= *_i32(a,uint32(b)+36)
gv= *_i32(a,uint32(b)+32)
gw= *_i32(a,uint32(b)+28)
gx= *_i32(a,uint32(b)+24)
gy= *_i32(a,uint32(b)+20)
gz= *_i32(a,uint32(b)+16)
gA= *_i32(a,uint32(b)+12)
gB= *_i32(a,uint32(b)+8)
gC= *_i32(a,uint32(b))
gD= *_i32(a,uint32(da))
a3=gC^gD
I=14
p=1020
gE= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(I)%32))&p)+1024)
J=22
gF= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(J)%32))&p))
K=6
gG= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(K)%32))&p)+2048)
L=255
N=2
gH= *_i32(a,uint32(e+a3&L<<(uint(N)%32))+3072)
gI= *_i32(a,uint32(b)+4)
gJ= *_i32(a,uint32(da)+4)
a4=gE+gF^gG+gH^(gI^gJ)
gK= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(I)%32))&p)+1024)
gL= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(J)%32))&p))
gM= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(K)%32))&p)+2048)
gN= *_i32(a,uint32(e+a4&L<<(uint(N)%32))+3072)
a5=gB^(gK+gL^gM+gN)^a3
gO= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(I)%32))&p)+1024)
gP= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(J)%32))&p))
gQ= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(K)%32))&p)+2048)
gR= *_i32(a,uint32(e+a5&L<<(uint(N)%32))+3072)
a6=gA^(gO+gP^gQ+gR)^a4
gS= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(I)%32))&p)+1024)
gT= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(J)%32))&p))
gU= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(K)%32))&p)+2048)
gV= *_i32(a,uint32(e+a6&L<<(uint(N)%32))+3072)
a7=gz^(gS+gT^gU+gV)^a5
gW= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(I)%32))&p)+1024)
gX= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(J)%32))&p))
gY= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(K)%32))&p)+2048)
gZ= *_i32(a,uint32(e+a7&L<<(uint(N)%32))+3072)
a8=gy^(gW+gX^gY+gZ)^a6
g0= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(I)%32))&p)+1024)
g1= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(J)%32))&p))
g2= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(K)%32))&p)+2048)
g3= *_i32(a,uint32(e+a8&L<<(uint(N)%32))+3072)
a9=gx^(g0+g1^g2+g3)^a7
g4= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(I)%32))&p)+1024)
g5= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(J)%32))&p))
g6= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(K)%32))&p)+2048)
g7= *_i32(a,uint32(e+a9&L<<(uint(N)%32))+3072)
ba=gw^(g4+g5^g6+g7)^a8
g8= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(I)%32))&p)+1024)
g9= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(J)%32))&p))
ha= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(K)%32))&p)+2048)
hb= *_i32(a,uint32(e+ba&L<<(uint(N)%32))+3072)
bb=gv^(g8+g9^ha+hb)^a9
hc= *_i32(a,uint32(e+int32(uint32(bb)>>(uint(I)%32))&p)+1024)
hd= *_i32(a,uint32(e+int32(uint32(bb)>>(uint(J)%32))&p))
he= *_i32(a,uint32(e+int32(uint32(bb)>>(uint(K)%32))&p)+2048)
hf= *_i32(a,uint32(e+bb&L<<(uint(N)%32))+3072)
bc=gu^(hc+hd^he+hf)^ba
hg= *_i32(a,uint32(e+int32(uint32(bc)>>(uint(I)%32))&p)+1024)
hh= *_i32(a,uint32(e+int32(uint32(bc)>>(uint(J)%32))&p))
hi= *_i32(a,uint32(e+int32(uint32(bc)>>(uint(K)%32))&p)+2048)
hj= *_i32(a,uint32(e+bc&L<<(uint(N)%32))+3072)
bd=gt^(hg+hh^hi+hj)^bb
hk= *_i32(a,uint32(e+int32(uint32(bd)>>(uint(I)%32))&p)+1024)
hl= *_i32(a,uint32(e+int32(uint32(bd)>>(uint(J)%32))&p))
hm= *_i32(a,uint32(e+int32(uint32(bd)>>(uint(K)%32))&p)+2048)
hn= *_i32(a,uint32(e+bd&L<<(uint(N)%32))+3072)
be=gs^(hk+hl^hm+hn)^bc
ho= *_i32(a,uint32(e+int32(uint32(be)>>(uint(I)%32))&p)+1024)
hp= *_i32(a,uint32(e+int32(uint32(be)>>(uint(J)%32))&p))
hq= *_i32(a,uint32(e+int32(uint32(be)>>(uint(K)%32))&p)+2048)
hr= *_i32(a,uint32(e+be&L<<(uint(N)%32))+3072)
bf=gr^(ho+hp^hq+hr)^bd
hs= *_i32(a,uint32(e+int32(uint32(bf)>>(uint(I)%32))&p)+1024)
ht= *_i32(a,uint32(e+int32(uint32(bf)>>(uint(J)%32))&p))
hu= *_i32(a,uint32(e+int32(uint32(bf)>>(uint(K)%32))&p)+2048)
hv= *_i32(a,uint32(e+bf&L<<(uint(N)%32))+3072)
bg=gq^(hs+ht^hu+hv)^be
hw= *_i32(a,uint32(e+int32(uint32(bg)>>(uint(I)%32))&p)+1024)
hx= *_i32(a,uint32(e+int32(uint32(bg)>>(uint(J)%32))&p))
hy= *_i32(a,uint32(e+int32(uint32(bg)>>(uint(K)%32))&p)+2048)
hz= *_i32(a,uint32(e+bg&L<<(uint(N)%32))+3072)
bh=gp^(hw+hx^hy+hz)^bf
hA= *_i32(a,uint32(e+int32(uint32(bh)>>(uint(I)%32))&p)+1024)
hB= *_i32(a,uint32(e+int32(uint32(bh)>>(uint(J)%32))&p))
hC= *_i32(a,uint32(e+int32(uint32(bh)>>(uint(K)%32))&p)+2048)
hD= *_i32(a,uint32(e+bh&L<<(uint(N)%32))+3072)
bi=gn^(hA+hB^hC+hD)^bg
hE= *_i32(a,uint32(e+bi&L<<(uint(N)%32))+3072)
hF= *_i32(a,uint32(e+int32(uint32(bi)>>(uint(K)%32))&p)+2048)
hG= *_i32(a,uint32(e+int32(uint32(bi)>>(uint(I)%32))&p)+1024)
hH= *_i32(a,uint32(e+int32(uint32(bi)>>(uint(J)%32))&p))
hI= *_i32(a,uint32(b)+64)
hJ= *_i32(a,uint32(b)+68)
*_i32(a,uint32(da))=hJ^bi
*_i32(a,uint32(da)+4)=hI^(hE+(hF^(hH+hG)))^bh
rk= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+16)=rk
db=x+8
f=l0+200
hK= *_i32(a,uint32(b)+60)
hL= *_i32(a,uint32(b)+56)
hM= *_i32(a,uint32(b)+52)
hN= *_i32(a,uint32(b)+48)
hO= *_i32(a,uint32(b)+44)
hP= *_i32(a,uint32(b)+40)
hQ= *_i32(a,uint32(b)+36)
hR= *_i32(a,uint32(b)+32)
hS= *_i32(a,uint32(b)+28)
hT= *_i32(a,uint32(b)+24)
hU= *_i32(a,uint32(b)+20)
hV= *_i32(a,uint32(b)+16)
hW= *_i32(a,uint32(b)+12)
hX= *_i32(a,uint32(b)+8)
hY= *_i32(a,uint32(b))
hZ= *_i32(a,uint32(db))
bj=hY^hZ
O=14
q=1020
h0= *_i32(a,uint32(f+int32(uint32(bj)>>(uint(O)%32))&q)+1024)
P=22
h1= *_i32(a,uint32(f+int32(uint32(bj)>>(uint(P)%32))&q))
Q=6
h2= *_i32(a,uint32(f+int32(uint32(bj)>>(uint(Q)%32))&q)+2048)
R=255
S=2
h3= *_i32(a,uint32(f+bj&R<<(uint(S)%32))+3072)
h4= *_i32(a,uint32(b)+4)
h5= *_i32(a,uint32(db)+4)
bk=h0+h1^h2+h3^(h4^h5)
h6= *_i32(a,uint32(f+int32(uint32(bk)>>(uint(O)%32))&q)+1024)
h7= *_i32(a,uint32(f+int32(uint32(bk)>>(uint(P)%32))&q))
h8= *_i32(a,uint32(f+int32(uint32(bk)>>(uint(Q)%32))&q)+2048)
h9= *_i32(a,uint32(f+bk&R<<(uint(S)%32))+3072)
bl=hX^(h6+h7^h8+h9)^bj
ia= *_i32(a,uint32(f+int32(uint32(bl)>>(uint(O)%32))&q)+1024)
ib= *_i32(a,uint32(f+int32(uint32(bl)>>(uint(P)%32))&q))
ic= *_i32(a,uint32(f+int32(uint32(bl)>>(uint(Q)%32))&q)+2048)
id= *_i32(a,uint32(f+bl&R<<(uint(S)%32))+3072)
bm=hW^(ia+ib^ic+id)^bk
ie= *_i32(a,uint32(f+int32(uint32(bm)>>(uint(O)%32))&q)+1024)
ig= *_i32(a,uint32(f+int32(uint32(bm)>>(uint(P)%32))&q))
ih= *_i32(a,uint32(f+int32(uint32(bm)>>(uint(Q)%32))&q)+2048)
ii= *_i32(a,uint32(f+bm&R<<(uint(S)%32))+3072)
bn=hV^(ie+ig^ih+ii)^bl
ij= *_i32(a,uint32(f+int32(uint32(bn)>>(uint(O)%32))&q)+1024)
ik= *_i32(a,uint32(f+int32(uint32(bn)>>(uint(P)%32))&q))
il= *_i32(a,uint32(f+int32(uint32(bn)>>(uint(Q)%32))&q)+2048)
im= *_i32(a,uint32(f+bn&R<<(uint(S)%32))+3072)
bo=hU^(ij+ik^il+im)^bm
in= *_i32(a,uint32(f+int32(uint32(bo)>>(uint(O)%32))&q)+1024)
io= *_i32(a,uint32(f+int32(uint32(bo)>>(uint(P)%32))&q))
ip= *_i32(a,uint32(f+int32(uint32(bo)>>(uint(Q)%32))&q)+2048)
iq= *_i32(a,uint32(f+bo&R<<(uint(S)%32))+3072)
bp=hT^(in+io^ip+iq)^bn
ir= *_i32(a,uint32(f+int32(uint32(bp)>>(uint(O)%32))&q)+1024)
is= *_i32(a,uint32(f+int32(uint32(bp)>>(uint(P)%32))&q))
it= *_i32(a,uint32(f+int32(uint32(bp)>>(uint(Q)%32))&q)+2048)
iu= *_i32(a,uint32(f+bp&R<<(uint(S)%32))+3072)
bq=hS^(ir+is^it+iu)^bo
iv= *_i32(a,uint32(f+int32(uint32(bq)>>(uint(O)%32))&q)+1024)
iw= *_i32(a,uint32(f+int32(uint32(bq)>>(uint(P)%32))&q))
ix= *_i32(a,uint32(f+int32(uint32(bq)>>(uint(Q)%32))&q)+2048)
iy= *_i32(a,uint32(f+bq&R<<(uint(S)%32))+3072)
br=hR^(iv+iw^ix+iy)^bp
iz= *_i32(a,uint32(f+int32(uint32(br)>>(uint(O)%32))&q)+1024)
iA= *_i32(a,uint32(f+int32(uint32(br)>>(uint(P)%32))&q))
iB= *_i32(a,uint32(f+int32(uint32(br)>>(uint(Q)%32))&q)+2048)
iC= *_i32(a,uint32(f+br&R<<(uint(S)%32))+3072)
bs=hQ^(iz+iA^iB+iC)^bq
iD= *_i32(a,uint32(f+int32(uint32(bs)>>(uint(O)%32))&q)+1024)
iE= *_i32(a,uint32(f+int32(uint32(bs)>>(uint(P)%32))&q))
iF= *_i32(a,uint32(f+int32(uint32(bs)>>(uint(Q)%32))&q)+2048)
iG= *_i32(a,uint32(f+bs&R<<(uint(S)%32))+3072)
bt=hP^(iD+iE^iF+iG)^br
iH= *_i32(a,uint32(f+int32(uint32(bt)>>(uint(O)%32))&q)+1024)
iI= *_i32(a,uint32(f+int32(uint32(bt)>>(uint(P)%32))&q))
iJ= *_i32(a,uint32(f+int32(uint32(bt)>>(uint(Q)%32))&q)+2048)
iK= *_i32(a,uint32(f+bt&R<<(uint(S)%32))+3072)
bu=hO^(iH+iI^iJ+iK)^bs
iL= *_i32(a,uint32(f+int32(uint32(bu)>>(uint(O)%32))&q)+1024)
iM= *_i32(a,uint32(f+int32(uint32(bu)>>(uint(P)%32))&q))
iN= *_i32(a,uint32(f+int32(uint32(bu)>>(uint(Q)%32))&q)+2048)
iO= *_i32(a,uint32(f+bu&R<<(uint(S)%32))+3072)
bv=hN^(iL+iM^iN+iO)^bt
iP= *_i32(a,uint32(f+int32(uint32(bv)>>(uint(O)%32))&q)+1024)
iQ= *_i32(a,uint32(f+int32(uint32(bv)>>(uint(P)%32))&q))
iR= *_i32(a,uint32(f+int32(uint32(bv)>>(uint(Q)%32))&q)+2048)
iS= *_i32(a,uint32(f+bv&R<<(uint(S)%32))+3072)
bw=hM^(iP+iQ^iR+iS)^bu
iT= *_i32(a,uint32(f+int32(uint32(bw)>>(uint(O)%32))&q)+1024)
iU= *_i32(a,uint32(f+int32(uint32(bw)>>(uint(P)%32))&q))
iV= *_i32(a,uint32(f+int32(uint32(bw)>>(uint(Q)%32))&q)+2048)
iW= *_i32(a,uint32(f+bw&R<<(uint(S)%32))+3072)
bx=hL^(iT+iU^iV+iW)^bv
iX= *_i32(a,uint32(f+int32(uint32(bx)>>(uint(O)%32))&q)+1024)
iY= *_i32(a,uint32(f+int32(uint32(bx)>>(uint(P)%32))&q))
iZ= *_i32(a,uint32(f+int32(uint32(bx)>>(uint(Q)%32))&q)+2048)
i0= *_i32(a,uint32(f+bx&R<<(uint(S)%32))+3072)
by=hK^(iX+iY^iZ+i0)^bw
i1= *_i32(a,uint32(f+by&R<<(uint(S)%32))+3072)
i2= *_i32(a,uint32(f+int32(uint32(by)>>(uint(Q)%32))&q)+2048)
i3= *_i32(a,uint32(f+int32(uint32(by)>>(uint(O)%32))&q)+1024)
i4= *_i32(a,uint32(f+int32(uint32(by)>>(uint(P)%32))&q))
i5= *_i32(a,uint32(b)+64)
i6= *_i32(a,uint32(b)+68)
*_i32(a,uint32(db))=i6^by
*_i32(a,uint32(db)+4)=i5^(i1+(i2^(i4+i3)))^bx
rl= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+24)=rl
dc=x+8
g=l0+200
i7= *_i32(a,uint32(b)+60)
i8= *_i32(a,uint32(b)+56)
i9= *_i32(a,uint32(b)+52)
ja= *_i32(a,uint32(b)+48)
jb= *_i32(a,uint32(b)+44)
jc= *_i32(a,uint32(b)+40)
jd= *_i32(a,uint32(b)+36)
je= *_i32(a,uint32(b)+32)
jf= *_i32(a,uint32(b)+28)
jg= *_i32(a,uint32(b)+24)
jh= *_i32(a,uint32(b)+20)
ji= *_i32(a,uint32(b)+16)
jj= *_i32(a,uint32(b)+12)
jk= *_i32(a,uint32(b)+8)
jl= *_i32(a,uint32(b))
jm= *_i32(a,uint32(dc))
bz=jl^jm
T=14
r=1020
jn= *_i32(a,uint32(g+int32(uint32(bz)>>(uint(T)%32))&r)+1024)
U=22
jo= *_i32(a,uint32(g+int32(uint32(bz)>>(uint(U)%32))&r))
V=6
jp= *_i32(a,uint32(g+int32(uint32(bz)>>(uint(V)%32))&r)+2048)
W=255
X=2
jq= *_i32(a,uint32(g+bz&W<<(uint(X)%32))+3072)
jr= *_i32(a,uint32(b)+4)
js= *_i32(a,uint32(dc)+4)
bA=jn+jo^jp+jq^(jr^js)
jt= *_i32(a,uint32(g+int32(uint32(bA)>>(uint(T)%32))&r)+1024)
ju= *_i32(a,uint32(g+int32(uint32(bA)>>(uint(U)%32))&r))
jv= *_i32(a,uint32(g+int32(uint32(bA)>>(uint(V)%32))&r)+2048)
jw= *_i32(a,uint32(g+bA&W<<(uint(X)%32))+3072)
bB=jk^(jt+ju^jv+jw)^bz
jx= *_i32(a,uint32(g+int32(uint32(bB)>>(uint(T)%32))&r)+1024)
jy= *_i32(a,uint32(g+int32(uint32(bB)>>(uint(U)%32))&r))
jz= *_i32(a,uint32(g+int32(uint32(bB)>>(uint(V)%32))&r)+2048)
jA= *_i32(a,uint32(g+bB&W<<(uint(X)%32))+3072)
bC=jj^(jx+jy^jz+jA)^bA
jB= *_i32(a,uint32(g+int32(uint32(bC)>>(uint(T)%32))&r)+1024)
jC= *_i32(a,uint32(g+int32(uint32(bC)>>(uint(U)%32))&r))
jD= *_i32(a,uint32(g+int32(uint32(bC)>>(uint(V)%32))&r)+2048)
jE= *_i32(a,uint32(g+bC&W<<(uint(X)%32))+3072)
bD=ji^(jB+jC^jD+jE)^bB
jF= *_i32(a,uint32(g+int32(uint32(bD)>>(uint(T)%32))&r)+1024)
jG= *_i32(a,uint32(g+int32(uint32(bD)>>(uint(U)%32))&r))
jH= *_i32(a,uint32(g+int32(uint32(bD)>>(uint(V)%32))&r)+2048)
jI= *_i32(a,uint32(g+bD&W<<(uint(X)%32))+3072)
bE=jh^(jF+jG^jH+jI)^bC
jJ= *_i32(a,uint32(g+int32(uint32(bE)>>(uint(T)%32))&r)+1024)
jK= *_i32(a,uint32(g+int32(uint32(bE)>>(uint(U)%32))&r))
jL= *_i32(a,uint32(g+int32(uint32(bE)>>(uint(V)%32))&r)+2048)
jM= *_i32(a,uint32(g+bE&W<<(uint(X)%32))+3072)
bF=jg^(jJ+jK^jL+jM)^bD
jN= *_i32(a,uint32(g+int32(uint32(bF)>>(uint(T)%32))&r)+1024)
jO= *_i32(a,uint32(g+int32(uint32(bF)>>(uint(U)%32))&r))
jP= *_i32(a,uint32(g+int32(uint32(bF)>>(uint(V)%32))&r)+2048)
jQ= *_i32(a,uint32(g+bF&W<<(uint(X)%32))+3072)
bG=jf^(jN+jO^jP+jQ)^bE
jR= *_i32(a,uint32(g+int32(uint32(bG)>>(uint(T)%32))&r)+1024)
jS= *_i32(a,uint32(g+int32(uint32(bG)>>(uint(U)%32))&r))
jT= *_i32(a,uint32(g+int32(uint32(bG)>>(uint(V)%32))&r)+2048)
jU= *_i32(a,uint32(g+bG&W<<(uint(X)%32))+3072)
bH=je^(jR+jS^jT+jU)^bF
jV= *_i32(a,uint32(g+int32(uint32(bH)>>(uint(T)%32))&r)+1024)
jW= *_i32(a,uint32(g+int32(uint32(bH)>>(uint(U)%32))&r))
jX= *_i32(a,uint32(g+int32(uint32(bH)>>(uint(V)%32))&r)+2048)
jY= *_i32(a,uint32(g+bH&W<<(uint(X)%32))+3072)
bI=jd^(jV+jW^jX+jY)^bG
jZ= *_i32(a,uint32(g+int32(uint32(bI)>>(uint(T)%32))&r)+1024)
j0= *_i32(a,uint32(g+int32(uint32(bI)>>(uint(U)%32))&r))
j1= *_i32(a,uint32(g+int32(uint32(bI)>>(uint(V)%32))&r)+2048)
j2= *_i32(a,uint32(g+bI&W<<(uint(X)%32))+3072)
bJ=jc^(jZ+j0^j1+j2)^bH
j3= *_i32(a,uint32(g+int32(uint32(bJ)>>(uint(T)%32))&r)+1024)
j4= *_i32(a,uint32(g+int32(uint32(bJ)>>(uint(U)%32))&r))
j5= *_i32(a,uint32(g+int32(uint32(bJ)>>(uint(V)%32))&r)+2048)
j6= *_i32(a,uint32(g+bJ&W<<(uint(X)%32))+3072)
bK=jb^(j3+j4^j5+j6)^bI
j7= *_i32(a,uint32(g+int32(uint32(bK)>>(uint(T)%32))&r)+1024)
j8= *_i32(a,uint32(g+int32(uint32(bK)>>(uint(U)%32))&r))
j9= *_i32(a,uint32(g+int32(uint32(bK)>>(uint(V)%32))&r)+2048)
ka= *_i32(a,uint32(g+bK&W<<(uint(X)%32))+3072)
bL=ja^(j7+j8^j9+ka)^bJ
kb= *_i32(a,uint32(g+int32(uint32(bL)>>(uint(T)%32))&r)+1024)
kc= *_i32(a,uint32(g+int32(uint32(bL)>>(uint(U)%32))&r))
kd= *_i32(a,uint32(g+int32(uint32(bL)>>(uint(V)%32))&r)+2048)
ke= *_i32(a,uint32(g+bL&W<<(uint(X)%32))+3072)
bM=i9^(kb+kc^kd+ke)^bK
kf= *_i32(a,uint32(g+int32(uint32(bM)>>(uint(T)%32))&r)+1024)
kg= *_i32(a,uint32(g+int32(uint32(bM)>>(uint(U)%32))&r))
kh= *_i32(a,uint32(g+int32(uint32(bM)>>(uint(V)%32))&r)+2048)
ki= *_i32(a,uint32(g+bM&W<<(uint(X)%32))+3072)
bN=i8^(kf+kg^kh+ki)^bL
kj= *_i32(a,uint32(g+int32(uint32(bN)>>(uint(T)%32))&r)+1024)
kk= *_i32(a,uint32(g+int32(uint32(bN)>>(uint(U)%32))&r))
kl= *_i32(a,uint32(g+int32(uint32(bN)>>(uint(V)%32))&r)+2048)
km= *_i32(a,uint32(g+bN&W<<(uint(X)%32))+3072)
bO=i7^(kj+kk^kl+km)^bM
kn= *_i32(a,uint32(g+bO&W<<(uint(X)%32))+3072)
ko= *_i32(a,uint32(g+int32(uint32(bO)>>(uint(V)%32))&r)+2048)
kp= *_i32(a,uint32(g+int32(uint32(bO)>>(uint(T)%32))&r)+1024)
kq= *_i32(a,uint32(g+int32(uint32(bO)>>(uint(U)%32))&r))
kr= *_i32(a,uint32(b)+64)
ks= *_i32(a,uint32(b)+68)
*_i32(a,uint32(dc))=ks^bO
*_i32(a,uint32(dc)+4)=kr^(kn+(ko^(kq+kp)))^bN
rm= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+32)=rm
dd=x+8
h=l0+200
kt= *_i32(a,uint32(b)+60)
ku= *_i32(a,uint32(b)+56)
kv= *_i32(a,uint32(b)+52)
kw= *_i32(a,uint32(b)+48)
kx= *_i32(a,uint32(b)+44)
ky= *_i32(a,uint32(b)+40)
kz= *_i32(a,uint32(b)+36)
kA= *_i32(a,uint32(b)+32)
kB= *_i32(a,uint32(b)+28)
kC= *_i32(a,uint32(b)+24)
kD= *_i32(a,uint32(b)+20)
kE= *_i32(a,uint32(b)+16)
kF= *_i32(a,uint32(b)+12)
kG= *_i32(a,uint32(b)+8)
kH= *_i32(a,uint32(b))
kI= *_i32(a,uint32(dd))
bP=kH^kI
Y=14
s=1020
kJ= *_i32(a,uint32(h+int32(uint32(bP)>>(uint(Y)%32))&s)+1024)
Z=22
kK= *_i32(a,uint32(h+int32(uint32(bP)>>(uint(Z)%32))&s))
aa=6
kL= *_i32(a,uint32(h+int32(uint32(bP)>>(uint(aa)%32))&s)+2048)
ab=255
ac=2
kM= *_i32(a,uint32(h+bP&ab<<(uint(ac)%32))+3072)
kN= *_i32(a,uint32(b)+4)
kO= *_i32(a,uint32(dd)+4)
bQ=kJ+kK^kL+kM^(kN^kO)
kP= *_i32(a,uint32(h+int32(uint32(bQ)>>(uint(Y)%32))&s)+1024)
kQ= *_i32(a,uint32(h+int32(uint32(bQ)>>(uint(Z)%32))&s))
kR= *_i32(a,uint32(h+int32(uint32(bQ)>>(uint(aa)%32))&s)+2048)
kS= *_i32(a,uint32(h+bQ&ab<<(uint(ac)%32))+3072)
bR=kG^(kP+kQ^kR+kS)^bP
kT= *_i32(a,uint32(h+int32(uint32(bR)>>(uint(Y)%32))&s)+1024)
kU= *_i32(a,uint32(h+int32(uint32(bR)>>(uint(Z)%32))&s))
kV= *_i32(a,uint32(h+int32(uint32(bR)>>(uint(aa)%32))&s)+2048)
kW= *_i32(a,uint32(h+bR&ab<<(uint(ac)%32))+3072)
bS=kF^(kT+kU^kV+kW)^bQ
kX= *_i32(a,uint32(h+int32(uint32(bS)>>(uint(Y)%32))&s)+1024)
kY= *_i32(a,uint32(h+int32(uint32(bS)>>(uint(Z)%32))&s))
kZ= *_i32(a,uint32(h+int32(uint32(bS)>>(uint(aa)%32))&s)+2048)
k0= *_i32(a,uint32(h+bS&ab<<(uint(ac)%32))+3072)
bT=kE^(kX+kY^kZ+k0)^bR
k1= *_i32(a,uint32(h+int32(uint32(bT)>>(uint(Y)%32))&s)+1024)
k2= *_i32(a,uint32(h+int32(uint32(bT)>>(uint(Z)%32))&s))
k3= *_i32(a,uint32(h+int32(uint32(bT)>>(uint(aa)%32))&s)+2048)
k4= *_i32(a,uint32(h+bT&ab<<(uint(ac)%32))+3072)
bU=kD^(k1+k2^k3+k4)^bS
k5= *_i32(a,uint32(h+int32(uint32(bU)>>(uint(Y)%32))&s)+1024)
k6= *_i32(a,uint32(h+int32(uint32(bU)>>(uint(Z)%32))&s))
k7= *_i32(a,uint32(h+int32(uint32(bU)>>(uint(aa)%32))&s)+2048)
k8= *_i32(a,uint32(h+bU&ab<<(uint(ac)%32))+3072)
bV=kC^(k5+k6^k7+k8)^bT
k9= *_i32(a,uint32(h+int32(uint32(bV)>>(uint(Y)%32))&s)+1024)
la= *_i32(a,uint32(h+int32(uint32(bV)>>(uint(Z)%32))&s))
lb= *_i32(a,uint32(h+int32(uint32(bV)>>(uint(aa)%32))&s)+2048)
lc= *_i32(a,uint32(h+bV&ab<<(uint(ac)%32))+3072)
bW=kB^(k9+la^lb+lc)^bU
ld= *_i32(a,uint32(h+int32(uint32(bW)>>(uint(Y)%32))&s)+1024)
le= *_i32(a,uint32(h+int32(uint32(bW)>>(uint(Z)%32))&s))
lf= *_i32(a,uint32(h+int32(uint32(bW)>>(uint(aa)%32))&s)+2048)
lg= *_i32(a,uint32(h+bW&ab<<(uint(ac)%32))+3072)
bX=kA^(ld+le^lf+lg)^bV
lh= *_i32(a,uint32(h+int32(uint32(bX)>>(uint(Y)%32))&s)+1024)
li= *_i32(a,uint32(h+int32(uint32(bX)>>(uint(Z)%32))&s))
lj= *_i32(a,uint32(h+int32(uint32(bX)>>(uint(aa)%32))&s)+2048)
lk= *_i32(a,uint32(h+bX&ab<<(uint(ac)%32))+3072)
bY=kz^(lh+li^lj+lk)^bW
ll= *_i32(a,uint32(h+int32(uint32(bY)>>(uint(Y)%32))&s)+1024)
lm= *_i32(a,uint32(h+int32(uint32(bY)>>(uint(Z)%32))&s))
ln= *_i32(a,uint32(h+int32(uint32(bY)>>(uint(aa)%32))&s)+2048)
lo= *_i32(a,uint32(h+bY&ab<<(uint(ac)%32))+3072)
bZ=ky^(ll+lm^ln+lo)^bX
lp= *_i32(a,uint32(h+int32(uint32(bZ)>>(uint(Y)%32))&s)+1024)
lq= *_i32(a,uint32(h+int32(uint32(bZ)>>(uint(Z)%32))&s))
lr= *_i32(a,uint32(h+int32(uint32(bZ)>>(uint(aa)%32))&s)+2048)
ls= *_i32(a,uint32(h+bZ&ab<<(uint(ac)%32))+3072)
b0=kx^(lp+lq^lr+ls)^bY
lt= *_i32(a,uint32(h+int32(uint32(b0)>>(uint(Y)%32))&s)+1024)
lu= *_i32(a,uint32(h+int32(uint32(b0)>>(uint(Z)%32))&s))
lv= *_i32(a,uint32(h+int32(uint32(b0)>>(uint(aa)%32))&s)+2048)
lw= *_i32(a,uint32(h+b0&ab<<(uint(ac)%32))+3072)
b1=kw^(lt+lu^lv+lw)^bZ
lx= *_i32(a,uint32(h+int32(uint32(b1)>>(uint(Y)%32))&s)+1024)
ly= *_i32(a,uint32(h+int32(uint32(b1)>>(uint(Z)%32))&s))
lz= *_i32(a,uint32(h+int32(uint32(b1)>>(uint(aa)%32))&s)+2048)
lA= *_i32(a,uint32(h+b1&ab<<(uint(ac)%32))+3072)
b2=kv^(lx+ly^lz+lA)^b0
lB= *_i32(a,uint32(h+int32(uint32(b2)>>(uint(Y)%32))&s)+1024)
lC= *_i32(a,uint32(h+int32(uint32(b2)>>(uint(Z)%32))&s))
lD= *_i32(a,uint32(h+int32(uint32(b2)>>(uint(aa)%32))&s)+2048)
lE= *_i32(a,uint32(h+b2&ab<<(uint(ac)%32))+3072)
b3=ku^(lB+lC^lD+lE)^b1
lF= *_i32(a,uint32(h+int32(uint32(b3)>>(uint(Y)%32))&s)+1024)
lG= *_i32(a,uint32(h+int32(uint32(b3)>>(uint(Z)%32))&s))
lH= *_i32(a,uint32(h+int32(uint32(b3)>>(uint(aa)%32))&s)+2048)
lI= *_i32(a,uint32(h+b3&ab<<(uint(ac)%32))+3072)
b4=kt^(lF+lG^lH+lI)^b2
lJ= *_i32(a,uint32(h+b4&ab<<(uint(ac)%32))+3072)
lK= *_i32(a,uint32(h+int32(uint32(b4)>>(uint(aa)%32))&s)+2048)
lL= *_i32(a,uint32(h+int32(uint32(b4)>>(uint(Y)%32))&s)+1024)
lM= *_i32(a,uint32(h+int32(uint32(b4)>>(uint(Z)%32))&s))
lN= *_i32(a,uint32(b)+64)
lO= *_i32(a,uint32(b)+68)
*_i32(a,uint32(dd))=lO^b4
*_i32(a,uint32(dd)+4)=lN^(lJ+(lK^(lM+lL)))^b3
rn= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+40)=rn
de=x+8
i=l0+200
lP= *_i32(a,uint32(b)+60)
lQ= *_i32(a,uint32(b)+56)
lR= *_i32(a,uint32(b)+52)
lS= *_i32(a,uint32(b)+48)
lT= *_i32(a,uint32(b)+44)
lU= *_i32(a,uint32(b)+40)
lV= *_i32(a,uint32(b)+36)
lW= *_i32(a,uint32(b)+32)
lX= *_i32(a,uint32(b)+28)
lY= *_i32(a,uint32(b)+24)
lZ= *_i32(a,uint32(b)+20)
l3= *_i32(a,uint32(b)+16)
l4= *_i32(a,uint32(b)+12)
l5= *_i32(a,uint32(b)+8)
l6= *_i32(a,uint32(b))
l7= *_i32(a,uint32(de))
b5=l6^l7
ad=14
t=1020
l8= *_i32(a,uint32(i+int32(uint32(b5)>>(uint(ad)%32))&t)+1024)
ae=22
l9= *_i32(a,uint32(i+int32(uint32(b5)>>(uint(ae)%32))&t))
af=6
ma= *_i32(a,uint32(i+int32(uint32(b5)>>(uint(af)%32))&t)+2048)
ag=255
ah=2
mb= *_i32(a,uint32(i+b5&ag<<(uint(ah)%32))+3072)
mc= *_i32(a,uint32(b)+4)
md= *_i32(a,uint32(de)+4)
b6=l8+l9^ma+mb^(mc^md)
me= *_i32(a,uint32(i+int32(uint32(b6)>>(uint(ad)%32))&t)+1024)
mf= *_i32(a,uint32(i+int32(uint32(b6)>>(uint(ae)%32))&t))
mg= *_i32(a,uint32(i+int32(uint32(b6)>>(uint(af)%32))&t)+2048)
mh= *_i32(a,uint32(i+b6&ag<<(uint(ah)%32))+3072)
b7=l5^(me+mf^mg+mh)^b5
mi= *_i32(a,uint32(i+int32(uint32(b7)>>(uint(ad)%32))&t)+1024)
mj= *_i32(a,uint32(i+int32(uint32(b7)>>(uint(ae)%32))&t))
mk= *_i32(a,uint32(i+int32(uint32(b7)>>(uint(af)%32))&t)+2048)
ml= *_i32(a,uint32(i+b7&ag<<(uint(ah)%32))+3072)
b8=l4^(mi+mj^mk+ml)^b6
mm= *_i32(a,uint32(i+int32(uint32(b8)>>(uint(ad)%32))&t)+1024)
mn= *_i32(a,uint32(i+int32(uint32(b8)>>(uint(ae)%32))&t))
mo= *_i32(a,uint32(i+int32(uint32(b8)>>(uint(af)%32))&t)+2048)
mp= *_i32(a,uint32(i+b8&ag<<(uint(ah)%32))+3072)
b9=l3^(mm+mn^mo+mp)^b7
mq= *_i32(a,uint32(i+int32(uint32(b9)>>(uint(ad)%32))&t)+1024)
mr= *_i32(a,uint32(i+int32(uint32(b9)>>(uint(ae)%32))&t))
ms= *_i32(a,uint32(i+int32(uint32(b9)>>(uint(af)%32))&t)+2048)
mt= *_i32(a,uint32(i+b9&ag<<(uint(ah)%32))+3072)
ca=lZ^(mq+mr^ms+mt)^b8
mu= *_i32(a,uint32(i+int32(uint32(ca)>>(uint(ad)%32))&t)+1024)
mv= *_i32(a,uint32(i+int32(uint32(ca)>>(uint(ae)%32))&t))
mw= *_i32(a,uint32(i+int32(uint32(ca)>>(uint(af)%32))&t)+2048)
mx= *_i32(a,uint32(i+ca&ag<<(uint(ah)%32))+3072)
cb=lY^(mu+mv^mw+mx)^b9
my= *_i32(a,uint32(i+int32(uint32(cb)>>(uint(ad)%32))&t)+1024)
mz= *_i32(a,uint32(i+int32(uint32(cb)>>(uint(ae)%32))&t))
mA= *_i32(a,uint32(i+int32(uint32(cb)>>(uint(af)%32))&t)+2048)
mB= *_i32(a,uint32(i+cb&ag<<(uint(ah)%32))+3072)
cc=lX^(my+mz^mA+mB)^ca
mC= *_i32(a,uint32(i+int32(uint32(cc)>>(uint(ad)%32))&t)+1024)
mD= *_i32(a,uint32(i+int32(uint32(cc)>>(uint(ae)%32))&t))
mE= *_i32(a,uint32(i+int32(uint32(cc)>>(uint(af)%32))&t)+2048)
mF= *_i32(a,uint32(i+cc&ag<<(uint(ah)%32))+3072)
cd=lW^(mC+mD^mE+mF)^cb
mG= *_i32(a,uint32(i+int32(uint32(cd)>>(uint(ad)%32))&t)+1024)
mH= *_i32(a,uint32(i+int32(uint32(cd)>>(uint(ae)%32))&t))
mI= *_i32(a,uint32(i+int32(uint32(cd)>>(uint(af)%32))&t)+2048)
mJ= *_i32(a,uint32(i+cd&ag<<(uint(ah)%32))+3072)
ce=lV^(mG+mH^mI+mJ)^cc
mK= *_i32(a,uint32(i+int32(uint32(ce)>>(uint(ad)%32))&t)+1024)
mL= *_i32(a,uint32(i+int32(uint32(ce)>>(uint(ae)%32))&t))
mM= *_i32(a,uint32(i+int32(uint32(ce)>>(uint(af)%32))&t)+2048)
mN= *_i32(a,uint32(i+ce&ag<<(uint(ah)%32))+3072)
cf=lU^(mK+mL^mM+mN)^cd
mO= *_i32(a,uint32(i+int32(uint32(cf)>>(uint(ad)%32))&t)+1024)
mP= *_i32(a,uint32(i+int32(uint32(cf)>>(uint(ae)%32))&t))
mQ= *_i32(a,uint32(i+int32(uint32(cf)>>(uint(af)%32))&t)+2048)
mR= *_i32(a,uint32(i+cf&ag<<(uint(ah)%32))+3072)
cg=lT^(mO+mP^mQ+mR)^ce
mS= *_i32(a,uint32(i+int32(uint32(cg)>>(uint(ad)%32))&t)+1024)
mT= *_i32(a,uint32(i+int32(uint32(cg)>>(uint(ae)%32))&t))
mU= *_i32(a,uint32(i+int32(uint32(cg)>>(uint(af)%32))&t)+2048)
mV= *_i32(a,uint32(i+cg&ag<<(uint(ah)%32))+3072)
ch=lS^(mS+mT^mU+mV)^cf
mW= *_i32(a,uint32(i+int32(uint32(ch)>>(uint(ad)%32))&t)+1024)
mX= *_i32(a,uint32(i+int32(uint32(ch)>>(uint(ae)%32))&t))
mY= *_i32(a,uint32(i+int32(uint32(ch)>>(uint(af)%32))&t)+2048)
mZ= *_i32(a,uint32(i+ch&ag<<(uint(ah)%32))+3072)
ci=lR^(mW+mX^mY+mZ)^cg
m0= *_i32(a,uint32(i+int32(uint32(ci)>>(uint(ad)%32))&t)+1024)
m1= *_i32(a,uint32(i+int32(uint32(ci)>>(uint(ae)%32))&t))
m2= *_i32(a,uint32(i+int32(uint32(ci)>>(uint(af)%32))&t)+2048)
m3= *_i32(a,uint32(i+ci&ag<<(uint(ah)%32))+3072)
cj=lQ^(m0+m1^m2+m3)^ch
m4= *_i32(a,uint32(i+int32(uint32(cj)>>(uint(ad)%32))&t)+1024)
m5= *_i32(a,uint32(i+int32(uint32(cj)>>(uint(ae)%32))&t))
m6= *_i32(a,uint32(i+int32(uint32(cj)>>(uint(af)%32))&t)+2048)
m7= *_i32(a,uint32(i+cj&ag<<(uint(ah)%32))+3072)
ck=lP^(m4+m5^m6+m7)^ci
m8= *_i32(a,uint32(i+ck&ag<<(uint(ah)%32))+3072)
m9= *_i32(a,uint32(i+int32(uint32(ck)>>(uint(af)%32))&t)+2048)
na= *_i32(a,uint32(i+int32(uint32(ck)>>(uint(ad)%32))&t)+1024)
nb= *_i32(a,uint32(i+int32(uint32(ck)>>(uint(ae)%32))&t))
nc= *_i32(a,uint32(b)+64)
nd= *_i32(a,uint32(b)+68)
*_i32(a,uint32(de))=nd^ck
*_i32(a,uint32(de)+4)=nc^(m8+(m9^(nb+na)))^cj
ro= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+48)=ro
df=x+8
j=l0+200
ne= *_i32(a,uint32(b)+60)
nf= *_i32(a,uint32(b)+56)
ng= *_i32(a,uint32(b)+52)
nh= *_i32(a,uint32(b)+48)
ni= *_i32(a,uint32(b)+44)
nj= *_i32(a,uint32(b)+40)
nk= *_i32(a,uint32(b)+36)
nl= *_i32(a,uint32(b)+32)
nm= *_i32(a,uint32(b)+28)
nn= *_i32(a,uint32(b)+24)
no= *_i32(a,uint32(b)+20)
np= *_i32(a,uint32(b)+16)
nq= *_i32(a,uint32(b)+12)
nr= *_i32(a,uint32(b)+8)
ns= *_i32(a,uint32(b))
nt= *_i32(a,uint32(df))
cl=ns^nt
ai=14
u=1020
nu= *_i32(a,uint32(j+int32(uint32(cl)>>(uint(ai)%32))&u)+1024)
aj=22
nv= *_i32(a,uint32(j+int32(uint32(cl)>>(uint(aj)%32))&u))
ak=6
nw= *_i32(a,uint32(j+int32(uint32(cl)>>(uint(ak)%32))&u)+2048)
al=255
am=2
nx= *_i32(a,uint32(j+cl&al<<(uint(am)%32))+3072)
ny= *_i32(a,uint32(b)+4)
nz= *_i32(a,uint32(df)+4)
cm=nu+nv^nw+nx^(ny^nz)
nA= *_i32(a,uint32(j+int32(uint32(cm)>>(uint(ai)%32))&u)+1024)
nB= *_i32(a,uint32(j+int32(uint32(cm)>>(uint(aj)%32))&u))
nC= *_i32(a,uint32(j+int32(uint32(cm)>>(uint(ak)%32))&u)+2048)
nD= *_i32(a,uint32(j+cm&al<<(uint(am)%32))+3072)
cn=nr^(nA+nB^nC+nD)^cl
nE= *_i32(a,uint32(j+int32(uint32(cn)>>(uint(ai)%32))&u)+1024)
nF= *_i32(a,uint32(j+int32(uint32(cn)>>(uint(aj)%32))&u))
nG= *_i32(a,uint32(j+int32(uint32(cn)>>(uint(ak)%32))&u)+2048)
nH= *_i32(a,uint32(j+cn&al<<(uint(am)%32))+3072)
co=nq^(nE+nF^nG+nH)^cm
nI= *_i32(a,uint32(j+int32(uint32(co)>>(uint(ai)%32))&u)+1024)
nJ= *_i32(a,uint32(j+int32(uint32(co)>>(uint(aj)%32))&u))
nK= *_i32(a,uint32(j+int32(uint32(co)>>(uint(ak)%32))&u)+2048)
nL= *_i32(a,uint32(j+co&al<<(uint(am)%32))+3072)
cp=np^(nI+nJ^nK+nL)^cn
nM= *_i32(a,uint32(j+int32(uint32(cp)>>(uint(ai)%32))&u)+1024)
nN= *_i32(a,uint32(j+int32(uint32(cp)>>(uint(aj)%32))&u))
nO= *_i32(a,uint32(j+int32(uint32(cp)>>(uint(ak)%32))&u)+2048)
nP= *_i32(a,uint32(j+cp&al<<(uint(am)%32))+3072)
cq=no^(nM+nN^nO+nP)^co
nQ= *_i32(a,uint32(j+int32(uint32(cq)>>(uint(ai)%32))&u)+1024)
nR= *_i32(a,uint32(j+int32(uint32(cq)>>(uint(aj)%32))&u))
nS= *_i32(a,uint32(j+int32(uint32(cq)>>(uint(ak)%32))&u)+2048)
nT= *_i32(a,uint32(j+cq&al<<(uint(am)%32))+3072)
cr=nn^(nQ+nR^nS+nT)^cp
nU= *_i32(a,uint32(j+int32(uint32(cr)>>(uint(ai)%32))&u)+1024)
nV= *_i32(a,uint32(j+int32(uint32(cr)>>(uint(aj)%32))&u))
nW= *_i32(a,uint32(j+int32(uint32(cr)>>(uint(ak)%32))&u)+2048)
nX= *_i32(a,uint32(j+cr&al<<(uint(am)%32))+3072)
cs=nm^(nU+nV^nW+nX)^cq
nY= *_i32(a,uint32(j+int32(uint32(cs)>>(uint(ai)%32))&u)+1024)
nZ= *_i32(a,uint32(j+int32(uint32(cs)>>(uint(aj)%32))&u))
n0= *_i32(a,uint32(j+int32(uint32(cs)>>(uint(ak)%32))&u)+2048)
n1= *_i32(a,uint32(j+cs&al<<(uint(am)%32))+3072)
ct=nl^(nY+nZ^n0+n1)^cr
n2= *_i32(a,uint32(j+int32(uint32(ct)>>(uint(ai)%32))&u)+1024)
n3= *_i32(a,uint32(j+int32(uint32(ct)>>(uint(aj)%32))&u))
n4= *_i32(a,uint32(j+int32(uint32(ct)>>(uint(ak)%32))&u)+2048)
n5= *_i32(a,uint32(j+ct&al<<(uint(am)%32))+3072)
cu=nk^(n2+n3^n4+n5)^cs
n6= *_i32(a,uint32(j+int32(uint32(cu)>>(uint(ai)%32))&u)+1024)
n7= *_i32(a,uint32(j+int32(uint32(cu)>>(uint(aj)%32))&u))
n8= *_i32(a,uint32(j+int32(uint32(cu)>>(uint(ak)%32))&u)+2048)
n9= *_i32(a,uint32(j+cu&al<<(uint(am)%32))+3072)
cv=nj^(n6+n7^n8+n9)^ct
oa= *_i32(a,uint32(j+int32(uint32(cv)>>(uint(ai)%32))&u)+1024)
ob= *_i32(a,uint32(j+int32(uint32(cv)>>(uint(aj)%32))&u))
oc= *_i32(a,uint32(j+int32(uint32(cv)>>(uint(ak)%32))&u)+2048)
od= *_i32(a,uint32(j+cv&al<<(uint(am)%32))+3072)
cw=ni^(oa+ob^oc+od)^cu
oe= *_i32(a,uint32(j+int32(uint32(cw)>>(uint(ai)%32))&u)+1024)
of= *_i32(a,uint32(j+int32(uint32(cw)>>(uint(aj)%32))&u))
og= *_i32(a,uint32(j+int32(uint32(cw)>>(uint(ak)%32))&u)+2048)
oh= *_i32(a,uint32(j+cw&al<<(uint(am)%32))+3072)
cx=nh^(oe+of^og+oh)^cv
oi= *_i32(a,uint32(j+int32(uint32(cx)>>(uint(ai)%32))&u)+1024)
oj= *_i32(a,uint32(j+int32(uint32(cx)>>(uint(aj)%32))&u))
ok= *_i32(a,uint32(j+int32(uint32(cx)>>(uint(ak)%32))&u)+2048)
ol= *_i32(a,uint32(j+cx&al<<(uint(am)%32))+3072)
cy=ng^(oi+oj^ok+ol)^cw
om= *_i32(a,uint32(j+int32(uint32(cy)>>(uint(ai)%32))&u)+1024)
on= *_i32(a,uint32(j+int32(uint32(cy)>>(uint(aj)%32))&u))
oo= *_i32(a,uint32(j+int32(uint32(cy)>>(uint(ak)%32))&u)+2048)
op= *_i32(a,uint32(j+cy&al<<(uint(am)%32))+3072)
cz=nf^(om+on^oo+op)^cx
oq= *_i32(a,uint32(j+int32(uint32(cz)>>(uint(ai)%32))&u)+1024)
or= *_i32(a,uint32(j+int32(uint32(cz)>>(uint(aj)%32))&u))
os= *_i32(a,uint32(j+int32(uint32(cz)>>(uint(ak)%32))&u)+2048)
ot= *_i32(a,uint32(j+cz&al<<(uint(am)%32))+3072)
cA=ne^(oq+or^os+ot)^cy
ou= *_i32(a,uint32(j+cA&al<<(uint(am)%32))+3072)
ov= *_i32(a,uint32(j+int32(uint32(cA)>>(uint(ak)%32))&u)+2048)
ow= *_i32(a,uint32(j+int32(uint32(cA)>>(uint(ai)%32))&u)+1024)
ox= *_i32(a,uint32(j+int32(uint32(cA)>>(uint(aj)%32))&u))
oy= *_i32(a,uint32(b)+64)
oz= *_i32(a,uint32(b)+68)
*_i32(a,uint32(df))=oz^cA
*_i32(a,uint32(df)+4)=oy^(ou+(ov^(ox+ow)))^cz
rp= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+56)=rp
dg=x+8
k=l0+200
oA= *_i32(a,uint32(b)+60)
oB= *_i32(a,uint32(b)+56)
oC= *_i32(a,uint32(b)+52)
oD= *_i32(a,uint32(b)+48)
oE= *_i32(a,uint32(b)+44)
oF= *_i32(a,uint32(b)+40)
oG= *_i32(a,uint32(b)+36)
oH= *_i32(a,uint32(b)+32)
oI= *_i32(a,uint32(b)+28)
oJ= *_i32(a,uint32(b)+24)
oK= *_i32(a,uint32(b)+20)
oL= *_i32(a,uint32(b)+16)
oM= *_i32(a,uint32(b)+12)
oN= *_i32(a,uint32(b)+8)
oO= *_i32(a,uint32(b))
oP= *_i32(a,uint32(dg))
cB=oO^oP
an=14
v=1020
oQ= *_i32(a,uint32(k+int32(uint32(cB)>>(uint(an)%32))&v)+1024)
ao=22
oR= *_i32(a,uint32(k+int32(uint32(cB)>>(uint(ao)%32))&v))
ap=6
oS= *_i32(a,uint32(k+int32(uint32(cB)>>(uint(ap)%32))&v)+2048)
aq=255
ar=2
oT= *_i32(a,uint32(k+cB&aq<<(uint(ar)%32))+3072)
oU= *_i32(a,uint32(b)+4)
oV= *_i32(a,uint32(dg)+4)
cC=oQ+oR^oS+oT^(oU^oV)
oW= *_i32(a,uint32(k+int32(uint32(cC)>>(uint(an)%32))&v)+1024)
oX= *_i32(a,uint32(k+int32(uint32(cC)>>(uint(ao)%32))&v))
oY= *_i32(a,uint32(k+int32(uint32(cC)>>(uint(ap)%32))&v)+2048)
oZ= *_i32(a,uint32(k+cC&aq<<(uint(ar)%32))+3072)
cD=oN^(oW+oX^oY+oZ)^cB
o0= *_i32(a,uint32(k+int32(uint32(cD)>>(uint(an)%32))&v)+1024)
o1= *_i32(a,uint32(k+int32(uint32(cD)>>(uint(ao)%32))&v))
o2= *_i32(a,uint32(k+int32(uint32(cD)>>(uint(ap)%32))&v)+2048)
o3= *_i32(a,uint32(k+cD&aq<<(uint(ar)%32))+3072)
cE=oM^(o0+o1^o2+o3)^cC
o4= *_i32(a,uint32(k+int32(uint32(cE)>>(uint(an)%32))&v)+1024)
o5= *_i32(a,uint32(k+int32(uint32(cE)>>(uint(ao)%32))&v))
o6= *_i32(a,uint32(k+int32(uint32(cE)>>(uint(ap)%32))&v)+2048)
o7= *_i32(a,uint32(k+cE&aq<<(uint(ar)%32))+3072)
cF=oL^(o4+o5^o6+o7)^cD
o8= *_i32(a,uint32(k+int32(uint32(cF)>>(uint(an)%32))&v)+1024)
o9= *_i32(a,uint32(k+int32(uint32(cF)>>(uint(ao)%32))&v))
pa= *_i32(a,uint32(k+int32(uint32(cF)>>(uint(ap)%32))&v)+2048)
pb= *_i32(a,uint32(k+cF&aq<<(uint(ar)%32))+3072)
cG=oK^(o8+o9^pa+pb)^cE
pc= *_i32(a,uint32(k+int32(uint32(cG)>>(uint(an)%32))&v)+1024)
pd= *_i32(a,uint32(k+int32(uint32(cG)>>(uint(ao)%32))&v))
pe= *_i32(a,uint32(k+int32(uint32(cG)>>(uint(ap)%32))&v)+2048)
pf= *_i32(a,uint32(k+cG&aq<<(uint(ar)%32))+3072)
cH=oJ^(pc+pd^pe+pf)^cF
pg= *_i32(a,uint32(k+int32(uint32(cH)>>(uint(an)%32))&v)+1024)
ph= *_i32(a,uint32(k+int32(uint32(cH)>>(uint(ao)%32))&v))
pi= *_i32(a,uint32(k+int32(uint32(cH)>>(uint(ap)%32))&v)+2048)
pj= *_i32(a,uint32(k+cH&aq<<(uint(ar)%32))+3072)
cI=oI^(pg+ph^pi+pj)^cG
pk= *_i32(a,uint32(k+int32(uint32(cI)>>(uint(an)%32))&v)+1024)
pl= *_i32(a,uint32(k+int32(uint32(cI)>>(uint(ao)%32))&v))
pm= *_i32(a,uint32(k+int32(uint32(cI)>>(uint(ap)%32))&v)+2048)
pn= *_i32(a,uint32(k+cI&aq<<(uint(ar)%32))+3072)
cJ=oH^(pk+pl^pm+pn)^cH
po= *_i32(a,uint32(k+int32(uint32(cJ)>>(uint(an)%32))&v)+1024)
pp= *_i32(a,uint32(k+int32(uint32(cJ)>>(uint(ao)%32))&v))
pq= *_i32(a,uint32(k+int32(uint32(cJ)>>(uint(ap)%32))&v)+2048)
pr= *_i32(a,uint32(k+cJ&aq<<(uint(ar)%32))+3072)
cK=oG^(po+pp^pq+pr)^cI
ps= *_i32(a,uint32(k+int32(uint32(cK)>>(uint(an)%32))&v)+1024)
pt= *_i32(a,uint32(k+int32(uint32(cK)>>(uint(ao)%32))&v))
pu= *_i32(a,uint32(k+int32(uint32(cK)>>(uint(ap)%32))&v)+2048)
pv= *_i32(a,uint32(k+cK&aq<<(uint(ar)%32))+3072)
cL=oF^(ps+pt^pu+pv)^cJ
pw= *_i32(a,uint32(k+int32(uint32(cL)>>(uint(an)%32))&v)+1024)
px= *_i32(a,uint32(k+int32(uint32(cL)>>(uint(ao)%32))&v))
py= *_i32(a,uint32(k+int32(uint32(cL)>>(uint(ap)%32))&v)+2048)
pz= *_i32(a,uint32(k+cL&aq<<(uint(ar)%32))+3072)
cM=oE^(pw+px^py+pz)^cK
pA= *_i32(a,uint32(k+int32(uint32(cM)>>(uint(an)%32))&v)+1024)
pB= *_i32(a,uint32(k+int32(uint32(cM)>>(uint(ao)%32))&v))
pC= *_i32(a,uint32(k+int32(uint32(cM)>>(uint(ap)%32))&v)+2048)
pD= *_i32(a,uint32(k+cM&aq<<(uint(ar)%32))+3072)
cN=oD^(pA+pB^pC+pD)^cL
pE= *_i32(a,uint32(k+int32(uint32(cN)>>(uint(an)%32))&v)+1024)
pF= *_i32(a,uint32(k+int32(uint32(cN)>>(uint(ao)%32))&v))
pG= *_i32(a,uint32(k+int32(uint32(cN)>>(uint(ap)%32))&v)+2048)
pH= *_i32(a,uint32(k+cN&aq<<(uint(ar)%32))+3072)
cO=oC^(pE+pF^pG+pH)^cM
pI= *_i32(a,uint32(k+int32(uint32(cO)>>(uint(an)%32))&v)+1024)
pJ= *_i32(a,uint32(k+int32(uint32(cO)>>(uint(ao)%32))&v))
pK= *_i32(a,uint32(k+int32(uint32(cO)>>(uint(ap)%32))&v)+2048)
pL= *_i32(a,uint32(k+cO&aq<<(uint(ar)%32))+3072)
cP=oB^(pI+pJ^pK+pL)^cN
pM= *_i32(a,uint32(k+int32(uint32(cP)>>(uint(an)%32))&v)+1024)
pN= *_i32(a,uint32(k+int32(uint32(cP)>>(uint(ao)%32))&v))
pO= *_i32(a,uint32(k+int32(uint32(cP)>>(uint(ap)%32))&v)+2048)
pP= *_i32(a,uint32(k+cP&aq<<(uint(ar)%32))+3072)
cQ=oA^(pM+pN^pO+pP)^cO
pQ= *_i32(a,uint32(k+cQ&aq<<(uint(ar)%32))+3072)
pR= *_i32(a,uint32(k+int32(uint32(cQ)>>(uint(ap)%32))&v)+2048)
pS= *_i32(a,uint32(k+int32(uint32(cQ)>>(uint(an)%32))&v)+1024)
pT= *_i32(a,uint32(k+int32(uint32(cQ)>>(uint(ao)%32))&v))
pU= *_i32(a,uint32(b)+64)
pV= *_i32(a,uint32(b)+68)
*_i32(a,uint32(dg))=pV^cQ
*_i32(a,uint32(dg)+4)=pU^(pQ+(pR^(pT+pS)))^cP
rq= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+64)=rq
dn=l0+204
dx= -2
for{dh=x+8
l=l0+200
pW= *_i32(a,uint32(b)+60)
pX= *_i32(a,uint32(b)+56)
pY= *_i32(a,uint32(b)+52)
pZ= *_i32(a,uint32(b)+48)
p0= *_i32(a,uint32(b)+44)
p1= *_i32(a,uint32(b)+40)
p2= *_i32(a,uint32(b)+36)
p3= *_i32(a,uint32(b)+32)
p4= *_i32(a,uint32(b)+28)
p5= *_i32(a,uint32(b)+24)
p6= *_i32(a,uint32(b)+20)
p7= *_i32(a,uint32(b)+16)
p8= *_i32(a,uint32(b)+12)
p9= *_i32(a,uint32(b)+8)
qa= *_i32(a,uint32(b))
qb= *_i32(a,uint32(dh))
cR=qa^qb
as=14
w=1020
qc= *_i32(a,uint32(l+int32(uint32(cR)>>(uint(as)%32))&w)+1024)
at=22
qd= *_i32(a,uint32(l+int32(uint32(cR)>>(uint(at)%32))&w))
au=6
qe= *_i32(a,uint32(l+int32(uint32(cR)>>(uint(au)%32))&w)+2048)
av=255
aw=2
qf= *_i32(a,uint32(l+cR&av<<(uint(aw)%32))+3072)
qg= *_i32(a,uint32(b)+4)
qh= *_i32(a,uint32(dh)+4)
cS=qc+qd^qe+qf^(qg^qh)
qi= *_i32(a,uint32(l+int32(uint32(cS)>>(uint(as)%32))&w)+1024)
qj= *_i32(a,uint32(l+int32(uint32(cS)>>(uint(at)%32))&w))
qk= *_i32(a,uint32(l+int32(uint32(cS)>>(uint(au)%32))&w)+2048)
ql= *_i32(a,uint32(l+cS&av<<(uint(aw)%32))+3072)
cT=p9^(qi+qj^qk+ql)^cR
qm= *_i32(a,uint32(l+int32(uint32(cT)>>(uint(as)%32))&w)+1024)
qn= *_i32(a,uint32(l+int32(uint32(cT)>>(uint(at)%32))&w))
qo= *_i32(a,uint32(l+int32(uint32(cT)>>(uint(au)%32))&w)+2048)
qp= *_i32(a,uint32(l+cT&av<<(uint(aw)%32))+3072)
cU=p8^(qm+qn^qo+qp)^cS
qq= *_i32(a,uint32(l+int32(uint32(cU)>>(uint(as)%32))&w)+1024)
qr= *_i32(a,uint32(l+int32(uint32(cU)>>(uint(at)%32))&w))
qs= *_i32(a,uint32(l+int32(uint32(cU)>>(uint(au)%32))&w)+2048)
qt= *_i32(a,uint32(l+cU&av<<(uint(aw)%32))+3072)
cV=p7^(qq+qr^qs+qt)^cT
qu= *_i32(a,uint32(l+int32(uint32(cV)>>(uint(as)%32))&w)+1024)
qv= *_i32(a,uint32(l+int32(uint32(cV)>>(uint(at)%32))&w))
qw= *_i32(a,uint32(l+int32(uint32(cV)>>(uint(au)%32))&w)+2048)
qx= *_i32(a,uint32(l+cV&av<<(uint(aw)%32))+3072)
cW=p6^(qu+qv^qw+qx)^cU
qy= *_i32(a,uint32(l+int32(uint32(cW)>>(uint(as)%32))&w)+1024)
qz= *_i32(a,uint32(l+int32(uint32(cW)>>(uint(at)%32))&w))
qA= *_i32(a,uint32(l+int32(uint32(cW)>>(uint(au)%32))&w)+2048)
qB= *_i32(a,uint32(l+cW&av<<(uint(aw)%32))+3072)
cX=p5^(qy+qz^qA+qB)^cV
qC= *_i32(a,uint32(l+int32(uint32(cX)>>(uint(as)%32))&w)+1024)
qD= *_i32(a,uint32(l+int32(uint32(cX)>>(uint(at)%32))&w))
qE= *_i32(a,uint32(l+int32(uint32(cX)>>(uint(au)%32))&w)+2048)
qF= *_i32(a,uint32(l+cX&av<<(uint(aw)%32))+3072)
cY=p4^(qC+qD^qE+qF)^cW
qG= *_i32(a,uint32(l+int32(uint32(cY)>>(uint(as)%32))&w)+1024)
qH= *_i32(a,uint32(l+int32(uint32(cY)>>(uint(at)%32))&w))
qI= *_i32(a,uint32(l+int32(uint32(cY)>>(uint(au)%32))&w)+2048)
qJ= *_i32(a,uint32(l+cY&av<<(uint(aw)%32))+3072)
cZ=p3^(qG+qH^qI+qJ)^cX
qK= *_i32(a,uint32(l+int32(uint32(cZ)>>(uint(as)%32))&w)+1024)
qL= *_i32(a,uint32(l+int32(uint32(cZ)>>(uint(at)%32))&w))
qM= *_i32(a,uint32(l+int32(uint32(cZ)>>(uint(au)%32))&w)+2048)
qN= *_i32(a,uint32(l+cZ&av<<(uint(aw)%32))+3072)
c0=p2^(qK+qL^qM+qN)^cY
qO= *_i32(a,uint32(l+int32(uint32(c0)>>(uint(as)%32))&w)+1024)
qP= *_i32(a,uint32(l+int32(uint32(c0)>>(uint(at)%32))&w))
qQ= *_i32(a,uint32(l+int32(uint32(c0)>>(uint(au)%32))&w)+2048)
qR= *_i32(a,uint32(l+c0&av<<(uint(aw)%32))+3072)
c1=p1^(qO+qP^qQ+qR)^cZ
qS= *_i32(a,uint32(l+int32(uint32(c1)>>(uint(as)%32))&w)+1024)
qT= *_i32(a,uint32(l+int32(uint32(c1)>>(uint(at)%32))&w))
qU= *_i32(a,uint32(l+int32(uint32(c1)>>(uint(au)%32))&w)+2048)
qV= *_i32(a,uint32(l+c1&av<<(uint(aw)%32))+3072)
c2=p0^(qS+qT^qU+qV)^c0
qW= *_i32(a,uint32(l+int32(uint32(c2)>>(uint(as)%32))&w)+1024)
qX= *_i32(a,uint32(l+int32(uint32(c2)>>(uint(at)%32))&w))
qY= *_i32(a,uint32(l+int32(uint32(c2)>>(uint(au)%32))&w)+2048)
qZ= *_i32(a,uint32(l+c2&av<<(uint(aw)%32))+3072)
c3=pZ^(qW+qX^qY+qZ)^c1
q0= *_i32(a,uint32(l+int32(uint32(c3)>>(uint(as)%32))&w)+1024)
q1= *_i32(a,uint32(l+int32(uint32(c3)>>(uint(at)%32))&w))
q2= *_i32(a,uint32(l+int32(uint32(c3)>>(uint(au)%32))&w)+2048)
q3= *_i32(a,uint32(l+c3&av<<(uint(aw)%32))+3072)
c4=pY^(q0+q1^q2+q3)^c2
q4= *_i32(a,uint32(l+int32(uint32(c4)>>(uint(as)%32))&w)+1024)
q5= *_i32(a,uint32(l+int32(uint32(c4)>>(uint(at)%32))&w))
q6= *_i32(a,uint32(l+int32(uint32(c4)>>(uint(au)%32))&w)+2048)
q7= *_i32(a,uint32(l+c4&av<<(uint(aw)%32))+3072)
c5=pX^(q4+q5^q6+q7)^c3
q8= *_i32(a,uint32(l+int32(uint32(c5)>>(uint(as)%32))&w)+1024)
q9= *_i32(a,uint32(l+int32(uint32(c5)>>(uint(at)%32))&w))
ra= *_i32(a,uint32(l+int32(uint32(c5)>>(uint(au)%32))&w)+2048)
rb= *_i32(a,uint32(l+c5&av<<(uint(aw)%32))+3072)
c6=pW^(q8+q9^ra+rb)^c4
rc= *_i32(a,uint32(l+c6&av<<(uint(aw)%32))+3072)
rd= *_i32(a,uint32(l+int32(uint32(c6)>>(uint(au)%32))&w)+2048)
re= *_i32(a,uint32(l+int32(uint32(c6)>>(uint(as)%32))&w)+1024)
rf= *_i32(a,uint32(l+int32(uint32(c6)>>(uint(at)%32))&w))
rg= *_i32(a,uint32(b)+64)
rh= *_i32(a,uint32(b)+68)
*_i32(a,uint32(dh))=rh^c6
*_i32(a,uint32(dh)+4)=rg^(rc+(rd^(rf+re)))^c5
rr= *_i64(a,uint32(x)+8)
*_i64(a,uint32(dn-4))=rr
dy=dx+2
if uint32(dy)<1022{dn=dn+8
dx=dy
continue
}
break
break
}
m.G0=x+16
return 1
}
func Fn22641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aI,N,c,aJ,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,O,P,aj,ak,al,l,Q,aK,aL,aM,aN,aO,am,aP,aQ int32
var n,d,e,aR,f,b,aS,g,aT,h,aU,an,aV,aW,o,aX int32
var aY,aZ,a0,ao,a1,p,a2,a3,a4,a5,ap,a6,a7,q,a8,a9 int32
var ba,bb,aq,bc,bd,r,be,bf,bg,bh,ar,bi,s,bj,bk,bl int32
var bm,as,bn,bo,t,bp,bq,br,bs,at,bt,bu,u,bv,bw,bx int32
var by,au,bz,v,bA,bB,bC,bD,av,bE,bF,w,bG,bH,bI,bJ int32
var aw,bK,bL,x,bM,bN,bO,bP,R,bQ,y,bR,bS,bT,bU,S int32
var bV,bW,bX,bY,z,A,B,bZ,C,i,b0,D,b1,E,b2,ax int32
var b3,b4,F,b5,b6,b7,b8,ay,b9,G,ca,cb,cc,cd,az,ce int32
var cf,H,cg,ch,ci,cj,aA,aB,I,aC,aD,J,K,j,k,T int32
var ck,cl,cm,L,U,aE,aF,cn,aG,co,aH,cp,cq,cr,cs,V int32
aI=m.G0
N=16
c=aI-N
m.G0=c
aJ= *_i32(a,uint32(l5))
W=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(c)+15)=uint8(W)
X=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(c)+14)=uint8(X)
Y=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(c)+13)=uint8(Y)
Z=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(c)+12)=uint8(Z)
aa=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(c)+11)=uint8(aa)
ab=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(c)+10)=uint8(ab)
ac=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(c)+9)=uint8(ac)
ad=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(c)+8)=uint8(ad)
ae=24
af=8
ag=W|(Y<<(uint(N)%32)|Z<<(uint(ae)%32)|X<<(uint(af)%32))
*_i32(a,uint32(c)+4)=ag
ah=aa|(ac<<(uint(N)%32)|ad<<(uint(ae)%32)|ab<<(uint(af)%32))
*_i32(a,uint32(c))=ah
ai=aJ&7
if l2==0{V=ai
}else{O=l0
P=l1
aj=l2
ak=ag
al=ah
l=ai
Q=0
for{if l==0{aK= *_i32(a,uint32(l3)+88)
aL= *_i32(a,uint32(l3)+64)
aM= *_i32(a,uint32(l3)+40)
aN= *_i32(a,uint32(l3)+16)
aO= *_i32(a,uint32(c))
am= *_i32(a,uint32(c)+4)
aP= *_i32(a,uint32(l3))
aQ= *_i32(a,uint32(l3)+4)
n=base.I32_rotl(am+aP,aQ)
d=255
e=2
aR= *_i32(a,uint32(n&d<<(uint(e)%32))+uint32(_consts[120]))
f=6
b=1020
aS= *_i32(a,uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[121]))
g=22
aT= *_i32(a,uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[122]))
h=14
aU= *_i32(a,uint32(int32(uint32(n)>>(uint(h)%32))&b)+uint32(_consts[123]))
an=aO^(aR^aS-aT+aU)
aV= *_i32(a,uint32(l3)+8)
aW= *_i32(a,uint32(l3)+12)
o=base.I32_rotl(an^aV,aW)
aX= *_i32(a,uint32(int32(uint32(o)>>(uint(h)%32))&b)+uint32(_consts[123]))
aY= *_i32(a,uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[122]))
aZ= *_i32(a,uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[121]))
a0= *_i32(a,uint32(o&d<<(uint(e)%32))+uint32(_consts[120]))
ao=aX^(aY+(aZ-a0))^am
a1= *_i32(a,uint32(l3)+20)
p=base.I32_rotl(aN-ao,a1)
a2= *_i32(a,uint32(p&d<<(uint(e)%32))+uint32(_consts[120]))
a3= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[121]))
a4= *_i32(a,uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[122]))
a5= *_i32(a,uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[123]))
ap=a2+a3^a4-a5^an
a6= *_i32(a,uint32(l3)+24)
a7= *_i32(a,uint32(l3)+28)
q=base.I32_rotl(ap+a6,a7)
a8= *_i32(a,uint32(q&d<<(uint(e)%32))+uint32(_consts[120]))
a9= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[121]))
ba= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[122]))
bb= *_i32(a,uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[123]))
aq=a8^a9-ba+bb^ao
bc= *_i32(a,uint32(l3)+32)
bd= *_i32(a,uint32(l3)+36)
r=base.I32_rotl(aq^bc,bd)
be= *_i32(a,uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[123]))
bf= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[122]))
bg= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[121]))
bh= *_i32(a,uint32(r&d<<(uint(e)%32))+uint32(_consts[120]))
ar=be^(bf+(bg-bh))^ap
bi= *_i32(a,uint32(l3)+44)
s=base.I32_rotl(aM-ar,bi)
bj= *_i32(a,uint32(s&d<<(uint(e)%32))+uint32(_consts[120]))
bk= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[121]))
bl= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[122]))
bm= *_i32(a,uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[123]))
as=bj+bk^bl-bm^aq
bn= *_i32(a,uint32(l3)+48)
bo= *_i32(a,uint32(l3)+52)
t=base.I32_rotl(as+bn,bo)
bp= *_i32(a,uint32(t&d<<(uint(e)%32))+uint32(_consts[120]))
bq= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[121]))
br= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[122]))
bs= *_i32(a,uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[123]))
at=bp^bq-br+bs^ar
bt= *_i32(a,uint32(l3)+56)
bu= *_i32(a,uint32(l3)+60)
u=base.I32_rotl(at^bt,bu)
bv= *_i32(a,uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[123]))
bw= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[122]))
bx= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[121]))
by= *_i32(a,uint32(u&d<<(uint(e)%32))+uint32(_consts[120]))
au=bv^(bw+(bx-by))^as
bz= *_i32(a,uint32(l3)+68)
v=base.I32_rotl(aL-au,bz)
bA= *_i32(a,uint32(v&d<<(uint(e)%32))+uint32(_consts[120]))
bB= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[121]))
bC= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[122]))
bD= *_i32(a,uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[123]))
av=bA+bB^bC-bD^at
bE= *_i32(a,uint32(l3)+72)
bF= *_i32(a,uint32(l3)+76)
w=base.I32_rotl(av+bE,bF)
bG= *_i32(a,uint32(w&d<<(uint(e)%32))+uint32(_consts[120]))
bH= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[121]))
bI= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[122]))
bJ= *_i32(a,uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[123]))
aw=bG^bH-bI+bJ^au
bK= *_i32(a,uint32(l3)+80)
bL= *_i32(a,uint32(l3)+84)
x=base.I32_rotl(aw^bK,bL)
bM= *_i32(a,uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[123]))
bN= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[122]))
bO= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[121]))
bP= *_i32(a,uint32(x&d<<(uint(e)%32))+uint32(_consts[120]))
R=bM^(bN+(bO-bP))^av
bQ= *_i32(a,uint32(l3)+92)
y=base.I32_rotl(aK-R,bQ)
bR= *_i32(a,uint32(y&d<<(uint(e)%32))+uint32(_consts[120]))
bS= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[121]))
bT= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[122]))
bU= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[123]))
S=bR+bS^bT-bU^aw
bV= *_i32(a,uint32(l3)+128)
if bV!=0{aA=R
aB=S
}else{bW= *_i32(a,uint32(l3)+112)
bX= *_i32(a,uint32(l3)+96)
bY= *_i32(a,uint32(l3)+100)
z=base.I32_rotl(bX+S,bY)
A=255
B=2
bZ= *_i32(a,uint32(z&A<<(uint(B)%32))+uint32(_consts[120]))
C=6
i=1020
b0= *_i32(a,uint32(int32(uint32(z)>>(uint(C)%32))&i)+uint32(_consts[121]))
D=22
b1= *_i32(a,uint32(int32(uint32(z)>>(uint(D)%32))&i)+uint32(_consts[122]))
E=14
b2= *_i32(a,uint32(int32(uint32(z)>>(uint(E)%32))&i)+uint32(_consts[123]))
ax=bZ^b0-b1+b2^R
b3= *_i32(a,uint32(l3)+104)
b4= *_i32(a,uint32(l3)+108)
F=base.I32_rotl(ax^b3,b4)
b5= *_i32(a,uint32(int32(uint32(F)>>(uint(E)%32))&i)+uint32(_consts[123]))
b6= *_i32(a,uint32(int32(uint32(F)>>(uint(D)%32))&i)+uint32(_consts[122]))
b7= *_i32(a,uint32(int32(uint32(F)>>(uint(C)%32))&i)+uint32(_consts[121]))
b8= *_i32(a,uint32(F&A<<(uint(B)%32))+uint32(_consts[120]))
ay=b5^(b6+(b7-b8))^S
b9= *_i32(a,uint32(l3)+116)
G=base.I32_rotl(bW-ay,b9)
ca= *_i32(a,uint32(G&A<<(uint(B)%32))+uint32(_consts[120]))
cb= *_i32(a,uint32(int32(uint32(G)>>(uint(C)%32))&i)+uint32(_consts[121]))
cc= *_i32(a,uint32(int32(uint32(G)>>(uint(D)%32))&i)+uint32(_consts[122]))
cd= *_i32(a,uint32(int32(uint32(G)>>(uint(E)%32))&i)+uint32(_consts[123]))
az=ca+cb^cc-cd^ax
ce= *_i32(a,uint32(l3)+120)
cf= *_i32(a,uint32(l3)+124)
H=base.I32_rotl(az+ce,cf)
cg= *_i32(a,uint32(H&A<<(uint(B)%32))+uint32(_consts[120]))
ch= *_i32(a,uint32(int32(uint32(H)>>(uint(C)%32))&i)+uint32(_consts[121]))
ci= *_i32(a,uint32(int32(uint32(H)>>(uint(D)%32))&i)+uint32(_consts[122]))
cj= *_i32(a,uint32(int32(uint32(H)>>(uint(E)%32))&i)+uint32(_consts[123]))
aA=az
aB=cg^ch-ci+cj^ay
}
*_i32(a,uint32(c))=aB
*_i32(a,uint32(c)+4)=aA
I= *_i32(a,uint32(c))
aC=16
aD= -16711936
J=8
*_i32(a,uint32(c)+8)=int32(uint32((I^base.I32_rotr(I,aC))&aD)>>(uint(J)%32))^base.I32_rotr(I,J)
K= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+12)=int32(uint32((K^base.I32_rotr(K,aC))&aD)>>(uint(J)%32))^base.I32_rotr(K,J)
j=K
k=I
T=Q+1
}else{j=ak
k=al
T=Q
}
ck=int32(*_u8(a,uint32(c+8+l)))
cl=int32(*_u8(a,uint32(O)))
cm=ck^cl
*_u8(a,uint32(P))=uint8(cm)
L=1
U=(l+L)&7
aE=aj-L
if aE!=0{O=O+L
P=P+L
aj=aE
ak=j
al=k
l=U
Q=T
continue
}
break
break
}
if T==0{V=U
}else{*_u8(a,uint32(l4)+7)=uint8(j)
*_u8(a,uint32(l4)+3)=uint8(k)
aF=8
cn=int32(uint32(j)>>(uint(aF)%32))
*_u8(a,uint32(l4)+6)=uint8(cn)
aG=16
co=int32(uint32(j)>>(uint(aG)%32))
*_u8(a,uint32(l4)+5)=uint8(co)
aH=24
cp=int32(uint32(j)>>(uint(aH)%32))
*_u8(a,uint32(l4)+4)=uint8(cp)
cq=int32(uint32(k)>>(uint(aF)%32))
*_u8(a,uint32(l4)+2)=uint8(cq)
cr=int32(uint32(k)>>(uint(aG)%32))
*_u8(a,uint32(l4)+1)=uint8(cr)
cs=int32(uint32(k)>>(uint(aH)%32))
*_u8(a,uint32(l4))=uint8(cs)
V=U
}
}
*_i32(a,uint32(l5))=V
m.G0=c+16
return
}
func Fn22798(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,q,e,r,s,t,u,v,i,w,x,y,z,j,A,g int32
var B,C,D,E,d,F,G,H,k,I,J,K,L,N,O,P int32
var Q,R,h,S,T,U,l,V,W,X,Y,Z,aa,ab,c,ac int32
var ad,f int32
var n,o,p int64
b=0
q=m.G0
e=q+ -64
m.G0=e
r=Fn22799(m,l0,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{f=b
goto c
}
t= *_i32(a,uint32(l0)+12)
if t==0{goto e
}
x= *_i32(a,uint32(l0)+20)
if x==0{goto f
}
g= *_i32(a,uint32(l0+4))
n= *_i64(a,uint32(l0)+32)
B= *_i32(a,uint32(l0)+24)
C= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+12)
d=Fn17984(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if d==0{goto g
}
J=Fn17991(m,d,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{c=b
goto b
}
L=Fn17992(m,d,E,D)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{c=b
goto b
}
O=Fn17992(m,d,C,B)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{c=b
goto b
}
Q=Fn17994(m,d,e,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{c=b
goto b
}
h=Fn18082(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if h<=0{c=b
goto b
}
if uint32(l2)<=uint32(h){goto h
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9135620,82,8877462)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l=0
Fn17930(m,57,202,l,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=b
b:Fn18832(m,e,64)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17985(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=c
c:m.G0=e- -64
return f
a:return 0
e:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9135620,214,8877837)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,57,130,i,i)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=b
goto c
f:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9135620,219,8877837)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
Fn17930(m,57,131,j,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=b
goto c
g:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9135620,69,8877462)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
k=0
Fn17930(m,57,524294,k,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=b
goto b
d:if l2!=0{goto i
}
j:c=1
goto b
k:o=n-1
l:W=Fn17991(m,d,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{c=b
goto b
}
Y=Fn17992(m,d,e,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{c=b
goto b
}
aa=Fn17994(m,d,e,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{c=b
goto b
}
p=o-1
if p!=0{o=p
goto l
}
goto d
h:if uint64(n)<2{goto d
}
goto k
i:base.MemoryCopy(m,l1,e,l2)
goto j
}
func Fn22870(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var k,l,d,n,o,p,q,e,r,s,N,t,u,v,w,x int32
var y int32
var O,P,z,A,Q,f,B,c,g,b,C,D,h,E,F,G int64
var H,I,i,J,j,K,L int64
if l0<0{goto b
}
if uint32(l0)<=26{goto c
}
p=27
q=base.I32_div_u_s(l0,p)
e=q+13
z= *_i64(a,uint32(e<<3)+uint32(_consts[124]))
r=l0-q*p
if r!=0{u=r
f=z
v=e
goto a
}
A=z
s=e
d:N= *_i32(a,uint32(s<<2)+uint32(_consts[126]))
*_i32(a,uint32(l1))=N
return A
a:B= *_i64(a,uint32(u<<3)+uint32(_consts[125]))
c=4294967295
g=B&c
b=32
C=int64(uint64(f)>>(uint(b)%64))
D=g*C
h=int64(uint64(B)>>(uint(b)%64))
E=f&c
F=h*E
G=E*g
H=int64(*_u32(a,uint32(v<<2)+uint32(_consts[126])))
I=h*H
i=D&c+F&c+int64(uint64(G)>>(uint(b)%64))+int64(uint64(I)>>(uint(b)%64))+int64(uint64(G&c+I&c+int64(uint64(g*H)>>(uint(b)%64)))>>(uint(b)%64))
w=base.I32_wrap_i64(i)
J=h*C
j=J&c+int64(uint64(D)>>(uint(b)%64))+int64(uint64(F)>>(uint(b)%64))+J&-4294967296+int64(uint64(i)>>(uint(b)%64))
if 0<=j{goto e
}
L=j
y=w
f: *_i32(a,uint32(l1))=y
return L
g:t=12-d
Q= *_i64(a,uint32(t<<3)+uint32(_consts[124]))
u=27-n
f=Q
v=t
goto a
b:if l0== -1{goto h
}
k=0-l0
l=27
d=base.I32_div_u_s(k,l)
n=k-d*l
if n!=0{goto g
}
o=13-d
O= *_i64(a,uint32(o<<3)+uint32(_consts[124]))
A=O
s=o
goto d
h: *_i32(a,uint32(l1))= -858993460
return-3689348814741910324
c: *_i32(a,uint32(l1))=0
P= *_i64(a,uint32(l0<<3)+uint32(_consts[125]))
return P
e:K=1
x=1
L=int64(uint64(i)>>31)&K|j<<(uint(K)%64)
y=w<<(uint(x)%32)|x
goto f
}
func Fn22963(m*base.Module,l0 int32){a:=m.M
var h,b,y,z,A,B,i,C,D,j,e,E,k,F,l,c int32
var d,G,n,H,I,J,K,L,N,O,P,Q,R,S,f,T int32
var o,g,U,V,p,q,r,s,W,X,t,u,Y,Z,aa,v int32
var w,x,ab,ac,ad int32
var ae int64
_,_=N,P
h=0
b= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(b)+19)=uint8(h)
y=int32(*_u8(a,uint32(l0)+8))
if y==h{goto c
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+192)
if 2<=A{goto e
}
l= *_i32(a,uint32(b)+76)
if l!=0{goto f
}
g:U= *_i32(a,uint32(b)+80)
if l0==U{goto h
}
p=2
q= *_i32(a,uint32(b)+44)
if q!=p{t=q
goto i
}
r=p
s=65407
j:W=int32(*_u16(a,uint32(b)+24))
X=W&s
*_u16(a,uint32(b)+24)=uint16(X)
t=r
i:u=t-1
*_i32(a,uint32(b)+44)=u
if u!=0{goto c
}
Y=0
*_u8(a,uint32(b)+20)=uint8(Y)
c:Z=0
*_u8(a,uint32(l0)+8)=uint8(Z)
aa=int32(*_u8(a,uint32(b)+20))
if aa!=0{goto a
}
v= *_i32(a,uint32(b)+12)
if v==0{goto a
}
*_i32(a,uint32(b)+12)=0
w= *_i32(a,uint32(v)+72)
x= *_i32(a,uint32(w)+20)
Fn22906(m,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
ac= *_i32(a,uint32(x)+228)
ae= *_i64(a,uint32(ac)+16)
if ae!=0{goto a
}
Fn22970(m,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
a:return
e:B= *_i32(a,uint32(b)+80)
if B!=l0{goto d
}
i=0
*_i32(a,uint32(b)+80)=i
C=int32(*_u16(a,uint32(b)+24))
D=C&65343
*_u16(a,uint32(b)+24)=uint16(D)
j= *_i32(a,uint32(b)+76)
if j==i{goto d
}
e=j
k:E=1
*_u8(a,uint32(e)+8)=uint8(E)
k= *_i32(a,uint32(e)+12)
if k!=0{e=k
goto k
}
d:F=1
*_u8(a,uint32(l0)+8)=uint8(F)
return
f:c=l
d=b+76
l:G= *_i32(a,uint32(c))
if l0!=G{goto m
}
n= *_i32(a,uint32(c)+12)
*_i32(a,uint32(d))=n
H= *_i32(a,uint32(c)+4)
if H==1{o=d
g=n
goto n
}
I= *(*int32)(unsafe.Add(a,_consts[127]))
if I!=0{goto o
}
p:R= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[R].(func(*base.Module,int32))(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
f=d
q:T= *_i32(a,uint32(f))
o=f
g=T
n:if g!=0{c=g
d=o
goto l
}
goto g
m:f=c+12
goto q
o:J= *(*int32)(unsafe.Add(a,_consts[129]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,c)
a=m.M
L=m.ExcPending
if L==0{N=28166848
O= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=Q-1
goto p
}
b:return
h: *_i32(a,uint32(b)+80)=0
V= *_i32(a,uint32(b)+44)
r=V
s=65343
goto j
}
func Fn23045(m*base.Module,l0 int32)int32{a:=m.M
var y,z,A,n,b,g,B,C,D,E,q,F,r,G,s,t int32
var h,H,u,d,I,J,K,L,N,O,P,i,v,e,c,Q int32
var R,S,T,j,U,V,W,o,k,X,f,w,Y int32
var x,p,Z,l,aa int64
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
m.G0=A-32
x=int64(*_i32(a,uint32(l0)+112))
if x==0{goto h
}
p=x<<1
i:n= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(n))
Z=int64(*_i32(a,uint32(b)+140))
if Z<p{goto j
}
l=p*20
d= *_i32(a,uint32(l0)+104)
if d==0{goto k
}
K= *_i32(a,uint32(b)+356)
if uint32(K)<=uint32(d){goto c
}
L= *_i32(a,uint32(b)+348)
if uint32(L)<=uint32(d){goto l
}
N= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(N){goto c
}
aa=int64(*_u16(a,uint32(b)+310))
if uint64(l)<=uint64(aa){e=b
c=d
goto e
}
c:O=Fn22873(m,b,d,l)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
i=O
m:if i==0{goto n
}
v= *_i32(a,uint32(n))
if v==0{j=i
goto d
}
e=v
c=i
e:Q= *_i32(a,uint32(e)+360)
if uint32(Q)<=uint32(c){j=c
goto d
}
R= *_i32(a,uint32(e)+348)
if uint32(R)<=uint32(c){o=c
k=128
goto f
}
S= *_i32(a,uint32(e)+352)
if uint32(c)<uint32(S){j=c
goto d
}
T=int32(*_u16(a,uint32(e)+310))
o=c
k=T
f: *_i32(a,uint32(n)+52)=k
*_i32(a,uint32(l0)+104)=o
X=base.I32_div_u_s(k,int32(20))
*_i32(a,uint32(l0)+112)=X
f=0
a:w=f
o:Y=m.G0
m.G0=Y+32
return w
g:base.Wasm_trap_unreachable()
for{}
h:p=51
goto i
j:g=7
B=int32(*_u8(a,uint32(b)+87))
if B!=0{f=g
goto a
}
C=int32(*_u8(a,uint32(b)+88))
if C!=0{f=g
goto a
}
D=1
*_u8(a,uint32(b)+87)=uint8(D)
E= *_i32(a,uint32(b)+200)
if 0<E{goto p
}
q:q=0
*_u16(a,uint32(b)+308)=uint16(q)
F= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=F+1
r= *_i32(a,uint32(b)+268)
if r==q{f=g
goto a
}
Fn22913(m,r,8402340,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
s= *_i32(a,uint32(b)+268)
*_i32(a,uint32(s)+12)=7
t= *_i32(a,uint32(s)+168)
if t==0{f=g
goto a
}
h=t
r: *_i32(a,uint32(h)+12)=7
H= *_i32(a,uint32(h)+40)
*_i32(a,uint32(h)+40)=H+1
u= *_i32(a,uint32(h)+168)
if u!=0{h=u
goto r
}
f=g
goto a
p: *_i32(a,uint32(b)+296)=1
goto q
b:return 0
d:U= *(*int32)(unsafe.Add(a,_consts[129]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
o=j
k=V
goto f
k:I=Fn22872(m,b,l)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
i=I
goto m
l:if 129<=uint64(l){goto c
}
e=b
c=d
goto e
n:w=7
goto o
}
func Fn23196(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,U,V,d,e,h,f,u,i,j,v,w,c,k,l,x int32
var y,g,z,n,W,o,X,A,B,b,C,p,Y,Z,D,E int32
var aa,ab,F,G,ac,ad,H,I,ae,af,J,K,ag,ah,L,N int32
var ai,aj,O,P,ak,al,Q,R,am,an,q,S,T,r,s int32
t=0
if l3==t{d=t
e=0
}else{U= *_i32(a,uint32(l3)+4)
V= *_i32(a,uint32(l3))
d=U
e=V
}
h=l1+l2
if l0==0{f=l1
u=e
i=d
for{j= *_i32(a,uint32(f+4))
v=16
w= -16711936
c=8
k= *_i32(a,uint32(f))
l=u+i+(int32(uint32((k^base.I32_rotr(k,v))&w)>>(uint(c)%32))^base.I32_rotr(k,c))
x=int32(uint32((j^base.I32_rotr(j,v))&w)>>(uint(c)%32))^base.I32_rotr(j,c)+i+l
y=f+c
if uint32(y)<uint32(h){f=y
u=l
i=x
continue
}
break
break
}
r=l
s=x
}else{if l2&63!=0{g=l1
z=e
n=d
for{W= *_i32(a,uint32(g))
o=W+(z+n)
X= *_i32(a,uint32(g+4))
A=o+(X+n)
B=g+8
if uint32(B)<uint32(h){g=B
z=o
n=A
continue
}
break
break
}
r=o
s=A
}else{b=l1
C=e
p=d
for{Y= *_i32(a,uint32(b+4))
Z= *_i32(a,uint32(b))
D=Z+(C+p)
E=Y+p+D
aa= *_i32(a,uint32(b+12))
ab= *_i32(a,uint32(b+8))
F=D+ab+E
G=E+aa+F
ac= *_i32(a,uint32(b+20))
ad= *_i32(a,uint32(b+16))
H=F+ad+G
I=G+ac+H
ae= *_i32(a,uint32(b+28))
af= *_i32(a,uint32(b+24))
J=H+af+I
K=I+ae+J
ag= *_i32(a,uint32(b+36))
ah= *_i32(a,uint32(b+32))
L=J+ah+K
N=K+ag+L
ai= *_i32(a,uint32(b+44))
aj= *_i32(a,uint32(b+40))
O=L+aj+N
P=N+ai+O
ak= *_i32(a,uint32(b+52))
al= *_i32(a,uint32(b+48))
Q=O+al+P
R=P+ak+Q
am= *_i32(a,uint32(b+60))
an= *_i32(a,uint32(b+56))
q=Q+an+R
S=R+am+q
T=b- -64
if uint32(T)<uint32(h){b=T
C=q
p=S
continue
}
break
break
}
r=q
s=S
}
}
*_i32(a,uint32(l4)+4)=s
*_i32(a,uint32(l4))=r
return
}
func Fn23304(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,b,g,n,o,p,x,y,z,q,r,d,h,s,i,e int32
var A,B,f,j,C,D,E,F,t,G,u,H,I,J,k,l int32
var K,v,L,c int32
w=m.G0
b=w-48
m.G0=b
g= *_i32(a,uint32(l0)+56)
n=int32(*_u8(a,uint32(l0)+9))
o=n+1
p=g+o
x=int32(*_u8(a,uint32(p)))
y=int32(*_u8(a,uint32(p)+1))
z= *_i32(a,uint32(l0)+52)
q= *_i32(a,uint32(z)+40)
r=q-l1
h=x<<8|y
i=o
d=h
s=i
c:if r<d{goto d
}
e=d+g
A=int32(*_u8(a,uint32(e)+2))
B=int32(*_u8(a,uint32(e)+3))
f=A<<8|B-l1
if 0<=f{goto e
}
I=int32(*_u8(a,uint32(e)+1))
J=int32(*_u8(a,uint32(e)))
k=I|J<<8
if uint32(d)<uint32(k){h=k
i=d
d=h
s=i
goto c
}
l=0
if k==l{c=l
goto a
}
*_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=75019
*_i32(a,uint32(b)+32)=8713303
Fn22847(m,11,9158234,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l2))=11
c=l
a:m.G0=b+48
return c
d:v=0
if d<=q-4{c=v
goto a
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=75026
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l2))=11
c=v
goto a
e:if uint32(f)<=3{goto f
}
t=d+f
if uint32(r)<uint32(t){goto g
}
u=8
H=f<<(uint(u)%32)|int32(uint32(f&65280)>>(uint(u)%32))
*_u16(a,uint32(e)+2)=uint16(H)
c=t+g
goto a
f:j=g+n
C=int32(*_u8(a,uint32(j)+7))
if 57<uint32(C){c=0
goto a
}
D=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(g+s))=uint16(D)
E=int32(*_u8(a,uint32(j)+7))
F=E+f
*_u8(a,uint32(j)+7)=uint8(F)
c=e
goto a
g: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=75004
*_i32(a,uint32(b)+16)=8713303
Fn22847(m,11,9158234,b+16)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(l2))=11
c=0
goto a
}
b:return 0
}
func Fn23534(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,r,b,s,f,t,g,u,h,c,i,v,w,x int32
var y,z,j,k,A,e,B,C,D,E,F,l,G,H,I,J int32
var K,L,N,O,P,Q,R,n,S,T,U,V int32
var d int64
_=Q
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
if l2==0{goto a
}
r= *_i32(a,uint32(l0)+40)
if r!=0{goto a
}
b=l2
d:s=int32(*_u8(a,uint32(b)+4))
if s&3!=0{goto a
}
f= *_i32(a,uint32(l1)+24)
if f==0{goto a
}
t= *_i32(a,uint32(f))
if 63<t{goto a
}
g= *_i32(a,uint32(l1)+52)
if g!=0{goto e
}
f:h=int32(*_u8(a,uint32(b)))
if h!=44{goto g
}
n= *_i32(a,uint32(b)+16)
S= *_i32(a,uint32(b)+12)
Fn23534(m,l0,l1,S)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if n==0{goto a
}
U= *_i32(a,uint32(l0)+40)
if U==0{b=n
goto d
}
a:V=m.G0
m.G0=V+32
return
c:base.Wasm_trap_unreachable()
for{}
e:u= *_i32(a,uint32(g)+16)
if u!=0{goto a
}
goto f
g:if h!=20{goto a
}
c= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(c)+24)
v= *_i32(a,uint32(i))
if v!=1{goto a
}
w=int32(*_u8(a,uint32(c)+4))
if w&8!=0{goto a
}
x=int32(*_u8(a,uint32(i)+21))
if x&4!=0{goto a
}
y= *_i32(a,uint32(c)+52)
if y!=0{goto a
}
z= *_i32(a,uint32(c)+44)
if z!=0{goto a
}
j= *_i32(a,uint32(c)+28)
k= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+44)
e=Fn23013(m,k,base.I64_extend_i32_u(A<<2+8))
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if e==0{goto a
}
C= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(e))=C+1
Fn23561(m,l0,c,-1,e)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
Fn22874(m,k,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
d=0
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i32(a,uint32(b)+8)=1
*_i32(a,uint32(b)+4)=2048
F=156
*_u8(a,uint32(b))=uint8(F)
l= *_i32(a,uint32(c)+24)
G=int32(*_u8(a,uint32(l)+23))
H=G|4
*_u8(a,uint32(l)+23)=uint8(H)
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(c)+24)
K=Fn23446(m,l0,I,J)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l1)+24)=K
if j!=0{goto h
}
i: *_i32(a,uint32(c)+24)=0
Q=Fn23516(m,l0,15639,c)
a=m.M
R=m.ExcPending
if R==0{goto a
}
b:return
h:N= *_i32(a,uint32(l1)+28)
O=Fn23421(m,l0,44,N,j)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l1)+28)=O
*_i32(a,uint32(c)+28)=0
goto i
}
func Fn23807(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,e,A,s,k,b,c,l,n,B,C,t,f,D,E int32
var F,G,d,g,o,H,I,h,u,v,J,K,L,p,q,N int32
var O,P,Q,i,w,r,R,S,T int32
var U,V,j int64
var x float64
_=G
y=Fn22857(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto d
}
e=Fn22859(m,base.I64_extend_i32_s(l1<<2|1))
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto d
}
if 0<l1{goto g
}
r=e
h:R=0
*_u8(a,uint32(r))=uint8(R)
Fn23000(m,l0,e,base.I64_extend_i32_s(r-e),15565,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
d:Fn22993(m,l0)
a=m.M
T=m.ExcPending
if T==0{return
}
a:return
g:s=l1
k=l2
b=e
i:c= *_i32(a,uint32(k))
l=int32(*_u16(a,uint32(c)+16))
if l&36!=0{goto j
}
if l&8!=0{goto k
}
n=0
if l&18==n{o=n
goto e
}
B= *_i32(a,uint32(c)+8)
if B==0{o=n
goto e
}
C=m.G0
t=16
f=C-t
m.G0=f
*_i64(a,uint32(f)+8)=0
D= *_i32(a,uint32(c)+8)
E= *_i32(a,uint32(c)+12)
F=int32(*_u8(a,uint32(c)+18))
G=Fn23037(m,D,f+8,E,F)
a=m.M
V= *_i64(a,uint32(f)+8)
m.G0=f+t
j=V
f:if 1114111<uint64(j){goto l
}
d=base.I32_wrap_i64(j)
g=d&2097151
if 127<uint32(g){goto m
}
o=g
e: *_u8(a,uint32(b))=uint8(o)
i=b+1
b:w=s-1
if w!=0{s=w
k=k+4
b=i
goto i
}
r=i
goto h
n:p=63
q=128
N=d&p|q
*_u8(a,uint32(b)+3)=uint8(N)
O=int32(uint32(d)>>18)|240
*_u8(a,uint32(b))=uint8(O)
P=int32(uint32(d)>>6)&p|q
*_u8(a,uint32(b)+2)=uint8(P)
Q=int32(uint32(d)>>12)&p|q
*_u8(a,uint32(b)+1)=uint8(Q)
i=b+4
goto b
c:u=63
v=128
J=h&u|v
*_u8(a,uint32(b)+2)=uint8(J)
K=int32(uint32(h)>>12)|224
*_u8(a,uint32(b))=uint8(K)
L=int32(uint32(h)>>6)&u|v
*_u8(a,uint32(b)+1)=uint8(L)
i=b+3
goto b
m:if uint32(g)<=2047{goto o
}
if 65535<uint32(g){goto n
}
h=g
goto c
j:U= *_i64(a,uint32(c))
j=U
goto f
k:x= *_f64(a,uint32(c))
if base.F64_gt(base.F64_abs(x),float64(9.223372036854775e+18))==0{j=base.I64_trunc_sat_f64_s(x)
goto f
}
h=65533
goto c
l:h=65533
goto c
o:H=d&63|128
*_u8(a,uint32(b)+1)=uint8(H)
I=int32(uint32(d)>>6)|192
*_u8(a,uint32(b))=uint8(I)
i=b+2
goto b
}
func Fn24051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,z,A,B,o,b,C,p,q,d,r,s,e,h,i,f int32
var j,D,t,g,u,v,k,l,E,c,w,x,F,G,H,I int32
var J,K,L,N,O,P,Q,R int32
var y int64
_,_=L,O
n=0
z=Fn37997(m,l1)
a=m.M
A=Fn22857(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto d
}
y=base.I64_extend_i32_u(z)+1
b=Fn22859(m,y)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=0
*_i32(a,uint32(l2))=p
*_i32(a,uint32(l3))=p
if b!=0{goto e
}
f: *_i32(a,uint32(l0))=7
return 0
e:q=base.I32_wrap_i64(y)
if q!=0{goto g
}
h:d=int32(*_u8(a,uint32(b)))
switch d-34{case 0,5:goto b
case 1,2,3,4:goto i
default:}
switch d-91{case 0,5:goto b
default:}
i:c=0
j:w=c+l1
x=int32(*_i8(a,uint32(w)))
if 0<=x{goto k
}
l:c=c+1
goto j
a:return 0
d:o=0
*_i32(a,uint32(l2))=o
*_i32(a,uint32(l3))=o
goto f
g:base.MemoryCopy(m,b,l1,q)
goto h
b:r=1
s=int32(*_u8(a,uint32(b)+1))
if s==0{k=r
l=n
goto c
}
if d==91{goto m
}
e=d
n:h=r
i=s
f=n
o:j=h+1
if e!=i&255{goto p
}
D=int32(*_u8(a,uint32(b+j)))
if e!=D{goto q
}
t=e
g=h+2
r: *_u8(a,uint32(b+f))=uint8(t)
u=f+1
v=int32(*_u8(a,uint32(g+b)))
if v!=0{h=g
i=v
f=u
goto o
}
k=g
l=u
c:E=0
*_u8(a,uint32(b+l))=uint8(E)
*_i32(a,uint32(l3))=1
*_i32(a,uint32(l2))=b
return k+l1
m:e=93
goto n
p:t=i
g=j
goto r
q:k=j
l=f
goto c
s:if c!=0{goto t
}
H= *(*int32)(unsafe.Add(a,_consts[127]))
if H!=0{goto u
}
v:Q= *(*int32)(unsafe.Add(a,_consts[128]))
m.T0[Q].(func(*base.Module,int32))(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
k:F=int32(*_u8(a,uint32(x)+uint32(_consts[132])))
if F==0{goto s
}
goto l
t:G=0
*_u8(a,uint32(c+b))=uint8(G)
*_i32(a,uint32(l2))=b
return w
u:I= *(*int32)(unsafe.Add(a,_consts[129]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28166848
N= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=N-J
O=28166884
P= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=P-1
goto v
}
func Fn24298(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,b,s,c,t,u,v,i,j,e,w,f,g,d,x,y int32
var z,k,l,A,h,n,o,p,B,q,C,D,E,F,G,H int32
r=m.G0
b=r-320
m.G0=b
if l0==0{goto a
}
s=int32(*_u8(a,uint32(l0)+1075))
if s&64==0{goto a
}
c= *_i32(a,uint32(l0)+2064)
if c!=0{goto d
}
v= *(*int32)(unsafe.Add(a,_consts[133]))
if v<=0{goto a
}
e:i= *_i32(a,uint32(l0)+16)
if i==0{goto a
}
j= *_i32(a,uint32(i+l1<<2+192))
if j!=0{goto f
}
if c!=0{goto g
}
c: *_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l2
Fn24494(m,l0,9165635,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
a:m.G0=b+320
return
d:t= *_i32(a,uint32(c)+4)
if t<=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<u{goto e
}
goto a
f: *_i32(a,uint32(b)+48)=l2
*_i32(a,uint32(b)+52)=l1
e=Fn24725(m,b- -64,255,9160647,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if e!=255{goto h
}
p=9490605
i:B=int32(*_u8(a,uint32(l0)+1075))
if B&64==0{goto a
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto j
}
E= *(*int32)(unsafe.Add(a,_consts[133]))
if E<=0{goto a
}
k: *_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=b- -64
Fn24494(m,l0,8606821,b+16)
a=m.M
F=m.ExcPending
if F==0{goto a
}
b:return
h:f=255-e
g=b- -64+e
d=j
l:x=int32(*_u8(a,uint32(d)+17))
y= *_i32(a,uint32(d))
z= *_i32(a,uint32(y))
*_i32(a,uint32(b)+36)=z
if x&1!=0{goto m
}
k=9603448
n: *_i32(a,uint32(b)+32)=k
l=Fn24725(m,g,f,9158529,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
h=f-l
n= *_i32(a,uint32(d)+4)
if n==0{goto o
}
if h!=0{f=h
g=g+l
d=n
goto l
}
o:if h!=0{goto p
}
o=9490605
q:p=o
goto i
m:k=9844351
goto n
p:o=9844351
goto q
j:C= *_i32(a,uint32(q)+4)
if C<=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<D{goto k
}
goto a
g:G= *_i32(a,uint32(c)+4)
if G<=0{goto a
}
goto c
goto c
}
func Fn24527(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,v,w,x,g,y,h,z,c,j,k,d,i,l,n,A int32
var B,e,b,f,q,r,C,D,E,s,t,o,F,G,p,H int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
if l1==0{goto f
}
g=l1
g:y= *(*int32)(unsafe.Add(a,_consts[134]))
h=m.T0[y].(func(*base.Module,int32)int32)(m,g+1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if h==0{goto h
}
*_i32(a,uint32(l2))=h
if g!=0{goto i
}
o=h
j:F=0
*_u8(a,uint32(o))=uint8(F)
if l3!=0{goto k
}
l:p=0
c:H=m.G0
m.G0=H+32
return p
e:base.Wasm_trap_unreachable()
for{}
f:x=Fn37997(m,l0)
a=m.M
g=x
goto g
b:return 0
h:p=27
goto c
i:c=l0
j=g
k=h
m:d=int32(*_u8(a,uint32(c)))
i= -1
if uint32(j)<3{goto n
}
if d&255!=37{goto o
}
l=int32(*_u8(a,uint32(c)+1))
if uint32((l-48)&255)<10{goto d
}
switch l-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto d
default:e=1
b=d
f=i
}
a:q=b&255
if base.B2i32(l4==3)&base.B2i32(uint32(q)<32)==0{goto p
}
q:C= *_i32(a,uint32(l2))
D= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[D].(func(*base.Module,int32))(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l2))=0
p=3
goto c
r:o=s
goto j
n:e=1
b=d
f=i
goto a
o:e=1
b=d
f=i
goto a
d:n=int32(*_u8(a,uint32(c)+2))
if uint32((n-48)&255)<10{goto s
}
switch n-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:e=1
b=d
f=i
goto a
}
s:A=int32(*_u8(a,uint32(n)+uint32(_consts[136])))
B=int32(*_u8(a,uint32(l)+uint32(_consts[136])))
e=3
b=A&15|B<<4
f= -3
goto a
t: *_u8(a,uint32(k))=uint8(b)
s=k+1
t=j+f
if t!=0{c=c+e
j=t
k=s
goto m
}
goto r
p:r=0
if base.B2i32(q==r)&base.B2i32(l4==4)==r{goto t
}
goto q
k:G= *_i32(a,uint32(l2))
*_i32(a,uint32(l3))=o-G
goto l
}
func Fn24650(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,w,b,c,f,l,n,o,x,y,p,s,t,u,z,A int32
var v,g,h,i,j,B,C,D,E,F,G,k,e,d,q int32
r=0
w=m.G0
b=w-16
m.G0=b
if l1==r{goto h
}
c=l0
f=l1
i:l=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b)+15)=uint8(l)
if uint32(f)<3{goto b
}
if l&255!=37{goto b
}
n=int32(*_u8(a,uint32(c)+1))
if uint32((n-48)&255)<10{goto e
}
switch n-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto e
default:}
b:v=1
g=f-v
h=l
i=c+v
j:if uint32((h-48)&255)<10{goto a
}
if uint32((h&-33-65)&255)<26{goto a
}
j=h&255
switch j-43{case 0:goto k
case 1:goto f
case 2,3:goto a
default:}
if j==126{goto a
}
if j!=95{goto f
}
a:B=Fn25394(m,l2,b+15,1)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
k=i
e=g
d=B
d:if e==0{q=d
goto g
}
if d==0{c=k
f=e
goto i
}
q=d
g:m.G0=b+16
return q
h:q=r
goto g
e:o=int32(*_u8(a,uint32(c)+2))
if uint32((o-48)&255)<10{goto l
}
switch o-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto b
}
l:x=int32(*_u8(a,uint32(o)+uint32(_consts[136])))
y=int32(*_u8(a,uint32(n)+uint32(_consts[136])))
p=x&15|y<<4
*_u8(a,uint32(b)+15)=uint8(p)
s=3
t=f-s
u=c+s
if p&255!=43{g=t
h=p
i=u
goto j
}
z=Fn25394(m,l2,9326915,3)
a=m.M
A=m.ExcPending
if A==0{k=u
e=t
d=z
goto d
}
c:return 0
f: *_i32(a,uint32(b))=j
F=Fn25396(m,l2,9176509,b)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
k=i
e=g
d=F
goto d
k:D=Fn25395(m,l2,9430629)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
k=i
e=g
d=D
goto d
}
func Fn24816(m*base.Module,l0 int32,l1 int64){b:=m.M
var j,a,f,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,g,B int32
var d,h,c,i,e,C,D int64
_,_,_,_,_,_,_=l,o,q,s,u,x,z
j=m.G0
a=j-128
m.G0=a
if l1<=0{goto c
}
d=base.I64_div_u_s(l1,int64(3600))
if uint64(l1)<=359999{goto d
}
e=base.I64_div_u_s(l1,int64(86400))
if uint64(l1)<=8639999{goto e
}
if uint64(l1)<=86399999{goto f
}
if uint64(l1)<=2591999999{goto g
}
if uint64(l1)<=3153599999999{goto h
}
g=7
base.MemoryCopy(m,l0,int32(8424888),g)
B=0
*(*uint8)(unsafe.Add(b,uint32(l0+g)))=uint8(B)
a:m.G0=a+128
return
c:f=7
base.MemoryCopy(m,l0,int32(9718042),f)
k=0
*(*uint8)(unsafe.Add(b,uint32(l0+f)))=uint8(k)
goto a
d:h=d*-3600+l1
c=base.I64_div_s(h,int64(60))
if uint64(l1)<=35999{goto i
}
*(*int64)(unsafe.Add(b,uint32(a)+56))=c
*(*int64)(unsafe.Add(b,uint32(a)+48))=d
q=Fn24725(m,l0,8,8780124,a+48)
b=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
i:i=c*-60+h
if 3600<=uint64(l1){goto j
}
*(*int64)(unsafe.Add(b,uint32(a)+8))=i
*(*int64)(unsafe.Add(b,uint32(a)))=c
o=Fn24725(m,l0,8,9010549,a)
b=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
j: *(*int64)(unsafe.Add(b,uint32(a+32)))=i
*(*int64)(unsafe.Add(b,uint32(a)+24))=c
*(*int64)(unsafe.Add(b,uint32(a)+16))=d
l=Fn24725(m,l0,8,9010530,a+16)
b=m.M
n=m.ExcPending
if n==0{goto a
}
b:return
e: *(*int64)(unsafe.Add(b,uint32(a)+64))=e
C=base.I64_div_s(e*-86400+l1,int64(3600))
*(*int64)(unsafe.Add(b,uint32(a)+72))=C
s=Fn24725(m,l0,8,8830939,a- -64)
b=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
f: *(*int64)(unsafe.Add(b,uint32(a)+80))=e
u=Fn24725(m,l0,8,9076364,a+80)
b=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
g:w=base.I32_div_u_s(base.I32_wrap_i64(l1),int32(2592000))
*(*int64)(unsafe.Add(b,uint32(a)+96))=base.I64_extend_i32_u(w)
x=Fn24725(m,l0,8,8780117,a+96)
b=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
h:D=base.I64_div_u_s(l1,int64(31536000))
*(*int64)(unsafe.Add(b,uint32(a)+112))=D
z=Fn24725(m,l0,8,8420060,a+112)
b=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
goto a
}
func Fn24900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,ax,c,ay,U,az,s,V,d,W,b,t,j,k,X,Y int32
var Z,aA,u,aa,e,ab,ac,aB,v,ad,w,x,y,z,ae,aC int32
var aD,aE,af,A,B,l,ag,C,D,E,aF,aG,aH,i,aI,F int32
var ah,G,H,I,J,ai,aJ,aK,aL,aj,K,L,n,ak,N,O int32
var P,aM,aN,aO,o,p,q,al,aP,aQ,aR,f,am,r,aS,Q int32
var an,aT,ao,aU,aV,aW,aX,g,aY,ap,aq,aZ,h,ar,as,at int32
var au,a0,a1,R,a2,av,aw,a3,a4,a5,S int32
T=0
ax= *_i32(a,uint32(l0)+16)
c=Fn25192(m,ax,8746239)
a=m.M
ay=m.ExcPending
if ay!=0{goto d
}
U=0
*_u8(a,uint32(l1))=uint8(U)
if c==U{goto l
}
az= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(az)+432)
if s==0{h=T
goto a
}
V=int32(*_u8(a,uint32(s)))
if V==0{h=T
goto a
}
d=c+88
W=V
b=s
m:t=W
j=0
n:k=b+j
X=t&255
if X!=0{goto o
}
Y=0
p:if Y!=0{goto q
}
u=k+1
aa=t
e=0
r:ab=aa&255
if ab==0{goto h
}
if ab==59{goto h
}
ac=1
aB=int32(*_u8(a,uint32(e+k+ac)))
aa=aB
e=e+ac
goto r
d:return 0
l:return 2
e:return S
i:au=1
*_i32(a,uint32(c)+128)=au
base.MemoryCopy(m,c+136,int32(9511338),au)
a0=0
*_u8(a,uint32(c+137))=uint8(a0)
a1= *_i32(a,uint32(l0)+16)
R=Fn25192(m,a1,8746239)
a=m.M
a2=m.ExcPending
if a2!=0{goto d
}
av=0
*_u8(a,uint32(l1))=uint8(av)
if R==av{S=2
goto e
}
aw=0
a3=Fn24830(m,l0,R,aw,aw)
a=m.M
a4=m.ExcPending
if a4!=0{goto d
}
a5= *_i32(a,uint32(R)+128)
*_u8(a,uint32(l1))=uint8(base.B2i32(a5==0))
S=a3
goto e
a:ar=int32(*_u16(a,uint32(c)+102))
if ar==65503{goto s
}
as=2
t:if ar!=0{goto u
}
at=0
v: *_u8(a,uint32(c)+141)=uint8(at)
if h!=0{S=h
goto e
}
goto i
o:Y=base.B2i32(X!=61)
goto p
q:Z=1
aA=int32(*_u8(a,uint32(k+Z)))
t=aA
j=j+Z
goto n
w:v=9249459
ad=11
if b==0{goto x
}
w=int32(*_u8(a,uint32(b)))
if w==0{goto y
}
x=b+1
y=v
z=ad
ae=w
z:aC=int32(*_u8(a,uint32(ae)+uint32(_consts[137])))
aD=int32(*_u8(a,uint32(y)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[137])))
if aC!=aE{goto A
}
af=1
A=y+af
B=z-af
l=int32(*_u8(a,uint32(x)))
if l==0{C=A
D=l
E=B
goto j
}
ag=1
if z!=ag{x=x+ag
y=A
z=B
ae=l
goto z
}
C=A
D=l
E=B
j:if E==0{goto B
}
aF=int32(*_u8(a,uint32(D)+uint32(_consts[137])))
aG=int32(*_u8(a,uint32(C)))
aH=int32(*_u8(a,uint32(aG)+uint32(_consts[137])))
i=base.B2i32(aF==aH)
f:if i!=0{goto C
}
F=9358912
ah=5
if b==0{goto D
}
G=int32(*_u8(a,uint32(b)))
if G==0{goto E
}
H=b+1
I=F
J=ah
ai=G
F:aJ=int32(*_u8(a,uint32(ai)+uint32(_consts[137])))
aK=int32(*_u8(a,uint32(I)))
aL=int32(*_u8(a,uint32(aK)+uint32(_consts[137])))
if aJ!=aL{goto G
}
aj=1
K=I+aj
L=J-aj
n=int32(*_u8(a,uint32(H)))
if n==0{N=K
O=n
P=L
goto k
}
ak=1
if J!=ak{H=H+ak
I=K
J=L
ai=n
goto F
}
N=K
O=n
P=L
k:if P==0{goto H
}
aM=int32(*_u8(a,uint32(O)+uint32(_consts[137])))
aN=int32(*_u8(a,uint32(N)))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[137])))
o=base.B2i32(aM==aO)
g:if o==0{goto I
}
p=e-1
q=3
if p==0{g=q
goto c
}
al=int32(*_u8(a,uint32(d)+18))
if al&1!=0{goto J
}
K:aR=Fn38000(m,u,9511338,p)
a=m.M
if aR!=0{goto L
}
aX=65503
*_u16(a,uint32(d)+14)=uint16(aX)
M:g=0
c:if g!=0{h=g
goto a
}
N:aY=int32(*_u8(a,uint32(e+k)))
ap=b+base.B2i32(aY==59)+j+e
aq=int32(*_u8(a,uint32(ap)))
if aq!=0{W=aq
b=ap
goto m
}
if i==0{goto O
}
aZ=1
*_u8(a,uint32(c)+141)=uint8(aZ)
goto i
h:goto w
x:i=base.B2i32(b|v==0)&1
goto f
y:C=v
D=w
E=ad
goto j
A:i=0
goto f
B:i=1
goto f
C:aI=0
*_u16(a,uint32(c)+102)=uint16(aI)
goto N
D:o=base.B2i32(b|F==0)&1
goto g
E:N=F
O=G
P=ah
goto k
G:o=0
goto g
H:o=1
goto g
I:h=3
goto a
J:aP=0
*_u16(a,uint32(d)+14)=uint16(aP)
aQ=al&254
*_u8(a,uint32(d)+18)=uint8(aQ)
goto K
L:f= -132
am=9249465
P:r= *_i32(a,uint32(f)+uint32(_consts[138]))
if uint32(p)<uint32(r){goto b
}
aS=Fn25110(m,u,am,r)
a=m.M
if aS==0{goto b
}
if p==r{goto Q
}
Q=int32(*_u8(a,uint32(u+r)))
if 229<uint32((Q-91)&255){goto b
}
if 245<uint32((Q-58)&255){goto b
}
an=Q&255
if an==95{goto b
}
if an!=45{g=q
goto c
}
b:aT= *_i32(a,uint32(f)+uint32(_consts[139]))
ao=f+12
if ao!=0{f=ao
am=aT
goto P
}
g=q
goto c
Q:if f==0{g=q
goto c
}
aU=int32(*_u16(a,uint32(d)+14))
aV=int32(*_u16(a,uint32(f)+uint32(_consts[140])))
aW=aU|aV
*_u16(a,uint32(d)+14)=uint16(aW)
goto M
O:h=0
goto a
s:as=3
goto t
u:at=as
goto v
}
func Fn25010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,d,b,j,n,c,e,k,y,o,p,q,r,f,z,s int32
var l,h,A,B,C,D,t,E,F,G,u,H,I,J,K,L int32
var N,O,P,v,Q,R,S,T,w,U,x,V,W,g int32
i=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(l6))=i
j=d+ -8
n=16389
*_u16(a,uint32(j)+4)=uint16(i)
if l0==0{goto c
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto c
}
e=int32(*_u16(a,uint32(c)+84))
if e==0{goto g
}
k=e<<1
h:y=int32(*_u16(a,uint32(k+(c+84))))
if n==y{goto c
}
o=k-2
if o!=0{k=o
goto h
}
if 14<uint32(e){goto c
}
p=e
i:q=1
*_u16(a,uint32(c+p<<(uint(q)%32))+86)=uint16(n)
*_i32(a,uint32(j))=c
r=e+q
*_u16(a,uint32(c)+84)=uint16(r)
*_u16(a,uint32(j)+4)=uint16(r)
c:f=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,l4,1,l5,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
s=d+ -8
l=int32(*_u16(a,uint32(s)+4))
if l==0{goto d
}
h= *_i32(a,uint32(s))
if h==0{goto d
}
A= *_i32(a,uint32(h))
if A!=764702{goto d
}
B=int32(*_u16(a,uint32(h)+84))
if uint32(B)<uint32(l){goto d
}
C=l-1
*_u16(a,uint32(h)+84)=uint16(C)
d:if l0==0{goto b
}
D=int32(*_u8(a,uint32(l0)+1075))
if D&64==0{goto b
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto j
}
G= *(*int32)(unsafe.Add(a,_consts[141]))
if G<=0{goto b
}
k: *_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+32)=l5
*_i32(a,uint32(b)+40)=l3
if l3==3{goto l
}
u=8419902
m: *_i32(a,uint32(b)+36)=u
Fn24496(m,l0,8440655,d+-32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:if f!= -1{goto n
}
*_i32(a,uint32(b)+16)=l5
Fn24486(m,l0,8581450,d+-48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=23
e:m.G0=b- -64
return g
g:p=i
goto i
a:return 0
j:E= *_i32(a,uint32(t)+4)
if E<=0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[141]))
if 0<F{goto k
}
goto b
l:u=8678763
goto m
o:if f!=l5{goto p
}
*_i32(a,uint32(l6))=l5
g=0
goto e
n:if f!=268435457{goto o
}
I= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(I)+36)
K=int32(*_u8(a,uint32(J)+24))
if K&16!=0{goto q
}
N=int32(*_u8(a,uint32(l0)+204))
O=N|1
*_u8(a,uint32(l0)+204)=uint8(O)
P=int32(*_u8(a,uint32(l0)+1075))
if P&64==0{goto f
}
v= *_i32(a,uint32(l0)+2064)
if v!=0{goto r
}
S= *(*int32)(unsafe.Add(a,_consts[141]))
if S<=0{goto f
}
s:Fn24496(m,l0,8493649,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f:w=Fn25150(m,l0,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w!=0{goto t
}
x=81
u:g=x
goto e
q:Fn24486(m,l0,9031067,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=23
goto e
r:Q= *_i32(a,uint32(v)+4)
if Q<=0{goto f
}
R= *(*int32)(unsafe.Add(a,_consts[141]))
if 0<R{goto s
}
goto f
t:x=w
goto u
p: *_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=l5
Fn24486(m,l0,8440592,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=23
goto e
}
func Fn25102(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,F,d,v,G,w,e,x,i,f,n,H,I,h,b,o int32
var J,y,K,g,p,L,z,A,c,j,k,N,B,O,P,Q int32
var q,r int32
var R,S,s,T,U,t,C,D,E,u int64
l=0
F=m.G0
d=F-16
m.G0=d
v= -1
G= *_i32(a,uint32(l0))
if G==l{goto f
}
w=l0+8
R= *_i64(a,uint32(l1))
S= *_i64(a,uint32(w))
s=R-S
if 9223372036853<s{goto g
}
if s< -9223372036853{goto h
}
T=int64(*_i32(a,uint32(l1)+8))
U=int64(*_i32(a,uint32(w)+8))
t=T+s*1000000-U
c:e= *_i32(a,uint32(l0))
if e!=0{goto i
}
A=0
j: *_i32(a,uint32(l0))=A
q=l
r=v
d: *_i32(a,uint32(l2))=r
m.G0=d+16
return q
f:q=l
r=v
goto d
g:t=9223372036854775807
goto c
h:t=int64(-9223372036854775807-1)
goto c
a:k= *_i32(a,uint32(c)+8)
if k==0{goto k
}
*_i32(a,uint32(k)+4)=j
*_i32(a,uint32(c)+8)=0
N= *_i32(a,uint32(c))
*_i32(a,uint32(k))=N
B=k
l:O=int32(*_u8(a,uint32(c)+28))
P=O&254
*_u8(a,uint32(c)+28)=uint8(P)
*_i32(a,uint32(l0))=B
Q= *_i32(a,uint32(c)+24)
q=1
r=Q
goto d
i: *_i32(a,uint32(d)+8)=0
C= *_i64(a,uint32(e)+16)
if C!=int64(-9223372036854775807-1){goto m
}
K= *_i32(a,uint32(e)+4)
c=e
j=K
goto a
b:L= *_i32(a,uint32(g)+4)
*_i32(a,uint32(p))=L
*_i32(a,uint32(g))=0
z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+4)=z
if u<=t{c=g
j=z
goto a
}
A=g
goto j
m:x= *_i32(a,uint32(e))
if x==0{goto n
}
i=e
f=x
n=d+8
o:D= *_i64(a,uint32(f)+16)
if D==int64(-9223372036854775807-1){goto p
}
H= *_i32(a,uint32(f)+4)
*_i32(a,uint32(i))=H
*_i32(a,uint32(f)+4)=i
I= *_i32(a,uint32(f))
if I!=0{h=f
goto e
}
g=f
p=n
u=D
goto b
n:g=e
p=d+8
u=C
goto b
q:J= *_i32(a,uint32(b)+4)
*_i32(a,uint32(h))=J
*_i32(a,uint32(b))=o
y= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+4)=y
c=b
j=y
goto a
e: *_i32(a,uint32(n))=h
b= *_i32(a,uint32(h))
o= *_i32(a,uint32(b))
E= *_i64(a,uint32(b)+16)
if E!=int64(-9223372036854775807-1){goto r
}
goto q
p:h=i
goto e
r:if o==0{g=b
p=h
u=E
goto b
}
i=b
f=o
n=h
goto o
k:B=j
goto l
}
func Fn25164(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,aO,N,k,l,O,P,aP,aQ,f,Q,n,aR,aS,R,S int32
var T,aT,o,U,aU,p,aV,q,aW,V,aX,r,aY,W,aZ,s int32
var X,t,u,v,Y,Z,a0,w,aa,ab,g,x,ac,b,d,ad int32
var ae,af,a1,a2,a3,ag,a4,a5,a6,ah,a7,a8,ai,a9,ba,bb int32
var aj,bc,bd,be,y,z,A,ak,B,al,am,bf,C,an,ao,ap int32
var aq,i,ar,bg,bh,bi,bj,bk,as,at,bl,bm,D,au,av,bn int32
var E,aw,ax,h,F,ay,c,e,az,aA,aB,bo,bp,bq,aC,br int32
var bs,bt,aD,bu,bv,aE,bw,bx,by,aF,bz,bA,bB,G,H,I int32
var aG,J,aH,aI,bC,K,aJ,aK,aL,aM,j,aN,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM int32
L=0
if l2==L{goto e
}
N= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(l0)+62))
l=int32(*_u8(a,uint32(k)+uint32(_consts[142])))
O=l&l1
P= *_i32(a,uint32(N+O<<2))
if P==0{goto b
}
aP= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(l0)+8)
f=O
Q=P
n=L
f:aR=int32(*_u8(a,uint32(f+aQ)))
if uint32(aR)<uint32(n&255){goto b
}
aS=int32(*_u8(a,uint32(f+aP)))
if aS==l1{goto g
}
R=1
S=(f+R)&l
T= *_i32(a,uint32(N+S<<2))
if T!=0{f=S
Q=T
n=n+R
goto f
}
b:aT=int32(*_u16(a,uint32(l0)+60))
if uint32(aT)<=uint32(l){goto c
}
if 7<uint32(k){goto d
}
o=1
U=k+o
aU=int32(*_u8(a,uint32(U&255)+uint32(_consts[142])))
p=aU+o
aV= *(*int32)(unsafe.Add(a,_consts[143]))
q=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,o,p*6)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if q==0{goto d
}
V=0
*_u16(a,uint32(l0)+60)=uint16(V)
aX=int32(*_u8(a,uint32(l0)+62))
*_u8(a,uint32(l0)+62)=uint8(U)
r= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=q
aY= *_i32(a,uint32(l0)+4)
W=q+p<<2
*_i32(a,uint32(l0)+4)=W
*_i32(a,uint32(l0)+8)=p+W
aZ=int32(*_u8(a,uint32(aX)+uint32(_consts[142])))
s=V
X=0
h:t= *_i32(a,uint32(r+s<<2))
if t!=0{goto i
}
j:as=X+1
at=as&255
if uint32(at)<=uint32(aZ){s=at
X=as
goto h
}
if r==l0+12{goto c
}
bl= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[bl].(func(*base.Module,int32))(m,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c:D=0
au= *_i32(a,uint32(l0))
av=int32(*_u8(a,uint32(l0)+62))
bn=int32(*_u8(a,uint32(av)+uint32(_consts[142])))
E=bn&l1
aw=au+E<<2
ax= *_i32(a,uint32(aw))
if ax==D{goto k
}
h=l1
F=l2
ay=au
c=E
e=D
az=av
aA=aw
aB=ax
l:bo= *_i32(a,uint32(l0)+8)
bp=int32(*_u8(a,uint32(bo+c)))
if uint32(bp)<uint32(e&255){goto m
}
G=h
H=F
I=ay
aG=e
J=az
n:aH=1
aI=aG+aH
bC=int32(*_u8(a,uint32(J)+uint32(_consts[142])))
K=bC&(c+aH)
aJ=I+K<<2
aK= *_i32(a,uint32(aJ))
if aK!=0{h=G
F=H
ay=I
c=K
e=aI
az=J
aA=aJ
aB=aK
goto l
}
aL=G
aM=H
j=K
aN=aI
o:bD= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(bD+j))=uint8(aL)
bE= *_i32(a,uint32(l0))
*_i32(a,uint32(bE+j<<2))=aM
bF= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(bF+j))=uint8(aN)
bG=int32(*_u16(a,uint32(l0)+60))
bH=bG+1
*_u16(a,uint32(l0)+60)=uint16(bH)
return 0
e:Fn25165(m,l0,l1,0)
a=m.M
aO=m.ExcPending
if aO==0{return 0
}
a:return 0
d:bL= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[bL].(func(*base.Module,int32))(m,l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return 27
g:bI= *(*int32)(unsafe.Add(a,_consts[135]))
m.T0[bI].(func(*base.Module,int32))(m,Q)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l0))
*_i32(a,uint32(bK+f&255<<2))=l2
return 0
i:u=int32(*_u8(a,uint32(s+aY)))
v=0
Y= *_i32(a,uint32(l0))
Z=int32(*_u8(a,uint32(l0)+62))
a0=int32(*_u8(a,uint32(Z)+uint32(_consts[142])))
w=a0&u
aa=Y+w<<2
ab= *_i32(a,uint32(aa))
if ab==v{goto p
}
g=u
x=t
ac=Y
b=w
d=v
ad=Z
ae=aa
af=ab
q:a1= *_i32(a,uint32(l0)+8)
a2=int32(*_u8(a,uint32(a1+b)))
if uint32(a2)<uint32(d&255){goto r
}
y=g
z=x
A=ac
ak=d
B=ad
s:al=1
am=ak+al
bf=int32(*_u8(a,uint32(B)+uint32(_consts[142])))
C=bf&(b+al)
an=A+C<<2
ao= *_i32(a,uint32(an))
if ao!=0{g=y
x=z
ac=A
b=C
d=am
ad=B
ae=an
af=ao
goto q
}
ap=y
aq=z
i=C
ar=am
t:bg= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(bg+i))=uint8(ap)
bh= *_i32(a,uint32(l0))
*_i32(a,uint32(bh+i<<2))=aq
bi= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(bi+i))=uint8(ar)
bj=int32(*_u16(a,uint32(l0)+60))
bk=bj+1
*_u16(a,uint32(l0)+60)=uint16(bk)
goto j
p:ap=u
aq=t
i=w
ar=v
goto t
r: *_i32(a,uint32(ae))=x
a3= *_i32(a,uint32(l0)+8)
ag=a3+b
a4=int32(*_u8(a,uint32(ag)))
a5=a4^d
*_u8(a,uint32(ag))=uint8(a5)
a6= *_i32(a,uint32(l0)+8)
ah=a6+b
a7=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(ah))=uint8(d)
a8= *_i32(a,uint32(l0)+4)
ai=a8+b
a9=int32(*_u8(a,uint32(ai)))
ba=a9^g
*_u8(a,uint32(ai))=uint8(ba)
bb= *_i32(a,uint32(l0)+4)
aj=bb+b
bc=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(aj))=uint8(g)
bd= *_i32(a,uint32(l0))
be=int32(*_u8(a,uint32(l0)+62))
y=g^bc
z=af
A=bd
ak=d^a7
B=be
goto s
k:aL=l1
aM=l2
j=E
aN=D
goto o
m: *_i32(a,uint32(aA))=F
bq= *_i32(a,uint32(l0)+8)
aC=bq+c
br=int32(*_u8(a,uint32(aC)))
bs=br^e
*_u8(a,uint32(aC))=uint8(bs)
bt= *_i32(a,uint32(l0)+8)
aD=bt+c
bu=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(aD))=uint8(e)
bv= *_i32(a,uint32(l0)+4)
aE=bv+c
bw=int32(*_u8(a,uint32(aE)))
bx=bw^h
*_u8(a,uint32(aE))=uint8(bx)
by= *_i32(a,uint32(l0)+4)
aF=by+c
bz=int32(*_u8(a,uint32(aF)))
*_u8(a,uint32(aF))=uint8(h)
bA= *_i32(a,uint32(l0))
bB=int32(*_u8(a,uint32(l0)+62))
G=h^bz
H=aB
I=bA
aG=e^bu
J=bB
goto n
}
func Fn25390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,k,p,z,A,g,B,c,q,d,C,h,D,r,E,l int32
var s,F,G,H,t,I,J,n,K,L,u,o,j,i,v,b int32
var N,O,P,w,Q,R,S,T,U,e,x,y int32
f=l1
k=0
*_i32(a,uint32(l5))=k
*_i32(a,uint32(l4))=k
if l3!=0{goto b
}
y=k
c:return y
b:if 16000000<uint32(l3){goto d
}
p=2
z=base.I32_div_u_s(l3+p,int32(3))
A= *(*int32)(unsafe.Add(a,_consts[134]))
g=m.T0[A].(func(*base.Module,int32)int32)(m,z<<(uint(p)%32)|1)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
if g==0{goto f
}
if uint32(l3)<3{goto g
}
c=l2
q=l3
d=g
h:C=int32(*_u8(a,uint32(c)))
h=2
D=int32(*_u8(a,uint32(l0+int32(uint32(C)>>(uint(h)%32)))))
*_u8(a,uint32(d))=uint8(D)
r=1
E=int32(*_u8(a,uint32(c)))
l=4
s=c+r
F=int32(*_u8(a,uint32(s)))
G=int32(*_u8(a,uint32(l0+(E<<(uint(l)%32)&48|int32(uint32(F)>>(uint(l)%32))))))
*_u8(a,uint32(d+r))=uint8(G)
H=int32(*_u8(a,uint32(s)))
t=c+h
I=int32(*_u8(a,uint32(t)))
J=int32(*_u8(a,uint32(l0+(H<<(uint(h)%32)&60|int32(uint32(I)>>6)))))
*_u8(a,uint32(d+h))=uint8(J)
n=3
K=int32(*_u8(a,uint32(t)))
L=int32(*_u8(a,uint32(l0+K&63)))
*_u8(a,uint32(d+n))=uint8(L)
u=c+n
o=d+l
j=q-n
if uint32(h)<uint32(j){c=u
q=j
d=o
goto h
}
if j==0{e=o
goto a
}
i=u
v=j
b=o
i:N=int32(*_u8(a,uint32(i)))
O=int32(*_u8(a,uint32(l0+int32(uint32(N)>>2))))
*_u8(a,uint32(b))=uint8(O)
P=int32(*_u8(a,uint32(i)))
w=P<<4&48
if v==1{goto j
}
R=int32(*_u8(a,uint32(i)+1))
S=int32(*_u8(a,uint32(l0+(w|int32(uint32(R)>>4)))))
*_u8(a,uint32(b)+1)=uint8(S)
T=int32(*_u8(a,uint32(i)+1))
U=int32(*_u8(a,uint32(l0+T<<2&60)))
*_u8(a,uint32(b)+2)=uint8(U)
if f==0{goto k
}
*_u8(a,uint32(b)+3)=uint8(f)
e=b+4
a:x=0
*_u8(a,uint32(e))=uint8(x)
*_i32(a,uint32(l5))=e-g
*_i32(a,uint32(l4))=g
y=x
goto c
d:return 100
e:return 0
f:return 27
g:i=l2
v=l3
b=g
goto i
j:Q=int32(*_u8(a,uint32(l0+w)))
*_u8(a,uint32(b)+1)=uint8(Q)
if f!=0{*_u8(a,uint32(b)+3)=uint8(f)
*_u8(a,uint32(b)+2)=uint8(f)
e=b+4
goto a
}
e=b+2
goto a
k:e=b+3
goto a
}
func Fn29515(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,B,C,j,k,l,D,E,F,n,o,f,p,q,c,d int32
var G,r,H,g,s,t,I,u,J,K,v,w,x,h,i,L int32
var e,N,y,z,A,O int32
b= *_i32(a,uint32(l0))
B=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
if B!=3{k=10
goto a
}
C= *_i32(a,uint32(l0)+uint32(_consts[147]))
j= *_i32(a,uint32(C))
if 0<j{k=j
goto a
}
f=80
d:p= *_i32(a,uint32(l0)+uint32(_consts[148]))
if p<40{goto e
}
q=f
f:if p!=0{goto g
}
c=f
h: *_i32(a,uint32(b)+uint32(_consts[149]))=c
d= *_i32(a,uint32(l0)+uint32(_consts[150]))
if c<=d{goto b
}
G=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if G!=1{goto b
}
*_i32(a,uint32(b)+uint32(_consts[152]))=2000
*_i32(a,uint32(b)+uint32(_consts[149]))=d
r=d
i:H=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
g=r
s=H
j:t=0
*_u8(a,uint32(l0)+uint32(_consts[153]))=uint8(t)
*_i32(a,uint32(l0)+uint32(_consts[154]))=g
*_i32(a,uint32(b)+uint32(_consts[155]))=s
I= *_i32(a,uint32(b)+uint32(_consts[156]))
if I==t{z=g
goto c
}
*_i32(a,uint32(b)+uint32(_consts[152]))=1
*_i64(a,uint32(b)+uint32(_consts[149]))=249
u=249
*_i32(a,uint32(l0)+uint32(_consts[154]))=u
J= *_i32(a,uint32(l0)+uint32(_consts[157]))
K= *_i32(a,uint32(l0)+uint32(_consts[158]))
v=J*K
w=0
if w<v{goto k
}
x=w
l:h=x
i=13557
m:if h==0{z=u
goto c
}
L= *_i32(a,uint32(l0)+uint32(_consts[159]))
e=L+i
N=0
*_u8(a,uint32(e))=uint8(N)
*_i64(a,uint32(e-4349))=249
y=1
*_i32(a,uint32(e-12833))=y
*_i32(a,uint32(e-13533))=249
h=h-y
i=i+13568
goto m
a:l=160
D= *_i32(a,uint32(l0)+uint32(_consts[145]))
E= *_i32(a,uint32(D<<2)+uint32(_consts[146]))
F=base.I32_div_u_s(int32(100),k)
n=E*F
if l<=n{goto n
}
o=n
o:f=o
goto d
n:o=l
goto o
e:q=16
goto f
g:c=q
goto h
b: *_i32(a,uint32(b)+uint32(_consts[152]))=2000
if c<d{g=c
s=0
goto j
}
r=c
goto i
c:if l1!=0{goto p
}
A=0
q: *_u8(a,uint32(b)+256)=uint8(A)
*_i32(a,uint32(b)+uint32(_consts[160]))=z
O=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
*_u8(a,uint32(b+O)+uint32(_consts[161]))=uint8(base.B2i32(l1!=0))
return
k:x=v
goto l
p:A=2
goto q
}
func Fn29587(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64,l8 int32,l9 int32){a:=m.M
var p,i,D,E,d,j,k,l,e,n,b,q,r,s,f,c int32
var F,t,u,v,G,w,H,x,I,y,z,J,g,K,A,o int32
var L,N,O,B,C int32
var P int64
var Q,R,S float32
var h float64
p=l6
if l7==9223372036854775807{goto b
}
if l8==0{goto b
}
i= *_i32(a,uint32(l1)+uint32(_consts[162]))
D=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
if D&253!=0{goto f
}
g:d= *_i32(a,uint32(l8<<2)+uint32(_consts[164]))
j= *_i32(a,uint32(l1)+uint32(_consts[165]))
if j==0{goto h
}
k=0
if k<j{goto i
}
l=k
j:e=k
n=i+200
k:if e!=l{goto l
}
b=l
m:if b==d{goto b
}
if d-1<=b{f=b
goto c
}
q=(d+(b^ -1))*16608
if q==0{f=b
goto c
}
r=16608
s=i+b*r
base.MemoryCopy(m,s+r,s,q)
f=b
c:c=i+f*16608
base.MemoryCopy(m,c,l2,int32(160))
*_u8(a,uint32(c)+uint32(_consts[166]))=uint8(p)
*_i64(a,uint32(c)+200)=l7
if l5==0{goto a
}
if l4==0{goto a
}
if l3==0{goto a
}
F=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
if F&-3==0{goto a
}
t=0
u= *_i32(a,uint32(l1)+uint32(_consts[167]))
v= *_i32(a,uint32(l1)+uint32(_consts[168]))
if v!=0{goto n
}
w=t
o:if u!=0{goto p
}
x=t
q:I=int32(*_u8(a,uint32(l2)+132))
base.MemoryCopy(m,c+160,l3,int32(40))
if l9==0{goto a
}
y=255
z=0
J=int32(*_u8(a,uint32(l3)+32))
g= *_i32(a,uint32(l1+(x+w)<<3+(base.B2i32(I&y!=z)&base.B2i32(uint32((p+87)&y)<243)|base.B2i32(J!=z))<<2)+uint32(_consts[169]))
K=int32(*_u8(a,uint32(l2)+24))
switch K-1{case 0:goto r
case 1:goto s
default:}
A=int32(*_u8(a,uint32(l2)+2))
if base.B2i32(A!=23)&base.B2i32(A!=15)!=0{o=g
goto d
}
S=Fn29616(m,l0,l2)
a=m.M
h=base.F64_promote_f32(S)
e:if base.F64_le(h,float64(0))!=0{o=g
goto d
}
o=g+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(h,base.F64_convert_i32_s(g)),float64(0.5)))
d:L= *_i32(a,uint32(l5))
*_i32(a,uint32(c)+212)=L
N= *_i32(a,uint32(l4))
*_i32(a,uint32(c)+208)=o+N
a:O= *_i32(a,uint32(l1)+uint32(_consts[165]))
B=O+1
if B<d{goto t
}
C=d
u: *_i32(a,uint32(l1)+uint32(_consts[165]))=C
b:return
f:E=int32(*_u8(a,uint32(l2)+130))
if E!=0{goto b
}
goto g
h:f=0
goto c
i:l=j
goto j
v:e=e+1
n=n+16608
goto k
l:P= *_i64(a,uint32(n))
if P<=l7{goto v
}
b=e
goto m
n:G=int32(*_u8(a,uint32(v)+132))
w=G
goto o
p:H=int32(*_u8(a,uint32(u)+132))
x=H
goto q
r:R= *_f32(a,uint32(l0)+uint32(_consts[170]))
h=base.F64_div(base.F64_promote_f32(R),float64(100))
goto e
s:Q= *_f32(a,uint32(l0)+uint32(_consts[171]))
h=base.F64_div(base.F64_promote_f32(Q),float64(100))
goto e
t:C=B
goto u
}
func Fn29601(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,an,c,ao,s,ap,B,e,f,b,C,d,D,aq,E,F int32
var t,ar,as,at,u,au,G,av,H,aw,ax,ay,az,aA,h,I int32
var J,aB,j,k,K,g,aC,aD,v,L,aE,i,aF,N,l,O int32
var P,aG,Q,n,R,S,aH,aI,T,aJ,w,U,aK,aL,o,aM int32
var aN,aO,p,V,x,W,X,Y,Z,y,aa,ab,ac,ad,ae,af int32
var ag,q,aP,ah,aQ,aR,ai,z,aj,aS,aT,ak,aU,aV,r,al int32
var am int32
A=0
an=m.G0
c=an-32
m.G0=c
ao= *_i32(a,uint32(l3)+uint32(_consts[172]))
s= *_i32(a,uint32(ao))
ap=int32(*_i8(a,uint32(s)+17))
if A<ap{goto i
}
B=1
j:e=l3+11376
f=s+16
b=l0
C=1
d=A
k:if d==B{am=C
goto l
}
D= -2147450880
*_i32(a,uint32(c)+12)=D
aq=int32(*_u16(a,uint32(s)+155))
E=int32(uint32(aq)>>4)&3
if d!=0{goto m
}
F=25567792
n:t=int32(*_u8(a,uint32(F+l1)))
switch t-15{case 0:goto o
case 1:h=D
goto a
default:}
if t!=13{goto p
}
u=0
q:au=Fn29575(m,f)
a=m.M
G=au&255
av=int32(*_u8(a,uint32(e+G)+1160))
if u<av{goto r
}
if l4!=0{goto s
}
t:az=int32(*_i8(a,uint32(d+f)))
aA= *_i32(a,uint32(e+az<<2+1192))
h=aA
a: *_i32(a,uint32(c+12))=h
I=1
u:if I!=0{goto v
}
am=0
l:m.G0=c+32
return am
i:B=2
goto j
e:I=0
goto u
o:if l4!=0{goto w
}
x:as=int32(*_i8(a,uint32(d+f)))
at= *_i32(a,uint32(e+as<<2+1192))
h=at
goto a
m:F=25567760
goto n
w:ar=Fn29615(m,e,d,f,15)
a=m.M
if ar!=0{goto e
}
goto x
p:u=E+1
goto q
r:H=e+G<<5+u<<3
if d!=0{ax= *_i32(a,uint32(H)+4)
h=ax
goto a
}
aw= *_i32(a,uint32(H))
h=aw
goto a
s:ay=Fn29615(m,e,d,f,t)
a=m.M
if ay!=0{goto e
}
goto t
v:if d!=0{goto y
}
J=25567792
z:aB=int32(*_u8(a,uint32(J+l1)))
if aB==16{goto A
}
i= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b))=i
aF=int32(*_u8(a,uint32(l2)+442))
if aF!=0{goto B
}
aI=int32(*_u8(a,uint32(l2)+441))
if aI!=0{goto b
}
if i&1!=0{goto C
}
D:w=int32(uint32(i)>>16)
if w&1==0{goto b
}
if base.I32_extend16_s(w)<=0{goto E
}
U= -1
F:aK=U+w
*_u16(a,uint32(b+2))=uint16(aK)
b:aL= *_i32(a,uint32(l3)+uint32(_consts[173]))
o=2272
*_i32(a,uint32(c)+16)=aL-o
aM= *_i32(a,uint32(l3)+uint32(_consts[174]))
*_i32(a,uint32(c)+20)=aM+o
aN= *_i32(a,uint32(l3)+uint32(_consts[175]))
*_i32(a,uint32(c)+24)=aN-o
aO= *_i32(a,uint32(l3)+uint32(_consts[176]))
*_i32(a,uint32(c)+28)=aO+o
p=c+16
V= *_i32(a,uint32(p))
x=int32(*_i16(a,uint32(b)+2))
W= *_i32(a,uint32(p)+4)
if x<W{goto G
}
X=W
H:if x<V{goto I
}
Y=X
J: *_u16(a,uint32(b)+2)=uint16(Y)
Z= *_i32(a,uint32(p)+8)
y=int32(*_i16(a,uint32(b)))
aa= *_i32(a,uint32(p)+12)
if y<aa{goto K
}
ab=aa
L:if y<Z{goto M
}
ac=ab
N: *_u16(a,uint32(b))=uint16(ac)
ad=c+16
ae=int32(*_i16(a,uint32(b)))
af= -1
ag=31
q=3
aP=int32(uint32(ae+int32(uint32(ae^af)>>(uint(ag)%32))+q)>>(uint(q)%32))
*_u16(a,uint32(ad))=uint16(aP)
ah=int32(*_i16(a,uint32(b)+2))
aQ=int32(uint32(ah+int32(uint32(ah^af)>>(uint(ag)%32))+q)>>(uint(q)%32))
*_u16(a,uint32(ad)+2)=uint16(aQ)
aR= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+8)=aR
ai=c+8
z=0
aj=int32(*_i16(a,uint32(ai)+2))
aS= *_i32(a,uint32(l3)+uint32(_consts[177]))
if aj<aS{r=z
goto c
}
aT= *_i32(a,uint32(l3)+uint32(_consts[178]))
if aT<aj{r=z
goto c
}
ak=int32(*_i16(a,uint32(ai)))
aU= *_i32(a,uint32(l3)+uint32(_consts[179]))
if ak<aU{r=z
goto c
}
aV= *_i32(a,uint32(l3)+uint32(_consts[180]))
r=base.B2i32(ak<=aV)
c:al=r
O:b=b+4
C=al
d=d+1
goto k
y:J=25567760
goto z
A:j=int32(*_i8(a,uint32(f)))
k=int32(*_i8(a,uint32(f)+1))
if k<=0{v=j
goto d
}
K=5
if base.B2i32(j<K)&base.B2i32(uint32(K)<=uint32(k))!=0{goto f
}
g=0
P:if g==9{goto f
}
aC=int32(*_u8(a,uint32(g)+uint32(_consts[181])))
if aC==j&255{goto Q
}
R:g=g+1
goto P
S:if d!=0{goto T
}
L=0
U:aE= *_i32(a,uint32(e+base.I32_extend8_s(v)&255<<5+E<<3+L))
*_i32(a,uint32(b))=aE
al=1
goto O
d:goto S
f:v=k<<2+j-13
goto d
V:v=g+20
goto d
Q:aD=int32(*_u8(a,uint32(g)+uint32(_consts[182])))
if aD==k&255{goto V
}
goto R
T:L=4
goto U
B:N=int32(*_i16(a,uint32(b)))
l=base.I32_rem_s(N,int32(8))
if l==0{goto g
}
O=N-l
*_u16(a,uint32(b))=uint16(O)
if 65526<uint32((l-5)&65535){goto g
}
if 0<l{goto W
}
P= -8
X:aG=O+P
*_u16(a,uint32(b))=uint16(aG)
g:Q=int32(*_i16(a,uint32(b)+2))
n=base.I32_rem_s(Q,int32(8))
if n==0{goto h
}
R=Q-n
*_u16(a,uint32(b)+2)=uint16(R)
if 65526<uint32((n-5)&65535){goto h
}
if 0<n{goto Y
}
S= -8
Z:aH=R+S
*_u16(a,uint32(b)+2)=uint16(aH)
h:goto b
W:P=8
goto X
Y:S=8
goto Z
C:if base.I32_extend16_s(i)<=0{goto aa
}
T= -1
ab:aJ=T+i
*_u16(a,uint32(b))=uint16(aJ)
goto D
aa:T=1
goto ab
E:U=1
goto F
G:X=x
goto H
I:Y=V
goto J
K:ab=y
goto L
M:ac=Z
goto N
}
func Fn29649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int64{a:=m.M
var l,ae,b,f,g,h,n,af,o,v,ag,ah,ai,aj,ak,al int32
var am,an,w,ao,x,i,y,z,A,B,C,d,ap,p,q,D int32
var aq,ar,E,as,at,F,au,av,G,H,I,J,K,e,aw,r int32
var s,L,ax,ay,N,az,aA,O,aB,aC,P,Q,aD,aE int32
var t,c,u,j,R,S,T,U,V,aF,aG,k,W,X,Y,Z int64
var aa,aH,aI,ab,ac,ad,aJ int64
l=0
t=0
ae=m.G0
b=ae-16
m.G0=b
*_u8(a,uint32(l4)+32)=uint8(l)
*_i64(a,uint32(l4)+8)=t
*_i32(a,uint32(l4))=l
f=l5*1336+l3+44
g=l
c=t
h=l5+151293
n=l5*72
u=t
a:if h-151293<=l6{goto b
}
if g==0{goto c
}
d:aJ=int64(*_i32(a,uint32(l2)+uint32(_consts[183])))
if c<<11<=u<<7+(aJ*base.I64_extend_i32_s(g)+256)>>9{goto e
}
f:m.G0=b+16
return c
b:af=int32(*_u8(a,uint32(l2+h)))
if af!=0{goto g
}
Q=g
ac=c
ad=u
h:f=f+1336
g=Q
c=ac
h=h+1
n=n+72
u=ad
goto a
g:o=l2+n
v= *_i32(a,uint32(o+68))
ag=int32(*_i16(a,uint32(v)+2))
ah=int32(*_i16(a,uint32(v)))
ai= *_i32(a,uint32(o+24))
aj= *_i32(a,uint32(o+40))
ak= *_i32(a,uint32(f-16))
al= *_i32(a,uint32(f))
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am+l1*56)+uint32(_consts[184]))
w=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ai,aj,ak,al,b+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto i
}
x= *_i32(a,uint32(b)+12)
j=base.I64_extend_i32_u(x-w)
i=int32(*_u8(a,uint32(l1)+uint32(_consts[185])))
if j==0{goto j
}
R=245727
S=base.I64_extend_i32_u(int32(uint32(ah)>>3))
T=base.I64_div_u_s(S*S<<(uint(base.I64_extend_i32_u(i+10))%64)+j>>1,j)
if uint64(R)<=uint64(T){goto k
}
U=T
l:y=base.I32_wrap_i64(U)
z=2
A=int32(uint32(y)>>(uint(z)%32))+8
B=base.I32_clz(A)
C=28-B
d=C<<5|int32(uint32(A)>>(uint(C)%32))&7<<(uint(z)%32)
ap= *_i32(a,uint32(d)+uint32(_consts[186]))
p=10
q=(y-ap)<<(uint(p)%32)>>(uint(30-B)%32)
D=1024-q
aq= *_i32(a,uint32(d)+uint32(_consts[187]))
ar= *_i32(a,uint32(d)+uint32(_consts[188]))
E=1
as= *_i32(a,uint32(d)+uint32(_consts[189]))
at= *_i32(a,uint32(d)+uint32(_consts[190]))
F=int32(int64((D*aq+q*ar)>>(uint(p)%32)<<(uint(i)%32))+int64(E))>>(uint(E)%32)
V=(j*base.I64_extend_i32_s((D*as+q*at)>>(uint(p)%32))+512)>>10
m: *_i64(a,uint32(b))=V
*_i32(a,uint32(b+8))=F
au= *_i32(a,uint32(l4))
av= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l4))=au+av>>1
aF= *_i64(a,uint32(l4)+8)
aG= *_i64(a,uint32(b))
*_i64(a,uint32(l4)+8)=aF+aG<<3
k=base.I64_extend_i32_u(w)
if k==0{goto n
}
W=245727
X=base.I64_extend_i32_u(int32(uint32(ag)>>3))
Y=base.I64_div_u_s(X*X<<(uint(base.I64_extend_i32_u(i+10))%64)+k>>1,k)
if uint64(W)<=uint64(Y){goto o
}
Z=Y
p:G=base.I32_wrap_i64(Z)
H=2
I=int32(uint32(G)>>(uint(H)%32))+8
J=base.I32_clz(I)
K=28-J
e=K<<5|int32(uint32(I)>>(uint(K)%32))&7<<(uint(H)%32)
aw= *_i32(a,uint32(e)+uint32(_consts[186]))
r=10
s=(G-aw)<<(uint(r)%32)>>(uint(30-J)%32)
L=1024-s
ax= *_i32(a,uint32(e)+uint32(_consts[187]))
ay= *_i32(a,uint32(e)+uint32(_consts[188]))
N=1
az= *_i32(a,uint32(e)+uint32(_consts[189]))
aA= *_i32(a,uint32(e)+uint32(_consts[190]))
O=int32(int64((L*ax+s*ay)>>(uint(r)%32)<<(uint(i)%32))+int64(N))>>(uint(N)%32)
aa=(k*base.I64_extend_i32_s((L*az+s*aA)>>(uint(r)%32))+512)>>10
q: *_i64(a,uint32(b))=aa
*_i32(a,uint32(b+8))=O
aB= *_i32(a,uint32(l4))
aC= *_i32(a,uint32(b)+8)
P=aB+aC
*_i32(a,uint32(l4))=P
aH= *_i64(a,uint32(l4)+8)
aI= *_i64(a,uint32(b))
ab=aH+aI<<4
*_i64(a,uint32(l4)+8)=ab
Q=P
ac=c+base.I64_extend_i32_u(x)
ad=ab
goto h
i:return 0
j:F=0
V=0
goto m
k:U=R
goto l
n:O=0
aa=0
goto q
o:Z=W
goto p
c:aD=1
*_u8(a,uint32(l4)+32)=uint8(aD)
goto d
e:aE=1
*_u8(a,uint32(l4)+32)=uint8(aE)
*_i32(a,uint32(l4))=0
*_i64(a,uint32(l4)+8)=c<<4
goto f
}
func Fn30204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,h,e,i,d,c,j,k,b,v,w,l,x,y,z,A int32
var B,C,n,o,D,E,p,F,G,H,I,J,K,q,r,L int32
var N,s,O,P,Q,R,S,T,t,f,U,V,W,u int32
g=1
if l3<=g{h=g
}else{h=l3
}
e=l3<<2
i=l3<<3
d=l2
c=0
j=h
for{k=l1+c
b=2
v=int32(*_u16(a,uint32(k+b)))
w=int32(*_u16(a,uint32(k)))
l=l0+c
x=int32(*_u16(a,uint32(l+b)))
y=int32(*_u16(a,uint32(l)))
z=Fn30201(m,y,l4)
a=m.M
A=Fn30201(m,x,l4)
a=m.M
B=Fn30201(m,w,l4)
a=m.M
C=Fn30201(m,v,l4)
a=m.M
n=Fn30202(m,int32(uint32(z+A+B+C+b)>>(uint(b)%32)),l4)
a=m.M
o=c+(l1+e)
D=int32(*_u16(a,uint32(o+b)))
E=int32(*_u16(a,uint32(o)))
p=c+(l0+e)
F=int32(*_u16(a,uint32(p+b)))
G=int32(*_u16(a,uint32(p)))
H=Fn30201(m,G,l4)
a=m.M
I=Fn30201(m,F,l4)
a=m.M
J=Fn30201(m,E,l4)
a=m.M
K=Fn30201(m,D,l4)
a=m.M
q=Fn30202(m,int32(uint32(H+I+J+K+b)>>(uint(b)%32)),l4)
a=m.M
r=c+(l1+i)
L=int32(*_u16(a,uint32(r+b)))
N=int32(*_u16(a,uint32(r)))
s=c+(l0+i)
O=int32(*_u16(a,uint32(s+b)))
P=int32(*_u16(a,uint32(s)))
Q=Fn30201(m,P,l4)
a=m.M
R=Fn30201(m,O,l4)
a=m.M
S=Fn30201(m,N,l4)
a=m.M
T=Fn30201(m,L,l4)
a=m.M
t=Fn30202(m,int32(uint32(Q+R+S+T+b)>>(uint(b)%32)),l4)
a=m.M
f=int32(uint32(n*13933+q*46871+t*4732+32768)>>16)
U=n-f
*_u16(a,uint32(d))=uint16(U)
V=q-f
*_u16(a,uint32(d+l3<<1))=uint16(V)
W=t-f
*_u16(a,uint32(d+e))=uint16(W)
u=j-1
if u!=0{d=d+b
c=c+4
j=u
continue
}
break
break
}
return
}
func Fn30213(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,h,x,i,o,p,q,r,j,s,b,y,z,A int32
var B,C,D,t,E,F,G,H,I,J,u,k,l,n,K,d int32
var v,w,c int32
e=0
f= *_i32(a,uint32(l0)+20)
if f==e{goto e
}
g= *_i32(a,uint32(l0)+32)
if g<=0{c=e
goto a
}
h= *_i32(a,uint32(l0)+36)
if h<=0{c=e
goto a
}
x= *_i32(a,uint32(l0)+40)
if x<0{c=e
goto a
}
i= *_i32(a,uint32(l0)+52)
o=0
if base.B2i32(f!=2)|base.B2i32(i!=o)==o{goto f
}
p= *_i32(a,uint32(l0)+28)
if p&-63!=0{goto g
}
if i==0{goto h
}
q=2
r=p&q
j=i
i:s= *_i32(a,uint32(j)+32)
b=j
j:y= *_i32(a,uint32(b)+32)
if y!=s{j=b
goto i
}
if base.B2i32(r==0)&base.B2i32(1<s)!=0{goto k
}
z= *_i32(a,uint32(b)+36)
if z!=0{goto l
}
if f==q{goto m
}
F= *_i32(a,uint32(b)+52)
if F==0{goto c
}
G= *_i32(a,uint32(b)+44)
if G==0{goto c
}
H= *_i32(a,uint32(b)+48)
I= *_i32(a,uint32(b)+40)
if uint32(H)<=uint32(I){goto c
}
return 0
e:return 1
a:return c
f:return 0
g:return 0
h:return 1
n:c=1
goto a
k:return 0
b:w= *_i32(a,uint32(b)+56)
if w!=0{b=w
goto j
}
goto n
d:l= *_i32(a,uint32(b)+12)
if l<=0{goto b
}
n= *_i32(a,uint32(b))
if r==0{goto o
}
d=0
if n<d{c=d
goto a
}
v= *_i32(a,uint32(b)+4)
if v<0{c=d
goto a
}
if g<k+n{c=d
goto a
}
if h<l+v{c=d
goto a
}
goto b
l:A= *_i32(a,uint32(b)+52)
if A==0{goto p
}
C= *_i32(a,uint32(b)+48)
D= *_i32(a,uint32(b)+40)
if!(uint32(C)<=uint32(D)){return 0
}
q:t= *_i32(a,uint32(b)+8)
if t<=0{goto r
}
E= *_i32(a,uint32(b)+12)
if 0<E{k=t
goto d
}
return 0
p:B= *_i32(a,uint32(b)+44)
if B!=0{goto q
}
return 0
r:return 0
m:return 0
c:J= *_i32(a,uint32(b)+56)
if J!=0{goto s
}
u= *_i32(a,uint32(b)+8)
if u<=0{goto b
}
k=u
goto d
s:return 0
o:if n!=0{goto t
}
if h!=l{goto u
}
if k!=g{goto v
}
K= *_i32(a,uint32(b)+4)
if K==0{goto b
}
return 0
t:return 0
u:return 0
v:return 0
}
func Fn30468(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,x,k,l,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,E,s,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:E=2
s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+E))=uint16(s)
*_u16(a,uint32(d+4))=uint16(s)
I=65535
*_u16(a,uint32(d+6))=uint16(I)
*_u16(a,uint32(d))=uint16(s)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:x=2
k=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+x))=uint16(k)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=6
f=65535
*_u16(a,uint32(b+y))=uint16(f)
*_u16(a,uint32(b))=uint16(k)
n=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+10))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+14))=uint16(f)
z=8
*_u16(a,uint32(b+z))=uint16(n)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+22))=uint16(f)
*_u16(a,uint32(b+16))=uint16(o)
p=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+30))=uint16(f)
*_u16(a,uint32(b+24))=uint16(p)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,x,k,l,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,s,E,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+6))=uint16(s)
*_u16(a,uint32(d+4))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
I=65535
*_u16(a,uint32(d))=uint16(I)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:x=6
k=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+x))=uint16(k)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=2
*_u16(a,uint32(b+y))=uint16(k)
f=65535
*_u16(a,uint32(b))=uint16(f)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(f)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(f)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+30))=uint16(p)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(f)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,k,l,x,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,s,E,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+4))=uint16(s)
*_u16(a,uint32(d+6))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
I=65535
*_u16(a,uint32(d))=uint16(I)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:k=4
l=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+k))=uint16(l)
x=6
*_u16(a,uint32(b+x))=uint16(l)
y=2
*_u16(a,uint32(b+y))=uint16(l)
f=65535
*_u16(a,uint32(b))=uint16(f)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(f)
o=int32(*_u16(a,uint32(c+k)))
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(f)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+30))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(f)
A=b+32
q=w+k
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn31895(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var at,c,au,av,aw,ax,ay,az,D,aA,z,A,aB,B,d,E int32
var n,b,aC,F,aD,aE,aF,x,G,H,I,J,K,aG,L,N int32
var aH,O,y,C,P,Q,aI,o,aJ,aK,R,S,T,aL,aM,e int32
var aN,U,p,aO,V,W,X,aP,aQ,f,aR,q,aS,aT,Y,Z int32
var aa,aU,aV,g,aW,r,aX,aY,ab,ac,ad,aZ,a0,h,a1,s int32
var a2,a3,ae,af,ag,a4,a5,i,a6,t,a7,a8,ah,ai,aj,a9 int32
var ba,j,bb,u,bc,bd,ak,al,am,be,bf,k,bg,v,bh,bi int32
var an,ao,ap,bj,bk,l,bl,w,bm,bn,aq,ar,as,bo,bp,bq int32
var br int32
_,_,_,_,_,_,_,_,_,_,_,_=aw,ay,aL,aP,aU,aZ,a4,a9,be,bj,bo,bq
at=m.G0
c=at+ -64
m.G0=c
switch l1-8{case 0:goto g
case 1:goto h
default:}
if 28<l1{goto b
}
ay=Fn35527(m,l0+l1<<6+4,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l1==4{goto i
}
if 8<uint32(l1-18){goto b
}
*_i32(a,uint32(l0)+1924)= -1
b:m.G0=c- -64
return
e:aw=Fn35527(m,l0+l1<<6+4,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
h:av=1
*_u8(a,uint32(l0)+2425)=uint8(av)
goto e
g:au=1
*_u8(a,uint32(l0)+2424)=uint8(au)
goto e
a:return
i:D=0
aA= *_i32(a,uint32(l2)+8)
z=int32(*_i16(a,uint32(l2)+4))
if z<D{goto j
}
A=z>>5
k:if uint32(A)<=uint32(D){n=65535
goto c
}
aB= *_i32(a,uint32(l2)+16)
if z&2!=0{goto l
}
B=aB
m:d=int32(*_u16(a,uint32(B+0)))
if d&63488!=55296{n=d
goto c
}
if d&1024==0{goto n
}
n=d
c:b=n
o:if uint32(b)<=55295{goto p
}
if uint32(b)<=65535{goto q
}
if 1114111<uint32(b){x=4756
goto d
}
aE=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[191])))
aF=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aE<<1)+uint32(_consts[192])))
x=b&31+aF<<2
d:G=1
H=int32(*_u16(a,uint32(x<<(uint(G)%32))+uint32(_consts[192])))
if 704<=uint32(H){goto r
}
I=int32(uint32(H)>>6)-G
s:if I!=0{goto f
}
J=0
K=2147483647
aG= *_i32(a,uint32(l2)+16)
L=int32(*_u16(a,uint32(l2)+4))
if L&2!=0{goto t
}
N=aG
u:aH= *_i32(a,uint32(l2)+8)
O=base.I32_extend16_s(L)
if O<0{goto v
}
y=O>>5
w:if J<y{goto x
}
C=y
y:P=y-C
if K<P{goto z
}
Q=P
A:aI=Fn35775(m,N+C<<1,Q)
a=m.M
if aI!=1{goto f
}
*_i32(a,uint32(l0)+1924)=b
o=b+1
aJ=2
*_u16(a,uint32(c)+4)=uint16(aJ)
*_i32(a,uint32(c))=26254004
if uint32(o)<=65535{goto B
}
if 1114111<uint32(o){goto C
}
aK=int32(uint32(o)>>10)-10304
*_u16(a,uint32(c)+6)=uint16(aK)
R=o&1023| -9216
S=8
T=66
D: *_u16(a,uint32(c+S))=uint16(R)
*_u16(a,uint32(c)+4)=uint16(T)
C:aL=Fn35529(m,l0+1156,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e=Fn35521(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
U=2
p=b+U
*_u16(a,uint32(e)+4)=uint16(U)
*_i32(a,uint32(e))=26254004
if uint32(p)<=65535{goto E
}
if 1114111<uint32(p){goto F
}
aO=int32(uint32(p)>>10)-10304
*_u16(a,uint32(e)+6)=uint16(aO)
V=p&1023| -9216
W=8
X=66
G: *_u16(a,uint32(e+W))=uint16(V)
*_u16(a,uint32(e)+4)=uint16(X)
F:aP=Fn35529(m,l0+1220,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f=Fn35521(m,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
q=b+3
aS=2
*_u16(a,uint32(f)+4)=uint16(aS)
*_i32(a,uint32(f))=26254004
if uint32(q)<=65535{goto H
}
if 1114111<uint32(q){goto I
}
aT=int32(uint32(q)>>10)-10304
*_u16(a,uint32(f)+6)=uint16(aT)
Y=q&1023| -9216
Z=8
aa=66
J: *_u16(a,uint32(f+Z))=uint16(Y)
*_u16(a,uint32(f)+4)=uint16(aa)
I:aU=Fn35529(m,l0+1284,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
g=Fn35521(m,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
r=b+4
aX=2
*_u16(a,uint32(g)+4)=uint16(aX)
*_i32(a,uint32(g))=26254004
if uint32(r)<=65535{goto K
}
if 1114111<uint32(r){goto L
}
aY=int32(uint32(r)>>10)-10304
*_u16(a,uint32(g)+6)=uint16(aY)
ab=r&1023| -9216
ac=8
ad=66
M: *_u16(a,uint32(g+ac))=uint16(ab)
*_u16(a,uint32(g)+4)=uint16(ad)
L:aZ=Fn35529(m,l0+1348,g)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h=Fn35521(m,g)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
s=b+5
a2=2
*_u16(a,uint32(h)+4)=uint16(a2)
*_i32(a,uint32(h))=26254004
if uint32(s)<=65535{goto N
}
if 1114111<uint32(s){goto O
}
a3=int32(uint32(s)>>10)-10304
*_u16(a,uint32(h)+6)=uint16(a3)
ae=s&1023| -9216
af=8
ag=66
P: *_u16(a,uint32(h+af))=uint16(ae)
*_u16(a,uint32(h)+4)=uint16(ag)
O:a4=Fn35529(m,l0+1412,h)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i=Fn35521(m,h)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
t=b+6
a7=2
*_u16(a,uint32(i)+4)=uint16(a7)
*_i32(a,uint32(i))=26254004
if uint32(t)<=65535{goto Q
}
if 1114111<uint32(t){goto R
}
a8=int32(uint32(t)>>10)-10304
*_u16(a,uint32(i)+6)=uint16(a8)
ah=t&1023| -9216
ai=8
aj=66
S: *_u16(a,uint32(i+ai))=uint16(ah)
*_u16(a,uint32(i)+4)=uint16(aj)
R:a9=Fn35529(m,l0+1476,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
j=Fn35521(m,i)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
u=b+7
bc=2
*_u16(a,uint32(j)+4)=uint16(bc)
*_i32(a,uint32(j))=26254004
if uint32(u)<=65535{goto T
}
if 1114111<uint32(u){goto U
}
bd=int32(uint32(u)>>10)-10304
*_u16(a,uint32(j)+6)=uint16(bd)
ak=u&1023| -9216
al=8
am=66
V: *_u16(a,uint32(j+al))=uint16(ak)
*_u16(a,uint32(j)+4)=uint16(am)
U:be=Fn35529(m,l0+1540,j)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
k=Fn35521(m,j)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
v=b+8
bh=2
*_u16(a,uint32(k)+4)=uint16(bh)
*_i32(a,uint32(k))=26254004
if uint32(v)<=65535{goto W
}
if 1114111<uint32(v){goto X
}
bi=int32(uint32(v)>>10)-10304
*_u16(a,uint32(k)+6)=uint16(bi)
an=v&1023| -9216
ao=8
ap=66
Y: *_u16(a,uint32(k+ao))=uint16(an)
*_u16(a,uint32(k)+4)=uint16(ap)
X:bj=Fn35529(m,l0+1604,k)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
l=Fn35521(m,k)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
w=b+9
bm=2
*_u16(a,uint32(l)+4)=uint16(bm)
*_i32(a,uint32(l))=26254004
if uint32(w)<=65535{goto Z
}
if 1114111<uint32(w){goto aa
}
bn=int32(uint32(w)>>10)-10304
*_u16(a,uint32(l)+6)=uint16(bn)
aq=w&1023| -9216
ar=8
as=66
ab: *_u16(a,uint32(l+ar))=uint16(aq)
*_u16(a,uint32(l)+4)=uint16(as)
aa:bo=Fn35529(m,l0+1668,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35521(m,l)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
f: *_i32(a,uint32(l0)+1924)= -1
goto b
j:A=aA
goto k
l:B=l2+6
goto m
n:if 1==A{n=d
goto c
}
E=int32(*_u16(a,uint32(B+2)))
if E&64512!=56320{n=d
goto c
}
b=d<<10+E-56613888
goto o
p:aC=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[192])))
x=b&31+aC<<2
goto d
q:if uint32(b)<56320{goto ac
}
F=0
ad:aD=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+F)+uint32(_consts[192])))
x=b&31+aD<<2
goto d
ac:F=640
goto ad
r:I= -1
goto s
t:N=l2+6
goto u
v:y=aH
goto w
x:C=J
goto y
z:Q=K
goto A
B:R=o
S=6
T=34
goto D
E:V=p
W=6
X=34
goto G
H:Y=q
Z=6
aa=34
goto J
K:ab=r
ac=6
ad=34
goto M
N:ae=s
af=6
ag=34
goto P
Q:ah=t
ai=6
aj=34
goto S
T:ak=u
al=6
am=34
goto V
W:an=v
ao=6
ap=34
goto Y
Z:aq=w
ar=6
as=34
goto ab
}
func Fn32040(m*base.Module,l0 int32){a:=m.M
var q,r,s,t,e,u,v,w,c,d,j,k,l,n,f,x int32
var y,o,p,b,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,g,R,S,T,h,U,V,W,i,X,Y int32
var Z,aa int32
_,_,_,_,_,_,_,_,_=x,z,B,D,F,H,J,L,O
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0)+24)
switch t-3{case 0:goto f
case 1:goto g
default:case 3:goto h
}
b: *_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+24)=2
h= *_i32(a,uint32(l0)+16)
if h!=0{goto i
}
j: *_i32(a,uint32(l0)+16)=0
i= *_i32(a,uint32(l0)+20)
if i!=0{goto k
}
c: *_i32(a,uint32(l0)+20)=0
aa=m.G0
m.G0=aa+32
return
e:base.Wasm_trap_unreachable()
for{}
h:g= *_i32(a,uint32(l0)+8)
if g==0{goto b
}
R= *_i32(a,uint32(g))
S= *_i32(a,uint32(R)+4)
m.T0[S].(func(*base.Module,int32))(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
g:c= *_i32(a,uint32(l0)+8)
if c==0{goto b
}
d= *_i32(a,uint32(c-4))
if d==0{goto d
}
j=c+d*96
k=d&7
if k!=0{goto l
}
p=j
m:if uint32((d-1)&134217727)<7{goto d
}
b=p-768
n:z=Fn32044(m,b+672)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn32044(m,b+576)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn32044(m,b+480)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn32044(m,b+384)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn32044(m,b+288)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn32044(m,b+192)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn32044(m,b+96)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn32044(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b!=c{b=b-768
goto n
}
d:Fn33742(m,c-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
f:e= *_i32(a,uint32(l0)+8)
if e==0{goto b
}
u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u)+4)
m.T0[v].(func(*base.Module,int32))(m,e)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
l:l=j
n=k
o:f=l-96
x=Fn32044(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o=n-1
if o!=0{l=f
n=o
goto o
}
p=f
goto m
i:U= *_i32(a,uint32(h))
Fn33742(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn33742(m,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto j
k:X= *_i32(a,uint32(i))
Y= *_i32(a,uint32(X)+4)
m.T0[Y].(func(*base.Module,int32))(m,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
goto c
}
func Fn32044(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
_=c
*_i32(a,uint32(l0))=25842148
Fn32040(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c=Fn35521(m,l0+28)
a=m.M
d=m.ExcPending
if d==0{return l0
}
a:return 0
}
func Fn33574(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var y,z,A,b,B,C,D,l,E,F,g,G,H,I,J,K int32
var n,c,L,N,o,h,O,P,Q,p,R,q,r,S,i,T int32
var s,U,V,t,W,X,d,Y,Z,u,j,aa,ab,ac,ad,ae int32
var af int32
var k,v,e,w,x,f float64
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
b=A-16
m.G0=b
B= *_i32(a,uint32(l5))
if 0<B{goto a
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+32)
l=m.T0[D].(func(*base.Module,int32)int32)(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l3))=l
if l2!=0{goto h
}
k=base.F64_add(l1,base.F64_convert_i32_s(l))
i:F=m.G0
g=F-16
m.G0=g
G= *_i32(a,uint32(l5))
if 0<G{goto c
}
v=float64(8.64e+07)
e=base.F64_floor(base.F64_div(k,v))
*_i32(a,uint32(b+8))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(k),base.F64_mul(e,v)))
if base.F64_lt(e,float64(-2.147483648e+09))|base.F64_gt(e,float64(2.147483647e+09))!=0{goto j
}
Fn32144(m,base.I32_trunc_sat_f64_s(e),b+12,b+7,b+6,b+5,g+14,l5)
a=m.M
c:m.G0=g+16
H= *_i32(a,uint32(l5))
if 0<H{goto a
}
I= *_i32(a,uint32(b)+8)
J=int32(*_u8(a,uint32(b)+5))
K=int32(*_i8(a,uint32(b)+6))
n=int32(*_i8(a,uint32(b)+7))
c= *_i32(a,uint32(b)+12)
if c&3!=0{h=0
goto d
}
L=base.I32_rem_s(c,int32(100))
if L!=0{h=12
goto d
}
N=base.I32_rem_s(c,int32(400))
if N!=0{goto k
}
o=12
l:h=o
d:O=int32(*_i8(a,uint32(n+25843488+h)))
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+20)
p=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,1,c,n,K,J&255,I,O,l5)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
q= *_i32(a,uint32(l3))
r=p-q
*_i32(a,uint32(l4))=r
if l2==0{goto a
}
if p==q{goto a
}
w=base.F64_sub(l1,base.F64_convert_i32_s(r))
S=m.G0
i=S-16
m.G0=i
T= *_i32(a,uint32(l5))
if 0<T{goto e
}
x=float64(8.64e+07)
f=base.F64_floor(base.F64_div(w,x))
*_i32(a,uint32(b+8))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(w),base.F64_mul(f,x)))
if base.F64_lt(f,float64(-2.147483648e+09))|base.F64_gt(f,float64(2.147483647e+09))!=0{goto m
}
Fn32144(m,base.I32_trunc_sat_f64_s(f),b+12,b+7,b+6,b+5,i+14,l5)
a=m.M
e:m.G0=i+16
s=0
U= *_i32(a,uint32(l5))
if s<U{goto a
}
V=int32(*_i8(a,uint32(b)+6))
t=int32(*_i8(a,uint32(b)+7))
W= *_i32(a,uint32(b)+8)
X=int32(*_u8(a,uint32(b)+5))
d= *_i32(a,uint32(b)+12)
if d&3!=0{j=s
goto f
}
Y=base.I32_rem_s(d,int32(100))
if Y!=0{j=12
goto f
}
Z=base.I32_rem_s(d,int32(400))
if Z!=0{goto n
}
u=12
o:j=u
f:aa=int32(*_i8(a,uint32(t+25843488+j)))
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+20)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,1,d,t,V,X&255,W,aa,l5)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(l3))
*_i32(a,uint32(l4))=ad-af
a:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
b:return
h:k=l1
goto i
j: *_i32(a,uint32(l5))=1
goto c
k:o=0
goto l
m: *_i32(a,uint32(l5))=1
goto e
n:u=0
goto o
}
func Fn34252(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,z,A,B,c,C,D,E,F,k,l,n,o,p,G,i int32
var q,r,e,s,H,t,I,f,j,u,d,g,J,K,L,v int32
var h,N,O,w,x,P,y int32
b=l1
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
c=B-16
m.G0=c
if uint32(b)<=64{goto d
}
if 16777216<=uint32(b){goto e
}
if uint32(b)<=6911{goto f
}
l=int32(uint32(b)>>16)
if uint32(b)<=1179647{goto g
}
*_u8(a,uint32(c)+12)=uint8(l)
n=126
o=c+13
p=3
h:G=int32(uint32(b)>>8)
*_u8(a,uint32(o))=uint8(G)
i=p
q=n
i: *_u8(a,uint32(c+11+i))=uint8(b)
r=1
e=i+r
s=q<<(uint(r)%32)
j:H=s|l2
*_u8(a,uint32(c)+11)=uint8(H)
t= *_i32(a,uint32(l0)+24)
if t==0{goto a
}
I= *_i32(a,uint32(l0)+32)
f=I+e
j= *_i32(a,uint32(l0)+28)
if j<f{goto k
}
w=j
x=t
l: *_i32(a,uint32(l0)+32)=f
if e==0{goto a
}
base.MemoryCopy(m,x+(w-f),c+11,e)
a:P= *_i32(a,uint32(l0)+32)
y=P
m:m.G0=c+16
return y
c:base.Wasm_trap_unreachable()
for{}
d:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+60)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,l0,b<<1+32|l2)
a=m.M
F=m.ExcPending
if F==0{y=E
goto m
}
b:return 0
e:k=8
*_i32(a,uint32(c)+12)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(b,k)
e=5
s=254
goto j
f:i=1
q=int32(uint32(b)>>8)+81
goto i
g:n=l+108
o=c+12
p=2
goto h
k:u=j
n:d=u<<1
if d<=f{u=d
goto n
}
g=Fn34278(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if g==0{goto o
}
v= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+32)
if h!=0{goto p
}
q:Fn34280(m,v)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(l0)+28)=d
*_i32(a,uint32(l0)+24)=g
w=d
x=g
goto l
o:K= *_i32(a,uint32(l0)+24)
Fn34280(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i64(a,uint32(l0)+24)=0
goto a
p:N= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,g+(d-h),v+(N-h),h)
goto q
}
func Fn35582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,y,c,q,z,b,d,A,g,B,C,i,D,E,F,G int32
var H,I,r,J,j,K,L,N,k,O,P,Q,R,S,T,e int32
var l,U,V,W,f,X,Y,s,t,u,v,n,Z,w,o,x int32
var aa,ab,ac,ad,p,ae,af,ag int32
_,_,_,_,_,_,_=B,D,H,L,O,S,ac
h=0
y=m.G0
c=y-16
m.G0=c
*_i32(a,uint32(c)+12)=h
*_i32(a,uint32(c)+8)=h
q=c+12
z=m.G0
b=z-48
m.G0=b
d=c+8
A= *_i32(a,uint32(d))
if h<A{goto j
}
g=l3&224
if g==0{goto e
}
if l1==0{goto e
}
*_i32(a,uint32(d))=1
f=0
b:m.G0=b+48
if f==0{goto k
}
Y=int32(*_u8(a,uint32(l2)+4))
switch Y{case 0:o=9844351
goto c
case 1:goto l
case 2:goto m
default:}
base.Wasm_trap_unreachable()
for{}
j:f=0
goto b
e:if l1!=0{f=l1
goto b
}
if g!=64{goto n
}
if l2!=0{goto o
}
k=0
O=Fn34401(m,b+12,9844351,k,k,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
p:Q=Fn34212(m,b+12,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn34397(m,b+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=Q
d:l= *_i32(a,uint32(q))
if l!=0{goto q
}
r: *_i32(a,uint32(q))=e
f=e
goto b
f:e=0
goto d
s: *_i32(a,uint32(d))=1
goto f
n:if g!=32{goto t
}
r=Fn34278(m,116)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if r!=0{goto u
}
*_i32(a,uint32(d))=7
goto f
t:if g!=0{goto s
}
if l2!=0{goto v
}
i=0
D=Fn34401(m,b+12,9844351,i,i,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
w:F=Fn34207(m,b+12,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn34397(m,b+12)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=F
goto d
v:B=Fn34402(m,b+12,l2)
a=m.M
C=m.ExcPending
if C==0{goto w
}
a:return
u:j=Fn34213(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(j)+112)=0
*_i32(a,uint32(j))=26273484
e=j
goto d
o:L=Fn34402(m,b+12,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto p
q:U= *_i32(a,uint32(l))
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32))(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto r
g:p= *_i32(a,uint32(c)+12)
if p!=0{goto x
}
h:m.G0=c+16
return
k:Fn35503(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto g
i:aa=Fn35748(m,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn35574(m,l0,aa,l3,f,22935)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto g
c:x=o
goto i
l:o=l2+19
goto c
m:s= *_i32(a,uint32(l2)+28)
t= *_i32(a,uint32(s)+8)
if t!=0{o=t
goto c
}
u=9844351
v= *_i32(a,uint32(s)+4)
if v!=0{goto y
}
n=u
z:Z=int32(*_u8(a,uint32(n)))
if Z==64{goto A
}
w=n
B:x=w
goto i
y:n=v
goto z
A:w=u
goto B
x:ae= *_i32(a,uint32(p))
af= *_i32(a,uint32(ae)+4)
m.T0[af].(func(*base.Module,int32))(m,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto h
goto h
}
func Fn35917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,f,b,h,u,l,c,n,v,i,o,w,p,x,y,q int32
var j,d,z,A,B,r,C,D,E,F,G,H,I,s,t,J int32
var K,k,e,L,N,O int32
g=0
f=m.G0
b=f+ -64
m.G0=b
if l0!=0{goto f
}
Fn37790(m,9260851,9123318,96,8570582)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260470,9123318,98,8570582)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560263,9123318,97,8570582)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:h= *_i32(a,uint32(l0))
u=int32(*_u16(a,uint32(h)+48))
if u!=2{goto h
}
if l2==0{goto g
}
if l1!=0{c=l1
goto d
}
l= *_i32(a,uint32(h)+140)
if l!=0{c=l
goto d
}
e=g
c:m.G0=b- -64
return e
d:n= *_i32(a,uint32(c))
if n==0{e=g
goto c
}
v= *_i32(a,uint32(h)+56)
if v<=2{goto i
}
*_i32(a,uint32(b)+48)=160
x=Fn36067(m,l2,8390835,f+-16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
q= *_i32(a,uint32(c))
if q!=0{goto j
}
k:t=0
J=Fn36067(m,l2,8390771,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!= -1{e=t
goto c
}
b:k= -3
l: *_i32(a,uint32(l0)+4)=k
e=k
goto c
i:i=c+4
o=n
m:w=int32(*_u8(a,uint32(o)+12))
if w!=0{k= -12
goto l
}
p= *_i32(a,uint32(i))
if p!=0{i=i+4
o=p
goto m
}
e=g
goto c
a:return 0
j:j=c+4
d=q
n:z= *_i32(a,uint32(d))
*_i32(a,uint32(b)+32)=z
A=Fn36067(m,l2,8527542,f+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
r=int32(*_i8(a,uint32(d)+12))
if r!=0{goto o
}
p:E= *_i32(a,uint32(d)+8)
if E!=0{goto q
}
e:H=Fn36067(m,l2,8390571,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
*_i32(a,uint32(l0)+4)=0
s= *_i32(a,uint32(j))
if s!=0{j=j+4
d=s
goto n
}
goto k
o: *_i32(a,uint32(b)+16)=r
C=Fn36067(m,l2,9140555,f+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
goto p
q: *_i32(a,uint32(b))=d+4
F=Fn36067(m,l2,9242667,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto b
}
goto e
goto e
}
func Fn36186(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,V,W,X,c,B,Y,Z,C,d,j,b,k,l,n,q int32
var h,aa,ab,ac,ad,ae,r,af,e,ag,i,f,s,D,E,F int32
var G,ah,o,ai,H,aj,ak,w,I,al,t,J,am,an,u,ao int32
var ap,aq,ar,as,at,au,K,av,x,L,y,N,aw,ax,ay,az int32
var aA,O,aB,P,aC,aD,Q,R,aE,aF,aG,z,S,A,aH,T int32
var aI,U,g,p,aJ int32
v=0
V=m.G0
W=m.G4
if V-W<65536{goto o
}
X=m.G0
m.G0=X-32
c=l0
B=v
f:Y= *_i32(a,uint32(c))
switch Y{case 0:goto p
default:g=B
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8:goto u
}
a:p=g
c:aJ=m.G0
m.G0=aJ+32
return p
o:base.Wasm_trap_unreachable()
for{}
u:A=c
v:aH= *_i32(a,uint32(A)+12)
T=Fn36186(m,aH,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if T!=0{g=T
goto a
}
U= *_i32(a,uint32(A)+16)
if U!=0{A=U
goto v
}
p=0
goto c
g:S=0
if z!=0{c=z
B=S
goto f
}
g=S
goto a
s:aG= *_i32(a,uint32(c)+12)
z=aG
goto g
r:aB= *_i32(a,uint32(c)+12)
P=Fn36186(m,aB,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if P!=0{g=P
goto a
}
aD= *_i32(a,uint32(c)+16)
if aD!=3{goto w
}
Q= *_i32(a,uint32(c)+20)
if Q!=0{goto x
}
h:aF= *_i32(a,uint32(c)+24)
z=aF
goto g
i:aw= *_i32(a,uint32(y)+12)
ax= *_i32(a,uint32(y)+16)
ay= *_i32(a,uint32(N))
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,aw,ax)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az!=0{goto y
}
O= -400
z:g=O
goto a
p:y=c
N=l1+72
goto i
t:C=l1+72
j=c
k=v
n=v
d=j
b=k
l=n
j:q= *_i32(a,uint32(d)+16)
h= *_i32(a,uint32(d)+12)
aa= *_i32(a,uint32(h))
if aa==0{goto A
}
if b==0{goto k
}
aq= *_i32(a,uint32(b)+12)
ar= *_i32(a,uint32(b)+16)
as= *_i32(a,uint32(C))
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,aq,ar)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at!=0{goto k
}
p= -400
goto c
q:Z= *_i32(a,uint32(c)+12)
c=Z
goto f
B:y=x
N=C
goto i
l:if q!=0{j=q
k=x
n=L
d=j
b=k
l=n
goto j
}
goto B
d:x=h
L=d
goto l
A:if b==0{goto d
}
ab= *_i32(a,uint32(h)+20)
ac= *_i32(a,uint32(b)+20)
if ab!=ac{goto d
}
ad= *_i32(a,uint32(h)+4)
ae= *_i32(a,uint32(b)+4)
if ad!=ae{goto d
}
r= *_i32(a,uint32(h)+12)
af= *_i32(a,uint32(h)+16)
e=af-r
if 0<e{goto C
}
D:u=0
m:if u!=0{g=u
goto a
}
ao= *_i32(a,uint32(l)+16)
if d==ao{goto E
}
F:if d!=0{goto G
}
H:x=b
L=l
goto l
C:ag= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+12)
f=ag-i
s=f+e
D= *_i32(a,uint32(b)+48)
E=0
if base.B2i32(s<24)&base.B2i32(D<=E)==E{goto I
}
I=i+f
if e!=0{goto J
}
K:al=0
*_u8(a,uint32(e+I))=uint8(al)
n:an= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=an+f+e
goto D
e:J=t+f
if e!=0{goto L
}
M:am=0
*_u8(a,uint32(e+J))=uint8(am)
*_i32(a,uint32(b)+48)=F
*_i32(a,uint32(b)+12)=t
goto n
I:F=s+16
if F<=D{goto N
}
if b+24==i{goto O
}
H=s+17
if i!=0{goto P
}
ak=Fn38022(m,H)
a=m.M
w=ak
Q:if w!=0{t=w
goto e
}
u= -5
goto m
N:G=i+f
if e!=0{goto R
}
S:ah=0
*_u8(a,uint32(e+G))=uint8(ah)
goto n
R:base.MemoryCopy(m,G,r,e)
goto S
O:o=Fn38022(m,s+17)
a=m.M
if o==0{goto T
}
if f<=0{t=o
goto e
}
if f!=0{goto U
}
V:ai=0
*_u8(a,uint32(o+f))=uint8(ai)
t=o
goto e
T:u= -5
goto m
U:base.MemoryCopy(m,o,i,f)
goto V
P:aj=Fn38025(m,i,H)
a=m.M
w=aj
goto Q
J:base.MemoryCopy(m,I,r,e)
goto K
L:base.MemoryCopy(m,J,r,e)
goto M
E:ap= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l)+16)=ap
*_i32(a,uint32(d)+16)=0
goto F
G:Fn36136(m,d)
a=m.M
Fn38023(m,d)
a=m.M
goto H
k:K=Fn36186(m,h,l1)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if K!=0{g=K
goto a
}
if q!=0{j=q
k=0
n=d
d=j
b=k
l=n
goto j
}
p=0
goto c
b:return 0
y:O=0
goto z
w:p=0
goto c
x:R=Fn36186(m,Q,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if R!=0{g=R
goto a
}
goto h
goto h
}
func Fn36191(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,cw,cx,cy,b,a2,af,a3,cz,z,cA,cB,cC,c,a4,ag int32
var a5,a6,cD,ah,ai,a7,cE,aj,cF,a8,cG,cH,r,cI,ak,al int32
var cJ,cK,cL,am,a9,cM,cN,ba,A,B,bb,cO,C,cP,D,cQ int32
var bc,bd,cR,be,an,bf,bg,cS,bh,j,E,cT,ao,bi,cU,F int32
var cV,cW,cX,d,bj,ap,bk,bl,cY,aq,ar,bm,cZ,as,c0,bn int32
var c1,c2,s,c3,at,au,c4,c5,c6,av,bo,c7,c8,bp,G,H int32
var bq,c9,I,da,J,db,br,bs,dc,bt,aw,bu,bv,dd,bw,k int32
var K,de,df,bx,dg,dh,t,di,ax,ay,dj,dk,dl,dm,h,L int32
var x,dn,az,by,do,dp,bz,bA,dq,dr,ds,dt,du,dv,dw,aA int32
var dx,dy,dz,q,bB,dA,aB,bC,dB,bD,dC,dD,bE,dE,dF,aC int32
var bF,dG,dH,bG,N,O,bH,dI,i,P,dJ,dK,dL,e,bI,aD int32
var bJ,bK,dM,aE,aF,bL,dN,aG,dO,bM,dP,dQ,u,dR,aH,aI int32
var dS,dT,dU,aJ,bN,dV,dW,bO,Q,R,bP,dX,S,dY,T,dZ int32
var bQ,bR,d0,bS,aK,bT,bU,d1,bV,l,bW,d2,U,d3,bX,V int32
var d4,d5,d6,f,bY,aL,bZ,b0,d7,aM,aN,b1,d8,aO,d9,b2 int32
var ea,eb,v,ec,aP,aQ,ed,ee,ef,aR,b3,eg,eh,b4,W,X int32
var b5,ei,Y,ej,Z,ek,b6,b7,el,b8,aS,b9,ca,em,cb,n int32
var cc,en,cd,aT,ce,aa,eo,ep,eq,g,cf,aU,cg,ch,er,aV int32
var aW,ci,es,aX,et,cj,eu,ev,w,ew,aY,aZ,ex,ey,ez,a0 int32
var ck,eA,eB,cl,ab,ac,cm,eC,ad,eD,ae,eE,cn,co,eF,cp int32
var a1,cq,cr,eG,cs,o,ct,eH,cu,p,cv,eI int32
y=0
cw=m.G0
cx=m.G4
if cw-cx<65536{goto B
}
cy=m.G0
m.G0=cy-32
b=l0
C:a2= *_i32(a,uint32(b))
if a2!=6{goto D
}
dg= *_i32(a,uint32(b)+16)
if 15<dg{p=y
goto a
}
dh= *_i32(a,uint32(b)+12)
b=dh
goto C
B:base.Wasm_trap_unreachable()
for{}
o:eI=m.G0
m.G0=eI+32
return cv
a:cv=p
goto o
E:t= *_i32(a,uint32(b)+4)
di= *_i32(a,uint32(b)+16)
if di!=0{N=y
O=t
goto h
}
if t&128==0{goto F
}
ay=1
G:if t&64!=0{N=ay
O=t
goto h
}
*_i32(a,uint32(b)+4)=t|8
dj= *_i32(a,uint32(b)+12)
dk=m.G0
dl=m.G4
if dk-dl<65536{goto H
}
dm=m.G0
m.G0=dm-32
h=dj
L=0
p:x=0
dn= *_i32(a,uint32(h))
switch dn-4{case 0:goto i
case 1:goto I
case 2:goto J
case 3,4:goto K
case 5:goto L
default:q=x
}
g:bE=q|L
M:dE=m.G0
m.G0=dE+32
if bE==0{goto q
}
dF= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=dF|64
aC= *_i32(a,uint32(b)+20)
if aC<=31{goto N
}
bF=1
O:dG= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=bF|dG
q:dH= *_i32(a,uint32(b)+4)
bG=dH& -9
*_i32(a,uint32(b)+4)=bG
N=ay
O=bG
h:bH=1
dI= *_i32(a,uint32(b)+12)
if O&64!=0{goto P
}
i=l2
Q:P=0
dJ=m.G0
dK=m.G4
if dJ-dK<65536{goto R
}
dL=m.G0
m.G0=dL-32
e=dI
S:bI= *_i32(a,uint32(e))
if bI!=6{goto T
}
dP= *_i32(a,uint32(e)+16)
if 15<dP{l=P
goto b
}
dQ= *_i32(a,uint32(e)+12)
e=dQ
goto S
D:switch a2-4{case 0:case 1:goto E
default:p=y
goto a
case 3,4:goto U
}
cU= *_i32(a,uint32(b)+12)
F=0
cV=m.G0
cW=m.G4
if cV-cW<65536{goto V
}
cX=m.G0
m.G0=cX-32
d=cU
W:bj= *_i32(a,uint32(d))
if bj!=6{goto X
}
c1= *_i32(a,uint32(d)+16)
if 15<c1{k=F
goto c
}
c2= *_i32(a,uint32(d)+12)
d=c2
goto W
U:af=b
a3=y
Y:cz= *_i32(a,uint32(af)+12)
z=0
cA=m.G0
cB=m.G4
if cA-cB<65536{goto Z
}
cC=m.G0
m.G0=cC-32
c=cz
aa:a4= *_i32(a,uint32(c))
if a4!=6{goto ab
}
cG= *_i32(a,uint32(c)+16)
if 15<cG{j=z
goto d
}
cH= *_i32(a,uint32(c)+12)
c=cH
goto aa
ac:p=ao
goto a
ad:if E!=1{goto ae
}
ao=1
af:bi= *_i32(a,uint32(af)+16)
if bi!=0{af=bi
a3=ao
goto Y
}
goto ac
Z:base.Wasm_trap_unreachable()
for{}
r:cT=m.G0
m.G0=cT+32
goto ad
d:E=j
goto r
ag:r= *_i32(a,uint32(c)+4)
cI= *_i32(a,uint32(c)+16)
if cI!=0{A=z
B=r
goto j
}
if r&128==0{goto ah
}
al=1
ai:if r&64!=0{A=al
B=r
goto j
}
*_i32(a,uint32(c)+4)=r|8
cJ= *_i32(a,uint32(c)+12)
cK=Fn36207(m,cJ)
a=m.M
if cK==0{goto s
}
cL= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=cL|64
am= *_i32(a,uint32(c)+20)
if am<=31{goto aj
}
a9=1
ak:cM= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=a9|cM
s:cN= *_i32(a,uint32(c)+4)
ba=cN& -9
*_i32(a,uint32(c)+4)=ba
A=al
B=ba
j:bb=1
cO= *_i32(a,uint32(c)+12)
if B&64!=0{goto al
}
C=l2
am:cP=Fn36191(m,cO,l1,C)
a=m.M
if cP==1{goto an
}
D=A
ao:cQ= *_i32(a,uint32(c)+16)
if cQ!=3{j=D
goto d
}
bc= *_i32(a,uint32(c)+20)
if bc!=0{goto ap
}
an=D
aq:bf= *_i32(a,uint32(c)+24)
if bf==0{j=an
goto d
}
bg=1
cS=Fn36191(m,bf,l1,C)
a=m.M
if cS==bg{goto ar
}
bh=an
as:j=bh
goto d
ab:switch a4-4{case 0:case 1:goto ag
default:j=z
goto d
case 3,4:goto at
}
cE= *_i32(a,uint32(c)+12)
aj=Fn36191(m,cE,l1,l2)
a=m.M
cF= *_i32(a,uint32(c)+20)
if cF!=0{j=aj
goto d
}
if aj!=1{j=aj
goto d
}
a8=1
*_i32(a,uint32(c)+40)=a8
E=a8
goto r
at:ag=c
a5=z
au:a6=1
cD= *_i32(a,uint32(ag)+12)
ah=Fn36191(m,cD,l1,l2)
a=m.M
if ah!=a6{goto av
}
ai=a6
aw:a7= *_i32(a,uint32(ag)+16)
if a7!=0{ag=a7
a5=ai
goto au
}
j=ai
goto d
av:if ah<0{j=ah
goto d
}
ai=a5
goto aw
ah:ak=0
if l2==ak{A=ak
B=r
goto j
}
al=ak
goto ai
aj:if am==0{goto s
}
a9=int32(1)<<(uint(am)%32)
goto ak
al:C=bb
goto am
an:D=bb
goto ao
ap:bd=1
cR=Fn36191(m,bc,l1,C)
a=m.M
if cR==bd{goto ax
}
be=D
ay:an=be
goto aq
ax:be=bd
goto ay
ar:bh=bg
goto as
ae:if E<0{p=E
goto a
}
ao=a3
goto af
az:df= *_i32(a,uint32(b)+20)
if df!=0{p=K
goto a
}
if K!=1{p=K
goto a
}
bx=1
*_i32(a,uint32(b)+40)=bx
cv=bx
goto o
V:base.Wasm_trap_unreachable()
for{}
t:de=m.G0
m.G0=de+32
goto az
c:K=k
goto t
aA:s= *_i32(a,uint32(d)+4)
c3= *_i32(a,uint32(d)+16)
if c3!=0{G=F
H=s
goto k
}
if s&128==0{goto aB
}
au=1
aC:if s&64!=0{G=au
H=s
goto k
}
*_i32(a,uint32(d)+4)=s|8
c4= *_i32(a,uint32(d)+12)
c5=Fn36207(m,c4)
a=m.M
if c5==0{goto u
}
c6= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=c6|64
av= *_i32(a,uint32(d)+20)
if av<=31{goto aD
}
bo=1
aE:c7= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=bo|c7
u:c8= *_i32(a,uint32(d)+4)
bp=c8& -9
*_i32(a,uint32(d)+4)=bp
G=au
H=bp
k:bq=1
c9= *_i32(a,uint32(d)+12)
if H&64!=0{goto aF
}
I=l2
aG:da=Fn36191(m,c9,l1,I)
a=m.M
if da==1{goto aH
}
J=G
aI:db= *_i32(a,uint32(d)+16)
if db!=3{k=J
goto c
}
br= *_i32(a,uint32(d)+20)
if br!=0{goto aJ
}
aw=J
aK:bu= *_i32(a,uint32(d)+24)
if bu==0{k=aw
goto c
}
bv=1
dd=Fn36191(m,bu,l1,I)
a=m.M
if dd==bv{goto aL
}
bw=aw
aM:k=bw
goto c
X:switch bj-4{case 0:case 1:goto aA
default:k=F
goto c
case 3,4:goto aN
}
cZ= *_i32(a,uint32(d)+12)
as=Fn36191(m,cZ,l1,l2)
a=m.M
c0= *_i32(a,uint32(d)+20)
if c0!=0{k=as
goto c
}
if as!=1{k=as
goto c
}
bn=1
*_i32(a,uint32(d)+40)=bn
K=bn
goto t
aN:ap=d
bk=F
aO:bl=1
cY= *_i32(a,uint32(ap)+12)
aq=Fn36191(m,cY,l1,l2)
a=m.M
if aq!=bl{goto aP
}
ar=bl
aQ:bm= *_i32(a,uint32(ap)+16)
if bm!=0{ap=bm
bk=ar
goto aO
}
k=ar
goto c
aP:if aq<0{k=aq
goto c
}
ar=bk
goto aQ
aB:at=0
if l2==at{G=at
H=s
goto k
}
au=at
goto aC
aD:if av==0{goto u
}
bo=int32(1)<<(uint(av)%32)
goto aE
aF:I=bq
goto aG
aH:J=bq
goto aI
aJ:bs=1
dc=Fn36191(m,br,l1,I)
a=m.M
if dc==bs{goto aR
}
bt=J
aS:aw=bt
goto aK
aR:bt=bs
goto aS
aL:bw=bv
goto aM
F:ax=0
if l2==ax{N=ax
O=t
goto h
}
ay=ax
goto G
H:base.Wasm_trap_unreachable()
for{}
i:dD= *_i32(a,uint32(h)+12)
h=dD
goto p
aT:bB= *_i32(a,uint32(h)+20)
if bB!=0{goto aU
}
aB=0
aV:bC= *_i32(a,uint32(h)+24)
if bC!=0{goto aW
}
bD=aB
aX:dC= *_i32(a,uint32(h)+12)
h=dC
L=bD|L
goto p
I:dw= *_i32(a,uint32(h)+16)
switch dw{case 0:goto aY
default:goto i
case 3:goto aT
}
L:dr= *_i32(a,uint32(h)+12)
ds=Fn36207(m,dr)
a=m.M
if ds==0{q=x
goto g
}
dt= *_i32(a,uint32(h)+12)
du=int32(*_u8(a,uint32(dt)+4))
if du&8==0{q=1
goto g
}
dv= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=dv|64
bE=L|1
goto M
J:dq= *_i32(a,uint32(h)+16)
if 15<dq{q=x
goto g
}
goto i
K:az=h
by=x
aZ:do= *_i32(a,uint32(az)+12)
dp=Fn36207(m,do)
a=m.M
bz=dp|by
bA= *_i32(a,uint32(az)+16)
if bA!=0{az=bA
by=bz
goto aZ
}
q=bz
goto g
aY:aA= *_i32(a,uint32(h)+4)
if aA&16!=0{q=x
goto g
}
if aA&8!=0{q=1
goto g
}
*_i32(a,uint32(h)+4)=aA|16
dx= *_i32(a,uint32(h)+12)
dy=Fn36207(m,dx)
a=m.M
dz= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=dz& -17
q=dy
goto g
aU:dA=Fn36207(m,bB)
a=m.M
aB=dA
goto aV
aW:dB=Fn36207(m,bC)
a=m.M
bD=dB|aB
goto aX
N:if aC==0{goto q
}
bF=int32(1)<<(uint(aC)%32)
goto O
P:i=bH
goto Q
a0:if bW==1{goto a1
}
U=N
a2:d3= *_i32(a,uint32(b)+16)
if d3!=3{p=U
goto a
}
bX= *_i32(a,uint32(b)+20)
if bX!=0{goto a3
}
aT=U
a4:ce= *_i32(a,uint32(b)+24)
if ce==0{p=aT
goto a
}
aa=0
eo=m.G0
ep=m.G4
if eo-ep<65536{goto a5
}
eq=m.G0
m.G0=eq-32
g=ce
a6:cf= *_i32(a,uint32(g))
if cf!=6{goto a7
}
eu= *_i32(a,uint32(g)+16)
if 15<eu{o=aa
goto e
}
ev= *_i32(a,uint32(g)+12)
g=ev
goto a6
R:base.Wasm_trap_unreachable()
for{}
v:d2=m.G0
m.G0=d2+32
goto a0
b:bW=l
goto v
a8:u= *_i32(a,uint32(e)+4)
dR= *_i32(a,uint32(e)+16)
if dR!=0{Q=P
R=u
goto l
}
if u&128==0{goto a9
}
aI=1
ba:if u&64!=0{Q=aI
R=u
goto l
}
*_i32(a,uint32(e)+4)=u|8
dS= *_i32(a,uint32(e)+12)
dT=Fn36207(m,dS)
a=m.M
if dT==0{goto w
}
dU= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=dU|64
aJ= *_i32(a,uint32(e)+20)
if aJ<=31{goto bb
}
bN=1
bc:dV= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=bN|dV
w:dW= *_i32(a,uint32(e)+4)
bO=dW& -9
*_i32(a,uint32(e)+4)=bO
Q=aI
R=bO
l:bP=1
dX= *_i32(a,uint32(e)+12)
if R&64!=0{goto bd
}
S=i
be:dY=Fn36191(m,dX,l1,S)
a=m.M
if dY==1{goto bf
}
T=Q
bg:dZ= *_i32(a,uint32(e)+16)
if dZ!=3{l=T
goto b
}
bQ= *_i32(a,uint32(e)+20)
if bQ!=0{goto bh
}
aK=T
bi:bT= *_i32(a,uint32(e)+24)
if bT==0{l=aK
goto b
}
bU=1
d1=Fn36191(m,bT,l1,S)
a=m.M
if d1==bU{goto bj
}
bV=aK
bk:l=bV
goto b
T:switch bI-4{case 0:case 1:goto a8
default:l=P
goto b
case 3,4:goto bl
}
dN= *_i32(a,uint32(e)+12)
aG=Fn36191(m,dN,l1,i)
a=m.M
dO= *_i32(a,uint32(e)+20)
if dO!=0{l=aG
goto b
}
if aG!=1{l=aG
goto b
}
bM=1
*_i32(a,uint32(e)+40)=bM
bW=bM
goto v
bl:aD=e
bJ=P
bm:bK=1
dM= *_i32(a,uint32(aD)+12)
aE=Fn36191(m,dM,l1,i)
a=m.M
if aE!=bK{goto bn
}
aF=bK
bo:bL= *_i32(a,uint32(aD)+16)
if bL!=0{aD=bL
bJ=aF
goto bm
}
l=aF
goto b
bn:if aE<0{l=aE
goto b
}
aF=bJ
goto bo
a9:aH=0
if i==aH{Q=aH
R=u
goto l
}
aI=aH
goto ba
bb:if aJ==0{goto w
}
bN=int32(1)<<(uint(aJ)%32)
goto bc
bd:S=bP
goto be
bf:T=bP
goto bg
bh:bR=1
d0=Fn36191(m,bQ,l1,S)
a=m.M
if d0==bR{goto bp
}
bS=T
bq:aK=bS
goto bi
bp:bS=bR
goto bq
bj:bV=bU
goto bk
a1:U=bH
goto a2
a3:V=0
d4=m.G0
d5=m.G4
if d4-d5<65536{goto br
}
d6=m.G0
m.G0=d6-32
f=bX
bs:bY= *_i32(a,uint32(f))
if bY!=6{goto bt
}
ea= *_i32(a,uint32(f)+16)
if 15<ea{n=V
goto f
}
eb= *_i32(a,uint32(f)+12)
f=eb
goto bs
bu:if cc==1{goto bv
}
cd=U
bw:aT=cd
goto a4
br:base.Wasm_trap_unreachable()
for{}
x:en=m.G0
m.G0=en+32
goto bu
f:cc=n
goto x
bx:v= *_i32(a,uint32(f)+4)
ec= *_i32(a,uint32(f)+16)
if ec!=0{W=V
X=v
goto m
}
if v&128==0{goto by
}
aQ=1
bz:if v&64!=0{W=aQ
X=v
goto m
}
*_i32(a,uint32(f)+4)=v|8
ed= *_i32(a,uint32(f)+12)
ee=Fn36207(m,ed)
a=m.M
if ee==0{goto y
}
ef= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=ef|64
aR= *_i32(a,uint32(f)+20)
if aR<=31{goto bA
}
b3=1
bB:eg= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=b3|eg
y:eh= *_i32(a,uint32(f)+4)
b4=eh& -9
*_i32(a,uint32(f)+4)=b4
W=aQ
X=b4
m:b5=1
ei= *_i32(a,uint32(f)+12)
if X&64!=0{goto bC
}
Y=i
bD:ej=Fn36191(m,ei,l1,Y)
a=m.M
if ej==1{goto bE
}
Z=W
bF:ek= *_i32(a,uint32(f)+16)
if ek!=3{n=Z
goto f
}
b6= *_i32(a,uint32(f)+20)
if b6!=0{goto bG
}
aS=Z
bH:b9= *_i32(a,uint32(f)+24)
if b9==0{n=aS
goto f
}
ca=1
em=Fn36191(m,b9,l1,Y)
a=m.M
if em==ca{goto bI
}
cb=aS
bJ:n=cb
goto f
bt:switch bY-4{case 0:case 1:goto bx
default:n=V
goto f
case 3,4:goto bK
}
d8= *_i32(a,uint32(f)+12)
aO=Fn36191(m,d8,l1,i)
a=m.M
d9= *_i32(a,uint32(f)+20)
if d9!=0{n=aO
goto f
}
if aO!=1{n=aO
goto f
}
b2=1
*_i32(a,uint32(f)+40)=b2
cc=b2
goto x
bK:aL=f
bZ=V
bL:b0=1
d7= *_i32(a,uint32(aL)+12)
aM=Fn36191(m,d7,l1,i)
a=m.M
if aM!=b0{goto bM
}
aN=b0
bN:b1= *_i32(a,uint32(aL)+16)
if b1!=0{aL=b1
bZ=aN
goto bL
}
n=aN
goto f
bM:if aM<0{n=aM
goto f
}
aN=bZ
goto bN
by:aP=0
if i==aP{W=aP
X=v
goto m
}
aQ=aP
goto bz
bA:if aR==0{goto y
}
b3=int32(1)<<(uint(aR)%32)
goto bB
bC:Y=b5
goto bD
bE:Z=b5
goto bF
bG:b7=1
el=Fn36191(m,b6,l1,Y)
a=m.M
if el==b7{goto bO
}
b8=Z
bP:aS=b8
goto bH
bO:b8=b7
goto bP
bI:cb=ca
goto bJ
bv:cd=1
goto bw
bQ:if ct==1{goto bR
}
cu=aT
bS:p=cu
goto a
a5:base.Wasm_trap_unreachable()
for{}
z:eH=m.G0
m.G0=eH+32
goto bQ
e:ct=o
goto z
bT:w= *_i32(a,uint32(g)+4)
ew= *_i32(a,uint32(g)+16)
if ew!=0{ab=aa
ac=w
goto n
}
if w&128==0{goto bU
}
aZ=1
bV:if w&64!=0{ab=aZ
ac=w
goto n
}
*_i32(a,uint32(g)+4)=w|8
ex= *_i32(a,uint32(g)+12)
ey=Fn36207(m,ex)
a=m.M
if ey==0{goto A
}
ez= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ez|64
a0= *_i32(a,uint32(g)+20)
if a0<=31{goto bW
}
ck=1
bX:eA= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=ck|eA
A:eB= *_i32(a,uint32(g)+4)
cl=eB& -9
*_i32(a,uint32(g)+4)=cl
ab=aZ
ac=cl
n:cm=1
eC= *_i32(a,uint32(g)+12)
if ac&64!=0{goto bY
}
ad=i
bZ:eD=Fn36191(m,eC,l1,ad)
a=m.M
if eD==1{goto b0
}
ae=ab
b1:eE= *_i32(a,uint32(g)+16)
if eE!=3{o=ae
goto e
}
cn= *_i32(a,uint32(g)+20)
if cn!=0{goto b2
}
a1=ae
b3:cq= *_i32(a,uint32(g)+24)
if cq==0{o=a1
goto e
}
cr=1
eG=Fn36191(m,cq,l1,ad)
a=m.M
if eG==cr{goto b4
}
cs=a1
b5:o=cs
goto e
a7:switch cf-4{case 0:case 1:goto bT
default:o=aa
goto e
case 3,4:goto b6
}
es= *_i32(a,uint32(g)+12)
aX=Fn36191(m,es,l1,i)
a=m.M
et= *_i32(a,uint32(g)+20)
if et!=0{o=aX
goto e
}
if aX!=1{o=aX
goto e
}
cj=1
*_i32(a,uint32(g)+40)=cj
ct=cj
goto z
b6:aU=g
cg=aa
b7:ch=1
er= *_i32(a,uint32(aU)+12)
aV=Fn36191(m,er,l1,i)
a=m.M
if aV!=ch{goto b8
}
aW=ch
b9:ci= *_i32(a,uint32(aU)+16)
if ci!=0{aU=ci
cg=aW
goto b7
}
o=aW
goto e
b8:if aV<0{o=aV
goto e
}
aW=cg
goto b9
bU:aY=0
if i==aY{ab=aY
ac=w
goto n
}
aZ=aY
goto bV
bW:if a0==0{goto A
}
ck=int32(1)<<(uint(a0)%32)
goto bX
bY:ad=cm
goto bZ
b0:ae=cm
goto b1
b2:co=1
eF=Fn36191(m,cn,l1,ad)
a=m.M
if eF==co{goto ca
}
cp=ae
cb:a1=cp
goto b3
ca:cp=co
goto cb
b4:cs=cr
goto b5
bR:cu=1
goto bS
}
func Fn36199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,r,s,b,l,c,t,u,A,v,B,w,C,f,D,g int32
var E,n,F,G,o,x,H,h,i,d,I,J,K,L,j,k int32
var e,N,O,P,p int32
var y,z int64
switch l1-1{case 0:goto g
case 1:goto h
case 2:b=12
goto a
default:}
b=13
a:l= *_i32(a,uint32(l3)+12)
c= *_i32(a,uint32(l3)+16)
if uint32(l)<uint32(c){f=l
goto e
}
if c==0{f=l
goto e
}
t=c<<1
if t<=0{goto i
}
u= -5
A= *_i32(a,uint32(l3))
v=Fn38025(m,A,c*40)
a=m.M
if v==0{p=u
goto f
}
*_i32(a,uint32(l3))=v
B= *_i32(a,uint32(l3)+4)
w=Fn38025(m,B,c<<3)
a=m.M
if w==0{p=u
goto f
}
*_i32(a,uint32(l3)+16)=t
*_i32(a,uint32(l3)+4)=w
C= *_i32(a,uint32(l3)+12)
f=C
e: *_i32(a,uint32(l3)+12)=f+1
D= *_i32(a,uint32(l3))
g=D+f*20
*_i32(a,uint32(l3)+8)=g
*_i32(a,uint32(g)+16)=0
y=0
*_i64(a,uint32(g)+8)=y
*_i64(a,uint32(g))=y
E= *_i32(a,uint32(l3)+4)
n= *_i32(a,uint32(l3)+8)
F= *_i32(a,uint32(l3))
G=base.I32_div_s(n-F,int32(5))
*_i32(a,uint32(E+G))=b
o=l1*l2
x=l0+o
switch b-7{case 0,4,5:goto j
default:case 6:goto k
}
z=0
*_i64(a,uint32(n)+12)=z
*_i64(a,uint32(n)+4)=z
if o==0{goto b
}
P= *_i32(a,uint32(l3)+8)
base.MemoryCopy(m,P+4,l0,o)
b:p=0
f:return p
h:if 3<=uint32(l2-1){goto l
}
s=l2+7
m:b=s
goto a
g:q=1
if 5<=uint32(l2-q){goto n
}
r=l2+q
o:b=r
goto a
n:r=7
goto o
l:s=11
goto m
i:return-11
j:L= *_i32(a,uint32(l3)+68)
j= *_i32(a,uint32(L)+12)
k=x-l0
e=Fn38022(m,j+k)
a=m.M
if e==0{goto c
}
if k!=0{goto p
}
q:if j<=0{goto c
}
if j==0{goto c
}
base.MemoryFill(m,e+k,int32(0),j)
c:if e==0{goto r
}
N= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(N)+8)=l2
O= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(O)+4)=e
goto b
k:H= *_i32(a,uint32(l3)+68)
h= *_i32(a,uint32(H)+12)
i=x-l0
d=Fn38022(m,h+i)
a=m.M
if d==0{goto d
}
if i!=0{goto s
}
t:if h<=0{goto d
}
if h==0{goto d
}
base.MemoryFill(m,d+i,int32(0),h)
d:if d==0{goto u
}
I= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(I)+12)=l1
J= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(J)+8)=l2
K= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(K)+4)=d
goto b
s:base.MemoryCopy(m,d,l0,i)
goto t
u:return-5
p:base.MemoryCopy(m,e,l0,k)
goto q
r:return-5
}
func Fn36510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,z,A,h,i,B,r,O,s,C,t,u,P,D,Q,E int32
var f,j,R,k,l,c,S,T,b,n,v,g,U,F,V,W int32
var X,G,Y,Z,aa,ab,H,d,w,ac,I,o,ad,ae,J,af int32
var x,ag,K,ah,ai,p,aj,ak,al,am,L,an,N,ao,ap,y int32
var aq,e int32
q=0
if l1!=0{goto g
}
z=l0
h:if z!=0{e=q
goto b
}
if l1!=0{goto i
}
A=1
j:if A==0{e=q
goto b
}
if l1!=0{k=l0
l=l1
goto d
}
h=9318228
i=0
Fn37763(m)
a=m.M
B=Fn37989(m,h,61)
a=m.M
if h==B{goto k
}
r=B-h
O=int32(*_u8(a,uint32(r)+uint32(_consts[193])))
if O!=0{f=i
goto c
}
s= *(*int32)(unsafe.Add(a,_consts[194]))
if s==0{f=i
goto c
}
C= *_i32(a,uint32(s))
if C==0{f=i
goto c
}
t=C
u=s+4
l:P=Fn38000(m,h,t,r)
a=m.M
if P==0{goto m
}
n:E= *_i32(a,uint32(u))
if E!=0{t=E
u=u+4
goto l
}
f=i
c:j=f
o:if j==0{goto p
}
R=Fn37997(m,j)
a=m.M
k=j
l=R
d:c=Fn36507(m,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c!=0{goto q
}
r:e=0
b:return e
g:z=q
goto h
i:A=l0
goto j
k:j=0
goto o
s:f=D+1
goto c
m:D=t+r
Q=int32(*_u8(a,uint32(D)))
if Q==61{goto s
}
goto n
p:k=l0
l=0
goto d
a:return 0
q:if k==0{e=c
goto b
}
if l==0{e=c
goto b
}
T=m.G0
b=T-320
m.G0=b
if c==0{goto t
}
n=0
*_u8(a,uint32(b)+293)=uint8(n)
*_u16(a,uint32(b)+36)=uint16(n)
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=k
*_i64(a,uint32(b)+4)=259
*_u8(a,uint32(b)+38)=uint8(n)
*_i32(a,uint32(b)+32)=b+316
v=b+4
g=Fn38022(m,96)
a=m.M
*_i32(a,uint32(v)+4)=g
if g==n{goto u
}
base.MemoryFill(m,g+4,int32(0),int32(92))
*_i32(a,uint32(g))=v
v:U= *_i32(a,uint32(b)+32)
*_i32(a,uint32(U))=0
F= *_i32(a,uint32(b)+28)
V=int32(*_u8(a,uint32(F)))
W=V|8
*_u8(a,uint32(F))=uint8(W)
X= *_i32(a,uint32(b)+28)
G=b+296
Fn36555(m,X,G,1024)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn36526(m,b+4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+316)
Fn36560(m,G)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
H=0
d= *_i32(a,uint32(b+4)+4)
w= *_i32(a,uint32(d)+20)
if w==H{x=H
goto e
}
ac= *_i32(a,uint32(d)+12)
I=w+ac<<2
o= *_i32(a,uint32(I))
if o==0{x=w
goto e
}
*_i32(a,uint32(I))=0
ad= *_i32(a,uint32(o)+20)
if ad!=0{goto w
}
x:Fn38023(m,o)
a=m.M
J= *_i32(a,uint32(d)+20)
af= *_i32(a,uint32(d)+12)
*_i32(a,uint32(J+af<<2))=0
x=J
e:Fn38023(m,x)
a=m.M
*_i32(a,uint32(d)+20)=0
ag= *_i32(a,uint32(d)+60)
Fn38023(m,ag)
a=m.M
Fn38023(m,d)
a=m.M
K= *_i32(a,uint32(b)+28)
ah=int32(*_u8(a,uint32(K)))
ai=ah&247
*_u8(a,uint32(K))=uint8(ai)
p=aa
y:m.G0=b+320
switch p{case 0,15,21,22,23,24,25,32:goto z
default:y=p
}
f:switch y{case 0,15,21,22,23,24,25,32,42:e=c
goto b
default:}
Fn36508(m,c,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto r
t:p=38
goto y
u: *(*int32)(unsafe.Add(a,_consts[22]))=48
*_i32(a,uint32(g))=v
goto v
w:ae= *_i32(a,uint32(o)+4)
Fn38023(m,ae)
a=m.M
goto x
z:aj= *_i32(a,uint32(c)+560)
ak=Fn1794(m,aj)
a=m.M
if ak==0{y=p
goto f
}
al= *_i32(a,uint32(c)+560)
am=Fn1794(m,al)
a=m.M
L= *_i32(a,uint32(c)+560)
if L==0{goto A
}
an= *_i32(a,uint32(L)+4)
N=an
B:ao=Fn36528(m,c,am,N)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y=ao
goto f
A:N=0
goto B
}
func Fn36613(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,b,T,B,c,U,d,e,V,W,X,Y,Z,aa,ab,o int32
var C,ac,ad,f,p,ae,g,h,q,r,D,s,E,F,t,i int32
var j,k,G,H,I,l,n,J,K,u,L,N,O,v,w,af int32
var ag,P,ah,ai,aj,x,Q,R,y,z,ak,A,al,am,an,ao int32
_=ag
S=m.G0
b=S-304
m.G0=b
T=int32(*_u16(a,uint32(l0)+480))
if T==3{goto j
}
ai= *_i32(a,uint32(l0)+312)
aj= *_i32(a,uint32(l0)+308)
x=ai+aj*20
Q= *_i32(a,uint32(x))
if Q==1{goto k
}
R=4
l:y= *_i32(a,uint32(x+R))
z= *_i32(a,uint32(x)+12)
if z!=0{goto m
}
n:A=9408053
o:if Q==1{goto c
}
al=int32(*_u8(a,uint32(l1)))
if al==0{goto c
}
am=Fn37990(m,y,l1)
a=m.M
if am==0{goto c
}
*_i32(a,uint32(b)+40)=A
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=y
Fn36745(m,l0+884,9614101,b+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d:m.G0=b+304
return
j:B=48
c=b+B
U=m.G0
d=U-B
m.G0=d
e=l0+480
if e==0{goto e
}
V=int32(*_u16(a,uint32(e)))
if V!=3{goto e
}
if c==0{goto b
}
if c==0{goto b
}
W=int32(*_u8(a,uint32(e)+2))
if W!=0{goto f
}
X=int32(*_u8(a,uint32(e)+3))
if X==0{goto f
}
*_i32(a,uint32(d)+16)=l0+483
Y=Fn36868(m,c,255,8607217,d+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
o=Y
p:if o<0{goto g
}
if o<255{goto b
}
g:if c!=0{goto q
}
b:P=48
m.G0=d+P
*_i32(a,uint32(b))=b+P
Fn36745(m,l0+884,9614343,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
e:C=0
ac=Fn14056(m,e,C,C,c,255,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto g
}
goto b
f: *_i32(a,uint32(d))=l0+482
aa=Fn36868(m,c,255,8635152,d)
a=m.M
ab=m.ExcPending
if ab==0{o=aa
goto p
}
a:return
q:f=9335120
p=254
if(c^f)&3!=0{goto r
}
ae=int32(*(*uint8)(unsafe.Add(a,_consts[195])))
if ae==0{i=c
j=f
k=p
goto h
}
g=c
h=f
q=p
s:r= *_i32(a,uint32(h))
D= -2139062144
if(16843008-r|r)&D!=D{G=g
H=h
I=q
goto t
}
*_i32(a,uint32(g))=r
s=4
E=g+s
F=h+s
t=q-s
if 3<uint32(t){g=E
h=F
q=t
goto s
}
i=E
j=F
k=t
h:if k==0{v=i
w=j
goto i
}
G=i
H=j
I=k
t:l=G
n=H
J=I
u:K=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(l))=uint8(K)
if K==0{v=l
w=n
goto i
}
u=1
L=l+u
N=n+u
O=J-u
if O!=0{l=L
n=N
J=O
goto u
}
v=L
w=N
i:af=0
*_u8(a,uint32(v))=uint8(af)
ag=Fn37997(m,w)
a=m.M
goto b
r:i=c
j=f
k=p
goto h
k:R=8
goto l
m:ak=int32(*_u8(a,uint32(z)))
if ak!=0{A=z
goto o
}
goto n
c: *_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=y
Fn36745(m,l0+884,9614153,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
goto d
}
func Fn36634(m*base.Module,l0 int32)int32{a:=m.M
var n,Y,Z,aa,ab,B,ac,b,q,ad,r,C,D,h,E,o int32
var i,F,s,f,t,ae,u,G,af,H,I,ag,J,v,K,ah int32
var L,N,ai,aj,O,P,Q,ak,w,x,al,am,an,ao,ap,R int32
var y,d,j,S,T,aq,U,g,ar,V,z,as,W,p,at,au int32
var k,e,av,A,aw,l,X,ax int32
var c,ay,az int64
_=av
n= *_i32(a,uint32(l0)+840)
if n!=0{goto f
}
aa=int32(*_u8(a,uint32(l0)+844))
if aa==0{goto g
}
h:B= *_i32(a,uint32(l0)+896)
if 0<=B{goto i
}
j: *_i32(a,uint32(l0)+896)=0
k:b=Fn38022(m,160)
a=m.M
if b==0{goto l
}
c=0
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+116)=c
q=0
*_i32(a,uint32(b)+96)=q
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+133)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_u8(a,uint32(b)+32)=uint8(q)
*_i64(a,uint32(b)+152)=687194767360
ay= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(b)+100)=ay
az= *_i64(a,uint32(l0)+236)
*_i64(a,uint32(b)+108)=az
ad= *_i32(a,uint32(l0)+744)
*_i32(a,uint32(b)+124)=ad
r= *_i32(a,uint32(l0)+248)
if q<r{goto m
}
n: *_i32(a,uint32(b)+28)=7
an= *_i32(a,uint32(l0)+892)
if an==0{A=9722635
goto d
}
ao= *_i32(a,uint32(l0)+884)
ap= *_i32(a,uint32(l0)+896)
R=ao+ap
y=Fn37997(m,R)
a=m.M
d=y+1
j=0
if b==j{k=j
goto a
}
if d==0{goto o
}
S= *_i32(a,uint32(b)+152)
if uint32(d)<=uint32(S){goto p
}
if 1024<=uint32(d){goto q
}
p=Fn38022(m,2048)
a=m.M
if p==0{k=j
goto a
}
at= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=p
*_i32(a,uint32(p))=at
au= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=au+2048
*_i32(a,uint32(b)+152)=2044-d
*_i32(a,uint32(b)+148)=y+5
k=4+p
a:e=k
b:if e==0{A=9722635
goto d
}
av=Fn37985(m,e,R)
a=m.M
A=e
d: *_i32(a,uint32(b+128))=A
aw= *_i32(a,uint32(l0)+888)
*_i32(a,uint32(l0)+896)=aw
l=b
c:X=0
*_u8(a,uint32(l0)+844)=uint8(X)
ax= *_i32(a,uint32(l0)+848)
*_i32(a,uint32(l0)+848)=X
*_i32(a,uint32(l0)+840)=ax
return l
f:Y= *_i32(a,uint32(n)+28)
if Y!=7{l=n
goto c
}
Z= *_i32(a,uint32(l0)+888)
*_i32(a,uint32(l0)+896)=Z
l=n
goto c
g:Fn36713(m,l0,8953420,0)
a=m.M
ab=m.ExcPending
if ab==0{goto h
}
r:return 0
i:ac= *_i32(a,uint32(l0)+888)
if uint32(B)<uint32(ac){goto k
}
goto j
l:l=27958992
goto c
m:C= *_i32(a,uint32(l0)+244)
D=b+156
h=0
if C==h{w=h
goto e
}
E=r*20
o=Fn38022(m,E)
a=m.M
if o==0{w=h
goto e
}
i=h
F=E
s=h
s:f=i+o
t=C+i
ae= *_i32(a,uint32(t))
*_i32(a,uint32(f))=ae
u=0
*_u8(a,uint32(f+16))=uint8(u)
*_i32(a,uint32(f+12))=u
G=8
af= *_i32(a,uint32(t+G))
*_i32(a,uint32(f+G))=af
H=4
I=t+H
ag= *_i32(a,uint32(I))
J=Fn37993(m,ag)
a=m.M
*_i32(a,uint32(f+H))=J
if J==u{goto t
}
ai= *_i32(a,uint32(I))
aj=Fn37997(m,ai)
a=m.M
O=1
P=aj+F+O
Q=s+O
if r!=Q{i=i+20
F=P
s=Q
goto s
}
ak= *_i32(a,uint32(D))
*_i32(a,uint32(D))=ak+P
w=o
e:x=w
u: *_i32(a,uint32(b)+116)=x
if x==0{goto v
}
am= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(b)+120)=am
goto n
t:if i!=0{goto w
}
x:Fn38023(m,o)
a=m.M
x=0
goto u
w:v=f-16
K=s+1
y:ah= *_i32(a,uint32(v))
Fn38023(m,ah)
a=m.M
L=1
N=K-L
if L<N{v=v-20
K=N
goto y
}
goto x
v:Fn36628(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto r
}
l=27958992
goto c
o:e=b+140
goto b
p: *_i32(a,uint32(b)+152)=S-d
T= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=T+d
aq= *_i32(a,uint32(b)+144)
e=T+aq
goto b
q:if 4294967287<uint32(d){k=j
goto a
}
U=y+9
g=Fn38022(m,U)
a=m.M
if g==0{k=j
goto a
}
ar= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=ar+U
V=g+8
z= *_i32(a,uint32(b)+144)
if z==0{W=0
*_i32(a,uint32(b)+152)=W
*_i32(a,uint32(b)+144)=g
*_i32(a,uint32(g))=W
e=V
goto b
}
as= *_i32(a,uint32(z))
*_i32(a,uint32(g))=as
*_i32(a,uint32(z))=g
e=V
goto b
}
func Fn36726(m*base.Module,l0 int32)int32{a:=m.M
var E,b,h,F,G,H,p,I,J,i,K,L,N,O,q,P int32
var r,k,s,l,f,g,t,u,v,Q,w,R,x,d,S,y int32
var T,z,e,U,A,n,o,V,W,X,Y,Z,aa,ab,ac,B int32
var C,ad,ae,af,ag,ah,ai,j,aj,ak,al,D,c int32
E=m.G0
b=E-16
m.G0=b
h= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+804)=h
F= *_i32(a,uint32(l0)+808)
if h<F{goto j
}
p= -1
k:if p!=0{goto c
}
l:I=Fn36704(m,b+8,4,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto c
}
i= *_i32(a,uint32(b)+8)
if i<=3{goto m
}
q=i-4
P= *_i32(a,uint32(l0)+808)
r= *_i32(a,uint32(l0)+804)
if P-r<q{goto n
}
X=int32(*_u8(a,uint32(b)+15))
switch X-65{case 0:goto o
default:case 13:goto p
case 18:goto q
case 34:goto r
case 35:c=i
goto b
}
*_i32(a,uint32(l0)+260)=1
c= -1
b:m.G0=b+16
return c
c:c=0
goto b
j: *_i32(a,uint32(l0)+804)=h+1
G= *_i32(a,uint32(l0)+792)
H=int32(*_u8(a,uint32(G+h)))
*_u8(a,uint32(b+15))=uint8(H)
p=0
goto k
a:return 0
m:K=int32(*_i8(a,uint32(b)+15))
*_i32(a,uint32(b))=K
*_i32(a,uint32(b)+4)=i
Fn36713(m,l0,9099983,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn36633(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+256)=1
c= -2
goto b
n:k=0
s=q+r
l= *_i32(a,uint32(l0)+796)
if uint32(s)<=uint32(l){n=k
goto d
}
f= *_i32(a,uint32(l0)+800)
g=s-f
t= *_i32(a,uint32(l0)+808)
if f<t{goto s
}
*_i64(a,uint32(l0)+804)=0
t: *_i32(a,uint32(l0)+800)=0
u:if uint32(g)<=uint32(l){n=k
goto d
}
x=l
v:d=x<<1
if 0<d{goto w
}
x:if uint32(d)<uint32(g){goto e
}
if d<=0{goto e
}
S= *_i32(a,uint32(l0)+792)
y=Fn38025(m,S,d)
a=m.M
if y==0{goto e
}
*_i32(a,uint32(l0)+796)=d
*_i32(a,uint32(l0)+792)=y
o=0
h:if o==0{c=k
goto b
}
Fn36633(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+260)=2
Fn36594(m,l0,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+256)=1
c= -2
goto b
d:o=n
goto h
s:if f<=0{goto u
}
u=t-f
if u!=0{goto y
}
z:Q= *_i32(a,uint32(l0)+808)
w= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+808)=Q-w
R= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=R-w
goto t
y:v= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,v,f+v,u)
goto z
w:if uint32(d)<uint32(g){x=d
goto v
}
goto x
e:T= *_i32(a,uint32(l0)+796)
z=T
A:e=z- -8192
if 0<e{goto B
}
C:if uint32(e)<uint32(g){goto f
}
if e<=0{goto f
}
U= *_i32(a,uint32(l0)+792)
A=Fn38025(m,U,e)
a=m.M
if A==0{goto f
}
*_i32(a,uint32(l0)+796)=e
*_i32(a,uint32(l0)+792)=A
o=0
goto h
B:if uint32(e)<uint32(g){z=e
goto A
}
goto C
f:Fn36746(m,l0+884,9743031)
a=m.M
n= -1
goto d
g:af=int32(*_u8(a,uint32(l0)+844))
if af!=1{goto i
}
ag= *_i32(a,uint32(l0)+256)
if ag!=1{goto i
}
c= -2
goto b
p:C=0
ad=Fn36722(m,l0,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{c=C
goto b
}
goto g
r:ac= *_i32(a,uint32(l0)+260)
if ac==6{goto D
}
B=1
E: *_i32(a,uint32(l0)+260)=B
c= -1
goto b
q:aa=Fn36723(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto g
}
goto c
o:Y=Fn36721(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto g
}
goto c
D:B=4
goto E
i:ah= *_i32(a,uint32(l0)+804)
Fn36707(m,l0,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+804)=j
aj= *_i32(a,uint32(l0)+808)
if j<aj{goto F
}
D= -1
G:if D==0{goto l
}
goto c
F: *_i32(a,uint32(l0)+804)=j+1
ak= *_i32(a,uint32(l0)+792)
al=int32(*_u8(a,uint32(ak+j)))
*_u8(a,uint32(b+15))=uint8(al)
D=0
goto G
}
func Fn36867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,b,q,r,z,A,l,s,t,B,C,D,E,g,F int32
var h,c,i,n,G,d,u,v,H,I,o,w,x,J,K,L int32
var N,j,k,y,O,p int32
e=l1
f= *_i32(a,uint32(l2))
if l0==0{c=e
i=f
goto d
}
if f<=0{c=e
i=f
goto d
}
if e==0{y=f
goto e
}
b= *_i32(a,uint32(l3))
q= *_i32(a,uint32(l3)+8)
if q==0{g=b
goto f
}
if uint32(b)<uint32(q){g=b
goto f
}
r= *_i32(a,uint32(l3)+12)
if r==0{goto j
}
A=int32(*_u8(a,uint32(l3)+20))
if A!=0{goto b
}
l= *_i32(a,uint32(l3)+4)
if b==l{goto b
}
s=b-l
t=Fn37951(m,l,1,s,r)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=t+C
if s==t{goto b
}
D=1
*_u8(a,uint32(l3)+20)=uint8(D)
b:E= *_i32(a,uint32(l3)+4)
g=E
f: *_i32(a,uint32(l3))=g+1
*_u8(a,uint32(g))=uint8(e)
k:F= *_i32(a,uint32(l2))
h=F-1
*_i32(a,uint32(l2))=h
if 0<h{y=h
goto e
}
c=0
i=h
d:n=base.B2i32(c!=0)
if n<i{goto l
}
m:if c==0{goto g
}
d= *_i32(a,uint32(l3))
u= *_i32(a,uint32(l3)+8)
if u==0{j=d
goto h
}
if uint32(d)<uint32(u){j=d
goto h
}
v= *_i32(a,uint32(l3)+12)
if v==0{goto n
}
I=int32(*_u8(a,uint32(l3)+20))
if I!=0{goto c
}
o= *_i32(a,uint32(l3)+4)
if d==o{goto c
}
w=d-o
x=Fn37951(m,o,1,w,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=x+K
if x==w{goto c
}
L=1
*_u8(a,uint32(l3)+20)=uint8(L)
c:N= *_i32(a,uint32(l3)+4)
j=N
h: *_i32(a,uint32(l3))=j+1
*_u8(a,uint32(j))=uint8(c)
o:k= *_i32(a,uint32(l2))
if 0<k{goto p
}
if 0<=k{goto g
}
p=k+1
i: *_i32(a,uint32(l2))=p
g:return
e:Fn36866(m,l0,y,l3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p=0
goto i
j:z= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=z+1
goto k
a:return
l:Fn36866(m,32,i-n,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l2))=n
goto m
n:H= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(l3)+16)=H+1
goto o
p:p=k-1
goto i
}
func Fn37083(m*base.Module,l0 int32)int32{a:=m.M
var k,b,l,e,h,n,o,i,p,q,f,r,c,s,t,d int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,j int32
var g int64
k= *(*int32)(unsafe.Add(a,_consts[115]))
b=m.T0[k].(func(*base.Module,int32)int32)(m,232)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if b!=0{goto d
}
d=0
Fn37099(m,d,d,d,9768222,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e:j=0
f:return j
c:y=int32(*(*uint8)(unsafe.Add(a,_consts[196])))
if y!=0{j=b
goto f
}
z=1
*(*uint8)(unsafe.Add(a,_consts[196]))=uint8(z)
Fn37175(m,8508502,8993995,23499)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn37175(m,8508502,8710266,23499)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn37175(m,8508502,8451787,23499)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn37178(m,8835718,8993995,0,23500)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn37178(m,8452211,8710266,23501,23502)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn37178(m,8889968,8518614,23501,23502)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn37178(m,8488463,8451787,23501,23502)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn37178(m,8488463,8772801,23501,23502)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return b
b:Fn37085(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto e
g:v=Fn16143(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!= -1{goto c
}
goto b
a:return 0
d:e=0
base.MemoryFill(m,b+4,e,int32(228))
h= -1
*_i32(a,uint32(b)+120)=h
*_i32(a,uint32(b)+112)=h
*_i32(a,uint32(b))=l0
n=Fn37084(m,e,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+132)= -1
*_i32(a,uint32(b)+116)=n
i=0
*_i32(a,uint32(b)+164)=i
g=0
*_i64(a,uint32(b)+144)=g
*_i32(a,uint32(b)+212)=i
*_i64(a,uint32(b)+200)=1
*_i64(a,uint32(b)+172)=g
*_i64(a,uint32(b)+156)=g
p=Fn15095(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+184)=p
if l0!=0{t= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(b)+208)=t
goto c
}
*_i32(a,uint32(b)+208)=b
f=Fn16179(m,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+220)=f
if f!=0{goto g
}
c=0
Fn37099(m,c,c,c,9767278,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn37263(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,ah,ai,aj,ak,al,am,b,an,ao,H,s,t,I,ap,J int32
var i,K,u,v,L,aq,N,j,O,w,x,P,ar,Q,k,R int32
var y,z,S,as,T,l,U,A,B,V,at,W,n,X,C,D int32
var Y,au,Z,o,aa,E,F,ab,av,ac,p,c,ad,ae,af,G int32
var e,aw,ax,q,ay,az,d,aA,aB,aC,aD,aE,aF,aG,aH int32
var g,r,aI,h,ag float64
f=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto m
}
aj=m.G0
m.G0=aj-32
if l1!=2{goto n
}
g=Fn16147(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+8)
if am!=0{goto d
}
b=Fn16150(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+8)
if ao!=0{goto d
}
if b==0{goto o
}
r=math.Float64frombits(uint64(0x7ff8000000000000))
if base.F64_lt(g,float64(1))!=0{h=r
goto e
}
if base.F64_ne(g,g)!=0{h=r
goto e
}
H=9271603
if b==H{goto p
}
if b==0{goto q
}
s=b
t=H
r:I=int32(*_u8(a,uint32(s)))
ap=int32(*_u8(a,uint32(t)))
if I!=ap{goto s
}
J=1
if I!=0{s=s+J
t=t+J
goto r
}
i=1
f:if i!=0{c=9422046
goto b
}
K=9309678
if b==K{goto t
}
if b==0{goto u
}
u=b
v=K
v:L=int32(*_u8(a,uint32(u)))
aq=int32(*_u8(a,uint32(v)))
if L!=aq{goto w
}
N=1
if L!=0{u=u+N
v=v+N
goto v
}
j=1
g:if j!=0{c=9374907
goto b
}
O=9405094
if b==O{goto x
}
if b==0{goto y
}
w=b
x=O
z:P=int32(*_u8(a,uint32(w)))
ar=int32(*_u8(a,uint32(x)))
if P!=ar{goto A
}
Q=1
if P!=0{w=w+Q
x=x+Q
goto z
}
k=1
h:if k!=0{c=9389976
goto b
}
R=9405190
if b==R{goto B
}
if b==0{goto C
}
y=b
z=R
D:S=int32(*_u8(a,uint32(y)))
as=int32(*_u8(a,uint32(z)))
if S!=as{goto E
}
T=1
if S!=0{y=y+T
z=z+T
goto D
}
l=1
i:if l!=0{c=9387243
goto b
}
U=9430781
if b==U{goto F
}
if b==0{goto G
}
A=b
B=U
H:V=int32(*_u8(a,uint32(A)))
at=int32(*_u8(a,uint32(B)))
if V!=at{goto I
}
W=1
if V!=0{A=A+W
B=B+W
goto H
}
n=1
j:if n!=0{c=9411278
goto b
}
X=9309645
if b==X{goto J
}
if b==0{goto K
}
C=b
D=X
L:Y=int32(*_u8(a,uint32(C)))
au=int32(*_u8(a,uint32(D)))
if Y!=au{goto M
}
Z=1
if Y!=0{C=C+Z
D=D+Z
goto L
}
o=1
k:if o!=0{c=9392690
goto b
}
aa=9404845
if b==aa{goto N
}
if b==0{goto O
}
E=b
F=aa
P:ab=int32(*_u8(a,uint32(E)))
av=int32(*_u8(a,uint32(F)))
if ab!=av{goto Q
}
ac=1
if ab!=0{E=E+ac
F=F+ac
goto P
}
p=1
l:if p==0{h=r
goto e
}
c=9429616
b:if c==0{goto R
}
ad=Fn37997(m,c)
a=m.M
ae=0
if ae<ad{goto S
}
af=ae
T:G=af
U:if base.F64_le(g,base.F64_convert_i32_s(G))!=0{goto V
}
e=G
W:if c==0{d=f
goto c
}
if e<0{d=f
goto c
}
if e<0{d=f
goto c
}
aw=int32(*_u8(a,uint32(c)))
if aw==0{d=f
goto c
}
ax= *(*int32)(unsafe.Add(a,_consts[115]))
q=m.T0[ax].(func(*base.Module,int32)int32)(m,e+1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if q==0{d=f
goto c
}
if e!=0{goto X
}
Y:az=0
*_u8(a,uint32(q+e))=uint8(az)
d=q
c:if d==0{h=r
goto e
}
aI=Fn16149(m,d)
a=m.M
aA= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aA].(func(*base.Module,int32))(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
h=aI
e:aC= *(*int32)(unsafe.Add(a,_consts[7]))
m.T0[aC].(func(*base.Module,int32))(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
ag=h
Z:aE=Fn16173(m,ag)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn16145(m,l0,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d:aH=m.G0
m.G0=aH+32
return
m:base.Wasm_trap_unreachable()
for{}
n:Fn16139(m,l0,12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l0==0{goto d
}
*_i32(a,uint32(l0)+8)=12
goto d
a:return
o:ag=math.Float64frombits(uint64(0x7ff8000000000000))
goto Z
p:i=1
goto f
q:i=0
goto f
s:i=0
goto f
t:j=1
goto g
u:j=0
goto g
w:j=0
goto g
x:k=1
goto h
y:k=0
goto h
A:k=0
goto h
B:l=1
goto i
C:l=0
goto i
E:l=0
goto i
F:n=1
goto j
G:n=0
goto j
I:n=0
goto j
J:o=1
goto k
K:o=0
goto k
M:o=0
goto k
N:p=1
goto l
O:p=0
goto l
Q:p=0
goto l
R:G=0
goto U
S:af=ad
goto T
V:e=base.I32_trunc_sat_f64_s(g)
goto W
X:base.MemoryCopy(m,q,c,e)
goto Y
}
func Fn37762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,J,j,n,o,K,L,b,p,q,h,N,r,O,k,s int32
var P,c,t,u,i,Q,v,R,l int32
var d,S,T,U,V,w,f,x,y,z,A,B,W,X,Y,e int64
var Z,aa,ab,ac,C,g,D,E,F,G,H,ad,ae,af int64
if l0!= -2{goto c
}
d:J=m.G0
j=J-16
m.G0=j
n=Fn14097(m,l1,j+12,28254700,28254704,1)
a=m.M
o= -1
if n==o{goto e
}
K= *(*int32)(unsafe.Add(a,_consts[198]))
L=m.G0
b=L+ -64
m.G0=b
p= -1
q=Fn37751(m,n,(l3^p)&1,K,b)
a=m.M
if q!=0{goto f
}
d=0
*_i64(a,uint32(l2)+24)=d
S= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+16)=S
T= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=T
U= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=U
*_i64(a,uint32(l2)+32)=d
*_i64(a,uint32(l2)+40)=d
*_i64(a,uint32(l2)+56)=d
V= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l2)+48)=V
*_i64(a,uint32(l2)+64)=d
h=0
*_i32(a,uint32(l2)+100)=h
*_i32(a,uint32(l2)+84)=h
w= *_i64(a,uint32(b)+56)
f=1000000000
x=base.I64_div_u_s(w,f)
*_i64(a,uint32(l2)+104)=x
y= *_i64(a,uint32(b)+48)
z=base.I64_div_u_s(y,f)
*_i64(a,uint32(l2)+88)=z
A= *_i64(a,uint32(b)+40)
B=base.I64_div_u_s(A,f)
*_i64(a,uint32(l2)+72)=B
W=A-B*f
*_u32(a,uint32(l2)+80)=uint32(W)
X=y-z*f
*_u32(a,uint32(l2)+96)=uint32(X)
Y=w-x*f
*_u32(a,uint32(l2)+112)=uint32(Y)
*_i32(a,uint32(l2)+140)=h
*_i64(a,uint32(l2)+132)=d
*_i64(a,uint32(l2)+124)=d
*_i64(a,uint32(l2)+116)=d
N=int32(*_u8(a,uint32(b)+16))
r=(N-2)&255
if 5<uint32(r){k=h
goto a
}
O=int32(*_u16(a,uint32(r<<1)+uint32(_consts[197])))
*_i32(a,uint32(l2+24))=O
k=h
a:m.G0=b- -64
s=k
g:m.G0=j+16
return s
h:P=m.G0
c=P+ -64
m.G0=c
t= -1
u=Fn37751(m,l0,(l3^t)&1,l1,c)
a=m.M
if u!=0{goto i
}
e=0
*_i64(a,uint32(l2)+24)=e
Z= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l2)+16)=Z
aa= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l2)+8)=aa
ab= *_i64(a,uint32(c))
*_i64(a,uint32(l2))=ab
*_i64(a,uint32(l2)+32)=e
*_i64(a,uint32(l2)+40)=e
*_i64(a,uint32(l2)+56)=e
ac= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l2)+48)=ac
*_i64(a,uint32(l2)+64)=e
i=0
*_i32(a,uint32(l2)+100)=i
*_i32(a,uint32(l2)+84)=i
C= *_i64(a,uint32(c)+56)
g=1000000000
D=base.I64_div_u_s(C,g)
*_i64(a,uint32(l2)+104)=D
E= *_i64(a,uint32(c)+48)
F=base.I64_div_u_s(E,g)
*_i64(a,uint32(l2)+88)=F
G= *_i64(a,uint32(c)+40)
H=base.I64_div_u_s(G,g)
*_i64(a,uint32(l2)+72)=H
ad=G-H*g
*_u32(a,uint32(l2)+80)=uint32(ad)
ae=E-F*g
*_u32(a,uint32(l2)+96)=uint32(ae)
af=C-D*g
*_u32(a,uint32(l2)+112)=uint32(af)
*_i32(a,uint32(l2)+140)=i
*_i64(a,uint32(l2)+132)=e
*_i64(a,uint32(l2)+124)=e
*_i64(a,uint32(l2)+116)=e
Q=int32(*_u8(a,uint32(c)+16))
v=(Q-2)&255
if 5<uint32(v){l=i
goto b
}
R=int32(*_u16(a,uint32(v<<1)+uint32(_consts[197])))
*_i32(a,uint32(l2+24))=R
l=i
b:m.G0=c- -64
return l
c:I=int32(*_u8(a,uint32(l1)))
if I!=47{goto h
}
goto d
e: *(*int32)(unsafe.Add(a,_consts[22]))=44
s=o
goto g
f: *(*int32)(unsafe.Add(a,_consts[22]))=q
k=p
goto a
i: *(*int32)(unsafe.Add(a,_consts[22]))=u
l=t
goto b
}
func Fn37780(m*base.Module){a:=m.M
var x,c,y,z,f,A,n,B,C,o,g,D,E,F,d,G int32
var p,q,h,r,s,i,e,H,t,b,I,u,J,k,j,K int32
var v,l int32
var w int64
x=m.G0
c=x-16
m.G0=c
y=int32(*(*uint8)(unsafe.Add(a,_consts[199])))
if y&1!=0{goto a
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[199])))
if z&1!=0{goto a
}
f=3
h:A=m.Wasi_snapshot_preview1.Fd_prestat_get(m,f,c+8)
a=m.M
n=A&65535
if n!=0{goto i
}
C=int32(*_u8(a,uint32(c)+8))
if C==0{goto j
}
k:f=f+1
goto h
a:m.G0=c+16
return
d:Fn37753(m,70)
a=m.M
base.Wasm_trap_unreachable()
for{}
l:Fn37753(m,71)
a=m.M
base.Wasm_trap_unreachable()
for{}
e:goto l
i:if n!=8{goto e
}
B=1
*(*uint8)(unsafe.Add(a,_consts[199]))=uint8(B)
goto a
j:o= *_i32(a,uint32(c)+12)
g=Fn38022(m,o+1)
a=m.M
if g==0{goto d
}
D=m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m,f,g,o)
a=m.M
if D&65535!=0{goto e
}
E= *_i32(a,uint32(c)+12)
F=0
*_u8(a,uint32(g+E))=uint8(F)
d= *(*int32)(unsafe.Add(a,_consts[200]))
G= *(*int32)(unsafe.Add(a,_consts[201]))
if d==G{goto m
}
n:b=g
b:I=int32(*_u8(a,uint32(b)))
switch I-46{case 0:goto o
case 1:goto p
default:}
q:J=Fn37997(m,b)
a=m.M
k=J+1
j=Fn38022(m,k)
a=m.M
if j==0{goto f
}
if k==0{goto f
}
base.MemoryCopy(m,j,b,k)
f:if j==0{l= -1
goto g
}
*(*int32)(unsafe.Add(a,_consts[200]))=d+1
K= *(*int32)(unsafe.Add(a,_consts[202]))
v=K+d<<3
*_i32(a,uint32(v)+4)=f
*_i32(a,uint32(v))=j
l=0
g:Fn38023(m,g)
a=m.M
if l!=0{goto d
}
goto k
m:p= *(*int32)(unsafe.Add(a,_consts[202]))
q=8
if d!=0{goto r
}
h=4
s:w=base.I64_extend_i32_u(q)*base.I64_extend_i32_u(h)
r=base.I32_wrap_i64(w)
if uint32(q|h)<65536{i=r
goto t
}
if base.I32_wrap_i64(int64(uint64(w)>>32))!=0{goto u
}
s=r
v:i=s
t:e=Fn38022(m,i)
a=m.M
if e==0{goto c
}
H=int32(*_u8(a,uint32(e-4)))
if H&3==0{goto c
}
if i==0{goto c
}
base.MemoryFill(m,e,int32(0),i)
c:if e==0{l= -1
goto g
}
t=d<<3
if t!=0{goto w
}
x: *(*int32)(unsafe.Add(a,_consts[201]))=h
*(*int32)(unsafe.Add(a,_consts[202]))=e
Fn38023(m,p)
a=m.M
goto n
r:h=d<<1
goto s
u:s= -1
goto v
w:base.MemoryCopy(m,e,p,t)
goto x
o:u=int32(*_u8(a,uint32(b)+1))
if u==0{b=b+1
goto b
}
if u!=47{goto q
}
b=b+2
goto b
p:b=b+1
goto b
}
func Fn37927(m*base.Module){a:=m.M
var aL,aM,aN,R,f,aO,aP,aQ,aR,E,b,F,S,w,T,U int32
var o,V,G,W,j,aS,p,X,aT,aU,aV,aW,Y,aX,aY,aZ int32
var x,Z,a0,a1,aa,a2,a3,a4,ab,ac,a5,a6,ad,g,a7,a8 int32
var a9,ba,H,c,I,ae,y,af,ag,q,ah,J,ai,k,bb,r int32
var aj,bc,bd,be,bf,ak,bg,bh,bi,z,al,bj,bk,am,bl,bm int32
var bn,an,ao,bo,bp,h,bq,br,bs,bt,K,d,L,ap,A,aq int32
var ar,s,as,N,at,l,bu,t,au,bv,bw,bx,by,av,bz,bA int32
var bB,B,aw,bC,bD,ax,bE,bF,bG,ay,az,bH,bI,i,bJ,bK int32
var bL,bM,O,e,P,aA,C,aB,aC,u,aD,Q,aE,n,bN,v int32
var aF,bO,bP,bQ,bR,aG,bS,bT,bU,D,aH,bV,bW,aI,bX,bY int32
var bZ,aJ,aK,b0,b1,b2 int32
var b3,b4,b5,b6 int64
_,_,_,_,_,_,_,_,_,_,_,_=aY,a3,bh,bm,bA,bF,bT,bY,b3,b4,b5,b6
aL=m.G0
aM=m.G4
if aL-aM<65536{goto n
}
aN=m.G0
m.G0=aN-32
R= *(*int32)(unsafe.Add(a,_consts[203]))
if R!=0{goto o
}
p:g= *(*int32)(unsafe.Add(a,_consts[204]))
if g==0{goto j
}
a7= *_i32(a,uint32(g)+68)
if 0<=a7{goto q
}
r:bj= *_i32(a,uint32(g)+20)
bk= *_i32(a,uint32(g)+24)
if bj!=bk{goto s
}
t:an= *_i32(a,uint32(g)+4)
ao= *_i32(a,uint32(g)+8)
if an==ao{goto j
}
bo= *_i32(a,uint32(g)+36)
b4=m.T0[bo].(func(*base.Module,int32,int64,int32)int64)(m,g,base.I64_extend_i32_s(an-ao),1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
j:h= *(*int32)(unsafe.Add(a,_consts[205]))
if h==0{goto k
}
bq= *_i32(a,uint32(h)+68)
if 0<=bq{goto u
}
v:bC= *_i32(a,uint32(h)+20)
bD= *_i32(a,uint32(h)+24)
if bC!=bD{goto w
}
x:ay= *_i32(a,uint32(h)+4)
az= *_i32(a,uint32(h)+8)
if ay==az{goto k
}
bH= *_i32(a,uint32(h)+36)
b5=m.T0[bH].(func(*base.Module,int32,int64,int32)int64)(m,h,base.I64_extend_i32_s(ay-az),1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k:i= *(*int32)(unsafe.Add(a,_consts[206]))
if i==0{goto l
}
bJ= *_i32(a,uint32(i)+68)
if 0<=bJ{goto y
}
z:bV= *_i32(a,uint32(i)+20)
bW= *_i32(a,uint32(i)+24)
if bV!=bW{goto A
}
m:aJ= *_i32(a,uint32(i)+4)
aK= *_i32(a,uint32(i)+8)
if aJ==aK{goto l
}
b0= *_i32(a,uint32(i)+36)
b6=m.T0[b0].(func(*base.Module,int32,int64,int32)int64)(m,i,base.I64_extend_i32_s(aJ-aK),1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
l:b2=m.G0
m.G0=b2+32
return
n:base.Wasm_trap_unreachable()
for{}
o:f=R
B:aO= *_i32(a,uint32(f)+68)
if 0<=aO{goto C
}
D:a0= *_i32(a,uint32(f)+20)
a1= *_i32(a,uint32(f)+24)
if a0!=a1{goto E
}
F:ab= *_i32(a,uint32(f)+4)
ac= *_i32(a,uint32(f)+8)
if ab!=ac{goto G
}
H:ad= *_i32(a,uint32(f)+52)
if ad!=0{f=ad
goto B
}
goto p
C:aP= *_i32(a,uint32(f)+68)
aQ=28255056
aR= *(*int32)(unsafe.Add(a,_consts[207]))
if aR!=aQ{goto I
}
J:E= *(*int32)(unsafe.Add(a,_consts[208]))
if aP&-1073741825==E{goto f
}
b=f+68
F= *_i32(a,uint32(b))
if F!=0{goto K
}
S=E
L: *_i32(a,uint32(b))=S
if F==0{goto f
}
w= *_i32(a,uint32(b))
T=E|1073741824
if w!=0{goto M
}
U=T
N: *_i32(a,uint32(b))=U
if w==0{goto f
}
o=w
O:if o&1073741824==0{goto P
}
j=o
Q:aS=m.G0
p=aS-16
m.G0=p
X= -100
R:aT= *_i32(a,uint32(b))
if aT!=j{goto b
}
*_i32(a,uint32(p)+12)=0
aU= *_i32(a,uint32(b))
if aU!=j{goto b
}
*_i32(a,uint32(p)+12)=0
aV= *_i32(a,uint32(b))
if aV!=j{goto b
}
*_i32(a,uint32(p)+12)=0
aW= *_i32(a,uint32(b))
if aW!=j{goto b
}
*_i32(a,uint32(p)+12)=0
Y=X+4
if Y!=0{X=Y
goto R
}
aX= *_i32(a,uint32(b))
if aX!=j{goto b
}
S:aY=Fn38010(m,b,j,0)
a=m.M
aZ= *_i32(a,uint32(b))
if aZ==j{goto S
}
b:m.G0=p+16
T:x= *_i32(a,uint32(b))
if x!=0{goto U
}
Z=T
V: *_i32(a,uint32(b))=Z
if x!=0{o=x
goto O
}
f:goto D
I:Fn37797(m)
a=m.M
goto J
K:S=F
goto L
M:U=w
goto N
P:V=o|1073741824
G= *_i32(a,uint32(b))
if o==G{goto W
}
W=G
X: *_i32(a,uint32(b))=W
if o!=G{goto T
}
j=V
goto Q
W:W=V
goto X
U:Z=x
goto V
E:aa=0
a2= *_i32(a,uint32(f)+32)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,f,aa,aa)
a=m.M
a4=m.ExcPending
if a4==0{goto F
}
a:return
G:a5= *_i32(a,uint32(f)+36)
b3=m.T0[a5].(func(*base.Module,int32,int64,int32)int64)(m,f,base.I64_extend_i32_s(ab-ac),1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto H
q:a8= *_i32(a,uint32(g)+68)
a9=28255056
ba= *(*int32)(unsafe.Add(a,_consts[207]))
if ba!=a9{goto Y
}
Z:H= *(*int32)(unsafe.Add(a,_consts[208]))
if a8&-1073741825==H{goto g
}
c=g+68
I= *_i32(a,uint32(c))
if I!=0{goto aa
}
ae=H
ab: *_i32(a,uint32(c))=ae
if I==0{goto g
}
y= *_i32(a,uint32(c))
af=H|1073741824
if y!=0{goto ac
}
ag=af
ad: *_i32(a,uint32(c))=ag
if y==0{goto g
}
q=y
ae:if q&1073741824==0{goto af
}
k=q
ag:bb=m.G0
r=bb-16
m.G0=r
aj= -100
ah:bc= *_i32(a,uint32(c))
if bc!=k{goto c
}
*_i32(a,uint32(r)+12)=0
bd= *_i32(a,uint32(c))
if bd!=k{goto c
}
*_i32(a,uint32(r)+12)=0
be= *_i32(a,uint32(c))
if be!=k{goto c
}
*_i32(a,uint32(r)+12)=0
bf= *_i32(a,uint32(c))
if bf!=k{goto c
}
*_i32(a,uint32(r)+12)=0
ak=aj+4
if ak!=0{aj=ak
goto ah
}
bg= *_i32(a,uint32(c))
if bg!=k{goto c
}
ai:bh=Fn38010(m,c,k,0)
a=m.M
bi= *_i32(a,uint32(c))
if bi==k{goto ai
}
c:m.G0=r+16
aj:z= *_i32(a,uint32(c))
if z!=0{goto ak
}
al=af
al: *_i32(a,uint32(c))=al
if z!=0{q=z
goto ae
}
g:goto r
Y:Fn37797(m)
a=m.M
goto Z
aa:ae=I
goto ab
ac:ag=y
goto ad
af:ah=q|1073741824
J= *_i32(a,uint32(c))
if q==J{goto am
}
ai=J
an: *_i32(a,uint32(c))=ai
if q!=J{goto aj
}
k=ah
goto ag
am:ai=ah
goto an
ak:al=z
goto al
s:am=0
bl= *_i32(a,uint32(g)+32)
bm=m.T0[bl].(func(*base.Module,int32,int32,int32)int32)(m,g,am,am)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto t
u:br= *_i32(a,uint32(h)+68)
bs=28255056
bt= *(*int32)(unsafe.Add(a,_consts[207]))
if bt!=bs{goto ao
}
ap:K= *(*int32)(unsafe.Add(a,_consts[208]))
if br&-1073741825==K{goto h
}
d=h+68
L= *_i32(a,uint32(d))
if L!=0{goto aq
}
ap=K
ar: *_i32(a,uint32(d))=ap
if L==0{goto h
}
A= *_i32(a,uint32(d))
aq=K|1073741824
if A!=0{goto as
}
ar=aq
at: *_i32(a,uint32(d))=ar
if A==0{goto h
}
s=A
au:if s&1073741824==0{goto av
}
l=s
aw:bu=m.G0
t=bu-16
m.G0=t
au= -100
ax:bv= *_i32(a,uint32(d))
if bv!=l{goto d
}
*_i32(a,uint32(t)+12)=0
bw= *_i32(a,uint32(d))
if bw!=l{goto d
}
*_i32(a,uint32(t)+12)=0
bx= *_i32(a,uint32(d))
if bx!=l{goto d
}
*_i32(a,uint32(t)+12)=0
by= *_i32(a,uint32(d))
if by!=l{goto d
}
*_i32(a,uint32(t)+12)=0
av=au+4
if av!=0{au=av
goto ax
}
bz= *_i32(a,uint32(d))
if bz!=l{goto d
}
ay:bA=Fn38010(m,d,l,0)
a=m.M
bB= *_i32(a,uint32(d))
if bB==l{goto ay
}
d:m.G0=t+16
az:B= *_i32(a,uint32(d))
if B!=0{goto aA
}
aw=aq
aB: *_i32(a,uint32(d))=aw
if B!=0{s=B
goto au
}
h:goto v
ao:Fn37797(m)
a=m.M
goto ap
aq:ap=L
goto ar
as:ar=A
goto at
av:as=s|1073741824
N= *_i32(a,uint32(d))
if s==N{goto aC
}
at=N
aD: *_i32(a,uint32(d))=at
if s!=N{goto az
}
l=as
goto aw
aC:at=as
goto aD
aA:aw=B
goto aB
w:ax=0
bE= *_i32(a,uint32(h)+32)
bF=m.T0[bE].(func(*base.Module,int32,int32,int32)int32)(m,h,ax,ax)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto x
y:bK= *_i32(a,uint32(i)+68)
bL=28255056
bM= *(*int32)(unsafe.Add(a,_consts[207]))
if bM!=bL{goto aE
}
aF:O= *(*int32)(unsafe.Add(a,_consts[208]))
if bK&-1073741825==O{goto i
}
e=i+68
P= *_i32(a,uint32(e))
if P!=0{goto aG
}
aA=O
aH: *_i32(a,uint32(e))=aA
if P==0{goto i
}
C= *_i32(a,uint32(e))
aB=O|1073741824
if C!=0{goto aI
}
aC=aB
aJ: *_i32(a,uint32(e))=aC
if C==0{goto i
}
u=C
aK:if u&1073741824==0{goto aL
}
n=u
aM:bN=m.G0
v=bN-16
m.G0=v
aF= -100
aN:bO= *_i32(a,uint32(e))
if bO!=n{goto e
}
*_i32(a,uint32(v)+12)=0
bP= *_i32(a,uint32(e))
if bP!=n{goto e
}
*_i32(a,uint32(v)+12)=0
bQ= *_i32(a,uint32(e))
if bQ!=n{goto e
}
*_i32(a,uint32(v)+12)=0
bR= *_i32(a,uint32(e))
if bR!=n{goto e
}
*_i32(a,uint32(v)+12)=0
aG=aF+4
if aG!=0{aF=aG
goto aN
}
bS= *_i32(a,uint32(e))
if bS!=n{goto e
}
aO:bT=Fn38010(m,e,n,0)
a=m.M
bU= *_i32(a,uint32(e))
if bU==n{goto aO
}
e:m.G0=v+16
aP:D= *_i32(a,uint32(e))
if D!=0{goto aQ
}
aH=aB
aR: *_i32(a,uint32(e))=aH
if D!=0{u=D
goto aK
}
i:goto z
aE:Fn37797(m)
a=m.M
goto aF
aG:aA=P
goto aH
aI:aC=C
goto aJ
aL:aD=u|1073741824
Q= *_i32(a,uint32(e))
if u==Q{goto aS
}
aE=Q
aT: *_i32(a,uint32(e))=aE
if u!=Q{goto aP
}
n=aD
goto aM
aS:aE=aD
goto aT
aQ:aH=D
goto aR
A:aI=0
bX= *_i32(a,uint32(i)+32)
bY=m.T0[bX].(func(*base.Module,int32,int32,int32)int32)(m,i,aI,aI)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto m
goto m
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
