//go:build !arm64 && !amd64

package p189
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p188"
"unsafe"
)
func Fn881(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,b,t,u,v,ab,w,x,y,z,A,B,ac,C,D,E int32
var F,ad,f,ae,d,af,ag,ah,ai,aj,ak,h,G,H,al,l int32
var n,I,i,am,an,J,K,ao,ap,c,o,j,L,N,aq,ar int32
var as,O,P,Q,R,p,S,q,r,T,g,U,s,e,V,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,W,aD,X,k,aE,aF,aG int32
var aH,aI,aJ,Y,Z,aK,aL,aM,aN,aO int32
var aP,aQ,aR int64
_,_=aI,aL
aa=m.G0
b=aa-32
m.G0=b
t= *_i32(a,uint32(l0)+28)
if 2<=uint32(t){goto k
}
w=0
if t==w{f=w
goto b
}
x=int32(*_u8(a,uint32(l0)+56))
if x==3{f=1
goto b
}
y=2
if x==y{goto l
}
z=1
A=l0+48
B=Fn11523(m,A,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if B!=2{goto m
}
C=A
D=9
E=z
F=y
n:Fn11503(m,D,E,0,F,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:m.G0=b+32
return
e:if e==0{goto o
}
au=Fn13254(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=au
Fn11550(m,l1,8861384,7,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(e))
Fn11553(m,l1,8870287,8,base.F64_convert_i32_u(ax))
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[0]))
aA= *_i32(a,uint32(az)+28)
Fn11553(m,l1,8779553,9,base.F64_convert_i32_u(aA))
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if f!=0{goto p
}
W=Fn13254(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=W
X= *_i32(a,uint32(e)+4)
if X!=0{goto q
}
f:Z=Fn13254(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=Z
aL=Fn13301(m,Z,b+16)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn11557(m,l1,8533596,11,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn925(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto c
b:ae=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if ae!=1{s=0
goto g
}
d=Fn11434(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(d)+4)=0
ag= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(d))=ag+ -64
if f!=0{s=d
goto g
}
ah= *(*int32)(unsafe.Add(a,_consts[0]))
ai=Fn876(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto r
}
h= *(*int32)(unsafe.Add(a,_consts[0]))
G= *_i32(a,uint32(h)+40)
H=h+G
al= *_i32(a,uint32(H)+8)
if al!=0{goto s
}
c=h
t:o=0
j= *_i32(a,uint32(c))
L=j&128
N=j&15
if N==o{q=o
r=o
goto d
}
aq=28255056
ar= *(*int32)(unsafe.Add(a,_consts[3]))
if ar!=aq{goto u
}
v:as= *(*int32)(unsafe.Add(a,_consts[4]))
O= *_i32(a,uint32(c)+4)
if as!=O&1073741823{goto h
}
if j&3!=1{goto i
}
P= *_i32(a,uint32(c)+20)
if P==0{goto i
}
*_i32(a,uint32(c)+20)=P-1
w:s=d
g:e=s
goto e
m:f=base.B2i32(B!=0)
goto b
l:f=0
goto b
k:u=1
v=0
Fn11502(m,v,u)
a=m.M
ab=m.ExcPending
if ab==0{C=v
D=u
E=0
F=0
goto n
}
a:return
r:Fn11415(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=0
goto e
s:l=H
n=d+4
I=G
x:i=Fn11436(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(n))=i
*_i32(a,uint32(i)+16)=0
*_i64(a,uint32(i)+8)=base.I64_extend_i32_u(I)
aP=int64(*_u32(a,uint32(l)))
*_i64(a,uint32(i))=aP
an= *_i32(a,uint32(n))
J= *_i32(a,uint32(l)+8)
K=h+J
ao= *_i32(a,uint32(K)+8)
if ao!=0{l=K
n=an+16
I=J
goto x
}
ap= *(*int32)(unsafe.Add(a,_consts[0]))
c=ap
goto t
h:goto w
d:T=c+4
y:g= *_i32(a,uint32(T))
if g==g{goto z
}
U=g
A: *_i32(a,uint32(T))=U
if g!=g{goto y
}
if N==0{goto j
}
if L==0{goto j
}
*_i32(a,uint32(r)+80)=0
j:goto h
u:Fn37797(m)
a=m.M
goto v
i:if L!=0{goto B
}
C:Q=O<<1&(j<<29)>>31&2147483647
R= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(c)+16)
*_i32(a,uint32(R))=p
S=28255056
if p==28255128{q=Q
r=S
goto d
}
*_i32(a,uint32(p-4))=R
q=Q
r=S
goto d
B: *(*int32)(unsafe.Add(a,_consts[5]))=c+16
goto C
z:U=q
goto A
o:V=0
Fn10898(m,V,2,9334562,V)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
p:Fn925(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
q:k=X
D:aE=Fn13254(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aE
aQ= *_i64(a,uint32(k))
Fn11550(m,b,8872313,4,aQ)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aR= *_i64(a,uint32(k)+8)
Fn11550(m,b,8507242,6,aR)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn13301(m,W,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Y= *_i32(a,uint32(k)+16)
if Y!=0{k=Y
goto D
}
goto f
goto f
}
func Fn1145(m*base.Module,l0 int32){a:=m.M
var s,t,u,b,c,v,w,x,y,z,A,B,C,D,E,F int32
var d,G,H,I,g,J,h,i,j,e,f,k,K,l,L,N int32
var n,O,P,Q,o,R,p,S,q,T,r,U,V,W int32
_=B
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
b=u-1232
m.G0=b
c=Fn25206(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn9005(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+196)=9066992
*_i32(a,uint32(b)+192)=8466996
Fn9007(m,2,b+192)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+180)=y
*_i32(a,uint32(b)+176)=8732396
Fn9007(m,2,b+176)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(c))
*_i32(a,uint32(b)+160)=A
B=Fn11088(m,b+208,1024,9106399,b+160)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+144)=8967063
*_i32(a,uint32(b)+148)=b+208
Fn9007(m,2,b+144)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(c)+16)
if E!=0{goto d
}
e:i= *_i32(a,uint32(c)+32)
j= *_i32(a,uint32(i))
if j!=0{goto f
}
g: *_i32(a,uint32(b)+80)=8570735
*_i32(a,uint32(b)+84)=b+208
Fn9007(m,2,b+80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+68)=P
*_i32(a,uint32(b)+64)=8455890
Fn9007(m,2,b- -64)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o= *_i32(a,uint32(c)+20)
if o!=0{goto h
}
i:p= *_i32(a,uint32(c)+28)
if p!=0{goto j
}
k:q= *_i32(a,uint32(c)+48)
if q!=0{goto l
}
m:r= *_i32(a,uint32(c)+52)
if r!=0{goto n
}
b:Fn9008(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn11006(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m.G0=b+1232
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(b)+128)=8587827
Fn9007(m,1,b+128)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d= -232
o:G= *_i32(a,uint32(c)+16)
H= *_i32(a,uint32(d)+uint32(_consts[6]))
*_i32(a,uint32(b)+112)=H
I= *_i32(a,uint32(d)+uint32(_consts[7]))
if G&I!=0{goto p
}
g=8707334
q: *_i32(a,uint32(b)+116)=g
Fn9007(m,2,b+112)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=d+8
if h!=0{d=h
goto o
}
goto e
p:g=8598662
goto q
f:e=i+4
f=0
k=j
r:K= *_i32(a,uint32(e))
*_i32(a,uint32(b)+96)=k
if K!=0{goto s
}
l=9844351
t: *_i32(a,uint32(b)+100)=l
L=Fn11088(m,b+208+f,1024-f,8606821,b+96)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n= *_i32(a,uint32(e))
if n!=0{e=e+4
f=L+f
k=n
goto r
}
goto g
s:l=9716809
goto t
h: *_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=8743607
Fn9007(m,2,b+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto i
j: *_i32(a,uint32(b)+36)=p
*_i32(a,uint32(b)+32)=8743556
Fn9007(m,2,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto k
l: *_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b)+16)=8743569
Fn9007(m,2,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto m
n: *_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=8743655
Fn9007(m,2,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn1151(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,c,D,E,b,F,G,H,I,J,K,L,N,d,f,O int32
var P,Q,R,g,S,T,h,i,U,j,k,V,l,n,W,o int32
var p,X,q,Y,Z,r,s,e,aa,t,ab,ac,u,v,ad,ae int32
var af,w,x,ag,ah,ai,y,z,aj,ak,al,A,B,am int32
var an,ao,ap,aq,ar,as,at int64
C=m.G0
c=C-16
m.G0=c
D= *_i32(a,uint32(l0)+28)
if D!=0{goto c
}
b=Fn25206(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto d
}
G=Fn13254(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=G
an=int64(*_u32(a,uint32(b)+8))
Fn11550(m,l1,8679193,14,an)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
ao=int64(*_u32(a,uint32(b)))
Fn11550(m,l1,8967055,3,ao)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
ap=int64(*_i32(a,uint32(b)+16))
Fn11550(m,l1,8587772,8,ap)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn13257(m,29)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=L
d= -232
e:f= *_i32(a,uint32(d)+uint32(_consts[6]))
O=Fn37997(m,f)
a=m.M
P= *_i32(a,uint32(d)+uint32(_consts[7]))
Q= *_i32(a,uint32(b)+16)
Fn11552(m,c,f,O,base.B2i32(P&Q!=0))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=d+8
if g!=0{d=g
goto e
}
Fn11557(m,l1,8459470,12,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
aq=int64(*_i32(a,uint32(b)+24))
Fn11550(m,l1,8679189,18,aq)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h= *_i32(a,uint32(b)+4)
if h!=0{goto f
}
i=9844351
g:Fn11555(m,l1,8742621,7,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j= *_i32(a,uint32(b)+12)
if j!=0{goto h
}
k=9844351
i:Fn11555(m,l1,8455570,4,k)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l= *_i32(a,uint32(b)+20)
if l!=0{goto j
}
n=9844351
k:Fn11555(m,l1,8740541,11,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
o= *_i32(a,uint32(b)+28)
if o!=0{goto l
}
p=9844351
m:Fn11555(m,l1,8740262,12,p)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q= *_i32(a,uint32(b)+32)
Y=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=Y
r= *_i32(a,uint32(q))
if r!=0{goto n
}
o:Fn11557(m,l1,8570681,9,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b))
if ac==0{goto b
}
u= *_i32(a,uint32(b)+36)
if u!=0{goto p
}
v=9844351
q:Fn11555(m,l1,8587965,4,v)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ar=int64(*_i32(a,uint32(b)+40))
Fn11550(m,l1,8769443,8,ar)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b))
if uint32(af)<2{goto b
}
w= *_i32(a,uint32(b)+44)
if w!=0{goto r
}
x=9844351
s:Fn11555(m,l1,8765702,6,x)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b))
if uint32(ah)<3{goto b
}
as=int64(*_i32(a,uint32(b)+48))
Fn11550(m,l1,8769452,13,as)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
y= *_i32(a,uint32(b)+52)
if y!=0{goto t
}
z=9844351
u:Fn11555(m,l1,8740631,14,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b))
if uint32(ak)<4{goto b
}
at=int64(*_u32(a,uint32(b)+56))
Fn11550(m,l1,8769466,14,at)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
A= *_i32(a,uint32(b)+60)
if A!=0{goto v
}
B=9844351
w:Fn11555(m,l1,8740616,14,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=c+16
return
c:Fn11501(m)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
f:i=h
goto g
h:k=j
goto i
j:n=l
goto k
l:p=o
goto m
n:s=r
e=q+4
x:Fn11571(m,c,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
t= *_i32(a,uint32(e))
if t!=0{s=t
e=e+4
goto x
}
goto o
p:v=u
goto q
r:x=w
goto s
t:z=y
goto u
v:B=A
goto w
}
func Fn1194(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,I,af,i,ag,j,b,ah,ai,k,aj,J,ak,s,t,K int32
var L,N,l,O,n,P,al,u,am,an,ao,f,c,ap,v,o int32
var aq,Q,ar,w,x,R,S,T,p,U,q,V,as,y,z,d int32
var at,A,g,au,av,W,aw,h,ax,ay,X,az,B,C,D,aA int32
var e,aB,aC,Y,aD,aE,aF,E,Z,F,r,aG,aH,aI,G,aa int32
var aJ,aK,aL,H,aM,ab,ac,ad,aN int32
ae= *_i32(a,uint32(l0)+28)
if ae!=2{goto k
}
j=l0+48
b= *(*int32)(unsafe.Add(a,_consts[8]))
ah=int32(*_u8(a,uint32(l0)+56))
if ah==8{goto l
}
u=b
m:if u==0{goto n
}
an= *_i32(a,uint32(u)+4)
Fn11503(m,3,1,an+20,0,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return
k:I=2
Fn11502(m,I,I)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
ag=m.ExcPending
if ag==0{return
}
a:return
c:f=l0- -64
c= *(*int32)(unsafe.Add(a,_consts[9]))
ap=int32(*_u8(a,uint32(l0)+72))
if ap==8{goto o
}
H=c
p:if H==0{goto q
}
aM= *_i32(a,uint32(H)+4)
ab=0
ac=aM+20
ad=3
r:Fn11503(m,ad,2,ac,ab,f)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
return
l:if b==0{goto c
}
ai= *_i32(a,uint32(j))
k= *_i32(a,uint32(ai)+16)
if k==b{goto c
}
aj=int32(*_u8(a,uint32(b)+16))
if aj&1!=0{goto s
}
N=k
t:l= *_i32(a,uint32(N)+8)
O=base.B2i32(l==b)
if l==b{n=O
goto d
}
if l!=0{N=l
goto t
}
n=O
d:P=n
u:if P!=0{goto c
}
al= *(*int32)(unsafe.Add(a,_consts[8]))
u=al
goto m
s:J= *_i32(a,uint32(k)+312)
if J==0{goto v
}
ak= *_i32(a,uint32(k)+328)
s=ak
t=J-1
w:K= *_i32(a,uint32(s))
L=base.B2i32(K==b)
if K==b{n=L
goto d
}
if t!=0{s=s+4
t=t-1
goto w
}
n=L
goto d
v:P=0
goto u
n:Fn11503(m,9,1,0,18,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
o:v= *_i32(a,uint32(f))
if c==0{y=v
goto f
}
o= *_i32(a,uint32(v)+16)
if o==c{y=v
goto f
}
aq=int32(*_u8(a,uint32(c)+16))
if aq&1!=0{goto x
}
T=o
y:p= *_i32(a,uint32(T)+8)
U=base.B2i32(p==c)
if p==c{q=U
goto e
}
if p!=0{T=p
goto y
}
q=U
e:V=q
z:if V==0{goto A
}
as= *_i32(a,uint32(f))
y=as
f:z= *_i32(a,uint32(j))
d=y-504
Fn1136(m,d,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
A= *_i32(a,uint32(d)+8)
g= *_i32(a,uint32(A)+24)
if g!=0{goto B
}
C: *_i32(a,uint32(A)+28)=0
h= *_i32(a,uint32(d)+188)
if h!=0{goto D
}
E:B=0
base.MemoryFill(m,d+192,B,int32(257))
*_i32(a,uint32(d)+452)=B
C= *_i32(a,uint32(z-56))
D= *_i32(a,uint32(d))
aA=m.G0
e=aA-16
m.G0=e
aB=Fn24345(m,e+8,C,B,e+4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if C==0{goto g
}
if aB==0{goto g
}
Y=2
if D==0{E=Y
goto h
}
aD= *_i32(a,uint32(D))
if aD!= -1059136595{E=Y
goto h
}
aE=Fn24740(m,C,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
E=aE
h: *_i32(a,uint32(e)+4)=E
g:Z=e+8
F=int32(*_u16(a,uint32(Z)+4))
if F==0{goto b
}
r= *_i32(a,uint32(Z))
if r==0{goto b
}
aG= *_i32(a,uint32(r))
if aG!=764702{goto b
}
aH=int32(*_u16(a,uint32(r)+84))
if uint32(aH)<uint32(F){goto b
}
aI=F-1
*_u16(a,uint32(r)+84)=uint16(aI)
b:G= *_i32(a,uint32(e)+4)
m.G0=e+16
*_i32(a,uint32(z-4))=G
if G==0{goto F
}
G: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(G)
return
A:aL= *(*int32)(unsafe.Add(a,_consts[9]))
H=aL
goto p
x:Q= *_i32(a,uint32(o)+312)
if Q==0{goto H
}
ar= *_i32(a,uint32(o)+328)
w=ar
x=Q-1
I:R= *_i32(a,uint32(w))
S=base.B2i32(R==c)
if R==c{q=S
goto e
}
if x!=0{w=w+4
x=x-1
goto I
}
q=S
goto e
H:V=0
goto z
B:au=int32(*_u8(a,uint32(g)+4))
if au&64!=0{goto i
}
av= *_i32(a,uint32(g))
W=av-1
*_i32(a,uint32(g))=W
if W!=0{goto i
}
Fn11415(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i: *_i32(a,uint32(A)+24)=0
goto C
D:ax=int32(*_u8(a,uint32(h)+4))
if ax&64!=0{goto j
}
ay= *_i32(a,uint32(h))
X=ay-1
*_i32(a,uint32(h))=X
if X!=0{goto j
}
Fn11415(m,h)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j: *_i32(a,uint32(d)+188)=0
goto E
F:aa= *_i32(a,uint32(f))
aJ= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aJ+1
Fn13516(m,z-52,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto G
q:ab=18
ac=0
ad=9
goto r
}
func Fn1716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,s,t,u,ae,af,ag,v,w,ah,ai,aj,x,y,ak,al int32
var am,an,ao,k,z,l,b,ap,A,B,C,aq,ar,as,at,D int32
var n,E,au,F,G,av,aw,H,f,ax,ay,I,o,J,az,K int32
var L,aA,N,g,aB,O,p,P,aC,Q,R,aD,S,h,T,i int32
var aE,U,V,q,aF,W,X,r,Y,aG,Z,aa,ab,aH,ac,j int32
var aI,d,aJ,e,ad int32
c= *_i32(a,uint32(l1)+4)
if int32(1)<<(uint(c)%32)&10754!=0{goto m
}
s=0
n:if s==0{goto o
}
ag= *_i32(a,uint32(l2)+32)
if l4!=ag{goto p
}
if l3==0{goto g
}
aj= *_i32(a,uint32(l3)+20)
if aj==l1{goto g
}
if l0!=0{goto q
}
r:y=10401464
s:ak=int32(*_u8(a,uint32(y)+9))
Fn1428(m,8,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return 0
m:s=base.B2i32(uint32(c)<=13)
goto n
o:if l0!=0{goto t
}
u:u=10401464
v:ae=int32(*_u8(a,uint32(u)+9))
Fn1428(m,3,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return 0
t:t= *_i32(a,uint32(l0)+4)
if t!=0{u=t
goto v
}
goto u
a:return 0
p:if l0!=0{goto w
}
x:w=10401464
y:ah=int32(*_u8(a,uint32(w)+9))
Fn1428(m,4,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return 0
w:v= *_i32(a,uint32(l0)+4)
if v!=0{w=v
goto y
}
goto x
g:if l1==0{goto e
}
if l2==0{goto e
}
am= *_i32(a,uint32(l2)+32)
an= *_i32(a,uint32(l1)+32)
if am!=an{goto e
}
ao= *_i32(a,uint32(l2)+4)
if ao==9{goto z
}
k=l1
A:if k==l2{goto B
}
z= *_i32(a,uint32(k)+20)
if z!=0{k=z
goto A
}
e:l=0
h:if l!=0{goto f
}
b= *_i32(a,uint32(l2)+4)
if b==2{goto f
}
if l0==0{goto b
}
ap=int32(*_u8(a,uint32(l0)+24))
if ap!=2{goto b
}
if int32(1)<<(uint(b)%32)&12896!=0{goto C
}
A=0
D:if A!=0{goto f
}
if uint32(b)<15{goto E
}
f:if l0!=0{goto F
}
G:C=10401464
H:aq=int32(*_u8(a,uint32(C)+9))
Fn1428(m,3,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
q:x= *_i32(a,uint32(l0)+4)
if x!=0{y=x
goto s
}
goto r
i:return ad
b:ad=1
goto i
E:switch c-9{case 0,4:goto I
default:}
J:if b==14{goto K
}
switch c-9{case 0,4:goto j
default:goto b
}
z:l= -1
goto h
B:l= -1
goto h
C:A=base.B2i32(uint32(b)<=13)
goto D
F:B= *_i32(a,uint32(l0)+4)
if B!=0{C=B
goto H
}
goto G
j:switch b-1{case 0:goto L
default:goto b
case 10:goto M
case 13:goto N
}
I:if uint32(b-3)<=1{goto O
}
switch c-9{case 0,4:goto j
default:goto J
}
O:Fn1427(m,3,8488361,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return 0
K:Fn1427(m,3,8488228,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return 0
M:S=0
h=1
T= *_i32(a,uint32(l2)+12)
if T==S{e=h
goto d
}
i=T
P:aE= *_i32(a,uint32(i)+4)
switch aE-1{case 0:goto Q
default:case 2,3:goto k
}
U= *_i32(a,uint32(i)+24)
if U!=0{i=U
goto P
}
e=h
d:if e==0{ad=S
goto i
}
goto b
N:I= *_i32(a,uint32(l1)+12)
if I==0{goto R
}
o=I
S:J= *_i32(a,uint32(o)+4)
az=base.B2i32(J==14)
if J==14{goto T
}
K= *_i32(a,uint32(o)+24)
if K!=0{o=K
goto S
}
T:L=az
U:if L!=0{goto V
}
if l3!=0{goto W
}
O= *_i32(a,uint32(l1)+12)
if O==0{goto X
}
p=O
Y:P= *_i32(a,uint32(p)+4)
aC=base.B2i32(P==1)
if P==1{goto Z
}
Q= *_i32(a,uint32(p)+24)
if Q!=0{p=Q
goto Y
}
Z:R=aC
aa:if R==0{goto b
}
ab:Fn1427(m,3,8488121,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return 0
L:D= *_i32(a,uint32(l1)+12)
if D==0{goto ac
}
n=D
ad:E= *_i32(a,uint32(n)+4)
au=base.B2i32(E==1)
if E==1{goto ae
}
F= *_i32(a,uint32(n)+24)
if F!=0{n=F
goto ad
}
ae:G=au
af:if G!=0{goto ag
}
if l3==0{goto b
}
aw= *_i32(a,uint32(l3)+4)
if aw!=14{goto ah
}
ai:Fn1427(m,3,8488121,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
return 0
ac:G=0
goto af
ag:Fn1427(m,3,8488174,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return 0
ah:H=l3
aj:f= *_i32(a,uint32(H)+24)
if f!=0{goto ak
}
al:if base.B2i32(f!=0)==0{goto b
}
goto ai
ak:ax= *_i32(a,uint32(f)+4)
if ax!=14{H=f
goto aj
}
goto al
R:L=0
goto U
V:Fn1427(m,3,8918470,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 0
W:N=l3
am:g= *_i32(a,uint32(N)+28)
if g!=0{goto an
}
ao:if g!=0{goto ab
}
goto b
an:aB= *_i32(a,uint32(g)+4)
if aB!=1{N=g
goto am
}
goto ao
X:R=0
goto aa
c:Fn1427(m,3,d,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e=0
goto d
k:d=8488361
goto c
Q:V= *_i32(a,uint32(i)+24)
if V!=0{goto ap
}
aq:X= *_i32(a,uint32(l1)+12)
if X==0{goto ar
}
r=X
as:Y= *_i32(a,uint32(r)+4)
aG=base.B2i32(Y==1)
if Y==1{goto at
}
Z= *_i32(a,uint32(r)+24)
if Z!=0{r=Z
goto as
}
at:aa=aG
au:if aa!=0{d=8488174
goto c
}
if l3==0{e=h
goto d
}
ab=8488121
aH= *_i32(a,uint32(l3)+4)
if aH==14{d=ab
goto c
}
ac=l3
av:j= *_i32(a,uint32(ac)+24)
if j!=0{goto aw
}
l:if j!=0{d=ab
goto c
}
e=h
goto d
ax:d=8488174
goto c
ap:q=V
ay:aF= *_i32(a,uint32(q)+4)
switch aF-1{case 0:goto ax
default:case 2,3:goto k
}
W= *_i32(a,uint32(q)+24)
if W!=0{q=W
goto ay
}
goto aq
ar:aa=0
goto au
aw:aI= *_i32(a,uint32(j)+4)
if aI!=14{ac=j
goto av
}
goto l
goto l
}
func Fn1942(m*base.Module,l0 int32)int32{a:=m.M
var Y,b,d,x,Z,h,aa,y,g,e,ab,z,ac,o,p,A int32
var B,C,i,D,j,E,q,ad,F,G,k,ae,af,H,I,ag int32
var l,ah,r,ai,J,aj,K,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,s,t,aw,f,ax,ay,n,u,L,az,aA,aB,aC int32
var c int32
var N,O float64
var v,P,Q,R,w,S,T,U,V,W,X int64
_=ae
Y=m.G0
b=Y-32
m.G0=b
d=l0
e:x=int32(*_u8(a,uint32(d)+8))
if x!=10{goto f
}
aC= *_i32(a,uint32(d))
d=aC+8
goto e
a:m.G0=b+32
return c
c:c=0
goto a
g:c=1
goto a
f:switch x-3{case 0:case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
default:goto c
}
goto g
m:aA= *_i32(a,uint32(d))
aB= *_i32(a,uint32(aA)+8)
c=aB
goto a
k: *_i64(a,uint32(b)+8)=0
ar=Fn9457(m)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(b)+28)=ar
Fn9452(m,b+8,d,b+28)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(b)+28)
Fn9459(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
s= *_i32(a,uint32(b)+8)
if s==0{goto c
}
t=0
aw= *_i32(a,uint32(s)+16)
*_u8(a,uint32(s+aw)+20)=uint8(t)
f= *_i32(a,uint32(b)+8)
if f==t{c=t
goto a
}
V= *_i64(a,uint32(f)+8)
if V==0{goto n
}
n=f
X=V
o:u=base.I32_wrap_i64(X)
L= *_i32(a,uint32(n)+4)
if L&64!=0{c=u
goto a
}
if L&128!=0{goto p
}
Fn11415(m,n)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
c=u
goto a
l:y= *_i32(a,uint32(d))
g= *_i32(a,uint32(y)+16)
e= *(*int32)(unsafe.Add(a,_consts[10]))
if g!=e{goto q
}
F=y
G=g
r:k=0
ae=Fn13433(m,F,G,k,8830266,4,b+8,k,k,k)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
H=1
I=int32(*_u8(a,uint32(b)+16))
switch I-H{case 0,1:goto c
case 2:c=H
goto a
case 3:goto s
case 4:goto t
case 5:goto u
default:}
am= *(*int32)(unsafe.Add(a,_consts[11]))
an= *_i32(a,uint32(I<<2)+uint32(_consts[12]))
*_i32(a,uint32(b))=an
Fn1920(m,am,8754644,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
Fn13803(m,b+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
c=0
goto a
j:h= *_i32(a,uint32(d))
P= *_i64(a,uint32(h)+8)
if P==0{goto v
}
R=P
w:c=base.I32_wrap_i64(R)
goto a
i:N= *_f64(a,uint32(d))
if base.F64_ne(N,float64(0))!=0{goto x
}
v=0
y:c=base.I32_wrap_i64(int64(uint64(v)>>32)^v)
goto a
h:Z= *_i32(a,uint32(d))
c=Z
goto a
x:v=base.I64_reinterpret_f64(N)
goto y
v:aa= *_i32(a,uint32(h)+16)
Q=Fn13773(m,h+20,aa)
a=m.M
*_i64(a,uint32(h)+8)=Q
R=Q
goto w
z:aq= *_i32(a,uint32(q)+8)
c=aq
goto a
q:ab=int32(*_u8(a,uint32(e)+16))
if ab&1!=0{goto A
}
C=g
B:i= *_i32(a,uint32(C)+8)
D=base.B2i32(i==e)
if i==e{j=D
goto d
}
if i!=0{C=i
goto B
}
j=D
d:E=j
C:q= *_i32(a,uint32(d))
if E==0{goto z
}
ad= *_i32(a,uint32(q)+16)
F=q
G=ad
goto r
A:z= *_i32(a,uint32(g)+312)
if z==0{goto D
}
ac= *_i32(a,uint32(g)+328)
o=ac
p=z-1
E:A= *_i32(a,uint32(o))
B=base.B2i32(A==e)
if A==e{j=B
goto d
}
if p!=0{o=o+4
p=p-1
goto E
}
j=B
goto d
D:E=0
goto C
b:return 0
u:l= *_i32(a,uint32(b)+8)
S= *_i64(a,uint32(l)+8)
if S==0{goto F
}
U=S
G:r=base.I32_wrap_i64(U)
ai=int32(*_u8(a,uint32(b)+17))
if ai==0{c=r
goto a
}
J= *_i32(a,uint32(b)+8)
aj= *_i32(a,uint32(J))
K=aj-1
*_i32(a,uint32(J))=K
if K!=0{c=r
goto a
}
ak= *_i32(a,uint32(b)+8)
Fn11415(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
c=r
goto a
t:O= *_f64(a,uint32(b)+8)
if base.F64_ne(O,float64(0))!=0{goto H
}
w=0
I:c=base.I32_wrap_i64(int64(uint64(w)>>32)^w)
goto a
s:ag= *_i32(a,uint32(b)+8)
c=ag
goto a
H:w=base.I64_reinterpret_f64(O)
goto I
F:ah= *_i32(a,uint32(l)+16)
T=Fn13773(m,l+20,ah)
a=m.M
*_i64(a,uint32(l)+8)=T
U=T
goto G
n:ax= *_i32(a,uint32(f)+16)
W=Fn13773(m,f+20,ax)
a=m.M
*_i64(a,uint32(f)+8)=W
ay= *_i32(a,uint32(b)+8)
n=ay
X=W
goto o
p:Fn38023(m,n)
a=m.M
c=u
goto a
}
func Fn2232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,q,c,r,s,t,e,u,f,v,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q,R int32
var S,T,g,U,V,h,W,i,d,X,j,k,Y,l,Z,b int32
var aa,n,ab,ac int32
var ad,ae,af,ag,ah int64
_,_,_,_,_,_,_,_,_,_,_=v,x,z,B,D,F,H,J,L,O,Q
o=m.G0
p=m.G4
if o-p<65536{goto b
}
q=m.G0
c=q-384
m.G0=c
base.MemoryFill(m,c+8,int32(0),int32(376))
r= *(*int32)(unsafe.Add(a,_consts[13]))
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,8701679,5,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(c)+368)=10437360
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=s
e=Fn11597(m,c+8,0,536870912)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[14]))=e
*_i32(a,uint32(e)+292)=1502
f=27975280
*_i32(a,uint32(e)+280)=f
base.MemoryCopy(m,f,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[15]))=1503
*(*int32)(unsafe.Add(a,_consts[16]))=8
*(*int32)(unsafe.Add(a,_consts[17]))=0
v=Fn11936(m,9297895,13,0,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9267504,16,2,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9299301,13,1040,1,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9296542,18,16,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9282152,22,1024,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9221412,16,8,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9289948,17,32,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9299277,23,128,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9178144,12,256,1,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn11936(m,9301867,14,2048,1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn11936(m,9248473,18,16777216,1,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[18]))
T=Fn13251(m,S,8902780,11)
a=m.M
g= *_i32(a,uint32(T))
U= *(*int32)(unsafe.Add(a,_consts[19]))
V= *_i32(a,uint32(U)+336)
h=2
W=int32(*_u8(a,uint32(g)))
i=0
d=Fn11708(m,g+32,V,h,base.B2i32(W!=h),i,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[19]))
k= *_i32(a,uint32(j)+376)
*_i32(a,uint32(d)+40)=k
Y= *_i32(a,uint32(k)+4)
if Y&64!=0{goto c
}
l=262
d: *_i32(a,uint32(d)+48)=l
Z= *_i32(a,uint32(j)+340)
*_i32(a,uint32(d)+32)=Z
b=Fn11413(m,64)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+16)=40
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
n=0
*_u8(a,uint32(b)+60)=uint8(n)
ad= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+20)=ad
ae= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(b)+28)=ae
af= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(b)+36)=af
ag= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(b)+44)=ag
ah= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(b)+52)=ah
*_i32(a,uint32(d)+64)=b
*_i32(a,uint32(d)+72)=262
ab= *(*int32)(unsafe.Add(a,_consts[19]))
ac= *_i32(a,uint32(ab)+112)
*_i32(a,uint32(d)+56)=ac
m.G0=c+384
return n
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:l=6
goto d
}
func Fn2332(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int64,l4 int32){a:=m.M
var o,D,d,h,E,F,i,G,H,j,I,r,k,l,J,K int32
var e,L,N,O,P,Q,R,S,T,U,s,t,V,u,v,W int32
var X,Y,w,b,Z,aa,ab,ac,ad,ae,af,x,ag,ah,ai int32
var p,y,aj,ak,f,q,al,am,n,z,g,c,A,B,C,an int64
_,_,_=R,Z,ah
o=0
p=33554432
D=m.G0
d=D-32
m.G0=d
if l2==o{goto g
}
h=Fn13251(m,l2,8658246,6)
a=m.M
if h==0{f=l1
goto e
}
E=int32(*_u8(a,uint32(h)+8))
if E==4{goto h
}
ak=Fn13641(m,h,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=ak
e:i=Fn13251(m,l2,8561775,7)
a=m.M
if i==0{goto i
}
G=int32(*_u8(a,uint32(i)+8))
if G==10{goto j
}
j=i
k:if f==1024{goto l
}
I=int32(*_u8(a,uint32(j)+8))
if I==7{goto m
}
r=0
n:q=p
k=r
f:l=Fn13251(m,l2,8577833,5)
a=m.M
if l==0{g=f
c=q
e=k
goto d
}
J=int32(*_u8(a,uint32(l)+8))
if J==4{goto o
}
am=Fn13641(m,l,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=am
p:if n&83886080==0{goto q
}
z=n
r:g=f
c=z
e=k
d:A=402653184
if c&A==A{goto s
}
B=c&268435456
C=c&134217728
O=int32(*_u8(a,uint32(l0)+8))
if O==7{goto t
}
if c&16777216!=0{goto u
}
Fn2329(m,l0,g,c,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c&67108864==0{goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[25]))
if ae!=0{goto c
}
af= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+24)=af
an= *_i64(a,uint32(l0))
*_i64(a,uint32(d)+16)=an
x=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=x
ah=Fn13301(m,x,d+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c:m.G0=d+32
return
g:if l1== -1{goto v
}
if l3&83886080==0{goto w
}
y=l3
x:g=l1
c=y
e=o
goto d
v:g=l3
c=p
e=o
goto d
w:y=l3|33554432
goto x
h:aj= *_i64(a,uint32(h))
f=aj
goto e
a:return
i:q=p
k=0
goto f
j:H= *_i32(a,uint32(i))
j=H+8
goto k
l:q=0
k=j
goto f
m:r=j
goto n
o:al= *_i64(a,uint32(l))
n=al
goto p
q:z=n|33554432
goto r
s:Fn13803(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
Fn11511(m,l4,9294680,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
t:if c&33554432!=0{goto y
}
Fn2333(m,l0,g,c,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
y:Fn13803(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if B!=0{goto z
}
if C!=0{goto A
}
*_i32(a,uint32(l0)+8)=2
goto c
z: *_i32(a,uint32(l0)+8)=1
Q= *(*int32)(unsafe.Add(a,_consts[26]))
R=Fn11970(m,Q,9512333,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
A: *_i32(a,uint32(l0)+8)=1
goto c
u:if B!=0{goto B
}
Fn13803(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if C!=0{goto C
}
*_i32(a,uint32(l0)+8)=2
goto c
B:U= *(*int32)(unsafe.Add(a,_consts[26]))
s=int32(*_u8(a,uint32(l0)+8))
if s==10{goto D
}
u=l0
v=s
E:switch v&255-2{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8,9,13,15:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
case 14:goto R
case 16:goto S
case 17:goto T
default:w=8793884
}
U:b=w
b: *_i32(a,uint32(d))=b
Z=Fn11991(m,U,0,9522204,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13803(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
goto c
S:w=8787396
goto U
G:b=8879606
goto b
F:b=8905609
goto b
N:base.Wasm_trap_unreachable()
for{}
T:b=8524527
goto b
R:b=9023364
goto b
Q:b=9017202
goto b
K:b=8423666
goto b
P:b=8952703
goto b
O:b=8952984
goto b
M:b=8987399
goto b
J:b=8850815
goto b
I:b=8524692
goto b
H:b=8482294
goto b
L:W= *_i32(a,uint32(u))
X= *_i32(a,uint32(W)+16)
Y= *_i32(a,uint32(X)+4)
b=Y+20
goto b
D:t= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(t)+16))
u=t+8
v=V
goto E
C: *_i32(a,uint32(l0)+8)=1
goto c
}
func Fn2335(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,F,b,o,r,G,p,H,s,I,J,t,h,u,v,K int32
var L,N,q,w,x,y,z,A,B,O,i,j,k,l,P,d int32
var Q,f,g,C,R,S,T,U,V,W,X,Y,Z,aa,ab,D int32
var e,ac,ad,ae,af,ag int32
var ah,ai,n,E,aj int64
_,_=U,Z
c=0
F=m.G0
b=F-32
m.G0=b
*_i64(a,uint32(b)+16)=516
o= *_i32(a,uint32(l0)+28)
if uint32(o-4)<=4294967292{goto k
}
p=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H==4{goto l
}
s=1
I=Fn11526(m,p,b+24,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto g
}
i=9
j=p
k=s
l=c
f:Fn11503(m,i,k,0,l,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+32
return
c:E= *_i64(a,uint32(b)+24)
if 5<uint64(E){goto h
}
switch base.I32_wrap_i64(E)-1{case 0:e=27975920
goto d
case 1:goto m
case 2:goto h
case 3:goto n
case 4:goto o
default:}
e=27975904
d:ac= *(*int32)(unsafe.Add(a,_consts[25]))
if ac!=0{goto b
}
ad=int32(*_u8(a,uint32(e)+8))
if ad!=7{goto i
}
aj= *_i64(a,uint32(b)+16)
Fn2336(m,e,g,aj,l1,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
e:if q!=0{goto p
}
n= *_i64(a,uint32(b)+16)
if uint64(n-512)<12{f=d
g=c
goto c
}
if n==1024{f=d
g=c
goto c
}
if uint64(n-256)<22{f=d
g=c
goto c
}
*_i64(a,uint32(b))=n
Fn10898(m,0,2,9012612,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:d=base.B2i32(B!=0)
goto e
r:d=0
goto e
k:r=1
Fn11502(m,r,3)
a=m.M
G=m.ExcPending
if G==0{i=r
j=c
k=c
l=c
goto f
}
a:return
g:t=1
if o==t{f=t
g=c
goto c
}
h=l0- -64
u=int32(*_u8(a,uint32(l0)+72))
if u!=7{goto s
}
N= *_i32(a,uint32(h))
q=N
t:w=1
if o!=3{d=w
goto e
}
x=int32(*_u8(a,uint32(l0)+88))
if x==3{d=w
goto e
}
y=2
if x==y{goto r
}
z=3
A=l0+80
B=Fn11523(m,A,z)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if B!=2{goto q
}
i=9
j=A
k=z
l=y
goto f
l:ah= *_i64(a,uint32(p))
*_i64(a,uint32(b)+24)=ah
goto g
j:q=0
goto t
s:if u==4{goto u
}
v=2
K=Fn11526(m,h,b+16,v)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto j
}
i=9
j=h
k=v
l=8
goto f
u:ai= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=ai
goto j
p:f=d
g=q
goto c
i: *_i32(a,uint32(l1)+8)=1
goto b
h:Fn11511(m,1,8494535,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[25]))
if ag!=0{goto b
}
goto i
n:W=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if W==1{goto v
}
w:ab=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if ab!=0{goto x
}
D=28086424
y:e=D
goto d
o:C=27975968
R=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if R!=1{e=C
goto d
}
S= *(*int32)(unsafe.Add(a,_consts[19]))
T= *_i32(a,uint32(S)+292)
U=Fn11840(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=C
goto d
m:e=27975936
goto d
v:X= *(*int32)(unsafe.Add(a,_consts[19]))
Y= *_i32(a,uint32(X)+296)
Z=Fn11840(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto w
x:D=27975952
goto y
}
func Fn2421(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,b,N,l,O,n,P,Q,o,p,R,S,T,U,V,q int32
var W,X,r,Y,Z,aa,ab,s,h,ac,i,ad,j,ae,af,ag int32
var ah,ai,aj,ak,al,am,t,u,an,ao,ap,aq,ar,as,at,au int32
var av,aw,v,ax,d,ay,w,x,f,az,aA,aB,y,z,A,aC int32
var aD,B,g,aE,aF,aG,C,D,E,aH,aI,F,aJ,aK,aL,k int32
var c,G,aM,aN,H,I,aO,aP,aQ,J,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,K,a0,a1,a2,e int32
_,_,_,_,_,_=X,ag,al,ar,aT,aY
L=m.G0
b=L-288
m.G0=b
N= *_i32(a,uint32(l0)+4)
if N!= -1{goto g
}
*_i32(a,uint32(b)+12)=128
l= *_i32(a,uint32(l0))
O= *_i32(a,uint32(l1)+uint32(_consts[29]))
n=Fn2413(m,l,12289,O*1000)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if n<=0{goto j
}
U=Fn14022(m,l,b+16,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=U
k: *_i32(a,uint32(l0)+4)=q
W= *_i32(a,uint32(l0))
X=Fn14042(m,W)
a=m.M
r= -1
*_i32(a,uint32(l0))=r
Y= *_i32(a,uint32(l0)+4)
if Y!=r{goto g
}
e=0
c:m.G0=b+288
return e
g:Z=int32(*_u8(a,uint32(l1)+uint32(_consts[30])))
if Z!=1{e=l0
goto c
}
aa=int32(*_u8(a,uint32(l1)+uint32(_consts[31])))
if aa!=1{e=l0
goto c
}
ab= *_i32(a,uint32(l1)+uint32(_consts[32]))
s= *_i32(a,uint32(ab)+4)
if s==0{goto l
}
i=Fn16426(m,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[33]))=i
if i==0{goto m
}
af= *_i32(a,uint32(l0)+4)
ag=Fn16441(m,i,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(l1)+uint32(_consts[34])))
if ai==1{goto n
}
o:t= *_i32(a,uint32(l1)+uint32(_consts[35]))
if t==0{goto p
}
aq= *_i32(a,uint32(l0)+uint32(_consts[33]))
ar=Fn16492(m,aq,0,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+uint32(_consts[33]))
au=Fn16566(m,at,t)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto h
}
K=0
Fn10898(m,K,2,8737610,K)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0)+uint32(_consts[33]))
Fn16430(m,a1)
a=m.M
a2=m.ExcPending
if a2==0{e=0
goto c
}
a:return 0
j:if n!=0{goto q
}
o=73
*(*int32)(unsafe.Add(a,_consts[36]))=o
p=o
r:R=Fn10949(m,p,b+16,256)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=R
Fn10898(m,0,2,8635152,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q= -1
goto k
q:Q= *(*int32)(unsafe.Add(a,_consts[36]))
p=Q
goto r
l:h=0
Fn10898(m,h,2,8449943,h)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
e=h
goto c
m:j=0
Fn10898(m,j,2,8948875,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=j
goto c
n:aj= *_i32(a,uint32(l0)+uint32(_consts[33]))
ak= *_i32(a,uint32(l1)+uint32(_consts[32]))
al=Fn16445(m,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto o
p:u=0
Fn10898(m,u,2,9458216,u)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+uint32(_consts[33]))
Fn16430(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e=0
goto c
h:aw= *_i32(a,uint32(l0)+uint32(_consts[33]))
v=Fn16451(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d= *_i32(a,uint32(l0)+uint32(_consts[33]))
if d!=0{goto s
}
c=base.B2i32(v<=0)
b:G=2
if uint32(G)<=uint32(c-G){goto t
}
aM= *_i32(a,uint32(l0)+4)
aN=0
*_u16(a,uint32(b)+286)=uint16(aN)
H=2
if c==H{goto u
}
I=H
v: *_u16(a,uint32(b)+284)=uint16(I)
*_i32(a,uint32(b)+280)=aM
aO=Fn14047(m,b+280,1,300)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<=0{goto d
}
aQ=int32(*_i16(a,uint32(b)+286))
if 0<aQ{goto h
}
d: *_i32(a,uint32(l0)+uint32(_consts[37]))=1
e=l0
goto c
w:aX= *_i32(a,uint32(l0)+uint32(_consts[33]))
aY=Fn16462(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto d
x:J=0
Fn10898(m,J,2,9062855,J)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+uint32(_consts[33]))
aT=Fn16462(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l0)+uint32(_consts[33]))
Fn16430(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
e=0
goto c
s:if 0<v{k=0
goto e
}
ay= *_i32(a,uint32(d))
if ay!=0{goto y
}
w= *_i32(a,uint32(d)+124)
switch w-1{case 0:k=w
goto e
case 1:goto f
default:}
x= *_i32(a,uint32(d)+52)
if x==3{goto z
}
B=x
A:if B==2{goto B
}
C:aI= *_i32(a,uint32(d)+52)
F=aI-4
if uint32(F)<5{goto D
}
i:aJ=int32(*_u8(a,uint32(d)+72))
if aJ&2==0{goto f
}
aK= *_i32(a,uint32(d)+304)
if aK!=0{goto f
}
c=6
goto b
e:c=k
goto b
y:c=1
goto b
D:aL=int32(*_u8(a,uint32(F)+uint32(_consts[38])))
k=aL
goto e
f:c=5
goto b
z:f= *_i32(a,uint32(d)+40)
az=Fn17203(m,f,1)
a=m.M
if az!=0{goto E
}
aA=Fn17203(m,f,2)
a=m.M
if aA!=0{goto F
}
aB=Fn17203(m,f,4)
a=m.M
if aB!=0{goto G
}
aC= *_i32(a,uint32(d))
if aC!=0{goto i
}
aD= *_i32(a,uint32(d)+52)
B=aD
goto A
E:c=2
goto b
F:c=3
goto b
G:y= *_i32(a,uint32(f)+32)
if y==3{goto H
}
z=5
I:if y==2{goto J
}
A=z
K:c=A
goto b
H:z=8
goto I
J:A=7
goto K
B:g= *_i32(a,uint32(d)+44)
aE=Fn17203(m,g,2)
a=m.M
if aE!=0{goto L
}
aF=Fn17203(m,g,1)
a=m.M
if aF!=0{goto M
}
aG=Fn17203(m,g,4)
a=m.M
if aG!=0{goto N
}
aH= *_i32(a,uint32(d))
if aH!=0{goto i
}
goto C
L:c=3
goto b
M:c=2
goto b
N:C= *_i32(a,uint32(g)+32)
if C==3{goto O
}
D=5
P:if C==2{goto Q
}
E=D
R:c=E
goto b
O:D=8
goto P
Q:E=7
goto R
t:switch c{case 0:goto d
default:goto x
case 6:goto w
}
u:I=513
goto v
}
func Fn2428(m*base.Module,l0 int32)int32{a:=m.M
var G,b,H,k,I,f,J,l,K,L,n,o,N,O,p,P int32
var Q,q,g,R,h,e,S,c,r,s,t,T,U,V,u,v int32
var w,W,X,Y,i,x,y,Z,aa,ab,z,ac,ad,ae,af,ag int32
var ah,A,B,C,D,ai,aj,ak,j,E,al,F,am,d int32
G=m.G0
b=G-272
m.G0=b
H=int32(*_u8(a,uint32(l0)+uint32(_consts[39])))
if H==1{goto f
}
f= *_i32(a,uint32(l0)+uint32(_consts[40]))
J= *_i32(a,uint32(f)+4)
l=Fn2413(m,J,12289,1000)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l<=0{goto g
}
Q=1
*_u8(a,uint32(l0)+uint32(_consts[39]))=uint8(Q)
q= *_i32(a,uint32(l0)+uint32(_consts[41]))
g=int32(*_u8(a,uint32(l0)+uint32(_consts[42])))
R= *_i32(a,uint32(f)+4)
h=f+12
e=Fn2417(m,l0,R,h,4096)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
switch e+1{case 0:goto b
case 1:goto h
default:}
if q==1{goto i
}
Z= *_i32(a,uint32(l0)+uint32(_consts[43]))
aa=Fn11217(m,Z,h,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=e{goto b
}
z=g
j:ac=0
*_u8(a,uint32(l0)+uint32(_consts[39]))=uint8(ac)
*_u8(a,uint32(l0)+uint32(_consts[42]))=uint8(z)
d=2
c:m.G0=b+272
return d
f:k=0
Fn10898(m,k,2,8901525,k)
a=m.M
I=m.ExcPending
if I==0{d=0
goto c
}
a:return 0
g:if l!=0{goto k
}
n=73
*(*int32)(unsafe.Add(a,_consts[36]))=n
o=n
l:N=Fn10949(m,o,b+16,256)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b))=N
p=2
Fn10898(m,0,p,8635152,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=p
goto c
k:L= *(*int32)(unsafe.Add(a,_consts[36]))
o=L
goto l
b:F=0
*_u16(a,uint32(l0)+uint32(_consts[44]))=uint16(F)
Fn2411(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=F
goto c
h:if q!=1{goto e
}
if g&255!=13{goto e
}
ad= *_i32(a,uint32(l0)+uint32(_consts[43]))
Fn11215(m,ad,13)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:Fn2411(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
ag=Fn2408(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto b
}
A=l0+148
m:B=int32(*_u8(a,uint32(A)))
if 9<uint32((B-48)&255){goto d
}
C=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((C-48)&255){goto d
}
D=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((D-48)&255){goto d
}
ai=int32(*_u8(a,uint32(l0)+151))
if ai==32{goto n
}
d:aj=Fn2408(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto m
}
goto b
i:c=h
r=g
s=e
o:if r&255==13{goto p
}
q:u=13
v=int32(*_u8(a,uint32(c)))
if v==u{i=u
goto r
}
w=v
s:W= *_i32(a,uint32(l0)+uint32(_consts[43]))
Fn11215(m,W,base.I32_extend8_s(w))
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(c)))
i=Y
r:x=1
y=s-x
if y!=0{c=c+x
r=i
s=y
goto o
}
z=i
goto j
p:t=10
T=int32(*_u8(a,uint32(c)))
if T==t{w=t
goto s
}
U= *_i32(a,uint32(l0)+uint32(_consts[43]))
Fn11215(m,U,13)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto q
n:j=B*100+C*10+D-5328
*_i32(a,uint32(l0)+144)=j
base.MemoryCopy(m,A,l0+152,int32(4092))
E= *_i32(a,uint32(l0)+uint32(_consts[45]))
if E!=0{goto t
}
u:if base.B2i32(j!=250)&base.B2i32(j!=226)!=0{goto b
}
al=0
*_u16(a,uint32(l0)+uint32(_consts[44]))=uint16(al)
d=1
goto c
t: *_i32(a,uint32(l0)+uint32(_consts[45]))=E-4
goto u
}
func Fn2455(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,ah,I,ai,l,aj,n,c,ak,al,o,am,J,an,u int32
var v,K,L,N,p,O,q,P,ao,w,ap,aq,ar,x,as,at int32
var au,Q,av,y,aw,ax,ay,R,az,z,aA,aB,aC,S,aD,A int32
var aE,aF,aG,T,aH,aI,aJ,aK,aL,aM,e,B,C,D,E,U int32
var aN,h,V,d,f,r,s,i,aO,aP,aQ,W,aR,X,aS,Y int32
var aT,Z,F,g,j,t,aa,G,k,ab,H int32
var aU,aV,aW,aX,ac,ad,ae,af int64
ag=m.G0
b=ag-96
m.G0=b
ah= *_i32(a,uint32(l0)+28)
if ah!=5{goto l
}
n=l0+48
c= *(*int32)(unsafe.Add(a,_consts[46]))
ak=int32(*_u8(a,uint32(l0)+56))
if ak==8{goto m
}
w=c
n:if w==0{goto o
}
aq= *_i32(a,uint32(w)+4)
Fn11503(m,3,1,aq+20,0,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:m.G0=b+96
return
l:I=5
Fn11502(m,I,I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
aj=m.ExcPending
if aj==0{goto b
}
a:return
d:x=l0- -64
as=int32(*_u8(a,uint32(l0)+72))
if as==4{goto p
}
at=Fn11526(m,x,b+88,2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto f
}
Q=0
Fn11503(m,9,2,Q,Q,x)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
m:if c==0{goto d
}
al= *_i32(a,uint32(n))
o= *_i32(a,uint32(al)+16)
if o==c{goto d
}
am=int32(*_u8(a,uint32(c)+16))
if am&1!=0{goto q
}
N=o
r:p= *_i32(a,uint32(N)+8)
O=base.B2i32(p==c)
if p==c{q=O
goto e
}
if p!=0{N=p
goto r
}
q=O
e:P=q
s:if P!=0{goto d
}
ao= *(*int32)(unsafe.Add(a,_consts[46]))
w=ao
goto n
q:J= *_i32(a,uint32(o)+312)
if J==0{goto t
}
an= *_i32(a,uint32(o)+328)
u=an
v=J-1
u:K= *_i32(a,uint32(u))
L=base.B2i32(K==c)
if K==c{q=L
goto e
}
if v!=0{u=u+4
v=v-1
goto u
}
q=L
goto e
t:P=0
goto s
o:Fn11503(m,9,1,0,18,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
f:y=l0+80
aw=int32(*_u8(a,uint32(l0)+88))
if aw==4{goto v
}
ax=Fn11526(m,y,b+80,3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto g
}
R=0
Fn11503(m,9,3,R,R,y)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
p:aU= *_i64(a,uint32(x))
*_i64(a,uint32(b)+88)=aU
goto f
g:z=l0+96
aA=int32(*_u8(a,uint32(l0)+104))
if aA==4{goto w
}
aB=Fn11526(m,z,b+72,4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto h
}
S=0
Fn11503(m,9,4,S,S,z)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
v:aV= *_i64(a,uint32(y))
*_i64(a,uint32(b)+80)=aV
goto g
h:A=l0+112
aE=int32(*_u8(a,uint32(l0)+120))
if aE==4{goto x
}
aF=Fn11526(m,A,b- -64,5)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto i
}
T=0
Fn11503(m,9,5,T,T,A)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
w:aW= *_i64(a,uint32(z))
*_i64(a,uint32(b)+72)=aW
goto h
i:ac= *_i64(a,uint32(b)+88)
if 256<=uint64(ac){goto y
}
ad= *_i64(a,uint32(b)+80)
if 256<=uint64(ad){goto z
}
ae= *_i64(a,uint32(b)+72)
if 256<=uint64(ae){goto A
}
af= *_i64(a,uint32(b)+64)
if 128<=uint64(af){goto B
}
aM= *_i32(a,uint32(n))
e= *_i32(a,uint32(aM-8))
B=base.I32_wrap_i64(ac)
C=base.I32_wrap_i64(ad)
D=base.I32_wrap_i64(ae)
E=base.I32_wrap_i64(af)
U=0
aN= *_i32(a,uint32(e)+uint32(_consts[47]))
if aN==U{goto C
}
H=C<<8+B<<16+D+E<<24
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(H)
goto b
x:aX= *_i64(a,uint32(A))
*_i64(a,uint32(b)+64)=aX
goto i
y: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
A: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,b+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
B: *_i32(a,uint32(b)+48)=127
Fn11511(m,5,9528008,b+48)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
C:h= *_i32(a,uint32(e)+12)
if 0<h{goto D
}
E: *_i32(a,uint32(e)+12)=h+1
G=h
F:k=e+G<<2
*_i32(a,uint32(k+1040))=C
*_i32(a,uint32(k+16))=B
*_i32(a,uint32(k+2064))=D
*_i32(a,uint32(k)+uint32(_consts[48]))=E
*_i32(a,uint32(k+3088))=0
H=G
goto j
k:H=ab
goto j
D:V= -1
d=e+6200
f=U
r=V
s=V
i=260100
G:aO= *_i32(a,uint32(d-3112))
if aO!=0{goto H
}
aP= *_i32(a,uint32(e)+uint32(_consts[37]))
if f==aP{g=r
j=s
t=i
goto c
}
aQ= *_i32(a,uint32(d-5160))
W=aQ-C
aR= *_i32(a,uint32(d-6184))
X=aR-B
aS= *_i32(a,uint32(d-4136))
Y=aS-D
aT= *_i32(a,uint32(d))
Z=aT-E
F=W*W+X*X+Y*Y+Z*Z
if i<=F{g=r
j=s
t=i
goto c
}
if F!=0{g=r
j=f
t=F
goto c
}
ab=f
goto k
I:if g!= -1{G=g
goto F
}
if h==256{ab=j
goto k
}
goto E
c:aa=f+1
if h!=aa{d=d+4
f=aa
r=g
s=j
i=t
goto G
}
goto I
H:g=f
j=s
t=i
goto c
}
func Fn2456(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,b,ag,z,ah,e,ai,f,c,aj,ak,g,al,A,am,k int32
var l,B,C,D,h,E,i,F,an,n,ao,ap,aq,o,ar,as int32
var at,G,au,p,av,aw,ax,H,ay,q,az,aA,aB,I,aC,r int32
var aD,aE,aF,J,aG,aH,aI,aJ,aK,aL,s,K,L,N,O,t int32
var aM,P,d,u,v,j,w,aN,aO,Q,aP,R,aQ,S,aR,T int32
var U,V,W,X,Y,x,Z,aa,y int32
var aS,aT,aU,aV,ab,ac,ad,ae int64
af=m.G0
b=af-96
m.G0=b
ag= *_i32(a,uint32(l0)+28)
if ag!=5{goto j
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[46]))
aj=int32(*_u8(a,uint32(l0)+56))
if aj==8{goto k
}
n=c
l:if n==0{goto m
}
ap= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,ap+20,0,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+96
return
j:z=5
Fn11502(m,z,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
ai=m.ExcPending
if ai==0{goto b
}
a:return
c:o=l0- -64
ar=int32(*_u8(a,uint32(l0)+72))
if ar==4{goto n
}
as=Fn11526(m,o,b+88,2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto e
}
G=0
Fn11503(m,9,2,G,G,o)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
k:if c==0{goto c
}
ak= *_i32(a,uint32(f))
g= *_i32(a,uint32(ak)+16)
if g==c{goto c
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
q:if F!=0{goto c
}
an= *(*int32)(unsafe.Add(a,_consts[46]))
n=an
goto l
o:A= *_i32(a,uint32(g)+312)
if A==0{goto r
}
am= *_i32(a,uint32(g)+328)
k=am
l=A-1
s:B= *_i32(a,uint32(k))
C=base.B2i32(B==c)
if B==c{i=C
goto d
}
if l!=0{k=k+4
l=l-1
goto s
}
i=C
goto d
r:F=0
goto q
m:Fn11503(m,9,1,0,18,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
e:p=l0+80
av=int32(*_u8(a,uint32(l0)+88))
if av==4{goto t
}
aw=Fn11526(m,p,b+80,3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto f
}
H=0
Fn11503(m,9,3,H,H,p)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
n:aS= *_i64(a,uint32(o))
*_i64(a,uint32(b)+88)=aS
goto e
f:q=l0+96
az=int32(*_u8(a,uint32(l0)+104))
if az==4{goto u
}
aA=Fn11526(m,q,b+72,4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto g
}
I=0
Fn11503(m,9,4,I,I,q)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
t:aT= *_i64(a,uint32(p))
*_i64(a,uint32(b)+80)=aT
goto f
g:r=l0+112
aD=int32(*_u8(a,uint32(l0)+120))
if aD==4{goto v
}
aE=Fn11526(m,r,b- -64,5)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto h
}
J=0
Fn11503(m,9,5,J,J,r)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
u:aU= *_i64(a,uint32(q))
*_i64(a,uint32(b)+72)=aU
goto g
h:ab= *_i64(a,uint32(b)+88)
if 256<=uint64(ab){goto w
}
ac= *_i64(a,uint32(b)+80)
if 256<=uint64(ac){goto x
}
ad= *_i64(a,uint32(b)+72)
if 256<=uint64(ad){goto y
}
ae= *_i64(a,uint32(b)+64)
if 128<=uint64(ae){goto z
}
aL= *_i32(a,uint32(f))
s= *_i32(a,uint32(aL-8))
K=base.I32_wrap_i64(ab)
L=base.I32_wrap_i64(ac)
N=base.I32_wrap_i64(ad)
O=base.I32_wrap_i64(ae)
t=0
aM= *_i32(a,uint32(s)+uint32(_consts[47]))
if aM==t{goto A
}
y=L<<8+K<<16+N+O<<24
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(y)
goto b
v:aV= *_i64(a,uint32(r))
*_i64(a,uint32(b)+64)=aV
goto h
w: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+48)=127
Fn11511(m,5,9528008,b+48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
B:d=s+6200
u=1
v= -1
j=t
w=t
C:aN= *_i32(a,uint32(d-3112))
if aN==0{goto D
}
Y=u
x=v
Z=j
E:aa=w+1
if P!=aa{d=d+4
u=Y
v=x
j=Z
w=aa
goto C
}
y=x
goto i
A:P= *_i32(a,uint32(s)+12)
if 0<P{goto B
}
y= -1
goto i
D:aO= *_i32(a,uint32(d-5160))
Q=aO-L
aP= *_i32(a,uint32(d-6184))
R=aP-K
aQ= *_i32(a,uint32(d-4136))
S=aQ-N
aR= *_i32(a,uint32(d))
T=aR-O
U=Q*Q+R*R+S*S+T*T
V=u|base.B2i32(U<j)
if V!=0{goto F
}
W=j
G:if V!=0{goto H
}
X=v
I:Y=0
x=X
Z=W
goto E
F:W=U
goto G
H:X=w
goto I
}
func Fn2599(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,G,d,H,I,c,o,J,e,p,f,K,L,N,O,P int32
var Q,q,r,R,s,g,t,u,v,w,x,S,T,y,z,U int32
var h,A,V,W,B,X,i,C,j,Y,Z,aa,ab,ac,ad,D int32
var k,ae,l,E,F,n,af,ag,ah,ai,aj,ak int32
_,_,_=P,ac,aj
b= *_i32(a,uint32(l1)+uint32(_consts[49]))
if b== -1000{goto b
}
G= *_i32(a,uint32(l1)+28)
d=G+b
*_i32(a,uint32(l1)+uint32(_consts[49]))=d
H= *_i32(a,uint32(l1)+uint32(_consts[50]))
I= *_i32(a,uint32(b<<2)+uint32(_consts[51]))
if 0<b{goto d
}
c=l0
e: *_i32(a,uint32(l1)+uint32(_consts[50]))=c
if 8<=d{goto f
}
v=c
w=d
g:x= *_i32(a,uint32(l1)+uint32(_consts[52]))
S= *_i32(a,uint32(l1)+uint32(_consts[53]))
T= *_i32(a,uint32(l1)+32)
if S<=T{goto h
}
if x==0{goto i
}
j: *_i32(a,uint32(l1)+uint32(_consts[52]))=0
y= *_i32(a,uint32(l1)+uint32(_consts[54]))
*_i32(a,uint32(l1)+28)=y
z= -1
*_i32(a,uint32(l1)+32)=int32(int64(z<<(uint(y)%32))^int64(z))
c:V= *_i32(a,uint32(l1)+uint32(_consts[55]))
if l0!=V{goto b
}
if w<=0{goto k
}
B=l1+30104
X= *_i32(a,uint32(l1)+uint32(_consts[56]))
i=X
C=v
l: *_i32(a,uint32(l1)+uint32(_consts[56]))=i+1
*_u8(a,uint32(i+B))=uint8(C)
j= *_i32(a,uint32(l1)+uint32(_consts[56]))
if 254<=j{goto m
}
k=j
n:ae= *_i32(a,uint32(l1)+uint32(_consts[50]))
l=8
E=int32(uint32(ae)>>(uint(l)%32))
*_i32(a,uint32(l1)+uint32(_consts[50]))=E
F= *_i32(a,uint32(l1)+uint32(_consts[49]))
*_i32(a,uint32(l1)+uint32(_consts[49]))=F-l
if l<F{i=k
C=E
goto l
}
n=k
o: *_i32(a,uint32(l1)+uint32(_consts[49]))= -1000
if n<=0{goto b
}
af= *_i32(a,uint32(l1)+uint32(_consts[57]))
Fn2645(m,n&255,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l1)+uint32(_consts[56]))
ai= *_i32(a,uint32(l1)+uint32(_consts[57]))
aj=Fn2654(m,l1+30104,ah,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+uint32(_consts[56]))=0
b:return
d:c=int32(int64(H&I)|int64(l0<<(uint(b)%32)))
goto e
f:o=l1+30104
J= *_i32(a,uint32(l1)+uint32(_consts[56]))
e=J
p=c
p: *_i32(a,uint32(l1)+uint32(_consts[56]))=e+1
*_u8(a,uint32(e+o))=uint8(p)
f= *_i32(a,uint32(l1)+uint32(_consts[56]))
if 254<=f{goto q
}
r=f
r:R= *_i32(a,uint32(l1)+uint32(_consts[50]))
s=8
g=int32(uint32(R)>>(uint(s)%32))
*_i32(a,uint32(l1)+uint32(_consts[50]))=g
t= *_i32(a,uint32(l1)+uint32(_consts[49]))
u=t-s
*_i32(a,uint32(l1)+uint32(_consts[49]))=u
if 15<t{e=r
p=g
goto p
}
v=g
w=u
goto g
q:K= *_i32(a,uint32(l1)+uint32(_consts[57]))
Fn2645(m,f&255,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l1)+uint32(_consts[56]))
O= *_i32(a,uint32(l1)+uint32(_consts[57]))
P=Fn2654(m,o,N,O)
a=m.M
Q=m.ExcPending
if Q==0{q=0
*_i32(a,uint32(l1)+uint32(_consts[56]))=q
r=q
goto r
}
a:return
i:U= *_i32(a,uint32(l1)+28)
h=U+1
*_i32(a,uint32(l1)+28)=h
if h==12{goto s
}
A= -1
*_i32(a,uint32(l1)+32)=int32(int64(A<<(uint(h)%32))^int64(A))
goto c
h:if x!=0{goto j
}
goto c
s: *_i32(a,uint32(l1)+32)=4096
goto c
k:W= *_i32(a,uint32(l1)+uint32(_consts[56]))
n=W
goto o
m:Y= *_i32(a,uint32(l1)+uint32(_consts[57]))
Fn2645(m,j&255,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+uint32(_consts[56]))
ab= *_i32(a,uint32(l1)+uint32(_consts[57]))
ac=Fn2654(m,B,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
D=0
*_i32(a,uint32(l1)+uint32(_consts[56]))=D
k=D
goto n
}
func Fn2766(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,am,b,J,K,an,n,ao,L,N,ap,O,o,aq,ar,p int32
var w,x,P,Q,R,as,S,q,at,au,T,y,z,A,U,V int32
var W,X,av,c,Y,aw,ax,B,C,ay,Z,r,az,aa,ab,D int32
var s,d,e,aA,ac,aB,aC,aD,aE,aF,E,ad,aG,aH,ae,F int32
var f,g,aI,af,h,aJ,aK,ag,i,ah,aL,aM,G,t,aN,H int32
var ai,aO,aP,I,aj,j,u,ak,aQ,k,l,aR,al,aS int32
_,_=aL,aO
v=0
am=m.G0
b=am-4096
m.G0=b
J= *_i32(a,uint32(l0)+28)
if uint32(J-3)<=4294967293{goto m
}
n=l0+48
ao=int32(*_u8(a,uint32(l0)+56))
if ao!=6{goto n
}
O= *_i32(a,uint32(n))
if O!=0{o=O
goto e
}
p=0
o:w=0
if J==1{c=w
goto c
}
x=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P!=6{goto p
}
S= *_i32(a,uint32(x))
if S==0{c=w
goto c
}
q=S
q:at= *_i32(a,uint32(q)+16)
au=Fn37997(m,q+20)
a=m.M
if at==au{c=q
goto c
}
T=2
r:y=T
z=x
A=17
f:U=9
V=A
W=y
X=z
s:Fn11503(m,U,W,0,V,X)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:m.G0=b+4096
return
c:Y= *_i32(a,uint32(p)+16)
if 1025<=uint32(Y){goto t
}
if Y==0{goto u
}
if c==0{goto v
}
aC= *_i32(a,uint32(c)+16)
switch aC{case 0:goto g
case 1:goto w
default:}
x:aE=Fn13814(m,c+20,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
goto b
m:K=1
Fn11502(m,K,2)
a=m.M
an=m.ExcPending
if an==0{U=K
V=v
W=v
X=v
goto s
}
a:return
e:aq= *_i32(a,uint32(o)+16)
ar=Fn37997(m,o+20)
a=m.M
if aq==ar{p=o
goto o
}
y=1
z=n
A=16
goto f
n:L=1
N=Fn11520(m,n,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if N!=0{o=N
goto e
}
y=L
z=n
A=16
goto f
p:if P==1{c=w
goto c
}
Q=2
R=Fn11520(m,x,Q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if R!=0{q=R
goto q
}
T=Q
goto r
t:Fn11511(m,1,8841766,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
u:Fn11516(m,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
v:B=p+20
C=0
if B==C{D=C
goto i
}
ay=int32(*_u8(a,uint32(B)))
if ay==0{D=C
goto i
}
Z=28158228
y:r= *_i32(a,uint32(Z))
if r==0{goto z
}
az=Fn37990(m,r+12,B)
a=m.M
if az!=0{Z=r
goto y
}
aa= *_i32(a,uint32(r)+4)
if aa!=0{goto A
}
ab=27832144
B:D=ab
i:s=D
C:if s==0{goto D
}
d=Fn37997(m,s)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ac=e+20
if d!=0{goto E
}
F: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
aB=0
*_u8(a,uint32(d+ac))=uint8(aB)
goto b
z:s=27832144
goto C
A:ab=aa
goto B
D: *_i32(a,uint32(l1)+8)=2
goto b
E:base.MemoryCopy(m,ac,s,d)
goto F
h:f=p+20
g=0
if f==g{j=g
goto d
}
aI=int32(*_u8(a,uint32(f)))
if aI==0{j=g
goto d
}
af=28158228
G:h= *_i32(a,uint32(af))
if h==0{goto H
}
aJ=Fn37990(m,h+12,f)
a=m.M
if aJ!=0{af=h
goto G
}
if b!=0{G=h
goto j
}
aK= *_i32(a,uint32(h)+4)
I=aK
I:if I!=0{goto J
}
aj=27832144
K:j=aj
d:u=j
L:if u==0{goto M
}
k=Fn37997(m,u)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
al=l+20
if k!=0{goto N
}
O: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
aS=0
*_u8(a,uint32(k+al))=uint8(aS)
goto b
g:E= *(*int32)(unsafe.Add(a,_consts[58]))
if b==0{goto P
}
aG=Fn37997(m,E)
a=m.M
if 4096<uint32(aG+1){goto Q
}
aH=Fn37991(m,b,E)
a=m.M
ae=aH
R:F=ae
k:if F!=0{goto h
}
*_i32(a,uint32(l1)+8)=2
goto b
w:aD=int32(*_u8(a,uint32(c)+20))
if aD==48{goto g
}
goto x
P:ad=Fn37993(m,E)
a=m.M
if ad!=0{ae=ad
goto R
}
*(*int32)(unsafe.Add(a,_consts[36]))=48
F=0
goto k
Q: *(*int32)(unsafe.Add(a,_consts[36]))=68
F=0
goto k
j:t= *_i32(a,uint32(G)+4)
if t==0{goto l
}
aN=Fn37990(m,t,b)
a=m.M
if aN!=0{goto l
}
ai=t
S:aO=27832128
aP= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=aP+1
I=ai
goto I
H:if b==0{goto T
}
ag=Fn37997(m,f)
a=m.M
i=Fn38024(m,1,ag+13)
a=m.M
if i==0{j=g
goto d
}
ah=ag+1
if ah!=0{goto U
}
V:aL=28158228
aM= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(i))=aM
*(*int32)(unsafe.Add(a,_consts[60]))=i
G=i
goto j
T:u=27832144
goto L
U:base.MemoryCopy(m,i+12,f,ah)
goto V
l:H=Fn37993(m,b)
a=m.M
if H==0{j=g
goto d
}
Fn38023(m,t)
a=m.M
*_i32(a,uint32(G)+4)=H
ai=H
goto S
J:aj=I
goto K
M:ak=0
Fn13876(m,ak,8749025,ak)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
N:base.MemoryCopy(m,al,u,k)
goto O
}
func Fn2795(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,bb,b,T,bc,x,o,bd,be,bf,U,V,bg,W,X,bh int32
var bi,bj,Y,c,Z,bk,I,p,bl,bm,bn,aa,ab,bo,ac,ad int32
var bp,bq,br,ae,d,bs,J,bt,af,bu,bv,q,r,s,ag,bw int32
var y,bx,e,z,ah,by,bz,bA,bB,j,bC,bD,k,bE,K,bF int32
var ai,A,L,bG,aj,bH,bI,ak,B,al,bJ,t,u,am,bK,N int32
var an,ao,bL,ap,bM,aq,ar,as,C,at,D,au,av,aw,ax,ay int32
var az,f,g,aA,aB,aC,aD,aE,aF,aG,aH,bN,l,bO,bP,n int32
var bQ,O,bR,aI,E,P,bS,aJ,bT,bU,aK,F,aL,bV,v,w int32
var aM,bW,Q,aN,aO,bX,aP,bY,aQ,aR,aS,G,aT,H,aU,aV int32
var aW,aX,aY,aZ,h,i,a0,a1,a2,a3,a4,a5,a6,a7,bZ,b0 int32
var b1,R,b2,b3,b4,b5 int32
var b6,a8,b7,a9,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ba,ci int64
var cj,ck,cl,cm,cn,co,cp,cq,cr int64
S=0
bb=m.G0
b=bb-80
m.G0=b
*_i64(a,uint32(b)+64)=0
T= *_i32(a,uint32(l0)+28)
if T&-2!=2{goto k
}
x=1
o=l0+48
bd=Fn2785(m,o,b+76,x,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto l
}
I=2
p=l0- -64
bl=Fn2785(m,p,b+72,I,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto m
}
if T==2{goto f
}
J=l0+80
bt=int32(*_u8(a,uint32(l0)+88))
if bt==4{goto n
}
af=3
bu=Fn11526(m,J,b- -64,af)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto f
}
q=J
r=af
s=9
e:ag=0
Fn11503(m,s,r,ag,ag,q)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
d:m.G0=b+80
return
f:y= *_i32(a,uint32(b)+72)
a8=0
bx=m.G0
e=bx-32
m.G0=e
*_i64(a,uint32(e)+8)=3
z=base.I32_wrap_i64(a8)&268435455
*_i32(a,uint32(e)+20)=z
*_i32(a,uint32(e)+24)=z
*_u32(a,uint32(e)+28)=uint32(a8)
if z!=0{goto o
}
ah=base.B2i32(z!=0)
p: *_i32(a,uint32(e)+4)=ah
*_i32(a,uint32(e)+16)=e+20
by=Fn31598(m,y,e+4)
a=m.M
m.G0=e+32
if by==0{goto q
}
b7= *_i64(a,uint32(b)+64)
if 3<=uint64(b7){goto r
}
j= *(*int32)(unsafe.Add(a,_consts[61]))
bC= *_i32(a,uint32(j)+24)
bD= *_i32(a,uint32(j)+16)
k=Fn11462(m,(bC-int32(uint32(bD^-1)>>30)&1)<<4- -64)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
a9=0
*_i64(a,uint32(k)+8)=a9
*_i64(a,uint32(k))=a9
K=k+16
Fn13598(m,K,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ai=0
*_i32(a,uint32(K)+24)=ai
A= *_i32(a,uint32(j)+24)
if A==ai{goto g
}
L=k+48
bG=int32(*_u8(a,uint32(j)+19))
if bG&2==0{goto i
}
aj= *_i32(a,uint32(j)+216)
if aj==0{goto i
}
bH= *(*int32)(unsafe.Add(a,_consts[62]))
bI= *_i32(a,uint32(bH+aj))
ak=bI
s:B= *_i32(a,uint32(ak))
al=B+A<<4
bJ=int32(*_u8(a,uint32(j)))
if bJ!=1{goto t
}
as=A&3
if as!=0{goto u
}
ay=L
az=B
v:if uint32((A-1)&268435455)<3{goto g
}
f=ay
g=az
w:ca= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=ca
cb= *_i64(a,uint32(g))
*_i64(a,uint32(f))=cb
aA=24
cc= *_i64(a,uint32(g+aA))
*_i64(a,uint32(f+aA))=cc
aB=16
cd= *_i64(a,uint32(g+aB))
*_i64(a,uint32(f+aB))=cd
aC=40
ce= *_i64(a,uint32(g+aC))
*_i64(a,uint32(f+aC))=ce
aD=32
cf= *_i64(a,uint32(g+aD))
*_i64(a,uint32(f+aD))=cf
aE=48
cg= *_i64(a,uint32(g+aE))
*_i64(a,uint32(f+aE))=cg
aF=56
ch= *_i64(a,uint32(g+aF))
*_i64(a,uint32(f+aF))=ch
aG= -64
aH=g-aG
if aH!=al{f=f-aG
g=aH
goto w
}
g:Fn14160(m,k)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=K
l= *(*int32)(unsafe.Add(a,_consts[61]))
bO= *_i32(a,uint32(l)+24)
bP= *_i32(a,uint32(l)+16)
n=Fn11462(m,(bO-int32(uint32(bP^-1)>>30)&1)<<4- -64)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ba=0
*_i64(a,uint32(n)+8)=ba
*_i64(a,uint32(n))=ba
O=n+16
Fn13598(m,O,l)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aI=0
*_i32(a,uint32(O)+24)=aI
E= *_i32(a,uint32(l)+24)
if E==aI{goto h
}
P=n+48
bS=int32(*_u8(a,uint32(l)+19))
if bS&2==0{goto j
}
aJ= *_i32(a,uint32(l)+216)
if aJ==0{goto j
}
bT= *(*int32)(unsafe.Add(a,_consts[62]))
bU= *_i32(a,uint32(bT+aJ))
aK=bU
x:F= *_i32(a,uint32(aK))
aL=F+E<<4
bV=int32(*_u8(a,uint32(l)))
if bV!=1{goto y
}
aS=E&3
if aS!=0{goto z
}
aY=P
aZ=F
A:if uint32((E-1)&268435455)<3{goto h
}
h=aY
i=aZ
B:ck= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=ck
cl= *_i64(a,uint32(i))
*_i64(a,uint32(h))=cl
a0=24
cm= *_i64(a,uint32(i+a0))
*_i64(a,uint32(h+a0))=cm
a1=16
cn= *_i64(a,uint32(i+a1))
*_i64(a,uint32(h+a1))=cn
a2=40
co= *_i64(a,uint32(i+a2))
*_i64(a,uint32(h+a2))=co
a3=32
cp= *_i64(a,uint32(i+a3))
*_i64(a,uint32(h+a3))=cp
a4=48
cq= *_i64(a,uint32(i+a4))
*_i64(a,uint32(h+a4))=cq
a5=56
cr= *_i64(a,uint32(i+a5))
*_i64(a,uint32(h+a5))=cr
a6= -64
a7=i-a6
if a7!=aL{h=h-a6
i=a7
goto B
}
h:Fn14160(m,n)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=O
b0=Fn13259(m,b+48,b+32)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b0
R= *_i32(a,uint32(b)+76)
b2= *_i32(a,uint32(b)+64)
switch b2-1{case 0:goto C
case 1:goto D
default:}
Fn14155(m,k,n,R,y,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto d
k:Fn11502(m,2,3)
a=m.M
bc=m.ExcPending
if bc==0{q=S
r=S
s=1
goto e
}
a:return
l:bf= *(*int32)(unsafe.Add(a,_consts[25]))
if bf!=0{goto E
}
U=int32(*_u8(a,uint32(o)+8))
if U==10{goto F
}
W=o
X=U
G:switch X&255-2{case 0:goto H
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
default:Y=8793884
}
W:c=Y
b: *_i32(a,uint32(b)+16)=c
Z=1
Fn11510(m,Z,8752155,b+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
q=o
r=Z
s=x
goto e
E:q=o
r=1
s=x
goto e
U:Y=8787396
goto W
I:c=8879606
goto b
H:c=8905609
goto b
P:base.Wasm_trap_unreachable()
for{}
V:c=8524527
goto b
T:c=9023364
goto b
S:c=9017202
goto b
M:c=8423666
goto b
R:c=8952703
goto b
Q:c=8952984
goto b
O:c=8987399
goto b
L:c=8850815
goto b
K:c=8524692
goto b
J:c=8482294
goto b
N:bh= *_i32(a,uint32(W))
bi= *_i32(a,uint32(bh)+16)
bj= *_i32(a,uint32(bi)+4)
c=bj+20
goto b
F:V= *_i32(a,uint32(o))
bg=int32(*_u8(a,uint32(V)+16))
W=V+8
X=bg
goto G
m:bn= *(*int32)(unsafe.Add(a,_consts[25]))
if bn!=0{q=p
r=I
s=x
goto e
}
aa=int32(*_u8(a,uint32(p)+8))
if aa==10{goto X
}
ac=p
ad=aa
Y:switch ad&255-2{case 0:goto Z
case 1:goto aa
case 2:goto ab
case 3:goto ac
case 4:goto ad
case 5:goto ae
case 6:goto af
case 7:goto ag
case 8,9,13,15:goto ah
case 10:goto ai
case 11:goto aj
case 12:goto ak
case 14:goto al
case 16:goto am
case 17:goto an
default:ae=8793884
}
ao:d=ae
c: *_i32(a,uint32(b))=d
Fn11510(m,2,8752155,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
q=p
r=I
s=x
goto e
am:ae=8787396
goto ao
aa:d=8879606
goto c
Z:d=8905609
goto c
ah:base.Wasm_trap_unreachable()
for{}
an:d=8524527
goto c
al:d=9023364
goto c
ak:d=9017202
goto c
ae:d=8423666
goto c
aj:d=8952703
goto c
ai:d=8952984
goto c
ag:d=8987399
goto c
ad:d=8850815
goto c
ac:d=8524692
goto c
ab:d=8482294
goto c
af:bp= *_i32(a,uint32(ac))
bq= *_i32(a,uint32(bp)+16)
br= *_i32(a,uint32(bq)+4)
d=br+20
goto c
X:ab= *_i32(a,uint32(p))
bo=int32(*_u8(a,uint32(ab)+16))
ac=ab+8
ad=bo
goto Y
n:b6= *_i64(a,uint32(J))
*_i64(a,uint32(b)+64)=b6
goto f
o:ah=2
goto p
q:bz= *(*int32)(unsafe.Add(a,_consts[63]))
Fn11514(m,bz,2,8698491,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto d
r:Fn11511(m,3,9285142,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto d
i:ak=j+32
goto s
t:t=L
u=B
ap:am=4
bK= *_i32(a,uint32(u+am))
N= *_i32(a,uint32(u))
an=8
ao= *_i32(a,uint32(u+an))
*_i32(a,uint32(t+an))=ao
*_i32(a,uint32(t+am))=bK
*_i32(a,uint32(t))=N
if ao&65280!=0{goto aq
}
ar:ap=12
bM= *_i32(a,uint32(u+ap))
*_i32(a,uint32(t+ap))=bM
aq=16
ar=u+aq
if ar!=al{t=t+aq
u=ar
goto ap
}
goto g
aq:bL= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bL+1
goto ar
u:C=L
at=as
D=B
as:b8= *_i64(a,uint32(D)+8)
*_i64(a,uint32(C)+8)=b8
b9= *_i64(a,uint32(D))
*_i64(a,uint32(C))=b9
au=16
av=C+au
aw=D+au
ax=at-1
if ax!=0{C=av
at=ax
D=aw
goto as
}
ay=av
az=aw
goto v
j:aK=l+32
goto x
y:v=P
w=F
at:aM=4
bW= *_i32(a,uint32(w+aM))
Q= *_i32(a,uint32(w))
aN=8
aO= *_i32(a,uint32(w+aN))
*_i32(a,uint32(v+aN))=aO
*_i32(a,uint32(v+aM))=bW
*_i32(a,uint32(v))=Q
if aO&65280!=0{goto au
}
av:aP=12
bY= *_i32(a,uint32(w+aP))
*_i32(a,uint32(v+aP))=bY
aQ=16
aR=w+aQ
if aR!=aL{v=v+aQ
w=aR
goto at
}
goto h
au:bX= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=bX+1
goto av
z:G=P
aT=aS
H=F
aw:ci= *_i64(a,uint32(H)+8)
*_i64(a,uint32(G)+8)=ci
cj= *_i64(a,uint32(H))
*_i64(a,uint32(G))=cj
aU=16
aV=G+aU
aW=H+aU
aX=aT-1
if aX!=0{G=aV
aT=aX
H=aW
goto aw
}
aY=aV
aZ=aW
goto A
D:Fn14155(m,k,n,R,y,1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto d
C:Fn14155(m,k,n,R,y,2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto d
goto d
}
func Fn2939(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,T,b,A,B,C,D,E,F,G,H,i,l,I,J,n int32
var e,U,V,o,K,p,L,f,q,g,r,c,s,j,t,N int32
var u,d,v,h,w,k,x,O,y,W,X,P,Q,R,S int32
var Y,Z,aa,ab,ac,ad,ae,af int64
z=0
T=m.G0
b=T-320
m.G0=b
A= *_i32(a,uint32(l0)+28)
B= *_i32(a,uint32(l0)+24)
C= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0))
i=z
for{l= *_i32(a,uint32(l1+i))
I=8
*_i32(a,uint32(b+256+i))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(l,I)
J=i+4
if J!=64{i=J
continue
}
break
break
}
Y= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+56)=Y
Z= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+48)=Z
aa= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+40)=aa
ab= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+32)=ab
ac= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=ac
ad= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=ad
ae= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+8)=ae
af= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b))=af
n=0
for{e=b+n
U= *_i32(a,uint32(e))
V= *_i32(a,uint32(e+36))
o= *_i32(a,uint32(e+56))
K=4
p= *_i32(a,uint32(e+K))
*_i32(a,uint32(e- -64))=U+(V+(base.I32_rotl(o,int32(15))^base.I32_rotl(o,int32(13))^int32(uint32(o)>>10)))+(base.I32_rotl(p,int32(25))^base.I32_rotl(p,int32(14))^int32(uint32(p)>>3))
L=n+K
if L!=192{n=L
continue
}
break
break
}
q=F
r=G
s=D
t=z
u=A
v=H
w=B
x=C
y=E
f=q
g=r
c=s
j=t
N=u
d=v
h=w
k=x
O=y
for{W= *_i32(a,uint32(b+j))
X= *_i32(a,uint32(j)+uint32(_consts[64]))
P=W+(X+(N+(base.I32_rotl(c,int32(26))^base.I32_rotl(c,int32(21))^base.I32_rotl(c,int32(7)))+((k^h)&c^h)))
Q=P+(base.I32_rotl(d,int32(30))^base.I32_rotl(d,int32(19))^base.I32_rotl(d,int32(10))+(d&(g^f)^g&f))
R=P+O
S=j+4
if S!=256{q=g
r=d
s=R
t=S
u=h
v=Q
w=k
x=c
y=f
f=q
g=r
c=s
j=t
N=u
d=v
h=w
k=x
O=y
continue
}
break
break
}
*_i32(a,uint32(l0)+28)=h+A
*_i32(a,uint32(l0)+24)=B+k
*_i32(a,uint32(l0)+20)=c+C
*_i32(a,uint32(l0)+16)=R+D
*_i32(a,uint32(l0)+12)=f+E
*_i32(a,uint32(l0)+8)=g+F
*_i32(a,uint32(l0)+4)=d+G
*_i32(a,uint32(l0))=Q+H
base.MemoryFill(m,b+256,int32(0),int32(64))
m.G0=b+320
return
}
func Fn2945(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,b,j,z,n,f,A,B,k,o,C int32
var D,E,F,G,H,I,J,K,c,L,N,O,P,Q,R,S int64
var Z,aa,p,q,g,r,d,s,h,t,T,u,e,v,i,w int64
var l,x,U,y,ab,ac,V,W,X int64
Y=m.G0
b=Y-768
m.G0=b
D= *_i64(a,uint32(l0)+56)
E= *_i64(a,uint32(l0)+48)
F= *_i64(a,uint32(l0)+40)
G= *_i64(a,uint32(l0)+32)
H= *_i64(a,uint32(l0)+24)
I= *_i64(a,uint32(l0)+16)
J= *_i64(a,uint32(l0)+8)
K= *_i64(a,uint32(l0))
j= -128
for{c= *_i64(a,uint32(l1+j+128))
L=56
N=65280
O=40
P=16711680
Q=24
R=4278190080
S=8
*_i64(a,uint32(j+b+768))=c<<(uint(L)%64)|c&N<<(uint(O)%64)|(c&P<<(uint(Q)%64)|c&R<<(uint(S)%64))|(int64(uint64(c)>>(uint(S)%64))&R|int64(uint64(c)>>(uint(Q)%64))&P|(int64(uint64(c)>>(uint(O)%64))&N|int64(uint64(c)>>(uint(L)%64))))
z=j+8
if z!=0{j=z
continue
}
break
break
}
base.MemoryCopy(m,b,b+640,int32(128))
n=0
for{f=n+b
Z= *_i64(a,uint32(f))
aa= *_i64(a,uint32(f+72))
p= *_i64(a,uint32(f+112))
A=8
q= *_i64(a,uint32(f+A))
*_i64(a,uint32(f+128))=Z+(aa+(base.I64_rotl(p,int64(45))^base.I64_rotl(p,int64(3))^int64(uint64(p)>>6)))+(base.I64_rotl(q,int64(63))^base.I64_rotl(q,int64(56))^int64(uint64(q)>>7))
B=n+A
if B!=512{n=B
continue
}
break
break
}
r=J
o=0
s=G
t=I
u=D
v=K
w=E
x=F
y=H
g=r
k=o
d=s
h=t
T=u
e=v
i=w
l=x
U=y
for{ab= *_i64(a,uint32(k+b))
ac= *_i64(a,uint32(k)+uint32(_consts[65]))
V=ab+(ac+(T+(base.I64_rotl(d,int64(50))^base.I64_rotl(d,int64(46))^base.I64_rotl(d,int64(23)))+((l^i)&d^i)))
W=V+(base.I64_rotl(e,int64(36))^base.I64_rotl(e,int64(30))^base.I64_rotl(e,int64(25))+(e&(g^h)^g&h))
X=V+U
C=k+8
if C!=640{r=e
o=C
s=X
t=g
u=i
v=W
w=l
x=d
y=h
g=r
k=o
d=s
h=t
T=u
e=v
i=w
l=x
U=y
continue
}
break
break
}
*_i64(a,uint32(l0)+56)=i+D
*_i64(a,uint32(l0)+48)=E+l
*_i64(a,uint32(l0)+40)=d+F
*_i64(a,uint32(l0)+32)=X+G
*_i64(a,uint32(l0)+24)=h+H
*_i64(a,uint32(l0)+16)=g+I
*_i64(a,uint32(l0)+8)=e+J
*_i64(a,uint32(l0))=W+K
base.MemoryFill(m,b+640,int32(0),int32(128))
m.G0=b+768
return
}
func Fn3259(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,V,b,x,W,y,X,n,Y,Z,z,A,aa,B,C,D int32
var E,ab,c,F,ac,G,ad,H,ae,f,af,I,d,ag,ah,J int32
var ai,aj,ak,K,al,g,o,e,p,q,r,s,L,N,h,i int32
var j,am,an,ao,ap,k,O,P,Q,t,u,R,aq,v,S,T int32
var w,U,ar,as,at,au,av int32
l=0
V=m.G0
b=V-16
m.G0=b
*_i32(a,uint32(b)+12)=l
x=1
W= *_i32(a,uint32(l0)+28)
if W!=x{goto f
}
n=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==6{goto g
}
z=1
A=Fn11520(m,n,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A!=0{c=A
goto b
}
B=n
C=z
D=9
E=4
h:Fn11503(m,D,C,0,E,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:m.G0=b+16
return
b:F= *_i32(a,uint32(c)+16)
if F==0{goto i
}
G=Fn35802(m,0,c+20,base.I64_extend_i32_u(F),b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
H= *_i32(a,uint32(b)+12)
if 0<H{goto j
}
*_i32(a,uint32(b)+12)=0
f=Fn3266(m,b+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
I= *_i32(a,uint32(c)+16)
d=Fn11462(m,(I+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(d)+16)=I
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
Fn34895(m,f,G,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
J=d+20
ai=Fn34899(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai== -1{goto d
}
ak= *_i32(a,uint32(c)+16)
K=Fn33816(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if K== -1{goto d
}
o=J
p=K
r=ak
g=o
e=p
q=r
k:s=q-e
if s<=0{w=g
goto e
}
L=s&3
N=0
if uint32(e-q)<=4294967292{goto l
}
P=g
Q=N
m:t=P
u=c+20+(Q+e)
R=L
n:aq=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(aq)
v=1
S=t+v
T=R-v
if T!=0{t=S
u=u+v
R=T
goto n
}
w=S
e:U=Fn33816(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if U!= -1{o=w
p=U
r=e
g=o
e=p
q=r
goto k
}
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
as= *_i32(a,uint32(d)+16)
at=0
*_u8(a,uint32(J+as))=uint8(at)
Fn32794(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
o:Fn35801(m,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
f:y=1
Fn11502(m,y,y)
a=m.M
X=m.ExcPending
if X==0{B=l
C=l
D=x
E=0
goto h
}
a:return
g:Z= *_i32(a,uint32(n))
c=Z
goto b
i: *_i32(a,uint32(l1)+8)=6
ac= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(l1))=ac
goto c
j: *(*int32)(unsafe.Add(a,_consts[67]))=H
Fn3097(m,0,8451031)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto o
l:h=N
p:i=g+h
j=h+(c+e)
am=int32(*_u8(a,uint32(j+20)))
*_u8(a,uint32(i))=uint8(am)
an=int32(*_u8(a,uint32(j+21)))
*_u8(a,uint32(i+1))=uint8(an)
ao=int32(*_u8(a,uint32(j+22)))
*_u8(a,uint32(i+2))=uint8(ao)
ap=int32(*_u8(a,uint32(j+23)))
*_u8(a,uint32(i+3))=uint8(ap)
k=h+4
if s&2147483644!=k{h=k
goto p
}
O=g+k
if L==0{w=O
goto e
}
P=O
Q=k
goto m
}
func Fn3388(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,b,h,K,L,N,O,t,P,Q,R,k,l,S int32
var u,T,v,U,V,W,X,f,Y,Z,aa,ab,ac,w,n,x int32
var ad,e,ae,o,y,af,g,p,z,ag,d,q,c,A,ah,ai int32
var B,i,C,aj,D,E,r,j,F,s,ak,G,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az int64
_,_,_,_=Y,ao,ar,ax
H=m.G0
I=m.G4
if H-I<65536{goto i
}
J=m.G0
b=J-192
m.G0=b
h=0
*_i32(a,uint32(b)+188)=h
*_i32(a,uint32(b)+184)=h
base.MemoryFill(m,b+112,h,int32(72))
*_i32(a,uint32(b)+108)=h
Fn3096(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+28)
N=int32(*_u8(a,uint32(l0)+24))
O= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(b)+20)=O
*_i32(a,uint32(b)+16)=b+108
*_i32(a,uint32(b)+24)=b+188
*_i32(a,uint32(b)+28)=b+184
if N==8{goto j
}
t=0
k:P=Fn11539(m,L,t,8603560,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
R= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(R))
l=k-16
Fn3096(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u=k-8
T= *_i32(a,uint32(u))
if T==0{goto l
}
V=2
*_u16(a,uint32(b)+48)=uint16(V)
*_i32(a,uint32(b)+44)=26254004
W= *_i32(a,uint32(b)+188)
X= *_i32(a,uint32(b)+184)
f=k-12
Y=Fn3115(m,b+44,W,X,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[67]))=aa
ab= *_i32(a,uint32(f))
if 0<ab{goto m
}
w=int32(*_u16(a,uint32(b)+48))
n=base.I32_extend16_s(w)
x= *_i32(a,uint32(u))
if w&17!=0{e=0
goto c
}
if n&2!=0{goto n
}
ad= *_i32(a,uint32(b)+60)
e=ad
c:ae= *_i32(a,uint32(b)+52)
if n<0{goto o
}
o=n>>5
p:y=b+112
af=m.G0
g=af-144
m.G0=g
*_i32(a,uint32(g)+140)=0
if o== -1{goto q
}
d=o
r:if f!=0{goto s
}
q=g+140
t:c=g+4
A=0
*_u16(a,uint32(c)+4)=uint16(A)
*_i32(a,uint32(c))=26254004
if e==A{goto u
}
if d<d{goto d
}
if d< -1{goto d
}
if 0<=d{goto v
}
d:ai=1
*_u16(a,uint32(c)+4)=uint16(ai)
*_i64(a,uint32(c)+12)=0
e:if x==0{goto f
}
s=Fn15043(m,x,25862280,25838992,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if s==0{goto f
}
if y!=0{goto w
}
G=g+68
x:al= *_i32(a,uint32(s))
am= *_i32(a,uint32(al)+280)
m.T0[am].(func(*base.Module,int32,int32,int32,int32))(m,s,c,G,q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
y:ao=Fn35521(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m.G0=g+144
aq= *_i32(a,uint32(f))
if 0<aq{goto z
}
*_i32(a,uint32(l1)+8)=3
g:ax=Fn35521(m,b+44)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:m.G0=b+192
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:t=l0+16
goto k
l:v=0
Fn13876(m,v,8656183,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
m:Fn3104(m,l,9382739)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
n:e=b+50
goto c
o:o=ae
goto p
q:p=0
A:z=p+2
ag=int32(*_u16(a,uint32(e+p)))
if ag!=0{p=z
goto A
}
d=(z-2)>>1
goto r
s:q=f
goto t
u:ah=2
*_u16(a,uint32(c)+4)=uint16(ah)
goto e
v:if d== -1{goto B
}
j=d
C:if j<=1023{goto D
}
*_i32(a,uint32(c)+8)=j
F=65504
E: *_i32(a,uint32(c)+16)=e
*_u16(a,uint32(c)+4)=uint16(F)
*_i32(a,uint32(c)+12)=d
goto e
B:if d==0{r=e
goto h
}
B=d<<1
i=e
C=B
F:aj=int32(*_u16(a,uint32(i)))
if aj==0{r=i
goto h
}
D=2
E=C-D
if E!=0{i=i+D
C=E
goto F
}
r=e+B
h:j=(r-e)>>1
goto C
D:F=j<<5
goto E
f: *_i32(a,uint32(q))=16
goto y
w:G=y
goto x
z:az= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b))=az
ar=Fn13850(m,b+40,0,9096942,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+40)
Fn3104(m,l,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+40)
Fn11415(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
}
func Fn3659(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,ae,b,h,D,af,i,ag,ah,E,F,ai,j,G,k,aj int32
var H,ak,al,l,am,I,an,ao,ap,aq,ar,c,J,n,as,at int32
var f,au,av,e,o,K,L,d,N,aw,g,ax,ay,az,O,P int32
var Q,R,S,p,aA,T,U,V,W,X,q,r,s,t,aB int32
var u,aC,Y,aD,v,w,Z,x,y,aE,aF,aG,aH,aI,z,aa int64
var A,ab,ac,ad,B int64
_=au
C=0
u=0
ae=m.G0
b=ae-176
m.G0=b
*_i64(a,uint32(b)+24)=512
*_i64(a,uint32(b)+16)=u
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto h
}
i=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto i
}
E=1
F=Fn11520(m,i,E)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if F!=0{j=F
goto d
}
q=9
r=i
s=E
t=4
e:Fn11503(m,q,s,0,t,r)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:m.G0=b+176
return
h:D=1
Fn11502(m,D,3)
a=m.M
af=m.ExcPending
if af==0{q=D
r=C
s=C
t=0
goto e
}
a:return
d:G= *_i32(a,uint32(j)+16)
if h==1{w=u
goto c
}
k=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj==4{goto j
}
H=2
ak=Fn11526(m,k,b+24,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{W=k
X=H
goto f
}
k:if h!=3{w=u
goto c
}
l=l0+80
am=int32(*_u8(a,uint32(l0)+88))
if am==4{goto l
}
I=3
an=Fn11526(m,l,b+16,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{W=l
X=I
goto f
}
aD= *_i64(a,uint32(b)+16)
v=aD
m:if v&-1048577==0{w=v
goto c
}
Fn11511(m,3,9542575,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
i:ah= *_i32(a,uint32(i))
j=ah
goto d
f:q=9
r=W
s=X
t=0
goto e
c:if G==0{goto n
}
x=0
*(*int64)(unsafe.Add(a,_consts[69]))=x
*(*int32)(unsafe.Add(a,_consts[70]))=0
*(*int64)(unsafe.Add(a,_consts[71]))=x
y= *_i64(a,uint32(b)+24)
if y<=x{goto o
}
if 2147483648<=uint64(y){goto p
}
c=b+48
J=0
base.MemoryFill(m,c,J,int32(128))
n=j+20
*_i32(a,uint32(c)+64)=base.I32_wrap_i64(w)
*_i32(a,uint32(c))=n
*_i64(a,uint32(c)+32)=1
*_i32(a,uint32(c)+60)=J
*_i32(a,uint32(c)+28)=n
*_i32(a,uint32(c)+8)=n+G
*_i32(a,uint32(c)+88)=base.I32_wrap_i64(y)
*_i32(a,uint32(c)+84)=1
*_i32(a,uint32(c)+80)=b+32
aE= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(c)+92)=aE
aF= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(c)+100)=aF
aG= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(c)+108)=aG
aH= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(c)+116)=aH
as=Fn3639(m,b+48)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto q
}
V=3
r: *_i32(a,uint32(l1)+8)=V
goto b
j:aC= *_i64(a,uint32(k))
*_i64(a,uint32(b)+24)=aC
goto k
l:Y= *_i64(a,uint32(l))
*_i64(a,uint32(b)+16)=Y
v=Y
goto m
n:Z=0
*(*int64)(unsafe.Add(a,_consts[76]))=Z
*(*int32)(unsafe.Add(a,_consts[70]))=4
*(*int64)(unsafe.Add(a,_consts[77]))=Z
*(*int32)(unsafe.Add(a,_consts[78]))=0
*_i32(a,uint32(l1)+8)=2
goto b
o:Fn11511(m,2,9435437,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
p: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9099411,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
q:f=b+48
au=27982960
av= *_i32(a,uint32(f)+68)
*(*int32)(unsafe.Add(a,_consts[70]))=av
aI= *_i64(a,uint32(f)+32)
*(*int64)(unsafe.Add(a,_consts[69]))=aI
z=1
e= *_i32(a,uint32(f)+28)
o= *_i32(a,uint32(f)+4)
if uint32(o)<=uint32(e){B=z
goto g
}
K=o-e
L=K&3
if uint32(e-o)<=4294967292{goto s
}
R=e
ab=z
t:S=L
p=R
ac=ab
u:aA=int32(*_i8(a,uint32(p)))
ad=ac+base.I64_extend_i32_u(base.B2i32(-65<aA))
T=1
U=S-T
if U!=0{S=U
p=p+T
ac=ad
goto u
}
B=ad
g: *(*int64)(unsafe.Add(a,_consts[71]))=B
V=2
goto r
s:d=e
aa=z
N=K& -4
v:aw=int32(*_i8(a,uint32(d+3)))
g= -65
ax=int32(*_i8(a,uint32(d+2)))
ay=int32(*_i8(a,uint32(d+1)))
az=int32(*_i8(a,uint32(d)))
A=base.I64_extend_i32_u(base.B2i32(g<aw))+(base.I64_extend_i32_u(base.B2i32(g<ax))+(base.I64_extend_i32_u(base.B2i32(g<ay))+(aa+base.I64_extend_i32_u(base.B2i32(g<az)))))
O=4
P=d+O
Q=N-O
if Q!=0{d=P
aa=A
N=Q
goto v
}
if L==0{B=A
goto g
}
R=P
ab=A
goto t
}
func Fn4031(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,b,o,p,C,D,E,f,q,F,G,r,H,I,J int32
var g,h,K,L,s,N,t,u,O,v,P,Q,R,i,d,S int32
var T,w,U,j,k,V,x,W,X,y,Y,Z,z,aa,l,A int32
var ab,ac,ad,n,B int32
e= *_i32(a,uint32(l1))
if uint32(e)<uint32(l2){goto b
}
B=e
c: *_i32(a,uint32(l1))=B
return 0
b:c=e
d:b= *_i32(a,uint32(c))
if uint32(b)<=127{goto e
}
if uint32(b)<=2047{goto f
}
if uint32(b)<=65535{goto g
}
if uint32(b)<=1114111{goto h
}
*_i32(a,uint32(l1))=c
z= *_i32(a,uint32(l0)+16)
if z==0{goto i
}
aa= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+20)
A= *_i32(a,uint32(l0)+12)
if uint32(aa)<uint32(l+A){goto j
}
if l!=0{goto k
}
l:ac= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ac+ad
a:n=c+4
if uint32(n)<uint32(l2){c=n
goto d
}
B=n
goto c
e:o= *_i32(a,uint32(l0)+12)
p=o+1
C= *_i32(a,uint32(l0)+8)
if!(uint32(C)<uint32(p)){*_i32(a,uint32(l0)+12)=p
D= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(D+o))=uint8(b)
goto a
}
*_i32(a,uint32(l1))=c
return 15
f:E= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if!(uint32(E)<uint32(f+2)){q=1
*_i32(a,uint32(l0)+12)=f+q
F= *_i32(a,uint32(l0)+4)
G=int32(uint32(b)>>6)|192
*_u8(a,uint32(F+f))=uint8(G)
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=r+q
H= *_i32(a,uint32(l0)+4)
I=b&63|128
*_u8(a,uint32(r+H))=uint8(I)
goto a
}
*_i32(a,uint32(l1))=c
return 15
g:J= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
if!(uint32(J)<uint32(g+3)){h=1
*_i32(a,uint32(l0)+12)=g+h
K= *_i32(a,uint32(l0)+4)
L=int32(uint32(b)>>12)|224
*_u8(a,uint32(K+g))=uint8(L)
s= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=s+h
N= *_i32(a,uint32(l0)+4)
t=63
u=128
O=int32(uint32(b)>>6)&t|u
*_u8(a,uint32(s+N))=uint8(O)
v= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=v+h
P= *_i32(a,uint32(l0)+4)
Q=b&t|u
*_u8(a,uint32(v+P))=uint8(Q)
goto a
}
*_i32(a,uint32(l1))=c
return 15
h:R= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+12)
if!(uint32(R)<uint32(i+4)){d=1
*_i32(a,uint32(l0)+12)=i+d
S= *_i32(a,uint32(l0)+4)
T=int32(uint32(b)>>18)|240
*_u8(a,uint32(S+i))=uint8(T)
w= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=w+d
U= *_i32(a,uint32(l0)+4)
j=63
k=128
V=int32(uint32(b)>>12)&j|k
*_u8(a,uint32(w+U))=uint8(V)
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=x+d
W= *_i32(a,uint32(l0)+4)
X=int32(uint32(b)>>6)&j|k
*_u8(a,uint32(x+W))=uint8(X)
y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=y+d
Y= *_i32(a,uint32(l0)+4)
Z=b&j|k
*_u8(a,uint32(y+Y))=uint8(Z)
goto a
}
*_i32(a,uint32(l1))=c
return 15
i:return 1
j:return 15
k:ab= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ab+A,z,l)
goto l
}
func Fn4182(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,u,v,w,x,y,h,z,A,B,C,D,i,E int32
var F,G,j,H,I,c,J,K,L,N,O,P,Q,g,R,k int32
var S,T,l,U,n,o,V,W,p,X,Y,d,Z,aa,ab,q int32
var ac,ad,ae,b,af int32
var e,f int64
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
m.G0=t-32
u=int32(*_u8(a,uint32(l1)))
switch u{case 0:goto d
default:case 9,10,12,13,32:goto e
case 34:goto f
case 39:goto g
case 62:goto h
}
i: *_i32(a,uint32(l0))=3109
q= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(q)+44)
*_i32(a,uint32(q)+44)=ac|4
ad= *_i32(a,uint32(l0)+44)
Fn3912(m,ad,l1,27)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=l1
b:af=m.G0
m.G0=af+32
return b
c:base.Wasm_trap_unreachable()
for{}
d:N=int32(*_u8(a,uint32(l0)+128))
if N!=1{goto i
}
O= *_i32(a,uint32(l0)+44)
P= *_i32(a,uint32(l0)+80)
Fn3912(m,O,P,14)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
R= *_i32(a,uint32(g)+44)
k=R|4
*_i32(a,uint32(g)+44)=k
S=int32(*_u8(a,uint32(l0)+120))
if S&16!=0{goto j
}
Fn4163(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l= *_i32(a,uint32(l0)+32)
U= *_i32(a,uint32(l)+44)
n=l
o=U
k:if o&1!=0{goto l
}
p=n
m:X= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l0)+8)
d=m.T0[Y].(func(*base.Module,int32,int32,int32)int32)(m,l0,p,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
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
ab= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ab
b=l2
goto b
h: *_i32(a,uint32(l0))=3087
h= *_i32(a,uint32(l0)+32)
z= *_i32(a,uint32(h)+44)
*_i32(a,uint32(h)+44)=z|4
A= *_i32(a,uint32(l0)+44)
Fn3912(m,A,l1,24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l0)+120))
if C&16==0{goto o
}
p:i= *_i32(a,uint32(l0)+32)
E=int32(*_u8(a,uint32(i)+44))
if E&1!=0{goto q
}
j=i
r:H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+8)
c=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,l0,j,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto s
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
L= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=L
b=l1+1
goto b
g:x= *_i32(a,uint32(l0)+44)
Fn3912(m,x,l1,30)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0))=3115
b=l1+1
goto b
f:v= *_i32(a,uint32(l0)+44)
Fn3912(m,v,l1,30)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0))=3114
b=l1+1
goto b
e: *_i32(a,uint32(l0))=3113
b=l1+1
goto b
a:return 0
o:Fn4163(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto p
q:Fn4164(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+32)
j=G
goto r
s:K= *_i32(a,uint32(l0)+124)
if K==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
j:n=g
o=k
goto k
l:Fn4164(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+32)
p=W
goto m
n:aa= *_i32(a,uint32(l0)+124)
if aa==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn4526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ae,e,q,D,r,s,af,t,h,i,E,F,G,H,I,J int32
var u,ag,ah,K,L,v,j,N,O,w,P,f,Q,k,R,S int32
var T,x,U,V,ai,d,W,l,aj,ak,al,am,X,Y,y,z int32
var A,B,Z,g,c,C,n,an,b,ao,aa,ap,aq,ar,as,ab int32
var ac,at,au,ad,o,p,av int32
ae=m.G0
e=ae-16
m.G0=e
q= *_i32(a,uint32(l2)+8)
D=3
r=q<<(uint(D)%32)&24
s=int32(uint32(r)>>(uint(D)%32))+l1
if uint32(s)<165191048{goto d
}
*_i64(a,uint32(e)+4)=223338299418
*_i32(a,uint32(e))=s
Fn13872(m,1,9513995,e)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:af=base.I32_div_u_s(s*26+52,int32(19))
t=af+2
h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
if uint32(h-i)<uint32(t){goto e
}
v=i
j=h
f:N=int32(uint32(q)>>8)
O=q&252
if l1!=0{goto g
}
g=v
c=N
C=O
n=r
h:if l3==0{goto c
}
if n==0{goto c
}
if 73<=uint32(C){goto i
}
b=g
j:if n==8{goto k
}
ar=61
*_u8(a,uint32(b)+3)=uint8(ar)
as=int32(*_u8(a,uint32(c<<2&60)+uint32(_consts[79])))
*_u8(a,uint32(b)+2)=uint8(as)
ab=4
ac=63
at=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(ab)%32))&ac)+uint32(_consts[79])))
*_u8(a,uint32(b)+1)=uint8(at)
au=int32(*_u8(a,uint32(int32(uint32(c)>>10)&ac)+uint32(_consts[79])))
*_u8(a,uint32(b))=uint8(au)
o=b+ab
p=j
a: *_i32(a,uint32(l2)+4)=p
*_i32(a,uint32(l2))=o
m.G0=e+16
return
e:E= *_i32(a,uint32(l2)+24)
F=1
G=h-E-20
H=int32(uint32(G)>>(uint(F)%32))
if uint32(t)<uint32(H){goto l
}
I=t
m:J=I+G
u=Fn11479(m,E,F,J,21)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if u==0{o=i
p=h
goto a
}
ah= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
K=20
L=u+K
v=L+(i-ah)-K
j=L+J
goto f
l:I=H
goto m
b:return
g:w=l0
P=l1
f=v
Q=N
k=O
R=r
n:S=int32(*_u8(a,uint32(w)))
T=8
x=Q<<(uint(T)%32)
U=S|x
V=R+T
if V==24{goto o
}
y=f
z=U
A=k
B=V
p:Z=P-1
if Z!=0{w=w+4
P=Z
f=y
Q=z
k=A
R=B
goto n
}
g=y
c=z
C=A
n=B
goto h
o:if 73<=uint32(k){goto q
}
d=f
W=k
r:l=63
aj=int32(*_u8(a,uint32(S&l)+uint32(_consts[79])))
*_u8(a,uint32(d)+3)=uint8(aj)
ak=int32(*_u8(a,uint32(int32(uint32(U)>>6)&l)+uint32(_consts[79])))
*_u8(a,uint32(d)+2)=uint8(ak)
al=int32(*_u8(a,uint32(int32(uint32(x)>>12)&l)+uint32(_consts[79])))
*_u8(a,uint32(d)+1)=uint8(al)
am=int32(*_u8(a,uint32(int32(uint32(x)>>18)&l)+uint32(_consts[79])))
*_u8(a,uint32(d))=uint8(am)
X=4
Y=0
y=d+X
z=Y
A=W+X
B=Y
goto p
q:ai=2573
*_u16(a,uint32(f))=uint16(ai)
d=f+2
W=0
goto r
c:ad=3
*_i32(a,uint32(l2)+8)=int32(uint32(n)>>(uint(ad)%32))&ad|C&-4|c<<8
o=g
p=j
goto a
i:an=2573
*_u16(a,uint32(g))=uint16(an)
b=g+2
goto j
k:ao=15677
*_u16(a,uint32(b)+2)=uint16(ao)
aa=4
ap=int32(*_u8(a,uint32(c<<(uint(aa)%32)&48)+uint32(_consts[79])))
*_u8(a,uint32(b)+1)=uint8(ap)
aq=int32(*_u8(a,uint32(int32(uint32(c)>>2)&63)+uint32(_consts[79])))
*_u8(a,uint32(b))=uint8(aq)
o=b+aa
p=j
goto a
}
func Fn5208(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,q,R,i,b,S,r,s,T,j,t,u,U,k,v int32
var V,W,w,x,X,y,Y,g,Z,l,aa,ab,z,ac,ad,A int32
var n,B,ae,af,ag,ah,ai,aj,o,C,ak,p,D,E,F,al int32
var G,H,am,I,an,e,h,ao,J,ap,K,aq,f,ar,as,L int32
var at,c,au,av,N,aw,ax,ay,az,aA,aB,O,d int32
P=int32(*_u8(a,uint32(l0)))
if P!=2{goto i
}
ah=int32(*_u8(a,uint32(l0)+4))
if ah&128==0{goto c
}
ai= *(*int32)(unsafe.Add(a,_consts[80]))
aj=int32(*_u8(a,uint32(ai)+296))
if aj!=0{goto c
}
o= *(*int32)(unsafe.Add(a,_consts[81]))
if o==0{goto d
}
C= *_i32(a,uint32(o)+4)
if C<=0{goto d
}
ak= *_i32(a,uint32(o))
p=ak
D=C
j:E= *_i32(a,uint32(p))
F= *_i32(a,uint32(E)+12)
if uint32(l0)<uint32(F){goto e
}
al= *_i32(a,uint32(E)+4)
if uint32(F+al)<=uint32(l0){goto e
}
H=1
k:if H==0{goto c
}
Fn5226(m,l0,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return l0
b:return d
i:Q=int32(*_u8(a,uint32(l0)+7))
if Q&2==0{goto l
}
q=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if q==0{goto m
}
R= *_i32(a,uint32(q))
i=R
n:if i!=0{d=i
goto b
}
b=Fn5221(m,l0,92)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
r= *_i32(a,uint32(b)+12)
if r==0{goto f
}
s=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(r),int64(61)))
a=m.M
if s==0{goto o
}
T= *_i32(a,uint32(s))
j=T
p:if j!=0{goto q
}
r:t= *_i32(a,uint32(b)+16)
if t==0{goto g
}
u=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(t),int64(61)))
a=m.M
if u==0{goto s
}
U= *_i32(a,uint32(u))
k=U
t:if k==0{goto g
}
*_i32(a,uint32(b)+16)=k
g:v= *_i32(a,uint32(b)+12)
if v==0{goto f
}
if v!=l1{d=b
goto b
}
V=int32(*_u8(a,uint32(b)+6))
if V&16!=0{d=b
goto b
}
f:W=int32(*_u8(a,uint32(b)+5))
if W&4!=0{goto u
}
af=Fn13884(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+36)=af
return b
l:return l0
m:i=0
goto n
a:return 0
o:j=0
goto p
q: *_i32(a,uint32(b)+12)=j
goto r
s:k=0
goto t
u:w= *(*int32)(unsafe.Add(a,_consts[82]))
x= *(*int32)(unsafe.Add(a,_consts[83]))
if uint32(w)<uint32(x){goto v
}
y=x+4096
*(*int32)(unsafe.Add(a,_consts[83]))=y
Y= *(*int32)(unsafe.Add(a,_consts[84]))
g=Fn11413(m,(Y+y)<<2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[85]))
if l!=0{goto w
}
x: *(*int32)(unsafe.Add(a,_consts[85]))=g
ac= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[62]))=g+ac<<2-1
ad= *(*int32)(unsafe.Add(a,_consts[82]))
A=g
n=ad
y:B=A+n&4095<<2
*_i32(a,uint32(B))=0
*(*int32)(unsafe.Add(a,_consts[82]))=n+1
ae= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(b)+36)=B-ae
return b
v:X= *(*int32)(unsafe.Add(a,_consts[85]))
A=X
n=w
goto y
w:aa= *(*int32)(unsafe.Add(a,_consts[83]))
ab= *(*int32)(unsafe.Add(a,_consts[86]))
z=(aa+ab)<<2-16384
if z!=0{goto z
}
A:Fn38023(m,l)
a=m.M
goto x
z:base.MemoryCopy(m,g+16384,l,z)
goto A
c:I=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if I==0{goto B
}
an= *_i32(a,uint32(I))
e=an
C:if e!=0{goto D
}
c=Fn5221(m,l0,156)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn5212(m,c,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
N= *_i32(a,uint32(l1)+16)
if N&128==0{d=c
goto b
}
aw= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aw|128
if N&8!=0{goto E
}
O=0
*_i32(a,uint32(c)+72)=O
*_i32(a,uint32(c)+36)=O
d=c
goto b
d:H=0
goto k
e:G=D-1
if G!=0{p=p+4
D=G
goto j
}
goto d
B:e=0
goto C
D:h= *_i32(a,uint32(l0)+84)
if h==0{goto h
}
ao= *_i32(a,uint32(h))
J=ao-1
*_i32(a,uint32(h))=J
if J!=0{goto h
}
Fn11415(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:K=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(e+8),int64(61)))
a=m.M
if K==0{goto F
}
aq= *_i32(a,uint32(K))
f=aq
G:if f==0{d=e
goto b
}
ar=int32(*_u8(a,uint32(f)+4))
if ar&64!=0{d=e
goto b
}
as= *_i32(a,uint32(f))
L=as-1
*_i32(a,uint32(f))=L
if L!=0{d=e
goto b
}
Fn11415(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return e
F:f=0
goto G
E:ax=Fn13884(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(c)+36)=ax
az= *_i32(a,uint32(c)+76)
if az==0{d=c
goto b
}
aA=Fn13884(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(c)+72)=aA
return c
}
func Fn6301(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,N,c,l,v,O,P,w,n,Q,R,S,T,U,b,V int32
var W,X,Y,Z,aa,x,ab,d,h,ac,y,ad,z,ae,af,ag int32
var o,A,ah,ai,aj,ak,B,C,al,am,i,an,D,E,p,e int32
var q,g,F,r,G,H,j,k,I,J,ao,ap,s,aq,ar,f int32
var as,at,K,au,t,av,L,aw int32
_,_=W,al
u=0
N=m.G0
c=N-16
m.G0=c
*_i32(a,uint32(c)+4)=u
l= *_i32(a,uint32(l0)+28)
if l==u{goto g
}
P=int32(*_u8(a,uint32(l0)+27))
if P&8==0{goto h
}
w=10
i:n=0
Fn11503(m,w,l,n,n,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=c+16
return
h:R=Fn6350(m,l0+48,l,c+4,c+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<0{goto d
}
T=int32(*_u8(a,uint32(l0)+24))
if T==8{goto j
}
k:V= *(*int32)(unsafe.Add(a,_consts[87]))
W=Fn11970(m,V,8421528,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:x= *_i32(a,uint32(c)+4)
if x!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
g:v=1
Fn11502(m,v,-1)
a=m.M
O=m.ExcPending
if O==0{w=v
goto i
}
a:return
n:d= *_i32(a,uint32(c)+8)
h= *_i32(a,uint32(c)+4)
ac=int32(*_u8(a,uint32(b)+148))
if ac&2!=0{goto o
}
ah=Fn6489(m,b,h,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=ah{goto e
}
Fn11415(m,h)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:Y=Fn6590(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if 0<=Y{goto n
}
Fn6055(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
j:U= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(U-8))
if b!=0{goto p
}
goto k
l:Fn11415(m,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto m
e:Fn11415(m,h)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B=int32(*_u16(a,uint32(b)+148))
if B==0{goto q
}
if B&2!=0{goto f
}
i=Fn6501(m,b,c+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if i!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=2
goto b
o:y= *_i32(a,uint32(b)+164)
if y!=0{goto t
}
u:Fn13748(m,b+164,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+164)
ag= *_i32(a,uint32(b)+168)
o=ag
A=af
v:if d!=0{goto w
}
x: *_i32(a,uint32(b)+168)=d+o
goto e
t:ad= *_i32(a,uint32(b)+172)
z= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(ad-z){o=z
A=y
goto v
}
goto u
w:base.MemoryCopy(m,o+A,h,d)
goto x
q:C=0
al=Fn6600(m,l0,l1,b,C,C)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:s=Fn6595(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(s)+8)=0
*_i32(a,uint32(s))=4582
ar=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(s)+4)=uint8(ar)
f= *_i32(a,uint32(l0)+16)
as=int32(*_u8(a,uint32(l0)+24))
if as!=10{goto y
}
t= *_i32(a,uint32(f)+8)
av= *_i32(a,uint32(f)+12)
L= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=L
*_i32(a,uint32(l1)+4)=av
*_i32(a,uint32(l1))=t
if L&65280==0{goto b
}
aw= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aw+1
goto b
r:D=9314852
E=int32(*_u8(a,uint32(i)))
if E==0{goto z
}
p=i+1
e=D
q=6
g=E
A:F=int32(*_u8(a,uint32(e)))
if g!=F{j=e
k=g
goto c
}
if F==0{j=e
k=g
goto c
}
if q==0{j=e
k=g
goto c
}
r=1
G=e+r
H=int32(*_u8(a,uint32(p)))
if H!=0{p=p+r
e=G
q=q-r
g=H
goto A
}
j=G
k=0
c:I=j
J=k
B:ao=int32(*_u8(a,uint32(I)))
Fn11415(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if J-ao==0{goto f
}
goto s
z:I=D
J=0
goto B
y:at= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=K
*_i32(a,uint32(l1)+4)=at
*_i32(a,uint32(l1))=f
if K&65280==0{goto b
}
au= *_i32(a,uint32(f))
*_i32(a,uint32(f))=au+1
goto b
}
func Fn6430(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,bh,ar,as,d,bi,bj,b,at,bk,bl,e,bm,au,av,P int32
var Q,aw,bn,ax,bo,ay,R,az,S,bp,bq,T,f,aA,br,aB int32
var bs,bt,bu,aC,U,aD,V,i,j,W,bv,bw,aE,aF,aG,z int32
var A,bx,by,bz,aH,X,aI,Y,k,l,Z,bA,bB,aJ,aK,aL int32
var B,C,bC,bD,bE,aM,bF,n,bG,bH,bI,bJ,aN,bK,g,o int32
var aO,aa,aP,ab,p,q,ac,bL,bM,aQ,aR,aS,D,E,bN,bO int32
var bP,aT,ad,aU,ae,r,s,af,bQ,bR,aV,aW,aX,F,G,bS int32
var bT,bU,aY,ag,aZ,ah,t,u,ai,bV,bW,a0,a1,a2,H,I int32
var bX,bY,bZ,a3,aj,a4,ak,v,w,al,b0,b1,a5,a6,a7,J int32
var K,b2,b3,b4,a8,am,a9,an,x,y,ao,b5,b6,ba,bb,bc int32
var L,N,b7,b8,b9,bd,ap,ca,cb,cc,cd,be,ce,O,h,bf int32
var cf,bg,cg,c int32
aq= *_i32(a,uint32(l0)+20)
if aq!=0{goto v
}
w:ap=0
ca= *_i32(a,uint32(l1)+36)
if ca==ap{c=ap
goto b
}
cb= *_i32(a,uint32(l1))
if cb!=0{goto k
}
cc= *_i32(a,uint32(l1)+4)
if cc!=0{goto k
}
cd= *_i32(a,uint32(l1)+8)
if cd==0{c=ap
goto b
}
k:be=0
Fn10898(m,be,2,9275000,be)
a=m.M
ce=m.ExcPending
if ce!=0{goto c
}
O= -1
h= *_i32(a,uint32(l1)+36)
if h==0{c=O
goto b
}
bf= *_i32(a,uint32(h)+4)
if bf&64!=0{c=O
goto b
}
cf= *_i32(a,uint32(h))
bg=cf-1
*_i32(a,uint32(h))=bg
if bg!=0{c=O
goto b
}
if bf&128!=0{goto x
}
Fn11415(m,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto c
}
c=O
b:return c
v:bh= *_i32(a,uint32(l0)+16)
ar=0
as=aq
d=bh
y:bi=int32(*_u8(a,uint32(l0)+8))
if bi&4!=0{goto z
}
bj= *_i32(a,uint32(d)+24)
b=bj
at=d+32
A:bk=int32(*_u8(a,uint32(d)+8))
switch bk{case 0:goto a
default:e=d
case 10:goto B
}
C:if b!=0{goto D
}
bK=int32(*_u8(a,uint32(e)+8))
if bK!=6{goto a
}
g= *_i32(a,uint32(e))
o=g+20
aO=8999186
aa=0
aP=int32(*_u8(a,uint32(o)))
if aP==aa{D=aO
E=aa
goto d
}
ab=g+21
p=aO
q=aP
E:ac=int32(*_u8(a,uint32(p)))
if ac==0{goto F
}
if q==ac{goto l
}
bL=Fn37838(m,q)
a=m.M
bM=Fn37838(m,ac)
a=m.M
if bL==bM{goto l
}
D=p
E=q
d:bN=Fn37838(m,E)
a=m.M
bO=int32(*_u8(a,uint32(D)))
bP=Fn37838(m,bO)
a=m.M
if bN-bP==0{goto G
}
aT=8460911
ad=0
aU=int32(*_u8(a,uint32(o)))
if aU==ad{F=aT
G=ad
goto e
}
ae=g+21
r=aT
s=aU
H:af=int32(*_u8(a,uint32(r)))
if af==0{goto I
}
if s==af{goto m
}
bQ=Fn37838(m,s)
a=m.M
bR=Fn37838(m,af)
a=m.M
if bQ==bR{goto m
}
F=r
G=s
e:bS=Fn37838(m,G)
a=m.M
bT=int32(*_u8(a,uint32(F)))
bU=Fn37838(m,bT)
a=m.M
if bS-bU==0{goto J
}
aY=8829568
ag=0
aZ=int32(*_u8(a,uint32(o)))
if aZ==ag{H=aY
I=ag
goto f
}
ah=g+21
t=aY
u=aZ
K:ai=int32(*_u8(a,uint32(t)))
if ai==0{goto L
}
if u==ai{goto n
}
bV=Fn37838(m,u)
a=m.M
bW=Fn37838(m,ai)
a=m.M
if bV==bW{goto n
}
H=t
I=u
f:bX=Fn37838(m,I)
a=m.M
bY=int32(*_u8(a,uint32(H)))
bZ=Fn37838(m,bY)
a=m.M
if bX-bZ==0{goto M
}
a3=9106967
aj=0
a4=int32(*_u8(a,uint32(o)))
if a4==aj{J=a3
K=aj
goto g
}
ak=g+21
v=a3
w=a4
N:al=int32(*_u8(a,uint32(v)))
if al==0{goto O
}
if w==al{goto o
}
b0=Fn37838(m,w)
a=m.M
b1=Fn37838(m,al)
a=m.M
if b0==b1{goto o
}
J=v
K=w
g:b2=Fn37838(m,K)
a=m.M
b3=int32(*_u8(a,uint32(J)))
b4=Fn37838(m,b3)
a=m.M
if b2-b4==0{goto P
}
a8=9106935
am=0
a9=int32(*_u8(a,uint32(o)))
if a9==am{L=a8
N=am
goto h
}
an=g+21
x=a8
y=a9
Q:ao=int32(*_u8(a,uint32(x)))
if ao==0{goto R
}
if y==ao{goto p
}
b5=Fn37838(m,y)
a=m.M
b6=Fn37838(m,ao)
a=m.M
if b5==b6{goto p
}
L=x
N=y
h:b7=Fn37838(m,N)
a=m.M
b8=int32(*_u8(a,uint32(L)))
b9=Fn37838(m,b8)
a=m.M
if b7-b9!=0{goto a
}
*_i32(a,uint32(l1)+28)=2
a:bd=as-1
if bd!=0{ar=b
as=bd
d=at
goto y
}
goto w
z:b=ar
at=d+16
goto A
B:bl= *_i32(a,uint32(d))
e=bl+8
goto C
D:bm= *_i32(a,uint32(b)+16)
if bm!=5{goto q
}
au=b+20
av=9187542
if au==av{goto S
}
P=au
Q=av
aw=5
T:bn=int32(*_u8(a,uint32(P)))
ax=int32(*_u8(a,uint32(bn)+uint32(_consts[88])))
bo=int32(*_u8(a,uint32(Q)))
ay=int32(*_u8(a,uint32(bo)+uint32(_consts[88])))
if ax==ay{goto U
}
S=ax-ay
r:if S!=0{goto q
}
bp=Fn6431(m,e,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto c
}
if bp!= -1{goto a
}
T= -1
f= *_i32(a,uint32(l1)+36)
if f==0{c=T
goto b
}
aA= *_i32(a,uint32(f)+4)
if aA&64!=0{c=T
goto b
}
br= *_i32(a,uint32(f))
aB=br-1
*_i32(a,uint32(f))=aB
if aB!=0{c=T
goto b
}
if aA&128!=0{goto V
}
Fn11415(m,f)
a=m.M
bs=m.ExcPending
if bs!=0{goto c
}
return-1
q:bt= *_i32(a,uint32(l1)+32)
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+16)
switch bu-5{case 0:goto W
default:goto a
case 4:goto X
}
S:S=0
goto r
Y:S=0
goto r
U:R=1
az=aw-R
if az!=0{P=P+R
Q=Q+R
aw=az
goto T
}
goto Y
c:return 0
V:Fn38023(m,f)
a=m.M
return-1
s: *_i32(a,uint32(l1)+32)=aM
bF=int32(*_u8(a,uint32(e)+8))
if bF==6{goto Z
}
bI=Fn13655(m,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto c
}
aN=bI
aa: *_i32(a,uint32(l1)+36)=aN
goto a
X:aH=8460920
X=0
aI=int32(*_u8(a,uint32(b+20)))
if aI==X{B=aH
C=X
goto i
}
Y=b+21
k=aH
l=aI
ab:Z=int32(*_u8(a,uint32(k)))
if Z==0{goto ac
}
if l==Z{goto t
}
bA=Fn37838(m,l)
a=m.M
bB=Fn37838(m,Z)
a=m.M
if bA==bB{goto t
}
B=k
C=l
i:bC=Fn37838(m,C)
a=m.M
bD=int32(*_u8(a,uint32(B)))
bE=Fn37838(m,bD)
a=m.M
if bC-bE!=0{goto a
}
aM=2
goto s
W:aC=8912636
U=0
aD=int32(*_u8(a,uint32(b+20)))
if aD==U{z=aC
A=U
goto j
}
V=b+21
i=aC
j=aD
ad:W=int32(*_u8(a,uint32(i)))
if W==0{goto ae
}
if j==W{goto u
}
bv=Fn37838(m,j)
a=m.M
bw=Fn37838(m,W)
a=m.M
if bv==bw{goto u
}
z=i
A=j
j:bx=Fn37838(m,A)
a=m.M
by=int32(*_u8(a,uint32(z)))
bz=Fn37838(m,by)
a=m.M
if bx-bz!=0{goto a
}
aM=1
goto s
af:z=aF
A=U
goto j
ae:z=i
A=j
goto j
u:aE=1
aF=i+aE
aG=int32(*_u8(a,uint32(V)))
if aG!=0{V=V+aE
i=aF
j=aG
goto ad
}
goto af
ag:B=aK
C=X
goto i
ac:B=k
C=l
goto i
t:aJ=1
aK=k+aJ
aL=int32(*_u8(a,uint32(Y)))
if aL!=0{Y=Y+aJ
k=aK
l=aL
goto ab
}
goto ag
Z:n= *_i32(a,uint32(e))
bG=int32(*_u8(a,uint32(n)+4))
if bG&64!=0{aN=n
goto aa
}
bH= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bH+1
*_i32(a,uint32(l1)+36)=n
goto a
ah:D=aR
E=aa
goto d
F:D=p
E=q
goto d
l:aQ=1
aR=p+aQ
aS=int32(*_u8(a,uint32(ab)))
if aS!=0{ab=ab+aQ
p=aR
q=aS
goto E
}
goto ah
G: *_i32(a,uint32(l1))=1
goto a
ai:F=aW
G=ad
goto e
I:F=r
G=s
goto e
m:aV=1
aW=r+aV
aX=int32(*_u8(a,uint32(ae)))
if aX!=0{ae=ae+aV
r=aW
s=aX
goto H
}
goto ai
J: *_i32(a,uint32(l1)+4)=1
goto a
aj:H=a1
I=ag
goto f
L:H=t
I=u
goto f
n:a0=1
a1=t+a0
a2=int32(*_u8(a,uint32(ah)))
if a2!=0{ah=ah+a0
t=a1
u=a2
goto K
}
goto aj
M: *_i32(a,uint32(l1)+8)=1
goto a
ak:J=a6
K=aj
goto g
O:J=v
K=w
goto g
o:a5=1
a6=v+a5
a7=int32(*_u8(a,uint32(ak)))
if a7!=0{ak=ak+a5
v=a6
w=a7
goto N
}
goto ak
P: *_i32(a,uint32(l1)+28)=1
goto a
al:L=bb
N=am
goto h
R:L=x
N=y
goto h
p:ba=1
bb=x+ba
bc=int32(*_u8(a,uint32(an)))
if bc!=0{an=an+ba
x=bb
y=bc
goto Q
}
goto al
x:Fn38023(m,h)
a=m.M
return-1
}
func Fn6885(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,u,b,i,c,v,w,j,x,y,z,A,B,C,D,E int32
var k,F,l,G,H,I,n,J,K,o,L,p,N,O,f,P int32
var Q,R,S,T,q,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var r,d,av,g,s,aw,h,ax,t int64
_,_,_=y,Z,ah
e=0
u=m.G0
b=u-80
m.G0=b
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+68)=e
*_i64(a,uint32(b)+48)=0
c=i-83320
v= *_i32(a,uint32(c))
w=int32(*_u16(a,uint32(v)+148))
j=base.B2i32(w!=1)
*_u16(a,uint32(i-83304))=uint16(j)
if j==e{goto e
}
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+48
*_i32(a,uint32(b)+12)=b+68
*_i32(a,uint32(b)+8)=b+72
*_i32(a,uint32(b)+4)=b+60
*_i32(a,uint32(b))=b- -64
B=Fn11538(m,A,8805151,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto f
}
D= *_i32(a,uint32(b)+64)
r=Fn6612(m,D,b+47)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(b)+32)=r
k=1
F=int32(*_u8(a,uint32(b)+47))
if F==k{goto g
}
l= *_i32(a,uint32(c))
G=int32(*_u8(a,uint32(l)+180))
if G&2!=0{goto h
}
n=k
i:d=r
j:J=int32(*_u8(a,uint32(l1)+8))
if J==7{goto k
}
s=d
l:f=0
P= *_i32(a,uint32(b)+72)
Q= *_i32(a,uint32(b)+68)
aw= *_i64(a,uint32(b)+48)
R=Fn6364(m,b+76,f,f,f,s,P,Q,aw)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+60)
q=Fn6884(m,c,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if q<0{goto m
}
V= *_i32(a,uint32(b)+76)
W=Fn6974(m,c,q,V,R)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<0{goto n
}
ad=Fn7005(m,l1,c,0,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!= -1{goto o
}
p:ag= *(*int32)(unsafe.Add(a,_consts[89]))
ah=Fn11970(m,ag,8968460,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+76)
Fn11415(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+80
return
e:x= *(*int32)(unsafe.Add(a,_consts[89]))
y=Fn11970(m,x,8972566,0)
a=m.M
z=m.ExcPending
if z==0{*_i32(a,uint32(l1)+8)=2
goto b
}
a:return
f: *_i32(a,uint32(l1)+8)=2
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:H=Fn6516(m,l,b+72,b+68)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=base.B2i32(H==0)
goto i
q:if n==0{goto r
}
t=h
s:at= *_i32(a,uint32(b)+64)
Fn6611(m,at,t)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
k:K=int32(*_u8(a,uint32(l1)+9))
if K==0{g=d
goto c
}
o= *_i32(a,uint32(l1))
L= *_i32(a,uint32(o))
p=L-1
*_i32(a,uint32(o))=p
if p!=0{g=d
goto c
}
N= *_i32(a,uint32(l1))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
av= *_i64(a,uint32(b)+32)
g=av
c: *_i32(a,uint32(l1)+8)=1
s=g
goto l
m: *_i32(a,uint32(l1)+8)=2
goto b
n:Y= *(*int32)(unsafe.Add(a,_consts[89]))
Z=Fn11970(m,Y,8968433,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+76)
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
t:al= *_i32(a,uint32(b)+76)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h= *_i64(a,uint32(b)+32)
an= *_i32(a,uint32(c))
ao= *_i32(a,uint32(an)+180)
if ao&1==0{goto d
}
if h==0{goto d
}
ap= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(ap)+24)
if aq==0{d=h
goto j
}
d:goto q
o:af=int32(*_u8(a,uint32(l1)+8))
if af==7{goto t
}
goto p
r:ar= *_i32(a,uint32(b)+72)
Fn11415(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ax= *_i64(a,uint32(b)+32)
t=ax
goto s
}
func Fn6919(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,C,b,d,D,n,E,g,F,o,G,H,h,I,p,J int32
var K,i,q,L,N,O,j,k,r,s,t,u,P,v,Q,e int32
var l,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,w,ae int32
var af,ag,ah,c,ai,aj,ak,x,al,y,am,z,an int32
var ao,ap,A,aq,B,ar,as,at,au,av int64
_=ac
f=0
C=m.G0
b=C-48
m.G0=b
d= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
D= *_i32(a,uint32(l0)+28)
if D!=4{goto g
}
g=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto h
}
o=2
G=Fn11526(m,g,b+40,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{j=g
k=o
goto c
}
i:h=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto j
}
p=3
J=Fn11526(m,h,b+32,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{j=h
k=p
goto c
}
k:i=l0+96
q=4
L=int32(*_u8(a,uint32(l0)+104))
if L==q{goto l
}
N=Fn11526(m,i,b+24,4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto m
}
j=i
k=q
c:r=j
s=k
t=9
n:u=0
Fn11503(m,t,s,u,u,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=b+48
return
d:ar= *_i64(a,uint32(b)+40)
if ar<0{goto e
}
as= *_i64(a,uint32(b)+32)
if as<0{goto e
}
if 0<=B{goto o
}
e:v=0
Fn10898(m,v,2,8876873,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:aq= *_i64(a,uint32(b)+24)
B=aq
goto d
g:n=4
Fn11502(m,n,n)
a=m.M
E=m.ExcPending
if E==0{r=f
s=f
t=1
goto n
}
a:return
h:ao= *_i64(a,uint32(g))
*_i64(a,uint32(b)+40)=ao
goto i
j:ap= *_i64(a,uint32(h))
*_i64(a,uint32(b)+32)=ap
goto k
l:A= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=A
B=A
goto d
o:e=d-83320
l=Fn6884(m,e,l0+48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l<0{goto p
}
Fn6483(m,b+8,3,9285051,7)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
at= *_i64(a,uint32(b)+40)
Fn6521(m,b+8,at)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
au= *_i64(a,uint32(b)+32)
Fn6521(m,b+8,au)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
av= *_i64(a,uint32(b)+24)
Fn6521(m,b+8,av)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=0
*_u16(a,uint32(d-83304))=uint16(W)
X= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(b)+12)
Z=Fn6956(m,e,l,X,Y,42)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{goto q
}
af= *_i32(a,uint32(e))
ag=int32(*_u16(a,uint32(af)+148))
if ag!=1{goto r
}
c=Fn11436(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_u16(a,uint32(c)+4)=uint16(l)
*_i32(a,uint32(c))=4992
aj= *_i32(a,uint32(e))
ak=int32(*_u8(a,uint32(aj)+200))
*_u8(a,uint32(c)+16)=uint8(ak)
x=d-17756
al= *_i32(a,uint32(x))
if al==0{goto s
}
y=d-17752
am= *_i32(a,uint32(y))
*_i32(a,uint32(am)+12)=c
*_i32(a,uint32(y))=c
f:z= *_i32(a,uint32(b)+8)
if z==0{goto b
}
Fn11415(m,z)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
p: *_i32(a,uint32(l1)+8)=2
goto b
q:ab= *(*int32)(unsafe.Add(a,_consts[89]))
ac=Fn11970(m,ab,8968569,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
w= *_i32(a,uint32(b)+8)
if w!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
goto b
t:Fn11415(m,w)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto u
r:Fn7000(m,l0,l1,e,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto f
s: *_i32(a,uint32(x))=c
*_i32(a,uint32(d-17752))=c
goto f
}
func Fn7096(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,d,r,s,G,H,t,I,u,b,J,v,w,l,K int32
var e,L,N,n,O,P,Q,R,f,o,S,x,g,T,U,y int32
var p,V,h,W,X,i,Y,Z,aa,ab,c,q,ac,z,j,A int32
var ad,ae,B,C,af,k,ag,ah,D int32
_,_=Q,aa
E= *_i32(a,uint32(l0)+28)
if E!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(d-16))
if r==0{goto c
}
u=d-32
b= *_i32(a,uint32(r)+12)
J= *_i32(a,uint32(b)+4)
v=J&262144
w= *_i32(a,uint32(b)+12)
if w==0{goto d
}
if v==0{goto e
}
p=Fn11446(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
base.MemoryCopy(m,p,b,int32(156))
h= *_i32(a,uint32(b)+8)
W=int32(*_u8(a,uint32(h)+4))
if W&64==0{goto f
}
g: *_i32(a,uint32(p)+8)=h
i=p
h:Y=int32(*_u8(a,uint32(d-24)))
Z= *(*int32)(unsafe.Add(a,_consts[91]))
aa=Fn11547(m,l1,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c= *_i32(a,uint32(l1))
*_i32(a,uint32(c-8))=1
*_i32(a,uint32(c-16))=i
*_i32(a,uint32(c-12))=w
if Y!=0{goto i
}
j:z= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+8)
*_i32(a,uint32(z)+32)=j
A=6
ad=int32(*_u8(a,uint32(j)+4))
if ad&64!=0{goto k
}
ae= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ae+1
B=262
l: *_i32(a,uint32(z)+40)=B
C= *_i32(a,uint32(l1))
af= *_i32(a,uint32(i)+12)
k= *_i32(a,uint32(af)+4)
*_i32(a,uint32(C)+48)=k
ag=int32(*_u8(a,uint32(k)+4))
if ag&64!=0{goto m
}
ah= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ah+1
D=262
n: *_i32(a,uint32(C)+56)=D
o:return
b:Fn11501(m)
a=m.M
F=m.ExcPending
if F==0{return
}
a:return
c:s= *(*int32)(unsafe.Add(a,_consts[25]))
if s!=0{goto p
}
q:t=0
Fn13876(m,t,8521472,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
p:G= *_i32(a,uint32(s)+16)
H= *(*int32)(unsafe.Add(a,_consts[90]))
if G==H{goto o
}
goto q
d:if v==0{goto r
}
l=Fn11446(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
base.MemoryCopy(m,l,b,int32(156))
e= *_i32(a,uint32(b)+8)
L=int32(*_u8(a,uint32(e)+4))
if L&64==0{goto s
}
t: *_i32(a,uint32(l)+8)=e
n=l
u:O=int32(*_u8(a,uint32(d-24)))
P= *(*int32)(unsafe.Add(a,_consts[92]))
Q=Fn11547(m,l1,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f= *_i32(a,uint32(l1))
*_i32(a,uint32(f-16))=n
*_i64(a,uint32(f-12))=4294967296
if O!=0{goto v
}
w:x= *_i32(a,uint32(l1))
g= *_i32(a,uint32(n)+8)
*_i32(a,uint32(x)+32)=g
T=int32(*_u8(a,uint32(g)+4))
if T&64!=0{goto x
}
U= *_i32(a,uint32(g))
*_i32(a,uint32(g))=U+1
y=262
y: *_i32(a,uint32(x)+40)=y
return
r:n=b
goto u
s:N= *_i32(a,uint32(e))
*_i32(a,uint32(e))=N+1
goto t
v:o= *_i32(a,uint32(u))
S= *_i32(a,uint32(o))
*_i32(a,uint32(o))=S+1
*_i32(a,uint32(f-24))=776
*_i32(a,uint32(f-32))=o
goto w
x:y=6
goto y
e:i=b
goto h
f:X= *_i32(a,uint32(h))
*_i32(a,uint32(h))=X+1
goto g
i:q= *_i32(a,uint32(u))
ac= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ac+1
*_i32(a,uint32(c-24))=776
*_i32(a,uint32(c-32))=q
goto j
k:B=A
goto l
m:D=A
goto n
}
func Fn7490(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,e,b,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var u,aJ,aK,aL,aM,aN,aO,aP,G,aQ,aR,aS,l,aT,v,aU int32
var aV,H,aW,h,w,aX,I,x,J,n,o,K,aY,aZ,L,y int32
var N,z,A,O,a0,a1,B,f,a2,a3,g,a4,P,C,a5,Q int32
var p,D,a6,R,a7,a8,S,q,T,a9,i,j,U,ba,E,V int32
var W,bb,X,bc,Y,Z,aa,r,ab,s,ac,ad,ae,af,ag,ah int32
var c,d,ai,aj,ak,al,am,an,ao,ap,k,bd,be,bf,aq,bg int32
var bh,ar,t,bi,as,at,bj int32
var bk,au,bl,bm,F,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int64
_,_,_,_,_,_=aH,aJ,aL,aN,aP,bl
av=0
e=m.G0
b=e+ -64
m.G0=b
aw= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+52)=aw
*_i64(a,uint32(b)+40)=0
ax= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+36)=ax
*_u8(a,uint32(b)+35)=uint8(av)
ay= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-48))=e+ -12
*_i32(a,uint32(e+-44))=e+ -29
*_i32(a,uint32(b))=e+ -4
*_i32(a,uint32(b)+4)=e+ -8
*_i32(a,uint32(b)+8)=e+ -28
*_i32(a,uint32(b)+12)=e+ -24
az=Fn11538(m,ay,9140391,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az== -1{goto b
}
aB= *_i32(a,uint32(b)+56)
if aB<0{goto j
}
aD= *_i32(a,uint32(b)+52)
aE= *_i32(a,uint32(aD)+16)
if aE<0{goto k
}
bk= *_i64(a,uint32(b)+40)
if uint64(bk-2147483648)<=18446744069414584319{goto l
}
aH=28160004
aI= *(*int32)(unsafe.Add(a,_consts[94]))
u=0
*(*int32)(unsafe.Add(a,_consts[94]))=u
aJ=28159992
aK= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=u
aL=28160008
aM= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=u
aN=28160012
aO= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=0
aP=28160000
G= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=1
aQ= *_i32(a,uint32(b)+60)
aR= *_i32(a,uint32(b)+56)
aS= *_i32(a,uint32(b)+40)
l=Fn15267(m,aQ,aR,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[94]))=aI
*(*int32)(unsafe.Add(a,_consts[95]))=aK
*(*int32)(unsafe.Add(a,_consts[96]))=aM
*(*int32)(unsafe.Add(a,_consts[97]))=aO
*(*int32)(unsafe.Add(a,_consts[98]))=G
if G==0{goto m
}
n:if l==0{goto o
}
v= *_i32(a,uint32(b)+36)
if v==0{goto p
}
aV=int32(*_u8(a,uint32(v)))
if aV==2{goto q
}
r:B=0
e:f= *_i32(a,uint32(b)+36)
a2= *_i32(a,uint32(f)+24)
a3= *_i32(a,uint32(f)+16)
g=Fn11462(m,(a2-int32(uint32(a3^-1)>>30)&1)<<4+120)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
P=72
base.MemoryFill(m,g,int32(0),P)
*_i32(a,uint32(g)+64)=B
C=g+P
Fn13598(m,C,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Q=0
*_i32(a,uint32(C)+24)=Q
p= *_i32(a,uint32(f)+24)
if p==Q{goto c
}
D=g+104
a6=int32(*_u8(a,uint32(f)+19))
if a6&2==0{goto f
}
R= *_i32(a,uint32(f)+216)
if R==0{goto f
}
a7= *(*int32)(unsafe.Add(a,_consts[62]))
a8= *_i32(a,uint32(a7+R))
S=a8
s:q= *_i32(a,uint32(S))
T=q+p<<4
a9=int32(*_u8(a,uint32(f)))
if a9!=1{goto t
}
aa=p&3
if aa!=0{goto u
}
ag=D
ah=q
v:if uint32((p-1)&268435455)<3{goto c
}
c=ag
d=ah
w:bq= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=bq
br= *_i64(a,uint32(d))
*_i64(a,uint32(c))=br
ai=24
bs= *_i64(a,uint32(d+ai))
*_i64(a,uint32(c+ai))=bs
aj=16
bt= *_i64(a,uint32(d+aj))
*_i64(a,uint32(c+aj))=bt
ak=40
bu= *_i64(a,uint32(d+ak))
*_i64(a,uint32(c+ak))=bu
al=32
bv= *_i64(a,uint32(d+al))
*_i64(a,uint32(c+al))=bv
am=48
bw= *_i64(a,uint32(d+am))
*_i64(a,uint32(c+am))=bw
an=56
bx= *_i64(a,uint32(d+an))
*_i64(a,uint32(c+an))=bx
ao= -64
ap=d-ao
if ap!=T{c=c-ao
d=ap
goto w
}
c:k= *_i32(a,uint32(b)+52)
bd= *_i32(a,uint32(k)+16)
if bd!=0{goto x
}
aq=0
y: *_i32(a,uint32(g)+20)=aq
bg=int32(*_u8(a,uint32(b)+35))
*_i32(a,uint32(g)+24)=bg
Fn445(m,g,l)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l==0{goto g
}
ar= *_i32(a,uint32(l)+12)
if ar==0{goto g
}
t=ar
z:bi= *_i32(a,uint32(t)+4)
if bi==1{goto A
}
as= *_i32(a,uint32(t)+24)
if as!=0{t=as
goto z
}
g:at=0
B:Fn443(m,g,at,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=C
b:m.G0=b- -64
return
a:return
j:Fn11511(m,1,8841766,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
k:Fn11511(m,4,8841766,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
l:Fn11511(m,3,8959646,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
m: *(*int32)(unsafe.Add(a,_consts[99]))=1
goto n
o: *_i32(a,uint32(l1)+8)=2
goto b
p:aU= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(b)+36)=aU
B=0
goto e
q:H=v+48
aW= *(*int32)(unsafe.Add(a,_consts[19]))
h= *_i32(a,uint32(aW)+304)
au= *_i64(a,uint32(h)+8)
if au==0{goto C
}
F=au
D:w= *_i32(a,uint32(H)+16)
aX= *_i32(a,uint32(H)+12)
I= *_i32(a,uint32(w+(aX|base.I32_wrap_i64(F))<<2))
if I== -1{goto E
}
x=I+w
J= *_i32(a,uint32(x)+24)
if J==h{z=x
goto h
}
n=x
o=J
F:bn= *_i64(a,uint32(n)+16)
if bn!=F{goto d
}
if o==0{goto d
}
K= *_i32(a,uint32(o)+16)
aY= *_i32(a,uint32(h)+16)
if K!=aY{goto d
}
aZ=Fn37983(m,o+20,h+20,K)
a=m.M
if aZ==0{z=n
goto h
}
d:L= *_i32(a,uint32(n)+12)
if L== -1{goto G
}
y=L+w
N= *_i32(a,uint32(y)+24)
if N!=h{n=y
o=N
goto F
}
z=y
h:A=z
i:O= *_i32(a,uint32(A))
a0= *_i32(a,uint32(O)+12)
a1= *(*int32)(unsafe.Add(a,_consts[93]))
if a0!=a1{B=O
goto e
}
goto r
C:bl=Fn13772(m,h)
a=m.M
bm= *_i64(a,uint32(h)+8)
F=bm
goto D
E:A=0
goto i
G:A=0
goto i
f:S=f+32
goto s
t:i=D
j=q
H:U=4
ba= *_i32(a,uint32(j+U))
E= *_i32(a,uint32(j))
V=8
W= *_i32(a,uint32(j+V))
*_i32(a,uint32(i+V))=W
*_i32(a,uint32(i+U))=ba
*_i32(a,uint32(i))=E
if W&65280!=0{goto I
}
J:X=12
bc= *_i32(a,uint32(j+X))
*_i32(a,uint32(i+X))=bc
Y=16
Z=j+Y
if Z!=T{i=i+Y
j=Z
goto H
}
goto c
I:bb= *_i32(a,uint32(E))
*_i32(a,uint32(E))=bb+1
goto J
u:r=D
ab=aa
s=q
K:bo= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=bo
bp= *_i64(a,uint32(s))
*_i64(a,uint32(r))=bp
ac=16
ad=r+ac
ae=s+ac
af=ab-1
if af!=0{r=ad
ab=af
s=ae
goto K
}
ag=ad
ah=ae
goto v
x:be=int32(*_u8(a,uint32(k)+4))
if be&64==0{goto L
}
M:aq=k
goto y
L:bf= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bf+1
goto M
A:at=t
goto B
}
func Fn7647(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,l,L,n,N,o,O,P,Q,c,t,u,R,f,S,T int32
var U,V,v,w,W,g,X,Y,Z,aa,x,y,ab,d,ac,ad int32
var ae,af,z,A,h,ag,ah,ai,B,aj,C,D,p,ak,q,al int32
var r,am,an,ao,E,e,ap,F,i,aq,ar,as,at,G,au,H int32
var j,av,aw,ax,ay,I,az,J,k,aA,aB,aC,aD,K,aE,s int32
var aF int32
_,_,_,_,_,_,_,_,_=O,T,Y,ad,ah,am,ar,aw,aB
if l0!=0{goto c
}
p= *_i32(a,uint32(l1))
if p==0{goto d
}
ak= *_i32(a,uint32(p)+16)
q=ak+1
al= *_i32(a,uint32(l1)+4)
if uint32(q)<uint32(al){E=p
e=q
goto e
}
r=q
f:am=Fn13743(m,l1,r,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l1))
E=ao
e=r
e:ap=255
*_u8(a,uint32(E+e+19))=uint8(ap)
F= *_i32(a,uint32(l1))
*_i32(a,uint32(F)+16)=e
i=e+1
aq= *_i32(a,uint32(l1)+4)
if uint32(aq)<=uint32(i){goto g
}
G=F
h:au=255
*_u8(a,uint32(G+i+19))=uint8(au)
H= *_i32(a,uint32(l1))
*_i32(a,uint32(H)+16)=i
j=e+2
av= *_i32(a,uint32(l1)+4)
if uint32(av)<=uint32(j){goto i
}
I=H
j:az=255
*_u8(a,uint32(I+j+19))=uint8(az)
J= *_i32(a,uint32(l1))
*_i32(a,uint32(J)+16)=j
k=e+3
aA= *_i32(a,uint32(l1)+4)
if uint32(aA)<=uint32(k){goto k
}
K=J
l:aE=127
*_u8(a,uint32(K+k+19))=uint8(aE)
s=k
b:aF= *_i32(a,uint32(l1))
*_i32(a,uint32(aF)+16)=s
m:return
c:b=Fn37997(m,l0)
a=m.M
l= *_i32(a,uint32(l1))
if l==0{goto n
}
L= *_i32(a,uint32(l)+16)
n=L+1
N= *_i32(a,uint32(l1)+4)
if uint32(n)<uint32(N){c=n
t=l
goto o
}
o=n
p:O=Fn13743(m,l1,o,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1))
c=o
t=Q
o: *_u8(a,uint32(c+t+19))=uint8(b)
u= *_i32(a,uint32(l1))
*_i32(a,uint32(u)+16)=c
R=int32(uint32(b)>>8)
f=c+1
S= *_i32(a,uint32(l1)+4)
if uint32(S)<=uint32(f){goto q
}
v=u
r: *_u8(a,uint32(f+v+19))=uint8(R)
w= *_i32(a,uint32(l1))
*_i32(a,uint32(w)+16)=f
W=int32(uint32(b)>>16)
g=c+2
X= *_i32(a,uint32(l1)+4)
if uint32(X)<=uint32(g){goto s
}
x=w
t: *_u8(a,uint32(g+x+19))=uint8(W)
y= *_i32(a,uint32(l1))
*_i32(a,uint32(y)+16)=g
ab=int32(uint32(b)>>24)
d=c+3
ac= *_i32(a,uint32(l1)+4)
if uint32(ac)<=uint32(d){goto u
}
z=y
v: *_u8(a,uint32(d+z+19))=uint8(ab)
A= *_i32(a,uint32(l1))
*_i32(a,uint32(A)+16)=d
if b==0{goto m
}
h=d+b
ag= *_i32(a,uint32(l1)+4)
if uint32(ag)<=uint32(h){goto w
}
C=d
D=A
x:if b==0{s=h
goto b
}
base.MemoryCopy(m,C+D+20,l0,b)
s=h
goto b
n:o=1
goto p
a:return
q:T=Fn13743(m,l1,f,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
v=V
goto r
s:Y=Fn13743(m,l1,g,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1))
x=aa
goto t
u:ad=Fn13743(m,l1,d,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l1))
z=af
goto v
w:ah=Fn13743(m,l1,h,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
B= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(B)+16)
C=aj
D=B
goto x
d:r=1
goto f
g:ar=Fn13743(m,l1,i,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1))
G=at
goto h
i:aw=Fn13743(m,l1,j,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1))
I=ay
goto j
k:aB=Fn13743(m,l1,k,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l1))
K=aD
goto l
}
func Fn7648(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,k,O,l,P,n,Q,R,S,b,t,u,T,U,e,V int32
var W,X,Y,v,w,Z,f,aa,ab,ac,ad,x,y,ae,c,af int32
var ag,ah,ai,z,A,o,g,aj,ak,al,B,am,C,D,E,p int32
var an,q,ao,r,ap,aq,ar,d,F,as,G,h,at,au,av,aw int32
var H,ax,I,i,ay,az,aA,aB,J,aC,K,j,aD,aE,aF,aG int32
var L,aH,s,aI int32
_,_,_,_,_,_,_,_,_=Q,W,ab,ag,ak,ap,au,az,aE
if l0!=0{goto c
}
p= *_i32(a,uint32(l1))
if p==0{goto d
}
an= *_i32(a,uint32(p)+16)
q=an+1
ao= *_i32(a,uint32(l1)+4)
if uint32(q)<uint32(ao){d=q
F=p
goto e
}
r=q
f:ap=Fn13743(m,l1,r,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1))
d=r
F=ar
e:as=255
*_u8(a,uint32(d+F+19))=uint8(as)
G= *_i32(a,uint32(l1))
*_i32(a,uint32(G)+16)=d
h=d+1
at= *_i32(a,uint32(l1)+4)
if uint32(at)<=uint32(h){goto g
}
H=G
h:ax=255
*_u8(a,uint32(H+h+19))=uint8(ax)
I= *_i32(a,uint32(l1))
*_i32(a,uint32(I)+16)=h
i=d+2
ay= *_i32(a,uint32(l1)+4)
if uint32(ay)<=uint32(i){goto i
}
J=I
j:aC=255
*_u8(a,uint32(J+i+19))=uint8(aC)
K= *_i32(a,uint32(l1))
*_i32(a,uint32(K)+16)=i
j=d+3
aD= *_i32(a,uint32(l1)+4)
if uint32(aD)<=uint32(j){goto k
}
L=K
l:aH=127
*_u8(a,uint32(L+j+19))=uint8(aH)
s=j
b:aI= *_i32(a,uint32(l1))
*_i32(a,uint32(aI)+16)=s
return
c:N= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l1))
if k==0{goto m
}
O= *_i32(a,uint32(k)+16)
l=O+1
P= *_i32(a,uint32(l1)+4)
if uint32(l)<uint32(P){b=l
t=k
goto n
}
n=l
o:Q=Fn13743(m,l1,n,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1))
b=n
t=S
n: *_u8(a,uint32(b+t+19))=uint8(N)
u= *_i32(a,uint32(l1))
*_i32(a,uint32(u)+16)=b
T= *_i32(a,uint32(l0)+16)
U=int32(uint32(T)>>8)
e=b+1
V= *_i32(a,uint32(l1)+4)
if uint32(V)<=uint32(e){goto p
}
v=u
q: *_u8(a,uint32(v+e+19))=uint8(U)
w= *_i32(a,uint32(l1))
*_i32(a,uint32(w)+16)=e
Z=int32(*_u16(a,uint32(l0)+18))
f=b+2
aa= *_i32(a,uint32(l1)+4)
if uint32(aa)<=uint32(f){goto r
}
x=w
s: *_u8(a,uint32(x+f+19))=uint8(Z)
y= *_i32(a,uint32(l1))
*_i32(a,uint32(y)+16)=f
ae=int32(*_u8(a,uint32(l0)+19))
c=b+3
af= *_i32(a,uint32(l1)+4)
if uint32(af)<=uint32(c){goto t
}
z=y
u: *_u8(a,uint32(z+c+19))=uint8(ae)
A= *_i32(a,uint32(l1))
*_i32(a,uint32(A)+16)=c
o= *_i32(a,uint32(l0)+16)
g=o+c
aj= *_i32(a,uint32(l1)+4)
if uint32(aj)<=uint32(g){goto v
}
C=c
D=A
w:if o==0{s=g
goto b
}
E=20
base.MemoryCopy(m,C+D+E,l0+E,o)
s=g
goto b
m:n=1
goto o
a:return
p:W=Fn13743(m,l1,e,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l1))
v=Y
goto q
r:ab=Fn13743(m,l1,f,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1))
x=ad
goto s
t:ag=Fn13743(m,l1,c,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l1))
z=ai
goto u
v:ak=Fn13743(m,l1,g,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
B= *_i32(a,uint32(l1))
am= *_i32(a,uint32(B)+16)
C=am
D=B
goto w
d:r=1
goto f
g:au=Fn13743(m,l1,h,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l1))
H=aw
goto h
i:az=Fn13743(m,l1,i,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1))
J=aB
goto j
k:aE=Fn13743(m,l1,j,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l1))
L=aG
goto l
}
func Fn7866(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,r,b,s,i,t,u,v,w,x,y,c,j,z,A,B int32
var C,D,E,F,d,k,G,H,I,J,K,L,N,e,l,O int32
var P,Q,R,S,T,U,f,n,V,W,X,Y,Z,aa,ab,g int32
var o,ac,ad,p,ae,q int32
_,_,_,_,_=z,G,O,V,ac
h=0
r=m.G0
b=r-32
m.G0=b
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
s= *(*int32)(unsafe.Add(a,_consts[100]))
if s==h{goto b
}
c:p=Fn13251(m,27998536,b,8)
a=m.M
if p!=0{goto d
}
q=h
e:m.G0=b+32
return q
b:i=1
*(*int32)(unsafe.Add(a,_consts[100]))=i
Fn13253(m,27998536,32,5943,i)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(b)+8)=214748364841
u=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if u&128!=0{goto f
}
x=Fn11436(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
g: *_i32(a,uint32(c)+16)=5944
*_i32(a,uint32(c)+12)=5945
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=20
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=c
j=8
z=Fn13293(m,27998536,b+j,j,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(b)+8)=223338299433
B=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if B&128!=0{goto h
}
E=Fn11436(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=E
i: *_i32(a,uint32(d)+16)=5922
*_i32(a,uint32(d)+12)=5935
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=4
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=d
k=8
G=Fn13293(m,27998536,b+k,k,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i64(a,uint32(b)+8)=287762808873
I=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if I&128!=0{goto j
}
L=Fn11436(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
k: *_i32(a,uint32(e)+16)=5922
*_i32(a,uint32(e)+12)=5935
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=4
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=e
l=8
O=Fn13293(m,27998536,b+l,l,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(b)+8)=10737418239
Q=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if Q&128!=0{goto l
}
T=Fn11436(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=T
m: *_i32(a,uint32(f)+16)=5946
*_i32(a,uint32(f)+12)=5947
*_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=12
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=f
n=8
V=Fn13293(m,27998536,b+n,n,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(b)+8)=6442450943
X=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
if X&128!=0{goto n
}
aa=Fn11436(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g=aa
o: *_i32(a,uint32(g)+16)=5948
*_i32(a,uint32(g)+12)=5949
*_i32(a,uint32(g)+8)=5950
*_i64(a,uint32(g))=17179869184
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=g
o=8
ac=Fn13293(m,27998536,b+o,o,b+16)
a=m.M
ad=m.ExcPending
if ad==0{goto c
}
a:return 0
f:v=Fn11413(m,20)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto g
h:C=Fn11413(m,20)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto i
j:J=Fn11413(m,20)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=J
goto k
l:R=Fn11413(m,20)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
goto m
n:Y=Fn11413(m,20)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=Y
goto o
d:ae= *_i32(a,uint32(p))
q=ae
goto e
}
func Fn8241(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,r,C,D,E,s,F,G,H,g,j,I,k,J,l int32
var K,L,N,n,t,O,P,e,Q,o,u,R,S,T,U,V int32
var v,W,X,Y,p,q,Z,c,d,aa,ab,ac,h,ad,ae,i int32
var af,w,x,y,z,ag,ah,ai,f,aj,A int32
var ak int64
_=K
B=m.G0
b=B-48
m.G0=b
r= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+40)=0
C= *_i32(a,uint32(l0)+28)
if C!=0{goto e
}
E= *_i32(a,uint32(r-24))
s= *_i32(a,uint32(E))
F=Fn9457(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+20)=F
ak=int64(*_i32(a,uint32(r-12)))
*_i64(a,uint32(b)+24)=ak
*_i32(a,uint32(b)+32)=4
Fn9452(m,b+40,b+24,b+20)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s==0{goto c
}
g=s
f:j= *_i32(a,uint32(b)+40)
if j!=0{goto g
}
l=1
h:K=Fn13743(m,b+40,l,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+40)
n=l
t=N
i:O=58
*_u8(a,uint32(n+t+19))=uint8(O)
P= *_i32(a,uint32(b)+40)
*_i32(a,uint32(P)+16)=n
e= *_i32(a,uint32(g)+4)
if e!=0{goto j
}
k:o= *_i32(a,uint32(g)+8)
u= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+8)=u
R= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+4)=R
*_i32(a,uint32(b))=o
if u&65280!=0{goto l
}
m:Fn9452(m,b+40,b,b+20)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn13803(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if e==0{goto c
}
V= *_i32(a,uint32(e)+20)
v=V-1
*_i32(a,uint32(e)+20)=v
if v!=0{goto n
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:X= *_i32(a,uint32(b)+20)
Fn9459(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p= *_i32(a,uint32(b)+40)
if p!=0{goto o
}
ai= *(*int32)(unsafe.Add(a,_consts[66]))
f=ai
b: *_i32(a,uint32(l1))=f
aj= *_i32(a,uint32(f)+4)
if aj&64!=0{goto p
}
A=262
q: *_i32(a,uint32(l1)+8)=A
r:m.G0=b+48
return
e:Fn11501(m)
a=m.M
D=m.ExcPending
if D==0{goto r
}
a:return
g:I= *_i32(a,uint32(j)+16)
k=I+1
J= *_i32(a,uint32(b)+44)
if uint32(k)<uint32(J){n=k
t=j
goto i
}
l=k
goto h
j:Q= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=Q+1
goto k
l:S= *_i32(a,uint32(o))
*_i32(a,uint32(o))=S+1
goto m
n:g=e
goto f
o:q=0
Z= *_i32(a,uint32(p)+16)
*_u8(a,uint32(p+Z)+20)=uint8(q)
c= *_i32(a,uint32(b)+40)
if c==q{f=q
goto b
}
d= *_i32(a,uint32(c)+16)
aa= *_i32(a,uint32(b)+44)
if uint32(aa)<=uint32(d){goto s
}
ab=int32(*_u8(a,uint32(c)+4))
if ab&64!=0{goto d
}
ac= *_i32(a,uint32(c))
if ac!=1{goto d
}
h=Fn11467(m,c,1,d,24)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=d
ae= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=ae& -513
*_i32(a,uint32(b)+44)=d
f=h
goto b
s:f=c
goto b
d:i=Fn11462(m,(d+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(i)+16)=d
*_i64(a,uint32(i))=94489280513
*_i64(a,uint32(i)+8)=0
w= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(w){goto t
}
x=w
u:y=x+1
if y!=0{goto v
}
w:ag=int32(*_u8(a,uint32(c)+4))
if ag&64==0{goto x
}
y: *_i32(a,uint32(b)+44)=d
f=i
goto b
t:x=d
goto u
v:z=20
base.MemoryCopy(m,i+z,c+z,y)
goto w
x:ah= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ah-1
goto y
p:A=6
goto q
}
func Fn9048(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,L,N,i,s,O,j,P,e,d,Q,R,k,S,t,T int32
var p,q,u,v,w,l,x,n,y,U,r,V,W,X,g,z int32
var h,Y,A,Z,aa,ab,f,c,ac,ad,ae,B,C,af,D,ag int32
var b,ah,ai,E,aj,ak,al,am,an,ao,ap,aq,ar,F,as,G int32
var o,H,at,I,au,av,aw,ax,ay,J,az,aA int32
_,_=aj,ax
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
i=N-16
m.G0=i
s= *_i32(a,uint32(l0)+28)
if 2<=uint32(s){goto i
}
if s==0{goto j
}
e=l0+48
d= *(*int32)(unsafe.Add(a,_consts[102]))
Q=int32(*_u8(a,uint32(l0)+56))
if Q==8{goto k
}
r=d
l:if r==0{goto m
}
W= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,W+20,0,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=i+16
return
h:base.Wasm_trap_unreachable()
for{}
i:Fn11502(m,0,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return
c:z= *_i32(a,uint32(l0)+16)
h=z-16
Y= *_i32(a,uint32(h))
if Y!=0{goto n
}
if g!=0{goto o
}
f= -1
p:c=Fn11470(m,1,24)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if c!=0{goto q
}
r:b=0
s: *_i32(a,uint32(h))=b
if b==0{goto t
}
if b==0{o= -1
goto d
}
al=int32(*_u8(a,uint32(b)+16))
if al&1!=0{o=0
goto d
}
am= *_i32(a,uint32(b))
an= *_i32(a,uint32(am)+8)
ao=m.T0[an].(func(*base.Module,int32)int32)(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto u
}
F= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(F)<=73{goto v
}
G=1
w: *_i32(a,uint32(b)+8)=G
o= -1
d:if o!=0{goto x
}
J=Fn11440(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(z-12))=J
Fn13253(m,J,8,501,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
j:g=0
goto c
k:if d==0{g=e
goto c
}
R= *_i32(a,uint32(e))
k= *_i32(a,uint32(R)+16)
if k==d{g=e
goto c
}
S=int32(*_u8(a,uint32(d)+16))
if S&1!=0{goto y
}
w=k
z:l= *_i32(a,uint32(w)+8)
x=base.B2i32(l==d)
if l==d{n=x
goto e
}
if l!=0{w=l
goto z
}
n=x
e:y=n
A:if y!=0{g=e
goto c
}
U= *(*int32)(unsafe.Add(a,_consts[102]))
r=U
goto l
y:t= *_i32(a,uint32(k)+312)
if t==0{goto B
}
T= *_i32(a,uint32(k)+328)
p=T
q=t-1
C:u= *_i32(a,uint32(p))
v=base.B2i32(u==d)
if u==d{n=v
goto e
}
if q!=0{p=p+4
q=q-1
goto C
}
n=v
goto e
B:y=0
goto A
m:Fn11503(m,9,1,0,18,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
n:A=0
Fn13876(m,A,9036719,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
o:aa= *_i32(a,uint32(g))
ab= *_i32(a,uint32(aa-8))
f=ab-2
goto p
g: *_i32(a,uint32(c)+4)=f
b=c
goto s
q:ad=int32(*_u8(a,uint32(c)+16))
ae=ad&249
*_u8(a,uint32(c)+16)=uint8(ae)
B=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if f!= -1{goto D
}
if B&1!=0{goto E
}
f: *_i32(a,uint32(c))=0
F:Fn11415(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto r
E:D= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(c))=D
if D!=0{goto g
}
goto F
D:if B&1==0{goto f
}
C= *(*int32)(unsafe.Add(a,_consts[104]))
if C==0{goto f
}
af= *(*int32)(unsafe.Add(a,_consts[105]))
if af!=f{goto f
}
*_i32(a,uint32(c))=C
goto g
t:ah= *(*int32)(unsafe.Add(a,_consts[106]))
if uint32(f)<=4{goto G
}
E=8697017
H: *_i32(a,uint32(i))=E
aj=Fn11991(m,ah,0,8953860,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
G:ai= *_i32(a,uint32(f<<2)+uint32(_consts[107]))
E=ai
goto H
u:aq=int32(*_u8(a,uint32(b)+16))
ar=aq|1
*_u8(a,uint32(b)+16)=uint8(ar)
o=0
goto d
v:as=int32(*_u8(a,uint32(F)+uint32(_consts[108])))
G=as
goto w
x:H= *_i32(a,uint32(h))
if H==0{goto I
}
at= *_i32(a,uint32(H)+8)
I=at
J:au= *_i32(a,uint32(h))
Fn11104(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(h))=0
aw= *(*int32)(unsafe.Add(a,_consts[109]))
ax=Fn11970(m,aw,8449428,base.I64_extend_i32_u(I))
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
I:I=3
goto J
}
func Fn9076(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,R,b,S,o,T,c,U,p,q,V,r,d,W,X,s int32
var e,Y,t,u,Z,aa,g,ab,h,ac,ad,ae,v,af,ag,w int32
var ah,ai,aj,ak,al,x,am,an,ao,ap,aq,ar,f,y,z,A int32
var B,i,as,at,au,C,D,E,F,G,H,I,J,av,aw,ax int32
var ay,K,L,j,k,l,N,O,P,Q,az int32
n=0
R=m.G0
b=R-8208
m.G0=b
S= *_i32(a,uint32(l0)+28)
if S!=2{goto h
}
c=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U!=6{goto i
}
r= *_i32(a,uint32(c))
if r!=0{d=r
goto d
}
s=0
j:e=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y!=6{goto k
}
aa= *_i32(a,uint32(e))
g=aa
l:ab= *_i32(a,uint32(g)+16)
h=g+20
ac=Fn37997(m,h)
a=m.M
if ab!=ac{goto m
}
ad=Fn10879(m,h,b+4112)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto n
}
o:w=0
Fn10898(m,w,2,8400506,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+8208
return
e:Fn11503(m,N,P,0,Q,O)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
h:o=2
Fn11502(m,o,o)
a=m.M
T=m.ExcPending
if T==0{N=1
O=n
P=n
Q=0
goto e
}
a:return
c:N=l
O=j
P=k
Q=16
goto e
f:j=K
k=L
l=9
goto c
d:W= *_i32(a,uint32(d)+16)
X=Fn37997(m,d+20)
a=m.M
if W==X{s=d
goto j
}
j=c
k=1
l=9
goto c
i:p=1
q=Fn11520(m,c,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if q!=0{d=q
goto d
}
K=c
L=p
goto f
k:t=2
u=Fn11520(m,e,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if u==0{K=e
L=t
goto f
}
g=u
goto l
m:j=e
k=2
l=9
goto c
p:ai=Fn11236(m,b+4112,0,64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto q
}
r:x=0
Fn10898(m,x,2,9256985,x)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:v=s+20
af=Fn10879(m,v,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto p
}
goto o
s:an=Fn10881(m,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto t
}
ap=Fn10881(m,b+4112)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto u
}
ar=m.G0
f=ar-16
m.G0=f
y=Fn14097(m,v,f+8,28254708,28254712,1)
a=m.M
if y== -1{goto g
}
z= *(*int32)(unsafe.Add(a,_consts[110]))
A=Fn14097(m,h,f+12,28254700,28254704,1)
a=m.M
if A== -1{goto g
}
B= *(*int32)(unsafe.Add(a,_consts[111]))
i=0
as=Fn37997(m,z)
a=m.M
at=Fn37997(m,B)
a=m.M
au=m.Wasi_snapshot_preview1.Path_link(m,y,i,z,as,A,B,at)
a=m.M
C=au&65535
if C==i{D=i
goto v
}
*(*int32)(unsafe.Add(a,_consts[36]))=C
D= -1
v:E=D
w:m.G0=f+16
if E== -1{goto x
}
*_i32(a,uint32(l1)+8)=3
goto b
q:ak=Fn11236(m,b+16,0,64)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto s
}
goto r
t: *_i32(a,uint32(l1)+8)=2
goto b
u: *_i32(a,uint32(l1)+8)=2
goto b
g: *(*int32)(unsafe.Add(a,_consts[36]))=44
E= -1
goto w
x:F= *(*int32)(unsafe.Add(a,_consts[36]))
G= *(*int32)(unsafe.Add(a,_consts[112]))
if G==0{goto y
}
I=G
z:if uint32(F)<=76{goto A
}
J=0
B:av=int32(*_u16(a,uint32(J<<1)+uint32(_consts[113])))
aw= *_i32(a,uint32(I)+20)
ax=Fn37851(m,av+26781896,aw)
a=m.M
*_i32(a,uint32(b))=ax
Fn10898(m,0,2,8635152,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:H=28255024
*(*int32)(unsafe.Add(a,_consts[112]))=H
I=H
goto z
A:J=F
goto B
}
func Fn9086(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,n,N,g,O,o,P,Q,R,S,p,T,U,V,t int32
var W,e,u,v,h,d,X,w,Y,q,r,x,y,z,i,A int32
var j,B,Z,aa,C,ab,ac,ad,ae,af,c,ag,k,ah,ai,l int32
var D,aj,ak,al int32
var am,an,f,E,F,G,H,ao,I,s,ap,J int64
var aq,ar,as,K,at float64
L=m.G0
b=L-32
m.G0=b
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=1
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto i
}
o=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P&254==4{goto j
}
Q=Fn11530(m,o,b+28,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto e
}
Fn11503(m,9,1,0,22,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+32
return
i:Fn11502(m,1,3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
O=m.ExcPending
if O==0{goto b
}
a:return
e:if n==1{c=0
goto c
}
p=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T==4{goto k
}
U=Fn11526(m,p,b+16,2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto f
}
t=0
Fn11503(m,9,2,t,t,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
j: *_i32(a,uint32(b)+28)=o
goto e
c:ag= *_i32(a,uint32(l0)+28)
if uint32(ag)<2{k=0
goto g
}
f= *_i64(a,uint32(b)+16)
if 0<=f{goto l
}
G= -2147483648
if uint64(f)<=uint64(G){goto m
}
H=f
n:k=base.I32_wrap_i64(H)
g:if c==0{goto o
}
ah= *_i32(a,uint32(c-8))
I=int64(*_u8(a,uint32(ah)+uint32(_consts[114])))
*_i64(a,uint32(b)+8)=I
s=I
p:if 8<=uint64(s-1){goto q
}
l= *_i32(a,uint32(b)+28)
D=int32(*_u8(a,uint32(l)+8))
if D!=4{goto h
}
if k<0{goto h
}
aq=Fn13654(m,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=aq
goto b
f:if n!=3{c=0
goto c
}
e=l0+80
u=int32(*_u8(a,uint32(l0)+88))
if u==8{goto r
}
C=u
s:if C&255==4{goto t
}
ab=Fn11526(m,e,b+8,3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto u
}
ad= *(*int32)(unsafe.Add(a,_consts[115]))
ae= *_i32(a,uint32(ad)+4)
Fn11503(m,7,3,ae+20,0,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
k:am= *_i64(a,uint32(p))
*_i64(a,uint32(b)+16)=am
goto f
r:v= *_i32(a,uint32(e))
h= *_i32(a,uint32(v)+16)
d= *(*int32)(unsafe.Add(a,_consts[115]))
if h==d{c=v
goto c
}
X=int32(*_u8(a,uint32(d)+16))
if X&1!=0{goto v
}
z=h
w:i= *_i32(a,uint32(z)+8)
A=base.B2i32(i==d)
if i==d{j=A
goto d
}
if i!=0{z=i
goto w
}
j=A
d:B=j
x:if B!=0{goto y
}
aa=int32(*_u8(a,uint32(l0)+88))
C=aa
goto s
v:w= *_i32(a,uint32(h)+312)
if w==0{goto z
}
Y= *_i32(a,uint32(h)+328)
q=Y
r=w-1
A:x= *_i32(a,uint32(q))
y=base.B2i32(x==d)
if x==d{j=y
goto d
}
if r!=0{q=q+4
r=r-1
goto A
}
j=y
goto d
z:B=0
goto x
y:Z= *_i32(a,uint32(e))
c=Z
goto c
t:an= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=an
c=0
goto c
u:c=0
goto c
l:E=2147483647
if uint64(E)<=uint64(f){goto B
}
F=f
C:k=base.I32_wrap_i64(F)
goto g
B:F=E
goto C
m:H=G
goto n
o:ao= *_i64(a,uint32(b)+8)
s=ao
goto p
q:Fn11511(m,3,9546459,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
h:if D==5{goto D
}
as=Fn13654(m,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
ap= *_i64(a,uint32(b)+8)
J=ap
K=as
E:at=Fn9082(m,K,k,base.I32_wrap_i64(J))
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=at
goto b
D:ar= *_f64(a,uint32(l))
J=s
K=ar
goto E
}
func Fn9203(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,P,b,f,r,Q,s,R,S,g,T,U,V,W,t,u int32
var v,w,x,c,h,y,z,A,X,Y,B,C,i,Z,D,aa int32
var ab,E,F,G,j,k,l,n,ac,ad,ae,af,ag,ah,ai,H int32
var aj,ak,I,o,al,am,J,an,K,ao int32
var ap,L,aq,ar,as,d,e,at,N,p,O int64
q=0
P=m.G0
b=P-32
m.G0=b
*_i64(a,uint32(b)+16)= -1
f= *_i32(a,uint32(l0)+28)
if uint32(f-4)<=4294967292{goto k
}
s=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==9{goto l
}
m:t= *(*int32)(unsafe.Add(a,_consts[25]))
if t!=0{goto n
}
u=14
o:v=1
if t!=0{goto p
}
w=9
q:j=w
k=s
l=v
n=u
e:Fn11503(m,j,l,0,n,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+32
return
f:Fn11185(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
as= *_i64(a,uint32(b)+16)
if as<0{goto c
}
d= *_i64(a,uint32(b)+16)
e= *_i64(a,uint32(c)+120)
if e<0{goto g
}
if d<=e{goto g
}
af=Fn11225(m,c,d-e,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H=af
r:if H==0{goto c
}
Fn11188(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
at= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=at
Fn10898(m,0,2,8782800,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:ar= *_i64(a,uint32(b)+24)
if-2<ar{goto f
}
Fn11511(m,2,9425809,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
h: *_i64(a,uint32(b)+24)= -1
goto f
d:if C==0{goto s
}
goto h
i:j=E
k=F
l=G
n=0
goto e
k:r=1
Fn11502(m,r,3)
a=m.M
Q=m.ExcPending
if Q==0{E=r
F=q
G=q
goto i
}
a:return
j:x=1
c= *_i32(a,uint32(g)+20)
if f==x{goto h
}
h=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y!=4{goto t
}
ap= *_i64(a,uint32(h))
B=0
L=ap
u: *_i64(a,uint32(b)+24)=L
C=B
v:if f!=3{goto d
}
i=l0+80
Z=int32(*_u8(a,uint32(l0)+88))
if Z==4{goto w
}
D=3
aa=Fn11526(m,i,b+16,D)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
E=9
F=i
G=D
goto i
l:S= *(*int32)(unsafe.Add(a,_consts[116]))
g= *_i32(a,uint32(s))
T= *_i32(a,uint32(g)+16)
if S==T{goto j
}
U= *(*int32)(unsafe.Add(a,_consts[117]))
V= *_i32(a,uint32(g)+16)
if U==V{goto j
}
Fn11510(m,1,8987137,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto m
n:u=0
goto o
p:w=v
goto q
x:C=0
goto v
t:z=1
if y==z{B=x
L=0
goto u
}
A=2
X=Fn11526(m,h,b+24,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto x
}
j=9
k=h
l=A
n=z
goto e
w:aq= *_i64(a,uint32(i))
*_i64(a,uint32(b)+16)=aq
goto d
c:N=4026531840
p= *_i64(a,uint32(b)+24)
if uint64(N)<=uint64(p){goto y
}
O=p
z:if p<0{goto A
}
I=base.I32_wrap_i64(O)
B:o=Fn11229(m,c,I)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if o!=0{goto C
}
an= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(l1))=an
K=6
D: *_i32(a,uint32(l1)+8)=K
Fn11188(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
g:if e<=d{goto c
}
ah=Fn11225(m,c,d,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
H=ah
goto r
y:O=N
goto z
A:I= -1
goto B
C: *_i32(a,uint32(l1))=o
am=int32(*_u8(a,uint32(o)+4))
if am&64!=0{goto E
}
J=262
F:K=J
goto D
E:J=6
goto F
}
func Fn9347(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,c,p,q,r,s,t,u,v,w,b,x,y,z,h,A int32
var B,C,D,E,F,i,j,d,G,k,e,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,f,an,l,g,ao,n int64
_,_=aa,ad
o=m.G0
c=o-32
m.G0=c
p= *_i32(a,uint32(l0)+28)
if p!=0{goto c
}
r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=r
t=Fn13254(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(c)+24)=775
*_i32(a,uint32(c)+16)=t
v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=v
b=Fn14214(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
af=int64(*_i8(a,uint32(b)+47))
ag=int64(*_i8(a,uint32(b)+46))
ah=int64(*_i8(a,uint32(b)+45))
ai=int64(*_i8(a,uint32(b)+44))
aj=int64(*_i8(a,uint32(b)+43))
ak=int64(*_i8(a,uint32(b)+42))
al=int64(*_i8(a,uint32(b)+41))
am=int64(*_i8(a,uint32(b)+40))
y= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(b)+32)
h= *_i32(a,uint32(b)+28)
A= *_i32(a,uint32(b)+24)
B= *_i32(a,uint32(b)+20)
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+12)
E= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(b))
i= *_i32(a,uint32(b)+8)
j=Fn37997(m,i)
a=m.M
if j!=0{goto d
}
e:k=Fn37997(m,h)
a=m.M
if k!=0{goto f
}
b:Fn11555(m,l1,8479691,13,F)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn11555(m,l1,8693600,13,E)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11555(m,l1,8788293,15,D)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11555(m,l1,8788241,15,C)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn11555(m,l1,8479687,17,B)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn11555(m,l1,8693596,17,A)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11555(m,l1,8750432,13,z)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn11555(m,l1,8750446,13,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn11550(m,l1,8540911,15,am)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn11550(m,l1,8540915,11,al)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn11550(m,l1,8597521,13,ak)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn11550(m,l1,8994546,14,aj)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn11550(m,l1,8597535,13,ai)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn11550(m,l1,8994561,14,ah)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn11550(m,l1,8708767,11,ag)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn11550(m,l1,8708779,11,af)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1))
aa=Fn13293(m,Z,8851892,8,c+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l1))
ad=Fn13293(m,ac,8851888,12,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g:m.G0=c+32
return
c:Fn11501(m)
a=m.M
q=m.ExcPending
if q==0{goto g
}
a:return
d:d=i
f=0
h:an=int64(*_i8(a,uint32(d)))
Fn11558(m,c+16,f,an)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=f+1
if base.I64_extend_i32_u(j)!=l{d=d+1
f=l
goto h
}
goto e
f:e=h
g=0
i:ao=int64(*_i8(a,uint32(e)))
Fn11558(m,c,g,ao)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=g+1
if base.I64_extend_i32_u(k)!=n{e=e+1
g=n
goto i
}
goto b
goto b
}
func Fn9795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var T,U,V,i,y,z,g,W,X,Y,Z,aa,h,b,ab,ac int32
var p,ad,q,ae,r,A,af,e,s,ag,ah,ai,B,C,D,j int32
var k,E,aj,F,ak,al,am,t,G,u,an,ao,ap,aq,v,ar int32
var as,at,au,H,I,av,aw,J,ax,ay,az,aA,aB,K,aC,L int32
var aD,w,aE,aF,aG,f,aH,aI,d,N,l,aJ,O,n,aK,P int32
var Q,o,aL,R,aM,aN,x,aO,S,aP,c int32
var aQ int64
T=m.G0
U=m.G4
if T-U<65536{goto p
}
V=m.G0
i=V-16
m.G0=i
y=2
if l0==0{c=y
goto a
}
z=0
if base.B2i32(l2==z)==base.B2i32(l3!=z){c=y
goto a
}
if l4==0{goto q
}
g=0
if l4==g{h=g
goto d
}
W= *_i32(a,uint32(l4))
if W==0{h=g
goto d
}
X= *_i32(a,uint32(l4)+4)
if X==0{h=g
goto d
}
Y= *_i32(a,uint32(l4)+8)
if Y==0{h=g
goto d
}
Z= *_i32(a,uint32(l4)+12)
if Z==0{h=g
goto d
}
aa= *_i32(a,uint32(l4)+16)
h=base.B2i32(aa!=0)
d:if h==1{b=l4
goto i
}
c=10
a:m.G0=i+16
return c
p:base.Wasm_trap_unreachable()
for{}
i:if l2==0{goto r
}
switch l1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
e:if l0==0{goto w
}
F=1
ak= *_i32(a,uint32(l0)+16)
if ak!=0{t=F
goto j
}
al= *_i32(a,uint32(l0)+24)
if al!=0{t=F
goto j
}
am= *_i32(a,uint32(l0)+28)
t=base.B2i32(am!=0)
j:G=t
x:u= *_i32(a,uint32(l0)+32)
if u!=0{goto y
}
v= *_i32(a,uint32(l0)+16)
if v==0{goto z
}
ar= *_i32(a,uint32(l0)+76)
if ar!=1{goto k
}
as= *_i32(a,uint32(l0)+20)
if v==as{goto k
}
at= *_i32(a,uint32(b)+16)
m.T0[at].(func(*base.Module,int32,int32))(m,b,v)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
k: *_i32(a,uint32(l0)+16)=0
H=20
A: *_i32(a,uint32(H+l0))=0
z:I= *_i32(a,uint32(l0)+24)
if I!=0{goto B
}
J= *_i32(a,uint32(l0)+28)
if J==0{goto l
}
ax= *_i32(a,uint32(b)+16)
m.T0[ax].(func(*base.Module,int32,int32))(m,b,J)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
*_i32(a,uint32(l0)+28)=0
l:if l2==0{goto C
}
aC= *_i32(a,uint32(l0)+76)
if aC==0{goto D
}
E: *_i32(a,uint32(i)+12)=l3
*_i32(a,uint32(i)+8)=l2
w=3
aE=Fn9741(m,l0+16,i+8,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
if aE==0{c=w
goto a
}
*_i32(a,uint32(l0)+72)=0
switch l1{case 0:goto F
case 1:goto G
case 2:goto H
default:}
f:c=0
goto a
q:b=27826728
goto i
r:ab= *_i32(a,uint32(l0)+8)
if ab!=0{goto I
}
ac= *_i32(a,uint32(l0)+40)
if ac==0{goto e
}
c=15
goto a
I:c=14
goto a
t:E=Fn9798(m,l2,l3,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
if E!=0{c=E
goto a
}
goto e
v:if l2==0{goto J
}
if l3==0{goto K
}
if uint32(l3)<=uint32(l2){j=1
goto g
}
e=l2
L:s=0
ag=int32(*_u8(a,uint32(e)))
switch ag-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:B=e
goto m
default:j=s
case 4:goto M
}
g:k=j
h:if k!=0{goto e
}
c=1
goto a
u:A=Fn9799(m,l2,l3,b)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if A==0{goto e
}
c=A
goto a
s:p=0
ad=m.G0
q=ad-16
m.G0=q
if l2==p{r=p
goto n
}
if l3==0{r=p
goto n
}
ae=Fn9754(m,q+12,l2,l3)
a=m.M
r=base.B2i32(ae==0)
n:m.G0=q+16
if r!=0{goto e
}
c=1
goto a
c:return 0
J:k=0
goto h
K:k=0
goto h
N:j=C
goto g
m:C=1
D=B+C
if uint32(D)<uint32(l3){e=D
goto L
}
goto N
M:if l3-e<3{goto O
}
ah=int32(*_u8(a,uint32(e)+1))
switch ah-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto P
default:j=s
goto g
}
O:k=0
goto h
P:ai=int32(*_u8(a,uint32(e)+2))
switch ai-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:B=e+2
goto m
default:j=s
goto g
}
w:G=0
goto x
y: *_i64(a,uint32(l0)+16)=0
an= *_i32(a,uint32(l0)+76)
if an!=1{goto o
}
ao= *_i32(a,uint32(l0)+36)
if u==ao{goto o
}
ap= *_i32(a,uint32(b)+16)
m.T0[ap].(func(*base.Module,int32,int32))(m,b,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
o: *_i32(a,uint32(l0)+32)=0
H=36
goto A
B:av= *_i32(a,uint32(b)+16)
m.T0[av].(func(*base.Module,int32,int32))(m,b,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
*_i32(a,uint32(l0)+24)=0
goto l
C:if G!=1{goto f
}
az= *_i32(a,uint32(l0)+48)
if az!=0{goto Q
}
R:aA=Fn9750(m,l0,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
if aA!=1{goto S
}
K=0
T:c=K
goto a
Q: *_i32(a,uint32(l0)+72)=1
goto R
S:K=3
goto T
D:L=Fn9771(m,l0,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if L!=0{c=L
goto a
}
goto E
H:aQ= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+32)=aQ
goto f
G:aN= *_i32(a,uint32(b))
x=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,b,16)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
*_i32(a,uint32(l0)+28)=x
if x==0{c=w
goto a
}
S=Fn9797(m,x,l2,l3,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
if S==0{goto f
}
c=S
goto a
F:aG= *_i32(a,uint32(b))
f=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,b,4)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
*_i32(a,uint32(l0)+24)=f
if f==0{c=w
goto a
}
aI=m.G0
d=aI-16
m.G0=d
if f==0{goto b
}
if l2==0{goto b
}
if uint32(l3)<=uint32(l2){goto b
}
N=0
*_u8(a,uint32(d)+12)=uint8(N)
l=Fn9755(m,d+12,l2,l3)
a=m.M
if l==N{goto b
}
if uint32(l3)<=uint32(l){goto b
}
aJ=int32(*_u8(a,uint32(l)))
if aJ!=46{goto b
}
O=d+12
Fn9756(m,O,f)
a=m.M
n=Fn9755(m,O,l+1,l3)
a=m.M
if n==0{goto b
}
if uint32(l3)<=uint32(n){goto b
}
aK=int32(*_u8(a,uint32(n)))
if aK!=46{goto b
}
P=d+12
Q=1
Fn9756(m,P,f+Q)
a=m.M
o=Fn9755(m,P,n+Q,l3)
a=m.M
if o==0{goto b
}
if uint32(l3)<=uint32(o){goto b
}
aL=int32(*_u8(a,uint32(o)))
if aL!=46{goto b
}
R=d+12
Fn9756(m,R,f+2)
a=m.M
aM=Fn9755(m,R,o+1,l3)
a=m.M
if aM!=l3{goto b
}
Fn9756(m,d+12,f+3)
a=m.M
b:m.G0=d+16
goto f
goto f
}
func Fn10235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var J,b,K,g,L,N,h,O,P,i,j,Q,R,k,S,T int32
var l,n,o,U,V,p,W,X,q,r,Y,Z,s,aa,ab,t int32
var u,ac,ad,v,ae,af,w,x,y,ag,c,ah,ai,d,aj,ak int32
var e,al,am,f,an,ao,z,ap,A,aq,ar,as,B,at,C,au int32
var av,aw,D,ax,E,ay,az,aA,F,aB,G,aC,aD,aE,H,aF int32
var I,aG,aH int32
J=m.G0
b=J-96
m.G0=b
if l0==0{goto b
}
K= *_i32(a,uint32(l0)+112)
if K==0{goto b
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
g=2
if l1!=0{goto h
}
j=g
i: *_i32(a,uint32(b)+24)=j
if l2!=0{goto j
}
n=g
k: *_i32(a,uint32(b)+40)=n
o=2
if l3!=0{goto l
}
r=o
m: *_i32(a,uint32(b)+56)=r
if l4!=0{goto n
}
u=o
o: *_i32(a,uint32(b)+72)=u
if l5!=0{goto p
}
x=2
q: *_i32(a,uint32(b)+88)=x
y= *_i32(a,uint32(l0)+112)
ag=int32(*_u8(a,uint32(y)+6))
if ag&4==0{e=y
goto c
}
c=Fn11446(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+112)
base.MemoryCopy(m,c,ai,int32(156))
d= *_i32(a,uint32(c)+8)
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{e=c
goto c
}
ak= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ak+1
e=c
c:al= *_i32(a,uint32(l0)+124)
am= *_i32(a,uint32(l0)+120)
f=0
Fn12023(m,e,al,am,f,6,b,f,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u8(a,uint32(b)+25))
if ao==0{goto d
}
z= *_i32(a,uint32(b)+16)
ap= *_i32(a,uint32(z))
A=ap-1
*_i32(a,uint32(z))=A
if A!=0{goto d
}
aq= *_i32(a,uint32(b)+16)
Fn11415(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d:as=int32(*_u8(a,uint32(b)+41))
if as==0{goto e
}
B= *_i32(a,uint32(b)+32)
at= *_i32(a,uint32(B))
C=at-1
*_i32(a,uint32(B))=C
if C!=0{goto e
}
au= *_i32(a,uint32(b)+32)
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e:aw=int32(*_u8(a,uint32(b)+57))
if aw==0{goto f
}
D= *_i32(a,uint32(b)+48)
ax= *_i32(a,uint32(D))
E=ax-1
*_i32(a,uint32(D))=E
if E!=0{goto f
}
ay= *_i32(a,uint32(b)+48)
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f:aA=int32(*_u8(a,uint32(b)+73))
if aA==0{goto g
}
F= *_i32(a,uint32(b)+64)
aB= *_i32(a,uint32(F))
G=aB-1
*_i32(a,uint32(F))=G
if G!=0{goto g
}
aC= *_i32(a,uint32(b)+64)
Fn11415(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g:aE=int32(*_u8(a,uint32(b)+89))
if aE==0{goto b
}
H= *_i32(a,uint32(b)+80)
aF= *_i32(a,uint32(H))
I=aF-1
*_i32(a,uint32(H))=I
if I!=0{goto b
}
aG= *_i32(a,uint32(b)+80)
Fn11415(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:m.G0=b+96
return
h:L=Fn37997(m,l1)
a=m.M
N= *_i32(a,uint32(l0)+4)
h=Fn10228(m,l1,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+16)=h
P=int32(*_u8(a,uint32(h)+4))
if P&64!=0{goto r
}
i=262
s:j=i
goto i
a:return
r:i=6
goto s
j:Q=Fn37997(m,l2)
a=m.M
R= *_i32(a,uint32(l0)+4)
k=Fn10228(m,l2,Q,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+32)=k
T=int32(*_u8(a,uint32(k)+4))
if T&64!=0{goto t
}
l=262
u:n=l
goto k
t:l=6
goto u
l:U=Fn37997(m,l3)
a=m.M
V= *_i32(a,uint32(l0)+4)
p=Fn10228(m,l3,U,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+48)=p
X=int32(*_u8(a,uint32(p)+4))
if X&64!=0{goto v
}
q=262
w:r=q
goto m
v:q=6
goto w
n:Y=Fn37997(m,l4)
a=m.M
Z= *_i32(a,uint32(l0)+4)
s=Fn10228(m,l4,Y,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+64)=s
ab=int32(*_u8(a,uint32(s)+4))
if ab&64!=0{goto x
}
t=262
y:u=t
goto o
x:t=6
goto y
p:ac=Fn37997(m,l5)
a=m.M
ad= *_i32(a,uint32(l0)+4)
v=Fn10228(m,l5,ac,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+80)=v
af=int32(*_u8(a,uint32(v)+4))
if af&64!=0{goto z
}
w=262
A:x=w
goto q
z:w=6
goto A
}
func Fn10299(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,aw,d,ax,ay,az,aA,aB,aC,c,e,aD,f,O,w int32
var P,h,aE,g,aF,Q,aG,p,aH,q,R,x,y,S,aI,T int32
var r,U,V,s,aJ,W,i,z,A,B,X,aK,Y,j,Z,aL int32
var aa,ab,C,D,ac,aM,ad,t,ae,af,u,v,E,F,ag,aN int32
var ah,k,ai,aj,l,G,H,I,ak,aO,al,n,am,J,K,L int32
var N,an,aP,ao,o,ap,aq,aQ,aR,ar,as,at,aS,aT,b int32
au=m.G0
av=m.G4
if au-av<65536{goto o
}
aw=m.G0
d=aw-16
m.G0=d
*_i32(a,uint32(d)+12)=0
ax= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+4)=d+12
*_i32(a,uint32(d))=d+8
ay=Fn11538(m,ax,8635180,d)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay== -1{goto g
}
aA= *_i32(a,uint32(d)+12)
if aA==0{goto p
}
aC= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(aC-16))
if c==0{goto k
}
e= *_i32(a,uint32(d)+8)
aD=m.G0
f=aD-16
m.G0=f
O=0
*_i32(a,uint32(f)+12)=O
w= -1
if c==O{b=w
goto a
}
if e==0{b=w
goto a
}
P= *_i32(a,uint32(c)+64)
if P==0{b=w
goto a
}
h=0
aE= *_i32(a,uint32(P)+4)
if aE!=1{b=h
goto a
}
g=Fn15349(m,e,f+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if g==0{goto q
}
q= *_i32(a,uint32(f)+12)
if q==0{goto r
}
ab=8565601
if q==ab{goto s
}
if q==0{goto t
}
C=q
D=ab
u:ac=int32(*_u8(a,uint32(C)))
aM=int32(*_u8(a,uint32(D)))
if ac!=aM{goto v
}
ad=1
if ac!=0{C=C+ad
D=D+ad
goto u
}
t=1
h:ae= *_i32(a,uint32(c)+64)
if t!=0{goto w
}
aj= *_i32(a,uint32(ae)+44)
if aj==0{goto i
}
l=aj
x:G= *_i32(a,uint32(l)+8)
if G==g{goto y
}
if G==0{goto z
}
if g==0{goto A
}
H=G
I=g
B:ak=int32(*_u8(a,uint32(H)))
aO=int32(*_u8(a,uint32(I)))
if ak!=aO{goto C
}
al=1
if ak!=0{H=H+al
I=I+al
goto B
}
n=1
c:if n==0{goto l
}
am= *_i32(a,uint32(l)+36)
if am==0{goto l
}
J= *_i32(a,uint32(am)+12)
K= *_i32(a,uint32(f)+12)
if J==K{goto D
}
if J==0{goto E
}
if K==0{goto F
}
L=J
N=K
G:an=int32(*_u8(a,uint32(L)))
aP=int32(*_u8(a,uint32(N)))
if an!=aP{goto H
}
ao=1
if an!=0{L=L+ao
N=N+ao
goto G
}
o=1
d:if o!=0{ar=l
goto m
}
l:ap= *_i32(a,uint32(l)+24)
if ap!=0{l=ap
goto x
}
i:aq= *_i32(a,uint32(f)+12)
if aq==0{b=h
goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[aQ].(func(*base.Module,int32))(m,aq)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
b=h
a:m.G0=f+16
if b!=1{goto k
}
*_i32(a,uint32(l1)+8)=3
g:m.G0=d+16
return
o:base.Wasm_trap_unreachable()
for{}
b:return
p:Fn11516(m,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto g
k: *_i32(a,uint32(l1)+8)=2
goto g
q:Q= *_i32(a,uint32(c)+20)
if Q!=0{goto I
}
p=0
Fn15147(m,p,p,p,1,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
J: *_i32(a,uint32(c)+16)=6
*_i32(a,uint32(c))=2
b= -1
goto a
I:Fn15273(m,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
goto J
r:R=8565601
if e==R{goto K
}
if e==0{goto L
}
x=e
y=R
M:S=int32(*_u8(a,uint32(x)))
aI=int32(*_u8(a,uint32(y)))
if S!=aI{goto N
}
T=1
if S!=0{x=x+T
y=y+T
goto M
}
r=1
j:U= *_i32(a,uint32(c)+64)
if r!=0{goto O
}
W= *_i32(a,uint32(U)+44)
if W==0{b=h
goto a
}
i=W
P:z= *_i32(a,uint32(i)+8)
if z==e{goto Q
}
if z==0{goto R
}
if e==0{goto S
}
A=z
B=e
T:X=int32(*_u8(a,uint32(A)))
aK=int32(*_u8(a,uint32(B)))
if X!=aK{goto U
}
Y=1
if X!=0{A=A+Y
B=B+Y
goto T
}
j=1
e:if j==0{goto n
}
Z= *_i32(a,uint32(i)+36)
if Z!=0{goto V
}
W: *_i32(a,uint32(c)+68)=i
b=1
goto a
K:r=1
goto j
L:r=0
goto j
N:r=0
goto j
O:V=U+48
X:s= *_i32(a,uint32(V))
if s==0{b=h
goto a
}
aJ= *_i32(a,uint32(s)+12)
if aJ!=0{V=s
goto X
}
*_i32(a,uint32(c)+68)=s
b=1
goto a
Y:b=h
goto a
n:aa= *_i32(a,uint32(i)+24)
if aa!=0{i=aa
goto P
}
goto Y
Q:j=1
goto e
R:j=0
goto e
S:j=0
goto e
U:j=0
goto e
V:aL= *_i32(a,uint32(Z)+12)
if aL!=0{goto n
}
goto W
s:t=1
goto h
t:t=0
goto h
v:t=0
goto h
m: *_i32(a,uint32(c)+68)=ar
as=1
at= *_i32(a,uint32(f)+12)
if at==0{b=as
goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[aS].(func(*base.Module,int32))(m,at)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
b=as
goto a
w:af= *_i32(a,uint32(ae)+48)
if af==0{goto i
}
u=af
Z:v= *_i32(a,uint32(u)+12)
if v!=0{goto aa
}
ab:ai= *_i32(a,uint32(u))
if ai!=0{u=ai
goto Z
}
goto i
aa:if v==g{goto ac
}
if v==0{goto ad
}
if g==0{goto ae
}
E=v
F=g
af:ag=int32(*_u8(a,uint32(E)))
aN=int32(*_u8(a,uint32(F)))
if ag!=aN{goto ag
}
ah=1
if ag!=0{E=E+ah
F=F+ah
goto af
}
k=1
f:if k!=0{ar=u
goto m
}
goto ab
ac:k=1
goto f
ad:k=0
goto f
ae:k=0
goto f
ag:k=0
goto f
y:n=1
goto c
z:n=0
goto c
A:n=0
goto c
C:n=0
goto c
D:o=1
goto d
E:o=0
goto d
F:o=0
goto d
H:o=0
goto d
}
func Fn10863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,f,t,l,H,I,J,b,K,L,N,d,g,u int32
var h,O,P,Q,i,n,R,S,o,v,T,U,w,V,W,p int32
var q,x,e,j,r,y,z,X,Y,Z,aa,A,s,ab,B,ac int32
var C,k,ad,D,ae,c int32
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
f=G-16
m.G0=f
t=1
l= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+788)
J= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(l))
K= *_i32(a,uint32(l)+4)
L=Fn10846(m,l1,l,H,I,J,l0+700,b,K,12)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{c=t
goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto g
}
g=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(l1)+12)=g
u=1
h=b+u
if d==u{goto h
}
if g==255{goto e
}
i=0
if g!=254{c=i
goto a
}
n=Fn37982(m,h,0,d-1)
a=m.M
if n!=0{goto i
}
k=2034
c: *_i32(a,uint32(f))=k
Fn10898(m,0,2,9514357,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
D=0
Fn10898(m,D,2,9038043,D)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
c=1
a:m.G0=f+16
return c
f:base.Wasm_trap_unreachable()
for{}
b:return 0
g:k=2004
goto c
i:z=n-h
*_i32(a,uint32(l1)+588)=z
X= *(*int32)(unsafe.Add(a,_consts[119]))
Y=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,h,z,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(l1)+584)=Y
aa= *_i32(a,uint32(l1))
A=n+1
s=aa+(b-A)
*_i32(a,uint32(l1)+596)=s
if s==0{c=i
goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[120]))
B=m.T0[ab].(func(*base.Module,int32)int32)(m,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(l1)+592)=B
C= *_i32(a,uint32(l1)+596)
if C==0{c=i
goto a
}
base.MemoryCopy(m,B,A,C)
c=i
goto a
e: *_i32(a,uint32(l1)+540)=2000
R= *(*int32)(unsafe.Add(a,_consts[121]))
*_i32(a,uint32(l1)+533)=R
S=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
*_u8(a,uint32(l1)+537)=uint8(S)
o=d-1
if 3<=uint32(o){goto j
}
y=0
*_u8(a,uint32(l1)+20)=uint8(y)
*_u8(a,uint32(l1)+538)=uint8(y)
if d!=1{c=0
goto a
}
k=2029
goto c
h:O=int32(*_u8(a,uint32(b)))
if O!=254{goto k
}
P=int32(*_i16(a,uint32(l1)+16))
if!(0<=P){Q=1
*_u8(a,uint32(l1)+580)=uint8(Q)
c=t
goto a
}
k:if g==255{goto e
}
k=2029
goto c
j:v=l1+20
T=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+540)=T
U=int32(*_u8(a,uint32(b)+3))
if U!=35{goto l
}
if uint32(o)<8{goto m
}
w=l1+533
V=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(w)+4)=uint8(V)
W= *_i32(a,uint32(b)+4)
*_i32(a,uint32(w))=W
p=b+9
n:q=h-p+o
if q==0{goto o
}
x=512
if x<=q{goto p
}
e=q
q:if e==0{j=e
goto d
}
base.MemoryCopy(m,v,p,e)
j=e
d:r=0
*_u8(a,uint32(l1)+538)=uint8(r)
*_u8(a,uint32(j+v))=uint8(r)
c=r
goto a
l:p=b+3
goto n
m:j=0
goto d
o:j=0
goto d
p:e=x
goto q
}
func Fn11405(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,aJ,e,z,aK,L,aL,aM,c,d,aN,N,b,O,aO,aP int32
var aQ,h,P,aR,aS,Q,aT,R,S,T,U,A,i,aU,aV,V int32
var aW,aX,j,W,aY,X,aZ,a0,k,Y,Z,l,aa,f,a1,ab int32
var ac,a2,B,ad,ae,a3,af,a4,a5,n,o,ag,p,q,ah,a6 int32
var ai,a7,aj,C,D,E,ak,al,a8,a9,am,an,F,r,ao,G int32
var H,ap,aq,ba,ar,bb,as,at,I,s,bc,bd,au,be,av,aw int32
var t,ax,g,bf,ay,az,bg,aA,J,aB,bh,aC,bi,bj,u,v int32
var aD,w,x,aE,bk,K,aF,aG,bl,bm,aH,aI int32
y=0
aJ= *_i32(a,uint32(l0)+8)
e=aJ+l2*56
z= *_i32(a,uint32(e)+20)
if z==y{goto b
}
aK= *_i32(a,uint32(l0)+32)
L=2
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(e)+24)
c=y
d=y
f:aN= *_i32(a,uint32(aL+aM<<(uint(L)%32)+c))
if l1==aN{goto g
}
aI=d+1
if z!=aI{c=c+4
d=aI
goto f
}
b:return
g:N= *_i32(a,uint32(aK+l2<<(uint(L)%32)))
if N!=0{goto h
}
K=z
i:aF=K-1
*_i32(a,uint32(e)+20)=aF
if uint32(aF)<=uint32(d){goto b
}
aG=(K-d)<<2-4
if aG==0{goto b
}
bl= *_i32(a,uint32(l0)+12)
bm= *_i32(a,uint32(e)+24)
aH=bl+bm<<2+c
base.MemoryCopy(m,aH,aH+4,aG)
goto b
h:b=N
j:O= *_i32(a,uint32(b)+4)
if 0<=O{goto k
}
a9= *_i32(a,uint32(b)+72)
am= *_i32(a,uint32(a9+c))
an= *_i32(a,uint32(b)+80)
F=an+c
r= *_i32(a,uint32(F))
ao= *_i32(a,uint32(e)+20)
G=ao-1
if uint32(d)<uint32(G){goto l
}
if G==0{goto m
}
as=an
n:at=0
I=at
s=at
o:bc= *_i32(a,uint32(s+as))
if r==bc{goto p
}
au=I+1
if G!=au{I=au
s=s+4
goto o
}
m:be= *_i32(a,uint32(l0)+40)
av=be+r<<5
aw=av+20
t= *_i32(a,uint32(av)+20)
ax=base.B2i32(t==0)
if t==0{w=ax
x=aw
goto c
}
if b==t{w=ax
x=aw
goto c
}
g=t
q:bf= *_i32(a,uint32(g)+4)
if bf<0{goto r
}
bj= *_i32(a,uint32(g)+72)
u=bj
s:v= *_i32(a,uint32(u))
aD=base.B2i32(v==0)
if v==0{w=aD
x=u
goto c
}
if b!=v{g=v
goto q
}
w=aD
x=u
c:if w!=0{goto a
}
*_i32(a,uint32(x))=am
a:aE= *_i32(a,uint32(b))
if aE!=0{b=aE
goto j
}
bk= *_i32(a,uint32(e)+20)
K=bk
goto i
k:if l1!=O{goto a
}
aO= *_i32(a,uint32(b)+60)
aP= *_i32(a,uint32(b)+80)
aQ= *_i32(a,uint32(aP))
h=0
Fn11406(m,l0,aO,aQ,h)
a=m.M
P= *_i32(a,uint32(l0)+40)
aR= *_i32(a,uint32(b)+60)
aS= *_i32(a,uint32(b)+4)
Q=base.B2i32(h<=aS)
if Q==h{goto t
}
T=1
u:U= *_i32(a,uint32(b)+80)
A=h
v:i= *_i32(a,uint32(U+A<<2))
if Q==0{goto w
}
aW= *_i32(a,uint32(b)+72)
aX= *_i32(a,uint32(aW))
k=aX
d:Y=P+i<<5
Z=Y+20
l= *_i32(a,uint32(Y)+20)
aa=base.B2i32(l==0)
if l==0{p=Z
q=aa
goto e
}
if b==l{p=Z
q=aa
goto e
}
f=l
x:a1= *_i32(a,uint32(f)+4)
if a1<0{goto y
}
a5= *_i32(a,uint32(f)+72)
n=a5
z:o= *_i32(a,uint32(n))
ag=base.B2i32(o==0)
if o==0{p=n
q=ag
goto e
}
if b!=o{f=o
goto x
}
p=n
q=ag
e:if q==0{goto A
}
B:ah=A+1
if ah!=T{A=ah
goto v
}
a6= *_i32(a,uint32(b)+64)
ai=a6
C:a7= *_i32(a,uint32(l0)+32)
aj=a7+ai<<2
C= *_i32(a,uint32(aj))
if b!=C{goto D
}
ak=C
al=aj
E:a8= *_i32(a,uint32(ak))
*_i32(a,uint32(al))=a8
*_i32(a,uint32(b)+60)= -1
*_i32(a,uint32(P+aR<<5)+16)=0
goto a
t:aT= *_i32(a,uint32(l0)+8)
R= *_i32(a,uint32(b)+64)
S= *_i32(a,uint32(aT+R*56)+20)
if S==0{ai=R
goto C
}
T=S
goto u
F:j=0
W=V
G:aY= *_i32(a,uint32(j+U))
if aY==i{goto H
}
X=W-1
if X!=0{j=j+4
W=X
goto G
}
k=0
goto d
w:aU= *_i32(a,uint32(l0)+8)
aV= *_i32(a,uint32(b)+64)
V= *_i32(a,uint32(aU+aV*56)+20)
if V!=0{goto F
}
k=0
goto d
H:aZ= *_i32(a,uint32(b)+72)
a0= *_i32(a,uint32(aZ+j))
k=a0
goto d
y:ab=0
ac= *_i32(a,uint32(f)+80)
a2= *_i32(a,uint32(ac))
if i!=a2{goto I
}
af=ab
J:a4= *_i32(a,uint32(f)+72)
n=a4+af<<2
goto z
I:B=ac+4
ad=ab
K:ae=ad+1
a3= *_i32(a,uint32(B))
if i!=a3{B=B+4
ad=ae
goto K
}
af=ae
goto J
A: *_i32(a,uint32(p))=k
goto B
D:D=C
L:E= *_i32(a,uint32(D))
if E!=b{D=E
goto L
}
ak=E
al=D
goto E
l:H=(ao+(0-d))<<2-4
ap=0
aq=base.B2i32(H==ap)
if aq==ap{goto M
}
N:if aq==0{goto O
}
P:bb= *_i32(a,uint32(b)+80)
as=bb
goto n
M:base.MemoryCopy(m,F,F+4,H)
goto N
O:ba= *_i32(a,uint32(b)+72)
ar=ba+c
base.MemoryCopy(m,ar,ar+4,H)
goto P
p:if uint32(I)<uint32(d){goto a
}
bd= *_i32(a,uint32(b)+72)
*_i32(a,uint32(bd+s))=am
goto a
r:ay=0
az= *_i32(a,uint32(g)+80)
bg= *_i32(a,uint32(az))
if r!=bg{goto Q
}
aC=ay
R:bi= *_i32(a,uint32(g)+72)
u=bi+aC<<2
goto s
Q:aA=ay
J=az+4
S:aB=aA+1
bh= *_i32(a,uint32(J))
if bh!=r{aA=aB
J=J+4
goto S
}
aC=aB
goto R
}
func Fn11800(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,h,K,L,k,N,l,O,n,P,Q,R,S,o,T int32
var U,p,V,W,e,q,X,r,Y,Z,aa,s,t,u,ab,d int32
var v,ac,ad,ae,w,af,ag,ah,ai,x,y,z,A,aj,B,ak int32
var f,C,al,D,am,an,ao,E,ap,F,g,i,aq,ar,j,as int32
var at,G,H,I,au,av,aw,ax,ay,az int32
var c int64
_,_,_,_=Z,ah,an,au
J=m.G0
b=J-112
m.G0=b
c=0
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+96)=c
*_i64(a,uint32(b)+104)=c
*_i32(a,uint32(b)+88)=l1
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+48)=c
h= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(h)+12)
L= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+100)=2
*_i32(a,uint32(b)+64)=48
if L&16!=0{goto e
}
k=256
f:N= *_i32(a,uint32(K+k))
*_i32(a,uint32(b)+44)=N
*_i32(a,uint32(b)+92)=b
l= *_i32(a,uint32(h)+8)
O= *_i32(a,uint32(l)+4)
if O&64!=0{goto g
}
n=262
h: *_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b))=l
P=int32(*_u8(a,uint32(l0)+27))
if P&8!=0{goto i
}
z= *_i32(a,uint32(l0)+28)
if z!=0{goto j
}
*_i32(a,uint32(b)+24)=7
*_i32(a,uint32(b)+16)=23707240
b:ap= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+56)=ap
F= *(*int32)(unsafe.Add(a,_consts[123]))
if F==0{goto c
}
g=F
k:i= *_i32(a,uint32(g)+16)
aq=int32(*_u8(a,uint32(g)+24))
if aq==8{goto l
}
if i!=0{H=i
goto m
}
j= *_i32(a,uint32(g)+12)
if j!=0{goto n
}
d:G= *_i32(a,uint32(g)+32)
if G!=0{g=G
goto k
}
c:H=0
m:I=H
o: *_i32(a,uint32(b)+52)=I
au=Fn12021(m,b- -64,b+44)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[123]))
Fn12748(m,aw,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+92)
Fn13803(m,ay+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
m.G0=b+112
return
e:k=260
goto f
g:n=6
goto h
i:Q= *_i32(a,uint32(l0)+44)
R= *_i32(a,uint32(Q)+24)
S= *_i32(a,uint32(l0)+28)
o=Fn13257(m,R+S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=o
Fn13265(m,o)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
if p!=0{goto p
}
q:t= *_i32(a,uint32(l0)+44)
u= *_i32(a,uint32(t)+20)
if u==0{goto b
}
ab= *_i32(a,uint32(t)+16)
d=ab
v=u<<5
r:ac=int32(*_u8(a,uint32(d+8)))
if ac!=0{goto s
}
t:x=32
y=v-x
if y!=0{d=d+x
v=y
goto r
}
goto b
a:return
p:V= *_i32(a,uint32(b)+16)
W= *(*int32)(unsafe.Add(a,_consts[123]))
e=W+48
q=p
u:X=int32(*_u8(a,uint32(e+9)))
if X!=0{goto v
}
w:Z=Fn13302(m,V,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
s=q-1
if s!=0{e=e+16
q=s
goto u
}
goto q
v:r= *_i32(a,uint32(e))
Y= *_i32(a,uint32(r))
*_i32(a,uint32(r))=Y+1
goto w
s:ad= *_i32(a,uint32(d+24))
ae=int32(*_u8(a,uint32(d+9)))
if ae!=0{goto x
}
y:ag= *_i32(a,uint32(b)+16)
ah=Fn13285(m,ag,ad,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto t
x:w= *_i32(a,uint32(d))
af= *_i32(a,uint32(w))
*_i32(a,uint32(w))=af+1
goto y
j:A=Fn13257(m,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=A
B= *_i32(a,uint32(l0)+28)
if B==0{goto b
}
ak= *(*int32)(unsafe.Add(a,_consts[123]))
f=ak+48
C=B
z:al=int32(*_u8(a,uint32(f+9)))
if al!=0{goto A
}
B:an=Fn13302(m,A,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
E=C-1
if E!=0{f=f+16
C=E
goto z
}
goto b
A:D= *_i32(a,uint32(f))
am= *_i32(a,uint32(D))
*_i32(a,uint32(D))=am+1
goto B
l:ar= *_i32(a,uint32(i)+16)
I=ar
goto o
n:as=int32(*_u8(a,uint32(j)))
if as!=1{goto c
}
at= *_i32(a,uint32(j)+12)
if at!=0{goto c
}
goto d
goto d
}
func Fn12512(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,d,U,e,V,g,x,f,o,l,W,p,q,j,y,r int32
var z,A,B,s,X,C,D,E,Y,i,Z,aa,ab,F,ac,G int32
var ad,ae,af,ag,k,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,H,at,I,au,av,aw,ax,ay,az,aA,t,aB,J,aC,K int32
var aD,aE,aF,L int32
var N,u,O,v,n,aG,aH,h,P,aI,c,Q int64
var b,R,w,S float64
_,_=aj,ay
T=m.G0
d=T-32
m.G0=d
*_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l1)+4)
e=l0+U
V= *_i32(a,uint32(l1)+8)
g=l0+V
x=int32(*_u8(a,uint32(g)+8))
if x!=6{goto i
}
f= *_i32(a,uint32(g))
o=int32(*_i8(a,uint32(f)+20))
if 57<o{k=f
goto c
}
l= *_i32(a,uint32(f)+16)
if o<=47{goto j
}
k:p=f+20
q=d+24
j=0
y=int32(*_u8(a,uint32(p)))
r=base.B2i32(y==45)
z=p+r
N=int64(*_i8(a,uint32(z)))
if base.B2i32(1<uint32(l))&base.B2i32(N==48)!=0{i=j
goto d
}
if 19<l-r{i=j
goto d
}
u=N-48
*_i64(a,uint32(q))=u
if y==45{goto l
}
A=1
m:if l!=A{goto n
}
n=u
o:Y=int32(*_u8(a,uint32(p)))
if Y==45{goto p
}
if n<0{i=j
goto d
}
q:i=1
d:if i==0{k=f
goto c
}
aG= *_i64(a,uint32(d)+24)
Q=aG
r:aw= *_i32(a,uint32(l1)+12)
ax= *_i32(a,uint32(l0+aw))
ay=Fn13303(m,ax,Q,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e:aA= *_i32(a,uint32(l1)+8)
t=l0+aA
aB=int32(*_u8(a,uint32(t)+9))
if aB==0{goto f
}
J= *_i32(a,uint32(t))
aC= *_i32(a,uint32(J))
K=aC-1
*_i32(a,uint32(J))=K
if K!=0{goto f
}
aD= *_i32(a,uint32(t))
Fn13802(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f:aF= *_i32(a,uint32(l0))
L=aF+28
s:m.G0=d+32
return L
b: *_i64(a,uint32(d)+24)=c
Q=c
goto r
t:Fn12533(m,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(e)+9))
if as==0{goto e
}
H= *_i32(a,uint32(e))
at= *_i32(a,uint32(H))
I=at-1
*_i32(a,uint32(H))=I
if I!=0{goto e
}
au= *_i32(a,uint32(e))
Fn13802(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
u:ao= *_i32(a,uint32(g))
P= *_i64(a,uint32(ao)+8)
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
Fn13870(m,2,9531794,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(g))
aI= *_i64(a,uint32(aq)+8)
c=aI
goto b
v:c=1
goto b
w:c=0
goto b
x:b= *_f64(a,uint32(g))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto y
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto z
}
h=base.I64_trunc_sat_f64_s(b)
g:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{c=h
goto b
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{c=h
goto b
}
if base.F64_eq(b,base.F64_convert_i64_s(h))!=0{c=h
goto b
}
Fn13652(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=h
goto b
c:ah= *_i32(a,uint32(l1)+12)
ai= *_i32(a,uint32(l0+ah))
aj=Fn13286(m,ai,k,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
A:Fn13870(m,8192,9081252,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[25]))
if aa!=0{goto B
}
ag= *(*int32)(unsafe.Add(a,_consts[66]))
k=ag
goto c
C:aH= *_i64(a,uint32(g))
c=aH
goto b
i:switch x-1{case 0:goto A
case 1:goto w
case 2:goto v
case 3:goto C
case 4:goto x
default:goto t
case 8:goto u
}
j:if o!=45{k=f
goto c
}
W=int32(*_u8(a,uint32(f)+21))
if uint32((W-58)&255)<246{k=f
goto c
}
goto k
l:A=2
goto m
n:B=r^ -1+l
O=u
s=z+1
D:X=int32(*_u8(a,uint32(s)))
C=X-48
if 9<uint32(C&255){i=j
goto d
}
v=O*10+base.I64_extend_i32_u(C)&255
*_i64(a,uint32(q))=v
D=1
E=B-D
if E!=0{B=E
O=v
s=s+D
goto D
}
n=v
goto o
p:if n-1<0{i=j
goto d
}
*_i64(a,uint32(q))=0-n
goto q
a:return 0
B:ab=int32(*_u8(a,uint32(e)+9))
if ab==0{goto h
}
F= *_i32(a,uint32(e))
ac= *_i32(a,uint32(F))
G=ac-1
*_i32(a,uint32(F))=G
if G!=0{goto h
}
ad= *_i32(a,uint32(e))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h:af= *_i32(a,uint32(l0))
L=af
goto s
y:Fn13653(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
h=0
goto g
z:Fn13653(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
R=float64(1.8446744073709552e+19)
w=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),R)),b)
if base.F64_lt(w,float64(0))!=0{goto E
}
S=w
F:h=base.I64_trunc_sat_f64_u(S)
goto g
E:S=base.F64_add(w,R)
goto F
}
func Fn12628(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,c,J,k,s,t,K,g,u,L,N,b,h,v int32
var w,O,x,i,P,Q,y,R,d,l,S,T,n,U,V,W int32
var e,X,Y,j,Z,aa,ab,ac,ad,z,ae,af,A,ag,ah,ai int32
var o,aj,B,ak,C,al,am,an,D,ao,p,ap,E,aq,f,ar int32
var q,r,as,F,at,au,av int32
var aw int64
G=m.G0
H=m.G4
if G-H<65536{goto i
}
I=m.G0
c=I-16
m.G0=c
*_i32(a,uint32(l0))=l1
J= *_i32(a,uint32(l1)+4)
k=l0+J
s=int32(*_u8(a,uint32(k)+8))
if s==12{goto j
}
g=k
u=s
k:L= *_i32(a,uint32(l1)+8)
N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+N
h=l0+L
v=u&255
if v!=8{goto l
}
x=g
m:i= *_i32(a,uint32(x))
P=int32(*_u8(a,uint32(h)+8))
if P==6{goto n
}
y=Fn13655(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=y
l=y
o:S= *_i32(a,uint32(i)+20)
T= *_i32(a,uint32(S)+36)
n=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l,2,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if n==0{goto p
}
ad=int32(*_u8(a,uint32(n)+8))
if ad!=15{z=n
goto d
}
*_i32(a,uint32(b)+8)=15
b:if d==0{goto c
}
ae=int32(*_u8(a,uint32(d)+4))
if ae&64!=0{goto c
}
af= *_i32(a,uint32(d))
A=af-1
*_i32(a,uint32(d))=A
if A!=0{goto c
}
Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:ai= *_i32(a,uint32(l1)+8)
o=l0+ai
aj=int32(*_u8(a,uint32(o)+9))
if aj==0{goto e
}
B= *_i32(a,uint32(o))
ak= *_i32(a,uint32(B))
C=ak-1
*_i32(a,uint32(B))=C
if C!=0{goto e
}
al= *_i32(a,uint32(o))
Fn13802(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e:an= *_i32(a,uint32(l1)+4)
D=l0+an
ao=int32(*_u8(a,uint32(D)+9))
if ao==0{goto f
}
p= *_i32(a,uint32(D))
ap= *_i32(a,uint32(p))
E=ap-1
*_i32(a,uint32(p))=E
if E!=0{goto f
}
aq= *_i32(a,uint32(l1)+12)
f=l0+aq
ar=int32(*_u8(a,uint32(f)+8))
if ar!=12{goto g
}
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(q))
as= *_i32(a,uint32(q)+4)
F= *_i32(a,uint32(q)+8)
*_i32(a,uint32(f)+8)=F
*_i32(a,uint32(f)+4)=as
*_i32(a,uint32(f))=r
if F&65280==0{goto g
}
at= *_i32(a,uint32(r))
*_i32(a,uint32(r))=at+1
g:Fn13802(m,p)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f:av= *_i32(a,uint32(l0))
m.G0=c+16
return av+28
i:base.Wasm_trap_unreachable()
for{}
j:t= *_i32(a,uint32(k))
K=int32(*_u8(a,uint32(t)+8))
g=t
u=K
goto k
h:Fn12307(m,g,h,l1,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=z
goto b
l:if v!=10{goto h
}
w= *_i32(a,uint32(g))
O=int32(*_u8(a,uint32(w)+16))
if O!=8{goto h
}
x=w+8
goto m
n:Q= *_i32(a,uint32(h))
d=0
l=Q
goto o
a:return 0
p:V= *_i32(a,uint32(i)+20)
W= *_i32(a,uint32(V)+20)
e=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l,2,c,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if b==e{goto q
}
ac= *(*int32)(unsafe.Add(a,_consts[25]))
if ac==0{z=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto b
q:Y=int32(*_u8(a,uint32(e)+8))
if Y!=10{goto b
}
j= *_i32(a,uint32(e))
Z= *_i32(a,uint32(j))
if Z!=1{goto b
}
aw= *_i64(a,uint32(j)+8)
aa= *_i32(a,uint32(j)+16)
*_i32(a,uint32(e)+8)=aa
*_i64(a,uint32(e))=aw
Fn11458(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn12654(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,J,f,n,o,K,p,q,r,s,t,L,N,g int32
var u,O,P,Q,R,S,h,T,U,c,v,V,W,X,b,Y int32
var Z,aa,w,ab,ac,x,y,z,ad,i,A,ae,e,af,B,ag int32
var ah,d,C,ai,aj,j,k,ak,D,al,am,l,an,E,ao,F int32
var ap,aq,ar,as int32
var at,au int64
G=m.G0
H=m.G4
if G-H<65536{goto g
}
I=m.G0
m.G0=I-32
*_i32(a,uint32(l0))=l1
J= *_i32(a,uint32(l1)+4)
f=l0+J
n=int32(*_u8(a,uint32(f)+8))
if n!=8{goto h
}
p=f
i:q= *_i32(a,uint32(p))
r= *_i32(a,uint32(l1)+8)
s=l0+r
t=int32(*_u8(a,uint32(s)+8))
if t==0{goto j
}
g=s
u=t
k:if u&255!=6{goto l
}
O= *_i32(a,uint32(g))
c=0
v=O
m:V= *_i32(a,uint32(l1)+12)
W= *_i32(a,uint32(q)+20)
X= *_i32(a,uint32(W)+20)
b=m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,q,v,3,0,l0+V)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if c==0{goto c
}
Z=int32(*_u8(a,uint32(c)+4))
if Z&64!=0{goto c
}
aa= *_i32(a,uint32(c))
w=aa-1
*_i32(a,uint32(c))=w
if w!=0{goto c
}
Fn11415(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
c:ac= *_i32(a,uint32(l1)+12)
if l0+ac!=b{goto n
}
ah=int32(*_u8(a,uint32(b)+8))
if ah!=10{goto a
}
d= *_i32(a,uint32(b))
C= *_i32(a,uint32(d))
if C==1{goto o
}
*_i32(a,uint32(d))=C-1
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
ak= *_i32(a,uint32(j)+12)
D= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=ak
*_i32(a,uint32(b))=k
if D&65280==0{goto a
}
al= *_i32(a,uint32(k))
*_i32(a,uint32(k))=al+1
a:am= *_i32(a,uint32(l1)+4)
l=l0+am
an=int32(*_u8(a,uint32(l)+9))
if an==0{goto d
}
E= *_i32(a,uint32(l))
ao= *_i32(a,uint32(E))
F=ao-1
*_i32(a,uint32(E))=F
if F!=0{goto d
}
ap= *_i32(a,uint32(l))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
d:ar= *_i32(a,uint32(l0))
as=m.G0
m.G0=as+32
return ar+28
g:base.Wasm_trap_unreachable()
for{}
l:h=Fn13649(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if h!=0{c=h
v=h
goto m
}
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=0
goto a
e:P= *_i32(a,uint32(l1)+8)
Q=int32(*_u8(a,uint32(l0+P)+8))
if Q==0{goto p
}
q:S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=1
goto a
h:if n!=10{goto e
}
o= *_i32(a,uint32(f))
K=int32(*_u8(a,uint32(o)+16))
if K!=8{goto e
}
p=o+8
goto i
j:Fn12090(m,r,l0)
a=m.M
L=m.ExcPending
if L==0{N=int32(*(*uint8)(unsafe.Add(a,_consts[124])))
g=28089048
u=N
goto k
}
b:return 0
p:Fn12086(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto q
n:x= *_i32(a,uint32(b)+8)
if x&65280==0{e=b
goto f
}
if x&255==10{goto r
}
i=b
s:A= *_i32(a,uint32(i))
ae= *_i32(a,uint32(A))
*_i32(a,uint32(A))=ae+1
e=i
f:at= *_i64(a,uint32(e))
af= *_i32(a,uint32(l1)+12)
B=l0+af
ag= *_i32(a,uint32(e)+8)
*_i32(a,uint32(B)+8)=ag
*_i64(a,uint32(B))=at
goto a
r:y= *_i32(a,uint32(b))
z=y+8
ad=int32(*_u8(a,uint32(y)+17))
if ad==0{e=z
goto f
}
i=z
goto s
o:au= *_i64(a,uint32(d)+8)
ai= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=ai
*_i64(a,uint32(b))=au
Fn11458(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto a
goto a
}
func Fn12735(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,f,s,R,S,t,u,T,U,V,W,v,w,x,X,Y int32
var y,Z,aa,z,ab,l,c,A,h,ac,B,ad,n,o,C,D int32
var E,i,F,j,G,ae,b,H,af,ag,e,ah,ai,p,aj,ak int32
var al,I,q,am,J,an,ao,K,L,ap,aq,ar,N,as,k,g int32
var at,O,au,av,aw,r,ax,P,ay,az,aA,aB,d int32
_,_=R,an
Q=m.G0
f=Q-16
m.G0=f
*_i32(a,uint32(l0))=l1
s= *(*int32)(unsafe.Add(a,_consts[25]))
if s==0{goto h
}
W= *_i32(a,uint32(l0)+40)
v= *_i32(a,uint32(l1)+16)
w= *_i32(a,uint32(W+v&-2))
if w==0{goto i
}
l=s
c=w
A=v
j:h= *_i32(a,uint32(l)+16)
if c!=h{goto k
}
b=l
l:H=0
*(*int32)(unsafe.Add(a,_consts[25]))=H
af=int32(*_u8(a,uint32(l1)+27))
if af==H{goto m
}
*_i32(a,uint32(f)+8)=776
*_i32(a,uint32(f))=b
ag= *_i32(a,uint32(l1)+12)
e=l0+ag
ah=int32(*_u8(a,uint32(e)+9))
if ah==0{r=e
goto e
}
ai=int32(*_u8(a,uint32(e)+8))
if ai!=10{k=e
goto f
}
p= *_i32(a,uint32(e))
aj= *_i32(a,uint32(p)+24)
if aj==0{goto n
}
Fn12093(m,e,f,2,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:aB= *_i32(a,uint32(l0))
d=aB+28
c:m.G0=f+16
return d
h:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[125]))
t=S-1
*(*int32)(unsafe.Add(a,_consts[125]))=t
u= *_i32(a,uint32(l1)+8)
if t==0{goto o
}
p:T=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
if T!=1{d=u
goto c
}
U=Fn12112(m,l0,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=U
goto c
o: *(*int32)(unsafe.Add(a,_consts[125]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
a:return 0
i:x= *_i32(a,uint32(l1)+4)
X= *_i32(a,uint32(x))
Y= *_i32(a,uint32(x)+16)
y=Fn12039(m,X,Y,384)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+40)
z= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(aa+z&-2))=y
ab= *(*int32)(unsafe.Add(a,_consts[25]))
l=ab
c=y
A=z
goto j
m:ax= *_i32(a,uint32(b))
P=ax-1
*_i32(a,uint32(b))=P
if P==0{goto q
}
az= *_i32(a,uint32(b)+4)
if az&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
e: *_i32(a,uint32(r)+8)=776
*_i32(a,uint32(r))=b
goto b
f: *_i32(a,uint32(k)+8)=776
g= *_i32(a,uint32(k))
*_i32(a,uint32(k))=b
at= *_i32(a,uint32(g))
O=at-1
*_i32(a,uint32(g))=O
if O==0{goto r
}
av= *_i32(a,uint32(g)+4)
if av&-1008!=0{goto b
}
Fn13207(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
n:N=p+8
as=int32(*_u8(a,uint32(p)+17))
if as==0{r=N
goto e
}
k=N
goto f
g:if I&1!=0{goto s
}
an=27830836
ao= *(*int32)(unsafe.Add(a,_consts[125]))
K=ao-1
*(*int32)(unsafe.Add(a,_consts[125]))=K
L= *_i32(a,uint32(l1)+8)
if K==0{goto t
}
u:ap=int32(*(*uint8)(unsafe.Add(a,_consts[126])))
if ap!=1{d=L
goto c
}
aq=Fn12112(m,l0,L)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=aq
goto c
v:al= *_i32(a,uint32(l1)+16)
I=al
goto g
k:if c==0{I=A
goto g
}
ac=int32(*_u8(a,uint32(c)+16))
if ac&1!=0{goto w
}
E=h
x:i= *_i32(a,uint32(E)+8)
F=base.B2i32(i==c)
if i==c{j=F
goto d
}
if i!=0{E=i
goto x
}
j=F
d:G=j
y:if G==0{goto v
}
ae= *(*int32)(unsafe.Add(a,_consts[25]))
b=ae
goto l
w:B= *_i32(a,uint32(h)+312)
if B==0{goto z
}
ad= *_i32(a,uint32(h)+328)
n=ad
o=B-1
A:C= *_i32(a,uint32(n))
D=base.B2i32(C==c)
if C==c{j=D
goto d
}
if o!=0{n=n+4
o=o-1
goto A
}
j=D
goto d
z:G=0
goto y
s:q= *_i32(a,uint32(l0))
am=int32(*_u8(a,uint32(q)+24))
if am==149{d=q
goto c
}
*(*int32)(unsafe.Add(a,_consts[127]))=q
J=28089832
*_i32(a,uint32(l0))=J
d=J
goto c
t: *(*int32)(unsafe.Add(a,_consts[125]))=65536
m.Gophper.Yield(m)
a=m.M
goto u
r:Fn13802(m,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
q:Fn13596(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
goto b
}
func Fn12765(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,d,O,P,j,r,s,Q,f,g,k,t,u,v int32
var w,x,y,R,S,T,U,V,W,z,X,Y,A,Z,aa,B int32
var h,C,ab,ac,ad,b,ae,af,ag,ah,ai,aj,ak,l,al,am int32
var D,an,ao,n,ap,E,o,i,aq,F,ar,as,G,H,I,p int32
var at,q,au,av,c,J,aw,e int32
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
d=N-16
m.G0=d
*_i32(a,uint32(l0))=l1
O= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(l1)+8)
j=l0+P
r=int32(*_u8(a,uint32(j)+8))
if r!=6{goto h
}
f=j
i:g=l0+O
k=int32(*_u8(a,uint32(g)+8))
if k==8{B=g
goto d
}
if k==10{goto j
}
x=k
y=g
k:if x!=0{A=y
goto e
}
Fn12084(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[25]))
if S==0{A=28089048
goto e
}
T= *_i32(a,uint32(l0))
e=T
b:m.G0=d+16
return e
g:base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(B))
*_i32(a,uint32(d)+12)=h
C= *_i32(a,uint32(h)+16)
ab= *_i32(a,uint32(f))
ac= *_i32(a,uint32(h)+20)
ad= *_i32(a,uint32(ac)+60)
b=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,d+12,ab,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if b==0{goto l
}
ak=int32(*_u8(a,uint32(b)))
if ak!=2{goto f
}
l= *_i32(a,uint32(b)+36)
if l&1!=0{goto m
}
D=l
n:if D!=0{goto f
}
Fn12102(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:ao=int32(*_u8(a,uint32(b)+4))
if ao&16!=0{goto o
}
n= *_i32(a,uint32(d)+12)
ap= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ap+1
E=n
o=2097928
p:i= *_i32(a,uint32(l1)+16)
aq= *_i32(a,uint32(b)+44)
F=i+aq+3
ar=int32(*_u8(a,uint32(b)))
if ar!=1{goto q
}
I=F
r:p=I<<4
at= *(*int32)(unsafe.Add(a,_consts[128]))
q= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(at-q)<uint32(p){goto s
}
*(*int32)(unsafe.Add(a,_consts[129]))=q+p
c=q
J=o
t: *_i32(a,uint32(c)+28)=i
*_i32(a,uint32(c)+24)=J
*_i32(a,uint32(c)+16)=E
*_i32(a,uint32(c)+12)=b
aw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(c)+32)=aw
e=l1+28
goto b
e:Fn12754(m,A,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0))
e=aa
goto b
c:z=0
Fn13876(m,z,8850268,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
e=Y
goto b
u:Fn12086(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[25]))
if V==0{goto c
}
W= *_i32(a,uint32(l0))
e=W
goto b
h:switch r{case 0:goto u
default:goto c
case 10:}
s= *_i32(a,uint32(j))
Q=int32(*_u8(a,uint32(s)+16))
if Q!=6{goto c
}
f=s+8
goto i
j:t= *_i32(a,uint32(g))
u=8
v=t+u
w=int32(*_u8(a,uint32(t)+16))
if w==u{B=v
goto d
}
x=w
y=v
goto k
a:return 0
l:af= *(*int32)(unsafe.Add(a,_consts[25]))
if af==0{goto v
}
w:aj= *_i32(a,uint32(l0))
e=aj
goto b
v:ag= *_i32(a,uint32(h)+16)
ah= *_i32(a,uint32(f))
Fn12076(m,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto w
m:al= *(*int32)(unsafe.Add(a,_consts[62]))
am= *_i32(a,uint32(al+l))
D=am
goto n
o: *_i32(a,uint32(d)+12)=C
E=C
o=0
goto p
q:as= *_i32(a,uint32(b)+60)
G= *_i32(a,uint32(b)+20)
if uint32(G)<uint32(i){goto x
}
H=i
y:I=as+F-H
goto r
x:H=G
goto y
s:au=Fn12045(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=au
J=o|262144
goto t
}
func Fn12771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U,V,W,k,X,v,Y,Z,l,aa,w,ab,x,ac,ad int32
var ae,y,af,c,z,ag,ah,ai,aj,b,ak,al,am,an,n,ao int32
var A,ap,B,aq,ar,as,at,o,au,av,C,aw,ax,p,ay,D int32
var az,E,aA,aB,aC,aD,F,G,e,aE,H,aF,q,r,I,J int32
var K,f,L,g,N,aG,s,h,i,aH,O,aI,aJ,P,Q,R int32
var t,aK,u,aL,aM,d,S,aN,aO,aP,j,aQ int32
T=m.G0
U=m.G4
if T-U<65536{goto j
}
V=m.G0
m.G0=V-32
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+8)
k=l0+W
X=int32(*_u8(a,uint32(k)+8))
if X!=6{goto k
}
y= *_i32(a,uint32(k))
af= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0+af))
z= *_i32(a,uint32(c)+300)
if z!=0{goto l
}
ai=Fn13580(m,c,y,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b=ai
m:if b==0{goto n
}
at=int32(*_u8(a,uint32(b)))
if at!=2{goto d
}
o= *_i32(a,uint32(b)+36)
if o&1!=0{goto o
}
C=o
p:if C!=0{goto d
}
Fn12102(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:ax= *_i32(a,uint32(l1)+8)
p=l0+ax
ay=int32(*_u8(a,uint32(p)+9))
if ay==0{goto e
}
D= *_i32(a,uint32(p))
az= *_i32(a,uint32(D))
E=az-1
*_i32(a,uint32(D))=E
if E!=0{goto e
}
aA= *_i32(a,uint32(p))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:aC=int32(*_u8(a,uint32(b)+4))
if aC&16!=0{s=c
h=0
goto f
}
aD=int32(*_u8(a,uint32(l0)+24))
if aD!=8{goto g
}
F=776
G= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(G)+16)
if c==e{goto q
}
aE=int32(*_u8(a,uint32(c)+16))
if aE&1!=0{goto r
}
K=e
s:f= *_i32(a,uint32(K)+8)
L=base.B2i32(f==c)
if f==c{g=L
goto b
}
if f!=0{K=f
goto s
}
g=L
b:N=g
t:if N==0{goto g
}
aG= *_i32(a,uint32(l0)+16)
s=aG
h=F
f:i= *_i32(a,uint32(l1)+16)
aH= *_i32(a,uint32(b)+44)
O=i+aH+3
aI=int32(*_u8(a,uint32(b)))
if aI!=1{goto u
}
R=O
v:t=R<<4
aK= *(*int32)(unsafe.Add(a,_consts[128]))
u= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(aK-u)<uint32(t){goto w
}
*(*int32)(unsafe.Add(a,_consts[129]))=u+t
d=u
S=h
x: *_i32(a,uint32(d)+28)=i
*_i32(a,uint32(d)+24)=S
*_i32(a,uint32(d)+16)=s
*_i32(a,uint32(d)+12)=b
aN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=aN
j=l1+28
c:aQ=m.G0
m.G0=aQ+32
return j
j:base.Wasm_trap_unreachable()
for{}
k:v=0
Fn13876(m,v,8850268,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1)+8)
l=l0+Z
aa=int32(*_u8(a,uint32(l)+9))
if aa==0{goto h
}
w= *_i32(a,uint32(l))
ab= *_i32(a,uint32(w))
x=ab-1
*_i32(a,uint32(w))=x
if x!=0{goto h
}
ac= *_i32(a,uint32(l))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h:ae= *_i32(a,uint32(l0))
j=ae
goto c
a:return 0
l:ag=m.T0[z].(func(*base.Module,int32,int32)int32)(m,c,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b=ag
goto m
n:ak= *(*int32)(unsafe.Add(a,_consts[25]))
if ak==0{goto y
}
z:an= *_i32(a,uint32(l1)+8)
n=l0+an
ao=int32(*_u8(a,uint32(n)+9))
if ao==0{goto i
}
A= *_i32(a,uint32(n))
ap= *_i32(a,uint32(A))
B=ap-1
*_i32(a,uint32(A))=B
if B!=0{goto i
}
aq= *_i32(a,uint32(n))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i:as= *_i32(a,uint32(l0))
j=as
goto c
y:al= *_i32(a,uint32(k))
Fn12076(m,c,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
o:au= *(*int32)(unsafe.Add(a,_consts[62]))
av= *_i32(a,uint32(au+o))
C=av
goto p
g:Fn12077(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0))
j=aP
goto c
q:s=G
h=F
goto f
r:H= *_i32(a,uint32(e)+312)
if H==0{goto A
}
aF= *_i32(a,uint32(e)+328)
q=aF
r=H-1
B:I= *_i32(a,uint32(q))
J=base.B2i32(I==c)
if I==c{g=J
goto b
}
if r!=0{q=q+4
r=r-1
goto B
}
g=J
goto b
A:N=0
goto t
u:aJ= *_i32(a,uint32(b)+60)
P= *_i32(a,uint32(b)+20)
if uint32(P)<uint32(i){goto C
}
Q=i
D:R=aJ+O-Q
goto v
C:Q=P
goto D
w:aL=Fn12045(m,t)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d=aL
S=h|262144
goto x
}
func Fn13663(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,c,X,Y,q,r,Z,aa,ab,ac,g,s int32
var h,t,i,b,d,u,e,v,w,j,x,y,z,A,B,C int64
var ad,D,E,f,k,l,n,F,G,H,I,J,ae,K,o,L int64
var p,N,O,P int64
var Q,af,ag,R,S,ah,T,ai,U,aj,V,ak float64
W=m.G0
c=W-32
m.G0=c
X=int32(*_u8(a,uint32(l2)+8))
Y=int32(*_u8(a,uint32(l1)+8))
q=X|Y<<4&240
if q!=68{goto g
}
h= *_i64(a,uint32(l2))
if 0<=h{goto h
}
N= *_i64(a,uint32(l1))
if N==0{goto i
}
j:ag=Fn37887(m,base.F64_convert_i64_s(N),base.F64_convert_i64_s(h))
a=m.M
*_f64(a,uint32(l0))=ag
a:g=5
b: *_i32(a,uint32(l0)+8)=g
s=0
k:m.G0=c+32
return s
l:V=base.F64_convert_i64_s(b)
ak=Fn37887(m,base.F64_mul(V,V),base.F64_convert_i64_u(J))
a=m.M
*_f64(a,uint32(l0))=base.F64_mul(ak,base.F64_convert_i64_s(d))
goto a
m: *_i64(a,uint32(l0))=0
g=4
goto b
n:P= *_i64(a,uint32(l2))
U= *_f64(a,uint32(l1))
if base.F64_ne(U,float64(0))!=0{goto d
}
if 0<=P{goto d
}
Fn13870(m,8192,9041459,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
d:aj=Fn37887(m,U,base.F64_convert_i64_s(P))
a=m.M
*_f64(a,uint32(l0))=aj
goto a
o:T= *_f64(a,uint32(l2))
O= *_i64(a,uint32(l1))
if O!=0{goto e
}
if base.F64_lt(T,float64(0))==0{goto e
}
Fn13870(m,8192,9041459,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
e:ai=Fn37887(m,base.F64_convert_i64_s(O),T)
a=m.M
*_f64(a,uint32(l0))=ai
goto a
p:R= *_f64(a,uint32(l2))
S= *_f64(a,uint32(l1))
if base.F64_ne(S,float64(0))!=0{goto f
}
if base.F64_lt(R,float64(0))==0{goto f
}
Fn13870(m,8192,9041459,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
f:ah=Fn37887(m,S,R)
a=m.M
*_f64(a,uint32(l0))=ah
goto a
g:switch q-69{case 0:goto o
default:s= -1
goto k
case 15:goto n
case 16:goto p
}
h:if h==0{goto q
}
t= *_i64(a,uint32(l1))
if t==0{goto m
}
i=h
b=t
d=1
r:if base.I32_wrap_i64(i&1)!=0{goto s
}
E=b*(b>>63)
f=32
k=int64(uint64(b)>>(uint(f)%64))
l=4294967295
n=b&l
F=n*n
G=n*k
H=int64(uint64(F)>>(uint(f)%64))+G
I=G+H&l
*_i64(a,uint32(c)+8)=E+E+k*k+int64(uint64(H)>>(uint(f)%64))+int64(uint64(I)>>(uint(f)%64))
*_i64(a,uint32(c))=F&l|I<<(uint(f)%64)
J=int64(uint64(i)>>1)
ae= *_i64(a,uint32(c)+8)
K= *_i64(a,uint32(c))
if ae!=K>>63{goto l
}
o=J
L=K
p=d
t:if 0<o{i=o
b=L
d=p
goto r
}
*_i64(a,uint32(l0))=p
g=4
goto b
q: *_i64(a,uint32(l0))=1
g=4
goto b
s:r=c+16
u=63
e=32
v=int64(uint64(b)>>(uint(e)%64))
w=int64(uint64(d)>>(uint(e)%64))
j=4294967295
x=b&j
y=d&j
z=x*y
A=int64(uint64(z)>>(uint(e)%64))+x*w
B=y*v+A&j
*_i64(a,uint32(r)+8)=d*(b>>(uint(u)%64))+d>>(uint(u)%64)*b+v*w+int64(uint64(A)>>(uint(e)%64))+int64(uint64(B)>>(uint(e)%64))
*_i64(a,uint32(r))=z&j|B<<(uint(e)%64)
C=i-1
ad= *_i64(a,uint32(c)+24)
D= *_i64(a,uint32(c)+16)
if ad!=D>>63{Q=base.F64_convert_i64_s(b)
af=Fn37887(m,Q,base.F64_convert_i64_u(C))
a=m.M
*_f64(a,uint32(l0))=base.F64_mul(af,base.F64_mul(Q,base.F64_convert_i64_s(d)))
goto a
}
o=C
L=b
p=D
goto t
i:Fn13870(m,8192,9041459,0)
a=m.M
Z=m.ExcPending
if Z==0{goto j
}
c:return 0
}
func Fn13773(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var l,n,C,D,E,F,G,H,I,J,e,o,c,K,p,L int64
var q,N,r,O,s,P,t,Q,u,R,v int64
var b,w,x,y,z,f,d,A,g,h,i,j,k,B int32
l=5381
if 8<=uint32(l1){goto g
}
d=l0
A=l1
c=l
h:switch A-1{case 0:B=d
u=c
goto a
case 1:k=d
t=c
goto b
case 2:j=d
s=c
goto c
case 3:i=d
r=c
goto d
case 4:h=d
q=c
goto e
case 5:g=d
p=c
goto f
case 6:goto i
default:v=c
}
j:return v|int64(-9223372036854775807-1)
g:b=l0
w=l1
n=l
k:x=7
C=int64(*_i8(a,uint32(b+x)))
D=int64(*_i8(a,uint32(b+6)))
E=int64(*_i8(a,uint32(b+5)))
F=int64(*_i8(a,uint32(b+4)))
G=int64(*_i8(a,uint32(b+3)))
H=int64(*_i8(a,uint32(b+2)))
I=int64(*_i8(a,uint32(b+1)))
J=int64(*_i8(a,uint32(b)))
e=33
o=C+(D+(E+(F+(G+(H+(I+(J+n*e)*e)*e)*e)*e)*e)*e)*e
y=8
z=b+y
f=w-y
if uint32(x)<uint32(f){b=z
w=f
n=o
goto k
}
d=z
A=f
c=o
goto h
a:R=int64(*_i8(a,uint32(B)))
v=R+u*33
goto j
b:Q=int64(*_i8(a,uint32(k)))
B=k+1
u=Q+t*33
goto a
c:P=int64(*_i8(a,uint32(j)))
k=j+1
t=P+s*33
goto b
d:O=int64(*_i8(a,uint32(i)))
j=i+1
s=O+r*33
goto c
e:N=int64(*_i8(a,uint32(h)))
i=h+1
r=N+q*33
goto d
f:L=int64(*_i8(a,uint32(g)))
h=g+1
q=L+p*33
goto e
i:K=int64(*_i8(a,uint32(d)))
g=d+1
p=K+c*33
goto f
}
func Fn14282(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,an,d,B,e,s,i,C,t,k,D,g,E,F,j,l int32
var G,H,I,J,K,b,c,L,N,O,P,ao,Q,ap,aq,ar int32
var R,S,f,n,u,T,o,as,at,au,av,h,U,V,W,aw int32
var v,w,X,x,ax,Y,Z,ay,az,aa,aA,aB,ab,ac,ad,ae int32
var af,ag,aC,y,z,ah,A,aD,ai,aj,aE,aF,ak,aG,aH,p int32
var q,al,aI,aJ,aK,aL,aM,aN,am int32
_,_,_,_=ay,aE,aJ,aM
r=0
an=m.G0
d=an-32
m.G0=d
B=Fn37997(m,l0)
a=m.M
if B==r{am=r
goto h
}
e=l0
s=r
i=B
i:C=d+28
if i==0{goto j
}
t=int32(*_u8(a,uint32(e)))
k=base.I32_extend8_s(t)
if 0<=k{goto k
}
D=k+62
if uint32(D&255)<30{g=2
goto e
}
if k&-16== -32{g=3
goto e
}
if uint32((k+11)&255)<251{goto l
}
g=4
e:if i==1{goto m
}
E=int32(*_u8(a,uint32(e)+1))
if E&192!=128{goto n
}
F=int32(base.Ui32(int32(127))>>(uint(g)%32))&t
j=E&63|F<<6
switch g-3{case 0:goto o
case 1:goto p
default:}
c:if 30<=uint32(D&255){goto q
}
K=j
r: *_i32(a,uint32(C))=K
b=g
a:if b<=0{goto s
}
c= *_i32(a,uint32(d)+28)
if c== -1{n=b
goto f
}
if uint32(c)<=254{goto t
}
if uint32(c&-65538)<=65533{goto u
}
S=65534
if c&S==S{goto v
}
if c&-131072==131072{goto w
}
f=base.B2i32(uint32(c-917631)<4294967201)&base.B2i32(uint32(c-917999)<4294967057)&base.B2i32(c!=917505)
b:if 0<=f{goto x
}
n=b
f:u=0
T=s
y:o=int32(*_u8(a,uint32(e+u)))
if base.B2i32(32<=uint32(o))&base.B2i32(o!=127)==0{goto z
}
*_i32(a,uint32(d)+16)=o
au=Fn37958(m,d+20,8,8707448,d+16)
a=m.M
av=m.ExcPending
if av!=0{goto d
}
h=au
A:if l1!=0{goto B
}
C:ab=h+T
ac=u+1
if n!=ac{u=ac
T=ab
goto y
}
p=n
q=ab
g:al=i-p
if al!=0{e=e+p
s=q
i=al
goto i
}
am=q
h:m.G0=d+32
return am
D:aL= *(*int32)(unsafe.Add(a,_consts[130]))
aM=Fn37951(m,9722571,24,1,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
E:aI= *(*int32)(unsafe.Add(a,_consts[130]))
aJ=Fn37951(m,9722571,24,1,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
F:goto E
x:ad=f+s
if l1==0{p=b
q=ad
goto g
}
ae= *(*int32)(unsafe.Add(a,_consts[131]))
af= *(*int32)(unsafe.Add(a,_consts[132]))
ag=b+af+1
aC= *(*int32)(unsafe.Add(a,_consts[133]))
if uint32(aC)<uint32(ag){goto G
}
ai=ae
aj=af
H:if b!=0{goto I
}
J:aE=28158628
aF= *(*int32)(unsafe.Add(a,_consts[132]))
ak=aF+b
*(*int32)(unsafe.Add(a,_consts[132]))=ak
aG= *(*int32)(unsafe.Add(a,_consts[131]))
aH=0
*_u8(a,uint32(aG+ak))=uint8(aH)
p=b
q=ad
goto g
j:b=0
goto a
k: *_i32(a,uint32(C))=t
b=1
goto a
l:b=0
goto a
m:b= -1
goto a
n:b=0
goto a
o:if uint32(j)<32{goto K
}
if 13<uint32(F){goto c
}
if uint32(j)<=863{goto c
}
b=0
goto a
p:if 4294967040<=uint32(j-272){goto c
}
b=0
goto a
K:b=0
goto a
q:l=2
G=j
L:if i==l{goto M
}
H=int32(*_u8(a,uint32(e+l)))
if H&192!=128{goto N
}
I=H&63|G<<6
J=l+1
if g!=J{l=J
G=I
goto L
}
K=I
goto r
M:b= -1
goto a
N:b=0
goto a
s: *_i32(a,uint32(d)+28)= -1
n=1
goto f
t:if c!=0{goto O
}
L=0
P:if 32<uint32((c+1)&127){goto Q
}
N=L
R:f=N
goto b
O:L= -1
goto P
Q:N=1
goto R
u:O=int32(1)<<(uint(c&7)%32)
P=c>>8
ao=int32(*_u8(a,uint32(P)+uint32(_consts[134])))
Q=int32(uint32(c)>>3)&31
ap=int32(*_u8(a,uint32(ao<<5|Q)+uint32(_consts[134])))
if O&ap!=0{goto S
}
aq=int32(*_u8(a,uint32(P)+uint32(_consts[135])))
ar=int32(*_u8(a,uint32(aq<<5|Q)+uint32(_consts[135])))
if O&ar!=0{goto T
}
R=1
U:f=R
goto b
S:f=0
goto b
T:R=2
goto U
v:f= -1
goto b
w:f=2
goto b
z: *_i32(a,uint32(d))=o^64
as=Fn37958(m,d+20,8,9135875,d)
a=m.M
at=m.ExcPending
if at==0{h=as
goto A
}
d:return 0
B:U= *(*int32)(unsafe.Add(a,_consts[131]))
V= *(*int32)(unsafe.Add(a,_consts[132]))
W=h+V+1
aw= *(*int32)(unsafe.Add(a,_consts[133]))
if uint32(aw)<uint32(W){goto V
}
Y=U
Z=V
W:if h!=0{goto X
}
Y:ay=28158628
az= *(*int32)(unsafe.Add(a,_consts[132]))
aa=az+h
*(*int32)(unsafe.Add(a,_consts[132]))=aa
aA= *(*int32)(unsafe.Add(a,_consts[131]))
aB=0
*_u8(a,uint32(aA+aa))=uint8(aB)
goto C
V:v=1
w=W<<(uint(v)%32)
*(*int32)(unsafe.Add(a,_consts[133]))=w
if uint32(w)<=uint32(v){goto Z
}
X=w
aa:x=Fn38025(m,U,X)
a=m.M
if x==0{goto F
}
*(*int32)(unsafe.Add(a,_consts[131]))=x
ax= *(*int32)(unsafe.Add(a,_consts[132]))
Y=x
Z=ax
goto W
Z:X=v
goto aa
X:base.MemoryCopy(m,Y+Z,d+20,h)
goto Y
G:y=1
z=ag<<(uint(y)%32)
*(*int32)(unsafe.Add(a,_consts[133]))=z
if uint32(z)<=uint32(y){goto ab
}
ah=z
ac:A=Fn38025(m,ae,ah)
a=m.M
if A==0{goto D
}
*(*int32)(unsafe.Add(a,_consts[131]))=A
aD= *(*int32)(unsafe.Add(a,_consts[132]))
ai=A
aj=aD
goto H
ab:ah=y
goto ac
I:base.MemoryCopy(m,ai+aj,e,b)
goto J
}
func Fn14990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,j,k,S,u,v,w,T,U,V,W,x,X,y,Y,Z int32
var i,l,z,c,b,A,n,o,B,C,f,d,D,E,F,G int32
var H,p,q,I,J,e,g,K,L,N,O,r,P,s,t,aa int32
var Q,R int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int64
h=l0+l3
if uint32(l3)<=7{if l3==0{}else{j=l0
k=l2
for{S=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(j))=uint8(S)
u=1
v=j+u
if uint32(v)<uint32(h){j=v
k=k+u
continue
}
break
break
}
}
}else{w=l0-l2
if uint32(w)<=7{T=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0))=uint8(T)
U=int32(*_u8(a,uint32(l2)+1))
*_u8(a,uint32(l0)+1)=uint8(U)
V=int32(*_u8(a,uint32(l2)+2))
*_u8(a,uint32(l0)+2)=uint8(V)
W=int32(*_u8(a,uint32(l2)+3))
*_u8(a,uint32(l0)+3)=uint8(W)
x=w<<2
X= *_i32(a,uint32(x)+uint32(_consts[136]))
y=l2+X
Y= *_i32(a,uint32(y))
*_i32(a,uint32(l0)+4)=Y
Z= *_i32(a,uint32(x)+uint32(_consts[137]))
i=y-Z
}else{ab= *_i64(a,uint32(l2))
*_i64(a,uint32(l0))=ab
i=l2
}
l=8
z=l3-l
c=i+l
b=l0+l
if uint32(h)<=uint32(l1){A=b+z
if b-c<=15{n=b
o=c
for{ac= *_i64(a,uint32(o))
*_i64(a,uint32(n))=ac
B=8
C=n+B
if uint32(C)<uint32(A){n=C
o=o+B
continue
}
break
break
}
}else{ad= *_i64(a,uint32(c))
ae= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=ae
*_i64(a,uint32(b))=ad
if uint32(z)<17{}else{f=i+40
d=l0+24
for{D=16
E=f-D
af= *_i64(a,uint32(E))
ag= *_i64(a,uint32(E)+8)
*_i64(a,uint32(d)+8)=ag
*_i64(a,uint32(d))=af
ah= *_i64(a,uint32(f))
ai= *_i64(a,uint32(f)+8)
*_i64(a,uint32(d+24))=ai
*_i64(a,uint32(d+D))=ah
F=32
G=d+F
if uint32(G)<uint32(A){f=f+F
d=G
continue
}
break
break
}
}
}
}else{if uint32(l1)<uint32(b){r=b
P=c
}else{H=l1-b
if b-c<=15{p=b
q=c
for{aj= *_i64(a,uint32(q))
*_i64(a,uint32(p))=aj
I=8
J=p+I
if uint32(J)<uint32(l1){p=J
q=q+I
continue
}
break
break
}
}else{ak= *_i64(a,uint32(c))
al= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=al
*_i64(a,uint32(b))=ak
if uint32(H)<17{}else{e=l0+24
g=i+40
for{K=16
L=g-K
am= *_i64(a,uint32(L))
an= *_i64(a,uint32(L)+8)
*_i64(a,uint32(e)+8)=an
*_i64(a,uint32(e))=am
ao= *_i64(a,uint32(g))
ap= *_i64(a,uint32(g)+8)
*_i64(a,uint32(e+24))=ap
*_i64(a,uint32(e+K))=ao
N=32
O=e+N
if uint32(O)<uint32(l1){e=O
g=g+N
continue
}
break
break
}
}
}
r=l1
P=c+H
}
if uint32(h)<=uint32(r){}else{s=r
t=P
for{aa=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(aa)
Q=1
R=s+Q
if uint32(R)<uint32(h){s=R
t=t+Q
continue
}
break
break
}
}
}
}
return
}
func Fn15207(m*base.Module,l0 int32)int32{a:=m.M
var aa,f,L,u,A,ab,ac,b,h,ad,d,n,ae,B,C,D int32
var q,af,ag,ah,ai,v,w,g,i,N,aj,O,ak,al,am,E int32
var an,P,ao,x,ap,aq,ar,c,o,r,j,as,at,au,Q,R int32
var F,av,S,aw,ax,ay,az,s,T,e,p,aA,G,H,I,t int32
var aB,aC,aD,aE,y,z,J,k,U,aF,V,aG,aH,aI,W,aJ int32
var aK,X,K,aL,Y,Z,aM,aN,l int32
_,_=ae,aA
aa=m.G0
f=aa-128
m.G0=f
L= *_i32(a,uint32(l0)+360)
if L&524288!=0{goto k
}
u=50000
l:A=int32(uint32(L)>>17)&1
ab=Fn15284(m,l0,f+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=ab
h=0
m:ad=Fn15205(m,b,A)
a=m.M
if ad==0{goto n
}
if b<=127{goto o
}
d=f+16+h
n=0
if d==n{v=n
goto c
}
if b<0{v=n
goto c
}
if 128<=uint32(b){goto p
}
*_u8(a,uint32(d))=uint8(b)
v=1
c:w=v
d:g=w+h
q:i= *_i32(a,uint32(l0)+36)
N= *_i32(a,uint32(i)+16)
aj=int32(*_u8(a,uint32(N)))
if aj==10{goto r
}
al= *_i32(a,uint32(i)+32)
*_i32(a,uint32(i)+32)=al+1
s:am= *_i32(a,uint32(f)+12)
*_i32(a,uint32(i)+16)=N+am
E=Fn15284(m,l0,f+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if g<100{b=E
h=g
goto m
}
P=g<<1
ao= *(*int32)(unsafe.Add(a,_consts[138]))
x=m.T0[ao].(func(*base.Module,int32)int32)(m,P)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if x==0{goto t
}
if g!=0{goto u
}
v:ar=Fn15205(m,E,A)
a=m.M
if ar==0{goto w
}
c=E
o=g
r=x
j=P
x:if o+10<=j{goto y
}
if uint32(u)<=uint32(j){goto z
}
Q=1
R=int32(uint32(j+Q)>>(uint(Q)%32))
if u-R<j{goto A
}
F=R+j
B:av= *(*int32)(unsafe.Add(a,_consts[139]))
S=m.T0[av].(func(*base.Module,int32,int32)int32)(m,r,F)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if S!=0{s=S
T=F
goto g
}
Fn15273(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[ay].(func(*base.Module,int32))(m,r)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
l=0
b:m.G0=f+128
return l
k:u=10000000
goto l
a:return 0
n:Y=0
if h==Y{l=Y
goto b
}
Z=Fn15577(m,f+16,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if Z!=0{l=Z
goto b
}
Fn15273(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
l=0
goto b
o: *_u8(a,uint32(f+16+h))=uint8(b)
g=h+1
goto q
p:ae=base.B2i32(uint32(b)<2048)
if uint32(b)<2048{goto C
}
if uint32(b)<65536{goto D
}
if 1114111<uint32(b){v=n
goto c
}
B=1
C=240
D=18
q=12
h:af=C|int32(uint32(b)>>(uint(D)%32))
*_u8(a,uint32(d))=uint8(af)
ag=int32(uint32(b)>>(uint(q)%32))&63|128
*_u8(a,uint32(d)+1)=uint8(ag)
if uint32(b)<2048{goto E
}
ah=int32(uint32(b)>>(uint(q-6)%32))&63|128
*_u8(a,uint32(d)+2)=uint8(ah)
if B==0{goto F
}
ai=int32(uint32(b)>>(uint(q-12)%32))&63|128
*_u8(a,uint32(d)+3)=uint8(ai)
w=d+4-d
goto d
C:B=n
C=192
D=6
q=0
goto h
D:B=n
C=224
D=12
q=6
goto h
E:w=d+2-d
goto d
F:w=d+3-d
goto d
r:O=1
*_i32(a,uint32(i)+32)=O
ak= *_i32(a,uint32(i)+28)
*_i32(a,uint32(i)+28)=ak+O
goto s
t:Fn15273(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l=0
goto b
u:base.MemoryCopy(m,x,f+16,g)
goto v
i:aL=0
*_u8(a,uint32(X+K))=uint8(aL)
l=K
goto b
w:X=g
K=x
goto i
G:X=J
K=s
goto i
g:if c<=127{goto H
}
e=o+s
p=0
if e==p{y=p
goto e
}
if c<0{y=p
goto e
}
if 128<=uint32(c){goto I
}
*_u8(a,uint32(e))=uint8(c)
y=1
e:z=y
f:J=z+o
J:k= *_i32(a,uint32(l0)+36)
U= *_i32(a,uint32(k)+16)
aF=int32(*_u8(a,uint32(U)))
if aF==10{goto K
}
aH= *_i32(a,uint32(k)+32)
*_i32(a,uint32(k)+32)=aH+1
L:aI= *_i32(a,uint32(f)+12)
*_i32(a,uint32(k)+16)=U+aI
W=Fn15284(m,l0,f+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn15205(m,W,A)
a=m.M
if aK!=0{c=W
o=J
r=s
j=T
goto x
}
goto G
y:s=r
T=j
goto g
z:Fn15278(m,l0,110,8763965)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[at].(func(*base.Module,int32))(m,r)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=0
goto b
A:F=u
goto B
H: *_u8(a,uint32(o+s))=uint8(c)
J=o+1
goto J
I:aA=base.B2i32(uint32(c)<2048)
if uint32(c)<2048{goto M
}
if uint32(c)<65536{goto N
}
if 1114111<uint32(c){y=p
goto e
}
G=1
H=240
I=18
t=12
j:aB=H|int32(uint32(c)>>(uint(I)%32))
*_u8(a,uint32(e))=uint8(aB)
aC=int32(uint32(c)>>(uint(t)%32))&63|128
*_u8(a,uint32(e)+1)=uint8(aC)
if uint32(c)<2048{goto O
}
aD=int32(uint32(c)>>(uint(t-6)%32))&63|128
*_u8(a,uint32(e)+2)=uint8(aD)
if G==0{goto P
}
aE=int32(uint32(c)>>(uint(t-12)%32))&63|128
*_u8(a,uint32(e)+3)=uint8(aE)
z=e+4-e
goto f
M:G=p
H=192
I=6
t=0
goto j
N:G=p
H=224
I=12
t=6
goto j
O:z=e+2-e
goto f
P:z=e+3-e
goto f
K:V=1
*_i32(a,uint32(k)+32)=V
aG= *_i32(a,uint32(k)+28)
*_i32(a,uint32(k)+28)=aG+V
goto L
}
func Fn15899(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var z,b,A,B,n,C,D,E,F,G,e,h,H,i,j,o int32
var I,c,J,K,L,N,p,O,P,Q,R,S,f,q,r,T int32
var U,V,W,X,Y,s,Z,aa,ab,t,ac,ad,k,l,ae,af int32
var ag,ah,ai,u,aj,v,ak,w,al,am,an,d,x,ao,g,ap int32
var y,aq,ar int32
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(b)+12)
n=Fn15592(m,B,9606264)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+12)=n
D= *_i32(a,uint32(l4))
switch D-4{case 0,1:goto j
default:case 10:goto k
case 11:goto l
}
c:e=9606753
d:h=Fn15592(m,n,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+12)=h
i= *_i32(a,uint32(l4)+48)
if i&256!=0{j=8922477
goto f
}
if i&64!=0{j=8917790
goto f
}
if i&128==0{c=h
goto m
}
j=8919839
f:o=Fn15592(m,h,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+12)=o
c=o
m:J= *_i32(a,uint32(l4))
switch J-4{case 0,1:goto n
default:case 10:goto o
case 11:goto p
}
e: *_i32(a,uint32(b)+8)=0
p=Fn15592(m,c,9582283)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+12)=p
P= *_i32(a,uint32(l4)+88)
if P!=0{goto q
}
f= *_i32(a,uint32(l4)+8)
q= *_i32(a,uint32(l4)+112)
r= *_i32(a,uint32(b)+8)
if r!=0{goto r
}
s:if q==0{goto t
}
V=Fn15578(m,8391101)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn15592(m,V,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=Fn15592(m,X,8390771)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if f==0{t=s
goto g
}
aa=Fn15592(m,s,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
k=aa
u: *_i32(a,uint32(b)+8)=k
if k!=0{goto v
}
l=0
h:ae=Fn15578(m,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+8)=ae
v:ag= *_i32(a,uint32(b)+12)
ah=Fn15602(m,b+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
u=Fn15592(m,ag,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+12)=u
v=Fn15592(m,u,9582284)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+12)=v
w= *_i32(a,uint32(b)+8)
if w==0{d=v
goto b
}
al= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[al].(func(*base.Module,int32))(m,w)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+12)
d=an
b:x=Fn15592(m,d,9822789)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+12)=x
g=0
Fn15894(m,l0,2,l1,l2,g,x,l3,g,g,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y= *_i32(a,uint32(b)+12)
if y!=0{goto w
}
i:m.G0=b+16
return
a:return
l:G=int32(*_u8(a,uint32(l4)+60))
if G&1!=0{goto c
}
e=9605818
goto d
k:F=int32(*_u8(a,uint32(l4)+48))
if F&2!=0{goto c
}
e=9605818
goto d
j:E=int32(*_u8(a,uint32(l4)+48))
if E&8!=0{goto c
}
e=9605818
goto d
p:N=int32(*_u8(a,uint32(l4)+60))
if N&1==0{d=c
goto b
}
goto e
o:L=int32(*_u8(a,uint32(l4)+48))
if L&2!=0{goto e
}
d=c
goto b
n:K=int32(*_u8(a,uint32(l4)+48))
if K&8!=0{goto e
}
d=c
goto b
q:Q=Fn15592(m,p,9360960)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+12)=Q
S= *_i32(a,uint32(l4)+8)
l=S
goto h
r:T= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[T].(func(*base.Module,int32))(m,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto s
g:ac=Fn15592(m,t,9542285)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k=ac
goto u
t:if f!=0{l=f
goto h
}
t=0
goto g
w:aq= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[aq].(func(*base.Module,int32))(m,y)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto i
goto i
}
func Fn16156(m*base.Module,l0 int32)int32{a:=m.M
var F,G,H,I,b,J,o,K,d,L,N,O,P,i,Q,R int32
var c,S,p,q,T,r,s,U,V,W,X,Y,Z,t,u,v int32
var j,g,w,aa,e,ab,x,ac,y,ad,ae,z,af,ag,ah,ai int32
var aj,f,A,ak,B,al,am,an,ao,k,C,ap,D,aq,E,l int32
var ar int32
var h,n int64
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
m.G0=H-32
I= *(*int32)(unsafe.Add(a,_consts[138]))
b=m.T0[I].(func(*base.Module,int32)int32)(m,12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b!=0{goto i
}
E=0
j:l=E
d:ar=m.G0
m.G0=ar+32
return l
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:o=0
*_i32(a,uint32(b)+8)=o
*_i64(a,uint32(b))=0
if l0==o{goto e
}
K= *(*int32)(unsafe.Add(a,_consts[138]))
d=m.T0[K].(func(*base.Module,int32)int32)(m,40)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+8)=d
if d==0{goto k
}
h=0
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
*_i32(a,uint32(b)+4)=10
P= *_i32(a,uint32(l0)+4)
if P==18{goto l
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(b))=D+1
aq= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aq+D<<2))=l0
e:E=b
goto j
k:N= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[N].(func(*base.Module,int32))(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
l=0
goto d
l:i= *_i32(a,uint32(l0))
if i==0{goto m
}
Q= *_i32(a,uint32(i)+4)
if Q==18{goto n
}
R= *(*int32)(unsafe.Add(a,_consts[138]))
c=m.T0[R].(func(*base.Module,int32)int32)(m,24)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c!=0{goto o
}
p:t= *_i32(a,uint32(b)+8)
if t!=0{goto q
}
r:an= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[an].(func(*base.Module,int32))(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=0
goto d
c:C= *_i32(a,uint32(b))
*_i32(a,uint32(b))=C+1
ap= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ap+C<<2))=k
goto e
m:k=l0
goto c
n:k=l0
goto c
f: *_i32(a,uint32(c))=i
k=c
goto c
o:n=0
*_i64(a,uint32(c))=n
*_i64(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=n
*_i32(a,uint32(c)+4)=18
p= *_i32(a,uint32(l0)+8)
if p!=0{goto s
}
t:r= *_i32(a,uint32(l0)+12)
if r==0{goto f
}
s=Fn15578(m,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(c)+12)=s
if s!=0{goto f
}
V= *_i32(a,uint32(c)+8)
W= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[W].(func(*base.Module,int32))(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
u:Y= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[Y].(func(*base.Module,int32))(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto p
s:q=Fn15578(m,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(c)+8)=q
if q==0{goto u
}
goto t
q:u= *_i32(a,uint32(b))
if 0<u{goto v
}
B=t
w:al= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[al].(func(*base.Module,int32))(m,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto r
v:v=0
j=v
g=u
w=v
x:aa= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(aa+j))
if e==0{f=g
goto b
}
ab= *_i32(a,uint32(e)+4)
if ab!=18{f=g
goto b
}
x= *_i32(a,uint32(e))
if x==0{f=g
goto b
}
ac= *_i32(a,uint32(x)+4)
if ac==18{f=g
goto b
}
y= *_i32(a,uint32(e)+8)
if y!=0{goto y
}
z:z= *_i32(a,uint32(e)+12)
if z!=0{goto A
}
g:ah= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[ah].(func(*base.Module,int32))(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b))
f=aj
b:A=w+1
if A<f{j=j+4
g=f
w=A
goto x
}
ak= *_i32(a,uint32(b)+8)
B=ak
goto w
y:ad= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[ad].(func(*base.Module,int32))(m,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto z
A:af= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[af].(func(*base.Module,int32))(m,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto g
goto g
}
func Fn17384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,hP,H,hQ,hR,hS,hT,hU,c,hV,q,hW,hX,hY,b,df int32
var hZ,I,h0,bm,h1,e,dg,dh,Z,aa,h2,h3,w,x,k,bn int32
var di,bo,dj,J,K,dk,dl,bp,dm,dn,bq,do,dp,dq,dr,ds int32
var ab,h4,dt,br,du,bs,dv,bt,dw,dx,dy,dz,dA,ac,dB,h5 int32
var ad,dC,dD,bu,bv,ae,dE,dF,h6,af,dG,dH,h7,ag,dI,dJ int32
var dK,dL,L,dM,h8,ah,dN,bw,bx,ai,dO,dP,h9,aj,dQ,dR int32
var ia,ak,dS,dT,dU,r,dV,dW,ib,ic,dX,id,dY,by,ie,al int32
var dZ,am,bz,bA,d0,d1,ig,ih,bB,bC,bD,d2,ii,ij,bE,ik int32
var il,d3,d4,bF,bG,bH,im,d5,in,bI,an,d6,d7,d8,bJ,d9 int32
var ea,bK,bL,eb,ec,bM,bN,ed,bO,bP,ee,bQ,bR,ef,eg,eh int32
var ei,ej,ek,el,em,io,bS,en,eo,bT,ep,bU,bV,eq,bW,bX int32
var er,bY,bZ,es,et,ao,ip,eu,y,iq,ir,ev,b0,is,it,iu int32
var iv,iw,ew,ap,ex,ix,ey,b1,iy,aq,ez,ar,b2,b3,eA,eB int32
var iz,iA,b4,b5,b6,eC,iB,iC,b7,iD,iE,eD,eE,eF,iF,iG int32
var iH,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,as,iR,f,eG,eH,at int32
var au,iS,iT,z,A,l,b8,eI,b9,eJ,N,O,eK,eL,ca,eM int32
var eN,cb,eO,eP,eQ,eR,eS,av,iU,eT,cc,eU,cd,eV,ce,eW int32
var eX,eY,eZ,e0,aw,e1,iV,ax,e2,e3,cf,cg,ay,e4,e5,iW int32
var az,e6,e7,iX,aA,e8,e9,fa,fb,P,fc,iY,aB,fd,ch,ci int32
var aC,fe,ff,iZ,aD,fg,fh,i0,aE,fi,fj,fk,s,fl,i1,i2 int32
var i3,i4,cj,i5,g,fm,fn,aF,aG,i6,i7,B,C,n,ck,fo int32
var cl,fp,Q,R,fq,fr,cm,fs,ft,cn,fu,fv,fw,fx,fy,aH int32
var i8,fz,co,fA,cp,fB,cq,fC,fD,fE,fF,fG,aI,fH,i9,aJ int32
var fI,fJ,cr,cs,aK,fK,fL,ja,aL,fM,fN,jb,aM,fO,fP,fQ int32
var fR,S,fS,jc,aN,fT,ct,cu,aO,fU,fV,jd,aP,fW,fX,je int32
var aQ,fY,fZ,f0,t,f1,jf,jg,jh,ji,cv,jj,h,f2,f3,aR int32
var aS,jk,jl,D,E,o,cw,f4,cx,f5,T,U,f6,f7,cy,f8 int32
var f9,cz,ga,gb,gc,gd,ge,aT,jm,gf,cA,gg,cB,gh,cC,gi int32
var gj,gk,gl,gm,aU,gn,jn,aV,gp,gq,cD,cE,aW,gr,gs,jo int32
var aX,gt,gu,jp,aY,gv,gw,gx,gy,V,gz,jq,aZ,gA,cF,cG int32
var a0,gB,gC,jr,a1,gD,gE,js,a2,gF,gG,gH,u,gI,jt,ju int32
var jv,jw,cH,jx,i,gJ,gK,a3,a4,jy,jz,F,G,p,cI,gL int32
var cJ,gM,W,X,gN,gO,cK,gP,gQ,cL,gR,gS,gT,gU,gV,a5 int32
var jA,gW,cM,gX,cN,gY,cO,gZ,g0,g1,g2,g3,a6,g4,jB,a7 int32
var g5,g6,cP,cQ,a8,g7,g8,jC,a9,g9,ha,jD,ba,hb,hc,hd int32
var he,Y,hf,jE,bb,hg,cR,cS,bc,hh,hi,jF,bd,hj,hk,jG int32
var be,hl,hm,hn,v,ho,jH,jI,hp,jJ,jK,j,hq,jL,hr,cT int32
var jM,bf,hs,bg,cU,cV,ht,hu,jN,jO,cW,cX,cY,hv,jP,jQ int32
var cZ,jR,jS,hw,hx,jT,jU,hy,jV,hz,jW,hA,c0,jX,bh,hB int32
var bi,c1,c2,hC,hD,jY,jZ,c3,c4,c5,hE,j0,j1,c6,j2,j3 int32
var hF,hG,c7,bj,hH,j4,hI,c8,j5,bk,hJ,bl,c9,da,hK,hL int32
var j6,j7,db,dc,dd,hM,j8,j9,de,ka,kb,hN,hO int32
d=0
Fn17286(m,l4)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
H=Fn17288(m,l4)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if H==0{bj=d
goto h
}
if l2==0{goto H
}
if l1==l2{goto I
}
hT=Fn17381(m,H,l1,l2,l4)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if hT==0{bj=d
goto h
}
c=H
j:Fn17286(m,l4)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
q=Fn17288(m,l4)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
if l0==0{goto J
}
b=l0
K:df=Fn17288(m,l4)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
I=Fn17288(m,l4)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if I==0{j=d
goto b
}
bm=0
h1=m.G0
e=h1-16
if l3!=0{goto L
}
dg=bm
M:if dg==0{goto N
}
Z= *_i32(a,uint32(l3))
aa= *_i32(a,uint32(c))
h2=int32(*_u8(a,uint32(c)+16))
if h2&4==0{goto O
}
P:w= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(l3)+4)
if w<x{goto Q
}
k=x
R:if k<=0{ac=bm
goto S
}
bn=aa
di=bm
bo=Z
dj=k
T:J= *_i32(a,uint32(bn))
K= *_i32(a,uint32(bo))
dk=J^K
dl=31
bp=(J-K^K|dk^J)>>(uint(dl)%32)
*_i32(a,uint32(e)+12)=bp
dm= -1
dn=bp^dm
*_i32(a,uint32(e)+12)=dn
bq=(K^(J^(K-J)|dk))>>(uint(dl)%32)
*_i32(a,uint32(e)+12)=bq
do=bq^dm
*_i32(a,uint32(e)+12)=do
dp=1
dq=do&(bp|di&dn)|bq&dp
dr=4
ds=dj-dp
if ds!=0{bn=bn+dr
di=dq
bo=bo+dr
dj=ds
goto T
}
ac=dq
S:if w<=x{L=ac
goto k
}
dB=w-k
if dB&1!=0{goto U
}
bu=ac
bv=k
V:if dB==1{L=bu
goto k
}
ae=aa+bv<<2
dE=w-bv
dF=bu
W:h6= *_i32(a,uint32(ae))
if h6!=0{goto X
}
af= -1
Y: *_i32(a,uint32(e)+12)=af
dG= -1
dH=af^dG
*_i32(a,uint32(e)+12)=dH
h7= *_i32(a,uint32(ae+4))
if h7!=0{goto Z
}
ag=dG
aa: *_i32(a,uint32(e)+12)=ag
dI=ag^ -1
*_i32(a,uint32(e)+12)=dI
dJ=1
dK=dI&dJ|ag&(dH&dJ|dF&af)
dL=dE-2
if dL!=0{ae=ae+8
dE=dL
dF=dK
goto W
}
L=dK
k:if x<=w{r=L
goto c
}
dM=x-k
if dM&1!=0{goto ab
}
bw=L
bx=k
ac:if dM==1{r=bw
goto c
}
ai=Z+bx<<2
dO=x-bx
dP=bw
ad:h9= *_i32(a,uint32(ai))
if h9!=0{goto ae
}
aj= -1
af: *_i32(a,uint32(e)+12)=aj
dQ= -1
dR=aj^dQ
*_i32(a,uint32(e)+12)=dR
ia= *_i32(a,uint32(ai+4))
if ia!=0{goto ag
}
ak=dQ
ah: *_i32(a,uint32(e)+12)=ak
dS=ak^ -1
*_i32(a,uint32(e)+12)=dS
dT=dS|ak&(dR|dP&aj)
dU=dO-2
if dU!=0{ai=ai+8
dO=dU
dP=dT
goto ad
}
r=dT
c:dV=r
ai:if dV<0{goto aj
}
bF=0
bG= *_i32(a,uint32(c)+4)
bH=bG-1
im=int32(*_u8(a,uint32(c)+16))
if im&4!=0{goto ak
}
if bG==0{goto al
}
io= *_i32(a,uint32(c))
bS= *_i32(a,uint32(io+bH<<2))
en=0
eo=16
bT=int32(uint32(bS)>>(uint(eo)%32))
if bT!=0{goto am
}
ep=en
an:if bT!=0{goto ao
}
bU=bS
ap:bV=int32(uint32(bU)>>8)
if bV!=0{goto aq
}
eq=0
ar:if bV!=0{goto as
}
bW=bU
at:bX=int32(uint32(bW)>>4)
if bX!=0{goto au
}
er=0
av:if bX!=0{goto aw
}
bY=bW
ax:bZ=int32(uint32(bY)>>2)
if bZ!=0{goto ay
}
es=0
az:if bZ!=0{goto aA
}
et=bY
aB:ao=bH<<5|base.B2i32(bS!=en)|ep|eq|er|es+base.B2i32(1<uint32(et))
l:ip= *_i32(a,uint32(l3)+40)
eu=ip<<1
if ao<eu{goto aC
}
y=ao
aD:iq= *_i32(a,uint32(l3)+44)
if iq!=y{goto aE
}
eF=y
aF:if eF== -1{j=d
goto b
}
iF= *_i32(a,uint32(l3)+40)
iG=Fn17389(m,df,c,iF)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
if iG==0{j=d
goto b
}
iI=Fn17381(m,I,df,l3+20,l4)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
if iI==0{j=d
goto b
}
iK= *_i32(a,uint32(l3)+40)
iL=Fn17389(m,q,I,y-iK)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
if iL==0{j=d
goto b
}
*_i32(a,uint32(q)+12)=0
iN=Fn17381(m,I,l3,q,l4)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if iN==0{j=d
goto b
}
iP=Fn17349(m,b,c,I)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if iP==0{j=d
goto b
}
as=0
*_i32(a,uint32(b)+12)=as
iR=m.G0
f=iR-16
if l3!=0{goto aG
}
eG=as
aH:if eG==0{goto aI
}
at= *_i32(a,uint32(l3))
au= *_i32(a,uint32(b))
iS=int32(*_u8(a,uint32(b)+16))
if iS&4==0{goto aJ
}
aK:z= *_i32(a,uint32(b)+4)
A= *_i32(a,uint32(l3)+4)
if z<A{goto aL
}
l=A
aM:if l<=0{aw=as
goto aN
}
b8=au
eI=as
b9=at
eJ=l
aO:N= *_i32(a,uint32(b8))
O= *_i32(a,uint32(b9))
eK=N^O
eL=31
ca=(N-O^O|eK^N)>>(uint(eL)%32)
*_i32(a,uint32(f)+12)=ca
eM= -1
eN=ca^eM
*_i32(a,uint32(f)+12)=eN
cb=(O^(N^(O-N)|eK))>>(uint(eL)%32)
*_i32(a,uint32(f)+12)=cb
eO=cb^eM
*_i32(a,uint32(f)+12)=eO
eP=1
eQ=eO&(ca|eI&eN)|cb&eP
eR=4
eS=eJ-eP
if eS!=0{b8=b8+eR
eI=eQ
b9=b9+eR
eJ=eS
goto aO
}
aw=eQ
aN:if z<=A{P=aw
goto m
}
e1=z-l
if e1&1!=0{goto aP
}
cf=aw
cg=l
aQ:if e1==1{P=cf
goto m
}
ay=au+cg<<2
e4=z-cg
e5=cf
aR:iW= *_i32(a,uint32(ay))
if iW!=0{goto aS
}
az= -1
aT: *_i32(a,uint32(f)+12)=az
e6= -1
e7=az^e6
*_i32(a,uint32(f)+12)=e7
iX= *_i32(a,uint32(ay+4))
if iX!=0{goto aU
}
aA=e6
aV: *_i32(a,uint32(f)+12)=aA
e8=aA^ -1
*_i32(a,uint32(f)+12)=e8
e9=1
fa=e8&e9|aA&(e7&e9|e5&az)
fb=e4-2
if fb!=0{ay=ay+8
e4=fb
e5=fa
goto aR
}
P=fa
m:if A<=z{s=P
goto d
}
fc=A-l
if fc&1!=0{goto aW
}
ch=P
ci=l
aX:if fc==1{s=ch
goto d
}
aC=at+ci<<2
fe=A-ci
ff=ch
aY:iZ= *_i32(a,uint32(aC))
if iZ!=0{goto aZ
}
aD= -1
a0: *_i32(a,uint32(f)+12)=aD
fg= -1
fh=aD^fg
*_i32(a,uint32(f)+12)=fh
i0= *_i32(a,uint32(aC+4))
if i0!=0{goto a1
}
aE=fg
a2: *_i32(a,uint32(f)+12)=aE
fi=aE^ -1
*_i32(a,uint32(f)+12)=fi
fj=fi|aE&(fh|ff&aD)
fk=fe-2
if fk!=0{aC=aC+8
fe=fk
ff=fj
goto aY
}
s=fj
d:fl=s
a3:if fl<0{goto i
}
i1=Fn17349(m,b,b,l3)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
if i1==0{j=d
goto b
}
i3=Fn17397(m,q,1)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
if i3==0{j=d
goto b
}
cj=0
i5=m.G0
g=i5-16
if l3!=0{goto a4
}
fm=cj
a5:if fm==0{goto a6
}
aF= *_i32(a,uint32(l3))
aG= *_i32(a,uint32(b))
i6=int32(*_u8(a,uint32(b)+16))
if i6&4==0{goto a7
}
a8:B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(l3)+4)
if B<C{goto a9
}
n=C
ba:if n<=0{aI=cj
goto bb
}
ck=aG
fo=cj
cl=aF
fp=n
bc:Q= *_i32(a,uint32(ck))
R= *_i32(a,uint32(cl))
fq=Q^R
fr=31
cm=(Q-R^R|fq^Q)>>(uint(fr)%32)
*_i32(a,uint32(g)+12)=cm
fs= -1
ft=cm^fs
*_i32(a,uint32(g)+12)=ft
cn=(R^(Q^(R-Q)|fq))>>(uint(fr)%32)
*_i32(a,uint32(g)+12)=cn
fu=cn^fs
*_i32(a,uint32(g)+12)=fu
fv=1
fw=fu&(cm|fo&ft)|cn&fv
fx=4
fy=fp-fv
if fy!=0{ck=ck+fx
fo=fw
cl=cl+fx
fp=fy
goto bc
}
aI=fw
bb:if B<=C{S=aI
goto n
}
fH=B-n
if fH&1!=0{goto bd
}
cr=aI
cs=n
be:if fH==1{S=cr
goto n
}
aK=aG+cs<<2
fK=B-cs
fL=cr
bf:ja= *_i32(a,uint32(aK))
if ja!=0{goto bg
}
aL= -1
bh: *_i32(a,uint32(g)+12)=aL
fM= -1
fN=aL^fM
*_i32(a,uint32(g)+12)=fN
jb= *_i32(a,uint32(aK+4))
if jb!=0{goto bi
}
aM=fM
bj: *_i32(a,uint32(g)+12)=aM
fO=aM^ -1
*_i32(a,uint32(g)+12)=fO
fP=1
fQ=fO&fP|aM&(fN&fP|fL&aL)
fR=fK-2
if fR!=0{aK=aK+8
fK=fR
fL=fQ
goto bf
}
S=fQ
n:if C<=B{t=S
goto e
}
fS=C-n
if fS&1!=0{goto bk
}
ct=S
cu=n
bl:if fS==1{t=ct
goto e
}
aO=aF+cu<<2
fU=C-cu
fV=ct
bm:jd= *_i32(a,uint32(aO))
if jd!=0{goto bn
}
aP= -1
bo: *_i32(a,uint32(g)+12)=aP
fW= -1
fX=aP^fW
*_i32(a,uint32(g)+12)=fX
je= *_i32(a,uint32(aO+4))
if je!=0{goto bp
}
aQ=fW
bq: *_i32(a,uint32(g)+12)=aQ
fY=aQ^ -1
*_i32(a,uint32(g)+12)=fY
fZ=fY|aQ&(fX|fV&aP)
f0=fU-2
if f0!=0{aO=aO+8
fU=f0
fV=fZ
goto bm
}
t=fZ
e:f1=t
br:if f1<0{goto i
}
jf=Fn17349(m,b,b,l3)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
if jf==0{j=d
goto b
}
jh=Fn17397(m,q,1)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
if jh==0{j=d
goto b
}
cv=0
jj=m.G0
h=jj-16
if l3!=0{goto bs
}
f2=cv
bt:if f2==0{goto bu
}
aR= *_i32(a,uint32(l3))
aS= *_i32(a,uint32(b))
jk=int32(*_u8(a,uint32(b)+16))
if jk&4==0{goto bv
}
bw:D= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(l3)+4)
if D<E{goto bx
}
o=E
by:if o<=0{aU=cv
goto bz
}
cw=aS
f4=cv
cx=aR
f5=o
bA:T= *_i32(a,uint32(cw))
U= *_i32(a,uint32(cx))
f6=T^U
f7=31
cy=(T-U^U|f6^T)>>(uint(f7)%32)
*_i32(a,uint32(h)+12)=cy
f8= -1
f9=cy^f8
*_i32(a,uint32(h)+12)=f9
cz=(U^(T^(U-T)|f6))>>(uint(f7)%32)
*_i32(a,uint32(h)+12)=cz
ga=cz^f8
*_i32(a,uint32(h)+12)=ga
gb=1
gc=ga&(cy|f4&f9)|cz&gb
gd=4
ge=f5-gb
if ge!=0{cw=cw+gd
f4=gc
cx=cx+gd
f5=ge
goto bA
}
aU=gc
bz:if D<=E{V=aU
goto o
}
gn=D-o
if gn&1!=0{goto bB
}
cD=aU
cE=o
bC:if gn==1{V=cD
goto o
}
aW=aS+cE<<2
gr=D-cE
gs=cD
bD:jo= *_i32(a,uint32(aW))
if jo!=0{goto bE
}
aX= -1
bF: *_i32(a,uint32(h)+12)=aX
gt= -1
gu=aX^gt
*_i32(a,uint32(h)+12)=gu
jp= *_i32(a,uint32(aW+4))
if jp!=0{goto bG
}
aY=gt
bH: *_i32(a,uint32(h)+12)=aY
gv=aY^ -1
*_i32(a,uint32(h)+12)=gv
gw=1
gx=gv&gw|aY&(gu&gw|gs&aX)
gy=gr-2
if gy!=0{aW=aW+8
gr=gy
gs=gx
goto bD
}
V=gx
o:if E<=D{u=V
goto f
}
gz=E-o
if gz&1!=0{goto bI
}
cF=V
cG=o
bJ:if gz==1{u=cF
goto f
}
a0=aR+cG<<2
gB=E-cG
gC=cF
bK:jr= *_i32(a,uint32(a0))
if jr!=0{goto bL
}
a1= -1
bM: *_i32(a,uint32(h)+12)=a1
gD= -1
gE=a1^gD
*_i32(a,uint32(h)+12)=gE
js= *_i32(a,uint32(a0+4))
if js!=0{goto bN
}
a2=gD
bO: *_i32(a,uint32(h)+12)=a2
gF=a2^ -1
*_i32(a,uint32(h)+12)=gF
gG=gF|a2&(gE|gC&a1)
gH=gB-2
if gH!=0{a0=a0+8
gB=gH
gC=gG
goto bK
}
u=gG
f:gI=u
bP:if gI<0{goto i
}
jt=Fn17349(m,b,b,l3)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
if jt==0{j=d
goto b
}
jv=Fn17397(m,q,1)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if jv==0{j=d
goto b
}
cH=0
jx=m.G0
i=jx-16
if l3!=0{goto bQ
}
gJ=cH
bR:if gJ==0{goto bS
}
a3= *_i32(a,uint32(l3))
a4= *_i32(a,uint32(b))
jy=int32(*_u8(a,uint32(b)+16))
if jy&4==0{goto bT
}
bU:F= *_i32(a,uint32(b)+4)
G= *_i32(a,uint32(l3)+4)
if F<G{goto bV
}
p=G
bW:if p<=0{a6=cH
goto bX
}
cI=a4
gL=cH
cJ=a3
gM=p
bY:W= *_i32(a,uint32(cI))
X= *_i32(a,uint32(cJ))
gN=W^X
gO=31
cK=(W-X^X|gN^W)>>(uint(gO)%32)
*_i32(a,uint32(i)+12)=cK
gP= -1
gQ=cK^gP
*_i32(a,uint32(i)+12)=gQ
cL=(X^(W^(X-W)|gN))>>(uint(gO)%32)
*_i32(a,uint32(i)+12)=cL
gR=cL^gP
*_i32(a,uint32(i)+12)=gR
gS=1
gT=gR&(cK|gL&gQ)|cL&gS
gU=4
gV=gM-gS
if gV!=0{cI=cI+gU
gL=gT
cJ=cJ+gU
gM=gV
goto bY
}
a6=gT
bX:if F<=G{Y=a6
goto p
}
g4=F-p
if g4&1!=0{goto bZ
}
cP=a6
cQ=p
b0:if g4==1{Y=cP
goto p
}
a8=a4+cQ<<2
g7=F-cQ
g8=cP
b1:jC= *_i32(a,uint32(a8))
if jC!=0{goto b2
}
a9= -1
b3: *_i32(a,uint32(i)+12)=a9
g9= -1
ha=a9^g9
*_i32(a,uint32(i)+12)=ha
jD= *_i32(a,uint32(a8+4))
if jD!=0{goto b4
}
ba=g9
b5: *_i32(a,uint32(i)+12)=ba
hb=ba^ -1
*_i32(a,uint32(i)+12)=hb
hc=1
hd=hb&hc|ba&(ha&hc|g8&a9)
he=g7-2
if he!=0{a8=a8+8
g7=he
g8=hd
goto b1
}
Y=hd
p:if G<=F{v=Y
goto g
}
hf=G-p
if hf&1!=0{goto b6
}
cR=Y
cS=p
b7:if hf==1{v=cR
goto g
}
bc=a3+cS<<2
hh=G-cS
hi=cR
b8:jF= *_i32(a,uint32(bc))
if jF!=0{goto b9
}
bd= -1
ca: *_i32(a,uint32(i)+12)=bd
hj= -1
hk=bd^hj
*_i32(a,uint32(i)+12)=hk
jG= *_i32(a,uint32(bc+4))
if jG!=0{goto cb
}
be=hj
cc: *_i32(a,uint32(i)+12)=be
hl=be^ -1
*_i32(a,uint32(i)+12)=hl
hm=hl|be&(hk|hi&bd)
hn=hh-2
if hn!=0{bc=bc+8
hh=hn
hi=hm
goto b8
}
v=hm
g:ho=v
cd:if 0<=ho{goto ce
}
i:jH= *_i32(a,uint32(b)+4)
if jH==0{goto cf
}
jI= *_i32(a,uint32(c)+12)
hp=jI
cg: *_i32(a,uint32(b)+12)=hp
jJ= *_i32(a,uint32(l3)+12)
jK= *_i32(a,uint32(c)+12)
*_i32(a,uint32(q)+12)=jJ^jK
j=1
b:if l4!=0{goto ch
}
q:c7=j
r:bj=c7
h:if l4!=0{goto ci
}
s:return bj
a:return 0
H:c=l1
goto j
I:hR=Fn17391(m,H,l1,l4)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
if hR!=0{c=H
goto j
}
bj=d
goto h
J:hX=Fn17288(m,l4)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
b=hX
goto K
ce:Fn17928(m)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
Fn17929(m,9124997,147,8694157)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
hy=0
Fn17930(m,3,101,hy,hy)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if l4!=0{goto cj
}
t:c7=0
goto r
L:dg=c
goto M
N:dh=0
dV=base.B2i32(l3==dh)-base.B2i32(c==dh)
goto ai
ck:ab= *_i32(a,uint32(c)+4)
h4= *_i32(a,uint32(l3)+4)
dt=ab-h4
if dt!=0{r=dt
goto c
}
br=0
if ab<=br{r=br
goto c
}
du=ab<<2-4
bs=du+Z
dv=ab+1
bt=aa+du
cl:dw= *_i32(a,uint32(bt))
dx= *_i32(a,uint32(bs))
if dw==dx{goto cm
}
if uint32(dx)<uint32(dw){goto cn
}
dA= -1
co:r=dA
goto c
O:h3=int32(*_u8(a,uint32(l3)+16))
if h3&4==0{goto ck
}
goto P
Q:k=w
goto R
cm:dy=4
dz=dv-1
if 2<=dz{bs=bs-dy
dv=dz
bt=bt-dy
goto cl
}
r=br
goto c
cn:dA=1
goto co
U:h5= *_i32(a,uint32(aa+k<<2))
if h5!=0{goto cp
}
ad= -1
cq: *_i32(a,uint32(e)+12)=ad
dC=ad^ -1
*_i32(a,uint32(e)+12)=dC
dD=1
bu=dC&dD|ad&ac
bv=k+dD
goto V
cp:ad=0
goto cq
X:af=0
goto Y
Z:ag=0
goto aa
ab:h8= *_i32(a,uint32(Z+k<<2))
if h8!=0{goto cr
}
ah= -1
cs: *_i32(a,uint32(e)+12)=ah
dN=ah^ -1
*_i32(a,uint32(e)+12)=dN
bw=dN|ah&L
bx=k+1
goto ac
cr:ah=0
goto cs
ae:aj=0
goto af
ag:ak=0
goto ah
aj:dW=0
*_i32(a,uint32(q)+4)=dW
*_i32(a,uint32(q)+12)=dW
ib=Fn17312(m,b,c)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
if l4!=0{goto ct
}
u:c7=base.B2i32(ib!=0)
goto r
ct:dX= *_i32(a,uint32(l4)+36)
if dX!=0{goto cu
}
id= *_i32(a,uint32(l4)+24)
dY=id-1
*_i32(a,uint32(l4)+24)=dY
by= *_i32(a,uint32(l4)+32)
ie= *_i32(a,uint32(l4)+20)
al= *_i32(a,uint32(ie+dY<<2))
if uint32(by)<=uint32(al){goto v
}
dZ= *_i32(a,uint32(l4)+12)
am=by-al
*_i32(a,uint32(l4)+12)=dZ-am
bz=1
bA=(dZ-bz)&15
if am&bz==0{bB=am
bC=bA
goto w
}
d0=1
d1=am-d0
if bA!=0{bB=d1
bC=bA-d0
goto w
}
ig= *_i32(a,uint32(l4)+4)
ih= *_i32(a,uint32(ig)+320)
*_i32(a,uint32(l4)+4)=ih
bB=d1
bC=15
w:if by==al+bz{goto v
}
bD=bC
d2=bB
cv:if bD==0{goto cw
}
bE=bD-1
cx:if bE!=0{goto cy
}
ik= *_i32(a,uint32(l4)+4)
il= *_i32(a,uint32(ik)+320)
*_i32(a,uint32(l4)+4)=il
d3=15
cz:d4=d2-2
if d4!=0{bD=d3
d2=d4
goto cv
}
v: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=al
goto u
cu: *_i32(a,uint32(l4)+36)=dX-1
goto u
cw:ii= *_i32(a,uint32(l4)+4)
ij= *_i32(a,uint32(ii)+320)
*_i32(a,uint32(l4)+4)=ij
bE=15
goto cx
cy:d3=bE-1
goto cz
ak:d5= *_i32(a,uint32(c)+8)
if 0<d5{goto cA
}
el=bF
cB:if bG!=0{goto cC
}
em=0
cD:ao=em
goto l
cA:in= *_i32(a,uint32(c))
bI=in
an=bH
d6=bF
d7=d5
d8=bF
cE:if an!=0{goto cF
}
bJ= -1
cG:d9=0
ea=16
bK= *_i32(a,uint32(bI))
bL=int32(uint32(bK)>>(uint(ea)%32))
if bL!=0{goto cH
}
eb=d9
cI:ec=0
if bL!=0{goto cJ
}
bM=bK
cK:bN=int32(uint32(bM)>>8)
if bN!=0{goto cL
}
ed=ec
cM:if bN!=0{goto cN
}
bO=bM
cO:bP=int32(uint32(bO)>>4)
if bP!=0{goto cP
}
ee=0
cQ:if bP!=0{goto cR
}
bQ=bO
cS:bR=int32(uint32(bQ)>>2)
if bR!=0{goto cT
}
ef=0
cU:if bR!=0{goto cV
}
eg=bQ
cW:if an!=0{goto cX
}
eh=eb|base.B2i32(bK!=ec)|ed|ee|ef+base.B2i32(1<uint32(eg))
cY:ei=(bJ^-1)&32+d6+eh
ej=1
ek=d7-ej
if ek!=0{bI=bI+4
an=an-ej
d6=ei
d7=ek
d8=bJ
goto cE
}
el=ei
goto cB
cF:bJ=d8
goto cG
cH:eb=ea
goto cI
cJ:bM=bL
goto cK
cL:ed=8
goto cM
cN:bO=bN
goto cO
cP:ee=4
goto cQ
cR:bQ=bP
goto cS
cT:ef=2
goto cU
cV:eg=bR
goto cW
cX:eh=d9
goto cY
cC:em=el
goto cD
al:ao=0
goto l
am:ep=eo
goto an
ao:bU=bT
goto ap
aq:eq=8
goto ar
as:bW=bV
goto at
au:er=4
goto av
aw:bY=bX
goto ax
ay:es=2
goto az
aA:et=bZ
goto aB
aC:y=eu
goto aD
aE:Fn17286(m,l4)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
ev= -1
b0=Fn17288(m,l4)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if b0==0{ap=ev
goto x
}
it=Fn17327(m,b0,y)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if it==0{ap=ev
goto x
}
iv=Fn17297(m,l3+20,0,b0,l3,l4)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if iv!=0{goto cZ
}
ew= -1
c0:ap=ew
x:if l4!=0{goto c1
}
y: *_i32(a,uint32(l3)+44)=ap
eF=ap
goto aF
cZ:ew=y
goto c0
c1:ex= *_i32(a,uint32(l4)+36)
if ex!=0{goto c2
}
ix= *_i32(a,uint32(l4)+24)
ey=ix-1
*_i32(a,uint32(l4)+24)=ey
b1= *_i32(a,uint32(l4)+32)
iy= *_i32(a,uint32(l4)+20)
aq= *_i32(a,uint32(iy+ey<<2))
if uint32(b1)<=uint32(aq){goto z
}
ez= *_i32(a,uint32(l4)+12)
ar=b1-aq
*_i32(a,uint32(l4)+12)=ez-ar
b2=1
b3=(ez-b2)&15
if ar&b2==0{b4=ar
b5=b3
goto A
}
eA=1
eB=ar-eA
if b3!=0{b4=eB
b5=b3-eA
goto A
}
iz= *_i32(a,uint32(l4)+4)
iA= *_i32(a,uint32(iz)+320)
*_i32(a,uint32(l4)+4)=iA
b4=eB
b5=15
A:if b1==aq+b2{goto z
}
b6=b5
eC=b4
c3:if b6==0{goto c4
}
b7=b6-1
c5:if b7!=0{goto c6
}
iD= *_i32(a,uint32(l4)+4)
iE= *_i32(a,uint32(iD)+320)
*_i32(a,uint32(l4)+4)=iE
eD=15
c7:eE=eC-2
if eE!=0{b6=eD
eC=eE
goto c3
}
z: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=aq
goto y
c2: *_i32(a,uint32(l4)+36)=ex-1
goto y
c4:iB= *_i32(a,uint32(l4)+4)
iC= *_i32(a,uint32(iB)+320)
*_i32(a,uint32(l4)+4)=iC
b7=15
goto c5
c6:eD=b7-1
goto c7
aG:eG=b
goto aH
aI:eH=0
fl=base.B2i32(l3==eH)-base.B2i32(b==eH)
goto a3
c8:av= *_i32(a,uint32(b)+4)
iU= *_i32(a,uint32(l3)+4)
eT=av-iU
if eT!=0{s=eT
goto d
}
cc=0
if av<=cc{s=cc
goto d
}
eU=av<<2-4
cd=eU+at
eV=av+1
ce=au+eU
c9:eW= *_i32(a,uint32(ce))
eX= *_i32(a,uint32(cd))
if eW==eX{goto da
}
if uint32(eX)<uint32(eW){goto db
}
e0= -1
dc:s=e0
goto d
aJ:iT=int32(*_u8(a,uint32(l3)+16))
if iT&4==0{goto c8
}
goto aK
aL:l=z
goto aM
da:eY=4
eZ=eV-1
if 2<=eZ{cd=cd-eY
eV=eZ
ce=ce-eY
goto c9
}
s=cc
goto d
db:e0=1
goto dc
aP:iV= *_i32(a,uint32(au+l<<2))
if iV!=0{goto dd
}
ax= -1
de: *_i32(a,uint32(f)+12)=ax
e2=ax^ -1
*_i32(a,uint32(f)+12)=e2
e3=1
cf=e2&e3|ax&aw
cg=l+e3
goto aQ
dd:ax=0
goto de
aS:az=0
goto aT
aU:aA=0
goto aV
aW:iY= *_i32(a,uint32(at+l<<2))
if iY!=0{goto df
}
aB= -1
dg: *_i32(a,uint32(f)+12)=aB
fd=aB^ -1
*_i32(a,uint32(f)+12)=fd
ch=fd|aB&P
ci=l+1
goto aX
df:aB=0
goto dg
aZ:aD=0
goto a0
a1:aE=0
goto a2
a4:fm=b
goto a5
a6:fn=0
f1=base.B2i32(l3==fn)-base.B2i32(b==fn)
goto br
dh:aH= *_i32(a,uint32(b)+4)
i8= *_i32(a,uint32(l3)+4)
fz=aH-i8
if fz!=0{t=fz
goto e
}
co=0
if aH<=co{t=co
goto e
}
fA=aH<<2-4
cp=fA+aF
fB=aH+1
cq=aG+fA
di:fC= *_i32(a,uint32(cq))
fD= *_i32(a,uint32(cp))
if fC==fD{goto dj
}
if uint32(fD)<uint32(fC){goto dk
}
fG= -1
dl:t=fG
goto e
a7:i7=int32(*_u8(a,uint32(l3)+16))
if i7&4==0{goto dh
}
goto a8
a9:n=B
goto ba
dj:fE=4
fF=fB-1
if 2<=fF{cp=cp-fE
fB=fF
cq=cq-fE
goto di
}
t=co
goto e
dk:fG=1
goto dl
bd:i9= *_i32(a,uint32(aG+n<<2))
if i9!=0{goto dm
}
aJ= -1
dn: *_i32(a,uint32(g)+12)=aJ
fI=aJ^ -1
*_i32(a,uint32(g)+12)=fI
fJ=1
cr=fI&fJ|aJ&aI
cs=n+fJ
goto be
dm:aJ=0
goto dn
bg:aL=0
goto bh
bi:aM=0
goto bj
bk:jc= *_i32(a,uint32(aF+n<<2))
if jc!=0{goto do
}
aN= -1
dp: *_i32(a,uint32(g)+12)=aN
fT=aN^ -1
*_i32(a,uint32(g)+12)=fT
ct=fT|aN&S
cu=n+1
goto bl
do:aN=0
goto dp
bn:aP=0
goto bo
bp:aQ=0
goto bq
bs:f2=b
goto bt
bu:f3=0
gI=base.B2i32(l3==f3)-base.B2i32(b==f3)
goto bP
dq:aT= *_i32(a,uint32(b)+4)
jm= *_i32(a,uint32(l3)+4)
gf=aT-jm
if gf!=0{u=gf
goto f
}
cA=0
if aT<=cA{u=cA
goto f
}
gg=aT<<2-4
cB=gg+aR
gh=aT+1
cC=aS+gg
dr:gi= *_i32(a,uint32(cC))
gj= *_i32(a,uint32(cB))
if gi==gj{goto ds
}
if uint32(gj)<uint32(gi){goto dt
}
gm= -1
du:u=gm
goto f
bv:jl=int32(*_u8(a,uint32(l3)+16))
if jl&4==0{goto dq
}
goto bw
bx:o=D
goto by
ds:gk=4
gl=gh-1
if 2<=gl{cB=cB-gk
gh=gl
cC=cC-gk
goto dr
}
u=cA
goto f
dt:gm=1
goto du
bB:jn= *_i32(a,uint32(aS+o<<2))
if jn!=0{goto dv
}
aV= -1
dw: *_i32(a,uint32(h)+12)=aV
gp=aV^ -1
*_i32(a,uint32(h)+12)=gp
gq=1
cD=gp&gq|aV&aU
cE=o+gq
goto bC
dv:aV=0
goto dw
bE:aX=0
goto bF
bG:aY=0
goto bH
bI:jq= *_i32(a,uint32(aR+o<<2))
if jq!=0{goto dx
}
aZ= -1
dy: *_i32(a,uint32(h)+12)=aZ
gA=aZ^ -1
*_i32(a,uint32(h)+12)=gA
cF=gA|aZ&V
cG=o+1
goto bJ
dx:aZ=0
goto dy
bL:a1=0
goto bM
bN:a2=0
goto bO
bQ:gJ=b
goto bR
bS:gK=0
ho=base.B2i32(l3==gK)-base.B2i32(b==gK)
goto cd
dz:a5= *_i32(a,uint32(b)+4)
jA= *_i32(a,uint32(l3)+4)
gW=a5-jA
if gW!=0{v=gW
goto g
}
cM=0
if a5<=cM{v=cM
goto g
}
gX=a5<<2-4
cN=gX+a3
gY=a5+1
cO=a4+gX
dA:gZ= *_i32(a,uint32(cO))
g0= *_i32(a,uint32(cN))
if gZ==g0{goto dB
}
if uint32(g0)<uint32(gZ){goto dC
}
g3= -1
dD:v=g3
goto g
bT:jz=int32(*_u8(a,uint32(l3)+16))
if jz&4==0{goto dz
}
goto bU
bV:p=F
goto bW
dB:g1=4
g2=gY-1
if 2<=g2{cN=cN-g1
gY=g2
cO=cO-g1
goto dA
}
v=cM
goto g
dC:g3=1
goto dD
bZ:jB= *_i32(a,uint32(a4+p<<2))
if jB!=0{goto dE
}
a7= -1
dF: *_i32(a,uint32(i)+12)=a7
g5=a7^ -1
*_i32(a,uint32(i)+12)=g5
g6=1
cP=g5&g6|a7&a6
cQ=p+g6
goto b0
dE:a7=0
goto dF
b2:a9=0
goto b3
b4:ba=0
goto b5
b6:jE= *_i32(a,uint32(a3+p<<2))
if jE!=0{goto dG
}
bb= -1
dH: *_i32(a,uint32(i)+12)=bb
hg=bb^ -1
*_i32(a,uint32(i)+12)=hg
cR=hg|bb&Y
cS=p+1
goto b7
dG:bb=0
goto dH
b9:bd=0
goto ca
cb:be=0
goto cc
cf:hp=0
goto cg
ch:hq= *_i32(a,uint32(l4)+36)
if hq!=0{goto dI
}
jL= *_i32(a,uint32(l4)+24)
hr=jL-1
*_i32(a,uint32(l4)+24)=hr
cT= *_i32(a,uint32(l4)+32)
jM= *_i32(a,uint32(l4)+20)
bf= *_i32(a,uint32(jM+hr<<2))
if uint32(cT)<=uint32(bf){goto B
}
hs= *_i32(a,uint32(l4)+12)
bg=cT-bf
*_i32(a,uint32(l4)+12)=hs-bg
cU=1
cV=(hs-cU)&15
if bg&cU==0{cW=bg
cX=cV
goto C
}
ht=1
hu=bg-ht
if cV!=0{cW=hu
cX=cV-ht
goto C
}
jN= *_i32(a,uint32(l4)+4)
jO= *_i32(a,uint32(jN)+320)
*_i32(a,uint32(l4)+4)=jO
cW=hu
cX=15
C:if cT==bf+cU{goto B
}
cY=cX
hv=cW
dJ:if cY==0{goto dK
}
cZ=cY-1
dL:if cZ!=0{goto dM
}
jR= *_i32(a,uint32(l4)+4)
jS= *_i32(a,uint32(jR)+320)
*_i32(a,uint32(l4)+4)=jS
hw=15
dN:hx=hv-2
if hx!=0{cY=hw
hv=hx
goto dJ
}
B: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=bf
goto q
dI: *_i32(a,uint32(l4)+36)=hq-1
goto q
dK:jP= *_i32(a,uint32(l4)+4)
jQ= *_i32(a,uint32(jP)+320)
*_i32(a,uint32(l4)+4)=jQ
cZ=15
goto dL
dM:hw=cZ-1
goto dN
cj:hz= *_i32(a,uint32(l4)+36)
if hz!=0{goto dO
}
jW= *_i32(a,uint32(l4)+24)
hA=jW-1
*_i32(a,uint32(l4)+24)=hA
c0= *_i32(a,uint32(l4)+32)
jX= *_i32(a,uint32(l4)+20)
bh= *_i32(a,uint32(jX+hA<<2))
if uint32(c0)<=uint32(bh){goto D
}
hB= *_i32(a,uint32(l4)+12)
bi=c0-bh
*_i32(a,uint32(l4)+12)=hB-bi
c1=1
c2=(hB-c1)&15
if bi&c1==0{c3=bi
c4=c2
goto E
}
hC=1
hD=bi-hC
if c2!=0{c3=hD
c4=c2-hC
goto E
}
jY= *_i32(a,uint32(l4)+4)
jZ= *_i32(a,uint32(jY)+320)
*_i32(a,uint32(l4)+4)=jZ
c3=hD
c4=15
E:if c0==bh+c1{goto D
}
c5=c4
hE=c3
dP:if c5==0{goto dQ
}
c6=c5-1
dR:if c6!=0{goto dS
}
j2= *_i32(a,uint32(l4)+4)
j3= *_i32(a,uint32(j2)+320)
*_i32(a,uint32(l4)+4)=j3
hF=15
dT:hG=hE-2
if hG!=0{c5=hF
hE=hG
goto dP
}
D: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=bh
goto t
dO: *_i32(a,uint32(l4)+36)=hz-1
goto t
dQ:j0= *_i32(a,uint32(l4)+4)
j1= *_i32(a,uint32(j0)+320)
*_i32(a,uint32(l4)+4)=j1
c6=15
goto dR
dS:hF=c6-1
goto dT
ci:hH= *_i32(a,uint32(l4)+36)
if hH!=0{goto dU
}
j4= *_i32(a,uint32(l4)+24)
hI=j4-1
*_i32(a,uint32(l4)+24)=hI
c8= *_i32(a,uint32(l4)+32)
j5= *_i32(a,uint32(l4)+20)
bk= *_i32(a,uint32(j5+hI<<2))
if uint32(c8)<=uint32(bk){goto F
}
hJ= *_i32(a,uint32(l4)+12)
bl=c8-bk
*_i32(a,uint32(l4)+12)=hJ-bl
c9=1
da=(hJ-c9)&15
if bl&c9==0{db=bl
dc=da
goto G
}
hK=1
hL=bl-hK
if da!=0{db=hL
dc=da-hK
goto G
}
j6= *_i32(a,uint32(l4)+4)
j7= *_i32(a,uint32(j6)+320)
*_i32(a,uint32(l4)+4)=j7
db=hL
dc=15
G:if c8==bk+c9{goto F
}
dd=dc
hM=db
dV:if dd==0{goto dW
}
de=dd-1
dX:if de!=0{goto dY
}
ka= *_i32(a,uint32(l4)+4)
kb= *_i32(a,uint32(ka)+320)
*_i32(a,uint32(l4)+4)=kb
hN=15
dZ:hO=hM-2
if hO!=0{dd=hN
hM=hO
goto dV
}
F: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=bk
goto s
dU: *_i32(a,uint32(l4)+36)=hH-1
goto s
dW:j8= *_i32(a,uint32(l4)+4)
j9= *_i32(a,uint32(j8)+320)
*_i32(a,uint32(l4)+4)=j9
de=15
goto dX
dY:hN=de-1
goto dZ
}
func Fn17700(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,x,c,y,z,A,B,C,l,D,b,E,F,G,n,H int32
var I,d,J,K,L,o,N,O,P,Q,p,R,S,q,T,U int32
var r,s,V,W,X,i,Y,Z,t,aa,ab,ac,u,ad,v,ae int32
var af,ag,ah,w,ai,aj,ak,j,al,am,an,k,ao,e,f,g int32
var ap,aq,ar,as,at int32
h=0
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(c)+12)=h
*_i32(a,uint32(c)+8)=h
if l0==h{goto c
}
y= *_i32(a,uint32(l0)+8)
if y==0{goto c
}
z=int32(*_u8(a,uint32(l0)+20))
if z&2!=0{goto d
}
A= *_i32(a,uint32(l0)+12)
if A!=0{goto d
}
c:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9135555,1030,8418813)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
Fn17930(m,16,786690,l,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e:e=h
f=0
g=h
b:ap= *_i32(a,uint32(c)+12)
Fn18831(m,ap,g,9135555,1085)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(c)+8)
Fn18829(m,ar,9135555,1086)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17094(m,f,24167980)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
m.G0=c+16
return e
d:b=Fn17099(m,24167980)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto f
}
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b))=I
d=Fn17750(m,l0,c+12)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d<=0{goto g
}
O= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(c)+12)
Fn17053(m,O,P,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(c)+12)=0
p= *_i32(a,uint32(l0)+20)
if p&1!=0{goto h
}
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(b)+8)
q=Fn17696(m,R,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+8)=q
if q==0{goto i
}
U= *_i32(a,uint32(l0)+20)
r=U
j:if r&2==0{goto k
}
l:w=Fn17089(m,b,l1,24167980)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if w!=0{e=w
f=b
g=d
goto b
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9135555,1080,8418813)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=0
Fn17930(m,16,524304,j,j)
a=m.M
al=m.ExcPending
if al==0{e=j
f=b
g=d
goto b
}
a:return 0
f:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9135555,1035,8418813)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=0
Fn17930(m,16,524304,n,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
g:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9135555,1044,8418813)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=0
Fn17930(m,16,524304,o,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=h
f=b
g=d
goto b
i:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9135555,1055,8418813)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
k=0
Fn17930(m,16,524304,k,k)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=k
f=b
g=d
goto b
h:r=p
goto j
k:s=Fn17054(m,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+12)=s
if s==0{goto m
}
Z= *_i32(a,uint32(l0)+24)
t=Fn17746(m,l0,Z,c+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t<=0{goto n
}
v= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(v)+12)
*_i32(a,uint32(v)+12)=0|ae&-16|8
af= *_i32(a,uint32(b)+12)
ag= *_i32(a,uint32(c)+8)
Fn17053(m,af,ag,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+8)=0
goto l
m:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9135555,1063,8418813)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i=0
Fn17930(m,16,524301,i,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=i
f=b
g=d
goto b
n:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9135555,1070,8418813)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u=0
Fn17930(m,16,524304,u,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=0
f=b
g=d
goto b
}
func Fn17707(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,C,b,D,E,r,h,F,k,G,s,H,I,t,J,l int32
var K,u,L,N,f,v,w,O,g,P,Q,n,o,R,S,x int32
var T,U,e,V,W,X,Y,p,y,Z,aa,q,ab,ac,ad,ae int32
var i,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var d,z,au,A,av,aw,ax,ay,B,az,aA,aB,aC,j int32
c=0
C=m.G0
b=C-32
m.G0=b
if l1==c{goto m
}
r= *_i32(a,uint32(l1))
if r==0{goto n
}
u= -1
L=Fn18862(m,b,r,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{j=u
goto c
}
f=c
f:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+4)
O=m.G0
g=O-32
m.G0=g
P= *_i32(a,uint32(b))
if P!=0{goto o
}
Q= *_i32(a,uint32(b)+4)
n=Q
p:o=base.B2i32(n==0)
R=Fn18869(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{d=c
goto b
}
if o==0{goto q
}
e=b
r:V=Fn18725(m,e,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto d
}
X=Fn18725(m,e,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto d
}
p=0
if g==p{q=p
goto g
}
y= *_i32(a,uint32(e)+20)
if y==0{q=p
goto g
}
Z= *_i32(a,uint32(e)+12)
aa= *_i32(a,uint32(y)+12)
*_i32(a,uint32(g))=Z-aa
q=1
g:if q==0{goto d
}
if n==0{goto h
}
ab=Fn18868(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto h
}
s:Fn18876(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=c
b:m.G0=g+32
if d==0{goto i
}
z=b+28
if z==0{goto t
}
au= *_i32(a,uint32(b)+12)
*_i32(a,uint32(z))=au
A=1
u:if A==0{goto i
}
av=Fn18868(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto v
}
i:Fn17401(m,f)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn18876(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j= -1
c:m.G0=b+32
return j
m:D=Fn18865(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{f=c
goto f
}
j= -1
goto c
a:return 0
n:h=Fn17400(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h!=0{goto w
}
x:Fn17401(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j= -1
goto c
w:k=0
G=m.G0
s=G-16
m.G0=s
if h==k{l=k
goto j
}
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+4)=0
H=int32(*_u8(a,uint32(b)+24))
I=H&254
*_u8(a,uint32(b)+24)=uint8(I)
*_i32(a,uint32(b)+16)= -1
*_i64(a,uint32(b)+8)=0
t=Fn18827(m,20,9122434,110)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+20)=t
if t==0{l=k
goto j
}
l=1
j:m.G0=s+16
if l!=0{f=h
goto f
}
goto x
o:n=1
goto p
q:x=g+4
T=Fn18865(m,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{d=c
goto b
}
e=x
goto r
h:ad=Fn18870(m,b,48,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{d=c
goto b
}
i= *_i32(a,uint32(g))
if 65535<uint32(i){d=c
goto b
}
if 256<=uint32(i){goto y
}
if uint32(i)<128{goto k
}
aj=Fn18870(m,b,129,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto k
}
d=c
goto b
d:if o==0{goto s
}
d=c
goto b
l:if o==0{goto z
}
A:ar=Fn18860(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=base.B2i32(ar!=0)
goto b
y:af=Fn18870(m,b,130,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{d=c
goto b
}
ah=Fn18870(m,b,base.I64_extend_i32_u(i),2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto l
}
d=c
goto b
k:al=Fn18870(m,b,base.I64_extend_i32_u(i),1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto l
}
d=c
goto b
z:an=Fn18725(m,b,v)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{d=c
goto b
}
ap=Fn18725(m,b,w)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{d=c
goto b
}
goto A
v:if l1==0{goto e
}
B= *_i32(a,uint32(l1))
if B==0{goto B
}
aB= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1))=B+aB
e:aC= *_i32(a,uint32(b)+28)
j=aC
goto c
t:A=0
goto u
B:az= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l1))=az
*_i32(a,uint32(f)+4)=0
Fn17401(m,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto e
goto e
}
func Fn17718(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,Q,R,S,d,y,j,z,p,A,T,B,C,q,D,r int32
var E,U,F,G,H,s,V,t,W,X,Y,I,n,Z,aa,ab int32
var ac,ad,f,h,u,ae,af,k,ag,ah,ai,aj,ak,al,l,v int32
var am,w,an,ao,ap,J,aq,ar,as,K,at,au,av,aw,L,i int32
var ax,ay,az,aA,aB,aC,aD,aE,N,aF,g,x,aG,aH,aI,O int32
var o,aJ,aK,aL,aM,aN,b,c,aO,aP,aQ,aR,aS,aT,P int32
e=0
Q=m.G0
R=m.G4
if Q-R<65536{goto h
}
S=m.G0
d=S-16
m.G0=d
y=0
*_i32(a,uint32(d)+12)=y
*_i32(a,uint32(d)+8)=y
j= *_i32(a,uint32(l0)+8)
if j!=0{goto i
}
P=e
j:m.G0=d+16
return P
h:base.Wasm_trap_unreachable()
for{}
i:if l1==0{goto e
}
z= *_i32(a,uint32(l1))
if z==0{goto e
}
p=l1
A=z
k:T=Fn37990(m,9137268,A)
a=m.M
if T==0{goto l
}
B=p+20
C= *_i32(a,uint32(B))
if C!=0{p=B
A=C
goto k
}
e:q=0
m:if l2!=0{goto n
}
s=e
o:V= *_i32(a,uint32(l0)+44)
t=Fn17281(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t==0{goto p
}
if q!=0{goto q
}
f=e
r:if l2==0{goto d
}
if s==0{goto d
}
h=0
u= *_i32(a,uint32(j)+8)
if u==h{b=h
c=f
goto b
}
ae= *_i32(a,uint32(u)+4)
if ae==0{b=h
c=f
goto b
}
af= *_i32(a,uint32(u)+4)
k=Fn17309(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(d)+12)=k
if k==0{b=h
c=f
goto b
}
ah=Fn17313(m,k,af+2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{b=h
c=f
goto b
}
aj= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=aj|4
ak=Fn18909(m,s,d+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{b=h
c=f
goto b
}
l= *_i32(a,uint32(d)+12)
if l==0{goto d
}
v= *_i32(a,uint32(l0)+8)
if v==0{g=e
goto c
}
am= *_i32(a,uint32(v))
if am==0{g=e
goto c
}
w= *_i32(a,uint32(v)+8)
if w==0{g=e
goto c
}
an= *_i32(a,uint32(w)+4)
if an==0{g=e
goto c
}
ao= *_i32(a,uint32(l0)+8)
ap= *_i32(a,uint32(ao))
J= *_i32(a,uint32(ap)+164)
if J!=0{goto s
}
t:as= *_i32(a,uint32(l0))
K= *_i32(a,uint32(as)+24)
if K!=0{goto u
}
v:if l==0{goto w
}
i=Fn17311(m,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if i==0{g=e
goto c
}
ay= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=ay|4
az= *_i32(a,uint32(w)+4)
aA=Fn17313(m,i,az+2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto x
}
aD= *_i32(a,uint32(l0)+16)
Fn17305(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l0)+16)=i
N=1
aF= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=aF+N
g=N
c:x=g
f:if x==0{b=h
c=f
goto b
}
d:if f!=0{goto y
}
aI= *_i32(a,uint32(d)+12)
if aI==0{goto z
}
O=0
o=Fn17759(m,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if o==0{goto A
}
aK=Fn17740(m,l0,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{b=O
c=o
goto b
}
aM=Fn17732(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b=base.B2i32(aM!=0)
c=o
b:Fn17285(m,t)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(d)+12)
Fn17305(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(d)+8)
Fn18829(m,aR,9132419,502)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17756(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
P=b
goto j
l:q=p
goto m
n:if l1==0{goto g
}
D= *_i32(a,uint32(l1))
if D==0{goto g
}
r=l1
E=D
B:U=Fn37990(m,8438167,E)
a=m.M
if U==0{goto C
}
F=r+20
G= *_i32(a,uint32(F))
if G!=0{r=F
E=G
goto B
}
g:H=0
D:s=H
goto o
C:H=r
goto D
a:return 0
p:b=0
c=e
goto b
q:X=Fn18914(m,q,d+8,0,d+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto E
}
I=0
n=Fn17759(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if n==0{goto F
}
aa= *_i32(a,uint32(d)+8)
ab= *_i32(a,uint32(d)+4)
ac=Fn17794(m,j,n,aa,ab,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{b=I
c=n
goto b
}
f=n
goto r
E:b=0
c=e
goto b
F:b=I
c=0
goto b
s:aq=m.T0[J].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{g=e
goto c
}
goto t
u:at=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{g=e
goto c
}
goto v
w:av= *_i32(a,uint32(l0)+16)
Fn17305(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
L=0
*_i32(a,uint32(l0)+16)=L
x=L
goto f
x:Fn17305(m,i)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
x=0
goto f
y:aG=Fn17740(m,l0,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b=base.B2i32(aG!=0)
c=f
goto b
z:b=1
c=0
goto b
A:b=O
c=0
goto b
}
func Fn18017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,U,A,B,C,f,l,V,W,D,q,e,h,r,s,E int32
var F,G,H,X,Y,n,Z,aa,t,u,ab,ac,ad,I,i,j int32
var J,K,L,ae,b,k,g,N,O,af,ag,v,ah,w,x,ai int32
var aj,ak,P,Q,R,S,al,am,an,o,ao,y,z,ap,aq,ar int32
var T,c,d,as int32
p=0
if l0==p{f=24173120
l=24172864
}else{U= *_i32(a,uint32(l0)+88)
A=U&2
if A!=0{B=24172608
}else{B=24173120
}
if A!=0{C=24172352
}else{C=24172864
}
f=B
l=C
}
V= *_i32(a,uint32(l4))
W=base.I32_div_s(V,int32(4))
D=3
q=W*D
if l3<D{b=l1
k=0
g=p
N=2
}else{e=l1
h=0
r=p
for{s=l2+h
E=int32(*_u8(a,uint32(s+1)))
F=2
G=int32(*_u8(a,uint32(s+F)))
H=int32(*_u8(a,uint32(s)))
X=int32(*_u8(a,uint32(l+H)))
*_u8(a,uint32(e))=uint8(X)
Y=int32(*_u8(a,uint32(f+G)))
*_u8(a,uint32(e)+3)=uint8(Y)
n=4
Z=int32(*_u8(a,uint32(f+H<<(uint(n)%32)&48+int32(uint32(E)>>(uint(n)%32)))))
*_u8(a,uint32(e)+1)=uint8(Z)
aa=int32(*_u8(a,uint32(f+E<<(uint(F)%32)&60+int32(uint32(G)>>6))))
*_u8(a,uint32(e)+2)=uint8(aa)
t=r+n
u=e+n
if l0==0{i=u
j=t
}else{ab=base.I32_rem_s(h+(q+3),int32(48))
if ab!=0{i=u
j=t
}else{ac=int32(*_u8(a,uint32(l0)+88))
if ac&1!=0{i=u
j=t
}else{ad=10
*_u8(a,uint32(e)+4)=uint8(ad)
I=5
i=e+I
j=r+I
}
}
}
J=h+3
if h+5<l3{e=i
h=J
r=j
continue
}
break
break
}
K=3
L=l3-K
ae=base.I32_rem_u_s(L,K)
b=i
k=J
g=j
N=L-ae+5
}
switch k^ -1+l3{case 0:O=int32(*_u8(a,uint32(l2+k)))
af=15677
*_u16(a,uint32(b)+2)=uint16(af)
ag=int32(*_u8(a,uint32(O+l)))
*_u8(a,uint32(b))=uint8(ag)
v=4
ah=int32(*_u8(a,uint32(f+O<<(uint(v)%32)&48)))
*_u8(a,uint32(b)+1)=uint8(ah)
w=g+v
x=b+v
if l0==0{c=w
d=x
}else{ai=base.I32_rem_s(k+q+1,int32(48))
if ai!=0{c=w
d=x
}else{aj=int32(*_u8(a,uint32(l0)+88))
if aj&1!=0{c=w
d=x
}else{ak=10
*_u8(a,uint32(b)+4)=uint8(ak)
P=5
c=g+P
d=b+P
}
}
}
case 1:Q=l2+k
R=int32(*_u8(a,uint32(Q)+1))
S=int32(*_u8(a,uint32(Q)))
al=61
*_u8(a,uint32(b)+3)=uint8(al)
am=int32(*_u8(a,uint32(S+l)))
*_u8(a,uint32(b))=uint8(am)
an=int32(*_u8(a,uint32(f+R<<2&60)))
*_u8(a,uint32(b)+2)=uint8(an)
o=4
ao=int32(*_u8(a,uint32(f+S<<(uint(o)%32)&48+int32(uint32(R)>>(uint(o)%32)))))
*_u8(a,uint32(b)+1)=uint8(ao)
y=g+o
z=b+o
if l0==0{c=y
d=z
}else{ap=base.I32_rem_s(N+q,int32(48))
if ap!=0{c=y
d=z
}else{aq=int32(*_u8(a,uint32(l0)+88))
if aq&1!=0{c=y
d=z
}else{ar=10
*_u8(a,uint32(b)+4)=uint8(ar)
T=5
c=g+T
d=b+T
}
}
}
default:c=g
d=b
}
as=0
*_u8(a,uint32(d))=uint8(as)
return c
}
func Fn18103(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aB,b,aC,aD,l,f,aE,aF,aG,n,o,p,aH,P,aI int32
var q,g,Q,R,S,r,T,U,s,t,V,W,u,v,X,w int32
var x,Y,y,z,Z,aa,ab,ac,ad,ae,af,ag,aJ,A,ah,ai int32
var B,aj,C,D,ak,E,F,al,G,H,am,an,I,aK,aL,ao int32
var J,aM,aN,h,aO,ap,aq,aP,aQ,aR,aS,i,j,ar,K,as int32
var aT,aU,at,L,k,au,aV,aW,aX,av,aw,N,ax,O,ay,aY int32
var aZ,az,aA,a0,a1,d,a2,e int32
c=0
aB=m.G0
b=aB-128
m.G0=b
aC=int32(*(*uint8)(unsafe.Add(a,_consts[140])))
*_u8(a,uint32(b)+124)=uint8(aC)
aD= *(*int32)(unsafe.Add(a,_consts[141]))
*_i32(a,uint32(b)+120)=aD
if l2==c{e=c
goto c
}
if l1!=0{goto f
}
l=9844351
g:if l1!=0{goto h
}
f=9844351
i:aE= *_i32(a,uint32(l2)+4)
if aE==0{goto j
}
n=0
o= *_i32(a,uint32(l2)+4)
p=o-1
aH=int32(*_u8(a,uint32(l2)+16))
if aH&4!=0{goto k
}
if o==0{goto l
}
aJ= *_i32(a,uint32(l2))
A= *_i32(a,uint32(aJ+p<<2))
ah=0
ai=16
B=int32(uint32(A)>>(uint(ai)%32))
if B!=0{goto m
}
aj=ah
n:if B!=0{goto o
}
C=A
p:D=int32(uint32(C)>>8)
if D!=0{goto q
}
ak=0
r:if D!=0{goto s
}
E=C
t:F=int32(uint32(E)>>4)
if F!=0{goto u
}
al=0
v:if F!=0{goto w
}
G=E
x:H=int32(uint32(G)>>2)
if H!=0{goto y
}
am=0
z:if H!=0{goto A
}
an=G
B:I=p<<5|base.B2i32(A!=ah)|aj|ak|al|am+base.B2i32(1<uint32(an))
d:if I<=32{goto C
}
h=Fn17277(m,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if h==0{e=c
goto c
}
ap=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(b)+96)=f
if ap==45{goto D
}
aq=9844351
E: *_i32(a,uint32(b)+100)=aq
aP=Fn17237(m,l0,9732810,b+96)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<=0{d=c
goto b
}
*_i32(a,uint32(b)+80)=b+120
aR=Fn17237(m,l0,8635152,b+80)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<=0{d=c
goto b
}
i=h+base.B2i32(ap==45)
j=int32(*_u8(a,uint32(i)))
if j==0{goto e
}
if uint32(j-65)<26{goto F
}
ar=j
G:K=int32(*_u8(a,uint32(i)+1))
if uint32(K-65)<26{goto H
}
as=K
I: *_i32(a,uint32(b)+72)=as
*_i32(a,uint32(b)+68)=ar
*_i32(a,uint32(b)+64)=9844351
aT=Fn17237(m,l0,9135859,b- -64)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT<=0{d=c
goto b
}
at=int32(*_u8(a,uint32(i)+2))
if at==0{goto e
}
L=1
k=i+2
au=at
J:if L&15!=0{goto K
}
*_i32(a,uint32(b)+48)=b+120
aV=Fn17237(m,l0,8635123,b+48)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV<=0{d=c
goto b
}
aX=int32(*_u8(a,uint32(k)))
av=9844351
aw=aX
L:N=aw&255
if uint32(N-65)<26{goto M
}
ax=N
N:O=int32(*_u8(a,uint32(k+1)))
if uint32(O-65)<26{goto O
}
ay=O
P: *_i32(a,uint32(b)+40)=ay
*_i32(a,uint32(b)+36)=ax
*_i32(a,uint32(b)+32)=av
aY=Fn17237(m,l0,9135859,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<=0{d=c
goto b
}
az=k+2
aA=int32(*_u8(a,uint32(az)))
if aA!=0{L=L+1
k=az
au=aA
goto J
}
e:a0=Fn17237(m,l0,9843598,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=base.B2i32(0<a0)
b:Fn18829(m,h,9133638,824)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
e=d
c:m.G0=b+128
return e
f:l=9718121
goto g
h:f=l1
goto i
j: *_i32(a,uint32(b)+116)=l
*_i32(a,uint32(b)+112)=f
aF=Fn17237(m,l0,9793675,b+112)
a=m.M
aG=m.ExcPending
if aG==0{e=aF
goto c
}
a:return 0
k:P= *_i32(a,uint32(l2)+8)
if 0<P{goto Q
}
af=n
R:if o!=0{goto S
}
ag=0
T:I=ag
goto d
Q:aI= *_i32(a,uint32(l2))
q=aI
g=p
Q=n
R=P
S=n
U:if g!=0{goto V
}
r= -1
W:T=0
U=16
s= *_i32(a,uint32(q))
t=int32(uint32(s)>>(uint(U)%32))
if t!=0{goto X
}
V=T
Y:W=0
if t!=0{goto Z
}
u=s
aa:v=int32(uint32(u)>>8)
if v!=0{goto ab
}
X=W
ac:if v!=0{goto ad
}
w=u
ae:x=int32(uint32(w)>>4)
if x!=0{goto af
}
Y=0
ag:if x!=0{goto ah
}
y=w
ai:z=int32(uint32(y)>>2)
if z!=0{goto aj
}
Z=0
ak:if z!=0{goto al
}
aa=y
am:if g!=0{goto an
}
ab=V|base.B2i32(s!=W)|X|Y|Z+base.B2i32(1<uint32(aa))
ao:ac=(r^-1)&32+Q+ab
ad=1
ae=R-ad
if ae!=0{q=q+4
g=g-ad
Q=ac
R=ae
S=r
goto U
}
af=ac
goto R
V:r=S
goto W
X:V=U
goto Y
Z:u=t
goto aa
ab:X=8
goto ac
ad:w=v
goto ae
af:Y=4
goto ag
ah:y=x
goto ai
aj:Z=2
goto ak
al:aa=z
goto am
an:ab=T
goto ao
S:ag=af
goto T
l:I=0
goto d
m:aj=ai
goto n
o:C=B
goto p
q:ak=8
goto r
s:E=D
goto t
u:al=4
goto v
w:G=F
goto x
y:am=2
goto z
A:an=H
goto B
C:aK= *_i32(a,uint32(l2))
aL= *_i32(a,uint32(l2)+12)
ao= *_i32(a,uint32(aK))
*_i32(a,uint32(b+20))=ao
if aL!=0{goto ap
}
J=9844351
aq: *_i32(a,uint32(b+16))=J
*_i32(a,uint32(b)+12)=ao
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+4)=l
*_i32(a,uint32(b))=f
aM=Fn17237(m,l0,9823357,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e=aM
goto c
ap:J=9510599
goto aq
D:aq=9527996
goto E
F:ar=j|32
goto G
H:as=K|32
goto I
K:av=9362624
aw=au
goto L
M:ax=N|32
goto N
O:ay=O|32
goto P
}
func Fn18305(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,x,y,z,A,B,C,p,q,b,c,d,D,N int32
var E,O,e,P,r,Q,F,n,s,R,f,G,S,t,T,U int32
var g,V,W,H,X,h,I,Y,J,Z,aa,i,ab,ac,ad,j int32
var ae,af,K,ag,k,ah,ai,aj,l,ak,L,al,am,o,an,ao int32
var ap,aq int32
u= *_i32(a,uint32(l1)+32)
v= *_i32(a,uint32(l1)+28)
w= *_i32(a,uint32(l1)+24)
x= *_i32(a,uint32(l1)+20)
y= *_i32(a,uint32(l1)+16)
z= *_i32(a,uint32(l1)+12)
A= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1))
p= *_i32(a,uint32(l1)+36)
q=19
b=25
c=26
d=((u+(v+(w+(x+(y+(z+(A+(B+(C+(p*q+16777216)>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+p)>>(uint(b)%32)*q+C
*_u8(a,uint32(l0))=uint8(d)
D=16
N=int32(uint32(d)>>(uint(D)%32))
*_u8(a,uint32(l0)+2)=uint8(N)
E=8
O=int32(uint32(d)>>(uint(E)%32))
*_u8(a,uint32(l0)+1)=uint8(O)
e=B+d>>(uint(c)%32)
P=int32(uint32(e)>>14)
*_u8(a,uint32(l0)+5)=uint8(P)
r=6
Q=int32(uint32(e)>>(uint(r)%32))
*_u8(a,uint32(l0)+4)=uint8(Q)
F=24
n=3
s=2
R=int32(uint32(d)>>(uint(F)%32))&n|e<<(uint(s)%32)
*_u8(a,uint32(l0)+3)=uint8(R)
f=A+e>>(uint(b)%32)
G=13
S=int32(uint32(f)>>(uint(G)%32))
*_u8(a,uint32(l0)+8)=uint8(S)
t=5
T=int32(uint32(f)>>(uint(t)%32))
*_u8(a,uint32(l0)+7)=uint8(T)
U=f<<(uint(n)%32)|int32(uint32(e&29360128)>>22)
*_u8(a,uint32(l0)+6)=uint8(U)
g=z+f>>(uint(c)%32)
V=int32(uint32(g)>>11)
*_u8(a,uint32(l0)+11)=uint8(V)
W=int32(uint32(g)>>(uint(n)%32))
*_u8(a,uint32(l0)+10)=uint8(W)
H=21
X=g<<(uint(t)%32)|int32(uint32(f&65011712)>>(uint(H)%32))
*_u8(a,uint32(l0)+9)=uint8(X)
h=y+g>>(uint(b)%32)
I=18
Y=int32(uint32(h)>>(uint(I)%32))
*_u8(a,uint32(l0)+15)=uint8(Y)
J=10
Z=int32(uint32(h)>>(uint(J)%32))
*_u8(a,uint32(l0)+14)=uint8(Z)
aa=int32(uint32(h)>>(uint(s)%32))
*_u8(a,uint32(l0)+13)=uint8(aa)
i=x+h>>(uint(c)%32)
*_u8(a,uint32(l0)+16)=uint8(i)
ab=h<<(uint(r)%32)|int32(uint32(g&33030144)>>(uint(q)%32))
*_u8(a,uint32(l0)+12)=uint8(ab)
ac=int32(uint32(i)>>(uint(D)%32))
*_u8(a,uint32(l0)+18)=uint8(ac)
ad=int32(uint32(i)>>(uint(E)%32))
*_u8(a,uint32(l0)+17)=uint8(ad)
j=w+i>>(uint(b)%32)
ae=int32(uint32(j)>>15)
*_u8(a,uint32(l0)+21)=uint8(ae)
af=int32(uint32(j)>>7)
*_u8(a,uint32(l0)+20)=uint8(af)
K=1
ag=int32(uint32(i)>>(uint(F)%32))&K|j<<(uint(K)%32)
*_u8(a,uint32(l0)+19)=uint8(ag)
k=v+j>>(uint(c)%32)
ah=int32(uint32(k)>>(uint(G)%32))
*_u8(a,uint32(l0)+24)=uint8(ah)
ai=int32(uint32(k)>>(uint(t)%32))
*_u8(a,uint32(l0)+23)=uint8(ai)
aj=k<<(uint(n)%32)|int32(uint32(j&58720256)>>23)
*_u8(a,uint32(l0)+22)=uint8(aj)
l=u+k>>(uint(b)%32)
ak=int32(uint32(l)>>12)
*_u8(a,uint32(l0)+27)=uint8(ak)
L=4
al=int32(uint32(l)>>(uint(L)%32))
*_u8(a,uint32(l0)+26)=uint8(al)
am=l<<(uint(L)%32)|int32(uint32(k&31457280)>>(uint(H)%32))
*_u8(a,uint32(l0)+25)=uint8(am)
o=p+l>>(uint(c)%32)
an=int32(uint32(o)>>(uint(J)%32))
*_u8(a,uint32(l0)+30)=uint8(an)
ao=int32(uint32(o)>>(uint(s)%32))
*_u8(a,uint32(l0)+29)=uint8(ao)
ap=int32(uint32(o&33292288)>>(uint(I)%32))
*_u8(a,uint32(l0)+31)=uint8(ap)
aq=o<<(uint(r)%32)|int32(uint32(l&66060288)>>20)
*_u8(a,uint32(l0)+28)=uint8(aq)
return
}
func Fn18320(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var F,G,b,H,c,I,d,h,J,K,L,N,x,O,P,Q int64
var R,y,S,T,U,V,z,W,X,Y,Z,A,aa,ab,ac,ad int64
var B,ae,af,ag,ah,C,ai,aj,ak,al,D,e,f,i,j,k int64
var g,l,n,o,p,q,r,s,t,u,v,w,E int64
F=int64(*_u32(a,uint32(l1)))
G=int64(*_u8(a,uint32(l1)+4))
b=32
H=int64(*_u8(a,uint32(l1)+5))
c=40
I=int64(*_u8(a,uint32(l1)+6))
d=48
h=F|G<<(uint(b)%64)|H<<(uint(c)%64)|I<<(uint(d)%64)
*_i64(a,uint32(l0))=h
J=int64(*_u32(a,uint32(l1)+7))
K=int64(*_u8(a,uint32(l1)+11))
L=int64(*_u8(a,uint32(l1)+12))
N=int64(*_u8(a,uint32(l1)+13))
x=J|K<<(uint(b)%64)|L<<(uint(c)%64)|N<<(uint(d)%64)
*_i64(a,uint32(l0)+8)=x
O=int64(*_u32(a,uint32(l1)+14))
P=int64(*_u8(a,uint32(l1)+18))
Q=int64(*_u8(a,uint32(l1)+19))
R=int64(*_u8(a,uint32(l1)+20))
y=O|P<<(uint(b)%64)|Q<<(uint(c)%64)|R<<(uint(d)%64)
*_i64(a,uint32(l0)+16)=y
S=int64(*_u32(a,uint32(l1)+21))
T=int64(*_u8(a,uint32(l1)+25))
U=int64(*_u8(a,uint32(l1)+26))
V=int64(*_u8(a,uint32(l1)+27))
z=S|T<<(uint(b)%64)|U<<(uint(c)%64)|V<<(uint(d)%64)
*_i64(a,uint32(l0)+24)=z
W=int64(*_u32(a,uint32(l1)+28))
X=int64(*_u8(a,uint32(l1)+32))
Y=int64(*_u8(a,uint32(l1)+33))
Z=int64(*_u8(a,uint32(l1)+34))
A=W|X<<(uint(b)%64)|Y<<(uint(c)%64)|Z<<(uint(d)%64)
*_i64(a,uint32(l0)+32)=A
aa=int64(*_u32(a,uint32(l1)+35))
ab=int64(*_u8(a,uint32(l1)+39))
ac=int64(*_u8(a,uint32(l1)+40))
ad=int64(*_u8(a,uint32(l1)+41))
B=aa|ab<<(uint(b)%64)|ac<<(uint(c)%64)|ad<<(uint(d)%64)
*_i64(a,uint32(l0)+40)=B
ae=int64(*_u32(a,uint32(l1)+42))
af=int64(*_u8(a,uint32(l1)+46))
ag=int64(*_u8(a,uint32(l1)+47))
ah=int64(*_u8(a,uint32(l1)+48))
C=ae|af<<(uint(b)%64)|ag<<(uint(c)%64)|ah<<(uint(d)%64)
*_i64(a,uint32(l0)+48)=C
ai=int64(*_u32(a,uint32(l1)+49))
aj=int64(*_u8(a,uint32(l1)+53))
ak=int64(*_u8(a,uint32(l1)+54))
al=int64(*_u8(a,uint32(l1)+55))
D=ai|(aj<<(uint(b)%64)|ak<<(uint(c)%64))|al&255<<(uint(d)%64)
*_i64(a,uint32(l0)+56)=D
e=72057594037927935
f=1
i=base.I64_extend_i32_u(base.B2i32(uint64(h-e)<uint64(h)))-f
j=i+x
k=i+base.I64_extend_i32_u(base.B2i32(uint64(j)<uint64(i)))+base.I64_extend_i32_u(base.B2i32(uint64(j-e)<uint64(j)))-f
g=63
l=k+y
n=k>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(l)<uint64(k)))+base.I64_extend_i32_u(base.B2i32(uint64(l-e)<uint64(l)))-f
o=n+z
p=n>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(o)<uint64(n)))+base.I64_extend_i32_u(base.B2i32(uint64(o-e)<uint64(o)))-f
q=p+A
r=p>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(q)<uint64(p)))+base.I64_extend_i32_u(base.B2i32(uint64(q-72057594037927934)<uint64(q)))-f
s=r+B
t=r>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(s)<uint64(r)))+base.I64_extend_i32_u(base.B2i32(uint64(s-e)<uint64(s)))-f
u=t+C&e
v=t>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(t)))+base.I64_extend_i32_u(base.B2i32(uint64(u-e)<uint64(u)))-f
w=v+D
if v>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w)<uint64(v)))+base.I64_extend_i32_u(base.B2i32(uint64(w-e)<uint64(w)))!=f{E= -1
}else{E=0
}
return E
}
func Fn18560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,y,z,A,c,B,C,f,k,l,i,D,E,F,G,H int32
var j,n,g,I,J,K,o,L,N,O,b,p,q,P,Q,R int32
var S,T,U,V,W,r,X,s,Y,h,Z,aa,ab,t,ac,ad int32
var ae,af,ag,ah,u,ai,aj,ak,al,am,an,ao,ap,aq,ar,v int32
var w,as,at,au,av,aw,ax,ay,x,d int32
e=0
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
c=A-48
m.G0=c
if l0==0{d=e
goto b
}
B= *_i32(a,uint32(l1)+12)
if B==0{goto g
}
h:f= *_i32(a,uint32(l1)+48)
if f==0{d=e
goto b
}
k= *_i32(a,uint32(l1)+52)
l= *_i32(a,uint32(f)+12)
i= *_i32(a,uint32(l1))
switch i+1{case 0:j=l
goto i
case 1:goto j
default:}
G=Fn19057(m,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=G
i:n= *_i32(a,uint32(l0))
if n==0{goto k
}
Fn18565(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0))
b=0
p=O
l:q=0
P=Fn18561(m,p,i,q,-1,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto m
}
n:if b==0{d=e
goto b
}
v= *_i32(a,uint32(b)+20)
w=1
*_i32(a,uint32(b)+20)=v-w
if v<=w{goto o
}
c:x=0
*_i32(a,uint32(l0))=x
d=x
b:m.G0=c+48
return d
f:base.Wasm_trap_unreachable()
for{}
g:C= *_i32(a,uint32(l1)+52)
if C==0{d=e
goto b
}
goto h
j:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133819,2022,9075441)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+32)=l
Fn17930(m,6,786691,9297404,c+32)
a=m.M
F=m.ExcPending
if F==0{d=e
goto b
}
a:return 0
k:g=Fn18566(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0))=g
if g!=0{b=g
p=g
goto l
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133819,2036,9075441)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=0
Fn17930(m,6,524294,o,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=e
goto b
m:if k!=0{goto p
}
q:d=1
goto b
d:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9133819,2076,9075441)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(c))=j
Fn17930(m,6,205,8620691,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto n
e:Fn18622(m,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
p:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+8)
T= *_i32(a,uint32(S)+152)
if T==0{goto r
}
r= *_i32(a,uint32(f)+20)
if r==0{goto s
}
X= *_i32(a,uint32(r)+40)
s=X
t:Y= *_i32(a,uint32(l0))
h=Fn18623(m,s,Y,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if h==0{goto u
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+8)
af= *_i32(a,uint32(ae)+152)
ag=Fn18445(m,f,k,135,af,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto e
}
u= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(u)+8)
aj= *_i32(a,uint32(ai)+144)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,u)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0))
*_i32(a,uint32(am)+64)=ak
Fn18622(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto q
r:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9133819,2049,9075441)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+16)=j
Fn17930(m,6,206,8620691,c+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
s:s=0
goto t
u:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9133819,2060,9075441)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t=0
Fn17930(m,6,524294,t,t)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto e
o:Fn18565(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn18789(m,17,b,b+40)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+24)
Fn19031(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+28)
Fn19451(m,aw,11585)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn18829(m,b,9133819,1769)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
goto c
}
func Fn19321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,q,g,r,s,t,u,v,w,x,y,z,A,f,B,C int32
var D,E,k,F,G,H,I,J,K,L,N,O,P,Q,l,R int32
var S,T,U,V,W,h,X,Y,Z,aa,ab,ac,ad,ae,d,af int32
var ag,e,ah,ai,n,aj,ak,o,al,am,an,ao,ap,aq,ar,as int32
var at,au,p,av,aw,ax,ay,az,aA,b,c,aB,i int32
_,_,_=af,ap,az
j=0
q=m.G0
g=q-16
m.G0=g
r=Fn17217(m,l0,l3,128)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto c
}
if l1!=0{goto f
}
if l2!=0{goto e
}
x=Fn17213(m,l0,9825287)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=base.B2i32(0<x)
d:m.G0=g+16
return i
b:Fn17140(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
i=b
goto d
c:b=0
c=j
goto b
a:return 0
e:z=Fn17213(m,l0,9843598)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z<=0{goto c
}
if l1!=0{goto g
}
f=l3
h:B=Fn17217(m,l0,f,128)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto c
}
D=Fn17213(m,l0,9613447)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{goto c
}
k= *_i32(a,uint32(l2))
if k!=0{goto i
}
I=Fn17213(m,l0,9515767)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<=0{goto c
}
j:K=Fn17213(m,l0,9843598)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{goto c
}
N=Fn17217(m,l0,f,128)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto c
}
P=Fn17213(m,l0,9613430)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{goto c
}
l= *_i32(a,uint32(l2)+4)
if l!=0{goto k
}
ad=Fn17213(m,l0,9515757)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<=0{goto l
}
m:d=0
n:af=Fn17213(m,l0,9843598)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=0
ah=Fn17217(m,l0,f,128)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{b=e
c=d
goto b
}
if l1!=0{goto o
}
n=9844351
p: *_i32(a,uint32(g))=n
aj=Fn17237(m,l0,8432652,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj<=0{b=e
c=d
goto b
}
o= *_i32(a,uint32(l2)+8)
if o!=0{goto q
}
an=Fn17213(m,l0,9515744)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an<=0{b=e
c=d
goto b
}
r:ap=Fn17213(m,l0,9843598)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn17217(m,l0,f,128)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{b=e
c=d
goto b
}
at=Fn17213(m,l0,8432671)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{b=e
c=d
goto b
}
p= *_i32(a,uint32(l2)+12)
if p!=0{goto s
}
ax=Fn17213(m,l0,9515782)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{b=e
c=d
goto b
}
t:az=Fn17213(m,l0,9843598)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=1
c=d
goto b
f:if l2==0{goto u
}
v=Fn17213(m,l0,9361047)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<v{goto e
}
i=0
goto d
u:t=Fn17213(m,l0,9730549)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=base.B2i32(0<t)
goto d
g:f=l3+2
goto h
i:F= *_i32(a,uint32(k))
G=Fn17011(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto c
}
goto j
l:b=0
c=j
goto b
k:R= *_i32(a,uint32(l))
S=Fn17011(m,l0,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<=0{goto c
}
U=Fn17213(m,l0,9605922)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{goto c
}
W= *_i32(a,uint32(l2)+4)
h=Fn17149(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h!=0{goto v
}
ab=Fn17213(m,l0,9313725)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<ab{goto m
}
b=0
c=0
goto b
v:Y= *_i32(a,uint32(h))
Z=Fn17011(m,l0,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 0<Z{d=h
goto n
}
b=0
c=h
goto b
o:n=8771796
goto p
q:al=Fn17067(m,l0,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<al{goto r
}
b=e
c=d
goto b
s:av=Fn17067(m,l0,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<av{goto t
}
b=e
c=d
goto b
}
func Fn20254(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,D,E,F,G,o,p,q,H,I,k,J,r,K,c int32
var w,b,L,N,O,P,Q,R,x,h,s,S,y,T,z,i int32
var U,t,V,A,W,e,u,X,v,Y,Z,aa,ab,ac,ad,ae int32
var j,af,ag,ah,ai,aj,f,ak,al,am,an,ao,ap,aq,ar,g int32
var l int32
var B,as,at,C,au,av int64
d=0
n= *_i32(a,uint32(l0)+84)
D= *_i32(a,uint32(l0)+76)
Fn18028(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+72)
Fn18028(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(l0)+72)=0
o=int32(uint32(l2)>>1)
switch o-16{case 0:p=9323491
q=9223971
goto d
default:l=d
case 8:goto g
case 16:goto h
}
e:return l
a:return 0
d:H=Fn18049(m,n,p,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+76)=H
k=Fn18049(m,n,q,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+72)=k
r= *_i32(a,uint32(l0)+76)
if r==0{l=d
goto e
}
if k==0{l=d
goto e
}
K=m.G0
c=K-96
m.G0=c
w=16
*_i32(a,uint32(c)+92)=w
b=l0+w
if b==0{g=d
goto c
}
B=0
*_i64(a,uint32(b)+8)=B
*_i64(a,uint32(b))=B
L= *_i32(a,uint32(b)+32)
Fn18030(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+40)
Fn18459(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+36)
Fn18470(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=0
*_i32(a,uint32(b)+40)=x
*_i64(a,uint32(b)+32)=0
if l1==x{g=d
goto c
}
if r==0{g=d
goto c
}
if k==0{g=d
goto c
}
h=c+32
s=Fn18079(m,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
y=0
if s==y{z=y
goto i
}
T=Fn37997(m,s)
a=m.M
z=T
i: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=z
*_i32(a,uint32(h)+8)=s
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8667458
i=c+12
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=o
*_i32(a,uint32(i)+8)=l1
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=8418371
U= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+68)=U
as= *_i64(a,uint32(c)+20)
*_i64(a,uint32(c)+60)=as
at= *_i64(a,uint32(c)+12)
*_i64(a,uint32(c)+52)=at
t=c+12
*_i32(a,uint32(t)+16)=0
C=0
*_i64(a,uint32(t)+8)=C
*_i64(a,uint32(t))=C
V= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+88)=V
au= *_i64(a,uint32(c)+20)
*_i64(a,uint32(c)+80)=au
av= *_i64(a,uint32(c)+12)
*_i64(a,uint32(c)+72)=av
A=Fn18029(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+32)=A
e=0
if A==e{f=e
goto b
}
u=Fn18468(m,n,9324086,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+36)=u
if u==0{f=e
goto b
}
v=Fn18458(m,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+40)=v
if v==0{f=e
goto b
}
Z=Fn18465(m,v,c+32)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{f=e
goto b
}
ab= *_i32(a,uint32(b)+32)
ac=Fn18041(m,ab,k,l1+o,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{f=e
goto b
}
ae= *_i32(a,uint32(b)+40)
j=Fn18460(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if j==0{f=e
goto b
}
ag=Fn18463(m,j,24405840,16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto j
}
f:f=j
b:ak= *_i32(a,uint32(b)+32)
Fn18030(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+32)=0
am= *_i32(a,uint32(b)+40)
Fn18459(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+40)=0
Fn18459(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+36)
Fn18470(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+36)=0
g=d
c:m.G0=c+96
l=g
goto e
h:p=9323543
q=9224013
goto d
g:p=9323774
q=9224063
goto d
k:Fn18459(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i64(a,uint32(b)+44)=8589934591
g=1
goto c
j:ai=Fn18464(m,j,b,c+92,16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto k
}
goto f
goto f
}
func Fn21044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,c,r,s,t,u,g,v,w,h,x,y,z,i,A,B int32
var C,b,D,E,F,j,G,H,I,J,k,K,L,N,l,O int32
var P,Q,R,n,S,T,o,U,V,d,W,e,X,Y,p,Z int32
var aa,ab,q,ac int32
f=0
if uint32(l1)<16{e=f
goto c
}
c= *_i32(a,uint32(l0))
r=int32(*_u8(a,uint32(c)))
switch r-6{case 0:goto i
case 1:goto j
default:e=f
}
c:return e
b:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9122138,247,8677805)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=0
Fn17930(m,9,116,q,q)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return-1
k:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9122138,184,8677805)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=0
Fn17930(m,9,120,p,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
d: *_i32(a,uint32(l5))=h
x=int32(*_u8(a,uint32(c)+1))
if x!=2{goto l
}
B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2))=B
C= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l3))=C
b= *_i32(a,uint32(l2))
if b<=843141969{goto m
}
if base.B2i32(b!=843141970)&base.B2i32(b!=844321604)!=0{goto e
}
H= *_i32(a,uint32(l5))
if H!=1{goto f
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9122138,217,8677805)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
Fn17930(m,9,120,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
j:w= *_i32(a,uint32(l5))
if w==1{goto k
}
h=0
goto d
i:s= *_i32(a,uint32(l5))
if s!=0{h=1
goto d
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9122138,176,8677805)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn17930(m,9,119,g,g)
a=m.M
v=m.ExcPending
if v==0{return 0
}
a:return 0
l:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122138,196,8677805)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,9,117,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
f:if b<=843141969{goto n
}
if b==843141970{goto g
}
if b!=844321604{goto b
}
o:P= *_i32(a,uint32(l4))
if P!=0{o=1
goto h
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9122138,232,8677805)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
n=0
Fn17930(m,9,131,n,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
e:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9122138,223,8677805)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,9,116,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return-1
m:if base.B2i32(b!=826364754)&base.B2i32(b!=827544388)!=0{goto e
}
D= *_i32(a,uint32(l5))
if D!=0{goto f
}
Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9122138,209,8677805)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=0
Fn17930(m,9,119,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
p:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9122138,240,8677805)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=0
Fn17930(m,9,132,d,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=d
goto c
h: *_i32(a,uint32(l0))=c+16
*_i32(a,uint32(l4))=o
return 1
g:T= *_i32(a,uint32(l4))
if T==1{goto p
}
o=0
goto h
n:if b==826364754{goto g
}
if b==827544388{goto o
}
goto b
goto b
}
func Fn21548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,o,b,j,h,d,c,p,q,r,s,t,u,v,w,x int32
var k,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,e,l,n,Q,R,f int32
var g int64
i=0
o=m.G0
b=o-128
m.G0=b
if l0==i{f=i
goto c
}
g=0
*_i64(a,uint32(b)+120)=g
*_i64(a,uint32(b)+112)=g
*_i64(a,uint32(b)+104)=g
*_i64(a,uint32(b)+96)=g
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=g
*_i64(a,uint32(b)+72)=g
if l1==0{goto d
}
j= *_i32(a,uint32(l1))
if j==0{goto d
}
h=l1
d=j
c=i
e:p=int32(*_u8(a,uint32(d)))
switch p-100{case 0:goto f
default:e=c
case 5:goto g
case 7:goto h
case 9:goto i
case 15:goto j
}
b:l=h+20
n= *_i32(a,uint32(l))
if n!=0{h=l
d=n
c=e
goto e
}
d:Q=Fn21542(m,l0,b+72)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=Q
c:m.G0=b+128
return f
j:K=Fn37990(m,8498094,d+1)
a=m.M
if K!=0{e=c
goto b
}
L= *_i32(a,uint32(b)+88)
if L!=0{goto k
}
*_i32(a,uint32(b)+88)=h
e=c
goto b
i:F=Fn37990(m,8986118,d+1)
a=m.M
if F!=0{e=c
goto b
}
G= *_i32(a,uint32(b)+72)
if G!=0{goto l
}
*_i32(a,uint32(b)+72)=h
e=c
goto b
h:y=int32(*_u8(a,uint32(d)+1))
if y!=101{e=c
goto b
}
z=int32(*_u8(a,uint32(d)+2))
if z!=121{e=c
goto b
}
A=int32(*_u8(a,uint32(d)+3))
if A!=0{e=c
goto b
}
B= *_i32(a,uint32(b)+84)
if B!=0{goto m
}
*_i32(a,uint32(b)+84)=h
e=c
goto b
g:u=Fn37990(m,8706198,d+1)
a=m.M
if u!=0{e=c
goto b
}
if 5<=c{goto n
}
*_i32(a,uint32(b+104+c<<2))=h
k=c+1
*_i32(a,uint32(b)+124)=k
e=k
goto b
f:q=Fn37990(m,8464904,d+1)
a=m.M
if q!=0{e=c
goto b
}
Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9111922,314,8672422)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=d
Fn17930(m,57,524556,9028352,b)
a=m.M
t=m.ExcPending
if t==0{f=0
goto c
}
a:return 0
n:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9111922,323,8672422)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+20)=5
*_i32(a,uint32(b)+16)=d
Fn17930(m,57,126,8590149,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=0
goto c
m:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9111922,357,8672422)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+32)=d
Fn17930(m,57,252,9040380,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
goto c
l:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9111922,370,8672422)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+48)=d
Fn17930(m,57,252,9040380,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=0
goto c
k:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9111922,381,8672422)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+64)=d
Fn17930(m,57,252,9040380,b- -64)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
goto c
}
func Fn22848(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,c,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,d,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
_,_,_,_,_,_=t,v,K,N,af,ah
if l1==0{goto d
}
e=int32(*_u8(a,uint32(l1)+10))
if e!=0{goto d
}
f= *_i32(a,uint32(l1)+28)
Fn22851(m,l0,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b= *_i32(a,uint32(l1))
if b==0{goto b
}
if l0==0{goto e
}
h= *_i32(a,uint32(l0)+356)
if uint32(h)<=uint32(b){goto f
}
i= *_i32(a,uint32(l0)+348)
if uint32(i)<=uint32(b){goto k
}
k= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(k){goto f
}
l= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=l
*_i32(a,uint32(l0)+336)=b
b:c= *_i32(a,uint32(l1)+4)
if c==0{goto c
}
if l0==0{goto g
}
z= *_i32(a,uint32(l0)+356)
if uint32(z)<=uint32(c){goto h
}
A= *_i32(a,uint32(l0)+348)
if uint32(A)<=uint32(c){goto l
}
C= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(C){goto h
}
D= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=D
*_i32(a,uint32(l0)+336)=c
c:d= *_i32(a,uint32(l1)+12)
if d!=0{goto m
}
n:S= *_i32(a,uint32(l1)+16)
Fn22854(m,l0,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l0==0{goto i
}
U= *_i32(a,uint32(l0)+356)
if uint32(U)<=uint32(l1){goto j
}
V= *_i32(a,uint32(l0)+348)
if uint32(V)<=uint32(l1){goto o
}
X= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(X){goto j
}
Y= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=Y
*_i32(a,uint32(l0)+336)=l1
return
d:return
a:return
e:p= *(*int32)(unsafe.Add(a,_consts[142]))
if p!=0{goto p
}
q:x= *(*int32)(unsafe.Add(a,_consts[143]))
m.T0[x].(func(*base.Module,int32))(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:n= *_i32(a,uint32(l0)+528)
if n==0{goto e
}
Fn22852(m,l0,b)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
k:j= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=j
*_i32(a,uint32(l0)+344)=b
goto b
p:q= *(*int32)(unsafe.Add(a,_consts[144]))
r=m.T0[q].(func(*base.Module,int32)int32)(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=28166848
u= *(*int32)(unsafe.Add(a,_consts[145]))
*(*int32)(unsafe.Add(a,_consts[145]))=u-r
v=28166884
w= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=w-1
goto q
g:G= *(*int32)(unsafe.Add(a,_consts[142]))
if G!=0{goto r
}
s:P= *(*int32)(unsafe.Add(a,_consts[143]))
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
h:E= *_i32(a,uint32(l0)+528)
if E==0{goto g
}
Fn22852(m,l0,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
l:B= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=B
*_i32(a,uint32(l0)+344)=c
goto c
r:H= *(*int32)(unsafe.Add(a,_consts[144]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[145]))
*(*int32)(unsafe.Add(a,_consts[145]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=O-1
goto s
m:Fn22853(m,l0,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto n
i:ab= *(*int32)(unsafe.Add(a,_consts[142]))
if ab!=0{goto t
}
u:aj= *(*int32)(unsafe.Add(a,_consts[143]))
m.T0[aj].(func(*base.Module,int32))(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
j:Z= *_i32(a,uint32(l0)+528)
if Z==0{goto i
}
Fn22852(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
o:W= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=W
*_i32(a,uint32(l0)+344)=l1
return
t:ac= *(*int32)(unsafe.Add(a,_consts[144]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[145]))
*(*int32)(unsafe.Add(a,_consts[145]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=ai-1
goto u
}
func Fn23698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,J,K,L,b,k,r,j,i,s,t,u,N,f,v,O int32
var w,P,x,y,Q,R,S,e,c,g,z,l,A,T,U,V int32
var W,X,B,C,Y,n,o,Z,aa,D,ab,E,ac,h,ad,F int32
var G,ae,af,p,ag,H,ah,I,ai,aj,ak,al,am,d,an,ao int32
var ap int32
q=0
J=m.G0
K=m.G4
if J-K<65536{goto e
}
L=m.G0
b=L-48
m.G0=b
k=0
*_i32(a,uint32(b)+44)=k
*_i32(a,uint32(b)+40)=k
*_i32(a,uint32(b)+36)=k
r=int32(*_u8(a,uint32(l1)))
if r!=139{goto f
}
I= *_i32(a,uint32(l1)+20)
ai= *_i32(a,uint32(I)+24)
*_i32(a,uint32(b)+4)=ai
*_i32(a,uint32(b)+12)=l0
aj= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=aj
ak= *_i32(a,uint32(I)+20)
al= *_i32(a,uint32(ak)+8)
am=Fn23698(m,b,al,b+44,b+40,b+36)
a=m.M
d=am
a:if l2!=0{goto g
}
h:m.G0=b+48
return d
e:base.Wasm_trap_unreachable()
for{}
f:if r!=168{d=q
goto a
}
j=int32(*_i16(a,uint32(l1)+32))
i=l0
s=q
i:t= *_i32(a,uint32(i)+4)
u= *_i32(a,uint32(t))
if 0<u{goto j
}
k:P= *_i32(a,uint32(i)+12)
e=P
c=0
g=s
c:if c!=0{goto l
}
z=e
m:if z!=0{i=e
s=g
goto i
}
l=0
if c==l{d=l
goto a
}
if g!=0{goto n
}
if 0<=j{C=j
goto d
}
B=int32(*_i16(a,uint32(c)+32))
if 0<=B{C=B
goto d
}
*_i32(a,uint32(b)+36)=9016641
h=9232961
b:ad= *_i32(a,uint32(c))
*_i32(a,uint32(b)+40)=ad
F= *_i32(a,uint32(e))
if F==0{d=h
goto a
}
G= *_i32(a,uint32(c)+60)
if G==0{d=h
goto a
}
ae= *_i32(a,uint32(F))
af= *_i32(a,uint32(ae)+16)
p=af+12
o:ag= *_i32(a,uint32(p))
H=p+16
if G!=ag{p=H
goto o
}
ah= *_i32(a,uint32(H-28))
*_i32(a,uint32(b)+44)=ah
d=h
goto a
p:x= *_i32(a,uint32(f-36))
y=0
Q=int32(*_u8(a,uint32(f-31)))
if Q&4==y{e=i
c=x
g=y
goto c
}
R= *_i32(a,uint32(f))
S= *_i32(a,uint32(R))
e=i
c=x
g=S
goto c
j:N= *_i32(a,uint32(l1)+28)
f=t+52
v=u
q:O= *_i32(a,uint32(f-28))
if O==N{goto p
}
w=v-1
if w!=0{f=f+48
v=w
goto q
}
goto k
l:z=0
goto m
n:A= *_i32(a,uint32(g)+20)
T= *_i32(a,uint32(A))
if T<=j{d=l
goto a
}
U= *_i32(a,uint32(g)+24)
*_i32(a,uint32(b)+4)=U
*_i32(a,uint32(b)+12)=e
V= *_i32(a,uint32(e))
*_i32(a,uint32(b))=V
W= *_i32(a,uint32(A+j<<4+8))
X=Fn23698(m,b,W,b+44,b+40,b+36)
a=m.M
d=X
goto a
d:Y= *_i32(a,uint32(c)+4)
n=Y+C*12
o= *_i32(a,uint32(n))
*_i32(a,uint32(b)+36)=o
Z=int32(*_u8(a,uint32(n)+10))
if Z&4!=0{goto r
}
D=0
ab=int32(*_u8(a,uint32(n)+4))
E=int32(uint32(ab)>>4)
if E==D{h=D
goto b
}
ac= *_i32(a,uint32(E<<2)+uint32(_consts[147]))
h=ac
goto b
r:aa=Fn37997(m,o)
a=m.M
h=aa+o+1
goto b
g:an= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l2))=an
ao= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l3))=ao
ap= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l4))=ap
goto h
}
func Fn24114(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,ag,ah,d,ai,H,aj,r,s,e,t,u,j,k,l,I int32
var v,J,K,w,L,x,f,g,y,N,z,A,c,O,P,B int32
var C,h,i,Q,R,S,T,U,ak,al,am,an,ao,ap,aq,ar int32
var as,at int32
var V,W,X,n,D,b,E,o,F,Y,G,Z,aa,ab,ac,au int64
var av,aw,ax,ay,az,aA,aB,aC,p,ad,q,ae int64
_,_=ao,aq
af= *_i32(a,uint32(l0)+44)
if af!=0{goto d
}
V= *_i64(a,uint32(l1)+8)
ag=Fn22857(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto g
}
h:if!(V<=0){*_i32(a,uint32(l0)+44)=7
return
}
d:return
i:H=base.I32_wrap_i64(W)
if H!=0{goto j
}
k:X= *_i64(a,uint32(l1)+8)
if X<2{goto b
}
aj= *_i32(a,uint32(l1)+16)
s=aj
D=X
E=1
t=d
r=s
n=D
b=E
e=t
l:if 0<n{goto m
}
q=n
n:ae=b<<1
if ae<q{s=e
D=q
E=ae
t=r
r=s
n=D
b=E
e=t
goto l
}
T= *_i32(a,uint32(l1)+16)
if e==T{goto b
}
U=base.I32_wrap_i64(q)*24
if U==0{goto b
}
base.MemoryCopy(m,T,e,U)
b:ak= *(*int32)(unsafe.Add(a,_consts[142]))
if ak!=0{goto o
}
p:as= *(*int32)(unsafe.Add(a,_consts[143]))
m.T0[as].(func(*base.Module,int32))(m,d)
a=m.M
at=m.ExcPending
if at==0{goto d
}
a:return
g:W=V*24
d=Fn22859(m,W)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d!=0{goto i
}
goto h
j:base.MemoryFill(m,d,int32(0),H)
goto k
m:o=n
F=0
u=0
q:Y=o-F
if b<Y{goto r
}
G=Y
s:Z=o-(F+base.I64_extend32_s(G))
if b<Z{goto t
}
aa=Z
u:j=base.I32_wrap_i64(aa)
k=base.I32_wrap_i64(G)
l=0
I=base.B2i32(l<k)
if base.B2i32(I==l)&base.B2i32(j<=l)==l{goto v
}
p=o
w:S=u+base.I32_wrap_i64(b)<<1
ad=base.I64_extend_i32_s(S)
if ad<p{o=p
F=ad
u=S
goto q
}
q=p
goto n
r:G=b
goto s
t:aa=b
goto u
v:v=0
J=24
K=u*J
w=r+K
L=w+k*J
x=base.B2i32(v<j)
f=v
g=v
y=I
e:N=24
z=g*N
A=f*N
c=z+(K+e+A)
if x&1==0{goto f
}
if y&1==0{goto c
}
O=w+A
ab= *_i64(a,uint32(O))
P=L+z
ac= *_i64(a,uint32(P))
if ab<ac{goto f
}
if ab!=ac{goto c
}
au= *_i64(a,uint32(O)+8)
av= *_i64(a,uint32(P)+8)
if av<au{goto c
}
f:B=w+A
aw= *_i64(a,uint32(B)+16)
*_i64(a,uint32(c)+16)=aw
ax= *_i64(a,uint32(B)+8)
*_i64(a,uint32(c)+8)=ax
ay= *_i64(a,uint32(B))
*_i64(a,uint32(c))=ay
h=f+1
i=g
x:Q=base.B2i32(i<j)
R=base.B2i32(h<k)
if h<k{x=Q
f=h
g=i
y=R
goto e
}
if i<j{x=Q
f=h
g=i
y=R
goto e
}
aC= *_i64(a,uint32(l1)+8)
p=aC
goto w
c:C=L+z
az= *_i64(a,uint32(C)+16)
*_i64(a,uint32(c)+16)=az
aA= *_i64(a,uint32(C)+8)
*_i64(a,uint32(c)+8)=aA
aB= *_i64(a,uint32(C))
*_i64(a,uint32(c))=aB
h=f
i=g+1
goto x
o:al= *(*int32)(unsafe.Add(a,_consts[144]))
am=m.T0[al].(func(*base.Module,int32)int32)(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=28166848
ap= *(*int32)(unsafe.Add(a,_consts[145]))
*(*int32)(unsafe.Add(a,_consts[145]))=ap-am
aq=28166884
ar= *(*int32)(unsafe.Add(a,_consts[146]))
*(*int32)(unsafe.Add(a,_consts[146]))=ar-1
goto p
}
func Fn24612(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,e,d,l,i,y,z,c,A,f,B,n,C,D,E,F int32
var G,H,o,p,j,q,I,J,r,g,K,L,b,s,k,N int32
var t,O,P,u,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var v,ac,ad,ae,af,ag,ah,ai,aj,ak,al,w,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,x int32
var az int64
_,_,_=G,X,ax
h=0
e=m.G0
d=e+ -64
m.G0=d
l= *_i32(a,uint32(l5)+8)
i=Fn25435(m,l0,base.I64_extend_i32_s(l2))
a=m.M
if i==h{c=h
goto g
}
y=int32(*_u8(a,uint32(i)+92))
if y&2!=0{c=h
goto g
}
z= *_i32(a,uint32(i)+44)
c=z
g:if c==0{goto i
}
o=l+104
p= *_i32(a,uint32(c)+4)
j=0
q= *_i32(a,uint32(o))
if q==j{b=j
goto h
}
I= *_i32(a,uint32(o)+8)
J=base.I32_rem_u_s(p,I)
r=q+J<<2
j:g= *_i32(a,uint32(r))
if g==0{b=j
goto h
}
K= *_i32(a,uint32(g)+8)
if p!=K{r=g
goto j
}
L= *_i32(a,uint32(g)+4)
b=L
h:if b==0{x= -902
goto k
}
s= *_i32(a,uint32(b)+132)
if s==0{goto l
}
t=s
m:O= *_i32(a,uint32(l5)+8)
P=int32(*_u8(a,uint32(c)+1075))
if P&64==0{goto d
}
u= *_i32(a,uint32(c)+2064)
if u!=0{goto n
}
o:R= *_i32(a,uint32(l5))
S= *_i32(a,uint32(R)+8)
if S<=0{goto d
}
T= *_i32(a,uint32(b)+140)
*_i32(a,uint32(d)+56)=l4
*_i32(a,uint32(d)+52)=t
*_i32(a,uint32(d)+48)=T
Fn24491(m,c,l5,8782525,e+-16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:V= *_i32(a,uint32(O))
W= *_i32(a,uint32(b)+140)
X=Fn25526(m,V,W,-902)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:at= *_i32(a,uint32(b)+132)
if at==0{goto p
}
q:aw= *_i32(a,uint32(l))
ax=Fn25516(m,aw,l2,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+104)=az+base.I64_extend_i32_u(l4)
r:x=0
k:m.G0=d- -64
return x
i:A= *_i32(a,uint32(l5)+8)
f= *_i32(a,uint32(A)+4)
if f==0{goto c
}
B=int32(*_u8(a,uint32(f)+1075))
if B&64==0{goto c
}
n= *_i32(a,uint32(f)+2064)
if n!=0{goto s
}
t:D= *_i32(a,uint32(l5))
E= *_i32(a,uint32(D)+8)
if E<=0{goto c
}
*_i32(a,uint32(d))=l2
Fn24491(m,f,l5,8707712,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c:G=Fn25516(m,l0,l2,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto r
s:C= *_i32(a,uint32(n)+4)
if C<=0{goto c
}
goto t
a:return 0
u:Z=int32(*_i8(a,uint32(b)+144))
if 0<=Z{goto v
}
w:ak=int32(*_u8(a,uint32(c)+204))
if ak&1!=0{goto b
}
al=int32(*_u8(a,uint32(c)+1075))
if al&64==0{goto e
}
w= *_i32(a,uint32(c)+2064)
if w!=0{goto x
}
y:an= *_i32(a,uint32(l5))
ao= *_i32(a,uint32(an)+8)
if ao<=0{goto e
}
ap= *_i32(a,uint32(b)+140)
*_i32(a,uint32(d)+32)=ap
Fn24491(m,c,l5,9045787,e+-32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:ar=int32(*_u8(a,uint32(b)+144))
as=ar&127
*_u8(a,uint32(b)+144)=uint8(as)
goto b
l:k=Fn25135(m,c,l3,l4,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+132)=k
if k==0{goto u
}
t=k
goto m
n:Q= *_i32(a,uint32(u)+4)
if Q<=0{goto d
}
goto o
v:aa=int32(*_u8(a,uint32(c)+204))
if aa&1!=0{goto z
}
aj=int32(*_i8(a,uint32(b)+144))
if 0<=aj{goto b
}
goto w
z:ab=int32(*_u8(a,uint32(c)+1075))
if ab&64==0{goto f
}
v= *_i32(a,uint32(c)+2064)
if v!=0{goto A
}
B:ad= *_i32(a,uint32(l5))
ae= *_i32(a,uint32(ad)+8)
if ae<=0{goto f
}
af= *_i32(a,uint32(b)+140)
*_i32(a,uint32(d)+16)=af
Fn24491(m,c,l5,9045815,e+-48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f:ah=int32(*_u8(a,uint32(b)+144))
ai=ah|128
*_u8(a,uint32(b)+144)=uint8(ai)
goto b
A:ac= *_i32(a,uint32(v)+4)
if ac<=0{goto f
}
goto B
x:am= *_i32(a,uint32(w)+4)
if am<=0{goto e
}
goto y
p:au=Fn24630(m,l5,c,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+132)=au
goto q
}
func Fn24811(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,b,p,q,C,D,r,s,E,t,F,G,H,I,J,u int32
var c,v,w,K,x,L,N,O,P,Q,R,y,S,T,U,V int32
var z,W int32
var X,Y,f,Z,aa,d,ab,ac,g,ad,ae,h,af,ag,i,ah int64
var ai,j,aj,ak,al,am,k,an,ao,e,ap,aq,l,ar,as,n int64
var at,A,o,au int64
B=m.G0
b=B-48
m.G0=b
switch l1-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:c=1416
goto b
case 4:goto m
case 5:goto n
case 6:goto o
case 7:goto p
case 8:goto q
case 9:goto r
default:}
if l0==0{goto a
}
c:R=int32(*_u8(a,uint32(l0)+1075))
if R&64==0{goto a
}
y= *_i32(a,uint32(l0)+2064)
if y!=0{goto s
}
U= *(*int32)(unsafe.Add(a,_consts[148]))
if U<=0{goto a
}
t:if uint32(l1)<=10{goto u
}
z=9335841
v: *_i32(a,uint32(b))=z
Fn24494(m,l0,8510365,b)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
a:m.G0=b+48
return
b:v=l0+c
w=l0+1112
ap= *_i64(a,uint32(l2))
aq= *_i64(a,uint32(w))
l=ap-aq
if 9223372036853<l{goto w
}
if l< -9223372036853{goto x
}
ar=int64(*_i32(a,uint32(l2)+8))
as=int64(*_i32(a,uint32(w)+8))
n=ar+l*1000000-as
e:at= *_i64(a,uint32(l0)+1368)
A=n-at
if A<=1{goto y
}
o=A
z:au= *_i64(a,uint32(v))
*_i64(a,uint32(v))=o+au
K=int32(*_u8(a,uint32(l0)+1075))
if K&64==0{goto a
}
x= *_i32(a,uint32(l0)+2064)
if x!=0{goto A
}
O= *(*int32)(unsafe.Add(a,_consts[148]))
if O<=0{goto a
}
B: *_i64(a,uint32(b)+24)=o
P= *_i32(a,uint32(l1<<2)+uint32(_consts[149]))
*_i32(a,uint32(b)+16)=P
Fn24494(m,l0,8531197,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
goto a
m:c=1424
goto b
r:u=l0+1112
al= *_i64(a,uint32(l2))
am= *_i64(a,uint32(u))
k=al-am
if 9223372036853<k{goto C
}
if k< -9223372036853{goto D
}
an=int64(*_i32(a,uint32(l2)+8))
ao=int64(*_i32(a,uint32(u)+8))
e=an+k*1000000-ao
f: *_i64(a,uint32(l0)+1376)=e
*_i64(a,uint32(l0)+1384)=e
goto c
q:c=1456
goto b
p:s=int32(*_u8(a,uint32(l0)+1564))
if s&32!=0{goto E
}
J=s|32
*_u8(a,uint32(l0)+1564)=uint8(J)
c=1448
goto b
o:c=1440
goto b
n:c=1432
goto b
l:r=l0+1112
af= *_i64(a,uint32(l2))
ag= *_i64(a,uint32(r))
i=af-ag
if 9223372036853<i{goto F
}
if i< -9223372036853{goto G
}
ah=int64(*_i32(a,uint32(l2)+8))
ai=int64(*_i32(a,uint32(r)+8))
j=ah+i*1000000-ai
g:aj= *_i64(a,uint32(l0)+1376)
ak= *_i64(a,uint32(l0)+1408)
*_i64(a,uint32(l0)+1408)=j-aj+ak
goto c
k:q=l0+1112
ab= *_i64(a,uint32(l2))
ac= *_i64(a,uint32(q))
g=ab-ac
if 9223372036853<g{goto H
}
if g< -9223372036853{goto I
}
ad=int64(*_i32(a,uint32(l2)+8))
ae=int64(*_i32(a,uint32(q)+8))
h=ad+g*1000000-ae
h: *_i64(a,uint32(l0)+1368)=h
C=int32(*_u8(a,uint32(l0)+1564))
D=C&223
*_u8(a,uint32(l0)+1564)=uint8(D)
goto c
j:p=l0+1112
X= *_i64(a,uint32(l2))
Y= *_i64(a,uint32(p))
f=X-Y
if 9223372036853<f{goto J
}
if f< -9223372036853{goto K
}
Z=int64(*_i32(a,uint32(l2)+8))
aa=int64(*_i32(a,uint32(p)+8))
d=Z+f*1000000-aa
i: *_i64(a,uint32(l0)+1376)=d
*_i64(a,uint32(l0)+1360)=d
goto c
J:d=9223372036854775807
goto i
K:d=int64(-9223372036854775807-1)
goto i
H:h=9223372036854775807
goto h
I:h=int64(-9223372036854775807-1)
goto h
F:j=9223372036854775807
goto g
G:j=int64(-9223372036854775807-1)
goto g
E:E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{goto a
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto L
}
H= *(*int32)(unsafe.Add(a,_consts[148]))
if H<=0{goto a
}
M: *_i32(a,uint32(b)+32)=9232992
Fn24494(m,l0,9050597,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto d
}
goto a
L:F= *_i32(a,uint32(t)+4)
if F<=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<G{goto M
}
goto a
d:return
C:e=9223372036854775807
goto f
D:e=int64(-9223372036854775807-1)
goto f
w:n=9223372036854775807
goto e
x:n=int64(-9223372036854775807-1)
goto e
y:o=1
goto z
A:L= *_i32(a,uint32(x)+4)
if L<=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<N{goto B
}
goto a
s:S= *_i32(a,uint32(y)+4)
if S<=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<T{goto t
}
goto a
u:V= *_i32(a,uint32(l1<<2)+uint32(_consts[149]))
z=V
goto v
}
func Fn24815(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,h,s,i,j,k,t,u,v,J,l,w,x,y,z,A int32
var B,C,K int32
var L,N,o,O,P,b,c,Q,R,S,d,e,T,U,V,D int64
var E,F,f,n,g,W,X,Y,Z,G,p,aa,ab,q,ac,H int64
var I int64
r=l0+1112
L= *_i64(a,uint32(l1))
N= *_i64(a,uint32(r))
o=L-N
if 9223372036853<o{goto e
}
if o< -9223372036853{goto f
}
O=int64(*_i32(a,uint32(l1)+8))
P=int64(*_i32(a,uint32(r)+8))
b=O+o*1000000-P
c: *_i64(a,uint32(l0)+1400)=b
c= *_i64(a,uint32(l0)+1240)
if 0<b{goto g
}
D=1000000
E=c*D
*_i64(a,uint32(l0)+1248)=E
F= *_i64(a,uint32(l0)+1136)
f=F
n=E
g=F*D
a: *_i64(a,uint32(l0)+1144)=g
h= *_i32(a,uint32(l0)+1560)
if h==0{goto h
}
i=l0+1512
j=base.I32_rem_u_s(h,int32(6))
if j!=0{goto i
}
k=5
j:t=i+k<<3
W= *_i64(a,uint32(t))
if 1000000<=b-W{goto k
}
J=int32(*_u8(a,uint32(l0)+277))
if J&2==0{goto l
}
X= *_i64(a,uint32(l0)+1344)
if X==0{goto m
}
n:l=k
w=h
o:x=l<<3
Y= *_i64(a,uint32(i+x))
y=l+1
if uint32(y)<6{goto p
}
z=l-5
q:if 6<=uint32(w){goto r
}
A=0
s:B=A<<3
Z= *_i64(a,uint32(i+B))
G=Y-Z
if G<=1{goto t
}
p=G
u:C=l0+1464
aa= *_i64(a,uint32(C+x))
ab= *_i64(a,uint32(B+C))
q=aa-ab
if 9223372036855<=q{goto v
}
ac=base.I64_div_s(q*1000000,p)
H=ac
w: *_i64(a,uint32(l0)+1344)=H
I= *_i64(a,uint32(l0)+1392)
if I<0{goto b
}
K=int32(*_u8(a,uint32(l0)+277))
if K&2!=0{goto b
}
if 1000000<=b-I{goto b
}
return 0
e:b=9223372036854775807
goto c
f:b=int64(-9223372036854775807-1)
goto c
g:if c<=9223372036853{goto x
}
if uint64(b)<1000000{d=9223372036854775807
goto d
}
R=base.I64_div_u_s(b,int64(1000000))
S=base.I64_div_u_s(c,R)
d=S
d: *_i64(a,uint32(l0)+1248)=d
e= *_i64(a,uint32(l0)+1136)
if e<=9223372036853{goto y
}
if uint64(b)<1000000{f=e
n=d
g=9223372036854775807
goto a
}
U=base.I64_div_u_s(b,int64(1000000))
V=base.I64_div_u_s(e,U)
f=e
n=d
g=V
goto a
x:Q=base.I64_div_s(c*1000000,b)
d=Q
goto d
y:T=base.I64_div_s(e*1000000,b)
f=e
n=d
g=T
goto a
h:s=1
*_i32(a,uint32(l0)+1560)=s
*_i64(a,uint32(l0)+1512)=b
*_i64(a,uint32(l0)+1392)=b
*_i64(a,uint32(l0)+1464)=c+f
*_i64(a,uint32(l0)+1344)=g+n
return s
i:k=j-1
goto j
k:u=h+1
*_i32(a,uint32(l0)+1560)=u
v=j<<3
*_i64(a,uint32(l0+v)+1464)=c+f
*_i64(a,uint32(v+i))=b
l=j
w=u
goto o
l:return 0
m: *_i64(a,uint32(t))=b
*_i64(a,uint32(l0+k<<3+1464))=c+f
goto n
p:z=y
goto q
r:A=z
goto s
t:p=1
goto u
v:H=base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_convert_i64_u(q),float64(1e+06)),base.F64_convert_i64_u(p)))
goto w
b: *_i64(a,uint32(l0)+1392)=b
return 1
}
func Fn24862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var K,L,N,c,O,t,P,Q,f,R,S,j,T,U,u,V int32
var W,g,v,k,X,Y,w,Z,x,y,z,d,h,aa,l,ab int32
var ac,A,ad,B,i,C,n,ae,af,D,ag,E,F,G,o,H int32
var I,p,ah,ai,aj,ak,al,J,q,am,an,ao,ap,r,aq,ar int32
var as,at,e,s,au,av,aw,ax,b,ay int32
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
m.G0=N-32
c= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l0)+16)
t=Fn25192(m,O,8746198)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if t==0{goto h
}
if l2&1==0{goto d
}
Q=int32(*_u8(a,uint32(t)+116))
if Q!=65{goto d
}
if l4==0{o=l3
goto e
}
f=l2& -129
R=int32(*_u8(a,uint32(c)+16))
if R==1{goto i
}
j:g=Fn37982(m,l3,13,l4)
a=m.M
if g==0{H=l3
I=l4
goto f
}
v=g-l3
if l3!=g{goto k
}
l:x=1
*_u8(a,uint32(c)+16)=uint8(x)
y=g+x
z=l4+(v^ -1)
if z==0{o=y
goto e
}
d=y
h=z
m:aa=int32(*_u8(a,uint32(d)))
if aa!=10{goto n
}
o:B=0
*_u8(a,uint32(c)+16)=uint8(B)
i=Fn37982(m,d,13,h)
a=m.M
if i==B{H=d
I=h
goto f
}
C=i-d
if d!=i{goto p
}
q:E=1
*_u8(a,uint32(c)+16)=uint8(E)
F=i+E
G=h+(C^ -1)
if G!=0{d=F
h=G
goto m
}
o=F
e:if l2&128!=0{goto r
}
b=0
a:ay=m.G0
m.G0=ay+32
return b
g:base.Wasm_trap_unreachable()
for{}
b:return 0
h:b=2
goto a
d:s= *_i32(a,uint32(l1)+4)
if s==0{goto s
}
au= *_i32(a,uint32(s))
av= *_i32(a,uint32(au)+16)
aw=m.T0[av].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,s,l2,l3,l4)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
b=aw
goto a
c:b=e
goto a
r:al=int32(*_u8(a,uint32(c)+16))
if al==1{goto t
}
r= *_i32(a,uint32(l1)+4)
if r==0{goto u
}
aq= *_i32(a,uint32(r))
ar= *_i32(a,uint32(aq)+16)
as=m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,r,l2,o,0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
e=as
goto c
f:p= *_i32(a,uint32(l1)+4)
if p==0{goto v
}
ah= *_i32(a,uint32(p))
ai= *_i32(a,uint32(ah)+16)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,p,l2,H,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
b=aj
goto a
i:S=int32(*_u8(a,uint32(l3)))
if S!=10{goto w
}
x:W=0
*_u8(a,uint32(c)+16)=uint8(W)
goto j
w:j= *_i32(a,uint32(l1)+4)
if j==0{goto y
}
T= *_i32(a,uint32(j))
U= *_i32(a,uint32(T)+16)
u=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,j,f,24602708,1)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if u!=0{e=u
goto c
}
goto x
y:b=23
goto a
k:k= *_i32(a,uint32(l1)+4)
if k==0{goto z
}
X= *_i32(a,uint32(k))
Y= *_i32(a,uint32(X)+16)
w=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,k,f,l3,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if w!=0{e=w
goto c
}
goto l
z:b=23
goto a
n:l= *_i32(a,uint32(l1)+4)
if l==0{goto A
}
ab= *_i32(a,uint32(l))
ac= *_i32(a,uint32(ab)+16)
A=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l,f,24602708,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if A!=0{e=A
goto c
}
goto o
A:b=23
goto a
p:n= *_i32(a,uint32(l1)+4)
if n==0{goto B
}
ae= *_i32(a,uint32(n))
af= *_i32(a,uint32(ae)+16)
D=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,n,f,d,C)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if D!=0{e=D
goto c
}
goto q
B:b=23
goto a
v:b=23
goto a
t:J=0
*_u8(a,uint32(c)+16)=uint8(J)
q= *_i32(a,uint32(l1)+4)
if q==J{goto C
}
am= *_i32(a,uint32(q))
an= *_i32(a,uint32(am)+16)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,l2,24602708,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=ao
goto a
C:b=23
goto a
u:b=23
goto a
s:b=23
goto a
}
func Fn25032(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var l,n,o,e,p,b,q,r,s,g,f,t,u,v,w,x int32
var y,h,z,A,B,C,D,i,E,F,G,j,c,H,k,I int32
var J,K,L,d int32
var N,O int64
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
e=o-16
m.G0=e
p= *(*int32)(unsafe.Add(a,_consts[150]))
b=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto f
}
F= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[F].(func(*base.Module,int32))(m,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=27
if l0==0{d=j
goto b
}
c=j
c:H=int32(*_u8(a,uint32(l0)+1075))
if H&64==0{d=c
goto b
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto g
}
K= *(*int32)(unsafe.Add(a,_consts[152]))
if K<=0{d=c
goto b
}
h: *_i32(a,uint32(e)+8)=c
*_i64(a,uint32(e))=l1
Fn24495(m,l0,9103223,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=c
b:m.G0=e+16
return d
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *_i32(a,uint32(b)+12)=4
*_i32(a,uint32(b))=24605000
*_i64(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)=l1
N= *_i64(a,uint32(l0)+1936)
*_i64(a,uint32(b)+16)=N
*_i32(a,uint32(b)+8)=b
r=int32(*_u8(a,uint32(l0)+279))
s=r&223
*_u8(a,uint32(l0)+279)=uint8(s)
g= *_i32(a,uint32(l0)+208)
if g!=0{goto i
}
j: *_i32(a,uint32(l0)+208)=b
z= *_i32(a,uint32(b))
A= *_i32(a,uint32(z)+20)
O=m.T0[A].(func(*base.Module,int32,int32)int64)(m,l0,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if O==0{goto d
}
C=int32(*_u8(a,uint32(l0)+1073))
if C&1==0{goto k
}
l:i=Fn25033(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i!=0{c=i
goto c
}
d:c=0
goto c
i:f=g
m:t= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l0)+208)=t
u= *_i32(a,uint32(f))
v= *_i32(a,uint32(u)+12)
m.T0[v].(func(*base.Module,int32,int32))(m,l0,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[x].(func(*base.Module,int32))(m,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h= *_i32(a,uint32(l0)+208)
if h!=0{f=h
goto m
}
goto j
k:D=int32(*_u8(a,uint32(l0)+2165))
if D&32==0{goto d
}
goto l
g:I= *_i32(a,uint32(k)+4)
if I<=0{d=c
goto b
}
J= *(*int32)(unsafe.Add(a,_consts[152]))
if 0<J{goto h
}
d=c
goto b
}
func Fn25033(m*base.Module,l0 int32)int32{a:=m.M
var q,b,r,s,t,c,j,i,k,l,u,n,d,o,v,e int32
var f,w,g,h,x,y,z,A,B int32
var p,C int64
q= *(*int32)(unsafe.Add(a,_consts[150]))
b=m.T0[q].(func(*base.Module,int32,int32)int32)(m,1,52)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b)+12)=3
*_i32(a,uint32(b))=24605196
*_i32(a,uint32(b)+8)=b
c=b+16
j=1
*_i32(a,uint32(c)+16)=0
p=0
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c))=p
*_i32(a,uint32(c)+24)=16384
*_i32(a,uint32(c)+28)=j
*_i32(a,uint32(c)+20)=j
i=l0+208
k= *_i32(a,uint32(l0)+208)
if k!=0{d=k
goto c
}
C= *_i64(a,uint32(l0)+1928)
l=Fn25032(m,l0,C)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l!=0{goto f
}
n= *_i32(a,uint32(i))
if n!=0{d=n
goto c
}
g=0
h=i
b: *_i32(a,uint32(b)+4)=g
*_i32(a,uint32(h))=b
return 0
a:return 0
e:s= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[s].(func(*base.Module,int32))(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 27
f:x= *_i32(a,uint32(b))
y= *_i32(a,uint32(x)+12)
m.T0[y].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return l
c:o= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(d)+12)
if uint32(o)<=uint32(v){g=d
h=i
goto b
}
e=d
g:f= *_i32(a,uint32(e)+4)
if f!=0{goto h
}
g=0
h=e+4
goto b
d:g=f
h=e+4
goto b
h:w= *_i32(a,uint32(f)+12)
if uint32(w)<uint32(o){e=f
goto g
}
goto d
goto d
}
func Fn25078(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ay,d,az,b,aA,J,c,aB,K,aC,j,aD,L,aE,N,O int32
var P,Q,R,S,s,aF,aG,T,aH,aI,aJ,U,e,V,t,k int32
var l,W,X,Y,aK,Z,f,aa,ab,aL,u,ac,v,w,x,y int32
var ad,aM,aN,aO,ae,z,A,n,af,B,C,D,aP,aQ,aR,o int32
var ag,E,p,q,ah,aS,aT,aU,g,ai,r,aV,F,aj,aW,ak int32
var aX,aY,aZ,a0,h,a1,al,a2,G,am,an,ao,ap,a3,H,a4 int32
var aq,ar,as,at,a5,au,a6,av,a7,a8,a9,ba,bb,bc,I,bd int32
var aw,ax,be,bf,bg,i int32
var bh,bi int64
ay=m.G0
d=ay-1056
m.G0=d
az= *_i32(a,uint32(l0)+16)
b=Fn25192(m,az,8746156)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
J=0
*_u8(a,uint32(l1))=uint8(J)
if b==J{i=2
goto a
}
*_i32(a,uint32(b)+76)=16419
*_i32(a,uint32(b)+72)=16420
c=b+88
aB=24605428
K=0
*_u16(a,uint32(c)+12)=uint16(K)
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=aB
*_u16(a,uint32(c)+16)=uint16(K)
aC=int32(*(*uint16)(unsafe.Add(a,_consts[153])))
*_u16(a,uint32(c)+14)=uint16(aC)
j= *_i32(a,uint32(l0)+304)
aD=int32(*_u8(a,uint32(c)+18))
L=1
aE=aD&248|L
*_u8(a,uint32(c)+18)=uint8(aE)
if j==L{goto g
}
N=3
O=64
P=j<<2
Q=j<<(uint(N)%32)&O|((0-j&1)&N|P&8)
if j&O!=0{goto l
}
R=Q
m:S=R|P&16
if S==0{goto g
}
*_u16(a,uint32(c)+14)=uint16(S)
g:s=l0+1096
Fn25425(m,s)
a=m.M
*_i32(a,uint32(b))=0
bh= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=bh
bi= *_i64(a,uint32(s)+8)
*_i64(a,uint32(b)+24)=bi
aF=int32(*_u8(a,uint32(b)+80))
aG=aF|2
*_u8(a,uint32(b)+80)=uint8(aG)
T=65536
Fn25391(m,b+32,T)
a=m.M
Fn25391(m,b+48,T)
a=m.M
aH=int32(*_u8(a,uint32(b)+80))
aI=aH|1
*_u8(a,uint32(b)+80)=uint8(aI)
aJ= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(aJ)+432)
if U==0{goto h
}
e=U
n:V=int32(*_u8(a,uint32(e)))
if V==0{goto h
}
t=V
k=0
o:l=e+k
W=t&255
if W!=0{goto p
}
X=0
q:if X!=0{goto r
}
Z=t
f=0
s:aa=Z&255
if aa==0{goto i
}
if aa==59{goto i
}
ab=1
aL=int32(*_u8(a,uint32(f+l+ab)))
Z=aL
f=f+ab
goto s
c:return 0
a:m.G0=d+1056
return i
l:R=Q|384
goto m
h:al= *_i32(a,uint32(l0)+1952)
a2=int32(*_u8(a,uint32(al)+1))
if a2!=0{goto t
}
G=d+16
am=0
*_u8(a,uint32(G))=uint8(am)
an=Fn14095(m,G,1025)
a=m.M
*_u8(a,uint32(d+1040))=uint8(am)
if an!=0{goto j
}
ao=46
ap=Fn37989(m,G,ao)
a=m.M
a3=int32(*_u8(a,uint32(ap)))
if a3==ao{goto u
}
H=0
v:if H==0{goto j
}
a4=0
*_u8(a,uint32(H))=uint8(a4)
j:if an!=0{goto w
}
aq=d+16
x:ar=aq
y:as=0
at=Fn24527(m,ar,as,b+112,as,3)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if at!=0{i=at
goto a
}
au= *_i32(a,uint32(b)+108)
if au==1{goto b
}
a6=int32(*_u8(a,uint32(l0)+1075))
if a6&64==0{goto b
}
av= *_i32(a,uint32(l0)+2064)
if av!=0{goto z
}
a9= *(*int32)(unsafe.Add(a,_consts[154]))
if a9<=0{goto b
}
A: *_i32(a,uint32(d)+4)=9196098
ba= *_i32(a,uint32(au<<2)+uint32(_consts[155]))
*_i32(a,uint32(d))=ba
Fn24499(m,l0,8614281,d)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
b: *_i32(a,uint32(b)+108)=1
bc= *_i32(a,uint32(l0)+16)
I=Fn25192(m,bc,8746156)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
aw=0
*_u8(a,uint32(l1))=uint8(aw)
if I==aw{i=2
goto a
}
ax=0
be=Fn24830(m,l0,I,ax,ax)
a=m.M
bf=m.ExcPending
if bf!=0{goto c
}
bg= *_i32(a,uint32(I)+108)
*_u8(a,uint32(l1))=uint8(base.B2i32(bg==0))
i=be
goto a
p:X=base.B2i32(W!=61)
goto q
r:Y=1
aK=int32(*_u8(a,uint32(l+Y)))
t=aK
k=k+Y
goto o
B:u=9358912
ac=5
if e==0{goto C
}
v=int32(*_u8(a,uint32(e)))
if v==0{goto D
}
w=e+1
x=u
y=ac
ad=v
E:aM=int32(*_u8(a,uint32(ad)+uint32(_consts[156])))
aN=int32(*_u8(a,uint32(x)))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[156])))
if aM!=aO{goto F
}
ae=1
z=x+ae
A=y-ae
n=int32(*_u8(a,uint32(w)))
if n==0{B=z
C=n
D=A
goto k
}
af=1
if y!=af{w=w+af
x=z
y=A
ad=n
goto E
}
B=z
C=n
D=A
k:if D==0{goto G
}
aP=int32(*_u8(a,uint32(C)+uint32(_consts[156])))
aQ=int32(*_u8(a,uint32(B)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[156])))
o=base.B2i32(aP==aR)
f:if o==0{goto H
}
ag=1
E=l+ag
p=f-ag
q=3
if p==0{h=q
goto e
}
ah=int32(*_u8(a,uint32(c)+18))
if ah&1!=0{goto I
}
J:aU=Fn38000(m,E,9511338,p)
a=m.M
if aU!=0{goto K
}
a0=65503
*_u16(a,uint32(c)+14)=uint16(a0)
L:h=0
e:a1=int32(*_u8(a,uint32(f+l)))
if h==0{e=e+base.B2i32(a1==59)+k+f
goto n
}
i=h
goto a
i:goto B
C:o=base.B2i32(e|u==0)&1
goto f
D:B=u
C=v
D=ac
goto k
F:o=0
goto f
G:o=1
goto f
H:i=3
goto a
I:aS=0
*_u16(a,uint32(c)+14)=uint16(aS)
aT=ah&254
*_u8(a,uint32(c)+18)=uint8(aT)
goto J
K:g= -132
ai=9249465
M:r= *_i32(a,uint32(g)+uint32(_consts[157]))
if uint32(p)<uint32(r){goto d
}
aV=Fn25110(m,E,ai,r)
a=m.M
if aV==0{goto d
}
if p==r{goto N
}
F=int32(*_u8(a,uint32(E+r)))
if 229<uint32((F-91)&255){goto d
}
if 245<uint32((F-58)&255){goto d
}
aj=F&255
if aj==95{goto d
}
if aj!=45{h=q
goto e
}
d:aW= *_i32(a,uint32(g)+uint32(_consts[158]))
ak=g+12
if ak!=0{g=ak
ai=aW
goto M
}
h=q
goto e
N:if g==0{h=q
goto e
}
aX=int32(*_u16(a,uint32(c)+14))
aY=int32(*_u16(a,uint32(g)+uint32(_consts[159])))
aZ=aX|aY
*_u16(a,uint32(c)+14)=uint16(aZ)
goto L
t:ar=al+1
goto y
u:H=ap
goto v
w:aq=8454998
goto x
z:a7= *_i32(a,uint32(av)+4)
if a7<=0{goto b
}
a8= *(*int32)(unsafe.Add(a,_consts[154]))
if 0<a8{goto A
}
goto b
goto b
}
func Fn25314(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,d,b,z,A,B,g,C,D,E,F,G,l,H int32
var I,J,i,K,L,n,N,O,P,Q,o,p,q,r,s,t int32
var R,S,T,U,j,V,W,X,Y,Z,k,aa,h,ab,u,ac int32
var ad,ae,c,af,v,ag,ah,ai,aj,ak,e,al,f int32
var am,an int64
w=m.G0
x=m.G4
if w-x<65536{goto j
}
y=m.G0
d=y-32
m.G0=d
b= *_i32(a,uint32(l0)+8)
z=int32(*_u8(a,uint32(l0)+17))
if z&1==0{goto g
}
A= *_i32(a,uint32(b)+108)
if A==1{goto g
}
B=1
*_u8(a,uint32(l2))=uint8(B)
f=0
b:m.G0=d+32
return f
j:base.Wasm_trap_unreachable()
for{}
g:g= *_i32(a,uint32(l0)+4)
if g!=0{goto k
}
l:D=0
*_u8(a,uint32(l2))=uint8(D)
f=2
goto b
m:E=int32(*_u8(a,uint32(g)+17))
if E&1==0{goto n
}
i=b
o:K= *_i32(a,uint32(i)+36)
*_i32(a,uint32(i)+36)=l1
if l1==0{goto c
}
L=int32(*_u8(a,uint32(l1)+1075))
if L&64==0{goto c
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto p
}
q:O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O)+8)
if P<=0{goto c
}
Fn24491(m,l1,l0,9552400,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:o=0
*_u8(a,uint32(l2))=uint8(o)
p=int32(*_u8(a,uint32(b)+124))
if p&2==o{goto r
}
s:T= *_i32(a,uint32(b))
U= *_i32(a,uint32(T)+44)
j=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j!=0{goto d
}
W=int32(*_u8(a,uint32(l2)))
if W!=1{goto d
}
X=int32(*_u8(a,uint32(l0)+17))
Y=X|1
*_u8(a,uint32(l0)+17)=uint8(Y)
Z= *_i32(a,uint32(b)+108)
if Z==3{goto t
}
u:aa= *(*int32)(unsafe.Add(a,_consts[160]))
if l1==0{goto d
}
if base.B2i32(aa!=0)==0{goto d
}
h=0
ab=int32(*_u8(a,uint32(l1)+1075))
if ab&64==h{c=h
goto e
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto v
}
w:ad= *(*int32)(unsafe.Add(a,_consts[161]))
*_i32(a,uint32(d)+16)=ad
Fn24489(m,l1,9565534,d+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=h
e:af=int32(*_u8(a,uint32(l1)+1075))
if af&64==0{e=c
goto f
}
v= *_i32(a,uint32(l1)+2064)
if v!=0{goto x
}
h:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+8)
if ai<=0{e=c
goto f
}
aj=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(d)+4)=aj
*_i32(a,uint32(d))=c
Fn24491(m,l1,l0,9093501,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=c
f:al= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(al)+36)=K
f=e
goto b
k:C= *_i32(a,uint32(b)+4)
if C!=0{goto m
}
goto l
n:F= *_i32(a,uint32(g))
G= *_i32(a,uint32(F)+16)
l=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l!=0{f=l
goto b
}
I=int32(*_u8(a,uint32(l2)))
if I!=1{f=0
goto b
}
J= *_i32(a,uint32(l0)+8)
i=J
goto o
a:return 0
p:N= *_i32(a,uint32(n)+4)
if N<=0{goto c
}
goto q
r:q=int32(*_u8(a,uint32(l1)+597))
if 7<uint32(q){goto y
}
r= *_i32(a,uint32(l1)+592)
s=65536
if r|s==s{goto i
}
if uint32(q)<=uint32(int32(uint32(r)>>16)){goto i
}
t=9248263
z:Fn24486(m,l1,t,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=35
goto e
i:S=p|2
*_u8(a,uint32(b)+124)=uint8(S)
goto s
y:t=9248204
goto z
d:if l1==0{e=j
goto f
}
c=j
goto e
t:k=l1+1096
Fn25425(m,k)
a=m.M
am= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+56)=am
an= *_i64(a,uint32(k))
*_i64(a,uint32(b)+48)=an
goto u
v:ac= *_i32(a,uint32(u)+4)
if ac<=0{c=h
goto e
}
goto w
x:ag= *_i32(a,uint32(v)+4)
if ag<=0{e=c
goto f
}
goto h
goto h
}
func Fn26171(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aA,aB,aC,c,K,aD,e,aE,o,w,L,x,b,d,aF,aG int32
var aH,aI,aJ,aK,aL,aM,p,y,N,O,P,Q,R,aN,j,S int32
var T,q,U,aO,aP,z,A,B,aQ,aR,V,W,aS,aT,k,X int32
var Y,r,Z,aU,aV,C,D,E,aW,aa,aX,aY,aZ,ab,a0,ac int32
var a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,s,t,f,bs,ad int32
var bt,bu,bv,ae,bw,bx,u,F,af,ag,ah,ai,aj,ak,al,v int32
var by,G,h,bz,am,l,bA,an,H,ao,ap,aq,ar,bB,bC,I int32
var i,bD,as,n,bE,at,J,au,av,aw,ax,bF,bG,g,bH,bI int32
var ay,az int32
var bJ,bK,bL,bM,bN,bO int64
aA=m.G0
aB=m.G4
if aA-aB<65536{goto e
}
aC=m.G0
c=aC-160
m.G0=c
K= *_i32(a,uint32(l0)+48)
aD= *_i32(a,uint32(l0)+64)
if K!=aD{goto f
}
g:m.G0=c+160
return
e:base.Wasm_trap_unreachable()
for{}
f:e= *_i32(a,uint32(l0)+uint32(_consts[162]))
aE=int32(*_u8(a,uint32(e)+77))
if aE!=0{goto h
}
o=3
i:w= *_i32(a,uint32(l0)+460)
L=c+12
x=0
base.MemoryFill(m,L,x,int32(148))
b= *_i32(a,uint32(l0)+216)
d=b+1228
aF= *_i32(a,uint32(l0)+52)
aG= *_i32(a,uint32(e)+96)
aH= *_i32(a,uint32(e)+100)
aI=int32(*_u8(a,uint32(e)+76))
aJ=Fn26184(m,L,(K+7)&-8,aF,aG,aH,aI,288,w,x,x)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto j
}
k:p=0
if p<o{goto l
}
y=p
m:N=c+44
O=b+1260
P=b+1236
Q=c+52
R=b+1268
aN=int32(*_u8(a,uint32(d)+140))
if aN&8!=0{goto n
}
k=p
o:if k==y{goto b
}
X=0
Y=2
r=base.B2i32(k!=X)<<(uint(Y)%32)
Z=k<<(uint(Y)%32)
aU= *_i32(a,uint32(Q+Z))
aV= *_i32(a,uint32(Z+R))
C=aU
D=aV
E=X
p:aW= *_i32(a,uint32(r+P))
if aW<=E{goto q
}
aa= *_i32(a,uint32(d+r))
if aa!=0{goto r
}
s:aX= *_i32(a,uint32(N+r))
aY= *_i32(a,uint32(r+O))
C=C+aX
D=D+aY
E=E+1
goto p
h:o=1
goto i
a:return
j:aL= *_i32(a,uint32(l0)+44)
Fn26098(m,aL,2,8854001,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto k
t:if l1!=0{goto u
}
bJ= *_i64(a,uint32(b)+1328)
*_i64(a,uint32(c)+112)=bJ
bK= *_i64(a,uint32(b)+1336)
*_i64(a,uint32(c)+120)=bK
bf=int32(*_u8(a,uint32(b)+1344))
*_u8(a,uint32(c)+128)=uint8(bf)
bL= *_i64(a,uint32(b)+1348)
*_i64(a,uint32(c)+132)=bL
bg= *_i32(a,uint32(l0)+64)
bh= *_i32(a,uint32(l0)+68)
bi= *_i32(a,uint32(e)+96)
bj= *_i32(a,uint32(e)+100)
bk=int32(*_u8(a,uint32(e)+76))
bl=Fn26184(m,d,bg,bh,bi,bj,bk,288,w,l2,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto v
}
w:bM= *_i64(a,uint32(c)+112)
*_i64(a,uint32(b)+1328)=bM
bN= *_i64(a,uint32(c)+120)
*_i64(a,uint32(b)+1336)=bN
bp=int32(*_u8(a,uint32(c)+128))
*_u8(a,uint32(b)+1344)=uint8(bp)
bO= *_i64(a,uint32(c)+132)
*_i64(a,uint32(b)+1348)=bO
c:bq= *_i32(a,uint32(l0)+uint32(_consts[162]))
br=int32(*_u8(a,uint32(bq)+77))
if br!=0{goto x
}
s=3
y:t=1268
f=0
z:if s!=f{goto A
}
u=0
if u<s{goto B
}
F=u
C:af=b+1260
ag=b+1268
ah=b+1244
ai=b+1252
aj=b+1236
ak= *_i32(a,uint32(d)+96)
al= *_i32(a,uint32(d)+92)
v= *_i32(a,uint32(d)+84)
by=int32(*_u8(a,uint32(d)+140))
if by&8!=0{goto D
}
I=ag
i=u
E:if i==F{goto d
}
bD= *_i32(a,uint32(I))
as=0
n=base.B2i32(i!=as)<<2
bE= *_i32(a,uint32(af+n))
at= *_i32(a,uint32(n+ah))
J= *_i32(a,uint32(n+ai))
if i!=0{goto F
}
au=as
G:av=v>>(uint(au)%32)
if i!=0{goto H
}
aw=0
I:ax=v>>(uint(aw)%32)
bF= *_i32(a,uint32(n+aj))
bG= *_i32(a,uint32(d+n))
Fn26131(m,bD,bE,at,J,av,ax,av+bF-J,ax+bG-at,0,J)
a=m.M
I=I+4
i=i+1
goto E
l:y=o
goto m
b:Fn26132(m,c+12,o)
a=m.M
goto t
n:j=p
J:if j==y{goto b
}
S=0
T=2
q=base.B2i32(j!=S)<<(uint(T)%32)
U=j<<(uint(T)%32)
aO= *_i32(a,uint32(Q+U))
aP= *_i32(a,uint32(U+R))
z=aO
A=aP
B=S
K:aQ= *_i32(a,uint32(q+P))
if aQ<=B{goto L
}
aR= *_i32(a,uint32(d+q))
V=aR<<1
if V!=0{goto M
}
N:aS= *_i32(a,uint32(N+q))
aT= *_i32(a,uint32(q+O))
z=z+aS
A=A+aT
B=B+1
goto K
L:j=j+1
goto J
M:W=1
base.MemoryCopy(m,z<<(uint(W)%32),A<<(uint(W)%32),V)
goto N
q:k=k+1
goto o
r:base.MemoryCopy(m,C,D,aa)
goto s
u:aZ= *_i32(a,uint32(l1)+4)
ab= *_i32(a,uint32(l1))
a0= *_i32(a,uint32(l0)+216)
ac=a0+1216
a1= *_i32(a,uint32(l1)+8)
a2=m.T0[a1].(func(*base.Module,int32,int32)int32)(m,ab,ac)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto O
}
P:a6= *_i32(a,uint32(l0)+64)
a7= *_i32(a,uint32(l0)+68)
a8= *_i32(a,uint32(e)+96)
a9= *_i32(a,uint32(e)+100)
ba=int32(*_u8(a,uint32(e)+76))
bb=Fn26183(m,d,a6,a7,a8,a9,ba,288,w,ac,aZ,ab,l2,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto c
}
bd= *_i32(a,uint32(l0)+44)
Fn26098(m,bd,2,8854120,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto c
O:a4= *_i32(a,uint32(l0)+44)
Fn26098(m,a4,2,8854183,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto P
v:bn= *_i32(a,uint32(l0)+44)
Fn26098(m,bn,2,8854055,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto w
x:s=1
goto y
A:bs= *_i32(a,uint32(t+c-1216))
if f!=0{goto Q
}
ad=32
R:bt= *_i32(a,uint32(c+12+ad))
bu= *_i32(a,uint32(t+b))
bv= *_i32(a,uint32(b+1260+base.B2i32(f!=0)<<2))
if f!=0{goto S
}
ae=24
T:bw= *_i32(a,uint32(c+12+ae))
Fn26166(m,l0,bs,bt,bu,bv,f,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
t=t+4
f=f+1
goto z
Q:ad=36
goto R
S:ae=28
goto T
U:g=c+12
if g==0{goto V
}
bH= *_i32(a,uint32(g)+80)
if bH!=0{goto W
}
X:ay= *_i32(a,uint32(g)+68)
if ay!=0{goto Y
}
Z:az= *_i32(a,uint32(g)+72)
if az!=0{goto aa
}
ab:Fn26182(m,g)
a=m.M
base.MemoryFill(m,g,int32(0),int32(148))
V:goto g
B:F=s
goto C
d:goto U
D:G=ag
h=u
ac:if h==F{goto d
}
bz= *_i32(a,uint32(G))
am=0
l=base.B2i32(h!=am)<<2
bA= *_i32(a,uint32(af+l))
an= *_i32(a,uint32(l+ah))
H= *_i32(a,uint32(l+ai))
if h!=0{goto ad
}
ao=am
ae:ap=v>>(uint(ao)%32)
if h!=0{goto af
}
aq=0
ag:ar=v>>(uint(aq)%32)
bB= *_i32(a,uint32(l+aj))
bC= *_i32(a,uint32(d+l))
Fn26130(m,bz,bA,an,H,ap,ar,ap+bB-H,ar+bC-an,0,H)
a=m.M
G=G+4
h=h+1
goto ac
ad:ao=ak
goto ae
af:aq=al
goto ag
F:au=ak
goto G
H:aw=al
goto I
W:bI= *_i32(a,uint32(g)+76)
Fn26114(m,bI)
a=m.M
goto X
Y:Fn26177(m,ay)
a=m.M
goto Z
aa:Fn26180(m,az)
a=m.M
goto ab
}
func Fn29147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,am,an,ao,f,w,x,y,z,A,B,C,D,h,E,ap int32
var aq,F,G,b,d,g,j,k,H,I,J,K,l,L,ar,n int32
var N,O,as,o,p,q,at,au,av,P,aw,Q,R,S,r,s int32
var i,ax,T,ay,c,t,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,az,aA,ah,ai,u,aj,ak,aB,v,aC,al int32
var aD int64
e=0
am=m.G0
an=m.G4
if am-an<65536{goto f
}
ao=m.G0
f=ao-16
m.G0=f
w=l0+224
x= -1
y=e
z=e
A=e
B=e
C=e
D=e
g:if x!=1{goto h
}
G=y
b=z
d=A
g=B
j=C
k=D
i:if G!=0{goto j
}
P=1
*_i32(a,uint32(l0)+220)=P
aw= *_i32(a,uint32(b))
Q=int32(*_u8(a,uint32(aw)+uint32(_consts[163])))
if base.I32_popcnt(Q)!=P{r=6
goto a
}
R=6
S=base.I32_ctz(Q)
if uint32(R)<uint32(S){r=R
goto a
}
r=base.I32_wrap_i64(int64(base.Ui64(int64(3387621145314822))>>(uint(base.I64_extend_i32_u(S<<3))%64)))
a:s=r&255
i=int32(*_u8(a,uint32(s)+uint32(_consts[164])))
ax=int32(*_u8(a,uint32(s)+uint32(_consts[165])))
*_i32(a,uint32(g)+uint32(_consts[33]))=256
T=0
*_i32(a,uint32(g))=T
base.MemoryFill(m,g+8,T,int32(4100))
ay= *_i32(a,uint32(l0)+396)
c=ay*i
k:t= *_i32(a,uint32(b)+uint32(_consts[166]))
if t<=c{goto l
}
U=5
*_i32(a,uint32(d)+uint32(_consts[167]))=0-c<<(uint(U)%32)
V=c+i
*_i32(a,uint32(d)+uint32(_consts[168]))=(t-V)<<(uint(U)%32)
W= *_i32(a,uint32(b)+uint32(_consts[169]))
X=2
Y=8-(W+c<<(uint(X)%32))
Z= -8-V<<(uint(X)%32)
if Z<Y{goto m
}
aa=Z
n: *_i32(a,uint32(d)+uint32(_consts[170]))=aa
ab=t-c
ac=2
ad=8
ae=W+(ab-i)<<(uint(ac)%32)-ad
af=ab<<(uint(ac)%32)+ad
if ae<af{goto o
}
ag=af
p: *_i32(a,uint32(d)+uint32(_consts[171]))=ag
Fn29702(m,b,k,d,c,s,ax&255)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
c=c+i*j
goto k
f:base.Wasm_trap_unreachable()
for{}
q:m.G0=f+16
return al
h:h= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(h)+uint32(_consts[172]))=l0+12
E= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(E))
aq= *_i32(a,uint32(ap)+uint32(_consts[173]))
F=f+12
if F!=0{*_i32(a,uint32(w)+4)=1
*_i32(a,uint32(w))=F
G=0
b=E
d=h
g=h+153256
j=aq
k=h+153232
goto i
}
base.Wasm_trap_unreachable()
for{}
c:goto q
b:aA=int32(m.ExcTag)
aD=int64(m.ExcVals[0])
m.ExcPending=0
if aA==0{goto r
}
m.ExcPending=1
s:return 0
j: *_i32(a,uint32(l0)+220)=0
H= *_i32(a,uint32(b))
I=int32(*_u8(a,uint32(H)+uint32(_consts[163])))
if base.I32_popcnt(I)!=1{l=6
goto d
}
J=6
K=base.I32_ctz(I)
if uint32(J)<uint32(K){l=J
goto d
}
l=base.I32_wrap_i64(int64(base.Ui64(int64(3387621145314822))>>(uint(base.I64_extend_i32_u(K<<3))%64)))
d:L=l&255
ar= *_i32(a,uint32(b)+uint32(_consts[174]))
n=1
N=int32(*_u8(a,uint32(L)+uint32(_consts[175])))
O=(ar+n<<(uint(N)%32)>>(uint(n)%32))>>(uint(N)%32)
as=int32(*_u8(a,uint32(L)+uint32(_consts[164])))
o=0
p=o
q=o
t:at= *_i32(a,uint32(b)+uint32(_consts[166]))
if at<=q{al=o
goto c
}
au= *_i32(a,uint32(b)+uint32(_consts[176]))
m.T0[au].(func(*base.Module,int32,int32,int32,int32))(m,H+69480,p,O-n,O)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
p=p+1
q=q+as
goto t
l: *_i32(a,uint32(l0)+220)=0
al=1
goto c
m:aa=Y
goto n
o:ag=ae
goto p
r:ah=int32(aD)
m.G0=f
ai= *_i32(a,uint32(ah+4))
u= *_i32(a,uint32(ah))
aj=f+12
ak= *_i32(a,uint32(u)+4)
if ak==0{goto e
}
if aj==0{goto e
}
aB= *_i32(a,uint32(u))
if aB==aj{goto u
}
v=0
v:if v==0{goto w
}
x=v
y=ai
z=b
A=d
B=g
C=j
D=k
goto g
e:base.Wasm_trap_unreachable()
for{}
u:v=ak
goto v
w:Fn14365(m,u,ai)
a=m.M
aC=m.ExcPending
if aC!=0{goto s
}
base.Wasm_trap_unreachable()
for{}
}
func Fn29986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,k,c,d,e,b,l,n,o,aA,f,p,q,r,s,t int32
var aB,aC,g,u,v,w,x,y,aD,z,A,B,C,D,E,F int32
var G,H,I,J,K,L,N,aE,O,P,Q,R,S,T,U,V int32
var W,X,Y,aF,Z,aa,ab,ac,ad,ae,af,ag,h,aG,ah,i int32
var ai,aj,ak,al,am,an,aH,ao,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aI int32
j=l4<<1& -4
if j!=0{k=l3+j
c=l0
d=l1
e=l2
b=l3
for{l=int32(*_u8(a,uint32(d)))
n=8
o=int32(uint32(l*33050)>>(uint(n)%32))
aA=int32(*_u8(a,uint32(c)))
f=int32(uint32(aA*19077)>>(uint(n)%32))
p=o+f
q=17685
r=p-q
if uint32(q)<=uint32(p){s=240
}else{s=0
}
if uint32(r)<16384{t=int32(uint32(r)>>6)
}else{t=s
}
aB=t|15
*_u8(a,uint32(b+1))=uint8(aB)
aC=int32(*_u8(a,uint32(c+1)))
g=int32(uint32(aC*19077)>>8)
u=g+o
v=17685
w=u-v
if uint32(v)<=uint32(u){x=240
}else{x=0
}
if uint32(w)<16384{y=int32(uint32(w)>>6)
}else{y=x
}
aD=y|15
*_u8(a,uint32(b+3))=uint8(aD)
z=int32(*_u8(a,uint32(e)))
A=8
B=int32(uint32(z*13320)>>(uint(A)%32))+int32(uint32(l*6419)>>(uint(A)%32))
C=f-B
D=C+8708
if-8708<=C{E=240
}else{E=0
}
if uint32(D)<16384{F=int32(uint32(D)>>6)
}else{F=E
}
G=int32(uint32(z*26149)>>8)
H=G+f
I=14234
J=H-I
K=240
if uint32(I)<=uint32(H){L=K
}else{L=0
}
if uint32(J)<16384{N=int32(uint32(J)>>6)&K
}else{N=L
}
aE=int32(uint32(F)>>4)|N
*_u8(a,uint32(b))=uint8(aE)
O=g+G
P=14234
Q=O-P
R=240
if uint32(P)<=uint32(O){S=R
}else{S=0
}
if uint32(Q)<16384{T=int32(uint32(Q)>>6)&R
}else{T=S
}
U=g-B
V=U+8708
if-8708<=U{W=240
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
Y=4
aF=T|int32(uint32(X)>>(uint(Y)%32))
*_u8(a,uint32(b+2))=uint8(aF)
Z=1
aa=e+Z
ab=d+Z
ac=c+2
ad=b+Y
if ad!=k{c=ac
d=ab
e=aa
b=ad
continue
}
break
break
}
ae=ac
af=ab
ag=aa
h=k
}else{ae=l0
af=l1
ag=l2
h=l3
}
if l4&1!=0{aG=int32(*_u8(a,uint32(ae)))
ah=8
i=int32(uint32(aG*19077)>>(uint(ah)%32))
ai=int32(*_u8(a,uint32(af)))
aj=i+int32(uint32(ai*33050)>>(uint(ah)%32))
ak=17685
al=aj-ak
if uint32(ak)<=uint32(aj){am=240
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
aH=an|15
*_u8(a,uint32(h)+1)=uint8(aH)
ao=int32(*_u8(a,uint32(ag)))
ap=int32(uint32(ao*26149)>>8)+i
aq=14234
ar=ap-aq
as=240
if uint32(aq)<=uint32(ap){at=as
}else{at=0
}
if uint32(ar)<16384{au=int32(uint32(ar)>>6)&as
}else{au=at
}
av=8
aw=i-(int32(uint32(ai*6419)>>(uint(av)%32))+int32(uint32(ao*13320)>>(uint(av)%32)))
ax=aw+8708
if-8708<=aw{ay=240
}else{ay=0
}
if uint32(ax)<16384{az=int32(uint32(ax)>>6)
}else{az=ay
}
aI=au|int32(uint32(az)>>4)
*_u8(a,uint32(h))=uint8(aI)
}else{}
return
}
func Fn30941(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,L,N,O,d,P,s,Q,R,e,t,g,u,k,S,T int32
var v,U,h,w,x,i,y,z,l,A,V,W,X,n,o,B int32
var C,j,f,D,Y,Z,aa,E,p,ab,F,q,G,r,H,I int32
var J,ac,ad,ae,K,af,ag,b int32
_=V
c=0
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
d=O-16
m.G0=d
P= *_i32(a,uint32(l1)+28)
if P==l2{goto e
}
if 16<uint32(l6){b=c
goto a
}
s=l2+2
if uint32(l3)<uint32(s){b=c
goto a
}
Q=int32(*_u8(a,uint32(l2)+1))
R=int32(*_u8(a,uint32(l2)))
e=Q|R<<8
switch e-1{case 0:goto f
case 1:goto g
case 2,3:goto h
case 4:goto i
default:b=c
}
a:m.G0=d+16
return b&255
d:base.Wasm_trap_unreachable()
for{}
e:b=1
goto a
i:if uint32(l3)<uint32(l2+5){b=c
goto a
}
ac=int32(*_u8(a,uint32(l2)+4))
ad=int32(*_u8(a,uint32(l2)+3))
ae=int32(*_u8(a,uint32(l2)+2))
K=ac|(ad<<8|ae<<16)
if K==0{b=c
goto a
}
af=Fn30941(m,l0,l1,l2+K,l3,l4,l5,l6+1)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
b=base.B2i32(af==0)
goto a
h:n=l2+3
if uint32(l3)<uint32(n){b=c
goto a
}
o=int32(*_u8(a,uint32(s)))
if uint32(l3)<uint32(n+o*3){b=c
goto a
}
B=base.B2i32(e==3)
if o==0{goto j
}
C=base.B2i32(e==3)
j=c
f=n
D=o
k:Y=int32(*_u8(a,uint32(f+2)))
Z=int32(*_u8(a,uint32(f+1)))
aa=int32(*_u8(a,uint32(f)))
E=Y|(Z<<8|aa<<16)
if E!=0{goto l
}
if C==0{goto m
}
I=j
n:J=D-1
if J!=0{j=I
f=f+3
D=J
goto k
}
b=B
goto a
g:if uint32(l3)<uint32(l2+8){b=c
goto a
}
x=int32(*_u16(a,uint32(l2)+2))
i=8
y=x<<(uint(i)%32)|int32(uint32(x)>>(uint(i)%32))
*_u16(a,uint32(d)+14)=uint16(y)
z=base.B2i32(0<base.I32_extend16_s(y))
*_i32(a,uint32(d)+8)=z
l= *_i32(a,uint32(l2)+4)
A=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(l,i)
if A== -1{b=z
goto a
}
V=Fn30942(m,l0,l1,A,1,d+8,0,l4,l5,d+14)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(d)+8)
b=base.B2i32(X!=0)
goto a
f:if uint32(l3)<uint32(l2+8){b=c
goto a
}
t=int32(*_u16(a,uint32(l2)+6))
g=8
u=int32(*_u16(a,uint32(l2)+4))
k=0
if l4==k{h=k
goto c
}
S=int32(*_u8(a,uint32(l2)+3))
T=int32(*_u8(a,uint32(l2)+2))
v=S|T<<8
if uint32(l5)<=uint32(v){h=k
goto c
}
U= *_i32(a,uint32(l4+v<<2))
h=U
c:w=2
b=base.B2i32(h<=base.I32_extend16_s(t<<(uint(g)%32)|int32(uint32(t)>>(uint(g)%32)))<<(uint(w)%32))&base.B2i32(base.I32_extend16_s(u<<(uint(g)%32)|int32(uint32(u)>>(uint(g)%32)))<<(uint(w)%32)<=h)
goto a
b:return 0
j:b=B
goto a
m:b=1
goto a
l:p=Fn30941(m,l0,l1,l2+E,l3,l4,l5,l6+1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if p!=0{goto o
}
F=j
p:if e==3{goto q
}
q=F
r:if p!=0{goto s
}
G=0
t:if e==3{goto u
}
r=q
v:H=0
if C^base.B2i32(p==H)==H{b=r
goto a
}
I=r
goto n
o:F=1
goto p
q:q=j
goto r
s:G=q
goto t
u:r=G
goto v
}
func Fn30994(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,ap,f,K,d,g,L,b,h,i,z,A,aq,ar,N,O int32
var as,at,au,j,k,P,e,l,B,Q,R,S,av,aw,T,C int32
var U,ax,ay,D,az,n,o,aA,E,F,V,G,W,X,aB,aC int32
var p,c,Y,Z,q,aa,ab,ac,aD,ad,ae,r,af,s,t,H int32
var ag,u,v,ah,w,ai,aE,I,aj,x int32
var ak,y,al,am,an,ao,aF int64
_=aA
J=0
ap=m.G0
f=ap+ -64
m.G0=f
K=6
d= *_i32(a,uint32(l0)+532)
if d==J{x=K
goto a
}
g= *_i32(a,uint32(d)+4)
if g==0{goto e
}
if uint32(l1)<uint32(g){goto f
}
L=g
g:b=J
h=g
h:i=d+88+b*12
z= *_i32(a,uint32(i)+8)
A= *_i32(a,uint32(i)+4)
if uint32(b)<uint32(L){goto i
}
N=int32(*_u8(a,uint32(i)))
O=2
as= *_i32(a,uint32(A+N<<(uint(O)%32)-4))
at= *_i32(a,uint32(A))
au=base.I32_div_s(as-at,O)
j=N
k=au
j:if j!=0{goto k
}
l:aw= *_i32(a,uint32(z))
p=aw
c=h
b: *_i32(a,uint32(f+b<<2))=p
Y=b+1
if uint32(Y)<uint32(c){b=Y
h=c
goto h
}
Z= *_i32(a,uint32(l0)+532)
if Z==0{x=K
goto a
}
q=Z
aa=c
m:ab= *_i32(a,uint32(q))
if ab==0{goto n
}
ac= *_i32(a,uint32(q)+4)
aD= *_i32(a,uint32(q)+136)
ad=0
ae=ad
r=ad
o:af=65536
if ac==0{w=af
goto c
}
s=0
t=af
H=f
p:if uint32(aa)<=uint32(s){goto q
}
ag= *_i32(a,uint32(H))
if int32(uint32(r)>>(uint(s)%32))&1!=0{goto r
}
u=65536-ag
s:if u<=0{goto t
}
if 65535<uint32(u){v=t
goto d
}
v=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(u)*base.I64_extend_i32_u(t)+32768)>>16))
d:ah=s+1
if ac!=ah{s=ah
t=v
H=H+4
goto p
}
w=v
c:ai=aD+r<<2
aE= *_i32(a,uint32(ai))
if w!=aE{goto u
}
I=ae
v:aj=r+1
if aj!=ab{ae=I
r=aj
goto o
}
x=base.I32_extend8_s(I-1)
a:m.G0=f- -64
return x
e:q=d
aa=0
goto m
f:L=l1
goto g
i:aq=int32(*_u8(a,uint32(i)))
ar= *_i32(a,uint32(l2+b<<2))
j=aq
k=ar
goto j
w:aC= *_i32(a,uint32(e+4))
p=aC
c=h
goto b
x:T= *_i32(a,uint32(l))
C=k-T
U=4
ax= *_i32(a,uint32(e+U))
ay= *_i32(a,uint32(e))
D=ax-ay
az= *_i32(a,uint32(l+U))
n=az-T
o=0
ak=base.I64_extend_i32_s(n)
aA=base.B2i32(n<o)
if n<o{goto y
}
y=ak
z:if y==0{goto A
}
al=base.I64_extend_i32_s(D)
if D<0{goto B
}
am=al
C:an=base.I64_extend_i32_s(C)
if C<0{goto D
}
ao=an
E:aF=base.I64_div_u_s(am*ao+int64(uint64(y)>>1),y)
E=base.I32_wrap_i64(aF)
F:F=0
V=C>>31|1
if D<F{goto G
}
G=V
H:if n<o{goto I
}
W=G
J:if W<0{goto K
}
X=E
L:aB= *_i32(a,uint32(d)+4)
p=X
c=aB
goto b
k:P=4
e=z-P
l=A-P
B=0
M:Q=l+4
R= *_i32(a,uint32(Q))
if k==R{goto w
}
if k<R{goto N
}
S=B+1
if j!=S{e=e+4
l=Q
B=S
goto M
}
av= *_i32(a,uint32(z+j<<2-4))
p=av
c=h
goto b
N:if 0<=B-1{goto x
}
goto l
y:y=0-ak
goto z
A:E=2147483647
goto F
B:am=0-al
goto C
D:ao=0-an
goto E
G:G=F-V
goto H
I:W=F-G
goto J
K:X=o-E
goto L
n:x= -1
goto a
q:v=int32(uint32(t)>>1)
goto d
r:u=ag
goto s
t:w=0
goto c
u: *_i32(a,uint32(ai))=w
I=1
goto v
}
func Fn31012(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,K,b,l,L,N,f,O,P,Q,n,o,e,R,p int32
var q,g,r,j,S,k,s,t,u,T,U,V,W,v,w,d int32
var X,x,Y,Z,y,z,aa,ab,ac,A,B,C,h,i,D,ad int32
var E,ae,af,ag,ah,ai,aj,ak,al,am,F,an,G,ao,ap,H int32
var c int32
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
b=K-336
m.G0=b
l= *_i32(a,uint32(l0)+100)
L= *_i32(a,uint32(l1)+60)
m.T0[L].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+272,4,b+268)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
f= *_i32(a,uint32(b)+268)
if f<0{goto e
}
if uint32(f-5)<4294967292{goto f
}
O= *_i32(a,uint32(l0)+100)
P= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l1))
n=0
*_i32(a,uint32(b)+16)=n
o= *_i32(a,uint32(l0)+532)
if o==n{goto g
}
g=o
h:r= *_i32(a,uint32(g)+4)
if r!=0{goto i
}
j: *_i32(a,uint32(g)+4)=f
j=0
*_i32(a,uint32(b)+332)=j
S= *_i32(a,uint32(b)+268)
if j<S{goto k
}
H=j
l: *_i32(a,uint32(l1)+8)=P
*_i32(a,uint32(l1))=Q
c=H
a: *_i32(a,uint32(l1)+12)=c
m.G0=b+336
return
d:base.Wasm_trap_unreachable()
for{}
b:return
e:c=162
goto a
f:c=3
goto a
g:e=Fn30728(m,O,420,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
p= *_i32(a,uint32(b)+16)
if p!=0{c=p
goto a
}
*_i64(a,uint32(e)+136)=0
q=0
*_i32(a,uint32(e)+416)=q
*_i32(a,uint32(e)+24)=q
*_i32(a,uint32(l0)+532)=e
g=e
goto h
i:if r!=f{c=3
goto a
}
goto j
k:k=0
m:s=12
t=k*s
u=t+(b+272)
T= *_i32(a,uint32(u))
*_i32(a,uint32(l1))=T
U= *_i32(a,uint32(u)+4)
*_i32(a,uint32(l1)+8)=U
V= *_i32(a,uint32(l1)+60)
m.T0[V].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+16,20,b+s)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
v=3
w= *_i32(a,uint32(b)+12)
if uint32(w-21)<4294967276{c=v
goto a
}
d=t+(g+88)
X= *_i32(a,uint32(d)+4)
if X!=0{c=v
goto a
}
x=0
Y=Fn30786(m,l,4,x,w,x,b+332)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(d)+4)=Y
y= *_i32(a,uint32(b)+332)
if y!=0{c=y
goto a
}
z=0
aa= *_i32(a,uint32(b)+12)
ab=Fn30786(m,l,4,z,aa,z,b+332)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(d)+8)=ab
A= *_i32(a,uint32(b)+332)
if A!=0{c=A
goto a
}
B= *_i32(a,uint32(b)+12)
*_u8(a,uint32(d))=uint8(B)
if 0<B{goto n
}
c:G=k+1
ao= *_i32(a,uint32(b)+268)
if G<ao{k=G
goto m
}
ap= *_i32(a,uint32(b)+332)
H=ap
goto l
n:C=0
h=b+16
i=C
D=C
o:ad= *_i32(a,uint32(h))
E=1
*_i32(a,uint32(l1))=ad+E
ae= *_i32(a,uint32(h+4))
*_i32(a,uint32(l1)+8)=ae-E
af= *_i32(a,uint32(l1)+36)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *_i32(a,uint32(d)+4)
*_i32(a,uint32(ai+i))=ag
aj= *_i32(a,uint32(l1)+40)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l1,0)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
am= *_i32(a,uint32(d)+8)
*_i32(a,uint32(am+i))=ak
F=D+1
an= *_i32(a,uint32(b)+12)
if F<an{h=h+12
i=i+4
D=F
goto o
}
goto c
goto c
}
func Fn31192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aC,e,b,K,L,v,f,w,j,N,x,O,P,o,p,Q int32
var R,aD,aE,aF,y,q,S,T,aG,U,aH,V,aI,W,aJ,aK int32
var aL,X,Y,z,g,A,k,Z,B,aa,ab,r,s,ac,ad,aM int32
var ae,af,C,h,D,l,ag,E,ah,ai,t,u,aj,ak,aN,c int32
var al,am,an,aO,ao,aP,F,aQ,ap,aq,aR,n,ar,G,as,i int32
var at,aS,au,av,H,aT,aU,aV,aW,aw,ax,ay,I,aX,J,az int32
var aY,aA,aB,aZ,a0,a1,d int32
aC=m.G0
e=aC-16
m.G0=e
b= *_i32(a,uint32(l3)+36)
K=9188654
L=int32(*_u8(a,uint32(l0)))
if L==0{goto g
}
v=l0+1
f=K
w=6
j=L
h:N=int32(*_u8(a,uint32(f)))
if j!=N{o=f
p=j
goto c
}
if N==0{o=f
p=j
goto c
}
if w==0{o=f
p=j
goto c
}
x=1
O=f+x
P=int32(*_u8(a,uint32(v)))
if P!=0{v=v+x
f=O
w=w-x
j=P
goto h
}
o=O
p=0
c:Q=o
R=p
i:aD=int32(*_u8(a,uint32(Q)))
if R-aD==0{goto j
}
X=9220701
Y=int32(*_u8(a,uint32(l0)))
if Y==0{goto k
}
z=l0+1
g=X
A=12
k=Y
l:Z=int32(*_u8(a,uint32(g)))
if k!=Z{r=g
s=k
goto d
}
if Z==0{r=g
s=k
goto d
}
if A==0{r=g
s=k
goto d
}
B=1
aa=g+B
ab=int32(*_u8(a,uint32(z)))
if ab!=0{z=z+B
g=aa
A=A-B
k=ab
goto l
}
r=aa
s=0
d:ac=r
ad=s
m:aM=int32(*_u8(a,uint32(ac)))
if ad-aM==0{goto n
}
ae=9220994
af=int32(*_u8(a,uint32(l0)))
if af==0{goto o
}
C=l0+1
h=ae
D=20
l=af
p:ag=int32(*_u8(a,uint32(h)))
if l!=ag{t=h
u=l
goto e
}
if ag==0{t=h
u=l
goto e
}
if D==0{t=h
u=l
goto e
}
E=1
ah=h+E
ai=int32(*_u8(a,uint32(C)))
if ai!=0{C=C+E
h=ah
D=D-E
l=ai
goto p
}
t=ah
u=0
e:aj=t
ak=u
q:aN=int32(*_u8(a,uint32(aj)))
if ak-aN==0{goto r
}
c=l0
s:al=int32(*_u8(a,uint32(c)))
am=32
if base.B2i32(al|am==am)==0{goto t
}
an=0
*_u8(a,uint32(c))=uint8(an)
aO=int32(*_u8(a,uint32(l0)))
if aO==an{goto f
}
ao=Fn30744(m,l0,b+108)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if ao==0{goto f
}
F= *_i32(a,uint32(ao))
if uint32(F)<=81{goto u
}
aQ= *_i32(a,uint32(b)+100)
ap=aQ+F<<4-1312
if ap==0{goto f
}
aq=ap
v:aR= *_i32(a,uint32(aq)+4)
if aR!=1{goto w
}
f:n=l0+l1
if uint32(n)<=uint32(c){goto x
}
ar=c
y:G=ar+1
as=int32(*_u8(a,uint32(G)))
if as==32{ar=G
goto y
}
aw=as
ax=G
z:ay=ax+base.B2i32(aw&255==34)
if uint32(ay)<uint32(n){goto A
}
aY=int32(*_u8(a,uint32(n)))
aA=aY
aB=n
B:if aA&255==34{goto C
}
D:a0=Fn31194(m,b,l0,ay)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
d=a0
a:m.G0=e+16
return d
g:Q=K
R=0
goto i
j:aE=int32(*_u8(a,uint32(l3)+1))
if aE&32==0{goto E
}
aF= *_i32(a,uint32(b)+96)
y=0
*_i32(a,uint32(e)+12)=y
q=l1-7
if q==y{d=y
goto a
}
S= *_i32(a,uint32(b)+84)
T=l1-6
aG= *_i32(a,uint32(b)+80)
U=Fn30786(m,aF,1,S,S+T,aG,e+12)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(b)+80)=U
V= *_i32(a,uint32(e)+12)
if V!=0{d=V
goto a
}
aI= *_i32(a,uint32(b)+84)
W=U+aI
if q!=0{goto F
}
G:aJ=0
*_u8(a,uint32(W+q))=uint8(aJ)
aK= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=aK+T
aL= *_i32(a,uint32(e)+12)
d=aL
goto a
E:d=0
goto a
b:return 0
F:base.MemoryCopy(m,W,l0+7,q)
goto G
k:ac=X
ad=0
goto m
n: *_i32(a,uint32(l4))=19945
d=0
goto a
o:aj=ae
ak=0
goto q
r:d=0
goto a
t:c=c+1
goto s
x:aW=int32(*_u8(a,uint32(c)))
aw=aW
ax=c
goto z
w: *_u8(a,uint32(c))=uint8(al)
i=l0
H:at=int32(*_u8(a,uint32(i)))
if at==0{au=i
goto I
}
if at!=32{goto J
}
aS=0
*_u8(a,uint32(i))=uint8(aS)
au=i+1
I:av=au-1
K:H=av+1
aT=int32(*_u8(a,uint32(H)))
if aT==32{av=H
goto K
}
aU=Fn31194(m,b,l0,H)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
d=aU
goto a
u:aq=F<<4+25738096
goto v
J:i=i+1
goto H
A:I=n
L:aX=0
*_u8(a,uint32(I))=uint8(aX)
J=I-1
az=int32(*_u8(a,uint32(J)))
if az==32{I=J
goto L
}
aA=az
aB=J
goto B
C:aZ=0
*_u8(a,uint32(aB))=uint8(aZ)
goto D
}
func Fn31453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bC,d,bD,aD,b,i,j,Y,e,f,aE,aF,bE,aG,aH,aI int32
var aJ,aK,aL,z,aM,aN,aO,aP,aQ,aR,aS,A,aT,aU,aV,aW int32
var aX,aY,aZ,t,B,c,C,u,Z,aa,ab,bF,bG,a0,bH,bI int32
var a1,a2,bJ,a3,a4,a5,ac,D,bK,v,k,bL,ad,E,a6,a7 int32
var a8,w,a9,F,ba,bb,bM,bc,bd,be,bN,bO,ae,af,bP,G int32
var bf,bQ,q,H,bR,bS,I,bg,ag,bT,bU,ah,bh,bV,J,ai int32
var bi,aj,bj,ak,bW,bk,bl,bm,bX,al,am,an,K,L,ao,x int32
var bY,N,bn,ap,bZ,O,b0,bo,b1,l,g,n,aq,P,ar,b2 int32
var bp,as,b3,at,b4,b5,b6,bq,br,Q,R,au,bs,r,b7,S int32
var b8,b9,ca,av,aw,y,cb,T,bt,ax,cc,U,cd,bu,ce,o int32
var h,p,ay,V,az,cf,bv,aA,cg,aB,ch,ci,cj,bw,bx,W int32
var X,aC,by,ck,bz,cl,s,bA,cm,cn,co,cp,bB int32
_=bE
bC=m.G0
d=bC-784
m.G0=d
*_i32(a,uint32(d)+20)=l2
*_i32(a,uint32(d)+16)=l1
*_i32(a,uint32(d)+12)=l4
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(d)+4)=l6
*_i32(a,uint32(d))=l5
bD= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(d)+24)=bD
aD= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+28)=aD
b=d
i=l2
j=l4
Y=l5
e=l6
f=aD
n:aE= *_i32(a,uint32(l0)+4)
aF=0-aE
bE=base.B2i32(f<e)
if f<e{goto o
}
aG=e
p:if i<j{goto q
}
aH=j
r:if aF&aG<=aH{goto s
}
t: *_i32(a,uint32(b)+52)=f
aK= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+48)=aK
aL=i+f
z=1
*_i32(a,uint32(b)+44)=aL>>(uint(z)%32)
aM=j+e
*_i32(a,uint32(b)+12)=aM>>(uint(z)%32)
aN= *_i32(a,uint32(b)+8)
aO=aN+Y
*_i32(a,uint32(b)+8)=aO>>(uint(z)%32)
aP= *_i32(a,uint32(b)+16)
aQ=aK+aP
*_i32(a,uint32(b)+40)=aQ>>(uint(z)%32)
aR=i+j
aS=aR+aL
A=2
*_i32(a,uint32(b)+36)=aS>>(uint(A)%32)
aT=aR+aM
*_i32(a,uint32(b)+20)=aT>>(uint(A)%32)
aU=aN+aP
aV=aU+aO
*_i32(a,uint32(b)+16)=aV>>(uint(A)%32)
aW=aU+aQ
*_i32(a,uint32(b)+32)=aW>>(uint(A)%32)
aX=3
*_i32(a,uint32(b)+28)=(aT+aS)>>(uint(aX)%32)
aY=(aW+aV)>>(uint(aX)%32)
*_i32(a,uint32(b)+24)=aY
s=b+24
bA=aY
u:cm= *_i32(a,uint32(s)+4)
cn= *_i32(a,uint32(s)+12)
co= *_i32(a,uint32(s)+20)
cp= *_i32(a,uint32(s)+28)
b=s
i=co
j=cn
Y=bA
e=cm
f=cp
goto n
e:m.G0=d+784
return bB
v:bB=1
goto e
a:goto v
w:if e==f{goto f
}
aZ= *_i32(a,uint32(l0)+80)
if f<e{goto x
}
t=2
y:if aZ!=t{goto z
}
A:K= *_i32(a,uint32(l0)+56)
L= *_i32(a,uint32(l0)+52)
if f<e{goto B
}
r=0
b7= *_i32(a,uint32(b)+4)
S=r-b7
*_i32(a,uint32(b)+4)=S
b8= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=r-b8
b9= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=r-b9
ca= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=r-ca
av=r-K
aw=r-L
if S<av{goto b
}
y= *_i32(a,uint32(b+24)+4)
if aw<y{goto b
}
if S<=aw{goto C
}
T=aw
D:if av<=y{goto E
}
ax=av
F:if ax==y{goto G
}
U=ax
H:if T<U{goto b
}
cd= *_i32(a,uint32(l0)+28)
bu= *_i32(a,uint32(l0)+32)
ce= *_i32(a,uint32(l0))
if uint32(cd)<=uint32(bu+int32(uint32(T-U)>>(uint(ce)%32))<<2+4){goto I
}
o=b
h=U
p=bu
J:ay= *_i32(a,uint32(o))
V= *_i32(a,uint32(o)+4)
if h<V{goto K
}
if h==V{goto L
}
bw=h
bx=p
M:W=bw
X=bx
aC=o-24
g:if W<=T{o=aC
h=W
p=X
goto J
}
*_i32(a,uint32(l0)+32)=X
b:by=0
N:ck= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0-ck
if by!=0{goto a
}
f: *_i32(a,uint32(l0)+48)=e
*_i32(a,uint32(l0)+44)=Y
if b==d{bB=0
goto e
}
bz=b-24
cl= *_i32(a,uint32(bz))
s=bz
bA=cl
goto u
o:aG=f
goto p
q:aH=i
goto r
s:if e<f{goto O
}
aI=e
P:if j<i{goto Q
}
aJ=j
R:if aJ<=(aI+aE-1)&aF{goto w
}
goto t
O:aI=f
goto P
Q:aJ=i
goto R
x:t=1
goto y
z:if aZ!=0{goto S
}
T:af= *_i32(a,uint32(l0)+68)
if af!=0{goto U
}
V:G= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+68)=G
bf=G+28
*_i32(a,uint32(l0)+32)=bf
bQ= *_i32(a,uint32(l0)+28)
if uint32(bQ)<=uint32(bf){goto W
}
*_i32(a,uint32(G)+12)=0
q=G
X:H=int32(*_u8(a,uint32(l0)+40))
*_u16(a,uint32(q)+20)=uint16(H)
if t==1{goto Y
}
bU= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(l0)+48)
bh= *_i32(a,uint32(l0)+4)
if bU<=ah&(bh-1){goto Z
}
aa:J=ah&(0-bh)
ai=ah
h:bi= *_i32(a,uint32(l0)+56)
if J<bi{goto ab
}
aj=bi
ac:bj= *_i32(a,uint32(l0)+52)
if bj<aj{goto ad
}
ak=bj
ae:bW= *_i32(a,uint32(l0))
*_i32(a,uint32(q)+16)=ak>>(uint(bW)%32)
bk=0
bl=80
if ak!=ai{al=t
am=bl
an=bk
goto i
}
bm= *_i32(a,uint32(l0)+32)
bX= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(bm))=bX
*_i32(a,uint32(l0)+32)=bm+4
al=t
am=bl
an=bk
i: *_i32(a,uint32(l0+am))=al
if an!=0{goto a
}
goto A
S:B= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(l0)+68)
C=c+28
u=(B-C)>>2
if u<0{goto af
}
if C!=B{goto ag
}
ah:ae=0
j:if ae!=0{goto a
}
goto T
af: *_i32(a,uint32(l0)+36)=99
ae=1
goto j
ai: *_i32(a,uint32(l0)+36)=98
ae=1
goto j
ag: *_i32(a,uint32(c)+12)=u
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(l0)+48)
ab=int32(*_u16(a,uint32(c)+20))
if ab&8!=0{goto aj
}
bH= *_i32(a,uint32(l0)+8)
if bH<=(aa+Z-1)&(0-Z)-aa{goto ak
}
al:a1=1
a2=u-a1
*_i32(a,uint32(c)+8)=a2
bJ= *_i32(a,uint32(c)+16)
a3=bJ+a1
a4=a3-u
*_i32(a,uint32(c)+16)=a4
a5=C+a2<<2
ac=a3
D=a4
am:bK= *_i32(a,uint32(a5))
*_i32(a,uint32(c)+24)=bK
v= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+64)
if k!=0{goto an
}
ao: *_i32(a,uint32(v+k<<2))=ac
ap:if k==0{goto aq
}
ad=k<<2+v-4
E=k
ar:a6= *_i32(a,uint32(ad))
if a6<=D{goto as
}
a7=E-1
if a7!=0{ad=ad-4
E=a7
goto ar
}
w= -1
c:a9=v-4
*_i32(a,uint32(l0)+28)=a9
if uint32(a9)<=uint32(B){goto ai
}
F=v+w<<2
ba=w+1
bb=D
at:bM= *_i32(a,uint32(F))
*_i32(a,uint32(F))=bb
bc=ba-1
if 0<=bc{F=F-4
ba=bc
bb=bM
goto at
}
*_i32(a,uint32(l0)+64)=k+1
au:bd= *_i32(a,uint32(l0)+76)
if bd==0{goto av
}
be=bd
aw: *_i32(a,uint32(c))=B
*_i32(a,uint32(c)+4)=be
bN=int32(*_u16(a,uint32(l0)+60))
bO=bN+1
*_u16(a,uint32(l0)+60)=uint16(bO)
goto ah
aj:bF= *_i32(a,uint32(l0)+8)
if bF<=(Z-1)&aa{goto ax
}
ay: *_i32(a,uint32(c)+8)=0
a0= *_i32(a,uint32(c)+16)
a5=C
ac=a0+u
D=a0
goto am
ax:bG=ab|16
*_u16(a,uint32(c)+20)=uint16(bG)
goto ay
ak:bI=ab|32
*_u16(a,uint32(c)+20)=uint16(bI)
goto al
an:bL= *_i32(a,uint32(v+k<<2))
if ac<=bL{goto ap
}
goto ao
aq:w= -1
goto c
as:a8=E-1
if E<=0{w=a8
goto c
}
if D<=a6{goto au
}
w=a8
goto c
av: *_i32(a,uint32(l0)+76)=c
be=c
goto aw
U:bP= *_i32(a,uint32(af)+12)
if bP==0{q=af
goto X
}
goto V
W:al=98
am=36
an=1
goto i
Y:bR=H|8
*_u16(a,uint32(q)+20)=uint16(bR)
bS= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(l0)+48)
bg= *_i32(a,uint32(l0)+4)
ag=(I+bg-1)&(0-bg)
if ag-I<bS{J=ag
ai=I
goto h
}
bT=H|40
*_u16(a,uint32(q)+20)=uint16(bT)
J=ag
ai=I
goto h
Z:bV=H|16
*_u16(a,uint32(q)+20)=uint16(bV)
goto aa
ab:aj=J
goto ac
ad:ak=aj
goto ae
B:ao= *_i32(a,uint32(b)+4)
if ao<L{goto d
}
x= *_i32(a,uint32(b+24)+4)
if K<x{goto d
}
if ao<=K{goto az
}
N=K
aA:if L<=x{goto aB
}
ap=L
aC:if ap==x{goto aD
}
O=ap
aE:if N<O{goto d
}
b0= *_i32(a,uint32(l0)+28)
bo= *_i32(a,uint32(l0)+32)
b1= *_i32(a,uint32(l0))
if uint32(b0)<=uint32(bo+int32(uint32(N-O)>>(uint(b1)%32))<<2+4){goto aF
}
l=b
g=O
n=bo
aG:aq= *_i32(a,uint32(l))
P= *_i32(a,uint32(l)+4)
if g<P{goto aH
}
if g==P{goto aI
}
bq=g
br=n
aJ:Q=bq
R=br
au=l-24
k:if Q<=N{l=au
g=Q
n=R
goto aG
}
*_i32(a,uint32(l0)+32)=R
d:bs=0
aK:if bs!=0{goto a
}
goto f
aF: *_i32(a,uint32(l0)+36)=98
bs=1
goto aK
az:bY= *_i32(a,uint32(l0)+4)
N=ao&(0-bY)
goto aA
aB:bn= *_i32(a,uint32(l0)+4)
ap=(x+bn-1)&(0-bn)
goto aC
aD:bZ= *_i32(a,uint32(l0)+4)
O=bZ+x
goto aE
aH:ar=l+24
b2= *_i32(a,uint32(ar)+4)
bp=P-b2
as= *_i32(a,uint32(l0)+16)
if as<bp{goto l
}
b3= *_i32(a,uint32(ar))
at=aq-b3
if as<at{goto l
}
if 0-at<=as{goto aL
}
l:Fn31457(m,l)
a=m.M
Q=g
R=n
au=ar
goto k
aL:b4=base.I32_div_s(at*(P-g),bp)
*_i32(a,uint32(n))=aq-b4
b5= *_i32(a,uint32(l0)+4)
Q=b5+g
R=n+4
au=l-24
goto k
aI: *_i32(a,uint32(n))=aq
b6= *_i32(a,uint32(l0)+4)
bq=b6+g
br=n+4
goto aJ
I: *_i32(a,uint32(l0)+36)=98
by=1
goto N
C:cb= *_i32(a,uint32(l0)+4)
T=S&(0-cb)
goto D
E:bt= *_i32(a,uint32(l0)+4)
ax=(y+bt-1)&(0-bt)
goto F
G:cc= *_i32(a,uint32(l0)+4)
U=cc+y
goto H
K:az=o+24
cf= *_i32(a,uint32(az)+4)
bv=V-cf
aA= *_i32(a,uint32(l0)+16)
if aA<bv{goto m
}
cg= *_i32(a,uint32(az))
aB=ay-cg
if aA<aB{goto m
}
if 0-aB<=aA{goto aM
}
m:Fn31457(m,o)
a=m.M
W=h
X=p
aC=az
goto g
aM:ch=base.I32_div_s(aB*(V-h),bv)
*_i32(a,uint32(p))=ay-ch
ci= *_i32(a,uint32(l0)+4)
W=ci+h
X=p+4
aC=o-24
goto g
L: *_i32(a,uint32(p))=ay
cj= *_i32(a,uint32(l0)+4)
bw=cj+h
bx=p+4
goto M
}
func Fn31584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var h,O,f,P,i,b,j,Q,e,g,d,k,R,l,S,n int32
var o,T,p,U,V,q,r,W,s,c int32
var t,u,v,w,X,Y,x,y,z,A,B,Z,aa,C,D,E int64
var F,G,ab,ac,H,I,J,K,L,ad,ae,N int64
h=0
*_i32(a,uint32(l6))=h
*_i32(a,uint32(l5))=h
O=int32(*_u8(a,uint32(l0)+uint32(_consts[177])))
if O!=0{goto c
}
d:return
c:f=l4-l2
P= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(P)+236))
if i!=0{goto e
}
b=f
f:j= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(j)+16)
e=16
g=l3-l1
*_i32(a,uint32(j)+16)=Q+(f>>(uint(e)%32)*(l1>>(uint(e)%32))-g>>(uint(e)%32)*(l2>>(uint(e)%32)))
if i!=0{goto g
}
d=g
h:if 0<=d{goto i
}
n=0
o=n-d
if n<=b{goto j
}
if 0-b<<1<o{goto k
}
q= *_i32(a,uint32(l0)+uint32(_consts[178]))
r=0
if r-d<<1<r-b{goto l
}
I=base.I64_extend_i32_s(q)* -45874
J=63
K=32768
L=16
ad=int64(uint64(I+I>>(uint(J)%64)+K)>>(uint(L)%64))
*_u32(a,uint32(l5))=uint32(ad)
ae=int64(*_i32(a,uint32(l0)+uint32(_consts[179])))
N=ae*111411
c=base.I32_wrap_i64(int64(uint64(N+N>>(uint(J)%64)+K)>>(uint(L)%64)))
a: *_i32(a,uint32(l6))=c
goto d
e:b=0-f
goto f
b:s=0
*_i32(a,uint32(l5))=s
c=s
goto a
g:d=0-g
goto h
i:if 0<=b{goto m
}
if 0-b<<1<d{goto b
}
l= *_i32(a,uint32(l0)+uint32(_consts[178]))
if d<<1<0-b{goto n
}
y=base.I64_extend_i32_s(l)* -45874
z=63
A=32768
B=16
Z=int64(uint64(y+y>>(uint(z)%64)+A)>>(uint(B)%64))
*_u32(a,uint32(l5))=uint32(Z)
aa=int64(*_i32(a,uint32(l0)+uint32(_consts[179])))
C=aa*19661
c=base.I32_wrap_i64(int64(uint64(C+C>>(uint(z)%64)+A)>>(uint(B)%64)))
goto a
m:if b<<1<d{goto b
}
k= *_i32(a,uint32(l0)+uint32(_consts[178]))
if!(d<<1<b){t=base.I64_extend_i32_s(k)*45875
u=63
v=32768
w=16
X=int64(uint64(t+t>>(uint(u)%64)+v)>>(uint(w)%64))
*_u32(a,uint32(l5))=uint32(X)
Y=int64(*_i32(a,uint32(l0)+uint32(_consts[179])))
x=Y*19661
c=base.I32_wrap_i64(int64(uint64(x+x>>(uint(u)%64)+v)>>(uint(w)%64)))
goto a
}
*_i32(a,uint32(l5))=k
R= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=R
goto a
n: *_i32(a,uint32(l5))=0-l
S= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=S
goto a
j:if b<<1<o{goto o
}
p= *_i32(a,uint32(l0)+uint32(_consts[178]))
if 0-d<<1<b{goto p
}
D=base.I64_extend_i32_s(p)*45875
E=63
F=32768
G=16
ab=int64(uint64(D+D>>(uint(E)%64)+F)>>(uint(G)%64))
*_u32(a,uint32(l5))=uint32(ab)
ac=int64(*_i32(a,uint32(l0)+uint32(_consts[179])))
H=ac*111411
c=base.I32_wrap_i64(int64(uint64(H+H>>(uint(E)%64)+F)>>(uint(G)%64)))
goto a
o: *_i32(a,uint32(l5))=0
T= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=T<<1
goto a
p: *_i32(a,uint32(l5))=p
U= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=U
goto a
k: *_i32(a,uint32(l5))=0
V= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=V<<1
goto a
l: *_i32(a,uint32(l5))=0-q
W= *_i32(a,uint32(l0)+uint32(_consts[179]))
c=W
goto a
}
func Fn32374(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,f,p,q,r,B,g,C,ai,D,s,t,d,E,h int32
var F,aj,G,ak,i,al,am,H,I,J,an,K,L,N,j,c int32
var O,u,v,P,Q,k,R,S,T,l,w,x,U,V,ao,ap int32
var W,X,Y,Z,aa,y,z,ab,n,A,ac,aq,ad,ae,af,ag int32
var o,ah int32
b=int32(*_i16(a,uint32(l0)))
e=int32(*_i16(a,uint32(l0)+2))
f=int32(*_i16(a,uint32(l1)+2))
if e<=f{goto e
}
p=e-f
q=p+b
if 128<q{goto a
}
if b<=0{goto b
}
if b&3==0{goto f
}
r=2
B=b&3
g=l0+b<<(uint(r)%32)
C=B
g:ai= *_i32(a,uint32(g))
*_i32(a,uint32(g+(e<<(uint(r)%32)-f<<(uint(r)%32))))=ai
D=C-1
if D!=0{g=g-4
C=D
goto g
}
s=b-B
h:if uint32(b)<4{goto b
}
t=2
d=s<<(uint(t)%32)+l0-12
E=s+4
i:h=d+(e<<(uint(t)%32)-f<<(uint(t)%32))
F=12
aj= *_i32(a,uint32(d+F))
*_i32(a,uint32(h+F))=aj
G=8
ak= *_i32(a,uint32(d+G))
*_i32(a,uint32(h+G))=ak
i=4
al= *_i32(a,uint32(d+i))
*_i32(a,uint32(h+i))=al
am= *_i32(a,uint32(d))
*_i32(a,uint32(h))=am
H=E-i
if i<H{d=d-16
E=H
goto i
}
b:I=p<<2
if I!=0{goto j
}
k:J=e-p
*_u16(a,uint32(l0)+2)=uint16(J)
*_u16(a,uint32(l0))=uint16(q)
an=int32(*_u16(a,uint32(l1)+2))
K=q
L=J
N=an
l:j=base.I32_extend16_s(L)
c=base.I32_extend16_s(K)
O=j+c
u=base.I32_extend16_s(N)
v=int32(*_i16(a,uint32(l1)))
P=u+v
if P<O{goto m
}
Q=P
n:if 128<=Q-j{goto a
}
k=u-j
if k<=c{goto c
}
R=(k-c)<<2
if R==0{goto c
}
base.MemoryFill(m,l0+c<<2+4,int32(0),R)
c:if v<=0{o=k
goto d
}
S=2
T=4
l=u<<(uint(S)%32)-j<<(uint(S)%32)+l0+T
w=l1+T
x=k
U=0
V=v
o:ao= *_i32(a,uint32(w))
if x<c{goto p
}
W=0
q:X=ao+(W+U)
*_i32(a,uint32(l))=X&268435455
Y=4
Z=l+Y
aa=1
y=x+aa
z=int32(uint32(X)>>28)
ab=V-aa
if ab!=0{l=Z
w=w+Y
x=y
U=z
V=ab
goto o
}
if z==0{o=y
goto d
}
n=Z
A=y
ac=z
r:if A<c{goto s
}
ad=0
t:ae=ad+ac
*_i32(a,uint32(n))=ae&268435455
af=A+1
ag=int32(uint32(ae)>>28)
if ag!=0{n=n+4
A=af
ac=ag
goto r
}
o=af
d:if c<o{goto u
}
ah=c
v: *_u16(a,uint32(l0))=uint16(ah)
return
a:base.Wasm_trap_unreachable()
for{}
e:K=b
L=e
N=f
goto l
f:s=b
goto h
j:base.MemoryFill(m,l0+4,int32(0),I)
goto k
m:Q=O
goto n
p:ap= *_i32(a,uint32(l))
W=ap
goto q
s:aq= *_i32(a,uint32(n))
ad=aq
goto t
u:ah=o
goto v
}
func Fn32935(m*base.Module,l0 int32)int32{a:=m.M
var ac,ad,ae,n,g,af,h,ag,o,ah,ai,aj,ak,d,p,al int32
var q,am,an,c,ao,G,ap,aq,r,ar,H,as,at,au,I,s int32
var J,e,K,av,aw,t,ax,L,ay,az,aA,N,u,aB,i,j int32
var v,w,aC,O,aD,P,k,aE,aF,aG,aH,aI,aJ,f,x,aK int32
var Q,y,aL,aM,R,aN,aO,aP,aQ,aR,aS,aT,aU,S,b int32
var aV,aW,T,aX,z,U,V,W,aY,A,X,Y,Z,aZ,a0,a1 int64
var a2,a3,a4,B,a5,a6,a7,a8,a9,C int64
var aa,ba,D,ab,E,l,F float64
_=ag
ac=m.G0
ad=m.G4
if ac-ad<65536{goto k
}
ae=m.G0
n=16
g=ae-n
m.G0=g
af=m.G0
h=af-n
m.G0=h
ag=Fn37732(m,h)
a=m.M
aV= *_i64(a,uint32(h))
aW= *_i64(a,uint32(h)+8)
m.G0=h+n
T=1000
aX=base.I64_div_s(aW,T)
aa=base.F64_convert_i64_s(aV*T+aX)
o= *_i32(a,uint32(l0)+100)
if o==0{goto b
}
ba= *_f64(a,uint32(l0)+104)
if base.F64_ge(aa,ba)==0{goto b
}
ah= *_i32(a,uint32(o))
ai= *_i32(a,uint32(ah)+36)
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,o)
a=m.M
ak=m.ExcPending
if ak!=0{goto l
}
b=aj
a:m.G0=g+16
return b
k:base.Wasm_trap_unreachable()
for{}
b:d=0
*_i32(a,uint32(g)+12)=d
p=g+12
al=m.G0
q=al-16
m.G0=q
am= *_i32(a,uint32(p))
if d<am{c=d
goto c
}
D=base.F64_floor(base.F64_div(aa,float64(8.64e+07)))
if base.F64_gt(D,float64(2.147483647e+09))|base.F64_lt(D,float64(-2.147483648e+09))!=0{goto m
}
an=Fn32145(m,base.I32_trunc_sat_f64_s(D),q+14,p)
a=m.M
c=an
c:m.G0=q+16
ao= *_i32(a,uint32(g)+12)
if 0<ao{b=d
goto a
}
z=base.I64_extend_i32_s(c)-1
U=z*365
if 0<c{goto n
}
r=0-c
ar=base.I32_div_u_s(r,int32(400))
H= -1
as=base.I32_div_u_s(r,int32(100))
V=base.I64_extend_i32_s(1721422-int32(uint32(r)>>2))+base.I64_extend_i32_s(ar^H)+U
W=base.I64_extend_i32_s(as^H)
o:if c&3!=0{s=0
goto d
}
at=base.I32_rem_s(c,int32(100))
if at!=0{s=12
goto d
}
au=base.I32_rem_s(c,int32(400))
if au!=0{goto p
}
I=12
q:s=I
d:aY=int64(*_i16(a,uint32(s<<1)+uint32(_consts[180])))
J=1
e=c+J
A=base.I64_extend_i32_s(e)-1
X=A*365
if 0<e{goto r
}
t=0-e
ax=base.I32_div_u_s(t,int32(400))
L= -1
ay=base.I32_div_u_s(t,int32(100))
Y=base.I64_extend_i32_s(1721422-int32(uint32(t)>>2))+base.I64_extend_i32_s(ax^L)+X
Z=base.I64_extend_i32_s(ay^L)
s:if e&3!=0{u=0
goto e
}
az=base.I32_rem_s(e,int32(100))
if az!=0{u=12
goto e
}
aA=base.I32_rem_s(e,int32(400))
if aA!=0{goto t
}
N=12
u:u=N
e:aZ=int64(*_i16(a,uint32(u<<1)+uint32(_consts[180])))
aB=int32(*_u16(a,uint32(l0)+72))
i=int32(*_i16(a,uint32(l0)+70))
j=int32(*_i16(a,uint32(l0)+68))
v=base.I32_extend16_s(aB+(i+j))
if v<=0{b=d
goto a
}
ab=base.F64_convert_i64_s((aZ+(base.I64_extend_i32_s(J)+Y-Z)-2440586)*86400)
if j<=0{goto v
}
P= *_i32(a,uint32(l0)+76)
a3=int64(*_u32(a,uint32(P)))
a4=int64(*_u32(a,uint32(P+4)))
B=a3<<32|a4
f:k=0
E=base.F64_convert_i64_s(B)
if base.F64_ge(E,ab)!=0{b=k
goto a
}
l=base.F64_convert_i64_s((aY+(base.I64_extend_i32_s(int32(1))+V-W)-2440586)*86400)
if base.F64_ge(E,l)==0{goto g
}
aE= *_i32(a,uint32(l0)+92)
aF= *_i32(a,uint32(l0)+96)
aG=int32(*_u8(a,uint32(aF)))
aH= *_i32(a,uint32(aE+aG<<3)+4)
if aH==0{goto g
}
b=1
goto a
l:return 0
m: *_i32(a,uint32(p))=1
c=d
goto c
n:G=base.I32_wrap_i64(z)
ap=base.I32_div_u_s(G,int32(400))
aq=base.I32_div_u_s(G,int32(100))
V=base.I64_extend_i32_u(ap)+(U+int64(uint64(z)>>2)&1073741823)+1721423
W=base.I64_extend_i32_u(aq)
goto o
p:I=0
goto q
r:K=base.I32_wrap_i64(A)
av=base.I32_div_u_s(K,int32(400))
aw=base.I32_div_u_s(K,int32(100))
Y=base.I64_extend_i32_u(av)+(X+int64(uint64(A)>>2)&1073741823)+1721423
Z=base.I64_extend_i32_u(aw)
goto s
t:N=0
goto u
v:w=base.I32_extend16_s(0-j)
if!(i<=w){aD= *_i32(a,uint32(l0)+80)
a2=int64(*_i32(a,uint32(aD+w<<2)))
B=a2
goto f
}
aC= *_i32(a,uint32(l0)+84)
O=aC+base.I32_extend16_s(w-i)<<3
a0=int64(*_u32(a,uint32(O)))
a1=int64(*_u32(a,uint32(O+4)))
B=a0<<32|a1
goto f
g:if base.F64_gt(E,l)==0{goto w
}
aI= *_i32(a,uint32(l0)+92)
aJ= *_i32(a,uint32(aI)+4)
if aJ!=0{b=1
goto a
}
w:if v==1{b=k
goto a
}
f=1
x=12
x:if f<j{goto y
}
y=base.I32_extend16_s(f-j)
if y<i{goto z
}
aM= *_i32(a,uint32(l0)+84)
R=aM+base.I32_extend16_s(y-i)<<3
a8=int64(*_u32(a,uint32(R)))
a9=int64(*_u32(a,uint32(R+4)))
C=a8<<32|a9
h:F=base.F64_convert_i64_s(C)
if base.F64_ge(F,ab)!=0{b=k
goto a
}
if base.F64_ge(F,l)==0{goto i
}
aN= *_i32(a,uint32(l0)+92)
aO= *_i32(a,uint32(l0)+96)
aP=int32(*_u8(a,uint32(aO+f)))
aQ= *_i32(a,uint32(aN+aP<<3)+4)
if aQ==0{goto i
}
b=1
goto a
j:b=k
goto a
y:aK= *_i32(a,uint32(l0)+76)
Q=aK+x
a5=int64(*_u32(a,uint32(Q-4)))
a6=int64(*_u32(a,uint32(Q)))
C=a5<<32|a6
goto h
z:aL= *_i32(a,uint32(l0)+80)
a7=int64(*_i32(a,uint32(aL+y<<2)))
C=a7
goto h
i:if base.F64_gt(F,l)==0{goto A
}
aR= *_i32(a,uint32(l0)+92)
aS= *_i32(a,uint32(l0)+96)
aT=int32(*_u8(a,uint32(aS+f-1)))
aU= *_i32(a,uint32(aR+aT<<3)+4)
if aU!=0{b=1
goto a
}
A:S=f+1
if v!=S{f=S
x=x+8
goto x
}
goto j
goto j
}
func Fn32972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32,l5 int32,l6 int32){a:=m.M
var A,Y,b,Z,aa,B,C,D,E,e,k,o,d,f,ab,F int32
var p,ac,ad,G,ae,af,ag,ah,ai,H,I,q,r,aj,ak,l int32
var g,h,J,K,s,n,c,L,i,al,N,O,am,an,ao,t int32
var ap,aq,ar,as,at,au,av,aw,ax,P,Q,u,v,ay,az,w int32
var x,R,S,y,z int32
var aA,aB,T,U,V,aC,aD int64
var W,j,X float64
_,_,_,_=ah,aj,aw,ay
A=0
Y=m.G0
b=Y-128
m.G0=b
Fn32051(m,l6,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if 63<l5{goto b
}
aa= *_i32(a,uint32(l1)+8)
B=int32(*_i16(a,uint32(l1)+4))
if B<0{goto i
}
C=B>>5
j:if C==0{goto b
}
*_i64(a,uint32(b)+120)= -4294967296
D=25935596
*_i32(a,uint32(b)+116)=D
*_i32(a,uint32(b)+104)=D
aA= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(b)+108)=aA
E=l5+1
e=l4
k=l0+80
o=0
d=A
f= -1
k:ab= *_i32(a,uint32(k))
if ab==0{l=e
g=d
h=f
goto c
}
F=int32(1)<<(uint(o)%32)
if e&F!=0{l=e
g=d
h=f
goto c
}
p=Fn32037(m,b+8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(k))
G=int32(int64(e)|int64(F))
ae=Fn33081(m,ad,l1,b+104,0,l3,G,E,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{q=d
r=f
goto d
}
ag= *_i32(a,uint32(b)+108)
if ag<=d{q=d
r=f
goto d
}
ah=Fn32041(m,l6,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
H= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+120)=H
I= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+124)=I
q=H
r=I
d:aB= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(b)+108)=aB
aj=Fn32044(m,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l=G
g=q
h=r
c:J=o+1
if J!=6{e=l
k=k+4
o=J
d=g
f=h
goto k
}
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(l3)&9223372036854775807))==0{goto l
}
V=0
m:s= *_i32(a,uint32(l0)+72)
if s<=0{y=g
z=h
goto e
}
n=s<<2-4
c=g
L=s+1
i=h
n:al= *_i32(a,uint32(l1)+8)
N=int32(*_i16(a,uint32(l1)+4))
if N<0{goto o
}
O=N>>5
p:if O<=c{y=c
z=i
goto e
}
am=int32(*_u8(a,uint32(l0)+120))
if am==0{goto q
}
f:t=Fn32037(m,b+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+68)
ar= *_i32(a,uint32(aq+n))
as=int32(*_i8(a,uint32(l0)+120))
at=Fn33081(m,ar,l1,b+104,as,l3,l,E,t)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{u=c
v=i
goto g
}
av= *_i32(a,uint32(b)+108)
if av<=c{u=c
v=i
goto g
}
aw=Fn32041(m,l6,t)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
P= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+120)=P
Q= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+124)=Q
u=P
v=Q
g:aD= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(b)+108)=aD
ay=Fn32044(m,t)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
w=u
x=v
r:R=1
S=L-R
if uint32(R)<uint32(S){n=n-4
c=w
L=S
i=x
goto n
}
y=w
z=x
e: *_i32(a,uint32(l2)+8)=z
*_i32(a,uint32(l2)+4)=y
b:m.G0=b+128
return
a:return
i:C=aa
goto j
l:W=float64(-1.8014398509481984e+16)
if base.F64_lt(l3,W)!=0{j=W
goto h
}
if base.F64_gt(l3,float64(1.8014398509481984e+16))==0{j=l3
goto h
}
j=float64(1.8014398509481984e+16)
h:K=base.F64_lt(j,float64(0))
if K!=0{goto s
}
X=j
t:T=base.I64_trunc_sat_f64_s(base.F64_floor(X))
if K!=0{goto u
}
U=T
v:V=U
goto m
s:X=base.F64_neg(j)
goto t
u:U=0-T
goto v
o:O=al
goto p
q:an= *_i32(a,uint32(l0)+68)
ao= *_i32(a,uint32(an+n))
aC= *_i64(a,uint32(ao))
if V<=aC{w=c
x=i
goto r
}
goto f
goto f
}
func Fn33079(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var a9,ba,bb,b,bc,X,e,c,bd,Y,be,bf,t,i,u,j int32
var bg,bh,v,bi,k,Z,aa,w,ab,ac,ad,ae,af,ag,d,x int32
var ah,bj,ai,y,aj,ak,h,al,z,am,l,bk,bl,A,bm,n int32
var an,ao,B,ap,aq,ar,as,at,au,o,av,aw,ax,bn,bo,ay int32
var az,C,aA,bp,f,bq,aB,D,p,aC,aD,E,aE,F,aF,G int32
var H,br,bs,I,bt,aG,aH,bu,bv,bw,bx,aI,by,aJ,aK,aL int32
var J,aM,bz,K,bA,aN,aO,bB,bC,bD,bE,L,bF,g,bG,aP int32
var N,q,O,aQ,aR,aS,P,aT,Q,R,bH,bI,S,bJ,aU,aV int32
var bK,bL,bM,bN,bO,aW,aX,bP,aY,aZ,T,U,r,bQ,a0,bR int32
var bS,bT,s,bU,a1,bV,bW,bX int32
var a2,V,W,a3,a4,a5,a6,a7,a8,bY int64
_,_,_,_,_,_,_,_,_=be,br,bu,bw,bB,bD,bH,bK,bM
a9=m.G0
ba=m.G4
if a9-ba<65536{goto f
}
bb=m.G0
b=bb+ -64
m.G0=b
bc= *_i32(a,uint32(l0)+24)
X=int32(*_i16(a,uint32(l0)+20))
if X<0{goto g
}
e=X>>5
h:c=l0+16
bd= *_i32(a,uint32(l0)+92)
if bd==0{goto i
}
t= -1
i=e&(e>>31)
u=e-i
j=int32(*_i16(a,uint32(c)+4))
if j&1!=0{d=t
goto b
}
bg=int32(*(*uint16)(unsafe.Add(a,_consts[181])))
if bg==0{d=t
goto b
}
bh= *_i32(a,uint32(c)+16)
if j&2!=0{goto j
}
v=bh
k:bi= *_i32(a,uint32(c)+8)
if j<0{goto l
}
k=j>>5
m:if i<k{goto n
}
Z=k
o:aa=0
if aa<=i{goto p
}
w=aa
q:ab=k-w
if u<ab{goto r
}
ac=ab
s:ad=0
if ad<=u{goto t
}
ae=ad
u:af=Fn35764(m,v+w<<1,ae,25873850,t)
a=m.M
if af!=0{goto v
}
ag= -1
w:d=ag
b:x=int32(*_i16(a,uint32(l0)+20))
ah=x>>5
if d<0{goto x
}
ai= *_i32(a,uint32(l0)+24)
if x<0{goto y
}
y=ah
z:if d<y{goto A
}
aj=y
B:ak=ai
h=aj
C:if x<0{goto D
}
al=ah
E:z=al-h
am= -1
l=int32(*_i16(a,uint32(c)+4))
if l&1!=0{o=am
goto c
}
bk=int32(*(*uint16)(unsafe.Add(a,_consts[182])))
if bk==0{o=am
goto c
}
bl= *_i32(a,uint32(c)+16)
if l&2!=0{goto F
}
A=bl
G:bm= *_i32(a,uint32(c)+8)
if l<0{goto H
}
n=l>>5
I:if h<n{goto J
}
an=n
K:ao=0
if ao<=h{goto L
}
B=ao
M:ap=n-B
if z<ap{goto N
}
aq=ap
O:ar=0
if ar<=z{goto P
}
as=ar
Q:at=Fn35764(m,A+B<<1,as,25873856,-1)
a=m.M
if at!=0{goto R
}
au= -1
S:o=au
c:av=int32(*_i16(a,uint32(l2)+4))
aw=0
ax=5
bn= *_i32(a,uint32(l2)+8)
bo= *_i32(a,uint32(l0)+24)
ay=int32(*_i16(a,uint32(l0)+20))
if ay<aw{goto T
}
az=ay>>(uint(ax)%32)
U:if o<az-1{goto V
}
W:if av<aw{goto X
}
aI=av>>(uint(ax)%32)
Y:by= *_i32(a,uint32(l0)+92)
aJ= *_i32(a,uint32(l0)+8)
aK=int32(*_u16(a,uint32(l0)+12))
if aJ==0{goto Z
}
a2=base.I64_extend_i32_u(aJ)
if aK&1!=0{goto aa
}
V=1
ab:aL=int32(uint32(aK)>>1)
if aL!=0{goto ac
}
a7=V
ad:a8=a7
ae:bY=base.I64_div_u_s(l1,a8)
Fn33093(m,b,by,base.I32_wrap_i64(bY),l5)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
K=0
bA= *_i32(a,uint32(b)+8)
aN=int32(*_i16(a,uint32(b)+4))
if aN<K{goto af
}
aO=aN>>5
ag:bB=Fn35558(m,l2,l3,K,b,K,aO)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn35521(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if 0<d{goto ah
}
ai:bO= *_i32(a,uint32(l0)+24)
aW=int32(*_i16(a,uint32(l0)+20))
if aW<0{goto aj
}
aX=aW>>5
ak:bP= *_i32(a,uint32(l2)+8)
aY=int32(*_i16(a,uint32(l2)+4))
if aY<0{goto al
}
aZ=aY>>5
am:T=aX+aI-aZ
U=d
an:r= *_i32(a,uint32(l0)+84)
if r!=0{goto ao
}
ap:s= *_i32(a,uint32(l0)+80)
if s!=0{goto aq
}
ar:m.G0=b- -64
return
f:base.Wasm_trap_unreachable()
for{}
g:e=bc
goto h
i:Y=0
be=Fn35558(m,l2,l3,Y,c,Y,e)
a=m.M
bf=m.ExcPending
if bf==0{T=0
U=e
goto an
}
a:return
j:v=l0+22
goto k
l:k=bi
goto m
n:Z=i
goto o
p:w=Z
goto q
r:ac=u
goto s
t:ae=ac
goto u
v:ag=(af-v)>>1
goto w
x:bj= *_i32(a,uint32(l0)+24)
ak=bj
h=0
goto C
y:y=ai
goto z
A:aj=d
goto B
D:al=ak
goto E
F:A=l0+22
goto G
H:n=bm
goto I
J:an=h
goto K
L:B=an
goto M
N:aq=z
goto O
P:as=aq
goto Q
R:au=(at-A)>>1
goto S
T:az=bo
goto U
V:C=o+2
aA=2147483647
bp=m.G0
f=bp-16
m.G0=f
bq= *_i32(a,uint32(c)+8)
aB=int32(*_u16(a,uint32(c)+4))
D=base.I32_extend16_s(aB)
if D<0{goto as
}
p=D>>5
at:if C<p{goto au
}
aC=p
av:aD=0
if aD<=C{goto aw
}
E=aD
ax:if aB&17==0{goto ay
}
az:G= -2
H=l0+22
d: *_i32(a,uint32(f)+12)=H+E<<1
br=Fn35510(m,b,0,f+12,G)
a=m.M
bs= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+8)=bs
m.G0=f+16
I=0
bt= *_i32(a,uint32(b)+8)
aG=int32(*_i16(a,uint32(b)+4))
if aG<I{goto aA
}
aH=aG>>5
aB:bu=Fn35558(m,l2,l3,I,b,I,aH)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn35521(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto W
as:p=bq
goto at
au:aC=C
goto av
aw:E=aC
goto ax
ay:aE=p-E
if aA<aE{goto aC
}
F=aE
aD:if D&2!=0{goto aE
}
aF= *_i32(a,uint32(c)+16)
if aF!=0{G=F
H=aF
goto d
}
goto az
aC:F=aA
goto aD
aE:G=F
H=l0+22
goto d
aA:aH=bt
goto aB
X:aI=bn
goto Y
Z:a8=0
goto ae
aa:V=a2
goto ab
ac:J=aL
W=a2
a3=V
aF:a4=W*W
if J&1!=0{goto aG
}
a5=1
aH:a6=a5*a3
aM=int32(uint32(J)>>1)&32767
if aM!=0{J=aM
W=a4
a3=a6
goto aF
}
a7=a6
goto ad
aG:a5=a4
goto aH
af:aO=bA
goto ag
ah:L=0
bF=m.G0
g=bF-16
m.G0=g
bG= *_i32(a,uint32(c)+8)
aP=int32(*_u16(a,uint32(c)+4))
N=base.I32_extend16_s(aP)
if N<L{goto aI
}
q=N>>5
aJ:if L<q{goto aK
}
O=q
aL:if aP&17==0{goto aM
}
aN:Q= -2
R=l0+22
e: *_i32(a,uint32(g)+12)=R+O<<1
bH=Fn35510(m,b,0,g+12,Q)
a=m.M
bI= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=bI
m.G0=g+16
S=0
bJ= *_i32(a,uint32(b)+8)
aU=int32(*_i16(a,uint32(b)+4))
if aU<S{goto aO
}
aV=aU>>5
aP:bK=Fn35558(m,l2,l3,S,b,S,aV)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn35521(m,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto ai
aI:q=bG
goto aJ
aK:O=L
goto aL
aM:aQ=q-O
if d<aQ{goto aQ
}
aR=aQ
aR:aS=0
if aS<=d{goto aS
}
P=aS
aT:if N&2!=0{goto aU
}
aT= *_i32(a,uint32(c)+16)
if aT!=0{Q=P
R=aT
goto e
}
goto aN
aQ:aR=d
goto aR
aS:P=aR
goto aT
aU:Q=P
R=l0+22
goto e
aO:aV=bJ
goto aP
aj:aX=bO
goto ak
al:aZ=bP
goto am
ao:bQ= *_i32(a,uint32(r)+4)
if U<bQ{goto aV
}
a0=0
aW:bR= *_i32(a,uint32(r))
bS= *_i32(a,uint32(bR)+24)
m.T0[bS].(func(*base.Module,int32,int64,int32,int32,int32,int32))(m,r,l1,l2,l3-a0,l4,l5)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto ap
aV:a0=T
goto aW
aq:bU= *_i32(a,uint32(s)+4)
if U<bU{goto aX
}
a1=0
aY:bV= *_i32(a,uint32(s))
bW= *_i32(a,uint32(bV)+24)
m.T0[bW].(func(*base.Module,int32,int64,int32,int32,int32,int32))(m,s,l1,l2,l3-a1,l4,l5)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto ar
aX:a1=T
goto aY
}
func Fn33259(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,Q,g,R,w,h,e,S,c,q,r,x,y,z,T,i int64
var s,U,t,V,A,B,W,u,X,C,Y,Z,D,aa,ab,E int32
var F,ac,ad,ae,G,k,l,b,H,af,I,J,d,K,ag,L int32
var ah,N,O,P,n,o,p,v,ai,aj,f int32
_,_,_=ad,ag,ah
j=0
s=0
U= *_i32(a,uint32(l4))
if s<U{f=s
goto a
}
if l2==1280{goto j
}
C= *_i32(a,uint32(l0)+476)
if l1<0{c=j
goto d
}
if C<=l1{c=j
goto d
}
Y= *_i32(a,uint32(l0)+488)
S= *_i64(a,uint32(Y+l1<<3))
c=S
d:if 1278<uint32(l2-1){G=s
goto e
}
Z=base.B2i32(l3==1)
if l3==1{goto k
}
q=32
l:if c&q!=0{G=Z
goto e
}
D=l0+472
if l3==1{goto m
}
r=c
n:if l1<0{goto f
}
aa= *_i32(a,uint32(D)+4)
if aa<=l1{goto f
}
ab= *_i32(a,uint32(D)+16)
*_i64(a,uint32(ab+l1<<3))=q|r
f:E=int32(uint32(base.I32_wrap_i64(r))>>8)&1048575
x=base.I64_extend_i32_s(l3)
F=Fn33258(m,l0,l1,E,x|base.I64_extend_i32_u(l2)<<48,l4)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if l3==1{goto o
}
y=0
p:ad=Fn33258(m,l0,F,E,y|x|360287970189639680,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
return F
a:return f
j:t= *_i32(a,uint32(l0)+476)
if l1<0{g=j
goto g
}
if t<=l1{g=j
goto g
}
V= *_i32(a,uint32(l0)+488)
Q= *_i64(a,uint32(V+l1<<3))
g=Q
g:A=base.I32_wrap_i64(g)
if l3<=A&3{goto q
}
if l3==1{goto r
}
if g&32==0{f=l1
goto a
}
s:B=int32(uint32(A)>>8)&1048575
if B<t{goto t
}
w=0
u:h=w
b:u=int32(uint32(base.I32_wrap_i64(h))>>8)&1048575
if t<=u{h=0
goto b
}
X= *_i32(a,uint32(l0)+488)
e= *_i64(a,uint32(X+u<<3))
if e&8!=0{h=e
goto b
}
if uint64(e)<360287970189639680{h=e
goto b
}
if l3<base.I32_wrap_i64(e)&3{h=e
goto b
}
f=u
goto a
q:return l1
r:if g&64!=0{goto s
}
f=l1
goto a
t:W= *_i32(a,uint32(l0)+488)
R= *_i64(a,uint32(W+B<<3))
w=R
goto u
e:k=l1
z=c
l=G
v:b=int32(uint32(base.I32_wrap_i64(z))>>8)&1048575
if b==0{v=k
goto h
}
H=0
if b<C{goto w
}
i=0
x:I=base.I32_wrap_i64(i)&3
if l3<I{n=l
o=H
p=b
goto i
}
if uint32(I)<uint32(l3){v=k
goto h
}
if i&8!=0{n=l
o=H
p=b
goto i
}
J=0
d=base.I32_wrap_i64(int64(uint64(i)>>48))
if uint32(l2)<uint32(d){goto y
}
K=J
z:ag=base.B2i32(l2==d)
if l2==d{goto A
}
L=K
B:ah=base.B2i32(uint32(d)<uint32(l2))
if uint32(d)<uint32(l2){goto C
}
N=L
D:if l2==d{goto E
}
O=l
F:if uint32(d)<uint32(l2){goto G
}
P=k
H:n=O
o=N
p=P
i:if o==0{k=p
z=i
l=n
goto v
}
if o!=3{f=n
goto a
}
v=p
h:ai=Fn33258(m,l0,v,b,base.I64_extend_i32_s(l3)|base.I64_extend_i32_u(l2)<<48,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
f=ai
goto a
k:q=64
goto l
m:r=c& -33
goto n
c:return 0
o:y=c&32
goto p
w:af= *_i32(a,uint32(l0)+488)
T= *_i64(a,uint32(af+b<<3))
i=T
goto x
y:K=3
goto z
A:L=1
goto B
C:N=J
goto D
E:O=b
goto F
G:P=b
goto H
}
func Fn33701(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,C,b,D,E,F,i,j,k,l,e,G,f,H,n int32
var I,o,J,p,K,L,N,O,P,Q,q,R,r,S,s,T int32
var U,V,g,W,d,X,Y,t,Z,h,u,v,aa,w,ab,ac int32
var ad,ae,af,c,ag,ah,ai,aj,x,ak,y,al,am,an,ao,ap int32
var z,aq,ar,as,at,au,av,aw,ax,ay int32
var az int64
_,_,_=ac,am,au
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
b=C-96
m.G0=b
D= *_i32(a,uint32(l2))
if 0<D{goto b
}
*_i32(a,uint32(b)+84)=0
E=int32(*_u8(a,uint32(l1)+4))
switch E{case 0:k=9844351
goto d
case 1:goto g
case 2:goto h
default:}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+96
return
e:e=Fn35658(m,8926265,l,b+84)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+40)=e
f=Fn35660(m,e,25886712,e,b+84)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+40)=f
n= *_i32(a,uint32(b)+84)
if 0<n{goto i
}
L=Fn35240(m,21777,21778,0,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+48)=L
O=Fn35240(m,21777,21778,0,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+44)=O
Q= *_i32(a,uint32(l2))
if 0<Q{goto j
}
U= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(U)+20)=21815
V= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(V)+20)=21815
g=Fn33572(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=Fn34197(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if d!=0{goto k
}
l:aw= *_i32(a,uint32(g))
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32))(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
d:l=k
goto e
g:k=l1+19
goto d
h:F= *_i32(a,uint32(l1)+28)
i= *_i32(a,uint32(F)+4)
if i!=0{goto m
}
j=9844351
n:l=j
goto e
m:j=i
goto n
a:return
i: *_i32(a,uint32(l2))=n
if f!=0{goto o
}
p:o= *_i32(a,uint32(l0)+48)
if o!=0{goto q
}
r:p= *_i32(a,uint32(l0)+44)
if p==0{goto b
}
Fn35245(m,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto b
o:Fn35641(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto p
q:Fn35245(m,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto r
j:q= *_i32(a,uint32(l0)+40)
if q!=0{goto s
}
t:r= *_i32(a,uint32(l0)+48)
if r!=0{goto u
}
v:s= *_i32(a,uint32(l0)+44)
if s==0{goto b
}
Fn35245(m,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
goto b
s:Fn35641(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto t
u:Fn35245(m,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto v
k:Y=2
*_u16(a,uint32(b)+24)=uint16(Y)
*_i32(a,uint32(b)+20)=26254004
t=0
Z=int32(*_u16(a,uint32(d)))
if Z!=0{goto w
}
w=t
x: *_i32(a,uint32(b)+92)=w
*_i32(a,uint32(b)+88)=d
az= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=az
Fn35561(m,b+20,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn33703(m,l0,b+20,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+24)
c=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+20,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l2))
if ah<=0{goto y
}
if c==0{goto z
}
c:ar= *_i32(a,uint32(c))
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32))(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
z:au=Fn35521(m,b+20)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto l
w:h=d+2
u=t
A:v=u+1
aa=int32(*_u16(a,uint32(h)))
if aa!=0{h=h+2
u=v
goto A
}
w=v
goto x
y:ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(ai)+28)
x=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,c,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if x==0{goto c
}
y=x
B:al= *_i32(a,uint32(l2))
if 0<al{goto c
}
am=Fn33704(m,l0,y,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(c))
ap= *_i32(a,uint32(ao)+28)
z=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,c,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if z!=0{y=z
goto B
}
goto c
goto c
}
func Fn34712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ai,b,aj,C,ak,al,am,an,ao,r,ap,D,j,E,aq,s int32
var k,t,F,G,H,e,ar,I,l,as,u,v,J,K,w,L int32
var x,N,O,P,Q,R,f,S,at,au,av,T,aw,y,z,ax int32
var A,c,U,g,B,V,ay,az,aA,h,W,aB,X,Y,aC,n int32
var Z,d,aD,aE,aF,aG,aH,aa,ab,aI,aJ,o,ac,aK,aL,aM int32
var aN,aO,ad,aP,aQ,aR,i,aS,ae,aT,p,aU,aV,aW,aX,aY int32
var aZ,a0,a1,af,ag,a2,q,ah,a3,a4,a5,a6 int32
var a7,a8,a9 int64
_=aN
ai=m.G0
b=ai-16
m.G0=b
aj= *_i32(a,uint32(l0)+724)
C=Fn35250(m,aj,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if C!=0{goto i
}
if l3!=0{h=l3
goto e
}
r=0
ap= *_i32(a,uint32(l1)+8)
D=int32(*_i16(a,uint32(l1)+4))
if D<r{goto j
}
j=D>>5
k:E=int32(*_u16(a,uint32(l1)+4))
if E&1!=0{f=255
goto c
}
aq= *_i32(a,uint32(l1)+8)
s=base.I32_extend16_s(E)
if s<0{goto l
}
k=s>>5
m:if r<k{goto n
}
t=k
o:F=k-t
if j<F{goto p
}
G=F
q:H=0
if H<=j{goto r
}
e=H
s:ar= *_i32(a,uint32(l1)+16)
I=25986094
l=Fn35766(m,25986094)
a=m.M
as=base.B2i32(e<l)
u=base.B2i32(l<e)-as
if e<l{goto t
}
v=l
u:if v<=0{f=u
goto c
}
if s&2!=0{goto v
}
J=ar
w:K=t<<1+J
if K==I{f=u
goto c
}
w=K
L=v+1
x=I
x:N=int32(*_u16(a,uint32(w)))
O=int32(*_u16(a,uint32(x)))
if N==O{goto y
}
f=int32(uint32(N-O)>>15)|1
c: *_i32(a,uint32(b)+8)=25986094
if base.I32_extend8_s(f)==0{goto z
}
T=0
aw= *_i32(a,uint32(l1)+8)
y=int32(*_i16(a,uint32(l1)+4))
if y<T{goto A
}
z=y>>5
B:if uint32(z)<=uint32(T){g=65535
goto d
}
ax= *_i32(a,uint32(l1)+16)
if y&2!=0{goto C
}
A=ax
D:c=int32(*_u16(a,uint32(A+0)))
if c&63488!=55296{g=c
goto d
}
if c&1024==0{goto E
}
g=c
d:B=g
F:V=Fn34278(m,152)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if V==0{goto f
}
az=Fn35403(m,V,B,B)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
h=az
e: *_i32(a,uint32(b)+12)=0
W=Fn34278(m,120)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if W!=0{goto G
}
*_i32(a,uint32(b)+12)=7
H:aa= *_i32(a,uint32(l0)+4)
ab= *_i32(a,uint32(aa)+8)
aI= *_i32(a,uint32(ab))
if 0<aI{goto g
}
aJ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ab))=aJ
o= *_i32(a,uint32(aa)+12)
if o==0{goto g
}
ac=0
*_u16(a,uint32(o)+40)=uint16(ac)
*_u16(a,uint32(o)+8)=uint16(ac)
a8= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(o))=a8
g:aK=Fn35414(m,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn33742(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:m.G0=b+16
return
a:return
i:if l3!=0{goto I
}
J:ao= *_i32(a,uint32(C)+4)
*_i32(a,uint32(l2)+8)=ao
goto b
I:al=Fn35414(m,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn33742(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto J
K: *_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d)+16)=h
*_i32(a,uint32(l2)+8)=d
aN=Fn35527(m,d+24,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ad= *_i32(a,uint32(l0)+4)
aP= *_i32(a,uint32(ad)+116)
aQ= *_i32(a,uint32(ad)+8)
Fn35878(m,aP,d,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i=Fn34278(m,8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ae=Fn34278(m,64)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ae!=0{goto L
}
h:Fn34280(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35414(m,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn33742(m,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
af= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(af)+8)
a2= *_i32(a,uint32(ag))
if 0<a2{goto b
}
*_i32(a,uint32(ag))=7
q= *_i32(a,uint32(af)+12)
if q==0{goto b
}
ah=0
*_u16(a,uint32(q)+40)=uint16(ah)
*_u16(a,uint32(q)+8)=uint16(ah)
a9= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(q))=a9
goto b
G:d=Fn34699(m,W,1,b+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+12)
if aE<=0{goto K
}
aF=Fn34700(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn33742(m,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto H
f:X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X)+8)
aC= *_i32(a,uint32(Y))
if 0<aC{goto b
}
*_i32(a,uint32(Y))=7
n= *_i32(a,uint32(X)+12)
if n==0{goto b
}
Z=0
*_u16(a,uint32(n)+40)=uint16(Z)
*_u16(a,uint32(n)+8)=uint16(Z)
a7= *_i64(a,uint32(l0)+20)
*_i64(a,uint32(n))=a7
goto b
j:j=ap
goto k
l:k=aq
goto m
n:t=r
goto o
p:G=j
goto q
r:e=G
goto s
t:v=e
goto u
v:J=l1+6
goto w
y:P=2
Q=1
R=L-Q
if Q<R{w=w+P
L=R
x=x+P
goto x
}
f=u
goto c
z:S=Fn34278(m,152)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if S==0{goto f
}
au=Fn35403(m,S,0,1114111)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h=au
goto e
A:z=aw
goto B
C:A=l1+6
goto D
E:if 1==z{g=c
goto d
}
U=int32(*_u16(a,uint32(A+2)))
if U&64512!=56320{g=c
goto d
}
B=c<<10+U-56613888
goto F
M: *_i32(a,uint32(i)+4)=d
*_i32(a,uint32(i))=p
a3= *_i32(a,uint32(l0)+724)
a4= *_i32(a,uint32(l0)+4)
a5= *_i32(a,uint32(a4)+8)
Fn35252(m,a3,p,i,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
L:p=Fn35514(m,ae,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if i!=0{goto M
}
aV= *_i32(a,uint32(p))
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32))(m,p)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto h
goto h
}
func Fn35039(m*base.Module,l0 int32,l1 int32){a:=m.M
var bH,bI,bJ,v,bK,b,c,aG,aH,aI,bL,k,bM,r,bN,aJ int32
var bO,bP,O,w,aK,P,aL,aM,aN,aO,aP,aQ,Q,aR,d,aS int32
var l,aT,aU,aV,aW,bQ,s,aX,aY,aZ,bR,a0,a1,bS,bT,bU int32
var bV,a2,bW,bX,bY,x,y,a3,z,R,a4,o,S,T,U,V int32
var bZ,W,X,A,Y,Z,aa,ab,ac,b0,ad,ae,af,B,ag,ah int32
var ai,aj,ak,t,C,j,a5,a6,al,a7,am,b1,an,a8,a9,ba int32
var bb,bc,bd,e,be,f,b2,bf,b3,bg,b4,bh,b5,bi,b6,bj int32
var b7,bk,b8,bl,b9,D,bm,p,bn,E,ao,bo,n,F,ap,aq int32
var ar,ca,as,at,G,au,av,aw,ax,ay,cb,az,aA,aB,H,aC int32
var I,J,K,L,q,u,g,bp,bq,aD,br,aE,cc,aF,bs,bt int32
var bu,bv,bw,bx,h,by,i,cd,bz,ce,bA,cf,bB,cg,bC,ch int32
var bD,ci,bE,cj,bF,ck,N,bG int32
bH=m.G0
bI=m.G4
if bH-bI<65536{goto o
}
bJ=m.G0
v=bJ-16
m.G0=v
bK= *_i32(a,uint32(l1))
if 0<bK{goto a
}
b= *_i32(a,uint32(l0)+4)
c=int32(*_i8(a,uint32(b)+61))
if c==0{goto a
}
if c<0{goto p
}
bU= *_i32(a,uint32(b)+24)
bV= *_i32(a,uint32(bU)+20)
a2= *_i32(a,uint32(bV)+52)
if a2!=0{goto q
}
bX=int32(*_u8(a,uint32(b)+66))
if bX==0{goto g
}
bY=int32(*_u16(a,uint32(b)+112))
if 255<uint32(bY){goto g
}
x=b+66
y=1
a3=l0+16
z= *_i32(a,uint32(l0)+20)
R=l0+24
a4=0
o= *_i32(a,uint32(a3))
if R==a4{goto h
}
S= *_i32(a,uint32(R))
if S==0{goto h
}
if uint32(o)<uint32(z){goto r
}
ah=x
ai=o
aj=y
ak=S
i: *_i32(a,uint32(R))=ak
t=ah
C=ai
j=aj
c: *_i32(a,uint32(a3))=C
if 0<j{goto s
}
a:m.G0=v+16
return
o:base.Wasm_trap_unreachable()
for{}
p:aG= *_i32(a,uint32(b)+20)
*_i32(a,uint32(v)+12)=aG
aH=v+12
aI=aG-c<<1
bL=m.G0
k=bL-16
m.G0=k
bM= *_i32(a,uint32(l1))
if 0<bM{goto d
}
r= *_i32(a,uint32(l0)+16)
bN= *_i32(a,uint32(l0)+4)
aJ=l0+16
bO= *_i32(a,uint32(l0)+20)
Fn35006(m,bN,aJ,bO,aH,aI,0,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto e
}
O= *_i32(a,uint32(l0)+24)
if O==0{goto j
}
w= *_i32(a,uint32(aJ))
if w==r{goto j
}
aK=(w-r)&7
if aK==0{goto t
}
P=O
aL=r
aM=aK
u: *_i32(a,uint32(P))=0
aN=1
aO=aL+aN
aP=P+4
aQ=aM-aN
if aQ!=0{P=aP
aL=aO
aM=aQ
goto u
}
Q=aP
aR=aO
v:if uint32(r-w)<=4294967288{goto w
}
aW=Q
x: *_i32(a,uint32(l0)+24)=aW
j:bQ= *_i32(a,uint32(l1))
if bQ!=15{goto d
}
*_i32(a,uint32(k)+8)=0
s= *_i32(a,uint32(l0)+4)
aX=int32(*_i8(a,uint32(s)+63))
*_i32(a,uint32(k)+12)=s+aX+76
if 31<aX{goto k
}
aY=0
*_u8(a,uint32(s)+63)=uint8(aY)
aZ=s+108
Fn35006(m,s,k+12,aZ,aH,aI,aY,k+8)
a=m.M
bR=m.ExcPending
if bR!=0{goto e
}
a0= *_i32(a,uint32(l0)+4)
a1= *_i32(a,uint32(k)+12)
bS=a1-a0-76
*_u8(a,uint32(a0)+63)=uint8(bS)
if uint32(aZ)<=uint32(a1){goto k
}
bT= *_i32(a,uint32(k)+8)
if bT!=15{goto d
}
k: *_i32(a,uint32(l1))=5
d:m.G0=k+16
goto a
e:return
t:Q=O
aR=r
goto v
w:d=Q
aS=aR
y:l=0
*_i32(a,uint32(d))=l
*_i32(a,uint32(d+28))=l
*_i32(a,uint32(d+24))=l
*_i32(a,uint32(d+20))=l
*_i32(a,uint32(d+16))=l
*_i32(a,uint32(d+12))=l
aT=8
*_i32(a,uint32(d+aT))=l
*_i32(a,uint32(d+4))=l
aU=d+32
aV=aS+aT
if aV!=w{d=aU
aS=aV
goto y
}
aW=aU
goto x
q:m.T0[a2].(func(*base.Module,int32,int32,int32))(m,l0,0,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto e
}
goto a
g:p= *_i32(a,uint32(b)+20)
bn=l0+16
E= *_i32(a,uint32(l0)+20)
ao=l0+24
bo=0
n= *_i32(a,uint32(bn))
if ao==bo{goto l
}
F= *_i32(a,uint32(ao))
if F==0{goto l
}
if c<=0{goto z
}
if uint32(n)<uint32(E){goto A
}
I=p
J=n
K=c
L=F
f: *_i32(a,uint32(ao))=L
q=I
u=J
g=K
b: *_i32(a,uint32(bn))=u
if 0<g{goto B
}
C:goto a
r:Z=x
aa=y
ab=o
ac=S
D:b0=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(ab))=uint8(b0)
*_i32(a,uint32(ac))=a4
ad=1
ae=aa-ad
af=ac+4
B=ab+ad
ag=Z+ad
if uint32(aa)<2{ah=ag
ai=B
aj=ae
ak=af
goto i
}
if uint32(B)<uint32(z){Z=ag
aa=ae
ab=B
ac=af
goto D
}
ah=ag
ai=B
aj=ae
ak=af
goto i
h:if uint32(z)<=uint32(o){goto E
}
T=x
U=y
V=o
F:bZ=int32(*_u8(a,uint32(T)))
*_u8(a,uint32(V))=uint8(bZ)
W=1
X=U-W
A=V+W
Y=T+W
if uint32(U)<2{t=Y
C=A
j=X
goto c
}
if uint32(A)<uint32(z){T=Y
U=X
V=A
goto F
}
t=Y
C=A
j=X
goto c
E:t=x
C=o
j=y
goto c
s:if b==0{goto m
}
*_u8(a,uint32(b)+63)=uint8(j)
a5=b+76
a6=j&7
if a6==0{goto G
}
al=t
a7=a6
am=a5
H:b1=int32(*_u8(a,uint32(al)))
*_u8(a,uint32(am))=uint8(b1)
an=1
a8=am+an
a9=al+an
ba=a7-an
if ba!=0{al=a9
a7=ba
am=a8
goto H
}
bb=a9
bc=a8
bd=j& -8
I:if uint32(j)<8{goto m
}
e=bb
be=bd+8
f=bc
J:b2=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(f))=uint8(b2)
bf=1
b3=int32(*_u8(a,uint32(e+bf)))
*_u8(a,uint32(f+bf))=uint8(b3)
bg=2
b4=int32(*_u8(a,uint32(e+bg)))
*_u8(a,uint32(f+bg))=uint8(b4)
bh=3
b5=int32(*_u8(a,uint32(e+bh)))
*_u8(a,uint32(f+bh))=uint8(b5)
bi=4
b6=int32(*_u8(a,uint32(e+bi)))
*_u8(a,uint32(f+bi))=uint8(b6)
bj=5
b7=int32(*_u8(a,uint32(e+bj)))
*_u8(a,uint32(f+bj))=uint8(b7)
bk=6
b8=int32(*_u8(a,uint32(e+bk)))
*_u8(a,uint32(f+bk))=uint8(b8)
bl=7
b9=int32(*_u8(a,uint32(e+bl)))
*_u8(a,uint32(f+bl))=uint8(b9)
D=8
bm=be-D
if D<bm{e=e+D
be=bm
f=f+D
goto J
}
m: *_i32(a,uint32(l1))=15
goto a
G:bb=t
bc=a5
bd=j
goto I
A:av=p
aw=c
ax=n
ay=F
K:cb=int32(*_u8(a,uint32(av)))
*_u8(a,uint32(ax))=uint8(cb)
*_i32(a,uint32(ay))=bo
az=1
aA=aw-az
aB=ay+4
H=ax+az
aC=av+az
if uint32(aw)<2{I=aC
J=H
K=aA
L=aB
goto f
}
if uint32(H)<uint32(E){av=aC
aw=aA
ax=H
ay=aB
goto K
}
I=aC
J=H
K=aA
L=aB
goto f
l:if c<=0{goto L
}
if uint32(E)<=uint32(n){goto M
}
ap=p
aq=c
ar=n
N:ca=int32(*_u8(a,uint32(ap)))
*_u8(a,uint32(ar))=uint8(ca)
as=1
at=aq-as
G=ar+as
au=ap+as
if uint32(aq)<2{q=au
u=G
g=at
goto b
}
if uint32(G)<uint32(E){ap=au
aq=at
ar=G
goto N
}
q=au
u=G
g=at
goto b
z:I=p
J=n
K=c
L=F
goto f
L:q=p
u=n
g=c
goto b
M:q=p
u=n
g=c
goto b
B:if b==0{goto n
}
*_u8(a,uint32(b)+63)=uint8(g)
bp=b+76
bq=g&7
if bq==0{goto O
}
aD=q
br=bq
aE=bp
P:cc=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(aE))=uint8(cc)
aF=1
bs=aE+aF
bt=aD+aF
bu=br-aF
if bu!=0{aD=bt
br=bu
aE=bs
goto P
}
bv=bt
bw=bs
bx=g& -8
Q:if uint32(g)<8{goto n
}
h=bv
by=bx+8
i=bw
R:cd=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i))=uint8(cd)
bz=1
ce=int32(*_u8(a,uint32(h+bz)))
*_u8(a,uint32(i+bz))=uint8(ce)
bA=2
cf=int32(*_u8(a,uint32(h+bA)))
*_u8(a,uint32(i+bA))=uint8(cf)
bB=3
cg=int32(*_u8(a,uint32(h+bB)))
*_u8(a,uint32(i+bB))=uint8(cg)
bC=4
ch=int32(*_u8(a,uint32(h+bC)))
*_u8(a,uint32(i+bC))=uint8(ch)
bD=5
ci=int32(*_u8(a,uint32(h+bD)))
*_u8(a,uint32(i+bD))=uint8(ci)
bE=6
cj=int32(*_u8(a,uint32(h+bE)))
*_u8(a,uint32(i+bE))=uint8(cj)
bF=7
ck=int32(*_u8(a,uint32(h+bF)))
*_u8(a,uint32(i+bF))=uint8(ck)
N=8
bG=by-N
if N<bG{h=h+N
by=bG
i=i+N
goto R
}
n: *_i32(a,uint32(l1))=15
goto C
O:bv=q
bw=bp
bx=g
goto Q
}
func Fn35928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,f,C,D,E,F,o,G,p,H,b,c,I,q,J,j int32
var g,K,L,r,h,s,d,N,t,u,v,k,O,w,l,P int32
var Q,R,x,y,S,T,U,V,W,X,e,Y,i,Z,z,aa int32
var A,ab,n,ac,ad,ae,af int32
B=m.G0
f=B-16
m.G0=f
C=int32(*(*uint8)(unsafe.Add(a,_consts[183])))
if C&1!=0{goto j
}
k:if l0!=0{goto l
}
Fn37790(m,9260851,9132870,214,8451442)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn36001(m,1,9724842,0)
a=m.M
D=m.ExcPending
if D==0{goto k
}
a:return 0
m:Fn37790(m,9260558,9132870,217,8451442)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:Fn37790(m,9260634,9132870,216,8451442)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:Fn37790(m,9560263,9132870,215,8451442)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:E= *_i32(a,uint32(l0))
F=int32(*_u16(a,uint32(E)+48))
if F!=2{goto o
}
if l1==0{goto n
}
if l4==0{goto m
}
o=Fn35922(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if o!=0{n=o
goto d
}
p=0
H=m.G0
b=H-32
m.G0=b
c=Fn35964(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if c==0{i=p
goto e
}
q= *_i32(a,uint32(l0))
J= *_i32(a,uint32(q)+8)
j=J+1
*_i32(a,uint32(q)+8)=j
*_i32(a,uint32(f+12))=j
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+20)=104
*_i32(a,uint32(b)+16)=j
g= -3
K=Fn36067(m,c,8390838,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{e=g
goto b
}
if l2==0{goto f
}
r= *_i32(a,uint32(l2))
if r==0{goto f
}
h=r
s=0
p:d= *_i32(a,uint32(h)+8)
N=int32(*_u8(a,uint32(h)))
if N&128!=0{goto q
}
if d==0{goto c
}
l=8390529
g:P= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=P
Q=Fn36067(m,c,l,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{e=g
goto b
}
x=s+1
y= *_i32(a,uint32(l2+x<<2))
if y!=0{h=y
s=x
goto p
}
f:S=Fn36067(m,c,8390471,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{e=g
goto b
}
U=Fn35917(m,l0,l3,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto h
}
W=Fn36067(m,c,8390571,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{e=g
goto b
}
i=c
e:m.G0=b+32
if i!=0{goto r
}
i:ab= *_i32(a,uint32(l0)+4)
n=ab
d:m.G0=f+16
return n
h:Fn36070(m,c,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
i=p
goto e
b: *_i32(a,uint32(l0)+4)=e
goto h
s:e= -9
goto b
c:goto s
q:if d==0{goto c
}
t=8390537
u= *_i32(a,uint32(d))
if u==0{l=t
goto g
}
v=u
k=d+4
t:O= *_i32(a,uint32(v)+4)
if O==0{goto c
}
w= *_i32(a,uint32(k))
if w!=0{v=w
k=k+4
goto t
}
l=t
goto g
r:Z= *_i32(a,uint32(f)+12)
z=Fn35965(m,l0,i,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l4))=z
A=0
if A<=z{n=A
goto d
}
goto i
goto i
}
func Fn36731(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,b,z,A,r,i,B,C,D,E,e,F,j,s,G,H int32
var I,J,k,K,L,d,l,N,O,P,Q,R,S,T,U,V int32
var t,u,n,o,W,X,v,Y,p,q,f,g,Z,aa,ab,ac int32
var ad,c,ae,af,ag,w,ah,ai,x,aj,ak,al,h int32
_,_,_,_,_=P,U,W,X,ak
y=m.G0
b=y-1424
m.G0=b
z=int32(*_u8(a,uint32(l0)+638))
if z!=0{goto k
}
A=0
*_u8(a,uint32(b)+141)=uint8(A)
r=b+140
i=int32(*_u8(a,uint32(l0)+637))
B=int32(*_u8(a,uint32(l0)+636))
if(i|B)&1!=0{goto f
}
C=Fn36732(m,b+12,r)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<=C{goto f
}
h= -1
d:m.G0=b+1424
return h
k:h=l2
goto d
f:E= *_i32(a,uint32(l0)+332)
e=Fn14035(m,E,l1,l2,i<<14)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if 0<=e{f=0
g=e
goto c
}
j= *(*int32)(unsafe.Add(a,_consts[36]))
if i==0{d=j
l=e
goto e
}
if j!=28{d=j
l=e
goto e
}
s=0
*_u8(a,uint32(l0)+637)=uint8(s)
*_u8(a,uint32(b)+141)=uint8(s)
G=int32(*_u8(a,uint32(l0)+636))
if G!=0{goto g
}
H=Fn36732(m,b+12,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=H{goto g
}
h= -1
goto d
a:return 0
c:Z=int32(*_u8(a,uint32(l0)+636))
if Z!=0{goto h
}
aa=int32(*_u8(a,uint32(l0)+637))
if aa!=0{goto h
}
ab=int32(*_u8(a,uint32(b)+140))
ac=int32(*_u8(a,uint32(b)+141))
ad=m.G0
c=ad-272
m.G0=c
ae= *(*int32)(unsafe.Add(a,_consts[36]))
if ab!=0{goto b
}
if ac==0{goto b
}
af=Fn14129(m,c+140)
a=m.M
if af!=0{goto b
}
ag=int32(*_u8(a,uint32(c+141)))
if int32(uint32(ag)>>4)&1==0{goto b
}
base.MemoryFill(m,c+12,int32(0),int32(128))
w=c+13
ah=int32(*_u8(a,uint32(w)))
ai=ah|16
*_u8(a,uint32(w))=uint8(ai)
x=Fn14130(m,c+12,-1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if x<0{goto b
}
*_i32(a,uint32(c+268))=x
b:ak=Fn14128(m,2,b+12,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[36]))=ae
m.G0=c+272
h: *(*int32)(unsafe.Add(a,_consts[36]))=f
h=g
goto d
e:switch d-6{case 0,21:f=d
g=l
goto c
case 1,2,3,4,5,6,7,8,10,11,12,13,14,15,16,17,18,19,20:goto i
case 9:goto l
default:}
if d!=64{goto i
}
N=1
*_u8(a,uint32(b)+141)=uint8(N)
l:O=1
*_u8(a,uint32(l0)+638)=uint8(O)
P=Fn36868(m,b+400,1024,9444252,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
m:t=b+400
u=9843598
n=1024
o=Fn36803(m,t,n)
a=m.M
if o==n{goto n
}
X=Fn37996(m,t+o,u,n-o)
a=m.M
o:v=b+400
Y=Fn37997(m,v)
a=m.M
p=Y+1
q=Fn38022(m,p)
a=m.M
if q==0{goto j
}
if p==0{goto j
}
base.MemoryCopy(m,q,v,p)
j: *_i32(a,uint32(l0)+640)=q
f=d
g=l2
goto c
g:J= *_i32(a,uint32(l0)+332)
k=Fn14035(m,J,l1,l2,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<=k{f=28
g=k
goto c
}
L= *(*int32)(unsafe.Add(a,_consts[36]))
d=L
l=k
goto e
i:R=1
*_u8(a,uint32(l0)+638)=uint8(R)
S=Fn36871(m,d,b+144,256)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b))=S
U=Fn36868(m,b+400,1024,8623860,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto m
n:W=Fn37997(m,u)
a=m.M
goto o
goto b
}
func Fn36895(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,i,j,c,f,d,s,g,e,k,h,t,u,l int32
var v,w,n,x,o,p,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int64
q=m.G0
b=q-176
m.G0=b
r= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=r
i=4
P= *_i64(a,uint32(l1+i))
*_i64(a,uint32(b)+4)=P
j= *_i32(a,uint32(l1+12))
*_i32(a,uint32(b)+12)=j
c=b
f=j
d=i
for{if d&3!=0{n=f
}else{s=int32(*_u8(a,uint32(int32(uint32(d)>>2))+uint32(_consts[184])))
g=24
e=base.I32_rotl(f,g)
k=8
h=255
t=int32(*_u8(a,uint32(int32(uint32(e)>>(uint(k)%32))&h)+uint32(_consts[185])))
u=int32(*_u8(a,uint32(e&h)+uint32(_consts[185])))
l=16
v=int32(*_u8(a,uint32(int32(uint32(e)>>(uint(l)%32))&h)+uint32(_consts[185])))
w=int32(*_u8(a,uint32(int32(uint32(e)>>(uint(g)%32)))+uint32(_consts[185])))
n=s^(t<<(uint(k)%32)|u|v<<(uint(l)%32)|w<<(uint(g)%32))
}
x= *_i32(a,uint32(c))
o=n^x
*_i32(a,uint32(c+16))=o
p=d+1
if p!=44{c=c+4
f=o
d=p
continue
}
break
break
}
y= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=y
Q= *_i64(a,uint32(b)+4)
*_i64(a,uint32(l0+4))=Q
R= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l0+12))=R
S= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0+20))=S
T= *_i64(a,uint32(b)+28)
*_i64(a,uint32(l0+28))=T
U= *_i64(a,uint32(b)+36)
*_i64(a,uint32(l0+36))=U
V= *_i64(a,uint32(b)+44)
*_i64(a,uint32(l0+44))=V
W= *_i64(a,uint32(b)+52)
*_i64(a,uint32(l0+52))=W
z= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0+60))=z
A= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l0- -64))=A
X= *_i64(a,uint32(b)+68)
*_i64(a,uint32(l0+68))=X
Y= *_i64(a,uint32(b)+76)
*_i64(a,uint32(l0+76))=Y
Z= *_i64(a,uint32(b)+84)
*_i64(a,uint32(l0+84))=Z
aa= *_i64(a,uint32(b)+92)
*_i64(a,uint32(l0+92))=aa
ab= *_i64(a,uint32(b)+100)
*_i64(a,uint32(l0+100))=ab
ac= *_i64(a,uint32(b)+108)
*_i64(a,uint32(l0+108))=ac
ad= *_i64(a,uint32(b)+116)
*_i64(a,uint32(l0+116))=ad
B= *_i32(a,uint32(b)+124)
*_i32(a,uint32(l0+124))=B
C= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l0+128))=C
D= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0+132))=D
E= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0+136))=E
F= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0+140))=F
G= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0+144))=G
H= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l0+148))=H
I= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0+152))=I
J= *_i32(a,uint32(b)+156)
*_i32(a,uint32(l0+156))=J
K= *_i32(a,uint32(b)+160)
*_i32(a,uint32(l0+160))=K
L= *_i32(a,uint32(b)+164)
*_i32(a,uint32(l0+164))=L
N= *_i32(a,uint32(b)+168)
*_i32(a,uint32(l0+168))=N
O= *_i32(a,uint32(b)+172)
*_i32(a,uint32(l0+172))=O
m.G0=b+176
return
}
func Fn37045(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var c,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,aT,t,ae int64
var cp,b,af,ag,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var u,ah,ai,v,aj,ak,a6,w,a7,a8,a9,ba,x,bb,bc,bd int32
var be,d,y,e,al,f,bf,z,am,bg,g,an,A,B,C,ao int32
var D,ap,bh,aq,bi,ar,E,F,as,bj,bk,at,G,H,au,bl int32
var av,I,J,aw,bm,bn,p,bo,ax,bp,cq,bq,cr,cs,ay,ct int32
var cu,cv,br,cw,bs,cx,l,bt,cy,bu,cz,bv,cA,bw,cB,bx int32
var cC,by,cD,cE,bz,bA,bB,az,aA,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,K,aB,aC,L,aD,aE,bP,N,bQ,bR int32
var bS,bT,O,bU,bV,bW,bX,h,P,i,aF,j,bY,Q,aG,bZ int32
var k,aH,R,S,T,aI,U,aJ,b0,aK,b1,aL,V,W,aM,b2 int32
var b3,aN,X,Y,aO,b4,aP,Z,aa,aQ,b5,b6,b7,q,b8,b9 int32
var cF,ca,cG,cH,aR,cI,cJ,cK,aS,ab,cL,cM,cN,cO,r,n int32
var cP,ac,cQ,cR,cS,cb,cT,s,o,cU,ad,cV,cW,cX,cc int32
c=l4
cp=m.G0
b=cp-112
m.G0=b
if l2!=0{goto b
}
c:m.G0=b+112
return 0
b:cd= *_i64(a,uint32(l5)+24)
*_i64(a,uint32(b)+24)=cd
ce= *_i64(a,uint32(l5)+16)
*_i64(a,uint32(b)+16)=ce
cf= *_i64(a,uint32(l5)+8)
*_i64(a,uint32(b)+8)=cf
cg= *_i64(a,uint32(l5))
*_i64(a,uint32(b))=cg
ch= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+96)=ch
*_u8(a,uint32(b)+104)=uint8(c)
ci=int64(uint64(c)>>56)
*_u8(a,uint32(b)+111)=uint8(ci)
cj=int64(uint64(c)>>48)
*_u8(a,uint32(b)+110)=uint8(cj)
ck=int64(uint64(c)>>40)
*_u8(a,uint32(b)+109)=uint8(ck)
cl=int64(uint64(c)>>32)
*_u8(a,uint32(b)+108)=uint8(cl)
cm=int64(uint64(c)>>24)
*_u8(a,uint32(b)+107)=uint8(cm)
cn=int64(uint64(c)>>16)
*_u8(a,uint32(b)+106)=uint8(cn)
co=int64(uint64(c)>>8)
*_u8(a,uint32(b)+105)=uint8(co)
if 64<=uint64(l2){goto d
}
az=l0
aA=l1
ae=l2
e:bC=0
bD= *_i32(a,uint32(b))
bE= *_i32(a,uint32(b+4))
bF= *_i32(a,uint32(b+8))
bG= *_i32(a,uint32(b+12))
bH= *_i32(a,uint32(b+96))
bI= *_i32(a,uint32(b+100))
bJ= *_i32(a,uint32(b+104))
bK= *_i32(a,uint32(b+108))
bL= *_i32(a,uint32(b+16))
bM= *_i32(a,uint32(b+28))
bN= *_i32(a,uint32(b+24))
bO= *_i32(a,uint32(b+20))
K=2036477234
aB=bO
aC=bL
L=1634760805
aD=bD
aE=bH
bP=bI
N=1797285236
bQ=bE
bR=bF
bS=bG
bT=bJ
O=857760878
bU=bN
bV=bK
bW=bM
bX=bC
f:h=7
P=base.I32_rotl(aB+L,h)^bS
i=9
aF=base.I32_rotl(P+L,i)^bT
j=13
bY=base.I32_rotl(aF+P,j)^aB
Q=bR^base.I32_rotl(aC+N,h)
aG=base.I32_rotl(Q+N,i)^bP
bZ=base.I32_rotl(aG+Q,j)^aC
k=18
aH=base.I32_rotl(bZ+aG,k)^N
R=base.I32_rotl(K+aE,h)^bW
S=bY^base.I32_rotl(aH+R,h)
T=base.I32_rotl(aD+O,h)^bV
aI=base.I32_rotl(T+O,i)^bU
U=base.I32_rotl(S+aH,i)^aI
aJ=base.I32_rotl(U+S,j)^R
b0=base.I32_rotl(aJ+U,k)^aH
aK=base.I32_rotl(K+R,i)^bQ
b1=base.I32_rotl(R+aK,j)^aE
aL=base.I32_rotl(b1+aK,k)^K
V=base.I32_rotl(aL+T,h)^bZ
W=base.I32_rotl(V+aL,i)^aF
aM=base.I32_rotl(W+V,j)^T
b2=base.I32_rotl(aM+W,k)^aL
b3=base.I32_rotl(T+aI,j)^aD
aN=base.I32_rotl(aI+b3,k)^O
X=base.I32_rotl(aN+P,h)^b1
Y=aG^base.I32_rotl(X+aN,i)
aO=base.I32_rotl(Y+X,j)^P
b4=base.I32_rotl(aO+Y,k)^aN
aP=base.I32_rotl(aF+bY,k)^L
Z=base.I32_rotl(aP+Q,h)^b3
aa=base.I32_rotl(Z+aP,i)^aK
aQ=base.I32_rotl(aa+Z,j)^Q
b5=base.I32_rotl(aQ+aa,k)^aP
b6=bX+2
if uint32(b6)<20{K=b2
aB=S
aC=V
L=b5
aD=Z
aE=X
bP=Y
N=b0
bQ=aa
bR=aQ
bS=aO
bT=W
O=b4
bU=U
bV=aM
bW=aJ
bX=b6
goto f
}
*_i32(a,uint32(b+92))=b0+1797285236
*_i32(a,uint32(b+88))=aJ+bM
*_i32(a,uint32(b+84))=U+bN
*_i32(a,uint32(b+80))=S+bO
*_i32(a,uint32(b+76))=V+bL
*_i32(a,uint32(b+72))=b2+2036477234
*_i32(a,uint32(b+68))=aM+bK
*_i32(a,uint32(b+64))=W+bJ
*_i32(a,uint32(b+60))=Y+bI
*_i32(a,uint32(b+56))=X+bH
*_i32(a,uint32(b+52))=b4+857760878
*_i32(a,uint32(b+48))=aO+bG
*_i32(a,uint32(b+44))=aQ+bF
*_i32(a,uint32(b+40))=aa+bE
*_i32(a,uint32(b+36))=Z+bD
*_i32(a,uint32(b+32))=b5+1634760805
if ae!=1{goto g
}
ab=bC
h:cL=int32(*_u8(a,uint32(b+32+ab)))
cM=int32(*_u8(a,uint32(aA+ab)))
cN=cL^cM
*_u8(a,uint32(az+ab))=uint8(cN)
a:cO=m.G0
r=cO-16
*_i32(a,uint32(r)+12)=b+32
n=0
i:cP= *_i32(a,uint32(r)+12)
ac=0
*_u8(a,uint32(cP+n))=uint8(ac)
cQ= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cQ+n+1))=uint8(ac)
cR= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cR+n+2))=uint8(ac)
cS= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cS+n+3))=uint8(ac)
cb=n+4
if 64!=cb{n=cb
goto i
}
cT=m.G0
s=cT-16
*_i32(a,uint32(s)+12)=b
o=0
j:cU= *_i32(a,uint32(s)+12)
ad=0
*_u8(a,uint32(cU+o))=uint8(ad)
cV= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cV+o+1))=uint8(ad)
cW= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cW+o+2))=uint8(ad)
cX= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cX+o+3))=uint8(ad)
cc=o+4
if 32!=cc{o=cc
goto j
}
goto c
d:af=l0
ag=l1
aT=l2
k:aU= *_i32(a,uint32(b))
aV= *_i32(a,uint32(b+4))
aW= *_i32(a,uint32(b+8))
aX= *_i32(a,uint32(b+12))
aY= *_i32(a,uint32(b+96))
aZ= *_i32(a,uint32(b+100))
a0= *_i32(a,uint32(b+104))
a1= *_i32(a,uint32(b+108))
a2= *_i32(a,uint32(b+16))
a3= *_i32(a,uint32(b+28))
a4= *_i32(a,uint32(b+24))
a5= *_i32(a,uint32(b+20))
u=2036477234
ah=a5
ai=a2
v=1634760805
aj=aU
ak=aY
a6=aZ
w=1797285236
a7=aV
a8=aW
a9=aX
ba=a0
x=857760878
bb=a4
bc=a1
bd=a3
be=0
l:d=7
y=base.I32_rotl(ah+v,d)^a9
e=9
al=base.I32_rotl(y+v,e)^ba
f=13
bf=base.I32_rotl(al+y,f)^ah
z=a8^base.I32_rotl(ai+w,d)
am=base.I32_rotl(z+w,e)^a6
bg=base.I32_rotl(am+z,f)^ai
g=18
an=base.I32_rotl(bg+am,g)^w
A=base.I32_rotl(u+ak,d)^bd
B=bf^base.I32_rotl(an+A,d)
C=base.I32_rotl(aj+x,d)^bc
ao=base.I32_rotl(C+x,e)^bb
D=base.I32_rotl(B+an,e)^ao
ap=base.I32_rotl(D+B,f)^A
bh=base.I32_rotl(ap+D,g)^an
aq=base.I32_rotl(u+A,e)^a7
bi=base.I32_rotl(A+aq,f)^ak
ar=base.I32_rotl(bi+aq,g)^u
E=base.I32_rotl(ar+C,d)^bg
F=base.I32_rotl(E+ar,e)^al
as=base.I32_rotl(F+E,f)^C
bj=base.I32_rotl(as+F,g)^ar
bk=base.I32_rotl(C+ao,f)^aj
at=base.I32_rotl(ao+bk,g)^x
G=base.I32_rotl(at+y,d)^bi
H=am^base.I32_rotl(G+at,e)
au=base.I32_rotl(H+G,f)^y
bl=base.I32_rotl(au+H,g)^at
av=base.I32_rotl(al+bf,g)^v
I=base.I32_rotl(av+z,d)^bk
J=base.I32_rotl(I+av,e)^aq
aw=base.I32_rotl(J+I,f)^z
bm=base.I32_rotl(aw+J,g)^av
bn=be+2
if uint32(bn)<20{u=bj
ah=B
ai=E
v=bm
aj=I
ak=G
a6=H
w=bh
a7=J
a8=aw
a9=au
ba=F
x=bl
bb=D
bc=as
bd=ap
be=bn
goto l
}
*_i32(a,uint32(b+92))=bh+1797285236
*_i32(a,uint32(b+88))=ap+a3
*_i32(a,uint32(b+84))=D+a4
*_i32(a,uint32(b+80))=B+a5
*_i32(a,uint32(b+76))=E+a2
*_i32(a,uint32(b+72))=bj+2036477234
*_i32(a,uint32(b+68))=as+a1
*_i32(a,uint32(b+64))=F+a0
*_i32(a,uint32(b+60))=H+aZ
*_i32(a,uint32(b+56))=G+aY
*_i32(a,uint32(b+52))=bl+857760878
*_i32(a,uint32(b+48))=au+aX
*_i32(a,uint32(b+44))=aw+aW
*_i32(a,uint32(b+40))=J+aV
*_i32(a,uint32(b+36))=I+aU
*_i32(a,uint32(b+32))=bm+1634760805
p= -64
m:bo=af+p
ax= -64
bp=b+32+p
cq=int32(*_u8(a,uint32(bp-ax)))
bq=ag+p
cr=int32(*_u8(a,uint32(bq-ax)))
cs=cq^cr
*_u8(a,uint32(bo-ax))=uint8(cs)
ay=65
ct=int32(*_u8(a,uint32(bp+ay)))
cu=int32(*_u8(a,uint32(bq+ay)))
cv=ct^cu
*_u8(a,uint32(bo+ay))=uint8(cv)
br=p+2
if br!=0{p=br
goto m
}
cw=int32(*_u8(a,uint32(b)+104))
bs=cw+1
*_u8(a,uint32(b)+104)=uint8(bs)
cx=int32(*_u8(a,uint32(b)+105))
l=8
bt=cx+int32(uint32(bs)>>(uint(l)%32))
*_u8(a,uint32(b)+105)=uint8(bt)
cy=int32(*_u8(a,uint32(b)+106))
bu=cy+int32(uint32(bt)>>(uint(l)%32))
*_u8(a,uint32(b)+106)=uint8(bu)
cz=int32(*_u8(a,uint32(b)+107))
bv=cz+int32(uint32(bu)>>(uint(l)%32))
*_u8(a,uint32(b)+107)=uint8(bv)
cA=int32(*_u8(a,uint32(b)+108))
bw=cA+int32(uint32(bv)>>(uint(l)%32))
*_u8(a,uint32(b)+108)=uint8(bw)
cB=int32(*_u8(a,uint32(b)+109))
bx=cB+int32(uint32(bw)>>(uint(l)%32))
*_u8(a,uint32(b)+109)=uint8(bx)
cC=int32(*_u8(a,uint32(b)+110))
by=cC+int32(uint32(bx)>>(uint(l)%32))
*_u8(a,uint32(b)+110)=uint8(by)
cD=int32(*_u8(a,uint32(b)+111))
cE=cD+int32(uint32(by)>>(uint(l)%32))
*_u8(a,uint32(b)+111)=uint8(cE)
bz= -64
bA=ag-bz
bB=af-bz
t=aT+ -64
if 63<uint64(t){af=bB
ag=bA
aT=t
goto k
}
if t==0{goto a
}
az=bB
aA=bA
ae=t
goto e
g:b7=base.I32_wrap_i64(ae)
q=0
n:b8=az+q
b9=b+32+q
cF=int32(*_u8(a,uint32(b9)))
ca=aA+q
cG=int32(*_u8(a,uint32(ca)))
cH=cF^cG
*_u8(a,uint32(b8))=uint8(cH)
aR=1
cI=int32(*_u8(a,uint32(b9+aR)))
cJ=int32(*_u8(a,uint32(ca+aR)))
cK=cI^cJ
*_u8(a,uint32(b8+aR))=uint8(cK)
aS=q+2
if b7&62!=aS{q=aS
goto n
}
if b7&1==0{goto a
}
ab=aS
goto h
}
func Fn37330(m*base.Module,l0 int32)int32{a:=m.M
var g,aA,c,i,P,Q,aB,ae,aC,aD,af,ag,aE,e,b,aF int32
var h,y,R,aG,S,z,A,T,ah,aH,ai,j,U,aj,B,ak int32
var V,al,W,aI,C,aJ,aK,k,aL,D,aM,aN,l,am,aO,aP int32
var n,aQ,aR,o,aS,an,aT,aU,aV,E,aW,aX,X,aY,d,aZ int32
var ao,F,a0,a1,a2,p,a3,a4,a5,q,a6,a7,r,a8,ap,a9 int32
var ba,bb,s,bc,bd,be,G,bf,Y,Z,H,bg,bh,bi,I,bj int32
var bk,aa,bl,aq,ab,J,ar,ac,bm,bn,as,bo,K,L,bp,at int32
var au,ad,N,av,t,bq,br,u,bs,bt,bu,v,aw,bv,bw,w int32
var bx,by,bz,x,bA,bB,bC,O,bD,bE,bF,f int32
var ax,ay,az float64
g=0
aA=m.G0
c=aA-128
m.G0=c
i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+12)=c+16
P=i&15
if 11<uint32(P-1){f=g
goto a
}
Q= *_i32(a,uint32(l0)+4)
if Q&3!=0{goto c
}
aB=base.I32_rem_s(Q,int32(25))
if Q&12!=0{goto i
}
ae=1
j:if ae==0{goto c
}
aC= *_i32(a,uint32(P<<2)+uint32(_consts[186]))
if int32(uint32(i)>>4)&31<=aC{goto d
}
f=g
a:m.G0=c+128
return f
d:af=12288
if i&af==af{f=g
goto a
}
ag=983040
if i&ag==ag{f=g
goto a
}
ax= *_f64(a,uint32(l0)+16)
if base.F64_ge(ax,float64(0))==0{f=g
goto a
}
if base.F64_lt(ax,float64(60))==0{f=g
goto a
}
aE=int32(*_u16(a,uint32(l0)+24))
if 2878<uint32(base.I32_extend16_s(aE<<3)>>4+1439){f=g
goto a
}
e=c+12
b=c+115
aF=m.G0
h=aF-112
y= *_i32(a,uint32(l0)+4)
if 0<y{goto e
}
R= *_i32(a,uint32(e))
if uint32(b)<=uint32(R){goto e
}
*_i32(a,uint32(e))=R+1
aG=45
*_u8(a,uint32(R))=uint8(aG)
e:if y<=0{goto k
}
S=y
l:if S<=0{goto m
}
z=S
A=0
n:T=10
ah=base.I32_div_u_s(z,T)
aH=z-ah*T|48
*_u8(a,uint32(A+h))=uint8(aH)
ai=A+1
if uint32(z)<uint32(T){goto o
}
if uint32(A)<98{z=ah
A=ai
goto n
}
o:j=h+ai
p:if 3<j-h{goto q
}
U=h|4
aj=U-j
if aj==0{B=U
goto f
}
base.MemoryFill(m,j,int32(48),aj)
B=U
f:if uint32(B)<=uint32(h){goto g
}
ak=B
r:V= *_i32(a,uint32(e))
if uint32(b)<=uint32(V){goto g
}
al=1
W=ak-al
aI=int32(*_u8(a,uint32(W)))
*_i32(a,uint32(e))=V+al
*_u8(a,uint32(V))=uint8(aI)
if uint32(h)<uint32(W){ak=W
goto r
}
g:C= *_i32(a,uint32(e))
if uint32(C)<uint32(b){goto s
}
k=C
t:aL= *_i32(a,uint32(l0)+8)
D=aL&15
if uint32(k)<uint32(b){goto u
}
l=k
v:if uint32(l)<uint32(b){goto w
}
n=l
x:if uint32(n)<uint32(b){goto y
}
o=n
z:aS= *_i32(a,uint32(l0)+8)
an=int32(uint32(aS)>>4)&31
if uint32(o)<uint32(b){goto A
}
E=o
B:if uint32(E)<uint32(b){goto C
}
D:X= *_i32(a,uint32(c)+12)
if uint32(X)<uint32(b){goto E
}
F:d=c+12
aZ= *_i32(a,uint32(l0)+8)
ao=int32(uint32(aZ)>>9)&31
F= *_i32(a,uint32(d))
if uint32(F)<uint32(b){goto G
}
p=F
H:if uint32(p)<uint32(b){goto I
}
q=p
J:if uint32(q)<uint32(b){goto K
}
r=q
L:a8= *_i32(a,uint32(l0)+8)
ap=int32(uint32(a8)>>14)&63
if uint32(r)<uint32(b){goto M
}
s=r
N:if uint32(s)<uint32(b){goto O
}
G=s
P:if uint32(G)<uint32(b){goto Q
}
R:ay= *_f64(a,uint32(l0)+16)
az=base.F64_floor(ay)
Y=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(base.F64_sub(ay,az),float64(1e+09)),float64(0.5))))
Z=base.I32_trunc_sat_f64_s(az)
if 99<uint32(Z){goto h
}
H= *_i32(a,uint32(d))
if uint32(H)<uint32(b){goto S
}
I=H
T:if uint32(b)<=uint32(I){goto h
}
*_i32(a,uint32(d))=I+1
bj=base.I32_rem_u_s(Z&255,int32(10))
bk=bj|48
*_u8(a,uint32(I))=uint8(bk)
h:if 0<Y{goto U
}
V:bo=int32(*_u16(a,uint32(l0)+24))
K=base.I32_extend16_s(bo<<3)>>4
if K==0{goto W
}
at=base.I32_extend16_s(K)>>15
au=K^at-at
ad=base.I32_div_u_s(au&65535,int32(60))
N= *_i32(a,uint32(c)+12)
if uint32(N)<uint32(b){goto X
}
t=N
Y:if uint32(t)<uint32(b){goto Z
}
u=t
aa:if uint32(u)<uint32(b){goto ab
}
v=u
ac:aw=au-ad*60
if uint32(v)<uint32(b){goto ad
}
w=v
ae:if uint32(w)<uint32(b){goto af
}
x=w
ag:if uint32(b)<=uint32(x){O=x
goto b
}
*_i32(a,uint32(c)+12)=x+1
bA=base.I32_rem_u_s(aw&255,int32(10))
bB=bA|48
*_u8(a,uint32(x))=uint8(bB)
bC= *_i32(a,uint32(c)+12)
O=bC
b:bD=0
*_u8(a,uint32(O))=uint8(bD)
bE=Fn15578(m,c+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto ah
}
f=bE
goto a
c:aD= *_i32(a,uint32(P<<2)+uint32(_consts[187]))
if aD<int32(uint32(i)>>4)&31{f=g
goto a
}
goto d
i:ae=aB
goto j
k:S=1-y
goto l
m:j=h
goto p
q:B=j
goto f
s: *_i32(a,uint32(e))=C+1
aJ=45
*_u8(a,uint32(C))=uint8(aJ)
aK= *_i32(a,uint32(e))
k=aK
goto t
u: *_i32(a,uint32(e))=k+1
aM=base.B2i32(9<uint32(D))|48
*_u8(a,uint32(k))=uint8(aM)
aN= *_i32(a,uint32(e))
l=aN
goto v
w: *_i32(a,uint32(e))=l+1
if uint32(D)<10{goto ai
}
am=D+246
aj:aO=am|48
*_u8(a,uint32(l))=uint8(aO)
aP= *_i32(a,uint32(e))
n=aP
goto x
ai:am=D
goto aj
y: *_i32(a,uint32(e))=n+1
aQ=45
*_u8(a,uint32(n))=uint8(aQ)
aR= *_i32(a,uint32(e))
o=aR
goto z
A: *_i32(a,uint32(e))=o+1
aT=base.I32_div_u_s(an,int32(10))
aU=aT|48
*_u8(a,uint32(o))=uint8(aU)
aV= *_i32(a,uint32(e))
E=aV
goto B
C: *_i32(a,uint32(e))=E+1
aW=base.I32_rem_u_s(an,int32(10))
aX=aW|48
*_u8(a,uint32(E))=uint8(aX)
goto D
E:aY=84
*_u8(a,uint32(X))=uint8(aY)
*_i32(a,uint32(c)+12)=X+1
goto F
G: *_i32(a,uint32(d))=F+1
a0=base.I32_div_u_s(ao,int32(10))
a1=a0|48
*_u8(a,uint32(F))=uint8(a1)
a2= *_i32(a,uint32(d))
p=a2
goto H
I: *_i32(a,uint32(d))=p+1
a3=base.I32_rem_u_s(ao,int32(10))
a4=a3|48
*_u8(a,uint32(p))=uint8(a4)
a5= *_i32(a,uint32(d))
q=a5
goto J
K: *_i32(a,uint32(d))=q+1
a6=58
*_u8(a,uint32(q))=uint8(a6)
a7= *_i32(a,uint32(d))
r=a7
goto L
M: *_i32(a,uint32(d))=r+1
a9=base.I32_div_u_s(ap,int32(10))
ba=a9|48
*_u8(a,uint32(r))=uint8(ba)
bb= *_i32(a,uint32(d))
s=bb
goto N
O: *_i32(a,uint32(d))=s+1
bc=base.I32_rem_u_s(ap,int32(10))
bd=bc|48
*_u8(a,uint32(s))=uint8(bd)
be= *_i32(a,uint32(d))
G=be
goto P
Q: *_i32(a,uint32(d))=G+1
bf=58
*_u8(a,uint32(G))=uint8(bf)
goto R
S: *_i32(a,uint32(d))=H+1
bg=base.I32_div_u_s(Z&255,int32(10))
bh=bg|48
*_u8(a,uint32(H))=uint8(bh)
bi= *_i32(a,uint32(d))
I=bi
goto T
U:aa= *_i32(a,uint32(d))
if uint32(aa)<uint32(b){goto ak
}
al:if Y<999999999{goto am
}
aq=999999999
an:ab=aq
J=100000000
ao:ar=base.I32_div_s(ab,J)
ac= *_i32(a,uint32(d))
if uint32(ac)<uint32(b){goto ap
}
aq:bn=base.I32_div_s(J,int32(10))
as=ab-J*ar
if 0<as{ab=as
J=bn
goto ao
}
goto V
ak: *_i32(a,uint32(d))=aa+1
bl=46
*_u8(a,uint32(aa))=uint8(bl)
goto al
am:aq=Y
goto an
ap: *_i32(a,uint32(d))=ac+1
bm=ar+48
*_u8(a,uint32(ac))=uint8(bm)
goto aq
W:L= *_i32(a,uint32(c)+12)
if uint32(b)<=uint32(L){O=L
goto b
}
bp=90
*_u8(a,uint32(L))=uint8(bp)
O=L+1
goto b
X:if K<0{goto ar
}
av=43
as: *_u8(a,uint32(N))=uint8(av)
t=N+1
goto Y
ar:av=45
goto as
Z:bq=base.I32_div_u_s(ad&255,int32(10))
br=bq|48
*_u8(a,uint32(t))=uint8(br)
u=t+1
goto aa
ab: *_i32(a,uint32(c)+12)=u+1
bs=base.I32_rem_u_s(ad&255,int32(10))
bt=bs|48
*_u8(a,uint32(u))=uint8(bt)
bu= *_i32(a,uint32(c)+12)
v=bu
goto ac
ad: *_i32(a,uint32(c)+12)=v+1
bv=58
*_u8(a,uint32(v))=uint8(bv)
bw= *_i32(a,uint32(c)+12)
w=bw
goto ae
af: *_i32(a,uint32(c)+12)=w+1
bx=base.I32_div_u_s(aw&255,int32(10))
by=bx|48
*_u8(a,uint32(w))=uint8(by)
bz= *_i32(a,uint32(c)+12)
x=bz
goto ag
ah:return 0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
