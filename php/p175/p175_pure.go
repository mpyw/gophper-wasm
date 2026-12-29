//go:build !arm64 && !amd64

package p175
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p174"
"unsafe"
)
func Fn520(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,H,b,I,J,K,s,L,N,O,r,P,Q,t,R,S int32
var T,U,j,V,u,W,v,w,X,e,x,Y,k,Z,aa,y int32
var ab,l,ac,z,ad,n,o,ae,af,ag,A,f,ah,ai,h,aj int32
var ak,al,am,an,i,ao,B,ap,C,aq,D,E,ar,g,F,as int32
var p,at,au,G,av,q,aw,ax,ay,az int32
var d int64
_=ax
c=0
H=m.G0
b=H-112
m.G0=b
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+28)=c
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+40
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+36
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+28
J=Fn11538(m,I,9602846,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto b
}
*_i32(a,uint32(l1)+8)=2
s= *_i32(a,uint32(b)+28)
if s<0{goto f
}
N= *_i32(a,uint32(b)+44)
O= *_i32(a,uint32(b)+32)
r=Fn577(m,N,0,O,s,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r==0{goto g
}
*_i32(a,uint32(b)+104)=0
d=0
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
S= *_i32(a,uint32(b)+40)
T=Fn564(m,b+48,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{q=c
goto c
}
j=Fn17197(m,24127388)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j==0{goto h
}
l= *_i32(a,uint32(b)+32)
if l==0{n=l
o=c
goto d
}
ac= *_i32(a,uint32(b)+92)
if ac==0{n=l
o=c
goto d
}
z= *_i32(a,uint32(b)+104)
if z!=0{n=l
o=z
goto d
}
ad= *_i32(a,uint32(b)+32)
n=ad
o=24170696
d:ae= *_i32(a,uint32(b)+28)
af=Fn19138(m,j,r,o,n,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto i
}
C=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if C==0{goto e
}
D= *(*int32)(unsafe.Add(a,_consts[0]))
if D==0{goto j
}
g=D
k:F=C
l:as= *_i32(a,uint32(g)+64)
p=base.I32_rem_s(as+1,int32(16))
*_i32(a,uint32(g)+64)=p
at= *_i32(a,uint32(g)+68)
if at==p{goto m
}
n: *_i32(a,uint32(g+p<<2))=F
G=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if G!=0{F=G
goto l
}
e:q=j
c:Fn18570(m,r)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn17198(m,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn565(m,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=b+112
return
a:return
f:Fn11511(m,3,8841503,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
g:Q= *(*int32)(unsafe.Add(a,_consts[1]))
if Q==0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
o:t=0
Fn10898(m,t,2,9425958,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto p
h:u=Fn17917(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if u==0{q=c
goto c
}
v= *(*int32)(unsafe.Add(a,_consts[0]))
if v==0{goto q
}
e=v
r:x=u
s:Y= *_i32(a,uint32(e)+64)
k=base.I32_rem_s(Y+1,int32(16))
*_i32(a,uint32(e)+64)=k
Z= *_i32(a,uint32(e)+68)
if Z==k{goto t
}
u: *_i32(a,uint32(e+k<<2))=x
y=Fn17917(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if y!=0{x=y
goto s
}
q=c
goto c
q:w=Fn11492(m,1,72)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=w
e=w
goto r
t:aa=base.I32_rem_s(base.I32_extend8_s(k+1),int32(16))
*_i32(a,uint32(e)+68)=aa
goto u
i:A=3
*_i32(a,uint32(l1)+8)=A
f=Fn17205(m,j,A,0,b+24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+36)
h= *_i32(a,uint32(ai))
aj= *_i32(a,uint32(h)+24)
if aj!=0{goto v
}
Fn13804(m,h+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+24)
i=Fn11462(m,(f+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(i)+16)=f
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if f!=0{goto w
}
x:ap=0
*_u8(a,uint32(f+B))=uint8(ap)
*_i32(a,uint32(h)+16)=262
*_i32(a,uint32(h)+8)=i
goto e
v:ak= *_i32(a,uint32(b)+24)
Fn11621(m,h,ak,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
w:base.MemoryCopy(m,B,an,f)
goto x
j:E=Fn11492(m,1,72)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=E
g=E
goto k
m:au=base.I32_rem_s(base.I32_extend8_s(p+1),int32(16))
*_i32(a,uint32(g)+68)=au
goto n
}
func Fn730(m*base.Module,l0 int32){a:=m.M
var q,r,s,t,k,n,l,u,d,v,e,w,x,b,y,z int32
var A,h,B,g,f,C,D,c,E,F,G,H,I,i,J,K int32
var L,j,N,O,P,o,Q,R int32
var p,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int64
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int64
q=m.G0
r=m.G4
if q-r<65536{goto e
}
s=m.G0
m.G0=s-32
Fn13253(m,l0,0,337,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=0
*_i32(a,uint32(l0)+104)=k
*_i32(a,uint32(l0)+88)=k
p=0
*_i64(a,uint32(l0)+56)=p
*_i64(a,uint32(l0)+64)=p
*_i32(a,uint32(l0)+72)=k
n= *(*int32)(unsafe.Add(a,_consts[2]))
if n==k{goto f
}
d=n
g:v= *(*int32)(unsafe.Add(a,_consts[3]))
if v==0{goto h
}
i:B= *(*int32)(unsafe.Add(a,_consts[4]))
if B==0{goto j
}
K= *(*int32)(unsafe.Add(a,_consts[5]))
if K!=0{goto b
}
k:L= *(*int32)(unsafe.Add(a,_consts[2]))
j=Fn664(m,312,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if j!=0{goto l
}
m: *(*int32)(unsafe.Add(a,_consts[5]))=j
b:o=1
Fn13253(m,27969048,o,340,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=m.G0
m.G0=R+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:l=Fn667(m,338,339)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=l
if l==0{goto b
}
d=l
goto g
h:if d==0{goto n
}
w= *_i32(a,uint32(d)+8)
x= *_i32(a,uint32(d))
b=m.T0[x].(func(*base.Module,int32,int32)int32)(m,48,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b!=0{goto o
}
h=0
c: *(*int32)(unsafe.Add(a,_consts[3]))=h
if h==0{goto b
}
goto i
o:z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=z
Y= *_i64(a,uint32(d))
*_i64(a,uint32(b))=Y
Z= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(b)+16)=Z
aa= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(b)+24)=aa
ab= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(b)+32)=ab
ac= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(b)+40)=ac
ad= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(b)+8)=ad
ae= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(b))=ae
af= *_i64(a,uint32(d))
*_i64(a,uint32(b))=af
A= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=A
h=b
goto c
p:S= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(e)+40)=S
T= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(e)+32)=T
U= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(e)+24)=U
V= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(e)+16)=V
W= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(e)+8)=W
X= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(e))=X
h=e
goto c
n:e=Fn38022(m,48)
a=m.M
if e!=0{goto p
}
h=0
goto c
j:g= *(*int32)(unsafe.Add(a,_consts[2]))
if g==0{goto q
}
C= *_i32(a,uint32(g)+8)
D= *_i32(a,uint32(g))
c=m.T0[D].(func(*base.Module,int32,int32)int32)(m,44,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{goto r
}
i=0
d: *(*int32)(unsafe.Add(a,_consts[4]))=i
if i==0{goto b
}
J= *(*int32)(unsafe.Add(a,_consts[5]))
if J==0{goto k
}
goto b
r:G= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=G
al= *_i64(a,uint32(g))
*_i64(a,uint32(c))=al
am= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(c)+16)=am
an= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(c)+24)=an
ao= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(c)+32)=ao
H= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(c)+40)=H
ap= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(c)+8)=ap
aq= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(c))=aq
ar= *_i64(a,uint32(g))
*_i64(a,uint32(c))=ar
I= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=I
i=c
goto d
s:F= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(f)+40)=F
ag= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(f)+32)=ag
ah= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(f)+24)=ah
ai= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(f)+16)=ai
aj= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(f)+8)=aj
ak= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(f))=ak
i=f
goto d
q:f=Fn38022(m,44)
a=m.M
if f!=0{goto s
}
i=0
goto d
l:O=0
*_u8(a,uint32(j)+49)=uint8(O)
P=32
*_u16(a,uint32(j)+50)=uint16(P)
*_i64(a,uint32(j)+24)=0
goto m
}
func Fn1022(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,ah,b,v,w,ai,d,x,l,f,g,aj,y,ak,n,o int32
var z,A,B,h,C,i,D,al,am,E,F,G,H,an,ao,ap int32
var aq,I,J,ar,K,L,as,at,au,N,c,av,aw,e,O,p int32
var P,Q,R,ax,ay,j,S,q,az,T,aA,aB,U,aC,aD,aE int32
var aF,aG,V,aH,aI,aJ,W,X,Y,Z,aa,ab,aK,aL,ac,ad int32
var ae,aM,aN,r,s,t,u,aO int32
var af,aP,aQ,aR,ag int64
k=0
af=0
ah=m.G0
b=ah-80
m.G0=b
*_i32(a,uint32(b)+72)=k
*_i64(a,uint32(b)+64)=af
*_i64(a,uint32(b)+56)=af
v= *_i32(a,uint32(l0)+28)
if uint32(v-3)<=4294967293{goto k
}
d=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==8{goto l
}
E=x
m:F=E&255
if F!=6{goto n
}
aw= *_i32(a,uint32(d))
*_i32(a,uint32(b)+72)=aw
o:e=0
c:O=1
if v==O{j=O
goto d
}
p=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P!=4{goto p
}
aQ= *_i64(a,uint32(p))
*_i64(a,uint32(b)+56)=aQ
j=0
d:S=0
*_i32(a,uint32(b)+52)=S
q= *_i32(a,uint32(b)+72)
aR= *_i64(a,uint32(b)+64)
*_i32(a,uint32(b)+76)=S
if e!=0{goto q
}
if q==0{goto r
}
U=q+20
aC= *_i32(a,uint32(q)+16)
aD=Fn1060(m,b+52,U,U+aC,0,b+76,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD==0{goto s
}
aG= *_i32(a,uint32(b)+76)
V=aG
t:if 0<=V{goto h
}
*_i32(a,uint32(b)+16)=2147483647
Fn11511(m,1,9102204,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
i:if e!=0{goto e
}
Fn1045(m,b+52)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
e:m.G0=b+80
return
f:Fn11503(m,u,s,0,t,r)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto e
k:w=1
Fn11502(m,w,2)
a=m.M
ai=m.ExcPending
if ai==0{r=k
s=k
t=0
u=w
goto f
}
b:return
l:l= *_i32(a,uint32(d))
f= *(*int32)(unsafe.Add(a,_consts[18]))
if f==0{e=l
goto c
}
g= *_i32(a,uint32(l)+16)
if g==f{e=l
goto c
}
aj=int32(*_u8(a,uint32(f)+16))
if aj&1!=0{goto u
}
B=g
v:h= *_i32(a,uint32(B)+8)
C=base.B2i32(h==f)
if h==f{i=C
goto g
}
if h!=0{B=h
goto v
}
i=C
g:D=i
w:if D!=0{goto x
}
am=int32(*_u8(a,uint32(l0)+56))
E=am
goto m
u:y= *_i32(a,uint32(g)+312)
if y==0{goto y
}
ak= *_i32(a,uint32(g)+328)
n=ak
o=y-1
z:z= *_i32(a,uint32(n))
A=base.B2i32(z==f)
if z==f{i=A
goto g
}
if o!=0{n=n+4
o=o-1
goto z
}
i=A
goto g
y:D=0
goto w
x:al= *_i32(a,uint32(d))
e=al
goto c
n:if F==4{goto A
}
H=1
an=Fn11533(m,d,b+72,b- -64,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an!=0{goto o
}
ap= *(*int32)(unsafe.Add(a,_consts[18]))
aq= *_i32(a,uint32(ap)+4)
I=int32(*_u8(a,uint32(d)+8))
if I==10{goto B
}
K=d
L=I
C:switch L&255-2{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
case 7:goto K
case 8,9,13,15:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 14:goto P
case 16:goto Q
case 17:goto R
default:N=8793884
}
S:c=N
a: *_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=aq
Fn11510(m,1,8757232,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
r=d
s=1
t=0
u=H
goto f
A:G=0
*_i32(a,uint32(b)+72)=G
aP= *_i64(a,uint32(d))
*_i64(a,uint32(b)+64)=aP
e=G
goto c
Q:N=8787396
goto S
E:c=8879606
goto a
D:c=8905609
goto a
L:base.Wasm_trap_unreachable()
for{}
R:c=8524527
goto a
P:c=9023364
goto a
O:c=9017202
goto a
I:c=8423666
goto a
N:c=8952703
goto a
M:c=8952984
goto a
K:c=8987399
goto a
H:c=8850815
goto a
G:c=8524692
goto a
F:c=8482294
goto a
J:as= *_i32(a,uint32(K))
at= *_i32(a,uint32(as)+16)
au= *_i32(a,uint32(at)+4)
c=au+20
goto a
B:J= *_i32(a,uint32(d))
ar=int32(*_u8(a,uint32(J)+16))
K=J+8
L=ar
goto C
T:R=2
ax=Fn11526(m,p,b+56,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax==0{r=p
s=R
t=Q
u=9
goto f
}
j=0
goto d
p:Q=1
if P!=Q{goto T
}
*_i64(a,uint32(b)+56)=0
j=1
goto d
U:W= *_i32(a,uint32(l0)+16)
if j!=0{goto V
}
aK= *_i32(a,uint32(W-8))
aL= *_i32(a,uint32(b)+52)
ac=aK
ad=aL
ae=base.I32_wrap_i64(ag)
W:aM=Fn1031(m,ac,ad,ae,1)
a=m.M
if e==0{goto X
}
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(aM)
goto e
h:ag= *_i64(a,uint32(b)+56)
if uint64(ag)<2147483648{goto U
}
*_i32(a,uint32(b))=2147483647
Fn11511(m,2,9102204,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
goto i
q:az= *_i32(a,uint32(e-8))
*_i32(a,uint32(b)+52)=az
T= *_i32(a,uint32(e-12))
*_i32(a,uint32(b)+76)=T
V=T
goto t
r:aA=Fn1042(m,aR)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(b)+52)=aA
goto h
s:Fn11511(m,1,9057686,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto i
V:X= *_i32(a,uint32(W-8))
Y= *_i32(a,uint32(X)+4)
Z= *_i32(a,uint32(b)+52)
aa= *_i32(a,uint32(Z)+4)
if uint32(aa)<uint32(Y){goto Y
}
ab=aa
Z:ac=X
ad=Z
ae=ab
goto W
Y:ab=Y
goto Z
X:Fn1045(m,b+52)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
goto j
goto j
}
func Fn1299(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,C,ah,k,ai,D,aj,b,ak,l,E,F,al,t,am,G int32
var an,H,ao,I,u,n,v,J,c,K,f,L,o,ap,aq,ar int32
var as,at,N,O,au,g,P,av,aw,ax,Q,ay,R,w,p,x int32
var S,d,T,h,U,q,az,aA,V,W,r,y,z,X,e,A int32
var Y,i,Z,s,aB,aC,aD,aE,aF,aG,B,aa,aH,ab,aI,ac int32
var aJ,ad,aK int32
var ae,aL,af,ag,aM int64
j=0
C= *_i32(a,uint32(l1)+8)
if C!=0{goto j
}
k:k=0
*_i32(a,uint32(l1)+8)=k
ai= *_i32(a,uint32(l0)+8)
D=Fn11221(m,ai,k,k,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if D!=0{goto l
}
m:ab= *_i32(a,uint32(l1))
if ab!=0{goto n
}
o:ac= *_i32(a,uint32(l1)+4)
if ac!=0{goto p
}
q: *_i64(a,uint32(l1))=0
ad= *_i32(a,uint32(l1)+8)
if ad!=0{goto r
}
h: *_i64(a,uint32(l1)+8)=0
return 0
j:Fn11415(m,C)
a=m.M
ah=m.ExcPending
if ah==0{goto k
}
a:return 0
l:b=D
s:ak=int32(*_u8(a,uint32(b)))
if ak==91{goto t
}
N=61
O=Fn37989(m,b,N)
a=m.M
au=int32(*_u8(a,uint32(O)))
if au==N{goto u
}
g=0
v:if g==0{goto i
}
P=0
*_u8(a,uint32(g))=uint8(P)
av= *_i32(a,uint32(l1))
if av==P{goto w
}
x:Q= *_i32(a,uint32(l1)+4)
if Q!=0{goto y
}
z:R=int32(*_u8(a,uint32(b)))
if R==0{d=b
goto b
}
w=R
p=b
A:if 63<uint32(w&255){d=p
goto b
}
if int64(1)<<(uint(base.I64_extend_i32_u(w))%64)&4294977025==0{d=p
goto b
}
x=p+1
S=int32(*_u8(a,uint32(x)))
if S!=0{w=S
p=x
goto A
}
d=x
b:T=Fn37997(m,d)
a=m.M
if T==0{q=j
goto c
}
h=T
B:af=int64(*_u8(a,uint32(h+(d-1))))
if 63<uint64(af){goto C
}
if int64(1)<<(uint(af)%64)&4294977025==0{goto D
}
U=h-1
if U!=0{h=U
goto B
}
q=j
c:az=Fn11472(m,d,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+4)=az
V=g+1
W=int32(*_u8(a,uint32(g)+1))
if W==0{e=V
goto d
}
r=V
y=W
E:if 63<uint32(y&255){e=r
goto d
}
if int64(1)<<(uint(base.I64_extend_i32_u(y))%64)&4294977025==0{e=r
goto d
}
z=r+1
X=int32(*_u8(a,uint32(z)))
if X!=0{r=z
y=X
goto E
}
e=z
d:A=0
Y=Fn37997(m,e)
a=m.M
if Y==A{s=A
goto e
}
i=Y
F:ag=int64(*_u8(a,uint32(i+(e-1))))
if 63<uint64(ag){goto G
}
if int64(1)<<(uint(ag)%64)&4294977025==0{goto H
}
Z=i-1
if Z!=0{i=Z
goto F
}
s=A
e:aB=Fn11472(m,e,s)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l1)+8)=aB
aD= *_i32(a,uint32(l0)+8)
aM= *_i64(a,uint32(aD)+120)
*_u32(a,uint32(l1)+12)=uint32(aM)
I:Fn11415(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return 1
i:Fn11415(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+8)
B=0
aa=Fn11221(m,aG,B,B,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aa!=0{b=aa
goto s
}
goto m
t:l=b+1
E=93
F=Fn37989(m,l,E)
a=m.M
al=int32(*_u8(a,uint32(F)))
if al==E{goto J
}
t=0
K:if t==0{goto i
}
am=0
*_u8(a,uint32(t))=uint8(am)
G= *_i32(a,uint32(l1))
if G!=0{goto L
}
M:H= *_i32(a,uint32(l1)+4)
if H!=0{goto N
}
O: *_i64(a,uint32(l1))=0
I=int32(*_u8(a,uint32(l)))
if I==0{c=l
goto f
}
u=I
n=l
P:if 63<uint32(u&255){c=n
goto f
}
if int64(1)<<(uint(base.I64_extend_i32_u(u))%64)&4294977025==0{c=n
goto f
}
v=n+1
J=int32(*_u8(a,uint32(v)))
if J!=0{u=J
n=v
goto P
}
c=v
f:K=Fn37997(m,c)
a=m.M
if K==0{o=j
goto g
}
f=K
Q:ae=int64(*_u8(a,uint32(f+(c-1))))
if 63<uint64(ae){goto R
}
if int64(1)<<(uint(ae)%64)&4294977025==0{goto S
}
L=f-1
if L!=0{f=L
goto Q
}
o=j
g:ap=Fn11472(m,c,o)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1))=ap
ar=Fn11471(m,9844351)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+4)=ar
at= *_i32(a,uint32(l0)+8)
aL= *_i64(a,uint32(at)+120)
*_u32(a,uint32(l1)+12)=uint32(aL)
goto I
J:t=F
goto K
L:Fn11415(m,G)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto M
N:Fn11415(m,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto O
R:o=f
goto g
S:o=f
goto g
u:g=O
goto v
w:aw=Fn11471(m,9844351)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1))=aw
goto x
y:Fn11415(m,Q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto z
C:q=h
goto c
D:q=h
goto c
G:s=i
goto e
H:s=i
goto e
n:Fn11415(m,ab)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto o
p:Fn11415(m,ac)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto q
r:Fn11415(m,ad)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto h
goto h
}
func Fn1528(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var bt,c,b,bu,ar,bv,f,e,O,as,P,at,Q,bw,au,bx int32
var by,bz,t,l,u,o,R,S,bA,bB,av,aw,ax,ay,T,U int32
var bC,bD,az,aA,aB,aC,aD,aE,g,j,V,x,aF,bE,aG,aH int32
var W,aI,aJ,q,aK,aL,d,aM,X,bF,aN,Y,aO,bG,aP,aQ int32
var bH,aR,Z,aa,bI,aS,ab,aT,bJ,aU,bK,G,H,aV,y,bL int32
var bM,bN,aW,aX,aY,bO,bP,bQ,bR,aZ,z,A,r,bS,B,bT int32
var ac,C,I,a0,bU,a1,ad,a2,ae,h,af,a3,ag,a4,ah,bV int32
var a5,bW,bX,bY,v,n,w,p,ai,aj,bZ,b0,a6,a7,a8,a9 int32
var ak,al,b1,b2,ba,bb,bc,bd,be,bf,i,k,am,D,bg,b3 int32
var bh,bi,an,bj,bk,s,bl,bm,J,bn,b4,b5,b6,b7,b8,b9 int32
var ao,K,ap,E,F,bo,ca,cb,bp,aq,cc,bq,cd,ce,cf,cg int32
var br,ch,ci,cj,ck,cl,bs,cm,cn,L,N int32
bt=m.G0
c=bt-16
m.G0=c
b=l5+32
bu=int32(*_u8(a,uint32(l5)))
if bu==1{goto s
}
cc= *_i32(a,uint32(l3))
*_i32(a,uint32(c)+12)=cc
bq=l5+4192
t:cd= *_i32(a,uint32(l5)+92)
ce= *_i32(a,uint32(cd)+8)
cf=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,b,c+12,l4)
a=m.M
cg=m.ExcPending
if cg!=0{goto c
}
br= *_i32(a,uint32(l5)+44)
*_i32(a,uint32(c)+8)=bq
u:ch= *_i32(a,uint32(l5)+88)
ci= *_i32(a,uint32(ch)+4)
cj=m.T0[ci].(func(*base.Module,int32,int32,int32)int32)(m,l5+4,c+8,bq+br<<2)
a=m.M
ck=m.ExcPending
if ck!=0{goto c
}
cl= *_i32(a,uint32(l5)+16)
bs=Fn1531(m,l0,l1,l2,cl,l5+96,br,l6,l7)
a=m.M
cm=m.ExcPending
if cm!=0{goto c
}
if bs==0{goto v
}
*_i32(a,uint32(l5)+16)=0
if cj==15{goto u
}
*_i32(a,uint32(l5)+44)=0
if cf==15{goto t
}
v:cn= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l3))=cn
N=bs
j:m.G0=c+16
return N
h: *_i32(a,uint32(l3))=L
N=0
goto j
s:ar= *_i32(a,uint32(l3))
*_i32(a,uint32(c)+12)=ar
bv= *_i32(a,uint32(l5)+68)
if bv==14{goto w
}
z=ar
x:if l4==z{aq=z
goto o
}
A=z
r=z
y:bS= *_i32(a,uint32(l5)+72)
if bS!=0{ae=A
goto k
}
if uint32(A+4)<=uint32(l4){goto z
}
C=A
A:if uint32(l4)<=uint32(C){E=C
F=r
goto p
}
I=C
a0=l4-C
B:bU=int32(*_i8(a,uint32(I)))
if bU<0{ae=I
goto k
}
a1=1
ad=I+a1
*_i32(a,uint32(c)+12)=ad
a2=a0-a1
if a2!=0{I=ad
a0=a2
goto B
}
E=ad
F=r
p:if E==F{aq=E
goto o
}
bo=E-F
ca=Fn1531(m,l0,l1,l2,bo,F,bo,l6,l7)
a=m.M
cb=m.ExcPending
if cb!=0{goto c
}
bp= *_i32(a,uint32(c)+12)
if ca==0{L=bp
goto h
}
aq=bp
o: *_i32(a,uint32(l3))=aq
N=1
goto j
w: *_i32(a,uint32(c)+4)=c+8
f=c+4
e=c+12
O= *_i32(a,uint32(b)+40)
if O!=0{goto C
}
t= *_i32(a,uint32(e))
l=t+1
*_i32(a,uint32(e))=l
u=int32(*_i8(a,uint32(t)))
o=u&255
if 0<=u{aK=o
goto D
}
if uint32(u)<=4294967263{goto E
}
if uint32(u)<=4294967279{goto F
}
if 4294967284<uint32(u){goto l
}
T=o&7
*_i32(a,uint32(b)+24)=T
if l4==l{goto G
}
switch o-240{case 0:goto H
default:g=l
j=3
case 4:goto I
}
a:if uint32(g)<uint32(l4){goto J
}
aI=g
aJ=j
K: *_i32(a,uint32(e))=aI
q=aJ
f: *_i32(a,uint32(b)+40)=q
aK=3145727
D:d=aK
q:if uint32(d)<=127{goto L
}
if uint32(d)<=2047{goto M
}
if uint32(d)<=65535{goto N
}
if 1114111<uint32(d){goto O
}
aR=4
Z= *_i32(a,uint32(f))
if uint32(e)<uint32(Z+aR){goto P
}
aa=1
*_i32(a,uint32(f))=Z+aa
bI=int32(uint32(d)>>18)|240
*_u8(a,uint32(Z))=uint8(bI)
aS= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aS+aa
ab=63
aT=128
bJ=int32(uint32(d)>>12)&ab|aT
*_u8(a,uint32(aS))=uint8(bJ)
aU= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aU+aa
bK=int32(uint32(d)>>6)&ab|aT
*_u8(a,uint32(aU))=uint8(bK)
G=d&ab| -128
H=aR
m:aV= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aV+1
*_u8(a,uint32(aV))=uint8(G)
y=base.I32_extend8_s(H)
i:if uint32(y)<=4{goto Q
}
bM=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
*_u8(a,uint32(c)+10)=uint8(bM)
bN=int32(*(*uint16)(unsafe.Add(a,_consts[20])))
*_u16(a,uint32(c)+8)=uint16(bN)
aW=c+11
*_i32(a,uint32(c)+4)=aW
aX=aW
R: *_i32(a,uint32(l5)+68)=0
aY=c+8
bO= *_i32(a,uint32(c)+12)
bP= *_i32(a,uint32(l3))
bQ=Fn1531(m,l0,l1,l2,aX-aY,aY,bO-bP,l6,l7)
a=m.M
bR=m.ExcPending
if bR!=0{goto c
}
aZ= *_i32(a,uint32(c)+12)
if bQ==0{L=aZ
goto h
}
z=aZ
goto x
l:d=2097151
goto q
d:aL=0
*_i32(a,uint32(b)+40)=aL
*_u8(a,uint32(b)+44)=uint8(aL)
goto l
C:as=0
*_i32(a,uint32(b)+40)=as
P= *_i32(a,uint32(e))
at=int32(*_u8(a,uint32(b)+44))
if at==as{g=P
j=O
goto a
}
Q=int32(*_u8(a,uint32(P)))
if uint32(Q)<uint32(at){goto d
}
bw=int32(*_u8(a,uint32(b)+45))
if uint32(bw)<uint32(Q){goto d
}
au=1
*_i32(a,uint32(e))=P+au
bx=0
*_u8(a,uint32(b)+44)=uint8(bx)
by= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=Q&63|by<<6
bz= *_i32(a,uint32(e))
g=bz
j=O-au
goto a
E:if uint32(u)<4294967234{goto l
}
*_i32(a,uint32(b)+24)=o&31
g=l
j=1
goto a
F:R=o&15
*_i32(a,uint32(b)+24)=R
if l4==l{goto S
}
switch o-224{case 0:goto T
default:g=l
j=2
goto a
case 13:goto U
}
S:S=2
switch o-224{case 0:goto V
default:q=S
goto f
case 13:}
bB=40832
*_u16(a,uint32(b)+44)=uint16(bB)
q=S
goto f
V:bA=49056
*_u16(a,uint32(b)+44)=uint16(bA)
q=S
goto f
U:ax=int32(*_i8(a,uint32(l)))
if-97<ax{goto d
}
ay=t+2
*_i32(a,uint32(e))=ay
*_i32(a,uint32(b)+24)=ax&31|R<<6
g=ay
j=1
goto a
T:av=int32(*_u8(a,uint32(l)))
if uint32((av- -64)&255)<224{goto d
}
aw=t+2
*_i32(a,uint32(e))=aw
*_i32(a,uint32(b)+24)=av&63|R<<6
g=aw
j=1
goto a
G:U=3
switch o-240{case 0:goto W
default:q=U
goto f
case 4:}
bD=36736
*_u16(a,uint32(b)+44)=uint16(bD)
q=U
goto f
W:bC=49040
*_u16(a,uint32(b)+44)=uint16(bC)
q=U
goto f
I:aC=int32(*_i8(a,uint32(l)))
if-113<aC{goto d
}
aD=2
aE=t+aD
*_i32(a,uint32(e))=aE
*_i32(a,uint32(b)+24)=aC&15|T<<6
g=aE
j=aD
goto a
H:az=int32(*_u8(a,uint32(l)))
if uint32((az- -64)&255)<208{goto d
}
aA=2
aB=t+aA
*_i32(a,uint32(e))=aB
*_i32(a,uint32(b)+24)=az&63|T<<6
g=aB
j=aA
goto a
J:V=j-1
x=g
X:aF=int32(*_i8(a,uint32(x)))
if-64<=aF{goto Y
}
bE= *_i32(a,uint32(b)+24)
aG=aF&63|bE<<6
*_i32(a,uint32(b)+24)=aG
if V==0{goto Z
}
aH=1
W=x+aH
if W!=l4{V=V-aH
x=W
goto X
}
aI=W
aJ=g+j-l4
goto K
Y: *_i32(a,uint32(e))=x
goto d
Z: *_i32(a,uint32(e))=x+1
d=aG
goto q
L:G=d
H=1
goto m
M:aM=2
X= *_i32(a,uint32(f))
if!(uint32(e)<uint32(X+aM)){*_i32(a,uint32(f))=X+1
bF=int32(uint32(d)>>6)|192
*_u8(a,uint32(X))=uint8(bF)
G=d&63| -128
H=aM
goto m
}
y= -2
goto i
N:aN=3
Y= *_i32(a,uint32(f))
if!(uint32(e)<uint32(Y+aN)){aO=1
*_i32(a,uint32(f))=Y+aO
bG=int32(uint32(d)>>12)|224
*_u8(a,uint32(Y))=uint8(bG)
aP= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aP+aO
aQ=63
bH=int32(uint32(d)>>6)&aQ|128
*_u8(a,uint32(aP))=uint8(bH)
G=d&aQ| -128
H=aN
goto m
}
y= -2
goto i
O:y= -1
goto i
P:y= -2
goto i
Q:bL= *_i32(a,uint32(c)+4)
aX=bL
goto R
c:return 0
k:h=c+12
af= *_i32(a,uint32(b)+40)
if af!=0{goto aa
}
v= *_i32(a,uint32(h))
n=v+1
*_i32(a,uint32(h))=n
w=int32(*_i8(a,uint32(v)))
p=w&255
if 0<=w{bl=p
goto ab
}
if uint32(w)<=4294967263{goto ac
}
if uint32(w)<=4294967279{goto ad
}
if 4294967284<uint32(w){goto n
}
ak=p&7
*_i32(a,uint32(b)+24)=ak
if l4==n{goto ae
}
switch p-240{case 0:goto af
default:i=n
k=3
case 4:goto ag
}
b:if uint32(i)<uint32(l4){goto ah
}
bj=i
bk=k
ai: *_i32(a,uint32(h))=bj
s=bk
g: *_i32(a,uint32(b)+40)=s
bl=3145727
ab:J=bl
r:bn= *_i32(a,uint32(c)+12)
if uint32(J)<1114112{goto aj
}
b4=Fn1531(m,l0,l1,l2,ae-r,r,bn-r,l6,l7)
a=m.M
b5=m.ExcPending
if b5!=0{goto c
}
if b4==0{goto ak
}
if J==3145727{goto al
}
b8=Fn1531(m,l0,l1,l2,3,8388691,0,l6,l7)
a=m.M
b9=m.ExcPending
if b9!=0{goto c
}
ao= *_i32(a,uint32(c)+12)
if b8==0{L=ao
goto h
}
K=ao
ap=ao
am:if l4!=K{A=K
r=ap
goto y
}
E=K
F=ap
goto p
z:B=A
an:bT= *_i32(a,uint32(B))
if bT&-2139062144!=0{ae=B
goto k
}
ac=B+4
*_i32(a,uint32(c)+12)=ac
if uint32(B+8)<=uint32(l4){B=ac
goto an
}
C=ac
goto A
n:J=2097151
goto r
e:bm=0
*_i32(a,uint32(b)+40)=bm
*_u8(a,uint32(b)+44)=uint8(bm)
goto n
aa:a3=0
*_i32(a,uint32(b)+40)=a3
ag= *_i32(a,uint32(h))
a4=int32(*_u8(a,uint32(b)+44))
if a4==a3{i=ag
k=af
goto b
}
ah=int32(*_u8(a,uint32(ag)))
if uint32(ah)<uint32(a4){goto e
}
bV=int32(*_u8(a,uint32(b)+45))
if uint32(bV)<uint32(ah){goto e
}
a5=1
*_i32(a,uint32(h))=ag+a5
bW=0
*_u8(a,uint32(b)+44)=uint8(bW)
bX= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ah&63|bX<<6
bY= *_i32(a,uint32(h))
i=bY
k=af-a5
goto b
ac:if uint32(w)<4294967234{goto n
}
*_i32(a,uint32(b)+24)=p&31
i=n
k=1
goto b
ad:ai=p&15
*_i32(a,uint32(b)+24)=ai
if l4==n{goto ao
}
switch p-224{case 0:goto ap
default:i=n
k=2
goto b
case 13:goto aq
}
ao:aj=2
switch p-224{case 0:goto ar
default:s=aj
goto g
case 13:}
b0=40832
*_u16(a,uint32(b)+44)=uint16(b0)
s=aj
goto g
ar:bZ=49056
*_u16(a,uint32(b)+44)=uint16(bZ)
s=aj
goto g
aq:a8=int32(*_i8(a,uint32(n)))
if-97<a8{goto e
}
a9=v+2
*_i32(a,uint32(h))=a9
*_i32(a,uint32(b)+24)=a8&31|ai<<6
i=a9
k=1
goto b
ap:a6=int32(*_u8(a,uint32(n)))
if uint32((a6- -64)&255)<224{goto e
}
a7=v+2
*_i32(a,uint32(h))=a7
*_i32(a,uint32(b)+24)=a6&63|ai<<6
i=a7
k=1
goto b
ae:al=3
switch p-240{case 0:goto as
default:s=al
goto g
case 4:}
b2=36736
*_u16(a,uint32(b)+44)=uint16(b2)
s=al
goto g
as:b1=49040
*_u16(a,uint32(b)+44)=uint16(b1)
s=al
goto g
ag:bd=int32(*_i8(a,uint32(n)))
if-113<bd{goto e
}
be=2
bf=v+be
*_i32(a,uint32(h))=bf
*_i32(a,uint32(b)+24)=bd&15|ak<<6
i=bf
k=be
goto b
af:ba=int32(*_u8(a,uint32(n)))
if uint32((ba- -64)&255)<208{goto e
}
bb=2
bc=v+bb
*_i32(a,uint32(h))=bc
*_i32(a,uint32(b)+24)=ba&63|ak<<6
i=bc
k=bb
goto b
ah:am=k-1
D=i
at:bg=int32(*_i8(a,uint32(D)))
if-64<=bg{goto au
}
b3= *_i32(a,uint32(b)+24)
bh=bg&63|b3<<6
*_i32(a,uint32(b)+24)=bh
if am==0{goto av
}
bi=1
an=D+bi
if an!=l4{am=am-bi
D=an
goto at
}
bj=an
bk=i+k-l4
goto ai
au: *_i32(a,uint32(h))=D
goto e
av: *_i32(a,uint32(h))=D+1
J=bh
goto r
aj:K=bn
ap=r
goto am
ak:b6= *_i32(a,uint32(c)+12)
L=b6
goto h
al:b7= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l3))=b7
*_i32(a,uint32(l5)+68)=14
N=1
goto j
}
func Fn2166(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,D,b,E,F,G,H,l,I,J,h,K,d,q,r,f int32
var n,L,i,s,c,t,u,N,v,w,o,x,y,g,z,O int32
var P,Q,R,S,T,U,V,A,W,B,X,Y,Z,p,j,C int32
var aa int32
var e,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int64
var aq,ar,as,at int64
k=0
e=0
D=m.G0
b=D-176
m.G0=b
*_i64(a,uint32(b)+168)=e
*_i64(a,uint32(b)+160)=e
*_i64(a,uint32(b)+152)=e
*_i64(a,uint32(b)+144)=e
*_i64(a,uint32(b)+136)=e
*_i64(a,uint32(b)+128)=e
*_i32(a,uint32(b)+120)=k
*_i64(a,uint32(b)+112)=e
*_i64(a,uint32(b)+104)=e
*_i32(a,uint32(b)+100)=k
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+128
*_i32(a,uint32(b)+84)=b+104
*_i32(a,uint32(b)+88)=b+100
F=Fn11538(m,E,8391127,b+80)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!= -1{goto e
}
f:m.G0=b+176
return
b:return
e:H= *_i32(a,uint32(l0)+16)
l=8
I= *_i32(a,uint32(H-l))
ab= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+32)=ab
ac= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=ac
ad= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+48)=ad
ae= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+56)=ae
af= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+64)=af
ag= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+72)=ag
ah= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+8)=ah
ai= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+16)=ai
J= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+24)=J
h= *_i32(a,uint32(b)+100)
K=m.G0
d=K-80
m.G0=d
q= *_i32(a,uint32(I))
r=32
f=b+r
aj= *_i64(a,uint32(f)+40)
*_i64(a,uint32(d)+72)=aj
ak= *_i64(a,uint32(f)+32)
*_i64(a,uint32(d)+64)=ak
al= *_i64(a,uint32(f)+24)
*_i64(a,uint32(d)+56)=al
am= *_i64(a,uint32(f)+16)
*_i64(a,uint32(d)+48)=am
an= *_i64(a,uint32(f)+8)
*_i64(a,uint32(d)+40)=an
ao= *_i64(a,uint32(f))
*_i64(a,uint32(d)+32)=ao
n=b+l
ap= *_i64(a,uint32(n))
*_i64(a,uint32(d)+8)=ap
aq= *_i64(a,uint32(n)+8)
*_i64(a,uint32(d)+16)=aq
L= *_i32(a,uint32(n)+16)
*_i32(a,uint32(d)+24)=L
i=d+r
s=m.G0
c=s+ -64
m.G0=c
if h!=0{goto g
}
v=0
w=k
o=1
h: *_i32(a,uint32(c)+56)=o
x= *_i32(a,uint32(q)+8)
if x!=0{goto i
}
p=o
j=v
C=w
j: *_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1)+4)=C
*_i32(a,uint32(l1))=j
if p&65280==0{goto c
}
aa= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aa+1
c:m.G0=c- -64
m.G0=d+80
goto f
g:t= *_i32(a,uint32(h)+4)
*_i32(a,uint32(c)+52)=t
u= *_i32(a,uint32(h))
*_i32(a,uint32(c)+48)=u
N= *_i32(a,uint32(h)+8)
v=u
w=t
o=N
goto h
i:y= *_i32(a,uint32(q))
g=y
k:z=g+8
O=int32(*_u8(a,uint32(z)))
if O==0{goto a
}
P= *_i32(a,uint32(c)+56)
*_i32(a,uint32(c)+8)=P
ar= *_i64(a,uint32(c)+48)
*_i64(a,uint32(c))=ar
as= *_i64(a,uint32(g))
Q= *_i32(a,uint32(z))
*_i32(a,uint32(c)+24)=Q
*_i64(a,uint32(c)+16)=as
R= *_i32(a,uint32(g+24))
at= *_i64(a,uint32(g+16))
*_i32(a,uint32(i)+36)=3
*_i64(a,uint32(c)+32)=at
*_i32(a,uint32(i)+28)=c
*_i32(a,uint32(i)+24)=s+ -16
*_i32(a,uint32(c)+40)=R
S=Fn12021(m,i,d+l)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S!= -1{goto l
}
d: *_i32(a,uint32(l1)+8)=1
goto c
m:X= *_i32(a,uint32(c)+52)
Y= *_i32(a,uint32(c)+48)
Z= *_i32(a,uint32(c)+56)
p=Z
j=Y
C=X
goto j
a:B=g+32
if uint32(B)<uint32(y+x<<5){g=B
goto k
}
goto m
n:V=int32(*_u8(a,uint32(c)+57))
if V==0{goto a
}
A= *_i32(a,uint32(c)+48)
W= *_i32(a,uint32(A))
*_i32(a,uint32(A))=W-1
goto a
l:U=int32(*_u8(a,uint32(c)+56))
if U!=0{goto n
}
goto d
goto d
}
func Fn2441(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,L,v,N,f,O,w,x,P,Q,l,R,y,S,n int32
var o,p,q,T,z,c,U,b,V,g,A,W,B,X,Y,Z int32
var C,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,D,aq,ar,as,at,e,h,i,j,r,s,d,E,F,au int32
var av,aw,ax,ay,az,aA,G,aB,aC,aD,aE,aF,aG,aH,H,aI int32
var aJ,aK,aL,aM,aN,k,aO,I,aP,J,aQ,aR,aS,aT,aU,K int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5 int64
_,_,_,_,_,_,_,_,_=ab,ad,af,as,aD,aK,aW,aY,a1
t=0
u=1
L= *_i32(a,uint32(l0)+28)
if L!=u{goto d
}
f=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O!=6{goto e
}
Q= *_i32(a,uint32(f))
l=Q
f:R= *_i32(a,uint32(l)+16)
y=l+20
S=Fn37997(m,y)
a=m.M
if R==S{goto g
}
n=f
o=1
p=9
q=16
b:Fn11503(m,p,o,0,q,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
g:z=0
c=Fn11241(m,y,9137603,8,z,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if c==0{goto h
}
b=Fn11436(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=0
i:A=Fn11211(m,c,g+b,16-g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 0<A{goto j
}
Fn11415(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn11213(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto k
}
C=8678144
l:Fn10898(m,0,2,C,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11207(m,c,3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
d:v=1
Fn11502(m,v,v)
a=m.M
N=m.ExcPending
if N==0{n=t
o=t
p=u
q=0
goto b
}
a:return
e:w=1
x=Fn11520(m,f,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if x!=0{l=x
goto f
}
n=f
o=w
p=9
q=16
goto b
h: *_i32(a,uint32(l1)+8)=2
return
m:a4= *_i64(a,uint32(c)+120)
ad=Fn11225(m,c,0,2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
a5= *_i64(a,uint32(c)+120)
af=Fn11225(m,c,base.I64_extend32_s(a4),0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b))
ai= *_i32(a,uint32(b)+12)
aj=Fn2686(m,ah,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto n
}
o:D=0
Fn10898(m,D,2,8677926,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn11415(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn11207(m,c,3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
j:B=g+A
if B<=15{g=B
goto i
}
goto m
k:C=8678171
goto l
p:e=base.I32_wrap_i64(a5)-16
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+12)
j= *_i32(a,uint32(b)+8)
if e==h*(i*j){goto c
}
r=16
s= -16711936
d=8
E=int32(uint32((i^base.I32_rotr(i,r))&s)>>(uint(d)%32))^base.I32_rotr(i,d)
*_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=int32(uint32((j^base.I32_rotr(j,r))&s)>>(uint(d)%32))^base.I32_rotr(j,d)
F=int32(uint32((h^base.I32_rotr(h,r))&s)>>(uint(d)%32))^base.I32_rotr(h,d)
*_i32(a,uint32(b))=F
au=Fn2686(m,F,E)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto q
}
r:G=0
Fn10898(m,G,2,8677926,G)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11415(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11207(m,c,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
n:al= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(b))
an= *_i32(a,uint32(b)+8)
ao=Fn2686(m,al*am,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto p
}
goto o
c:aM=Fn11462(m,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+16)=aM
k=0
s:aO= *_i32(a,uint32(b)+16)
I=Fn11211(m,c,aO+k,e-k)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if 0<I{goto t
}
aQ= *_i32(a,uint32(b)+16)
Fn11415(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn11415(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11213(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto u
}
K=8419686
v:Fn10898(m,0,2,K,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn11207(m,c,3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
w:aF= *_i32(a,uint32(b))
aG= *_i32(a,uint32(b)+12)
aH= *_i32(a,uint32(b)+8)
if aF*(aG*aH)==e{goto c
}
H=0
Fn10898(m,H,2,8478826,H)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11415(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn11207(m,c,3)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
q:aw= *_i32(a,uint32(b)+12)
ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(b)+8)
az=Fn2686(m,aw*ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto w
}
goto r
x:aY=Fn11207(m,c,3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[21]))
a1=Fn11547(m,l1,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l1))
*_i32(a,uint32(a3-8))=b
return
t:J=k+I
if J<e{k=J
goto s
}
goto x
u:K=8419711
goto v
}
func Fn2992(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int64{a:=m.M
var U,bK,bL,n,bM,bN,o,c,V,W,p,X,Y,Z,aa,ab int64
var bO,bP,q,ac,bQ,bR,r,d,ad,ae,s,af,ag,ah,ai,aj int64
var bS,bT,t,ak,bU,bV,u,e,al,am,v,an,ao,ap,aq,ar int64
var bW,bX,w,as,bY,bZ,x,f,at,au,y,av,aw,ax,ay,az int64
var b0,b1,z,aA,b2,b3,A,g,aB,aC,B,aD,aE,aF,aG,aH int64
var b4,b5,C,aI,b6,b7,D,h,aJ,aK,E,aL,aM,aN,aO,aP int64
var b8,b9,F,aQ,ca,cb,G,i,aR,aS,H,aT,aU,aV,aW,aX int64
var cc,cd,I,aY,ce,cf,J,j,aZ,a0,K,a1,a2,a3,a4,a5 int64
var cg,ch,L,a6,ci,cj,N,k,a7,a8,O,a9,ba,bb,bc,bd int64
var ck,cl,cm,cn,co,cp,cq,cr,be,bf,cs,bg,bh,ct,cu,P int64
var bi,cv,cw,Q,l,bj,bk,R,bl,bm,bn,bo,bp,cx,bq,br int64
var bs,bt int64
var cy,b,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,S,bG int32
var T,bH,bI,bJ int32
U=0
cy=m.G0
b=cy-160
m.G0=b
bu=b+144
bK= *_i64(a,uint32(l0)+8)
bL= *_i64(a,uint32(l2)+8)
n=bK^(bL-l3)
bM= *_i64(a,uint32(l0))
bN= *_i64(a,uint32(l2))
o=bM^(bN+l3)
c=32
V=int64(uint64(o)>>(uint(c)%64))
W=int64(uint64(n)>>(uint(c)%64))
p=4294967295
X=o&p
Y=n&p
Z=X*Y
aa=int64(uint64(Z)>>(uint(c)%64))+X*W
ab=Y*V+aa&p
*_i64(a,uint32(bu)+8)=n*U+U*o+V*W+int64(uint64(aa)>>(uint(c)%64))+int64(uint64(ab)>>(uint(c)%64))
*_i64(a,uint32(bu))=Z&p|ab<<(uint(c)%64)
bv=b+128
bO= *_i64(a,uint32(l0)+24)
bP= *_i64(a,uint32(l2)+24)
q=bO^(bP-l3)
ac=0
bQ= *_i64(a,uint32(l0)+16)
bR= *_i64(a,uint32(l2)+16)
r=bQ^(bR+l3)
d=32
ad=int64(uint64(r)>>(uint(d)%64))
ae=int64(uint64(q)>>(uint(d)%64))
s=4294967295
af=r&s
ag=q&s
ah=af*ag
ai=int64(uint64(ah)>>(uint(d)%64))+af*ae
aj=ag*ad+ai&s
*_i64(a,uint32(bv)+8)=q*ac+ac*r+ad*ae+int64(uint64(ai)>>(uint(d)%64))+int64(uint64(aj)>>(uint(d)%64))
*_i64(a,uint32(bv))=ah&s|aj<<(uint(d)%64)
bw=b+112
bS= *_i64(a,uint32(l0)+40)
bT= *_i64(a,uint32(l2)+40)
t=bS^(bT-l3)
ak=0
bU= *_i64(a,uint32(l0)+32)
bV= *_i64(a,uint32(l2)+32)
u=bU^(bV+l3)
e=32
al=int64(uint64(u)>>(uint(e)%64))
am=int64(uint64(t)>>(uint(e)%64))
v=4294967295
an=u&v
ao=t&v
ap=an*ao
aq=int64(uint64(ap)>>(uint(e)%64))+an*am
ar=ao*al+aq&v
*_i64(a,uint32(bw)+8)=t*ak+ak*u+al*am+int64(uint64(aq)>>(uint(e)%64))+int64(uint64(ar)>>(uint(e)%64))
*_i64(a,uint32(bw))=ap&v|ar<<(uint(e)%64)
bx=b+96
bW= *_i64(a,uint32(l0)+56)
bX= *_i64(a,uint32(l2)+56)
w=bW^(bX-l3)
as=0
bY= *_i64(a,uint32(l0)+48)
bZ= *_i64(a,uint32(l2)+48)
x=bY^(bZ+l3)
f=32
at=int64(uint64(x)>>(uint(f)%64))
au=int64(uint64(w)>>(uint(f)%64))
y=4294967295
av=x&y
aw=w&y
ax=av*aw
ay=int64(uint64(ax)>>(uint(f)%64))+av*au
az=aw*at+ay&y
*_i64(a,uint32(bx)+8)=w*as+as*x+at*au+int64(uint64(ay)>>(uint(f)%64))+int64(uint64(az)>>(uint(f)%64))
*_i64(a,uint32(bx))=ax&y|az<<(uint(f)%64)
by=b+80
b0= *_i64(a,uint32(l0)+72)
b1= *_i64(a,uint32(l2)+72)
z=b0^(b1-l3)
aA=0
b2= *_i64(a,uint32(l0)+64)
b3= *_i64(a,uint32(l2)+64)
A=b2^(b3+l3)
g=32
aB=int64(uint64(A)>>(uint(g)%64))
aC=int64(uint64(z)>>(uint(g)%64))
B=4294967295
aD=A&B
aE=z&B
aF=aD*aE
aG=int64(uint64(aF)>>(uint(g)%64))+aD*aC
aH=aE*aB+aG&B
*_i64(a,uint32(by)+8)=z*aA+aA*A+aB*aC+int64(uint64(aG)>>(uint(g)%64))+int64(uint64(aH)>>(uint(g)%64))
*_i64(a,uint32(by))=aF&B|aH<<(uint(g)%64)
bz=b- -64
b4= *_i64(a,uint32(l0)+88)
b5= *_i64(a,uint32(l2)+88)
C=b4^(b5-l3)
aI=0
b6= *_i64(a,uint32(l0)+80)
b7= *_i64(a,uint32(l2)+80)
D=b6^(b7+l3)
h=32
aJ=int64(uint64(D)>>(uint(h)%64))
aK=int64(uint64(C)>>(uint(h)%64))
E=4294967295
aL=D&E
aM=C&E
aN=aL*aM
aO=int64(uint64(aN)>>(uint(h)%64))+aL*aK
aP=aM*aJ+aO&E
*_i64(a,uint32(bz)+8)=C*aI+aI*D+aJ*aK+int64(uint64(aO)>>(uint(h)%64))+int64(uint64(aP)>>(uint(h)%64))
*_i64(a,uint32(bz))=aN&E|aP<<(uint(h)%64)
bA=b+48
b8= *_i64(a,uint32(l0)+104)
b9= *_i64(a,uint32(l2)+104)
F=b8^(b9-l3)
aQ=0
ca= *_i64(a,uint32(l0)+96)
cb= *_i64(a,uint32(l2)+96)
G=ca^(cb+l3)
i=32
aR=int64(uint64(G)>>(uint(i)%64))
aS=int64(uint64(F)>>(uint(i)%64))
H=4294967295
aT=G&H
aU=F&H
aV=aT*aU
aW=int64(uint64(aV)>>(uint(i)%64))+aT*aS
aX=aU*aR+aW&H
*_i64(a,uint32(bA)+8)=F*aQ+aQ*G+aR*aS+int64(uint64(aW)>>(uint(i)%64))+int64(uint64(aX)>>(uint(i)%64))
*_i64(a,uint32(bA))=aV&H|aX<<(uint(i)%64)
bB=b+32
cc= *_i64(a,uint32(l0)+120)
cd= *_i64(a,uint32(l2)+120)
I=cc^(cd-l3)
aY=0
ce= *_i64(a,uint32(l0)+112)
cf= *_i64(a,uint32(l2)+112)
J=ce^(cf+l3)
j=32
aZ=int64(uint64(J)>>(uint(j)%64))
a0=int64(uint64(I)>>(uint(j)%64))
K=4294967295
a1=J&K
a2=I&K
a3=a1*a2
a4=int64(uint64(a3)>>(uint(j)%64))+a1*a0
a5=a2*aZ+a4&K
*_i64(a,uint32(bB)+8)=I*aY+aY*J+aZ*a0+int64(uint64(a4)>>(uint(j)%64))+int64(uint64(a5)>>(uint(j)%64))
*_i64(a,uint32(bB))=a3&K|a5<<(uint(j)%64)
bC=16
bD=b+bC
bE=l0+l1
cg= *_i64(a,uint32(bE-8))
ch= *_i64(a,uint32(l2)+127)
L=cg^(ch-l3)
a6=0
ci= *_i64(a,uint32(bE-bC))
cj= *_i64(a,uint32(l2)+119)
N=ci^(cj+l3)
k=32
a7=int64(uint64(N)>>(uint(k)%64))
a8=int64(uint64(L)>>(uint(k)%64))
O=4294967295
a9=N&O
ba=L&O
bb=a9*ba
bc=int64(uint64(bb)>>(uint(k)%64))+a9*a8
bd=ba*a7+bc&O
*_i64(a,uint32(bD)+8)=L*a6+a6*N+a7*a8+int64(uint64(bc)>>(uint(k)%64))+int64(uint64(bd)>>(uint(k)%64))
*_i64(a,uint32(bD))=bb&O|bd<<(uint(k)%64)
ck= *_i64(a,uint32(b)+152)
cl= *_i64(a,uint32(b)+136)
cm= *_i64(a,uint32(b)+120)
cn= *_i64(a,uint32(b)+104)
co= *_i64(a,uint32(b)+88)
cp= *_i64(a,uint32(b)+72)
cq= *_i64(a,uint32(b)+56)
cr= *_i64(a,uint32(b)+40)
be=base.I64_extend_i32_u(l1)*-7046029288634856825+(ck^n*o)+(cl^q*r)+(cm^t*u)+(cn^w*x)+(co^z*A)+(cp^C*D)+(cq^F*G)+(cr^I*J)
bf=(int64(uint64(be)>>37)^be)*1609587791953885689
cs= *_i64(a,uint32(b)+24)
bg=cs^L*N
bF=int32(uint32(l1)>>4)
if bF!=8{S=l0+128
bG=bF-8
T=l2+11
bh=bg
for{bH=8
ct= *_i64(a,uint32(S+bH))
cu= *_i64(a,uint32(T))
P=ct^(cu-l3)
bi=0
cv= *_i64(a,uint32(S))
cw= *_i64(a,uint32(T-bH))
Q=cv^(cw+l3)
l=32
bj=int64(uint64(Q)>>(uint(l)%64))
bk=int64(uint64(P)>>(uint(l)%64))
R=4294967295
bl=Q&R
bm=P&R
bn=bl*bm
bo=int64(uint64(bn)>>(uint(l)%64))+bl*bk
bp=bm*bj+bo&R
*_i64(a,uint32(b)+8)=P*bi+bi*Q+bj*bk+int64(uint64(bo)>>(uint(l)%64))+int64(uint64(bp)>>(uint(l)%64))
*_i64(a,uint32(b))=bn&R|bp<<(uint(l)%64)
cx= *_i64(a,uint32(b)+8)
bq=cx^P*Q+bh
bI=16
bJ=bG-1
if bJ!=0{S=S+bI
bG=bJ
T=T+bI
bh=bq
continue
}
break
break
}
br=bq
}else{br=bg
}
m.G0=b+160
bs=int64(uint64(bf)>>32)^bf+br
bt=(int64(uint64(bs)>>37)^bs)*1609587791953885689
return int64(uint64(bt)>>32)^bt
}
func Fn3337(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,s,t,c,u,v,w,e,x,y,f,z int32
var A,g,B,C,h,D,E,i,F,G,j,H,d,k,I,J int32
var K,L,N,O,P,Q,R,l,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,n int64
o=m.G0
b=o-192
m.G0=b
*_i64(a,uint32(b)+144)=0
p=1
*_u8(a,uint32(b)+143)=uint8(p)
Fn3096(m,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b+128))=b+143
*_i32(a,uint32(b+124))=b+144
*_i32(a,uint32(b+120))=b+152
*_i32(a,uint32(b+116))=b+160
*_i32(a,uint32(b+112))=b+168
t= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+100)=t
if s==8{goto c
}
c=0
d: *_i32(a,uint32(b)+136)=c
*_i32(a,uint32(b)+108)=b+176
*_i32(a,uint32(b)+104)=b+184
*_i32(a,uint32(b)+96)=b+136
u=Fn11539(m,r,c,9600712,b+96)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
Z= *_i64(a,uint32(b)+184)
if uint64(Z-2147483648)<=18446744069414584319{goto e
}
aa= *_i64(a,uint32(b)+176)
if uint64(aa-2147483648)<=18446744069414584319{goto f
}
ab= *_i64(a,uint32(b)+168)
if uint64(ab-2147483648)<=18446744069414584319{goto g
}
ac= *_i64(a,uint32(b)+160)
if uint64(ac-2147483648)<=18446744069414584319{goto h
}
ad= *_i64(a,uint32(b)+152)
if uint64(ad-2147483648)<=18446744069414584319{goto i
}
G= *_i32(a,uint32(b)+136)
j= *_i32(a,uint32(G))
Fn3096(m,j-16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d= *_i32(a,uint32(j-8))
if d==0{goto j
}
J=int32(*_u8(a,uint32(b)+143))
if J==1{goto k
}
n= *_i64(a,uint32(b)+144)
if uint64(n-2147483648)<=18446744069414584319{goto l
}
T= *_i32(a,uint32(b)+184)
U= *_i32(a,uint32(b)+176)
V= *_i32(a,uint32(b)+168)
W= *_i32(a,uint32(b)+160)
X= *_i32(a,uint32(b)+152)
Fn31691(m,d,T,U,V,W,X,base.I32_wrap_i64(n))
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=b+192
return
a:return
c:c=l0+16
goto d
e:w=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if w==8{goto m
}
e=2
n:Fn11511(m,e,9101494,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
m:e=1
goto n
f:y=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+16)=9223372034707292160
if y==8{goto o
}
f=3
p:Fn11511(m,f,9101494,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
o:f=2
goto p
g:A=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+32)=9223372034707292160
if A==8{goto q
}
g=4
r:Fn11511(m,g,9101494,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
q:g=3
goto r
h:C=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+48)=9223372034707292160
if C==8{goto s
}
h=5
t:Fn11511(m,h,9101494,b+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
s:h=4
goto t
i:E=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+64)=9223372034707292160
if E==8{goto u
}
i=6
v:Fn11511(m,i,9101494,b- -64)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
u:i=5
goto v
j:k=0
Fn13876(m,k,8684739,k)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:K= *_i32(a,uint32(b)+184)
L= *_i32(a,uint32(b)+176)
N= *_i32(a,uint32(b)+168)
O= *_i32(a,uint32(b)+160)
P= *_i32(a,uint32(b)+152)
Fn31690(m,d,K,L,N,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:R=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+80)=9223372034707292160
if R==8{goto w
}
l=7
x:Fn11511(m,l,9101494,b+80)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
w:l=6
goto x
}
func Fn3391(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,g,x,y,z,A,n,B,C,D,h,f,E int32
var o,F,p,G,H,I,J,c,K,L,N,O,P,d,Q,R int32
var S,T,e,i,U,q,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,j,ak,al,k,r,am,an,ao,ap,aq,ar int32
var s,as,at,au,av,aw,t,l,ax,ay,az,aA,aB,aC,aD int32
var aE float64
_,_,_,_,_,_=K,ac,ao,ax,az,aC
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
b=w-304
m.G0=b
g=0
*_i32(a,uint32(b)+292)=g
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+284)=g
Fn3096(m,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b+32))=b+288
*_i32(a,uint32(b)+16)=b+284
*_i32(a,uint32(b)+24)=b+296
*_i32(a,uint32(b)+28)=b+292
if z==8{goto g
}
n=0
h:B=Fn11539(m,y,n,8600520,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto b
}
D= *_i32(a,uint32(b)+284)
h= *_i32(a,uint32(D))
f=h-16
Fn3096(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=h-8
F= *_i32(a,uint32(o))
if F==0{goto i
}
H=2
*_u16(a,uint32(b)+224)=uint16(H)
*_i32(a,uint32(b)+220)=26254004
I= *_i32(a,uint32(b)+292)
J= *_i32(a,uint32(b)+288)
c=h-12
K=Fn3115(m,b+220,I,J,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[24]))=N
O= *_i32(a,uint32(c))
if 0<O{goto j
}
d=Fn34278(m,112)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d!=0{goto k
}
aj= *_i32(a,uint32(c))
if 0<aj{goto c
}
l:j=Fn32037(m,b+120)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn32055(m,j,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
k=2
*_u16(a,uint32(b)+60)=uint16(k)
*_i32(a,uint32(b)+56)=26254004
*_i32(a,uint32(b)+40)=25842244
*_i32(a,uint32(b)+52)=0
*_i64(a,uint32(b)+44)=4294967295
r= *_i32(a,uint32(o))
am= *_i32(a,uint32(r))
an= *_i32(a,uint32(am)+20)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,r,j,b+56,b+40,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c))
if 0<aq{goto m
}
s=Fn3116(m,b+56,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[24]))=at
au= *_i32(a,uint32(c))
if 0<au{goto n
}
*_i32(a,uint32(l1))=s
aw=int32(*_u8(a,uint32(s)+4))
if aw&64!=0{goto o
}
t=262
p:l=t
d: *_i32(a,uint32(l1)+8)=l
ax=Fn35521(m,b+56)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn32044(m,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
e:aC=Fn35521(m,b+220)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:m.G0=b+304
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:n=l0+16
goto h
i:p=0
Fn13876(m,p,8656183,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:Fn3104(m,f,9063725)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
c:Fn3104(m,f,9062029)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
k:aE= *_f64(a,uint32(b)+296)
R=Fn35554(m,b+220)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+216)=R
T=m.G0
e=T-112
m.G0=e
i=Fn32038(m,e+16,aE)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q=Fn34278(m,20)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if q!=0{goto q
}
Fn32305(m,d,i,0,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r:ac=Fn32044(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(d))=25836972
m.G0=e+112
ae= *_i32(a,uint32(b)+216)
*_i32(a,uint32(b)+12)=ae
af= *_i32(a,uint32(c))
if af<=0{goto l
}
ag= *_i32(a,uint32(d))
ah= *_i32(a,uint32(ag)+4)
m.T0[ah].(func(*base.Module,int32))(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
q:W= *_i32(a,uint32(b+216))
*_i32(a,uint32(e)+12)=W
X=Fn31827(m,q,e+12,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn32305(m,d,i,X,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=aa
goto r
m:Fn3104(m,f,9062029)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=k
goto d
n:Fn3104(m,f,9370461)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=k
goto d
o:t=6
goto p
}
func Fn3974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,q,ad,r,s,ae,t,u,af,v,ag,ah,ai,w,x,y int32
var z,A,B,C,D,h,j,k,d,l,E,F,b,e,f,G int32
var c,H,I,J,K,aj,L,N,O,P,Q,ak,al,am,n,R int32
var o,an,S,i,T,U,V,W,X,Y,ao,Z,ap,aq,ar,as int32
var p,aa,ab,ac int32
g=0
*_i32(a,uint32(l0)+36)=g
q=1
ad=int32(*_u8(a,uint32(l0)+33))
if ad==q{goto f
}
g:w= *_i32(a,uint32(l2))
x= *_i32(a,uint32(l0)+40)
if x!=0{goto h
}
A=g
B=g
C=g
D=0
i:h=w
j=D
k=A
d=B
l=C
b:if j==0{goto j
}
b=k
e=l
k:f= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=f+1
G=int32(*_u8(a,uint32(f)))
if l1!=0{goto l
}
c=G<<8+d
m:H= *_i32(a,uint32(l0)+28)
if H==0{goto n
}
I=c-56320
if uint32(I)<=1023{goto o
}
L=0
*_i32(a,uint32(l0)+28)=L
*_i32(a,uint32(l2))=f
N= *_i32(a,uint32(l0)+16)
if N==L{goto p
}
O= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(O+b){goto q
}
Q=O<<2
if Q!=0{goto r
}
s:al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l0)+20)
n=al+am
*_i32(a,uint32(l0)+12)=n
R= *_i32(a,uint32(l0)+8)
if uint32(n)<uint32(R){b=n
e=R
goto k
}
*_i32(a,uint32(l0)+40)=d+1
return 15
c:ac=14
*_i32(a,uint32(l0)+36)=ac
return ac
d:return ab
f:r=0
*_u8(a,uint32(l0)+33)=uint8(r)
s= *_i32(a,uint32(l0)+16)
if s==r{ab=q
goto d
}
ae= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+12)
if uint32(ae)<uint32(t+u){goto t
}
v=t<<2
if v!=0{goto u
}
v:ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ah+ai
goto g
t:af=1
*_u8(a,uint32(l0)+33)=uint8(af)
return 15
u:ag= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ag+u<<2,s,v)
goto v
w:A=y
B=x-1
C=z
D=1
goto i
h:if uint32(l3)<=uint32(w){goto c
}
y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+8)
if!(uint32(z)<=uint32(y)){*_i32(a,uint32(l0)+40)=0
goto w
}
return 15
x:aa=14
*_i32(a,uint32(l0)+36)=aa
*_i32(a,uint32(l0)+40)=W+1
ab=aa
goto d
a:h=p
j=0
k=b
l=e
goto b
y:X= *_i32(a,uint32(l0)+16)
if X==0{goto z
}
Y= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(Y+b){goto A
}
Z=Y<<2
if Z!=0{goto B
}
C:aq= *_i32(a,uint32(l0)+12)
ar= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aq+ar
as= *_i32(a,uint32(l2))
p=as
goto a
e:V=i+1
*_i32(a,uint32(l2))=V
W=int32(*_u8(a,uint32(i)))
if uint32(l3)<=uint32(V){goto x
}
h=i
j=1
k=T
d=W
l=U
goto b
j:if uint32(l3)<=uint32(h){goto D
}
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
if uint32(E)<uint32(F){i=h
T=E
U=F
goto e
}
return 15
D:return 0
n:o=f+1
if c&-2048!=55296{goto E
}
S=56320
if c&S==S{goto y
}
*_i32(a,uint32(l0)+28)=c
if uint32(l3)<=uint32(o){goto c
}
i=o
T=b
U=e
goto e
l:c=d<<8|G
goto m
o: *_i32(a,uint32(l0)+28)=0
J=H<<10+I-56557568
*_i32(a,uint32(l0)+24)=J
K=1
*_i32(a,uint32(l0)+12)=b+K
aj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aj+b<<2))=J
p=f+K
goto a
p:return 1
q:P=1
*_u8(a,uint32(l0)+33)=uint8(P)
*_i32(a,uint32(l0)+40)=d+P
return 15
r:ak= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ak+b<<2,N,Q)
goto s
E: *_i32(a,uint32(l0)+12)=b+1
an= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(an+b<<2))=c
p=o
goto a
z:return 1
A:ao=1
*_u8(a,uint32(l0)+33)=uint8(ao)
return 15
B:ap= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ap+b<<2,X,Z)
goto C
}
func Fn4743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,B,C,c,D,V,W,E,d,F,ak,p,G,X,H,al int32
var am,I,r,an,Y,Z,ao,z,aa,J,K,L,ab,N,O,P int32
var Q,e,s,A,i,b,t,g,u,f,v,R,S,ap,w,aq int32
var ac,ar,as,ad,ae,af,ag,j,T,ah,U,q,k,x,ai,aj int32
var h,l,n,o int32
y=0
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l1))
c=B+C
D= *_i32(a,uint32(l4))
V=int32(uint32(D)>>8)
W=D&255
if C==y{K=B
L=W
goto h
}
E=l2+l3<<2
d=B
F=C-1
j:switch D&255{case 0:goto k
default:case 3:goto l
case 4:goto m
case 8:goto n
}
aa=1
J=d+aa
if uint32(J)<uint32(c){d=J
F=F-aa
goto j
}
K=J
L=W
h:h=K
l=L
n=l2
o=V
a: *_i32(a,uint32(l0))=h
*_i32(a,uint32(l1))=c-h
*_i32(a,uint32(l4))=o<<8|l
return(n-l2)>>2
c:s=N
i=O
t=l2
u=P
v=V
S=Q
e=s
A=i
b=t
g=u
f=v
R=S
d:switch A{case 0:goto o
case 1:goto p
default:}
aj=3
if uint32(c)<=uint32(e){h=e
l=aj
n=b
o=f
goto a
}
if E-b<=8{h=e
l=aj
n=b
o=f
goto a
}
i=0
u=e+1
A=i
g=u
goto d
l:N=d
O=0
P=d+1
Q=y
goto c
m:ab=1
N=d
O=ab
P=d
Q=d+ab
goto c
b:N=z
O=2
P=y
Q=y
goto c
n:z=d+1
goto b
k:ak=int32(*_u8(a,uint32(d)))
p=d+5
G=F
X=ak
q:H=p-4
if X&255!=98{goto e
}
if G<5{goto e
}
al= *_i32(a,uint32(H))
am=int32(*_u8(a,uint32(p)))
if al^1852401509|(am^32)!=0{goto e
}
I=p+1
if uint32(c)<=uint32(I){z=I
goto b
}
r=I
r:an=int32(*_u8(a,uint32(r)))
if an!=10{goto s
}
z=r+1
goto b
t:K=p-4
L=0
goto h
e:if uint32(H)<uint32(c){goto u
}
goto t
v:z=r+1
goto b
s:Y=r+1
if uint32(Y)<uint32(c){r=Y
goto r
}
goto v
u:Z=1
ao=int32(*_u8(a,uint32(H)))
p=p+Z
G=G-Z
X=ao
goto q
w:s=g+5
i=2
t=j
v=T
e=s
A=i
b=t
f=v
goto d
i:s=U
i=1
t=q
u=k
v=x
S=k+1
e=s
A=i
b=t
g=u
f=v
R=S
goto d
x:if 8<E-q{goto i
}
h=k
l=ai
n=q
o=x
goto a
f:ai=4
if uint32(k)<uint32(c){goto x
}
h=k
l=ai
n=q
o=x
goto a
p:if c-R<4{goto y
}
w=g+4
if f==0{j=b
goto g
}
aq=int32(*_u8(a,uint32(g)+3))
ac=int32(*_u8(a,uint32(g)+2))
ar=int32(*_u8(a,uint32(g)))
as=int32(*_u8(a,uint32(R)))
ad=as&63^32
*_i32(a,uint32(b))=(ar<<2^128)&252|int32(uint32(ad)>>4)
if f==1{goto z
}
ae=2
*_i32(a,uint32(b)+4)=ad<<4&240|(int32(uint32(ac)>>(uint(ae)%32))&15^8)
if f==ae{goto A
}
*_i32(a,uint32(b)+8)=(aq&63|ac<<6^32)&255
af=b+12
ag=f-3
if ag!=0{goto B
}
j=af
g:T=0
ah=8
if uint32(c)<=uint32(w){h=w
l=ah
n=j
o=T
goto a
}
if E-j<=8{h=w
l=ah
n=j
o=T
goto a
}
goto w
o:ap=int32(*_u8(a,uint32(e)))
U=e
q=b
k=g
x=ap&63^32
goto f
y:U=e
q=b
k=c
x=f
goto f
B:U=w
q=af
k=w
x=ag
goto f
z:j=b+4
goto g
A:j=b+8
goto g
goto i
}
func Fn5412(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,b,L,r,s,N,O,P,i,Q,t,u,R,S,T,j int32
var k,U,v,V,W,X,l,w,x,Y,e,y,Z,aa,f,z int32
var ab,c,ac,A,ad,ae,af,n,ag,ah,ai,B,aj,ak,al,o int32
var am,an,C,g,D,ao,ap,h,E,aq,d,ar,F,as,at,au int32
var p,av,aw,ax,G,ay,az,aA,q,aB,aC,H,I,aD,aE,aF int32
var aG,aH,aI,J int32
var aJ,aK,aL,aM int64
K= *_i32(a,uint32(l0-60))
b=28090392
L= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[26]))=L
r= *_i32(a,uint32(l0-28))
if r!=0{goto i
}
j:switch K&15-8{case 0:goto k
case 1:goto l
default:}
b:e= *_i32(a,uint32(l0-80))
if e==0{goto c
}
y= *_i32(a,uint32(e)+20)
if y==0{goto c
}
Z= *_i32(a,uint32(e)+8)
aa= *_i32(a,uint32(e)+16)
f=aa
z=y
m:ab=int32(*_u8(a,uint32(f+8)))
if ab==0{goto d
}
c= *_i32(a,uint32(f))
ac=int32(*_u8(a,uint32(c)+9))
if ac!=0{goto n
}
o:ai=int32(*_u8(a,uint32(c)+25))
if ai==0{goto d
}
B= *(*int32)(unsafe.Add(a,_consts[26]))
aj= *(*int32)(unsafe.Add(a,_consts[27]))
if B==aj{goto p
}
o=B
q:aK= *_i64(a,uint32(c)+16)
am= *_i32(a,uint32(c)+24)
*_i32(a,uint32(o)+8)=am
*_i64(a,uint32(o))=aK
an= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=an+16
d:C=z-1
if C!=0{f=f+(32-Z<<2&16)
z=C
goto m
}
c:g= *_i32(a,uint32(l0-72))
if g==0{goto e
}
D= *_i32(a,uint32(g)+20)
if D==0{goto e
}
ao= *_i32(a,uint32(g)+8)
ap= *_i32(a,uint32(g)+16)
h=ap
E=D
r:aq=int32(*_u8(a,uint32(h+8)))
if aq==0{goto f
}
d= *_i32(a,uint32(h))
ar=int32(*_u8(a,uint32(d)+9))
if ar!=0{goto s
}
t:ax=int32(*_u8(a,uint32(d)+25))
if ax==0{goto f
}
G= *(*int32)(unsafe.Add(a,_consts[26]))
ay= *(*int32)(unsafe.Add(a,_consts[27]))
if G==ay{goto u
}
q=G
v:aM= *_i64(a,uint32(d)+16)
aB= *_i32(a,uint32(d)+24)
*_i32(a,uint32(q)+8)=aB
*_i64(a,uint32(q))=aM
aC= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=aC+16
f:H=E-1
if H!=0{h=h+(32-ao<<2&16)
E=H
goto r
}
e:I= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1))=I
aD= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(l2))=(aD-I)>>4
aE= *_i32(a,uint32(l0)+24)
if aE==0{goto w
}
g:aH=Fn13540(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
J=aH
x:return J
i:s= *(*int32)(unsafe.Add(a,_consts[26]))
N= *(*int32)(unsafe.Add(a,_consts[27]))
if s==N{goto y
}
i=s
z: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=r
Q= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=Q+16
goto j
y:Fn13218(m,b)
a=m.M
O=m.ExcPending
if O==0{P= *(*int32)(unsafe.Add(a,_consts[26]))
i=P
goto z
}
a:return 0
h: *_i32(a,uint32(w)+8)=x
Y= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=Y+16
goto b
k:k= *_i32(a,uint32(l0-56))
if k==0{goto b
}
U=int32(*_u8(a,uint32(k)+4))
if U&64!=0{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[26]))
V= *(*int32)(unsafe.Add(a,_consts[27]))
if v==V{goto A
}
l=v
B: *_i32(a,uint32(l))=k
w=l
x=775
goto h
l:t= *_i32(a,uint32(l0-56))
if t==0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[26]))
R= *(*int32)(unsafe.Add(a,_consts[27]))
if u==R{goto C
}
j=u
D: *_i32(a,uint32(j))=t
w=j
x=776
goto h
C:Fn13218(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[26]))
j=T
goto D
A:Fn13218(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[26]))
l=X
goto B
n:A= *(*int32)(unsafe.Add(a,_consts[26]))
ad= *(*int32)(unsafe.Add(a,_consts[27]))
if A==ad{goto E
}
n=A
F:aJ= *_i64(a,uint32(c))
ag= *_i32(a,uint32(c)+8)
*_i32(a,uint32(n)+8)=ag
*_i64(a,uint32(n))=aJ
ah= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=ah+16
goto o
E:Fn13218(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[26]))
n=af
goto F
p:Fn13218(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[26]))
o=al
goto q
s:F= *(*int32)(unsafe.Add(a,_consts[26]))
as= *(*int32)(unsafe.Add(a,_consts[27]))
if F==as{goto G
}
p=F
H:aL= *_i64(a,uint32(d))
av= *_i32(a,uint32(d)+8)
*_i32(a,uint32(p)+8)=av
*_i64(a,uint32(p))=aL
aw= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=aw+16
goto t
G:Fn13218(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[26]))
p=au
goto H
u:Fn13218(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[26]))
q=aA
goto v
w:aF= *_i32(a,uint32(l0)+16)
aG= *_i32(a,uint32(aF)+24)
if aG<2{J=0
goto x
}
goto g
goto g
}
func Fn5645(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,g,ae,A,af,h,ag,i,f,ah,ai,j,aj,B,ak,p int32
var q,C,D,E,k,F,l,G,al,r,am,an,ao,s,ap,aq int32
var ar,H,as,I,J,n,K,at,t,au,av,u,L,d,aw,b int32
var N,ax,ay,az,O,aA,v,aB,aC,P,aD,aE,Q,w,R,aF int32
var c,x,aG,aH,aI,S,aJ,aK,y,aL,aM,T,aN,aO,U,o int32
var V int32
var aP,e,z,W,X,Y,Z,aa,ab,ac int64
ad=m.G0
g=ad-16
m.G0=g
ae= *_i32(a,uint32(l0)+28)
if ae!=2{goto i
}
i=l0+48
f= *(*int32)(unsafe.Add(a,_consts[28]))
ah=int32(*_u8(a,uint32(l0)+56))
if ah==8{goto j
}
r=f
k:if r==0{goto l
}
an= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,an+20,0,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=g+16
return
i:A=2
Fn11502(m,A,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
ag=m.ExcPending
if ag==0{goto b
}
a:return
c:s=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap==4{goto m
}
aq=Fn11526(m,s,g+8,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto f
}
H=0
Fn11503(m,9,2,H,H,s)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
j:if f==0{goto c
}
ai= *_i32(a,uint32(i))
j= *_i32(a,uint32(ai)+16)
if j==f{goto c
}
aj=int32(*_u8(a,uint32(f)+16))
if aj&1!=0{goto n
}
E=j
o:k= *_i32(a,uint32(E)+8)
F=base.B2i32(k==f)
if k==f{l=F
goto d
}
if k!=0{E=k
goto o
}
l=F
d:G=l
p:if G!=0{goto c
}
al= *(*int32)(unsafe.Add(a,_consts[28]))
r=al
goto k
n:B= *_i32(a,uint32(j)+312)
if B==0{goto q
}
ak= *_i32(a,uint32(j)+328)
p=ak
q=B-1
r:C= *_i32(a,uint32(p))
D=base.B2i32(C==f)
if C==f{l=D
goto d
}
if q!=0{p=p+4
q=q-1
goto r
}
l=D
goto d
q:G=0
goto p
l:Fn11503(m,9,1,0,18,i)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:I= *_i32(a,uint32(i))
J=I-8
n= *_i32(a,uint32(J))
if n==0{goto s
}
t=0
if n==t{u=t
goto g
}
au= *_i32(a,uint32(n)+256)
if au==1{u=t
goto g
}
av= *_i32(a,uint32(n)+628)
u=av
g:L= *_i32(a,uint32(I-4))
d= *_i32(a,uint32(J))
e= *_i64(a,uint32(g)+8)
if 90300<=u{goto t
}
R=base.I32_wrap_i64(e)
aF=m.G0
c=aF-48
m.G0=c
x= -1
aG=Fn36688(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<0{o=x
goto e
}
aI= *_i32(a,uint32(d)+768)
S= *_i32(a,uint32(aI)+36)
if S==0{goto u
}
if R<0{goto v
}
*_i32(a,uint32(c)+24)=L
ac=4294967300
*_i64(a,uint32(c)+16)=ac
*_i32(a,uint32(c)+36)=R
*_i64(a,uint32(c)+28)=ac
y=Fn36661(m,d,S,c+12,c+8,c+16,2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if y==0{goto w
}
aM= *_i32(a,uint32(y)+28)
T=aM
x:Fn36628(m,y)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(c)+12)
if T!=1{goto y
}
U=aO
z:o=U
e:m.G0=c+48
V=o
A:if V==0{goto B
}
*_i32(a,uint32(l1)+8)=2
goto b
m:aP= *_i64(a,uint32(s))
*_i64(a,uint32(g)+8)=aP
goto f
s:K=0
Fn13876(m,K,9048890,K)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
t:aw=m.G0
b=aw-48
m.G0=b
N= -1
ax=Fn36688(m,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<0{w=N
goto h
}
az= *_i32(a,uint32(d)+768)
O= *_i32(a,uint32(az)+40)
if O==0{goto C
}
*_i32(a,uint32(b)+24)=L
*_i64(a,uint32(b)+16)=4294967300
z=8
*_i64(a,uint32(b)+28)=z
W=56
X=65280
Y=40
Z=16711680
aa=24
ab=4278190080
*_i64(a,uint32(b)+40)=e<<(uint(W)%64)|e&X<<(uint(Y)%64)|(e&Z<<(uint(aa)%64)|e&ab<<(uint(z)%64))|(int64(uint64(e)>>(uint(z)%64))&ab|int64(uint64(e)>>(uint(aa)%64))&Z|(int64(uint64(e)>>(uint(Y)%64))&X|int64(uint64(e)>>(uint(W)%64))))
*_i32(a,uint32(b)+36)=b+40
v=Fn36661(m,d,O,b+12,b+8,b+16,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if v==0{goto D
}
aC= *_i32(a,uint32(v)+28)
P=aC
E:Fn36628(m,v)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+12)
if P!=1{goto F
}
Q=aE
G:w=Q
h:m.G0=b+48
V=w
goto A
C: *_i32(a,uint32(b))=9393087
Fn36713(m,d,8615297,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
w=N
goto h
D:P=7
goto E
F:Q= -1
goto G
u: *_i32(a,uint32(c))=8897244
Fn36713(m,d,8615297,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
o=x
goto e
v:Fn36713(m,d,8960598,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
o=x
goto e
w:T=7
goto x
y:U= -1
goto z
B: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5651(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,f,v,ae,g,af,h,w,p,d,i,ag,x,ah,q,r int32
var y,z,A,j,B,k,C,ai,s,D,E,aj,ak,F,G,al int32
var am,an,H,I,ao,ap,b,aq,l,ar,J,as,n,at,K,L int32
var au,av,aw,N,ax,ay,O,az,aA,P,Q,aB,aC,aD,R,aE int32
var aF,aG,aH,S,T,t,aI,aJ,o,aK,aL,aM,U,V,W,X int32
var aN,aO,Y,aP,aQ,aR,aS,c,Z,aT,aU,u,e,aV,aW,aa int32
var aX,ab,aY,ac,aZ int32
ad=m.G0
f=ad-16
m.G0=f
v= *_i32(a,uint32(l0)+28)
if 2<=uint32(v){goto n
}
if v==0{goto f
}
h=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==8{goto o
}
F=w
p:if F&255==1{goto f
}
G= *(*int32)(unsafe.Add(a,_consts[29]))
if G==0{goto q
}
am= *_i32(a,uint32(G)+4)
Fn11503(m,4,1,am+20,0,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=f+16
return
n:Fn11502(m,0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
af=m.ExcPending
if af==0{goto b
}
a:return
r:ac=0
Fn13876(m,ac,8505735,ac)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
g:if b!=0{goto s
}
Z=0
t:if Z!=0{goto u
}
*_i32(a,uint32(l1)+8)=3
goto b
f:H= *(*int32)(unsafe.Add(a,_consts[30]))
I=0
Fn10898(m,I,8192,9042920,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if H==0{goto r
}
ap= *_i32(a,uint32(H-16))
b=ap
goto g
o:p= *_i32(a,uint32(h))
d= *(*int32)(unsafe.Add(a,_consts[29]))
if d==0{s=p
goto h
}
i= *_i32(a,uint32(p)+16)
if i==d{s=p
goto h
}
ag=int32(*_u8(a,uint32(d)+16))
if ag&1!=0{goto v
}
A=i
w:j= *_i32(a,uint32(A)+8)
B=base.B2i32(j==d)
if j==d{k=B
goto d
}
if j!=0{A=j
goto w
}
k=B
d:C=k
x:if C==0{goto y
}
ai= *_i32(a,uint32(h))
s=ai
h:D= *_i32(a,uint32(s-16))
if D!=0{b=D
goto g
}
E=0
Fn13876(m,E,9048978,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
y:ak=int32(*_u8(a,uint32(l0)+56))
F=ak
goto p
v:x= *_i32(a,uint32(i)+312)
if x==0{goto z
}
ah= *_i32(a,uint32(i)+328)
q=ah
r=x-1
A:y= *_i32(a,uint32(q))
z=base.B2i32(y==d)
if y==d{k=z
goto d
}
if r!=0{q=q+4
r=r-1
goto A
}
k=z
goto d
z:C=0
goto x
q:Fn11503(m,9,1,0,19,h)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
s:aq=m.G0
l=aq-16
m.G0=l
ar= *_i32(a,uint32(b)+260)
J=ar-4
if 3<=uint32(J){goto B
}
switch J{case 0,2:goto C
default:}
e:aG=Fn36714(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
S=int32(*_u8(a,uint32(b)+275))
if aG!=0{goto D
}
t=1
*_i32(a,uint32(b)+260)=t
if S&t==0{goto i
}
aI=Fn36647(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{c=t
goto c
}
i:o=Fn36648(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if o==0{goto j
}
aL= *_i32(a,uint32(o)+28)
if aL!=1{goto j
}
Fn36628(m,o)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c=0
c:m.G0=l+16
Z=c
goto t
k:c=1
goto c
B:Fn36713(m,b,8545051,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto k
C:n=1
at=99
K= *_i32(a,uint32(b)+820)
L=K+5
au=Fn36699(m,L,b)
a=m.M
if au!=0{goto E
}
av= *_i32(a,uint32(b)+812)
aw= *_i32(a,uint32(b)+820)
*_u8(a,uint32(av+aw))=uint8(at)
*_i32(a,uint32(b)+828)=L
*_i32(a,uint32(b)+824)=K+1
N=0
F:if N<0{c=n
goto c
}
ax=Fn36709(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<0{c=n
goto c
}
O= *_i32(a,uint32(b)+320)
if O==0{goto e
}
az= *_i32(a,uint32(O))
if az==0{goto e
}
aA=83
P= *_i32(a,uint32(b)+820)
Q=P+5
aB=Fn36699(m,Q,b)
a=m.M
if aB!=0{goto G
}
aC= *_i32(a,uint32(b)+812)
aD= *_i32(a,uint32(b)+820)
*_u8(a,uint32(aC+aD))=uint8(aA)
*_i32(a,uint32(b)+828)=Q
*_i32(a,uint32(b)+824)=P+1
R=0
H:if R<0{c=n
goto c
}
aE=Fn36709(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<0{c=n
goto c
}
goto e
E:N= -1
goto F
G:R= -1
goto H
D:T=1
if S&T!=0{c=T
goto c
}
*_i32(a,uint32(b)+260)=1
goto i
j:U= *_i32(a,uint32(b)+888)
if U!=0{goto I
}
J:Fn36628(m,o)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto k
I:V= *_i32(a,uint32(b)+884)
W=V+U-1
X=int32(*_u8(a,uint32(W)))
if X==10{goto K
}
Y=V
L: *_i32(a,uint32(l))=Y
Fn36630(m,b+228,8635152,l)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+884)
aR= *_i32(a,uint32(b)+888)
*_u8(a,uint32(aQ+aR-1))=uint8(X)
goto J
K:aN=0
*_u8(a,uint32(W))=uint8(aN)
aO= *_i32(a,uint32(b)+884)
Y=aO
goto L
u:if b==0{goto M
}
aT= *_i32(a,uint32(b)+892)
if aT==0{goto N
}
aU= *_i32(a,uint32(b)+884)
u=aU
l:e=Fn5583(m,u)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(f))=e+20
Fn10898(m,0,2,8628983,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aa= *_i32(a,uint32(e)+4)
if aa&64!=0{goto m
}
aX= *_i32(a,uint32(e))
ab=aX-1
*_i32(a,uint32(e))=ab
if ab!=0{goto m
}
if aa&128!=0{goto O
}
Fn11415(m,e)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
m: *_i32(a,uint32(l1)+8)=2
goto b
M:u=9775526
goto l
N:u=9722635
goto l
O:Fn38023(m,e)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,X,b,D,E,q,g,r,h,s,Y,Z,t,F,G,H int32
var k,l,aa,ab,ac,I,ad,u,ae,J,K,c,af,L,ag,ah int32
var ai,e,aj,i,ak,al,am,an,ao,v,ap,aq,ar,w,as,N int32
var x,O,n,o,P,at,au,Q,y,R,z,p,av,j,aw,ax int32
var ay,az,S,aA,aB,A,aC,aD,T,aE,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,U,aS,aT,B,aU,aV,V,aW,aX int32
var d int32
var W,aY,aZ,C,a0 int64
_,_,_=ar,aL,aY
f=0
X=m.G0
b=X-112
m.G0=b
D=9439202
E=int32(*_u8(a,uint32(l2)))
if E!=0{goto m
}
H=D
n:k=H
l=0
d:aa=Fn37838(m,l)
a=m.M
ab=int32(*_u8(a,uint32(k)))
ac=Fn37838(m,ab)
a=m.M
if aa-ac!=0{d=f
goto b
}
I=int32(*_u8(a,uint32(l3)))
if I==97{goto o
}
u=0
*_i32(a,uint32(b)+104)=u
*_i32(a,uint32(b)+100)=u
ae=Fn37997(m,l2)
a=m.M
J=2
if I==119{goto p
}
K=u
q:c=Fn5850(m,l2,ae,b+104,J,K,b+100)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if c==0{goto r
}
e=Fn11470(m,1,32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i=Fn11437(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=0
*_u8(a,uint32(i)+24)=uint8(al)
*_i64(a,uint32(i)+16)=8241983623310344196
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
*_i32(a,uint32(e)+12)=c
*_i32(a,uint32(e))=i
am= *_i32(a,uint32(b)+104)
*_i32(a,uint32(e)+20)=am
an=int32(*_u8(a,uint32(l3)))
switch an-114{case 0:goto s
default:case 5:goto g
}
t:aR= *_i32(a,uint32(c)+16)
U=0
aS=Fn5825(m,c+20,aR,U,l4,U,b+108)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!= -1{goto u
}
B= *_i32(a,uint32(b)+108)
if B==0{goto c
}
if l4&2!=0{goto v
}
*_i32(a,uint32(b)+32)=B
Fn11194(m,l0,l1,l4,16,8635152,b+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+108)
V=aV
w:Fn11415(m,V)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:Fn9400(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=0
b:m.G0=b+112
return d
m:q=l2+1
g=D
r=6
h=E
x:s=int32(*_u8(a,uint32(g)))
if s==0{k=g
l=h
goto d
}
if r==0{k=g
l=h
goto d
}
if h!=s{goto y
}
z:t=1
F=g+t
G=int32(*_u8(a,uint32(q)))
if G!=0{q=q+t
g=F
r=r-t
h=G
goto x
}
H=F
goto n
y:Y=Fn37838(m,h)
a=m.M
Z=Fn37838(m,s)
a=m.M
if Y!=Z{k=g
l=h
goto d
}
goto z
o:if l4&2!=0{d=f
goto b
}
Fn11194(m,l0,l1,l4,36,9032125,0)
a=m.M
ad=m.ExcPending
if ad==0{d=f
goto b
}
a:return 0
p:K=J
goto q
r:if l4&2!=0{d=f
goto b
}
L= *_i32(a,uint32(b)+100)
if L==0{goto h
}
ag= *_i32(a,uint32(b)+104)
if ag!=0{goto h
}
*_i32(a,uint32(b)+20)=L
*_i32(a,uint32(b)+16)=l2
Fn11194(m,l0,l1,l4,19,9523925,b+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=f
goto b
h: *_i32(a,uint32(b))=l2
Fn11194(m,l0,l1,l4,61,9586853,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=f
goto b
g:v=0
ap=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if ap!=1{j=v
goto e
}
aq=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if aq&8!=0{j=v
goto e
}
ar=27992512
W= *_i64(a,uint32(c)+8)
if W==0{goto A
}
C=W
B:w= *(*int32)(unsafe.Add(a,_consts[33]))
as= *(*int32)(unsafe.Add(a,_consts[34]))
N= *_i32(a,uint32(w+(as|base.I32_wrap_i64(C))<<2))
if N== -1{goto C
}
x=N+w
O= *_i32(a,uint32(x)+24)
if O==c{z=x
goto i
}
n=x
o=O
D:a0= *_i64(a,uint32(n)+16)
if a0!=C{goto f
}
if o==0{goto f
}
P= *_i32(a,uint32(o)+16)
at= *_i32(a,uint32(c)+16)
if P!=at{goto f
}
au=Fn37983(m,o+20,c+20,P)
a=m.M
if au==0{z=n
goto i
}
f:Q= *_i32(a,uint32(n)+12)
if Q== -1{goto E
}
y=Q+w
R= *_i32(a,uint32(y)+24)
if R!=c{n=y
o=R
goto D
}
z=y
i:p=z
j:if p==0{j=v
goto e
}
av= *_i32(a,uint32(p))
j=av
e:aw=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if aw!=1{goto k
}
if j!=0{goto F
}
G:if l4&2!=0{goto c
}
Fn11194(m,l0,l1,l4,37,8407131,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
s:ao=int32(*_u8(a,uint32(l3)+1))
if ao!=43{goto t
}
goto g
A:aY=Fn13772(m,c)
a=m.M
aZ= *_i64(a,uint32(c)+8)
C=aZ
goto B
C:p=0
goto j
E:p=0
goto j
k:az= *_i32(a,uint32(e)+12)
S=0
aA=Fn5840(m,az,S,S,l4,b+96,b+108)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA== -1{goto H
}
aF= *_i32(a,uint32(b)+96)
aG=int32(*_u8(a,uint32(aF)+269))
if aG&1==0{goto l
}
aH=Fn5895(m,b+96)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!= -1{goto l
}
aJ= *_i32(a,uint32(b)+108)
if aJ==0{goto c
}
aK= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+80)=aK+20
aL=Fn13850(m,b+108,0,9062486,b+80)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if l4&2==0{goto I
}
J:aP= *_i32(a,uint32(b)+108)
Fn11415(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto c
F:ax=int32(*_u8(a,uint32(j)+268))
if ax&128!=0{goto k
}
goto G
H:A= *_i32(a,uint32(b)+108)
if A==0{goto c
}
if l4&2!=0{goto K
}
*_i32(a,uint32(b)+48)=A
Fn11194(m,l0,0,l4,21,8635152,b+48)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+108)
T=aD
L:Fn11415(m,T)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
K:T=A
goto L
l:d=e
goto b
I:aN= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+64)=aN
Fn11194(m,l0,l1,l4,21,8635152,b- -64)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto J
u:d=e
goto b
v:V=B
goto w
}
func Fn5891(m*base.Module,l0 int32)int32{a:=m.M
var j,az,e,aA,aB,R,t,S,u,v,aC,T,aD,g,w,U int32
var V,W,x,k,y,l,z,aE,aF,A,X,Y,Z,p,q,aG int32
var aH,aI,aa,aJ,ab,h,ac,B,C,D,ad,ae,af,E,ag,F int32
var o,aK,ah,aL,aM,n,f,aN,aO,aP,G,ai,aQ,aR,aS,aj int32
var aT,d,ak,H,aU,b,aV,aW,aX,aY,al,aZ,a0,I,a1,a2 int32
var a3,am,a4,a5,a6,an,a7,J,a8,ao,K,ap,r,s,aq,a9 int32
var ba,ar,L,as,N,O,P,bb,bc,bd,at,be,bf,bg,au,bh int32
var bi,bj,av,bk,i,aw,bl,bm,bn,bo,bp,bq,ax,br,bs,bt int32
var bu,bv,bw,bx,c int32
var ay,by,bz,Q,bA int64
_,_=bn,by
j=0
az=m.G0
e=az-32
m.G0=e
aA= *(*int32)(unsafe.Add(a,_consts[36]))
if base.B2i32(aA!=j)==0{c=j
goto b
}
aB= *(*int32)(unsafe.Add(a,_consts[37]))
if aB==0{c=j
goto b
}
R= *(*int32)(unsafe.Add(a,_consts[38]))
if R!=0{g=R
goto d
}
t=0
S= *(*int32)(unsafe.Add(a,_consts[36]))
if S==t{g=t
goto d
}
u=S
p:v= *_i32(a,uint32(u)+12)
if v!=0{goto q
}
r:T= *_i32(a,uint32(u)+32)
if T!=0{u=T
goto p
}
g=t
d:if g==0{c=j
goto b
}
w= *_i32(a,uint32(g)+16)
if uint32(w)<7{c=j
goto b
}
U=g+20
V=9439202
W=int32(*_u8(a,uint32(U)))
if W!=0{goto s
}
Z=V
t:p=Z
q=0
e:aG=Fn37838(m,q)
a=m.M
aH=int32(*_u8(a,uint32(p)))
aI=Fn37838(m,aH)
a=m.M
aa=aG-aI
aJ= *(*int32)(unsafe.Add(a,_consts[39]))
if aJ==0{goto h
}
if aa!=0{goto h
}
ab= *(*int32)(unsafe.Add(a,_consts[40]))
h= *_i32(a,uint32(ab)+16)
if uint32(w-7)<uint32(h){goto f
}
ac=ab+20
B=0
if h==B{F=B
goto i
}
C=g+27
D=ac
ad=h
u:ae=int32(*_u8(a,uint32(C)))
af=int32(*_u8(a,uint32(D)))
if ae==af{goto v
}
F=ae-af
i:if F!=0{goto f
}
o=Fn11462(m,(h+28)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(o)+16)=h
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ah=o+20
if h!=0{goto w
}
x:aL=0
*_u8(a,uint32(ah+h))=uint8(aL)
aM= *(*int32)(unsafe.Add(a,_consts[39]))
d=o
ak=aM
y:H=ak+40
aU= *_i32(a,uint32(l0)+16)
b=Fn5849(m,l0+20,aU,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u8(a,uint32(b)+20))
if aW==47{goto z
}
ay= *_i64(a,uint32(b)+8)
if ay==0{goto A
}
Q=ay
B:J= *_i32(a,uint32(H)+16)
a8= *_i32(a,uint32(H)+12)
ao= *_i32(a,uint32(J+(a8|base.I32_wrap_i64(Q))<<2))
if ao== -1{goto C
}
K=ao+J
ap= *_i32(a,uint32(K)+24)
if ap==b{N=K
goto j
}
r=K
s=ap
D:bA= *_i64(a,uint32(r)+16)
if bA!=Q{goto g
}
if s==0{goto g
}
aq= *_i32(a,uint32(s)+16)
a9= *_i32(a,uint32(b)+16)
if aq!=a9{goto g
}
ba=Fn37983(m,s+20,b+20,aq)
a=m.M
if ba==0{N=r
goto j
}
g:ar= *_i32(a,uint32(r)+12)
if ar== -1{goto E
}
L=ar+J
as= *_i32(a,uint32(L)+24)
if as!=b{r=L
s=as
goto D
}
N=L
j:O=N
k:if O==0{goto l
}
*_i32(a,uint32(e)+16)=d
*_i32(a,uint32(e)+20)=b
P=Fn13852(m,0,9199108,e+16)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(b)+4))
if bc&64!=0{goto m
}
bd= *_i32(a,uint32(b))
at=bd-1
*_i32(a,uint32(b))=at
if at!=0{goto m
}
Fn11415(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
m:bf=int32(*_u8(a,uint32(d)+4))
if bf&64!=0{c=P
goto b
}
bg= *_i32(a,uint32(d))
au=bg-1
*_i32(a,uint32(d))=au
if au!=0{c=P
goto b
}
Fn11415(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=P
b:m.G0=e+32
return c
F:aD= *_i32(a,uint32(v)+104)
g=aD
goto d
q:aC=int32(*_u8(a,uint32(v)))
if aC!=1{goto F
}
goto r
s:x=g+21
k=V
y=6
l=W
G:z=int32(*_u8(a,uint32(k)))
if z==0{p=k
q=l
goto e
}
if y==0{p=k
q=l
goto e
}
if l!=z{goto H
}
I:A=1
X=k+A
Y=int32(*_u8(a,uint32(x)))
if Y!=0{x=x+A
k=X
y=y-A
l=Y
goto G
}
Z=X
goto t
H:aE=Fn37838(m,l)
a=m.M
aF=Fn37838(m,z)
a=m.M
if aE!=aF{p=k
q=l
goto e
}
goto I
c:aw= *(*int32)(unsafe.Add(a,_consts[41]))
bl=Fn37997(m,aw)
a=m.M
*_i32(a,uint32(e)+8)=58
*_i32(a,uint32(e)+12)=aw
bm= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(e)+4)=bm
*_i32(a,uint32(e))=i
bn=Fn13850(m,e+28,bl+4097,8607017,e)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=int32(*_u8(a,uint32(i)+4))
if bp&64!=0{goto n
}
bq= *_i32(a,uint32(i))
ax=bq-1
*_i32(a,uint32(i))=ax
if ax!=0{goto n
}
Fn11415(m,i)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
n:bs= *_i32(a,uint32(l0)+16)
bt= *_i32(a,uint32(e)+28)
bu=Fn10882(m,l0+20,bs,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(e)+28)
Fn11415(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
c=bu
goto b
f:n=0
f=Fn5851(m,U,w,n,1,n)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if f==0{c=n
goto b
}
aO=int32(*_u8(a,uint32(l0)+20))
if aO!=46{i=f
goto c
}
aP= *_i32(a,uint32(f)+16)
G=0
ai=Fn5892(m,f+20,aP,G,G,G)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ai!=0{d=f
ak=ai
goto y
}
aR=int32(*_u8(a,uint32(f)+4))
if aR&64!=0{c=n
goto b
}
aS= *_i32(a,uint32(f))
aj=aS-1
*_i32(a,uint32(f))=aj
if aj!=0{c=n
goto b
}
Fn11415(m,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=n
goto b
h:if aa!=0{c=j
goto b
}
goto f
v:E=1
ag=ad-E
if ag!=0{C=C+E
D=D+E
ad=ag
goto u
}
F=B
goto i
a:return 0
w:base.MemoryCopy(m,ah,ac,h)
goto x
l:bi=int32(*_u8(a,uint32(b)+4))
if bi&64!=0{i=d
goto c
}
bj= *_i32(a,uint32(b))
av=bj-1
*_i32(a,uint32(b))=av
if av!=0{i=d
goto c
}
Fn11415(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
i=d
goto c
z:aX= *_i32(a,uint32(b)+16)
aY=Fn13251(m,H,b+21,aX-1)
a=m.M
if aY==0{goto l
}
al=20
aZ= *_i32(a,uint32(d)+16)
a0= *_i32(a,uint32(b)+16)
I=Fn13786(m,9439202,7,d+al,aZ,b+al,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(b)+4))
if a2&64!=0{goto o
}
a3= *_i32(a,uint32(b))
am=a3-1
*_i32(a,uint32(b))=am
if am!=0{goto o
}
Fn11415(m,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
o:a5=int32(*_u8(a,uint32(d)+4))
if a5&64!=0{c=I
goto b
}
a6= *_i32(a,uint32(d))
an=a6-1
*_i32(a,uint32(d))=an
if an!=0{c=I
goto b
}
Fn11415(m,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=I
goto b
A:by=Fn13772(m,b)
a=m.M
bz= *_i64(a,uint32(b)+8)
Q=bz
goto B
C:O=0
goto k
E:O=0
goto k
}
func Fn5953(m*base.Module,l0 int32){a:=m.M
var t,u,Z,f,v,d,aa,w,g,x,b,y,z,ab,A,o int32
var B,C,h,D,E,ac,i,F,G,ad,H,I,ae,p,J,j int32
var q,e,af,K,L,N,k,ag,O,P,c,Q,r,ah,R,l int32
var S,T,s,U,V,ai,n,W,X,aj,Y,ak int32
t=0
u= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(l0)+4)
if Z!=0{j=t
q=u
for{e=l0+j
af= *_i32(a,uint32(e+1596))
K=0
L=1
N=e+12
k= *_i32(a,uint32(N))
*_i32(a,uint32(e+8))=af^(K-q&L)&-1727483681^int32(uint32(k&2147483646|q&-2147483648)>>(uint(L)%32))
if base.B2i32(j==904)==K{ag= *_i32(a,uint32(e+1600))
O=1
P= *_i32(a,uint32(e+16))
*_i32(a,uint32(N))=ag^(0-k&O)&-1727483681^int32(uint32(P&2147483646|k&-2147483648)>>(uint(O)%32))
j=j+8
q=P
continue
}
break
break
}
c=e-896
Q= -396
r=k
for{ah= *_i32(a,uint32(c))
R=0
l=1
S= -1727483681
T=c+912
s= *_i32(a,uint32(T))
U=2147483646
V= -2147483648
*_i32(a,uint32(c+908))=ah^(R-r&l)&S^int32(uint32(s&U|r&V)>>(uint(l)%32))
ai= *_i32(a,uint32(c+4))
n= *_i32(a,uint32(c+916))
*_i32(a,uint32(T))=ai^(R-s&l)&S^int32(uint32(n&U|s&V)>>(uint(l)%32))
W=c+8
X=Q+2
if X!=0{c=W
Q=X
r=n
continue
}
break
break
}
aj= *_i32(a,uint32(W))
Y=1
ak= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c+916))=aj^(0-n&Y)&-1727483681^int32(uint32(ak&2147483646|n&-2147483648)>>(uint(Y)%32))
}else{f=t
v=u
for{d=l0+f
aa= *_i32(a,uint32(d+1596))
w=d+12
g= *_i32(a,uint32(w))
x=1
*_i32(a,uint32(d+8))=aa^int32(uint32(g&2147483646|v&-2147483648)>>(uint(x)%32))^(0-g&x)&-1727483681
if f==904{break
}
ae= *_i32(a,uint32(d+1600))
p= *_i32(a,uint32(d+16))
J=1
*_i32(a,uint32(w))=ae^int32(uint32(p&2147483646|g&-2147483648)>>(uint(J)%32))^(0-p&J)&-1727483681
f=f+8
v=p
continue
break
}
b=d-896
y= -396
z=g
for{ab= *_i32(a,uint32(b))
A=b+912
o= *_i32(a,uint32(A))
B=2147483646
C= -2147483648
h=1
D=0
E= -1727483681
*_i32(a,uint32(b+908))=ab^int32(uint32(o&B|z&C)>>(uint(h)%32))^(D-o&h)&E
ac= *_i32(a,uint32(b+4))
i= *_i32(a,uint32(b+916))
*_i32(a,uint32(A))=ac^int32(uint32(i&B|o&C)>>(uint(h)%32))^(D-i&h)&E
F=b+8
G=y+2
if G!=0{b=F
y=G
z=i
continue
}
break
break
}
ad= *_i32(a,uint32(F))
H= *_i32(a,uint32(l0)+8)
I=1
*_i32(a,uint32(b+916))=ad^int32(uint32(H&2147483646|i&-2147483648)>>(uint(I)%32))^(0-H&I)&-1727483681
}
*_i32(a,uint32(l0))=0
return
}
func Fn7402(m*base.Module,l0 int32){a:=m.M
var S,b,j,c,y,k,f,z,l,T,n,U,V,A,W,o int32
var B,C,D,g,X,Y,Z,aa,E,ab,F,p,G,q,r,h int32
var s,H,t,ac,u,ad,ae,I,af,v,J,K,L,i,ag,ah int32
var ai,aj,N,ak,al,O,am,an,w,ao,ap,aq,ar,d,as,at int32
var P,au,av,x,aw,ax,ay,az,e,aA,aB,Q,aC,aD,aE,aF int32
var R int64
_,_,_,_=U,Y,ad,ah
S=m.G0
b=S-96
m.G0=b
R=0
*_i64(a,uint32(b)+88)=R
*_i64(a,uint32(b)+80)=R
j= -128
c=0
e:y= *_i32(a,uint32(j)+uint32(_consts[42]))
if y==0{p=c
goto b
}
k= *_i32(a,uint32(y))
if k==0{p=c
goto b
}
f=Fn37997(m,k)
a=m.M
if c!=0{goto f
}
n=f
g:U=Fn13743(m,b+88,n,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
A= *_i32(a,uint32(b)+88)
W= *_i32(a,uint32(A)+16)
o=n
B=A
C=W
h:if f!=0{goto i
}
j:D= *_i32(a,uint32(b)+88)
*_i32(a,uint32(D)+16)=o
g=o+1
X= *_i32(a,uint32(b)+92)
if uint32(X)<=uint32(g){goto k
}
E=D
l:ab=32
*_u8(a,uint32(E+g+19))=uint8(ab)
F= *_i32(a,uint32(b)+88)
*_i32(a,uint32(F)+16)=g
p=F
b:G=j+4
if G!=0{j=G
c=p
goto e
}
q= -384
m:r= *_i32(a,uint32(q)+uint32(_consts[43]))
if r!=0{goto n
}
o:O=q+12
if O!=0{q=O
goto m
}
Fn9005(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+68)=9066992
*_i32(a,uint32(b)+64)=8467359
Fn9007(m,2,b- -64)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
w= *_i32(a,uint32(b)+88)
if w!=0{goto p
}
*_i32(a,uint32(b)+36)=8926596
*_i32(a,uint32(b)+32)=8554881
Fn9007(m,2,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q:x= *_i32(a,uint32(b)+80)
if x!=0{goto r
}
*_i32(a,uint32(b)+4)=8926596
*_i32(a,uint32(b))=8554850
Fn9007(m,2,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
s:Fn9008(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn11006(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
m.G0=b+96
return
f:z= *_i32(a,uint32(c)+16)
l=z+f
T= *_i32(a,uint32(b)+92)
if uint32(l)<uint32(T){o=l
B=c
C=z
goto h
}
n=l
goto g
a:return
i:base.MemoryCopy(m,B+C+20,k,f)
goto j
k:Y=Fn13743(m,b+88,g,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+88)
E=aa
goto l
n:h=Fn37997(m,r)
a=m.M
s= *_i32(a,uint32(b)+80)
if s!=0{goto t
}
u=h
u:ad=Fn13743(m,b+80,u,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
I= *_i32(a,uint32(b)+80)
af= *_i32(a,uint32(I)+16)
v=u
J=I
K=af
v:if h!=0{goto w
}
x:L= *_i32(a,uint32(b)+80)
*_i32(a,uint32(L)+16)=v
i=v+1
ag= *_i32(a,uint32(b)+84)
if uint32(ag)<=uint32(i){goto y
}
N=L
z:ak=32
*_u8(a,uint32(N+i+19))=uint8(ak)
al= *_i32(a,uint32(b)+80)
*_i32(a,uint32(al)+16)=i
goto o
t:H= *_i32(a,uint32(s)+16)
t=H+h
ac= *_i32(a,uint32(b)+84)
if uint32(t)<uint32(ac){v=t
J=s
K=H
goto v
}
u=t
goto u
w:base.MemoryCopy(m,J+K+20,r,h)
goto x
y:ah=Fn13743(m,b+80,i,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+80)
N=aj
goto z
p:ao= *_i32(a,uint32(w)+16)
ap=0
*_u8(a,uint32(w+ao)+20)=uint8(ap)
*_i32(a,uint32(b)+48)=8554881
aq= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+52)=aq+20
Fn9007(m,2,b+48)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d= *_i32(a,uint32(b)+88)
if d!=0{goto A
}
B: *_i32(a,uint32(b)+92)=0
goto q
A:as=int32(*_u8(a,uint32(d)+4))
if as&64!=0{goto c
}
at= *_i32(a,uint32(d))
P=at-1
*_i32(a,uint32(d))=P
if P!=0{goto c
}
Fn11415(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c: *_i32(a,uint32(b)+88)=0
goto B
r:aw= *_i32(a,uint32(x)+16)
ax=0
*_u8(a,uint32(x+aw)+20)=uint8(ax)
*_i32(a,uint32(b)+16)=8554850
ay= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+20)=ay+20
Fn9007(m,2,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e= *_i32(a,uint32(b)+80)
if e!=0{goto C
}
D: *_i32(a,uint32(b)+84)=0
goto s
C:aA=int32(*_u8(a,uint32(e)+4))
if aA&64!=0{goto d
}
aB= *_i32(a,uint32(e))
Q=aB-1
*_i32(a,uint32(e))=Q
if Q!=0{goto d
}
Fn11415(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d: *_i32(a,uint32(b)+80)=0
goto D
}
func Fn7827(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,N,O,P,b,Q,R,S,o,z,T,p,U,A,q,B int32
var V,C,W,X,f,k,c,e,d,D,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,j,aj,ak,al,am,an,ao,E,ap,aq,ar int32
var as,at,au,r,l,s,av,F,G,t,H,n,aw,ax,I,ay int32
var az,g,h,i,aA,J,u,v,K,L,w,x int32
var aB,aC,aD,aE,aF,aG int64
y=0
N=m.G0
O=m.G4
if N-O<65536{goto e
}
P=m.G0
b=P-144
m.G0=b
Q=int32(*_u8(a,uint32(l0)+8))
*_i32(a,uint32(b)+44)=b+48
if Q!=7{goto f
}
S= *_i32(a,uint32(l0))
o= *_i32(a,uint32(S)+24)
if o==0{goto c
}
z=Fn11465(m,o,32,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+80)=z
p=o<<5
if p!=0{goto g
}
h:Fn13516(m,l2+100,b+80)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
A= *_i32(a,uint32(b)+80)
q= *_i32(a,uint32(l0))
B= *_i32(a,uint32(q)+20)
if B==0{w=y
x=A
goto d
}
V= *_i32(a,uint32(q)+8)
C=l2+72
W= *_i32(a,uint32(l2)+104)
X= *_i32(a,uint32(q)+16)
f=X
k=0
c=y
e=A
d=p
D=B
i:Y=int32(*_u8(a,uint32(f+8)))
if Y!=0{goto j
}
J=k
u=c
v=e
K=d
k:L=D-1
if L!=0{f=f+(32-V<<2&16)
k=J
c=u
e=v
d=K
D=L
goto i
}
w=u
x=v
d: *_i32(a,uint32(l1)+20)=w
*_i32(a,uint32(l1)+16)=x
c:m.G0=b+144
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+32)=8913584
Fn7818(m,l2,8635152,b+32)
a=m.M
R=m.ExcPending
if R==0{goto c
}
a:return
g:base.MemoryFill(m,z,int32(0),p)
goto h
j:Z= *_i32(a,uint32(l2)+56)
if Z!=0{w=c
x=e
goto d
}
*_i32(a,uint32(b)+16)=k
aa=Fn11088(m,b+48,20,8444882,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 20<=uint32(aa){goto l
}
m:Fn13516(m,C,b+44)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
aB= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+120)=aB
aC= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(b)+112)=aC
aD= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(b)+104)=aD
aE= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(b)+96)=aE
aF= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(b)+88)=aF
aG= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(b)+80)=aG
Fn7822(m,f,b+140,23386656,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l2)+56)
if ae!=0{g=c
h=e
i=d
goto b
}
Fn7822(m,f,b+136,23386704,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l2)+56)
if ag!=0{g=c
h=e
i=d
goto b
}
ah= *_i32(a,uint32(b)+140)
ai= *_i32(a,uint32(b)+136)
j=Fn7866(m,ah,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if j==0{goto n
}
an= *_i32(a,uint32(j)+8)
if an!=0{goto o
}
au= *_i32(a,uint32(j))
r=au
p:l=(r+3)&-4+12
if uint32(d-c)<uint32(l){goto q
}
t=e
H=d
r:n=c+t
aw= *_i32(a,uint32(b)+140)
*_i32(a,uint32(n)+4)=aw
ax= *_i32(a,uint32(b)+136)
I=12
*_i32(a,uint32(n))=r+I
*_i32(a,uint32(n)+8)=ax
ay= *_i32(a,uint32(j)+12)
*_i32(a,uint32(b)+96)=ay
Fn7822(m,f,n+I,b+80,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g=c+l
h=t
i=H
b:Fn13519(m,C)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
J=k+1
u=g
v=h
K=i
goto k
l: *_i64(a,uint32(b)+48)=32772479204551781
goto m
n:ak= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b))=ak
al= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+4)=al
Fn7818(m,l2,9032230,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
g=c
h=e
i=d
goto b
o:ao= *_i32(a,uint32(f))
E=Fn13251(m,ao,9147760,4)
a=m.M
if E==0{goto s
}
aq= *_i32(a,uint32(j)+8)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,E,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l2)+56)
if at==0{r=ar
goto p
}
g=c
h=e
i=d
goto b
s:Fn7818(m,l2,8913607,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=c
h=e
i=d
goto b
q:s=Fn11467(m,e,2,l,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
F=l<<1+d
G=F-c
if G!=0{goto t
}
u: *_i32(a,uint32(W)+8)=s
t=s
H=F
goto r
t:base.MemoryFill(m,c+s,int32(0),G)
goto u
}
func Fn8800(m*base.Module,l0 int32)int32{a:=m.M
var J,g,f,w,K,L,b,N,n,x,h,c,d,s,y,i int32
var o,z,A,O,P,j,p,t,k,u,B,C,Q,D,R,S int32
var T,E,U,V,F,e,G,W,X,q,Y,Z,l,aa,H,ab int32
var ac,r,v int32
var I int64
J=m.G0
g=J-32
m.G0=g
f= *_i32(a,uint32(l0)+16)
w= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(w-3)<uint32(f){goto i
}
b=Fn11465(m,2,f,24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+16)=f<<1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
n=b+20
if f!=0{goto j
}
F=0
*_u8(a,uint32(n))=uint8(F)
e=F
G=n
k:I=1
if uint64(base.I64_extend_i32_u(f)<<(uint(I)%64)|I-base.I64_extend_i32_u(e))<4097{goto l
}
W=int32(*_u8(a,uint32(b)+4))
if W&64!=0{goto e
}
X= *_i32(a,uint32(b))
if X!=1{goto e
}
q=Fn11467(m,b,1,e,24)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i64(a,uint32(q)+8)=0
*_i32(a,uint32(q)+16)=e
Z= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=Z& -513
r=q
c: *_i32(a,uint32(r)+16)=e
v=r
f:m.G0=g+32
return v
i: *_i32(a,uint32(g))=w
Fn13880(m,8581402,g)
a=m.M
K=m.ExcPending
if K==0{L= *(*int32)(unsafe.Add(a,_consts[51]))
v=L
goto f
}
a:return 0
j:x=0
h=x
c=x
d=0
m:s=h+(l0+20)
y=f-h
i=Fn37901(m,0,s,y)
a=m.M
if i<0{t=h
k=c
u=d
goto g
}
if 2<=uint32(i){goto n
}
o=int32(*_u8(a,uint32(s)))
switch o-10{case 0,25,26,28,30,31,32,49,50,52,53,81,82,83,84,86,113,114,115,116:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,27,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,51,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,85,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112:j=c
p=d
goto b
case 24,29:goto o
default:}
if o!=255{j=c
p=d
goto b
}
d:P=92
*_u8(a,uint32(c+n))=uint8(P)
j=c+1
p=d
b: *_u8(a,uint32(j+n))=uint8(o)
t=h
k=j+1
u=p
g:B=t+1
if uint32(B)<uint32(f){h=B
c=k
d=u
goto m
}
C=b+20
Q=0
*_u8(a,uint32(C+k))=uint8(Q)
D= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(k)<=uint32(D+1){e=k
G=C
goto k
}
*_i32(a,uint32(g)+16)=D
Fn13880(m,8581346,g+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(b)+4))
if S&64!=0{goto h
}
T= *_i32(a,uint32(b))
E=T-1
*_i32(a,uint32(b))=E
if E!=0{goto h
}
Fn11415(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h:V= *(*int32)(unsafe.Add(a,_consts[51]))
v=V
goto f
n:if i!=0{goto p
}
q:t=h+i-1
k=c+i
u=d
goto g
p:base.MemoryCopy(m,c+n,s,i)
goto q
o:if d==0{goto r
}
O=int32(*_u8(a,uint32(d)))
if O!=o{goto d
}
j=c
p=0
goto b
r:z=1
A=Fn37982(m,s+z,o,y-z)
a=m.M
if A==0{goto d
}
j=c
p=A
goto b
l:r=b
goto c
e:l=Fn11462(m,(e+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l)+16)=e
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
H=e+1
if H!=0{goto s
}
t:ab=int32(*_u8(a,uint32(b)+4))
if ab&64!=0{r=l
goto c
}
ac= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ac-1
r=l
goto c
s:base.MemoryCopy(m,l+20,G,H)
goto t
}
func Fn8837(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,f,g,d,h,i,c,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int64
_,_,_,_,_,_,_,_,_,_,_,_,_=k,o,r,u,x,A,D,G,J,N,Q,T,W
e=m.G0
b=e-352
m.G0=b
f=Fn11219(m,l0,b+208)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f!=0{goto b
}
d=Fn13257(m,26)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
Fn13265(m,d)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
c=4
*_i32(a,uint32(b)+200)=c
*_i32(a,uint32(b)+184)=c
*_i32(a,uint32(b)+168)=c
*_i32(a,uint32(b)+152)=c
*_i32(a,uint32(b)+136)=c
*_i32(a,uint32(b)+120)=c
ay= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+192)=ay
az= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+176)=az
aA=int64(*_u32(a,uint32(b)+232))
*_i64(a,uint32(b)+160)=aA
aB= *_i64(a,uint32(b)+224)
*_i64(a,uint32(b)+144)=aB
aC=int64(*_u32(a,uint32(b)+236))
*_i64(a,uint32(b)+128)=aC
aD=int64(*_u32(a,uint32(b)+240))
*_i64(a,uint32(b)+112)=aD
aE= *_i64(a,uint32(b)+248)
*_i32(a,uint32(b)+104)=c
*_i64(a,uint32(b)+96)=aE
*_i32(a,uint32(b)+88)=c
*_i32(a,uint32(b)+72)=c
*_i32(a,uint32(b)+56)=c
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+24)=c
aF= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+80)=aF
aG= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+64)=aG
aH= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+48)=aH
aI= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+32)=aI
aJ=int64(*_i32(a,uint32(b)+264))
*_i64(a,uint32(b)+16)=aJ
aK= *_i64(a,uint32(b)+272)
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=aK
j= *_i32(a,uint32(l1))
k=Fn13302(m,j,b+192)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l1))
o=Fn13302(m,n,b+176)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l1))
r=Fn13302(m,q,b+160)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l1))
u=Fn13302(m,t,b+144)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1))
x=Fn13302(m,w,b+128)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l1))
A=Fn13302(m,z,b+112)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l1))
D=Fn13302(m,C,b+96)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1))
G=Fn13302(m,F,b+80)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
J=Fn13302(m,I,b- -64)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1))
N=Fn13302(m,L,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l1))
Q=Fn13302(m,P,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1))
T=Fn13302(m,S,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
W=Fn13302(m,V,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l1))
Fn13292(m,Y,8438497,3,b+192)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1))
Fn13292(m,aa,8699406,3,b+176)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l1))
Fn13292(m,ac,8972887,4,b+160)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1))
Fn13292(m,ae,8807834,5,b+144)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1))
Fn13292(m,ag,9016816,3,b+128)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l1))
Fn13292(m,ai,9019853,3,b+112)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1))
Fn13292(m,ak,8438469,4,b+96)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l1))
Fn13292(m,am,8872313,4,b+80)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l1))
Fn13292(m,ao,8929893,5,b- -64)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l1))
Fn13292(m,aq,8929620,5,b+48)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1))
Fn13292(m,as,8929883,5,b+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l1))
Fn13292(m,au,8869383,7,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l1))
Fn13292(m,aw,8572928,6,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c:m.G0=b+352
return
a:return
b: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn9017(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,X,i,b,Y,w,Z,aa,ab,ac,o,ad,x,p,y,j int32
var k,z,ae,af,A,q,B,r,d,C,D,ag,E,F,s,G int32
var ah,H,l,I,c,ai,aj,g,J,K,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,t,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,L,N,aL,h,O,aM,e,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,P,aW,aX,aY,Q,aZ,f,n,a0,R int32
var a1,a2,a3,S,a4,a5,a6,a7,a8,T,a9,ba,bb,bc,bd,be int32
var U,bf int32
var V,bg,bh,u,bi,bj,W int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aa,ac,am,ao,aq,at,av,aB,aE,aH,aJ,aO,aS,a1,a5,bb
_,_=bd,bg
v=0
X=m.G0
i=X-16
m.G0=i
b=Fn11437(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
w=b+20
if l1!=0{goto j
}
k:Z=0
*_u8(a,uint32(l1+w))=uint8(Z)
aa=Fn11840(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=28089216
V= *_i64(a,uint32(b)+8)
if V==0{goto l
}
u=V
m:o= *(*int32)(unsafe.Add(a,_consts[52]))
ad= *(*int32)(unsafe.Add(a,_consts[53]))
x= *_i32(a,uint32(o+(ad|base.I32_wrap_i64(u))<<2))
if x== -1{goto n
}
p=x+o
y= *_i32(a,uint32(p)+24)
if y==b{r=p
goto f
}
j=p
k=y
o:bi= *_i64(a,uint32(j)+16)
if bi!=u{goto c
}
if k==0{goto c
}
z= *_i32(a,uint32(k)+16)
ae= *_i32(a,uint32(b)+16)
if z!=ae{goto c
}
af=Fn37983(m,k+20,b+20,z)
a=m.M
if af==0{r=j
goto f
}
c:A= *_i32(a,uint32(j)+12)
if A== -1{goto p
}
q=A+o
B= *_i32(a,uint32(q)+24)
if B!=b{j=q
k=B
goto o
}
r=q
f:d=r
g:if d==0{goto d
}
C=int32(*_u8(a,uint32(d)+8))
if C==10{goto q
}
E=d
F=C
r:if F&255!=7{goto d
}
s= *_i32(a,uint32(E))
G= *_i32(a,uint32(s)+20)
if G==0{goto d
}
ah= *_i32(a,uint32(s)+16)
H=v
l=v
I=G
c=ah
s:ai=int32(*_u8(a,uint32(s)+8))
if ai&4!=0{goto t
}
aj= *_i32(a,uint32(c)+24)
bj= *_i64(a,uint32(c)+16)
g=aj
J=l
W=bj
K=c+32
u:ak=int32(*_u8(a,uint32(c)+8))
if ak==0{goto e
}
al= *(*int32)(unsafe.Add(a,_consts[54]))
if al==0{goto v
}
w:aq=Fn10962(m,9582906,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn37997(m,l0)
a=m.M
at=Fn10962(m,l0,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn10962(m,9575806,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if g!=0{goto x
}
*_i64(a,uint32(i))=W
Fn9004(m,8442292,i)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h:aE=Fn10962(m,9165774,2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[54]))
if aG==0{goto y
}
aJ=Fn10962(m,9611024,4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
z:L=int32(*_u8(a,uint32(c)+8))
if L==10{goto A
}
h=c
O=L
B:switch O&255-6{case 0:goto C
case 1:goto D
default:}
Q=Fn13655(m,h)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=Q
n=Q
E:a0= *(*int32)(unsafe.Add(a,_consts[54]))
if a0==0{goto F
}
S=n+20
a4=Fn37997(m,S)
a=m.M
a5=Fn10962(m,S,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
i:if f==0{goto b
}
a7=int32(*_u8(a,uint32(f)+4))
if a7&64!=0{goto b
}
a8= *_i32(a,uint32(f))
T=a8-1
*_i32(a,uint32(f))=T
if T!=0{goto b
}
Fn11415(m,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
b:ba= *(*int32)(unsafe.Add(a,_consts[54]))
if ba==0{goto G
}
bd=Fn10962(m,9843598,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
e:U=I-1
if U!=0{H=g
l=J
I=U
c=K
goto s
}
d:Fn11415(m,b)
a=m.M
bf=m.ExcPending
if bf==0{m.G0=i+16
return
}
a:return
j:base.MemoryCopy(m,w,l0,l1)
goto k
l:bg=Fn13772(m,b)
a=m.M
bh= *_i64(a,uint32(b)+8)
u=bh
goto m
n:d=0
goto g
p:d=0
goto g
q:D= *_i32(a,uint32(d))
ag=int32(*_u8(a,uint32(D)+16))
E=D+8
F=ag
goto r
t:g=H
J=l+1
W=base.I64_extend_i32_u(l)
K=c+16
goto u
v:am=Fn10962(m,9337670,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn10962(m,9358268,14)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto w
x:t=g+20
ax= *(*int32)(unsafe.Add(a,_consts[54]))
if ax==0{goto H
}
aA=Fn37997(m,t)
a=m.M
aB=Fn10962(m,t,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto h
H:ay= *_i32(a,uint32(g)+16)
Fn9018(m,t,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto h
y:aH=Fn10962(m,9358068,19)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto z
C:aY= *_i32(a,uint32(h))
f=0
n=aY
goto E
D:aM= *(*int32)(unsafe.Add(a,_consts[54]))
if aM==0{goto I
}
Fn13856(m,h)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
A:N= *_i32(a,uint32(c))
aL=int32(*_u8(a,uint32(N)+16))
h=N+8
O=aL
goto B
I:e=Fn13853(m,h)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn10962(m,9342169,5)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(e)+16)
Fn9018(m,e+20,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn10962(m,9342182,6)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*_u8(a,uint32(e)+4))
if aU&64!=0{goto b
}
aV= *_i32(a,uint32(e))
P=aV-1
*_i32(a,uint32(e))=P
if P!=0{goto b
}
Fn11415(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
F:R= *_i32(a,uint32(n)+16)
if R==0{goto J
}
Fn9018(m,n+20,R)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto i
J:a1=Fn10962(m,9339023,15)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto i
G:bb=Fn10962(m,9782698,11)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto e
goto e
}
func Fn9204(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,X,b,h,Y,s,Z,aa,k,ab,ac,ad,ae,t,u,v int32
var w,x,af,y,ag,l,ah,ai,aj,ak,z,A,B,al,n,C int32
var D,E,am,an,o,F,p,ao,G,ap,aq,H,I,J,K,c int32
var d,e,f,ar,g,L,q,N,as,at,au,av,O,P,aw,i int32
var ax,ay,az,aA,Q,R,S,aB,aC,T,aD int32
var aE,aF,U,aG,V,r,W,aH int64
j=0
X=m.G0
b=X-32
m.G0=b
*_i64(a,uint32(b)+16)=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-6)<=4294967291{goto m
}
s=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==9{goto n
}
o:t=1
u= *(*int32)(unsafe.Add(a,_consts[1]))
if u!=0{goto p
}
v=9
q:if u!=0{goto r
}
w=14
s:c=s
d=v
e=w
f=t
b:Fn11503(m,d,f,0,e,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d:m.G0=b+32
return
e:Fn11185(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if q!=0{goto t
}
O= *(*int32)(unsafe.Add(a,_consts[55]))
if O!=0{i=O
goto f
}
P=Fn11243(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=P
i=P
f:U= *_i64(a,uint32(b)+16)
if U<=0{goto g
}
ax=Fn11225(m,y,U,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if 0<=ax{goto g
}
Fn11186(m,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aG= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=aG
Fn10898(m,0,2,8782800,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
h: *_i64(a,uint32(b)+24)=4294967295
q=L
N=1
goto e
c:if o==0{q=g
N=F
goto e
}
L=g
goto h
u:g=0
goto c
m:Fn11502(m,2,5)
a=m.M
Y=m.ExcPending
if Y==0{c=j
d=1
e=j
f=j
goto b
}
a:return
i:x=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af==9{goto v
}
w:z= *(*int32)(unsafe.Add(a,_consts[1]))
if z!=0{goto x
}
A=9
y:if z!=0{goto z
}
B=14
A:c=x
d=A
e=B
f=2
goto b
n:aa= *(*int32)(unsafe.Add(a,_consts[56]))
k= *_i32(a,uint32(s))
ab= *_i32(a,uint32(k)+16)
if aa==ab{goto i
}
ac= *(*int32)(unsafe.Add(a,_consts[57]))
ad= *_i32(a,uint32(k)+16)
if ac==ad{goto i
}
Fn11510(m,1,8987137,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto o
p:v=t
goto q
r:w=0
goto s
j:al= *_i32(a,uint32(l)+20)
if h==2{goto B
}
n=l0+80
C=int32(*_u8(a,uint32(l0)+88))
if C!=4{goto C
}
aE= *_i64(a,uint32(n))
*_i64(a,uint32(b)+24)=aE
o=0
k:F=0
if uint32(h)<4{g=F
goto c
}
p=l0+96
ao=int32(*_u8(a,uint32(l0)+104))
if ao==4{goto D
}
G=4
ap=Fn11526(m,p,b+16,G)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto l
}
c=p
d=9
e=0
f=G
goto b
v:y= *_i32(a,uint32(k)+20)
ag= *(*int32)(unsafe.Add(a,_consts[56]))
l= *_i32(a,uint32(x))
ah= *_i32(a,uint32(l)+16)
if ag==ah{goto j
}
ai= *(*int32)(unsafe.Add(a,_consts[57]))
aj= *_i32(a,uint32(l)+16)
if ai==aj{goto j
}
Fn11510(m,2,8987137,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto w
x:A=1
goto y
z:B=0
goto A
B:L=0
goto h
E:E=3
am=Fn11526(m,n,b+24,E)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto F
}
o=0
goto k
C:D=1
if C!=D{goto E
}
*_i64(a,uint32(b)+24)=0
o=1
goto k
F:c=n
d=9
e=D
f=E
goto b
l:H=5
if h!=H{g=0
goto c
}
I=l0+112
J=9
K=int32(*_u8(a,uint32(l0)+120))
if K==J{g=I
goto c
}
if K==1{goto u
}
c=I
d=J
e=15
f=H
goto b
D:aF= *_i64(a,uint32(p))
*_i64(a,uint32(b)+16)=aF
goto l
t:at= *(*int32)(unsafe.Add(a,_consts[58]))
au=Fn13505(m,q,8450230,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
i=au
goto f
g:Q= -1
V=4026531840
r= *_i64(a,uint32(b)+24)
if uint64(V)<=uint64(r){goto G
}
W=r
H:if r<0{goto I
}
R=base.I32_wrap_i64(W)
J:if N!=0{goto K
}
S=R
L:aB=Fn11230(m,y,al,S,b+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto M
}
aH=int64(*_u32(a,uint32(b)+12))
*_i64(a,uint32(l1))=aH
T=4
N: *_i32(a,uint32(l1)+8)=T
Fn11186(m,i)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto d
G:W=V
goto H
I:R=Q
goto J
K:S=Q
goto L
M:T=2
goto N
}
func Fn9294(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,ar,c,D,as,w,at,au,E,F,av,j,x,aw,ax,G int32
var H,ay,f,az,y,aA,I,aB,aC,J,aD,z,A,K,l,d int32
var n,L,N,O,P,Q,R,e,S,T,aE,g,U,V,k,o int32
var W,X,Y,Z,aF,aG,b,p,q,aa,r,aH,aI,aJ,aK,ab int32
var aL,h,aM,i,ac,ad,s,t,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,aN int32
var ao,ap,aO,u,aP,B,C,aq int64
v=0
ao=0
ar=m.G0
c=ar-16
m.G0=c
*_i64(a,uint32(c)+8)=ao
D= *_i32(a,uint32(l0)+28)
if D&-2!=2{goto k
}
w=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==6{goto l
}
E=1
F=Fn11520(m,w,E)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if F==0{af=w
ag=E
goto d
}
j=F
m:x=l0- -64
aw=int32(*_u8(a,uint32(l0)+72))
if aw==6{goto n
}
G=2
H=Fn11520(m,x,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if H==0{af=x
ag=G
goto d
}
f=H
o:if D==2{goto p
}
y=l0+80
aA=int32(*_u8(a,uint32(l0)+88))
if aA==4{goto q
}
I=3
aB=Fn11526(m,y,c+8,I)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{ah=y
ai=I
aj=0
goto e
}
aO= *_i64(a,uint32(c)+8)
u=aO
r:if u<0{goto s
}
C=u
t:J= *_i32(a,uint32(j)+16)
if uint64(C)<=uint64(base.I64_extend_i32_u(J)){aq=C
z=J
goto f
}
u:Fn11511(m,3,9526658,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c:m.G0=c+16
return
g:Fn11503(m,an,al,0,am,ak)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
k:Fn11502(m,2,3)
a=m.M
as=m.ExcPending
if as==0{ak=v
al=v
am=v
an=1
goto g
}
a:return
e:ak=ah
al=ai
am=aj
an=9
goto g
d:ah=af
ai=ag
aj=4
goto e
l:au= *_i32(a,uint32(w))
j=au
goto m
n:ax= *_i32(a,uint32(x))
f=ax
goto o
f:A=j+20
K=base.I32_wrap_i64(aq)
l=A+K
d= *_i32(a,uint32(f)+16)
if d==0{ae=l
goto h
}
n=z-K
if uint32(n)<uint32(d){goto b
}
L=f+20
N=int32(*_u8(a,uint32(L)))
O=int32(*_u8(a,uint32(N)+uint32(_consts[59])))
P=base.I32_extend8_s(O)
Q=int32(*_u8(a,uint32(N)+uint32(_consts[60])))
R=base.I32_extend8_s(Q)
e=Fn37982(m,l,R,n)
a=m.M
if O!=Q{goto v
}
g=0
w:if uint32(e)<uint32(g){goto x
}
U=g
y:if e!=0{goto z
}
V=g
A:if g!=0{goto B
}
k=e
C:if d==1{t=k
goto i
}
if k==0{goto b
}
o=z+A-d
if uint32(o)<uint32(k){goto b
}
W=f+21
X=W+d-2
Y=d-1
Z=int32(*_u8(a,uint32(L+Y)))
aF=int32(*_u8(a,uint32(Z)+uint32(_consts[60])))
aG=int32(*_u8(a,uint32(Z)+uint32(_consts[59])))
b=k
p=e
q=g
D:aa=int32(*_u8(a,uint32(b+Y)))
if base.B2i32(aa!=aF)&base.B2i32(aa!=aG)!=0{goto j
}
if uint32(X)<=uint32(W){t=b
goto i
}
r=21
E:aH=int32(*_u8(a,uint32(r+f)))
aI=int32(*_u8(a,uint32(aH)+uint32(_consts[60])))
aJ=int32(*_u8(a,uint32(r+b-20)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[60])))
if aI!=aK{goto j
}
ab=r+1
if uint32(f+ab)<uint32(X){r=ab
goto E
}
t=b
i:if t!=0{ae=t
goto h
}
b: *_i32(a,uint32(l1)+8)=2
goto c
p:az= *_i32(a,uint32(j)+16)
aq=ao
z=az
goto f
q:ap= *_i64(a,uint32(y))
*_i64(a,uint32(c)+8)=ap
u=ap
goto r
s:aP=int64(*_u32(a,uint32(j)+16))
B=u+aP
*_i64(a,uint32(c)+8)=B
if B<0{goto u
}
C=B
goto t
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(ae-A)
goto c
v:if e!=0{goto F
}
S=n
G:if d==1{goto H
}
T=n
I:aE=Fn37982(m,l,P,T)
a=m.M
g=aE
goto w
F:S=e-l
goto G
H:T=S
goto I
x:U=e
goto y
z:V=U
goto A
B:k=V
goto C
j:if b==p{goto J
}
h=p
K:if b==q{goto L
}
i=q
M:if uint32(h)<uint32(i){goto N
}
ac=i
O:if h!=0{goto P
}
ad=i
Q:if i!=0{goto R
}
s=h
S:if s==0{goto b
}
if uint32(s)<=uint32(o){b=s
p=h
q=i
goto D
}
goto b
J:aL=Fn37982(m,p+1,R,o-b)
a=m.M
h=aL
goto K
L:aM=Fn37982(m,q+1,P,o-b)
a=m.M
i=aM
goto M
N:ac=h
goto O
P:ad=ac
goto Q
R:s=ad
goto S
}
func Fn10633(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,c,i,d,au,av,aw,B,ax,C,D,ay,E,F,j,k int32
var az,l,aA,aB,G,aC,H,I,J,K,aD,e,n,f,aE,aF int32
var aG,L,aH,N,O,aI,P,Q,o,p,aJ,q,aK,aL,R,aM int32
var S,T,U,V,aN,W,aO,b,r,g,aP,aQ,aR,X,aS,Y int32
var Z,aT,aa,ab,s,t,aU,u,aV,aW,ac,aX,ad,ae,af,ag int32
var aY,aZ,v,h,a0,a1,a2,ah,a3,ai,aj,a4,ak,al,w,x int32
var a5,y,a6,a7,am,a8,an,ao,ap,aq,a9,ba,z,ar,as,at int32
var bb int32
var bc,bd,be int64
_,_,_,_,_,_,_,_=av,aA,aF,aK,aQ,aV,a1,a6
A=0
switch l2&3-1{case 0:goto d
case 1:goto e
default:}
f:b= *_i32(a,uint32(l1))
switch l2&12-4{case 0:goto g
default:case 4:goto h
}
if b==0{goto i
}
ba= *_i32(a,uint32(b)+16)
as=b
at=ba
j:bb=0
*_u8(a,uint32(as+at)+20)=uint8(bb)
i:return
b:aO= *_i32(a,uint32(l1))
*_i32(a,uint32(aO)+16)=W
goto f
e:e= *_i32(a,uint32(l1))
if e==0{goto k
}
n= *_i32(a,uint32(e)+16)
if n==0{goto l
}
f=n+1
aE= *_i32(a,uint32(l1)+4)
if uint32(aE)<=uint32(f){goto m
}
N=n
O=e
n:aI=32
*_u8(a,uint32(N+O)+20)=uint8(aI)
P= *_i32(a,uint32(l1))
*_i32(a,uint32(P)+16)=f
Q=P
o=f
o:p=o+12
aJ= *_i32(a,uint32(l1)+4)
if uint32(p)<uint32(aJ){S=p
T=Q
U=o
goto p
}
q=p
q:aK=Fn13743(m,l1,q,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
R= *_i32(a,uint32(l1))
aM= *_i32(a,uint32(R)+16)
S=q
T=R
U=aM
p:V=T+U
aN= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(V)+28)=aN
bd= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(V)+20)=bd
W=S
goto b
d:c= *_i32(a,uint32(l1))
if c==0{goto r
}
i= *_i32(a,uint32(c)+16)
if i==0{goto s
}
d=i+1
au= *_i32(a,uint32(l1)+4)
if uint32(au)<=uint32(d){goto t
}
C=i
D=c
u:ay=32
*_u8(a,uint32(C+D)+20)=uint8(ay)
E= *_i32(a,uint32(l1))
*_i32(a,uint32(E)+16)=d
F=E
j=d
v:k=j+9
az= *_i32(a,uint32(l1)+4)
if uint32(k)<uint32(az){H=k
I=F
J=j
goto w
}
l=k
x:aA=Fn13743(m,l1,l,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
G= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(G)+16)
H=l
I=G
J=aC
w:K=I+J
aD=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
*_u8(a,uint32(K)+28)=uint8(aD)
bc= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(K)+20)=bc
W=H
goto b
r:l=9
goto x
s:F=c
j=A
goto v
t:av=Fn13743(m,l1,d,0)
a=m.M
aw=m.ExcPending
if aw==0{B= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(B)+16)
C=ax
D=B
goto u
}
a:return
k:q=12
goto q
l:Q=e
o=A
goto o
m:aF=Fn13743(m,l1,f,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
L= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(L)+16)
N=aH
O=L
goto n
c:ar= *_i32(a,uint32(l1))
*_i32(a,uint32(ar)+16)=z
as=ar
at=z
goto j
h:if b==0{goto y
}
v= *_i32(a,uint32(b)+16)
if v==0{goto z
}
h=v+1
a0= *_i32(a,uint32(l1)+4)
if uint32(a0)<=uint32(h){goto A
}
ai=b
aj=v
B:a4=32
*_u8(a,uint32(aj+ai)+20)=uint8(a4)
ak= *_i32(a,uint32(l1))
*_i32(a,uint32(ak)+16)=h
al=ak
w=h
C:x=w+10
a5= *_i32(a,uint32(l1)+4)
if uint32(x)<uint32(a5){an=al
ao=x
ap=w
goto D
}
y=x
E:a6=Fn13743(m,l1,y,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
am= *_i32(a,uint32(l1))
a8= *_i32(a,uint32(am)+16)
an=am
ao=y
ap=a8
D:aq=an+ap
a9=int32(*(*uint16)(unsafe.Add(a,_consts[65])))
*_u16(a,uint32(aq)+28)=uint16(a9)
be= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(aq)+20)=be
z=ao
goto c
g:if b==0{goto F
}
r= *_i32(a,uint32(b)+16)
if r==0{goto G
}
g=r+1
aP= *_i32(a,uint32(l1)+4)
if uint32(aP)<=uint32(g){goto H
}
Y=b
Z=r
I:aT=32
*_u8(a,uint32(Z+Y)+20)=uint8(aT)
aa= *_i32(a,uint32(l1))
*_i32(a,uint32(aa)+16)=g
ab=aa
s=g
J:t=s+7
aU= *_i32(a,uint32(l1)+4)
if uint32(t)<uint32(aU){ad=ab
ae=t
af=s
goto K
}
u=t
L:aV=Fn13743(m,l1,u,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ac= *_i32(a,uint32(l1))
aX= *_i32(a,uint32(ac)+16)
ad=ac
ae=u
af=aX
K:ag=ad+af
aY= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(ag)+23)=aY
aZ= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(ag)+20)=aZ
z=ae
goto c
F:u=7
goto L
G:ab=b
s=0
goto J
H:aQ=Fn13743(m,l1,g,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
X= *_i32(a,uint32(l1))
aS= *_i32(a,uint32(X)+16)
Y=X
Z=aS
goto I
y:y=10
goto E
z:al=b
w=0
goto C
A:a1=Fn13743(m,l1,h,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ah= *_i32(a,uint32(l1))
a3= *_i32(a,uint32(ah)+16)
ai=ah
aj=a3
goto B
}
func Fn10653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var F,G,H,b,c,I,J,K,L,N,O,d,k,f,l,P int32
var g,n,Q,o,p,q,R,S,T,U,r,h,V,e,W,X int32
var i,Y,Z,aa,ab,ac,s,ad,ae,af,t,ag,ah,ai,aj,ak int32
var al,u,am,an,v,ao,w,x,y,z,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,A,B,az,aA,aB,aC,aD,aE,aF,aG,j int32
var C,D,E,aH,aI,aJ int64
_,_,_,_,_,_,_,_,_=S,W,Z,ad,ag,aj,am,aB,aF
F=m.G0
G=m.G4
if F-G<65536{goto d
}
H=m.G0
b=H-912
m.G0=b
c= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0))
if I==0{goto e
}
f:if l3== -1{goto g
}
d=l3
h:k=255
if uint32(k)<=uint32(d){goto i
}
f=d
j:l=f<<1
P=0
*_u8(a,uint32(l+(b+400)))=uint8(P)
if d!=0{goto k
}
l:q=c&4
if q!=0{goto m
}
n:r=c&1
if r==0{goto b
}
h=b+128
V=m.G0
e=V-16
m.G0=e
if h!=0{goto o
}
p:m.G0=e+16
aH= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+112)=aH
i=Fn37817(m,b+112,28255244)
a=m.M
if i!=0{goto q
}
ac=0
*_u8(a,uint32(b)+336)=uint8(ac)
b:s=c&16
if s!=0{goto r
}
s:t=c&8
if t!=0{goto t
}
u:if c&32!=0{goto v
}
u=9844351
w: *_i32(a,uint32(b)+388)=l6
am=Fn13849(m,b+392,l5,l6)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b+16))=u
if l4!=0{goto x
}
v=9844351
y: *_i32(a,uint32(b+24))=v
ao= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b+28))=ao
if q!=0{goto z
}
w=9844351
A: *_i32(a,uint32(b))=w
if r!=0{goto B
}
x=9844351
C: *_i32(a,uint32(b)+4)=x
if s!=0{goto D
}
y=9844351
E: *_i32(a,uint32(b)+8)=y
if t!=0{goto F
}
z=9844351
G: *_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b+20))=b+400
ap=Fn13850(m,b+396,0,9732667,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+392)
Fn11415(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(b)+396)
av=Fn11217(m,at,au,ap)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+396)
Fn11415(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
A=0
B=base.B2i32(av==A)
if c&128==A{j=B
goto c
}
az= *_i32(a,uint32(l0)+168)
aA= *_i32(a,uint32(az)+24)
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+168)
aE= *_i32(a,uint32(aD))
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,l0,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
j=B
c:m.G0=b+912
return j
d:base.Wasm_trap_unreachable()
for{}
e:J= *_i32(a,uint32(l0)+168)
K= *_i32(a,uint32(J))
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==1{j=1
goto c
}
goto f
a:return 0
g:O= *_i32(a,uint32(l0+20)+4)
d=O
goto h
i:f=k
goto j
k:g=b+l+398
n=f+1
H:Q=8316
*_u16(a,uint32(g))=uint16(Q)
o=1
p=n-o
if uint32(o)<uint32(p){g=g-2
n=p
goto H
}
goto l
m:R= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+96)=R
S=Fn11088(m,b+378,9,9612256,b+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=0
*_u8(a,uint32(b)+387)=uint8(U)
goto n
o: *_i64(a,uint32(e)+8)=0
W=Fn37745(m,0,1000,e+8)
a=m.M
C= *_i64(a,uint32(e)+8)
D=1000000000
E=base.I64_div_u_s(C,D)
*_i64(a,uint32(h))=E
X=base.I32_div_u_s(base.I32_wrap_i64(C-E*D),int32(1000))
*_i64(a,uint32(h)+8)=base.I64_extend_i32_u(X)
goto p
q:aI= *_i64(a,uint32(i))
Y= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+80)=Y
aJ= *_i64(a,uint32(b)+136)
*_u32(a,uint32(b)+92)=uint32(aJ)
*_i64(a,uint32(b)+84)=base.I64_rotl(aI,int64(32))
Z=Fn11088(m,b+336,29,9607051,b+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=0
*_u8(a,uint32(b)+365)=uint8(ab)
goto b
r: *_i32(a,uint32(b)+64)=l2
ad=Fn11088(m,b+128,199,9612733,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=0
*_u8(a,uint32(b)+327)=uint8(af)
goto s
t: *_i32(a,uint32(b)+48)=l1
ag=Fn11088(m,b+122,5,9612256,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=0
*_u8(a,uint32(b)+127)=uint8(ai)
goto u
v: *_i32(a,uint32(b)+32)=d
aj=Fn11088(m,b+112,6,9612262,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=0
*_u8(a,uint32(b)+118)=uint8(al)
u=b+112
goto w
x:v=l4
goto y
z:w=b+378
goto A
B:x=b+336
goto C
D:y=b+128
goto E
F:z=b+122
goto G
}
func Fn10727(m*base.Module,l0 int32)int32{a:=m.M
var g,D,E,F,c,b,d,G,H,I,J,K,L,p,N,q int32
var O,P,Q,R,r,S,T,U,s,V,W,X,t,h,Y,i int32
var Z,aa,j,u,ab,ac,ad,ae,k,v,l,w,af,ag,ah,ai int32
var aj,ak,al,am,e,an,ao,x,ap,aq,y,ar,z,as,at,au int32
var av,aw,ax,ay,az,aA,n,A,o,B,aB,aC,aD,aE,aF,aG int32
var aH,C,aI,aJ,aK,aL,f int32
var aM,aN,aO,aP,aQ int64
_=aG
g=0
D=m.G0
E=m.G4
if D-E<65536{goto j
}
F=m.G0
c=F-32
m.G0=c
if l0==0{f=g
goto b
}
b= *_i32(a,uint32(l0))
if b==0{f=g
goto b
}
d= *_i32(a,uint32(b))
if d==0{f=g
goto b
}
G= *_i32(a,uint32(b)+28)
if G==0{f=g
goto b
}
H= *_i32(a,uint32(b)+32)
if H==0{f=g
goto b
}
I= *_i32(a,uint32(b)+24)
if I!=3{goto e
}
J=int32(*_u8(a,uint32(b)+653))
K= *_i32(a,uint32(d)+704)
L= *_i32(a,uint32(K))
p=m.T0[L].(func(*base.Module,int32)int32)(m,d+700)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if J==0{goto k
}
if p==1{goto f
}
e:q= *_i32(a,uint32(b)+88)
O= *(*int32)(unsafe.Add(a,_consts[69]))
P= *_i32(a,uint32(q)+556)
Q= *_i32(a,uint32(P)+4)
m.T0[Q].(func(*base.Module,int32,int32,int32,int32))(m,q,2014,9431854,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=0
b:m.G0=c+32
return f
j:base.Wasm_trap_unreachable()
for{}
f:r= *_i32(a,uint32(b)+88)
S= *_i32(a,uint32(r)+556)
T= *_i32(a,uint32(S))
m.T0[T].(func(*base.Module,int32))(m,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s= *_i32(a,uint32(d)+136)
V= *_i32(a,uint32(s)+556)
W= *_i32(a,uint32(V))
m.T0[W].(func(*base.Module,int32))(m,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if t!=1{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[71]))
if h==0{goto c
}
Y= *_i32(a,uint32(h))
if Y==26{goto c
}
aM= *_i64(a,uint32(h)+216)
*_i64(a,uint32(h)+216)=aM+1
c:if t==0{goto d
}
i= *_i32(a,uint32(d)+788)
if i==0{goto d
}
Z= *_i32(a,uint32(i))
if Z==26{goto d
}
aN= *_i64(a,uint32(i)+216)
*_i64(a,uint32(i)+216)=aN+1
d:aa=int32(*_u8(a,uint32(b)+653))
if aa!=1{goto g
}
j= *_i32(a,uint32(b))
u=8
*_i32(a,uint32(c)+20)=u
*_i32(a,uint32(c)+28)= -1
aO= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c)+24)=uint32(aO)
*_i32(a,uint32(c)+16)=c+24
ab= *_i32(a,uint32(j)+860)
ac= *_i32(a,uint32(ab)+52)
aP= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+8)=aP
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,j,c+u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=1{goto g
}
k= *_i32(a,uint32(b)+88)
v= *_i32(a,uint32(k)+556)
l= *_i32(a,uint32(j)+136)
w= *_i32(a,uint32(l)+520)
if w!=0{goto l
}
ah= *_i32(a,uint32(v))
m.T0[ah].(func(*base.Module,int32))(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h:f=0
goto b
a:return 0
k:if p!=4{goto e
}
goto f
m:C= *_i32(a,uint32(d)+136)
aI= *(*int32)(unsafe.Add(a,_consts[72]))
aJ= *_i32(a,uint32(C)+556)
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32,int32,int32,int32))(m,C,2008,9431854,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f=0
goto b
g:aj= *_i32(a,uint32(b)+28)
ak= *_i32(a,uint32(aj)+8)
al= *_i32(a,uint32(d)+864)
am= *_i32(a,uint32(al)+188)
e=m.T0[am].(func(*base.Module,int32)int32)(m,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if e==0{goto m
}
ao= *_i32(a,uint32(b)+28)
x= *_i32(a,uint32(ao)+20)
ap= *_i32(a,uint32(x)+4)
aq= *_i32(a,uint32(ap)+24)
y=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,e,x)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(e)+20)=y
if y==0{goto n
}
aw= *_i32(a,uint32(e)+44)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,e,d,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto o
}
n= *_i32(a,uint32(b)+88)
A= *_i32(a,uint32(n)+556)
o= *_i32(a,uint32(d)+136)
B= *_i32(a,uint32(o)+520)
if B!=0{goto p
}
aD= *_i32(a,uint32(A))
m.T0[aD].(func(*base.Module,int32))(m,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i: *_i32(a,uint32(b)+24)=1
q:aF= *_i32(a,uint32(e)+108)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,e,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto h
l:af= *_i32(a,uint32(v)+4)
m.T0[af].(func(*base.Module,int32,int32,int32,int32))(m,k,w,l+513,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto h
n:z= *_i32(a,uint32(d)+136)
as= *(*int32)(unsafe.Add(a,_consts[72]))
at= *_i32(a,uint32(z)+556)
au= *_i32(a,uint32(at)+4)
m.T0[au].(func(*base.Module,int32,int32,int32,int32))(m,z,2008,9431854,as)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto q
o: *_i32(a,uint32(b)+24)=1
*_i32(a,uint32(e)+4)=2
az= *_i32(a,uint32(b)+52)
aA= *_i32(a,uint32(e)+24)
aQ= *_i64(a,uint32(aA)+32)
*_i64(a,uint32(az)+8)=aQ
f=e
goto b
p:aB= *_i32(a,uint32(A)+4)
m.T0[aB].(func(*base.Module,int32,int32,int32,int32))(m,n,B,o+513,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto i
goto i
}
func Fn10770(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,P,Q,R,t,u,S,d,T,U,v,V,w,W,h,X int32
var Y,x,y,Z,z,aa,i,j,A,b,f,B,c,ab,ac,k int32
var ad,g,C,ae,e,af,ag,ah,D,ai,E,l,aj,ak,n,al int32
var am,o,an,ao,p,ap,aq,q,ar,as,F,at,G,H,au,av int32
var r,aw,ax,I,ay,J,K,L,az,aA,aB,N,aC int32
var O,aD int64
s=0
P=m.G0
Q=m.G4
if P-Q<65536{goto i
}
R=m.G0
m.G0=R-32
t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l0)+32)
S= *_i32(a,uint32(u)+8)
d=m.T0[S].(func(*base.Module,int32,int32)int32)(m,u,16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d!=0{goto j
}
k:N=0
l:aC=m.G0
m.G0=aC+32
return N
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:O=0
*_i64(a,uint32(d)+8)=O
*_i64(a,uint32(d))=O
U= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(d)+4)=U
v= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(l1)+12)
w=112
W= *_i32(a,uint32(v)+8)
h=m.T0[W].(func(*base.Module,int32,int32)int32)(m,v,V*w+w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h==0{goto b
}
Y= *_i32(a,uint32(l1)+12)
x=112
y=Y*x+x
if y!=0{goto m
}
n:Z= *_i32(a,uint32(l1)+12)
z=Z*112
if z!=0{goto o
}
p:aa= *_i32(a,uint32(l1)+12)
if aa!=0{goto q
}
L=0
r: *_i32(a,uint32(d)+12)=L
*_i32(a,uint32(d)+8)=0
*_i32(a,uint32(d))=h
N=d
goto l
b:az= *_i32(a,uint32(d)+4)
aA= *_i32(a,uint32(az)+28)
m.T0[aA].(func(*base.Module,int32))(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto k
m:base.MemoryFill(m,h,int32(0),y)
goto n
o:base.MemoryCopy(m,h,t,z)
goto p
q:i= *(*int32)(unsafe.Add(a,_consts[73]))
j=s
A=s
s:b=h+j
f=b+100
B= *_i32(a,uint32(l0)+32)
c=j+t
ab= *_i32(a,uint32(c+104))
ac= *_i32(a,uint32(B)+8)
k=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,B,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(f))=k
if k==0{goto b
}
g=c+100
C= *_i32(a,uint32(b+104))
if C!=0{goto t
}
u:e= *_i32(a,uint32(c))
if e!=0{goto v
}
w:D=4
ai=int32(*_u8(a,uint32(c+D)))
*_u8(a,uint32(b+D))=uint8(ai)
E=8
aD= *_i64(a,uint32(c+E))
*_i64(a,uint32(b+E))=aD
l= *_i32(a,uint32(c+20))
if l==0{goto c
}
if l==i{goto c
}
aj= *_i32(a,uint32(f))
ak= *_i32(a,uint32(g))
*_i32(a,uint32(b+20))=aj+(l-ak)
c:n= *_i32(a,uint32(c+24))
if n==0{goto d
}
if n==i{goto d
}
al= *_i32(a,uint32(f))
am= *_i32(a,uint32(g))
*_i32(a,uint32(b+24))=al+(n-am)
d:o= *_i32(a,uint32(c+28))
if o==0{goto e
}
if o==i{goto e
}
an= *_i32(a,uint32(f))
ao= *_i32(a,uint32(g))
*_i32(a,uint32(b+28))=an+(o-ao)
e:p= *_i32(a,uint32(c+32))
if p==0{goto f
}
if p==i{goto f
}
ap= *_i32(a,uint32(f))
aq= *_i32(a,uint32(g))
*_i32(a,uint32(b+32))=ap+(p-aq)
f:q= *_i32(a,uint32(c+36))
if q==0{goto g
}
if q==i{goto g
}
ar= *_i32(a,uint32(f))
as= *_i32(a,uint32(g))
*_i32(a,uint32(b+36))=ar+(q-as)
g:F=c+40
at= *_i32(a,uint32(F))
if at==0{goto h
}
G= *_i32(a,uint32(l0)+32)
H=c+80
au= *_i32(a,uint32(H))
av= *_i32(a,uint32(G)+8)
r=m.T0[av].(func(*base.Module,int32,int32)int32)(m,G,au+1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b+40))=r
if r==0{goto b
}
ax= *_i32(a,uint32(H))
I=ax+1
if I==0{goto h
}
ay= *_i32(a,uint32(F))
base.MemoryCopy(m,r,ay,I)
h:J=A+1
K= *_i32(a,uint32(l1)+12)
if uint32(J)<uint32(K){j=j+112
A=J
goto s
}
L=K
goto r
t:ae= *_i32(a,uint32(g))
base.MemoryCopy(m,k,ae,C)
goto u
v:af=int32(*_u8(a,uint32(e)+4))
if af&64==0{goto x
}
y: *_i32(a,uint32(b))=e
*_i32(a,uint32(b+16))=e+20
ah= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b+56))=ah
goto w
x:ag= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ag+1
goto y
}
func Fn11025(m*base.Module,l0 int32){a:=m.M
var f,c,b,p,K,g,d,q,L,r,N,O,P,h,s,t int32
var Q,u,R,S,T,i,v,U,e,V,w,W,X,Y,x,j int32
var Z,y,aa,ab,ac,z,k,ad,l,ae,A,af,ag,ah,ai,n int32
var B,aj,C,ak,D,al,am,an,E,o,F,ao,ap,aq,ar,G int32
var H,as,I,at int32
var au,J,av int64
f=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=0
au= *(*int64)(unsafe.Add(a,_consts[74]))
if au!=3{goto h
}
*_i32(a,uint32(b))=l0+20
Fn14010(m,8635152,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:m.G0=b- -64
return
d: *_i32(a,uint32(b)+20)=G
*_i32(a,uint32(b)+16)=H
Fn14010(m,8605243,c+-48)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
I= *_i32(a,uint32(b)+48)
if I==0{goto c
}
Fn11415(m,I)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
i:aq= *_i32(a,uint32(b)+48)
ar= *_i32(a,uint32(b)+52)
G=aq
H=ar
goto d
h:p=0
K= *_i32(a,uint32(l0)+16)
if K==p{G=f
H=p
goto d
}
g=f
j:d=int32(*_u8(a,uint32(g+(l0+20))))
if uint32((d-32)&255)<=94{goto k
}
J= *(*int64)(unsafe.Add(a,_consts[74]))
if 0<=base.I32_extend8_s(d){goto e
}
if J==2{goto e
}
t= *_i32(a,uint32(b)+48)
if t!=0{goto l
}
m:Fn13748(m,c+-16,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+48)
T= *_i32(a,uint32(b)+52)
i=T
v=S
n: *_i32(a,uint32(b)+52)=i+1
*_u8(a,uint32(i+v))=uint8(d)
b:F=g+1
ao= *_i32(a,uint32(l0)+16)
if uint32(F)<uint32(ao){g=F
goto j
}
goto i
k:q= *_i32(a,uint32(b)+48)
if q!=0{goto o
}
p:Fn13748(m,c+-16,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+48)
P= *_i32(a,uint32(b)+52)
h=P
s=O
q: *_i32(a,uint32(b)+52)=h+1
*_u8(a,uint32(h+s))=uint8(d)
goto b
o:L= *_i32(a,uint32(b)+56)
r= *_i32(a,uint32(b)+52)
if 1<uint32(L-r){h=r
s=q
goto q
}
goto p
a:return
e:if d==10{goto r
}
e= *_i32(a,uint32(b)+48)
if 31<uint32(d){goto f
}
if J!=0{goto f
}
if e!=0{goto s
}
t:Fn13748(m,c+-16,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+48)
Y= *_i32(a,uint32(b)+52)
x=X
j=Y
u: *_i32(a,uint32(b)+52)=j+1
*_u8(a,uint32(x+j))=uint8(d)
goto b
l:Q= *_i32(a,uint32(b)+56)
u= *_i32(a,uint32(b)+52)
if 1<uint32(Q-u){i=u
v=t
goto n
}
goto m
r:av= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+32)=base.I64_rotl(av,int64(32))
Fn14010(m,8605243,c+-32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+52)=0
goto b
f:if e!=0{goto v
}
w:Fn13748(m,c+-16,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+48)
ac= *_i32(a,uint32(b)+52)
z=ab
k=ac
x:ad=30812
*_u16(a,uint32(z+k))=uint16(ad)
l=k+2
*_i32(a,uint32(b)+52)=l
ae=int32(*_u8(a,uint32(int32(uint32(d)>>4))+uint32(_consts[75])))
A= *_i32(a,uint32(b)+48)
if A!=0{goto y
}
z:Fn13748(m,c+-16,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+48)
ai= *_i32(a,uint32(b)+52)
n=ai
B=ah
A: *_i32(a,uint32(b)+52)=n+1
*_u8(a,uint32(n+B))=uint8(ae)
aj=int32(*_u8(a,uint32(d&15)+uint32(_consts[75])))
C= *_i32(a,uint32(b)+48)
if C!=0{goto B
}
g:Fn13748(m,c+-16,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+48)
an= *_i32(a,uint32(b)+52)
E=am
o=an
C: *_i32(a,uint32(b)+52)=o+1
*_u8(a,uint32(E+o))=uint8(aj)
goto b
s:V= *_i32(a,uint32(b)+56)
w= *_i32(a,uint32(b)+52)
if 1<uint32(V-w){x=e
j=w
goto u
}
goto t
v:Z= *_i32(a,uint32(b)+56)
y= *_i32(a,uint32(b)+52)
if 2<uint32(Z-y){z=e
k=y
goto x
}
goto w
y:af= *_i32(a,uint32(b)+56)
if 1<uint32(af-l){n=l
B=A
goto A
}
goto z
B:ak= *_i32(a,uint32(b)+56)
D= *_i32(a,uint32(b)+52)
if 1<uint32(ak-D){E=C
o=D
goto C
}
goto g
goto g
}
func Fn11098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aa,h,b,C,e,k,ab,D,ac,ad,E,F,ae,af,ag,ah int32
var l,ai,n,G,t,u,H,aj,o,f,p,ak,al,I,J,K int32
var am,L,an,ao,N,ap,O,v,P,aq,ar,Q,R,as,q,S int32
var at,T,au,U,i,w,x,g,av,y,aw,ax,z,ay,V,az int32
var r,A,aA,aB,aC,aD,s,aE,aF,aG,c,j,W,aH,aI,X int32
var aJ,B,aK,aL,aM,aN,aO,aP,Y,d int32
var aQ,Z int64
_,_=aC,aO
aa=m.G0
h=aa-16
m.G0=h
b= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(b))
e= *_i32(a,uint32(C)+24)
if e==0{goto j
}
ac= *_i32(a,uint32(b)+8)
if e<=ac{goto k
}
E=e<<3
F= *_i32(a,uint32(b)+4)
ae=int32(*_u8(a,uint32(l0)+16))
if ae&2!=0{goto l
}
ag=Fn11463(m,F,E)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
l=ag
m:if l==0{goto n
}
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=l
ai= *_i32(a,uint32(b))
n=ai
G=l
o:t=0
*_i32(a,uint32(h)+12)=t
*_i32(a,uint32(h)+8)=G
u=h+8
H= *_i32(a,uint32(n)+20)
if H==t{goto f
}
aj= *_i32(a,uint32(n)+16)
o=t
f=aj
p=H-1
p:ak=int32(*_u8(a,uint32(n)+8))
if ak&4!=0{goto q
}
al= *_i32(a,uint32(f)+16)
I=o
J=al
K=f+32
r:am=int32(*_u8(a,uint32(f)+8))
if am==0{goto g
}
L= *_i32(a,uint32(f))
an=int32(*_u8(a,uint32(L)+12))
if an!=1{goto g
}
ao=0
N= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=N+1
ap= *_i32(a,uint32(u))
O=3
v=ap+N<<(uint(O)%32)
*_i32(a,uint32(v))=J
*_u16(a,uint32(v)+6)=uint16(ao)
P= *_i32(a,uint32(L)+4)
aq=P<<10&12288|P&O
*_u16(a,uint32(v)+4)=uint16(aq)
if p!=0{goto h
}
f:ar= *_i32(a,uint32(b)+4)
if l3==0{q= -1
goto c
}
Z= *_i64(a,uint32(l3))
if 2147481<Z{q=2147483647
goto c
}
Q=base.I32_wrap_i64(Z)*1000
R= *_i32(a,uint32(l3)+8)
if R<=0{q=Q
goto c
}
as=base.I32_div_u_s(R+999999,int32(1000000))
q=as+Q
c:S=Fn14047(m,ar,e,q)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if S<0{goto s
}
i=0
if S==i{d=i
goto a
}
if e<=0{d=i
goto a
}
if l2<=0{d=i
goto a
}
w=1
x=6
g=i
t:av= *_i32(a,uint32(b)+4)
y=av+x
aw=int32(*_u16(a,uint32(y)))
if aw==0{c=g
goto d
}
ax= *_i32(a,uint32(b))
z=y-6
ay= *_i32(a,uint32(z))
V=Fn13327(m,ax,base.I64_extend_i32_s(ay))
a=m.M
if V==0{goto u
}
az= *_i32(a,uint32(V))
r=az
v:if r==0{c=g
goto d
}
A=int32(*_u16(a,uint32(y)))
if A&16384!=0{goto w
}
s=l1+g<<4
aE= *_i32(a,uint32(z))
*_i32(a,uint32(s))=aE
aF= *_i32(a,uint32(r)+4)
*_i32(a,uint32(s)+4)=aF
aG= *_i32(a,uint32(r)+8)
*_i32(a,uint32(s)+12)=aG
*_i32(a,uint32(s)+8)=int32(uint32(A)>>10)&12|A&3
c=g+1
d:if w<e{goto x
}
y:if c<=0{d=c
goto a
}
j=l1
W=c
z:aH= *_i32(a,uint32(b))
aI= *_i32(a,uint32(j))
X=Fn13327(m,aH,base.I64_extend_i32_s(aI))
a=m.M
if X==0{goto A
}
aJ= *_i32(a,uint32(X))
B=aJ
B:if B==0{goto e
}
aK=int32(*_u8(a,uint32(B)+4))
if aK&32==0{goto e
}
aL= *_i32(a,uint32(j+8))
if aL==0{goto e
}
aM= *_i32(a,uint32(b))
aN= *_i32(a,uint32(j))
aO=Fn11110(m,aM,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
e:Y=W-1
if Y!=0{j=j+16
W=Y
goto z
}
d=c
a:m.G0=h+16
return d
j:k=0
if l3==k{d=k
goto a
}
aQ= *_i64(a,uint32(l3))
if aQ<=0{goto C
}
D:D=Fn37735(m,l3)
a=m.M
if D!=0{goto E
}
F:d=k
goto a
C:ab= *_i32(a,uint32(l3)+8)
if ab<=0{d=k
goto a
}
goto D
E: *(*int32)(unsafe.Add(a,_consts[76]))=D
goto F
i:d= -1
goto a
k:ad= *_i32(a,uint32(b)+4)
n=C
G=ad
goto o
l:af=Fn38025(m,F,E)
a=m.M
l=af
goto m
b:return 0
n: *_i32(a,uint32(l0)+8)=2
goto i
q:I=o+1
J=o
K=f+16
goto r
h:o=I
f=K
p=p-1
goto p
g:if p==0{goto f
}
goto h
s:T= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(T)<=73{goto G
}
U=1
H: *_i32(a,uint32(l0)+8)=U
goto i
G:au=int32(*_u8(a,uint32(T)+uint32(_consts[77])))
U=au
goto H
u:r=0
goto v
w:aA= *_i32(a,uint32(b))
aB= *_i32(a,uint32(z))
aC=Fn11110(m,aA,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
c=g
goto d
x:if c<l2{w=w+1
x=x+8
g=c
goto t
}
goto y
A:B=0
goto B
}
func Fn11325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,D,E,b,g,o,F,G,H,I,J,p,K,L,f,q int32
var N,r,O,P,Q,R,c,S,k,i,s,l,n,T,t,U int32
var u,V,W,v,j,X,w,x,Y,y,Z,aa,z,ab,ac,ad int32
var ae,af,ag,ah,A,ai,d int32
var aj,ak,al,am,B,e,h int64
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
b=E-80
m.G0=b
g= *_i32(a,uint32(l2)+8)
if l3!=1{goto c
}
o= *_i32(a,uint32(l4))
F=int32(*_u8(a,uint32(o)+8))
if F!=6{goto c
}
G= *_i32(a,uint32(o))
H=Fn11376(m,l1,g,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto c
}
d=0
a:m.G0=b+80
return d
g:base.Wasm_trap_unreachable()
for{}
c:J=int32(*_u8(a,uint32(l2)+7))
if J&8!=0{goto d
}
p= *_i32(a,uint32(g)+16)
if p==7{goto h
}
f= -1
if l3!=2{d=f
goto a
}
if p!=10{d=f
goto a
}
aj= *_i64(a,uint32(g)+20)
ak=int64(*_u16(a,uint32(g+28)))
if aj^7309453737124328563|(ak^29793)!=0{d=f
goto a
}
q= *_i32(a,uint32(l4))
N=int32(*_u8(a,uint32(q)+8))
if N!=6{d=f
goto a
}
r= *_i32(a,uint32(l4)+4)
O=int32(*_u8(a,uint32(r)+8))
if O!=4{d=f
goto a
}
P= *_i32(a,uint32(q))
al=int64(*_u32(a,uint32(P)+16))
am=int64(*_u32(a,uint32(r)))
B=al*am
if base.I32_wrap_i64(int64(uint64(B)>>32))!=0{d=f
goto a
}
if 65535<uint32(base.I32_wrap_i64(B)){d=f
goto a
}
d:Q= *(*int32)(unsafe.Add(a,_consts[36]))
e=0
*_i64(a,uint32(b)+40)=e
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+56)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+72)=e
*_i32(a,uint32(b)+44)=l0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+16)=e
R=60
*_u8(a,uint32(b)+24)=uint8(R)
*_i32(a,uint32(b)+32)=b
c=Fn11465(m,l3,16,48)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
h=0
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c)+32)=h
*_i64(a,uint32(c)+40)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c))=h
*(*int32)(unsafe.Add(a,_consts[78]))=1
*(*int32)(unsafe.Add(a,_consts[36]))=c
*_i32(a,uint32(c)+28)=l3
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+32)=b+32
if l3!=0{goto i
}
*_i32(a,uint32(l1)+8)=1
ab= *_i32(a,uint32(l2)+56)
m.T0[ab].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
j:ad= *(*int32)(unsafe.Add(a,_consts[1]))
if ad!=0{goto k
}
ag= *(*int32)(unsafe.Add(a,_consts[78]))
if ag<2{A=0
goto l
}
Fn13803(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
e:A= -1
l: *(*int32)(unsafe.Add(a,_consts[78]))=0
Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai==0{*(*int32)(unsafe.Add(a,_consts[36]))=Q
d=A
goto a
}
b:return 0
h:K= *_i32(a,uint32(g)+20)
L= *_i32(a,uint32(g+23))
if K^1852991844|(L^1701667182)==0{goto d
}
d= -1
goto a
i:k=l4
i=c+56
s=l3
m:l= *_i32(a,uint32(k))
n= *_i32(a,uint32(l))
T= *_i32(a,uint32(l)+4)
t= *_i32(a,uint32(l)+8)
*_i32(a,uint32(i))=t
*_i32(a,uint32(i-4))=T
*_i32(a,uint32(i-8))=n
if t&65280!=0{goto n
}
o:u=s-1
if u!=0{k=k+4
i=i+16
s=u
goto m
}
*_i32(a,uint32(l1)+8)=1
V= *_i32(a,uint32(l2)+56)
m.T0[V].(func(*base.Module,int32,int32))(m,c,l1)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
v=l3
j=c+57
p:X=int32(*_u8(a,uint32(j)))
if X==0{goto f
}
w=j-9
x= *_i32(a,uint32(w))
Y= *_i32(a,uint32(x))
y=Y-1
*_i32(a,uint32(x))=y
if y!=0{goto f
}
Z= *_i32(a,uint32(w))
Fn13802(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
f:z=v-1
if z!=0{v=z
j=j+16
goto p
}
goto j
n:U= *_i32(a,uint32(n))
*_i32(a,uint32(n))=U+1
goto o
k:Fn13803(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
Fn11968(m)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto e
goto e
}
func Fn11897(m*base.Module,l0 int32)int32{a:=m.M
var o,g,c,h,d,p,e,f,q,r,i,s,j,b,t,u int32
var v,w,k,l,n int32
var x,y,z int64
o= *(*int32)(unsafe.Add(a,_consts[79]))
g= *(*int32)(unsafe.Add(a,_consts[80]))
if uint32(l0)<uint32(g){goto a
}
n=0
b: *(*int32)(unsafe.Add(a,_consts[80]))=l0
return n
a:c=o+l0*28
h=g-l0
c:d= *(*int32)(unsafe.Add(a,_consts[81]))
p=int32(*_u8(a,uint32(c+24)))
if p!=0{goto d
}
v= *_i32(a,uint32(d)+68)
w= *_i32(a,uint32(c+16))
k=v+w*28
e:l=h-1
if l!=0{c=c+28
h=l
goto c
}
n=k
goto b
d:e= *_i32(a,uint32(d)+64)
*_i32(a,uint32(d)+64)=e+1
f= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(e)<uint32(f){goto f
}
*(*int32)(unsafe.Add(a,_consts[82]))=f<<2
r= *_i32(a,uint32(d)+68)
i=Fn11463(m,r,f*112)
a=m.M
s=m.ExcPending
if s!=0{goto g
}
*_i32(a,uint32(d)+68)=i
j=i
h:b=j+e*28
*_i64(a,uint32(b)+12)=4294967295
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+4)= -1
t= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(b)+20)=t
x= *_i64(a,uint32(c))
*_i64(a,uint32(b))=x
y= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=z
u= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+24)=u
k=b
goto e
f:q= *_i32(a,uint32(d)+68)
j=q
goto h
g:return 0
}
func Fn12356(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,O,h,n,u,v,w,f,d,P,x,Q,R,S int32
var T,c,o,U,V,W,X,Y,b,Z,aa,ab,ac,ad,y,ae int32
var z,A,af,ag,B,ah,g,ai,i,aj,j,C,D,ak,al,e int32
var am,p,E,an,ao,k,ap,aq,ar,as,l,at,q,au,av,r int32
var F,aw,ax,ay,s,az,G,aA,H,aB,aC,aD,aE,t,aF,I int32
var aG,J,aH,aI,aJ,aK,aL,aM int32
_=ar
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
m.G0=N-32
*_i32(a,uint32(l0))=l1
O= *_i32(a,uint32(l1)+4)
h=l0+O
n=int32(*_u8(a,uint32(h)+8))
if n!=7{goto k
}
f=h
l:d= *_i32(a,uint32(f))
P= *_i32(a,uint32(d))
if uint32(P)<2{goto m
}
x=Fn13279(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=x
R=int32(*_u8(a,uint32(d)+4))
if R&64!=0{g=x
goto c
}
S= *_i32(a,uint32(d))
*_i32(a,uint32(d))=S-1
T= *_i32(a,uint32(f))
g=T
c:ai= *_i32(a,uint32(l1)+8)
i=Fn12350(m,g,l0+ai,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
C=int32(*_u8(a,uint32(l1)+53))
if C&6!=0{goto n
}
switch C-1{case 0:goto o
default:e=0
case 7:goto p
}
d:am=int32(*_u8(a,uint32(i)+8))
if am!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
E=p+8
an= *_i32(a,uint32(p)+24)
if an==0{k=E
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=E
q:at=int32(*_u8(a,uint32(l1)+27))
if at==0{goto h
}
q= *_i32(a,uint32(l))
au= *_i32(a,uint32(l)+4)
av= *_i32(a,uint32(l1)+12)
r=l0+av
F= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=F
*_i32(a,uint32(r)+4)=au
*_i32(a,uint32(r))=q
if F&65280==0{goto h
}
aw= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aw+1
h:ax=int32(*_u8(a,uint32(l1)+53))
if ax&6==0{goto b
}
ay= *_i32(a,uint32(l1)+32)
s=l0+ay
az=int32(*_u8(a,uint32(s)+9))
if az==0{goto b
}
G= *_i32(a,uint32(s))
aA= *_i32(a,uint32(G))
H=aA-1
*_i32(a,uint32(G))=H
if H!=0{goto b
}
aB= *_i32(a,uint32(s))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:aL= *_i32(a,uint32(l0))
aM=m.G0
m.G0=aM+32
return aL+56
j:base.Wasm_trap_unreachable()
for{}
e:aD=int32(*_u8(a,uint32(l1)+53))
if aD&6==0{goto f
}
aE= *_i32(a,uint32(l1)+32)
t=l0+aE
aF=int32(*_u8(a,uint32(t)+9))
if aF==0{goto f
}
I= *_i32(a,uint32(t))
aG= *_i32(a,uint32(I))
J=aG-1
*_i32(a,uint32(I))=J
if J!=0{goto f
}
aH= *_i32(a,uint32(t))
Fn13802(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
f:aJ=int32(*_u8(a,uint32(l1)+27))
if aJ==0{goto b
}
aK= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aK)+8)=1
goto b
i:if o==8{goto r
}
if uint32(o)<=2{goto s
}
z= *_i32(a,uint32(l1)+8)
A=l0+z
af=int32(*_u8(a,uint32(A)+8))
if af!=0{goto t
}
Fn12090(m,z,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B=28089048
u:Fn12347(m,c,B,l1,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
k:if n!=10{c=h
o=n
goto i
}
u= *_i32(a,uint32(h))
v=u+8
w=int32(*_u8(a,uint32(u)+16))
if w!=7{c=v
o=w
goto i
}
f=v
goto l
m:g=d
goto c
a:return 0
r:U= *_i32(a,uint32(c))
V= *_i32(a,uint32(l1)+8)
Fn12346(m,U,l0+V,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
s:X= *_i32(a,uint32(c)+8)
if X==0{goto v
}
w:b=Fn13254(m)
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
y=ad-1
*_i32(a,uint32(b))=y
if y!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
v:Fn12084(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto w
t:B=A
goto u
n:e=l0+j
goto d
p:D=l0+j
ak=int32(*_u8(a,uint32(D)+8))
if ak!=0{e=D
goto d
}
Fn12090(m,j,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=28089048
goto d
o:e=j
goto d
g:ap= *_i32(a,uint32(l1)+16)
aq= *_i32(a,uint32(ap<<2)+uint32(_consts[84]))
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l=k
goto q
}
func Fn12361(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,c,N,k,O,P,f,v,w,Q,R,g,i,x int32
var y,S,T,b,z,A,U,B,l,V,W,n,X,Y,Z,aa int32
var o,d,ab,ac,j,ad,ae,af,ag,p,C,ah,ai,e,q,aj int32
var ak,al,am,an,ao,h,ap,r,aq,ar,s,D,as,at,au,av int32
var E,aw,ax,ay,t,az,F,aA,G,aB,aC,aD,u,aE,H,aF int32
var I,aG,aH,aI int32
_=an
J=m.G0
K=m.G4
if J-K<65536{goto k
}
L=m.G0
c=L-16
m.G0=c
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
N= *_i32(a,uint32(l1)+4)
k=l0+N
O=int32(*_u8(a,uint32(k)+8))
if O==12{goto l
}
f=k
m:v= *_i32(a,uint32(l1)+8)
w=l0+v
Q=int32(*_u8(a,uint32(w)+8))
if Q==0{goto n
}
g=w
o:i= *_i32(a,uint32(l1)+32)
x=int32(*_u8(a,uint32(l1)+53))
if x&6!=0{goto p
}
switch x-1{case 0:goto q
default:b=0
case 7:goto r
}
d:z=int32(*_u8(a,uint32(f)+8))
if z!=8{goto s
}
B=f
t:l= *_i32(a,uint32(B))
V=int32(*_u8(a,uint32(g)+8))
if V==6{goto u
}
n=Fn13649(m,g)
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
F= *_i32(a,uint32(t))
aA= *_i32(a,uint32(F))
G=aA-1
*_i32(a,uint32(F))=G
if G!=0{goto e
}
aB= *_i32(a,uint32(t))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e:aD= *_i32(a,uint32(l1)+4)
u=l0+aD
aE=int32(*_u8(a,uint32(u)+9))
if aE==0{goto g
}
H= *_i32(a,uint32(u))
aF= *_i32(a,uint32(H))
I=aF-1
*_i32(a,uint32(H))=I
if I!=0{goto g
}
aG= *_i32(a,uint32(u))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g:aI= *_i32(a,uint32(l0))
m.G0=c+16
return aI+56
k:base.Wasm_trap_unreachable()
for{}
l:P= *_i32(a,uint32(k))
f=P
goto m
n:Fn12090(m,v,l0)
a=m.M
R=m.ExcPending
if R==0{g=28089048
goto o
}
a:return 0
p:b=l0+i
goto d
r:y=l0+i
S=int32(*_u8(a,uint32(y)+8))
if S!=0{b=y
goto d
}
Fn12090(m,i,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=28089048
goto d
q:b=i
goto d
f:ab= *_i32(a,uint32(l)+20)
ac= *_i32(a,uint32(ab)+36)
j=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,o,2,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if j!=0{goto v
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
E=av-1
*_i32(a,uint32(d))=E
if E!=0{goto b
}
Fn11415(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
h:Fn12307(m,f,g,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
s:if z!=10{goto h
}
A= *_i32(a,uint32(f))
U=int32(*_u8(a,uint32(A)+16))
if U!=8{goto h
}
B=A+8
goto t
u:W= *_i32(a,uint32(g))
o=W
d=0
goto f
v:ae=int32(*_u8(a,uint32(j)+8))
switch ae-10{case 0:goto w
default:e=j
case 5:goto x
}
y:q= *_i32(a,uint32(c)+8)
if q==0{goto i
}
aj= *_i32(a,uint32(q)+28)
if aj&33554431==0{goto i
}
Fn12358(m,q,e,b,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=e
j:ap=int32(*_u8(a,uint32(l1)+27))
if ap==0{goto c
}
r= *_i32(a,uint32(h))
aq= *_i32(a,uint32(h)+4)
ar= *_i32(a,uint32(l1)+12)
s=l0+ar
D= *_i32(a,uint32(h)+8)
*_i32(a,uint32(s)+8)=D
*_i32(a,uint32(s)+4)=aq
*_i32(a,uint32(s))=r
if D&65280==0{goto c
}
as= *_i32(a,uint32(r))
*_i32(a,uint32(r))=as+1
goto c
w:p= *_i32(a,uint32(j))
C=p+8
ah= *_i32(a,uint32(p)+24)
if ah==0{e=C
goto y
}
Fn12339(m,p,b,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h=C
goto j
x:af=int32(*_u8(a,uint32(l1)+27))
if af==0{goto c
}
ag= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ag)+8)=1
goto c
i:al= *_i32(a,uint32(l1)+16)
am= *_i32(a,uint32(al<<2)+uint32(_consts[84]))
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=e
goto j
}
func Fn12390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var G,H,I,b,r,i,J,K,s,L,f,k,N,O,l,P int32
var Q,R,g,S,T,j,U,V,W,X,Y,t,n,Z,aa,u int32
var ab,v,w,x,ac,ad,c,ae,af,ag,ah,ai,aj,ak,al,h int32
var am,an,y,ao,o,z,ap,aq,d,ar,p,as,at,q,A,au int32
var e,av,B,aw,C,ax,D,ay,E,F,az int32
var aA,aB int64
G=m.G0
H=m.G4
if G-H<65536{goto j
}
I=m.G0
b=I-48
m.G0=b
r=0
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+40)=r
*_i64(a,uint32(b)+32)=0
i= *_i32(a,uint32(l0))
J=int32(*_u8(a,uint32(l1)+8))
if J==6{goto k
}
s=Fn13655(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=s
k=s
l:N= *_i32(a,uint32(i)+20)
O= *_i32(a,uint32(N)+36)
l=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,k,1,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l==0{goto m
}
Y=int32(*_u8(a,uint32(l)+8))
if Y!=15{t=l
goto f
}
*_i32(a,uint32(b)+24)=15
b:n= *_i32(a,uint32(b)+40)
if f==0{goto e
}
Z=int32(*_u8(a,uint32(f)+4))
if Z&64!=0{goto e
}
aa= *_i32(a,uint32(f))
u=aa-1
*_i32(a,uint32(f))=u
if u!=0{goto e
}
Fn11415(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e:v=int32(*_u8(a,uint32(b)+24))
if v!=12{goto n
}
c= *_i32(a,uint32(b)+16)
ae=int32(*_u8(a,uint32(l3)+16))
if ae&1==0{goto g
}
af=int32(*_u8(a,uint32(l2)+8))
if af==10{goto g
}
ag=Fn12370(m,c,l2,b+12,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=ag
c:ar=int32(*_u8(a,uint32(l3)+27))
if ar==0{goto h
}
p= *_i32(a,uint32(d))
as= *_i32(a,uint32(d)+4)
at= *_i32(a,uint32(l3)+12)
q=l4+at
A= *_i32(a,uint32(d)+8)
*_i32(a,uint32(q)+8)=A
*_i32(a,uint32(q)+4)=as
*_i32(a,uint32(q))=p
if A&65280==0{goto h
}
au= *_i32(a,uint32(p))
*_i32(a,uint32(p))=au+1
h:e= *_i32(a,uint32(b)+12)
if e==0{goto d
}
av= *_i32(a,uint32(e))
B=av-1
*_i32(a,uint32(e))=B
if B==0{goto o
}
C= *_i32(a,uint32(e)+4)
if C==26{goto p
}
E=e
F=C
q:if F&-1008!=0{goto d
}
Fn13207(m,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d:m.G0=b+48
return
j:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=t
goto b
k:K= *_i32(a,uint32(l1))
f=0
k=K
goto l
a:return
m:Q= *_i32(a,uint32(i)+20)
R= *_i32(a,uint32(Q)+20)
g=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,k,1,b+32,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if g==b+16{goto r
}
X= *(*int32)(unsafe.Add(a,_consts[1]))
if X==0{t=g
goto f
}
*_i32(a,uint32(b)+24)=15
goto b
r:T=int32(*_u8(a,uint32(g)+8))
if T!=10{goto b
}
j= *_i32(a,uint32(g))
U= *_i32(a,uint32(j))
if U!=1{goto b
}
aA= *_i64(a,uint32(j)+8)
V= *_i32(a,uint32(j)+16)
*_i32(a,uint32(g)+8)=V
*_i64(a,uint32(g))=aA
Fn11458(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
n:w=28089048
if v==15{d=w
goto c
}
x=0
Fn13876(m,x,8522529,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn13803(m,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=w
goto c
g:if n==0{goto i
}
ai= *_i32(a,uint32(n)+28)
if ai&33554431==0{goto i
}
aj=Fn12401(m,n,c,l2,b+12,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=aj
goto c
i:al=int32(*_u8(a,uint32(l2)+8))
if al!=10{goto s
}
if c==l2{d=c
goto c
}
y= *_i32(a,uint32(l2))
ao= *_i32(a,uint32(y))
o=y
z=ao+1
t: *_i32(a,uint32(o))=z
ap=int32(*_u8(a,uint32(c)+9))
if ap!=0{goto u
}
v: *_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=o
d=c
goto c
s:h=Fn11437(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(h))=111669149697
*_i32(a,uint32(h)+24)=0
an= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=778
aB= *_i64(a,uint32(l2))
*_i32(a,uint32(l2))=h
*_i32(a,uint32(h)+16)=an
*_i64(a,uint32(h)+8)=aB
o=h
z=2
goto t
u:aq= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=aq
goto v
o:Fn13802(m,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
p:ax=int32(*_u8(a,uint32(e)+17))
if ax&2==0{goto d
}
D= *_i32(a,uint32(e)+8)
ay= *_i32(a,uint32(D)+4)
E=D
F=ay
goto q
}
func Fn12658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var am,an,ao,ap,r,H,I,aq,J,d,ar,as,at,f,au,g int32
var av,aw,j,ax,c,K,ay,az,k,l,s,aA,L,t,u,v int32
var N,O,P,w,Q,x,aB,y,z,aC,R,A,S,n,o,T int32
var aD,aE,U,B,V,C,h,aF,aG,aH,W,X,aI,e,Y,Z int32
var aa,aJ,D,ab,aK,p,aL,ac,aM,aN,aO,aP,aQ,aR,b,aS int32
var aT,ad,ae,af,aU,E,ag,aV,q,aW,ah,aX,aY,i,ai,aZ int32
var a0,F,G,a1,aj,a2,a3,ak,a4 int32
var a5,a6,al,a7,a8,a9,ba int64
am=m.G0
an=m.G4
if am-an<65536{goto n
}
ao=m.G0
m.G0=ao-32
*_i32(a,uint32(l0))=l1
ap= *_i32(a,uint32(l1)+4)
r=l0+ap
H=int32(*_u8(a,uint32(r)+8))
if H!=8{goto o
}
J=r
p:d= *_i32(a,uint32(J))
ar= *_i32(a,uint32(d)+16)
as= *_i32(a,uint32(l0)+40)
at= *_i32(a,uint32(l1)+16)
f=as+at
au= *_i32(a,uint32(f))
if ar!=au{goto b
}
g= *_i32(a,uint32(f)+4)
if 16<=g{W=g
goto f
}
if 0<g{goto q
}
j= *_i32(a,uint32(d)+24)
if j==0{goto b
}
ax= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(ax))
if g!= -1{goto r
}
y=j
s:z= *_i32(a,uint32(y)+16)
aC= *_i32(a,uint32(y)+12)
al= *_i64(a,uint32(c)+8)
R= *_i32(a,uint32(z+(aC|base.I32_wrap_i64(al))<<2))
if R== -1{goto t
}
A=R+z
S= *_i32(a,uint32(A)+24)
if S==c{C=A
goto g
}
n=A
o=S
u:a7= *_i64(a,uint32(n)+16)
if a7!=al{goto d
}
if o==0{goto d
}
T= *_i32(a,uint32(o)+16)
aD= *_i32(a,uint32(c)+16)
if T!=aD{goto d
}
aE=Fn37983(m,o+20,c+20,T)
a=m.M
if aE==0{C=n
goto g
}
d:U= *_i32(a,uint32(n)+12)
if U== -1{goto v
}
B=U+z
V= *_i32(a,uint32(B)+24)
if V!=c{n=B
o=V
goto u
}
C=B
g:h=C
h:if h==0{goto b
}
aF= *_i32(a,uint32(d)+24)
aG= *_i32(a,uint32(aF)+16)
*_i32(a,uint32(f)+4)=aG-h-2
e=h
e:Y= *_i32(a,uint32(e)+8)
if Y&65280==0{p=e
goto i
}
if Y&255==10{goto w
}
D=e
x:ab= *_i32(a,uint32(D))
aK= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aK+1
p=D
i:a8= *_i64(a,uint32(p))
aL= *_i32(a,uint32(l1)+12)
ac=l0+aL
aM= *_i32(a,uint32(p)+8)
*_i32(a,uint32(ac)+8)=aM
*_i64(a,uint32(ac))=a8
ak=l1
y:a4=m.G0
m.G0=a4+32
return ak+28
n:base.Wasm_trap_unreachable()
for{}
a:a3= *_i32(a,uint32(l0))
ak=a3
goto y
b:aN= *_i32(a,uint32(l1)+8)
aO= *_i32(a,uint32(aN))
aP= *_i32(a,uint32(l1)+12)
aQ= *_i32(a,uint32(d)+20)
aR= *_i32(a,uint32(aQ)+20)
b=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,aO,3,f,l0+aP)
a=m.M
aS=m.ExcPending
if aS!=0{goto j
}
aT= *_i32(a,uint32(l1)+12)
if b!=l0+aT{goto z
}
aY=int32(*_u8(a,uint32(b)+8))
if aY!=10{goto a
}
i= *_i32(a,uint32(b))
ai= *_i32(a,uint32(i))
if ai==1{goto A
}
*_i32(a,uint32(i))=ai-1
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+8)
a1= *_i32(a,uint32(F)+12)
aj= *_i32(a,uint32(F)+16)
*_i32(a,uint32(b)+8)=aj
*_i32(a,uint32(b)+4)=a1
*_i32(a,uint32(b))=G
if aj&65280==0{goto a
}
a2= *_i32(a,uint32(G))
*_i32(a,uint32(G))=a2+1
goto a
f:X=W+d
aI=int32(*_u8(a,uint32(X)+8))
if aI==0{goto b
}
e=X
goto e
k:aH= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aH)+8)=1
goto a
o:if H!=10{goto k
}
I= *_i32(a,uint32(r))
aq=int32(*_u8(a,uint32(I)+16))
if aq!=8{goto k
}
J=I+8
goto p
q:if g&2==0{goto b
}
av= *_i32(a,uint32(f)+8)
aw= *_i32(a,uint32(av))
W=aw
goto f
r:K= -2-g
ay= *_i32(a,uint32(j)+20)
if uint32(ay<<5)<=uint32(K){goto c
}
az= *_i32(a,uint32(j)+16)
k=az+K
l= *_i32(a,uint32(k)+24)
if l==c{e=k
goto e
}
if l==0{goto c
}
a5= *_i64(a,uint32(k)+16)
a6= *_i64(a,uint32(c)+8)
if a5!=a6{goto c
}
s= *_i32(a,uint32(l)+16)
aA= *_i32(a,uint32(c)+16)
if s!=aA{goto c
}
L=20
t=0
if s==t{x=t
goto l
}
u=l+L
v=c+L
N=s
B:O=int32(*_u8(a,uint32(u)))
P=int32(*_u8(a,uint32(v)))
if O==P{goto C
}
x=O-P
l:if x==0{e=k
goto e
}
c: *_i32(a,uint32(f)+4)= -1
aB= *_i32(a,uint32(d)+24)
y=aB
goto s
C:w=1
Q=N-w
if Q!=0{u=u+w
v=v+w
N=Q
goto B
}
x=t
goto l
t:h=0
goto h
v:h=0
goto h
w:Z= *_i32(a,uint32(e))
aa=Z+8
aJ=int32(*_u8(a,uint32(Z)+17))
if aJ==0{p=aa
goto i
}
D=aa
goto x
j:return 0
z:ad= *_i32(a,uint32(b)+8)
if ad&65280==0{q=b
goto m
}
if ad&255==10{goto D
}
E=b
E:ag= *_i32(a,uint32(E))
aV= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=aV+1
q=E
m:a9= *_i64(a,uint32(q))
aW= *_i32(a,uint32(l1)+12)
ah=l0+aW
aX= *_i32(a,uint32(q)+8)
*_i32(a,uint32(ah)+8)=aX
*_i64(a,uint32(ah))=a9
goto a
D:ae= *_i32(a,uint32(b))
af=ae+8
aU=int32(*_u8(a,uint32(ae)+17))
if aU==0{q=af
goto m
}
E=af
goto E
A:ba= *_i64(a,uint32(i)+8)
aZ= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=aZ
*_i64(a,uint32(b))=ba
Fn11458(m,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto j
}
goto a
goto a
}
func Fn12805(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,R,b,S,T,U,u,c,v,w,V,l,x,y,i,W int32
var e,n,X,o,Y,z,Z,A,aa,ab,ac,j,ad,B,ae,af int32
var ag,ah,ai,g,aj,C,ak,al,am,an,ao,D,p,ap,aq,E int32
var F,ar,as,at,au,av,aw,ax,ay,q,az,G,aA,H,aB,aC int32
var aD,aE,aF,I,r,aG,J,K,k,aH,L,N,O,P,s,aI int32
var t,aJ,aK,d,Q,aL,f int32
h=0
R=m.G0
b=R-32
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=h
S= *_i32(a,uint32(l1)+8)
T=Fn11607(m,l0+S,h,h,h,b+12,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto k
}
as= *_i32(a,uint32(l1)+4)
at= *_i32(a,uint32(as))
*_i32(a,uint32(b))=at
au= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=au
Fn13878(m,8633979,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+8)
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1)+8)
q=l0+ay
az=int32(*_u8(a,uint32(q)+9))
if az==0{goto d
}
G= *_i32(a,uint32(q))
aA= *_i32(a,uint32(G))
H=aA-1
*_i32(a,uint32(G))=H
if H!=0{goto d
}
aB= *_i32(a,uint32(q))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d:aD= *_i32(a,uint32(l0))
f=aD
b:m.G0=b+32
return f
e: *_i32(a,uint32(d)+28)=O
*_i32(a,uint32(d)+24)=Q
*_i32(a,uint32(d)+16)=n
*_i32(a,uint32(d)+12)=c
aL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=aL
f=l1+28
goto b
f:s=P<<4
aI= *(*int32)(unsafe.Add(a,_consts[85]))
t= *(*int32)(unsafe.Add(a,_consts[86]))
if uint32(aI-t)<uint32(s){goto l
}
*(*int32)(unsafe.Add(a,_consts[86]))=t+s
d=t
Q=e
goto e
g:aH= *_i32(a,uint32(c)+60)
L= *_i32(a,uint32(c)+20)
if uint32(L)<uint32(k){goto m
}
N=k
n:O=k
P=aH+K-N
goto f
h:r= *_i32(a,uint32(l1)+16)
aG= *_i32(a,uint32(c)+44)
J=r+aG+3
if I&255==1{O=r
P=J
goto f
}
K=J
k=r
goto g
o:Fn12102(m,c)
a=m.M
aE=m.ExcPending
if aE==0{aF=int32(*_u8(a,uint32(c)))
I=aF
goto h
}
a:return 0
k:u= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(c)+4)
if v&4194304!=0{goto p
}
i= *_i32(a,uint32(b)+24)
if i==0{goto q
}
W= *_i32(a,uint32(i))
*_i32(a,uint32(i))=W+1
e=35652360
n=i
i:X= *_i32(a,uint32(l1)+8)
o=l0+X
Y=int32(*_u8(a,uint32(o)+9))
if Y==0{goto j
}
z= *_i32(a,uint32(o))
Z= *_i32(a,uint32(z))
A=Z-1
*_i32(a,uint32(z))=A
if A!=0{goto j
}
aa= *_i32(a,uint32(o))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
j:ac= *(*int32)(unsafe.Add(a,_consts[1]))
if ac!=0{goto r
}
D=int32(*_u8(a,uint32(c)))
if D!=2{I=D
goto h
}
p= *_i32(a,uint32(c)+36)
if p&1!=0{goto s
}
E=p
t:if E==0{goto o
}
F= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(c)+44)
K=F+ar+3
k=F
goto g
p:w=c-48
V= *_i32(a,uint32(w))
*_i32(a,uint32(w))=V+1
l= *_i32(a,uint32(b)+24)
if l!=0{goto u
}
x=37748736
v:if l!=0{goto w
}
y=u
x:e=v&8388608|x
n=y
goto i
u:x=37749512
goto v
w:y=l
goto x
q:e=33554432
n=u
goto i
r:if e&4194304!=0{goto y
}
if e&2097152==0{goto c
}
g= *_i32(a,uint32(b)+24)
aj= *_i32(a,uint32(g))
C=aj-1
*_i32(a,uint32(g))=C
if C==0{goto z
}
am= *_i32(a,uint32(g)+4)
if am&-1008!=0{goto c
}
Fn13207(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:ao= *_i32(a,uint32(l0))
f=ao
goto b
y:j=c-48
ad= *_i32(a,uint32(j))
B=ad-1
*_i32(a,uint32(j))=B
if B==0{goto A
}
ag= *_i32(a,uint32(c-44))
if ag&-1008!=0{goto c
}
Fn13207(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0))
f=ai
goto b
A:Fn13596(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0))
f=af
goto b
z:Fn13596(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0))
f=al
goto b
s:ap= *(*int32)(unsafe.Add(a,_consts[87]))
aq= *_i32(a,uint32(ap+p))
E=aq
goto t
m:N=L
goto n
l:aJ=Fn12045(m,s)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d=aJ
Q=e|262144
goto e
}
func Fn13300(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var n,o,N,O,f,P,Q,R,S,T,b,U,V,W,X,Y int32
var Z,aa,i,ab,ac,p,ad,ae,af,c,ag,ah,ai,aj,q,r int32
var s,j,t,ak,al,am,an,u,v,w,e,ao,x,ap,aq,ar int32
var as,at,au,y,g,z,k,A,B,l,C,D,E,F,G,av int32
var aw,ax,ay,H,I,h int32
var J,d,az,K,L int64
_,_,_,_=N,Q,S,am
n= *_i32(a,uint32(l0)+8)
if n&4!=0{goto g
}
if n&8!=0{goto h
}
ak= *_i32(a,uint32(l0)+20)
al= *_i32(a,uint32(l0)+28)
if uint32(ak)<uint32(al){goto b
}
am=Fn13288(m,l0,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:u= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=u+1
v= *_i32(a,uint32(l0)+16)
w=u<<5
e=v+w
ao= *_i32(a,uint32(l0)+12)
x=(ao|base.I32_wrap_i64(l1))<<2
ap= *_i32(a,uint32(v+x))
*_i32(a,uint32(e)+12)=ap
aq= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aq+x))=w
az= *_i64(a,uint32(l0)+40)
if az<=l1{goto i
}
j: *_i32(a,uint32(e)+24)=0
*_i64(a,uint32(e)+16)=l1
ar= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ar+1
as= *_i32(a,uint32(l2)+4)
at= *_i32(a,uint32(l2)+8)
au= *_i32(a,uint32(l2))
*_i32(a,uint32(e))=au
H=at
I=as
h=e
k: *_i32(a,uint32(h)+8)=H
*_i32(a,uint32(h)+4)=I
return h
c:y= *_i32(a,uint32(l0)+16)
g=base.I32_wrap_i64(l1)
z=y+g<<4
k= *_i32(a,uint32(l0)+20)
if uint64(l1)<=uint64(base.I64_extend_i32_u(k)){goto d
}
if k==g{goto d
}
A=4
B=k<<(uint(A)%32)
l=B+y+8
C=g<<(uint(A)%32)-B
l: *_i32(a,uint32(l))=0
D=16
E=C-D
if E!=0{l=l+D
C=E
goto l
}
d:F=1
G=g+F
*_i32(a,uint32(l0)+20)=G
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(G)
av= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=av+F
aw= *_i32(a,uint32(l2)+4)
ax= *_i32(a,uint32(l2)+8)
ay= *_i32(a,uint32(l2))
*_i32(a,uint32(z))=ay
H=ax
I=aw
h=z
goto k
g:o= *_i32(a,uint32(l0)+20)
if uint64(l1)<uint64(base.I64_extend_i32_u(o)){goto m
}
f= *_i32(a,uint32(l0)+28)
J=base.I64_extend_i32_u(f)
if uint64(l1)<uint64(J){goto c
}
if uint64(J)<=uint64(int64(uint64(l1)>>1)){goto e
}
P= *_i32(a,uint32(l0)+24)
if uint32(P)<=uint32(int32(uint32(f)>>1)){goto e
}
Q=Fn13260(m,l0,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
m:N=Fn13267(m,l0,0)
a=m.M
O=m.ExcPending
if O==0{goto b
}
a:return 0
e:if uint32(f)<=uint32(o){goto n
}
o:S=Fn13267(m,l0,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
n: *_i32(a,uint32(l0)+28)=f<<1
goto o
h:b= *_i32(a,uint32(l0)+28)
if uint64(l1)<uint64(base.I64_extend_i32_u(b)){goto p
}
ad=int32(*_u8(a,uint32(l0)+4))
if ad&128!=0{goto q
}
if b==8{goto r
}
ai=Fn11462(m,b*40)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
q=ai
s:r=0
s=r-b<<1
*_i32(a,uint32(l0)+12)=s
*_i32(a,uint32(l0)+8)=16
j=b<<3
t=q+j
*_i32(a,uint32(l0)+16)=t
if j==r{goto b
}
base.MemoryFill(m,t+s<<2,int32(255),j)
goto b
p:U=int32(*_u8(a,uint32(l0)+4))
if U&128!=0{goto t
}
if b==8{goto u
}
Z=Fn11462(m,b<<4|8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=Z
f:ab=20
*_u8(a,uint32(l0)+8)=uint8(ab)
ac= *_i32(a,uint32(l0)+12)
p=i-ac<<2
*_i32(a,uint32(l0)+16)=p
*_i64(a,uint32(p-8))= -1
goto c
t:V=Fn11413(m,b<<4|8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=V
goto f
u:X=Fn11446(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
i=X
goto f
q:ae=Fn11413(m,b*40)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
q=ae
goto s
r:c=Fn11450(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
ah=16
*_u8(a,uint32(l0)+8)=uint8(ah)
d= -1
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+56)=d
*_i32(a,uint32(l0)+16)=c- -64
goto b
i:K=l1+1
if K<l1{goto v
}
L=K
w: *_i64(a,uint32(l0)+40)=L
goto j
v:L=9223372036854775807
goto w
}
func Fn14395(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,O,ao,ap,P,aq,h,o,p,Q,ar,q,R,r,S,s int32
var as,at,c,au,av,T,aw,ax,t,ay,u,v,U,az,V,W int32
var X,aA,aB,aC,aD,Y,Z,aa,aE,aF,d,aG,aH,aI,aJ,i int32
var aK,aL,aM,ab,aN,w,aO,aP,aQ,aR,aS,aT,aU,aV,e,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var j,ac,bd,k,x,y,ad,be,z,ae,A,af,B,bf,bg,f int32
var bh,bi,ag,bj,bk,C,bl,D,ah,ai,bm,bn,l,bo,bp,aj int32
var bq,n,E,F,ak,br,G,al,H,am,I,bs,bt,g,bu,bv int32
var an,bw,bx,J,by,K,L,bz,bA,b int32
N=0
if l2!=0{goto j
}
aB= *_i32(a,uint32(l1))
if aB!=10{goto k
}
aC= *_i32(a,uint32(l0)+144)
aD= *_i32(a,uint32(l0)+124)
Y=aD
Z=aC-1
l: *_i32(a,uint32(l0)+144)=Z
aa=Y-4
*_i32(a,uint32(l0)+124)=aa
aE= *_i32(a,uint32(aa))
*_i32(a,uint32(l0)+140)=aE
if l2!=0{goto e
}
aF= *_i32(a,uint32(l0)+64)
if aF==0{goto e
}
d=0
aG=Fn14393(m,l0,9510910,d,d,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{b=d
goto b
}
aI=Fn14392(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{b=d
goto b
}
e:i=0
aK=Fn14393(m,l0,8390771,i,i,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{b=i
goto b
}
aM= *_i32(a,uint32(l0)+92)
ab=aM-4
*_i32(a,uint32(l0)+92)=ab
aN= *_i32(a,uint32(ab))
*_i32(a,uint32(l0)+96)=aN
return 1
b:return b
f:aQ= *_i32(a,uint32(l0)+64)
if aQ==0{goto m
}
n:aT=Fn14392(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto o
}
aV= *_i32(a,uint32(l0)+64)
if aV!=0{goto c
}
p:e= *_i32(a,uint32(l0)+108)
aW= *_i32(a,uint32(e))
switch aW-5{case 0:goto q
case 1:goto r
case 2:goto s
default:case 4:goto t
}
c:l=0
bo=Fn14393(m,l0,9335841,1,l,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{b=l
goto b
}
aj= *_i32(a,uint32(l0)+92)
bq= *_i32(a,uint32(l0)+88)
if aj==bq{goto u
}
K=aj
v: *_i32(a,uint32(K))=10
*_i32(a,uint32(l0)+92)=K+4
L=0
bz=Fn14391(m,l0,l1,L,L,1,L)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
return bz
k:w=0
aO=Fn14393(m,l0,9510910,w,w,w)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=N
goto b
}
goto f
j:O=1
ao=Fn14393(m,l0,8391101,O,O,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{b=N
goto b
}
P= *_i32(a,uint32(l0)+124)
aq= *_i32(a,uint32(l0)+120)
if P==aq{goto w
}
u=P
x:v= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(u))=v
U=u+4
*_i32(a,uint32(l0)+124)=U
az= *_i32(a,uint32(l0)+68)
V=0
if V<v{goto y
}
W=V
z: *_i32(a,uint32(l0)+140)=az+W
X= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=X+1
aA= *_i32(a,uint32(l1))
if aA==10{Y=U
Z=X
goto l
}
goto f
a:return 0
A: *_i32(a,uint32(l0))=1
return 0
w:h=l0+116
o=l0+124
p=l0+120
Q=0
ar= *_i32(a,uint32(p))
q= *_i32(a,uint32(h))
R=ar-q
if 1073741822<R{t=Q
goto g
}
r=1
S=R<<(uint(r)%32)
if uint32(S)<=uint32(r){goto B
}
s=S
C:if q!=0{goto D
}
at=Fn38022(m,s)
a=m.M
c=at
E:if c==0{t=Q
goto g
}
au= *_i32(a,uint32(o))
av= *_i32(a,uint32(h))
*_i32(a,uint32(o))=c+(au-av)
T=1
aw= *_i32(a,uint32(p))
ax= *_i32(a,uint32(h))
*_i32(a,uint32(p))=c+(aw-ax)<<(uint(T)%32)
*_i32(a,uint32(h))=c
t=T
g:if t==0{goto A
}
ay= *_i32(a,uint32(o))
u=ay
goto x
B:s=r
goto C
D:as=Fn38025(m,q,s)
a=m.M
c=as
goto E
y:W=v
goto z
m:aR= *_i32(a,uint32(l0)+168)
aS= *_i32(a,uint32(l0)+72)
if aR<=aS{goto p
}
goto n
o:return 0
d:if 128<uint32(j){goto c
}
ac= *_i32(a,uint32(l0)+92)
bd= *_i32(a,uint32(l0)+88)
if ac==bd{goto F
}
D=ac
G: *_i32(a,uint32(D))=9
*_i32(a,uint32(l0)+92)=D+4
ah=0
ai=1
bm=Fn14391(m,l0,l1,ah,ah,ai,ai)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
return bm
t:a8= *_i32(a,uint32(l0)+112)
if a8-e<112{goto c
}
a9= *_i32(a,uint32(e)+56)
if a9!=10{goto c
}
ba= *_i32(a,uint32(l0)+208)
bb= *_i32(a,uint32(l0)+200)
bc= *_i32(a,uint32(l0)+188)
j=ba+(bb+bc)
goto d
s:a3= *_i32(a,uint32(l0)+112)
if a3-e<112{goto c
}
a4= *_i32(a,uint32(e)+56)
if a4!=8{goto c
}
a5= *_i32(a,uint32(l0)+208)
a6= *_i32(a,uint32(l0)+200)
a7= *_i32(a,uint32(l0)+188)
j=a5+(a6+a7)
goto d
r:aY= *_i32(a,uint32(l0)+220)
if aY!=0{goto c
}
aZ= *_i32(a,uint32(l0)+216)
a0= *_i32(a,uint32(l0)+208)
a1= *_i32(a,uint32(l0)+200)
a2= *_i32(a,uint32(l0)+188)
j=aZ+(a0+(a1+a2))
goto d
q:aX= *_i32(a,uint32(l0)+188)
j=aX
goto d
H: *_i32(a,uint32(l0))=1
return 0
F:k=l0+84
x=l0+92
y=l0+88
ad=0
be= *_i32(a,uint32(y))
z= *_i32(a,uint32(k))
ae=be-z
if 1073741822<ae{C=ad
goto h
}
A=1
af=ae<<(uint(A)%32)
if uint32(af)<=uint32(A){goto I
}
B=af
J:if z!=0{goto K
}
bg=Fn38022(m,B)
a=m.M
f=bg
L:if f==0{C=ad
goto h
}
bh= *_i32(a,uint32(x))
bi= *_i32(a,uint32(k))
*_i32(a,uint32(x))=f+(bh-bi)
ag=1
bj= *_i32(a,uint32(y))
bk= *_i32(a,uint32(k))
*_i32(a,uint32(y))=f+(bj-bk)<<(uint(ag)%32)
*_i32(a,uint32(k))=f
C=ag
h:if C==0{goto H
}
bl= *_i32(a,uint32(x))
D=bl
goto G
I:B=A
goto J
K:bf=Fn38025(m,z,B)
a=m.M
f=bf
goto L
M: *_i32(a,uint32(l0))=1
b=l
goto b
u:n=l0+84
E=l0+92
F=l0+88
ak=0
br= *_i32(a,uint32(F))
G= *_i32(a,uint32(n))
al=br-G
if 1073741822<al{J=ak
goto i
}
H=1
am=al<<(uint(H)%32)
if uint32(am)<=uint32(H){goto N
}
I=am
O:if G!=0{goto P
}
bt=Fn38022(m,I)
a=m.M
g=bt
Q:if g==0{J=ak
goto i
}
bu= *_i32(a,uint32(E))
bv= *_i32(a,uint32(n))
*_i32(a,uint32(E))=g+(bu-bv)
an=1
bw= *_i32(a,uint32(F))
bx= *_i32(a,uint32(n))
*_i32(a,uint32(F))=g+(bw-bx)<<(uint(an)%32)
*_i32(a,uint32(n))=g
J=an
i:if J==0{goto M
}
by= *_i32(a,uint32(E))
K=by
goto v
N:I=H
goto O
P:bs=Fn38025(m,G,I)
a=m.M
g=bs
goto Q
}
func Fn14424(m*base.Module,l0 int32)int32{a:=m.M
var ak,al,am,r,d,e,an,ao,ap,aq,w,h,x,y,z,A int32
var c,B,b,i,ar,C,as,D,j,k,E,F,l,f,G,H int32
var I,J,K,n,L,o,at,p,N,au,av,O,P,aw,s,Q int32
var R,S,T,t,U,V,ax,W,X,Y,q,u,v,ay,Z,az int32
var aA,aB,aa,ab,ac,ad,ae,aC,aD,aE,af,ag,aF,aG,ah,aH int32
var aI,aJ,ai,aj,g,aK int32
_,_=ar,as
ak=m.G0
al=m.G4
if ak-al<65536{goto e
}
am=m.G0
m.G0=am-32
r= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+40)=r
d= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+36)=d
if r==d{goto f
}
e= *_i32(a,uint32(l0)+60)
if e==1{goto g
}
h=2
x=base.B2i32(e!=h)
if e!=h{goto h
}
y=h
i:if e!=h{goto j
}
z=3
k:A=base.B2i32(e==2)
c=d
l:B=int32(*_i8(a,uint32(c)))
b=B&255
if 0<=B{E=b
F=1
goto b
}
if b&224!=192{goto m
}
l=b&31
f=2
c:G=1
H=f-G
I=3
J=H&I
if uint32(I)<=uint32(f-2){goto n
}
R=l
S=G
o:T=R
t=S+c
U=J
p:V=T<<6
ax=int32(*_u8(a,uint32(t)))
W=V|ax&63
X=1
Y=U-X
if Y!=0{T=W
t=t+X
U=Y
goto p
}
q=W
u=V
q: *_i32(a,uint32(l0)+36)=c+f
if 65535<uint32(u){goto r
}
v=q
s:aa=v
ab=int32(uint32(v)>>8)
ac=A
ad=2
ae=x
t:aC= *_i32(a,uint32(l0)+56)
*_u8(a,uint32(aC+ac))=uint8(ab)
aD= *_i32(a,uint32(l0)+56)
*_u8(a,uint32(aD+ae))=uint8(aa)
aE= *_i32(a,uint32(l0)+56)
af=aE+ad
*_i32(a,uint32(l0)+56)=af
ag= *_i32(a,uint32(l0)+36)
aF= *_i32(a,uint32(l0)+40)
if ag!=aF{c=ag
goto l
}
aG= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(l0)+44)
aH= *_i32(a,uint32(l0)+8)
aI=m.T0[aH].(func(*base.Module,int32,int32,int32)int32)(m,aG,ah,af-ah)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto d
}
if aI!=0{goto u
}
*_i32(a,uint32(l0)+4)=8647964
*_i32(a,uint32(l0))=6
g=0
a:aK=m.G0
m.G0=aK+32
return g
e:base.Wasm_trap_unreachable()
for{}
f:g=1
goto a
g:an= *_i32(a,uint32(l0)+12)
ao= *_i32(a,uint32(l0)+8)
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,an,d,r-d)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
if ap!=0{goto v
}
*_i32(a,uint32(l0)+4)=8647964
*_i32(a,uint32(l0))=6
g=0
goto a
d:return 0
v:w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+40)=w
*_i32(a,uint32(l0)+36)=w
g=1
goto a
h:y=3
goto i
j:z=2
goto k
r:ay= *_i32(a,uint32(l0)+56)
Z=q-65536
az=int32(uint32(Z)>>18)-40
*_u8(a,uint32(ay+A))=uint8(az)
aA= *_i32(a,uint32(l0)+56)
aB=int32(uint32(Z)>>10)
*_u8(a,uint32(aA+x))=uint8(aB)
aa=q
ab=int32(uint32(u)>>8)-36
ac=z
ad=4
ae=y
goto t
b: *_i32(a,uint32(l0)+36)=c+F
v=E
goto s
m:i=b&248
ar=base.B2i32(i==240)
if i==240{goto w
}
C=0
x:as=base.B2i32(b&240==224)
if b&240==224{goto y
}
if i==240{goto z
}
D=0
A:j=D
B:if b&240==224{goto C
}
k=C
D:if b&240==224{l=j
f=k
goto c
}
if i!=240{E=j
F=k
goto b
}
l=j
f=k
goto c
w:C=4
goto x
y:j=b&15
goto B
z:D=b&7
goto A
C:k=3
goto D
n:K=l
n=0
E:L=12
o=n+c
at=int32(*_u8(a,uint32(o+1)))
p=63
N=6
au=int32(*_u8(a,uint32(o+2)))
av=int32(*_u8(a,uint32(o+3)))
O=(K<<(uint(L)%32)|at&p<<(uint(N)%32)|au&p)<<(uint(L)%32)|av&p<<(uint(N)%32)
P=4
aw=int32(*_u8(a,uint32(o+P)))
s=O|aw&p
Q=n+P
if H&-4!=Q{K=s
n=Q
goto E
}
if J==0{q=s
u=O
goto q
}
R=s
S=n+5
goto o
u:ai= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+40)=ai
*_i32(a,uint32(l0)+36)=ai
aj= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+56)=aj
*_i32(a,uint32(l0)+52)=aj
g=1
goto a
}
func Fn14567(m*base.Module,l0 int32,l1 int32){a:=m.M
var aq,ar,as,b,D,at,E,au,F,d,av,j,G,aw,H,I int32
var ax,g,J,ay,k,K,az,l,L,h,n,N,aA,o,O,P int32
var p,aB,Q,aC,R,q,S,aD,r,T,aE,U,aF,aG,V,aH int32
var W,aI,s,aJ,aK,X,aL,Y,e,aM,t,Z,aN,aa,ab,aO int32
var c,u,ac,aP,v,aQ,w,x,ad,aR,y,ae,aS,z,af,aT int32
var A,aU,aV,ag,ah,aW,aX,aY,ai,aZ,aj,ak,a0,al,a1,a2 int32
var am,a3,an,a4,B,a5,a6,ao,a7,a8,i,C,f,a9,ba,bb int32
var bc,ap,bd,be int32
aq=m.G0
ar=m.G4
if aq-ar<65536{goto q
}
as=m.G0
m.G0=as-32
if l1!=0{goto r
}
s:be=m.G0
m.G0=be+32
return
q:base.Wasm_trap_unreachable()
for{}
r:b=l1
t:D= *_i32(a,uint32(b)+8)
if b==0{goto u
}
at= *_i32(a,uint32(b)+44)
E=base.B2i32(at==4)
v:if E==0{goto b
}
if b==0{goto w
}
au= *_i32(a,uint32(b)+44)
F=base.B2i32(au==4)
x:if F==0{goto b
}
d= *_i32(a,uint32(b))
av= *_i32(a,uint32(d)+44)
if av==1{goto b
}
j=d
y:G= *_i32(a,uint32(j)+28)
if G!=0{goto z
}
A:H= *_i32(a,uint32(j))
if H!=0{j=H
goto y
}
I= *_i32(a,uint32(d)+28)
if I!=0{goto B
}
C:g= *_i32(a,uint32(b)+4)
if g!=0{goto D
}
k=0
if d==k{l=k
goto e
}
K= *_i32(a,uint32(d)+28)
if K==0{l=k
goto e
}
az= *_i32(a,uint32(K)+16)
l=base.B2i32(az&16!=0)
e:if l==0{goto d
}
L= *_i32(a,uint32(b)+4)
if L==0{goto E
}
h=L
f:n=0
if h==n{o=n
goto g
}
N= *_i32(a,uint32(h)+28)
if N==0{o=n
goto g
}
aA= *_i32(a,uint32(N)+16)
o=base.B2i32(aA&16!=0)
g:if o==0{goto F
}
G:aB= *_i32(a,uint32(b)+4)
if aB!=0{goto b
}
E:Q= *_i32(a,uint32(b))
aC= *_i32(a,uint32(Q)+4)
if aC!=0{goto b
}
R= *_i32(a,uint32(Q))
q=0
if R==q{r=q
goto h
}
S= *_i32(a,uint32(R)+28)
if S==0{r=q
goto h
}
aD= *_i32(a,uint32(S)+16)
r=base.B2i32(aD&16!=0)
h:if r!=0{goto b
}
d:T= *_i32(a,uint32(b)+36)
aE= *_i32(a,uint32(b)+40)
if uint32(aE)<=uint32(T){goto b
}
U=T
H:aF= *_i32(a,uint32(l0)+68)
aG= *_i32(a,uint32(aF)+84)
V=int32(*_i8(a,uint32(aG+U)))
if uint32(V)<=127{goto I
}
W=0
J:if W==0{goto b
}
aI= *_i32(a,uint32(b)+36)
s=aI+1
*_i32(a,uint32(b)+36)=s
aJ= *_i32(a,uint32(b)+40)
if uint32(s)<uint32(aJ){U=s
goto H
}
b:if b==0{goto K
}
aK= *_i32(a,uint32(b)+44)
X=base.B2i32(aK==4)
L:if X==0{goto a
}
if b==0{goto M
}
aL= *_i32(a,uint32(b)+44)
Y=base.B2i32(aL==4)
N:if Y==0{goto a
}
e= *_i32(a,uint32(b))
aM= *_i32(a,uint32(e)+44)
if aM==1{goto a
}
t=e
O:Z= *_i32(a,uint32(t)+28)
if Z!=0{goto P
}
Q:aa= *_i32(a,uint32(t))
if aa!=0{t=aa
goto O
}
ab= *_i32(a,uint32(e)+28)
if ab!=0{goto R
}
S:c= *_i32(a,uint32(b)+8)
if c==0{goto T
}
ae= *_i32(a,uint32(c)+28)
if ae!=0{goto U
}
V:z=0
if c==z{A=z
goto i
}
af= *_i32(a,uint32(c)+28)
if af==0{A=z
goto i
}
aT= *_i32(a,uint32(af)+16)
A=base.B2i32(aT&16!=0)
i:if A!=0{goto a
}
aU= *_i32(a,uint32(c)+44)
switch aU-5{case 0,2:goto c
default:}
if c==0{goto W
}
aV= *_i32(a,uint32(c)+44)
ag=base.B2i32(aV==4)
X:if ag==0{goto a
}
ah= *_i32(a,uint32(c)+36)
aW= *_i32(a,uint32(c)+40)
if uint32(aW)<=uint32(ah){goto a
}
aX= *_i32(a,uint32(l0)+68)
aY= *_i32(a,uint32(aX)+84)
ai=int32(*_i8(a,uint32(aY+ah)))
if uint32(ai)<=127{goto Y
}
aj=0
Z:if aj==0{goto a
}
c:ak= *_i32(a,uint32(b)+40)
a0= *_i32(a,uint32(b)+36)
if uint32(ak)<=uint32(a0){goto a
}
al=ak
aa:a1= *_i32(a,uint32(l0)+68)
a2= *_i32(a,uint32(a1)+84)
am=int32(*_i8(a,uint32(a2+al-1)))
if uint32(am)<=127{goto ab
}
an=0
ac:if an==0{goto a
}
a4= *_i32(a,uint32(b)+40)
B=a4-1
*_i32(a,uint32(b)+40)=B
a5= *_i32(a,uint32(b)+36)
if uint32(a5)<uint32(B){al=B
goto aa
}
a:if b==0{goto ad
}
a6= *_i32(a,uint32(b)+44)
ao=base.B2i32(a6==4)
ae:if ao==0{goto j
}
a7= *_i32(a,uint32(b)+36)
a8= *_i32(a,uint32(b)+40)
if uint32(a7)<uint32(a8){goto j
}
i= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(b)+4)
if C!=0{goto af
}
ag:if i!=0{goto ah
}
ai:f= *_i32(a,uint32(b))
if f==0{goto k
}
a9= *_i32(a,uint32(f)+12)
if b==a9{goto aj
}
ak:ba= *_i32(a,uint32(f)+16)
if ba!=b{goto k
}
bb= *_i32(a,uint32(b)+4)
*_i32(a,uint32(f)+16)=bb
k: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
Fn14716(m,l0,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto l
}
m:if D!=0{b=D
goto t
}
goto s
u:E=0
goto v
w:F=0
goto x
z:aw= *_i32(a,uint32(G)+20)
if aw==10135{goto b
}
goto A
B:ax= *_i32(a,uint32(I)+20)
if ax==10138{goto b
}
goto C
D:J= *_i32(a,uint32(g)+28)
if J==0{h=g
goto f
}
ay= *_i32(a,uint32(J))
if ay!=17{h=g
goto f
}
goto d
F:O= *_i32(a,uint32(b)+4)
if O==0{goto al
}
P= *_i32(a,uint32(O)+44)
if P==5{goto am
}
p=base.B2i32(P==7)
n:if p!=0{goto d
}
goto G
al:p=0
goto n
am:p=1
goto n
I:aH= *_i32(a,uint32(V<<2)+uint32(_consts[88]))
W=int32(uint32(aH)>>3)&1
goto J
K:X=0
goto L
M:Y=0
goto N
P:aN= *_i32(a,uint32(Z)+20)
if aN==10135{goto a
}
goto Q
R:aO= *_i32(a,uint32(ab)+20)
if aO==10138{goto a
}
goto S
T:u=0
if e==u{v=u
goto o
}
ac= *_i32(a,uint32(e)+28)
if ac==0{v=u
goto o
}
aP= *_i32(a,uint32(ac)+16)
v=base.B2i32(aP&16!=0)
o:if v==0{goto c
}
aQ= *_i32(a,uint32(b))
w= *_i32(a,uint32(aQ)+8)
if w==0{goto a
}
x=0
if w==x{y=x
goto p
}
ad= *_i32(a,uint32(w)+28)
if ad==0{y=x
goto p
}
aR= *_i32(a,uint32(ad)+16)
y=base.B2i32(aR&16!=0)
p:if y==0{goto c
}
goto a
U:aS= *_i32(a,uint32(ae))
if aS==17{goto c
}
goto V
W:ag=0
goto X
Y:aZ= *_i32(a,uint32(ai<<2)+uint32(_consts[88]))
aj=int32(uint32(aZ)>>3)&1
goto Z
ab:a3= *_i32(a,uint32(am<<2)+uint32(_consts[88]))
an=int32(uint32(a3)>>3)&1
goto ac
j:ap= *_i32(a,uint32(b)+12)
if ap==0{goto m
}
Fn14567(m,l0,ap)
a=m.M
bd=m.ExcPending
if bd!=0{goto l
}
goto m
ad:ao=0
goto ae
af: *_i32(a,uint32(C)+8)=i
goto ag
ah: *_i32(a,uint32(i)+4)=C
goto ai
aj: *_i32(a,uint32(f)+12)=i
goto ak
l:return
}
func Fn14816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bb,b,ac,k,bc,bd,be,bf,bg,B,ad,c,bh,ae,e,bi int32
var bj,C,bk,af,bl,ag,ah,D,ai,n,bm,aj,ak,al,o,am int32
var E,f,an,ao,ap,aq,F,G,H,p,I,ar,as,J,K,at int32
var au,L,av,aw,ax,bn,d,ay,az,N,O,q,l,bo,r,aA int32
var aB,s,bp,t,aC,bq,br,bs,P,aD,Q,aE,aF,aG,bt,aH int32
var bu,aI,aJ,aK,bv,bw,bx,R,u,g,v,aL,aM,w,aN,by int32
var bz,bA,bB,S,aO,T,aP,aQ,aR,bC,bD,aS,U,bE,h,x int32
var i,y,aT,aU,z,aV,bF,bG,bH,bI,V,aW,W,aX,aY,aZ int32
var bJ,bK,a0,X,Y,Z,a1,a2,j,a3,bL,a4,aa,bM,bN,bO int32
var bP,a5,a6,a7,a8,a9,A,ba,ab int32
bb=m.G0
b=bb-32
m.G0=b
ac= *_i32(a,uint32(l3)+28)
k= *_i32(a,uint32(l0)+8)
bc= *_i32(a,uint32(l0)+12)
bd= *_i32(a,uint32(l3)+64)
switch bd-1{case 0:goto g
case 1:goto h
default:}
if ac==1{goto i
}
g: *_i32(a,uint32(b)+8)=255
be= *_i32(a,uint32(l1)+1028)
base.MemoryCopy(m,l2,l1,int32(1032))
B=be
ad=l1+1028
j:c=bc-k
bh= *_i32(a,uint32(ad))
if bh==2{goto k
}
ae=63
l:if uint32(c)<=uint32(ae){goto a
}
e=b+8
if l5&3!=0{goto m
}
if uint32(l6)<4096{goto n
}
bi= *_i32(a,uint32(e))
if uint32(bi)<=254{goto o
}
*_i32(a,uint32(e))=255
if uint32(c)<=1499{goto p
}
bn=Fn14786(m,l5,e,k,c,0,l5)
a=m.M
d=bn
b:if 4294967176<uint32(d){Z=d
goto d
}
if d==c{Y=1
goto e
}
if uint32(d)<=uint32(int32(uint32(c)>>7)+4){goto a
}
if 7<uint32(ac){goto q
}
ay=0
r:az=1024
N=l6-az
O=l5+az
if B==1{goto s
}
aK=B
t:base.MemoryFill(m,l2,int32(0),int32(1028))
bv= *_i32(a,uint32(b)+8)
bw=Fn14803(m,11,c,bv,O,N,l2,l5,ay)
a=m.M
bx= *_i32(a,uint32(b)+8)
R=Fn14797(m,l2,l5,bx,bw,O,N)
a=m.M
if 4294967176<uint32(R){Z=R
goto d
}
u= *_i32(a,uint32(b)+8)
g=0
if g<=u{goto u
}
U=g
v:bE= *_i32(a,uint32(b)+8)
h=Fn14796(m,l4+4,128,l2,bE,R,O,N)
a=m.M
if aK==0{goto c
}
x= *_i32(a,uint32(b)+8)
i=0
if i<=x{goto w
}
X=i
x:if uint32(c)<=uint32(X){goto c
}
if base.B2i32(uint32(h+12)<uint32(c))&base.B2i32(uint32(h+U)<uint32(X))!=0{goto c
}
base.MemoryCopy(m,l2,l1,int32(1032))
Y=3
e: *_i32(a,uint32(l4))=Y
*_i32(a,uint32(l4)+132)=0
y:a1= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(l0))
if a1==a2{goto z
}
a3=1032
bL= *_i32(a,uint32(l3)+28)
a4=212
Fn14817(m,b+8,l0,(a1-a2)>>3,l1+a3,l2+a3,l4+148,l4+281,bL,l5,l5+a4,l6-a4)
a=m.M
aa= *_i32(a,uint32(b)+20)
if 4294967176<uint32(aa){A=aa
goto A
}
bM= *_i32(a,uint32(b)+24)
bN= *_i32(a,uint32(b)+16)
bO= *_i32(a,uint32(b)+12)
bP= *_i32(a,uint32(b)+8)
a5=aa
a6=bN
a7=bO
a8=bM
a9=bP
B: *_i32(a,uint32(l4)+288)=a8
*_i32(a,uint32(l4)+144)=a6
*_i32(a,uint32(l4)+140)=a7
*_i32(a,uint32(l4)+136)=a9
A=a5
A: *_i32(a,uint32(l4)+284)=A
if 4294967177<=uint32(A){goto C
}
ba=0
D:ab=ba
f:m.G0=b+32
return ab
E: *_i32(a,uint32(l2)+1028)=1
*_i32(a,uint32(l4))=2
*_i32(a,uint32(l4)+132)=h
if 4294967176<uint32(h){ab=h
goto f
}
goto y
d: *_i32(a,uint32(l4)+132)=Z
ab=Z
goto f
a:Y=0
goto e
i:bf= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(b)+8)=255
bg= *_i32(a,uint32(l1)+1028)
base.MemoryCopy(m,l2,l1,int32(1032))
if bf!=0{goto a
}
B=bg
ad=l1+1028
goto j
h: *_i32(a,uint32(b)+8)=255
base.MemoryCopy(m,l2,l1,int32(1032))
goto a
k:ae=6
goto l
m:d= -1
goto b
n:d= -66
goto b
o:bj=Fn14786(m,l5,e,k,c,1,l5)
a=m.M
d=bj
goto b
p:base.MemoryFill(m,l5,int32(0),int32(1024))
if c==0{ax=0
*_i32(a,uint32(e))=ax
d=ax
goto b
}
C=k
F:bk=int32(*_u8(a,uint32(C)))
af=l5+bk<<2
bl= *_i32(a,uint32(af))
ag=1
*_i32(a,uint32(af))=bl+ag
ah=C+ag
if uint32(ah)<uint32(k+c){C=ah
goto F
}
D=l5+1020
ai=257
G:n=ai-1
bm= *_i32(a,uint32(D))
if bm==0{D=D-4
ai=n
goto G
}
aj=n-1
*_i32(a,uint32(e))=aj
ak=3
al=n&ak
o=0
if uint32(ak)<=uint32(aj){goto H
}
ar=o
as=o
I:J=as
K=l5+ar<<2
at=al
J:au= *_i32(a,uint32(K))
if uint32(J)<uint32(au){goto K
}
L=J
L:av=at-1
if av!=0{J=L
K=K+4
at=av
goto J
}
aw=L
M:d=aw
goto b
H:am=o
E=o
f=l5
N:an= *_i32(a,uint32(f+12))
ao= *_i32(a,uint32(f+8))
ap= *_i32(a,uint32(f+4))
aq= *_i32(a,uint32(f))
if uint32(E)<uint32(aq){goto O
}
F=E
P:if uint32(F)<uint32(ap){goto Q
}
G=F
R:if uint32(G)<uint32(ao){goto S
}
H=G
T:if uint32(H)<uint32(an){goto U
}
p=H
V:I=am+4
if n&-4!=I{am=I
E=p
f=f+16
goto N
}
if al==0{aw=p
goto M
}
ar=I
as=p
goto I
O:F=aq
goto P
Q:G=ap
goto R
S:H=ao
goto T
U:p=an
goto V
K:L=au
goto L
q:ay=2
goto r
s:q= *_i32(a,uint32(b)+8)
l=0
bo=int32(*_u8(a,uint32(l1)+1))
if uint32(q)<=uint32(bo){goto W
}
aJ=l
X:aK=base.B2i32(aJ!=0)
goto t
W:if q!=0{goto Y
}
aE=l
aF=l
Z:aG=aF<<2
bt= *_i32(a,uint32(l5+aG))
aH=0
bu=int32(*_u8(a,uint32(l1+4+aG)))
aI=aE|base.B2i32(bt!=aH)&base.B2i32(bu==aH)
aa:aJ=base.B2i32(aI==0)
goto X
Y:r=l1+8
aA=l
aB=l
s=l5
ab:bp=int32(*_u8(a,uint32(r)))
t=0
aC=4
bq= *_i32(a,uint32(s+aC))
br=int32(*_u8(a,uint32(r-aC)))
bs= *_i32(a,uint32(s))
P=base.B2i32(bp==t)&base.B2i32(bq!=t)|(aA|base.B2i32(br==t)&base.B2i32(bs!=t))
aD=8
Q=aB+2
if(q+1)&-2!=Q{r=r+aD
aA=P
aB=Q
s=s+aD
goto ab
}
if q&1!=0{aI=P
goto aa
}
aE=P
aF=Q
goto Z
u:if u==0{goto ac
}
v=l2+8
aL=g
aM=g
w=l5
ad:aN=4
by=int32(*_u8(a,uint32(v-aN)))
bz= *_i32(a,uint32(w))
bA=int32(*_u8(a,uint32(v)))
bB= *_i32(a,uint32(w+aN))
S=by*bz+aL+bA*bB
aO=8
T=aM+2
if(u+1)&-2!=T{v=v+aO
aL=S
aM=T
w=w+aO
goto ad
}
if u&1!=0{aS=S
goto ae
}
aP=S
aQ=T
af:aR=aQ<<2
bC=int32(*_u8(a,uint32(aR+(l2+4))))
bD= *_i32(a,uint32(l5+aR))
aS=bC*bD+aP
ae:U=int32(uint32(aS)>>3)
goto v
ac:aP=g
aQ=g
goto af
c:if uint32(h+U)<uint32(c){goto E
}
base.MemoryCopy(m,l2,l1,int32(1032))
goto a
w:if x==0{goto ag
}
y=l1+8
aT=i
aU=i
z=l5
ah:aV=4
bF=int32(*_u8(a,uint32(y-aV)))
bG= *_i32(a,uint32(z))
bH=int32(*_u8(a,uint32(y)))
bI= *_i32(a,uint32(z+aV))
V=bF*bG+aT+bH*bI
aW=8
W=aU+2
if(x+1)&-2!=W{y=y+aW
aT=V
aU=W
z=z+aW
goto ah
}
if x&1!=0{a0=V
goto ai
}
aX=V
aY=W
aj:aZ=aY<<2
bJ=int32(*_u8(a,uint32(aZ+(l1+4))))
bK= *_i32(a,uint32(l5+aZ))
a0=bJ*bK+aX
ai:X=int32(uint32(a0)>>3)
goto x
ag:aX=i
aY=i
goto aj
z: *_i64(a,uint32(l2)+uint32(_consts[89]))=0
j=0
*_i32(a,uint32(l2)+uint32(_consts[90]))=j
a5=j
a6=j
a7=j
a8=j
a9=j
goto B
C:ba=A
goto D
}
func Fn15829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,Q,c,R,S,b,T,U,f,V,W,s,X,Y,Z,t int32
var aa,ab,h,ac,i,ad,ae,af,u,v,ag,ah,j,ai,aj,w int32
var x,ak,al,y,am,z,A,an,ao,ap,aq,d,B,C,ar,k int32
var g,D,E,as,F,l,at,G,H,I,au,n,av,o,p,J int32
var K,q,L,aw,ax,ay,N,r,az,O,P,aA,aB,aC,aD int32
e=0
Q=m.G0
c=Q-16
m.G0=c
if l3==e{goto f
}
*_i32(a,uint32(l3)+100)=1
if l2==0{goto g
}
Z= *_i32(a,uint32(l2))
if Z!=4{goto h
}
h= *_i32(a,uint32(l3)+104)
ac= *_i32(a,uint32(h)+4)
if ac!=1{goto i
}
u= *_i32(a,uint32(l2)+52)
if u==0{goto j
}
v=Fn15739(m,u,10416,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if v==0{goto k
}
Fn15830(m,l3,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=Fn15834(m,l3,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if j==0{goto l
}
aj= *_i32(a,uint32(l3)+60)
*_i32(a,uint32(l3)+60)=j
w= *_i32(a,uint32(l2)+36)
if w!=0{goto m
}
A=j
n: *_i32(a,uint32(A)+4)=0
an=Fn15836(m,l3,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto o
}
p:ap= *_i32(a,uint32(l3)+60)
Fn15837(m,l3,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:aB= *_i32(a,uint32(l3)+100)
if aB!= -1{goto d
}
aC=int32(*_u8(a,uint32(l3)+28))
if aC&1!=0{goto d
}
Fn15831(m,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d: *_i32(a,uint32(l3)+60)=aj
b:m.G0=c+16
return
f:R= *(*int32)(unsafe.Add(a,_consts[91]))
S= *(*int32)(unsafe.Add(a,_consts[92]))
b=0
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=l1
T=Fn15158(m,b,R,S,b,b,19,1,2,b,l1,b,b,b,9724551,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto b
}
f=0
Fn15147(m,f,f,f,19,f)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
g:W=int32(*_u8(a,uint32(l1)))
if W==35{goto b
}
s=0
Fn15833(m,l3,s,1,9760739,l1,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l3)+40)
if Y==0{goto q
}
r: *_i32(a,uint32(l3)+100)= -1
goto b
q: *_i32(a,uint32(l3)+40)=37
goto r
h:t=0
Fn15833(m,l3,t,1,9726653,l1,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l3)+40)
if ab==0{goto s
}
t: *_i32(a,uint32(l3)+100)= -1
goto b
s: *_i32(a,uint32(l3)+40)=37
goto t
i:i=0
Fn15828(m,l3,23,i,i,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(l3)+28))
if ae&1==0{goto u
}
v: *_i32(a,uint32(l3)+100)= -1
goto b
u:Fn15831(m,l3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto v
j: *_i32(a,uint32(l3)+108)=l2
*_i32(a,uint32(l3)+100)=0
goto b
k: *_i32(a,uint32(l3)+100)= -1
goto b
l: *_i32(a,uint32(l3)+100)= -1
goto b
w:d= *_i32(a,uint32(l3)+64)
if d==0{goto c
}
B= *_i32(a,uint32(l3)+28)
C= *_i32(a,uint32(d))
if 0<C{goto x
}
y:I=base.B2i32(x==0)
*_i32(a,uint32(l3)+28)=B|1
Fn15838(m,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
n= *_i32(a,uint32(l3)+64)
av= *_i32(a,uint32(n))
if av<=0{O=n
P=I
goto z
}
o=n
p=I
e:J=0
K=J
q=J
L=o
A:aw= *_i32(a,uint32(L)+8)
ax= *_i32(a,uint32(aw+q))
Fn15837(m,l3,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N=K+1
r= *_i32(a,uint32(l3)+64)
az= *_i32(a,uint32(r))
if N<az{K=N
q=q+4
L=r
goto A
}
O=r
P=p
z:Fn15839(m,l3,O)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l3)+64)=0
if P!=0{goto B
}
C: *_i32(a,uint32(l3)+28)=B
goto c
m:x=Fn15835(m,l3,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if x!=0{goto D
}
E:z= *_i32(a,uint32(l3)+60)
if z==0{goto w
}
A=z
goto n
D: *_i32(a,uint32(l3)+100)= -1
al= *_i32(a,uint32(h)+8)
y=0
Fn15828(m,l3,24,al,y,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto E
o: *_i32(a,uint32(l3)+100)= -1
goto p
x:ar= *_i32(a,uint32(d)+8)
k=e
F:g= *_i32(a,uint32(ar+k<<2))
D=0
*_i32(a,uint32(g)+4)=D
*_i32(a,uint32(l3)+60)=g
E= *_i32(a,uint32(g)+8)
if E<=D{o=d
p=e
goto e
}
as= *_i32(a,uint32(g)+28)
F=E
l=as
G:at= *_i32(a,uint32(l))
if at==0{goto H
}
H=k+1
if H!=C{k=H
goto F
}
goto y
H:G=F-1
if G!=0{F=G
l=l+4
goto G
}
o=d
p=e
goto e
B: *_i32(a,uint32(l3)+100)= -1
goto C
}
func Fn16215(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,d,F,G,n,H,o,I,J,K,t,g,h,L int32
var N,O,P,b,Q,R,S,T,p,U,V,W,X,Y,q,Z int32
var u,v,w,aa,x,y,i,z,ab,ac,r,ad,ae,af,ag,A int32
var j,k,ah,ai,B,aj,c,ak,al,am,s,an,ao,ap,l,aq int32
var e,f int64
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
d=E-48
m.G0=d
if l0==0{goto b
}
switch l1{case 0:goto g
case 1:goto h
default:}
*_i32(a,uint32(d))=8536904
Fn16140(m,l0,12,9742251,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=d+48
return
f:base.Wasm_trap_unreachable()
for{}
h:q= *_i32(a,uint32(l0)+20)
if q<=0{goto i
}
u=1
v=q-u
*_i32(a,uint32(l0)+20)=v
w= *_i32(a,uint32(l0)+28)
if q!=u{goto j
}
x=0
k: *_i32(a,uint32(l0)+16)=x
y=w+v<<2
i= *_i32(a,uint32(y))
z=0
*_i32(a,uint32(y))=z
if i==z{goto l
}
ac= *_i32(a,uint32(i))
if ac==4{l=i
goto c
}
r=Fn16151(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if r==0{goto m
}
n:af= *_i32(a,uint32(l0)+12)
Fn16146(m,af,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A= *_i32(a,uint32(l0)+12)
if A==0{goto e
}
j= *_i32(a,uint32(A)+200)
if j==0{goto e
}
k= *_i32(a,uint32(j)+4)
if k==0{goto e
}
*_i32(a,uint32(k))=4
ah= *_i32(a,uint32(k)+24)
*_i32(a,uint32(j)+4)=ah
*_i32(a,uint32(k)+24)=r
ai= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=ai-1
l=k
c:Fn16145(m,l0,l)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
g:F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(F)+4)
n=Fn15408(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n==0{goto o
}
p:t= *_i32(a,uint32(l0)+12)
if t==0{goto d
}
g= *_i32(a,uint32(t)+200)
if g==0{goto d
}
h= *_i32(a,uint32(g)+4)
if h==0{goto d
}
*_i32(a,uint32(h))=4
L= *_i32(a,uint32(h)+24)
*_i32(a,uint32(g)+4)=L
*_i32(a,uint32(h)+24)=n
N= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=N-1
Fn16145(m,l0,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
d:P= *(*int32)(unsafe.Add(a,_consts[93]))
b=m.T0[P].(func(*base.Module,int32)int32)(m,48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b!=0{goto q
}
S= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[S].(func(*base.Module,int32))(m,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
p= *_i32(a,uint32(l0)+12)
if p!=0{goto r
}
s:Fn16145(m,l0,0)
a=m.M
X=m.ExcPending
if X==0{goto b
}
a:return
o: *_i32(a,uint32(l0)+8)=15
o= *_i32(a,uint32(l0)+12)
if o==0{goto d
}
I= *_i32(a,uint32(o)+132)
J= *_i32(a,uint32(o)+128)
Fn15147(m,I,0,J,12,o+136)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto p
q:e=0
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b))=4
Fn16145(m,l0,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
r:U= *_i32(a,uint32(p)+132)
V= *_i32(a,uint32(p)+128)
Fn15147(m,U,0,V,12,p+136)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto s
i: *_i32(a,uint32(d)+16)=8648501
Fn16140(m,l0,23,9742251,d+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
j:aa= *_i32(a,uint32(w+q<<2-8))
x=aa
goto k
l: *_i32(a,uint32(d)+32)=9007568
Fn16140(m,l0,10,9742251,d+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
m:Fn16138(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto n
e:B=0
aj= *(*int32)(unsafe.Add(a,_consts[93]))
c=m.T0[aj].(func(*base.Module,int32)int32)(m,48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c!=0{goto t
}
al= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[al].(func(*base.Module,int32))(m,r)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
s= *_i32(a,uint32(l0)+12)
if s==0{l=B
goto c
}
an= *_i32(a,uint32(s)+132)
ao= *_i32(a,uint32(s)+128)
Fn15147(m,an,0,ao,12,s+136)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
l=B
goto c
t:f=0
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c))=f
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i32(a,uint32(c)+24)=r
*_i32(a,uint32(c))=4
l=c
goto c
}
func Fn16960(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,p,X,i,q,r,f,g,Y,Z,aa,s,ab,t,j,ac int32
var ad,ae,af,ag,u,v,ah,ai,aj,ak,al,am,w,x,b,h int32
var c,y,z,A,B,an,C,D,ao,ap,aq,E,F,ar,k,as int32
var at,au,av,G,H,I,aw,J,K,l,L,N,O,ax,n,ay int32
var e,P,az,Q,aA,aB,R,S,o,T,aC,d,U,aD,aE,V int32
W= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(W))
if p==65536{goto i
}
if p!=131071{goto j
}
i=24124560
k:q= *_i32(a,uint32(i))
if q==0{goto f
}
if l1==256{goto l
}
r=l1
m:f=q
g=i
n:if l1!=f{goto o
}
ab= *_i32(a,uint32(l0)+60)
if ab!=0{goto p
}
t=4
q:j= *_i32(a,uint32(g+t))
if j==0{goto b
}
ac=m.T0[j].(func(*base.Module)int32)(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto e
}
ae=Fn16939(m,l0,ac)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if ae!=0{goto b
}
if l1!=772{goto a
}
ag= *_i32(a,uint32(l0)+60)
if ag==0{goto a
}
u= *_i32(a,uint32(l0)+4)
if u==0{goto b
}
v= *_i32(a,uint32(l0)+2596)
if v==0{goto b
}
ah= *_i32(a,uint32(u)+336)
if ah!=0{goto a
}
ai= *_i32(a,uint32(v)+336)
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+1976)
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+1980)
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+1784)
am= *_i32(a,uint32(al)+52)
if am!=0{goto a
}
w= *_i32(a,uint32(l0)+188)
if w==0{goto b
}
x=0
b=x
h=x
c=w
r:if int32(1)<<(uint(b)%32)&116!=0{goto s
}
y=0
t:if y!=0{d=c
goto c
}
if b<0{d=c
goto c
}
if c<=b{d=c
goto c
}
z= *_i32(a,uint32(l0)+60)
if z!=0{goto u
}
A=4160
v:B= *_i32(a,uint32(l0+A))
if B==0{goto w
}
C= *_i32(a,uint32(l0)+1784)
if z!=0{goto x
}
D=4164
y:ao= *_i32(a,uint32(l0+D))
ap=Fn37982(m,B,2,ao)
a=m.M
if ap==0{E=C
goto g
}
aq= *_i32(a,uint32(C)+20)
k=aq
z:as= *_i32(a,uint32(k+h+4))
if as==0{d=c
goto c
}
if b!=3{goto a
}
at= *_i32(a,uint32(k)+64)
au=Fn16613(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto e
}
G= *_i32(a,uint32(l0)+1784)
H= *_i32(a,uint32(G)+36)
if H!=0{goto A
}
I= *_i32(a,uint32(l0)+4)
aw= *_i32(a,uint32(I)+972)
J=I+964
K=aw
B:l=0
L= *_i32(a,uint32(J))
if L==l{o=l
goto h
}
N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(N)+960)
if O==0{o=l
goto h
}
ax= *_i32(a,uint32(N)+968)
n=0
C:ay=int32(*_u16(a,uint32(K+n<<1)))
e=ax+36
P=O
D:az=int32(*_u16(a,uint32(e-28)))
if ay!=az{goto E
}
aA= *_i32(a,uint32(e))
if aA==0{goto d
}
aB= *_i32(a,uint32(e-16))
if aB!=408{goto d
}
R= *_i32(a,uint32(e-4))
if R==0{goto d
}
if R!=au{goto d
}
o=1
h:T=o
F:if T!=0{goto a
}
aC= *_i32(a,uint32(l0)+188)
d=aC
c:U=b+1
if uint32(U)<uint32(d){b=U
h=h+20
c=d
goto r
}
b:V= *_i32(a,uint32(g)+12)
if V!=0{f=V
g=g+12
goto n
}
f:return 0
i:i=24124496
goto k
j:X= *_i32(a,uint32(l0)+36)
return base.B2i32(l1==X)
l:r=65280
goto m
o:Y= *_i32(a,uint32(l0)+12)
Z= *_i32(a,uint32(Y)+116)
aa=int32(*_u8(a,uint32(Z)+40))
if aa&8==0{goto G
}
if f==256{goto H
}
s=f
I:if r<=s{goto f
}
goto b
G:if l1<f{goto b
}
goto f
H:s=65280
goto I
p:t=8
goto q
e:return 0
a:if l2!=0{goto J
}
K:return 1
s:y=base.B2i32(uint32(b)<=6)
goto t
g:F= *_i32(a,uint32(E)+20)
ar= *_i32(a,uint32(F+h))
if ar==0{d=c
goto c
}
k=F
goto z
u:A=4168
goto v
w:an= *_i32(a,uint32(l0)+1784)
E=an
goto g
x:D=4172
goto y
A:J=G+40
K=H
goto B
L:T=0
goto F
d:S=n+1
if S!=L{n=S
goto C
}
goto L
E:Q=P-1
if Q!=0{e=e+60
P=Q
goto D
}
goto d
J:aD=m.T0[j].(func(*base.Module)int32)(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto e
}
*_i32(a,uint32(l2))=aD
goto K
}
func Fn17617(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,H,e,I,J,K,L,N,O,P,f,v,Q,R,w,S int32
var x,T,U,V,c,n,h,W,X,b,y,z,A,Y,k,Z int32
var aa,ab,o,p,ac,ad,q,l,ae,af,ag,ah,ai,i,aj,ak int32
var r,s,t,al,B,g,am,an,ao,ap,aq,C,ar,D,E,as int32
var at,F,au,av,G,u,aw,ax,j int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int64
d=0
H=m.G0
e=H-16
m.G0=e
*_i32(a,uint32(e)+12)=d
I= *_i32(a,uint32(l0))
switch I+1{case 0:f=d
goto b
case 1:goto i
default:}
P= *_i32(a,uint32(l0)+4)
f=base.B2i32(P!=0)
b:v=f
j:if v==0{goto k
}
x= *_i32(a,uint32(l0))
if x==0{goto l
}
V= *_i32(a,uint32(l0)+8)
c=V
m:if c<0{goto n
}
if l1==0{j=c
goto c
}
n= *_i32(a,uint32(l1))
if n!=0{goto o
}
h=Fn18826(m,c,9122469,227)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(e)+12)=h
if h==0{u=d
goto e
}
X= *_i32(a,uint32(l0))
b=h
y=X
z=h
A=h
p: *_i32(a,uint32(l1))=z
if y!=0{goto q
}
Y=0
*_u8(a,uint32(b))=uint8(Y)
k= *_i32(a,uint32(l0)+12)
ay= *_i64(a,uint32(k)+24)
*_i64(a,uint32(b)+25)=ay
az= *_i64(a,uint32(k)+16)
*_i64(a,uint32(b)+17)=az
aA= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+9)=aA
aB= *_i64(a,uint32(k))
*_i64(a,uint32(b)+1)=aB
aC=int64(*_u8(a,uint32(l0)+31))
*_u8(a,uint32(b)+33)=uint8(aC)
aD=int64(*_u16(a,uint32(l0)+30))
*_u8(a,uint32(b)+34)=uint8(aD)
aE= *_i64(a,uint32(l0)+24)
aF=int64(uint64(aE)>>40)
*_u8(a,uint32(b)+35)=uint8(aF)
aG=int64(*_u32(a,uint32(l0)+28))
*_u8(a,uint32(b)+36)=uint8(aG)
aH= *_i64(a,uint32(l0)+24)
aI=int64(uint64(aH)>>24)
*_u8(a,uint32(b)+37)=uint8(aI)
aJ= *_i64(a,uint32(l0)+24)
aK=int64(uint64(aJ)>>16)
*_u8(a,uint32(b)+38)=uint8(aK)
aL= *_i64(a,uint32(l0)+24)
aM=int64(uint64(aL)>>8)
*_u8(a,uint32(b)+39)=uint8(aM)
aN= *_i64(a,uint32(l0)+24)
*_u8(a,uint32(b)+40)=uint8(aN)
Z= *_i32(a,uint32(l0)+36)
aa=int32(uint32(Z)>>8)
*_u8(a,uint32(b)+41)=uint8(aa)
ab= *_i32(a,uint32(l0)+36)
*_u8(a,uint32(b)+42)=uint8(ab)
o=b+43
*_i32(a,uint32(e)+12)=o
p= *_i32(a,uint32(l0)+36)
if p!=0{goto r
}
s:q=e+12
l=0
ae= *_i32(a,uint32(l0))
if ae!=0{i=l
goto d
}
af=int32(*_u8(a,uint32(l0)+40))
if af!=4{i=l
goto d
}
ag=int32(*_u8(a,uint32(l0)+41))
if ag&253!=1{i=l
goto d
}
ah= *_i32(a,uint32(l0)+44)
if ah==0{i=l
goto d
}
ai= *_i32(a,uint32(l0)+48)
i=base.B2i32(ai!=0)
d:if i==0{goto t
}
aj= *_i32(a,uint32(l0))
if aj!=0{goto u
}
ak= *_i32(a,uint32(l0)+48)
r=ak+4
if q==0{goto f
}
s= *_i32(a,uint32(q))
if s!=0{goto v
}
t=Fn18826(m,r,9122469,180)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if t==0{goto g
}
B=t
g=t
w: *_i32(a,uint32(q))=B
am=int32(*_u8(a,uint32(l0)+40))
*_u8(a,uint32(g))=uint8(am)
an=int32(*_u8(a,uint32(l0)+41))
*_u8(a,uint32(g)+1)=uint8(an)
ao= *_i32(a,uint32(l0)+48)
ap=int32(uint32(ao)>>8)
*_u8(a,uint32(g)+2)=uint8(ap)
aq= *_i32(a,uint32(l0)+48)
*_u8(a,uint32(g)+3)=uint8(aq)
C= *_i32(a,uint32(l0)+48)
if C==0{goto f
}
ar= *_i32(a,uint32(l0)+44)
base.MemoryCopy(m,g+4,ar,C)
f:G=r
x:if 0<G{j=c
goto c
}
u=A
e:Fn18829(m,u,9122469,251)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
n:j= -1
c:m.G0=e+16
return j
q:if c==0{j=c
goto c
}
ax= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,b,ax,c)
j=c
goto c
i:J= *_i32(a,uint32(l0)+12)
if J==0{f=d
goto b
}
K=int32(*_u8(a,uint32(l0)+40))
if K!=4{f=d
goto b
}
L=int32(*_u8(a,uint32(l0)+41))
if L&253!=1{f=d
goto b
}
N= *_i32(a,uint32(l0)+44)
if N==0{f=d
goto b
}
O= *_i32(a,uint32(l0)+48)
v=base.B2i32(O!=0)
goto j
k:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9122469,204,9196174)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=0
Fn17930(m,50,106,w,w)
a=m.M
S=m.ExcPending
if S==0{u=d
goto e
}
a:return 0
l:T= *_i32(a,uint32(l0)+36)
U= *_i32(a,uint32(l0)+48)
c=T+U+47
goto m
o:b=n
y=x
z=n+c
A=0
goto p
r:if p!=0{goto y
}
z:ad= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(e)+12)=o+ad
goto s
y:ac= *_i32(a,uint32(l0)+32)
base.MemoryCopy(m,o,ac,p)
goto z
g:Fn18829(m,0,9122469,194)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
G= -1
goto x
h:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9122469,E,8909132)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F=0
Fn17930(m,50,D,F,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto g
t:D=107
E=159
goto h
u:D=103
E=164
goto h
v:B=s+r
g=s
goto w
}
func Fn17639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dV,dW,bt,e,h,z,dX,dY,bu,dZ,c,N,O,d0,d1,s int32
var t,f,ax,bv,ay,bw,A,B,bx,by,az,bz,bA,aA,bB,bC int32
var bD,bE,bF,P,d2,bG,aB,bH,aC,bI,aD,bJ,bK,bL,bM,bN int32
var Q,bO,d3,R,bP,bQ,aE,aF,S,bR,bS,d4,T,bT,bU,d5 int32
var U,bV,bW,bX,bY,C,bZ,d6,V,b0,aG,aH,W,b1,b2,d7 int32
var X,b3,b4,d8,Y,b5,b6,b7,k,b8,d9,ea,eb,aI,ec,d int32
var b9,Z,aa,ed,ee,u,v,g,aJ,ca,aK,cb,D,E,cc,cd int32
var aL,ce,cf,aM,cg,ch,ci,cj,ck,ab,ef,cl,aN,cm,aO,cn int32
var aP,co,cp,cq,cr,cs,ac,ct,eg,ad,cu,cv,aQ,aR,ae,cw int32
var cx,eh,af,cy,cz,ei,ag,cA,cB,cC,cD,F,cE,ej,ah,cF int32
var aS,aT,ai,cG,cH,ek,aj,cI,cJ,el,ak,cK,cL,cM,l,aU int32
var cN,em,en,eo,ep,i,eq,er,es,et,eu,ev,ew,b,cO,cP int32
var cQ,cR,cS,aV,n,o,p,cT,aW,cU,cV,cW,cX,al,cY,aX int32
var cZ,aY,c0,aZ,c1,a0,c2,a1,c3,G,a2,a3,a4,a5,q,c4 int32
var c5,c6,c7,c8,c9,a6,da,am,an,ao,a7,db,dc,dd,de,a8 int32
var df,dg,dh,di,dj,a9,dk,ba,w,x,y,dl,H,bb,bc,bd int32
var be,bf,bg,I,J,dm,ap,bh,dn,do,K,aq,ar,as,at,bi int32
var bj,dp,dq,dr,bk,bl,ds,ex,ey,j,ez,eA,eB,eC,eD,eE int32
var eF,dt,eG,au,bm,eH,du,bn,L,bo int32
var eI,dv,eJ,dw,dx,eK,r,dy,eL,dz,dA,eM,dB,eN,dC,dD int64
var eO,dE,dF,eP,dG,eQ,dH,eR,bp,dI,eS,eT,dJ,eU,eV,av int64
var dK,eW,eX,dL,eY,eZ,dM,bq,dN,e0,e1,dO,br,dP,e2,e3 int64
var dQ,e4,e5,aw,dR,e6,e7,dS,e8,e9,dT,dU,bs int64
_=dY
dV=m.G0
dW=m.G4
if dV-dW<65536{goto l
}
bt=m.G0
e=bt+ -64
m.G0=e
h= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1)+4)
dX= *_i32(a,uint32(l1)+12)
if base.B2i32(dX!=0)==0{goto m
}
n:d9=Fn17352(m,l0,l1,24165668,l3)
a=m.M
ea=m.ExcPending
if ea!=0{goto c
}
L=d9
d:m.G0=e- -64
return L
l:base.Wasm_trap_unreachable()
for{}
o:eb=24165668
aI=0
ec=m.G0
d=ec-16
if l1!=0{goto p
}
b9=aI
q:if b9==0{goto r
}
Z= *_i32(a,uint32(l1))
aa= *(*int32)(unsafe.Add(a,_consts[95]))
ed=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if ed&4==0{goto s
}
t:u= *(*int32)(unsafe.Add(a,_consts[97]))
v= *_i32(a,uint32(l1)+4)
if u<v{goto u
}
g=v
v:if g<=0{ac=aI
goto w
}
aJ=aa
ca=aI
aK=Z
cb=g
x:D= *_i32(a,uint32(aJ))
E= *_i32(a,uint32(aK))
cc=D^E
cd=31
aL=(D-E^E|cc^D)>>(uint(cd)%32)
*_i32(a,uint32(d)+12)=aL
ce= -1
cf=aL^ce
*_i32(a,uint32(d)+12)=cf
aM=(E^(D^(E-D)|cc))>>(uint(cd)%32)
*_i32(a,uint32(d)+12)=aM
cg=aM^ce
*_i32(a,uint32(d)+12)=cg
ch=1
ci=cg&(aL|ca&cf)|aM&ch
cj=4
ck=cb-ch
if ck!=0{aJ=aJ+cj
ca=ci
aK=aK+cj
cb=ck
goto x
}
ac=ci
w:if u<=v{F=ac
goto e
}
ct=u-g
if ct&1!=0{goto y
}
aQ=ac
aR=g
z:if ct==1{F=aQ
goto e
}
ae=aa+aR<<2
cw=u-aR
cx=aQ
A:eh= *_i32(a,uint32(ae))
if eh!=0{goto B
}
af= -1
C: *_i32(a,uint32(d)+12)=af
cy= -1
cz=af^cy
*_i32(a,uint32(d)+12)=cz
ei= *_i32(a,uint32(ae+4))
if ei!=0{goto D
}
ag=cy
E: *_i32(a,uint32(d)+12)=ag
cA=ag^ -1
*_i32(a,uint32(d)+12)=cA
cB=1
cC=cA&cB|ag&(cz&cB|cx&af)
cD=cw-2
if cD!=0{ae=ae+8
cw=cD
cx=cC
goto A
}
F=cC
e:if v<=u{l=F
goto a
}
cE=v-g
if cE&1!=0{goto F
}
aS=F
aT=g
G:if cE==1{l=aS
goto a
}
ai=Z+aT<<2
cG=v-aT
cH=aS
H:ek= *_i32(a,uint32(ai))
if ek!=0{goto I
}
aj= -1
J: *_i32(a,uint32(d)+12)=aj
cI= -1
cJ=aj^cI
*_i32(a,uint32(d)+12)=cJ
el= *_i32(a,uint32(ai+4))
if el!=0{goto K
}
ak=cI
L: *_i32(a,uint32(d)+12)=ak
cK=ak^ -1
*_i32(a,uint32(d)+12)=cK
cL=cK|ak&(cJ|cH&aj)
cM=cG-2
if cM!=0{ai=ai+8
cG=cM
cH=cL
goto H
}
l=cL
a:aU=l
M:if aU==0{goto N
}
if 0<aU{goto O
}
if l0!=l1{goto P
}
b=h
Q:if 8<=z{goto R
}
S:cP=7
if z<=cP{goto T
}
cQ=z
U:cR=cQ<<2
cS=56-cR
if cS==0{goto f
}
base.MemoryFill(m,cR+e+8,int32(0),cS)
f:eI=int64(*_u32(a,uint32(b)))
dv=int64(*_u32(a,uint32(e)+52))
eJ=int64(*_u32(a,uint32(e)+36))
dw=dv+eJ
dx=eI-dw
*_u32(a,uint32(b))=uint32(dx)
eK=int64(*_u32(a,uint32(b)+4))
r=32
dy=int64(*_u32(a,uint32(e)+56))
eL=int64(*_u32(a,uint32(e)+40))
dz=dy+eL
dA=eK+dx>>(uint(r)%64)-dz
*_u32(a,uint32(b)+4)=uint32(dA)
eM=int64(*_u32(a,uint32(b)+8))
dB=int64(*_u32(a,uint32(e)+60))
eN=int64(*_u32(a,uint32(e)+44))
dC=dB+eN
dD=eM+dA>>(uint(r)%64)-dC
*_u32(a,uint32(b)+8)=uint32(dD)
eO=int64(*_u32(a,uint32(b)+12))
dE=int64(*_u32(a,uint32(e)+48))
dF=dw+eO+dD>>(uint(r)%64)-dE
*_u32(a,uint32(b)+12)=uint32(dF)
eP=int64(*_u32(a,uint32(b)+16))
dG=eP+(dz-dv)+dF>>(uint(r)%64)
*_u32(a,uint32(b)+16)=uint32(dG)
eQ=int64(*_u32(a,uint32(b)+20))
dH=eQ+(dC-dy)+dG>>(uint(r)%64)
*_u32(a,uint32(b)+20)=uint32(dH)
eR=int64(*_u32(a,uint32(b)+24))
bp=eR+(dE-dB)+dH>>(uint(r)%64)
*_u32(a,uint32(b)+24)=uint32(bp)
aV=base.I32_wrap_i64(int64(uint64(bp)>>(uint(r)%64)))
if 0<aV{goto V
}
if 0<=bp{bk=1
bl=11135
goto g
}
w=b
x=b
y=(aV^-1)*28+24165984
dl=7
dI=0
W:eS=int64(*_u32(a,uint32(y)))
eT=int64(*_u32(a,uint32(x)))
dJ=eS+(dI+eT)
*_u32(a,uint32(w))=uint32(dJ)
H=4
eU=int64(*_u32(a,uint32(y+H)))
eV=int64(*_u32(a,uint32(x+H)))
av=32
dK=eU+eV+int64(uint64(dJ)>>(uint(av)%64))
*_u32(a,uint32(w+H))=uint32(dK)
bb=8
eW=int64(*_u32(a,uint32(y+bb)))
eX=int64(*_u32(a,uint32(x+bb)))
dL=eW+eX+int64(uint64(dK)>>(uint(av)%64))
*_u32(a,uint32(w+bb))=uint32(dL)
bc=12
eY=int64(*_u32(a,uint32(y+bc)))
eZ=int64(*_u32(a,uint32(x+bc)))
dM=eY+eZ+int64(uint64(dL)>>(uint(av)%64))
*_u32(a,uint32(w+bc))=uint32(dM)
bq=int64(uint64(dM)>>(uint(av)%64))
bd=16
be=w+bd
bf=y+bd
bg=x+bd
I=dl-H
if uint32(H)<=uint32(I){w=be
x=bg
y=bf
dl=I
dI=bq
goto W
}
if I==0{bs=bq
goto h
}
dN=bq
J=0
dm=I
X:e0=int64(*_u32(a,uint32(bf+J)))
e1=int64(*_u32(a,uint32(bg+J)))
dO=e0+(dN+e1)
*_u32(a,uint32(be+J))=uint32(dO)
br=int64(uint64(dO)>>32)
ap=J+4
bh=dm-1
if bh!=0{dN=br
J=ap
dm=bh
goto X
}
if uint32(I)<4{bs=br
goto h
}
dn=0
do=dn
dP=br
K=dn
Y:aq=K+(be+ap)
ar=K+(bf+ap)
e2=int64(*_u32(a,uint32(ar)))
as=K+(bg+ap)
e3=int64(*_u32(a,uint32(as)))
dQ=e2+(dP+e3)
*_u32(a,uint32(aq))=uint32(dQ)
at=4
e4=int64(*_u32(a,uint32(ar+at)))
e5=int64(*_u32(a,uint32(as+at)))
aw=32
dR=e4+(e5+int64(uint64(dQ)>>(uint(aw)%64)))
*_u32(a,uint32(aq+at))=uint32(dR)
bi=8
e6=int64(*_u32(a,uint32(ar+bi)))
e7=int64(*_u32(a,uint32(as+bi)))
dS=e6+(e7+int64(uint64(dR)>>(uint(aw)%64)))
*_u32(a,uint32(aq+bi))=uint32(dS)
bj=12
e8=int64(*_u32(a,uint32(ar+bj)))
e9=int64(*_u32(a,uint32(as+bj)))
dT=e8+(e9+int64(uint64(dS)>>(uint(aw)%64)))
*_u32(a,uint32(aq+bj))=uint32(dT)
dU=int64(uint64(dT)>>(uint(aw)%64))
dp=do+at
if bh!=dp{do=dp
dP=dU
K=K+16
goto Y
}
bs=dU
h:dq=base.I32_wrap_i64(bs)
if dq!=0{goto Z
}
dr=11136
aa:bk=dq
bl=dr
g:if bk!=0{goto ab
}
ds=e
ac:ex=m.T0[bl].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,b,24165984,7)
a=m.M
ey=m.ExcPending
if ey!=0{goto c
}
if ex!=0{goto ad
}
j=e
ae:ez= *_i32(a,uint32(j))
*_i32(a,uint32(b))=ez
eA= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=eA
eB= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+8)=eB
eC= *_i32(a,uint32(j)+12)
*_i32(a,uint32(b)+12)=eC
eD= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+16)=eD
eE= *_i32(a,uint32(j)+20)
*_i32(a,uint32(b)+20)=eE
eF= *_i32(a,uint32(j)+24)
*_i32(a,uint32(b)+24)=eF
dt=7
*_i32(a,uint32(l0)+4)=dt
eG= *_i32(a,uint32(l0))
au=dt
bm=eG+28-4
af:eH= *_i32(a,uint32(bm))
if eH!=0{bn=au
goto ag
}
du=1
if du<au{au=au-du
bm=bm-4
goto af
}
bn=0
ag: *_i32(a,uint32(l0)+4)=bn
if bn==0{goto ah
}
i:L=1
goto d
m:dY=24165896
bu=0
dZ=m.G0
c=dZ-16
if l1==0{goto ai
}
N= *(*int32)(unsafe.Add(a,_consts[98]))
O= *_i32(a,uint32(l1))
d0=int32(*_u8(a,uint32(l1)+16))
if d0&4==0{goto aj
}
ak:s= *_i32(a,uint32(l1)+4)
t= *(*int32)(unsafe.Add(a,_consts[99]))
if s<t{goto al
}
f=t
am:if f<=0{Q=bu
goto an
}
ax=O
bv=bu
ay=N
bw=f
ao:A= *_i32(a,uint32(ax))
B= *_i32(a,uint32(ay))
bx=A^B
by=31
az=(A-B^B|bx^A)>>(uint(by)%32)
*_i32(a,uint32(c)+12)=az
bz= -1
bA=az^bz
*_i32(a,uint32(c)+12)=bA
aA=(B^(A^(B-A)|bx))>>(uint(by)%32)
*_i32(a,uint32(c)+12)=aA
bB=aA^bz
*_i32(a,uint32(c)+12)=bB
bC=1
bD=bB&(az|bv&bA)|aA&bC
bE=4
bF=bw-bC
if bF!=0{ax=ax+bE
bv=bD
ay=ay+bE
bw=bF
goto ao
}
Q=bD
an:if s<=t{C=Q
goto j
}
bO=s-f
if bO&1!=0{goto ap
}
aE=Q
aF=f
aq:if bO==1{C=aE
goto j
}
S=O+aF<<2
bR=s-aF
bS=aE
ar:d4= *_i32(a,uint32(S))
if d4!=0{goto as
}
T= -1
at: *_i32(a,uint32(c)+12)=T
bT= -1
bU=T^bT
*_i32(a,uint32(c)+12)=bU
d5= *_i32(a,uint32(S+4))
if d5!=0{goto au
}
U=bT
av: *_i32(a,uint32(c)+12)=U
bV=U^ -1
*_i32(a,uint32(c)+12)=bV
bW=1
bX=bV&bW|U&(bU&bW|bS&T)
bY=bR-2
if bY!=0{S=S+8
bR=bY
bS=bX
goto ar
}
C=bX
j:if t<=s{k=C
goto b
}
bZ=t-f
if bZ&1!=0{goto aw
}
aG=C
aH=f
ax:if bZ==1{k=aG
goto b
}
W=N+aH<<2
b1=t-aH
b2=aG
ay:d7= *_i32(a,uint32(W))
if d7!=0{goto az
}
X= -1
aA: *_i32(a,uint32(c)+12)=X
b3= -1
b4=X^b3
*_i32(a,uint32(c)+12)=b4
d8= *_i32(a,uint32(W+4))
if d8!=0{goto aB
}
Y=b3
aC: *_i32(a,uint32(c)+12)=Y
b5=Y^ -1
*_i32(a,uint32(c)+12)=b5
b6=b5|Y&(b4|b2&X)
b7=b1-2
if b7!=0{W=W+8
b1=b7
b2=b6
goto ay
}
k=b6
b:b8=k
aD:if b8<0{goto o
}
goto n
ai:b8=0-base.B2i32(l1==0)
goto aD
aE:P= *_i32(a,uint32(l1)+4)
d2= *(*int32)(unsafe.Add(a,_consts[99]))
bG=P-d2
if bG!=0{k=bG
goto b
}
aB=0
if P<=aB{k=aB
goto b
}
bH=P<<2-4
aC=bH+N
bI=P+1
aD=O+bH
aF:bJ= *_i32(a,uint32(aD))
bK= *_i32(a,uint32(aC))
if bJ==bK{goto aG
}
if uint32(bK)<uint32(bJ){goto aH
}
bN= -1
aI:k=bN
goto b
aj:d1=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if d1&4==0{goto aE
}
goto ak
al:f=s
goto am
aG:bL=4
bM=bI-1
if 2<=bM{aC=aC-bL
bI=bM
aD=aD-bL
goto aF
}
k=aB
goto b
aH:bN=1
goto aI
ap:d3= *_i32(a,uint32(O+f<<2))
if d3!=0{goto aJ
}
R= -1
aK: *_i32(a,uint32(c)+12)=R
bP=R^ -1
*_i32(a,uint32(c)+12)=bP
bQ=1
aE=bP&bQ|R&Q
aF=f+bQ
goto aq
aJ:R=0
goto aK
as:T=0
goto at
au:U=0
goto av
aw:d6= *_i32(a,uint32(N+f<<2))
if d6!=0{goto aL
}
V= -1
aM: *_i32(a,uint32(c)+12)=V
b0=V^ -1
*_i32(a,uint32(c)+12)=b0
aG=b0|V&C
aH=f+1
goto ax
aL:V=0
goto aM
az:X=0
goto aA
aB:Y=0
goto aC
c:return 0
p:b9=eb
goto q
r:aU=base.B2i32(l1==0)-0
goto M
aN:ab= *(*int32)(unsafe.Add(a,_consts[97]))
ef= *_i32(a,uint32(l1)+4)
cl=ab-ef
if cl!=0{l=cl
goto a
}
aN=0
if ab<=aN{l=aN
goto a
}
cm=ab<<2-4
aO=cm+Z
cn=ab+1
aP=aa+cm
aO:co= *_i32(a,uint32(aP))
cp= *_i32(a,uint32(aO))
if co==cp{goto aP
}
if uint32(cp)<uint32(co){goto aQ
}
cs= -1
aR:l=cs
goto a
s:ee=int32(*_u8(a,uint32(l1)+16))
if ee&4==0{goto aN
}
goto t
u:g=u
goto v
aP:cq=4
cr=cn-1
if 2<=cr{aO=aO-cq
cn=cr
aP=aP-cq
goto aO
}
l=aN
goto a
aQ:cs=1
goto aR
y:eg= *_i32(a,uint32(aa+g<<2))
if eg!=0{goto aS
}
ad= -1
aT: *_i32(a,uint32(d)+12)=ad
cu=ad^ -1
*_i32(a,uint32(d)+12)=cu
cv=1
aQ=cu&cv|ad&ac
aR=g+cv
goto z
aS:ad=0
goto aT
B:af=0
goto C
D:ag=0
goto E
F:ej= *_i32(a,uint32(Z+g<<2))
if ej!=0{goto aU
}
ah= -1
aV: *_i32(a,uint32(d)+12)=ah
cF=ah^ -1
*_i32(a,uint32(d)+12)=cF
aS=cF|ah&F
aT=g+1
goto G
aU:ah=0
goto aV
I:aj=0
goto J
K:ak=0
goto L
N:cN=0
*_i32(a,uint32(l0)+4)=cN
*_i32(a,uint32(l0)+12)=cN
goto i
O:if l0==l1{L=1
goto d
}
em=Fn17312(m,l0,l1)
a=m.M
en=m.ExcPending
if en!=0{goto c
}
L=base.B2i32(em!=0)
goto d
P:eo=Fn17313(m,l0,7)
a=m.M
ep=m.ExcPending
if ep!=0{goto c
}
if eo!=0{i= *_i32(a,uint32(l0))
eq= *_i32(a,uint32(h))
*_i32(a,uint32(i))=eq
er= *_i32(a,uint32(h)+4)
*_i32(a,uint32(i)+4)=er
es= *_i32(a,uint32(h)+8)
*_i32(a,uint32(i)+8)=es
et= *_i32(a,uint32(h)+12)
*_i32(a,uint32(i)+12)=et
eu= *_i32(a,uint32(h)+16)
*_i32(a,uint32(i)+16)=eu
ev= *_i32(a,uint32(h)+20)
*_i32(a,uint32(i)+20)=ev
ew= *_i32(a,uint32(h)+24)
*_i32(a,uint32(i)+24)=ew
b=i
goto Q
}
L=0
goto d
R:cO=z<<2-28
if cO!=0{goto aW
}
aX:if 13<uint32(z){goto f
}
goto S
aW:base.MemoryCopy(m,bt+-28,h+28,cO)
goto aX
T:cQ=cP
goto U
V:n=b
o=b
p=aV*28+24165956
cT=7
aW=0
aY:cU= *_i32(a,uint32(o))
cV=cU-aW
cW= *_i32(a,uint32(p))
*_i32(a,uint32(n))=cV-cW
if uint32(cU)<uint32(aW){goto aZ
}
cX=0
a0:al=4
cY= *_i32(a,uint32(o+al))
aX=cX-base.B2i32(uint32(cV)<uint32(cW))+cY
cZ= *_i32(a,uint32(p+al))
*_i32(a,uint32(n+4))=aX-cZ
aY=8
c0= *_i32(a,uint32(o+aY))
aZ=c0-base.B2i32(uint32(aX)<uint32(cZ))-base.B2i32(uint32(cY)<uint32(aX))
c1= *_i32(a,uint32(p+aY))
*_i32(a,uint32(n+aY))=aZ-c1
a0=12
c2= *_i32(a,uint32(o+a0))
a1=c2-base.B2i32(uint32(aZ)<uint32(c1))-base.B2i32(uint32(c0)<uint32(aZ))
c3= *_i32(a,uint32(p+a0))
*_i32(a,uint32(n+a0))=a1-c3
G=base.B2i32(uint32(a1)<uint32(c3))+base.B2i32(uint32(c2)<uint32(a1))
a2=16
a3=n+a2
a4=p+a2
a5=o+a2
q=cT-al
if uint32(al)<=uint32(q){n=a3
o=a5
p=a4
cT=q
aW=G
goto aY
}
if q==0{ba=G
goto k
}
if q&1!=0{goto a1
}
c7=a3
c8=a5
c9=a4
a6=G
da=q
a2:if q==1{ba=a6
goto k
}
am=c7
an=c8
ao=c9
a7=a6
db=da
a3:dc= *_i32(a,uint32(an))
dd=dc-a7
de= *_i32(a,uint32(ao))
*_i32(a,uint32(am))=dd-de
a8=4
df= *_i32(a,uint32(an+a8))
dg=base.B2i32(uint32(dd)<uint32(de))+base.B2i32(uint32(dc)<uint32(a7))
dh=df-dg
di= *_i32(a,uint32(ao+a8))
*_i32(a,uint32(am+a8))=dh-di
dj=base.B2i32(uint32(dh)<uint32(di))+base.B2i32(uint32(df)<uint32(dg))
a9=8
dk=db-2
if dk!=0{am=am+a9
an=an+a9
ao=ao+a9
a7=dj
db=dk
goto a3
}
ba=dj
k:bk=ba
bl=11135
goto g
aZ:cX= -1
goto a0
a1:c4= *_i32(a,uint32(a5))
c5=c4-G
c6= *_i32(a,uint32(a4))
*_i32(a,uint32(a3))=c5-c6
bo=20
c7=n+bo
c8=o+bo
c9=p+bo
a6=base.B2i32(uint32(c5)<uint32(c6))+base.B2i32(uint32(c4)<uint32(G))
da=q-1
goto a2
Z:dr=11135
goto aa
ab:ds=b
goto ac
ad:j=ds
goto ae
ah: *_i32(a,uint32(l0)+12)=0
goto i
}
func Fn19138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,d,L,o,z,N,p,O,A,P,Q,f,e,R,g,k int32
var q,B,S,r,T,U,V,W,X,Y,Z,aa,ab,ac,h,ad int32
var ae,af,C,ag,s,ah,ai,aj,ak,al,D,am,E,an,F,G int32
var ao,l,t,ap,aq,ar,u,as,at,i,au,j,av,H,v,w int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,b,aJ,aK int32
var aL,aM,aN,aO,I,n,x,aP,aQ,aR,y,aS,aT,aU,aV,aW int32
var aX,J,aY,aZ,K int32
_=aU
c=0
d=Fn18118(m,l1,135,9254522,8704223)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=0
if d==o{p=o
goto e
}
z= *_i32(a,uint32(d)+12)
if z==0{p=o
goto e
}
N=Fn19452(m,z)
a=m.M
p=N
e:if p==0{goto l
}
if l3==0{goto m
}
v=l3
w=c
n:if l2==0{goto d
}
aw=Fn18079(m,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn18116(m,d,aw)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto f
}
if v!=0{goto o
}
p:if w==0{goto d
}
aC=Fn17897(m,d,w,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto d
}
f:Fn18110(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return 0
g:aI=m.G0
b=aI-96
m.G0=b
*_i32(a,uint32(b)+12)=0
if l1!=0{goto q
}
K=c
r:m.G0=b+96
return K
a:return 0
l:Fn18110(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l1==0{goto g
}
A= *_i32(a,uint32(l1)+8)
if A!=0{goto s
}
t:Q=m.G0
f=Q-1024
m.G0=f
e=Fn18118(m,l1,135,9254522,8704223)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if e!=0{goto u
}
H=c
v:m.G0=f+1024
return H
s:P= *_i32(a,uint32(A)+40)
if P==0{goto g
}
goto t
u:if l3==0{goto w
}
g=l3
k=0
x:q=0
if e==q{r=q
goto h
}
B= *_i32(a,uint32(e)+12)
if B==0{r=q
goto h
}
S=Fn19452(m,B)
a=m.M
r=S
h:if r!=0{goto y
}
h=Fn18388(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if h==0{goto z
}
if l2!=0{goto A
}
u=0
as=Fn19121(m,11781,9171829,l0,h,u,u,u)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
i=as
b:Fn17071(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
j=i
c:Fn18110(m,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
H=j
goto v
w:g=0
k=11779
goto x
y:if l2==0{goto i
}
T=Fn18079(m,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn18116(m,e,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{j=c
goto c
}
if g!=0{goto B
}
C:if k==0{goto i
}
Z=Fn17897(m,e,k,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{j=c
goto c
}
i:ab=Fn18098(m,e,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=base.B2i32(ab!=0)
goto c
B:X=Fn18117(m,e,g,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{j=c
goto c
}
goto C
z:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9134676,132,8412483)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C=0
Fn17930(m,9,115,C,C)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
i=c
goto b
A:if g==0{goto D
}
E=Fn19167(m,l2,g,l4,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if g!=f{l=E
goto E
}
F=l4
G=E
F:Fn18832(m,f,F)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=G
E:if l==0{i=c
goto b
}
t=0
ap=Fn19121(m,11780,9171546,l0,l,t,t,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn19131(m,l)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i=ap
goto b
D:s=m.T0[k].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,1024,1,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if 0<=s{goto G
}
Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9134676,139,8412483)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
Fn17930(m,9,111,D,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
i=c
goto b
G:ai=Fn19167(m,l2,f,s,h)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=s
G=ai
goto F
m:v=0
w=11779
goto n
d:aF=Fn18098(m,d,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn18110(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return aF
o:aA=Fn18117(m,d,v,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto f
}
goto p
q:aJ= *_i32(a,uint32(l1)+12)
if aJ==0{goto H
}
I:aL= *_i32(a,uint32(l1)+48)
if aL==0{n=l1
goto j
}
aM=Fn18560(m,b+12,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+12)
if aM!=0{goto J
}
I=l1
K:n=I
j:x= *_i32(a,uint32(n)+8)
if x!=0{goto L
}
k:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9118718,359,8802758)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
y=0
Fn17930(m,9,110,y,y)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
J=y
M:aY= *_i32(a,uint32(b)+12)
Fn18570(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
K=J
goto r
H:aK= *_i32(a,uint32(l1)+52)
if aK==0{n=l1
goto j
}
goto I
J:I=aO
goto K
N:aT= *_i32(a,uint32(x)+12)
*_i32(a,uint32(b))=aT
aU=Fn17239(m,b+16,80,9171291,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn19121(m,11783,b+16,l0,n,l2,l3,l4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
J=aW
goto M
L:aP= *_i32(a,uint32(x)+100)
if aP!=0{goto N
}
goto k
goto k
}
func Fn19904(m*base.Module,l0 int32)int32{a:=m.M
var i,b,H,ae,aD,I,af,aE,c,J,j,aF,aG,aH,k,l int32
var K,n,aI,aJ,aK,o,g,aL,ag,aM,L,ah,aN,h,aO,ai int32
var aP,aQ,N,aj,O,ak,P,p,aR,aS,aT,Q,al,aU,aV,aW int32
var am,aX,q,an,aY,r,d,R,s,aZ,a0,a1,t,a2,S,u int32
var a3,a4,a5,v,a6,a7,ao,a8,a9,ap,e,T,w,ba,bb,bc int32
var x,bd,U,y,be,bf,bg,z,bh,bi,aq,bj,bk,ar,as,at int32
var au,V,A,bl,bm,bn,W,av,aw,bo,bp,bq,X,br,Y,f int32
var Z,B,bs,bt,bu,C,bv,aa,D,bw,bx,by,E,ax,bz,ay int32
var bA,bB,az,aA,ab,aB,ac,F,bC,bD,bE,ad,aC,bF,bG,bH int32
var G int32
i= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(b)+44)
if H==0{goto b
}
ae=b+80
if H==0{goto r
}
aD= *_i32(a,uint32(H))
I=aD
s:af= *_i32(a,uint32(b)+80)
if af!=0{goto t
}
u:if I<=0{goto b
}
c=0
v:J= *_i32(a,uint32(b)+44)
j=0
if J==j{k=j
goto c
}
if c<0{k=j
goto c
}
aF= *_i32(a,uint32(J))
if aF<=c{k=j
goto c
}
aG= *_i32(a,uint32(J)+4)
aH= *_i32(a,uint32(aG+c<<2))
k=aH
c:l= *_i32(a,uint32(k)+4)
K= *_i32(a,uint32(b)+44)
n=0
if K==n{o=n
goto d
}
if c<0{o=n
goto d
}
aI= *_i32(a,uint32(K))
if aI<=c{o=n
goto d
}
aJ= *_i32(a,uint32(K)+4)
aK= *_i32(a,uint32(aJ+c<<2))
o=aK
d:g= *_i32(a,uint32(o))
aL= *_i32(a,uint32(b)+76)
ag= -2
if g==0{N=ag
goto n
}
if l==0{goto w
}
L=1
if l==L{goto x
}
ah=l-L
y:aN=Fn37982(m,g,0,ah)
a=m.M
if aN!=0{N=ag
goto n
}
h=l
z:if 2<=uint32(h){goto A
}
ai=h
B:aP=Fn19792(m,i,g,ai,aL,2,0,ae)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
N=aP
n:if 0<N{goto b
}
aj=c+1
if I!=aj{c=aj
goto v
}
O=0
*_i32(a,uint32(l0)+96)=O
ak= *_i32(a,uint32(l0)+4)
if ak==O{goto C
}
al=ak
D: *_i32(a,uint32(l0)+100)=62
*_i32(a,uint32(l0)+104)=al
aU= *_i32(a,uint32(l0)+32)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{G=O
goto e
}
b:am= *_i32(a,uint32(b)+60)
if am==0{goto E
}
aX= *_i32(a,uint32(am))
q=aX
F:an= *_i32(a,uint32(b)+68)
if an==0{goto G
}
aY= *_i32(a,uint32(an))
r=aY
H:if 0<q{goto I
}
J:if 0<r{goto K
}
L:as=0
if base.B2i32(q<=as)&base.B2i32(r<=as)!=0{goto f
}
at=0
*_i32(a,uint32(l0)+96)=at
au= *_i32(a,uint32(l0)+4)
if au==at{goto M
}
av=au
N: *_i32(a,uint32(l0)+100)=63
*_i32(a,uint32(l0)+104)=av
aw=0
bo= *_i32(a,uint32(l0)+32)
bp=m.T0[bo].(func(*base.Module,int32,int32)int32)(m,aw,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{G=aw
goto e
}
f:X= *_i32(a,uint32(b)+52)
if X==0{goto g
}
if X==0{goto O
}
br= *_i32(a,uint32(X))
Y=br
P:if Y<=0{goto g
}
f=0
Q:Z= *_i32(a,uint32(b)+52)
B=0
if Z==B{C=B
goto h
}
if f<0{C=B
goto h
}
bs= *_i32(a,uint32(Z))
if bs<=f{C=B
goto h
}
bt= *_i32(a,uint32(Z)+4)
bu= *_i32(a,uint32(bt+f<<2))
C=bu
h:bv= *_i32(a,uint32(C)+4)
aa= *_i32(a,uint32(b)+52)
D=0
if aa==D{E=D
goto i
}
if f<0{E=D
goto i
}
bw= *_i32(a,uint32(aa))
if bw<=f{E=D
goto i
}
bx= *_i32(a,uint32(aa)+4)
by= *_i32(a,uint32(bx+f<<2))
E=by
i:ax= *_i32(a,uint32(E))
bz= *_i32(a,uint32(b)+76)
if ax==0{az= -2
goto R
}
ay=0
bA=Fn19792(m,i,ax,bv,bz,7,ay,ay)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
az=bA
R:if 0<az{goto g
}
aA=f+1
if Y!=aA{f=aA
goto Q
}
ab=0
*_i32(a,uint32(l0)+96)=ab
aB= *_i32(a,uint32(l0)+4)
if aB==ab{goto S
}
aC=aB
T: *_i32(a,uint32(l0)+100)=64
*_i32(a,uint32(l0)+104)=aC
bF= *_i32(a,uint32(l0)+32)
bG=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{G=ab
goto e
}
g:G=1
e:return G
r:I= -1
goto s
t:Fn18829(m,af,9118514,933)
a=m.M
aE=m.ExcPending
if aE==0{*_i32(a,uint32(ae))=0
goto u
}
a:return 0
w:aM=Fn37997(m,g)
a=m.M
h=aM
goto z
x:ah=L
goto y
A:aO=int32(*_u8(a,uint32(h+g-1)))
ai=h-base.B2i32(aO==0)
goto B
C:P= *_i32(a,uint32(l0)+84)
p=0
if P==p{Q=p
goto o
}
aR= *_i32(a,uint32(P))
if aR<=p{Q=p
goto o
}
aS= *_i32(a,uint32(P)+4)
aT= *_i32(a,uint32(aS+0))
Q=aT
o:al=Q
goto D
E:q= -1
goto F
G:r= -1
goto H
I:d=0
U:R= *_i32(a,uint32(b)+60)
s=0
if R==s{t=s
goto j
}
if d<0{t=s
goto j
}
aZ= *_i32(a,uint32(R))
if aZ<=d{t=s
goto j
}
a0= *_i32(a,uint32(R)+4)
a1= *_i32(a,uint32(a0+d<<2))
t=a1
j:a2= *_i32(a,uint32(t)+4)
S= *_i32(a,uint32(b)+60)
u=0
if S==u{v=u
goto k
}
if d<0{v=u
goto k
}
a3= *_i32(a,uint32(S))
if a3<=d{v=u
goto k
}
a4= *_i32(a,uint32(S)+4)
a5= *_i32(a,uint32(a4+d<<2))
v=a5
k:a6= *_i32(a,uint32(v))
a7= *_i32(a,uint32(b)+76)
ao=0
a8=Fn19792(m,i,a6,a2,a7,1,ao,ao)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==1{goto f
}
ap=d+1
if q!=ap{d=ap
goto U
}
goto J
K:e=0
V:T= *_i32(a,uint32(b)+68)
w=0
if T==w{x=w
goto l
}
if e<0{x=w
goto l
}
ba= *_i32(a,uint32(T))
if ba<=e{x=w
goto l
}
bb= *_i32(a,uint32(T)+4)
bc= *_i32(a,uint32(bb+e<<2))
x=bc
l:bd= *_i32(a,uint32(x)+4)
U= *_i32(a,uint32(b)+68)
y=0
if U==y{z=y
goto m
}
if e<0{z=y
goto m
}
be= *_i32(a,uint32(U))
if be<=e{z=y
goto m
}
bf= *_i32(a,uint32(U)+4)
bg= *_i32(a,uint32(bf+e<<2))
z=bg
m:bh= *_i32(a,uint32(z))
bi= *_i32(a,uint32(b)+76)
aq=0
bj=Fn19792(m,i,bh,bd,bi,aq,1208,aq)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==1{goto f
}
ar=e+1
if r!=ar{e=ar
goto V
}
goto L
M:V= *_i32(a,uint32(l0)+84)
A=0
if V==A{W=A
goto p
}
bl= *_i32(a,uint32(V))
if bl<=A{W=A
goto p
}
bm= *_i32(a,uint32(V)+4)
bn= *_i32(a,uint32(bm+0))
W=bn
p:av=W
goto N
O:Y= -1
goto P
S:ac= *_i32(a,uint32(l0)+84)
F=0
if ac==F{ad=F
goto q
}
bC= *_i32(a,uint32(ac))
if bC<=F{ad=F
goto q
}
bD= *_i32(a,uint32(ac)+4)
bE= *_i32(a,uint32(bD+0))
ad=bE
q:aC=ad
goto T
}
func Fn20915(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,L,N,o,O,p,P,Q,R,i,S,T,j,U,u,V int32
var W,v,e,X,w,Y,f,x,Z,q,r,s,h,t,aa,y int32
var z,ab,A,B,C,D,E,F,ac,G,ad,ae,k,af,b,H int32
var I,J,ag,ah,ai,aj,l,ak,al,am,an,n,ao,K,ap,g int32
var c,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int64
d=0
if l2==d{g=d
goto b
}
L= *_i32(a,uint32(l2)+32)
if L!=0{g=d
goto b
}
N= *_i32(a,uint32(l2)+124)
if N!=0{g=d
goto b
}
o= *_i32(a,uint32(l2))
O= *_i32(a,uint32(o)+4)
if l1!=O{g=d
goto b
}
p=Fn17984(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if p==0{g=d
goto b
}
Fn20904(m,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(o)+16)
i=Fn18826(m,R,9126479,1895)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(o)+8)
j=Fn18826(m,T,9126479,1896)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if j!=0{goto e
}
u=0
f:if u==0{goto g
}
v=0
*_i32(a,uint32(l2)+48)=v
*_i32(a,uint32(l2)+40)=j
*_i32(a,uint32(l2)+32)=i
*_i32(a,uint32(l2)+28)=l2+88
*_i32(a,uint32(l2)+24)=l2+56
e= *_i32(a,uint32(l2))
X= *_i32(a,uint32(e)+40)
c=0
*_i64(a,uint32(l2)+56)=c
*_i64(a,uint32(l2)+64)=c
*_i64(a,uint32(l2)+72)=c
*_i64(a,uint32(l2)+80)=c
*_i64(a,uint32(l2)+88)=c
*_i64(a,uint32(l2)+96)=c
*_i64(a,uint32(l2)+104)=c
*_i64(a,uint32(l2)+112)=c
w=X<<9
*_i32(a,uint32(l2)+44)=j+w
*_i32(a,uint32(l2)+36)=w+i
Y=m.G0
f=Y-32
m.G0=f
x= *_i32(a,uint32(e)+40)
if v<x{goto h
}
i:F=0
ac= *_i32(a,uint32(e)+24)
G=l0+ac
ad=Fn20913(m,G,p,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{n=F
goto c
}
k= *_i32(a,uint32(l2)+28)
aq= *_i64(a,uint32(k))
af= *_i32(a,uint32(e)+12)
b=G+af
ar= *_i64(a,uint32(b))
H=8
as= *_i64(a,uint32(k+H))
at= *_i64(a,uint32(b+H))
I=16
au= *_i64(a,uint32(k+I))
av= *_i64(a,uint32(b+I))
J=24
aw= *_i64(a,uint32(k+J))
ax= *_i64(a,uint32(b+J))
if aq^ar|(as^at)|(au^av|(aw^ax))!=0{goto j
}
l= *_i32(a,uint32(l2)+44)
ay= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l)+24)=ay
az= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l)+16)=az
aA= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l)+8)=aA
aB= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l))=aB
n=1
c:m.G0=f+32
if n!=0{K=1
goto k
}
l:Fn20904(m,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
K=0
k:Fn17985(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=K
b:return g
a:return 0
e:u=i
goto f
g:Fn18829(m,i,9126479,1587)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,j,9126479,1588)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto l
d:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9126479,1339,8411688)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(e))
*_i32(a,uint32(f)+16)=am
Fn17930(m,57,158,8639636,f+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
n=0
goto c
h:Z= *_i32(a,uint32(l2)+40)
q=l0
r=x
s=Z
m:h=q
t=0
n:aa=int32(*_u8(a,uint32(h)))
y=t+s
z=2
ab=int32(*_u8(a,uint32(h+z)))
A=4
B=int32(*_u8(a,uint32(h+1)))
C=ab<<(uint(A)%32)|int32(uint32(B)>>(uint(A)%32))
*_u16(a,uint32(y+z))=uint16(C)
D=aa|B<<8&3840
*_u16(a,uint32(y))=uint16(D)
if 3328<uint32(D){goto d
}
if 3328<uint32(C){goto d
}
E=t+4
if E!=512{h=h+3
t=E
goto n
}
if 1<r{q=q+384
r=r-1
s=s+512
goto m
}
goto i
j:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9126479,1352,8411688)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e))
*_i32(a,uint32(f))=ai
Fn17930(m,57,158,8832348,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
n=F
goto c
}
func Fn22591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ak,b,al,am,i,D,an,ao,ap,aq,E,o,ar,F,p,G int32
var j,H,as,at,au,av,I,q,aw,J,k,K,l,L,ax,ay int32
var az,aA,N,r,aB,O,s,n,P,aC,aD,aE,aF,Q,t,aG int32
var R,u,S,T,U,V,v,aH,aI,aJ,aK,aL,aM,w,W,x int32
var aN,aO,aP,aQ,aR,aS,y,h,X,aT,aU,aV,aW,aX,c,aY int32
var Y,aZ,a0,a1,a2,z,a3,d,Z,aa,a4,ab,A,ac,a5,a6 int32
var ad,ae,af,a7,ag,a8,a9,f,ah,ba,bb,bc,bd,be,bf,B int32
var bg,e,bh,ai,bi,bj,bk,bl,aj,bm,bn,bo,bp,bq,br,C int32
var bs,g int32
_,_,_,_,_,_,_=al,aT,aV,a5,a8,be,bo
ak=m.G0
b=ak-192
m.G0=b
al=Fn17932(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+44)=l1
i=0
m:D=l1+i
an=int32(*_i8(a,uint32(D)))
ao=Fn18778(m,an)
a=m.M
ap=int32(*_i8(a,uint32(i)+uint32(_consts[101])))
aq=Fn18778(m,ap)
a=m.M
E=ao-aq
if E!=0{p=E
goto d
}
o=0
ar=int32(*_u8(a,uint32(D)))
if ar==o{p=o
goto d
}
F=i+1
if uint32(F)<5{i=F
goto m
}
p=o
d:if p==0{goto n
}
V=0
o:v= *_i32(a,uint32(b)+44)
aH=Fn14104(m,v,b+48)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<0{goto p
}
w=v
q:W=base.B2i32(w==0)
if V&W!=0{goto r
}
h=w
X=W
s:if X!=0{goto t
}
aV=Fn17933(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(b)+72)
if aX&61440==16384{goto u
}
B=Fn17250(m,h,9137603)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if B!=0{goto v
}
w:Fn17223(m,B)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
e:g=0
b:m.G0=b+192
return g
a:return 0
f: *_i32(a,uint32(e)+12)=B
*_i32(a,uint32(e))=l0
*_i32(a,uint32(e)+8)=0
g=e
goto b
x:bo=Fn17935(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9131400,233,8761729)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
C=0
Fn17930(m,57,223,C,C)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
g=C
goto b
n:G=l1+5
j=0
y:H=G+j
as=int32(*_i8(a,uint32(H)))
at=Fn18778(m,as)
a=m.M
au=int32(*_i8(a,uint32(j)+uint32(_consts[102])))
av=Fn18778(m,au)
a=m.M
I=at-av
if I!=0{k=I
goto g
}
q=0
aw=int32(*_u8(a,uint32(H)))
if aw==q{k=q
goto g
}
J=j+1
if uint32(J)<2{j=J
goto y
}
k=q
g:if k!=0{goto z
}
K=l1+7
l=0
A:L=K+l
ax=int32(*_i8(a,uint32(L)))
ay=Fn18778(m,ax)
a=m.M
az=int32(*_i8(a,uint32(l)+uint32(_consts[103])))
aA=Fn18778(m,az)
a=m.M
N=ay-aA
if N!=0{s=N
goto h
}
r=0
aB=int32(*_u8(a,uint32(L)))
if aB==r{s=r
goto h
}
O=l+1
if uint32(O)<10{l=O
goto A
}
s=r
h:if s!=0{goto B
}
S=17
C:T=S+l1-1
U=b+44
D: *_i32(a,uint32(U))=T
V=base.B2i32(k!=0)
goto o
z:T=G
U=b+40
goto D
B:n=0
E:P=K+n
aC=int32(*_i8(a,uint32(P)))
aD=Fn18778(m,aC)
a=m.M
aE=int32(*_i8(a,uint32(n)+uint32(_consts[104])))
aF=Fn18778(m,aE)
a=m.M
Q=aD-aF
if Q!=0{u=Q
goto i
}
t=0
aG=int32(*_u8(a,uint32(P)))
if aG==t{u=t
goto i
}
R=n+1
if uint32(R)<1{n=R
goto E
}
u=t
i:if u!=0{goto x
}
S=8
goto C
p:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9131400,253,8761729)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+32)=v
aL= *(*int32)(unsafe.Add(a,_consts[76]))
Fn17930(m,2,aL,9519736,b+32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
w=0
goto q
r:x= *_i32(a,uint32(b)+40)
aN=Fn14104(m,x,b+48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN<0{goto F
}
y=x
G:h=y
X=base.B2i32(y==0)
goto s
F:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9131400,253,8761729)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+16)=x
aR= *(*int32)(unsafe.Add(a,_consts[76]))
Fn17930(m,2,aR,9519736,b+16)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
y=0
goto G
t:aT=Fn17935(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto e
u:c=Fn18827(m,48,9131400,132)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if c!=0{goto H
}
I:Fn22592(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9131400,178,8651769)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z=0
Fn17930(m,57,524345,z,z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
g=z
goto b
j: *_i32(a,uint32(c))=l0
*_i32(a,uint32(c)+8)=1
d=c+12
if h!=0{goto J
}
Z=0
K:if Z==0{goto L
}
*(*int32)(unsafe.Add(a,_consts[76]))=0
aa= *_i32(a,uint32(d))
if aa!=0{goto M
}
ab=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(d))=ab
if ab==0{goto N
}
A=Fn37776(m,h)
a=m.M
ac= *_i32(a,uint32(d))
*_i32(a,uint32(ac))=A
if A!=0{ae=A
goto k
}
a5=28254668
a6= *(*int32)(unsafe.Add(a,_consts[76]))
Fn38023(m,ac)
a=m.M
*(*int32)(unsafe.Add(a,_consts[76]))=a6
ad=0
*_i32(a,uint32(d))=ad
f=ad
c: *_i32(a,uint32(c)+32)=f
ah= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(c)+36)=ah
if f!=0{g=c
goto b
}
if ah!=0{goto O
}
*_i32(a,uint32(c)+16)=1
g=c
goto b
H:if l1==0{goto j
}
Y=Fn18840(m,l1,9131400,133)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(c)+4)=Y
if Y!=0{goto j
}
goto I
J:Z=d
goto K
L: *(*int32)(unsafe.Add(a,_consts[76]))=28
f=0
goto c
k:af=Fn37726(m,ae)
a=m.M
if af==0{goto P
}
a7= *_i32(a,uint32(d))
ag=4
a8=Fn18844(m,a7+ag,af+9,4097)
a=m.M
a9= *_i32(a,uint32(d))
f=a9+ag
goto c
M:a4= *_i32(a,uint32(aa))
ae=a4
goto k
N: *(*int32)(unsafe.Add(a,_consts[76]))=48
f=0
goto c
P:f=0
goto c
O:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9131400,186,8651769)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b))=h
Fn17930(m,2,bc,9559056,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn22593(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto e
v:e=Fn18827(m,48,9131400,132)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if e!=0{goto Q
}
l:Fn22592(m,e)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9131400,161,8781526)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aj=0
Fn17930(m,57,524345,aj,aj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto w
Q:if l1==0{goto f
}
ai=Fn18840(m,l1,9131400,133)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(e)+4)=ai
if ai!=0{goto f
}
goto l
goto l
}
func Fn22799(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,W,D,I,c,d,e,f,g,h,i,q,r,s,t,u int32
var X,Y,Z,aa,J,K,ab,F,ac,ad,C,ae,af,ag,v,w int32
var x,y,z,j,k,l,n,o,L,N,A,B,E,G,H,O int32
var ah,P,ai,aj,ak,al,am,Q,an,R,ao,ap,S,aq,ar,as int32
var at,au,T,av,U,aw,ax,V,ay,az,aA,aB,p int32
b=0
W=m.G0
D=W-16
m.G0=D
if l0==b{goto k
}
if l1==0{A=b
B=b
E=b
G=b
H=b
goto h
}
I= *_i32(a,uint32(l1))
if I==0{A=b
B=b
E=b
G=b
H=b
goto h
}
c=l1
d=I
e=b
f=b
g=b
h=b
i=b
q=b
r=b
s=b
t=b
u=b
l:X=int32(*_u8(a,uint32(d)))
switch X-100{case 0:goto m
default:v=e
w=f
x=g
y=h
z=i
j=q
k=r
l=s
n=t
o=u
case 5:goto n
case 12:goto o
case 15:goto p
}
c:L=c+20
N= *_i32(a,uint32(L))
if N!=0{c=L
d=N
e=v
f=w
g=x
h=y
i=z
q=j
r=k
s=l
t=n
u=o
goto l
}
A=j
B=k
E=l
G=n
H=o
h:O= *_i32(a,uint32(l0))
if O==0{goto q
}
ah= *_i32(a,uint32(O)+4)
P=ah
r:ai=Fn20070(m,l0+4,G,H,P)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto s
}
if A==0{goto f
}
ak= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(l0)+16)
Fn18831(m,ak,al,9135620,169)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
Q=l0+12
an= *_i32(a,uint32(A)+12)
if an==0{goto t
}
ap= *_i32(a,uint32(A)+8)
if ap==0{goto f
}
S=0
aq=Fn18914(m,A,Q,S,l0+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{p=S
goto b
}
f:if B==0{goto g
}
as= *_i32(a,uint32(l0)+20)
at= *_i32(a,uint32(l0)+24)
Fn18831(m,as,at,9135620,169)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
T=l0+20
av= *_i32(a,uint32(B)+12)
if av==0{goto u
}
ax= *_i32(a,uint32(B)+8)
if ax==0{goto g
}
V=0
ay=Fn18914(m,B,T,V,l0+24)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{p=V
goto b
}
g:if E!=0{goto v
}
i:p=1
b:m.G0=D+16
return p
k:p=0
goto b
d:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9112772,C,8674199)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(D))=d
Fn17930(m,57,252,9040380,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=0
goto b
w:if i==0{v=e
w=f
x=g
y=h
z=c
j=q
k=c
l=s
n=t
o=u
goto c
}
C=99
goto d
e:v=e
w=f
x=g
y=h
z=i
j=q
k=r
l=s
n=t
o=u
goto c
p:ad=Fn37990(m,8498094,d+1)
a=m.M
if ad==0{goto w
}
goto e
o:aa=int32(*_u8(a,uint32(d)+1))
switch aa-97{case 0:goto x
default:v=e
w=f
x=g
y=h
z=i
j=q
k=r
l=s
n=t
o=u
goto c
case 17:goto y
}
n:Z=Fn37990(m,8661332,d+1)
a=m.M
if Z!=0{goto e
}
if f==0{v=e
w=c
x=g
y=h
z=i
j=q
k=r
l=c
n=t
o=u
goto c
}
C=61
goto d
m:Y=Fn37990(m,8464904,d+1)
a=m.M
if Y!=0{goto e
}
if e==0{v=c
w=f
x=g
y=h
z=i
j=q
k=r
l=s
n=c
o=u
goto c
}
C=50
goto d
y:ac=Fn37990(m,8594315,d+2)
a=m.M
if ac!=0{goto e
}
if h==0{v=e
w=f
x=g
y=c
z=i
j=q
k=r
l=s
n=t
o=c
goto c
}
C=87
goto d
x:J=int32(*_u8(a,uint32(d)+2))
if J!=115{goto z
}
K=int32(*_u8(a,uint32(d)+3))
if K!=115{goto A
}
ab=int32(*_u8(a,uint32(d)+4))
F=ab
j:if F!=0{goto e
}
if g==0{v=e
w=f
x=c
y=h
z=i
j=c
k=r
l=s
n=t
o=u
goto c
}
C=76
goto d
z:F=115-J
goto j
A:F=115-K
goto j
a:return 0
q:P=0
goto r
s:p=0
goto b
t:R=Fn18826(m,1,9135620,174)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(Q))=R
if R!=0{goto f
}
p=0
goto b
u:U=Fn18826(m,1,9135620,174)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(T))=U
if U!=0{goto g
}
p=0
goto b
v:aA=Fn18906(m,E,l0+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{p=0
goto b
}
goto i
goto i
}
func Fn23249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ag,ah,ai,d,g,l,x,y,z,A,B,C,n,D,E,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,at,au,F,h,i,G,H int32
var I,av,aw,ax,o,J,ay,K,L,az,aA,p,N,aB,O,P int32
var aC,aD,aE,q,r,s,t,Q,R,S,u,T,k,U,V,j int32
var c,b,aF int32
var W,X,v,Y,Z,aa,w,ab int64
var ac,ad,e,ae,f,af float64
ag=m.G0
ah=m.G4
if ag-ah<65536{goto g
}
ai=m.G0
m.G0=ai-32
d=int32(*_u16(a,uint32(l1)+16))
g=int32(*_u16(a,uint32(l0)+16))
l=d|g
if l&1!=0{goto h
}
if l&44!=0{goto i
}
if l&2==0{goto d
}
if g&2==0{goto j
}
if d&2==0{goto k
}
if l2==0{goto d
}
aj=int32(*_u8(a,uint32(l0)+18))
ak=int32(*_u8(a,uint32(l2)+4))
if aj==ak{goto l
}
at=Fn23308(m,l0,l1,l2,0)
a=m.M
au=m.ExcPending
if au!=0{goto m
}
F=at
n:b=F
a:aF=m.G0
m.G0=aF+32
return b
g:base.Wasm_trap_unreachable()
for{}
h:x=1
b=d&x-g&x
goto a
b:b=c
goto a
i:y=d&g
if y&36!=0{goto o
}
if y&8!=0{goto p
}
if g&36!=0{goto q
}
n=1
if g&8==0{c=n
goto b
}
if d&36==0{goto r
}
f= *_f64(a,uint32(l0))
if base.F64_ne(f,f)!=0{goto s
}
if base.F64_lt(f,float64(-9.223372036854776e+18))!=0{goto t
}
if base.F64_ge(f,float64(9.223372036854776e+18))!=0{c=n
goto b
}
w= *_i64(a,uint32(l1))
ab=base.I64_trunc_sat_f64_s(f)
if w<ab{c=n
goto b
}
if ab<w{c= -1
goto b
}
af=base.F64_convert_i64_s(w)
if base.F64_lt(f,af)!=0{goto u
}
D=0
v:if base.F64_gt(f,af)!=0{goto w
}
E=D
x:b=E
goto a
o:W= *_i64(a,uint32(l0))
X= *_i64(a,uint32(l1))
if!(W<X){b=base.B2i32(X<W)
goto a
}
b= -1
goto a
p:ac= *_f64(a,uint32(l0))
ad= *_f64(a,uint32(l1))
if base.F64_lt(ac,ad)==0{b=base.F64_gt(ac,ad)
goto a
}
b= -1
goto a
q:if d&8!=0{goto y
}
C= -1
if d&36==0{c=C
goto b
}
Z= *_i64(a,uint32(l0))
aa= *_i64(a,uint32(l1))
if Z<aa{c=C
goto b
}
b=base.B2i32(aa<Z)
goto a
y:z=1
e= *_f64(a,uint32(l1))
if base.F64_ne(e,e)!=0{c=z
goto b
}
if base.F64_lt(e,float64(-9.223372036854776e+18))!=0{c=z
goto b
}
A= -1
if base.F64_ge(e,float64(9.223372036854776e+18))!=0{c=A
goto b
}
v= *_i64(a,uint32(l0))
Y=base.I64_trunc_sat_f64_s(e)
if v<Y{c=A
goto b
}
if Y<v{c=1
goto b
}
ae=base.F64_convert_i64_s(v)
if base.F64_gt(e,ae)!=0{goto z
}
B=base.F64_lt(e,ae)
A:b=B
goto a
z:B= -1
goto A
r:b= -1
goto a
s:b= -1
goto a
t:b= -1
goto a
u:D= -1
goto v
w:E=1
goto x
d:h= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l0)+12)
G=int32(*_u16(a,uint32(l1)+16))
H=int32(*_u16(a,uint32(l0)+16))
if(G|H)&1024!=0{goto B
}
aD= *_i32(a,uint32(l0)+8)
aE= *_i32(a,uint32(l1)+8)
if i<h{goto C
}
q=h
D:r=0
if q==r{k=r
goto e
}
s=aD
t=aE
Q=q
E:R=int32(*_u8(a,uint32(s)))
S=int32(*_u8(a,uint32(t)))
if R==S{goto F
}
k=R-S
e:if k!=0{goto G
}
U=i-h
H:V=U
I:j=V
c:c=j
goto b
j:b=1
goto a
k:b= -1
goto a
l:al= *_i32(a,uint32(l2)+8)
am= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(l1)+12)
ap= *_i32(a,uint32(l1)+8)
aq= *_i32(a,uint32(l2)+12)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,al,am,an,ao,ap)
a=m.M
as=m.ExcPending
if as==0{F=ar
goto n
}
m:return 0
B:I=H&1024
if I&G!=0{goto J
}
if I!=0{goto K
}
if i<=0{goto f
}
aA= *_i32(a,uint32(l0)+8)
p=aA
N=i
L:aB=int32(*_u8(a,uint32(p)))
if aB==0{goto M
}
j=1
goto c
J:av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(l1))
j=av-aw
goto c
K:if 0<h{goto N
}
O:az= *_i32(a,uint32(l0))
j=az-h
goto c
N:ax= *_i32(a,uint32(l1)+8)
o=ax
J=h
P:ay=int32(*_u8(a,uint32(o)))
if ay!=0{V= -1
goto I
}
K=1
L=J-K
if L!=0{o=o+K
J=L
goto P
}
goto O
f:aC= *_i32(a,uint32(l1))
j=i-aC
goto c
M:O=1
P=N-O
if P!=0{p=p+O
N=P
goto L
}
goto f
C:q=i
goto D
F:u=1
T=Q-u
if T!=0{s=s+u
t=t+u
Q=T
goto E
}
k=r
goto e
G:U=k
goto H
}
func Fn23262(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,V,e,t,j,u,k,v,W,w,x,l,y,X,Y,z int32
var Z,A,n,B,aa,b,ab,g,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,at,c,C,o,d,au,D int32
var E,h,i,F,G,H,p,av,I,q,J,r,K,aw,L,N int32
var O,ax,ay,P,az,aA,aB,aC,Q,aD,R,aE,S,T,f,aF int32
var U int32
_,_=ao,aq
s=0
V=m.G0
e=V-16
m.G0=e
t= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(t+l1<<4)+12)
u= *_i32(a,uint32(j)+16)
if u!=0{goto f
}
g:x= *_i32(a,uint32(j)+32)
if x!=0{goto h
}
A=t
i: *_i32(a,uint32(e)+8)=l0
n= *_i32(a,uint32(A+l1<<4))
*_i32(a,uint32(e)+12)=n
B=Fn23050(m,l0,9413803,n)
a=m.M
if B==0{c=s
goto a
}
aa=int32(*_u8(a,uint32(B)+43))
if aa!=0{c=s
goto a
}
*_i32(a,uint32(e))=n
b=Fn23042(m,l0,9413775,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if b==0{goto j
}
g=Fn22904(m,l0,b,15612,e+8,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(l0)+356)
if uint32(ad)<=uint32(b){goto d
}
ae= *_i32(a,uint32(l0)+348)
if uint32(ae)<=uint32(b){goto k
}
ag= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(ag){goto d
}
ah= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=ah
*_i32(a,uint32(l0)+336)=b
c=g
a:C= *_i32(a,uint32(j)+32)
if C!=0{goto l
}
m:if c!=7{goto c
}
az=int32(*_u8(a,uint32(l0)+87))
if az!=0{goto c
}
aA=int32(*_u8(a,uint32(l0)+88))
if aA!=0{goto c
}
aB=1
*_u8(a,uint32(l0)+87)=uint8(aB)
aC= *_i32(a,uint32(l0)+200)
if 0<aC{goto n
}
o:Q=0
*_u16(a,uint32(l0)+308)=uint16(Q)
aD= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=aD+1
R= *_i32(a,uint32(l0)+268)
if R==Q{goto c
}
Fn22913(m,R,8402340,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
S= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(S)+12)=7
T= *_i32(a,uint32(S)+168)
if T==0{goto c
}
f=T
p: *_i32(a,uint32(f)+12)=7
aF= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+40)=aF+1
U= *_i32(a,uint32(f)+168)
if U!=0{f=U
goto p
}
c:m.G0=e+16
return c
f:k=u
q:v= *_i32(a,uint32(k)+8)
W= *_i32(a,uint32(v)+28)
*_i32(a,uint32(v)+28)=W& -17
w= *_i32(a,uint32(k))
if w!=0{k=w
goto q
}
goto g
h:l=x
r:y= *_i32(a,uint32(l)+8)
X=int32(*_u16(a,uint32(y)+55))
Y=X&65407
*_u16(a,uint32(y)+55)=uint16(Y)
z= *_i32(a,uint32(l))
if z!=0{l=z
goto r
}
Z= *_i32(a,uint32(l0)+16)
A=Z
goto i
b:return 0
j:c=7
goto a
d:ai= *_i32(a,uint32(l0)+528)
if ai!=0{goto s
}
ak= *(*int32)(unsafe.Add(a,_consts[105]))
if ak!=0{goto t
}
u:as= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[as].(func(*base.Module,int32))(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
c=g
goto a
k:af= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=af
*_i32(a,uint32(l0)+344)=b
c=g
goto a
s:Fn22852(m,l0,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
c=g
goto a
t:al= *(*int32)(unsafe.Add(a,_consts[107]))
am=m.T0[al].(func(*base.Module,int32)int32)(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao=28166848
ap= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=ap-am
aq=28166884
ar= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=ar-1
goto u
l:o=C
v:d= *_i32(a,uint32(o)+8)
au=int32(*_u8(a,uint32(d)+55))
if au&128!=0{goto e
}
D=5
E=int32(*_u16(a,uint32(d)+50))
if uint32(D)<=uint32(E){goto w
}
h=E
x:i= *_i32(a,uint32(d)+8)
F= *_i32(a,uint32(d)+12)
G=int32(*_i16(a,uint32(F)+38))
if G<=98{goto y
}
p=G
z:av= *_i32(a,uint32(d)+36)
if av!=0{goto A
}
I=p
B: *_u16(a,uint32(i))=uint16(I)
q=h<<1
if q!=0{goto C
}
D:J=int32(*_u16(a,uint32(d)+50))
if uint32(h)<uint32(J){goto E
}
O=J
F:ax=int32(*_u8(a,uint32(d)+54))
if ax==0{goto e
}
ay=0
*_u16(a,uint32(i+O<<1))=uint16(ay)
e:P= *_i32(a,uint32(o))
if P!=0{o=P
goto v
}
goto m
w:h=D
goto x
y:H=99
*_u16(a,uint32(F)+38)=uint16(H)
p=H
goto z
A:I=p-10
goto B
C:base.MemoryCopy(m,i+2,int32(24564688),q)
goto D
E:r=q+i+2
K=h
G:aw=23
*_u16(a,uint32(r))=uint16(aw)
L=K+1
N=int32(*_u16(a,uint32(d)+50))
if uint32(L)<uint32(N){r=r+2
K=L
goto G
}
O=N
goto F
n: *_i32(a,uint32(l0)+296)=1
goto o
}
func Fn23559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,e,u,U,v,V,W,X,Y,b,w,f,g,Z,k,l int32
var x,y,d,aa,ab,ac,ad,h,ae,af,ag,z,ah,A,i,n int32
var B,C,o,D,E,F,p,G,ai,aj,H,I,J,K,L,N int32
var O,j,ak,al,q,r,s,P,am,an,Q,R,t,ao,ap,aq int32
var S,c,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH int32
_,_=aC,aE
T= *_i32(a,uint32(l0)+40)
if T!=0{goto b
}
e=int32(*_u16(a,uint32(l1)+52))
u= *_i32(a,uint32(l0))
U=int32(*_u8(a,uint32(l1)+55))
if U&8!=0{goto h
}
X=Fn23568(m,u,e,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=X
i:if b==0{goto b
}
if e!=0{goto j
}
k:ah= *_i32(a,uint32(l0)+40)
if ah==0{goto l
}
A=int32(*_u16(a,uint32(l1)+55))
if A&256!=0{goto c
}
i= *_i32(a,uint32(l1)+24)
n= *_i32(a,uint32(l1))
B=int32(*_u8(a,uint32(n)))
if B==0{goto m
}
C=B
o=n+1
D=0
n:E=(D+C&223)* -1640531535
F=int32(*_u8(a,uint32(o)))
if F!=0{C=F
o=o+1
D=E
goto n
}
p=E
o:G= *_i32(a,uint32(i)+36)
if G!=0{goto p
}
I=i+28
J=i+32
q:K=28167332
L= *_i32(a,uint32(I))
if L==0{t=K
goto d
}
N=J
O=L
r:j= *_i32(a,uint32(N))
ak= *_i32(a,uint32(j)+16)
if p!=ak{goto f
}
al= *_i32(a,uint32(j)+12)
q=al
r=n
s:s=int32(*_u8(a,uint32(q)))
P=int32(*_u8(a,uint32(r)))
if s==P{goto t
}
am=int32(*_u8(a,uint32(s)+uint32(_consts[110])))
an=int32(*_u8(a,uint32(P)+uint32(_consts[110])))
if am!=an{goto f
}
u:Q=1
q=q+Q
r=r+Q
goto s
b:return 0
h:v=int32(*_u16(a,uint32(l1)+50))
V=Fn23568(m,u,v,e-v)
a=m.M
W=m.ExcPending
if W==0{b=V
goto i
}
a:return 0
j:w=0
f=w
g=w
v:Z= *_i32(a,uint32(l1)+32)
k= *_i32(a,uint32(Z+f))
if k==24563632{h=0
goto e
}
l= *_i32(a,uint32(l0))
x=int32(*_u8(a,uint32(l)+84))
y=int32(*_u8(a,uint32(l)+181))
d=Fn23108(m,l,x,k,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if y!=0{h=d
goto e
}
if d!=0{goto w
}
x:ac=Fn23414(m,l0,x,d,k)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h=ac
e: *_i32(a,uint32(f+(b+20)))=h
ae= *_i32(a,uint32(b)+16)
af= *_i32(a,uint32(l1)+28)
ag=int32(*_u8(a,uint32(af+g)))
*_u8(a,uint32(ae+g))=uint8(ag)
z=g+1
if e!=z{f=f+4
g=z
goto v
}
goto k
w:ab= *_i32(a,uint32(d)+12)
if ab!=0{h=d
goto e
}
goto x
l:return b
c:aq= *_i32(a,uint32(b))
S=aq-1
*_i32(a,uint32(b))=S
if S!=0{goto b
}
c= *_i32(a,uint32(b)+12)
ar= *_i32(a,uint32(c)+356)
if uint32(ar)<=uint32(b){goto g
}
as= *_i32(a,uint32(c)+348)
if uint32(as)<=uint32(b){goto y
}
au= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(au){goto g
}
av= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=av
*_i32(a,uint32(c)+336)=b
return 0
m:p=0
goto o
p:ai= *_i32(a,uint32(i)+24)
aj=base.I32_rem_u_s(p,ai)
H=G+aj<<3
I=H
J=H+4
goto q
d:ao= *_i32(a,uint32(t)+8)
if ao==0{goto c
}
ap=A|256
*_u16(a,uint32(l1)+55)=uint16(ap)
*_i32(a,uint32(l0)+12)=513
goto c
z:t=K
goto d
f:R=O-1
if R!=0{N=j
O=R
goto r
}
goto z
t:if s!=0{goto u
}
t=j
goto d
g:aw= *_i32(a,uint32(c)+528)
if aw!=0{goto A
}
ay= *(*int32)(unsafe.Add(a,_consts[105]))
if ay!=0{goto B
}
C:aG= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
y:at= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=at
*_i32(a,uint32(c)+344)=b
return 0
A:Fn22852(m,c,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
return 0
B:az= *(*int32)(unsafe.Add(a,_consts[107]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=aF-1
goto C
}
func Fn23650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,G,H,b,f,i,r,s,I,J,d,K,L,N,O,t int32
var P,Q,j,R,u,v,S,w,T,g,U,V,W,X,x,k int32
var l,n,y,Y,Z,aa,z,A,h,e,o,ab,B,C,D,ac int32
var p,ad,ae,af,ag,ah,E,q,ai,aj int32
var c int64
_=ag
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
b=H-176
m.G0=b
c=0
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+96)=c
*_i64(a,uint32(b)+104)=c
f=0
*_i32(a,uint32(b)+112)=f
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+48)=c
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+4)=f
i= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+168)=f
*_i64(a,uint32(b)+160)=c
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
r= *_i32(a,uint32(l1)+12)
if r!=0{goto g
}
d=0
h:K=int32(*_u8(a,uint32(i)+87))
if K!=0{goto b
}
L=44
*_u8(a,uint32(b)+120)=uint8(L)
N=58
*_u8(a,uint32(b)+64)=uint8(N)
O=56
*_u8(a,uint32(b)+8)=uint8(O)
*_i32(a,uint32(b)+76)=d
*_i32(a,uint32(b)+20)=d
t= *_i32(a,uint32(l1)+20)
P= *_i32(a,uint32(t)+8)
*_i32(a,uint32(b)+80)=P
Q= *_i32(a,uint32(t)+24)
*_i32(a,uint32(b)+24)=Q
j=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b)+136)=b+8
*_i32(a,uint32(b)+132)=b- -64
if j==176{goto i
}
u=j
j:v=u&255
if v!=177{goto k
}
w=d
l:T= *_i32(a,uint32(w)+20)
g= *_i32(a,uint32(T))
if g!=1{goto m
}
n:U=Fn23644(m,l0,d,b+4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=U
c:e=d
o:o= *_i32(a,uint32(e)+4)
if o&532480!=0{goto p
}
ac=int32(*_u8(a,uint32(e)))
p=ac
q:if p&255==176{goto d
}
*_i32(a,uint32(e)+28)=h
ad=176
*_u8(a,uint32(e))=uint8(ad)
*_u8(a,uint32(e)+2)=uint8(p)
*_i32(a,uint32(e)+4)=o& -8193
d:if l3!=0{goto r
}
af= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=af|1
ag=Fn23601(m,l0,b+120,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
s:E= *_i32(a,uint32(b)+4)
if E==0{goto b
}
q=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(q){goto b
}
ai=q+1
*_u8(a,uint32(l0)+19)=uint8(ai)
*_i32(a,uint32(l0+q<<2)+136)=E
b:if d!=0{goto t
}
e:m.G0=b+176
return
f:base.Wasm_trap_unreachable()
for{}
g:s=0
I=Fn23499(m,i,r,s,s)
a=m.M
J=m.ExcPending
if J==0{d=I
goto h
}
a:return
m: *_i32(a,uint32(b)+4)=0
if j==139{goto u
}
x= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=x+g
k=x+1
if g<=0{h=k
goto c
}
l=8
n=k
y=g
v:Y= *_i32(a,uint32(d)+20)
Z= *_i32(a,uint32(Y+l))
Fn23600(m,l0,Z,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z=1
A=y-z
if A!=0{l=l+16
n=n+z
y=A
goto v
}
h=k
goto c
i:R=int32(*_u8(a,uint32(d)+2))
u=R
goto j
k:if v!=139{goto n
}
S= *_i32(a,uint32(d)+20)
w=S
goto l
u:W=Fn23643(m,l0,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
h=W
goto c
p:if o&524288!=0{goto w
}
B=int32(*_u8(a,uint32(e)))
if B!=114{p=B
goto q
}
C=e+12
x:D= *_i32(a,uint32(C))
if D!=0{e=D
goto o
}
goto d
w:ab= *_i32(a,uint32(e)+20)
C=ab+8
goto x
r:m.T0[l3].(func(*base.Module,int32,int32,int32,int32))(m,l0,b+120,l2,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto s
t:Fn22853(m,i,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto e
goto e
}
func Fn23700(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,K,b,r,L,N,O,s,n,o,P,Q,R,h,t,u int32
var S,T,U,V,i,p,W,e,j,k,v,w,x,X,Y,Z int32
var aa,c,f,y,ab,ac,ad,z,ae,g,A,af,ag,ah,ai,B int32
var aj,C,ak,al,am,D,an,E,ao,ap,aq,ar,as,F,at,G int32
var au,av,aw,ax,ay,az,aA,l,H,I,q,aB,aC,aD,aE,J int32
var aF,aG int32
_=aD
d=0
K=m.G0
b=K-32
m.G0=b
*_u16(a,uint32(b)+28)=uint16(d)
*_i32(a,uint32(b)+24)=d
*_i64(a,uint32(b)+12)=0
r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=r
L= *_i32(a,uint32(r)+120)
*_i32(a,uint32(b)+20)=L
N= *_i32(a,uint32(l2)+40)
if N==d{goto h
}
al= *_i32(a,uint32(l2))
*_i32(a,uint32(b))=al
Fn22868(m,b+8,9572065,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e:D= *_i32(a,uint32(b)+12)
if D==0{goto d
}
an= *_i32(a,uint32(b)+24)
E=0
*_u8(a,uint32(D+an))=uint8(E)
ao= *_i32(a,uint32(b)+20)
if ao==E{goto d
}
ap=int32(*_u8(a,uint32(b)+29))
if ap&4!=0{goto d
}
aq=Fn22875(m,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
F=aq
i:at=int32(*_u16(a,uint32(l2)+55))
G= *_i32(a,uint32(l0)+8)
if G==0{goto j
}
l=G
k:if at&3==2{goto l
}
H=2067
m:if l1==2{goto n
}
o:aD=Fn23478(m,l,72,H,l1,0,F,-7)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
J= *_i32(a,uint32(l)+108)
if 0<J{goto p
}
q:m.G0=b+32
return
h:O=int32(*_u16(a,uint32(l2)+50))
if O==0{goto e
}
s= *_i32(a,uint32(l2)+12)
n=d
o=d
r:P= *_i32(a,uint32(s)+4)
Q= *_i32(a,uint32(l2)+4)
R=int32(*_i16(a,uint32(Q+n)))
h= *_i32(a,uint32(P+R*12))
if o==0{goto f
}
t= *_i32(a,uint32(b)+24)
u=t+2
S= *_i32(a,uint32(b)+16)
if uint32(S)<=uint32(u){goto s
}
*_i32(a,uint32(b)+24)=u
U= *_i32(a,uint32(b)+12)
V=8236
*_u16(a,uint32(U+t))=uint16(V)
f:i= *_i32(a,uint32(s))
if i!=0{goto t
}
v= *_i32(a,uint32(b)+24)
w= *_i32(a,uint32(b)+16)
if uint32(v)<uint32(w){c=v
f=w
goto b
}
x=0
u:Fn22863(m,b+8,i,x)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+16)
Z= *_i32(a,uint32(b)+24)
c=Z
f=Y
b:y=c+1
if uint32(f)<=uint32(y){goto v
}
*_i32(a,uint32(b)+24)=y
ac= *_i32(a,uint32(b)+12)
ad=46
*_u8(a,uint32(ac+c))=uint8(ad)
w:if h!=0{goto x
}
ah= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(b)+16)
if uint32(ah)<uint32(ai){goto c
}
B=0
y:Fn22863(m,b+8,h,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:C=o+1
ak=int32(*_u16(a,uint32(l2)+50))
if uint32(C)<uint32(ak){n=n+2
o=C
goto r
}
goto e
s:Fn22863(m,b+8,9716809,2)
a=m.M
T=m.ExcPending
if T==0{goto f
}
a:return
z: *_i32(a,uint32(b)+24)=j
if e==0{c=j
f=k
goto b
}
aa= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,aa+p,i,e)
c=j
f=k
goto b
t:p= *_i32(a,uint32(b)+24)
W=Fn37997(m,i)
a=m.M
e=W&1073741823
j=p+e
k= *_i32(a,uint32(b)+16)
if uint32(k)<=uint32(j){x=e
goto u
}
if e!=0{goto z
}
c=p
f=k
goto b
v:Fn22863(m,b+8,9510092,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto w
x:z= *_i32(a,uint32(b)+24)
ae=Fn37997(m,h)
a=m.M
g=ae&1073741823
A=z+g
af= *_i32(a,uint32(b)+16)
if uint32(af)<=uint32(A){B=g
goto y
}
if g==0{goto c
}
*_i32(a,uint32(b)+24)=A
if g==0{goto c
}
ag= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,ag+z,h,g)
goto c
d:as= *_i32(a,uint32(b)+12)
F=as
goto i
j:au= *_i32(a,uint32(l0)+120)
if au!=0{goto g
}
av= *_i32(a,uint32(l0))
aw=int32(*_u8(a,uint32(av)+80))
if aw&8!=0{goto g
}
ax=int32(*_u16(a,uint32(l0)+27))
ay=ax|128
*_u16(a,uint32(l0)+27)=uint16(ay)
g:az=Fn23043(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
l=az
goto k
l:H=1555
goto m
n:I= *_i32(a,uint32(l0)+120)
if I!=0{goto A
}
q=l0
B:aB=int32(*_u16(a,uint32(q)+27))
aC=aB|2
*_u16(a,uint32(q)+27)=uint16(aC)
goto o
A:q=I
goto B
p:aF= *_i32(a,uint32(l)+104)
aG=2
*_u16(a,uint32(aF+J*20-18))=uint16(aG)
goto q
}
func Fn24236(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,u,W,X,f,b,v,p,w,Y,x,y,Z,aa,q,z int32
var i,j,ab,ac,ad,c,k,ae,af,ag,A,ah,r,s,B,ai int32
var aj,l,ak,al,am,an,n,C,ao,ap,D,E,aq,ar,as,F int32
var G,at,au,d,av,aw,ax,t,ay,az,aA,H,I,e,J,K int32
var aB,L,N,aC,g,O,aD,P,Q,R,aE,aF,aG,S,aH,h int32
var aI,aJ,aK,T int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,U,V,aU,aV,aW,aX,aY int64
var aZ,a0,a1 int64
_,_=av,aJ
o=int32(*_u8(a,uint32(l0)+5))
if o!=0{f=l0+40
goto d
}
u=0
W= *_i32(a,uint32(l0)+24)
if W==u{f=u
goto d
}
X= *_i32(a,uint32(l0)+32)
f=X
d:b= *_i32(a,uint32(l0))
v=0
p=l0+(v-o)<<2+68
w= *_i32(a,uint32(p))
if w==v{goto g
}
q=w
h:z=0
if f==z{h=z
goto c
}
i=int32(*_u8(a,uint32(f)+18))
j= *_i32(a,uint32(q)+24)
ab=int32(*_u8(a,uint32(j)+2))
ac=int32(*_u8(a,uint32(j)+3))
if uint32(ab<<8|ac)<=uint32(i){h=4
goto c
}
if l2==0{goto i
}
A=int32(*_u8(a,uint32(b)+21))
if l2<=A{goto j
}
an=int32(*_u8(a,uint32(l0)+6))
if an==0{goto k
}
H=A
l:I=24564760
e= *_i32(a,uint32(l0)+36)
if e==0{g=I
goto e
}
J= *_i32(a,uint32(e)+120)
if J==0{goto f
}
K=l2-H+1
aB=int32(*_u16(a,uint32(e)+144))
if uint32(aB)<=uint32(K){goto f
}
g=J+K*40
e:O=int32(*_u16(a,uint32(g)+16))
if O&8192!=0{goto m
}
n:if e!=0{goto o
}
p:Fn23002(m,l1,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:h=0
c:return h
q:aI= *_i32(a,uint32(n))
aJ=Fn22903(m,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if t!=101{goto r
}
T=0
s:return T
g:if o!=1{goto t
}
x=l0+48
u:aL= *_i64(a,uint32(x))
y=Fn24230(m,b,aL,0,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if y!=0{h=y
goto c
}
aa= *_i32(a,uint32(p))
q=aa
goto h
t:Y= *_i32(a,uint32(l0)+32)
x=Y+8
goto u
a:return 0
i:ad=int32(*_u8(a,uint32(b)+23))
c=j+ad*i
aM=int64(*_u8(a,uint32(c+5)))
aN=int64(*_u8(a,uint32(c+4)))
aO=int64(*_u8(a,uint32(c+6)))
aP=int64(*_u8(a,uint32(c+7)))
aQ=int64(*_u8(a,uint32(c+8)))
aR=int64(*_u8(a,uint32(c+9)))
aS=int64(*_u8(a,uint32(c+10)))
aT=int64(*_u8(a,uint32(c+11)))
U=aM<<48|aN<<56|aO<<40|aP<<32|aQ<<24|aR<<16|aS<<8+aT
k= *_i32(a,uint32(l1))
ae=int32(*_u8(a,uint32(k)+17))
if ae&144==0{ag=4
*_u16(a,uint32(k)+16)=uint16(ag)
*_i64(a,uint32(k))=U
goto b
}
Fn22916(m,k,U)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
j:ah=int32(*_u8(a,uint32(b)+23))
r=8
s= *_i32(a,uint32(j+ah*i+l2<<2+r))
B=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(s,r)
ai=int32(*_u8(a,uint32(b)+22))
if ai==0{goto v
}
V=base.I64_extend_i32_s(B)
l= *_i32(a,uint32(l1))
ak=int32(*_u8(a,uint32(l)+17))
if ak&144!=0{goto w
}
am=4
*_u16(a,uint32(l)+16)=uint16(am)
*_i64(a,uint32(l))=V
goto b
v:Fn22995(m,l1,base.F64_promote_f32(base.F32_reinterpret_i32(B)))
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
w:Fn22916(m,l,V)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
k:n=l0+36
C= *_i32(a,uint32(l0)+36)
if C!=0{goto x
}
ao= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(b)+64)
D=0
E=Fn22900(m,ao,ap,-1,128,D,n,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if E!=0{h=E
goto c
}
ar=int32(*_u8(a,uint32(f)+18))
as= *_i32(a,uint32(n))
F=ar
G=as
y:at= *_i32(a,uint32(q)+24)
au=int32(*_u8(a,uint32(b)+23))
d=at+F*au
aU=int64(*_u8(a,uint32(d+5)))
aV=int64(*_u8(a,uint32(d+4)))
aW=int64(*_u8(a,uint32(d+6)))
aX=int64(*_u8(a,uint32(d+7)))
aY=int64(*_u8(a,uint32(d+8)))
aZ=int64(*_u8(a,uint32(d+9)))
a0=int64(*_u8(a,uint32(d+10)))
a1=int64(*_u8(a,uint32(d+11)))
av=Fn23023(m,G,1,aU<<48|aV<<56|aW<<40|aX<<32|aY<<24|aZ<<16|a0<<8+a1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(n))
t=Fn22901(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if t!=100{goto q
}
az=1
*_u8(a,uint32(l0)+6)=uint8(az)
aA=int32(*_u8(a,uint32(b)+21))
H=aA
goto l
x:F=i
G=C
goto y
f:L= *_i32(a,uint32(e))
N=25
*_i32(a,uint32(L)+64)=N
Fn22921(m,L,N)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=I
goto e
m:aD=O&40959|16384
*_u16(a,uint32(g)+16)=uint16(aD)
goto n
o:P= *_i32(a,uint32(e))
Q= *_i32(a,uint32(e)+36)
if Q==0{goto z
}
A:aF=Fn22912(m,P,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
S=aF
B: *_i32(a,uint32(e)+36)=S
goto p
z:R=0
aE=int32(*_u8(a,uint32(P)+87))
if aE==R{S=R
goto B
}
goto A
r:T=t
goto s
}
func Fn25585(m*base.Module,l0 int32)int32{a:=m.M
var A,B,C,k,l,D,E,F,p,q,r,n,b,G,g,h int32
var H,i,c,o,s,I,J,j,e,K,L,f,t,u,v,w int32
var x,N,y,O,P,d,Q,z,R int32
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
m.G0=C-32
k= *_i32(a,uint32(l0)+8)
switch k&3-1{case 0:p=k
goto c
case 1:r=k
goto d
case 2:goto i
default:}
j:l=Fn25586(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if l==0{goto j
}
switch l+2{case 0:goto k
case 1:d=l
goto a
default:}
Fn37790(m,9436744,9131271,1094,8459053)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
e:R=m.G0
m.G0=R+32
return z
i:Fn37790(m,9436744,9131271,955,8780843)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:z=d
goto e
d:n= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+4)
if n!=b{goto l
}
m: *_i32(a,uint32(l0)+8)=r|3
z= -2
goto e
c:q=p&-4|2
*_i32(a,uint32(l0)+8)=q
r=q
goto d
b:return 0
k:F= *_i32(a,uint32(l0)+8)
p=F
goto c
n:g=n+1
*_i32(a,uint32(l0))=g
if g==b{c=g
goto f
}
h=g
o:H=int32(*_u8(a,uint32(h)))
if H!=32{c=h
goto f
}
i=h+1
*_i32(a,uint32(l0))=i
if i!=b{h=i
goto o
}
c=i
f:o= -1
if c==b{d=o
goto a
}
s=1
I=int32(*_u8(a,uint32(c)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[111])))
if J!=s{d=o
goto a
}
j=c+1
*_i32(a,uint32(l0))=j
if j!=b{goto p
}
t=c
u=j
q:v=t
w=u
x=s
r:if x==0{goto s
}
g:d=0
goto a
l:G=int32(*_u8(a,uint32(n)))
if G==59{goto n
}
goto m
p:e=j
t:K=int32(*_u8(a,uint32(e)))
L=int32(*_u8(a,uint32(K)+uint32(_consts[111])))
if L!=0{goto u
}
v=e-1
w=e
x=0
goto r
v:t=f-1
u=f
goto q
u:f=e+1
*_i32(a,uint32(l0))=f
if f!=b{e=f
goto t
}
goto v
w:y=v+2
*_i32(a,uint32(l0))=y
if y==b{d=o
goto a
}
O=Fn25587(m,l0,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
d=O
goto a
s:N=int32(*_u8(a,uint32(w)))
if N==61{goto w
}
goto g
goto g
}
func Fn25586(m*base.Module,l0 int32)int32{a:=m.M
var v,i,j,d,w,e,c,k,x,f,g,l,y,n,h,p int32
var o,z,A,q,r,s,B,C,t,u,D,b int32
v= *_i32(a,uint32(l0)+8)
switch v&3-1{case 0:goto c
case 1:goto i
case 2:goto d
default:}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+4)
if i==j{c=i
goto e
}
d=i
j:w=int32(*_u8(a,uint32(d)))
if w!=32{c=d
goto e
}
e=d+1
*_i32(a,uint32(l0))=e
if e!=j{d=e
goto j
}
c=e
e:if c!=j{goto k
}
return-1
a:return b
f:D= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=u&D|1
b=t
goto a
l:B=Fn25587(m,l0,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto m
}
t=0
u= -4
goto f
g: *_i32(a,uint32(l0))=s+1
t= -2
u= -8
goto f
h:if r!=41{goto l
}
s=q
goto g
k:A=int32(*_u8(a,uint32(c)))
q=c
r=A
goto h
i:Fn37790(m,9436744,9131271,1058,8459027)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:f= -1
g= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+4)
if g==l{b=f
goto a
}
y=int32(*_u8(a,uint32(g)))
switch y-32{case 0:goto n
default:b=f
goto a
case 9:s=g
goto g
}
c:k=Fn25585(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if k==0{goto c
}
if k+1!=0{goto d
}
b=k
goto a
b:return 0
n:n=g+1
*_i32(a,uint32(l0))=n
if n==l{b=f
goto a
}
h=n
o:p=int32(*_u8(a,uint32(h)))
if p!=32{q=h
r=p
goto h
}
o=h+1
*_i32(a,uint32(l0))=o
if o!=l{h=o
goto o
}
b=f
goto a
m:return-1
}
func Fn27449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var p,ad,C,ae,af,q,D,k,r,s,E,t,l,F,n,G int32
var g,u,h,ag,H,ah,I,J,K,L,N,v,O,i,w,b int32
var c,j,x,P,e,Q,ai,y,R,o,aj,z,ak,S,al,T int32
var A,B,U,d,V,am,an,W,ao,X,ap,Y,Z,aa,ab,f int32
var aq,ar int32
var ac,as,at int64
p=0
ad=m.G0
C=ad-16
ae=int32(*_i16(a,uint32(l2)+2))
af=int32(*_i16(a,uint32(l2)))
q=l1<<2
D=base.B2i32(q==p)
if D==p{goto d
}
e:if D==0{goto f
}
g:k=p
r=C+8
h:if k==4{goto i
}
ar=int32(*_i16(a,uint32(k+l8)))
*_i32(a,uint32(r))=(ar*325- -64)>>7
k=k+2
r=r+4
goto h
d:base.MemoryFill(m,l6,int32(0),q)
goto e
f:base.MemoryFill(m,l7,int32(0),q)
goto g
j:return
i:s=1
E=0
t=s<<(uint(l13)%32)>>(uint(s)%32)
l=(t+ae)>>(uint(l13)%32)
F=E-l
n=(af+t)>>(uint(l13)%32)
G=E-n
g=l1
u=l1<<(uint(s)%32)+l10-2
k:if g<=0{goto l
}
h=int32(*_i16(a,uint32(u)))
if l11!=0{goto m
}
H=32
n:ah= *_i32(a,uint32(l0+h<<2))
I=H*ah
if h!=0{goto o
}
J=0
p:K= *_i32(a,uint32(C+8+J))
if h!=0{goto q
}
L=n
r:if K+L<<5<=I{v=g
goto b
}
if h!=0{goto s
}
N=G
t:if N<<5-K<I{g=g-1
u=u-2
goto k
}
v=g
b:O= -1
i=0
w=l10
b=O
c=O
u:if i!=v{goto v
}
if c<0{f=c
goto a
}
if b!=c{f=c
goto a
}
U=1
d=int32(*_i16(a,uint32(l10+b<<(uint(U)%32))))
V=l6+d<<2
am= *_i32(a,uint32(V))
switch am+U{case 0,2:goto w
default:f=b
}
a:aq=f+1
*_u16(a,uint32(l9))=uint16(aq)
goto j
l:v=0
goto b
m:ag=int32(*_u8(a,uint32(h+l11)))
H=ag
goto n
o:J=4
goto p
q:L=l
goto r
s:N=F
goto t
v:j=int32(*_i16(a,uint32(w)))
x=j<<2
P= *_i32(a,uint32(l0+x))
e=P>>31
Q=e^P-e
if l11!=0{goto x
}
y=32
y:if j!=0{goto z
}
R=n
A:if Q*(y&255)<R<<5{A=b
B=c
goto c
}
o=base.B2i32(j!=0)<<1
aj=int32(*_i16(a,uint32(l3+o)))
ac=base.I64_extend_i32_s(Q+(t+aj)>>(uint(l13)%32))*(base.I64_extend_i32_u(y)&255)
as=int64(*_i16(a,uint32(l4+o)))
at=int64(*_i16(a,uint32(l5+o)))
z=base.I32_wrap_i64((ac*as>>16+ac)*at>>(uint(base.I64_extend_i32_u(21-l13))%64))
*_i32(a,uint32(l6+x))=e^z-e
if l12!=0{goto B
}
S=32
C:al=int32(*_i16(a,uint32(l8+o)))
*_i32(a,uint32(l7+x))=(S*al+16)>>5*z>>(uint(l13)%32)^e-e
if z==0{A=b
B=c
goto c
}
if b== -1{goto D
}
T=b
E:A=T
B=i
c:i=i+1
w=w+2
b=A
c=B
goto u
x:ai=int32(*_u8(a,uint32(j+l11)))
y=ai
goto y
z:R=l
goto A
B:ak=int32(*_u8(a,uint32(j+l12)))
S=ak
goto C
D:T=i
goto E
w:if l11!=0{goto F
}
W=32
G:ao= *_i32(a,uint32(l0+d<<2))
X=W*ao
ap=int32(*_i16(a,uint32(l8+base.B2i32(d!=0)<<1)))
Y=(ap*525- -64)>>7
if d!=0{goto H
}
Z=n
I:if Y+Z<<5<=X{f=b
goto a
}
if d!=0{goto J
}
aa=G
K:if X<=aa<<5-Y{f=b
goto a
}
ab=0
*_i32(a,uint32(V))=ab
*_i32(a,uint32(l7+d<<2))=ab
f= -1
goto a
F:an=int32(*_u8(a,uint32(d+l11)))
W=an
goto G
H:Z=l
goto I
J:aa=F
goto K
}
func Fn29807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64,l8 int32,l9 int32)int32{a:=m.M
var e,aO,d,i,U,j,k,l,aP,aQ,E,F,aR,G,H,aS int32
var aT,V,f,I,J,K,g,h,L,n,o,N,aU,O,p,P int32
var q,Q,r,R,s,t,W,aV,c,aW,u,aX,aY,X,aZ,a0 int32
var a1,a2,a3,a4,a5,Y,a6,a7,a8,Z,a9,aa,ba,ab,ac,v int32
var bb,bc,ad,bd,ae,be,bf,bg,af,ag,bh,bi,w,bj,bk,x int32
var y,bl,z,bm,bn,bo,bp,bq,br,ah,bs,bt,bu,ai,bv,aj int32
var bw,ak,S,bx,by,bz,bA,al,bB,bC,bD,am,bE,an,bF,ao int32
var bG,bH,ap,bI,bJ,A,bK,bL,B,C,bM,D,bN,bO,bP,bQ int32
var bR,bS,aq,bT,bU,bV,ar,bW,as,bX,at,T,bY,bZ,b0,b1 int32
var au,b2,b3,b4,av,b5,aw,b6,ax,b7,b8,b9,ca,ay,cb,cc int32
var cd,az,ce,aA,cf,aB,b int32
var aC,aD,cg,ch,aE,aF,ci,cj,ck,aG,aH,cl,aI,aJ,cm,cn int64
var co,aK,aL,cp,aM,aN,cq,cr,cs int64
_=aR
e=l4
aO=m.G0
d=aO-32
m.G0=d
i=int32(*_u8(a,uint32(e)+uint32(_consts[112])))
U=1
j=int32(uint32(i)>>(uint(U)%32))
k=int32(*_u8(a,uint32(e)+uint32(_consts[113])))
l=int32(uint32(k)>>(uint(U)%32))
aP= *_i32(a,uint32(l0)+uint32(_consts[114]))
aQ=int32(*_u8(a,uint32(aP)+28))
if aQ!=12{goto n
}
E= *_i32(a,uint32(l2)+12)
F= *_i32(a,uint32(l0)+uint32(_consts[115]))
aR=base.B2i32(E==F)
if E==F{goto o
}
G=k
p:if E==F{goto q
}
H=l
r:aS= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(l0)+uint32(_consts[116]))
if aS!=aT{goto s
}
V=1
f=j+V
I=G
J=H
K=int32(uint32(i)>>2)+V
e: *_i32(a,uint32(d+12))=l3
g=d+16
h=l3+80
switch e-6{case 0:goto t
case 1,2,4,5,7,8:goto f
case 3:goto u
case 6:goto v
case 9:goto w
default:}
if e!=3{goto f
}
L=h
n=0
x:if n==16{goto b
}
*_i32(a,uint32(n+g))=L
L=L+144
n=n+4
goto x
n:f=i
I=k
J=l
K=j
goto e
o:G=l+1
goto p
q:H=int32(uint32(k)>>2)+1
goto r
s:f=i
I=G
J=H
K=j
goto e
y:t=l6+I
W= *_i32(a,uint32(l2)+12)
if W<t{goto g
}
if l9!=2{goto g
}
aV= *_i32(a,uint32(l2)+4)
if l5+f<=aV{goto h
}
g:c=0
if l9==1{b=c
goto a
}
if e==l8{goto z
}
if uint32(e)<=uint32(l8){b=c
goto a
}
ac=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
if ac&253!=0{goto A
}
v= *_i32(a,uint32(d)+12)
bb= *_i32(a,uint32(v))
aE=int64(*_i32(a,uint32(v)+4))
aF=int64(*_u32(a,uint32(v)+8))
ci=int64(uint64(base.I64_extend_i32_u(bb-base.I32_wrap_i64(int64(uint64(aE*aE)>>(uint(aF)%64))))<<8)>>(uint(aF)%64))
*_u32(a,uint32(v)+12)=uint32(ci)
bc=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
ad=bc
B:if ad&253==0{goto C
}
D:ae= *_i32(a,uint32(l2)+12)
if ae<t{goto E
}
bf= *_i32(a,uint32(l2)+4)
if bf<l5+f{goto c
}
bg= *_i32(a,uint32(d)+12)
ck=int64(*_i32(a,uint32(bg)+12))
if ck<l7{goto h
}
af=0
F:if af!=0{goto c
}
if ae<l6+J{goto c
}
ag=e-6
if int32(base.Ui32(int32(585))>>(uint(ag)%32))&1!=0{goto G
}
w=255
H:bj= *_i32(a,uint32(l1)+1360)
bk= *_i32(a,uint32(l1)+1356)
x= *_i32(a,uint32(d)+12)
y=x+48
bl= *_i32(a,uint32(y))
aG=int64(*_i32(a,uint32(y)+4))
aH=int64(*_u32(a,uint32(y)+8))
cl=int64(uint64(base.I64_extend_i32_u(bl-base.I32_wrap_i64(int64(uint64(aG*aG)>>(uint(aH)%64))))<<8)>>(uint(aH)%64))
*_u32(a,uint32(y)+12)=uint32(cl)
z=x- -64
bm= *_i32(a,uint32(z))
aI=int64(*_i32(a,uint32(z)+4))
aJ=int64(*_u32(a,uint32(z)+8))
cm=int64(uint64(base.I64_extend_i32_u(bm-base.I32_wrap_i64(int64(uint64(aI*aI)>>(uint(aJ)%64))))<<8)>>(uint(aJ)%64))
*_u32(a,uint32(z)+12)=uint32(cm)
cn=int64(*_i32(a,uint32(x)+60))
if l7<=cn{goto c
}
co=int64(*_i32(a,uint32(x)+76))
if l7<=co{goto c
}
bn=int32(*_u8(a,uint32(w<<2+24791040+bk<<1+bj)))
if bn==255{goto c
}
bo= *_i32(a,uint32(l0)+uint32(_consts[115]))
if bo<=l6{goto i
}
bp= *_i32(a,uint32(l0)+uint32(_consts[116]))
if bp<=l5{goto i
}
bq= *_i32(a,uint32(l0)+uint32(_consts[118]))
br= *_i32(a,uint32(l0)+uint32(_consts[119]))
ah=2
bs= *_i32(a,uint32(l0)+uint32(_consts[120]))
bt= *_i32(a,uint32(l0)+uint32(_consts[121]))
bu=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
ai=int32(*_u8(a,uint32(bu)+uint32(_consts[113])))
bv=base.I32_div_s(l5,ai)
aj=160
bw=base.I32_div_s(l6,ai)
ak=bs+bt*bv*aj+bw*aj
*_i32(a,uint32(bq+br*l5<<(uint(ah)%32)+l6<<(uint(ah)%32)))=ak
*_u8(a,uint32(ak))=uint8(w)
i:S=l6+l
bx= *_i32(a,uint32(l0)+uint32(_consts[115]))
if bx<=S{goto d
}
by= *_i32(a,uint32(l0)+uint32(_consts[116]))
if by<=l5{goto d
}
bz= *_i32(a,uint32(l0)+uint32(_consts[118]))
bA= *_i32(a,uint32(l0)+uint32(_consts[119]))
al=2
bB= *_i32(a,uint32(l0)+uint32(_consts[120]))
bC= *_i32(a,uint32(l0)+uint32(_consts[121]))
bD=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
am=int32(*_u8(a,uint32(bD)+uint32(_consts[113])))
bE=base.I32_div_s(l5,am)
an=160
bF=base.I32_div_s(S,am)
ao=bB+bC*bE*an+bF*an
*_i32(a,uint32(bz+bA*l5<<(uint(al)%32)+S<<(uint(al)%32)))=ao
*_u8(a,uint32(ao))=uint8(w)
d:b=1
a:m.G0=d+32
return b
b:goto y
f:R=h
s=0
I:if s==16{goto b
}
*_i32(a,uint32(s+g))=R
R=R+16
s=s+4
goto I
t:Q=h
r=0
J:if r==16{goto b
}
*_i32(a,uint32(r+g))=Q
Q=Q+656
r=r+4
goto J
u:P=h
q=0
K:if q==16{goto b
}
*_i32(a,uint32(q+g))=P
P=P+2704
q=q+4
goto K
v:O=h
p=0
L:if p==16{goto b
}
*_i32(a,uint32(p+g))=O
O=O+10896
p=p+4
goto L
w:o=0
N=g
M:if o==174656{goto b
}
aU= *_i32(a,uint32(h))
*_i32(a,uint32(N))=aU+o
o=o+43664
N=N+4
goto M
h:b7= *_i32(a,uint32(l0)+uint32(_consts[115]))
if b7<=l6{goto j
}
b8= *_i32(a,uint32(l0)+uint32(_consts[116]))
if b8<=l5{goto j
}
b9= *_i32(a,uint32(l0)+uint32(_consts[118]))
ca= *_i32(a,uint32(l0)+uint32(_consts[119]))
ay=2
cb= *_i32(a,uint32(l0)+uint32(_consts[120]))
cc= *_i32(a,uint32(l0)+uint32(_consts[121]))
cd=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
az=int32(*_u8(a,uint32(cd)+uint32(_consts[113])))
ce=base.I32_div_s(l5,az)
aA=160
cf=base.I32_div_s(l6,az)
aB=cb+cc*ce*aA+cf*aA
*_i32(a,uint32(b9+ca*l5<<(uint(ay)%32)+l6<<(uint(ay)%32)))=aB
*_u8(a,uint32(aB))=uint8(e)
j:goto d
z:aW=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
if aW&253!=0{goto N
}
u= *_i32(a,uint32(d)+12)
aX= *_i32(a,uint32(u))
aC=int64(*_i32(a,uint32(u)+4))
aD=int64(*_u32(a,uint32(u)+8))
cg=int64(uint64(base.I64_extend_i32_u(aX-base.I32_wrap_i64(int64(uint64(aC*aC)>>(uint(aD)%64))))<<8)>>(uint(aD)%64))
*_u32(a,uint32(u)+12)=uint32(cg)
aY= *_i32(a,uint32(l2)+12)
X=aY
O:if X<t{b=c
goto a
}
aZ= *_i32(a,uint32(l2)+4)
if aZ<l5+f{b=c
goto a
}
a0= *_i32(a,uint32(d)+12)
ch=int64(*_i32(a,uint32(a0)+12))
if l7<=ch{b=c
goto a
}
a1=6
a2= *_i32(a,uint32(l0)+uint32(_consts[115]))
if a2<=l6{goto k
}
a3= *_i32(a,uint32(l0)+uint32(_consts[116]))
if a3<=l5{goto k
}
a4= *_i32(a,uint32(l0)+uint32(_consts[118]))
a5= *_i32(a,uint32(l0)+uint32(_consts[119]))
Y=2
a6= *_i32(a,uint32(l0)+uint32(_consts[120]))
a7= *_i32(a,uint32(l0)+uint32(_consts[121]))
a8=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
Z=int32(*_u8(a,uint32(a8)+uint32(_consts[113])))
a9=base.I32_div_s(l5,Z)
aa=160
ba=base.I32_div_s(l6,Z)
ab=a6+a7*a9*aa+ba*aa
*_i32(a,uint32(a4+a5*l5<<(uint(Y)%32)+l6<<(uint(Y)%32)))=ab
*_u8(a,uint32(ab))=uint8(a1)
k:goto d
N:X=W
goto O
A:ad=ac
goto B
C:if 9<uint32(e){b=c
goto a
}
bd= *_i32(a,uint32(d)+12)
cj=int64(*_i32(a,uint32(bd)+12))
if l7<<4<cj{b=c
goto a
}
goto D
c:bG= *_i32(a,uint32(l2)+12)
if bG<t{b=c
goto a
}
bH= *_i32(a,uint32(l2)+4)
if bH<l5+K{b=c
goto a
}
ap=e-6
if int32(base.Ui32(int32(585))>>(uint(ap)%32))&1!=0{goto P
}
A=255
Q:bK= *_i32(a,uint32(l1)+1360)
bL= *_i32(a,uint32(l1)+1356)
B= *_i32(a,uint32(d)+12)
C=B+16
bM= *_i32(a,uint32(C))
aK=int64(*_i32(a,uint32(C)+4))
aL=int64(*_u32(a,uint32(C)+8))
cp=int64(uint64(base.I64_extend_i32_u(bM-base.I32_wrap_i64(int64(uint64(aK*aK)>>(uint(aL)%64))))<<8)>>(uint(aL)%64))
*_u32(a,uint32(C)+12)=uint32(cp)
D=B+32
bN= *_i32(a,uint32(D))
aM=int64(*_i32(a,uint32(D)+4))
aN=int64(*_u32(a,uint32(D)+8))
cq=int64(uint64(base.I64_extend_i32_u(bN-base.I32_wrap_i64(int64(uint64(aM*aM)>>(uint(aN)%64))))<<8)>>(uint(aN)%64))
*_u32(a,uint32(D)+12)=uint32(cq)
cr=int64(*_i32(a,uint32(B)+28))
if l7<=cr{b=c
goto a
}
cs=int64(*_i32(a,uint32(B)+44))
if l7<=cs{b=c
goto a
}
bO=int32(*_u8(a,uint32(A<<2+24791040+bL<<1+bK)))
if bO==255{b=c
goto a
}
bP= *_i32(a,uint32(l0)+uint32(_consts[115]))
if bP<=l6{goto l
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[116]))
if bQ<=l5{goto l
}
bR= *_i32(a,uint32(l0)+uint32(_consts[118]))
bS= *_i32(a,uint32(l0)+uint32(_consts[119]))
aq=2
bT= *_i32(a,uint32(l0)+uint32(_consts[120]))
bU= *_i32(a,uint32(l0)+uint32(_consts[121]))
bV=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
ar=int32(*_u8(a,uint32(bV)+uint32(_consts[113])))
bW=base.I32_div_s(l5,ar)
as=160
bX=base.I32_div_s(l6,ar)
at=bT+bU*bW*as+bX*as
*_i32(a,uint32(bR+bS*l5<<(uint(aq)%32)+l6<<(uint(aq)%32)))=at
*_u8(a,uint32(at))=uint8(A)
l:T=l5+j
bY= *_i32(a,uint32(l0)+uint32(_consts[115]))
if bY<=l6{goto m
}
bZ= *_i32(a,uint32(l0)+uint32(_consts[116]))
if bZ<=T{goto m
}
b0= *_i32(a,uint32(l0)+uint32(_consts[118]))
b1= *_i32(a,uint32(l0)+uint32(_consts[119]))
au=2
b2= *_i32(a,uint32(l0)+uint32(_consts[120]))
b3= *_i32(a,uint32(l0)+uint32(_consts[121]))
b4=int32(*_u8(a,uint32(l0)+uint32(_consts[122])))
av=int32(*_u8(a,uint32(b4)+uint32(_consts[113])))
b5=base.I32_div_s(T,av)
aw=160
b6=base.I32_div_s(l6,av)
ax=b2+b3*b5*aw+b6*aw
*_i32(a,uint32(b0+b1*T<<(uint(au)%32)+l6<<(uint(au)%32)))=ax
*_u8(a,uint32(ax))=uint8(A)
m:goto d
E:be= *_i32(a,uint32(l2)+4)
af=base.B2i32(be<l5+f)
goto F
G:bh=int32(*_u8(a,uint32(ag&255)+uint32(_consts[123])))
bi=int32(*_u8(a,uint32(bh)+uint32(_consts[124])))
w=bi
goto H
P:bI=int32(*_u8(a,uint32(ap&255)+uint32(_consts[123])))
bJ=int32(*_u8(a,uint32(bI)+uint32(_consts[125])))
A=bJ
goto Q
}
func Fn30358(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,N,O,P,b,c,Q,l,R,S,T,U,V,W,n,o int32
var d,p,X,i,Y,q,Z,e,r,s,aa,ab,t,ac,u,ad int32
var ae,v,f,w,af,g,x,ag,ah,ai,y,z,aj,ak,A,al int32
var B,C,am,h,D,E,an,ao,j,F,ap,aq,ar,G,H,as int32
var at,I,au,J,K,av,aw,ax int32
var L int64
k=0
N=m.G0
O=m.G4
if N-O<65536{goto d
}
P=m.G0
m.G0=P-32
b= *_i32(a,uint32(l0)+364)
*_i32(a,uint32(b)+48)=l0
*_i32(a,uint32(b)+28)=l1
c= *_i32(a,uint32(l0)+316)
Q= *_i32(a,uint32(l0)+324)
if Q==0{goto e
}
if c==0{goto f
}
*_i32(a,uint32(b)+24)=19214
*_i32(a,uint32(b)+4)=19215
R= *_i32(a,uint32(b)+80)
if R!=0{goto c
}
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(S))
U=m.T0[T].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1000)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+80)=U
c:if l1==0{goto g
}
*_i32(a,uint32(b)+16)=19217
ae= *_i32(a,uint32(l0)+244)
if ae<=0{goto b
}
v=b+108
if c!=0{goto h
}
h=248
D=0
i:E=0
*_i32(a,uint32(h+b-196))=E
an= *_i32(a,uint32(l0)+324)
if an==E{goto j
}
k:K=D+1
av= *_i32(a,uint32(l0)+244)
if K<av{h=h+4
D=K
goto i
}
b:L=0
*_i64(a,uint32(b)+40)=L
*_i64(a,uint32(b)+72)=L
*_i32(a,uint32(b)+88)=0
aw= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+84)=aw
ax=m.G0
m.G0=ax+32
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+20)=19210
if c!=0{goto l
}
l=19212
m: *_i32(a,uint32(b)+4)=l
goto c
l:l=19211
goto m
f: *_i32(a,uint32(b)+4)=19213
goto c
a:return
g: *_i32(a,uint32(b)+16)=19216
W= *_i32(a,uint32(l0)+244)
if W<=0{goto b
}
n=base.B2i32(c==0)
o=b+92
if c!=0{goto n
}
e=248
r=0
o:s=0
*_i32(a,uint32(e+b-196))=s
aa= *_i32(a,uint32(l0)+324)
if aa==s{goto p
}
q:u=r+1
ad= *_i32(a,uint32(l0)+244)
if u<ad{e=e+4
r=u
goto o
}
goto b
n:d=248
p=k
r: *_i32(a,uint32(d+b-196))=0
X= *_i32(a,uint32(l0+d))
i= *_i32(a,uint32(X)+24)
*_i32(a,uint32(b)+68)=i
Fn30279(m,l0,n,i,o+i<<2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=p+1
Z= *_i32(a,uint32(l0)+244)
if q<Z{d=d+4
p=q
goto r
}
goto b
p:ab= *_i32(a,uint32(l0+e))
t= *_i32(a,uint32(ab)+20)
Fn30279(m,l0,n,t,o+t<<2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto q
h:f=248
w=k
s: *_i32(a,uint32(f+b-196))=0
af= *_i32(a,uint32(l0+f))
g= *_i32(a,uint32(af)+24)
*_i32(a,uint32(b)+68)=g
if 4<=uint32(g){goto t
}
u:y=v+g<<2
z= *_i32(a,uint32(y))
if z==0{goto v
}
B=z
w:base.MemoryFill(m,B,int32(0),int32(1028))
C=w+1
am= *_i32(a,uint32(l0)+244)
if C<am{f=f+4
w=C
goto s
}
goto b
t:x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+24)=g
*_i32(a,uint32(x)+20)=50
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag))
m.T0[ah].(func(*base.Module,int32))(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto u
v:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj))
A=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1028)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(y))=A
B=A
goto w
j:ao= *_i32(a,uint32(l0+h))
j= *_i32(a,uint32(ao)+20)
if 4<=uint32(j){goto x
}
y:G=v+j<<2
H= *_i32(a,uint32(G))
if H==0{goto z
}
J=H
A:base.MemoryFill(m,J,int32(0),int32(1028))
goto k
x:F= *_i32(a,uint32(l0))
*_i32(a,uint32(F)+24)=j
*_i32(a,uint32(F)+20)=50
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap))
m.T0[aq].(func(*base.Module,int32))(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto y
z:as= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(as))
I=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1028)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(G))=I
J=I
goto A
}
func Fn30550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,ao,D,ap,E,aq,F,G,H,r,s,e,i,I,J,K int32
var L,N,O,j,k,l,t,u,P,ar,f,Q,as,at,R,au int32
var av,b,aw,n,v,ax,d,o,ay,p,az,S,q,T,w,aA int32
var U,aB,aC,V,W,c,x,aD,aE,aF,y,aG,aH,aI,X,Y int32
var z,Z,aa,ab,aJ,ac,ad,g,h,ae,af,ag,aK,ah,ai,aL int32
var aM,aj,aN,aO,aP,ak,A,aQ,al,aR,am,aS,an,B,aT,aU int32
var aV int32
C=l2<<2
ao= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(C+ao))
ap= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(ap+C))
aq= *_i32(a,uint32(l1))
F=aq+l2<<3
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(F))
r= *_i32(a,uint32(l3)+4)
s= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
i= *_i32(a,uint32(l0)+452)
I= *_i32(a,uint32(i)+52)
J= *_i32(a,uint32(i)+48)
K= *_i32(a,uint32(i)+44)
L= *_i32(a,uint32(i)+40)
N= *_i32(a,uint32(l0)+112)
O=int32(uint32(N)>>1)
if O!=0{j=0
k=G
l=H
t=D
u=E
P=O
for{ar=int32(*_u8(a,uint32(u)))
f=2
Q=ar<<(uint(f)%32)
as= *_i32(a,uint32(K+Q))
at=int32(*_u8(a,uint32(t)))
R=at<<(uint(f)%32)
au= *_i32(a,uint32(J+R))
av= *_i32(a,uint32(Q+I))
b=j+s
aw= *_i32(a,uint32(R+L))
n=e+aw
v=int32(*_u8(a,uint32(l)))
ax=int32(*_u8(a,uint32(n+v)))
*_u8(a,uint32(b+f))=uint8(ax)
d=1
o=e+(au+av)>>16
ay=int32(*_u8(a,uint32(v+o)))
*_u8(a,uint32(b+d))=uint8(ay)
p=as+e
az=int32(*_u8(a,uint32(v+p)))
S=3
q=255
*_u8(a,uint32(b+S))=uint8(q)
*_u8(a,uint32(b))=uint8(az)
T=6
w=int32(*_u8(a,uint32(l+d)))
aA=int32(*_u8(a,uint32(n+w)))
*_u8(a,uint32(b+T))=uint8(aA)
U=5
aB=int32(*_u8(a,uint32(w+o)))
*_u8(a,uint32(b+U))=uint8(aB)
aC=int32(*_u8(a,uint32(w+p)))
V=7
*_u8(a,uint32(b+V))=uint8(q)
W=4
*_u8(a,uint32(b+W))=uint8(aC)
c=j+r
x=int32(*_u8(a,uint32(k)))
aD=int32(*_u8(a,uint32(n+x)))
*_u8(a,uint32(c+f))=uint8(aD)
aE=int32(*_u8(a,uint32(x+o)))
*_u8(a,uint32(c+d))=uint8(aE)
aF=int32(*_u8(a,uint32(x+p)))
*_u8(a,uint32(c+S))=uint8(q)
*_u8(a,uint32(c))=uint8(aF)
y=int32(*_u8(a,uint32(k+d)))
aG=int32(*_u8(a,uint32(n+y)))
*_u8(a,uint32(c+T))=uint8(aG)
aH=int32(*_u8(a,uint32(y+o)))
*_u8(a,uint32(c+U))=uint8(aH)
aI=int32(*_u8(a,uint32(y+p)))
*_u8(a,uint32(c+V))=uint8(q)
*_u8(a,uint32(c+W))=uint8(aI)
X=k+f
Y=l+f
z=j+8
Z=t+d
aa=u+d
ab=P-d
if ab!=0{j=z
k=X
l=Y
t=Z
u=aa
P=ab
continue
}
break
break
}
aJ= *_i32(a,uint32(l0)+112)
ac=X
ad=Y
g=z+r
h=z+s
ae=Z
af=aa
ag=aJ
}else{ac=G
ad=H
g=r
h=s
ae=D
af=E
ag=N
}
if ag&1!=0{aK=int32(*_u8(a,uint32(af)))
ah=2
ai=aK<<(uint(ah)%32)
aL= *_i32(a,uint32(K+ai))
aM=int32(*_u8(a,uint32(ae)))
aj=aM<<(uint(ah)%32)
aN= *_i32(a,uint32(J+aj))
aO= *_i32(a,uint32(ai+I))
aP= *_i32(a,uint32(aj+L))
ak=e+aP
A=int32(*_u8(a,uint32(ad)))
aQ=int32(*_u8(a,uint32(ak+A)))
*_u8(a,uint32(h)+2)=uint8(aQ)
al=e+(aO+aN)>>16
aR=int32(*_u8(a,uint32(A+al)))
*_u8(a,uint32(h)+1)=uint8(aR)
am=aL+e
aS=int32(*_u8(a,uint32(A+am)))
an=255
*_u8(a,uint32(h)+3)=uint8(an)
*_u8(a,uint32(h))=uint8(aS)
B=int32(*_u8(a,uint32(ac)))
aT=int32(*_u8(a,uint32(ak+B)))
*_u8(a,uint32(g)+2)=uint8(aT)
aU=int32(*_u8(a,uint32(B+al)))
*_u8(a,uint32(g)+1)=uint8(aU)
aV=int32(*_u8(a,uint32(B+am)))
*_u8(a,uint32(g)+3)=uint8(an)
*_u8(a,uint32(g))=uint8(aV)
}else{}
return
}
func Fn30551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,ao,D,ap,E,aq,F,G,H,r,s,e,i,I,J,K int32
var L,N,O,j,k,l,t,u,P,ar,f,Q,as,at,R,au int32
var av,b,S,aw,n,v,ax,o,ay,p,az,q,d,T,w,aA int32
var U,aB,aC,V,W,c,x,aD,aE,aF,y,aG,aH,aI,X,Y int32
var z,Z,aa,ab,aJ,ac,ad,g,h,ae,af,ag,aK,ah,ai,aL int32
var aM,aj,aN,aO,aP,ak,A,aQ,al,aR,am,aS,an,B,aT,aU int32
var aV int32
C=l2<<2
ao= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(C+ao))
ap= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(ap+C))
aq= *_i32(a,uint32(l1))
F=aq+l2<<3
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(F))
r= *_i32(a,uint32(l3)+4)
s= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
i= *_i32(a,uint32(l0)+452)
I= *_i32(a,uint32(i)+52)
J= *_i32(a,uint32(i)+48)
K= *_i32(a,uint32(i)+44)
L= *_i32(a,uint32(i)+40)
N= *_i32(a,uint32(l0)+112)
O=int32(uint32(N)>>1)
if O!=0{j=0
k=G
l=H
t=D
u=E
P=O
for{ar=int32(*_u8(a,uint32(u)))
f=2
Q=ar<<(uint(f)%32)
as= *_i32(a,uint32(K+Q))
at=int32(*_u8(a,uint32(t)))
R=at<<(uint(f)%32)
au= *_i32(a,uint32(J+R))
av= *_i32(a,uint32(Q+I))
b=j+s
S=3
aw= *_i32(a,uint32(R+L))
n=e+aw
v=int32(*_u8(a,uint32(l)))
ax=int32(*_u8(a,uint32(n+v)))
*_u8(a,uint32(b+S))=uint8(ax)
o=e+(au+av)>>16
ay=int32(*_u8(a,uint32(v+o)))
*_u8(a,uint32(b+f))=uint8(ay)
p=as+e
az=int32(*_u8(a,uint32(v+p)))
q=255
*_u8(a,uint32(b))=uint8(q)
d=1
*_u8(a,uint32(b+d))=uint8(az)
T=7
w=int32(*_u8(a,uint32(l+d)))
aA=int32(*_u8(a,uint32(n+w)))
*_u8(a,uint32(b+T))=uint8(aA)
U=6
aB=int32(*_u8(a,uint32(w+o)))
*_u8(a,uint32(b+U))=uint8(aB)
aC=int32(*_u8(a,uint32(w+p)))
V=4
*_u8(a,uint32(b+V))=uint8(q)
W=5
*_u8(a,uint32(b+W))=uint8(aC)
c=j+r
x=int32(*_u8(a,uint32(k)))
aD=int32(*_u8(a,uint32(n+x)))
*_u8(a,uint32(c+S))=uint8(aD)
aE=int32(*_u8(a,uint32(x+o)))
*_u8(a,uint32(c+f))=uint8(aE)
aF=int32(*_u8(a,uint32(x+p)))
*_u8(a,uint32(c))=uint8(q)
*_u8(a,uint32(c+d))=uint8(aF)
y=int32(*_u8(a,uint32(k+d)))
aG=int32(*_u8(a,uint32(n+y)))
*_u8(a,uint32(c+T))=uint8(aG)
aH=int32(*_u8(a,uint32(y+o)))
*_u8(a,uint32(c+U))=uint8(aH)
aI=int32(*_u8(a,uint32(y+p)))
*_u8(a,uint32(c+V))=uint8(q)
*_u8(a,uint32(c+W))=uint8(aI)
X=k+f
Y=l+f
z=j+8
Z=t+d
aa=u+d
ab=P-d
if ab!=0{j=z
k=X
l=Y
t=Z
u=aa
P=ab
continue
}
break
break
}
aJ= *_i32(a,uint32(l0)+112)
ac=X
ad=Y
g=z+r
h=z+s
ae=Z
af=aa
ag=aJ
}else{ac=G
ad=H
g=r
h=s
ae=D
af=E
ag=N
}
if ag&1!=0{aK=int32(*_u8(a,uint32(af)))
ah=2
ai=aK<<(uint(ah)%32)
aL= *_i32(a,uint32(K+ai))
aM=int32(*_u8(a,uint32(ae)))
aj=aM<<(uint(ah)%32)
aN= *_i32(a,uint32(J+aj))
aO= *_i32(a,uint32(ai+I))
aP= *_i32(a,uint32(aj+L))
ak=e+aP
A=int32(*_u8(a,uint32(ad)))
aQ=int32(*_u8(a,uint32(ak+A)))
*_u8(a,uint32(h)+3)=uint8(aQ)
al=e+(aO+aN)>>16
aR=int32(*_u8(a,uint32(A+al)))
*_u8(a,uint32(h)+2)=uint8(aR)
am=aL+e
aS=int32(*_u8(a,uint32(A+am)))
an=255
*_u8(a,uint32(h))=uint8(an)
*_u8(a,uint32(h)+1)=uint8(aS)
B=int32(*_u8(a,uint32(ac)))
aT=int32(*_u8(a,uint32(ak+B)))
*_u8(a,uint32(g)+3)=uint8(aT)
aU=int32(*_u8(a,uint32(B+al)))
*_u8(a,uint32(g)+2)=uint8(aU)
aV=int32(*_u8(a,uint32(B+am)))
*_u8(a,uint32(g))=uint8(an)
*_u8(a,uint32(g)+1)=uint8(aV)
}else{}
return
}
func Fn31367(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,c,z,A,B,C,j,D,k,ae,g,af,E,F,d int32
var ag,ah,ai,aj,ak,G,o,p,q,H,I,l,r,al,J,K int32
var L,N,O,P,Q,R,S,am,e,f,T,an,s,U,h,V int32
var W,X,ao,ap,t,aq,ar,u,v,as,w,x,Y,at,i,au int32
var av,Z int32
var aa,n,ab,ac,aw,ax,ad int64
_=ae
y=l0+l1*1348
b= *_i32(a,uint32(y)+72)
if b==0{goto d
}
c= *_i32(a,uint32(y+52)+12)
if c==0{goto d
}
z= *_i32(a,uint32(l0)+24)
if z<=0{goto d
}
A= *_i32(a,uint32(l0)+28)
if l1!=0{goto f
}
B=16
g:if l1!=0{goto h
}
C=12
i:if l1!=0{goto j
}
j=4
k:D=44
k=b+c*D
ae=base.B2i32(c<=0)
g=A
l:af=int32(*_u16(a,uint32(g)))
if(j|16)&af==0{goto m
}
n:Z=g+40
if uint32(Z)<uint32(A+z*40){g=Z
goto l
}
d:return
f:B=20
goto g
h:C=14
goto i
j:j=8
goto k
m:E= *_i32(a,uint32(g+j))
F=int32(*_i16(a,uint32(b)))
d=int32(*_i16(a,uint32(g+C)))
if d<=F{goto o
}
ai=int32(*_i16(a,uint32(k-D)))
if ai<=d{goto p
}
if base.B2i32(uint32(c)<9)==0{goto q
}
J=0
if c<=0{e=J
f=F
goto a
}
K=int32(*_i16(a,uint32(b)))
if d<=K{e=J
f=K
goto a
}
if c==1{goto b
}
L=int32(*_i16(a,uint32(b)+44))
if d<=L{goto r
}
if c==2{goto b
}
N=int32(*_i16(a,uint32(b)+88))
if d<=N{goto s
}
if c==3{goto b
}
O=int32(*_i16(a,uint32(b)+132))
if d<=O{goto t
}
if c==4{goto b
}
P=int32(*_i16(a,uint32(b)+176))
if d<=P{goto u
}
if c==5{goto b
}
Q=int32(*_i16(a,uint32(b)+220))
if d<=Q{goto v
}
if c==6{goto b
}
R=int32(*_i16(a,uint32(b)+264))
if d<=R{goto w
}
if c==7{goto b
}
S=int32(*_i16(a,uint32(b)+308))
if S<d{goto b
}
e=7
f=S
a:T=65535
if f&T!=d&T{s=e
goto e
}
an= *_i32(a,uint32(b+e*44)+8)
i=an
c: *_i32(a,uint32(g+B))=i
au=int32(*_u16(a,uint32(g)))
av=au|j
*_u16(a,uint32(g))=uint16(av)
goto n
o:ag= *_i32(a,uint32(b)+8)
ah= *_i32(a,uint32(b)+4)
i=ag+E-ah
goto c
p:aj= *_i32(a,uint32(k-36))
ak= *_i32(a,uint32(k-40))
i=aj+E-ak
goto c
e:U=44
h=b+s*U
V=h-U
W=h-28
X= *_i32(a,uint32(W))
if X==0{goto x
}
Y=X
y:at= *_i32(a,uint32(h-36))
ax=int64(*_i16(a,uint32(V)))
ad=base.I64_extend_i32_s(Y)*(base.I64_extend_i32_s(d)-ax)
i=at+base.I32_wrap_i64(int64(uint64(ad+ad>>63+32768)>>16))
goto c
q:G=0
if c<=0{s=G
goto e
}
o=G
p=c
z:q=int32(uint32(o+p)>>1)
H=b+q*44
I=int32(*_i16(a,uint32(H)))
if d<I{goto A
}
if d<=I{goto B
}
l=q+1
r=p
C:if l<r{o=l
p=r
goto z
}
s=l
goto e
B:al= *_i32(a,uint32(H)+8)
i=al
goto c
A:l=o
r=q
goto C
b:am=int32(*_u16(a,uint32(k)))
e=c
f=am
goto a
r:e=1
f=L
goto a
s:e=2
f=N
goto a
t:e=3
f=O
goto a
u:e=4
f=P
goto a
v:e=5
f=Q
goto a
w:e=6
f=R
goto a
x:ao= *_i32(a,uint32(h)+8)
ap= *_i32(a,uint32(h-36))
t=ao-ap
aq=int32(*_i16(a,uint32(h)))
ar=int32(*_i16(a,uint32(V)))
u=aq-ar
v=0
aa=base.I64_extend_i32_s(u)
as=base.B2i32(u<v)
if u<v{goto D
}
n=aa
E:if n==0{goto F
}
ab=base.I64_extend_i32_s(t)
if t<0{goto G
}
ac=ab
H:aw=base.I64_div_u_s(ac<<16+int64(uint64(n)>>1),n)
w=base.I32_wrap_i64(aw)
I:if base.B2i32(t<0)^as!=0{goto J
}
x=w
K: *_i32(a,uint32(W))=x
Y=x
goto y
D:n=0-aa
goto E
F:w=2147483647
goto I
G:ac=0-ab
goto H
J:x=v-w
goto K
}
func Fn31696(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,ai,aj,ak,b,al,am,an,A,ao,ap,aq,B,ar,C,D int32
var E,as,at,au,av,F,aw,G,e,c,i,H,j,k,l,n int32
var I,o,J,p,K,L,N,O,g,P,Q,R,S,ax,T,q int32
var ay,az,aA,aB,aC,aD,aE,U,aF,V,f,d,r,W,s,t int32
var u,v,X,w,Y,x,Z,aa,ab,ac,h,ad,ae,af,ag,aG int32
var ah,y,aH,aI,aJ int32
z=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto c
}
ak=m.G0
b=ak-16
m.G0=b
al= *_i32(a,uint32(l2))
if 0<al{goto a
}
if 24<=uint32(l1){goto d
}
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+88)
A=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+84)
B=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
C=l0+l1<<2
D=C+4
E= *_i32(a,uint32(C)+4)
if A<E{goto e
}
if B<=E{goto a
}
aB=int32(*_u8(a,uint32(l0)+140))
if aB&8!=0{goto f
}
g: *_i32(a,uint32(D))=B
U=int32(*_u8(a,uint32(l0)+124))
if U==127{goto h
}
y=U
i:aH=y+1
*_u8(a,uint32(l0)+124)=uint8(aH)
*_u8(a,uint32(l0+l1)+100)=uint8(y)
aI=int32(*_u8(a,uint32(l0)+140))
aJ=aI&244
*_u8(a,uint32(l0)+140)=uint8(aJ)
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l2))=1
goto a
b:return
e:as=int32(*_u8(a,uint32(l0)+140))
if as&8!=0{goto j
}
k: *_i32(a,uint32(D))=A
F=int32(*_u8(a,uint32(l0)+124))
if F==127{goto l
}
q=F
m:ay=q+1
*_u8(a,uint32(l0)+124)=uint8(ay)
*_u8(a,uint32(l0+l1)+100)=uint8(q)
az=int32(*_u8(a,uint32(l0)+140))
aA=az&244
*_u8(a,uint32(l0)+140)=uint8(aA)
goto a
j: *_i32(a,uint32(b)+8)=0
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at)+128)
m.T0[au].(func(*base.Module,int32,int32))(m,l0,b+8)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto k
l:aw=1
*_u8(a,uint32(l0)+124)=uint8(aw)
G=z
n:e=int32(*_i8(a,uint32(l0)+124))
c=0
i=127
H= -1
o:j=l0+c
k=int32(*_i8(a,uint32(j+102)))
l=int32(*_i8(a,uint32(j+101)))
n=int32(*_i8(a,uint32(j+100)))
I=base.B2i32(e<n)&base.B2i32(n<i)
if I!=0{goto p
}
o=i
q:J=base.B2i32(e<l)&base.B2i32(l<o)
if J!=0{goto r
}
p=o
s:K=base.B2i32(e<k)&base.B2i32(k<p)
if K!=0{goto t
}
L=p
u:if I!=0{goto v
}
N=H
w:if J!=0{goto x
}
O=N
y:if K!=0{goto z
}
g=O
A:P=c+3
if P!=24{c=P
i=L
H=g
goto o
}
if g<0{T=e
goto B
}
Q=1
R=e+Q
*_u8(a,uint32(l0)+124)=uint8(R)
*_u8(a,uint32(g+(l0+100)))=uint8(R)
S=G+Q
if S!=24{G=S
goto n
}
ax=int32(*_u8(a,uint32(l0)+124))
T=ax
B:q=T+1
goto m
p:o=n
goto q
r:p=l
goto s
t:L=k
goto u
v:N=c
goto w
x:O=c+1
goto y
z:g=c+2
goto A
f: *_i32(a,uint32(b)+12)=0
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+128)
m.T0[aD].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto g
h:aF=1
*_u8(a,uint32(l0)+124)=uint8(aF)
V=z
C:f=int32(*_i8(a,uint32(l0)+124))
d=0
r=127
W= -1
D:s=l0+d
t=int32(*_i8(a,uint32(s+102)))
u=int32(*_i8(a,uint32(s+101)))
v=int32(*_i8(a,uint32(s+100)))
X=base.B2i32(f<v)&base.B2i32(v<r)
if X!=0{goto E
}
w=r
F:Y=base.B2i32(f<u)&base.B2i32(u<w)
if Y!=0{goto G
}
x=w
H:Z=base.B2i32(f<t)&base.B2i32(t<x)
if Z!=0{goto I
}
aa=x
J:if X!=0{goto K
}
ab=W
L:if Y!=0{goto M
}
ac=ab
N:if Z!=0{goto O
}
h=ac
P:ad=d+3
if ad!=24{d=ad
r=aa
W=h
goto D
}
if h<0{ah=f
goto Q
}
ae=1
af=f+ae
*_u8(a,uint32(l0)+124)=uint8(af)
*_u8(a,uint32(h+(l0+100)))=uint8(af)
ag=V+ae
if ag!=24{V=ag
goto C
}
aG=int32(*_u8(a,uint32(l0)+124))
ah=aG
Q:y=ah+1
goto i
E:w=v
goto F
G:x=u
goto H
I:aa=t
goto J
K:ab=d
goto L
M:ac=d+1
goto N
O:h=d+2
goto P
}
func Fn33083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 float64)float64{a:=m.M
var h,N,O,P,b,k,l,Q,c,R,n,o,p,S,T,U int32
var V,W,q,X,f,Y,r,Z,s,aa,t,ab,ac,ad,d,ae int32
var i,af,u,ag,e,ah,v,ai,aj,w,ak,x,y,al,am,an int32
var z,A,B,ao,ap,aq,ar,as,at,au,av,C,D,E,F,aw int32
var G,ax,ay,az,j,aA,H,aB,aC,aD,aE,aF,aG,aH,aI,I int32
var aJ,aK,aL,aM,aN,aO,aP,aQ int32
var J,aR,K,aS,L,g float64
_,_,_,_,_=al,ay,aK,aN,aP
h=0
J=float64(0)
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
b=P-192
m.G0=b
k=0
*_i32(a,uint32(b)+188)=k
l=b+188
Q=m.G0
c=Q-16
m.G0=c
R= *_i32(a,uint32(l4)+8)
n=int32(*_i16(a,uint32(l4)+4))
if n<k{goto h
}
o=n>>5
i:if o==0{goto j
}
p= *_i32(a,uint32(l0)+88)
S= *_i32(a,uint32(p))
T= *_i32(a,uint32(S)+100)
U=m.T0[T].(func(*base.Module,int32)int32)(m,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{d=h
goto b
}
W= *_i32(a,uint32(l0)+88)
q=Fn33302(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if q==0{goto k
}
f=Fn33408(m,q,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if f==0{goto l
}
*_i32(a,uint32(c)+12)=0
r=Fn33061(m,f,c+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if uint32(r)<=65535{goto d
}
t=r
m:ab=Fn33058(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn33742(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=base.B2i32(t== -1)
b:m.G0=c+16
if d==0{goto n
}
if l6==0{goto o
}
*_i64(a,uint32(b)+16)= -4294967296
*_i32(a,uint32(b)+12)=25935596
j=Fn32037(m,b+80)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
H= *_i32(a,uint32(l0)+88)
aB= *_i32(a,uint32(H))
aC= *_i32(a,uint32(aB)+100)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,H)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l6))
aG= *_i32(a,uint32(aF)+40)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,float64,float64,int32,int32,int32,int32)int32)(m,l6,l1,b+12,l3,l9,aD,l7,l8,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto e
}
I= *_i32(a,uint32(b)+16)
if I==0{goto e
}
*_i32(a,uint32(l5)+4)=I
aR= *_f64(a,uint32(j)+8)
K=aR
p:aK=Fn32044(m,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g=K
c:m.G0=b+192
return g
g:base.Wasm_trap_unreachable()
for{}
h:o=R
goto i
j:d=1
goto b
a:return float64(0)
k: *_i32(a,uint32(l))=7
d=h
goto b
l: *_i32(a,uint32(l))=7
d=h
goto b
d:s=Fn33061(m,f,c+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if uint32(s)<65536{goto d
}
t=s
goto m
f:aP=Fn32044(m,i)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=L
goto c
q:aM= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l5)+4)=aM+e
aS= *_f64(a,uint32(i)+8)
aN=Fn35521(m,b+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
L=aS
goto f
n:ae= *_i32(a,uint32(b)+188)
if 0<ae{g=J
goto c
}
*_i64(a,uint32(b)+180)= -4294967296
*_i32(a,uint32(b)+176)=25935596
i=Fn32037(m,b+80)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u=Fn33084(m,l0,l1,l4,l2,b+76)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=u{goto r
}
s: *_i32(a,uint32(l5)+4)=0
L=J
goto f
r:e=u
t:ah=2
*_u16(a,uint32(b)+16)=uint16(ah)
*_i32(a,uint32(b)+12)=26254004
v=b+12
ai=int32(*_u8(a,uint32(v)+4))
if ai&1!=0{goto u
}
v:w=0
ak= *_i32(a,uint32(b)+20)
x=int32(*_i16(a,uint32(b)+16))
if x<w{goto w
}
y=x>>5
x:al=Fn35558(m,b+12,w,y,l1,0,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+20)
z=int32(*_i16(a,uint32(b)+16))
if z<0{goto y
}
A=z>>5
z:if 0<A{goto A
}
B: *_i32(a,uint32(b)+180)=0
aw= *_i32(a,uint32(b)+76)
G=Fn33084(m,l0,l1,l4,aw+e,b+76)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn35521(m,b+12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<=G{e=G
goto t
}
goto s
u:aj=2
*_u16(a,uint32(v)+4)=uint16(aj)
goto v
w:y=ak
goto x
y:A=an
goto z
A:B= *_i32(a,uint32(l0)+88)
ao= *_i32(a,uint32(B))
ap= *_i32(a,uint32(ao)+100)
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l6))
at= *_i32(a,uint32(as)+40)
au=m.T0[at].(func(*base.Module,int32,int32,int32,float64,float64,int32,int32,int32,int32)int32)(m,l6,b+12,b+176,l3,l9,aq,l7,l8,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
C= *_i32(a,uint32(b)+180)
if C==e{goto C
}
D=0
D:if D!=0{goto q
}
E= *_i32(a,uint32(b)+184)
if 0<E{goto E
}
F=C
F: *_i32(a,uint32(l5)+8)=F
goto B
C:D=au
goto D
E:F=E
goto F
o:g=l3
goto c
e:aJ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l5)+8)=aJ
K=float64(0)
goto p
}
func Fn33122(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,q,t,L,N,e,u,O,b,P,Q,g,d,f int32
var R,h,v,l,w,i,S,x,T,y,c,j,z,k,A,n int32
var B,o,U,C,V,W,p,D,X,Y,Z,aa,r,E,s,ab int32
var F,G,ac,ad,ae,af,H,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap int64
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
q=0
*_i32(a,uint32(l0)+32)=q
*_i64(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+12)=4294967295
*_i64(a,uint32(l0)+4)= -4294967296
*_u16(a,uint32(l0)+20)=uint16(q)
*_i32(a,uint32(l0))=25874328
t= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+32)=t
if q<t{goto e
}
ap= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=ap
L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=L
N= *_i32(a,uint32(l1)+16)
if N!=0{goto k
}
l:ad=int32(*_u16(a,uint32(l1)+20))
*_u16(a,uint32(l0)+20)=uint16(ad)
ae= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=ae
af= *_i32(a,uint32(l1)+28)
if af==0{goto e
}
H=Fn34278(m,36)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if H==0{goto m
}
ah= *_i32(a,uint32(l1)+28)
ai=Fn33122(m,H,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+28)=ai
c:ao=m.G0
m.G0=ao+32
return l0
j:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(e))=7
goto c
m: *_i64(a,uint32(l0)+28)=30064771072
goto c
e:goto c
o:an= *_i32(a,uint32(e))
if an<=0{goto n
}
goto e
p:ak= *_i32(a,uint32(b))
al= *_i32(a,uint32(ak)+4)
m.T0[al].(func(*base.Module,int32))(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
k:e=l0+32
u=Fn34278(m,20)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if u==0{goto o
}
b=Fn35894(m,u,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
if 0<Q{goto p
}
*_i32(a,uint32(l0)+16)=b
g= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(g)+4)
f= *_i32(a,uint32(b)+8)
if base.B2i32(0<=d)&base.B2i32(d<=f)!=0{c=d
j=f
goto f
}
R= *_i32(a,uint32(e))
if 0<R{goto b
}
if d<0{goto g
}
if d<=f{c=d
j=f
goto f
}
h= *_i32(a,uint32(b)+12)
if h<=0{goto i
}
if d<=h{goto i
}
*_i32(a,uint32(e))=15
b:goto l
a:return 0
g: *_i32(a,uint32(e))=1
goto b
f:z= *_i32(a,uint32(b)+4)
if c<=z{goto h
}
if j<c{goto q
}
p=z
r:if c<=p{goto h
}
D=(c-p)<<2
if D==0{goto h
}
X= *_i32(a,uint32(b)+16)
base.MemoryFill(m,X+p<<2,int32(0),D)
h: *_i32(a,uint32(b)+4)=c
d:Y= *_i32(a,uint32(g)+4)
if Y<=0{goto b
}
Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(g)+16)
r=Z
E=0
s=aa
s:ab= *_i32(a,uint32(s))
*_i32(a,uint32(r))=ab
F=4
G=E+1
ac= *_i32(a,uint32(g)+4)
if G<ac{r=r+F
E=G
s=s+F
goto s
}
goto b
i:if 1073741823<f{goto g
}
v=f<<1
if d<v{goto t
}
l=d
u:if l<h{goto v
}
w=h
w:if 0<h{goto x
}
i=l
y:if 536870911<i{goto g
}
S= *_i32(a,uint32(b)+16)
x=Fn34279(m,S,i<<2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if x==0{goto z
}
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+16)=x
y= *_i32(a,uint32(g)+4)
if y<0{goto b
}
c=y
j=i
goto f
t:l=v
goto u
v:w=l
goto w
x:i=w
goto y
z: *_i32(a,uint32(e))=7
goto b
q:if 1073741823<j{goto d
}
k= *_i32(a,uint32(b)+12)
if base.B2i32(0<k)&base.B2i32(k<c)!=0{goto d
}
A=j<<1
if c<A{goto A
}
n=c
B:if n<k{goto C
}
B=k
D:if 0<k{goto E
}
o=n
F:if 536870911<o{goto d
}
U= *_i32(a,uint32(b)+16)
C=Fn34279(m,U,o<<2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if C==0{goto d
}
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+16)=C
W= *_i32(a,uint32(b)+4)
p=W
goto r
A:n=A
goto B
C:B=n
goto D
E:o=B
goto F
}
func Fn33370(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ap,aq,ar,f,as,H,at,au,av,aw,ax,l,I,n,ay int32
var az,aA,t,aB,aC,aD,u,v,w,J,K,L,N,g,O,P int32
var Q,R,S,aE,aF,x,aG,T,aH,U,y,o,V,W,aI,X int32
var aJ,Y,z,aK,A,Z,aL,aa,aM,p,h,i,aN,j,aO,aP int32
var B,aQ,aR,aS,C,D,ab,aT,aU,ac,ad,b,aV,E,q,aW int32
var aX,ae,aY,c,af,aZ,ag,a0,r,ah,a1,ai,a2,aj,a3,ak int32
var a4,al,am,an,a5,k,s,F,ao,a6,a7,a8,G,a9,ba,bb int32
var d int32
e=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
f=ar-16
m.G0=f
if l0==l1{goto l
}
as= *_i32(a,uint32(l0))
H=4
at= *_i32(a,uint32(as-H))
au= *_i32(a,uint32(at)+4)
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(av-H))
ax= *_i32(a,uint32(aw)+4)
if base.B2i32(au==ax)==0{d=e
goto a
}
l= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(l)+16)
n= *_i32(a,uint32(l1)+8)
ay= *_i32(a,uint32(n)+16)
if I!=ay{g=e
goto c
}
if I&12!=0{goto m
}
n:t= *_i32(a,uint32(l)+44)
aB= *_i32(a,uint32(n)+44)
if t!=aB{g=e
goto c
}
if t<=0{g=1
goto c
}
aC= *_i32(a,uint32(n)+40)
aD= *_i32(a,uint32(l)+40)
u=t-1
v=aD
w=aC
o:J= *_i32(a,uint32(v))
K= *_i32(a,uint32(w))
L=base.B2i32(J==K)
if J!=K{g=L
goto c
}
N=4
if u!=0{u=u-1
v=v+N
w=w+N
goto o
}
g=L
c:if g==0{d=e
goto a
}
O= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(l1)+4)
if O==P{goto p
}
Q= *_i32(a,uint32(O)+16)
R=0
S= *_i32(a,uint32(P)+16)
if base.B2i32(Q==R)^base.B2i32(S==R)!=0{d=e
goto a
}
if Q!=0{goto q
}
r:x= *_i32(a,uint32(l1)+12)
if S!=0{goto s
}
t:T=1
aH= *_i32(a,uint32(l0)+12)
U=24
y=aH+U
o=x+U
V=0
W=int32(*_u16(a,uint32(y)+4))
if W&T!=0{goto u
}
X=int32(*_u16(a,uint32(o)+4))
if X&1!=0{p=V
goto f
}
aJ= *_i32(a,uint32(y)+8)
Y=base.I32_extend16_s(W)
if Y<0{goto v
}
z=Y>>5
w:aK= *_i32(a,uint32(o)+8)
A=base.I32_extend16_s(X)
if A<0{goto x
}
Z=A>>5
y:if z!=Z{p=V
goto f
}
aL= *_i32(a,uint32(o)+16)
if A&2!=0{goto z
}
aa=aL
A:aM=Fn35533(m,y,aa,z)
a=m.M
p=base.B2i32(aM!=0)
f:if p&1!=0{d=T
goto a
}
h:h=0
*_i32(a,uint32(f)+12)=h
i=Fn33371(m,l0,f+12)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
j=Fn33371(m,l1,f+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP= *_i32(a,uint32(f)+12)
if aP<=0{goto B
}
if j==0{G=h
goto C
}
ao=h
D:a6=Fn35414(m,j)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
Fn33742(m,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
G=ao
C:if i==0{d=G
goto a
}
a9=Fn35414(m,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
Fn33742(m,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
d=G
a:m.G0=f+16
return d
k:base.Wasm_trap_unreachable()
for{}
l:d=1
goto a
m:az= *_i32(a,uint32(l)+20)
aA= *_i32(a,uint32(n)+20)
if az!=aA{g=e
goto c
}
goto n
p:d=1
goto a
q:aE= *_i32(a,uint32(l0)+12)
aF=int32(*_u16(a,uint32(aE)+28))
if uint32(aF)<32{goto h
}
goto r
s:aG=int32(*_u16(a,uint32(x)+28))
if uint32(aG)<32{goto h
}
goto t
u:aI=int32(*_u16(a,uint32(o)+4))
p=aI
goto f
v:z=aJ
goto w
x:Z=aK
goto y
z:aa=x+30
goto A
b:return 0
B:B= *_i32(a,uint32(i)+16)
aQ= *_i32(a,uint32(j)+16)
if B!=aQ{s=h
goto d
}
if 0<B{goto E
}
F:b= *_i32(a,uint32(i)+44)
if b!=0{goto G
}
E=0
H:q= *_i32(a,uint32(j)+44)
if q!=0{goto I
}
if E==0{goto i
}
F=0
j:ao=F
goto D
d:F=s
goto j
E:aR= *_i32(a,uint32(j)+8)
aS= *_i32(a,uint32(i)+8)
C=aR
D=aS
ab=B
J:aT= *_i32(a,uint32(D))
aU= *_i32(a,uint32(C))
if aT!=aU{s=h
goto d
}
ac=4
ad=ab-1
if ad!=0{C=C+ac
D=D+ac
ab=ad
goto J
}
goto F
G:aV= *_i32(a,uint32(b)+4)
E=base.B2i32(aV!=0)
goto H
i:if b==0{goto g
}
aX= *_i32(a,uint32(b)+4)
if aX==0{goto g
}
ae=0
aY=m.G0
c=aY-16
m.G0=c
af= *_i32(a,uint32(b)+4)
aZ= *_i32(a,uint32(q)+4)
if af!=aZ{k=ae
goto e
}
ag=1
a0= *_i32(a,uint32(b)+20)
if a0==0{k=ag
goto e
}
if af<=0{k=ag
goto e
}
r=0
ah=ae
K:a1= *_i32(a,uint32(b)+12)
ai= *_i32(a,uint32(a1+r))
*_i32(a,uint32(c)+12)=ai
a2= *_i32(a,uint32(q)+12)
aj= *_i32(a,uint32(a2+r))
a3= *_i32(a,uint32(b)+20)
*_i32(a,uint32(c)+4)=ai
*_i32(a,uint32(c))=aj
*_i32(a,uint32(c)+8)=aj
ak=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,c+4,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
al=0
am=base.B2i32(ak!=al)
if ak==al{k=am
goto e
}
an=ah+1
a5= *_i32(a,uint32(b)+4)
if an<a5{r=r+4
ah=an
goto K
}
k=am
e:m.G0=c+16
if k!=0{goto g
}
F=0
goto j
I:aW= *_i32(a,uint32(q)+4)
if E^base.B2i32(aW!=0)!=0{s=h
goto d
}
goto i
g:s=1
goto d
}
func Fn33581(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,ah,b,ai,E,aj,h,ak,al,am,i,j,an,F,k,c int32
var ao,G,ap,aq,ar,as,at,au,av,q,r,aw,H,l,n,I int32
var ax,s,o,t,J,K,L,f,ay,N,az,u,v,O,P,w int32
var Q,x,R,S,T,U,V,g,aA,aB,aC,aD,aE,W,aF,aG int32
var aH,X,aI,Y,y,aJ,z,Z,aa,aK,ab,aL,aM,ac,aN,aO int32
var aP,aQ,aR,aS,A,B,ad,C,ae,aT,aU,d,aV,aW,af,aX int32
var aY,e,aZ,ag,a0,p,a1 int32
_,_,_,_,_,_=aD,aG,aO,aT,aV,aX
D=0
ah=m.G0
b=ah-144
m.G0=b
Fn33793(m,20,21749)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
E=Fn35679(m,0,9393026,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
h=Fn35666(m,E,8591141,E,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1))
if 0<al{goto b
}
if h==0{goto i
}
am= *_i32(a,uint32(h)+108)
i=am
j:j=Fn34278(m,i<<2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if j!=0{goto k
}
*_i32(a,uint32(l1))=7
b:Fn35641(m,h)
a=m.M
a1=m.ExcPending
if a1==0{m.G0=b+144
return
}
a:return
e:aZ= *_i32(a,uint32(l1))
if 0<aZ{goto b
}
ag=Fn34279(m,j,e<<2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if ag!=0{goto l
}
p=j
m:switch l0{case 0:goto n
case 1:goto o
case 2:goto p
default:goto b
}
f:aX=Fn35521(m,b+76)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
e=c
goto e
i:i=0
goto j
k:if i<=0{e=D
goto e
}
F=1
k=0
c=D
q:ao=2
*_u16(a,uint32(b)+80)=uint16(ao)
*_i32(a,uint32(b)+76)=26254004
*_i32(a,uint32(b)+12)=0
G=Fn35656(m,h,k,b+12,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+8)=G
aq= *_i32(a,uint32(l1))
if aq<=0{goto r
}
Fn35503(m,b+76)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s:av= *_i32(a,uint32(l1))
if 0<av{goto f
}
q=b+76
r=0
aw= *_i32(a,uint32(b)+84)
H=int32(*_i16(a,uint32(b)+80))
if H<r{goto t
}
l=H>>5
u:n=11
I=int32(*_u16(a,uint32(q)+4))
if I&1!=0{g=255
goto d
}
ax= *_i32(a,uint32(q)+8)
s=base.I32_extend16_s(I)
if s<0{goto v
}
o=s>>5
w:if r<o{goto x
}
t=o
y:J=o-t
if l<J{goto z
}
K=J
A:L=0
if L<=l{goto B
}
f=L
C:ay= *_i32(a,uint32(q)+16)
N=25885264
az=base.B2i32(f<n)
u=base.B2i32(n<f)-az
if f<n{goto D
}
v=n
E:if v<=0{g=u
goto d
}
if s&2!=0{goto F
}
O=ay
G:P=t<<1+O
if P==N{g=u
goto d
}
w=P
Q=v+1
x=N
H:R=int32(*_u16(a,uint32(w)))
S=int32(*_u16(a,uint32(x)))
if R==S{goto I
}
g=int32(uint32(R-S)>>15)|1
d: *_i32(a,uint32(b))=25885264
if base.I32_extend8_s(g)==0{d=c
goto c
}
if uint32(F)<uint32(l0-F){goto g
}
aA=2
*_u16(a,uint32(b)+16)=uint16(aA)
*_i32(a,uint32(b)+12)=26254004
Fn34196(m,b+76,b+12,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l1))
if 0<aC{goto J
}
W=int32(*_u16(a,uint32(b)+16))
if W&1!=0{goto K
}
X=int32(*_u16(a,uint32(b)+80))
if X&1!=0{goto h
}
aI= *_i32(a,uint32(b)+20)
Y=base.I32_extend16_s(W)
if Y<0{goto L
}
y=Y>>5
M:aJ= *_i32(a,uint32(b)+84)
z=base.I32_extend16_s(X)
if z<0{goto N
}
Z=z>>5
O:if y!=Z{goto h
}
aa=b+12
aK= *_i32(a,uint32(b)+92)
if z&2!=0{goto P
}
ab=aK
Q:aL= *_i32(a,uint32(aa)+16)
aM=int32(*_u16(a,uint32(aa)+4))
if aM&2!=0{goto R
}
ac=aL
S:aN=Fn37983(m,ac,ab,y<<1)
a=m.M
aO=Fn35521(m,b+12)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if base.B2i32(aN==0)==0{d=c
goto c
}
T:if l0!=2{goto g
}
aQ=Fn33585(m,b+76,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l1))
if 0<aS{goto f
}
A=aQ
B=25885418
U:ad=int32(*_u16(a,uint32(B)))
C=int32(*_u16(a,uint32(A)))
if C==0{goto V
}
ae=2
if ad==C{A=A+ae
B=B+ae
goto U
}
V:if C-ad==0{d=c
goto c
}
g: *_i32(a,uint32(j+c<<2))=k
d=c+1
c:aV=Fn35521(m,b+76)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
af=k+1
if i!=af{k=af
c=d
goto q
}
e=d
goto e
r: *_i32(a,uint32(b)+140)=G
ar= *_i32(a,uint32(b)+12)
Fn35513(m,b+76,1,b+140,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+4)=at
goto s
t:l=aw
goto u
v:o=ax
goto w
x:t=r
goto y
z:K=l
goto A
B:f=K
goto C
D:v=f
goto E
F:O=b+82
goto G
I:T=2
U=1
V=Q-U
if U<V{w=w+T
Q=V
x=x+T
goto H
}
g=u
goto d
h:aT=Fn35521(m,b+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=c
goto c
J:aD=Fn35521(m,b+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto f
K:aF=int32(*_u16(a,uint32(b)+80))
aG=Fn35521(m,b+12)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aF&1!=0{goto T
}
d=c
goto c
L:y=aI
goto M
N:Z=aJ
goto O
P:ab=b+82
goto Q
R:ac=b+18
goto S
l:p=ag
goto m
p: *(*int32)(unsafe.Add(a,_consts[126]))=e
*(*int32)(unsafe.Add(a,_consts[127]))=p
goto b
o: *(*int32)(unsafe.Add(a,_consts[128]))=e
*(*int32)(unsafe.Add(a,_consts[129]))=p
goto b
n: *(*int32)(unsafe.Add(a,_consts[130]))=e
*(*int32)(unsafe.Add(a,_consts[131]))=p
goto b
}
func Fn33856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,an,b,ao,w,x,g,h,i,d,ap,y,z,aq,ar,j int32
var as,A,B,at,au,av,k,C,D,E,F,aw,G,l,ax,e int32
var H,f,ay,az,aA,I,J,aB,K,aC,aD,aE,L,N,n,O int32
var P,aF,Q,aG,aH,o,R,aI,aJ,aK,S,p,T,aL,q,aM int32
var aN,aO,aP,U,V,W,X,Y,Z,r,aa,ab,aQ,ac,aR,aS int32
var s,ad,ae,t,aT,aU,aV,af,aW,aX,ag,ah,u,ai,aj,aY int32
var ak,aZ,a0,v,al,a1,a2,a3 int32
var am,a4,a5 int64
_=aO
c=0
an=m.G0
b=an-144
m.G0=b
am=0
*_i64(a,uint32(l0)+56)=am
*_i32(a,uint32(l0)+52)=c
*_u8(a,uint32(l0)+16)=uint8(c)
*_i32(a,uint32(l0)+12)=8
*_i64(a,uint32(l0))=am
*_i32(a,uint32(l0)+8)=l0+20
ao= *_i32(a,uint32(l3))
if c<ao{goto b
}
w= *_i32(a,uint32(l1)+4)
if w<=0{goto b
}
x=b+104
g=b+44
h=c
i=c
d:d=b+136
ap= *_i32(a,uint32(l1)+8)
y=2
z= *_i32(a,uint32(ap+i<<(uint(y)%32)))
aq= *(*int32)(unsafe.Add(a,_consts[132]))
ar= *_i32(a,uint32(z))
j= *_i32(a,uint32(aq+ar<<(uint(y)%32)))
*_i32(a,uint32(d))=j
if j==0{goto e
}
as=Fn37997(m,j)
a=m.M
*_i32(a,uint32(d)+4)=as
f:a4= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=a4
A=b+8
B= *_i32(a,uint32(l2))
if B!=0{goto g
}
h: *_i32(a,uint32(l3))=5
l=0
i:ax= *_i32(a,uint32(l3))
if 0<ax{goto b
}
if l==0{goto j
}
e=b+16
H= *_i32(a,uint32(l)+8)
if H!=0{goto k
}
f=9844351
l: *_i32(a,uint32(e))=f
if f==0{goto m
}
ay=Fn37997(m,f)
a=m.M
*_i32(a,uint32(e)+4)=ay
n:a5= *_i64(a,uint32(e))
*_i64(a,uint32(b))=a5
Fn32471(m,b+24,b,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=aA
I= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+92)=I
J= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+96)=J
aB=int32(*_u8(a,uint32(b)+40))
*_u8(a,uint32(b)+100)=uint8(aB)
if I==g{goto o
}
aC=0
*_u8(a,uint32(b)+40)=uint8(aC)
*_i32(a,uint32(b)+36)=8
*_i32(a,uint32(b)+32)=g
c: *_i32(a,uint32(b)+28)=0
aD= *_i32(a,uint32(b)+76)
Fn33742(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
L= *_i32(a,uint32(b)+28)
if 0<L{goto p
}
q:aI=int32(*_u8(a,uint32(b)+40))
if aI!=0{goto r
}
s:S= *_i32(a,uint32(b)+88)
if S<=0{goto t
}
p=0
T=S
u:aL= *_i32(a,uint32(b)+92)
q= *_i32(a,uint32(aL+p))
aM= *_i32(a,uint32(q)+8)
aN= *_i32(a,uint32(z)+8)
*_i32(a,uint32(q)+8)=aM*aN
aO=Fn32463(m,l0,q,l3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
U= *_i32(a,uint32(l3))
if 0<U{W=1
goto v
}
V=T-1
if V!=0{p=p+4
T=V
goto u
}
W=h
v:X=0
Y= *_i32(a,uint32(b)+88)
if X<Y{goto w
}
x:ae=base.B2i32(X<U)
t=W
y:aT=int32(*_u8(a,uint32(b)+100))
if aT!=0{goto z
}
A:if ae==0{goto B
}
if t&1!=0{goto b
}
aW= *_i32(a,uint32(l0)+52)
Fn33742(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ag= *_i32(a,uint32(l0)+4)
if 0<ag{goto C
}
D:a1=int32(*_u8(a,uint32(l0)+16))
if a1==0{goto b
}
a2= *_i32(a,uint32(l0)+8)
Fn34280(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
b:m.G0=b+144
return
e: *_i32(a,uint32(d)+4)=0
goto f
g:at= *_i32(a,uint32(A)+4)
au= *_i32(a,uint32(A))
av= *_i32(a,uint32(l2)+4)
k=av
C=B
E:D= *_i32(a,uint32(k))
E= *_i32(a,uint32(D)+4)
if E!=0{goto F
}
F=9844351
G:aw=Fn38000(m,F,au,at)
a=m.M
if aw==0{l=D
goto i
}
G=C-1
if G!=0{k=k+4
C=G
goto E
}
goto h
F:F=E
goto G
j: *_i32(a,uint32(l3))=5
goto b
k:f=H
goto l
m: *_i32(a,uint32(e)+4)=0
goto n
a:return
o: *_i32(a,uint32(b)+92)=x
K=J<<2
if K==0{goto c
}
base.MemoryCopy(m,x,g,K)
goto c
p:N=0
n=N
O=N
P=L
H:aF= *_i32(a,uint32(b)+32)
Q= *_i32(a,uint32(aF+n))
if Q!=0{goto I
}
o=P
J:R=O+1
if R<o{n=n+4
O=R
P=o
goto H
}
goto q
I:Fn33742(m,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+28)
o=aH
goto J
r:aJ= *_i32(a,uint32(b)+32)
Fn34280(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto s
t:ae=0
t=h
goto y
w:Z=0
r=Z
aa=Z
ab=Y
K:aQ= *_i32(a,uint32(b)+92)
ac= *_i32(a,uint32(aQ+r))
if ac!=0{goto L
}
s=ab
M:ad=aa+1
if ad<s{r=r+4
aa=ad
ab=s
goto K
}
goto x
L:Fn33742(m,ac)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+88)
s=aS
goto M
z:aU= *_i32(a,uint32(b)+92)
Fn34280(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto A
B:af=i+1
if af==w{goto b
}
h=t
i=af
goto d
C:ah=0
u=ah
ai=ah
aj=ag
N:aY= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(aY+u))
if ak!=0{goto O
}
v=aj
P:al=ai+1
if al<v{u=u+4
ai=al
aj=v
goto N
}
goto D
O:Fn33742(m,ak)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+4)
v=a0
goto P
}
func Fn34474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,k,Q,v,R,S,T,U,V,l,b,W,w,e,X,x int32
var y,c,i,z,Y,Z,aa,ab,A,n,ac,ad,ae,af,ag,o int32
var B,ah,C,ai,aj,ak,al,D,E,f,am,F,G,H,an,g int32
var d,p,ao,ap,aq,I,q,ar,as,at,au,av,r,J,aw,ax int32
var s,K,ay,az,aA,h,j,t,L,N int32
var u,O int64
_=R
P=m.G0
k=P-16
m.G0=k
*_i32(a,uint32(l0))=25898480
Q= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=Q
v=8
R=Fn35514(m,l0+v,l1+v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u=0
*_i64(a,uint32(l0)+88)=u
*_i64(a,uint32(l0)+80)=u
*_i64(a,uint32(l0)+72)=u
T=int32(*_u8(a,uint32(l1)+96))
*_u8(a,uint32(l0)+96)=uint8(T)
U=int32(*_u8(a,uint32(l1)+97))
*_u8(a,uint32(l0)+97)=uint8(U)
V=int32(*_u8(a,uint32(l1)+98))
*_u8(a,uint32(l0)+98)=uint8(V)
l=0
*_i32(a,uint32(k)+12)=l
b=k+12
W= *_i32(a,uint32(b))
if l<W{h=l
goto b
}
O=0
*_i64(a,uint32(l0)+88)=O
*_i64(a,uint32(l0)+76)=O
w= *_i32(a,uint32(l0)+72)
if w==0{goto e
}
c=w
f:i= *_i32(a,uint32(l1)+80)
if 0<i{goto g
}
h:D= *_i32(a,uint32(l1)+92)
if D<=0{h=1
goto b
}
E= *_i32(a,uint32(l0)+84)
if E==0{goto i
}
g=D
d=E
j:p= *_i32(a,uint32(b))
if g<=0{s=p
goto d
}
if 0<p{s=p
goto d
}
ao= *_i32(a,uint32(l1)+84)
ap= *_i32(a,uint32(d)+4)
if g<=ap{goto k
}
I=g<<3
q=Fn34278(m,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if q==0{goto l
}
as=int32(*_u8(a,uint32(d)+8))
if as!=0{goto m
}
n:av=1
*_u8(a,uint32(d)+8)=uint8(av)
*_i32(a,uint32(d)+4)=g
*_i32(a,uint32(d))=q
r=I
J=q
o:if r!=0{goto p
}
q:ax= *_i32(a,uint32(b))
s=ax
d:K=0
if K<s{h=K
goto b
}
ay= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(l0)+92)=ay
az= *_i32(a,uint32(l0)+84)
aA= *_i32(a,uint32(az))
*_i32(a,uint32(l0)+88)=aA
h=1
b:j=h
c:if j==0{goto r
}
s:m.G0=k+16
return l0
a:return 0
l: *_i32(a,uint32(b))=7
j=0
goto c
t: *_i32(a,uint32(b))=7
j=0
goto c
e:e=Fn34278(m,524)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if e!=0{base.MemoryFill(m,e+8,int32(0),int32(516))
*_i32(a,uint32(e)+4)=32
y=e+12
*_i32(a,uint32(e))=y
*_i32(a,uint32(l0)+76)=y
*_i32(a,uint32(l0)+72)=e
c=e
goto f
}
*_i32(a,uint32(b))=7
x=0
*_i32(a,uint32(l0)+72)=x
j=x
goto c
g:z=0
Y= *_i32(a,uint32(b))
if z<Y{h=z
goto b
}
Z= *_i32(a,uint32(l1)+72)
aa= *_i32(a,uint32(c)+4)
if i<=aa{goto u
}
A=i<<4
n=Fn34278(m,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if n==0{goto t
}
ad=int32(*_u8(a,uint32(c)+8))
if ad!=0{goto v
}
w:ag=1
*_u8(a,uint32(c)+8)=uint8(ag)
*_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c))=n
o=A
B=n
x:if o!=0{goto y
}
z:C=0
ai= *_i32(a,uint32(b))
if C<ai{h=C
goto b
}
aj= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l0)+80)=aj
ak= *_i32(a,uint32(l0)+72)
al= *_i32(a,uint32(ak))
*_i32(a,uint32(l0)+76)=al
goto h
u:ab= *_i32(a,uint32(c))
o=i<<4
B=ab
goto x
v:ae= *_i32(a,uint32(c))
Fn34280(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto w
y:ah= *_i32(a,uint32(Z))
base.MemoryCopy(m,B,ah,o)
goto z
i:f=Fn34278(m,80)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if f!=0{G=8
base.MemoryFill(m,f+G,int32(0),int32(72))
*_i32(a,uint32(f)+4)=G
H=f+16
*_i32(a,uint32(f))=H
*_i32(a,uint32(l0)+88)=H
*_i32(a,uint32(l0)+84)=f
an= *_i32(a,uint32(l1)+92)
g=an
d=f
goto j
}
*_i32(a,uint32(b))=7
F=0
*_i32(a,uint32(l0)+84)=F
j=F
goto c
k:aq= *_i32(a,uint32(d))
r=g<<3
J=aq
goto o
m:at= *_i32(a,uint32(d))
Fn34280(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto n
p:aw= *_i32(a,uint32(ao))
base.MemoryCopy(m,J,aw,r)
goto q
r:t=0
*_i32(a,uint32(l0)+92)=t
*_i32(a,uint32(l0)+80)=t
*_i32(a,uint32(l0)+95)=t
L=int32(*_u16(a,uint32(l0)+12))
if L&1!=0{goto A
}
N=L&30
B: *_u16(a,uint32(l0)+12)=uint16(N)
goto s
A:N=2
goto B
}
func Fn35072(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,f,c,e,g,d,h,n,o,p,q,r,i,s,J,t int32
var u,K,v,j,L,w,x,N,O,y,P,Q,z,A,B,R int32
var S,T,U,V,C,D,k,W,X,l,E,F,Y,G,H,Z int32
var aa,ab,ac,b int32
_=J
I=m.G0
f=I-16
m.G0=f
c= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+12)
if uint32(e)<=uint32(c){goto d
}
g=c+1
*_i32(a,uint32(l0)+8)=g
d=int32(*_u8(a,uint32(c)))
if 31<base.I32_extend8_s(d){b=d
goto a
}
h=d&255
if 25<uint32(h){goto c
}
if int32(1)<<(uint(h)%32)&33564161!=0{b=d
goto a
}
if h!=15{goto e
}
o=c+2
if uint32(e)<uint32(o){goto f
}
*_i32(a,uint32(l0)+8)=o
p=int32(*_i8(a,uint32(g)))
q=p&255
if p<0{goto g
}
r=q-32
h:b=r
a:m.G0=f+16
return b
b:b=65535
goto a
d: *_i32(a,uint32(l1))=1
goto b
f: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l1))=11
goto b
c:if uint32(h)<=32{goto i
}
V= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(V)+8)
D=int32(*_u8(a,uint32(C)+80))
k= *_i32(a,uint32(C+D<<2))
if 16<=uint32(D){goto j
}
ab= *_i32(a,uint32(k)+36)
ac=int32(*_u16(a,uint32(ab+d<<2)))
b=ac
goto a
k: *_i32(a,uint32(l0)+8)=c+2
i=int32(*_u8(a,uint32(c)+1))
*_i32(a,uint32(l0)+8)=n
s=int32(*_u8(a,uint32(c)+2))
J=base.B2i32(i==246)
if i==246{goto l
}
t=i
m:if i==246{goto n
}
u=s
o:b=t&255<<8|u&255
goto a
e:if h!=20{goto c
}
n=c+3
if uint32(n)<=uint32(e){goto k
}
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l1))=11
goto b
g:r=q
goto h
l:t=s
goto m
n:u=0
goto o
i:if uint32(d&255)<=19{goto p
}
q: *_i32(a,uint32(l1))=10
b=0
goto a
r:if 16<=uint32(d&255){goto s
}
z=c+2
if uint32(e)<uint32(z){goto t
}
*_i32(a,uint32(l0)+8)=z
A=int32(*_u8(a,uint32(g)))
B=base.I32_extend8_s(A)
if B<0{goto u
}
*_u8(a,uint32(f)+15)=uint8(B)
*_u8(a,uint32(f)+14)=uint8(d)
T= *_i32(a,uint32(v))
U=Fn35162(m,T,f+14,2)
a=m.M
b=U
goto a
p:K= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(K)+8)
j= *_i32(a,uint32(v+d<<2))
if j!=0{goto r
}
goto q
s:if uint32(e)<uint32(c+3){goto v
}
L=int32(*_i8(a,uint32(g)))
if d==L{goto w
}
y=2
P=Fn35162(m,j,g,y)
a=m.M
Q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=Q+y
b=P
goto a
v: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l1))=11
goto b
w:w=c+2
*_i32(a,uint32(l0)+8)=w
x=1
N=Fn35162(m,j,w,x)
a=m.M
O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=O+x
b=N
goto a
t: *_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l1))=11
goto b
u:R= *_i32(a,uint32(j)+36)
S=int32(*_u16(a,uint32(R+A<<2)))
b=S
goto a
j:W= *_i32(a,uint32(k)+36)
X= *_i32(a,uint32(W+base.I32_extend8_s(d)&255<<2))
l= *_i32(a,uint32(l0)+8)
if int32(uint32(X^-1)>>31)==0{goto x
}
G= *_i32(a,uint32(l0)+12)
if uint32(G)<uint32(l+1){goto y
}
H=1
Z=Fn35162(m,k,l-H,2)
a=m.M
aa= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aa+H
b=Z
goto a
x:E= *_i32(a,uint32(l0)+12)
if!(uint32(E)<uint32(l)){F=1
Y=Fn35162(m,k,l-F,F)
a=m.M
b=Y
goto a
}
*_i32(a,uint32(l0)+8)=E
*_i32(a,uint32(l1))=11
goto b
y: *_i32(a,uint32(l0)+8)=G
*_i32(a,uint32(l1))=11
goto b
}
func Fn35223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var E,F,G,d,r,n,s,h,H,o,I,J,f,K,i,L int32
var N,O,P,Q,j,R,S,T,U,V,p,k,W,X,g,Y int32
var l,e,Z,aa,ab,ac,ad,ae,af,t,ag,ah,b,ai,aj,u int32
var ak,al,v,am,an,w,ao,ap,x,aq,ar,y,as,at,z,au int32
var av,A,aw,ax,B,ay,az,C,aA,aB,D,aC,aD,aE,aF,aG int32
var aH,aI,c int32
var q,aJ,aK,aL int64
E=m.G0
F=m.G4
if E-F<65536{goto j
}
G=m.G0
d=G-32
m.G0=d
if l0!=0{goto k
}
r= -1
l:n=r
s=0
h:h=Fn35226(m,l2,n,l7)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o= *_i32(a,uint32(l7))
if h==0{p=o
goto e
}
if 0<o{p=o
goto e
}
I= *_i32(a,uint32(h))
J= *_i32(a,uint32(I))
f=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,l1,d+4,l7)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if f==0{goto f
}
i=0
L= *_i32(a,uint32(l8))
if i<L{c=i
goto c
}
N=int32(*_u8(a,uint32(f)+2))
if N!=218{goto g
}
O=int32(*_u8(a,uint32(f)+3))
if O!=39{goto g
}
if l5!=0{goto m
}
n:j=Fn35229(m,l8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l8))
if 0<S{c=i
goto c
}
*_i32(a,uint32(j)+4)=f
if j==0{goto f
}
T= *_i32(a,uint32(d)+4)
*_i32(a,uint32(j)+24)=T
c=j
c:m.G0=d+32
return c
j:base.Wasm_trap_unreachable()
for{}
k:r=0
goto l
o:aI= *(*int32)(unsafe.Add(a,_consts[133]))
Fn37808(m,aI)
a=m.M
c=k
goto c
a:return 0
e:if p==7{goto p
}
k=0
if l0==k{c=k
goto c
}
if h!=0{goto q
}
if s!=0{c=k
goto c
}
Fn35368(m,28251384)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[134]))
if X==0{goto r
}
s:ac=Fn35219(m,l7)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l7))
if 0<ae{goto d
}
Fn35368(m,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=Fn35250(m,ac,8805122)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,ah)
a=m.M
if t==0{goto d
}
b= *_i32(a,uint32(t)+4)
if b==0{goto d
}
ai= *_i32(a,uint32(l7))
if 0<ai{goto d
}
Fn35368(m,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[136]))
if u!=0{goto t
}
u:v= *(*int32)(unsafe.Add(a,_consts[137]))
if v!=0{goto v
}
w:w= *(*int32)(unsafe.Add(a,_consts[138]))
if w!=0{goto x
}
y:x= *(*int32)(unsafe.Add(a,_consts[139]))
if x!=0{goto z
}
A:y= *(*int32)(unsafe.Add(a,_consts[140]))
if y!=0{goto B
}
C:z= *(*int32)(unsafe.Add(a,_consts[141]))
if z!=0{goto D
}
E:A= *(*int32)(unsafe.Add(a,_consts[142]))
if A!=0{goto F
}
G:B= *(*int32)(unsafe.Add(a,_consts[143]))
if B!=0{goto H
}
I:C= *(*int32)(unsafe.Add(a,_consts[144]))
if C!=0{goto J
}
K:D= *(*int32)(unsafe.Add(a,_consts[145]))
if D!=0{goto L
}
i:aE= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,aE)
a=m.M
aF= *(*int32)(unsafe.Add(a,_consts[133]))
Fn37808(m,aF)
a=m.M
c=0
goto c
f:V= *_i32(a,uint32(l7))
p=V
goto e
g: *_i32(a,uint32(l7))=3
U= *_i32(a,uint32(l8))
if 0<U{c=i
goto c
}
goto f
m:P=m.T0[l5].(func(*base.Module,int32,int32,int32,int32)int32)(m,l6,l3,l4,f+4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto g
}
goto n
p: *_i32(a,uint32(l8))=7
c=0
goto c
q:n=n+1
goto h
r:g=Fn35226(m,8805122,-1,l7)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=d+4
q=0
*_i64(a,uint32(l)+16)=q
*_i64(a,uint32(l)+8)=q
*_i64(a,uint32(l))=q
*_i32(a,uint32(l)+24)= -1
if g!=0{goto M
}
N: *(*int32)(unsafe.Add(a,_consts[134]))=1
goto s
M:e=d+4
Z=int32(*_u8(a,uint32(e)+12))
aJ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(e)+8)=aJ
aK= *_i64(a,uint32(g))
*_i64(a,uint32(e))=aK
aL= *_i64(a,uint32(g)+16)
*_i64(a,uint32(e)+16)=aL
aa= *_i32(a,uint32(g)+24)
*_i32(a,uint32(e)+24)=aa
*_u8(a,uint32(e)+12)=uint8(Z)
*_i64(a,uint32(d)+20)=0
Fn35217(m,d+4,l7)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto N
d:goto o
b:aG= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,aG)
a=m.M
aH= *(*int32)(unsafe.Add(a,_consts[133]))
Fn37808(m,aH)
a=m.M
s=1
goto h
t:ak= *_i32(a,uint32(u)+4)
al= *_i32(a,uint32(b)+4)
if ak==al{goto b
}
goto u
v:am= *_i32(a,uint32(v)+4)
an= *_i32(a,uint32(b)+4)
if am==an{goto b
}
goto w
x:ao= *_i32(a,uint32(w)+4)
ap= *_i32(a,uint32(b)+4)
if ao==ap{goto b
}
goto y
z:aq= *_i32(a,uint32(x)+4)
ar= *_i32(a,uint32(b)+4)
if aq==ar{goto b
}
goto A
B:as= *_i32(a,uint32(y)+4)
at= *_i32(a,uint32(b)+4)
if as==at{goto b
}
goto C
D:au= *_i32(a,uint32(z)+4)
av= *_i32(a,uint32(b)+4)
if au==av{goto b
}
goto E
F:aw= *_i32(a,uint32(A)+4)
ax= *_i32(a,uint32(b)+4)
if aw==ax{goto b
}
goto G
H:ay= *_i32(a,uint32(B)+4)
az= *_i32(a,uint32(b)+4)
if ay==az{goto b
}
goto I
J:aA= *_i32(a,uint32(C)+4)
aB= *_i32(a,uint32(b)+4)
if aA==aB{goto b
}
goto K
L:aC= *_i32(a,uint32(D)+4)
aD= *_i32(a,uint32(b)+4)
if aC==aD{goto b
}
goto i
goto i
}
func Fn35397(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,y,k,c,z,af,h,f,r,l,A,ag,B,s,d,C int32
var ah,D,E,ai,F,aj,G,ak,H,t,n,I,al,J,K,u int32
var i,am,L,an,N,ao,O,ap,P,v,o,Q,p,w,j,aq int32
var R,ar,S,as,T,at,U,g,V,W,e,X,au,Y,Z,av int32
var aa,aw,ab,ax,x,ac,q,ad,ay,ae int32
b=l1&63
y=1
k=l1>>6
c=y<<(uint(k)%32)
if l2==l1+y{goto b
}
h=l2&63
f=l2>>6
if f==k{goto c
}
if b!=0{goto d
}
v=k
e:if v<f{goto f
}
g:if h==0{goto a
}
if f==32{goto h
}
g=int32(1)<<(uint(f)%32)
i:V=l2&3
W=0
if 4<=uint32(h){goto j
}
ac=W
k:q=l0+ac<<2
ad=V
l:ay= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ay|g
ae=ad-1
if ae!=0{q=q+4
ad=ae
goto l
}
a:return
b:z=l0+b<<2
af= *_i32(a,uint32(z))
*_i32(a,uint32(z))=int32(int64(af)|int64(c))
return
c:if uint32(h)<=uint32(b){goto a
}
r=(l2-l1)&3
if r!=0{goto m
}
s=b
n:if 4294967292<uint32(b-h){goto a
}
d=l0+s<<2
C=h-s
o:ah= *_i32(a,uint32(d))
*_i32(a,uint32(d))=int32(int64(ah)|int64(c))
D=4
E=d+D
ai= *_i32(a,uint32(E))
*_i32(a,uint32(E))=int32(int64(ai)|int64(c))
F=d+8
aj= *_i32(a,uint32(F))
*_i32(a,uint32(F))=int32(int64(aj)|int64(c))
G=d+12
ak= *_i32(a,uint32(G))
*_i32(a,uint32(G))=int32(int64(ak)|int64(c))
H=C-D
if H!=0{d=d+16
C=H
goto o
}
goto a
m:l=l0+b<<2
A=r
p:ag= *_i32(a,uint32(l))
*_i32(a,uint32(l))=int32(int64(ag)|int64(c))
B=A-1
if B!=0{l=l+4
A=B
goto p
}
s=b+r
goto n
d:t=(0-l1)&3
if t!=0{goto q
}
K=b
r:if 3<=uint32(b^63){goto s
}
t:v=k+1
goto e
q:n=l0+b<<2
I=t
u:al= *_i32(a,uint32(n))
*_i32(a,uint32(n))=int32(int64(al)|int64(c))
J=I-1
if J!=0{n=n+4
I=J
goto u
}
K=b+t
goto r
s:u=K<<2
v:i=l0+u
am= *_i32(a,uint32(i))
*_i32(a,uint32(i))=int32(int64(am)|int64(c))
L=i+4
an= *_i32(a,uint32(L))
*_i32(a,uint32(L))=int32(int64(an)|int64(c))
N=i+8
ao= *_i32(a,uint32(N))
*_i32(a,uint32(N))=int32(int64(ao)|int64(c))
O=i+12
ap= *_i32(a,uint32(O))
*_i32(a,uint32(O))=int32(int64(ap)|int64(c))
P=u+16
if P!=256{u=P
goto v
}
goto t
f:o= -1
if 32<=f{goto w
}
Q=int32(int64(o<<(uint(f)%32))^int64(o))
x:p=o<<(uint(v)%32)&Q
w=0
y:j=l0+w
aq= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aq|p
R=j+4
ar= *_i32(a,uint32(R))
*_i32(a,uint32(R))=ar|p
S=j+8
as= *_i32(a,uint32(S))
*_i32(a,uint32(S))=as|p
T=j+12
at= *_i32(a,uint32(T))
*_i32(a,uint32(T))=at|p
U=w+16
if U!=256{w=U
goto y
}
goto g
w:Q=o
goto x
h:g= -2147483648
goto i
j:e=l0
X=W
z:au= *_i32(a,uint32(e))
*_i32(a,uint32(e))=au|g
Y=4
Z=e+Y
av= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=av|g
aa=e+8
aw= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aw|g
ab=e+12
ax= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=ax|g
x=X+Y
if l2&60!=x{e=e+16
X=x
goto z
}
if V==0{goto a
}
ac=x
goto k
}
func Fn35474(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,W,c,X,Y,D,E,j,Z,b,aa,ab,ac,ad,ae,F int32
var af,d,ag,ah,r,s,k,G,t,ai,aj,ak,al,am,an,l int32
var H,I,ao,J,ap,aq,ar,as,at,K,au,av,u,e,v,aw int32
var L,ax,ay,N,w,n,az,aA,O,aB,P,x,f,o,aC,aD int32
var Q,aE,aF,p,q,R,aG,aH,aI,aJ,y,z,S,T,aK,aL int32
var aM,g,h,U,V,aN,A,B int32
var C int64
_,_,_,_,_=ah,au,aE,aG,aI
i=0
W=m.G0
c=W-32
m.G0=c
X= *_i32(a,uint32(l1))
if i<X{A=i
B=c
goto d
}
if 76<=uint32(l0){goto i
}
Fn35368(m,28252796)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
D=l0<<2
E= *_i32(a,uint32(D)+uint32(_consts[146]))
if E==0{goto j
}
U=E
V=c
k:aN= *(*int32)(unsafe.Add(a,_consts[147]))
Fn37808(m,aN)
a=m.M
A=U
B=V
d:m.G0=B+32
return A
i: *_i32(a,uint32(l1))=1
A=i
B=c
goto d
a:return 0
j:j=0
Z= *_i32(a,uint32(l1))
if j<Z{g=j
h=c
goto b
}
b=Fn34278(m,152)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if b==0{goto l
}
C=0
*_i64(a,uint32(b)+24)=C
ab=0
*_u8(a,uint32(b)+20)=uint8(ab)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=C
*_i64(a,uint32(b)+40)=C
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
if 6<uint32(l0-65){goto m
}
ac=Fn35465(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1))
if 0<ae{goto n
}
*_i64(a,uint32(c)+24)=0
*_i32(a,uint32(c)+20)=22903
*_i32(a,uint32(c)+16)=22904
*_i32(a,uint32(c)+12)=22905
*_i32(a,uint32(c)+8)=b
F=c+8
af=m.G0
d=af-112
m.G0=d
if uint32(l0-72)<4294967289{goto c
}
ag= *_i32(a,uint32(l1))
if 0<ag{goto c
}
ah=base.B2i32(l0==71)
if l0==71{goto o
}
r=l0
p:if l0==71{goto q
}
s=l0
r:if uint32(s)<uint32(r){goto c
}
k=r
s:G= *_i32(a,uint32(ac-252+k<<2))
if G!=0{goto t
}
u:if k!=s{k=k+1
goto s
}
c:m.G0=d+112
K=l0-65
switch K{case 0,6:u=b
goto v
default:}
au=Fn35455(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u=0
v:switch K{case 0,6:e=u
goto e
default:y=b
z=u
}
w:if z==0{g=y
h=c
goto b
}
S=z
T=y
x:aK=Fn35414(m,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn33742(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=T
h=c
b: *_i32(a,uint32(D)+uint32(_consts[146]))=g
U=g
V=h
goto k
l: *_i32(a,uint32(l1))=7
g=j
h=c
goto b
e:v=Fn35468(m,l0,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
L=0
ax= *_i32(a,uint32(l1))
if L<ax{y=L
z=e
goto w
}
ay= *_i32(a,uint32(v)+16)
N=base.I32_div_s(ay,int32(2))
if N<=0{goto f
}
w= -1
n=i
y:az= *_i32(a,uint32(v)+8)
aA= *_i32(a,uint32(az+n<<3+4))
O=aA-1
aB= *_i32(a,uint32(v)+8)
P= *_i32(a,uint32(aB+n<<3))
if P<=O{goto z
}
q=w
A:R=n+1
if R!=N{w=q
n=R
goto y
}
if q<0{goto f
}
aG=Fn35404(m,e,q,1114111)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:aI=Fn35455(m,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=e
h=c
goto b
m:e=b
goto e
n:S=b
T=j
goto x
o:r=65
goto p
q:s=70
goto r
t: *_i32(a,uint32(d)+8)=G
t=Fn34966(m,d+12,d+8,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+4)=aj
ak=Fn34968(m,t,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto g
}
B:Fn34967(m,t)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto u
g:am= *_i32(a,uint32(F))
an= *_i32(a,uint32(d)+52)
l=int32(*_i16(a,uint32(d)+40))
if l&2!=0{goto C
}
H=an
D:if l&17!=0{goto E
}
I=H
F:ao= *_i32(a,uint32(d)+44)
if l<0{goto G
}
J=l>>5
H:ap= *_i32(a,uint32(F)+12)
m.T0[ap].(func(*base.Module,int32,int32,int32))(m,am,I,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn34968(m,t,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto g
}
goto B
C:H=d+42
goto D
E:I=0
goto F
G:J=ao
goto H
z:x=P-1
f=w
I:o=x+1
aC=Fn35583(m,o,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto J
}
if f<0{p=f
goto h
}
aE=Fn35404(m,e,f,x)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
p= -1
h:if o!=O{x=o
f=p
goto I
}
q=p
goto A
J:if f<0{goto K
}
Q=f
L:p=Q
goto h
K:Q=o
goto L
}
func Fn35916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var B,g,C,D,E,F,p,G,e,H,b,c,I,f,q,r int32
var s,J,j,K,L,t,N,O,P,Q,u,R,S,T,U,k int32
var v,w,h,l,x,V,y,n,z,i,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,d,ah,A,ai,aj,o,ak,al int32
var am,an int64
B=m.G0
g=B-16
m.G0=g
C=int32(*(*uint8)(unsafe.Add(a,_consts[148])))
if C&1!=0{goto g
}
h:if l0!=0{goto i
}
Fn37790(m,9260851,9129602,95,8833314)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn36001(m,1,9724808,0)
a=m.M
D=m.ExcPending
if D==0{goto h
}
a:return 0
j:Fn37790(m,9560263,9129602,96,8833314)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:E= *_i32(a,uint32(l0))
F=int32(*_u16(a,uint32(E)+48))
if F!=2{goto j
}
p=Fn35922(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if p!=0{o=p
goto d
}
e=0
H=m.G0
b=H-1104
m.G0=b
c=Fn35964(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{d=e
goto b
}
f= *_i32(a,uint32(l0))
if l1==0{goto k
}
s=l1
l:J= *_i32(a,uint32(f)+8)
j=J+1
*_i32(a,uint32(g+12))=j
*_i32(a,uint32(f)+8)=j
K= *_i32(a,uint32(f)+60)
if l7<0{goto m
}
t=l7
n:N= *_i32(a,uint32(f)+64)
*_i32(a,uint32(b+76))=l5
*_i32(a,uint32(b+72))=N
*_i32(a,uint32(b+68))=t
*_i32(a,uint32(b- -64))=K
*_i32(a,uint32(b)+60)=l2
*_i32(a,uint32(b)+56)=s
*_i32(a,uint32(b)+52)=99
*_i32(a,uint32(b)+48)=j
O=Fn36067(m,c,9138824,b+48)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto o
}
if l3!=0{goto p
}
u=9546443
q:R=Fn35938(m,c,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto r
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[148])))
if U&4==0{goto e
}
if l4==0{goto s
}
k=b+80
v= *_i32(a,uint32(l4))
if v==0{i=k
goto c
}
w=v
h=1024
l=l4+4
t: *_i32(a,uint32(b)+32)=w
x=Fn37958(m,b-h+1104,h,8634875,b+32)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if x<0{goto u
}
y=x
v:n=h-y
z= *_i32(a,uint32(l))
if z==0{goto w
}
if 0<n{w=z
h=n
l=l+4
goto t
}
w:if 0<n{i=k
goto c
}
am= *(*int64)(unsafe.Add(a,_consts[149]))
*_i64(a,uint32(b)+1096)=am
an= *(*int64)(unsafe.Add(a,_consts[150]))
*_i64(a,uint32(b)+1089)=an
i=k
c:W=int32(*(*uint8)(unsafe.Add(a,_consts[148])))
if W&4==0{goto e
}
*_i32(a,uint32(b)+16)=i
Fn36001(m,4,9733598,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e: *_i32(a,uint32(b))=l4
Y=Fn36067(m,c,8390404,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto x
}
ab=Fn35917(m,l0,l6,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto y
}
ae=Fn36067(m,c,8390571,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto z
}
*_i32(a,uint32(l0)+4)= -3
Fn36070(m,c,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=e
b:m.G0=b+1104
if d==0{goto f
}
ah= *_i32(a,uint32(g)+12)
A=Fn35965(m,l0,d,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l8))=A
if A<0{goto f
}
o=0
d:m.G0=g+16
return o
k:q= *_i32(a,uint32(f)+112)
if q!=0{goto A
}
r=9844351
B:s=r
goto l
A:r=q
goto B
m:L= *_i32(a,uint32(f)+68)
t=L
goto n
o: *_i32(a,uint32(l0)+4)= -3
Fn36070(m,c,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=e
goto b
p:u=l3
goto q
r: *_i32(a,uint32(l0)+4)= -7
Fn36070(m,c,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=e
goto b
s:i=9511337
goto c
u:y=1024
goto v
x: *_i32(a,uint32(l0)+4)= -3
Fn36070(m,c,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=e
goto b
y:Fn36070(m,c,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=e
goto b
z:d=c
goto b
f:aj= *_i32(a,uint32(l0)+4)
o=aj
goto d
}
func Fn35951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,x,c,b,S,g,y,T,U,z,j,A,k,d,l,B int32
var h,n,o,C,p,V,D,q,E,W,X,Y,Z,F,G,H int32
var aa,ab,r,s,t,I,i,u,J,K,ac,ad,L,ae,af,v int32
var N,O,P,Q,e,f,ag,R,ah,ai,aj,ak int32
w=0
if l0!=0{goto f
}
Fn37790(m,9260736,9126149,2135,8636263)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260736,9126149,2001,8652327)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9260621,9126149,2137,8636263)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:Fn37790(m,9260458,9126149,2136,8636263)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:if l1==0{goto i
}
if l3==0{goto h
}
x= *_i32(a,uint32(l0))
if x!=0{goto j
}
R=w
k: *_i32(a,uint32(l3))=R
return 0
j:c=0
b=w
l:S= *_i32(a,uint32(l0)+4)
g=int32(*_u8(a,uint32(S+c)))
if g==0{goto m
}
z=base.I32_extend8_s(g)
if 0<=z{goto n
}
j=int32(*_u8(a,uint32(g&127)+uint32(_consts[151])))
A=base.B2i32(1<uint32(j))
k=base.I32_extend8_s(j)
if l2&256!=0{d=k
l=A
goto d
}
if 1<uint32(j){h=k
goto c
}
d=k
l=A
d:switch g-34{case 0,9,10,25,26,27,28,58:h=d
goto c
default:}
if b!=0{goto e
}
B=g-9
if 26<uint32(B){goto e
}
if int32(1)<<(uint(B)%32)&75497491!=0{h=d
goto c
}
e:if c!=x-1{goto o
}
switch g-9{case 0,1,4,23,25,34,35,50,51,83:h=d
goto c
default:}
o:if l!=0{goto p
}
*_u8(a,uint32(l1+b))=uint8(z)
Q=1
e=c+Q
f=b+Q
a:ag= *_i32(a,uint32(l0))
if uint32(e)<uint32(ag){c=e
b=f
goto l
}
R=f
goto k
m:y=l1+b
T=12380
*_u16(a,uint32(y))=uint16(T)
U=48
*_u8(a,uint32(y+2))=uint8(U)
e=c+1
f=b+3
goto a
c:if h==0{e=c
f=b
goto a
}
n=c
o=b
C=h
q:p=l1+o
V=92
*_u8(a,uint32(p))=uint8(V)
D= *_i32(a,uint32(l0)+4)
if D==0{goto g
}
q=1
E=n+D
W=int32(*_u8(a,uint32(E)))
X=int32(*_u8(a,uint32(int32(uint32(W)>>4))+uint32(_consts[152])))
*_u8(a,uint32(p+q))=uint8(X)
Y=int32(*_u8(a,uint32(E)))
Z=int32(*_u8(a,uint32(Y&15)+uint32(_consts[152])))
*_u8(a,uint32(p+2))=uint8(Z)
F=o+3
G=n+q
H=C-q
if H!=0{n=G
o=F
C=H
goto q
}
e=G
f=F
goto a
n:d=1
l=0
goto d
p:if d==0{e=c
f=b
goto a
}
if d&1!=0{goto r
}
s=c
t=b
I=d
s:if d==1{e=s
f=t
goto a
}
i=s
u=t
J=I
t:K=l1+u
ac= *_i32(a,uint32(l0)+4)
ad=int32(*_u8(a,uint32(ac+i)))
*_u8(a,uint32(K))=uint8(ad)
L=1
ae= *_i32(a,uint32(l0)+4)
af=int32(*_u8(a,uint32(ae+i+L)))
*_u8(a,uint32(K+L))=uint8(af)
v=2
N=u+v
O=i+v
P=J-v
if P!=0{i=O
u=N
J=P
goto t
}
e=O
f=N
goto a
r:aa= *_i32(a,uint32(l0)+4)
ab=int32(*_u8(a,uint32(aa+c)))
*_u8(a,uint32(l1+b))=uint8(ab)
r=1
s=c+r
t=b+r
I=d-r
goto s
b:return 0
}
func Fn37051(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var aU,cY,cZ,aV,c0,aW,c1,c2,c3,cp,c4,c5,c6,eD,eE,eF int64
var eG,cq,c7,eH,eI,eJ,eK,cr,aX,c8,c9,da,cs,db,dc,dd int64
var de,df,ct,dg,dh,di int64
var eL,b,dj,bz,bA,bB,eM,eN,eO,eP,dk,cu,cv,eQ,dl,g int32
var bC,cw,dm,dn,aY,aZ,a0,a1,a2,a3,a4,e,eR,eS,c,do int32
var eT,aH,h,i,j,bD,cx,dp,eU,af,ag,k,l,n,cy,a5 int32
var G,eV,dq,eW,dr,ah,H,eX,ds,eY,dt,ai,I,eZ,du,e0 int32
var dv,aj,J,e1,dw,e2,dx,K,ak,e3,dy,e4,dz,L,al,e5 int32
var dA,e6,dB,N,am,e7,dC,e8,dD,O,an,e9,dE,fa,dF,P int32
var ao,fb,cz,fc,dG,Q,ap,fd,cA,fe,dH,R,aq,ff,cB,fg int32
var dI,S,ar,fh,cC,fi,dJ,as,aI,fj,cD,fk,dK,aN,aR,fl int32
var cE,fm,dL,a6,a7,fn,cF,fo,dM,dN,fp,dO,bE,o,p,q int32
var bF,r,s,t,aJ,bG,aO,bH,a8,bI,bJ,a9,bK,bL,ba,bM int32
var bN,bb,bO,bP,bc,bQ,bR,bd,be,bS,cG,bf,fq,bT,fr,bU int32
var fs,bV,ft,bW,fu,fv,dP,fw,fx,dQ,fy,fz,dR,fA,fB,dS int32
var fC,fD,dT,fE,fF,dU,fG,fH,dV,fI,fJ,dW,cH,bX,cI,dX int32
var dY,bg,bh,bi,bj,bk,bl,bm,f,fK,fL,d,dZ,fM,aK,u int32
var v,w,bY,cJ,d0,fN,at,au,x,y,z,cK,bn,T,fO,d1 int32
var fP,d2,av,U,fQ,d3,fR,d4,aw,V,fS,d5,fT,d6,ax,W int32
var fU,d7,fV,d8,X,ay,fW,d9,fX,ea,Y,az,fY,eb,fZ,ec int32
var Z,aA,f0,ed,f1,ee,aa,aB,f2,ef,f3,eg,ab,aC,f4,cL int32
var f5,eh,ac,aD,f6,cM,f7,ei,ad,aE,f8,cN,f9,ej,ae,aF int32
var ga,cO,gb,ek,aG,aL,gc,cP,gd,el,aP,aS,ge,cQ,gf,em int32
var bo,bp,gg,cR,gh,en,eo,gi,ep,bZ,A,B,C,b0,D,E int32
var F,aM,b1,aQ,b2,bq,b3,b4,br,b5,b6,bs,b7,b8,bt,b9 int32
var ca,bu,cb,cc,bv,bw,cd,cS,bx,gj,ce,gk,cf,gl,cg,gm int32
var ch,gn,gp,eq,gq,gr,er,gs,gt,es,gu,gv,et,gw,gx,eu int32
var gy,gz,ev,gA,gB,ew,gC,gD,ex,cT,ci,cj,ck,gE,gF,gG int32
var gH,ey,cU,cV,gI,ez,gJ,by,aT,gK,cl,gL,gM,gN,eA,cm int32
var cn,co,gO,gP,gQ,gR,eB,cW,cX,gS,eC int32
aU=0
eL=m.G0
b=eL-288
m.G0=b
if l2==aU{goto a
}
dj=l0+32
cY= *_i64(a,uint32(dj))
cZ=3
*_i64(a,uint32(dj))=cY+l2<<(uint(cZ)%64)
aV=int64(uint64(cY)>>(uint(cZ)%64))
c0=aV&63
aW=64-c0
if uint64(aW)<=uint64(l2){goto c
}
de=l2&3
if 4<=uint64(l2){goto d
}
dg=aU
e:eB=base.I32_wrap_i64(dg)
cW=base.I32_wrap_i64(aV)&63+eB+l0+40
cX=l1+eB
dh=de
f:gS=int32(*_u8(a,uint32(cX)))
*_u8(a,uint32(cW))=uint8(gS)
eC=1
di=dh-1
if di!=0{cW=cW+eC
cX=cX+eC
dh=di
goto f
}
a:m.G0=b+288
return
c:c1=3
c2=aW&c1
if uint64(c1)<=uint64(c0^63){goto g
}
c4=aU
h:dk=base.I32_wrap_i64(c4)
cu=base.I32_wrap_i64(aV)&63+dk+l0+40
cv=l1+dk
c5=c2
i:eQ=int32(*_u8(a,uint32(cv)))
*_u8(a,uint32(cu))=uint8(eQ)
dl=1
c6=c5-1
if c6!=0{cu=cu+dl
cv=cv+dl
c5=c6
goto i
}
j:g=b+256
bC=0
k:cw= *_i32(a,uint32(l0+40+bC))
dm=8
*_i32(a,uint32(b+bC))=int32(uint32((cw^base.I32_rotr(cw,int32(16)))&-16711936)>>(uint(dm)%32))^base.I32_rotr(cw,dm)
dn=bC+4
if dn!=64{bC=dn
goto k
}
eD= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(g)+24)=eD
eE= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(g)+16)=eE
eF= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(g)+8)=eF
eG= *_i64(a,uint32(l0))
*_i64(a,uint32(g))=eG
aY=b+276
aZ=b+280
a0=b+272
a1=b+284
a2=b+268
a3=b+260
a4=b+264
e= -192
l:eR= *_i32(a,uint32(a1))
eS= *_i32(a,uint32(e)+uint32(_consts[153]))
c=b+e
do=c+192
eT= *_i32(a,uint32(do))
aH= *_i32(a,uint32(a0))
h=26
i=21
j=7
bD= *_i32(a,uint32(aY))
cx= *_i32(a,uint32(aZ))
dp=eR+(eS+(eT+(base.I32_rotl(aH,h)^base.I32_rotl(aH,i)^base.I32_rotl(aH,j)))+(aH&(bD^cx)^cx))
eU= *_i32(a,uint32(a2))
af=dp+eU
*_i32(a,uint32(a2))=af
ag= *_i32(a,uint32(g))
k=30
l=19
n=10
cy= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(a3))
G=base.I32_rotl(ag,k)^base.I32_rotl(ag,l)^base.I32_rotl(ag,n)+dp+((cy|a5)&ag|cy&a5)
*_i32(a,uint32(a1))=G
eV= *_i32(a,uint32(e)+uint32(_consts[154]))
dq=c+196
eW= *_i32(a,uint32(dq))
dr=eV+(eW+(cx+(bD^af&(bD^aH))+(base.I32_rotl(af,h)^base.I32_rotl(af,i)^base.I32_rotl(af,j))))
ah=cy+dr
*_i32(a,uint32(a4))=ah
H=G&(ag|a5)|ag&a5+dr+(base.I32_rotl(G,k)^base.I32_rotl(G,l)^base.I32_rotl(G,n))
*_i32(a,uint32(aZ))=H
eX= *_i32(a,uint32(e)+uint32(_consts[155]))
ds=c+200
eY= *_i32(a,uint32(ds))
dt=eX+(bD+eY)+(aH^ah&(aH^af))+(base.I32_rotl(ah,h)^base.I32_rotl(ah,i)^base.I32_rotl(ah,j))
ai=a5+dt
*_i32(a,uint32(a3))=ai
I=H&(G|ag)|G&ag+(base.I32_rotl(H,k)^base.I32_rotl(H,l)^base.I32_rotl(H,n))+dt
*_i32(a,uint32(aY))=I
eZ= *_i32(a,uint32(e)+uint32(_consts[156]))
du=c+204
e0= *_i32(a,uint32(du))
dv=eZ+(aH+e0)+(ai&(ah^af)^af)+(base.I32_rotl(ai,h)^base.I32_rotl(ai,i)^base.I32_rotl(ai,j))
aj=ag+dv
*_i32(a,uint32(g))=aj
J=I&(G|H)|G&H+(base.I32_rotl(I,k)^base.I32_rotl(I,l)^base.I32_rotl(I,n))+dv
*_i32(a,uint32(a0))=J
e1= *_i32(a,uint32(e)+uint32(_consts[157]))
dw=c+208
e2= *_i32(a,uint32(dw))
dx=e1+(e2+af)+(aj&(ah^ai)^ah)+(base.I32_rotl(aj,h)^base.I32_rotl(aj,i)^base.I32_rotl(aj,j))
K=dx+(J&(I|H)|I&H+(base.I32_rotl(J,k)^base.I32_rotl(J,l)^base.I32_rotl(J,n)))
*_i32(a,uint32(a2))=K
ak=G+dx
*_i32(a,uint32(a1))=ak
e3= *_i32(a,uint32(e)+uint32(_consts[158]))
dy=c+212
e4= *_i32(a,uint32(dy))
dz=e3+(e4+ah)+(ak&(aj^ai)^ai)+(base.I32_rotl(ak,h)^base.I32_rotl(ak,i)^base.I32_rotl(ak,j))
L=dz+(K&(I|J)|I&J+(base.I32_rotl(K,k)^base.I32_rotl(K,l)^base.I32_rotl(K,n)))
*_i32(a,uint32(a4))=L
al=dz+H
*_i32(a,uint32(aZ))=al
e5= *_i32(a,uint32(e)+uint32(_consts[159]))
dA=c+216
e6= *_i32(a,uint32(dA))
dB=e5+(e6+ai)+(al&(aj^ak)^aj)+(base.I32_rotl(al,h)^base.I32_rotl(al,i)^base.I32_rotl(al,j))
N=dB+(L&(J|K)|J&K+(base.I32_rotl(L,k)^base.I32_rotl(L,l)^base.I32_rotl(L,n)))
*_i32(a,uint32(a3))=N
am=I+dB
*_i32(a,uint32(aY))=am
e7= *_i32(a,uint32(e)+uint32(_consts[160]))
dC=c+220
e8= *_i32(a,uint32(dC))
dD=e7+(e8+aj)+(am&(al^ak)^ak)+(base.I32_rotl(am,h)^base.I32_rotl(am,i)^base.I32_rotl(am,j))
O=dD+(N&(L|K)|L&K+(base.I32_rotl(N,k)^base.I32_rotl(N,l)^base.I32_rotl(N,n)))
*_i32(a,uint32(g))=O
an=J+dD
*_i32(a,uint32(a0))=an
e9= *_i32(a,uint32(e)+uint32(_consts[161]))
dE=c+224
fa= *_i32(a,uint32(dE))
dF=e9+(fa+ak)+(an&(al^am)^al)+(base.I32_rotl(an,h)^base.I32_rotl(an,i)^base.I32_rotl(an,j))
P=dF+(O&(L|N)|L&N+(base.I32_rotl(O,k)^base.I32_rotl(O,l)^base.I32_rotl(O,n)))
*_i32(a,uint32(a1))=P
ao=K+dF
*_i32(a,uint32(a2))=ao
fb= *_i32(a,uint32(e)+uint32(_consts[162]))
cz=c+228
fc= *_i32(a,uint32(cz))
dG=fb+(fc+al)+(ao&(an^am)^am)+(base.I32_rotl(ao,h)^base.I32_rotl(ao,i)^base.I32_rotl(ao,j))
Q=dG+(P&(O|N)|O&N+(base.I32_rotl(P,k)^base.I32_rotl(P,l)^base.I32_rotl(P,n)))
*_i32(a,uint32(aZ))=Q
ap=L+dG
*_i32(a,uint32(a4))=ap
fd= *_i32(a,uint32(e)+uint32(_consts[163]))
cA=c+232
fe= *_i32(a,uint32(cA))
dH=fd+(am+fe)+(ap&(an^ao)^an)+(base.I32_rotl(ap,h)^base.I32_rotl(ap,i)^base.I32_rotl(ap,j))
R=dH+(Q&(O|P)|O&P+(base.I32_rotl(Q,k)^base.I32_rotl(Q,l)^base.I32_rotl(Q,n)))
*_i32(a,uint32(aY))=R
aq=N+dH
*_i32(a,uint32(a3))=aq
ff= *_i32(a,uint32(e)+uint32(_consts[164]))
cB=c+236
fg= *_i32(a,uint32(cB))
dI=ff+fg+an+(aq&(ap^ao)^ao)+(base.I32_rotl(aq,h)^base.I32_rotl(aq,i)^base.I32_rotl(aq,j))
S=dI+(R&(P|Q)|P&Q+(base.I32_rotl(R,k)^base.I32_rotl(R,l)^base.I32_rotl(R,n)))
*_i32(a,uint32(a0))=S
ar=O+dI
*_i32(a,uint32(g))=ar
fh= *_i32(a,uint32(e)+uint32(_consts[165]))
cC=c+240
fi= *_i32(a,uint32(cC))
dJ=fh+fi+ao+(ar&(ap^aq)^ap)+(base.I32_rotl(ar,h)^base.I32_rotl(ar,i)^base.I32_rotl(ar,j))
as=dJ+(S&(R|Q)|R&Q+(base.I32_rotl(S,k)^base.I32_rotl(S,l)^base.I32_rotl(S,n)))
*_i32(a,uint32(a2))=as
aI=P+dJ
*_i32(a,uint32(a1))=aI
fj= *_i32(a,uint32(e)+uint32(_consts[166]))
cD=c+244
fk= *_i32(a,uint32(cD))
dK=fj+fk+ap+(aI&(ar^aq)^aq)+(base.I32_rotl(aI,h)^base.I32_rotl(aI,i)^base.I32_rotl(aI,j))
aN=dK+(as&(R|S)|R&S+(base.I32_rotl(as,k)^base.I32_rotl(as,l)^base.I32_rotl(as,n)))
*_i32(a,uint32(a4))=aN
aR=Q+dK
*_i32(a,uint32(aZ))=aR
fl= *_i32(a,uint32(e)+uint32(_consts[167]))
cE=c+248
fm= *_i32(a,uint32(cE))
dL=fl+fm+aq+(aR&(ar^aI)^ar)+(base.I32_rotl(aR,h)^base.I32_rotl(aR,i)^base.I32_rotl(aR,j))
a6=dL+(aN&(as|S)|as&S+(base.I32_rotl(aN,k)^base.I32_rotl(aN,l)^base.I32_rotl(aN,n)))
*_i32(a,uint32(a3))=a6
a7=R+dL
*_i32(a,uint32(aY))=a7
fn= *_i32(a,uint32(e)+uint32(_consts[168]))
cF=c+252
fo= *_i32(a,uint32(cF))
dM=fn+fo+ar+(a7&(aI^aR)^aI)+(base.I32_rotl(a7,h)^base.I32_rotl(a7,i)^base.I32_rotl(a7,j))
dN=dM+(a6&(aN|as)|aN&as+(base.I32_rotl(a6,k)^base.I32_rotl(a6,l)^base.I32_rotl(a6,n)))
*_i32(a,uint32(g))=dN
*_i32(a,uint32(a0))=S+dM
if e!=0{goto m
}
fv= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=fv+dN
dP=l0+4
fw= *_i32(a,uint32(dP))
fx= *_i32(a,uint32(b+260))
*_i32(a,uint32(dP))=fw+fx
dQ=l0+8
fy= *_i32(a,uint32(dQ))
fz= *_i32(a,uint32(b+264))
*_i32(a,uint32(dQ))=fy+fz
dR=l0+12
fA= *_i32(a,uint32(dR))
fB= *_i32(a,uint32(b+268))
*_i32(a,uint32(dR))=fA+fB
dS=l0+16
fC= *_i32(a,uint32(dS))
fD= *_i32(a,uint32(b+272))
*_i32(a,uint32(dS))=fC+fD
dT=l0+20
fE= *_i32(a,uint32(dT))
fF= *_i32(a,uint32(b+276))
*_i32(a,uint32(dT))=fE+fF
dU=l0+24
fG= *_i32(a,uint32(dU))
fH= *_i32(a,uint32(b+280))
*_i32(a,uint32(dU))=fG+fH
dV=l0+28
fI= *_i32(a,uint32(dV))
fJ= *_i32(a,uint32(b+284))
*_i32(a,uint32(dV))=fI+fJ
dW=l1+base.I32_wrap_i64(aW)
cq=l2-aW
if 64<=uint64(cq){goto n
}
cT=dW
aX=cq
o:if aX==0{goto b
}
c8=aX&3
c9=0
if 4<=uint64(aX){goto p
}
db=c9
q:ey=base.I32_wrap_i64(db)
cU=l0+ey+40
cV=cT+ey
dc=c8
r:gI=int32(*_u8(a,uint32(cV)))
*_u8(a,uint32(cU))=uint8(gI)
ez=1
dd=dc-1
if dd!=0{cU=cU+ez
cV=cV+ez
dc=dd
goto r
}
b:gJ=m.G0
by=gJ-16
*_i32(a,uint32(by)+12)=b
aT=0
s:gK= *_i32(a,uint32(by)+12)
cl=0
*_u8(a,uint32(gK+aT))=uint8(cl)
gL= *_i32(a,uint32(by)+12)
*_u8(a,uint32(gL+aT+1))=uint8(cl)
gM= *_i32(a,uint32(by)+12)
*_u8(a,uint32(gM+aT+2))=uint8(cl)
gN= *_i32(a,uint32(by)+12)
*_u8(a,uint32(gN+aT+3))=uint8(cl)
eA=aT+4
if 288!=eA{aT=eA
goto s
}
goto a
g:bz=0
c3=aU
t:bA=bz+(l0+base.I32_wrap_i64(aV)&63)
bB=l1+bz
eM=int32(*_u8(a,uint32(bB)))
*_u8(a,uint32(bA+40))=uint8(eM)
eN=int32(*_u8(a,uint32(bB+1)))
*_u8(a,uint32(bA+41))=uint8(eN)
eO=int32(*_u8(a,uint32(bB+2)))
*_u8(a,uint32(bA+42))=uint8(eO)
eP=int32(*_u8(a,uint32(bB+3)))
*_u8(a,uint32(bA+43))=uint8(eP)
cp=c3+4
if aW&124!=cp{bz=bz+4
c3=cp
goto t
}
if c2==0{goto j
}
c4=cp
goto h
m:fp= *_i32(a,uint32(do))
dO= *_i32(a,uint32(cz))
bE= *_i32(a,uint32(cE))
o=15
p=13
q=10
bF= *_i32(a,uint32(dq))
r=25
s=14
t=3
aJ=fp+(dO+(base.I32_rotl(bE,o)^base.I32_rotl(bE,p)^int32(uint32(bE)>>(uint(q)%32))))+(base.I32_rotl(bF,r)^base.I32_rotl(bF,s)^int32(uint32(bF)>>(uint(t)%32)))
*_i32(a,uint32(c+256))=aJ
bG= *_i32(a,uint32(cA))
aO= *_i32(a,uint32(cF))
bH= *_i32(a,uint32(ds))
a8=bF+bG+(base.I32_rotl(aO,o)^base.I32_rotl(aO,p)^int32(uint32(aO)>>(uint(q)%32)))+(base.I32_rotl(bH,r)^base.I32_rotl(bH,s)^int32(uint32(bH)>>(uint(t)%32)))
*_i32(a,uint32(c+260))=a8
bI= *_i32(a,uint32(cB))
bJ= *_i32(a,uint32(du))
a9=bH+(bI+(base.I32_rotl(aJ,o)^base.I32_rotl(aJ,p)^int32(uint32(aJ)>>(uint(q)%32))))+(base.I32_rotl(bJ,r)^base.I32_rotl(bJ,s)^int32(uint32(bJ)>>(uint(t)%32)))
*_i32(a,uint32(c+264))=a9
bK= *_i32(a,uint32(cC))
bL= *_i32(a,uint32(dw))
ba=bJ+(bK+(base.I32_rotl(a8,o)^base.I32_rotl(a8,p)^int32(uint32(a8)>>(uint(q)%32))))+(base.I32_rotl(bL,r)^base.I32_rotl(bL,s)^int32(uint32(bL)>>(uint(t)%32)))
*_i32(a,uint32(c+268))=ba
bM= *_i32(a,uint32(cD))
bN= *_i32(a,uint32(dy))
bb=bL+(bM+(base.I32_rotl(a9,o)^base.I32_rotl(a9,p)^int32(uint32(a9)>>(uint(q)%32))))+(base.I32_rotl(bN,r)^base.I32_rotl(bN,s)^int32(uint32(bN)>>(uint(t)%32)))
*_i32(a,uint32(c+272))=bb
bO= *_i32(a,uint32(cE))
bP= *_i32(a,uint32(dA))
bc=bN+(bO+(base.I32_rotl(ba,o)^base.I32_rotl(ba,p)^int32(uint32(ba)>>(uint(q)%32))))+(base.I32_rotl(bP,r)^base.I32_rotl(bP,s)^int32(uint32(bP)>>(uint(t)%32)))
*_i32(a,uint32(c+276))=bc
bQ= *_i32(a,uint32(dC))
bR= *_i32(a,uint32(dE))
bd=bQ+aJ+(base.I32_rotl(bc,o)^base.I32_rotl(bc,p)^int32(uint32(bc)>>(uint(q)%32)))+(base.I32_rotl(bR,r)^base.I32_rotl(bR,s)^int32(uint32(bR)>>(uint(t)%32)))
*_i32(a,uint32(c+284))=bd
be=bP+(aO+(base.I32_rotl(bb,o)^base.I32_rotl(bb,p)^int32(uint32(bb)>>(uint(q)%32))))+(base.I32_rotl(bQ,r)^base.I32_rotl(bQ,s)^int32(uint32(bQ)>>(uint(t)%32)))
*_i32(a,uint32(c+280))=be
bS=dO+(base.I32_rotl(bG,r)^base.I32_rotl(bG,s)^int32(uint32(bG)>>(uint(t)%32)))+a9+(base.I32_rotl(bd,o)^base.I32_rotl(bd,p)^int32(uint32(bd)>>(uint(q)%32)))
*_i32(a,uint32(c+292))=bS
cG= *_i32(a,uint32(cz))
bf=a8+bR+(base.I32_rotl(be,o)^base.I32_rotl(be,p)^int32(uint32(be)>>(uint(q)%32)))+(base.I32_rotl(cG,r)^base.I32_rotl(cG,s)^int32(uint32(cG)>>(uint(t)%32)))
*_i32(a,uint32(c+288))=bf
fq= *_i32(a,uint32(cB))
bT=fq+(bb+(base.I32_rotl(bK,r)^base.I32_rotl(bK,s)^int32(uint32(bK)>>(uint(t)%32))))+(base.I32_rotl(bS,o)^base.I32_rotl(bS,p)^int32(uint32(bS)>>(uint(q)%32)))
*_i32(a,uint32(c+300))=bT
fr= *_i32(a,uint32(cA))
bU=fr+(ba+(base.I32_rotl(bI,r)^base.I32_rotl(bI,s)^int32(uint32(bI)>>(uint(t)%32))))+(base.I32_rotl(bf,o)^base.I32_rotl(bf,p)^int32(uint32(bf)>>(uint(q)%32)))
*_i32(a,uint32(c+296))=bU
fs= *_i32(a,uint32(cC))
bV=fs+(bc+(base.I32_rotl(bM,r)^base.I32_rotl(bM,s)^int32(uint32(bM)>>(uint(t)%32))))+(base.I32_rotl(bU,o)^base.I32_rotl(bU,p)^int32(uint32(bU)>>(uint(q)%32)))
*_i32(a,uint32(c+304))=bV
ft= *_i32(a,uint32(cD))
bW=ft+(be+(base.I32_rotl(bO,r)^base.I32_rotl(bO,s)^int32(uint32(bO)>>(uint(t)%32))))+(base.I32_rotl(bT,o)^base.I32_rotl(bT,p)^int32(uint32(bT)>>(uint(q)%32)))
*_i32(a,uint32(c+308))=bW
*_i32(a,uint32(c+312))=bE+(base.I32_rotl(aO,r)^base.I32_rotl(aO,s)^int32(uint32(aO)>>(uint(t)%32)))+bd+(base.I32_rotl(bV,o)^base.I32_rotl(bV,p)^int32(uint32(bV)>>(uint(q)%32)))
fu= *_i32(a,uint32(cF))
*_i32(a,uint32(c+316))=fu+(bf+(base.I32_rotl(aJ,r)^base.I32_rotl(aJ,s)^int32(uint32(aJ)>>(uint(t)%32))))+(base.I32_rotl(bW,o)^base.I32_rotl(bW,p)^int32(uint32(bW)>>(uint(q)%32)))
e=e- -64
goto l
n:cH=dW
c7=cq
u:bX=0
v:cI= *_i32(a,uint32(cH+bX))
dX=8
*_i32(a,uint32(b+bX))=int32(uint32((cI^base.I32_rotr(cI,int32(16)))&-16711936)>>(uint(dX)%32))^base.I32_rotr(cI,dX)
dY=bX+4
if dY!=64{bX=dY
goto v
}
eH= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(g)+24)=eH
eI= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(g)+16)=eI
eJ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(g)+8)=eJ
eK= *_i64(a,uint32(l0))
*_i64(a,uint32(g))=eK
bg=b+276
bh=b+280
bi=b+272
bj=b+284
bk=b+268
bl=b+260
bm=b+264
f= -192
w:fK= *_i32(a,uint32(bj))
fL= *_i32(a,uint32(f)+uint32(_consts[153]))
d=b+f
dZ=d+192
fM= *_i32(a,uint32(dZ))
aK= *_i32(a,uint32(bi))
u=26
v=21
w=7
bY= *_i32(a,uint32(bg))
cJ= *_i32(a,uint32(bh))
d0=fK+(fL+(fM+(base.I32_rotl(aK,u)^base.I32_rotl(aK,v)^base.I32_rotl(aK,w)))+(aK&(bY^cJ)^cJ))
fN= *_i32(a,uint32(bk))
at=d0+fN
*_i32(a,uint32(bk))=at
au= *_i32(a,uint32(g))
x=30
y=19
z=10
cK= *_i32(a,uint32(bm))
bn= *_i32(a,uint32(bl))
T=base.I32_rotl(au,x)^base.I32_rotl(au,y)^base.I32_rotl(au,z)+d0+((cK|bn)&au|cK&bn)
*_i32(a,uint32(bj))=T
fO= *_i32(a,uint32(f)+uint32(_consts[154]))
d1=d+196
fP= *_i32(a,uint32(d1))
d2=fO+(fP+(cJ+(bY^at&(bY^aK))+(base.I32_rotl(at,u)^base.I32_rotl(at,v)^base.I32_rotl(at,w))))
av=cK+d2
*_i32(a,uint32(bm))=av
U=T&(au|bn)|au&bn+d2+(base.I32_rotl(T,x)^base.I32_rotl(T,y)^base.I32_rotl(T,z))
*_i32(a,uint32(bh))=U
fQ= *_i32(a,uint32(f)+uint32(_consts[155]))
d3=d+200
fR= *_i32(a,uint32(d3))
d4=fQ+(bY+fR)+(aK^av&(aK^at))+(base.I32_rotl(av,u)^base.I32_rotl(av,v)^base.I32_rotl(av,w))
aw=bn+d4
*_i32(a,uint32(bl))=aw
V=U&(T|au)|T&au+(base.I32_rotl(U,x)^base.I32_rotl(U,y)^base.I32_rotl(U,z))+d4
*_i32(a,uint32(bg))=V
fS= *_i32(a,uint32(f)+uint32(_consts[156]))
d5=d+204
fT= *_i32(a,uint32(d5))
d6=fS+(aK+fT)+(aw&(av^at)^at)+(base.I32_rotl(aw,u)^base.I32_rotl(aw,v)^base.I32_rotl(aw,w))
ax=au+d6
*_i32(a,uint32(g))=ax
W=V&(T|U)|T&U+(base.I32_rotl(V,x)^base.I32_rotl(V,y)^base.I32_rotl(V,z))+d6
*_i32(a,uint32(bi))=W
fU= *_i32(a,uint32(f)+uint32(_consts[157]))
d7=d+208
fV= *_i32(a,uint32(d7))
d8=fU+(fV+at)+(ax&(av^aw)^av)+(base.I32_rotl(ax,u)^base.I32_rotl(ax,v)^base.I32_rotl(ax,w))
X=d8+(W&(V|U)|V&U+(base.I32_rotl(W,x)^base.I32_rotl(W,y)^base.I32_rotl(W,z)))
*_i32(a,uint32(bk))=X
ay=T+d8
*_i32(a,uint32(bj))=ay
fW= *_i32(a,uint32(f)+uint32(_consts[158]))
d9=d+212
fX= *_i32(a,uint32(d9))
ea=fW+(fX+av)+(ay&(ax^aw)^aw)+(base.I32_rotl(ay,u)^base.I32_rotl(ay,v)^base.I32_rotl(ay,w))
Y=ea+(X&(V|W)|V&W+(base.I32_rotl(X,x)^base.I32_rotl(X,y)^base.I32_rotl(X,z)))
*_i32(a,uint32(bm))=Y
az=ea+U
*_i32(a,uint32(bh))=az
fY= *_i32(a,uint32(f)+uint32(_consts[159]))
eb=d+216
fZ= *_i32(a,uint32(eb))
ec=fY+(fZ+aw)+(az&(ax^ay)^ax)+(base.I32_rotl(az,u)^base.I32_rotl(az,v)^base.I32_rotl(az,w))
Z=ec+(Y&(W|X)|W&X+(base.I32_rotl(Y,x)^base.I32_rotl(Y,y)^base.I32_rotl(Y,z)))
*_i32(a,uint32(bl))=Z
aA=V+ec
*_i32(a,uint32(bg))=aA
f0= *_i32(a,uint32(f)+uint32(_consts[160]))
ed=d+220
f1= *_i32(a,uint32(ed))
ee=f0+(f1+ax)+(aA&(az^ay)^ay)+(base.I32_rotl(aA,u)^base.I32_rotl(aA,v)^base.I32_rotl(aA,w))
aa=ee+(Z&(Y|X)|Y&X+(base.I32_rotl(Z,x)^base.I32_rotl(Z,y)^base.I32_rotl(Z,z)))
*_i32(a,uint32(g))=aa
aB=W+ee
*_i32(a,uint32(bi))=aB
f2= *_i32(a,uint32(f)+uint32(_consts[161]))
ef=d+224
f3= *_i32(a,uint32(ef))
eg=f2+(f3+ay)+(aB&(az^aA)^az)+(base.I32_rotl(aB,u)^base.I32_rotl(aB,v)^base.I32_rotl(aB,w))
ab=eg+(aa&(Y|Z)|Y&Z+(base.I32_rotl(aa,x)^base.I32_rotl(aa,y)^base.I32_rotl(aa,z)))
*_i32(a,uint32(bj))=ab
aC=X+eg
*_i32(a,uint32(bk))=aC
f4= *_i32(a,uint32(f)+uint32(_consts[162]))
cL=d+228
f5= *_i32(a,uint32(cL))
eh=f4+(f5+az)+(aC&(aB^aA)^aA)+(base.I32_rotl(aC,u)^base.I32_rotl(aC,v)^base.I32_rotl(aC,w))
ac=eh+(ab&(aa|Z)|aa&Z+(base.I32_rotl(ab,x)^base.I32_rotl(ab,y)^base.I32_rotl(ab,z)))
*_i32(a,uint32(bh))=ac
aD=Y+eh
*_i32(a,uint32(bm))=aD
f6= *_i32(a,uint32(f)+uint32(_consts[163]))
cM=d+232
f7= *_i32(a,uint32(cM))
ei=f6+(aA+f7)+(aD&(aB^aC)^aB)+(base.I32_rotl(aD,u)^base.I32_rotl(aD,v)^base.I32_rotl(aD,w))
ad=ei+(ac&(aa|ab)|aa&ab+(base.I32_rotl(ac,x)^base.I32_rotl(ac,y)^base.I32_rotl(ac,z)))
*_i32(a,uint32(bg))=ad
aE=Z+ei
*_i32(a,uint32(bl))=aE
f8= *_i32(a,uint32(f)+uint32(_consts[164]))
cN=d+236
f9= *_i32(a,uint32(cN))
ej=f8+f9+aB+(aE&(aD^aC)^aC)+(base.I32_rotl(aE,u)^base.I32_rotl(aE,v)^base.I32_rotl(aE,w))
ae=ej+(ad&(ab|ac)|ab&ac+(base.I32_rotl(ad,x)^base.I32_rotl(ad,y)^base.I32_rotl(ad,z)))
*_i32(a,uint32(bi))=ae
aF=aa+ej
*_i32(a,uint32(g))=aF
ga= *_i32(a,uint32(f)+uint32(_consts[165]))
cO=d+240
gb= *_i32(a,uint32(cO))
ek=ga+gb+aC+(aF&(aD^aE)^aD)+(base.I32_rotl(aF,u)^base.I32_rotl(aF,v)^base.I32_rotl(aF,w))
aG=ek+(ae&(ad|ac)|ad&ac+(base.I32_rotl(ae,x)^base.I32_rotl(ae,y)^base.I32_rotl(ae,z)))
*_i32(a,uint32(bk))=aG
aL=ab+ek
*_i32(a,uint32(bj))=aL
gc= *_i32(a,uint32(f)+uint32(_consts[166]))
cP=d+244
gd= *_i32(a,uint32(cP))
el=gc+gd+aD+(aL&(aF^aE)^aE)+(base.I32_rotl(aL,u)^base.I32_rotl(aL,v)^base.I32_rotl(aL,w))
aP=el+(aG&(ad|ae)|ad&ae+(base.I32_rotl(aG,x)^base.I32_rotl(aG,y)^base.I32_rotl(aG,z)))
*_i32(a,uint32(bm))=aP
aS=ac+el
*_i32(a,uint32(bh))=aS
ge= *_i32(a,uint32(f)+uint32(_consts[167]))
cQ=d+248
gf= *_i32(a,uint32(cQ))
em=ge+gf+aE+(aS&(aF^aL)^aF)+(base.I32_rotl(aS,u)^base.I32_rotl(aS,v)^base.I32_rotl(aS,w))
bo=em+(aP&(aG|ae)|aG&ae+(base.I32_rotl(aP,x)^base.I32_rotl(aP,y)^base.I32_rotl(aP,z)))
*_i32(a,uint32(bl))=bo
bp=ad+em
*_i32(a,uint32(bg))=bp
gg= *_i32(a,uint32(f)+uint32(_consts[168]))
cR=d+252
gh= *_i32(a,uint32(cR))
en=gg+gh+aF+(bp&(aL^aS)^aL)+(base.I32_rotl(bp,u)^base.I32_rotl(bp,v)^base.I32_rotl(bp,w))
eo=en+(bo&(aP|aG)|aP&aG+(base.I32_rotl(bo,x)^base.I32_rotl(bo,y)^base.I32_rotl(bo,z)))
*_i32(a,uint32(g))=eo
*_i32(a,uint32(bi))=ae+en
if f!=0{goto x
}
gp= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gp+eo
eq=l0+4
gq= *_i32(a,uint32(eq))
gr= *_i32(a,uint32(b+260))
*_i32(a,uint32(eq))=gq+gr
er=l0+8
gs= *_i32(a,uint32(er))
gt= *_i32(a,uint32(b+264))
*_i32(a,uint32(er))=gs+gt
es=l0+12
gu= *_i32(a,uint32(es))
gv= *_i32(a,uint32(b+268))
*_i32(a,uint32(es))=gu+gv
et=l0+16
gw= *_i32(a,uint32(et))
gx= *_i32(a,uint32(b+272))
*_i32(a,uint32(et))=gw+gx
eu=l0+20
gy= *_i32(a,uint32(eu))
gz= *_i32(a,uint32(b+276))
*_i32(a,uint32(eu))=gy+gz
ev=l0+24
gA= *_i32(a,uint32(ev))
gB= *_i32(a,uint32(b+280))
*_i32(a,uint32(ev))=gA+gB
ew=l0+28
gC= *_i32(a,uint32(ew))
gD= *_i32(a,uint32(b+284))
*_i32(a,uint32(ew))=gC+gD
ex=cH- -64
cr=c7+ -64
if 63<uint64(cr){cH=ex
c7=cr
goto u
}
cT=ex
aX=cr
goto o
x:gi= *_i32(a,uint32(dZ))
ep= *_i32(a,uint32(cL))
bZ= *_i32(a,uint32(cQ))
A=15
B=13
C=10
b0= *_i32(a,uint32(d1))
D=25
E=14
F=3
aM=gi+(ep+(base.I32_rotl(bZ,A)^base.I32_rotl(bZ,B)^int32(uint32(bZ)>>(uint(C)%32))))+(base.I32_rotl(b0,D)^base.I32_rotl(b0,E)^int32(uint32(b0)>>(uint(F)%32)))
*_i32(a,uint32(d+256))=aM
b1= *_i32(a,uint32(cM))
aQ= *_i32(a,uint32(cR))
b2= *_i32(a,uint32(d3))
bq=b0+b1+(base.I32_rotl(aQ,A)^base.I32_rotl(aQ,B)^int32(uint32(aQ)>>(uint(C)%32)))+(base.I32_rotl(b2,D)^base.I32_rotl(b2,E)^int32(uint32(b2)>>(uint(F)%32)))
*_i32(a,uint32(d+260))=bq
b3= *_i32(a,uint32(cN))
b4= *_i32(a,uint32(d5))
br=b2+(b3+(base.I32_rotl(aM,A)^base.I32_rotl(aM,B)^int32(uint32(aM)>>(uint(C)%32))))+(base.I32_rotl(b4,D)^base.I32_rotl(b4,E)^int32(uint32(b4)>>(uint(F)%32)))
*_i32(a,uint32(d+264))=br
b5= *_i32(a,uint32(cO))
b6= *_i32(a,uint32(d7))
bs=b4+(b5+(base.I32_rotl(bq,A)^base.I32_rotl(bq,B)^int32(uint32(bq)>>(uint(C)%32))))+(base.I32_rotl(b6,D)^base.I32_rotl(b6,E)^int32(uint32(b6)>>(uint(F)%32)))
*_i32(a,uint32(d+268))=bs
b7= *_i32(a,uint32(cP))
b8= *_i32(a,uint32(d9))
bt=b6+(b7+(base.I32_rotl(br,A)^base.I32_rotl(br,B)^int32(uint32(br)>>(uint(C)%32))))+(base.I32_rotl(b8,D)^base.I32_rotl(b8,E)^int32(uint32(b8)>>(uint(F)%32)))
*_i32(a,uint32(d+272))=bt
b9= *_i32(a,uint32(cQ))
ca= *_i32(a,uint32(eb))
bu=b8+(b9+(base.I32_rotl(bs,A)^base.I32_rotl(bs,B)^int32(uint32(bs)>>(uint(C)%32))))+(base.I32_rotl(ca,D)^base.I32_rotl(ca,E)^int32(uint32(ca)>>(uint(F)%32)))
*_i32(a,uint32(d+276))=bu
cb= *_i32(a,uint32(ed))
cc= *_i32(a,uint32(ef))
bv=cb+aM+(base.I32_rotl(bu,A)^base.I32_rotl(bu,B)^int32(uint32(bu)>>(uint(C)%32)))+(base.I32_rotl(cc,D)^base.I32_rotl(cc,E)^int32(uint32(cc)>>(uint(F)%32)))
*_i32(a,uint32(d+284))=bv
bw=ca+(aQ+(base.I32_rotl(bt,A)^base.I32_rotl(bt,B)^int32(uint32(bt)>>(uint(C)%32))))+(base.I32_rotl(cb,D)^base.I32_rotl(cb,E)^int32(uint32(cb)>>(uint(F)%32)))
*_i32(a,uint32(d+280))=bw
cd=ep+(base.I32_rotl(b1,D)^base.I32_rotl(b1,E)^int32(uint32(b1)>>(uint(F)%32)))+br+(base.I32_rotl(bv,A)^base.I32_rotl(bv,B)^int32(uint32(bv)>>(uint(C)%32)))
*_i32(a,uint32(d+292))=cd
cS= *_i32(a,uint32(cL))
bx=bq+cc+(base.I32_rotl(bw,A)^base.I32_rotl(bw,B)^int32(uint32(bw)>>(uint(C)%32)))+(base.I32_rotl(cS,D)^base.I32_rotl(cS,E)^int32(uint32(cS)>>(uint(F)%32)))
*_i32(a,uint32(d+288))=bx
gj= *_i32(a,uint32(cN))
ce=gj+(bt+(base.I32_rotl(b5,D)^base.I32_rotl(b5,E)^int32(uint32(b5)>>(uint(F)%32))))+(base.I32_rotl(cd,A)^base.I32_rotl(cd,B)^int32(uint32(cd)>>(uint(C)%32)))
*_i32(a,uint32(d+300))=ce
gk= *_i32(a,uint32(cM))
cf=gk+(bs+(base.I32_rotl(b3,D)^base.I32_rotl(b3,E)^int32(uint32(b3)>>(uint(F)%32))))+(base.I32_rotl(bx,A)^base.I32_rotl(bx,B)^int32(uint32(bx)>>(uint(C)%32)))
*_i32(a,uint32(d+296))=cf
gl= *_i32(a,uint32(cO))
cg=gl+(bu+(base.I32_rotl(b7,D)^base.I32_rotl(b7,E)^int32(uint32(b7)>>(uint(F)%32))))+(base.I32_rotl(cf,A)^base.I32_rotl(cf,B)^int32(uint32(cf)>>(uint(C)%32)))
*_i32(a,uint32(d+304))=cg
gm= *_i32(a,uint32(cP))
ch=gm+(bw+(base.I32_rotl(b9,D)^base.I32_rotl(b9,E)^int32(uint32(b9)>>(uint(F)%32))))+(base.I32_rotl(ce,A)^base.I32_rotl(ce,B)^int32(uint32(ce)>>(uint(C)%32)))
*_i32(a,uint32(d+308))=ch
*_i32(a,uint32(d+312))=bZ+(base.I32_rotl(aQ,D)^base.I32_rotl(aQ,E)^int32(uint32(aQ)>>(uint(F)%32)))+bv+(base.I32_rotl(cg,A)^base.I32_rotl(cg,B)^int32(uint32(cg)>>(uint(C)%32)))
gn= *_i32(a,uint32(cR))
*_i32(a,uint32(d+316))=gn+(bx+(base.I32_rotl(aM,D)^base.I32_rotl(aM,E)^int32(uint32(aM)>>(uint(F)%32))))+(base.I32_rotl(ch,A)^base.I32_rotl(ch,B)^int32(uint32(ch)>>(uint(C)%32)))
f=f- -64
goto w
p:ci=0
da=c9
y:cj=l0+ci
ck=ci+cT
gE=int32(*_u8(a,uint32(ck)))
*_u8(a,uint32(cj+40))=uint8(gE)
gF=int32(*_u8(a,uint32(ck+1)))
*_u8(a,uint32(cj+41))=uint8(gF)
gG=int32(*_u8(a,uint32(ck+2)))
*_u8(a,uint32(cj+42))=uint8(gG)
gH=int32(*_u8(a,uint32(ck+3)))
*_u8(a,uint32(cj+43))=uint8(gH)
cs=da+4
if aX&60!=cs{ci=ci+4
da=cs
goto y
}
if c8==0{goto b
}
db=cs
goto q
d:cm=0
df=aU
z:cn=cm+(l0+base.I32_wrap_i64(aV)&63)
co=l1+cm
gO=int32(*_u8(a,uint32(co)))
*_u8(a,uint32(cn+40))=uint8(gO)
gP=int32(*_u8(a,uint32(co+1)))
*_u8(a,uint32(cn+41))=uint8(gP)
gQ=int32(*_u8(a,uint32(co+2)))
*_u8(a,uint32(cn+42))=uint8(gQ)
gR=int32(*_u8(a,uint32(co+3)))
*_u8(a,uint32(cn+43))=uint8(gR)
ct=df+4
if l2&-4!=ct{cm=cm+4
df=ct
goto z
}
if de==0{goto a
}
dg=ct
goto e
}
func Fn37221(m*base.Module,l0 int32){a:=m.M
var S,j,T,o,U,V,p,W,X,q,Y,Z,r,aa,k,s int32
var l,ab,t,u,v,ac,ad,h,w,ae,af,ag,ah,ai,x,b int32
var y,aj,ak,al,am,an,ao,z,c,A,ap,aq,ar,as,at,au int32
var B,av,C,aw,D,d,E,F,ax,ay,az,aA,aB,G,e,H int32
var I,aC,aD,aE,aF,aG,J,f,K,L,aH,aI,aJ,aK,aL,i int32
var N,g,O,P,aM,aN,aO,aP,aQ,Q,n,R,aR,aS,aT,aU int32
var aV,aW,aX,aY int32
if l0!=0{goto e
}
f:return
e:Fn37168(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j= *_i32(a,uint32(l0)+88)
if j!=0{goto g
}
h:o= *_i32(a,uint32(l0)+20)
if o!=0{goto i
}
j:p= *_i32(a,uint32(l0)+36)
if p!=0{goto k
}
l:q= *_i32(a,uint32(l0)+128)
if q!=0{goto m
}
n:r= *_i32(a,uint32(l0)+136)
if r<=0{goto b
}
aa= *_i32(a,uint32(l0)+144)
if aa==0{goto b
}
k=4
s=0
l=r
o:ab= *_i32(a,uint32(l0)+144)
t=ab+k
u= *_i32(a,uint32(t))
if u==0{h=l
goto c
}
v= *_i32(a,uint32(t-4))
if v==0{h=l
goto c
}
m.T0[u].(func(*base.Module,int32))(m,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+136)
h=ad
c:w=s+1
if w<h{k=k+12
s=w
l=h
goto o
}
ae= *_i32(a,uint32(l0)+144)
af= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[af].(func(*base.Module,int32))(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:ah= *_i32(a,uint32(l0)+96)
Fn15165(m,ah,23491)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
x= *_i32(a,uint32(l0)+64)
if x!=0{goto p
}
q:z= *_i32(a,uint32(l0)+148)
if z!=0{goto r
}
s:B= *_i32(a,uint32(l0)+48)
if B!=0{goto t
}
u:C= *_i32(a,uint32(l0)+44)
if C!=0{goto v
}
w:if l0!=0{goto x
}
y:i= *_i32(a,uint32(l0)+236)
if i!=0{goto z
}
A:aV= *_i32(a,uint32(l0)+204)
Fn15097(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
base.MemoryFill(m,l0,int32(255),int32(296))
aX= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aX].(func(*base.Module,int32))(m,l0)
a=m.M
aY=m.ExcPending
if aY==0{goto f
}
a:return
g: *_i32(a,uint32(j)+88)=0
Fn16180(m,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto h
i:U= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[U].(func(*base.Module,int32))(m,o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto j
k:W= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[W].(func(*base.Module,int32))(m,p)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto l
m:Y= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[Y].(func(*base.Module,int32))(m,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto n
p:b=x
B:y= *_i32(a,uint32(b))
Fn37158(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+4)
if ak==0{goto C
}
D:an= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[an].(func(*base.Module,int32))(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if y!=0{b=y
goto B
}
goto q
C:al= *_i32(a,uint32(b)+8)
Fn15366(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto D
r:c=z
E:A= *_i32(a,uint32(c))
Fn37158(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c)+4)
if aq==0{goto F
}
G:at= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[at].(func(*base.Module,int32))(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if A!=0{c=A
goto E
}
goto s
F:ar= *_i32(a,uint32(c)+8)
Fn15366(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto G
t:Fn15165(m,B,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto u
v:Fn15165(m,C,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto w
x:D= *_i32(a,uint32(l0)+244)
if D!=0{goto H
}
I: *_i32(a,uint32(l0)+244)=0
G= *_i32(a,uint32(l0)+168)
if G!=0{goto J
}
K: *_i32(a,uint32(l0)+168)=0
J= *_i32(a,uint32(l0)+172)
if J!=0{goto L
}
M: *_i32(a,uint32(l0)+172)=0
goto y
H:d=D
N:E= *_i32(a,uint32(d)+24)
F= *_i32(a,uint32(d))
if F!=0{goto O
}
P:Fn15366(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if E!=0{d=E
goto N
}
goto I
O:Fn37158(m,F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(d))
az= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[az].(func(*base.Module,int32))(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto P
J:e=G
Q:H= *_i32(a,uint32(e)+24)
I= *_i32(a,uint32(e))
if I!=0{goto R
}
S:Fn15366(m,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if H!=0{e=H
goto Q
}
goto K
R:Fn37158(m,I)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(e))
aE= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aE].(func(*base.Module,int32))(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto S
L:f=J
T:K= *_i32(a,uint32(f)+24)
L= *_i32(a,uint32(f))
if L!=0{goto U
}
V:Fn15366(m,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if K!=0{f=K
goto T
}
goto M
U:Fn37158(m,L)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(f))
aJ= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aJ].(func(*base.Module,int32))(m,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto V
z:N= *_i32(a,uint32(i))
if N!=0{goto W
}
X:Q= *_i32(a,uint32(i)+8)
if Q!=0{goto Y
}
d:aT= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aT].(func(*base.Module,int32))(m,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto A
W:g=N
Z:O= *_i32(a,uint32(g)+24)
P= *_i32(a,uint32(g))
if P!=0{goto aa
}
ab:Fn15366(m,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if O!=0{g=O
goto Z
}
goto X
aa:Fn37158(m,P)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(g))
aO= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aO].(func(*base.Module,int32))(m,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto ab
Y:n=Q
ac:R= *_i32(a,uint32(n))
aR= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aR].(func(*base.Module,int32))(m,n)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if R!=0{n=R
goto ac
}
goto d
goto d
}
func Fn37550(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,ae,af,p,B,ag,C,ah,q,D,ai,aj,r,E,ak,al int32
var s,F,am,an,t,G,ao,ap,u,H,aq,ar,v,I,J,as int32
var at,w,c,d,b,K,L,i,au,j,N,e,av,O,P,aw int32
var Q,ax,R,ay,k,az,aA,aB,aC,S,x,T,U,l,f,g int32
var aD,aE,V,W,y,X,n,z,Y,aF,aG,Z,o,aH,aa,ab int32
var aI,ac,ad,A int32
h=l2^ -1
if 9<=uint32(l1){if l0&7==0{c=l1
d=h
b=l0
}else{ae=int32(*_u8(a,uint32(l0)))
af= *_i32(a,uint32((ae^h&255)<<2)+uint32(_consts[169]))
p=af^int32(uint32(h)>>8)
B=l0+1
if B&7==0{c=l1-1
d=p
b=B
}else{ag=int32(*_u8(a,uint32(l0)+1))
C=2
ah= *_i32(a,uint32((ag^p&255)<<(uint(C)%32))+uint32(_consts[169]))
q=ah^int32(uint32(p)>>8)
D=l0+C
if D&7==0{c=l1-2
d=q
b=D
}else{ai=int32(*_u8(a,uint32(l0)+2))
aj= *_i32(a,uint32((ai^q&255)<<2)+uint32(_consts[169]))
r=aj^int32(uint32(q)>>8)
E=l0+3
if E&7==0{c=l1-3
d=r
b=E
}else{ak=int32(*_u8(a,uint32(l0)+3))
al= *_i32(a,uint32((ak^r&255)<<2)+uint32(_consts[169]))
s=al^int32(uint32(r)>>8)
F=l0+4
if F&7==0{c=l1-4
d=s
b=F
}else{am=int32(*_u8(a,uint32(l0)+4))
an= *_i32(a,uint32((am^s&255)<<2)+uint32(_consts[169]))
t=an^int32(uint32(s)>>8)
G=l0+5
if G&7==0{c=l1-5
d=t
b=G
}else{ao=int32(*_u8(a,uint32(l0)+5))
ap= *_i32(a,uint32((ao^t&255)<<2)+uint32(_consts[169]))
u=ap^int32(uint32(t)>>8)
H=l0+6
if H&7==0{c=l1-6
d=u
b=H
}else{aq=int32(*_u8(a,uint32(l0)+6))
ar= *_i32(a,uint32((aq^u&255)<<2)+uint32(_consts[169]))
v=ar^int32(uint32(u)>>8)
I=7
J=l0+I
if J&I==0{c=l1-7
d=v
b=J
}else{as=int32(*_u8(a,uint32(l0)+7))
at= *_i32(a,uint32((as^v&255)<<2)+uint32(_consts[169]))
w=8
c=l1-w
d=at^int32(uint32(v)>>(uint(w)%32))
b=l0+w
}
}
}
}
}
}
}
}
K=c& -8
if K!=0{L=d
i=b
for{au= *_i32(a,uint32(i))
j=au^L
N=6
e=1020
av= *_i32(a,uint32(int32(uint32(j)>>(uint(N)%32))&e)+uint32(_consts[170]))
O=255
P=2
aw= *_i32(a,uint32(j&O<<(uint(P)%32))+uint32(_consts[171]))
Q=14
ax= *_i32(a,uint32(int32(uint32(j)>>(uint(Q)%32))&e)+uint32(_consts[172]))
R=22
ay= *_i32(a,uint32(int32(uint32(j)>>(uint(R)%32))&e)+uint32(_consts[173]))
k= *_i32(a,uint32(i+4))
az= *_i32(a,uint32(k&O<<(uint(P)%32))+uint32(_consts[174]))
aA= *_i32(a,uint32(int32(uint32(k)>>(uint(N)%32))&e)+uint32(_consts[175]))
aB= *_i32(a,uint32(int32(uint32(k)>>(uint(Q)%32))&e)+uint32(_consts[176]))
aC= *_i32(a,uint32(int32(uint32(k)>>(uint(R)%32))&e)+uint32(_consts[169]))
S=av^aw^ax^ay^az^aA^aB^aC
x=i+8
if uint32(x)<uint32(K+b){L=S
i=x
continue
}
break
break
}
T=S
U=x
}else{T=d
U=b
}
l=U
f=c&7
g=T
}else{l=l0
f=l1
g=h
}
if f==0{A=g
}else{if f&1!=0{aD=int32(*_u8(a,uint32(l)))
aE= *_i32(a,uint32((aD^g&255)<<2)+uint32(_consts[169]))
V=1
W=l+V
y=aE^int32(uint32(g)>>8)
X=f-V
}else{W=l
y=g
X=f
}
if f==1{A=y
}else{n=W
z=y
Y=X
for{aF=int32(*_u8(a,uint32(n+1)))
aG=int32(*_u8(a,uint32(n)))
Z=255
o=2
aH= *_i32(a,uint32((aG^z&Z)<<(uint(o)%32))+uint32(_consts[169]))
aa=8
ab=aH^int32(uint32(z)>>(uint(aa)%32))
aI= *_i32(a,uint32((aF^ab&Z)<<(uint(o)%32))+uint32(_consts[169]))
ac=aI^int32(uint32(ab)>>(uint(aa)%32))
ad=Y-o
if ad!=0{n=n+o
z=ac
Y=ad
continue
}
break
break
}
A=ac
}
}
return A^ -1
}
func Fn37552(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,au,n,v,G,av,c,H,aw,ax,b,ay,az,w,aA,aB int32
var I,J,x,K,aC,aD,i,L,o,p,y,N,aE,aF,j,aG int32
var aH,O,q,P,aI,aJ,r,aK,Q,aL,R,aM,S,aN,z,A int32
var T,U,B,C,V,d,f,W,e,X,aO,Y,aP,aQ,aR,aS int32
var Z,k,aT,aU,aa,g,ab,s,h,ac,ad,l,aV,ae,af,aW int32
var ag,aX,ah,ai,aY,aj,aZ,D,a0,a1,t,ak,al,am,an,ao int32
var a2,a3,a4,u,ap,aq,ar,as,at,a5,a6,E int32
F= *_i32(a,uint32(l0)+72)
au= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(l0)+20)
v=au-n
if uint32(F)<=uint32(v){c=F
goto d
}
if 2<uint32(v){c=v
goto d
}
G=1
*_i32(a,uint32(l0)+20)=n+G
av= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=av+G
return 0
d:H= *_i32(a,uint32(l0)+48)
aw= *_i32(a,uint32(l0)+64)
ax= *_i32(a,uint32(l0))
b=ax+n
ay=int32(*_u8(a,uint32(b)+2))
az=int32(*_u8(a,uint32(b)))
w=2
aA= *_i32(a,uint32(az<<(uint(w)%32))+uint32(_consts[169]))
aB=int32(*_u8(a,uint32(b)+1))
I=aA^aB
J=H+aw&(ay<<8^I)<<(uint(w)%32)
x= *_i32(a,uint32(J)+uint32(_consts[177]))
K=H+I&1023<<(uint(w)%32)
aC= *_i32(a,uint32(K))
aD= *_i32(a,uint32(l0)+16)
i=aD+n
*_i32(a,uint32(K))=i
*_i32(a,uint32(J)+uint32(_consts[177]))=i
L=0
o=i-aC
p= *_i32(a,uint32(l0)+60)
if uint32(p)<=uint32(o){goto i
}
y=2
N=b-o
aE=int32(*_u8(a,uint32(N)))
aF=int32(*_u8(a,uint32(b)))
if aE!=aF{z=y
A=L
goto b
}
if uint32(c)<3{q=y
goto e
}
j=y
j:aG=int32(*_u8(a,uint32(N+j)))
aH=int32(*_u8(a,uint32(j+b)))
if aG!=aH{q=j
goto e
}
O=j+1
if c!=O{j=O
goto j
}
*_i32(a,uint32(l1))=c
*_i32(a,uint32(l1)+4)=o-1
k:aI= *_i32(a,uint32(l0)+52)
aJ= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(aI+aJ<<2))=x
r=1
aK= *_i32(a,uint32(l0)+20)
Q=aK+r
*_i32(a,uint32(l0)+20)=Q
aL= *_i32(a,uint32(l0)+56)
R=aL+r
aM= *_i32(a,uint32(l0)+60)
if R!=aM{goto l
}
S=0
m: *_i32(a,uint32(l0)+56)=S
aN= *_i32(a,uint32(l0)+16)
if aN+Q== -1{aj=r
goto f
}
E=r
g:return E
f:aZ= *_i32(a,uint32(l0)+60)
D=aZ^ -1
a0= *_i32(a,uint32(l0)+84)
if a0!=0{goto n
}
o:a3= *_i32(a,uint32(l0)+88)
if a3!=0{goto p
}
q:a6= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=a6-D
E=aj
goto g
b:T= *_i32(a,uint32(l0)+68)
U= *_i32(a,uint32(l0)+52)
B= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(U+B<<2))=x
C=l1+A<<3
V=i-x
if uint32(p)<=uint32(V){l=C
goto a
}
if T==0{l=C
goto a
}
d=z
f=V
W=T
e=C
r:if uint32(B)<uint32(f){goto s
}
X=0
t:aO= *_i32(a,uint32(U+(B-f)<<2+X<<2))
Y=b-f
aP=int32(*_u8(a,uint32(Y+d)))
aQ=int32(*_u8(a,uint32(d+b)))
if aP!=aQ{goto u
}
aR=int32(*_u8(a,uint32(Y)))
aS=int32(*_u8(a,uint32(b)))
if aR!=aS{goto v
}
Z=1
if uint32(c)<2{g=Z
goto h
}
k=Z
w:aT=int32(*_u8(a,uint32(k+(b-f))))
aU=int32(*_u8(a,uint32(k+b)))
if aT!=aU{g=k
goto h
}
aa=k+1
if c!=aa{k=aa
goto w
}
g=c
h:if uint32(g)<=uint32(d){goto x
}
*_i32(a,uint32(e))=g
*_i32(a,uint32(e)+4)=f-1
ab=e+8
if g==c{l=ab
goto a
}
s=g
h=ab
c:ac=W-1
if ac==0{l=h
goto a
}
ad=i-aO
if uint32(ad)<uint32(p){d=s
f=ad
W=ac
e=h
goto r
}
l=h
a:aV= *_i32(a,uint32(l0)+20)
ae=1
af=aV+ae
*_i32(a,uint32(l0)+20)=af
aW= *_i32(a,uint32(l0)+56)
ag=aW+ae
aX= *_i32(a,uint32(l0)+60)
if ag!=aX{goto y
}
ah=0
z: *_i32(a,uint32(l0)+56)=ah
ai=(l-l1)>>3
aY= *_i32(a,uint32(l0)+16)
if aY+af!= -1{E=ai
goto g
}
aj=ai
goto f
i:z=2
A=L
goto b
e: *_i32(a,uint32(l1))=q
P=1
*_i32(a,uint32(l1)+4)=o-P
if q!=c{z=q
A=P
goto b
}
goto k
l:S=R
goto m
s:X=p
goto t
u:s=d
h=e
goto c
v:s=d
h=e
goto c
x:s=d
h=e
goto c
y:ah=ag
goto z
n:a1= *_i32(a,uint32(l0)+48)
t=a1
ak=0
A:al= *_i32(a,uint32(t))
am=al-D
if uint32(am)<=uint32(al){goto B
}
an=0
C: *_i32(a,uint32(t))=an
ao=ak+1
a2= *_i32(a,uint32(l0)+84)
if uint32(ao)<uint32(a2){t=t+4
ak=ao
goto A
}
goto o
B:an=am
goto C
p:a4= *_i32(a,uint32(l0)+52)
u=a4
ap=0
D:aq= *_i32(a,uint32(u))
ar=aq-D
if uint32(ar)<=uint32(aq){goto E
}
as=0
F: *_i32(a,uint32(u))=as
at=ap+1
a5= *_i32(a,uint32(l0)+88)
if uint32(at)<uint32(a5){u=u+4
ap=at
goto D
}
goto q
E:as=ar
goto F
}
func Fn37650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d4,bt,d5,d6,bI,cp,d7,cq,d8,bJ,cr,d9,ea,bK,cs,eb int32
var ec,bL,ct,ed,ee,bM,cu,ef,eg,bN,cv,eh,ei,bO,cw,cx int32
var ej,ek,bP,x,y,w,cy,cz,bu,el,bv,cA,aO,em,cB,cC int32
var en,cD,eo,cE,ep,bw,eq,er,es,et,cF,bQ,cG,cH,bx,aP int32
var bb,eu,ev,cI,cJ,bR,cK,by,bS,cL,ew,ex,cM,bz,ey,cN int32
var cO,ez,cP,cQ,bT,cR,cS,cT,cU,bU,cV,cW,aL,aQ,cX,bV int32
var eA,bA,bW,bX,cY,ai,aj,cZ,bY,bB,eB,c0,c1,aR,c2,bZ int32
var f,g,b,c3,c4,C,bC,bc,h,i,j,c5,z,bD,aS,k int32
var l,n,D,b0,c6,c7,ak,c8,E,b1,c9,al,da,F,b2,db int32
var am,dc,G,b3,dd,an,de,H,b4,df,ao,dg,I,b5,dh,ap int32
var di,J,b6,dj,aq,dk,K,b7,dl,ar,dm,L,b8,dn,as,do int32
var N,b9,dp,at,dq,O,ca,dr,au,ds,P,cb,dt,av,du,Q int32
var cc,dv,aw,dw,aM,cd,dx,aT,dy,bd,ce,dz,be,dA,R,A int32
var dB,aU,bE,e,dC,bf,bF,bg,bh,aV,aW,aX,S,aY,aZ,T int32
var bi,bj,bk,bl,dD,bm,bn,dE,o,c,p,q,d,r,U,dF int32
var eC,s,t,u,dG,v,V,a0,eD,ax,dH,W,a1,eE,ay,dI int32
var X,a2,eF,az,dJ,Y,a3,eG,aA,dK,Z,a4,eH,aB,dL,aa int32
var a5,eI,aC,dM,ab,a6,eJ,aD,dN,ac,a7,eK,aE,dO,ad,bo int32
var eL,aF,dP,ae,bp,eM,aG,dQ,af,bq,eN,aH,dR,ag,br,eO int32
var aI,dS,B,bs,eP,ah,dT,aJ,dU,eQ,aN,dV,a8,dW,eR,a9 int32
var dX,dY,dZ,d0 int32
var eS,bG,eT,eU,cf,eV,eW,cg,eX,eY,ch,eZ,e0,ba,ci,e1 int64
var e2,e3,e4,d1,d2,bH,e5,e6,cj,e7,e8,ck,e9,fa,cl,fb int64
var fc,cm,fd,fe,cn,ff,fg,co,fh,fi,aK,fj,d3 int64
switch l1-1{case 0:goto f
default:case 3:goto g
case 9:goto h
}
i:return
h:if l3!=0{goto j
}
k:goto i
g:eS= *_i64(a,uint32(l0)+64)
bG=eS^ -1
if 5<=uint32(l3){goto l
}
ai=l2
aj=l3
bH=bG
m:if aj==0{aK=bH
goto b
}
e5=int64(*_u8(a,uint32(ai)))
e6= *_i64(a,uint32(base.I32_wrap_i64(e5^bH&255)<<3)+uint32(_consts[178]))
cj=e6^int64(uint64(bH)>>8)
if aj==1{aK=cj
goto b
}
e7=int64(*_u8(a,uint32(ai)+1))
e8= *_i64(a,uint32(base.I32_wrap_i64(e7^cj&255)<<3)+uint32(_consts[178]))
ck=e8^int64(uint64(cj)>>8)
if aj==2{aK=ck
goto b
}
e9=int64(*_u8(a,uint32(ai)+2))
cZ=3
fa= *_i64(a,uint32(base.I32_wrap_i64(e9^ck&255)<<(uint(cZ)%32))+uint32(_consts[178]))
cl=fa^int64(uint64(ck)>>8)
if aj==cZ{aK=cl
goto b
}
fb=int64(*_u8(a,uint32(ai)+3))
fc= *_i64(a,uint32(base.I32_wrap_i64(fb^cl&255)<<3)+uint32(_consts[178]))
cm=fc^int64(uint64(cl)>>8)
if aj==4{aK=cm
goto b
}
fd=int64(*_u8(a,uint32(ai)+4))
fe= *_i64(a,uint32(base.I32_wrap_i64(fd^cm&255)<<3)+uint32(_consts[178]))
cn=fe^int64(uint64(cm)>>8)
if aj==5{aK=cn
goto b
}
ff=int64(*_u8(a,uint32(ai)+5))
fg= *_i64(a,uint32(base.I32_wrap_i64(ff^cn&255)<<3)+uint32(_consts[178]))
co=fg^int64(uint64(cn)>>8)
if aj==6{aK=co
goto b
}
fh=int64(*_u8(a,uint32(ai)+6))
fi= *_i64(a,uint32(base.I32_wrap_i64(fh^co&255)<<3)+uint32(_consts[178]))
aK=fi^int64(uint64(co)>>8)
b: *_i64(a,uint32(l0)+64)=aK^ -1
return
f:d4= *_i32(a,uint32(l0)+64)
bt=d4^ -1
if 9<=uint32(l3){goto n
}
bx=l2
aP=l3
bb=bt
o:if aP==0{bT=bb
goto d
}
if aP&1!=0{goto p
}
cJ=bx
bR=bb
cK=aP
q:if aP==1{bT=bR
goto d
}
by=cJ
bS=bR
cL=cK
r:ew=int32(*_u8(a,uint32(by+1)))
ex=int32(*_u8(a,uint32(by)))
cM=255
bz=2
ey= *_i32(a,uint32((ex^bS&cM)<<(uint(bz)%32))+uint32(_consts[169]))
cN=8
cO=ey^int32(uint32(bS)>>(uint(cN)%32))
ez= *_i32(a,uint32((ew^cO&cM)<<(uint(bz)%32))+uint32(_consts[169]))
cP=ez^int32(uint32(cO)>>(uint(cN)%32))
cQ=cL-bz
if cQ!=0{by=by+bz
bS=cP
cL=cQ
goto r
}
bT=cP
d: *_i32(a,uint32(l0)+64)=bT^ -1
return
n:if l2&7==0{goto s
}
d5=int32(*_u8(a,uint32(l2)))
d6= *_i32(a,uint32((d5^bt&255)<<2)+uint32(_consts[169]))
bI=d6^int32(uint32(bt)>>8)
cp=l2+1
if cp&7==0{goto t
}
d7=int32(*_u8(a,uint32(l2)+1))
cq=2
d8= *_i32(a,uint32((d7^bI&255)<<(uint(cq)%32))+uint32(_consts[169]))
bJ=d8^int32(uint32(bI)>>8)
cr=l2+cq
if cr&7==0{goto u
}
d9=int32(*_u8(a,uint32(l2)+2))
ea= *_i32(a,uint32((d9^bJ&255)<<2)+uint32(_consts[169]))
bK=ea^int32(uint32(bJ)>>8)
cs=l2+3
if cs&7==0{goto v
}
eb=int32(*_u8(a,uint32(l2)+3))
ec= *_i32(a,uint32((eb^bK&255)<<2)+uint32(_consts[169]))
bL=ec^int32(uint32(bK)>>8)
ct=l2+4
if ct&7==0{goto w
}
ed=int32(*_u8(a,uint32(l2)+4))
ee= *_i32(a,uint32((ed^bL&255)<<2)+uint32(_consts[169]))
bM=ee^int32(uint32(bL)>>8)
cu=l2+5
if cu&7==0{goto x
}
ef=int32(*_u8(a,uint32(l2)+5))
eg= *_i32(a,uint32((ef^bM&255)<<2)+uint32(_consts[169]))
bN=eg^int32(uint32(bM)>>8)
cv=l2+6
if cv&7==0{goto y
}
eh=int32(*_u8(a,uint32(l2)+6))
ei= *_i32(a,uint32((eh^bN&255)<<2)+uint32(_consts[169]))
bO=ei^int32(uint32(bN)>>8)
cw=7
cx=l2+cw
if cx&cw==0{goto z
}
ej=int32(*_u8(a,uint32(l2)+7))
ek= *_i32(a,uint32((ej^bO&255)<<2)+uint32(_consts[169]))
bP=8
x=l3-bP
y=ek^int32(uint32(bO)>>(uint(bP)%32))
w=l2+bP
a:cy=x& -8
if cy!=0{goto A
}
cG=y
cH=w
B:bx=cH
aP=x&7
bb=cG
goto o
s:x=l3
y=bt
w=l2
goto a
t:x=l3-1
y=bI
w=cp
goto a
u:x=l3-2
y=bJ
w=cr
goto a
v:x=l3-3
y=bK
w=cs
goto a
w:x=l3-4
y=bL
w=ct
goto a
x:x=l3-5
y=bM
w=cu
goto a
y:x=l3-6
y=bN
w=cv
goto a
z:x=l3-7
y=bO
w=cx
goto a
A:cz=y
bu=w
C:el= *_i32(a,uint32(bu))
bv=el^cz
cA=6
aO=1020
em= *_i32(a,uint32(int32(uint32(bv)>>(uint(cA)%32))&aO)+uint32(_consts[170]))
cB=255
cC=2
en= *_i32(a,uint32(bv&cB<<(uint(cC)%32))+uint32(_consts[171]))
cD=14
eo= *_i32(a,uint32(int32(uint32(bv)>>(uint(cD)%32))&aO)+uint32(_consts[172]))
cE=22
ep= *_i32(a,uint32(int32(uint32(bv)>>(uint(cE)%32))&aO)+uint32(_consts[173]))
bw= *_i32(a,uint32(bu+4))
eq= *_i32(a,uint32(bw&cB<<(uint(cC)%32))+uint32(_consts[174]))
er= *_i32(a,uint32(int32(uint32(bw)>>(uint(cA)%32))&aO)+uint32(_consts[175]))
es= *_i32(a,uint32(int32(uint32(bw)>>(uint(cD)%32))&aO)+uint32(_consts[176]))
et= *_i32(a,uint32(int32(uint32(bw)>>(uint(cE)%32))&aO)+uint32(_consts[169]))
cF=em^en^eo^ep^eq^er^es^et
bQ=bu+8
if uint32(bQ)<uint32(cy+w){cz=cF
bu=bQ
goto C
}
cG=cF
cH=bQ
goto B
p:eu=int32(*_u8(a,uint32(bx)))
ev= *_i32(a,uint32((eu^bb&255)<<2)+uint32(_consts[169]))
cI=1
cJ=bx+cI
bR=ev^int32(uint32(bb)>>8)
cK=aP-cI
goto q
l:if l2&3==0{goto D
}
eT=int64(*_u8(a,uint32(l2)))
cR=3
eU= *_i64(a,uint32(base.I32_wrap_i64(eT^bG&255)<<(uint(cR)%32))+uint32(_consts[178]))
cf=eU^int64(uint64(bG)>>8)
cS=l2+1
if cS&cR==0{goto E
}
eV=int64(*_u8(a,uint32(l2)+1))
cT=3
eW= *_i64(a,uint32(base.I32_wrap_i64(eV^cf&255)<<(uint(cT)%32))+uint32(_consts[178]))
cg=eW^int64(uint64(cf)>>8)
cU=l2+2
if cU&cT==0{goto F
}
eX=int64(*_u8(a,uint32(l2)+2))
bU=3
eY= *_i64(a,uint32(base.I32_wrap_i64(eX^cg&255)<<(uint(bU)%32))+uint32(_consts[178]))
ch=eY^int64(uint64(cg)>>8)
cV=l2+bU
if cV&bU==0{goto G
}
eZ=int64(*_u8(a,uint32(l2)+3))
e0= *_i64(a,uint32(base.I32_wrap_i64(eZ^ch&255)<<3)+uint32(_consts[178]))
cW=4
aL=l2+cW
aQ=l3-cW
ba=e0^int64(uint64(ch)>>8)
c:cX=aQ& -4
if cX!=0{goto H
}
cY=aL
d2=ba
I:ai=cY
aj=aQ&3
bH=d2
goto m
D:aL=l2
aQ=l3
ba=bG
goto c
E:aL=cS
aQ=l3-1
ba=cf
goto c
F:aL=cU
aQ=l3-2
ba=cg
goto c
G:aL=cV
aQ=l3-3
ba=ch
goto c
H:bV=aL
ci=ba
J:eA= *_i32(a,uint32(bV))
bA=eA^base.I32_wrap_i64(ci)
e1= *_i64(a,uint32(bA&255<<3)+uint32(_consts[179]))
bW=2040
e2= *_i64(a,uint32(int32(uint32(bA)>>5)&bW)+uint32(_consts[180]))
e3= *_i64(a,uint32(int32(uint32(bA)>>13)&bW)+uint32(_consts[181]))
e4= *_i64(a,uint32(int32(uint32(bA)>>21)&bW)+uint32(_consts[178]))
d1=e1^int64(uint64(ci)>>32)^e2^e3^e4
bX=bV+4
if uint32(bX)<uint32(aL+cX){bV=bX
ci=d1
goto J
}
cY=bX
d2=d1
goto I
j:bY=l2
bB=l3
K:eB= *_i32(a,uint32(l0)+96)
c0=eB&63
c1=64-c0
if uint32(c1)<uint32(bB){goto L
}
aR=bB
M:if aR!=0{goto N
}
O:fj= *_i64(a,uint32(l0)+96)
d3=fj+base.I64_extend_i32_u(aR)
*_i64(a,uint32(l0)+96)=d3
c2=bB-aR
if d3&63==0{goto P
}
e:if c2!=0{bY=aR+bY
bB=c2
goto K
}
goto k
L:aR=c1
goto M
N:base.MemoryCopy(m,l0+c0,bY,aR)
goto O
P:bZ= *_i32(a,uint32(l0))
f=16
g= -16711936
b=8
c3=int32(uint32((bZ^base.I32_rotr(bZ,f))&g)>>(uint(b)%32))^base.I32_rotr(bZ,b)
c4= *_i32(a,uint32(l0)+92)
C= *_i32(a,uint32(l0)+80)
bC= *_i32(a,uint32(l0)+88)
bc= *_i32(a,uint32(l0)+84)
h=18
i=27
j=26
c5=c3+(c4+(C&(bC^bc)^bC)+base.I32_rotl(base.I32_rotl(base.I32_rotl(C,h)^C,i)^C,j))+1116352408
z= *_i32(a,uint32(l0)+64)
bD= *_i32(a,uint32(l0)+72)
aS= *_i32(a,uint32(l0)+68)
k=23
l=21
n=30
D=c5+(z&(bD^aS)+aS&bD+base.I32_rotl(base.I32_rotl(base.I32_rotl(z,k)^z,l)^z,n))
b0= *_i32(a,uint32(l0)+4)
c6=int32(uint32((b0^base.I32_rotr(b0,f))&g)>>(uint(b)%32))^base.I32_rotr(b0,b)
c7= *_i32(a,uint32(l0)+76)
ak=c5+c7
c8=bC+c6+(ak&(C^bc)^bc)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ak,h)^ak,i)^ak,j)+1899447441
E=D&(z^aS)+z&aS+base.I32_rotl(base.I32_rotl(base.I32_rotl(D,k)^D,l)^D,n)+c8
b1= *_i32(a,uint32(l0)+8)
c9=int32(uint32((b1^base.I32_rotr(b1,f))&g)>>(uint(b)%32))^base.I32_rotr(b1,b)
al=c8+bD
da=bc+c9+(al&(ak^C)^C)+base.I32_rotl(base.I32_rotl(base.I32_rotl(al,h)^al,i)^al,j)-1245643825
F=E&(D^z)+D&z+base.I32_rotl(base.I32_rotl(base.I32_rotl(E,k)^E,l)^E,n)+da
b2= *_i32(a,uint32(l0)+12)
db=int32(uint32((b2^base.I32_rotr(b2,f))&g)>>(uint(b)%32))^base.I32_rotr(b2,b)
am=da+aS
dc=C+db+(am&(al^ak)^ak)+base.I32_rotl(base.I32_rotl(base.I32_rotl(am,h)^am,i)^am,j)-373957723
G=F&(E^D)+E&D+base.I32_rotl(base.I32_rotl(base.I32_rotl(F,k)^F,l)^F,n)+dc
b3= *_i32(a,uint32(l0)+16)
dd=int32(uint32((b3^base.I32_rotr(b3,f))&g)>>(uint(b)%32))^base.I32_rotr(b3,b)
an=dc+z
de=dd+ak+(an&(al^am)^al)+base.I32_rotl(base.I32_rotl(base.I32_rotl(an,h)^an,i)^an,j)+961987163
H=G&(E^F)+E&F+base.I32_rotl(base.I32_rotl(base.I32_rotl(G,k)^G,l)^G,n)+de
b4= *_i32(a,uint32(l0)+20)
df=int32(uint32((b4^base.I32_rotr(b4,f))&g)>>(uint(b)%32))^base.I32_rotr(b4,b)
ao=D+de
dg=df+al+(ao&(am^an)^am)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ao,h)^ao,i)^ao,j)+1508970993
I=H&(F^G)+F&G+base.I32_rotl(base.I32_rotl(base.I32_rotl(H,k)^H,l)^H,n)+dg
b5= *_i32(a,uint32(l0)+24)
dh=int32(uint32((b5^base.I32_rotr(b5,f))&g)>>(uint(b)%32))^base.I32_rotr(b5,b)
ap=E+dg
di=dh+am+(ap&(ao^an)^an)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ap,h)^ap,i)^ap,j)-1841331548
J=I&(H^G)+H&G+base.I32_rotl(base.I32_rotl(base.I32_rotl(I,k)^I,l)^I,n)+di
b6= *_i32(a,uint32(l0)+28)
dj=int32(uint32((b6^base.I32_rotr(b6,f))&g)>>(uint(b)%32))^base.I32_rotr(b6,b)
aq=F+di
dk=dj+an+(aq&(ao^ap)^ao)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aq,h)^aq,i)^aq,j)-1424204075
K=J&(H^I)+H&I+base.I32_rotl(base.I32_rotl(base.I32_rotl(J,k)^J,l)^J,n)+dk
b7= *_i32(a,uint32(l0)+32)
dl=int32(uint32((b7^base.I32_rotr(b7,f))&g)>>(uint(b)%32))^base.I32_rotr(b7,b)
ar=G+dk
dm=dl+ao+(ar&(ap^aq)^ap)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ar,h)^ar,i)^ar,j)-670586216
L=K&(J^I)+J&I+base.I32_rotl(base.I32_rotl(base.I32_rotl(K,k)^K,l)^K,n)+dm
b8= *_i32(a,uint32(l0)+36)
dn=int32(uint32((b8^base.I32_rotr(b8,f))&g)>>(uint(b)%32))^base.I32_rotr(b8,b)
as=H+dm
do=dn+ap+(as&(ar^aq)^aq)+base.I32_rotl(base.I32_rotl(base.I32_rotl(as,h)^as,i)^as,j)+310598401
N=L&(J^K)+J&K+base.I32_rotl(base.I32_rotl(base.I32_rotl(L,k)^L,l)^L,n)+do
b9= *_i32(a,uint32(l0)+40)
dp=int32(uint32((b9^base.I32_rotr(b9,f))&g)>>(uint(b)%32))^base.I32_rotr(b9,b)
at=I+do
dq=dp+aq+(at&(ar^as)^ar)+base.I32_rotl(base.I32_rotl(base.I32_rotl(at,h)^at,i)^at,j)+607225278
O=N&(K^L)+K&L+base.I32_rotl(base.I32_rotl(base.I32_rotl(N,k)^N,l)^N,n)+dq
ca= *_i32(a,uint32(l0)+44)
dr=int32(uint32((ca^base.I32_rotr(ca,f))&g)>>(uint(b)%32))^base.I32_rotr(ca,b)
au=J+dq
ds=dr+ar+(au&(as^at)^as)+base.I32_rotl(base.I32_rotl(base.I32_rotl(au,h)^au,i)^au,j)+1426881987
P=O&(N^L)+N&L+base.I32_rotl(base.I32_rotl(base.I32_rotl(O,k)^O,l)^O,n)+ds
cb= *_i32(a,uint32(l0)+48)
dt=int32(uint32((cb^base.I32_rotr(cb,f))&g)>>(uint(b)%32))^base.I32_rotr(cb,b)
av=K+ds
du=dt+as+(av&(au^at)^at)+base.I32_rotl(base.I32_rotl(base.I32_rotl(av,h)^av,i)^av,j)+1925078388
Q=P&(N^O)+N&O+base.I32_rotl(base.I32_rotl(base.I32_rotl(P,k)^P,l)^P,n)+du
cc= *_i32(a,uint32(l0)+52)
dv=int32(uint32((cc^base.I32_rotr(cc,f))&g)>>(uint(b)%32))^base.I32_rotr(cc,b)
aw=L+du
dw=dv+at+(aw&(au^av)^au)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aw,h)^aw,i)^aw,j)-2132889090
aM=Q&(P^O)+P&O+base.I32_rotl(base.I32_rotl(base.I32_rotl(Q,k)^Q,l)^Q,n)+dw
cd= *_i32(a,uint32(l0)+56)
dx=int32(uint32((cd^base.I32_rotr(cd,f))&g)>>(uint(b)%32))^base.I32_rotr(cd,b)
aT=N+dw
dy=dx+au+(aT&(aw^av)^av)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aT,h)^aT,i)^aT,j)-1680079193
bd=aM&(P^Q)+P&Q+base.I32_rotl(base.I32_rotl(base.I32_rotl(aM,k)^aM,l)^aM,n)+dy
ce= *_i32(a,uint32(l0)+60)
dz=int32(uint32((ce^base.I32_rotr(ce,f))&g)>>(uint(b)%32))^base.I32_rotr(ce,b)
be=O+dy
dA=dz+av+(be&(aw^aT)^aw)+base.I32_rotl(base.I32_rotl(base.I32_rotl(be,h)^be,i)^be,j)-1046744716
R=P+dA
A=bd&(Q^aM)+Q&aM+base.I32_rotl(base.I32_rotl(base.I32_rotl(bd,k)^bd,l)^bd,n)+dA
dB=Q
aU=bd
bE=aM
e=26772960
dC=aw
bf=be
bF=aT
bg=dj
bh=dl
aV=dp
aW=dr
aX=dv
S=dx
aY=dn
aZ=dt
T=dz
bi=dd
bj=df
bk=dh
bl=c6
dD=c3
bm=c9
bn=db
dE=0
Q:o=3
c=21
p=25
q=10
d=30
r=15
U=int32(uint32(bl)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bl,c)^bl,p)+dD+aY+(int32(uint32(S)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(S,d)^S,r))
dF=e- -64
eC= *_i32(a,uint32(dF))
s=18
t=27
u=26
dG=U+(eC+((bf^bF)&R^bF+dC+base.I32_rotl(base.I32_rotl(base.I32_rotl(R,s)^R,t)^R,u)))
v=23
V=dG+((aU^bE)&A+aU&bE+base.I32_rotl(base.I32_rotl(base.I32_rotl(A,v)^A,c)^A,d))
a0=int32(uint32(bm)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bm,c)^bm,p)+bl+aV+(int32(uint32(T)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(T,d)^T,r))
eD= *_i32(a,uint32(e+68))
ax=dB+dG
dH=a0+(eD+bF)+(ax&(R^bf)^bf)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ax,s)^ax,t)^ax,u)
W=V&(A^aU)+A&aU+base.I32_rotl(base.I32_rotl(base.I32_rotl(V,v)^V,c)^V,d)+dH
a1=int32(uint32(bn)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bn,c)^bn,p)+bm+aW+(int32(uint32(U)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(U,d)^U,r))
eE= *_i32(a,uint32(e+72))
ay=bE+dH
dI=a1+(eE+bf)+(ay&(R^ax)^R)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ay,s)^ay,t)^ay,u)
X=W&(A^V)+A&V+base.I32_rotl(base.I32_rotl(base.I32_rotl(W,v)^W,c)^W,d)+dI
a2=int32(uint32(bi)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bi,c)^bi,p)+bn+aZ+(int32(uint32(a0)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a0,d)^a0,r))
eF= *_i32(a,uint32(e+76))
az=aU+dI
dJ=a2+(eF+R)+(az&(ax^ay)^ax)+base.I32_rotl(base.I32_rotl(base.I32_rotl(az,s)^az,t)^az,u)
Y=X&(W^V)+W&V+base.I32_rotl(base.I32_rotl(base.I32_rotl(X,v)^X,c)^X,d)+dJ
a3=int32(uint32(bj)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bj,c)^bj,p)+bi+aX+(int32(uint32(a1)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a1,d)^a1,r))
eG= *_i32(a,uint32(e+80))
aA=dJ+A
dK=a3+(ax+eG)+(aA&(az^ay)^ay)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aA,s)^aA,t)^aA,u)
Z=Y&(W^X)+W&X+base.I32_rotl(base.I32_rotl(base.I32_rotl(Y,v)^Y,c)^Y,d)+dK
a4=int32(uint32(bk)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bk,c)^bk,p)+bj+S+(int32(uint32(a2)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a2,d)^a2,r))
eH= *_i32(a,uint32(e+84))
aB=dK+V
dL=a4+eH+ay+(aB&(aA^az)^az)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aB,s)^aB,t)^aB,u)
aa=Z&(Y^X)+Y&X+base.I32_rotl(base.I32_rotl(base.I32_rotl(Z,v)^Z,c)^Z,d)+dL
a5=int32(uint32(bg)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bg,c)^bg,p)+bk+T+(int32(uint32(a3)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a3,d)^a3,r))
eI= *_i32(a,uint32(e+88))
aC=W+dL
dM=a5+eI+az+(aC&(aA^aB)^aA)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aC,s)^aC,t)^aC,u)
ab=aa&(Z^Y)+Z&Y+base.I32_rotl(base.I32_rotl(base.I32_rotl(aa,v)^aa,c)^aa,d)+dM
a6=int32(uint32(bh)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(bh,c)^bh,p)+bg+U+(int32(uint32(a4)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a4,d)^a4,r))
eJ= *_i32(a,uint32(e+92))
aD=X+dM
dN=a6+eJ+aA+(aD&(aB^aC)^aB)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aD,s)^aD,t)^aD,u)
ac=ab&(aa^Z)+aa&Z+base.I32_rotl(base.I32_rotl(base.I32_rotl(ab,v)^ab,c)^ab,d)+dN
a7=int32(uint32(aY)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(aY,c)^aY,p)+bh+a0+(int32(uint32(a5)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a5,d)^a5,r))
eK= *_i32(a,uint32(e+96))
aE=Y+dN
dO=a7+eK+aB+(aE&(aD^aC)^aC)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aE,s)^aE,t)^aE,u)
ad=ac&(aa^ab)+aa&ab+base.I32_rotl(base.I32_rotl(base.I32_rotl(ac,v)^ac,c)^ac,d)+dO
bo=int32(uint32(aV)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(aV,c)^aV,p)+aY+a1+(int32(uint32(a6)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a6,d)^a6,r))
eL= *_i32(a,uint32(e+100))
aF=Z+dO
dP=bo+eL+aC+(aF&(aD^aE)^aD)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aF,s)^aF,t)^aF,u)
ae=ad&(ab^ac)+ab&ac+base.I32_rotl(base.I32_rotl(base.I32_rotl(ad,v)^ad,c)^ad,d)+dP
bp=int32(uint32(aW)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(aW,c)^aW,p)+aV+a2+(int32(uint32(a7)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(a7,d)^a7,r))
eM= *_i32(a,uint32(e+104))
aG=aa+dP
dQ=bp+eM+aD+(aG&(aE^aF)^aE)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aG,s)^aG,t)^aG,u)
af=ae&(ad^ac)+ad&ac+base.I32_rotl(base.I32_rotl(base.I32_rotl(ae,v)^ae,c)^ae,d)+dQ
bq=int32(uint32(aZ)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(aZ,c)^aZ,p)+aW+a3+(int32(uint32(bo)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(bo,d)^bo,r))
eN= *_i32(a,uint32(e+108))
aH=ab+dQ
dR=bq+eN+aE+(aH&(aG^aF)^aF)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aH,s)^aH,t)^aH,u)
ag=af&(ae^ad)+ae&ad+base.I32_rotl(base.I32_rotl(base.I32_rotl(af,v)^af,c)^af,d)+dR
br=int32(uint32(aX)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(aX,c)^aX,p)+aZ+a4+(int32(uint32(bp)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(bp,d)^bp,r))
eO= *_i32(a,uint32(e+112))
aI=dR+ac
dS=br+eO+aF+(aI&(aG^aH)^aG)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aI,s)^aI,t)^aI,u)
B=ag&(af^ae)+af&ae+base.I32_rotl(base.I32_rotl(base.I32_rotl(ag,v)^ag,c)^ag,d)+dS
bs=int32(uint32(S)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(S,c)^S,p)+aX+a5+(int32(uint32(bq)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(bq,d)^bq,r))
eP= *_i32(a,uint32(e+116))
ah=ad+dS
dT=bs+eP+aG+(ah&(aH^aI)^aH)+base.I32_rotl(base.I32_rotl(base.I32_rotl(ah,s)^ah,t)^ah,u)
aJ=B&(af^ag)+af&ag+base.I32_rotl(base.I32_rotl(base.I32_rotl(B,v)^B,c)^B,d)+dT
dU=int32(uint32(T)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(T,c)^T,p)+S+a6+(int32(uint32(br)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(br,d)^br,r))
eQ= *_i32(a,uint32(e+120))
aN=ae+dT
dV=dU+eQ+aH+(aN&(ah^aI)^aI)+base.I32_rotl(base.I32_rotl(base.I32_rotl(aN,s)^aN,t)^aN,u)
a8=aJ&(B^ag)+B&ag+base.I32_rotl(base.I32_rotl(base.I32_rotl(aJ,v)^aJ,c)^aJ,d)+dV
dW=int32(uint32(U)>>(uint(o)%32))^base.I32_rotl(base.I32_rotl(U,c)^U,p)+T+a7+(int32(uint32(bs)>>(uint(q)%32))^base.I32_rotl(base.I32_rotl(bs,d)^bs,r))
eR= *_i32(a,uint32(e+124))
a9=af+dV
dX=dW+eR+aI+(a9&(ah^aN)^ah)+base.I32_rotl(base.I32_rotl(base.I32_rotl(a9,s)^a9,t)^a9,u)
dY=a8&(B^aJ)+B&aJ+base.I32_rotl(base.I32_rotl(base.I32_rotl(a8,v)^a8,c)^a8,d)+dX
dZ=dX+ag
d0=dE+16
if uint32(d0)<48{R=dZ
A=dY
dB=B
aU=a8
bE=aJ
e=dF
dC=ah
bf=a9
bF=aN
bg=a6
bh=a7
aV=bp
aW=bq
aX=bs
S=dU
aY=bo
aZ=br
T=dW
bi=a3
bj=a4
bk=a5
bl=a0
dD=U
bm=a1
bn=a2
dE=d0
goto Q
}
*_i32(a,uint32(l0)+92)=ah+c4
*_i32(a,uint32(l0)+88)=aN+bC
*_i32(a,uint32(l0)+84)=a9+bc
*_i32(a,uint32(l0)+80)=dZ+C
*_i32(a,uint32(l0)+76)=B+c7
*_i32(a,uint32(l0)+72)=aJ+bD
*_i32(a,uint32(l0)+68)=a8+aS
*_i32(a,uint32(l0)+64)=dY+z
goto e
goto e
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
