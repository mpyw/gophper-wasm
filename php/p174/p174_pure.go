//go:build !arm64 && !amd64

package p174
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p173"
"unsafe"
)
func Fn187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Y,b,x,Z,k,y,z,aa,ab,l,n,A,B,ac,ad,C int32
var h,D,E,ae,c,af,ag,ah,ai,o,F,aj,ak,G,al,am int32
var an,H,p,ao,ap,aq,I,f,J,ar,q,as,at,K,L,au int32
var av,aw,ax,ay,N,d,az,r,aA,s,O,aB,t,u,P,aC int32
var v,e,i,w,aD,g,aE,aF,aG,aH,aI,aJ,aK,aL,Q,R int32
var aM,aN,aO,aP,aQ,aR,j int32
var S,aS,T,U,V,W,X,aT,aU int64
_,_=am,aE
Y=m.G0
b=Y-48
m.G0=b
*_i32(a,uint32(b)+28)=0
x= *_i32(a,uint32(l0))
if x!=0{goto k
}
l:if l3!=0{goto m
}
if l2!=0{goto n
}
l=8434901
o:if l2!=0{goto p
}
n=3
q:A= *(*int32)(unsafe.Add(a,_consts[0]))
if A!=0{goto r
}
B=10236884
s:ac=Fn337(m,l,n,b+28,B)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
C=n
h=l
D=ac
t: *_i32(a,uint32(l0))=D
E= *(*int32)(unsafe.Add(a,_consts[1]))
if E!=0{goto u
}
v:c= *_i32(a,uint32(b)+28)
if c==0{goto c
}
af= *_i32(a,uint32(c)+12)
if af!=0{goto g
}
ag= *_i32(a,uint32(c)+8)
if ag!=0{goto g
}
Fn378(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+28)=0
c:if l4!=0{goto w
}
at= *_i32(a,uint32(l0))
K= *_i32(a,uint32(at)+64)
if K!=0{s=K
goto d
}
L=Fn166(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if L!=0{s=L
goto d
}
j=0
e:m.G0=b+48
return j
k:Fn369(m,x)
a=m.M
Z=m.ExcPending
if Z==0{goto l
}
a:return 0
m:if l2!=0{goto x
}
k=9844351
y:y= *(*int32)(unsafe.Add(a,_consts[0]))
if y!=0{goto z
}
z=10236884
A:aa=Fn352(m,l3,k,b+28,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
C=l2
h=k
D=aa
goto t
x:k=l1
goto y
z:z=y
goto A
n:l=l1
goto o
p:n=l2
goto q
r:B=A
goto s
u:Fn378(m,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=0
goto v
g: *(*int32)(unsafe.Add(a,_consts[1]))=c
if l5&1==0{p=c
goto h
}
ai= *_i32(a,uint32(c)+8)
if ai==0{p=c
goto h
}
o= *_i32(a,uint32(c))
F=int32(*_u8(a,uint32(o)+8))
aj= *_i32(a,uint32(o)+12)
ak= *_i32(a,uint32(o)+4)
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+4)=ak
*_i32(a,uint32(b)+12)=aj
if F!=0{goto B
}
G=32
C: *_i32(a,uint32(b)+8)=base.I32_extend8_s(G)
al= *(*int32)(unsafe.Add(a,_consts[2]))
am=Fn11991(m,al,0,8632286,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
H= *_i32(a,uint32(b)+28)
if H==0{goto c
}
p=H
h:ao= *_i32(a,uint32(p)+8)
if ao==0{goto c
}
ap= *_i32(a,uint32(l0))
Fn369(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
I=0
*_i32(a,uint32(l0))=I
j=I
goto e
B:G=F
goto C
b:U=0
*_i64(a,uint32(b)+40)=U
*_i64(a,uint32(b)+32)=U
w=b+32
aD=m.G0
g=aD-16
m.G0=g
if w!=0{goto D
}
E:m.G0=g+16
aT=int64(*_i32(a,uint32(b)+40))
aU= *_i64(a,uint32(b)+32)
Fn391(m,e,aU)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i64(a,uint32(e)+48)=aT
if l3!=0{goto f
}
if C!=3{goto f
}
aH=int32(*_u16(a,uint32(h)))
aI=int32(*_u8(a,uint32(h+2)))
if aH^28526|(aI^119)!=0{goto f
}
aJ= *_i32(a,uint32(l0))
Fn369(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0))=e
F:j=1
goto e
G: *_i32(a,uint32(d)+68)=av
*_u32(a,uint32(d)+56)=uint32(S)
*_i32(a,uint32(d)+60)=ax
e=d
i=r
goto b
i: *_u32(a,uint32(v)+56)=uint32(T)
e=v
i=0
goto b
H:aS= *_i64(a,uint32(f-16))
P=Fn368(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(P)+216)=1
v=P
T=aS
goto i
j: *_i32(a,uint32(t)+64)=u
e=t
i=u
goto b
d:O=Fn368(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(O)+216)=3
t=O
u=s
goto j
I:aA= *_i32(a,uint32(f-16))
s=aA
goto d
J:av= *_i32(a,uint32(f-4))
S= *_i64(a,uint32(f-16))
aw= *_i32(a,uint32(f-8))
ax=Fn11471(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N= *_i32(a,uint32(J))
d=Fn368(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(d)+216)=N
r=0
switch N-1{case 0:v=d
T=S
goto i
case 1:goto G
case 2:t=d
u=r
goto j
default:e=d
i=r
goto b
}
w:f= *_i32(a,uint32(l4))
J=f-20
ar= *_i32(a,uint32(J))
switch ar-1{case 0:goto H
case 1:goto J
case 2:goto I
default:}
q=0
Fn13876(m,q,8638503,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
j=q
goto e
D: *_i64(a,uint32(g)+8)=0
aE=Fn37745(m,0,1000,g+8)
a=m.M
V= *_i64(a,uint32(g)+8)
W=1000000000
X=base.I64_div_u_s(V,W)
*_i64(a,uint32(w))=X
aF=base.I32_div_u_s(base.I32_wrap_i64(V-X*W),int32(1000))
*_i64(a,uint32(w)+8)=base.I64_extend_i32_u(aF)
goto E
f:aL= *_i32(a,uint32(l0))
Q=2
if l5&Q!=0{goto K
}
R=Q
L:Fn355(m,aL,e,R)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0))
Fn387(m,aN,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0))
Fn390(m,aP)
a=m.M
aQ= *_i32(a,uint32(l0))
*_i32(a,uint32(aQ)+196)=0
Fn369(m,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto F
K:R=3
goto L
}
func Fn272(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,y,b,z,A,B,C,D,E,j,F,G,H,I,J,K int32
var L,d,c,k,N,l,O,n,o,P,p,q,Q,R,S,T int32
var U,V,W,X,Y,Z,aa,e,ab,ac,ad,r,ae,af,ag,ah int32
var ai,i,aj,ak,al,f,am,an,s,t,ao,ap,aq,u,v,ar int32
var as,at,au,av,aw,w,ax,ay,az,aA,aB int32
var x,g,aC,aD int64
h=0
y=m.G0
b=y-112
m.G0=b
*_i32(a,uint32(b)+104)=h
x=0
*_i64(a,uint32(b)+88)=x
*_i64(a,uint32(b)+80)=x
*_i32(a,uint32(b)+76)=h
*_i32(a,uint32(b)+72)=h
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+68))=b+80
*_i32(a,uint32(b- -64))=b+88
A= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+60)=A
B= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+52)=B
*_i32(a,uint32(b)+56)=b+100
*_i32(a,uint32(b)+48)=b+108
C=Fn11534(m,z,8784364,b+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!= -1{goto c
}
E= *_i32(a,uint32(l0)+28)
j= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b+36))=j
*_i32(a,uint32(b)+20)=j
F= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b+32))=b+104
*_i32(a,uint32(b+40))=b+80
*_i32(a,uint32(b)+16)=b+108
*_i32(a,uint32(b)+24)=b+100
G=Fn11534(m,E,8784389,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!= -1{goto c
}
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+80
*_i32(a,uint32(b)+4)=b+72
*_i32(a,uint32(b))=b+76
J=Fn11534(m,I,8784306,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!= -1{goto c
}
Fn13878(m,8536445,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+112
return
c:d= *_i32(a,uint32(l0)+16)
c=d-32
k= *_i32(a,uint32(c))
if k!=0{goto f
}
g:l= *_i32(a,uint32(d-24))
if l!=0{goto h
}
i:n=d-20
o= *_i32(a,uint32(n))
if o!=0{goto j
}
k:p=d-16
q= *_i32(a,uint32(p))
if q!=0{goto l
}
m:g=0
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
R= *_i32(a,uint32(b)+76)
if R!=0{goto n
}
Z= *_i32(a,uint32(b)+108)
aa= *_i32(a,uint32(Z))
e=aa-8
ab= *_i32(a,uint32(e))
if ab==0{goto o
}
r= *_i32(a,uint32(b)+104)
if r==0{goto e
}
ae= *_i32(a,uint32(r))
af= *_i32(a,uint32(ae-8))
if af!=0{goto e
}
ag= *(*int32)(unsafe.Add(a,_consts[4]))
Fn195(m,ag)
a=m.M
ah=m.ExcPending
if ah==0{goto b
}
a:return
f:Fn369(m,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto g
h:Fn369(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:Fn369(m,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto k
l:Fn373(m,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto m
d:aC= *_i64(a,uint32(b)+80)
aD= *_i64(a,uint32(b)+88)
Fn271(m,c,aC,aD)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
n:Fn13870(m,8192,9087637,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[5]))
if T!=0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[6]))
V= *_i32(a,uint32(b)+76)
W= *_i32(a,uint32(b)+72)
X=Fn270(m,c,U,V,W,b+88)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto d
}
goto b
o:ac= *(*int32)(unsafe.Add(a,_consts[4]))
Fn195(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
e:ai= *_i32(a,uint32(b)+100)
i= *_i32(a,uint32(ai))
aj=int32(*_u8(a,uint32(i-8)))
if aj==0{goto p
}
f=Fn368(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(e))
base.MemoryCopy(m,f,an,int32(224))
s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+60)
if t!=0{goto q
}
u=s
r:v= *_i32(a,uint32(u)+64)
if v!=0{goto s
}
t: *_i32(a,uint32(c))=f
ar= *_i32(a,uint32(b)+108)
as= *_i32(a,uint32(ar))
at= *_i32(a,uint32(as)+16)
*_i32(a,uint32(d-28))=at
au= *_i32(a,uint32(i-16))
av=Fn374(m,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(p))=av
w= *_i32(a,uint32(b)+104)
if w==0{goto d
}
ax= *_i32(a,uint32(w))
ay= *_i32(a,uint32(ax-8))
az=Fn371(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(n))=az
goto d
p:ak= *_i32(a,uint32(i)+16)
Fn195(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
q:ao=Fn11471(m,t)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(f)+60)=ao
aq= *_i32(a,uint32(e))
u=aq
goto r
s: *_i32(a,uint32(f)+64)=v
goto t
}
func Fn318(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,N,af,k,ag,l,e,ah,ai,y,n,aj,O,ak,z,A int32
var P,Q,R,o,S,p,T,al,am,B,C,an,ao,b,D,c int32
var f,g,h,E,ap,aq,q,ar,r,U,V,as,at,s,t,F int32
var u,v,W,X,Y,Z,w,x,aa,ab,d,au,av,G,aw,ax int32
var ay,az,aA,aB,H,aC,I,aD,aE,aF,ac int32
var i,j,J,K,L,ad,aG int64
_,_=an,aA
ae= *_i32(a,uint32(l0)+28)
if ae!=1{goto g
}
l=l0+48
e= *(*int32)(unsafe.Add(a,_consts[7]))
ah=int32(*_u8(a,uint32(l0)+56))
if ah==8{goto h
}
G=e
i:if G==0{goto j
}
ax= *_i32(a,uint32(G)+4)
Fn11503(m,3,1,ax+20,0,l)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
return
g:N=1
Fn11502(m,N,N)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
ag=m.ExcPending
if ag==0{return
}
b:return
k:ad= *_i64(a,uint32(c))
if 9223372036<=uint64(ad){goto l
}
H=4
*_i32(a,uint32(b)+40)=H
*_i64(a,uint32(b)+32)=ad
*_i32(a,uint32(b)+56)=H
aC= *_i32(a,uint32(b)+44)
I= -4
*_i32(a,uint32(b)+44)=aC&I
aG=int64(*_u32(a,uint32(b-8)))
*_i64(a,uint32(b)+48)=aG
aD= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aD&I
aE= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=aE&I
aF=int32(*_u8(a,uint32(b-H)))
if aF!=0{goto m
}
ac=2
n: *_i32(a,uint32(b)+72)=ac
return
h:ai= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l))
if e==0{goto o
}
n= *_i32(a,uint32(y)+16)
if n==e{B=e
C=y
goto d
}
aj=int32(*_u8(a,uint32(e)+16))
if aj&1!=0{goto p
}
R=n
q:o= *_i32(a,uint32(R)+8)
S=base.B2i32(o==e)
if o==e{p=S
goto c
}
if o!=0{R=o
goto q
}
p=S
c:T=p
r:if T==0{goto s
}
al= *(*int32)(unsafe.Add(a,_consts[7]))
am= *_i32(a,uint32(l))
B=al
C=am
d:an=Fn11547(m,l1,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
b= *_i32(a,uint32(l1))
D=16
c=b-D
f=C-D
i= *_i64(a,uint32(f))
g=ai-D
j= *_i64(a,uint32(g))
h=int32(*_u8(a,uint32(g)+12))
E=int32(*_u8(a,uint32(f)+12))
if h==E{goto t
}
if uint64(j)<uint64(i){goto u
}
s= *_i32(a,uint32(f)+8)
t= *_i32(a,uint32(g)+8)
if uint64(i)<uint64(j){goto e
}
if uint32(t)<uint32(s){Y=s
Z=t
goto f
}
if uint32(s)<uint32(t){goto e
}
F=0
*_i32(a,uint32(c)+8)=F
*_i64(a,uint32(c))=0
*_u8(a,uint32(c)+12)=uint8(F)
d=F
a:if d==0{goto k
}
Fn307(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
return
s:av= *(*int32)(unsafe.Add(a,_consts[7]))
G=av
goto i
o:B=0
C=y
goto d
p:O= *_i32(a,uint32(n)+312)
if O==0{goto v
}
ak= *_i32(a,uint32(n)+328)
z=ak
A=O-1
w:P= *_i32(a,uint32(z))
Q=base.B2i32(P==e)
if P==e{p=Q
goto c
}
if A!=0{z=z+4
A=A-1
goto w
}
p=Q
goto c
v:T=0
goto r
t:ap= *_i32(a,uint32(f)+8)
aq= *_i32(a,uint32(g)+8)
q=ap+aq
ar=base.B2i32(999999999<uint32(q))
J=base.I64_extend_i32_u(ar)+(i+j)
if 9223372035<uint64(J){d=10
goto a
}
if 999999999<uint32(q){goto x
}
r=q
y:if 999999999<uint32(r){d=11
goto a
}
*_i32(a,uint32(c)+8)=r
*_i64(a,uint32(c))=J
if J!=0{goto z
}
U=0
A:if r!=0{goto B
}
V=U
C: *_u8(a,uint32(c)+12)=uint8(V)
d=0
goto a
x:r=q-1000000000
goto y
z:U=h
goto A
B:V=h
goto C
f:w=Y-Z
L=base.I64_extend_i32_s(w>>31)+(i-j)
if 9223372035<uint64(L){d=10
goto a
}
if w<0{goto D
}
x=w
E:if 999999999<uint32(x){d=11
goto a
}
*_i32(a,uint32(c)+8)=x
*_i64(a,uint32(c))=L
if L!=0{goto F
}
aa=0
G:if x!=0{goto H
}
ab=aa
I: *_u8(a,uint32(c)+12)=uint8(ab)
d=0
goto a
u:as= *_i32(a,uint32(g)+8)
at= *_i32(a,uint32(f)+8)
Y=at
Z=as
goto f
e:u=t-s
K=base.I64_extend_i32_s(u>>31)+(j-i)
if 9223372035<uint64(K){d=10
goto a
}
if u<0{goto J
}
v=u
K:if 999999999<uint32(v){d=11
goto a
}
*_i32(a,uint32(c)+8)=v
*_i64(a,uint32(c))=K
if K!=0{goto L
}
W=0
M:if v!=0{goto N
}
X=W
O: *_u8(a,uint32(c)+12)=uint8(X)
d=0
goto a
J:v=u+1000000000
goto K
L:W=h
goto M
N:X=h
goto O
D:x=w+1000000000
goto E
F:aa=E
goto G
H:ab=E
goto I
j:Fn11503(m,9,1,0,18,l)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
return
l:az= *(*int32)(unsafe.Add(a,_consts[8]))
aA=Fn11970(m,az,9517320,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
return
m:ac=3
goto n
}
func Fn319(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,L,ad,k,ae,l,e,af,ag,y,n,ah,N,ai,z,A int32
var O,P,Q,o,R,p,S,aj,ak,B,C,al,am,b,D,c int32
var g,h,f,an,ao,ap,q,aq,r,T,U,ar,as,s,t,E int32
var u,v,V,W,X,Y,w,x,Z,at,d,au,av,F,aw,ax int32
var ay,az,aA,aB,G,aC,H,aD,aE,aF,aa int32
var i,j,I,J,K,ab,aG int64
_,_=al,aA
ac= *_i32(a,uint32(l0)+28)
if ac!=1{goto g
}
l=l0+48
e= *(*int32)(unsafe.Add(a,_consts[7]))
af=int32(*_u8(a,uint32(l0)+56))
if af==8{goto h
}
F=e
i:if F==0{goto j
}
ax= *_i32(a,uint32(F)+4)
Fn11503(m,3,1,ax+20,0,l)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
return
g:L=1
Fn11502(m,L,L)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
ae=m.ExcPending
if ae==0{return
}
b:return
k:ab= *_i64(a,uint32(c))
if 9223372036<=uint64(ab){goto l
}
G=4
*_i32(a,uint32(b)+40)=G
*_i64(a,uint32(b)+32)=ab
*_i32(a,uint32(b)+56)=G
aC= *_i32(a,uint32(b)+44)
H= -4
*_i32(a,uint32(b)+44)=aC&H
aG=int64(*_u32(a,uint32(b-8)))
*_i64(a,uint32(b)+48)=aG
aD= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aD&H
aE= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=aE&H
aF=int32(*_u8(a,uint32(b-G)))
if aF!=0{goto m
}
aa=2
n: *_i32(a,uint32(b)+72)=aa
return
h:ag= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l))
if e==0{goto o
}
n= *_i32(a,uint32(y)+16)
if n==e{B=e
C=y
goto d
}
ah=int32(*_u8(a,uint32(e)+16))
if ah&1!=0{goto p
}
Q=n
q:o= *_i32(a,uint32(Q)+8)
R=base.B2i32(o==e)
if o==e{p=R
goto c
}
if o!=0{Q=o
goto q
}
p=R
c:S=p
r:if S==0{goto s
}
aj= *(*int32)(unsafe.Add(a,_consts[7]))
ak= *_i32(a,uint32(l))
B=aj
C=ak
d:al=Fn11547(m,l1,B)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
b= *_i32(a,uint32(l1))
D=16
c=b-D
g=C-D
i= *_i64(a,uint32(g))
h=ag-D
j= *_i64(a,uint32(h))
f=int32(*_u8(a,uint32(h)+12))
an=int32(*_u8(a,uint32(g)+12))
if f!=an{goto t
}
if uint64(j)<uint64(i){goto u
}
s= *_i32(a,uint32(g)+8)
t= *_i32(a,uint32(h)+8)
if uint64(i)<uint64(j){goto e
}
if uint32(t)<uint32(s){X=s
Y=t
goto f
}
if uint32(s)<uint32(t){goto e
}
E=0
*_i32(a,uint32(c)+8)=E
*_i64(a,uint32(c))=0
*_u8(a,uint32(c)+12)=uint8(E)
d=E
a:if d==0{goto k
}
Fn307(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
return
s:av= *(*int32)(unsafe.Add(a,_consts[7]))
F=av
goto i
o:B=0
C=y
goto d
p:N= *_i32(a,uint32(n)+312)
if N==0{goto v
}
ai= *_i32(a,uint32(n)+328)
z=ai
A=N-1
w:O= *_i32(a,uint32(z))
P=base.B2i32(O==e)
if O==e{p=P
goto c
}
if A!=0{z=z+4
A=A-1
goto w
}
p=P
goto c
v:S=0
goto r
t:ao= *_i32(a,uint32(g)+8)
ap= *_i32(a,uint32(h)+8)
q=ao+ap
aq=base.B2i32(999999999<uint32(q))
I=base.I64_extend_i32_u(aq)+(i+j)
if 9223372035<uint64(I){d=10
goto a
}
if 999999999<uint32(q){goto x
}
r=q
y:if 999999999<uint32(r){d=11
goto a
}
*_i32(a,uint32(c)+8)=r
*_i64(a,uint32(c))=I
if I!=0{goto z
}
T=0
A:if r!=0{goto B
}
U=T
C: *_u8(a,uint32(c)+12)=uint8(U)
d=0
goto a
x:r=q-1000000000
goto y
z:T=f
goto A
B:U=f
goto C
f:w=X-Y
K=base.I64_extend_i32_s(w>>31)+(i-j)
if 9223372035<uint64(K){d=10
goto a
}
if w<0{goto D
}
x=w
E:if 999999999<uint32(x){d=11
goto a
}
*_i32(a,uint32(c)+8)=x
*_i64(a,uint32(c))=K
Z=0
at=(base.B2i32(x!=Z)|base.B2i32(K!=0))&(f^1)
*_u8(a,uint32(c)+12)=uint8(at)
d=Z
goto a
u:ar= *_i32(a,uint32(h)+8)
as= *_i32(a,uint32(g)+8)
X=as
Y=ar
goto f
e:u=t-s
J=base.I64_extend_i32_s(u>>31)+(j-i)
if 9223372035<uint64(J){d=10
goto a
}
if u<0{goto F
}
v=u
G:if 999999999<uint32(v){d=11
goto a
}
*_i32(a,uint32(c)+8)=v
*_i64(a,uint32(c))=J
if J!=0{goto H
}
V=0
I:if v!=0{goto J
}
W=V
K: *_u8(a,uint32(c)+12)=uint8(W)
d=0
goto a
F:v=u+1000000000
goto G
H:V=f
goto I
J:W=f
goto K
D:x=w+1000000000
goto E
j:Fn11503(m,9,1,0,18,l)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
return
l:az= *(*int32)(unsafe.Add(a,_consts[8]))
aA=Fn11970(m,az,9517320,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
return
m:aa=3
goto n
}
func Fn741(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,H,n,I,J,o,K,L,N,O,g,P,d,Q,R int32
var S,T,U,V,W,X,Y,c,e,Z,h,aa,ab,w,ac,ad int32
var x,p,ae,i,q,y,af,ag,ah,ai,aj,ak,al,r,s,z int32
var j,am,an,A,ao,k,ap,f,B,C,D,l,aq,ar,E,as int32
var t,at int32
var au,F,u,av,aw,v,ax,ay int64
_,_,_,_,_=N,S,X,af,ai
G=m.G0
b=G-96
m.G0=b
*_i32(a,uint32(b)+80)=0
*_i64(a,uint32(b)+72)=6
H= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b- -64))=b+80
*_i32(a,uint32(b)+60)=b+88
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+52)=b+84
*_i32(a,uint32(b)+48)=b+92
I=Fn11538(m,H,8570465,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto b
}
o=n-72
K=int32(*_u8(a,uint32(o)))
if K==1{goto h
}
g= *_i32(a,uint32(b)+92)
P= *_i32(a,uint32(b)+84)
switch P{case 0:c=g
goto c
default:case 8:goto i
}
j:d=Fn10879(m,g,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d==0{goto k
}
U=Fn10881(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{c=d
goto c
}
*_i32(a,uint32(b)+32)=d
W= *(*int32)(unsafe.Add(a,_consts[9]))
X=Fn11991(m,W,0,8616987,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=d
f:Fn11415(m,t)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b+96
return
a:return
h:L= *(*int32)(unsafe.Add(a,_consts[9]))
N=Fn11970(m,L,8522945,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
c:e=n-68
Z= *_i32(a,uint32(b)+72)
h=Fn23099(m,c,e,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if h!=0{goto l
}
al=1
*_u8(a,uint32(o))=uint8(al)
r=n-56
F=0
*_i64(a,uint32(r))=F
*_i64(a,uint32(r)+8)=F
*_i32(a,uint32(r)+16)=0
s= *_i32(a,uint32(e))
*_i32(a,uint32(s)+368)=o
*_i32(a,uint32(s)+364)=363
z= *_i32(a,uint32(s)+4)
if z!=0{goto m
}
n:ao= *(*int32)(unsafe.Add(a,_consts[10]))
if ao!=0{goto o
}
p:as= *_i32(a,uint32(b)+92)
if c==as{goto b
}
t=c
goto f
i:au= *_i64(a,uint32(g))
if au==4213524749284109626{c=g
goto c
}
goto j
k:R= *(*int32)(unsafe.Add(a,_consts[9]))
S=Fn11970(m,R,8827069,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
l:ab= *(*int32)(unsafe.Add(a,_consts[9]))
w= *_i32(a,uint32(e))
if w!=0{goto q
}
switch h-100{case 0:goto r
case 1:goto s
default:}
if h==516{i=9269090
goto d
}
x=8646069
p=h&255
if 28<uint32(p){i=x
goto d
}
if int32(1)<<(uint(p)%32)&21037060!=0{i=x
goto d
}
ae= *_i32(a,uint32(p<<2)+uint32(_consts[11]))
i=ae
d:q=i
g:y=q
t: *_i32(a,uint32(b)+16)=y
af=Fn11991(m,ab,0,8626797,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(e))
ai=Fn23084(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+92)
if c!=ak{t=c
goto f
}
goto b
q:ac=Fn22924(m,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
y=ac
goto t
s:q=8953956
goto g
r:q=8953370
goto g
m:j=z
u:am=int32(*_u16(a,uint32(j)+152))
an=am&65532|2
*_u16(a,uint32(j)+152)=uint16(an)
A= *_i32(a,uint32(j)+8)
if A!=0{j=A
goto u
}
goto n
o:k= *_i32(a,uint32(e))
*_i64(a,uint32(b))=1
ap=m.G0
f=ap-16
m.G0=f
*_i32(a,uint32(f)+12)=b
*_i32(a,uint32(f)+12)=b+4
B= *_i32(a,uint32(b))
*_i32(a,uint32(f)+12)=b+8
u= *_i64(a,uint32(k)+32)
C= *_i32(a,uint32(b)+4)
if 0<B{goto v
}
if B!=0{goto e
}
aw= *(*int64)(unsafe.Add(a,_consts[12]))
v=u&(aw^ -1)
w: *_i64(a,uint32(k)+32)=v
if u==v{goto e
}
D= *_i32(a,uint32(k)+4)
if D==0{goto e
}
l=D
x:aq=int32(*_u16(a,uint32(l)+152))
ar=aq&65532|1
*_u16(a,uint32(l)+152)=uint16(ar)
E= *_i32(a,uint32(l)+8)
if E!=0{l=E
goto x
}
e:if C!=0{goto y
}
z:m.G0=f+16
goto p
v:av= *(*int64)(unsafe.Add(a,_consts[12]))
v=av|u
goto w
y:ax= *(*int64)(unsafe.Add(a,_consts[12]))
ay= *_i64(a,uint32(k)+32)
*_i32(a,uint32(C))=base.B2i32(ax&ay!=0)
goto z
}
func Fn938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,b,g,y,c,z,A,e,f,B,s,C,d,h,D,E int32
var t,F,G,H,I,J,u,K,L,N,O,P,Q,R,S,T int32
var U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,ar,as int32
var v,at,i,au,j,av,k,aw,ax,l,ay,az,n,aA,aB,o int64
var aC,aD,p,aE,aF,q,aG,aH,r,aI,aJ,w,aK int64
_,_,_,_,_,_,_,_,_,_,_,_=G,L,Q,T,W,Z,ac,af,ai,al,ao,ar
x=m.G0
b=x-16
m.G0=b
g=Fn11470(m,1,24)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(g)+16)=775
*_i32(a,uint32(g)+8)=c
A=int32(*_u8(a,uint32(l1)+92))
if A&64!=0{goto c
}
e= *_i32(a,uint32(l1)+104)
f=Fn11462(m,(e+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
s=f+20
if e!=0{goto d
}
e:C=0
*_u8(a,uint32(e+s))=uint8(C)
d=f
f: *_i32(a,uint32(g))=d
v= *_i64(a,uint32(l0)+8)
if base.I32_wrap_i64(v&1)!=0{goto g
}
i=v
h:if i&2!=0{goto i
}
j=i
j:if j&4!=0{goto k
}
k=j
l:if k&8!=0{goto m
}
l=k
n:if l&16!=0{goto o
}
n=l
p:if n&32!=0{goto q
}
o=n
r:if o&64!=0{goto s
}
p=o
t:if p&128!=0{goto u
}
q=p
v:if q&256!=0{goto w
}
r=q
x:if r&512!=0{goto y
}
w=r
z:if w&1024!=0{goto A
}
b:m.G0=b+16
return g
a:return 0
c:d=l1+88
goto f
d:base.MemoryCopy(m,s,l1+108,e)
goto e
g:h= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b))=h
D=int32(*_u8(a,uint32(h)+4))
if D&64!=0{goto B
}
E= *_i32(a,uint32(h))
*_i32(a,uint32(h))=E+1
t=262
C: *_i32(a,uint32(b)+8)=t
F= *(*int32)(unsafe.Add(a,_consts[14]))
G=Fn13285(m,c,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
at= *_i64(a,uint32(l0)+8)
i=at
goto h
B:t=6
goto C
i: *_i32(a,uint32(b))=d
I=int32(*_u8(a,uint32(d)+4))
if I&64!=0{goto D
}
J= *_i32(a,uint32(d))
*_i32(a,uint32(d))=J+1
u=262
E: *_i32(a,uint32(b)+8)=u
K= *(*int32)(unsafe.Add(a,_consts[15]))
L=Fn13285(m,c,K,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
au= *_i64(a,uint32(l0)+8)
j=au
goto j
D:u=6
goto E
k: *_i32(a,uint32(b)+8)=0
O= *(*int32)(unsafe.Add(a,_consts[16]))
P= *_i32(a,uint32(O)+12)
Q=Fn954(m,b,l1,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[17]))
T=Fn13285(m,c,S,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
av= *_i64(a,uint32(l0)+8)
k=av
goto l
m: *_i32(a,uint32(b)+8)=4
aw= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b))=aw
V= *(*int32)(unsafe.Add(a,_consts[18]))
W=Fn13285(m,c,V,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ax= *_i64(a,uint32(l0)+8)
l=ax
goto n
o: *_i32(a,uint32(b)+8)=4
ay= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b))=ay
Y= *(*int32)(unsafe.Add(a,_consts[19]))
Z=Fn13285(m,c,Y,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
az= *_i64(a,uint32(l0)+8)
n=az
goto p
q: *_i32(a,uint32(b)+8)=4
aA= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b))=aA
ab= *(*int32)(unsafe.Add(a,_consts[20]))
ac=Fn13285(m,c,ab,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
aB= *_i64(a,uint32(l0)+8)
o=aB
goto r
s: *_i32(a,uint32(b)+8)=4
aC= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b))=aC
ae= *(*int32)(unsafe.Add(a,_consts[21]))
af=Fn13285(m,c,ae,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
aD= *_i64(a,uint32(l0)+8)
p=aD
goto t
u: *_i32(a,uint32(b)+8)=4
aE= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b))=aE
ah= *(*int32)(unsafe.Add(a,_consts[22]))
ai=Fn13285(m,c,ah,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
aF= *_i64(a,uint32(l0)+8)
q=aF
goto v
w: *_i32(a,uint32(b)+8)=4
aG= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b))=aG-1
ak= *(*int32)(unsafe.Add(a,_consts[23]))
al=Fn13285(m,c,ak,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
aH= *_i64(a,uint32(l0)+8)
r=aH
goto x
y: *_i32(a,uint32(b)+8)=4
aI= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(b))=aI
an= *(*int32)(unsafe.Add(a,_consts[24]))
ao=Fn13285(m,c,an,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aJ= *_i64(a,uint32(l0)+8)
w=aJ
goto z
A: *_i32(a,uint32(b)+8)=4
aK= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b))=aK
aq= *(*int32)(unsafe.Add(a,_consts[25]))
ar=Fn13285(m,c,aq,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
goto b
}
func Fn1000(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Q,b,q,R,d,S,T,r,s,U,e,f,V,W,t int32
var u,X,g,h,Y,Z,v,w,aa,i,j,x,y,ab,z,ac int32
var ad,ae,k,l,af,A,ag,B,ah,ai,aj,C,ak,D,al,am int32
var an,E,ao,F,ap,aq,ar,as,at,au,G,av,aw,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,n,o,H,I,J,K int32
var L,N,O,aK int32
var P,aL,p int64
_=aB
c=0
Q=m.G0
b=Q-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
*_i32(a,uint32(b)+284)=c
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967293{goto h
}
d=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S==6{goto i
}
r=1
s=Fn11520(m,d,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if s==0{n=d
o=r
goto c
}
e=s
j:f=l0- -64
V=int32(*_u8(a,uint32(l0)+72))
if V==6{goto k
}
t=2
u=Fn11520(m,f,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u==0{n=f
o=t
goto c
}
g=u
l:h=l0+80
Y=int32(*_u8(a,uint32(l0)+88))
if Y==6{goto m
}
v=3
w=Fn11520(m,h,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if w==0{n=h
o=v
goto c
}
i=w
n:if q!=3{goto o
}
p:ab= *(*int32)(unsafe.Add(a,_consts[26]))
k=ab
q: *(*int32)(unsafe.Add(a,_consts[27]))=b+16
l= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b+280))=l
af= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=af+1
A=e+20
ag= *_i32(a,uint32(e)+16)
B=0
ah=Fn1060(m,b+292,A,A+ag,B,B,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto r
}
C=g+20
ak= *_i32(a,uint32(g)+16)
D=0
al=Fn1060(m,b+288,C,C+ak,D,D,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto s
}
E=i+20
ao= *_i32(a,uint32(i)+16)
F=0
ap=Fn1060(m,b+284,E,E+ao,F,F,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto t
}
as= *_i32(a,uint32(b)+292)
at= *_i32(a,uint32(b)+288)
au= *_i32(a,uint32(b)+284)
G=Fn1053(m,as,at,au,b+280,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if G!=0{goto u
}
aD= *_i32(a,uint32(b)+280)
aE=Fn1051(m,aD,k)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aE
b:Fn1045(m,b+292)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn1045(m,b+288)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn1045(m,b+284)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn1045(m,b+280)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[27]))=0
d:m.G0=b+304
return
e:Fn11503(m,O,L,0,N,K)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto d
h:Fn11502(m,3,4)
a=m.M
R=m.ExcPending
if R==0{K=c
L=c
N=0
O=1
goto e
}
a:return
f:K=H
L=I
N=J
O=9
goto e
c:H=n
I=o
J=4
goto f
i:T= *_i32(a,uint32(d))
e=T
goto j
k:W= *_i32(a,uint32(f))
g=W
goto l
m:Z= *_i32(a,uint32(h))
i=Z
goto n
g:if 2147483648<=uint64(p){goto v
}
k=base.I32_wrap_i64(p)
goto q
w:aL= *_i64(a,uint32(b)+296)
p=aL
goto g
x:P= *_i64(a,uint32(j))
*_i64(a,uint32(b)+296)=P
p=P
goto g
y:z=4
ac=Fn11526(m,j,b+296,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto w
}
H=j
I=z
J=y
goto f
o:j=l0+96
x=int32(*_u8(a,uint32(l0)+104))
if x==4{goto x
}
y=1
if x!=y{goto y
}
*_i64(a,uint32(b)+296)=0
goto p
v: *_i32(a,uint32(b))=2147483647
Fn11511(m,4,9102204,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto d
r:Fn11511(m,1,9057686,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
s:Fn11511(m,2,9057686,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
t:Fn11511(m,3,9057686,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
u:switch G-2{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
default:}
Fn11511(m,1,8471996,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
C:aA= *(*int32)(unsafe.Add(a,_consts[29]))
aB=Fn11991(m,aA,0,8698476,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
B:Fn11511(m,3,8471996,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
A:Fn11511(m,2,9434711,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
z:Fn11511(m,2,8471996,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
goto b
}
func Fn1838(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,d,b,X,Y,Z,n,aa,ab,ac,ad,ae,af,w,x,ag int32
var ah,ai,y,z,aj,c,ak,al,am,an,ao,ap,aq,A,B,ar int32
var as,h,i,o,j,C,at,au,D,E,p,f,q,g,F,r int32
var G,H,k,l,I,J,av,s,aw,ax,K,ay,L,az,aA,aB int32
var aC,N,aD,O,aE,aF,t,aG,P,Q,e,aH,aI,aJ,R,u int32
var S,T,aK int32
var U,aL,V,W int64
_=ao
v=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+56)=v
*_i64(a,uint32(b)+40)=0
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d+-32))=d+ -16
*_i32(a,uint32(b)+16)=d+ -4
*_i32(a,uint32(b)+20)=d+ -12
*_i32(a,uint32(b)+24)=d+ -24
*_i32(a,uint32(b)+28)=d+ -8
Y=Fn11538(m,X,9600531,d+-48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto b
}
n= *_i32(a,uint32(b)+52)
if n==0{goto k
}
if n<0{goto l
}
if l2==0{goto f
}
ac= *_i32(a,uint32(b)+60)
ad=Fn38006(m,ac,9432372)
a=m.M
if ad==0{goto f
}
Fn11511(m,1,8583700,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=b- -64
return
a:return
k:Fn11516(m,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
l:Fn11511(m,1,8841766,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
f:U= *_i64(a,uint32(b)+40)
if U&-13199872!=0{goto m
}
w= *_i32(a,uint32(b)+56)
if w!=0{goto n
}
y=n
z=v
W=U
o:aj= *_i32(a,uint32(b)+60)
c=Fn1382(m,0,l2,aj,y,base.I32_wrap_i64(W),z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 4294967294<=uint32(c-1){goto p
}
aq= *_i32(a,uint32(c)+60)
if aq==0{goto q
}
r:if l2==0{goto c
}
h= *_i32(a,uint32(c)+72)
if h==0{goto c
}
i=0
s:o=i+h
j=int32(*_u8(a,uint32(o)))
if uint32((j-48)&255)<10{goto g
}
if uint32((j&223-65)&255)<26{goto g
}
C=j-43
if 3<uint32(C){goto h
}
if C==1{goto h
}
g:i=i+1
goto s
m:Fn11511(m,2,9541189,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
n:x=Fn15124(m,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if x!=0{aL= *_i64(a,uint32(b)+40)
V=aL|2097152
*_i64(a,uint32(b)+40)=V
ai= *_i32(a,uint32(b)+52)
y=ai
z=x
W=V
goto o
}
Fn11511(m,3,8856353,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:Fn1428(m,11,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
p:al= *(*int32)(unsafe.Add(a,_consts[5]))
if al!=0{goto b
}
if c== -1{goto u
}
if l2==0{goto t
}
an= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=an
ao=Fn11991(m,0,0,9569392,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
u:Fn1427(m,12,9057503,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
q:A= *_i32(a,uint32(b)+56)
if A!=0{goto v
}
B=9370927
w:ar=Fn15578(m,B)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+60)=ar
goto r
v:B=A
goto w
c:aC= *(*int32)(unsafe.Add(a,_consts[30]))
N=Fn1769(m,l1,aC,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
O= *_i32(a,uint32(N)+4)
aE=2
*_u8(a,uint32(O)+24)=uint8(aE)
*_i32(a,uint32(O)+16)=10420576
aF= *_i32(a,uint32(N)+4)
t=Fn1795(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if t!=0{goto x
}
P=0
y: *_i32(a,uint32(aF)+12)=t
Q= *_i32(a,uint32(c)+12)
if Q==0{goto b
}
e=Q
i:aH= *_i32(a,uint32(e)+4)
if aH!=1{goto j
}
Fn1578(m,P,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(e)+4)
if aJ!=1{goto j
}
R= *_i32(a,uint32(e)+12)
if R!=0{e=R
goto i
}
j:u=e
z:S= *_i32(a,uint32(u)+24)
if S!=0{e=S
goto i
}
T= *_i32(a,uint32(u)+20)
if T!=0{u=T
goto z
}
goto b
A:if i==0{goto d
}
if j!=58{goto d
}
at=int32(*_u8(a,uint32(o+1)))
if at!=47{goto d
}
au=int32(*_u8(a,uint32(o+2)))
if au==47{goto c
}
d:D=9437777
E=int32(*_u8(a,uint32(h)))
if E==0{goto B
}
p=h+1
f=D
q=5
g=E
C:F=int32(*_u8(a,uint32(f)))
if g!=F{k=f
l=g
goto e
}
if F==0{k=f
l=g
goto e
}
if q==0{k=f
l=g
goto e
}
r=1
G=f+r
H=int32(*_u8(a,uint32(p)))
if H!=0{p=p+r
f=G
q=q-r
g=H
goto C
}
k=G
l=0
e:I=k
J=l
D:av=int32(*_u8(a,uint32(I)))
if J-av==0{goto c
}
s=Fn15578(m,9439286)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if s==0{goto c
}
ax= *_i32(a,uint32(c)+72)
K=Fn15592(m,s,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[31]))
if K!=0{goto E
}
m.T0[L].(func(*base.Module,int32))(m,s)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
h:goto A
B:I=D
J=0
goto D
E:az= *_i32(a,uint32(c)+72)
m.T0[L].(func(*base.Module,int32))(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(c)+72)=K
goto c
x:P=t+8
goto y
}
func Fn1898(m*base.Module,l0 int32)int32{a:=m.M
var v,C,n,D,N,at,au,O,av,o,P,i,Q,aw,p,E int32
var F,R,ax,ay,S,az,f,T,U,aA,V,aB,aC,aD,aE,aF int32
var aG,w,d,aH,aI,aJ,aK,aL,aM,aN,aO,aP,W,X,aQ,Y int32
var aR,j,k,aS,aT,aU,aV,aW,aX,aY,aZ,x,Z,a0,aa,a1 int32
var a2,a3,a4,a5,a6,c,a7,G,y,q,H,ab,a8,a9,ac,ba int32
var r,ad,bb,bc,l,ae,bd,s,I,J,af,be,bf,ag,bg,g int32
var ah,ai,z,e,bh,bi,bj,bk,bl,bm,bn,bo,bp,aj,ak,bq int32
var al,br,bs,h,bt,K,A,t,L,am,bu,bv,an,bw,u,ao int32
var bx,by,B,ap,aq,ar,as,b int32
v=0
C= *(*int32)(unsafe.Add(a,_consts[32]))
n= *_i32(a,uint32(l0)+36)
if n==v{o=v
goto g
}
D= *_i32(a,uint32(n)+16)
if C==D{goto m
}
if D&1!=0{goto n
}
N=D
o:if N!=0{o=v
goto g
}
at= *_i32(a,uint32(n)+8)
au=Fn15581(m,at,C)
a=m.M
if au==0{o=v
goto g
}
O=1
av= *_i32(a,uint32(n)+16)
if av!=0{o=O
goto g
}
*_i32(a,uint32(n)+16)=C
o=O
g:P=o
p:if P==0{goto q
}
i=0
Q= *_i32(a,uint32(l0)+32)
if Q==i{f=i
goto e
}
aw= *_i32(a,uint32(Q)+4)
if aw!=13{f=i
goto e
}
p= *_i32(a,uint32(l0)+36)
if p==0{f=i
goto e
}
E= *_i32(a,uint32(p)+16)
F= *(*int32)(unsafe.Add(a,_consts[32]))
if E==F{goto r
}
if E&1!=0{goto s
}
R=E
t:if R!=0{f=i
goto e
}
ax= *_i32(a,uint32(p)+8)
ay=Fn15581(m,ax,F)
a=m.M
if ay==0{f=i
goto e
}
S=1
az= *_i32(a,uint32(p)+16)
if az!=0{f=S
goto e
}
*_i32(a,uint32(p)+16)=F
f=S
e:T=f
u:if T!=0{goto v
}
X=Fn15436(m,l0,9065878)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto l
}
if X==0{goto h
}
Y=X
w:aR= *_i32(a,uint32(Y)+36)
if aR!=0{goto h
}
j=1
k= *_i32(a,uint32(l0)+8)
aS=Fn37990(m,k,8710294)
a=m.M
if aS==0{b=j
goto a
}
aT=Fn37990(m,k,8452663)
a=m.M
if aT==0{b=j
goto a
}
aU=Fn37990(m,k,8519769)
a=m.M
if aU==0{b=j
goto a
}
aV=Fn37990(m,k,9153874)
a=m.M
if aV==0{b=j
goto a
}
aW=Fn37990(m,k,8687259)
a=m.M
if aW==0{b=j
goto a
}
aX=Fn37990(m,k,8507808)
a=m.M
if aX==0{b=j
goto a
}
h:aY= *_i32(a,uint32(l0)+8)
aZ=Fn37990(m,aY,8507808)
a=m.M
if aZ!=0{goto x
}
x=0
Z= *_i32(a,uint32(l0)+20)
if Z==x{b=x
goto a
}
a0=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
aa=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
a1=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
a2=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
a3=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
a4=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
a5=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
a6=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
c=Z
y:a7=int32(*_u8(a,uint32(c)+4))
if a7!=1{b=x
goto a
}
G= *(*int32)(unsafe.Add(a,_consts[32]))
y=0
q= *_i32(a,uint32(c)+36)
if q==y{r=y
goto i
}
H= *_i32(a,uint32(q)+16)
if G==H{goto z
}
if H&1!=0{goto A
}
ab=H
B:if ab!=0{r=y
goto i
}
a8= *_i32(a,uint32(q)+8)
a9=Fn15581(m,a8,G)
a=m.M
if a9==0{r=y
goto i
}
ac=1
ba= *_i32(a,uint32(q)+16)
if ba!=0{r=ac
goto i
}
*_i32(a,uint32(q)+16)=G
r=ac
i:ad=r
C:if ad==0{goto d
}
bb= *_i32(a,uint32(c)+8)
bc=Fn37990(m,bb,8507808)
a=m.M
if bc!=0{goto d
}
l=0
ae= *_i32(a,uint32(c)+32)
if ae==l{g=l
goto f
}
bd= *_i32(a,uint32(ae)+4)
if bd!=13{g=l
goto f
}
s= *_i32(a,uint32(c)+36)
if s==0{g=l
goto f
}
I= *_i32(a,uint32(s)+16)
J= *(*int32)(unsafe.Add(a,_consts[32]))
if I==J{goto D
}
if I&1!=0{goto E
}
af=I
F:if af!=0{g=l
goto f
}
be= *_i32(a,uint32(s)+8)
bf=Fn15581(m,be,J)
a=m.M
if bf==0{g=l
goto f
}
ag=1
bg= *_i32(a,uint32(s)+16)
if bg!=0{g=ag
goto f
}
*_i32(a,uint32(s)+16)=J
g=ag
f:ah=g
G:if ah!=0{goto H
}
ak=Fn15436(m,c,9065878)
a=m.M
bq=m.ExcPending
if bq!=0{goto l
}
if ak==0{goto d
}
al=ak
I:br= *_i32(a,uint32(al)+36)
if br!=0{goto d
}
bs= *_i32(a,uint32(c)+12)
h=bs
J:bt= *_i32(a,uint32(h)+4)
if bt!=1{goto k
}
K= *(*int32)(unsafe.Add(a,_consts[32]))
A=0
t= *_i32(a,uint32(h)+36)
if t==A{u=A
goto j
}
L= *_i32(a,uint32(t)+16)
if K==L{goto K
}
if L&1!=0{goto L
}
am=L
M:if am!=0{u=A
goto j
}
bu= *_i32(a,uint32(t)+8)
bv=Fn15581(m,bu,K)
a=m.M
if bv==0{u=A
goto j
}
an=1
bw= *_i32(a,uint32(t)+16)
if bw!=0{u=an
goto j
}
*_i32(a,uint32(t)+16)=K
u=an
j:ao=u
N:if ao==0{goto k
}
bx= *_i32(a,uint32(h)+8)
by=Fn37990(m,bx,9006922)
a=m.M
if by!=0{goto k
}
B=l0
O:ap=base.B2i32(B!=h)
if B==h{b=ap
goto a
}
aq= *_i32(a,uint32(B)+20)
if aq!=0{B=aq
goto O
}
b=ap
a:return b
m:P=1
goto p
n:N=0
goto o
q:return 0
r:T=1
goto u
s:R=0
goto t
v:U= *_i32(a,uint32(l0)+44)
if U==0{goto h
}
aA=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
V=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
aB=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
aC=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
aD=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
aE=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
aF=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
aG=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
w=U
P:d= *_i32(a,uint32(w)+8)
aH=int32(*_i8(a,uint32(d)))
if aH!=V{goto b
}
aI=int32(*_i8(a,uint32(d)+1))
if aI!=aG{goto b
}
aJ=int32(*_i8(a,uint32(d)+2))
if aJ!=aF{goto b
}
aK=int32(*_i8(a,uint32(d)+3))
if aK!=aE{goto b
}
aL=int32(*_i8(a,uint32(d)+4))
if aL!=aD{goto b
}
aM=int32(*_i8(a,uint32(d)+5))
if aM!=aC{goto b
}
aN=int32(*_i8(a,uint32(d)+6))
if aN!=aB{goto b
}
aO=int32(*_i8(a,uint32(d)+7))
if aO!=V{goto b
}
aP=int32(*_i8(a,uint32(d)+8))
if aP==aA{Y=w
goto w
}
b:W= *_i32(a,uint32(w)+24)
if W!=0{w=W
goto P
}
goto h
l:return 0
x:return 0
Q:b=x
goto a
d:as= *_i32(a,uint32(c)+20)
if as!=0{c=as
goto y
}
goto Q
z:ad=1
goto C
A:ab=0
goto B
D:ah=1
goto G
E:af=0
goto F
H:ai= *_i32(a,uint32(c)+44)
if ai==0{goto d
}
z=ai
R:e= *_i32(a,uint32(z)+8)
bh=int32(*_i8(a,uint32(e)))
if bh!=aa{goto c
}
bi=int32(*_i8(a,uint32(e)+1))
if bi!=a6{goto c
}
bj=int32(*_i8(a,uint32(e)+2))
if bj!=a5{goto c
}
bk=int32(*_i8(a,uint32(e)+3))
if bk!=a4{goto c
}
bl=int32(*_i8(a,uint32(e)+4))
if bl!=a3{goto c
}
bm=int32(*_i8(a,uint32(e)+5))
if bm!=a2{goto c
}
bn=int32(*_i8(a,uint32(e)+6))
if bn!=a1{goto c
}
bo=int32(*_i8(a,uint32(e)+7))
if bo!=aa{goto c
}
bp=int32(*_i8(a,uint32(e)+8))
if bp==a0{al=z
goto I
}
c:aj= *_i32(a,uint32(z)+24)
if aj!=0{z=aj
goto R
}
goto d
k:ar= *_i32(a,uint32(h)+24)
if ar!=0{h=ar
goto J
}
goto d
K:ao=1
goto N
L:am=0
goto M
}
func Fn2389(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,b,l,P,e,Q,f,c,R,S,g,T,v,U,n,o int32
var w,x,y,h,z,i,A,V,p,W,X,Y,B,Z,aa,q int32
var ab,ac,ad,ae,C,D,E,F,af,r,j,ag,ah,G,ai,aj int32
var s,ak,t,al,am,an,H,ao,u,ap,aq,ar,I,as,at,d int32
var au,av,aw,ax,J,ay,az,aA,aB,aC,K,aD,aE,L,aF,aG int32
var aH int32
var aI,aJ,N,k,aK,aL int64
_,_,_=av,ay,aA
O=m.G0
b=O-32
m.G0=b
*_i64(a,uint32(b)+24)=2
*_i64(a,uint32(b)+16)=0
l= *_i32(a,uint32(l0)+28)
if uint32(l-6)<=4294967292{goto l
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[41]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto m
}
p=c
n:if p==0{goto o
}
X= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,X+20,0,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=b+32
return
l:Fn11502(m,3,5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
e:B=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==9{goto p
}
q:C= *(*int32)(unsafe.Add(a,_consts[5]))
if C!=0{goto r
}
D=9
s:E=0
if C!=0{goto t
}
F=14
u:Fn11503(m,D,2,E,F,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
m:if c==0{goto e
}
S= *_i32(a,uint32(f))
g= *_i32(a,uint32(S)+16)
if g==c{goto e
}
T=int32(*_u8(a,uint32(c)+16))
if T&1!=0{goto v
}
y=g
w:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==c)
if h==c{i=z
goto f
}
if h!=0{y=h
goto w
}
i=z
f:A=i
x:if A!=0{goto e
}
V= *(*int32)(unsafe.Add(a,_consts[41]))
p=V
goto n
v:v= *_i32(a,uint32(g)+312)
if v==0{goto y
}
U= *_i32(a,uint32(g)+328)
n=U
o=v-1
z:w= *_i32(a,uint32(n))
x=base.B2i32(w==c)
if w==c{i=x
goto f
}
if o!=0{n=n+4
o=o-1
goto z
}
i=x
goto f
y:A=0
goto x
o:Fn11503(m,9,1,0,18,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
g:r=l0+80
j= *_i32(a,uint32(q)+20)
ag=int32(*_u8(a,uint32(l0)+88))
if ag==6{goto A
}
G=Fn11520(m,r,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if G!=0{s=G
goto h
}
Fn11503(m,9,3,0,4,r)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
p:aa= *(*int32)(unsafe.Add(a,_consts[42]))
q= *_i32(a,uint32(B))
ab= *_i32(a,uint32(q)+16)
if aa==ab{goto g
}
ac= *(*int32)(unsafe.Add(a,_consts[43]))
ad= *_i32(a,uint32(q)+16)
if ac==ad{goto g
}
Fn11510(m,2,8987137,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto q
r:D=1
goto s
t:F=E
goto u
h:ak= *_i32(a,uint32(s)+16)
if l==3{goto c
}
t=l0+96
al=int32(*_u8(a,uint32(l0)+104))
if al==4{goto B
}
am=Fn11526(m,t,b+24,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto i
}
H=0
Fn11503(m,9,4,H,H,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
A:ah= *_i32(a,uint32(r))
s=ah
goto h
c:at= *_i32(a,uint32(f))
d= *_i32(a,uint32(at-8))
if d==0{goto C
}
N= *_i64(a,uint32(b)+24)
if uint64(N-3)<=18446744073709551613{goto D
}
k= *_i64(a,uint32(b)+16)
J= *_i32(a,uint32(d)+uint32(_consts[44]))
if J!=0{goto j
}
if k!= -1{goto j
}
*_i64(a,uint32(b)+16)=0
d:aC=int32(*_u8(a,uint32(d)+uint32(_consts[45])))
if aC==1{goto E
}
aE=0
*_u16(a,uint32(d)+uint32(_consts[46]))=uint16(aE)
aL= *_i64(a,uint32(b)+16)
L=Fn2427(m,d,j,s+20,ak,base.I32_wrap_i64(N),aL)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if L==0{goto F
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(L)
goto b
i:if l!=5{goto c
}
u=l0+112
ap=int32(*_u8(a,uint32(l0)+120))
if ap==4{goto G
}
aq=Fn11526(m,u,b+16,5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto c
}
I=0
Fn11503(m,9,5,I,I,u)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
B:aI= *_i64(a,uint32(t))
*_i64(a,uint32(b)+24)=aI
goto i
G:aJ= *_i64(a,uint32(u))
*_i64(a,uint32(b)+16)=aJ
goto c
C:au= *(*int32)(unsafe.Add(a,_consts[47]))
av=Fn11970(m,au,9048492,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
D:Fn11511(m,4,9168283,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
j:if J==0{goto d
}
if k==0{goto d
}
if k== -1{goto H
}
aA=Fn11225(m,j,k,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto d
H:ay=Fn11225(m,j,0,2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aK= *_i64(a,uint32(j)+120)
*_i64(a,uint32(b)+16)=aK
goto d
E:K=0
Fn13876(m,K,8544709,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
F:aG=int32(*_u8(a,uint32(d)+148))
if aG!=0{goto I
}
k: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
I: *_i32(a,uint32(b))=d+148
Fn10898(m,0,2,8635152,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto k
goto k
}
func Fn2457(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,b,S,u,T,e,U,f,c,V,W,g,X,v,Y,j int32
var k,w,x,y,h,z,i,A,Z,l,aa,ab,ac,n,ad,ae int32
var af,B,ag,o,ah,ai,aj,C,ak,p,al,am,an,D,ao,q int32
var ap,aq,ar,E,as,at,au,av,aw,F,G,H,I,J,ax,r int32
var ay,K,d,s,az,aA,aB,aC,aD,L,t int32
var aE,aF,aG,aH,N,O,P,Q int64
R=m.G0
b=R-96
m.G0=b
S= *_i32(a,uint32(l0)+28)
if S!=5{goto l
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[48]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto m
}
l=c
n:if l==0{goto o
}
ab= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,ab+20,0,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+96
return
l:u=5
Fn11502(m,u,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
U=m.ExcPending
if U==0{goto b
}
a:return
d:n=l0- -64
ad=int32(*_u8(a,uint32(l0)+72))
if ad==4{goto p
}
ae=Fn11526(m,n,b+88,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto f
}
B=0
Fn11503(m,9,2,B,B,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
m:if c==0{goto d
}
W= *_i32(a,uint32(f))
g= *_i32(a,uint32(W)+16)
if g==c{goto d
}
X=int32(*_u8(a,uint32(c)+16))
if X&1!=0{goto q
}
y=g
r:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==c)
if h==c{i=z
goto e
}
if h!=0{y=h
goto r
}
i=z
e:A=i
s:if A!=0{goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[48]))
l=Z
goto n
q:v= *_i32(a,uint32(g)+312)
if v==0{goto t
}
Y= *_i32(a,uint32(g)+328)
j=Y
k=v-1
u:w= *_i32(a,uint32(j))
x=base.B2i32(w==c)
if w==c{i=x
goto e
}
if k!=0{j=j+4
k=k-1
goto u
}
i=x
goto e
t:A=0
goto s
o:Fn11503(m,9,1,0,18,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
f:o=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah==4{goto v
}
ai=Fn11526(m,o,b+80,3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto g
}
C=0
Fn11503(m,9,3,C,C,o)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
p:aE= *_i64(a,uint32(n))
*_i64(a,uint32(b)+88)=aE
goto f
g:p=l0+96
al=int32(*_u8(a,uint32(l0)+104))
if al==4{goto w
}
am=Fn11526(m,p,b+72,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto h
}
D=0
Fn11503(m,9,4,D,D,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
v:aF= *_i64(a,uint32(o))
*_i64(a,uint32(b)+80)=aF
goto g
h:q=l0+112
ap=int32(*_u8(a,uint32(l0)+120))
if ap==4{goto x
}
aq=Fn11526(m,q,b- -64,5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto i
}
E=0
Fn11503(m,9,5,E,E,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
w:aG= *_i64(a,uint32(p))
*_i64(a,uint32(b)+72)=aG
goto h
i:N= *_i64(a,uint32(b)+88)
if 256<=uint64(N){goto y
}
O= *_i64(a,uint32(b)+80)
if 256<=uint64(O){goto z
}
P= *_i64(a,uint32(b)+72)
if 256<=uint64(P){goto A
}
Q= *_i64(a,uint32(b)+64)
if 128<=uint64(Q){goto B
}
F=base.I32_wrap_i64(N)
G=base.I32_wrap_i64(O)
H=base.I32_wrap_i64(P)
I=base.I32_wrap_i64(Q)
J=0
ax= *_i32(a,uint32(f))
r= *_i32(a,uint32(ax-8))
ay= *_i32(a,uint32(r)+uint32(_consts[49]))
if ay==J{goto C
}
t=G<<8+F<<16+H+I<<24
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
goto b
x:aH= *_i64(a,uint32(q))
*_i64(a,uint32(b)+64)=aH
goto i
y: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
A: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
B: *_i32(a,uint32(b)+48)=127
Fn11511(m,5,9528008,b+48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
C:K= *_i32(a,uint32(r)+12)
if 0<K{goto D
}
k:t= -1
goto j
D:d=r+6200
s=J
E:az= *_i32(a,uint32(d-3112))
if az!=0{goto c
}
aA= *_i32(a,uint32(d-6184))
if aA!=F{goto c
}
aB= *_i32(a,uint32(d-5160))
if aB!=G{goto c
}
aC= *_i32(a,uint32(d-4136))
if aC!=H{goto c
}
aD= *_i32(a,uint32(d))
if aD==I{t=s
goto j
}
c:L=s+1
if K!=L{d=d+4
s=L
goto E
}
goto k
goto k
}
func Fn2464(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,R,S,T,j,F,U,G,V,u,W,X,H,I,Y,J int32
var K,L,N,Z,c,O,aa,ab,f,b,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,ar,v,as,at,k,au,av int32
var aw,ax,ay,az,l,aA,w,aB,n,aC,x,aD,o,aE,y,aF int32
var p,aG,z,aH,q,aI,A,aJ,r,aK,B,aL,s,aM,C,aN int32
var aO,t,aP,D,aQ,g,h,i,aR,d,e,aS,aT,P,aU,aV int32
var aW,aX,aY,Q,aZ int32
var a0,a1 int64
_,_=aw,aW
E=0
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
j=T-16
m.G0=j
F=1
U= *_i32(a,uint32(l0)+28)
if U!=F{goto j
}
u=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W==6{goto k
}
H=1
I=Fn11520(m,u,H)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if I!=0{c=I
goto f
}
J=u
K=9
L=H
N=4
l:Fn11503(m,K,L,0,N,J)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:m.G0=j+16
return
i:base.Wasm_trap_unreachable()
for{}
f:O= *_i32(a,uint32(c)+16)
if O<0{goto m
}
f=O
n:if uint32(f)<12{goto g
}
b=c+20
ac=int32(*_u16(a,uint32(c)+20))
ad=int32(*_u8(a,uint32(c+22)))
if ac^25703|(ad^50)!=0{goto o
}
q=Fn2629(m,f,b,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if q==0{goto b
}
A=Fn2589(m,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if A!=0{d=q
e=A
goto c
}
g=q
h=A
i=9405331
d: *_i32(a,uint32(j))=i
Fn10898(m,0,2,8526416,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=g
e=h
c:aS= *_i32(a,uint32(d)+24)
m.T0[aS].(func(*base.Module,int32))(m,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if e!=0{goto p
}
b:P=0
Fn10898(m,P,2,9149033,P)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
j:G=1
Fn11502(m,G,G)
a=m.M
V=m.ExcPending
if V==0{J=E
K=F
L=E
N=0
goto l
}
a:return
k:X= *_i32(a,uint32(u))
c=X
goto f
m:Fn11511(m,1,8841766,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(c)+16)
f=ab
goto n
g:Q=0
Fn10898(m,Q,2,8526360,Q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
p:aV= *(*int32)(unsafe.Add(a,_consts[48]))
aW=Fn11547(m,l1,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l1))
*_i32(a,uint32(aY-8))=e
goto e
q:aO= *_i32(a,uint32(c)+16)
t=Fn2629(m,aO,b,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if t==0{goto b
}
D=Fn2571(m,t)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if D!=0{d=t
e=D
goto c
}
g=t
h=D
i=9285518
goto d
r:s=Fn2629(m,f,b,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if s==0{goto b
}
C=Fn2704(m,s)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if C!=0{d=s
e=C
goto c
}
g=s
h=C
i=9240325
goto d
s:r=Fn2629(m,f,b,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if r==0{goto b
}
B=Fn2577(m,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if B!=0{d=r
e=B
goto c
}
g=r
h=B
i=9238582
goto d
o:ae=int32(*_u16(a,uint32(b)))
af=int32(*(*uint16)(unsafe.Add(a,_consts[50])))
ag=int32(*_u8(a,uint32(c+22)))
ah=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if ae^af|(ag^ah)!=0{goto t
}
n=Fn2629(m,f,b,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if n==0{goto b
}
x=Fn2669(m,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if x!=0{d=n
e=x
goto c
}
g=n
h=x
i=9283469
goto d
u:p=Fn2629(m,f,b,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if p==0{goto b
}
z=Fn2596(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if z!=0{d=p
e=z
goto c
}
g=p
h=z
i=9285569
goto d
v:o=Fn2629(m,f,b,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if o==0{goto b
}
y=Fn2678(m,o)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if y!=0{d=o
e=y
goto c
}
g=o
h=y
i=9278395
goto d
t:a0= *_i64(a,uint32(b))
a1= *(*int64)(unsafe.Add(a,_consts[52]))
if a0==a1{goto v
}
ai=int32(*_u16(a,uint32(b)))
aj=int32(*(*uint16)(unsafe.Add(a,_consts[53])))
ak=int32(*_u8(a,uint32(c+22)))
al=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if ai^aj|(ak^al)==0{goto u
}
am=int32(*_u16(a,uint32(b)))
an=int32(*(*uint16)(unsafe.Add(a,_consts[55])))
if am==an{goto s
}
ao= *_i32(a,uint32(b))
ap= *(*int32)(unsafe.Add(a,_consts[56]))
if ao==ap{goto w
}
x:v=Fn11147(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if v!=0{goto y
}
h:ay=int32(*_u8(a,uint32(b)))
if ay!=0{goto g
}
az= *_i32(a,uint32(c)+16)
l=Fn2629(m,az,b,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if l==0{goto b
}
w=Fn2700(m,l)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if w!=0{d=l
e=w
goto c
}
g=l
h=w
i=9238581
goto d
w:aq= *_i32(a,uint32(c)+28)
ar= *(*int32)(unsafe.Add(a,_consts[57]))
if aq==ar{goto r
}
goto x
y:at=m.G0
k=at-80
m.G0=k
*_i32(a,uint32(k)+12)=v
au=Fn9068(m,k+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
m.G0=k+80
aw=Fn11207(m,v,3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if au==0{goto q
}
goto h
goto h
}
func Fn2962(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dl,dm,am int64
var t,v,y,z,k,l,c,an,A,ao,B,ap,C,aq,D,ar int32
var E,as,F,at,G,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,H,aR,aS,aT int32
var n,o,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var I,J,a8,d,e,a9,ba,bb,bc,bd,f,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var K,bz,bA,L,bB,bC,N,bD,bE,O,bF,bG,P,bH,bI,bJ int32
var Q,R,bK,S,bL,bM,bN,bO,w,u,x,p,T,j,q,b int32
var bP,U,bQ,V,bR,W,bS,X,bT,Y,bU,Z,bV,aa,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,ab,cj,ck,cl,r,s,cm,cn,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,cy,cz,ac,ad,cA,g,h,cB,cC int32
var cD,cE,cF,i,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,cY,cZ,c0,ae,c1,c2,af,c3,c4,ag int32
var c5,c6,ah,c7,c8,ai,c9,da,db,aj,ak,dc,al,dd,de,df int32
var dg,dh,di,dj,dk int32
dl=int64(*_u32(a,uint32(l0)+68))
dm=int64(*_u32(a,uint32(l0)+64))
am=32
*_i64(a,uint32(l0)+64)=base.I64_rotr(dl|dm<<(uint(am)%64)+base.I64_extend_i32_u(l2)<<3,am)
t=int32(*_u8(a,uint32(l0)+72))
v=l2+t
if uint32(v)<=31{goto a
}
if t==0{goto b
}
y=32-t
if y!=0{goto c
}
d:z= *_i32(a,uint32(l0)+73)
k=16
l= -16711936
c=8
an=int32(uint32((z^base.I32_rotr(z,k))&l)>>(uint(c)%32))^base.I32_rotr(z,c)
*_i32(a,uint32(l0)+32)=an
A= *_i32(a,uint32(l0)+77)
ao=int32(uint32((A^base.I32_rotr(A,k))&l)>>(uint(c)%32))^base.I32_rotr(A,c)
*_i32(a,uint32(l0)+36)=ao
B= *_i32(a,uint32(l0)+81)
ap=int32(uint32((B^base.I32_rotr(B,k))&l)>>(uint(c)%32))^base.I32_rotr(B,c)
*_i32(a,uint32(l0)+40)=ap
C= *_i32(a,uint32(l0)+85)
aq=int32(uint32((C^base.I32_rotr(C,k))&l)>>(uint(c)%32))^base.I32_rotr(C,c)
*_i32(a,uint32(l0)+44)=aq
D= *_i32(a,uint32(l0)+89)
ar=int32(uint32((D^base.I32_rotr(D,k))&l)>>(uint(c)%32))^base.I32_rotr(D,c)
*_i32(a,uint32(l0)+48)=ar
E= *_i32(a,uint32(l0)+93)
as=int32(uint32((E^base.I32_rotr(E,k))&l)>>(uint(c)%32))^base.I32_rotr(E,c)
*_i32(a,uint32(l0)+52)=as
F= *_i32(a,uint32(l0)+97)
at=int32(uint32((F^base.I32_rotr(F,k))&l)>>(uint(c)%32))^base.I32_rotr(F,c)
*_i32(a,uint32(l0)+56)=at
G= *_i32(a,uint32(l0)+101)
au=int32(uint32((G^base.I32_rotr(G,k))&l)>>(uint(c)%32))^base.I32_rotr(G,c)
*_i32(a,uint32(l0)+60)=au
av= *_i32(a,uint32(l0)+28)
aw= *_i32(a,uint32(l0)+24)
ax= *_i32(a,uint32(l0)+20)
ay= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(l0)+8)
aB= *_i32(a,uint32(l0)+4)
aC= *_i32(a,uint32(l0))
aD=at
aE=as
aF=ar
aG=aq
aH=ap
aI=ao
aJ=an
aK=av
aL=aw
aM=ax
aN=ay
aO=az
aP=aA
aQ=au
H=0
aR=aC
aS=aB
e:aT=H<<11
n=aT+21280016
o=aT+21278992
aU=aD
aV=aE
aW=aF
aX=aG
aY=aH
aZ=aI
a0=aJ
a1=aK
a2=aL
a3=aM
a4=aN
a5=aO
a6=aP
a7=aQ
I=aR
J= -16
a8=aS
f:d=255
e=2
a9= *_i32(a,uint32(o+I&d<<(uint(e)%32)))
ba=a9^a8
bb= *_i32(a,uint32(o+ba&d<<(uint(e)%32)))
bc=bb^a6
bd= *_i32(a,uint32(n+bc&d<<(uint(e)%32)))
f= *_i32(a,uint32(J)+uint32(_consts[58]))
be=base.I32_rotr(bd^ba,f)
bf=bd^a5
bg= *_i32(a,uint32(n+bf&d<<(uint(e)%32)))
bh=base.I32_rotr(bg^bc,f)
bi=bg^a4
bj= *_i32(a,uint32(o+bi&d<<(uint(e)%32)))
bk=base.I32_rotr(bj^bf,f)
bl=bj^a3
bm= *_i32(a,uint32(o+bl&d<<(uint(e)%32)))
bn=base.I32_rotr(bm^bi,f)
bo=bm^a2
bp= *_i32(a,uint32(n+bo&d<<(uint(e)%32)))
bq=base.I32_rotr(bp^bl,f)
br=bp^a1
bs= *_i32(a,uint32(n+br&d<<(uint(e)%32)))
bt=base.I32_rotr(bs^bo,f)
bu=bs^a0
bv= *_i32(a,uint32(o+bu&d<<(uint(e)%32)))
bw=base.I32_rotr(bv^br,f)
bx=bv^aZ
by= *_i32(a,uint32(o+bx&d<<(uint(e)%32)))
K=base.I32_rotr(by^bu,f)
bz=by^aY
bA= *_i32(a,uint32(n+bz&d<<(uint(e)%32)))
L=base.I32_rotr(bA^bx,f)
bB=bA^aX
bC= *_i32(a,uint32(n+bB&d<<(uint(e)%32)))
N=base.I32_rotr(bC^bz,f)
bD=bC^aW
bE= *_i32(a,uint32(o+bD&d<<(uint(e)%32)))
O=base.I32_rotr(bE^bB,f)
bF=bE^aV
bG= *_i32(a,uint32(o+bF&d<<(uint(e)%32)))
P=base.I32_rotr(bG^bD,f)
bH=bG^aU
bI= *_i32(a,uint32(n+bH&d<<(uint(e)%32)))
bJ=a9^a7^bI
Q=base.I32_rotr(bJ,f)
R=base.I32_rotr(bF^bI,f)
bK= *_i32(a,uint32(n+bJ&d<<(uint(e)%32)))
S=base.I32_rotr(bK^bH,f)
bL=base.I32_rotr(I^bb^bK,f)
bM=J+4
if bM!=0{aU=S
aV=R
aW=P
aX=O
aY=N
aZ=L
a0=K
a1=bw
a2=bt
a3=bq
a4=bn
a5=bk
a6=bh
a7=Q
I=bL
J=bM
a8=be
goto f
}
bN=H+1
if bN!=8{aD=S
aE=R
aF=P
aG=O
aH=N
aI=L
aJ=K
aK=bw
aL=bt
aM=bq
aN=bn
aO=bk
aP=bh
aQ=Q
H=bN
aR=bL
aS=be
goto e
}
*_i32(a,uint32(l0)+28)=K^av
*_i32(a,uint32(l0)+24)=L^aw
*_i32(a,uint32(l0)+20)=N^ax
*_i32(a,uint32(l0)+16)=O^ay
*_i32(a,uint32(l0)+12)=P^az
*_i32(a,uint32(l0)+8)=R^aA
*_i32(a,uint32(l0)+4)=S^aB
*_i32(a,uint32(l0))=Q^aC
bO=32
base.MemoryFill(m,l0+bO,int32(0),bO)
w=y
g:u=v&31
if uint32(w+32)<=uint32(l2){goto h
}
dh=w
i:di=l0+73
if u!=0{goto j
}
k:dj=32-u
if dj!=0{goto l
}
m:dk=u
n: *_u8(a,uint32(l0)+72)=uint8(dk)
return
a:if l2==0{dk=v
goto n
}
base.MemoryCopy(m,l0+t+73,l1,l2)
*_u8(a,uint32(l0)+72)=uint8(v)
return
b:w=0
goto g
c:base.MemoryCopy(m,l0+73+t,l1,y)
goto d
h:x=w
o:p=l1+x
T= *_i32(a,uint32(p))
j=16
q= -16711936
b=8
bP=int32(uint32((T^base.I32_rotr(T,j))&q)>>(uint(b)%32))^base.I32_rotr(T,b)
*_i32(a,uint32(l0)+32)=bP
U= *_i32(a,uint32(p+4))
bQ=int32(uint32((U^base.I32_rotr(U,j))&q)>>(uint(b)%32))^base.I32_rotr(U,b)
*_i32(a,uint32(l0)+36)=bQ
V= *_i32(a,uint32(p+b))
bR=int32(uint32((V^base.I32_rotr(V,j))&q)>>(uint(b)%32))^base.I32_rotr(V,b)
*_i32(a,uint32(l0)+40)=bR
W= *_i32(a,uint32(p+12))
bS=int32(uint32((W^base.I32_rotr(W,j))&q)>>(uint(b)%32))^base.I32_rotr(W,b)
*_i32(a,uint32(l0)+44)=bS
X= *_i32(a,uint32(p+j))
bT=int32(uint32((X^base.I32_rotr(X,j))&q)>>(uint(b)%32))^base.I32_rotr(X,b)
*_i32(a,uint32(l0)+48)=bT
Y= *_i32(a,uint32(p+20))
bU=int32(uint32((Y^base.I32_rotr(Y,j))&q)>>(uint(b)%32))^base.I32_rotr(Y,b)
*_i32(a,uint32(l0)+52)=bU
Z= *_i32(a,uint32(p+24))
bV=int32(uint32((Z^base.I32_rotr(Z,j))&q)>>(uint(b)%32))^base.I32_rotr(Z,b)
*_i32(a,uint32(l0)+56)=bV
aa= *_i32(a,uint32(p+28))
bW=int32(uint32((aa^base.I32_rotr(aa,j))&q)>>(uint(b)%32))^base.I32_rotr(aa,b)
*_i32(a,uint32(l0)+60)=bW
bX= *_i32(a,uint32(l0)+28)
bY= *_i32(a,uint32(l0)+24)
bZ= *_i32(a,uint32(l0)+20)
b0= *_i32(a,uint32(l0)+16)
b1= *_i32(a,uint32(l0)+12)
b2= *_i32(a,uint32(l0)+8)
b3= *_i32(a,uint32(l0)+4)
b4= *_i32(a,uint32(l0))
b5=bV
b6=bU
b7=bT
b8=bS
b9=bR
ca=bQ
cb=bP
cc=bX
cd=bY
ce=bZ
cf=b0
cg=b1
ch=b2
ci=bW
ab=0
cj=b4
ck=b3
p:cl=ab<<11
r=cl+21280016
s=cl+21278992
cm=b5
cn=b6
co=b7
cp=b8
cq=b9
cr=ca
cs=cb
ct=cc
cu=cd
cv=ce
cw=cf
cx=cg
cy=ch
cz=ci
ac=cj
ad= -16
cA=ck
q:g=255
h=2
cB= *_i32(a,uint32(s+ac&g<<(uint(h)%32)))
cC=cB^cA
cD= *_i32(a,uint32(s+cC&g<<(uint(h)%32)))
cE=cD^cy
cF= *_i32(a,uint32(r+cE&g<<(uint(h)%32)))
i= *_i32(a,uint32(ad)+uint32(_consts[58]))
cG=base.I32_rotr(cF^cC,i)
cH=cF^cx
cI= *_i32(a,uint32(r+cH&g<<(uint(h)%32)))
cJ=base.I32_rotr(cI^cE,i)
cK=cI^cw
cL= *_i32(a,uint32(s+cK&g<<(uint(h)%32)))
cM=base.I32_rotr(cL^cH,i)
cN=cL^cv
cO= *_i32(a,uint32(s+cN&g<<(uint(h)%32)))
cP=base.I32_rotr(cO^cK,i)
cQ=cO^cu
cR= *_i32(a,uint32(r+cQ&g<<(uint(h)%32)))
cS=base.I32_rotr(cR^cN,i)
cT=cR^ct
cU= *_i32(a,uint32(r+cT&g<<(uint(h)%32)))
cV=base.I32_rotr(cU^cQ,i)
cW=cU^cs
cX= *_i32(a,uint32(s+cW&g<<(uint(h)%32)))
cY=base.I32_rotr(cX^cT,i)
cZ=cX^cr
c0= *_i32(a,uint32(s+cZ&g<<(uint(h)%32)))
ae=base.I32_rotr(c0^cW,i)
c1=c0^cq
c2= *_i32(a,uint32(r+c1&g<<(uint(h)%32)))
af=base.I32_rotr(c2^cZ,i)
c3=c2^cp
c4= *_i32(a,uint32(r+c3&g<<(uint(h)%32)))
ag=base.I32_rotr(c4^c1,i)
c5=c4^co
c6= *_i32(a,uint32(s+c5&g<<(uint(h)%32)))
ah=base.I32_rotr(c6^c3,i)
c7=c6^cn
c8= *_i32(a,uint32(s+c7&g<<(uint(h)%32)))
ai=base.I32_rotr(c8^c5,i)
c9=c8^cm
da= *_i32(a,uint32(r+c9&g<<(uint(h)%32)))
db=cB^cz^da
aj=base.I32_rotr(db,i)
ak=base.I32_rotr(c7^da,i)
dc= *_i32(a,uint32(r+db&g<<(uint(h)%32)))
al=base.I32_rotr(dc^c9,i)
dd=base.I32_rotr(ac^cD^dc,i)
de=ad+4
if de!=0{cm=al
cn=ak
co=ai
cp=ah
cq=ag
cr=af
cs=ae
ct=cY
cu=cV
cv=cS
cw=cP
cx=cM
cy=cJ
cz=aj
ac=dd
ad=de
cA=cG
goto q
}
df=ab+1
if df!=8{b5=al
b6=ak
b7=ai
b8=ah
b9=ag
ca=af
cb=ae
cc=cY
cd=cV
ce=cS
cf=cP
cg=cM
ch=cJ
ci=aj
ab=df
cj=dd
ck=cG
goto p
}
*_i32(a,uint32(l0)+28)=ae^bX
*_i32(a,uint32(l0)+24)=af^bY
*_i32(a,uint32(l0)+20)=ag^bZ
*_i32(a,uint32(l0)+16)=ah^b0
*_i32(a,uint32(l0)+12)=ai^b1
*_i32(a,uint32(l0)+8)=ak^b2
*_i32(a,uint32(l0)+4)=al^b3
*_i32(a,uint32(l0))=aj^b4
base.MemoryFill(m,l0+32,int32(0),int32(32))
dg=x+32
if uint32(x- -64)<=uint32(l2){x=dg
goto o
}
dh=dg
goto i
j:base.MemoryCopy(m,di,l1+dh,u)
goto k
l:base.MemoryFill(m,di+u,int32(0),dj)
goto m
}
func Fn3232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,ap,b,c,aq,ar,as,at,au,u,N,O,o,av,P,aw int32
var v,Q,ax,ay,az,aA,w,R,aB,aC,aD,aE,aF,S,T,f int32
var U,aG,j,x,V,aH,aI,p,W,X,Y,Z,C,aa,aJ,aK int32
var aL,aM,aN,aO,i,aP,d,aQ,e,D,aR,y,aS,aT,aU,aV int32
var aW,l,z,ab,aX,aY,ac,ad,q,aZ,r,E,a0,a1,h,a2 int32
var F,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,ae,bf,bg int32
var bh,af,ag,g,ah,bi,k,A,ai,bj,bk,s,aj,ak,al,am int32
var G,an,bl,bm,bn,bo,n int32
var B,bp,bq,H,I,J,K,t,ao float64
_=bg
L=0
B=float64(0)
ap=m.G0
b=ap-16
m.G0=b
*_i32(a,uint32(b)+12)=L
*_i32(a,uint32(b)+8)=L
c=l0+4
Fn3088(m,b+12,b+8,l1,l2,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[59]))=ar
as= *_i32(a,uint32(l0)+4)
if 0<as{goto q
}
if l3==0{goto c
}
au=m.G0
u=au-16
m.G0=u
N=1
O= *_i32(a,uint32(l3))
if O<0{v=N
goto d
}
if uint32(l2)<uint32(O){v=N
goto d
}
o=0
*_i32(a,uint32(c))=o
av= *_i32(a,uint32(l3))
Fn35785(m,o,o,u+12,l1,av,c)
a=m.M
P= *_i32(a,uint32(c))
if base.B2i32(P!=15)&base.B2i32(o<P)!=0{v=o
goto d
}
*_i32(a,uint32(c))=0
aw= *_i32(a,uint32(u)+12)
*_i32(a,uint32(l3))=aw
v=1
d:m.G0=u+16
if v!=0{goto c
}
Q= *_i32(a,uint32(b)+12)
if Q!=0{goto r
}
s:ay= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[59]))=ay
az= *_i32(a,uint32(c))
if az<=0{goto c
}
Fn3104(m,l0,8507228)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
n=2
b: *_i32(a,uint32(l5)+8)=n
m.G0=b+16
return
a:return
q:Fn3104(m,l0,9383014)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
n=2
goto b
c:w= *_i32(a,uint32(l0)+8)
if l4!=0{goto t
}
aO= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(b)+8)
aP=m.G0
d=aP-96
m.G0=d
aQ= *_i32(a,uint32(c))
if aQ<=0{goto u
}
J=B
v:m.G0=d+96
if l3!=0{goto w
}
x:an= *_i32(a,uint32(b)+12)
if an==0{K=J
goto h
}
Fn11415(m,an)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
K=J
h:bm= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[59]))=bm
bn= *_i32(a,uint32(c))
if 0<bn{goto y
}
t=base.F64_div(K,float64(1000))
if base.F64_gt(base.F64_abs(t),float64(9.223372036854776e+18))!=0{goto z
}
*_i64(a,uint32(l5))=base.I64_trunc_sat_f64_s(t)
n=4
goto b
r:Fn11415(m,Q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto s
t:R=Fn33817(m,w)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+8)
aD= *_i32(a,uint32(b)+12)
aE= *_i32(a,uint32(b)+8)
Fn33815(m,aC,R,aD,aE,l3,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if l3!=0{goto A
}
B:aa= *_i32(a,uint32(b)+12)
if aa!=0{goto C
}
D:aK= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[59]))=aK
aL= *_i32(a,uint32(c))
if aL<=0{goto E
}
Fn3104(m,l0,9062122)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
n=2
goto b
A:S= *_i32(a,uint32(b)+12)
T= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(l3))
U=0
aG=m.G0
j=aG-16
m.G0=j
*_i32(a,uint32(j)+8)=U
if f<U{C=f
goto i
}
if T<f{C=f
goto i
}
x=0
if f==x{p=x
goto e
}
if T<=f{p=f
goto e
}
V=S+f<<1
aH=int32(*_u16(a,uint32(V-2)))
if aH&64512!=55296{p=f
goto e
}
aI=int32(*_u16(a,uint32(V)))
p=f-base.B2i32(aI&64512==56320)
e:Fn35787(m,x,x,j+12,S,p,j+8)
a=m.M
W= *_i32(a,uint32(j)+12)
X= *_i32(a,uint32(j)+8)
if 0<X{goto F
}
Y=W
G:if X!=15{goto H
}
Z=W
I:C=Z
i:m.G0=j+16
*_i32(a,uint32(l3))=C
goto B
F:Y=p
goto G
H:Z=Y
goto I
C:Fn11415(m,aa)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto D
E:bp=Fn33792(m,R,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
K=bp
goto h
u: *_i32(a,uint32(d)+28)=aO
e=d+32
D=base.B2i32(i== -1)
aR=8
*_u16(a,uint32(e)+4)=uint16(aR)
*_i32(a,uint32(e))=26254004
y= *_i32(a,uint32(d+28))
if y==0{goto J
}
if i< -1{goto f
}
if base.B2i32(D==0)&base.B2i32(i== -1)!=0{goto f
}
if D==0{goto j
}
if i== -1{goto j
}
aT=int32(*_u16(a,uint32(y+i<<1)))
if aT!=0{goto f
}
l=i
z=8
k:if l<=1023{goto K
}
*_i32(a,uint32(e)+8)=l
ab=z| -32
L: *_i32(a,uint32(e)+16)=y
*_u16(a,uint32(e)+4)=uint16(ab)
*_i32(a,uint32(e)+12)=l+base.B2i32(D!=0)
l:aX= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+12)=aX
*_i32(a,uint32(d)+24)= -1
*_i32(a,uint32(d)+16)=25935596
if l3!=0{goto M
}
ac=0
N: *_i32(a,uint32(d)+20)=ac
ad=16
q=d+ad
aZ=m.G0
r=aZ-ad
m.G0=r
E= *_i32(a,uint32(w)+76)
if E==0{I=B
goto m
}
a0= *_i32(a,uint32(E))
a1= *_i32(a,uint32(a0)+12)
h=m.T0[a1].(func(*base.Module,int32)int32)(m,E)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if h==0{I=B
goto m
}
F= *_i32(a,uint32(q)+4)
base.MemoryFill(m,h+4,int32(0),int32(120))
a3=2
*_u8(a,uint32(h)+124)=uint8(a3)
a4=int32(*_u8(a,uint32(h)+140))
a5=a4&240
*_u8(a,uint32(h)+140)=uint8(a5)
a6= *_i32(a,uint32(w))
a7= *_i32(a,uint32(a6)+44)
m.T0[a7].(func(*base.Module,int32,int32,int32,int32))(m,w,e,h,q)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(q)+4)
if F==a9{H=B
goto n
}
*_i32(a,uint32(r)+12)=0
bq=Fn31681(m,h,r+12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(r)+12)
if bb<=0{H=bq
goto n
}
*_i32(a,uint32(q)+8)=F
*_i32(a,uint32(q)+4)=F
H=float64(0)
n:bc= *_i32(a,uint32(h))
bd= *_i32(a,uint32(bc)+4)
m.T0[bd].(func(*base.Module,int32))(m,h)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
I=H
m:m.G0=r+16
ae= *_i32(a,uint32(d)+24)
if ae== -1{goto O
}
if l3!=0{goto P
}
Q: *_i32(a,uint32(c))=9
o:bg=Fn35521(m,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
J=I
goto v
J:aS=2
*_u16(a,uint32(e)+4)=uint16(aS)
goto l
j:if i!= -1{l=i
z=8
goto k
}
aV=Fn35766(m,y)
a=m.M
aW=int32(*_u16(a,uint32(e)+4))
l=aV
z=aW
goto k
f:aU=1
*_u16(a,uint32(e)+4)=uint16(aU)
*_i64(a,uint32(e)+12)=0
goto l
K:ab=z&31|l<<5
goto L
M:aY= *_i32(a,uint32(l3))
ac=aY
goto N
O:if l3==0{goto o
}
bf= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l3))=bf
goto o
P: *_i32(a,uint32(l3))=ae
goto Q
w:af= *_i32(a,uint32(b)+12)
ag= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(l3))
ah=0
bi=m.G0
k=bi-16
m.G0=k
*_i32(a,uint32(k)+8)=ah
if g<ah{G=g
goto p
}
if ag<g{G=g
goto p
}
A=0
if g==A{s=A
goto g
}
if ag<=g{s=g
goto g
}
ai=af+g<<1
bj=int32(*_u16(a,uint32(ai-2)))
if bj&64512!=55296{s=g
goto g
}
bk=int32(*_u16(a,uint32(ai)))
s=g-base.B2i32(bk&64512==56320)
g:Fn35787(m,A,A,k+12,af,s,k+8)
a=m.M
aj= *_i32(a,uint32(k)+12)
ak= *_i32(a,uint32(k)+8)
if 0<ak{goto R
}
al=aj
S:if ak!=15{goto T
}
am=aj
U:G=am
p:m.G0=k+16
*_i32(a,uint32(l3))=G
goto x
R:al=s
goto S
T:am=al
goto U
y:Fn3104(m,l0,9062146)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
n=2
goto b
z:if base.F64_lt(t,float64(0))!=0{goto V
}
ao=base.F64_floor(t)
W: *_f64(a,uint32(l5))=ao
n=5
goto b
V:ao=base.F64_ceil(t)
goto W
}
func Fn3335(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,h,i,j,D,c,E,F,G,k,H,q,I,J int32
var r,s,d,e,l,n,o,p,t,u,v,K,w,L,f,x int32
var N,O,y,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,g,ak,z,al int32
var am,an,ao,ap,aq,A int64
B=m.G0
b=B-112
m.G0=b
Fn3096(m,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=int32(*_u8(a,uint32(l0)+24))
if h==8{goto g
}
i=0
h: *_i32(a,uint32(b)+60)=i
j= *_i32(a,uint32(l0)+28)
D=base.B2i32(h!=8)
c=j-D
if h!=8{k=j
goto e
}
if c<3{k=j
goto e
}
Fn13870(m,8192,9088396,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[5]))
if F!=0{goto b
}
G= *_i32(a,uint32(l0)+28)
k=G
e: *_i32(a,uint32(b+32))=b+80
*_i32(a,uint32(b+36))=b+88
*_i32(a,uint32(b+40))=b+96
*_i32(a,uint32(b+44))=b+104
H= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+20)=H
q=b- -64
*_i32(a,uint32(b)+28)=q|8
*_i32(a,uint32(b)+16)=b+60
*_i32(a,uint32(b)+24)=q
I=Fn11539(m,k,i,8794526,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto b
}
if c<=0{goto f
}
r=c&3
s=0
if 4<=uint32(c){goto i
}
n=s
j:o=b- -64+n<<3
p=n
t=r
k:aq= *_i64(a,uint32(o))
if uint64(aq-2147483648)<18446744069414584320{g=p
goto c
}
u=1
v=t-u
if v!=0{o=o+8
p=p+u
t=v
goto k
}
f:K= *_i32(a,uint32(b)+60)
w= *_i32(a,uint32(K))
Fn3096(m,w-16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f= *_i32(a,uint32(w-8))
if f==0{goto l
}
switch c-2{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
default:}
ad= *_i32(a,uint32(b)+64)
ae= *_i32(a,uint32(b)+72)
af= *_i32(a,uint32(b)+80)
ag= *_i32(a,uint32(b)+88)
ah= *_i32(a,uint32(b)+96)
ai= *_i32(a,uint32(b)+104)
Fn31691(m,f,ad,ae,af,ag,ah,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+112
return
a:return
g:i=l0+16
goto h
c:ak=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b))=9223372034707292160
if ak==8{goto q
}
z=2
r:Fn11511(m,z+g,9101494,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
s:g=e+2
goto c
t:g=e+3
goto c
i:d=b- -64
e=s
u:am= *_i64(a,uint32(d))
if uint64(am-2147483648)<18446744069414584320{g=e
goto c
}
an= *_i64(a,uint32(d+8))
if uint64(an-2147483648)<18446744069414584320{goto v
}
ao= *_i64(a,uint32(d+16))
if uint64(ao-2147483648)<18446744069414584320{goto s
}
ap= *_i64(a,uint32(d+24))
if uint64(ap-2147483648)<18446744069414584320{goto t
}
l=e+4
if c&2147483644!=l{d=d+32
e=l
goto u
}
if r==0{goto f
}
n=l
goto j
v:g=e+1
goto c
l:x=0
Fn13876(m,x,8684739,x)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
p:X= *_i32(a,uint32(b)+64)
Y= *_i32(a,uint32(b)+72)
Z= *_i32(a,uint32(b)+80)
aa= *_i32(a,uint32(b)+88)
ab= *_i32(a,uint32(b)+96)
Fn31690(m,f,X,Y,Z,aa,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto d
o:Fn13879(m,8552983,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
n:S= *_i32(a,uint32(b)+64)
T= *_i32(a,uint32(b)+72)
U= *_i32(a,uint32(b)+80)
Fn31689(m,f,S,T,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
m:A= *_i64(a,uint32(b)+64)
if 24<=uint64(A){goto w
}
Q= *_i32(a,uint32(b)+72)
Fn31688(m,f,base.I32_wrap_i64(A),Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
w:O=int32(*_u8(a,uint32(l0)+24))
if O==8{goto x
}
y=2
y:Fn11511(m,y,9015892,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
x:y=1
goto y
q:z=1
goto r
}
func Fn3721(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,b,J,K,L,N,O,P,h,n,o,Q,R,p,q,S int32
var d,c,r,s,t,i,T,f,U,V,u,W,v,X,Y,w int32
var Z,x,aa,j,ab,ac,ad,ae,y,af,ag,e,ah,ai,z,aj int32
var A,ak,al,k,am,B,C,D,an,ao,E,ap,aq,ar,g,as int32
var at,au,av,aw,F,G,l,ax,H,ay int32
_=at
I=m.G0
b=I-96
m.G0=b
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+36))=b+52
*_i32(a,uint32(b+32))=b+59
*_i32(a,uint32(b+28))=b+60
*_i32(a,uint32(b+24))=b+72
*_i32(a,uint32(b+20))=b- -64
*_i32(a,uint32(b+16))=b+76
*_i32(a,uint32(b)+52)=0
K= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b)+12)=b+68
*_i32(a,uint32(b)+8)=b+80
*_i32(a,uint32(b))=b+92
L=Fn11538(m,J,9600775,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto b
}
O= *_i32(a,uint32(b)+92)
P= *_i32(a,uint32(O))
h=P-24
n= *_i32(a,uint32(h))
if n==0{goto h
}
R= *_i32(a,uint32(b)+60)
if R==0{goto i
}
j:p= *_i32(a,uint32(b)+52)
if p==0{goto k
}
q=Fn3674(m,n,p,6)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if q!=0{d=q
goto e
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
a:return
h:o=0
Fn13876(m,o,9048938,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+72)=0
goto j
e:c= *_i32(a,uint32(h))
r=int32(*_u8(a,uint32(b)+59))
s= *_i32(a,uint32(b)+72)
t= *_i32(a,uint32(b)+76)
i= *_i32(a,uint32(b)+80)
if l2!=0{goto l
}
ag=m.G0
e=ag-16
m.G0=e
ah=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if ah&1!=0{goto m
}
n:z=Fn35922(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if z!=0{g=z
goto c
}
A=Fn35929(m,c,i,t,s,r,d,e+12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if A!=0{goto o
}
B=i
p:C= *_i32(a,uint32(c)+4)
if C!=0{g=C
goto c
}
D=B
q:an=Fn35910(m,c,D,0,e+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!= -1{goto r
}
s:ap= *_i32(a,uint32(c)+4)
g=ap
c:m.G0=e+16
if g==0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
d:if d==0{goto b
}
F= *_i32(a,uint32(d))
if F!=0{goto v
}
f:Fn11415(m,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
k:d=0
goto e
t: *_i32(a,uint32(l1)+8)=3
goto d
w:as= *(*int32)(unsafe.Add(a,_consts[63]))
at=Fn11547(m,l1,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(b)+88)
*_i32(a,uint32(av-8))=aw
goto d
l:T=m.G0
f=T-16
m.G0=f
U=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if U&1!=0{goto x
}
y:u=Fn35922(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if u!=0{j=u
goto g
}
v=Fn35929(m,c,i,t,s,r,d,f+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if v!=0{goto z
}
A:aa= *_i32(a,uint32(c)+4)
j=aa
g:m.G0=f+16
if j!=0{goto u
}
ab= *_i32(a,uint32(h))
ac= *_i32(a,uint32(b)+84)
ad=Fn35910(m,ab,ac,0,b+88)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!= -1{goto w
}
y=0
Fn10898(m,y,2,9060577,y)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
x:Fn36001(m,1,9760770,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto y
z:Y= *_i32(a,uint32(f)+12)
w=Fn35965(m,c,v,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b+84))=w
x=0
if x<=w{j=x
goto g
}
goto A
m:Fn36001(m,1,9760770,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto n
o:al= *_i32(a,uint32(e)+12)
k=Fn35965(m,c,A,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=k{D=k
goto q
}
B=k
goto p
B:aq=Fn35914(m,c,E,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
g=aq
goto c
r:E= *_i32(a,uint32(e)+8)
if E!=0{goto B
}
goto s
v:G=F
l=d+4
C:Fn35919(m,G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H= *_i32(a,uint32(l))
if H!=0{G=H
l=l+4
goto C
}
goto f
goto f
}
func Fn4475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,cl,cm,a4,cn,a5,f,g,a6,eo,ep,co,cp,cq,af,ag int32
var eq,er,es,cr,a7,cs,a8,h,i,a9,et,eu,ct,cu,cv,ah int32
var ai,ev,ew,ex,cw,ba,cx,bb,j,k,bc,ey,ez,cy,cz,cA int32
var aj,ak,eA,eB,eC,cB,bd,cC,be,l,n,bf,eD,eE,cD,cE int32
var cF,al,am,eF,eG,eH,cG,bg,cH,bh,o,p,bi,eI,eJ,cI int32
var cJ,cK,an,ao,eK,eL,eM,cL,bj,cM,bk,q,r,bl,eN,eO int32
var cN,cO,cP,ap,aq,eP,eQ,eR,cQ,bm,cR,bn,s,t,bo,eS int32
var eT,cS,cT,cU,ar,as,eU,eV,eW,cV,bp,cW,bq,u,v,br int32
var eX,eY,cX,cY,cZ,at,au,eZ,e0,e1,c0,bs,c1,bt,w,x int32
var bu,e2,e3,c2,c3,c4,av,aw,e4,e5,e6,c5,bv,c6,bw,y int32
var z,bx,e7,e8,c7,c8,c9,ax,ay,e9,fa,fb,da,by,db,bz int32
var A,B,bA,fc,fd,dc,dd,de,az,aA,fe,ff,fg,df,bB,dg int32
var bC,C,D,bD,fh,fi,dh,di,dj,aB,aC,fj,fk,fl,dk,bE int32
var dl,bF,E,F,bG,fm,fn,dm,dn,do,aD,aE,fo,fp,fq,dp int32
var bH,dq,bI,G,H,bJ,fr,fs,dr,ds,dt,aF,aG,ft,fu,fv int32
var du,bK,dv,bL,I,J,bM,fw,fx,dw,dx,dy,aH,aI,fy,fz int32
var fA,dz,bN,dA,bO,K,L,bP,fB,fC,dB,dC,dD,aJ,aK,fD int32
var fE,fF,dE,bQ,dF,bR,N,O,bS,fG,fH,dG,dH,dI,aL,aM int32
var fI,fJ,fK,dJ,bT,dK,bU,P,Q,bV,fL,fM,dL,dM,dN,aN int32
var aO,fN,fO,fP,dO,bW,dP,bX,R,S,bY,fQ,fR,dQ,dR,dS int32
var aP,aQ,fS,fT,fU,dT,bZ,dU,b0,T,U,b1,fV,fW,dV,dW int32
var dX,aR,aS,fX,fY,fZ,dY,b2,dZ,b3,V,W,b4,f0,f1,d0 int32
var d1,d2,aT,aU,f2,f3,f4,d3,b5,d4,b6,X,Y,b7,f5,f6 int32
var d5,d6,d7,aV,aW,f7,f8,f9,d8,b8,d9,b9,Z,aa,ca,ga int32
var gb,ea,eb,ec,aX,aY,gc,gd,ge,ed,cb,ee,cc,ab,ac,cd int32
var gf,gg,ef,eg,eh,aZ,a0,gh,gi,gj,a1,ce,cf,ei,cg,ch int32
var ci,ej,cj,ad,ae,ck,gk,gl,ek,el,em,a2,a3,gm,gn,gp int32
var en,gq,c,d,gr,e,gs int32
var gt int64
b=l1+20
if b!=0{goto ac
}
ad:c=0
a:d=c
b:if d!=0{goto ae
}
e= -1
af:if e== -1{goto ag
}
*(*int32)(unsafe.Add(a,_consts[64]))=2
*(*int32)(unsafe.Add(a,_consts[65]))=22470592
*(*int32)(unsafe.Add(a,_consts[66]))=e
if 23<uint32(e){goto B
}
if int32(base.Ui32(int32(16527361))>>(uint(e)%32))&1==0{goto B
}
gs= *_i32(a,uint32(e<<2)+uint32(_consts[67]))
gt= *_i64(a,uint32(gs)+4)
*(*int64)(unsafe.Add(a,_consts[65]))=gt
B:return 0
ac:cl=23255276
cm= *(*int32)(unsafe.Add(a,_consts[68]))
a4=0
cn=int32(*_u8(a,uint32(cm)))
if cn==a4{af=b
ag=a4
goto c
}
a5=cm+1
f=b
g=cn
ah:a6=int32(*_u8(a,uint32(f)))
if a6==0{goto ai
}
if g==a6{goto C
}
eo=Fn37838(m,g)
a=m.M
ep=Fn37838(m,a6)
a=m.M
if eo==ep{goto C
}
af=f
ag=g
c:eq=Fn37838(m,ag)
a=m.M
er=int32(*_u8(a,uint32(af)))
es=Fn37838(m,er)
a=m.M
if eq-es==0{c=cl
goto a
}
cr= *(*int32)(unsafe.Add(a,_consts[69]))
a7=0
cs=int32(*_u8(a,uint32(cr)))
if cs==a7{ah=b
ai=a7
goto d
}
a8=cr+1
h=b
i=cs
aj:a9=int32(*_u8(a,uint32(h)))
if a9==0{goto ak
}
if i==a9{goto D
}
et=Fn37838(m,i)
a=m.M
eu=Fn37838(m,a9)
a=m.M
if et==eu{goto D
}
ah=h
ai=i
d:ev=Fn37838(m,ai)
a=m.M
ew=int32(*_u8(a,uint32(ah)))
ex=Fn37838(m,ew)
a=m.M
if ev-ex==0{d=23255164
goto b
}
cw= *(*int32)(unsafe.Add(a,_consts[70]))
ba=0
cx=int32(*_u8(a,uint32(cw)))
if cx==ba{aj=b
ak=ba
goto e
}
bb=cw+1
j=b
k=cx
al:bc=int32(*_u8(a,uint32(j)))
if bc==0{goto am
}
if k==bc{goto E
}
ey=Fn37838(m,k)
a=m.M
ez=Fn37838(m,bc)
a=m.M
if ey==ez{goto E
}
aj=j
ak=k
e:eA=Fn37838(m,ak)
a=m.M
eB=int32(*_u8(a,uint32(aj)))
eC=Fn37838(m,eB)
a=m.M
if eA-eC==0{d=23255192
goto b
}
cB= *(*int32)(unsafe.Add(a,_consts[71]))
bd=0
cC=int32(*_u8(a,uint32(cB)))
if cC==bd{al=b
am=bd
goto f
}
be=cB+1
l=b
n=cC
an:bf=int32(*_u8(a,uint32(l)))
if bf==0{goto ao
}
if n==bf{goto F
}
eD=Fn37838(m,n)
a=m.M
eE=Fn37838(m,bf)
a=m.M
if eD==eE{goto F
}
al=l
am=n
f:eF=Fn37838(m,am)
a=m.M
eG=int32(*_u8(a,uint32(al)))
eH=Fn37838(m,eG)
a=m.M
if eF-eH==0{d=23255304
goto b
}
cG= *(*int32)(unsafe.Add(a,_consts[72]))
bg=0
cH=int32(*_u8(a,uint32(cG)))
if cH==bg{an=b
ao=bg
goto g
}
bh=cG+1
o=b
p=cH
ap:bi=int32(*_u8(a,uint32(o)))
if bi==0{goto aq
}
if p==bi{goto G
}
eI=Fn37838(m,p)
a=m.M
eJ=Fn37838(m,bi)
a=m.M
if eI==eJ{goto G
}
an=o
ao=p
g:eK=Fn37838(m,ao)
a=m.M
eL=int32(*_u8(a,uint32(an)))
eM=Fn37838(m,eL)
a=m.M
if eK-eM==0{d=23255332
goto b
}
cL= *(*int32)(unsafe.Add(a,_consts[73]))
bj=0
cM=int32(*_u8(a,uint32(cL)))
if cM==bj{ap=b
aq=bj
goto h
}
bk=cL+1
q=b
r=cM
ar:bl=int32(*_u8(a,uint32(q)))
if bl==0{goto as
}
if r==bl{goto H
}
eN=Fn37838(m,r)
a=m.M
eO=Fn37838(m,bl)
a=m.M
if eN==eO{goto H
}
ap=q
aq=r
h:eP=Fn37838(m,aq)
a=m.M
eQ=int32(*_u8(a,uint32(ap)))
eR=Fn37838(m,eQ)
a=m.M
if eP-eR==0{d=23255136
goto b
}
cQ= *(*int32)(unsafe.Add(a,_consts[74]))
bm=0
cR=int32(*_u8(a,uint32(cQ)))
if cR==bm{ar=b
as=bm
goto i
}
bn=cQ+1
s=b
t=cR
at:bo=int32(*_u8(a,uint32(s)))
if bo==0{goto au
}
if t==bo{goto I
}
eS=Fn37838(m,t)
a=m.M
eT=Fn37838(m,bo)
a=m.M
if eS==eT{goto I
}
ar=s
as=t
i:eU=Fn37838(m,as)
a=m.M
eV=int32(*_u8(a,uint32(ar)))
eW=Fn37838(m,eV)
a=m.M
if eU-eW==0{d=23255108
goto b
}
cV= *(*int32)(unsafe.Add(a,_consts[75]))
bp=0
cW=int32(*_u8(a,uint32(cV)))
if cW==bp{at=b
au=bp
goto j
}
bq=cV+1
u=b
v=cW
av:br=int32(*_u8(a,uint32(u)))
if br==0{goto aw
}
if v==br{goto J
}
eX=Fn37838(m,v)
a=m.M
eY=Fn37838(m,br)
a=m.M
if eX==eY{goto J
}
at=u
au=v
j:eZ=Fn37838(m,au)
a=m.M
e0=int32(*_u8(a,uint32(at)))
e1=Fn37838(m,e0)
a=m.M
if eZ-e1==0{d=23255248
goto b
}
c0= *(*int32)(unsafe.Add(a,_consts[76]))
bs=0
c1=int32(*_u8(a,uint32(c0)))
if c1==bs{av=b
aw=bs
goto k
}
bt=c0+1
w=b
x=c1
ax:bu=int32(*_u8(a,uint32(w)))
if bu==0{goto ay
}
if x==bu{goto K
}
e2=Fn37838(m,x)
a=m.M
e3=Fn37838(m,bu)
a=m.M
if e2==e3{goto K
}
av=w
aw=x
k:e4=Fn37838(m,aw)
a=m.M
e5=int32(*_u8(a,uint32(av)))
e6=Fn37838(m,e5)
a=m.M
if e4-e6==0{d=23255416
goto b
}
c5= *(*int32)(unsafe.Add(a,_consts[77]))
bv=0
c6=int32(*_u8(a,uint32(c5)))
if c6==bv{ax=b
ay=bv
goto l
}
bw=c5+1
y=b
z=c6
az:bx=int32(*_u8(a,uint32(y)))
if bx==0{goto aA
}
if z==bx{goto L
}
e7=Fn37838(m,z)
a=m.M
e8=Fn37838(m,bx)
a=m.M
if e7==e8{goto L
}
ax=y
ay=z
l:e9=Fn37838(m,ay)
a=m.M
fa=int32(*_u8(a,uint32(ax)))
fb=Fn37838(m,fa)
a=m.M
if e9-fb==0{d=23255360
goto b
}
da= *(*int32)(unsafe.Add(a,_consts[78]))
by=0
db=int32(*_u8(a,uint32(da)))
if db==by{az=b
aA=by
goto m
}
bz=da+1
A=b
B=db
aB:bA=int32(*_u8(a,uint32(A)))
if bA==0{goto aC
}
if B==bA{goto M
}
fc=Fn37838(m,B)
a=m.M
fd=Fn37838(m,bA)
a=m.M
if fc==fd{goto M
}
az=A
aA=B
m:fe=Fn37838(m,aA)
a=m.M
ff=int32(*_u8(a,uint32(az)))
fg=Fn37838(m,ff)
a=m.M
if fe-fg==0{d=23255388
goto b
}
df= *(*int32)(unsafe.Add(a,_consts[79]))
bB=0
dg=int32(*_u8(a,uint32(df)))
if dg==bB{aB=b
aC=bB
goto n
}
bC=df+1
C=b
D=dg
aD:bD=int32(*_u8(a,uint32(C)))
if bD==0{goto aE
}
if D==bD{goto N
}
fh=Fn37838(m,D)
a=m.M
fi=Fn37838(m,bD)
a=m.M
if fh==fi{goto N
}
aB=C
aC=D
n:fj=Fn37838(m,aC)
a=m.M
fk=int32(*_u8(a,uint32(aB)))
fl=Fn37838(m,fk)
a=m.M
if fj-fl==0{d=23255220
goto b
}
dk= *(*int32)(unsafe.Add(a,_consts[80]))
bE=0
dl=int32(*_u8(a,uint32(dk)))
if dl==bE{aD=b
aE=bE
goto o
}
bF=dk+1
E=b
F=dl
aF:bG=int32(*_u8(a,uint32(E)))
if bG==0{goto aG
}
if F==bG{goto O
}
fm=Fn37838(m,F)
a=m.M
fn=Fn37838(m,bG)
a=m.M
if fm==fn{goto O
}
aD=E
aE=F
o:fo=Fn37838(m,aE)
a=m.M
fp=int32(*_u8(a,uint32(aD)))
fq=Fn37838(m,fp)
a=m.M
if fo-fq==0{c=cl
goto a
}
dp= *(*int32)(unsafe.Add(a,_consts[81]))
bH=0
dq=int32(*_u8(a,uint32(dp)))
if dq==bH{aF=b
aG=bH
goto p
}
bI=dp+1
G=b
H=dq
aH:bJ=int32(*_u8(a,uint32(G)))
if bJ==0{goto aI
}
if H==bJ{goto P
}
fr=Fn37838(m,H)
a=m.M
fs=Fn37838(m,bJ)
a=m.M
if fr==fs{goto P
}
aF=G
aG=H
p:ft=Fn37838(m,aG)
a=m.M
fu=int32(*_u8(a,uint32(aF)))
fv=Fn37838(m,fu)
a=m.M
if ft-fv==0{c=23255164
goto a
}
du= *(*int32)(unsafe.Add(a,_consts[82]))
bK=0
dv=int32(*_u8(a,uint32(du)))
if dv==bK{aH=b
aI=bK
goto q
}
bL=du+1
I=b
J=dv
aJ:bM=int32(*_u8(a,uint32(I)))
if bM==0{goto aK
}
if J==bM{goto Q
}
fw=Fn37838(m,J)
a=m.M
fx=Fn37838(m,bM)
a=m.M
if fw==fx{goto Q
}
aH=I
aI=J
q:fy=Fn37838(m,aI)
a=m.M
fz=int32(*_u8(a,uint32(aH)))
fA=Fn37838(m,fz)
a=m.M
if fy-fA==0{c=23255192
goto a
}
dz= *(*int32)(unsafe.Add(a,_consts[83]))
bN=0
dA=int32(*_u8(a,uint32(dz)))
if dA==bN{aJ=b
aK=bN
goto r
}
bO=dz+1
K=b
L=dA
aL:bP=int32(*_u8(a,uint32(K)))
if bP==0{goto aM
}
if L==bP{goto R
}
fB=Fn37838(m,L)
a=m.M
fC=Fn37838(m,bP)
a=m.M
if fB==fC{goto R
}
aJ=K
aK=L
r:fD=Fn37838(m,aK)
a=m.M
fE=int32(*_u8(a,uint32(aJ)))
fF=Fn37838(m,fE)
a=m.M
if fD-fF==0{c=23255304
goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[84]))
bQ=0
dF=int32(*_u8(a,uint32(dE)))
if dF==bQ{aL=b
aM=bQ
goto s
}
bR=dE+1
N=b
O=dF
aN:bS=int32(*_u8(a,uint32(N)))
if bS==0{goto aO
}
if O==bS{goto S
}
fG=Fn37838(m,O)
a=m.M
fH=Fn37838(m,bS)
a=m.M
if fG==fH{goto S
}
aL=N
aM=O
s:fI=Fn37838(m,aM)
a=m.M
fJ=int32(*_u8(a,uint32(aL)))
fK=Fn37838(m,fJ)
a=m.M
if fI-fK==0{c=23255332
goto a
}
dJ= *(*int32)(unsafe.Add(a,_consts[85]))
bT=0
dK=int32(*_u8(a,uint32(dJ)))
if dK==bT{aN=b
aO=bT
goto t
}
bU=dJ+1
P=b
Q=dK
aP:bV=int32(*_u8(a,uint32(P)))
if bV==0{goto aQ
}
if Q==bV{goto T
}
fL=Fn37838(m,Q)
a=m.M
fM=Fn37838(m,bV)
a=m.M
if fL==fM{goto T
}
aN=P
aO=Q
t:fN=Fn37838(m,aO)
a=m.M
fO=int32(*_u8(a,uint32(aN)))
fP=Fn37838(m,fO)
a=m.M
if fN-fP==0{c=23255136
goto a
}
dO= *(*int32)(unsafe.Add(a,_consts[86]))
bW=0
dP=int32(*_u8(a,uint32(dO)))
if dP==bW{aP=b
aQ=bW
goto u
}
bX=dO+1
R=b
S=dP
aR:bY=int32(*_u8(a,uint32(R)))
if bY==0{goto aS
}
if S==bY{goto U
}
fQ=Fn37838(m,S)
a=m.M
fR=Fn37838(m,bY)
a=m.M
if fQ==fR{goto U
}
aP=R
aQ=S
u:fS=Fn37838(m,aQ)
a=m.M
fT=int32(*_u8(a,uint32(aP)))
fU=Fn37838(m,fT)
a=m.M
if fS-fU==0{c=23255108
goto a
}
dT= *(*int32)(unsafe.Add(a,_consts[87]))
bZ=0
dU=int32(*_u8(a,uint32(dT)))
if dU==bZ{aR=b
aS=bZ
goto v
}
b0=dT+1
T=b
U=dU
aT:b1=int32(*_u8(a,uint32(T)))
if b1==0{goto aU
}
if U==b1{goto V
}
fV=Fn37838(m,U)
a=m.M
fW=Fn37838(m,b1)
a=m.M
if fV==fW{goto V
}
aR=T
aS=U
v:fX=Fn37838(m,aS)
a=m.M
fY=int32(*_u8(a,uint32(aR)))
fZ=Fn37838(m,fY)
a=m.M
if fX-fZ==0{c=23255248
goto a
}
dY= *(*int32)(unsafe.Add(a,_consts[88]))
b2=0
dZ=int32(*_u8(a,uint32(dY)))
if dZ==b2{aT=b
aU=b2
goto w
}
b3=dY+1
V=b
W=dZ
aV:b4=int32(*_u8(a,uint32(V)))
if b4==0{goto aW
}
if W==b4{goto W
}
f0=Fn37838(m,W)
a=m.M
f1=Fn37838(m,b4)
a=m.M
if f0==f1{goto W
}
aT=V
aU=W
w:f2=Fn37838(m,aU)
a=m.M
f3=int32(*_u8(a,uint32(aT)))
f4=Fn37838(m,f3)
a=m.M
if f2-f4==0{c=23255416
goto a
}
d3= *(*int32)(unsafe.Add(a,_consts[89]))
b5=0
d4=int32(*_u8(a,uint32(d3)))
if d4==b5{aV=b
aW=b5
goto x
}
b6=d3+1
X=b
Y=d4
aX:b7=int32(*_u8(a,uint32(X)))
if b7==0{goto aY
}
if Y==b7{goto X
}
f5=Fn37838(m,Y)
a=m.M
f6=Fn37838(m,b7)
a=m.M
if f5==f6{goto X
}
aV=X
aW=Y
x:f7=Fn37838(m,aW)
a=m.M
f8=int32(*_u8(a,uint32(aV)))
f9=Fn37838(m,f8)
a=m.M
if f7-f9==0{c=23255360
goto a
}
d8= *(*int32)(unsafe.Add(a,_consts[90]))
b8=0
d9=int32(*_u8(a,uint32(d8)))
if d9==b8{aX=b
aY=b8
goto y
}
b9=d8+1
Z=b
aa=d9
aZ:ca=int32(*_u8(a,uint32(Z)))
if ca==0{goto a0
}
if aa==ca{goto Y
}
ga=Fn37838(m,aa)
a=m.M
gb=Fn37838(m,ca)
a=m.M
if ga==gb{goto Y
}
aX=Z
aY=aa
y:gc=Fn37838(m,aY)
a=m.M
gd=int32(*_u8(a,uint32(aX)))
ge=Fn37838(m,gd)
a=m.M
if gc-ge==0{c=23255388
goto a
}
ed= *(*int32)(unsafe.Add(a,_consts[91]))
cb=0
ee=int32(*_u8(a,uint32(ed)))
if ee==cb{aZ=b
a0=cb
goto z
}
cc=ed+1
ab=b
ac=ee
a1:cd=int32(*_u8(a,uint32(ab)))
if cd==0{goto a2
}
if ac==cd{goto Z
}
gf=Fn37838(m,ac)
a=m.M
gg=Fn37838(m,cd)
a=m.M
if gf==gg{goto Z
}
aZ=ab
a0=ac
z:gh=Fn37838(m,a0)
a=m.M
gi=int32(*_u8(a,uint32(aZ)))
gj=Fn37838(m,gi)
a=m.M
if gh-gj==0{c=23255220
goto a
}
a1=1
ce=23255276
a3:cf= *_i32(a,uint32(ce)+12)
if cf==0{goto aa
}
ei= *_i32(a,uint32(cf))
if ei==0{goto aa
}
cg=ei
ch=cf+4
a4:ci=0
ej=int32(*_u8(a,uint32(cg)))
if ej==ci{a2=b
a3=ci
goto A
}
cj=cg+1
ad=b
ae=ej
a5:ck=int32(*_u8(a,uint32(ad)))
if ck==0{goto a6
}
if ae==ck{goto ab
}
gk=Fn37838(m,ae)
a=m.M
gl=Fn37838(m,ck)
a=m.M
if gk==gl{goto ab
}
a2=ad
a3=ae
A:gm=Fn37838(m,a3)
a=m.M
gn=int32(*_u8(a,uint32(a2)))
gp=Fn37838(m,gn)
a=m.M
if gm-gp==0{c=ce
goto a
}
en= *_i32(a,uint32(ch))
if en!=0{cg=en
ch=ch+4
goto a4
}
aa:gq= *_i32(a,uint32(a1<<2)+uint32(_consts[92]))
if a1!=12{a1=a1+1
ce=gq
goto a3
}
goto ad
a7:af=cp
ag=a4
goto c
ai:af=f
ag=g
goto c
C:co=1
cp=f+co
cq=int32(*_u8(a,uint32(a5)))
if cq!=0{a5=a5+co
f=cp
g=cq
goto ah
}
goto a7
a8:ah=cu
ai=a7
goto d
ak:ah=h
ai=i
goto d
D:ct=1
cu=h+ct
cv=int32(*_u8(a,uint32(a8)))
if cv!=0{a8=a8+ct
h=cu
i=cv
goto aj
}
goto a8
a9:aj=cz
ak=ba
goto e
am:aj=j
ak=k
goto e
E:cy=1
cz=j+cy
cA=int32(*_u8(a,uint32(bb)))
if cA!=0{bb=bb+cy
j=cz
k=cA
goto al
}
goto a9
ba:al=cE
am=bd
goto f
ao:al=l
am=n
goto f
F:cD=1
cE=l+cD
cF=int32(*_u8(a,uint32(be)))
if cF!=0{be=be+cD
l=cE
n=cF
goto an
}
goto ba
bb:an=cJ
ao=bg
goto g
aq:an=o
ao=p
goto g
G:cI=1
cJ=o+cI
cK=int32(*_u8(a,uint32(bh)))
if cK!=0{bh=bh+cI
o=cJ
p=cK
goto ap
}
goto bb
bc:ap=cO
aq=bj
goto h
as:ap=q
aq=r
goto h
H:cN=1
cO=q+cN
cP=int32(*_u8(a,uint32(bk)))
if cP!=0{bk=bk+cN
q=cO
r=cP
goto ar
}
goto bc
bd:ar=cT
as=bm
goto i
au:ar=s
as=t
goto i
I:cS=1
cT=s+cS
cU=int32(*_u8(a,uint32(bn)))
if cU!=0{bn=bn+cS
s=cT
t=cU
goto at
}
goto bd
be:at=cY
au=bp
goto j
aw:at=u
au=v
goto j
J:cX=1
cY=u+cX
cZ=int32(*_u8(a,uint32(bq)))
if cZ!=0{bq=bq+cX
u=cY
v=cZ
goto av
}
goto be
bf:av=c3
aw=bs
goto k
ay:av=w
aw=x
goto k
K:c2=1
c3=w+c2
c4=int32(*_u8(a,uint32(bt)))
if c4!=0{bt=bt+c2
w=c3
x=c4
goto ax
}
goto bf
bg:ax=c8
ay=bv
goto l
aA:ax=y
ay=z
goto l
L:c7=1
c8=y+c7
c9=int32(*_u8(a,uint32(bw)))
if c9!=0{bw=bw+c7
y=c8
z=c9
goto az
}
goto bg
bh:az=dd
aA=by
goto m
aC:az=A
aA=B
goto m
M:dc=1
dd=A+dc
de=int32(*_u8(a,uint32(bz)))
if de!=0{bz=bz+dc
A=dd
B=de
goto aB
}
goto bh
bi:aB=di
aC=bB
goto n
aE:aB=C
aC=D
goto n
N:dh=1
di=C+dh
dj=int32(*_u8(a,uint32(bC)))
if dj!=0{bC=bC+dh
C=di
D=dj
goto aD
}
goto bi
bj:aD=dn
aE=bE
goto o
aG:aD=E
aE=F
goto o
O:dm=1
dn=E+dm
do=int32(*_u8(a,uint32(bF)))
if do!=0{bF=bF+dm
E=dn
F=do
goto aF
}
goto bj
bk:aF=ds
aG=bH
goto p
aI:aF=G
aG=H
goto p
P:dr=1
ds=G+dr
dt=int32(*_u8(a,uint32(bI)))
if dt!=0{bI=bI+dr
G=ds
H=dt
goto aH
}
goto bk
bl:aH=dx
aI=bK
goto q
aK:aH=I
aI=J
goto q
Q:dw=1
dx=I+dw
dy=int32(*_u8(a,uint32(bL)))
if dy!=0{bL=bL+dw
I=dx
J=dy
goto aJ
}
goto bl
bm:aJ=dC
aK=bN
goto r
aM:aJ=K
aK=L
goto r
R:dB=1
dC=K+dB
dD=int32(*_u8(a,uint32(bO)))
if dD!=0{bO=bO+dB
K=dC
L=dD
goto aL
}
goto bm
bn:aL=dH
aM=bQ
goto s
aO:aL=N
aM=O
goto s
S:dG=1
dH=N+dG
dI=int32(*_u8(a,uint32(bR)))
if dI!=0{bR=bR+dG
N=dH
O=dI
goto aN
}
goto bn
bo:aN=dM
aO=bT
goto t
aQ:aN=P
aO=Q
goto t
T:dL=1
dM=P+dL
dN=int32(*_u8(a,uint32(bU)))
if dN!=0{bU=bU+dL
P=dM
Q=dN
goto aP
}
goto bo
bp:aP=dR
aQ=bW
goto u
aS:aP=R
aQ=S
goto u
U:dQ=1
dR=R+dQ
dS=int32(*_u8(a,uint32(bX)))
if dS!=0{bX=bX+dQ
R=dR
S=dS
goto aR
}
goto bp
bq:aR=dW
aS=bZ
goto v
aU:aR=T
aS=U
goto v
V:dV=1
dW=T+dV
dX=int32(*_u8(a,uint32(b0)))
if dX!=0{b0=b0+dV
T=dW
U=dX
goto aT
}
goto bq
br:aT=d1
aU=b2
goto w
aW:aT=V
aU=W
goto w
W:d0=1
d1=V+d0
d2=int32(*_u8(a,uint32(b3)))
if d2!=0{b3=b3+d0
V=d1
W=d2
goto aV
}
goto br
bs:aV=d6
aW=b5
goto x
aY:aV=X
aW=Y
goto x
X:d5=1
d6=X+d5
d7=int32(*_u8(a,uint32(b6)))
if d7!=0{b6=b6+d5
X=d6
Y=d7
goto aX
}
goto bs
bt:aX=eb
aY=b8
goto y
a0:aX=Z
aY=aa
goto y
Y:ea=1
eb=Z+ea
ec=int32(*_u8(a,uint32(b9)))
if ec!=0{b9=b9+ea
Z=eb
aa=ec
goto aZ
}
goto bt
bu:aZ=eg
a0=cb
goto z
a2:aZ=ab
a0=ac
goto z
Z:ef=1
eg=ab+ef
eh=int32(*_u8(a,uint32(cc)))
if eh!=0{cc=cc+ef
ab=eg
ac=eh
goto a1
}
goto bu
bv:a2=el
a3=ci
goto A
a6:a2=ad
a3=ae
goto A
ab:ek=1
el=ad+ek
em=int32(*_u8(a,uint32(cj)))
if em!=0{cj=cj+ek
ad=el
ae=em
goto a5
}
goto bv
ae:gr= *_i32(a,uint32(d))
e=gr
goto af
ag: *(*int32)(unsafe.Add(a,_consts[66]))=0
return-1
}
func Fn5632(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,b,f,ad,g,ae,n,af,w,x,ag,y,h,ah,ai,z int32
var o,aj,ak,A,B,al,C,p,i,D,d,am,j,an,E,ao int32
var q,r,F,G,H,k,I,l,J,ap,K,L,aq,ar,as,s int32
var t,at,au,av,N,aw,ax,O,P,ay,u,Q,R,az,aA,c int32
var S,T,e,aB,U,aC,aD,aE,aF,aG,aH,aI,V,W,aJ,aK int32
var X,aL,aM,Y,Z,aa,ab,aN int32
var aO,v int64
_,_=aF,aJ
ac=m.G0
b=ac-16
m.G0=b
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto n
}
n=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af!=6{goto o
}
y= *_i32(a,uint32(n))
if y!=0{h=y
goto g
}
z=0
p:if f==1{goto q
}
o=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj==6{goto r
}
A=2
B=Fn11520(m,o,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if B!=0{C=B
goto h
}
Z=o
aa=A
ab=4
s:Fn11503(m,9,aa,0,ab,Z)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b:m.G0=b+16
return
n:Fn11502(m,1,4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return
i:Z=n
aa=Y
ab=16
goto s
g:ah= *_i32(a,uint32(h)+16)
ai=Fn37997(m,h+20)
a=m.M
if ah==ai{z=h
goto p
}
Y=1
goto i
o:w=1
x=Fn11520(m,n,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if x!=0{h=x
goto g
}
Y=w
goto i
t:aD=Fn11115(m,e,0,b+4,8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto u
}
aH=int32(*_u16(a,uint32(e)+80))
aI=aH|16
*_u16(a,uint32(e)+80)=uint16(aI)
V= *_i32(a,uint32(b)+4)
if c==0{goto j
}
W= *_i32(a,uint32(c)+220)
if W!=0{goto v
}
w:X=0
*_i32(a,uint32(c)+224)=X
if V==X{goto j
}
*_i32(a,uint32(c)+220)=V
j:v= *_i64(a,uint32(b)+8)
if 0<v{goto x
}
y: *_i32(a,uint32(l1)+8)=3
goto b
z:U=0
Fn13876(m,U,8505735,U)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
k:T=0
e=Fn11241(m,z+20,S,8,T,T)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if e!=0{goto t
}
*_i32(a,uint32(l1)+8)=2
goto b
c:Q= *(*int32)(unsafe.Add(a,_consts[93]))
R=0
Fn10898(m,R,8192,9042920,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if Q==0{goto z
}
aA= *_i32(a,uint32(Q-16))
c=aA
S=u
goto k
q:u=8437053
goto c
h:p=C+20
if uint32(f)<3{u=p
goto c
}
i=l0+80
D=int32(*_u8(a,uint32(l0)+88))
if D==8{goto A
}
K=D
B:if K&255==1{s=0
goto l
}
L= *(*int32)(unsafe.Add(a,_consts[94]))
if L==0{goto C
}
ar= *_i32(a,uint32(L)+4)
Fn11503(m,4,3,ar+20,0,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
r:ak= *_i32(a,uint32(o))
C=ak
goto h
l:if f!=4{goto d
}
t=l0+96
at=int32(*_u8(a,uint32(l0)+104))
if at==4{goto D
}
au=Fn11526(m,t,b+8,4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto d
}
N=0
Fn11503(m,9,4,N,N,t)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
e:s=i
goto l
A:d= *(*int32)(unsafe.Add(a,_consts[94]))
if d==0{goto e
}
am= *_i32(a,uint32(i))
j= *_i32(a,uint32(am)+16)
if j==d{goto e
}
an=int32(*_u8(a,uint32(d)+16))
if an&1!=0{goto E
}
H=j
F:k= *_i32(a,uint32(H)+8)
I=base.B2i32(k==d)
if k==d{l=I
goto f
}
if k!=0{H=k
goto F
}
l=I
f:J=l
G:if J!=0{goto e
}
ap=int32(*_u8(a,uint32(l0)+88))
K=ap
goto B
E:E= *_i32(a,uint32(j)+312)
if E==0{goto H
}
ao= *_i32(a,uint32(j)+328)
q=ao
r=E-1
I:F= *_i32(a,uint32(q))
G=base.B2i32(F==d)
if F==d{l=G
goto f
}
if r!=0{q=q+4
r=r-1
goto I
}
l=G
goto f
H:J=0
goto G
C:Fn11503(m,9,3,0,19,i)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
d:if s==0{u=p
goto c
}
ax= *_i32(a,uint32(s))
O= *_i32(a,uint32(ax-16))
if O!=0{c=O
S=p
goto k
}
P=0
Fn13876(m,P,9048978,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
D:aO= *_i64(a,uint32(t))
*_i64(a,uint32(b)+8)=aO
goto d
u:aF=Fn11207(m,e,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:aJ=Fn37926(m,W)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(c)+220)=0
goto w
x:if v&3==0{goto J
}
if c==0{goto m
}
aM= *_i32(a,uint32(c)+220)
if aM==0{goto m
}
*_i32(a,uint32(c)+224)=base.I32_wrap_i64(v)
m:goto y
J:Fn11511(m,4,9306758,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
goto b
}
func Fn6424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,a3,c,v,a4,w,a5,a6,ae,af,a7,ag,a8,A,B,C int32
var D,a9,ah,x,ba,ai,E,aj,bb,bc,o,ak,j,k,l,n int32
var bd,e,al,d,am,F,G,an,be,ao,bf,ap,H,aq,I,ar int32
var as,J,K,at,bg,au,bh,av,L,aw,N,bi,ax,ay,O,P int32
var az,bj,aA,bk,aB,Q,aC,R,aD,aE,S,T,aF,bl,aG,bm int32
var aH,U,aI,V,bn,aJ,aK,W,X,aL,bo,aM,bp,aN,Y,aO int32
var Z,bq,p,aP,aQ,aa,ab,aR,br,aS,bs,aT,ac,aU,ad,f int32
var g,h,i,aV,q,s,t,u,y,aW,bt,bu,bv,bw,bx,by int32
var z,aX,bz,bA,aY,aZ,bB,bC,a0,bD,bE,a1,a2,r int32
b=0
a3=m.G0
c=a3-16
m.G0=c
*_i32(a,uint32(c)+8)=b
*_i64(a,uint32(c))=0
v= *_i32(a,uint32(l0)+28)
if uint32(v)<=2{goto n
}
w=l0+48
a5=int32(*_u8(a,uint32(l0)+56))
if a5==6{goto o
}
ae=1
af=Fn11520(m,w,ae)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if af!=0{ag=af
goto e
}
A=w
B=ae
C=9
D=4
f:Fn11503(m,C,B,0,D,A)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
r= -1
d:m.G0=c+16
return r
p:ah=1
x=v-ah
if x&ah==0{goto q
}
ba=int32(*_u8(a,uint32(l0)+72))
if ba!=7{goto r
}
ai=1
E= *_i32(a,uint32(l0)+64)
aj= *_i32(a,uint32(E)+20)
if aj==0{goto s
}
bb= *_i32(a,uint32(E)+8)
bc= *_i32(a,uint32(E)+16)
o=bc
ak=aj
j=b
k=b
l=b
n=b
t:bd=int32(*_u8(a,uint32(o+8)))
if bd!=6{f=j
g=k
h=l
i=n
goto b
}
e= *_i32(a,uint32(o))
al= *_i32(a,uint32(e)+16)
if al!=2{p=al
goto c
}
d=e+20
am=9174092
if d==am{goto u
}
F=d
G=am
an=2
v:be=int32(*_u8(a,uint32(F)))
ao=int32(*_u8(a,uint32(be)+uint32(_consts[33])))
bf=int32(*_u8(a,uint32(G)))
ap=int32(*_u8(a,uint32(bf)+uint32(_consts[33])))
if ao==ap{goto w
}
I=ao-ap
g:if I!=0{goto x
}
y:bi= *_i32(a,uint32(o))
f=bi
g=k
h=l
i=n
b:aV=ak-1
if aV!=0{o=o+(32-bb<<2&16)
ak=aV
j=f
k=g
l=h
n=i
goto t
}
q=ai
s=f
t=g
u=h
y=i
h:aW=0
Fn6483(m,c,v-q+u+y+base.B2i32(t!=aW)+base.B2i32(s!=aW),9319177,4)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn6526(m,c,ag,l1,l4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if s!=0{goto z
}
A:if t!=0{goto B
}
C:if y!=0{goto D
}
E:if u!=0{goto F
}
G:if q<x{goto H
}
I:bD= *_i32(a,uint32(c))
*_i32(a,uint32(l2))=bD
bE= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l3))=bE
a1=0
if u!=0{goto J
}
a2=a1
K: *_i32(a,uint32(l5))=a2
r=a1
goto d
n:Fn11502(m,3,-1)
a=m.M
a4=m.ExcPending
if a4==0{A=b
B=b
C=1
D=0
goto f
}
a:return 0
e:a8=int32(*_u8(a,uint32(l0)+27))
if a8&8==0{goto p
}
A=w
B=v
C=10
D=0
goto f
o:a6= *_i32(a,uint32(w))
ag=a6
goto e
q:q=0
s=b
t=b
u=b
y=b
goto h
r:r= -1
goto d
s:q=ai
s=b
t=b
u=b
y=b
goto h
c:if p!=4{f=j
g=k
h=l
i=n
goto b
}
aP=e+20
aQ=9235030
if aP==aQ{goto L
}
aa=aP
ab=aQ
aR=4
M:br=int32(*_u8(a,uint32(aa)))
aS=int32(*_u8(a,uint32(br)+uint32(_consts[33])))
bs=int32(*_u8(a,uint32(ab)))
aT=int32(*_u8(a,uint32(bs)+uint32(_consts[33])))
if aS==aT{goto N
}
ad=aS-aT
i:if ad!=0{f=j
g=k
h=l
i=n
goto b
}
if x!=3{goto O
}
f=j
g=k
h=1
i=n
goto b
P:ax= *_i32(a,uint32(e)+16)
if ax!=2{p=ax
goto c
}
ay=9191862
if d==ay{goto Q
}
O=d
P=ay
az=2
R:bj=int32(*_u8(a,uint32(O)))
aA=int32(*_u8(a,uint32(bj)+uint32(_consts[33])))
bk=int32(*_u8(a,uint32(P)))
aB=int32(*_u8(a,uint32(bk)+uint32(_consts[33])))
if aA==aB{goto S
}
R=aA-aB
j:if R!=0{goto T
}
U:bn= *_i32(a,uint32(o))
f=j
g=bn
h=l
i=n
goto b
u:I=0
goto g
V:I=0
goto g
w:H=1
aq=an-H
if aq!=0{F=F+H
G=G+H
an=aq
goto v
}
goto V
x:ar= *_i32(a,uint32(e)+16)
if ar!=2{p=ar
goto c
}
as=9173865
if d==as{goto W
}
J=d
K=as
at=2
X:bg=int32(*_u8(a,uint32(J)))
au=int32(*_u8(a,uint32(bg)+uint32(_consts[33])))
bh=int32(*_u8(a,uint32(K)))
av=int32(*_u8(a,uint32(bh)+uint32(_consts[33])))
if au==av{goto Y
}
N=au-av
k:if N!=0{goto P
}
goto y
W:N=0
goto k
Z:N=0
goto k
Y:L=1
aw=at-L
if aw!=0{J=J+L
K=K+L
at=aw
goto X
}
goto Z
aa:aJ= *_i32(a,uint32(e)+16)
if aJ!=2{p=aJ
goto c
}
aK=9277314
if d==aK{goto ab
}
W=d
X=aK
aL=2
ac:bo=int32(*_u8(a,uint32(W)))
aM=int32(*_u8(a,uint32(bo)+uint32(_consts[33])))
bp=int32(*_u8(a,uint32(X)))
aN=int32(*_u8(a,uint32(bp)+uint32(_consts[33])))
if aM==aN{goto ad
}
Z=aM-aN
l:if Z==0{goto ae
}
bq= *_i32(a,uint32(e)+16)
p=bq
goto c
Q:R=0
goto j
af:R=0
goto j
S:Q=1
aC=az-Q
if aC!=0{O=O+Q
P=P+Q
az=aC
goto R
}
goto af
T:aD= *_i32(a,uint32(e)+16)
if aD!=2{p=aD
goto c
}
aE=9194005
if d==aE{goto ag
}
S=d
T=aE
aF=2
ah:bl=int32(*_u8(a,uint32(S)))
aG=int32(*_u8(a,uint32(bl)+uint32(_consts[33])))
bm=int32(*_u8(a,uint32(T)))
aH=int32(*_u8(a,uint32(bm)+uint32(_consts[33])))
if aG==aH{goto ai
}
V=aG-aH
m:if V!=0{goto aa
}
goto U
ag:V=0
goto m
aj:V=0
goto m
ai:U=1
aI=aF-U
if aI!=0{S=S+U
T=T+U
aF=aI
goto ah
}
goto aj
ab:Z=0
goto l
ak:Z=0
goto l
ad:Y=1
aO=aL-Y
if aO!=0{W=W+Y
X=X+Y
aL=aO
goto ac
}
goto ak
ae:f=j
g=k
h=l
i=1
goto b
L:ad=0
goto i
al:ad=0
goto i
N:ac=1
aU=aR-ac
if aU!=0{aa=aa+ac
ab=ab+ac
aR=aU
goto M
}
goto al
O:r= -1
goto d
z:Fn6524(m,c,s)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto A
B:Fn6524(m,c,t)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto C
D:Fn6484(m,c,9277314,2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto E
F:Fn6484(m,c,9235030,4)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto G
H:z=q<<4+l0+80
aX=q
am:bz=Fn6374(m,c,z-16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz== -1{goto an
}
Fn6523(m,c,z,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
a0=aX+2
if a0<x{z=z+32
aX=a0
goto am
}
goto I
an:aY= -1
aZ= *_i32(a,uint32(c))
if aZ==0{r=aY
goto d
}
Fn11415(m,aZ)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
r=aY
goto d
J:a2= -559038242
goto K
}
func Fn7650(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,g,e,ab,t,ac,u,ad,v,ae,af,ag,b,G,H,ah int32
var h,ai,aj,ak,al,I,J,am,i,an,ao,ap,aq,K,L,N int32
var j,ar,as,at,w,au,x,av,y,aw,ax,ay,c,O,az,P int32
var k,aA,aB,aC,aD,Q,aE,R,l,aF,aG,aH,aI,S,z,T int32
var n,aJ,aK,aL,A,aM,B,aN,C,aO,aP,aQ,d,U,aR,V int32
var o,aS,aT,aU,aV,W,aW,X,p,aX,aY,aZ,a0,Y,D,Z int32
var q,a1,a2,a3,E,F,a4,f,r,s,a5 int32
_,_,_,_,_,_,_,_,_,_,_,_=ae,aj,ao,as,aw,aB,aG,aK,aO,aT,aY,a2
aa=m.G0
g=aa-16
m.G0=g
*_i32(a,uint32(g)+12)=l0
if l0!=0{goto d
}
A= *_i32(a,uint32(l2))
if A==0{goto e
}
aM= *_i32(a,uint32(A)+16)
B=aM+1
aN= *_i32(a,uint32(l2)+4)
if uint32(B)<uint32(aN){d=B
U=A
goto f
}
C=B
g:aO=Fn13743(m,l2,C,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l2))
d=C
U=aQ
f:aR=0
*_u8(a,uint32(d+U+19))=uint8(aR)
V= *_i32(a,uint32(l2))
*_i32(a,uint32(V)+16)=d
o=d+1
aS= *_i32(a,uint32(l2)+4)
if uint32(aS)<=uint32(o){goto h
}
W=V
i:aW=0
*_u8(a,uint32(o+W+19))=uint8(aW)
X= *_i32(a,uint32(l2))
*_i32(a,uint32(X)+16)=o
p=d+2
aX= *_i32(a,uint32(l2)+4)
if uint32(aX)<=uint32(p){goto j
}
Y=X
k:D=0
*_u8(a,uint32(Y+p+19))=uint8(D)
Z= *_i32(a,uint32(l2))
*_i32(a,uint32(Z)+16)=p
q=d+3
a1= *_i32(a,uint32(l2)+4)
if uint32(q)<uint32(a1){f=q
r=D
s=Z
goto b
}
a2=Fn13743(m,l2,q,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
E=q
F=D
c:a4= *_i32(a,uint32(l2))
f=E
r=F
s=a4
b: *_u8(a,uint32(f+s+19))=uint8(r)
a5= *_i32(a,uint32(l2))
*_i32(a,uint32(a5)+16)=f
m.G0=g+16
return
d:e=Fn13251(m,l1,g+12,4)
a=m.M
if e!=0{goto l
}
w= *_i32(a,uint32(l2))
if w==0{goto m
}
au= *_i32(a,uint32(w)+16)
x=au+1
av= *_i32(a,uint32(l2)+4)
if uint32(x)<uint32(av){c=x
O=w
goto n
}
y=x
o:aw=Fn13743(m,l2,y,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l2))
c=y
O=ay
n:az=0
*_u8(a,uint32(c+O+19))=uint8(az)
P= *_i32(a,uint32(l2))
*_i32(a,uint32(P)+16)=c
k=c+1
aA= *_i32(a,uint32(l2)+4)
if uint32(aA)<=uint32(k){goto p
}
Q=P
q:aE=0
*_u8(a,uint32(k+Q+19))=uint8(aE)
R= *_i32(a,uint32(l2))
*_i32(a,uint32(R)+16)=k
l=c+2
aF= *_i32(a,uint32(l2)+4)
if uint32(aF)<=uint32(l){goto r
}
S=R
s:z=0
*_u8(a,uint32(S+l+19))=uint8(z)
T= *_i32(a,uint32(l2))
*_i32(a,uint32(T)+16)=l
n=c+3
aJ= *_i32(a,uint32(l2)+4)
if uint32(n)<uint32(aJ){f=n
r=z
s=T
goto b
}
aK=Fn13743(m,l2,n,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
E=n
F=z
goto c
l:ab=int32(*_u8(a,uint32(e)))
t= *_i32(a,uint32(l2))
if t==0{goto t
}
ac= *_i32(a,uint32(t)+16)
u=ac+1
ad= *_i32(a,uint32(l2)+4)
if uint32(u)<uint32(ad){b=u
G=t
goto u
}
v=u
v:ae=Fn13743(m,l2,v,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l2))
b=v
G=ag
u: *_u8(a,uint32(b+G+19))=uint8(ab)
H= *_i32(a,uint32(l2))
*_i32(a,uint32(H)+16)=b
ah=int32(*_u8(a,uint32(e)+1))
h=b+1
ai= *_i32(a,uint32(l2)+4)
if uint32(ai)<=uint32(h){goto w
}
I=H
x: *_u8(a,uint32(I+h+19))=uint8(ah)
J= *_i32(a,uint32(l2))
*_i32(a,uint32(J)+16)=h
am=int32(*_u8(a,uint32(e)+2))
i=b+2
an= *_i32(a,uint32(l2)+4)
if uint32(an)<=uint32(i){goto y
}
K=J
z: *_u8(a,uint32(i+K+19))=uint8(am)
L= *_i32(a,uint32(l2))
*_i32(a,uint32(L)+16)=i
N=int32(*_u8(a,uint32(e)+3))
j=b+3
ar= *_i32(a,uint32(l2)+4)
if uint32(j)<uint32(ar){f=j
r=N
s=L
goto b
}
as=Fn13743(m,l2,j,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
E=j
F=N
goto c
t:v=1
goto v
a:return
w:aj=Fn13743(m,l2,h,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l2))
I=al
goto x
y:ao=Fn13743(m,l2,i,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l2))
K=aq
goto z
m:y=1
goto o
p:aB=Fn13743(m,l2,k,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l2))
Q=aD
goto q
r:aG=Fn13743(m,l2,l,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l2))
S=aI
goto s
e:C=1
goto g
h:aT=Fn13743(m,l2,o,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l2))
W=aV
goto i
j:aY=Fn13743(m,l2,p,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l2))
Y=a0
goto k
}
func Fn8783(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,af,b,r,w,ag,l,ah,x,y,ai,z,aj,n,A,ak int32
var B,C,s,al,D,am,an,E,F,G,H,g,h,i,j,ao int32
var k,ap,aq,ar,as,I,at,J,au,c,av,t,K,L,N,O int32
var aw,ax,ay,az,P,aA,aB,d,o,Q,aC,R,S,e,T,p int32
var aD,U,aE,V,aF,W,aG,X,Y,u,v,Z,aH,aa,aI,ab int32
var aJ,q,ac,ad,aK,aL,aM int32
var aN,ae int64
f=0
af=m.G0
b=af-32
m.G0=b
*_i64(a,uint32(b)+24)=0
r= *_i32(a,uint32(l0)+28)
if uint32(r-4)<=4294967292{goto g
}
l=l0+48
ah=int32(*_u8(a,uint32(l0)+56))
if ah!=6{goto h
}
z= *_i32(a,uint32(l))
if z!=0{n=z
goto e
}
aj= *_i32(a,16)
B=aj
C=0
i:if r==1{k=f
goto c
}
s=l0- -64
al=int32(*_u8(a,uint32(l0)+72))
if al==4{goto j
}
D=2
am=Fn11526(m,s,b+24,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto f
}
g=9
h=s
i=D
j=0
d:Fn11503(m,g,i,0,j,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=b+32
return
c:if B==0{goto k
}
if k!=0{goto l
}
I=0
m:ae= *_i64(a,uint32(b)+24)
if 3<=uint64(ae){goto n
}
J=20
au= *_i32(a,uint32(base.I32_wrap_i64(ae)<<2)+uint32(_consts[95]))
c=Fn11250(m,C+J,b+J,I,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if c<0{goto o
}
P=Fn13257(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=P
Fn13263(m,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d= *_i32(a,uint32(l1))
o= *_i32(a,uint32(d)+20)
if c==0{goto p
}
Q=4
aC= *_i32(a,uint32(d)+16)
R=aC+o<<(uint(Q)%32)
S=0
if c!=1{goto q
}
v=R
Z=S
r:aH= *_i32(a,uint32(b)+20)
aa= *_i32(a,uint32(aH+Z<<2))
*_i32(a,uint32(v))=aa
aI= *_i32(a,uint32(aa)+4)
if aI&64!=0{goto s
}
ab=262
t: *_i32(a,uint32(v)+8)=ab
u:aJ= *_i32(a,uint32(d)+20)
q=o+c
ac=aJ
v: *_i32(a,uint32(d)+20)=q
ad=0
*_i32(a,uint32(d)+32)=ad
*_i64(a,uint32(d)+40)=base.I64_extend_i32_u(q)
aK= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=aK+(q-ac)
if c==ad{goto b
}
aL= *_i32(a,uint32(b)+20)
Fn11415(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
g:w=1
Fn11502(m,w,3)
a=m.M
ag=m.ExcPending
if ag==0{g=w
h=f
i=f
j=0
goto d
}
a:return
e:A= *_i32(a,uint32(n)+16)
ak=Fn37997(m,n+20)
a=m.M
if A==ak{B=A
C=n
goto i
}
g=9
h=l
i=1
j=16
goto d
h:x=1
y=Fn11520(m,l,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if y!=0{n=y
goto e
}
g=9
h=l
i=x
j=16
goto d
f:E=3
if r!=E{k=f
goto c
}
F=l0+80
G=9
H=int32(*_u8(a,uint32(l0)+88))
if H==G{goto w
}
if H==1{k=f
goto c
}
g=G
h=F
i=E
j=15
goto d
j:aN= *_i64(a,uint32(s))
*_i64(a,uint32(b)+24)=aN
goto f
w:k=F
goto c
k:Fn11516(m,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
l:aq= *(*int32)(unsafe.Add(a,_consts[96]))
ar=Fn13505(m,k,8450230,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
I=ar
goto m
n:Fn11511(m,2,8539302,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
o:t= *(*int32)(unsafe.Add(a,_consts[97]))
K= *(*int32)(unsafe.Add(a,_consts[98]))
if K==0{goto x
}
N=K
y:if uint32(t)<=76{goto z
}
O=0
A:aw=int32(*_u16(a,uint32(O<<1)+uint32(_consts[99])))
ax= *_i32(a,uint32(N)+20)
ay=Fn37851(m,aw+26781896,ax)
a=m.M
*_i32(a,uint32(b)+4)=ay
*_i32(a,uint32(b))=t
Fn10898(m,0,2,8632265,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:L=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=L
N=L
goto y
z:O=t
goto A
p:q=o
ac=o
goto v
q:e=R
T=S
p=Q
B:aD= *_i32(a,uint32(b)+20)
U= *_i32(a,uint32(aD+p-4))
*_i32(a,uint32(e))=U
aE= *_i32(a,uint32(U)+4)
if aE&64!=0{goto C
}
V=262
D: *_i32(a,uint32(e+8))=V
aF= *_i32(a,uint32(b)+20)
W= *_i32(a,uint32(aF+p))
*_i32(a,uint32(e+16))=W
aG= *_i32(a,uint32(W)+4)
if aG&64!=0{goto E
}
X=262
F: *_i32(a,uint32(e+24))=X
Y=e+32
u=T+2
if c&2147483646!=u{e=Y
T=u
p=p+8
goto B
}
if c&1==0{goto u
}
v=Y
Z=u
goto r
C:V=6
goto D
E:X=6
goto F
s:ab=6
goto t
}
func Fn8819(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,P,b,u,v,Q,w,R,S,n,T,U,V,W,x,y int32
var z,A,i,X,o,B,C,Y,D,j,Z,aa,E,ab,ac,p int32
var q,r,s,ad,g,e,ae,af,F,ag,ah,ai,aj,G,c,ak int32
var H,al,am,an,ao,d,ap,aq,ar,h,as,at,f,au,I,av int32
var aw,k int32
var ax,t,J,K,L,N,O int64
l=0
P=m.G0
b=P-16
m.G0=b
*_i64(a,uint32(b)+8)=1024
*_i32(a,uint32(b)+4)=l
u= *_i32(a,uint32(l0)+28)
if uint32(u-3)<=4294967293{goto h
}
w=l0+48
R=int32(*_u8(a,uint32(l0)+56))
if R==9{goto i
}
j:x=1
y= *(*int32)(unsafe.Add(a,_consts[5]))
if y!=0{goto k
}
z=9
l:if y!=0{goto m
}
A=14
n:p=z
q=w
r=x
s=A
d:Fn11503(m,p,r,0,s,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:m.G0=b+16
return
e:Fn11185(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
t= *_i64(a,uint32(b)+8)
if t<=0{goto o
}
J=4026531840
if uint64(J)<=uint64(t){goto p
}
K=t
q:G=base.I32_wrap_i64(K)
c=Fn11462(m,(G+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c)+16)=G
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
H=c+20
L=4026531840
N= *_i64(a,uint32(b)+8)
if L<=N{goto r
}
O=N
s:al=Fn11221(m,i,H,base.I32_wrap_i64(O),b+4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn11188(m,i)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if al==0{goto t
}
d= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(b)+8)
if uint32(d)<uint32(int32(uint32(ap)>>1)){goto u
}
*_i32(a,uint32(c)+16)=d
k=c
c: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
goto b
v:ax= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=ax
goto e
w:g= *_i32(a,uint32(b)+4)
e=Fn11476(m,g,1,24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if e==0{goto x
}
*_i32(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
F=e+20
if g!=0{goto y
}
z:ag=0
*_u8(a,uint32(g+F))=uint8(ag)
Fn11415(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
goto b
h:v=1
Fn11502(m,v,2)
a=m.M
Q=m.ExcPending
if Q==0{p=v
q=l
r=0
s=l
goto d
}
a:return
f:i= *_i32(a,uint32(n)+20)
if u==1{goto A
}
o=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B==4{goto v
}
C=1
if B!=C{goto B
}
*_i64(a,uint32(b)+8)=0
Fn11185(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
C:D=0
j=Fn11221(m,i,D,D,b+4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn11188(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if j!=0{goto w
}
*_i32(a,uint32(l1)+8)=2
goto b
i:S= *(*int32)(unsafe.Add(a,_consts[42]))
n= *_i32(a,uint32(w))
T= *_i32(a,uint32(n)+16)
if S==T{goto f
}
U= *(*int32)(unsafe.Add(a,_consts[43]))
V= *_i32(a,uint32(n)+16)
if U==V{goto f
}
Fn11510(m,1,8987137,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto j
k:z=x
goto l
m:A=0
goto n
B:E=2
ab=Fn11526(m,o,b+8,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto e
}
p=9
q=o
r=E
s=C
goto d
A:Fn11185(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto C
x:Fn11415(m,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
y:base.MemoryCopy(m,F,j,g)
goto z
o:Fn11511(m,2,9435437,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
p:K=J
goto q
r:O=L
goto s
t:Fn11415(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
u:aq=int32(*_u8(a,uint32(c)+4))
if aq&64!=0{goto g
}
ar= *_i32(a,uint32(c))
if ar!=1{goto g
}
h=Fn11467(m,c,1,d,24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=d
at= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=at& -513
k=h
goto c
g:f=Fn11462(m,(d+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
I=d+1
if I!=0{goto D
}
E:av=int32(*_u8(a,uint32(c)+4))
if av&64!=0{k=f
goto c
}
aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw-1
k=f
goto c
D:base.MemoryCopy(m,f+20,H,I)
goto E
}
func Fn9067(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,n,c,k,o,Q,R,f,S,p,q,r,T,U,ao,V int64
var s,t,ap,W,X,Y,Z,aa,ab,ac,u,v,aq,w int64
var d,b,ar,as,at,x,y,z,A,ad,h,au,e,av,aw,B int32
var ax,C,D,l,E,ae,g,F,af,ag,i,G,j,H,I,J int32
var ah,K,L,N,ai,ay,az,aj,ak,al,am,O,an,aA,aB,aC int32
P=0
d=m.G0
b=d+ -64
m.G0=b
n=1
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=n
ar= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d+-48))=d+ -32
*_i32(a,uint32(b))=d+ -4
*_i32(a,uint32(b)+4)=d+ -8
*_i32(a,uint32(b)+8)=d+ -16
*_i32(a,uint32(b)+12)=d+ -24
as=Fn11538(m,ar,8794505,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto b
}
x= *_i32(a,uint32(b)+56)
y= *_i32(a,uint32(x)+16)
c= *_i64(a,uint32(b)+48)
z= *_i32(a,uint32(b)+60)
A= *_i32(a,uint32(z)+16)
if A==0{goto d
}
k= *_i64(a,uint32(b)+32)
if y==0{goto e
}
o= *_i64(a,uint32(b)+40)
ad=base.B2i32(c==o)&base.B2i32(k==o)&base.B2i32(uint32(A)<uint32(y))
if ad!=0{goto f
}
h=x
g:au= *_i32(a,uint32(h)+16)
e=Fn11476(m,au+1,8,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e==0{goto b
}
aw= *_i32(a,uint32(h)+16)
B=Fn11476(m,aw+1,8,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if B==0{goto h
}
if ad!=0{goto i
}
C=z
j:D=1
l= *_i32(a,uint32(h)+16)
E=l+D
if uint32(E)<=uint32(D){goto k
}
ae=E
l:Q=base.I64_extend_i32_u(ae)
R=Q&3
if 4<=uint32(E){goto m
}
q=P
n:F=e+base.I32_wrap_i64(q)<<3
r=c*q
T=R
o: *_i64(a,uint32(F))=r
U=T-1
if U!=0{F=F+8
r=r+c
T=U
goto o
}
p:af= *_i32(a,uint32(C)+16)
if af==0{goto q
}
ag=20
ao= *_i64(a,uint32(e))
G=e
s=ao
H=B
J=0
i=G
V=s
j=H
I=J
r:t=V+k
*_i64(a,uint32(j))=t
if l!=0{goto s
}
t:am=I+1
if am!=af{G=j
s=t
H=i
J=am
i=G
V=s
j=H
I=J
goto r
}
O=j
an=i
u:aq= *_i64(a,uint32(O+l<<3))
Fn11415(m,O)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn11415(m,an)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
w=aq
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=w
b:m.G0=b- -64
return
a:return
h:Fn11415(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
d:w=c*base.I64_extend_i32_u(y)
goto c
e:w=k*base.I64_extend_i32_u(A)
goto c
f:h=z
goto g
i:C=x
goto j
k:ae=D
goto l
m:g=e
f=0
S=P
v: *_i64(a,uint32(g))=f
*_i64(a,uint32(g+24))=f+c*3
*_i64(a,uint32(g+16))=f+c<<1
*_i64(a,uint32(g+8))=f+c
p=S+4
if Q&4294967292!=p{g=g+32
f=f+c<<2
S=p
goto v
}
if R==0{goto p
}
q=p
goto n
q:O=e
an=B
goto u
s:ah=8
ap= *_i64(a,uint32(i))
K=i+ah
W=ap
L=j+ah
N=h+ag
X=t
ai=l
w:Y=c+X
Z= *_i64(a,uint32(K))
aa=Z+k
ay=int32(*_u8(a,uint32(I+(C+ag))))
az=int32(*_u8(a,uint32(N)))
if ay!=az{goto x
}
ab=0
y:ac=ab+W
if aa<ac{goto z
}
u=ac
A:if Y<u{goto B
}
v=u
C: *_i64(a,uint32(L))=v
aj=1
ak=8
al=ai-aj
if al!=0{K=K+ak
W=Z
L=L+ak
N=N+aj
X=v
ai=al
goto w
}
goto t
x:ab=o
goto y
z:u=aa
goto A
B:v=Y
goto C
}
func Fn9139(m*base.Module,l0 int32,l1 int32){a:=m.M
var c7,dR,c,c8,c9,dS,cR,dT,da,db,dU,dc,cj,dV,dW,dd int32
var de,df,dg,dh,dX,ck,di,ax,dY,dj,dZ,cS,k,d0,cT,dk int32
var cU,dl,ay,d,d1,d2,d3,d4,f,dm,l,p,az,cV,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var aS,aT,cl,q,r,cm,s,cn,t,u,v,w,x,y,z,A int32
var B,C,aU,D,E,co,F,cp,G,cq,H,I,J,K,L,N int32
var O,P,Q,R,S,aV,cr,dn,aW,aX,cs,aY,aZ,ct,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,h,cu,bd,cv,be int32
var cw,bf,cx,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,cy,cW,do int32
var dp,dq,dr,ds,dt,bq,cX,e,d5,d6,d7,d8,g,du,n,T int32
var br,cY,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,bL,cz,U,V,cA,W,cB,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,bM,ah,ai,cC,aj,cD,ak,cE,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,bN,cF,dv,bO,bP,cG,bQ int32
var bR,cH,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,i int32
var cI,b5,cJ,b6,cK,b7,cL,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var ch,cM,cZ,dw,dx,dy,dz,dA,dB,dC,dD,c0,dE,d9,ea,eb int32
var ec,ed,j,b,ci,dF,dG,c1,ee,dH,cN,dI,ef,eg,dJ,dK int32
var dL,dM,dN,eh,ei,ej,ek,cO,el,em,en,eo,ep,eq,er,es int32
var et,eu,ev,ew,ex,ey,ez,eA,eB,eC,o,eD,eE,aw,eF,cP int32
var cQ,dO,eG,eH,c2,eI,eJ,dP,eK,dQ,c3,c4,c5,c6,eL int32
var eM,eN int64
_,_,_=ec,ef,ei
c7=0
dR=m.G0
c=dR-1200
m.G0=c
c8= *_i32(a,uint32(l0)+28)
if uint32(c8-3)<=4294967293{goto h
}
cR=l0+48
dT=int32(*_u8(a,uint32(l0)+56))
if dT!=6{goto i
}
dc= *_i32(a,uint32(cR))
if dc!=0{cj=dc
goto f
}
dd=0
j:if c8==1{ck=0
goto c
}
de=int32(*_u8(a,uint32(l0)+72))
if de==3{ck=1
goto c
}
df=2
if de!=df{goto k
}
ck=0
c:di=0
ax=Fn11241(m,dd+20,9137603,8,di,di)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if ax==0{goto l
}
*_i64(a,uint32(c)+24)=1167088121787636990
*_i64(a,uint32(c)+16)= -1167088121787636991
*_i64(a,uint32(c)+8)=0
dj=Fn11211(m,ax,c+176,1024)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if 0<dj{goto m
}
n:ea=Fn11213(m,ax)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn11207(m,ax,3)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
j=c+160
b=c+8
ci=c+32
dF= *_i32(a,uint32(b))
dG=63
c1=dF&dG
ee=128
*_u8(a,uint32(ci+c1))=uint8(ee)
dH=c1+1
cN=c1^dG
if 7<uint32(cN){goto o
}
if cN!=0{goto p
}
q:dI=64
ef=Fn9135(m,b,ci,dI)
a=m.M
eg= *_i32(a,uint32(b))
dJ=dI
dK=eg
dL=0
r:dM=dJ-8
if dM!=0{goto s
}
t:dN=dK<<3
*_i32(a,uint32(b)+80)=dN
*_i32(a,uint32(b))=dN
eh= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+84)=eh
ei=Fn9135(m,b,ci,64)
a=m.M
ej= *_i32(a,uint32(b)+8)
*_u8(a,uint32(j))=uint8(ej)
ek= *_i32(a,uint32(b)+8)
cO=8
el=int32(uint32(ek)>>(uint(cO)%32))
*_u8(a,uint32(j)+1)=uint8(el)
em=int32(*_u16(a,uint32(b)+10))
*_u8(a,uint32(j)+2)=uint8(em)
en=int32(*_u8(a,uint32(b)+11))
*_u8(a,uint32(j)+3)=uint8(en)
eo= *_i32(a,uint32(b)+12)
*_u8(a,uint32(j)+4)=uint8(eo)
ep= *_i32(a,uint32(b)+12)
eq=int32(uint32(ep)>>(uint(cO)%32))
*_u8(a,uint32(j)+5)=uint8(eq)
er=int32(*_u16(a,uint32(b)+14))
*_u8(a,uint32(j)+6)=uint8(er)
es=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(j)+7)=uint8(es)
et= *_i32(a,uint32(b)+16)
*_u8(a,uint32(j)+8)=uint8(et)
eu= *_i32(a,uint32(b)+16)
ev=int32(uint32(eu)>>(uint(cO)%32))
*_u8(a,uint32(j)+9)=uint8(ev)
ew=int32(*_u16(a,uint32(b)+18))
*_u8(a,uint32(j)+10)=uint8(ew)
ex=int32(*_u8(a,uint32(b)+19))
*_u8(a,uint32(j)+11)=uint8(ex)
ey= *_i32(a,uint32(b)+20)
*_u8(a,uint32(j)+12)=uint8(ey)
ez= *_i32(a,uint32(b)+20)
eA=int32(uint32(ez)>>(uint(cO)%32))
*_u8(a,uint32(j)+13)=uint8(eA)
eB=int32(*_u16(a,uint32(b)+22))
*_u8(a,uint32(j)+14)=uint8(eB)
eC=int32(*_u8(a,uint32(b)+23))
*_u8(a,uint32(j)+15)=uint8(eC)
Fn30705(m,b,152)
a=m.M
if ea==0{goto u
}
if ck!=0{goto v
}
aw=Fn11440(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
*_i32(a,uint32(aw)+16)=32
*_i64(a,uint32(aw)+8)=0
*_i64(a,uint32(aw))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aw
cP=aw+20
cQ=c+160
dO=16
w:eG=int32(*_u8(a,uint32(cQ)))
eH=int32(*_u8(a,uint32(int32(uint32(eG)>>4))+uint32(_consts[100])))
*_u8(a,uint32(cP))=uint8(eH)
c2=1
eI=int32(*_u8(a,uint32(cQ)))
eJ=int32(*_u8(a,uint32(eI&15)+uint32(_consts[100])))
*_u8(a,uint32(cP+c2))=uint8(eJ)
dP=dO-c2
if dP!=0{cP=cP+2
cQ=cQ+c2
dO=dP
goto w
}
eK=0
*_u8(a,uint32(aw)+52)=uint8(eK)
b:m.G0=c+1200
return
d:Fn11503(m,c3,c5,0,c6,c4)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
goto b
h:c9=1
Fn11502(m,c9,2)
a=m.M
dS=m.ExcPending
if dS==0{c3=c9
c4=c7
c5=c7
c6=0
goto d
}
a:return
g:c3=9
c4=cR
c5=dQ
c6=16
goto d
f:dV= *_i32(a,uint32(cj)+16)
dW=Fn37997(m,cj+20)
a=m.M
if dV==dW{dd=cj
goto j
}
dQ=1
goto g
i:da=1
db=Fn11520(m,cR,da)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if db!=0{cj=db
goto f
}
dQ=da
goto g
x:ck=base.B2i32(dh!=0)
goto c
k:dg=l0- -64
dh=Fn11523(m,dg,2)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dh!=2{goto x
}
c3=9
c4=dg
c5=2
c6=df
goto d
l: *_i32(a,uint32(l1)+8)=2
goto b
m:cS=c+32
k=dj
y:d0= *_i32(a,uint32(c)+12)
cT= *_i32(a,uint32(c)+8)
dk=(cT+k)&536870911
*_i32(a,uint32(c)+8)=dk
*_i32(a,uint32(c)+12)=d0+int32(uint32(k)>>29)+base.B2i32(uint32(dk)<uint32(cT))
cU=cT&63
if cU!=0{goto z
}
bq=k
cX=c+176
A:if uint32(bq)<64{goto B
}
e=c+8
d5= *_i32(a,uint32(e)+20)
d6= *_i32(a,uint32(e)+16)
d7= *_i32(a,uint32(e)+12)
d8= *_i32(a,uint32(e)+8)
g=cX
du=bq&2147483584
n=d7
T=d6
br=d5
cY=d8
C:bs= *_i32(a,uint32(g))
*_i32(a,uint32(e)+88)=bs
bt=4
bu= *_i32(a,uint32(g+bt))
*_i32(a,uint32(e)+92)=bu
bv= *_i32(a,uint32(g+8))
*_i32(a,uint32(e)+96)=bv
bw=12
bx= *_i32(a,uint32(g+bw))
*_i32(a,uint32(e)+100)=bx
by=16
bz= *_i32(a,uint32(g+by))
*_i32(a,uint32(e)+104)=bz
bA=20
bB= *_i32(a,uint32(g+bA))
*_i32(a,uint32(e)+108)=bB
bC= *_i32(a,uint32(g+24))
*_i32(a,uint32(e)+112)=bC
bD= *_i32(a,uint32(g+28))
*_i32(a,uint32(e)+116)=bD
bE= *_i32(a,uint32(g+32))
*_i32(a,uint32(e)+120)=bE
bF= *_i32(a,uint32(g+36))
*_i32(a,uint32(e)+124)=bF
bG= *_i32(a,uint32(g+40))
*_i32(a,uint32(e)+128)=bG
bH= *_i32(a,uint32(g+44))
*_i32(a,uint32(e)+132)=bH
bI= *_i32(a,uint32(g+48))
*_i32(a,uint32(e)+136)=bI
bJ= *_i32(a,uint32(g+52))
*_i32(a,uint32(e)+140)=bJ
bK= *_i32(a,uint32(g+56))
*_i32(a,uint32(e)+144)=bK
bL= *_i32(a,uint32(g+60))
*_i32(a,uint32(e)+148)=bL
cz=7
U=base.I32_rotl(bs+(cY+(n&(T^br)^br))-680876936,cz)+n
V=base.I32_rotl(br+bu+(U&(n^T)^T)-389564586,bw)+U
cA=17
W=base.I32_rotl(T+bv+(V&(U^n)^n)+606105819,cA)+V
cB=22
X=base.I32_rotl(n+bx+(W&(U^V)^U)-1044525330,cB)+W
Y=base.I32_rotl(U+bz+(X&(V^W)^V)-176418897,cz)+X
Z=base.I32_rotl(V+bB+(Y&(X^W)^W)+1200080426,bw)+Y
aa=base.I32_rotl(bC+W+(Z&(X^Y)^X)-1473231341,cA)+Z
ab=base.I32_rotl(X+bD+(aa&(Y^Z)^Y)-45705983,cB)+aa
ac=base.I32_rotl(Y+bE+(ab&(Z^aa)^Z)+1770035416,cz)+ab
ad=base.I32_rotl(Z+bF+(ac&(ab^aa)^aa)-1958414417,bw)+ac
ae=base.I32_rotl(bG+aa+(ad&(ab^ac)^ab)-42063,cA)+ad
af=base.I32_rotl(ab+bH+(ae&(ac^ad)^ac)-1990404162,cB)+ae
ag=base.I32_rotl(ac+bI+(af&(ad^ae)^ad)+1804603682,cz)+af
bM=base.I32_rotl(ad+bJ+(ag&(af^ae)^ae)-40341101,bw)+ag
ah=base.I32_rotl(bK+ae+(bM&(af^ag)^af)-1502002290,cA)+bM
ai=base.I32_rotl(af+bL+(ah&(ag^bM)^ag)+1236535329,cB)+ah
cC=5
aj=base.I32_rotl(ag+bu+((ai^ah)&bM^ah)-165796510,cC)+ai
cD=9
ak=base.I32_rotl(bM+bC+((aj^ai)&ah^ai)-1069501632,cD)+aj
cE=14
al=base.I32_rotl(bH+ah+((ak^aj)&ai^aj)+643717713,cE)+ak
am=base.I32_rotl(ai+bs+((ak^al)&aj^ak)-373897302,bA)+al
an=base.I32_rotl(aj+bB+((am^al)&ak^al)-701558691,cC)+am
ao=base.I32_rotl(ak+bG+((an^am)&al^am)+38016083,cD)+an
ap=base.I32_rotl(bL+al+((ao^an)&am^an)-660478335,cE)+ao
aq=base.I32_rotl(am+bz+((ao^ap)&an^ao)-405537848,bA)+ap
ar=base.I32_rotl(an+bF+((aq^ap)&ao^ap)+568446438,cC)+aq
as=base.I32_rotl(ao+bK+((ar^aq)&ap^aq)-1019803690,cD)+ar
at=base.I32_rotl(bx+ap+((as^ar)&aq^ar)-187363961,cE)+as
au=base.I32_rotl(aq+bE+((as^at)&ar^as)+1163531501,bA)+at
av=base.I32_rotl(ar+bJ+((au^at)&as^at)-1444681467,cC)+au
bN=base.I32_rotl(as+bv+((av^au)&at^au)-51403784,cD)+av
cF=base.I32_rotl(bD+at+((bN^av)&au^av)+1735328473,cE)+bN
dv=bN^cF
bO=base.I32_rotl(au+bI+(av&dv^bN)-1926607734,bA)+cF
bP=base.I32_rotl(av+bB+(dv^bO)-378558,bt)+bO
cG=11
bQ=base.I32_rotl(bN+bE+(bO^cF^bP)-2022574463,cG)+bP
bR=base.I32_rotl(bH+cF+(bP^bO^bQ)+1839030562,by)+bQ
cH=23
bS=base.I32_rotl(bO+bK+(bP^bQ^bR)-35309556,cH)+bR
bT=base.I32_rotl(bP+bu+(bS^(bQ^bR))-1530992060,bt)+bS
bU=base.I32_rotl(bQ+bz+(bS^bR^bT)+1272893353,cG)+bT
bV=base.I32_rotl(bD+bR+(bT^bS^bU)-155497632,by)+bU
bW=base.I32_rotl(bS+bG+(bT^bU^bV)-1094730640,cH)+bV
bX=base.I32_rotl(bT+bJ+(bW^(bU^bV))+681279174,bt)+bW
bY=base.I32_rotl(bU+bs+(bW^bV^bX)-358537222,cG)+bX
bZ=base.I32_rotl(bx+bV+(bX^bW^bY)-722521979,by)+bY
b0=base.I32_rotl(bW+bC+(bX^bY^bZ)+76029189,cH)+bZ
b1=base.I32_rotl(bX+bF+(b0^(bY^bZ))-640364487,bt)+b0
b2=base.I32_rotl(bY+bI+(b0^bZ^b1)-421815835,cG)+b1
b3=base.I32_rotl(bL+bZ+(b1^b0^b2)+530742520,by)+b2
b4=base.I32_rotl(b0+bv+(b1^b2^b3)-995338651,cH)+b3
i= -1
cI=6
b5=base.I32_rotl(b1+bs+(b4|(b2^i)^b3)-198630844,cI)+b4
cJ=10
b6=base.I32_rotl(b2+bD+(b5|(b3^i)^b4)+1126891415,cJ)+b5
cK=15
b7=base.I32_rotl(bK+b3+(b6|(b4^i)^b5)-1416354905,cK)+b6
cL=21
b8=base.I32_rotl(b4+bB+(b7|(b5^i)^b6)-57434055,cL)+b7
b9=base.I32_rotl(b5+bI+(b8|(b6^i)^b7)+1700485571,cI)+b8
ca=base.I32_rotl(b6+bx+(b9|(b7^i)^b8)-1894986606,cJ)+b9
cb=base.I32_rotl(bG+b7+(ca|(b8^i)^b9)-1051523,cK)+ca
cc=base.I32_rotl(b8+bu+(cb|(b9^i)^ca)-2054922799,cL)+cb
cd=base.I32_rotl(b9+bE+(cc|(ca^i)^cb)+1873313359,cI)+cc
ce=base.I32_rotl(ca+bL+(cd|(cb^i)^cc)-30611744,cJ)+cd
cf=base.I32_rotl(bC+cb+(ce|(cc^i)^cd)-1560198380,cK)+ce
cg=base.I32_rotl(cc+bJ+(cf|(cd^i)^ce)+1309151649,cL)+cf
ch=base.I32_rotl(cd+bz+(cg|(ce^i)^cf)-145523070,cI)+cg
cM=base.I32_rotl(ce+bH+(ch|(cf^i)^cg)-1120210379,cJ)+ch
cZ=base.I32_rotl(bv+cf+(cM|(cg^i)^ch)+718787259,cK)+cM
dw=n+cZ+base.I32_rotl(cg+bF+(cZ|(ch^i)^cM)-343485551,cL)
dx=cZ+T
dy=cM+br
dz=ch+cY
dA= -64
dB=g-dA
dC=du+dA
if dC!=0{g=dB
du=dC
n=dw
T=dx
br=dy
cY=dz
goto C
}
*_i32(a,uint32(e)+20)=dy
*_i32(a,uint32(e)+16)=dx
*_i32(a,uint32(e)+12)=dw
*_i32(a,uint32(e)+8)=dz
dD=dB
c0=bq&63
D:if c0==0{goto e
}
base.MemoryCopy(m,cS,dD,c0)
e:dE=Fn11211(m,ax,c+176,1024)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if 0<dE{k=dE
goto y
}
goto n
z:dl=cU+cS
ay=64-cU
if uint32(k)<uint32(ay){goto E
}
if ay!=0{goto F
}
G:d=c+8
d1= *_i32(a,uint32(d)+20)
d2= *_i32(a,uint32(d)+16)
d3= *_i32(a,uint32(d)+12)
d4= *_i32(a,uint32(d)+8)
f=cS
dm=64
l=d3
p=d2
az=d1
cV=d4
H:aA= *_i32(a,uint32(f))
*_i32(a,uint32(d)+88)=aA
aB=4
aC= *_i32(a,uint32(f+aB))
*_i32(a,uint32(d)+92)=aC
aD= *_i32(a,uint32(f+8))
*_i32(a,uint32(d)+96)=aD
aE=12
aF= *_i32(a,uint32(f+aE))
*_i32(a,uint32(d)+100)=aF
aG=16
aH= *_i32(a,uint32(f+aG))
*_i32(a,uint32(d)+104)=aH
aI=20
aJ= *_i32(a,uint32(f+aI))
*_i32(a,uint32(d)+108)=aJ
aK= *_i32(a,uint32(f+24))
*_i32(a,uint32(d)+112)=aK
aL= *_i32(a,uint32(f+28))
*_i32(a,uint32(d)+116)=aL
aM= *_i32(a,uint32(f+32))
*_i32(a,uint32(d)+120)=aM
aN= *_i32(a,uint32(f+36))
*_i32(a,uint32(d)+124)=aN
aO= *_i32(a,uint32(f+40))
*_i32(a,uint32(d)+128)=aO
aP= *_i32(a,uint32(f+44))
*_i32(a,uint32(d)+132)=aP
aQ= *_i32(a,uint32(f+48))
*_i32(a,uint32(d)+136)=aQ
aR= *_i32(a,uint32(f+52))
*_i32(a,uint32(d)+140)=aR
aS= *_i32(a,uint32(f+56))
*_i32(a,uint32(d)+144)=aS
aT= *_i32(a,uint32(f+60))
*_i32(a,uint32(d)+148)=aT
cl=7
q=base.I32_rotl(aA+(cV+(l&(p^az)^az))-680876936,cl)+l
r=base.I32_rotl(az+aC+(q&(l^p)^p)-389564586,aE)+q
cm=17
s=base.I32_rotl(p+aD+(r&(q^l)^l)+606105819,cm)+r
cn=22
t=base.I32_rotl(l+aF+(s&(q^r)^q)-1044525330,cn)+s
u=base.I32_rotl(q+aH+(t&(r^s)^r)-176418897,cl)+t
v=base.I32_rotl(r+aJ+(u&(t^s)^s)+1200080426,aE)+u
w=base.I32_rotl(aK+s+(v&(t^u)^t)-1473231341,cm)+v
x=base.I32_rotl(t+aL+(w&(u^v)^u)-45705983,cn)+w
y=base.I32_rotl(u+aM+(x&(v^w)^v)+1770035416,cl)+x
z=base.I32_rotl(v+aN+(y&(x^w)^w)-1958414417,aE)+y
A=base.I32_rotl(aO+w+(z&(x^y)^x)-42063,cm)+z
B=base.I32_rotl(x+aP+(A&(y^z)^y)-1990404162,cn)+A
C=base.I32_rotl(y+aQ+(B&(z^A)^z)+1804603682,cl)+B
aU=base.I32_rotl(z+aR+(C&(B^A)^A)-40341101,aE)+C
D=base.I32_rotl(aS+A+(aU&(B^C)^B)-1502002290,cm)+aU
E=base.I32_rotl(B+aT+(D&(C^aU)^C)+1236535329,cn)+D
co=5
F=base.I32_rotl(C+aC+((E^D)&aU^D)-165796510,co)+E
cp=9
G=base.I32_rotl(aU+aK+((F^E)&D^E)-1069501632,cp)+F
cq=14
H=base.I32_rotl(aP+D+((G^F)&E^F)+643717713,cq)+G
I=base.I32_rotl(E+aA+((G^H)&F^G)-373897302,aI)+H
J=base.I32_rotl(F+aJ+((I^H)&G^H)-701558691,co)+I
K=base.I32_rotl(G+aO+((J^I)&H^I)+38016083,cp)+J
L=base.I32_rotl(aT+H+((K^J)&I^J)-660478335,cq)+K
N=base.I32_rotl(I+aH+((K^L)&J^K)-405537848,aI)+L
O=base.I32_rotl(J+aN+((N^L)&K^L)+568446438,co)+N
P=base.I32_rotl(K+aS+((O^N)&L^N)-1019803690,cp)+O
Q=base.I32_rotl(aF+L+((P^O)&N^O)-187363961,cq)+P
R=base.I32_rotl(N+aM+((P^Q)&O^P)+1163531501,aI)+Q
S=base.I32_rotl(O+aR+((R^Q)&P^Q)-1444681467,co)+R
aV=base.I32_rotl(P+aD+((S^R)&Q^R)-51403784,cp)+S
cr=base.I32_rotl(aL+Q+((aV^S)&R^S)+1735328473,cq)+aV
dn=aV^cr
aW=base.I32_rotl(R+aQ+(S&dn^aV)-1926607734,aI)+cr
aX=base.I32_rotl(S+aJ+(dn^aW)-378558,aB)+aW
cs=11
aY=base.I32_rotl(aV+aM+(aW^cr^aX)-2022574463,cs)+aX
aZ=base.I32_rotl(aP+cr+(aX^aW^aY)+1839030562,aG)+aY
ct=23
a0=base.I32_rotl(aW+aS+(aX^aY^aZ)-35309556,ct)+aZ
a1=base.I32_rotl(aX+aC+(a0^(aY^aZ))-1530992060,aB)+a0
a2=base.I32_rotl(aY+aH+(a0^aZ^a1)+1272893353,cs)+a1
a3=base.I32_rotl(aL+aZ+(a1^a0^a2)-155497632,aG)+a2
a4=base.I32_rotl(a0+aO+(a1^a2^a3)-1094730640,ct)+a3
a5=base.I32_rotl(a1+aR+(a4^(a2^a3))+681279174,aB)+a4
a6=base.I32_rotl(a2+aA+(a4^a3^a5)-358537222,cs)+a5
a7=base.I32_rotl(aF+a3+(a5^a4^a6)-722521979,aG)+a6
a8=base.I32_rotl(a4+aK+(a5^a6^a7)+76029189,ct)+a7
a9=base.I32_rotl(a5+aN+(a8^(a6^a7))-640364487,aB)+a8
ba=base.I32_rotl(a6+aQ+(a8^a7^a9)-421815835,cs)+a9
bb=base.I32_rotl(aT+a7+(a9^a8^ba)+530742520,aG)+ba
bc=base.I32_rotl(a8+aD+(a9^ba^bb)-995338651,ct)+bb
h= -1
cu=6
bd=base.I32_rotl(a9+aA+(bc|(ba^h)^bb)-198630844,cu)+bc
cv=10
be=base.I32_rotl(ba+aL+(bd|(bb^h)^bc)+1126891415,cv)+bd
cw=15
bf=base.I32_rotl(aS+bb+(be|(bc^h)^bd)-1416354905,cw)+be
cx=21
bg=base.I32_rotl(bc+aJ+(bf|(bd^h)^be)-57434055,cx)+bf
bh=base.I32_rotl(bd+aQ+(bg|(be^h)^bf)+1700485571,cu)+bg
bi=base.I32_rotl(be+aF+(bh|(bf^h)^bg)-1894986606,cv)+bh
bj=base.I32_rotl(aO+bf+(bi|(bg^h)^bh)-1051523,cw)+bi
bk=base.I32_rotl(bg+aC+(bj|(bh^h)^bi)-2054922799,cx)+bj
bl=base.I32_rotl(bh+aM+(bk|(bi^h)^bj)+1873313359,cu)+bk
bm=base.I32_rotl(bi+aT+(bl|(bj^h)^bk)-30611744,cv)+bl
bn=base.I32_rotl(aK+bj+(bm|(bk^h)^bl)-1560198380,cw)+bm
bo=base.I32_rotl(bk+aR+(bn|(bl^h)^bm)+1309151649,cx)+bn
bp=base.I32_rotl(bl+aH+(bo|(bm^h)^bn)-145523070,cu)+bo
cy=base.I32_rotl(bm+aP+(bp|(bn^h)^bo)-1120210379,cv)+bp
cW=base.I32_rotl(aD+bn+(cy|(bo^h)^bp)+718787259,cw)+cy
do=l+cW+base.I32_rotl(bo+aN+(cW|(bp^h)^cy)-343485551,cx)
dp=cW+p
dq=cy+az
dr=bp+cV
ds= -64
dt=dm+ds
if dt!=0{f=f-ds
dm=dt
l=do
p=dp
az=dq
cV=dr
goto H
}
*_i32(a,uint32(d)+20)=dq
*_i32(a,uint32(d)+16)=dp
*_i32(a,uint32(d)+12)=do
*_i32(a,uint32(d)+8)=dr
bq=k-ay
cX=c+176+ay
goto A
E:if k==0{goto e
}
base.MemoryCopy(m,dl,c+176,k)
goto e
F:base.MemoryCopy(m,dl,c+176,ay)
goto G
B:dD=cX
c0=bq
goto D
o:dJ=cN
dK=dF
dL=dH
goto r
p:base.MemoryFill(m,ci+dH,int32(0),cN)
goto q
s:base.MemoryFill(m,ci+dL,int32(0),dM)
goto t
u: *_i32(a,uint32(l1)+8)=2
goto b
v:o=Fn11438(m)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
*_i32(a,uint32(o)+16)=16
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
eE=0
*_u8(a,uint32(o)+36)=uint8(eE)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=o
eM= *_i64(a,uint32(c)+160)
*_i64(a,uint32(o)+20)=eM
eN= *_i64(a,uint32(c)+168)
*_i64(a,uint32(o)+28)=eN
goto b
}
func Fn9144(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,g,h,i,C,f,D,j,E,F,k,l,n,o,G int32
var p,q,d,r,H,s,c,t,u,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var v,ac,w,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int64
var aq,x,e,y,z,A,ar,as,at,au,av,aw,ax,ay,az,aA int64
var aB,aC,aD,aE,aF,aG,aH int64
B=m.G0
b=B-96
m.G0=b
*_i64(a,uint32(b))=0
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto e
}
if g==0{q=1
goto b
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==4{goto f
}
j=1
E=Fn11526(m,f,b,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto g
}
k=j
l=9
n=f
h:o=0
Fn11503(m,l,k,o,o,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b+96
return
b:d=b+8
r=0
base.MemoryFill(m,d,r,int32(88))
H=m.G0
s=128
c=H-s
m.G0=c
base.MemoryFill(m,c,r,s)
t=m.Gophper.Host_usage(m,base.B2i32(q==2),c)
a=m.M
if t!=0{goto i
}
ad= *_i64(a,uint32(c)+120)
*_u32(a,uint32(d)+84)=uint32(ad)
ae= *_i64(a,uint32(c)+112)
*_u32(a,uint32(d)+80)=uint32(ae)
af= *_i64(a,uint32(c)+104)
*_u32(a,uint32(d)+76)=uint32(af)
ag= *_i64(a,uint32(c)+96)
*_u32(a,uint32(d)+72)=uint32(ag)
ah= *_i64(a,uint32(c)+88)
*_u32(a,uint32(d)+68)=uint32(ah)
ai= *_i64(a,uint32(c)+80)
*_u32(a,uint32(d)+64)=uint32(ai)
aj= *_i64(a,uint32(c)+72)
*_u32(a,uint32(d)+60)=uint32(aj)
ak= *_i64(a,uint32(c)+64)
*_u32(a,uint32(d)+56)=uint32(ak)
al= *_i64(a,uint32(c)+56)
*_u32(a,uint32(d)+52)=uint32(al)
am= *_i64(a,uint32(c)+48)
*_u32(a,uint32(d)+48)=uint32(am)
an= *_i64(a,uint32(c)+40)
*_u32(a,uint32(d)+44)=uint32(an)
ao= *_i64(a,uint32(c)+32)
*_u32(a,uint32(d)+40)=uint32(ao)
ap= *_i64(a,uint32(c)+24)
*_u32(a,uint32(d)+36)=uint32(ap)
aq= *_i64(a,uint32(c)+16)
*_u32(a,uint32(d)+32)=uint32(aq)
x= *_i64(a,uint32(c)+8)
e=1000000
y=base.I64_div_s(x,e)
*_i64(a,uint32(d)+16)=y
z= *_i64(a,uint32(c))
A=base.I64_div_s(z,e)
*_i64(a,uint32(d))=A
*_i64(a,uint32(d)+24)=x-y*e
*_i64(a,uint32(d)+8)=z-A*e
u=0
j:m.G0=c+128
if u== -1{goto k
}
I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
ar=int64(*_i32(a,uint32(b)+72))
Fn11550(m,l1,8809345,10,ar)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
as=int64(*_i32(a,uint32(b)+68))
Fn11550(m,l1,8809376,10,as)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
at=int64(*_i32(a,uint32(b)+76))
Fn11550(m,l1,9005769,9,at)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
au=int64(*_i32(a,uint32(b)+80))
Fn11550(m,l1,8438534,9,au)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
av=int64(*_i32(a,uint32(b)+40))
Fn11550(m,l1,8543699,9,av)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
aw=int64(*_i32(a,uint32(b)+44))
Fn11550(m,l1,8543690,8,aw)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
ax=int64(*_i32(a,uint32(b)+48))
Fn11550(m,l1,8543709,8,ax)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
ay=int64(*_i32(a,uint32(b)+56))
Fn11550(m,l1,8497825,9,ay)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
az=int64(*_i32(a,uint32(b)+60))
Fn11550(m,l1,8497835,9,az)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
aA=int64(*_i32(a,uint32(b)+84))
Fn11550(m,l1,8571624,11,aA)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
aB=int64(*_i32(a,uint32(b)+88))
Fn11550(m,l1,8433205,8,aB)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
aC=int64(*_i32(a,uint32(b)+92))
Fn11550(m,l1,8433214,9,aC)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
aD=int64(*_i32(a,uint32(b)+64))
Fn11550(m,l1,8694302,8,aD)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
aE= *_i64(a,uint32(b)+16)
Fn11550(m,l1,9115809,16,aE)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
aF= *_i64(a,uint32(b)+8)
Fn11550(m,l1,9115960,15,aF)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aG= *_i64(a,uint32(b)+32)
Fn11550(m,l1,9115826,16,aG)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
aH= *_i64(a,uint32(b)+24)
Fn11550(m,l1,9115976,15,aH)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
d:if w==1{goto l
}
p=1
m:q=p
goto b
g:ac= *_i64(a,uint32(b))
w=ac
goto d
e:h=1
i=0
Fn11502(m,i,h)
a=m.M
C=m.ExcPending
if C==0{k=0
l=h
n=i
goto h
}
a:return
f:v= *_i64(a,uint32(f))
*_i64(a,uint32(b))=v
w=v
goto d
l:p=2
goto m
i: *(*int32)(unsafe.Add(a,_consts[97]))=t
u= -1
goto j
k: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn9324(m*base.Module,l0 int32)int32{a:=m.M
var E,Q,i,F,v,c,w,x,G,R,S,H,b,T,p,g int32
var q,I,j,U,V,r,y,W,J,X,K,z,L,d,k,l int32
var Y,Z,aa,s,A,e,N,n,ab,ac,t,B,ad,C,O,u int32
var ae,af,f,ag,ah,o,ai,aj,h,ak,P,al,am,D int32
E=0
if l0==E{goto j
}
i= *_i32(a,uint32(l0)+16)
if i!=0{goto k
}
l:R=int32(*_u8(a,uint32(l0)+4))
if R&64!=0{D=l0
goto a
}
S= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=S+1
return l0
j:Q= *(*int32)(unsafe.Add(a,_consts[101]))
return Q
a:return D
b:H=i-c
b=Fn11465(m,2,H,(c+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
*_i32(a,uint32(b)+16)=i<<1-c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
p=b+20
if c!=0{goto m
}
n:g=c+p
q=w+20
if uint32(v)<=uint32(q){u=g
goto e
}
I=1
if H&I!=0{goto o
}
z=g
L=q
p:if c==i-I{u=z
goto e
}
d=z
k=L
q:l=int32(*_u8(a,uint32(k)))
switch l-34{case 0,5:goto f
case 1,2,3,4:s=d
A=l
goto d
default:}
if l==92{goto f
}
if l!=0{s=d
A=l
goto d
}
Y=12380
*_u16(a,uint32(d))=uint16(Y)
e=d+2
r:N=k+1
n=int32(*_u8(a,uint32(N)))
switch n-34{case 0,5:goto s
case 1,2,3,4:t=e
B=n
goto g
default:}
if n==0{goto t
}
if n!=92{t=e
B=n
goto g
}
s:ab=92
*_u8(a,uint32(e))=uint8(ab)
ac=int32(*_u8(a,uint32(N)))
t=e+1
B=ac
g: *_u8(a,uint32(t))=uint8(B)
C=t+1
u:O=k+2
if O!=v{d=C
k=O
goto q
}
u=C
e:ae=0
*_u8(a,uint32(u))=uint8(ae)
af= *_i32(a,uint32(b)+16)
f=u-p
if 17<=uint32(af-f){goto v
}
*_i32(a,uint32(b)+16)=f
D=b
goto a
k:F=l0+20
v=F+i
c=E
w:w=l0+c
x=int32(*_u8(a,uint32(w+20)))
switch x-34{case 0,5:goto b
case 1,2,3,4:goto x
default:}
if x==0{goto b
}
if x==92{goto b
}
x:G=c+1
if uint32(l0+G+20)<uint32(v){c=G
goto w
}
goto l
c:return 0
m:base.MemoryCopy(m,p,F,c)
goto n
o:j=int32(*_u8(a,uint32(q)))
switch j-34{case 0,5:goto y
case 1,2,3,4:r=g
y=j
goto h
default:}
if j==0{goto z
}
if j!=92{r=g
y=j
goto h
}
y:U=92
*_u8(a,uint32(g))=uint8(U)
V=int32(*_u8(a,uint32(q)))
r=c+b+21
y=V
h: *_u8(a,uint32(r))=uint8(y)
K=r+1
A:z=K
L=w+21
goto p
z:W=92
*_u8(a,uint32(g))=uint8(W)
J=c+b
X=48
*_u8(a,uint32(J+21))=uint8(X)
K=J+22
goto A
d: *_u8(a,uint32(s))=uint8(A)
e=s+1
goto r
f:Z=92
*_u8(a,uint32(d))=uint8(Z)
aa=int32(*_u8(a,uint32(k)))
s=d+1
A=aa
goto d
t:ad=12380
*_u16(a,uint32(e))=uint16(ad)
C=e+2
goto u
v:ag=int32(*_u8(a,uint32(b)+4))
if ag&64!=0{goto i
}
ah= *_i32(a,uint32(b))
if ah!=1{goto i
}
o=Fn11467(m,b,1,f,24)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+16)=f
aj= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=aj& -513
return o
i:h=Fn11462(m,(f+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
*_i32(a,uint32(h)+16)=f
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
P=f+1
if P!=0{goto B
}
C:al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{D=h
goto a
}
am= *_i32(a,uint32(b))
*_i32(a,uint32(b))=am-1
return h
B:base.MemoryCopy(m,h+20,p,P)
goto C
}
func Fn9495(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,N,O,P,h,Q,e,c,i,j,k,l,n int32
var R,S,T,U,V,W,X,Y,Z,f,o,p,q,r,aa,ab int32
var ac,ad,s,ae,t,u,v,w,x,af,ag,ah,ai,y,aj,z int32
var A,B,C,D,ak,al,am,an,ao,ap,aq,g,E,F,G,H int32
var ar,as,at,au,av,aw,ax,d,ay int32
var I,az,aA,aB,aC,aD int64
_=aw
J=m.G0
b=J-192
m.G0=b
*_i64(a,uint32(b)+176)=1
*_i64(a,uint32(b)+168)=438
K=1
*_u8(a,uint32(b)+167)=uint8(K)
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+124)=b+167
*_i32(a,uint32(b)+120)=b+168
*_i32(a,uint32(b)+116)=b+176
*_i32(a,uint32(b)+112)=b+184
N=Fn11538(m,L,9138399,b+112)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto b
}
I= *_i64(a,uint32(b)+184)
if 4294967296<=uint64(I+2147483648){goto e
}
h=base.I32_wrap_i64(I)
Q= *_i32(a,uint32(b)+168)
e=m.Gophper.Sem_get(m,h,int32(3),Q|512)
a=m.M
if 0<=e{goto f
}
*(*int32)(unsafe.Add(a,_consts[97]))=0-e
c= -1
g:if c== -1{goto h
}
V=4096
*_u16(a,uint32(b)+160)=uint16(V)
*_i64(a,uint32(b)+152)=281479540113409
*_i64(a,uint32(b)+144)=562949953421314
i:W=Fn14143(m,c,b+144,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!= -1{goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[97]))
if Y!=29{goto j
}
k: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+192
return
a:return
e:Fn11511(m,1,8961243,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
f:c=e
goto g
h:az= *_i64(a,uint32(b)+184)
i= *(*int32)(unsafe.Add(a,_consts[97]))
j= *(*int32)(unsafe.Add(a,_consts[98]))
if j==0{goto l
}
l=j
m:if uint32(i)<=76{goto n
}
n=0
o:R=int32(*_u16(a,uint32(n<<1)+uint32(_consts[99])))
S= *_i32(a,uint32(l)+20)
T=Fn37851(m,R+26781896,S)
a=m.M
*_i32(a,uint32(b)+8)=T
*_i64(a,uint32(b))=az
Fn10898(m,0,2,8620945,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:k=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=k
l=k
goto m
n:n=i
goto o
d: *_i32(a,uint32(b)+80)=0
s=1
ae=Fn14144(m,c,s,12,b+80)
a=m.M
switch ae+s{case 0:goto p
default:case 2:goto q
}
c:ao=4096
*_u16(a,uint32(b)+148)=uint16(ao)
*_i32(a,uint32(b)+144)= -65534
r:ap=Fn14143(m,c,b+144,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!= -1{goto s
}
g= *(*int32)(unsafe.Add(a,_consts[97]))
if g==27{goto r
}
aD= *_i64(a,uint32(b)+184)
E= *(*int32)(unsafe.Add(a,_consts[98]))
if E==0{goto t
}
G=E
u:if uint32(g)<=76{goto v
}
H=0
w:ar=int32(*_u16(a,uint32(H<<1)+uint32(_consts[99])))
as= *_i32(a,uint32(G)+20)
at=Fn37851(m,ar+26781896,as)
a=m.M
*_i32(a,uint32(b)+24)=at
*_i64(a,uint32(b)+16)=aD
Fn10898(m,0,2,8620971,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s:av= *(*int32)(unsafe.Add(a,_consts[102]))
aw=Fn11547(m,l1,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-8))=0
*_i32(a,uint32(d-12))=c
*_i32(a,uint32(d-16))=h
ay=int32(*_u8(a,uint32(b)+167))
*_i32(a,uint32(d-4))=ay
goto b
x:aA= *_i64(a,uint32(b)+184)
o= *(*int32)(unsafe.Add(a,_consts[98]))
if o==0{goto y
}
q=o
z:if uint32(f)<=76{goto A
}
r=0
B:aa=int32(*_u16(a,uint32(r<<1)+uint32(_consts[99])))
ab= *_i32(a,uint32(q)+20)
ac=Fn37851(m,aa+26781896,ab)
a=m.M
*_i32(a,uint32(b)+104)=ac
*_i64(a,uint32(b)+96)=aA
Fn10898(m,0,2,8621022,b+96)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
C:f= *(*int32)(unsafe.Add(a,_consts[97]))
if f==27{goto i
}
goto x
j:Z=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
if Z!=1{goto C
}
goto k
y:p=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=p
q=p
goto z
A:r=f
goto B
q:y= *_i32(a,uint32(b)+176)
*_i32(a,uint32(b)+140)=y
*_i32(a,uint32(b)+76)=y
*_i32(a,uint32(b)+64)=b+76
aj=Fn14144(m,c,0,16,b- -64)
a=m.M
if aj!= -1{goto c
}
aC= *_i64(a,uint32(b)+184)
z= *(*int32)(unsafe.Add(a,_consts[97]))
A= *(*int32)(unsafe.Add(a,_consts[98]))
if A==0{goto D
}
C=A
E:if uint32(z)<=76{goto F
}
D=0
G:ak=int32(*_u16(a,uint32(D<<1)+uint32(_consts[99])))
al= *_i32(a,uint32(C)+20)
am=Fn37851(m,ak+26781896,al)
a=m.M
*_i32(a,uint32(b)+56)=am
*_i64(a,uint32(b)+48)=aC
Fn10898(m,0,2,8620945,b+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
p:aB= *_i64(a,uint32(b)+184)
t= *(*int32)(unsafe.Add(a,_consts[97]))
u= *(*int32)(unsafe.Add(a,_consts[98]))
if u==0{goto H
}
w=u
I:if uint32(t)<=76{goto J
}
x=0
K:af=int32(*_u16(a,uint32(x<<1)+uint32(_consts[99])))
ag= *_i32(a,uint32(w)+20)
ah=Fn37851(m,af+26781896,ag)
a=m.M
*_i32(a,uint32(b)+40)=ah
*_i64(a,uint32(b)+32)=aB
Fn10898(m,0,2,8620945,b+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
H:v=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=v
w=v
goto I
J:x=t
goto K
D:B=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=B
C=B
goto E
F:D=z
goto G
t:F=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=F
G=F
goto u
v:H=g
goto w
}
func Fn9504(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,N,O,P,Q,R,f,i,e,S,T,j,k int32
var l,n,o,p,U,V,W,X,d,c,q,r,s,t,u,Y int32
var Z,aa,ab,v,ac,ad,w,x,y,z,A,ae,af,ag,ah,B int32
var ai,aj,C,ak,al,am,an,ao,ap,aq,g int32
var D,E,ar,F,G,as,at,au,av,H,aw,h,I int64
_,_,_,_=ac,ai,ak,ap
J=m.G0
b=J-208
m.G0=b
*_i64(a,uint32(b)+112)=438
K=1
*_u8(a,uint32(b)+111)=uint8(K)
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=b+128
*_i32(a,uint32(b)+84)=b+120
*_i32(a,uint32(b)+88)=b+111
*_i32(a,uint32(b)+92)=b+112
N=Fn11538(m,L,8805232,b+80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto b
}
D= *_i64(a,uint32(b)+128)
if 4294967296<=uint64(D+2147483648){goto d
}
Q=int32(*_u8(a,uint32(b)+111))
if Q==1{goto e
}
ar= *_i64(a,uint32(b)+120)
F=ar
f:if F<=0{goto g
}
f=base.I32_wrap_i64(D)
i=0
e=Fn14134(m,f,0,i)
a=m.M
if i<=e{d=e
goto c
}
G= *_i64(a,uint32(b)+120)
if G<=39{goto h
}
T= *_i32(a,uint32(b)+112)
j=Fn14134(m,f,G,T|1536)
a=m.M
if 0<=j{d=j
goto c
}
at= *_i64(a,uint32(b)+128)
k= *(*int32)(unsafe.Add(a,_consts[97]))
l= *(*int32)(unsafe.Add(a,_consts[98]))
if l==0{goto i
}
o=l
j:if uint32(k)<=76{goto k
}
p=0
l:U=int32(*_u16(a,uint32(p<<1)+uint32(_consts[99])))
V= *_i32(a,uint32(o)+20)
W=Fn37851(m,U+26781896,V)
a=m.M
*_i32(a,uint32(b)+24)=W
*_i64(a,uint32(b)+16)=at
Fn10898(m,0,2,8620945,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+208
return
a:return
d:Fn11511(m,1,8961243,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
e:E= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+120)=E
F=E
goto f
g:Fn11511(m,2,9435437,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
c:c=Fn14135(m,d,0)
a=m.M
if c== -1{goto m
}
ad=Fn14137(m,d,2,b+136)
a=m.M
if ad<0{goto n
}
H= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+120)=H
if H<=39{goto o
}
Fn14141(m,c)
a=m.M
Fn14139(m,c,0,40)
a=m.M
al=Fn37990(m,c,9253318)
a=m.M
if al!=0{goto p
}
q:Fn14142(m,c)
a=m.M
ao= *(*int32)(unsafe.Add(a,_consts[105]))
ap=Fn11547(m,l1,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g= *_i32(a,uint32(l1))
*_i32(a,uint32(g-8))=c
*_i64(a,uint32(g-16))=base.I64_extend_i32_u(d)
*_i32(a,uint32(g-24))=f
goto b
h:as= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b))=as
Fn10898(m,0,2,8795642,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:n=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=n
o=n
goto j
k:p=k
goto l
m:au= *_i64(a,uint32(b)+128)
q= *(*int32)(unsafe.Add(a,_consts[97]))
r= *(*int32)(unsafe.Add(a,_consts[98]))
if r==0{goto r
}
t=r
s:if uint32(q)<=76{goto t
}
u=0
u:Y=int32(*_u16(a,uint32(u<<1)+uint32(_consts[99])))
Z= *_i32(a,uint32(t)+20)
aa=Fn37851(m,Y+26781896,Z)
a=m.M
*_i32(a,uint32(b)+40)=aa
*_i64(a,uint32(b)+32)=au
Fn10898(m,0,2,8620945,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if e<0{goto v
}
w: *_i32(a,uint32(l1)+8)=2
goto b
r:s=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=s
t=s
goto s
t:u=q
goto u
v:v=0
ac=Fn14137(m,d,v,v)
a=m.M
goto w
n:av= *_i64(a,uint32(b)+128)
w= *(*int32)(unsafe.Add(a,_consts[97]))
x= *(*int32)(unsafe.Add(a,_consts[98]))
if x==0{goto x
}
z=x
y:if uint32(w)<=76{goto z
}
A=0
A:ae=int32(*_u16(a,uint32(A<<1)+uint32(_consts[99])))
af= *_i32(a,uint32(z)+20)
ag=Fn37851(m,ae+26781896,af)
a=m.M
*_i32(a,uint32(b)+56)=ag
*_i64(a,uint32(b)+48)=av
Fn10898(m,0,2,8620945,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn14136(m,c)
a=m.M
if e<0{goto B
}
C: *_i32(a,uint32(l1)+8)=2
goto b
x:y=28255024
*(*int32)(unsafe.Add(a,_consts[98]))=y
z=y
goto y
z:A=w
goto A
B:B=0
ai=Fn14137(m,d,B,B)
a=m.M
goto C
o:aw= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+64)=aw
Fn10898(m,0,2,8795086,b- -64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn14136(m,c)
a=m.M
if e<0{goto D
}
E: *_i32(a,uint32(l1)+8)=2
goto b
D:C=0
ak=Fn14137(m,d,C,C)
a=m.M
goto E
p:am= *(*int32)(unsafe.Add(a,_consts[106]))
*_i32(a,uint32(c)+3)=am
an= *(*int32)(unsafe.Add(a,_consts[107]))
*_i32(a,uint32(c))=an
h=40
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
I= *_i64(a,uint32(b)+120)
*_i64(a,uint32(c)+32)=I
*_i64(a,uint32(c)+24)=I-h
Fn14140(m,c,0,40)
a=m.M
goto q
}
func Fn9905(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,v,q,Z,r,w,s,t,aa,x,ab,y,b,u,z,d int32
var A,B,ac,C,D,ad,ae,e,af,ag,E,ah,f,F,G,ai int32
var H,I,aj,ak,g,al,am,J,an,h,K,L,ao,N,O,ap int32
var aq,i,ar,as,P,at,au,av,j,aw,ax,Q,ay,az,aA,k int32
var aB,aC,R,aD,aE,aF,l,aG,aH,S,aI,n,T,U,aJ,V int32
var W,aK,aL,o,aM,aN,X,aO,aP,aQ,p,aR,aS,Y,aT int32
c=0
Fn37763(m)
a=m.M
v=Fn37989(m,l0,61)
a=m.M
if l0==v{goto f
}
q=v-l0
Z=int32(*_u8(a,uint32(l0+q)))
if Z!=0{b=c
goto a
}
r= *(*int32)(unsafe.Add(a,_consts[108]))
if r==0{b=c
goto a
}
w= *_i32(a,uint32(r))
if w==0{b=c
goto a
}
s=w
t=r+4
g:aa=Fn38000(m,l0,s,q)
a=m.M
if aa==0{goto h
}
i:y= *_i32(a,uint32(t))
if y!=0{s=y
t=t+4
goto g
}
b=c
a:u=b
j:z=28089216
d=Fn13251(m,z,9195895,4)
a=m.M
if d==0{goto b
}
A=int32(*_u8(a,uint32(d)+8))
if A==10{goto k
}
C=d
D=A
l:if D&255!=7{goto b
}
ad= *_i32(a,uint32(C))
ae=Fn37997(m,l0)
a=m.M
e=Fn13251(m,ad,l0,ae)
a=m.M
if e==0{goto b
}
af=int32(*_u8(a,uint32(e)+8))
if af==10{goto m
}
E=e
n: *_i32(a,uint32(l1))=9196094
ah= *_i32(a,uint32(E))
return ah+20
f:u=0
goto j
o:b=x+1
goto a
h:x=s+q
ab=int32(*_u8(a,uint32(x)))
if ab==61{goto o
}
goto i
b:f=Fn13251(m,z,9182097,5)
a=m.M
if f==0{goto c
}
F=int32(*_u8(a,uint32(f)+8))
if F==10{goto p
}
H=f
I=F
q:if I&255!=7{goto c
}
aj= *_i32(a,uint32(H))
ak=Fn37997(m,l0)
a=m.M
g=Fn13251(m,aj,l0,ak)
a=m.M
if g==0{goto c
}
al=int32(*_u8(a,uint32(g)+8))
if al==10{goto r
}
J=g
s: *_i32(a,uint32(l1))=9182133
an= *_i32(a,uint32(J))
return an+20
k:B= *_i32(a,uint32(d))
ac=int32(*_u8(a,uint32(B)+16))
C=B+8
D=ac
goto l
m:ag= *_i32(a,uint32(e))
E=ag+8
goto n
c:h=Fn13251(m,28089216,9304530,7)
a=m.M
if h==0{goto d
}
K=int32(*_u8(a,uint32(h)+8))
if K==10{goto t
}
N=h
O=K
u:if O&255!=7{goto d
}
ap= *_i32(a,uint32(N))
aq=Fn37997(m,l0)
a=m.M
i=Fn13251(m,ap,l0,aq)
a=m.M
if i==0{goto d
}
ar=int32(*_u8(a,uint32(i)+8))
if ar==10{goto v
}
P=i
w: *_i32(a,uint32(l1))=9304550
at= *_i32(a,uint32(P))
return at+20
p:G= *_i32(a,uint32(f))
ai=int32(*_u8(a,uint32(G)+16))
H=G+8
I=ai
goto q
r:am= *_i32(a,uint32(g))
J=am+8
goto s
d:au= *(*int32)(unsafe.Add(a,_consts[109]))
av=Fn37997(m,l0)
a=m.M
j=Fn13251(m,au,l0,av)
a=m.M
if j!=0{goto x
}
az= *(*int32)(unsafe.Add(a,_consts[110]))
aA=Fn37997(m,l0)
a=m.M
k=Fn13251(m,az,l0,aA)
a=m.M
if k!=0{goto y
}
aE= *(*int32)(unsafe.Add(a,_consts[111]))
aF=Fn37997(m,l0)
a=m.M
l=Fn13251(m,aE,l0,aF)
a=m.M
if l!=0{goto z
}
if u!=0{goto A
}
n=Fn13251(m,28089216,9178821,4)
a=m.M
if n==0{goto e
}
T=int32(*_u8(a,uint32(n)+8))
if T==10{goto B
}
V=n
W=T
C:if W&255!=7{goto e
}
aK= *_i32(a,uint32(V))
aL=Fn37997(m,l0)
a=m.M
o=Fn13251(m,aK,l0,aL)
a=m.M
if o==0{goto e
}
aM=int32(*_u8(a,uint32(o)+8))
if aM==10{goto D
}
X=o
E: *_i32(a,uint32(l1))=9178871
aO= *_i32(a,uint32(X))
return aO+20
t:L= *_i32(a,uint32(h))
ao=int32(*_u8(a,uint32(L)+16))
N=L+8
O=ao
goto u
v:as= *_i32(a,uint32(i))
P=as+8
goto w
x:aw=int32(*_u8(a,uint32(j)+8))
if aw==10{goto F
}
Q=j
G: *_i32(a,uint32(l1))=9196094
ay= *_i32(a,uint32(Q))
return ay+20
F:ax= *_i32(a,uint32(j))
Q=ax+8
goto G
y:aB=int32(*_u8(a,uint32(k)+8))
if aB==10{goto H
}
R=k
I: *_i32(a,uint32(l1))=9182133
aD= *_i32(a,uint32(R))
return aD+20
H:aC= *_i32(a,uint32(k))
R=aC+8
goto I
z:aG=int32(*_u8(a,uint32(l)+8))
if aG==10{goto J
}
S=l
K: *_i32(a,uint32(l1))=9304550
aI= *_i32(a,uint32(S))
return aI+20
J:aH= *_i32(a,uint32(l))
S=aH+8
goto K
A: *_i32(a,uint32(l1))=9178871
return u
e:aP= *(*int32)(unsafe.Add(a,_consts[112]))
aQ=Fn37997(m,l0)
a=m.M
p=Fn13251(m,aP,l0,aQ)
a=m.M
if p==0{goto L
}
aR=int32(*_u8(a,uint32(p)+8))
if aR==10{goto M
}
Y=p
N: *_i32(a,uint32(l1))=9178871
aT= *_i32(a,uint32(Y))
return aT+20
B:U= *_i32(a,uint32(n))
aJ=int32(*_u8(a,uint32(U)+16))
V=U+8
W=aJ
goto C
D:aN= *_i32(a,uint32(o))
X=aN+8
goto E
L:return 0
M:aS= *_i32(a,uint32(p))
Y=aS+8
goto N
}
func Fn10308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,E,b,F,G,H,q,k,i,r,s,I,t,J,u,v int32
var K,l,L,N,w,x,O,P,Q,f,R,S,T,n,U,V int32
var W,X,Y,Z,aa,y,ab,ac,ad,c,ae,af,o,ag,ah,z int32
var ai,aj,A,j,ak,h,al,am,an,ao,ap,d,B,aq,ar,as int32
var g,C,at,D,au,p,av,aw,ax,ay,az int32
_,_,_,_,_=S,U,W,Y,aa
e=0
E=m.G0
b=E-4160
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[113]))=e
*_i32(a,uint32(b)+uint32(_consts[114]))=e
*_i64(a,uint32(b)+uint32(_consts[115]))=0
*_i32(a,uint32(b)+uint32(_consts[116]))=e
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+4144
*_i32(a,uint32(b)+12)=b+4152
*_i32(a,uint32(b)+8)=b+4136
*_i32(a,uint32(b)+4)=b+4156
*_i32(a,uint32(b))=b+4140
G=Fn11538(m,F,8805210,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
q=int32(*_u8(a,uint32(l0)+24))
if q!=8{l=e
goto d
}
k= *_i32(a,uint32(l0)+16)
i=k-16
r=k-12
s= *_i32(a,uint32(r))
if s!=0{goto f
}
g:t= *_i32(a,uint32(i))
if t!=0{goto h
}
i:u=k-8
v= *_i32(a,uint32(u))
if v==0{l=i
goto d
}
Fn15790(m,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(u))=0
l=i
d:L= *_i32(a,uint32(b)+uint32(_consts[113]))
if L==0{goto j
}
w= *_i32(a,uint32(b)+uint32(_consts[116]))
if w!=0{goto k
}
l:Q= *_i32(a,uint32(b)+uint32(_consts[117]))
f=Fn1381(m,Q,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if f!=0{goto m
}
n:if l3!=0{goto o
}
D=0
Fn10898(m,D,2,9146613,D)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+4160
return
a:return
f:Fn15548(m,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(r))=0
goto g
h:Fn15716(m,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(i))=0
goto i
j:Fn11516(m,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
p:Fn11511(m,2,8856707,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
k:x=Fn15124(m,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if x==0{goto p
}
Fn15129(m,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto l
q:if q!=8{goto r
}
*_i32(a,uint32(l))=g
*_i32(a,uint32(l1)+8)=3
goto b
m:S=28160004
T= *(*int32)(unsafe.Add(a,_consts[118]))
n=0
*(*int32)(unsafe.Add(a,_consts[118]))=n
U=28159992
V= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=n
W=28160008
X= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=n
Y=28160012
Z= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=0
aa=28160000
y= *(*int32)(unsafe.Add(a,_consts[122]))
*(*int32)(unsafe.Add(a,_consts[122]))=1
ab= *_i32(a,uint32(b)+uint32(_consts[116]))
ac= *_i32(a,uint32(b)+uint32(_consts[115]))
ad=m.G0
c=ad-32
m.G0=c
ae= *(*int32)(unsafe.Add(a,_consts[123]))
if ae!=0{goto s
}
z=Fn15552(m,f,0,8,c+28)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if z!=0{goto t
}
aj= *_i32(a,uint32(c)+28)
A=aj
u:j=Fn15708(m,A,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if j==0{goto v
}
ao= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=ao|1
d=j
c:m.G0=c+32
B=0
if d==B{g=B
goto e
}
aq=Fn15737(m,d,0,ab,ac)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{g=d
goto e
}
Fn15716(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g=0
e: *(*int32)(unsafe.Add(a,_consts[118]))=T
*(*int32)(unsafe.Add(a,_consts[119]))=V
*(*int32)(unsafe.Add(a,_consts[120]))=X
*(*int32)(unsafe.Add(a,_consts[121]))=Z
*(*int32)(unsafe.Add(a,_consts[122]))=y
if y==0{goto w
}
x:if g!=0{goto q
}
goto n
t: *_i32(a,uint32(c))=f
Fn15715(m,z,8616177,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=e
goto c
s:af= *(*int32)(unsafe.Add(a,_consts[123]))
o=m.T0[af].(func(*base.Module,int32,int32)int32)(m,f,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(c)+28)=o
if o!=0{A=o
goto u
}
*_i32(a,uint32(c)+16)=f
Fn15715(m,1524,8616195,c+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=e
goto c
v:h=0
Fn15147(m,h,h,h,1,h)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(c)+28)
Fn15548(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=h
goto c
w: *(*int32)(unsafe.Add(a,_consts[124]))=1
goto x
o:C=0
Fn13876(m,C,9146613,C)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
r:p=0
av=Fn11548(m,l1,l2,p,p,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{ay= *_i32(a,uint32(l1))
*_i32(a,uint32(ay-16))=g
goto b
}
Fn15716(m,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
goto b
}
func Fn10719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var L,N,O,c,g,w,e,d,P,Q,x,R,S,T,U,b int32
var y,V,W,X,z,Y,Z,aa,j,A,ab,ac,ad,ae,k,B int32
var l,C,af,ag,ah,ai,n,D,aj,ak,E,al,am,an,ao,ap int32
var F,aq,ar,as,G,H,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,I,h,aI,i,aJ,aK,J,aL,aM,aN,aO int32
var o,p,q,aP,r,aQ,aR,s,K,t,u,v,aS,aT,aU,f int32
var aV,aW,aX,aY,aZ,a0 int64
L=m.G0
N=m.G4
if L-N<65536{goto f
}
O=m.G0
c=O-32
m.G0=c
g=1
w= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(w)+60)
d= *_i32(a,uint32(e))
if d==0{f=g
goto b
}
P= *_i32(a,uint32(l0))
if P==0{f=g
goto b
}
Q= *_i32(a,uint32(e)+24)
if uint32(Q)<=4{goto g
}
b= *_i32(a,uint32(w)+48)
if b==0{f=g
goto b
}
y= *_i32(a,uint32(e)+88)
V= *_i32(a,uint32(y)+556)
W= *_i32(a,uint32(V))
m.T0[W].(func(*base.Module,int32))(m,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
z= *_i32(a,uint32(d)+136)
Y= *_i32(a,uint32(z)+556)
Z= *_i32(a,uint32(Y))
m.T0[Z].(func(*base.Module,int32))(m,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j= *_i32(a,uint32(e))
A=8
*_i32(a,uint32(c)+20)=A
aV= *_i64(a,uint32(e)+8)
*_u32(a,uint32(c)+24)=uint32(aV)
*_i32(a,uint32(c)+16)=c+24
ab= *_i32(a,uint32(j)+860)
ac= *_i32(a,uint32(ab)+52)
aW= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+8)=aW
*_i32(a,uint32(c)+28)=1
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,j,c+A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==1{goto h
}
n= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(n)+4)
aj= *_i32(a,uint32(n))
ak= *_i32(a,uint32(aj))
*_i32(a,uint32(n)+4)=ak
E= *_i32(a,uint32(e)+52)
al= *_i32(a,uint32(E)+24)
am= *_i32(a,uint32(al))
m.T0[am].(func(*base.Module,int32))(m,E)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+8)
ap= *_i32(a,uint32(ao))
F=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if F!=0{goto e
}
ar=int32(*_u8(a,uint32(b)+16))
if ar!=0{goto e
}
if l1!=0{goto i
}
*_i32(a,uint32(b)+24)=0
j:aE= *_i32(a,uint32(b)+8)
aF= *_i32(a,uint32(aE))
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
I=int32(*(*uint8)(unsafe.Add(a,_consts[125])))
if I!=1{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[126]))
if h==0{goto c
}
aI= *_i32(a,uint32(h))
if aI==42{goto c
}
aY= *_i64(a,uint32(h)+344)
*_i64(a,uint32(h)+344)=aY+1
c:if I==0{goto d
}
i= *_i32(a,uint32(d)+788)
if i==0{goto d
}
aJ= *_i32(a,uint32(i))
if aJ==42{goto d
}
aZ= *_i64(a,uint32(i)+344)
*_i64(a,uint32(i)+344)=aZ+1
d:aK=1
*_u8(a,uint32(l3))=uint8(aK)
J= *_i32(a,uint32(l0)+28)
a0= *_i64(a,uint32(J)+24)
*_i64(a,uint32(J)+24)=a0+1
aL=int32(*_u16(a,uint32(b)+20))
aM=int32(*_u16(a,uint32(b)+18))
aN= *_i32(a,uint32(d)+88)
aO= *_i32(a,uint32(e)+52)
s=aL
K=aG
t=aN
u=aO
v=aM
k: *_i32(a,uint32(u))=v
*_i32(a,uint32(u)+4)=s
*_i32(a,uint32(t))=v
*_i32(a,uint32(t)+4)=s
aS= *_i32(a,uint32(l0)+32)
Fn10551(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aU)+4)=D
f=K
b:m.G0=c+32
return f
f:base.Wasm_trap_unreachable()
for{}
g:x= *_i32(a,uint32(d)+136)
R= *(*int32)(unsafe.Add(a,_consts[127]))
S= *_i32(a,uint32(x)+556)
T= *_i32(a,uint32(S)+4)
m.T0[T].(func(*base.Module,int32,int32,int32,int32))(m,x,2014,9431854,R)
a=m.M
U=m.ExcPending
if U==0{f=g
goto b
}
a:return 0
h:k= *_i32(a,uint32(e)+88)
B= *_i32(a,uint32(k)+556)
l= *_i32(a,uint32(j)+136)
C= *_i32(a,uint32(l)+520)
if C!=0{goto l
}
ah= *_i32(a,uint32(B))
m.T0[ah].(func(*base.Module,int32))(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=1
goto b
l:af= *_i32(a,uint32(B)+4)
m.T0[af].(func(*base.Module,int32,int32,int32,int32))(m,k,C,l+513,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=1
goto b
e:o= *_i32(a,uint32(e)+52)
p=int32(*_u16(a,uint32(b)+18))
*_i32(a,uint32(o))=p
q=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(o)+4)=q
aP=0
*_u8(a,uint32(l3))=uint8(aP)
r= *_i32(a,uint32(d)+88)
*_i32(a,uint32(r))=p
*_i32(a,uint32(r)+4)=q
aQ= *_i32(a,uint32(l0)+28)
aR=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(aQ)+56)=uint8(aR)
s=q
K=F
t=r
u=o
v=p
goto k
i:as= *_i32(a,uint32(l0)+28)
aX= *_i64(a,uint32(b)+24)
*_i64(a,uint32(as)+32)=aX
*_i32(a,uint32(b)+24)=0
G= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1))=G
H= *_i32(a,uint32(l0)+28)
at= *_i32(a,uint32(b)+12)
au= *_i32(a,uint32(b)+40)
av= *_i32(a,uint32(d)+724)
aw=int32(*_u8(a,uint32(av)+52))
ax= *_i32(a,uint32(d)+788)
ay= *_i32(a,uint32(H)+4)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,H+32,G,at,au,aw,ax)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto j
}
aB= *_i32(a,uint32(l0)+32)
Fn10551(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aD)+4)=D
f=1
goto b
}
func Fn11020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,q,g,f,ab,ac,c,ad,r,s,ae,af,ag,b,ah,t int32
var u,v,w,x,ai,y,aj,h,z,A,B,C,D,E,i,F int32
var ak,j,al,G,d,am,an,k,l,H,I,J,K,L,N,O int32
var P,Q,R,ao,n,S,o,T,e,U,V,ap,W,aq,ar,as int32
var X,at,Y,au int32
var Z,aa int64
p= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1))
g=p+q
if 2147483646<uint32(p){goto a
}
if 2147483646<uint32(q){goto a
}
f=g+2
if 1073741823<=uint32(f){goto a
}
ab= *_i32(a,uint32(l1)+16)
Z=base.I64_extend_i32_u(f)<<2
if int64(uint64(Z)>>32)!=0{goto j
}
ac=Fn38025(m,ab,base.I32_wrap_i64(Z))
a=m.M
c=ac
k:if c==0{goto a
}
ad= *_i32(a,uint32(l1)+16)
if ad!=0{goto b
}
r= *_i32(a,uint32(l1)+8)
if r==0{goto b
}
s=r<<2
if s==0{goto b
}
base.MemoryFill(m,c,int32(0),s)
b: *_i32(a,uint32(l1)+16)=c
ae=int32(*_u8(a,uint32(l1)+13))
if ae&64!=0{goto l
}
m:i=0
n:F=i+2
ak=int32(*_u16(a,uint32(l0+i)))
if ak!=0{i=F
goto n
}
j=F>>1
al= *_i32(a,uint32(l2))
G=j+al
*_i32(a,uint32(l2))=G
d=Fn38022(m,j)
a=m.M
if d!=0{goto o
}
am= *_i32(a,uint32(l1))
an= *_i32(a,uint32(l1)+8)
O=an
P=am
p:Q=2
R=0
*_i32(a,uint32(c+O<<(uint(Q)%32)+P<<(uint(Q)%32)))=R
ao=int32(*_u8(a,uint32(l1)+13))
if ao&32==R{n=d
goto c
}
if uint32(G+f<<2)<65537{n=d
goto c
}
*(*int32)(unsafe.Add(a,_consts[97]))=0
return-1
a:o= *_i32(a,uint32(l1)+8)
if uint32(o)<uint32(g){goto q
}
f:at= *_i32(a,uint32(l1)+16)
Fn38023(m,at)
a=m.M
Y=0
*_i32(a,uint32(l1)+16)=Y
au= *_i32(a,uint32(l1)+20)
Fn38023(m,au)
a=m.M
*_i32(a,uint32(l1)+20)=Y
return-1
j: *(*int32)(unsafe.Add(a,_consts[97]))=48
c=0
goto k
c:if n!=0{goto r
}
S= -1
s:return S
l:af= *_i32(a,uint32(l1)+20)
aa=base.I64_extend_i32_u(f)<<2
if int64(uint64(aa)>>32)!=0{goto t
}
ag=Fn38025(m,af,base.I32_wrap_i64(aa))
a=m.M
b=ag
u:if b==0{goto a
}
ah= *_i32(a,uint32(l1)+20)
if ah!=0{goto d
}
t= *_i32(a,uint32(l1)+8)
if t==0{goto d
}
u=t<<2
if u==0{goto d
}
base.MemoryFill(m,b,int32(0),u)
d: *_i32(a,uint32(l1)+20)=b
if l3==0{goto v
}
ai= *_i32(a,uint32(l2))
y=ai+144
*_i32(a,uint32(l2))=y
aj=int32(*_u8(a,uint32(l1)+13))
if aj&32==0{goto g
}
if uint32(y)<65536{goto g
}
*(*int32)(unsafe.Add(a,_consts[97]))=0
return-1
t: *(*int32)(unsafe.Add(a,_consts[97]))=48
b=0
goto u
h:E=2
*_i32(a,uint32(b+C<<(uint(E)%32)+D<<(uint(E)%32)+4))=0
goto m
v:v= *_i32(a,uint32(l1)+8)
w=2
x= *_i32(a,uint32(l1))
*_i32(a,uint32(b+v<<(uint(w)%32)+x<<(uint(w)%32)))=0
C=v
D=x
goto h
g:h=Fn38022(m,144)
a=m.M
z= *_i32(a,uint32(l1)+8)
A=2
B= *_i32(a,uint32(l1))
*_i32(a,uint32(b+z<<(uint(A)%32)+B<<(uint(A)%32)))=h
if h!=0{base.MemoryCopy(m,h,l3,int32(144))
C=z
D=B
goto h
}
n=0
goto c
w:Fn38023(m,d)
a=m.M
return-1
o:k=l0
l=0
x:H=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(l+d))=uint8(H)
if H==0{goto y
}
I=l+1
if I!=j{k=k+2
l=I
goto x
}
goto w
y:J= *_i32(a,uint32(l1))
K=J+1
*_i32(a,uint32(l1))=K
L= *_i32(a,uint32(l1)+8)
N=2
*_i32(a,uint32(c+L<<(uint(N)%32)+J<<(uint(N)%32)))=d
O=L
P=K
goto p
r:S=0
goto s
q:T=g-o
e=o<<2
z:U= *_i32(a,uint32(l1)+16)
if U==0{goto i
}
V= *_i32(a,uint32(e+U))
if V==0{goto i
}
Fn38023(m,V)
a=m.M
i:ap=int32(*_u8(a,uint32(l1)+13))
if ap&64==0{goto e
}
W= *_i32(a,uint32(l1)+16)
if W==0{goto e
}
aq= *_i32(a,uint32(e+W))
if aq==0{goto e
}
ar= *_i32(a,uint32(l1)+20)
as= *_i32(a,uint32(ar+e))
Fn38023(m,as)
a=m.M
e:X=T-1
if X!=0{T=X
e=e+4
goto z
}
goto f
goto f
}
func Fn11930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,U,V,x,b,c,k,y,z,A,l,W,B,X,Y,Z int32
var C,D,aa,ab,h,ac,ad,ae,n,o,E,d,e,p,F,G int32
var H,q,af,I,ag,ah,ai,J,K,aj,ak,i,al,am,an,r int32
var s,L,f,g,t,N,O,P,u,ao,Q,ap,aq,ar,R,S int32
var as,at,j,au,av,aw,v,w int32
var ax,ay,az int64
if l2==0{goto i
}
V=55
*_u8(a,uint32(l0)+24)=uint8(V)
x=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0)+25)=uint8(x)
if x==1{goto j
}
Y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+4)=Y
b:E=int32(*_u8(a,uint32(l3)))
*_u8(a,uint32(l0)+26)=uint8(E)
if E==1{goto k
}
ah= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+8)=ah
l:L=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0)+27)=uint8(L)
if L==1{goto m
}
aq= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+12)=aq
*_i32(a,uint32(l0)+16)=l2
return l0
i: *_i32(a,uint32(l1)+8)= -1
T=2
*_u8(a,uint32(l1))=uint8(T)
U=54
*_u8(a,uint32(l0)+24)=uint8(U)
goto b
c:D= *_i32(a,uint32(l1)+8)
aa=int32(*_u8(a,uint32(l1)+16))
if aa!=6{n=D
goto d
}
ab= *(*int32)(unsafe.Add(a,_consts[130]))
h=m.T0[ab].(func(*base.Module,int32)int32)(m,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=h
ad=int32(*_u8(a,uint32(h)+4))
if ad&64==0{n=h
goto d
}
ae=0
*_u8(a,uint32(l1)+17)=uint8(ae)
n=h
d:ax= *_i64(a,uint32(l1)+12)
o=C+c<<4
*_i32(a,uint32(o)+12)=0
*_i64(a,uint32(o)+4)=ax
*_i32(a,uint32(o))=n
*_i32(a,uint32(l0)+4)=c
goto b
n:Z= *_i32(a,uint32(b)+124)
C=Z
goto c
j:b= *(*int32)(unsafe.Add(a,_consts[128]))
c= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+116)=c+1
k= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(c)<uint32(k){goto n
}
y=k
z=k<<4
o:A=z+256
l=y+16
if uint32(l)<=uint32(c){y=l
z=A
goto o
}
*(*int32)(unsafe.Add(a,_consts[129]))=l
W= *_i32(a,uint32(b)+124)
B=Fn11463(m,W,A)
a=m.M
X=m.ExcPending
if X==0{*_i32(a,uint32(b)+124)=B
C=B
goto c
}
a:return 0
e:K= *_i32(a,uint32(l3)+8)
aj=int32(*_u8(a,uint32(l3)+16))
if aj!=6{r=K
goto f
}
ak= *(*int32)(unsafe.Add(a,_consts[130]))
i=m.T0[ak].(func(*base.Module,int32)int32)(m,K)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l3)+8)=i
am=int32(*_u8(a,uint32(i)+4))
if am&64==0{r=i
goto f
}
an=0
*_u8(a,uint32(l3)+17)=uint8(an)
r=i
f:ay= *_i64(a,uint32(l3)+12)
s=J+e<<4
*_i32(a,uint32(s)+12)=0
*_i64(a,uint32(s)+4)=ay
*_i32(a,uint32(s))=r
*_i32(a,uint32(l0)+8)=e
goto l
p:ai= *_i32(a,uint32(d)+124)
J=ai
goto e
k:d= *(*int32)(unsafe.Add(a,_consts[128]))
e= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=e+1
p= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(e)<uint32(p){goto p
}
F=p
G=p<<4
q:H=G+256
q=F+16
if uint32(q)<=uint32(e){F=q
G=H
goto q
}
*(*int32)(unsafe.Add(a,_consts[129]))=q
af= *_i32(a,uint32(d)+124)
I=Fn11463(m,af,H)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(d)+124)=I
J=I
goto e
g:S= *_i32(a,uint32(l1)+8)
as=int32(*_u8(a,uint32(l1)+16))
if as!=6{v=S
goto h
}
at= *(*int32)(unsafe.Add(a,_consts[130]))
j=m.T0[at].(func(*base.Module,int32)int32)(m,S)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=j
av=int32(*_u8(a,uint32(j)+4))
if av&64==0{v=j
goto h
}
aw=0
*_u8(a,uint32(l1)+17)=uint8(aw)
v=j
h:az= *_i64(a,uint32(l1)+12)
w=R+g<<4
*_i32(a,uint32(w)+12)=0
*_i64(a,uint32(w)+4)=az
*_i32(a,uint32(w))=v
*_i32(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+16)=l2
return l0
r:ar= *_i32(a,uint32(f)+124)
R=ar
goto g
m:f= *(*int32)(unsafe.Add(a,_consts[128]))
g= *_i32(a,uint32(f)+116)
*_i32(a,uint32(f)+116)=g+1
t= *(*int32)(unsafe.Add(a,_consts[129]))
if uint32(g)<uint32(t){goto r
}
N=t
O=t<<4
s:P=O+256
u=N+16
if uint32(u)<=uint32(g){N=u
O=P
goto s
}
*(*int32)(unsafe.Add(a,_consts[129]))=u
ao= *_i32(a,uint32(f)+124)
Q=Fn11463(m,ao,P)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(f)+124)=Q
R=Q
goto g
}
func Fn11953(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,ad,b,ae,k,af,q,ag,r,ah,l,ai,s,aj,ak,t int32
var u,v,w,al,am,x,y,an,z,ao,A,ap,B,n,aq,C int32
var D,o,ar,E,F,G,H,as,I,at,J,au,K,j,L,N int32
var av,aw,O,P,Q,R,ax,ay,S,p,T,az,aA,aB,e,f int32
var U,aC,V,aD,g,W,aE,X,aF,h,Y,aG,Z,aH,i,aI int32
var aJ,aa,c,aK int32
var aL,ab,aM,ac,aN,aO int64
d=0
ad=m.G0
b=ad-32
m.G0=b
ae= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(ae)+12)
*_i32(a,uint32(b)+28)=d
*_i64(a,uint32(b)+16)=0
af= *_i32(a,uint32(k)+348)
if af==4{goto i
}
am= *(*int32)(unsafe.Add(a,_consts[131]))
x= *_i32(a,uint32(am)+32)
if x==0{goto f
}
y= *_i32(a,uint32(x)+12)
if y==0{goto f
}
an= *_i32(a,uint32(y)+4)
if 0<=an{goto f
}
z=1
ao= *_i32(a,uint32(l0)+28)
if ao!=z{goto j
}
n=l0+48
aq=int32(*_u8(a,uint32(l0)+56))
if aq==6{goto k
}
D=1
o=Fn11520(m,n,D)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+28)=o
if o!=0{i=o
goto c
}
E=n
F=9
G=D
H=4
l:Fn11503(m,F,G,0,H,E)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:m.G0=b+32
return
d: *_i32(a,uint32(l1)+8)=1
goto b
e:aK= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aK+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=c
goto b
c:aO= *_i64(a,uint32(b)+16)
aI=Fn11948(m,b+12,k,aO,i,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI== -1{goto b
}
aa= *_i32(a,uint32(b)+12)
if aa==0{goto d
}
c=aa
goto e
i:q=1
ag= *_i32(a,uint32(l0)+28)
if ag!=q{goto m
}
l=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==4{goto n
}
s=1
aj=Fn11526(m,l,b+16,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{i=0
goto c
}
t=l
u=9
v=s
o:w=0
Fn11503(m,u,v,w,w,t)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
m:r=1
Fn11502(m,r,r)
a=m.M
ah=m.ExcPending
if ah==0{t=d
u=q
v=d
goto o
}
a:return
n:aL= *_i64(a,uint32(l))
*_i64(a,uint32(b)+16)=aL
i=0
goto c
f:I=1
at= *_i32(a,uint32(l0)+28)
if at!=I{goto p
}
j=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto q
}
if L==4{goto r
}
N=1
av=Fn11533(m,j,b+28,b+16,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto s
}
O=j
P=9
Q=N
R=28
t:Fn11503(m,P,Q,0,R,O)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
j:A=1
Fn11502(m,A,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
B=0
E=B
F=z
G=d
H=B
goto l
k:C= *_i32(a,uint32(n))
*_i32(a,uint32(b)+28)=C
i=C
goto c
g:T=Fn13647(m,ac)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+28)=T
aN= *_i64(a,uint32(b)+16)
aA=Fn11948(m,b+12,k,aN,T,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!= -1{goto u
}
g= *_i32(a,uint32(b)+28)
W= *_i32(a,uint32(g)+4)
if W&64!=0{goto b
}
aE= *_i32(a,uint32(g))
X=aE-1
*_i32(a,uint32(g))=X
if X!=0{goto b
}
if W&128!=0{goto v
}
Fn11415(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
h:if p!=0{i=p
goto c
}
aM= *_i64(a,uint32(b)+16)
ac=aM
goto g
q:S= *_i32(a,uint32(j))
*_i32(a,uint32(b)+28)=S
p=S
goto h
s:ay= *_i32(a,uint32(b)+28)
p=ay
goto h
p:J=1
Fn11502(m,J,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
K=0
O=K
P=I
Q=d
R=K
goto t
r: *_i32(a,uint32(b)+28)=0
ab= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=ab
ac=ab
goto g
w:h= *_i32(a,uint32(b)+28)
Y= *_i32(a,uint32(h)+4)
if Y&64!=0{goto d
}
aG= *_i32(a,uint32(h))
Z=aG-1
*_i32(a,uint32(h))=Z
if Z!=0{goto d
}
if Y&128!=0{goto x
}
Fn11415(m,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto d
u:e= *_i32(a,uint32(b)+12)
if e==0{goto w
}
f= *_i32(a,uint32(b)+28)
U= *_i32(a,uint32(f)+4)
if U&64!=0{c=e
goto e
}
aC= *_i32(a,uint32(f))
V=aC-1
*_i32(a,uint32(f))=V
if V!=0{c=e
goto e
}
if U&128!=0{goto y
}
Fn11415(m,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=e
goto e
y:Fn38023(m,f)
a=m.M
c=e
goto e
v:Fn38023(m,g)
a=m.M
goto b
x:Fn38023(m,h)
a=m.M
goto d
}
func Fn12158(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,j,P,k,Q,R,b,c,g,S,p,T,q,U,V,r int32
var h,W,s,X,t,Y,Z,u,v,aa,w,ab,x,e,ac,ad int32
var y,ae,z,A,af,B,ag,ah,C,D,f,ai,E,l,aj,F int32
var ak,G,al,am,H,an,ao,ap,I,i,aq,ar,as,at,au,n int32
var av,J,aw,K,ax,ay,az,o,aA,L,aB,N,aC,aD,aE,d int32
var aF int32
_=as
O= *_i32(a,uint32(l1)+8)
j=l0+O
P= *_i32(a,uint32(l1)+4)
k=l0+P
Q=int32(*_u8(a,uint32(k)+8))
if Q!=6{goto d
}
R=int32(*_u8(a,uint32(j)+8))
if R!=6{goto d
}
b= *_i32(a,uint32(j))
c= *_i32(a,uint32(k))
g= *_i32(a,uint32(c)+16)
if g==0{goto i
}
h= *_i32(a,uint32(b)+16)
if h==0{goto j
}
v= *_i32(a,uint32(c)+4)
aa= *_i32(a,uint32(b)+4)
w=v&aa&512
if v&64!=0{goto e
}
ab= *_i32(a,uint32(c))
if ab!=1{goto e
}
if uint32(-25-h)<uint32(g){goto k
}
x=g+h
e=Fn11467(m,c,1,x,24)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(e)+16)=x
ad= *_i32(a,uint32(e)+4)
y=ad& -513
*_i32(a,uint32(e)+4)=y
*_i64(a,uint32(e)+8)=0
ae= *_i32(a,uint32(b)+16)
z=ae+1
if z!=0{goto l
}
m: *_i32(a,uint32(e)+4)=y|w
af= *_i32(a,uint32(l1)+12)
B=l0+af
*_i32(a,uint32(B)+8)=262
*_i32(a,uint32(B))=e
ag=int32(*_u8(a,uint32(b)+4))
if ag&64!=0{d=l1
goto a
}
ah= *_i32(a,uint32(b))
C=ah-1
*_i32(a,uint32(b))=C
if C==0{i=b
goto c
}
d=l1
a:return d+28
k:Fn13872(m,1,8734349,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0))=l1
ar= *_i32(a,uint32(l1)+12)
as=Fn13677(m,l0+ar,k,j)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(l1)+4)
n=l0+au
av=int32(*_u8(a,uint32(n)+9))
if av==0{goto f
}
J= *_i32(a,uint32(n))
aw= *_i32(a,uint32(J))
K=aw-1
*_i32(a,uint32(J))=K
if K!=0{goto f
}
ax= *_i32(a,uint32(n))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
f:az= *_i32(a,uint32(l1)+8)
o=l0+az
aA=int32(*_u8(a,uint32(o)+9))
if aA==0{goto g
}
L= *_i32(a,uint32(o))
aB= *_i32(a,uint32(L))
N=aB-1
*_i32(a,uint32(L))=N
if N!=0{goto g
}
aC= *_i32(a,uint32(o))
Fn13802(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
g:aE= *_i32(a,uint32(l0))
d=aE
goto a
c:Fn11415(m,i)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
d=l1
goto a
i:S= *_i32(a,uint32(l1)+12)
p=l0+S
*_i32(a,uint32(p))=b
T= *_i32(a,uint32(b)+4)
if T&64!=0{goto n
}
q=262
o: *_i32(a,uint32(p)+8)=q
U=int32(*_u8(a,uint32(c)+4))
if U&64!=0{d=l1
goto a
}
V= *_i32(a,uint32(c))
r=V-1
*_i32(a,uint32(c))=r
if r==0{i=c
goto c
}
d=l1
goto a
n:q=6
goto o
j:W= *_i32(a,uint32(l1)+12)
s=l0+W
*_i32(a,uint32(s))=c
X= *_i32(a,uint32(c)+4)
if X&64!=0{goto p
}
t=262
q: *_i32(a,uint32(s)+8)=t
Y=int32(*_u8(a,uint32(b)+4))
if Y&64!=0{d=l1
goto a
}
Z= *_i32(a,uint32(b))
u=Z-1
*_i32(a,uint32(b))=u
if u==0{i=b
goto c
}
d=l1
goto a
p:t=6
goto q
e:D=g+h
f=Fn11462(m,(D+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
*_i32(a,uint32(f)+16)=D
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
E=f+20
l= *_i32(a,uint32(c)+16)
if l!=0{goto r
}
s:aj= *_i32(a,uint32(b)+16)
F=aj+1
if F!=0{goto t
}
u: *_i32(a,uint32(f)+4)=w|22
ak= *_i32(a,uint32(l1)+12)
G=l0+ak
*_i32(a,uint32(G))=f
*_i32(a,uint32(G)+8)=262
al=int32(*_u8(a,uint32(c)+4))
if al&64!=0{goto h
}
am= *_i32(a,uint32(c))
H=am-1
*_i32(a,uint32(c))=H
if H!=0{goto h
}
Fn11415(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
h:ao=int32(*_u8(a,uint32(b)+4))
if ao&64!=0{d=l1
goto a
}
ap= *_i32(a,uint32(b))
I=ap-1
*_i32(a,uint32(b))=I
if I!=0{d=l1
goto a
}
i=b
goto c
b:return 0
l:A=20
base.MemoryCopy(m,e+g+A,b+A,z)
goto m
r:base.MemoryCopy(m,E,c+20,l)
goto s
t:base.MemoryCopy(m,E+l,b+20,F)
goto u
}
func Fn13370(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,b,Q,R,S,r,T,i,s,U,c,t,V,W int32
var X,Y,Z,j,u,n,v,w,o,f,aa,d,ab,e,ac,g int32
var ad,x,ae,af,y,z,A,B,ag,C,k,ah,ai,aj,ak,D int32
var E,F,al,am,an,G,ao,H,h,I,ap,aq,p,J,ar,as int32
var at,K,au,L,av,aw,q,l,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int64
_=ae
N=m.G0
O=m.G4
if N-O<65536{goto f
}
P=m.G0
b=P-32
m.G0=b
Q= *_i32(a,uint32(l1)+312)
if Q!=0{goto g
}
h:S=int32(*_u8(a,uint32(l0)+16))
r= *_i32(a,uint32(l1)+180)
if r!=0{goto i
}
j:A= *_i32(a,uint32(l1)+68)
if A!=0{goto k
}
l:F=0
al= *_i32(a,uint32(l1)+128)
am= *_i32(a,uint32(l0)+128)
Fn13270(m,l0+104,al+am,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
G= *_i32(a,uint32(l1)+124)
if G!=0{goto m
}
n:au=int32(*_u8(a,uint32(l0)+16))
if au&1!=0{goto b
}
L= *_i32(a,uint32(l1)+292)
if L==0{goto b
}
av=m.T0[L].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!= -1{goto b
}
q= *_i32(a,uint32(l0)+16)
if q&2!=0{goto o
}
if q&1!=0{goto p
}
if q&268435456!=0{goto q
}
l=8549520
c:ax= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+8)=ay
*_i32(a,uint32(b)+4)=ax
*_i32(a,uint32(b))=l
Fn13872(m,16,9204460,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
g:Fn13364(m,l0,l1)
a=m.M
R=m.ExcPending
if R==0{goto h
}
a:return
i:T= *_i32(a,uint32(l1)+176)
i=T
s=r<<5
r:U=int32(*_u8(a,uint32(i+8)))
if U==0{goto d
}
c= *_i32(a,uint32(i))
t= *_i32(a,uint32(i+24))
V=Fn13362(m,l0,c,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto d
}
X=int32(*_u8(a,uint32(c)+8))
if X!=11{goto s
}
Y= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=Y&-16781313|16777216
Z=int32(*_u8(a,uint32(l1)+16))
if Z&128==0{goto t
}
j= *(*int32)(unsafe.Add(a,_consts[132]))
u= *_i32(a,uint32(j)+4)
n= *_i32(a,uint32(j))
if 40<=uint32(u-n){goto u
}
v=56
w=u-j
if uint32(w)<=uint32(v){goto v
}
o=w
w:f=Fn11462(m,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(f)+8)=j
*(*int32)(unsafe.Add(a,_consts[132]))=f
*_i32(a,uint32(f)+4)=f+o
*_i32(a,uint32(f))=f+56
d=f+16
x:aA= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=aA
aB= *_i64(a,uint32(c)+32)
*_i64(a,uint32(d)+32)=aB
aC= *_i64(a,uint32(c)+24)
*_i64(a,uint32(d)+24)=aC
aD= *_i64(a,uint32(c)+16)
*_i64(a,uint32(d)+16)=aD
aE= *_i64(a,uint32(c))
*_i64(a,uint32(d))=aE
ab= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=ab|8
e=d
e:ac=int32(*_u8(a,uint32(l0)))
if ac!=1{goto y
}
g=Fn11413(m,40)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
aF= *_i64(a,uint32(e)+32)
*_i64(a,uint32(g)+32)=aF
aG= *_i64(a,uint32(e)+24)
*_i64(a,uint32(g)+24)=aG
aH= *_i64(a,uint32(e)+16)
*_i64(a,uint32(g)+16)=aH
aI= *_i64(a,uint32(e)+8)
*_i64(a,uint32(g)+8)=aI
aJ= *_i64(a,uint32(e))
*_i64(a,uint32(g))=aJ
x=g
z: *_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=x
ae=Fn13286(m,l0+160,t,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d:y=32
z=s-y
if z!=0{i=i+y
s=z
goto r
}
goto j
s:e=c
goto e
t:e=c
goto e
u: *_i32(a,uint32(j))=n+40
d=n
goto x
v:o=v
goto w
y:x=e
goto z
k:if S&1!=0{goto A
}
B=109
B:ag= *_i32(a,uint32(l1)+64)
C=A<<5
k=ag
C:ah=int32(*_u8(a,uint32(k+8)))
if ah!=0{goto D
}
E:D=32
E=C-D
if E!=0{C=E
k=k+D
goto C
}
goto l
A:B=77
goto B
D:ai= *_i32(a,uint32(k+24))
aj= *_i32(a,uint32(k))
Fn13363(m,ai,aj,l0,1,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto E
m:ao= *_i32(a,uint32(l1)+120)
H=G
h=ao
I=F
F:ap=int32(*_u8(a,uint32(l1)+112))
if ap&4!=0{goto G
}
aq= *_i32(a,uint32(h)+24)
p=aq
J=h+32
H:ar=int32(*_u8(a,uint32(h)+8))
if ar!=0{goto I
}
J:K=H-1
if K!=0{H=K
h=J
I=p
goto F
}
goto n
G:p=I
J=h+16
goto H
I:as= *_i32(a,uint32(h))
Fn13361(m,as,p,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto J
b:m.G0=b+32
return
o:l=8502995
goto c
p:l=8996001
goto c
q:l=8771524
goto c
}
func Fn13567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,b,i,j,r,s,t,I,k,u,J,g,K,L,N,O int32
var v,P,w,Q,d,x,R,y,z,l,S,T,U,V,W,X int32
var Y,Z,aa,c,ab,ac,ad,ae,A,af,ag,e,B,ah,ai,C int32
var D,n,aj,ak,al,am,an,ao,ap,aq,ar,f,as,h,at,E int32
var au,av,aw,ax,ay,az,o int32
var aA,aB,aC,aD int64
var p,aE,F,q,aF,G float64
H=m.G0
b=H-32
m.G0=b
i= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(i)+288)
if j!=0{goto j
}
Fn13565(m,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
o=0
g:m.G0=b+32
return o
j:r= *_i32(a,uint32(l1)+8)
if r&65280==0{g=l1
goto h
}
if r&255==10{goto k
}
k=l1
l:u= *_i32(a,uint32(k))
J= *_i32(a,uint32(u))
*_i32(a,uint32(u))=J+1
g=k
h:K= *_i32(a,uint32(g))
L= *_i32(a,uint32(g)+4)
N= *_i32(a,uint32(g)+8)
O= *_i32(a,uint32(l0))
v=1
*_i32(a,uint32(l0))=O+v
*_i32(a,uint32(b)+8)=N
*_i32(a,uint32(b)+4)=L
*_i32(a,uint32(b))=K
P= *_i32(a,uint32(j)+4)
w=0
Fn12023(m,P,l0,i,b+16,v,b,w,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=b+16
m:x=int32(*_u8(a,uint32(d)+8))
if x!=10{goto n
}
ag= *_i32(a,uint32(d))
d=ag+8
goto m
k:s= *_i32(a,uint32(l1))
t=s+8
I=int32(*_u8(a,uint32(s)+17))
if I==0{g=t
goto h
}
k=t
goto l
a:return 0
d:at= *_i32(a,uint32(l0))
E=at-1
*_i32(a,uint32(l0))=E
if E==0{goto o
}
aw= *_i32(a,uint32(l0)+4)
if aw&-1008==0{goto p
}
i:Fn13803(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
o=h
goto g
q:e=b+16
r:B=int32(*_u8(a,uint32(e)+8))
if base.B2i32(B!=10)==0{goto s
}
switch B-3{case 0:goto e
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
default:}
z:f=0
b:Fn13803(m,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
h=f
goto d
n:switch x-3{case 0:goto f
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
case 6:goto F
default:}
G:c=0
c:Fn13803(m,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if l2==0{h=c
goto d
}
if c==0{h=c
goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[5]))
if ac!=0{h=c
goto d
}
ad= *_i32(a,uint32(j))
ae= *_i32(a,uint32(l0)+16)
A=0
Fn12023(m,ad,l0,ae,b+16,1,b,A,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto q
F:aa= *_i32(a,uint32(d))
aB= *_i64(a,uint32(aa)+8)
c=base.B2i32(aB!=0)
goto c
E:V= *_i32(a,uint32(d))
W= *_i32(a,uint32(V)+20)
X= *_i32(a,uint32(W)+72)
if X==3658{goto H
}
Y=Fn13669(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto c
D:T= *_i32(a,uint32(d))
U= *_i32(a,uint32(T)+24)
c=base.B2i32(U!=0)
goto c
f:c=1
goto c
C:y= *_i32(a,uint32(d))
z= *_i32(a,uint32(y)+16)
if 1<uint32(z){goto f
}
l=0
if z==l{c=l
goto c
}
S=int32(*_u8(a,uint32(y)+20))
if S==48{c=l
goto c
}
goto f
B:p= *_f64(a,uint32(d))
if base.F64_ne(p,p)!=0{goto I
}
F=p
J:if base.F64_ne(F,float64(0))!=0{goto f
}
goto G
A:aA= *_i64(a,uint32(d))
c=base.B2i32(aA!=0)
goto c
I:Fn13644(m,18)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
aE= *_f64(a,uint32(d))
F=aE
goto J
H:c=1
goto c
s:ah= *_i32(a,uint32(e))
e=ah+8
goto r
y:ar= *_i32(a,uint32(e))
aD= *_i64(a,uint32(ar)+8)
f=base.B2i32(aD!=0)
goto b
x:am= *_i32(a,uint32(e))
an= *_i32(a,uint32(am)+20)
ao= *_i32(a,uint32(an)+72)
if ao==3658{goto K
}
ap=Fn13669(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f=ap
goto b
w:ak= *_i32(a,uint32(e))
al= *_i32(a,uint32(ak)+24)
f=base.B2i32(al!=0)
goto b
e:f=1
goto b
v:C= *_i32(a,uint32(e))
D= *_i32(a,uint32(C)+16)
if 1<uint32(D){goto e
}
n=0
if D==n{f=n
goto b
}
aj=int32(*_u8(a,uint32(C)+20))
if aj==48{f=n
goto b
}
goto e
u:q= *_f64(a,uint32(e))
if base.F64_ne(q,q)!=0{goto L
}
G=q
M:if base.F64_ne(G,float64(0))!=0{goto e
}
goto z
t:aC= *_i64(a,uint32(e))
f=base.B2i32(aC!=0)
goto b
L:Fn13644(m,18)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aF= *_f64(a,uint32(e))
G=aF
goto M
K:f=1
goto b
o:Fn13596(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn13803(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
o=h
goto g
p:Fn13207(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto i
goto i
}
func Fn14227(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var t,d,P,Q,u,R,S,T,U,v,ao,ap,V,W,w,f int32
var X,x,g,aq,Y,h,Z,i,j,aa,y,z,ar,as,ab,ac int32
var ad,k,A,c,B,ae,af,l,ag,ah,n,o,ai,C,D,at int32
var aj,b,au,E,F,ak,av,p,G,q,aw,r,ax,H,I int32
var ay,e,J,K,az,al,L,aA,aB,N,am,O,an,aC,s int64
_,_=au,ax
t=0
d= *_i32(a,uint32(l0)+88)
if 3<=uint32(d){goto e
}
ac= *_i32(a,uint32(l0)+76)
if ac==0{goto c
}
aB=int64(*_u32(a,uint32(l0)+80))
ad= *_i32(a,uint32(l0)+68)
N=base.I64_extend_i32_u(ad)
k=t
A=ac
f:c= -1
B=int32(uint32(A-k)>>1)+k
am=base.I64_extend_i32_u(B)
O=am<<3+aB
if uint64(N)<uint64(O){b=c
goto b
}
if uint64(N-O)<8{b=c
goto b
}
ae= *_i32(a,uint32(l0)+64)
af=ae+base.I32_wrap_i64(O)
l= *_i32(a,uint32(af+4))
ag=8
ah=int32(*_u8(a,uint32(l0)+72))
if ah!=0{goto g
}
n=l
h:if uint32(ad)<uint32(n){b=c
goto b
}
o= *_i32(a,uint32(af))
ai=8
if ah!=0{goto i
}
C=o
j:if uint64(N-base.I64_extend_i32_u(n))<=uint64(base.I64_extend_i32_u(C)){b=c
goto b
}
D=n+ae
if D==0{b=c
goto b
}
at=int32(*_u8(a,uint32(C+D)))
if at!=0{b=c
goto b
}
aj=Fn37990(m,l1,D)
a=m.M
if aj==0{s=am
goto d
}
b=aj
b:au=base.B2i32(b<0)
if b<0{goto k
}
E=B+1
l:if b<0{goto m
}
F=A
n:if uint32(E)<uint32(F){k=E
A=F
goto f
}
c:an= -1
ak= *_i32(a,uint32(l0)+100)
if ak==0{s=an
goto d
}
av= *_i32(a,uint32(l0)+96)
p=0
G=ak
o:q=int32(uint32(G-p)>>1)+p
aw= *_i32(a,uint32(av+q*12))
r=Fn37990(m,l1,aw)
a=m.M
if r==0{goto p
}
ax=base.B2i32(r<0)
if r<0{goto q
}
H=q+1
r:if r<0{goto s
}
I=G
t:if uint32(H)<uint32(I){p=H
G=I
goto o
}
s=an
d:return s
e:P=int32(*_u8(a,uint32(l1)))
if P==0{goto u
}
Q=P
u=l1+1
R=t
v:S=Q&255+R<<4
T=int32(uint32(S)>>24)&240^S&268435455
U=int32(*_u8(a,uint32(u)))
if U!=0{Q=U
u=u+1
R=T
goto v
}
v=T
w:ao=base.I32_rem_u_s(v,d)
ap=base.I32_rem_u_s(v,d-2)
ay=int64(*_u32(a,uint32(l0)+92))
V= *_i32(a,uint32(l0)+68)
e=base.I64_extend_i32_u(V)
W=d
J=base.I64_extend_i32_u(ao)
x:K=J<<2+ay
if uint64(e)<uint64(K){goto c
}
if uint64(e-K)<4{goto c
}
w= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(w+base.I32_wrap_i64(K)))
X=8
x=int32(*_u8(a,uint32(l0)+72))
if x!=0{goto y
}
g=f
z:if g==0{goto c
}
aq= *_i32(a,uint32(l0)+76)
if uint32(aq)<uint32(g){goto a
}
az=int64(*_u32(a,uint32(l0)+80))
al=base.I64_extend_i32_u(g-1)
L=az+al<<3
if uint64(e)<uint64(L){goto a
}
if uint64(e-L)<8{goto a
}
Y=w+base.I32_wrap_i64(L)
h= *_i32(a,uint32(Y+4))
Z=8
if x!=0{goto A
}
i=h
B:if uint32(V)<uint32(i){goto a
}
j= *_i32(a,uint32(Y))
aa=8
if x!=0{goto C
}
y=j
D:if uint64(e-base.I64_extend_i32_u(i))<=uint64(base.I64_extend_i32_u(y)){goto a
}
z=w+i
if z==0{goto a
}
ar=int32(*_u8(a,uint32(y+z)))
if ar!=0{goto a
}
as=Fn37990(m,z,l1)
a=m.M
if as==0{s=al
goto d
}
a:aA=base.I64_rem_u_s(J+base.I64_extend_i32_u(ap+1),base.I64_extend_i32_u(d))
ab=W-1
if ab!=0{W=ab
J=aA
goto x
}
goto c
u:v=t
goto w
y:g=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(X)%32))^base.I32_rotr(f,X)
goto z
A:i=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(Z)%32))^base.I32_rotr(h,Z)
goto B
C:y=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(j,aa)
goto D
g:n=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(ag)%32))^base.I32_rotr(l,ag)
goto h
i:C=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(o,ai)
goto j
k:E=k
goto l
m:F=B
goto n
p:aC=int64(*_u32(a,uint32(l0)+76))
return aC+base.I64_extend_i32_u(q)
q:H=p
goto r
s:I=q
goto t
}
func Fn14285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,i,az,Q,x,j,aA,b,aB,aC,y,z,R,S,T int32
var A,U,V,o,aD,W,c,X,Y,n,aE,d,Z,B,C,D int32
var aa,ab,e,E,ac,ad,F,G,H,ae,af,p,ag,I,q,f int32
var J,aF,aG,r,ah,ai,aH,aj,ak,aI,aJ,al,s,aK,t,am int32
var k,aL,aM,g,K,L,N,an,ao,ap,O,aq,P,ar,h,aN int32
var aO,u,as,at,au,aP,av,aQ,aw,aR,aS,aT,ax,ay,l int32
var aU,aV,aW,aX,aY,aZ,a0,a1,a2 int64
v=1
w= *(*int32)(unsafe.Add(a,_consts[133]))
if w==0{l=v
goto a
}
i=w
l:az= *_i32(a,uint32(i)+4)
if l0==az{goto m
}
Q= *_i32(a,uint32(i))
if Q!=0{i=Q
goto l
}
l=v
a:return l
d:if l1==0{goto n
}
o:o=w
p:aD= *_i32(a,uint32(o)+4)
if l0!=aD{goto q
}
c=o
r:X= *_i32(a,uint32(c)+24)
Y= *_i32(a,uint32(c)+20)
aW= *_i64(a,uint32(c)+8)
if aW==0{goto s
}
n=0
t:aE= *_i32(a,uint32(c)+16)
d=int32(uint32(aE)>>3)
if uint32(d)<=uint32(n){e=n
goto e
}
Z=n<<3
B=n
C=Z+X
D=Y+Z
u:aX= *_i64(a,uint32(D))
aY= *_i64(a,uint32(C))
if aX!=aY{e=B
goto e
}
aa=8
ab=B+1
if d!=ab{B=ab
C=C+aa
D=D+aa
goto u
}
e=d
e:if uint32(e)<uint32(d){goto v
}
E=d
w:if uint32(d)<=uint32(e){p=E
goto f
}
ac=d<<3
ad=8
F=ac+X-ad
G=d
H=Y+ac-ad
x:aZ= *_i64(a,uint32(H))
a0= *_i64(a,uint32(F))
if aZ==a0{goto y
}
p=G
f:if e==p{goto g
}
ag=3
I=p<<(uint(ag)%32)
q=e<<(uint(ag)%32)
f=q
h:if uint32(f)<uint32(I){goto z
}
ak=I-q
if ak==0{goto g
}
aI= *_i32(a,uint32(c)+24)
aJ= *_i32(a,uint32(c)+20)
base.MemoryCopy(m,aI+q,aJ+q,ak)
g:al=c
A:s= *_i32(a,uint32(al))
if s==0{goto b
}
aK= *_i32(a,uint32(s)+4)
if l0!=aK{al=s
goto A
}
c=s
goto r
B:x=i
i:j= *_i32(a,uint32(x))
if j==0{l=v
goto a
}
aA= *_i32(a,uint32(j)+4)
if aA!=l0{x=j
goto i
}
aV= *_i64(a,uint32(j)+8)
if aV!=0{x=j
goto i
}
b=j
goto d
m:aU= *_i64(a,uint32(i)+8)
if aU!=0{goto B
}
b=i
goto d
b:t=0
C:am=t<<1
k=int32(*_u8(a,uint32(am)+uint32(_consts[134])))
aL= *_i32(a,uint32(b)+20)
aM= *_i32(a,uint32(b)+24)
g=int32(*_u8(a,uint32(am)+uint32(_consts[135])))
K=0
if g==K{P=K
goto j
}
L=k+aL
N=aM+k
an=g
D:ao=int32(*_u8(a,uint32(L)))
ap=int32(*_u8(a,uint32(N)))
if ao==ap{goto E
}
P=ao-ap
j:if P==0{goto c
}
ar=g+k
h=k
k:if uint32(ar)<=uint32(h){goto F
}
aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(b)+20)
a2= *_i64(a,uint32(b)+8)
u=Fn37740(m,aN,aO+h,ar-h,a2+base.I64_extend_i32_u(h))
a=m.M
as=0
if as<u{goto G
}
at=as
H:au=at+h
if 0<u{h=au
goto k
}
aP= *(*int32)(unsafe.Add(a,_consts[97]))
av=0
if base.B2i32(aP!=27)|base.B2i32(av<=u)==av{h=au
goto k
}
if t!=7{l=0
goto a
}
if g!=0{goto I
}
J:return 1
n:aB= *_i32(a,uint32(b)+20)
aC= *_i32(a,uint32(b)+24)
y=aB
z=aC
R=96
K:S=int32(*_u8(a,uint32(y)))
T=int32(*_u8(a,uint32(z)))
if S==T{goto L
}
V=S-T
M:if V==0{goto b
}
goto o
L:A=1
U=R-A
if U!=0{y=y+A
z=z+A
R=U
goto K
}
V=0
goto M
q:W= *_i32(a,uint32(o))
if W!=0{o=W
goto p
}
goto b
s:n=17
goto t
v:E=e
goto w
y:ae=8
af=G-1
if uint32(e)<uint32(af){F=F-ae
G=af
H=H-ae
goto x
}
p=E
goto f
z:J=0
aF= *_i32(a,uint32(c)+4)
aG= *_i32(a,uint32(c)+20)
a1= *_i64(a,uint32(c)+8)
r=Fn37740(m,aF,aG+f,I-f,a1+base.I64_extend_i32_u(f))
a=m.M
if J<r{goto N
}
ah=J
O:ai=ah+f
if 0<r{f=ai
goto h
}
aH= *(*int32)(unsafe.Add(a,_consts[97]))
aj=0
if base.B2i32(aH!=27)|base.B2i32(aj<=r)==aj{f=ai
goto h
}
l=J
goto a
N:ah=r
goto O
P:l=ax
goto a
c:ax=1
ay=t+ax
if ay!=8{t=ay
goto C
}
goto P
E:O=1
aq=an-O
if aq!=0{L=L+O
N=N+O
an=aq
goto D
}
P=K
goto j
F:if g==0{goto c
}
aS= *_i32(a,uint32(b)+24)
aT= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,aS+k,aT+k,g)
goto c
G:at=u
goto H
I:aQ= *_i32(a,uint32(b)+24)
aw=128
aR= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,aQ+aw,aR+aw,g)
goto J
}
func Fn14304(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,r,O,i,P,Q,s,t,j,u,v,g,k,l,R int32
var S,T,U,V,w,W,X,Y,n,Z,aa,h,ab,ac,ad,ae int32
var o,af,d,ag,ah,ai,aj,x,ak,y,al,z,am,A,an,B int32
var C,ao,ap,e,aq,ar,as,at,au,p,D,E,av,F,G,aw int32
var ax,ay,H,c,az,I,aA,J,aB,aC,aD,q,K,aE,L int32
var f,aF int64
_=Q
N=m.G0
b=N-144
m.G0=b
r= *_i32(a,uint32(l0)+12)
if r!=0{goto e
}
i=9844351
f:P=int32(*_u8(a,uint32(i)))
f=0
*_i64(a,uint32(b)+104)=f
*_i64(a,uint32(b)+128)=f
Q=28089392
s= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=b+96
*_i64(a,uint32(b)+136)=f
*_i64(a,uint32(b)+120)=f
*_i64(a,uint32(b)+112)=f
*_i64(a,uint32(b)+96)=f
*_i32(a,uint32(b)+108)=l0
*_i32(a,uint32(b)+128)=s
t= *_i32(a,uint32(l1)+32)
if t!=0{goto g
}
L=s
h: *(*int32)(unsafe.Add(a,_consts[131]))=L
m.G0=b+144
return
e:O= *_i32(a,uint32(r)+4)
i=O+20
goto f
g:if P!=0{goto i
}
j=9844351
j:u=0
v=t
g=u
k=u
l=8
k:R= *_i32(a,uint32(l1)+36)
S= *_i32(a,uint32(R+g+12))
if S&18==16{goto l
}
q=v
m:K=k+1
if uint32(K)<uint32(q){v=q
g=g+16
k=K
l=l+20
goto k
}
aE= *_i32(a,uint32(b)+128)
L=aE
goto h
i:j=9362338
goto j
l: *_i32(a,uint32(b)+88)=0
T= *_i32(a,uint32(l0)+28)
U=Fn14306(m,b+80,l0,k)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U== -1{goto n
}
A=T+l
an= *_i32(a,uint32(A))
if an&33554431==0{goto c
}
B=A-4
C=1
ao=Fn12060(m,B,b+80,C,C)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if ao!=0{goto c
}
aF= *_i64(a,uint32(B))
*_i64(a,uint32(b)+56)=aF
e=Fn11835(m,b+56)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
ar= *_i32(a,uint32(l1)+36)
as= *_i32(a,uint32(ar+g))
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(l1)+4)
p=b+80
D=int32(*_u8(a,uint32(p)+8))
if D==10{goto o
}
F=p
G=D
p:switch G&255-2{case 0:goto q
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
default:H=8793884
}
F:c=H
a: *_i32(a,uint32(b+52))=e+20
*_i32(a,uint32(b+48))=c
*_i32(a,uint32(b)+44)=as
*_i32(a,uint32(b)+40)=au
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=i
Fn14294(m,at,8612159,b+32)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
I= *_i32(a,uint32(e)+4)
if I&64!=0{goto c
}
aA= *_i32(a,uint32(e))
J=aA-1
*_i32(a,uint32(e))=J
if J!=0{goto c
}
if I&128!=0{goto G
}
Fn11415(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
c:Fn13803(m,b+80)
a=m.M
aC=m.ExcPending
if aC==0{aD= *_i32(a,uint32(l1)+32)
q=aD
goto m
}
b:return
n:w= *(*int32)(unsafe.Add(a,_consts[5]))
if w==0{goto H
}
W= *(*int32)(unsafe.Add(a,_consts[136]))
X= *(*int32)(unsafe.Add(a,_consts[137]))
Y= *_i32(a,uint32(X)+112)
n=Fn11639(m,W,w,Y,1,b- -64)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa=int32(*_u8(a,uint32(n)+8))
if aa==6{goto I
}
ad=Fn13655(m,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
o=ad
d:Fn11968(m)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
d=o
J:ag= *_i32(a,uint32(l1)+36)
ah= *_i32(a,uint32(ag+g))
ai= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(l1)+4)
if d!=0{goto K
}
x=8738096
L: *_i32(a,uint32(b+16))=x
*_i32(a,uint32(b)+12)=ah
*_i32(a,uint32(b)+8)=aj
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b))=i
Fn14294(m,ai,8622936,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if d==0{goto c
}
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto c
}
al= *_i32(a,uint32(d))
z=al-1
*_i32(a,uint32(d))=z
if z!=0{goto c
}
if y&128!=0{goto M
}
Fn11415(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto c
H:d=0
goto J
I:h= *_i32(a,uint32(n))
ab=int32(*_u8(a,uint32(h)+4))
if ab&64!=0{o=h
goto d
}
ac= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ac+1
o=h
goto d
K:x=d+20
goto L
M:Fn38023(m,d)
a=m.M
goto c
D:H=8787396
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
w:aw= *_i32(a,uint32(F))
ax= *_i32(a,uint32(aw)+16)
ay= *_i32(a,uint32(ax)+4)
c=ay+20
goto a
o:E= *_i32(a,uint32(p))
av=int32(*_u8(a,uint32(E)+16))
F=E+8
G=av
goto p
G:Fn38023(m,e)
a=m.M
goto c
}
func Fn14609(m*base.Module,l0 int32){a:=m.M
var g,E,F,G,i,b,c,H,I,J,K,L,N,O,P,j int32
var k,Q,R,l,h,S,n,o,p,q,r,d,T,s,U,V int32
var e,W,t,X,u,f,v,Y,Z,aa,ab,ac,ad,ae,af,w int32
var ag,ah,ai,aj,ak,x,al,am,an,ao,ap,y,aq,ar,as,at int32
var au,z,av,aw,ax,ay,az,A,aA,aB,aC,aD,aE,B,aF,aG int32
var aH,aI,aJ,C,aK,aL,aM,aN,aO,D,aP,aQ,aR,aS int32
g=0
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
m.G0=G-32
if l0!=0{goto j
}
k:aS=m.G0
m.G0=aS+32
return
i:base.Wasm_trap_unreachable()
for{}
j:i= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+20)
switch c-350{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
default:}
P= *_i32(a,uint32(l0)+28)
j=base.B2i32(P==0)&i
if 356<uint32(c){h=j
goto r
}
k=j
s:Q= *_i32(a,uint32(b)+uint32(_consts[138]))
R= *_i32(a,uint32(b)+364)
if uint32(Q)<uint32(R){goto t
}
l=0
u:h=l
r:S= *_i32(a,uint32(b)+344)
if S!=1{goto v
}
if h==0{d=g
goto c
}
n= *_i32(a,uint32(l0)+8)
o=n-630
if int32(1)<<(uint(o)%32)&37!=0{goto w
}
p=0
x:if p!=0{d=g
goto c
}
q=c-350
if int32(1)<<(uint(q)%32)&261!=0{goto y
}
r=0
z:if r!=0{d=g
goto c
}
if uint32(c)<357{goto A
}
d=base.B2i32(n==540)
c:T= *_i32(a,uint32(b)+372)
if T!=0{goto B
}
s=0
if c==350{e=s
goto d
}
if d!=0{goto f
}
e=s
d:W= *_i32(a,uint32(b)+384)
if W!=0{t=e
goto C
}
if e==0{goto e
}
D:t=base.B2i32(c!=351)
C:if t==0{goto e
}
E:X= *_i32(a,uint32(l0)+80)
u= *_i32(a,uint32(b)+uint32(_consts[139]))
f=X
g:v=int32(*_u8(a,uint32(f)))
switch v{case 0:goto F
default:case 10:goto G
}
aa= *_i32(a,uint32(u)+16)
ab= *_i32(a,uint32(u)+20)
m.T0[ab].(func(*base.Module,int32,int32))(m,aa,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=f+1
goto g
b:O= *_i32(a,uint32(l0)+28)
k=base.B2i32(O==0)&i
goto s
q:N= *_i32(a,uint32(b)+uint32(_consts[140]))
*_i32(a,uint32(b)+uint32(_consts[140]))=N+1
goto b
p:L= *_i32(a,uint32(b)+uint32(_consts[138]))
*_i32(a,uint32(b)+uint32(_consts[138]))=L+1
goto b
o:K= *_i32(a,uint32(b)+uint32(_consts[141]))
*_i32(a,uint32(b)+uint32(_consts[141]))=K+1
goto b
n:J= *_i32(a,uint32(b)+uint32(_consts[142]))
*_i32(a,uint32(b)+uint32(_consts[142]))=J+1
goto b
m:I= *_i32(a,uint32(b)+uint32(_consts[143]))
*_i32(a,uint32(b)+uint32(_consts[143]))=I+1
goto b
l:H= *_i32(a,uint32(b)+uint32(_consts[144]))
*_i32(a,uint32(b)+uint32(_consts[144]))=H+1
goto b
t:l=k
goto u
e:if l0!=0{goto H
}
h:goto k
f:e=base.B2i32(c!=358)
goto d
A:U= *_i32(a,uint32(b)+372)
if U!=0{goto I
}
if c==350{e=0
goto d
}
goto f
v:d=h
goto c
w:p=base.B2i32(uint32(o)<=5)
goto x
y:r=base.B2i32(uint32(q)<=8)
goto z
B:e=d
goto d
I:V= *_i32(a,uint32(b)+384)
if V!=0{goto E
}
goto D
F:ad= *_i32(a,uint32(b)+uint32(_consts[139]))
Fn14471(m,10,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
G:Y= *_i32(a,uint32(b)+uint32(_consts[139]))
Fn14471(m,10,Y)
a=m.M
Z=m.ExcPending
if Z==0{f=f+1
goto g
}
a:return
H:af= *_i32(a,uint32(l0))
w= *_i32(a,uint32(af)+uint32(_consts[145]))
ag= *_i32(a,uint32(l0)+36)
ah= *_i32(a,uint32(w))
ai= *_i32(a,uint32(ah)+8)
m.T0[ai].(func(*base.Module,int32,int32))(m,w,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0))
x= *_i32(a,uint32(ak)+uint32(_consts[145]))
al= *_i32(a,uint32(l0)+52)
am= *_i32(a,uint32(x))
an= *_i32(a,uint32(am)+8)
m.T0[an].(func(*base.Module,int32,int32))(m,x,al)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0))
y= *_i32(a,uint32(ap)+uint32(_consts[145]))
aq= *_i32(a,uint32(l0)+56)
ar= *_i32(a,uint32(y))
as= *_i32(a,uint32(ar)+8)
m.T0[as].(func(*base.Module,int32,int32))(m,y,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0))
z= *_i32(a,uint32(au)+uint32(_consts[145]))
av= *_i32(a,uint32(l0)+60)
aw= *_i32(a,uint32(z))
ax= *_i32(a,uint32(aw)+8)
m.T0[ax].(func(*base.Module,int32,int32))(m,z,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0))
A= *_i32(a,uint32(az)+uint32(_consts[145]))
aA= *_i32(a,uint32(l0)+64)
aB= *_i32(a,uint32(A))
aC= *_i32(a,uint32(aB)+8)
m.T0[aC].(func(*base.Module,int32,int32))(m,A,aA)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0))
B= *_i32(a,uint32(aE)+uint32(_consts[145]))
aF= *_i32(a,uint32(l0)+76)
aG= *_i32(a,uint32(B))
aH= *_i32(a,uint32(aG)+8)
m.T0[aH].(func(*base.Module,int32,int32))(m,B,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0))
C= *_i32(a,uint32(aJ)+uint32(_consts[145]))
aK= *_i32(a,uint32(l0)+80)
aL= *_i32(a,uint32(C))
aM= *_i32(a,uint32(aL)+8)
m.T0[aM].(func(*base.Module,int32,int32))(m,C,aK)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0))
D= *_i32(a,uint32(aO)+uint32(_consts[145]))
aP= *_i32(a,uint32(D))
aQ= *_i32(a,uint32(aP)+8)
m.T0[aQ].(func(*base.Module,int32,int32))(m,D,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto h
goto h
}
func Fn14838(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var dL,b,bH,dM,aM,aN,V,aO,bI,aP,W,bJ,X,bK,bL,bM int32
var dN,dO,bN,bO,bP,dP,dQ,aQ,aR,aS,bQ,bR,bS,bT,bU,dR int32
var dS,bV,aT,dT,dU,x,y,bW,aU,aV,bX,aW,bY,bZ,b0,b1 int32
var b2,aX,b3,z,b4,b5,aY,b6,aZ,a0,a1,a2,c,a3,b7,d int32
var b8,b9,ca,a4,cb,a5,a6,A,Y,Z,a7,aa,ab,dV,cc,a8 int32
var cd,B,ac,dW,ce,cf,C,ad,a9,cg,ch,ci,cj,ck,ba,ae int32
var n,af,cl,ag,dX,dY,dZ,g,h,cm,ah,bb,d0,bc,D,ai int32
var aj,cn,ak,d1,co,cp,E,F,cq,d2,cr,cs,G,H,bd,al int32
var be,am,ct,d3,cu,cv,an,I,bf,cw,J,cx,cy,o,p,cz int32
var K,q,ao,ap,aq,ar,d4,L,d5,N,d6,O,d7,bg,cA,cB int32
var cC,as,bh,bi,cD,cE,bj,cF,P,bk,cG,at,d8,cH,bl,cI int32
var cJ,cK,cL,d9,ea,au,bm,cM,cN,cO,eb,bn,cP,av,cQ,bo int32
var ec,ed,cR,ee,aw,ax,cS,cT,r,ef,cU,Q,cV,bp,ay,cW int32
var e,R,az,cX,s,i,t,u,bq,br,eg,cY,f,bs,cZ,aA int32
var c0,c1,c2,c3,aB,bt,S,bu,c4,bv,c5,c6,c7,c8,c9,da int32
var T,bw,aC,bx,aD,v,by,db,j,dc,dd,de,df,bz,bA,dg int32
var dh,di,dj,bB,dk,dl,bC,dm,aE,aF,aG,dn,do,aH,aI,aJ int32
var w,eh,dp,k,bD,dq,bE,dr,ds,bF,dt,du,bG,dv,dw,dx int32
var dy,ei,dz,dA,dB,dC,dD,U int32
var ej,l,dE,aK,ek,dF,dG,el,aL,dH,em,dI,dJ,dK int64
_,_,_,_,_,_,_=dW,d4,d5,d6,d7,d8,ef
dL=m.G0
b=dL-624
m.G0=b
if l3==l4{goto y
}
if uint32(l10)<=3{goto z
}
aM= -1
if l9!=0{goto A
}
aT=aM
B:dT= *_i32(a,uint32(l0))
if dT==0{z=aM
goto d
}
dU=int32(*_u16(a,uint32(l6)+2))
if uint32(dU)<uint32(l2){z=aM
goto d
}
x=1
y=int32(*_u16(a,uint32(l6)))
if y!=0{goto C
}
bW=x
D:aU=l1
aV=bW<<2+l6+8
bX=l2+x
aW=0
E:bY= *_i32(a,uint32(aU))
if bY!=0{goto F
}
aX=aW
G:b3=bX-1
if b3!=0{aU=aU+4
aV=aV+8
bX=b3
aW=aX
goto E
}
z=int32(uint32(aX)>>8)
d:b4=32-base.I32_clz(l4)
b5=33-base.I32_clz(l2)
if uint32(b4)<uint32(b5){goto H
}
aY=b5
I:b6=29-base.I32_clz(l4-1)
if l5!=0{goto J
}
aZ=11
K:if uint32(b6)<uint32(aZ){goto L
}
a0=aZ
M:if uint32(a0)<uint32(aY){goto N
}
a1=a0
O:if uint32(a1)<=5{goto P
}
a2=a1
Q:if 12<=uint32(a2){goto R
}
c=a2
S:a3=0
b7= -1
if c!=0{goto T
}
d=11
U:if uint32(d)<5{aw=b7
goto e
}
if 12<uint32(d){goto V
}
b8=32-base.I32_clz(l4)
b9=33-base.I32_clz(l2)
if uint32(b8)<uint32(b9){goto W
}
ca=b9
X:if uint32(d)<uint32(ca){aw=b7
goto e
}
if 2047<uint32(l4){goto Y
}
a4=1
Z:cb=int32(uint32(l4)>>(uint(d)%32))
ej=base.I64_div_u_s(int64(4611686018427387904),base.I64_extend_i32_u(l4))
l=base.I64_extend_i32_u(62-d)
a5=int32(1)<<(uint(d)%32)
a6=l1
A=b
Y=a5
Z=a3
a7=a3
aa=a3
aa:ab= *_i32(a,uint32(a6))
if ab==l4{aw=0
goto e
}
if ab==0{goto ab
}
if uint32(ab)<=uint32(cb){goto ac
}
dE=ej*base.I64_extend_i32_u(ab)
aK=int64(uint64(dE)>>(uint(l)%64))
if 7<uint64(aK){goto ad
}
cc=base.I32_wrap_i64(aK)
ek=int64(*_u32(a,uint32(cc<<2)+uint32(_consts[146])))
a8=base.B2i32(uint64(ek<<(uint(l-20)%64))<uint64(dE-aK<<(uint(l)%64)))+cc
ae: *_u16(a,uint32(A))=uint16(a8)
cd=65535
B=a8&cd
ac=aa&cd
dW=base.B2i32(uint32(ac)<uint32(B))
if uint32(ac)<uint32(B){goto af
}
ce=ac
ag:if uint32(ac)<uint32(B){goto ah
}
cf=Z
ai:C=Y-B
ad=cf
a9=ce
j:cg=a7+1
if uint32(cg)<=uint32(l2){a6=a6+4
A=A+2
Y=C
Z=ad
a7=cg
aa=a9
goto aa
}
ch=1
ci=b+ad<<(uint(ch)%32)
cj=int32(*_i16(a,uint32(ci)))
if cj>>(uint(ch)%32)<=0-C{goto aj
}
ee=cj+C
*_u16(a,uint32(ci))=uint16(ee)
b:aw=d
e:ax=aw
k:if uint32(ax)<=4294967176{goto ak
}
dq=ax
al:bE=1
dr=l2+bE
if uint32(dr)<=uint32(bE){goto am
}
ds=dr
an:bF=l1
dt=0
du=ds
ao:bG= *_i32(a,uint32(bF))
dv=bG<<8
dw=base.I32_div_u_s(dv,l4)
if uint32(dv)<uint32(l4){goto ap
}
dx=dw
aq:if bG!=0{goto ar
}
dy=dw
as:ei= *_i32(a,uint32(dy<<2)+uint32(_consts[147]))
dz=bG*ei+dt
dA=du-1
if dA!=0{bF=bF+4
dt=dz
du=dA
goto ao
}
dB=3
dC=dq<<(uint(dB)%32)+int32(uint32(dz)>>8)
if base.B2i32(uint32(aT)<=uint32(dC))&base.B2i32(uint32(aT)<=uint32(z))!=0{goto f
}
if uint32(z)<=uint32(dC){U=dB
goto c
}
l: *_i32(a,uint32(l0))=1
U=2
c:m.G0=b+624
return U
y:bH=0
*_i32(a,uint32(l0))=bH
U=base.B2i32(l9==bH)|base.B2i32(2<uint32(l3))
goto c
f:dD=0
*_i32(a,uint32(l0))=dD
U=dD
goto c
z:if l9==0{goto l
}
if uint32(l4)<=999{goto at
}
au:if uint32(l4)<uint32(int32(uint32((10-l10)<<(uint(l8)%32))>>3)){goto f
}
if uint32(int32(uint32(l4)>>(uint(l8-1)%32)))<=uint32(l3){goto l
}
goto f
at:dM= *_i32(a,uint32(l0))
if dM==2{U=3
goto c
}
goto au
A:aN=8-l8
V=0
aO=l2+1
if 2<=uint32(aO){goto av
}
aS=V
bQ=V
aw:bR=1
bS=int32(*_u16(a,uint32(l7+aS<<(uint(bR)%32))))
if bS==65535{goto ax
}
bT=bS
ay:bU=2
dR= *_i32(a,uint32(base.I32_extend16_s(bT)<<(uint(aN)%32)<<(uint(bU)%32))+uint32(_consts[147]))
dS= *_i32(a,uint32(l1+aS<<(uint(bU)%32)))
bV=dR*dS+bQ
az:aT=int32(uint32(bV)>>8)
goto B
av:bI=1
if uint32(aO)<=uint32(bI){goto aA
}
aP=aO
aB:W=l1
bJ=V
X=l7
bK=V
aC:bL=int32(*_u16(a,uint32(X+2)))
if bL==65535{goto aD
}
bM=bL
aE:dN= *_i32(a,uint32(base.I32_extend16_s(bM)<<(uint(aN)%32)<<2)+uint32(_consts[147]))
dO= *_i32(a,uint32(W+4))
bN=int32(*_u16(a,uint32(X)))
if bN==65535{goto aF
}
bO=bN
aG:bP=2
dP= *_i32(a,uint32(base.I32_extend16_s(bO)<<(uint(aN)%32)<<(uint(bP)%32))+uint32(_consts[147]))
dQ= *_i32(a,uint32(W))
aQ=dN*dO+(dP*dQ+bK)
aR=bJ+bP
if aP&-2!=aR{W=W+8
bJ=aR
X=X+4
bK=aQ
goto aC
}
if aP&1==0{bV=aQ
goto az
}
aS=aR
bQ=aQ
goto aw
aA:aP=bI
goto aB
aD:bM=1
goto aE
aF:bO=1
goto aG
ax:bT=bR
goto ay
C:bW=x<<(uint(y-x)%32)
goto D
F:bZ= *_i32(a,uint32(aV))
b0=int32(uint32(bZ)>>16)+1
b1=8
b2=b0<<(uint(b1)%32)-int32(uint32(b0<<24-int32(int64(x<<(uint(y)%32))+int64(bZ))<<(uint(b1)%32))>>(uint(y)%32))
if!(uint32(y<<8+256)<=uint32(b2)){aX=bY*b2+aW
goto G
}
z= -1
goto d
H:aY=b4
goto I
J:aZ=l5
goto K
L:a0=b6
goto M
N:a1=aY
goto O
P:a2=5
goto Q
R:c=12
goto S
T:d=c
goto U
V:ax= -44
goto k
W:ca=b8
goto X
Y:a4= -1
goto Z
ab:dV=0
*_u16(a,uint32(A))=uint16(dV)
C=Y
ad=Z
a9=aa
goto j
ac: *_u16(a,uint32(A))=uint16(a4)
C=Y-1
ad=Z
a9=aa
goto j
ad:a8=base.I32_wrap_i64(aK)
goto ae
af:ce=B
goto ag
ah:cf=a7
goto ai
aj:ck=int32(uint32(l4*3)>>(uint(d+1)%32))
ba=l1
ae=l4
n=b
af=0
cl= -1
aH:ag= *_i32(a,uint32(ba))
if ag==0{goto aI
}
if uint32(ag)<=uint32(cb){goto aJ
}
if uint32(ag)<=uint32(ck){goto aK
}
dZ=65534
*_u16(a,uint32(n))=uint16(dZ)
g=ae
h=af
m:cm=cl+1
if l2!=cm{ba=ba+4
ae=g
n=n+2
af=h
cl=cm
goto aH
}
ah=a5-h
if ah==0{goto b
}
bb=l2+1
d0=base.I32_div_u_s(g,ah)
if uint32(ck)<uint32(d0){goto aL
}
bf=g
cw=h
J=ah
aM:if cw==bb{goto aN
}
if bf==0{goto aO
}
dF= -1
dG=dF<<(uint(l-1)%64)^dF
el=base.I64_div_u_s(dG+base.I64_extend_i32_u(J)<<(uint(l)%64),base.I64_extend_i32_u(bf))
av=b
cQ=0
bo=l1
aL=dG
aP:ec=int32(*_u16(a,uint32(av)))
if ec==65534{goto aQ
}
dK=aL
aR:cR=cQ+1
if uint32(cR)<=uint32(l2){av=av+2
cQ=cR
bo=bo+4
aL=dK
goto aP
}
goto b
aI:dX=0
*_u16(a,uint32(n))=uint16(dX)
g=ae
h=af
goto m
n:g=ae-ag
h=af+1
goto m
aJ: *_u16(a,uint32(n))=uint16(a4)
goto n
aK:dY=1
*_u16(a,uint32(n))=uint16(dY)
goto n
aL:bc=base.I32_div_u_s(g*3,ah<<1)
if l2==0{goto aS
}
D=b
ai=g
aj=l1
cn=0
ak=h
aT:d1=int32(*_u16(a,uint32(D)))
if d1!=65534{E=ai
F=ak
goto o
}
co= *_i32(a,uint32(aj))
if uint32(bc)<uint32(co){E=ai
F=ak
goto o
}
cp=1
*_u16(a,uint32(D))=uint16(cp)
E=ai-co
F=ak+cp
o:cq=D+2
d2=int32(*_u16(a,uint32(cq)))
if d2!=65534{G=E
H=F
goto p
}
cr= *_i32(a,uint32(aj+4))
if uint32(bc)<uint32(cr){G=E
H=F
goto p
}
cs=1
*_u16(a,uint32(cq))=uint16(cs)
G=E-cr
H=F+cs
p:bd=cn+2
if(l2+1)&-2!=bd{D=D+4
ai=G
aj=aj+8
cn=bd
ak=H
goto aT
}
if l2&1!=0{an=G
I=H
goto g
}
al=G
be=bd
am=H
aU:ct=b+be<<1
d3=int32(*_u16(a,uint32(ct)))
if d3!=65534{an=al
I=am
goto g
}
cu= *_i32(a,uint32(l1+be<<2))
if uint32(bc)<uint32(cu){an=al
I=am
goto g
}
cv=1
*_u16(a,uint32(ct))=uint16(cv)
an=al-cu
I=am+cv
g:bf=an
cw=I
J=a5-I
goto aM
aS:al=g
be=0
am=h
goto aU
aN:cx=3
cy=bb&cx
o=0
if uint32(cx)<=uint32(l2){goto aV
}
bi=o
cD=o
cE=o
aW:bj=bi
cF=cD
P=cE
bk=l1+bi<<2
cG=cy
aX:at= *_i32(a,uint32(bk))
d8=base.B2i32(uint32(P)<uint32(at))
if uint32(P)<uint32(at){goto aY
}
cH=P
aZ:if uint32(P)<uint32(at){goto a0
}
bl=cF
a1:cI=1
cJ=cG-cI
if cJ!=0{bj=bj+cI
cF=bl
P=cH
bk=bk+4
cG=cJ
goto aX
}
cK=bl
a2:cL=b+cK<<1
d9=int32(*_u16(a,uint32(cL)))
ea=d9+J
*_u16(a,uint32(cL))=uint16(ea)
goto b
aV:p=o
cz=o
K=o
q=l1
a3:ao= *_i32(a,uint32(q+12))
ap= *_i32(a,uint32(q+8))
aq= *_i32(a,uint32(q+4))
ar= *_i32(a,uint32(q))
d4=base.B2i32(uint32(K)<uint32(ar))
if uint32(K)<uint32(ar){goto a4
}
L=K
a5:d5=base.B2i32(uint32(L)<uint32(aq))
if uint32(L)<uint32(aq){goto a6
}
N=L
a7:d6=base.B2i32(uint32(N)<uint32(ap))
if uint32(N)<uint32(ap){goto a8
}
O=N
a9:d7=base.B2i32(uint32(O)<uint32(ao))
if uint32(O)<uint32(ao){goto ba
}
bg=O
bb:if uint32(K)<uint32(ar){goto bc
}
cA=cz
bd:if uint32(L)<uint32(aq){goto be
}
cB=cA
bf:if uint32(N)<uint32(ap){goto bg
}
cC=cB
bh:if uint32(O)<uint32(ao){goto bi
}
as=cC
bj:bh=p+4
if bh!=bb&-4{p=bh
cz=as
K=bg
q=q+16
goto a3
}
if cy==0{cK=as
goto a2
}
bi=bh
cD=as
cE=bg
goto aW
a4:L=ar
goto a5
a6:N=aq
goto a7
a8:O=ap
goto a9
ba:bg=ao
goto bb
bc:cA=p
goto bd
be:cB=p+1
goto bf
bg:cC=p+2
goto bh
bi:as=p+3
goto bj
aY:cH=at
goto aZ
a0:bl=bj
goto a1
aO:if J==0{goto b
}
au=0
bm=J
bk:cM=b+au<<1
cN=int32(*_i16(a,uint32(cM)))
if 0<cN{goto bl
}
bn=bm
bm:if au!=l2{goto bn
}
cP=0
bo:if bn!=0{au=cP
bm=bn
goto bk
}
goto b
bl:cO=1
eb=cN+cO
*_u16(a,uint32(cM))=uint16(eb)
bn=bm-cO
goto bm
bn:cP=au+1
goto bo
aQ:dH=int64(uint64(aL)>>(uint(l)%64))
em=int64(*_u32(a,uint32(bo)))
dI=el*em+aL
dJ=int64(uint64(dI)>>(uint(l)%64))
if dH!=dJ{ed=base.I32_wrap_i64(dJ)-base.I32_wrap_i64(dH)
*_u16(a,uint32(av))=uint16(ed)
dK=dI
goto aR
}
ax= -1
goto k
ak:cS=b+112
if 12<uint32(c){goto bp
}
if uint32(c)<5{goto bq
}
cT=3
if l2!=0{goto br
}
r=512
bs:ef=base.B2i32(uint32(r)<=512)
cU=0
Q=l2+1
if Q==cU{k= -1
goto a
}
cV=b+624
bp=cV-2
ay=1
cW=ay<<(uint(c)%32)
e=cU
R=int32(int64(cW)|int64(ay))
az=c+ay
cX=ay
s=c-5
i=4
t=cS
u=cW
bt:if cX&1!=0{goto bu
}
if uint32(Q)<=uint32(e){f=e
goto q
}
bq=b+e<<1
br=e
bv:eg=int32(*_u16(a,uint32(bq)))
if eg!=0{f=br
goto q
}
cY=br+1
if Q!=cY{bq=bq+2
br=cY
goto bv
}
aH=R
aI=s
aJ=i
w=t
h:eh=base.I32_div_s(aJ+7,int32(8))
if aH!=1{k= -1
goto a
}
if uint32(r)<=512{goto r
}
if uint32(w)<=uint32(cV-2){goto r
}
k= -70
a:bD=k
s:dq=bD
goto al
bp:bD= -44
goto s
bq:bD= -1
goto s
br:r=int32(uint32(c*(l2+1)+6)>>(uint(cT)%32))+cT
goto bs
t:k=dp
goto a
i:by=int32(*_i16(a,uint32(b+aC<<1)))
db=by>>31
j=R+(db-(db^by))
if j<=0{dp= -1
goto t
}
dc=1
dd=R^ -1+u<<(uint(dc)%32)
de=by+dc
if u<=de{goto bw
}
df=0
bx:bz=df+de
bA=az+aD-base.B2i32(bz<dd)
if j<u{goto by
}
dk=az
dl=u
bz:bC=int32(int64(bx)+int64(bz<<(uint(aD)%32)))
if bA<17{goto bA
}
if uint32(r)<=512{goto u
}
if uint32(v)<=uint32(bp){goto u
}
k= -70
goto a
bu:aC=e
bx=s
aD=i
v=t
goto i
q:if f==Q{goto bB
}
if uint32(f)<uint32(e+24){goto bC
}
bs=e
cZ=s
aA=t
bD:if uint32(r)<=512{goto v
}
if uint32(aA)<=uint32(bp){goto v
}
k= -70
goto a
bB:aH=R
aI=s
aJ=i
w=t
goto h
w:if uint32(aB+3)<=uint32(f){goto bE
}
c9=aB
da=bt
T=i
bF:bw=int32(int64((f-c9)<<(uint(T)%32))+int64(da))
if T<15{goto bG
}
if uint32(r)<=512{goto x
}
if uint32(S)<=uint32(bp){goto x
}
k= -70
goto a
bC:aB=e
bt=s
S=t
goto w
bH:aB=c3
bt=c2
S=c1
goto w
v:c0=int32(int64(cZ)+int64(int32(65535)<<(uint(i)%32)))
*_u16(a,uint32(aA))=uint16(c0)
c1=aA+2
c2=int32(uint32(c0)>>16)
c3=bs+24
if uint32(bs+48)<=uint32(f){bs=c3
cZ=c2
aA=c1
goto bD
}
goto bH
bE:bu=aB
c4=bt
bv=i
bI:c5=3
c6=int32(int64(c5<<(uint(bv)%32))+int64(c4))
c7=bu+c5
c8=bv+2
if uint32(bu+6)<=uint32(f){bu=c7
c4=c6
bv=c8
goto bI
}
c9=c7
da=c6
T=c8
goto bF
bG:aC=f
bx=bw
aD=T+2
v=S
goto i
x: *_u16(a,uint32(S))=uint16(bw)
aC=f
bx=int32(uint32(bw)>>16)
aD=T-14
v=S+2
goto i
bw:df=dd
goto bx
by:dg=az
dh=u
bJ:di=1
dj=dg-di
bB=dh>>(uint(di)%32)
if j<bB{dg=dj
dh=bB
goto bJ
}
dk=dj
dl=bB
goto bz
bA:aE=bC
aF=v
aG=bA
bK:dn=aC+1
if uint32(Q)<=uint32(dn){aH=j
aI=aE
aJ=aG
w=aF
goto h
}
do=1
if j!=do{e=dn
R=j
az=dk
cX=base.B2i32(bz!=do)
s=aE
i=aG
t=aF
u=dl
goto bt
}
aH=j
aI=aE
aJ=aG
w=aF
goto h
u: *_u16(a,uint32(v))=uint16(bC)
dm=16
aE=int32(uint32(bC)>>(uint(dm)%32))
aF=v+2
aG=bA-dm
goto bK
r: *_u16(a,uint32(w))=uint16(aI)
dp=w+eh-cS
goto t
am:ds=bE
goto an
ap:dx=1
goto aq
ar:dy=dx
goto as
}
func Fn15110(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ag,ah,ai,f,o,G,e,H,g,aj,ak,al,am,an,ao,h int32
var i,j,I,ap,k,aq,J,ar,as,at,au,p,q,r,s,av int32
var aw,K,ax,L,N,O,t,u,P,ay,Q,az,aA,v,w,x int32
var y,R,aB,S,l,T,z,aC,U,A,aD,n,V,B,aE,c int32
var aF,W,aG,aH,aI,aJ,C,X,aK,Y,aL,Z,aa,ab,D,ac int32
var aM,aN,ad,ae,d,af,aO,aP,aQ,aR,E,F,b int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto l
}
ai=m.G0
f=ai-16
m.G0=f
if l7!=0{goto m
}
n:o=115
if l0==0{b=o
goto a
}
if l2==0{b=o
goto a
}
if l1!=0{goto o
}
G=44
p:e= *_i32(a,uint32(l0+G))
if e==0{goto q
}
H= *_i32(a,uint32(l0)+80)
switch l3-1{case 0,1,2:goto r
case 3,4:goto s
default:b=o
}
a:m.G0=f+16
return b
l:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(l7))=0
goto n
o:G=48
goto p
q:b=522
goto a
d:V=2
B= *_i32(a,uint32(e)+32)
aE= *(*int32)(unsafe.Add(a,_consts[148]))
c=m.T0[aE].(func(*base.Module,int32)int32)(m,80)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if c!=0{goto t
}
ae=0
u:d=ae
v:if d==0{b=V
goto a
}
af=Fn15167(m,n,l2,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if af<0{goto w
}
if af==0{goto x
}
*_i32(a,uint32(d)+20)=e
aR= *_i32(a,uint32(e)+32)
*_i32(a,uint32(d)+32)=aR
E= *_i32(a,uint32(e)+16)
if E==0{goto y
}
*_i32(a,uint32(d)+28)=E
*_i32(a,uint32(E)+24)=d
z: *_i32(a,uint32(e)+16)=d
F=0
if l7==F{b=F
goto a
}
*_i32(a,uint32(l7))=d
b=F
goto a
s:U= *_i32(a,uint32(e)+60)
if U!=0{n=U
goto d
}
A=Fn15164(m,0,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(e)+60)=A
if A!=0{n=A
goto d
}
b=2
goto a
r:g=0
if l2==g{h=g
goto c
}
aj=int32(*_u8(a,uint32(l2)))
switch aj-97{case 0:goto A
default:h=g
case 6:goto B
case 11:goto C
case 16:goto D
}
c:i=h
e:if i==0{goto g
}
j=117
if l3!=1{b=j
goto a
}
if l6==0{b=j
goto a
}
I=int32(*_u8(a,uint32(l6)))
ap= *_i32(a,uint32(i)+40)
k=int32(*_u8(a,uint32(ap)))
if I!=k{goto h
}
aq=int32(*_u8(a,uint32(l6)+1))
if aq!=0{goto h
}
J=k-34
if 28<uint32(J){goto h
}
if int32(1)<<(uint(J)%32)&268435489!=0{goto g
}
h:if I!=38{b=j
goto a
}
ar=int32(*_u8(a,uint32(l6)+1))
if ar!=35{b=j
goto a
}
as=int32(*_u8(a,uint32(l6)+2))
if as==120{goto E
}
*_i32(a,uint32(f)+8)=3878960
u=10
P=base.I32_div_u_s(k&255,u)
ay=base.I32_rem_u_s(P,u)
Q=48
az=ay|Q
*_u8(a,uint32(f)+8)=uint8(az)
aA=k-P*u|Q
*_u8(a,uint32(f)+9)=uint8(aA)
v=l6+2
w=f+8
if v==w{goto F
}
if v==0{goto G
}
if w==0{goto H
}
x=v
y=w
I:R=int32(*_u8(a,uint32(x)))
aB=int32(*_u8(a,uint32(y)))
if R!=aB{goto J
}
S=1
if R!=0{x=x+S
y=y+S
goto I
}
l=1
f:if l==0{b=j
goto a
}
g:T= *_i32(a,uint32(e)+48)
if T!=0{n=T
goto d
}
z=Fn15164(m,0,H)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(e)+48)=z
if z!=0{n=z
goto d
}
b=2
goto a
D:ao=Fn15581(m,l2,8475647)
a=m.M
if ao==0{h=g
goto c
}
h=27898944
goto c
A:am=Fn15581(m,l2,8691746)
a=m.M
if am!=0{goto K
}
an=Fn15581(m,l2,8560205)
a=m.M
if an==0{h=g
goto c
}
i=27898864
goto e
B:al=Fn15581(m,l2,8504964)
a=m.M
if al==0{h=g
goto c
}
i=27898704
goto e
C:ak=Fn15581(m,l2,8498095)
a=m.M
if ak==0{h=g
goto c
}
i=27898624
goto e
K:i=27898784
goto e
E: *_i32(a,uint32(f)+12)=3878960
at=int32(*_u8(a,uint32(k&15)+uint32(_consts[149])))
*_u8(a,uint32(f)+13)=uint8(at)
au=int32(*_u8(a,uint32(int32(uint32(k)>>4))+uint32(_consts[149])))
*_u8(a,uint32(f)+12)=uint8(au)
p=l6+3
q=f+12
if p!=q{goto L
}
M:O=0
N:t=O
j:if t==0{goto g
}
b=j
goto a
L:if p==0{goto O
}
if q==0{goto P
}
r=p
s=q
Q:av=int32(*_u8(a,uint32(r)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[150])))
K=int32(*_u8(a,uint32(s)))
ax=int32(*_u8(a,uint32(K)+uint32(_consts[150])))
L=aw-ax
if L!=0{O=L
goto N
}
N=1
if K!=0{r=r+N
s=s+N
goto Q
}
goto M
O:t= -1
goto j
P:t=1
goto j
F:l=1
goto f
G:l=0
goto f
H:l=0
goto f
J:l=0
goto f
b:return 0
t:base.MemoryFill(m,c,int32(0),int32(80))
*_i32(a,uint32(c)+48)=l3
*_i32(a,uint32(c)+4)=17
*_i32(a,uint32(c)+32)=B
if B!=0{goto R
}
S:aG=Fn15578(m,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
C=aG
T: *_i32(a,uint32(c)+8)=C
if C==0{goto i
}
if l4!=0{goto U
}
V:if l5!=0{goto W
}
X:if l6==0{goto Y
}
if l6==0{goto Z
}
Z=Fn37997(m,l6)
a=m.M
aa=0
if aa<Z{goto aa
}
ab=aa
ab:D=ab
ac: *_i32(a,uint32(c)+44)=D
ac=Fn15577(m,l6,D)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i32(a,uint32(c)+40)=ac
if ac!=0{goto k
}
i:Fn15109(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
d=0
goto v
ad:aI=Fn15102(m,W,l2,-1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
C=aI
goto T
R:W= *_i32(a,uint32(B)+80)
if W!=0{goto ad
}
goto S
k:ad=0
*_i32(a,uint32(c)+36)=ad
*_i32(a,uint32(c)+64)=ad
ae=c
goto u
Y: *_i64(a,uint32(c)+40)=0
goto k
U:X=Fn15578(m,l4)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(c)+52)=X
if X==0{goto i
}
goto V
W:Y=Fn15578(m,l5)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(c)+56)=Y
if Y==0{goto i
}
goto X
Z:D=0
goto ac
aa:ab=Z
goto ab
w:Fn15109(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
b=V
goto a
x:Fn15109(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
b=107
goto a
y: *_i32(a,uint32(e)+12)=d
goto z
}
func Fn15190(m*base.Module,l0 int32)int32{a:=m.M
var B,N,O,P,Q,r,C,s,f,l,t,g,n,u,D,v int32
var E,b,c,F,G,R,w,H,h,o,I,i,x,S,y,J int32
var p,z,d,T,U,V,q,j,A,K,L,k,e int32
if l0==0{goto a
}
B=int32(*_u8(a,uint32(l0)))
switch B-73{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto c
case 15:goto i
default:}
switch B-105{case 0:goto j
default:case 15:goto k
}
c:s=0
l:f=s+1
l=int32(*_u8(a,uint32(l0+s)))
if uint32((l&223-65)&255)<26{s=f
goto l
}
t=f-1
if 4<=t{goto m
}
if t<2{goto a
}
g=1
if l==0{e=g
goto b
}
if l!=45{goto a
}
n=l0+f
u=int32(*_u8(a,uint32(n)))
if uint32((u-48)&255)<10{goto n
}
if uint32((u&223-65)&255)<=25{goto o
}
b=n
c=u
p:F=b-l0
G=F-f
switch G-2{case 0:q=b
j=c
goto e
default:case 2:i=b
x=c
goto q
}
if uint32(G-5)<4{k=c
goto f
}
if F-3!=f{goto a
}
if c==0{e=g
goto b
}
if c!=45{goto a
}
R=int32(*_u8(a,uint32(b)+1))
if uint32((R-48)&255)<10{goto r
}
w=0
s:H=1
h=w+H
o=int32(*_u8(a,uint32(w+b+H)))
if uint32((o&223-65)&255)<26{w=h
goto s
}
I=b+h
if h==3{q=I
j=o
goto e
}
if uint32(h-6)<4{k=o
goto f
}
if h!=5{goto a
}
i=I
x=o
q:if x==0{e=g
goto b
}
if x!=45{goto a
}
S=int32(*_u8(a,uint32(i)+1))
if uint32((S-48)&255)<10{goto t
}
y=0
u:J=1
p=y+J
z=int32(*_u8(a,uint32(y+i+J)))
if uint32((z&223-65)&255)<26{y=p
goto u
}
if uint32(p-6)<4{k=z
goto f
}
if p!=3{goto a
}
q=i+p
j=z
e:if j==0{e=g
goto b
}
if j!=45{goto a
}
A=g
v:K=A+1
L=int32(*_u8(a,uint32(q+A)))
if uint32((L&223-65)&255)<26{A=K
goto v
}
if uint32(K-11)<4294967292{e=0
goto b
}
k=L
f:return base.B2i32(k==0)|base.B2i32(k==45)
b:return e
a:e=0
goto b
d:r=l0+2
w:C=int32(*_u8(a,uint32(r)))
if uint32((C&223-65)&255)<26{r=r+1
goto w
}
return base.B2i32(C==0)
j:Q=int32(*_u8(a,uint32(l0)+1))
if Q!=45{goto c
}
goto d
i:P=int32(*_u8(a,uint32(l0)+1))
if P==45{goto d
}
goto c
k:O=int32(*_u8(a,uint32(l0)+1))
if O!=45{goto c
}
goto d
h:N=int32(*_u8(a,uint32(l0)+1))
if N!=45{goto c
}
goto d
m:return base.B2i32(l==0)&base.B2i32(uint32(t)<9)
g:T=int32(*_u8(a,uint32(d)+1))
if 9<uint32((T-48)&255){goto a
}
U=int32(*_u8(a,uint32(d)+2))
if 9<uint32((U-48)&255){goto a
}
V=int32(*_u8(a,uint32(d)+3))
q=d+3
j=V
goto e
n:d=n
goto g
o:D=n
x:v=D+1
E=int32(*_u8(a,uint32(v)))
if uint32((E&223-65)&255)<26{D=v
goto x
}
b=v
c=E
goto p
r:d=b+1
goto g
t:d=i+1
goto g
}
func Fn15603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var E,c,p,i,F,G,q,H,I,b,J,j,K,L,g,N int32
var h,O,d,r,P,s,Q,R,S,t,T,u,U,V,W,X int32
var Y,Z,aa,v,ab,w,ac,ad,ae,x,af,ag,y,ah,ai,e int32
var z,aj,A,ak,al,am,B,an,C,ao,ap,aq,ar,as,at,au int32
var k,av,f int32
var D,l,n,o int64
E=m.G0
c=E-80
m.G0=c
if l6!=0{goto d
}
p=0
e:if p==0{goto f
}
if uint32(l3)<=2{goto g
}
k=0
*_i32(a,uint32(c)+64)=k
Fn15604(m,k,k,115,k,9726295,c- -64)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f= -1
b:m.G0=c+80
return f
d:p=l0
goto e
f:i=0
*_i32(a,uint32(c))=i
Fn15604(m,i,i,115,i,9726295,c)
a=m.M
F=m.ExcPending
if F==0{f= -1
goto b
}
a:return 0
g:G= *_i32(a,uint32(l6)+12)
if G!=0{goto h
}
I= *(*int32)(unsafe.Add(a,_consts[148]))
b=m.T0[I].(func(*base.Module,int32)int32)(m,44)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{goto i
}
*_i32(a,uint32(b))=l0
D=0
*_i64(a,uint32(b)+36)=D
*_i64(a,uint32(b)+28)=D
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+16)=l6
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i64(a,uint32(b)+20)=4294967296
L= *(*int32)(unsafe.Add(a,_consts[148]))
g=m.T0[L].(func(*base.Module,int32)int32)(m,24)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if g!=0{goto j
}
*_i32(a,uint32(b)+40)=2
h=0
*_i32(a,uint32(b)+28)=h
Fn15147(m,h,h,h,21,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d= *_i32(a,uint32(b)+28)
if d!=0{goto k
}
l:Z= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
m: *_i32(a,uint32(c)+16)=9724583
v=0
Fn15604(m,v,l0,1950,v,8635152,c+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f= -1
goto b
h: *_i32(a,uint32(c)+48)=9724856
q=0
Fn15604(m,q,l0,1951,q,8635152,c+48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f= -1
goto b
j:n=0
*_i64(a,uint32(g)+16)=n
*_i64(a,uint32(g)+8)=n
*_i64(a,uint32(g))=n
*_i32(a,uint32(b)+32)=l3
*_i32(a,uint32(b)+28)=g
if l3==1{goto n
}
o:w= *_i32(a,uint32(l0)+12)
if w==0{goto c
}
ac=Fn15605(m,b,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if 0<=ac{goto c
}
Fn15606(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f= -1
goto b
i:j=0
Fn15147(m,j,j,j,21,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto m
k:r= *_i32(a,uint32(d)+16)
if r!=0{goto p
}
q:t= *_i32(a,uint32(d)+20)
if t!=0{goto r
}
s:l=0
*_i64(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=l
*_i64(a,uint32(d))=l
X= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[X].(func(*base.Module,int32))(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto l
p:P= *_i32(a,uint32(d)+12)
s=P<<2
if s!=0{goto t
}
u:Q= *_i32(a,uint32(d)+16)
R= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[R].(func(*base.Module,int32))(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto q
t:base.MemoryFill(m,r,int32(0),s)
goto u
r:T= *_i32(a,uint32(d)+12)
u=T<<2
if u!=0{goto v
}
w:U= *_i32(a,uint32(d)+20)
V= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto s
v:base.MemoryFill(m,t,int32(0),u)
goto w
n: *_i32(a,uint32(b)+36)=l4
goto o
c:x=Fn15551(m,l6)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if x<0{goto x
}
e= *_i32(a,uint32(b+28))
if e!=0{goto y
}
z:at= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[at].(func(*base.Module,int32))(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f=x
goto b
x:ag= *_i32(a,uint32(l6)+28)
*_i32(a,uint32(c)+32)=8669919
y=0
Fn15604(m,b,y,ag,y,8635152,c+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn15606(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f= -1
goto b
y:z= *_i32(a,uint32(e)+16)
if z!=0{goto A
}
B:B= *_i32(a,uint32(e)+20)
if B!=0{goto C
}
D:o=0
*_i64(a,uint32(e)+16)=o
*_i64(a,uint32(e)+8)=o
*_i64(a,uint32(e))=o
ar= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[ar].(func(*base.Module,int32))(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto z
A:aj= *_i32(a,uint32(e)+12)
A=aj<<2
if A!=0{goto E
}
F:ak= *_i32(a,uint32(e)+16)
al= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[al].(func(*base.Module,int32))(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto B
E:base.MemoryFill(m,z,int32(0),A)
goto F
C:an= *_i32(a,uint32(e)+12)
C=an<<2
if C!=0{goto G
}
H:ao= *_i32(a,uint32(e)+20)
ap= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[ap].(func(*base.Module,int32))(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto D
G:base.MemoryFill(m,B,int32(0),C)
goto H
}
func Fn16136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var dd,s,bI,de,aD,df,g,dg,f,J,P,hc,hd,bJ,bK,he int32
var hf,dh,aE,hg,di,dj,bL,hh,bM,dk,hi,hj,dl,dm,aU,aV int32
var aW,o,aX,ag,aY,aZ,hk,dn,aF,hl,do,dp,bN,hm,bO,dq int32
var hn,aG,Q,at,bP,dr,ds,a0,ho,dt,du,bQ,dv,bR,B,hp int32
var hq,bS,bT,hr,hs,t,u,ht,hu,a1,dw,a2,dx,dy,dz,C int32
var dA,dB,a3,dC,dD,dE,dF,ah,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,bU,dP,dQ,hv,hw,hx,hy,hz,hA,hB,dR,dS,bV,au,dT int32
var dU,dV,dW,dX,dY,dZ,d0,d1,bW,d2,d3,hC,hD,hE,hF,hG int32
var hH,hI,d4,d5,bX,R,S,bY,bZ,hJ,hK,hL,hM,b0,b1,hN int32
var hO,d6,b2,ai,b,a4,d7,a5,d8,k,h,K,T,hP,hQ,b3 int32
var b4,hR,hS,d9,aH,hT,ea,eb,b5,hU,b6,ec,hV,hW,ed,ee int32
var a6,a7,a8,p,a9,aj,ba,bb,hX,ef,aI,hY,eg,eh,b7,hZ int32
var b8,ei,h0,aJ,U,av,b9,ej,ek,bc,h1,el,em,ca,en,cb int32
var D,h2,h3,cc,cd,h4,h5,v,w,h6,h7,bd,eo,be,ep,eq int32
var er,E,es,et,bf,eu,ev,ew,ex,ak,ey,ez,eA,eB,eC,eD int32
var eE,eF,eG,ce,eH,eI,h8,h9,ia,ib,ic,id,ie,eJ,eK,cf int32
var aw,eL,eM,eN,eO,eP,eQ,eR,eS,eT,cg,eU,eV,ig,ih,ii int32
var ij,ik,il,im,eW,eX,ch,V,W,ci,cj,in,io,ip,iq,ck int32
var cl,ir,is,eY,cm,al,c,bg,cn,l,i,L,X,it,iu,co int32
var cp,iv,iw,eZ,aK,ix,e0,e1,cq,iy,cr,e2,iz,iA,e3,e4 int32
var bh,bi,bj,q,bk,am,bl,bm,iB,e5,aL,iC,e6,e7,cs,iD int32
var ct,e8,iE,aM,Y,ax,cu,e9,fa,bn,iF,fb,fc,cv,fd,cw int32
var F,iG,iH,cx,cy,iI,iJ,x,y,iK,iL,bo,fe,bp,ff,fg int32
var fh,G,fi,fj,bq,fk,fl,fm,fn,an,fo,fp,fq,fr,fs,ft int32
var fu,fv,fw,cz,fx,fy,iM,iN,iO,iP,iQ,iR,iS,fz,fA,cA int32
var ay,fB,fC,fD,fE,fF,fG,fH,fI,fJ,cB,fK,fL,iT,iU,iV int32
var iW,iX,iY,iZ,fM,fN,cC,Z,aa,cD,cE,i0,i1,i2,i3,cF int32
var cG,i4,i5,fO,cH,ao,d,fP,br,cI,n,j,N,ab,i6,i7 int32
var cJ,cK,i8,i9,fQ,aN,ja,fR,fS,cL,jb,cM,fT,jc,jd,fU int32
var fV,bs,bt,bu,r,bv,ap,bw,bx,je,fW,aO,jf,fX,fY,cN int32
var jg,cO,fZ,jh,aP,ac,az,cP,f0,f1,by,ji,f2,f3,cQ,f4 int32
var cR,H,jj,jk,cS,cT,jl,jm,z,A,jn,jo,bz,f5,bA,f6 int32
var f7,f8,I,f9,ga,bB,gb,gc,gd,ge,aq,gf,gg,gh,gi,gj int32
var gk,gl,gm,gn,cU,gp,gq,jp,jq,jr,js,jt,ju,jv,gr,gs int32
var cV,aA,gt,gu,gv,gw,gx,gy,gz,gA,gB,cW,gC,gD,jw,jx int32
var jy,jz,jA,jB,jC,gE,gF,cX,ad,ae,cY,cZ,jD,jE,jF,jG int32
var c0,c1,jH,jI,gG,c2,ar,e,gH,as,c3,bC,bD,c4,gI,jJ int32
var jK,gJ,gK,gL,aQ,O,aR,aB,gM,bE,c5,c6,aS,gN,gO,aT int32
var gP,gQ,jL,gR,gS,c7,af,c8,jM,gT,gU,gV,gW,c9,gX,gY int32
var bF,aC,bG,bH,jN,da,gZ,g0,jO,db,g1,jP,g2,jQ,jR,jS int32
var g3,g4,g5,jT,jU,g6,g7,jV,jW,jX,g8,dc,g9,ha,hb int32
dd=1
s= *_i32(a,uint32(l6))
bI=l1-s
if bI==dd{O=dd
goto u
}
de=l1-2
if uint32(de)<=uint32(s){goto ao
}
a4=l1-1
d7=2
a5=s+d7
d8=l0+s<<(uint(d7)%32)
k= *_i32(a,uint32(d8))
h= *_i32(a,uint32(d8)+4)
K=0
if k==K{goto ap
}
if h==0{goto aq
}
if k==h{goto ar
}
T=1
hP= *_i32(a,uint32(k)+4)
switch hP-T{case 0:goto as
case 1:goto at
case 2,3,6,7:goto au
default:p=k
a9=K
aj=K
ba=T
case 17:al=T
goto e
}
E:bb= *_i32(a,uint32(h)+4)
if 18<uint32(bb){aJ=K
goto q
}
if int32(1)<<(uint(bb)%32)&408==0{goto av
}
ef= *_i32(a,uint32(h)+28)
if ef!=0{goto aw
}
eh=h
ax:b7= *_i32(a,uint32(eh)+20)
if b7==0{aJ=h
goto q
}
hZ= *_i32(a,uint32(b7)+4)
if hZ!=1{aJ=h
goto q
}
b8=b7
ei=2
ay:h0= *_i32(a,uint32(b8)+40)
if 0<=h0{aJ=h
goto q
}
U=b8
av=ei
b9=h
R:if U==p{goto az
}
if aj<2{goto F
}
if av!=3{goto F
}
em=p
aA:ca= *_i32(a,uint32(em)+20)
if ca==0{goto F
}
if ca!=U{em=ca
goto aA
}
c=1
a:if c== -2{goto S
}
if 0<=c{goto S
}
if a5==a4{as=a5
goto T
}
bg=s<<2+l0+8
cn=s
aB:l= *_i32(a,uint32(bg-4))
i= *_i32(a,uint32(bg))
L=0
if l==L{goto aC
}
if i==0{goto aD
}
if l==i{goto aE
}
X=1
it= *_i32(a,uint32(l)+4)
switch it-X{case 0:goto aF
case 1:goto aG
case 2,3,6,7:goto aH
default:q=l
bk=L
am=L
bl=X
case 17:ao=X
goto f
}
G:bm= *_i32(a,uint32(i)+4)
if 18<uint32(bm){aM=L
goto r
}
if int32(1)<<(uint(bm)%32)&408==0{goto aI
}
e5= *_i32(a,uint32(i)+28)
if e5!=0{goto aJ
}
e7=i
aK:cs= *_i32(a,uint32(e7)+20)
if cs==0{aM=i
goto r
}
iD= *_i32(a,uint32(cs)+4)
if iD!=1{aM=i
goto r
}
ct=cs
e8=2
aL:iE= *_i32(a,uint32(ct)+40)
if 0<=iE{aM=i
goto r
}
Y=ct
ax=e8
cu=i
U:if Y==q{goto aM
}
if am<2{goto H
}
if ax!=3{goto H
}
fc=q
aN:cv= *_i32(a,uint32(fc)+20)
if cv==0{goto H
}
if cv!=Y{fc=cv
goto aN
}
d=1
b:if d== -2{goto V
}
if 0<=d{goto V
}
fP=cn+1
if l1-3!=fP{bg=bg+4
cn=fP
goto aB
}
as=a4
T:if uint32(as-1)<=uint32(s){aQ=as
goto v
}
c3=2
bC=l0+s<<(uint(c3)%32)
bD=as<<(uint(c3)%32)+l0-4
c4=as-c3
gI=s
aO:jJ= *_i32(a,uint32(bC))
jK= *_i32(a,uint32(bD))
*_i32(a,uint32(bC))=jK
*_i32(a,uint32(bD))=jJ
gJ=4
gK=1
gL=gI+gK
if uint32(gL)<uint32(c4){bC=bC+gJ
bD=bD-gJ
c4=c4-gK
gI=gL
goto aO
}
aQ=as
v:O=aQ-s
u:if uint32(l3)<uint32(bI){goto aP
}
aR=bI
aQ:if uint32(aR)<=uint32(O){goto aR
}
aB=l0+s<<2
if uint32(O)<uint32(aR){goto aS
}
aT:jO= *_i32(a,uint32(l6))
db=aR
g1=jO
aU:jP= *_i32(a,uint32(l5))
g2=3
*_i32(a,uint32(l4+jP<<(uint(g2)%32)))=g1
jQ= *_i32(a,uint32(l5))
*_i32(a,uint32(l4+jQ<<(uint(g2)%32))+4)=db
jR= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=jR+1
jS= *_i32(a,uint32(l6))
g3=jS+db
*_i32(a,uint32(l6))=g3
if l1==g3{goto aV
}
hb=1
aW:return hb
ao:aD=2
df=l0+de<<(uint(aD)%32)
g= *_i32(a,uint32(df))
dg=l0+l1<<(uint(aD)%32)-4
f= *_i32(a,uint32(dg))
J=0
if g==J{goto aX
}
if f==0{goto aY
}
if g==f{goto aZ
}
P=1
hc= *_i32(a,uint32(g)+4)
switch hc-P{case 0:goto a0
case 1:goto a1
case 2,3,6,7:goto a2
default:o=g
aX=J
ag=J
aY=P
case 17:ai=P
goto g
}
I:aZ= *_i32(a,uint32(f)+4)
if 18<uint32(aZ){aG=J
goto s
}
if int32(1)<<(uint(aZ)%32)&408==0{goto a3
}
dn= *_i32(a,uint32(f)+28)
if dn!=0{goto a4
}
dp=f
a5:bN= *_i32(a,uint32(dp)+20)
if bN==0{aG=f
goto s
}
hm= *_i32(a,uint32(bN)+4)
if hm!=1{aG=f
goto s
}
bO=bN
dq=2
a6:hn= *_i32(a,uint32(bO)+40)
if 0<=hn{aG=f
goto s
}
Q=bO
at=dq
bP=f
W:if Q==o{goto a7
}
if ag<2{goto J
}
if at!=3{goto J
}
du=o
a8:bQ= *_i32(a,uint32(du)+20)
if bQ==0{goto J
}
if bQ!=Q{du=bQ
goto a8
}
b=1
c:if b== -2{O=aD
goto u
}
if 0<=b{O=aD
goto u
}
*_i32(a,uint32(dg))=g
*_i32(a,uint32(df))=f
O=aD
goto u
aX:b= -2
goto c
aY:b= -2
goto c
aZ:b=0
goto c
g:b=ai
goto c
h:ht= *_i32(a,uint32(t)+28)
if ht==u{goto a9
}
hu= *_i32(a,uint32(t)+24)
if hu==u{goto ba
}
a1=0
dw= *_i32(a,uint32(t)+20)
if dw!=0{goto bb
}
C=a1
dA=t
bc:dB= *_i32(a,uint32(u)+20)
if dB!=0{goto bd
}
dF=u
ah=a1
be:if dF!=dA{goto bf
}
if ah<=C{bV=u
au=ah
goto X
}
dG=(ah-C)&7
if dG==0{goto bg
}
dH=ah
dI=u
dJ=dG
bh:dK=1
dL=dH-dK
dM= *_i32(a,uint32(dI)+20)
dN=dJ-dK
if dN!=0{dH=dL
dI=dM
dJ=dN
goto bh
}
dO=dL
bU=dM
bi:if 4294967288<uint32(C-ah){bV=bU
au=C
goto X
}
dP=dO
dQ=bU
bj:hv= *_i32(a,uint32(dQ)+20)
hw= *_i32(a,uint32(hv)+20)
hx= *_i32(a,uint32(hw)+20)
hy= *_i32(a,uint32(hx)+20)
hz= *_i32(a,uint32(hy)+20)
hA= *_i32(a,uint32(hz)+20)
hB= *_i32(a,uint32(hA)+20)
dR= *_i32(a,uint32(hB)+20)
dS=dP-8
if C<dS{dP=dS
dQ=dR
goto bj
}
bV=dR
au=C
X:if C<=au{bX=t
goto Y
}
dT=(C-au)&7
if dT==0{goto bk
}
dU=C
dV=t
dW=dT
bl:dX=1
dY=dU-dX
dZ= *_i32(a,uint32(dV)+20)
d0=dW-dX
if d0!=0{dU=dY
dV=dZ
dW=d0
goto bl
}
d1=dY
bW=dZ
bm:if 4294967288<uint32(au-C){bX=bW
goto Y
}
d2=d1
d3=bW
bn:hC= *_i32(a,uint32(d3)+20)
hD= *_i32(a,uint32(hC)+20)
hE= *_i32(a,uint32(hD)+20)
hF= *_i32(a,uint32(hE)+20)
hG= *_i32(a,uint32(hF)+20)
hH= *_i32(a,uint32(hG)+20)
hI= *_i32(a,uint32(hH)+20)
d4= *_i32(a,uint32(hI)+20)
d5=d2-8
if au<d5{d2=d5
d3=d4
goto bn
}
bX=d4
Y:R=bX
S=bV
bo:bY= *_i32(a,uint32(S)+20)
bZ= *_i32(a,uint32(R)+20)
if bY==bZ{goto bp
}
if bY==0{goto bq
}
if bZ!=0{R=bZ
S=bY
goto bo
}
b= -2
goto c
K:t=f
u=g
goto h
w:o=aU
aX=g
ag=aV
aY=aW
goto I
Z:aU=dl
aV=dm
aW=0
goto w
a1:hj= *_i32(a,uint32(g)+20)
dl=hj
dm=1
goto Z
a2:dh= *_i32(a,uint32(g)+28)
if dh!=0{goto br
}
dj=g
bs:bL= *_i32(a,uint32(dj)+20)
if bL==0{goto bt
}
hh= *_i32(a,uint32(bL)+4)
if hh!=1{goto bu
}
bM=bL
dk=2
bv:hi= *_i32(a,uint32(bM)+40)
if hi<0{dl=bM
dm=dk
goto Z
}
aU=g
aV=0
aW=P
goto w
a0:hd= *_i32(a,uint32(f)+4)
if hd!=1{goto bw
}
bJ= *_i32(a,uint32(g)+40)
if 0<=bJ{goto K
}
bK= *_i32(a,uint32(f)+40)
if 0<=bK{goto K
}
he= *_i32(a,uint32(g)+32)
hf= *_i32(a,uint32(f)+32)
if he!=hf{goto K
}
if bK<bJ{goto bx
}
if bK<=bJ{goto by
}
b= -1
goto c
bw:o=g
aX=J
ag=J
aY=P
goto I
bx:b=1
goto c
by:o=g
aX=J
ag=J
aY=P
goto I
br:aE=dh
bz:hg= *_i32(a,uint32(aE)+4)
if hg==1{bM=aE
dk=3
goto bv
}
di= *_i32(a,uint32(aE)+28)
if di!=0{aE=di
goto bz
}
dj=aE
goto bs
bt:aU=g
aV=J
aW=P
goto w
bu:aU=g
aV=J
aW=P
goto w
x:hp= *_i32(a,uint32(o)+4)
if hp!=1{t=B
u=o
goto h
}
hq= *_i32(a,uint32(B)+4)
if hq!=1{t=B
u=o
goto h
}
bS= *_i32(a,uint32(o)+40)
if 0<=bS{t=B
u=o
goto h
}
bT= *_i32(a,uint32(B)+40)
if 0<=bT{t=B
u=o
goto h
}
hr= *_i32(a,uint32(o)+32)
hs= *_i32(a,uint32(B)+32)
if hr!=hs{t=B
u=o
goto h
}
if bT<bS{goto bA
}
if bT<=bS{t=B
u=o
goto h
}
b= -1
goto c
s:if aY!=0{B=f
goto x
}
Q=f
at=0
bP=aG
goto W
a3:if aZ==2{hk= *_i32(a,uint32(f)+20)
Q=hk
at=1
bP=f
goto W
}
if aZ!=18{aG=J
goto s
}
b=1
goto c
a4:aF=dn
bB:hl= *_i32(a,uint32(aF)+4)
if hl==1{bO=aF
dq=3
goto a6
}
do= *_i32(a,uint32(aF)+28)
if do!=0{aF=do
goto bB
}
dp=aF
goto a5
a7:if at==ag{goto bC
}
if ag<at{goto bD
}
dt= -1
bE:b=dt
goto c
bC:dr=bP
bF:ds= -1
a0= *_i32(a,uint32(dr)+28)
if a0==0{ai=ds
goto g
}
if a0==aX{goto bG
}
ho= *_i32(a,uint32(a0)+4)
if ho!=1{dr=a0
goto bF
}
ai=ds
goto g
bG:b=1
goto c
bD:dt=1
goto bE
J:if ag!=3{B=Q
goto x
}
if at<2{B=Q
goto x
}
dv=Q
bH:bR= *_i32(a,uint32(dv)+20)
if bR==0{B=Q
goto x
}
if bR!=o{dv=bR
goto bH
}
ai= -1
goto g
bA:b=1
goto c
a9:b=1
goto c
ba:b= -1
goto c
bb:a2=dw
dx=a1
bI:if a2==u{ai=1
goto g
}
dy=dx+1
dz= *_i32(a,uint32(a2)+20)
if dz!=0{a2=dz
dx=dy
goto bI
}
C=dy
dA=a2
goto bc
bd:a3=dB
dC=a1
bJ:if t==a3{goto bK
}
dD=dC+1
dE= *_i32(a,uint32(a3)+20)
if dE!=0{a3=dE
dC=dD
goto bJ
}
dF=a3
ah=dD
goto be
bK:b= -1
goto c
bf:b= -2
goto c
bg:dO=ah
bU=u
goto bi
bk:d1=C
bW=t
goto bm
bp:hJ= *_i32(a,uint32(R)+28)
if S==hJ{ai=1
goto g
}
hK= *_i32(a,uint32(R)+24)
if hK==S{goto bL
}
hL= *_i32(a,uint32(S)+4)
if hL!=1{goto m
}
hM= *_i32(a,uint32(R)+4)
if hM!=1{goto m
}
b0= *_i32(a,uint32(S)+40)
if 0<=b0{goto m
}
b1= *_i32(a,uint32(R)+40)
if 0<=b1{goto m
}
hN= *_i32(a,uint32(S)+32)
hO= *_i32(a,uint32(R)+32)
if hN!=hO{goto m
}
if b1<b0{goto bM
}
if b1<=b0{goto m
}
b= -1
goto c
bq:b= -2
goto c
bL:b= -1
goto c
m:d6=S
bN:b2= *_i32(a,uint32(d6)+24)
if b2==0{goto bO
}
if R!=b2{d6=b2
goto bN
}
ai=1
goto g
bM:b=1
goto c
bO:b= -1
goto c
V:as=cn+2
goto T
S:if a5==a4{aQ=a5
goto v
}
br=s<<2+l0+8
cI=s
bP:n= *_i32(a,uint32(br-4))
j= *_i32(a,uint32(br))
N=0
if n==N{goto bQ
}
if j==0{goto bR
}
if n==j{goto bS
}
ab=1
i6= *_i32(a,uint32(n)+4)
switch i6-ab{case 0:goto bT
case 1:goto bU
case 2,3,6,7:goto bV
default:r=n
bv=N
ap=N
bw=ab
case 17:ar=ab
goto i
}
L:bx= *_i32(a,uint32(j)+4)
if 18<uint32(bx){aP=N
goto t
}
if int32(1)<<(uint(bx)%32)&408==0{goto bW
}
fW= *_i32(a,uint32(j)+28)
if fW!=0{goto bX
}
fY=j
bY:cN= *_i32(a,uint32(fY)+20)
if cN==0{aP=j
goto t
}
jg= *_i32(a,uint32(cN)+4)
if jg!=1{aP=j
goto t
}
cO=cN
fZ=2
bZ:jh= *_i32(a,uint32(cO)+40)
if 0<=jh{aP=j
goto t
}
ac=cO
az=fZ
cP=j
aa:if ac==r{goto b0
}
if ap<2{goto M
}
if az!=3{goto M
}
f3=r
b1:cQ= *_i32(a,uint32(f3)+20)
if cQ==0{goto M
}
if cQ!=ac{f3=cQ
goto b1
}
e=1
d:if base.B2i32(e!= -2)&base.B2i32(e<0)!=0{goto b2
}
gH=cI+1
if l1-3!=gH{br=br+4
cI=gH
goto bP
}
aQ=a4
goto v
ap:c= -2
goto a
aq:c= -2
goto a
ar:c=0
goto a
e:c=al
goto a
j:h6= *_i32(a,uint32(v)+28)
if h6==w{goto b3
}
h7= *_i32(a,uint32(v)+24)
if h7==w{goto b4
}
bd=0
eo= *_i32(a,uint32(v)+20)
if eo!=0{goto b5
}
E=bd
es=v
b6:et= *_i32(a,uint32(w)+20)
if et!=0{goto b7
}
ex=w
ak=bd
b8:if ex!=es{goto b9
}
if ak<=E{cf=w
aw=ak
goto ab
}
ey=(ak-E)&7
if ey==0{goto ca
}
ez=ak
eA=w
eB=ey
cb:eC=1
eD=ez-eC
eE= *_i32(a,uint32(eA)+20)
eF=eB-eC
if eF!=0{ez=eD
eA=eE
eB=eF
goto cb
}
eG=eD
ce=eE
cc:if 4294967288<uint32(E-ak){cf=ce
aw=E
goto ab
}
eH=eG
eI=ce
cd:h8= *_i32(a,uint32(eI)+20)
h9= *_i32(a,uint32(h8)+20)
ia= *_i32(a,uint32(h9)+20)
ib= *_i32(a,uint32(ia)+20)
ic= *_i32(a,uint32(ib)+20)
id= *_i32(a,uint32(ic)+20)
ie= *_i32(a,uint32(id)+20)
eJ= *_i32(a,uint32(ie)+20)
eK=eH-8
if E<eK{eH=eK
eI=eJ
goto cd
}
cf=eJ
aw=E
ab:if E<=aw{ch=v
goto ac
}
eL=(E-aw)&7
if eL==0{goto ce
}
eM=E
eN=v
eO=eL
cf:eP=1
eQ=eM-eP
eR= *_i32(a,uint32(eN)+20)
eS=eO-eP
if eS!=0{eM=eQ
eN=eR
eO=eS
goto cf
}
eT=eQ
cg=eR
cg:if 4294967288<uint32(aw-E){ch=cg
goto ac
}
eU=eT
eV=cg
ch:ig= *_i32(a,uint32(eV)+20)
ih= *_i32(a,uint32(ig)+20)
ii= *_i32(a,uint32(ih)+20)
ij= *_i32(a,uint32(ii)+20)
ik= *_i32(a,uint32(ij)+20)
il= *_i32(a,uint32(ik)+20)
im= *_i32(a,uint32(il)+20)
eW= *_i32(a,uint32(im)+20)
eX=eU-8
if aw<eX{eU=eX
eV=eW
goto ch
}
ch=eW
ac:V=ch
W=cf
ci:ci= *_i32(a,uint32(W)+20)
cj= *_i32(a,uint32(V)+20)
if ci==cj{goto cj
}
if ci==0{goto ck
}
if cj!=0{V=cj
W=ci
goto ci
}
c= -2
goto a
N:v=h
w=k
goto j
y:p=a6
a9=k
aj=a7
ba=a8
goto E
ad:a6=ed
a7=ee
a8=0
goto y
at:hW= *_i32(a,uint32(k)+20)
ed=hW
ee=1
goto ad
au:d9= *_i32(a,uint32(k)+28)
if d9!=0{goto cl
}
eb=k
cm:b5= *_i32(a,uint32(eb)+20)
if b5==0{goto cn
}
hU= *_i32(a,uint32(b5)+4)
if hU!=1{goto co
}
b6=b5
ec=2
cp:hV= *_i32(a,uint32(b6)+40)
if hV<0{ed=b6
ee=ec
goto ad
}
a6=k
a7=0
a8=T
goto y
as:hQ= *_i32(a,uint32(h)+4)
if hQ!=1{goto cq
}
b3= *_i32(a,uint32(k)+40)
if 0<=b3{goto N
}
b4= *_i32(a,uint32(h)+40)
if 0<=b4{goto N
}
hR= *_i32(a,uint32(k)+32)
hS= *_i32(a,uint32(h)+32)
if hR!=hS{goto N
}
if b4<b3{goto cr
}
if b4<=b3{goto cs
}
c= -1
goto a
cq:p=k
a9=K
aj=K
ba=T
goto E
cr:c=1
goto a
cs:p=k
a9=K
aj=K
ba=T
goto E
cl:aH=d9
ct:hT= *_i32(a,uint32(aH)+4)
if hT==1{b6=aH
ec=3
goto cp
}
ea= *_i32(a,uint32(aH)+28)
if ea!=0{aH=ea
goto ct
}
eb=aH
goto cm
cn:a6=k
a7=K
a8=T
goto y
co:a6=k
a7=K
a8=T
goto y
z:h2= *_i32(a,uint32(p)+4)
if h2!=1{v=D
w=p
goto j
}
h3= *_i32(a,uint32(D)+4)
if h3!=1{v=D
w=p
goto j
}
cc= *_i32(a,uint32(p)+40)
if 0<=cc{v=D
w=p
goto j
}
cd= *_i32(a,uint32(D)+40)
if 0<=cd{v=D
w=p
goto j
}
h4= *_i32(a,uint32(p)+32)
h5= *_i32(a,uint32(D)+32)
if h4!=h5{v=D
w=p
goto j
}
if cd<cc{goto cu
}
if cd<=cc{v=D
w=p
goto j
}
c= -1
goto a
q:if ba!=0{D=h
goto z
}
U=h
av=0
b9=aJ
goto R
av:if bb==2{hX= *_i32(a,uint32(h)+20)
U=hX
av=1
b9=h
goto R
}
if bb!=18{aJ=K
goto q
}
c=1
goto a
aw:aI=ef
cv:hY= *_i32(a,uint32(aI)+4)
if hY==1{b8=aI
ei=3
goto ay
}
eg= *_i32(a,uint32(aI)+28)
if eg!=0{aI=eg
goto cv
}
eh=aI
goto ax
az:if av==aj{goto cw
}
if aj<av{goto cx
}
el= -1
cy:c=el
goto a
cw:ej=b9
cz:ek= -1
bc= *_i32(a,uint32(ej)+28)
if bc==0{al=ek
goto e
}
if bc==a9{goto cA
}
h1= *_i32(a,uint32(bc)+4)
if h1!=1{ej=bc
goto cz
}
al=ek
goto e
cA:c=1
goto a
cx:el=1
goto cy
F:if aj!=3{D=U
goto z
}
if av<2{D=U
goto z
}
en=U
cB:cb= *_i32(a,uint32(en)+20)
if cb==0{D=U
goto z
}
if cb!=p{en=cb
goto cB
}
al= -1
goto e
cu:c=1
goto a
b3:c=1
goto a
b4:c= -1
goto a
b5:be=eo
ep=bd
cC:if be==w{al=1
goto e
}
eq=ep+1
er= *_i32(a,uint32(be)+20)
if er!=0{be=er
ep=eq
goto cC
}
E=eq
es=be
goto b6
b7:bf=et
eu=bd
cD:if v==bf{goto cE
}
ev=eu+1
ew= *_i32(a,uint32(bf)+20)
if ew!=0{bf=ew
eu=ev
goto cD
}
ex=bf
ak=ev
goto b8
cE:c= -1
goto a
b9:c= -2
goto a
ca:eG=ak
ce=w
goto cc
ce:eT=E
cg=v
goto cg
cj:in= *_i32(a,uint32(V)+28)
if W==in{al=1
goto e
}
io= *_i32(a,uint32(V)+24)
if io==W{goto cF
}
ip= *_i32(a,uint32(W)+4)
if ip!=1{goto n
}
iq= *_i32(a,uint32(V)+4)
if iq!=1{goto n
}
ck= *_i32(a,uint32(W)+40)
if 0<=ck{goto n
}
cl= *_i32(a,uint32(V)+40)
if 0<=cl{goto n
}
ir= *_i32(a,uint32(W)+32)
is= *_i32(a,uint32(V)+32)
if ir!=is{goto n
}
if cl<ck{goto cG
}
if cl<=ck{goto n
}
c= -1
goto a
ck:c= -2
goto a
cF:c= -1
goto a
n:eY=W
cH:cm= *_i32(a,uint32(eY)+24)
if cm==0{goto cI
}
if V!=cm{eY=cm
goto cH
}
al=1
goto e
cG:c=1
goto a
cI:c= -1
goto a
aC:d= -2
goto b
aD:d= -2
goto b
aE:d=0
goto b
f:d=ao
goto b
k:iK= *_i32(a,uint32(x)+28)
if iK==y{goto cJ
}
iL= *_i32(a,uint32(x)+24)
if iL==y{goto cK
}
bo=0
fe= *_i32(a,uint32(x)+20)
if fe!=0{goto cL
}
G=bo
fi=x
cM:fj= *_i32(a,uint32(y)+20)
if fj!=0{goto cN
}
fn=y
an=bo
cO:if fn!=fi{goto cP
}
if an<=G{cA=y
ay=an
goto ae
}
fo=(an-G)&7
if fo==0{goto cQ
}
fp=an
fq=y
fr=fo
cR:fs=1
ft=fp-fs
fu= *_i32(a,uint32(fq)+20)
fv=fr-fs
if fv!=0{fp=ft
fq=fu
fr=fv
goto cR
}
fw=ft
cz=fu
cS:if 4294967288<uint32(G-an){cA=cz
ay=G
goto ae
}
fx=fw
fy=cz
cT:iM= *_i32(a,uint32(fy)+20)
iN= *_i32(a,uint32(iM)+20)
iO= *_i32(a,uint32(iN)+20)
iP= *_i32(a,uint32(iO)+20)
iQ= *_i32(a,uint32(iP)+20)
iR= *_i32(a,uint32(iQ)+20)
iS= *_i32(a,uint32(iR)+20)
fz= *_i32(a,uint32(iS)+20)
fA=fx-8
if G<fA{fx=fA
fy=fz
goto cT
}
cA=fz
ay=G
ae:if G<=ay{cC=x
goto af
}
fB=(G-ay)&7
if fB==0{goto cU
}
fC=G
fD=x
fE=fB
cV:fF=1
fG=fC-fF
fH= *_i32(a,uint32(fD)+20)
fI=fE-fF
if fI!=0{fC=fG
fD=fH
fE=fI
goto cV
}
fJ=fG
cB=fH
cW:if 4294967288<uint32(ay-G){cC=cB
goto af
}
fK=fJ
fL=cB
cX:iT= *_i32(a,uint32(fL)+20)
iU= *_i32(a,uint32(iT)+20)
iV= *_i32(a,uint32(iU)+20)
iW= *_i32(a,uint32(iV)+20)
iX= *_i32(a,uint32(iW)+20)
iY= *_i32(a,uint32(iX)+20)
iZ= *_i32(a,uint32(iY)+20)
fM= *_i32(a,uint32(iZ)+20)
fN=fK-8
if ay<fN{fK=fN
fL=fM
goto cX
}
cC=fM
af:Z=cC
aa=cA
cY:cD= *_i32(a,uint32(aa)+20)
cE= *_i32(a,uint32(Z)+20)
if cD==cE{goto cZ
}
if cD==0{goto c0
}
if cE!=0{Z=cE
aa=cD
goto cY
}
d= -2
goto b
O:x=i
y=l
goto k
A:q=bh
bk=l
am=bi
bl=bj
goto G
ag:bh=e3
bi=e4
bj=0
goto A
aG:iA= *_i32(a,uint32(l)+20)
e3=iA
e4=1
goto ag
aH:eZ= *_i32(a,uint32(l)+28)
if eZ!=0{goto c1
}
e1=l
c2:cq= *_i32(a,uint32(e1)+20)
if cq==0{goto c3
}
iy= *_i32(a,uint32(cq)+4)
if iy!=1{goto c4
}
cr=cq
e2=2
c5:iz= *_i32(a,uint32(cr)+40)
if iz<0{e3=cr
e4=e2
goto ag
}
bh=l
bi=0
bj=X
goto A
aF:iu= *_i32(a,uint32(i)+4)
if iu!=1{goto c6
}
co= *_i32(a,uint32(l)+40)
if 0<=co{goto O
}
cp= *_i32(a,uint32(i)+40)
if 0<=cp{goto O
}
iv= *_i32(a,uint32(l)+32)
iw= *_i32(a,uint32(i)+32)
if iv!=iw{goto O
}
if cp<co{goto c7
}
if cp<=co{goto c8
}
d= -1
goto b
c6:q=l
bk=L
am=L
bl=X
goto G
c7:d=1
goto b
c8:q=l
bk=L
am=L
bl=X
goto G
c1:aK=eZ
c9:ix= *_i32(a,uint32(aK)+4)
if ix==1{cr=aK
e2=3
goto c5
}
e0= *_i32(a,uint32(aK)+28)
if e0!=0{aK=e0
goto c9
}
e1=aK
goto c2
c3:bh=l
bi=L
bj=X
goto A
c4:bh=l
bi=L
bj=X
goto A
B:iG= *_i32(a,uint32(q)+4)
if iG!=1{x=F
y=q
goto k
}
iH= *_i32(a,uint32(F)+4)
if iH!=1{x=F
y=q
goto k
}
cx= *_i32(a,uint32(q)+40)
if 0<=cx{x=F
y=q
goto k
}
cy= *_i32(a,uint32(F)+40)
if 0<=cy{x=F
y=q
goto k
}
iI= *_i32(a,uint32(q)+32)
iJ= *_i32(a,uint32(F)+32)
if iI!=iJ{x=F
y=q
goto k
}
if cy<cx{goto da
}
if cy<=cx{x=F
y=q
goto k
}
d= -1
goto b
r:if bl!=0{F=i
goto B
}
Y=i
ax=0
cu=aM
goto U
aI:if bm==2{iB= *_i32(a,uint32(i)+20)
Y=iB
ax=1
cu=i
goto U
}
if bm!=18{aM=L
goto r
}
d=1
goto b
aJ:aL=e5
db:iC= *_i32(a,uint32(aL)+4)
if iC==1{ct=aL
e8=3
goto aL
}
e6= *_i32(a,uint32(aL)+28)
if e6!=0{aL=e6
goto db
}
e7=aL
goto aK
aM:if ax==am{goto dc
}
if am<ax{goto dd
}
fb= -1
de:d=fb
goto b
dc:e9=cu
df:fa= -1
bn= *_i32(a,uint32(e9)+28)
if bn==0{ao=fa
goto f
}
if bn==bk{goto dg
}
iF= *_i32(a,uint32(bn)+4)
if iF!=1{e9=bn
goto df
}
ao=fa
goto f
dg:d=1
goto b
dd:fb=1
goto de
H:if am!=3{F=Y
goto B
}
if ax<2{F=Y
goto B
}
fd=Y
dh:cw= *_i32(a,uint32(fd)+20)
if cw==0{F=Y
goto B
}
if cw!=q{fd=cw
goto dh
}
ao= -1
goto f
da:d=1
goto b
cJ:d=1
goto b
cK:d= -1
goto b
cL:bp=fe
ff=bo
di:if bp==y{ao=1
goto f
}
fg=ff+1
fh= *_i32(a,uint32(bp)+20)
if fh!=0{bp=fh
ff=fg
goto di
}
G=fg
fi=bp
goto cM
cN:bq=fj
fk=bo
dj:if x==bq{goto dk
}
fl=fk+1
fm= *_i32(a,uint32(bq)+20)
if fm!=0{bq=fm
fk=fl
goto dj
}
fn=bq
an=fl
goto cO
dk:d= -1
goto b
cP:d= -2
goto b
cQ:fw=an
cz=y
goto cS
cU:fJ=G
cB=x
goto cW
cZ:i0= *_i32(a,uint32(Z)+28)
if aa==i0{ao=1
goto f
}
i1= *_i32(a,uint32(Z)+24)
if i1==aa{goto dl
}
i2= *_i32(a,uint32(aa)+4)
if i2!=1{goto o
}
i3= *_i32(a,uint32(Z)+4)
if i3!=1{goto o
}
cF= *_i32(a,uint32(aa)+40)
if 0<=cF{goto o
}
cG= *_i32(a,uint32(Z)+40)
if 0<=cG{goto o
}
i4= *_i32(a,uint32(aa)+32)
i5= *_i32(a,uint32(Z)+32)
if i4!=i5{goto o
}
if cG<cF{goto dm
}
if cG<=cF{goto o
}
d= -1
goto b
c0:d= -2
goto b
dl:d= -1
goto b
o:fO=aa
dn:cH= *_i32(a,uint32(fO)+24)
if cH==0{goto do
}
if Z!=cH{fO=cH
goto dn
}
ao=1
goto f
dm:d=1
goto b
do:d= -1
goto b
b2:aQ=cI+2
goto v
bQ:e= -2
goto d
bR:e= -2
goto d
bS:e=0
goto d
i:e=ar
goto d
l:jn= *_i32(a,uint32(z)+28)
if jn==A{goto dp
}
jo= *_i32(a,uint32(z)+24)
if jo==A{goto dq
}
bz=0
f5= *_i32(a,uint32(z)+20)
if f5!=0{goto dr
}
I=bz
f9=z
ds:ga= *_i32(a,uint32(A)+20)
if ga!=0{goto dt
}
ge=A
aq=bz
du:if ge!=f9{goto dv
}
if aq<=I{cV=A
aA=aq
goto ah
}
gf=(aq-I)&7
if gf==0{goto dw
}
gg=aq
gh=A
gi=gf
dx:gj=1
gk=gg-gj
gl= *_i32(a,uint32(gh)+20)
gm=gi-gj
if gm!=0{gg=gk
gh=gl
gi=gm
goto dx
}
gn=gk
cU=gl
dy:if 4294967288<uint32(I-aq){cV=cU
aA=I
goto ah
}
gp=gn
gq=cU
dz:jp= *_i32(a,uint32(gq)+20)
jq= *_i32(a,uint32(jp)+20)
jr= *_i32(a,uint32(jq)+20)
js= *_i32(a,uint32(jr)+20)
jt= *_i32(a,uint32(js)+20)
ju= *_i32(a,uint32(jt)+20)
jv= *_i32(a,uint32(ju)+20)
gr= *_i32(a,uint32(jv)+20)
gs=gp-8
if I<gs{gp=gs
gq=gr
goto dz
}
cV=gr
aA=I
ah:if I<=aA{cX=z
goto ai
}
gt=(I-aA)&7
if gt==0{goto dA
}
gu=I
gv=z
gw=gt
dB:gx=1
gy=gu-gx
gz= *_i32(a,uint32(gv)+20)
gA=gw-gx
if gA!=0{gu=gy
gv=gz
gw=gA
goto dB
}
gB=gy
cW=gz
dC:if 4294967288<uint32(aA-I){cX=cW
goto ai
}
gC=gB
gD=cW
dD:jw= *_i32(a,uint32(gD)+20)
jx= *_i32(a,uint32(jw)+20)
jy= *_i32(a,uint32(jx)+20)
jz= *_i32(a,uint32(jy)+20)
jA= *_i32(a,uint32(jz)+20)
jB= *_i32(a,uint32(jA)+20)
jC= *_i32(a,uint32(jB)+20)
gE= *_i32(a,uint32(jC)+20)
gF=gC-8
if aA<gF{gC=gF
gD=gE
goto dD
}
cX=gE
ai:ad=cX
ae=cV
dE:cY= *_i32(a,uint32(ae)+20)
cZ= *_i32(a,uint32(ad)+20)
if cY==cZ{goto dF
}
if cY==0{goto dG
}
if cZ!=0{ad=cZ
ae=cY
goto dE
}
e= -2
goto d
P:z=j
A=n
goto l
C:r=bs
bv=n
ap=bt
bw=bu
goto L
aj:bs=fU
bt=fV
bu=0
goto C
bU:jd= *_i32(a,uint32(n)+20)
fU=jd
fV=1
goto aj
bV:fQ= *_i32(a,uint32(n)+28)
if fQ!=0{goto dH
}
fS=n
dI:cL= *_i32(a,uint32(fS)+20)
if cL==0{goto dJ
}
jb= *_i32(a,uint32(cL)+4)
if jb!=1{goto dK
}
cM=cL
fT=2
dL:jc= *_i32(a,uint32(cM)+40)
if jc<0{fU=cM
fV=fT
goto aj
}
bs=n
bt=0
bu=ab
goto C
bT:i7= *_i32(a,uint32(j)+4)
if i7!=1{goto dM
}
cJ= *_i32(a,uint32(n)+40)
if 0<=cJ{goto P
}
cK= *_i32(a,uint32(j)+40)
if 0<=cK{goto P
}
i8= *_i32(a,uint32(n)+32)
i9= *_i32(a,uint32(j)+32)
if i8!=i9{goto P
}
if cK<cJ{goto dN
}
if cK<=cJ{goto dO
}
e= -1
goto d
dM:r=n
bv=N
ap=N
bw=ab
goto L
dN:e=1
goto d
dO:r=n
bv=N
ap=N
bw=ab
goto L
dH:aN=fQ
dP:ja= *_i32(a,uint32(aN)+4)
if ja==1{cM=aN
fT=3
goto dL
}
fR= *_i32(a,uint32(aN)+28)
if fR!=0{aN=fR
goto dP
}
fS=aN
goto dI
dJ:bs=n
bt=N
bu=ab
goto C
dK:bs=n
bt=N
bu=ab
goto C
D:jj= *_i32(a,uint32(r)+4)
if jj!=1{z=H
A=r
goto l
}
jk= *_i32(a,uint32(H)+4)
if jk!=1{z=H
A=r
goto l
}
cS= *_i32(a,uint32(r)+40)
if 0<=cS{z=H
A=r
goto l
}
cT= *_i32(a,uint32(H)+40)
if 0<=cT{z=H
A=r
goto l
}
jl= *_i32(a,uint32(r)+32)
jm= *_i32(a,uint32(H)+32)
if jl!=jm{z=H
A=r
goto l
}
if cT<cS{goto dQ
}
if cT<=cS{z=H
A=r
goto l
}
e= -1
goto d
t:if bw!=0{H=j
goto D
}
ac=j
az=0
cP=aP
goto aa
bW:if bx==2{je= *_i32(a,uint32(j)+20)
ac=je
az=1
cP=j
goto aa
}
if bx!=18{aP=N
goto t
}
e=1
goto d
bX:aO=fW
dR:jf= *_i32(a,uint32(aO)+4)
if jf==1{cO=aO
fZ=3
goto bZ
}
fX= *_i32(a,uint32(aO)+28)
if fX!=0{aO=fX
goto dR
}
fY=aO
goto bY
b0:if az==ap{goto dS
}
if ap<az{goto dT
}
f2= -1
dU:e=f2
goto d
dS:f0=cP
dV:f1= -1
by= *_i32(a,uint32(f0)+28)
if by==0{ar=f1
goto i
}
if by==bv{goto dW
}
ji= *_i32(a,uint32(by)+4)
if ji!=1{f0=by
goto dV
}
ar=f1
goto i
dW:e=1
goto d
dT:f2=1
goto dU
M:if ap!=3{H=ac
goto D
}
if az<2{H=ac
goto D
}
f4=ac
dX:cR= *_i32(a,uint32(f4)+20)
if cR==0{H=ac
goto D
}
if cR!=r{f4=cR
goto dX
}
ar= -1
goto i
dQ:e=1
goto d
dp:e=1
goto d
dq:e= -1
goto d
dr:bA=f5
f6=bz
dY:if bA==A{ar=1
goto i
}
f7=f6+1
f8= *_i32(a,uint32(bA)+20)
if f8!=0{bA=f8
f6=f7
goto dY
}
I=f7
f9=bA
goto ds
dt:bB=ga
gb=bz
dZ:if z==bB{goto d0
}
gc=gb+1
gd= *_i32(a,uint32(bB)+20)
if gd!=0{bB=gd
gb=gc
goto dZ
}
ge=bB
aq=gc
goto du
d0:e= -1
goto d
dv:e= -2
goto d
dw:gn=aq
cU=A
goto dy
dA:gB=I
cW=z
goto dC
dF:jD= *_i32(a,uint32(ad)+28)
if ae==jD{ar=1
goto i
}
jE= *_i32(a,uint32(ad)+24)
if jE==ae{goto d1
}
jF= *_i32(a,uint32(ae)+4)
if jF!=1{goto p
}
jG= *_i32(a,uint32(ad)+4)
if jG!=1{goto p
}
c0= *_i32(a,uint32(ae)+40)
if 0<=c0{goto p
}
c1= *_i32(a,uint32(ad)+40)
if 0<=c1{goto p
}
jH= *_i32(a,uint32(ae)+32)
jI= *_i32(a,uint32(ad)+32)
if jH!=jI{goto p
}
if c1<c0{goto d2
}
if c1<=c0{goto p
}
e= -1
goto d
dG:e= -2
goto d
d1:e= -1
goto d
p:gG=ae
d3:c2= *_i32(a,uint32(gG)+24)
if c2==0{goto d4
}
if ad!=c2{gG=c2
goto d3
}
ar=1
goto i
d2:e=1
goto d
d4:e= -1
goto d
aP:aR=l3
goto aQ
aR:db=O
g1=s
goto aU
aS:gM=2
bE=O
c5=O-gM
c6=O<<(uint(gM)%32)+aB-4
d5:aS=bE-1
gN=2
gO= *_i32(a,uint32(aB+aS<<(uint(gN)%32)))
aT= *_i32(a,uint32(aB+bE<<(uint(gN)%32)))
gP=Fn16134(m,gO,aT)
a=m.M
if gP== -2{goto ak
}
if 0<=gP{goto ak
}
gQ=0
jL= *_i32(a,uint32(aB))
gR=Fn16134(m,aT,jL)
a=m.M
if gR== -2{aC=gQ
goto Q
}
if 0<gR{aC=gQ
goto Q
}
gS=Fn16134(m,aT,gO)
a=m.M
if gS== -2{goto al
}
if 0<=gS{goto al
}
aC=aS
Q:bG=c6
bH=c5
d6:jN= *_i32(a,uint32(bG))
*_i32(a,uint32(bG+4))=jN
if bH== -1{da=aC
goto am
}
if uint32(aC)<=uint32(bH){bG=bG-4
bH=bH-1
goto d6
}
da=aC
am: *_i32(a,uint32(aB+da<<2))=aT
ak:gZ=1
g0=bE+gZ
if g0!=aR{bE=g0
c5=c5+gZ
c6=c6+4
goto d5
}
goto aT
al:c7=0
af=int32(uint32(aS)>>1)
c8=aS
d7:jM= *_i32(a,uint32(aB+af<<2))
gT=Fn16134(m,aT,jM)
a=m.M
gU=0
if base.B2i32(gT!= -2)&base.B2i32(gT<=gU)==gU{goto d8
}
gW=c8-af
if uint32(gW)<=1{goto d9
}
c9=af
gX=c8
gY=gW
ea:c7=c9
af=int32(uint32(gY)>>1)+c9
c8=gX
goto d7
an:if uint32(aS)<uint32(bF){da=bF
goto am
}
aC=bF
goto Q
d9:bF=af+1
goto an
d8:gV=af-c7
if 2<=uint32(gV){c9=c7
gX=af
gY=gV
goto ea
}
bF=af
goto an
aV:g4= *_i32(a,uint32(l5))
if 2<=uint32(g4){goto eb
}
ec:g9= *_i32(a,uint32(l2)+4)
if g9==0{goto ed
}
Fn38023(m,g9)
a=m.M
ha=0
*_i32(a,uint32(l2)+4)=ha
hb=ha
goto aW
eb:g5=g4
ee:Fn16137(m,l0,l4,g5,l2)
a=m.M
jT=m.ExcPending
if jT!=0{goto ef
}
jU= *_i32(a,uint32(l5))
g6=l4+jU<<3
g7=g6-12
jV= *_i32(a,uint32(g7))
jW= *_i32(a,uint32(g6-4))
*_i32(a,uint32(g7))=jV+jW
jX= *_i32(a,uint32(l5))
g8=1
dc=jX-g8
*_i32(a,uint32(l5))=dc
if uint32(g8)<uint32(dc){g5=dc
goto ee
}
goto ec
ef:return 0
ed:return 0
}
func Fn16149(m*base.Module,l0 int32)float64{a:=m.M
var i,N,O,q,P,r,s,av,t,aw,Q,ax,ay,az float64
var b,u,R,S,T,e,v,U,w,V,W,X,Y,x,y,c int32
var Z,f,z,A,aa,g,j,k,ab,ac,ad,ae,af,ag,l,n int32
var ah,B,C,ai,D,aj,E,d,ak,o,aA,h,F,G,al,am int32
var p,H,I,J,an,ao,ap,aq,ar,K,as,L,at,aB,au int32
i=float64(0)
if l0==0{goto f
}
b=l0
g:u=int32(*_u8(a,uint32(b)))
R=u-9
if 23<uint32(R){goto a
}
if int32(1)<<(uint(R)%32)&8388627==0{goto a
}
b=b+1
goto g
f:return float64(0)
h:S=base.B2i32(u==45)
T=b+S
e=int32(*_u8(a,uint32(T)))
if e!=46{goto i
}
j:v=e-48
if uint32(v&255)<=9{goto k
}
y=e
c=T
q=i
l:if y&255==46{goto m
}
E=y
d=c
t=q
n:if(E|32)&255!=101{goto o
}
o=0
aA=int32(*_u8(a,uint32(d)+1))
switch aA-43{case 0:goto p
default:h=d+1
F=o
case 2:goto q
}
b:G=int32(*_u8(a,uint32(h)))
if uint32((G-48)&255)<=9{goto r
}
an=h
ao=G
ap=o
s:aq=ao
ar=an
K=ap
as=F
t:L=ar+1
at=aq
u:switch at&255{case 0:goto v
default:case 9,10,13,32:goto w
}
aw= *(*float64)(unsafe.Add(a,_consts[151]))
return aw
a:goto h
c:az= *(*float64)(unsafe.Add(a,_consts[151]))
return az
x:ay= *(*float64)(unsafe.Add(a,_consts[151]))
return ay
i:if uint32((e-58)&255)<246{goto x
}
goto j
k:U=e
w=S
N=i
y:V=255
W=48
O=base.F64_add(base.F64_mul(N,float64(10)),base.F64_convert_i32_u(U&V-W))
X=1
Y=w+X
x=int32(*_u8(a,uint32(b+w+X)))
if uint32((x-W)&V)<10{U=x
w=Y
N=O
goto y
}
y=x
c=b+Y
q=O
goto l
m:Z=c+1
f=int32(*_u8(a,uint32(c)+1))
if 48<=uint32(f){goto z
}
if 10<=uint32(v&255){goto c
}
g=0
j=f
k=Z
d:if 9<uint32((j-48)&255){B=g
C=k
s=i
goto e
}
ab=g
ac=j
ad=k
P=i
A:ae=255
af=48
r=base.F64_add(base.F64_mul(P,float64(10)),base.F64_convert_i32_u(ac&ae-af))
ag=1
l=ab+ag
n=ad+ag
ah=int32(*_u8(a,uint32(n)))
if 9<uint32((ah-af)&ae){B=l
C=n
s=r
goto e
}
if uint32(l)<uint32(g+20){ab=l
ac=ah
ad=n
P=r
goto A
}
B=l
C=n
s=r
e:ai=C-1
B:D=ai+1
aj=int32(*_u8(a,uint32(D)))
if uint32((aj-48)&255)<10{ai=D
goto B
}
av=Fn37887(m,float64(10),base.F64_convert_i32_u(B))
a=m.M
E=aj
d=D
t=base.F64_add(q,base.F64_div(s,av))
goto n
C:z=0
D:A=z+1
aa=int32(*_u8(a,uint32(z+c+2)))
if aa==48{z=A
goto D
}
g=A
j=aa
k=A+c+1
goto d
z:if base.B2i32(10<=uint32(v&255))&base.B2i32(58<=uint32(f))!=0{goto c
}
if f==48{goto C
}
g=0
j=f
k=Z
goto d
o:ak=0
aq=E
ar=d
K=ak
as=ak
goto t
p:h=d+2
F=o
goto b
q:h=d+2
F=1
goto b
r:al=h
am=G
p=o
E:if p<1000000{goto F
}
H=p
G:I=al+1
J=int32(*_u8(a,uint32(I)))
if uint32((J-48)&255)<10{al=I
am=J
p=H
goto E
}
an=I
ao=J
ap=H
goto s
F:H=p*10+am&255-48
goto G
v:if u==45{goto H
}
Q=t
I:if as!=0{goto J
}
au=K
K:ax=Fn37887(m,float64(10),base.F64_convert_i32_s(au))
a=m.M
return base.F64_mul(Q,ax)
w:aB=int32(*_u8(a,uint32(L)))
L=L+1
at=aB
goto u
H:Q=base.F64_neg(t)
goto I
J:au=0-K
goto K
}
func Fn16162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,aa,ab,ac,ad,j,ae,b,af,y,n,ag,c,o,z,ah int32
var k,ai,aj,ak,al,p,q,r,s,A,am,B,h,C,e,an int32
var D,E,F,G,t,ao,ap,H,aq,ar,u,as,at,d,au,I int32
var J,av,K,L,aw,ax,ay,az,aA,aB,N,O,P,v,Q,i int32
var aC,f,aD,R,aE,S,aF,aG,T,aH,aI,aJ,aK,aL,g,U int32
var aM,V,aN,aO,aP,aQ,l,W,aR,X,aS,Y,Z,aT int32
var w int64
x=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto l
}
ac=m.G0
m.G0=ac-32
if l0==0{goto m
}
b=l0
n:if l1==0{goto e
}
af= *_i32(a,uint32(l1))
if af<=0{goto e
}
y= *_i32(a,uint32(b))
n=x
o:ag= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(ag+n<<2))
if base.B2i32(y<=0)==0{goto p
}
q:e= *_i32(a,uint32(b)+4)
an= *_i32(a,uint32(b))
if e<=an{goto r
}
s:ar= *_i32(a,uint32(c)+4)
if ar!=18{goto t
}
u= *_i32(a,uint32(c))
if u==0{goto u
}
as= *_i32(a,uint32(u)+4)
if as==18{goto v
}
at= *(*int32)(unsafe.Add(a,_consts[148]))
d=m.T0[at].(func(*base.Module,int32)int32)(m,24)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if d==0{goto f
}
w=0
*_i64(a,uint32(d))=w
*_i64(a,uint32(d)+16)=w
*_i64(a,uint32(d)+8)=w
*_i32(a,uint32(d)+4)=18
I= *_i32(a,uint32(c)+8)
if I!=0{goto w
}
x:K= *_i32(a,uint32(c)+12)
if K==0{goto i
}
L=Fn15578(m,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(d)+12)=L
if L!=0{goto i
}
ax= *_i32(a,uint32(d)+8)
ay= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[ay].(func(*base.Module,int32))(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
y:aA= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aA].(func(*base.Module,int32))(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f:N= *_i32(a,uint32(b)+8)
if N!=0{goto z
}
A:aP= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aP].(func(*base.Module,int32))(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Z=0
B:aT=m.G0
m.G0=aT+32
return Z
l:base.Wasm_trap_unreachable()
for{}
j:Z=Y
goto B
m:ad= *(*int32)(unsafe.Add(a,_consts[148]))
j=m.T0[ad].(func(*base.Module,int32)int32)(m,12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if j==0{Y=x
goto j
}
*_i32(a,uint32(j)+8)=0
*_i64(a,uint32(j))=0
b=j
goto n
a:return 0
e:Y=b
goto j
g:X=n+1
aS= *_i32(a,uint32(l1))
if X<aS{n=X
goto o
}
goto e
p:o=0
z=y
C:ah= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(ah+o))
if k==c{goto g
}
ai= *_i32(a,uint32(k)+4)
if ai!=18{goto h
}
aj= *_i32(a,uint32(c)+4)
if aj!=18{goto h
}
ak= *_i32(a,uint32(k))
al= *_i32(a,uint32(c))
if ak!=al{goto h
}
p= *_i32(a,uint32(k)+12)
q= *_i32(a,uint32(c)+12)
if p==q{goto D
}
if p==0{goto E
}
if q==0{goto F
}
r=p
s=q
G:A=int32(*_u8(a,uint32(r)))
am=int32(*_u8(a,uint32(s)))
if A!=am{goto H
}
B=1
if A!=0{r=r+B
s=s+B
goto G
}
h=1
b:if h!=0{goto g
}
h:C=z-1
if C!=0{o=o+4
z=C
goto C
}
goto q
D:h=1
goto b
E:h=0
goto b
F:h=0
goto b
H:h=0
goto b
c:W= *_i32(a,uint32(b))
*_i32(a,uint32(b))=W+1
aR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aR+W<<2))=l
goto g
i: *_i32(a,uint32(d))=u
l=d
goto c
r:if e<=0{goto I
}
if 9999999<uint32(e){goto f
}
D=10000000
E=1
F=int32(uint32(e+E)>>(uint(E)%32))
if uint32(D-F)<uint32(e){goto J
}
G=F+e
K:t=G
L:ao= *_i32(a,uint32(b)+8)
ap= *(*int32)(unsafe.Add(a,_consts[152]))
H=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,ao,t<<2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if H==0{goto f
}
*_i32(a,uint32(b)+8)=H
*_i32(a,uint32(b)+4)=t
goto s
I:t=10
goto L
J:G=D
goto K
t:l=c
goto c
u:l=c
goto c
v:l=c
goto c
w:J=Fn15578(m,I)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(d)+8)=J
if J==0{goto y
}
goto x
z:O= *_i32(a,uint32(b))
if 0<O{goto M
}
V=N
N:aN= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aN].(func(*base.Module,int32))(m,V)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto A
M:P=0
v=P
Q=P
i=O
O:aC= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(aC+v))
if f==0{g=i
goto d
}
aD= *_i32(a,uint32(f)+4)
if aD!=18{g=i
goto d
}
R= *_i32(a,uint32(f))
if R==0{g=i
goto d
}
aE= *_i32(a,uint32(R)+4)
if aE==18{g=i
goto d
}
S= *_i32(a,uint32(f)+8)
if S!=0{goto P
}
Q:T= *_i32(a,uint32(f)+12)
if T!=0{goto R
}
k:aJ= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aJ].(func(*base.Module,int32))(m,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b))
g=aL
d:U=Q+1
if U<g{v=v+4
Q=U
i=g
goto O
}
aM= *_i32(a,uint32(b)+8)
V=aM
goto N
P:aF= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aF].(func(*base.Module,int32))(m,S)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto Q
R:aH= *(*int32)(unsafe.Add(a,_consts[31]))
m.T0[aH].(func(*base.Module,int32))(m,T)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto k
goto k
}
func Fn16601(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,B,b,C,D,s,E,j,t,F,n,G,u,H,f,o int32
var v,I,w,x,p,g,h,q,y,J,k,l,z,A,K,L int32
var N,O,P,Q,e,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,c,ag,ah,ai,aj,ak,al,r int32
var i int64
d=0
B=m.G0
b=B-80
m.G0=b
if l0==d{goto h
}
i=0
*_i64(a,uint32(b)+52)=i
*_i64(a,uint32(b)+44)=i
*_i32(a,uint32(b)+76)=0
*_i64(a,uint32(b)+68)=i
*_i64(a,uint32(b)+60)=i
*_i64(a,uint32(b)+36)=i
j=32
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+56)=j
*_i32(a,uint32(b)+44)=j
t=Fn18720(m,j,2,9134275,1760)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+40)=t
if t==0{c=d
goto b
}
n=Fn18720(m,32,4,9134275,1763)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+52)=n
if n==0{c=d
goto b
}
*_i32(a,uint32(n))=0
u=Fn18720(m,32,2,9134275,1767)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+64)=u
if u==0{c=d
goto b
}
f=l7
i:o=int32(*_u8(a,uint32(f)))
if uint32(o-9)<5{goto e
}
if o==32{goto e
}
if o==0{goto c
}
v=Fn17613(m,f,47,1,10657,b+28)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
switch v+1{case 0:goto j
case 1:c=v
goto b
default:}
w= *_i32(a,uint32(b)+48)
if w==0{goto k
}
x= *_i32(a,uint32(b)+52)
p=x
g=d
h=1
q=w
l:y= *_i32(a,uint32(p))
if y==0{k=q
l=g
goto f
}
if h-1==g{k=q
l=h
goto f
}
*_i32(a,uint32(x+g<<2))=y
J= *_i32(a,uint32(b)+48)
k=J
l=g+1
f:if uint32(h)<uint32(k){p=p+4
g=l
h=h+1
q=k
goto l
}
z=l
m: *_i32(a,uint32(b)+48)=z
A= *_i32(a,uint32(b)+60)
if 5<=uint32(A){goto n
}
if A!=0{goto c
}
O= *_i32(a,uint32(b)+36)
if O==0{goto c
}
P= *_i32(a,uint32(b)+64)
Q=0
*_u16(a,uint32(P))=uint16(Q)
*_i32(a,uint32(b)+60)=1
c:e=1
if l6==0{c=e
goto b
}
if l4==0{c=e
goto b
}
if l2==0{c=e
goto b
}
if l1==0{c=e
goto b
}
if l3==0{c=e
goto b
}
if l5==0{c=e
goto b
}
R= *_i32(a,uint32(l1))
Fn18829(m,R,9134275,1839)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1))=T
U= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l2))=U
V= *_i32(a,uint32(l3))
Fn18829(m,V,9134275,1842)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l3))=X
Y= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l4))=Y
Z= *_i32(a,uint32(l5))
Fn18829(m,Z,9134275,1845)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l5))=ab
ac= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l6))=ac
r=e
g:m.G0=b+80
return r
h:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9134275,1749,8458657)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
s=0
Fn17930(m,20,786690,s,s)
a=m.M
E=m.ExcPending
if E==0{r=d
goto g
}
a:return 0
b:ag= *_i32(a,uint32(b)+40)
Fn18829(m,ag,9134275,1852)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+52)
Fn18829(m,ai,9134275,1853)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+64)
Fn18829(m,ak,9134275,1854)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
r=c
goto g
e:f=f+1
goto i
d:c=0
goto b
j:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9134275,1785,8458657)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+16)=f
Fn17930(m,20,524550,9566699,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto d
k:z=d
goto m
n:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9134275,1806,8458657)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=f
Fn17930(m,20,524550,9538286,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
goto d
}
func Fn17318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,n,ak,b,e,G,al,am,H,I,u,J,d,v,K,h int32
var L,f,o,an,N,ao,O,p,P,Q,w,ap,aq,ar,x,R int32
var S,as,at,au,av,aw,T,c,y,U,q,z,ax,V,A,W int32
var B,ay,X,Y,Z,C,aa,az,ab,ac,ad,D,ae,aA,af,ag int32
var i,j,k,l,ah,r,s,E,aB,ai,F,aj,t int32
g=0
if l1<g{t=g
goto c
}
if l2==0{goto i
}
b=l2
e=g
j:if l1==0{goto k
}
I=l0+l1-1
if l3!=0{goto l
}
u=l0
m:if l4==0{goto n
}
d=g
v=g
o:if l3!=0{goto p
}
K=1
q:if l3!=0{goto r
}
h= -1
s:if l3!=0{goto t
}
L=I
u:f=l1
o=u
v:an=int32(*_u8(a,uint32(o)))
if d!=an{goto w
}
N=1
if N<f{f=f-N
o=K+o
goto v
}
if d==255{O=0
goto f
}
*_i32(a,uint32(b)+4)=0
d:t=b
c:return t
i:n=Fn18827(m,20,9133880,246)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if n==0{goto x
}
*_i32(a,uint32(n)+16)=1
b=n
e=n
goto j
a:return 0
x:return 0
k:G= *_i32(a,uint32(b))
if G!=0{goto y
}
z:H=0
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b)+12)=H
goto d
y:al= *_i32(a,uint32(b)+8)
Fn18832(m,G,al<<2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
l:u=I
goto m
n:J=int32(*_u8(a,uint32(u)))
d=J<<24>>31&255
v=int32(uint32(J)>>7)
goto o
p:K= -1
goto q
r:h=1
goto s
t:L=l0
goto u
e:P=1
Q=int32(uint32(p-P)>>2)
w=Q+P
ap= *_i32(a,uint32(b)+8)
if Q<ap{goto g
}
aq=Fn17310(m,b,w)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto g
}
x=0
if e==x{t=x
goto c
}
R= *_i32(a,uint32(e)+16)
if R&2!=0{goto h
}
S= *_i32(a,uint32(e))
if R&8!=0{goto A
}
Fn18829(m,S,9133880,209)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
h:av=int32(*_u8(a,uint32(e)+16))
if av&1==0{t=x
goto c
}
Fn18829(m,e,9133880,231)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return 0
f:p=O+1
goto e
w:if d!=255{p=f
goto e
}
ao=int32(*_i8(a,uint32(o)))
if ao<0{p=f
goto e
}
O=f
goto f
g: *_i32(a,uint32(b)+12)=v
*_i32(a,uint32(b)+4)=w
T= *_i32(a,uint32(b))
c=p
y=T
U=w
q=L
z=v
B:if c<=0{goto C
}
ax=int32(*_u8(a,uint32(q)))
V=d^ax
A=(V+z)&255
W=base.B2i32(uint32(A)<uint32(V))
B=q+h
if c==1{goto D
}
ay=int32(*_u8(a,uint32(B)))
X=d^ay
Y=(X+W)&255
Z=base.B2i32(uint32(Y)<uint32(X))
C=B+h
aa=Y<<8|A
if c<3{goto E
}
az=int32(*_u8(a,uint32(C)))
ab=d^az
ac=(ab+Z)&255
ad=base.B2i32(uint32(ac)<uint32(ab))
D=C+h
ae=ac<<16|aa
if c==3{goto F
}
aA=int32(*_u8(a,uint32(D)))
af=d^aA
ag=af+ad
i=c-4
j=ag<<24|ae
k=D+h
l=base.B2i32(uint32(ag&255)<uint32(af))
b: *_i32(a,uint32(y))=j
ah=U-1
if ah!=0{c=i
y=y+4
U=ah
q=k
z=l
goto B
}
r= *_i32(a,uint32(b)+4)
if 0<r{goto G
}
aj=r
H:if aj!=0{goto d
}
*_i32(a,uint32(b)+12)=0
goto d
A:as= *_i32(a,uint32(e)+8)
Fn18836(m,S,as<<2,9133880,205)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
C:i=c
j=0
k=q
l=z
goto b
D:i=c-1
j=A
k=B
l=W
goto b
E:i=c-2
j=aa
k=C
l=Z
goto b
F:i=c-3
j=ae
k=D
l=ad
goto b
G:s=r
E=r<<2+T-4
I:aB= *_i32(a,uint32(E))
if aB!=0{F=s
goto J
}
ai=1
if ai<s{s=s-ai
E=E-4
goto I
}
F=0
J: *_i32(a,uint32(b)+4)=F
aj=F
goto H
}
func Fn18328(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,b,w,x,y,h,n,o,z,f,q,A,r,ag,B,s int32
var ah,C,t,ai,i,j,D,u,E,p,F,e,v,G,H,I int32
var aj,J,K,ak,L,al,k,l,N,c,O,am,P,Q,an,ao int32
var R,ap int32
var g,aq,ar,S,as,at,d,T,au,av,U,aw,ax,V,ay,az int64
var W,aA,aB,X,aC,aD,Y,aE,aF,Z,aG,aH,aa,aI,aJ,ab int64
var aK,aL,ac,aM,aN,ad,aO,aP,ae,aQ,aR,aS,aT,aU,aV,aW int64
af=m.G0
b=af-128
m.G0=b
if l2==0{goto e
}
w=56
x=base.I32_rem_u_s(l2,w)
y=l2-x
if x!=0{goto f
}
h=y-w
g:n=l2-h
o=l1+h
z=0
f=z
q=z
h:if uint32(n)<=uint32(f){goto i
}
A=int32(*_u8(a,uint32(f+o)))
r=f+1
if uint32(n)<=uint32(r){goto j
}
ag=int32(*_u8(a,uint32(r+o)))
B=ag<<8|A
s=f+2
if uint32(n)<=uint32(s){goto k
}
ah=int32(*_u8(a,uint32(s+o)))
C=ah<<16|B
t=f+3
if uint32(n)<=uint32(t){goto l
}
ai=int32(*_u8(a,uint32(t+o)))
i=f+4
j=ai<<24|C
a: *_i32(a,uint32(b- -64+q))=j
D=q+4
if D!=56{f=i
q=D
goto h
}
if l2!=56{goto m
}
R=b- -64
Fn18324(m,l0,R,24213232)
a=m.M
Fn18324(m,l0,l0,24213360)
a=m.M
Fn18832(m,R,56)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
d:m.G0=b+128
return
e:g=0
*_i64(a,uint32(l0)+48)=g
*_i64(a,uint32(l0)+40)=g
*_i64(a,uint32(l0)+32)=g
*_i64(a,uint32(l0)+24)=g
*_i64(a,uint32(l0)+16)=g
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(l0))=g
goto d
f:h=y
goto g
i:i=f
j=0
goto a
j:i=r
j=A
goto a
k:i=s
j=B
goto a
l:i=t
j=C
goto a
m:if h!=0{goto n
}
o:aQ= *_i64(a,uint32(b)+112)
*_i64(a,uint32(l0)+48)=aQ
aR= *_i64(a,uint32(b)+104)
*_i64(a,uint32(l0)+40)=aR
aS= *_i64(a,uint32(b)+96)
*_i64(a,uint32(l0)+32)=aS
aT= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l0)+24)=aT
aU= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l0)+16)=aU
aV= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l0)+8)=aV
aW= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0))=aW
Fn18832(m,b- -64,56)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
Fn18832(m,b,56)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
goto d
n:u=h
p:E=b- -64
Fn18324(m,E,E,24213360)
a=m.M
p=l1-56+u
F=0
e=F
v=F
q:if 55<uint32(e){goto r
}
G=e+1
H=int32(*_u8(a,uint32(e+p)))
if e==55{goto s
}
I=e+2
aj=int32(*_u8(a,uint32(G+p)))
J=aj<<8|H
if e==54{goto t
}
K=e+3
ak=int32(*_u8(a,uint32(I+p)))
L=ak<<16|J
if e==53{goto u
}
al=int32(*_u8(a,uint32(K+p)))
k=e+4
l=al<<24|L
b: *_i32(a,uint32(b+v))=l
N=v+4
if N!=56{e=k
v=N
goto q
}
Fn18324(m,b,b,24213232)
a=m.M
Fn18324(m,b,b,24213360)
a=m.M
c=b- -64
O= *_i32(a,uint32(c))
am= *_i32(a,uint32(b))
P=O+am
*_i32(a,uint32(c))=P
aq=int64(*_u32(a,uint32(b)+4))
ar=int64(*_u32(a,uint32(c)+4))
S=aq+(ar+base.I64_extend_i32_u(base.B2i32(uint32(P)<uint32(O))))
*_u32(a,uint32(c)+4)=uint32(S)
as=int64(*_u32(a,uint32(b)+8))
at=int64(*_u32(a,uint32(c)+8))
d=32
T=as+(at+int64(uint64(S)>>(uint(d)%64)))
*_u32(a,uint32(c)+8)=uint32(T)
au=int64(*_u32(a,uint32(b)+12))
av=int64(*_u32(a,uint32(c)+12))
U=au+(av+int64(uint64(T)>>(uint(d)%64)))
*_u32(a,uint32(c)+12)=uint32(U)
aw=int64(*_u32(a,uint32(b)+16))
ax=int64(*_u32(a,uint32(c)+16))
V=aw+(ax+int64(uint64(U)>>(uint(d)%64)))
*_u32(a,uint32(c)+16)=uint32(V)
ay=int64(*_u32(a,uint32(b)+20))
az=int64(*_u32(a,uint32(c)+20))
W=ay+(az+int64(uint64(V)>>(uint(d)%64)))
*_u32(a,uint32(c)+20)=uint32(W)
aA=int64(*_u32(a,uint32(b)+24))
aB=int64(*_u32(a,uint32(c)+24))
X=aA+(aB+int64(uint64(W)>>(uint(d)%64)))
*_u32(a,uint32(c)+24)=uint32(X)
aC=int64(*_u32(a,uint32(b)+28))
aD=int64(*_u32(a,uint32(c)+28))
Y=aC+(aD+int64(uint64(X)>>(uint(d)%64)))
*_u32(a,uint32(c)+28)=uint32(Y)
aE=int64(*_u32(a,uint32(b)+32))
aF=int64(*_u32(a,uint32(c)+32))
Z=aE+(aF+int64(uint64(Y)>>(uint(d)%64)))
*_u32(a,uint32(c)+32)=uint32(Z)
aG=int64(*_u32(a,uint32(b)+36))
aH=int64(*_u32(a,uint32(c)+36))
aa=aG+(aH+int64(uint64(Z)>>(uint(d)%64)))
*_u32(a,uint32(c)+36)=uint32(aa)
aI=int64(*_u32(a,uint32(b)+40))
aJ=int64(*_u32(a,uint32(c)+40))
ab=aI+(aJ+int64(uint64(aa)>>(uint(d)%64)))
*_u32(a,uint32(c)+40)=uint32(ab)
aK=int64(*_u32(a,uint32(b)+44))
aL=int64(*_u32(a,uint32(c)+44))
ac=aK+(aL+int64(uint64(ab)>>(uint(d)%64)))
*_u32(a,uint32(c)+44)=uint32(ac)
aM=int64(*_u32(a,uint32(b)+48))
aN=int64(*_u32(a,uint32(c)+48))
ad=aM+(aN+int64(uint64(ac)>>(uint(d)%64)))
*_u32(a,uint32(c)+48)=uint32(ad)
aO=int64(*_u32(a,uint32(b)+52))
aP=int64(*_u32(a,uint32(c)+52))
ae=aO+(aP+int64(uint64(ad)>>(uint(d)%64)))
*_u32(a,uint32(c)+52)=uint32(ae)
Fn18325(m,c,c,24213424,base.I32_wrap_i64(int64(uint64(ae)>>(uint(d)%64))))
a=m.M
Q=u-56
if Q!=0{u=Q
goto p
}
goto o
r:k=e
l=0
goto b
s:k=G
l=H
goto b
t:k=I
l=J
goto b
u:k=K
l=L
goto b
c:return
}
func Fn18482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var E,b,l,F,G,H,I,J,n,K,i,L,N,O,o,P int32
var Q,e,R,S,p,T,q,U,V,r,W,w,X,Y,x,y int32
var Z,aa,s,ab,t,z,ac,A,ad,f,ae,af,B,g,ag,j int32
var ah,k,h,ai,C,aj,u,ak,al,am,an,ao,ap,aq,ar,c int32
var d,as,at,v int32
var au,av,aw,ax,ay,az,D,aA,aB int64
E=m.G0
b=E-256
m.G0=b
l=Fn18080(m,l5)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l3==0{goto c
}
G= *_i32(a,uint32(l3))
if G!=16{goto c
}
H= *_i32(a,uint32(l3)+4)
if H!=0{goto f
}
c:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9121275,48,8430015)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
Fn17930(m,6,114,n,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
v=n
d:m.G0=b+256
return v
a:return 0
f:i=Fn17040(m,24237788,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if i==0{goto g
}
if l4==0{goto h
}
Q= *_i32(a,uint32(l4)+12)
e=Q
i:if 17<=uint32(e){goto j
}
q= *_i32(a,uint32(l4)+8)
if 65<=uint32(q){goto k
}
w= *_i32(a,uint32(i)+4)
if w!=0{goto l
}
x=1
m: *_i32(a,uint32(b)+108)=x
y= *_i32(a,uint32(i))
Z= *_i32(a,uint32(y))
aa= *_i32(a,uint32(y)+8)
s=0
if l1==s{t=s
goto e
}
if l2!= -1{t=l2
goto e
}
ab=Fn37997(m,l1)
a=m.M
t=ab
e:z=Fn18082(m,l5)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if z<=0{goto n
}
A=Fn18405(m,l7,9419688,l8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=Fn18401(m,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn18407(m,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if f==0{goto o
}
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=t
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=8547355
g=b+192
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=Z
*_i32(a,uint32(g)+8)=aa
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8498039
ag= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+36)=ag
au= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+28)=au
av= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+20)=av
j=b+192
*_i64(a,uint32(j)+12)= -4294967292
*_i32(a,uint32(j)+8)=b+108
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=8658652
ah= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+56)=ah
aw= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+48)=aw
ax= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+40)=ax
k=0
h=b+192
if l==k{C=k
goto p
}
ai=Fn37997(m,l)
a=m.M
C=ai
p: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=C
*_i32(a,uint32(h)+8)=l
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8464842
aj= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+76)=aj
ay= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+68)=ay
az= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+60)=az
u=b+192
*_i32(a,uint32(u)+16)=0
D=0
*_i64(a,uint32(u)+8)=D
*_i64(a,uint32(u))=D
ak= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+96)=ak
aA= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+88)=aA
aB= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+80)=aB
al=Fn18403(m,f,b+192,z,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=1{c=k
d=f
goto b
}
if q!=0{goto q
}
r:if e!=0{goto s
}
t:an=Fn18031(m,l0,l4,b+128,b+112,l6)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{c=k
d=f
goto b
}
Fn18832(m,b+192,64)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn18832(m,b+128,64)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18832(m,b+112,16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=1
d=f
b:Fn18402(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn18480(m,i)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
v=c
goto d
g:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121275,54,8430015)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
Fn17930(m,6,114,o,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=o
goto d
h:e=0
goto i
j:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9121275,60,8430015)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p=0
Fn17930(m,6,194,p,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=p
d=0
goto b
k:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121275,65,8430015)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=0
Fn17930(m,6,130,r,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=r
d=0
goto b
l:X=Fn17001(m,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=X
goto m
n:c=s
d=0
goto b
o:B=0
c=B
d=B
goto b
q:base.MemoryCopy(m,b+128,b+192,q)
goto r
s:base.MemoryCopy(m,b+112,b-e+208,e)
goto t
}
func Fn19623(m*base.Module,l0 int32)int32{a:=m.M
var o,T,a0,U,a1,V,a2,a3,W,a4,a5,a6,X,a7,Y,d int32
var e,p,b,A,v,a8,a9,ba,c,B,j,w,bb,bc,bd,f int32
var be,Z,aa,bf,bg,q,r,bh,ab,ac,bi,bj,l,u,bk,ad int32
var C,bl,ae,af,ag,ah,bm,ai,D,bn,aj,ak,al,am,bo,an int32
var E,bp,ao,ap,aq,ar,bq,as,F,br,at,au,av,aw,bs,bt int32
var ax,bu,ay,bv,k,bw,bx,by,bz,G,bA,bB,az,bC,s,bD int32
var bE,bF,aA,bG,bH,aB,H,bI,aC,aD,aE,aF,bJ,x,bK,bL int32
var bM,bN,bO,aG,aH,bP,bQ,aI,bR,n,y,bS,aJ,aK,aL,aM int32
var aN,bT,I,aO,bU,aP,J,K,aQ,bV,aR,L,N,z,bW,bX int32
var bY,t,bZ,aS,aT,aU,b0,aV,O,b1,aW,aX,aY,aZ,b2,b3 int32
var P,Q,R,g,h,i,b4,b5,S int32
o=0
T=1
if l0==o{S=T
goto c
}
a0= *_i32(a,uint32(l0))
switch a0{case 0:S=T
goto c
case 1:goto p
default:}
q:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9132601,368,8872350)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
W=0
Fn17930(m,34,116,W,W)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return 0
c:return S
r:a5= *_i32(a,uint32(l0)+4)
Fn19455(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
X= *_i32(a,uint32(l0)+4)
if X==0{goto s
}
a7= *_i32(a,uint32(X))
Y=a7
t:if 2<=Y{goto u
}
J=o
K=o
v:aQ= *_i32(a,uint32(l0)+4)
if aQ==0{goto w
}
bV= *_i32(a,uint32(aQ))
aR=bV
x:L= *_i32(a,uint32(l0)+4)
N=aR-1
z=0
if L==z{t=z
goto d
}
if N<0{t=z
goto d
}
bW= *_i32(a,uint32(L))
if bW<=N{t=z
goto d
}
bX= *_i32(a,uint32(L)+4)
bY= *_i32(a,uint32(bX+N<<2))
t=bY
d:if t==0{goto h
}
bZ= *_i32(a,uint32(t))
if bZ!=1{goto h
}
aS= *_i32(a,uint32(t)+4)
aT= *_i32(a,uint32(aS))
aU= *_i32(a,uint32(aS)+4)
b0= *_i32(a,uint32(aT)+4)
aV=256
O=b0&aV
b1= *_i32(a,uint32(aU)+4)
if O!=b1&aV{goto y
}
aX=Fn17056(m,aT,aU)
a=m.M
if O!=0{goto z
}
aY=aX
A:aZ=aY
B:if 0<aZ{P=J
Q=0
R=K
goto i
}
h:b2=Fn19622(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
P=J
Q=b2
R=K
i:g=Q
h=R
i=P
b:Fn17052(m,i)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17307(m,h)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
S=g
goto c
p:U= *_i32(a,uint32(l0)+4)
if U==0{goto C
}
a1= *_i32(a,uint32(U))
V=a1
D:if V!=0{goto r
}
goto q
C:V= -1
goto D
a:return 0
s:Y= -1
goto t
u:d=0
e=o
p=o
b=o
E:A= *_i32(a,uint32(l0)+4)
v=0
if A==v{c=v
goto e
}
if p<0{c=v
goto e
}
a8= *_i32(a,uint32(A))
if a8<=p{c=v
goto e
}
a9= *_i32(a,uint32(A)+4)
ba= *_i32(a,uint32(a9+p<<2))
c=ba
e:B= *_i32(a,uint32(l0)+4)
j=p+1
w=0
if B==w{f=w
goto f
}
if j<0{f=w
goto f
}
bb= *_i32(a,uint32(B))
if bb<=j{f=w
goto f
}
bc= *_i32(a,uint32(B)+4)
bd= *_i32(a,uint32(bc+j<<2))
f=bd
f:if c==0{g=d
h=e
i=b
goto b
}
be= *_i32(a,uint32(c))
switch be{case 0:goto F
case 1:goto G
default:g=d
h=e
i=b
goto b
}
H:J=s
K=k
goto v
j:if f==0{g=d
h=e
i=b
goto b
}
bh= *_i32(a,uint32(f))
switch bh{case 0:goto I
case 1:goto J
default:g=d
h=e
i=b
goto b
}
G:aa= *_i32(a,uint32(c)+4)
bf= *_i32(a,uint32(aa)+4)
bg= *_i32(a,uint32(aa))
q=bf
r=bg
goto j
F:Z= *_i32(a,uint32(c)+4)
q=Z
r=Z
goto j
k:bk= *_i32(a,uint32(r)+4)
ad=256
C=bk&ad
bl= *_i32(a,uint32(l)+4)
if C!=bl&ad{goto K
}
af=Fn17056(m,r,l)
a=m.M
if C!=0{goto L
}
ag=af
M:ah=ag
N:if 0<ah{g=d
h=e
i=b
goto b
}
bm= *_i32(a,uint32(r)+4)
ai=256
D=bm&ai
bn= *_i32(a,uint32(q)+4)
if D!=bn&ai{goto O
}
ak=Fn17056(m,r,q)
a=m.M
if D!=0{goto P
}
al=ak
Q:am=al
R:if 0<am{g=d
h=e
i=b
goto b
}
bo= *_i32(a,uint32(l)+4)
an=256
E=bo&an
bp= *_i32(a,uint32(u)+4)
if E!=bp&an{goto S
}
ap=Fn17056(m,l,u)
a=m.M
if E!=0{goto T
}
aq=ap
U:ar=aq
V:if 0<ar{g=d
h=e
i=b
goto b
}
bq= *_i32(a,uint32(q)+4)
as=256
F=bq&as
br= *_i32(a,uint32(l)+4)
if F!=br&as{goto W
}
au=Fn17056(m,q,l)
a=m.M
if F!=0{goto X
}
av=au
Y:aw=av
Z:if 0<=aw{goto aa
}
if e!=0{k=e
goto l
}
ay=Fn17308(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ay!=0{k=ay
goto l
}
G=0
m:Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9132601,414,8872350)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
az=0
Fn17930(m,34,524291,az,az)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
g=d
h=G
i=b
goto b
J:ac= *_i32(a,uint32(f)+4)
bi= *_i32(a,uint32(ac)+4)
bj= *_i32(a,uint32(ac))
l=bj
u=bi
goto k
I:ab= *_i32(a,uint32(f)+4)
l=ab
u=ab
goto k
K:if C!=0{goto ab
}
ae=1
ac:ah=ae
goto N
ab:ae= -1
goto ac
L:ag=0-af
goto M
O:if D!=0{goto ad
}
aj=1
ae:am=aj
goto R
ad:aj= -1
goto ae
P:al=0-ak
goto Q
S:if E!=0{goto af
}
ao=1
ag:ar=ao
goto V
af:ao= -1
goto ag
T:aq=0-ap
goto U
W:if F!=0{goto ah
}
at=1
ai:aw=at
goto Z
ah:at= -1
goto ai
X:av=0-au
goto Y
aa:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9132601,406,8872350)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ax=0
Fn17930(m,34,116,ax,ax)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g=d
h=e
i=b
goto b
aj:s=Fn17002(m,k,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if s==0{goto ak
}
bH= *_i32(a,uint32(s)+4)
aB=256
H=bH&aB
bI= *_i32(a,uint32(l)+4)
if H!=bI&aB{goto al
}
aD=Fn17056(m,s,l)
a=m.M
if H!=0{goto am
}
aE=aD
an:aF=aE
ao:if aF!=0{goto ap
}
bJ= *_i32(a,uint32(c))
switch bJ{case 0:goto aq
case 1:goto ar
default:}
as:bP= *_i32(a,uint32(f))
switch bP{case 0:aI=f
goto n
case 1:goto at
default:}
au:Fn17094(m,f,24352536)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
n= *_i32(a,uint32(l0)+4)
if n==0{goto g
}
if j<0{goto g
}
y= *_i32(a,uint32(n))
if y<=j{goto g
}
bS= *_i32(a,uint32(n)+4)
aJ=bS+j<<2
if y-1!=j{goto av
}
aM=y
aN=j
aw: *_i32(a,uint32(n))=aN
bT= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=base.B2i32(bT!=0)|base.B2i32(aM<3)
g:I=p
ax:aO= *_i32(a,uint32(l0)+4)
if aO==0{goto ay
}
bU= *_i32(a,uint32(aO))
aP=bU
az:if I<aP-1{e=k
p=I
b=s
goto E
}
goto H
l:bw=Fn17003(m,q,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{G=k
goto m
}
by=Fn17397(m,k,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto aj
}
G=k
goto m
ak:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9132601,420,8872350)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aA=0
Fn17930(m,34,524301,aA,aA)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
g=d
h=k
i=b
goto b
al:if H!=0{goto aA
}
aC=1
aB:aF=aC
goto ao
aA:aC= -1
goto aB
am:aE=0-aD
goto an
ap:I=j
goto ax
o: *_i32(a,uint32(aG)+4)=aH
goto as
ar:bL= *_i32(a,uint32(c)+4)
bM= *_i32(a,uint32(bL)+4)
Fn17052(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(c)+4)
aG=bO
aH=u
goto o
aq:x=Fn18826(m,8,9132601,431)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if x==0{P=s
Q=d
R=k
goto i
}
*_i32(a,uint32(x)+4)=u
*_i32(a,uint32(x))=r
*_i32(a,uint32(c))=1
aG=c
aH=x
goto o
n: *_i32(a,uint32(aI)+4)=0
goto au
at:bQ= *_i32(a,uint32(f)+4)
aI=bQ
goto n
av:aK=(y+(j^ -1))<<2
if aK!=0{goto aC
}
aD:aL= *_i32(a,uint32(n))
aM=aL
aN=aL-1
goto aw
aC:base.MemoryCopy(m,aJ,aJ+4,aK)
goto aD
ay:aP= -1
goto az
w:aR= -1
goto x
y:if O!=0{goto aE
}
aW=1
aF:aZ=aW
goto B
aE:aW= -1
goto aF
z:aY=0-aX
goto A
}
func Fn20648(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,b,Z,aa,j,c,d,C,k,D,e,f,l,g,E,n int32
var F,o,G,p,H,q,I,r,J,s,K,t,L,u,N,v int32
var O,w,P,x,Q,y,R,z,S,A,T,h,i,B,U,V int32
var ab,ac,W,X int32
Y=m.G0
b=Y-16
m.G0=b
Z=Fn18855(m,l1,96,b+8)
a=m.M
aa=m.ExcPending
if aa!=0{return 0
}
if Z!=0{j= -32
for{c=2
d=l0+j
C=32
k= *_i32(a,uint32(d+C))
D=c-k
e=8380420
f=31
l=D&(k-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=l
g= -1
E=l^g
*_i32(a,uint32(b)+12)=E
n= *_i32(a,uint32(d+36))
F=c-n
o=F&(n-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=o
G=o^g
*_i32(a,uint32(b)+12)=G
p= *_i32(a,uint32(d+40))
H=c-p
q=H&(p-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=q
I=q^g
*_i32(a,uint32(b)+12)=I
r= *_i32(a,uint32(d+44))
J=c-r
s=J&(r-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=s
K=s^g
*_i32(a,uint32(b)+12)=K
t= *_i32(a,uint32(d+48))
L=c-t
u=L&(t-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=u
N=u^g
*_i32(a,uint32(b)+12)=N
v= *_i32(a,uint32(d+52))
O=c-v
w=O&(v-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=w
P=w^g
*_i32(a,uint32(b)+12)=P
x= *_i32(a,uint32(d+56))
Q=c-x
y=Q&(x-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=y
R=y^g
*_i32(a,uint32(b)+12)=R
z= *_i32(a,uint32(d+60))
S=c-z
A=S&(z-e)>>(uint(f)%32)
*_i32(a,uint32(b)+12)=A
T=A^g
*_i32(a,uint32(b)+12)=T
h= *_i32(a,uint32(b)+8)
i=8380419
B=3
U=D&E|l&(i-k)|(F&G|o&(i-n))<<(uint(B)%32)|(H&I|q&(i-p))<<6
V=U|((J&K|s&(i-r))<<9|(L&N|u&(1040387-t))<<12|(O&P|w&(122883-v))<<15)
ab=int32(uint32(V)>>8)
*_u8(a,uint32(h)+1)=uint8(ab)
*_u8(a,uint32(h))=uint8(U)
*_i32(a,uint32(b)+8)=h+B
ac=int32(uint32((Q&R|y&(8195-x))<<18|(S&T|A&(B-z))<<21|V)>>16)
*_u8(a,uint32(h)+2)=uint8(ac)
W=j+C
if uint32(W)<992{j=W
continue
}
break
break
}
X=1
}else{X=0
}
m.G0=b+16
return X
}
func Fn22225(m*base.Module,l0 int32)int32{a:=m.M
var S,T,U,c,v,V,d,n,w,W,X,Y,x,Z,aa,y int32
var ab,ac,ad,o,ae,af,ag,ah,z,A,B,C,g,D,ai,aj int32
var p,E,F,ak,al,am,G,q,H,an,h,i,b,I,ao,ap int32
var aq,ar,as,r,at,au,av,aw,J,s,e,ax,ay,f,az,K int32
var aA,aB,k,l,aC,L,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var j,N,aN,aO,aP,O,t,P,aQ,aR,aS,Q,R,u int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int64
_,_,_,_=X,ae,aI,aM
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
c=U-288
m.G0=c
v=Fn19296(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if v==0{goto d
}
d=v
n=3
l:if n<=0{goto d
}
w=Fn19299(m,l0,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn17932(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[153]))
if x==0{goto m
}
ac=m.T0[x].(func(*base.Module,int32)int32)(m,8405822)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
o=ac
n:ae=Fn17933(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if o!=0{goto o
}
if 256<uint32(d){A=29
goto f
}
z=Fn37754(m,w,d)
a=m.M
if z!=0{A=z
goto f
}
B=0
p:C=B
q:if C!=0{goto r
}
g=d
s:if 0<g{goto t
}
aj= *(*int32)(unsafe.Add(a,_consts[97]))
if aj!=27{goto d
}
p=d
E=n-1
u:if p!=0{d=p
n=E
goto l
}
d:F= *_i32(a,uint32(l0)+28)
ak= *_i32(a,uint32(l0)+32)
if uint32(ak)<=uint32(F){goto v
}
q=0
w:if q!=0{u=q
goto g
}
H=Fn19296(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if H==0{goto h
}
h=H
i=0
x:b=i*40
I= *_i32(a,uint32(b)+uint32(_consts[154]))
if I== -1{goto c
}
ao=Fn14066(m,I,c+144)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto c
}
aT= *_i64(a,uint32(b)+uint32(_consts[155]))
aU= *_i64(a,uint32(c)+144)
if aT!=aU{goto c
}
aV= *_i64(a,uint32(b)+uint32(_consts[156]))
aW= *_i64(a,uint32(c)+152)
if aV!=aW{goto c
}
aq= *_i32(a,uint32(c)+168)
ar= *_i32(a,uint32(b)+uint32(_consts[157]))
if 512<=uint32(aq^ar){goto c
}
aX= *_i64(a,uint32(b)+uint32(_consts[158]))
aY= *_i64(a,uint32(c)+184)
if aX==aY{goto y
}
c:as= *_i32(a,uint32(i<<2)+uint32(_consts[159]))
r=Fn14064(m,as,67108864,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[154]))=r
if r== -1{j=h
goto e
}
au=Fn14066(m,r,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{goto z
}
aZ= *_i64(a,uint32(c))
*_i64(a,uint32(b)+uint32(_consts[155]))=aZ
a0= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+uint32(_consts[156]))=a0
aw= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+uint32(_consts[157]))=aw
a1= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+uint32(_consts[158]))=a1
y:J= *_i32(a,uint32(b)+uint32(_consts[154]))
if J== -1{j=h
goto e
}
s=2
e=h
A:ax=Fn19299(m,l0,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f=Fn14034(m,J,ax,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<f{goto B
}
if f==0{k=s
l=e
goto i
}
aB= *(*int32)(unsafe.Add(a,_consts[97]))
if aB!=27{goto j
}
k=s
l=e
i:if l!=0{goto C
}
D:if f<0{goto j
}
aC= *(*int32)(unsafe.Add(a,_consts[160]))
if aC!=0{goto E
}
j:L= *_i32(a,uint32(b)+uint32(_consts[154]))
if L== -1{goto b
}
aD=Fn14066(m,L,c+144)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto b
}
a2= *_i64(a,uint32(b)+uint32(_consts[155]))
a3= *_i64(a,uint32(c)+144)
if a2!=a3{goto b
}
a4= *_i64(a,uint32(b)+uint32(_consts[156]))
a5= *_i64(a,uint32(c)+152)
if a4!=a5{goto b
}
aF= *_i32(a,uint32(c)+168)
aG= *_i32(a,uint32(b)+uint32(_consts[157]))
if 512<=uint32(aF^aG){goto b
}
a6= *_i64(a,uint32(b)+uint32(_consts[158]))
a7= *_i64(a,uint32(c)+184)
if a6!=a7{goto b
}
aH= *_i32(a,uint32(b)+uint32(_consts[154]))
aI=Fn14042(m,aH)
a=m.M
b: *_i32(a,uint32(b)+uint32(_consts[154]))= -1
E:aJ=Fn19296(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j=aJ
e:if j==0{goto h
}
if uint32(i)<3{h=j
i=i+1
goto x
}
h:N= *_i32(a,uint32(l0)+28)
aN= *_i32(a,uint32(l0)+32)
if uint32(aN)<=uint32(N){goto F
}
t=0
G:if t!=0{u=t
goto g
}
P= *_i32(a,uint32(l0)+28)
aQ= *_i32(a,uint32(l0)+32)
if uint32(aQ)<=uint32(P){goto H
}
R=0
I:u=R
g:m.G0=c+288
return u
k:base.Wasm_trap_unreachable()
for{}
a:return 0
m:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9133838,325,8688062)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
y=0
Fn17930(m,37,108,y,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
o=0
goto n
o:ag=m.T0[o].(func(*base.Module,int32,int32)int32)(m,w,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
C=ag
goto q
f: *(*int32)(unsafe.Add(a,_consts[97]))=A
B= -1
goto p
r:g= -1
goto s
t:D=3
Fn19300(m,l0,g,g<<(uint(D)%32))
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
p=d-g
E=D
goto u
v:al= *_i32(a,uint32(l0)+4)
am= *_i32(a,uint32(l0)+16)
if uint32(am)<=uint32(al){goto J
}
G=0
K:q=G
goto w
J:G=F
goto K
z:aL= *_i32(a,uint32(b)+uint32(_consts[154]))
aM=Fn14042(m,aL)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[154]))= -1
j=h
goto e
B:K=3
Fn19300(m,l0,f,f<<(uint(K)%32))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
k=K
l=e-f
goto i
C:if 0<k{s=k-1
e=l
goto A
}
goto D
F:aO= *_i32(a,uint32(l0)+4)
aP= *_i32(a,uint32(l0)+16)
if uint32(aP)<=uint32(aO){goto L
}
O=0
M:t=O
goto G
L:O=N
goto M
H:aR= *_i32(a,uint32(l0)+4)
aS= *_i32(a,uint32(l0)+16)
if uint32(aS)<=uint32(aR){goto N
}
Q=0
O:R=Q
goto I
N:Q=P
goto O
}
func Fn23081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,b,w,ag,x,h,ah,ai,aj,ak,al,y,am,an,z int32
var A,k,B,C,D,ao,i,E,l,F,G,H,I,n,ap,J int32
var aq,ar,K,L,N,O,P,Q,R,j,as,at,o,p,q,S int32
var au,av,T,U,r,V,aw,W,ax,ay,X,Y,s,az,e,t int32
var aA,Z,u,aa,ab,aB,ac,v,ad,g,ae,aC,aD,aE,aF,aG int32
var aH,af,d int32
c=0
if l1==c{d=c
goto a
}
f= *_i32(a,uint32(l0))
b=l1
b:w=int32(*_u8(a,uint32(b)))
if w==176{goto k
}
x=w
l:h=x&255
if uint32(h)<=167{goto m
}
switch h-168{case 0:goto c
default:case 2:goto n
case 4:goto o
case 5:goto g
case 9:goto h
}
d:Y= *_i32(a,uint32(b)+4)
if Y&512==0{d=c
goto a
}
s= *_i32(a,uint32(b)+12)
if s!=0{goto p
}
q:e= *_i32(a,uint32(b)+16)
if Y&4096!=0{goto r
}
t= *_i32(a,uint32(b)+20)
if t==0{goto s
}
aA=int32(*_u8(a,uint32(f)+87))
if aA!=0{goto t
}
Z= *_i32(a,uint32(t))
if Z<=0{goto u
}
u=t+8
aa=Z
v:ab= *_i32(a,uint32(u))
aB=int32(*_u8(a,uint32(ab)+5))
if aB&2!=0{v=ab
goto i
}
ac=aa-1
if ac!=0{u=u+16
aa=ac
goto v
}
if e!=0{b=e
goto b
}
d=c
a:return d
e:ae=0
if g==ae{d=ae
goto a
}
aC= *_i32(a,uint32(g)+12)
if aC!=0{goto w
}
aD= *_i32(a,uint32(l0))
aE=int32(*_u8(a,uint32(aD)+84))
aF= *_i32(a,uint32(g))
aG=Fn23414(m,l0,aE,g,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto x
}
if aG!=0{goto y
}
af=0
z:d=af
goto a
A:ad=20
g=V+ap*ad-ad
goto e
h:ay= *_i32(a,uint32(b)+20)
X= *_i32(a,uint32(ay)+8)
if X!=0{b=X
goto b
}
d=c
goto a
o:ax=int32(*_u8(a,uint32(b)+1))
if ax!=88{goto d
}
goto h
g:W= *_i32(a,uint32(b)+12)
if W!=0{b=W
goto b
}
d=c
goto a
c:y=int32(*_i16(a,uint32(b)+32))
if y<0{d=c
goto a
}
am= *_i32(a,uint32(b)+44)
an= *_i32(a,uint32(am)+4)
z=an+y*12
A=int32(*_u16(a,uint32(z)+10))
if A&512!=0{goto B
}
aw= *_i32(a,uint32(f)+8)
g=aw
goto e
k:ag=int32(*_u8(a,uint32(b)+2))
x=ag
goto l
m:if h==36{goto g
}
if h==78{goto c
}
if h!=114{goto d
}
ah=int32(*_u8(a,uint32(f)+84))
ai= *_i32(a,uint32(b)+8)
aj=Fn23414(m,l0,ah,0,ai)
a=m.M
ak=m.ExcPending
if ak==0{g=aj
goto e
}
x:return 0
n:al= *_i32(a,uint32(b)+44)
if al==0{goto d
}
goto c
B:k= *_i32(a,uint32(z))
B=Fn37997(m,k)
a=m.M
C=B+k
if A&4!=0{goto C
}
i=C
D:E=int32(*_u8(a,uint32(i)+1))
if E==0{goto E
}
l=i+2
F=E
G=c
F:H=(G+F&223)* -1640531535
I=int32(*_u8(a,uint32(l)))
if I!=0{l=l+1
F=I
G=H
goto F
}
n=H
G:ap=int32(*_u8(a,uint32(f)+84))
J= *_i32(a,uint32(f)+444)
if J!=0{goto H
}
L=f+436
N=f+440
I:O=28167332
P= *_i32(a,uint32(L))
if P==0{r=O
goto f
}
Q=N
R=P
J:j= *_i32(a,uint32(Q))
as= *_i32(a,uint32(j)+16)
if n!=as{goto j
}
at= *_i32(a,uint32(j)+12)
o=i+1
p=at
K:q=int32(*_u8(a,uint32(p)))
S=int32(*_u8(a,uint32(o)))
if q==S{goto L
}
au=int32(*_u8(a,uint32(q)+uint32(_consts[161])))
av=int32(*_u8(a,uint32(S)+uint32(_consts[161])))
if au!=av{goto j
}
M:T=1
o=o+T
p=p+T
goto K
C:D=1
ao=Fn37997(m,C+D)
a=m.M
i=ao+k+B+D
goto D
E:n=c
goto G
H:aq= *_i32(a,uint32(f)+432)
ar=base.I32_rem_u_s(n,aq)
K=J+ar<<3
L=K
N=K+4
goto I
f:V= *_i32(a,uint32(r)+8)
if V!=0{goto A
}
return 0
N:r=O
goto f
j:U=R-1
if U!=0{Q=j
R=U
goto J
}
goto N
L:if q!=0{goto M
}
r=j
goto f
i:if v!=0{b=v
goto b
}
d=c
goto a
p:az=int32(*_u8(a,uint32(s)+5))
if az&2!=0{v=s
goto i
}
goto q
r:if e!=0{b=e
goto b
}
d=c
goto a
s:if e!=0{b=e
goto b
}
d=c
goto a
t:if e!=0{b=e
goto b
}
d=c
goto a
u:if e!=0{b=e
goto b
}
d=c
goto a
w:return g
y:af=g
goto z
}
func Fn23139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var P,Q,g,d,r,c,h,s,i,f,k,t,R,u,v,w int32
var x,S,y,T,U,z,V,W,X,A,B,Y,Z,aa,ab,C int32
var l,n,D,ac,e,ad,ae,E,o,af,ag,ah,F,p,ai,aj int32
var G,H,ak,I,q,al,J,j,am,an,K,ao,ap,aq,ar,as int32
var L,N,O,b int32
P=m.G0
Q=m.G4
if P-Q<65536{goto f
}
g=m.G0
d=g+ -64
m.G0=d
r=5130
c= *_i32(a,uint32(l0)+36)
if c==0{b=r
goto a
}
h= *_i32(a,uint32(c))
if h==0{b=r
goto a
}
s=1
i=l1+l2
f=int32(int64(s<<(uint(i)%32))+int64(int32(-1)<<(uint(l1)%32)))
k=h+36
if l3&s!=0{goto g
}
h:u=0
switch l3-6{case 0:goto i
default:b=u
case 4:goto j
}
a:m.G0=d- -64
return b
f:base.Wasm_trap_unreachable()
for{}
c:j=0
am= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(am)+40)
K= *_i32(a,uint32(an)+12)
if K<j{goto d
}
*_i32(a,uint32(d)+32)=1
*_i64(a,uint32(d)+48)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(d)+40)=base.I64_extend_i32_s(l1+120)
*_i32(a,uint32(d))=g+ -32
ao= *(*int32)(unsafe.Add(a,_consts[162]))
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,K,8,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap!= -1{goto d
}
b=5
goto a
k:I=l1
q=l1<<2+h+36
l:al= *_i32(a,uint32(q))
if al==0{goto m
}
b=5
goto a
i:C=int32(*_u16(a,uint32(c)+10))
if f&C!=0{b=u
goto a
}
l=k+l1<<2
n= *_i32(a,uint32(l))
if n<0{goto n
}
if n==0{goto o
}
G=C
H=n
p: *_i32(a,uint32(l))=H+1
ak=G|f
*_u16(a,uint32(c)+10)=uint16(ak)
b=0
goto a
q:if l3&4==0{goto e
}
v=2
w=k+l1<<(uint(v)%32)
x= *_i32(a,uint32(w))
if x<v{goto e
}
*_i32(a,uint32(w))=x-1
S=t&(f^ -1)
*_u16(a,uint32(c)+10)=uint16(S)
b=0
goto a
g:t=int32(*_u16(a,uint32(c)+10))
R=int32(*_u16(a,uint32(c)+12))
if f&(t|R)!=0{goto q
}
goto h
j:if l2<=0{goto c
}
goto k
e:y=0
T= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(T)+40)
z= *_i32(a,uint32(U)+12)
if z<y{goto r
}
*_i32(a,uint32(d)+32)=2
*_i64(a,uint32(d)+48)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(d)+40)=base.I64_extend_i32_s(l1+120)
*_i32(a,uint32(d)+16)=g+ -32
V= *(*int32)(unsafe.Add(a,_consts[162]))
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,z,8,g+-48)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W== -1{b=5
goto a
}
r:A=l2<<2
if A!=0{goto s
}
t:B=f^ -1
Y=int32(*_u16(a,uint32(c)+10))
Z=B&Y
*_u16(a,uint32(c)+10)=uint16(Z)
aa=int32(*_u16(a,uint32(c)+12))
ab=aa&B
*_u16(a,uint32(c)+12)=uint16(ab)
b=y
goto a
b:return 0
s:base.MemoryFill(m,k+l1<<2,int32(0),A)
goto t
n:b=5
goto a
o:D=0
ac=m.G0
e=ac-48
m.G0=e
ad= *_i32(a,uint32(l0)+8)
ae= *_i32(a,uint32(ad)+40)
E= *_i32(a,uint32(ae)+12)
if D<=E{goto u
}
p=D
v:m.G0=e+48
if p!=0{b=p
goto a
}
ai= *_i32(a,uint32(l))
aj=int32(*_u16(a,uint32(c)+10))
G=aj
H=ai
goto p
u:o=0
*_u16(a,uint32(e)+16)=uint16(o)
*_i64(a,uint32(e)+32)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(e)+24)=base.I64_extend_i32_s(l1+120)
*_i32(a,uint32(e))=e+16
*_u16(a,uint32(e)+18)=uint16(o)
af= *(*int32)(unsafe.Add(a,_consts[162]))
ag=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,E,8,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag== -1{goto w
}
F=o
x:p=F
goto v
w:F=5
goto x
m:J=I+1
if J<i{I=J
q=q+4
goto l
}
goto c
d:ar=int32(*_u16(a,uint32(c)+12))
as=ar|f
*_u16(a,uint32(c)+12)=uint16(as)
if l2<=0{b=j
goto a
}
L=l1+1
if L<i{goto y
}
N=L
z:O=(N-l1)<<2
if O==0{b=j
goto a
}
base.MemoryFill(m,h+l1<<2+36,int32(255),O)
b=j
goto a
y:N=i
goto z
}
func Fn23442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,ah,b,k,l,n,ai,z,aj,d,o,A,B,C,ak,D int32
var e,E,al,am,F,G,H,p,q,r,s,an,I,ao,f,t int32
var J,K,L,ap,N,g,O,aq,ar,P,Q,as,R,S,u,v int32
var w,at,T,au,h,x,U,V,W,av,X,i,Y,aw,ax,Z int32
var aa,ay,ab,ac,y,c,ad,ae,af,az,ag int32
j=0
ah=m.G0
b=ah-32
m.G0=b
if l1==j{c=j
goto a
}
k= *_i32(a,uint32(l1)+4)
l=j
j:n=l*3
ai=int32(*_u8(a,uint32(n)+uint32(_consts[163])))
if k!=ai{goto e
}
z= *_i32(a,uint32(l1))
if z==0{goto e
}
if k==0{goto b
}
aj=int32(*_u8(a,uint32(n)+uint32(_consts[164])))
d=aj+24582560
o=z
A=k+1
k:B=int32(*_u8(a,uint32(o)))
if B!=0{goto l
}
al=int32(*_u8(a,uint32(d)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[161])))
F=0
G=am
m:if F==G{goto b
}
e:H=l+1
if H!=7{l=H
goto j
}
y=0
f:c=y|128
a:if c&56==32{goto g
}
ad=33
if c&ad==ad{goto g
}
if c&128==0{ag=c
goto n
}
g: *_i32(a,uint32(b+16))=l3
*_i32(a,uint32(b))=l1
if l3!=0{goto o
}
ae=9718122
p: *_i32(a,uint32(b)+12)=ae
*_i32(a,uint32(b)+8)=l2
if l2!=0{goto q
}
af=9718122
r: *_i32(a,uint32(b)+4)=af
Fn22913(m,l0,9198152,b)
a=m.M
az=m.ExcPending
if az!=0{goto s
}
ag=1
n:m.G0=b+32
return ag
b:p=int32(*_u8(a,uint32(n)+uint32(_consts[165])))
if l2==0{c=p
goto a
}
q= *_i32(a,uint32(l2)+4)
r=0
t:s=r*3
an=int32(*_u8(a,uint32(s)+uint32(_consts[163])))
if q!=an{goto c
}
I= *_i32(a,uint32(l2))
if I==0{goto c
}
if q==0{goto h
}
ao=int32(*_u8(a,uint32(s)+uint32(_consts[164])))
f=ao+24582560
t=I
J=q+1
u:K=int32(*_u8(a,uint32(t)))
if K!=0{goto v
}
aq=int32(*_u8(a,uint32(f)))
ar=int32(*_u8(a,uint32(aq)+uint32(_consts[161])))
P=0
Q=ar
w:if P!=Q{goto c
}
h:as=int32(*_u8(a,uint32(s)+uint32(_consts[165])))
R=p|as
S=R&255
if l3==0{c=S
goto a
}
u= *_i32(a,uint32(l3)+4)
v=0
x:w=v*3
at=int32(*_u8(a,uint32(w)+uint32(_consts[163])))
if u!=at{goto d
}
T= *_i32(a,uint32(l3))
if T==0{goto d
}
if u==0{goto i
}
au=int32(*_u8(a,uint32(w)+uint32(_consts[164])))
h=au+24582560
x=T
U=u+1
y:V=int32(*_u8(a,uint32(x)))
if V!=0{goto z
}
aw=int32(*_u8(a,uint32(h)))
ax=int32(*_u8(a,uint32(aw)+uint32(_consts[161])))
Z=0
aa=ax
A:if Z!=aa{goto d
}
i:ay=int32(*_u8(a,uint32(w)+uint32(_consts[165])))
c=ay|R&255
goto a
l:C=int32(*_u8(a,uint32(B)+uint32(_consts[161])))
ak=int32(*_u8(a,uint32(d)))
D=int32(*_u8(a,uint32(ak)+uint32(_consts[161])))
if C!=D{F=C
G=D
goto m
}
e=1
E=A-e
if uint32(e)<uint32(E){d=d+e
o=o+e
A=E
goto k
}
goto b
B:y=p
goto f
c:ac=r+1
if ac!=7{r=ac
goto t
}
goto B
v:L=int32(*_u8(a,uint32(K)+uint32(_consts[161])))
ap=int32(*_u8(a,uint32(f)))
N=int32(*_u8(a,uint32(ap)+uint32(_consts[161])))
if L!=N{P=L
Q=N
goto w
}
g=1
O=J-g
if uint32(g)<uint32(O){f=f+g
t=t+g
J=O
goto u
}
goto h
C:y=S
goto f
d:ab=v+1
if ab!=7{v=ab
goto x
}
goto C
z:W=int32(*_u8(a,uint32(V)+uint32(_consts[161])))
av=int32(*_u8(a,uint32(h)))
X=int32(*_u8(a,uint32(av)+uint32(_consts[161])))
if W!=X{Z=W
aa=X
goto A
}
i=1
Y=U-i
if uint32(i)<uint32(Y){h=h+i
x=x+i
U=Y
goto y
}
goto i
o:ae=9718121
goto p
q:af=9718121
goto r
s:return 0
}
func Fn23470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,f,e,b,n,w,p,g,c,x,q,o,y,h,i,j int32
var r,s,z,t,u,v,A,B,C,k,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,d,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw int32
_,_,_,_=Q,S,ap,ar
l=0
f=m.G0
e=f+ -64
m.G0=e
b= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+60)=l
*_i32(a,uint32(e)+56)=l
n=Fn23633(m,l0,l1,f+-4,f+-8,base.B2i32(l2!=l))
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if n==0{goto d
}
if l2!=0{goto k
}
W=Fn23634(m,l0,n,l3,f+-12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto d
}
Y= *_i32(a,uint32(e)+52)
*_i32(a,uint32(e)+48)=Y
Z=Fn23042(m,b,9106399,f+-16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=Z
b:ab= *_i32(a,uint32(n))
ac= *_i32(a,uint32(e)+56)
*_i32(a,uint32(e))=ac
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e)+8)=ab
Fn23496(m,l0,8906484,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if d==0{goto c
}
if b==0{goto e
}
ae= *_i32(a,uint32(b)+356)
if uint32(ae)<=uint32(d){goto f
}
af= *_i32(a,uint32(b)+348)
if uint32(af)<=uint32(d){goto l
}
ah= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(ah){goto f
}
ai= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=ai
*_i32(a,uint32(b)+336)=d
c:av= *_i32(a,uint32(e)+60)
Fn23630(m,l0,av,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:m.G0=e- -64
return
a:return
k:p= *_i32(a,uint32(l2))
if p==0{goto g
}
g= *_i32(a,uint32(l2)+4)
c=Fn22872(m,b,base.I64_extend_i32_u(g)+1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto g
}
if g!=0{goto m
}
n:q=0
*_u8(a,uint32(g+c))=uint8(q)
o=int32(*_u8(a,uint32(c)))
y=int32(*_i8(a,uint32(o)+uint32(_consts[166])))
if q<=y{goto h
}
if o==91{goto o
}
h=o
p:i=c
j=1
q:r=int32(*_u8(a,uint32(j+c)))
if h==r{goto r
}
t=j
u=r
s: *_u8(a,uint32(i))=uint8(u)
v=1
i=i+v
j=t+v
goto q
h: *_i32(a,uint32(e)+32)=c
k=Fn23042(m,b,9236506,f+-32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto i
}
E= *_i32(a,uint32(b)+356)
if uint32(E)<=uint32(c){goto j
}
F= *_i32(a,uint32(b)+348)
if uint32(F)<=uint32(c){goto t
}
H= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(H){goto j
}
I= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=I
*_i32(a,uint32(b)+336)=c
d=k
goto b
u:C=0
*_u8(a,uint32(i))=uint8(C)
goto h
g: *_i32(a,uint32(e)+16)=0
A=Fn23042(m,b,9236506,f+-48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
goto b
m:base.MemoryCopy(m,c,p,g)
goto n
o:h=93
goto p
r:s=j+1
z=int32(*_u8(a,uint32(c+s)))
if z!=h{goto u
}
t=s
u=h
goto s
i:L= *(*int32)(unsafe.Add(a,_consts[167]))
if L!=0{goto v
}
w:U= *(*int32)(unsafe.Add(a,_consts[168]))
m.T0[U].(func(*base.Module,int32))(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=k
goto b
j:J= *_i32(a,uint32(b)+528)
if J==0{goto i
}
Fn22852(m,b,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=k
goto b
t:G= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=G
*_i32(a,uint32(b)+344)=c
d=k
goto b
v:N= *(*int32)(unsafe.Add(a,_consts[169]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[171]))
*(*int32)(unsafe.Add(a,_consts[171]))=T-1
goto w
e:al= *(*int32)(unsafe.Add(a,_consts[167]))
if al!=0{goto x
}
y:at= *(*int32)(unsafe.Add(a,_consts[168]))
m.T0[at].(func(*base.Module,int32))(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
f:aj= *_i32(a,uint32(b)+528)
if aj==0{goto e
}
Fn22852(m,b,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
l:ag= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=ag
*_i32(a,uint32(b)+344)=d
goto c
x:am= *(*int32)(unsafe.Add(a,_consts[169]))
an=m.T0[am].(func(*base.Module,int32)int32)(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=28166848
aq= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=aq-an
ar=28166884
as= *(*int32)(unsafe.Add(a,_consts[171]))
*(*int32)(unsafe.Add(a,_consts[171]))=as-1
goto y
}
func Fn23875(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var an,md,u,ao,gj,gk,me,mf,mg,mh,v,ap,gl,gm,mi,mj int32
var mk,ml,ce,cf,a0,h,b,aq,mm,gn,cg,mn,gp,mo,mp,ch int32
var mq,mr,ms,gq,a1,gr,mt,gs,mu,mv,mw,mx,my,gt,mz,gu int32
var mA,gv,gw,mB,mC,mD,ci,cj,mE,ck,gx,cl,mF,gy,gz,cm int32
var mG,cn,a2,gA,mH,mI,gB,mJ,mK,co,gC,mL,mM,mN,gD,gE int32
var gF,a3,cp,mO,mP,mQ,cq,cr,mR,mS,gG,gH,mT,mU,gI,cs int32
var gJ,mV,ct,cu,mW,mX,cv,mY,mZ,a4,a5,ar,gK,gL,gM,m0 int32
var gN,cw,as,cx,cy,gO,cz,cA,gP,cB,gQ,at,gR,gS,gT,m1 int32
var cC,cD,au,m2,cE,m3,m4,m5,a6,gU,gV,cF,i,c,av,m6 int32
var gW,cG,m7,gX,m8,m9,cH,na,nb,nc,gY,a7,gZ,nd,g0,ne int32
var nf,ng,nh,ni,g1,nj,g2,nk,g3,g4,nl,nm,nn,cI,cJ,no int32
var cK,g5,cL,np,g6,g7,cM,nq,cN,a8,g8,nr,ns,g9,nt,nu int32
var cO,ha,nv,nw,nx,hb,hc,hd,a9,cP,ny,nz,nA,cQ,cR,nB int32
var nC,he,hf,nD,nE,hg,cS,hh,nF,cT,cU,nG,nH,cV,nI,nJ int32
var ba,bb,aw,hi,hj,hk,nK,hl,cW,ax,cX,cY,hm,cZ,c0,hn int32
var c1,ho,ay,hp,hq,hr,nL,c2,c3,az,nM,c4,nN,nO,c5,c6 int32
var c7,bc,j,d,aA,nP,hs,c8,nQ,ht,nR,nS,c9,nT,nU,nV int32
var hu,bd,hv,nW,hw,nX,nY,nZ,n0,n1,hx,n2,hy,n3,hz,hA int32
var n4,n5,n6,da,db,n7,dc,hB,dd,n8,hC,hD,de,n9,df,be int32
var hE,oa,ob,hF,oc,od,dg,hG,oe,of,og,hH,hI,hJ,bf,dh int32
var oh,oi,oj,di,dj,ok,ol,hK,hL,om,on,hM,dk,hN,oo,dl int32
var dm,op,oq,dn,or,os,bg,bh,aB,hO,hP,hQ,ot,hR,do,aC int32
var dp,dq,hS,dr,ds,hT,dt,hU,aD,hV,hW,hX,ou,du,dv,aE int32
var ov,dw,ow,ox,dx,hY,dy,bi,hZ,dz,h0,dA,h1,bj,k,e int32
var aF,oy,h2,dB,oz,h3,oA,oB,dC,oC,oD,oE,h4,bk,h5,oF int32
var h6,oG,oH,oI,oJ,oK,h7,oL,h8,oM,h9,ia,oN,oO,oP,dD int32
var dE,oQ,dF,ib,dG,oR,ic,id,dH,oS,dI,bl,ie,oT,oU,ig int32
var oV,oW,dJ,ih,oX,oY,oZ,ii,ij,ik,bm,dK,o0,o1,o2,dL int32
var dM,o3,o4,il,im,o5,o6,in,dN,io,o7,dO,dP,o8,o9,dQ int32
var pa,pb,bn,bo,aG,ip,iq,ir,pc,is,dR,aH,dS,dT,it,dU int32
var dV,iu,dW,iv,aI,iw,ix,iy,pd,dX,dY,aJ,pe,dZ,pf,pg int32
var ph,iz,iA,d0,d1,l,f,aK,pi,iB,d2,pj,iC,pk,pl,d3 int32
var pm,pn,po,iD,bp,iE,pp,iF,pq,pr,ps,pt,pu,iG,pv,iH int32
var pw,iI,iJ,px,py,pz,d4,d5,pA,d6,iK,d7,pB,iL,iM,d8 int32
var pC,d9,bq,iN,pD,pE,iO,pF,pG,ea,iP,pH,pI,pJ,iQ,iR int32
var iS,br,eb,pK,pL,pM,ec,ed,pN,pO,iT,iU,pP,pQ,iV,ee int32
var iW,pR,ef,eg,pS,pT,eh,pU,pV,bs,bt,aL,iX,iY,iZ,pW int32
var i0,ei,aM,ej,ek,i1,el,em,i2,en,i3,aN,i4,i5,i6,pX int32
var eo,ep,aO,pY,eq,pZ,p0,er,es,et,bu,n,g,aP,p1,i7 int32
var eu,p2,i8,p3,p4,ev,p5,p6,p7,i9,bv,ja,p8,jb,p9,qa int32
var qb,qc,qd,jc,qe,jd,qf,je,jf,qg,qh,qi,ew,ex,qj,ey int32
var jg,ez,qk,jh,ji,eA,ql,eB,bw,jj,qm,qn,jk,qo,qp,eC int32
var jl,qq,qr,qs,jm,jn,jo,bx,eD,qt,qu,qv,eE,eF,qw,qx int32
var jp,jq,qy,qz,jr,eG,js,qA,eH,eI,qB,qC,eJ,qD,qE,by int32
var bz,aQ,jt,ju,jv,qF,jw,eK,aR,eL,eM,jx,eN,eO,jy,eP int32
var jz,aS,jA,jB,jC,qG,eQ,eR,aT,qH,eS,qI,qJ,eT,bA,jD int32
var eU,bB,eV,eW,qK,qL,qM,bC,qN,qO,bD,qP,qQ,qR,qS int32
var bE,aU,jE,jF,eX,jG,bF,jH,jI,eY,bG,jJ,eZ,jK,e0,e1 int64
var jL,jM,jN,C,V,e2,jO,jP,jQ,e3,e4,bH,e5,jR,jS,w int64
var qT,qU,qV,qW,jT,jU,jV,bI,jW,e6,jX,jY,D,jZ,j0,bJ int64
var e7,e8,j1,e9,W,fa,E,j2,j3,X,o,bK,aV,j4,j5,fb int64
var j6,bL,j7,j8,fc,bM,j9,fd,ka,fe,ff,kb,kc,kd,F,Y int64
var fg,ke,kf,kg,fh,fi,bN,fj,kh,ki,x,qX,qY,qZ,q0,kj int64
var kk,kl,bO,km,fk,kn,ko,G,kp,kq,bP,fl,fm,kr,fn,Z int64
var fo,H,ks,kt,aa,p,bQ,aW,ku,kv,fp,kw,bR,kx,ky,fq int64
var bS,kz,fr,kA,fs,ft,kB,kC,kD,I,ab,fu,kE,kF,kG,fv int64
var fw,bT,fx,kH,kI,y,q1,q2,q3,q4,kJ,kK,kL,bU,kM,fy int64
var kN,kO,J,kP,kQ,bV,fz,fA,kR,fB,ac,fC,K,kS,kT,ad int64
var q,bW,aX,kU,kV,fD,kW,bX,kX,kY,fE,bY,kZ,fF,k0,fG int64
var fH,k1,k2,k3,L,ae,fI,k4,k5,k6,fJ,fK,bZ,fL,k7,k8 int64
var z,q5,q6,q7,q8,k9,la,lb,b0,lc,fM,ld,le,N,lf,lg int64
var b1,fN,fO,lh,fP,af,fQ,O,li,lj,ag,r,b2,aY,lk,ll int64
var fR,lm,b3,ln,lo,fS,b4,lp,fT,lq,fU,fV,lr,ls,lt,P int64
var ah,fW,lu,lv,lw,fX,fY,b5,fZ,lx,ly,A,q9,ra,rb,rc int64
var lz,lA,lB,b6,lC,f0,lD,lE,Q,lF,lG,b7,f1,f2,lH,f3 int64
var ai,f4,R,lI,lJ,aj,s,b8,aZ,lK,lL,f5,lM,b9,lN,lO int64
var f6,ca,lP,f7,lQ,f8,f9,lR,lS,lT,S,ak,ga,lU,lV,lW int64
var gb,gc,cb,gd,lX,lY,B,rd,re,rf,rg,lZ,l3,l4,cc,l5 int64
var ge,l6,l7,T,l8,l9,cd,gf,gg,ma,gh,al,gi,U,mb,mc int64
var am,t int64
an=0
md=m.G0
u=md-16
m.G0=u
*_i32(a,uint32(u)+8)=an
ao= *_i32(a,uint32(l2))
if ao==an{v=an
goto M
}
gj=int32(*_u16(a,uint32(ao)+16))
gk=514
if gj&gk!=gk{goto aa
}
me=int32(*_u8(a,uint32(ao)+18))
if me!=1{goto aa
}
mf= *_i32(a,uint32(ao)+8)
v=mf
M:ap= *_i32(a,uint32(l2)+4)
if ap==0{goto m
}
gl=int32(*_u16(a,uint32(ap)+16))
gm=514
if gl&gm!=gm{goto ab
}
mi=int32(*_u8(a,uint32(ap)+18))
if mi!=1{goto ab
}
mj= *_i32(a,uint32(ap)+8)
ce=mj
bD:if v==0{goto m
}
if ce==0{goto m
}
cf=0
a0=an
bE:if cf==186{goto ac
}
if cf==22{goto ac
}
h=a0+v
b=u+8
bE=0
aU=1
aq=int32(*_u8(a,uint32(h)))
mm=int32(*_u8(a,uint32(aq)+uint32(_consts[172])))
switch mm{case 0:goto bF
case 1:goto bG
case 2,27:D=aU
goto n
case 3:goto ad
case 4,5:goto bH
case 6:goto bI
case 7:goto bJ
case 8:goto bK
case 9:goto bL
case 10:goto bM
case 11:goto bN
case 12:goto bO
case 13:goto bP
case 14:goto bQ
case 15:goto bR
case 16:goto bS
case 17:goto bT
case 18:goto bU
case 19:goto bV
case 20:goto bW
case 21:goto bX
case 22:goto bY
case 23:goto bZ
case 24:goto b0
case 25:goto b1
case 26:goto b2
default:case 29:goto b3
case 30:goto b4
}
*_i32(a,uint32(b))=186
g:X=1
t:o=X
a:m5= *_i32(a,uint32(u)+8)
cf=m5
a0=a0+base.I32_wrap_i64(o)
goto bE
aa:if gj&1!=0{v=an
goto M
}
mg=Fn22866(m,ao,1)
a=m.M
mh=m.ExcPending
if mh==0{v=mg
goto M
}
F:return
m:m.G0=u+16
return
ab:if gl&1!=0{goto m
}
mk=Fn22866(m,ap,1)
a=m.M
ml=m.ExcPending
if ml!=0{goto F
}
ce=mk
goto bD
b5:a6=a0
ae:gU=0
*_i32(a,uint32(u)+12)=gU
gV=a6+v
cF=gU
b6:i=cF+gV
c=u+12
bK=0
aV=1
av=int32(*_u8(a,uint32(i)))
m6=int32(*_u8(a,uint32(av)+uint32(_consts[172])))
switch m6{case 0:goto b7
case 1:goto b8
case 2,27:G=aV
goto o
case 3:goto af
case 4,5:goto b9
case 6:goto ca
case 7:goto cb
case 8:goto cc
case 9:goto cd
case 10:goto ce
case 11:goto cf
case 12:goto cg
case 13:goto ch
case 14:goto ci
case 15:goto cj
case 16:goto ck
case 17:goto cl
case 18:goto cm
case 19:goto cn
case 20:goto co
case 21:goto cp
case 22:goto cq
case 23:goto cr
case 24:goto cs
case 25:goto ct
case 26:goto cu
default:case 29:goto cv
case 30:goto cw
}
*_i32(a,uint32(c))=186
h:aa=1
u:p=aa
b:c5=cF+base.I32_wrap_i64(p)
c6= *_i32(a,uint32(u)+12)
if c6&-2==184{cF=c5
goto b6
}
if c6==22{goto cx
}
dz=c6
h0=c5
cy:dA=h0+a6
if dz!=120{goto cz
}
h1=0
*_i32(a,uint32(u)+4)=h1
bj=h1
cA: *_i32(a,uint32(u)+12)=0
k=dA+v+bj
e=u+12
bW=0
aX=1
aF=int32(*_u8(a,uint32(k)))
oy=int32(*_u8(a,uint32(aF)+uint32(_consts[172])))
switch oy{case 0:goto cB
case 1:goto cC
case 2,27:N=aX
goto p
case 3:goto ag
case 4,5:goto cD
case 6:goto cE
case 7:goto cF
case 8:goto cG
case 9:goto cH
case 10:goto cI
case 11:goto cJ
case 12:goto cK
case 13:goto cL
case 14:goto cM
case 15:goto cN
case 16:goto cO
case 17:goto cP
case 18:goto cQ
case 19:goto cR
case 20:goto cS
case 21:goto cT
case 22:goto cU
case 23:goto cV
case 24:goto cW
case 25:goto cX
case 26:goto cY
default:case 29:goto cZ
case 30:goto c0
}
*_i32(a,uint32(e))=186
i:ag=1
v:r=ag
c:ph= *_i32(a,uint32(u)+12)
if 4294967293<uint32(ph-186){bj=bj+base.I32_wrap_i64(r)
goto cA
}
iz=0
*_i32(a,uint32(u)+12)=iz
iA=bj+dA
d0=v+iA
d1=iz
c1:l=d1+d0
f=u+12
b2=0
aY=1
aK=int32(*_u8(a,uint32(l)))
pi=int32(*_u8(a,uint32(aK)+uint32(_consts[172])))
switch pi{case 0:goto c2
case 1:goto c3
case 2,27:Q=aY
goto q
case 3:goto ah
case 4,5:goto c4
case 6:goto c5
case 7:goto c6
case 8:goto c7
case 9:goto c8
case 10:goto c9
case 11:goto da
case 12:goto db
case 13:goto dc
case 14:goto dd
case 15:goto de
case 16:goto df
case 17:goto dg
case 18:goto dh
case 19:goto di
case 20:goto dj
case 21:goto dk
case 22:goto dl
case 23:goto dm
case 24:goto dn
case 25:goto do
case 26:goto dp
default:case 29:goto dq
case 30:goto dr
}
*_i32(a,uint32(f))=186
j:aj=1
w:s=aj
d:er=d1+base.I32_wrap_i64(s)
es= *_i32(a,uint32(u)+12)
if es&-2==184{d1=er
goto c1
}
if es!=22{eV=es
eW=er
goto ai
}
et=er
bu=1
ds:n=et+d0
g=u+12
b8=0
aZ=1
aP=int32(*_u8(a,uint32(n)))
p1=int32(*_u8(a,uint32(aP)+uint32(_consts[172])))
switch p1{case 0:goto dt
case 1:goto du
case 2,27:T=aZ
goto r
case 3:goto aj
case 4,5:goto dv
case 6:goto dw
case 7:goto dx
case 8:goto dy
case 9:goto dz
case 10:goto dA
case 11:goto dB
case 12:goto dC
case 13:goto dD
case 14:goto dE
case 15:goto dF
case 16:goto dG
case 17:goto dH
case 18:goto dI
case 19:goto dJ
case 20:goto dK
case 21:goto dL
case 22:goto dM
case 23:goto dN
case 24:goto dO
case 25:goto dP
case 26:goto dQ
default:case 29:goto dR
case 30:goto dS
}
*_i32(a,uint32(g))=186
k:am=1
x:t=am
e:eT=et+base.I32_wrap_i64(t)
bA= *_i32(a,uint32(u)+12)
switch bA-22{case 0:goto dT
case 1:goto dU
default:}
if bA!=186{eU=bA
bB=bu
goto N
}
eV=bA
eW=eT
ai:qK=Fn23870(m,l0,eV,d0,eW,ce,u+4)
a=m.M
qL=m.ExcPending
if qL!=0{goto F
}
if qK!=0{goto m
}
qM= *_i32(a,uint32(u)+4)
if qM!=0{a6=iA
goto ae
}
bC= *_i32(a,uint32(l0))
qN=int32(*_u8(a,uint32(bC)+17))
if qN&144==0{goto dV
}
Fn22916(m,bC,1)
a=m.M
qO=m.ExcPending
if qO!=0{goto F
}
goto m
ac:goto b5
y:m2=int32(*_u8(a,uint32(au&255)+uint32(_consts[166])))
if m2&70==0{X=E
goto t
}
*_i32(a,uint32(b))=186
cE=base.I32_wrap_i64(E)+h+1
j2=E
dW:j3=j2+1
m3=int32(*_u8(a,uint32(cE)))
m4=int32(*_u8(a,uint32(m3)+uint32(_consts[166])))
if m4&70!=0{cE=cE+1
j2=j3
goto dW
}
X=j3
goto t
O:a4=0
bJ=bE
a5=gw
ar=gv
dX:if uint32((a5-58)&255)<=245{goto dY
}
gM=ar
dZ:m0=int32(*_u8(a,uint32(a4+(h+1))))
a4=a4+1
bJ=bJ+1
a5=m0
ar=gM
goto dX
n:cv=h+base.I32_wrap_i64(D)
jZ=D-1
d0:j0=jZ+1
mY=int32(*_u8(a,uint32(cv)))
mZ=int32(*_u8(a,uint32(mY)+uint32(_consts[166])))
if mZ&70!=0{cv=cv+1
jZ=j0
goto d0
}
*_i32(a,uint32(b))=60
o=j0
goto a
ak: *_i32(a,uint32(b))=110
goto g
b3: *_i32(a,uint32(b))=186
o=0
goto a
b4:mW=int32(*_u8(a,uint32(h)+1))
if mW!=187{D=aU
goto n
}
mX=int32(*_u8(a,uint32(h)+2))
if mX!=191{D=aU
goto n
}
*_i32(a,uint32(b))=184
o=3
goto a
bF:mU=int32(*_u8(a,uint32(h)+1))
if mU!=39{D=aU
goto n
}
*_i32(a,uint32(b))=155
gI=h+1
jV=1
d1:bI=jV+1
cs=gI+1
gJ=int32(*_u8(a,uint32(cs)))
mV=int32(*_u8(a,uint32(gJ)+uint32(_consts[166])))
if mV&8!=0{gI=cs
jV=bI
goto d1
}
if gJ==39{goto d2
}
d3: *_i32(a,uint32(b))=186
ct=cs
e6=bI
d4:cu=int32(*_u8(a,uint32(ct)))
if cu==0{goto al
}
if cu==39{goto al
}
ct=ct+1
e6=e6+1
goto d4
bG:mJ=int32(*_u8(a,uint32(h)+1))
mK=int32(*_u8(a,uint32(mJ)+uint32(_consts[172])))
if 2<uint32(mK){D=aU
goto n
}
co=h+2
jS=1
d5:w=jS+1
gC=int32(*_u8(a,uint32(co)))
mL=int32(*_u8(a,uint32(gC)+uint32(_consts[172])))
if uint32(mL)<3{co=co+1
jS=w
goto d5
}
mM=int32(*_u8(a,uint32(gC)+uint32(_consts[166])))
if mM&70!=0{goto d6
}
*_i32(a,uint32(b))=60
mN=int32(*_u8(a,uint32(h+base.I32_wrap_i64(w)-1)))
qT=int64(*_u8(a,uint32(mN)+uint32(_consts[161])))
gD=int32(*_u8(a,uint32(h)))
qU=int64(*_u8(a,uint32(gD)+uint32(_consts[161])))
qV=base.I64_rem_s(w^(qT*3^qU<<2),int64(127))
gE=int32(*_u8(a,uint32(base.I32_wrap_i64(qV))+uint32(_consts[173])))
if gE!=0{goto d7
}
am:o=w
goto a
bH: *_i32(a,uint32(b))=157
gy=int32(*_u8(a,uint32(h)+1))
if gy==0{goto d8
}
gz=gy
C=1
V=bE
d9:cm=gz&255
mG=int32(*_u8(a,uint32(cm)+uint32(_consts[166])))
if mG&70!=0{goto ea
}
if cm!=40{goto an
}
if V<=0{goto an
}
cn=h+base.I32_wrap_i64(C)+1
e2=C+1
eb:a2=int32(*_u8(a,uint32(cn)))
if a2==0{goto ec
}
jO=e2+1
if a2!=41{goto ed
}
ee:if a2==41{X=jO
goto t
}
ec: *_i32(a,uint32(b))=186
o=e2
goto a
bI: *_i32(a,uint32(b))=157
cl=h+1
jM=bE
ef:jN=jM+1
mF=int32(*_u8(a,uint32(cl)))
if 246<=uint32((mF-58)&255){cl=cl+1
jM=jN
goto ef
}
X=jN
goto t
eg:ck=h+1
e1=1
eh:gx=int32(*_u8(a,uint32(ck)))
if gx==0{goto ei
}
jL=e1+1
if gx!=93{ck=ck+1
e1=jL
goto eh
}
*_i32(a,uint32(b))=60
o=jL
goto a
ad:gv=156
*_i32(a,uint32(b))=gv
gw=int32(*_u8(a,uint32(h)))
if gw!=48{goto O
}
mB=int32(*_u8(a,uint32(h)+1))
if mB|32!=120{goto O
}
mC=int32(*_u8(a,uint32(h)+2))
mD=int32(*_u8(a,uint32(mC)+uint32(_consts[166])))
if mD&8==0{goto O
}
ci=h+3
e0=3
ej:cj=int32(*_u8(a,uint32(ci)))
mE=int32(*_u8(a,uint32(cj)+uint32(_consts[166])))
if mE&8==0{goto ek
}
el:ci=ci+1
e0=e0+1
goto ej
b2:mA=int32(*_u8(a,uint32(h)+1))
if 245<uint32((mA-58)&255){goto ad
}
*_i32(a,uint32(b))=142
goto g
em:if aq==39{goto en
}
*_i32(a,uint32(b))=60
o=bG
goto a
ao: *_i32(a,uint32(b))=186
o=jK
goto a
eo:eY=1
gt=gn
ep:if aq==gt&255{goto eq
}
jJ=eY
er:eZ=jJ+1
gu=int32(*_u8(a,uint32(h+base.I32_wrap_i64(eZ))))
if gu!=0{eY=eZ
gt=gu
goto ep
}
jK=eZ
goto ao
b1: *_i32(a,uint32(b))=115
goto g
b0: *_i32(a,uint32(b))=103
goto g
bZ: *_i32(a,uint32(b))=25
goto g
bM:my=int32(*_u8(a,uint32(h)+1))
if my!=124{goto es
}
*_i32(a,uint32(b))=112
o=2
goto a
bR:mx=int32(*_u8(a,uint32(h)+1))
if mx!=61{goto et
}
*_i32(a,uint32(b))=53
o=2
goto a
bP:mw=int32(*_u8(a,uint32(h)+1))
switch mw-61{case 0:goto eu
case 1:goto ev
default:}
*_i32(a,uint32(b))=55
goto g
bO:mv=int32(*_u8(a,uint32(h)+1))
switch mv-60{case 0:goto ew
case 1:goto ex
case 2:goto ey
default:}
*_i32(a,uint32(b))=57
goto g
bQ: *_i32(a,uint32(b))=54
mu=int32(*_u8(a,uint32(h)+1))
if mu==61{goto ez
}
jI=1
eA:o=jI
goto a
bY: *_i32(a,uint32(b))=111
goto g
bS:ms=int32(*_u8(a,uint32(h)+1))
if ms!=42{goto ak
}
gq=int32(*_u8(a,uint32(h)+2))
if gq==0{goto ak
}
a1=h+3
bF=3
gr=gq
eB:if gr&255==42{goto eC
}
eD:gs=int32(*_u8(a,uint32(a1)))
if gs==0{jH=bF
goto ap
}
a1=a1+1
bF=bF+1
gr=gs
goto eB
bX: *_i32(a,uint32(b))=109
goto g
bW: *_i32(a,uint32(b))=107
goto g
bV: *_i32(a,uint32(b))=1
goto g
bU: *_i32(a,uint32(b))=23
goto g
bT: *_i32(a,uint32(b))=22
goto g
bN:mp=int32(*_u8(a,uint32(h)+1))
switch mp-45{case 0:goto eE
default:case 17:goto eF
}
*_i32(a,uint32(b))=108
goto g
bJ:cg=h+1
jE=bE
eG:jF=jE+1
mn=int32(*_u8(a,uint32(cg)))
gp=1
mo=int32(*_u8(a,uint32(mn)+uint32(_consts[166])))
if mo&gp!=0{cg=cg+gp
jE=jF
goto eG
}
*_i32(a,uint32(b))=184
o=jF
goto a
bK:gn=int32(*_u8(a,uint32(h)+1))
if gn!=0{goto eo
}
jK=1
goto ao
bL:if aq!=93{goto eg
}
*_i32(a,uint32(b))=60
o=1
goto a
eF: *_i32(a,uint32(b))=113
mr=int32(*_u8(a,uint32(h)+2))
if mr==62{goto eH
}
jG=2
eI:o=jG
goto a
eE:ch=h+2
eX=2
eJ:mq=int32(*_u8(a,uint32(ch)))
switch mq{case 0,10:goto eK
default:}
ch=ch+1
eX=eX+1
goto eJ
eK: *_i32(a,uint32(b))=185
o=eX
goto a
eH:jG=3
goto eI
ap: *_i32(a,uint32(b))=185
o=jH
goto a
eL:jH=bF+1
goto ap
eC:mt=int32(*_u8(a,uint32(a1)))
if mt==47{goto eL
}
goto eD
ez:jI=2
goto eA
ew: *_i32(a,uint32(b))=105
o=2
goto a
ey: *_i32(a,uint32(b))=53
o=2
goto a
ex: *_i32(a,uint32(b))=56
o=2
goto a
ev: *_i32(a,uint32(b))=106
o=2
goto a
eu: *_i32(a,uint32(b))=58
o=2
goto a
et: *_i32(a,uint32(b))=186
goto g
es: *_i32(a,uint32(b))=104
goto g
eq:bG=eY+1
mz=int32(*_u8(a,uint32(h+base.I32_wrap_i64(bG))))
if mz!=aq{goto em
}
jJ=bG
goto er
en: *_i32(a,uint32(b))=118
o=bG
goto a
ek:if cj!=95{E=e0
au=cj
goto y
}
*_i32(a,uint32(b))=183
goto el
ei: *_i32(a,uint32(b))=186
o=e1
goto a
aq: *_i32(a,uint32(b))=186
o=jR
goto a
d8:jR=1
goto aq
eM:if e5!=0{X=bH
goto t
}
jR=bH
goto aq
P:goto eM
ar:e4=jQ+1
gB=int32(*_u8(a,uint32(h+base.I32_wrap_i64(e4))))
if gB!=0{gz=gB
C=e4
V=e3
goto d9
}
bH=e4
e5=e3
goto P
ea:jQ=C
e3=V+1
goto ar
an:if cm!=58{bH=C
e5=V
goto P
}
jP=C+1
mI=int32(*_u8(a,uint32(h+base.I32_wrap_i64(jP))))
if mI!=58{bH=C
e5=V
goto P
}
jQ=jP
e3=V
goto ar
ed:gA=1
mH=int32(*_u8(a,uint32(a2)+uint32(_consts[166])))
if mH&gA==0{cn=cn+gA
e2=jO
goto eb
}
goto ee
d6:D=w+1
goto n
as:mT=int32(*_u8(a,uint32(a3)+uint32(_consts[174])))
*_i32(a,uint32(b))=mT
goto am
d7:gF=gE
eN:a3=gF&255
qW=int64(*_u8(a,uint32(a3)+uint32(_consts[175])))
if w!=qW{goto G
}
cp=int32(*_u16(a,uint32(a3<<1)+uint32(_consts[176])))
mO=int32(*_u8(a,uint32(cp)+uint32(_consts[177])))
if gD&223!=mO{goto G
}
mP=int32(*_u8(a,uint32(cp)+uint32(_consts[178])))
mQ=int32(*_u8(a,uint32(h)+1))
if mP!=mQ&223{goto G
}
if w<3{goto as
}
jT=w-2
cq=h+2
cr=cp+24560834
eO:mR=int32(*_u8(a,uint32(cr)))
mS=int32(*_u8(a,uint32(cq)))
if mR!=mS&223{goto G
}
gG=1
jU=jT-1
if jU!=0{jT=jU
cq=cq+gG
cr=cr+gG
goto eO
}
goto as
G:gH=int32(*_u8(a,uint32(a3)+uint32(_consts[179])))
if gH!=0{gF=gH
goto eN
}
goto am
at:o=jY+jX
goto a
d2:jW=1
if bI&jW==0{jX=bI
jY=jW
goto at
}
goto d3
eP:jX=e6
jY=base.I64_extend_i32_u(base.B2i32(cu!=0))
goto at
al:goto eP
au:if(at|32)&255!=101{E=W
au=at
goto y
}
gS=h+gQ
gT=int32(*_u8(a,uint32(gS+1)))
if uint32((gT-58)&255)<=245{goto eQ
}
eR:if gR==156{goto eS
}
eT:cC=base.I32_wrap_i64(W)+h+2
fa=W+2
eU:cD=int32(*_u8(a,uint32(cC)))
if uint32((cD-58)&255)<=245{goto eV
}
eW:cC=cC+1
fa=fa+1
goto eU
av:as=gN
e8=bJ
cy=154
cz=ar
cw=as
e7=e8
cx=cy
gO=cz
aw:if cw==0{goto eX
}
cA=base.I32_wrap_i64(e7)
j1=e7
eY:gP=cA+1
e9=j1+1
cB=int32(*_u8(a,uint32(cA+(h+1))))
if 245<uint32((cB-58)&255){cA=gP
j1=e9
goto eY
}
if cB&255!=95{gQ=gP
W=e9
at=cB
gR=gO
goto au
}
as=0
e8=e9
cy=183
cw=as
e7=e8
cx=cy
goto aw
eZ:gN=1
goto av
dY:gK=a5&255
if gK==95{gL=183
*_i32(a,uint32(b))=gL
gM=gL
goto dZ
}
if gK!=46{gQ=a4
W=bJ
at=a5
gR=ar
goto au
}
if ar!=156{goto eZ
}
gN=0
goto av
eX: *_i32(a,uint32(b))=cx
as=1
cz=cx
cw=as
gO=cz
goto aw
eQ:switch gT-43{case 0,2:default:E=W
au=at
goto y
}
m1=int32(*_u8(a,uint32(gS+2)))
if uint32((m1-58)&255)<246{E=W
au=at
goto y
}
goto eR
eS: *_i32(a,uint32(b))=154
goto eT
eV:if cD&255==95{*_i32(a,uint32(b))=183
goto eW
}
E=fa
au=cD
goto y
dV:qS=4
*_u16(a,uint32(bC)+16)=uint16(qS)
*_i64(a,uint32(bC))=1
goto m
ax:bD= *_i32(a,uint32(l0))
qP=int32(*_u8(a,uint32(bD)+17))
if qP&144!=0{goto e0
}
qR=4
*_u16(a,uint32(bD)+16)=uint16(qR)
*_i64(a,uint32(bD))=0
goto m
z:nM=int32(*_u8(a,uint32(az&255)+uint32(_consts[166])))
if nM&70==0{aa=H
goto u
}
*_i32(a,uint32(c))=186
c4=base.I32_wrap_i64(H)+i+1
ks=H
e1:kt=ks+1
nN=int32(*_u8(a,uint32(c4)))
nO=int32(*_u8(a,uint32(nN)+uint32(_consts[166])))
if nO&70!=0{c4=c4+1
ks=kt
goto e1
}
aa=kt
goto u
Q:ba=0
bP=bK
bb=g4
aw=g3
e2:if uint32((bb-58)&255)<=245{goto e3
}
hk=aw
e4:nK=int32(*_u8(a,uint32(ba+(i+1))))
ba=ba+1
bP=bP+1
bb=nK
aw=hk
goto e2
o:cV=i+base.I32_wrap_i64(G)
kp=G-1
e5:kq=kp+1
nI=int32(*_u8(a,uint32(cV)))
nJ=int32(*_u8(a,uint32(nI)+uint32(_consts[166])))
if nJ&70!=0{cV=cV+1
kp=kq
goto e5
}
*_i32(a,uint32(c))=60
p=kq
goto b
ay: *_i32(a,uint32(c))=110
goto h
cv: *_i32(a,uint32(c))=186
p=0
goto b
cw:nG=int32(*_u8(a,uint32(i)+1))
if nG!=187{G=aV
goto o
}
nH=int32(*_u8(a,uint32(i)+2))
if nH!=191{G=aV
goto o
}
*_i32(a,uint32(c))=184
p=3
goto b
b7:nE=int32(*_u8(a,uint32(i)+1))
if nE!=39{G=aV
goto o
}
*_i32(a,uint32(c))=155
hg=i+1
kl=1
e6:bO=kl+1
cS=hg+1
hh=int32(*_u8(a,uint32(cS)))
nF=int32(*_u8(a,uint32(hh)+uint32(_consts[166])))
if nF&8!=0{hg=cS
kl=bO
goto e6
}
if hh==39{goto e7
}
e8: *_i32(a,uint32(c))=186
cT=cS
fk=bO
e9:cU=int32(*_u8(a,uint32(cT)))
if cU==0{goto az
}
if cU==39{goto az
}
cT=cT+1
fk=fk+1
goto e9
b8:nt=int32(*_u8(a,uint32(i)+1))
nu=int32(*_u8(a,uint32(nt)+uint32(_consts[172])))
if 2<uint32(nu){G=aV
goto o
}
cO=i+2
ki=1
fa:x=ki+1
ha=int32(*_u8(a,uint32(cO)))
nv=int32(*_u8(a,uint32(ha)+uint32(_consts[172])))
if uint32(nv)<3{cO=cO+1
ki=x
goto fa
}
nw=int32(*_u8(a,uint32(ha)+uint32(_consts[166])))
if nw&70!=0{goto fb
}
*_i32(a,uint32(c))=60
nx=int32(*_u8(a,uint32(i+base.I32_wrap_i64(x)-1)))
qX=int64(*_u8(a,uint32(nx)+uint32(_consts[161])))
hb=int32(*_u8(a,uint32(i)))
qY=int64(*_u8(a,uint32(hb)+uint32(_consts[161])))
qZ=base.I64_rem_s(x^(qX*3^qY<<2),int64(127))
hc=int32(*_u8(a,uint32(base.I32_wrap_i64(qZ))+uint32(_consts[173])))
if hc!=0{goto fc
}
aA:p=x
goto b
b9: *_i32(a,uint32(c))=157
g6=int32(*_u8(a,uint32(i)+1))
if g6==0{goto fd
}
g7=g6
F=1
Y=bK
fe:cM=g7&255
nq=int32(*_u8(a,uint32(cM)+uint32(_consts[166])))
if nq&70!=0{goto ff
}
if cM!=40{goto aB
}
if Y<=0{goto aB
}
cN=i+base.I32_wrap_i64(F)+1
fg=F+1
fg:a8=int32(*_u8(a,uint32(cN)))
if a8==0{goto fh
}
ke=fg+1
if a8!=41{goto fi
}
fj:if a8==41{aa=ke
goto u
}
fh: *_i32(a,uint32(c))=186
p=fg
goto b
ca: *_i32(a,uint32(c))=157
cL=i+1
kc=bK
fk:kd=kc+1
np=int32(*_u8(a,uint32(cL)))
if 246<=uint32((np-58)&255){cL=cL+1
kc=kd
goto fk
}
aa=kd
goto u
fl:cK=i+1
ff=1
fm:g5=int32(*_u8(a,uint32(cK)))
if g5==0{goto fn
}
kb=ff+1
if g5!=93{cK=cK+1
ff=kb
goto fm
}
*_i32(a,uint32(c))=60
p=kb
goto b
af:g3=156
*_i32(a,uint32(c))=g3
g4=int32(*_u8(a,uint32(i)))
if g4!=48{goto Q
}
nl=int32(*_u8(a,uint32(i)+1))
if nl|32!=120{goto Q
}
nm=int32(*_u8(a,uint32(i)+2))
nn=int32(*_u8(a,uint32(nm)+uint32(_consts[166])))
if nn&8==0{goto Q
}
cI=i+3
fe=3
fo:cJ=int32(*_u8(a,uint32(cI)))
no=int32(*_u8(a,uint32(cJ)+uint32(_consts[166])))
if no&8==0{goto fp
}
fq:cI=cI+1
fe=fe+1
goto fo
cu:nk=int32(*_u8(a,uint32(i)+1))
if 245<uint32((nk-58)&255){goto af
}
*_i32(a,uint32(c))=142
goto h
fr:if av==39{goto fs
}
*_i32(a,uint32(c))=60
p=bM
goto b
aC: *_i32(a,uint32(c))=186
p=ka
goto b
ft:fc=1
g1=gW
fu:if av==g1&255{goto fv
}
j9=fc
fw:fd=j9+1
g2=int32(*_u8(a,uint32(i+base.I32_wrap_i64(fd))))
if g2!=0{fc=fd
g1=g2
goto fu
}
ka=fd
goto aC
ct: *_i32(a,uint32(c))=115
goto h
cs: *_i32(a,uint32(c))=103
goto h
cr: *_i32(a,uint32(c))=25
goto h
ce:ni=int32(*_u8(a,uint32(i)+1))
if ni!=124{goto fx
}
*_i32(a,uint32(c))=112
p=2
goto b
cj:nh=int32(*_u8(a,uint32(i)+1))
if nh!=61{goto fy
}
*_i32(a,uint32(c))=53
p=2
goto b
ch:ng=int32(*_u8(a,uint32(i)+1))
switch ng-61{case 0:goto fz
case 1:goto fA
default:}
*_i32(a,uint32(c))=55
goto h
cg:nf=int32(*_u8(a,uint32(i)+1))
switch nf-60{case 0:goto fB
case 1:goto fC
case 2:goto fD
default:}
*_i32(a,uint32(c))=57
goto h
ci: *_i32(a,uint32(c))=54
ne=int32(*_u8(a,uint32(i)+1))
if ne==61{goto fE
}
j8=1
fF:p=j8
goto b
cq: *_i32(a,uint32(c))=111
goto h
ck:nc=int32(*_u8(a,uint32(i)+1))
if nc!=42{goto ay
}
gY=int32(*_u8(a,uint32(i)+2))
if gY==0{goto ay
}
a7=i+3
bL=3
gZ=gY
fG:if gZ&255==42{goto fH
}
fI:g0=int32(*_u8(a,uint32(a7)))
if g0==0{j7=bL
goto aD
}
a7=a7+1
bL=bL+1
gZ=g0
goto fG
cp: *_i32(a,uint32(c))=109
goto h
co: *_i32(a,uint32(c))=107
goto h
cn: *_i32(a,uint32(c))=1
goto h
cm: *_i32(a,uint32(c))=23
goto h
cl: *_i32(a,uint32(c))=22
goto h
cf:m9=int32(*_u8(a,uint32(i)+1))
switch m9-45{case 0:goto fJ
default:case 17:goto fK
}
*_i32(a,uint32(c))=108
goto h
cb:cG=i+1
j4=bK
fL:j5=j4+1
m7=int32(*_u8(a,uint32(cG)))
gX=1
m8=int32(*_u8(a,uint32(m7)+uint32(_consts[166])))
if m8&gX!=0{cG=cG+gX
j4=j5
goto fL
}
*_i32(a,uint32(c))=184
p=j5
goto b
cc:gW=int32(*_u8(a,uint32(i)+1))
if gW!=0{goto ft
}
ka=1
goto aC
cd:if av!=93{goto fl
}
*_i32(a,uint32(c))=60
p=1
goto b
fK: *_i32(a,uint32(c))=113
nb=int32(*_u8(a,uint32(i)+2))
if nb==62{goto fM
}
j6=2
fN:p=j6
goto b
fJ:cH=i+2
fb=2
fO:na=int32(*_u8(a,uint32(cH)))
switch na{case 0,10:goto fP
default:}
cH=cH+1
fb=fb+1
goto fO
fP: *_i32(a,uint32(c))=185
p=fb
goto b
fM:j6=3
goto fN
aD: *_i32(a,uint32(c))=185
p=j7
goto b
fQ:j7=bL+1
goto aD
fH:nd=int32(*_u8(a,uint32(a7)))
if nd==47{goto fQ
}
goto fI
fE:j8=2
goto fF
fB: *_i32(a,uint32(c))=105
p=2
goto b
fD: *_i32(a,uint32(c))=53
p=2
goto b
fC: *_i32(a,uint32(c))=56
p=2
goto b
fA: *_i32(a,uint32(c))=106
p=2
goto b
fz: *_i32(a,uint32(c))=58
p=2
goto b
fy: *_i32(a,uint32(c))=186
goto h
fx: *_i32(a,uint32(c))=104
goto h
fv:bM=fc+1
nj=int32(*_u8(a,uint32(i+base.I32_wrap_i64(bM))))
if nj!=av{goto fr
}
j9=bM
goto fw
fs: *_i32(a,uint32(c))=118
p=bM
goto b
fp:if cJ!=95{H=fe
az=cJ
goto z
}
*_i32(a,uint32(c))=183
goto fq
fn: *_i32(a,uint32(c))=186
p=ff
goto b
aE: *_i32(a,uint32(c))=186
p=kh
goto b
fd:kh=1
goto aE
fR:if fj!=0{aa=bN
goto u
}
kh=bN
goto aE
R:goto fR
aF:fi=kg+1
g9=int32(*_u8(a,uint32(i+base.I32_wrap_i64(fi))))
if g9!=0{g7=g9
F=fi
Y=fh
goto fe
}
bN=fi
fj=fh
goto R
ff:kg=F
fh=Y+1
goto aF
aB:if cM!=58{bN=F
fj=Y
goto R
}
kf=F+1
ns=int32(*_u8(a,uint32(i+base.I32_wrap_i64(kf))))
if ns!=58{bN=F
fj=Y
goto R
}
kg=kf
fh=Y
goto aF
fi:g8=1
nr=int32(*_u8(a,uint32(a8)+uint32(_consts[166])))
if nr&g8==0{cN=cN+g8
fg=ke
goto fg
}
goto fj
fb:G=x+1
goto o
aG:nD=int32(*_u8(a,uint32(a9)+uint32(_consts[174])))
*_i32(a,uint32(c))=nD
goto aA
fc:hd=hc
fS:a9=hd&255
q0=int64(*_u8(a,uint32(a9)+uint32(_consts[175])))
if x!=q0{goto H
}
cP=int32(*_u16(a,uint32(a9<<1)+uint32(_consts[176])))
ny=int32(*_u8(a,uint32(cP)+uint32(_consts[177])))
if hb&223!=ny{goto H
}
nz=int32(*_u8(a,uint32(cP)+uint32(_consts[178])))
nA=int32(*_u8(a,uint32(i)+1))
if nz!=nA&223{goto H
}
if x<3{goto aG
}
kj=x-2
cQ=i+2
cR=cP+24560834
fT:nB=int32(*_u8(a,uint32(cR)))
nC=int32(*_u8(a,uint32(cQ)))
if nB!=nC&223{goto H
}
he=1
kk=kj-1
if kk!=0{kj=kk
cQ=cQ+he
cR=cR+he
goto fT
}
goto aG
H:hf=int32(*_u8(a,uint32(a9)+uint32(_consts[179])))
if hf!=0{hd=hf
goto fS
}
goto aA
aH:p=ko+kn
goto b
e7:km=1
if bO&km==0{kn=bO
ko=km
goto aH
}
goto e8
fU:kn=fk
ko=base.I64_extend_i32_u(base.B2i32(cU!=0))
goto aH
az:goto fU
aI:if(ay|32)&255!=101{H=Z
az=ay
goto z
}
hq=i+ho
hr=int32(*_u8(a,uint32(hq+1)))
if uint32((hr-58)&255)<=245{goto fV
}
fW:if hp==156{goto fX
}
fY:c2=base.I32_wrap_i64(Z)+i+2
fo=Z+2
fZ:c3=int32(*_u8(a,uint32(c2)))
if uint32((c3-58)&255)<=245{goto f0
}
f1:c2=c2+1
fo=fo+1
goto fZ
aJ:ax=hl
fm=bP
cY=154
cZ=aw
cW=ax
fl=fm
cX=cY
hm=cZ
aK:if cW==0{goto f2
}
c0=base.I32_wrap_i64(fl)
kr=fl
f3:hn=c0+1
fn=kr+1
c1=int32(*_u8(a,uint32(c0+(i+1))))
if 245<uint32((c1-58)&255){c0=hn
kr=fn
goto f3
}
if c1&255!=95{ho=hn
Z=fn
ay=c1
hp=hm
goto aI
}
ax=0
fm=fn
cY=183
cW=ax
fl=fm
cX=cY
goto aK
f4:hl=1
goto aJ
e3:hi=bb&255
if hi==95{hj=183
*_i32(a,uint32(c))=hj
hk=hj
goto e4
}
if hi!=46{ho=ba
Z=bP
ay=bb
hp=aw
goto aI
}
if aw!=156{goto f4
}
hl=0
goto aJ
f2: *_i32(a,uint32(c))=cX
ax=1
cZ=cX
cW=ax
hm=cZ
goto aK
fV:switch hr-43{case 0,2:default:H=Z
az=ay
goto z
}
nL=int32(*_u8(a,uint32(hq+2)))
if uint32((nL-58)&255)<246{H=Z
az=ay
goto z
}
goto fW
fX: *_i32(a,uint32(c))=154
goto fY
f0:if c3&255==95{*_i32(a,uint32(c))=183
goto f1
}
H=fo
az=c3
goto z
cx:c7=c5
bc=1
f5:j=c7+gV
d=u+12
bQ=0
aW=1
aA=int32(*_u8(a,uint32(j)))
nP=int32(*_u8(a,uint32(aA)+uint32(_consts[172])))
switch nP{case 0:goto f6
case 1:goto f7
case 2,27:J=aW
goto s
case 3:goto aL
case 4,5:goto f8
case 6:goto f9
case 7:goto ga
case 8:goto gb
case 9:goto gc
case 10:goto gd
case 11:goto ge
case 12:goto gf
case 13:goto gg
case 14:goto gh
case 15:goto gi
case 16:goto gj
case 17:goto gk
case 18:goto gl
case 19:goto gm
case 20:goto gn
case 21:goto gp
case 22:goto gq
case 23:goto gr
case 24:goto gs
case 25:goto gt
case 26:goto gu
default:case 29:goto gv
case 30:goto gw
}
*_i32(a,uint32(d))=186
l:ad=1
A:q=ad
f:dx= *_i32(a,uint32(u)+12)
switch dx-22{case 0:goto gx
case 1:goto gy
default:}
if dx==186{goto ax
}
dy=dx
bi=bc
aM:hZ=c7+base.I32_wrap_i64(q)
if 0<bi{c7=hZ
bc=bi
goto f5
}
dz=dy
h0=hZ
goto cy
B:ov=int32(*_u8(a,uint32(aE&255)+uint32(_consts[166])))
if ov&70==0{ad=K
goto A
}
*_i32(a,uint32(d))=186
dw=base.I32_wrap_i64(K)+j+1
kS=K
gz:kT=kS+1
ow=int32(*_u8(a,uint32(dw)))
ox=int32(*_u8(a,uint32(ow)+uint32(_consts[166])))
if ox&70!=0{dw=dw+1
kS=kT
goto gz
}
ad=kT
goto A
S:bg=0
bV=bQ
bh=hA
aB=hz
gA:if uint32((bh-58)&255)<=245{goto gB
}
hQ=aB
gC:ot=int32(*_u8(a,uint32(bg+(j+1))))
bg=bg+1
bV=bV+1
bh=ot
aB=hQ
goto gA
s:dn=j+base.I32_wrap_i64(J)
kP=J-1
gD:kQ=kP+1
or=int32(*_u8(a,uint32(dn)))
os=int32(*_u8(a,uint32(or)+uint32(_consts[166])))
if os&70!=0{dn=dn+1
kP=kQ
goto gD
}
*_i32(a,uint32(d))=60
q=kQ
goto f
aN: *_i32(a,uint32(d))=110
goto l
gv: *_i32(a,uint32(d))=186
q=0
goto f
gw:op=int32(*_u8(a,uint32(j)+1))
if op!=187{J=aW
goto s
}
oq=int32(*_u8(a,uint32(j)+2))
if oq!=191{J=aW
goto s
}
*_i32(a,uint32(d))=184
q=3
goto f
f6:on=int32(*_u8(a,uint32(j)+1))
if on!=39{J=aW
goto s
}
*_i32(a,uint32(d))=155
hM=j+1
kL=1
gE:bU=kL+1
dk=hM+1
hN=int32(*_u8(a,uint32(dk)))
oo=int32(*_u8(a,uint32(hN)+uint32(_consts[166])))
if oo&8!=0{hM=dk
kL=bU
goto gE
}
if hN==39{goto gF
}
gG: *_i32(a,uint32(d))=186
dl=dk
fy=bU
gH:dm=int32(*_u8(a,uint32(dl)))
if dm==0{goto aO
}
if dm==39{goto aO
}
dl=dl+1
fy=fy+1
goto gH
f7:oc=int32(*_u8(a,uint32(j)+1))
od=int32(*_u8(a,uint32(oc)+uint32(_consts[172])))
if 2<uint32(od){J=aW
goto s
}
dg=j+2
kI=1
gI:y=kI+1
hG=int32(*_u8(a,uint32(dg)))
oe=int32(*_u8(a,uint32(hG)+uint32(_consts[172])))
if uint32(oe)<3{dg=dg+1
kI=y
goto gI
}
of=int32(*_u8(a,uint32(hG)+uint32(_consts[166])))
if of&70!=0{goto gJ
}
*_i32(a,uint32(d))=60
og=int32(*_u8(a,uint32(j+base.I32_wrap_i64(y)-1)))
q1=int64(*_u8(a,uint32(og)+uint32(_consts[161])))
hH=int32(*_u8(a,uint32(j)))
q2=int64(*_u8(a,uint32(hH)+uint32(_consts[161])))
q3=base.I64_rem_s(y^(q1*3^q2<<2),int64(127))
hI=int32(*_u8(a,uint32(base.I32_wrap_i64(q3))+uint32(_consts[173])))
if hI!=0{goto gK
}
aP:q=y
goto f
f8: *_i32(a,uint32(d))=157
hC=int32(*_u8(a,uint32(j)+1))
if hC==0{goto gL
}
hD=hC
I=1
ab=bQ
gM:de=hD&255
n9=int32(*_u8(a,uint32(de)+uint32(_consts[166])))
if n9&70!=0{goto gN
}
if de!=40{goto aQ
}
if ab<=0{goto aQ
}
df=j+base.I32_wrap_i64(I)+1
fu=I+1
gO:be=int32(*_u8(a,uint32(df)))
if be==0{goto gP
}
kE=fu+1
if be!=41{goto gQ
}
gR:if be==41{ad=kE
goto A
}
gP: *_i32(a,uint32(d))=186
q=fu
goto f
f9: *_i32(a,uint32(d))=157
dd=j+1
kC=bQ
gS:kD=kC+1
n8=int32(*_u8(a,uint32(dd)))
if 246<=uint32((n8-58)&255){dd=dd+1
kC=kD
goto gS
}
ad=kD
goto A
gT:dc=j+1
ft=1
gU:hB=int32(*_u8(a,uint32(dc)))
if hB==0{goto gV
}
kB=ft+1
if hB!=93{dc=dc+1
ft=kB
goto gU
}
*_i32(a,uint32(d))=60
q=kB
goto f
aL:hz=156
*_i32(a,uint32(d))=hz
hA=int32(*_u8(a,uint32(j)))
if hA!=48{goto S
}
n4=int32(*_u8(a,uint32(j)+1))
if n4|32!=120{goto S
}
n5=int32(*_u8(a,uint32(j)+2))
n6=int32(*_u8(a,uint32(n5)+uint32(_consts[166])))
if n6&8==0{goto S
}
da=j+3
fs=3
gW:db=int32(*_u8(a,uint32(da)))
n7=int32(*_u8(a,uint32(db)+uint32(_consts[166])))
if n7&8==0{goto gX
}
gY:da=da+1
fs=fs+1
goto gW
gu:n3=int32(*_u8(a,uint32(j)+1))
if 245<uint32((n3-58)&255){goto aL
}
*_i32(a,uint32(d))=142
goto l
gZ:if aA==39{goto g0
}
*_i32(a,uint32(d))=60
q=bS
goto f
aR: *_i32(a,uint32(d))=186
q=kA
goto f
g1:fq=1
hx=hs
g2:if aA==hx&255{goto g3
}
kz=fq
g4:fr=kz+1
hy=int32(*_u8(a,uint32(j+base.I32_wrap_i64(fr))))
if hy!=0{fq=fr
hx=hy
goto g2
}
kA=fr
goto aR
gt: *_i32(a,uint32(d))=115
goto l
gs: *_i32(a,uint32(d))=103
goto l
gr: *_i32(a,uint32(d))=25
goto l
gd:n1=int32(*_u8(a,uint32(j)+1))
if n1!=124{goto g5
}
*_i32(a,uint32(d))=112
q=2
goto f
gi:n0=int32(*_u8(a,uint32(j)+1))
if n0!=61{goto g6
}
*_i32(a,uint32(d))=53
q=2
goto f
gg:nZ=int32(*_u8(a,uint32(j)+1))
switch nZ-61{case 0:goto g7
case 1:goto g8
default:}
*_i32(a,uint32(d))=55
goto l
gf:nY=int32(*_u8(a,uint32(j)+1))
switch nY-60{case 0:goto g9
case 1:goto ha
case 2:goto hb
default:}
*_i32(a,uint32(d))=57
goto l
gh: *_i32(a,uint32(d))=54
nX=int32(*_u8(a,uint32(j)+1))
if nX==61{goto hc
}
ky=1
hd:q=ky
goto f
gq: *_i32(a,uint32(d))=111
goto l
gj:nV=int32(*_u8(a,uint32(j)+1))
if nV!=42{goto aN
}
hu=int32(*_u8(a,uint32(j)+2))
if hu==0{goto aN
}
bd=j+3
bR=3
hv=hu
he:if hv&255==42{goto hf
}
hg:hw=int32(*_u8(a,uint32(bd)))
if hw==0{kx=bR
goto aS
}
bd=bd+1
bR=bR+1
hv=hw
goto he
gp: *_i32(a,uint32(d))=109
goto l
gn: *_i32(a,uint32(d))=107
goto l
gm: *_i32(a,uint32(d))=1
goto l
gl: *_i32(a,uint32(d))=23
goto l
gk: *_i32(a,uint32(d))=22
goto l
ge:nS=int32(*_u8(a,uint32(j)+1))
switch nS-45{case 0:goto hh
default:case 17:goto hi
}
*_i32(a,uint32(d))=108
goto l
ga:c8=j+1
ku=bQ
hj:kv=ku+1
nQ=int32(*_u8(a,uint32(c8)))
ht=1
nR=int32(*_u8(a,uint32(nQ)+uint32(_consts[166])))
if nR&ht!=0{c8=c8+ht
ku=kv
goto hj
}
*_i32(a,uint32(d))=184
q=kv
goto f
gb:hs=int32(*_u8(a,uint32(j)+1))
if hs!=0{goto g1
}
kA=1
goto aR
gc:if aA!=93{goto gT
}
*_i32(a,uint32(d))=60
q=1
goto f
hi: *_i32(a,uint32(d))=113
nU=int32(*_u8(a,uint32(j)+2))
if nU==62{goto hk
}
kw=2
hl:q=kw
goto f
hh:c9=j+2
fp=2
hm:nT=int32(*_u8(a,uint32(c9)))
switch nT{case 0,10:goto hn
default:}
c9=c9+1
fp=fp+1
goto hm
hn: *_i32(a,uint32(d))=185
q=fp
goto f
hk:kw=3
goto hl
aS: *_i32(a,uint32(d))=185
q=kx
goto f
ho:kx=bR+1
goto aS
hf:nW=int32(*_u8(a,uint32(bd)))
if nW==47{goto ho
}
goto hg
hc:ky=2
goto hd
g9: *_i32(a,uint32(d))=105
q=2
goto f
hb: *_i32(a,uint32(d))=53
q=2
goto f
ha: *_i32(a,uint32(d))=56
q=2
goto f
g8: *_i32(a,uint32(d))=106
q=2
goto f
g7: *_i32(a,uint32(d))=58
q=2
goto f
g6: *_i32(a,uint32(d))=186
goto l
g5: *_i32(a,uint32(d))=104
goto l
g3:bS=fq+1
n2=int32(*_u8(a,uint32(j+base.I32_wrap_i64(bS))))
if n2!=aA{goto gZ
}
kz=bS
goto g4
g0: *_i32(a,uint32(d))=118
q=bS
goto f
gX:if db!=95{K=fs
aE=db
goto B
}
*_i32(a,uint32(d))=183
goto gY
gV: *_i32(a,uint32(d))=186
q=ft
goto f
aT: *_i32(a,uint32(d))=186
q=kH
goto f
gL:kH=1
goto aT
hp:if fx!=0{ad=bT
goto A
}
kH=bT
goto aT
T:goto hp
aU:fw=kG+1
hF=int32(*_u8(a,uint32(j+base.I32_wrap_i64(fw))))
if hF!=0{hD=hF
I=fw
ab=fv
goto gM
}
bT=fw
fx=fv
goto T
gN:kG=I
fv=ab+1
goto aU
aQ:if de!=58{bT=I
fx=ab
goto T
}
kF=I+1
ob=int32(*_u8(a,uint32(j+base.I32_wrap_i64(kF))))
if ob!=58{bT=I
fx=ab
goto T
}
kG=kF
fv=ab
goto aU
gQ:hE=1
oa=int32(*_u8(a,uint32(be)+uint32(_consts[166])))
if oa&hE==0{df=df+hE
fu=kE
goto gO
}
goto gR
gJ:J=y+1
goto s
aV:om=int32(*_u8(a,uint32(bf)+uint32(_consts[174])))
*_i32(a,uint32(d))=om
goto aP
gK:hJ=hI
hq:bf=hJ&255
q4=int64(*_u8(a,uint32(bf)+uint32(_consts[175])))
if y!=q4{goto I
}
dh=int32(*_u16(a,uint32(bf<<1)+uint32(_consts[176])))
oh=int32(*_u8(a,uint32(dh)+uint32(_consts[177])))
if hH&223!=oh{goto I
}
oi=int32(*_u8(a,uint32(dh)+uint32(_consts[178])))
oj=int32(*_u8(a,uint32(j)+1))
if oi!=oj&223{goto I
}
if y<3{goto aV
}
kJ=y-2
di=j+2
dj=dh+24560834
hr:ok=int32(*_u8(a,uint32(dj)))
ol=int32(*_u8(a,uint32(di)))
if ok!=ol&223{goto I
}
hK=1
kK=kJ-1
if kK!=0{kJ=kK
di=di+hK
dj=dj+hK
goto hr
}
goto aV
I:hL=int32(*_u8(a,uint32(bf)+uint32(_consts[179])))
if hL!=0{hJ=hL
goto hq
}
goto aP
aW:q=kO+kN
goto f
gF:kM=1
if bU&kM==0{kN=bU
kO=kM
goto aW
}
goto gG
hs:kN=fy
kO=base.I64_extend_i32_u(base.B2i32(dm!=0))
goto aW
aO:goto hs
aX:if(aD|32)&255!=101{K=ac
aE=aD
goto B
}
hW=j+hU
hX=int32(*_u8(a,uint32(hW+1)))
if uint32((hX-58)&255)<=245{goto ht
}
hu:if hV==156{goto hv
}
hw:du=base.I32_wrap_i64(ac)+j+2
fC=ac+2
hx:dv=int32(*_u8(a,uint32(du)))
if uint32((dv-58)&255)<=245{goto hy
}
hz:du=du+1
fC=fC+1
goto hx
aY:aC=hR
fA=bV
dq=154
dr=aB
do=aC
fz=fA
dp=dq
hS=dr
aZ:if do==0{goto hA
}
ds=base.I32_wrap_i64(fz)
kR=fz
hB:hT=ds+1
fB=kR+1
dt=int32(*_u8(a,uint32(ds+(j+1))))
if 245<uint32((dt-58)&255){ds=hT
kR=fB
goto hB
}
if dt&255!=95{hU=hT
ac=fB
aD=dt
hV=hS
goto aX
}
aC=0
fA=fB
dq=183
do=aC
fz=fA
dp=dq
goto aZ
hC:hR=1
goto aY
gB:hO=bh&255
if hO==95{hP=183
*_i32(a,uint32(d))=hP
hQ=hP
goto gC
}
if hO!=46{hU=bg
ac=bV
aD=bh
hV=aB
goto aX
}
if aB!=156{goto hC
}
hR=0
goto aY
hA: *_i32(a,uint32(d))=dp
aC=1
dr=dp
do=aC
hS=dr
goto aZ
ht:switch hX-43{case 0,2:default:K=ac
aE=aD
goto B
}
ou=int32(*_u8(a,uint32(hW+2)))
if uint32((ou-58)&255)<246{K=ac
aE=aD
goto B
}
goto hu
hv: *_i32(a,uint32(d))=154
goto hw
hy:if dv&255==95{*_i32(a,uint32(d))=183
goto hz
}
K=fC
aE=dv
goto B
gy:hY=22
*_i32(a,uint32(u)+12)=hY
dy=hY
bi=bc-1
goto aM
gx:dy=22
bi=bc+1
goto aM
cz:if dz!=186{a6=dA
goto ae
}
goto ax
C:pe=int32(*_u8(a,uint32(aJ&255)+uint32(_consts[166])))
if pe&70==0{ag=O
goto v
}
*_i32(a,uint32(e))=186
dZ=base.I32_wrap_i64(O)+k+1
li=O
hD:lj=li+1
pf=int32(*_u8(a,uint32(dZ)))
pg=int32(*_u8(a,uint32(pf)+uint32(_consts[166])))
if pg&70!=0{dZ=dZ+1
li=lj
goto hD
}
ag=lj
goto v
U:bn=0
b1=bW
bo=ia
aG=h9
hE:if uint32((bo-58)&255)<=245{goto hF
}
ir=aG
hG:pc=int32(*_u8(a,uint32(bn+(k+1))))
bn=bn+1
b1=b1+1
bo=pc
aG=ir
goto hE
p:dQ=k+base.I32_wrap_i64(N)
lf=N-1
hH:lg=lf+1
pa=int32(*_u8(a,uint32(dQ)))
pb=int32(*_u8(a,uint32(pa)+uint32(_consts[166])))
if pb&70!=0{dQ=dQ+1
lf=lg
goto hH
}
*_i32(a,uint32(e))=60
r=lg
goto c
a0: *_i32(a,uint32(e))=110
goto i
cZ: *_i32(a,uint32(e))=186
r=0
goto c
c0:o8=int32(*_u8(a,uint32(k)+1))
if o8!=187{N=aX
goto p
}
o9=int32(*_u8(a,uint32(k)+2))
if o9!=191{N=aX
goto p
}
*_i32(a,uint32(e))=184
r=3
goto c
cB:o6=int32(*_u8(a,uint32(k)+1))
if o6!=39{N=aX
goto p
}
*_i32(a,uint32(e))=155
in=k+1
lb=1
hI:b0=lb+1
dN=in+1
io=int32(*_u8(a,uint32(dN)))
o7=int32(*_u8(a,uint32(io)+uint32(_consts[166])))
if o7&8!=0{in=dN
lb=b0
goto hI
}
if io==39{goto hJ
}
hK: *_i32(a,uint32(e))=186
dO=dN
fM=b0
hL:dP=int32(*_u8(a,uint32(dO)))
if dP==0{goto a1
}
if dP==39{goto a1
}
dO=dO+1
fM=fM+1
goto hL
cC:oV=int32(*_u8(a,uint32(k)+1))
oW=int32(*_u8(a,uint32(oV)+uint32(_consts[172])))
if 2<uint32(oW){N=aX
goto p
}
dJ=k+2
k8=1
hM:z=k8+1
ih=int32(*_u8(a,uint32(dJ)))
oX=int32(*_u8(a,uint32(ih)+uint32(_consts[172])))
if uint32(oX)<3{dJ=dJ+1
k8=z
goto hM
}
oY=int32(*_u8(a,uint32(ih)+uint32(_consts[166])))
if oY&70!=0{goto hN
}
*_i32(a,uint32(e))=60
oZ=int32(*_u8(a,uint32(k+base.I32_wrap_i64(z)-1)))
q5=int64(*_u8(a,uint32(oZ)+uint32(_consts[161])))
ii=int32(*_u8(a,uint32(k)))
q6=int64(*_u8(a,uint32(ii)+uint32(_consts[161])))
q7=base.I64_rem_s(z^(q5*3^q6<<2),int64(127))
ij=int32(*_u8(a,uint32(base.I32_wrap_i64(q7))+uint32(_consts[173])))
if ij!=0{goto hO
}
a2:r=z
goto c
cD: *_i32(a,uint32(e))=157
ic=int32(*_u8(a,uint32(k)+1))
if ic==0{goto hP
}
id=ic
L=1
ae=bW
hQ:dH=id&255
oS=int32(*_u8(a,uint32(dH)+uint32(_consts[166])))
if oS&70!=0{goto hR
}
if dH!=40{goto a3
}
if ae<=0{goto a3
}
dI=k+base.I32_wrap_i64(L)+1
fI=L+1
hS:bl=int32(*_u8(a,uint32(dI)))
if bl==0{goto hT
}
k4=fI+1
if bl!=41{goto hU
}
hV:if bl==41{ag=k4
goto v
}
hT: *_i32(a,uint32(e))=186
r=fI
goto c
cE: *_i32(a,uint32(e))=157
dG=k+1
k2=bW
hW:k3=k2+1
oR=int32(*_u8(a,uint32(dG)))
if 246<=uint32((oR-58)&255){dG=dG+1
k2=k3
goto hW
}
ag=k3
goto v
hX:dF=k+1
fH=1
hY:ib=int32(*_u8(a,uint32(dF)))
if ib==0{goto hZ
}
k1=fH+1
if ib!=93{dF=dF+1
fH=k1
goto hY
}
*_i32(a,uint32(e))=60
r=k1
goto c
ag:h9=156
*_i32(a,uint32(e))=h9
ia=int32(*_u8(a,uint32(k)))
if ia!=48{goto U
}
oN=int32(*_u8(a,uint32(k)+1))
if oN|32!=120{goto U
}
oO=int32(*_u8(a,uint32(k)+2))
oP=int32(*_u8(a,uint32(oO)+uint32(_consts[166])))
if oP&8==0{goto U
}
dD=k+3
fG=3
h0:dE=int32(*_u8(a,uint32(dD)))
oQ=int32(*_u8(a,uint32(dE)+uint32(_consts[166])))
if oQ&8==0{goto h1
}
h2:dD=dD+1
fG=fG+1
goto h0
cY:oM=int32(*_u8(a,uint32(k)+1))
if 245<uint32((oM-58)&255){goto ag
}
*_i32(a,uint32(e))=142
goto i
h3:if aF==39{goto h4
}
*_i32(a,uint32(e))=60
r=bY
goto c
a4: *_i32(a,uint32(e))=186
r=k0
goto c
h5:fE=1
h7=h2
h6:if aF==h7&255{goto h7
}
kZ=fE
h8:fF=kZ+1
h8=int32(*_u8(a,uint32(k+base.I32_wrap_i64(fF))))
if h8!=0{fE=fF
h7=h8
goto h6
}
k0=fF
goto a4
cX: *_i32(a,uint32(e))=115
goto i
cW: *_i32(a,uint32(e))=103
goto i
cV: *_i32(a,uint32(e))=25
goto i
cI:oK=int32(*_u8(a,uint32(k)+1))
if oK!=124{goto h9
}
*_i32(a,uint32(e))=112
r=2
goto c
cN:oJ=int32(*_u8(a,uint32(k)+1))
if oJ!=61{goto ia
}
*_i32(a,uint32(e))=53
r=2
goto c
cL:oI=int32(*_u8(a,uint32(k)+1))
switch oI-61{case 0:goto ib
case 1:goto ic
default:}
*_i32(a,uint32(e))=55
goto i
cK:oH=int32(*_u8(a,uint32(k)+1))
switch oH-60{case 0:goto id
case 1:goto ie
case 2:goto ig
default:}
*_i32(a,uint32(e))=57
goto i
cM: *_i32(a,uint32(e))=54
oG=int32(*_u8(a,uint32(k)+1))
if oG==61{goto ih
}
kY=1
ii:r=kY
goto c
cU: *_i32(a,uint32(e))=111
goto i
cO:oE=int32(*_u8(a,uint32(k)+1))
if oE!=42{goto a0
}
h4=int32(*_u8(a,uint32(k)+2))
if h4==0{goto a0
}
bk=k+3
bX=3
h5=h4
ij:if h5&255==42{goto ik
}
il:h6=int32(*_u8(a,uint32(bk)))
if h6==0{kX=bX
goto a5
}
bk=bk+1
bX=bX+1
h5=h6
goto ij
cT: *_i32(a,uint32(e))=109
goto i
cS: *_i32(a,uint32(e))=107
goto i
cR: *_i32(a,uint32(e))=1
goto i
cQ: *_i32(a,uint32(e))=23
goto i
cP: *_i32(a,uint32(e))=22
goto i
cJ:oB=int32(*_u8(a,uint32(k)+1))
switch oB-45{case 0:goto im
default:case 17:goto in
}
*_i32(a,uint32(e))=108
goto i
cF:dB=k+1
kU=bW
io:kV=kU+1
oz=int32(*_u8(a,uint32(dB)))
h3=1
oA=int32(*_u8(a,uint32(oz)+uint32(_consts[166])))
if oA&h3!=0{dB=dB+h3
kU=kV
goto io
}
*_i32(a,uint32(e))=184
r=kV
goto c
cG:h2=int32(*_u8(a,uint32(k)+1))
if h2!=0{goto h5
}
k0=1
goto a4
cH:if aF!=93{goto hX
}
*_i32(a,uint32(e))=60
r=1
goto c
in: *_i32(a,uint32(e))=113
oD=int32(*_u8(a,uint32(k)+2))
if oD==62{goto ip
}
kW=2
iq:r=kW
goto c
im:dC=k+2
fD=2
ir:oC=int32(*_u8(a,uint32(dC)))
switch oC{case 0,10:goto is
default:}
dC=dC+1
fD=fD+1
goto ir
is: *_i32(a,uint32(e))=185
r=fD
goto c
ip:kW=3
goto iq
a5: *_i32(a,uint32(e))=185
r=kX
goto c
it:kX=bX+1
goto a5
ik:oF=int32(*_u8(a,uint32(bk)))
if oF==47{goto it
}
goto il
ih:kY=2
goto ii
id: *_i32(a,uint32(e))=105
r=2
goto c
ig: *_i32(a,uint32(e))=53
r=2
goto c
ie: *_i32(a,uint32(e))=56
r=2
goto c
ic: *_i32(a,uint32(e))=106
r=2
goto c
ib: *_i32(a,uint32(e))=58
r=2
goto c
ia: *_i32(a,uint32(e))=186
goto i
h9: *_i32(a,uint32(e))=104
goto i
h7:bY=fE+1
oL=int32(*_u8(a,uint32(k+base.I32_wrap_i64(bY))))
if oL!=aF{goto h3
}
kZ=bY
goto h8
h4: *_i32(a,uint32(e))=118
r=bY
goto c
h1:if dE!=95{O=fG
aJ=dE
goto C
}
*_i32(a,uint32(e))=183
goto h2
hZ: *_i32(a,uint32(e))=186
r=fH
goto c
a6: *_i32(a,uint32(e))=186
r=k7
goto c
hP:k7=1
goto a6
iu:if fL!=0{ag=bZ
goto v
}
k7=bZ
goto a6
V:goto iu
a7:fK=k6+1
ig=int32(*_u8(a,uint32(k+base.I32_wrap_i64(fK))))
if ig!=0{id=ig
L=fK
ae=fJ
goto hQ
}
bZ=fK
fL=fJ
goto V
hR:k6=L
fJ=ae+1
goto a7
a3:if dH!=58{bZ=L
fL=ae
goto V
}
k5=L+1
oU=int32(*_u8(a,uint32(k+base.I32_wrap_i64(k5))))
if oU!=58{bZ=L
fL=ae
goto V
}
k6=k5
fJ=ae
goto a7
hU:ie=1
oT=int32(*_u8(a,uint32(bl)+uint32(_consts[166])))
if oT&ie==0{dI=dI+ie
fI=k4
goto hS
}
goto hV
hN:N=z+1
goto p
a8:o5=int32(*_u8(a,uint32(bm)+uint32(_consts[174])))
*_i32(a,uint32(e))=o5
goto a2
hO:ik=ij
iv:bm=ik&255
q8=int64(*_u8(a,uint32(bm)+uint32(_consts[175])))
if z!=q8{goto J
}
dK=int32(*_u16(a,uint32(bm<<1)+uint32(_consts[176])))
o0=int32(*_u8(a,uint32(dK)+uint32(_consts[177])))
if ii&223!=o0{goto J
}
o1=int32(*_u8(a,uint32(dK)+uint32(_consts[178])))
o2=int32(*_u8(a,uint32(k)+1))
if o1!=o2&223{goto J
}
if z<3{goto a8
}
k9=z-2
dL=k+2
dM=dK+24560834
iw:o3=int32(*_u8(a,uint32(dM)))
o4=int32(*_u8(a,uint32(dL)))
if o3!=o4&223{goto J
}
il=1
la=k9-1
if la!=0{k9=la
dL=dL+il
dM=dM+il
goto iw
}
goto a8
J:im=int32(*_u8(a,uint32(bm)+uint32(_consts[179])))
if im!=0{ik=im
goto iv
}
goto a2
a9:r=le+ld
goto c
hJ:lc=1
if b0&lc==0{ld=b0
le=lc
goto a9
}
goto hK
ix:ld=fM
le=base.I64_extend_i32_u(base.B2i32(dP!=0))
goto a9
a1:goto ix
ba:if(aI|32)&255!=101{O=af
aJ=aI
goto C
}
ix=k+iv
iy=int32(*_u8(a,uint32(ix+1)))
if uint32((iy-58)&255)<=245{goto iy
}
iz:if iw==156{goto iA
}
iB:dX=base.I32_wrap_i64(af)+k+2
fQ=af+2
iC:dY=int32(*_u8(a,uint32(dX)))
if uint32((dY-58)&255)<=245{goto iD
}
iE:dX=dX+1
fQ=fQ+1
goto iC
bb:aH=is
fO=b1
dT=154
dU=aG
dR=aH
fN=fO
dS=dT
it=dU
bc:if dR==0{goto iF
}
dV=base.I32_wrap_i64(fN)
lh=fN
iG:iu=dV+1
fP=lh+1
dW=int32(*_u8(a,uint32(dV+(k+1))))
if 245<uint32((dW-58)&255){dV=iu
lh=fP
goto iG
}
if dW&255!=95{iv=iu
af=fP
aI=dW
iw=it
goto ba
}
aH=0
fO=fP
dT=183
dR=aH
fN=fO
dS=dT
goto bc
iH:is=1
goto bb
hF:ip=bo&255
if ip==95{iq=183
*_i32(a,uint32(e))=iq
ir=iq
goto hG
}
if ip!=46{iv=bn
af=b1
aI=bo
iw=aG
goto ba
}
if aG!=156{goto iH
}
is=0
goto bb
iF: *_i32(a,uint32(e))=dS
aH=1
dU=dS
dR=aH
it=dU
goto bc
iy:switch iy-43{case 0,2:default:O=af
aJ=aI
goto C
}
pd=int32(*_u8(a,uint32(ix+2)))
if uint32((pd-58)&255)<246{O=af
aJ=aI
goto C
}
goto iz
iA: *_i32(a,uint32(e))=154
goto iB
iD:if dY&255==95{*_i32(a,uint32(e))=183
goto iE
}
O=fQ
aJ=dY
goto C
D:pY=int32(*_u8(a,uint32(aO&255)+uint32(_consts[166])))
if pY&70==0{aj=R
goto w
}
*_i32(a,uint32(f))=186
eq=base.I32_wrap_i64(R)+l+1
lI=R
iI:lJ=lI+1
pZ=int32(*_u8(a,uint32(eq)))
p0=int32(*_u8(a,uint32(pZ)+uint32(_consts[166])))
if p0&70!=0{eq=eq+1
lI=lJ
goto iI
}
aj=lJ
goto w
W:bs=0
b7=b2
bt=iJ
aL=iI
iJ:if uint32((bt-58)&255)<=245{goto iK
}
iZ=aL
iL:pW=int32(*_u8(a,uint32(bs+(l+1))))
bs=bs+1
b7=b7+1
bt=pW
aL=iZ
goto iJ
q:eh=l+base.I32_wrap_i64(Q)
lF=Q-1
iM:lG=lF+1
pU=int32(*_u8(a,uint32(eh)))
pV=int32(*_u8(a,uint32(pU)+uint32(_consts[166])))
if pV&70!=0{eh=eh+1
lF=lG
goto iM
}
*_i32(a,uint32(f))=60
s=lG
goto d
bd: *_i32(a,uint32(f))=110
goto j
dq: *_i32(a,uint32(f))=186
s=0
goto d
dr:pS=int32(*_u8(a,uint32(l)+1))
if pS!=187{Q=aY
goto q
}
pT=int32(*_u8(a,uint32(l)+2))
if pT!=191{Q=aY
goto q
}
*_i32(a,uint32(f))=184
s=3
goto d
c2:pQ=int32(*_u8(a,uint32(l)+1))
if pQ!=39{Q=aY
goto q
}
*_i32(a,uint32(f))=155
iV=l+1
lB=1
iN:b6=lB+1
ee=iV+1
iW=int32(*_u8(a,uint32(ee)))
pR=int32(*_u8(a,uint32(iW)+uint32(_consts[166])))
if pR&8!=0{iV=ee
lB=b6
goto iN
}
if iW==39{goto iO
}
iP: *_i32(a,uint32(f))=186
ef=ee
f0=b6
iQ:eg=int32(*_u8(a,uint32(ef)))
if eg==0{goto be
}
if eg==39{goto be
}
ef=ef+1
f0=f0+1
goto iQ
c3:pF=int32(*_u8(a,uint32(l)+1))
pG=int32(*_u8(a,uint32(pF)+uint32(_consts[172])))
if 2<uint32(pG){Q=aY
goto q
}
ea=l+2
ly=1
iR:A=ly+1
iP=int32(*_u8(a,uint32(ea)))
pH=int32(*_u8(a,uint32(iP)+uint32(_consts[172])))
if uint32(pH)<3{ea=ea+1
ly=A
goto iR
}
pI=int32(*_u8(a,uint32(iP)+uint32(_consts[166])))
if pI&70!=0{goto iS
}
*_i32(a,uint32(f))=60
pJ=int32(*_u8(a,uint32(l+base.I32_wrap_i64(A)-1)))
q9=int64(*_u8(a,uint32(pJ)+uint32(_consts[161])))
iQ=int32(*_u8(a,uint32(l)))
ra=int64(*_u8(a,uint32(iQ)+uint32(_consts[161])))
rb=base.I64_rem_s(A^(q9*3^ra<<2),int64(127))
iR=int32(*_u8(a,uint32(base.I32_wrap_i64(rb))+uint32(_consts[173])))
if iR!=0{goto iT
}
bf:s=A
goto d
c4: *_i32(a,uint32(f))=157
iL=int32(*_u8(a,uint32(l)+1))
if iL==0{goto iU
}
iM=iL
P=1
ah=b2
iV:d8=iM&255
pC=int32(*_u8(a,uint32(d8)+uint32(_consts[166])))
if pC&70!=0{goto iW
}
if d8!=40{goto bg
}
if ah<=0{goto bg
}
d9=l+base.I32_wrap_i64(P)+1
fW=P+1
iX:bq=int32(*_u8(a,uint32(d9)))
if bq==0{goto iY
}
lu=fW+1
if bq!=41{goto iZ
}
i0:if bq==41{aj=lu
goto w
}
iY: *_i32(a,uint32(f))=186
s=fW
goto d
c5: *_i32(a,uint32(f))=157
d7=l+1
ls=b2
i1:lt=ls+1
pB=int32(*_u8(a,uint32(d7)))
if 246<=uint32((pB-58)&255){d7=d7+1
ls=lt
goto i1
}
aj=lt
goto w
i2:d6=l+1
fV=1
i3:iK=int32(*_u8(a,uint32(d6)))
if iK==0{goto i4
}
lr=fV+1
if iK!=93{d6=d6+1
fV=lr
goto i3
}
*_i32(a,uint32(f))=60
s=lr
goto d
ah:iI=156
*_i32(a,uint32(f))=iI
iJ=int32(*_u8(a,uint32(l)))
if iJ!=48{goto W
}
px=int32(*_u8(a,uint32(l)+1))
if px|32!=120{goto W
}
py=int32(*_u8(a,uint32(l)+2))
pz=int32(*_u8(a,uint32(py)+uint32(_consts[166])))
if pz&8==0{goto W
}
d4=l+3
fU=3
i5:d5=int32(*_u8(a,uint32(d4)))
pA=int32(*_u8(a,uint32(d5)+uint32(_consts[166])))
if pA&8==0{goto i6
}
i7:d4=d4+1
fU=fU+1
goto i5
dp:pw=int32(*_u8(a,uint32(l)+1))
if 245<uint32((pw-58)&255){goto ah
}
*_i32(a,uint32(f))=142
goto j
i8:if aK==39{goto i9
}
*_i32(a,uint32(f))=60
s=b4
goto d
bh: *_i32(a,uint32(f))=186
s=lq
goto d
ja:fS=1
iG=iB
jb:if aK==iG&255{goto jc
}
lp=fS
jd:fT=lp+1
iH=int32(*_u8(a,uint32(l+base.I32_wrap_i64(fT))))
if iH!=0{fS=fT
iG=iH
goto jb
}
lq=fT
goto bh
do: *_i32(a,uint32(f))=115
goto j
dn: *_i32(a,uint32(f))=103
goto j
dm: *_i32(a,uint32(f))=25
goto j
c9:pu=int32(*_u8(a,uint32(l)+1))
if pu!=124{goto je
}
*_i32(a,uint32(f))=112
s=2
goto d
de:pt=int32(*_u8(a,uint32(l)+1))
if pt!=61{goto jf
}
*_i32(a,uint32(f))=53
s=2
goto d
dc:ps=int32(*_u8(a,uint32(l)+1))
switch ps-61{case 0:goto jg
case 1:goto jh
default:}
*_i32(a,uint32(f))=55
goto j
db:pr=int32(*_u8(a,uint32(l)+1))
switch pr-60{case 0:goto ji
case 1:goto jj
case 2:goto jk
default:}
*_i32(a,uint32(f))=57
goto j
dd: *_i32(a,uint32(f))=54
pq=int32(*_u8(a,uint32(l)+1))
if pq==61{goto jl
}
lo=1
jm:s=lo
goto d
dl: *_i32(a,uint32(f))=111
goto j
df:po=int32(*_u8(a,uint32(l)+1))
if po!=42{goto bd
}
iD=int32(*_u8(a,uint32(l)+2))
if iD==0{goto bd
}
bp=l+3
b3=3
iE=iD
jn:if iE&255==42{goto jo
}
jp:iF=int32(*_u8(a,uint32(bp)))
if iF==0{ln=b3
goto bi
}
bp=bp+1
b3=b3+1
iE=iF
goto jn
dk: *_i32(a,uint32(f))=109
goto j
dj: *_i32(a,uint32(f))=107
goto j
di: *_i32(a,uint32(f))=1
goto j
dh: *_i32(a,uint32(f))=23
goto j
dg: *_i32(a,uint32(f))=22
goto j
da:pl=int32(*_u8(a,uint32(l)+1))
switch pl-45{case 0:goto jq
default:case 17:goto jr
}
*_i32(a,uint32(f))=108
goto j
c6:d2=l+1
lk=b2
js:ll=lk+1
pj=int32(*_u8(a,uint32(d2)))
iC=1
pk=int32(*_u8(a,uint32(pj)+uint32(_consts[166])))
if pk&iC!=0{d2=d2+iC
lk=ll
goto js
}
*_i32(a,uint32(f))=184
s=ll
goto d
c7:iB=int32(*_u8(a,uint32(l)+1))
if iB!=0{goto ja
}
lq=1
goto bh
c8:if aK!=93{goto i2
}
*_i32(a,uint32(f))=60
s=1
goto d
jr: *_i32(a,uint32(f))=113
pn=int32(*_u8(a,uint32(l)+2))
if pn==62{goto jt
}
lm=2
ju:s=lm
goto d
jq:d3=l+2
fR=2
jv:pm=int32(*_u8(a,uint32(d3)))
switch pm{case 0,10:goto jw
default:}
d3=d3+1
fR=fR+1
goto jv
jw: *_i32(a,uint32(f))=185
s=fR
goto d
jt:lm=3
goto ju
bi: *_i32(a,uint32(f))=185
s=ln
goto d
jx:ln=b3+1
goto bi
jo:pp=int32(*_u8(a,uint32(bp)))
if pp==47{goto jx
}
goto jp
jl:lo=2
goto jm
ji: *_i32(a,uint32(f))=105
s=2
goto d
jk: *_i32(a,uint32(f))=53
s=2
goto d
jj: *_i32(a,uint32(f))=56
s=2
goto d
jh: *_i32(a,uint32(f))=106
s=2
goto d
jg: *_i32(a,uint32(f))=58
s=2
goto d
jf: *_i32(a,uint32(f))=186
goto j
je: *_i32(a,uint32(f))=104
goto j
jc:b4=fS+1
pv=int32(*_u8(a,uint32(l+base.I32_wrap_i64(b4))))
if pv!=aK{goto i8
}
lp=b4
goto jd
i9: *_i32(a,uint32(f))=118
s=b4
goto d
i6:if d5!=95{R=fU
aO=d5
goto D
}
*_i32(a,uint32(f))=183
goto i7
i4: *_i32(a,uint32(f))=186
s=fV
goto d
bj: *_i32(a,uint32(f))=186
s=lx
goto d
iU:lx=1
goto bj
jy:if fZ!=0{aj=b5
goto w
}
lx=b5
goto bj
X:goto jy
bk:fY=lw+1
iO=int32(*_u8(a,uint32(l+base.I32_wrap_i64(fY))))
if iO!=0{iM=iO
P=fY
ah=fX
goto iV
}
b5=fY
fZ=fX
goto X
iW:lw=P
fX=ah+1
goto bk
bg:if d8!=58{b5=P
fZ=ah
goto X
}
lv=P+1
pE=int32(*_u8(a,uint32(l+base.I32_wrap_i64(lv))))
if pE!=58{b5=P
fZ=ah
goto X
}
lw=lv
fX=ah
goto bk
iZ:iN=1
pD=int32(*_u8(a,uint32(bq)+uint32(_consts[166])))
if pD&iN==0{d9=d9+iN
fW=lu
goto iX
}
goto i0
iS:Q=A+1
goto q
bl:pP=int32(*_u8(a,uint32(br)+uint32(_consts[174])))
*_i32(a,uint32(f))=pP
goto bf
iT:iS=iR
jz:br=iS&255
rc=int64(*_u8(a,uint32(br)+uint32(_consts[175])))
if A!=rc{goto K
}
eb=int32(*_u16(a,uint32(br<<1)+uint32(_consts[176])))
pK=int32(*_u8(a,uint32(eb)+uint32(_consts[177])))
if iQ&223!=pK{goto K
}
pL=int32(*_u8(a,uint32(eb)+uint32(_consts[178])))
pM=int32(*_u8(a,uint32(l)+1))
if pL!=pM&223{goto K
}
if A<3{goto bl
}
lz=A-2
ec=l+2
ed=eb+24560834
jA:pN=int32(*_u8(a,uint32(ed)))
pO=int32(*_u8(a,uint32(ec)))
if pN!=pO&223{goto K
}
iT=1
lA=lz-1
if lA!=0{lz=lA
ec=ec+iT
ed=ed+iT
goto jA
}
goto bl
K:iU=int32(*_u8(a,uint32(br)+uint32(_consts[179])))
if iU!=0{iS=iU
goto jz
}
goto bf
bm:s=lE+lD
goto d
iO:lC=1
if b6&lC==0{lD=b6
lE=lC
goto bm
}
goto iP
jB:lD=f0
lE=base.I64_extend_i32_u(base.B2i32(eg!=0))
goto bm
be:goto jB
bn:if(aN|32)&255!=101{R=ai
aO=aN
goto D
}
i5=l+i3
i6=int32(*_u8(a,uint32(i5+1)))
if uint32((i6-58)&255)<=245{goto jC
}
jD:if i4==156{goto jE
}
jF:eo=base.I32_wrap_i64(ai)+l+2
f4=ai+2
jG:ep=int32(*_u8(a,uint32(eo)))
if uint32((ep-58)&255)<=245{goto jH
}
jI:eo=eo+1
f4=f4+1
goto jG
bo:aM=i0
f2=b7
ek=154
el=aL
ei=aM
f1=f2
ej=ek
i1=el
bp:if ei==0{goto jJ
}
em=base.I32_wrap_i64(f1)
lH=f1
jK:i2=em+1
f3=lH+1
en=int32(*_u8(a,uint32(em+(l+1))))
if 245<uint32((en-58)&255){em=i2
lH=f3
goto jK
}
if en&255!=95{i3=i2
ai=f3
aN=en
i4=i1
goto bn
}
aM=0
f2=f3
ek=183
ei=aM
f1=f2
ej=ek
goto bp
jL:i0=1
goto bo
iK:iX=bt&255
if iX==95{iY=183
*_i32(a,uint32(f))=iY
iZ=iY
goto iL
}
if iX!=46{i3=bs
ai=b7
aN=bt
i4=aL
goto bn
}
if aL!=156{goto jL
}
i0=0
goto bo
jJ: *_i32(a,uint32(f))=ej
aM=1
el=ej
ei=aM
i1=el
goto bp
jC:switch i6-43{case 0,2:default:R=ai
aO=aN
goto D
}
pX=int32(*_u8(a,uint32(i5+2)))
if uint32((pX-58)&255)<246{R=ai
aO=aN
goto D
}
goto jD
jE: *_i32(a,uint32(f))=154
goto jF
jH:if ep&255==95{*_i32(a,uint32(f))=183
goto jI
}
R=f4
aO=ep
goto D
jM:eV=eU
eW=eT
goto ai
E:qH=int32(*_u8(a,uint32(aT&255)+uint32(_consts[166])))
if qH&70==0{am=U
goto x
}
*_i32(a,uint32(g))=186
eS=base.I32_wrap_i64(U)+n+1
mb=U
jN:mc=mb+1
qI=int32(*_u8(a,uint32(eS)))
qJ=int32(*_u8(a,uint32(qI)+uint32(_consts[166])))
if qJ&70!=0{eS=eS+1
mb=mc
goto jN
}
am=mc
goto x
Y:by=0
cd=b8
bz=jf
aQ=je
jO:if uint32((bz-58)&255)<=245{goto jP
}
jv=aQ
jQ:qF=int32(*_u8(a,uint32(by+(n+1))))
by=by+1
cd=cd+1
bz=qF
aQ=jv
goto jO
r:eJ=n+base.I32_wrap_i64(T)
l8=T-1
jR:l9=l8+1
qD=int32(*_u8(a,uint32(eJ)))
qE=int32(*_u8(a,uint32(qD)+uint32(_consts[166])))
if qE&70!=0{eJ=eJ+1
l8=l9
goto jR
}
*_i32(a,uint32(g))=60
t=l9
goto e
bq: *_i32(a,uint32(g))=110
goto k
dR: *_i32(a,uint32(g))=186
t=0
goto e
dS:qB=int32(*_u8(a,uint32(n)+1))
if qB!=187{T=aZ
goto r
}
qC=int32(*_u8(a,uint32(n)+2))
if qC!=191{T=aZ
goto r
}
*_i32(a,uint32(g))=184
t=3
goto e
dt:qz=int32(*_u8(a,uint32(n)+1))
if qz!=39{T=aZ
goto r
}
*_i32(a,uint32(g))=155
jr=n+1
l4=1
jS:cc=l4+1
eG=jr+1
js=int32(*_u8(a,uint32(eG)))
qA=int32(*_u8(a,uint32(js)+uint32(_consts[166])))
if qA&8!=0{jr=eG
l4=cc
goto jS
}
if js==39{goto jT
}
jU: *_i32(a,uint32(g))=186
eH=eG
ge=cc
jV:eI=int32(*_u8(a,uint32(eH)))
if eI==0{goto br
}
if eI==39{goto br
}
eH=eH+1
ge=ge+1
goto jV
du:qo=int32(*_u8(a,uint32(n)+1))
qp=int32(*_u8(a,uint32(qo)+uint32(_consts[172])))
if 2<uint32(qp){T=aZ
goto r
}
eC=n+2
lY=1
jW:B=lY+1
jl=int32(*_u8(a,uint32(eC)))
qq=int32(*_u8(a,uint32(jl)+uint32(_consts[172])))
if uint32(qq)<3{eC=eC+1
lY=B
goto jW
}
qr=int32(*_u8(a,uint32(jl)+uint32(_consts[166])))
if qr&70!=0{goto jX
}
*_i32(a,uint32(g))=60
qs=int32(*_u8(a,uint32(n+base.I32_wrap_i64(B)-1)))
rd=int64(*_u8(a,uint32(qs)+uint32(_consts[161])))
jm=int32(*_u8(a,uint32(n)))
re=int64(*_u8(a,uint32(jm)+uint32(_consts[161])))
rf=base.I64_rem_s(B^(rd*3^re<<2),int64(127))
jn=int32(*_u8(a,uint32(base.I32_wrap_i64(rf))+uint32(_consts[173])))
if jn!=0{goto jY
}
bs:t=B
goto e
dv: *_i32(a,uint32(g))=157
jh=int32(*_u8(a,uint32(n)+1))
if jh==0{goto jZ
}
ji=jh
S=1
ak=b8
j0:eA=ji&255
ql=int32(*_u8(a,uint32(eA)+uint32(_consts[166])))
if ql&70!=0{goto j1
}
if eA!=40{goto bt
}
if ak<=0{goto bt
}
eB=n+base.I32_wrap_i64(S)+1
ga=S+1
j2:bw=int32(*_u8(a,uint32(eB)))
if bw==0{goto j3
}
lU=ga+1
if bw!=41{goto j4
}
j5:if bw==41{am=lU
goto x
}
j3: *_i32(a,uint32(g))=186
t=ga
goto e
dw: *_i32(a,uint32(g))=157
ez=n+1
lS=b8
j6:lT=lS+1
qk=int32(*_u8(a,uint32(ez)))
if 246<=uint32((qk-58)&255){ez=ez+1
lS=lT
goto j6
}
am=lT
goto x
j7:ey=n+1
f9=1
j8:jg=int32(*_u8(a,uint32(ey)))
if jg==0{goto j9
}
lR=f9+1
if jg!=93{ey=ey+1
f9=lR
goto j8
}
*_i32(a,uint32(g))=60
t=lR
goto e
aj:je=156
*_i32(a,uint32(g))=je
jf=int32(*_u8(a,uint32(n)))
if jf!=48{goto Y
}
qg=int32(*_u8(a,uint32(n)+1))
if qg|32!=120{goto Y
}
qh=int32(*_u8(a,uint32(n)+2))
qi=int32(*_u8(a,uint32(qh)+uint32(_consts[166])))
if qi&8==0{goto Y
}
ew=n+3
f8=3
ka:ex=int32(*_u8(a,uint32(ew)))
qj=int32(*_u8(a,uint32(ex)+uint32(_consts[166])))
if qj&8==0{goto kb
}
kc:ew=ew+1
f8=f8+1
goto ka
dQ:qf=int32(*_u8(a,uint32(n)+1))
if 245<uint32((qf-58)&255){goto aj
}
*_i32(a,uint32(g))=142
goto k
kd:if aP==39{goto ke
}
*_i32(a,uint32(g))=60
t=ca
goto e
bu: *_i32(a,uint32(g))=186
t=lQ
goto e
kf:f6=1
jc=i7
kg:if aP==jc&255{goto kh
}
lP=f6
ki:f7=lP+1
jd=int32(*_u8(a,uint32(n+base.I32_wrap_i64(f7))))
if jd!=0{f6=f7
jc=jd
goto kg
}
lQ=f7
goto bu
dP: *_i32(a,uint32(g))=115
goto k
dO: *_i32(a,uint32(g))=103
goto k
dN: *_i32(a,uint32(g))=25
goto k
dA:qd=int32(*_u8(a,uint32(n)+1))
if qd!=124{goto kj
}
*_i32(a,uint32(g))=112
t=2
goto e
dF:qc=int32(*_u8(a,uint32(n)+1))
if qc!=61{goto kk
}
*_i32(a,uint32(g))=53
t=2
goto e
dD:qb=int32(*_u8(a,uint32(n)+1))
switch qb-61{case 0:goto kl
case 1:goto km
default:}
*_i32(a,uint32(g))=55
goto k
dC:qa=int32(*_u8(a,uint32(n)+1))
switch qa-60{case 0:goto kn
case 1:goto ko
case 2:goto kp
default:}
*_i32(a,uint32(g))=57
goto k
dE: *_i32(a,uint32(g))=54
p9=int32(*_u8(a,uint32(n)+1))
if p9==61{goto kq
}
lO=1
kr:t=lO
goto e
dM: *_i32(a,uint32(g))=111
goto k
dG:p7=int32(*_u8(a,uint32(n)+1))
if p7!=42{goto bq
}
i9=int32(*_u8(a,uint32(n)+2))
if i9==0{goto bq
}
bv=n+3
b9=3
ja=i9
ks:if ja&255==42{goto kt
}
ku:jb=int32(*_u8(a,uint32(bv)))
if jb==0{lN=b9
goto bv
}
bv=bv+1
b9=b9+1
ja=jb
goto ks
dL: *_i32(a,uint32(g))=109
goto k
dK: *_i32(a,uint32(g))=107
goto k
dJ: *_i32(a,uint32(g))=1
goto k
dI: *_i32(a,uint32(g))=23
goto k
dH: *_i32(a,uint32(g))=22
goto k
dB:p4=int32(*_u8(a,uint32(n)+1))
switch p4-45{case 0:goto kv
default:case 17:goto kw
}
*_i32(a,uint32(g))=108
goto k
dx:eu=n+1
lK=b8
kx:lL=lK+1
p2=int32(*_u8(a,uint32(eu)))
i8=1
p3=int32(*_u8(a,uint32(p2)+uint32(_consts[166])))
if p3&i8!=0{eu=eu+i8
lK=lL
goto kx
}
*_i32(a,uint32(g))=184
t=lL
goto e
dy:i7=int32(*_u8(a,uint32(n)+1))
if i7!=0{goto kf
}
lQ=1
goto bu
dz:if aP!=93{goto j7
}
*_i32(a,uint32(g))=60
t=1
goto e
kw: *_i32(a,uint32(g))=113
p6=int32(*_u8(a,uint32(n)+2))
if p6==62{goto ky
}
lM=2
kz:t=lM
goto e
kv:ev=n+2
f5=2
kA:p5=int32(*_u8(a,uint32(ev)))
switch p5{case 0,10:goto kB
default:}
ev=ev+1
f5=f5+1
goto kA
kB: *_i32(a,uint32(g))=185
t=f5
goto e
ky:lM=3
goto kz
bv: *_i32(a,uint32(g))=185
t=lN
goto e
kC:lN=b9+1
goto bv
kt:p8=int32(*_u8(a,uint32(bv)))
if p8==47{goto kC
}
goto ku
kq:lO=2
goto kr
kn: *_i32(a,uint32(g))=105
t=2
goto e
kp: *_i32(a,uint32(g))=53
t=2
goto e
ko: *_i32(a,uint32(g))=56
t=2
goto e
km: *_i32(a,uint32(g))=106
t=2
goto e
kl: *_i32(a,uint32(g))=58
t=2
goto e
kk: *_i32(a,uint32(g))=186
goto k
kj: *_i32(a,uint32(g))=104
goto k
kh:ca=f6+1
qe=int32(*_u8(a,uint32(n+base.I32_wrap_i64(ca))))
if qe!=aP{goto kd
}
lP=ca
goto ki
ke: *_i32(a,uint32(g))=118
t=ca
goto e
kb:if ex!=95{U=f8
aT=ex
goto E
}
*_i32(a,uint32(g))=183
goto kc
j9: *_i32(a,uint32(g))=186
t=f9
goto e
bw: *_i32(a,uint32(g))=186
t=lX
goto e
jZ:lX=1
goto bw
kD:if gd!=0{am=cb
goto x
}
lX=cb
goto bw
Z:goto kD
bx:gc=lW+1
jk=int32(*_u8(a,uint32(n+base.I32_wrap_i64(gc))))
if jk!=0{ji=jk
S=gc
ak=gb
goto j0
}
cb=gc
gd=gb
goto Z
j1:lW=S
gb=ak+1
goto bx
bt:if eA!=58{cb=S
gd=ak
goto Z
}
lV=S+1
qn=int32(*_u8(a,uint32(n+base.I32_wrap_i64(lV))))
if qn!=58{cb=S
gd=ak
goto Z
}
lW=lV
gb=ak
goto bx
j4:jj=1
qm=int32(*_u8(a,uint32(bw)+uint32(_consts[166])))
if qm&jj==0{eB=eB+jj
ga=lU
goto j2
}
goto j5
jX:T=B+1
goto r
by:qy=int32(*_u8(a,uint32(bx)+uint32(_consts[174])))
*_i32(a,uint32(g))=qy
goto bs
jY:jo=jn
kE:bx=jo&255
rg=int64(*_u8(a,uint32(bx)+uint32(_consts[175])))
if B!=rg{goto L
}
eD=int32(*_u16(a,uint32(bx<<1)+uint32(_consts[176])))
qt=int32(*_u8(a,uint32(eD)+uint32(_consts[177])))
if jm&223!=qt{goto L
}
qu=int32(*_u8(a,uint32(eD)+uint32(_consts[178])))
qv=int32(*_u8(a,uint32(n)+1))
if qu!=qv&223{goto L
}
if B<3{goto by
}
lZ=B-2
eE=n+2
eF=eD+24560834
kF:qw=int32(*_u8(a,uint32(eF)))
qx=int32(*_u8(a,uint32(eE)))
if qw!=qx&223{goto L
}
jp=1
l3=lZ-1
if l3!=0{lZ=l3
eE=eE+jp
eF=eF+jp
goto kF
}
goto by
L:jq=int32(*_u8(a,uint32(bx)+uint32(_consts[179])))
if jq!=0{jo=jq
goto kE
}
goto bs
bz:t=l7+l6
goto e
jT:l5=1
if cc&l5==0{l6=cc
l7=l5
goto bz
}
goto jU
kG:l6=ge
l7=base.I64_extend_i32_u(base.B2i32(eI!=0))
goto bz
br:goto kG
bA:if(aS|32)&255!=101{U=al
aT=aS
goto E
}
jB=n+jz
jC=int32(*_u8(a,uint32(jB+1)))
if uint32((jC-58)&255)<=245{goto kH
}
kI:if jA==156{goto kJ
}
kK:eQ=base.I32_wrap_i64(al)+n+2
gi=al+2
kL:eR=int32(*_u8(a,uint32(eQ)))
if uint32((eR-58)&255)<=245{goto kM
}
kN:eQ=eQ+1
gi=gi+1
goto kL
bB:aR=jw
gg=cd
eM=154
eN=aQ
eK=aR
gf=gg
eL=eM
jx=eN
bC:if eK==0{goto kO
}
eO=base.I32_wrap_i64(gf)
ma=gf
kP:jy=eO+1
gh=ma+1
eP=int32(*_u8(a,uint32(eO+(n+1))))
if 245<uint32((eP-58)&255){eO=jy
ma=gh
goto kP
}
if eP&255!=95{jz=jy
al=gh
aS=eP
jA=jx
goto bA
}
aR=0
gg=gh
eM=183
eK=aR
gf=gg
eL=eM
goto bC
kQ:jw=1
goto bB
jP:jt=bz&255
if jt==95{ju=183
*_i32(a,uint32(g))=ju
jv=ju
goto jQ
}
if jt!=46{jz=by
al=cd
aS=bz
jA=aQ
goto bA
}
if aQ!=156{goto kQ
}
jw=0
goto bB
kO: *_i32(a,uint32(g))=eL
aR=1
eN=eL
eK=aR
jx=eN
goto bC
kH:switch jC-43{case 0,2:default:U=al
aT=aS
goto E
}
qG=int32(*_u8(a,uint32(jB+2)))
if uint32((qG-58)&255)<246{U=al
aT=aS
goto E
}
goto kI
kJ: *_i32(a,uint32(g))=154
goto kK
kM:if eR&255==95{*_i32(a,uint32(g))=183
goto kN
}
U=gi
aT=eR
goto E
N:if 0<bB{et=eT
bu=bB
goto ds
}
goto jM
dU:jD=22
*_i32(a,uint32(u)+12)=jD
eU=jD
bB=bu-1
goto N
dT:eU=22
bB=bu+1
goto N
e0:Fn22916(m,bD,0)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto F
}
goto m
goto m
}
func Fn24132(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,ad,r,D,E,ae,F,af,ag,k,l,s,j,G,n,H int32
var f,t,I,ah,ai,J,u,aj,ak,K,o,v,w,L,N,al int32
var am,O,P,g,an,Q,R,h,x,ao,y,c,ap,S,T,U int32
var V,z,i,aq,A,W,p,X,ar,Y,as,at,au,av,aw,ax int32
var ay,Z,b,az,aA,aa,aB,aC,d,aD,q,aE,ab,aF,B,ac int32
var e,aG,aH,aI,aJ,aK,aL,aM int64
_,_=an,ao
C=0
ad= *_i32(a,uint32(l0)+44)
if ad!=0{goto a
}
r=l2+32
D=r+l1*12
E= *_i32(a,uint32(D)+4)
if E==0{goto a
}
ae= *_i32(a,uint32(D)+8)
F=ae+E*56
af= *_i32(a,uint32(F-48))
ag= *_i32(a,uint32(F-52))
k=af-ag+1
if l1<=0{goto e
}
l=l1*12+l2+28
s=l1+1
f:j= *_i32(a,uint32(l-4))
if j!=0{goto g
}
G=s-1
if 2<=G{l=l-12
s=G
goto f
}
h= -1
x=0
b:ao=base.B2i32(h<0)
if h<0{goto h
}
y=h
i:c=r+y*12
ap= *_i32(a,uint32(c))
if ap!=0{goto a
}
S=y+1
T= *_i32(a,uint32(l2)+28)
if T<=S{goto a
}
if h<0{goto j
}
U=x
k:V=T
z=S
l:i=r+z*12
aq= *_i32(a,uint32(i))
if aq!=0{goto a
}
A= *_i32(a,uint32(i)+4)
if 0<A{goto m
}
B=V
n:ac=z+1
if ac<B{V=B
z=ac
goto l
}
a:return
e:h= -1
x=0
goto b
g:n=0
if j<=n{g=n
goto c
}
H= *_i32(a,uint32(l))
if j!=1{goto o
}
w=n
L=C
p:N=H+L*56
al= *_i32(a,uint32(N)+8)
am= *_i32(a,uint32(N)+4)
O=al-am+1
if O<w{goto q
}
P=O
r:g=P
c:an=base.B2i32(g<k)
if g<k{goto s
}
Q=s-2
t:if g<k{goto u
}
R=g
v:h=Q
x=R
goto b
o:f=H+60
t=n
I=C
w:ah= *_i32(a,uint32(f-52))
ai= *_i32(a,uint32(f-56))
J=ah-ai+1
if J<t{goto x
}
u=J
y:aj= *_i32(a,uint32(f+4))
ak= *_i32(a,uint32(f))
K=aj-ak+1
if K<u{goto z
}
o=K
A:v=I+2
if j&2147483646!=v{f=f+112
t=o
I=v
goto w
}
if j&1==0{g=o
goto c
}
w=o
L=v
goto p
x:u=t
goto y
z:o=u
goto A
q:P=w
goto r
s:Q= -1
goto t
u:R=0
goto v
h:y=l1
goto i
j:U=k
goto k
m:W=56
p=A*W-W
X=A+1
B:ar= *_i32(a,uint32(i)+8)
Y=ar+p
as= *_i32(a,uint32(Y+8))
at= *_i32(a,uint32(Y+4))
if U<as-at+1{goto a
}
au= *_i32(a,uint32(l0)+44)
if au!=0{goto a
}
av= *_i32(a,uint32(c)+8)
aw= *_i32(a,uint32(c)+4)
ax=Fn22857(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto d
}
if ax==0{goto C
}
D: *_i32(a,uint32(l0)+44)=7
goto a
E:aF= *_i32(a,uint32(l2)+28)
B=aF
goto n
F:aA= *_i32(a,uint32(c)+4)
aa=aA*56
if aa!=0{goto G
}
H:e=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(c)+8)=b
aB= *_i32(a,uint32(l0)+44)
if aB!=0{goto a
}
aC= *_i32(a,uint32(i)+8)
d=aC+p
aG= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+48)=aG
aH= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+40)=aH
aI= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+32)=aI
aJ= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+24)=aJ
aK= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+16)=aK
aL= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=aL
aM= *_i64(a,uint32(d))
*_i64(a,uint32(b))=aM
aD= *_i32(a,uint32(c)+4)
q=1
*_i32(a,uint32(c)+4)=aD+q
aE= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=aE-q
ab=X-q
if uint32(q)<uint32(ab){p=p-56
X=ab
goto B
}
goto E
d:return
C:Z=56
b=Fn22861(m,av,base.I64_extend_i32_u(aw*Z+Z))
a=m.M
az=m.ExcPending
if az!=0{goto d
}
if b!=0{goto F
}
goto D
G:base.MemoryCopy(m,b+56,b,aa)
goto H
}
func Fn25611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var U,b,d,V,D,E,n,s,t,F,W,G,X,H,g,u int32
var o,h,e,Y,I,p,v,w,J,Z,K,aa,L,i,ab,j int32
var c,f,ac,N,q,x,y,O,ad,P,ae,Q,k,z,af,l int32
var r,A,B,ag,C,ah,ai,aj,ak,al,R,S,am,an,ao,ap int32
var aq,ar,as,at,T,au,av int64
U=m.G0
b=U-112
m.G0=b
if l3==0{goto d
}
if l4==0{goto d
}
d=Fn18826(m,l4,9127305,304)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if d!=0{goto f
}
d:D=0
u=D
o=b+32
h=D
g:if l1==0{goto h
}
if l2==0{goto i
}
e=Fn18826(m,l2,9127305,315)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if e==0{goto j
}
if l2!=0{goto k
}
l:I=l2-1
if I!=0{goto m
}
n:i=b+12
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=l2
*_i32(a,uint32(i)+8)=e
*_i32(a,uint32(i)+4)=2
*_i32(a,uint32(i))=8996497
ab= *_i32(a,uint32(b)+28)
*_i32(a,uint32(o)+16)=ab
aq= *_i64(a,uint32(b)+20)
*_i64(a,uint32(o)+8)=aq
ar= *_i64(a,uint32(b)+12)
*_i64(a,uint32(o))=ar
j=e
c=h+1
b:if l5==0{goto o
}
if l6==0{goto p
}
f=Fn18826(m,l6,9127305,325)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if f==0{goto q
}
if l6!=0{goto r
}
s:N=l6-1
if N!=0{goto t
}
u:k=b+12
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=l6
*_i32(a,uint32(k)+8)=f
*_i32(a,uint32(k)+4)=2
*_i32(a,uint32(k))=9106488
z=b+32+c*20
af= *_i32(a,uint32(b)+28)
*_i32(a,uint32(z)+16)=af
as= *_i64(a,uint32(b)+20)
*_i64(a,uint32(z)+8)=as
at= *_i64(a,uint32(b)+12)
*_i64(a,uint32(z))=at
l=f
r=c+1
c:A=b+12
*_i32(a,uint32(A)+16)=0
T=0
*_i64(a,uint32(A)+8)=T
*_i64(a,uint32(A))=T
B=b+32+r*20
ag= *_i32(a,uint32(b)+28)
*_i32(a,uint32(B)+16)=ag
au= *_i64(a,uint32(b)+20)
*_i64(a,uint32(B)+8)=au
av= *_i64(a,uint32(b)+12)
*_i64(a,uint32(B))=av
*_i32(a,uint32(l0))=0
C=Fn18626(m,6)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn18616(m,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai<=0{goto v
}
ak=Fn18617(m,C,l0,135,b+32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=1{goto w
}
R=0
x:S=R
y:if u!=0{goto z
}
A:if j!=0{goto B
}
C:if l!=0{goto D
}
e:Fn18622(m,C)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m.G0=b+112
return S
f:if l4!=0{goto E
}
F:E=l4-1
if E!=0{goto G
}
H:g=b+32
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=l4
*_i32(a,uint32(g)+8)=d
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8768921
u=d
o=b+52
h=1
goto g
a:return 0
E:base.MemoryCopy(m,d,l3,l4)
goto F
G:n=1
s=E
I:t=1
F=n+d-t
W=int32(*_u8(a,uint32(F)))
G=s+d
X=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(X)
*_u8(a,uint32(G))=uint8(W)
H=s-t
if uint32(n)<uint32(H){n=n+t
s=H
goto I
}
goto H
h:j=0
c=h
goto b
i:j=0
c=h
goto b
j:j=0
c=h
goto b
k:base.MemoryCopy(m,e,l1,l2)
goto l
m:p=1
v=I
J:w=1
J=p+e-w
Z=int32(*_u8(a,uint32(J)))
K=v+e
aa=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(aa)
*_u8(a,uint32(K))=uint8(Z)
L=v-w
if uint32(p)<uint32(L){p=p+w
v=L
goto J
}
goto n
o:l=0
r=c
goto c
p:l=0
r=c
goto c
q:l=0
r=c
goto c
r:base.MemoryCopy(m,f,l5,l6)
goto s
t:q=1
x=N
K:y=1
O=q+f-y
ad=int32(*_u8(a,uint32(O)))
P=f+x
ae=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(O))=uint8(ae)
*_u8(a,uint32(P))=uint8(ad)
Q=x-y
if uint32(q)<uint32(Q){q=q+y
x=Q
goto K
}
goto u
v:S= -1
goto y
w:R= -1
goto x
z:Fn18831(m,u,l4,9127305,343)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto A
B:Fn18831(m,j,l2,9127305,346)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto C
D:Fn18831(m,l,l6,9127305,349)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
goto e
}
func Fn25847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,K,L,N,O,P,Q,s,R,S,T,U,V,g,W,X int32
var Y,Z,aa,i,j,ab,k,ac,l,n,t,ad,u,v,w,o int32
var ae,af,ag,b,c,p,ah,x,ai,y,aj,ak,al,z,A,d int32
var B,C,D,q,am,an,h,ao,r,ap,E,F,aq,ar,G,H int32
var e,f,I,as,at,au,av int32
_=Z
J=m.G0
K=m.G4
if J-K<65536{goto m
}
L=m.G0
m.G0=L-32
N= *_i32(a,uint32(l0)+716)
if N!=0{goto n
}
if l3==0{goto o
}
g=l3
p:switch g-2{case 0:goto q
case 1:goto e
default:}
r:Z=Fn25846(m,l0,l2,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=g
f:j=1
switch i-2{case 0:goto d
case 1:l=j
goto g
default:e=j
f=j
}
b:I= *_i32(a,uint32(l0)+804)
if I!=0{goto s
}
t: *_i32(a,uint32(l0)+804)=0
if f!=0{goto u
}
h:av=m.G0
m.G0=av+32
return e
m:base.Wasm_trap_unreachable()
for{}
i:H=1
e=H
f=H
goto b
j:e=G
f=0
goto b
g:n= *_i32(a,uint32(l0)+788)
switch n{case 0:goto v
case 1:e=n
f=l
goto b
case 2:goto w
default:}
*_i32(a,uint32(l0)+788)=n-1
v:u=l0+796
if u==0{goto c
}
if l0==0{goto c
}
if l1==0{goto c
}
v= *_i32(a,uint32(l1)+204)
w= *_i32(a,uint32(l1)+208)
o=Fn25828(m,l0,v,w,1,20)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if o==0{goto x
}
*_i32(a,uint32(l1)+204)=o
ag= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=ag|512
b=o+w*20
c=u
p=1
y:ah= *_i32(a,uint32(c))
x=0
*_u8(a,uint32(b)+4)=uint8(x)
*_i32(a,uint32(b))=ah
ai=int32(*_u8(a,uint32(c)+16))
y=ai&11
if y==x{goto z
}
A=y
A:d=A
B:B=d&(0-d)
if d!=B{d=B^d
goto B
}
*_u8(a,uint32(b)+16)=uint8(d)
C= *_i32(a,uint32(c)+12)
if C==0{goto C
}
q=Fn25827(m,l0,C)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+8)=q
if q==0{goto D
}
h= *_i32(a,uint32(c)+12)
if h==0{r=h
goto k
}
ao= *_i32(a,uint32(c)+8)
base.MemoryCopy(m,q,ao,h)
r=h
k: *_i32(a,uint32(b)+12)=r
ap= *_i32(a,uint32(l1)+208)
*_i32(a,uint32(l1)+208)=ap+1
E=b+20
E:F=1
if F<p{b=E
c=c+20
p=p-F
goto y
}
Fn25824(m,l0,v)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:G=2
goto j
d:k=1
ac=int32(*_u8(a,uint32(l0)+391))
if ac&32==0{e=k
f=k
goto b
}
l=k
goto g
F:Fn25812(m,l0,8807294)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:O=Fn25848(m,l0,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto i
}
Q= *_i32(a,uint32(l0)+716)
s=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,l0,l0+796)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if s<0{goto F
}
if s!=0{G=3
goto j
}
if 1<l3{i=l3
goto f
}
S= *_i32(a,uint32(l0)+720)
if 1<S{goto d
}
Fn25813(m,l0,9361484)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn25814(m,l0,8572410)
a=m.M
U=m.ExcPending
if U==0{goto d
}
a:return 0
o:V= *_i32(a,uint32(l0)+720)
g=V
goto p
e:X=Fn25848(m,l0,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto i
}
i=g
goto f
q:W=int32(*_u8(a,uint32(l0)+391))
if W&32==0{goto r
}
goto e
w:t=1
*_i32(a,uint32(l0)+788)=t
Fn25816(m,l0,8958652)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=t
f=l
goto b
x:Fn25817(m,l0,8572549)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
l:Fn25806(m,l0,8572367)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:aj=int32(*_u8(a,uint32(l0)+217))
if aj&128!=0{goto l
}
Fn25814(m,l0,8734490)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+216)
z=al&11
if z==0{goto l
}
A=z
goto A
C:D=0
*_i32(a,uint32(b)+8)=D
r=D
goto k
D:Fn25817(m,l0,8402282)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E=b
goto E
s:Fn25824(m,l0,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto t
G:Fn25812(m,l0,8807348)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:at=int32(*_u8(a,uint32(l0)+391))
if at&32==0{goto G
}
goto h
goto h
}
func Fn26204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var as,c,K,L,d,i,at,f,N,j,k,O,P,Q,l,R int32
var n,S,o,T,p,U,V,W,X,q,r,s,g,t,u,Y int32
var Z,au,aa,e,v,av,aw,w,ab,ac,ad,ae,x,y,z,af int32
var ag,A,B,C,D,E,F,G,ah,ai,aj,H,h,I,ax,ay int32
var az,ak,al,b,am,an,ao,ap,aq,ar,J int32
as=m.G0
c=as-16
m.G0=c
*_i64(a,uint32(c)+8)=47244640259
if 11<=l9{*_i32(a,uint32(c)+12)=21-l9
*_i32(a,uint32(c)+8)=l9-7
}else{}
K=l0+32
L=l0+16
d=0
i=l1+15
for{if l1<=d{break
}
at=m.G0
f=at-67328
m.G0=f
N= -8
j=4
k=int32(uint32(L)>>(uint(j)%32))&15
O=(k+(l2-1)<<(uint(j)%32))>>(uint(j)%32)
if O<=N{P=N
}else{P=O
}
Q=8
l=1
R=c+Q
n= *_i32(a,uint32(R))
S=i& -16
if l3<S{o=l3
}else{o=S
}
T=0
if T<o{p=o
}else{p=T
}
U=1
V=int32(uint32(K)>>4)
W= -1
X=int32(int64(W<<(uint(l9-n+8)%32))^int64(W))
q=f
r=(d+l4+l5*-3)<<(uint(U)%32)-6
s=0
for{if s!=P+Q{g=0
t=V
u=V&15
for{if g==p{break
}
Y=4
Z=r+u>>(uint(Y)%32)<<1
au=int32(*_u16(a,uint32(Z)+6))
aa=0
e=aa
v=aa
for{if e!=16{av=int32(*_i16(a,uint32(e+(K&-256+t&15<<(uint(Y)%32)))))
aw=int32(*_u16(a,uint32(e+Z)))
e=e+2
v=av*aw+v
continue
}
break
break
}
w=(int32(int64(l<<(uint(l9+6)%32))+int64(l<<(uint(n)%32)>>(uint(l)%32)))+au<<7+v)>>(uint(n)%32)
if w<X{ab=w
}else{ab=X
}
ac=0
if ac<=w{ad=ab
}else{ad=ac
}
*_u16(a,uint32(q+g<<1))=uint16(ad)
ae=16
g=g+1
t=t+ae
u=u+ae
continue
break
}
q=q+256
r=r+l5<<(uint(U)%32)
s=s+1
continue
}
break
break
}
x= *_i32(a,uint32(R)+4)
y=1
z=0
if z<l2{af=l2
}else{af=z
}
ag=1
A=z
B=f
C=(d+l6)<<(uint(ag)%32)
for{if A!=p{D=af
E=k<<3
F=C
G=k
for{if D==0{break
}
ai=B+E&2147483520<<1
aj=0
H=ai
h=aj
I=aj
for{if h==16{break
}
ax=int32(*_i16(a,uint32(L&-256+G&15<<4+h)))
ay=int32(*_u16(a,uint32(H)))
H=H+256
h=h+2
I=ax*ay+I
continue
break
}
az=int32(*_u16(a,uint32(ai+768)))
ak=(I+int32(int64(int32(-1)<<(uint(l9+x-y)%32))+int64(y<<(uint(x)%32)>>(uint(y)%32)))+az<<7)>>(uint(x)%32)
al=0
if al<ak{b=ak
}else{b=al
}
switch l9-10{case 0:ao=1023
if uint32(ao)<=uint32(b){ap=ao
}else{ap=b
}
J=ap
default:am=255
if uint32(am)<=uint32(b){an=am
}else{an=b
}
J=an
case 2:aq=4095
if uint32(aq)<=uint32(b){ar=aq
}else{ar=b
}
J=ar
}
*_u16(a,uint32(F))=uint16(J)
D=D-1
E=E+128
F=F+l7<<(uint(ag)%32)
G=G+16
continue
break
}
ah=2
A=A+1
B=B+ah
C=C+ah
continue
}
break
break
}
m.G0=f+67328
d=d+l3
i=i-l3
continue
break
}
m.G0=c+16
return
}
func Fn26228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var e,Z,aa,ab,ac,j,k,l,n,o,p,q,r,s,t,ad int32
var ao,ap,aq,f,ar,ae,af,ag,ah,u,v,w,x,y,z,g int32
var A,B,C,d,as,at,ai,au,av,D,aj,aw,ax,ay,ak,E int32
var al,F,G,H,I,J,K,L,h,N,O,P,az,aA,b,am int32
var aB,aC,aD,Q,R,S,T,U,V,i,W,X,Y,aE,c,aF int32
var an,aG,aH,aI int32
e=0
if l10|l11==e{goto c
}
ar=base.B2i32(l10!=1)
if l10!=1{goto b
}
if l11!=1{goto b
}
ae=0
if ae<l9{goto d
}
af=ae
e:ag=0
if ag<l8{goto f
}
ah=ag
g:u=l0
v=l2
w=l4
x=l6
y=e
h:if y==af{goto a
}
z=ah
g=x
A=w
B=u
C=v
i:if z!=0{goto j
}
u=u+l1
v=v+l3
w=w+l5
x=x+l7<<1
y=y+1
goto h
a:return
c:Z=0
if Z<l9{goto k
}
aa=Z
l:ab=0
if ab<l8{goto m
}
ac=ab
n:j=l0
k=l2
l=l4
n=l6
o=e
o:if o==aa{goto a
}
p=j
q=ac
r=k
s=l
t=n
p:if q!=0{goto q
}
j=j+l1
k=k+l3
l=l+l5
n=n+l7
o=o+1
goto o
k:aa=l9
goto l
m:ac=l8
goto n
q:ad=int32(*_u8(a,uint32(t)))
ao=int32(*_u8(a,uint32(r)))
ap=int32(*_u8(a,uint32(s)))
aq=int32(uint32(ad*ao+ap*(64-ad)+32)>>6)
*_u8(a,uint32(p))=uint8(aq)
f=1
p=p+f
q=q-f
r=r+f
s=s+f
t=t+f
goto p
b:ak=0
if ak<l9{goto r
}
E=ak
s:al=0
if al<l8{goto t
}
F=al
u:if ar|l11!=0{goto v
}
Q=l0
R=l2
S=l4
T=l6
U=e
w:if U==E{goto a
}
V=F
i=T
W=S
X=Q
Y=R
x:if V!=0{goto y
}
Q=Q+l1
R=R+l3
S=S+l5
T=T+l7
U=U+1
goto w
d:af=l9
goto e
f:ah=l8
goto g
j:d=1
as=int32(*_u8(a,uint32(g+d)))
at=int32(*_u8(a,uint32(g)))
ai=l7+g
au=int32(*_u8(a,uint32(ai)))
av=int32(*_u8(a,uint32(ai+d)))
D=2
aj=int32(uint32(as+(at+au)+av+D)>>(uint(D)%32))
aw=int32(*_u8(a,uint32(C)))
ax=int32(*_u8(a,uint32(A)))
ay=int32(uint32(aj*aw+ax*(64-aj)+32)>>6)
*_u8(a,uint32(B))=uint8(ay)
z=z-d
g=g+D
A=A+d
B=B+d
C=C+d
goto i
r:E=l9
goto s
t:F=l8
goto u
v:G=l0
H=l2
I=l4
J=l6
K=e
z:if K==E{goto a
}
L=F
h=J
N=I
O=G
P=H
A:if L==0{G=G+l1
H=H+l3
I=I+l5
J=J+l7<<1
K=K+1
goto z
}
az=int32(*_u8(a,uint32(h)))
aA=int32(*_u8(a,uint32(l7+h)))
b=1
am=int32(uint32(az+aA+b)>>(uint(b)%32))
aB=int32(*_u8(a,uint32(P)))
aC=int32(*_u8(a,uint32(N)))
aD=int32(uint32(am*aB+aC*(64-am)+32)>>6)
*_u8(a,uint32(O))=uint8(aD)
L=L-b
h=h+b
N=N+b
O=O+b
P=P+b
goto A
y:aE=int32(*_u8(a,uint32(i)))
c=1
aF=int32(*_u8(a,uint32(i+c)))
an=int32(uint32(aE+aF+c)>>(uint(c)%32))
aG=int32(*_u8(a,uint32(Y)))
aH=int32(*_u8(a,uint32(W)))
aI=int32(uint32(an*aG+aH*(64-an)+32)>>6)
*_u8(a,uint32(X))=uint8(aI)
V=V-c
i=i+2
W=W+c
X=X+c
Y=Y+c
goto x
}
func Fn27094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,b,f,d,l,h,ag,w,x,F,G,n,y,z,H,ah int32
var o,p,ai,q,i,I,J,aj,ak,al,am,K,an,ao,ap,aq int32
var ar,L,as,at,au,A,N,av,r,s,O,P,t,Q,j,R int32
var S,k,c,B,T,U,V,W,e,aw,C,X,u,ax,ay,az int32
var aA,D,Y,Z,v,aB,aC,aD,aa,aE,aF,aG,aH,aI,aJ,aK int32
var ab,g,E,aL,ac,ad,ae int32
_=ag
af=m.G0
b=af-288
m.G0=b
*_i32(a,uint32(b)+284)=l1
f= *_i32(a,uint32(l0)+uint32(_consts[180]))
d= *_i32(a,uint32(l0)+uint32(_consts[181]))
if f*d<=1{goto h
}
l=0
base.MemoryFill(m,b+16,l,int32(256))
h= *_i32(a,uint32(l0)+uint32(_consts[182]))
ag=base.B2i32(l<=h)
if h<d{goto i
}
w=d
j:x= *_i32(a,uint32(l0)+uint32(_consts[183]))
if x<f{goto k
}
F=f
l:G= *_i32(a,uint32(l0)+uint32(_consts[184]))
n= *_i32(a,uint32(l0)+uint32(_consts[185]))
y=b+12
z=b+8
H=0
ah= *_i32(a,uint32(l0)+uint32(_consts[186]))
if ah==H{goto m
}
at= *_i32(a,uint32(l0)+uint32(_consts[187]))
*_i32(a,uint32(y))=at
au= *_i32(a,uint32(l0)+uint32(_consts[188]))
*_i32(a,uint32(z))=au
A=1
c:N=A
n:if N==0{goto o
}
p:if l<=h{goto q
}
r=0
r:if l<=h{goto s
}
s=d
t:O=0
if O<d{goto u
}
P=O
v:t=l0+334644
Q=b+16
j=d-1
R= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(b)+12)
k=0
c=l1
B=Q
w:if k==P{goto x
}
aa=l2-c
if k!=j{goto y
}
*_i32(a,uint32(Q+j<<2))=l2
ac=c
ad=aa
z:k=k+1
c=ac+ad
B=B+4
goto w
d:m.G0=b+288
return ae
h: *_i32(a,uint32(l3))=l1
*_i32(a,uint32(l3)+4)=l2-l1
ae=0
goto d
i:w=h
goto j
k:F=x
goto l
m:o=l0+26612
p=H
A:ai= *_i32(a,uint32(l0)+uint32(_consts[181]))
if ai<=p{goto B
}
ao= *_i32(a,uint32(l0)+uint32(_consts[189]))
ap= *_i32(a,uint32(ao)+32)
aq= *_i32(a,uint32(o))
ar= *_i32(a,uint32(o-4))
L=ap*(aq-ar)
if p==0{goto e
}
as= *_i32(a,uint32(y))
if L==as{goto e
}
N=0
goto n
B:q=l0+26872
i=0
C:I= *_i32(a,uint32(l0)+uint32(_consts[180]))
J=base.B2i32(I<=i)
if I<=i{A=J
goto c
}
aj= *_i32(a,uint32(l0)+uint32(_consts[189]))
ak= *_i32(a,uint32(aj)+32)
al= *_i32(a,uint32(q))
am= *_i32(a,uint32(q-4))
K=ak*(al-am)
if i!=0{goto D
}
E: *_i32(a,uint32(z))=K
q=q+4
i=i+1
goto C
D:an= *_i32(a,uint32(z))
if K!=an{A=J
goto c
}
goto E
e: *_i32(a,uint32(y))=L
o=o+4
p=p+1
goto A
o:Fn26098(m,l0+334644,7,9470258,0)
a=m.M
av=m.ExcPending
if av==0{goto p
}
a:return 0
q:r=w
goto r
s:s=w+1
goto t
u:P=d
goto v
x: *_i32(a,uint32(b)+284)=l1
if x<0{goto F
}
T=F+1
G:if s<r{goto H
}
U=s
I:if R<S{goto J
}
V=R
K:W=base.B2i32(V<<2<257)
e=r
L:if U==e{goto M
}
if 0<e{goto N
}
O:if e!=j{goto P
}
D=f
Q:Y=0
if Y<D{goto R
}
Z=Y
S:v=0
T:if v==Z{goto U
}
aB= *_i32(a,uint32(b+16+e<<2))
Fn27108(m,aB,t,b+284,l3,G,e,v,W)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
v=v+1
goto T
F:T=f
goto G
H:U=r
goto I
J:V=S
goto K
V:aD= *_i32(a,uint32(b)+284)
ae=aD
goto d
f:goto V
M:if d==s{goto f
}
aw= *_i32(a,uint32(d<<2+b+8))
*_i32(a,uint32(b)+284)=aw
C=0
if C<f{goto W
}
X=C
X:u=C
Y:if u==X{goto f
}
ax= *_i32(a,uint32(b+16+j<<2))
Fn27108(m,ax,t,b+284,l3,G,j,u,W)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
u=u+1
goto Y
W:X=f
goto X
N:az= *_i32(a,uint32(e<<2+b+12))
*_i32(a,uint32(b)+284)=az
goto O
P:aA= *_i32(a,uint32(b)+284)
*_i32(a,uint32(b)+284)=aA+n
D=T
goto Q
R:Z=D
goto S
U:e=e+1
goto L
y:if aa<n{goto Z
}
aa:switch n-1{case 0:goto ab
case 1:goto ac
case 2:goto ad
case 3:goto ae
default:ab= -1
}
af:g=ab
b:E=c+n
if uint32(l2-E)<uint32(g){goto ag
}
g: *_i32(a,uint32(B))=E+g
ac=E
ad=g
goto z
Z:Fn26098(m,t,7,8870135,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto aa
ae:aK= *_i32(a,uint32(c))
ab=aK
goto af
ad:aH=int32(*_u8(a,uint32(c)))
aI=int32(*_u8(a,uint32(c)+1))
aJ=int32(*_u8(a,uint32(c)+2))
g=aH|(aI<<8|aJ<<16)
goto b
ac:aG=int32(*_u16(a,uint32(c)))
g=aG
goto b
ab:aF=int32(*_u8(a,uint32(c)))
g=aF
goto b
ag: *_i32(a,uint32(b))=k
Fn26098(m,t,7,9005567,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto g
goto g
}
func Fn27545(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ai,b,C,D,E,F,G,f,aj,ak,n,al,H,I,d,o int32
var j,J,K,g,L,am,N,an,O,ao,P,p,q,ap,aq,ar int32
var as,at,au,k,e,Q,av,r,s,R,aw,ax,ay,az,S,aA int32
var T,l,h,aB,U,V,t,W,u,X,aC,aD,aE,aF,aG,c int32
var aH,aI,aJ,aK,aL,aM,Y,Z,v,aa,w,aN,aO,aP,aQ,ab int32
var ac,x,ad,y,aR,aS,aT,aU,aV,ae,af,z,ag,aW,A,aX int32
var i,aY,aZ,ah int32
var a0,B int64
ai=m.G0
b=ai-384
m.G0=b
C=b+216
D=0
E= -1
l:if E!=1{goto m
}
G=D
n:if G!=0{goto o
}
O=1
*_i32(a,uint32(b)+212)=O
ao=base.I32_div_u_s(int32(2147418101),O)
if uint32(ao)<376{goto b
}
P=376
p=Fn26112(m,P)
a=m.M
if p==0{goto b
}
base.MemoryFill(m,p,int32(0),P)
q=p
p: *_i32(a,uint32(b)+380)=q
if q==0{goto q
}
r:aq= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aq)+368)=0
ar= *_i32(a,uint32(l0)+uint32(_consts[190]))
as=int32(*_u8(a,uint32(ar)+77))
at=int32(*_u8(a,uint32(l1)+uint32(_consts[191])))
au=int32(*_u8(a,uint32(l1)+uint32(_consts[192])))
k=at*au
e=int32(uint32(k)>>4)
Q=1
if e!=0{goto s
}
t:r=e*Q
s=Fn26112(m,r)
a=m.M
if s==0{goto c
}
if r!=0{goto u
}
v:R=s
w:aw= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aw)+312)=R
ax= *_i32(a,uint32(b)+380)
ay= *_i32(a,uint32(ax)+312)
if ay==0{goto x
}
y:if as!=0{goto z
}
S=3
A:aA= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aA)+316)=e
T=e<<1
l=0
B:if l==S{goto C
}
c=l<<2
aH= *_i32(a,uint32(b)+380)
aI= *_i32(a,uint32(l2+c))
*_i32(a,uint32(c+aH)+252)=aI
aJ= *_i32(a,uint32(b)+380)
aK= *_i32(a,uint32(c+(l2+12)))
*_i32(a,uint32(aJ+c)+264)=aK
aL= *_i32(a,uint32(b)+380)
aM= *_i32(a,uint32(c+(l2+24)))
*_i32(a,uint32(aL+c)+276)=aM
Y=0
Z=35
if uint64(2147418112-base.I64_extend_i32_u(Z))<uint64(base.I64_extend_i32_u(T)){w=Y
goto d
}
v=Fn38022(m,T+Z)
a=m.M
if v==0{w=Y
goto d
}
aa=(v+35)& -32
*_i32(a,uint32(aa-4))=v
w=aa
d:aN= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aN+c)+288)=w
aO= *_i32(a,uint32(b)+380)
aP= *_i32(a,uint32(aO+c)+288)
if aP==0{goto D
}
E:ab=0
ac=35
if uint64(2147418112-base.I64_extend_i32_u(ac))<uint64(base.I64_extend_i32_u(e)){y=ab
goto e
}
x=Fn38022(m,e+ac)
a=m.M
if x==0{y=ab
goto e
}
ad=(x+35)& -32
*_i32(a,uint32(ad-4))=x
y=ad
e:aR= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aR+c)+300)=y
aS= *_i32(a,uint32(b)+380)
aT= *_i32(a,uint32(aS+c)+300)
if aT==0{goto F
}
G:l=l+1
goto B
f:m.G0=b+384
return ah
H:i= *_i32(a,uint32(b)+380)
aY=0
*_u8(a,uint32(i)+360)=uint8(aY)
B=9223372036854775807
*_i64(a,uint32(i)+352)=B
*_i64(a,uint32(i)+344)=B
*_i64(a,uint32(i)+336)=B
*_i64(a,uint32(i)+328)=2147483647
aZ= *_i32(a,uint32(b)+380)
ah=aZ
goto f
m:F=0
*_i32(a,uint32(b)+380)=F
if b!=0{*_i32(a,uint32(C)+4)=1
*_i32(a,uint32(C))=b
G=F
goto n
}
base.Wasm_trap_unreachable()
for{}
g:goto H
a:aV=int32(m.ExcTag)
a0=int64(m.ExcVals[0])
m.ExcPending=0
if aV==0{goto I
}
m.ExcPending=1
J:return 0
o:f= *_i32(a,uint32(b)+380)
aj= *_i32(a,uint32(l0)+uint32(_consts[190]))
ak=int32(*_u8(a,uint32(aj)+77))
if ak!=0{goto K
}
n=3
L:if f==0{goto h
}
al= *_i32(a,uint32(f)+312)
Fn26114(m,al)
a=m.M
H=0
if H<n{goto M
}
I=H
N:d=f+252
o=I
O:if o==0{goto P
}
g=0
*_i32(a,uint32(d))=g
*_i32(a,uint32(d+24))=g
*_i32(a,uint32(d+12))=g
L=d+36
am= *_i32(a,uint32(L))
Fn26114(m,am)
a=m.M
*_i32(a,uint32(L))=g
N=d+48
an= *_i32(a,uint32(N))
Fn26114(m,an)
a=m.M
*_i32(a,uint32(N))=g
d=d+4
o=o-1
goto O
K:n=1
goto L
Q:ah=0
goto f
h:goto Q
M:I=n
goto N
P:j=244
R:if j==252{goto S
}
J=f+j
K= *_i32(a,uint32(J))
if K!=0{goto T
}
U:j=j+4
goto R
S:Fn26114(m,f)
a=m.M
goto h
T:Fn26114(m,K)
a=m.M
*_i32(a,uint32(J))=0
goto U
b:q=0
goto p
q:Fn26098(m,b+4,2,8425650,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto r
c:R=0
goto w
s:av=base.I32_div_u_s(int32(2147418101),e)
if uint32(av)<uint32(Q){goto c
}
goto t
u:base.MemoryFill(m,s,int32(0),r)
goto v
x:Fn26098(m,b+4,2,8695105,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto y
z:S=1
goto A
C:if 4096<uint32(k){goto g
}
h=0
V:if h==2{goto g
}
aB=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if aB==1{goto W
}
aG= *_i32(a,uint32(b)+380)
*_i32(a,uint32(aG+h<<2)+244)=0
i:h=h+1
goto V
W:U=0
V=35
if uint64(2147418112-base.I64_extend_i32_u(V))<uint64(base.I64_extend_i32_u(k)){u=U
goto j
}
t=Fn38022(m,k+V)
a=m.M
if t==0{u=U
goto j
}
W=(t+35)& -32
*_i32(a,uint32(W-4))=t
u=W
j:X=h<<2
aC= *_i32(a,uint32(b)+380)
*_i32(a,uint32(X+aC)+244)=u
aD= *_i32(a,uint32(b)+380)
aE= *_i32(a,uint32(aD+X)+244)
if aE!=0{goto i
}
Fn26098(m,b+4,2,9159718,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto i
D:Fn26098(m,b+4,2,9159686,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto E
F:Fn26098(m,b+4,2,9159555,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto G
I:ae=int32(a0)
m.G0=b
af= *_i32(a,uint32(ae+4))
z= *_i32(a,uint32(ae))
ag= *_i32(a,uint32(z)+4)
if ag==0{goto k
}
if b==0{goto k
}
aW= *_i32(a,uint32(z))
if aW==b{goto X
}
A=0
Y:if A==0{goto Z
}
D=af
E=A
goto l
k:base.Wasm_trap_unreachable()
for{}
X:A=ag
goto Y
Z:Fn14365(m,z,af)
a=m.M
aX=m.ExcPending
if aX!=0{goto J
}
base.Wasm_trap_unreachable()
for{}
}
func Fn27549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b5,b6,b7,av,r,b8,aw,ax,d,ah,S,ay,az,s,aA,b9 int32
var aB,ca,aC,T,U,aD,aE,ai,aF,aG,t,cb,aH,aI,e,aj int32
var V,aJ,aK,u,aL,cc,aM,cd,aN,aO,v,ce,aP,aQ,f,ak int32
var W,aR,aS,w,aT,cf,aU,cg,b,aV,x,ch,aW,aX,g,al int32
var X,aY,aZ,y,a0,ci,a1,cj,a2,c,z,h,A,a3,Y,a4 int32
var a5,am,a6,B,ck,a7,a8,i,an,Z,a9,ba,C,bb,cl,bc int32
var cm,bd,be,D,cn,bf,bg,j,ao,aa,bh,bi,E,bj,co,bk int32
var cp,bl,F,cq,bm,bn,k,ap,ab,bo,bp,G,bq,cr,br,cs int32
var bs,bt,H,ct,bu,bv,l,aq,ac,bw,bx,I,by,cu,bz,cv int32
var bA,bB,J,cw,bC,bD,n,ar,ad,bE,bF,K,bG,cx,bH,cy int32
var bI,bJ,L,cz,bK,bL,o,as,ae,bM,bN,N,bO,cA,bP,cB int32
var bQ,O,cC,bR,bS,p,at,af,bT,bU,P,bV,cD,bW,cE,bX int32
var bY,Q,cF,bZ,b0,q,au,ag,b1,b2,R,b3,cG,b4,cH,cI int32
var cJ int32
b5=m.G0
b6=m.G4
if b5-b6<65536{goto w
}
b7=m.G0
m.G0=b7-32
if l0==0{goto a
}
av=l2|l3
if l4!=2{goto c
}
if av!=0{goto c
}
r= *_i32(a,uint32(l0)+4)
if r==0{goto d
}
b8= *_i32(a,uint32(r)+312)
Fn26114(m,b8)
a=m.M
aw=0
if aw<l1{goto x
}
ax=aw
y:d=r+252
ah=ax
z:if ah==0{goto A
}
s=0
*_i32(a,uint32(d))=s
*_i32(a,uint32(d+24))=s
*_i32(a,uint32(d+12))=s
aA=d+36
b9= *_i32(a,uint32(aA))
Fn26114(m,b9)
a=m.M
*_i32(a,uint32(aA))=s
aB=d+48
ca= *_i32(a,uint32(aB))
Fn26114(m,ca)
a=m.M
*_i32(a,uint32(aB))=s
d=d+4
ah=ah-1
goto z
w:base.Wasm_trap_unreachable()
for{}
B:cJ=m.G0
m.G0=cJ+32
return
a:goto B
e:if l0!=0{goto C
}
D:goto a
c:b=int32(*_u8(a,uint32(l0)))
if l3!=0{goto b
}
if b!=0{goto E
}
aV=l2
F:if aV!=0{goto b
}
x= *_i32(a,uint32(l0)+4)
if x==0{goto f
}
ch= *_i32(a,uint32(x)+312)
Fn26114(m,ch)
a=m.M
aW=0
if aW<l1{goto G
}
aX=aW
H:g=x+252
al=aX
I:if al==0{goto J
}
y=0
*_i32(a,uint32(g))=y
*_i32(a,uint32(g+24))=y
*_i32(a,uint32(g+12))=y
a0=g+36
ci= *_i32(a,uint32(a0))
Fn26114(m,ci)
a=m.M
*_i32(a,uint32(a0))=y
a1=g+48
cj= *_i32(a,uint32(a1))
Fn26114(m,cj)
a=m.M
*_i32(a,uint32(a1))=y
g=g+4
al=al-1
goto I
K:aC=0
*_i32(a,uint32(l0)+4)=aC
T=aC
L:if T==8{goto M
}
aF=l0+T
aG=aF+8
t= *_i32(a,uint32(aG))
if t==0{goto g
}
cb= *_i32(a,uint32(t)+312)
Fn26114(m,cb)
a=m.M
aH=0
if aH<l1{goto N
}
aI=aH
O:e=t+252
aj=aI
P:if aj==0{goto Q
}
u=0
*_i32(a,uint32(e))=u
*_i32(a,uint32(e+24))=u
*_i32(a,uint32(e+12))=u
aL=e+36
cc= *_i32(a,uint32(aL))
Fn26114(m,cc)
a=m.M
*_i32(a,uint32(aL))=u
aM=e+48
cd= *_i32(a,uint32(aM))
Fn26114(m,cd)
a=m.M
*_i32(a,uint32(aM))=u
e=e+4
aj=aj-1
goto P
d:goto K
x:ax=l1
goto y
A:S=244
R:if S==252{goto S
}
ay=r+S
az= *_i32(a,uint32(ay))
if az!=0{goto T
}
U:S=S+4
goto R
S:Fn26114(m,r)
a=m.M
goto d
T:Fn26114(m,az)
a=m.M
*_i32(a,uint32(ay))=0
goto U
M:U=0
V:if U==16{goto e
}
aD=U+(l0+104)
aE= *_i32(a,uint32(aD))
if aE!=0{goto W
}
X:U=U+4
goto V
W:ai=0
Fn27549(m,aE,l1,ai,ai,2)
a=m.M
*_i32(a,uint32(aD))=ai
goto X
Y:aN=0
*_i32(a,uint32(aG))=aN
aO=aF+16
v= *_i32(a,uint32(aO))
if v==aN{goto h
}
ce= *_i32(a,uint32(v)+312)
Fn26114(m,ce)
a=m.M
aP=0
if aP<l1{goto Z
}
aQ=aP
aa:f=v+252
ak=aQ
ab:if ak==0{goto ac
}
w=0
*_i32(a,uint32(f))=w
*_i32(a,uint32(f+24))=w
*_i32(a,uint32(f+12))=w
aT=f+36
cf= *_i32(a,uint32(aT))
Fn26114(m,cf)
a=m.M
*_i32(a,uint32(aT))=w
aU=f+48
cg= *_i32(a,uint32(aU))
Fn26114(m,cg)
a=m.M
*_i32(a,uint32(aU))=w
f=f+4
ak=ak-1
goto ab
g:goto Y
N:aI=l1
goto O
Q:V=244
ad:if V==252{goto ae
}
aJ=t+V
aK= *_i32(a,uint32(aJ))
if aK!=0{goto af
}
ag:V=V+4
goto ad
ae:Fn26114(m,t)
a=m.M
goto g
af:Fn26114(m,aK)
a=m.M
*_i32(a,uint32(aJ))=0
goto ag
ah: *_i32(a,uint32(aO))=0
T=T+4
goto L
h:goto ah
Z:aQ=l1
goto aa
ac:W=244
ai:if W==252{goto aj
}
aR=v+W
aS= *_i32(a,uint32(aR))
if aS!=0{goto ak
}
al:W=W+4
goto ai
aj:Fn26114(m,v)
a=m.M
goto h
ak:Fn26114(m,aS)
a=m.M
*_i32(a,uint32(aR))=0
goto al
b:a2=0
c=base.B2i32(l2==a2)
z=a2
am:if z==8{goto an
}
if c|base.B2i32(b!=1)!=0{goto ao
}
ap:bY=l0+z+16
Q= *_i32(a,uint32(bY))
if Q==0{goto i
}
cF= *_i32(a,uint32(Q)+312)
Fn26114(m,cF)
a=m.M
bZ=0
if bZ<l1{goto aq
}
b0=bZ
ar:q=Q+252
au=b0
as:if au==0{goto at
}
R=0
*_i32(a,uint32(q))=R
*_i32(a,uint32(q+24))=R
*_i32(a,uint32(q+12))=R
b3=q+36
cG= *_i32(a,uint32(b3))
Fn26114(m,cG)
a=m.M
*_i32(a,uint32(b3))=R
b4=q+48
cH= *_i32(a,uint32(b4))
Fn26114(m,cH)
a=m.M
*_i32(a,uint32(b4))=R
q=q+4
au=au-1
goto as
E:aV=0
goto F
au: *_i32(a,uint32(l0)+4)=0
goto b
f:goto au
G:aX=l1
goto H
J:X=244
av:if X==252{goto aw
}
aY=x+X
aZ= *_i32(a,uint32(aY))
if aZ!=0{goto ax
}
ay:X=X+4
goto av
aw:Fn26114(m,x)
a=m.M
goto f
ax:Fn26114(m,aZ)
a=m.M
*_i32(a,uint32(aY))=0
goto ay
an:h=0
az:if h==12{goto aA
}
if c|base.B2i32(b!=4)!=0{goto aB
}
aC:bt=l0+h+36
H= *_i32(a,uint32(bt))
if H==0{goto j
}
ct= *_i32(a,uint32(H)+312)
Fn26114(m,ct)
a=m.M
bu=0
if bu<l1{goto aD
}
bv=bu
aE:l=H+252
aq=bv
aF:if aq==0{goto aG
}
I=0
*_i32(a,uint32(l))=I
*_i32(a,uint32(l+24))=I
*_i32(a,uint32(l+12))=I
by=l+36
cu= *_i32(a,uint32(by))
Fn26114(m,cu)
a=m.M
*_i32(a,uint32(by))=I
bz=l+48
cv= *_i32(a,uint32(bz))
Fn26114(m,cv)
a=m.M
*_i32(a,uint32(bz))=I
l=l+4
aq=aq-1
goto aF
aA:A=0
aH:if A==16{goto aI
}
if c|base.B2i32(b!=8)!=0{goto aJ
}
aK:be=l0+A+88
D= *_i32(a,uint32(be))
if D==0{goto k
}
cn= *_i32(a,uint32(D)+312)
Fn26114(m,cn)
a=m.M
bf=0
if bf<l1{goto aL
}
bg=bf
aM:j=D+252
ao=bg
aN:if ao==0{goto aO
}
E=0
*_i32(a,uint32(j))=E
*_i32(a,uint32(j+24))=E
*_i32(a,uint32(j+12))=E
bj=j+36
co= *_i32(a,uint32(bj))
Fn26114(m,co)
a=m.M
*_i32(a,uint32(bj))=E
bk=j+48
cp= *_i32(a,uint32(bk))
Fn26114(m,cp)
a=m.M
*_i32(a,uint32(bk))=E
j=j+4
ao=ao-1
goto aN
aP:if av!=0{goto a
}
goto e
l:goto aP
aI:if b==3{goto aQ
}
a3=0
aR:if a3!=0{goto l
}
Y=0
aS:if Y==16{goto l
}
a4=Y+(l0+104)
a5= *_i32(a,uint32(a4))
if a5!=0{goto aT
}
aU:Y=Y+4
goto aS
aQ:a3=l2
goto aR
aT:am=0
Fn27549(m,a5,l1,am,am,l4)
a=m.M
*_i32(a,uint32(a4))=am
goto aU
m:A=A+4
goto aH
aJ:a6=l0+A+72
B= *_i32(a,uint32(a6))
if B==0{goto n
}
ck= *_i32(a,uint32(B)+312)
Fn26114(m,ck)
a=m.M
a7=0
if a7<l1{goto aV
}
a8=a7
aW:i=B+252
an=a8
aX:if an==0{goto aY
}
C=0
*_i32(a,uint32(i))=C
*_i32(a,uint32(i+24))=C
*_i32(a,uint32(i+12))=C
bb=i+36
cl= *_i32(a,uint32(bb))
Fn26114(m,cl)
a=m.M
*_i32(a,uint32(bb))=C
bc=i+48
cm= *_i32(a,uint32(bc))
Fn26114(m,cm)
a=m.M
*_i32(a,uint32(bc))=C
i=i+4
an=an-1
goto aX
aZ:bd=0
*_i32(a,uint32(a6))=bd
if c|base.B2i32(b!=9)==bd{goto m
}
goto aK
n:goto aZ
aV:a8=l1
goto aW
aY:Z=244
a0:if Z==252{goto a1
}
a9=B+Z
ba= *_i32(a,uint32(a9))
if ba!=0{goto a2
}
a3:Z=Z+4
goto a0
a1:Fn26114(m,B)
a=m.M
goto n
a2:Fn26114(m,ba)
a=m.M
*_i32(a,uint32(a9))=0
goto a3
a4: *_i32(a,uint32(be))=0
goto m
k:goto a4
aL:bg=l1
goto aM
aO:aa=244
a5:if aa==252{goto a6
}
bh=D+aa
bi= *_i32(a,uint32(bh))
if bi!=0{goto a7
}
a8:aa=aa+4
goto a5
a6:Fn26114(m,D)
a=m.M
goto k
a7:Fn26114(m,bi)
a=m.M
*_i32(a,uint32(bh))=0
goto a8
o:h=h+4
goto az
p:bJ=l0+h+60
L= *_i32(a,uint32(bJ))
if L==0{goto q
}
cz= *_i32(a,uint32(L)+312)
Fn26114(m,cz)
a=m.M
bK=0
if bK<l1{goto a9
}
bL=bK
ba:o=L+252
as=bL
bb:if as==0{goto bc
}
N=0
*_i32(a,uint32(o))=N
*_i32(a,uint32(o+24))=N
*_i32(a,uint32(o+12))=N
bO=o+36
cA= *_i32(a,uint32(bO))
Fn26114(m,cA)
a=m.M
*_i32(a,uint32(bO))=N
bP=o+48
cB= *_i32(a,uint32(bP))
Fn26114(m,cB)
a=m.M
*_i32(a,uint32(bP))=N
o=o+4
as=as-1
goto bb
r:bB=l0+h+48
J= *_i32(a,uint32(bB))
if J==0{goto s
}
cw= *_i32(a,uint32(J)+312)
Fn26114(m,cw)
a=m.M
bC=0
if bC<l1{goto bd
}
bD=bC
be:n=J+252
ar=bD
bf:if ar==0{goto bg
}
K=0
*_i32(a,uint32(n))=K
*_i32(a,uint32(n+24))=K
*_i32(a,uint32(n+12))=K
bG=n+36
cx= *_i32(a,uint32(bG))
Fn26114(m,cx)
a=m.M
*_i32(a,uint32(bG))=K
bH=n+48
cy= *_i32(a,uint32(bH))
Fn26114(m,cy)
a=m.M
*_i32(a,uint32(bH))=K
n=n+4
ar=ar-1
goto bf
aB:bl=l0+h+24
F= *_i32(a,uint32(bl))
if F==0{goto t
}
cq= *_i32(a,uint32(F)+312)
Fn26114(m,cq)
a=m.M
bm=0
if bm<l1{goto bh
}
bn=bm
bi:k=F+252
ap=bn
bj:if ap==0{goto bk
}
G=0
*_i32(a,uint32(k))=G
*_i32(a,uint32(k+24))=G
*_i32(a,uint32(k+12))=G
bq=k+36
cr= *_i32(a,uint32(bq))
Fn26114(m,cr)
a=m.M
*_i32(a,uint32(bq))=G
br=k+48
cs= *_i32(a,uint32(br))
Fn26114(m,cs)
a=m.M
*_i32(a,uint32(br))=G
k=k+4
ap=ap-1
goto bj
bl:bs=0
*_i32(a,uint32(bl))=bs
if c|base.B2i32(b!=5)==bs{goto r
}
goto aC
t:goto bl
bh:bn=l1
goto bi
bk:ab=244
bm:if ab==252{goto bn
}
bo=F+ab
bp= *_i32(a,uint32(bo))
if bp!=0{goto bo
}
bp:ab=ab+4
goto bm
bn:Fn26114(m,F)
a=m.M
goto t
bo:Fn26114(m,bp)
a=m.M
*_i32(a,uint32(bo))=0
goto bp
bq:bA=0
*_i32(a,uint32(bt))=bA
if c|base.B2i32(b!=6)==bA{goto p
}
goto r
j:goto bq
aD:bv=l1
goto aE
aG:ac=244
br:if ac==252{goto bs
}
bw=H+ac
bx= *_i32(a,uint32(bw))
if bx!=0{goto bt
}
bu:ac=ac+4
goto br
bs:Fn26114(m,H)
a=m.M
goto j
bt:Fn26114(m,bx)
a=m.M
*_i32(a,uint32(bw))=0
goto bu
bv:bI=0
*_i32(a,uint32(bB))=bI
if c|base.B2i32(b!=7)==bI{goto o
}
goto p
s:goto bv
bd:bD=l1
goto be
bg:ad=244
bw:if ad==252{goto bx
}
bE=J+ad
bF= *_i32(a,uint32(bE))
if bF!=0{goto by
}
bz:ad=ad+4
goto bw
bx:Fn26114(m,J)
a=m.M
goto s
by:Fn26114(m,bF)
a=m.M
*_i32(a,uint32(bE))=0
goto bz
bA: *_i32(a,uint32(bJ))=0
goto o
q:goto bA
a9:bL=l1
goto ba
bc:ae=244
bB:if ae==252{goto bC
}
bM=L+ae
bN= *_i32(a,uint32(bM))
if bN!=0{goto bD
}
bE:ae=ae+4
goto bB
bC:Fn26114(m,L)
a=m.M
goto q
bD:Fn26114(m,bN)
a=m.M
*_i32(a,uint32(bM))=0
goto bE
u:z=z+4
goto am
ao:bQ=l0+z+8
O= *_i32(a,uint32(bQ))
if O==0{goto v
}
cC= *_i32(a,uint32(O)+312)
Fn26114(m,cC)
a=m.M
bR=0
if bR<l1{goto bF
}
bS=bR
bG:p=O+252
at=bS
bH:if at==0{goto bI
}
P=0
*_i32(a,uint32(p))=P
*_i32(a,uint32(p+24))=P
*_i32(a,uint32(p+12))=P
bV=p+36
cD= *_i32(a,uint32(bV))
Fn26114(m,cD)
a=m.M
*_i32(a,uint32(bV))=P
bW=p+48
cE= *_i32(a,uint32(bW))
Fn26114(m,cE)
a=m.M
*_i32(a,uint32(bW))=P
p=p+4
at=at-1
goto bH
bJ:bX=0
*_i32(a,uint32(bQ))=bX
if c|base.B2i32(b!=2)==bX{goto u
}
goto ap
v:goto bJ
bF:bS=l1
goto bG
bI:af=244
bK:if af==252{goto bL
}
bT=O+af
bU= *_i32(a,uint32(bT))
if bU!=0{goto bM
}
bN:af=af+4
goto bK
bL:Fn26114(m,O)
a=m.M
goto v
bM:Fn26114(m,bU)
a=m.M
*_i32(a,uint32(bT))=0
goto bN
bO: *_i32(a,uint32(bY))=0
goto u
i:goto bO
aq:b0=l1
goto ar
at:ag=244
bP:if ag==252{goto bQ
}
b1=Q+ag
b2= *_i32(a,uint32(b1))
if b2!=0{goto bR
}
bS:ag=ag+4
goto bP
bQ:Fn26114(m,Q)
a=m.M
goto i
bR:Fn26114(m,b2)
a=m.M
*_i32(a,uint32(b1))=0
goto bS
C:cI= *_i32(a,uint32(l0-4))
Fn38023(m,cI)
a=m.M
goto D
}
func Fn29256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var d,v,aJ,aK,aL,e,w,aM,aN,aO,aP,x,aQ,aR,b,y int32
var z,A,B,C,D,g,E,F,G,H,I,J,h,K,L,N int32
var O,P,n,Q,R,S,T,U,V,o,W,aS,X,Y,i,Z int32
var aa,ab,j,ac,ad,aT,aU,ae,p,af,ag,aV,aW,ah,q,ai int32
var c,r,aX,aY,aZ,aj,ak,al,am,an,ao,a0,a1,f,a2,ap int32
var a3,aq,a4,k,ar,s,as,at,au,av,t,aw,ax,ay,az,aA int32
var u,a5,aB,a6,l,a7,aC,a8,aD,a9,ba,bb,bc,bd,aE,aF int32
var aG,be,aH int32
var aI,bf,bg,bh,bi int64
d=l3
v=l7
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto d
}
aL=m.G0
e=aL-16
m.G0=e
w= *_i32(a,uint32(l1))
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[194])))
aN=int32(*_u8(a,uint32(w+aM)+256))
aI=0
*_i64(a,uint32(l0)+16)=aI
*_i32(a,uint32(l0)+12)=l2+24
*_i32(a,uint32(l0)+8)=l2+272
*_i32(a,uint32(l0)+4)=w+d*56+52144
*_u8(a,uint32(l0))=uint8(d)
*_i64(a,uint32(l0)+24)=aI
*_i32(a,uint32(l0)+84)=l1+384532
*_i32(a,uint32(l0)+80)=l1+384500
aO=int32(*_u8(a,uint32(v)+uint32(_consts[195])))
*_i32(a,uint32(l0)+44)=l6+aO*3176
*_u8(a,uint32(l0)+40)=uint8(v)
bf= *_i64(a,uint32(l2)+uint32(_consts[196]))
*_i64(a,uint32(l0)+32)=bf
aP= *_i32(a,uint32(l1)+uint32(_consts[197]))
*_i32(a,uint32(l0)+76)=aP
*_i32(a,uint32(l0)+72)=4
x=0
*_i32(a,uint32(l0)+64)=x
*_i32(a,uint32(l0)+88)=l8
*_i32(a,uint32(l0)+92)=x
aQ= *_i32(a,uint32(l1)+uint32(_consts[198]))
*_i32(a,uint32(l0)+68)=base.B2i32(aQ==2)
aR= *_i32(a,uint32(l1)+uint32(_consts[199]))
*_i32(a,uint32(l0)+96)=aR
bg= *_i64(a,uint32(l2)+uint32(_consts[200]))
*_i64(a,uint32(l0)+48)=bg
bh= *_i64(a,uint32(l2)+uint32(_consts[201]))
*_i64(a,uint32(l0)+56)=bh
b=l0+48
y= *_i32(a,uint32(b))
z= -1024
A=int32(*_i16(a,uint32(l4)+2))
B=(A+7)>>3
if B<=z{goto e
}
C=B
f:D=C-1023
if D<y{goto g
}
g=D
h: *_i32(a,uint32(b))=g
E= *_i32(a,uint32(b)+8)
F= -1024
G=int32(*_i16(a,uint32(l4)))
H=(G+7)>>3
if H<=F{goto i
}
I=H
j:J=I-1023
if J<E{goto k
}
h=J
l: *_i32(a,uint32(b)+8)=h
K= *_i32(a,uint32(b)+4)
L=1024
N=A>>3
if L<=N{goto m
}
O=N
n:P=O+1023
if K<P{goto o
}
n=P
p:if n<g{goto q
}
Q=n
r: *_i32(a,uint32(b)+4)=Q
R= *_i32(a,uint32(b)+12)
S=1024
T=G>>3
if S<=T{goto s
}
U=T
t:V=U+1023
if R<V{goto u
}
o=V
v:if o<h{goto w
}
W=o
x: *_i32(a,uint32(b)+12)=W
aS= *_i32(a,uint32(l1)+uint32(_consts[202]))
if aS==3{goto y
}
z:c=l0+100
r= *_i32(a,uint32(l2)+uint32(_consts[207]))
aX= *_i32(a,uint32(l2)+uint32(_consts[208]))
aY= *_i32(a,uint32(l2)+uint32(_consts[209]))
*_i32(a,uint32(c))=l4
*_i32(a,uint32(c)+28)=aY
*_i32(a,uint32(c)+24)=aX
aZ=0
*_u8(a,uint32(c)+8)=uint8(aZ)
aj=int32(*_i16(a,uint32(l4)+2))
ak= -1
al=31
am=int32(*_i16(a,uint32(l4)))
an=3
*_i32(a,uint32(c)+4)=((aj+int32(uint32(aj^ak)>>(uint(al)%32)))<<13+24576)&-65536|int32(uint32(am+int32(uint32(am^ak)>>(uint(al)%32))+an)>>(uint(an)%32))&65535
if r!=0{goto A
}
B:f= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+132)=a2
bi= *_i64(a,uint32(f)+24)
*_i64(a,uint32(l0)+136)=bi
ap= *_i32(a,uint32(l1)+uint32(_consts[211]))
if ap!=2{goto b
}
if int32(1)<<(uint(d)%32)&3538896==0{goto b
}
a3= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l0)+132)=a3
aq= *_i32(a,uint32(f)+32)
*_i32(a,uint32(l0)+140)=aq
*_i32(a,uint32(l0)+136)=aq
a:m.G0=e+16
return
d:base.Wasm_trap_unreachable()
for{}
e:C=z
goto f
g:g=y
goto h
i:I=F
goto j
k:h=E
goto l
m:O=L
goto n
o:n=K
goto p
q:Q=g
goto r
s:U=S
goto t
u:o=R
goto v
w:W=h
goto x
y:X= *_i32(a,uint32(l0)+56)
Y= *_i32(a,uint32(l2)+224)
i= -8-Y<<2
if i<X{goto C
}
Z=i
D: *_i32(a,uint32(l0)+56)=Z
aa= *_i32(a,uint32(l0)+48)
ab= *_i32(a,uint32(l2)+228)
j= -8-ab<<2
if j<aa{goto E
}
ac=j
F: *_i32(a,uint32(l0)+48)=ac
ad= *_i32(a,uint32(l0)+60)
aT= *_i32(a,uint32(l1)+uint32(_consts[203]))
aU=int32(*_u8(a,uint32(d)+uint32(_consts[204])))
ae=aT-(Y+aU)<<2+8
if i<ae{goto G
}
p=i
H:if ad<p{goto I
}
af=p
J: *_i32(a,uint32(l0)+60)=af
ag= *_i32(a,uint32(l0)+52)
aV= *_i32(a,uint32(l1)+uint32(_consts[205]))
aW=int32(*_u8(a,uint32(d)+uint32(_consts[206])))
ah=aV-(ab+aW)<<2+8
if j<ah{goto K
}
q=j
L:if ag<q{goto M
}
ai=q
N: *_i32(a,uint32(l0)+52)=ai
goto z
C:Z=X
goto D
E:ac=aa
goto F
G:p=ae
goto H
I:af=ad
goto J
K:q=ah
goto L
M:ai=ag
goto N
A: *_i32(a,uint32(c)+12)=r
ao= *_i32(a,uint32(r)+uint32(_consts[210]))
a0= *_i32(a,uint32(ao))
*_i32(a,uint32(c)+16)=a0
a1= *_i32(a,uint32(ao)+4)
*_i32(a,uint32(c)+20)=a1
goto B
b:if ap!=1{goto a
}
if int32(base.Ui32(int32(655407))>>(uint(d)%32))&1!=0{goto a
}
if aN==0{goto a
}
a4= *_i32(a,uint32(l5))
*_i32(a,uint32(e)+12)=a4
k=e+12
ar= *_i32(a,uint32(b))
s=int32(*_i16(a,uint32(k)+2))
as= *_i32(a,uint32(b)+4)
if s<as{goto O
}
at=as
P:if s<ar{goto Q
}
au=at
R: *_u16(a,uint32(k)+2)=uint16(au)
av= *_i32(a,uint32(b)+8)
t=int32(*_i16(a,uint32(k)))
aw= *_i32(a,uint32(b)+12)
if t<aw{goto S
}
ax=aw
T:if t<av{goto U
}
ay=ax
V: *_u16(a,uint32(k))=uint16(ay)
az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(az))
u= *_i32(a,uint32(az)+16)
a5=int32(*_i16(a,uint32(e)+14))
aB= *_i32(a,uint32(l0)+8)
a6= *_i32(a,uint32(aB))
l= *_i32(a,uint32(aB)+16)
a7=int32(*_i16(a,uint32(e)+12))
aC=a5+(a6+l*a7)
a8= *_i32(a,uint32(f)+4)
aD=m.T0[a8].(func(*base.Module,int32,int32,int32,int32)int32)(m,aA,u,aC,l)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
ba= *_i32(a,uint32(l0)+4)
bb= *_i32(a,uint32(ba)+4)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32,int32)int32)(m,u+aA,u,l+aC,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
aE=aD-bc
aF=aE>>31
if aD<=(aE^aF-aF)<<2{goto a
}
aG= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(l0)+132)=be
aH= *_i32(a,uint32(aG)+32)
*_i32(a,uint32(l0)+140)=aH
*_i32(a,uint32(l0)+136)=aH
goto a
O:at=s
goto P
Q:au=ar
goto R
S:ax=t
goto T
U:ay=av
goto V
c:return
}
func Fn29291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bp,bq,br,C,q,bs,av,bt,R,bu,aw,bv,bw,bx,ax,by int32
var h,bz,ay,d,bA,i,f,r,s,c,b,D,az,E,k,e int32
var bB,bC,bD,g,j,bE,l,aA,bF,bG,bH,bI,F,G,aB,aC int32
var aD,aE,aF,bJ,S,aG,aH,aI,T,U,aJ,V,H,I,W,X int32
var aK,aL,aM,u,J,aN,bK,bL,bM,bN,n,aO,bO,bP,bQ,bR int32
var K,L,aP,aQ,aR,aS,aT,bS,Y,aU,aV,aW,Z,aX,aa,ab int32
var ac,N,ad,aY,bT,bU,ae,bV,O,bW,o,aZ,bX,bY,bZ,b0 int32
var P,Q,a0,a1,a2,a3,a4,b1,b2,v,b3,b4,w,af,a5,ag int32
var a6,a7,b5,a8,a9,ba,bb,bc,bd,ah,ai,aj,ak,al,p,be int32
var b6,b7,b8,b9,x,ca,cb,y,am,bf,an,bg,bh,cc,ao,bi int32
var bj,bk,ap,aq,ar,z,bl,cd,ce,as,cf,cg,A,ch,ci,B int32
var at,bm,au,bn,bo,cj,t,ck,cl,cm int32
bp=m.G0
bq=m.G4
if bp-bq<65536{goto h
}
br=m.G0
C=br-16
m.G0=C
q=int32(*_u8(a,uint32(l3)+4))
bs= *_i32(a,uint32(l3))
av= *_i32(a,uint32(l3)+12)
bt= *_i32(a,uint32(av))
R= *_i32(a,uint32(l3)+8)
bu= *_i32(a,uint32(l2))
*_i32(a,uint32(C)+12)=bu
aw=C+12
bv= *_i32(a,uint32(R))
bw= *_i32(a,uint32(R)+16)
bx=int32(*_i16(a,uint32(aw)))
ax=3
by=int32(*_i16(a,uint32(aw)+2))
h=bv+bw*(bx>>(uint(ax)%32))+by>>(uint(ax)%32)
bz=int32(*_u16(a,uint32(l2)))
ay=7
d=bz&ay
bA=int32(*_u16(a,uint32(l2)+2))
i=bA&ay
f= *_i32(a,uint32(l0)+uint32(_consts[212]))
r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l3)+44)
b= *_i32(a,uint32(l3)+40)
D= *_i32(a,uint32(l3)+28)
az= *_i32(a,uint32(l3)+24)
E= *_i32(a,uint32(l3)+20)
k= *_i32(a,uint32(l3)+16)
e= *_i32(a,uint32(R)+16)
bB= *_i32(a,uint32(av)+16)
bC= *_i32(a,uint32(l0)+uint32(_consts[213]))
bD=int32(*_u8(a,uint32(bC)+140))
if bD&8!=0{goto i
}
if k!=0{goto j
}
cg=Fn29663(m,l0,l1,s,r,l2,f,b,c)
a=m.M
if cg==0{goto k
}
b:t=f
a:ck= *_i32(a,uint32(bs)+12)
cl=m.T0[ck].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,t,b,bt,bB,l4)
a=m.M
cm=m.ExcPending
if cm!=0{goto l
}
m.G0=C+16
return cl
h:base.Wasm_trap_unreachable()
for{}
i:g=int32(uint32(f)>>1)
if k!=0{goto m
}
O= *_i32(a,uint32(l0)+uint32(_consts[214]))
bW=Fn29663(m,l0,l1,s,r,l2,g,b,c)
a=m.M
if bW==0{goto n
}
c:t=g
goto a
m:j= *_i32(a,uint32(l0)+uint32(_consts[214]))
if E!=0{goto o
}
bN=Fn29663(m,l0,l1,s,r,l2,g,b,c)
a=m.M
if bN==0{goto p
}
d:Y=0
if Y<c{goto q
}
aU=Y
r:aV=0
if aV<b{goto s
}
aW=aV
t:Z=1
aX=b<<(uint(Z)%32)
aa=k<<(uint(Z)%32)
ab=Y
ac=g<<(uint(Z)%32)
u:if ab!=aU{goto v
}
t=g
goto a
o:bE=Fn29663(m,l0,l1,s,r,l2,g,b,c)
a=m.M
if bE==0{goto w
}
e:S=0
if S<c{goto x
}
aG=S
y:aH=0
if aH<b{goto z
}
aI=aH
A:T=1
U=b<<(uint(T)%32)
aJ=g<<(uint(T)%32)
V=E
H=aJ
I=k<<(uint(T)%32)
W=S
X=aJ
B:if base.B2i32(W==aG)==0{goto C
}
t=g
goto a
w:l=Fn29665(m,q)
a=m.M
if i|d==0{goto D
}
if d==0{goto E
}
if i==0{goto F
}
F=1
G=int32(*_u16(a,uint32(l)+4))
aB=2147483647
aC=128
aD= *_i32(a,uint32(l))
aE=2
aF=3
Fn26125(m,((F-int32(uint32(G)>>(uint(F)%32)))*e+h)&aB,e,g&aB,aC,aD+G*i<<(uint(aE)%32),b,(c<<(uint(aF)%32)+d-8)>>(uint(aF)%32)+G,j)
a=m.M
bJ=int32(*_u16(a,uint32(l)+4))
Fn26127(m,int32(uint32(bJ<<7&8388352+g<<(uint(F)%32)-256)>>(uint(F)%32)),aC,g,b,aD+G*d<<(uint(aE)%32),b,c,j)
a=m.M
goto e
D:aA=1
Fn26128(m,h<<(uint(aA)%32),e,g<<(uint(aA)%32),b,b,c)
a=m.M
goto e
E:bF= *_i32(a,uint32(l))
bG=int32(*_u16(a,uint32(l)+4))
Fn26125(m,h,e,g,b,bF+i*bG<<2,b,c,j)
a=m.M
goto e
F:bH= *_i32(a,uint32(l))
bI=int32(*_u16(a,uint32(l)+4))
Fn26127(m,h,e,g,b,bH+d*bI<<2,b,c,j)
a=m.M
goto e
x:aG=c
goto y
z:aI=b
goto A
C:if D!=0{goto G
}
aK=I
H:if D!=0{goto I
}
aL=H
J:aM=0
u=aM
J=aM
K:if base.B2i32(J==aI)==0{goto L
}
V=V+az
H=U+H
I=I+U
W=W+1
X=X+U
goto B
G:aK=H
goto H
I:aL=I
goto J
L:aN=int32(*_u8(a,uint32(J+V)))
bK=int32(*_u16(a,uint32(aL+u)))
bL=int32(*_u16(a,uint32(u+aK)))
bM=int32(uint32(aN*bK+bL*(64-aN)+32)>>6)
*_u16(a,uint32(u+X))=uint16(bM)
u=u+2
J=J+1
goto K
p:n=Fn29665(m,q)
a=m.M
if i|d==0{goto M
}
if d==0{goto N
}
if i==0{goto O
}
K=1
L=int32(*_u16(a,uint32(n)+4))
aP=2147483647
aQ=128
aR= *_i32(a,uint32(n))
aS=2
aT=3
Fn26125(m,((K-int32(uint32(L)>>(uint(K)%32)))*e+h)&aP,e,g&aP,aQ,aR+L*i<<(uint(aS)%32),b,(c<<(uint(aT)%32)+d-8)>>(uint(aT)%32)+L,j)
a=m.M
bS=int32(*_u16(a,uint32(n)+4))
Fn26127(m,int32(uint32(bS<<7&8388352+g<<(uint(K)%32)-256)>>(uint(K)%32)),aQ,g,b,aR+L*d<<(uint(aS)%32),b,c,j)
a=m.M
goto d
M:aO=1
Fn26128(m,h<<(uint(aO)%32),e,g<<(uint(aO)%32),b,b,c)
a=m.M
goto d
N:bO= *_i32(a,uint32(n))
bP=int32(*_u16(a,uint32(n)+4))
Fn26125(m,h,e,g,b,bO+i*bP<<2,b,c,j)
a=m.M
goto d
O:bQ= *_i32(a,uint32(n))
bR=int32(*_u16(a,uint32(n)+4))
Fn26127(m,h,e,g,b,bQ+d*bR<<2,b,c,j)
a=m.M
goto d
q:aU=c
goto r
s:aW=b
goto t
v:N=0
ad=aW
P:if ad==0{aa=aa+aX
ab=ab+1
ac=aX+ac
goto u
}
aY=N+ac
bT=int32(*_u16(a,uint32(N+aa)))
bU=int32(*_u16(a,uint32(aY)))
ae=1
bV=int32(uint32(bT+bU+ae)>>(uint(ae)%32))
*_u16(a,uint32(aY))=uint16(bV)
N=N+2
ad=ad-ae
goto P
n:o=Fn29665(m,q)
a=m.M
if i|d==0{goto Q
}
if d==0{goto R
}
if i==0{goto S
}
P=1
Q=int32(*_u16(a,uint32(o)+4))
a0=2147483647
a1=128
a2= *_i32(a,uint32(o))
a3=2
a4=3
Fn26125(m,((P-int32(uint32(Q)>>(uint(P)%32)))*e+h)&a0,e,g&a0,a1,a2+Q*i<<(uint(a3)%32),b,(c<<(uint(a4)%32)+d-8)>>(uint(a4)%32)+Q,O)
a=m.M
b1=int32(*_u16(a,uint32(o)+4))
Fn26127(m,int32(uint32(b1<<7&8388352+g<<(uint(P)%32)-256)>>(uint(P)%32)),a1,g,b,a2+Q*d<<(uint(a3)%32),b,c,O)
a=m.M
goto c
Q:aZ=1
Fn26128(m,h<<(uint(aZ)%32),e,g<<(uint(aZ)%32),b,b,c)
a=m.M
goto c
R:bX= *_i32(a,uint32(o))
bY=int32(*_u16(a,uint32(o)+4))
Fn26125(m,h,e,g,b,bX+i*bY<<2,b,c,O)
a=m.M
goto c
S:bZ= *_i32(a,uint32(o))
b0=int32(*_u16(a,uint32(o)+4))
Fn26127(m,h,e,g,b,bZ+d*b0<<2,b,c,O)
a=m.M
goto c
j:if E!=0{goto T
}
b9=Fn29663(m,l0,l1,s,r,l2,f,b,c)
a=m.M
if b9==0{goto U
}
f:ao=0
if ao<c{goto V
}
bi=ao
W:bj=0
if bj<b{goto X
}
bk=bj
Y:ap=f
aq=k
ar=ao
Z:if ar!=bi{goto aa
}
t=f
goto a
T:b2=Fn29663(m,l0,l1,s,r,l2,f,b,c)
a=m.M
if b2==0{goto ab
}
g:if D!=0{goto ac
}
a8=k
ad:if D!=0{goto ae
}
a9=f
af:ba=0
if ba<c{goto ag
}
bb=ba
ah:bc=0
if bc<b{goto ai
}
bd=bc
aj:ah=f
ai=a9
aj=E
ak=a8
al=0
ak:if base.B2i32(bb==al)==0{goto al
}
t=f
goto a
ab:v=Fn29665(m,q)
a=m.M
if i|d==0{goto am
}
if d==0{goto an
}
w=int32(*_u16(a,uint32(v)+4))
af= *_i32(a,uint32(v))
if i==0{goto ao
}
a5=1
ag=128
a6=2
a7=3
Fn26119(m,h+(a5-int32(uint32(w)>>(uint(a5)%32)))*e,e,f,ag,af+w*i<<(uint(a6)%32),b,(c<<(uint(a7)%32)+d-8)>>(uint(a7)%32)+w)
a=m.M
b5=int32(*_u16(a,uint32(v)+4))
Fn26121(m,f+b5<<6&4194176-ag,ag,f,b,af+w*d<<(uint(a6)%32),b,c)
a=m.M
goto g
am:Fn26124(m,h,e,f,b,b,c)
a=m.M
goto g
an:b3= *_i32(a,uint32(v))
b4=int32(*_u16(a,uint32(v)+4))
Fn26119(m,h,e,f,b,b3+i*b4<<2,b,c)
a=m.M
goto g
ao:Fn26121(m,h,e,f,b,af+w*d<<2,b,c)
a=m.M
goto g
ac:a8=f
goto ad
ae:a9=k
goto af
ag:bb=c
goto ah
ai:bd=b
goto aj
al:p=0
ap:if base.B2i32(bd==p)!=0{ah=ah+b
ai=ai+b
aj=aj+az
ak=ak+b
al=al+1
goto ak
}
be=int32(*_u8(a,uint32(aj+p)))
b6=int32(*_u8(a,uint32(ai+p)))
b7=int32(*_u8(a,uint32(p+ak)))
b8=int32(uint32(be*b6+b7*(64-be)+32)>>6)
*_u8(a,uint32(ah+p))=uint8(b8)
p=p+1
goto ap
U:x=Fn29665(m,q)
a=m.M
if i|d==0{goto aq
}
if d==0{goto ar
}
y=int32(*_u16(a,uint32(x)+4))
am= *_i32(a,uint32(x))
if i==0{goto as
}
bf=1
an=128
bg=2
bh=3
Fn26119(m,h+(bf-int32(uint32(y)>>(uint(bf)%32)))*e,e,f,an,am+y*i<<(uint(bg)%32),b,(c<<(uint(bh)%32)+d-8)>>(uint(bh)%32)+y)
a=m.M
cc=int32(*_u16(a,uint32(x)+4))
Fn26121(m,f+cc<<6&4194176-an,an,f,b,am+y*d<<(uint(bg)%32),b,c)
a=m.M
goto f
aq:Fn26124(m,h,e,f,b,b,c)
a=m.M
goto f
ar:ca= *_i32(a,uint32(x))
cb=int32(*_u16(a,uint32(x)+4))
Fn26119(m,h,e,f,b,ca+i*cb<<2,b,c)
a=m.M
goto f
as:Fn26121(m,h,e,f,b,am+y*d<<2,b,c)
a=m.M
goto f
V:bi=c
goto W
X:bk=b
goto Y
aa:z=0
at:if z==bk{ap=ap+b
aq=aq+b
ar=ar+1
goto Z
}
bl=ap+z
cd=int32(*_u8(a,uint32(bl)))
ce=int32(*_u8(a,uint32(aq+z)))
as=1
cf=int32(uint32(cd+ce+as)>>(uint(as)%32))
*_u8(a,uint32(bl))=uint8(cf)
z=z+as
goto at
k:A=Fn29665(m,q)
a=m.M
if i|d==0{goto au
}
if d==0{goto av
}
B=int32(*_u16(a,uint32(A)+4))
at= *_i32(a,uint32(A))
if i==0{goto aw
}
bm=1
au=128
bn=2
bo=3
Fn26119(m,h+(bm-int32(uint32(B)>>(uint(bm)%32)))*e,e,f,au,at+B*i<<(uint(bn)%32),b,(c<<(uint(bo)%32)+d-8)>>(uint(bo)%32)+B)
a=m.M
cj=int32(*_u16(a,uint32(A)+4))
Fn26121(m,f+cj<<6&4194176-au,au,f,b,at+B*d<<(uint(bn)%32),b,c)
a=m.M
goto b
au:Fn26124(m,h,e,f,b,b,c)
a=m.M
goto b
av:ch= *_i32(a,uint32(A))
ci=int32(*_u16(a,uint32(A)+4))
Fn26119(m,h,e,f,b,ch+i*ci<<2,b,c)
a=m.M
goto b
aw:Fn26121(m,h,e,f,b,at+B*d<<2,b,c)
a=m.M
goto b
l:return 0
}
func Fn29915(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,b,y,z,A,h,d,c,i,e,B,C,D,E,F,G int32
var j,k,H,I,J,K,L,N,l,n,O,P,Q,R,S,T int32
var o,p,U,V,W,f,q,aw,g,r,s,t,X,ax,Y,Z int32
var aa,ab,ac,u,ad,ae,ay,af,ag,ah,ai,aj,v,ak,al,az int32
var am,an,w,ao,ap,aq,aA,ar,as,x,at,au int32
av=m.G0
b=av+ -64
y=int32(*_i16(a,uint32(l0)+16))
z=int32(*_i16(a,uint32(l0)))
A=y+z
h=int32(*_i16(a,uint32(l0)+8))
d=20091
c=16
i=int32(*_i16(a,uint32(l0)+24))
e=35468
B=h*d>>(uint(c)%32)+h+i*e>>(uint(c)%32)
*_i32(a,uint32(b)+12)=A-B
C=z-y
D=h*e>>(uint(c)%32)-(i+i*d>>(uint(c)%32))
*_i32(a,uint32(b)+8)=C-D
*_i32(a,uint32(b)+4)=C+D
*_i32(a,uint32(b))=A+B
E=int32(*_i16(a,uint32(l0)+18))
F=int32(*_i16(a,uint32(l0)+2))
G=E+F
j=int32(*_i16(a,uint32(l0)+10))
k=int32(*_i16(a,uint32(l0)+26))
H=j*d>>(uint(c)%32)+j+k*e>>(uint(c)%32)
*_i32(a,uint32(b)+28)=G-H
I=F-E
J=j*e>>(uint(c)%32)-(k+k*d>>(uint(c)%32))
*_i32(a,uint32(b)+24)=I-J
*_i32(a,uint32(b)+20)=I+J
*_i32(a,uint32(b)+16)=G+H
K=int32(*_i16(a,uint32(l0)+20))
L=int32(*_i16(a,uint32(l0)+4))
N=K+L
l=int32(*_i16(a,uint32(l0)+12))
n=int32(*_i16(a,uint32(l0)+28))
O=l*d>>(uint(c)%32)+l+n*e>>(uint(c)%32)
*_i32(a,uint32(b)+44)=N-O
P=L-K
Q=l*e>>(uint(c)%32)-(n+n*d>>(uint(c)%32))
*_i32(a,uint32(b)+40)=P-Q
*_i32(a,uint32(b)+36)=P+Q
*_i32(a,uint32(b)+32)=N+O
R=int32(*_i16(a,uint32(l0)+6))
S=int32(*_i16(a,uint32(l0)+22))
T=R-S
o=int32(*_i16(a,uint32(l0)+14))
p=int32(*_i16(a,uint32(l0)+30))
U=o*e>>(uint(c)%32)-(p*d>>(uint(c)%32)+p)
*_i32(a,uint32(b)+56)=T-U
*_i32(a,uint32(b)+52)=T+U
V=S+R
W=o+o*d>>(uint(c)%32)+p*e>>(uint(c)%32)
*_i32(a,uint32(b)+60)=V-W
*_i32(a,uint32(b)+48)=W+V
f=l1
q=0
for{aw=int32(*_u8(a,uint32(f)))
g=q+b
r=16
s= *_i32(a,uint32(g+r))
t= *_i32(a,uint32(g+48))
X=s*20091>>(uint(r)%32)+s+t*35468>>(uint(r)%32)
ax= *_i32(a,uint32(g))
Y=ax+4
Z= *_i32(a,uint32(g+32))
aa=Y+Z
ab=aw+(X+aa)>>3
ac=0
if ac<ab{u=ab
}else{u=ac
}
if 255<=u{ad=255
}else{ad=u
}
*_u8(a,uint32(f))=uint8(ad)
ae=f+1
ay=int32(*_u8(a,uint32(ae)))
af=16
ag=s*35468>>(uint(af)%32)-(t+t*20091>>(uint(af)%32))
ah=Y-Z
ai=ay+(ag+ah)>>3
aj=0
if aj<ai{v=ai
}else{v=aj
}
if 255<=v{ak=255
}else{ak=v
}
*_u8(a,uint32(ae))=uint8(ak)
al=f+2
az=int32(*_u8(a,uint32(al)))
am=az+(ah-ag)>>3
an=0
if an<am{w=am
}else{w=an
}
if 255<=w{ao=255
}else{ao=w
}
*_u8(a,uint32(al))=uint8(ao)
ap=3
aq=f+ap
aA=int32(*_u8(a,uint32(aq)))
ar=aA+(aa-X)>>(uint(ap)%32)
as=0
if as<ar{x=ar
}else{x=as
}
if 255<=x{at=255
}else{at=x
}
*_u8(a,uint32(aq))=uint8(at)
au=q+4
if au!=16{f=f+32
q=au
continue
}
break
break
}
return
}
func Fn30122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,O,P,j,Q,b,k,l,R,u,v,S,T,n,w,x int32
var y,U,V,W,z,X,A,Y,d,B,o,Z,C,D,p,E int32
var aa,f,ap,F,aq,ab,G,ar,ac,ad,ae,c,af,ag,g,h int32
var ah,ai,aj,q,r,H,e,I,s,i,as,ak,at,au,av,J int32
var K,L,N,al,aw,am,an,ao int32
_=ap
*_i32(a,uint32(l4))=l3
if 9<=l3{goto a
}
t=1
O=t<<(uint(l3)%32)
P=l2-t
j=int32(uint32(int32(int64(O)+int64(P)))>>(uint(l3)%32))
Q=l1-t
b=int32(uint32(int32(int64(O)+int64(Q)))>>(uint(l3)%32))
k=b<<2
l=l3
f:R=1
u=l+R
v=R<<(uint(l-l3)%32)
if v<j{goto g
}
h:if u!=9{l=u
goto f
}
d=9
i:if l3==d{goto a
}
if d<l3{goto j
}
B=l3
k:if d<=l3{c=B
goto b
}
o=d
l:if j<=0{goto m
}
Z=int32(1)<<(uint(o-l3)%32)
C=0
D=l0+4
n:if 0<b{goto o
}
p:ae=C+1
if ae<j{C=ae
D=D+b<<2
goto n
}
c=o
b:if l3==c{goto a
}
af=int32(1)<<(uint(c)%32)
ag=int32(uint32(int32(int64(af)+int64(P)))>>(uint(c)%32))
if ag<=0{goto c
}
g=int32(uint32(int32(int64(af)+int64(Q)))>>(uint(c)%32))
if g<=0{goto c
}
h=c-l3
ah=g&3
ai=0
aj=ai
q=l0
r=ai
q:H=0
if base.B2i32(uint32(g)<4)==H{goto r
}
K=H
s:L=K+r
N=q+K<<2
al=ah
t:aw= *_i32(a,uint32(l0+L<<(uint(h)%32)<<2))
*_i32(a,uint32(N))=aw
am=1
an=al-am
if an!=0{L=L+am
N=N+4
al=an
goto t
}
u:ao=aj+1
if ao!=ag{aj=ao
q=q+g<<2
r=r+b
goto q
}
c: *_i32(a,uint32(l4))=c
a:return
g:S=int32(1)<<(uint(u-l3)%32)
T=v
n=l0
v:w=0
if k==w{A=w
goto d
}
x=n
y=n+v*k
U=k
w:V=int32(*_u8(a,uint32(x)))
W=int32(*_u8(a,uint32(y)))
if V==W{goto x
}
A=V-W
d:if A!=0{d=l
goto i
}
Y=int32(int64(T)+int64(S))
if Y<j{T=Y
n=n+k*S
goto v
}
goto h
x:z=1
X=U-z
if X!=0{x=x+z
y=y+z
U=X
goto w
}
A=w
goto d
j:B=d
goto k
m:c=d
goto b
o:p=0
E=D
y:aa=p+1
f=int32(int64(p)+int64(Z))
ap=base.B2i32(f<b)
if f<b{goto z
}
F=b
A:if F<=aa{goto e
}
aq= *_i32(a,uint32(l0+b*C<<2+p<<2))
ab=aa
G=E
B:ar= *_i32(a,uint32(G))
if aq==ar{goto C
}
ad=o-1
if l3<ad{o=ad
goto l
}
c=B
goto b
e:if f<b{p=f
E=E+Z<<2
goto y
}
goto p
z:F=f
goto A
C:ac=ab+1
if ac<F{ab=ac
G=G+4
goto B
}
goto e
r:e=q
I=H
D:s=I+r
i=2
as= *_i32(a,uint32(l0+s<<(uint(h)%32)<<(uint(i)%32)))
*_i32(a,uint32(e))=as
ak=4
at= *_i32(a,uint32(l0+(s+1)<<(uint(h)%32)<<(uint(i)%32)))
*_i32(a,uint32(e+ak))=at
au= *_i32(a,uint32(l0+(s+i)<<(uint(h)%32)<<(uint(i)%32)))
*_i32(a,uint32(e+8))=au
av= *_i32(a,uint32(l0+(s+3)<<(uint(h)%32)<<(uint(i)%32)))
*_i32(a,uint32(e+12))=av
J=I+ak
if g&2147483644!=J{e=e+16
I=J
goto D
}
if ah==0{goto u
}
K=J
goto s
}
func Fn30509(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,Z,aa,w,b,x,ab,ac,f,y,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,k,ap,aq,ar,z,as,at,au,A int32
var av,B,aw,C,D,E,ax,F,l,n,c,G,ay,H,g,I int32
var az,J,d,o,p,q,K,r,aA,aB,L,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,N,O,P,aO,aP,h,s,Q,t int32
var R,u,aQ,v,S,aR,T,U,e,V,aS,aT,i,W,aU,aV int32
var aW,j,aX int32
X=m.G0
Y=m.G4
if X-Y<65536{goto f
}
Z=m.G0
m.G0=Z-32
aa= *_i32(a,uint32(l0)+320)
w= *_i32(a,uint32(l0)+448)
b= *_i32(a,uint32(l0)+428)
x= *_i32(a,uint32(b)+48)
ab= *_i32(a,uint32(b)+52)
if uint32(x)<uint32(ab){goto g
}
h:C= *_i32(a,uint32(l0)+328)
if 0<C{goto i
}
aQ= *_i32(a,uint32(l0)+148)
v=aQ+1
*_i32(a,uint32(l0)+148)=v
S= *_i32(a,uint32(l0)+320)
if uint32(S)<=uint32(v){goto c
}
aR= *_i32(a,uint32(l0)+428)
T=v
U=S
e=aR
j:V= *_i32(a,uint32(l0)+332)
if uint32(T)<uint32(U-1){goto k
}
aT= *_i32(a,uint32(V)+72)
*_i32(a,uint32(e)+52)=aT
i=e
d:W=0
*_i32(a,uint32(i)+48)=W
*_i32(a,uint32(i)+40)=W
j=3
b:aX=m.G0
m.G0=aX+32
return j
f:base.Wasm_trap_unreachable()
for{}
g:ac= *_i32(a,uint32(l0)+276)
f=x
y=ac
l:if y==0{goto e
}
ad= *_i32(a,uint32(b)+44)
if ad!=0{goto e
}
ae= *_i32(a,uint32(l0)+428)
af= *_i32(a,uint32(l0)+444)
ag= *_i32(a,uint32(af)+12)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto m
}
aj= *_i32(a,uint32(l0)+448)
ak= *_i32(a,uint32(aj))
m.T0[ak].(func(*base.Module,int32))(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+276)
an= *_i32(a,uint32(l0)+348)
ao=base.I32_div_u_s(am,an)
*_i32(a,uint32(ae)+44)=ao
e:k= *_i32(a,uint32(b)+40)
ap= *_i32(a,uint32(l0)+348)
aq= *_i32(a,uint32(l0)+444)
ar= *_i32(a,uint32(aq)+8)
z=m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b+56,f,k,ap-k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+348)
if z!=at-k{goto n
}
A= *_i32(a,uint32(l0)+276)
if A!=0{goto o
}
p: *_i32(a,uint32(b)+40)=0
B=f+1
aw= *_i32(a,uint32(b)+52)
if uint32(B)<uint32(aw){f=B
y=A
goto l
}
goto h
a:return 0
m:j=0
goto b
n: *_i32(a,uint32(b)+48)=f
au= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=au+z
j=0
goto b
o:av= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=av-1
goto p
c:aU= *_i32(a,uint32(l0)+436)
aV= *_i32(a,uint32(aU)+12)
m.T0[aV].(func(*base.Module,int32))(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j=4
goto b
i:D=aa-1
E=96
ax= *_i32(a,uint32(l0)+148)
F=C
l=ax
n=0
q:c= *_i32(a,uint32(l0+332+n<<2))
if l==D{goto r
}
G=12
s:ay= *_i32(a,uint32(c+G))
if 0<ay{goto t
}
h=F
s=l
u:Q=n+1
if Q<h{F=h
l=s
n=Q
goto q
}
t=s+1
*_i32(a,uint32(l0)+148)=t
R= *_i32(a,uint32(l0)+320)
if uint32(R)<=uint32(t){goto c
}
u= *_i32(a,uint32(l0)+428)
if h<2{T=t
U=R
e=u
goto j
}
*_i32(a,uint32(u)+52)=1
i=u
goto d
r:G=72
goto s
t:H= *_i32(a,uint32(c)+4)
g=H<<2
I=g+(b+E)
az= *_i32(a,uint32(c)+12)
J=0
o=J
q=J
r=az-1
d=o
p=q
K=r
v:aA= *_i32(a,uint32(g+(b+56)))
aB= *_i32(a,uint32(aA+d))
L= *_i32(a,uint32(I))
aC= *_i32(a,uint32(L+K<<2))
aD= *_i32(a,uint32(d+L))
aE= *_i32(a,uint32(c)+28)
aF= *_i32(a,uint32(g+(w+E)))
m.T0[aF].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l0,H,aB,aC,aD,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(I))
aI= *_i32(a,uint32(aH+d))
aJ= *_i32(a,uint32(l1+g))
aK= *_i32(a,uint32(aJ+d))
aL= *_i32(a,uint32(c)+28)
aM= *_i32(a,uint32(w)+136)
m.T0[aM].(func(*base.Module,int32,int32,int32,int32))(m,l0,aI,aK,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
N=p+1
O= *_i32(a,uint32(l0)+148)
if O==D{goto w
}
P=12
x:aO= *_i32(a,uint32(c+P))
if N<aO{o=d+4
q=N
r=p
d=o
p=q
K=r
goto v
}
aP= *_i32(a,uint32(l0)+328)
h=aP
s=O
goto u
w:P=72
goto x
k:aS= *_i32(a,uint32(V)+12)
*_i32(a,uint32(e)+52)=aS
i=e
goto d
}
func Fn31754(m*base.Module,l0 int32){a:=m.M
var b8,b9,O,aU,ca,cb,P,aV,cc,cd,Q,aW,ce,cf,R,aX int32
var cg,ch,S,aY,ci,cj,T,aZ,ck,cl,U,a0,cm,cn,V,a1 int32
var co,a2,bm,bn,am,W,an,X,cp,cq,Y,a3,cr,cs,Z,a4 int32
var ct,cu,aa,a5,cv,cw,ab,a6,cx,cy,ac,a7,cz,a8,bo,bp int32
var ao,ad,ap,cA,ae,a9,cB,cC,af,ba,cD,ag int32
var cE,cF,cG,cH,bq,br,bs,bt,bu,bv,bb,ah,cI,cJ,bw,bx float64
var by,cK,bz,bA,cL,cM,cN,bB,bC,bc,bD,bE,bF,bd,bG,bH float64
var bI,bJ,F,cO,aq,ar,cP,cQ,cR,cS,y,bK,G,cT,as,at float64
var cU,cV,cW,cX,s,bL,t,H,cY,au,av,cZ,c0,c1,c2,z float64
var c3,aw,ax,c4,c5,c6,c7,A,bM,bN,I,c8,ay,az,c9,da float64
var db,dc,B,bO,J,dd,aA,aB,de,df,dg,dh,C,bP,f,di float64
var aC,aD,dj,dk,dl,dm,u,q,dn,aE,aF,do,dp,dq,dr,g float64
var ds,dt,du,ai,dv,be,h,c,dw,l,n,bQ,d,bR,K,bS float64
var bT,aj,bU,bf,bV,bW,b,dx,dy,bX,bY,L,i,dz,aG,aH float64
var dA,dB,dC,dD,v,dE,dF,dG,dH,aI,dI,aJ,aK,dJ,dK,dL float64
var dM,w,dN,aL,aM,dO,dP,dQ,dR,x,r,dS,aN,aO,dT,dU float64
var dV,dW,j,dX,dY,dZ,ak,d0,bg,k,d1,aP,aQ,d2,d3,d4 float64
var d5,D,d6,aR,aS,d7,d8,d9,ea,E,o,p,bZ,e,b0,N float64
var b1,b2,al,b3,bh,b4,b5,aT float64
var b6,bi,bj,b7,bk,bl int64
b8=int32(*_u8(a,uint32(l0)+56))
if b8==0{goto v
}
w:return
v:cE= *_f64(a,uint32(l0)+16)
if 9218868437227405312<uint64(base.I64_reinterpret_f64(cE)&9223372036854775807){goto x
}
y:cL= *_f64(a,uint32(l0)+8)
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(cL)&9223372036854775807))==0{goto z
}
cN= *_f64(a,uint32(l0))
bB=base.F64_div(base.F64_add(cN,float64(2.1086676e+14)),float64(8.64e+07))
*_f64(a,uint32(l0)+8)=bB
bC=bB
A:bc=base.F64_add(bC,float64(-2.4478915e+06))
bD=base.F64_add(base.F64_mul(bc,float64(0.22997150421858628)),float64(5.556284436750021))
bE=float64(6.283185307179586)
bF=float64(-6.283185307179586)
bd=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bD,bE)),bF),bD)
bG=base.F64_add(base.F64_add(base.F64_mul(bc,float64(-0.001944368345221015)),bd),float64(-0.6342598060246725))
bH=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bG,bE)),bF),bG)
bI= *_f64(a,uint32(l0)+16)
bJ=base.F64_sub(bd,bI)
F=base.F64_sub(base.F64_add(bJ,bJ),bH)
b9=m.G0
O=b9-16
m.G0=O
aU=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(F))>>32))&2147483647
if uint32(aU)<=1072243195{goto B
}
if 2146435072<=uint32(aU){goto C
}
ca=Fn37864(m,F,O)
a=m.M
aq= *_f64(a,uint32(O)+8)
ar= *_f64(a,uint32(O))
switch ca&3-1{case 0:goto D
case 1:goto E
case 2:goto F
default:}
cP=Fn37865(m,ar,aq,1)
a=m.M
y=cP
c:m.G0=O+16
bK=base.F64_mul(y,float64(0.022233749341155764))
G= *_f64(a,uint32(l0)+24)
cb=m.G0
P=cb-16
m.G0=P
aV=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(G))>>32))&2147483647
if uint32(aV)<=1072243195{goto G
}
if 2146435072<=uint32(aV){goto H
}
cc=Fn37864(m,G,P)
a=m.M
as= *_f64(a,uint32(P)+8)
at= *_f64(a,uint32(P))
switch cc&3-1{case 0:goto I
case 1:goto J
case 2:goto K
default:}
cU=Fn37865(m,at,as,1)
a=m.M
s=cU
d:m.G0=P+16
bL=base.F64_mul(s,float64(0.003242821750205464))
t=base.F64_add(bH,base.F64_add(base.F64_sub(bK,bL),base.F64_mul(s,float64(-0.00645771823237902))))
H=base.F64_add(t,t)
cd=m.G0
Q=cd-16
m.G0=Q
aW=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(H))>>32))&2147483647
if uint32(aW)<=1072243195{goto L
}
if 2146435072<=uint32(aW){goto M
}
ce=Fn37864(m,H,Q)
a=m.M
au= *_f64(a,uint32(Q)+8)
av= *_f64(a,uint32(Q))
switch ce&3-1{case 0:goto N
case 1:goto O
case 2:goto P
default:}
cZ=Fn37865(m,av,au,1)
a=m.M
z=cZ
e:m.G0=Q+16
cf=m.G0
R=cf-16
m.G0=R
aX=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(t))>>32))&2147483647
if uint32(aX)<=1072243195{goto Q
}
if 2146435072<=uint32(aX){goto R
}
cg=Fn37864(m,t,R)
a=m.M
aw= *_f64(a,uint32(R)+8)
ax= *_f64(a,uint32(R))
switch cg&3-1{case 0:goto S
case 1:goto T
case 2:goto U
default:}
c4=Fn37865(m,ax,aw,1)
a=m.M
A=c4
f:m.G0=R+16
bM=base.F64_add(base.F64_mul(z,float64(0.0037350045992678655)),base.F64_sub(base.F64_add(base.F64_add(bd,bK),base.F64_mul(A,float64(0.10975677534091541))),bL))
bN=base.F64_sub(bM,bI)
I=base.F64_add(bN,bN)
ch=m.G0
S=ch-16
m.G0=S
aY=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(I))>>32))&2147483647
if uint32(aY)<=1072243195{goto V
}
if 2146435072<=uint32(aY){goto W
}
ci=Fn37864(m,I,S)
a=m.M
ay= *_f64(a,uint32(S)+8)
az= *_f64(a,uint32(S))
switch ci&3-1{case 0:goto X
case 1:goto Y
case 2:goto Z
default:}
c9=Fn37865(m,az,ay,1)
a=m.M
B=c9
g:m.G0=S+16
bO=base.F64_add(base.F64_mul(bc,float64(-0.0009242199067718253)),float64(5.559050068029439))
J= *_f64(a,uint32(l0)+24)
cj=m.G0
T=cj-16
m.G0=T
aZ=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32))&2147483647
if uint32(aZ)<=1072243195{goto aa
}
if 2146435072<=uint32(aZ){goto ab
}
ck=Fn37864(m,J,T)
a=m.M
aA= *_f64(a,uint32(T)+8)
aB= *_f64(a,uint32(T))
switch ck&3-1{case 0:goto ac
case 1:goto ad
case 2:goto ae
default:}
de=Fn37865(m,aB,aA,1)
a=m.M
C=de
h:m.G0=T+16
bP=base.F64_add(base.F64_mul(C,float64(-0.0027925268031909274)),base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bO,float64(6.283185307179586))),float64(-6.283185307179586)),bO))
f=base.F64_sub(base.F64_add(bM,base.F64_mul(B,float64(0.011489502465878671))),bP)
cl=m.G0
U=cl-16
m.G0=U
a0=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32))&2147483647
if uint32(a0)<=1072243195{goto af
}
if 2146435072<=uint32(a0){goto ag
}
cm=Fn37864(m,f,U)
a=m.M
aC= *_f64(a,uint32(U)+8)
aD= *_f64(a,uint32(U))
switch cm&3-1{case 0:goto ah
case 1:goto ai
case 2:goto aj
default:}
dj=Fn37865(m,aD,aC,1)
a=m.M
u=dj
i:m.G0=U+16
q=base.F64_mul(u,float64(0.9959703679307047))
cn=m.G0
V=cn-16
m.G0=V
a1=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32))&2147483647
if uint32(a1)<=1072243195{goto ak
}
if 2146435072<=uint32(a1){g=base.F64_sub(f,f)
goto j
}
co=Fn37864(m,f,V)
a=m.M
aE= *_f64(a,uint32(V)+8)
aF= *_f64(a,uint32(V))
switch co&3-1{case 0:goto al
case 1:goto am
case 2:goto an
default:}
do=Fn37863(m,aF,aE)
a=m.M
g=do
j:m.G0=V+16
if base.F64_eq(g,g)&base.F64_eq(q,q)==0{goto ao
}
b6=base.I64_reinterpret_f64(g)
a2=base.I32_wrap_i64(int64(uint64(b6)>>32))
bm=base.I32_wrap_i64(b6)
if a2-1072693248|bm==0{goto ap
}
bn=int32(uint32(a2)>>30)&2
bi=base.I64_reinterpret_f64(q)
am=bn|base.I32_wrap_i64(int64(uint64(bi)>>63))
W=base.I32_wrap_i64(int64(uint64(bi)>>32))&2147483647
if W|base.I32_wrap_i64(bi)==0{goto aq
}
an=a2&2147483647
if an|bm==0{goto ar
}
if an!=2146435072{goto as
}
if W!=2146435072{goto at
}
dt= *_f64(a,uint32(am<<3)+uint32(_consts[215]))
h=dt
a:c=base.F64_add(bP,h)
*_f64(a,uint32(l0)+32)=c
dw= *_f64(a,uint32(l0)+8)
l=base.F64_mul(u,float64(0.08968292035820834))
bj=base.I64_reinterpret_f64(l)
X=base.I32_wrap_i64(int64(uint64(bj)>>32))&2147483647
if 1072693248<=uint32(X){goto au
}
if uint32(X)<=1071644671{goto av
}
bQ=float64(1)
d=base.F64_mul(base.F64_sub(bQ,base.F64_abs(l)),float64(0.5))
bR=base.F64_div(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),bQ))
K=base.F64_sqrt(d)
if 1072640819<=uint32(X){goto aw
}
bT=float64(0.7853981633974483)
aj=base.F64_reinterpret_i64(base.I64_reinterpret_f64(K)& -4294967296)
bU=base.F64_div(base.F64_sub(d,base.F64_mul(aj,aj)),base.F64_add(K,aj))
bf=base.F64_add(base.F64_sub(base.F64_sub(bT,base.F64_add(aj,aj)),base.F64_sub(base.F64_mul(base.F64_add(K,K),bR),base.F64_sub(float64(6.123233995736766e-17),base.F64_add(bU,bU)))),bT)
ax:if bj<0{goto ay
}
bV=bf
az:bW=bV
aA:b=bW
q:if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(dw)&9223372036854775807))==0{goto aB
}
dy= *_f64(a,uint32(l0))
bX=base.F64_div(base.F64_add(dy,float64(2.1086676e+14)),float64(8.64e+07))
*_f64(a,uint32(l0)+8)=bX
bY=bX
aC:cp=1
*_u8(a,uint32(l0)+56)=uint8(cp)
L=base.F64_div(base.F64_add(bY,float64(-2.451545e+06)),float64(36525))
i=base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(L,base.F64_mul(L,float64(5.027777777777778e-07))),L),base.F64_add(base.F64_mul(base.F64_mul(L,float64(-1.6666666666666665e-07)),L),base.F64_add(base.F64_mul(L,float64(-0.013004166666666666)),float64(23.439292)))),float64(0.017453292519943295))
cq=m.G0
Y=cq-16
m.G0=Y
a3=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(a3)<=1072243195{goto aD
}
if 2146435072<=uint32(a3){goto aE
}
cr=Fn37864(m,i,Y)
a=m.M
aG= *_f64(a,uint32(Y)+8)
aH= *_f64(a,uint32(Y))
switch cr&3-1{case 0:goto aF
case 1:goto aG
case 2:goto aH
default:}
dA=Fn37865(m,aH,aG,1)
a=m.M
v=dA
k:m.G0=Y+16
cs=m.G0
Z=cs-16
m.G0=Z
a4=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(a4)<=1072243195{goto aI
}
if 2146435072<=uint32(a4){goto aJ
}
ct=Fn37864(m,b,Z)
a=m.M
dF= *_f64(a,uint32(Z))
dG= *_f64(a,uint32(Z)+8)
dH=Fn37894(m,dF,dG,ct&1)
a=m.M
aI=dH
r:m.G0=Z+16
cu=m.G0
aa=cu-16
m.G0=aa
a5=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(a5)<=1072243195{goto aK
}
if 2146435072<=uint32(a5){w=base.F64_sub(i,i)
goto l
}
cv=Fn37864(m,i,aa)
a=m.M
aJ= *_f64(a,uint32(aa)+8)
aK= *_f64(a,uint32(aa))
switch cv&3-1{case 0:goto aL
case 1:goto aM
case 2:goto aN
default:}
dJ=Fn37863(m,aK,aJ)
a=m.M
w=dJ
l:m.G0=aa+16
cw=m.G0
ab=cw-16
m.G0=ab
a6=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(a6)<=1072243195{goto aO
}
if 2146435072<=uint32(a6){goto aP
}
cx=Fn37864(m,c,ab)
a=m.M
aL= *_f64(a,uint32(ab)+8)
aM= *_f64(a,uint32(ab))
switch cx&3-1{case 0:goto aQ
case 1:goto aR
case 2:goto aS
default:}
dO=Fn37865(m,aM,aL,1)
a=m.M
x=dO
m:m.G0=ab+16
r=base.F64_sub(base.F64_mul(w,x),base.F64_mul(aI,v))
cy=m.G0
ac=cy-16
m.G0=ac
a7=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(a7)<=1072243195{goto aT
}
if 2146435072<=uint32(a7){j=base.F64_sub(c,c)
goto n
}
cz=Fn37864(m,c,ac)
a=m.M
aN= *_f64(a,uint32(ac)+8)
aO= *_f64(a,uint32(ac))
switch cz&3-1{case 0:goto aU
case 1:goto aV
case 2:goto aW
default:}
dT=Fn37863(m,aO,aN)
a=m.M
j=dT
n:m.G0=ac+16
if base.F64_eq(j,j)&base.F64_eq(r,r)==0{goto aX
}
b7=base.I64_reinterpret_f64(j)
a8=base.I32_wrap_i64(int64(uint64(b7)>>32))
bo=base.I32_wrap_i64(b7)
if a8-1072693248|bo==0{goto aY
}
bp=int32(uint32(a8)>>30)&2
bk=base.I64_reinterpret_f64(r)
ao=bp|base.I32_wrap_i64(int64(uint64(bk)>>63))
ad=base.I32_wrap_i64(int64(uint64(bk)>>32))&2147483647
if ad|base.I32_wrap_i64(bk)==0{goto aZ
}
ap=a8&2147483647
if ap|bo==0{goto a0
}
if ap!=2146435072{goto a1
}
if ad!=2146435072{goto a2
}
dY= *_f64(a,uint32(ao<<3)+uint32(_consts[215]))
k=dY
b: *_f64(a,uint32(l0)+40)=k
cA=m.G0
ae=cA-16
m.G0=ae
a9=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(a9)<=1072243195{goto a3
}
if 2146435072<=uint32(a9){goto a4
}
cB=Fn37864(m,b,ae)
a=m.M
aP= *_f64(a,uint32(ae)+8)
aQ= *_f64(a,uint32(ae))
switch cB&3-1{case 0:goto a5
case 1:goto a6
case 2:goto a7
default:}
d2=Fn37865(m,aQ,aP,1)
a=m.M
D=d2
o:m.G0=ae+16
cC=m.G0
af=cC-16
m.G0=af
ba=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(ba)<=1072243195{goto a8
}
if 2146435072<=uint32(ba){E=base.F64_sub(b,b)
goto p
}
cD=Fn37864(m,b,af)
a=m.M
aR= *_f64(a,uint32(af)+8)
aS= *_f64(a,uint32(af))
switch cD&3-1{case 0:goto a9
case 1:goto ba
case 2:goto bb
default:}
d7=Fn37863(m,aS,aR)
a=m.M
E=d7
p:m.G0=af+16
o=base.F64_add(base.F64_mul(w,D),base.F64_mul(x,base.F64_mul(v,E)))
bl=base.I64_reinterpret_f64(o)
ag=base.I32_wrap_i64(int64(uint64(bl)>>32))&2147483647
if 1072693248<=uint32(ag){goto bc
}
if uint32(ag)<=1071644671{goto bd
}
bZ=float64(1)
e=base.F64_mul(base.F64_sub(bZ,base.F64_abs(o)),float64(0.5))
b0=base.F64_div(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),bZ))
N=base.F64_sqrt(e)
if 1072640819<=uint32(ag){goto be
}
b2=float64(0.7853981633974483)
al=base.F64_reinterpret_i64(base.I64_reinterpret_f64(N)& -4294967296)
b3=base.F64_div(base.F64_sub(e,base.F64_mul(al,al)),base.F64_add(N,al))
bh=base.F64_add(base.F64_sub(base.F64_sub(b2,base.F64_add(al,al)),base.F64_sub(base.F64_mul(base.F64_add(N,N),b0),base.F64_sub(float64(6.123233995736766e-17),base.F64_add(b3,b3)))),b2)
bf:if bl<0{goto bg
}
b4=bh
bh:b5=b4
bi:aT=b5
s: *_f64(a,uint32(l0)+48)=aT
goto w
x:cF= *_f64(a,uint32(l0)+8)
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(cF)&9223372036854775807))==0{goto bj
}
cH= *_f64(a,uint32(l0))
bq=base.F64_div(base.F64_add(cH,float64(2.1086676e+14)),float64(8.64e+07))
*_f64(a,uint32(l0)+8)=bq
br=bq
bk:bs=base.F64_mul(base.F64_add(br,float64(-2.4478915e+06)),float64(0.017202791632524146))
bt=float64(6.283185307179586)
bu=float64(-6.283185307179586)
bv=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bs,bt)),bu),bs),float64(4.87650757829735)),float64(-4.935239984568769))
bb=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bv,bt)),bu),bv)
*_f64(a,uint32(l0+24))=bb
ah=bb
bl:cI=Fn37866(m,ah)
a=m.M
cJ=Fn37892(m,ah)
a=m.M
bw=float64(-0.016713)
bx=base.F64_sub(base.F64_add(base.F64_mul(cJ,bw),ah),bb)
by=base.F64_sub(ah,base.F64_div(bx,base.F64_add(base.F64_mul(cI,bw),float64(1))))
if base.F64_gt(base.F64_abs(bx),float64(1e-05))!=0{ah=by
goto bl
}
cK=Fn37895(m,base.F64_mul(by,float64(0.5)))
a=m.M
bz=Fn37860(m,base.F64_mul(cK,float64(1.016855026112798)))
a=m.M
bA=base.F64_add(base.F64_add(bz,bz),float64(4.935239984568769))
*_f64(a,uint32(l0+16))=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bA,float64(6.283185307179586))),float64(-6.283185307179586)),bA)
goto y
bj:cG= *_f64(a,uint32(l0)+8)
br=cG
goto bk
z:cM= *_f64(a,uint32(l0)+8)
bC=cM
goto A
B:if uint32(aU)<1045430272{y=F
goto c
}
cO=Fn37865(m,F,float64(0),0)
a=m.M
y=cO
goto c
C:y=base.F64_sub(F,F)
goto c
F:cS=Fn37863(m,ar,aq)
a=m.M
y=base.F64_neg(cS)
goto c
E:cR=Fn37865(m,ar,aq,1)
a=m.M
y=base.F64_neg(cR)
goto c
D:cQ=Fn37863(m,ar,aq)
a=m.M
y=cQ
goto c
G:if uint32(aV)<1045430272{s=G
goto d
}
cT=Fn37865(m,G,float64(0),0)
a=m.M
s=cT
goto d
H:s=base.F64_sub(G,G)
goto d
K:cX=Fn37863(m,at,as)
a=m.M
s=base.F64_neg(cX)
goto d
J:cW=Fn37865(m,at,as,1)
a=m.M
s=base.F64_neg(cW)
goto d
I:cV=Fn37863(m,at,as)
a=m.M
s=cV
goto d
L:if uint32(aW)<1045430272{z=H
goto e
}
cY=Fn37865(m,H,float64(0),0)
a=m.M
z=cY
goto e
M:z=base.F64_sub(H,H)
goto e
P:c2=Fn37863(m,av,au)
a=m.M
z=base.F64_neg(c2)
goto e
O:c1=Fn37865(m,av,au,1)
a=m.M
z=base.F64_neg(c1)
goto e
N:c0=Fn37863(m,av,au)
a=m.M
z=c0
goto e
Q:if uint32(aX)<1045430272{A=t
goto f
}
c3=Fn37865(m,t,float64(0),0)
a=m.M
A=c3
goto f
R:A=base.F64_sub(t,t)
goto f
U:c7=Fn37863(m,ax,aw)
a=m.M
A=base.F64_neg(c7)
goto f
T:c6=Fn37865(m,ax,aw,1)
a=m.M
A=base.F64_neg(c6)
goto f
S:c5=Fn37863(m,ax,aw)
a=m.M
A=c5
goto f
V:if uint32(aY)<1045430272{B=I
goto g
}
c8=Fn37865(m,I,float64(0),0)
a=m.M
B=c8
goto g
W:B=base.F64_sub(I,I)
goto g
Z:dc=Fn37863(m,az,ay)
a=m.M
B=base.F64_neg(dc)
goto g
Y:db=Fn37865(m,az,ay,1)
a=m.M
B=base.F64_neg(db)
goto g
X:da=Fn37863(m,az,ay)
a=m.M
B=da
goto g
aa:if uint32(aZ)<1045430272{C=J
goto h
}
dd=Fn37865(m,J,float64(0),0)
a=m.M
C=dd
goto h
ab:C=base.F64_sub(J,J)
goto h
ae:dh=Fn37863(m,aB,aA)
a=m.M
C=base.F64_neg(dh)
goto h
ad:dg=Fn37865(m,aB,aA,1)
a=m.M
C=base.F64_neg(dg)
goto h
ac:df=Fn37863(m,aB,aA)
a=m.M
C=df
goto h
af:if uint32(a0)<1045430272{u=f
goto i
}
di=Fn37865(m,f,float64(0),0)
a=m.M
u=di
goto i
ag:u=base.F64_sub(f,f)
goto i
aj:dm=Fn37863(m,aD,aC)
a=m.M
u=base.F64_neg(dm)
goto i
ai:dl=Fn37865(m,aD,aC,1)
a=m.M
u=base.F64_neg(dl)
goto i
ah:dk=Fn37863(m,aD,aC)
a=m.M
u=dk
goto i
ak:if uint32(a1)<1044816030{g=float64(1)
goto j
}
dn=Fn37863(m,f,float64(0))
a=m.M
g=dn
goto j
an:dr=Fn37865(m,aF,aE,1)
a=m.M
g=dr
goto j
am:dq=Fn37863(m,aF,aE)
a=m.M
g=base.F64_neg(dq)
goto j
al:dp=Fn37865(m,aF,aE,1)
a=m.M
g=base.F64_neg(dp)
goto j
ao:h=base.F64_add(q,g)
goto a
ap:ds=Fn37860(m,q)
a=m.M
h=ds
goto a
t:h=be
goto a
at:dv= *_f64(a,uint32(am<<3)+uint32(_consts[216]))
be=dv
goto t
as:if base.B2i32(W!=2146435072)&base.B2i32(uint32(W)<=uint32(an+67108864))==0{goto bm
}
if bn!=0{goto bn
}
bo:du=Fn37860(m,base.F64_abs(base.F64_div(q,g)))
a=m.M
ai=du
bp:switch am-1{case 0:goto bq
case 1:goto br
case 2:goto bs
default:be=ai
goto t
}
bt:h=float64(-3.141592653589793)
goto a
bu:h=float64(3.141592653589793)
goto a
aq:switch am-2{case 0:goto bu
case 1:goto bt
default:be=q
goto t
}
ar:h=base.F64_copysign(float64(1.5707963267948966),q)
goto a
bm:h=base.F64_copysign(float64(1.5707963267948966),q)
goto a
bn:if uint32(W+67108864)<uint32(an){ai=float64(0)
goto bp
}
goto bo
bs:h=base.F64_add(base.F64_add(ai,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto a
br:h=base.F64_sub(float64(3.141592653589793),base.F64_add(ai,float64(-1.2246467991473532e-16)))
goto a
bq:h=base.F64_neg(ai)
goto a
au:if base.I32_wrap_i64(bj)|(X-1072693248)!=0{b=base.F64_div(float64(0),base.F64_sub(l,l))
goto q
}
b=base.F64_add(base.F64_mul(l,float64(1.5707963267948966)),float64(7.52316384526264e-37))
goto q
av:if uint32(X+-1048576)<1044381696{bW=l
goto aA
}
n=base.F64_mul(l,l)
b=base.F64_add(base.F64_mul(l,base.F64_div(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,base.F64_add(base.F64_mul(n,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1)))),l)
goto q
aw:bS=base.F64_add(base.F64_mul(K,bR),K)
bf=base.F64_sub(float64(1.5707963267948966),base.F64_add(base.F64_add(bS,bS),float64(-6.123233995736766e-17)))
goto ax
ay:bV=base.F64_neg(bf)
goto az
aB:dx= *_f64(a,uint32(l0)+8)
bY=dx
goto aC
aD:if uint32(a3)<1045430272{v=i
goto k
}
dz=Fn37865(m,i,float64(0),0)
a=m.M
v=dz
goto k
aE:v=base.F64_sub(i,i)
goto k
aH:dD=Fn37863(m,aH,aG)
a=m.M
v=base.F64_neg(dD)
goto k
aG:dC=Fn37865(m,aH,aG,1)
a=m.M
v=base.F64_neg(dC)
goto k
aF:dB=Fn37863(m,aH,aG)
a=m.M
v=dB
goto k
aI:if uint32(a4)<1044381696{aI=b
goto r
}
dE=Fn37894(m,b,float64(0),0)
a=m.M
aI=dE
goto r
aJ:aI=base.F64_sub(b,b)
goto r
aK:if uint32(a5)<1044816030{w=float64(1)
goto l
}
dI=Fn37863(m,i,float64(0))
a=m.M
w=dI
goto l
aN:dM=Fn37865(m,aK,aJ,1)
a=m.M
w=dM
goto l
aM:dL=Fn37863(m,aK,aJ)
a=m.M
w=base.F64_neg(dL)
goto l
aL:dK=Fn37865(m,aK,aJ,1)
a=m.M
w=base.F64_neg(dK)
goto l
aO:if uint32(a6)<1045430272{x=c
goto m
}
dN=Fn37865(m,c,float64(0),0)
a=m.M
x=dN
goto m
aP:x=base.F64_sub(c,c)
goto m
aS:dR=Fn37863(m,aM,aL)
a=m.M
x=base.F64_neg(dR)
goto m
aR:dQ=Fn37865(m,aM,aL,1)
a=m.M
x=base.F64_neg(dQ)
goto m
aQ:dP=Fn37863(m,aM,aL)
a=m.M
x=dP
goto m
aT:if uint32(a7)<1044816030{j=float64(1)
goto n
}
dS=Fn37863(m,c,float64(0))
a=m.M
j=dS
goto n
aW:dW=Fn37865(m,aO,aN,1)
a=m.M
j=dW
goto n
aV:dV=Fn37863(m,aO,aN)
a=m.M
j=base.F64_neg(dV)
goto n
aU:dU=Fn37865(m,aO,aN,1)
a=m.M
j=base.F64_neg(dU)
goto n
aX:k=base.F64_add(r,j)
goto b
aY:dX=Fn37860(m,r)
a=m.M
k=dX
goto b
u:k=bg
goto b
a2:d0= *_f64(a,uint32(ao<<3)+uint32(_consts[216]))
bg=d0
goto u
a1:if base.B2i32(ad!=2146435072)&base.B2i32(uint32(ad)<=uint32(ap+67108864))==0{goto bv
}
if bp!=0{goto bw
}
bx:dZ=Fn37860(m,base.F64_abs(base.F64_div(r,j)))
a=m.M
ak=dZ
by:switch ao-1{case 0:goto bz
case 1:goto bA
case 2:goto bB
default:bg=ak
goto u
}
bC:k=float64(-3.141592653589793)
goto b
bD:k=float64(3.141592653589793)
goto b
aZ:switch ao-2{case 0:goto bD
case 1:goto bC
default:bg=r
goto u
}
a0:k=base.F64_copysign(float64(1.5707963267948966),r)
goto b
bv:k=base.F64_copysign(float64(1.5707963267948966),r)
goto b
bw:if uint32(ad+67108864)<uint32(ap){ak=float64(0)
goto by
}
goto bx
bB:k=base.F64_add(base.F64_add(ak,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto b
bA:k=base.F64_sub(float64(3.141592653589793),base.F64_add(ak,float64(-1.2246467991473532e-16)))
goto b
bz:k=base.F64_neg(ak)
goto b
a3:if uint32(a9)<1045430272{D=b
goto o
}
d1=Fn37865(m,b,float64(0),0)
a=m.M
D=d1
goto o
a4:D=base.F64_sub(b,b)
goto o
a7:d5=Fn37863(m,aQ,aP)
a=m.M
D=base.F64_neg(d5)
goto o
a6:d4=Fn37865(m,aQ,aP,1)
a=m.M
D=base.F64_neg(d4)
goto o
a5:d3=Fn37863(m,aQ,aP)
a=m.M
D=d3
goto o
a8:if uint32(ba)<1044816030{E=float64(1)
goto p
}
d6=Fn37863(m,b,float64(0))
a=m.M
E=d6
goto p
bb:ea=Fn37865(m,aS,aR,1)
a=m.M
E=ea
goto p
ba:d9=Fn37863(m,aS,aR)
a=m.M
E=base.F64_neg(d9)
goto p
a9:d8=Fn37865(m,aS,aR,1)
a=m.M
E=base.F64_neg(d8)
goto p
bc:if base.I32_wrap_i64(bl)|(ag-1072693248)!=0{aT=base.F64_div(float64(0),base.F64_sub(o,o))
goto s
}
aT=base.F64_add(base.F64_mul(o,float64(1.5707963267948966)),float64(7.52316384526264e-37))
goto s
bd:if uint32(ag+-1048576)<1044381696{b5=o
goto bi
}
p=base.F64_mul(o,o)
aT=base.F64_add(base.F64_mul(o,base.F64_div(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1)))),o)
goto s
be:b1=base.F64_add(base.F64_mul(N,b0),N)
bh=base.F64_sub(float64(1.5707963267948966),base.F64_add(base.F64_add(b1,b1),float64(-6.123233995736766e-17)))
goto bf
bg:b4=base.F64_neg(bh)
goto bh
}
func Fn33091(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var R,S,T,b,U,V,w,W,X,Y,Z,e,aa,o,c,p int32
var j,ab,x,ac,ad,ae,k,y,af,ag,z,A,B,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,C,ar,as,at,au,av,D,aw,ax int32
var E,F,ay,az,g,q,d,r,G,f,H,l,h,aA,aB,aC int32
var aD,aE,aF,I,aG,J,K,aH,aI,aJ,aK,aL,aM,aN,L,N int32
var s,O,aO,aP,P,aQ,t,u,aR,aS,aT,n,aU,aV,aW,aX int32
var v int32
var aY,Q,aZ,a0 float64
var i int64
_,_,_,_,_,_,_,_,_,_,_,_=aa,al,an,ap,as,au,aC,aE,aH,aM,aU,aW
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
b=T-528
m.G0=b
U= *_i32(a,uint32(l5))
if 0<U{v=l3
goto c
}
V= *_i32(a,uint32(l0)+192)
if V==0{goto j
}
aY= *_f64(a,uint32(l0)+216)
e=b+160
*_i32(a,uint32(e))=25842336
aa=Fn32068(m,b+164)
a=m.M
o=0
*_i32(a,uint32(e)+280)=o
*_u8(a,uint32(e)+148)=uint8(o)
*_i32(a,uint32(e)+144)=8
*_i32(a,uint32(e)+140)=b+312
*_u8(a,uint32(e)+136)=uint8(o)
*_i32(a,uint32(e))=25858020
c=b+448
i=0
*_i64(a,uint32(c)+8)=i
p=0
*_u8(a,uint32(c)+4)=uint8(p)
*_u16(a,uint32(c)+16)=uint16(p)
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+40)=i
*_i64(a,uint32(c)+48)=i
*_u16(a,uint32(c)+56)=uint16(p)
*_i32(a,uint32(c))=25855028
j=b+512
ab=17
*_u8(a,uint32(j)+10)=uint8(ab)
x=0
*_u16(a,uint32(j)+8)=uint16(x)
*_i32(a,uint32(j)+4)=x
*_i32(a,uint32(j))=25849780
*_i32(a,uint32(e)+364)=9844351
Q=base.F64_sub(l2,aY)
aZ= *_f64(a,uint32(l0)+216)
if base.F64_eq(aZ,float64(0))!=0{goto k
}
Fn32429(m,c,Q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l:ae=2
*_u16(a,uint32(b)+100)=uint16(ae)
*_i32(a,uint32(b)+96)=26254004
k= *_i32(a,uint32(l0)+212)
if k==0{goto d
}
y=Fn15043(m,k,25862280,25838992,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if y==0{goto d
}
ag= *_i32(a,uint32(l5))
if ag<=0{goto m
}
B=0
n:ah= *_i32(a,uint32(l5))
if 0<ah{n=l3
goto b
}
Fn32450(m,B,e,l5)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l5))
if 0<aj{n=l3
goto b
}
Fn32082(m,b,b+164)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35529(m,b+96,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn35521(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e:D=Fn33092(m,l0+112,0,l0+224,c,l2,l5)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l5))
if 0<ax{n=l3
goto b
}
E= *_i32(a,uint32(l0)+188)
F=E+D<<4
ay= *_i32(a,uint32(F)+4)
az=int32(*_u16(a,uint32(F)+8))
g=l0+120
q=D
d=ay+az
r=E
f:G=1
f=q+G
H=f<<4
l=r+H
h= *_i32(a,uint32(l)+4)
aA= *_i32(a,uint32(l))
switch aA-G{case 0:goto o
case 1:goto p
default:t=f
u=d
case 3:goto q
case 4:goto r
}
g:aR= *_i32(a,uint32(l0)+188)
q=t
d=u
r=aR
goto f
i:base.Wasm_trap_unreachable()
for{}
c:m.G0=b+528
return v
j:w= *_i32(a,uint32(l0)+212)
W= *_i32(a,uint32(w))
X= *_i32(a,uint32(W)+20)
Y=m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,w,l1,l3,l4,l5)
a=m.M
Z=m.ExcPending
if Z==0{v=Y
goto c
}
a:return 0
k:Fn32057(m,l1,c,l5)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto l
b:aU=Fn35521(m,b+96)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn32623(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
v=n
goto c
d:a0= *_f64(a,uint32(l0)+216)
if base.F64_eq(a0,float64(0))!=0{goto s
}
C=Fn32038(m,b,Q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn32064(m,k,C,b+96,l5)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn32044(m,C)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
m:z= *_i32(a,uint32(y)+112)
if z==0{goto t
}
A=z+752
u:B=A
goto n
t: *_i32(a,uint32(l5))=7
A=0
goto u
s:ap=Fn32064(m,k,l1,b+96,l5)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
o:aS=Fn35560(m,l3,g,d,h-d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
n=aS
goto b
r:aM=Fn35560(m,l3,g,d,h-d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
L= *_i32(a,uint32(l0)+188)
N= *_i32(a,uint32(L+H)+12)
if f<N{goto v
}
s=f
w:O=L+s<<4
aO= *_i32(a,uint32(O)+4)
aP=int32(*_u16(a,uint32(O)+8))
P=aO+aP
Fn34489(m,g,h,P,l3)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
t=s
u=P
goto g
h:aJ= *_i32(a,uint32(l)+4)
aK=int32(*_u16(a,uint32(l)+8))
aL= *_i32(a,uint32(l0)+188)
q=f
d=aJ+aK
r=aL
goto f
q:aE=Fn35560(m,l3,g,d,h-d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
I=0
aG= *_i32(a,uint32(b)+104)
J=int32(*_i16(a,uint32(b)+100))
if J<I{goto x
}
K=J>>5
y:aH=Fn35560(m,l3,b+96,I,K)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto h
p:aB= *_i32(a,uint32(l0)+116)
if aB!=1{t=f
u=d
goto g
}
aC=Fn35560(m,l3,g,d,h-d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto h
x:K=aG
goto y
v:s=N
goto w
}
func Fn33744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var at,au,av,c,aw,ax,ay,az,i,P,aA,Q,j,R,w,aB int32
var aC,p,aD,S,x,aE,aF,k,q,T,y,U,aG,V,aH,aI int32
var W,X,e,aJ,aK,aL,aM,d,Y,aN,r,aO,aP,Z,aQ,aa int32
var aR,aS,ab,z,aT,aU,aV,aW,aX,aY,aZ,f,a0,ac,a1,a2 int32
var b,a3,ad,A,ae,B,C,D,af,a4,ag,a5,a6,a7,a8,E int32
var F,ah,ai,aj,a9,ba,bb,bc,bd,be,g,bf,ak,bg,bh,h int32
var al,G,s,bi,am,bj,bk,bl,bm,bn,bo,bp,t,bq,br,bs int32
var bt,bu,bv,bw,bx,l,H,by,an,n,ao,I,bz,bA,u,bB int32
var J,bC,bD,o,v,ap,K,aq,bE,ar,bF,bG,as,L int32
var N,O int64
_,_,_,_=a1,bg,bt,bv
at=m.G0
au=m.G4
if at-au<65536{goto h
}
av=m.G0
c=av-32
m.G0=c
*_i32(a,uint32(c)+28)=l1
aw= *_i32(a,uint32(l2))
ax= *_i32(a,uint32(aw)+44)
m.T0[ax].(func(*base.Module,int32,int32,int32))(m,c+4,l2,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l4))
if 0<az{goto c
}
i=c+4
P=0
aA= *_i32(a,uint32(i)+16)
if aA<=P{X=P
goto i
}
Q= *_i32(a,uint32(i))
if Q!=0{goto j
}
p= *_i32(a,uint32(l2)+4)
aD= *_i32(a,uint32(i)+4)
S=0
x= *_i32(a,uint32(aD+S))
if S<=x{goto k
}
aF= *_i32(a,uint32(p)+12)
k=p
q=aF+x&2147483647
d: *_i32(a,uint32(c+28))=q
T= *_i32(a,uint32(i)+8)
if T!=0{goto l
}
aH= *_i32(a,uint32(i)+12)
aI= *_i32(a,uint32(aH+0))
W=aI
m: *_i32(a,uint32(l2)+12)=W
X=1
i:if X==0{goto c
}
e=1
n:aJ= *_i32(a,uint32(l2))
aK= *_i32(a,uint32(aJ)+12)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==2{goto o
}
p:bx= *_i32(a,uint32(l4))
if 0<bx{goto c
}
l=c+4
H=0
if e<H{L=H
goto f
}
by= *_i32(a,uint32(l)+16)
if by<=e{L=H
goto f
}
an= *_i32(a,uint32(l))
if an!=0{goto q
}
u= *_i32(a,uint32(l2)+4)
bB= *_i32(a,uint32(l)+4)
J= *_i32(a,uint32(bB+e<<2))
if 0<=J{goto r
}
bD= *_i32(a,uint32(u)+12)
o=u
v=bD+J&2147483647
e: *_i32(a,uint32(c+28))=v
ap= *_i32(a,uint32(l)+8)
if ap!=0{goto s
}
bF= *_i32(a,uint32(l)+12)
bG= *_i32(a,uint32(bF+e<<2))
as=bG
t: *_i32(a,uint32(l2)+12)=as
L=1
f:if L!=0{e=e+1
goto n
}
c:m.G0=c+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
j:j= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(j)+20)
w=int32(*_u16(a,uint32(Q+0)))
if!(w<R){aC= *_i32(a,uint32(j)+12)
k=j
q=aC+w-R
goto d
}
aB= *_i32(a,uint32(j)+4)
k=j
q=aB+w
goto d
k:aE= *_i32(a,uint32(p)+4)
k=p
q=aE+x
goto d
l:y=int32(*_u16(a,uint32(T+0)))
U= *_i32(a,uint32(k)+32)
if U<=y{goto u
}
V=y
v:W=V|1610612736
goto m
u:aG= *_i32(a,uint32(k)+28)
V=aG+(y-U)
goto v
o:d= *_i32(a,uint32(c)+28)
Y=0
aN=m.G0
r=aN+ -64
m.G0=r
aO= *_i32(a,uint32(l4))
if Y<aO{goto b
}
aP= *_i32(a,uint32(l0)+8)
Z=Fn35250(m,aP,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if Z==0{goto w
}
t=Z
x:if t==25887388{goto b
}
bq= *_i32(a,uint32(t))
br= *_i32(a,uint32(bq)+12)
m.T0[br].(func(*base.Module,int32,int32,int32,int32,int32))(m,t,d,l2,l3,l4)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b:m.G0=r- -64
goto p
y: *_i32(a,uint32(l4))=7
bv=Fn35521(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
z: *_i32(a,uint32(l4))=7
bt=Fn35521(m,z)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
w:aa=Fn37997(m,d)
a=m.M
if uint32(aa)<5{goto g
}
aR= *_i32(a,uint32(d))
aS=int32(*_u8(a,uint32(d+4)))
if aR^1635018093|(aS^58)!=0{goto g
}
ab=5
z=Fn35512(m,r,d+ab,aa-ab)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(aU)+48)
aW=Fn35554(m,z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn35250(m,aV,aW)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto A
}
ac=25887388
B:a1=Fn35521(m,z)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
h=ac
C:al=Fn37997(m,d)
a=m.M
G=al+1
s=Fn34278(m,G)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if s==0{goto D
}
if G!=0{goto E
}
F:am=0
*_u8(a,uint32(s+al))=uint8(am)
bj= *_i32(a,uint32(l4))
if bj<=am{goto G
}
H:if h==25887388{goto b
}
bk= *_i32(a,uint32(h))
bl= *_i32(a,uint32(bk)+4)
m.T0[bl].(func(*base.Module,int32))(m,h)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
g:b=Fn35512(m,r,d,-1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ad= *_i32(a,uint32(b)+8)
A=int32(*_i16(a,uint32(b)+4))
if A<0{goto I
}
ae=A>>5
J:if 0<ae{goto K
}
L:a9= *_i32(a,uint32(l0)+4)
ba= *_i32(a,uint32(a9)+44)
bb=Fn35554(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn35250(m,ba,bb)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto M
}
ak=25887388
N:bg=Fn35521(m,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
h=ak
goto C
A:f=Fn34278(m,32)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if f==0{goto z
}
N=0
*_i64(a,uint32(f)+4)=N
*_i32(a,uint32(f))=25887008
*_i64(a,uint32(f)+12)=N
*_i64(a,uint32(f)+20)=N
*_i32(a,uint32(f)+28)=0
ac=f
goto B
I:ae=ad
goto J
K:B=0
C=A
D=Y
af=ad
O:a4= *_i32(a,uint32(b)+16)
if C&2!=0{goto P
}
ag=a4
Q:a5=int32(*_u16(a,uint32(ag+B)))
if a5==58{goto R
}
E=C
F=af
S:ah=D+1
ai=base.I32_extend16_s(E)
if ai<0{goto T
}
aj=ai>>5
U:if ah<aj{B=B+2
C=E
D=ah
af=F
goto O
}
goto L
P:ag=b+6
goto Q
R:Fn35556(m,b,D,47)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+8)
a8=int32(*_u16(a,uint32(b)+4))
E=a8
F=a7
goto S
T:aj=F
goto U
M:g=Fn34278(m,32)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if g==0{goto y
}
O=0
*_i64(a,uint32(g)+4)=O
*_i32(a,uint32(g))=25887008
*_i64(a,uint32(g)+12)=O
*_i64(a,uint32(g)+20)=O
*_i32(a,uint32(g)+28)=0
ak=g
goto N
G:bn= *_i32(a,uint32(l0)+8)
Fn35252(m,bn,s,h,l4)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l4))
if 0<bp{goto b
}
t=h
goto x
D: *_i32(a,uint32(l4))=7
goto H
E:base.MemoryCopy(m,s,d,G)
goto F
q:n= *_i32(a,uint32(l2)+4)
ao= *_i32(a,uint32(n)+20)
I=int32(*_u16(a,uint32(an+e<<1)))
if!(I<ao){bA= *_i32(a,uint32(n)+12)
o=n
v=bA+I-ao
goto e
}
bz= *_i32(a,uint32(n)+4)
o=n
v=bz+I
goto e
r:bC= *_i32(a,uint32(u)+4)
o=u
v=bC+J
goto e
s:K=int32(*_u16(a,uint32(ap+e<<1)))
aq= *_i32(a,uint32(o)+32)
if aq<=K{goto V
}
ar=K
W:as=ar|1610612736
goto t
V:bE= *_i32(a,uint32(o)+28)
ar=bE+(K-aq)
goto W
}
func Fn35356(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,I,J,K,g,f,s,t,j,k,L,u,N,v,O,w int32
var P,x,h,l,i,n,Q,b,c,y,z,A,B,o,R,C int32
var D,p,q,S,E,T,F,U,V,G,d,H,W,e,X,Y int32
r=l0+l1+52
I=int32(*_u8(a,uint32(r)))
if I==1{goto e
}
g= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+20)
if l1<=4095{goto f
}
C=f+16
if g<C{goto g
}
h: *_i32(a,uint32(l0)+20)=C
if f<0{goto b
}
V= *_i32(a,uint32(l0)+12)
G=2
d=V+f<<(uint(G)%32)
H=l1<<(uint(G)%32)
W= *_i32(a,uint32(l0))
e= *_i32(a,uint32(H+W))
*_i32(a,uint32(d)+60)=e
*_i32(a,uint32(d)+56)=e
*_i32(a,uint32(d)+52)=e
*_i32(a,uint32(d)+48)=e
*_i32(a,uint32(d)+44)=e
*_i32(a,uint32(d)+40)=e
*_i32(a,uint32(d)+36)=e
*_i32(a,uint32(d)+32)=e
*_i32(a,uint32(d)+28)=e
*_i32(a,uint32(d)+24)=e
*_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+16)=e
*_i32(a,uint32(d)+12)=e
*_i32(a,uint32(d)+8)=e
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=e
X=1
*_u8(a,uint32(r))=uint8(X)
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y+H))=f
b:return f
e:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J+l1<<2))
return K
f:s=f- -64
if g<s{goto i
}
j: *_i32(a,uint32(l0)+20)=s
if f<0{goto b
}
w=2
P= *_i32(a,uint32(l0))
x=P
h=l1&-4+52
l=f
i=l1<<(uint(w)%32)& -16
n=f<<(uint(w)%32)
k:Q= *_i32(a,uint32(l0)+12)
b=Q+n
c= *_i32(a,uint32(x+i))
*_i32(a,uint32(b))=c
*_i32(a,uint32(b+60))=c
*_i32(a,uint32(b+56))=c
y=52
*_i32(a,uint32(b+y))=c
*_i32(a,uint32(b+48))=c
*_i32(a,uint32(b+44))=c
*_i32(a,uint32(b+40))=c
*_i32(a,uint32(b+36))=c
*_i32(a,uint32(b+32))=c
*_i32(a,uint32(b+28))=c
*_i32(a,uint32(b+24))=c
*_i32(a,uint32(b+20))=c
z=16
*_i32(a,uint32(b+z))=c
*_i32(a,uint32(b+12))=c
*_i32(a,uint32(b+8))=c
A=4
*_i32(a,uint32(b+A))=c
B=1
*_u8(a,uint32(l0+h))=uint8(B)
o= *_i32(a,uint32(l0))
*_i32(a,uint32(o+i))=l
if h-y<l1|3{x=o
h=h+B
l=l+z
i=i+A
n=n- -64
goto k
}
R= *_i32(a,uint32(o+l1<<2))
return R
i:t=131072
if g<t{j=t
goto c
}
if uint32(g)<=1114111{j=1114112
goto c
}
return-1
c:k=Fn34278(m,j<<2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if k==0{goto l
}
u= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l0)+20)
v=N<<2
if v!=0{goto m
}
n:Fn34280(m,u)
a=m.M
O=m.ExcPending
if O==0{*_i32(a,uint32(l0)+16)=j
*_i32(a,uint32(l0)+12)=k
goto j
}
a:return 0
l:return-1
m:base.MemoryCopy(m,k,u,v)
goto n
g:D=131072
if g<D{p=D
goto d
}
if uint32(g)<=1114111{p=1114112
goto d
}
return-1
d:q=Fn34278(m,p<<2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if q==0{goto o
}
E= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+20)
F=T<<2
if F!=0{goto p
}
q:Fn34280(m,E)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+16)=p
*_i32(a,uint32(l0)+12)=q
goto h
o:return-1
p:base.MemoryCopy(m,q,E,F)
goto q
}
func Fn36353(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,j,t,u,k,v,w,d,l,x,y,z,n,A,B,C int32
var D,o,E,e,p,h,F,G,f,q,r,H,I,i,s,c int32
var g int64
b=int32(*_u8(a,uint32(l1)))
if uint32((b-65)&255)<=25{goto k
}
if uint32((b-97)&255)<=25{goto l
}
d=0
if l0&1!=0{c=d
goto a
}
l=b&240
switch l-208{case 0:goto m
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto e
case 16:goto n
default:}
if l!=192{goto e
}
*_i64(a,uint32(l3))=4294967297
x=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=x+32
b:c=1
a:return c
f: *_i32(a,uint32(l3)+8)=223
*_i64(a,uint32(l3))=4294967298
B=int32(*_u8(a,uint32(l1)))
if B!=83{goto g
}
C=int32(*_u8(a,uint32(l1)+1))
if C!=83{goto g
}
e=1
h:p=l3+e*20
*_i64(a,uint32(p)+8)=493921239123
*_i64(a,uint32(p))=8589934594
h=e+1
F=int32(*_u8(a,uint32(l1)))
if F!=115{f=h
goto i
}
G=int32(*_u8(a,uint32(l1)+1))
if G==83{i=h
goto j
}
f=h
i:q=l3+f*20
*_i64(a,uint32(q)+8)=356482285683
*_i64(a,uint32(q))=8589934594
r=f+1
H=int32(*_u8(a,uint32(l1)))
if H!=115{i=r
goto j
}
I=int32(*_u8(a,uint32(l1)+1))
if I==115{c=4
goto a
}
i=r
j:s=l3+i*20
*_i64(a,uint32(s)+8)=493921239155
*_i64(a,uint32(s))=8589934594
return 4
k:if b&255!=83{goto c
}
j=l1+1
if uint32(l2)<=uint32(j){goto c
}
t=int32(*_u8(a,uint32(j)))
if t|32!=115{goto c
}
if l0&1==0{goto f
}
c: *_i64(a,uint32(l3))=4294967297
u=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=u+32
goto b
l:if b&255!=115{goto d
}
k=l1+1
if uint32(l2)<=uint32(k){goto d
}
v=int32(*_u8(a,uint32(k)))
if v|32!=115{goto d
}
if l0&1==0{goto f
}
d: *_i64(a,uint32(l3))=4294967297
w=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=w-32
goto b
e:n=b&255
if uint32(n)<240{c=d
goto a
}
switch n-247{case 0,8:c=d
goto a
default:}
*_i64(a,uint32(l3))=4294967297
A=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=A-32
goto b
n: *_i64(a,uint32(l3))=4294967297
z=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=z-32
goto b
m:switch b&255-215{case 0:c=d
goto a
default:case 8:goto o
}
*_i64(a,uint32(l3))=4294967297
y=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l3)+8)=y+32
goto b
o: *_i64(a,uint32(l3)+68)=493921239123
g=8589934593
*_i64(a,uint32(l3)+60)=g
*_i64(a,uint32(l3)+48)=356482285683
*_i64(a,uint32(l3)+40)=g
*_i64(a,uint32(l3)+28)=356482285651
*_i64(a,uint32(l3)+20)=g
*_i64(a,uint32(l3)+8)=493921239155
*_i64(a,uint32(l3))=g
return 4
g: *_i64(a,uint32(l3)+28)=356482285651
*_i64(a,uint32(l3)+20)=8589934594
D=int32(*_u8(a,uint32(l1)))
if D!=83{goto p
}
o=2
E=int32(*_u8(a,uint32(l1)+1))
if E==115{f=o
goto i
}
e=o
goto h
p:e=2
goto h
}
func Fn36710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,D,aj,ak,al,am,E,F,p,w,q,an,s,ao,e,ap int32
var aq,d,ar,c,as,G,H,t,at,au,av,I,J,K,aw,ax int32
var L,u,ay,az,aA,N,O,P,aB,aC,Q,aD,aE,aF,x,b int32
var aG,aH,i,R,v,aI,aJ,aK,aL,S,aM,aN,j,aO,aP,aQ int32
var aR,aS,y,aT,aU,T,U,aV,aW,V,f,g,aX,aY,r,W int32
var X,aZ,a0,a1,a2,Y,Z,aa,ab,ac,k,l,z,a3,a4,a5 int32
var ad,ae,a6,a7,n,h,o,a8,A,af,ag,a9,B,C,ah int32
ai=int32(*_u8(a,uint32(l0)+638))
if ai==1{goto n
}
am= *_i32(a,uint32(l0)+332)
if am== -1{goto o
}
E= *_i32(a,uint32(l0)+812)
F= *_i32(a,uint32(l0)+820)
if l1<=0{n=0
h=F
o=E
goto d
}
p=l1
w=F
q=E
g:an=int32(*_u8(a,uint32(l0)+867))
if an==1{goto p
}
aX=Fn36731(m,l0,q,p)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
r=aX
q:if r<0{goto r
}
Y=w-r
Z=r+q
aa=0
ab=p-r
if ab<=aa{n=aa
h=Y
o=Z
goto d
}
ac=ab
k=Y
l=Z
s:z= -1
a3=Fn36711(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<0{n=z
h=k
o=l
goto d
}
a5=int32(*_u8(a,uint32(l0)+275))
if a5!=0{goto t
}
ad=1
ae=Fn36712(m,l0,ad,ad,-1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ae<0{n=z
h=k
o=l
goto d
}
if ae!=0{p=ac
w=k
q=l
goto g
}
Fn36713(m,l0,9051967,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
n=z
h=k
o=l
d:if h<=0{goto h
}
if h==0{goto h
}
a8= *_i32(a,uint32(l0)+812)
base.MemoryCopy(m,a8,o,h)
h: *_i32(a,uint32(l0)+820)=h
A=n
i:return A
o:af=1
*_u8(a,uint32(l0)+638)=uint8(af)
ag=9746094
a9=Fn37997(m,ag)
a=m.M
B=a9+af
C=Fn38022(m,B)
a=m.M
if C==0{goto j
}
if B==0{goto j
}
base.MemoryCopy(m,C,ag,B)
j:ah=0
*_i32(a,uint32(l0)+820)=ah
*_i32(a,uint32(l0)+640)=C
return ah
n: *_i32(a,uint32(l0)+820)=0
D= -1
aj= *_i32(a,uint32(l0)+332)
if aj!=D{goto u
}
v:return 0
u:ak=Fn36711(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<0{A=D
goto i
}
goto v
a:return 0
p:s=0
ao=m.G0
e=ao-304
m.G0=e
*(*int32)(unsafe.Add(a,_consts[97]))=s
Fn17914(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+872)
d=Fn16460(m,aq,q,p)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c= *_i32(a,uint32(l0)+872)
if c!=0{goto w
}
b=base.B2i32(d<=0)
b:if d<0{goto k
}
if b!=0{goto k
}
f=d
g=s
c: *(*int32)(unsafe.Add(a,_consts[97]))=g
m.G0=e+304
r=f
goto q
w:if 0<d{x=0
goto e
}
as= *_i32(a,uint32(c))
if as!=0{goto x
}
G= *_i32(a,uint32(c)+124)
switch G-1{case 0:x=G
goto e
case 1:goto f
default:}
H= *_i32(a,uint32(c)+52)
if H==3{goto y
}
L=H
z:if L==2{goto A
}
B:aC= *_i32(a,uint32(c)+52)
Q=aC-4
if uint32(Q)<5{goto C
}
l:aD=int32(*_u8(a,uint32(c)+72))
if aD&2==0{goto f
}
aE= *_i32(a,uint32(c)+304)
if aE!=0{goto f
}
b=6
goto b
e:b=x
goto b
x:b=1
goto b
C:aF=int32(*_u8(a,uint32(Q)+uint32(_consts[217])))
x=aF
goto e
f:b=5
goto b
y:t= *_i32(a,uint32(c)+40)
at=Fn17203(m,t,1)
a=m.M
if at!=0{goto D
}
au=Fn17203(m,t,2)
a=m.M
if au!=0{goto E
}
av=Fn17203(m,t,4)
a=m.M
if av!=0{goto F
}
aw= *_i32(a,uint32(c))
if aw!=0{goto l
}
ax= *_i32(a,uint32(c)+52)
L=ax
goto z
D:b=2
goto b
E:b=3
goto b
F:I= *_i32(a,uint32(t)+32)
if I==3{goto G
}
J=5
H:if I==2{goto I
}
K=J
J:b=K
goto b
G:J=8
goto H
I:K=7
goto J
A:u= *_i32(a,uint32(c)+44)
ay=Fn17203(m,u,2)
a=m.M
if ay!=0{goto K
}
az=Fn17203(m,u,1)
a=m.M
if az!=0{goto L
}
aA=Fn17203(m,u,4)
a=m.M
if aA!=0{goto M
}
aB= *_i32(a,uint32(c))
if aB!=0{goto l
}
goto B
K:b=3
goto b
L:b=2
goto b
M:N= *_i32(a,uint32(u)+32)
if N==3{goto N
}
O=5
O:if N==2{goto P
}
P=O
Q:b=P
goto b
N:O=8
goto O
P:P=7
goto Q
k:aG=Fn17917(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
switch b{case 0:goto R
case 1:goto S
case 2,3:f=0
g=s
goto c
default:case 5:goto T
case 6:goto U
}
*_i32(a,uint32(e))=b
Fn36713(m,l0,9105674,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
V:V= -1
W:f=V
g=15
goto c
U:Fn36713(m,l0,8409767,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto V
S:y=Fn36752(m,aG)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(e)+32)=y
Fn36713(m,l0,8623662,e+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
T= -1
U=15
if y==27959216{f=T
g=U
goto c
}
Fn38023(m,y)
a=m.M
f=T
g=U
goto c
T:if 0<=d{goto m
}
j= *(*int32)(unsafe.Add(a,_consts[97]))
if j==0{goto m
}
if base.B2i32(j!=64)&base.B2i32(j!=15)==0{goto X
}
aP=Fn36871(m,j,e+48,256)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(e)+16)=aP
Fn36713(m,l0,8623676,e+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=d
g=j
goto c
R:if 0<=d{goto Y
}
i=l0+884
R=9745308
v=Fn37997(m,R)
a=m.M
aI=Fn36743(m,i,v)
a=m.M
if aI!=0{goto Z
}
aa:f=d
g=15
goto c
Y:f=d
g=s
goto c
Z:if v!=0{goto ab
}
ac:aL= *_i32(a,uint32(i)+4)
S=aL+v
*_i32(a,uint32(i)+4)=S
aM= *_i32(a,uint32(i))
aN=0
*_u8(a,uint32(aM+S))=uint8(aN)
goto aa
ab:aJ= *_i32(a,uint32(i))
aK= *_i32(a,uint32(i)+4)
base.MemoryCopy(m,aJ+aK,R,v)
goto ac
m:Fn36713(m,l0,9037625,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
V= -1
goto W
X:Fn36713(m,l0,9444252,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f=d
g=j
goto c
r:W= *(*int32)(unsafe.Add(a,_consts[97]))
if W==27{goto g
}
if W==6{ac=p
k=w
l=q
goto s
}
*_i32(a,uint32(l0)+820)=0
X= -1
aZ= *_i32(a,uint32(l0)+332)
if aZ!=X{goto ad
}
ae:a2=int32(*_u8(a,uint32(l0)+638))
return 0-(a2^1)
ad:a0=Fn36711(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0<0{A=X
goto i
}
goto ae
t:n=1
h=k
o=l
goto d
}
func Fn37206(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32){a:=m.M
var u,Q,v,R,w,S,x,T,y,U,z,V,A,W,B,X int32
var C,Y,D,Z,E,aa,F,ab,G,ac,ad,ae,af,ag int32
var H,n,b,c,I,o,d,e,J,p,f,g,K,q,h,i float64
var L,r,j,k,N,s,l,t,O,P float64
if base.F64_lt(l2,float64(1))!=0{goto b
}
if base.F64_gt(l2,float64(5000))!=0{goto b
}
if base.F64_ge(l2,float64(1000))!=0{goto c
}
b=l2
d:if base.F64_ge(b,float64(900))!=0{goto e
}
c=b
f:if base.F64_ge(c,float64(500))!=0{goto g
}
d=c
h:if base.F64_ge(d,float64(400))!=0{goto i
}
e=d
j:if base.F64_ge(e,float64(100))!=0{goto k
}
f=e
l:if base.F64_ge(f,float64(90))!=0{goto m
}
g=f
n:if base.F64_ge(g,float64(50))!=0{goto o
}
h=g
p:if base.F64_ge(h,float64(40))!=0{goto q
}
i=h
r:if base.F64_ge(i,float64(10))!=0{goto s
}
j=i
t:if base.F64_ge(j,float64(9))!=0{goto u
}
k=j
v:if base.F64_ge(k,float64(5))!=0{goto w
}
l=k
x:if base.F64_ge(l,float64(4))!=0{goto y
}
t=l
z:if base.F64_ge(t,float64(1))!=0{goto A
}
B:return
b:ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+28)
af= *_i32(a,uint32(l0)+32)
Fn37205(m,l1,l2,48,1,ad,ae,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
c:if l3!=0{goto C
}
u=8784280
D:H=l2
E:Fn15094(m,l1,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=base.F64_add(H,float64(-1000))
if base.F64_ge(n,float64(1000))!=0{H=n
goto E
}
b=n
goto d
C:u=9255886
goto D
a:return
e:if l3!=0{goto F
}
v=8780495
G:Fn15094(m,l1,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=base.F64_add(b,float64(-900))
goto f
F:v=9255499
goto G
g:if l3!=0{goto H
}
w=9106488
I:I=c
J:Fn15094(m,l1,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=base.F64_add(I,float64(-500))
if base.F64_ge(o,float64(500))!=0{I=o
goto J
}
d=o
goto h
H:w=9320218
goto I
i:if l3!=0{goto K
}
x=9076951
L:Fn15094(m,l1,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=base.F64_add(d,float64(-400))
goto j
K:x=9319215
goto L
k:if l3!=0{goto M
}
y=9136225
N:J=e
O:Fn15094(m,l1,y)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=base.F64_add(J,float64(-100))
if base.F64_ge(p,float64(100))!=0{J=p
goto O
}
f=p
goto l
M:y=9324597
goto N
m:if l3!=0{goto P
}
z=9106495
Q:Fn15094(m,l1,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g=base.F64_add(f,float64(-90))
goto n
P:z=9320524
goto Q
o:if l3!=0{goto R
}
A=8805266
S:K=g
T:Fn15094(m,l1,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=base.F64_add(K,float64(-50))
if base.F64_ge(q,float64(50))!=0{K=q
goto T
}
h=q
goto p
R:A=9266079
goto S
q:if l3!=0{goto U
}
B=8784454
V:Fn15094(m,l1,B)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i=base.F64_add(h,float64(-40))
goto r
U:B=9255934
goto V
s:if l3!=0{goto W
}
C=8433110
X:L=i
Y:Fn15094(m,l1,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=base.F64_add(L,float64(-10))
if base.F64_ge(r,float64(10))!=0{L=r
goto Y
}
j=r
goto t
W:C=9176619
goto X
u:if l3!=0{goto Z
}
D=8427486
aa:Fn15094(m,l1,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k=base.F64_add(j,float64(-9))
goto v
Z:D=9174518
goto aa
w:if l3!=0{goto ab
}
E=8438777
ac:N=k
ad:Fn15094(m,l1,E)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
s=base.F64_add(N,float64(-5))
if base.F64_ge(s,float64(5))!=0{N=s
goto ad
}
l=s
goto x
ab:E=9179280
goto ac
y:if l3!=0{goto ae
}
F=8438336
af:Fn15094(m,l1,F)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t=base.F64_add(l,float64(-4))
goto z
ae:F=9179091
goto af
A:if l3!=0{goto ag
}
G=8821675
ah:O=t
ai:Fn15094(m,l1,G)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
P=base.F64_add(O,float64(-1))
if base.F64_ge(P,float64(1))!=0{O=P
goto ai
}
goto B
ag:G=9272573
goto ah
}
func Fn37663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var Q,R,S,T,v,w,l,x,y,U,V,W,X,Y,z,Z int32
var aa,ab,A,ac,ad,g,n,B,ae,o,C,af,ag,D,d,E int32
var F,G,ah,ai,j,aj,p,q,ak,b,al,am,H,an,ao,ap int32
var aq,h,r,I,ar,s,J,as,at,K,e,L,N,O,au,av int32
var f,aw,t,u,ax,i,ay,az,P,aA,c,k,aB int32
Q=m.G0
R=m.G4
if Q-R<65536{goto l
}
S=m.G0
m.G0=S-32
T= *_i32(a,uint32(l0)+68)
if T!=0{goto m
}
aq= *_i32(a,uint32(l6))
h=aq
h:r= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+16)
if r==I{goto n
}
K=I
e=r
o:L=l7-h
N=K-e
if uint32(L)<uint32(N){goto p
}
O=N
q: *_i32(a,uint32(l0)+12)=O+e
au= *_i32(a,uint32(l0)+24)
av= *_i32(a,uint32(l0)+28)
f=m.T0[av].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,au,l0,l2,l3,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto d
}
t= *_i32(a,uint32(l0)+4)
u=t-e
if e==t{goto i
}
if u==0{goto i
}
ax= *_i32(a,uint32(l0))
base.MemoryCopy(m,l5+h,ax+e,u)
i:i=u+h
*_i32(a,uint32(l6))=i
ay=int32(*_u8(a,uint32(l0)+21))
if ay==1{goto r
}
if f!=0{c=f
goto a
}
if l7==i{c=f
goto a
}
aA= *_i32(a,uint32(l0)+16)
if uint32(aA)<=uint32(t){h=i
goto h
}
e:c=0
a:k=c
f:aB=m.G0
m.G0=aB+32
return k
l:base.Wasm_trap_unreachable()
for{}
m:v= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(v){goto e
}
w=l0+108
l=l0+104
x=l0+100
y=v
s:U=int32(*_u8(a,uint32(l0)+96))
if U!=0{goto b
}
V= *_i32(a,uint32(x))
W= *_i32(a,uint32(l))
if V!=W{goto b
}
*_i64(a,uint32(l0)+100)=0
X= *_i32(a,uint32(l0)+48)
Y= *_i32(a,uint32(l0)+68)
z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,X,l1,l2,l3,l4,w,l,4096,l8)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
switch z{case 0:goto t
case 1:goto u
default:c=z
goto a
}
v:goto e
b:A= *_i32(a,uint32(l0)+104)
ac=int32(*_u8(a,uint32(l0)+97))
if ac==1{goto w
}
g=y
j:n= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l0)+16)
if n==B{goto x
}
D=B
d=n
y:E=l7-g
F=D-d
if uint32(E)<uint32(F){goto z
}
G=F
A: *_i32(a,uint32(l0)+12)=G+d
ah= *_i32(a,uint32(l0)+24)
ai= *_i32(a,uint32(l0)+28)
j=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ah,l0,w,x,A)
a=m.M
aj=m.ExcPending
if aj!=0{goto d
}
p= *_i32(a,uint32(l0)+4)
q=p-d
if d==p{goto k
}
if q==0{goto k
}
ak= *_i32(a,uint32(l0))
base.MemoryCopy(m,l5+g,ak+d,q)
k:b=q+g
*_i32(a,uint32(l6))=b
al=int32(*_u8(a,uint32(l0)+21))
if al==1{goto B
}
if j!=0{goto c
}
if l7==b{goto c
}
an= *_i32(a,uint32(l0)+16)
if uint32(an)<=uint32(p){g=b
goto j
}
C:ao=int32(*_u8(a,uint32(l0)+96))
if ao!=1{goto g
}
if uint32(l7)<=uint32(b){goto g
}
k=9
goto f
u:ab=1
*_u8(a,uint32(l0)+96)=uint8(ab)
goto b
t:aa= *_i32(a,uint32(l))
if aa!=0{goto b
}
goto e
d:return 0
w:if A==0{ad=int32(*_u8(a,uint32(l0)+96))
k=ad
goto f
}
k=9
goto f
g:if uint32(b)<uint32(l7){y=b
goto s
}
goto v
D:ap=1
*_u8(a,uint32(l0)+97)=uint8(ap)
goto g
E:switch j{case 0:goto C
case 1:goto D
default:c=j
goto a
}
x:ae=1
*_u8(a,uint32(l0)+20)=uint8(ae)
o=288
*_i32(a,uint32(l0)+4)=o
C= *_i32(a,uint32(l0))
base.MemoryCopy(m,C,C+n-o,o)
af= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(l0)+16)
D=ag
d=af
goto y
z:G=E
goto A
c:goto E
B: *_i64(a,uint32(l0)+4)=576
am= *_i32(a,uint32(l0))
H=0
*_u8(a,uint32(am)+575)=uint8(H)
*_u16(a,uint32(l0)+20)=uint16(H)
if j!=0{goto c
}
if l7!=b{g=b
goto j
}
goto c
n:ar=1
*_u8(a,uint32(l0)+20)=uint8(ar)
s=288
*_i32(a,uint32(l0)+4)=s
J= *_i32(a,uint32(l0))
base.MemoryCopy(m,J,J+r-s,s)
as= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(l0)+16)
K=at
e=as
goto o
p:O=L
goto q
r: *_i64(a,uint32(l0)+4)=576
az= *_i32(a,uint32(l0))
P=0
*_u8(a,uint32(az)+575)=uint8(P)
*_u16(a,uint32(l0)+20)=uint16(P)
if f!=0{c=f
goto a
}
if l7!=i{h=i
goto h
}
c=f
goto a
}
func Fn37692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var ah,ai,aj,ak,al,j,f,am,k,an,z,l,A,B,C,D int32
var ao,ap,aq,E,h,i,n,ar,o,as,p,at,q,au,av,F int32
var aw,G,H,I,ax,g,r,J,s,K,c,ay,az,L,N,aA int32
var O,t,u,v,P,Q,R,w,S,x,b,d,aB int32
var aC,aD,aE,T,U,V,aF,aG,W,X,Y,aH,Z,aI,aa,aJ int64
var aK,ab,y,ac,ad,e,ae,af,ag int64
ah=m.G0
ai=m.G4
if ah-ai<65536{goto j
}
aj=m.G0
m.G0=aj-32
ak= *_i32(a,uint32(l0))
switch ak{case 0:goto k
case 1:goto l
case 2:goto e
default:b=11
}
a:d=b
b:aB=m.G0
m.G0=aB+32
return d
j:base.Wasm_trap_unreachable()
for{}
m:d=9
goto b
c:b=1
goto a
e:G= *_i32(a,uint32(l0)+56)
H=l0+96
I= *_i32(a,uint32(G)+8)
if uint32(I)<=15{goto n
}
g= -1
o:r= *_i32(a,uint32(l3))
J=l4-r
s= *_i32(a,uint32(H))
K=g-s
if uint32(J)<uint32(K){goto p
}
c=K
q:if c==0{goto f
}
if c==0{goto f
}
base.MemoryCopy(m,s+(G+36),l2+r,c)
f: *_i32(a,uint32(H))=s+c
*_i32(a,uint32(l3))=c+r
ay= *_i32(a,uint32(l0)+96)
if uint32(ay)<uint32(g){goto r
}
az=int32(*_u8(a,uint32(l0)+208))
if az!=0{goto c
}
L= *_i32(a,uint32(l0)+56)
N= *_i32(a,uint32(L)+8)
if uint32(N)<=15{goto s
}
O=0
t:if O==0{goto c
}
t=0
if g==t{x=t
goto g
}
u=L+36
v=l0+104
P=g
u:Q=int32(*_u8(a,uint32(u)))
R=int32(*_u8(a,uint32(v)))
if Q==R{goto v
}
x=Q-R
g:if x==0{goto c
}
d=9
goto b
h:if e&3==0{goto d
}
i=0
n= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(n){b=i
goto a
}
*_i32(a,uint32(l3))=n+1
ae=e+1
*_i64(a,uint32(l0)+64)=ae
ar=int32(*_u8(a,uint32(l2+n)))
if ar!=0{goto m
}
if ae&3==0{goto d
}
o= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(o){b=i
goto a
}
*_i32(a,uint32(l3))=o+1
af=e+2
*_i64(a,uint32(l0)+64)=af
as=int32(*_u8(a,uint32(l2+o)))
if as!=0{goto w
}
if af&3==0{goto d
}
p= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(p){b=i
goto a
}
*_i32(a,uint32(l3))=p+1
ag=e+3
*_i64(a,uint32(l0)+64)=ag
at=int32(*_u8(a,uint32(l2+p)))
if at!=0{goto x
}
if ag&3==0{goto d
}
q= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(q){b=i
goto a
}
*_i32(a,uint32(l3))=q+1
*_i64(a,uint32(l0)+64)=e+4
au=int32(*_u8(a,uint32(l2+q)))
if au!=0{b=9
goto a
}
d:av= *_i32(a,uint32(l0)+56)
F= *_i32(a,uint32(av)+8)
if F==0{goto c
}
aw=int32(*_u8(a,uint32(l0)+208))
if aw==0{goto y
}
z: *_i32(a,uint32(l0))=2
goto e
k:al= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l3))
aD= *_i64(a,uint32(l0)+80)
aE= *_i64(a,uint32(l0)+64)
T=aD-aE
U=base.I64_extend_i32_u(l4-j)
if uint64(T)<uint64(U){goto A
}
V=U
B:f= *_i32(a,uint32(l6))
aF= *_i64(a,uint32(l0)+88)
aG= *_i64(a,uint32(l0)+72)
W=aF-aG
X=base.I64_extend_i32_u(l7-f)
if uint64(W)<uint64(X){goto C
}
Y=X
D:am= *_i32(a,uint32(l0)+28)
k=m.T0[am].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,al,l1,l2,l3,j+base.I32_wrap_i64(V),l5,l6,f+base.I32_wrap_i64(Y),l8)
a=m.M
an=m.ExcPending
if an!=0{goto E
}
aH= *_i64(a,uint32(l0)+64)
z= *_i32(a,uint32(l3))
Z=aH+base.I64_extend_i32_u(z-j)
*_i64(a,uint32(l0)+64)=Z
aI= *_i64(a,uint32(l0)+72)
l= *_i32(a,uint32(l6))
A=l-f
aa=aI+base.I64_extend_i32_u(A)
*_i64(a,uint32(l0)+72)=aa
if k==0{goto F
}
G:ao=int32(*_u8(a,uint32(l0)+208))
if ao!=0{goto i
}
if l==f{goto i
}
ap= *_i32(a,uint32(l0)+56)
aq= *_i32(a,uint32(ap)+8)
Fn37650(m,l0+104,aq,l5+f,A)
a=m.M
i:if k!=1{b=k
goto a
}
E=9
h= *_i32(a,uint32(l0)+56)
ab= *_i64(a,uint32(h)+16)
y= *_i64(a,uint32(l0)+64)
if base.B2i32(ab!= -1)&base.B2i32(ab!=y)!=0{b=E
goto a
}
ac= *_i64(a,uint32(h)+24)
ad= *_i64(a,uint32(l0)+72)
if base.B2i32(ac!= -1)&base.B2i32(ac!=ad)!=0{b=E
goto a
}
*_i64(a,uint32(h)+24)=ad
*_i64(a,uint32(h)+16)=y
*_i32(a,uint32(l0))=1
e=y
goto h
l:aC= *_i64(a,uint32(l0)+64)
e=aC
goto h
A:V=T
goto B
C:Y=W
goto D
E:return 0
F:B=9
C= *_i32(a,uint32(l0)+56)
aJ= *_i64(a,uint32(C)+16)
aK= *_i64(a,uint32(C)+24)
D=base.B2i32(aa==aK)
if base.B2i32(Z==aJ)&(D|base.B2i32(uint32(l)<uint32(l7)))!=0{b=B
goto a
}
if D&base.B2i32(uint32(z)<uint32(l4))!=0{b=B
goto a
}
goto G
w:d=9
goto b
x:d=9
goto b
y:Fn37651(m,l0+104,F)
a=m.M
goto z
n:ax=int32(*_u8(a,uint32(I)+uint32(_consts[218])))
g=ax
goto o
p:c=J
goto q
r:d=0
goto b
s:aA=int32(*_u8(a,uint32(N)+uint32(_consts[219])))
O=aA
goto t
v:w=1
S=P-w
if S!=0{u=u+w
v=v+w
P=S
goto u
}
x=t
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
