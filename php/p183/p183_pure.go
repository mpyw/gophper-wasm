//go:build !arm64 && !amd64

package p183
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p182"
"unsafe"
)
func Fn216(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,w,b,x,k,y,c,z,A,l,n,B,o,d,C,p int32
var q,D,E,e,F,r,G,s,t,f,g,h,i,H,u,v int32
var I,J,K,L int32
j=0
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x!=2{goto d
}
c=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto e
}
l=1
n=Fn11520(m,c,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n!=0{o=n
goto b
}
f=9
g=c
h=l
i=4
c:Fn11503(m,f,h,0,i,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f:m.G0=b+16
return
g:u= *(*int32)(unsafe.Add(a,_consts[0]))
if u!=0{goto h
}
v=10236884
i:I=Fn352(m,o+20,r,b+12,v)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+12)
Fn215(m,l1,I,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto f
d:k=2
Fn11502(m,k,k)
a=m.M
y=m.ExcPending
if y==0{f=1
g=j
h=j
i=0
goto c
}
a:return
b:d=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C!=6{goto j
}
E= *_i32(a,uint32(d))
e=E
k:F= *_i32(a,uint32(e)+16)
r=e+20
G=Fn37997(m,r)
a=m.M
if F==G{goto g
}
s=2
t=9
l:f=t
g=d
h=s
i=16
goto c
e:A= *_i32(a,uint32(c))
o=A
goto b
j:p=2
q=Fn11520(m,d,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q!=0{e=q
goto k
}
s=p
t=9
goto l
h:v=u
goto i
}
func Fn884(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,ad,b,n,z,ae,o,p,af,A,ag,ah,B,C,D,E int32
var ai,g,F,q,aj,ak,al,r,am,an,G,ao,H,I,d,i int32
var ap,aq,e,J,K,ar,as,L,at,au,av,aw,c,ax,ay,az int32
var N,s,j,aA,t,u,h,O,v,P,Q,R,w,aB,S,T int32
var U,aC,f,aD,aE,aF,aG,V,aH,W,aI,X,aJ,aK,aL,aM int32
var Y,Z,aN int32
var aO,aP,aa,aQ,ab,x,ac,y,k,aR,aS int64
_,_=aD,aF
l=0
ad=m.G0
b=ad-32
m.G0=b
*_i64(a,uint32(b)+16)=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto j
}
if n==1{g=l
goto d
}
o=l0- -64
if n!=3{g=o
goto d
}
p=l0+80
af=int32(*_u8(a,uint32(l0)+88))
if af==4{goto k
}
A=3
ag=Fn11526(m,p,b+16,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{g=o
goto d
}
B=9
C=p
D=A
l:E=0
Fn11503(m,B,D,E,E,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=b+32
return
d:F= *(*int32)(unsafe.Add(a,_consts[1]))
if F!=0{goto m
}
n:al=int32(*_u8(a,uint32(l0)+56))
switch al-6{case 0:goto o
case 1:goto p
default:}
Z=0
Fn10898(m,Z,2,9448949,Z)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:z=1
Fn11502(m,z,3)
a=m.M
ae=m.ExcPending
if ae==0{B=z
C=0
D=l
goto l
}
a:return
k:aO= *_i64(a,uint32(p))
*_i64(a,uint32(b)+16)=aO
g=o
goto d
m:q= *(*int32)(unsafe.Add(a,_consts[2]))
if q==0{goto g
}
aj= *_i32(a,uint32(q)+12)
if aj!=0{goto g
}
ak=Fn874(m,F)
a=m.M
*_i32(a,uint32(q)+12)=ak
g:goto n
o:if g==0{goto q
}
aJ= *(*int32)(unsafe.Add(a,_consts[2]))
aK= *_i32(a,uint32(l0)+48)
aS= *_i64(a,uint32(b)+16)
aL=Fn904(m,aJ,aK,g,aS,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto r
}
Y=2
s: *_i32(a,uint32(l1)+8)=Y
goto b
p:r= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))= -1
am=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=am
G= *_i32(a,uint32(r)+20)
if G==0{goto b
}
ao= *_i32(a,uint32(r)+16)
H=0
I=G
d=ao
i=l
t:ap=int32(*_u8(a,uint32(r)+8))
if ap&4!=0{goto u
}
aq= *_i32(a,uint32(d)+24)
aP= *_i64(a,uint32(d)+16)
e=aq
J=i
aa=aP
K=d+32
v:ar=int32(*_u8(a,uint32(d)+8))
switch ar{case 0:goto e
default:L=d
case 10:goto w
}
x:if e!=0{goto y
}
av=Fn13647(m,aa)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=av
h:ax= *(*int32)(unsafe.Add(a,_consts[2]))
aQ= *_i64(a,uint32(b)+16)
ay=Fn904(m,ax,c,L,aQ,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto i
}
N= *_i32(a,uint32(l1))
s=int32(*_i8(a,uint32(c)+20))
if 57<s{goto f
}
j= *_i32(a,uint32(c)+16)
if s<=47{goto z
}
A:t=c+20
u=b+24
h=0
O=int32(*_u8(a,uint32(t)))
v=base.B2i32(O==45)
P=t+v
ab=int64(*_i8(a,uint32(P)))
if base.B2i32(1<uint32(j))&base.B2i32(ab==48)!=0{f=h
goto c
}
if 19<j-v{f=h
goto c
}
x=ab-48
*_i64(a,uint32(u))=x
if O==45{goto B
}
Q=1
C:if j!=Q{goto D
}
k=x
E:aC=int32(*_u8(a,uint32(t)))
if aC==45{goto F
}
if k<0{f=h
goto c
}
G:f=1
c:if f==0{goto f
}
aR= *_i64(a,uint32(b)+24)
aD=Fn13300(m,N,aR,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i:V= *_i32(a,uint32(c)+4)
if V&64!=0{goto e
}
aH= *_i32(a,uint32(c))
W=aH-1
*_i32(a,uint32(c))=W
if W!=0{goto e
}
if V&128!=0{goto H
}
Fn11415(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e:X=I-1
if X!=0{H=e
I=X
d=K
i=J
goto t
}
goto b
u:e=H
J=i+1
aa=base.I64_extend_i32_u(i)
K=d+16
goto v
w:as= *_i32(a,uint32(d))
L=as+8
goto x
y:at=int32(*_u8(a,uint32(e)+4))
if at&64!=0{c=e
goto h
}
au= *_i32(a,uint32(e))
*_i32(a,uint32(e))=au+1
c=e
goto h
f:aF=Fn13285(m,N,c,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto i
z:if s!=45{goto f
}
aA=int32(*_u8(a,uint32(c)+21))
if uint32((aA-58)&255)<246{goto f
}
goto A
B:Q=2
goto C
D:R=v^ -1+j
ac=x
w=P+1
I:aB=int32(*_u8(a,uint32(w)))
S=aB-48
if 9<uint32(S&255){f=h
goto c
}
y=ac*10+base.I64_extend_i32_u(S)&255
*_i64(a,uint32(u))=y
T=1
U=R-T
if U!=0{R=U
ac=y
w=w+T
goto I
}
k=y
goto E
F:if k-1<0{f=h
goto c
}
*_i64(a,uint32(u))=0-k
goto G
H:Fn38023(m,c)
a=m.M
goto e
q: *_i32(a,uint32(l1)+8)=2
goto b
r:Y=3
goto s
}
func Fn898(m*base.Module,l0 int32){a:=m.M
var t,O,b,P,Q,u,R,S,T,U,V,W,X,Y,v,c int32
var e,h,i,w,j,Z,k,aa,ab,x,ac,y,z,l,ad,A int32
var B,ae,n,af,C,f,o,p,q,ag,D,E,r,ah,ai,F int32
var aj,G,s,H,I,J,g,K,L,ak,al,am,an,d,ao,ap int32
var N,aq,ar,as,at,au,av int32
_,_=aa,ah
t=0
O=m.G0
b=O-144
m.G0=b
Fn9005(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+128)=8467194
Q=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if Q!=0{goto c
}
u=9065922
d: *_i32(a,uint32(b)+132)=u
Fn9007(m,2,b+128)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+116)=9433067
*_i32(a,uint32(b)+112)=8743810
Fn9007(m,2,b+112)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+100)=9065922
*_i32(a,uint32(b)+96)=8855317
Fn9007(m,2,b+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+84)=9067000
*_i32(a,uint32(b)+80)=8467669
Fn9007(m,2,b+80)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+64)=8806092
V= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+68)=V
Fn9007(m,2,b- -64)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if X==1{goto e
}
*_i32(a,uint32(b)+52)=9065922
*_i32(a,uint32(b)+48)=8467337
Fn9007(m,2,b+48)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b: *_i32(a,uint32(b)+4)=9408680
*_i32(a,uint32(b))=8900688
Fn9007(m,2,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn9008(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn11006(m,l0)
a=m.M
av=m.ExcPending
if av==0{m.G0=b+144
return
}
a:return
c:u=9067000
goto d
e: *_i64(a,uint32(b)+136)=0
Y=27969728
v= *(*int32)(unsafe.Add(a,_consts[5]))
if v!=0{goto f
}
*_i32(a,uint32(b)+20)=8763913
*_i32(a,uint32(b)+16)=8467337
Fn9007(m,2,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
f:c=t
e=v
h=Y
i=t
g:if i!=0{goto h
}
n=Fn37997(m,e)
a=m.M
if c==0{goto i
}
af= *_i32(a,uint32(c)+16)
C=c
f=n
o=af
p=e
j:q=f+o
ag= *_i32(a,uint32(b)+140)
if uint32(q)<uint32(ag){G=C
s=f
H=o
I=p
J=q
goto k
}
D=f
E=p
r=q
l:ah=Fn13743(m,b+136,r,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
F= *_i32(a,uint32(b)+136)
aj= *_i32(a,uint32(F)+16)
G=F
s=D
H=aj
I=E
J=r
k:if s!=0{goto m
}
n:g= *_i32(a,uint32(b)+136)
*_i32(a,uint32(g)+16)=J
K=h+16
L= *_i32(a,uint32(K))
if L!=0{c=g
e=L
h=K
i=i-1
goto g
}
ak= *_i32(a,uint32(g)+16)
al=0
*_u8(a,uint32(g+ak)+20)=uint8(al)
*_i32(a,uint32(b)+32)=8467337
am= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+36)=am+20
Fn9007(m,2,b+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d= *_i32(a,uint32(b)+136)
if d==0{goto b
}
ao=int32(*_u8(a,uint32(d)+4))
if ao&64!=0{goto b
}
ap= *_i32(a,uint32(d))
N=ap-1
*_i32(a,uint32(d))=N
if N!=0{goto b
}
Fn11415(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
h:if c==0{goto o
}
w= *_i32(a,uint32(c)+16)
j=w+2
Z= *_i32(a,uint32(b)+140)
if uint32(j)<uint32(Z){y=c
z=w
l=j
goto p
}
k=j
q:aa=Fn13743(m,b+136,k,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
x= *_i32(a,uint32(b)+136)
ac= *_i32(a,uint32(x)+16)
y=x
z=ac
l=k
p:ad=8236
*_u16(a,uint32(y+z)+20)=uint16(ad)
A= *_i32(a,uint32(b)+136)
*_i32(a,uint32(A)+16)=l
B= *_i32(a,uint32(h))
ae=Fn37997(m,B)
a=m.M
C=A
f=ae
o=l
p=B
goto j
o:k=2
goto q
i:D=n
E=e
r=n
goto l
m:base.MemoryCopy(m,G+H+20,I,s)
goto n
}
func Fn913(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var f,ai,b,F,g,G,i,aj,ak,al,am,an,c,ao,H,I int32
var d,q,ap,r,s,t,J,K,L,u,N,v,O,l,aq,w int32
var n,P,Q,ar,as,at,R,S,T,U,x,V,y,z,W,j int32
var X,au,av,Y,Z,e,h,aa,aw,ax,ay,o,az,aA,aB,ab int32
var ac,A,ad,ae,aC,B,aD,aE,aF int32
var k,af,C,p,ag,aG,aH,aI,aJ,ah,aK,aL,D,aM,aN,aO int64
var E,aP,aQ,aR,aS int64
_,_=au,az
f=0
ai=m.G0
b=ai-208
m.G0=b
F= -1
g=f
G=f
k=0
i=f
k:if F==1{goto l
}
if l0==0{o=f
goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[6]))
if aj==0{goto m
}
n:af= *_i64(a,uint32(l1)+8)
if af==0{goto o
}
p=k
ag=af
p:c= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+4)
aG=int64(*_u32(a,uint32(l0)+16))
aH=base.I64_rem_u_s(ag,aG)
H= *_i32(a,uint32(ao+base.I32_wrap_i64(aH)<<2))
if H==0{goto b
}
aI= *_i64(a,uint32(l1)+8)
I=H
q:d=I+c
aJ= *_i64(a,uint32(d)+96)
if aJ!=aI{goto c
}
q= *_i32(a,uint32(d)+104)
ap= *_i32(a,uint32(l1)+16)
if q!=ap{goto c
}
*_i32(a,uint32(b)+196)=i
*_i32(a,uint32(b)+192)=g
*_i64(a,uint32(b)+200)=p
r=0
if q==r{v=r
goto f
}
s=d+108
t=l1+20
J=q
r:K=int32(*_u8(a,uint32(s)))
L=int32(*_u8(a,uint32(t)))
if K==L{goto s
}
v=K-L
f:if v!=0{goto c
}
ah= *_i64(a,uint32(d)+8)
if ah!=0{goto t
}
u: *_i64(a,uint32(d)+56)=l2
aL= *_i64(a,uint32(c)+24)
D=1
*_i64(a,uint32(c)+24)=aL+D
aM= *_i64(a,uint32(d)+24)
*_i64(a,uint32(d)+24)=aM+D
aN= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+16)=aN+D
l=d
v:aq= *(*int32)(unsafe.Add(a,_consts[6]))
if aq==0{goto w
}
x:if l==0{o=f
goto a
}
au=28089328
av= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=b+16
Y=b+16
Z=b+12
if Z==0{goto y
}
*_i32(a,uint32(Y)+4)=1
*_i32(a,uint32(Y))=Z
e=l
h=av
aa=0
E=p
z:if aa!=0{goto A
}
*_i32(a,uint32(b)+192)=h
*_i32(a,uint32(b)+196)=e
*_i64(a,uint32(b)+200)=E
aw= *_i32(a,uint32(l0)+12)
ax=Fn954(m,l3,e,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto d
}
aP= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e)+16)=aP-1
*(*int32)(unsafe.Add(a,_consts[7]))=h
o=ax
a:m.G0=b+208
return o
B:base.Wasm_trap_unreachable()
for{}
C:goto B
d:aB=int32(m.ExcTag)
aR=int64(m.ExcVals[0])
m.ExcPending=0
if aB==0{goto D
}
m.ExcPending=1
E:return 0
A:az=28089328
*(*int32)(unsafe.Add(a,_consts[7]))=h
aQ= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e)+16)=aQ-1
*(*int32)(unsafe.Add(a,_consts[7]))=h
*_i32(a,uint32(b)+192)=h
*_i32(a,uint32(b)+196)=e
*_i64(a,uint32(b)+200)=E
Fn13860(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto d
}
goto C
l:e=i
h=g
aa=G
E=k
goto z
m: *_i32(a,uint32(b)+192)=g
*_i32(a,uint32(b)+196)=i
*_i64(a,uint32(b)+200)=k
ak= *_i32(a,uint32(l0))
al=Fn877(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
if al==0{o=f
goto a
}
goto n
o: *_i32(a,uint32(b)+196)=i
*_i32(a,uint32(b)+192)=g
*_i64(a,uint32(b)+200)=k
an= *_i32(a,uint32(l1)+16)
C=Fn13773(m,l1+20,an)
a=m.M
*_i64(a,uint32(l1)+8)=C
p=C
ag=C
goto p
b:aO= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+32)=aO+1
l=0
goto v
c:O= *_i32(a,uint32(d))
if O!=0{I=O
goto q
}
goto b
s:u=1
N=J-u
if N!=0{s=s+u
t=t+u
J=N
goto r
}
v=r
goto f
t:aK= *_i64(a,uint32(d)+32)
if aK+ah<l2{goto b
}
goto u
w: *_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=g
*_i64(a,uint32(b)+200)=p
w=0
n= *_i32(a,uint32(c))
P=n&128
Q=n&15
if Q==w{y=w
z=w
goto e
}
ar=28255056
as= *(*int32)(unsafe.Add(a,_consts[8]))
if as!=ar{goto F
}
G:at= *(*int32)(unsafe.Add(a,_consts[9]))
R= *_i32(a,uint32(c)+4)
if at!=R&1073741823{goto g
}
if n&3!=1{goto h
}
S= *_i32(a,uint32(c)+20)
if S==0{goto h
}
*_i32(a,uint32(c)+20)=S-1
H:goto x
g:goto H
e:W=c+4
I:j= *_i32(a,uint32(W))
if j==j{goto J
}
X=j
K: *_i32(a,uint32(W))=X
if j!=j{goto I
}
if Q==0{goto i
}
if P==0{goto i
}
*_i32(a,uint32(z)+80)=0
i:goto g
F:Fn37797(m)
a=m.M
goto G
h:if P!=0{goto L
}
M:T=R<<1&(n<<29)>>31&2147483647
U= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(c)+16)
*_i32(a,uint32(U))=x
V=28255056
if x==28255128{y=T
z=V
goto e
}
*_i32(a,uint32(x-4))=U
y=T
z=V
goto e
L: *(*int32)(unsafe.Add(a,_consts[10]))=c+16
goto M
J:X=y
goto K
y:base.Wasm_trap_unreachable()
for{}
D:ab=int32(aR)
m.G0=b
ac= *_i32(a,uint32(ab+4))
A= *_i32(a,uint32(ab))
ad=b+12
ae= *_i32(a,uint32(A)+4)
if ae==0{goto j
}
if ad==0{goto j
}
aC= *_i32(a,uint32(A))
if aC==ad{goto N
}
B=0
O:if B!=0{goto P
}
Fn14365(m,A,ac)
a=m.M
aF=m.ExcPending
if aF!=0{goto E
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
N:B=ae
goto O
P:aS= *_i64(a,uint32(b)+200)
aD= *_i32(a,uint32(b)+196)
aE= *_i32(a,uint32(b)+192)
F=B
g=aE
G=ac
k=aS
i=aD
goto k
}
func Fn999(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,I,b,p,J,d,K,L,q,r,N,e,f,O,P,s int32
var t,Q,g,h,u,v,R,w,S,T,U,i,x,V,y,W int32
var X,Y,z,Z,A,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var B,al,am,C,an,D,ao,ap,E,aq,ar,as,at,au,av,F int32
var G,j,k,l,n,aw int32
var H,ax,o int64
_=ai
c=0
I=m.G0
b=I-336
m.G0=b
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+320)=c
*_i32(a,uint32(b)+316)=c
*_i32(a,uint32(b)+312)=c
p= *_i32(a,uint32(l0)+28)
if p&-2!=2{goto g
}
d=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto h
}
q=1
r=Fn11520(m,d,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if r==0{F=d
G=q
goto d
}
e=r
i:f=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==6{goto j
}
s=2
t=Fn11520(m,f,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if t==0{F=f
G=s
goto d
}
g=t
k:if p!=2{goto l
}
m:R= *(*int32)(unsafe.Add(a,_consts[11]))
i=R
n: *(*int32)(unsafe.Add(a,_consts[12]))=b+48
x=e+20
V= *_i32(a,uint32(e)+16)
y=0
W=Fn1060(m,b+324,x,x+V,y,y,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto o
}
z=g+20
Z= *_i32(a,uint32(g)+16)
A=0
aa=Fn1060(m,b+320,z,z+Z,A,A,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto p
}
ad= *_i32(a,uint32(b)+324)
ae= *_i32(a,uint32(b)+320)
af=Fn1037(m,ad,ae,b+316,b+312,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto q
}
ak= *_i32(a,uint32(b)+316)
B=Fn1051(m,ak,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+32)=B
am= *_i32(a,uint32(B)+4)
if am&64!=0{goto r
}
C=262
s: *_i32(a,uint32(b)+40)=C
an= *_i32(a,uint32(b)+312)
D=Fn1051(m,an,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+16)=D
ap= *_i32(a,uint32(D)+4)
if ap&64!=0{goto t
}
E=262
u: *_i32(a,uint32(b)+24)=E
aq=Fn13259(m,b+32,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aq
b:Fn1045(m,b+324)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn1045(m,b+320)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn1045(m,b+316)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn1045(m,b+312)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[12]))=0
e:m.G0=b+336
return
c:Fn11503(m,n,l,0,k,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto e
g:Fn11502(m,2,3)
a=m.M
J=m.ExcPending
if J==0{j=c
k=0
l=c
n=1
goto c
}
a:return
d:j=F
k=4
l=G
n=9
goto c
h:L= *_i32(a,uint32(d))
e=L
goto i
j:P= *_i32(a,uint32(f))
g=P
goto k
f:if 2147483648<=uint64(o){goto v
}
i=base.I32_wrap_i64(o)
goto n
w:ax= *_i64(a,uint32(b)+328)
o=ax
goto f
x:H= *_i64(a,uint32(h))
*_i64(a,uint32(b)+328)=H
o=H
goto f
y:w=3
S=Fn11526(m,h,b+328,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto w
}
j=h
k=v
l=w
n=9
goto c
l:h=l0+80
u=int32(*_u8(a,uint32(l0)+88))
if u==4{goto x
}
v=1
if u!=v{goto y
}
*_i64(a,uint32(b)+328)=0
goto m
v: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
o:Fn11511(m,1,9057686,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
p:Fn11511(m,2,9057686,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
q:ah= *(*int32)(unsafe.Add(a,_consts[13]))
ai=Fn11991(m,ah,0,8698491,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
r:C=6
goto s
t:E=6
goto u
}
func Fn1059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ah,b,c,C,ai,D,aj,ak,al,E,am,k,l,F,G,H int32
var f,an,n,ao,ap,aq,I,ar,o,as,J,p,at,q,au,K int32
var g,av,aw,ax,r,s,ay,az,t,aA,aB,aC,aD,aE,e,aF int32
var aG,aH,L,aI,u,N,O,P,aJ,aK,aL,aM,Q,v,d,aN int32
var h,aO,aP,aQ,aR,aS,aT,R,aU,aV,S,aW,aX,aY,i,aZ int32
var a0,a1,T,U,V,a2,w,x,W,y,X,Y,Z,aa,ab,ac int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var j,z,ad,ae,af,A,ag,B int64
_,_,_=aK,aQ,a6
ah=m.G0
b=ah-16
m.G0=b
c= *_i32(a,uint32(l0))
C= *_i32(a,uint32(c)+16)
ai=base.B2i32(C==1)
if C==1{goto b
}
D=1
aj= *(*int32)(unsafe.Add(a,_consts[14]))
if c==aj{f=D
goto c
}
ak= *_i32(a,uint32(c))
al= *_i32(a,uint32(c)+4)
E=ak+al
if E==0{f=D
goto c
}
am= *_i32(a,uint32(c)+8)
k=am
l=E-1
f:F=int32(*_u8(a,uint32(k)))
G=base.B2i32(F==0)
if F!=0{f=G
goto c
}
H=1
if l!=0{k=k+H
l=l-H
goto f
}
f=G
c:if f!=0{goto g
}
ap= *(*int32)(unsafe.Add(a,_consts[15]))
aq= *_i32(a,uint32(c)+4)
I=Fn1031(m,c,ap,aq,1)
a=m.M
if I==0{goto h
}
J= *_i32(a,uint32(c)+4)
p= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b+8))=p
at= *_i32(a,uint32(p)+12)
*_i32(a,uint32(p)+12)=at+1
q= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b))=q
au= *_i32(a,uint32(q)+12)
*_i32(a,uint32(q)+12)=au+1
K=1
g=Fn1043(m,K,K)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+4)=g
aw= *_i32(a,uint32(g)+8)
ax=5
*_u8(a,uint32(aw)+1)=uint8(ax)
if uint32(J)<uint32(l1){goto i
}
r=J
j:if I== -1{goto k
}
t= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b+12))=t
aA= *_i32(a,uint32(t)+12)
*_i32(a,uint32(t)+12)=aA+1
Fn1048(m,b+12,10)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(c))
Fn1048(m,b+8,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+8)
e=Fn1054(m,aE,g,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn1045(m,b+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(e)+4)=0
*_i32(a,uint32(b)+8)=e
aH= *_i32(a,uint32(b)+12)
j=0
L= *_i32(a,uint32(e))
if L!=0{goto l
}
A=j
m:aJ= *_i32(a,uint32(e)+16)
if aJ!=0{goto n
}
ag=A
o:B=ag
d:aK=Fn1052(m,aH,B,b+12,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn1045(m,b+8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Q=3
p:v=r+1
d=Q
e:Fn1045(m,b+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
h= *_i32(a,uint32(b)+12)
aO= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=aO+1
*_i32(a,uint32(b)+8)=h
aP= *_i32(a,uint32(l0))
aQ=Fn1036(m,aP,h,b+12,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+12)
aT= *_i32(a,uint32(b)+8)
R=Fn1030(m,aS,aT,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn1045(m,b+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+12)=R
S=Fn1054(m,R,g,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn1045(m,b+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+12)=S
aY= *_i32(a,uint32(b)+8)
i=Fn1061(m,S,aY,d+1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn1045(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b))=i
a1= *_i32(a,uint32(i))
T= *_i32(a,uint32(i)+4)
if uint32(d)<uint32(T){goto q
}
U=T
r:V=a1+U
if V!=0{goto s
}
aa=1
t:if aa==0{goto e
}
if uint32(d)<uint32(v){goto u
}
Fn1045(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+12)
a5= *(*int32)(unsafe.Add(a,_consts[15]))
a6=Fn1036(m,a4,a5,l0,r)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn1045(m,b+12)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn1045(m,b+8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn1045(m,b+4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn1045(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b:m.G0=b+16
return ai^1
g:Fn1045(m,l0)
a=m.M
an=m.ExcPending
if an==0{n= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(l0))=n
ao= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=ao+1
goto b
}
a:return 0
h:Fn1045(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(l0))=o
as= *_i32(a,uint32(o)+12)
*_i32(a,uint32(o)+12)=as+1
goto b
i:r=l1
goto j
k:s= *(*int32)(unsafe.Add(a,_consts[15]))
ay= *_i32(a,uint32(s)+12)
*_i32(a,uint32(s)+12)=ay+1
*_i32(a,uint32(b)+12)=s
az= *_i32(a,uint32(c)+4)
Q=az
goto p
l:aI= *_i32(a,uint32(e)+8)
z=j
u=aI
N=L
v:if 922337203685477580<z{B=j
goto d
}
ad=z*10
ae=int64(*_i8(a,uint32(u)))
if ae^9223372036854775807<ad{B=j
goto d
}
O=1
af=ad+ae
P=N-O
if P!=0{z=af
u=u+O
N=P
goto v
}
A=af
goto m
n:ag=0-A
goto o
q:U=d
goto r
s:a2= *_i32(a,uint32(i)+8)
w=a2
x=V
w:W=int32(*_u8(a,uint32(w)))
if W==0{goto x
}
Y=1
Z=base.B2i32(x==Y)&base.B2i32(W==Y)
y:aa=Z
goto t
x:y=1
X=x-y
if X!=0{w=w+y
x=X
goto w
}
Z=y
goto y
u:ab=d*3
if uint32(ab)<uint32(v){goto z
}
ac=v
A:d=ac
goto e
z:ac=ab
goto A
}
func Fn1068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,f,b,p,g,F,i,G,c,q,r,H,s,t,e,I int32
var J,K,u,l,L,v,N,O,P,w,Q,h,R,S,T,x int32
var n,j,U,y,z,V,W,X,Y,Z,aa,A,d,ab,B,k int32
var ac,ad,C,o,D int32
E= *_i32(a,uint32(l0)+4)
f=0
i:b= *_i32(a,uint32(E))
p=l2-f
if p<0{goto j
}
g=p
k:F=m.G0
i=F-16
m.G0=i
G= *_i32(a,uint32(b)+uint32(_consts[16]))
if G!=4{goto l
}
k=0
m:m.G0=i+16
if k<=0{goto n
}
o=k+f
if uint32(o)<uint32(l2){f=o
goto i
}
D=o
o:return D
j:g=2147483647
goto k
l:c=i+12
if c!=0{goto p
}
q:if b==0{goto c
}
q=0
*_i32(a,uint32(b)+uint32(_consts[16]))=q
if l1==q{goto c
}
if 0<=g{goto r
}
c:if c!=0{goto s
}
t:r=0
if b==r{A=r
goto d
}
*_i32(a,uint32(b)+uint32(_consts[16]))= -2
d=0
a:ab= *_i32(a,uint32(i)+12)
if ab&-5!=0{goto u
}
B=d
v:k=B
goto m
p: *_i32(a,uint32(c))=0
goto q
d:d=A
goto a
r:H=int32(*_u8(a,uint32(b)+uint32(_consts[17])))
if H!=0{goto w
}
if g==0{goto x
}
*_i32(a,uint32(b)+uint32(_consts[18]))=l1
*_i32(a,uint32(b)+uint32(_consts[19]))=g
t=b+4
y:e= *_i32(a,uint32(b))
I= *_i32(a,uint32(e)+68)
if I<0{goto z
}
K=Fn37920(m,e)
a=m.M
u= *_i32(a,uint32(e))
if K==0{l=u
goto e
}
Fn37921(m,e)
a=m.M
l=u
e:if int32(uint32(l)>>5)&1!=0{goto A
}
L= *_i32(a,uint32(b)+uint32(_consts[20]))
if L!=0{goto f
}
v=Fn37930(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if v== -1{goto f
}
Fn37962(m,v,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(b))
w=Fn37944(m,t,1,5000,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
h= *_i32(a,uint32(b))
R= *_i32(a,uint32(h)+68)
if R<0{goto B
}
T=Fn37920(m,h)
a=m.M
x= *_i32(a,uint32(h))
if T==0{n=x
goto g
}
Fn37921(m,h)
a=m.M
n=x
g:if int32(uint32(n)>>5)&1!=0{goto C
}
*_i32(a,uint32(b)+uint32(_consts[20]))=w
*_i32(a,uint32(b)+uint32(_consts[21]))=w
*_i32(a,uint32(b)+uint32(_consts[22]))=t
f:j=Fn15064(m,b+5012)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if j&-5!=0{goto D
}
switch j{case 0:goto E
default:case 4:goto F
}
h:aa= *_i32(a,uint32(b)+uint32(_consts[19]))
if aa!=0{goto y
}
G:if c!=0{goto H
}
I: *_i32(a,uint32(b)+uint32(_consts[16]))=0
d=g
goto a
s: *_i32(a,uint32(c))= -2
goto t
w:if c!=0{goto J
}
K: *_i32(a,uint32(b)+uint32(_consts[16]))= -1
d=0
goto a
J: *_i32(a,uint32(c))= -1
goto K
x:if c!=0{goto L
}
M:s=0
*_i32(a,uint32(b)+uint32(_consts[16]))=s
d=s
goto a
L: *_i32(a,uint32(c))=0
goto M
z:J= *_i32(a,uint32(e))
l=J
goto e
A:if c!=0{goto N
}
O: *_i32(a,uint32(b)+uint32(_consts[16]))= -6
d=0
goto a
N: *_i32(a,uint32(c))= -6
goto O
b:return 0
B:S= *_i32(a,uint32(h))
n=S
goto g
C:if c!=0{goto P
}
Q: *_i32(a,uint32(b)+uint32(_consts[16]))= -6
d=0
goto a
P: *_i32(a,uint32(c))= -6
goto Q
D:if c!=0{goto R
}
S: *_i32(a,uint32(b)+uint32(_consts[16]))=j
d=0
goto a
R: *_i32(a,uint32(c))=j
goto S
F:if c!=0{goto T
}
U: *_i32(a,uint32(b)+uint32(_consts[16]))=4
Z= *_i32(a,uint32(b)+uint32(_consts[19]))
A=g-Z
goto d
E:y= *_i32(a,uint32(b))
z=Fn37930(m,y)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if z!= -1{goto V
}
X= *_i32(a,uint32(b)+uint32(_consts[20]))
if X!=0{goto h
}
Y= *_i32(a,uint32(b)+uint32(_consts[19]))
if Y==0{goto G
}
if c!=0{goto W
}
X: *_i32(a,uint32(b)+uint32(_consts[16]))= -7
d=0
goto a
V:Fn37962(m,z,y)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto h
W: *_i32(a,uint32(c))= -7
goto X
T: *_i32(a,uint32(c))=4
goto U
H: *_i32(a,uint32(c))=0
goto I
u:B= -1
goto v
n:ac=int32(*_u16(a,uint32(l0)+80))
ad=ac|8
*_u16(a,uint32(l0)+80)=uint16(ad)
if 0<=k{D=f
goto o
}
if f!=0{goto Y
}
C= -1
Z:return C
Y:C=f
goto Z
}
func Fn1119(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,b,ac,ad,ae,af,ag,s,ah,h,ai,g,t,aj,u,ak int32
var al,am,an,v,w,ao,x,y,z,e,f,d,A,B,C,ap int32
var D,E,aq,ar int32
var as,F,at,au,G,av,l,c,H,I,n,J,aw,ax,K,o int64
var L,N,O,ay,az,aA,P,aB,Q,p,R,q,i,S,T,r int64
var k,U,V,j,aC,W,X,Y,aD,aE,aF,aG,aH,aI,aJ,Z int64
var aa int64
_,_=ai,ao
ab=m.G0
b=ab-112
m.G0=b
*_i64(a,uint32(b)+48)=0
ac=1
*_u8(a,uint32(b)+47)=uint8(ac)
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+56
*_i32(a,uint32(b)+20)=b+47
*_i32(a,uint32(b)+24)=b+48
ae=Fn11538(m,ad,8805233,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto b
}
ag=int32(*_u8(a,uint32(b)+47))
if ag==0{goto h
}
s=b+32
ah=m.G0
h=ah-16
m.G0=h
*_i64(a,uint32(h)+8)=0
F=1000000000
ai=Fn37745(m,0,F,h+8)
a=m.M
at= *_i64(a,uint32(h)+8)
au=base.I64_div_u_s(at,F)
if s!=0{goto i
}
j:m.G0=h+16
g=b- -64
G= *_i64(a,uint32(b+32))
if 18310926899920143615<=uint64(G-67908586878892801){goto k
}
l: *(*int32)(unsafe.Add(a,_consts[23]))=61
u=0
m:ak= *_i32(a,uint32(b)+84)
if u!=0{goto n
}
l=1900
o: *_i64(a,uint32(b)+56)=l
c=l
p:if uint64(c-7378697629483820645)<=11068046444225730971{goto q
}
if l2==0{goto c
}
if 1969<uint64(c){goto c
}
Fn11511(m,1,9528118,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=b+112
return
a:return
h:as= *_i64(a,uint32(b)+56)
c=as
goto p
i: *_i64(a,uint32(s))=au
goto j
k:t=0
Fn37816(m,g+32,g+36,t,g+40)
a=m.M
av=int64(*_i32(a,uint32(g)+36))
aj=Fn37813(m,G+av,g)
a=m.M
if t<=aj{u=g
goto m
}
goto l
n:l=base.I64_extend_i32_s(ak+1900)
goto o
q: *_i64(a,uint32(b))=7378697629483820644
Fn11511(m,1,9012454,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
c:if l2==0{goto d
}
if uint64(c)<2000000001{goto d
}
Fn11511(m,1,9528156,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
d:H=base.I64_rem_u_s(c,int64(19))
I=H+1
n= *_i64(a,uint32(b)+48)
if base.B2i32(n!=2)&base.B2i32(uint64(c)<=1582)!=0{goto e
}
if base.B2i32(uint64(c-1583)<170)&base.B2i32(uint64(n-3)<18446744073709551614)!=0{goto e
}
if n!=3{goto r
}
e:J=base.I64_rem_u_s(c+int64(uint64(c)>>2)+5,int64(7))
v=base.I32_rem_u_s((base.I32_wrap_i64(I)*11+4)&255,int32(30))
if v!=0{goto s
}
r=J
k=0
f:w=base.I32_rem_s(base.I32_extend8_s(4-base.I32_wrap_i64(k+r)),int32(7))
U=base.I64_extend_i32_s(w)
if w<0{goto t
}
V=U
u:j=k+V
if l2!=0{goto v
}
aa=j+1
w: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aa
goto b
g:if i==29{r=q
k=28
goto f
}
if 10<uint64(H){goto x
}
S=i
y:if i==28{goto z
}
T=i
A:r=q
k=T
goto f
r:aw=base.I64_div_u_s(c,int64(100))
ax=base.I64_div_u_s(c,int64(400))
K=7
o=base.I64_rem_s(int64(uint64(c)>>2)+c-aw+ax,K)
if o<0{goto B
}
L=o
C:N=c-1600
O=100
ay=base.I64_div_s(N,O)
az=base.I64_div_s(N,int64(-400))
aA=base.I64_div_s(c-1400,O)
P=3
aB=base.I64_div_s(aA<<(uint(P)%64),int64(-25))
Q=30
p=base.I64_rem_s(ay+az+I*-11+aB+P,Q)
if p<0{goto D
}
R=p
E:q=L
i=R
goto g
s:q=J
i=base.I64_extend_i32_u(30-v)&255
goto g
B:L=o+K
goto C
D:R=p+Q
goto E
x:S=27
goto y
z:T=S
goto A
t:V=U+7
goto u
v: *_i32(a,uint32(b)+96)= -1
*_i32(a,uint32(b)+72)=0
*_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+84)=base.I32_wrap_i64(c)-1900
ao=base.B2i32(j<10)
if j<10{goto F
}
x=3
G: *_i32(a,uint32(b)+80)=x
if j<10{goto H
}
y= -9
I: *_i32(a,uint32(b)+76)=base.I32_wrap_i64(j)+y
z= -64
e=b-z
f=m.G0
d=f+z
m.G0=d
aC=Fn37818(m,e)
a=m.M
A=f+ -16
B=f+ -12
C=f+ -8
Fn37816(m,A,B,f+-52,C)
a=m.M
ap= *_i32(a,uint32(d)+12)
D= *_i32(a,uint32(d)+52)
E= *_i32(a,uint32(e)+32)
aq= *_i32(a,uint32(d)+48)
if E!=aq{goto J
}
W=0
K:if 0<=E{goto L
}
X=0
M:Y=aC-(X+base.I64_extend_i32_s(D))
Fn37816(m,A,B,f+-52,C)
a=m.M
aD=int64(*_i32(a,uint32(d)+52))
ar=Fn37813(m,Y+aD,f+-48)
a=m.M
if 0<=ar{goto N
}
*(*int32)(unsafe.Add(a,_consts[23]))=61
Z= -1
O:m.G0=d- -64
aa=Z
goto w
F:x=2
goto G
H:y=22
goto I
J:W=base.I64_extend_i32_s(ap-D)
goto K
L:X=W
goto M
N:aE= *_i64(a,uint32(d)+56)
*_i64(a,uint32(e)+40)=aE
aF= *_i64(a,uint32(d)+48)
*_i64(a,uint32(e)+32)=aF
aG= *_i64(a,uint32(d)+40)
*_i64(a,uint32(e)+24)=aG
aH= *_i64(a,uint32(d)+32)
*_i64(a,uint32(e)+16)=aH
aI= *_i64(a,uint32(d)+24)
*_i64(a,uint32(e)+8)=aI
aJ= *_i64(a,uint32(d)+16)
*_i64(a,uint32(e))=aJ
Z=Y
goto O
}
func Fn2302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,b,e,k,p,l,q,g,r,s,t,J,K,u,v,h int32
var L,N,w,x,O,y,P,Q,R,S,T,U,V,W,X,z int32
var A,i,Y,B,Z,C,aa,ab,ac,ad,D,E,ae,af,ag,ah int32
var F,f,ai,aj,ak,al,j,n,G,H,o,am,an,ao,ap,aq int32
var ar,d int32
var as,at,I,au,av,aw int64
_=aq
c=m.G0
b=c+ -64
m.G0=b
e= *_i32(a,uint32(l1)+12)
k=int32(*_u16(a,uint32(l1)))
if k&128!=0{goto g
}
if l5==0{f=e
goto e
}
if k&256==0{goto h
}
f=e
e:ai= *_i32(a,uint32(l3)+152)
aj= *_i32(a,uint32(l3)+156)
Fn2259(m,l2,-1,0,ai,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+28)=f
G=f
H=f
i:o=0
am=int32(*_u8(a,uint32(l0)+40))
if am&1==o{d=o
goto b
}
av= *_i64(a,uint32(l2)+152)
an= *_i32(a,uint32(l2)+172)
aw= *_i64(a,uint32(l3)+152)
ao= *_i32(a,uint32(l3)+172)
*_i32(a,uint32(c+-32))=l5
*_i32(a,uint32(c+-36))=H
*_i32(a,uint32(c+-40))=ao
*_i64(a,uint32(c+-48))=aw
*_i32(a,uint32(b)+8)=an
*_i32(a,uint32(b)+12)=G
*_i64(a,uint32(b))=av
ap= *(*int32)(unsafe.Add(a,_consts[24]))
aq=Fn37939(m,ap,9774301,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=o
b:m.G0=b- -64
return d
c: *_i32(a,uint32(l0)+28)=j
G=j
H=n
goto i
h:al= *_i32(a,uint32(l0)+32)
j=al+e
n=e
goto c
g:p=0
l=p-e
if k&6!=0{goto j
}
q=p
k:if q!=0{f=l
goto e
}
g= -1
r= *_i32(a,uint32(l3)+172)
if r!=0{goto l
}
J= *_i32(a,uint32(l3))
if J== -1{i=0
goto d
}
K= *_i32(a,uint32(l3)+32)
if K&61440!=32768{goto f
}
u= *_i32(a,uint32(l3)+156)
v= *_i32(a,uint32(l3)+56)
if uint32(u)<uint32(v){goto m
}
h=v
n: *_i32(a,uint32(l3)+172)=h
if h==0{goto o
}
x=Fn11462(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l3)+168)=x
if x==0{goto f
}
as= *_i64(a,uint32(l3)+56)
at=int64(*_u32(a,uint32(l3)+172))
I=as-at
*_i64(a,uint32(l3)+160)=I
y=0
P= *_i32(a,uint32(l3))
au=Fn14067(m,P,I,y)
a=m.M
if au!= -1{goto p
}
q:W= *_i32(a,uint32(l3)+168)
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l3)+168)=0
f:z= -1
*_i32(a,uint32(l3)+172)=z
A=z
r:i=A
d:if i== -1{d=g
goto b
}
if l4!=0{goto s
}
B= *_i32(a,uint32(l1)+12)
Z= *_i32(a,uint32(l3))
if Z== -1{goto t
}
E= *_i32(a,uint32(l3)+172)
if uint32(E)<uint32(B){d=g
goto b
}
ae= *_i32(a,uint32(l3)+168)
Fn2259(m,l2,-1,0,ae,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l3)+172)
ah= *_i32(a,uint32(l1)+12)
F=ag-ah
*_i32(a,uint32(l0)+32)=F
j=F
n=l
goto c
j:q=l5
goto k
l:s= -1
if r==s{goto u
}
t=0
v:i=t
goto d
u:t=s
goto v
m:h=u
goto n
o:L= *_i32(a,uint32(l3)+168)
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N==0{w=0
*_i32(a,uint32(l3)+168)=w
i=w
goto d
}
a:return 0
p:Q= *_i32(a,uint32(l3))
R= *_i32(a,uint32(l3)+168)
S= *_i32(a,uint32(l3)+172)
T=Fn14034(m,Q,R,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l3)+172)
if T==V{A=y
goto r
}
goto q
s: *_i32(a,uint32(b)+52)=l5
*_i32(a,uint32(b)+48)=l4
Fn2272(m,l0,8445745,c+-16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=g
goto b
t:C= *_i32(a,uint32(l3)+156)
if uint32(C)<uint32(B){d=g
goto b
}
aa= *_i32(a,uint32(l3)+152)
Fn2259(m,l2,-1,0,aa,C)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l3)+156)
ad= *_i32(a,uint32(l1)+12)
D=ac-ad
*_i32(a,uint32(l0)+32)=D
j=D
n=l
goto c
}
func Fn2386(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,E,F,G,H,s,I,J,K,L,N,l,O int32
var P,Q,R,p,q,S,f,r,T,c,t,e,u,U,g,h int32
var V,v,W,X,Y,Z,aa,d,n,w,ab,o,x,ac,i,j int32
var ad,y,ae,af,ag,z,k,ah,ai,aj,ak,A,al,am int32
_,_,_,_=J,Z,af,ai
B=m.G0
b=B-48
m.G0=b
C= *_i32(a,uint32(l0)+28)
D= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+36
E=Fn11538(m,C,8603560,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto c
}
G= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(G))
s= *_i32(a,uint32(H-8))
if s==0{goto e
}
L= *_i32(a,uint32(b)+40)
N= *_i32(a,uint32(b)+36)
l=Fn2418(m,s,9310437,4,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l==0{goto f
}
P=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=P
R= *_i32(a,uint32(l))
if R!=0{goto g
}
h:Fn11415(m,l)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:m.G0=b+48
return
a:return
e:I= *(*int32)(unsafe.Add(a,_consts[26]))
J=Fn11970(m,I,9048492,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
f: *_i32(a,uint32(l1)+8)=2
goto c
g:p=l
i:q=Fn13254(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=q
f= *_i32(a,uint32(p))
r=0
T=m.G0
c=T-16
m.G0=c
t=Fn37997(m,f)
a=m.M
e=Fn37982(m,f,32,t)
a=m.M
if e==r{goto j
}
g=f+t+(e^ -1)
h=Fn11462(m,(g+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
v=h+20
if g!=0{goto k
}
l:W=0
*_u8(a,uint32(g+v))=uint8(W)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=h
X= *(*int32)(unsafe.Add(a,_consts[27]))
Y= *_i32(a,uint32(X)+196)
Z=Fn13286(m,q,Y,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if uint32(e)<=uint32(f){k=r
goto b
}
d=f
m:n=Fn37982(m,d,59,e-d)
a=m.M
if n==0{goto n
}
o=Fn37982(m,d,61,n-d)
a=m.M
if o==0{goto o
}
i=o^ -1+n
j=Fn11462(m,(i+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
y=j+20
if i!=0{goto p
}
q:ae=0
*_u8(a,uint32(i+y))=uint8(ae)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=j
af=Fn13293(m,q,d,o-d,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
z=n+1
if uint32(z)<uint32(e){d=z
goto m
}
k=r
b:m.G0=c+16
if k==0{goto r
}
Fn13803(m,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:A=p+4
al= *_i32(a,uint32(A))
if al!=0{p=A
goto i
}
goto h
j:u=0
Fn10898(m,u,2,8905050,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k= -1
goto b
k:base.MemoryCopy(m,v,e+1,g)
goto l
n:w=0
Fn10898(m,w,2,8905018,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k= -1
goto b
o:x=0
Fn10898(m,x,2,8905018,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k= -1
goto b
p:base.MemoryCopy(m,y,o+1,i)
goto q
r:ah= *_i32(a,uint32(l1))
ai=Fn13301(m,ah,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto d
goto d
}
func Fn3319(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,b,g,H,h,I,J,K,L,N,O,r,P,i int32
var j,Q,s,R,S,T,U,V,t,W,X,p,Y,u,Z,aa int32
var ab,ac,ad,ae,af,ag,c,v,ah,ai,w,x,y,z,aj,ak int32
var al,am,an,ao,ap,aq,A,e,q,k,l,ar,B,as,at,au int32
var av,aw,ax,ay,n,az,aA,aB,o,d,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,C,f,aM,aN,D,aO,aP int32
_,_,_,_,_,_,_=I,K,S,ad,at,av,aO
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
b=G-80
m.G0=b
*_i32(a,uint32(l1))=1
g=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h= *_i32(a,uint32(l0-8))
if h==0{goto g
}
*_i32(a,uint32(b)+72)=3
K=Fn13293(m,g,9019611,5,b- -64)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(h))
O= *_i32(a,uint32(N)+92)
r=m.T0[O].(func(*base.Module,int32)int32)(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=Fn37997(m,r)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
s=j+20
if i!=0{goto h
}
i:R=0
*_u8(a,uint32(i+s))=uint8(R)
*_i32(a,uint32(b)+72)=262
*_i32(a,uint32(b)+64)=j
S=Fn13293(m,g,8922776,4,b- -64)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(h)+136)
Fn3282(m,U,b+8,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t= *_i32(a,uint32(b)+8)
W= *_i32(a,uint32(t)+20)
X= *_i32(a,uint32(W)+80)
p=m.T0[X].(func(*base.Module,int32,int32)int32)(m,t,b+44)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
u=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=u
Fn13322(m,u,p,1836)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13313(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11459(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn13293(m,g,8927071,8,b+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn13803(m,b+8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+48)=0
Fn31735(m,b+8,h,1,b+48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c= *_i32(a,uint32(b)+48)
if c<=0{goto j
}
if uint32(c)<=31{goto k
}
if uint32(c+128)<=8{goto l
}
if uint32(c-65536)<=34{goto m
}
if uint32(c-65792)<=32{goto n
}
if uint32(c-66048)<=13{goto o
}
if uint32(c-66304)<=21{goto p
}
if uint32(c-66560)<=8{goto q
}
if c&-2==66816{goto r
}
A=9160398
s:e=A
b:q=e
t:k=Fn37997(m,q)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
B=l+20
if k!=0{goto u
}
v:as=0
*_u8(a,uint32(k+B))=uint8(as)
*_i32(a,uint32(b)+72)=262
*_i32(a,uint32(b)+64)=l
at=Fn13293(m,g,8956565,6,b- -64)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn34397(m,b+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn13257(m,24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=ax
n= -184
w:az= *_i32(a,uint32(n)+uint32(_consts[28]))
*_i32(a,uint32(b)+48)=0
aA=Fn31686(m,h,az,b+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
o= *_i32(a,uint32(n)+uint32(_consts[29]))
d= *_i32(a,uint32(b)+48)
if d<=0{goto x
}
if uint32(d)<=31{goto y
}
if uint32(d+128)<=8{goto z
}
if uint32(d-65536)<=34{goto A
}
if uint32(d-65792)<=32{goto B
}
if uint32(d-66048)<=13{goto C
}
if uint32(d-66304)<=21{goto D
}
if uint32(d-66560)<=8{goto E
}
if d&-2==66816{goto F
}
C=9160398
G:f=C
c:aM=Fn37997(m,o)
a=m.M
Fn11555(m,b+8,o,aM,f)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
H:D=n+8
if D!=0{n=D
goto w
}
aO=Fn13293(m,g,8600101,6,b+8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
I:m.G0=b+80
return g
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g: *_i32(a,uint32(b)+72)=2
I=Fn13293(m,g,9019611,5,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto I
h:base.MemoryCopy(m,s,r,i)
goto i
j:v=b+8
ah=int32(*_u8(a,uint32(v)+4))
switch ah{case 0:y=9844351
goto d
case 1:goto J
case 2:goto K
default:}
base.Wasm_trap_unreachable()
for{}
e:q=z
goto t
d:z=y
goto e
J:y=b+27
goto d
K:ai= *_i32(a,uint32(v)+28)
w= *_i32(a,uint32(ai)+4)
if w!=0{goto L
}
x=9844351
M:z=x
goto e
L:x=w
goto M
k:aj= *_i32(a,uint32(c<<2)+uint32(_consts[30]))
e=aj
goto b
l:ak= *_i32(a,uint32(c<<2)+uint32(_consts[31]))
e=ak
goto b
m:al= *_i32(a,uint32(c<<2)+uint32(_consts[32]))
e=al
goto b
n:am= *_i32(a,uint32(c<<2)+uint32(_consts[33]))
e=am
goto b
o:an= *_i32(a,uint32(c<<2)+uint32(_consts[34]))
e=an
goto b
p:ao= *_i32(a,uint32(c<<2)+uint32(_consts[35]))
e=ao
goto b
q:ap= *_i32(a,uint32(c<<2)+uint32(_consts[36]))
e=ap
goto b
r:aq= *_i32(a,uint32(c<<2)+uint32(_consts[37]))
A=aq
goto s
u:base.MemoryCopy(m,B,q,k)
goto v
x:aC=Fn37997(m,o)
a=m.M
Fn11550(m,b+8,o,aC,base.I64_extend_i32_s(aA))
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto H
y:aE= *_i32(a,uint32(d<<2)+uint32(_consts[30]))
f=aE
goto c
z:aF= *_i32(a,uint32(d<<2)+uint32(_consts[31]))
f=aF
goto c
A:aG= *_i32(a,uint32(d<<2)+uint32(_consts[32]))
f=aG
goto c
B:aH= *_i32(a,uint32(d<<2)+uint32(_consts[33]))
f=aH
goto c
C:aI= *_i32(a,uint32(d<<2)+uint32(_consts[34]))
f=aI
goto c
D:aJ= *_i32(a,uint32(d<<2)+uint32(_consts[35]))
f=aJ
goto c
E:aK= *_i32(a,uint32(d<<2)+uint32(_consts[36]))
f=aK
goto c
F:aL= *_i32(a,uint32(d<<2)+uint32(_consts[37]))
C=aL
goto G
}
func Fn3409(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,b,r,s,e,t,u,v,w,x,y,z,A,B,f int32
var C,g,h,D,E,F,i,G,H,j,I,k,J,K,L,N int32
var l,O,P,n,Q,d,o,R,S,T,U,p,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag int32
_,_=w,R
c=0
q=m.G0
b=q-256
m.G0=b
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=c
*_i32(a,uint32(b)+236)=c
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+228)=c
r= *_i32(a,uint32(l0)+28)
s=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b+48))=b+252
*_i32(a,uint32(b)+44)=b+236
*_i32(a,uint32(b)+40)=b+240
*_i32(a,uint32(b)+36)=b+228
*_i32(a,uint32(b)+32)=b+232
if s==8{goto g
}
e=c
h:t=Fn11539(m,r,e,9149115,b+32)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+228)
if 157<=uint32(v){goto i
}
f=b+144
base.MemoryFill(m,f,int32(0),int32(80))
Fn3405(m,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g= *_i32(a,uint32(b)+240)
if g==0{goto d
}
h= *_i32(a,uint32(b)+236)
if h==0{goto d
}
Fn3088(m,b+248,b+244,g,h,b+144|4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b)+148)
if E<=0{goto e
}
Fn3101(m,1,9382704)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+256
return
g:e=l0+16
goto h
a:return
i: *_i32(a,uint32(b))=156
w=Fn13850(m,b+144,0,8553833,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+144)
Fn3101(m,1,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+144)
Fn11415(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
e:G= *_i32(a,uint32(b)+228)
if G!=0{goto j
}
j=Fn3107(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+232)=j
k=j
k:J= *_i32(a,uint32(b)+248)
K= *_i32(a,uint32(b)+244)
L=Fn33842(m,J,K,k,b+72,b+144|4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+152)=L
l= *_i32(a,uint32(b)+248)
if l==0{goto f
}
O= *_i32(a,uint32(b)+244)
if O==0{goto f
}
Fn11415(m,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f:n= *_i32(a,uint32(b)+148)
if 0<n{goto l
}
ae= *_i32(a,uint32(b)+252)
Fn3408(m,b+144,ae,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn3406(m,b+144)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
d:i=0
*_i32(a,uint32(b)+248)=i
*_i32(a,uint32(b)+244)=i
goto e
j:H= *_i32(a,uint32(b)+232)
k=H
goto k
l:if n==65799{goto m
}
Fn3104(m,0,9059731)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n:ac= *_i32(a,uint32(b)+152)
Fn32794(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m: *_i32(a,uint32(b)+68)=0
Fn3106(m,b+60,b+72)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d= *_i32(a,uint32(b)+60)
if d!=0{goto o
}
o=8645665
p: *_i32(a,uint32(b)+16)=o
R=Fn13850(m,b+68,0,9520676,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d==0{goto c
}
T=int32(*_u8(a,uint32(d)+4))
if T&64!=0{goto c
}
U= *_i32(a,uint32(d))
p=U-1
*_i32(a,uint32(d))=p
if p!=0{goto c
}
Fn11415(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:W= *_i32(a,uint32(b)+148)
*(*int32)(unsafe.Add(a,_consts[38]))=W
X= *_i32(a,uint32(b)+68)
Fn3104(m,0,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+68)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto n
o:o=d+20
goto p
}
func Fn3494(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,D,b,E,F,j,k,G,g,H,I,l,n,J,h,K int32
var i,L,o,N,O,p,q,r,s,t,u,v,P,Q,R,S int32
var T,w,f,U,c,V,W,X,Y,Z,aa,ab,ac,ad,ae,x int32
var af,ag,ah,ai,d,y,aj,ak,al,am,z,an,A,ao,ap,aq int32
var ar,as,at,au,av,aw int32
var ax,ay,az,B,aA,C int64
_,_=S,aj
e=0
D=m.G0
b=D-144
m.G0=b
*_i32(a,uint32(b)+140)=e
*_i32(a,uint32(b)+136)=e
*_i64(a,uint32(b)+128)=0
E= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(b)+40)=E
ax= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+32)=ax
ay= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b)+24)=ay
az= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(b)+16)=az
Fn3096(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j= *_i32(a,uint32(l0)+28)
if uint32(j-3)<=4294967293{goto h
}
g=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==6{goto i
}
l=1
n=Fn11520(m,g,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n!=0{h=n
goto d
}
p=g
q=l
r=4
j:s=9
t=p
u=r
v=q
k:Fn11503(m,s,v,0,u,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+144
return
a:return
e:R= *(*int32)(unsafe.Add(a,_consts[43]))
S=Fn11547(m,l1,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
w= *_i32(a,uint32(l1))
f=w-16
Fn3096(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=w-12
Fn3088(m,b+140,b+136,h+20,K,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[38]))=W
X= *_i32(a,uint32(c))
if 0<X{goto l
}
aa= *_i32(a,uint32(b)+128)
ab= *_i32(a,uint32(b)+140)
ac= *_i32(a,uint32(b)+136)
ad=Fn34190(m,b+16,13,aa,ab,ac,b+56,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
x= *_i32(a,uint32(b)+140)
if x!=0{goto m
}
n:ag= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[38]))=ag
ah= *_i32(a,uint32(c))
if 0<ah{goto o
}
Fn3489(m,l1,ad,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[38]))=at
au= *_i32(a,uint32(c))
if au<=0{goto b
}
Fn3104(m,f,9061439)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13803(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
f:if uint64(C)<2{goto e
}
Fn11511(m,2,9293367,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
p:aA= *_i64(a,uint32(b)+128)
C=aA
goto f
h:k=1
Fn11502(m,k,2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
s=k
t=e
u=e
v=e
goto k
d:K= *_i32(a,uint32(h)+16)
if j==1{goto e
}
i=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto q
}
o=2
N=Fn11526(m,i,b+128,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto p
}
p=i
q=o
r=0
goto j
i:I= *_i32(a,uint32(g))
h=I
goto d
q:B= *_i64(a,uint32(i))
*_i64(a,uint32(b)+128)=B
C=B
goto f
l:Fn3104(m,f,9063681)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn13803(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
m:Fn11415(m,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto n
o: *_i32(a,uint32(b)+12)=0
Fn3106(m,b+4,b+56)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if d!=0{goto r
}
y=9844351
s: *_i32(a,uint32(b))=y
aj=Fn13850(m,b+12,0,9520379,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if d==0{goto c
}
al=int32(*_u8(a,uint32(d)+4))
if al&64!=0{goto c
}
am= *_i32(a,uint32(d))
z=am-1
*_i32(a,uint32(d))=z
if z!=0{goto c
}
Fn11415(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:A= *_i32(a,uint32(b)+12)
if A!=0{goto t
}
g:Fn13803(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
r:y=d+20
goto s
t:Fn3104(m,f,A)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto g
goto g
}
func Fn3863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,R,d,S,p,T,U,V,A,W,q,X,Y,i,B,Z int32
var aa,r,ab,s,ac,ad,ae,af,ag,C,ah,ai,aj,t,u,ak int32
var D,j,E,F,al,G,e,H,I,g,k,J,K,v,L,N int32
var l,h,O,w,am,an,x,ao,ap,aq,P,ar,as,Q,at,au int32
var av,c,f,y,aw,ax,ay,n,az,aA,aB,b int32
var z float64
o=0
R=m.G0
d=R-16
m.G0=d
*_i32(a,uint32(d)+12)=l2
if uint32(l3)<=uint32(l2){goto k
}
t=l2+1
*_i32(a,uint32(d)+12)=t
u=12
ak=int32(*_u8(a,uint32(l2)))
if ak!=45{b=u
goto a
}
if uint32(t)<uint32(l3){goto l
}
Fn3865(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
x=Fn3864(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if x==0{goto m
}
P=1
ar= *_i32(a,uint32(x)+56)
if ar!=10{c=x
f=P
goto c
}
Fn3865(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
Q=Fn3864(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if Q!=0{c=Q
f=P
goto c
}
au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+52)
b=av
a:m.G0=d+16
return b
d: *_i32(a,uint32(l1)+4)=0
b=o
goto a
n:aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aA)+52)
b=aB
goto a
e:Fn3865(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
b=0
goto a
c:y=12
aw= *_i32(a,uint32(c)+56)
if aw!=14{b=y
goto a
}
ax=int32(*_u8(a,uint32(c)+24))
if ax!=0{b=y
goto a
}
if f!=0{goto o
}
g:z= *_f64(a,uint32(c)+16)
if base.F64_gt(z,float64(2.147483647e+09))!=0{n=2147483647
goto h
}
if base.F64_lt(z,float64(-2.147483648e+09))!=0{n= -2147483647
goto h
}
n=base.I32_trunc_sat_f64_s(z)
h: *_i32(a,uint32(l1)+4)=n
if f!=1{goto e
}
*_i32(a,uint32(l1)+4)=0-n
goto e
k:Fn3865(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
p=Fn3864(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if p==0{goto p
}
A= *_i32(a,uint32(p)+56)
if A==10{goto q
}
i=p
B=A
r:switch B-12{case 0:goto s
default:goto d
case 2:goto t
}
b:return 0
p:U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+52)
b=V
goto a
s:aa=int32(*_u8(a,uint32(i)+12))
switch aa-43{case 0:goto u
default:goto d
case 2:r=1
goto i
}
t:Z=int32(*_u8(a,uint32(i)+25))
if Z!=0{c=i
f=0
goto c
}
goto d
q:Fn3865(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
q=Fn3864(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if q==0{goto n
}
Y= *_i32(a,uint32(q)+56)
i=q
B=Y
goto r
i:Fn3865(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
s=Fn3864(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if s==0{goto v
}
af= *_i32(a,uint32(s)+56)
if af!=10{c=s
f=r
goto c
}
Fn3865(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
C=Fn3864(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if C!=0{c=C
f=r
goto c
}
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+52)
b=aj
goto a
u:r=2
goto i
v:ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+52)
b=ae
goto a
l:D=d+12
j= *_i32(a,uint32(D))
E=j+(l3-t)
F=0
al=int32(*_u8(a,uint32(j)))
switch al-43{case 0:G=o
goto j
default:e=j
H=o
case 2:goto w
}
x:if uint32(E)<=uint32(e){l=e
h=F
goto f
}
I=E-e
g=e
k=F
J=I
y:K=int32(*_u8(a,uint32(g)))
if uint32((K-58)&255)<246{l=g
h=k
goto f
}
v=k*10+K-48
if v<0{goto z
}
L=1
N=J-L
if N!=0{g=g+L
k=v
J=N
goto y
}
l=e+I
h=v
f: *_i32(a,uint32(D))=l
O=0
if H!=0{goto A
}
w=h
B: *_i32(a,uint32(l1)+4)=O-w
if w<0{b=u
goto a
}
am= *_i32(a,uint32(d)+12)
if uint32(l3)<=uint32(am){goto e
}
b=u
goto a
j:e=j+1
H=G
goto x
w:G=1
goto j
z:l=g-1
h=k
goto f
A:w=O-h
goto B
m:ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+52)
b=aq
goto a
o:ay=int32(*_u8(a,uint32(c)+25))
if ay!=0{b=y
goto a
}
goto g
goto g
}
func Fn4114(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var s,g,D,t,j,f,b,E,u,l,n,d,v,w,x,y int32
var z,c,o,A,B,k,h,F,p,q,i,G,r,C,e int32
s=0
*_i32(a,uint32(l2))=s
*_i32(a,uint32(l4))=s
if uint32(l0)<uint32(l1){goto f
}
j=l0
g:if j==l1{e=j
goto a
}
f=j
h: *_i32(a,uint32(l2))=f
if uint32(f)<uint32(l1){goto i
}
l=f
j: *_i32(a,uint32(l3))=l
n=l
k:if uint32(l1)<=uint32(n){goto l
}
d=n
m:v=int32(*_u8(a,uint32(d)))
w=v-9
if 23<uint32(w){goto b
}
if int32(1)<<(uint(w)%32)&8388635==0{goto b
}
x=d+1
if x!=l1{d=x
goto m
}
return l1
a:return e
f:g=l0
n:D=int32(*_u8(a,uint32(g)))
switch D-9{case 0,1,3,4,23,38:goto o
default:f=g
goto h
case 53:goto p
}
q:j=l1
goto g
o:t=g+1
if t!=l1{g=t
goto n
}
goto q
p:return g+1
c:z=y+1
if uint32(l1)<=uint32(z){goto r
}
c=z
s:o=int32(*_u8(a,uint32(c)))
A=o-9
if 23<uint32(A){goto d
}
if int32(1)<<(uint(A)%32)&8388635==0{goto d
}
B=c+1
if B!=l1{c=B
goto s
}
return l1
i:b=f
t:E=int32(*_u8(a,uint32(b)))
switch E-9{case 0,1,3,4,23:goto u
default:case 38,53:goto v
case 52:goto w
}
x:u=b+1
if u!=l1{b=u
goto t
}
l=l1
goto j
w:if f==0{goto x
}
*_i32(a,uint32(l3))=b
y=b
goto c
v: *_i32(a,uint32(l3))=b
return b
u: *_i32(a,uint32(l3))=b
n=b+1
goto k
l:return l1
b:if d==l1{e=d
goto a
}
if v!=61{e=d
goto a
}
y=d
goto c
r:return l1
d:if c==l1{e=c
goto a
}
switch o-34{case 0,5:goto y
default:case 28:e=c
goto a
}
*_i32(a,uint32(l4))=c
q=c+1
if uint32(l1)<=uint32(q){C=q
goto z
}
i=q
A:G=int32(*_u8(a,uint32(i)))
switch G-9{case 0,1,3,4,23,53:goto e
default:}
r=i+1
if uint32(r)<uint32(l1){i=r
goto A
}
C=r
z: *_i32(a,uint32(l4))=0
e=C
goto a
y:k=c+1
if k==l1{e=k
goto a
}
*_i32(a,uint32(l4))=k
h=k
B:F=int32(*_u8(a,uint32(h)))
if o==F{goto C
}
p=h+1
if uint32(p)<uint32(l1){h=p
goto B
}
*_i32(a,uint32(l4))=0
return p
C: *_i32(a,uint32(l5))=h
return h+1
e: *_i32(a,uint32(l5))=i
return i
goto e
}
func Fn4467(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,D,c,l,r,e,s,n,o,h,p,j,k,E,t,F int32
var G,u,i,g,v,w,x,H,I,y,J,f,K,L,N,O int32
var P,Q,R,S,T,z,U,V,A,W,q,B,X,C,Y,b int32
d=0
D=m.G0
c=D-544
m.G0=c
if l1==23248256{goto f
}
v= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+540)=v
w=l0+20
*_i32(a,uint32(c)+12)=w
*_i32(a,uint32(c)+8)=0
x= *_i32(a,uint32(l1)+40)
if x!=0{goto g
}
y=8
J= *_i32(a,uint32(l1)+32)
f=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c+12,c+540,c+16,y,c+y)
a=m.M
K=m.ExcPending
if K!=0{goto e
}
if f==0{goto b
}
L= *_i32(a,uint32(c)+16)
if L== -1{b=d
goto a
}
if f==1{goto b
}
N= *_i32(a,uint32(c)+20)
if N== -1{b=d
goto a
}
if f==2{goto b
}
O= *_i32(a,uint32(c)+24)
if O== -1{b=d
goto a
}
if f==3{goto b
}
P= *_i32(a,uint32(c)+28)
if P== -1{b=d
goto a
}
if f==4{goto b
}
Q= *_i32(a,uint32(c)+32)
if Q== -1{b=d
goto a
}
if f==5{goto b
}
R= *_i32(a,uint32(c)+36)
if R== -1{b=d
goto a
}
if f==6{goto b
}
S= *_i32(a,uint32(c)+40)
if S== -1{b=d
goto a
}
if f==7{goto b
}
T= *_i32(a,uint32(c)+44)
if T== -1{b=d
goto a
}
b:z=1
U= *_i32(a,uint32(c)+540)
if U==0{b=z
goto a
}
h:V= *_i32(a,uint32(l1)+32)
A=m.T0[V].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c+12,c+540,c+16,128,c+8)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
if A==0{goto d
}
q=c+16
B=A
i:X= *_i32(a,uint32(q))
if X!= -1{goto j
}
b=0
a:m.G0=c+544
return b
f:l= *_i32(a,uint32(l0)+4)
if l&512!=0{goto k
}
r= *_i32(a,uint32(l0)+16)
if r!=0{goto l
}
m:if l&64!=0{goto n
}
*_i32(a,uint32(l0)+4)=l|512
b=1
goto a
k:b=1
goto a
l:e=l0+20
s=r
o:n=s-1
o=int32(*_u8(a,uint32(e)))
h=base.I32_extend8_s(o)
if 0<=h{i=e
g=n
goto c
}
if uint32((h+11)&255)<203{b=d
goto a
}
p=int32(*_u8(a,uint32(o&63)+uint32(_consts[44])))
if uint32(n)<uint32(p){b=d
goto a
}
j=int32(*_u8(a,uint32(e)+1))
if j&192!=128{b=d
goto a
}
k=n-p
switch p-2{case 0:goto p
case 1:goto q
default:}
if o&62==0{b=d
goto a
}
i=e+1
g=k
c:if g!=0{e=i+1
s=g
goto o
}
goto m
q:F=int32(*_i8(a,uint32(e)+2))
if-65<F{b=d
goto a
}
G=int32(*_i8(a,uint32(e)+3))
if-65<G{b=d
goto a
}
if base.B2i32(j&48==0)&base.B2i32(h== -16)!=0{b=d
goto a
}
u=e+3
if h!= -12{i=u
g=k
goto c
}
if 143<uint32(j){b=d
goto a
}
i=u
g=k
goto c
p:E=int32(*_i8(a,uint32(e)+2))
if-65<E{b=d
goto a
}
if base.B2i32(j&32==0)&base.B2i32(h== -32)!=0{b=d
goto a
}
t=e+2
if h!= -19{i=t
g=k
goto c
}
if uint32(j)<=159{i=t
g=k
goto c
}
b=d
goto a
n:b=1
goto a
g:H=m.T0[x].(func(*base.Module,int32,int32)int32)(m,w,v)
a=m.M
I=m.ExcPending
if I==0{b=H
goto a
}
e:return 0
r:b=z
goto a
d:Y= *_i32(a,uint32(c)+540)
if Y!=0{goto h
}
goto r
j:C=B-1
if C!=0{q=q+4
B=C
goto i
}
goto d
goto d
}
func Fn4878(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,q,r,d,s,t,u,v,g,e,b,w,x,y int32
var h,z,i,A,B,j,C,k,D,E,c,F,G,H,f,I int32
var J,K,L,N,O,P,Q,R,S,l,T,U,V,W,X,Y int32
var Z,aa,ab int32
var ac,ad,ae int64
_,_,_,_=A,V,X,Z
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
*(*int64)(unsafe.Add(a,_consts[45]))=0
*(*int32)(unsafe.Add(a,_consts[46]))=16777473
q=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
*(*uint8)(unsafe.Add(a,_consts[48]))=uint8(base.B2i32(q!=0))
Fn13406(m,23260688,l1,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d= -384
f:s= *_i32(a,uint32(d)+uint32(_consts[49]))
if s==0{goto g
}
t= *_i32(a,uint32(d)+uint32(_consts[50]))
if t==0{goto h
}
u= *_i32(a,uint32(d)+uint32(_consts[51]))
if u==0{goto i
}
v= *_i32(a,uint32(d)+uint32(_consts[52]))
if v==0{goto j
}
g=d+48
if g!=0{d=g
goto f
}
k:b=Fn11439(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+16)=26
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
x=0
*_u8(a,uint32(b)+46)=uint8(x)
ac= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b)+20)=ac
ad= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(b)+28)=ad
ae= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(b)+36)=ae
y=int32(*(*uint16)(unsafe.Add(a,_consts[56])))
*_u16(a,uint32(b)+44)=uint16(y)
h=Fn11943(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if h==0{goto d
}
i= *_i32(a,uint32(h))
if i==0{goto d
}
A=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,8811225,3647,3648,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:j= *_i32(a,uint32(b)+4)
if j&64!=0{goto c
}
C= *_i32(a,uint32(b))
k=C-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
if j&128!=0{goto l
}
Fn11415(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:E=m.G0
c=E-384
m.G0=c
base.MemoryFill(m,c+8,int32(0),int32(376))
F= *(*int32)(unsafe.Add(a,_consts[57]))
G=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,8812875,11,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+368)=27820432
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=G
f=Fn11599(m,c+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(f)+292)=3654
*(*int32)(unsafe.Add(a,_consts[58]))=f
J=27984184
base.MemoryCopy(m,J,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[59]))=3655
*(*int32)(unsafe.Add(a,_consts[60]))=16
Fn11628(m,f,9169548,11,-1001)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11628(m,L,9321118,9,-1002)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[58]))
Fn11628(m,O,9407796,13,-1003)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
base.MemoryFill(m,c+8,int32(0),int32(376))
Q= *(*int32)(unsafe.Add(a,_consts[57]))
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,8664807,19,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(c)+368)=27820624
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=R
l=Fn11599(m,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l)+292)=3656
*(*int32)(unsafe.Add(a,_consts[61]))=l
U=27984288
base.MemoryCopy(m,U,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[62]))=3657
*(*int32)(unsafe.Add(a,_consts[63]))=24688
*(*int32)(unsafe.Add(a,_consts[64]))=0
m.G0=c+384
V=Fn11936(m,9169536,23,-1001,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9321106,21,-1002,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9407784,25,-1003,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=m.G0
m.G0=ab+32
return 0
e:base.Wasm_trap_unreachable()
for{}
a:return 0
b: *_i32(a,uint32(e)+12)=0
*_i32(a,uint32(e)+8)=3646
*_i32(a,uint32(e)+4)=3645
*_i32(a,uint32(e))=8811225
goto k
g:e=d+27822960
goto b
h:e=d+27822972
goto b
i:e=d+27822984
goto b
j:e=d+27822996
goto b
l:Fn38023(m,b)
a=m.M
goto c
}
func Fn5207(m*base.Module,l0 int32){a:=m.M
var o,g,F,G,H,I,J,b,K,L,N,O,P,Q,R,p int32
var S,q,e,T,r,U,V,h,W,X,s,Y,i,t,u,c int32
var d,Z,aa,ab,ac,ad,v,ae,af,ag,w,f,x,y,z,j int32
var ah,ai,A,aj,B,ak,al,am,k,C,an,ao,l,D,n,E int32
var ap,aq,ar int32
_,_,_=V,Z,ao
o=0
*_i32(a,uint32(l0)+48)=o
*_i32(a,uint32(l0)+32)=o
g= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=g|16
if g&8!=0{goto e
}
b= *_i32(a,uint32(l0)+20)
if b==0{goto f
}
if g&4!=0{goto g
}
i= *_i32(a,uint32(l0)+12)
if uint32(b)<9{goto b
}
t=0-i
if uint32(int32(uint32(t)>>2))<=uint32(b){goto b
}
u= *_i32(a,uint32(l0)+16)
c=t
h:if uint32(b)<uint32(int32(uint32(c)>>2)){c=int32(uint32(c)>>1)
goto h
}
d=c<<2
Z=27990356
aa= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(l0)+16)=d+aa
ab= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ab+(d+b<<5+4)&-8
*_i32(a,uint32(l0)+12)=0-c
if d!=0{goto i
}
j:ad= *_i32(a,uint32(l0)+20)
v=ad<<5
if v!=0{goto k
}
l:af=int32(*_u8(a,uint32(l0)+4))
if af&64==0{goto m
}
n:w= *_i32(a,uint32(l0)+20)
if w==0{goto c
}
f=8
x=0
y=w
o:z= *_i32(a,uint32(l0)+16)
j=z+f
ah=int32(*_u8(a,uint32(j)))
if ah!=0{goto p
}
k=y
q:C=x+1
if uint32(C)<uint32(k){f=f+32
x=C
y=k
goto o
}
c:return
e:F= *(*int32)(unsafe.Add(a,_consts[65]))
G=int32(*_u8(a,uint32(F)+296))
if G!=0{J= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=23276052-J<<2
return
}
H= *(*int32)(unsafe.Add(a,_consts[66]))
I= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=H-I<<2+124
return
f:K= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l0)+12)
Fn11415(m,K+L<<2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+12)= -2
O= *(*int32)(unsafe.Add(a,_consts[65]))
P=int32(*_u8(a,uint32(O)+296))
Q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=Q|8
R= *(*int32)(unsafe.Add(a,_consts[66]))
if P!=0{goto r
}
p=R+132
s: *_i32(a,uint32(l0)+16)=p
return
a:return
r:p=23276060
goto s
g:S= *_i32(a,uint32(l0)+12)
q=S<<2
e=b<<4-q
T= *_i32(a,uint32(l0)+16)
r=T+q
U=int32(*_u8(a,uint32(l0)+4))
if U&64!=0{goto t
}
W=Fn5220(m,r,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
s=W
u:Y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=s-Y<<2
return
t:V=27990356
h= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=h+(e+7)&-8
if e!=0{goto v
}
w:s=h
goto u
v:base.MemoryCopy(m,h,r,e)
goto w
b:an= *_i32(a,uint32(l0)+16)
ao=27990356
l= *(*int32)(unsafe.Add(a,_consts[67]))
D=i<<2
n=b<<5-D
*(*int32)(unsafe.Add(a,_consts[67]))=l+(n+4)&-8
E=D+an
if n!=0{goto x
}
y:ap=int32(*_u8(a,uint32(l0)+4))
if ap&64==0{goto z
}
d:ar= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=l-ar<<2
goto c
i:ac= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,ac-d,int32(255),d)
goto j
k:ae= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,ae,u,v)
goto l
m:Fn11415(m,u+i<<2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto n
p:ai= *_i32(a,uint32(l0)+12)
A=8
aj= *_i32(a,uint32(j+A))
B=(ai|aj)<<2
ak= *_i32(a,uint32(z+B))
*_i32(a,uint32(j+4))=ak
al= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(al+B))=f-A
am= *_i32(a,uint32(l0)+20)
k=am
goto q
x:base.MemoryCopy(m,l,E,n)
goto y
z:Fn11415(m,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
goto d
}
func Fn5391(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,E,b,e,F,f,r,s,G,H,I,g,i,J,t,K int32
var L,j,N,u,O,P,Q,v,c,h,R,S,T,U,V,w int32
var W,x,X,Y,y,Z,k,aa,z,ab,l,ac,ad,ae,af,ag int32
var ah,ai,aj,A,B,n,o,p,q,ak int32
var al,am,an,ao,C,D int64
d=0
E=m.G0
b=E-96
m.G0=b
*_i64(a,uint32(b)+16)=2
base.MemoryFill(m,b+24,d,int32(72))
e= *_i32(a,uint32(l0)+28)
if uint32(e-6)<=4294967291{goto i
}
f=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r!=6{goto j
}
I= *_i32(a,uint32(f))
*_i32(a,uint32(b)+64)=I
e:g=0
if e==2{c=g
goto c
}
i=l0+80
J=int32(*_u8(a,uint32(l0)+88))
if J==4{goto k
}
t=3
K=Fn11526(m,i,b+16,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{A=i
B=t
goto f
}
l:if uint32(e)<4{c=g
goto c
}
j=l0+96
N=int32(*_u8(a,uint32(l0)+104))
if N==4{goto m
}
u=4
O=Fn11526(m,j,b+72,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{A=j
B=u
goto f
}
n:if e!=5{c=g
goto c
}
Q=int32(*_u8(a,uint32(l0)+120))
if Q!=1{goto o
}
v=0
p:c=v
c:h= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(h-32))
if R==0{goto q
}
V=int32(*_u8(a,uint32(h-82)))
if V&16!=0{goto r
}
ao= *_i64(a,uint32(b)+16)
*_u32(a,uint32(b)+88)=uint32(ao)
x= *_i32(a,uint32(b)+64)
if x!=0{goto s
}
C= *_i64(a,uint32(b)+56)
if C<=0{goto t
}
D=C-1
u: *_i64(a,uint32(b)+56)=D
if c==0{goto g
}
y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+48)=y
Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+44)=Z
k= *_i32(a,uint32(c))
*_i32(a,uint32(b)+40)=k
if y&65280==0{goto g
}
aa= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aa+1
g:z= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+32)=z
ab= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+28)=ab
l= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+24)=l
if z&65280!=0{goto v
}
w:ad=Fn5376(m,b+24,h-96,base.B2i32(l2!=0))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto x
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+96
return
d:Fn11503(m,q,p,0,o,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
i:Fn11502(m,2,5)
a=m.M
F=m.ExcPending
if F==0{n=d
o=d
p=d
q=1
goto d
}
a:return
j:if r==4{goto y
}
s=1
G=Fn11533(m,f,b- -64,b+56,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto e
}
n=f
o=28
p=s
q=9
goto d
y:al= *_i64(a,uint32(f))
*_i64(a,uint32(b)+56)=al
goto e
f:n=A
o=g
p=B
q=9
goto d
k:am= *_i64(a,uint32(i))
*_i64(a,uint32(b)+16)=am
goto l
m:an= *_i64(a,uint32(j))
*_i64(a,uint32(b)+72)=an
goto n
o:v=l0+112
goto p
q:S= *_i32(a,uint32(h)+16)
T= *_i32(a,uint32(S)+4)
*_i32(a,uint32(b))=T+20
Fn13876(m,0,9022203,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
r:w=0
Fn13876(m,w,8852646,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
t:Fn11511(m,1,9426023,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
s:X= *_i32(a,uint32(x)+16)
if X!=0{D= -1
goto u
}
Fn11516(m,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
v:ac= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ac+1
goto w
x:af=int32(*_u8(a,uint32(b)+32))
if af!=0{goto z
}
A:ah=int32(*_u8(a,uint32(b)+48))
if ah!=0{goto B
}
h: *_i32(a,uint32(l1)+8)=2
goto b
z:Fn13803(m,b+24)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto A
B:Fn13803(m,b+40)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto h
goto h
}
func Fn5479(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,r,A,s,B,C,t,u,v,D int64
var e,b,E,F,G,w,d,H,I,J,K,L,N,O,f,P int32
var Q,R,g,S,T,U,V,h,W,i,x,X,y,z,Y,Z int32
var aa,ab,ac,ad,j,ae,af,ag,ah,ai,aj,c,ak,al,am,an int32
var ao,k,ap,aq,ar,as,at,l,au,av int32
_=Z
n=0
e=m.G0
b=e+ -64
m.G0=b
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=n
E= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=e+ -16
*_i32(a,uint32(b)+36)=e+ -24
F=Fn11538(m,E,8792742,e+-32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F== -1{goto b
}
w= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(w-8))
H= *_i32(a,uint32(d)+60)
if H==0{goto f
}
o= *_i64(a,uint32(b)+48)
if o==0{goto g
}
q=o
h:if uint64(q-5)<=18446744073709551612{goto i
}
r= *_i64(a,uint32(b)+40)
if r<0{goto j
}
if 2147483648<=uint64(r){goto k
}
l:f= *_i32(a,uint32(d)+4)
P= *_i32(a,uint32(f))
Q=Fn36646(m,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto m
}
V= *_i32(a,uint32(f))
h=Fn36658(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
A= *_i64(a,uint32(b)+40)
if A==0{c=h
goto d
}
if h!=0{c=h
goto d
}
i= *_i32(a,uint32(f))
if i==0{goto n
}
x= *_i32(a,uint32(i)+672)
if x== -1{goto o
}
y=x
p:z=y
q:Y= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+60)=12289
*_i32(a,uint32(b)+56)=z
Z=Fn14047(m,e+-8,1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(f))
ac=Fn36646(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto r
}
ah= *_i32(a,uint32(f))
ai=Fn36658(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
d:if c==0{goto s
}
ak=Fn13254(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ak
s= *_i64(a,uint32(b)+48)
if uint64(s-3)<=1{goto t
}
t=s
u:u=2
v=t-u
if uint64(u)<uint64(v){goto c
}
if base.I32_wrap_i64(v)==1{goto c
}
ar= *_i32(a,uint32(c))
Fn11555(m,l1,8965495,7,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
D=int64(*_i32(a,uint32(c)+4))
Fn11550(m,l1,9017198,3,D)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
l= *_i32(a,uint32(c)+8)
if l==0{goto c
}
au=int32(*_u8(a,uint32(l)))
if au==0{goto c
}
Fn11555(m,l1,9077431,7,l)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c:Fn38023(m,c)
a=m.M
b:m.G0=b- -64
return
a:return
f:I= *_i32(a,uint32(w)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b))=J+20
Fn13876(m,0,9022203,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:p=int64(*_u16(a,uint32(d)+38))
*_i64(a,uint32(b)+48)=p
q=p
goto h
i:Fn11511(m,1,9252783,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
j:Fn11511(m,2,9434711,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
k: *_i32(a,uint32(b)+16)=2147483647
Fn10898(m,0,2,9098456,e+-48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i64(a,uint32(b)+40)=2147483647
goto l
m:g=0
Fn5482(m,d,g,7,g,g,9124182,1290)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn37990(m,d+32,9432357)
a=m.M
if T!=0{goto v
}
w: *_i32(a,uint32(l1)+8)=2
goto b
v:Fn5343(m,d,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto w
n:z= -1
goto q
o:X= *_i32(a,uint32(i)+332)
y=X
goto p
r:j=0
Fn5482(m,d,j,7,j,j,9124182,1300)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn37990(m,d+32,9432357)
a=m.M
if af!=0{goto x
}
y: *_i32(a,uint32(l1)+8)=2
goto b
x:Fn5343(m,d,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto y
s: *_i32(a,uint32(l1)+8)=2
goto b
t:am= *_i32(a,uint32(c))
Fn11563(m,l1,0,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
B=int64(*_i32(a,uint32(c)+4))
Fn11558(m,l1,1,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
k= *_i32(a,uint32(c)+8)
if k==0{goto e
}
ap=int32(*_u8(a,uint32(k)))
if ap==0{goto e
}
Fn11563(m,l1,2,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:C= *_i64(a,uint32(b)+48)
t=C
goto u
}
func Fn5753(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,b,ae,af,ag,C,D,ah,ai,aj,ak,al,E,F,G,am int32
var an,ao,ap,aq,ar,H,n,I,o,p,as,J,at,d,K,L int32
var N,O,q,e,r,f,s,au,av,t,P,Q,R,i,j,aw int32
var ax,ay,S,c,az,g,u,aA,T,v,w,x,U,V,W,y int32
var X,z,aB,aC,Y,aD,aE,A,aF,aG,aH,aI,aJ,Z,aK,k int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,l,aV,aW,aX,aY,aZ int32
var B,aa,a0,a1,h,ab,a2,ac,a3 int32
_,_,_,_,_,_,_=ai,am,aq,aG,aO,aT,a1
ad=m.G0
b=ad-96
m.G0=b
ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+88
af=Fn11538(m,ae,9240643,b+80)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{goto b
}
C= *_i32(a,uint32(b)+88)
D= *_i32(a,uint32(C)+16)
if D==0{goto j
}
ak=Fn5825(m,C+20,D,0,8,b+84,b+92)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak== -1{goto k
}
H= *(*int32)(unsafe.Add(a,_consts[68]))
if H!=0{d=H
goto d
}
n=0
I= *(*int32)(unsafe.Add(a,_consts[69]))
if I==n{d=n
goto d
}
o=I
l:p= *_i32(a,uint32(o)+12)
if p!=0{goto m
}
n:J= *_i32(a,uint32(o)+32)
if J!=0{o=J
goto l
}
d=n
d:if d==0{goto c
}
K= *_i32(a,uint32(d)+16)
if uint32(K)<7{goto c
}
L=d+20
N=9439202
O=int32(*_u8(a,uint32(L)))
if O!=0{goto o
}
R=N
p:i=R
j=0
e:aw=Fn37838(m,j)
a=m.M
ax=int32(*_u8(a,uint32(i)))
ay=Fn37838(m,ax)
a=m.M
if aw-ay!=0{goto c
}
S=0
c=Fn5851(m,L,K,S,2,S)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c==0{goto c
}
g= *_i32(a,uint32(b)+88)
if g!=c{goto q
}
r:aB=int32(*_u8(a,uint32(c)+4))
if aB&64!=0{A=g
goto g
}
aC= *_i32(a,uint32(c))
Y=aC-1
*_i32(a,uint32(c))=Y
if Y!=0{A=g
goto g
}
Fn11415(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+88)
A=aE
g: *_i32(a,uint32(b)+64)=A
aF= *(*int32)(unsafe.Add(a,_consts[70]))
aG=Fn11991(m,aF,0,8866242,b- -64)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:m.G0=b+96
return
a:return
j:ah= *(*int32)(unsafe.Add(a,_consts[70]))
ai=Fn11991(m,ah,0,9598992,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
k:E= *(*int32)(unsafe.Add(a,_consts[70]))
F= *_i32(a,uint32(b)+88)
G= *_i32(a,uint32(b)+92)
if G!=0{goto s
}
*_i32(a,uint32(b))=F
aq=Fn11991(m,E,0,9596422,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
s: *_i32(a,uint32(b)+20)=G
*_i32(a,uint32(b)+16)=F
am=Fn11991(m,E,0,8633267,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+92)
Fn11415(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
c:k= *_i32(a,uint32(b)+84)
aL=int32(*_u8(a,uint32(k)+269))
if aL&1!=0{goto t
}
aQ= *_i32(a,uint32(k)+216)
if aQ!=0{goto u
}
l= *_i32(a,uint32(k))
aV=int32(*_u8(a,uint32(l)+4))
if aV&64==0{goto v
}
w: *(*int64)(unsafe.Add(a,_consts[71]))=0
*(*int32)(unsafe.Add(a,_consts[72]))=0
*_i32(a,uint32(b)+88)=l
Fn5828(m,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+88)
aZ=m.G0
B=aZ-16
m.G0=B
aa=Fn14097(m,aY+20,B+12,28254700,28254704,1)
a=m.M
if aa== -1{goto x
}
a0= *(*int32)(unsafe.Add(a,_consts[73]))
a1=Fn37760(m,aa,a0)
a=m.M
y:m.G0=B+16
h= *_i32(a,uint32(b)+88)
ab= *_i32(a,uint32(h)+4)
if ab&64!=0{goto f
}
a2= *_i32(a,uint32(h))
ac=a2-1
*_i32(a,uint32(h))=ac
if ac!=0{goto f
}
if ab&128!=0{goto z
}
Fn11415(m,h)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=3
goto b
A:at= *_i32(a,uint32(p)+104)
d=at
goto d
m:as=int32(*_u8(a,uint32(p)))
if as!=1{goto A
}
goto n
o:q=d+21
e=N
r=6
f=O
B:s=int32(*_u8(a,uint32(e)))
if s==0{i=e
j=f
goto e
}
if r==0{i=e
j=f
goto e
}
if f!=s{goto C
}
D:t=1
P=e+t
Q=int32(*_u8(a,uint32(q)))
if Q!=0{q=q+t
e=P
r=r-t
f=Q
goto B
}
R=P
goto p
C:au=Fn37838(m,f)
a=m.M
av=Fn37838(m,s)
a=m.M
if au!=av{i=e
j=f
goto e
}
goto D
h:aI=int32(*_u8(a,uint32(c)+4))
if aI&64!=0{goto c
}
aJ= *_i32(a,uint32(c))
Z=aJ-1
*_i32(a,uint32(c))=Z
if Z!=0{goto c
}
Fn11415(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
q:u= *_i32(a,uint32(c)+16)
aA= *_i32(a,uint32(g)+16)
if u!=aA{goto h
}
T=20
v=0
if u==v{z=v
goto i
}
w=c+T
x=g+T
U=u
E:V=int32(*_u8(a,uint32(w)))
W=int32(*_u8(a,uint32(x)))
if V==W{goto F
}
z=V-W
i:if z!=0{goto h
}
goto r
F:y=1
X=U-y
if X!=0{w=w+y
x=x+y
U=X
goto E
}
z=v
goto i
t:aM= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+48)=aM
aN= *(*int32)(unsafe.Add(a,_consts[70]))
aO=Fn11991(m,aN,0,9555826,b+48)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
u:aR= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+32)=aR
aS= *(*int32)(unsafe.Add(a,_consts[70]))
aT=Fn11991(m,aS,0,9555891,b+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
v:aW= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aW+1
goto w
x: *(*int32)(unsafe.Add(a,_consts[23]))=44
goto y
z:Fn38023(m,h)
a=m.M
goto f
}
func Fn6389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,ac,b,D,d,j,ad,ae,E,F,q,af,k,G,r,H int32
var I,J,s,K,L,N,O,ag,t,e,f,g,ah,P,ai,u int32
var Q,aj,ak,R,l,n,al,am,S,T,v,o,U,w,x,y int32
var an,V,W,z,A,ao,X,Y,B,C,Z,p,h,i,ap,aq int32
var ar,as,at,au,aa,av,ab int32
c=0
ac=m.G0
b=ac-16
m.G0=b
*_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=0
D=1
d= *_i32(a,uint32(l0)+28)
if l4!=0{goto k
}
j=D
l:if uint32(d)<uint32(j){goto m
}
ae=int32(*_u8(a,uint32(l0)+27))
if ae&8==0{goto n
}
E=d
F=10
o:q=0
Fn11503(m,F,E,q,q,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:ab= -1
p:m.G0=b+16
return ab
n:k=l0+48
if d==j{goto q
}
if l4!=0{goto g
}
w=0
x=c
y=c
r:Fn6483(m,b,d,l2,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
V=d-l4
if V==0{p=w
h=x
i=y
goto c
}
W=V
z=65535
A=k
s:Fn6527(m,b,A,l1,l7)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if l7==0{C=z
goto h
}
X=65535
Y=z&X
B=int32(*_u16(a,uint32(l7)))
if Y==X{C=B
goto h
}
if B&65535!=Y{goto i
}
C=B
h:Z=W-1
if Z!=0{W=Z
z=C
A=A+16
goto s
}
p=w
h=x
i=y
c:switch p&255-4{case 0:goto t
case 1:goto u
default:}
d:ar= *_i32(a,uint32(b))
*_i32(a,uint32(l5))=ar
as= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l6))=as
ab=0
goto p
k:j=2
goto l
m:Fn11502(m,j,-1)
a=m.M
ad=m.ExcPending
if ad==0{E=c
F=D
goto o
}
a:return 0
i:at= *_i32(a,uint32(b))
Fn11415(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
aa=0
Fn10898(m,aa,2,9599742,aa)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
e:if t==0{w=e
x=f
y=g
goto r
}
ah= *_i32(a,uint32(k))
P= *_i32(a,uint32(ah)+24)
if P==0{goto b
}
Fn6483(m,b,P+l4,l2,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
u= *_i32(a,uint32(k))
Q= *_i32(a,uint32(u)+20)
if Q==0{p=e
h=f
i=g
goto c
}
aj= *_i32(a,uint32(u)+8)
ak= *_i32(a,uint32(u)+16)
R=Q
l=65535
n=ak
v:al=int32(*_u8(a,uint32(n+8)))
if al==0{o=l
goto f
}
Fn6527(m,b,n,l1,l7)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if l7==0{o=l
goto f
}
S=65535
T=l&S
v=int32(*_u16(a,uint32(l7)))
if T==S{o=v
goto f
}
if v&65535!=T{goto i
}
o=v
f:U=R-1
if U!=0{R=U
l=o
n=n+(32-aj<<2&16)
goto v
}
p=e
h=f
i=g
goto c
j:K= *_i32(a,uint32(I))
L= *_i32(a,uint32(J))
N= *_i32(a,uint32(H))
switch N&255-4{case 0:t=s
e=N
f=L
g=K
goto e
case 1:goto w
default:}
O=0
Fn10898(m,O,2,8949755,O)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
g:r=k+d<<4
H=r-8
I=r-12
J=r-16
s=0
goto j
x:if G!=7{goto g
}
H=l0+72
I=l0+68
J=l0- -64
s=1
goto j
q:G=int32(*_u8(a,uint32(l0)+56))
if l4!=0{goto x
}
t=base.B2i32(G==7)
e=0
f=c
g=c
goto e
w:t=s
e=5
f=L
g=K
goto e
t:Fn6521(m,b,base.I64_extend_i32_u(h)|base.I64_extend_i32_u(i)<<32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
u:Fn6519(m,b,base.F64_reinterpret_i64(base.I64_extend_i32_u(h)|base.I64_extend_i32_u(i)<<32))
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
goto d
}
func Fn6415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,ar,b,as,at,au,G,r,H,av,I,h,J,n,aw,ax int32
var i,K,L,ay,g,N,O,P,s,t,Q,az,R,aA,S,u int32
var T,v,aB,aC,aD,w,U,V,x,y,W,aE,X,aF,Y,z int32
var Z,A,aG,aa,ab,ac,B,C,ad,aH,ae,aI,af,D,ag,E int32
var aJ,aK,aL,aM,c,ah,ai,aj,ak,al,am,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,an int32
var F,ao,j,k,l,a1,a2,a3,a4,a5,a6,d,e,f,ap,p int64
var q,aq int64
o=0
F=0
ar=m.G0
b=ar-48
m.G0=b
*_i32(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=F
*_i32(a,uint32(b)+16)=o
as= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b)+8)=b+20
*_i32(a,uint32(b)+12)=b+16
at=Fn11538(m,as,9140557,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!= -1{goto h
}
an= -1
i:m.G0=b+48
return an
a:return 0
h:G= *_i32(a,uint32(b)+16)
if G==0{goto c
}
r= *_i32(a,uint32(G))
H= *_i32(a,uint32(r)+20)
if H==0{goto c
}
av= *_i32(a,uint32(r)+16)
ao= -1
I=0
j=ao
k=ao
h=o
J=H
n=av
l=F
j:aw=int32(*_u8(a,uint32(r)+8))
if aw&4!=0{goto k
}
ax= *_i32(a,uint32(n)+24)
i=ax
K=n+32
l:L=int32(*_u8(a,uint32(n)+8))
if L==0{d=j
e=k
c=h
f=l
goto b
}
if i==0{d=j
e=k
c=h
f=l
goto b
}
if L==10{goto m
}
g=n
n:N= *_i32(a,uint32(i)+16)
if N==5{goto o
}
w=N
p:if w==6{goto q
}
aa=w
r:if aa!=4{d=j
e=k
c=h
f=l
goto b
}
ab=i+20
ac=8808109
if ab==ac{goto s
}
B=ab
C=ac
ad=4
t:aH=int32(*_u8(a,uint32(B)))
ae=int32(*_u8(a,uint32(aH)+uint32(_consts[74])))
aI=int32(*_u8(a,uint32(C)))
af=int32(*_u8(a,uint32(aI)+uint32(_consts[74])))
if ae==af{goto u
}
E=ae-af
d:if E!=0{d=j
e=k
c=h
f=l
goto b
}
aJ=int32(*_u8(a,uint32(g)+8))
if aJ!=4{goto v
}
a3= *_i64(a,uint32(g))
d=j
e=k
c=1
f=a3
b:ah=J-1
if ah!=0{I=i
j=d
k=e
h=c
J=ah
n=K
l=f
goto j
}
if c!=0{goto w
}
ai=0
x:p=d
q=e
aj=c
aq=f
ak=ai
y:if 0<=p{goto z
}
al=2
A:if 0<=q{goto B
}
am=0
C:Fn6483(m,b+24,ak+al+am,9210971,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+44)
aP= *_i32(a,uint32(b)+40)
Fn6525(m,b+24,aO,aP,l1,l4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+20)
Fn6523(m,b+24,aR,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aj!=0{goto D
}
E:if 0<=p{goto F
}
G:if 0<=q{goto H
}
e:aZ= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l2))=aZ
a0= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l3))=a0
an=0
goto i
c:ap= -1
p=ap
q=ap
aj=o
aq=F
ak=0
goto y
k:i=I
K=n+16
goto l
m:ay= *_i32(a,uint32(n))
g=ay+8
goto n
o:O=i+20
P=8478461
if O==P{goto I
}
s=O
t=P
Q=5
J:az=int32(*_u8(a,uint32(s)))
R=int32(*_u8(a,uint32(az)+uint32(_consts[74])))
aA=int32(*_u8(a,uint32(t)))
S=int32(*_u8(a,uint32(aA)+uint32(_consts[74])))
if R==S{goto K
}
v=R-S
f:if v==0{goto L
}
aD= *_i32(a,uint32(i)+16)
w=aD
goto p
I:v=0
goto f
M:v=0
goto f
K:u=1
T=Q-u
if T!=0{s=s+u
t=t+u
Q=T
goto J
}
goto M
L:aB=int32(*_u8(a,uint32(g)+8))
if aB==4{goto N
}
a2=Fn13641(m,g,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=a2
e=k
c=h
f=l
goto b
N:a1= *_i64(a,uint32(g))
d=a1
e=k
c=h
f=l
goto b
v:a6=Fn13641(m,g,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d=j
e=k
c=1
f=a6
goto b
O:aK=int32(*_u8(a,uint32(g)+8))
if aK==4{goto P
}
a5=Fn13641(m,g,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=j
e=a5
c=h
f=l
goto b
q:U=i+20
V=8762357
if U==V{goto Q
}
x=U
y=V
W=6
R:aE=int32(*_u8(a,uint32(x)))
X=int32(*_u8(a,uint32(aE)+uint32(_consts[74])))
aF=int32(*_u8(a,uint32(y)))
Y=int32(*_u8(a,uint32(aF)+uint32(_consts[74])))
if X==Y{goto S
}
A=X-Y
g:if A==0{goto O
}
aG= *_i32(a,uint32(i)+16)
aa=aG
goto r
Q:A=0
goto g
T:A=0
goto g
S:z=1
Z=W-z
if Z!=0{x=x+z
y=y+z
W=Z
goto R
}
goto T
s:E=0
goto d
U:E=0
goto d
u:D=1
ag=ad-D
if ag!=0{B=B+D
C=C+D
ad=ag
goto t
}
goto U
P:a4= *_i64(a,uint32(g))
d=j
e=a4
c=h
f=l
goto b
w:ai=2
goto x
z:al=4
goto A
B:am=2
goto C
D:Fn6484(m,b+24,9267692,4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn6521(m,b+24,aq)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto E
F:Fn6484(m,b+24,9187542,5)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn6521(m,b+24,p)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l5))= -559038242
goto G
H:Fn6484(m,b+24,9250440,6)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn6521(m,b+24,q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto e
goto e
}
func Fn6443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,F,b,G,o,H,I,J,g,p,j,q,K,L,k,N int32
var r,s,t,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var u,ab,c,v,h,w,ac,ad,x,e,y,ae,af,f,ag,z int32
var ah,ai,A,B,aj,ak,C,al,am,l int32
var D,i,an,n,ao,ap,aq,E int64
d=0
D=0
F=m.G0
b=F-96
m.G0=b
*_i32(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=D
*_i64(a,uint32(b)+64)=D
*_u8(a,uint32(b)+63)=uint8(d)
*_u8(a,uint32(b)+62)=uint8(d)
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+62
*_i32(a,uint32(b+24))=b+63
*_i32(a,uint32(b+20))=b- -64
*_i32(a,uint32(b+16))=b+76
*_i32(a,uint32(b)+12)=b+44
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+56
o= -1
H=Fn11538(m,G,9140261,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{l=o
goto b
}
J= *_i32(a,uint32(b)+76)
g= *_i32(a,uint32(J))
p= *_i32(a,uint32(g)+24)
if p==0{l=o
goto b
}
i= *_i64(a,uint32(b)+64)
if 0<=i{goto d
}
e:q=0
Fn10898(m,q,2,8862648,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+63))
an= *_i64(a,uint32(b)+64)
k=L
n=an
c:N=int32(*_u8(a,uint32(b)+62))
r=1
if k&r!=0{goto f
}
s=2
g:if 0<n{goto h
}
t=0
i:Fn6483(m,b+80,N|p<<(uint(r)%32)+t+2,9319182,4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+56)
Q= *_i32(a,uint32(b)+48)
Fn6525(m,b+80,P,Q,l1,l4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(b)+62))
if S==1{goto j
}
k:ao= *_i64(a,uint32(b)+64)
if 0<ao{goto l
}
m:Y= *_i32(a,uint32(b)+52)
Z= *_i32(a,uint32(b)+44)
Fn6484(m,b+80,Y,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u= *_i32(a,uint32(g)+20)
if u!=0{goto n
}
o:al= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l2))=al
am= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l3))=am
l=0
b:m.G0=b+96
return l
a:return 0
d:j=int32(*_u8(a,uint32(b)+63))
if i!=0{k=j
n=i
goto c
}
if j&1==0{k=j
n=i
goto c
}
goto e
f:s=3
goto g
h:t=s
goto i
j:Fn6484(m,b+80,9255829,10)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto k
l:Fn6484(m,b+80,9250440,6)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(b)+63))
if V==1{goto p
}
q:ap= *_i64(a,uint32(b)+64)
Fn6521(m,b+80,ap)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto m
p:Fn6484(m,b+80,8389855,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto q
n:ab= *_i32(a,uint32(g)+16)
c=ab
v=u
h=d
w=d
r:ac=int32(*_u8(a,uint32(g)+8))
if ac&4!=0{goto s
}
ad= *_i32(a,uint32(c)+24)
aq= *_i64(a,uint32(c)+16)
E=aq
x=h
e=ad
y=c+32
t:ae=int32(*_u8(a,uint32(c)+8))
if ae!=0{goto u
}
v:C=v-1
if C!=0{c=y
v=C
h=x
w=e
goto r
}
goto o
s:E=base.I64_extend_i32_u(h)
x=h+1
e=w
y=c+16
goto t
u:af=m.G0
f=af-144
m.G0=f
if e!=0{goto w
}
*_i64(a,uint32(f))=E
z=f+16
ah=Fn11088(m,z,128,9012999,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
A=z
B=ah
x:Fn6484(m,b+80,A,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
m.G0=f+144
Fn6523(m,b+80,c,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto v
w:ag= *_i32(a,uint32(e)+16)
A=e+20
B=ag
goto x
}
func Fn6457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,W,b,i,X,n,Y,Z,q,r,aa,s,o,ab,ac,t int32
var u,ad,v,w,x,y,z,A,ae,e,B,C,D,E,F,af int32
var f,p,ag,G,ah,ai,d,g,H,I,aj,ak,al,am,J,an int32
var ao,K,ap,aq,L,ar,as,N,at,au,av,O,P,j,k,l int32
var Q,R,S,T,aw,U int32
var V,ax,h,ay,az int64
c=0
W=m.G0
b=W-32
m.G0=b
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)= -1
i= *_i32(a,uint32(l0)+28)
if uint32(i-6)<=4294967291{goto i
}
n=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==6{goto j
}
q=1
r=Fn11520(m,n,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if r==0{O=n
P=q
goto e
}
s=r
k:o=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==6{goto l
}
t=2
u=Fn11520(m,o,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if u==0{O=o
P=t
goto e
}
v=u
m:if i==2{goto n
}
w=int32(*_u8(a,uint32(l0)+88))
if w==3{e=1
goto f
}
x=2
if w!=x{goto o
}
e=0
f:if uint32(i)<4{goto p
}
B=int32(*_u8(a,uint32(l0)+104))
if B==3{f=1
goto g
}
C=2
if B!=C{goto q
}
f=0
g:if i!=5{goto r
}
p=l0+112
ag=int32(*_u8(a,uint32(l0)+120))
if ag==4{goto s
}
G=5
ah=Fn11526(m,p,b+8,G)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto t
}
ax= *_i64(a,uint32(b)+8)
h=ax
d=e
g=f
b:if 0<=h{goto u
}
H=4
v:if d!=0{goto w
}
I=4
x:Fn6483(m,b+16,I,9254085,5)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn6526(m,b+16,s,l1,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if g!=0{goto y
}
Fn6484(m,b+16,9250440,6)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
z:if d!=0{goto A
}
J=9359020
B:Fn6484(m,b+16,J,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn6524(m,b+16,v)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ay= *_i64(a,uint32(b)+8)
K=base.B2i32(ay<0)
if K|(d^1)==0{goto C
}
if K==0{goto D
}
as= *_i32(a,uint32(l0)+28)
if as!=5{goto c
}
N=0
Fn10898(m,N,2,9436068,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:au= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=au
av= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=av
U=0
E:m.G0=b+32
return U
h:Fn11503(m,T,R,0,S,Q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
U= -1
goto E
i:Fn11502(m,2,5)
a=m.M
X=m.ExcPending
if X==0{Q=c
R=c
S=c
T=1
goto h
}
a:return 0
d:Q=j
R=k
S=l
T=9
goto h
e:j=O
k=P
l=4
goto d
j:Z= *_i32(a,uint32(n))
s=Z
goto k
l:ac= *_i32(a,uint32(o))
v=ac
goto m
n:h= -1
d=c
g=c
goto b
o:y=3
z=l0+80
A=Fn11523(m,z,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if A==2{j=z
k=y
l=x
goto d
}
e=base.B2i32(A!=0)
goto f
p:h= -1
d=e
g=c
goto b
q:D=4
E=l0+96
F=Fn11523(m,E,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if F==2{j=E
k=D
l=C
goto d
}
f=base.B2i32(F!=0)
goto g
r:h= -1
d=e
g=f
goto b
s:V= *_i64(a,uint32(p))
*_i64(a,uint32(b)+8)=V
h=V
d=e
g=f
goto b
t:j=p
k=G
l=0
goto d
u:H=6
goto v
w:I=H
goto x
y:Fn6484(m,b+16,9313536,5)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto z
A:J=8389855
goto B
C:Fn6484(m,b+16,9193385,5)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
az= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,az)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
D:L=0
Fn10898(m,L,2,8851579,L)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
goto c
}
func Fn6973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,Y,Z,x,aa,c,f,ab,ac,y,z,d,e,A,B,p int32
var q,r,s,C,D,E,i,j,ad,ae,F,G,af,h,t,H int32
var u,ag,ah,ai,I,J,K,g,L,aj,ak,N,al,O,am,P int32
var Q,k,an,R,v,l,ao,S,T,b,ap,aq,U,ar,as,at int32
var au,av,aw,ax,w,ay,az,aA,V,W,aB int32
var aC,X,n,aD,aE int64
_=ad
o=l0+24
Y=int32(*_u16(a,uint32(l0)+uint32(_consts[75])))
Z= *_i32(a,uint32(o+Y<<2))
x= *_i32(a,uint32(Z)+40)
if x!=0{goto g
}
c=1
h:f=Fn11462(m,c<<2)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if c<=0{goto i
}
y=c&7
z=0
if 8<=uint32(c){goto j
}
q=z
k:r=f+q<<2
s=q
C=y
l: *_i32(a,uint32(r))=s
D=1
E=C-D
if E!=0{r=r+4
s=s+D
C=E
goto l
}
m:if c!=1{goto n
}
o:h=f
t=0
H=c
p:u= *_i32(a,uint32(h))
if l3!=0{goto q
}
ai=int32(*_u16(a,uint32(l0)+uint32(_consts[75])))
I= *_i32(a,uint32(o+ai<<2))
if u==0{goto r
}
J=I
K=f+t<<2
s:g= *_i32(a,uint32(J)+40)
if g==0{goto a
}
n=base.I64_extend_i32_s(u)
L=0
aj=int32(*_u8(a,uint32(g)+8))
if aj&4!=0{goto t
}
O= *_i32(a,uint32(g)+16)
am= *_i32(a,uint32(g)+12)
P= *_i32(a,uint32(O+(am|base.I32_wrap_i64(n))<<2))
if P== -1{v=L
goto c
}
Q=P
u:k=Q+O
aE= *_i64(a,uint32(k)+16)
if aE!=n{goto d
}
an= *_i32(a,uint32(k)+24)
if an!=0{goto d
}
l=k
e:if l==0{goto a
}
ao= *_i32(a,uint32(l))
S=ao
T=K
v:b= *_i32(a,uint32(S))
if b==0{goto a
}
ap= *_i32(a,uint32(T))
if ap==0{goto f
}
aq=int32(*_u8(a,uint32(b)+184))
if aq!=0{goto f
}
U=Fn6957(m,b,9835418,18)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_u8(a,uint32(b)+184)=uint8(base.B2i32(U==0))
if U!=0{goto a
}
f:as=Fn6590(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as!=0{goto a
}
au= *_i32(a,uint32(b))
if au==0{goto a
}
av=Fn6486(m,b,0,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av!=0{goto a
}
ax= *_i32(a,uint32(b))
w=Fn11217(m,ax,l1,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if 0<w{goto w
}
x:if l2!=w{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[76]))=b
Fn11415(m,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
return 0
g:aa= *_i32(a,uint32(x)+24)
c=aa+1
goto h
b:return 0
i:Fn11415(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
return-1
j:d=f
e=z
y: *_i32(a,uint32(d))=e
*_i32(a,uint32(d+28))=e+7
*_i32(a,uint32(d+24))=e+6
*_i32(a,uint32(d+20))=e+5
A=4
*_i32(a,uint32(d+16))=e+A
*_i32(a,uint32(d+12))=e+3
B=8
*_i32(a,uint32(d+B))=e+2
*_i32(a,uint32(d+A))=e+1
p=e+B
if p!=c&2147483640{d=d+32
e=p
goto y
}
if y==0{goto m
}
q=p
goto k
n:i=c
j=c<<2+f-4
z:ad=28255512
aC= *(*int64)(unsafe.Add(a,_consts[77]))
X=aC*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[77]))=X
ae= *_i32(a,uint32(j))
F=2
G=f+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(X)>>33))),float64(4.656612873077393e-10)),base.F64_convert_i32_u(i)))<<(uint(F)%32)
af= *_i32(a,uint32(G))
*_i32(a,uint32(j))=af
*_i32(a,uint32(G))=ae
if uint32(F)<uint32(i){i=i-1
j=j-4
goto z
}
goto o
A:Fn11415(m,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
return-1
a:V=1
W=H-V
if W!=0{h=h+4
t=t+V
H=W
goto p
}
goto A
q:if u==0{goto a
}
ag=int32(*_u16(a,uint32(l0)+uint32(_consts[75])))
ah= *_i32(a,uint32(o+ag<<2))
J=ah
K=h
goto s
r:S=I
T=h
goto v
c:l=v
goto e
t:aD=int64(*_u32(a,uint32(g)+20))
if uint64(n)<uint64(aD){goto B
}
C:l=0
goto e
B:ak= *_i32(a,uint32(g)+16)
N=ak+base.I32_wrap_i64(n)<<4
al=int32(*_u8(a,uint32(N)+8))
if al!=0{v=N
goto c
}
goto C
D:v=L
goto c
d:R= *_i32(a,uint32(k)+12)
if R!= -1{Q=R
goto u
}
goto D
w:az= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+192)=az+w
goto x
}
func Fn7593(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,b,s,t,u,e,aa,ab,v,ac,w,x,c,ad,ae,af int32
var ag,y,ah,k,z,ai,A,l,h,aj,ak,al,B,am,C,D int32
var E,F,G,H,an,I,ao,d,ap,n,J,o,aq,p,ar,as int32
var K,at,L,i,N,j,au,O,q,f,av,aw,ax,P,ay,Q int32
var R,S,T,r,az,aA,aB,U,aC,V,W,aD,aE,aF,aG,X int32
var aH,g,aI,aJ,Y,aK int32
var aL,aM,aN int64
_,_,_,_,_,_=aa,ae,ak,ar,aw,aA
Z=m.G0
b=Z-16
m.G0=b
s= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(s)+280))
if t!=6{goto b
}
*_i64(a,uint32(b)+8)=0
u= *_i32(a,uint32(s)+272)
e= *_i32(a,uint32(u)+16)
aa=Fn13743(m,b+8,e,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if e!=0{goto d
}
e:x= *_i32(a,uint32(b)+8)
*_i32(a,uint32(x)+16)=e
c=e+1
ad= *_i32(a,uint32(b)+12)
if uint32(ad)<=uint32(c){goto f
}
y=x
g:ah=58
*_u8(a,uint32(c+y+19))=uint8(ah)
k= *_i32(a,uint32(b)+8)
*_i32(a,uint32(k)+16)=c
z= *_i32(a,uint32(l0))
ai=int32(*_u8(a,uint32(z)+296))
if ai!=6{goto h
}
A= *_i32(a,uint32(z)+288)
l= *_i32(a,uint32(A)+16)
h=l+c
aj= *_i32(a,uint32(b)+12)
if uint32(aj)<=uint32(h){goto i
}
C=c
D=k
j:if l!=0{goto k
}
l:F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(F)+16)=h
G=h
H=F
m:an=0
*_u8(a,uint32(G+H)+20)=uint8(an)
I= *_i32(a,uint32(b)+8)
ao= *_i32(a,uint32(I)+16)
d=Fn8685(m,I+20,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
n= *_i32(a,uint32(l1))
if n==0{goto n
}
J= *_i32(a,uint32(n)+16)
o=J+27
aq= *_i32(a,uint32(l1)+4)
if uint32(o)<uint32(aq){L=n
i=o
N=J
goto o
}
p=o
p:ar=Fn13743(m,l1,p,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
K= *_i32(a,uint32(l1))
at= *_i32(a,uint32(K)+16)
L=K
i=p
N=at
o:j=L+N
au= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(j)+43)=au
aL= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(j)+36)=aL
aM= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(j)+28)=aM
aN= *(*int64)(unsafe.Add(a,_consts[81]))
*_i64(a,uint32(j)+20)=aN
O= *_i32(a,uint32(l1))
*_i32(a,uint32(O)+16)=i
q= *_i32(a,uint32(d)+16)
f=q+i
av= *_i32(a,uint32(l1)+4)
if uint32(av)<=uint32(f){goto q
}
Q=i
R=O
r:if q!=0{goto s
}
t:T= *_i32(a,uint32(l1))
*_i32(a,uint32(T)+16)=f
r=f+2
az= *_i32(a,uint32(l1)+4)
if uint32(az)<=uint32(r){goto u
}
V=T
W=f
v:aD=2573
*_u16(a,uint32(W+V)+20)=uint16(aD)
aE= *_i32(a,uint32(l1))
*_i32(a,uint32(aE)+16)=r
aF=int32(*_u8(a,uint32(d)+4))
if aF&64!=0{goto c
}
aG= *_i32(a,uint32(d))
X=aG-1
*_i32(a,uint32(d))=X
if X!=0{goto c
}
Fn11415(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c:g= *_i32(a,uint32(b)+8)
if g==0{goto b
}
aI=int32(*_u8(a,uint32(g)+4))
if aI&64!=0{goto b
}
aJ= *_i32(a,uint32(g))
Y=aJ-1
*_i32(a,uint32(g))=Y
if Y!=0{goto b
}
Fn11415(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:m.G0=b+16
return base.B2i32(t==6)
a:return 0
d:v= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(v)+16)
w=20
base.MemoryCopy(m,v+ac+w,u+w,e)
goto e
f:ae=Fn13743(m,b+8,c,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
y=ag
goto g
h:G=c
H=k
goto m
i:ak=Fn13743(m,b+8,h,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
B= *_i32(a,uint32(b)+8)
am= *_i32(a,uint32(B)+16)
C=am
D=B
goto j
k:E=20
base.MemoryCopy(m,C+D+E,A+E,l)
goto l
n:p=27
goto p
q:aw=Fn13743(m,l1,f,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
P= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(P)+16)
Q=ay
R=P
goto r
s:S=20
base.MemoryCopy(m,Q+R+S,d+S,q)
goto t
u:aA=Fn13743(m,l1,r,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
U= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(U)+16)
V=U
W=aC
goto v
}
func Fn7805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,b,n,K,o,p,L,q,r,N,O,P,s,c,Q,t int32
var R,S,T,U,V,j,u,W,X,v,Y,Z,aa,w,ab,ac int32
var ad,g,x,y,ae,z,A,af,B,C,ag,ah,ai,D,d,aj int32
var E,ak,al,am,an,ao,h,k,ap,aq,ar,as,F,at,au,av int32
var G,aw,ax,ay,az,H,i,f,aA,aB,l,I,aC,aD,e int32
J=m.G0
b=J-480
m.G0=b
switch l2-42{case 0:n=5906
goto f
case 1:g=5905
goto e
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
default:}
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
Fn10898(m,0,2,9466538,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e= -1
d:m.G0=b+480
return e
g:i= -1
switch H+2{case 0:e=i
goto d
default:case 2:goto n
}
f= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(l0)+8)=f
*(*int32)(unsafe.Add(a,_consts[82]))=f
if f==6{e=i
goto d
}
if f==26{e=i
goto d
}
if f<= -10001{goto o
}
aB=Fn37789(m,f)
a=m.M
l=aB
p:if l!=0{goto q
}
I=9844351
r: *_i32(a,uint32(b)+40)=I
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=8713852
Fn10898(m,0,2,8631619,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e=i
goto d
e:x=0
y=128
base.MemoryFill(m,b+192,x,y)
base.MemoryFill(m,b- -64,x,y)
ae=int32(*_u8(a,uint32(l3)+8))
switch ae-7{case 0:goto s
case 1:goto t
default:}
z=int32(*_u8(a,uint32(l3)+8))
if z==10{goto u
}
B=l3
C=z
v:switch C&255-2{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:goto D
case 8,9,13,15:goto E
case 10:goto F
case 11:goto G
case 12:goto H
case 14:goto I
case 16:goto J
case 17:goto K
default:D=8793884
}
L:d=D
b: *_i32(a,uint32(b)+48)=d
Fn11510(m,4,8757460,b+48)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e= -1
goto d
m:g=5910
goto e
l:g=5909
goto e
j:g=5908
goto e
f:base.MemoryFill(m,b+336,int32(0),int32(128))
K=int32(*_u8(a,uint32(l3)+8))
switch K-7{case 0:goto M
case 1:goto N
default:}
o=int32(*_u8(a,uint32(l3)+8))
if o==10{goto O
}
q=l3
r=o
P:switch r&255-2{case 0:goto Q
case 1:goto R
case 2:goto S
case 3:goto T
case 4:goto U
case 5:goto V
case 6:goto W
case 7:goto X
case 8,9,13,15:goto Y
case 10:goto Z
case 11:goto aa
case 12:goto ab
case 14:goto ac
case 16:goto ad
case 17:goto ae
default:s=8793884
}
af:c=s
c: *_i32(a,uint32(b)+16)=c
Fn11510(m,4,8757380,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e= -1
goto d
k:n=5907
goto f
h:u= -1
W=Fn7810(m,j,8687675,l0,b+336,b+332)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{e=u
goto d
}
v=Fn13251(m,j,8995714,9)
a=m.M
if v!=0{goto ag
}
w=0
ah:ab= *_i32(a,uint32(b)+332)
ac=m.T0[n].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b+336,ab,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
H=ac
goto g
M:V= *_i32(a,uint32(l3))
j=V
goto h
N:t= *_i32(a,uint32(l3))
R= *_i32(a,uint32(t)+20)
S= *_i32(a,uint32(R)+56)
T=m.T0[S].(func(*base.Module,int32)int32)(m,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j=T
goto h
ad:s=8787396
goto af
R:c=8879606
goto c
Q:c=8905609
goto c
Y:base.Wasm_trap_unreachable()
for{}
ae:c=8524527
goto c
ac:c=9023364
goto c
ab:c=9017202
goto c
V:c=8423666
goto c
aa:c=8952703
goto c
Z:c=8952984
goto c
X:c=8987399
goto c
U:c=8850815
goto c
T:c=8524692
goto c
S:c=8482294
goto c
W:N= *_i32(a,uint32(q))
O= *_i32(a,uint32(N)+16)
P= *_i32(a,uint32(O)+4)
c=P+20
goto c
O:p= *_i32(a,uint32(l3))
L=int32(*_u8(a,uint32(p)+16))
q=p+8
r=L
goto P
a:return 0
ag:Y=Fn7806(m,v,b+476)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{e=u
goto d
}
aa= *_i32(a,uint32(b)+476)
w=aa
goto ah
i:k= -1
ap=Fn7810(m,h,8687675,l0,b+192,b+60)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap== -1{e=k
goto d
}
ar=Fn7810(m,h,8987619,l0,b- -64,b+56)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar== -1{e=k
goto d
}
F=Fn13251(m,h,8995714,9)
a=m.M
if F!=0{goto ai
}
G=0
aj:aw= *_i32(a,uint32(b)+60)
ax= *_i32(a,uint32(b)+56)
ay=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,b+192,aw,b- -64,ax,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
H=ay
goto g
s:ao= *_i32(a,uint32(l3))
h=ao
goto i
t:E= *_i32(a,uint32(l3))
ak= *_i32(a,uint32(E)+20)
al= *_i32(a,uint32(ak)+56)
am=m.T0[al].(func(*base.Module,int32)int32)(m,E)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
h=am
goto i
J:D=8787396
goto L
x:d=8879606
goto b
w:d=8905609
goto b
E:base.Wasm_trap_unreachable()
for{}
K:d=8524527
goto b
I:d=9023364
goto b
H:d=9017202
goto b
B:d=8423666
goto b
G:d=8952703
goto b
F:d=8952984
goto b
D:d=8987399
goto b
A:d=8850815
goto b
z:d=8524692
goto b
y:d=8482294
goto b
C:ag= *_i32(a,uint32(B))
ah= *_i32(a,uint32(ag)+16)
ai= *_i32(a,uint32(ah)+4)
d=ai+20
goto b
u:A= *_i32(a,uint32(l3))
af=int32(*_u8(a,uint32(A)+16))
B=A+8
C=af
goto v
ai:at=Fn7806(m,F,b+476)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at== -1{e=k
goto d
}
av= *_i32(a,uint32(b)+476)
G=av
goto aj
n:e=0
goto d
o:aA=Fn14059(m,-10000-f)
a=m.M
l=aA
goto p
q:I=l
goto r
}
func Fn8054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32){a:=m.M
var h,b,L,w,N,O,P,g,Q,R,x,S,T,U,V,i int32
var f,W,y,X,l,n,z,A,B,j,C,k,D,E,Y,Z int32
var c,o,aa,ab,ac,F,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,G,aw,ax,d,ay,p,q int32
var H,az,aA,aB,r,aC,I,s,t,aD,J,u,aE int32
var aF,aG,aH,v,K,aI,e int64
_,_=al,as
h=m.G0
b=h+ -64
m.G0=b
L=int32(*_u8(a,uint32(l1)+28))
if L!=0{goto g
}
O=int32(*_u8(a,uint32(l2)+8))
if O==7{goto h
}
V= *_i32(a,uint32(l0))
i= *_i32(a,uint32(V)+16)
f= *(*int32)(unsafe.Add(a,_consts[83]))
if i!=f{goto i
}
j:E=8641056
k: *_i32(a,uint32(b)+32)=E
Fn10898(m,0,8192,8540202,h+-32)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z= *(*int32)(unsafe.Add(a,_consts[84]))
if Z!=0{goto c
}
c= *_i32(a,uint32(l2))
o= *_i32(a,uint32(c)+20)
if o==27999040{goto l
}
ae= *_i32(a,uint32(o)+56)
if ae==2583{goto m
}
n:ag= *_i32(a,uint32(l1)+72)
ah= *_i32(a,uint32(ag)+4)
ai= *_i32(a,uint32(c)+16)
aj= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(b)+16)=aj
*_i32(a,uint32(b)+20)=ah
ak= *(*int32)(unsafe.Add(a,_consts[85]))
al=Fn11991(m,ak,0,9202775,h+-48)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
c:m.G0=b- -64
return
g:w=0
Fn13876(m,w,9035621,w)
a=m.M
N=m.ExcPending
if N==0{goto c
}
b:return
a:ax= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=base.I32_wrap_i64(e)|ax&-50331649
d= *_i32(a,uint32(l1)+20)
if d!= -1{goto o
}
p:Fn13803(m,h+-16)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto c
h:P= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+56)=P
aF= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=aF
g= *_i32(a,uint32(l2))
Q= *_i32(a,uint32(g))
if Q==1{goto q
}
T=Fn13279(m,g)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=T
e=l3
goto a
q:R= *_i32(a,uint32(l2)+4)
x= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=R
*_i32(a,uint32(l1))=g
if x&65280==0{e=l3
goto a
}
S= *_i32(a,uint32(g))
*_i32(a,uint32(g))=S+1
e=l3
goto a
i:W=int32(*_u8(a,uint32(f)+16))
if W&1!=0{goto r
}
B=i
s:j= *_i32(a,uint32(B)+8)
C=base.B2i32(j==f)
if j==f{k=C
goto d
}
if j!=0{B=j
goto s
}
k=C
d:D=k
t:if D==0{E=8522698
goto k
}
goto j
r:y= *_i32(a,uint32(i)+312)
if y==0{goto u
}
X= *_i32(a,uint32(i)+328)
l=X
n=y-1
v:z= *_i32(a,uint32(l))
A=base.B2i32(z==f)
if z==f{k=A
goto d
}
if n!=0{l=l+4
n=n-1
goto v
}
k=A
goto d
u:D=0
goto t
l:aa= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+56)=aa
aG= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=aG
if l4!=0{goto w
}
v=l3
x:ab= *_i32(a,uint32(l0))
if c==ab{goto y
}
ac= *_i32(a,uint32(l2)+4)
F= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l1)+8)=F
*_i32(a,uint32(l1)+4)=ac
*_i32(a,uint32(l1))=c
K=v|33554432
if F&65280==0{e=K
goto a
}
ad= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ad+1
e=K
goto a
w:aH=int64(*_u16(a,uint32(c-32)))
v=aH
goto x
y: *_i32(a,uint32(l1)+8)=0
e=v|16777216
goto a
z:an= *_i32(a,uint32(c)+16)
ao=int32(*_u8(a,uint32(an)+19))
if ao&16!=0{goto A
}
au= *_i32(a,uint32(l1)+8)
av= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l1)+8)=G
aI= *_i64(a,uint32(l1))
*_i32(a,uint32(l1)+4)=av
*_i32(a,uint32(l1))=c
*_i32(a,uint32(b)+56)=au
*_i64(a,uint32(b)+48)=aI
if G&65280==0{e=l3
goto a
}
aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw+1
e=l3
goto a
m:af= *_i32(a,uint32(o)+100)
if af==0{goto z
}
goto n
A:ap= *_i32(a,uint32(l1)+72)
aq= *_i32(a,uint32(ap)+4)
*_i32(a,uint32(b))=aq
ar= *(*int32)(unsafe.Add(a,_consts[85]))
as=Fn11991(m,ar,0,9202832,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto c
o:ay= *(*int32)(unsafe.Add(a,_consts[86]))
p=ay+d*12
q= *_i32(a,uint32(p))
if 4294967293<uint32(q-1){goto e
}
H=int32(*_u8(a,uint32(q)+10))
if H==255{goto e
}
az=H-1
*_u8(a,uint32(q)+10)=uint8(az)
e: *_i32(a,uint32(p))=0
aA= *_i32(a,uint32(p)+8)
if d!=aA{goto B
}
C:aB= *(*int32)(unsafe.Add(a,_consts[87]))
if aB-1==d{goto D
}
E: *_i32(a,uint32(l1)+20)= -1
goto p
B:Fn13277(m,d)
a=m.M
goto C
D:r=0
if d==r{u=r
goto f
}
aC= *(*int32)(unsafe.Add(a,_consts[86]))
I=12
s=d
t=aC+d*I-I
F:aD= *_i32(a,uint32(t))
if aD!=0{goto G
}
J=s-1
if J!=0{s=J
t=t-12
goto F
}
u=r
f: *(*int32)(unsafe.Add(a,_consts[87]))=u
goto E
G:u=s
goto f
}
func Fn9126(m*base.Module,l0 int64,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,b,x,y,k,c,V,l,z,A,B,W,p,d,e,X int32
var C,Y,D,q,E,F,r,g,G,s,t,h,Z,n,H,i int32
var aa,u,j,f,I,ab,ac,ad,J,ae,af,K,ag int32
var L,N,v,o,O,P,w,Q,R,S,T int64
_=W
U=m.G0
b=U-48
m.G0=b
L=63
N=l0>>(uint(L)%64)
v=l0^N-N
x=base.I32_wrap_i64(int64(uint64(l0)>>(uint(L)%64)))
if 0<=l1{w=v
k=x
goto d
}
if uint64(l1)<18446744073709551597{goto g
}
o= *_i64(a,uint32(23612736-base.I32_wrap_i64(l1)<<3))
O=base.I64_div_u_s(v,o)
P=(O+base.I64_extend_i32_u(base.B2i32(uint64(int64(uint64(o)>>1))<=uint64(v-o*O))))*o
if P==0{goto h
}
y=x
i:w=P
k=y
d: *_i64(a,uint32(b)+32)=w
c=Fn13852(m,0,8442292,b+32)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l= *_i32(a,uint32(c)+16)
if l4!=0{goto j
}
A=l
k:B=A+k
W=base.B2i32(l1<=0)
if l1<=0{d=B
goto e
}
p=B+base.I32_wrap_i64(l1)
if l2==0{d=p
goto e
}
R=base.I64_extend_i32_u(p)+base.I64_extend_i32_u(l3)
if 4294967296<=uint64(R){goto l
}
d=base.I32_wrap_i64(R)
e:e=Fn11462(m,(d+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
C=d+e
Y=0
*_u8(a,uint32(C)+20)=uint8(Y)
D= *_i32(a,uint32(c)+16)
if l1<=0{goto m
}
S=4026531840
if uint64(S)<=uint64(l1){goto n
}
T=l1
o:q=base.I32_wrap_i64(T)
E=d-q+e
if q!=0{goto p
}
q:F=E+19
if l2==0{g=F
goto c
}
r=F-l3
if l3==0{g=r
goto c
}
base.MemoryCopy(m,r+1,l2,l3)
g=r
c:if 0<D{goto r
}
I=g
s:if k!=0{goto t
}
u: *_i32(a,uint32(e)+16)=d
ac=int32(*_u8(a,uint32(c)+4))
if ac&64!=0{goto f
}
ad= *_i32(a,uint32(c))
J=ad-1
*_i32(a,uint32(c))=J
if J!=0{goto f
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:m.G0=b+48
return e
g:w=0
k=0
goto d
h:y=0
goto i
a:return 0
l: *_i32(a,uint32(b)+12)=l3
K=1
*_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=8843547
Fn13872(m,K,9513945,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v: *_i32(a,uint32(b)+28)=l
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=z
*_i32(a,uint32(b)+16)=8843547
Fn13872(m,1,9513945,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:z=base.I32_div_u_s(l-1,int32(3))
Q=base.I64_extend_i32_u(l)+base.I64_extend_i32_u(z)*base.I64_extend_i32_u(l5)
if 4294967296<=uint64(Q){goto v
}
A=base.I32_wrap_i64(Q)
goto k
m:g=C+19
goto c
n:T=S
goto o
p:base.MemoryFill(m,E+20,int32(48),q)
goto q
r:G=0
s=G
t=g
h=D
w:Z=int32(*_u8(a,uint32(c+19+h)))
*_u8(a,uint32(t))=uint8(Z)
n=t-1
if l4==0{j=s
f=n
goto b
}
H=1
i=s+H
aa=base.I32_rem_s(i,int32(3))
if h==H{j=i
f=n
goto b
}
if aa!=0{j=i
f=n
goto b
}
u=n+(G-l5)
if l5==0{j=i
f=u
goto b
}
base.MemoryCopy(m,u+1,l4,l5)
j=i
f=u
b:if 20<uint32(h+19){s=j
t=f
h=h-1
goto w
}
I=f
goto s
t:ab=45
*_u8(a,uint32(I))=uint8(ab)
goto u
}
func Fn9301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,b,i,Q,p,R,S,T,s,U,t,u,V,W,j,c int32
var X,Y,Z,aa,v,ab,ac,ad,q,w,x,ae,k,af,ag,y int32
var d,f,ah,z,ai,aj,ak,al,l,am,A,n,B,an int32
var ao,C,ap,e,g,D,E,F,h,G,H,I,J,K,L,N int64
var O,r,o int64
P=m.G0
b=P-32
m.G0=b
i= *_i32(a,uint32(l1))
Q=int32(*_u8(a,uint32(l1)+8))
if Q==6{j=l1
c=i
goto b
}
*_i32(a,uint32(b)+16)=i
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=p
R= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=R
if p&65280!=0{goto j
}
s=p
k:if s&255==6{goto l
}
t=b+16
u=Fn11532(m,t,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if u!=0{j=t
c=u
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
B=b+16
m:Fn13803(m,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
n:m.G0=b+32
return
b:X=int32(*_u8(a,uint32(l2)+8))
if X==4{goto o
}
Y=Fn11527(m,l2,b+8,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto d
}
Fn11508(m,2,0,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e:if j!=b+16{goto n
}
B=j
goto m
j:S= *_i32(a,uint32(i))
*_i32(a,uint32(i))=S+1
T=int32(*_u8(a,uint32(b)+24))
s=T
goto k
l:U= *_i32(a,uint32(b)+16)
j=b+16
c=U
goto b
a:return
d:v=int32(*_u8(a,uint32(l3)+8))
if v!=4{goto p
}
C= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=C
e=C
q=0
f:g= *_i64(a,uint32(b)+8)
if g<0{goto q
}
x= *_i32(a,uint32(c)+16)
if uint64(g)<=uint64(base.I64_extend_i32_u(x)){k=x
h=g
goto g
}
ae= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(l0))=ae
n=6
c: *_i32(a,uint32(l0)+8)=n
goto e
o:ao= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=ao
goto d
r:ab=Fn11527(m,l3,b,3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto s
}
ap= *_i64(a,uint32(b))
e=ap
q=0
goto f
p:if v!=1{goto r
}
*_i64(a,uint32(b))=0
e=0
q=1
goto f
s:Fn11508(m,3,1,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto e
g:if q==0{goto t
}
O=base.I64_extend_i32_u(k)
r=O
o=O-h
h:if o==r{goto u
}
y=c+base.I32_wrap_i64(h)+20
d=base.I32_wrap_i64(o)
if 2<=uint32(d){goto v
}
if d==0{goto w
}
ak=int32(*_u8(a,uint32(y)))
al= *_i32(a,uint32(ak<<2)+uint32(_consts[89]))
l=al
i: *_i32(a,uint32(l0))=l
am=int32(*_u8(a,uint32(l)+4))
if am&64!=0{goto x
}
A=262
y:n=A
goto c
q:w= *_i32(a,uint32(c)+16)
D=base.I64_extend_i32_u(w)
E=0
if uint64(E-g)<=uint64(D){goto z
}
F=E
A:k=w
h=F
goto g
z:F=g+D
goto A
t:if e<0{goto B
}
K=base.I64_extend_i32_u(k)
L=K-h
if uint64(e)<uint64(L){goto C
}
N=L
D:r=K
o=N
goto h
B:G=base.I64_extend_i32_u(k)
H=G-h
I=0
if uint64(I-e)<=uint64(H){goto E
}
J=I
F:r=G
o=J
goto h
E:J=H+e
goto F
C:N=e
goto D
u: *_i32(a,uint32(l0))=c
af=int32(*_u8(a,uint32(c)+4))
if af&64!=0{n=6
goto c
}
ag= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ag+1
n=262
goto c
v:f=Fn11465(m,d,1,24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
z=f+20
if d!=0{goto G
}
H:ai=0
*_u8(a,uint32(d+z))=uint8(ai)
l=f
goto i
G:base.MemoryCopy(m,z,y,d)
goto H
w:aj= *(*int32)(unsafe.Add(a,_consts[88]))
l=aj
goto i
x:A=6
goto y
}
func Fn10152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aP,b,ad,aQ,aR,A,aS,aT,aU,aV,aW,c,ae,aX,af,n int32
var aY,ag,aZ,a0,o,ah,a1,a2,a3,ai,aj,ak,l,al,d,p int32
var B,C,a4,a5,am,q,a6,an,ao,D,E,a7,a8,a9,ba,ap int32
var bb,e,r,F,G,bc,bd,aq,s,be,ar,as,H,I,bf,bg int32
var bh,bi,bj,J,K,at,bk,bl,au,L,bm,av,f,t,N,O int32
var bn,bo,aw,u,bp,ax,ay,P,Q,bq,br,bs,bt,bu,g,az int32
var j,bv,k,bw,R,S,bx,by,aA,v,bz,aB,aC,T,U,bA int32
var bB,bC,bD,bE,aD,aE,h,w,V,W,bF,bG,aF,x,bH,aG int32
var aH,X,Y,bI,bJ,bK,bL,aI,aJ,i,y,Z,aa,bM,bN,aK int32
var z,bO,aL,aM,ab,ac,bP,bQ,bR,bS,bT,bU,bV,bW,bX,aN int32
var aO,bY,bZ int32
var b0,b1,b2,b3,b4 int64
aP=m.G0
b=aP-112
m.G0=b
*_i32(a,uint32(b)+76)=l3
*_i32(a,uint32(b)+72)=l2
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b)+64)=l0
ad=Fn9949(m,9100745,b- -64)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn10894(m,ad,5)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn38023(m,ad)
a=m.M
A= *(*int32)(unsafe.Add(a,_consts[90]))
if A==0{goto b
}
aS= *_i32(a,uint32(A)+4)
if aS==0{goto b
}
aT= *_i32(a,uint32(A)+12)
Fn10894(m,9361899,5)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[90]))
aW= *_i32(a,uint32(aV)+4)
if aW==0{goto b
}
c=aT
ae=0
q:aX= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(b)+104)=aX
b0= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(b)+96)=b0
b1= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(b)+88)=b1
af=0
n=int32(*_u16(a,uint32(c)+30))
if n==af{o=af
goto i
}
aY= *_i32(a,uint32(c)+32)
ag=aY+n<<5
aZ= *_i32(a,uint32(ag-8))
if aZ==0{o=n
goto i
}
a0=int32(*_u8(a,uint32(ag-16)))
o=n-base.B2i32(a0==0)
i:b2= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+56)=b2
b3= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+48)=b3
b4= *_i64(a,uint32(c))
*_i64(a,uint32(b)+40)=b4
ah=Fn9973(m,b+40,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u16(a,uint32(c)+28))
*_i32(a,uint32(b)+36)=ah
*_i32(a,uint32(b)+32)=int32(uint32(a2)>>1)
Fn9948(m,b+88,9560497,b+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn38023(m,ah)
a=m.M
if o==0{goto j
}
ai=0
aj=o
ak=ai
l=24
al=ai
r:if ak!=0{goto s
}
t:ap= *_i32(a,uint32(c)+32)
bb= *_i32(a,uint32(ap+l))
if bb!=0{goto u
}
J=ap
K=al
v:at= *_i32(a,uint32(J+l-24))
if at!=0{goto w
}
au=J
x:L=au+l
bm= *_i32(a,uint32(L))
if bm!=0{goto y
}
bu=int32(*_u8(a,uint32(L-8)))
if bu!=0{goto z
}
h=b+88
w=15
V= *_i32(a,uint32(h)+4)
if V==0{goto c
}
W= *_i32(a,uint32(h))
if W==0{goto c
}
if uint32(V-1)<uint32(w+W){goto c
}
bF= *_i32(a,uint32(h)+8)
X=bF
Y=W
k:base.MemoryCopy(m,X+Y,int32(9511066),w)
bI= *_i32(a,uint32(h)+8)
bJ= *_i32(a,uint32(h))
bK=0
*_u8(a,uint32(bI+bJ+w))=uint8(bK)
bL= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bL+w
A:aI=1
B:aJ=aj-1
if aJ!=0{aj=aJ
ak=aI
l=l+32
al=K
goto r
}
if K==0{goto j
}
i=b+88
y=1
Z= *_i32(a,uint32(i)+4)
if Z==0{goto d
}
aa= *_i32(a,uint32(i))
if aa==0{goto d
}
if uint32(Z-1)<uint32(y+aa){goto d
}
bM= *_i32(a,uint32(i)+8)
ab=bM
ac=aa
l:base.MemoryCopy(m,ab+ac,int32(9560404),y)
bP= *_i32(a,uint32(i)+8)
bQ= *_i32(a,uint32(i))
bR=0
*_u8(a,uint32(bP+bQ+y))=uint8(bR)
bS= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bS+y
j:bT= *_i32(a,uint32(c)+72)
bU= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b)+4)=bU
*_i32(a,uint32(b))=bT+20
Fn9948(m,b+88,9094967,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+96)
Fn10894(m,bW,5)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aN= *_i32(a,uint32(b+88)+8)
if aN!=0{goto C
}
D:aO=ae+1
bY= *(*int32)(unsafe.Add(a,_consts[90]))
bZ= *_i32(a,uint32(bY)+4)
if uint32(aO)<uint32(bZ){c=c+160
ae=aO
goto q
}
b:m.G0=b+112
return
a:return
s:d=b+88
p=2
B= *_i32(a,uint32(d)+4)
if B==0{goto e
}
C= *_i32(a,uint32(d))
if C==0{goto e
}
if uint32(B-1)<uint32(p+C){goto e
}
a4= *_i32(a,uint32(d)+8)
D=a4
E=C
m:base.MemoryCopy(m,D+E,int32(9716809),p)
a7= *_i32(a,uint32(d)+8)
a8= *_i32(a,uint32(d))
a9=0
*_u8(a,uint32(a7+a8+p))=uint8(a9)
ba= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ba+p
goto t
e:a5= *_i32(a,uint32(d)+8)
am=1026
q=Fn38025(m,a5,B+am)
a=m.M
*_i32(a,uint32(d)+8)=q
a6= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=a6+am
an= *_i32(a,uint32(d))
if an!=0{D=q
E=an
goto m
}
ao=0
*_u8(a,uint32(q))=uint8(ao)
D=q
E=ao
goto m
u:e=b+88
r=3
F= *_i32(a,uint32(e)+4)
if F==0{goto f
}
G= *_i32(a,uint32(e))
if G==0{goto f
}
if uint32(F-1)<uint32(r+G){goto f
}
bc= *_i32(a,uint32(e)+8)
H=bc
I=G
n:base.MemoryCopy(m,H+I,int32(9490605),r)
bf= *_i32(a,uint32(e)+8)
bg= *_i32(a,uint32(e))
bh=0
*_u8(a,uint32(bf+bg+r))=uint8(bh)
bi= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bi+r
bj= *_i32(a,uint32(c)+32)
J=bj
K=1
goto v
f:bd= *_i32(a,uint32(e)+8)
aq=1027
s=Fn38025(m,bd,F+aq)
a=m.M
*_i32(a,uint32(e)+8)=s
be= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=be+aq
ar= *_i32(a,uint32(e))
if ar!=0{H=s
I=ar
goto n
}
as=0
*_u8(a,uint32(s))=uint8(as)
H=s
I=as
goto n
w: *_i32(a,uint32(b)+16)=at+20
Fn9948(m,b+88,9611139,b+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(c)+32)
au=bl
goto x
y:av=0
f=b+88
t=9
N= *_i32(a,uint32(f)+4)
if N==av{goto g
}
O= *_i32(a,uint32(f))
if O==0{goto g
}
if uint32(N-1)<uint32(t+O){goto g
}
bn= *_i32(a,uint32(f)+8)
P=bn
Q=O
o:base.MemoryCopy(m,P+Q,int32(9560557),t)
bq= *_i32(a,uint32(f)+8)
br= *_i32(a,uint32(f))
bs=0
*_u8(a,uint32(bq+br+t))=uint8(bs)
bt= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bt+t
aI=av
goto B
g:bo= *_i32(a,uint32(f)+8)
aw=1033
u=Fn38025(m,bo,N+aw)
a=m.M
*_i32(a,uint32(f)+8)=u
bp= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bp+aw
ax= *_i32(a,uint32(f))
if ax!=0{P=u
Q=ax
goto o
}
ay=0
*_u8(a,uint32(u))=uint8(ay)
P=u
Q=ay
goto o
z:g=b+88
az=0
j=Fn9978(m,L-16,az,az)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k= *_i32(a,uint32(j))
bw= *_i32(a,uint32(j)+8)
R= *_i32(a,uint32(g)+4)
if R==0{goto h
}
S= *_i32(a,uint32(g))
if S==0{goto h
}
if uint32(R-1)<uint32(S+k){goto h
}
bx= *_i32(a,uint32(g)+8)
T=S
U=bx
p:if k!=0{goto E
}
F:bA= *_i32(a,uint32(g)+8)
bB= *_i32(a,uint32(g))
bC=0
*_u8(a,uint32(bA+bB+k))=uint8(bC)
bD= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bD+k
bE= *_i32(a,uint32(j)+12)
aD=bE-1
*_i32(a,uint32(j)+12)=aD
if aD==0{goto G
}
H:goto A
h:by= *_i32(a,uint32(g)+8)
aA=k+1024
v=Fn38025(m,by,R+aA)
a=m.M
*_i32(a,uint32(g)+8)=v
bz= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bz+aA
aB= *_i32(a,uint32(g))
if aB!=0{T=aB
U=v
goto p
}
aC=0
*_u8(a,uint32(v))=uint8(aC)
T=aC
U=v
goto p
E:base.MemoryCopy(m,T+U,bw,k)
goto F
G:aE= *_i32(a,uint32(j)+8)
if aE!=0{goto I
}
J:Fn38023(m,j)
a=m.M
goto H
I:Fn38023(m,aE)
a=m.M
goto J
c:bG= *_i32(a,uint32(h)+8)
aF=1039
x=Fn38025(m,bG,V+aF)
a=m.M
*_i32(a,uint32(h)+8)=x
bH= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bH+aF
aG= *_i32(a,uint32(h))
if aG!=0{X=x
Y=aG
goto k
}
aH=0
*_u8(a,uint32(x))=uint8(aH)
X=x
Y=aH
goto k
d:bN= *_i32(a,uint32(i)+8)
aK=1025
z=Fn38025(m,bN,Z+aK)
a=m.M
*_i32(a,uint32(i)+8)=z
bO= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=bO+aK
aL= *_i32(a,uint32(i))
if aL!=0{ab=z
ac=aL
goto l
}
aM=0
*_u8(a,uint32(z))=uint8(aM)
ab=z
ac=aM
goto l
C:Fn38023(m,aN)
a=m.M
goto D
}
func Fn10573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,P,Q,b,R,S,T,U,V,p,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,q,r,aj,ak,al,am,an,ao,ap int32
var s,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,e,t int32
var u,v,f,aD,aE,aF,g,h,w,x,y,z,A,B,aG,i int32
var aH,c,aI,j,d,aJ,aK,C,aL,k,aM,l,aN,aO,D,aP int32
var E,aQ,aR,F,G,aS,aT,aU,aV,aW,n,aX,H,I,aY,J int32
var K,L,aZ,o int32
var a0,a1,a2,N,a3 int64
_,_=Y,ao
O=m.G0
P=m.G4
if O-P<65536{goto e
}
Q=m.G0
b=Q-624
m.G0=b
R= *_i32(a,uint32(l3)+4)
S= *_i32(a,uint32(l3))
T= *_i32(a,uint32(l2)+4)
U= *_i32(a,uint32(l2))
V= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(p))
X= *_i32(a,uint32(W)+80)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(aa)+8)
m.T0[ab].(func(*base.Module,int32))(m,b+36)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+44)
ae= *_i32(a,uint32(ad))
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l0,b+36)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==1{goto f
}
q= *_i32(a,uint32(b)+616)
if q!=0{goto g
}
am=int32(*_u8(a,uint32(b)+96))
if am==1{goto h
}
a0=int64(*_u32(a,uint32(b)+56))
*_i64(a,uint32(l0)+24)=a0
aw=int32(*_u8(a,uint32(b)+48))
*_i32(a,uint32(l0)+72)=aw
ax= *_i32(a,uint32(b)+52)
ay=int32(*_u8(a,uint32(l0)+868))
az= *(*int32)(unsafe.Add(a,_consts[94]))
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,ax,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+32)=aA
aC=int32(*_u8(a,uint32(b)+92))
e=23656528
t=1
i:if aC==t{f=e
goto j
}
u=e+28
v= *_i32(a,uint32(u))
if v!=0{e=u
t=v
goto i
}
f=0
j:if f!=0{goto k
}
aD= *_i32(a,uint32(l0)+864)
aE= *_i32(a,uint32(aD)+88)
a1=m.T0[aE].(func(*base.Module,int32)int64)(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if 50499<uint64(a1){goto l
}
g=33
m: *_u8(a,uint32(b)+92)=uint8(g)
h=23656528
w=1
n:if g==w{z=h
goto o
}
x=h+28
y= *_i32(a,uint32(x))
if y!=0{h=x
w=y
goto n
}
z=0
o:A=z
p: *_i32(a,uint32(l0)+52)=A
B= *_i32(a,uint32(b)+88)
*_i64(a,uint32(l0)+80)=base.I64_extend_i32_u(B)
a2= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+24)=a2
aG= *_i32(a,uint32(b)+620)
i=int32(*_u8(a,uint32(b)+92))
N=base.I64_extend_i32_u(l4)
aH=m.G0
c=aH-16
m.G0=c
aI= *_i32(a,uint32(l0)+724)
j= *_i32(a,uint32(aI)+44)
if j==0{l=i
goto c
}
if j!=0{goto q
}
r:k=0
s:if k==0{l=i
goto c
}
aM= *_i32(a,uint32(k))
l=aM
c:aN= *_i32(a,uint32(l0)+860)
aO= *_i32(a,uint32(aN)+68)
D=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(N),B,l)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if D==0{goto t
}
F=D
u:m.G0=c+16
if F==1{goto b
}
G= *_i32(a,uint32(l0)+88)
aS= *_i32(a,uint32(G)+24)
aT= *_i32(a,uint32(aS))
m.T0[aT].(func(*base.Module,int32))(m,G)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l0)+88)
aW=int32(*_u16(a,uint32(b)+94))
*_i32(a,uint32(aV)+4)=aW
n=0
aX= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(aX)+8)
if H==n{o=n
goto d
}
K=n
L=H
v:m.T0[L].(func(*base.Module,int32))(m,b+36)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
o=K
d:m.G0=b+624
return o
e:base.Wasm_trap_unreachable()
for{}
a:return 0
b: *_i64(a,uint32(l0)+80)=0
I=1
aY= *_i32(a,uint32(b)+44)
J= *_i32(a,uint32(aY)+8)
if J==0{o=I
goto d
}
K=I
L=J
goto v
f:ah=Fn14000(m)
a=m.M
*_i32(a,uint32(b))=ah
Fn10898(m,0,2,9094349,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
g:r= *_i32(a,uint32(l0)+136)
aj= *_i32(a,uint32(r)+556)
ak= *_i32(a,uint32(aj)+4)
m.T0[ak].(func(*base.Module,int32,int32,int32,int32))(m,r,q,b+610,b+97)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
h:an= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=an
ao=Fn13850(m,b+32,0,8604381,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
s= *_i32(a,uint32(l0)+136)
aq= *_i32(a,uint32(b)+32)
ar= *_i32(a,uint32(s)+556)
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32,int32,int32,int32))(m,s,2054,9431854,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+32)
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
k:A=f
goto p
l:g=45
goto m
q:d=23656528
w:aJ= *_i32(a,uint32(d+4))
aK=Fn37986(m,aJ,j)
a=m.M
if aK==0{goto x
}
C=d+28
aL= *_i32(a,uint32(C))
if aL!=0{d=C
goto w
}
goto r
x:k=d
goto s
t:a3= *_i64(a,uint32(b+24))
*_i64(a,uint32(c)+8)=a3
E=0
aQ=Fn10541(m,l0,V,U,T,S,R,c+8,aG,i,N,E,E)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
F=aQ
goto u
}
func Fn10814(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,D,E,F,G,c,H,d,I,J,K,L,N,e int32
var O,f,P,g,Q,R,S,T,U,h,V,i,W,j,X,Y int32
var Z,aa,ab,k,ac,l,ad,n,ae,af,ag,ah,ai,o,aj,p int32
var ak,q,al,am,an,ao,ap,r,aq,s,ar,t,as,at,au,av int32
var aw,u,ax,ay,v,w,x,y,az,aA,z,b,aB int32
A=m.G0
B=m.G4
if A-B<65536{goto d
}
C=m.G0
m.G0=C-32
switch l1-203{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
case 6:goto k
default:}
switch l1{case 0:goto l
default:z=1
case 11:goto m
case 21:goto n
}
o:b=z
b:aB=m.G0
m.G0=aB+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:z=0
goto o
m:az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l2))
*_i32(a,uint32(az)+12)=aA
goto c
n:ay= *_i32(a,uint32(l0))
v=2
w= *_i32(a,uint32(l2))
if w==v{goto p
}
x=0
q:if w==1{goto r
}
y=x
s: *_i32(a,uint32(ay)+48)=y
b=0
goto b
k:s=int32(*_u8(a,uint32(l0)+4))
ar= *_i32(a,uint32(l0))
t= *_i32(a,uint32(ar)+44)
if t!=0{goto t
}
u:if l2!=0{goto v
}
u=0
w:ax= *_i32(a,uint32(l0))
*_i32(a,uint32(ax)+44)=u
b=0
goto b
j:p=int32(*_u8(a,uint32(l0)+4))
ak= *_i32(a,uint32(l0))
q= *_i32(a,uint32(ak)+40)
if q!=0{goto x
}
y:if l2!=0{goto z
}
r=0
A:aq= *_i32(a,uint32(l0))
*_i32(a,uint32(aq)+40)=r
b=0
goto b
i:l=int32(*_u8(a,uint32(l0)+4))
ad= *_i32(a,uint32(l0))
n= *_i32(a,uint32(ad)+36)
if n!=0{goto B
}
C:if l2!=0{goto D
}
o=0
E:aj= *_i32(a,uint32(l0))
*_i32(a,uint32(aj)+36)=o
b=0
goto b
h:i=int32(*_u8(a,uint32(l0)+4))
W= *_i32(a,uint32(l0))
j= *_i32(a,uint32(W)+32)
if j!=0{goto F
}
G:if l2!=0{goto H
}
k=0
I:ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+32)=k
b=0
goto b
g:f=int32(*_u8(a,uint32(l0)+4))
P= *_i32(a,uint32(l0))
g= *_i32(a,uint32(P)+28)
if g!=0{goto J
}
K:if l2!=0{goto L
}
h=0
M:V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+28)=h
b=0
goto b
f:c=int32(*_u8(a,uint32(l0)+4))
H= *_i32(a,uint32(l0))
d= *_i32(a,uint32(H)+24)
if d!=0{goto N
}
O:if l2!=0{goto P
}
e=0
Q:O= *_i32(a,uint32(l0))
*_i32(a,uint32(O)+24)=e
b=0
goto b
l:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l2))
*_i32(a,uint32(F)+8)=G
goto c
e:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l2))
*_i32(a,uint32(D)+20)=E
goto c
N:I= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[I].(func(*base.Module,int32,int32))(m,d,c&1)
a=m.M
J=m.ExcPending
if J==0{goto O
}
a:return 0
P:K= *(*int32)(unsafe.Add(a,_consts[94]))
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l2,c&1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
goto Q
J:Q= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[Q].(func(*base.Module,int32,int32))(m,g,f&1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto K
L:S= *(*int32)(unsafe.Add(a,_consts[94]))
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,l2,f&1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=T
goto M
F:X= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[X].(func(*base.Module,int32,int32))(m,j,i&1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto G
H:Z= *(*int32)(unsafe.Add(a,_consts[94]))
aa=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,l2,i&1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k=aa
goto I
B:ae= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ae].(func(*base.Module,int32,int32))(m,n,l&1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto C
D:ag= *(*int32)(unsafe.Add(a,_consts[94]))
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,l2,l&1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o=ah
goto E
x:al= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[al].(func(*base.Module,int32,int32))(m,q,p&1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto y
z:an= *(*int32)(unsafe.Add(a,_consts[94]))
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,l2,p&1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
r=ao
goto A
t:as= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[as].(func(*base.Module,int32,int32))(m,t,s&1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto u
v:au= *(*int32)(unsafe.Add(a,_consts[94]))
av=m.T0[au].(func(*base.Module,int32,int32)int32)(m,l2,s&1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
u=av
goto w
p:x=v
goto q
r:y=1
goto s
}
func Fn11039(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ar,b,as,P,Q,u,at,R,c,i,au,S,v,j,T,p int32
var av,U,V,q,w,W,k,x,l,d,y,z,aw,A,ax,B int32
var ay,X,Y,az,r,C,Z,aa,ab,aA,g,aB,aC,aD,D,n int32
var e,E,F,aE,G,aF,H,aG,ac,ad,aH,s,I,ae,af,J int32
var aI,ag,aJ,aK,aL,aM,aN,ah,f,o,aO,ai,aP,aQ,aR,aS int32
var t,aT,aj,aU,aV,aW,aX,ak,al,aY,aZ,am,K,L,an,ao int32
var N,a0,O,h int32
var ap,a1,aq int64
ar=m.G0
b=ar-32
m.G0=b
as=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if as&1!=0{goto j
}
P=28086528
k:ap= *_i64(a,uint32(P))
Q= *_i32(a,uint32(l1))
u=Q+20
*_i32(a,uint32(l1)+8)=u
at= *_i32(a,uint32(Q)+16)
R=u+at
*_i32(a,uint32(l1)+12)=R
c=u
i=R
l:if uint32(i)<=uint32(c){goto e
}
au= *_i32(a,uint32(l1)+24)
S=c+au
v=Fn37982(m,S,38,i-S)
a=m.M
if l2!=0{goto f
}
if v!=0{goto f
}
*_i32(a,uint32(l1)+24)=i-c
e:am= *(*int32)(unsafe.Add(a,_consts[97]))
if am!=0{goto m
}
K=0
n:if l2!=0{h=K
goto b
}
if am!=0{h=K
goto b
}
L=0
an= *_i32(a,uint32(l1))
ao=an+20
N= *_i32(a,uint32(l1)+8)
if ao==N{h=L
goto b
}
a0= *_i32(a,uint32(l1)+12)
O=a0-N
*_i32(a,uint32(an)+16)=O
if O==0{h=L
goto b
}
base.MemoryCopy(m,ao,N,O)
h=L
b:m.G0=b+32
return h
j:P=28087568
goto k
o:h= -1
goto b
f:if v!=0{goto p
}
j=i
q:T=j-c
p=Fn37982(m,c,61,T)
a=m.M
if p==0{goto r
}
av=0
*_u8(a,uint32(p))=uint8(av)
U= *_i32(a,uint32(l1)+8)
V=p+1
q=U
w=p-U
W=V
k=j-V
s:if w!=0{goto t
}
ab=q
u:aA=0
*_u8(a,uint32(ab))=uint8(aA)
g=Fn11472(m,W,k)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+12)=g
aC= *(*int32)(unsafe.Add(a,_consts[97]))
if aC!=0{goto v
}
if k!=0{goto w
}
ag=0
x:aJ= *_i32(a,uint32(l1)+8)
aK= *(*int32)(unsafe.Add(a,_consts[98]))
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,0,aJ,b+12,ag,b+8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto y
}
z:aV= *(*int32)(unsafe.Add(a,_consts[97]))
aW= *_i32(a,uint32(b)+12)
Fn11415(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aV!=0{goto e
}
*_i32(a,uint32(l1)+24)=0
ak= *_i32(a,uint32(l1)+12)
al=j+base.B2i32(j!=ak)
*_i32(a,uint32(l1)+8)=al
a1= *_i64(a,uint32(l1)+16)
aq=a1+1
*_i64(a,uint32(l1)+16)=aq
if uint64(ap)<uint64(aq){goto A
}
aZ= *(*int32)(unsafe.Add(a,_consts[97]))
if aZ==0{c=al
i=ak
goto l
}
B:goto o
p:j=v
goto q
r:q=c
w=T
W=9844351
k=0
goto s
t:x=w
l=q
d=q
C:y=x-1
z=int32(*_u8(a,uint32(d)))
if z==43{goto D
}
if uint32(y)<2{goto c
}
if z!=37{goto c
}
A=int32(*_u8(a,uint32(d)+1))
ax=Fn37837(m,A)
a=m.M
if ax==0{goto c
}
B=int32(*_u8(a,uint32(d)+2))
ay=Fn37837(m,B)
a=m.M
if ay==0{goto c
}
X=6
Y=9
az=int32(uint32(B)>>(uint(X)%32))*Y+(B&15|(int32(uint32(A)>>(uint(X)%32))*Y+A)<<4)
*_u8(a,uint32(l))=uint8(az)
r=x-3
C=d+2
g:Z=1
aa=l+Z
if r!=0{x=r
l=aa
d=C+Z
goto C
}
ab=aa
goto u
D:aw=32
*_u8(a,uint32(l))=uint8(aw)
r=y
C=d
goto g
c: *_u8(a,uint32(l))=uint8(z)
r=y
C=d
goto g
a:return 0
v:Fn11415(m,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto e
w:if k!=0{goto E
}
J=g
F:aI=0
*_u8(a,uint32(J))=uint8(aI)
ag=J-g
goto x
E:D=k
n=g
e=g
G:E=D-1
F=int32(*_u8(a,uint32(e)))
if F==43{goto H
}
if uint32(E)<2{goto d
}
if F!=37{goto d
}
G=int32(*_u8(a,uint32(e)+1))
aF=Fn37837(m,G)
a=m.M
if aF==0{goto d
}
H=int32(*_u8(a,uint32(e)+2))
aG=Fn37837(m,H)
a=m.M
if aG==0{goto d
}
ac=6
ad=9
aH=int32(uint32(H)>>(uint(ac)%32))*ad+(H&15|(int32(uint32(G)>>(uint(ac)%32))*ad+G)<<4)
*_u8(a,uint32(n))=uint8(aH)
s=D-3
I=e+2
h:ae=1
af=n+ae
if s!=0{D=s
n=af
e=I+ae
goto G
}
J=af
goto F
H:aE=32
*_u8(a,uint32(n))=uint8(aE)
s=E
I=e
goto h
d: *_u8(a,uint32(n))=uint8(F)
s=E
I=e
goto h
y:aN= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b)+8)
if 2<=uint32(f){goto I
}
if f==0{goto J
}
aR=int32(*_u8(a,uint32(ah)))
aS= *_i32(a,uint32(aR<<2)+uint32(_consts[89]))
t=aS
i: *_i32(a,uint32(b)+16)=t
aT= *_i32(a,uint32(t)+4)
if aT&64!=0{goto K
}
aj=262
L: *_i32(a,uint32(b)+24)=aj
Fn11035(m,aN,b+16,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto z
I:o=Fn11465(m,f,1,24)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(o)+16)=f
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ai=o+20
if f!=0{goto M
}
N:aP=0
*_u8(a,uint32(f+ai))=uint8(aP)
t=o
goto i
M:base.MemoryCopy(m,ai,ah,f)
goto N
J:aQ= *(*int32)(unsafe.Add(a,_consts[88]))
t=aQ
goto i
K:aj=6
goto L
A: *_i64(a,uint32(b))=ap
Fn10898(m,0,2,9465537,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto B
m:K= -1
goto n
}
func Fn11042(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,G,b,H,I,J,i,j,o,K,p,d,e,L,q,N int32
var O,P,Q,R,S,r,s,T,f,t,u,U,g,V,c,h int32
var W,v,X,Y,Z,aa,ab,ac,ad,k,w,x,ae,y,af,ag int32
var ah,ai,aj,ak,al,am,an,z,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,A,aA,B,aB,aC int32
var l,C,D,E,F int64
_,_,_,_=ah,al,as,ax
n=0
l=0
G=m.G0
b=G-48
m.G0=b
if l1==n{goto g
}
h:I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=I
i= *(*int32)(unsafe.Add(a,_consts[99]))
if i!=0{goto i
}
if l0==0{goto j
}
T=int32(*_u8(a,uint32(l0)))
if T==0{goto k
}
f=l0
C=l
l:t=43
u=Fn37989(m,f,t)
a=m.M
U=int32(*_u8(a,uint32(u)))
if U==t{goto m
}
g=0
n:if g!=0{goto o
}
V=Fn37997(m,f)
a=m.M
c=V
p:h=Fn11462(m,(c+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(h)+16)=c
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
v=h+20
if c!=0{goto q
}
r:X=0
*_u8(a,uint32(c+v))=uint8(X)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=h
Y= *_i32(a,uint32(b)+32)
Z=Fn13301(m,Y,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto s
}
c:D=C+1
if g!=0{f=g+1
C=D
goto l
}
ad= *(*int32)(unsafe.Add(a,_consts[99]))
k=ad
E=D
t:if k!=0{w=k
goto d
}
F=E
u: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=F
e:if l1==0{goto f
}
an=int32(*_u8(a,uint32(l1)+8))
if an!=7{goto f
}
z= *_i32(a,uint32(b)+32)
ao= *_i32(a,uint32(z))
*_i32(a,uint32(z))=ao+1
ap= *_i32(a,uint32(l1))
aq= *(*int32)(unsafe.Add(a,_consts[27]))
ar= *_i32(a,uint32(aq)+200)
as=Fn13286(m,ap,ar,b+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l1))
av= *(*int32)(unsafe.Add(a,_consts[27]))
aw= *_i32(a,uint32(av)+204)
ax=Fn13286(m,au,aw,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f:az=int32(*_u8(a,uint32(b)+41))
if az==0{goto b
}
A= *_i32(a,uint32(b)+32)
aA= *_i32(a,uint32(A))
B=aA-1
*_i32(a,uint32(A))=B
if B!=0{goto b
}
aB= *_i32(a,uint32(b)+32)
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:m.G0=b+48
return
g:H= *(*int32)(unsafe.Add(a,_consts[99]))
if H==0{goto b
}
goto h
a:return
d: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(w)
x= *_i32(a,uint32(b)+32)
ae= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ae+1
y=28089216
af= *(*int32)(unsafe.Add(a,_consts[27]))
ag= *_i32(a,uint32(af)+200)
ah=Fn13286(m,y,ag,b+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[27]))
ak= *_i32(a,uint32(aj)+204)
al=Fn13286(m,y,ak,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
j: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=0
goto e
i:if i<=0{w=i
goto d
}
j=0
o=n
v:K= *(*int32)(unsafe.Add(a,_consts[100]))
p= *_i32(a,uint32(K+j))
d=Fn37997(m,p)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=e+20
if d!=0{goto w
}
x:N=0
*_u8(a,uint32(d+q))=uint8(N)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=e
O= *_i32(a,uint32(b)+32)
P=Fn13301(m,O,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto y
}
z:r=o+1
s= *(*int32)(unsafe.Add(a,_consts[99]))
if r<s{j=j+4
o=r
goto v
}
k=s
E=l
goto t
w:base.MemoryCopy(m,q,p,d)
goto x
y:R= *_i32(a,uint32(b))
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto z
k:F=l
goto u
m:g=u
goto n
o:c=g-f
goto p
q:base.MemoryCopy(m,v,f,c)
goto r
s:ab= *_i32(a,uint32(b))
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
goto c
}
func Fn11675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var V,d,B,e,C,f,W,g,X,Y,D,Z,E,F,G,aa int32
var ab,h,ac,i,j,k,l,H,n,ad,o,ae,af,I,ag,J int32
var K,L,ah,ai,aj,ak,al,p,am,q,an,r,ao,ap,aq,s int32
var N,ar,as,at,au,t,av,u,aw,v,ax,ay,az,O,w,aA int32
var aB,P,aC,x,aD,y,aE,z,aF,aG,aH,c,Q,aI,A,b int32
var R,aJ,aK,aL,S,aM,aN,aO,aP,aQ,aR,T,aS,aT,U,aU int32
_,_,_,_,_,_,_=X,ae,ao,ax,aF,aJ,aP
V= *_i32(a,uint32(l1)+8)
if V!=0{goto b
}
c:return
b:d=l1+12
B=0
d:e= *_i32(a,uint32(l0))
if e!=0{goto e
}
g=2
f:X=Fn13743(m,l0,g,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
D= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(D)+16)
E=g
F=D
G=Z
g:aa=23331
*_u16(a,uint32(F+G)+20)=uint16(aa)
ab= *_i32(a,uint32(l0))
*_i32(a,uint32(ab)+16)=E
h= *_i32(a,uint32(d))
ac= *_i32(a,uint32(h)+8)
if ac!=0{goto h
}
i:x= *_i32(a,uint32(l0))
if x==0{goto j
}
aD= *_i32(a,uint32(x)+16)
y=aD+1
aE= *_i32(a,uint32(l0)+4)
if uint32(y)<uint32(aE){c=y
Q=x
goto k
}
z=y
l:aF=Fn13743(m,l0,z,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0))
c=z
Q=aH
k:aI=93
*_u8(a,uint32(c+Q+19))=uint8(aI)
A= *_i32(a,uint32(l0))
*_i32(a,uint32(A)+16)=c
b=c+1
R= *_i32(a,uint32(l0)+4)
if l3!=0{goto m
}
if uint32(R)<=uint32(b){goto n
}
T=A
o:aS=32
*_u8(a,uint32(T+b+19))=uint8(aS)
aT= *_i32(a,uint32(l0))
*_i32(a,uint32(aT)+16)=b
p:U=B+1
aU= *_i32(a,uint32(l1)+8)
if uint32(U)<uint32(aU){d=d+4
B=U
goto d
}
goto c
e:C= *_i32(a,uint32(e)+16)
f=C+2
W= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(W){E=f
F=e
G=C
goto g
}
g=f
goto f
a:return
h:i=0
j=h+12
q:k= *_i32(a,uint32(j))
if i!=0{goto r
}
s:aj= *_i32(a,uint32(k)+8)
Fn11685(m,l0,aj,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(k)+12)
if al!=0{goto t
}
u:P=i+1
aC= *_i32(a,uint32(h)+8)
if uint32(P)<uint32(aC){i=P
j=j+4
goto q
}
goto i
r:l= *_i32(a,uint32(l0))
if l==0{goto v
}
H= *_i32(a,uint32(l)+16)
n=H+2
ad= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(ad){J=l
K=n
L=H
goto w
}
o=n
x:ae=Fn13743(m,l0,o,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
I= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(I)+16)
J=I
K=o
L=ag
w:ah=8236
*_u16(a,uint32(J+L)+20)=uint16(ah)
ai= *_i32(a,uint32(l0))
*_i32(a,uint32(ai)+16)=K
goto s
v:o=2
goto x
t:p= *_i32(a,uint32(l0))
if p==0{goto y
}
am= *_i32(a,uint32(p)+16)
q=am+1
an= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(an){s=q
N=p
goto z
}
r=q
A:ao=Fn13743(m,l0,r,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0))
s=r
N=aq
z:ar=40
*_u8(a,uint32(s+N+19))=uint8(ar)
as= *_i32(a,uint32(l0))
*_i32(a,uint32(as)+16)=s
at= *_i32(a,uint32(k)+12)
Fn11674(m,l0,at,0,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
t= *_i32(a,uint32(l0))
if t==0{goto B
}
av= *_i32(a,uint32(t)+16)
u=av+1
aw= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(aw){O=t
w=u
goto C
}
v=u
D:ax=Fn13743(m,l0,v,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0))
O=az
w=v
C:aA=41
*_u8(a,uint32(O+w+19))=uint8(aA)
aB= *_i32(a,uint32(l0))
*_i32(a,uint32(aB)+16)=w
goto u
y:r=1
goto A
B:v=1
goto D
j:z=1
goto l
m:if uint32(R)<=uint32(b){goto E
}
S=A
F:aM=10
*_u8(a,uint32(S+b+19))=uint8(aM)
aN= *_i32(a,uint32(l0))
*_i32(a,uint32(aN)+16)=b
Fn11679(m,l0,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto p
E:aJ=Fn13743(m,l0,b,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l0))
S=aL
goto F
n:aP=Fn13743(m,l0,b,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l0))
T=aR
goto o
}
func Fn12083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,d,w,x,y,z,k,A,f,l,B,C,D,n,E,F int32
var G,H,g,o,I,J,K,L,N,O,P,Q,R,S,h,p int32
var T,U,q,V,W,X,Y,Z,aa,i,r,ab,ac,ad,ae,b int32
var c,s,j,t float64
var e,u,af int64
v=m.G0
d=v-16
m.G0=d
w=int32(*_u8(a,uint32(l1)+8))
switch w{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:case 5:goto o
case 9:goto p
}
Fn12533(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
c:b=1
a:m.G0=d+16
return b
n: *_i64(a,uint32(l2))=1
b=4
goto a
m: *_i64(a,uint32(l2))=0
b=4
goto a
p:V=int32(*_u8(a,uint32(l0)+4))
if V&64==0{goto q
}
r:X= *_i32(a,uint32(l1))
u= *_i64(a,uint32(X)+8)
*_i64(a,uint32(d)+8)=u
*_i64(a,uint32(d))=u
Fn13870(m,2,9531794,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z=int32(*_u8(a,uint32(l0)+4))
if Z&64!=0{goto e
}
aa= *_i32(a,uint32(l0))
i=1
r=aa-i
*_i32(a,uint32(l0))=r
switch r{case 0:goto s
case 1:goto e
default:b=i
goto a
}
o:L=int32(*_u8(a,uint32(l0)+4))
if L&64==0{goto t
}
u:c= *_f64(a,uint32(l1))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto v
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto w
}
e=base.I64_trunc_sat_f64_s(c)
f:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(c,base.F64_convert_i64_s(e))!=0{goto d
}
Fn13652(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
d: *_i64(a,uint32(l2))=e
R=int32(*_u8(a,uint32(l0)+4))
if R&64!=0{goto g
}
S= *_i32(a,uint32(l0))
h=1
p=S-h
*_i32(a,uint32(l0))=p
switch p{case 0:goto x
case 1:goto g
default:b=h
goto a
}
h:if n&64==0{goto y
}
z:Fn13870(m,8192,9081252,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
G=int32(*_u8(a,uint32(l0)+4))
if G&64!=0{goto i
}
H= *_i32(a,uint32(l0))
g=1
o=H-g
*_i32(a,uint32(l0))=o
switch o{case 0:goto A
case 1:goto i
default:b=g
goto a
}
l:D= *_i32(a,uint32(l0)+4)
n=D
goto h
k:x=int32(*_u8(a,uint32(l0)+4))
if x&64==0{goto B
}
C:Fn12086(m,l3)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
k= *_i32(a,uint32(l0)+4)
if k&64!=0{goto j
}
A= *_i32(a,uint32(l0))
f=1
l=A-f
*_i32(a,uint32(l0))=l
switch l{case 0:goto D
case 1:goto j
default:b=f
goto a
}
B:y= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=y+1
goto C
b:return 0
j:C= *(*int32)(unsafe.Add(a,_consts[84]))
if C==0{n=k
goto h
}
goto c
D:Fn13315(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
b=f
goto a
y:E= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=E+1
goto z
i:J= *(*int32)(unsafe.Add(a,_consts[84]))
if J!=0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(l2))=K
b=6
goto a
A:Fn13315(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=g
goto a
t:N= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=N+1
goto u
v:Fn13653(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
e=0
goto f
w:Fn13653(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
s=float64(1.8446744073709552e+19)
j=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),s)),c)
if base.F64_lt(j,float64(0))!=0{goto E
}
t=j
F:e=base.I64_trunc_sat_f64_u(t)
goto f
E:t=base.F64_add(j,s)
goto F
g:U= *(*int32)(unsafe.Add(a,_consts[84]))
if U!=0{goto G
}
q=4
H:b=q
goto a
x:Fn13315(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
b=h
goto a
G:q=1
goto H
q:W= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=W+1
goto r
e:ac= *(*int32)(unsafe.Add(a,_consts[84]))
if ac!=0{goto c
}
ad= *_i32(a,uint32(l1))
af= *_i64(a,uint32(ad)+8)
*_i64(a,uint32(l2))=af
b=4
goto a
s:Fn13315(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b=i
goto a
}
func Fn12466(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,y,e,af,f,ag,g,ah,ai,z,aj,ak,al,am,k,an int32
var l,A,n,h,ao,ap,B,aq,ar,i,C,as,at,D,o,p int32
var q,E,c,F,G,H,I,au,J,av,K,L,aw,N,ax,r int32
var ay,az,aA,aB,s,t,O,P,Q,u,R,S,T,U,aC,V int32
var aD,W,X,v,Y,aE,d,aF,Z,w,aa,x,b,ab,aG,aH int32
var aI,ac,aJ,ad,ae,aK,aL int32
j=0
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+4)
e=l0+y
af= *_i32(a,uint32(l1)+8)
f=l0+af
ag=int32(*_u8(a,uint32(f)+8))
if ag==6{goto e
}
aj=int32(*_u8(a,uint32(f)+8))
if aj==0{goto f
}
g:al=Fn13655(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e+k<<2))=al
an= *(*int32)(unsafe.Add(a,_consts[84]))
if an==0{D=k
goto b
}
l=k
A=j
n=e
h:h= *_i32(a,uint32(n))
ao=int32(*_u8(a,uint32(h)+4))
if ao&64!=0{i=l
goto c
}
ap= *_i32(a,uint32(h))
B=ap-1
*_i32(a,uint32(h))=B
if B!=0{i=l
goto c
}
Fn11415(m,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1)+16)
i=ar
c:C=A+1
if uint32(C)<=uint32(i){l=i
A=C
n=n+4
goto h
}
as= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+as)+8)=0
at= *_i32(a,uint32(l0))
return at
b:o=1
p=D+o
if uint32(p)<=uint32(o){goto i
}
q=p
j:E=q&3
if uint32(p)<4{goto k
}
c=e
F=0
G=512
H=j
l:I= *_i32(a,uint32(c+12))
au= *_i32(a,uint32(I)+16)
J= *_i32(a,uint32(c+8))
av= *_i32(a,uint32(J)+16)
K=4
L= *_i32(a,uint32(c+K))
aw= *_i32(a,uint32(L)+16)
N= *_i32(a,uint32(c))
ax= *_i32(a,uint32(N)+16)
r=au+(av+(aw+(ax+F)))
ay= *_i32(a,uint32(I)+4)
az= *_i32(a,uint32(J)+4)
aA= *_i32(a,uint32(L)+4)
aB= *_i32(a,uint32(N)+4)
s=ay&(az&(aA&(G&aB)))
t=H+K
if q&-4!=t{c=c+16
F=r
G=s
H=t
goto l
}
if E==0{v=r
Y=s
goto m
}
O=r
P=s
Q=t
n:u=l0+(y+Q<<2)
R=O
S=P
T=E
o:U= *_i32(a,uint32(u))
aC= *_i32(a,uint32(U)+16)
V=aC+R
aD= *_i32(a,uint32(U)+4)
W=S&aD
X=T-1
if X!=0{u=u+4
R=V
S=W
T=X
goto o
}
v=V
Y=W
m:aE= *_i32(a,uint32(l1)+12)
d=Fn11462(m,(v+28)&-8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(d)+16)=v
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
Z=l0+aE
*_i32(a,uint32(Z)+8)=262
*_i32(a,uint32(Z))=d
*_i32(a,uint32(d)+4)=Y|22
w=d+20
aa=0
x=e
p:b= *_i32(a,uint32(x))
ab= *_i32(a,uint32(b)+16)
if ab!=0{goto q
}
r:aG= *_i32(a,uint32(b)+16)
aH=int32(*_u8(a,uint32(b)+4))
if aH&64!=0{goto d
}
aI= *_i32(a,uint32(b))
ac=aI-1
*_i32(a,uint32(b))=ac
if ac!=0{goto d
}
Fn11415(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d:ad=w+aG
ae=aa+1
aK= *_i32(a,uint32(l1)+16)
if uint32(ae)<=uint32(aK){w=ad
aa=ae
x=x+4
goto p
}
aL=0
*_u8(a,uint32(ad))=uint8(aL)
return l1+28
e:g= *_i32(a,uint32(f))
ah=int32(*_u8(a,uint32(g)+4))
if ah&64==0{goto s
}
t:z= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e+z<<2))=g
D=z
goto b
s:ai= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ai+1
goto t
f:Fn12086(m,l0)
a=m.M
ak=m.ExcPending
if ak==0{goto g
}
a:return 0
i:q=o
goto j
k:O=0
P=512
Q=j
goto n
q:base.MemoryCopy(m,w,b+20,ab)
goto r
}
func Fn12477(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,b,t,i,l,z,n,A,g,j,c,B,C,o,k,D int32
var Q,E,u,v,R,S,p,e,h,q,r,T,F,U,V,w int32
var x,W,X,G,H,Y,y,I,Z,s,aa,J,f,ab,ac,ad int32
var K,ae,af,L,ag,d,ah,ai,aj,N,ak,O,al,am,an,ao int32
var ap,aq,ar int64
P=m.G0
b=P-16
m.G0=b
t= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l1)+25))
if i&6!=0{goto h
}
if i!=8{goto i
}
n= *_i32(a,uint32(l0)+8)
if n!=0{goto j
}
A=b
k:p=n
e=l0+t
h=A
q=base.B2i32(n==0)
l:r= *_i32(a,uint32(e)+8)
if r==0{goto m
}
if r&65280==0{s=e
goto d
}
if r&255!=10{goto n
}
G= *_i32(a,uint32(e))
H=G+8
Y=int32(*_u8(a,uint32(G)+17))
if Y==0{s=H
goto d
}
y=H
o:I= *_i32(a,uint32(y))
Z= *_i32(a,uint32(I))
*_i32(a,uint32(I))=Z+1
s=y
d:ap= *_i64(a,uint32(s)+4)
aa= *_i32(a,uint32(s))
*_i32(a,uint32(h))=aa
if q!=0{goto p
}
J=p
q: *_i64(a,uint32(J)+4)=ap
d=h
a: *_i32(a,uint32(l0))=l1
ah= *(*int32)(unsafe.Add(a,_consts[101]))
if ah==l0{goto r
}
e:if b!=d{goto c
}
aj=int32(*_u8(a,uint32(b)+9))
if aj==0{goto c
}
N= *_i32(a,uint32(b))
ak= *_i32(a,uint32(N))
O=ak-1
*_i32(a,uint32(N))=O
if O!=0{goto c
}
al= *_i32(a,uint32(b))
Fn13802(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
c:an=Fn12476(m,l0,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
m.G0=b+16
return an
s:f= *_i32(a,uint32(g))
ab=int32(*_u8(a,uint32(g)+8))
if ab==10{goto t
}
ar= *_i64(a,uint32(g)+4)
*_i32(a,uint32(c))=f
*_i64(a,uint32(c)+4)=ar
d=c
goto a
f:Q= *_i32(a,uint32(o)+4)
E= *_i32(a,uint32(o)+8)
u= *_i32(a,uint32(o))
*_i32(a,uint32(k))=u
if D!=0{goto u
}
v=C
v: *_i32(a,uint32(v)+8)=E
*_i32(a,uint32(v)+4)=Q
R=int32(*_u8(a,uint32(l1)+25))
if R!=1{d=k
goto a
}
if E&65280==0{d=k
goto a
}
S= *_i32(a,uint32(u))
*_i32(a,uint32(u))=S+1
d=k
goto a
g:j= *_i32(a,uint32(l0)+8)
if j!=0{goto w
}
c=b
x:B=base.B2i32(j==0)
if i==8{p=j
e=g
h=c
q=B
goto l
}
if i&3==0{goto s
}
C=j
o=g
k=c
D=B
goto f
h:g=l0+t
goto g
i:if i!=1{g=0
goto g
}
l= *_i32(a,uint32(l0)+8)
if l!=0{goto y
}
z=b
z:C=l
o=t
k=z
D=base.B2i32(l==0)
goto f
y:z=l
goto z
j:A=n
goto k
w:c=j
goto x
u:v=b
goto v
m: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if q!=0{goto A
}
F=p
B: *_i32(a,uint32(F)+8)=1
d=h
goto a
b:return 0
A:F=b
goto B
n:U=int32(*_u16(a,uint32(l0)+26))
if U&4097!=0{y=e
goto o
}
V= *_i32(a,uint32(e)+4)
w= *_i32(a,uint32(e))
*_i32(a,uint32(h))=w
if q!=0{goto C
}
x=p
D: *_i32(a,uint32(x)+8)=r
*_i32(a,uint32(x)+4)=V
W= *_i32(a,uint32(w)+4)
if W&-1008==0{goto E
}
F: *_i32(a,uint32(e)+8)=1
d=h
goto a
C:x=b
goto D
E: *_i32(a,uint32(l0))=l1
Fn13207(m,w)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto F
p:J=b
goto q
t:aq= *_i64(a,uint32(f)+12)
ac= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c))=ac
*_i64(a,uint32(c)+4)=aq
ad= *_i32(a,uint32(f))
K=ad-1
*_i32(a,uint32(f))=K
if K==0{goto G
}
af=int32(*_u8(a,uint32(f)+17))
if af==0{d=c
goto a
}
L= *_i32(a,uint32(f)+8)
ag= *_i32(a,uint32(L))
*_i32(a,uint32(L))=ag+1
d=c
goto a
G:Fn11458(m,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
d=c
goto a
r:Fn13609(m,l0,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto e
goto e
}
func Fn12607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,c,L,k,u,v,N,g,w,O,P,Q,b,h int32
var x,y,R,z,i,S,T,A,U,d,l,V,W,n,X,Y int32
var Z,e,aa,ab,j,ac,ad,ae,af,ag,o,B,p,ah,ai,aj int32
var ak,C,al,am,an,q,ao,D,ap,E,aq,ar,as,F,at,r int32
var au,G,av,f,aw,s,t,ax,H,ay,az,aA int32
var aB int64
I=m.G0
J=m.G4
if I-J<65536{goto i
}
K=m.G0
c=K-16
m.G0=c
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
k=l0+L
u=int32(*_u8(a,uint32(k)+8))
if u==12{goto j
}
g=k
w=u
k:O= *_i32(a,uint32(l1)+16)
P= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+Q
h=l0+P
x=w&255
if x!=8{goto l
}
z=g
m:i= *_i32(a,uint32(z))
S=int32(*_u8(a,uint32(h)+8))
if S==6{goto n
}
A=Fn13655(m,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=A
l=A
o:V= *_i32(a,uint32(i)+20)
W= *_i32(a,uint32(V)+36)
n=m.T0[W].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l,1,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if n==0{goto p
}
ag=int32(*_u8(a,uint32(n)+8))
if ag!=15{o=n
goto d
}
*_i32(a,uint32(b)+8)=15
b:if d==0{goto c
}
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{goto c
}
ak= *_i32(a,uint32(d))
C=ak-1
*_i32(a,uint32(d))=C
if C!=0{goto c
}
Fn11415(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:an= *_i32(a,uint32(l1)+8)
q=l0+an
ao=int32(*_u8(a,uint32(q)+9))
if ao==0{goto e
}
D= *_i32(a,uint32(q))
ap= *_i32(a,uint32(D))
E=ap-1
*_i32(a,uint32(D))=E
if E!=0{goto e
}
aq= *_i32(a,uint32(q))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e:as= *_i32(a,uint32(l1)+4)
F=l0+as
at=int32(*_u8(a,uint32(F)+9))
if at==0{goto f
}
r= *_i32(a,uint32(F))
au= *_i32(a,uint32(r))
G=au-1
*_i32(a,uint32(r))=G
if G!=0{goto f
}
av= *_i32(a,uint32(l1)+12)
f=l0+av
aw=int32(*_u8(a,uint32(f)+8))
if aw!=12{goto g
}
s= *_i32(a,uint32(f))
t= *_i32(a,uint32(s))
ax= *_i32(a,uint32(s)+4)
H= *_i32(a,uint32(s)+8)
*_i32(a,uint32(f)+8)=H
*_i32(a,uint32(f)+4)=ax
*_i32(a,uint32(f))=t
if H&65280==0{goto g
}
ay= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ay+1
g:Fn13802(m,r)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f:aA= *_i32(a,uint32(l0))
m.G0=c+16
return aA+28
i:base.Wasm_trap_unreachable()
for{}
j:v= *_i32(a,uint32(k))
N=int32(*_u8(a,uint32(v)+8))
g=v
w=N
goto k
h:Fn12307(m,g,h,l1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=o
B=O&3
if B==0{goto b
}
p= *_i32(a,uint32(c)+8)
if p==0{goto b
}
ah= *_i32(a,uint32(p)+28)
if ah&33554431==0{goto b
}
Fn12089(m,b,o,p,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
l:if x!=10{goto h
}
y= *_i32(a,uint32(g))
R=int32(*_u8(a,uint32(y)+16))
if R!=8{goto h
}
z=y+8
goto m
n:T= *_i32(a,uint32(h))
d=0
l=T
goto o
a:return 0
p:Y= *_i32(a,uint32(i)+20)
Z= *_i32(a,uint32(Y)+20)
e=m.T0[Z].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l,1,c,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if b==e{goto q
}
af= *(*int32)(unsafe.Add(a,_consts[84]))
if af==0{o=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto b
q:ab=int32(*_u8(a,uint32(e)+8))
if ab!=10{goto b
}
j= *_i32(a,uint32(e))
ac= *_i32(a,uint32(j))
if ac!=1{goto b
}
aB= *_i64(a,uint32(j)+8)
ad= *_i32(a,uint32(j)+16)
*_i32(a,uint32(e)+8)=ad
*_i64(a,uint32(e))=aB
Fn11458(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
goto b
}
func Fn12780(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,k,S,T,v,U,e,d,V,W,X,Y,Z,l,n,aa int32
var w,o,x,h,i,y,ab,ac,z,p,A,q,f,ad,ae,B int32
var af,ag,ah,ai,j,aj,C,ak,al,D,b,E,am,an,F,G int32
var r,ao,ap,aq,ar,as,at,au,av,aw,c,g,ax,ay,H,az int32
var I,aA,aB,J,K,aC,aD,aE,L,N,aF,O,aG,aH,s int32
var P,aI,aJ,t,aK,aL,aM int64
var u,aN,Q float64
_,_,_,_=X,aA,aD,aI
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+4)
k=l0+R
S=int32(*_u8(a,uint32(k)+8))
if S==6{goto k
}
v=Fn13655(m,k)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
e=v
d=v
l:V=int32(*_u8(a,uint32(l1)+16))
if V&10!=0{goto m
}
W=int32(*_u8(a,uint32(l0)+26))
if W&16==0{goto n
}
o:Z= *_i32(a,uint32(l0)+36)
l=Z
p:P= *_i64(a,uint32(d)+8)
if P==0{goto q
}
t=P
r:n= *_i32(a,uint32(l)+16)
aa= *_i32(a,uint32(l)+12)
w= *_i32(a,uint32(n+(aa|base.I32_wrap_i64(t))<<2))
if w== -1{goto s
}
o=w+n
x= *_i32(a,uint32(o)+24)
if x==d{q=o
goto f
}
h=o
i=x
t:aK= *_i64(a,uint32(h)+16)
if aK!=t{goto d
}
if i==0{goto d
}
y= *_i32(a,uint32(i)+16)
ab= *_i32(a,uint32(d)+16)
if y!=ab{goto d
}
ac=Fn37983(m,i+20,d+20,y)
a=m.M
if ac==0{q=h
goto f
}
d:z= *_i32(a,uint32(h)+12)
if z== -1{goto u
}
p=z+n
A= *_i32(a,uint32(p)+24)
if A!=d{h=p
i=A
goto t
}
q=p
f:f=q
g:if e==0{goto e
}
ad=int32(*_u8(a,uint32(e)+4))
if ad&64!=0{goto e
}
ae= *_i32(a,uint32(e))
B=ae-1
*_i32(a,uint32(e))=B
if B!=0{goto e
}
Fn11415(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
e:if f==0{goto v
}
ah=int32(*_u8(a,uint32(f)+8))
if ah==12{goto w
}
j=f
x:aj=int32(*_u8(a,uint32(l1)+16))
if aj&1==0{goto y
}
b=j
z:E=int32(*_u8(a,uint32(b)+8))
if base.B2i32(E!=10)==0{goto A
}
switch E-3{case 0:goto c
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5:goto F
case 6:goto G
default:}
H:c=0
a:g=c^1
h:ax= *(*int32)(unsafe.Add(a,_consts[84]))
if ax!=0{goto I
}
H=int32(*_u8(a,uint32(l1)+27))
if H!=18{goto J
}
if g&1!=0{goto K
}
aA=27830836
aB= *(*int32)(unsafe.Add(a,_consts[102]))
J=aB-1
*(*int32)(unsafe.Add(a,_consts[102]))=J
K= *_i32(a,uint32(l1)+36)
if J==0{goto L
}
M:aC=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if aC==1{O=K
goto i
}
s=K
j:return s
k:T= *_i32(a,uint32(k))
e=0
d=T
goto l
b:return 0
m:l=28089216
goto p
n:X=Fn12041(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto o
q:aI=Fn13772(m,d)
a=m.M
aJ= *_i64(a,uint32(d)+8)
t=aJ
goto r
s:f=0
goto g
u:f=0
goto g
v:ag= *_i32(a,uint32(l1)+16)
g=ag
goto h
w:ai= *_i32(a,uint32(f))
j=ai
goto x
y:C=int32(*_u8(a,uint32(j)+8))
if C==10{goto N
}
D=C
O:g=base.B2i32(1<uint32(D&255))
goto h
N:ak= *_i32(a,uint32(j))
al=int32(*_u8(a,uint32(ak)+16))
D=al
goto O
A:am= *_i32(a,uint32(b))
b=am+8
goto z
G:aw= *_i32(a,uint32(b))
aM= *_i64(a,uint32(aw)+8)
c=base.B2i32(aM!=0)
goto a
F:ar= *_i32(a,uint32(b))
as= *_i32(a,uint32(ar)+20)
at= *_i32(a,uint32(as)+72)
if at==3658{goto P
}
au=Fn13669(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
c=au
goto a
E:ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(ap)+24)
c=base.B2i32(aq!=0)
goto a
c:c=1
goto a
D:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+16)
if 1<uint32(G){goto c
}
r=0
if G==r{c=r
goto a
}
ao=int32(*_u8(a,uint32(F)+20))
if ao==48{c=r
goto a
}
goto c
C:u= *_f64(a,uint32(b))
if base.F64_ne(u,u)!=0{goto Q
}
Q=u
R:if base.F64_ne(Q,float64(0))!=0{goto c
}
goto H
B:aL= *_i64(a,uint32(b))
c=base.B2i32(aL!=0)
goto a
Q:Fn13644(m,18)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
aN= *_f64(a,uint32(b))
Q=aN
goto R
P:c=1
goto a
I:ay= *_i32(a,uint32(l0))
return ay
i:aG=Fn12112(m,l0,O)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
s=aG
goto j
S:if g&1==0{goto T
}
aD=27830836
aE= *(*int32)(unsafe.Add(a,_consts[102]))
L=aE-1
*(*int32)(unsafe.Add(a,_consts[102]))=L
N= *_i32(a,uint32(l1)+36)
if L==0{goto U
}
V:aF=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if aF!=1{s=N
goto j
}
O=N
goto i
J:if H==34{goto S
}
az= *_i32(a,uint32(l1)+12)
if g&1!=0{goto W
}
I=2
X: *_i32(a,uint32(l0+az)+8)=I
return l1+28
W:I=3
goto X
K:return l1+56
L: *(*int32)(unsafe.Add(a,_consts[102]))=65536
m.Gophper.Yield(m)
a=m.M
goto M
T:return l1+56
U: *(*int32)(unsafe.Add(a,_consts[102]))=65536
m.Gophper.Yield(m)
a=m.M
goto V
}
func Fn13345(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var av,c,aw,L,ax,l,N,ay,i,v,n,az,w,x,j,O int32
var y,P,Q,R,z,aA,S,T,U,aB,e,V,W,aC,aD,aE int32
var aF,o,b,aG,X,aH,A,Y,aI,d,Z,aa,ab,aJ,f,ac int32
var g,ad,B,aK,ae,aL,p,af,aM,q,C,r,aN,D,E,k int32
var ag,F,ah,ai,aj,G,aO,ak,al,am,aP,h,aQ,aR,aS,aT int32
var an,ao,s int32
var ap,H,aq,I,t,ar,as,J,at,K,u,aU,au int64
_,_=aQ,aS
av=m.G0
c=av-32
m.G0=c
aw=int32(*_u8(a,uint32(l0)+8))
if aw&4!=0{goto g
}
L= *_i32(a,uint32(l0)+20)
if L==0{goto g
}
ax= *_i32(a,uint32(l0)+16)
l=ax+24
N=L<<5
l:ay=int32(*_u8(a,uint32(l-16)))
if ay==0{goto a
}
i= *_i32(a,uint32(l))
if i==0{goto a
}
v=int32(*_i8(a,uint32(i)+20))
if 57<v{goto a
}
n= *_i32(a,uint32(i)+16)
if v<=47{goto m
}
n:w=i+20
x=c+24
j=0
O=int32(*_u8(a,uint32(w)))
y=base.B2i32(O==45)
P=w+y
ap=int64(*_i8(a,uint32(P)))
if base.B2i32(1<uint32(n))&base.B2i32(ap==48)!=0{e=j
goto b
}
if 19<n-y{e=j
goto b
}
H=ap-48
*_i64(a,uint32(x))=H
if O==45{goto o
}
Q=1
p:if n!=Q{goto q
}
t=H
r:aB=int32(*_u8(a,uint32(w)))
if aB==45{goto s
}
if t<0{e=j
goto b
}
t:e=1
b:if e!=0{goto u
}
a:V=32
W=N-V
if W!=0{l=l+V
N=W
goto l
}
g:if l1!=0{goto v
}
aE=int32(*_u8(a,uint32(l0)+4))
if aE&64!=0{s=l0
goto f
}
aF= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aF+1
s=l0
f:m.G0=c+32
return s
u:o= *_i32(a,uint32(l0)+24)
b=Fn11440(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto d
}
*_i32(a,uint32(b)+48)=501
*_i64(a,uint32(b)+40)=int64(-9223372036854775807-1)
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=23707240
*_i64(a,uint32(b)+8)= -8589934584
*_i64(a,uint32(b))=30064771073
if uint32(o)<9{A=8
goto h
}
if 33554433<=uint32(o){goto w
}
A=int32(2)<<(uint(base.I32_clz(o-1)^31)%32)
h: *_i32(a,uint32(b)+28)=A
Y= *_i32(a,uint32(l0)+20)
if Y!=0{goto x
}
y:s=b
goto f
m:if v!=45{goto a
}
az=int32(*_u8(a,uint32(i)+21))
if uint32((az-58)&255)<246{goto a
}
goto n
o:Q=2
goto p
q:R=y^ -1+n
aq=H
z=P+1
z:aA=int32(*_u8(a,uint32(z)))
S=aA-48
if 9<uint32(S&255){e=j
goto b
}
I=aq*10+base.I64_extend_i32_u(S)&255
*_i64(a,uint32(x))=I
T=1
U=R-T
if U!=0{R=U
aq=I
z=z+T
goto z
}
t=I
goto r
s:if t-1<0{e=j
goto b
}
*_i64(a,uint32(x))=0-t
goto t
v:aC=Fn13279(m,l0)
a=m.M
aD=m.ExcPending
if aD==0{s=aC
goto f
}
d:return 0
w: *_i64(a,uint32(c)+4)=137438953504
*_i32(a,uint32(c))=o
X=0
Fn11410(m,X,9514060,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
A=X
goto h
x:aI= *_i32(a,uint32(l0)+16)
d=aI
Z=Y<<5
A:aa=int32(*_u8(a,uint32(d+8)))
if aa==12{goto B
}
f=d
ac=aa
C:if ac&255==0{goto i
}
ar= *_i64(a,uint32(d+16))
*_i64(a,uint32(c)+24)=ar
g= *_i32(a,uint32(d+24))
ad= *_i32(a,uint32(f)+8)
if ad&65280==0{q=f
goto j
}
if ad&255!=10{p=f
goto k
}
B= *_i32(a,uint32(f))
aK= *_i32(a,uint32(B))
if aK!=1{p=f
goto k
}
ae=B+8
aL=int32(*_u8(a,uint32(B)+17))
if aL==0{q=ae
goto j
}
p=ae
k:af= *_i32(a,uint32(p))
aM= *_i32(a,uint32(af))
*_i32(a,uint32(af))=aM+1
q=p
j:if g!=0{goto D
}
au=ar
E:aQ=Fn13303(m,b,au,q)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
i:an=32
ao=Z-an
if ao!=0{d=d+an
Z=ao
goto A
}
goto y
B:ab= *_i32(a,uint32(d))
aJ=int32(*_u8(a,uint32(ab)+8))
f=ab
ac=aJ
goto C
e:aS=Fn13286(m,b,g,q)
a=m.M
aT=m.ExcPending
if aT!=0{goto d
}
goto i
D:C=int32(*_i8(a,uint32(g)+20))
if 57<C{goto e
}
r= *_i32(a,uint32(g)+16)
if C<=47{goto F
}
G:D=g+20
E=c+24
k=0
ag=int32(*_u8(a,uint32(D)))
F=base.B2i32(ag==45)
ah=D+F
as=int64(*_i8(a,uint32(ah)))
if base.B2i32(1<uint32(r))&base.B2i32(as==48)!=0{h=k
goto c
}
if 19<r-F{h=k
goto c
}
J=as-48
*_i64(a,uint32(E))=J
if ag==45{goto H
}
ai=1
I:if r!=ai{goto J
}
u=J
K:aP=int32(*_u8(a,uint32(D)))
if aP==45{goto L
}
if u<0{h=k
goto c
}
M:h=1
c:if h==0{goto e
}
aU= *_i64(a,uint32(c)+24)
au=aU
goto E
F:if C!=45{goto e
}
aN=int32(*_u8(a,uint32(g)+21))
if uint32((aN-58)&255)<246{goto e
}
goto G
H:ai=2
goto I
J:aj=F^ -1+r
at=J
G=ah+1
N:aO=int32(*_u8(a,uint32(G)))
ak=aO-48
if 9<uint32(ak&255){h=k
goto c
}
K=at*10+base.I64_extend_i32_u(ak)&255
*_i64(a,uint32(E))=K
al=1
am=aj-al
if am!=0{aj=am
at=K
G=G+al
goto N
}
u=K
goto K
L:if u-1<0{h=k
goto c
}
*_i64(a,uint32(E))=0-u
goto M
}
func Fn13745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,q,x,j,y,z,k,A,l,B,C,n,r,o,D int32
var p,E,F,g,s,G,t,T,H,U,V,I,J,K,u,L int32
var v,N,b,d,e,W,X,f,Y,Z,aa,ab,ac,ad,ae,O int32
var P,Q,w,af,ag,ah,c,R,S int32
_=U
h=0
if l2==h{goto f
}
if l2!=1{goto g
}
o=l2
D=h
h:p=int32(*_u8(a,uint32(l1+D)))
if int32(1)<<(uint(p)%32)&134233600!=0{goto i
}
E=0
j:if E!=0{goto c
}
if p==92{goto c
}
if uint32((p-127)&255)<161{goto k
}
F=o
l:g=F
b:s= *_i32(a,uint32(l0))
if s!=0{goto m
}
H=g
n:U=Fn13743(m,l0,H,0)
a=m.M
V=m.ExcPending
if V!=0{goto o
}
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+16)
K=J+g
u=I
L=J
p: *_i32(a,uint32(u)+16)=K
if l2!=0{goto q
}
r:return
f:g=h
goto b
g:i=l2
q=h
s:x=l1+q
j=int32(*_u8(a,uint32(x)))
if int32(1)<<(uint(j)%32)&134233600!=0{goto t
}
y=0
u:if y!=0{goto d
}
if j==92{goto d
}
if uint32((j-127)&255)<161{goto v
}
z=i
w:k=z
x:A=1
l=int32(*_u8(a,uint32(x+A)))
if A<<(uint(l)%32)&134233600!=0{goto y
}
B=0
z:if B!=0{goto e
}
if l==92{goto e
}
if uint32((l-127)&255)<161{goto A
}
C=k
B:n=C
C:r=q+2
if l2&-2!=r{i=n
q=r
goto s
}
if l2&1==0{g=n
goto b
}
o=n
D=r
goto h
d:k=i+1
goto x
t:y=base.B2i32(uint32(j)<=27)
goto u
v:z=i+3
goto w
e:n=k+1
goto C
y:B=base.B2i32(uint32(l)<=27)
goto z
A:C=k+3
goto B
c:g=o+1
goto b
i:E=base.B2i32(uint32(p)<=27)
goto j
k:F=o+3
goto l
m:G= *_i32(a,uint32(s)+16)
t=G+g
T= *_i32(a,uint32(l0)+4)
if uint32(t)<uint32(T){K=t
u=s
L=G
goto p
}
H=t
goto n
o:return
q:v=l1
N=l2
b=u+L+20
D:d=b+1
e=int32(*_u8(a,uint32(v)))
W=base.B2i32(e==92)
if W==0{goto E
}
F:X=92
*_u8(a,uint32(b))=uint8(X)
f=b+2
switch e-9{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5,6,7,8,9,10,11,12,13,14,15,16,17:goto L
case 18:goto M
default:}
if e==92{goto N
}
L:ae=120
*_u8(a,uint32(b)+1)=uint8(ae)
O=int32(uint32(e)>>4)
if uint32(e)<160{goto O
}
P=O+55
P: *_u8(a,uint32(b)+2)=uint8(P)
Q=b+4
w=e&15
if uint32(w)<=9{goto Q
}
ag=w+55
*_u8(a,uint32(b)+3)=uint8(ag)
c=Q
a:R=1
S=N-R
if S!=0{v=v+R
N=S
b=c
goto D
}
goto r
N:ah=92
*_u8(a,uint32(d))=uint8(ah)
c=f
goto a
R: *_u8(a,uint32(b))=uint8(e)
c=d
goto a
E:if 160<uint32((e-127)&255){goto R
}
goto F
M:ad=101
*_u8(a,uint32(d))=uint8(ad)
c=f
goto a
I:ac=118
*_u8(a,uint32(d))=uint8(ac)
c=f
goto a
J:ab=102
*_u8(a,uint32(d))=uint8(ab)
c=f
goto a
G:aa=116
*_u8(a,uint32(d))=uint8(aa)
c=f
goto a
K:Z=114
*_u8(a,uint32(d))=uint8(Z)
c=f
goto a
H:Y=110
*_u8(a,uint32(d))=uint8(Y)
c=f
goto a
O:P=O|48
goto P
Q:af=w|48
*_u8(a,uint32(b)+3)=uint8(af)
c=Q
goto a
}
func Fn13776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ap,g,b,F,G,H,I,h,c,J,i,j,k,l,n,K int32
var L,N,aq,O,P,o,p,ar,q,r,s,Q,R,S,t,T int32
var u,U,V,as,W,X,v,w,at,x,y,z,Y,Z,aa,A int32
var ab,B,ac,ad,au,av,aw,ax,ae,d,af,ay,az,aA,C int32
var ag,ah,aB,aC,aD,aE,aF,aG,aH,aI,f,ai,e,aJ,aj,aK int64
var ak,aL,al,aM,am,aN,an,aO,ao,aP,D,E,aQ,aR int64
_=az
ap=m.G0
g=ap-16
m.G0=g
ag=5381
if 8<=uint32(l1){goto m
}
c=l0
e=ag
J=l1
n:switch J-1{case 0:K=c
ao=e
goto a
case 1:n=c
an=e
goto b
case 2:l=c
am=e
goto c
case 3:k=c
al=e
goto d
case 4:j=c
ak=e
goto e
case 5:i=c
aj=e
goto f
case 6:goto o
default:D=e
}
p:E=D|int64(-9223372036854775807-1)
L= *(*int32)(unsafe.Add(a,_consts[104]))
N=base.I32_wrap_i64(D)
aq= *(*int32)(unsafe.Add(a,_consts[105]))
O= *_i32(a,uint32(L+(N|aq)<<2))
if O!= -1{goto q
}
r:V= *(*int32)(unsafe.Add(a,_consts[106]))
as= *(*int32)(unsafe.Add(a,_consts[107]))
W= *_i32(a,uint32(V+(as|N)<<2))
if W!= -1{goto s
}
t:ad=(l1+28)& -8
if l2!=0{goto u
}
aw=Fn11462(m,ad)
a=m.M
ax=m.ExcPending
if ax!=0{goto g
}
ae=86
d=aw
v: *_i32(a,uint32(d)+16)=l1
af=d+20
if l1!=0{goto w
}
x: *_i64(a,uint32(d)+8)=E
ay=0
*_u8(a,uint32(l1+af))=uint8(ay)
*_i32(a,uint32(d)+4)=ae
*_i32(a,uint32(d))=1
*_i32(a,uint32(g)+8)=6
*_i32(a,uint32(g))=d
az=Fn13285(m,28088824,d,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto g
}
C=d
h:m.G0=g+16
return C
m:b=l0
ah=ag
F=l1
y:G=7
aB=int64(*_i8(a,uint32(b+G)))
aC=int64(*_i8(a,uint32(b+6)))
aD=int64(*_i8(a,uint32(b+5)))
aE=int64(*_i8(a,uint32(b+4)))
aF=int64(*_i8(a,uint32(b+3)))
aG=int64(*_i8(a,uint32(b+2)))
aH=int64(*_i8(a,uint32(b+1)))
aI=int64(*_i8(a,uint32(b)))
f=33
ai=aB+(aC+(aD+(aE+(aF+(aG+(aH+(aI+ah*f)*f)*f)*f)*f)*f)*f)*f
H=8
I=b+H
h=F-H
if uint32(G)<uint32(h){b=I
ah=ai
F=h
goto y
}
c=I
e=ai
J=h
goto n
a:aP=int64(*_i8(a,uint32(K)))
D=aP+ao*33
goto p
b:aO=int64(*_i8(a,uint32(n)))
K=n+1
ao=aO+an*33
goto a
c:aN=int64(*_i8(a,uint32(l)))
n=l+1
an=aN+am*33
goto b
d:aM=int64(*_i8(a,uint32(k)))
l=k+1
am=aM+al*33
goto c
e:aL=int64(*_i8(a,uint32(j)))
k=j+1
al=aL+ak*33
goto d
f:aK=int64(*_i8(a,uint32(i)))
j=i+1
ak=aK+aj*33
goto e
o:aJ=int64(*_i8(a,uint32(c)))
i=c+1
aj=aJ+e*33
goto f
q:P=O
z:o=P+L
aQ= *_i64(a,uint32(o)+16)
if aQ!=E{goto i
}
p= *_i32(a,uint32(o)+24)
ar= *_i32(a,uint32(p)+16)
if ar!=l1{goto i
}
q=0
if l1==q{u=q
goto j
}
r=p+20
s=l0
Q=l1
A:R=int32(*_u8(a,uint32(r)))
S=int32(*_u8(a,uint32(s)))
if R==S{goto B
}
u=R-S
j:if u==0{C=p
goto h
}
i:U= *_i32(a,uint32(o)+12)
if U!= -1{P=U
goto z
}
goto r
B:t=1
T=Q-t
if T!=0{r=r+t
s=s+t
Q=T
goto A
}
u=q
goto j
s:X=W
C:v=X+V
aR= *_i64(a,uint32(v)+16)
if aR!=E{goto k
}
w= *_i32(a,uint32(v)+24)
at= *_i32(a,uint32(w)+16)
if at!=l1{goto k
}
x=0
if l1==x{B=x
goto l
}
y=w+20
z=l0
Y=l1
D:Z=int32(*_u8(a,uint32(y)))
aa=int32(*_u8(a,uint32(z)))
if Z==aa{goto E
}
B=Z-aa
l:if B==0{C=w
goto h
}
k:ac= *_i32(a,uint32(v)+12)
if ac!= -1{X=ac
goto C
}
goto t
E:A=1
ab=Y-A
if ab!=0{y=y+A
z=z+A
Y=ab
goto D
}
B=x
goto l
u:au=Fn11413(m,ad)
a=m.M
av=m.ExcPending
if av==0{ae=214
d=au
goto v
}
g:return 0
w:base.MemoryCopy(m,af,l0,l1)
goto x
}
func Fn13990(m*base.Module,l0 int32)int32{a:=m.M
var ax,bN,b,bO,n,bP,c,bQ,ay,bR,bS,az,aA,bT,H,s int32
var o,I,aB,aC,aD,bU,aE,aF,aG,aH,aI,J,aJ,aK,aL,aM int32
var bV,aN,K,aO,aP,aQ,aR,aS,aT,bW,p,aU,aV,L,d,N int32
var e,O,bX,bY,P,aW,aX,aY,t,u,bZ,b0,b1,b2,b3,v int32
var q,Q,aZ,a0,a1,b4,a2,a3,a4,a5,a6,R,a7,a8,a9,ba int32
var b5,bb,S,bc,bd,be,T,U,V,b6,bf,bg,bh,W,f,X int32
var g,Y,b7,b8,Z,bi,bj,bk,w,x,b9,ca,cb,bl,aa,bm int32
var ab,bn,ac,ad,ae,bo,bp,bq,cc,cd,ce,cf,y,z,cg,ch int32
var br,bs,bt,bu,bv,bw,af,ag,A,h,B,r,bx,by,ah,i int32
var ai,j,aj,ci,cj,ak,bz,bA,bB,C,D,ck,cl,cm,al,bC int32
var bD,am,k,an,l,ao,cn,co,ap,bE,bF,bG,E,F,cp,cq int32
var cr,bH,aq,bI,ar,bJ,as,G,cs,ct,at,bK,au,bL,av,bM int32
var aw,cu int32
ax=0
bN=m.G0
b=bN-1104
m.G0=b
bO=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if bO==ax{goto q
}
r:m.G0=b+1104
return 1
q:n= *(*int32)(unsafe.Add(a,_consts[109]))
bP=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if bP==0{goto s
}
t:c= *(*int32)(unsafe.Add(a,_consts[111]))
bQ=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if bQ!=1{goto j
}
if c==0{goto j
}
*_i32(a,uint32(b))=c
ay=Fn11086(m,b- -64,1024,8635152,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[111]))
az=32
aA=Fn37989(m,bS,az)
a=m.M
bT=int32(*_u8(a,uint32(aA)))
if bT==az{goto u
}
H=0
v:if H!=0{goto w
}
aP=n
x:aQ=1024
if aQ<=ay{goto y
}
aR=ay
z:y=aR
z=aP
d:Fn10961(m,b- -64,y)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn10961(m,9836296,2)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
br=z
bs=1
A:bt=bs
bu=base.B2i32(br==304)
B:bv=b+1100
if bv!=0{goto C
}
bw=l0+24
D:af= *_i32(a,uint32(l0))
*_i32(a,uint32(bw))=af
if af!=0{goto E
}
ag=0
F:if ag==0{goto k
}
A=ag
h=bt
l:B= *_i32(a,uint32(A)+4)
if B==0{at=h
goto e
}
r= *_i32(a,uint32(A))
if uint32(B)<8{G=h
goto b
}
bx=9360964
by=int32(*_u8(a,uint32(r)))
if by!=0{goto G
}
bB=bx
H:C=bB
D=0
f:ck=Fn37838(m,D)
a=m.M
cl=int32(*_u8(a,uint32(C)))
cm=Fn37838(m,cl)
a=m.M
if ck-cm==0{goto I
}
if bu^1|base.B2i32(uint32(B)<14)!=0{G=h
goto b
}
bC=9361748
bD=int32(*_u8(a,uint32(r)))
if bD!=0{goto J
}
bG=bC
K:E=bG
F=0
g:cp=Fn37838(m,F)
a=m.M
cq=int32(*_u8(a,uint32(E)))
cr=Fn37838(m,cq)
a=m.M
if cp-cr!=0{G=h
goto b
}
bH=b+1100
if bH!=0{goto L
}
aq=l0+24
M:bI= *_i32(a,uint32(aq))
if bI==0{goto N
}
ar= *_i32(a,uint32(bI))
*_i32(a,uint32(aq))=ar
if ar!=0{goto O
}
bJ=0
P:as=bJ
Q:if as!=0{A=as
goto l
}
k:Fn10961(m,9836296,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto r
s:if n==200{bt=ax
bu=0
goto B
}
goto t
j:if c==0{goto c
}
aS=32
aT=Fn37989(m,c,aS)
a=m.M
bW=int32(*_u8(a,uint32(aT)))
if bW==aS{goto R
}
p=0
S:if p==0{goto c
}
if p-c<5{goto c
}
aU=9437747
aV=int32(*_u8(a,uint32(c)))
if aV!=0{goto T
}
aY=aU
U:t=aY
u=0
h:bZ=Fn37838(m,u)
a=m.M
b0=int32(*_u8(a,uint32(t)))
b1=Fn37838(m,b0)
a=m.M
if bZ-b1!=0{goto c
}
*_i32(a,uint32(b)+16)=p
b2=Fn11086(m,b- -64,1024,8608386,b+16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
v=p+1
m:q=v+1
Q=int32(*_i8(a,uint32(v)))
aZ=Q&255
if aZ==32{v=q
goto m
}
if 4294967290<uint32(Q-14){v=q
goto m
}
a0=1
switch aZ-43{case 0:a1=a0
goto n
default:case 2:goto V
}
a2=q-1
a3=Q
a4=a0
W:a5=0
a6=a3-48
if uint32(a6)<=9{goto X
}
S=a5
Y:if a4!=0{goto Z
}
bc=S
aa:y=b2
z=bc
goto d
a:return 0
u:H=aA
goto v
w:s=H+1
o:o=s+1
I=int32(*_i8(a,uint32(s)))
aB=I&255
if aB==32{s=o
goto o
}
if 4294967290<uint32(I-14){s=o
goto o
}
aC=1
switch aB-43{case 0:aD=aC
goto p
default:case 2:goto ab
}
aE=o-1
aF=I
aG=aC
ac:aH=0
aI=aF-48
if uint32(aI)<=9{goto ad
}
K=aH
ae:if aG!=0{goto af
}
aO=K
ag:aP=aO
goto x
p:bU=int32(*_i8(a,uint32(o)))
aE=o
aF=bU
aG=aD
goto ac
ab:aD=0
goto p
ad:J=aE+1
aJ=aI
aK=aH
ah:aL=10
aM=aK*aL-aJ
bV=int32(*_i8(a,uint32(J)))
aN=bV-48
if uint32(aN)<uint32(aL){J=J+1
aJ=aN
aK=aM
goto ah
}
K=aM
goto ae
af:aO=0-K
goto ag
y:aR=aQ
goto z
c:bd=b+1100
if bd!=0{goto ai
}
be=l0+24
aj:T= *_i32(a,uint32(l0))
*_i32(a,uint32(be))=T
if T!=0{goto ak
}
U=0
al:if U!=0{goto am
}
an:ad= *(*int32)(unsafe.Add(a,_consts[109]))
ae=23787324
ao:bo=ae+8
bp= *_i32(a,uint32(ae+4))
if bp==0{goto ap
}
if ad!=bp{ae=bo
goto ao
}
ap:bq= *_i32(a,uint32(bo))
if bq!=0{goto aq
}
*_i32(a,uint32(b)+32)=ad
ce=Fn11086(m,b- -64,1024,9104750,b+32)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
y=ce
z=n
goto d
R:p=aT
goto S
T:L=c+1
d=aU
N=4
e=aV
ar:O=int32(*_u8(a,uint32(d)))
if O==0{t=d
u=e
goto h
}
if N==0{t=d
u=e
goto h
}
if e!=O{goto as
}
at:P=1
aW=d+P
aX=int32(*_u8(a,uint32(L)))
if aX!=0{L=L+P
d=aW
N=N-P
e=aX
goto ar
}
aY=aW
goto U
as:bX=Fn37838(m,e)
a=m.M
bY=Fn37838(m,O)
a=m.M
if bX!=bY{t=d
u=e
goto h
}
goto at
n:b4=int32(*_i8(a,uint32(q)))
a2=q
a3=b4
a4=a1
goto W
V:a1=0
goto n
X:R=a2+1
a7=a6
a8=a5
au:a9=10
ba=a8*a9-a7
b5=int32(*_i8(a,uint32(R)))
bb=b5-48
if uint32(bb)<uint32(a9){R=R+1
a7=bb
a8=ba
goto au
}
S=ba
goto Y
Z:bc=0-S
goto aa
ai:be=bd
goto aj
ak:U=T+8
goto al
am:V=U
av:b6= *_i32(a,uint32(V)+4)
if uint32(b6)<8{goto aw
}
bf= *_i32(a,uint32(V))
bg=9360964
bh=int32(*_u8(a,uint32(bf)))
if bh!=0{goto ax
}
bk=bg
ay:w=bk
x=0
i:b9=Fn37838(m,x)
a=m.M
ca=int32(*_u8(a,uint32(w)))
cb=Fn37838(m,ca)
a=m.M
if b9-cb==0{br=n
bs=0
goto A
}
aw:bl=b+1100
if bl!=0{goto az
}
aa=l0+24
aA:bm= *_i32(a,uint32(aa))
if bm==0{goto aB
}
ab= *_i32(a,uint32(bm))
*_i32(a,uint32(aa))=ab
if ab!=0{goto aC
}
bn=0
aD:ac=bn
aE:if ac!=0{V=ac
goto av
}
goto an
ax:W=bf+1
f=bg
X=6
g=bh
aF:Y=int32(*_u8(a,uint32(f)))
if Y==0{w=f
x=g
goto i
}
if X==0{w=f
x=g
goto i
}
if g!=Y{goto aG
}
aH:Z=1
bi=f+Z
bj=int32(*_u8(a,uint32(W)))
if bj!=0{W=W+Z
f=bi
X=X-Z
g=bj
goto aF
}
bk=bi
goto ay
aG:b7=Fn37838(m,g)
a=m.M
b8=Fn37838(m,Y)
a=m.M
if b7!=b8{w=f
x=g
goto i
}
goto aH
az:aa=bl
goto aA
aB:ac=0
goto aE
aC:bn=ab+8
goto aD
aq: *_i32(a,uint32(b)+52)=bq
*_i32(a,uint32(b)+48)=ad
cc=Fn11086(m,b- -64,1024,8619487,b+48)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
y=cc
z=n
goto d
C:bw=bv
goto D
E:ag=af+8
goto F
e:bK=b+1100
if bK!=0{goto aI
}
au=l0+24
aJ:bL= *_i32(a,uint32(au))
if bL==0{goto aK
}
av= *_i32(a,uint32(bL))
*_i32(a,uint32(au))=av
if av!=0{goto aL
}
bM=0
aM:aw=bM
aN:if aw!=0{A=aw
h=at
goto l
}
goto k
b:Fn10961(m,r,B)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn10961(m,9836296,2)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
at=G
goto e
G:ah=r+1
i=bx
ai=6
j=by
aO:aj=int32(*_u8(a,uint32(i)))
if aj==0{C=i
D=j
goto f
}
if ai==0{C=i
D=j
goto f
}
if j!=aj{goto aP
}
aQ:ak=1
bz=i+ak
bA=int32(*_u8(a,uint32(ah)))
if bA!=0{ah=ah+ak
i=bz
ai=ai-ak
j=bA
goto aO
}
bB=bz
goto H
aP:ci=Fn37838(m,j)
a=m.M
cj=Fn37838(m,aj)
a=m.M
if ci!=cj{C=i
D=j
goto f
}
goto aQ
I:al=1
if h&al!=0{at=al
goto e
}
G=al
goto b
J:am=r+1
k=bC
an=12
l=bD
aR:ao=int32(*_u8(a,uint32(k)))
if ao==0{E=k
F=l
goto g
}
if an==0{E=k
F=l
goto g
}
if l!=ao{goto aS
}
aT:ap=1
bE=k+ap
bF=int32(*_u8(a,uint32(am)))
if bF!=0{am=am+ap
k=bE
an=an-ap
l=bF
goto aR
}
bG=bE
goto K
aS:cn=Fn37838(m,l)
a=m.M
co=Fn37838(m,ao)
a=m.M
if cn!=co{E=k
F=l
goto g
}
goto aT
L:aq=bH
goto M
N:as=0
goto Q
O:bJ=ar+8
goto P
aI:au=bK
goto aJ
aK:aw=0
goto aN
aL:bM=av+8
goto aM
}
func Fn14372(m*base.Module,l0 int32){a:=m.M
var o,f,d,p,b,c,h,i,j,k,g,e,q,w,n,r int32
var s,t,u int32
var l,v int64
o=0
base.MemoryFill(m,l0,o,int32(248))
f=Fn38022(m,16384)
a=m.M
*_i32(a,uint32(l0)+88)=f
if f!=0{goto d
}
p=0
*_i32(a,uint32(l0)+96)=p
*_i32(a,uint32(l0))=1
l=0
*_i64(a,uint32(l0)+88)=l
*_i32(a,uint32(l0)+76)=p
*_i64(a,uint32(l0)+136)=l
*_i64(a,uint32(l0)+68)=l
*_i64(a,uint32(l0)+144)=l
b: *_i32(a,uint32(l0)+168)=0
*_i64(a,uint32(l0)+160)=0
r= *_i32(a,uint32(l0)+180)
if r!=0{goto e
}
f: *_i32(a,uint32(l0)+188)=0
*_i64(a,uint32(l0)+180)=0
s= *_i32(a,uint32(l0)+192)
if s!=0{goto g
}
h: *_i32(a,uint32(l0)+200)=0
*_i64(a,uint32(l0)+192)=0
t= *_i32(a,uint32(l0)+208)
if t!=0{goto i
}
j: *_i32(a,uint32(l0)+216)=0
*_i64(a,uint32(l0)+208)=0
u= *_i32(a,uint32(l0)+220)
if u!=0{goto k
}
l: *_i32(a,uint32(l0)+228)=0
*_i64(a,uint32(l0)+220)=0
return
a: *_i32(a,uint32(l0))=1
Fn38023(m,f)
a=m.M
*_i32(a,uint32(l0)+96)=0
*_i64(a,uint32(l0)+88)=0
if d!=0{goto m
}
n: *_i32(a,uint32(l0)+76)=0
*_i64(a,uint32(l0)+68)=0
q=l0+136
if e!=0{goto o
}
n=g
p:v=0
*_i64(a,uint32(q)+8)=v
*_i64(a,uint32(q))=v
if n==0{goto b
}
Fn38023(m,n)
a=m.M
goto b
c:g=o
e=0
goto a
q: *_i32(a,uint32(l0)+80)=d
*_i32(a,uint32(l0)+76)=d
*_i32(a,uint32(l0)+72)=d+49152
b=Fn38022(m,640)
a=m.M
*_i32(a,uint32(l0)+136)=b
if b==0{goto c
}
*_i32(a,uint32(l0)+144)=b
*_i32(a,uint32(l0)+148)=b
*_i32(a,uint32(l0)+140)=b+640
c=Fn38022(m,64)
a=m.M
*_i32(a,uint32(l0)+160)=c
if c==0{goto r
}
*_i32(a,uint32(l0)+168)=c
*_i32(a,uint32(l0)+164)=c- -64
h=Fn38022(m,384)
a=m.M
*_i32(a,uint32(l0)+180)=h
if h==0{g=c
e=b
goto a
}
*_i32(a,uint32(l0)+188)=h
*_i32(a,uint32(l0)+184)=h+384
i=Fn38022(m,64)
a=m.M
*_i32(a,uint32(l0)+192)=i
if i==0{g=c
e=b
goto a
}
*_i32(a,uint32(l0)+200)=i
*_i32(a,uint32(l0)+196)=i- -64
j=Fn38022(m,192)
a=m.M
*_i32(a,uint32(l0)+208)=j
if j==0{g=c
e=b
goto a
}
*_i32(a,uint32(l0)+216)=j
*_i32(a,uint32(l0)+212)=j+192
k=Fn38022(m,128)
a=m.M
*_i32(a,uint32(l0)+220)=k
if k==0{g=c
e=b
goto a
}
*_i32(a,uint32(l0)+228)=k
*_i32(a,uint32(l0)+224)=k+128
return
d: *_i32(a,uint32(l0)+100)=f
*_i32(a,uint32(l0)+96)=f
*_i32(a,uint32(l0)+92)=f+16384
d=Fn38022(m,49152)
a=m.M
*_i32(a,uint32(l0)+68)=d
if d!=0{goto q
}
goto c
r:g=0
e=b
goto a
m:Fn38023(m,d)
a=m.M
goto n
o:Fn38023(m,e)
a=m.M
w= *_i32(a,uint32(l0)+160)
n=w
goto p
e:Fn38023(m,r)
a=m.M
goto f
g:Fn38023(m,s)
a=m.M
goto h
i:Fn38023(m,t)
a=m.M
goto j
k:Fn38023(m,u)
a=m.M
goto l
}
func Fn14503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,A,B,C,o,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,R,p,c,S,q,T,U,V,W,X,Y,Z,aa,d int32
var r,ab,e,ac,ad,ae,af,ag,ah,ai,aj,ak,s,t,b,al int32
var f,u,v,g,h,am,i,an,j,ao,k,w,x,ap,aq,l int32
var n,ar,y,as,at,au,av int32
z=m.G0
A=m.G4
if z-A<65536{goto k
}
B=m.G0
m.G0=B-32
if l3==0{goto c
}
C= *_i32(a,uint32(l0)+464)
o= *_i32(a,uint32(l0)+uint32(_consts[113]))
if o!=0{goto l
}
m:H= *_i32(a,uint32(l3)+44)
switch H{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
default:case 8:goto s
case 9:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 13:goto x
}
d=0
if l3==d{e=d
goto e
}
r= *_i32(a,uint32(l3)+28)
if r==0{e=d
goto e
}
ab= *_i32(a,uint32(r)+16)
e=base.B2i32(ab&1!=0)
e:if e==0{goto y
}
z:ad= *_i32(a,uint32(l0)+uint32(_consts[114]))
if ad==0{goto f
}
Fn14482(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+420)
if af==2{goto f
}
ag= *_i32(a,uint32(l0)+uint32(_consts[115]))
Fn14471(m,10,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+uint32(_consts[116]))
*_i32(a,uint32(l0)+uint32(_consts[116]))=ai+1
f:aj= *_i32(a,uint32(l0)+uint32(_consts[117]))
if l2!=aj{goto A
}
B:Fn14497(m,l0,l1,l2,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:av=m.G0
m.G0=av+32
return
k:base.Wasm_trap_unreachable()
for{}
c:goto b
l:D= *_i32(a,uint32(l3)+48)
E= *_i32(a,uint32(l3)+52)
F= *_i32(a,uint32(l0)+uint32(_consts[116]))
m.T0[o].(func(*base.Module,int32,int32,int32,int32))(m,l0,D,E,F+1)
a=m.M
G=m.ExcPending
if G==0{goto m
}
a:return
w:Fn14494(m,l0,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
v:Fn14493(m,l0,l2,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
u:Fn14492(m,l0,l2,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
t:Fn14491(m,l0,l2,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
s:Fn14490(m,l0,l2,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
x:Fn14489(m,l0,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
q:Fn14488(m,l0,l2,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
o:Fn14487(m,l0,l2,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
n:p= *_i32(a,uint32(l3)+12)
if p==0{goto c
}
c=p
C:Fn14503(m,l0,l1,l2,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q= *_i32(a,uint32(c)+8)
if q!=0{c=q
goto C
}
goto c
p:J= *_i32(a,uint32(l0)+uint32(_consts[114]))
if J==0{goto g
}
Fn14482(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+420)
if L==2{goto g
}
N= *_i32(a,uint32(l0)+uint32(_consts[115]))
Fn14471(m,10,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0)+uint32(_consts[116]))
*_i32(a,uint32(l0)+uint32(_consts[116]))=P+1
g:Q= *_i32(a,uint32(l0)+uint32(_consts[117]))
if l2!=Q{goto D
}
E:Fn14486(m,l0,l2,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
r:Fn14485(m,l0,l1,l2,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
D: *_i32(a,uint32(l0)+uint32(_consts[117]))=l2
goto E
h:s= *_i32(a,uint32(l0)+224)
t= *_i32(a,uint32(l3)+12)
if t==0{goto F
}
b=t
G:if b==0{goto H
}
al= *_i32(a,uint32(b)+44)
f=base.B2i32(al==4)
I:u=base.B2i32(f==0)
if f!=0{goto J
}
v= *_i32(a,uint32(b)+8)
if v!=0{b=v
goto G
}
g=s
h=u
i:Fn14495(m,l0,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
i=Fn14569(m,l0,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if i!=0{goto K
}
j=l2
L:Fn14497(m,l0,l1,j,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if i!=0{goto M
}
k=l2+g
N:w= *_i32(a,uint32(l3)+12)
x=h|base.B2i32(i!=0)
if x!=0{goto O
}
l=w
P:if l!=0{goto Q
}
j:if x==0{goto d
}
as= *_i32(a,uint32(l3)+12)
if as==0{goto d
}
Fn14495(m,l0,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:Fn14498(m,l0,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
y:ac= *_i32(a,uint32(l3)+44)
if ac!=7{goto h
}
if C!=0{goto h
}
goto z
A: *_i32(a,uint32(l0)+uint32(_consts[117]))=l2
goto B
F:g=s
h=1
goto i
J:g=0
h=u
goto i
H:f=0
goto I
K:j=0
goto L
M:k=0
goto N
O:if w==0{goto d
}
Fn14496(m,l0,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l3)+12)
l=aq
goto P
Q:n=l
R:Fn14503(m,l0,l1,k,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
y= *_i32(a,uint32(n)+8)
if y!=0{n=y
goto R
}
goto j
goto j
}
func Fn15326(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,E,F,G,c,q,h,H,I,i,J,r,d,j,o,K int32
var k,s,t,L,u,p,N,v,O,b,P,w,Q,x,R,y int32
var S,z,T,U,l,V,W,X,e,Y,Z,aa,A,ab,ac,ad int32
var n,ae,B,af,ag,C,ah,ai,D,aj,ak,al,am,f,an,ao int32
var ap,aq,ar int32
_=V
g=0
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
c=G-32
m.G0=c
if l0==0{goto b
}
q= *_i32(a,uint32(l0)+8)
if q==0{goto b
}
if l2|l3==0{goto j
}
I= *_i32(a,uint32(l0)+216)
switch I-1{case 0:r=44
goto f
case 1:goto k
default:}
i=0
*_i32(a,uint32(c)+20)=i
*_i32(a,uint32(c)+16)=l1
Fn15275(m,l0,1,105,3,l1,i,i,i,9727732,c+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=c+32
return
i:base.Wasm_trap_unreachable()
for{}
j:h=0
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c))=l1
Fn15275(m,l0,1,105,3,l1,h,h,h,9756254,c)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
f:d=l0+108
j= *_i32(a,uint32(r+q))
o=0
K=m.G0
k=K-16
m.G0=k
if j==o{f=g
goto c
}
if l1==0{f=g
goto c
}
if l3|l2==0{f=g
goto c
}
s= *_i32(a,uint32(j)+36)
if s==0{goto l
}
v=s
m:O= *(*int32)(unsafe.Add(a,_consts[118]))
b=m.T0[O].(func(*base.Module,int32)int32)(m,12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{e=o
goto e
}
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
w=Fn15578(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b))=w
if w==0{goto d
}
if l3!=0{goto n
}
o:if l2!=0{goto p
}
q:z=Fn15167(m,v,l1,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<z{goto r
}
if z<0{goto d
}
if d==0{goto g
}
U=int32(*_u8(a,uint32(d)+28))
if U&4==0{goto g
}
*_i32(a,uint32(k))=l1
l=0
V=Fn15486(m,d,l,526,2,l1,l,l,l,9766602,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g:Fn15499(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=g
c:m.G0=k+16
if f==0{goto s
}
t:an= *_i32(a,uint32(l0)+104)
if an==0{goto b
}
ao= *_i32(a,uint32(l0)+12)
if ao==0{goto b
}
ap= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(ap)+44)
if aq==0{goto b
}
ar= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=ar&1
goto b
k:r=48
goto f
e:if d!=0{goto u
}
n=0
Fn15147(m,n,n,n,23,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h:if e==0{f=g
goto c
}
B= *_i32(a,uint32(e))
if B!=0{goto v
}
w:C= *_i32(a,uint32(e)+4)
if C!=0{goto x
}
y:D= *_i32(a,uint32(e)+8)
if D!=0{goto z
}
A:al= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[al].(func(*base.Module,int32))(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=g
goto c
l:t= *_i32(a,uint32(j)+32)
if t!=0{goto B
}
u=0
C:p=Fn15164(m,0,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(j)+36)=p
if p==0{e=o
goto e
}
v=p
goto m
B:L= *_i32(a,uint32(t)+80)
u=L
goto C
d:e=b
goto e
n:x=Fn15578(m,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+8)=x
if x==0{goto d
}
goto o
p:y=Fn15578(m,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+4)=y
if y==0{goto d
}
goto q
r:f=b
goto c
u:Y=int32(*_u8(a,uint32(d)+28))
if Y&2!=0{goto D
}
A=0
ab= *_i32(a,uint32(d)+4)
ac= *_i32(a,uint32(d))
Fn15147(m,A,ab,ac,23,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto h
D:Z= *_i32(a,uint32(d))
Fn15273(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto h
v:af= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[af].(func(*base.Module,int32))(m,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto w
x:ah= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[ah].(func(*base.Module,int32))(m,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto y
z:aj= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[aj].(func(*base.Module,int32))(m,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto A
s: *_i32(a,uint32(l0)+100)=0
goto t
}
func Fn15737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,k,V,r,W,s,X,l,Y,b,t,u,c,Z,aa,ab int32
var v,w,x,ac,ad,h,i,j,ae,y,af,z,ag,A,B,C int32
var g,D,ah,E,F,e,G,H,I,n,o,J,ai,K,L,p int32
var N,d,aj,f,O,ak,P,Q,al,am,an,R,ao,S,ap,aq int32
var ar,T,U int32
var as int64
q=0
if l0!=0{goto g
}
U= -1
h:return U
g: *_i32(a,uint32(l0)+96)=0
*_i64(a,uint32(l0)+4)=0
k=l3|65536
*_i32(a,uint32(l0)+184)=k
V= *_i32(a,uint32(l0)+84)
if V!=0{goto i
}
r=Fn15070(m,50)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+84)=r
if r==0{return-1
}
i:s= *_i32(a,uint32(l0)+24)
if s!=0{b=s
goto d
}
X= *(*int32)(unsafe.Add(a,_consts[118]))
l=m.T0[X].(func(*base.Module,int32)int32)(m,128)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+24)=l
if l!=0{b=l
goto d
}
return-1
a:return 0
d:if b==0{goto j
}
*_i32(a,uint32(b)+124)=0
*_i32(a,uint32(b)+120)=10351
*_i32(a,uint32(b)+116)=10352
*_i32(a,uint32(b)+60)=10334
*_i32(a,uint32(b)+56)=10333
*_i32(a,uint32(b)+108)= -554844497
*_i32(a,uint32(b)+104)=10341
*_i32(a,uint32(b))=10319
*_i32(a,uint32(b)+96)=10339
*_i32(a,uint32(b)+20)=10324
*_i32(a,uint32(b)+16)=10323
*_i32(a,uint32(b)+12)=10322
*_i32(a,uint32(b)+8)=10321
*_i32(a,uint32(b)+4)=10320
*_i32(a,uint32(b)+36)=10328
*_i32(a,uint32(b)+32)=10327
*_i32(a,uint32(b)+24)=10325
*_i32(a,uint32(b)+100)=10340
t=10336
*_i32(a,uint32(b)+68)=t
*_i32(a,uint32(b)+64)=10335
*_i32(a,uint32(b)+52)=10332
*_i32(a,uint32(b)+48)=10331
*_i32(a,uint32(b)+44)=10330
*_i32(a,uint32(b)+40)=10329
*_i32(a,uint32(b)+28)=10326
u=10317
*_i32(a,uint32(b)+92)=u
*_i32(a,uint32(b)+88)=u
*_i32(a,uint32(b)+84)=10316
*_i32(a,uint32(b)+80)=10338
*_i32(a,uint32(b)+76)=10337
*_i32(a,uint32(b)+72)=t
j:c= *_i32(a,uint32(l0)+24)
as= *_i64(a,uint32(c)+56)
*_i32(a,uint32(c)+56)=10397
*_i32(a,uint32(c)+60)=10398
*_i64(a,uint32(l0)+32)=as
Z= *_i32(a,uint32(c)+108)
if Z== -554844497{goto k
}
v=q
w=q
l: *_i32(a,uint32(l0)+44)=v
*_i32(a,uint32(l0)+40)=w
x=10401
*_i32(a,uint32(c)+72)=x
*_i64(a,uint32(l0)+64)=0
*_i32(a,uint32(l0))=0
ac= *_i32(a,uint32(c)+68)
*_i32(a,uint32(c)+68)=x
*_i32(a,uint32(l0)+48)=ac
ad= *_i32(a,uint32(c)+100)
*_i32(a,uint32(c)+100)=10402
*_i32(a,uint32(l0)+52)=ad
h= *_i32(a,uint32(l0)+20)
i= *_i32(a,uint32(h)+296)
j= *_i32(a,uint32(l0)+88)
if j!=0{goto m
}
if i==0{goto n
}
B=h
C=i
o: *_i32(a,uint32(l0)+88)=C
g=B
c: *_i32(a,uint32(g)+436)=5
*_i32(a,uint32(g)+364)=1
*_i32(a,uint32(g)+272)=l0
D= *_i32(a,uint32(l0)+160)
if D!=0{goto p
}
q: *_i32(a,uint32(l0)+164)=0
E=1024
F=l3&E
*_i32(a,uint32(l0)+156)=int32(uint32(F)>>10)
if F!=0{goto r
}
e=k
s:G= *_i32(a,uint32(l0)+176)
if G==0{goto t
}
H= *_i32(a,uint32(l0)+168)
if H<=0{goto e
}
I=H
n=G
u:o=I-1
*_i32(a,uint32(l0)+168)=o
J= *_i32(a,uint32(n+o<<2))
if J!=0{goto v
}
p=o
N=n
w:if 0<p{I=p
n=N
goto u
}
e:if e&16!=0{goto x
}
y:d= *_i32(a,uint32(l0)+20)
if d==0{goto f
}
aj= *_i32(a,uint32(d)+32)
if aj!=0{goto z
}
f=1
*_i32(a,uint32(d)+288)=e&f
O=int32(uint32(e)>>(uint(f)%32))
*_i32(a,uint32(d)+16)=O&f
*_i32(a,uint32(d)+268)=int32(uint32(e)>>7)&f
*_i32(a,uint32(d)+104)=int32(uint32(e)>>4)&f
ak= *_i32(a,uint32(d)+360)
*_i32(a,uint32(d)+360)=ak&8087648|e&133921791
P=8
*_i32(a,uint32(d)+276)=O&6|int32(uint32(e)>>24)&P
Q=e^ -1
*_i32(a,uint32(d)+364)=int32(uint32(Q)>>12)&f
*_i32(a,uint32(d)+208)=int32(uint32(Q)>>(uint(P)%32))&f
f:if l2!=0{goto A
}
B:if l1==0{goto b
}
an= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(an)+36)
if R==0{goto b
}
ao= *_i32(a,uint32(R)+4)
if ao!=0{goto b
}
S=Fn15578(m,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+20)
ar= *_i32(a,uint32(aq)+36)
*_i32(a,uint32(ar)+4)=S
if S!=0{goto b
}
return-1
k:aa= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=10399
ab= *_i32(a,uint32(c)+120)
*_i32(a,uint32(c)+120)=10400
v=ab
w=aa
goto l
m:if i==0{*_i32(a,uint32(h)+296)=j
g=h
goto c
}
if i==j{g=h
goto c
}
Fn15097(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(y)+296)
*_i32(a,uint32(l0)+88)=af
g=y
goto c
n:z=Fn15095(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(A)+296)=z
B=A
C=z
goto o
p:Fn16111(m,D)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+160)=0
goto q
r:e=k-E
goto s
t: *_i64(a,uint32(l0)+168)=0
goto e
v:Fn15686(m,J)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
K= *_i32(a,uint32(l0)+176)
L= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(K+L<<2))=0
p=L
N=K
goto w
x: *_i32(a,uint32(l0)+8)=1
goto y
z:Fn15649(m,d,e)
a=m.M
goto f
A:al= *_i32(a,uint32(l0)+20)
Fn15289(m,al,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto B
b:T=0
*_i32(a,uint32(l0)+4)=T
U=T
goto h
}
func Fn15888(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,l,R,S,n,T,U,V,o,W,X,p,Y,q,b,r int32
var s,t,u,e,v,g,w,x,Z,aa,y,ab,z,h,A,c int32
var ac,ad,B,i,C,D,ae,E,af,ag,ah,ai,aj,F,j,ak int32
var f,G,al,am,an,ao,H,ap,I,J,d,K,L,aq,ar,k int32
var N,as,at,au,av,aw,ax,O,ay,P,az,aA int32
*_i64(a,uint32(l1)+76)=0
Q=int32(*_u8(a,uint32(l1)+32))
if Q&1!=0{goto e
}
*_i64(a,uint32(l1)+12)=0
b:V=int32(*_u8(a,uint32(l1)+32))
if V&2!=0{goto f
}
g: *_i32(a,uint32(l1)+20)=0
h:p= *_i32(a,uint32(l1)+24)
if p!=0{goto i
}
j:q= *_i32(a,uint32(l1)+56)
if q!=0{goto k
}
l:J= *_i32(a,uint32(l1)+52)
if J!=0{goto m
}
n:O= *_i32(a,uint32(l1)+60)
if O!=0{goto o
}
p:P= *_i32(a,uint32(l1)+64)
if P!=0{goto q
}
r:return
e:l= *_i32(a,uint32(l1)+12)
if l!=0{goto s
}
t:n= *_i32(a,uint32(l1)+16)
if n==0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[T].(func(*base.Module,int32))(m,n)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
goto b
s:R= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[R].(func(*base.Module,int32))(m,l)
a=m.M
S=m.ExcPending
if S==0{*_i32(a,uint32(l1)+12)=0
goto t
}
a:return
f:o= *_i32(a,uint32(l1)+20)
if o==0{goto h
}
W= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[W].(func(*base.Module,int32))(m,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto g
i:Fn16058(m,p)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+24)=0
goto j
k:b=q
u:r= *_i32(a,uint32(b)+8)
s= *_i32(a,uint32(b)+24)
if s==0{goto c
}
t= *_i32(a,uint32(b)+28)
if t<=0{goto c
}
u=0
e=u
v=u
g=s
w=t
v:x= *_i32(a,uint32(e+g))
if x!=0{goto w
}
z=g
h=w
x:A=v+1
if A<h{e=e+4
v=A
g=z
w=h
goto v
}
c:c= *_i32(a,uint32(b)+32)
if c!=0{goto y
}
z:H= *_i32(a,uint32(b)+36)
if H!=0{goto A
}
B: *_i32(a,uint32(b)+8)=0
I= *_i32(a,uint32(l0)+124)
if I!=0{goto C
}
D: *_i32(a,uint32(l0)+124)=b
if r!=0{b=r
goto u
}
*_i32(a,uint32(l1)+56)=0
goto l
w:Z= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[Z].(func(*base.Module,int32))(m,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
y= *_i32(a,uint32(b)+24)
*_i32(a,uint32(y+e))=0
ab= *_i32(a,uint32(b)+28)
z=y
h=ab
goto x
y:ac= *_i32(a,uint32(b)+20)
if ac!=24{f=c
goto d
}
ad= *_i32(a,uint32(c)+4)
if ad<=0{f=c
goto d
}
B=0
i=B
C=c
D=B
E:ae= *_i32(a,uint32(C))
E= *_i32(a,uint32(ae+i))
af= *_i32(a,uint32(E)+4)
ag= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[ag].(func(*base.Module,int32))(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[ai].(func(*base.Module,int32))(m,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=D+1
j= *_i32(a,uint32(b)+32)
ak= *_i32(a,uint32(j)+4)
if F<ak{i=i+4
C=j
D=F
goto E
}
f=j
d:G= *_i32(a,uint32(f))
if G!=0{goto F
}
G:an= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[an].(func(*base.Module,int32))(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+32)=0
goto z
F:al= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[al].(func(*base.Module,int32))(m,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto G
A:Fn15165(m,H,10421)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto B
C: *_i32(a,uint32(b)+12)=I
goto D
m:d=J
H:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(d)+8)
if L!=0{goto I
}
J:k= *_i32(a,uint32(d)+20)
if k!=0{goto K
}
L:aw= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[aw].(func(*base.Module,int32))(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if K!=0{d=K
goto H
}
*_i32(a,uint32(l1)+52)=0
goto n
I:aq= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[aq].(func(*base.Module,int32))(m,L)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto J
K:N= *_i32(a,uint32(k))
if N!=0{goto M
}
N:au= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[au].(func(*base.Module,int32))(m,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto L
M:as= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[as].(func(*base.Module,int32))(m,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto N
o:Fn15740(m,O)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+60)=0
goto p
q:az= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[az].(func(*base.Module,int32))(m,P)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+72)=0
*_i64(a,uint32(l1)+64)=0
goto r
}
func Fn17263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,h,r,f,k,g,l,n,o,c,s,t,D,p,u int32
var v,E,F,G,H,I,w,J,x,K,i,L,y,z,A,B int32
var q,C,N,O,j,P,d int32
var Q,R,S,T,U,V int64
b= *_i32(a,uint32(l0)+40)
e= *_i32(a,uint32(l0)+28)
h=e&512
if h!=0{goto d
}
r=4
e:f= *_i32(a,uint32(b+r))
k= *_i32(a,uint32(f)+4)
g= *_i32(a,uint32(f))
switch l1-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3,4,5,6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10,11:goto m
default:}
l= *_i32(a,uint32(b+int32(uint32(e)>>7)&4))
n= *_i32(a,uint32(l)+4)
if k!=n{goto n
}
o=0
o:switch l1-114{case 0:goto p
case 1:goto q
default:case 14:goto r
case 16:goto s
case 19:d=o
goto a
}
i:d=0
a:return d
d:r=0
goto e
m:return 1
l:return g
k: *_i32(a,uint32(l0)+24)=l2
return 1
j:P= *_i32(a,uint32(l0)+24)
return P
q:if l3==0{d=1
goto a
}
if h!=0{goto t
}
i= *_i32(a,uint32(b))
if b==0{j=i
goto b
}
L= *_i32(a,uint32(l0)+20)
if L==0{j=i
goto b
}
y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(y)+4)
A= *_i32(a,uint32(i)+4)
if z==A{j=i
goto b
}
B= *_i32(a,uint32(y))
if B!=0{goto u
}
v:q= *_i32(a,uint32(b))
C= *_i32(a,uint32(b)+4)
N= *_i32(a,uint32(C))
*_i32(a,uint32(q))=N
O= *_i32(a,uint32(q)+4)
*_i32(a,uint32(C)+4)=O
j=q
b: *_i32(a,uint32(l3))=j
return 1
p:H= *_i32(a,uint32(l0)+24)
if H==0{goto c
}
if b==0{goto c
}
I= *_i32(a,uint32(l0)+20)
if I==0{goto c
}
w= *_i32(a,uint32(b))
if h!=0{goto w
}
x:Fn17401(m,w)
a=m.M
J=m.ExcPending
if J!=0{goto y
}
c: *_i32(a,uint32(b))=l3
*_i32(a,uint32(l0)+24)=l2
x= *_i32(a,uint32(b)+4)
U= *_i64(a,uint32(l3))
*_i64(a,uint32(x))=U
V= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(x)+8)=V
return 1
h:if l3==0{goto z
}
*_i32(a,uint32(l3))=k
return g
s: *_i32(a,uint32(l0)+36)=l2
*_i32(a,uint32(l0)+28)=e& -4097
return 1
g:if e&4096==0{goto A
}
B:return base.B2i32(g==0)
r:if l2<0{goto C
}
if o+g<l2{d= -1
goto a
}
*_i32(a,uint32(f)+4)=l2+n
E= *_i32(a,uint32(l))
*_i32(a,uint32(f))=E-l2
F= *_i32(a,uint32(l)+8)
*_i32(a,uint32(f)+8)=F-l2
return l2
f:c= *_i32(a,uint32(b))
s= *_i32(a,uint32(c)+4)
if s==0{d=1
goto a
}
if h==0{goto D
}
v= *_i32(a,uint32(b)+4)
S= *_i64(a,uint32(v)+8)
*_i64(a,uint32(c)+8)=S
T= *_i64(a,uint32(v))
*_i64(a,uint32(c))=T
return 1
n:o=k-n
goto o
D:if e&1024==0{goto E
}
p=c
F:u= *_i32(a,uint32(b)+4)
Q= *_i64(a,uint32(p)+8)
*_i64(a,uint32(u)+8)=Q
R= *_i64(a,uint32(p))
*_i64(a,uint32(u))=R
return 1
E:t= *_i32(a,uint32(c)+8)
if t!=0{goto G
}
H: *_i32(a,uint32(c))=0
D= *_i32(a,uint32(b))
p=D
goto F
G:base.MemoryFill(m,s,int32(0),t)
goto H
C:return-1
A:G= *_i32(a,uint32(l0)+36)
if G!=0{d=0
goto a
}
goto B
z:return g
w: *_i32(a,uint32(w)+4)=0
goto x
y:return 0
t:K= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=K
return 1
u:base.MemoryCopy(m,A,z,B)
goto v
}
func Fn17357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,b,av,aw,C,c,D,E,F,g,o,p,G,q,H,I int32
var ax,ay,J,r,az,aA,s,h,i,j,aB,K,aC,k,L,N int32
var O,d,l,P,Q,aD,R,t,aE,S,T,U,aF,V,u,aG int32
var W,v,X,w,Y,Z,aa,ab,aH,ac,x,aI,ad,ae,y,af int32
var ag,e,ah,n,ai,aJ,aj,z,aK,ak,al,am,aL,an,A,aM int32
var ao,ap,aq,B,ar,as,at,au,aN,aO int32
f=0
b= *_i32(a,uint32(l3)+4)
av=Fn17313(m,l0,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av==0{goto c
}
if b==0{goto a
}
C= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l0))
if C!=0{goto d
}
D=c
e:E= *_i32(a,uint32(l1))
if E!=0{goto f
}
F=c
g:g=0
o=c
p=f
G=f
q=f
H=f
h:I=2
ax= *_i32(a,uint32(F+p<<(uint(I)%32)))
ay= *_i32(a,uint32(l1)+4)
J=31
r=ax&((g-ay)>>(uint(J)%32))
az= *_i32(a,uint32(D+q<<(uint(I)%32)))
aA= *_i32(a,uint32(l2)+4)
s=az&((g-aA)>>(uint(J)%32))
*_i32(a,uint32(o))=r+G-s
if s==r{goto i
}
h=base.B2i32(uint32(r)<uint32(s))
j:i=0-h
j=g+1
aB= *_i32(a,uint32(l2)+8)
K=31
aC= *_i32(a,uint32(l1)+8)
if j!=b{g=j
o=o+4
p=int32(uint32(j-aC)>>(uint(K)%32))+p
G=i
q=int32(uint32(j-aB)>>(uint(K)%32))+q
H=h
goto h
}
k= *_i32(a,uint32(l3))
L=b-1
if L==0{goto k
}
O=0
d=c
l=k
P=O
Q=O
l:aD= *_i32(a,uint32(l))
R=aD&i
t=R+P
aE= *_i32(a,uint32(d))
S=t+aE
*_i32(a,uint32(d))=S
T=4
U=d+T
aF= *_i32(a,uint32(l+T))
V=aF&i
u=V+(base.B2i32(uint32(S)<uint32(t))+base.B2i32(uint32(t)<uint32(R)))
aG= *_i32(a,uint32(U))
W=u+aG
*_i32(a,uint32(U))=W
v=base.B2i32(uint32(u)<uint32(V))+base.B2i32(uint32(W)<uint32(u))
X=8
w=Q+2
if b&-2!=w{d=d+X
l=l+X
P=v
Q=w
goto l
}
if b&1==0{ae=v
goto m
}
Y=v
Z=w
n:aa=Z<<2
ab=c+aa
aH= *_i32(a,uint32(k+aa))
ac=aH&i
x=ac+Y
aI= *_i32(a,uint32(ab))
ad=x+aI
*_i32(a,uint32(ab))=ad
ae=base.B2i32(uint32(x)<uint32(ac))+base.B2i32(uint32(ad)<uint32(x))
m:y=ae-h
if L==0{goto o
}
ag=0
e=c
ah=ag
n=k
ai=ag
p:aJ= *_i32(a,uint32(n))
aj=aJ&y
z=aj+ah
aK= *_i32(a,uint32(e))
ak=z+aK
*_i32(a,uint32(e))=ak
al=4
am=e+al
aL= *_i32(a,uint32(n+al))
an=aL&y
A=an+(base.B2i32(uint32(ak)<uint32(z))+base.B2i32(uint32(z)<uint32(aj)))
aM= *_i32(a,uint32(am))
ao=A+aM
*_i32(a,uint32(am))=ao
ap=base.B2i32(uint32(A)<uint32(an))+base.B2i32(uint32(ao)<uint32(A))
aq=8
B=ai+2
if b&-2!=B{e=e+aq
ah=ap
n=n+aq
ai=B
goto p
}
if b&1==0{goto a
}
ar=ap
as=B
q:at=as<<2
au=c+at
aN= *_i32(a,uint32(au))
aO= *_i32(a,uint32(k+at))
*_i32(a,uint32(au))=aN+(aO&y+ar)
a: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+4)=b
return 1
b:return 0
c:return 0
d:D=C
goto e
f:F=E
goto g
i:h=H
goto j
k:N=0
Y=N
Z=N
goto n
o:af=0
ar=af
as=af
goto q
}
func Fn17802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var y,j,aZ,a0,ag,a1,z,a2,a3,ah,a4,A,ai,aj,a5,B int32
var a6,a7,ak,a8,a9,al,ba,bb,bc,am,bd,e,C,D,b,be int32
var k,bf,n,bg,q,c,bh,d,E,F,G,bi,an,bj,H,r int32
var ao,ap,aq,I,ar,as,J,K,at,au,L,N,av,O,P,aw int32
var Q,R,ax,ay,az,aA,aB,aC,aD,aE,bk,S,aF,aG,T,aH int32
var U,V,aI,W,X,aJ,Y,Z,aK,aL,l,bl,bm,bn,bo,bp int32
var bq,br,bs,bt,bu,bv,bw,aa,ab,bx,i,by,s,ac,bz,t int32
var aM,ad,aN,aO,u,ae,aP,bA,v,aQ,bB,w,af,aR,aS,aT int32
var bC,x,o,aU,bD,bE,bF,bG,bH,bI,bJ,bK,bL,aV,f,g int32
var h,bM,bN,aW,bO,p,bP,bQ,bR,bS,bT,bU,aX,aY,bV,bW int32
var bX int32
y=0
if l0!=0{goto k
}
l:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9127215,148,8687103)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ag=0
Fn17930(m,16,786690,ag,ag)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
return 0
m:z= *_i32(a,uint32(l0)+16)
if z==0{goto n
}
A=0
ai= *_i32(a,uint32(l0)+8)
if ai==A{B=A
goto e
}
aj= *_i32(a,uint32(ai))
if aj==0{B=A
goto e
}
a5= *_i32(a,uint32(aj))
B=int32(uint32(a5^-1)>>2)&1
e:if B==0{goto o
}
if l1!=0{e=l1
goto f
}
a9= *_i32(a,uint32(l0)+44)
al=Fn17281(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if al!=0{e=al
goto f
}
Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9127215,163,8687103)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
am=0
Fn17930(m,16,524291,am,am)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
return 0
k:j= *_i32(a,uint32(l0)+8)
if j!=0{goto m
}
goto l
a:return 0
n:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9127215,152,8687103)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ah=0
Fn17930(m,16,125,ah,ah)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return 0
o:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9127215,157,8687103)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ak=0
Fn17930(m,16,159,ak,ak)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return 0
f:C=524291
D=172
b=Fn17309(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k=Fn17308(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
n=Fn17308(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if b==0{f=D
g=C
h=y
goto b
}
if k==0{f=D
g=C
h=y
goto b
}
if n==0{f=D
g=C
h=y
goto b
}
q=524304
c=Fn17759(m,j)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if c==0{goto p
}
d= *_i32(a,uint32(j)+8)
if d==0{goto q
}
E=0
F= *_i32(a,uint32(d)+4)
G=F-1
bi=int32(*_u8(a,uint32(d)+16))
if bi&4!=0{goto r
}
if F==0{goto s
}
bk= *_i32(a,uint32(d))
S= *_i32(a,uint32(bk+G<<2))
aF=0
aG=16
T=int32(uint32(S)>>(uint(aG)%32))
if T!=0{goto t
}
aH=aF
u:if T!=0{goto v
}
U=S
w:V=int32(uint32(U)>>8)
if V!=0{goto x
}
aI=0
y:if V!=0{goto z
}
W=U
A:X=int32(uint32(W)>>4)
if X!=0{goto B
}
aJ=0
C:if X!=0{goto D
}
Y=W
E:Z=int32(uint32(Y)>>2)
if Z!=0{goto F
}
aK=0
G:if Z!=0{goto H
}
aL=Y
I:l=G<<5|base.B2i32(S!=aF)|aH|aI|aJ|aK+base.B2i32(1<uint32(aL))
g:if l<64{p=c
goto c
}
bl=Fn17327(m,b,l)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{p=c
goto c
}
bn=Fn17327(m,k,l)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{p=c
goto c
}
bp=Fn17327(m,n,l)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{p=c
goto c
}
h:if l4!=0{goto J
}
bv=Fn17650(m,b,d,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
aa=bv
i:if aa==0{goto K
}
ab=0
bx=m.G0
i=bx-16
by= *_i32(a,uint32(b)+12)
if by!=0{o=ab
goto d
}
s= *_i32(a,uint32(b)+4)
if s==0{o=ab
goto d
}
ac= *_i32(a,uint32(b))
bz= *_i32(a,uint32(ac))
if bz==ab{goto L
}
t=0
M: *_i32(a,uint32(i)+12)=t
*_i32(a,uint32(i)+12)=t^ -1
aM=1
ad=t&aM
if s<2{o=ad
goto d
}
if s!=2{goto N
}
aS=ad
aT=aM
O:bC= *_i32(a,uint32(ac+aT<<2))
if bC!=0{goto P
}
x= -1
Q: *_i32(a,uint32(i)+12)=x
*_i32(a,uint32(i)+12)=x^ -1
o=x&aS
d:if o!=0{goto h
}
aU=0
bD=Fn17781(m,j,c,b,aU,aU,e)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto R
}
bF=Fn17776(m,j,c,n,0,e)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto S
}
bH=Fn17352(m,k,n,d,e)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{aV=231
goto T
}
bJ= *_i32(a,uint32(k)+4)
if bJ==0{goto h
}
bK=Fn17783(m,j,b,b,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto U
}
aV=238
T:f=aV
g=524291
h=c
b:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9127215,f,8687103)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aW=0
Fn17930(m,16,g,aW,aW)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
p=h
c:Fn17305(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17305(m,k)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aX=p
aY=0
V:if l1!=e{goto W
}
j:Fn17756(m,aX)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17305(m,n)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
return aY
U:bR= *_i32(a,uint32(l3))
Fn17305(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l2))
Fn17305(m,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(l3))=k
*_i32(a,uint32(l2))=b
aX=c
aY=1
goto V
p:f=176
g=q
h=0
goto b
q:f=181
g=q
h=c
goto b
r:an= *_i32(a,uint32(d)+8)
if 0<an{goto X
}
aD=E
Y:if F!=0{goto Z
}
aE=0
aa:l=aE
goto g
X:bj= *_i32(a,uint32(d))
H=bj
r=G
ao=E
ap=an
aq=E
ab:if r!=0{goto ac
}
I= -1
ad:ar=0
as=16
J= *_i32(a,uint32(H))
K=int32(uint32(J)>>(uint(as)%32))
if K!=0{goto ae
}
at=ar
af:au=0
if K!=0{goto ag
}
L=J
ah:N=int32(uint32(L)>>8)
if N!=0{goto ai
}
av=au
aj:if N!=0{goto ak
}
O=L
al:P=int32(uint32(O)>>4)
if P!=0{goto am
}
aw=0
an:if P!=0{goto ao
}
Q=O
ap:R=int32(uint32(Q)>>2)
if R!=0{goto aq
}
ax=0
ar:if R!=0{goto as
}
ay=Q
at:if r!=0{goto au
}
az=at|base.B2i32(J!=au)|av|aw|ax+base.B2i32(1<uint32(ay))
av:aA=(I^-1)&32+ao+az
aB=1
aC=ap-aB
if aC!=0{H=H+4
r=r-aB
ao=aA
ap=aC
aq=I
goto ab
}
aD=aA
goto Y
ac:I=aq
goto ad
ae:at=as
goto af
ag:L=K
goto ah
ai:av=8
goto aj
ak:O=N
goto al
am:aw=4
goto an
ao:Q=P
goto ap
aq:ax=2
goto ar
as:ay=R
goto at
au:az=ar
goto av
Z:aE=aD
goto aa
s:l=0
goto g
t:aH=aG
goto u
v:U=T
goto w
x:aI=8
goto y
z:W=V
goto A
B:aJ=4
goto C
D:Y=X
goto E
F:aK=2
goto G
H:aL=Z
goto I
J:if base.B2i32(l6!=1)==0{goto aw
}
bt=Fn17651(m,b,d,z,l4,l5,e)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aa=bt
goto i
aw:br=Fn18780(m,b,d,z,l4,l5,l7,l8,l9)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aa=br
goto i
K:f=214
g=158
h=c
goto b
L:t= -1
goto M
N:aN=1
aO=s-aN
u=ac+8
ae=0
aP=ad
ax:bA= *_i32(a,uint32(u-4))
if bA!=0{goto ay
}
v= -1
az: *_i32(a,uint32(i)+12)=v
aQ= -1
*_i32(a,uint32(i)+12)=v^aQ
bB= *_i32(a,uint32(u))
if bB!=0{goto aA
}
w=aQ
aB: *_i32(a,uint32(i)+12)=w
*_i32(a,uint32(i)+12)=w^ -1
af=w&(aP&v)
aR=ae+2
if aO&-2!=aR{u=u+8
ae=aR
aP=af
goto ax
}
if aO&aN==0{o=af
goto d
}
aS=af
aT=ae+3
goto O
ay:v=0
goto az
aA:w=0
goto aB
P:x=0
goto Q
R:f=221
g=q
h=c
goto b
S:f=226
g=q
h=c
goto b
W:Fn17285(m,e)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto j
goto j
}
func Fn18659(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,aQ,b,I,j,J,aR,K,L,g,aS,c,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,N,d,a7,a8,O,k int32
var P,a9,Q,R,l,S,n,T,ba,U,V,o,W,p,X,bb int32
var Y,Z,q,bc,bd,be,bf,bg,bh,aa,r,ab,bi,ac,ad,s int32
var bj,bk,bl,ae,t,af,bm,ag,ah,u,bn,bo,bp,ai,v,aj int32
var bq,ak,al,w,br,bs,am,x,an,bt,ao,ap,y,bu,bv,bw int32
var aq,z,ar,bx,as,at,f,by,bz,bA,bB,bC,au,A,av,bD int32
var aw,ax,B,bE,bF,bG,bH,bI,ay,C,az,bJ,aA,aB,D,bK int32
var bL,bM,bN,bO,aC,E,aD,bP,aE,aF,F,bQ,bR,bS,bT,bU int32
var aG,G,aH,bV,aI,aJ,h,bW,aK,H,aL,bX,aM,aN,i,bY int32
var bZ,aO,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,aP int32
e=0
aQ=m.G0
b=aQ-32
m.G0=b
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=e
if l1==e{goto d
}
I= *_i32(a,uint32(l1))
if I==0{goto d
}
j=l1
J=I
r:aR=Fn37990(m,8687675,J)
a=m.M
if aR==0{goto s
}
K=j+20
L= *_i32(a,uint32(K))
if L!=0{j=K
J=L
goto r
}
d:g=0
t:if g!=0{goto u
}
v:if l1==0{goto e
}
O= *_i32(a,uint32(l1))
if O==0{goto e
}
k=l1
P=O
w:a9=Fn37990(m,8696614,P)
a=m.M
if a9==0{goto x
}
Q=k+20
R= *_i32(a,uint32(Q))
if R!=0{k=Q
P=R
goto w
}
e:l=0
y:if l1==0{goto f
}
S= *_i32(a,uint32(l1))
if S==0{goto f
}
n=l1
T=S
z:ba=Fn37990(m,8863197,T)
a=m.M
if ba==0{goto A
}
U=n+20
V= *_i32(a,uint32(U))
if V!=0{n=U
T=V
goto z
}
f:o=0
B:if l1==0{goto g
}
W= *_i32(a,uint32(l1))
if W==0{goto g
}
p=l1
X=W
C:bb=Fn37990(m,8686703,X)
a=m.M
if bb==0{goto D
}
Y=p+20
Z= *_i32(a,uint32(Y))
if Z!=0{p=Y
X=Z
goto C
}
g:q=0
E:if l!=0{goto F
}
G:if q!=0{goto H
}
I:if o!=0{goto J
}
K:if l1==0{goto h
}
aa= *_i32(a,uint32(l1))
if aa==0{goto h
}
r=l1
ab=aa
L:bi=Fn37990(m,8428385,ab)
a=m.M
if bi==0{goto M
}
ac=r+20
ad= *_i32(a,uint32(ac))
if ad!=0{r=ac
ab=ad
goto L
}
h:s=0
N:if s!=0{goto O
}
P:if l1==0{goto i
}
ae= *_i32(a,uint32(l1))
if ae==0{goto i
}
t=l1
af=ae
Q:bm=Fn37990(m,8657123,af)
a=m.M
if bm==0{goto R
}
ag=t+20
ah= *_i32(a,uint32(ag))
if ah!=0{t=ag
af=ah
goto Q
}
i:u=0
S:if u!=0{goto T
}
U:if l1==0{goto j
}
ai= *_i32(a,uint32(l1))
if ai==0{goto j
}
v=l1
aj=ai
V:bq=Fn37990(m,8813595,aj)
a=m.M
if bq==0{goto W
}
ak=v+20
al= *_i32(a,uint32(ak))
if al!=0{v=ak
aj=al
goto V
}
j:w=0
X:if w!=0{goto Y
}
Z:if l1==0{goto k
}
am= *_i32(a,uint32(l1))
if am==0{goto k
}
x=l1
an=am
aa:bt=Fn37990(m,8428378,an)
a=m.M
if bt==0{goto ab
}
ao=x+20
ap= *_i32(a,uint32(ao))
if ap!=0{x=ao
an=ap
goto aa
}
k:y=0
ac:if y!=0{goto ad
}
ae:if l1==0{goto l
}
aq= *_i32(a,uint32(l1))
if aq==0{goto l
}
z=l1
ar=aq
af:bx=Fn37990(m,9072615,ar)
a=m.M
if bx==0{goto ag
}
as=z+20
at= *_i32(a,uint32(as))
if at!=0{z=as
ar=at
goto af
}
l:f=0
ah:if f!=0{goto ai
}
aj:if l1==0{goto m
}
au= *_i32(a,uint32(l1))
if au==0{goto m
}
A=l1
av=au
ak:bD=Fn37990(m,8685585,av)
a=m.M
if bD==0{goto al
}
aw=A+20
ax= *_i32(a,uint32(aw))
if ax!=0{A=aw
av=ax
goto ak
}
m:B=0
am:if B!=0{goto an
}
ao:if l1==0{goto n
}
ay= *_i32(a,uint32(l1))
if ay==0{goto n
}
C=l1
az=ay
ap:bJ=Fn37990(m,8863079,az)
a=m.M
if bJ==0{goto aq
}
aA=C+20
aB= *_i32(a,uint32(aA))
if aB!=0{C=aA
az=aB
goto ap
}
n:D=0
ar:if D!=0{goto as
}
at:if l1==0{goto o
}
aC= *_i32(a,uint32(l1))
if aC==0{goto o
}
E=l1
aD=aC
au:bP=Fn37990(m,8420933,aD)
a=m.M
if bP==0{goto av
}
aE=E+20
aF= *_i32(a,uint32(aE))
if aF!=0{E=aE
aD=aF
goto au
}
o:F=0
aw:if F!=0{goto ax
}
ay:if l1==0{goto p
}
aG= *_i32(a,uint32(l1))
if aG==0{goto p
}
G=l1
aH=aG
az:bV=Fn37990(m,8464842,aH)
a=m.M
if bV==0{goto aA
}
aI=G+20
aJ= *_i32(a,uint32(aI))
if aJ!=0{G=aI
aH=aJ
goto az
}
p:h=0
aB:if h!=0{goto aC
}
aD:b1= *_i32(a,uint32(b)+28)
b2= *_i32(a,uint32(b)+24)
b3= *_i32(a,uint32(b)+20)
Fn18669(m,l0,b1,b2,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+16)
Fn18671(m,l0,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aP=1
aE:m.G0=b+32
return aP
b:b7= *_i32(a,uint32(b)+16)
Fn17307(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(b)+28)
Fn17307(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(b)+24)
Fn17307(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+20)
Fn17307(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aP=0
goto aE
s:g=j
goto t
u:aS= *_i32(a,uint32(g)+4)
if aS!=4{goto b
}
c= *_i32(a,uint32(g)+8)
if c==0{goto b
}
aT=Fn18852(m,9368489,c)
a=m.M
if aT==0{goto aF
}
aU=Fn18852(m,9406403,c)
a=m.M
if aU==0{goto aG
}
aV=Fn18852(m,9375011,c)
a=m.M
if aV==0{goto aH
}
aW=Fn18852(m,9393785,c)
a=m.M
if aW==0{goto aI
}
aX=Fn18852(m,9405887,c)
a=m.M
if aX==0{goto aJ
}
aY=Fn18852(m,9381638,c)
a=m.M
if aY==0{goto aK
}
aZ=Fn18852(m,9368499,c)
a=m.M
if aZ==0{goto aL
}
a0=Fn18852(m,9406413,c)
a=m.M
if a0==0{goto aM
}
a1=Fn18852(m,9375021,c)
a=m.M
if a1==0{goto aN
}
a2=Fn18852(m,9393795,c)
a=m.M
if a2==0{goto aO
}
a3=Fn18852(m,9405897,c)
a=m.M
if a3==0{goto aP
}
a4=Fn18852(m,9429152,c)
a=m.M
if a4==0{goto aQ
}
a5=Fn18852(m,9394306,c)
a=m.M
if a5==0{goto aR
}
a6=Fn18852(m,9376529,c)
a=m.M
if a6!=0{goto aS
}
N=24243724
aT:d=N
c:if d==0{goto b
}
a7=Fn18662(m,l0,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto b
}
goto v
aF:d=24243360
goto c
aG:d=24243388
goto c
aH:d=24243416
goto c
aI:d=24243444
goto c
aJ:d=24243472
goto c
aK:d=24243500
goto c
aL:d=24243528
goto c
aM:d=24243556
goto c
aN:d=24243584
goto c
aO:d=24243612
goto c
aP:d=24243640
goto c
aQ:d=24243668
goto c
aR:d=24243696
goto c
aS:N=0
goto aT
a:return 0
x:l=k
goto y
A:o=n
goto B
D:q=p
goto E
F:bc=Fn18909(m,l,b+28)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto b
}
goto G
H:be=Fn18909(m,q,b+24)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto b
}
goto I
J:bg=Fn18909(m,o,b+20)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto b
}
goto K
M:s=r
goto N
O:bj=Fn18895(m,s,b+12)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto b
}
bl= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+32)=bl
goto P
R:u=t
goto S
T:bn=Fn18895(m,u,b+12)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto b
}
bp= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=bp
goto U
W:w=v
goto X
Y:br=Fn18909(m,w,b+16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{goto b
}
goto Z
ab:y=x
goto ac
ad:bu=Fn18895(m,y,b+12)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto b
}
bw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+36)=bw
goto ae
ag:f=z
goto ah
ai:by= *_i32(a,uint32(f)+4)
if by!=5{goto b
}
bz= *_i32(a,uint32(f)+8)
bA= *_i32(a,uint32(f)+12)
bB=Fn18672(m,l0,bz,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{goto b
}
goto aj
al:B=A
goto am
an:bE=Fn18895(m,B,b+12)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto b
}
bG= *_i32(a,uint32(b)+12)
if bG!=0{goto aU
}
bI= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bI& -2
aV:goto ao
aU:bH= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bH|1
goto aV
aq:D=C
goto ar
as:bK=Fn18895(m,D,b+12)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{goto b
}
bM= *_i32(a,uint32(b)+12)
if bM!=0{goto aW
}
bO= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bO& -3
aX:goto at
aW:bN= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bN|2
goto aX
av:F=E
goto aw
ax:bQ=Fn18895(m,F,b+12)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto b
}
bS= *_i32(a,uint32(b)+12)
if bS!=0{goto aY
}
bU= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bU& -5
aZ:goto ay
aY:bT= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bT|4
goto aZ
aA:h=G
goto aB
aC:bW= *_i32(a,uint32(h)+4)
if bW!=4{goto b
}
if l1==0{goto q
}
aK= *_i32(a,uint32(l1))
if aK==0{goto q
}
H=l1
aL=aK
a0:bX=Fn37990(m,8594220,aL)
a=m.M
if bX==0{goto a1
}
aM=H+20
aN= *_i32(a,uint32(aM))
if aN!=0{H=aM
aL=aN
goto a0
}
q:i=0
a2:if i!=0{goto a3
}
aO=0
a4:b0= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+48)=aO
*_i32(a,uint32(l0)+44)=b0
goto aD
a1:i=H
goto a2
a3:bY= *_i32(a,uint32(i)+4)
if bY!=4{goto b
}
bZ= *_i32(a,uint32(i)+8)
aO=bZ
goto a4
}
func Fn19428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,aN,b,aO,c,aP,e,aQ,f,aR,d,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,g,ba,bb int32
var Z,bc,bd,be,j,bf,bg,bh,bi,bj,k,h,q,r,bk,aa int32
var bl,s,l,ab,ac,ad,t,ae,af,u,v,ag,ah,w,x,ai int32
var y,z,aj,A,B,ak,al,am,an,ao,ap,aq,ar,bm,C,as int32
var at,D,au,E,F,av,G,H,aw,I,J,ax,ay,K,az,L int32
var bn,aA,bo,bp,bq,br,aB,N,bs,O,bt,bu,bv,bw,bx,aC int32
var P,by,Q,bz,bA,bB,bC,bD,bE,bF,n,bG,bH,bI,bJ,bK int32
var bL,bM,aD,bN,R,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,aE,b0,b1,b2,b3,b4,aF,b5,aG,S,b6,o,aH,p,T int32
var U,aI,aJ,b7,b8,V,W,X,aK,b9,ca,Y,cb,cc,aL,aM int32
i=0
Fn17286(m,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b=Fn17288(m,l3)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=Fn17288(m,l3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
e=Fn17288(m,l3)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f=Fn17288(m,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=Fn17288(m,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if d==0{goto b
}
aT= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aT|4
aU= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=aU|4
aV= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=aV|4
aW= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=aW|4
aX= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=aX|4
aY= *_i32(a,uint32(l0)+32)
aZ= *_i32(a,uint32(l0)+28)
a0=Fn17351(m,b,aZ,24142280)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{g=i
goto c
}
a2=Fn17351(m,c,aY,24142280)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{g=i
goto c
}
a4=Fn17381(m,f,b,c,l3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{g=i
goto c
}
a6=Fn17365(m,d,b,c,l3)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{g=i
goto c
}
a8=Fn17297(m,e,0,f,d,l3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g=base.B2i32(a8!=0)
c:if g==0{goto b
}
if l2!=0{goto i
}
j:aB= *_i32(a,uint32(l0)+36)
if aB==0{goto k
}
O=aB
l:bt= *_i32(a,uint32(O)+16)
*_i32(a,uint32(O)+16)=bt|4
bu= *_i32(a,uint32(l0)+36)
bv= *_i32(a,uint32(l0)+24)
bw=Fn17297(m,0,bu,bv,b,l3)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{goto b
}
aC= *_i32(a,uint32(l0)+40)
if aC==0{goto m
}
Q=aC
n:bz= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(Q)+16)=bz|4
bA= *_i32(a,uint32(l0)+40)
bB= *_i32(a,uint32(l0)+24)
bC=Fn17297(m,0,bA,bB,c,l3)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto b
}
bE= *_i32(a,uint32(l0)+44)
Fn17307(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
n=Fn17309(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0)+44)=n
if n==0{goto b
}
bH= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=bH|4
bI= *_i32(a,uint32(l0)+44)
bJ= *_i32(a,uint32(l0)+32)
bK= *_i32(a,uint32(l0)+28)
bL=Fn17364(m,bI,bJ,bK,l3)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{R= -1
goto d
}
aD=1
bN= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=bN+aD
aE=aD
o:Fn17314(m,b)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17314(m,c)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17314(m,e)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17314(m,f)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17314(m,d)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if l3!=0{goto p
}
e:return aE
a:return 0
d:bO= *_i32(a,uint32(l0)+20)
Fn17307(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
bQ= *_i32(a,uint32(l0)+24)
Fn17307(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
bS= *_i32(a,uint32(l0)+16)
Fn17307(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
bU= *_i32(a,uint32(l0)+44)
Fn17307(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
bW= *_i32(a,uint32(l0)+40)
Fn17307(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
bY= *_i32(a,uint32(l0)+36)
Fn17307(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
aE=R
goto o
b:R= -1
goto d
i:ba= *_i32(a,uint32(l0)+20)
Fn17307(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Z=Fn17311(m,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l0)+20)=Z
if Z==0{goto b
}
bd= *_i32(a,uint32(l0)+24)
Fn17305(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j=Fn17309(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l0)+24)=j
if j==0{goto b
}
bg= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=bg|4
bh= *_i32(a,uint32(l0)+24)
bi=Fn17364(m,bh,l2,e,l3)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto b
}
k=0
h= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(h)+4)
r=q-1
bk=int32(*_u8(a,uint32(h)+16))
if bk&4!=0{goto q
}
if q==0{goto r
}
bm= *_i32(a,uint32(h))
C= *_i32(a,uint32(bm+r<<2))
as=0
at=16
D=int32(uint32(C)>>(uint(at)%32))
if D!=0{goto s
}
au=as
t:if D!=0{goto u
}
E=C
v:F=int32(uint32(E)>>8)
if F!=0{goto w
}
av=0
x:if F!=0{goto y
}
G=E
z:H=int32(uint32(G)>>4)
if H!=0{goto A
}
aw=0
B:if H!=0{goto C
}
I=G
D:J=int32(uint32(I)>>2)
if J!=0{goto E
}
ax=0
F:if J!=0{goto G
}
ay=I
H:K=r<<5|base.B2i32(C!=as)|au|av|aw|ax+base.B2i32(1<uint32(ay))
f:if K<=l1>>1{R=k
goto d
}
az= *_i32(a,uint32(l0)+16)
if az==0{goto I
}
aA=az
J:bo= *_i32(a,uint32(l0)+28)
bp= *_i32(a,uint32(l0)+32)
bq=Fn17381(m,aA,bo,bp,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto b
}
goto j
q:aa= *_i32(a,uint32(h)+8)
if 0<aa{goto K
}
aq=k
L:if q!=0{goto M
}
ar=0
N:K=ar
goto f
K:bl= *_i32(a,uint32(h))
s=bl
l=r
ab=k
ac=aa
ad=k
O:if l!=0{goto P
}
t= -1
Q:ae=0
af=16
u= *_i32(a,uint32(s))
v=int32(uint32(u)>>(uint(af)%32))
if v!=0{goto R
}
ag=ae
S:ah=0
if v!=0{goto T
}
w=u
U:x=int32(uint32(w)>>8)
if x!=0{goto V
}
ai=ah
W:if x!=0{goto X
}
y=w
Y:z=int32(uint32(y)>>4)
if z!=0{goto Z
}
aj=0
aa:if z!=0{goto ab
}
A=y
ac:B=int32(uint32(A)>>2)
if B!=0{goto ad
}
ak=0
ae:if B!=0{goto af
}
al=A
ag:if l!=0{goto ah
}
am=ag|base.B2i32(u!=ah)|ai|aj|ak+base.B2i32(1<uint32(al))
ai:an=(t^-1)&32+ab+am
ao=1
ap=ac-ao
if ap!=0{s=s+4
l=l-ao
ab=an
ac=ap
ad=t
goto O
}
aq=an
goto L
P:t=ad
goto Q
R:ag=af
goto S
T:w=v
goto U
V:ai=8
goto W
X:y=x
goto Y
Z:aj=4
goto aa
ab:A=z
goto ac
ad:ak=2
goto ae
af:al=B
goto ag
ah:am=ae
goto ai
M:ar=aq
goto N
r:K=0
goto f
s:au=at
goto t
u:E=D
goto v
w:av=8
goto x
y:G=F
goto z
A:aw=4
goto B
C:I=H
goto D
E:ax=2
goto F
G:ay=J
goto H
I:L=Fn17308(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+16)=L
if L==0{goto b
}
aA=L
goto J
k:N=Fn17309(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+36)=N
if N==0{goto b
}
O=N
goto l
m:P=Fn17309(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+40)=P
if P==0{goto b
}
Q=P
goto n
p:aF= *_i32(a,uint32(l3)+36)
if aF!=0{goto aj
}
b5= *_i32(a,uint32(l3)+24)
aG=b5-1
*_i32(a,uint32(l3)+24)=aG
S= *_i32(a,uint32(l3)+32)
b6= *_i32(a,uint32(l3)+20)
o= *_i32(a,uint32(b6+aG<<2))
if uint32(S)<=uint32(o){goto g
}
aH= *_i32(a,uint32(l3)+12)
p=S-o
*_i32(a,uint32(l3)+12)=aH-p
T=1
U=(aH-T)&15
if p&T==0{V=p
W=U
goto h
}
aI=1
aJ=p-aI
if U!=0{V=aJ
W=U-aI
goto h
}
b7= *_i32(a,uint32(l3)+4)
b8= *_i32(a,uint32(b7)+320)
*_i32(a,uint32(l3)+4)=b8
V=aJ
W=15
h:if S==o+T{goto g
}
X=W
aK=V
ak:if X==0{goto al
}
Y=X-1
am:if Y!=0{goto an
}
cb= *_i32(a,uint32(l3)+4)
cc= *_i32(a,uint32(cb)+320)
*_i32(a,uint32(l3)+4)=cc
aL=15
ao:aM=aK-2
if aM!=0{X=aL
aK=aM
goto ak
}
g: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=o
goto e
aj: *_i32(a,uint32(l3)+36)=aF-1
goto e
al:b9= *_i32(a,uint32(l3)+4)
ca= *_i32(a,uint32(b9)+320)
*_i32(a,uint32(l3)+4)=ca
Y=15
goto am
an:aL=Y-1
goto ao
}
func Fn19479(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,n,h,i,o,g,p,q,f,r,s,t,u,v,d,w int32
var b,x,y,z,A,B,C,c,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,j,k,ae,af,ag,ah,l,ai,aj,ak int32
e=0
if l1==e{goto h
}
n= *_i32(a,uint32(l1)+40)
h=n
i:i=Fn18764(m,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
g= *_i32(a,uint32(l0))
if i==0{goto j
}
f=i
k:if g==0{d=e
goto d
}
r=int32(*_u8(a,uint32(g)))
if r==0{d=e
goto d
}
if f==0{d=e
goto d
}
s= *_i32(a,uint32(f)+8)
t= *_i32(a,uint32(s))
if base.B2i32(t==1)==0{d=e
goto d
}
u=Fn18767(m,f,0,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
d:if d==0{goto f
}
w= *_i32(a,uint32(l0)+8)
b=Fn18827(m,104,9129079,50)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b!=0{goto l
}
m:Fn18829(m,b,9129079,55)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f:aj=int32(*_u8(a,uint32(l2)+20))
ak=aj|1
*_u8(a,uint32(l2)+20)=uint8(ak)
return 0
h:h=0
goto i
a:return 0
j:p=Fn18764(m,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=p
goto k
n: *_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+44)=l1
B= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+52)=B
C= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+56)=C
c=w
c:D= *_i32(a,uint32(c))
switch D{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10:goto y
default:}
b:c=c+8
goto c
l: *_i32(a,uint32(b)+60)=1
y=Fn18966(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto n
}
goto m
o:Z= *_i32(a,uint32(b)+64)
if Z==0{goto z
}
A:ab= *_i32(a,uint32(b)+80)
if ab==0{goto e
}
ac= *_i32(a,uint32(b)+84)
if ac==0{goto e
}
ad= *_i32(a,uint32(b)+88)
if ad==0{goto e
}
return b
y:X= *_i32(a,uint32(b)+100)
if X!=0{goto b
}
Y= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+100)=Y
goto b
x:V= *_i32(a,uint32(b)+96)
if V!=0{goto b
}
W= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+96)=W
c=c+8
goto c
w:T= *_i32(a,uint32(b)+92)
if T!=0{goto b
}
U= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+92)=U
c=c+8
goto c
v:R= *_i32(a,uint32(b)+88)
if R!=0{goto b
}
S= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+88)=S
c=c+8
goto c
u:P= *_i32(a,uint32(b)+84)
if P!=0{goto b
}
Q= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+84)=Q
c=c+8
goto c
t:N= *_i32(a,uint32(b)+80)
if N!=0{goto b
}
O= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+80)=O
c=c+8
goto c
s:K= *_i32(a,uint32(b)+76)
if K!=0{goto b
}
L= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+76)=L
c=c+8
goto c
r:I= *_i32(a,uint32(b)+72)
if I!=0{goto b
}
J= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+72)=J
c=c+8
goto c
q:G= *_i32(a,uint32(b)+68)
if G!=0{goto b
}
H= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+68)=H
c=c+8
goto c
p:E= *_i32(a,uint32(b)+64)
if E!=0{goto b
}
F= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+64)=F
c=c+8
goto c
e:if l1!=0{goto B
}
g:Fn18829(m,b,9129079,39)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9129079,241,8775542)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
l=0
Fn17930(m,44,116,l,l)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto f
z:aa= *_i32(a,uint32(b)+68)
if aa==0{goto e
}
goto A
B:j= *_i32(a,uint32(b)+60)
k=1
*_i32(a,uint32(b)+60)=j-k
if k<j{goto C
}
Fn18963(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto g
goto g
}
func Fn19745(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,d,q,r,s,f,t,u,e,h,i,v,w,x,y int32
var z,A,j,B,C,D,E,k,F,G,H,I,l,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,n,ao,ap,g,aq int32
var ar,as,at,au,av,aw,ax,ay,o,az,aA,aB,aC,c int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=x,z,D,H,L,O,Q,S,U,X,Z,ac,ae,ah,aj,am
_,_,_,_=ar,au,ax,aB
p=m.G0
b=p-96
m.G0=b
d=1
q= *_i32(a,uint32(l1))
switch q{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
default:c=d
}
b:m.G0=b+96
return c
l:o= *_i32(a,uint32(e)+4)
az= *_i32(a,uint32(o))
aA= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+68)=aA
*_i32(a,uint32(b)+64)=az
aB=Fn17237(m,l0,8604687,b- -64)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=d
goto b
k:au=Fn17237(m,l0,9362272,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l1)+4)
ax=Fn17011(m,l0,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=d
goto b
j:n= *_i32(a,uint32(l1)+4)
ao= *_i32(a,uint32(n)+8)
ap= *_i32(a,uint32(n))
g=Fn19801(m,ao,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if g==0{goto m
}
*_i32(a,uint32(b)+80)=g
ar=Fn17237(m,l0,8608396,b+80)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn18829(m,g,9126157,290)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=d
goto b
g:aj=Fn17237(m,l0,9361849,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1)+4)
am=Fn17025(m,l0,al,0,8520479)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=d
goto b
i:ae=Fn17237(m,l0,9362230,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1)+4)
ah=Fn19520(m,l0,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=d
goto b
e:Z=Fn17237(m,l0,9362143,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1)+4)
ac=Fn19520(m,l0,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=d
goto b
d:U=Fn17237(m,l0,9361419,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l1)+4)
X=Fn19520(m,l0,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=d
goto b
h:S=Fn17237(m,l0,9342715,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=d
goto b
f:Q=Fn17237(m,l0,9342742,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=d
goto b
c:r= *_i32(a,uint32(l1)+4)
s= *_i32(a,uint32(r))
f=Fn19065(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(u)+4)
h= *_i32(a,uint32(e))
if f==1210{goto n
}
if h==12{goto o
}
p:z=Fn17237(m,l0,9342691,0)
a=m.M
A=m.ExcPending
if A==0{c=d
goto b
}
a:return 0
o:switch f-1208{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
default:}
if f==649{goto l
}
s:O=Fn17237(m,l0,9342691,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=d
goto b
n:if h!=22{goto p
}
i= *_i32(a,uint32(e)+4)
v= *_i32(a,uint32(i))
w= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b))=v
x=Fn17237(m,l0,8604664,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=d
goto b
t:l= *_i32(a,uint32(e)+4)
J= *_i32(a,uint32(l))
K= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+52)=K
*_i32(a,uint32(b)+48)=J
L=Fn17237(m,l0,8604640,b+48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=d
goto b
r:k= *_i32(a,uint32(e)+4)
F= *_i32(a,uint32(k))
G= *_i32(a,uint32(k)+8)
*_i32(a,uint32(b)+36)=G
*_i32(a,uint32(b)+32)=F
H=Fn17237(m,l0,8604616,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=d
goto b
q:j= *_i32(a,uint32(e)+4)
B= *_i32(a,uint32(j))
C= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+20)=C
*_i32(a,uint32(b)+16)=B
D=Fn17237(m,l0,8604585,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=d
goto b
m:c=0
goto b
}
func Fn20175(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,F int32
var u,G,j,H,k,I,J,K,L,l,v,N,b,w,O,P int64
var Q,R,S,T,U,c,h,p,d,e,x,q,f,g,y,i int64
var z,n,A,B,r,C,o,D,s,E int64
base.MemoryFill(m,l0,int32(0),int32(432))
*_i32(a,uint32(l0)+376)=l1
*_i32(a,uint32(l0)+372)=l2
t=l0+80
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,t,t,l1)
a=m.M
F=m.ExcPending
if F!=0{return
}
*_i32(a,uint32(l0)+360)=12463
*_i32(a,uint32(l0)+352)=12464
u=int64(*_u8(a,uint32(l0)+95))
G=int64(*_u8(a,uint32(l0)+93))
j=16
H=int64(*_u8(a,uint32(l0)+92))
k=24
I=int64(*_u8(a,uint32(l0)+91))
J=int64(*_u8(a,uint32(l0)+89))
K=int64(*_u8(a,uint32(l0)+88))
L=int64(*_u8(a,uint32(l0)+90))
l=8
v=32
N=int64(*_u8(a,uint32(l0)+94))
b=u|(G<<(uint(j)%64)|H<<(uint(k)%64)|(I|(J<<(uint(j)%64)|K<<(uint(k)%64)|L<<(uint(l)%64)))<<(uint(v)%64)|N<<(uint(l)%64))
*_i64(a,uint32(l0)+88)=b
w=int64(*_u8(a,uint32(l0)+87))
O=int64(*_u8(a,uint32(l0)+85))
P=int64(*_u8(a,uint32(l0)+84))
Q=int64(*_u8(a,uint32(l0)+83))
R=int64(*_u8(a,uint32(l0)+81))
S=int64(*_u8(a,uint32(l0)+80))
T=int64(*_u8(a,uint32(l0)+82))
U=int64(*_u8(a,uint32(l0)+86))
c=w|(O<<(uint(j)%64)|P<<(uint(k)%64)|(Q|(R<<(uint(j)%64)|S<<(uint(k)%64)|T<<(uint(l)%64)))<<(uint(v)%64)|U<<(uint(l)%64))
*_i64(a,uint32(l0)+80)=c
*_i32(a,uint32(l0)+356)=12465
h=0
*_i64(a,uint32(l0)+104)=h
*_i64(a,uint32(l0)+96)=h
*_i64(a,uint32(l0)+232)=b
*_i64(a,uint32(l0)+224)=c
p=63
d=1
e=w<<(uint(p)%64)|int64(uint64(b)>>(uint(d)%64))
*_i64(a,uint32(l0)+168)=e
x=int64(uint64(c)>>(uint(d)%64))
q= -2233785415175766016
f=x^(h-u&d)&q
*_i64(a,uint32(l0)+160)=f
g=x<<(uint(p)%64)|int64(uint64(e)>>(uint(d)%64))
*_i64(a,uint32(l0)+136)=g
y=int64(uint64(f)>>(uint(d)%64))
i=y^(h-e&d)&q
*_i64(a,uint32(l0)+128)=i
z=e^g
*_i64(a,uint32(l0)+328)=z^b
*_i64(a,uint32(l0)+296)=b^e
*_i64(a,uint32(l0)+288)=c^f
*_i64(a,uint32(l0)+264)=b^g
*_i64(a,uint32(l0)+256)=c^i
n=y<<(uint(p)%64)|int64(uint64(g)>>(uint(d)%64))
*_i64(a,uint32(l0)+248)=n^b
*_i64(a,uint32(l0)+200)=z
A=f^i
*_i64(a,uint32(l0)+192)=A
B=e^n
*_i64(a,uint32(l0)+184)=B
r=g^n
*_i64(a,uint32(l0)+152)=r
*_i64(a,uint32(l0)+120)=n
*_i64(a,uint32(l0)+320)=c^A
*_i64(a,uint32(l0)+312)=b^B
*_i64(a,uint32(l0)+280)=b^r
C=e^r
*_i64(a,uint32(l0)+216)=C
o=(h-g&d)&q^int64(uint64(i)>>(uint(d)%64))
*_i64(a,uint32(l0)+112)=o
*_i64(a,uint32(l0)+344)=b^C
*_i64(a,uint32(l0)+240)=o^c
D=o^f
*_i64(a,uint32(l0)+176)=D
s=o^i
*_i64(a,uint32(l0)+144)=s
*_i64(a,uint32(l0)+304)=c^D
*_i64(a,uint32(l0)+272)=s^c
E=s^f
*_i64(a,uint32(l0)+208)=E
*_i64(a,uint32(l0)+336)=E^c
return
}
func Fn20556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,C,D,E,f,F,l,G,H,n,I,e,J,K,L,N int32
var O,P,Q,R,S,T,U,o,i,j,p,q,V,W,X,Y int32
var Z,aa,r,ab,s,g,t,h,ac,ad,ae,af,ag,ah,u,ai int32
var v,aj,w,ak,al,am,an,ao,x,k,y,ap,aq,ar,as,at int32
var au,av,z,aw,ax,ay,az,aA,aB,aC,A,b,c,B,aD int32
var aE,aF int64
d=0
C=m.G0
D=m.G4
if C-D<65536{goto d
}
E=m.G0
m.G0=E-32
f=int32(*_u8(a,uint32(l0)))
if f&2!=0{goto e
}
B=d
f:aD=m.G0
m.G0=aD+32
return B
d:base.Wasm_trap_unreachable()
for{}
e:F= *_i32(a,uint32(l0)+16)
if F!= -1{goto g
}
g= *_i32(a,uint32(l0)+108)
if l3!=0{goto h
}
t=l1
i:if t!=0{b=1
c=d
goto a
}
h=0
if f&4==h{b=h
c=d
goto a
}
if l1==0{goto j
}
if f&16==0{goto k
}
k=f
l:if k&1!=0{goto m
}
if k&8==0{goto n
}
ax= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(g)+16)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,l1,l4,l0+40,ax)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az==0{goto c
}
aB=int32(*_u8(a,uint32(l0)))
aC=aB&227
*_u8(a,uint32(l0))=uint8(aC)
o:b=1
c=l4
a: *_i32(a,uint32(l2))=c
B=b
goto f
c:A=0
b=A
c=A
goto a
g:if l1!=l3{b=d
c=d
goto a
}
if l3==0{b=d
c=d
goto a
}
l= *_i32(a,uint32(l0)+8)
if uint32(l4)<uint32(l+8){b=d
c=d
goto a
}
G=int32(*_u8(a,uint32(l0)))
if G&1!=0{goto p
}
n=l
q:aF= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+28)=aF
I= *_i32(a,uint32(l0)+4)
e=l4-n-8
J= *_i32(a,uint32(l0)+108)
K= *_i32(a,uint32(J)+4)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l0+24,15-I,e)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{goto c
}
O=int32(*_u8(a,uint32(l0)))
P=O|16
*_u8(a,uint32(l0))=uint8(P)
Q= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+108)
S= *_i32(a,uint32(R)+8)
T=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,l0,l0+40,Q)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{goto c
}
o=8
i=l1+o
j=l3+o
p= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+108)
V=int32(*_u8(a,uint32(l0)))
if V&1!=0{goto r
}
aa= *_i32(a,uint32(q)+16)
r=m.T0[aa].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,j,i,e,j+e,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if r!=0{goto s
}
s=0
t:b=base.B2i32(r!=0)
c=s
goto a
p:aE= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1))=aE
H= *_i32(a,uint32(l0)+8)
n=H
goto q
b:return 0
r:W= *_i32(a,uint32(q)+12)
X=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,j,i,e,i+e,p)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{goto c
}
Z= *_i32(a,uint32(l0)+8)
b=1
c=e+Z+8
goto a
s:s=e
goto t
h:t=0
goto i
j:if l3==0{goto u
}
if f&16!=0{goto v
}
u=l4
w:if u!=0{b=h
c=d
goto a
}
ai= *_i32(a,uint32(g)+8)
v=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,l0,l3,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if v!=0{goto x
}
w=0
y:b=base.B2i32(v!=0)
c=w
goto a
u:ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(g)+4)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l0+24,15-ac,l4)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{goto c
}
ag=int32(*_u8(a,uint32(l0)))
ah=ag|16
*_u8(a,uint32(l0))=uint8(ah)
b=1
c=l4
goto a
v:u=0
goto w
x:w=l4
goto y
k:ak= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(g)+4)
am=m.T0[al].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l0+24,15-ak,l4)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am==0{goto c
}
ao=int32(*_u8(a,uint32(l0)))
x=ao|16
*_u8(a,uint32(l0))=uint8(x)
k=x
goto l
m:y=0
ap= *_i32(a,uint32(g)+12)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l3,l1,l4,y,y)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq==0{b=h
c=d
goto a
}
as=int32(*_u8(a,uint32(l0)))
at=as|8
*_u8(a,uint32(l0))=uint8(at)
goto o
n:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
Fn17929(m,9126856,434,8802155)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
z=0
Fn17930(m,57,119,z,z)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
b=h
c=d
goto a
}
func Fn21560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,P,b,C,d,j,k,p,l,n,o,q,r,s,Q,R int32
var S,T,U,x,V,W,X,t,e,u,v,w,g,h,i,D int32
var E,F,Y,A,G,Z,aa,ab,ac,H,ad,ae,I,af,ag,ah int32
var ai,aj,ak,y,J,al,am,z,an,K,L,ao,ap,N,aq,O int32
var ar,B,as,at,au,f int32
c=0
P=m.G0
b=P-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
if l0==c{f=c
goto b
}
if l1==0{goto f
}
C= *_i32(a,uint32(l1))
if C==0{goto f
}
d=l1
j=C
k=c
p=c
l=c
n=c
o=c
q=c
r=c
s=c
h:Q=int32(*_u8(a,uint32(j)))
switch Q-100{case 0:goto i
case 1:goto j
default:t=k
e=p
u=l
v=n
w=o
g=q
h=r
i=s
case 10:goto k
case 12:goto l
}
c:D=d+20
E= *_i32(a,uint32(D))
if E!=0{d=D
j=E
k=t
p=e
l=u
n=v
o=w
q=g
r=h
s=i
goto h
}
F= *_i32(a,uint32(l0)+144)
if F==0{goto m
}
Y= *_i32(a,uint32(F)+4)
A=Y
n:if g!=0{goto o
}
p:if h!=0{goto q
}
r:if e==0{goto g
}
y=0
J=l0+4
al=Fn20070(m,J,e,i,A)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{f=y
goto b
}
z= *_i32(a,uint32(J))
if z!=0{goto s
}
t:B=0
as=Fn20073(m,l0,B,B,e,i,9324027,B,A)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{f=y
goto b
}
g:f=1
b:m.G0=b+16
return f
f:au= *_i32(a,uint32(l0)+144)
if au!=0{}
u:goto g
d:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9112003,x,8673455)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=j
Fn17930(m,57,252,9040380,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=0
goto b
v:if l==0{t=k
e=p
u=d
v=n
w=o
g=q
h=r
i=d
goto c
}
x=136
goto d
e:t=k
e=p
u=l
v=n
w=o
g=q
h=r
i=s
goto c
l:U=Fn37990(m,8594314,j+1)
a=m.M
if U==0{goto v
}
goto e
k:T=Fn37990(m,8988424,j+1)
a=m.M
if T!=0{goto e
}
if n==0{t=k
e=p
u=l
v=d
w=o
g=q
h=d
i=s
goto c
}
x=125
goto d
j:S=Fn37990(m,8405912,j+1)
a=m.M
if S!=0{goto e
}
if o==0{t=k
e=p
u=l
v=n
w=d
g=d
h=r
i=s
goto c
}
x=114
goto d
i:R=Fn37990(m,8464904,j+1)
a=m.M
if R!=0{goto e
}
if k==0{t=d
e=d
u=l
v=n
w=o
g=q
h=r
i=s
goto c
}
x=103
goto d
a:return 0
m:A=0
goto n
o:G=0
Z=Fn18914(m,g,b+12,G,b+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{f=G
goto b
}
ab= *_i32(a,uint32(l0)+148)
Fn18829(m,ab,9130928,204)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
H=0
*_i32(a,uint32(l0)+164)=H
ad= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+148)=ad
ae= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+156)=ae
*_i32(a,uint32(b)+12)=H
goto p
q:I=0
af=Fn18914(m,h,b+12,I,b+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{f=I
goto b
}
ah= *_i32(a,uint32(l0)+152)
Fn18829(m,ah,9130928,214)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+164)=0
aj= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+152)=aj
ak= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+160)=ak
goto r
s:if z==0{goto w
}
an= *_i32(a,uint32(z)+12)
K=1
L=int32(uint32(an)>>(uint(K)%32))&K
x:if L!=0{goto y
}
O=Fn18082(m,z)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if O<=0{f=y
goto b
}
*_i32(a,uint32(l0)+12)=O
goto t
w:L=0
goto x
y:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9130928,228,8568160)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
N=0
Fn17930(m,57,183,N,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f=y
goto b
goto u
}
func Fn21615(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,N,w,B,c,b,h,i,j,k,o,p,q,r,O,P int32
var C,D,Q,y,R,E,F,S,z,T,x,U,V,W,s,t int32
var u,v,e,f,g,l,G,H,I,X,J,Y,Z,aa,ab,ac int32
var A,K,ad,ae,af,ag,ah,ai,L,aj,ak,al,n int32
d=0
N=m.G0
w=N-16
m.G0=w
if l1==d{n=1
goto b
}
if l0==0{goto j
}
B= *_i32(a,uint32(l1))
if B!=0{goto k
}
al= *_i32(a,uint32(l0))
if al!=0{}
f:n=1
b:m.G0=w+16
return n
j:n=0
goto b
k:c=l1
b=B
h=d
i=d
j=d
k=d
o=d
p=d
q=d
r=d
l:O=int32(*_u8(a,uint32(b)))
switch O-100{case 0:goto m
case 1:goto n
default:s=h
t=i
u=j
v=k
e=o
f=p
g=q
l=r
case 12:goto o
}
c:G=c+20
H= *_i32(a,uint32(G))
if H!=0{c=G
b=H
h=s
i=t
j=u
k=v
o=e
p=f
q=g
r=l
goto l
}
I= *_i32(a,uint32(l0))
if I==0{goto p
}
X= *_i32(a,uint32(I)+4)
J=X
q:if e==0{goto g
}
Y=Fn20070(m,l0+4,e,l,J)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto g
}
n=0
goto b
d:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9111795,x,8672646)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(w))=b
Fn17930(m,57,252,9040380,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=0
goto b
r:if k==0{s=h
t=i
u=j
v=c
e=o
f=p
g=q
l=c
goto c
}
x=85
goto d
e:s=h
t=i
u=j
v=k
e=o
f=p
g=q
l=r
goto c
o:R=int32(*_u8(a,uint32(b)+1))
switch R-97{case 0:goto s
default:s=h
t=i
u=j
v=k
e=o
f=p
g=q
l=r
goto c
case 17:goto t
}
n:C=int32(*_u8(a,uint32(b)+1))
if C!=105{goto u
}
D=int32(*_u8(a,uint32(b)+2))
if D!=100{goto v
}
Q=int32(*_u8(a,uint32(b)+3))
y=Q
h:if y!=0{goto e
}
if i==0{s=h
t=c
u=j
v=k
e=o
f=c
g=q
l=r
goto c
}
x=59
goto d
m:P=Fn37990(m,8464904,b+1)
a=m.M
if P!=0{goto e
}
if h==0{s=c
t=i
u=j
v=k
e=c
f=p
g=q
l=r
goto c
}
x=48
goto d
u:y=105-C
goto h
v:y=100-D
goto h
t:T=Fn37990(m,8594315,b+2)
a=m.M
if T==0{goto r
}
goto e
s:E=int32(*_u8(a,uint32(b)+2))
if E!=115{goto w
}
F=int32(*_u8(a,uint32(b)+3))
if F!=115{goto x
}
S=int32(*_u8(a,uint32(b)+4))
z=S
i:if z!=0{goto e
}
if j==0{s=h
t=i
u=c
v=k
e=o
f=p
g=c
l=r
goto c
}
x=74
goto d
w:z=115-E
goto i
x:z=115-F
goto i
a:return 0
p:J=0
goto q
g:if g!=0{goto y
}
z:if f==0{goto f
}
ag= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(l0)+16)
Fn18831(m,ag,ah,9130730,122)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
L=0
aj=Fn18914(m,f,l0+12,L,l0+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{n=L
goto b
}
goto f
y:aa= *_i32(a,uint32(l0)+20)
ab= *_i32(a,uint32(l0)+24)
Fn18831(m,aa,ab,9130730,122)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
A=0
K=l0+24
ad=Fn18914(m,g,l0+20,A,K)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{n=A
goto b
}
af= *_i32(a,uint32(K))
if uint32(af-1048577)<4293918727{n=A
goto b
}
goto z
goto f
}
func Fn21699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,D,k,E,b,F,x,G,H,I,J,K,L,N,O,P int32
var Q,R,l,f,S,T,U,V,c,W,y,X,z,Y,Z,aa int32
var ab,g,h,ac,ad,ae,af,ag,ah,ai,aj,A,ak,n,o,al int32
var e,r,B,am,an,s,ao,ap,t,aq,p,q,i,ar,as,at int32
var u,au,av,v,aw,ax,ay,C,az,aA,w,aB,d int32
j=0
D=m.G0
k=D-80
m.G0=k
E= *_i32(a,uint32(l0)+16)
if E==1{goto j
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9126375,661,8893171)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
A=0
Fn17930(m,57,125,A,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d= -2
b:m.G0=k+80
return d
e:i= *_i32(a,uint32(l0))
if i!=0{goto k
}
l:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9126375,153,8413069)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
u=0
Fn17930(m,57,220,u,u)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn18343(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=u
goto b
m:p=e
q=e+9
goto e
d:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9126375,153,8413069)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
t=0
Fn17930(m,57,220,t,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
p=s
q=t
goto e
f:if r!=f{goto n
}
o:if e==0{goto p
}
an=int32(*_u8(a,uint32(e)+8))
if an&1!=0{goto m
}
s=e
goto d
c:Fn18343(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=0
r=n
B=o
goto f
g:n=f
o=l
goto c
j:b= *_i32(a,uint32(l0)+36)
if l1==0{goto q
}
H= *_i32(a,uint32(l4))
I= *_i32(a,uint32(b)+16)
if uint32(H)<uint32(I){goto r
}
N= *_i32(a,uint32(l2))
O= *_i32(a,uint32(b)+20)
if uint32(N)<uint32(O){goto s
}
l= *_i32(a,uint32(l0)+28)
f= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l0)+8)
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+76)
V= *_i32(a,uint32(l0)+12)
c=Fn18342(m,S,U,0,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c==0{s=j
goto d
}
y=Fn18344(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if y==0{goto g
}
if f==0{goto h
}
if l==0{goto h
}
g=l
h=f
t:ac=Fn21695(m,c,y,h,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{n=h
o=g
goto c
}
ae=Fn18346(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{n=h
o=g
goto c
}
ag=int32(*_u8(a,uint32(c)+8))
ah=ag|1
*_u8(a,uint32(c)+8)=uint8(ah)
e=c
r=h
B=g
goto f
q:if l2|l4==0{d=j
goto b
}
if l2!=0{goto u
}
v:x=1
if l4==0{d=x
goto b
}
G= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l4))=G
d=x
goto b
u:F= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l2))=F
goto v
r:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9126375,559,8695816)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17930(m,57,142,8795603,0)
a=m.M
L=m.ExcPending
if L==0{d=j
goto b
}
a:return 0
s:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9126375,563,8695816)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17930(m,57,142,8795624,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=j
goto b
h:z= *_i32(a,uint32(b)+28)
if 66<uint32(z){goto g
}
Y= *_i32(a,uint32(l0)+8)
Z=Fn19278(m,Y,k,z,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<=0{n=f
o=l
goto c
}
ab= *_i32(a,uint32(b)+28)
g=ab
h=k
goto t
n:Fn18832(m,r,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto o
p:s=0
goto d
w:v=0
if q==v{w=v
goto i
}
aw= *_i32(a,uint32(l0)+4)
ax=Fn21700(m,l0,l3,p,i,aw,i,q,i+9)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{w=v
goto i
}
C= *_i32(a,uint32(b)+20)
if C!=0{goto x
}
y:az= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l2))=az
aA= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l4))=aA
w=1
i:Fn18343(m,p)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=w
goto b
k:ar=int32(*_u8(a,uint32(i)+8))
if ar&1!=0{goto w
}
goto l
x:base.MemoryCopy(m,l1,q,C)
goto y
}
func Fn22121(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,ai,k,O,P,d,l,g,q,n,o,p,r,s,t,aj int32
var ak,al,Q,R,am,D,an,A,ao,ap,aq,u,e,v,w,x int32
var h,i,j,S,T,E,ar,as,y,U,B,V,F,W,G,z int32
var X,C,Y,H,Z,I,at,au,av,aw,aa,ax,ay,b,ab,ac int32
var J,ad,K,ae,af,ag,L,c int32
var az,aA,ah,N,aB,aC,aD,aE,aF,aG,aH,aI int64
f=0
ai=m.G0
k=ai-16
m.G0=k
if l0==f{c=f
goto a
}
O=1
if l1==0{c=O
goto a
}
P= *_i32(a,uint32(l1))
if P==0{c=O
goto a
}
d=l1
l=0
g=P
q=f
n=f
o=f
p=f
r=f
s=f
t=f
j:aj=int32(*_u8(a,uint32(g)))
switch aj-99{case 0:goto k
case 1:goto l
default:u=l
e=q
v=n
w=o
x=p
h=r
i=s
j=t
case 8:goto m
case 16:goto n
}
c:S=d+20
T= *_i32(a,uint32(S))
if T!=0{d=S
l=u
g=T
q=e
n=v
o=w
p=x
r=h
s=i
t=j
goto j
}
if j!=0{goto o
}
p:if h==0{goto f
}
at=Fn18900(m,h,l0+136)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at!=0{goto f
}
c=0
a:m.G0=k+16
return c
d:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
Fn17929(m,9108955,A,8675965)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(k))=g
Fn17930(m,57,252,9040380,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
c=0
goto a
q:if n==0{u=l
e=q
v=d
w=o
x=p
h=r
i=s
j=d
goto c
}
A=149
goto d
e:u=l
e=q
v=n
w=o
x=p
h=r
i=s
j=t
goto c
n:an=Fn37990(m,8873217,g+1)
a=m.M
if an==0{goto q
}
goto e
m:Q=int32(*_u8(a,uint32(g)+1))
if Q!=101{goto r
}
R=int32(*_u8(a,uint32(g)+2))
if R!=121{goto s
}
am=int32(*_u8(a,uint32(g)+3))
D=am
g:if D!=0{goto e
}
if p==0{u=l
e=d
v=n
w=o
x=d
h=r
i=s
j=t
goto c
}
A=138
goto d
l:al=Fn37990(m,8599415,g+1)
a=m.M
if al!=0{goto e
}
if o==0{u=l
e=q
v=n
w=d
x=p
h=r
i=d
j=t
goto c
}
A=127
goto d
k:ak=Fn37990(m,8599415,g+1)
a=m.M
if ak!=0{goto e
}
if l==0{u=d
e=q
v=n
w=o
x=p
h=d
i=s
j=t
goto c
}
A=116
goto d
r:D=101-Q
goto g
s:D=121-R
goto g
b:return 0
o:E=0
ar=Fn18900(m,j,k+12)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar==0{c=E
goto a
}
y=l0+8
U= *_i32(a,uint32(k)+12)
if U!=0{goto t
}
B=16
u:switch B-8{case 0,8:goto v
default:G=0
}
h:if G==0{c=E
goto a
}
z=l0+72
X= *_i32(a,uint32(k)+12)
if X!=0{goto w
}
C=16
x:switch C-8{case 0,8:goto y
default:I=0
}
i:if I==0{c=E
goto a
}
goto p
v:V= *_i32(a,uint32(y)+44)
if V!=0{goto z
}
F=16
A: *_i32(a,uint32(y)+44)=F
W=1
if B==F{G=W
goto h
}
*_i32(a,uint32(y)+44)=B
az= *_i64(a,uint32(y)+16)
*_i64(a,uint32(y)+16)=az^238
G=W
goto h
t:B=U
goto u
z:F=V
goto A
y:Y= *_i32(a,uint32(z)+44)
if Y!=0{goto B
}
H=16
C: *_i32(a,uint32(z)+44)=H
Z=1
if C==H{I=Z
goto i
}
*_i32(a,uint32(z)+44)=C
aA= *_i64(a,uint32(z)+16)
*_i64(a,uint32(z)+16)=aA^238
I=Z
goto i
w:C=X
goto x
B:H=Y
goto C
f:if i==0{goto D
}
av=Fn18900(m,i,l0+140)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av==0{c=0
goto a
}
D:if e==0{c=1
goto a
}
aa=0
ax= *_i32(a,uint32(e)+4)
if ax!=5{c=aa
goto a
}
ay= *_i32(a,uint32(e)+12)
if ay!=16{c=aa
goto a
}
b=l0+8
ab= *_i32(a,uint32(e)+8)
ac= *_i32(a,uint32(l0)+136)
if ac!=0{goto E
}
J=2
F:ad= *_i32(a,uint32(l0)+140)
if ad!=0{goto G
}
K=4
H:ah= *_i64(a,uint32(ab))
N= *_i64(a,uint32(ab)+8)
if K!=0{goto I
}
ae=4
J: *_i32(a,uint32(b)+52)=ae
if J!=0{goto K
}
af=2
L: *_i32(a,uint32(b)+48)=af
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b))=0
ag= *_i32(a,uint32(b)+44)
if ag!=0{goto M
}
L=16
N: *_i32(a,uint32(b)+44)=L
*_i64(a,uint32(b)+32)=N^8387220255154660723
*_i64(a,uint32(b)+24)=ah^7816392313619706465
*_i64(a,uint32(b)+16)=N^7237128888997146477
*_i64(a,uint32(b)+8)=ah^8317987319222330741
if L==16{goto O
}
P:aB= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+128)=aB
aC= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+120)=aC
aD= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+112)=aD
aE= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+104)=aE
aF= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+96)=aF
aG= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+88)=aG
aH= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+80)=aH
aI= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+72)=aI
c=1
goto a
E:J=ac
goto F
G:K=ad
goto H
I:ae=K
goto J
K:af=J
goto L
M:L=ag
goto N
O: *_i64(a,uint32(b)+16)=N^7237128888997146499
goto P
}
func Fn24089(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,ab,ac,c,k,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var s,ao,t,ap,b,aq,u,ar,v,as,at,w,g,x,au,av int32
var aw,y,ax,z,ay,A,B,C,D,az,aA,E,aB,aC,F,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,l,aO,d,e,n,G int32
var H,I,o,J,h,K,i,L,p,N,O,q,j,P,Q,R int32
var S,T,U,aP,V,f,W,aQ,aR int32
var aS,X,Y,aT,Z,r,aU int64
_,_,_,_=ah,aj,aH,aJ
aa=m.G0
ab=m.G4
if aa-ab<65536{goto h
}
ac=m.G0
c=ac-32
m.G0=c
k= *_i32(a,uint32(l1)+12)
if k!=0{goto i
}
j: *_i32(a,uint32(l1)+12)=0
an= *_i32(a,uint32(l0)+44)
if an!=0{goto d
}
k:s= *_i32(a,uint32(l1)+8)
ao= *_i32(a,uint32(l1)+40)
if s<=ao{goto e
}
t=s-1
*_i32(a,uint32(l1)+8)=t
ap= *_i32(a,uint32(l1))
aS=int64(*_u32(a,uint32(ap)))
X=base.I64_extend_i32_s(t)+aS<<37
b=Fn24094(m,l0,X)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if b!=0{goto l
}
m:aN= *_i32(a,uint32(l0)+44)
if aN==0{goto k
}
e:W= *_i32(a,uint32(l1)+12)
if W==0{goto d
}
aQ= *_i32(a,uint32(W)+4)
*_i32(a,uint32(l1)+52)=aQ+1
Fn24095(m,l0,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
d:m.G0=c+32
return
h:base.Wasm_trap_unreachable()
for{}
i:ad= *(*int32)(unsafe.Add(a,_consts[120]))
if ad!=0{goto n
}
o:al= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[al].(func(*base.Module,int32))(m,k)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto j
n:ae= *(*int32)(unsafe.Add(a,_consts[122]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,k)
a=m.M
ag=m.ExcPending
if ag==0{ah=28166848
ai= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=ai-af
aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=ak-1
goto o
}
b:return
c:aO= *_i32(a,uint32(l))
d=aO+base.I32_wrap_i64(r)
e=l1+88
n=int32(*_i8(a,uint32(d)))
if 0<=n{goto p
}
G=255
H=n&G
I=int32(*_i8(a,uint32(d)+1))
o=I&G
if 0<=I{goto q
}
J=int32(*_i8(a,uint32(d)+2))
h=(J&127|H<<14)&2080895
if 0<=J{goto r
}
K=int32(*_i8(a,uint32(d)+3))
i=(o<<14|K&127)&2080895
if 0<=K{goto s
}
L=int32(*_u8(a,uint32(d)+4))
p=L|h<<14
N=base.I32_extend8_s(L)
if 0<=N{goto t
}
O=int32(*_i8(a,uint32(d)+5))
q=O&255|i<<14
j=i|h<<7
if 0<=O{goto u
}
P=int32(*_i8(a,uint32(d)+6))
Q=P&255|p<<14
if 0<=P{goto v
}
S=int32(*_i8(a,uint32(d)+7))
T=S&255|q<<14
U=Q&2080895
if 0<=S{goto w
}
aP=int32(*_u8(a,uint32(d)+8))
V=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(T<<8&532709120|(aP|U<<(uint(V)%32)))|base.I64_extend_i32_u(int32(uint32(N)>>3)&V|j<<4)<<32
f=9
a:aU= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l1)+24)=aU+base.I64_extend_i32_u(f)
goto e
x: *_i32(a,uint32(l1)+12)=b
Z=base.I64_extend_i32_u(C)&65535
*_i64(a,uint32(l1)+24)=Z
l=b
r=Z
goto c
l:u= *_i32(a,uint32(b)+4)
if u<=3{goto y
}
v= *_i32(a,uint32(b))
as=int32(*_u8(a,uint32(v)+2))
at=int32(*_u8(a,uint32(v)+3))
w=as<<8|at
*_i32(a,uint32(b)+8)=w
g=w
z:if base.B2i32(g<=u)&base.B2i32(4<=g)==0{goto A
}
y= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(l1)+40)
if y==ax{goto B
}
ay= *_i32(a,uint32(b))
A=int32(*_u16(a,uint32(ay)))
B=8
C=A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32))
D=C&65535
if D==0{goto f
}
if uint32(D)<uint32(g){goto x
}
*_i32(a,uint32(l0)+44)=267
az= *_i32(a,uint32(l1))
aA= *_i32(a,uint32(az))
E= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(E)+12)
*_i32(a,uint32(c)+24)=aB
*_i32(a,uint32(c)+20)=aA
*_i32(a,uint32(c)+16)=y
Fn24032(m,E,9593278,c+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
f:F= *_i32(a,uint32(l1)+12)
if F!=0{goto C
}
aD= *(*int32)(unsafe.Add(a,_consts[120]))
if aD==0{goto g
}
D:aE= *(*int32)(unsafe.Add(a,_consts[122]))
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
aH=28166848
aI= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=aI-aF
aJ=28166884
aK= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=aK-1
g:aL= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[aL].(func(*base.Module,int32))(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto m
y:ar= *_i32(a,uint32(b)+8)
g=ar
goto z
A: *_i32(a,uint32(l0)+44)=267
x= *_i32(a,uint32(l0))
au= *_i32(a,uint32(x)+12)
*_i32(a,uint32(c)+8)=au
*_i64(a,uint32(c))=X
Fn24032(m,x,9593092,c)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aw= *(*int32)(unsafe.Add(a,_consts[120]))
if aw!=0{goto D
}
goto g
B:z= *_i32(a,uint32(l1)+44)
if g<=z{goto f
}
*_i32(a,uint32(l1)+12)=b
Y=base.I64_extend_i32_s(z)
*_i64(a,uint32(l1)+24)=Y
l=b
r=Y
goto c
C:aT= *_i64(a,uint32(l1)+24)
l=F
r=aT
goto c
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(n)&255
f=1
goto a
q: *_i64(a,uint32(e))=base.I64_extend_i32_u(H<<7&16256|o)
f=2
goto a
r: *_i64(a,uint32(e))=base.I64_extend_i32_u(h|o<<7&16256)
f=3
goto a
s: *_i64(a,uint32(e))=base.I64_extend_i32_u(i|h<<7)
f=4
goto a
t: *_i64(a,uint32(e))=base.I64_extend_i32_u(p|i<<7)|base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
f=5
goto a
u: *_i64(a,uint32(e))=base.I64_extend_i32_u(q|p<<7&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
f=6
goto a
v:R=7
*_i64(a,uint32(e))=base.I64_extend_i32_u(Q&-266354561|q<<(uint(R)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
f=R
goto a
w: *_i64(a,uint32(e))=base.I64_extend_i32_u(T&-266354561|U<<7)|base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
f=8
goto a
}
func Fn24389(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,ae,af,ag,c,ah,f,ai,w,aj,g,x,y,r,z,ak int32
var al,am,an,A,ao,ap,aq,ar,B,d,i,C,j,D,E,as int32
var F,G,at,H,k,s,I,J,au,K,l,L,n,N,O,h int32
var P,Q,R,S,T,U,V,o,t,W,X,Y,u,Z,aa,v int32
var ab,ac,b,p,av,ad,aw,ax,ay,az,e int32
q=0
ae=m.G0
af=m.G4
if ae-af<65536{goto f
}
ag=m.G0
c=ag-16
m.G0=c
ah=int32(*_u8(a,uint32(l0)+17))
if ah&1==0{goto g
}
aj=1
*_u8(a,uint32(l2))=uint8(aj)
e=q
a:m.G0=c+16
return e
f:base.Wasm_trap_unreachable()
for{}
b:if l1==0{e=b
goto a
}
av=int32(*_u8(a,uint32(l1)+1075))
if av&64==0{e=b
goto a
}
ad= *_i32(a,uint32(l1)+2064)
if ad!=0{goto h
}
if l0==0{e=b
goto a
}
i:ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+8)
if ay<=0{e=b
goto a
}
*_i32(a,uint32(c))=b
*_i32(a,uint32(c)+4)=p&255
Fn24491(m,l1,l0,9093434,c)
a=m.M
az=m.ExcPending
if az!=0{goto d
}
e=b
goto a
j:g=f+56
x=q
k:y=0
*_u8(a,uint32(c)+15)=uint8(y)
r= *_i32(a,uint32(g-20))
if r==y{goto c
}
z=g-16
ak= *_i32(a,uint32(z))
if ak!=0{goto c
}
al=int32(*_u8(a,uint32(g)))
if al&1!=0{goto c
}
am= *_i32(a,uint32(r))
an= *_i32(a,uint32(am)+20)
A=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,r,l1,c+15)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
*_i32(a,uint32(z))=A
if A==0{goto l
}
m:aq=int32(*_u8(a,uint32(g)))
ar=aq|1
*_u8(a,uint32(g))=uint8(ar)
c:B=x+1
d= *_i32(a,uint32(f)+88)
if uint32(B)<uint32(d){g=g+28
x=B
goto k
}
i=1
*_u8(a,uint32(l2))=uint8(i)
if d==0{goto n
}
C=0
if d!=1{goto o
}
I=C
J=i
p:au=int32(*_u8(a,uint32(f+I*28)+56))
if au&1!=0{l=J
goto e
}
K=0
*_u8(a,uint32(l2))=uint8(K)
l=K
e:if l&1==0{goto q
}
L=d&3
n=0
if 4<=uint32(d){goto r
}
W=n
X=n
s:Y=X
u=W*28+f+40
Z=L
t:aa= *_i32(a,uint32(u))
if aa!=0{goto u
}
v=Y
v:ab=Z-1
if ab!=0{Y=v
u=u+28
Z=ab
goto t
}
ac=v
w:b=ac
p=1
goto b
g:f= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(f)+88)
if ai!=0{goto j
}
w=1
*_u8(a,uint32(l2))=uint8(w)
b=q
p=w
goto b
d:return 0
l:ap=int32(*_u8(a,uint32(c)+15))
if ap&1==0{goto c
}
goto m
n:b=0
p=i
goto b
o:j=f+84
D=C
E=i
x:as=int32(*_u8(a,uint32(j-28)))
if as&1==0{goto y
}
G=E
z:at=int32(*_u8(a,uint32(j)))
if at&1==0{goto A
}
k=G
B:s=D+2
if d&-2!=s{j=j+56
D=s
E=k
goto x
}
if d&1==0{l=k
goto e
}
I=s
J=k
goto p
y:F=0
*_u8(a,uint32(l2))=uint8(F)
G=F
goto z
A:H=0
*_u8(a,uint32(l2))=uint8(H)
k=H
goto B
q:b=0
p=l
goto b
r:N=n
O=n
h=f+124
C:P= *_i32(a,uint32(h))
Q= *_i32(a,uint32(h-28))
R= *_i32(a,uint32(h-56))
S= *_i32(a,uint32(h-84))
if S!=0{goto D
}
T=O
E:if R!=0{goto F
}
U=T
G:if Q!=0{goto H
}
V=U
I:if P!=0{goto J
}
o=V
K:t=N+4
if d&-4!=t{N=t
O=o
h=h+112
goto C
}
if L==0{ac=o
goto w
}
W=t
X=o
goto s
D:T=S
goto E
F:U=R
goto G
H:V=Q
goto I
J:o=P
goto K
u:v=aa
goto v
h:if l0==0{e=b
goto a
}
aw= *_i32(a,uint32(ad)+4)
if 0<aw{goto i
}
e=b
goto a
}
func Fn24478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var an,e,b,ao,p,ap,aq,C,g,ar,as,D,at,au,av,aw int32
var ax,q,ay,az,E,aA,aB,aC,aD,r,aE,F,i,s,aF,G int32
var t,u,f,aG,H,aH,aI,aJ,I,aK,aL,aM,j,c,aN,k int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,J,a0,a1,a2 int32
var h,a3,K,v,l,a4,L,a5,a6,a7,a8,d,w,a9,ba,N int32
var x,bb,bc,O,P,bd,Q,y,be,bf,R,z,bg,bh,S,T int32
var U,bi,V,bj,bk,bl,bm,bn,W,X,A,bo,Y,Z,aa,B int32
var bp,bq,ab,ac,n,ad,br,bs,ae,af,ag,ah,ai,o,aj,bt int32
var bu,ak,al,am,bv,bw int32
an=m.G0
e=an-48
m.G0=e
*_i32(a,uint32(l5))=0
b= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
p=55
ap= *_i32(a,uint32(b)+156)
if ap!=3{d=p
goto a
}
aq=int32(*_u8(a,uint32(b)+160))
if aq&2!=0{d=p
goto a
}
C=b+112
g=Fn24281(m,C,l2,l3,l5)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if l1==0{goto f
}
as=int32(*_u8(a,uint32(l1)+1075))
if as&64==0{goto f
}
D= *_i32(a,uint32(l1)+2064)
if D!=0{goto n
}
o:au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+8)
if av<=0{goto f
}
aw= *_i32(a,uint32(l5))
*_i32(a,uint32(e)+36)=aw
*_i32(a,uint32(e)+32)=g
Fn24491(m,l1,l0,8440937,e+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
f:if g==81{goto i
}
if g==0{goto i
}
d=g
a:w= *_i32(a,uint32(b+80))
if w==0{goto p
}
a9= *_i32(a,uint32(w)+8)
ba= *_i32(a,uint32(w)+12)
N=base.B2i32(uint32(ba)<=uint32(a9))
q:if N!=0{goto r
}
s:if d!=0{goto t
}
P=0
u:if P!=0{goto d
}
bd=int32(*_u8(a,uint32(b)+160))
if bd&6!=0{goto d
}
Q= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(Q+112))
if y==0{goto v
}
be= *_i32(a,uint32(y)+8)
bf= *_i32(a,uint32(y)+12)
R=base.B2i32(uint32(bf)<=uint32(be))
w:if R!=0{goto x
}
y:T= *_i32(a,uint32(l1)+20)
if T==0{goto d
}
U= *_i32(a,uint32(l1)+4)
if U== -1{goto d
}
Fn25155(m,T+48,U)
a=m.M
d:if l1==0{goto g
}
bi=int32(*_u8(a,uint32(l1)+1075))
if bi&64==0{goto g
}
V= *_i32(a,uint32(l1)+2064)
if V!=0{goto z
}
A:bk= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(bk)+8)
if bl<=0{goto g
}
bm= *_i32(a,uint32(l5))
bn= *_i32(a,uint32(b))
W= *_i32(a,uint32(b)+148)
X= -1
A=Fn25435(m,bn,base.I64_extend_i32_s(W))
a=m.M
if A==0{B=X
goto j
}
bo=int32(*_u8(a,uint32(A)+92))
if bo&2!=0{B=X
goto j
}
Y= *_i32(a,uint32(A)+60)
Z=0
if Z<Y{goto B
}
aa=Z
C:B=aa
j:bp= *_i32(a,uint32(b))
bq= *_i32(a,uint32(bp)+1516)
ab=0
ac= *_i32(a,uint32(b+112))
if ac==ab{goto D
}
n=ac
ad=ab
E:br= *_i32(a,uint32(n)+12)
bs= *_i32(a,uint32(n)+8)
ae=br+ad-bs
af= *_i32(a,uint32(n))
if af!=0{n=af
ad=ae
goto E
}
ag=ae
F:ah=0
ai= *_i32(a,uint32(b+40))
if ai==ah{goto G
}
o=ai
aj=ah
H:bt= *_i32(a,uint32(o)+12)
bu= *_i32(a,uint32(o)+8)
ak=bt+aj-bu
al= *_i32(a,uint32(o))
if al!=0{o=al
aj=ak
goto H
}
am=ak
I: *_i32(a,uint32(e+28))=am
*_i32(a,uint32(e+24))=ag
*_i32(a,uint32(e+20))=bq
*_i32(a,uint32(e+16))=B
*_i32(a,uint32(e)+12)=bm
*_i32(a,uint32(e)+8)=d
*_i32(a,uint32(e)+4)=l3
*_i32(a,uint32(e))=W
Fn24491(m,l1,l0,9525366,e)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
g:bw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bw)+4)=ao
m.G0=e+48
return d
b:return 0
n:at= *_i32(a,uint32(D)+4)
if at<=0{goto f
}
goto o
i:q= *_i32(a,uint32(C))
if q==0{goto J
}
ay= *_i32(a,uint32(q)+8)
az= *_i32(a,uint32(q)+12)
E=base.B2i32(uint32(az)<=uint32(ay))
K:if E==0{goto L
}
M:r=Fn24473(m,l0,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if g!=0{goto N
}
F=0
O:if F!=0{goto k
}
if r==81{goto k
}
if r!=0{i=r
goto P
}
k:i=g
P:s=Fn24474(m,l0,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if i!=0{goto Q
}
G=0
R:if G!=0{goto l
}
if s==81{goto l
}
if s!=0{t=s
goto S
}
l:t=i
S:if t!=0{d=t
goto a
}
u=0
f= *_i32(a,uint32(b))
aG=int32(*_u8(a,uint32(f)+1624))
if aG&2!=0{j=u
goto h
}
H=1
aH= *_i32(a,uint32(f)+24)
aI= *_i32(a,uint32(f)+1452)
if aH!=aI{j=H
goto h
}
aJ=int32(*_u8(a,uint32(f)+1623))
I=int32(*_u8(a,uint32(f)+1624))
if aJ|I&8!=0{goto m
}
aK= *_i32(a,uint32(f)+56)
if aK==0{goto m
}
aL= *_i32(a,uint32(f)+1548)
aM= *_i32(a,uint32(f)+1432)
if uint32(aM)<uint32(aL){j=H
goto h
}
m:j=base.B2i32(I&12==0)
h:if j!=0{d=u
goto a
}
c= *_i32(a,uint32(b))
aN=int32(*_u8(a,uint32(c)+1624))
if aN&2!=0{h=0
goto e
}
k=1
aO= *_i32(a,uint32(c)+328)
if aO!=0{h=k
goto e
}
aP= *_i32(a,uint32(c)+32)
if aP!=0{h=k
goto e
}
aQ= *_i32(a,uint32(c)+44)
if aQ!=0{h=k
goto e
}
aR=Fn25468(m,c+72)
a=m.M
if aR==0{goto c
}
aS=Fn25468(m,c+104)
a=m.M
if aS==0{goto c
}
aT=Fn25468(m,c+136)
a=m.M
if aT==0{goto c
}
aU=Fn25468(m,c+168)
a=m.M
if aU==0{goto c
}
aV=Fn25468(m,c+200)
a=m.M
if aV==0{goto c
}
aW=Fn25468(m,c+232)
a=m.M
if aW==0{goto c
}
aX=Fn25468(m,c+264)
a=m.M
if aX==0{goto c
}
aY=Fn25468(m,c+296)
a=m.M
if aY!=0{goto T
}
c:aZ= *_i32(a,uint32(c)+1516)
if 0<aZ{h=k
goto e
}
T:J=0
a0= *_i32(a,uint32(c)+56)
if a0==J{h=J
goto e
}
a1= *_i32(a,uint32(c)+1548)
a2= *_i32(a,uint32(c)+1432)
h=base.B2i32(uint32(a2)<uint32(a1))
e:if h!=0{d=u
goto a
}
a3=int32(*_u8(a,uint32(b)+160))
K=a3&2
if int32(uint32(K)>>1)!=0{goto U
}
v=16
V:if l1==0{d=v
goto a
}
if K!=0{d=v
goto a
}
l=16
a4=int32(*_u8(a,uint32(l1)+1075))
if a4&64==0{d=l
goto a
}
L= *_i32(a,uint32(l1)+2064)
if L!=0{goto W
}
X:a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(a6)+8)
if a7<=0{d=l
goto a
}
Fn24491(m,l1,l0,8736871,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
d=l
goto a
J:E=1
goto K
L:aA= *_i32(a,uint32(b))
aB= *_i32(a,uint32(b)+148)
aC=Fn25521(m,aA,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC< -900{d=p
goto a
}
goto M
N:F=base.B2i32(g!=81)
goto O
Q:G=base.B2i32(i!=81)
goto R
U:v=55
goto V
W:a5= *_i32(a,uint32(L)+4)
if a5<=0{d=l
goto a
}
goto X
p:N=1
goto q
r:x= *_i32(a,uint32(b+112))
if x==0{goto Y
}
bb= *_i32(a,uint32(x)+8)
bc= *_i32(a,uint32(x)+12)
O=base.B2i32(uint32(bc)<=uint32(bb))
Z:if O!=0{goto d
}
goto s
Y:O=1
goto Z
t:P=base.B2i32(d!=81)
goto u
v:R=1
goto w
x:z= *_i32(a,uint32(Q+80))
if z==0{goto aa
}
bg= *_i32(a,uint32(z)+8)
bh= *_i32(a,uint32(z)+12)
S=base.B2i32(uint32(bh)<=uint32(bg))
ab:if S!=0{goto d
}
goto y
aa:S=1
goto ab
z:bj= *_i32(a,uint32(V)+4)
if bj<=0{goto g
}
goto A
B:aa=Y
goto C
D:ag=0
goto F
G:am=0
goto I
}
func Fn25050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var O,P,Q,b,c,R,S,f,l,T,U,t,u,V,W,n int32
var o,X,Y,v,Z,aa,ab,p,g,ac,h,j,w,x,y,z int32
var A,ad,B,ae,C,af,ag,i,q,k,D,ah,ai,E,aj,ak int32
var F,r,al,am,G,an,ao,ap,H,I,s,aq,ar,J,K,e int32
var as,L,at,au,av,aw,ax,ay,N,d int32
O=m.G0
P=m.G4
if O-P<65536{goto g
}
Q=m.G0
b=Q-32
m.G0=b
c= *_i32(a,uint32(l1)+8)
R=int32(*_u8(a,uint32(c)+48))
if R&2!=0{goto h
}
f=c+16
l= *_i32(a,uint32(f))
if l==0{goto i
}
T= *_i32(a,uint32(l)+8)
U= *_i32(a,uint32(l)+12)
t=base.B2i32(uint32(U)<=uint32(T))
j:if t==0{goto c
}
u=int32(*_u8(a,uint32(c)+48))
if u&1!=0{goto k
}
n=0
*_i32(a,uint32(b)+28)=n
*_u8(a,uint32(b)+23)=uint8(n)
o= *_i32(a,uint32(l1)+4)
if o==n{goto l
}
X= *_i32(a,uint32(o))
Y= *_i32(a,uint32(X)+8)
v=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,o,l2,l3,b+28,b+23)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if v!=0{d=v
goto a
}
aa=int32(*_u8(a,uint32(b)+23))
ab=int32(*_u8(a,uint32(c)+48))
p=aa|ab&-2
*_u8(a,uint32(c)+48)=uint8(p)
g= *_i32(a,uint32(b)+28)
if g==0{s=p
goto d
}
ac=Fn37982(m,l2,10,g)
a=m.M
if ac==0{goto m
}
h=0
j=0
w=g
n:x=int32(*_u8(a,uint32(c)+48))
y=0
z=int32(*_u8(a,uint32(l2+h)))
if base.B2i32(x&4==y)&base.B2i32(z==10)==y{goto o
}
B=Fn24281(m,f,l2+j,h-j,b+24)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if B!=0{d=B
goto a
}
C=Fn24281(m,f,9836296,2,b+24)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if C!=0{d=C
goto a
}
ag= *_i32(a,uint32(b)+28)
i=h+1
q=ag
p:k=h+1
if uint32(k)<uint32(q){h=k
j=i
w=q
goto n
}
if uint32(k)<=uint32(i){goto c
}
D=Fn24281(m,f,l2+i,k-i,b+24)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if D!=0{d=D
goto a
}
c:ai=0
*_u8(a,uint32(l5))=uint8(ai)
E=Fn24283(m,f,l2,l3,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if E!=0{e=E
goto e
}
ak=int32(*_u8(a,uint32(c)+48))
if ak&1==0{goto q
}
F=0
r= *_i32(a,uint32(f))
if r==F{goto r
}
al= *_i32(a,uint32(r)+8)
am= *_i32(a,uint32(r)+12)
G=base.B2i32(uint32(am)<=uint32(al))
s:if G==0{e=F
goto e
}
an=int32(*_u8(a,uint32(c)+48))
ao=an|2
*_u8(a,uint32(c)+48)=uint8(ao)
K=1
t: *_u8(a,uint32(l5))=uint8(K)
q:e=0
e:if l0==0{d=e
goto a
}
as=int32(*_u8(a,uint32(l0)+1075))
if as&64==0{d=e
goto a
}
L= *_i32(a,uint32(l0)+2064)
if L!=0{goto u
}
av= *(*int32)(unsafe.Add(a,_consts[125]))
if av<=0{d=e
goto a
}
v:aw= *_i32(a,uint32(l4))
ax=int32(*_u8(a,uint32(l5)))
*_i32(a,uint32(b)+12)=ax
*_i32(a,uint32(b)+8)=aw
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l3
Fn24495(m,l0,9092542,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
d=e
a:m.G0=b+32
return d
g:base.Wasm_trap_unreachable()
for{}
f:N=0
*_i32(a,uint32(l4))=N
d=N
goto a
h:S=1
*_u8(a,uint32(l5))=uint8(S)
goto f
d:if s&1!=0{goto w
}
x: *_i32(a,uint32(l4))=g
ar=int32(*_u8(a,uint32(c)+48))
J=1
K=int32(uint32(ar)>>(uint(J)%32))&J
goto t
m:ap=int32(*_u8(a,uint32(l2+g-1)))
if ap==13{goto y
}
H=0
z:I=p&-5|H
*_u8(a,uint32(c)+48)=uint8(I)
s=I
goto d
i:t=1
goto j
k:V=u|2
*_u8(a,uint32(c)+48)=uint8(V)
W=1
*_u8(a,uint32(l5))=uint8(W)
goto f
l:d=26
goto a
b:return 0
o:if z==13{goto A
}
A=0
B:ad=x&251|A
*_u8(a,uint32(c)+48)=uint8(ad)
i=j
q=w
goto p
A:A=4
goto B
r:G=1
goto s
y:H=4
goto z
w:aq=s|2
*_u8(a,uint32(c)+48)=uint8(aq)
goto x
u:at= *_i32(a,uint32(L)+4)
if at<=0{d=e
goto a
}
au= *(*int32)(unsafe.Add(a,_consts[125]))
if 0<au{goto v
}
d=e
goto a
}
func Fn25591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,F,G,H,e,I,h,s,J,t,K,f,i,L,j,N int32
var O,P,u,Q,R,v,S,g,k,T,l,U,V,W,X,w int32
var Y,c,n,Z,x,aa,ab,ac,o,y,z,A,ad,p,ae,af int32
var B,C,ag,D,ah,d,q,ai,E,aj,ak,al,b int32
r=0
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
e=H-16
m.G0=e
I= *_i32(a,uint32(l1)+16)
switch I-1{case 0:goto g
case 1:goto c
case 2:goto d
case 3:goto h
default:b=r
}
a:m.G0=e+16
return b
f:base.Wasm_trap_unreachable()
for{}
e:C= *_i32(a,uint32(l1)+12)
ag= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(D)+52)
d=0
i:if uint32(d)<uint32(C){goto j
}
if 0<=d{goto k
}
E=d
l:if E== -6{goto m
}
aj= *_i32(a,uint32(l0))
ak=Fn25714(m,aj,-7,9058372)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
b=ak
goto a
h:af= *_i32(a,uint32(l1)+8)
B=af
goto e
d:X= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(w)+52)
c=0
n:if uint32(c)<=3{goto o
}
if 0<=c{goto p
}
x=c
q:if x== -6{goto r
}
aa= *_i32(a,uint32(l0))
ab=Fn25714(m,aa,-43,9058372)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
b=ab
goto a
c:u= *_i32(a,uint32(l1)+4)
Q= *_i32(a,uint32(l1))
R= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0))
S= *_i32(a,uint32(v)+48)
g=0
s:if uint32(u)<=uint32(g){goto t
}
k=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,R,g+Q,u-g,0,v)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if 0<=k{g=k+g
goto s
}
l=k
u:if l== -6{goto v
}
if l<0{goto w
}
*_i32(a,uint32(l1)+16)=3
goto d
g:h= *_i32(a,uint32(l1)+4)
s=8
*_i32(a,uint32(e+12))=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(h,s)
J= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0))
K= *_i32(a,uint32(t)+48)
f=r
x:if 3<uint32(f){goto y
}
i=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,J,e+12+f,4-f,0,t)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<=i{f=i+f
goto x
}
j=i
z:if j== -6{goto A
}
if j<0{goto B
}
*_i32(a,uint32(l1)+16)=2
goto c
y:j=f
goto z
b:return 0
A:b= -37
goto a
B:N= *_i32(a,uint32(l0))
O=Fn25714(m,N,-7,9063075)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=O
goto a
t:l=g
goto u
v:b= -37
goto a
w:U= *_i32(a,uint32(l0))
V=Fn25714(m,U,-7,9063075)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
b=V
goto a
p:o= *_i32(a,uint32(e+12))
y=8
z=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(o,y)
*_i32(a,uint32(l1)+12)=z
A= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(A)+4)
p=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,z,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(l1)+8)=p
if p==0{goto C
}
*_i32(a,uint32(l1)+16)=4
B=p
goto e
o:n=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,X,e+12+c,4-c,0,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if 0<=n{c=n+c
goto n
}
x=n
goto q
r:b= -37
goto a
C:b= -6
goto a
k: *_i32(a,uint32(l1)+16)=5
b=0
goto a
j:q=m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ag,d+B,C-d,0,D)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if 0<=q{d=q+d
goto i
}
E=q
goto l
m:b= -37
goto a
}
func Fn25984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var an,ao,e,r,s,n,t,u,h,v,i,G,H,ap,b,aq int32
var w,ar,o,I,J,K,L,as,N,O,x,at,P,Q,au,av int32
var aw,j,y,R,S,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,T,aM,aN,k,aO,d,l,z,A,U,B,p int32
var aP,V,W,X,C,Y,Z,aa,ab,aQ,ac,D,ad,aR,ae,aS int32
var af,q,aT,ag,c,f,g,aU,aV int32
var ah,ai,aj,ak,E,F,al,aW,am,aX int64
an= *_i32(a,uint32(l0)+20)
ao= *_i32(a,uint32(l1)+8)
e=an+ao*28
r= *_i32(a,uint32(l1)+12)
if r==0{goto g
}
s= *_i32(a,uint32(l1)+16)
if s==0{goto g
}
n=18
t= *_i32(a,uint32(l1)+20)
ah=base.I64_extend_i32_u(t)
u= *_i32(a,uint32(e)+12)
h= *_i32(a,uint32(u))
ai=base.I64_extend_i32_u(h)
if uint64(ai*base.I64_extend_i32_u(s))<uint64(ah){f=n
g=9545518
goto b
}
v= *_i32(a,uint32(l1)+24)
aj=base.I64_extend_i32_u(v)
i= *_i32(a,uint32(u)+4)
ak=base.I64_extend_i32_u(i)
if uint64(ak*base.I64_extend_i32_u(r))<uint64(aj){f=n
g=9545518
goto b
}
if uint64(ah)<=uint64(ai*base.I64_extend_i32_u(s-1)){f=n
g=9413007
goto b
}
if uint64(aj)<=uint64(ak*base.I64_extend_i32_u(r-1)){f=n
g=9413007
goto b
}
G= *_i32(a,uint32(u)+12)
H= *_i32(a,uint32(l0)+292)
ap=m.G0
b=ap-32
m.G0=b
if base.B2i32(63<uint32(i))&base.B2i32(64<=uint32(h))==0{goto n
}
w=1
if G&-2!=2{o=w
goto e
}
if(h|t)&1==0{goto o
}
p: *_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=h
*_i32(a,uint32(b)+20)=v
*_i32(a,uint32(b)+16)=t
Fn25952(m,H,9411668,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto h
}
q:o=0
e:m.G0=b+32
if o!=0{goto r
}
return 18
s:return 0
b:aU= *_i32(a,uint32(l0)+292)
Fn25952(m,aU,g,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto h
}
return f
i:K= *_i32(a,uint32(J))
L= *_i32(a,uint32(I))
as= *_i32(a,uint32(e))
N= *_i32(a,uint32(as)+20)
O=base.B2i32(N==1)|base.B2i32(N&-2==6)
x= *_i32(a,uint32(e)+12)
if O==0{goto j
}
at= *_i32(a,uint32(x)+12)
if at==0{goto j
}
return 29
g:I=e+16
J=e+20
goto i
n: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=h
Fn25952(m,H,9411849,b)
a=m.M
aq=m.ExcPending
if aq==0{goto q
}
h:return 0
o:if G!=3{o=w
goto e
}
if(i|v)&1==0{o=w
goto e
}
goto p
r:I=l1+20
J=l1+24
goto i
j:P= *_i32(a,uint32(x)+8)
Q=1
au= *_i32(a,uint32(l2))
if au!=L{j=Q
goto k
}
av= *_i32(a,uint32(l2)+4)
if av!=K{j=Q
goto k
}
aw= *_i32(a,uint32(l2)+8)
j=base.B2i32(aw!=P)
k:if O==0{goto t
}
if j==0{k=2
goto c
}
f=18
g=8565163
goto b
c:aO=m.G0
d=aO-16
m.G0=d
l=24
z= *_i32(a,uint32(l2))
if z==0{c=l
goto a
}
A= *_i32(a,uint32(l2)+4)
if A==0{c=l
goto a
}
U= *_i32(a,uint32(l2)+8)
if uint32(U-17)<4294967280{c=l
goto a
}
B=base.B2i32(8<uint32(U))
if B&base.B2i32(z<0)!=0{c=l
goto a
}
p=z<<(uint(B)%32)
aP=base.I32_div_u_s(int32(2147483647),p)
if uint32(aP)<uint32(A){c=l
goto a
}
V=p*A
if k&1==0{goto d
}
W= *_i32(a,uint32(l2)+12)
if W==0{goto d
}
X=0
*_i32(a,uint32(d)+12)=X
*_i32(a,uint32(d)+8)=X
C=1
switch W-2{case 0:Z=C
aa=d+12
goto l
case 1:Y=C
goto m
case 2:goto u
default:ab=C
}
v: *_i32(a,uint32(l2)+48)=1
aQ= *_i32(a,uint32(l2)+24)
if aQ==0{goto w
}
x:if ab==0{goto d
}
al=int64(*_i32(a,uint32(d)+12))
aW=int64(*_u32(a,uint32(l2)))
D=base.I32_wrap_i64(int64(uint64(al+aW)>>(uint(al)%64)))<<(uint(B)%32)
am=int64(*_i32(a,uint32(d)+8))
aX=int64(*_u32(a,uint32(l2)+4))
ad=D*base.I32_wrap_i64(int64(uint64(am+aX)>>(uint(am)%64)))
aR= *_i32(a,uint32(l2)+28)
if aR==0{goto y
}
z:aS= *_i32(a,uint32(l2)+32)
if aS!=0{goto d
}
af=Fn25953(m,ad)
a=m.M
*_i32(a,uint32(l2)+32)=af
if af==0{goto f
}
*_i32(a,uint32(l2)+44)=D
d:q=0
if k&2==q{c=q
goto a
}
*_i32(a,uint32(l2)+60)=1
aT= *_i32(a,uint32(l2)+52)
if aT!=0{c=q
goto a
}
ag=Fn25953(m,V)
a=m.M
*_i32(a,uint32(l2)+52)=ag
if ag==0{goto A
}
*_i32(a,uint32(l2)+56)=p
c=q
a:m.G0=d+16
if c==0{goto s
}
f=26
g=8911182
goto b
t:y=1
R= *_i32(a,uint32(l2)+12)
S= *_i32(a,uint32(x)+12)
if j|base.B2i32(R!=S)==0{k=y
goto c
}
if j!=0{goto B
}
C:if S!=R{goto D
}
E:aL= *_i32(a,uint32(l3))
if aL!=0{k=y
goto c
}
*_i32(a,uint32(l3))=1
T= *_i32(a,uint32(e)+12)
aM=int32(*_u16(a,uint32(T)+76))
*_u16(a,uint32(l2)+76)=uint16(aM)
aN= *_i32(a,uint32(T)+78)
*_i32(a,uint32(l2)+78)=aN
k=y
goto c
B:ax= *_i32(a,uint32(l2)+12)
if ax==0{goto F
}
ay= *_i32(a,uint32(l2)+48)
if ay!=0{goto G
}
H: *_i32(a,uint32(l2)+48)=0
E=0
*_i64(a,uint32(l2)+40)=E
*_i64(a,uint32(l2)+32)=E
*_i64(a,uint32(l2)+24)=E
F:aC= *_i32(a,uint32(l2)+60)
if aC!=0{goto I
}
J: *_i32(a,uint32(l2)+60)=0
*_i64(a,uint32(l2)+52)=0
*_i32(a,uint32(l2)+8)=P
*_i32(a,uint32(l2)+4)=K
*_i32(a,uint32(l2))=L
goto C
G:az= *_i32(a,uint32(l2)+24)
Fn38023(m,az)
a=m.M
aA= *_i32(a,uint32(l2)+28)
Fn38023(m,aA)
a=m.M
aB= *_i32(a,uint32(l2)+32)
Fn38023(m,aB)
a=m.M
goto H
I:aD= *_i32(a,uint32(l2)+52)
Fn38023(m,aD)
a=m.M
goto J
D:aE= *_i32(a,uint32(l2)+12)
if aE==0{goto K
}
aF= *_i32(a,uint32(l2)+48)
if aF!=0{goto L
}
M: *_i32(a,uint32(l2)+48)=0
F=0
*_i64(a,uint32(l2)+40)=F
*_i64(a,uint32(l2)+32)=F
*_i64(a,uint32(l2)+24)=F
K:aJ= *_i32(a,uint32(e)+12)
aK= *_i32(a,uint32(aJ)+12)
*_i32(a,uint32(l2)+12)=aK
goto E
L:aG= *_i32(a,uint32(l2)+24)
Fn38023(m,aG)
a=m.M
aH= *_i32(a,uint32(l2)+28)
Fn38023(m,aH)
a=m.M
aI= *_i32(a,uint32(l2)+32)
Fn38023(m,aI)
a=m.M
goto M
f:c=26
goto a
l: *_i32(a,uint32(aa))=1
ab=Z
goto v
m: *_i32(a,uint32(d)+12)=1
Z=Y
aa=d+8
goto l
u:Y=0
goto m
w:ac=Fn25953(m,V)
a=m.M
*_i32(a,uint32(l2)+24)=ac
if ac==0{goto f
}
*_i32(a,uint32(l2)+36)=p
goto x
y:ae=Fn25953(m,ad)
a=m.M
*_i32(a,uint32(l2)+28)=ae
if ae==0{goto f
}
*_i32(a,uint32(l2)+40)=D
goto z
A:c=26
goto a
}
func Fn26164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,q,aa,ab,ac,ad,ae,af,e,ag,ah,ai,aj,ak,f,al int32
var c,d,am,g,b,aU,an,j,ao,k,l,n,z,ap,aq,A int32
var B,C,D,E,ar,as,at,r,F,G,H,I,aV,J,K,L int32
var aW,s,N,au,av,aw,ax,ay,az,aA,aB,t,aX,O,h,aY int32
var aC,o,aZ,aD,P,aE,aF,aG,aH,a0,a1,Q,i,a2,aI,p int32
var a3,aJ,R,aK,aL,aM,aN,a4,a5,u,aO,v,w,x,y,aP int32
var aQ,aR,S,T,U,aS,aT,V,W,X,Y,a6,a7,a8,a9 int32
Z=3
if Z<=l3{goto f
}
q=l3
g:aa=0
if aa<q{goto h
}
ab=aa
i:ac=32
ad=16
ae=24
af=40
e=0
j:if e!=ab{goto k
}
s=0
if s<l3{goto l
}
N=s
m:au=l1+32
av=l1+40
aw=l1+16
ax=l1+24
ay=8
az=l1+ay
aA= *_i32(a,uint32(l1)+96)
aB= *_i32(a,uint32(l1)+92)
t= *_i32(a,uint32(l1)+84)
aX=int32(*_u8(a,uint32(l1)+140))
if aX&ay!=0{goto n
}
Q=av
i=s
o:if i==N{goto b
}
a2= *_i32(a,uint32(Q))
aI=0
p=base.B2i32(i!=aI)<<2
a3= *_i32(a,uint32(au+p))
aJ= *_i32(a,uint32(p+aw))
R= *_i32(a,uint32(p+ax))
if i!=0{goto p
}
aK=aI
q:aL=t>>(uint(aK)%32)
if i!=0{goto r
}
aM=0
s:aN=t>>(uint(aM)%32)
a4= *_i32(a,uint32(p+az))
a5= *_i32(a,uint32(l1+p))
Fn26131(m,a2,a3,aJ,R,aL,aN,aL+a4-R,aN+a5-aJ,0,R)
a=m.M
Q=Q+4
i=i+1
goto o
f:q=Z
goto g
h:ab=q
goto i
c:e=e+1
goto j
a:if j!=0{goto t
}
u:if k!=0{goto v
}
w:if l!=0{goto x
}
y:if n!=0{goto z
}
A:goto c
d:return base.B2i32(q<=e)
B:u=Fn26112(m,b*c)
a=m.M
if b<g{goto C
}
aO=b
D:v=Fn26112(m,aO)
a=m.M
w=0
x=Fn26112(m,b)
a=m.M
y=Fn26112(m,d)
a=m.M
aP=base.B2i32(u!=0)&base.B2i32(v!=w)&base.B2i32(x!=w)&base.B2i32(y!=w)
if aP==w{goto e
}
aQ=0
if aQ<b{goto E
}
aR=aQ
F:S=aj
T=aR
U=u
G:if T==0{goto H
}
Fn26160(m,S,g,U,c,v)
a=m.M
S=S+am
T=T-1
U=c+U
goto G
k:ag=2
ah=e<<(uint(ag)%32)
ai= *_i32(a,uint32(l1+af+ah))
aj= *_i32(a,uint32(ah+(l0+af)))
ak=0
f=base.B2i32(e!=ak)<<(uint(ag)%32)
al= *_i32(a,uint32(l1+ac+f))
c= *_i32(a,uint32(f+(l1+ad)))
d= *_i32(a,uint32(f+(l1+ae)))
am= *_i32(a,uint32(f+(l0+ac)))
g= *_i32(a,uint32(f+(l0+ad)))
b= *_i32(a,uint32(f+(l0+ae)))
aU=int32(*_u8(a,uint32(l0)+140))
if aU&8==ak{goto B
}
an=b<<1
j=Fn26111(m,8,c*an)
a=m.M
if b<g{goto I
}
ao=b
J:k=Fn26111(m,8,ao<<1)
a=m.M
l=Fn26111(m,8,an)
a=m.M
n=Fn26111(m,8,d<<1)
a=m.M
if j==0{goto a
}
if k==0{goto a
}
if l==0{goto a
}
if n==0{goto a
}
z=1
ap=c<<(uint(z)%32)
aq=0
if aq<b{goto K
}
A=aq
L:B=A
C=aj<<(uint(z)%32)
D=j
M:if B==0{goto N
}
Fn26165(m,C,g,D,c,k,l2)
a=m.M
B=B-1
C=C+am<<(uint(z)%32)
D=D+ap
goto M
I:ao=g
goto J
K:A=b
goto L
N:E=0
if E<c{goto O
}
ar=E
P:as=0
if as<d{goto Q
}
at=as
R:r=E
F=j
S:if r==ar{goto a
}
G=A
H=F
I=l
T:if G!=0{goto U
}
Fn26165(m,l,b,n,d,k,l2)
a=m.M
J=at
K=(r+ai)<<1
L=n
V:if J!=0{goto W
}
r=r+1
F=F+2
goto S
O:ar=c
goto P
Q:at=d
goto R
U:aV=int32(*_u16(a,uint32(H)))
*_u16(a,uint32(I))=uint16(aV)
G=G-1
H=H+ap
I=I+2
goto T
W:aW=int32(*_u16(a,uint32(L)))
*_u16(a,uint32(K))=uint16(aW)
J=J-1
K=K+al<<1
L=L+2
goto V
l:N=l3
goto m
b:goto d
n:O=av
h=s
X:if h==N{goto b
}
aY= *_i32(a,uint32(O))
aC=0
o=base.B2i32(h!=aC)<<2
aZ= *_i32(a,uint32(au+o))
aD= *_i32(a,uint32(o+aw))
P= *_i32(a,uint32(o+ax))
if h!=0{goto Y
}
aE=aC
Z:aF=t>>(uint(aE)%32)
if h!=0{goto aa
}
aG=0
ab:aH=t>>(uint(aG)%32)
a0= *_i32(a,uint32(o+az))
a1= *_i32(a,uint32(l1+o))
Fn26130(m,aY,aZ,aD,P,aF,aH,aF+a0-P,aH+a1-aD,0,P)
a=m.M
O=O+4
h=h+1
goto X
Y:aE=aA
goto Z
aa:aG=aB
goto ab
p:aK=aA
goto q
r:aM=aB
goto s
ac:if aP!=0{goto c
}
goto d
e:Fn26114(m,u)
a=m.M
Fn26114(m,v)
a=m.M
Fn26114(m,x)
a=m.M
Fn26114(m,y)
a=m.M
goto ac
C:aO=g
goto D
E:aR=b
goto F
H:aS=0
if aS<c{goto ad
}
aT=aS
ae:V=aT
W=ai
X=u
af:if V==0{goto e
}
Fn26157(m,X,c,b,x)
a=m.M
Fn26160(m,x,b,y,d,v)
a=m.M
Fn26158(m,W,al,d,y)
a=m.M
Y=1
V=V-Y
W=W+Y
X=X+Y
goto af
ad:aT=c
goto ae
t:a6= *_i32(a,uint32(j-4))
Fn38023(m,a6)
a=m.M
goto u
v:a7= *_i32(a,uint32(k-4))
Fn38023(m,a7)
a=m.M
goto w
x:a8= *_i32(a,uint32(l-4))
Fn38023(m,a8)
a=m.M
goto y
z:a9= *_i32(a,uint32(n-4))
Fn38023(m,a9)
a=m.M
goto A
}
func Fn27429(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aq,f,e,b,h,c,i,d,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,g,ar,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,as,af,ag,ah,ai,aj,ak,at int32
var al,am,au,an,ao,av,aw,ax,ay,ap,az int32
aq=m.G0
f=aq-384
m.G0=f
e=l1<<1
b=f+256
h=0
for{if h==16{break
}
J=l0+h
K=J+e
L=K+e
N=L+e
O=N+e
P=O+e
Q=P+e
R=int32(*_u16(a,uint32(Q)))
S=int32(*_u16(a,uint32(e+Q)))
T=R-S
U=int32(*_u16(a,uint32(O)))
V=int32(*_u16(a,uint32(P)))
W=U-V
X=T+W
Y=int32(*_u16(a,uint32(L)))
Z=int32(*_u16(a,uint32(N)))
aa=Y-Z
ab=int32(*_u16(a,uint32(J)))
ac=int32(*_u16(a,uint32(K)))
ad=ab-ac
ae=aa+ad
as=X+ae
*_u16(a,uint32(b+14))=uint16(as)
af=S+R
ag=U+V
ah=af+ag
ai=Y+Z
aj=ab+ac
ak=ai+aj
at=ah+ak
*_u16(a,uint32(b))=uint16(at)
al=W-T
am=ad-aa
au=al+am
*_u16(a,uint32(b+8))=uint16(au)
an=ag-af
ao=aj-ai
av=an+ao
*_u16(a,uint32(b+6))=uint16(av)
aw=ae-X
*_u16(a,uint32(b+12))=uint16(aw)
ax=ak-ah
*_u16(a,uint32(b+4))=uint16(ax)
ay=am-al
*_u16(a,uint32(b+10))=uint16(ay)
ap=2
az=ao-an
*_u16(a,uint32(b+ap))=uint16(az)
b=b+16
h=h+ap
continue
break
}
c=f+256
i= -256
for{if i!=0{d=i+f
j=int32(*_i16(a,uint32(c+96)))
k=int32(*_i16(a,uint32(c+112)))
l=j-k
n=int32(*_i16(a,uint32(c- -64)))
o=int32(*_i16(a,uint32(c+80)))
p=n-o
q=l+p
r=32
s=int32(*_i16(a,uint32(c+r)))
t=int32(*_i16(a,uint32(c+48)))
u=s-t
v=int32(*_i16(a,uint32(c)))
w=int32(*_i16(a,uint32(c+16)))
x=v-w
y=u+x
*_i32(a,uint32(d+284))=q+y
z=j+k
A=o+n
B=z+A
C=s+t
D=v+w
E=C+D
*_i32(a,uint32(d+256))=B+E
F=p-l
G=x-u
*_i32(a,uint32(d+272))=F+G
H=A-z
I=D-C
*_i32(a,uint32(d+268))=H+I
*_i32(a,uint32(d+280))=y-q
*_i32(a,uint32(d+264))=E-B
*_i32(a,uint32(d+276))=G-F
*_i32(a,uint32(d+260))=I-H
c=c+2
i=i+r
continue
}
break
break
}
g=0
for{if base.B2i32(g==256)==0{ar= *_i32(a,uint32(g+f))
*_i32(a,uint32(g+l2))=ar
g=g+4
continue
}
break
break
}
m.G0=f+384
return
}
func Fn29706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var al,b,f,am,an,x,q,y,ao,j,ap,d,r,g,z,A int32
var aq,B,ar,as,at,au,C,D,E,F,G,H,I,h,c,av int32
var e,aw,J,ax,ay,K,L,az,aA,aB,N,aC,aD,k,aE,O int32
var P,Q,R,S,T,s,U,V,l,W,t,X,Y,n,aF,u int32
var Z,aa,aG,aH,aI,aJ,aK,aL,aM,aN,i,ab,ac,ad,ae,o int32
var aO,af,aP,ag,ah,aQ,aR,aS,aT,aU,aV,aW,aX,aY,p int32
var ai,v,aj,w,ak,aZ,a0,a1 int64
al=m.G0
b=al-208
m.G0=b
f= *_i32(a,uint32(l1)+uint32(_consts[126]))
*_i32(a,uint32(b)+200)=f
am= *_i32(a,uint32(l1)+uint32(_consts[127]))
an= *_i32(a,uint32(am)+140)
x=3
q=int32(uint32(an)>>(uint(x)%32))&1
*_i32(a,uint32(b)+204)=q
y=4
ao=int32(*_u8(a,uint32(l5)+uint32(_consts[128])))
j=y<<(uint(ao)%32)
ap=int32(*_u8(a,uint32(l5)+uint32(_consts[129])))
d=y<<(uint(ap)%32)
r= *_i32(a,uint32(l0))
g= *_i32(a,uint32(r+l9<<2)+uint32(_consts[130]))
z= *_i32(a,uint32(l4)+8)
A= *_i32(a,uint32(l4)+4)
aq=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if aq!=x{goto c
}
aN= *_i32(a,uint32(g)+40)
i= *_i32(a,uint32(g)+32)
ab=b+28
ac=int32(*_i16(a,uint32(l10)))
ad= -1
ae=31
o=3
aO=int32(uint32(ac+int32(uint32(ac^ad)>>(uint(ae)%32))+o)>>(uint(o)%32))
*_u16(a,uint32(ab))=uint16(aO)
af=int32(*_i16(a,uint32(l10)+2))
aP=int32(uint32(af+int32(uint32(af^ad)>>(uint(ae)%32))+o)>>(uint(o)%32))
*_u16(a,uint32(ab)+2)=uint16(aP)
ag=2
ah=aN+i*l7<<(uint(ag)%32)+l8<<(uint(ag)%32)
if l11!=0{goto d
}
a1= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+8)=a1
aV=int32(*_i16(a,uint32(b)+30))
aW=int32(*_i16(a,uint32(b)+28))
aX=Fn29703(m,b+8,A,d,l2,l3,aV+(ah+i*aW),i,z,d,j,l6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
p=aX
b:m.G0=b+208
return p
c:B= *_i32(a,uint32(l4))
ar= *_i32(a,uint32(g)+40)
as= *_i32(a,uint32(g))
at= *_i32(a,uint32(g)+8)
au= *_i32(a,uint32(g)+32)
*_i32(a,uint32(b)+188)=0
ai=0
*_i64(a,uint32(b)+156)=ai
C=2
*_i32(a,uint32(b)+132)=l8<<(uint(C)%32)
*_i32(a,uint32(b)+128)=l7<<(uint(C)%32)
*_i32(a,uint32(b)+120)=d
*_i64(a,uint32(b)+192)= -1249040914477056
*_i64(a,uint32(b)+28)=ai
*_i32(a,uint32(b)+164)=r+69096
if d<5{goto e
}
D=25585280
f: *_i32(a,uint32(b)+112)=D
*_i32(a,uint32(b)+152)=au
*_i32(a,uint32(b)+148)=at
*_i32(a,uint32(b)+144)=as
*_i32(a,uint32(b)+140)=ar
*_i32(a,uint32(b)+136)=0
*_i32(a,uint32(b)+124)=j
if j<5{goto g
}
E=25585280
h: *_i32(a,uint32(b)+116)=E
*_i32(a,uint32(b)+172)=q
*_i32(a,uint32(b)+168)=f
*_i32(a,uint32(b)+100)=0
*_i64(a,uint32(b)+92)=0
F=11
if f<F{goto i
}
G=21-f
j: *_i32(a,uint32(b)+88)=G
H=10
if f<=H{goto k
}
I=f
l: *_i32(a,uint32(b)+84)=I-7
*_i32(a,uint32(b)+80)=0
*_i64(a,uint32(b)+72)=0
if q!=0{goto m
}
h=B
n:c=b+28
av=m.G0
e=av-32
m.G0=e
aw=int32(*_i16(a,uint32(l10)+2))
J=1
ax= *_i32(a,uint32(c)+128)
ay= *_i32(a,uint32(c)+104)
K=4
L=int32(int64(aw<<(uint(J-ax)%32))+int64(ay<<(uint(K)%32)))
az=int32(*_i16(a,uint32(l10)))
aA= *_i32(a,uint32(c)+132)
aB= *_i32(a,uint32(c)+100)
N=int32(int64(az<<(uint(J-aA)%32))+int64(aB<<(uint(K)%32)))
aC= *_i32(a,uint32(c)+120)
aD= *_i32(a,uint32(c)+116)
k= *_i32(a,uint32(c)+136)
aE=Fn26782(m,k)
a=m.M
if aE==0{goto o
}
P= *_i32(a,uint32(k)+4)
v=base.I64_extend_i32_s(P)*base.I64_extend_i32_s(N)+base.I64_extend_i32_s(P<<3-131072)
if v<0{goto p
}
aj=int64(uint64(v+128)>>8)
q:Q= *_i32(a,uint32(k))
w=base.I64_extend_i32_s(Q)*base.I64_extend_i32_s(L)+base.I64_extend_i32_s(Q<<3-131072)
if w<0{goto r
}
ak=int64(uint64(w+128)>>8)
s:R=base.I32_wrap_i64(ak)
S=base.I32_wrap_i64(aj)
t:aZ= *_i64(a,uint32(k)+8)
*_i64(a,uint32(e)+8)=aZ
T= *_i32(a,uint32(c)+164)
s=S+32
U=aC<<10+4096
if s<U{goto u
}
V=U
v:if s<T{goto w
}
l=V
x: *_i32(a,uint32(e)+28)=l
*_i32(a,uint32(e)+20)=l&1023
W= *_i32(a,uint32(c)+168)
t=R+32
X=aD<<10+4096
if t<X{goto y
}
Y=X
z:if t<W{goto A
}
n=Y
B: *_i32(a,uint32(e)+24)=n
*_i32(a,uint32(e)+16)=n&1023
aF= *_i32(a,uint32(c)+112)
u= *_i32(a,uint32(c)+124)
Z=10
aa=aF+u*(l>>(uint(Z)%32))+n>>(uint(Z)%32)
aG= *_i32(a,uint32(c)+4)
if uint32(aG)<=1{goto C
}
Fn26788(m,aa,u,h,d,c,e+8)
a=m.M
D:m.G0=e+32
if l11!=0{goto E
}
a0= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+16)=a0
aL=Fn29703(m,b+16,A,d,l2,l3,h,d,z,d,j,l6)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p=aL
goto b
e:D=25583872
goto f
g:E=25583872
goto h
i:G=F
goto j
k:I=H
goto l
m:h=int32(uint32(B)>>1)
goto n
o:O=6
R=L<<(uint(O)%32)
S=N<<(uint(O)%32)
goto t
p:aj=0-int64(uint64(128-v)>>8)
goto q
r:ak=0-int64(uint64(128-w)>>8)
goto s
u:V=s
goto v
w:l=T
goto x
y:Y=t
goto z
A:n=W
goto B
C:Fn26783(m,aa,u,h,d,c,e+8)
a=m.M
goto D
E:aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aH+l5*56)+uint32(_consts[132]))
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,l3,h,d)
a=m.M
aK=m.ExcPending
if aK==0{p=aJ
goto b
}
a:return 0
d:aQ=int32(*_i16(a,uint32(b)+30))
aR=int32(*_i16(a,uint32(b)+28))
aS= *_i32(a,uint32(r+l5*56)+uint32(_consts[132]))
aT=m.T0[aS].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,l3,aQ+(ah+i*aR),i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
p=aT
goto b
}
func Fn30408(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,E,F,G,H,I,f,g,h,i,j,e,k,l,n,o int32
var J,K,L,N,O,P,Q,R,S,T,p,q,r,s,t,c int32
var u,U,V,v,w,x,W,X,Y,Z,aa,ab,ac,ad,y,z int32
var A,B,C,ae,af,ag,ah,ai,b,aj,ak,al,D,am,an,ao int32
d=l2+l3
if 14<=uint32(l2){goto e
}
if uint32(l2)<6{goto a
}
ae=int32(*_u8(a,uint32(l1)))
if ae!=74{goto a
}
c:af=int32(*_u8(a,uint32(l1)+1))
if af!=70{goto a
}
ag=int32(*_u8(a,uint32(l1)+2))
if ag!=88{goto a
}
ah=int32(*_u8(a,uint32(l1)+3))
if ah!=88{goto a
}
ai=int32(*_u8(a,uint32(l1)+4))
if ai!=0{goto a
}
b= *_i32(a,uint32(l0))
aj=int32(*_u8(a,uint32(l1)+5))
switch aj-16{case 0:goto f
case 1:goto g
default:case 3:goto h
}
*_i32(a,uint32(b)+20)=89
ak=int32(*_u8(a,uint32(l1)+5))
*_i32(a,uint32(b)+24)=ak
al= *_i32(a,uint32(l0))
*_i32(a,uint32(al)+28)=d
b:am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+4)
m.T0[an].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
i:return
a:D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+24)=d
*_i32(a,uint32(D)+20)=77
goto b
e:E=int32(*_u8(a,uint32(l1)))
if E!=74{goto a
}
F=int32(*_u8(a,uint32(l1)+1))
if F!=70{goto c
}
G=int32(*_u8(a,uint32(l1)+2))
if G!=73{goto c
}
H=int32(*_u8(a,uint32(l1)+3))
if H!=70{goto c
}
I=int32(*_u8(a,uint32(l1)+4))
if I!=0{goto c
}
f=1
*_i32(a,uint32(l0)+280)=f
g=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(l0)+284)=uint8(g)
h=int32(*_u8(a,uint32(l1)+6))
*_u8(a,uint32(l0)+285)=uint8(h)
i=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+286)=uint8(i)
j=int32(*_u16(a,uint32(l1)+8))
e=8
k=j<<(uint(e)%32)|int32(uint32(j)>>(uint(e)%32))
*_u16(a,uint32(l0)+288)=uint16(k)
l=int32(*_u16(a,uint32(l1)+10))
n=l<<(uint(e)%32)|int32(uint32(l)>>(uint(e)%32))
*_u16(a,uint32(l0)+290)=uint16(n)
if g!=f{goto j
}
p=h
q=k
r=n
s=i
t=f
k:c= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+40)=s
u=65535
*_i32(a,uint32(c)+36)=r&u
*_i32(a,uint32(c)+32)=q&u
*_i32(a,uint32(c)+28)=p&255
*_i32(a,uint32(c)+24)=t
*_i32(a,uint32(c)+20)=87
U= *_i32(a,uint32(c)+4)
m.T0[U].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
V=m.ExcPending
if V!=0{goto d
}
v=int32(*_u8(a,uint32(l1)+13))
w=int32(*_u8(a,uint32(l1)+12))
if v|w!=0{goto l
}
y=v
z=w
m:A=d-14
B=255
if A==z&B*(y&B)*3{goto i
}
C= *_i32(a,uint32(l0))
*_i32(a,uint32(C)+24)=A
*_i32(a,uint32(C)+20)=88
goto b
j:o= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+24)=g
*_i32(a,uint32(o)+20)=119
J= *_i32(a,uint32(l0))
K=int32(*_u8(a,uint32(l0)+285))
*_i32(a,uint32(J)+28)=K
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
O=m.ExcPending
if O==0{P=int32(*_u8(a,uint32(l0)+284))
Q=int32(*_u8(a,uint32(l0)+286))
R=int32(*_u16(a,uint32(l0)+290))
S=int32(*_u16(a,uint32(l0)+288))
T=int32(*_u8(a,uint32(l0)+285))
p=T
q=S
r=R
s=Q
t=P
goto k
}
d:return
l:x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=90
W=int32(*_u8(a,uint32(l1)+12))
*_i32(a,uint32(x)+24)=W
X= *_i32(a,uint32(l0))
Y=int32(*_u8(a,uint32(l1)+13))
*_i32(a,uint32(X)+28)=Y
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
ac=int32(*_u8(a,uint32(l1)+12))
ad=int32(*_u8(a,uint32(l1)+13))
y=ad
z=ac
goto m
h: *_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=110
goto b
g: *_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=109
goto b
f: *_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=108
goto b
}
func Fn30549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var B,ak,C,al,D,am,E,F,G,q,r,c,g,H,I,J int32
var K,L,N,h,i,j,s,t,O,an,d,P,ao,ap,Q,aq int32
var ar,e,as,k,u,at,b,l,au,n,av,R,v,aw,S,ax int32
var T,ay,f,w,az,aA,aB,x,aC,aD,aE,U,V,y,W,X int32
var Y,aF,Z,aa,o,p,ab,ac,ad,aG,ae,af,aH,aI,ag,aJ int32
var aK,aL,ah,z,aM,ai,aN,aj,aO,A,aP,aQ,aR int32
B=l2<<2
ak= *_i32(a,uint32(l1)+8)
C= *_i32(a,uint32(B+ak))
al= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(al+B))
am= *_i32(a,uint32(l1))
E=am+l2<<3
F= *_i32(a,uint32(E)+4)
G= *_i32(a,uint32(E))
q= *_i32(a,uint32(l3)+4)
r= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
H= *_i32(a,uint32(g)+52)
I= *_i32(a,uint32(g)+48)
J= *_i32(a,uint32(g)+44)
K= *_i32(a,uint32(g)+40)
L= *_i32(a,uint32(l0)+112)
N=int32(uint32(L)>>1)
if N!=0{h=0
i=F
j=G
s=C
t=D
O=N
for{an=int32(*_u8(a,uint32(t)))
d=2
P=an<<(uint(d)%32)
ao= *_i32(a,uint32(J+P))
ap=int32(*_u8(a,uint32(s)))
Q=ap<<(uint(d)%32)
aq= *_i32(a,uint32(I+Q))
ar= *_i32(a,uint32(P+H))
e=h+r
as= *_i32(a,uint32(Q+K))
k=c+as
u=int32(*_u8(a,uint32(j)))
at=int32(*_u8(a,uint32(k+u)))
*_u8(a,uint32(e+d))=uint8(at)
b=1
l=c+(aq+ar)>>16
au=int32(*_u8(a,uint32(u+l)))
*_u8(a,uint32(e+b))=uint8(au)
n=ao+c
av=int32(*_u8(a,uint32(u+n)))
*_u8(a,uint32(e))=uint8(av)
R=5
v=int32(*_u8(a,uint32(j+b)))
aw=int32(*_u8(a,uint32(k+v)))
*_u8(a,uint32(e+R))=uint8(aw)
S=4
ax=int32(*_u8(a,uint32(v+l)))
*_u8(a,uint32(e+S))=uint8(ax)
T=3
ay=int32(*_u8(a,uint32(v+n)))
*_u8(a,uint32(e+T))=uint8(ay)
f=h+q
w=int32(*_u8(a,uint32(i)))
az=int32(*_u8(a,uint32(k+w)))
*_u8(a,uint32(f+d))=uint8(az)
aA=int32(*_u8(a,uint32(w+l)))
*_u8(a,uint32(f+b))=uint8(aA)
aB=int32(*_u8(a,uint32(w+n)))
*_u8(a,uint32(f))=uint8(aB)
x=int32(*_u8(a,uint32(i+b)))
aC=int32(*_u8(a,uint32(k+x)))
*_u8(a,uint32(f+R))=uint8(aC)
aD=int32(*_u8(a,uint32(x+l)))
*_u8(a,uint32(f+S))=uint8(aD)
aE=int32(*_u8(a,uint32(x+n)))
*_u8(a,uint32(f+T))=uint8(aE)
U=i+d
V=j+d
y=h+6
W=s+b
X=t+b
Y=O-b
if Y!=0{h=y
i=U
j=V
s=W
t=X
O=Y
continue
}
break
break
}
aF= *_i32(a,uint32(l0)+112)
Z=U
aa=V
o=y+q
p=y+r
ab=W
ac=X
ad=aF
}else{Z=F
aa=G
o=q
p=r
ab=C
ac=D
ad=L
}
if ad&1!=0{aG=int32(*_u8(a,uint32(ac)))
ae=2
af=aG<<(uint(ae)%32)
aH= *_i32(a,uint32(J+af))
aI=int32(*_u8(a,uint32(ab)))
ag=aI<<(uint(ae)%32)
aJ= *_i32(a,uint32(I+ag))
aK= *_i32(a,uint32(af+H))
aL= *_i32(a,uint32(ag+K))
ah=c+aL
z=int32(*_u8(a,uint32(aa)))
aM=int32(*_u8(a,uint32(ah+z)))
*_u8(a,uint32(p)+2)=uint8(aM)
ai=c+(aK+aJ)>>16
aN=int32(*_u8(a,uint32(z+ai)))
*_u8(a,uint32(p)+1)=uint8(aN)
aj=aH+c
aO=int32(*_u8(a,uint32(z+aj)))
*_u8(a,uint32(p))=uint8(aO)
A=int32(*_u8(a,uint32(Z)))
aP=int32(*_u8(a,uint32(ah+A)))
*_u8(a,uint32(o)+2)=uint8(aP)
aQ=int32(*_u8(a,uint32(A+ai)))
*_u8(a,uint32(o)+1)=uint8(aQ)
aR=int32(*_u8(a,uint32(A+aj)))
*_u8(a,uint32(o))=uint8(aR)
}else{}
return
}
func Fn30712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,K,w,L,N,O,P,x,l,Q,e,j,c,R,n,S int32
var T,y,o,f,U,p,V,W,z,A,g,k,B,q,C,h int32
var X,D,Y,E,r,d,i,Z,s,aa,t,F,ab,G,ac,u int32
var H,ad,ae,af,ag,ah,ai,aj,v,I,ak,J,al int32
b= *_i32(a,uint32(l0)+364)
K= *_i32(a,uint32(l0)+200)
if K!=0{goto g
}
h:l= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(l0)+248)
e= *_i32(a,uint32(l0)+320)
if e<=0{g=e
k=e
goto b
}
j=e<<2+25722816
c=e
i:R= *_i32(a,uint32(j))
n=int32(*_i16(a,uint32(l+R<<1)))
if 0<=n{goto j
}
T= *_i32(a,uint32(l0)+328)
if int32(uint32(0-n)>>(uint(T)%32))!=0{goto d
}
k:y=1
if y<c{j=j-4
c=c-y
goto i
}
A=0
l:g=A
k=0
b:B= *_i32(a,uint32(Q)+24)
q= *_i32(a,uint32(l0)+316)
if q<=g{goto m
}
v=q
I=e
n:if v<=I{goto o
}
e:return 1
g:w= *_i32(a,uint32(b)+76)
if w!=0{goto p
}
L= *_i32(a,uint32(b)+80)
Fn30714(m,l0,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=(O+1)&7
P= *_i32(a,uint32(l0)+200)
x=P
q: *_i32(a,uint32(b)+76)=x-1
goto h
p:x=w
goto q
a:return 0
d:o=j
f=c
r:U= *_i32(a,uint32(o))
p=int32(*_i16(a,uint32(l+U<<1)))
if 0<=p{goto s
}
W= *_i32(a,uint32(l0)+324)
if int32(uint32(0-p)>>(uint(W)%32))!=0{g=c
k=f
goto b
}
t:z=1
if z<f{o=o-4
f=f-z
goto r
}
A=c
goto l
j:S= *_i32(a,uint32(l0)+328)
if int32(uint32(n)>>(uint(S)%32))==0{goto k
}
goto d
s:V= *_i32(a,uint32(l0)+324)
if int32(uint32(p)>>(uint(V)%32))==0{goto t
}
g=c
k=f
goto b
m:C=b+212
h=q
u:X= *_i32(a,uint32(b+B<<2+148))
D=X+h*3
if k<h{goto v
}
w:E=2
r=h<<(uint(E)%32)+25722816
d=D-E
i=h
x:Z= *_i32(a,uint32(r))
s=int32(*_i16(a,uint32(l+Z<<1)))
if 0<=s{goto y
}
G=0
ac= *_i32(a,uint32(l0)+328)
u=int32(uint32(G-s)>>(uint(ac)%32))
if u==G{goto f
}
if u!=1{goto z
}
Fn30715(m,l0,d,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn30715(m,l0,C,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:if i<g{h=i+1
goto u
}
aj= *_i32(a,uint32(l0)+320)
v=i+1
I=aj
goto n
v:Fn30715(m,l0,D-3,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto w
A:Fn30715(m,l0,d,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn30715(m,l0,C,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
f:Fn30715(m,l0,d,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
r=r+4
d=d+3
i=i+1
goto x
y:aa= *_i32(a,uint32(l0)+328)
t=int32(uint32(s)>>(uint(aa)%32))
if t==0{goto f
}
if t==1{goto A
}
F=1
Fn30715(m,l0,d+F,t&F)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
z:H=1
Fn30715(m,l0,d+H,u&H)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
o:ak= *_i32(a,uint32(b+B<<2+148))
J=3
Fn30715(m,l0,ak+v*J-J,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
goto e
}
func Fn30929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,k,D,q,ah,ai,aj,e,E,r,l,c,s,F,G,b int32
var d,H,I,J,n,o,K,L,N,t,O,P,Q,R,u,S int32
var v,w,T,U,x,V,W,h,i,X,ak,j,y,al,am,an int32
var z,Y,Z,A,B,C,aa,ao,ab,ac,ad,f,g,ae,af,ap int32
var p int32
ag=m.G0
k=ag-16
m.G0=k
D= *_i32(a,uint32(l0)+28)
if l2!=0{goto e
}
f:q=0
ah=Fn30786(m,D,4,q,l1,q,k+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto d
}
aj= *_i32(a,uint32(k)+12)
if aj!=0{p=q
goto b
}
e=ah
g:E= *_i32(a,uint32(l0)+32)
if l1!=0{goto h
}
ae=E
i: *_i32(a,uint32(l0)+32)=ae
p=e
b:m.G0=k+16
return p
e:if uint32(l1)<=uint32(l3){e=l2
goto g
}
goto f
d:return 0
c:af=0
if l2==e{p=af
goto b
}
Fn30730(m,D,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
p=af
goto b
h:r= *_i32(a,uint32(l0)+36)
l=E
c=0
j:if uint32(r)<=uint32(l){goto c
}
s=int32(*_i8(a,uint32(l)))
F=s&63
G=l1-c
if uint32(F)<uint32(G){goto k
}
b=G
l:d=l+1
if s<0{goto m
}
if 64<=uint32(s){goto n
}
if uint32(r-d)<uint32(b){goto c
}
if b==0{f=d
g=c
goto a
}
x=b&3
if uint32(b)<4{goto o
}
V=b& -4
W=c+V
h=d
i=e+c<<2
X=V
p:ak=int32(*_i8(a,uint32(h)))
j=16
*_i32(a,uint32(i))=ak<<(uint(j)%32)
y=4
al=int32(*_i8(a,uint32(h+1)))
*_i32(a,uint32(i+y))=al<<(uint(j)%32)
am=int32(*_i8(a,uint32(h+2)))
*_i32(a,uint32(i+8))=am<<(uint(j)%32)
an=int32(*_i8(a,uint32(h+3)))
*_i32(a,uint32(i+12))=an<<(uint(j)%32)
z=h+y
Y=X-y
if Y!=0{h=z
i=i+j
X=Y
goto p
}
if x==0{f=z
g=W
goto a
}
Z=z
A=W
q:B=Z
C=e+A<<2
aa=x
r:ao=int32(*_i8(a,uint32(B)))
*_i32(a,uint32(C))=ao<<16
ab=1
ac=B+ab
ad=aa-ab
if ad!=0{B=ac
C=C+4
aa=ad
goto r
}
f=ac
g=x+A
a:if uint32(g)<uint32(l1){l=f
c=g
goto j
}
ae=f
goto i
k:b=F+1
goto l
m:if b==0{f=d
g=c
goto a
}
H=b<<2
if H!=0{goto s
}
t:f=d
g=b+c
goto a
s:base.MemoryFill(m,e+c<<2,int32(0),H)
goto t
n:if uint32(r-d)<uint32(b<<1){goto c
}
if b==0{f=d
g=c
goto a
}
if b==1{goto u
}
I=b& -2
J=c+I
n=d
o=e+c<<2
K=I
v:L=int32(*_u16(a,uint32(n)))
N=24
t=8
O=16711680
*_i32(a,uint32(o))=L<<(uint(N)%32)|L<<(uint(t)%32)&O
P=4
Q=2
R=int32(*_u16(a,uint32(n+Q)))
*_i32(a,uint32(o+P))=R<<(uint(N)%32)|R<<(uint(t)%32)&O
u=n+P
S=K-Q
if S!=0{n=u
o=o+t
K=S
goto v
}
if b&1==0{f=u
g=J
goto a
}
v=u
w=J
w:T=2
U=int32(*_u16(a,uint32(v)))
*_i32(a,uint32(e+w<<(uint(T)%32)))=U<<24|U<<8&16711680
f=v+T
g=w+1
goto a
u:v=d
w=c
goto w
o:Z=d
A=c
goto q
}
func Fn31067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,d,b,O,t,v,P,c,Q,w,k,l,x,R int32
var S,T,y,z,U,V,W,e,n,A,X,Y,Z,B,aa,ab int32
var ac,f,o,p,C,ad,ae,af,D,E,ag,ah,ai,g,q,F int32
var aj,ak,al,G,am,an,ao,h,u,r,H,ap,aq,ar,I,as int32
var at,au,i,av,aw,ax,ay,J,j,s int32
var az,aA,aB,aC int64
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
d=N-16
m.G0=d
b= *_i32(a,uint32(l0)+760)
*_i32(a,uint32(d)+12)=0
O=int32(*_u8(a,uint32(l0)+780))
if O!=0{s=6
goto g
}
t=0
if b==t{s=t
goto g
}
v= *_i32(a,uint32(b)+3088)
if v==0{goto i
}
J=t
j=v
j:az= *_i64(a,uint32(j)+24)
*_i64(a,uint32(l1)+24)=az
aA= *_i64(a,uint32(j)+16)
*_i64(a,uint32(l1)+16)=aA
aB= *_i64(a,uint32(j)+8)
*_i64(a,uint32(l1)+8)=aB
aC= *_i64(a,uint32(j))
*_i64(a,uint32(l1))=aC
s=J
g:m.G0=d+16
return s
h:base.Wasm_trap_unreachable()
for{}
i:P= *_i32(a,uint32(l0)+100)
c=Fn30775(m,P,32,d+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w= *_i32(a,uint32(d)+12)
if w!=0{s=w
goto g
}
k=0
l= *_i32(a,uint32(b)+1372)
if l==65535{e=k
goto b
}
if 391<=uint32(l){goto k
}
y=0
z= *_i32(a,uint32(b)+3080)
if z==y{e=y
goto b
}
U= *_i32(a,uint32(z)+20)
V=m.T0[U].(func(*base.Module,int32)int32)(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=V
b: *_i32(a,uint32(c))=e
n= *_i32(a,uint32(b)+1376)
if n==65535{f=k
goto c
}
if 391<=uint32(n){goto l
}
B= *_i32(a,uint32(b)+3080)
if B==0{f=k
goto c
}
aa= *_i32(a,uint32(B)+20)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,n)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=ab
c: *_i32(a,uint32(c)+4)=f
o=0
p= *_i32(a,uint32(b)+1384)
if p==65535{g=o
goto d
}
if 391<=uint32(p){goto m
}
D=0
E= *_i32(a,uint32(b)+3080)
if E==D{g=D
goto d
}
ag= *_i32(a,uint32(E)+20)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=ah
d: *_i32(a,uint32(c)+8)=g
q= *_i32(a,uint32(b)+1388)
if q==65535{h=o
goto e
}
if 391<=uint32(q){goto n
}
G= *_i32(a,uint32(b)+3080)
if G==0{h=o
goto e
}
am= *_i32(a,uint32(G)+20)
an=m.T0[am].(func(*base.Module,int32)int32)(m,q)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=an
e: *_i32(a,uint32(c)+12)=h
u=0
r= *_i32(a,uint32(b)+1392)
if r==65535{i=u
goto f
}
if 391<=uint32(r){goto o
}
I= *_i32(a,uint32(b)+3080)
if I==0{i=u
goto f
}
as= *_i32(a,uint32(I)+20)
at=m.T0[as].(func(*base.Module,int32)int32)(m,r)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i=at
f: *_i32(a,uint32(c)+16)=i
*_i32(a,uint32(b)+3088)=c
av= *_i32(a,uint32(b)+1400)
*_i32(a,uint32(c)+20)=av
aw=int32(*_u8(a,uint32(b)+1396))
*_u8(a,uint32(c)+24)=uint8(aw)
ax= *_i32(a,uint32(b)+1404)
*_i32(a,uint32(c)+26)=ax
ay= *_i32(a,uint32(d)+12)
J=ay
j=c
goto j
a:return 0
k:x=l-391
R= *_i32(a,uint32(b)+1356)
if uint32(R)<=uint32(x){e=0
goto b
}
S= *_i32(a,uint32(b)+1360)
T= *_i32(a,uint32(S+x<<2))
e=T
goto b
l:A=n-391
X= *_i32(a,uint32(b)+1356)
if uint32(X)<=uint32(A){f=k
goto c
}
Y= *_i32(a,uint32(b)+1360)
Z= *_i32(a,uint32(Y+A<<2))
f=Z
goto c
m:C=p-391
ad= *_i32(a,uint32(b)+1356)
if uint32(ad)<=uint32(C){g=0
goto d
}
ae= *_i32(a,uint32(b)+1360)
af= *_i32(a,uint32(ae+C<<2))
g=af
goto d
n:F=q-391
aj= *_i32(a,uint32(b)+1356)
if uint32(aj)<=uint32(F){h=o
goto e
}
ak= *_i32(a,uint32(b)+1360)
al= *_i32(a,uint32(ak+F<<2))
h=al
goto e
o:H=r-391
ap= *_i32(a,uint32(b)+1356)
if uint32(ap)<=uint32(H){i=u
goto f
}
aq= *_i32(a,uint32(b)+1360)
ar= *_i32(a,uint32(aq+H<<2))
i=ar
goto f
}
func Fn31306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var P,aA,aB,aC,t,aD,aE,c,Q,u,R,S,e,v,f,w int32
var T,U,V,W,x,g,d,h,y,X,aF,aG,aH,Y,z,A int32
var B,aI,C,Z,aJ,D,E,F,aK,G,aa,aL,aM,H,ab,ac int32
var b,aN,ad,aO,ae,aP,aQ,i,af,ag,ah,ai,I,aR,J,aj int32
var aS,K,L,N,aT,O,j,ak,k int32
var al,l,am,an,aU,ao,n,ap,aq,aV,ar,o,as,at,aW,au int64
var p,av,q,r,s,aX,aw,ax,aY,aZ,ay,a0,a1,az,a2 int64
P= *_i32(a,uint32(l0)+860)
if P!=0{goto g
}
aB= *_i32(a,uint32(l0)+856)
if uint32(l1)<uint32(aB){t=l1
goto c
}
return 6
c:aD= *_i32(a,uint32(l0)+852)
switch aD-1{case 0,1:goto h
case 2:goto i
default:k=2
}
a:return k
j:aC= *_i32(a,uint32(P+l1<<2))
t=aC
goto c
g:aA= *_i32(a,uint32(l0)+28)
if uint32(l1)<uint32(aA){goto j
}
return 6
d: *_i32(a,uint32(l2)+8)=ak
k=0
goto a
i:aL= *_i32(a,uint32(l0)+920)
aM= *_i32(a,uint32(l0)+844)
H= *_i32(a,uint32(aM+t<<2)+8)
ab=8
ac=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(H,ab)
if uint32(aL)<uint32(ac+4){goto k
}
b= *_i32(a,uint32(l0)+104)
aN= *_i32(a,uint32(l0)+916)
ad=Fn30803(m,b,aN+ac)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if ad!=0{k=ad
goto a
}
ae=Fn30819(m,b,4)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if ae!=0{k=ae
goto a
}
aQ= *_i32(a,uint32(b)+36)
i= *_i32(a,uint32(b)+32)
if uint32(i+1)<uint32(aQ){goto l
}
ah=0
ai=i
m: *_i32(a,uint32(b)+32)=ai
I=ah&65535
aR= *_i32(a,uint32(b)+36)
J= *_i32(a,uint32(b)+32)
if uint32(J+1)<uint32(aR){goto n
}
aj=J
o: *_i32(a,uint32(b)+32)=aj
Fn30821(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_u16(a,uint32(l2)+2)=uint16(I)
*_u16(a,uint32(l2))=uint16(I)
K=I<<6
L=int32(*_u16(a,uint32(l0)+178))
N=0
ar=base.I64_extend_i32_s(L)
aT=base.B2i32(L<N)
if L<N{goto p
}
o=ar
q:if o==0{goto r
}
as=base.I64_extend_i32_s(K)
if K<0{goto s
}
at=as
t:aW=base.I64_div_u_s(at<<16+int64(uint64(o)>>1),o)
O=base.I32_wrap_i64(aW)
u:if base.B2i32(K<0)^aT!=0{goto v
}
j=O
w: *_i32(a,uint32(l2)+4)=j
au=int64(*_i16(a,uint32(l0)+220))
p=base.I64_extend_i32_s(j)
av=au*p
q=63
r=32768
s=16
aX=int64(uint64(av+av>>(uint(q)%64)+r)>>(uint(s)%64))
*_u32(a,uint32(l2)+12)=uint32(aX)
aw=int64(*_i16(a,uint32(l0)+222))
ax=aw*p
aY=int64(uint64(ax+ax>>(uint(q)%64)+r)>>(uint(s)%64))
*_u32(a,uint32(l2)+16)=uint32(aY)
aZ=int64(*_u16(a,uint32(l0)+226))
ay=aZ*p
a0=int64(uint64(ay+ay>>(uint(q)%64)+r)>>(uint(s)%64))
*_u32(a,uint32(l2)+24)=uint32(a0)
a1=int64(*_i16(a,uint32(l0)+224))
az=(a1+(au-aw))*p
a2=int64(uint64(az+az>>(uint(q)%64)+r)>>(uint(s)%64))
*_u32(a,uint32(l2)+20)=uint32(a2)
ak=j
goto d
h:aE= *_i32(a,uint32(l0)+844)
c=aE+t*48
Q=int32(*_u8(a,uint32(c)+52))
*_u16(a,uint32(l2))=uint16(Q)
u=int32(*_u8(a,uint32(c)+53))
*_u16(a,uint32(l2)+2)=uint16(u)
R=int32(*_i8(a,uint32(c)+24))
S=6
e=R<<(uint(S)%32)
*_i32(a,uint32(l2)+12)=e
v=int32(*_i8(a,uint32(c)+25))
f=v<<(uint(S)%32)
*_i32(a,uint32(l2)+16)=f
w=int32(*_i8(a,uint32(c)+33))
if 0<v{goto x
}
if(v|R)&255!=0{d=f
h=e
goto e
}
T=int32(*_i8(a,uint32(c)+32))
if(T|w)&255!=0{goto y
}
W=u<<6
*_i32(a,uint32(l2)+12)=W
x=W
g=0
f: *_i32(a,uint32(l2)+16)=g
d=g
h=x
e:y=c+8
*_i32(a,uint32(l2)+20)=h-d
if d==h{goto z
}
A:aF=int32(*_i8(a,uint32(y)+23))
aG=int32(*_u8(a,uint32(y)+18))
aH=int32(*_i8(a,uint32(y)+22))
Y=6
*_i32(a,uint32(l2)+24)=(aF+(aG+aH))<<(uint(Y)%32)
z=Q<<(uint(Y)%32)
A=int32(*_u16(a,uint32(l0)+178))
B=0
al=base.I64_extend_i32_s(A)
aI=base.B2i32(A<B)
if A<B{goto B
}
l=al
C:if l==0{goto D
}
am=base.I64_extend_i32_s(z)
if z<0{goto E
}
an=am
F:aU=base.I64_div_u_s(an<<16+int64(uint64(l)>>1),l)
C=base.I32_wrap_i64(aU)
G:if base.B2i32(z<0)^aI!=0{goto H
}
Z=C
I: *_i32(a,uint32(l2)+4)=Z
aJ=int32(*_u16(a,uint32(l2)+2))
D=aJ<<6
E=int32(*_u16(a,uint32(l0)+178))
F=0
ao=base.I64_extend_i32_s(E)
aK=base.B2i32(E<F)
if E<F{goto J
}
n=ao
K:if n==0{goto L
}
ap=base.I64_extend_i32_s(D)
if D<0{goto M
}
aq=ap
N:aV=base.I64_div_u_s(aq<<16+int64(uint64(n)>>1),n)
G=base.I32_wrap_i64(aV)
O:if base.B2i32(D<0)^aK!=0{goto P
}
aa=G
Q:ak=aa
goto d
x:if 0<=w{d=f
h=e
goto e
}
x=e
g=0-f
goto f
y:U=6
V=T<<(uint(U)%32)
*_i32(a,uint32(l2)+12)=V
x=V
g=w<<(uint(U)%32)
goto f
z:X=u<<6
*_i32(a,uint32(l2)+20)=X
*_i32(a,uint32(l2)+16)=d-X
goto A
B:l=0-al
goto C
D:C=2147483647
goto G
E:an=0-am
goto F
H:Z=B-C
goto I
J:n=0-ao
goto K
L:G=2147483647
goto O
M:aq=0-ap
goto N
P:aa=F-G
goto Q
k:return 3
b:return 0
l:af=int32(*_u16(a,uint32(i)))
ag=8
ah=af<<(uint(ag)%32)|int32(uint32(af)>>(uint(ag)%32))
ai=i+2
goto m
n:aj=J+2
goto o
p:o=0-ar
goto q
r:O=2147483647
goto u
s:at=0-as
goto t
v:j=N-O
goto w
}
func Fn31625(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,aF,e,H,aG,I,aH,aI,t,f,J,K,L,N,O int32
var l,n,o,P,aJ,aK,Q,R,u,aL,aM,S,T,v,w,x int32
var U,V,W,X,y,Y,Z,aN,aO,aa,g,h,b,ab,ac,ad int32
var ae,z,A,af,ag,aP,ah,ai,aj,ak,al,am,an,B,C,D int32
var ao,i,j,ap,aQ,aq,p,E,aR,q,ar,as,aS,at,au,aT int32
var av,aw,ax,ay,az,r,k,aU,aA,aB,s,aV,F,G,aW,aC int32
var aD,aE int32
_=aF
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
aF=base.B2i32(d<c)
if d<c{goto f
}
e=d
g:H=e+1
aG= *_i32(a,uint32(l2)+4)
if aG<=e{goto h
}
i:aI= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=H
t= *_i32(a,uint32(l2)+12)
if c<d{goto j
}
f=d
k:if f<=0{goto l
}
K= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l1)+12)
N=0
if f!=1{goto m
}
X=N
y=t
Y=K
Z=L
n:aN= *_i32(a,uint32(Z))
aO= *_i32(a,uint32(Y))
aa=aN+(aO+X)
*_i32(a,uint32(y))=aa&268435455
g=int32(uint32(aa)>>28)
h=y+4
b=f
b:if c==d{r=g
k=h
goto a
}
if e<=b{r=g
k=h
goto a
}
if d<c{goto o
}
ab=l1
p:ac= *_i32(a,uint32(ab)+12)
ad=(e-b)&3
if ad==0{goto q
}
ae=g
z=h
A=ac+b<<2
af=b
ag=ad
r:aP= *_i32(a,uint32(A))
ah=aP+ae
*_i32(a,uint32(z))=ah&268435455
ai=4
aj=1
ak=af+aj
al=z+ai
am=int32(uint32(ah)>>28)
an=ag-aj
if an!=0{ae=am
z=al
A=A+ai
af=ak
ag=an
goto r
}
B=am
C=al
D=ak
s:if 4294967292<uint32(b-e){r=B
k=C
goto a
}
ao=B
i=C
j=ac+D<<2
ap=e-D
t:aQ= *_i32(a,uint32(j))
aq=aQ+ao
p=268435455
*_i32(a,uint32(i))=aq&p
E=4
aR= *_i32(a,uint32(j+E))
q=28
ar=aR+int32(uint32(aq)>>(uint(q)%32))
*_i32(a,uint32(i+E))=ar&p
as=8
aS= *_i32(a,uint32(j+as))
at=aS+int32(uint32(ar)>>(uint(q)%32))
*_i32(a,uint32(i+as))=at&p
au=12
aT= *_i32(a,uint32(j+au))
av=aT+int32(uint32(at)>>(uint(q)%32))
*_i32(a,uint32(i+au))=av&p
aw=int32(uint32(av)>>(uint(q)%32))
ax=16
ay=i+ax
az=ap-E
if az!=0{ao=aw
i=ay
j=j+ax
ap=az
goto t
}
r=aw
k=ay
a: *_i32(a,uint32(k))=r
aU= *_i32(a,uint32(l2))
aA=aI-aU
if aA<=0{goto c
}
aB=aA<<2
if aB==0{goto c
}
base.MemoryFill(m,k+4,int32(0),aB)
c:s= *_i32(a,uint32(l2))
if 0<s{goto u
}
if s!=0{goto d
}
e: *_i32(a,uint32(l2)+8)=0
d:aE=0
v:return aE
f:e=c
goto g
h:I=Fn31607(m,l2,H)
a=m.M
aH=m.ExcPending
if aH!=0{goto w
}
if I!=0{aE=I
goto v
}
goto i
w:return 0
j:f=c
goto k
l:J=0
g=J
h=t
b=J
goto b
m:O=N
l=t
n=K
o=L
P=f&2147483646
x:aJ= *_i32(a,uint32(o))
aK= *_i32(a,uint32(n))
Q=aJ+(aK+O)
R=268435455
*_i32(a,uint32(l))=Q&R
u=4
aL= *_i32(a,uint32(o+u))
aM= *_i32(a,uint32(n+u))
S=28
T=aL+(aM+int32(uint32(Q)>>(uint(S)%32)))
*_i32(a,uint32(l+u))=T&R
v=int32(uint32(T)>>(uint(S)%32))
w=8
x=l+w
U=o+w
V=n+w
W=P-2
if W!=0{O=v
l=x
n=V
o=U
P=W
goto x
}
if f&1==0{g=v
h=x
b=f
goto b
}
X=v
y=x
Y=V
Z=U
goto n
o:ab=l0
goto p
q:B=g
C=h
D=b
goto s
u:aV= *_i32(a,uint32(l2)+12)
F=aV+s<<2-4
G=s+1
y:aW= *_i32(a,uint32(F))
if aW!=0{goto d
}
*_i32(a,uint32(l2))=G-2
aC=1
aD=G-aC
if aC<aD{F=F-4
G=aD
goto y
}
goto e
goto e
}
func Fn31773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var F,b,G,h,H,I,p,J,K,L,q,N,O,P,i,j int32
var Q,c,r,e,R,S,T,U,d,V,W,f,k,s,X,Y int32
var t,Z,aa,ab,ac,u,ad,ae,v,g,af,w,l,x,ag,ah int32
var ai,aj,ak,al,n int32
var y int64
var o,z,A,B,C,D,E float64
F=m.G0
b=F-16
m.G0=b
y=0
*_i64(a,uint32(l0)+8)=y
*_i64(a,uint32(l0))=y
G= *_i32(a,uint32(l4))
if 0<G{goto a
}
h=Fn31776(m,l1,l2,l4)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l4))
if 0<I{goto a
}
if l3<h{goto e
}
q=l2+1
*_i32(a,uint32(b+8))=q
if 0^base.B2i32(q<l2)!=0{goto f
}
N= *_i32(a,uint32(b)+8)
O=Fn31776(m,l1,N,l4)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
i=O
j=h
g:if base.B2i32(l3<i)&base.B2i32(j<=l3)==0{goto h
}
Q= *_i32(a,uint32(l4))
if 0<Q{goto a
}
c= *_i32(a,uint32(l1))
r=1
e=Fn31771(m,c,base.F64_convert_i32_s(j+r),r,l4)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S=Fn31771(m,c,base.F64_convert_i32_s(i+1),0,l4)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(l4))
if 0<U{goto a
}
d=Fn31771(m,c,base.F64_convert_i32_s(l3+1),0,l4)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(l0)+8)=d
W= *_i32(a,uint32(l4))
if 0<W{goto a
}
o= *(*float64)(unsafe.Add(a,_consts[133]))
z=base.F64_div(base.F64_convert_i32_s(d-e),o)
if base.F64_ge(z,float64(0))!=0{goto i
}
A=float64(-0.5)
j:f=base.I32_trunc_sat_f64_s(base.F64_add(z,A))
*_i32(a,uint32(l0))=f
B=base.F64_div(base.F64_convert_i32_s(S-e),o)
if base.F64_ge(B,float64(0))!=0{goto k
}
C=float64(-0.5)
l:k=base.I32_trunc_sat_f64_s(base.F64_add(B,C))
*_u8(a,uint32(l0)+13)=uint8(base.B2i32(k==12))
s=Fn31772(m,l1,l2,l4)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(l4))
if 0<Y{goto a
}
if l3<s{goto m
}
u=s
n:if k!=12{g=f
goto c
}
ad=Fn31778(m,c,e,d,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{g=f
goto c
}
v=f-1
*_i32(a,uint32(l0))=v
g=v
c:af= *_i32(a,uint32(l4))
if 0<af{goto a
}
if g<=0{goto o
}
p:w=0
D=base.F64_div(base.F64_convert_i32_s(d-u),o)
if base.F64_ge(D,float64(0))!=0{goto q
}
E=float64(-0.5)
r:l=base.I32_trunc_sat_f64_s(base.F64_add(D,E))
if l<0{goto s
}
x=l
t: *_i32(a,uint32(l0)+4)=x
if k!=12{n=w
goto d
}
ag=Fn31777(m,c,d,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag==0{n=w
goto d
}
ai=Fn31771(m,c,base.F64_convert_i32_s(d-25),0,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak=Fn31778(m,c,e,ai,l4)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
n=base.B2i32(ak==0)
d: *_u8(a,uint32(l0)+12)=uint8(n)
a:m.G0=b+16
return
b:return
f: *_i32(a,uint32(l4))=1
goto a
e:p=l2+ -1
*_i32(a,uint32(b+12))=p
if 1^base.B2i32(p<l2)!=0{*_i32(a,uint32(l4))=1
goto a
}
J= *_i32(a,uint32(b)+12)
K=Fn31776(m,l1,J,l4)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
i=h
j=K
goto g
h: *_i32(a,uint32(l4))=1
goto a
i:A=float64(0.5)
goto j
k:C=float64(0.5)
goto l
m:t=l2+ -1
*_i32(a,uint32(b+4))=t
if 1^base.B2i32(t<l2)!=0{goto u
}
Z= *_i32(a,uint32(b)+4)
aa=Fn31772(m,l1,Z,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
ac= *_i32(a,uint32(l4))
if 0<ac{goto a
}
u=aa
goto n
u: *_i32(a,uint32(l4))=1
goto a
o: *_i32(a,uint32(l0))=g+12
goto p
q:E=float64(0.5)
goto r
s:x=l+12
goto t
}
func Fn32222(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,I,J,K,b,L,N,O,P,Q,R,S,T,U,V,W int32
var c,X,l,f,g,Y,Z,aa,ab,ac,n,ad,ae,h,o,af int32
var ag,p,ah,q,r,s,ai,t,j,aj,ak,u,al,d,e,am int32
var an,ao,v,ap,aq,ar,w,as,x,y,z,A,B,C,D,E int32
var k,F,at,au int32
var av,aw,ax,ay,az,G,H int64
i=0
I=m.G0
J=m.G4
if I-J<65536{goto e
}
K=m.G0
b=K-16
m.G0=b
L= *_i32(a,uint32(l2))
if 0<L{goto b
}
N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+236)
P=m.T0[O].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if R==0{goto f
}
g:W= *_i32(a,uint32(l2))
if 0<W{goto b
}
aw= *(*int64)(unsafe.Add(a,_consts[135]))
c=l1-P
if base.I64_extend_i32_s(c)<aw{goto h
}
l=1
f=base.I32_wrap_i64(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_add(base.F64_convert_i32_s(c),float64(-460322.55)),float64(354.3672)),float64(1300)),float64(-1))))
i:if l<=0{d=f
e=i
goto d
}
g=f+1
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+228)
ax=m.T0[Z].(func(*base.Module,int32,int32,int32)int64)(m,l0,g,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+240)
n=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l2))
if 0<ae{goto b
}
h=c-base.I32_wrap_i64(ax)+1
if h==n{goto j
}
if n<=h{l=h
f=g
goto i
}
o=f+1
af= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(af)+164)
p=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,0,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if h<=p{d=o
e=i
goto d
}
q=h
r=i
s=p
k:ai= *_i32(a,uint32(l2))
if 0<ai{goto b
}
t=q-s
j=r+1
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj)+164)
u=m.T0[ak].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,j,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if u<t{q=t
r=j
s=u
goto k
}
d=o
e=j
d:am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+232)
ay=m.T0[an].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,d,e,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v=base.I32_wrap_i64(ay)
*_i32(a,uint32(b)+12)=v
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+232)
az=m.T0[aq].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,d,0,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
w=base.I32_wrap_i64(az)
*_i32(a,uint32(b)+8)=w
as= *_i32(a,uint32(l2))
if 0<as{goto b
}
G=base.I64_extend_i32_s(int32(-1))*base.I64_extend_i32_s(v)
*_u32(a,uint32(b+12))=uint32(G)
if uint64(G-2147483648)<18446744069414584320{goto c
}
x= *_i32(a,uint32(b)+12)
y=x+c
*_i32(a,uint32(b+12))=y
if base.B2i32(c<0)^base.B2i32(y<x)!=0{goto c
}
z= *_i32(a,uint32(b)+12)
A=z+1
*_i32(a,uint32(b+12))=A
if 0^base.B2i32(A<z)!=0{goto c
}
H=base.I64_extend_i32_s(int32(-1))*base.I64_extend_i32_s(w)
*_u32(a,uint32(b+8))=uint32(H)
if uint64(H-2147483648)<18446744069414584320{goto c
}
B= *_i32(a,uint32(b)+8)
C=B+c
*_i32(a,uint32(b+8))=C
if base.B2i32(c<0)^base.B2i32(C<B)!=0{goto c
}
D= *_i32(a,uint32(b)+8)
E=D+1
*_i32(a,uint32(b+8))=E
if 0^base.B2i32(E<D)==0{goto l
}
c: *_i32(a,uint32(l2))=1
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+228)
av=m.T0[T].(func(*base.Module,int32,int32,int32)int64)(m,l0,1300,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=1
*(*uint8)(unsafe.Add(a,_consts[134]))=uint8(V)
*(*int64)(unsafe.Add(a,_consts[135]))=av
goto g
h:Fn32211(m,l0,l1,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
j:d=f+1
e=11
goto d
l:k=1
*_u8(a,uint32(l0)+100)=uint8(k)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=d
*_u8(a,uint32(l0)+119)=uint8(k)
*_i32(a,uint32(l0)+80)=d
F=257
*_u16(a,uint32(l0)+101)=uint16(F)
*_i32(a,uint32(l0)+12)=e
*_u8(a,uint32(l0)+123)=uint8(k)
*_i32(a,uint32(l0)+96)=e
at= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=at
*_u16(a,uint32(l0)+105)=uint16(F)
au= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=au
goto b
}
func Fn33080(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ba,bb,bc,b,bd,X,e,c,be,Y,bf,bg,t,i,u,j int32
var bh,bi,v,bj,k,Z,aa,w,ab,ac,ad,ae,af,ag,d,x int32
var ah,bk,ai,y,aj,ak,h,al,z,am,l,bl,bm,A,bn,n int32
var an,ao,B,ap,aq,ar,as,at,au,o,av,bo,bp,aw,ax,C int32
var ay,bq,f,br,az,D,p,aA,aB,E,aC,F,aD,G,H,bs int32
var bt,I,bu,aE,aF,bv,bw,bx,by,aG,aH,aI,aJ,J,aK,aL int32
var bz,bA,K,bB,aM,aN,bC,bD,bE,bF,L,bG,g,bH,aO,N int32
var q,O,aP,aQ,aR,P,aS,Q,R,bI,bJ,S,bK,aT,aU,bL int32
var bM,bN,bO,bP,aV,aW,bQ,aX,aY,T,U,r,bR,aZ,bS,bT int32
var bU,s,bV,a0,bW,bX,bY int32
var a1,V,W,a2,a3,a4,a5,a6,a7 int64
var a8,a9 float64
_,_,_,_,_,_,_,_,_=bf,bs,bv,bx,bC,bE,bI,bL,bN
ba=m.G0
bb=m.G4
if ba-bb<65536{goto g
}
bc=m.G0
b=bc+ -64
m.G0=b
bd= *_i32(a,uint32(l0)+24)
X=int32(*_i16(a,uint32(l0)+20))
if X<0{goto h
}
e=X>>5
i:c=l0+16
be= *_i32(a,uint32(l0)+92)
if be==0{goto j
}
t= -1
i=e&(e>>31)
u=e-i
j=int32(*_i16(a,uint32(c)+4))
if j&1!=0{d=t
goto b
}
bh=int32(*(*uint16)(unsafe.Add(a,_consts[136])))
if bh==0{d=t
goto b
}
bi= *_i32(a,uint32(c)+16)
if j&2!=0{goto k
}
v=bi
l:bj= *_i32(a,uint32(c)+8)
if j<0{goto m
}
k=j>>5
n:if i<k{goto o
}
Z=k
p:aa=0
if aa<=i{goto q
}
w=aa
r:ab=k-w
if u<ab{goto s
}
ac=ab
t:ad=0
if ad<=u{goto u
}
ae=ad
v:af=Fn35764(m,v+w<<1,ae,25873850,t)
a=m.M
if af!=0{goto w
}
ag= -1
x:d=ag
b:x=int32(*_i16(a,uint32(l0)+20))
ah=x>>5
if d<0{goto y
}
ai= *_i32(a,uint32(l0)+24)
if x<0{goto z
}
y=ah
A:if d<y{goto B
}
aj=y
C:ak=ai
h=aj
D:if x<0{goto E
}
al=ah
F:z=al-h
am= -1
l=int32(*_i16(a,uint32(c)+4))
if l&1!=0{o=am
goto c
}
bl=int32(*(*uint16)(unsafe.Add(a,_consts[137])))
if bl==0{o=am
goto c
}
bm= *_i32(a,uint32(c)+16)
if l&2!=0{goto G
}
A=bm
H:bn= *_i32(a,uint32(c)+8)
if l<0{goto I
}
n=l>>5
J:if h<n{goto K
}
an=n
L:ao=0
if ao<=h{goto M
}
B=ao
N:ap=n-B
if z<ap{goto O
}
aq=ap
P:ar=0
if ar<=z{goto Q
}
as=ar
R:at=Fn35764(m,A+B<<1,as,25873856,-1)
a=m.M
if at!=0{goto S
}
au= -1
T:o=au
c:av=int32(*_i16(a,uint32(l2)+4))
bo= *_i32(a,uint32(l2)+8)
bp= *_i32(a,uint32(l0)+24)
aw=int32(*_i16(a,uint32(l0)+20))
if aw<0{goto U
}
ax=aw>>5
V:if o<ax-1{goto W
}
X:aG=0
aH= *_i32(a,uint32(l0)+8)
aI=int32(*_u16(a,uint32(l0)+12))
if aH==aG{goto Y
}
a1=base.I64_extend_i32_u(aH)
if aI&1!=0{goto Z
}
V=1
aa:aJ=int32(uint32(aI)>>1)
if aJ!=0{goto ab
}
a6=V
ac:a7=a6
ad:a8=base.F64_convert_i64_u(a7)
if base.F64_ge(l1,float64(0))==0{goto d
}
if base.F64_lt(l1,float64(1))==0{goto d
}
a9=base.F64_floor(base.F64_add(base.F64_mul(l1,a8),float64(0.5)))
ae:if av<aG{goto af
}
aL=av>>5
ag:bz= *_i32(a,uint32(l0)+92)
Fn33093(m,b,bz,base.I32_trunc_sat_f64_s(a9),l5)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
K=0
bB= *_i32(a,uint32(b)+8)
aM=int32(*_i16(a,uint32(b)+4))
if aM<K{goto ah
}
aN=aM>>5
ai:bC=Fn35558(m,l2,l3,K,b,K,aN)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn35521(m,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 0<d{goto aj
}
ak:bP= *_i32(a,uint32(l0)+24)
aV=int32(*_i16(a,uint32(l0)+20))
if aV<0{goto al
}
aW=aV>>5
am:bQ= *_i32(a,uint32(l2)+8)
aX=int32(*_i16(a,uint32(l2)+4))
if aX<0{goto an
}
aY=aX>>5
ao:T=aW+aL-aY
U=d
ap:r= *_i32(a,uint32(l0)+84)
if r!=0{goto aq
}
ar:s= *_i32(a,uint32(l0)+80)
if s!=0{goto as
}
at:m.G0=b- -64
return
g:base.Wasm_trap_unreachable()
for{}
h:e=bd
goto i
j:Y=0
bf=Fn35558(m,l2,l3,Y,c,Y,e)
a=m.M
bg=m.ExcPending
if bg==0{T=0
U=e
goto ap
}
a:return
k:v=l0+22
goto l
m:k=bj
goto n
o:Z=i
goto p
q:w=Z
goto r
s:ac=u
goto t
u:ae=ac
goto v
w:ag=(af-v)>>1
goto x
y:bk= *_i32(a,uint32(l0)+24)
ak=bk
h=0
goto D
z:y=ai
goto A
B:aj=d
goto C
E:al=ak
goto F
G:A=l0+22
goto H
I:n=bn
goto J
K:an=h
goto L
M:B=an
goto N
O:aq=z
goto P
Q:as=aq
goto R
S:au=(at-A)>>1
goto T
U:ax=bp
goto V
W:C=o+2
ay=2147483647
bq=m.G0
f=bq-16
m.G0=f
br= *_i32(a,uint32(c)+8)
az=int32(*_u16(a,uint32(c)+4))
D=base.I32_extend16_s(az)
if D<0{goto au
}
p=D>>5
av:if C<p{goto aw
}
aA=p
ax:aB=0
if aB<=C{goto ay
}
E=aB
az:if az&17==0{goto aA
}
aB:G= -2
H=l0+22
e: *_i32(a,uint32(f)+12)=H+E<<1
bs=Fn35510(m,b,0,f+12,G)
a=m.M
bt= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+8)=bt
m.G0=f+16
I=0
bu= *_i32(a,uint32(b)+8)
aE=int32(*_i16(a,uint32(b)+4))
if aE<I{goto aC
}
aF=aE>>5
aD:bv=Fn35558(m,l2,l3,I,b,I,aF)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn35521(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto X
au:p=br
goto av
aw:aA=C
goto ax
ay:E=aA
goto az
aA:aC=p-E
if ay<aC{goto aE
}
F=aC
aF:if D&2!=0{goto aG
}
aD= *_i32(a,uint32(c)+16)
if aD!=0{G=F
H=aD
goto e
}
goto aB
aE:F=ay
goto aF
aG:G=F
H=l0+22
goto e
aC:aF=bu
goto aD
Y:a7=0
goto ad
Z:V=a1
goto aa
ab:J=aJ
W=a1
a2=V
aH:a3=W*W
if J&1!=0{goto aI
}
a4=1
aJ:a5=a4*a2
aK=int32(uint32(J)>>1)&32767
if aK!=0{J=aK
W=a3
a2=a5
goto aH
}
a6=a5
goto ac
aI:a4=a3
goto aJ
d:a9=base.F64_div(l1,a8)
goto ae
af:aL=bo
goto ag
ah:aN=bB
goto ai
aj:L=0
bG=m.G0
g=bG-16
m.G0=g
bH= *_i32(a,uint32(c)+8)
aO=int32(*_u16(a,uint32(c)+4))
N=base.I32_extend16_s(aO)
if N<L{goto aK
}
q=N>>5
aL:if L<q{goto aM
}
O=q
aN:if aO&17==0{goto aO
}
aP:Q= -2
R=l0+22
f: *_i32(a,uint32(g)+12)=R+O<<1
bI=Fn35510(m,b,0,g+12,Q)
a=m.M
bJ= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=bJ
m.G0=g+16
S=0
bK= *_i32(a,uint32(b)+8)
aT=int32(*_i16(a,uint32(b)+4))
if aT<S{goto aQ
}
aU=aT>>5
aR:bL=Fn35558(m,l2,l3,S,b,S,aU)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn35521(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto ak
aK:q=bH
goto aL
aM:O=L
goto aN
aO:aP=q-O
if d<aP{goto aS
}
aQ=aP
aT:aR=0
if aR<=d{goto aU
}
P=aR
aV:if N&2!=0{goto aW
}
aS= *_i32(a,uint32(c)+16)
if aS!=0{Q=P
R=aS
goto f
}
goto aP
aS:aQ=d
goto aT
aU:P=aQ
goto aV
aW:Q=P
R=l0+22
goto f
aQ:aU=bK
goto aR
al:aW=bP
goto am
an:aY=bQ
goto ao
aq:bR= *_i32(a,uint32(r)+4)
if U<bR{goto aX
}
aZ=0
aY:bS= *_i32(a,uint32(r))
bT= *_i32(a,uint32(bS)+28)
m.T0[bT].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,r,l1,l2,l3-aZ,l4,l5)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto ar
aX:aZ=T
goto aY
as:bV= *_i32(a,uint32(s)+4)
if U<bV{goto aZ
}
a0=0
a0:bW= *_i32(a,uint32(s))
bX= *_i32(a,uint32(bW)+28)
m.T0[bX].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,s,l1,l2,l3-a0,l4,l5)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto at
aZ:a0=T
goto a0
}
func Fn33276(m*base.Module,l0 int32){a:=m.M
var S,T,U,d,p,b,f,q,V,W,X,r,Y,Z,aa,s int32
var ab,ac,ad,t,u,g,v,w,ae,x,af,ag,ah,ai,h,y int32
var aj,z,ak,A,B,C,i,D,E,al,F,am,an,ao,ap,j int32
var G,aq,H,ar,as,at,au,I,av,J,aw,e,K,L,k,ax int32
var ay,az,N,aA,aB,aC,l,aD,aE,aF,O,aG,aH,aI,P,aJ int32
var aK,aL,n,aM,aN,aO,o,aP,aQ,aR,c,Q,R,aS,aT,aU int32
var aV int32
_=as
S=m.G0
T=m.G4
if S-T<65536{goto c
}
U=m.G0
m.G0=U-32
d= *_i32(a,uint32(l0)+112)
if d!=0{goto d
}
e:e= *_i32(a,uint32(l0)+116)
if e!=0{goto f
}
g:N= *_i32(a,uint32(l0)+164)
if N!=0{goto h
}
i: *_i32(a,uint32(l0)+164)=0
l= *_i32(a,uint32(l0)+168)
if l!=0{goto j
}
k: *_i32(a,uint32(l0)+168)=0
O= *_i32(a,uint32(l0)+172)
if O!=0{goto l
}
m: *_i32(a,uint32(l0)+172)=0
P= *_i32(a,uint32(l0)+176)
if P!=0{goto n
}
o: *_i32(a,uint32(l0)+176)=0
n= *_i32(a,uint32(l0)+188)
if n!=0{goto p
}
q: *_i32(a,uint32(l0)+188)=0
o= *_i32(a,uint32(l0)+264)
if o!=0{goto r
}
s: *_i32(a,uint32(l0)+264)=0
c= *_i32(a,uint32(l0)+192)
if c!=0{goto t
}
u:aV=m.G0
m.G0=aV+32
return
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(d))
if p!=0{goto v
}
J=d
w:Fn34280(m,J)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+112)=0
goto e
v:b=p
f=d+4
x:q= *_i32(a,uint32(b)+80)
if q!=0{goto y
}
z:r= *_i32(a,uint32(b)+96)
if r!=0{goto A
}
B:s= *_i32(a,uint32(b)+100)
if s!=0{goto C
}
D:t= *_i32(a,uint32(b)+108)
if t!=0{goto E
}
F:A= *_i32(a,uint32(b)+68)
if A!=0{goto G
}
H:as=Fn35521(m,b+4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn33742(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
I= *_i32(a,uint32(f))
if I!=0{b=I
f=f+4
goto x
}
av= *_i32(a,uint32(l0)+112)
J=av
goto w
y:V=Fn33070(m,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn33742(m,V)
a=m.M
X=m.ExcPending
if X==0{goto z
}
a:return
A:Y=Fn33070(m,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn33742(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto B
C:ab=Fn33070(m,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn33742(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto D
E:u= *_i32(a,uint32(b)+112)
if u!=0{goto I
}
z=t
J:Fn34280(m,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto F
I:g=0
v=0
w=u
K:ae= *_i32(a,uint32(b)+108)
x= *_i32(a,uint32(ae+g))
if x!=0{goto L
}
h=w
M:y=v+1
if uint32(y)<uint32(h){g=g+4
v=y
w=h
goto K
}
aj= *_i32(a,uint32(b)+108)
z=aj
goto J
L:af=Fn33070(m,x)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn33742(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+112)
h=ai
goto M
G:B= *_i32(a,uint32(b)+72)
if B!=0{goto N
}
H=A
O:Fn34280(m,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto H
N:C=0
i=C
D=C
E=B
P:al= *_i32(a,uint32(b)+68)
F= *_i32(a,uint32(al+i))
if F!=0{goto Q
}
j=E
R:G=D+1
if uint32(G)<uint32(j){i=i+4
D=G
E=j
goto P
}
aq= *_i32(a,uint32(b)+68)
H=aq
goto O
Q:am=Fn33070(m,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn33742(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+72)
j=ap
goto R
f:K=e-4
L= *_i32(a,uint32(K))
if L!=0{goto S
}
T:Fn33742(m,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l0)+116)=0
goto g
S:k=L<<6+e+ -64
U:ax=Fn35521(m,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=e{k=k+ -64
goto U
}
goto T
h:aA=Fn33366(m,N)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn33742(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto i
j:aD= *_i32(a,uint32(l))
aE= *_i32(a,uint32(aD)+4)
m.T0[aE].(func(*base.Module,int32))(m,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto k
l:aG=Fn33070(m,O)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn33742(m,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto m
n:aJ=Fn33070(m,P)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn33742(m,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto o
p:aM= *_i32(a,uint32(n))
aN= *_i32(a,uint32(aM)+4)
m.T0[aN].(func(*base.Module,int32))(m,n)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto q
r:aP= *_i32(a,uint32(o))
aQ= *_i32(a,uint32(aP)+4)
m.T0[aQ].(func(*base.Module,int32))(m,o)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto s
t:Q= *_i32(a,uint32(c)+4)
if Q==0{goto b
}
R=Q-1
*_i32(a,uint32(c)+4)=R
if R!=0{goto b
}
aS= *_i32(a,uint32(c))
aT= *_i32(a,uint32(aS)+4)
m.T0[aT].(func(*base.Module,int32))(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b: *_i32(a,uint32(l0)+192)=0
goto u
}
func Fn33516(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bS,aG,aH,f,b,bT,W,X,bU,Y,aI,g,aJ,aK,aL,v int32
var h,Z,bV,aa,aM,bW,aN,ab,H,bX,ac,ad,bY,ae,aO,i int32
var aP,aQ,aR,w,aS,I,j,bZ,aT,aU,b0,af,ag,b1,ah,aV int32
var k,aW,aX,aY,x,t,ai,b2,aj,aZ,b3,a0,a1,a2,a3,ak int32
var al,y,b4,am,an,b5,ao,a4,l,a5,a6,a7,z,a8,J,n int32
var b6,a9,ba,b7,ap,aq,b8,ar,bb,o,bc,bd,be,A,u,as int32
var b9,at,bf,bg,bh,ca,bi,bj,E,F,K,L,O,bk,au,cb int32
var P,av,cc,bl,aw,bm,G,bn,Q,cd,bo,bp,N,e,ce,bq int32
var br,cf,ax,ay,cg,az,bs,p,bt,bu,bv,B,c,bw,ch,bx int32
var ci,cj,ck,R,by,cl,cm,bz,q,cn,bA,bB,co,aA,aB,cp int32
var aC,bC,r,bD,bE,bF,C,d,bG,cq,bH,cr,cs,ct,S,bI int32
var cu,cv,bJ,cw,aD,aE,cx,aF,bK,s,bL,bM,bN,D,bO,T int32
var U,cy,bP,bQ,bR,V int32
bS= *_i32(a,uint32(l0)+8)
aG=int32(*_i16(a,uint32(l0)+4))
if aG<0{goto t
}
aH=aG>>5
u:if 0<aH{goto v
}
bR=l2
w:V=bR-l2
k:return V
t:aH=bS
goto u
v:f=0
b=l2
x:bT= *_i32(a,uint32(l0)+8)
W=int32(*_i16(a,uint32(l0)+4))
if W<0{goto y
}
X=W>>5
z:if uint32(X)<=uint32(f){v=65535
goto a
}
bU= *_i32(a,uint32(l0)+16)
if W&2!=0{goto A
}
Y=bU
B:aI=Y+f<<1
g=int32(*_u16(a,uint32(aI)))
if g&63488!=55296{v=g
goto a
}
if g&1024==0{goto C
}
if f<=0{v=g
goto a
}
aL=int32(*_u16(a,uint32(aI-2)))
if aL&64512!=55296{v=g
goto a
}
v=g+aL<<10-56613888
a:h=v
D:Z=0
if h<Z{aa=Z
goto o
}
if uint32(h)<=255{goto E
}
if 27<uint32(h-8206){aa=Z
goto o
}
aa=base.B2i32(uint32(h-8232)<4294967272)
o:aM=aa
F:bW= *_i32(a,uint32(l1)+8)
aN=int32(*_i16(a,uint32(l1)+4))
if aN<0{goto G
}
ab=aN>>5
H:if uint32(h)<65536{goto I
}
H=2
J:if aM!=0{goto K
}
bJ= -1
if ab<=b{V=bJ
goto k
}
cw= *_i32(a,uint32(l1)+8)
aD=int32(*_i16(a,uint32(l1)+4))
if aD<0{goto L
}
aE=aD>>5
M:if uint32(aE)<=uint32(b){D=65535
goto b
}
cx= *_i32(a,uint32(l1)+16)
if aD&2!=0{goto N
}
aF=cx
O:bK=aF+b<<1
s=int32(*_u16(a,uint32(bK)))
if s&63488!=55296{D=s
goto b
}
if s&1024==0{goto P
}
if b<=0{D=s
goto b
}
bN=int32(*_u16(a,uint32(bK-2)))
if bN&64512!=55296{D=s
goto b
}
D=s+bN<<10-56613888
b:bO=D
Q:if bO!=h{V=bJ
goto k
}
T=f+H
U=H+b
p:cy= *_i32(a,uint32(l0)+8)
bP=int32(*_i16(a,uint32(l0)+4))
if bP<0{goto R
}
bQ=bP>>5
S:if T<bQ{f=T
b=U
goto x
}
bR=U
goto w
y:X=bT
goto z
A:Y=l0+6
goto B
C:aJ=f+1
if aJ==X{v=g
goto a
}
aK=int32(*_u16(a,uint32(Y+aJ<<1)))
if aK&64512!=56320{v=g
goto a
}
h=g<<10+aK-56613888
goto D
E:bV=int32(*_u8(a,uint32(h)+uint32(_consts[138])))
aM=int32(uint32(bV)>>2)&1
goto F
G:ab=bW
goto H
I:H=1
goto J
K:if ab<=b{goto T
}
bX= *_i32(a,uint32(l1)+8)
ac=int32(*_i16(a,uint32(l1)+4))
if ac<0{goto U
}
ad=ac>>5
V:if uint32(ad)<=uint32(b){w=65535
goto c
}
bY= *_i32(a,uint32(l1)+16)
if ac&2!=0{goto W
}
ae=bY
X:aO=ae+b<<1
i=int32(*_u16(a,uint32(aO)))
if i&63488!=55296{w=i
goto c
}
if i&1024==0{goto Y
}
if b<=0{w=i
goto c
}
aR=int32(*_u16(a,uint32(aO-2)))
if aR&64512!=55296{w=i
goto c
}
w=i+aR<<10-56613888
c:aS=w
Z:if aS!=h{goto aa
}
I=H+b
j=f+H
bZ= *_i32(a,uint32(l0)+8)
aT=int32(*_i16(a,uint32(l0)+4))
if aT<0{goto ab
}
aU=aT>>5
ac:if j==aU{E=j
F=I
goto d
}
b0= *_i32(a,uint32(l0)+8)
af=int32(*_i16(a,uint32(l0)+4))
if af<0{goto ad
}
ag=af>>5
ae:if uint32(ag)<=uint32(j){x=65535
goto e
}
b1= *_i32(a,uint32(l0)+16)
if af&2!=0{goto af
}
ah=b1
ag:aV=ah+j<<1
k=int32(*_u16(a,uint32(aV)))
if k&63488!=55296{x=k
goto e
}
if k&1024==0{goto ah
}
if j<=0{x=k
goto e
}
aY=int32(*_u16(a,uint32(aV-2)))
if aY&64512!=55296{x=k
goto e
}
x=k+aY<<10-56613888
e:t=x
ai:ai=0
if t<ai{aj=ai
goto q
}
if uint32(t)<=255{goto aj
}
if 27<uint32(t-8206){aj=ai
goto q
}
aj=base.B2i32(uint32(t-8232)<4294967272)
q:aZ=aj
ak:if aZ==0{E=j
F=I
goto d
}
b3= *_i32(a,uint32(l1)+8)
a0=int32(*_i16(a,uint32(l1)+4))
if a0<0{goto al
}
a1=a0>>5
am:if a1<=I{E=j
F=I
goto d
}
if uint32(t)<65536{goto an
}
a2=2
ao:a3=t
ak=j
al=a2
y=I
ap:b4= *_i32(a,uint32(l1)+8)
am=int32(*_i16(a,uint32(l1)+4))
if am<0{goto aq
}
an=am>>5
ar:if uint32(an)<=uint32(y){z=65535
goto f
}
b5= *_i32(a,uint32(l1)+16)
if am&2!=0{goto as
}
ao=b5
at:a4=ao+y<<1
l=int32(*_u16(a,uint32(a4)))
if l&63488!=55296{z=l
goto f
}
if l&1024==0{goto au
}
if y<=0{z=l
goto f
}
a7=int32(*_u16(a,uint32(a4-2)))
if a7&64512!=55296{z=l
goto f
}
z=l+a7<<10-56613888
f:a8=z
av:if a8!=a3{E=ak
F=y
goto d
}
J=al+y
n=ak+al
b6= *_i32(a,uint32(l0)+8)
a9=int32(*_i16(a,uint32(l0)+4))
if a9<0{goto aw
}
ba=a9>>5
ax:if n==ba{E=n
F=J
goto d
}
b7= *_i32(a,uint32(l0)+8)
ap=int32(*_i16(a,uint32(l0)+4))
if ap<0{goto ay
}
aq=ap>>5
az:if uint32(aq)<=uint32(n){A=65535
goto g
}
b8= *_i32(a,uint32(l0)+16)
if ap&2!=0{goto aA
}
ar=b8
aB:bb=ar+n<<1
o=int32(*_u16(a,uint32(bb)))
if o&63488!=55296{A=o
goto g
}
if o&1024==0{goto aC
}
if n<=0{A=o
goto g
}
be=int32(*_u16(a,uint32(bb-2)))
if be&64512!=55296{A=o
goto g
}
A=o+be<<10-56613888
g:u=A
aD:as=0
if u<as{at=as
goto r
}
if uint32(u)<=255{goto aE
}
if 27<uint32(u-8206){at=as
goto r
}
at=base.B2i32(uint32(u-8232)<4294967272)
r:bf=at
aF:if bf==0{E=n
F=J
goto d
}
bg=1
if uint32(u)<65536{goto aG
}
bh=2
aH:ca= *_i32(a,uint32(l1)+8)
bi=int32(*_i16(a,uint32(l1)+4))
if bi<0{goto aI
}
bj=bi>>5
aJ:if J<bj{a3=u
ak=n
al=bh
y=J
goto ap
}
K=n
L=J
O=bg
l:bk=int32(*_u16(a,uint32(l0)+4))
au=base.I32_extend16_s(bk)
if bk&17!=0{P=0
goto s
}
if au&2!=0{P=l0+6
goto s
}
cb= *_i32(a,uint32(l0)+16)
P=cb
s:av=P+K<<1
cc= *_i32(a,uint32(l0)+8)
if au<0{goto aK
}
bl=au>>5
aL:aw=bl-K
if aw<=0{N=av
goto j
}
bm=1
G=av
bn=aw+bm
aM:Q=int32(*_u16(a,uint32(G)))
if 256<=uint32(Q){goto aN
}
cd=int32(*_u8(a,uint32(Q)+uint32(_consts[138])))
if cd&4==0{N=G
goto j
}
aO:bo=1
bp=bn-bo
if bo<bp{G=G+2
bn=bp
goto aM
}
N=av+aw<<(uint(bm)%32)
j:e=L
aP:ce= *_i32(a,uint32(l1)+8)
bq=int32(*_i16(a,uint32(l1)+4))
if bq<0{goto aQ
}
br=bq>>5
aR:if e<br{goto aS
}
aT:bz= -1
if(O^bz)&base.B2i32(e==L)!=0{V=bz
goto k
}
q=(N-P)>>1
aU:cn= *_i32(a,uint32(l0)+8)
bA=int32(*_i16(a,uint32(l0)+4))
if bA<0{goto aV
}
bB=bA>>5
aW:if bB<=q{T=q
U=e
goto p
}
co= *_i32(a,uint32(l0)+8)
aA=int32(*_i16(a,uint32(l0)+4))
if aA<0{goto aX
}
aB=aA>>5
aY:if uint32(aB)<=uint32(q){C=65535
goto h
}
cp= *_i32(a,uint32(l0)+16)
if aA&2!=0{goto aZ
}
aC=cp
a0:bC=aC+q<<1
r=int32(*_u16(a,uint32(bC)))
if r&63488!=55296{C=r
goto h
}
if r&1024==0{goto a1
}
if q<=0{C=r
goto h
}
bF=int32(*_u16(a,uint32(bC-2)))
if bF&64512!=55296{C=r
goto h
}
C=r+bF<<10-56613888
h:d=C
a2:if uint32(d)<65536{goto a3
}
bG=2
a4:if uint32(d)<=55295{goto a5
}
if uint32(d)<=65535{goto a6
}
if 1114111<uint32(d){S=6052
goto m
}
cs=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[139])))
ct=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+cs<<1)+uint32(_consts[140])))
S=d&31+ct<<2
m:bI=1
cu=int32(*_u16(a,uint32(S<<(uint(bI)%32))+uint32(_consts[140])))
cv= *_i32(a,uint32(cu<<2)+uint32(_consts[141]))
if cv&bI!=0{q=bG+q
goto aU
}
T=q
U=e
goto p
T:K=f
L=b
O=0
goto l
U:ad=bX
goto V
W:ae=l1+6
goto X
Y:aP=b+1
if aP==ad{w=i
goto c
}
aQ=int32(*_u16(a,uint32(ae+aP<<1)))
if aQ&64512!=56320{w=i
goto c
}
aS=i<<10+aQ-56613888
goto Z
aa:K=f
L=b
O=0
goto l
d:K=E
L=F
O=1
goto l
ab:aU=bZ
goto ac
ad:ag=b0
goto ae
af:ah=l0+6
goto ag
ah:aW=j+1
if aW==ag{x=k
goto e
}
aX=int32(*_u16(a,uint32(ah+aW<<1)))
if aX&64512!=56320{x=k
goto e
}
t=k<<10+aX-56613888
goto ai
aj:b2=int32(*_u8(a,uint32(t)+uint32(_consts[138])))
aZ=int32(uint32(b2)>>2)&1
goto ak
al:a1=b3
goto am
an:a2=1
goto ao
aq:an=b4
goto ar
as:ao=l1+6
goto at
au:a5=y+1
if a5==an{z=l
goto f
}
a6=int32(*_u16(a,uint32(ao+a5<<1)))
if a6&64512!=56320{z=l
goto f
}
a8=l<<10+a6-56613888
goto av
aw:ba=b6
goto ax
ay:aq=b7
goto az
aA:ar=l0+6
goto aB
aC:bc=n+1
if bc==aq{A=o
goto g
}
bd=int32(*_u16(a,uint32(ar+bc<<1)))
if bd&64512!=56320{A=o
goto g
}
u=o<<10+bd-56613888
goto aD
aE:b9=int32(*_u8(a,uint32(u)+uint32(_consts[138])))
bf=int32(uint32(b9)>>2)&1
goto aF
aG:bh=bg
goto aH
aI:bj=ca
goto aJ
aK:bl=cc
goto aL
aN:if uint32((Q-8234)&65535)<65508{N=G
goto j
}
if 24<=uint32((Q-8208)&65535){goto aO
}
N=G
goto j
aQ:br=ce
goto aR
aS:cf= *_i32(a,uint32(l1)+8)
ax=int32(*_i16(a,uint32(l1)+4))
if ax<0{goto a7
}
ay=ax>>5
a8:if uint32(ay)<=uint32(e){B=65535
goto i
}
cg= *_i32(a,uint32(l1)+16)
if ax&2!=0{goto a9
}
az=cg
ba:bs=az+e<<1
p=int32(*_u16(a,uint32(bs)))
if p&63488!=55296{B=p
goto i
}
if p&1024==0{goto bb
}
if e<=0{B=p
goto i
}
bv=int32(*_u16(a,uint32(bs-2)))
if bv&64512!=55296{B=p
goto i
}
B=p+bv<<10-56613888
i:c=B
bc:if uint32(c)<65536{goto bd
}
bw=2
be:if uint32(c)<=55295{goto bf
}
if uint32(c)<=65535{goto bg
}
if 1114111<uint32(c){R=6052
goto n
}
cj=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[139])))
ck=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+cj<<1)+uint32(_consts[140])))
R=c&31+ck<<2
n:by=1
cl=int32(*_u16(a,uint32(R<<(uint(by)%32))+uint32(_consts[140])))
cm= *_i32(a,uint32(cl<<2)+uint32(_consts[141]))
if cm&by!=0{e=bw+e
goto aP
}
goto aT
a7:ay=cf
goto a8
a9:az=l1+6
goto ba
bb:bt=e+1
if bt==ay{B=p
goto i
}
bu=int32(*_u16(a,uint32(az+bt<<1)))
if bu&64512!=56320{B=p
goto i
}
c=p<<10+bu-56613888
goto bc
bd:bw=1
goto be
bf:ch=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[140])))
R=c&31+ch<<2
goto n
bg:if uint32(c)<56320{goto bh
}
bx=0
bi:ci=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+bx)+uint32(_consts[140])))
R=c&31+ci<<2
goto n
bh:bx=640
goto bi
aV:bB=cn
goto aW
aX:aB=co
goto aY
aZ:aC=l0+6
goto a0
a1:bD=q+1
if bD==aB{C=r
goto h
}
bE=int32(*_u16(a,uint32(aC+bD<<1)))
if bE&64512!=56320{C=r
goto h
}
d=r<<10+bE-56613888
goto a2
a3:bG=1
goto a4
a5:cq=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[140])))
S=d&31+cq<<2
goto m
a6:if uint32(d)<56320{goto bj
}
bH=0
bk:cr=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+bH)+uint32(_consts[140])))
S=d&31+cr<<2
goto m
bj:bH=640
goto bk
L:aE=cw
goto M
N:aF=l1+6
goto O
P:bL=b+1
if bL==aE{D=s
goto b
}
bM=int32(*_u16(a,uint32(aF+bL<<1)))
if bM&64512!=56320{D=s
goto b
}
bO=s<<10+bM-56613888
goto Q
R:bQ=cy
goto S
}
func Fn33642(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,Z,b,aa,A,B,o,C,D,p,ab,f,c,ac,d,ad int32
var q,ae,g,af,E,F,ag,G,ah,ai,r,aj,H,I,J,ak int32
var al,K,am,s,t,an,L,h,u,N,ao,i,ap,v,j,w int32
var O,P,Q,k,aq,R,ar,S,T,as,at,U,au,av,aw,ax int32
var ay,az,aA,aB,V,aC,aD,aE,aF,aG,aH,aI,W,aJ,aK,aL int32
var aM,aN,aO,e,aP,x,aQ,X,aR,aS,aT,aU,Y,aV,l,aW int32
var aX,n,aY,aZ,a0,a1,y int32
_,_,_,_,_,_=aw,az,aE,aH,aY,a0
z=0
Z=m.G0
b=Z-480
m.G0=b
aa= *_i32(a,uint32(l1)+8)
A=int32(*_i16(a,uint32(l1)+4))
if A<z{goto f
}
B=A>>5
g:if 128<B{y=z
goto e
}
o=0
*_i32(a,uint32(b)+476)=o
*_i32(a,uint32(b)+204)=b+208
C=b+204
D=129
p=b+476
ab= *_i32(a,uint32(l1)+8)
f=int32(*_i16(a,uint32(l1)+4))
if f<o{goto h
}
c=f>>5
i:ac= *_i32(a,uint32(p))
if ac<=0{goto j
}
E=c
k:F=E
l:ag= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b))=ag
G=b+208
ah=0
*_u16(a,uint32(G+F<<1))=uint16(ah)
ai= *_i32(a,uint32(l0)+44)
r=Fn35250(m,ai,G)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if r!=0{goto m
}
I=2
*_u16(a,uint32(b)+144)=uint16(I)
J=26254004
*_i32(a,uint32(b)+140)=J
*_u16(a,uint32(b)+80)=uint16(I)
*_i32(a,uint32(b)+76)=J
ak=0
*_u8(a,uint32(b)+75)=uint8(ak)
Fn34198(m,l1,b+76,b+75)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
K=int32(*_u16(a,uint32(b)+80))
if 32<=uint32(K){goto n
}
e=o
o:aP= *_i32(a,uint32(b)+476)
if 0<aP{goto b
}
x=Fn33584(m,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if e!=0{goto p
}
X=x
q:aR= *_i32(a,uint32(l0)+44)
Fn35252(m,aR,X,25886156,b+476)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
n=0
c:aY=Fn35521(m,b+76)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn35521(m,b+140)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=n
e:m.G0=b+480
return y
f:B=aa
goto g
h:c=ab
goto i
j:if f&1!=0{goto r
}
d= *_i32(a,uint32(C))
if d!=0{goto s
}
r: *_i32(a,uint32(p))=1
F=c
goto l
s:if c<=0{g=d
goto d
}
if D<c{g=d
goto d
}
ad= *_i32(a,uint32(l1)+16)
if f&2!=0{goto t
}
q=ad
u:if q==d{g=d
goto d
}
Fn35776(m,d,q,c)
a=m.M
ae= *_i32(a,uint32(C))
g=ae
d:af=Fn35780(m,g,D,c,p)
a=m.M
E=af
goto k
t:q=l1+6
goto u
a:return 0
m:if r!=25886156{goto v
}
H=0
w:y=H
goto e
v:H=r
goto w
b:n=e
goto c
p:aT= *_i32(a,uint32(l0)+44)
Fn35252(m,aT,x,e,b+476)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Y=0
aV= *_i32(a,uint32(b)+476)
if Y<aV{n=Y
goto c
}
l=Fn34278(m,8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if l==0{goto b
}
*_i32(a,uint32(l)+4)=x
*_i32(a,uint32(l))=1
Fn33687(m,l0+200,e,l,b+476)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
n:am=int32(*_u8(a,uint32(b)+75))
if am!=0{goto x
}
*_i32(a,uint32(b)+4)=26254004
aB=2
*_u16(a,uint32(b)+8)=uint16(aB)
V= *_i32(a,uint32(l0)+40)
aC= *_i32(a,uint32(V))
aD= *_i32(a,uint32(aC)+44)
aE=m.T0[aD].(func(*base.Module,int32,int32,int32)int32)(m,V,l1,b+4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn34829(m,l0+52,b+4,b+140,b+476)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn35521(m,b+4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
y:W=0
aJ= *_i32(a,uint32(b)+476)
if W<aJ{n=W
goto c
}
aK=int32(*_u16(a,uint32(b)+144))
if uint32(aK)<=31{goto z
}
aN=Fn33688(m,l0+192,b+140,b+476)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=aN
goto o
x:s=b+76
t=0
an= *_i32(a,uint32(b)+84)
L=base.I32_extend16_s(K)
if L<t{goto A
}
h=L>>5
B:u=b+71
N=4
ao=m.G0
i=ao-16
m.G0=i
if u==0{S=0
goto C
}
ap= *_i32(a,uint32(s)+8)
v=int32(*_i16(a,uint32(s)+4))
if v<0{goto D
}
j=v>>5
E:if t<j{goto F
}
w=j
G:O=j-w
if h<O{goto H
}
P=O
I:Q=0
if Q<=h{goto J
}
k=Q
K:if k<=N{goto L
}
M: *_i32(a,uint32(i)+12)=0
ar=Fn35781(m,u,N,k,i+12)
a=m.M
S=ar
C:m.G0=i+16
T=b+71
as=0
*_u8(a,uint32(S+T))=uint8(as)
*_i32(a,uint32(b)+4)=26254004
at=2
*_u16(a,uint32(b)+8)=uint16(at)
U= *_i32(a,uint32(l0)+188)
au= *_i32(a,uint32(U))
av= *_i32(a,uint32(au)+44)
aw=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,U,T,b+4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn34829(m,l0+52,b+4,b+140,b+476)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,b+4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto y
A:h=an
goto B
D:j=ap
goto E
F:w=t
goto G
H:P=h
goto I
J:k=P
goto K
L:aq= *_i32(a,uint32(s)+16)
if v&2!=0{goto N
}
R=aq
O:Fn35272(m,w<<1+R,u,k)
a=m.M
goto M
N:R=b+82
goto O
z:aL=Fn33584(m,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
X=aL
goto q
}
func Fn34200(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var d,as,n,H,at,I,o,au,p,J,av,K,q,L,N,aw int32
var O,r,P,Q,ax,R,s,S,j,ay,t,az,T,u,U,v int32
var aA,w,aB,V,x,W,X,Y,k,Z,aa,e,c,b,f,l int32
var aC,y,ab,aD,ac,z,ad,A,aE,B,aF,ae,C,af,ag,ah int32
var g,h,i,ai,aj,aG,aH,D,aI,ak,aJ,aK,aL,al,E int32
var am,F float64
var an,ao,G,ap,aq,ar,aM int64
d=0
am=float64(0)
as= *_i32(a,uint32(l1))
if d<as{F=am
goto d
}
n=0
i:H=n+2
at=int32(*_u16(a,uint32(l0+n)))
if at!=0{n=H
goto i
}
I=(H-2)>>1
switch I-10{case 0,6:goto j
default:}
*_i32(a,uint32(l1))=3
return float64(0)
d:return F
j:o= *_i32(a,uint32(l1))
if 0<o{aa=o
goto e
}
au=int32(*_u16(a,uint32(l0)))
p=au-48
if 10<=uint32(p&65535){goto k
}
av=int32(*_u16(a,uint32(l0)+2))
K=av-48
if 10<=uint32(K&65535){goto l
}
q=K
m:if q<0{k=p
goto a
}
L=10
N=q+p*L
aw=int32(*_u16(a,uint32(l0)+4))
O=aw-48
if uint32(L)<=uint32(O&65535){goto n
}
r=O
o:if r<0{k=N
goto a
}
P=10
Q=r+N*P
ax=int32(*_u16(a,uint32(l0)+6))
R=ax-48
if uint32(P)<=uint32(R&65535){goto p
}
s=R
q:if s<0{k=Q
goto a
}
S=10
j=s+Q*S
ay=int32(*_u16(a,uint32(l0)+10))
t=ay-48
if uint32(S)<=uint32(t&65535){k=j
goto a
}
az=int32(*_u16(a,uint32(l0)+12))
T=az-48
if 10<=uint32(T&65535){goto r
}
u=T
s:if u<0{X=t
goto f
}
U=10
v=u+t*U
aA=int32(*_u16(a,uint32(l0)+16))
w=aA-48
if uint32(U)<=uint32(w&65535){X=v
goto f
}
aB=int32(*_u16(a,uint32(l0)+18))
V=aB-48
if 10<=uint32(V&65535){goto t
}
x=V
u:if x<0{goto v
}
e=v
c=o
b=j
f=x+w*10
b:if I!=16{goto w
}
l=0
if l<c{goto x
}
aC=int32(*_u16(a,uint32(l0)+22))
y=aC-48
if 10<=uint32(y&65535){goto y
}
aD=int32(*_u16(a,uint32(l0)+24))
ac=aD-48
if 10<=uint32(ac&65535){goto z
}
z=ac
A:if z<0{ag=y
goto g
}
ad=10
A=z+y*ad
aE=int32(*_u16(a,uint32(l0)+28))
B=aE-48
if uint32(ad)<=uint32(B&65535){ag=A
goto g
}
aF=int32(*_u16(a,uint32(l0)+30))
ae=aF-48
if 10<=uint32(ae&65535){goto B
}
C=ae
C:if C<0{goto D
}
g=C+B*10
h=c
i=A
c:ai=h
an=base.I64_extend_i32_u(i*3600000)
ao=base.I64_extend_i32_u(g*60000)
E:if 0<ai{F=am
goto d
}
G=base.I64_extend_i32_s(b)-1
ap=G*365
if 0<b{goto F
}
D=0-b
aI=base.I32_div_u_s(D,int32(400))
ak= -1
aJ=base.I32_div_u_s(D,int32(100))
aq=base.I64_extend_i32_s(1721422-int32(uint32(D)>>2))+base.I64_extend_i32_s(aI^ak)+ap
ar=base.I64_extend_i32_s(aJ^ak)
G:if b&3!=0{E=0
goto h
}
aK=base.I32_rem_s(b,int32(100))
if aK!=0{E=12
goto h
}
aL=base.I32_rem_s(b,int32(400))
if aL!=0{goto H
}
al=12
I:E=al
h:aM=int64(*_i16(a,uint32((e-1)<<1+E<<1)+uint32(_consts[142])))
F=base.F64_convert_i64_s(an+ao+(aM+(base.I64_extend_i32_s(f)+aq-ar)-2440586)*86400000)
goto d
e:e=d
c=aa
b=0
f=d
goto b
k:J=3
*_i32(a,uint32(l1))=J
aa=J
goto e
a:Z=3
*_i32(a,uint32(l1))=Z
e=0
c=Z
b=k
f=d
goto b
l:q= -1
goto m
n:r= -1
goto o
p:s= -1
goto q
f:Y=3
*_i32(a,uint32(l1))=Y
e=X
c=Y
b=j
f=d
goto b
r:u= -1
goto s
t:x= -1
goto u
v:W=3
*_i32(a,uint32(l1))=W
e=v
c=W
b=j
f=w
goto b
w:ai=c
an=0
ao=0
goto E
x:g=l
h=c
i=0
goto c
y:ab=3
*_i32(a,uint32(l1))=ab
g=l
h=ab
i=0
goto c
g:ah=3
*_i32(a,uint32(l1))=ah
g=l
h=ah
i=ag
goto c
z:z= -1
goto A
B:C= -1
goto C
D:af=3
*_i32(a,uint32(l1))=af
g=B
h=af
i=A
goto c
F:aj=base.I32_wrap_i64(G)
aG=base.I32_div_u_s(aj,int32(400))
aH=base.I32_div_u_s(aj,int32(100))
aq=base.I64_extend_i32_u(aG)+(ap+int64(uint64(G)>>2)&1073741823)+1721423
ar=base.I64_extend_i32_u(aH)
goto G
H:al=0
goto I
}
func Fn34928(m*base.Module,l0 int32)float64{f:=m.M
var i,j,k,l,n,o,p,q,r,c,g float64
var w,s,x,y,z,h,d,b,a,e,t,A,u,v int32
i=float64(-1.23456789e+08)
if uint32(l0)<=55295{goto d
}
if uint32(l0)<=65535{goto e
}
if 1114111<uint32(l0){h=4756
goto b
}
y=int32(*(*uint16)(unsafe.Add(f,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[144]))))
z=int32(*(*uint16)(unsafe.Add(f,uint32(int32(uint32(l0)>>4)&126+y<<1)+uint32(_consts[143]))))
h=l0&31+z<<2
b:d=int32(*(*uint16)(unsafe.Add(f,uint32(h<<1)+uint32(_consts[143]))))
b=int32(uint32(d)>>6)
if b==0{g=i
goto c
}
if uint32(d)<=703{goto f
}
if uint32(d)<=1343{goto g
}
if uint32(d)<=11263{goto h
}
if uint32(d)<=30719{goto i
}
if uint32(d)<=49151{goto j
}
if uint32(d)<=51455{goto k
}
if uint32(d)<=52991{goto l
}
if 54015<uint32(d){g=i
goto c
}
v=1
g=base.F64_div(base.F64_convert_i32_u(b<<(uint(v)%32)&6|v),base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
c:return g
d:w=int32(*(*uint16)(unsafe.Add(f,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[143]))))
h=l0&31+w<<2
goto b
e:if uint32(l0)<56320{goto m
}
s=0
n:x=int32(*(*uint16)(unsafe.Add(f,uint32(int32(uint32(l0)>>4)&268435454+s)+uint32(_consts[143]))))
h=l0&31+x<<2
goto b
m:s=640
goto n
f:return base.F64_convert_i32_u(b-1)
g:return base.F64_convert_i32_u(b-11)
h:return base.F64_convert_i32_u(b-21)
i:return base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12),base.F64_convert_i32_u(b&15+1))
j:j=base.F64_convert_i32_u(int32(uint32(b)>>5)-14)
a=b&31
if uint32(a)<2{goto o
}
k=base.F64_mul(j,float64(10000))
if uint32(a)<6{c=k
e=a-2
goto a
}
l=base.F64_mul(k,float64(10000))
if uint32(a)<10{c=l
e=a-6
goto a
}
n=base.F64_mul(l,float64(10000))
if uint32(a)<14{c=n
e=a-10
goto a
}
o=base.F64_mul(n,float64(10000))
if uint32(a)<18{c=o
e=a-14
goto a
}
p=base.F64_mul(o,float64(10000))
if uint32(a)<22{c=p
e=a-18
goto a
}
q=base.F64_mul(p,float64(10000))
if uint32(a)<26{c=q
e=a-22
goto a
}
r=base.F64_mul(q,float64(10000))
if uint32(a)<30{c=r
e=a-26
goto a
}
c=base.F64_mul(r,float64(10000))
e=a-30
a:switch e-1{case 0:case 1:goto p
case 2:goto q
default:g=c
goto c
}
return base.F64_mul(c,float64(10))
p:return base.F64_mul(c,float64(100))
q:return base.F64_mul(c,float64(1000))
o:c=j
e=a+2
goto a
k:t=2
A= *(*int32)(unsafe.Add(f,uint32(b&3<<(uint(t)%32))+uint32(_consts[145])))
return base.F64_convert_i32_u(A*(int32(uint32(b)>>(uint(t)%32))-191))
l:u=1
return base.F64_div(base.F64_convert_i32_u(b<<(uint(u)%32)&6|u),base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
}
func Fn35107(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,k,p,q,g,G,aa,H,I,ab,J,K,w,l,b,c int32
var d,L,N,O,x,y,P,r,Q,R,z,A,S,s,T,B int32
var C,D,E,h,t,u,v,U,V,n,e,f,o,ac,W,X int32
var Y,ad,ae,i,j,af,Z int32
F=0
k= *_i32(a,uint32(l0)+4)
p=k+37
q= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(l0)+8)
H=int32(*_i8(a,uint32(k)+36))
if H<=F{goto e
}
if uint32(q)<=uint32(G){goto e
}
I=0
*_u8(a,uint32(k)+36)=uint8(I)
ab= *_i32(a,uint32(k)+44)
*_i32(a,uint32(k)+44)=I
J=ab-1
K=1
i:w=K
l=J
b=aa
c=H
d=G
f:if w==0{goto j
}
if 3<uint32(c){goto k
}
if uint32(g)<=uint32(b){t=l
u=b
v=c
goto c
}
N=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c+p))=uint8(N)
O=1
x=b+O
y=int32(int64(N<<(uint(c<<3)%32))|int64(l))
P=4
r=c+O
if r==P{goto l
}
if uint32(g)<=uint32(x){goto m
}
Q=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(r+p))=uint8(Q)
R=2
z=b+R
A=int32(int64(Q<<(uint(r<<3)%32))|int64(y))
S=4
s=c+R
if s==S{goto n
}
if uint32(g)<=uint32(z){goto o
}
T=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(s+p))=uint8(T)
B=3
C=b+B
D=int32(int64(T<<(uint(s<<(uint(B)%32))%32))|int64(A))
E=4
h=c+B
if h==E{goto p
}
if uint32(C)<uint32(g){goto q
}
t=D
u=C
v=h
c:U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(U)+44)=t+1
*_u8(a,uint32(U)+36)=uint8(v)
i=u
j=d
b:if uint32(g)<=uint32(i){goto d
}
if uint32(j)<uint32(q){goto d
}
af= *_i32(a,uint32(l1))
if 0<af{goto d
}
*_i32(a,uint32(l1))=15
d: *_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+16)=j
return
e:J=F
K=0
goto i
g:w=0
l=e
b=f
c=o
d=Z
goto f
j:if uint32(g)<=uint32(b){i=b
j=d
goto b
}
L=0
if uint32(q)<=uint32(d){i=b
j=d
goto b
}
w=1
l=L
c=L
goto f
a:if 1114111<uint32(e){goto h
}
if e&2095104==55296{goto h
}
if uint32(e)<=65535{goto r
}
ac=int32(uint32(e)>>10)-10304
*_u16(a,uint32(d))=uint16(ac)
W=e&1023| -9216
X=d+2
if uint32(X)<uint32(q){goto s
}
*_i32(a,uint32(l1))=15
Y= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(Y)+116)=uint16(W)
ad=1
*_u8(a,uint32(Y)+65)=uint8(ad)
i=f
j=X
goto b
k:n=c
e=l
f=b
o=c
goto a
q:V=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(h+p))=uint8(V)
n=E
e=int32(int64(V<<(uint(h<<3)%32))|int64(D))
f=b+4
o=h
goto a
l:n=P
e=y
f=x
o=c
goto a
m:t=y
u=x
v=r
goto c
n:n=S
e=A
f=z
o=c
goto a
o:t=A
u=z
v=s
goto c
p:n=E
e=D
f=C
o=h
goto a
h: *_i32(a,uint32(l1))=12
ae= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ae)+36)=uint8(n)
i=f
j=d
goto b
r: *_u16(a,uint32(d))=uint16(e)
Z=d+2
goto g
s: *_u16(a,uint32(d)+2)=uint16(W)
Z=d+4
goto g
}
func Fn36154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,v,b,i,d,w,j,x,y,z,A,e,g,B,o int32
var C,D,E,F,G,H,k,I,n,J,K,L,N,O,P,p int32
var Q,R,q,S,T,U,V,W,X,Y,Z,h,aa,l,ab,ac int32
var ad,ae,af,ag,r,ah,ai,s,aj,ak,c,al,f int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
b=v-16
m.G0=b
i= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(i){goto g
}
d= *_i32(a,uint32(l2)+8)
w= *_i32(a,uint32(d)+20)
j=m.T0[w].(func(*base.Module,int32,int32)int32)(m,i,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(d))
z=m.T0[y].(func(*base.Module,int32)int32)(m,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z+i
*_i32(a,uint32(b)+8)=e
g= *_i32(a,uint32(l2)+12)
switch j-67{case 0:goto h
case 1,2,3,4,5,6,7,8,9:goto d
case 10:goto i
default:}
if j!=99{goto d
}
Z=int32(*_u8(a,uint32(g)+3))
if Z&8==0{goto d
}
h=e
j:if uint32(l1)<=uint32(h){goto k
}
aa= *_i32(a,uint32(d)+20)
l=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,h,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+12)=l
ac= *_i32(a,uint32(d))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+8)=ad+h
if l==63{goto l
}
af= *_i32(a,uint32(l2)+12)
ag= *_i32(a,uint32(af)+16)
if ag==l{goto m
}
s=l
n:c=s&159
b:al= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0))=al
*_i32(a,uint32(l3))=c
f=0
c:m.G0=b+16
return f
f:base.Wasm_trap_unreachable()
for{}
g:f= -104
goto c
a:return 0
d:aj=int32(*_u8(a,uint32(g)+3))
if aj&4==0{goto e
}
switch j-97{case 0:goto o
case 1:goto p
default:case 4:goto q
case 5:goto r
case 13:c=10
goto b
case 17:goto s
case 19:goto t
case 21:goto u
}
e:c=j
goto b
h:S=int32(*_u8(a,uint32(g)+5))
if S&8==0{goto d
}
if uint32(l1)<=uint32(e){goto v
}
T= *_i32(a,uint32(d)+20)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(d))
X=m.T0[W].(func(*base.Module,int32)int32)(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if U==45{goto w
}
f= -109
goto c
i:B=int32(*_u8(a,uint32(g)+5))
if B&16==0{goto d
}
o= -105
if uint32(l1)<=uint32(e){f=o
goto c
}
C= *_i32(a,uint32(d)+20)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d))
G=m.T0[F].(func(*base.Module,int32)int32)(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if D!=45{goto x
}
k=e+G
if uint32(l1)<=uint32(k){f=o
goto c
}
I= *_i32(a,uint32(d)+20)
n=m.T0[I].(func(*base.Module,int32,int32)int32)(m,k,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+12)=n
K= *_i32(a,uint32(d))
L=m.T0[K].(func(*base.Module,int32)int32)(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=L+k
O= *_i32(a,uint32(l2)+12)
P= *_i32(a,uint32(O)+16)
if P==n{goto y
}
q=n
z:c=q&127|128
goto b
x:f= -108
goto c
y:p=Fn36154(m,b+8,l1,l2,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p<0{f=p
goto c
}
R= *_i32(a,uint32(b)+12)
q=R
goto z
v:f= -106
goto c
w:h=e+X
goto j
k:f= -106
goto c
l:c=127
goto b
m:r=Fn36154(m,b+8,l1,l2,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if r<0{f=r
goto c
}
ai= *_i32(a,uint32(b)+12)
s=ai
goto n
u:ak=int32(*_u8(a,uint32(g)+5))
if ak&32==0{goto e
}
c=11
goto b
q:c=27
goto b
p:c=8
goto b
o:c=7
goto b
r:c=12
goto b
s:c=13
goto b
t:c=9
goto b
}
func Fn36176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var bf,c,P,aI,Q,h,bg,R,i,bh,S,q,bi,aJ,bj,bk int32
var bl,r,aK,bm,aL,C,bn,p,aM,bo,bp,bq,s,aN,br,aO int32
var D,bs,T,g,bt,U,o,bu,A,V,j,bv,aP,W,t,bw int32
var aQ,aR,bx,by,bz,u,aS,bA,aT,E,bB,F,aU,bC,bD,bE int32
var v,aV,bF,aW,B,bG,bH,k,l,b,n,bI,bJ,bK,bL,bM int32
var X,Y,aX,G,aY,Z,H,aZ,aa,bN,ab,ac,a0,ad,ae,af int32
var w,bO,d,e,f,bP,bQ,bR,bS,bT,ag,ah,a1,I,a2,ai int32
var J,a3,aj,bU,ak,al,a4,am,an,ao,x,bV,bW,bX,bY,bZ int32
var b0,ap,aq,a5,K,a6,ar,L,a7,as,b1,at,au,a8,av,aw int32
var ax,y,b2,a9,b3,b4,b5,b6,b7,ay,az,ba,N,bb,aA,O int32
var bc,aB,b8,aC,aD,bd,aE,aF,aG,z,b9,aH int32
var be int64
bf=m.G0
c=bf-16
m.G0=c
P= *_i32(a,uint32(l8)+140)
aI=1
*_i32(a,uint32(l8)+140)=P+aI
be=0
*_i64(a,uint32(c))=be
*_i64(a,uint32(c)+8)=be
*_i32(a,uint32(c)+4)=l2
Q=base.I32_wrap_i64(base.I64_extend_i32_u(aI)*base.I64_extend_i32_u(int32(56)))
h=Fn38022(m,Q)
a=m.M
if h==0{goto j
}
bg=int32(*_u8(a,uint32(h-4)))
if bg&3==0{goto j
}
if Q==0{goto j
}
base.MemoryFill(m,h,int32(0),Q)
j: *_i32(a,uint32(c))=h
if h==0{goto s
}
*_i32(a,uint32(h)+24)=P
*_i32(a,uint32(h))=10
*_i64(a,uint32(h)+12)=4294967297
R=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
i=Fn38022(m,R)
a=m.M
if i==0{goto k
}
bh=int32(*_u8(a,uint32(i-4)))
if bh&3==0{goto k
}
if R==0{goto k
}
base.MemoryFill(m,i,int32(0),R)
k: *_i32(a,uint32(c)+8)=i
if i==0{goto t
}
*_i32(a,uint32(i)+24)=P
*_i32(a,uint32(i))=10
*_i64(a,uint32(i)+12)=12884901890
if l7!=0{goto u
}
v:S=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
q=Fn38022(m,S)
a=m.M
if q==0{goto l
}
bi=int32(*_u8(a,uint32(q-4)))
if bi&3==0{goto l
}
if S==0{goto l
}
base.MemoryFill(m,q,int32(0),S)
l: *_i32(a,uint32(c)+12)=q
if q==0{goto w
}
*_i32(a,uint32(q))=10
aJ=7
bj=m.G0
bk=m.G4
if bj-bk<65536{goto x
}
bl=m.G0
m.G0=bl-32
r=Fn38024(m,1,56)
a=m.M
if r==0{aL=0
goto y
}
aK=Fn36165(m,aJ,3,c+4)
a=m.M
if aK==0{goto z
}
*_i32(a,uint32(r))=aJ
*_i32(a,uint32(r)+16)=aK
bm= *_i32(a,uint32(c))
*_i32(a,uint32(r)+12)=bm
aL=r
y:C=aL
A:bn=m.G0
m.G0=bn+32
if C==0{k=l2
l=i
b=h
n=q
goto e
}
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=C
*_i64(a,uint32(c)+8)=0
p=0
aM=8
bo=m.G0
bp=m.G4
if bo-bp<65536{goto B
}
bq=m.G0
m.G0=bq-32
s=Fn38024(m,1,56)
a=m.M
if s==0{aO=p
goto C
}
aN=Fn36165(m,aM,1,c+4)
a=m.M
if aN==0{goto D
}
*_i32(a,uint32(s))=aM
*_i32(a,uint32(s)+16)=aN
br= *_i32(a,uint32(c))
*_i32(a,uint32(s)+12)=br
aO=s
C:D=aO
E:bs=m.G0
m.G0=bs+32
if D==0{goto F
}
T=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
g=Fn38022(m,T)
a=m.M
if g==0{goto m
}
bt=int32(*_u8(a,uint32(g-4)))
if bt&3==0{goto m
}
if T==0{goto m
}
base.MemoryFill(m,g,int32(0),T)
m:if g==0{goto G
}
*_i32(a,uint32(g)+24)=1
*_i32(a,uint32(g)+20)=l5
*_i32(a,uint32(g)+16)=l4
*_i32(a,uint32(g))=4
*_i32(a,uint32(g)+12)=D
*_i32(a,uint32(c))=g
if l6==0{goto H
}
U=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
o=Fn38022(m,U)
a=m.M
if o==0{goto n
}
bu=int32(*_u8(a,uint32(o-4)))
if bu&3==0{goto n
}
if U==0{goto n
}
base.MemoryFill(m,o,int32(0),U)
n:if o==0{goto I
}
*_i32(a,uint32(o)+16)=2
*_i32(a,uint32(o))=5
*_i32(a,uint32(o)+12)=g
*_i32(a,uint32(c))=o
A=o
J:V=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
j=Fn38022(m,V)
a=m.M
if j==0{goto o
}
bv=int32(*_u8(a,uint32(j-4)))
if bv&3==0{goto o
}
if V==0{goto o
}
base.MemoryFill(m,j,int32(0),V)
o: *_i32(a,uint32(c)+4)=j
if j==0{goto K
}
*_i32(a,uint32(j)+24)=l1
*_i32(a,uint32(j))=10
*_i64(a,uint32(j)+12)=8589934594
W=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
t=Fn38022(m,W)
a=m.M
if t==0{goto p
}
bw=int32(*_u8(a,uint32(t-4)))
if bw&3==0{goto p
}
if W==0{goto p
}
base.MemoryFill(m,t,int32(0),W)
p: *_i32(a,uint32(c)+8)=t
if t==0{goto L
}
*_i32(a,uint32(t))=10
aQ=7
aR=c|4
bx=m.G0
by=m.G4
if bx-by<65536{goto M
}
bz=m.G0
m.G0=bz-32
u=Fn38024(m,1,56)
a=m.M
if u==0{aT=0
goto N
}
aS=Fn36165(m,aQ,1,aR+4)
a=m.M
if aS==0{goto O
}
*_i32(a,uint32(u))=aQ
*_i32(a,uint32(u)+16)=aS
bA= *_i32(a,uint32(aR))
*_i32(a,uint32(u)+12)=bA
aT=u
N:E=aT
P:bB=m.G0
m.G0=bB+32
if E==0{goto Q
}
F=0
*_i32(a,uint32(c)+8)=F
*_i32(a,uint32(c)+4)=E
aU=8
bC=m.G0
bD=m.G4
if bC-bD<65536{goto R
}
bE=m.G0
m.G0=bE-32
v=Fn38024(m,1,56)
a=m.M
if v==0{aW=F
goto S
}
aV=Fn36165(m,aU,1,c+4)
a=m.M
if aV==0{goto T
}
*_i32(a,uint32(v))=aU
*_i32(a,uint32(v)+16)=aV
bF= *_i32(a,uint32(c))
*_i32(a,uint32(v)+12)=bF
aW=v
S:B=aW
U:bG=m.G0
m.G0=bG+32
if B==0{k=E
l=F
b=A
n=p
goto e
}
if l7!=0{goto V
}
W: *_i32(a,uint32(l0))=B
aH=F
q:m.G0=c+16
return aH
r:if d!=0{goto X
}
Y:if e!=0{goto Z
}
aa:a9= -5
if f==0{aH=a9
goto q
}
b3=m.G0
b4=m.G4
if b3-b4<65536{goto ab
}
b5=m.G0
m.G0=b5-32
if f==0{goto a
}
b6= *_i32(a,uint32(f))
switch b6{case 0:goto ac
case 1:goto ad
default:case 3:goto ae
case 4:goto af
case 5:goto ag
case 6:goto ah
case 7,8:goto ai
}
a:b9=m.G0
m.G0=b9+32
Fn38023(m,f)
a=m.M
aH=a9
goto q
s:d=l2
e=0
f=l3
goto r
e:bI=m.G0
bJ=m.G4
if bI-bJ<65536{goto aj
}
bK=m.G0
m.G0=bK-32
if b==0{goto b
}
bL= *_i32(a,uint32(b))
switch bL{case 0:goto ak
case 1:goto al
default:case 3:goto am
case 4:goto an
case 5:goto ao
case 6:goto ap
case 7,8:goto aq
}
b:bO=m.G0
m.G0=bO+32
Fn38023(m,b)
a=m.M
d=k
e=l
f=n
goto r
t:k=l2
l=0
b=h
n=l3
goto e
u: *_i32(a,uint32(i)+4)=16777216
goto v
w:k=l2
l=i
b=h
n=0
goto e
x:base.Wasm_trap_unreachable()
for{}
z:Fn36136(m,r)
a=m.M
Fn38023(m,r)
a=m.M
C=0
goto A
B:base.Wasm_trap_unreachable()
for{}
D:Fn36136(m,s)
a=m.M
Fn38023(m,s)
a=m.M
D=0
goto E
F:k=l3
l=0
b=C
n=p
goto e
G:k=l3
l=0
b=D
n=p
goto e
H:A=g
goto J
I:k=l3
l=0
b=g
n=p
goto e
K:aP=0
k=aP
l=aP
b=A
n=p
goto e
L:k=j
l=0
b=A
n=p
goto e
M:base.Wasm_trap_unreachable()
for{}
O:Fn36136(m,u)
a=m.M
Fn38023(m,u)
a=m.M
E=0
goto P
Q:k=j
l=t
b=A
n=p
goto e
R:base.Wasm_trap_unreachable()
for{}
T:Fn36136(m,v)
a=m.M
Fn38023(m,v)
a=m.M
B=0
goto U
V:bH= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=bH|524288
goto W
aj:base.Wasm_trap_unreachable()
for{}
f:Fn38023(m,w)
a=m.M
goto b
ap:ae= *_i32(a,uint32(b)+12)
if ae!=0{goto ar
}
as:af= *_i32(a,uint32(b)+32)
if af==0{goto b
}
Fn36136(m,af)
a=m.M
w=af
goto f
an:ad= *_i32(a,uint32(b)+12)
if ad==0{goto b
}
Fn36136(m,ad)
a=m.M
w=ad
goto f
am:a0= *_i32(a,uint32(b)+40)
if a0==0{goto b
}
w=a0
goto f
ao:aa= *_i32(a,uint32(b)+12)
if aa!=0{goto at
}
au:bN= *_i32(a,uint32(b)+16)
if bN!=3{goto b
}
ab= *_i32(a,uint32(b)+20)
if ab!=0{goto av
}
aw:ac= *_i32(a,uint32(b)+24)
if ac==0{goto b
}
Fn36136(m,ac)
a=m.M
w=ac
goto f
al:H= *_i32(a,uint32(b)+48)
if H==0{goto b
}
aZ= *_i32(a,uint32(H))
if aZ==0{w=H
goto f
}
Fn38023(m,aZ)
a=m.M
w=H
goto f
aq:Y= *_i32(a,uint32(b)+12)
if Y!=0{goto ax
}
ay:aX= *_i32(a,uint32(b)+16)
if aX==0{goto b
}
G=aX
az:aY= *_i32(a,uint32(G)+16)
Z= *_i32(a,uint32(G)+12)
if Z!=0{goto aA
}
aB:Fn38023(m,G)
a=m.M
if aY!=0{G=aY
goto az
}
goto b
ak:bM= *_i32(a,uint32(b)+48)
if bM==0{goto b
}
X= *_i32(a,uint32(b)+12)
if X==0{goto b
}
if X!=b+24{w=X
goto f
}
goto b
ax:Fn36136(m,Y)
a=m.M
Fn38023(m,Y)
a=m.M
goto ay
aA:Fn36136(m,Z)
a=m.M
Fn38023(m,Z)
a=m.M
goto aB
at:Fn36136(m,aa)
a=m.M
Fn38023(m,aa)
a=m.M
goto au
av:Fn36136(m,ab)
a=m.M
Fn38023(m,ab)
a=m.M
goto aw
ar:Fn36136(m,ae)
a=m.M
Fn38023(m,ae)
a=m.M
goto as
X:bP=m.G0
bQ=m.G4
if bP-bQ<65536{goto aC
}
bR=m.G0
m.G0=bR-32
if d==0{goto c
}
bS= *_i32(a,uint32(d))
switch bS{case 0:goto aD
case 1:goto aE
default:case 3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto aI
case 7,8:goto aJ
}
c:bV=m.G0
m.G0=bV+32
Fn38023(m,d)
a=m.M
goto Y
aC:base.Wasm_trap_unreachable()
for{}
g:Fn38023(m,x)
a=m.M
goto c
aI:an= *_i32(a,uint32(d)+12)
if an!=0{goto aK
}
aL:ao= *_i32(a,uint32(d)+32)
if ao==0{goto c
}
Fn36136(m,ao)
a=m.M
x=ao
goto g
aG:am= *_i32(a,uint32(d)+12)
if am==0{goto c
}
Fn36136(m,am)
a=m.M
x=am
goto g
aF:a4= *_i32(a,uint32(d)+40)
if a4==0{goto c
}
x=a4
goto g
aH:aj= *_i32(a,uint32(d)+12)
if aj!=0{goto aM
}
aN:bU= *_i32(a,uint32(d)+16)
if bU!=3{goto c
}
ak= *_i32(a,uint32(d)+20)
if ak!=0{goto aO
}
aP:al= *_i32(a,uint32(d)+24)
if al==0{goto c
}
Fn36136(m,al)
a=m.M
x=al
goto g
aE:J= *_i32(a,uint32(d)+48)
if J==0{goto c
}
a3= *_i32(a,uint32(J))
if a3==0{x=J
goto g
}
Fn38023(m,a3)
a=m.M
x=J
goto g
aJ:ah= *_i32(a,uint32(d)+12)
if ah!=0{goto aQ
}
aR:a1= *_i32(a,uint32(d)+16)
if a1==0{goto c
}
I=a1
aS:a2= *_i32(a,uint32(I)+16)
ai= *_i32(a,uint32(I)+12)
if ai!=0{goto aT
}
aU:Fn38023(m,I)
a=m.M
if a2!=0{I=a2
goto aS
}
goto c
aD:bT= *_i32(a,uint32(d)+48)
if bT==0{goto c
}
ag= *_i32(a,uint32(d)+12)
if ag==0{goto c
}
if ag!=d+24{x=ag
goto g
}
goto c
aQ:Fn36136(m,ah)
a=m.M
Fn38023(m,ah)
a=m.M
goto aR
aT:Fn36136(m,ai)
a=m.M
Fn38023(m,ai)
a=m.M
goto aU
aM:Fn36136(m,aj)
a=m.M
Fn38023(m,aj)
a=m.M
goto aN
aO:Fn36136(m,ak)
a=m.M
Fn38023(m,ak)
a=m.M
goto aP
aK:Fn36136(m,an)
a=m.M
Fn38023(m,an)
a=m.M
goto aL
Z:bW=m.G0
bX=m.G4
if bW-bX<65536{goto aV
}
bY=m.G0
m.G0=bY-32
if e==0{goto d
}
bZ= *_i32(a,uint32(e))
switch bZ{case 0:goto aW
case 1:goto aX
default:case 3:goto aY
case 4:goto aZ
case 5:goto a0
case 6:goto a1
case 7,8:goto a2
}
d:b2=m.G0
m.G0=b2+32
Fn38023(m,e)
a=m.M
goto aa
aV:base.Wasm_trap_unreachable()
for{}
h:Fn38023(m,y)
a=m.M
goto d
a1:aw= *_i32(a,uint32(e)+12)
if aw!=0{goto a3
}
a4:ax= *_i32(a,uint32(e)+32)
if ax==0{goto d
}
Fn36136(m,ax)
a=m.M
y=ax
goto h
aZ:av= *_i32(a,uint32(e)+12)
if av==0{goto d
}
Fn36136(m,av)
a=m.M
y=av
goto h
aY:a8= *_i32(a,uint32(e)+40)
if a8==0{goto d
}
y=a8
goto h
a0:as= *_i32(a,uint32(e)+12)
if as!=0{goto a5
}
a6:b1= *_i32(a,uint32(e)+16)
if b1!=3{goto d
}
at= *_i32(a,uint32(e)+20)
if at!=0{goto a7
}
a8:au= *_i32(a,uint32(e)+24)
if au==0{goto d
}
Fn36136(m,au)
a=m.M
y=au
goto h
aX:L= *_i32(a,uint32(e)+48)
if L==0{goto d
}
a7= *_i32(a,uint32(L))
if a7==0{y=L
goto h
}
Fn38023(m,a7)
a=m.M
y=L
goto h
a2:aq= *_i32(a,uint32(e)+12)
if aq!=0{goto a9
}
ba:a5= *_i32(a,uint32(e)+16)
if a5==0{goto d
}
K=a5
bb:a6= *_i32(a,uint32(K)+16)
ar= *_i32(a,uint32(K)+12)
if ar!=0{goto bc
}
bd:Fn38023(m,K)
a=m.M
if a6!=0{K=a6
goto bb
}
goto d
aW:b0= *_i32(a,uint32(e)+48)
if b0==0{goto d
}
ap= *_i32(a,uint32(e)+12)
if ap==0{goto d
}
if ap!=e+24{y=ap
goto h
}
goto d
a9:Fn36136(m,aq)
a=m.M
Fn38023(m,aq)
a=m.M
goto ba
bc:Fn36136(m,ar)
a=m.M
Fn38023(m,ar)
a=m.M
goto bd
a5:Fn36136(m,as)
a=m.M
Fn38023(m,as)
a=m.M
goto a6
a7:Fn36136(m,at)
a=m.M
Fn38023(m,at)
a=m.M
goto a8
a3:Fn36136(m,aw)
a=m.M
Fn38023(m,aw)
a=m.M
goto a4
ab:base.Wasm_trap_unreachable()
for{}
i:Fn38023(m,z)
a=m.M
goto a
ah:aF= *_i32(a,uint32(f)+12)
if aF!=0{goto be
}
bf:aG= *_i32(a,uint32(f)+32)
if aG==0{goto a
}
Fn36136(m,aG)
a=m.M
z=aG
goto i
af:aE= *_i32(a,uint32(f)+12)
if aE==0{goto a
}
Fn36136(m,aE)
a=m.M
z=aE
goto i
ae:bd= *_i32(a,uint32(f)+40)
if bd==0{goto a
}
z=bd
goto i
ag:aB= *_i32(a,uint32(f)+12)
if aB!=0{goto bg
}
bh:b8= *_i32(a,uint32(f)+16)
if b8!=3{goto a
}
aC= *_i32(a,uint32(f)+20)
if aC!=0{goto bi
}
bj:aD= *_i32(a,uint32(f)+24)
if aD==0{goto a
}
Fn36136(m,aD)
a=m.M
z=aD
goto i
ad:O= *_i32(a,uint32(f)+48)
if O==0{goto a
}
bc= *_i32(a,uint32(O))
if bc==0{z=O
goto i
}
Fn38023(m,bc)
a=m.M
z=O
goto i
ai:az= *_i32(a,uint32(f)+12)
if az!=0{goto bk
}
bl:ba= *_i32(a,uint32(f)+16)
if ba==0{goto a
}
N=ba
bm:bb= *_i32(a,uint32(N)+16)
aA= *_i32(a,uint32(N)+12)
if aA!=0{goto bn
}
bo:Fn38023(m,N)
a=m.M
if bb!=0{N=bb
goto bm
}
goto a
ac:b7= *_i32(a,uint32(f)+48)
if b7==0{goto a
}
ay= *_i32(a,uint32(f)+12)
if ay==0{goto a
}
if ay!=f+24{z=ay
goto i
}
goto a
bk:Fn36136(m,az)
a=m.M
Fn38023(m,az)
a=m.M
goto bl
bn:Fn36136(m,aA)
a=m.M
Fn38023(m,aA)
a=m.M
goto bo
bg:Fn36136(m,aB)
a=m.M
Fn38023(m,aB)
a=m.M
goto bh
bi:Fn36136(m,aC)
a=m.M
Fn38023(m,aC)
a=m.M
goto bj
be:Fn36136(m,aF)
a=m.M
Fn38023(m,aF)
a=m.M
goto bf
}
func Fn36916(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dk,b,aw,dl,c,dm,ax,ay,P,aj,Q,dn,ak,R,az,al int32
var do,dp,aA,dq,dr,aB,ds,aC,aD,dt,du,dv,dw,dx,dy,dz int32
var dA,dB,dC,dD,dE,dF,dG,dH,dI,am,an,ao,ap,S,T,q int32
var aE,K,l,aF,d,aG,aH,h,aI,aJ,aK,x,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,y,aV,aW,aX,aY,aZ,a0,aq,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,r,bh int32
var L,n,bi,e,bj,bk,i,bl,bm,bn,z,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,A,by,bz,bA,bB,bC,bD,ar,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,s,bU,N int32
var o,bV,f,bW,bX,j,bY,bZ,b0,B,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,C,cb,cc,cd,ce,cf,cg,as,ch,ci,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,t,cx,O,p int32
var cy,g,cz,cA,k,cB,cC,cD,D,cE,cF,cG,cH,cI,cJ,cK int32
var cL,cM,cN,E,cO,cP,cQ,cR,cS,cT,at,cU,cV,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,au,U,db,dc int32
var dd,dJ,dK,de,dL,dM,df,dN,dO,dP,dQ,dg,dR,dS,dT,dU int32
var dV,dW,dX,dY,av,dZ,V,d0,d1,d2,d3,d4,d5,d6,W,X int32
var Y,d7,Z,F,u,d8,aa,d9,ab,G,ea,ac,H,eb,ec,ed int32
var ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et int32
var eu,dh,ev,ew,ex,ey,ad,w,ae,ez,af,I,v,eA,ag,eB int32
var ah,eC,ai,J,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO int32
var eP,eQ,eR,eS int32
var eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8 int64
var e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,di,dj int64
dk=m.G0
b=dk-528
m.G0=b
aw=b+80
dl=m.G0
c=dl-176
m.G0=c
dm= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=dm
ax=4
eT= *_i64(a,uint32(l2+ax))
*_i64(a,uint32(c)+4)=eT
ay= *_i32(a,uint32(l2+12))
*_i32(a,uint32(c)+12)=ay
P=c
aj=ay
Q=ax
for{if Q&3!=0{aB=aj
}else{dn=int32(*_u8(a,uint32(int32(uint32(Q)>>2))+uint32(_consts[146])))
ak=24
R=base.I32_rotl(aj,ak)
az=8
al=255
do=int32(*_u8(a,uint32(int32(uint32(R)>>(uint(az)%32))&al)+uint32(_consts[147])))
dp=int32(*_u8(a,uint32(R&al)+uint32(_consts[147])))
aA=16
dq=int32(*_u8(a,uint32(int32(uint32(R)>>(uint(aA)%32))&al)+uint32(_consts[147])))
dr=int32(*_u8(a,uint32(int32(uint32(R)>>(uint(ak)%32)))+uint32(_consts[147])))
aB=dn^(do<<(uint(az)%32)|dp|dq<<(uint(aA)%32)|dr<<(uint(ak)%32))
}
ds= *_i32(a,uint32(P))
aC=aB^ds
*_i32(a,uint32(P+16))=aC
aD=Q+1
if aD!=44{P=P+4
aj=aC
Q=aD
continue
}
break
break
}
dt= *_i32(a,uint32(c))
*_i32(a,uint32(aw))=dt
eU= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b+84))=eU
eV= *_i64(a,uint32(c)+12)
*_i64(a,uint32(b+92))=eV
eW= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b+100))=eW
eX= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b+108))=eX
eY= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b+116))=eY
eZ= *_i64(a,uint32(c)+44)
*_i64(a,uint32(b+124))=eZ
e0= *_i64(a,uint32(c)+52)
*_i64(a,uint32(b+132))=e0
du= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b+140))=du
dv= *_i32(a,uint32(c)+64)
*_i32(a,uint32(aw- -64))=dv
e1= *_i64(a,uint32(c)+68)
*_i64(a,uint32(b+148))=e1
e2= *_i64(a,uint32(c)+76)
*_i64(a,uint32(b+156))=e2
e3= *_i64(a,uint32(c)+84)
*_i64(a,uint32(b+164))=e3
e4= *_i64(a,uint32(c)+92)
*_i64(a,uint32(b+172))=e4
e5= *_i64(a,uint32(c)+100)
*_i64(a,uint32(b+180))=e5
e6= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b+188))=e6
e7= *_i64(a,uint32(c)+116)
*_i64(a,uint32(b+196))=e7
dw= *_i32(a,uint32(c)+124)
*_i32(a,uint32(b+204))=dw
dx= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b+208))=dx
dy= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b+212))=dy
dz= *_i32(a,uint32(c)+136)
*_i32(a,uint32(b+216))=dz
dA= *_i32(a,uint32(c)+140)
*_i32(a,uint32(b+220))=dA
dB= *_i32(a,uint32(c)+144)
*_i32(a,uint32(b+224))=dB
dC= *_i32(a,uint32(c)+148)
*_i32(a,uint32(b+228))=dC
dD= *_i32(a,uint32(c)+152)
*_i32(a,uint32(b+232))=dD
dE= *_i32(a,uint32(c)+156)
*_i32(a,uint32(b+236))=dE
dF= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b+240))=dF
dG= *_i32(a,uint32(c)+164)
*_i32(a,uint32(b+244))=dG
dH= *_i32(a,uint32(c)+168)
*_i32(a,uint32(b+248))=dH
dI= *_i32(a,uint32(c)+172)
*_i32(a,uint32(b+252))=dI
m.G0=c+176
am=int32(*_u16(a,uint32(l1+6)))
*_i32(a,uint32(b)+348)=am
an=int32(*_u16(a,uint32(l1+4)))
*_i32(a,uint32(b)+344)=an
ao=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(b)+336)=ao
ap=int32(*_u16(a,uint32(l1+2)))
*_i32(a,uint32(b)+340)=ap
e8= *_i64(a,uint32(b)+344)
*_i64(a,uint32(b)+72)=e8
e9= *_i64(a,uint32(b)+336)
*_i64(a,uint32(b)+64)=e9
S=b+320
T=b- -64
q= *_i32(a,uint32(T))
aE=24
K=int32(uint32(q)>>(uint(aE)%32))
l=1
aF=K<<(uint(l)%32)
d=27
aG=aF^q>>31&d
aH=aG^K
h=7
aI=aH<<(uint(l)%32)
aJ=int32(uint32(base.I32_extend8_s(aH))>>(uint(h)%32))&d^aI
aK=16
x=int32(uint32(q)>>(uint(aK)%32))
aL=x<<(uint(l)%32)
aM=int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&d^aL
aN=aM<<(uint(l)%32)
aO=aN^int32(uint32(base.I32_extend8_s(aL))>>(uint(h)%32))&d
aP=aO^x
aQ=q<<(uint(l)%32)
aR=aQ^int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&d
aS=aR<<(uint(l)%32)
aT=aS^int32(uint32(base.I32_extend8_s(aQ))>>(uint(h)%32))&d
aU=8
y=int32(uint32(q)>>(uint(aU)%32))
aV=y<<(uint(l)%32)
aW=int32(uint32(base.I32_extend8_s(y))>>(uint(h)%32))&d^aV
aX=aW^y
aY=aX<<(uint(l)%32)
aZ=int32(uint32(base.I32_extend8_s(aX))>>(uint(h)%32))&d^aY
a0=aZ^y
aq=255
a1=q^aR
a2=a1<<(uint(l)%32)
a3=int32(uint32(base.I32_extend8_s(a1))>>(uint(h)%32))&d^a2
a4=a3^q
a5=aW<<(uint(l)%32)
a6=a5^int32(uint32(base.I32_extend8_s(aV))>>(uint(h)%32))&d
a7=a6^y
a8=x^aM
a9=a8<<(uint(l)%32)
ba=int32(uint32(base.I32_extend8_s(a8))>>(uint(h)%32))&d^a9
bb=aG<<(uint(l)%32)
bc=bb^int32(uint32(base.I32_extend8_s(aF))>>(uint(h)%32))&d
bd=K^bc
be=x^ba
bf=q^aT
bg=K^aJ
*_i32(a,uint32(S))=((aJ^aP)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(aI))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aS))>>(uint(h)%32))&d^aT<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(aP))>>(uint(h)%32))&d^a0<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(a0))>>(uint(h)%32))&d^q^K^x)&aq<<(uint(aU)%32)|((a4^(a7^ba))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(a9))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(bb))>>(uint(h)%32))&d^bc<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(a7))>>(uint(h)%32))&d^int32(uint32(base.I32_extend8_s(a4))>>(uint(h)%32))&d^K^x^y)&aq|(int32(uint32(base.I32_extend8_s(a5))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(a2))>>(uint(h)%32))&d^bd<<(uint(l)%32))^a6<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bd))>>(uint(h)%32))&d^(a3^be)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(be))>>(uint(h)%32))&d^q^K^y)&aq<<(uint(aK)%32)|(int32(uint32(base.I32_extend8_s(aY))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aN))>>(uint(h)%32))&d^(aO^bf)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(h)%32))&d)^(bg^aZ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(h)%32))&d^q^x^y)<<(uint(aE)%32)
r= *_i32(a,uint32(T)+4)
bh=24
L=int32(uint32(r)>>(uint(bh)%32))
n=1
bi=L<<(uint(n)%32)
e=27
bj=bi^r>>31&e
bk=bj^L
i=7
bl=bk<<(uint(n)%32)
bm=int32(uint32(base.I32_extend8_s(bk))>>(uint(i)%32))&e^bl
bn=16
z=int32(uint32(r)>>(uint(bn)%32))
bo=z<<(uint(n)%32)
bp=int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&e^bo
bq=bp<<(uint(n)%32)
br=bq^int32(uint32(base.I32_extend8_s(bo))>>(uint(i)%32))&e
bs=br^z
bt=r<<(uint(n)%32)
bu=bt^int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&e
bv=bu<<(uint(n)%32)
bw=bv^int32(uint32(base.I32_extend8_s(bt))>>(uint(i)%32))&e
bx=8
A=int32(uint32(r)>>(uint(bx)%32))
by=A<<(uint(n)%32)
bz=int32(uint32(base.I32_extend8_s(A))>>(uint(i)%32))&e^by
bA=bz^A
bB=bA<<(uint(n)%32)
bC=int32(uint32(base.I32_extend8_s(bA))>>(uint(i)%32))&e^bB
bD=bC^A
ar=255
bE=r^bu
bF=bE<<(uint(n)%32)
bG=int32(uint32(base.I32_extend8_s(bE))>>(uint(i)%32))&e^bF
bH=bG^r
bI=bz<<(uint(n)%32)
bJ=bI^int32(uint32(base.I32_extend8_s(by))>>(uint(i)%32))&e
bK=bJ^A
bL=z^bp
bM=bL<<(uint(n)%32)
bN=int32(uint32(base.I32_extend8_s(bL))>>(uint(i)%32))&e^bM
bO=bj<<(uint(n)%32)
bP=bO^int32(uint32(base.I32_extend8_s(bi))>>(uint(i)%32))&e
bQ=L^bP
bR=z^bN
bS=r^bw
bT=L^bm
*_i32(a,uint32(S)+4)=((bm^bs)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bl))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bv))>>(uint(i)%32))&e^bw<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(i)%32))&e^bD<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bD))>>(uint(i)%32))&e^r^L^z)&ar<<(uint(bx)%32)|((bH^(bK^bN))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bM))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bO))>>(uint(i)%32))&e^bP<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bK))>>(uint(i)%32))&e^int32(uint32(base.I32_extend8_s(bH))>>(uint(i)%32))&e^L^z^A)&ar|(int32(uint32(base.I32_extend8_s(bI))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bF))>>(uint(i)%32))&e^bQ<<(uint(n)%32))^bJ<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(i)%32))&e^(bG^bR)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(i)%32))&e^r^L^A)&ar<<(uint(bn)%32)|(int32(uint32(base.I32_extend8_s(bB))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bq))>>(uint(i)%32))&e^(br^bS)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(i)%32))&e)^(bT^bC)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&e^r^z^A)<<(uint(bh)%32)
s= *_i32(a,uint32(T)+8)
bU=24
N=int32(uint32(s)>>(uint(bU)%32))
o=1
bV=N<<(uint(o)%32)
f=27
bW=bV^s>>31&f
bX=bW^N
j=7
bY=bX<<(uint(o)%32)
bZ=int32(uint32(base.I32_extend8_s(bX))>>(uint(j)%32))&f^bY
b0=16
B=int32(uint32(s)>>(uint(b0)%32))
b1=B<<(uint(o)%32)
b2=int32(uint32(base.I32_extend8_s(B))>>(uint(j)%32))&f^b1
b3=b2<<(uint(o)%32)
b4=b3^int32(uint32(base.I32_extend8_s(b1))>>(uint(j)%32))&f
b5=b4^B
b6=s<<(uint(o)%32)
b7=b6^int32(uint32(base.I32_extend8_s(s))>>(uint(j)%32))&f
b8=b7<<(uint(o)%32)
b9=b8^int32(uint32(base.I32_extend8_s(b6))>>(uint(j)%32))&f
ca=8
C=int32(uint32(s)>>(uint(ca)%32))
cb=C<<(uint(o)%32)
cc=int32(uint32(base.I32_extend8_s(C))>>(uint(j)%32))&f^cb
cd=cc^C
ce=cd<<(uint(o)%32)
cf=int32(uint32(base.I32_extend8_s(cd))>>(uint(j)%32))&f^ce
cg=cf^C
as=255
ch=s^b7
ci=ch<<(uint(o)%32)
cj=int32(uint32(base.I32_extend8_s(ch))>>(uint(j)%32))&f^ci
ck=cj^s
cl=cc<<(uint(o)%32)
cm=cl^int32(uint32(base.I32_extend8_s(cb))>>(uint(j)%32))&f
cn=cm^C
co=B^b2
cp=co<<(uint(o)%32)
cq=int32(uint32(base.I32_extend8_s(co))>>(uint(j)%32))&f^cp
cr=bW<<(uint(o)%32)
cs=cr^int32(uint32(base.I32_extend8_s(bV))>>(uint(j)%32))&f
ct=N^cs
cu=B^cq
cv=s^b9
cw=N^bZ
*_i32(a,uint32(S)+8)=((bZ^b5)<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(bY))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b8))>>(uint(j)%32))&f^b9<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(b5))>>(uint(j)%32))&f^cg<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cg))>>(uint(j)%32))&f^s^N^B)&as<<(uint(ca)%32)|((ck^(cn^cq))<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(cp))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(cr))>>(uint(j)%32))&f^cs<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(cn))>>(uint(j)%32))&f^int32(uint32(base.I32_extend8_s(ck))>>(uint(j)%32))&f^N^B^C)&as|(int32(uint32(base.I32_extend8_s(cl))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(ci))>>(uint(j)%32))&f^ct<<(uint(o)%32))^cm<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(ct))>>(uint(j)%32))&f^(cj^cu)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cu))>>(uint(j)%32))&f^s^N^C)&as<<(uint(b0)%32)|(int32(uint32(base.I32_extend8_s(ce))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b3))>>(uint(j)%32))&f^(b4^cv)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cv))>>(uint(j)%32))&f)^(cw^cf)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cw))>>(uint(j)%32))&f^s^B^C)<<(uint(bU)%32)
t= *_i32(a,uint32(T)+12)
cx=24
O=int32(uint32(t)>>(uint(cx)%32))
p=1
cy=O<<(uint(p)%32)
g=27
cz=cy^t>>31&g
cA=cz^O
k=7
cB=cA<<(uint(p)%32)
cC=int32(uint32(base.I32_extend8_s(cA))>>(uint(k)%32))&g^cB
cD=16
D=int32(uint32(t)>>(uint(cD)%32))
cE=D<<(uint(p)%32)
cF=int32(uint32(base.I32_extend8_s(D))>>(uint(k)%32))&g^cE
cG=cF<<(uint(p)%32)
cH=cG^int32(uint32(base.I32_extend8_s(cE))>>(uint(k)%32))&g
cI=cH^D
cJ=t<<(uint(p)%32)
cK=cJ^int32(uint32(base.I32_extend8_s(t))>>(uint(k)%32))&g
cL=cK<<(uint(p)%32)
cM=cL^int32(uint32(base.I32_extend8_s(cJ))>>(uint(k)%32))&g
cN=8
E=int32(uint32(t)>>(uint(cN)%32))
cO=E<<(uint(p)%32)
cP=int32(uint32(base.I32_extend8_s(E))>>(uint(k)%32))&g^cO
cQ=cP^E
cR=cQ<<(uint(p)%32)
cS=int32(uint32(base.I32_extend8_s(cQ))>>(uint(k)%32))&g^cR
cT=cS^E
at=255
cU=t^cK
cV=cU<<(uint(p)%32)
cW=int32(uint32(base.I32_extend8_s(cU))>>(uint(k)%32))&g^cV
cX=cW^t
cY=cP<<(uint(p)%32)
cZ=cY^int32(uint32(base.I32_extend8_s(cO))>>(uint(k)%32))&g
c0=cZ^E
c1=D^cF
c2=c1<<(uint(p)%32)
c3=int32(uint32(base.I32_extend8_s(c1))>>(uint(k)%32))&g^c2
c4=cz<<(uint(p)%32)
c5=c4^int32(uint32(base.I32_extend8_s(cy))>>(uint(k)%32))&g
c6=O^c5
c7=D^c3
c8=t^cM
c9=O^cC
*_i32(a,uint32(S)+12)=((cC^cI)<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(cB))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cL))>>(uint(k)%32))&g^cM<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(cI))>>(uint(k)%32))&g^cT<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(cT))>>(uint(k)%32))&g^t^O^D)&at<<(uint(cN)%32)|((cX^(c0^c3))<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(c2))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(c4))>>(uint(k)%32))&g^c5<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(c0))>>(uint(k)%32))&g^int32(uint32(base.I32_extend8_s(cX))>>(uint(k)%32))&g^O^D^E)&at|(int32(uint32(base.I32_extend8_s(cY))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cV))>>(uint(k)%32))&g^c6<<(uint(p)%32))^cZ<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c6))>>(uint(k)%32))&g^(cW^c7)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c7))>>(uint(k)%32))&g^t^O^E)&at<<(uint(cD)%32)|(int32(uint32(base.I32_extend8_s(cR))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cG))>>(uint(k)%32))&g^(cH^c8)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c8))>>(uint(k)%32))&g)^(c9^cS)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c9))>>(uint(k)%32))&g^t^D^E)<<(uint(cx)%32)
da=b+352
base.MemoryCopy(m,da,b+80,int32(176))
au=0
for{U=da+au
db=U+28
dc=16
dd=U+dc
dJ= *_i32(a,uint32(dd))
dK=Fn36896(m,dJ)
a=m.M
de=U+20
dL= *_i32(a,uint32(de))
dM=Fn36896(m,dL)
a=m.M
df=U+24
dN= *_i32(a,uint32(df))
dO=Fn36896(m,dN)
a=m.M
dP= *_i32(a,uint32(db))
dQ=Fn36896(m,dP)
a=m.M
*_i32(a,uint32(db))=dQ
*_i32(a,uint32(df))=dO
*_i32(a,uint32(de))=dM
*_i32(a,uint32(dd))=dK
dg=au+dc
if dg!=144{au=dg
continue
}
break
break
}
dR= *_i32(a,uint32(l1+20))
dS= *_i32(a,uint32(b)+524)
*_i32(a,uint32(b)+316)=am^(dR^dS)
dT= *_i32(a,uint32(l1+16))
dU= *_i32(a,uint32(b)+520)
*_i32(a,uint32(b)+312)=an^(dT^dU)
dV= *_i32(a,uint32(l1+12))
dW= *_i32(a,uint32(b)+516)
*_i32(a,uint32(b)+308)=ap^(dV^dW)
dX= *_i32(a,uint32(l1+8))
dY= *_i32(a,uint32(b)+512)
*_i32(a,uint32(b)+304)=ao^(dX^dY)
av=0
for{dZ= *_i32(a,uint32(b)+324)
V=b+352+av
d0= *_i32(a,uint32(V+148))
*_i32(a,uint32(b)+276)=dZ^d0
d1= *_i32(a,uint32(b)+320)
d2= *_i32(a,uint32(V+144))
*_i32(a,uint32(b)+272)=d1^d2
d3= *_i32(a,uint32(b)+332)
d4= *_i32(a,uint32(V+156))
*_i32(a,uint32(b)+284)=d3^d4
d5= *_i32(a,uint32(b)+328)
d6= *_i32(a,uint32(V+152))
*_i32(a,uint32(b)+280)=d5^d6
fa= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+48)=fa
fb= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+56)=fb
fc= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+32)=fc
fd= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+40)=fd
W=b+288
X=b+48
Y=b+32
d7= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(X)+12)
F=8
u=255
d8=int32(*_u8(a,uint32(int32(uint32(Z)>>(uint(F)%32))&u)+uint32(_consts[148])))
aa= *_i32(a,uint32(X))
d9=int32(*_u8(a,uint32(aa&u)+uint32(_consts[148])))
ab= *_i32(a,uint32(X)+8)
G=16
ea=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(G)%32))&u)+uint32(_consts[148])))
ac= *_i32(a,uint32(X)+4)
H=24
eb=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(H)%32)))+uint32(_consts[148])))
ec=Fn36896(m,d8<<(uint(F)%32)|d9|ea<<(uint(G)%32)|eb<<(uint(H)%32))
a=m.M
*_i32(a,uint32(W))=d7^ec
ed= *_i32(a,uint32(Y)+4)
ee=int32(*_u8(a,uint32(ac&u)+uint32(_consts[148])))
ef=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(F)%32))&u)+uint32(_consts[148])))
eg=int32(*_u8(a,uint32(int32(uint32(Z)>>(uint(G)%32))&u)+uint32(_consts[148])))
eh=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(H)%32)))+uint32(_consts[148])))
ei=Fn36896(m,ee|ef<<(uint(F)%32)|eg<<(uint(G)%32)|eh<<(uint(H)%32))
a=m.M
*_i32(a,uint32(W)+4)=ed^ei
ej= *_i32(a,uint32(Y)+8)
ek=int32(*_u8(a,uint32(ab&u)+uint32(_consts[148])))
el=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(F)%32))&u)+uint32(_consts[148])))
em=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(G)%32))&u)+uint32(_consts[148])))
en=int32(*_u8(a,uint32(int32(uint32(Z)>>(uint(H)%32)))+uint32(_consts[148])))
eo=Fn36896(m,ek|el<<(uint(F)%32)|em<<(uint(G)%32)|en<<(uint(H)%32))
a=m.M
*_i32(a,uint32(W)+8)=ej^eo
ep= *_i32(a,uint32(Y)+12)
eq=int32(*_u8(a,uint32(Z&u)+uint32(_consts[148])))
er=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(F)%32))&u)+uint32(_consts[148])))
es=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(G)%32))&u)+uint32(_consts[148])))
et=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(H)%32)))+uint32(_consts[148])))
eu=Fn36896(m,eq|er<<(uint(F)%32)|es<<(uint(G)%32)|et<<(uint(H)%32))
a=m.M
*_i32(a,uint32(W)+12)=ep^eu
fe= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+312)=fe
ff= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+304)=ff
dh=av-16
if dh!= -144{av=dh
continue
}
break
break
}
ev= *_i32(a,uint32(b)+356)
*_i32(a,uint32(b)+260)=ev^ap
ew= *_i32(a,uint32(b)+352)
*_i32(a,uint32(b)+256)=ew^ao
ex= *_i32(a,uint32(b)+364)
*_i32(a,uint32(b)+268)=ex^am
ey= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+264)=ey^an
fg= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+16)=fg
fh= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+24)=fh
fi= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b))=fi
fj= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+8)=fj
ad=b+288
w=16
ae=b+w
ez= *_i32(a,uint32(b))
af= *_i32(a,uint32(ae)+12)
I=8
v=255
eA=int32(*_u8(a,uint32(int32(uint32(af)>>(uint(I)%32))&v)+uint32(_consts[148])))
ag= *_i32(a,uint32(ae))
eB=int32(*_u8(a,uint32(ag&v)+uint32(_consts[148])))
ah= *_i32(a,uint32(ae)+8)
eC=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(w)%32))&v)+uint32(_consts[148])))
ai= *_i32(a,uint32(ae)+4)
J=24
eD=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(J)%32)))+uint32(_consts[148])))
*_i32(a,uint32(ad))=ez^(eA<<(uint(I)%32)|eB|eC<<(uint(w)%32)|eD<<(uint(J)%32))
eE= *_i32(a,uint32(b)+4)
eF=int32(*_u8(a,uint32(ai&v)+uint32(_consts[148])))
eG=int32(*_u8(a,uint32(int32(uint32(ag)>>(uint(I)%32))&v)+uint32(_consts[148])))
eH=int32(*_u8(a,uint32(int32(uint32(af)>>(uint(w)%32))&v)+uint32(_consts[148])))
eI=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(J)%32)))+uint32(_consts[148])))
*_i32(a,uint32(ad)+4)=eE^(eF|eG<<(uint(I)%32)|eH<<(uint(w)%32)|eI<<(uint(J)%32))
eJ= *_i32(a,uint32(b)+8)
eK=int32(*_u8(a,uint32(ah&v)+uint32(_consts[148])))
eL=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(I)%32))&v)+uint32(_consts[148])))
eM=int32(*_u8(a,uint32(int32(uint32(ag)>>(uint(w)%32))&v)+uint32(_consts[148])))
eN=int32(*_u8(a,uint32(int32(uint32(af)>>(uint(J)%32)))+uint32(_consts[148])))
*_i32(a,uint32(ad)+8)=eJ^(eK|eL<<(uint(I)%32)|eM<<(uint(w)%32)|eN<<(uint(J)%32))
eO= *_i32(a,uint32(b)+12)
eP=int32(*_u8(a,uint32(af&v)+uint32(_consts[148])))
eQ=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(I)%32))&v)+uint32(_consts[148])))
eR=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(w)%32))&v)+uint32(_consts[148])))
eS=int32(*_u8(a,uint32(int32(uint32(ag)>>(uint(J)%32)))+uint32(_consts[148])))
*_i32(a,uint32(ad)+12)=eO^(eP|eQ<<(uint(I)%32)|eR<<(uint(w)%32)|eS<<(uint(J)%32))
di= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+312)=di
dj= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+304)=dj
*_i64(a,uint32(l0+8))=di
*_i64(a,uint32(l0))=dj
m.G0=b+528
return
}
func Fn37496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var f,ag,ah,ai,aj,ak,al,G,a3,a4,am,r,s,an,ao,t int64
var H,I,a5,J,k,ap,a6,a7,u,v,n,aq,ar,as,a8,a9 int64
var K,at,au,ba,c int64
var bb,g,bc,b,av,bd,be,o,L,bf,bg,w,aw,N,bh,ax int32
var bi,ay,bj,bk,bl,O,j,bm,az,x,P,p,bn,bo,Q,y int32
var bp,bq,br,bs,h,R,S,T,aA,bt,z,aB,U,bu,aC,bv int32
var aD,bw,bx,by,bz,bA,A,aE,V,bB,aF,bC,aG,bD,bE,bF int32
var aH,e,bG,aI,bH,aJ,aK,aL,W,aM,X,bI,aN,B,bJ,bK int32
var l,bL,bM,q,aO,bN,bO,aP,d,bP,i,Y,Z,aa,aQ,bQ int32
var C,aR,ab,bR,aS,bS,aT,bT,bU,bV,bW,bX,D,aU,ac,bY int32
var aV,bZ,aW,b0,b1,b2,aX,b3,E,b4,b5,b6,ad,b7,ae,b8 int32
var aY,b9,aZ,af,a0,a1,ca,cb,cc,F,cd,ce,a2,cf,cg int32
f=0
bb=m.G0
g=bb-32
m.G0=g
switch l4{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
default:case 14:goto o
case 19:goto p
case 21:goto q
}
ba=Fn37489(m,l0,l2,l3,l4)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
c=ba
a:m.G0=g+32
return c
n:if l1==0{c=f
goto a
}
cc= *_i32(a,uint32(l1))
Fn38023(m,cc)
a=m.M
F= *_i32(a,uint32(l1)+16)
if F!=0{goto r
}
s:a2=l1+28
cf= *_i32(a,uint32(a2)+8)
Fn38023(m,cf)
a=m.M
*_i32(a,uint32(a2)+8)=0
Fn38023(m,l1)
a=m.M
c=f
goto a
m:a1=l1+28
if 8<=uint64(l3){goto t
}
au= -1
u:c=au
goto a
o: *_i64(a,uint32(g+24))= -4294967275
aY=16
*_i64(a,uint32(g+aY))=81604378629
*_i64(a,uint32(g)+8)=17179869187
*_i64(a,uint32(g))=8589934593
b9=m.G0
aZ=b9-aY
*_i32(a,uint32(aZ)+12)=g
af=g
K=int64(1)<<(uint(base.I64_extend_i32_u(int32(0)))%64)
v:a0=af+4
*_i32(a,uint32(aZ)+12)=a0
at=int64(*_i32(a,uint32(af)))
if 0<=at{af=a0
K=K|int64(1)<<(uint(at)%64)
goto v
}
c=K
goto a
q:if uint64(l3)<=3{goto w
}
b8= *_i32(a,uint32(l1)+22)
*_i32(a,uint32(l2))=b8
c=4
goto a
p:if uint64(l3)<=23{goto x
}
*_i32(a,uint32(l2)+16)=524296
b7=20
*_u8(a,uint32(l2)+11)=uint8(b7)
a9= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=a9|20
c=f
goto a
l:b6=1
*_u16(a,uint32(l2)+54)=uint16(b6)
as= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=as|128
if as&8==0{c=f
goto a
}
a8= *_i64(a,uint32(l2)+32)
*_i64(a,uint32(l2)+32)=a8+12
c=f
goto a
k:E= *_i32(a,uint32(l1)+16)
if E!=0{goto y
}
z: *_i32(a,uint32(l1)+16)=0
c=f
goto a
j:e= *_i32(a,uint32(l1)+16)
if e==0{l=l2
u=l3
v=f
goto c
}
G=0
bG=int32(*_u8(a,uint32(e)))
if bG!=1{k=G
goto d
}
a3= *_i64(a,uint32(e)+8)
a4= *_i64(a,uint32(e)+16)
am=a3-a4
if uint64(am)<uint64(l3){goto A
}
r=l3
B:if r==0{k=G
goto d
}
s=G
C:an=4294967295
ao=r-s
if uint64(an)<=uint64(ao){goto D
}
t=ao
E:aI=base.I32_wrap_i64(t)
bH=int32(*_u8(a,uint32(e)))
if bH!=1{goto e
}
H= *_i64(a,uint32(e)+16)
I=H+t
if uint64(I)<uint64(H){goto e
}
a5= *_i64(a,uint32(e)+8)
if uint64(I)<=uint64(a5){goto F
}
e:aJ=0
*_u8(a,uint32(e))=uint8(aJ)
W=aJ
f:if aI!=0{goto G
}
H:J=t+s
if uint64(J)<uint64(r){s=J
goto C
}
k=J
d:ap=l3-k
aM=l2+base.I32_wrap_i64(k)
X= *_i32(a,uint32(l1)+16)
bI=int32(*_u8(a,uint32(X)))
if bI==1{goto I
}
aN=0
J:if aN==0{l=aM
u=ap
v=k
goto c
}
B= *_i32(a,uint32(l1)+16)
if B!=0{goto K
}
L: *_i32(a,uint32(l1)+16)=0
l=aM
u=ap
v=k
c:bL=int32(*_u8(a,uint32(l1)+20))
if bL!=0{goto M
}
n=Fn37497(m,l0,l,u)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if n<0{goto N
}
d=l1+4
bP=m.G0
i=bP-16
m.G0=i
if n!=0{goto O
}
P:m.G0=i+16
if uint64(n)<uint64(u){goto Q
}
R:c=v+n
goto a
i:bc=0
*_u8(a,uint32(l1)+20)=uint8(bc)
b=l1+4
*_i32(a,uint32(b)+8)=878082192
*_i64(a,uint32(b))=2541551403134113400
av= *_i32(a,uint32(l1))
bd=Fn37997(m,av)
a=m.M
ag=base.I64_extend_i32_u(bd)
be=m.G0
o=be-16
m.G0=o
if ag!=0{goto S
}
T:m.G0=o+16
aj=12
O=Fn38022(m,base.I32_wrap_i64(aj))
a=m.M
if O==0{az=0
goto g
}
j=Fn38022(m,24)
a=m.M
if j!=0{goto U
}
Fn38023(m,O)
a=m.M
x=0
V: *_i32(a,uint32(l1)+16)=x
if x==0{goto W
}
p= *_i32(a,uint32(x)+4)
bn=Fn37717(m,p,11)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if bn==0{goto X
}
br=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(p)+11)=uint8(br)
bs=m.G0
h=bs-16
m.G0=h
R=p
ak=12
S=p
Y:T=int32(*_u8(a,uint32(R)))
if p!=0{goto Z
}
*_u8(a,uint32(h)+15)=uint8(T)
bA= *_i32(a,uint32(b))
A= -1
aE=h+15
V=1
bB=Fn14991(m,bA^A,aE,V)
a=m.M
aF=bB^A
*_i32(a,uint32(b))=aF
bC= *_i32(a,uint32(b)+4)
aG=(bC+aF&255)*134775813+V
*_i32(a,uint32(b)+4)=aG
bD=int32(uint32(aG)>>24)
*_u8(a,uint32(h)+15)=uint8(bD)
bE= *_i32(a,uint32(b)+8)
bF=Fn14991(m,bE^A,aE,V)
a=m.M
*_i32(a,uint32(b)+8)=bF^A
aa:aH=1
al=ak-1
if al!=0{R=R+aH
ak=al
S=S+aH
goto Y
}
m.G0=h+16
c=f
goto a
S:L=av
ah=ag
ab:bf=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(o)+15)=uint8(bf)
bg= *_i32(a,uint32(b))
w= -1
aw=o+15
N=1
bh=Fn14991(m,bg^w,aw,N)
a=m.M
ax=bh^w
*_i32(a,uint32(b))=ax
bi= *_i32(a,uint32(b)+4)
ay=(bi+ax&255)*134775813+N
*_i32(a,uint32(b)+4)=ay
bj=int32(uint32(ay)>>24)
*_u8(a,uint32(o)+15)=uint8(bj)
bk= *_i32(a,uint32(b)+8)
bl=Fn14991(m,bk^w,aw,N)
a=m.M
*_i32(a,uint32(b)+8)=bl^w
ai=ah-1
if ai!=0{L=L+1
ah=ai
goto ab
}
goto T
g:x=az
goto V
U: *_i64(a,uint32(j)+16)=0
*_i64(a,uint32(j)+8)=aj
*_i32(a,uint32(j)+4)=O
bm=1
*_u8(a,uint32(j))=uint8(bm)
*_u8(a,uint32(j)+1)=uint8(int32(1))
az=j
goto g
W:P=l1+28
if P!=0{goto ac
}
ad:c= -1
goto a
ac: *_i32(a,uint32(P)+4)=0
*_i32(a,uint32(P))=14
goto ad
b:return 0
X:Q=l1+28
if Q!=0{goto ae
}
af:y= *_i32(a,uint32(l1)+16)
if y!=0{goto ag
}
ah: *_i32(a,uint32(l1)+16)=0
c= -1
goto a
ae: *_i32(a,uint32(Q)+4)=0
*_i32(a,uint32(Q))=20
goto af
ag:bp=int32(*_u8(a,uint32(y)+1))
if bp==1{goto ai
}
aj:Fn38023(m,y)
a=m.M
goto ah
ai:bq= *_i32(a,uint32(y)+4)
Fn38023(m,bq)
a=m.M
goto aj
Z:aA= *_i32(a,uint32(b)+8)
bt= *_i32(a,uint32(b))
*_u8(a,uint32(h)+14)=uint8(T)
z= -1
aB=h+14
U=1
bu=Fn14991(m,bt^z,aB,U)
a=m.M
aC=bu^z
*_i32(a,uint32(b))=aC
bv= *_i32(a,uint32(b)+4)
aD=(bv+aC&255)*134775813+U
*_i32(a,uint32(b)+4)=aD
bw=int32(uint32(aD)>>24)
*_u8(a,uint32(h)+14)=uint8(bw)
bx= *_i32(a,uint32(b)+8)
by=Fn14991(m,bx^z,aB,U)
a=m.M
*_i32(a,uint32(b)+8)=by^z
bz=T^int32(uint32((aA|2)*(aA&65533^3))>>8)
*_u8(a,uint32(S))=uint8(bz)
goto aa
A:r=am
goto B
D:t=an
goto E
F:aK=0
aL= *_i32(a,uint32(e)+4)
if aL==aK{W=aK
goto f
}
*_i64(a,uint32(e)+16)=I
W=aL+base.I32_wrap_i64(H)
goto f
G:base.MemoryCopy(m,l2+base.I32_wrap_i64(s),W,aI)
goto H
I:a6= *_i64(a,uint32(X)+16)
a7= *_i64(a,uint32(X)+8)
aN=base.B2i32(a6==a7)
goto J
K:bJ=int32(*_u8(a,uint32(B)+1))
if bJ==1{goto ak
}
al:Fn38023(m,B)
a=m.M
goto L
ak:bK= *_i32(a,uint32(B)+4)
Fn38023(m,bK)
a=m.M
goto al
M:c=v
goto a
N:q=l1+28
if l0==0{goto am
}
aO=Fn37471(m,l0)
a=m.M
if q==0{goto h
}
bN= *_i32(a,uint32(aO))
*_i32(a,uint32(q))=bN
bO= *_i32(a,uint32(aO)+4)
aP=bO
an: *_i32(a,uint32(q)+4)=aP
h:c= -1
goto a
am:if q==0{goto h
}
*_i32(a,uint32(q))=18
aP=0
goto an
O:Y=l
aq=n
Z=l
ao:aa=int32(*_u8(a,uint32(Y)))
if l!=0{goto ap
}
*_u8(a,uint32(i)+15)=uint8(aa)
bX= *_i32(a,uint32(d))
D= -1
aU=i+15
ac=1
bY=Fn14991(m,bX^D,aU,ac)
a=m.M
aV=bY^D
*_i32(a,uint32(d))=aV
bZ= *_i32(a,uint32(d)+4)
aW=(bZ+aV&255)*134775813+ac
*_i32(a,uint32(d)+4)=aW
b0=int32(uint32(aW)>>24)
*_u8(a,uint32(i)+15)=uint8(b0)
b1= *_i32(a,uint32(d)+8)
b2=Fn14991(m,b1^D,aU,ac)
a=m.M
*_i32(a,uint32(d)+8)=b2^D
aq:aX=1
ar=aq-1
if ar!=0{Y=Y+aX
aq=ar
Z=Z+aX
goto ao
}
goto P
ap:aQ= *_i32(a,uint32(d)+8)
bQ= *_i32(a,uint32(d))
*_u8(a,uint32(i)+14)=uint8(aa)
C= -1
aR=i+14
ab=1
bR=Fn14991(m,bQ^C,aR,ab)
a=m.M
aS=bR^C
*_i32(a,uint32(d))=aS
bS= *_i32(a,uint32(d)+4)
aT=(bS+aS&255)*134775813+ab
*_i32(a,uint32(d)+4)=aT
bT=int32(uint32(aT)>>24)
*_u8(a,uint32(i)+14)=uint8(bT)
bU= *_i32(a,uint32(d)+8)
bV=Fn14991(m,bU^C,aR,ab)
a=m.M
*_i32(a,uint32(d)+8)=bV^C
bW=aa^int32(uint32((aQ|2)*(aQ&65533^3))>>8)
*_u8(a,uint32(Z))=uint8(bW)
goto aq
Q:b3=1
*_u8(a,uint32(l1)+20)=uint8(b3)
goto R
y:b4=int32(*_u8(a,uint32(E)+1))
if b4==1{goto ar
}
as:Fn38023(m,E)
a=m.M
goto z
ar:b5= *_i32(a,uint32(E)+4)
Fn38023(m,b5)
a=m.M
goto as
x:ad=l1+28
if ad!=0{goto at
}
au:c= -1
goto a
at: *_i32(a,uint32(ad)+4)=0
*_i32(a,uint32(ad))=18
goto au
w:ae=l1+28
if ae!=0{goto av
}
aw:c= -1
goto a
av: *_i32(a,uint32(ae)+4)=0
*_i32(a,uint32(ae))=18
goto aw
t:ca= *_i32(a,uint32(a1))
*_i32(a,uint32(l2))=ca
cb= *_i32(a,uint32(a1)+4)
*_i32(a,uint32(l2)+4)=cb
au=8
goto u
r:cd=int32(*_u8(a,uint32(F)+1))
if cd==1{goto ax
}
ay:Fn38023(m,F)
a=m.M
goto s
ax:ce= *_i32(a,uint32(F)+4)
Fn38023(m,ce)
a=m.M
goto ay
}
func Fn37561(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,aB,h,x,aC,I,aD,i,J,aE,aF,c,aG,aH,y int32
var aI,aJ,K,L,N,aK,j,O,z,k,A,P,Q,B,R,e int32
var C,l,n,o,p,S,T,f,U,b,V,W,X,g,Y,D int32
var q,aL,aM,Z,aa,d,aN,aO,ab,E,ac,ad,ae,af,r,s int32
var ag,ah,ai,aj,ak,t,u,al,aP,aQ,aR,am,an,aS,ao,aT int32
var ap,aU,aV,F,aW,aX,v,aq,ar,as,at,au,aY,aZ,a0,w int32
var av,aw,ax,ay,az,a1,a2,aA int32
G=l1
e:H= *_i32(a,uint32(l0)+72)
aB= *_i32(a,uint32(l0)+32)
h= *_i32(a,uint32(l0)+20)
x=aB-h
if uint32(H)<=uint32(x){i=H
goto b
}
if 3<=uint32(x){goto f
}
g:I=1
*_i32(a,uint32(l0)+20)=h+I
aD= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aD+I
c:aA=G-1
if aA!=0{G=aA
goto e
}
return
b:J= *_i32(a,uint32(l0)+48)
aE= *_i32(a,uint32(l0)+64)
aF= *_i32(a,uint32(l0))
c=aF+h
aG=int32(*_u8(a,uint32(c)+2))
aH=int32(*_u8(a,uint32(c)))
y=2
aI= *_i32(a,uint32(aH<<(uint(y)%32))+uint32(_consts[149]))
aJ=int32(*_u8(a,uint32(c)+1))
K=aI^aJ
L=J+aE&(aG<<8^K)<<(uint(y)%32)
N= *_i32(a,uint32(L)+uint32(_consts[150]))
aK= *_i32(a,uint32(l0)+16)
j=aK+h
*_i32(a,uint32(J+K&1023<<(uint(y)%32)))=j
*_i32(a,uint32(L)+uint32(_consts[150]))=j
O= *_i32(a,uint32(l0)+52)
z= *_i32(a,uint32(l0)+56)
k=O+z<<3
A=k+4
P= *_i32(a,uint32(l0)+68)
if P==0{t=k
u=A
goto a
}
Q=j-N
B= *_i32(a,uint32(l0)+60)
if uint32(B)<=uint32(Q){t=k
u=A
goto a
}
R=0
e=Q
C=N
l=k
n=A
o=R
p=R
S=P
h:if uint32(z)<uint32(e){goto i
}
T=0
j:f=O+(z-e+T)<<3
U=c-e
if uint32(p)<uint32(o){goto k
}
b=o
l:V=int32(*_u8(a,uint32(U+b)))
W=int32(*_u8(a,uint32(b+c)))
if V!=W{goto m
}
X=b+1
if uint32(X)<uint32(i){goto n
}
g=X
o:if b==g-1{d=g
goto d
}
Y=0
D=b^ -1
q=b+(c+1)
p:aL=int32(*_u8(a,uint32(q+(Y-e))))
aM=int32(*_u8(a,uint32(q)))
if aL==aM{goto q
}
d=0-D
d:if d==i{goto r
}
aN=int32(*_u8(a,uint32(d+c)))
aO=int32(*_u8(a,uint32(d+U)))
ab=aO
E=d
ac=aN
s:ad=255
if uint32(ab&ad)<uint32(ac&ad){goto t
}
*_i32(a,uint32(n))=C
af=f
r=l
s=f
ag=o
ah=E
u:ai=S-1
if ai==0{t=r
u=s
goto a
}
aj= *_i32(a,uint32(af))
ak=j-aj
if uint32(ak)<uint32(B){e=ak
C=aj
l=r
n=s
o=ag
p=ah
S=ai
goto h
}
t=r
u=s
a:al=0
*_i32(a,uint32(u))=al
*_i32(a,uint32(t))=al
v:aR= *_i32(a,uint32(l0)+20)
am=1
an=aR+am
*_i32(a,uint32(l0)+20)=an
aS= *_i32(a,uint32(l0)+56)
ao=aS+am
aT= *_i32(a,uint32(l0)+60)
if ao!=aT{goto w
}
ap=0
x: *_i32(a,uint32(l0)+56)=ap
aU= *_i32(a,uint32(l0)+16)
if aU+an!= -1{goto c
}
aV= *_i32(a,uint32(l0)+60)
F=aV^ -1
aW= *_i32(a,uint32(l0)+84)
if aW!=0{goto y
}
z:aZ= *_i32(a,uint32(l0)+88)
if aZ!=0{goto A
}
B:a2= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=a2-F
goto c
f:aC= *_i32(a,uint32(l0)+80)
if aC!=1{i=x
goto b
}
goto g
r:aP= *_i32(a,uint32(f))
*_i32(a,uint32(l))=aP
aQ= *_i32(a,uint32(f)+4)
*_i32(a,uint32(n))=aQ
goto v
i:T=B
goto j
k:b=p
goto l
m:ab=V
E=b
ac=W
goto s
n:g=i
goto o
q:Z=1
aa=D-Z
if aa!=Y-g{D=aa
q=q+Z
goto p
}
d=g
goto d
t: *_i32(a,uint32(l))=C
ae=f+4
af=ae
r=ae
s=n
ag=E
ah=p
goto u
w:ap=ao
goto x
y:aX= *_i32(a,uint32(l0)+48)
v=aX
aq=0
C:ar= *_i32(a,uint32(v))
as=ar-F
if uint32(as)<=uint32(ar){goto D
}
at=0
E: *_i32(a,uint32(v))=at
au=aq+1
aY= *_i32(a,uint32(l0)+84)
if uint32(au)<uint32(aY){v=v+4
aq=au
goto C
}
goto z
D:at=as
goto E
A:a0= *_i32(a,uint32(l0)+52)
w=a0
av=0
F:aw= *_i32(a,uint32(w))
ax=aw-F
if uint32(ax)<=uint32(aw){goto G
}
ay=0
H: *_i32(a,uint32(w))=ay
az=av+1
a1= *_i32(a,uint32(l0)+88)
if uint32(az)<uint32(a1){w=w+4
av=az
goto F
}
goto B
G:ay=ax
goto H
}
func Fn37718(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var I,e,v,w,c,x,o,j,y,p,J,z,K,L,A,N int32
var B,q,r,k,O,P,Q,R,s,C,l,t,S,b,d,D int32
var f,T,n,U,V,g,E,W,u,X,Y,Z,aa,ab,h,ac int32
var ad,i int32
var F,G,H,ae,af int64
I=m.G0
e=I-80
m.G0=e
v=l3-257
if 2<uint32(v&65535){goto d
}
if l1==0{goto d
}
if l0==0{goto d
}
if l2!=0{goto h
}
d:w=0
if l5!=0{goto i
}
j:i=w
b:m.G0=e+80
return i
h:c=Fn38022(m,44)
a=m.M
if c==0{goto k
}
F=0
*_i64(a,uint32(c)+16)=F
*_i64(a,uint32(c)+8)=F
*_i32(a,uint32(c)+40)=16
o=v<<6+128
j=int32(uint32(o&65528)>>3)
y=0
p=Fn18003(m,y,9420218,y)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if p!=0{goto l
}
A=0
m:Fn17981(m,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if A==0{goto c
}
B=20
q=o&65535
if q!=256{goto n
}
r=24258568
f:k=Fn18029(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k==0{goto o
}
P=Fn18041(m,k,r,e,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==1{l=k
goto p
}
Fn18030(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=B
g:C=0
if l5!=0{goto q
}
r:l=C
p: *_i32(a,uint32(c))=l
if l==0{goto c
}
t=0
S=m.G0
b=S-80
m.G0=b
G=base.I64_extend_i32_u(j)
if 2147483648<=uint64(G){goto s
}
d=Fn38022(m,8)
a=m.M
if d!=0{goto t
}
u:if l5!=0{goto v
}
w:h=t
e:m.G0=b+80
*_i32(a,uint32(c)+4)=h
if h==0{goto x
}
if l4==0{i=c
goto b
}
ad=int32(*_u16(a,uint32(e+int32(uint32(o&65532)>>2))))
*_u16(a,uint32(l4))=uint16(ad)
i=c
goto b
i: *_i32(a,uint32(l5)+4)=w
*_i32(a,uint32(l5))=18
goto j
k:x=0
if l5!=0{goto y
}
z:i=x
goto b
y: *_i32(a,uint32(l5)+4)=x
*_i32(a,uint32(l5))=14
goto z
a:return 0
l:z=0
K=Fn18484(m,l0,base.I32_wrap_i64(l1),l2,int32(uint32(j)>>1),1000,p,j<<1|2,e,z,z)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
A=K
goto m
c:Fn38023(m,c)
a=m.M
i=0
goto b
n:if q==192{r=24257700
goto f
}
if q!=128{s=B
goto g
}
r=24256832
goto f
o:s=14
goto g
q: *_i32(a,uint32(l5)+4)=C
*_i32(a,uint32(l5))=s
goto r
s:if l5!=0{goto A
}
B:h=t
goto e
A: *_i32(a,uint32(l5)+4)=0
*_i32(a,uint32(l5))=18
goto B
C:g=b+32
E=9420218
W=Fn37997(m,E)
a=m.M
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=W
*_i32(a,uint32(g)+8)=E
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8464842
u=b+12
*_i32(a,uint32(u)+16)=0
H=0
*_i64(a,uint32(u)+8)=H
*_i64(a,uint32(u))=H
X= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=X
ae= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=ae
af= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=af
Y=Fn18462(m,n,j+e,base.I32_wrap_i64(G),b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto D
}
if l5!=0{goto E
}
F:Fn18459(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn18470(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn38023(m,d)
a=m.M
h=t
goto e
t:D=0
*_i32(a,uint32(d)+4)=D
f=Fn18468(m,D,9324027,8496992)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(d))=f
if f!=0{goto G
}
H:Fn38023(m,d)
a=m.M
goto u
G:n=Fn18458(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(d)+4)=n
if n!=0{goto C
}
Fn18470(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto H
v: *_i32(a,uint32(l5)+4)=0
*_i32(a,uint32(l5))=14
goto w
D:h=d
goto e
E: *_i32(a,uint32(l5)+4)=0
*_i32(a,uint32(l5))=20
goto F
x:Fn37715(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
goto c
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
