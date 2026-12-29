//go:build !arm64 && !amd64

package p185
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p184"
"unsafe"
)
func Fn831(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var af,k,g,l,A,B,ag,p,q,C,ah,e,D,r,ai,E int32
var aj,s,n,F,t,u,ak,G,al,am,h,i,H,I,J,an int32
var j,ao,ap,f,aq,ar,K,L,N,as,v,O,P,Q,R,at int32
var S,T,au,av,aw,U,b,ax,V,W,ay,o,w,az,X,aA int32
var x,y,Y,d,z,Z,aB,aa,aC,ab,aD,ac,ad,aE,aF,aG int32
var ae,c int32
af=m.G0
k=af-16
m.G0=k
g=1
if l0==0{c=g
goto c
}
l=Fn13251(m,l0,8405233,10)
a=m.M
if l==0{c=g
goto c
}
A=int32(*_u8(a,uint32(l)+8))
if A==12{goto i
}
p=l
q=A
j:switch q&255{case 0:c=g
goto c
default:e=p
D=q
case 10:goto k
}
l:switch D&255-6{case 0:goto m
case 1:goto n
default:}
Q=int32(*_u8(a,uint32(e)+8))
if Q==10{goto o
}
S=e
T=Q
p:switch T&255-2{case 0:goto q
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
default:U=8793884
}
F:b=U
a: *_i32(a,uint32(k))=b
Fn11510(m,2,8751613,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
c=0
c:m.G0=k+16
return c
i:B= *_i32(a,uint32(l))
ag=int32(*_u8(a,uint32(B)+8))
p=B
q=ag
goto j
k:C= *_i32(a,uint32(p))
ah=int32(*_u8(a,uint32(C)+16))
e=C+8
D=ah
goto l
d:az= *_i32(a,uint32(l2))
X=Fn11462(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i32(a,uint32(l1))=X
if o!=0{goto G
}
H:Fn11415(m,u)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if w!=0{c=1
goto c
}
aF= *_i32(a,uint32(l1))
Fn11415(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
ae=0
*_i32(a,uint32(l1))=ae
c=ae
goto c
f:W=0
Fn11511(m,2,V,W)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
o=L
w=W
goto d
n:n= *_i32(a,uint32(e))
F= *_i32(a,uint32(n)+24)
if F==0{c=g
goto c
}
t=0
u=Fn11465(m,F,4,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
G= *_i32(a,uint32(n)+20)
if G!=0{goto I
}
P=t
J:o=P
w=1
goto d
m:r= *_i32(a,uint32(e))
ai= *_i32(a,uint32(r)+16)
E=Fn11462(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(l1))=E
s= *_i32(a,uint32(r)+16)
if s!=0{goto K
}
L: *_i32(a,uint32(l2))=s
c=g
goto c
b:return 0
K:base.MemoryCopy(m,E,r+20,s)
goto L
I:al= *_i32(a,uint32(n)+8)
am= *_i32(a,uint32(n)+16)
h=am
i=t
H=G
M:I=int32(*_u8(a,uint32(h+8)))
if I!=6{goto N
}
j= *_i32(a,uint32(h))
ao=int32(*_u8(a,uint32(j)+4))
if ao&64!=0{f=j
goto g
}
ap= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ap+1
f=j
g:aq= *_i32(a,uint32(f)+16)
ar= *_i32(a,uint32(l2))
K=1
*_i32(a,uint32(l2))=aq+ar+K
*_i32(a,uint32(u+i<<2))=f
L=i+K
N= *_i32(a,uint32(f)+16)
if N==0{goto O
}
as=Fn37997(m,f+20)
a=m.M
if as==N{v=L
goto h
}
V=8582646
goto f
P:P=v
goto J
h:O=H-1
if O!=0{h=h+(32-al<<2&16)
i=v
H=O
goto M
}
goto P
N:if I==0{v=i
goto h
}
J=Fn13649(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if J!=0{f=J
goto g
}
o=i
w=0
goto d
O:V=8575902
goto f
D:U=8787396
goto F
r:b=8879606
goto a
q:b=8905609
goto a
y:base.Wasm_trap_unreachable()
for{}
E:b=8524527
goto a
C:b=9023364
goto a
B:b=9017202
goto a
v:b=8423666
goto a
A:b=8952703
goto a
z:b=8952984
goto a
x:b=8987399
goto a
u:b=8850815
goto a
t:b=8524692
goto a
s:b=8482294
goto a
w:au= *_i32(a,uint32(S))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto a
o:R= *_i32(a,uint32(e))
at=int32(*_u8(a,uint32(R)+16))
S=R+8
T=at
goto p
G:x=X
y=u
Y=o
Q:d= *_i32(a,uint32(y))
z= *_i32(a,uint32(d)+16)
if z!=0{goto R
}
S:Z=x+z
aB=0
*_u8(a,uint32(Z))=uint8(aB)
aa= *_i32(a,uint32(d)+4)
if aa&64!=0{goto e
}
aC= *_i32(a,uint32(d))
ab=aC-1
*_i32(a,uint32(d))=ab
if ab!=0{goto e
}
if aa&128!=0{goto T
}
Fn11415(m,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
e:ac=1
ad=Y-ac
if ad!=0{x=Z+ac
y=y+4
Y=ad
goto Q
}
goto H
R:base.MemoryCopy(m,x,d+20,z)
goto S
T:Fn38023(m,d)
a=m.M
goto e
}
func Fn1448(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,aq,j,ar,I,as,u,at,au,J,K,av,v,w,k,aw int32
var ax,L,N,ay,O,P,Q,R,S,T,az,U,aA,b,V,W int32
var x,aB,y,X,aC,z,g,Y,aD,aE,aF,l,c,Z,aa,aG int32
var e,ab,aH,h,A,B,ac,aI,aJ,ad,aK,d,ae,af,aL,ag int32
var n,i,aM,aN,aO,aP,aQ,aR,aS,aT,f,aU,o,ah,ai,aV int32
var C,aj,aW,aX,aY,aZ,D,ak,E,F,al,a0,am,p,a1,q int32
var a2,a3,a4,a5,a6,an,G,H,ao,a7,ap,r,a8,a9,ba,bb int32
var s,bc,bd,be int32
_=aS
t=0
aq=m.G0
j=aq-16
m.G0=j
ar= *_i32(a,uint32(l0)+28)
if ar!=2{goto k
}
u=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==6{goto l
}
J=1
K=Fn11520(m,u,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if K==0{O=u
P=J
goto m
}
v=K
n:w=l0- -64
k= *_i32(a,uint32(v)+16)
aw=int32(*_u8(a,uint32(l0)+72))
if aw==6{goto o
}
L=2
N=Fn11520(m,w,L)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if N!=0{U=N
goto g
}
O=w
P=L
m:Q=O
R=4
S=P
T=9
p:Fn11503(m,T,S,0,R,Q)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=j+16
return
g:if k==0{goto q
}
b=v+20
if b==0{goto r
}
V=1
W=0
x=Fn15204(m,b,-1,W)
a=m.M
if x==W{y=V
goto h
}
if b==x{y=V
goto h
}
aB=int32(*_u8(a,uint32(x)))
y=base.B2i32(aB&255!=0)
h:X=y
s:if X!=0{goto t
}
z= *_i32(a,uint32(l0)+16)
g=z-16
Y= *_i32(a,uint32(g))
if Y==0{goto u
}
l=U+20
c= *_i32(a,uint32(Y))
Z=z-12
aa= *_i32(a,uint32(Z))
if aa==0{goto i
}
aG=int32(*_u8(a,uint32(aa)+24))
if aG!=2{goto i
}
e=0
ab= *_i32(a,uint32(c)+32)
if ab==e{d=e
goto c
}
aH= *_i32(a,uint32(ab)+4)
if aH!=13{d=e
goto c
}
h= *_i32(a,uint32(c)+36)
if h==0{d=e
goto c
}
A= *_i32(a,uint32(h)+16)
B= *(*int32)(unsafe.Add(a,_consts[0]))
if A==B{goto v
}
if A&1!=0{goto w
}
ac=A
x:if ac!=0{d=e
goto c
}
aI= *_i32(a,uint32(h)+8)
aJ=Fn15581(m,aI,B)
a=m.M
if aJ==0{d=e
goto c
}
ad=1
aK= *_i32(a,uint32(h)+16)
if aK!=0{d=ad
goto c
}
*_i32(a,uint32(h)+16)=B
d=ad
c:ae=d
y:if ae!=0{goto z
}
n=b
A:i=Fn1791(m,c,b,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if i!=0{goto B
}
f=Fn15420(m,c,0,n,l)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if f==0{goto d
}
o= *_i32(a,uint32(Z))
if o!=0{goto C
}
D:aW= *_i32(a,uint32(f)+40)
if aW==2{goto d
}
aX= *_i32(a,uint32(f)+32)
aY= *_i32(a,uint32(aX)+4)
if aY!=13{goto d
}
aZ= *_i32(a,uint32(f)+36)
if aZ!=0{goto d
}
D= *_i32(a,uint32(f)+8)
ak=9021539
if D==ak{goto E
}
if D==0{goto F
}
E=D
F=ak
G:al=int32(*_u8(a,uint32(E)))
a0=int32(*_u8(a,uint32(F)))
if al!=a0{goto H
}
am=1
if al!=0{E=E+am
F=F+am
goto G
}
p=1
e:if p==0{goto d
}
*_i32(a,uint32(f)+40)=2
d:if n==b{goto b
}
Fn11415(m,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
k:I=2
Fn11502(m,I,I)
a=m.M
as=m.ExcPending
if as==0{Q=t
R=t
S=t
T=1
goto p
}
a:return
l:au= *_i32(a,uint32(u))
v=au
goto n
o:ax= *_i32(a,uint32(w))
U=ax
goto g
q:Fn11516(m,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
r:X= -1
goto s
t:Fn1428(m,5,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
u:aD= *_i32(a,uint32(z)+16)
aE= *_i32(a,uint32(aD)+4)
*_i32(a,uint32(j))=aE
Fn13876(m,0,9202913,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
i:q=Fn1446(m,g,c,b,k)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if q==0{goto j
}
a3= *_i32(a,uint32(q)+4)
switch a3-3{case 0,1,2,3,4,5,6,7,8,9,10,11,12,14:goto I
case 13:goto j
case 15:goto J
default:}
Fn1305(m,g,q)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(q)+12)
Fn1767(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
j:an=8565601
if b==an{goto K
}
if b==0{goto L
}
G=b
H=an
M:ao=int32(*_u8(a,uint32(G)))
a7=int32(*_u8(a,uint32(H)))
if ao!=a7{goto N
}
ap=1
if ao!=0{G=G+ap
H=H+ap
goto M
}
r=1
f:if r!=0{goto O
}
ba=Fn15442(m,c,b,l)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
s=ba
P:if s==0{goto Q
}
bd= *_i32(a,uint32(s)+4)
if bd==18{goto R
}
Fn1735(m,s,l1,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
v:ae=1
goto y
w:ac=0
goto x
z:af=Fn13711(m,b,k)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if af!=0{goto S
}
ag=b
T:n=ag
goto A
S:ag=af
goto T
B:Fn1305(m,g,i)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn1784(m,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(i)+32)
aQ=Fn15368(m,aP,l)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn15399(m,i,aQ)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto d
C:ah= *_i32(a,uint32(o)+8)
ai=2
aV=int32(*_u8(a,uint32(o)+24))
if aV==ai{goto U
}
C=3
V:if uint32(C)<uint32(ah){goto W
}
aj=C
X: *_i32(a,uint32(o)+8)=aj
goto D
U:C=ai
goto V
W:aj=ah
goto X
E:p=1
goto e
F:p=0
goto e
H:p=0
goto e
I:base.Wasm_trap_unreachable()
for{}
J: *_i32(a,uint32(l1)+8)=2
goto b
K:r=1
goto f
L:r=0
goto f
N:r=0
goto f
O:a8=Fn15353(m,c,l,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
s=a8
goto P
Q:Fn11511(m,1,8887842,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
R: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn1822(m*base.Module,l0 int32){a:=m.M
var w,aa,ab,ac,ad,ae,x,o,af,y,ag,z,A,B,C,D int32
var f,b,E,ah,ai,aj,F,g,ak,al,am,G,h,H,I,i int32
var p,an,ao,ap,J,j,K,aq,ar,c,as,L,e,N,O,P int32
var at,q,Q,au,R,av,S,T,r,d,k,aw,s,U,ax,V int32
var ay,l,az,t,W,aA,X,aB,u,Y,v,aC,Z,aD,n,aE int32
var aF,aG,aH,aI,aJ int32
_=aG
w=0
aa= *_i32(a,uint32(l0)+64)
ab= *_i32(a,uint32(aa))
ac=Fn15437(m,ab,8549002,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+60)
x=ae+1
if x!=0{goto g
}
h:o= *_i32(a,uint32(l0)+68)
if o==0{goto c
}
af= *_i32(a,uint32(o)+8)
y=af+1
if y==0{goto c
}
*_i32(a,uint32(o)+8)=y
c:if ac==0{goto i
}
j:z= *_i32(a,uint32(l0)+20)
if z!=0{goto k
}
l:K=Fn11434(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=0
*_u8(a,uint32(K))=uint8(ar)
n=K
d:aE= *_i32(a,uint32(l0)+64)
aF= *_i32(a,uint32(aE))
aG=Fn1785(m,aF,0,8549002,n)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0)+56)
Fn11415(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l0)+56)=n
m:return
a:return
g: *_i32(a,uint32(l0)+60)=x
goto h
i:ag= *_i32(a,uint32(l0)+24)
if ag==0{goto m
}
goto j
b:Z=0
Fn13876(m,Z,8959354,Z)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
n=w
goto d
n:c=Fn11462(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
L= *_i32(a,uint32(l0)+20)
if L==0{v=c
goto e
}
e= *_i32(a,uint32(l0)+16)
N=L<<5
O=32
P=N-O
if P&O==0{goto o
}
T=e
r=c
p:if P==0{v=r
goto e
}
d=T
k=r
q:aw=int32(*_u8(a,uint32(d+8)))
if aw!=0{goto r
}
l=k
s:az=int32(*_u8(a,uint32(d+40)))
if az!=0{goto t
}
u=l
u:Y=d- -64
if Y!=e+N{d=Y
k=u
goto q
}
v=u
e:aC=0
*_u8(a,uint32(v-1))=uint8(aC)
n=c
goto d
k:A= *_i32(a,uint32(l0)+16)
B=134217727
C=z+B
D=C&B
if D==0{goto v
}
f=0
b=A
E=(D+1)&268435454
w:ah=int32(*_u8(a,uint32(b+8)))
if ah!=0{goto x
}
g=f
y:ak=int32(*_u8(a,uint32(b+40)))
if ak!=0{goto z
}
h=g
A:H=b- -64
I=E-2
if I!=0{f=h
b=H
E=I
goto w
}
if C&1!=0{j=h
goto f
}
i=h
p=H
B:an=int32(*_u8(a,uint32(p)+8))
if an==0{j=i
goto f
}
ao= *_i32(a,uint32(p)+24)
ap= *_i32(a,uint32(ao)+16)
J=ap+1
if uint32(-25-i)<uint32(J){goto b
}
j=i+J
f:if j!=0{goto n
}
goto l
v:i=0
p=A
goto B
x:ai= *_i32(a,uint32(b+24))
aj= *_i32(a,uint32(ai)+16)
F=aj+1
if uint32(-25-f)<uint32(F){goto b
}
g=f+F
goto y
z:al= *_i32(a,uint32(b+56))
am= *_i32(a,uint32(al)+16)
G=am+1
if uint32(-25-g)<uint32(G){goto b
}
h=g+G
goto A
o:at=int32(*_u8(a,uint32(e)+8))
if at!=0{goto C
}
S=c
D:T=e+32
r=S
goto p
C:q= *_i32(a,uint32(e)+24)
Q= *_i32(a,uint32(q)+16)
if Q!=0{goto E
}
F:au= *_i32(a,uint32(q)+16)
R=c+au
av=32
*_u8(a,uint32(R))=uint8(av)
S=R+1
goto D
E:base.MemoryCopy(m,c,q+20,Q)
goto F
r:s= *_i32(a,uint32(d+24))
U= *_i32(a,uint32(s)+16)
if U!=0{goto G
}
H:ax= *_i32(a,uint32(s)+16)
V=k+ax
ay=32
*_u8(a,uint32(V))=uint8(ay)
l=V+1
goto s
G:base.MemoryCopy(m,k,s+20,U)
goto H
t:t= *_i32(a,uint32(d+56))
W= *_i32(a,uint32(t)+16)
if W!=0{goto I
}
J:aA= *_i32(a,uint32(t)+16)
X=l+aA
aB=32
*_u8(a,uint32(X))=uint8(aB)
u=X+1
goto u
I:base.MemoryCopy(m,l,t+20,W)
goto J
}
func Fn1930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,U,g,t,i,u,h,v int64
var V,w,x,y,j,z,A,B,k,W,l,X,C,Y,Z,aa int32
var e,ab,b,ac,ad,f,ae,af,ag,ah,D,E,F,G,n,ai int32
var H,I,J,o,K,aj,p,L,q,ak,r,al,am,N,an,O int32
var P,Q,ao,R,S,ap,s,aq,ar,as,d,at,T int32
_=al
c= *_i64(a,uint32(l0)+16)
if c==0{goto d
}
g= *_i64(a,uint32(l0)+24)
if c<g{goto e
}
t= *_i64(a,uint32(l0)+8)
i=t-c
if i<c-g{goto f
}
k=Fn1910(m,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
l=base.I32_wrap_i64(i)<<4
if l!=0{goto g
}
h:C=base.I32_wrap_i64(g)<<4
if C!=0{goto i
}
j:Z= *_i32(a,uint32(l0))
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0))=k
c: *_i64(a,uint32(l0)+16)=0
u= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+24)=u
h=u
k:e= *_i32(a,uint32(l0))
ab=m.G0
b=ab-16
m.G0=b
v=0
*_i64(a,uint32(b)+8)=v
if h<=v{goto l
}
if h==1{goto m
}
D=base.I32_wrap_i64(h)
E=D<<4
if l2!=0{goto n
}
F=0
o:if F==0{goto p
}
J=16
o=e
K=D<<4-J
q:Fn1917(m,b+8,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
p= *_i32(a,uint32(b)+8)
if p!=0{goto r
}
r=l2
s:al=Fn13743(m,b+8,r,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
N= *_i32(a,uint32(b)+8)
an= *_i32(a,uint32(N)+16)
O=r
P=N
Q=an
t:if l2!=0{goto u
}
v:ao= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ao)+16)=O
R=16
S=K-R
if S!=0{o=o+R
K=S
goto q
}
Fn1917(m,b+8,E+e-J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
w:s= *_i32(a,uint32(b)+8)
if s==0{goto x
}
aq= *_i32(a,uint32(s)+16)
ar=0
*_u8(a,uint32(s+aq)+20)=uint8(ar)
as= *_i32(a,uint32(b)+8)
d=as
b:m.G0=b+16
*_i32(a,uint32(l3))=d
at= *_i32(a,uint32(d)+4)
if at&64!=0{goto y
}
T=262
z: *_i32(a,uint32(l3)+8)=T
return
d:U= *_i64(a,uint32(l0)+32)
h=U
goto k
e:V= *_i32(a,uint32(l0)+32)
w=V<<4
if w==0{goto c
}
x= *_i32(a,uint32(l0))
base.MemoryCopy(m,x,x+base.I32_wrap_i64(c)<<4,w)
goto c
f:y=4
j=base.I32_wrap_i64(i)<<(uint(y)%32)
z=base.I32_wrap_i64(g)<<(uint(y)%32)
if z!=0{goto A
}
B:if j==0{goto c
}
B= *_i32(a,uint32(l0))
base.MemoryCopy(m,B,B+base.I32_wrap_i64(c)<<4,j)
goto c
A:A= *_i32(a,uint32(l0))
base.MemoryCopy(m,A+j,A,z)
goto B
a:return
g:X= *_i32(a,uint32(l0))
base.MemoryCopy(m,k,X+base.I32_wrap_i64(c)<<4,l)
goto h
i:Y= *_i32(a,uint32(l0))
base.MemoryCopy(m,k+l,Y,C)
goto j
l:ac= *(*int32)(unsafe.Add(a,_consts[1]))
d=ac
goto b
m:ad=int32(*_u8(a,uint32(e)+8))
if ad==6{goto C
}
ag=Fn13655(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=ag
goto b
C:f= *_i32(a,uint32(e))
ae=int32(*_u8(a,uint32(f)+4))
if ae&64!=0{d=f
goto b
}
af= *_i32(a,uint32(f))
*_i32(a,uint32(f))=af+1
d=f
goto b
n:F=l1
goto o
p:G=E
n=e
D:Fn1917(m,b+8,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
H=16
I=G-H
if I!=0{G=I
n=n+H
goto D
}
goto w
r:L= *_i32(a,uint32(p)+16)
q=L+l2
ak= *_i32(a,uint32(b)+12)
if uint32(q)<uint32(ak){O=q
P=p
Q=L
goto t
}
r=q
goto s
u:base.MemoryCopy(m,P+Q+20,l1,l2)
goto v
x:d=0
goto b
y:T=6
goto z
}
func Fn2336(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var v,K,d,g,h,L,N,O,P,Q,R,S,T,w,U,x int32
var y,c,V,W,b,z,X,Y,Z,aa,A,n,ab,B,o,C int32
var i,j,D,ac,ad,E,p,F,q,e,ae,af,ag,ah,k,l int32
var r,ai,aj,ak,al,G,am,an,ao,ap,aq,H,ar,s,as,at int32
var au,av,aw,I int32
var J,ax,ay,t,az,aA,aB,f,aC,aD,u int64
_,_=av,ax
v=0
K=m.G0
d=K-32
m.G0=d
if l1==v{goto j
}
S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=S
w= *_i32(a,uint32(l1)+20)
if w==0{goto b
}
U= *_i32(a,uint32(l1)+16)
x=v
y=w
c=U
k:V=int32(*_u8(a,uint32(l1)+8))
if V&4!=0{goto l
}
W= *_i32(a,uint32(c)+24)
b=W
z=c+32
m:X=int32(*_u8(a,uint32(c)+8))
if X==0{goto c
}
if b==0{goto n
}
Z= *_i32(a,uint32(b)+16)
if Z==0{goto o
}
A= *_i32(a,uint32(l0))
J= *_i64(a,uint32(b)+8)
if J==0{goto p
}
t=J
q:n= *_i32(a,uint32(A)+16)
ab= *_i32(a,uint32(A)+12)
B= *_i32(a,uint32(n+(ab|base.I32_wrap_i64(t))<<2))
if B== -1{goto r
}
o=B+n
C= *_i32(a,uint32(o)+24)
if C==b{q=o
goto f
}
i=o
j=C
s:az= *_i64(a,uint32(i)+16)
if az!=t{goto d
}
if j==0{goto d
}
D= *_i32(a,uint32(j)+16)
ac= *_i32(a,uint32(b)+16)
if D!=ac{goto d
}
ad=Fn37983(m,j+20,b+20,D)
a=m.M
if ad==0{q=i
goto f
}
d:E= *_i32(a,uint32(i)+12)
if E== -1{goto t
}
p=E+n
F= *_i32(a,uint32(p)+24)
if F!=b{i=p
j=F
goto s
}
q=p
f:e=q
g:if e==0{goto u
}
ag=int32(*_u8(a,uint32(e)+8))
if ag==10{goto v
}
k=e
w:l= *_i32(a,uint32(k))
r= *_i32(a,uint32(k)+8)
if r&255==7{goto x
}
if r&65280!=0{goto y
}
z: *_i32(a,uint32(d)+16)=l
al= *_i32(a,uint32(k)+4)
*_i32(a,uint32(d)+20)=al
G=r
A: *_i32(a,uint32(d)+24)=G
am=int32(*_u8(a,uint32(c)+8))
switch am-4{case 0:goto B
default:case 3:goto h
}
aB=Fn13641(m,c,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f=aB
C:if uint64(f-512)<12{goto e
}
if f==1024{goto e
}
if uint64(f-256)<22{goto e
}
*_i64(a,uint32(d))=f
Fn10898(m,0,2,9012612,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e:ap=int32(*_u8(a,uint32(c)+8))
switch ap-4{case 0:goto D
default:case 3:goto h
}
H=0
aD=Fn13641(m,c,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
s=H
u=aD
i:Fn2332(m,d+16,-1,s,u,2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[2]))
if at!=0{goto b
}
au= *_i32(a,uint32(l3))
av=Fn13286(m,au,b,d+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:I=y-1
if I!=0{x=b
y=I
c=z
goto k
}
b:m.G0=d+32
return
j:g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+8)
if h&255==7{goto E
}
if h&65280!=0{goto F
}
G:P= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l3)+8)=h
*_i32(a,uint32(l3)+4)=P
*_i32(a,uint32(l3))=g
if h&255!=7{goto H
}
I:Fn2333(m,l3,l2,16777216,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
H:Fn13803(m,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l3)+8)=2
goto b
E:L=Fn13279(m,g)
a=m.M
N=m.ExcPending
if N==0{*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=L
goto I
}
a:return
F:O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
goto G
l:b=x
z=c+16
goto m
n:Fn11510(m,2,8528183,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
o:Fn11511(m,2,8527936,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
p:ax=Fn13772(m,b)
a=m.M
ay= *_i64(a,uint32(b)+8)
t=ay
goto q
r:e=0
goto g
t:e=0
goto g
u:if l4==0{goto c
}
ae= *_i32(a,uint32(b)+16)
Fn11551(m,l3,b+20,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
v:ah= *_i32(a,uint32(e))
k=ah+8
goto w
x:ai=Fn13279(m,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+16)=ai
G=775
goto A
y:ak= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ak+1
goto z
D:aC= *_i64(a,uint32(c))
s=0
u=aC
goto i
h:aq= *_i32(a,uint32(c))
s=aq
u=0
goto i
B:aA= *_i64(a,uint32(c))
f=aA
goto C
}
func Fn2392(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,y,z,A,B,C,D,c,E,F,G,H,h,I,J int32
var i,K,j,k,l,L,N,n,o,p,O,d,P,Q,R,S int32
var T,q,r,s,U,V,W,e,X,Y,Z,t,aa,ab,ac,ad int32
var ae,g,u,af,ag,ah,ai,aj,ak int32
var f,v,al,w,am,an int64
_,_,_,_,_,_=F,P,R,ab,ag,aj
x=m.G0
b=x-112
m.G0=b
*_i64(a,uint32(b)+80)=2
*_i64(a,uint32(b)+72)=0
y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+60))=b+72
*_i32(a,uint32(b+56))=b+80
*_i32(a,uint32(b+52))=b+92
*_i32(a,uint32(b+48))=b+100
z= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+36)=z
*_i32(a,uint32(b)+44)=b+96
*_i32(a,uint32(b)+40)=b+104
*_i32(a,uint32(b)+32)=b+108
A=Fn11538(m,y,8792685,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
C= *_i32(a,uint32(b)+108)
D= *_i32(a,uint32(C))
c= *_i32(a,uint32(D-8))
if c==0{goto g
}
H=int32(*_u8(a,uint32(c)+uint32(_consts[5])))
if H==1{goto h
}
f= *_i64(a,uint32(b)+80)
if uint64(f-3)<=18446744073709551613{goto i
}
v= *_i64(a,uint32(b)+72)
i= *_i32(a,uint32(c)+uint32(_consts[6]))
if i!=0{goto d
}
if v!= -1{goto d
}
*_i64(a,uint32(b)+72)=0
e:T= *_i32(a,uint32(b)+104)
if f==1{goto j
}
q=9136329
k:r=0
s=Fn11241(m,T,q,8,r,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if s!=0{e=s
goto c
}
l:V= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b))=V
Fn10898(m,0,2,8617021,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+112
return
a:return
g:E= *(*int32)(unsafe.Add(a,_consts[4]))
F=Fn11970(m,E,9048492,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h:h=0
Fn13876(m,h,8544709,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:Fn11511(m,4,9168283,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
c:X=256
*_u16(a,uint32(c)+uint32(_consts[7]))=uint16(X)
Y= *_i32(a,uint32(b)+100)
Z= *_i32(a,uint32(b)+92)
an= *_i64(a,uint32(b)+72)
t=Fn2427(m,c,e,Y,Z,base.I32_wrap_i64(f),an)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
switch t{case 0:goto m
case 1:goto n
default:}
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
goto b
d:if i==0{goto e
}
if v==0{goto e
}
K= *_i32(a,uint32(b)+104)
if f==1{goto p
}
j=9510936
q:k=0
l=Fn11241(m,K,j,8,k,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if l==0{goto r
}
d=l
s:w= *_i64(a,uint32(b)+72)
if w== -1{goto t
}
R=Fn11225(m,d,w,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=d
goto c
p:j=9510920
goto q
r:N= *_i32(a,uint32(b)+104)
al= *_i64(a,uint32(b)+80)
if al==1{goto u
}
n=9136329
v:o=0
p=Fn11241(m,N,n,8,o,o)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if p==0{goto l
}
d=p
goto s
u:n=8451849
goto v
t:P=Fn11225(m,d,0,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
am= *_i64(a,uint32(d)+120)
*_i64(a,uint32(b)+72)=am
e=d
goto c
j:q=8451849
goto k
n: *_i32(a,uint32(c)+uint32(_consts[8]))=0
aj=Fn11207(m,e,3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto o
m: *_i32(a,uint32(c)+uint32(_consts[8]))=0
ab=Fn11207(m,e,3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+104)
ae=m.G0
g=ae-16
m.G0=g
u=Fn14097(m,ad,g+12,28254700,28254704,1)
a=m.M
if u== -1{goto w
}
af= *(*int32)(unsafe.Add(a,_consts[9]))
ag=Fn37760(m,u,af)
a=m.M
x:m.G0=g+16
ah=int32(*_u8(a,uint32(c)+148))
if ah!=0{goto y
}
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
w: *(*int32)(unsafe.Add(a,_consts[10]))=44
goto x
y: *_i32(a,uint32(b)+16)=c+148
Fn10898(m,0,2,8635152,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto f
goto f
}
func Fn2424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var w,b,x,d,y,z,A,B,g,C,h,D,E,F,G,H int32
var i,j,k,l,I,J,K,n,o,L,N,O,P,p,q,r int32
var s,Q,R,S,e,t,u,T,U,V,W,X,Y,f,Z,aa int32
var v,c int32
w=m.G0
b=w-48
m.G0=b
if l0==0{goto g
}
x=int32(*_u8(a,uint32(l0)+uint32(_consts[5])))
if x==1{goto h
}
z=1
*_u8(a,uint32(l0)+uint32(_consts[5]))=uint8(z)
A=Fn2419(m,l0,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
g=Fn2420(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if g==0{goto b
}
if 0<l5{goto i
}
j:L=Fn2415(m,l0,9225182,4,l1,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
*_i32(a,uint32(l0)+144)=0
O=Fn2408(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto b
}
p=l0+148
k:q=int32(*_u8(a,uint32(p)))
if 9<uint32((q-48)&255){goto c
}
r=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((r-48)&255){goto c
}
s=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((s-48)&255){goto c
}
Q=int32(*_u8(a,uint32(l0)+151))
if Q==32{goto l
}
c:R=Fn2408(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto k
}
b:Fn2411(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v=0
*_u8(a,uint32(l0)+uint32(_consts[5]))=uint8(v)
c=v
d:m.G0=b+48
return c
g:c=0
goto d
h:d=0
Fn10898(m,d,2,8901525,d)
a=m.M
y=m.ExcPending
if y==0{c=d
goto d
}
a:return 0
i: *_i64(a,uint32(b))=l5
h=Fn11088(m,b+16,20,9012999,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if h<0{goto b
}
E=Fn2415(m,l0,9183509,4,b+16,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
*_i32(a,uint32(l0)+144)=0
G=Fn2408(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
i=l0+148
m:j=int32(*_u8(a,uint32(i)))
if 9<uint32((j-48)&255){goto e
}
k=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((k-48)&255){goto e
}
l=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((l-48)&255){goto e
}
I=int32(*_u8(a,uint32(l0)+151))
if I==32{goto n
}
e:J=Fn2408(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto m
}
goto b
n:n=j*100+k*10+l-5328
*_i32(a,uint32(l0)+144)=n
base.MemoryCopy(m,i,l0+152,int32(4092))
o= *_i32(a,uint32(l0)+uint32(_consts[11]))
if o!=0{goto o
}
p:if n!=350{goto b
}
goto j
o: *_i32(a,uint32(l0)+uint32(_consts[11]))=o-4
goto p
l:e=q*100+r*10+s-5328
*_i32(a,uint32(l0)+144)=e
base.MemoryCopy(m,p,l0+152,int32(4092))
t= *_i32(a,uint32(l0)+uint32(_consts[11]))
if t!=0{goto q
}
r:if base.B2i32(e!=150)&base.B2i32(e!=125)!=0{goto b
}
u=Fn2421(m,g,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if u==0{goto b
}
U=Fn2425(m,l0,u,l3,l4,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto b
}
Fn2411(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn2409(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto b
}
f= *_i32(a,uint32(l0)+144)
if f==200{goto f
}
if f==250{goto f
}
if f!=226{goto b
}
f:Z=0
*_u8(a,uint32(l0)+uint32(_consts[5]))=uint8(Z)
c=1
goto d
q: *_i32(a,uint32(l0)+uint32(_consts[11]))=t-4
goto r
}
func Fn2505(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,O,u,P,f,Q,g,c,R,S,h,T,v,U,k int32
var l,w,x,y,i,z,j,A,V,n,W,X,Y,o,Z,aa int32
var ab,B,ac,p,ad,ae,af,C,ag,q,ah,ai,aj,D,ak,al int32
var am,an,E,F,G,H,ao,r,ap,I,d,s,aq,ar,as,at int32
var au,J,t int32
var av,aw,ax,K,L,N int64
e=m.G0
b=e+ -64
m.G0=b
O= *_i32(a,uint32(l0)+28)
if O!=4{goto k
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[12]))
R=int32(*_u8(a,uint32(l0)+56))
if R==8{goto l
}
n=c
m:if n==0{goto n
}
X= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,X+20,0,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:m.G0=b- -64
return
k:u=4
Fn11502(m,u,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return
d:o=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{goto o
}
aa=Fn11526(m,o,e+-8,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto f
}
B=0
Fn11503(m,9,2,B,B,o)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
l:if c==0{goto d
}
S= *_i32(a,uint32(g))
h= *_i32(a,uint32(S)+16)
if h==c{goto d
}
T=int32(*_u8(a,uint32(c)+16))
if T&1!=0{goto p
}
y=h
q:i= *_i32(a,uint32(y)+8)
z=base.B2i32(i==c)
if i==c{j=z
goto e
}
if i!=0{y=i
goto q
}
j=z
e:A=j
r:if A!=0{goto d
}
V= *(*int32)(unsafe.Add(a,_consts[12]))
n=V
goto m
p:v= *_i32(a,uint32(h)+312)
if v==0{goto s
}
U= *_i32(a,uint32(h)+328)
k=U
l=v-1
t:w= *_i32(a,uint32(k))
x=base.B2i32(w==c)
if w==c{j=x
goto e
}
if l!=0{k=k+4
l=l-1
goto t
}
j=x
goto e
s:A=0
goto r
n:Fn11503(m,9,1,0,18,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
f:p=l0+80
ad=int32(*_u8(a,uint32(l0)+88))
if ad==4{goto u
}
ae=Fn11526(m,p,e+-16,3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto g
}
C=0
Fn11503(m,9,3,C,C,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
o:av= *_i64(a,uint32(o))
*_i64(a,uint32(b)+56)=av
goto f
g:q=l0+96
ah=int32(*_u8(a,uint32(l0)+104))
if ah==4{goto v
}
ai=Fn11526(m,q,e+-24,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto h
}
D=0
Fn11503(m,9,4,D,D,q)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
u:aw= *_i64(a,uint32(p))
*_i64(a,uint32(b)+48)=aw
goto g
h:K= *_i64(a,uint32(b)+56)
if 256<=uint64(K){goto w
}
L= *_i64(a,uint32(b)+48)
if 256<=uint64(L){goto x
}
N= *_i64(a,uint32(b)+40)
if 256<=uint64(N){goto y
}
E=base.I32_wrap_i64(K)
F=base.I32_wrap_i64(L)
G=base.I32_wrap_i64(N)
H=0
ao= *_i32(a,uint32(g))
r= *_i32(a,uint32(ao-8))
ap= *_i32(a,uint32(r)+uint32(_consts[13]))
if ap==H{goto z
}
t=F<<8+E<<16+G
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(t)
goto b
v:ax= *_i64(a,uint32(q))
*_i64(a,uint32(b)+40)=ax
goto h
w: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,e+-48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,e+-32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
z:I= *_i32(a,uint32(r)+12)
if 0<I{goto A
}
j:t= -1
goto i
A:d=r+6200
s=H
B:aq= *_i32(a,uint32(d-3112))
if aq!=0{goto c
}
ar= *_i32(a,uint32(d-6184))
if ar!=E{goto c
}
as= *_i32(a,uint32(d-5160))
if as!=F{goto c
}
at= *_i32(a,uint32(d-4136))
if at!=G{goto c
}
au= *_i32(a,uint32(d))
if au==0{t=s
goto i
}
c:J=s+1
if I!=J{d=d+4
s=J
goto B
}
goto j
goto j
}
func Fn2907(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,U,V,k,W,X,l,Y,Z,n,aa,ab,o,ac,ad int32
var p,ae,af,q,ag,ah,r,ai,aj,s,ak,al,t,am,an,u int32
var ao,ap,v,aq,ar,w,as,at,x,au,av,y,aw,ax,z,ay int32
var az,A,d,e,f,B,g,b,aA,aB,C,D,h,aC,aD,E int32
var F,aE,aF,G,H,I,J,aG,c,K,L,N,aH,O,aI,P int32
var aJ,Q,R,aK,aL,aM,S,T int32
i=0
j=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0)+16)=uint8(j)
U=int32(*_u8(a,uint32(l0)))
V=j^U
*_u8(a,uint32(l0)+32)=uint8(V)
k=int32(*_u8(a,uint32(l1)+1))
*_u8(a,uint32(l0)+17)=uint8(k)
W=int32(*_u8(a,uint32(l0)+1))
X=k^W
*_u8(a,uint32(l0)+33)=uint8(X)
l=int32(*_u8(a,uint32(l1)+2))
*_u8(a,uint32(l0)+18)=uint8(l)
Y=int32(*_u8(a,uint32(l0)+2))
Z=l^Y
*_u8(a,uint32(l0)+34)=uint8(Z)
n=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+19)=uint8(n)
aa=int32(*_u8(a,uint32(l0)+3))
ab=n^aa
*_u8(a,uint32(l0)+35)=uint8(ab)
o=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(l0)+20)=uint8(o)
ac=int32(*_u8(a,uint32(l0)+4))
ad=o^ac
*_u8(a,uint32(l0)+36)=uint8(ad)
p=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(l0)+21)=uint8(p)
ae=int32(*_u8(a,uint32(l0)+5))
af=p^ae
*_u8(a,uint32(l0)+37)=uint8(af)
q=int32(*_u8(a,uint32(l1)+6))
*_u8(a,uint32(l0)+22)=uint8(q)
ag=int32(*_u8(a,uint32(l0)+6))
ah=q^ag
*_u8(a,uint32(l0)+38)=uint8(ah)
r=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+23)=uint8(r)
ai=int32(*_u8(a,uint32(l0)+7))
aj=r^ai
*_u8(a,uint32(l0)+39)=uint8(aj)
s=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l0)+24)=uint8(s)
ak=int32(*_u8(a,uint32(l0)+8))
al=s^ak
*_u8(a,uint32(l0)+40)=uint8(al)
t=int32(*_u8(a,uint32(l1)+9))
*_u8(a,uint32(l0)+25)=uint8(t)
am=int32(*_u8(a,uint32(l0)+9))
an=t^am
*_u8(a,uint32(l0)+41)=uint8(an)
u=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(l0)+26)=uint8(u)
ao=int32(*_u8(a,uint32(l0)+10))
ap=u^ao
*_u8(a,uint32(l0)+42)=uint8(ap)
v=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+27)=uint8(v)
aq=int32(*_u8(a,uint32(l0)+11))
ar=v^aq
*_u8(a,uint32(l0)+43)=uint8(ar)
w=int32(*_u8(a,uint32(l1)+12))
*_u8(a,uint32(l0)+28)=uint8(w)
as=int32(*_u8(a,uint32(l0)+12))
at=w^as
*_u8(a,uint32(l0)+44)=uint8(at)
x=int32(*_u8(a,uint32(l1)+13))
*_u8(a,uint32(l0)+29)=uint8(x)
au=int32(*_u8(a,uint32(l0)+13))
av=x^au
*_u8(a,uint32(l0)+45)=uint8(av)
y=int32(*_u8(a,uint32(l1)+14))
*_u8(a,uint32(l0)+30)=uint8(y)
aw=int32(*_u8(a,uint32(l0)+14))
ax=y^aw
*_u8(a,uint32(l0)+46)=uint8(ax)
z=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+31)=uint8(z)
ay=int32(*_u8(a,uint32(l0)+15))
az=z^ay
*_u8(a,uint32(l0)+47)=uint8(az)
d=i
f=i
A=d
e=f
for{B=A&255
g=0
for{b=l0+g
aA=int32(*_u8(a,uint32(B)+uint32(_consts[14])))
aB=int32(*_u8(a,uint32(b)))
C=aA^aB
*_u8(a,uint32(b))=uint8(C)
D=b+1
h=255
aC=int32(*_u8(a,uint32(C&h)+uint32(_consts[14])))
aD=int32(*_u8(a,uint32(D)))
E=aC^aD
*_u8(a,uint32(D))=uint8(E)
F=b+2
aE=int32(*_u8(a,uint32(E&h)+uint32(_consts[14])))
aF=int32(*_u8(a,uint32(F)))
G=aE^aF
*_u8(a,uint32(F))=uint8(G)
H=G&h
I=g+3
if I!=48{B=H
g=I
continue
}
break
break
}
J=e+1
if J!=18{d=H+e
f=J
A=d
e=f
continue
}
break
break
}
aG=int32(*_u8(a,uint32(l0)+63))
c=0
K=aG
for{L=l0+c
N=L+48
aH=int32(*_u8(a,uint32(N)))
O=l1+c
aI=int32(*_u8(a,uint32(O)))
P=255
aJ=int32(*_u8(a,uint32(aI^K&P)+uint32(_consts[14])))
Q=aH^aJ
*_u8(a,uint32(N))=uint8(Q)
R=L+49
aK=int32(*_u8(a,uint32(R)))
aL=int32(*_u8(a,uint32(O+1)))
aM=int32(*_u8(a,uint32((aL^Q)&P)+uint32(_consts[14])))
S=aK^aM
*_u8(a,uint32(R))=uint8(S)
T=c+2
if T!=16{c=T
K=S
continue
}
break
break
}
return
}
func Fn3537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,X,b,h,Y,y,Z,k,z,A,B,aa,C,l,ab,n int32
var i,o,D,E,F,ac,G,p,ad,q,d,H,I,J,K,L int32
var N,ae,f,r,af,O,ag,ah,ai,aj,ak,al,am,an,ao,j int32
var ap,P,aq,ar,as,at,Q,R,e,au,s,av,t,S,aw,ax int32
var ay,az,aA,g,T,aB,aC,aD,aE,aF,aG,U,V,u,v,w int32
var x,aH,W int32
_,_=ah,aB
c=0
X=m.G0
b=X-32
m.G0=b
h= *_i32(a,uint32(l1))
Fn3096(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
if y&-2!=2{goto k
}
k=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z!=6{goto l
}
C= *_i32(a,uint32(k))
if C!=0{l=C
goto f
}
n=c
i=0
g:o=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=6{goto m
}
G= *_i32(a,uint32(o))
if G!=0{p=G
goto h
}
q=c
d=0
i:H=1
if y==2{f=H
goto d
}
I=int32(*_u8(a,uint32(l0)+88))
if I==3{f=H
goto d
}
J=2
if I!=J{goto n
}
f=0
d:r=h-8
af= *_i32(a,uint32(r))
if af!=0{goto o
}
if n!=0{goto p
}
if i==0{goto q
}
j=i
r:if q!=0{goto s
}
P=h-12
if f!=0{goto t
}
as=Fn35679(m,d,j,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Q=as
u:R=h-16
*_i32(a,uint32(r))=Q
e=h-12
au= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[15]))=au
s= *_i32(a,uint32(e))
if 0<s{goto v
}
if f|base.B2i32(s&-2!= -128)!=0{W=0
goto w
}
*(*int32)(unsafe.Add(a,_consts[15]))=s
t= *_i32(a,uint32(r))
S=0
if e==S{goto x
}
aw= *_i32(a,uint32(e))
if aw<=0{goto y
}
z:g=0
c: *_i32(a,uint32(b)+24)=g
*_i32(a,uint32(b)+20)=j
if d!=0{goto A
}
T=9538957
B: *_i32(a,uint32(b)+16)=T
aB=Fn13850(m,b+28,0,8614217,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+28)
Fn3104(m,R,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+28)
Fn11415(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b:W= -1
w:m.G0=b+32
return W
a:return 0
e:Fn11503(m,x,w,0,v,u)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
k:Fn11502(m,2,3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
u=c
v=0
w=c
x=1
goto e
j:u=U
v=5
w=V
x=9
goto e
f:ab= *_i32(a,uint32(l)+16)
n=base.B2i32(156<uint32(ab))
i=l+20
goto g
l:A=1
if z==A{n=c
i=0
goto g
}
B=Fn11520(m,k,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if B!=0{l=B
goto f
}
U=k
V=A
goto j
h:ad= *_i32(a,uint32(p)+16)
q=base.B2i32(4095<uint32(ad))
d=p+20
goto i
m:if D==1{q=c
d=0
goto i
}
E=2
F=Fn11520(m,o,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if F==0{U=o
V=E
goto j
}
p=F
goto h
C:f=base.B2i32(N!=0)
goto d
n:K=3
L=l0+80
N=Fn11523(m,L,K)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if N!=2{goto C
}
u=L
v=J
w=K
x=9
goto e
o:O=0
Fn13876(m,O,9037050,O)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
p: *_i32(a,uint32(b))=156
ah=Fn13850(m,b+28,0,8553833,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+28)
Fn3101(m,1,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+28)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
q:an=Fn3107(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j=an
goto r
s:Fn11511(m,2,8841766,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
t:aq=Fn35658(m,d,j,P)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Q=aq
goto u
v:Fn3104(m,R,8948169)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
x:g=0
goto c
y:if t==0{goto D
}
switch S{case 0:goto E
case 1:goto F
default:}
*_i32(a,uint32(e))=1
goto z
D: *_i32(a,uint32(e))=1
g=0
goto c
F:az= *_i32(a,uint32(t)+12)
aA= *_i32(a,uint32(az))
g=aA
goto c
E:ax= *_i32(a,uint32(t)+4)
ay= *_i32(a,uint32(ax))
g=ay
goto c
A:T=d
goto B
}
func Fn3569(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,R,d,S,T,u,U,l,V,v,W,X,n,Y,Z,w int32
var x,aa,y,z,A,B,C,D,E,ab,e,h,f,ac,o,ad int32
var F,ae,af,G,H,ag,p,q,c,r,ah,s,ai,aj,ak,i int32
var al,t,am,b,an,ao,ap,aq,I,J,K,L,ar,j,N,as int32
var O,at,au,k,av,P,aw,Q int32
var ax,ay int64
g=0
R=m.G0
d=R-16
m.G0=d
Fn3096(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+28)
if T!=2{goto i
}
l=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==4{goto j
}
v=1
W=Fn11526(m,l,d+8,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto e
}
y=l
z=v
A=0
k:B=y
C=A
D=z
E=9
l:Fn11503(m,E,D,0,C,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=d+16
return
a:return
f:h= *_i32(a,uint32(l0)+16)
f=h-16
Fn3096(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
o=h-8
ad= *_i32(a,uint32(o))
if ad==0{goto m
}
ay= *_i64(a,uint32(d)+8)
if 2<=uint64(ay){goto n
}
G= *_i32(a,uint32(e)+16)
if G<0{goto o
}
p=0
q=e+20
c=h-12
Fn35784(m,p,p,p,q,G,-1,c)
a=m.M
r= *_i32(a,uint32(c))
if r<=0{goto g
}
if r==15{goto g
}
Fn3102(m,f,r,9382774)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
i:u=2
Fn11502(m,u,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
B=g
C=g
D=g
E=1
goto l
e:n=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto p
}
w=2
x=Fn11520(m,n,w)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x!=0{e=x
goto f
}
y=n
z=w
A=4
goto k
j:ax= *_i64(a,uint32(l))
*_i64(a,uint32(d)+8)=ax
goto e
p:Z= *_i32(a,uint32(n))
e=Z
goto f
m:F=0
Fn13876(m,F,8664634,F)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
n:Fn11511(m,1,9256148,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
q: *_i32(a,uint32(b)+16)=L
P=0
*_i32(a,uint32(c))=P
*_u8(a,uint32(L+I))=uint8(P)
*_i32(a,uint32(l1))=b
aw= *_i32(a,uint32(b)+4)
if aw&64!=0{goto r
}
Q=262
s: *_i32(a,uint32(l1)+8)=Q
goto b
o:H=15
*_i32(a,uint32(h-12))=H
Fn3102(m,f,H,9382774)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
g:s=0
*_i32(a,uint32(c))=s
ai= *_i32(a,uint32(o))
aj= *_i32(a,uint32(d)+8)
ak= *_i32(a,uint32(e)+16)
i=Fn33905(m,ai,aj,q,ak,s,s,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t= *_i32(a,uint32(c))
if t<=0{goto h
}
if t==15{goto h
}
Fn3102(m,f,t,8710443)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
h:b=Fn11462(m,(i+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(c))=0
ao= *_i32(a,uint32(o))
ap= *_i32(a,uint32(d)+8)
aq= *_i32(a,uint32(e)+16)
I=b+20
J=i+1
if J<i{goto t
}
K=J
u:L=Fn33905(m,ao,ap,q,aq,I,K,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j= *_i32(a,uint32(c))
if j<=0{goto q
}
N= *_i32(a,uint32(b)+4)
if N&64!=0{k=j
goto d
}
as= *_i32(a,uint32(b))
O=as-1
*_i32(a,uint32(b))=O
if O!=0{k=j
goto d
}
if N&128!=0{goto v
}
Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(c))
k=au
d:Fn3102(m,f,k,8710443)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
t:K=2147483647
goto u
v:Fn38023(m,b)
a=m.M
k=j
goto d
r:Q=6
goto s
}
func Fn4214(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,w,x,d,j,k,y,e,S,z,T,f,A,B,C,D int32
var l,n,o,U,E,V,F,p,W,G,g,q,r,H,h,X int32
var I,Y,s,J,K,L,N,O,t,c,u,P,i,Z,Q,aa int32
var R,v int32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto c
}
L=l1
N=l1
d:O= *_i32(a,uint32(l0)+72)
t= *_i32(a,uint32(l0)+68)
c=L-l1
if uint32(O)<uint32(t+c){goto e
}
R=l1
v=t
f:if c!=0{goto g
}
h: *_i32(a,uint32(l0)+68)=c+v
return N
i: *_i32(a,uint32(l0)+124)=2
return l2
j: *_i32(a,uint32(l0)+124)=2
return l2
k: *_i32(a,uint32(l0)+124)=2
return l2
c:b=4096
l:w=int32(*_u8(a,uint32(l1+b-4096)))
switch w-9{case 0,1,3,4,23,38,53:goto m
default:}
W= *_i32(a,uint32(w<<2)+uint32(_consts[16]))
if W==255{goto n
}
K=b+1
if l1+K-4096!=l2{b=K
goto l
}
L=l2
N=l2
goto d
m:x= *_i32(a,uint32(l0)+72)
d=b-4096
j= *_i32(a,uint32(l0)+68)
if uint32(d+j)<=uint32(x){goto o
}
k= *_i32(a,uint32(l0)+64)
y=x-k
e=Fn4328(m,k,y+b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto k
}
z=e+(j-k)
*_i32(a,uint32(l0)+68)=z
*_i32(a,uint32(l0)+72)=e+y+b
T= *_i32(a,uint32(l0)+76)
f=z
A=T
p:if d!=0{goto q
}
r:B=l1+d
*_i32(a,uint32(l0)+68)=b+f-4096
C= *_i32(a,uint32(l0)+100)
D= *_i32(a,uint32(l0)+64)
if f-C-D+b!=4102{goto b
}
l=C+D
n=8475327
o=5
s:U=int32(*_u8(a,uint32(l)))
E=int32(*_u8(a,uint32(U)+uint32(_consts[17])))
V=int32(*_u8(a,uint32(n)))
F=int32(*_u8(a,uint32(V)+uint32(_consts[17])))
if E!=F{goto t
}
p=1
if o!=0{l=l+p
n=n+p
o=o-p
goto s
}
t:if base.B2i32(E==F)==0{goto b
}
*_i32(a,uint32(l0))=3143
return B
o:f=j
A=l1
goto p
a:return 0
q:base.MemoryCopy(m,f,A,d)
goto r
b: *_i32(a,uint32(l0))=3138
return B
n:G= *_i32(a,uint32(l0)+72)
g=b-4096
q= *_i32(a,uint32(l0)+68)
if uint32(g+q)<=uint32(G){goto u
}
r= *_i32(a,uint32(l0)+64)
H=G-r
h=Fn4328(m,r,H+b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto j
}
I=h+(q-r)
*_i32(a,uint32(l0)+68)=I
*_i32(a,uint32(l0)+72)=h+H+b
Y= *_i32(a,uint32(l0)+76)
s=I
J=Y
v:if g!=0{goto w
}
x: *_i32(a,uint32(l0))=3138
*_i32(a,uint32(l0)+68)=b+s-4096
return l1+g
u:s=q
J=l1
goto v
w:base.MemoryCopy(m,s,J,g)
goto x
e:u= *_i32(a,uint32(l0)+64)
P=c+O-u+4096
i=Fn4328(m,u,P)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+64)=i
if i==0{goto i
}
*_i32(a,uint32(l0)+72)=i+P
Q=i+(t-u)
*_i32(a,uint32(l0)+68)=Q
aa= *_i32(a,uint32(l0)+76)
R=aa
v=Q
goto f
g:base.MemoryCopy(m,v,R,c)
goto h
}
func Fn4222(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,w,x,d,j,k,y,e,S,z,T,f,A,B,C,D int32
var l,n,o,U,E,V,F,p,W,G,g,q,r,H,h,X int32
var I,Y,s,J,K,L,N,O,t,c,u,P,i,Z,Q,aa int32
var R,v int32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto c
}
L=l1
N=l1
d:O= *_i32(a,uint32(l0)+72)
t= *_i32(a,uint32(l0)+68)
c=L-l1
if uint32(O)<uint32(t+c){goto e
}
R=l1
v=t
f:if c!=0{goto g
}
h: *_i32(a,uint32(l0)+68)=c+v
return N
i: *_i32(a,uint32(l0)+124)=2
return l2
j: *_i32(a,uint32(l0)+124)=2
return l2
k: *_i32(a,uint32(l0)+124)=2
return l2
c:b=4096
l:w=int32(*_u8(a,uint32(l1+b-4096)))
switch w-9{case 0,1,3,4,23,38,53:goto m
default:}
W= *_i32(a,uint32(w<<2)+uint32(_consts[16]))
if W==255{goto n
}
K=b+1
if l1+K-4096!=l2{b=K
goto l
}
L=l2
N=l2
goto d
m:x= *_i32(a,uint32(l0)+72)
d=b-4096
j= *_i32(a,uint32(l0)+68)
if uint32(d+j)<=uint32(x){goto o
}
k= *_i32(a,uint32(l0)+64)
y=x-k
e=Fn4328(m,k,y+b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto k
}
z=e+(j-k)
*_i32(a,uint32(l0)+68)=z
*_i32(a,uint32(l0)+72)=e+y+b
T= *_i32(a,uint32(l0)+76)
f=z
A=T
p:if d!=0{goto q
}
r:B=l1+d
*_i32(a,uint32(l0)+68)=b+f-4096
C= *_i32(a,uint32(l0)+100)
D= *_i32(a,uint32(l0)+64)
if f-C-D+b!=4102{goto b
}
l=C+D
n=8475327
o=5
s:U=int32(*_u8(a,uint32(l)))
E=int32(*_u8(a,uint32(U)+uint32(_consts[17])))
V=int32(*_u8(a,uint32(n)))
F=int32(*_u8(a,uint32(V)+uint32(_consts[17])))
if E!=F{goto t
}
p=1
if o!=0{l=l+p
n=n+p
o=o-p
goto s
}
t:if base.B2i32(E==F)==0{goto b
}
*_i32(a,uint32(l0))=3138
return B
o:f=j
A=l1
goto p
a:return 0
q:base.MemoryCopy(m,f,A,d)
goto r
b: *_i32(a,uint32(l0))=3143
return B
n:G= *_i32(a,uint32(l0)+72)
g=b-4096
q= *_i32(a,uint32(l0)+68)
if uint32(g+q)<=uint32(G){goto u
}
r= *_i32(a,uint32(l0)+64)
H=G-r
h=Fn4328(m,r,H+b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto j
}
I=h+(q-r)
*_i32(a,uint32(l0)+68)=I
*_i32(a,uint32(l0)+72)=h+H+b
Y= *_i32(a,uint32(l0)+76)
s=I
J=Y
v:if g!=0{goto w
}
x: *_i32(a,uint32(l0))=3143
*_i32(a,uint32(l0)+68)=b+s-4096
return l1+g
u:s=q
J=l1
goto v
w:base.MemoryCopy(m,s,J,g)
goto x
e:u= *_i32(a,uint32(l0)+64)
P=c+O-u+4096
i=Fn4328(m,u,P)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+64)=i
if i==0{goto i
}
*_i32(a,uint32(l0)+72)=i+P
Q=i+(t-u)
*_i32(a,uint32(l0)+68)=Q
aa= *_i32(a,uint32(l0)+76)
R=aa
v=Q
goto f
g:base.MemoryCopy(m,v,R,c)
goto h
}
func Fn4585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,j,w,x,y,z,A,B,q,ab,ac,C,D,E,F,r int32
var c,d,f,b,e,k,ad,ae,s,o,p,G,H,I,J,K int32
var L,t,af,ag,N,O,P,Q,R,S,T,U,u,ah,ai,V int32
var W,v,X,Y,aj,g,h,Z,aa,l,n int32
i= *_i32(a,uint32(l2)+4)
j= *_i32(a,uint32(l2))
if uint32(i-j)<uint32(l1){goto e
}
if l1==0{l=j
n=i
goto b
}
E=j
F=i
f:r=l0
c=E
d=F
f=l1+1
g:b= *_i32(a,uint32(r))
if uint32(b)<=1105{goto h
}
if uint32(b+-8192)<=1645{e=b<<1+22828496
goto a
}
if uint32(b-12032)<=1245{e=b<<1+22824112
goto a
}
if uint32(b-19712)<=21148{e=b<<1+22811248
goto a
}
if uint32(b-43776)<=11427{e=b<<1+22805424
goto a
}
if uint32(b-63488)<=523{e=b<<1+22788864
goto a
}
if 230<uint32(b-65280){goto i
}
e=b<<1+22786336
a:k=int32(*_u16(a,uint32(e)))
if k!=0{goto j
}
i:if b==0{goto k
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3356,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
s=f-2
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(s)<=uint32(o-p){g=p
h=o
goto d
}
G= *_i32(a,uint32(l2)+24)
H=1
I=o-G-20
J=int32(uint32(I)>>(uint(H)%32))
if uint32(s)<uint32(J){goto l
}
K=s
m:L=K+I
t=Fn11479(m,G,H,L,21)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if t==0{l=p
n=o
goto b
}
ag= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
N=20
O=t+N
g=O+(p-ag)-N
h=O+L
d:Z=1
aa=f-Z
if aa!=Z{r=r+4
c=g
d=h
f=aa
goto g
}
l=g
n=h
b: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
e:w= *_i32(a,uint32(l2)+24)
x=1
y=i-w-20
z=int32(uint32(y)>>(uint(x)%32))
if uint32(l1)<uint32(z){goto n
}
A=l1
o:B=A+y
q=Fn11479(m,w,x,B,21)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if q==0{l=j
n=i
goto b
}
ac= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
C=20
D=q+C
E=D+(j-ac)-C
F=B+D
goto f
n:A=z
goto o
c:return
j:if uint32(k)<=127{goto p
}
if uint32(d-c)<uint32(f){goto q
}
v=c
X=d
r:Y=8
aj=k<<(uint(Y)%32)|int32(uint32(k)>>(uint(Y)%32))
*_u16(a,uint32(v))=uint16(aj)
g=v+2
h=X
goto d
h:e=b<<1+22842656
goto a
k:ad=0
*_u8(a,uint32(c))=uint8(ad)
g=c+1
h=d
goto d
l:K=J
goto m
p: *_u8(a,uint32(c))=uint8(k)
g=c+1
h=d
goto d
q:P= *_i32(a,uint32(l2)+24)
Q=1
R=d-P-20
S=int32(uint32(R)>>(uint(Q)%32))
if uint32(f)<uint32(S){goto s
}
T=f
t:U=T+R
u=Fn11479(m,P,Q,U,21)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if u==0{l=c
n=d
goto b
}
ai= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
V=20
W=u+V
v=W+(c-ai)-V
X=W+U
goto r
s:T=S
goto t
}
func Fn4916(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,D,b,n,E,F,d,o,G,e,H,I,J,K,p,L int32
var q,N,O,P,Q,R,S,r,T,s,U,V,W,c,f,X int32
var t,Y,Z,aa,ab,ac,g,u,ad,ae,v,w,af,ag,ah,ai int32
var aj,ak,al,am,i,x,an,y,z,h,ao,ap,j,A,aq,ar int32
var as,B,at,C,au,av,k int32
_,_,_=ab,ad,ar
l=0
D=m.G0
b=D-96
m.G0=b
n= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(n)+8))
if E==10{goto f
}
d=n
g:o=Fn12028(m,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if o!=0{c=o
f=l
goto c
}
e= *(*int32)(unsafe.Add(a,_consts[18]))
if e!=0{goto h
}
i:I= *(*int32)(unsafe.Add(a,_consts[19]))
c=I
f=1
c:X= *(*int32)(unsafe.Add(a,_consts[2]))
if X!=0{goto j
}
if l2|f!=1{goto b
}
aa=int32(*_u8(a,uint32(d)+8))
if aa!=7{goto k
}
g= *_i32(a,uint32(d))
u= *_i32(a,uint32(d)+8)
ad=Fn11547(m,d,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
v=u&255
if v==0{goto b
}
w= *_i32(a,uint32(d))
af= *_i32(a,uint32(w)+20)
ag= *_i32(a,uint32(af)+56)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if v!=7{goto l
}
i=g
m:x= *_i32(a,uint32(i)+20)
if x!=0{goto n
}
o:if u&65280==0{goto b
}
at= *_i32(a,uint32(g))
C=at-1
*_i32(a,uint32(g))=C
if C!=0{goto b
}
Fn13802(m,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:if f==0{k=c
goto d
}
Fn9002(m,d,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
k=c
d:m.G0=b+96
return k
f:F= *_i32(a,uint32(n))
d=F+8
goto g
a:return 0
p: *_i32(a,uint32(b)+80)=e
J=int32(*_u8(a,uint32(e)+4))
if J&64!=0{goto q
}
K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
p=262
r: *_i32(a,uint32(b)+88)=p
*_i32(a,uint32(b)+48)=l1
L= *_i32(a,uint32(l1)+4)
if L&64!=0{goto s
}
q=262
t: *_i32(a,uint32(b)+56)=q
N=Fn12020(m,0,b+80,b- -64,1,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn13803(m,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if N!=0{goto u
}
r=Fn12028(m,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if r!=0{c=r
f=l
goto c
}
s=1
U=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if U==s{goto v
}
w:W= *(*int32)(unsafe.Add(a,_consts[19]))
c=W
f=s
goto c
h:H=int32(*_u8(a,uint32(e)+20))
if H!=0{goto p
}
goto i
q:p=6
goto r
s:q=6
goto t
u:Q=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if Q==1{goto x
}
y:S= *(*int32)(unsafe.Add(a,_consts[19]))
c=S
f=1
goto c
x: *_i32(a,uint32(b)+32)=8547721
*_i32(a,uint32(b)+36)=l1+20
Fn13870(m,2,9001987,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto y
v: *_i32(a,uint32(b)+16)=8547721
*_i32(a,uint32(b)+20)=l1+20
Fn13870(m,2,8651109,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto w
j:t=0
Y=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if Y!=1{k=t
goto d
}
*_i32(a,uint32(b))=8547721
Fn13870(m,2,8646134,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k=t
goto d
k:ab=Fn11547(m,d,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
l:aj= *_i32(a,uint32(g)+20)
ak= *_i32(a,uint32(aj)+56)
al=m.T0[ak].(func(*base.Module,int32)int32)(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
i=al
goto m
n:an= *_i32(a,uint32(i)+16)
y=x
z=l
h=an
z:ao=int32(*_u8(a,uint32(i)+8))
if ao&4!=0{goto A
}
ap= *_i32(a,uint32(h)+24)
j=ap
A=h+32
B:aq=int32(*_u8(a,uint32(h)+8))
if aq==0{goto e
}
if j==0{goto e
}
ar=Fn4917(m,c,ah,j,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:B=y-1
if B!=0{y=B
z=j
h=A
goto z
}
goto o
A:j=z
A=h+16
goto B
}
func Fn6371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,H,b,o,p,I,q,r,J,e,i,K,s,L,N,j int32
var k,l,n,O,t,u,P,Q,v,R,w,S,T,U,V,x int32
var W,X,f,y,Y,c,Z,z,aa,ab,ac,ad,A,ae,af,ag int32
var g,B,ah,C,ai,aj,D,ak,E,al,F,am,an,ao,ap,d int32
var aq,G,ar,as,at int64
h=0
H=m.G0
b=H-32
m.G0=b
*_i32(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)= -1
o= *_i32(a,uint32(l0)+28)
if uint32(o-3)<=4294967293{goto i
}
q=l0+48
r=9
J=int32(*_u8(a,uint32(l0)+56))
if J!=7{goto j
}
e= *_i32(a,uint32(q))
if o==1{goto d
}
i=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K==4{goto k
}
s=2
L=Fn11526(m,i,b+8,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto d
}
j=i
k=s
l=r
n=0
f:Fn11503(m,l,k,0,n,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d= -1
b:m.G0=b+32
return d
d:t= *_i32(a,uint32(e)+24)
if t==0{goto l
}
G= *_i64(a,uint32(b)+8)
Q= *_i32(a,uint32(l0)+28)
if Q!=2{goto g
}
if 0<=G{goto g
}
v=0
Fn10898(m,v,2,8876827,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d= -1
goto b
i:p=1
Fn11502(m,p,2)
a=m.M
I=m.ExcPending
if I==0{j=h
k=h
l=p
n=0
goto f
}
a:return 0
j:j=q
k=1
l=r
n=6
goto f
k:aq= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=aq
goto d
l:u=0
Fn10898(m,u,2,8415941,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d= -1
goto b
g:if 0<G{goto m
}
w=0
n:S=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,t+w+1,l2,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
ar=int64(*_u32(a,uint32(e)+24))
Fn6521(m,b+16,ar)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l5!=0{goto o
}
p:x= *_i32(a,uint32(e)+20)
if x!=0{goto q
}
r:as= *_i64(a,uint32(b)+8)
if 0<as{goto s
}
h:ao= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=ao
ap= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=ap
d=0
goto b
m:w=2
goto n
o:V=65535
*_u16(a,uint32(l5))=uint16(V)
goto p
q:W= *_i32(a,uint32(e)+8)
X= *_i32(a,uint32(e)+16)
f=X
y=x
t:Y=int32(*_u8(a,uint32(f+8)))
if Y==0{goto c
}
c=Fn6598(m,l1,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if l5==0{goto e
}
z=int32(*_i16(a,uint32(l5)))
if z== -1{goto u
}
ac= *_i32(a,uint32(c)+16)
ad=Fn6962(m,c+20,ac)
a=m.M
if ad==z{goto e
}
A=0
Fn10898(m,A,2,8476466,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+16)
Fn11415(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g= -1
B= *_i32(a,uint32(c)+4)
if B&64!=0{d=g
goto b
}
ah= *_i32(a,uint32(c))
C=ah-1
*_i32(a,uint32(c))=C
if C!=0{d=g
goto b
}
if B&128!=0{goto v
}
Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=g
goto b
c:F=y-1
if F!=0{f=f+(32-W<<2&16)
y=F
goto t
}
goto r
e:Fn6524(m,b+16,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
D= *_i32(a,uint32(c)+4)
if D&64!=0{goto c
}
ak= *_i32(a,uint32(c))
E=ak-1
*_i32(a,uint32(c))=E
if E!=0{goto c
}
if D&128!=0{goto w
}
Fn11415(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
u:aa= *_i32(a,uint32(c)+16)
ab=Fn6962(m,c+20,aa)
a=m.M
*_u16(a,uint32(l5))=uint16(ab)
goto e
v:Fn38023(m,c)
a=m.M
d=g
goto b
w:Fn38023(m,c)
a=m.M
goto c
s:Fn6484(m,b+16,9193385,5)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
at= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,at)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto h
goto h
}
func Fn6962(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,e,af,A,d,B,b,ag,C,D,f,E,l,n,ah,ai int32
var F,g,G,aj,o,H,I,J,K,p,ak,L,al,N,h,O int32
var q,r,am,an,P,i,Q,ao,s,R,S,T,U,t,ap,V int32
var aq,W,X,u,Y,v,w,ar,Z,j,aa,ab,x,as,at,y int32
var ac,ad,z,au,ae,av,c int32
k=0
if l1<=k{d=k
goto c
}
e=k
d:af=int32(*_u8(a,uint32(l0+e)))
if af==123{d=e
goto c
}
A=e+1
if l1!=A{e=A
goto d
}
e:if l1<=0{goto f
}
D=0
if l1!=1{goto g
}
K=l0
p=D
h:ak=int32(*_u8(a,uint32(K)))
L=8
al=int32(*_u16(a,uint32((ak^int32(uint32(p&65280)>>(uint(L)%32)))<<1)+uint32(_consts[21])))
c=al^p<<(uint(L)%32)
a:return c&16383
i:if b<=0{goto j
}
W=l0+d
X=0
if b!=1{goto k
}
ad=W
z=X
l:au=int32(*_u8(a,uint32(ad)+1))
ae=8
av=int32(*_u16(a,uint32((au^int32(uint32(z&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[21])))
c=av^z<<(uint(ae)%32)
goto a
b:if l1<=0{goto m
}
N=0
if l1!=1{goto n
}
U=l0
t=N
o:ap=int32(*_u8(a,uint32(U)))
V=8
aq=int32(*_u16(a,uint32((ap^int32(uint32(t&65280)>>(uint(V)%32)))<<1)+uint32(_consts[21])))
c=aq^t<<(uint(V)%32)
goto a
p:if d^-1+l1==b{goto b
}
if b!=0{goto i
}
goto b
c:if l1==d{goto e
}
B=d+1
if l1<=B{goto b
}
b=0
q:ag=int32(*_u8(a,uint32(b+(l0+B))))
if ag==125{goto p
}
C=b+1
if d^-1+l1!=C{b=C
goto q
}
goto b
f:c=0
goto a
g:f=l0
E=l1&2147483646
l=D
r:n=1
ah=int32(*_u8(a,uint32(f+n)))
ai=int32(*_u8(a,uint32(f)))
F=65280
g=8
G=int32(*_u16(a,uint32((ai^int32(uint32(l&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[21])))
aj=int32(*_u16(a,uint32((ah^int32(uint32((G^l<<(uint(g)%32))&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[21])))
o=aj^G<<(uint(g)%32)
H=2
I=f+H
J=E-H
if J!=0{f=I
E=J
l=o
goto r
}
if l1&1==0{c=o
goto a
}
K=I
p=o
goto h
m:c=0
goto a
n:h=l0
O=l1&2147483646
q=N
s:r=1
am=int32(*_u8(a,uint32(h+r)))
an=int32(*_u8(a,uint32(h)))
P=65280
i=8
Q=int32(*_u16(a,uint32((an^int32(uint32(q&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[21])))
ao=int32(*_u16(a,uint32((am^int32(uint32((Q^q<<(uint(i)%32))&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[21])))
s=ao^Q<<(uint(i)%32)
R=2
S=h+R
T=O-R
if T!=0{h=S
O=T
q=s
goto s
}
if l1&1==0{c=s
goto a
}
U=S
t=s
goto o
j:c=0
goto a
k:u=W
Y=b&2147483646
v=X
t:w=1
ar=int32(*_u8(a,uint32(u+w)))
Z=65280
j=8
aa=int32(*_u16(a,uint32((ar^int32(uint32(v&Z)>>(uint(j)%32)))<<(uint(w)%32))+uint32(_consts[21])))
ab=2
x=u+ab
as=int32(*_u8(a,uint32(x)))
at=int32(*_u16(a,uint32((int32(uint32((aa^v<<(uint(j)%32))&Z)>>(uint(j)%32))^as)<<(uint(w)%32))+uint32(_consts[21])))
y=at^aa<<(uint(j)%32)
ac=Y-ab
if ac!=0{u=x
Y=ac
v=y
goto t
}
if b&1==0{c=y
goto a
}
ad=x
z=y
goto l
}
func Fn7592(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,Y,b,d,h,Z,aa,ab,ac,y,ad,ae,z,af,A,ag int32
var B,C,k,ah,D,t,l,ai,E,aj,F,ak,al,G,am,an int32
var ao,g,ap,aq,ar,j,as,u,v,at,H,au,av,I,aw,J int32
var ax,K,L,n,ay,N,w,o,az,O,aA,P,aB,aC,aD,aE int32
var aF,aG,Q,aH,R,aI,aJ,aK,p,aL,aM,f,c,aN,aO,aP int32
var aQ,aR,S,aS,q,aT,T,aU,aV,aW,U,aX,aY,aZ,a0,a1 int32
var a2,a3,i,e,V,W,a4,a5,a6,X,a7 int32
var r,a8,a9,s,ba,bb,bc int64
_,_,_,_,_,_,_=ac,an,at,aI,aV,aY,a2
x=0
Y=m.G0
b=Y-80
m.G0=b
if l1==x{goto d
}
d=l1
h=x
m:Z= *_i32(a,uint32(d)+8)
aa=Fn7552(m,l0,Z,b- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{i=d
e=h
goto b
}
*_i32(a,uint32(b)+40)=1
ac=27997584
r=147
y=0
ad=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if ad&4!=0{goto n
}
A= *(*int32)(unsafe.Add(a,_consts[23]))
ag= *(*int32)(unsafe.Add(a,_consts[24]))
B= *_i32(a,uint32(A+(ag|base.I32_wrap_i64(r))<<2))
if B== -1{t=y
goto e
}
C=B
o:k=C+A
a9= *_i64(a,uint32(k)+16)
if a9!=r{goto g
}
ah= *_i32(a,uint32(k)+24)
if ah!=0{goto g
}
l=k
h:if l!=0{goto p
}
E=0
Fn13870(m,1,8857045,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=E
q:Fn7547(m,b+32,F,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if h==0{goto r
}
al=int32(*_u8(a,uint32(h)+8))
if al==7{g=h
goto i
}
G=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=G
an=Fn13301(m,G,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=b+48
i:ap=int32(*_u8(a,uint32(b)+40))
if ap!=6{goto j
}
aq= *_i32(a,uint32(b)+32)
ar=int32(*_u8(a,uint32(aq)+20))
if ar!=60{goto j
}
j=0
as= *_i32(a,uint32(d)+24)
if as==j{f=d
c=j
goto c
}
u=d
v=d+24
s: *_i32(a,uint32(b)+8)=1
at=27997584
s=147
H=0
au=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if au&4!=0{goto t
}
J= *(*int32)(unsafe.Add(a,_consts[23]))
ax= *(*int32)(unsafe.Add(a,_consts[24]))
K= *_i32(a,uint32(J+(ax|base.I32_wrap_i64(s))<<2))
if K== -1{w=H
goto f
}
L=K
u:n=L+J
bb= *_i64(a,uint32(n)+16)
if bb!=s{goto k
}
ay= *_i32(a,uint32(n)+24)
if ay!=0{goto k
}
o=n
l:if o!=0{goto v
}
O=0
Fn13870(m,1,8857045,O)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
P=O
w:aB= *_i32(a,uint32(v))
Fn7547(m,b,P,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u8(a,uint32(b)+8))
if aD==6{goto x
}
y:aG=int32(*_u8(a,uint32(b)+9))
if aG==0{f=u
c=j
goto c
}
Q= *_i32(a,uint32(b))
aH= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=aH-1
f=u
c=j
c:if g==0{goto z
}
S= *_i32(a,uint32(g))
if c!=0{goto A
}
a2=Fn13301(m,S,b+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
i=f
e=g
b:V= *_i32(a,uint32(i)+24)
if V!=0{d=V
h=e
goto m
}
if e==0{goto d
}
W= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(W)+16)
Fn11631(m,a4,W,8406301,3,e)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(e)+9))
if a6==0{goto d
}
X= *_i32(a,uint32(e))
a7= *_i32(a,uint32(X))
*_i32(a,uint32(X))=a7-1
d:m.G0=b+80
return
a:return
e:l=t
goto h
n:a8=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
if uint64(r)<uint64(a8){goto B
}
C:l=0
goto h
B:ae= *(*int32)(unsafe.Add(a,_consts[23]))
z=ae+base.I32_wrap_i64(r)<<4
af=int32(*_u8(a,uint32(z)+8))
if af!=0{t=z
goto e
}
goto C
D:t=y
goto e
g:D= *_i32(a,uint32(k)+12)
if D!= -1{C=D
goto o
}
goto D
p:ai= *_i32(a,uint32(l))
F=ai
goto q
r:g=0
goto i
j:aM= *_i32(a,uint32(d)+8)
f=d
c=aM
goto c
E:f=p
c=j
goto c
f:o=w
goto l
t:ba=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
if uint64(s)<uint64(ba){goto F
}
G:o=0
goto l
F:av= *(*int32)(unsafe.Add(a,_consts[23]))
I=av+base.I32_wrap_i64(s)<<4
aw=int32(*_u8(a,uint32(I)+8))
if aw!=0{w=I
goto f
}
goto G
H:w=H
goto f
k:N= *_i32(a,uint32(n)+12)
if N!= -1{L=N
goto u
}
goto H
v:az= *_i32(a,uint32(o))
P=az
goto w
I:R=b+32
aI=Fn13677(m,R,R,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn13803(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
p= *_i32(a,uint32(v))
aL= *_i32(a,uint32(p)+24)
if aL!=0{u=p
v=p+24
goto s
}
goto E
x:aE= *_i32(a,uint32(b)+32)
aF=int32(*_u8(a,uint32(aE)+20))
if aF==60{goto I
}
goto y
z:if c==0{aR= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+24)=aR
bc= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+16)=bc
i=f
e=b+16
goto b
}
aN=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=aN
aP=Fn37997(m,c)
a=m.M
Fn11557(m,b+48,c,aP,b+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
i=f
e=b+48
goto b
A:aS=Fn37997(m,c)
a=m.M
q=Fn13251(m,S,c,aS)
a=m.M
if q!=0{goto J
}
a0=Fn37997(m,c)
a=m.M
Fn11557(m,g,c,a0,b+32)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
i=f
e=g
goto b
J:aT=int32(*_u8(a,uint32(q)+8))
if aT!=7{goto K
}
U=q
L:aX= *_i32(a,uint32(U))
aY=Fn13301(m,aX,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i=f
e=g
goto b
K:T=Fn13254(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=T
aV=Fn13301(m,T,q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
U=b+48
goto L
}
func Fn7595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aG,b,B,aH,aI,bB,h,U,i,V,aJ,bC,A,g,c,aK int32
var aL,aM,bD,d,aN,aO,W,j,X,k,Y,bE,bF,Z,aP,aQ int32
var aR,C,D,bG,bH,bI,aS,aT,aa,l,ab,n,ac,bJ,bK,ad int32
var aU,aV,aW,E,F,bL,bM,bN,aX,aY,ae,o,af,p,ag,bO int32
var bP,ah,aZ,a0,a1,G,H,bQ,bR,bS,a2,a3,ai,q,aj,r int32
var ak,bT,bU,al,a4,a5,a6,I,J,bV,bW,bX,a7,a8,am,s int32
var an,t,ao,bY,bZ,ap,a9,ba,bb,K,L,b0,b1,b2,bc,bd int32
var aq,u,ar,v,as,b3,b4,at,be,bf,bg,N,O,b5,b6,b7 int32
var bh,bi,au,w,av,x,aw,b8,b9,ax,bj,bk,bl,P,Q,ca int32
var cb,cc,bm,bn,ay,y,az,z,aA,cd,ce,aB,bo,bp,bq,R int32
var S,cf,cg,ch,aC,br,aD,ci,aE,cj,ck,bs,cl,T,bt,bu int32
var bv,aF,cm,cn,co,bw,cp,bx,by,cq,cr,cs,e,f,bz,bA int32
_,_=cj,cn
aG=int32(*_u8(a,uint32(l0)))
if aG!=0{goto p
}
q:return
p:b=l0
B=aG
k:aH=B&255-9
if int32(1)<<(uint(aH)%32)&8388627!=0{goto r
}
aI=0
s:if aI!=0{goto t
}
h=0
U=B
i= -1
u:switch U&255{case 0,10,13:goto v
default:V=i
case 9,32:goto w
case 58:goto x
}
l:aJ=1
bC=int32(*_u8(a,uint32(b+h+aJ)))
h=h+aJ
U=bC
i=V
goto u
r:aI=base.B2i32(uint32(aH)<=23)
goto s
t:bB=int32(*_u8(a,uint32(b)+1))
b=b+1
B=bB
goto k
a:bz=f+base.B2i32(e&255!=0)
bA=int32(*_u8(a,uint32(bz)))
if bA!=0{b=bz
B=bA
goto k
}
goto q
v:e=U
f=b+h
goto a
x:if i<0{goto y
}
A=i
z:g=h
c=58
A:aK=c&255
if int32(1)<<(uint(aK)%32)&9217!=0{goto B
}
aL=0
C:if aL==0{goto D
}
d=b+g
switch A-4{case 0:goto E
default:case 6:goto F
case 8:goto G
case 10:goto H
}
if l3==0{goto m
}
if A!=6{goto m
}
bc=8957663
bd=int32(*_u8(a,uint32(b)))
if bd!=0{goto I
}
bg=bc
J:N=bg
O=0
c:b5=Fn37838(m,O)
a=m.M
b6=int32(*_u8(a,uint32(N)))
b7=Fn37838(m,b6)
a=m.M
if b5-b7!=0{goto b
}
e=c
f=d
goto a
w:if 0<=i{V=i
goto l
}
V=h
goto l
y:A=h
goto z
B:aL=base.B2i32(uint32(aK)<=13)
goto C
D:aM=1
bD=int32(*_u8(a,uint32(b+g+aM)))
g=g+aM
c=bD
goto A
b:aC= *_i32(a,uint32(l4))
if aC!=0{goto K
}
aE=g
L:cj=Fn13743(m,l4,aE,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto n
}
bs= *_i32(a,uint32(l4))
cl= *_i32(a,uint32(bs)+16)
T=aE
bt=bs
bu=cl
M:if g!=0{goto N
}
O:bv= *_i32(a,uint32(l4))
*_i32(a,uint32(bv)+16)=T
aF=T+2
cm= *_i32(a,uint32(l4)+4)
if uint32(cm)<=uint32(aF){goto P
}
bx=bv
by=T
Q:cq=2573
*_u16(a,uint32(by+bx)+20)=uint16(cq)
cr= *_i32(a,uint32(l4))
*_i32(a,uint32(cr)+16)=aF
cs=int32(*_u8(a,uint32(d)))
e=cs
f=d
goto a
G:a7=8916628
a8=int32(*_u8(a,uint32(b)))
if a8!=0{goto R
}
bb=a7
S:K=bb
L=0
d:b0=Fn37838(m,L)
a=m.M
b1=int32(*_u8(a,uint32(K)))
b2=Fn37838(m,b1)
a=m.M
if b0-b2!=0{goto b
}
e=c
f=d
goto a
H:a2=8824027
a3=int32(*_u8(a,uint32(b)))
if a3!=0{goto T
}
a6=a2
U:I=a6
J=0
e:bV=Fn37838(m,J)
a=m.M
bW=int32(*_u8(a,uint32(I)))
bX=Fn37838(m,bW)
a=m.M
if bV-bX!=0{goto b
}
e=c
f=d
goto a
F:aS=8724239
aT=int32(*_u8(a,uint32(b)))
if aT!=0{goto V
}
aW=aS
W:E=aW
F=0
f:bL=Fn37838(m,F)
a=m.M
bM=int32(*_u8(a,uint32(E)))
bN=Fn37838(m,bM)
a=m.M
if bL-bN==0{e=c
f=d
goto a
}
aX=8493867
aY=int32(*_u8(a,uint32(b)))
if aY!=0{goto X
}
a1=aX
Y:G=a1
H=0
g:bQ=Fn37838(m,H)
a=m.M
bR=int32(*_u8(a,uint32(G)))
bS=Fn37838(m,bR)
a=m.M
if bQ-bS!=0{goto b
}
e=c
f=d
goto a
E:aN=8455570
aO=int32(*_u8(a,uint32(b)))
if aO!=0{goto Z
}
aR=aN
aa:C=aR
D=0
h:bG=Fn37838(m,D)
a=m.M
bH=int32(*_u8(a,uint32(C)))
bI=Fn37838(m,bH)
a=m.M
if bG-bI!=0{goto b
}
e=c
f=d
goto a
Z:W=b+1
j=aN
X=3
k=aO
ab:Y=int32(*_u8(a,uint32(j)))
if Y==0{C=j
D=k
goto h
}
if X==0{C=j
D=k
goto h
}
if k!=Y{goto ac
}
ad:Z=1
aP=j+Z
aQ=int32(*_u8(a,uint32(W)))
if aQ!=0{W=W+Z
j=aP
X=X-Z
k=aQ
goto ab
}
aR=aP
goto aa
ac:bE=Fn37838(m,k)
a=m.M
bF=Fn37838(m,Y)
a=m.M
if bE!=bF{C=j
D=k
goto h
}
goto ad
V:aa=b+1
l=aS
ab=9
n=aT
ae:ac=int32(*_u8(a,uint32(l)))
if ac==0{E=l
F=n
goto f
}
if ab==0{E=l
F=n
goto f
}
if n!=ac{goto af
}
ag:ad=1
aU=l+ad
aV=int32(*_u8(a,uint32(aa)))
if aV!=0{aa=aa+ad
l=aU
ab=ab-ad
n=aV
goto ae
}
aW=aU
goto W
af:bJ=Fn37838(m,n)
a=m.M
bK=Fn37838(m,ac)
a=m.M
if bJ!=bK{E=l
F=n
goto f
}
goto ag
X:ae=b+1
o=aX
af=9
p=aY
ah:ag=int32(*_u8(a,uint32(o)))
if ag==0{G=o
H=p
goto g
}
if af==0{G=o
H=p
goto g
}
if p!=ag{goto ai
}
aj:ah=1
aZ=o+ah
a0=int32(*_u8(a,uint32(ae)))
if a0!=0{ae=ae+ah
o=aZ
af=af-ah
p=a0
goto ah
}
a1=aZ
goto Y
ai:bO=Fn37838(m,p)
a=m.M
bP=Fn37838(m,ag)
a=m.M
if bO!=bP{G=o
H=p
goto g
}
goto aj
T:ai=b+1
q=a2
aj=13
r=a3
ak:ak=int32(*_u8(a,uint32(q)))
if ak==0{I=q
J=r
goto e
}
if aj==0{I=q
J=r
goto e
}
if r!=ak{goto al
}
am:al=1
a4=q+al
a5=int32(*_u8(a,uint32(ai)))
if a5!=0{ai=ai+al
q=a4
aj=aj-al
r=a5
goto ak
}
a6=a4
goto U
al:bT=Fn37838(m,r)
a=m.M
bU=Fn37838(m,ak)
a=m.M
if bT!=bU{I=q
J=r
goto e
}
goto am
R:am=b+1
s=a7
an=11
t=a8
an:ao=int32(*_u8(a,uint32(s)))
if ao==0{K=s
L=t
goto d
}
if an==0{K=s
L=t
goto d
}
if t!=ao{goto ao
}
ap:ap=1
a9=s+ap
ba=int32(*_u8(a,uint32(am)))
if ba!=0{am=am+ap
s=a9
an=an-ap
t=ba
goto an
}
bb=a9
goto S
ao:bY=Fn37838(m,t)
a=m.M
bZ=Fn37838(m,ao)
a=m.M
if bY!=bZ{K=s
L=t
goto d
}
goto ap
m:if l1==0{goto o
}
if A!=13{goto o
}
bh=8725754
bi=int32(*_u8(a,uint32(b)))
if bi!=0{goto aq
}
bl=bh
ar:P=bl
Q=0
i:ca=Fn37838(m,Q)
a=m.M
cb=int32(*_u8(a,uint32(P)))
cc=Fn37838(m,cb)
a=m.M
if ca-cc!=0{goto b
}
e=c
f=d
goto a
I:aq=b+1
u=bc
ar=5
v=bd
as:as=int32(*_u8(a,uint32(u)))
if as==0{N=u
O=v
goto c
}
if ar==0{N=u
O=v
goto c
}
if v!=as{goto at
}
au:at=1
be=u+at
bf=int32(*_u8(a,uint32(aq)))
if bf!=0{aq=aq+at
u=be
ar=ar-at
v=bf
goto as
}
bg=be
goto J
at:b3=Fn37838(m,v)
a=m.M
b4=Fn37838(m,as)
a=m.M
if b3!=b4{N=u
O=v
goto c
}
goto au
o:if l2==0{goto b
}
if A!=19{goto b
}
bm=8725728
bn=int32(*_u8(a,uint32(b)))
if bn!=0{goto av
}
bq=bm
aw:R=bq
S=0
j:cf=Fn37838(m,S)
a=m.M
cg=int32(*_u8(a,uint32(R)))
ch=Fn37838(m,cg)
a=m.M
if cf-ch==0{e=c
f=d
goto a
}
goto b
aq:au=b+1
w=bh
av=12
x=bi
ax:aw=int32(*_u8(a,uint32(w)))
if aw==0{P=w
Q=x
goto i
}
if av==0{P=w
Q=x
goto i
}
if x!=aw{goto ay
}
az:ax=1
bj=w+ax
bk=int32(*_u8(a,uint32(au)))
if bk!=0{au=au+ax
w=bj
av=av-ax
x=bk
goto ax
}
bl=bj
goto ar
ay:b8=Fn37838(m,x)
a=m.M
b9=Fn37838(m,aw)
a=m.M
if b8!=b9{P=w
Q=x
goto i
}
goto az
av:ay=b+1
y=bm
az=18
z=bn
aA:aA=int32(*_u8(a,uint32(y)))
if aA==0{R=y
S=z
goto j
}
if az==0{R=y
S=z
goto j
}
if z!=aA{goto aB
}
aC:aB=1
bo=y+aB
bp=int32(*_u8(a,uint32(ay)))
if bp!=0{ay=ay+aB
y=bo
az=az-aB
z=bp
goto aA
}
bq=bo
goto aw
aB:cd=Fn37838(m,z)
a=m.M
ce=Fn37838(m,aA)
a=m.M
if cd!=ce{R=y
S=z
goto j
}
goto aC
K:br= *_i32(a,uint32(aC)+16)
aD=br+g
ci= *_i32(a,uint32(l4)+4)
if uint32(aD)<uint32(ci){T=aD
bt=aC
bu=br
goto M
}
aE=aD
goto L
n:return
N:base.MemoryCopy(m,bt+bu+20,b,g)
goto O
P:cn=Fn13743(m,l4,aF,0)
a=m.M
co=m.ExcPending
if co!=0{goto n
}
bw= *_i32(a,uint32(l4))
cp= *_i32(a,uint32(bw)+16)
bx=bw
by=cp
goto Q
}
func Fn7793(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,Q,b,R,q,S,f,T,r,U,V,g,W,s,X,Y int32
var h,Z,t,aa,ab,i,j,u,v,w,x,ac,ad,ae,af,ag int32
var ah,c,y,ai,z,A,B,C,D,aj,ak,al,k,E,am,F int32
var G,an,ao,e,ap,d,aq,ar,as,l,at,au,av,n,H,aw int32
var ax,ay,o,I,az,aA,J,K,L,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,N,O,P int64
_,_,_,_=au,ax,aC,aF
p=0
Q=m.G0
b=Q-80
m.G0=b
R= *_i32(a,uint32(l0)+28)
if R!=4{goto e
}
f=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==4{goto f
}
r=1
U=Fn11526(m,f,b+32,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{i=f
j=r
goto c
}
g:g=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==4{goto h
}
s=2
X=Fn11526(m,g,b+24,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{i=g
j=s
goto c
}
i:h=l0+80
Z=int32(*_u8(a,uint32(l0)+88))
if Z==4{goto j
}
t=3
aa=Fn11526(m,h,b+16,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
i=h
j=t
c:u=i
v=j
w=9
k:x=0
Fn11503(m,w,v,x,x,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+80
return
d:N= *_i64(a,uint32(b)+32)
if uint64(N-4)<18446744073709551613{goto l
}
O= *_i64(a,uint32(b)+24)
if 11<=O&-24577{goto m
}
af= *_i32(a,uint32(b)+16)
ag=Fn14017(m,base.I32_wrap_i64(N),base.I32_wrap_i64(O),af,b+40)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto n
}
F=l0+96
G=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u8(a,uint32(l0)+104))
if ao==10{goto o
}
d=F
p:Fn13804(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=G
l=d
q:at= *(*int32)(unsafe.Add(a,_consts[26]))
au=Fn11547(m,b+48,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
n= *_i32(a,uint32(b)+48)
H=b- -64
aw= *(*int32)(unsafe.Add(a,_consts[26]))
ax=Fn11547(m,H,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
o= *_i32(a,uint32(b)+64)
I=32
az= *_i32(a,uint32(b)+40)
*_i32(a,uint32(n-I))=az
aA= *_i32(a,uint32(b)+44)
J=28
K= *_i32(a,uint32(b)+32)
*_i32(a,uint32(n-J))=K
L=24
P=4294967296
*_i64(a,uint32(n-L))=P
*_i32(a,uint32(o-I))=aA
*_i32(a,uint32(o-J))=K
*_i64(a,uint32(o-L))=P
aB= *_i32(a,uint32(l))
aC=Fn13303(m,aB,0,b+48)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l))
aF=Fn13303(m,aE,1,H)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
e:q=4
Fn11502(m,q,q)
a=m.M
S=m.ExcPending
if S==0{u=p
v=p
w=1
goto k
}
a:return
f:aH= *_i64(a,uint32(f))
*_i64(a,uint32(b)+32)=aH
goto g
h:aI= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=aI
goto i
j:aJ= *_i64(a,uint32(h))
*_i64(a,uint32(b)+16)=aJ
goto d
l:Fn11511(m,1,9195212,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
m:Fn11511(m,2,9268421,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
n:c= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[27]))=c
if c<= -10001{goto r
}
A= *(*int32)(unsafe.Add(a,_consts[28]))
if A==0{goto s
}
C=A
t:if uint32(c)<=76{goto u
}
D=0
v:aj=int32(*_u16(a,uint32(D<<1)+uint32(_consts[29])))
ak= *_i32(a,uint32(C)+20)
al=Fn37851(m,aj+26781896,ak)
a=m.M
k=al
w: *_i32(a,uint32(b))=c
if k!=0{goto x
}
E=9844351
y: *_i32(a,uint32(b)+4)=E
Fn10898(m,0,2,8631631,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:y= -10000-c-1
if uint32(y)<=3{goto z
}
z=8646096
A:k=z
goto w
z:ai= *_i32(a,uint32(y<<2)+uint32(_consts[30]))
z=ai
goto A
s:B=28255024
*(*int32)(unsafe.Add(a,_consts[28]))=B
C=B
goto t
u:D=c
goto v
x:E=k
goto y
B:ar=Fn11622(m,e,G)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar== -1{goto b
}
l=e+8
goto q
o:e= *_i32(a,uint32(F))
ap= *_i32(a,uint32(e)+24)
if ap!=0{goto B
}
d=e+8
goto p
}
func Fn8252(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aH,aI,b,aJ,w,aK,K,l,x,aL,L,aM,aN,N,n,O int32
var aO,h,i,P,aP,y,Q,R,aQ,S,aR,T,U,V,o,W int32
var p,X,Y,Z,aa,ab,ac,c,d,ad,ae,af,ag,ah,ai,aj int32
var ak,al,f,aS,am,aT,an,k,ao,e,aU,z,ap,aV,A,aW int32
var aX,aY,q,aZ,a0,aq,r,a1,B,a2,ar,a3,as,at,au,av int32
var a4,C,aw,j,ax,a5,ay,D,az,a6,g,E,a7,aA,F,aB int32
var s,t,aC,a8,a9,aD,G,aE,H,u,ba,v,bb,aF int32
var I,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,aG,bm,bn,J,bo int64
_=bm
aH= *_i32(a,uint32(l0)+24)
aI= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(aH-int32(uint32(aI^-1)>>30)&1)<<4+72)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
I=0
*_i64(a,uint32(b)+16)=I
*_i64(a,uint32(b)+8)=I
*_i64(a,uint32(b))=I
w=b+24
Fn13598(m,w,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
K=0
*_i32(a,uint32(w)+24)=K
l= *_i32(a,uint32(l0)+24)
if l==K{goto b
}
x=b+56
aL=int32(*_u8(a,uint32(l0)+19))
if aL&2==0{goto e
}
L= *_i32(a,uint32(l0)+216)
if L==0{goto e
}
aM= *(*int32)(unsafe.Add(a,_consts[31]))
aN= *_i32(a,uint32(aM+L))
N=aN
k:n= *_i32(a,uint32(N))
O=n+l<<4
aO=int32(*_u8(a,uint32(l0)))
if aO!=1{goto l
}
V=l&3
if V!=0{goto m
}
ab=x
ac=n
n:if uint32((l-1)&268435455)<3{goto b
}
c=ab
d=ac
o:be= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=be
bf= *_i64(a,uint32(d))
*_i64(a,uint32(c))=bf
ad=24
bg= *_i64(a,uint32(d+ad))
*_i64(a,uint32(c+ad))=bg
ae=16
bh= *_i64(a,uint32(d+ae))
*_i64(a,uint32(c+ae))=bh
af=40
bi= *_i64(a,uint32(d+af))
*_i64(a,uint32(c+af))=bi
ag=32
bj= *_i64(a,uint32(d+ag))
*_i64(a,uint32(c+ag))=bj
ah=48
bk= *_i64(a,uint32(d+ah))
*_i64(a,uint32(c+ah))=bk
ai=56
bl= *_i64(a,uint32(d+ai))
*_i64(a,uint32(c+ai))=bl
aj= -64
ak=d-aj
if ak!=O{c=c-aj
d=ak
goto o
}
b: *_i64(a,uint32(b)+8)=0
if l1!=0{goto p
}
B=Fn11435(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ar=0
*_i32(a,uint32(B)+8)=ar
*_i64(a,uint32(B))=0
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=B
f:as= *(*int32)(unsafe.Add(a,_consts[32]))
at= *(*int32)(unsafe.Add(a,_consts[33]))
au= *(*int32)(unsafe.Add(a,_consts[34]))
if au==l0{goto q
}
if l0!=at{goto r
}
av=4
s:a4= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=av|a4
r:if l0==as{goto g
}
C=0
aw= *_i32(a,uint32(l0)+8)
if aw==C{D=C
goto h
}
j=aw
t:if j==au{goto u
}
if j!=at{goto v
}
ax=4
w:a5= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ax|a5
v:if j==as{D=j
goto h
}
ay= *_i32(a,uint32(j)+8)
if ay!=0{j=ay
goto t
}
D=0
h:az=l0+48
a6= *(*int32)(unsafe.Add(a,_consts[35]))
g= *_i32(a,uint32(a6)+304)
aG= *_i64(a,uint32(g)+8)
if aG==0{goto x
}
J=aG
y:E= *_i32(a,uint32(az)+16)
a7= *_i32(a,uint32(az)+12)
aA= *_i32(a,uint32(E+(a7|base.I32_wrap_i64(J))<<2))
if aA== -1{goto z
}
F=aA+E
aB= *_i32(a,uint32(F)+24)
if aB==g{H=F
goto i
}
s=F
t=aB
A:bo= *_i64(a,uint32(s)+16)
if bo!=J{goto c
}
if t==0{goto c
}
aC= *_i32(a,uint32(t)+16)
a8= *_i32(a,uint32(g)+16)
if aC!=a8{goto c
}
a9=Fn37983(m,t+20,g+20,aC)
a=m.M
if a9==0{H=s
goto i
}
c:aD= *_i32(a,uint32(s)+12)
if aD== -1{goto B
}
G=aD+E
aE= *_i32(a,uint32(G)+24)
if aE!=g{s=G
t=aE
goto A
}
H=G
i:u=H
j:if u!=0{goto C
}
v=C
D: *_i32(a,uint32(b)+16)=v
bb= *_i32(a,uint32(v)+12)
if bb!=D{goto E
}
aF=0
F: *_i32(a,uint32(b)+16)=aF
g:return w
a:return 0
e:N=l0+32
goto k
l:h=x
i=n
G:P=4
aP= *_i32(a,uint32(i+P))
y= *_i32(a,uint32(i))
Q=8
R= *_i32(a,uint32(i+Q))
*_i32(a,uint32(h+Q))=R
*_i32(a,uint32(h+P))=aP
*_i32(a,uint32(h))=y
if R&65280!=0{goto H
}
I:S=12
aR= *_i32(a,uint32(i+S))
*_i32(a,uint32(h+S))=aR
T=16
U=i+T
if U!=O{h=h+T
i=U
goto G
}
goto b
H:aQ= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aQ+1
goto I
m:o=x
W=V
p=n
J:bc= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=bc
bd= *_i64(a,uint32(p))
*_i64(a,uint32(o))=bd
X=16
Y=o+X
Z=p+X
aa=W-1
if aa!=0{o=Y
W=aa
p=Z
goto J
}
ab=Y
ac=Z
goto n
d:a3= *_i32(a,uint32(l1-12))
*_i32(a,uint32(b)+12)=a3
goto f
K: *_i32(a,uint32(b)+4)=0
goto d
p:al=l1-24
if l2!=0{goto L
}
aq= *_i32(a,uint32(al))
*_i32(a,uint32(b))=aq
r= *_i32(a,uint32(aq))
*_i32(a,uint32(b)+4)=r
if r==0{goto d
}
a1= *_i32(a,uint32(r)+20)
*_i32(a,uint32(r)+20)=a1+1
goto d
L:f=Fn11435(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i64(a,uint32(f))=0
am=0
*_i32(a,uint32(f)+8)=am
*_i32(a,uint32(b))=f
aT= *_i32(a,uint32(al))
an= *_i32(a,uint32(aT))
if an==am{goto K
}
k=an
M:ao= *_i32(a,uint32(k)+4)
e=Fn11436(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(e)+4)=0
z= *_i32(a,uint32(f)+4)
*_i32(a,uint32(e))=z
ap= *_i32(a,uint32(k)+16)
aV= *_i32(a,uint32(k)+12)
A= *_i32(a,uint32(k)+8)
*_i32(a,uint32(e)+8)=A
*_i32(a,uint32(e)+12)=aV
*_i32(a,uint32(e)+16)=ap
if ap&65280!=0{goto N
}
O: *_i32(a,uint32(e)+20)=1
if z!=0{goto P
}
*_i32(a,uint32(f))=e
Q: *_i32(a,uint32(f)+4)=e
aX= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=aX+1
if ao!=0{k=ao
goto M
}
aY= *_i32(a,uint32(b))
q= *_i32(a,uint32(aY))
*_i32(a,uint32(b)+4)=q
if q!=0{goto R
}
S:a0= *_i32(a,uint32(l1-12))
*_i32(a,uint32(b)+12)=a0
if l0!=0{goto f
}
goto g
N:aW= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aW+1
goto O
P: *_i32(a,uint32(z)+4)=e
goto Q
R:aZ= *_i32(a,uint32(q)+20)
*_i32(a,uint32(q)+20)=aZ+1
goto S
q:av=6
goto s
u:ax=6
goto w
x:bm=Fn13772(m,g)
a=m.M
bn= *_i64(a,uint32(g)+8)
J=bn
goto y
z:u=0
goto j
B:u=0
goto j
C:ba= *_i32(a,uint32(u))
v=ba
goto D
E:aF=v
goto F
}
func Fn8585(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var V,W,c,d,X,Y,y,f,Z,z,aa,ab,A,B,ac,C int32
var b,ad,e,D,g,h,ae,af,l,ag,E,n,o,p,F,G int32
var H,q,I,r,ah,ai,aj,ak,J,K,al,L,i,am,N,an int32
var ao,j,k,ap,aq,s,ar,O,t,u,v,P,Q,R,w,S int32
var x,as,at,T,U int32
var au,av,aw,ax,ay,az int64
var aA,aB,aC,aD float64
V=int32(*_u8(a,uint32(l2)+8))
if V!=7{goto k
}
c= *_i32(a,uint32(l2))
d= *_i32(a,uint32(c)+20)
X=int32(*_u8(a,uint32(l1)+8))
switch X-4{case 0:goto l
default:case 2:goto m
}
if d==0{goto c
}
ac= *_i32(a,uint32(c)+16)
C=d
b=ac
n:ad=int32(*_u8(a,uint32(c)+8))
e=int32(*_u8(a,uint32(b)+8))
if e==0{goto a
}
D=int32(*_u8(a,uint32(l1)+8))
if D!=4{goto o
}
if e==4{goto p
}
if e==5{goto q
}
g:aj=Fn13685(m,l1,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
if aj==0{goto b
}
a:if ad&4!=0{goto r
}
J=32
s:K=C-1
if K!=0{C=K
b=b+J
goto n
}
c: *_i32(a,uint32(l0)+8)=2
return
k:Fn11508(m,2,6,l2)
a=m.M
W=m.ExcPending
if W==0{return
}
d:return
f: *_i32(a,uint32(l0)+8)=3
return
m:if d==0{goto c
}
al= *_i32(a,uint32(c)+16)
L=d
i=al
t:am=int32(*_u8(a,uint32(c)+8))
N=int32(*_u8(a,uint32(i)+8))
if N!=6{goto u
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(i))
if j==k{goto f
}
ap=int32(*_i8(a,uint32(j)+20))
if ap<=57{goto v
}
w:s= *_i32(a,uint32(j)+16)
ar= *_i32(a,uint32(k)+16)
if s!=ar{goto e
}
O=20
t=0
if s==t{x=t
goto i
}
u=j+O
v=k+O
P=s
x:Q=int32(*_u8(a,uint32(u)))
R=int32(*_u8(a,uint32(v)))
if Q==R{goto y
}
x=Q-R
i:if x!=0{goto e
}
goto f
l:if d==0{goto c
}
Y= *_i32(a,uint32(c)+16)
y=d
f=Y
z:Z=int32(*_u8(a,uint32(c)+8))
z=int32(*_u8(a,uint32(f)+8))
if z!=4{goto A
}
au= *_i64(a,uint32(l1))
av= *_i64(a,uint32(f))
if au!=av{goto h
}
B: *_i32(a,uint32(l0)+8)=3
return
h:if Z&4!=0{goto C
}
A=32
D:B=y-1
if B!=0{y=B
f=f+A
goto z
}
goto c
A:if z==0{goto h
}
aa=Fn13685(m,l1,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
if aa==0{goto B
}
goto h
C:A=16
goto D
E: *_i32(a,uint32(l0)+8)=3
return
b:goto E
F:aC= *_f64(a,uint32(l1))
aD= *_f64(a,uint32(b))
if base.F64_ne(aC,aD)!=0{goto a
}
goto b
p:ay= *_i64(a,uint32(l1))
az= *_i64(a,uint32(b))
if ay!=az{goto a
}
goto b
q:aB= *_f64(a,uint32(b))
ax= *_i64(a,uint32(l1))
if base.F64_eq(aB,base.F64_convert_i64_s(ax))!=0{goto b
}
goto a
G:if e!=6{goto g
}
g= *_i32(a,uint32(l1))
h= *_i32(a,uint32(b))
if g==h{goto b
}
ae=int32(*_i8(a,uint32(g)+20))
if ae<=57{goto H
}
I:l= *_i32(a,uint32(g)+16)
ag= *_i32(a,uint32(h)+16)
if l!=ag{goto a
}
E=20
n=0
if l==n{r=n
goto j
}
o=g+E
p=h+E
F=l
J:G=int32(*_u8(a,uint32(o)))
H=int32(*_u8(a,uint32(p)))
if G==H{goto K
}
r=G-H
j:if r!=0{goto a
}
goto b
L:if e==5{goto F
}
if e!=4{goto g
}
aA= *_f64(a,uint32(l1))
aw= *_i64(a,uint32(b))
if base.F64_ne(aA,base.F64_convert_i64_s(aw))!=0{goto a
}
goto b
o:switch D-5{case 0:goto L
case 1:goto G
default:goto g
}
M:ah=Fn13716(m,g,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto d
}
if ah==0{goto a
}
goto b
H:af=int32(*_i8(a,uint32(h)+20))
if af<58{goto M
}
goto I
K:q=1
I=F-q
if I!=0{o=o+q
p=p+q
F=I
goto J
}
r=n
goto j
r:J=16
goto s
e:if am&4!=0{goto N
}
T=32
O:U=L-1
if U!=0{L=U
i=i+T
goto t
}
goto c
u:if N==0{goto e
}
an=Fn13685(m,l1,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
if an==0{goto f
}
goto e
P:as=Fn13716(m,j,k)
a=m.M
at=m.ExcPending
if at!=0{goto d
}
if as!=0{goto f
}
goto e
v:aq=int32(*_i8(a,uint32(k)+20))
if aq<58{goto P
}
goto w
y:w=1
S=P-w
if S!=0{u=u+w
v=v+w
P=S
goto x
}
x=t
goto i
N:T=16
goto O
}
func Fn8631(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,aq,ar,as,b,C,D,E,F,r,s,at,au,G,av,g int32
var t,aw,H,I,ax,J,K,ay,az,aA,L,c,aB,N,aC,aD int32
var aE,u,O,aF,P,k,Q,d,aG,aH,e,R,S,aI,T,aJ int32
var U,f,V,v,W,aK,X,w,aL,Y,x,Z,l,n,aa,aM int32
var aN,ab,y,ac,z,o,aO,aP,ad,aQ,aR,ae,aS,aT,aU,aV int32
var A,af,aW,i,ag,aX,aY,ah,aZ,ai,a0,aj,ak,p,a1,al int32
var B,q,a2,a3,am,a4,a5,an,a6,a7,a8,a9,ao int32
var ba,h,ap,bb,bc,bd int64
_,_=aU,a8
j=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto k
}
as=m.G0
b=as-48
m.G0=b
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+44)=C
switch l2{case 0:goto l
case 1:F=8869200
r=6627
s=j
goto m
default:}
D=1
E=0
n:F=9510954
r=E
s=D
m: *_i32(a,uint32(b)+28)=28000840
*_i32(a,uint32(b)+24)=28000792
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+40
at=Fn11538(m,C,F,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at== -1{goto d
}
G= *_i32(a,uint32(b)+44)
if G!=0{goto o
}
p:aC=Fn13254(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aC
aE= *_i32(a,uint32(b)+40)
u= *_i32(a,uint32(aE))
O= *_i32(a,uint32(u)+20)
if O==0{goto d
}
aF= *_i32(a,uint32(u)+16)
P=j
k=j
Q=O
d=aF
q:aG=int32(*_u8(a,uint32(u)+8))
if aG&4!=0{goto r
}
aH= *_i32(a,uint32(d)+24)
ba= *_i64(a,uint32(d)+16)
e=aH
R=k
h=ba
S=d+32
s:aI=int32(*_u8(a,uint32(d)+8))
switch aI{case 0:goto c
default:f=d
case 10:goto t
}
u:V= *_i32(a,uint32(b)+44)
if e!=0{goto v
}
if 2<=uint32(V){goto w
}
x:a5=int32(*_u8(a,uint32(f)+9))
if a5!=0{goto y
}
z:a7= *_i32(a,uint32(l1))
a8=Fn13300(m,a7,h,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
c:ao=Q-1
if ao!=0{P=e
k=R
Q=ao
d=S
goto q
}
d:m.G0=b+48
return
k:base.Wasm_trap_unreachable()
for{}
l:D=j
E=6628
goto n
b:return
o:av= *_i32(a,uint32(b)+40)
g=av
t=0
A:aw=int32(*_u8(a,uint32(g+8)))
if aw!=7{goto B
}
N=t+1
if G!=N{g=g+16
t=N
goto A
}
goto p
B:H=int32(*_u8(a,uint32(g)+8))
if H==10{goto C
}
J=g
K=H
D:switch K&255-2{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
case 4:goto I
case 5:goto J
case 6:goto K
case 7:goto L
case 8,9,13,15:goto M
case 10:goto N
case 11:goto O
case 12:goto P
case 14:goto Q
case 16:goto R
case 17:goto S
default:L=8793884
}
T:c=L
a: *_i32(a,uint32(b))=c
Fn11510(m,t+1,8752040,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto d
R:L=8787396
goto T
F:c=8879606
goto a
E:c=8905609
goto a
M:base.Wasm_trap_unreachable()
for{}
S:c=8524527
goto a
Q:c=9023364
goto a
P:c=9017202
goto a
J:c=8423666
goto a
O:c=8952703
goto a
N:c=8952984
goto a
L:c=8987399
goto a
I:c=8850815
goto a
H:c=8524692
goto a
G:c=8482294
goto a
K:ay= *_i32(a,uint32(J))
az= *_i32(a,uint32(ay)+16)
aA= *_i32(a,uint32(az)+4)
c=aA+20
goto a
C:I= *_i32(a,uint32(g))
ax=int32(*_u8(a,uint32(I)+16))
J=I+8
K=ax
goto D
r:e=P
R=k+1
h=base.I64_extend_i32_u(k)
S=d+16
goto s
t:T= *_i32(a,uint32(d))
aJ= *_i32(a,uint32(T))
if aJ==1{goto U
}
U=d
V:f=U
goto u
U:U=T+8
goto V
v:if 2<=uint32(V){goto W
}
X:aR=int32(*_u8(a,uint32(f)+9))
if aR!=0{goto Y
}
Z:aT= *_i32(a,uint32(l1))
aU=Fn13285(m,aT,e,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
goto c
W:v=16
W=1
aa:aK= *_i32(a,uint32(b)+40)
X= *_i32(a,uint32(aK+v))
w= *_i32(a,uint32(X)+16)
aL= *_i32(a,uint32(X)+12)
ap= *_i64(a,uint32(e)+8)
Y= *_i32(a,uint32(w+(aL|base.I32_wrap_i64(ap))<<2))
if Y== -1{goto ab
}
x=Y+w
Z= *_i32(a,uint32(x)+24)
if Z==e{z=x
goto g
}
l=x
n=Z
ac:bb= *_i64(a,uint32(l)+16)
if bb!=ap{goto e
}
if n==0{goto e
}
aa= *_i32(a,uint32(n)+16)
aM= *_i32(a,uint32(e)+16)
if aa!=aM{goto e
}
aN=Fn37983(m,n+20,e+20,aa)
a=m.M
if aN==0{z=l
goto g
}
e:ab= *_i32(a,uint32(l)+12)
if ab== -1{goto ad
}
y=ab+w
ac= *_i32(a,uint32(y)+24)
if ac!=e{l=y
n=ac
goto ac
}
z=y
g:o=z
h:if o==0{goto c
}
if s==0{goto ae
}
af:ad=W+1
aQ= *_i32(a,uint32(b)+44)
if uint32(ad)<uint32(aQ){v=v+16
W=ad
goto aa
}
goto X
ab:o=0
goto h
ad:o=0
goto h
ae:aO=m.T0[r].(func(*base.Module,int32,int32)int32)(m,f,o)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if aO!=0{goto c
}
goto af
Y:ae= *_i32(a,uint32(f))
aS= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=aS+1
goto Z
w:A=16
af=1
ag:aW= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(aW+A))
ag=0
aX=int32(*_u8(a,uint32(i)+8))
if aX&4!=0{goto ah
}
ai= *_i32(a,uint32(i)+16)
a0= *_i32(a,uint32(i)+12)
aj= *_i32(a,uint32(ai+(a0|base.I32_wrap_i64(h))<<2))
if aj== -1{B=ag
goto f
}
ak=aj
ai:p=ak+ai
bd= *_i64(a,uint32(p)+16)
if bd!=h{goto i
}
a1= *_i32(a,uint32(p)+24)
if a1!=0{goto i
}
q=p
j:if q==0{goto c
}
if s==0{goto aj
}
ak:am=af+1
a4= *_i32(a,uint32(b)+44)
if uint32(am)<uint32(a4){A=A+16
af=am
goto ag
}
goto x
f:q=B
goto j
ah:bc=int64(*_u32(a,uint32(i)+20))
if uint64(h)<uint64(bc){goto al
}
am:q=0
goto j
al:aY= *_i32(a,uint32(i)+16)
ah=aY+base.I32_wrap_i64(h)<<4
aZ=int32(*_u8(a,uint32(ah)+8))
if aZ!=0{B=ah
goto f
}
goto am
an:B=ag
goto f
i:al= *_i32(a,uint32(p)+12)
if al!= -1{ak=al
goto ai
}
goto an
aj:a2=m.T0[r].(func(*base.Module,int32,int32)int32)(m,f,q)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{goto c
}
goto ak
y:an= *_i32(a,uint32(f))
a6= *_i32(a,uint32(an))
*_i32(a,uint32(an))=a6+1
goto z
}
func Fn9355(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,W,b,X,w,Y,p,Z,aa,x,y,ab,q,r,ac,ad int32
var z,A,ae,B,C,D,E,F,G,af,s,g,ag,H,k,e int32
var f,ah,l,I,ai,J,K,L,t,N,aj,u,O,P,Q,c int32
var ak,d,al,am,an,ao,ap,aq,ar,R,n,S,as,at,T,U int32
var h,v,i,j,au,V,av int32
o=0
W=m.G0
b=W-256
m.G0=b
X= *_i32(a,uint32(l0)+28)
if X!=2{goto e
}
p=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==6{goto f
}
x=1
y=Fn11520(m,p,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if y==0{B=p
C=x
goto g
}
q=y
h:r=l0- -64
ac=int32(*_u8(a,uint32(l0)+72))
if ac==6{goto i
}
z=2
A=Fn11520(m,r,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if A!=0{s=A
goto d
}
B=r
C=z
g:D=B
E=4
F=C
G=9
j:Fn11503(m,G,F,0,E,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:m.G0=b+256
return
d:g= *_i32(a,uint32(s)+16)
if g==0{goto k
}
H=20
k=s+H
e=q+H
f= *_i32(a,uint32(q)+16)
if g==1{goto l
}
base.MemoryFill(m,b,int32(0),int32(256))
L=g&7
if L!=0{goto m
}
Q=k
n:if 8<=uint32(g){goto o
}
p:if f==0{goto q
}
n=e
S=f
r:as=int32(*_u8(a,uint32(n)))
at=int32(*_u8(a,uint32(b+as)))
if at!=0{h=n
goto b
}
T=1
U=S-T
if U!=0{n=n+T
S=U
goto r
}
s:h=e+f
b:v=h-e
if uint32(v)<uint32(f){goto t
}
*_i32(a,uint32(l1)+8)=2
goto c
e:w=2
Fn11502(m,w,w)
a=m.M
Y=m.ExcPending
if Y==0{D=o
E=o
F=o
G=1
goto j
}
a:return
f:aa= *_i32(a,uint32(p))
q=aa
goto h
i:ad= *_i32(a,uint32(r))
s=ad
goto d
k:Fn11511(m,2,8847737,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
l:if f==0{goto u
}
ah=int32(*_u8(a,uint32(k)))
l=e
I=f
v:ai=int32(*_u8(a,uint32(l)))
if ai==ah{h=l
goto b
}
J=1
K=I-J
if K!=0{l=l+J
I=K
goto v
}
goto s
u:h=e
goto b
m:t=k
N=L
w:aj=int32(*_u8(a,uint32(t)))
u=1
*_u8(a,uint32(b+aj))=uint8(u)
O=t+u
P=N-u
if P!=0{t=O
N=P
goto w
}
Q=O
goto n
o:c=Q
x:ak=int32(*_u8(a,uint32(c)))
d=1
*_u8(a,uint32(b+ak))=uint8(d)
al=int32(*_u8(a,uint32(c+d)))
*_u8(a,uint32(b+al))=uint8(d)
am=int32(*_u8(a,uint32(c+2)))
*_u8(a,uint32(b+am))=uint8(d)
an=int32(*_u8(a,uint32(c+3)))
*_u8(a,uint32(b+an))=uint8(d)
ao=int32(*_u8(a,uint32(c+4)))
*_u8(a,uint32(b+ao))=uint8(d)
ap=int32(*_u8(a,uint32(c+5)))
*_u8(a,uint32(b+ap))=uint8(d)
aq=int32(*_u8(a,uint32(c+6)))
*_u8(a,uint32(b+aq))=uint8(d)
ar=int32(*_u8(a,uint32(c+7)))
*_u8(a,uint32(b+ar))=uint8(d)
R=c+8
if R!=g+k{c=R
goto x
}
goto p
q:h=e
goto b
t:i=f-v
j=Fn11462(m,(i+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
V=j+20
if i!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
av=0
*_u8(a,uint32(i+V))=uint8(av)
goto c
y:base.MemoryCopy(m,V,v+e,i)
goto z
}
func Fn9426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,C,b,D,k,l,i,n,E,F,G,o,H,d,I,J int32
var K,L,N,O,P,Q,R,S,p,q,r,j,e,T,s,t int32
var u,U,V,W,X,Y,Z,v,aa,f,w,ab,ac,ad,x,ae int32
var c,y,af,ag,ah,z,ai,A,aj,ak,al,am,an,ao,g int32
var ap,aq,B int64
h=0
C=m.G0
b=C-112
m.G0=b
D=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
if D!=0{g=h
goto c
}
k= *_i32(a,uint32(l0)+100)
l=128
*_i32(a,uint32(l0)+100)=k|l
*_i32(a,uint32(b)+12)=0
i=l1+8
n=k&l
E=Fn9427(m,l0,i,b+12,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto e
}
d=Fn11437(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=6
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
J=0
*_u8(a,uint32(d)+26)=uint8(J)
K= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(d)+20)=K
L=int32(*(*uint16)(unsafe.Add(a,_consts[38])))
*_u16(a,uint32(d)+24)=uint16(L)
*_i32(a,uint32(b)+104)=262
*_i32(a,uint32(b)+96)=d
N= *(*int32)(unsafe.Add(a,_consts[39]))
O=Fn13502(m,l2,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+24)=265
*_i32(a,uint32(b)+16)=O
Q= *(*int32)(unsafe.Add(a,_consts[39]))
R=Fn13502(m,l3,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+40)=265
*_i32(a,uint32(b)+32)=R
if l4!=0{goto f
}
q=l3
r=1
g:j=0
e=Fn11437(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
s=0
*_i32(a,uint32(e)+24)=s
*_i32(a,uint32(e)+16)=r
*_i32(a,uint32(e)+12)=s
*_i32(a,uint32(e)+8)=q
*_i64(a,uint32(e))=111669149697
*_i32(a,uint32(b)+56)=778
*_i32(a,uint32(b)+48)=e
t=2
if l5&t!=0{goto h
}
u=t
i: *_i32(a,uint32(b)+72)=u
U=Fn12020(m,i,b+96,b+80,4,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13803(m,b+96)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
switch U+1{case 0:goto j
case 1:goto k
default:f=j
}
d:w=b+48
if l4!=0{goto l
}
m:ad= *_i32(a,uint32(l2))
if ad!=0{goto n
}
o:c= *_i32(a,uint32(b)+12)
if c==0{goto b
}
y= *_i32(a,uint32(i))
af= *_i32(a,uint32(y)+16)
ag= *_i32(a,uint32(c)+16)
Fn11632(m,af,y,c+20,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
z= *_i32(a,uint32(c)+4)
if z&64!=0{goto b
}
ai= *_i32(a,uint32(c))
A=ai-1
*_i32(a,uint32(c))=A
if A!=0{goto b
}
if z&128!=0{goto p
}
Fn11415(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:Fn13803(m,b- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn13803(m,w)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13803(m,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn13803(m,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=ao&-129|n
g=f
c:m.G0=b+112
return g
a:return 0
e:G= *_i32(a,uint32(l2))
if G==0{g=h
goto c
}
o=0
Fn10898(m,o,2,8986701,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
g=h
goto c
f:p= *_i32(a,uint32(l4))
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(p)
q=p
r=4
goto g
h:u=3
goto i
j:v=0
Fn10898(m,v,2,8720904,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=j
goto d
k:X=int32(*_u8(a,uint32(b)+88))
if X==0{f=j
goto d
}
Fn13640(m,b+80)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+80)
f=Z
goto d
l:ab=int32(*_u8(a,uint32(b)+56))
if ab==4{goto q
}
aq=Fn13641(m,w,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
B=aq
r: *_u32(a,uint32(l4))=uint32(B)
goto m
q:ap= *_i64(a,uint32(b)+48)
B=ap
goto r
n:x=0
Fn10898(m,x,2,8986701,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto o
p:Fn38023(m,c)
a=m.M
goto b
}
func Fn9784(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,aa,ab,ac,ad,g,ae,af,l,ag,p,A,h,ah,j,d int32
var H,q,ai,I,r,aj,J,K,s,ak,L,al,b,am,an,ao int32
var ap,aq,ar,as,N,at,au,av,n,aw,B,O,C,i,ax,k int32
var e,P,t,ay,Q,u,az,R,S,v,aA,T,aB,c,aC,aD int32
var aE,aF,aG,U,aH,aI,aJ,D,w,aK,V,x,W,X,o,aL int32
var E,aM,F,y,aN,Y,z,G,f,aO int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto h
}
ab=m.G0
m.G0=ab-32
if uint32(l2)<=uint32(l1){goto i
}
ad=int32(*_u8(a,uint32(l1)))
if ad!=91{goto j
}
X=l1+1
o=Fn9782(m,l0,X,l2,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
if o==0{goto k
}
E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+16)=X
if uint32(l2)<=uint32(o){G=l2
goto e
}
aM=int32(*_u8(a,uint32(o)))
if aM!=58{goto l
}
F=o+1
if uint32(l2)<=uint32(F){z=l2
goto f
}
y=F
m:aN=int32(*_u8(a,uint32(y)))
if 9<uint32((aN-48)&255){goto n
}
Y=y+1
if Y!=l2{y=Y
goto m
}
z=l2
f: *_i32(a,uint32(E)+44)=z
*_i32(a,uint32(E)+40)=F
f=z
c:aO=m.G0
m.G0=aO+32
return f
h:base.Wasm_trap_unreachable()
for{}
i:ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+20)=l2
f=l2
goto c
e:f=G
goto c
j:g=l1
o:if uint32(l2)<=uint32(g){goto p
}
as=int32(*_u8(a,uint32(g)))
switch as-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto q
default:}
au= *_i32(a,uint32(l0))
*_i32(a,uint32(au)+20)=g
av= *_i32(a,uint32(l3))
n=m.T0[av].(func(*base.Module,int32,int32)int32)(m,l3,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto d
}
B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+24)=n
O=0
if n==O{U=O
goto r
}
C= *_i32(a,uint32(B)+16)
i= *_i32(a,uint32(B)+20)
ax=m.G0
k=ax-16
m.G0=k
e=1
if n==0{c=e
goto a
}
if C==0{c=e
goto a
}
if uint32(i)<=uint32(C){c=e
goto a
}
P=0
*_u8(a,uint32(k)+12)=uint8(P)
t=Fn9755(m,k+12,C,i)
a=m.M
if t==P{c=e
goto a
}
if uint32(i)<=uint32(t){c=e
goto a
}
ay=int32(*_u8(a,uint32(t)))
if ay!=46{c=e
goto a
}
Q=k+12
Fn9756(m,Q,n)
a=m.M
u=Fn9755(m,Q,t+1,i)
a=m.M
if u==0{c=e
goto a
}
if uint32(i)<=uint32(u){c=e
goto a
}
az=int32(*_u8(a,uint32(u)))
if az!=46{c=e
goto a
}
R=k+12
S=1
Fn9756(m,R,n+S)
a=m.M
v=Fn9755(m,R,u+S,i)
a=m.M
if v==0{c=e
goto a
}
if uint32(i)<=uint32(v){c=e
goto a
}
aA=int32(*_u8(a,uint32(v)))
if aA!=46{c=e
goto a
}
T=k+12
Fn9756(m,T,n+2)
a=m.M
aB=Fn9755(m,T,v+1,i)
a=m.M
if aB!=i{c=e
goto a
}
Fn9756(m,k+12,n+3)
a=m.M
c=0
a:m.G0=k+16
if c!=0{goto s
}
t:U=1
r:if U==0{goto u
}
aJ=int32(*_u8(a,uint32(g)))
if aJ!=58{goto v
}
D=g+1
if uint32(l2)<=uint32(D){x=l2
goto g
}
w=D
w:aK=int32(*_u8(a,uint32(w)))
if 9<uint32((aK-48)&255){goto x
}
V=w+1
if V!=l2{w=V
goto w
}
x=l2
g:W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+44)=x
*_i32(a,uint32(W)+40)=D
G=x
goto e
y:f=0
goto c
p:ae= *_i32(a,uint32(l0))
*_i32(a,uint32(ae)+20)=g
af= *_i32(a,uint32(l3))
l=m.T0[af].(func(*base.Module,int32,int32)int32)(m,l3,4)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+24)=l
if l!=0{goto z
}
Fn9780(m,p,l3)
a=m.M
ar=m.ExcPending
if ar==0{*_i64(a,uint32(l0)+4)=3
f=0
goto c
}
d:return 0
z:A= *_i32(a,uint32(p)+16)
h= *_i32(a,uint32(p)+20)
ah=m.G0
j=ah-16
m.G0=j
d=1
if l==0{b=d
goto b
}
if A==0{b=d
goto b
}
if uint32(h)<=uint32(A){b=d
goto b
}
H=0
*_u8(a,uint32(j)+12)=uint8(H)
q=Fn9755(m,j+12,A,h)
a=m.M
if q==H{b=d
goto b
}
if uint32(h)<=uint32(q){b=d
goto b
}
ai=int32(*_u8(a,uint32(q)))
if ai!=46{b=d
goto b
}
I=j+12
Fn9756(m,I,l)
a=m.M
r=Fn9755(m,I,q+1,h)
a=m.M
if r==0{b=d
goto b
}
if uint32(h)<=uint32(r){b=d
goto b
}
aj=int32(*_u8(a,uint32(r)))
if aj!=46{b=d
goto b
}
J=j+12
K=1
Fn9756(m,J,l+K)
a=m.M
s=Fn9755(m,J,r+K,h)
a=m.M
if s==0{b=d
goto b
}
if uint32(h)<=uint32(s){b=d
goto b
}
ak=int32(*_u8(a,uint32(s)))
if ak!=46{b=d
goto b
}
L=j+12
Fn9756(m,L,l+2)
a=m.M
al=Fn9755(m,L,s+1,h)
a=m.M
if al!=h{b=d
goto b
}
Fn9756(m,j+12,l+3)
a=m.M
b=0
b:m.G0=j+16
if b==0{G=l2
goto e
}
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+24)
ao= *_i32(a,uint32(l3)+16)
m.T0[ao].(func(*base.Module,int32,int32))(m,l3,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
aq= *_i32(a,uint32(l0))
*_i32(a,uint32(aq)+24)=0
f=l2
goto c
q:N=Fn9783(m,l0,g,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto d
}
if N!=0{g=N
goto o
}
goto y
s:aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+24)
aE= *_i32(a,uint32(l3)+16)
m.T0[aE].(func(*base.Module,int32,int32))(m,l3,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
aG= *_i32(a,uint32(l0))
*_i32(a,uint32(aG)+24)=0
goto t
u:aH= *_i32(a,uint32(l0))
Fn9780(m,aH,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto d
}
*_i64(a,uint32(l0)+4)=3
f=0
goto c
v:f=g
goto c
x:x=w
goto g
k:f=0
goto c
l:f=o
goto c
n:z=y
goto f
}
func Fn9859(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,E,F,G,H,I,J,K,L,N,j,O,P int32
var Q,R,l,r,S,T,g,s,t,U,V,h,W,X,c,e int32
var u,Y,n,Z,o,p,aa,k,d,v,q,w,x,ab,y,ac int32
var z int32
var f,ad,i,A,ae int64
B=m.G0
b=B-32
m.G0=b
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+12
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+24
D=Fn11538(m,C,9152321,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
f= *_i64(a,uint32(b)+24)
if f!=768{goto h
}
K=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if K&32==0{goto i
}
*(*int64)(unsafe.Add(a,_consts[41]))=0
j=28081896
e:i= *_i64(a,uint32(b)+16)
if i!=0{goto j
}
k:if f!=768{goto l
}
*(*int64)(unsafe.Add(a,_consts[41]))=i
d:P= *_i32(a,uint32(j))
Fn9925(m,P,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
ae= *_i64(a,uint32(b)+16)
if ae==0{goto b
}
R= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(R))
r= *_i32(a,uint32(l)+20)
if r==0{goto b
}
S= *_i32(a,uint32(l)+8)
T= *_i32(a,uint32(l)+16)
g=T
s=r
m:t=int32(*_u8(a,uint32(g+8)))
if t!=6{goto n
}
h= *_i32(a,uint32(g))
W=int32(*_u8(a,uint32(h)+4))
if W&64!=0{c=h
goto f
}
X= *_i32(a,uint32(h))
*_i32(a,uint32(h))=X+1
c=h
f:e= *_i32(a,uint32(j))
u= *_i32(a,uint32(e)+4)
Y=int32(*_u8(a,uint32(c)+20))
if Y==92{goto o
}
n=c+20
p:Z=Fn37997(m,n)
a=m.M
o=Z+1
p=Fn38022(m,o)
a=m.M
if p==0{goto g
}
if o==0{goto g
}
base.MemoryCopy(m,p,n,o)
g:if u==0{goto q
}
k=u
r:d=Fn38022(m,12)
a=m.M
*_i32(a,uint32(d))=p
v= *_i32(a,uint32(e)+12)
if v==0{goto s
}
*_i32(a,uint32(d)+4)=k
q= *_i32(a,uint32(k)+8)
*_i32(a,uint32(d)+8)=q
if q!=0{goto t
}
w=e
u: *_i32(a,uint32(w)+4)=d
*_i32(a,uint32(k)+8)=d
v: *_i32(a,uint32(e)+12)=v+1
x= *_i32(a,uint32(c)+4)
if x&64!=0{goto c
}
ab= *_i32(a,uint32(c))
y=ab-1
*_i32(a,uint32(c))=y
if y!=0{goto c
}
if x&128!=0{goto w
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:z=s-1
if z!=0{g=g+(32-S<<2&16)
s=z
goto m
}
b:m.G0=b+32
return
a:return
x: *(*int64)(unsafe.Add(a,_consts[42]))=0
j=28081892
goto e
y:Fn13870(m,2,9282847,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:if f!=512{goto z
}
I=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if I&1!=0{goto x
}
Fn9927(m,7,3,9231348,9572150,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
z:if f!=256{goto y
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if F&2==0{goto A
}
*(*int64)(unsafe.Add(a,_consts[43]))=0
ad= *_i64(a,uint32(b)+16)
if 1<uint64(ad-17){j=28081888
goto e
}
Fn13870(m,2,8588169,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
A:Fn9927(m,7,3,9231337,9573844,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:Fn9927(m,7,3,9231359,9573994,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
B: *(*int64)(unsafe.Add(a,_consts[42]))=i
goto d
C:Fn13870(m,2,9297699,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
j:A=1
if uint64(A)<uint64(i&-17-A){goto C
}
goto k
l:if f==512{goto B
}
if f!=256{goto d
}
*(*int64)(unsafe.Add(a,_consts[43]))=i
goto d
n:if t==0{goto c
}
U=Fn13655(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=U
goto f
o:n=c+21
goto p
q:aa= *_i32(a,uint32(e)+4)
k=aa
goto r
s: *_i64(a,uint32(d)+4)=0
*_i32(a,uint32(e))=d
*_i32(a,uint32(e)+4)=d
goto v
t:w=q
goto u
w:Fn38023(m,c)
a=m.M
goto c
}
func Fn10003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,au,av,c,e,x,R,y,aw,S,T,U,ax,ay,az,aA int32
var aB,aC,z,l,V,A,aD,W,B,g,X,aE,aF,aG,Y,aH int32
var aI,aJ,Z,C,aK,aa,ab,ac,n,b,aL,aM,aN,o,p,ad int32
var D,aO,ae,af,ag,aP,aQ,aR,aS,aT,aU,E,q,ah,F,aV int32
var ai,G,h,aj,aW,aX,aY,ak,aZ,a0,a1,al,H,a2,am,a3 int32
var i,a4,a5,a6,a7,r,an,ao,s,ap,I,aq,J,a8,a9,ba int32
var t,ar,bb,as,bc,bd,u,K,L,j,at,k,f,v,be,bf int32
var N,w,bg,bh,bi,O,P,d int32
_,_=be,bf
Q=0
au= *(*int32)(unsafe.Add(a,_consts[44]))
av=m.G0
c=av-16
m.G0=c
e= *_i32(a,uint32(au))
x=Fn37997(m,l0)
a=m.M
if l0!=0{goto m
}
aA= *_i32(a,uint32(e))
aB= *_i32(a,uint32(e)+12)
aC=base.I32_rem_u_s(int32(-1237862857),aB)
z=0
l=Q
V=aA+aC<<2
n:A=0
aD= *_i32(a,uint32(V))
W= *_i32(a,uint32(aD))
if W==A{C=A
goto e
}
B=W
o:g= *_i32(a,uint32(B))
X= *_i32(a,uint32(g)+12)
if l0==0{goto p
}
if X==1{goto b
}
aF= *_i32(a,uint32(g)+8)
if z!=aF{goto b
}
aG=int32(*_u8(a,uint32(l)))
Y= *_i32(a,uint32(g)+4)
aH=int32(*_u8(a,uint32(Y)))
if aG!=aH{goto b
}
aI=Fn37983(m,l,Y,z)
a=m.M
if aI!=0{goto b
}
q:aJ= *_i32(a,uint32(g))
*_i32(a,uint32(c+12))=aJ
C=1
e:if C==0{goto r
}
I= *_i32(a,uint32(c)+12)
aq= *_i32(a,uint32(I))
if aq&16!=0{goto d
}
switch aq-1{case 0,1:goto s
case 2:goto t
default:}
d: *_i32(a,uint32(l3))= -1
*_i32(a,uint32(l2))=0
d=16
a:m.G0=c+16
return d
u:Fn38023(m,b)
a=m.M
goto d
m:if x==0{goto v
}
R=5381
y=l0
w:aw=int32(*_i8(a,uint32(y)))
S=aw^R*33
T=y+1
if uint32(T)<uint32(l0+x){R=S
y=T
goto w
}
U=S
x:ax= *_i32(a,uint32(e))
ay= *_i32(a,uint32(e)+12)
az=base.I32_rem_u_s(U,ay)
z=x
l=l0
V=ax+az<<2
goto n
v:U=5381
goto x
y:C=A
goto e
b:Z= *_i32(a,uint32(B)+8)
if Z!=0{B=Z
goto o
}
goto y
p:if X==0{goto b
}
aE= *_i32(a,uint32(g)+4)
if aE==l{goto q
}
goto b
r:aK=Fn37997(m,l0)
a=m.M
aa=Fn37984(m,l0,47,aK+1)
a=m.M
if aa==0{d=Q
goto a
}
ab=1
ac=aa-l0
n=ac+ab
b=Fn38022(m,ac+2)
a=m.M
if b!=0{goto z
}
A:aM=Fn37997(m,b)
a=m.M
aN=Fn37984(m,b,47,aM+1)
a=m.M
o=aN
B:p=o+(ab-b)
if b!=0{goto C
}
aS= *_i32(a,uint32(e))
aT= *_i32(a,uint32(e)+12)
aU=base.I32_rem_u_s(int32(-1237862857),aT)
E=0
q=0
ah=aS+aU<<2
D:F=0
aV= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(aV))
if ai==F{H=F
goto f
}
G=ai
E:h= *_i32(a,uint32(G))
aj= *_i32(a,uint32(h)+12)
if b==0{goto F
}
if aj==1{goto c
}
aX= *_i32(a,uint32(h)+8)
if E!=aX{goto c
}
aY=int32(*_u8(a,uint32(q)))
ak= *_i32(a,uint32(h)+4)
aZ=int32(*_u8(a,uint32(ak)))
if aY!=aZ{goto c
}
a0=Fn37983(m,q,ak,E)
a=m.M
if a0!=0{goto c
}
G:a1= *_i32(a,uint32(h))
*_i32(a,uint32(c+12))=a1
H=1
f:if H==0{goto g
}
a2= *_i32(a,uint32(c)+12)
am= *_i32(a,uint32(a2))
if am&16!=0{goto u
}
if am!=1{goto g
}
*_i32(a,uint32(l3))=l1
a3=0
i=Fn38022(m,20)
a=m.M
*_u8(a,uint32(i)+16)=uint8(a3)
*_i64(a,uint32(i)+8)=4294967296
*_i64(a,uint32(i))=0
*_i32(a,uint32(l2))=i
a4= *_i32(a,uint32(c)+12)
a5= *_i32(a,uint32(a4)+12)
a6= *_i32(a,uint32(a5)+8)
*_i32(a,uint32(c))=a6
*_i32(a,uint32(c)+4)=l0+p
Fn9948(m,i,8606821,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto H
}
Fn38023(m,b)
a=m.M
d=1
goto a
z:if n==0{goto h
}
if n==0{goto h
}
base.MemoryCopy(m,b,l0,n)
h:aL=0
*_u8(a,uint32(n+b))=uint8(aL)
goto A
I:Fn38023(m,b)
a=m.M
d=0
goto a
g:if b!=o{goto J
}
K:goto I
C:if p==0{goto L
}
ad=5381
D=b
M:aO=int32(*_i8(a,uint32(D)))
ae=aO^ad*33
af=D+1
if uint32(af)<uint32(b+p){ad=ae
D=af
goto M
}
ag=ae
N:aP= *_i32(a,uint32(e))
aQ= *_i32(a,uint32(e)+12)
aR=base.I32_rem_u_s(ag,aQ)
E=p
q=b
ah=aP+aR<<2
goto D
L:ag=5381
goto N
O:H=F
goto f
c:al= *_i32(a,uint32(G)+8)
if al!=0{G=al
goto E
}
goto O
F:if aj==0{goto c
}
aW= *_i32(a,uint32(h)+4)
if aW==q{goto G
}
goto c
H:return 0
J:r=b
an=0
P:ao=int32(*_u8(a,uint32(r)))
if ao==47{goto Q
}
s=an
R:if ao==0{goto S
}
ap=r+1
if ap!=o{r=ap
an=s
goto P
}
S:if s!=0{o=s
goto B
}
goto K
Q:s=r
goto R
t:t= *_i32(a,uint32(I)+12)
if t==0{goto T
}
ar=0
bb= *_i32(a,uint32(t)+4)
as=bb-1
if as<ar{d=ar
goto a
}
bc= *_i32(a,uint32(t)+8)
bd= *_i32(a,uint32(t)+12)
u=0
K=as
U:L=int32(uint32(K-u)>>1)+u
j=bd+L*bc
at= *_i32(a,uint32(j)+20)
k= *_i32(a,uint32(j)+16)
f= *_i32(a,uint32(j))
v= *_i32(a,uint32(j)+4)
if f!=v{goto i
}
if l1!=f{goto i
}
if k==at{N=k
goto j
}
i:be=base.B2i32(uint32(v)<uint32(l1))
if uint32(v)<uint32(l1){goto k
}
if uint32(l1)<uint32(f){goto k
}
if k==at{N=k
goto j
}
k:bf=base.B2i32(uint32(l1)<uint32(f))
if uint32(l1)<uint32(f){goto l
}
if uint32(v)<uint32(l1){goto l
}
N=l1-f+k
j:w= *_i32(a,uint32(j)+12)
if w==0{goto d
}
bg= *_i32(a,uint32(w)+12)
*_i32(a,uint32(w)+12)=bg+1
*_i32(a,uint32(l3))=N
*_i32(a,uint32(l2))=w
bh= *_i32(a,uint32(c)+12)
bi= *_i32(a,uint32(bh))
d=bi
goto a
s:J= *_i32(a,uint32(I)+12)
a8= *_i32(a,uint32(J)+12)
*_i32(a,uint32(J)+12)=a8+1
*_i32(a,uint32(l3))=l1
*_i32(a,uint32(l2))=J
a9= *_i32(a,uint32(c)+12)
ba= *_i32(a,uint32(a9))
d=ba
goto a
T:d=0
goto a
V:d=0
goto a
l:if uint32(l1)<uint32(f){goto W
}
O=L+1
X:if uint32(l1)<uint32(f){goto Y
}
P=K
Z:if O<=P{u=O
K=P
goto U
}
goto V
W:O=u
goto X
Y:P=L-1
goto Z
}
func Fn10154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,b,q,x,y,z,h,ad,ae,A,B,af,i,ag,C,j int32
var ah,D,ai,E,aj,F,k,ak,G,f,H,al,I,am,an,ao int32
var r,J,K,ap,L,aq,ar,as,N,O,at,P,au,Q,R,s int32
var e,t,g,S,u,T,U,l,n,V,W,av,aw,ax,ay,X int32
var o,az,v,aA,Y,aB,c,Z,aC,aD,aE,aF,aG,aH,aI,w int32
var p,aJ,aK,aa,aL int32
var aM,ab,ac,aN int64
d=m.G0
b=d+ -64
m.G0=b
if l1==0{goto h
}
A=93
B=Fn37989(m,l3,A)
a=m.M
af=int32(*_u8(a,uint32(B)))
if af==A{goto i
}
i=0
j:if i==0{goto f
}
ag=Fn38006(m,l3,9358668)
a=m.M
if ag==0{goto f
}
C=0
*_i32(a,uint32(b)+56)=C
*_i64(a,uint32(b)+48)=0
*_u8(a,uint32(i))=uint8(C)
j=Fn37997(m,l3)
a=m.M
Fn13748(m,d+-16,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
D= *_i32(a,uint32(b)+52)
if j!=0{goto k
}
l: *_i32(a,uint32(b)+52)=j+D
E=i+1
aj=Fn37997(m,E)
a=m.M
F=0
k=Fn8956(m,E,aj,F,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
G=k+20
f=Fn37997(m,G)
a=m.M
H= *_i32(a,uint32(b)+48)
if H!=0{goto m
}
n:Fn13748(m,d+-16,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+48)
ao= *_i32(a,uint32(b)+52)
r=ao
J=an
o:if f!=0{goto p
}
q: *_i32(a,uint32(b)+52)=r+f
K= *_i32(a,uint32(k)+4)
if K&64!=0{goto g
}
if K&128!=0{goto r
}
Fn11415(m,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g:L= *_i32(a,uint32(b)+48)
if L!=0{goto s
}
N=0
t:O=Fn11471(m,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
P= *_i32(a,uint32(b)+48)
if P==0{c=O
goto b
}
Fn11415(m,P)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=O
b:Z=23640176
aC= *(*int32)(unsafe.Add(a,_consts[45]))
aD=int32(*_u8(a,uint32(aC)))
if aD==0{w=Z
p=c
goto c
}
aE=Fn37990(m,l4,8707961)
a=m.M
if aE==0{w=Z
p=c
goto c
}
Fn9865(m,d+-16,l4,l5)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(d+-32))=l5
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+28)=l4
aG= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+24)=aG
Fn9948(m,l0,9779212,d+-48)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+48)
Fn38023(m,aI)
a=m.M
aa=c
u:Fn11415(m,aa)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
m.G0=b- -64
return
c: *_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=l2
aJ= *_i32(a,uint32(w)+4)
Fn9948(m,l0,aJ,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aa=p
goto u
h:aM= *(*int64)(unsafe.Add(a,_consts[46]))
ab=1
ac=aM-ab
if uint64(ac)<=uint64(ab){goto v
}
w:h=23640368
d:ad=Fn11471(m,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
w=h
p=ad
goto c
v:q=23640272
if base.I32_wrap_i64(ac)==1{h=q
goto d
}
x= *(*int32)(unsafe.Add(a,_consts[47]))
if x== -1{goto x
}
z=x
y:if z!=0{h=q
goto d
}
aN= *(*int64)(unsafe.Add(a,_consts[46]))
if aN==2{h=q
goto d
}
goto w
x:y=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[47]))=y
z=y
goto y
a:return
f:Q=9551585
R=int32(*_u8(a,uint32(l3)))
if R==0{goto z
}
s=l3+1
e=Q
t=7
g=R
A:S=int32(*_u8(a,uint32(e)))
if g!=S{l=e
n=g
goto e
}
if S==0{l=e
n=g
goto e
}
if t==0{l=e
n=g
goto e
}
u=1
T=e+u
U=int32(*_u8(a,uint32(s)))
if U!=0{s=s+u
e=T
t=t-u
g=U
goto A
}
l=T
n=0
e:V=l
W=n
B:av=int32(*_u8(a,uint32(V)))
if W-av==0{goto C
}
ay=Fn37997(m,l3)
a=m.M
X=0
o=Fn8956(m,l3,ay,X,X)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
v=Fn11471(m,o+20)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Y= *_i32(a,uint32(o)+4)
if Y&64!=0{c=v
goto b
}
if Y&128!=0{goto D
}
Fn11415(m,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=v
goto b
i:i=B
goto j
k:ai= *_i32(a,uint32(b)+48)
base.MemoryCopy(m,ai+D,l3,j)
goto l
m:al= *_i32(a,uint32(b)+56)
I= *_i32(a,uint32(b)+52)
if uint32(f)<uint32(al-I){r=I
J=H
goto o
}
goto n
p:base.MemoryCopy(m,r+J,G,f)
goto q
r:Fn38023(m,k)
a=m.M
goto g
s:aq= *_i32(a,uint32(b)+52)
ar=0
*_u8(a,uint32(L+aq))=uint8(ar)
as= *_i32(a,uint32(b)+48)
N=as
goto t
z:V=Q
W=0
goto B
C:aw=Fn11471(m,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=aw
goto b
D:Fn38023(m,o)
a=m.M
c=v
goto b
}
func Fn10310(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,R,e,l,w,S,x,g,T,o,y,z,A,U,B,p int32
var V,C,W,c,n,q,X,D,Y,Z,r,E,F,G,aa,H int32
var s,ab,I,ac,J,K,h,i,j,k,ad,f,b,ae,af,ag int32
var L,ah,N,ai,aj,ak,al,t,am,an,ao,ap,aq,ar,as,O int32
var at,au,u,av,P,aw,Q,ax,ay,v,az,aA,aB,aC,aD int32
var aE int64
_,_,_,_,_=ak,am,ao,aq,as
d=0
R=m.G0
e=R-16
m.G0=e
*_i64(a,uint32(e)+8)=0
l= *_i32(a,uint32(l0)+28)
if uint32(l-5)<=4294967291{goto g
}
x=l0+48
g=9
T=int32(*_u8(a,uint32(l0)+56))
if T!=g{goto h
}
if l==1{f=d
b=d
goto b
}
o=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y!=6{goto i
}
B= *_i32(a,uint32(o))
if B==0{c=d
goto e
}
p=B
j:V= *_i32(a,uint32(p)+16)
C=p+20
W=Fn37997(m,C)
a=m.M
if V==W{c=C
goto e
}
K=2
k:h=o
i=K
j=g
k=17
d:Fn11503(m,j,i,0,k,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:m.G0=e+16
return
b:ae= *_i32(a,uint32(x))
af= *(*int32)(unsafe.Add(a,_consts[48]))
ag= *(*int32)(unsafe.Add(a,_consts[49]))
L=Fn13503(m,ae,8783558,af,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if L==0{goto c
}
if b!=0{goto l
}
m:ak=28160004
al= *(*int32)(unsafe.Add(a,_consts[50]))
t=0
*(*int32)(unsafe.Add(a,_consts[50]))=t
am=28159992
an= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=t
ao=28160008
ap= *(*int32)(unsafe.Add(a,_consts[52]))
*(*int32)(unsafe.Add(a,_consts[52]))=t
aq=28160012
ar= *(*int32)(unsafe.Add(a,_consts[53]))
*(*int32)(unsafe.Add(a,_consts[53]))=0
as=28160000
O= *(*int32)(unsafe.Add(a,_consts[54]))
*(*int32)(unsafe.Add(a,_consts[54]))=1
at= *_i32(a,uint32(L)+104)
au= *_i32(a,uint32(e)+8)
u=Fn15738(m,7882,7883,at,f,b,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[50]))=al
*(*int32)(unsafe.Add(a,_consts[51]))=an
*(*int32)(unsafe.Add(a,_consts[52]))=ap
*(*int32)(unsafe.Add(a,_consts[53]))=ar
*(*int32)(unsafe.Add(a,_consts[54]))=O
if O==0{goto n
}
o:if u==0{goto p
}
Q= *_i32(a,uint32(l0)+48)
ax= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=ax+1
ay= *_i32(a,uint32(l0)+16)
v=0
az=Fn11548(m,l1,ay,v,v,v)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto q
}
Fn15716(m,u)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
g:w=1
Fn11502(m,w,4)
a=m.M
S=m.ExcPending
if S==0{h=d
i=d
j=w
k=0
goto d
}
a:return
h:h=x
i=1
j=g
k=14
goto d
e:n=0
if uint32(l)<3{f=n
b=c
goto b
}
q=l0+80
X=int32(*_u8(a,uint32(l0)+88))
if X==4{goto r
}
D=3
Y=Fn11526(m,q,e+8,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto f
}
h=q
i=D
j=g
k=0
goto d
i:if y==1{c=d
goto e
}
z=2
A=Fn11520(m,o,z)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if A!=0{p=A
goto j
}
K=z
goto k
f:if l!=4{f=n
b=c
goto b
}
r=l0+96
E=int32(*_u8(a,uint32(l0)+104))
if E!=6{goto s
}
H= *_i32(a,uint32(r))
if H==0{f=n
b=c
goto b
}
s=H
t:ab= *_i32(a,uint32(s)+16)
I=s+20
ac=Fn37997(m,I)
a=m.M
if ab==ac{f=I
b=c
goto b
}
J=4
u:h=r
i=J
j=g
k=17
goto d
r:aE= *_i64(a,uint32(q))
*_i64(a,uint32(e)+8)=aE
goto f
s:if E==1{f=n
b=c
goto b
}
F=4
G=Fn11520(m,r,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if G!=0{s=G
goto t
}
J=F
goto u
v:Fn11511(m,2,8856707,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
l:N=Fn15124(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if N==0{goto v
}
Fn15129(m,N)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto m
n: *(*int32)(unsafe.Add(a,_consts[55]))=1
goto o
p:P=0
Fn13876(m,P,8677236,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
q:aB= *_i32(a,uint32(l1))
*_i32(a,uint32(aB-16))=u
goto c
}
func Fn10413(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,U,b,V,W,X,q,r,Y,Z,s,aa,t,i,ab,d int32
var ac,ad,ae,e,j,af,ag,ah,c,u,v,w,ai,k,x,aj int32
var y,z,A,B,C,D,E,F,l,G,H,I,J,K,n,L int32
var ak,N,al,g,am,O,an,P,ao,ap,aq,h,ar,as,o,p int32
var at,Q,au,av int32
var R,S,T,aw,ax int64
_=ad
f=0
R=0
U=m.G0
b=U-416
m.G0=b
*_i32(a,uint32(b)+412)=f
*_i32(a,uint32(b)+408)=f
*_i64(a,uint32(b)+400)=R
*_i32(a,uint32(b)+396)=f
*_i32(a,uint32(b)+392)=f
*_i64(a,uint32(b)+32)=R
base.MemoryFill(m,b+56,f,int32(336))
*(*int32)(unsafe.Add(a,_consts[56]))=f
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+392
*_i32(a,uint32(b))=b+412
*_i32(a,uint32(b)+4)=b+408
*_i32(a,uint32(b)+8)=b+400
*_i32(a,uint32(b)+12)=b+396
W=Fn11538(m,V,9437597,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto b
}
q= *_i32(a,uint32(b)+392)
if q!=0{goto e
}
s=8012
f: *_i32(a,uint32(b)+384)=s
aa= *_i32(a,uint32(b)+412)
t=0
i=Fn11241(m,aa,9137603,8,t,t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto g
}
d=Fn11229(m,i,-1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11207(m,i,3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d==0{goto h
}
e=b+56
Fn14372(m,e)
a=m.M
j=d+20
af= *_i32(a,uint32(d)+16)
*_i32(a,uint32(e)+60)=j
*_i32(a,uint32(e)+52)=j
*_i32(a,uint32(e)+44)=10120
*_i32(a,uint32(e)+56)=j+af
*_i32(a,uint32(e)+48)=e
S= *_i64(a,uint32(b)+400)
if S<0{goto i
}
Fn10419(m,b+56,S,b+32,b+40)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j:c=b+56
u= *_i32(a,uint32(c)+88)
if u!=0{goto k
}
l: *_i32(a,uint32(c)+96)=0
*_i64(a,uint32(c)+88)=0
v= *_i32(a,uint32(c)+68)
if v!=0{goto m
}
n: *_i32(a,uint32(c)+76)=0
*_i64(a,uint32(c)+68)=0
w= *_i32(a,uint32(c)+144)
ai= *_i32(a,uint32(c)+148)
if w!=ai{goto o
}
p:y=b+192
z= *_i32(a,uint32(c)+136)
if z!=0{goto q
}
r:T=0
*_i64(a,uint32(y)+8)=T
*_i64(a,uint32(y))=T
A= *_i32(a,uint32(c)+160)
if A!=0{goto s
}
t: *_i32(a,uint32(c)+168)=0
*_i64(a,uint32(c)+160)=0
B= *_i32(a,uint32(c)+180)
if B!=0{goto u
}
v: *_i32(a,uint32(c)+188)=0
*_i64(a,uint32(c)+180)=0
C= *_i32(a,uint32(c)+192)
if C!=0{goto w
}
x: *_i32(a,uint32(c)+200)=0
*_i64(a,uint32(c)+192)=0
D= *_i32(a,uint32(c)+208)
if D!=0{goto y
}
z: *_i32(a,uint32(c)+216)=0
*_i64(a,uint32(c)+208)=0
E= *_i32(a,uint32(c)+220)
F= *_i32(a,uint32(c)+228)
if E!=F{goto A
}
n=E
B:if n!=0{goto C
}
D:base.MemoryFill(m,c,int32(0),int32(248))
L= *_i32(a,uint32(d)+4)
if L&64!=0{goto c
}
ak= *_i32(a,uint32(d))
N=ak-1
*_i32(a,uint32(d))=N
if N!=0{goto c
}
if L&128!=0{goto E
}
Fn11415(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:g= *_i32(a,uint32(b)+396)
if g!=0{goto F
}
G:ar=int32(*_u8(a,uint32(b)+48))
switch ar{case 0:goto H
default:case 10:goto I
}
as= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+8)=as
ax= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l1))=ax
b:m.G0=b+416
return
a:return
J: *_i32(a,uint32(l1)+8)=2
goto b
e:r= *_i32(a,uint32(q))
*_i32(a,uint32(b)+388)=r
Y=Fn10411(m,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto J
}
s=8013
goto f
g: *_i32(a,uint32(l1)+8)=2
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:Fn10416(m,b+56,b+32,b+40)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto j
k:Fn38023(m,u)
a=m.M
goto l
m:Fn38023(m,v)
a=m.M
goto n
o:k=w
K: *_i32(a,uint32(c)+144)=k+40
Fn14374(m,k)
a=m.M
x= *_i32(a,uint32(c)+144)
aj= *_i32(a,uint32(c)+148)
if x!=aj{k=x
goto K
}
goto p
q:Fn38023(m,z)
a=m.M
goto r
s:Fn38023(m,A)
a=m.M
goto t
u:Fn38023(m,B)
a=m.M
goto v
w:Fn38023(m,C)
a=m.M
goto x
y:Fn38023(m,D)
a=m.M
goto z
A:l=F
L:G=l-8
*_i32(a,uint32(c)+228)=G
H= *_i32(a,uint32(l-4))
I= *_i32(a,uint32(G))
if I!=0{goto M
}
N:if H!=0{goto O
}
P:J= *_i32(a,uint32(c)+220)
K= *_i32(a,uint32(c)+228)
if J!=K{l=K
goto L
}
n=J
goto B
M:Fn38023(m,I)
a=m.M
goto N
O:Fn38023(m,H)
a=m.M
goto P
C:Fn38023(m,n)
a=m.M
goto D
E:Fn38023(m,d)
a=m.M
goto c
F:am=int32(*_u8(a,uint32(g)+9))
if am==0{h=g
goto d
}
O= *_i32(a,uint32(g))
an= *_i32(a,uint32(O))
P=an-1
*_i32(a,uint32(O))=P
if P!=0{h=g
goto d
}
ao= *_i32(a,uint32(g))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+396)
h=aq
d: *_i32(a,uint32(h)+8)=4
aw= *_i64(a,uint32(b)+32)
*_i64(a,uint32(h))=aw
goto G
I:o= *_i32(a,uint32(b)+40)
p= *_i32(a,uint32(o)+8)
at= *_i32(a,uint32(o)+12)
Q= *_i32(a,uint32(o)+16)
*_i32(a,uint32(l1)+8)=Q
*_i32(a,uint32(l1)+4)=at
*_i32(a,uint32(l1))=p
if Q&65280!=0{goto Q
}
R:Fn13803(m,b+40)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
H: *_i32(a,uint32(l1)+8)=2
goto b
Q:au= *_i32(a,uint32(p))
*_i32(a,uint32(p))=au+1
goto R
}
func Fn11282(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,b,j,k,s,t,l,u,v,d,e,w,n,x,y,z int32
var A,B,f,g,C,o,D,c,E,F,G,H,I,J,K,p int32
var L,N,O,P,Q,R,S,q,h,T,i int32
var U,V,W,X,Y int64
r=m.G0
b=r-112
m.G0=b
if 6<uint32(l2){goto c
}
j= *_i32(a,uint32(l0)+4)
k=int32(1)<<(uint(l2)%32)
if k&104!=0{goto g
}
if k&20==0{goto h
}
d=Fn37997(m,l3)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
n=e+20
if d!=0{goto i
}
j:x=0
*_u8(a,uint32(d+n))=uint8(x)
*_i32(a,uint32(b)+88)=262
*_i32(a,uint32(b)+80)=e
b:Fn11274(m,j,l4,b+32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*_u8(a,uint32(b)+40))
if A==0{goto k
}
f=Fn37997(m,l1)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
o=g+20
if f!=0{goto l
}
m:D=0
*_u8(a,uint32(f+o))=uint8(D)
*_i32(a,uint32(b)+72)=4
*_i64(a,uint32(b)+64)=base.I64_extend_i32_u(l2)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=g
c=Fn11438(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+16)=15
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
F=0
*_u8(a,uint32(c)+35)=uint8(F)
X= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(c)+20)=X
Y= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(c)+27)=Y
G= *_i32(a,uint32(b)+32)
H=Fn12025(m,G,c,b+96,3,b+48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(c)+4))
if J&64!=0{goto d
}
K= *_i32(a,uint32(c))
p=K-1
*_i32(a,uint32(c))=p
if p!=0{goto d
}
Fn11415(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:Fn13803(m,b+80)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn13803(m,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if H== -1{goto n
}
q=int32(*_u8(a,uint32(b)+104))
if q&254!=2{h=0
goto e
}
h=base.B2i32(q==3)
e:Fn13803(m,b+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=h
f:m.G0=b+112
return i
g: *_i32(a,uint32(b)+88)=4
W=int64(*_i32(a,uint32(l3)))
*_i64(a,uint32(b)+80)=W
goto b
c: *_i32(a,uint32(b))=l2
Fn11192(m,l0,l4,8,2,1,35,9142160,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
goto f
h:if l2!=1{goto c
}
s=Fn13254(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+88)=775
*_i32(a,uint32(b)+80)=s
if l3==0{goto b
}
l=b+80
U= *_i64(a,uint32(l3)+8)
Fn11558(m,l,0,U)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
V= *_i64(a,uint32(l3))
Fn11558(m,l,1,V)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return 0
i:base.MemoryCopy(m,n,l3,d)
goto j
k:Fn13803(m,b+80)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
goto f
l:base.MemoryCopy(m,o,l1,f)
goto m
n:Q= *_i32(a,uint32(j)+12)
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(b)+16)=R+20
Fn11192(m,l0,l4,8,2,1,39,9602591,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=0
goto e
}
func Fn11399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var j,Z,u,v,k,c,w,l,x,y,g,n,aa,ab,o,e int32
var ac,z,A,ad,B,C,p,ae,D,E,F,G,H,I,h,f int32
var J,q,K,L,r,d,af,N,b,s,O,ag,ah,P,ai,t int32
var Q,aj,ak,R,S,T,al,U,am,V,an,W,i int32
var ao,X,ap,Y,aq,ar int64
j=0
Z= *_i32(a,uint32(l1)+20)
u= *_i32(a,uint32(l1)+4)
v=3
k=int32(uint32(l5)>>6)
ao= *_i64(a,uint32(Z+u*l4<<(uint(v)%32)+k<<(uint(v)%32)))
if base.I32_wrap_i64(int64(uint64(ao)>>(uint(base.I64_extend_i32_u(l5))%64)))&1==j{i=j
goto a
}
c= *_i32(a,uint32(l2)+8)
w= *_i32(a,uint32(c+l3*56))
l= *_i32(a,uint32(w))
x= *_i32(a,uint32(w)+4)
if l==x{i=j
goto a
}
X=base.I64_extend_i32_u(l5&63)
y=c+l4*56
g= *_i32(a,uint32(y)+20)
if g==1{goto b
}
if g==0{goto b
}
if l4==l{goto d
}
n=l
e:aa= *_i32(a,uint32(l2)+12)
ab= *_i32(a,uint32(y)+24)
o=0
f:e= *_i32(a,uint32(aa+ab<<2+o<<2))
if e==l3{goto c
}
ac= *_i32(a,uint32(l1)+12)
z=3
ap= *_i64(a,uint32(ac+e*u<<(uint(z)%32)+k<<(uint(z)%32)))
if base.I32_wrap_i64(int64(uint64(ap)>>(uint(X)%64)))&1!=0{goto c
}
A= *_i32(a,uint32(c+n*56)+36)
ad= *_i32(a,uint32(c+e*56)+36)
if A<ad{goto g
}
D=e
h:if D!=n{goto c
}
return 0
a:return i
b:F=g<<2
G= -8
H=F+(F+4)&G
I=H+88
h=(H+92)&G
f= *_i32(a,uint32(l0))
J= *_i32(a,uint32(f)+4)
q= *_i32(a,uint32(f))
if uint32(h)<=uint32(J-q){goto i
}
K=h+16
L=J-f
if uint32(L)<uint32(K){goto j
}
r=L
k:d=Fn11462(m,r)
a=m.M
af=m.ExcPending
if af!=0{goto l
}
*_i32(a,uint32(d)+8)=f
*_i32(a,uint32(l0))=d
*_i32(a,uint32(d)+4)=r+d
N=d+16
*_i32(a,uint32(d))=N+h
b=N
m:if I!=0{goto n
}
o:s=b+88
*_i32(a,uint32(b)+80)=s
O=l4*56
ag= *_i32(a,uint32(l2)+8)
ah= *_i32(a,uint32(O+ag)+20)
P=ah<<2
if P!=0{goto p
}
q: *_i32(a,uint32(b)+60)= -1
*_i32(a,uint32(b)+56)=l5
*_i32(a,uint32(b)+4)=l3
ai= *_i32(a,uint32(l2)+32)
t=2
Q=ai+l4<<(uint(t)%32)
aj= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=b
*_i32(a,uint32(b))=aj
ak= *_i32(a,uint32(l2)+8)
R= *_i32(a,uint32(ak+O)+20)
*_i32(a,uint32(b)+72)=s+(R<<(uint(t)%32)+4)&-8
S=3
T=k<<(uint(S)%32)
al= *_i32(a,uint32(l1)+4)
U=al*l4<<(uint(S)%32)
am= *_i32(a,uint32(l1)+12)
V=T+(U+am)
Y=int64(1)<<(uint(X)%64)
aq= *_i64(a,uint32(V))
*_i64(a,uint32(V))=Y|aq
if uint32(R)<uint32(t){i=b
goto a
}
an= *_i32(a,uint32(l1)+16)
W=an+U+T
ar= *_i64(a,uint32(W))
*_i64(a,uint32(W))=ar|Y
i=b
goto a
d:n=x
goto e
c:E=o+1
if E!=g{o=E
goto f
}
goto b
g:B=e
r:C=56
p= *_i32(a,uint32(c+B*C)+28)
ae= *_i32(a,uint32(c+p*C)+36)
if A<ae{B=p
goto r
}
D=p
goto h
i: *_i32(a,uint32(f))=q+h
b=q
goto m
j:r=K
goto k
l:return 0
n:base.MemoryFill(m,b,int32(0),I)
goto o
p:base.MemoryFill(m,s,int32(255),P)
goto q
}
func Fn11480(m*base.Module,l0 int32)int32{a:=m.M
var O,P,Q,t,c,b,u,R,S,d,T,g,v,h,U,i int32
var V,W,X,Y,w,x,y,j,k,e,z,A,Z,B,C,l int32
var D,E,n,o,f,F,G,aa,H,I,p,J,q,K,ab,ac int32
var ad int32
var L,r,N,s int64
O=m.G0
P=m.G4
if O-P<65536{goto e
}
Q=m.G0
m.G0=Q-32
t=2147483647
if uint32(t)<=uint32(l0){goto f
}
c=l0
g:b= *(*int32)(unsafe.Add(a,_consts[59]))
u= *_i32(a,uint32(b)+140)
if uint32(c)<uint32(u){goto h
}
*_i32(a,uint32(b)+148)=c
N= *_i64(a,uint32(b)+160)
if N!= -1{s=N
goto a
}
if uint32(l0)<=1073741824{s=200
goto a
}
q=2147483647
b: *_i32(a,uint32(b)+152)=q
i:K=0
j:ad=m.G0
m.G0=ad+32
return K
e:base.Wasm_trap_unreachable()
for{}
k:Fn11412(m,9034478)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
l:Fn11412(m,9034478)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
f:c=t
goto g
h:R= *_i32(a,uint32(b)+196)
if uint32(c)<uint32(u-R<<21){K= -1
goto j
}
m:S= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(b)+184)
T= *_i32(a,uint32(d)+12)
g=S^(d+12)^T
v=8
h=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(g,v)
if h&2097151!=0{goto l
}
U= *_i32(a,uint32(d)+4)
if U!=h{goto k
}
*_i32(a,uint32(b)+184)=h
i= *_i32(a,uint32(b)+4)
if i!=0{goto n
}
Fn38023(m,d)
a=m.M
o:X= *_i32(a,uint32(b)+196)
*_i32(a,uint32(b)+196)=X-1
Y= *_i32(a,uint32(b)+140)
w=Y-2097152
*_i32(a,uint32(b)+140)=w
if uint32(c)<uint32(w){goto m
}
*_i32(a,uint32(b)+148)=c
L= *_i64(a,uint32(b)+160)
if L!= -1{r=L
goto d
}
if uint32(c)<1073741825{r=200
goto d
}
x=1073741824
if x<c{goto p
}
y=c+x
q: *_i32(a,uint32(b)+152)=y
r:goto i
n:V= *_i32(a,uint32(i)+4)
m.T0[V].(func(*base.Module,int32,int32,int32))(m,i,d,2097152)
a=m.M
W=m.ExcPending
if W==0{goto o
}
c:return 0
d:j=base.I32_div_u_s(c,int32(100))
if int64(uint64(base.I64_extend_i32_u(j)*(r&4294967295))>>32)==0{goto s
}
E=2147483647
t: *_i32(a,uint32(b)+152)=E
goto r
p:y=2147483647
goto q
s:k=base.I32_wrap_i64(r)
e=100
z=base.I32_div_u_s(k,e)
A=c-j*e
Z=base.I32_div_u_s((k-z*e)*A&65535,e)
B=z*A+Z
C=B+j*k
if uint32(C)<uint32(B){goto u
}
l=C
v:if 2147483647<=uint32(l){goto w
}
D=l
x:E=D
goto t
u:l= -1
goto v
w:D=2147483647
goto x
a:n=base.I32_div_u_s(c,int32(100))
if int64(uint64(base.I64_extend_i32_u(n)*(s&4294967295))>>32)!=0{q=2147483647
goto b
}
o=base.I32_wrap_i64(s)
f=100
F=base.I32_div_u_s(o,f)
G=c-n*f
aa=base.I32_div_u_s((o-F*f)*G&65535,f)
H=F*G+aa
I=H+n*o
if uint32(I)<uint32(H){goto y
}
p=I
z:if 2147483647<=uint32(p){goto A
}
J=p
B:q=J
goto b
y:p= -1
goto z
A:J=2147483647
goto B
}
func Fn11491(m*base.Module){a:=m.M
var j,J,b,q,k,r,d,s,K,c,L,t,u,v,e,f int32
var N,w,O,g,x,P,y,Q,z,R,S,T,A,B,h,l int32
var i,C,D,U,V,W,X,Y,E,Z,n,aa,ab,ac,F,G int32
var o,H,I,ad,p,ae,af,ag,ah int32
var ai int64
_=S
j=0
J=m.G0
b=J-192
m.G0=b
q=j
k=j
r=j
d=j
s= -1
e:if s!=1{goto f
}
h=q
l=k
i=d
C=r
g:if C==0{goto h
}
i: *(*int32)(unsafe.Add(a,_consts[60]))=i
E=0
*(*int32)(unsafe.Add(a,_consts[61]))=E
*(*int32)(unsafe.Add(a,_consts[62]))=h
Z= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(Z)+168)=E
*_i32(a,uint32(b)+180)=i
*_i32(a,uint32(b)+188)=h
n=l&1
*_u8(a,uint32(b)+187)=uint8(n)
Fn11414(m,28090680)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[63]))=3
if n==0{goto c
}
*_i32(a,uint32(b)+180)=i
*_i32(a,uint32(b)+188)=h
*_u8(a,uint32(b)+187)=uint8(n)
Fn13860(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:m.G0=b+192
return
c:goto j
a:ac=int32(m.ExcTag)
ai=int64(m.ExcVals[0])
m.ExcPending=0
if ac==0{goto k
}
m.ExcPending=1
l:return
f:K= *(*int32)(unsafe.Add(a,_consts[63]))
if K!=1{goto c
}
c= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[63]))=2
L= *(*int32)(unsafe.Add(a,_consts[59]))
t=1
*_i32(a,uint32(L)+168)=t
*_i32(a,uint32(b)+180)=d
*_i32(a,uint32(b)+188)=c
u=k&t
*_u8(a,uint32(b)+187)=uint8(u)
v= *(*int32)(unsafe.Add(a,_consts[64]))
e= *_i32(a,uint32(v)+16)
f=Fn11462(m,(e+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
w=f+20
if e!=0{goto m
}
n:O=0
*_u8(a,uint32(e+w))=uint8(O)
g= *(*int32)(unsafe.Add(a,_consts[64]))
x= *_i32(a,uint32(g)+4)
if x&64!=0{goto b
}
P= *_i32(a,uint32(g))
y=P-1
*_i32(a,uint32(g))=y
if y!=0{goto b
}
if x&128!=0{goto o
}
*_i32(a,uint32(b)+180)=d
*_i32(a,uint32(b)+188)=c
*_u8(a,uint32(b)+187)=uint8(u)
Fn11415(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[64]))=f
z=base.B2i32(c==0)
if c!=0{goto p
}
q:S=28089328
T= *(*int32)(unsafe.Add(a,_consts[60]))
*(*int32)(unsafe.Add(a,_consts[60]))=b+16
A=b+16
B=b+12
if B==0{goto r
}
*_i32(a,uint32(A)+4)=1
*_i32(a,uint32(A))=B
h=c
l=z
i=T
C=0
goto g
m:base.MemoryCopy(m,w,v+20,e)
goto n
o:Fn38023(m,g)
a=m.M
goto b
p: *(*int32)(unsafe.Add(a,_consts[2]))=0
*_i32(a,uint32(b)+180)=d
*_u8(a,uint32(b)+187)=uint8(z)
*_i32(a,uint32(b)+188)=c
Fn11995(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto q
r:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+180)=i
*_i32(a,uint32(b)+188)=h
D=1
U=l&D
*_u8(a,uint32(b)+187)=uint8(U)
V= *(*int32)(unsafe.Add(a,_consts[65]))
W= *(*int32)(unsafe.Add(a,_consts[66]))
X= *(*int32)(unsafe.Add(a,_consts[64]))
Fn13865(m,D,V,W,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto i
k:F=int32(ai)
m.G0=b
G= *_i32(a,uint32(F+4))
o= *_i32(a,uint32(F))
H=b+12
I= *_i32(a,uint32(o)+4)
if I==0{goto d
}
if H==0{goto d
}
ad= *_i32(a,uint32(o))
if ad==H{goto s
}
p=0
t:if p!=0{goto u
}
Fn14365(m,o,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto l
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
s:p=I
goto t
u:ae= *_i32(a,uint32(b)+188)
af=int32(*_u8(a,uint32(b)+187))
ag= *_i32(a,uint32(b)+180)
q=ae
k=af
r=G
d=ag
s=p
goto e
}
func Fn11676(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,w,c,ag,d,ah,ai,x,aj,y,z,A,B,ak,al,e int32
var C,f,am,g,an,ao,D,ap,E,F,G,H,aq,h,I,i int32
var ar,j,as,at,J,au,K,L,N,k,av,l,O,n,aw,o int32
var ax,ay,P,az,Q,R,S,T,p,U,q,aA,r,aB,aC,V int32
var aD,W,X,Y,Z,s,aa,t,aE,u,aF,aG,ab,aH,ac,ad int32
var ae,af,aI,v,aJ int32
var aK,aL,aM,aN,aO,aP int64
_,_,_,_,_,_=ah,an,as,ax,aB,aF
if l1&1!=0{goto e
}
if l1&2!=0{goto f
}
if l1&4==0{goto g
}
h= *_i32(a,uint32(l0))
if h==0{goto h
}
I= *_i32(a,uint32(h)+16)
i=I+8
ar= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(ar){K=i
L=h
N=I
goto i
}
j=i
j:as=Fn13743(m,l0,j,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
J= *_i32(a,uint32(l0))
au= *_i32(a,uint32(J)+16)
K=j
L=J
N=au
i: *_i64(a,uint32(L+N)+20)=2334399943808742000
k=K
b:av= *_i32(a,uint32(l0))
*_i32(a,uint32(av)+16)=k
g:if uint32(l2-1)<2{goto c
}
if l1&4096!=0{goto k
}
if l1&2048!=0{goto l
}
if l1&1024==0{goto c
}
s= *_i32(a,uint32(l0))
if s==0{goto m
}
aa= *_i32(a,uint32(s)+16)
t=aa+12
aE= *_i32(a,uint32(l0)+4)
if uint32(t)<uint32(aE){ac=t
ad=s
ae=aa
goto n
}
u=t
o:aF=Fn13743(m,l0,u,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
ab= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(ab)+16)
ac=u
ad=ab
ae=aH
n:af=ad+ae
aI= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(af)+28)=aI
aP= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(af)+20)=aP
v=ac
d:aJ= *_i32(a,uint32(l0))
*_i32(a,uint32(aJ)+16)=v
c:return
e:b= *_i32(a,uint32(l0))
if b==0{goto p
}
w= *_i32(a,uint32(b)+16)
c=w+7
ag= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(ag){y=c
z=b
A=w
goto q
}
d=c
r:ah=Fn13743(m,l0,d,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
x= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(x)+16)
y=d
z=x
A=aj
q:B=z+A
ak= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(B)+23)=ak
al= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(B)+20)=al
k=y
goto b
p:d=7
goto r
a:return
f:e= *_i32(a,uint32(l0))
if e==0{goto s
}
C= *_i32(a,uint32(e)+16)
f=C+10
am= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(am){E=f
F=e
G=C
goto t
}
g=f
u:an=Fn13743(m,l0,g,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
D= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(D)+16)
E=g
F=D
G=ap
t:H=F+G
aq=int32(*(*uint16)(unsafe.Add(a,_consts[71])))
*_u16(a,uint32(H)+28)=uint16(aq)
aK= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(H)+20)=aK
k=E
goto b
s:g=10
goto u
h:j=8
goto j
k:l= *_i32(a,uint32(l0))
if l==0{goto v
}
O= *_i32(a,uint32(l)+16)
n=O+13
aw= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(aw){Q=n
R=l
S=O
goto w
}
o=n
x:ax=Fn13743(m,l0,o,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
P= *_i32(a,uint32(l0))
az= *_i32(a,uint32(P)+16)
Q=o
R=P
S=az
w:T=R+S
aL= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(T)+25)=aL
aM= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(T)+20)=aM
v=Q
goto d
v:o=13
goto x
l:p= *_i32(a,uint32(l0))
if p==0{goto y
}
U= *_i32(a,uint32(p)+16)
q=U+15
aA= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(aA){W=q
X=p
Y=U
goto z
}
r=q
A:aB=Fn13743(m,l0,r,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
V= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(V)+16)
W=r
X=V
Y=aD
z:Z=X+Y
aN= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(Z)+27)=aN
aO= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(Z)+20)=aO
v=W
goto d
y:r=15
goto A
m:u=12
goto o
}
func Fn12159(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,h,I,j,J,K,c,b,g,L,n,N,O,o,P,Q int32
var p,R,i,S,q,T,r,s,U,t,V,u,e,W,X,v int32
var Y,w,x,Z,y,z,f,aa,A,k,ab,B,ac,C,ad,ae int32
var D,af,ag,ah,E,ai,aj,ak,al,l,am,F,an,G,ao,ap int32
var aq,d,ar int32
_=aj
H= *_i32(a,uint32(l1)+8)
h=l0+H
I= *_i32(a,uint32(l1)+4)
j=l0+I
J=int32(*_u8(a,uint32(j)+8))
if J!=6{goto c
}
K=int32(*_u8(a,uint32(h)+8))
if K!=6{goto c
}
c= *_i32(a,uint32(h))
b= *_i32(a,uint32(j))
g= *_i32(a,uint32(b)+16)
if g==0{goto f
}
i= *_i32(a,uint32(c)+16)
if i==0{goto g
}
s= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(c)+4)
t=s&U&512
if s&64!=0{goto d
}
V= *_i32(a,uint32(b))
if V!=1{goto d
}
if uint32(-25-i)<uint32(g){goto h
}
u=g+i
e=Fn11467(m,b,1,u,24)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(e)+16)=u
X= *_i32(a,uint32(e)+4)
v=X& -513
*_i32(a,uint32(e)+4)=v
*_i64(a,uint32(e)+8)=0
Y= *_i32(a,uint32(c)+16)
w=Y+1
if w!=0{goto i
}
j: *_i32(a,uint32(e)+4)=v|t
Z= *_i32(a,uint32(l1)+12)
y=l0+Z
*_i32(a,uint32(y)+8)=262
*_i32(a,uint32(y))=e
d=l1
b:return d+28
h:Fn13872(m,1,8734349,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l0))=l1
ag=int32(*_u8(a,uint32(h)+8))
if ag==0{goto k
}
E=h
l:ai= *_i32(a,uint32(l1)+12)
aj=Fn13677(m,l0+ai,j,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1)+4)
l=l0+al
am=int32(*_u8(a,uint32(l)+9))
if am==0{goto e
}
F= *_i32(a,uint32(l))
an= *_i32(a,uint32(F))
G=an-1
*_i32(a,uint32(F))=G
if G!=0{goto e
}
ao= *_i32(a,uint32(l))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:aq= *_i32(a,uint32(l0))
d=aq
goto b
f:L= *_i32(a,uint32(l1)+12)
n=l0+L
*_i32(a,uint32(n))=c
N=int32(*_u8(a,uint32(c)+4))
if N&64!=0{goto m
}
O= *_i32(a,uint32(c))
*_i32(a,uint32(c))=O+1
o=262
n: *_i32(a,uint32(n)+8)=o
P=int32(*_u8(a,uint32(b)+4))
if P&64!=0{d=l1
goto b
}
Q= *_i32(a,uint32(b))
p=Q-1
*_i32(a,uint32(b))=p
if p!=0{d=l1
goto b
}
Fn11415(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=l1
goto b
m:o=6
goto n
a:return 0
g:S= *_i32(a,uint32(l1)+12)
q=l0+S
*_i32(a,uint32(q))=b
T= *_i32(a,uint32(b)+4)
if T&64!=0{goto o
}
r=262
p: *_i32(a,uint32(q)+8)=r
d=l1
goto b
o:r=6
goto p
d:z=g+i
f=Fn11462(m,(z+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(f)+16)=z
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
A=f+20
k= *_i32(a,uint32(b)+16)
if k!=0{goto q
}
r:ab= *_i32(a,uint32(c)+16)
B=ab+1
if B!=0{goto s
}
t: *_i32(a,uint32(f)+4)=t|22
ac= *_i32(a,uint32(l1)+12)
C=l0+ac
*_i32(a,uint32(C))=f
*_i32(a,uint32(C)+8)=262
ad=int32(*_u8(a,uint32(b)+4))
if ad&64!=0{d=l1
goto b
}
ae= *_i32(a,uint32(b))
D=ae-1
*_i32(a,uint32(b))=D
if D!=0{d=l1
goto b
}
Fn11415(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=l1
goto b
i:x=20
base.MemoryCopy(m,e+g+x,c+x,w)
goto j
q:base.MemoryCopy(m,A,b+20,k)
goto r
s:base.MemoryCopy(m,A+k,c+20,B)
goto t
k:Fn12086(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
E=28089048
goto l
}
func Fn12363(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,c,F,i,g,t,u,G,H,b,j,I,J,k int32
var K,L,N,d,l,O,P,h,Q,R,S,T,n,v,U,V int32
var e,o,W,X,Y,Z,aa,ab,f,ac,p,ad,ae,q,w,af int32
var ag,ah,ai,x,aj,ak,al,r,am,y,an,z,ao,ap,aq,s int32
var ar,A,as,B,at,au,av int32
_=aa
C=m.G0
D=m.G4
if C-D<65536{goto j
}
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
F= *_i32(a,uint32(l1)+8)
i=l0+F
g= *_i32(a,uint32(l1)+32)
t=int32(*_u8(a,uint32(l1)+53))
if t&6!=0{goto k
}
switch t-1{case 0:goto l
default:b=0
case 7:goto m
}
d:j= *_i32(a,uint32(l0)+16)
I=int32(*_u8(a,uint32(i)+8))
if I==6{goto n
}
k=Fn13649(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k!=0{d=k
l=k
goto f
}
L=int32(*_u8(a,uint32(l1)+27))
if L&6==0{goto b
}
N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+N)+8)=0
b:ak=int32(*_u8(a,uint32(l1)+53))
if ak&6==0{goto e
}
al= *_i32(a,uint32(l1)+32)
r=l0+al
am=int32(*_u8(a,uint32(r)+9))
if am==0{goto e
}
y= *_i32(a,uint32(r))
an= *_i32(a,uint32(y))
z=an-1
*_i32(a,uint32(y))=z
if z!=0{goto e
}
ao= *_i32(a,uint32(r))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:aq= *_i32(a,uint32(l1)+8)
s=l0+aq
ar=int32(*_u8(a,uint32(s)+9))
if ar==0{goto g
}
A= *_i32(a,uint32(s))
as= *_i32(a,uint32(A))
B=as-1
*_i32(a,uint32(A))=B
if B!=0{goto g
}
at= *_i32(a,uint32(s))
Fn13802(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
g:av= *_i32(a,uint32(l0))
m.G0=c+16
return av+56
j:base.Wasm_trap_unreachable()
for{}
k:b=l0+g
goto d
m:u=l0+g
G=int32(*_u8(a,uint32(u)+8))
if G!=0{b=u
goto d
}
Fn12090(m,g,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=28089048
goto d
l:b=g
goto d
a:return 0
f:O= *_i32(a,uint32(j)+20)
P= *_i32(a,uint32(O)+36)
h=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,l,2,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if h!=0{goto o
}
Fn12359(m,j,l,c,b,l1,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:if d==0{goto b
}
ah=int32(*_u8(a,uint32(d)+4))
if ah&64!=0{goto b
}
ai= *_i32(a,uint32(d))
x=ai-1
*_i32(a,uint32(d))=x
if x!=0{goto b
}
Fn11415(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
n:J= *_i32(a,uint32(i))
d=0
l=J
goto f
o:R=int32(*_u8(a,uint32(h)+8))
switch R-10{case 0:goto p
default:e=h
case 5:goto q
}
r:o= *_i32(a,uint32(c)+8)
if o==0{goto h
}
W= *_i32(a,uint32(o)+28)
if W&33554431==0{goto h
}
Fn12358(m,o,e,b,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=e
i:ac=int32(*_u8(a,uint32(l1)+27))
if ac==0{goto c
}
p= *_i32(a,uint32(f))
ad= *_i32(a,uint32(f)+4)
ae= *_i32(a,uint32(l1)+12)
q=l0+ae
w= *_i32(a,uint32(f)+8)
*_i32(a,uint32(q)+8)=w
*_i32(a,uint32(q)+4)=ad
*_i32(a,uint32(q))=p
if w&65280==0{goto c
}
af= *_i32(a,uint32(p))
*_i32(a,uint32(p))=af+1
goto c
p:n= *_i32(a,uint32(h))
v=n+8
U= *_i32(a,uint32(n)+24)
if U==0{e=v
goto r
}
Fn12339(m,n,b,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=v
goto i
q:S=int32(*_u8(a,uint32(l1)+27))
if S==0{goto c
}
T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+T)+8)=1
goto c
h:Y= *_i32(a,uint32(l1)+16)
Z= *_i32(a,uint32(Y<<2)+uint32(_consts[77]))
aa=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f=e
goto i
}
func Fn12609(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,U,b,B,d,V,W,o,e,X,p,f,Y,c int32
var C,D,Z,q,aa,ab,ac,ad,ae,r,af,s,ag,E,ah,ai int32
var aj,ak,F,al,g,G,am,H,an,t,i,u,ao,I,v,J int32
var j,k,K,ap,aq,L,w,N,x,l,O,ar,as,y,at,au int32
var av,h,aw,ax,n,ay,az,aA,aB,aC,z,P,A,aD,aE,aF int32
var aG int32
var Q,aH,aI int64
R=m.G0
S=m.G4
if R-S<65536{goto j
}
T=m.G0
m.G0=T-32
*_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l1)+12)
b=l0+U
B= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(d)+16)
W= *_i32(a,uint32(l0)+40)
o= *_i32(a,uint32(l1)+16)
e=W+o&-4
X= *_i32(a,uint32(e))
if V==X{goto k
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:O= *_i32(a,uint32(B))
ar= *_i32(a,uint32(d)+20)
as= *_i32(a,uint32(ar)+36)
y=m.T0[as].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,O,1,e)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if y==0{goto l
}
aC=int32(*_u8(a,uint32(y)+8))
if aC!=15{z=y
goto e
}
*_i32(a,uint32(b)+8)=15
a:aF= *_i32(a,uint32(l0))
aG=m.G0
m.G0=aG+32
return aF+28
j:base.Wasm_trap_unreachable()
for{}
k:p= *_i32(a,uint32(e)+4)
if 16<=p{goto m
}
if 0<p{goto c
}
g= *_i32(a,uint32(d)+24)
if g==0{goto c
}
G= *_i32(a,uint32(g))
if 2<=uint32(G){goto n
}
t=g
o:i= *_i32(a,uint32(B))
u= *_i32(a,uint32(t)+16)
ao= *_i32(a,uint32(t)+12)
Q= *_i64(a,uint32(i)+8)
I= *_i32(a,uint32(u+(ao|base.I32_wrap_i64(Q))<<2))
if I== -1{goto p
}
v=I+u
J= *_i32(a,uint32(v)+24)
if J==i{x=v
goto f
}
j=v
k=J
q:aH= *_i64(a,uint32(j)+16)
if aH!=Q{goto d
}
if k==0{goto d
}
K= *_i32(a,uint32(k)+16)
ap= *_i32(a,uint32(i)+16)
if K!=ap{goto d
}
aq=Fn37983(m,k+20,i+20,K)
a=m.M
if aq==0{x=j
goto f
}
d:L= *_i32(a,uint32(j)+12)
if L== -1{goto r
}
w=L+u
N= *_i32(a,uint32(w)+24)
if N!=i{j=w
k=N
goto q
}
x=w
f:l=x
g:if l==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
goto a
m:f=p+d
Y=int32(*_u8(a,uint32(f)+8))
if Y==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
c= *_i32(a,uint32(e)+8)
if c==0{goto a
}
C= *_i32(a,uint32(c)+4)
if C&7296==0{goto h
}
if C&128==0{goto s
}
t:af=int32(*_u8(a,uint32(f)+8))
if af==8{goto u
}
ai=int32(*_u8(a,uint32(c)+4))
if ai&128!=0{goto v
}
Fn12056(m,c,8411317)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
w: *_i32(a,uint32(b)+8)=15
goto a
h:F=o&3
if F==0{goto a
}
Fn12089(m,b,f,c,F)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto a
s:D= *(*int32)(unsafe.Add(a,_consts[78]))
if D==0{goto x
}
q=D
y:aa= *_i32(a,uint32(c)+20)
if q==aa{goto z
}
ab=int32(*_u8(a,uint32(c)+5))
if ab&8==0{goto A
}
ac= *_i32(a,uint32(c)+32)
ad= *_i32(a,uint32(ac)+20)
ae=Fn13547(m,ad,q)
a=m.M
r=ae
i:if r!=0{goto h
}
goto t
x:Z=Fn12017(m)
a=m.M
q=Z
goto y
z:r=1
goto i
A:r=0
goto i
u:s= *_i32(a,uint32(f))
ag= *_i32(a,uint32(f)+4)
E= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=ag
*_i32(a,uint32(b))=s
if E&65280==0{goto a
}
ah= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ah+1
goto a
v:Fn12054(m,c)
a=m.M
aj=m.ExcPending
if aj==0{goto w
}
b:return 0
n:am=int32(*_u8(a,uint32(g)+4))
if am&64==0{goto B
}
C:H=Fn13279(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(d)+24)=H
t=H
goto o
B: *_i32(a,uint32(g))=G-1
goto C
p:l=0
goto g
r:l=0
goto g
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=z
P=o&3
if P==0{goto a
}
A= *_i32(a,uint32(e)+8)
if A==0{goto a
}
aD= *_i32(a,uint32(A)+28)
if aD&33554431==0{goto a
}
Fn12089(m,b,z,A,P)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto a
l:au= *_i32(a,uint32(d)+20)
av= *_i32(a,uint32(au)+20)
h=m.T0[av].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,O,1,e,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if b==h{goto D
}
aB= *(*int32)(unsafe.Add(a,_consts[2]))
if aB==0{z=h
goto e
}
*_i32(a,uint32(b)+8)=15
goto a
D:ax=int32(*_u8(a,uint32(h)+8))
if ax!=10{goto a
}
n= *_i32(a,uint32(h))
ay= *_i32(a,uint32(n))
if ay!=1{goto a
}
aI= *_i64(a,uint32(n)+8)
az= *_i32(a,uint32(n)+16)
*_i32(a,uint32(h)+8)=az
*_i64(a,uint32(h))=aI
Fn11458(m,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
goto a
goto a
}
func Fn13169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,f,k,F,c,o,G,h,H,I,J,K,L,l,p,q int32
var r,s,t,n,u,N,v,g,O,b,d,P,w,Q,x,R int32
var S,T,U,V,y,W,z,X,Y,Z,aa,A,ab,B,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al int32
var am,i,j,C,D,e int64
_,_=S,X
E=m.G0
f=E-16
m.G0=f
k= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0)+12)
if l1!=0{goto g
}
c=f
h:o= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+8)=o
*_i32(a,uint32(c)+4)=F
*_i32(a,uint32(c))=k
if o&65280!=0{goto i
}
j:h=l0+8
H=int32(*_u8(a,uint32(l2)+24))
if H&1==0{goto k
}
Fn13704(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l:K=int32(*_u8(a,uint32(l0)+16))
if K!=5{goto d
}
L=int32(*_u8(a,uint32(c)+8))
if L!=4{goto d
}
l= *_i32(a,uint32(l0)+24)
if l==0{goto e
}
if l&1==0{goto m
}
p=l& -2
q= *_i32(a,uint32(p))
if q==0{goto e
}
r=p+8
s=r
t=r+q<<2
n:n=s
o:u= *_i32(a,uint32(n))
N=int32(*_u8(a,uint32(u)+28))
if N&32==0{g=u
goto p
}
v=n+4
if uint32(v)<uint32(t){n=v
goto o
}
e:g=0
p:if g==0{goto c
}
O=m.G0
b=O-48
m.G0=b
am= *_i64(a,uint32(g)+24)
*_i64(a,uint32(b)+32)=am
d=Fn11835(m,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
w= *_i32(a,uint32(g)+8)
Q= *_i32(a,uint32(g)+20)
x= *_i32(a,uint32(Q)+4)
R=int32(*_u8(a,uint32(l2)+24))
if R&1==0{goto q
}
X=Fn11837(m,w,b+44,b+40,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+16)=x
Z= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+20)=Z
*_i32(a,uint32(b)+24)=d
Fn13878(m,8882939,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j=int64(-9223372036854775807-1)
A= *_i32(a,uint32(d)+4)
if A&64!=0{e=j
goto b
}
ab= *_i32(a,uint32(d))
B=ab-1
*_i32(a,uint32(d))=B
if B!=0{e=j
goto b
}
if A&128!=0{D=j
goto f
}
C=j
r:Fn11415(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
e=C
b:m.G0=b+48
*_i32(a,uint32(l0)+16)=4
*_i64(a,uint32(l0)+8)=e
c:m.G0=f+16
return
g:c=l1
goto h
i:G= *_i32(a,uint32(k))
*_i32(a,uint32(k))=G+1
goto j
k:Fn13702(m,h)
a=m.M
I=m.ExcPending
if I==0{goto l
}
a:return
d:ad= *_i32(a,uint32(l3)+12)
ae= *_i32(a,uint32(ad)+4)
af=Fn12091(m,l0,h,int32(uint32(ae)>>31))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto s
}
if c!=f{goto c
}
Fn13803(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
m:s=l0+24
t=l0+28
goto n
f:Fn38023(m,d)
a=m.M
e=D
goto b
q:S=Fn11837(m,w,b+44,b+40,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b))=x
U= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+4)=U
*_i32(a,uint32(b)+8)=d
Fn13878(m,8882779,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=9223372036854775807
y= *_i32(a,uint32(d)+4)
if y&64!=0{e=i
goto b
}
W= *_i32(a,uint32(d))
z=W-1
*_i32(a,uint32(d))=z
if z!=0{e=i
goto b
}
if y&128==0{C=i
goto r
}
D=i
goto f
s:Fn13803(m,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(c)+4)
ak= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+16)=ak
*_i32(a,uint32(l0)+12)=aj
*_i32(a,uint32(l0)+8)=ai
*_i32(a,uint32(c)+8)=0
goto c
}
func Fn13187(m*base.Module,l0 int32){a:=m.M
var u,v,i,b,f,c,w,x,k,j,y,z,l,A,B,C int32
var D,E,F,G,H,I,J,n,K,L,o,N,O,P,g,Q int32
var R,e,S,T,U,V,W,X,Y,Z,aa,ab,p,ac,ad,q int32
var ae,h,r,d,s,af,ag int32
var ah,ai,aj,t,ak,al,am,an int64
_,_,_,_=A,L,N,O
u=m.G0
v=m.G4
if u-v<65536{goto c
}
i=m.G0
b=i+ -64
m.G0=b
f= *_i32(a,uint32(l0))
c= *(*int32)(unsafe.Add(a,_consts[79]))
w= *_i32(a,uint32(c)+20)
if w==3{goto d
}
e:k= *(*int32)(unsafe.Add(a,_consts[80]))
if k!=0{goto f
}
g:A=28089404
B= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(c)+24)=B
C= *_i32(a,uint32(f)+24)
*(*int32)(unsafe.Add(a,_consts[81]))=C
D= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(b)+20)=D
ah= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+24)=ah
ai= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+32)=ai
E= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+40)=E
F= *(*int32)(unsafe.Add(a,_consts[86]))
*_i32(a,uint32(b)+44)=F
G= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+48)=G
H= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(b)+52)=H
I= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(b)+56)=I
J= *(*int32)(unsafe.Add(a,_consts[89]))
*_i32(a,uint32(b)+60)=J
n=1
*_i32(a,uint32(f)+20)=n
*_i32(a,uint32(c)+28)=i+ -44
K= *_i32(a,uint32(c)+20)
if K==n{goto h
}
i:L=28090408
*(*int32)(unsafe.Add(a,_consts[79]))=f
*_i32(a,uint32(l0))=c
o= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[90]))=l0
N=28151216
O=27832096
P= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[92]))=P
*(*int32)(unsafe.Add(a,_consts[91]))=o
m.Gophper.Fiber_switch(m,o-1)
a=m.M
aj= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(i+-52))=aj
g= *_i32(a,uint32(b)+16)
t= *_i64(a,uint32(g))
*_i64(a,uint32(l0))=t
ak= *_i64(a,uint32(g)+8)
*_i64(a,uint32(l0)+8)=ak
al= *_i64(a,uint32(g)+16)
*_i64(a,uint32(l0)+16)=al
am= *_i64(a,uint32(g)+24)
*_i64(a,uint32(l0)+24)=am
Q= *_i32(a,uint32(b)+32)
*(*int32)(unsafe.Add(a,_consts[84]))=Q
an= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[83]))=an
R= *_i32(a,uint32(b)+20)
*(*int32)(unsafe.Add(a,_consts[82]))=R
*(*int32)(unsafe.Add(a,_consts[79]))=c
e=base.I32_wrap_i64(t)
S= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e))=S
T= *_i32(a,uint32(b)+36)
*(*int32)(unsafe.Add(a,_consts[62]))=T
U= *_i32(a,uint32(b)+40)
*(*int32)(unsafe.Add(a,_consts[85]))=U
V= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[86]))=V
W= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[60]))=W
X= *_i32(a,uint32(b)+52)
*(*int32)(unsafe.Add(a,_consts[87]))=X
Y= *_i32(a,uint32(b)+56)
*(*int32)(unsafe.Add(a,_consts[88]))=Y
Z= *_i32(a,uint32(b)+60)
*(*int32)(unsafe.Add(a,_consts[89]))=Z
aa= *_i32(a,uint32(e)+20)
if aa==3{goto j
}
k:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn13610(m)
a=m.M
x=m.ExcPending
if x==0{goto e
}
b:return
f:j=k
l:y= *_i32(a,uint32(j)+8)
m.T0[y].(func(*base.Module,int32,int32))(m,c,f)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
l= *_i32(a,uint32(j))
if l!=0{j=l
goto l
}
goto g
h: *_i32(a,uint32(c)+20)=2
goto i
j:Fn13615(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
p= *_i32(a,uint32(e)+12)
if p!=0{goto m
}
n:ad= *_i32(a,uint32(e))
Fn14133(m,ad)
a=m.M
q= *_i32(a,uint32(e)+16)
ae= *(*int32)(unsafe.Add(a,_consts[93]))
if ae==0{goto o
}
p:af= *_i32(a,uint32(q))
Fn38023(m,af)
a=m.M
Fn11415(m,q)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto k
m:m.T0[p].(func(*base.Module,int32))(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto n
o:h=int32(*(*int16)(unsafe.Add(a,_consts[94])))
if h!=0{goto q
}
*(*int32)(unsafe.Add(a,_consts[10]))=28
d= -1
a:if base.I32_popcnt(d)!=1{goto r
}
s=d
s: *(*int32)(unsafe.Add(a,_consts[93]))=s
goto p
q:if-2<h{goto t
}
switch h&255-1{case 0:r=200809
goto u
case 1:goto v
default:case 3:goto w
case 5,6:goto x
case 9:goto y
case 10:goto z
}
t:r=h
u:d=r
goto a
y:d=0
goto a
x:d=1
goto a
z:d=2147483647
goto a
w:d=65536
goto a
v:d=131072
goto a
r:s=4096
goto s
}
func Fn13485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,W,l,A,t,u,b,B,g,X,C,D,Y,E,v,F int32
var w,h,G,n,c,o,H,d,Z,I,J,aa,K,L,N,e int32
var i,O,f,p,P,Q,q,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,R,am,S,an,ao,T,U,j,r,x,y,k,ap,V int32
var s int32
_,_,_,_=ab,ae,ag,aj
z=0
W=m.G0
l=W-16
m.G0=l
A= *_i32(a,uint32(l0))
t=A+20
u= *_i32(a,uint32(A)+16)
b=t+u
if l3==z{goto j
}
h=t
G=z
k:if uint32(b)<uint32(h){k=h
goto a
}
n=h
c=h
o=G
l:H=0
if uint32(b)<=uint32(c){e=H
i=H
goto b
}
d=c
m:Z=int32(*_u8(a,uint32(d)))
switch Z-10{case 0:goto n
default:case 3:goto o
}
L=d+1
if L!=b{d=L
goto m
}
N=0
e=N
i=N
b:if e!=0{goto p
}
O=b
q:if l4!=0{goto r
}
f=e
s:if l1==0{j=c
goto c
}
if c==f{j=c
goto c
}
p=1
t:P=p+c
Q=P-1
if b!=Q{goto u
}
v:ab=28088592
ac= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=ac+o
*_i32(a,uint32(l))=l1
ad= *(*int32)(unsafe.Add(a,_consts[96]))
ae=Fn11991(m,ad,0,9537787,l)
a=m.M
af=m.ExcPending
if af!=0{goto d
}
w:al=int32(*_u8(a,uint32(l0)+9))
if al==0{goto g
}
R= *_i32(a,uint32(l0))
am= *_i32(a,uint32(R))
S=am-1
*_i32(a,uint32(R))=S
if S!=0{goto g
}
an= *_i32(a,uint32(l0))
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
g:T=0
*_i32(a,uint32(l0)+8)=T
s=T
e:m.G0=l+16
return s
j:if u==0{goto x
}
B=u
g=t
y:X=int32(*_u8(a,uint32(g)))
switch X-10{case 0:goto z
default:case 3:goto A
}
v=1
F=B-v
if F!=0{B=F
g=g+v
goto y
}
s=v
goto e
x:s=1
goto e
f:h=w+g
G=1
goto k
z:w=1
goto f
A:C=1
D=g+C
if uint32(b)<=uint32(D){w=C
goto f
}
Y=int32(*_u8(a,uint32(D)))
if Y==10{goto B
}
E=1
C:w=E
goto f
B:E=2
goto C
a:ap=0
*_u8(a,uint32(k))=uint8(ap)
V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+16)=k-V-20
s=1
goto e
D:k=y
goto a
n:e=d
i=1
goto b
o:I=1
J=d+I
if uint32(b)<=uint32(J){e=d
i=I
goto b
}
aa=int32(*_u8(a,uint32(J)))
if aa==10{goto E
}
K=1
F:e=d
i=K
goto b
E:K=2
goto F
p:O=e
goto q
r:f=O
goto s
c:if b==j{k=n
goto a
}
if f!=0{goto G
}
r=b
H:x=r-j
if x!=0{goto I
}
J:y=x+n
if uint32(b)<uint32(r){k=y
goto a
}
if f!=0{n=y
c=r
o=o+1
goto l
}
goto D
K:j=U+c-1
goto c
h:U=p+1
if uint32(p)<uint32(l1){goto L
}
M:goto K
i:if l2==0{goto N
}
if q!=9{goto h
}
O:ag=28088592
ah= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=ah+o
ai= *(*int32)(unsafe.Add(a,_consts[96]))
aj=Fn11970(m,ai,9023316,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
goto w
u:q=int32(*_u8(a,uint32(Q)))
if q==9{goto i
}
if q==32{goto i
}
goto v
d:return 0
N:if q==32{goto O
}
goto h
L:if f!=P{p=U
goto t
}
goto M
G:r=f+i
goto H
I:base.MemoryCopy(m,n,j,x)
goto J
}
func Fn13962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var F,n,b,aa,ab,ac,o,p,q,G,H,I,r,J,s,t int32
var K,ad,L,N,u,c,v,d,ae,O,af,P,w,Q,j,R int32
var x,y,e,f,S,ag,z,T,ah,U,V,A,g,B,k,ai int32
var l,aj,W,C,ak,X,Y,D,h,E,i,al,Z,am int32
F=l0+l1&127<<2
n= *_i32(a,uint32(F))
if n!=0{goto c
}
d:w= *_i32(a,uint32(l0)+516)
Q= *_i32(a,uint32(w))
if uint32(Q)<128{goto e
}
j=Fn38022(m,3592)
a=m.M
*_i32(a,uint32(j)+4)=w
R=0
*_i32(a,uint32(j))=R
*_i32(a,uint32(l0)+516)=j
x=j
y=R
f:e=x+y*28
*_i32(a,uint32(e)+28)=n
f=e+8
*_i32(a,uint32(F))=f
S=1
*_i32(a,uint32(x))=y+S
*_i32(a,uint32(e)+12)=l3
*_i32(a,uint32(e)+8)=l1
ag= *_i32(a,uint32(l0)+512)
*_i32(a,uint32(l0)+512)=f
*_i32(a,uint32(e)+32)=ag
z= *_i32(a,uint32(l0)+520)
T= *_i32(a,uint32(z))
ah= *_i32(a,uint32(z)+4)
if uint32(ah)<=uint32(T+l3+S){goto g
}
k=T
h:if l3!=0{goto i
}
j:ai=0
*_u8(a,uint32(l3+k))=uint8(ai)
*_i32(a,uint32(f)+12)=l5
*_i32(a,uint32(f)+8)=k
l= *_i32(a,uint32(l0)+520)
aj= *_i32(a,uint32(l))
W=1
C=aj+l3+W
*_i32(a,uint32(l))=C
ak= *_i32(a,uint32(l)+4)
if uint32(ak)<=uint32(C+l5+W){goto k
}
i=C
l:if l5!=0{goto m
}
n:al=0
*_u8(a,uint32(i+l5))=uint8(al)
Z= *_i32(a,uint32(l0)+520)
am= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=am+l5+1
*_i32(a,uint32(f)+16)=i
return i
c:b=n
o:aa= *_i32(a,uint32(b))
if aa!=l1{goto a
}
ab= *_i32(a,uint32(b)+4)
if ab!=l3{goto a
}
ac= *_i32(a,uint32(b)+8)
o=0
if l3==o{s=o
goto b
}
p=ac
q=l2
G=l3
p:H=int32(*_u8(a,uint32(p)))
I=int32(*_u8(a,uint32(q)))
if H==I{goto q
}
s=H-I
b:if s!=0{goto a
}
*_i32(a,uint32(b)+12)=l5
t= *_i32(a,uint32(l0)+520)
K= *_i32(a,uint32(t))
ad= *_i32(a,uint32(t)+4)
if uint32(ad)<=uint32(K+l5+1){goto r
}
d=K
s:if l5!=0{goto t
}
u:ae=0
*_u8(a,uint32(d+l5))=uint8(ae)
O= *_i32(a,uint32(l0)+520)
af= *_i32(a,uint32(O))
*_i32(a,uint32(O))=af+l5+1
*_i32(a,uint32(b)+16)=d
return d
a:P= *_i32(a,uint32(b)+20)
if P!=0{b=P
goto o
}
goto d
q:r=1
J=G-r
if J!=0{p=p+r
q=q+r
G=J
goto p
}
s=o
goto b
r:L=4096
N=l5+1
if uint32(N)<=uint32(L){goto v
}
u=N
w:c=Fn38022(m,u+15)
a=m.M
*_i32(a,uint32(c)+8)=t
*_i32(a,uint32(l0)+520)=c
v=c+12
*_i32(a,uint32(c))=v
*_i32(a,uint32(c)+4)=v+u
d=v
goto s
v:u=L
goto w
t:base.MemoryCopy(m,d,l4,l5)
goto u
e:x=w
y=Q
goto f
g:U=4096
V=l3+1
if uint32(V)<=uint32(U){goto x
}
A=V
y:g=Fn38022(m,A+15)
a=m.M
*_i32(a,uint32(g)+8)=z
*_i32(a,uint32(l0)+520)=g
B=g+12
*_i32(a,uint32(g))=B
*_i32(a,uint32(g)+4)=B+A
k=B
goto h
x:A=U
goto y
i:base.MemoryCopy(m,k,l2,l3)
goto j
k:X=4096
Y=l5+1
if uint32(Y)<=uint32(X){goto z
}
D=Y
A:h=Fn38022(m,D+15)
a=m.M
*_i32(a,uint32(h)+8)=l
*_i32(a,uint32(l0)+520)=h
E=h+12
*_i32(a,uint32(h))=E
*_i32(a,uint32(h)+4)=D+E
i=E
goto l
z:D=X
goto A
m:base.MemoryCopy(m,i,l4,l5)
goto n
}
func Fn14602(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,b,w,Q,x,y,R,z,A,S,T,k,U,B int32
var C,g,e,V,D,W,n,X,E,o,Y,l,F,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,c,an,d,i,j int32
var p,G,ao,ap,aq,ar,as,q,r,s,t,at,au,H,u,av int32
var aw,I,J,v,K,ax,ay,L,h int32
var f int64
N=m.G0
O=m.G4
if N-O<65536{goto j
}
P=m.G0
b=P+ -64
m.G0=b
f=0
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
w= *_i32(a,uint32(l0)+916)
if uint32(w)<=127{goto k
}
x=0
l:if x==0{goto f
}
m:y= *_i32(a,uint32(l0)+916)
if uint32(y)<=127{goto n
}
z=0
o:if z!=0{goto f
}
A= *_i32(a,uint32(l0)+920)
if A!=0{goto p
}
k= -1
q: *_i32(a,uint32(l0)+916)=k
if uint32(k)<=127{goto r
}
B=0
s:if B!=0{goto m
}
f:C= *_i32(a,uint32(l0)+916)
if C== -1{l=0
goto d
}
g=0
e=C
t:if uint32(e)<=127{goto u
}
D=0
v:if D!=0{l=g
goto d
}
if 127<uint32(e){n=e
goto g
}
W= *_i32(a,uint32(e<<2)+uint32(_consts[97]))
if W&64==0{n=e
goto g
}
n=e+32
g: *_u8(a,uint32(g+b))=uint8(n)
X= *_i32(a,uint32(l0)+916)
if X== -1{goto h
}
E= *_i32(a,uint32(l0)+920)
if E==0{goto w
}
o=Fn14467(m,E)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l0)+916)=o
if 60<uint32(g){goto h
}
if o!= -1{g=g+1
e=o
goto t
}
h:l=g+1
d:F=0
*_u8(a,uint32(l+b))=uint8(F)
Z=Fn14444(m,b,8817607)
a=m.M
if Z==F{c=23817200
goto a
}
aa=Fn14444(m,b,9426785)
a=m.M
if aa==0{c=23817212
goto a
}
ab=Fn14444(m,b,9417986)
a=m.M
if ab==0{c=23817224
goto a
}
ac=Fn14444(m,b,9366198)
a=m.M
if ac==0{c=23817236
goto a
}
ad=Fn14444(m,b,9118166)
a=m.M
if ad==0{c=23817248
goto a
}
ae=Fn14444(m,b,9406865)
a=m.M
if ae==0{c=23817260
goto a
}
af=Fn14444(m,b,9368257)
a=m.M
if af==0{c=23817272
goto a
}
ag=Fn14444(m,b,8956711)
a=m.M
if ag==0{c=23817284
goto a
}
ah=Fn14444(m,b,8996192)
a=m.M
if ah==0{c=23817296
goto a
}
ai=Fn14444(m,b,9382076)
a=m.M
if ai==0{c=23817308
goto a
}
aj=Fn14444(m,b,9384744)
a=m.M
if aj==0{c=23817320
goto a
}
ak=Fn14444(m,b,8573942)
a=m.M
if ak==0{c=23817332
goto a
}
al=Fn14444(m,b,9408296)
a=m.M
if al==0{c=23817344
goto a
}
am=Fn14444(m,b,8436996)
a=m.M
if am!=0{d= -1
goto x
}
c=23817356
a:an= *_i32(a,uint32(c))
d=an
x:if 0<=d{goto y
}
ar= *_i32(a,uint32(l1)+8)
Fn14612(m,l0,ar)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
h=0
c:m.G0=b- -64
return h
j:base.Wasm_trap_unreachable()
for{}
k:Q= *_i32(a,uint32(w<<2)+uint32(_consts[97]))
x=int32(uint32(Q)>>3)&1
goto l
n:R= *_i32(a,uint32(y<<2)+uint32(_consts[97]))
z=int32(uint32(R)>>4)&1
goto o
p:S=Fn14467(m,A)
a=m.M
T=m.ExcPending
if T==0{k=S
goto q
}
b:return 0
r:U= *_i32(a,uint32(k<<2)+uint32(_consts[97]))
B=int32(uint32(U)>>3)&1
goto s
u:V= *_i32(a,uint32(e<<2)+uint32(_consts[97]))
D=int32(uint32(V)>>3)&1
goto v
w: *_i32(a,uint32(l0)+916)= -1
l=g+1
goto d
e:if q!=8{h=i
goto c
}
if 13<uint32(d){h=i
goto c
}
r=int32(*_u8(a,uint32(d)+uint32(_consts[98])))
s=int32(*_u8(a,uint32(d)+uint32(_consts[99])))
t= *_i32(a,uint32(l0)+uint32(_consts[100]))
if t!=0{goto z
}
*_i32(a,uint32(l0)+104)=d
A: *_i32(a,uint32(l0)+208)=r
L=l0+312
B: *_i32(a,uint32(L))=s
h=i
goto c
C: *_i32(a,uint32(p))=d
q=j
goto e
y:i=1
j= *_i32(a,uint32(l1))
if 103<uint32(j){h=i
goto c
}
p=l0+72+j<<2
G= *_i32(a,uint32(l0)+uint32(_consts[100]))
if G==0{goto C
}
ao= *_i32(a,uint32(p))
*_i32(a,uint32(p))=d
if d==ao{q=j
goto e
}
m.T0[G].(func(*base.Module,int32,int32))(m,l0,j<<5+24002304)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq= *_i32(a,uint32(l1))
q=aq
goto e
i:ax= *_i32(a,uint32(v))
*_i32(a,uint32(v))=s
if s==ax{h=i
goto c
}
m.T0[K].(func(*base.Module,int32,int32))(m,l0,24004224)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
h=i
goto c
D:m.T0[u].(func(*base.Module,int32,int32))(m,l0,24003392)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
I=l0+312
J= *_i32(a,uint32(l0)+uint32(_consts[100]))
if J==0{L=I
goto B
}
v=I
K=J
goto i
z:at= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=d
if d!=at{goto E
}
u=t
F:av= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l0)+208)=r
if av!=r{goto D
}
v=l0+312
K=u
goto i
E:m.T0[t].(func(*base.Module,int32,int32))(m,l0,24002560)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
H= *_i32(a,uint32(l0)+uint32(_consts[100]))
if H==0{goto A
}
u=H
goto F
}
func Fn14852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,o,k,b,Z,x,y,aa,p,ab,z,ac,A,B,l,C int32
var ad,D,c,E,ae,F,af,ag,G,H,I,J,q,K,r,L int32
var d,e,N,s,O,ah,ai,P,Q,n,R,t,S,T,U,f int32
var j,aj,ak,V,g,u,al,am,W,h,i,X,Y,v int32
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
j:ab= *_i32(a,uint32(l0)+192)
z=32-ab
ac= *_i32(a,uint32(l0)+196)
A= *_i32(a,uint32(l0)+92)
B= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(l){goto a
}
C= -1
ad= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(l){goto k
}
D=b
l:c=l
m:E=2
ae= *_i32(a,uint32(c+k))
F=A+int32(uint32(ae*-1640531535)>>(uint(z)%32))<<(uint(E)%32)
af= *_i32(a,uint32(F))
*_i32(a,uint32(B+c&int32(int64(C<<(uint(w)%32))^int64(C))<<(uint(E)%32)))=af
*_i32(a,uint32(F))=c
if ad!=0{goto a
}
if c!=D-1{c=c+1
goto m
}
a: *_i32(a,uint32(l0)+28)=b
ag= *_i32(a,uint32(l1))
G= *_i32(a,uint32(A+int32(uint32(ag*-1640531535)>>(uint(z)%32))<<2))
if uint32(G)<uint32(p){v=3
goto b
}
H=int32(1)<<(uint(w)%32)
I=b-H
if uint32(I)<=uint32(b){goto n
}
J=0
o:q=1
K=4
r=3
L=l2-r
d=G
e=r
N=q<<(uint(ac)%32)
p:s=d+k
O=3
ah= *_i32(a,uint32(s+e-O))
ai= *_i32(a,uint32(l1+e-O))
if ah!=ai{i=e
goto c
}
if uint32(L)<=uint32(l1){goto q
}
P= *_i32(a,uint32(s))
Q= *_i32(a,uint32(l1))
if P==Q{goto r
}
h=int32(uint32(base.I32_ctz(P^Q))>>3)
d:if uint32(h)<=uint32(e){i=e
goto c
}
*_i32(a,uint32(l3))=b+r-d
if l1+h==l2{v=h
goto b
}
i=h
c:if uint32(d)<=uint32(J){goto s
}
X=N-1
if X==0{goto t
}
Y= *_i32(a,uint32(B+d&(H-q)<<2))
if uint32(p)<=uint32(Y){d=Y
e=i
N=X
goto p
}
v=i
b:return v
g:y=b-x
goto h
i:p=o
goto j
k:D=l
goto l
n:J=I
goto o
e:if uint32(l2-q)<=uint32(f){g=f
u=j
goto f
}
aj=int32(*_u16(a,uint32(j)))
ak=int32(*_u16(a,uint32(f)))
if aj!=ak{g=f
u=j
goto f
}
V=2
g=f+V
u=j+V
f:if uint32(g)<uint32(l2){goto u
}
W=g
v:h=W-l1
goto d
q:f=l1
j=s
goto e
r:n=0
w:R=n+(d+(k+K))
t=l1+K+n
if uint32(L)<=uint32(t){f=t
j=R
goto e
}
S=n+4
T= *_i32(a,uint32(R))
U= *_i32(a,uint32(t))
if T==U{n=S
goto w
}
h=int32(uint32(base.I32_ctz(U^T))>>3)+S
goto d
u:al=int32(*_u8(a,uint32(u)))
am=int32(*_u8(a,uint32(g)))
W=g+base.B2i32(al==am)
goto v
s:return i
t:return i
}
func Fn15151(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32)int32{a:=m.M
var b,J,g,K,q,L,N,r,O,P,s,Q,R,t,S,T int32
var u,U,V,v,W,X,Y,Z,aa,ab,c,w,ac,e,x,ad int32
var i,j,h,y,ae,k,z,af,A,ag,B,ah,ai,C,aj,ak int32
var D,al,am,E,an,ao,F,ap,aq,G,H,I,l,n,o,p int32
var ar,as,at,au,av,aw,ax,ay,az,aA,f int32
var d int64
b=0
J=m.G0
g=J-16
m.G0=g
if l4==b{goto i
}
if l13==0{goto j
}
Z=Fn15593(m,g+12,l13,l14)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{l=b
n=b
o=b
p=b
goto d
}
ab= *_i32(a,uint32(g)+12)
c=ab
k:if c==0{goto l
}
if l6==0{e=b
goto e
}
w=Fn15578(m,l6)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if w!=0{e=w
goto e
}
i=c
j=0
f:G=i
H=j
I=0
m:l=G
n=H
o=I
p=0
d:ar= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ar].(func(*base.Module,int32))(m,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[at].(func(*base.Module,int32))(m,n)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[av].(func(*base.Module,int32))(m,o)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ax].(func(*base.Module,int32))(m,p)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[az].(func(*base.Module,int32))(m,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f= -1
b:m.G0=g+16
return f
i:if l0==0{f=b
goto b
}
K= *_i32(a,uint32(l0)+4)
if K==0{f=b
goto b
}
q= *_i32(a,uint32(l0)+8)
if q!=0{goto n
}
o:r= *_i32(a,uint32(l0)+16)
if r!=0{goto p
}
q:s= *_i32(a,uint32(l0)+24)
if s!=0{goto r
}
s:t= *_i32(a,uint32(l0)+28)
if t!=0{goto t
}
u:u= *_i32(a,uint32(l0)+32)
if u!=0{goto v
}
w:v=0
*_i32(a,uint32(l0)+48)=v
d=0
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(l0)+8)=d
*_i64(a,uint32(l0))=d
f=v
goto b
n:L= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[L].(func(*base.Module,int32))(m,q)
a=m.M
N=m.ExcPending
if N==0{goto o
}
a:return 0
p:O= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[O].(func(*base.Module,int32))(m,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto q
r:Q= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[Q].(func(*base.Module,int32))(m,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto s
t:S= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[S].(func(*base.Module,int32))(m,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto u
v:U= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[U].(func(*base.Module,int32))(m,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto w
g:if l9!=0{goto x
}
k=b
y:if l10!=0{goto z
}
A=0
A:if l0==0{goto c
}
ag= *_i32(a,uint32(l0)+4)
if ag==0{goto c
}
B= *_i32(a,uint32(l0)+8)
if B!=0{goto B
}
C:C= *_i32(a,uint32(l0)+16)
if C!=0{goto D
}
E:D= *_i32(a,uint32(l0)+24)
if D!=0{goto F
}
G:E= *_i32(a,uint32(l0)+28)
if E!=0{goto H
}
h:F= *_i32(a,uint32(l0)+32)
if F==0{goto c
}
ap= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ap].(func(*base.Module,int32))(m,F)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c: *_i32(a,uint32(l0)+48)=l2
*_i32(a,uint32(l0)+40)=l12
*_i32(a,uint32(l0)+36)=l11
*_i32(a,uint32(l0)+32)=A
*_i32(a,uint32(l0)+28)=k
*_i32(a,uint32(l0)+24)=h
*_i32(a,uint32(l0)+20)=l7
*_i32(a,uint32(l0)+16)=e
*_i32(a,uint32(l0)+12)=l5
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l0)+4)=l4
*_i32(a,uint32(l0))=l3
*_i32(a,uint32(l0)+44)=l1
f=0
goto b
j:W= *(*int32)(unsafe.Add(a,_consts[102]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,9074080)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=X
goto k
l:i=0
j=b
goto f
e:if l8==0{h=b
goto g
}
x=Fn15578(m,l8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if x!=0{h=x
goto g
}
i=c
j=e
goto f
x:y=Fn15578(m,l9)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if y==0{G=c
H=e
I=h
goto m
}
k=y
goto y
z:z=Fn15578(m,l10)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if z==0{l=c
n=e
o=h
p=k
goto d
}
A=z
goto A
B:ah= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ah].(func(*base.Module,int32))(m,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto C
D:aj= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aj].(func(*base.Module,int32))(m,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto E
F:al= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[al].(func(*base.Module,int32))(m,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto G
H:an= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[an].(func(*base.Module,int32))(m,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto h
goto h
}
func Fn15489(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,K,L,N,O,e,P,b,Q,j,R,S,T,U,k,l int32
var V,W,X,Y,n,A,o,Z,B,f,p,aa,c,ab,q,ac int32
var ad,ae,af,r,s,ag,ah,ai,aj,t,C,u,ak,D,h,d int32
var E,F,G,H,al,am,I,an,ao,g,ap,aq,ar,v,J,as int32
var at,w,x,au int32
var y,av,z,aw int64
i=0
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
m.G0=N-32
if l1==0{w=i
goto c
}
if l0!=0{goto h
}
e=i
i:P= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[P].(func(*base.Module,int32)int32)(m,28)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{w=i
goto c
}
*_i32(a,uint32(b)+24)=0
y=0
*_i64(a,uint32(b)+16)=y
*_i64(a,uint32(b)+8)=y
*_i64(a,uint32(b))=y
av= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=av
j= *_i32(a,uint32(l1)+8)
if j!=0{goto j
}
k:l= *_i32(a,uint32(l1)+24)
if l!=0{goto l
}
m:A= *_i32(a,uint32(l1)+12)
if A!=0{goto n
}
o:B= *_i32(a,uint32(l1)+16)
if B==0{goto p
}
f=B
p=b
q:aa= *(*int32)(unsafe.Add(a,_consts[103]))
c=m.T0[aa].(func(*base.Module,int32)int32)(m,28)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(c)+24)=0
z=0
*_i64(a,uint32(c)+16)=z
*_i64(a,uint32(c)+8)=z
*_i64(a,uint32(c))=z
*_i32(a,uint32(p)+16)=c
*_i32(a,uint32(c)+20)=p
aw= *_i64(a,uint32(f))
*_i64(a,uint32(c))=aw
q= *_i32(a,uint32(f)+8)
if q!=0{goto r
}
s:s= *_i32(a,uint32(f)+24)
if s!=0{goto t
}
u:C= *_i32(a,uint32(f)+12)
if C!=0{goto v
}
w:D= *_i32(a,uint32(f)+16)
if D!=0{f=D
p=c
goto q
}
x=b
d:au=m.G0
m.G0=au+32
return x
g:base.Wasm_trap_unreachable()
for{}
c:x=w
goto d
h:O= *_i32(a,uint32(l0)+80)
e=O
goto i
a:return 0
b:h=0
d=b
e:E= *_i32(a,uint32(d)+12)
if E==0{goto x
}
G=E
y:h=h+1
d=G
goto e
j:if e!=0{goto z
}
T=Fn15578(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
k=T
A: *_i32(a,uint32(b)+8)=k
if k==0{goto b
}
goto k
z:R=Fn15102(m,e,j,-1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=R
goto A
l:if e!=0{goto B
}
X=Fn15578(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
n=X
C: *_i32(a,uint32(b)+24)=n
if n==0{goto b
}
goto m
B:V=Fn15102(m,e,l,-1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=V
goto C
n:o=Fn15489(m,l0,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+12)=o
if o==0{goto b
}
*_i32(a,uint32(o)+20)=b
goto o
p:x=b
goto d
r:if e!=0{goto D
}
ae=Fn15578(m,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
r=ae
E: *_i32(a,uint32(c)+8)=r
if r==0{goto b
}
goto s
D:ac=Fn15102(m,e,q,-1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=ac
goto E
t:if e!=0{goto F
}
ai=Fn15578(m,s)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
t=ai
G: *_i32(a,uint32(c)+24)=t
if t==0{goto b
}
goto u
F:ag=Fn15102(m,e,s,-1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
t=ag
goto G
v:u=Fn15489(m,l0,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c)+12)=u
if u==0{goto b
}
*_i32(a,uint32(u)+20)=c
goto w
H:as= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[as].(func(*base.Module,int32))(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w=0
goto c
I:H= *_i32(a,uint32(d)+8)
if H!=0{goto J
}
K:I= *_i32(a,uint32(d)+24)
if I!=0{goto L
}
M:if h==0{goto f
}
g= *_i32(a,uint32(d)+20)
if g==0{goto f
}
ap= *_i32(a,uint32(g)+12)
if ap==d{goto N
}
*_i32(a,uint32(g)+16)=0
O:aq= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aq].(func(*base.Module,int32))(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
v= *_i32(a,uint32(g)+16)
if v!=0{goto P
}
J=g
Q:h=h-base.B2i32(v==0)
d=J
goto e
x:F= *_i32(a,uint32(d)+16)
if F==0{goto I
}
G=F
goto y
J:al= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[al].(func(*base.Module,int32))(m,H)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto K
L:an= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[an].(func(*base.Module,int32))(m,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto M
f:goto H
N: *_i32(a,uint32(g)+12)=0
goto O
P:J=v
goto Q
}
func Fn15661(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,aG,i,aH,aI,N,O,aJ,aK,aL,aM,aN,aO,aP,aQ,b int32
var f,aR,P,aS,aT,Q,aU,aV,l,aW,s,c,d,aX,g,aY int32
var aZ,a0,R,a1,t,u,S,v,w,a2,a3,T,a4,U,V,W int32
var X,x,Y,y,z,a5,a6,Z,a7,aa,ab,ac,ad,A,ae,B int32
var C,a8,a9,af,ba,ag,ah,ai,aj,D,ak,E,F,bb,bc,al int32
var bd,am,an,ao,ap,be,G,aq,H,I,bf,bg,ar,bh,as,at int32
var au,av,h,aw,k,bi,j,n,o,J,bj,bk,ax,K,p,L int32
var ay,az,aA,q,e,bl,bm,bn,bo,bp,bq,aB,aC,aD,aE,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,aF,bB,bC int32
_,_,_,_,_,_,_,_,_,_,_,_,_=aH,aJ,aL,aO,aY,bj,bl,bq,br,bu,bx,bz,bB
r=0
aG=m.G0
i=aG-16
m.G0=i
aH=Fn15539(m,l0,1,9718121)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
N= *_i32(a,uint32(l1)+36)
if N==0{goto g
}
O= *_i32(a,uint32(N)+12)
if O==0{goto g
}
aJ=Fn15573(m,l0,O)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn15539(m,l0,1,9362624)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g:aN= *_i32(a,uint32(l1)+8)
aO=Fn15573(m,l0,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l1)+12)
if aQ==0{goto h
}
b= *_i32(a,uint32(l1)+8)
f=0
if b==f{g=f
goto c
}
aR=int32(*_u8(a,uint32(b)))
switch aR|32-99{case 0:goto j
case 1:goto k
default:g=f
case 6:c=8694900
d=b
goto b
case 10:goto l
case 11:goto m
case 15:goto n
case 16:goto o
}
c:if g!=0{goto h
}
aY=Fn15539(m,l0,2,9597001)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l1)+36)
if a0!=0{h=r
goto d
}
R= *_i32(a,uint32(l1)+20)
if R==0{h=r
goto d
}
a1= *_i32(a,uint32(R)+36)
if a1!=0{h=r
goto d
}
t=1
u= *_i32(a,uint32(l1)+8)
S=8867711
if u!=S{goto p
}
q:W=0
r:X=W
s:if X==0{h=t
goto d
}
x= *_i32(a,uint32(l1)+8)
Y=8725641
if x!=Y{goto t
}
u:ac=0
v:ad=ac
w:if ad==0{h=t
goto d
}
A= *_i32(a,uint32(l1)+8)
ae=9107078
if A!=ae{goto x
}
y:ai=0
z:aj=ai
A:if aj==0{h=t
goto d
}
D= *_i32(a,uint32(l1)+8)
ak=8939413
if D!=ak{goto B
}
C:ao=0
D:ap=ao
E:if ap!=0{h=0
goto d
}
be= *_i32(a,uint32(l1)+20)
G= *_i32(a,uint32(be)+8)
aq=9154951
if G!=aq{goto F
}
G:au=0
H:av=au
I:h=base.B2i32(av==0)
d:aw= *_i32(a,uint32(l1)+12)
if aw!=0{goto J
}
K:bB=Fn15539(m,l0,1,9599225)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
h:m.G0=i+16
return
a:return
b:aX=Fn15584(m,d+1,c)
a=m.M
g=base.B2i32(aX==0)
goto c
f:c=s
d=b
goto b
o:s=9039433
goto f
n:s=8407496
goto f
m:aV=int32(*_u8(a,uint32(b)+1))
if aV&223!=79{g=f
goto c
}
l=b+2
aW=int32(*_u8(a,uint32(b)+2))
switch aW|32-104{case 0:c=8867817
d=l
goto b
default:g=f
goto c
case 10:goto L
case 11:goto M
case 15:goto N
}
l:s=8941984
goto f
k:aT=int32(*_u8(a,uint32(b)+1))
switch aT|32-101{case 0:goto O
default:g=f
goto c
case 4:c=9065924
d=b+1
goto b
}
j:P=b+1
aS=int32(*_u8(a,uint32(b)+1))
switch aS|32-104{case 0:c=9067655
d=P
goto b
default:g=f
goto c
case 7:}
c=8524069
d=P
goto b
O:Q=b+2
aU=int32(*_u8(a,uint32(b)+2))
switch aU|32-99{case 0:c=8914195
d=Q
goto b
default:g=f
goto c
case 3:}
c=8681444
d=Q
goto b
N:c=8694675
d=l
goto b
M:c=8986696
d=l
goto b
L:c=8869634
d=l
goto b
p:if u==0{goto P
}
v=u
w=S
Q:a2=int32(*_u8(a,uint32(v)))
a3=int32(*_u8(a,uint32(a2)+uint32(_consts[104])))
T=int32(*_u8(a,uint32(w)))
a4=int32(*_u8(a,uint32(T)+uint32(_consts[104])))
U=a3-a4
if U!=0{W=U
goto r
}
V=1
if T!=0{v=v+V
w=w+V
goto Q
}
goto q
P:X= -1
goto s
t:if x==0{goto R
}
y=x
z=Y
S:a5=int32(*_u8(a,uint32(y)))
a6=int32(*_u8(a,uint32(a5)+uint32(_consts[104])))
Z=int32(*_u8(a,uint32(z)))
a7=int32(*_u8(a,uint32(Z)+uint32(_consts[104])))
aa=a6-a7
if aa!=0{ac=aa
goto v
}
ab=1
if Z!=0{y=y+ab
z=z+ab
goto S
}
goto u
R:ad= -1
goto w
x:if A==0{goto T
}
B=A
C=ae
U:a8=int32(*_u8(a,uint32(B)))
a9=int32(*_u8(a,uint32(a8)+uint32(_consts[104])))
af=int32(*_u8(a,uint32(C)))
ba=int32(*_u8(a,uint32(af)+uint32(_consts[104])))
ag=a9-ba
if ag!=0{ai=ag
goto z
}
ah=1
if af!=0{B=B+ah
C=C+ah
goto U
}
goto y
T:aj= -1
goto A
B:if D==0{goto V
}
E=D
F=ak
W:bb=int32(*_u8(a,uint32(E)))
bc=int32(*_u8(a,uint32(bb)+uint32(_consts[104])))
al=int32(*_u8(a,uint32(F)))
bd=int32(*_u8(a,uint32(al)+uint32(_consts[104])))
am=bc-bd
if am!=0{ao=am
goto D
}
an=1
if al!=0{E=E+an
F=F+an
goto W
}
goto C
V:ap= -1
goto E
F:if G==0{goto X
}
H=G
I=aq
Y:bf=int32(*_u8(a,uint32(H)))
bg=int32(*_u8(a,uint32(bf)+uint32(_consts[104])))
ar=int32(*_u8(a,uint32(I)))
bh=int32(*_u8(a,uint32(ar)+uint32(_consts[104])))
as=bg-bh
if as!=0{au=as
goto H
}
at=1
if ar!=0{H=H+at
I=I+at
goto Y
}
goto G
X:av= -1
goto I
J:k=aw
Z:bi= *_i32(a,uint32(k)+4)
switch bi-3{case 0:goto aa
default:case 2:goto ab
}
e:aF= *_i32(a,uint32(k)+24)
if aF!=0{k=aF
goto Z
}
goto K
ab:bu=Fn15539(m,l0,1,9582293)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(k)+8)
bx=Fn15573(m,l0,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn15539(m,l0,1,9360477)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto e
aa:j= *_i32(a,uint32(k)+40)
if j==0{goto e
}
if h!=0{goto ac
}
Fn15538(m,l0,j,-1,5)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto e
ac:n=0
ad:o=n+j
J=int32(*_u8(a,uint32(o)))
if J!=32{goto ae
}
af:n=n+1
goto ad
ag:if uint32(j)<uint32(o){goto ah
}
ax=j
ai:K=o
p=ax
aj:L=K
ay=p^ -1+K
ak:az=1
aA=ay+az
q=L+az
e=int32(*_u8(a,uint32(L)))
if 93<uint32((e-33)&255){goto al
}
if e&251!=34{L=q
ay=aA
goto ak
}
al:if uint32(p)<uint32(q-1){goto am
}
an:if uint32((e-127)&255)<=161{goto ao
}
bq=base.B2i32(e==34)
if e==34{goto ap
}
aB=5
aq:if e==34{goto ar
}
aC=9359271
as:aD=aB
aE=aC
at:br=Fn15539(m,l0,aD,aE)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
K=q
p=q
goto aj
i:goto ag
ae:if J==11{goto i
}
if uint32((J-14)&255)<251{goto i
}
goto af
ah:bj=Fn15539(m,l0,n,j)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ax=o
goto ai
am:bl=Fn15539(m,l0,aA,p)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto an
ao:if e==0{goto e
}
bn=37
*_u8(a,uint32(i)+13)=uint8(bn)
bo=int32(*_u8(a,uint32(e&15)+uint32(_consts[105])))
*_u8(a,uint32(i)+15)=uint8(bo)
bp=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[105])))
*_u8(a,uint32(i)+14)=uint8(bp)
aD=3
aE=i+13
goto at
ap:aB=6
goto aq
ar:aC=9359053
goto as
}
func Fn16192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,c,B,C,q,D,E,u,j,f,v,F,G,w,H int32
var l,I,J,K,L,N,O,x,g,P,y,Q,R,b,S,n int32
var T,U,V,h,W,X,Y,d,Z,o,aa,ab,ac,z,ad,r int32
var p,ae,af,ag,e int32
var i,k int64
var A float64
s=0
if l1==s{e=s
goto b
}
t= *_i32(a,uint32(l0)+12)
if t==0{goto d
}
c= *_i32(a,uint32(t)+200)
if c==0{goto d
}
B= *_i32(a,uint32(l1))
switch B-1{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
default:}
d:z=Fn16170(m,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if z!=0{e=z
goto b
}
*_i32(a,uint32(l0)+8)=15
r=0
p= *_i32(a,uint32(l0)+12)
if p==r{e=r
goto b
}
ae= *_i32(a,uint32(p)+132)
af= *_i32(a,uint32(p)+128)
Fn15147(m,ae,0,af,12,p+136)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=r
b:return e
g:A= *_f64(a,uint32(l1)+16)
h= *_i32(a,uint32(c)+4)
if h!=0{goto i
}
Y= *(*int32)(unsafe.Add(a,_consts[103]))
d=m.T0[Y].(func(*base.Module,int32)int32)(m,48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if d!=0{goto j
}
*_i32(a,uint32(l0)+8)=15
o= *_i32(a,uint32(l0)+12)
if o==0{e=0
goto b
}
aa= *_i32(a,uint32(o)+132)
ab= *_i32(a,uint32(o)+128)
Fn15147(m,aa,0,ab,12,o+136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return 0
f:x= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(c)+4)
if g!=0{goto k
}
R= *(*int32)(unsafe.Add(a,_consts[103]))
b=m.T0[R].(func(*base.Module,int32)int32)(m,48)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if b!=0{goto l
}
*_i32(a,uint32(l0)+8)=15
n= *_i32(a,uint32(l0)+12)
if n==0{e=0
goto b
}
T= *_i32(a,uint32(n)+132)
U= *_i32(a,uint32(n)+128)
Fn15147(m,T,0,U,12,n+136)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return 0
h:L= *_i32(a,uint32(l1)+24)
N=Fn16187(m,l0,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return N
e:C= *_i32(a,uint32(l1)+4)
q=Fn16162(m,0,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if q==0{goto m
}
u= *_i32(a,uint32(l0)+12)
if u==0{goto c
}
j= *_i32(a,uint32(u)+200)
if j==0{goto c
}
f= *_i32(a,uint32(j)+4)
if f==0{goto c
}
*_i32(a,uint32(f)+4)=q
v=1
*_i32(a,uint32(f))=v
F= *_i32(a,uint32(f)+24)
*_i32(a,uint32(j)+4)=F
*_i32(a,uint32(f)+24)=0
G= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=G-v
return f
a:return 0
m:Fn16138(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
c:w=Fn16165(m,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if w!=0{e=w
goto b
}
*_i32(a,uint32(l0)+8)=15
l= *_i32(a,uint32(l0)+12)
if l==0{goto n
}
I= *_i32(a,uint32(l)+132)
J= *_i32(a,uint32(l)+128)
Fn15147(m,I,0,J,12,l+136)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
n:return 0
k: *_i32(a,uint32(g))=2
P= *_i32(a,uint32(g)+24)
*_i32(a,uint32(c)+4)=P
y=0
*_i32(a,uint32(g)+24)=y
*_i32(a,uint32(g)+8)=base.B2i32(x!=y)
Q= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=Q-1
return g
l:i=0
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i32(a,uint32(b)+8)=base.B2i32(x!=0)
*_i32(a,uint32(b))=2
return b
i: *_f64(a,uint32(h)+16)=A
*_i32(a,uint32(h))=3
W= *_i32(a,uint32(h)+24)
*_i32(a,uint32(c)+4)=W
*_i32(a,uint32(h)+24)=0
X= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=X-1
return h
j:k=0
*_i64(a,uint32(d))=k
*_i64(a,uint32(d)+40)=k
*_i64(a,uint32(d)+32)=k
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+8)=k
*_f64(a,uint32(d)+16)=A
*_i32(a,uint32(d))=3
return d
}
func Fn16578(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,e,P,Q,R,b,f,p,S,q,T,r,U,j,c int32
var k,s,t,u,v,w,x,y,V,z,W,A,X,Y,B,Z int32
var aa,ab,g,C,D,E,ac,ad,F,G,H,ae,af,I,J,K int32
var l,n,ag,ah,ai,h,aj,ak,al,am,an,ao,o,ap,aq,L int32
var ar,as,N,at,O int32
i=0
d= *_i32(a,uint32(l0)+680)
e= *_i32(a,uint32(l0)+664)
P= *_i32(a,uint32(l0)+684)
Q= *_i32(a,uint32(l0)+676)
R= *_i32(a,uint32(l0)+672)
b= *_i32(a,uint32(l0)+668)
f= *_i32(a,uint32(b)+8)
p=4
if b==i{goto f
}
S= *_i32(a,uint32(b)+16)
q=S&983047
g:if q==6{c=p
goto b
}
if b==0{goto h
}
T= *_i32(a,uint32(b)+16)
r=T&983047
i:if r==7{c=p
goto b
}
if b==0{goto j
}
U= *_i32(a,uint32(b)+12)
j=U
k:if 0<=j{c=j
goto b
}
L=155
l:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9133275,L,8891586)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
N=0
Fn16899(m,l0,80,786691,N,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
m:O=0
n:return O
b:switch l1-18{case 0,15:goto o
default:}
t=f+d<<1
u=t+f+c
v=u+c
w=t
x=u
y=e+d
p:V= *_i32(a,uint32(l0)+660)
if uint32(V)<uint32(v){goto q
}
z=16
if b==0{goto r
}
W= *_i32(a,uint32(b)+16)
A=W&983047
s:switch A-6{case 0:g=z
goto c
case 1:goto t
default:}
Z=Fn18072(m,b,9388287)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{g=z
goto c
}
ab= *_i32(a,uint32(l0)+680)
g=ab
c:C= *_i32(a,uint32(l0)+224)
D= *_i32(a,uint32(l0)+2228)
if l1&1!=0{goto u
}
if D!=0{goto v
}
H=0
w: *_i32(a,uint32(l0)+224)=C&-1025|H
ae= *_i32(a,uint32(l0)+1012)
af= *_i32(a,uint32(l0)+608)
I= *_i32(a,uint32(af)+52)
J=ae&-3|int32(uint32(I)>>15)&2
if I&131072!=0{goto x
}
K=J& -9
y:l=1
n=K
d: *_i32(a,uint32(l0)+1012)=n
ag= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(ag)+116)
ai=int32(*_u8(a,uint32(ah)+40))
if ai&8!=0{goto z
}
A:ao= *_i32(a,uint32(l0)+36)
o=0
ap=Fn16668(m,l0,ao,l,3,o,o,e+w,f,e+x,c,y,d,b,g,Q,R,P,o)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{O=1
goto n
}
goto m
f:q=0
goto g
h:r=0
goto i
j:j=0
goto k
o:k=1
s=d+f
v=(s+c)<<(uint(k)%32)
w=d<<(uint(k)%32)
x=s<<(uint(k)%32)
y=e
goto p
q:L=177
goto l
t:X= *_i32(a,uint32(l0)+608)
Y=int32(*_u8(a,uint32(X)+26))
if Y&3!=0{goto B
}
B=16
C:g=B
goto c
r:A=0
goto s
B:B=8
goto C
a:return 0
u:if D!=0{goto D
}
E=0
E: *_i32(a,uint32(l0)+224)=C&-257|E
ac= *_i32(a,uint32(l0)+1012)
ad= *_i32(a,uint32(l0)+608)
F= *_i32(a,uint32(ad)+52)
G=ac&-2|int32(uint32(F)>>16)&1
if F&131072!=0{l=i
n=G|4
goto d
}
l=i
n=G& -5
goto d
D:E=256
goto E
v:H=1024
goto w
x:K=J|8
goto y
z:h= *_i32(a,uint32(l0)+2776)
if l1&1!=0{goto F
}
am=int32(*_u16(a,uint32(h)+2))
an=am+1
*_u16(a,uint32(h)+2)=uint16(an)
e:goto A
F:aj=int32(*_u16(a,uint32(h)))
ak=aj+1
*_u16(a,uint32(h))=uint16(ak)
Fn16279(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
goto e
}
func Fn17043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ah,ai,w,aj,k,o,x,y,z,l,A,f,B,p,C,D int32
var E,g,F,G,q,n,r,h,i,b,c,s,ak,H,I,J int32
var K,L,d,N,al,am,an,O,P,ao,Q,R,S,t,T,U int32
var V,ap,W,X,Y,Z,aa,j,e,u,ab,v,ac,ad,aq,ar int32
var ae,as,af,at,au,ag,av int32
if l4<=0{goto d
}
k= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(k)))
x=31
y=o&x
if y==x{goto e
}
E=l4-1
if E==0{goto a
}
g=k+1
F=y
G=E
f:q=o&32
*_i32(a,uint32(l2))=F
*_i32(a,uint32(l3))=o&192
n=int32(*_i8(a,uint32(g)))
if n!= -128{goto g
}
u=0
*_i32(a,uint32(l1))=u
if q==u{goto a
}
ab=1
v=g+ab
ac=u
ad=ab
h:if l4+k-v<ac{goto i
}
af=q
j: *_i32(a,uint32(l0))=v
return ad|af
d:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
Fn17929(m,9134288,56,8520076)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
w=0
Fn17930(m,13,224,w,w)
a=m.M
aj=m.ExcPending
if aj==0{return 128
}
b:return 0
a:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
Fn17929(m,9134288,105,8520076)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
ag=0
Fn17930(m,13,123,ag,ag)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
return 128
e:if l4==1{goto a
}
z=2
l=k+z
A=0
f=l4-z
k:B=A<<7
p=int32(*_i8(a,uint32(l-1)))
if 0<=p{goto l
}
if f==0{goto a
}
C=1
D=B|p&127
if D<=16777215{l=l+C
A=D
f=f-C
goto k
}
goto a
l:if f==0{goto a
}
g=l
F=B|p
G=f
goto f
g:r=g+1
h=n&127
if 0<=n{goto m
}
if uint32(G)<=uint32(h){goto a
}
i=0
if h==i{j=r
e=i
goto c
}
b=h
c=r
s=n
n:ak=int32(*_u8(a,uint32(c)))
if ak!=0{goto o
}
H=1
I=b-H
if I!=0{b=I
c=c+H
s=s+3
goto n
}
j=h+g+1
e=i
c: *_i32(a,uint32(l1))=e
v=j
ac=e
ad=0
goto h
m:j=r
e=h
goto c
o:if 4<uint32(b){goto a
}
if b==0{j=c
e=i
goto c
}
if uint32(0-b)<=4294967292{goto p
}
R=c
S=i
q:t=R
T=S
U=s&3
r:V=T<<8
ap=int32(*_u8(a,uint32(t)))
W=V|ap
X=1
Y=U-X
if Y!=0{t=t+X
T=W
U=Y
goto r
}
Z=V
aa=W
s:if Z<0{goto a
}
j=b+c
e=aa
goto c
p:J=c
K=b&4
t:L=4
d=J+L
N=K-L
if N!=0{J=d
K=N
goto t
}
al=int32(*_u8(a,uint32(d-2)))
am=int32(*_u8(a,uint32(d-4)))
an=int32(*_u8(a,uint32(d-3)))
O=8
P=(al|(am<<16|an<<(uint(O)%32)))<<(uint(O)%32)
ao=int32(*_u8(a,uint32(d-1)))
Q=P|ao
if b&3==0{Z=P
aa=Q
goto s
}
R=d
S=Q
goto q
i:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
Fn17929(m,9134288,95,8520076)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
ae=0
Fn17930(m,13,155,ae,ae)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
af=q|128
goto j
}
func Fn17674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,af,cr,b,aL int32
var cs,n,ct,o,cu,h,cv,i,cw,g,cx,p,cy,j,cz,C int32
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,ag,cT,e,aM,aN,D,E,cU,cV,s,t,k,ah int32
var aO,ai,aP,w,x,aQ,aR,aj,aS,aT,ak,aU,aV,aW,aX,aY int32
var F,cW,aZ,al,a0,am,a1,an,a2,a3,a4,a5,a6,G,a7,cX int32
var H,a8,a9,ao,ap,I,ba,bb,cY,J,bc,bd,cZ,K,be,bf int32
var bg,bh,y,bi,c0,L,bj,aq,ar,N,bk,bl,c1,O,bm,bn int32
var c2,P,bo,bp,bq,q,br,c3,c4,c5,c6,c7,c8,c9,da,db int32
var dc,dd,de,df,dg,dh,di,dj,dk,dl,as,dm,f,bs,bt,Q int32
var R,dn,do,u,v,l,at,bu,au,bv,z,A,bw,bx,av,by int32
var bz,aw,bA,bB,bC,bD,bE,S,dp,bF,ax,bG,ay,bH,az,bI int32
var bJ,bK,bL,bM,T,bN,dq,U,bO,bP,aA,aB,V,bQ,bR,dr int32
var W,bS,bT,ds,X,bU,bV,bW,bX,B,bY,dt,Y,bZ,aC,aD int32
var Z,b0,b1,du,aa,b2,b3,dv,ab,b4,b5,b6,r,b7,dw,dx int32
var dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,c,b8,d0,b9 int32
var aE,d1,ac,ca,ad,aF,aG,cb,cc,d2,d3,aH,aI,aJ,cd,d4 int32
var d5,aK,d6,d7,ce,cf,d8,ae,d9 int32
d=0
cg=m.G0
ch=m.G4
if cg-ch<65536{goto m
}
ci=m.G0
m.G0=ci-32
cj=Fn17777(m,l0,l2)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!=0{goto n
}
cn=Fn17777(m,l0,l3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn!=0{goto o
}
if l4!=0{b=l4
aL=d
goto f
}
af=Fn17282(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if af!=0{b=af
aL=af
goto f
}
ae=0
e:d9=m.G0
m.G0=d9+32
return ae
m:base.Wasm_trap_unreachable()
for{}
a:return 0
n:cl=Fn17760(m,l1,l3)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
ae=base.B2i32(cl!=0)
goto e
o:cp=Fn17760(m,l1,l2)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
ae=base.B2i32(cp!=0)
goto e
f:Fn17286(m,b)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
n=Fn17288(m,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
o=Fn17288(m,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
h=Fn17288(m,b)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
i=Fn17288(m,b)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
g=Fn17288(m,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
p=Fn17288(m,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
j=Fn17288(m,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
C=Fn17288(m,b)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if C==0{c=d
goto b
}
cB= *_i32(a,uint32(l2)+20)
if cB!=0{goto p
}
cI=Fn17776(m,l0,l2,n,o,b)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI==0{c=d
goto b
}
q:cK= *_i32(a,uint32(l3)+20)
if cK!=0{goto r
}
cR=Fn17776(m,l0,l3,h,i,b)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{c=d
goto b
}
s:ag=0
cT=m.G0
e=cT-16
if h!=0{goto t
}
aM=ag
u:if aM==0{goto v
}
D= *_i32(a,uint32(h))
E= *_i32(a,uint32(n))
cU=int32(*_u8(a,uint32(n)+16))
if cU&4==0{goto w
}
x:s= *_i32(a,uint32(n)+4)
t= *_i32(a,uint32(h)+4)
if s<t{goto y
}
k=t
z:if k<=0{G=ag
goto A
}
ah=E
aO=ag
ai=D
aP=k
B:w= *_i32(a,uint32(ah))
x= *_i32(a,uint32(ai))
aQ=w^x
aR=31
aj=(w-x^x|aQ^w)>>(uint(aR)%32)
*_i32(a,uint32(e)+12)=aj
aS= -1
aT=aj^aS
*_i32(a,uint32(e)+12)=aT
ak=(x^(w^(x-w)|aQ))>>(uint(aR)%32)
*_i32(a,uint32(e)+12)=ak
aU=ak^aS
*_i32(a,uint32(e)+12)=aU
aV=1
aW=aU&(aj|aO&aT)|ak&aV
aX=4
aY=aP-aV
if aY!=0{ah=ah+aX
aO=aW
ai=ai+aX
aP=aY
goto B
}
G=aW
A:if s<=t{y=G
goto g
}
a7=s-k
if a7&1!=0{goto C
}
ao=G
ap=k
D:if a7==1{y=ao
goto g
}
I=E+ap<<2
ba=s-ap
bb=ao
E:cY= *_i32(a,uint32(I))
if cY!=0{goto F
}
J= -1
G: *_i32(a,uint32(e)+12)=J
bc= -1
bd=J^bc
*_i32(a,uint32(e)+12)=bd
cZ= *_i32(a,uint32(I+4))
if cZ!=0{goto H
}
K=bc
I: *_i32(a,uint32(e)+12)=K
be=K^ -1
*_i32(a,uint32(e)+12)=be
bf=1
bg=be&bf|K&(bd&bf|bb&J)
bh=ba-2
if bh!=0{I=I+8
ba=bh
bb=bg
goto E
}
y=bg
g:if t<=s{q=y
goto c
}
bi=t-k
if bi&1!=0{goto J
}
aq=y
ar=k
K:if bi==1{q=aq
goto c
}
N=D+ar<<2
bk=t-ar
bl=aq
L:c1= *_i32(a,uint32(N))
if c1!=0{goto M
}
O= -1
N: *_i32(a,uint32(e)+12)=O
bm= -1
bn=O^bm
*_i32(a,uint32(e)+12)=bn
c2= *_i32(a,uint32(N+4))
if c2!=0{goto O
}
P=bm
P: *_i32(a,uint32(e)+12)=P
bo=P^ -1
*_i32(a,uint32(e)+12)=bo
bp=bo|P&(bn|bl&O)
bq=bk-2
if bq!=0{N=N+8
bk=bq
bl=bp
goto L
}
q=bp
c:br=q
Q:if br!=0{goto R
}
as=0
dm=m.G0
f=dm-16
if i!=0{goto S
}
bs=as
T:if bs==0{goto U
}
Q= *_i32(a,uint32(i))
R= *_i32(a,uint32(o))
dn=int32(*_u8(a,uint32(o)+16))
if dn&4==0{goto V
}
W:u= *_i32(a,uint32(o)+4)
v= *_i32(a,uint32(i)+4)
if u<v{goto X
}
l=v
Y:if l<=0{T=as
goto Z
}
at=R
bu=as
au=Q
bv=l
aa:z= *_i32(a,uint32(at))
A= *_i32(a,uint32(au))
bw=z^A
bx=31
av=(z-A^A|bw^z)>>(uint(bx)%32)
*_i32(a,uint32(f)+12)=av
by= -1
bz=av^by
*_i32(a,uint32(f)+12)=bz
aw=(A^(z^(A-z)|bw))>>(uint(bx)%32)
*_i32(a,uint32(f)+12)=aw
bA=aw^by
*_i32(a,uint32(f)+12)=bA
bB=1
bC=bA&(av|bu&bz)|aw&bB
bD=4
bE=bv-bB
if bE!=0{at=at+bD
bu=bC
au=au+bD
bv=bE
goto aa
}
T=bC
Z:if u<=v{B=T
goto h
}
bN=u-l
if bN&1!=0{goto ab
}
aA=T
aB=l
ac:if bN==1{B=aA
goto h
}
V=R+aB<<2
bQ=u-aB
bR=aA
ad:dr= *_i32(a,uint32(V))
if dr!=0{goto ae
}
W= -1
af: *_i32(a,uint32(f)+12)=W
bS= -1
bT=W^bS
*_i32(a,uint32(f)+12)=bT
ds= *_i32(a,uint32(V+4))
if ds!=0{goto ag
}
X=bS
ah: *_i32(a,uint32(f)+12)=X
bU=X^ -1
*_i32(a,uint32(f)+12)=bU
bV=1
bW=bU&bV|X&(bT&bV|bR&W)
bX=bQ-2
if bX!=0{V=V+8
bQ=bX
bR=bW
goto ad
}
B=bW
h:if v<=u{r=B
goto d
}
bY=v-l
if bY&1!=0{goto ai
}
aC=B
aD=l
aj:if bY==1{r=aC
goto d
}
Z=Q+aD<<2
b0=v-aD
b1=aC
ak:du= *_i32(a,uint32(Z))
if du!=0{goto al
}
aa= -1
am: *_i32(a,uint32(f)+12)=aa
b2= -1
b3=aa^b2
*_i32(a,uint32(f)+12)=b3
dv= *_i32(a,uint32(Z+4))
if dv!=0{goto an
}
ab=b2
ao: *_i32(a,uint32(f)+12)=ab
b4=ab^ -1
*_i32(a,uint32(f)+12)=b4
b5=b4|ab&(b3|b1&aa)
b6=b0-2
if b6!=0{Z=Z+8
b0=b6
b1=b5
goto ak
}
r=b5
d:b7=r
ap:if b7==0{goto aq
}
ar:dx=Fn17773(m,l0,l1)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
c=base.B2i32(dx!=0)
b:if b!=0{goto as
}
i:Fn17285(m,aL)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
ae=c
goto e
p:cC= *_i32(a,uint32(l2)+8)
cD=Fn17312(m,n,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{c=d
goto b
}
cF= *_i32(a,uint32(l2)+12)
cG=Fn17312(m,o,cF)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=0{goto q
}
c=d
goto b
r:cL= *_i32(a,uint32(l3)+8)
cM=Fn17312(m,h,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM==0{c=d
goto b
}
cO= *_i32(a,uint32(l3)+12)
cP=Fn17312(m,i,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{goto s
}
c=d
goto b
j:dO=Fn17652(m,p,h,g)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if dO==0{c=d
goto b
}
dQ= *_i32(a,uint32(l0))
dR= *_i32(a,uint32(dQ)+128)
dS=m.T0[dR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,p,p,j,b)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==0{c=d
goto b
}
dU=Fn17652(m,p,p,g)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU==0{c=d
goto b
}
dW=Fn17652(m,p,p,i)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW==0{c=d
goto b
}
dY=Fn17774(m,l0,l1,g,p,b)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
c=base.B2i32(dY!=0)
goto b
t:aM=n
goto u
v:aN=0
br=base.B2i32(h==aN)-base.B2i32(n==aN)
goto Q
at:F= *_i32(a,uint32(n)+4)
cW= *_i32(a,uint32(h)+4)
aZ=F-cW
if aZ!=0{q=aZ
goto c
}
al=0
if F<=al{q=al
goto c
}
a0=F<<2-4
am=a0+D
a1=F+1
an=E+a0
au:a2= *_i32(a,uint32(an))
a3= *_i32(a,uint32(am))
if a2==a3{goto av
}
if uint32(a3)<uint32(a2){goto aw
}
a6= -1
ax:q=a6
goto c
w:cV=int32(*_u8(a,uint32(h)+16))
if cV&4==0{goto at
}
goto x
y:k=s
goto z
av:a4=4
a5=a1-1
if 2<=a5{am=am-a4
a1=a5
an=an-a4
goto au
}
q=al
goto c
aw:a6=1
goto ax
C:cX= *_i32(a,uint32(E+k<<2))
if cX!=0{goto ay
}
H= -1
az: *_i32(a,uint32(e)+12)=H
a8=H^ -1
*_i32(a,uint32(e)+12)=a8
a9=1
ao=a8&a9|H&G
ap=k+a9
goto D
ay:H=0
goto az
F:J=0
goto G
H:K=0
goto I
J:c0= *_i32(a,uint32(D+k<<2))
if c0!=0{goto aA
}
L= -1
aB: *_i32(a,uint32(e)+12)=L
bj=L^ -1
*_i32(a,uint32(e)+12)=bj
aq=bj|L&y
ar=k+1
goto K
aA:L=0
goto aB
M:O=0
goto N
O:P=0
goto P
R:c3=Fn17652(m,C,n,h)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{c=d
goto b
}
c5=Fn17652(m,j,o,i)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{c=d
goto b
}
c7= *_i32(a,uint32(l0))
c8= *_i32(a,uint32(c7)+136)
c9=m.T0[c8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,j,j,C,b)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9==0{c=d
goto b
}
db= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(db)+132)
dd=m.T0[dc].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,j,b)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{c=d
goto b
}
df= *_i32(a,uint32(l0)+68)
dg=Fn17652(m,g,g,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{c=d
goto b
}
di=Fn17652(m,g,g,j)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di==0{c=d
goto b
}
dk=Fn17652(m,g,g,C)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk!=0{goto j
}
c=d
goto b
aC:dz= *_i32(a,uint32(l0))
dA= *_i32(a,uint32(dz)+136)
dB=m.T0[dA].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,j,i,h,b)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB==0{c=d
goto b
}
dD=Fn17652(m,j,j,h)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD==0{c=d
goto b
}
dF= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(dF)+132)
dH=m.T0[dG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,j,b)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH==0{c=d
goto b
}
dJ=Fn17652(m,g,g,j)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ==0{c=d
goto b
}
dL= *_i32(a,uint32(l0)+68)
dM=Fn17652(m,g,g,dL)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM==0{c=d
goto b
}
goto j
S:bs=o
goto T
U:bt=0
b7=base.B2i32(i==bt)-base.B2i32(o==bt)
goto ap
aD:S= *_i32(a,uint32(o)+4)
dp= *_i32(a,uint32(i)+4)
bF=S-dp
if bF!=0{r=bF
goto d
}
ax=0
if S<=ax{r=ax
goto d
}
bG=S<<2-4
ay=bG+Q
bH=S+1
az=R+bG
aE:bI= *_i32(a,uint32(az))
bJ= *_i32(a,uint32(ay))
if bI==bJ{goto aF
}
if uint32(bJ)<uint32(bI){goto aG
}
bM= -1
aH:r=bM
goto d
V:do=int32(*_u8(a,uint32(i)+16))
if do&4==0{goto aD
}
goto W
X:l=u
goto Y
aF:bK=4
bL=bH-1
if 2<=bL{ay=ay-bK
bH=bL
az=az-bK
goto aE
}
r=ax
goto d
aG:bM=1
goto aH
ab:dq= *_i32(a,uint32(R+l<<2))
if dq!=0{goto aI
}
U= -1
aJ: *_i32(a,uint32(f)+12)=U
bO=U^ -1
*_i32(a,uint32(f)+12)=bO
bP=1
aA=bO&bP|U&T
aB=l+bP
goto ac
aI:U=0
goto aJ
ae:W=0
goto af
ag:X=0
goto ah
ai:dt= *_i32(a,uint32(Q+l<<2))
if dt!=0{goto aK
}
Y= -1
aL: *_i32(a,uint32(f)+12)=Y
bZ=Y^ -1
*_i32(a,uint32(f)+12)=bZ
aC=bZ|Y&B
aD=l+1
goto aj
aK:Y=0
goto aL
al:aa=0
goto am
an:ab=0
goto ao
aq:dw= *_i32(a,uint32(h)+4)
if base.B2i32(dw==0)==0{goto aC
}
goto ar
as:b8= *_i32(a,uint32(b)+36)
if b8!=0{goto aM
}
d0= *_i32(a,uint32(b)+24)
b9=d0-1
*_i32(a,uint32(b)+24)=b9
aE= *_i32(a,uint32(b)+32)
d1= *_i32(a,uint32(b)+20)
ac= *_i32(a,uint32(d1+b9<<2))
if uint32(aE)<=uint32(ac){goto k
}
ca= *_i32(a,uint32(b)+12)
ad=aE-ac
*_i32(a,uint32(b)+12)=ca-ad
aF=1
aG=(ca-aF)&15
if ad&aF==0{aH=ad
aI=aG
goto l
}
cb=1
cc=ad-cb
if aG!=0{aH=cc
aI=aG-cb
goto l
}
d2= *_i32(a,uint32(b)+4)
d3= *_i32(a,uint32(d2)+320)
*_i32(a,uint32(b)+4)=d3
aH=cc
aI=15
l:if aE==ac+aF{goto k
}
aJ=aI
cd=aH
aN:if aJ==0{goto aO
}
aK=aJ-1
aP:if aK!=0{goto aQ
}
d6= *_i32(a,uint32(b)+4)
d7= *_i32(a,uint32(d6)+320)
*_i32(a,uint32(b)+4)=d7
ce=15
aR:cf=cd-2
if cf!=0{aJ=ce
cd=cf
goto aN
}
k: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=ac
goto i
aM: *_i32(a,uint32(b)+36)=b8-1
goto i
aO:d4= *_i32(a,uint32(b)+4)
d5= *_i32(a,uint32(d4)+320)
*_i32(a,uint32(b)+4)=d5
aK=15
goto aP
aQ:ce=aK-1
goto aR
}
func Fn17987(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,g,h,P,q,Q,R,r,S,T,U,V,s,W int32
var X,t,Y,Z,u,aa,f,ab,i,v,ac,ad,ae,w,af,ag int32
var ah,ai,x,aj,ak,y,d,al,am,an,z,ao,j,A,ap,aq int32
var B,ar,c,k,l,C,as,at,au,e,n,o,D,av,E,aw int32
var F,p,ax,ay,G,H,I,az,aA,J,aB,aC,aD,aE,aF,K int32
var aG,b,aH int32
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
m.G0=O-32
g= *_i32(a,uint32(l0)+12)
if g==0{goto c
}
h= *_i32(a,uint32(g))
if h&49648==0{goto c
}
P= *_i32(a,uint32(g)+24)
if P==0{goto c
}
if h!=256{goto h
}
r=0
S=Fn18451(m,l0,r,l1,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=S
b:aH=m.G0
m.G0=aH+32
return b
g:base.Wasm_trap_unreachable()
for{}
c:X= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=X& -2051
if l1==0{goto i
}
*_i32(a,uint32(l0))=l1
f=l0+4
ab= *_i32(a,uint32(l0)+4)
if ab!=l1{goto j
}
i=l1
v=f
k:ac= *_i32(a,uint32(i)+36)
if ac!=0{j=i
A=v
goto e
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9121063,169,8801942)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
w=0
Fn17930(m,6,134,w,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b=0
goto b
l:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9121063,150,8801942)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s=0
Fn17930(m,6,189,s,s)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=0
goto b
h:if h!=128{goto l
}
q=0
Q=Fn18449(m,l0,q,l1,q)
a=m.M
R=m.ExcPending
if R==0{b=Q
goto b
}
a:return 0
d: *_i32(a,uint32(l0)+4)=e
D= *_i32(a,uint32(l0)+16)
if D!=0{goto m
}
av= *_i32(a,uint32(e)+44)
E= *_i32(a,uint32(n))
if E==0{goto n
}
aw= *_i32(a,uint32(E)+108)
F=aw
o:p=m.T0[av].(func(*base.Module,int32)int32)(m,F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+16)=p
if p==0{goto p
}
ay= *_i32(a,uint32(o))
G=p
H=ay
q:I= *_i32(a,uint32(H)+48)
if I==0{goto r
}
aC=m.T0[I].(func(*base.Module,int32,int32)int32)(m,G,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b=aC
goto b
f:C= *_i32(a,uint32(l0)+20)
if C==c{e=c
n=k
o=l
goto d
}
as= *_i32(a,uint32(c)+16)
if as==0{goto s
}
t:Fn17981(m,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l0)+20)=c
e=c
n=k
o=l
goto d
u:ap= *_i32(a,uint32(l0)+20)
Fn17981(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0)+20)=d
B=d+36
ar= *_i32(a,uint32(d)+36)
if ar==0{e=d
n=B
o=f
goto d
}
c=d
k=B
l=f
goto f
e:c=j
k=j+36
l=A
goto f
j:ag=Fn17986(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto v
}
ai= *_i32(a,uint32(l1)+36)
if ai!=0{j=l1
A=f
goto e
}
x= *_i32(a,uint32(l1))
if x!=0{goto w
}
y=9260975
x:d=Fn18051(m,0,1,y,9844351,11322,11323,11324)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if d!=0{goto u
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9121063,190,8801942)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
z=0
Fn17930(m,6,134,z,z)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b=0
goto b
i:t= *_i32(a,uint32(l0)+4)
if t!=0{goto y
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9121063,161,8801942)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
u=0
Fn17930(m,6,139,u,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=0
goto b
y:i=t
v=l0+4
goto k
v:b=0
goto b
w:aj=Fn19057(m,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y=aj
goto x
s:at= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=at+1
goto t
p:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9121063,211,8801942)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
K=0
Fn17930(m,6,134,K,K)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b=0
goto b
m:G=D
H=e
goto q
n:F=0
goto o
r:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9121063,217,8801942)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
J=0
Fn17930(m,6,134,J,J)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=0
goto b
}
func Fn18306(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int64
var Z,aa,ab,ac,ad,ae,af,ag,ah,g,c,h,d,i,b,j int64
var e,ai,k,l,n,o,f,p,aj,q,r,ak,s,t,u,v int64
var w,x,y,z,al,am,A,B,C,D,an,E,F,ao,ap,G int64
var H,aq,ar int64
I=int64(*_u32(a,uint32(l1)))
J=int64(*_u8(a,uint32(l1)+31))
K=int64(*_u8(a,uint32(l1)+30))
L=int64(*_u8(a,uint32(l1)+29))
N=int64(*_u8(a,uint32(l1)+6))
O=int64(*_u8(a,uint32(l1)+5))
P=int64(*_u8(a,uint32(l1)+4))
Q=int64(*_u8(a,uint32(l1)+9))
R=int64(*_u8(a,uint32(l1)+8))
S=int64(*_u8(a,uint32(l1)+7))
T=int64(*_u8(a,uint32(l1)+12))
U=int64(*_u8(a,uint32(l1)+11))
V=int64(*_u8(a,uint32(l1)+10))
W=int64(*_u8(a,uint32(l1)+15))
X=int64(*_u8(a,uint32(l1)+14))
Y=int64(*_u8(a,uint32(l1)+13))
Z=int64(*_u8(a,uint32(l1)+28))
aa=int64(*_u8(a,uint32(l1)+27))
ab=int64(*_u8(a,uint32(l1)+26))
ac=int64(*_u8(a,uint32(l1)+25))
ad=int64(*_u8(a,uint32(l1)+24))
ae=int64(*_u8(a,uint32(l1)+23))
af=int64(*_u8(a,uint32(l1)+21))
ag=int64(*_u8(a,uint32(l1)+20))
ah=int64(*_u8(a,uint32(l1)+22))
g=int64(*_u32(a,uint32(l1)+16))
c=16777216
h=g+c
d=25
i=af<<15|ag<<7|ah<<23+int64(uint64(h)>>(uint(d)%64))
b=33554432
j=i+b
e=4227858432
ai=i-j&e
*_u32(a,uint32(l0)+24)=uint32(ai)
k=13
l=5
n=21
o=ad<<(uint(k)%64)|ae<<(uint(l)%64)|ac<<(uint(n)%64)
f=26
p=o+c
aj=o+int64(uint64(j)>>(uint(f)%64))-p&1040187392
*_u32(a,uint32(l0)+28)=uint32(aj)
q=aa<<12|ab<<4|Z<<20+int64(uint64(p)>>(uint(d)%64))
r=q+b
ak=q-r&e
*_u32(a,uint32(l0)+32)=uint32(ak)
s=10
t=2
u=18
v=19
w=U<<11|V<<3|T<<(uint(v)%64)
x=w+c
y=X<<(uint(s)%64)|Y<<(uint(t)%64)|W<<(uint(u)%64)+int64(uint64(x)>>(uint(d)%64))
z=y+b
al=g-h&4261412864+int64(uint64(z)>>(uint(f)%64))
*_u32(a,uint32(l0)+20)=uint32(al)
am=y-z&e
*_u32(a,uint32(l0)+16)=uint32(am)
A=O<<14|P<<6|N<<22
B=A+c
C=R<<(uint(k)%64)|S<<(uint(l)%64)|Q<<(uint(n)%64)+int64(uint64(B)>>(uint(d)%64))
D=C+b
an=C-D&e
*_u32(a,uint32(l0)+8)=uint32(an)
E=J<<(uint(u)%64)&33292288|(K<<(uint(s)%64)|L<<(uint(t)%64))
F=E+c
ao=E+int64(uint64(r)>>(uint(f)%64))-F&b
*_u32(a,uint32(l0)+36)=uint32(ao)
ap=int64(uint64(D)>>(uint(f)%64))+w-x&234881024
*_u32(a,uint32(l0)+12)=uint32(ap)
G=I+int64(uint64(F)>>(uint(d)%64))*v
H=G+b
aq=A-B&2113929216+int64(uint64(H)>>(uint(f)%64))
*_u32(a,uint32(l0)+4)=uint32(aq)
ar=G-H&e
*_u32(a,uint32(l0))=uint32(ar)
return
}
func Fn18563(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,d,r,X,A,B,e,k,b,c,Y,Z,aa,ab,ac,C int32
var ad,ae,D,af,E,ag,s,ah,F,G,t,l,u,n,g,h int32
var H,I,J,K,L,N,O,ai,aj,v,j,P,ak,al,am,an int32
var Q,ao,ap,aq,ar,as,at,o,w,x,y,au,R,S,av,aw int32
var ax,T,U,ay,z,p,i,q,V,az,aA,aB,f int32
W=m.G0
d=W-16
m.G0=d
r= *_i32(a,uint32(l1)+48)
X= *_i32(a,uint32(l0)+48)
if X==0{goto o
}
if r==0{goto e
}
A=0
if l1!=0{goto p
}
B=A
q:if B==0{j=base.B2i32(l0|l1==A)
goto c
}
e= *_i32(a,uint32(l1)+52)
k= *_i32(a,uint32(l0)+52)
b= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(l1)+48)
if b==c{n=b
g=e
h=k
goto d
}
if b==0{goto k
}
if c==0{goto k
}
Y= *_i32(a,uint32(c)+12)
Z=Fn18436(m,b,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto l
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9133552,387,8832805)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
C=0
Fn17930(m,6,101,C,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
j= -1
c:f=j
b:m.G0=d+16
return f
e:Q= *_i32(a,uint32(l1))
if Q==0{goto f
}
ao= *_i32(a,uint32(l1)+48)
if ao!=0{goto f
}
ap= *_i32(a,uint32(l0)+48)
aq=Fn19057(m,Q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn18436(m,ap,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto f
}
f= -1
goto b
r:P= *_i32(a,uint32(l0))
if P==0{goto e
}
ak=Fn19057(m,P)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn18436(m,r,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto e
}
f= -1
goto b
o:if r!=0{goto r
}
f= -2
goto b
p:B=l0
goto q
g:j=v
goto c
s:v=1
goto g
m:O=0
if N!=0{v=O
goto g
}
if L!=0{v=O
goto g
}
ai=Fn18443(m,I,J,K,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j=ai
goto c
d:if g|h==0{goto s
}
H=0
I=n
J=h
K=g
L=base.B2i32(g==H)
N=base.B2i32(h==H)
goto m
h:if b==0{goto t
}
ag= *_i32(a,uint32(b)+104)
if ag==0{t=c
l=b
u=e
goto n
}
if e==0{goto u
}
s=Fn18421(m,l1,b,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if s!=0{goto v
}
F=c
w:if s!=0{goto x
}
G=e
y:t=F
l=b
u=G
n:if t==l{n=l
g=u
h=k
goto d
}
j= -2
goto c
l:ae= *_i32(a,uint32(c)+104)
if ae==0{goto h
}
if k==0{goto z
}
D=Fn18421(m,l0,c,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D==0{goto h
}
E=0
I=c
J=D
K=e
L=base.B2i32(e==E)
N=E
goto m
k:if c==0{goto h
}
goto l
a:return 0
z:n=c
g=e
h=0
goto d
t:t=c
l=0
u=e
goto n
u:n=b
g=0
h=k
goto d
v:F=b
goto w
x:G=s
goto y
f:o= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+12)=o
w= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(d)+8)=w
x= *_i32(a,uint32(l1)+52)
y= *_i32(a,uint32(l0)+52)
if w==0{goto i
}
au= *_i32(a,uint32(w)+104)
if au==0{goto i
}
R=0
S=Fn18564(m,l0,R,d+8,R)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if S==0{goto i
}
aw= *_i32(a,uint32(d)+8)
p=S
i=aw
q=x
j:V= -2
if i==0{f=V
goto b
}
az= *_i32(a,uint32(d)+8)
if i!=az{f=V
goto b
}
aA=Fn18443(m,i,p,q,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f=aA
goto b
i:if o==0{goto A
}
ax= *_i32(a,uint32(o)+104)
if ax==0{goto B
}
T=0
U=Fn18564(m,l1,T,d+12,T)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
z= *_i32(a,uint32(d)+12)
if U==0{goto C
}
*_i32(a,uint32(d)+8)=z
p=y
i=z
q=U
goto j
A:f= -2
goto b
B:p=y
i=o
q=x
goto j
C:p=y
i=z
q=x
goto j
}
func Fn18733(m*base.Module,l0 int32){a:=m.M
var k,w,l,x,d,h,y,z,A,B,n,C,c,D,E,F int32
var G,H,I,J,o,K,p,L,q,N,r,O,b,P,Q,i int32
var R,S,T,U,V,W,e,X,Y,f,Z,aa,ab,s,ac,g int32
var ad,ae,af,t,ag,u,ah,j,ai,aj,ak,v,al int32
k= *_i32(a,uint32(l0)+88)
if k!=0{goto b
}
c:l= *_i32(a,uint32(l0)+108)
if l!=0{goto d
}
e:d= *_i32(a,uint32(l0)+116)
if d!=0{goto f
}
g:n= *_i32(a,uint32(l0)+128)
if n!=0{goto h
}
i:c= *_i32(a,uint32(l0)+132)
if c!=0{goto j
}
k:o= *_i32(a,uint32(l0)+136)
if o!=0{goto l
}
m:p= *_i32(a,uint32(l0)+140)
if p!=0{goto n
}
o:q= *_i32(a,uint32(l0)+92)
if q!=0{goto p
}
q:r= *_i32(a,uint32(l0)+84)
if r!=0{goto r
}
s:b= *_i32(a,uint32(l0)+96)
if b!=0{goto t
}
u:e= *_i32(a,uint32(l0)+100)
if e!=0{goto v
}
w:f= *_i32(a,uint32(l0)+104)
if f!=0{goto x
}
y:s= *_i32(a,uint32(l0)+120)
if s!=0{goto z
}
A:g= *_i32(a,uint32(l0)+112)
if g!=0{goto B
}
C:t= *_i32(a,uint32(l0)+148)
if t!=0{goto D
}
E:u= *_i32(a,uint32(l0)+144)
if u!=0{goto F
}
G:j= *_i32(a,uint32(l0)+124)
if j!=0{goto H
}
I:v= *_i32(a,uint32(l0)+152)
if v!=0{goto J
}
K:return
b:Fn19216(m,k)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l0)+88)=0
goto c
}
a:return
d:Fn19285(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+108)=0
goto e
f:h= *_i32(a,uint32(d)+4)
if h!=0{goto L
}
M:Fn19451(m,h,11654)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(d))
Fn19031(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18829(m,d,9130436,55)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+116)=0
goto g
L: *_i32(a,uint32(h)+24)=11653
goto M
h:Fn19216(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+128)=0
goto i
j:D= *_i32(a,uint32(c)+4)
Fn18717(m,D,11275)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(c)+4)
Fn18712(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(c))
Fn19031(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18829(m,c,9118660,803)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+132)=0
goto k
l:Fn19216(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
goto m
n:Fn19216(m,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
goto o
p:Fn18958(m,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
goto q
r:Fn19251(m,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
goto s
t:if b!=0{goto N
}
O: *_i32(a,uint32(l0)+96)=0
goto u
N:P=int32(*_u8(a,uint32(b)))
Q=P&254
*_u8(a,uint32(b))=uint8(Q)
i= *_i32(a,uint32(b)+12)
if i!=0{goto P
}
Q:Fn19451(m,i,11616)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+4)
Fn18755(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+8)
Fn19031(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn18829(m,b,9125129,583)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto O
P: *_i32(a,uint32(i)+24)=11615
goto Q
v:if e!=0{goto R
}
S: *_i32(a,uint32(l0)+100)=0
goto w
R:Fn18717(m,e,11815)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn18712(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto S
x:if f!=0{goto T
}
U: *_i32(a,uint32(l0)+104)=0
goto y
T:Z= *_i32(a,uint32(f))
Fn19245(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn18829(m,f,9118368,137)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto U
z:Fn18829(m,s,9131473,27)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+120)=0
goto A
B:if g!=0{goto V
}
W: *_i32(a,uint32(l0)+112)=0
goto C
V:ad= *_i32(a,uint32(g))
Fn19031(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn18829(m,g,9130260,296)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto W
D:Fn18829(m,t,9131495,30)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+148)=0
goto E
F:Fn18829(m,u,9131449,44)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
goto G
H:ai= *_i32(a,uint32(j)+8)
Fn19031(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn18829(m,j,9132577,47)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+124)=0
goto I
J:Fn19451(m,v,11601)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
goto K
}
func Fn19928(m*base.Module,l0 int32)int32{a:=m.M
var F,X,Y,Z,aa,ab,ac,ad,ae,G,af,g,v,h,k,ag int32
var ah,ai,b,aj,ak,al,am,an,i,w,l,ao,ap,aq,n,H int32
var x,o,ar,as,at,y,I,au,av,aw,p,J,K,L,c,z int32
var e,A,d,B,C,ax,ay,az,N,aA,aB,O,aC,aD,aE,q int32
var P,aF,aG,aH,Q,aI,R,aJ,aK,aL,aM,aN,D,r,aO,aP int32
var aQ,s,S,T,aR,aS,aT,U,aU,aV,aW,aX,aY,V,j,E int32
var t,aZ,a0,a1,u,f,W,a2 int32
F=0
X=m.G0
Y=m.G4
if X-Y<65536{goto m
}
Z=m.G0
m.G0=Z-32
aa= *_i32(a,uint32(l0)+144)
if aa!=0{goto n
}
G= *_i32(a,uint32(l0)+84)
if G==0{goto o
}
af= *_i32(a,uint32(G))
g=af
p:v= *_i32(a,uint32(l0)+84)
h=g-1
k=0
if v==k{b=k
goto e
}
if h<0{b=k
goto e
}
ag= *_i32(a,uint32(v))
if ag<=h{b=k
goto e
}
ah= *_i32(a,uint32(v)+4)
ai= *_i32(a,uint32(ah+h<<2))
b=ai
e: *_i32(a,uint32(l0)+96)=h
aj= *_i32(a,uint32(l0)+140)
if aj!=0{p=F
goto f
}
ak=Fn19723(m,b,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{p=b
goto f
}
am= *_i32(a,uint32(l0)+20)
an=int32(*_u8(a,uint32(am)+22))
if an&8!=0{p=b
goto f
}
if 2<=g{goto q
}
H=0
*_i32(a,uint32(l0)+96)=H
if b==H{goto r
}
I=b
s: *_i32(a,uint32(l0)+100)=21
*_i32(a,uint32(l0)+104)=I
au= *_i32(a,uint32(l0)+32)
av=m.T0[au].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{f=F
goto b
}
p=b
f:if g<=0{f=1
goto b
}
J=p
K=b
L=h
t:z=J
A=K
B=L
c=z
e=A
d=B
u:if c==0{goto c
}
C=base.B2i32(c!=e)
if C==0{goto v
}
w:N=C+d
if C==0{goto x
}
y:aB= *_i32(a,uint32(c)+132)
O=aB&2
aC=int32(*_u8(a,uint32(e)+133))
if aC&4!=0{goto z
}
if O==0{goto d
}
aE=int32(*_u8(a,uint32(c)+136))
if aE&4!=0{goto d
}
q=32
j:if q==0{goto k
}
*_i32(a,uint32(l0)+104)=c
*_i32(a,uint32(l0)+96)=N
*_i32(a,uint32(l0)+100)=q
P=0
aF= *_i32(a,uint32(l0)+32)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,P,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{f=P
goto b
}
k:Q=Fn19828(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if Q==0{goto A
}
aM=Fn19953(m,e,Q)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if 0<aM{goto c
}
*_i32(a,uint32(l0)+96)=d
if e==0{goto B
}
S=e
C: *_i32(a,uint32(l0)+100)=7
*_i32(a,uint32(l0)+104)=S
T=0
aR= *_i32(a,uint32(l0)+32)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,T,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{f=T
goto b
}
c:U=0
aU=Fn19907(m,l0,e,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{f=U
goto b
}
*_i32(a,uint32(l0)+104)=e
*_i32(a,uint32(l0)+108)=c
*_i32(a,uint32(l0)+96)=d
aW= *_i32(a,uint32(l0)+32)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,1,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{f=U
goto b
}
V=1
if d==0{f=V
goto b
}
j=0
E= *_i32(a,uint32(l0)+84)
t=d-1
if E==j{u=j
goto g
}
if t<0{u=j
goto g
}
aZ= *_i32(a,uint32(E))
if aZ<=t{u=j
goto g
}
a0= *_i32(a,uint32(E)+4)
a1= *_i32(a,uint32(a0+t<<2))
u=a1
g:if j<d{z=e
A=u
B=t
c=z
e=A
d=B
goto u
}
f=V
b:W=f
D:a2=m.G0
m.G0=a2+32
return W
m:base.Wasm_trap_unreachable()
for{}
n:ab= *_i32(a,uint32(l0)+100)
ac= *_i32(a,uint32(l0)+32)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,base.B2i32(ab==0),l0)
a=m.M
ae=m.ExcPending
if ae==0{W=base.B2i32(ad!=0)
goto D
}
a:return 0
o:g= -1
goto p
q:i=g-2
*_i32(a,uint32(l0)+96)=i
w= *_i32(a,uint32(l0)+84)
l=0
if w==l{n=l
goto h
}
if i<0{n=l
goto h
}
ao= *_i32(a,uint32(w))
if ao<=i{n=l
goto h
}
ap= *_i32(a,uint32(w)+4)
aq= *_i32(a,uint32(ap+i<<2))
n=aq
h:J=b
K=n
L=i
goto t
r:x= *_i32(a,uint32(l0)+84)
o=0
if x==o{y=o
goto l
}
ar= *_i32(a,uint32(x))
if ar<=o{y=o
goto l
}
as= *_i32(a,uint32(x)+4)
at= *_i32(a,uint32(as+0))
y=at
l:I=y
goto s
v:ax= *_i32(a,uint32(l0)+20)
ay=int32(*_u8(a,uint32(ax)+21))
if ay&64==0{goto c
}
az=int32(*_u8(a,uint32(c)+133))
if az&32==0{goto c
}
goto w
x:aA=int32(*_u8(a,uint32(c)+132))
if aA&16==0{goto k
}
goto y
d:q=0
goto j
z:if O==0{goto d
}
aD=int32(*_u8(a,uint32(c)+136))
if aD&128!=0{goto d
}
q=39
goto j
A: *_i32(a,uint32(l0)+104)=c
*_i32(a,uint32(l0)+96)=N
*_i32(a,uint32(l0)+100)=6
R=0
aJ= *_i32(a,uint32(l0)+32)
aK=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,R,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto c
}
f=R
goto b
B:D= *_i32(a,uint32(l0)+84)
r=0
if D==r{s=r
goto i
}
if d<0{s=r
goto i
}
aO= *_i32(a,uint32(D))
if aO<=d{s=r
goto i
}
aP= *_i32(a,uint32(D)+4)
aQ= *_i32(a,uint32(aP+d<<2))
s=aQ
i:S=s
goto C
}
func Fn20192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,K,b,y,z,f,j,g,n,k,l,o,p,L,N,O int32
var A,B,P,t,u,Q,R,S,q,c,r,s,h,i,C,D int32
var T,U,V,W,v,X,E,F,Y,Z,aa,ab,ac,w,ad,ae int32
var af,G,ag,H,ah,ai,aj,ak,I,J,al,am,x,an,d int32
var ao,ap int64
e=0
K=m.G0
b=K-16
m.G0=b
*_i32(a,uint32(b)+12)=e
if l0==e{d=e
goto b
}
y=1
if l1==0{d=y
goto b
}
z= *_i32(a,uint32(l1))
if z==0{d=y
goto b
}
f=l1
j=0
g=z
n=e
k=e
l=e
o=e
p=e
h:L=int32(*_u8(a,uint32(g)))
switch L-107{case 0:goto i
default:q=j
c=n
r=k
s=l
h=o
i=p
case 8:goto j
case 9:goto k
}
c:C=f+20
D= *_i32(a,uint32(C))
if D!=0{f=C
j=q
g=D
n=c
k=r
l=s
o=h
p=i
goto h
}
if c==0{goto d
}
T= *_i32(a,uint32(c)+4)
if T==5{goto l
}
m:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9120663,224,8567614)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=0
Fn17930(m,57,103,v,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=v
b:m.G0=b+16
return d
e:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9109529,u,8672354)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b))=g
Fn17930(m,57,252,9040380,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=0
goto b
n:if l==0{q=j
c=f
r=k
s=f
h=o
i=p
goto c
}
u=148
goto e
f:q=j
c=n
r=k
s=l
h=o
i=p
goto c
k:A=int32(*_u8(a,uint32(g)+1))
if A!=97{goto o
}
B=int32(*_u8(a,uint32(g)+2))
if B!=103{goto p
}
P=int32(*_u8(a,uint32(g)+3))
t=0-P
g:if t==0{goto n
}
goto f
j:O=Fn37990(m,9072660,g+1)
a=m.M
if O!=0{goto f
}
if k==0{q=j
c=n
r=f
s=l
h=o
i=f
goto c
}
u=137
goto e
i:N=Fn37990(m,8762351,g+1)
a=m.M
if N!=0{goto f
}
if j==0{q=f
c=n
r=k
s=l
h=f
i=p
goto c
}
u=126
goto e
o:t=97-A
goto g
p:t=103-B
goto g
a:return 0
d:if i!=0{goto q
}
r:H=1
if h==0{d=H
goto b
}
ah=Fn18900(m,h,b+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto s
}
aj= *_i32(a,uint32(b)+8)
ak= *_i32(a,uint32(l0)+24)
if aj==ak{d=H
goto b
}
I=250
J=105
t:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9120663,I,8567614)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
x=0
Fn17930(m,57,J,x,x)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=x
goto b
u:E=int32(*_u8(a,uint32(l0)+408))
if E&1!=0{goto d
}
F= *_i32(a,uint32(c)+8)
ao= *_i64(a,uint32(F)+8)
*_i64(a,uint32(l0)+132)=ao
ap= *_i64(a,uint32(F))
*_i64(a,uint32(l0)+124)=ap
Y=E|2
*_u8(a,uint32(l0)+408)=uint8(Y)
goto d
l:U= *_i32(a,uint32(c)+12)
if U==16{goto u
}
goto m
q:Z=Fn18900(m,i,b+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto v
}
ae=int32(*_u8(a,uint32(l0)+408))
af= *_i32(a,uint32(b)+12)
if af!=0{goto w
}
G=0
x:ag=ae&223|G
*_u8(a,uint32(l0)+408)=uint8(ag)
goto r
v:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9120663,235,8567614)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
w=0
Fn17930(m,57,103,w,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=w
goto b
w:G=32
goto x
s:I=245
J=103
goto t
}
func Fn20253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,Q,b,R,i,S,r,T,U,s,t,V,W,u,v,X int32
var Y,Z,aa,ab,ac,o,ad,w int32
var ae,af,ag,ah,x,c,d,y,e,j,f,k,g,l,z,A int64
var B,C,D,h,E,F,p,G,H,I,J,K,L,N,O,q int64
var P,ai,aj int64
n=0
Q=m.G0
b=Q-32
m.G0=b
*_i32(a,uint32(b)+12)=16
R= *_i32(a,uint32(l0)+40)
i=Fn18460(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if i!=0{goto d
}
w=n
e:m.G0=b+32
return w
a:return 0
d:if 16<=uint32(l3){goto f
}
x=0
*_i64(a,uint32(b)+24)=x
*_i64(a,uint32(b)+16)=x
if l3!=0{goto g
}
h:u=16
v=b+u
X=128
*_u8(a,uint32(v+l3))=uint8(X)
c= *_i64(a,uint32(l0))
d=56
y=c<<(uint(d)%64)
e=65280
j=40
f=16711680
k=24
g=4278190080
l=8
z=c&f<<(uint(k)%64)|c&g<<(uint(l)%64)
A=y|c&e<<(uint(j)%64)|z
B=A|(int64(uint64(c)>>(uint(l)%64))&g|int64(uint64(c)>>(uint(k)%64))&f|(int64(uint64(c)>>(uint(j)%64))&e|int64(uint64(c)>>(uint(d)%64))))
C=1
D=B<<(uint(C)%64)
h= *_i64(a,uint32(l0)+8)
E=h<<(uint(d)%64)
F=63
p=D|int64(uint64(E)>>(uint(F)%64))
G=7
H=23
I=39
J=p<<(uint(d)%64)|p&e<<(uint(j)%64)|(p&f<<(uint(k)%64)|p&g<<(uint(l)%64))|(int64(uint64(B)>>(uint(G)%64))&g|int64(uint64(z)>>(uint(H)%64))&f|(int64(uint64(A)>>(uint(I)%64))&e|int64(uint64(D)>>(uint(d)%64))))
*_i64(a,uint32(l0))=J
K=h&f<<(uint(k)%64)|h&g<<(uint(l)%64)
L=K|(E|h&e<<(uint(j)%64))
N=L|(int64(uint64(h)>>(uint(l)%64))&g|int64(uint64(h)>>(uint(k)%64))&f|(int64(uint64(h)>>(uint(j)%64))&e|int64(uint64(h)>>(uint(d)%64))))
O=N<<(uint(C)%64)
q=O^y>>(uint(F)%64)&135
P=q<<(uint(d)%64)|q&e<<(uint(j)%64)|(q&f<<(uint(k)%64)|q&g<<(uint(l)%64))|(int64(uint64(N)>>(uint(G)%64))&g|int64(uint64(K)>>(uint(H)%64))&f|(int64(uint64(L)>>(uint(I)%64))&e|int64(uint64(O)>>(uint(d)%64))))
*_i64(a,uint32(l0)+8)=P
ai= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=ai^J
aj= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=aj^P
Y=Fn18463(m,i,v,u)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto c
}
o=n
b:Fn18459(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
w=o
goto e
c:aa=Fn18464(m,i,l1,b+12,16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+12)
o=base.B2i32(aa!=0)&base.B2i32(ac==16)
goto b
f:r=l3-16
T=Fn18463(m,i,l2,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{o=n
goto b
}
s=l2+r
ae= *_i64(a,uint32(s))
af= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+16)=ae^af
ag= *_i64(a,uint32(s)+8)
ah= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=ag^ah
t=16
V=Fn18463(m,i,b+t,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{o=n
goto b
}
goto c
g:base.MemoryCopy(m,b+16,l2,l3)
goto h
}
func Fn21632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,B,b,C,D,k,E,F,r,G,l,H,I,s,J,n int32
var K,L,t,N,u,O,P,v,Q,w,R,S,o,T,U,x int32
var y,e,c,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var h,i,j,ai,aj,ak,al,am,an,ao,ap,aq,ar,z,p,q int32
var A,d,as,at,f int32
g=0
B=m.G0
b=B-96
m.G0=b
C=Fn21633(m,l0,l3)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{f=g
goto c
}
k= *_i32(a,uint32(l0+4))
if k==0{goto e
}
l= *_i32(a,uint32(l0)+12)
if l==0{goto f
}
n= *_i32(a,uint32(l0)+20)
if n==0{goto g
}
u= *_i32(a,uint32(l0)+32)
if u==0{goto h
}
w=int32(*_u8(a,uint32(l0)+28))
if w==0{goto i
}
U= *_i32(a,uint32(l0)+36)
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(b)+95)=uint8(w)
e=0
*_i32(a,uint32(b)+12)=e
c=Fn17984(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{f=e
goto c
}
W=Fn17991(m,c,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{d=e
goto b
}
Y=Fn17992(m,c,l,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{d=e
goto b
}
aa=Fn17992(m,c,n,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{d=e
goto b
}
ac=Fn17992(m,c,b+95,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{d=e
goto b
}
ae=Fn17992(m,c,u,U)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{d=e
goto b
}
ag=Fn17994(m,c,b+16,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{d=e
goto b
}
h= *_i32(a,uint32(b)+12)
if uint32(l2)<uint32(h){goto j
}
if h!=0{goto k
}
l:if uint32(l2)<=uint32(h){goto d
}
i=h
m:j=0
ai=Fn17991(m,c,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{d=j
goto b
}
ak=Fn17992(m,c,l,y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{d=j
goto b
}
am=Fn17992(m,c,n,x)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{d=j
goto b
}
ao=Fn17992(m,c,l1,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{d=j
goto b
}
aq=Fn17994(m,c,b+16,b+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{d=j
goto b
}
z=l1+i
p= *_i32(a,uint32(b)+12)
q=p+i
if uint32(l2)<uint32(q){goto n
}
if p!=0{goto o
}
p:if uint32(q)<uint32(l2){i=q
goto m
}
d:d=1
b:Fn17985(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn18832(m,b+16,64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=d
c:m.G0=b+96
return f
a:return 0
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9130811,195,8877598)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
r=0
Fn17930(m,57,129,r,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=g
goto c
f:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9130811,199,8877598)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
s=0
Fn17930(m,57,128,s,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=g
goto c
g:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9130811,203,8877598)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=0
Fn17930(m,57,135,t,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f=g
goto c
h:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9130811,207,8877598)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
v=0
Fn17930(m,57,133,v,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=g
goto c
i:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9130811,211,8877598)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=0
Fn17930(m,57,134,o,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=o
goto c
j:if l2==0{goto d
}
base.MemoryCopy(m,l1,b+16,l2)
goto d
k:base.MemoryCopy(m,l1,b+16,h)
goto l
n:A=l2-i
if A==0{goto d
}
base.MemoryCopy(m,z,b+16,A)
goto d
o:base.MemoryCopy(m,z,b+16,p)
goto p
}
func Fn21685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,u,b,v,e,w,l,x,y,z,A,B,C,D,E,F int32
var G,H,n,k,I,J,c,K,L,N,O,P,Q,R,S,h int32
var T,U,V,o,W,X,Y,p,Z,aa,ab,q,ac,g,ad,ae int32
var f,af,r,ag,ah,s,ai,aj,ak,al,am,an,t,ao,ap,aq int32
var ar,i,as,d int32
j=0
u=m.G0
b=u-288
m.G0=b
v= *_i32(a,uint32(l0)+16)
if v==1{goto g
}
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9126502,774,8893190)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=0
Fn17930(m,57,125,q,q)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d= -2
b:m.G0=b+288
return d
e:g=0
ad= *_i32(a,uint32(c)+8)
ae= *_i32(a,uint32(c)+12)
f=Fn17793(m,ad,ae,4,b+144,133,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if f==0{i=g
goto d
}
r= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(r)+8)
ah= *_i32(a,uint32(r)+12)
s=Fn17793(m,ag,ah,4,b,133,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if s==0{i=g
goto d
}
if f==s{goto h
}
i:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9126502,681,8695816)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17930(m,57,158,8416901,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17726(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=g
goto b
g:e= *_i32(a,uint32(l0)+36)
if l1==0{goto j
}
y= *_i32(a,uint32(l4))
z= *_i32(a,uint32(e)+16)
if uint32(y)<uint32(z){goto k
}
D= *_i32(a,uint32(l2))
E= *_i32(a,uint32(e)+20)
if uint32(D)<uint32(E){goto l
}
n= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0)+12)
c=Fn17752(m,I,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{goto c
}
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+8)
O=Fn17742(m,c,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto c
}
if k==0{goto f
}
if n==0{goto f
}
Q=Fn17731(m,c,k,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<=0{goto c
}
goto e
j:if l2|l4==0{d=j
goto b
}
if l2!=0{goto m
}
n:l=1
if l4==0{d=l
goto b
}
x= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l4))=x
d=l
goto b
m:w= *_i32(a,uint32(e)+20)
*_i32(a,uint32(l2))=w
goto n
k:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9126502,661,8695816)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17930(m,57,142,8795603,0)
a=m.M
C=m.ExcPending
if C==0{d=j
goto b
}
a:return 0
l:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9126502,665,8695816)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17930(m,57,142,8795624,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=j
goto b
c:Fn17726(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
p=0
Fn17726(m,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=p
goto b
f:S= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(S)+28)
if 66<uint32(h){goto c
}
T= *_i32(a,uint32(l0)+8)
U=Fn19278(m,T,b+144,h,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{goto c
}
o=Fn17731(m,c,b+144,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if k!=b+144{goto o
}
if 0<o{goto e
}
goto c
o:Fn18832(m,b+144,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<o{goto e
}
goto c
d:Fn17726(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=i
goto b
p:t= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+4)
ap=Fn21686(m,l0,l3,c,t,ao,t,b+144,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{i=g
goto d
}
if f!=0{goto q
}
r: *_i32(a,uint32(l2))=f
ar= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l4))=ar
i=1
goto d
h:aj= *_i32(a,uint32(e)+24)
if f==aj{goto p
}
goto i
q:base.MemoryCopy(m,l1,b+144,f)
goto r
}
func Fn22956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,c,n,P,o,Q,p,R,S,f,T,U,V,W,X,Y int32
var Z,aa,ab,ac,q,r,ad,g,ae,h,i,j,s,af,ag,t int32
var ah,u,ai,aj,ak,al,d,am,v,w,an,ao,x,ap,y,aq int32
var ar,z,as,A,B,C,D,E,F,at,au,G,av,H,aw,k int32
var I,e,ax,ay,J,az,aA,b int32
var aB,K,L,N,aC,l,aD,aE,aF int64
O=m.G0
c=O-32
m.G0=c
n= *_i32(a,uint32(l0)+44)
if n!=0{b=n
goto b
}
P= *_i32(a,uint32(l0)+232)
if P!=0{goto e
}
k:o=int32(*_u8(a,uint32(l0)+18))
if base.B2i32(4<=uint32(o))&base.B2i32(o!=5)!=0{goto e
}
Q=int32(*_u8(a,uint32(l0)+13))
if Q==0{goto l
}
m:U=4
*_u8(a,uint32(l0)+18)=uint8(U)
e:Z=int32(*_u8(a,uint32(l0)+7))
if Z!=0{goto c
}
aa= *_i32(a,uint32(l0)+68)
ab= *_i32(a,uint32(aa))
if ab==0{goto f
}
ac=int32(*_u8(a,uint32(l0)+5))
if ac==4{goto f
}
q= *_i32(a,uint32(l0)+64)
r= *_i32(a,uint32(q))
if r==0{goto n
}
ad= *_i32(a,uint32(r)+48)
g=m.T0[ad].(func(*base.Module,int32)int32)(m,q)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if g&512==0{h=g
goto g
}
A=g
B=1
o:if A&1024!=0{goto h
}
C=int32(*_u8(a,uint32(l0)+10))
if C==3{goto p
}
D=0
q:E=D|C
if E==0{goto h
}
F= *_i32(a,uint32(l0)+68)
at= *_i32(a,uint32(F))
au= *_i32(a,uint32(at)+20)
G=m.T0[au].(func(*base.Module,int32,int32)int32)(m,F,E)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if G!=0{b=G
goto b
}
h:aF= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+88)=aF
if base.B2i32(l1==0)|B!=0{goto c
}
*_i32(a,uint32(l0)+48)=0
H=Fn23206(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if H!=0{b=H
goto b
}
c:k= *_i32(a,uint32(l0)+228)
I= *_i32(a,uint32(k))
if I!=0{goto r
}
i:az=4
*_u8(a,uint32(l0)+17)=uint8(az)
aA= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+8)=aA
b=0
b:m.G0=c+32
return b
s:b=5
goto b
t:V= *_i32(a,uint32(l0)+196)
W= *_i32(a,uint32(l0)+192)
X=m.T0[W].(func(*base.Module,int32)int32)(m,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto k
}
goto s
l:p= *_i32(a,uint32(l0)+64)
R= *_i32(a,uint32(p))
S= *_i32(a,uint32(R)+28)
f=m.T0[S].(func(*base.Module,int32,int32)int32)(m,p,4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if f==5{goto t
}
if f!=0{b=f
goto b
}
goto m
a:return 0
g: *_i64(a,uint32(c)+8)= -2926318169871755815
i= *_i32(a,uint32(l0)+48)
j=8
*_i32(a,uint32(c)+16)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(i,j)
s= *_i32(a,uint32(l0)+68)
K= *_i64(a,uint32(l0)+80)
if K==0{goto u
}
L=1
N=int64(*_u32(a,uint32(l0)+156))
aC=base.I64_div_s(K-L,N)
l=(aC+L)*N
v:af= *_i32(a,uint32(s))
ag= *_i32(a,uint32(af)+8)
t=m.T0[ag].(func(*base.Module,int32,int32,int32,int64)int32)(m,s,c+24,j,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if t==0{goto w
}
d=t
x:if d==522{goto j
}
if d!=0{b=d
goto b
}
j:if h&1024!=0{goto d
}
am=int32(*_u8(a,uint32(l0)+8))
if am==0{goto d
}
v=int32(*_u8(a,uint32(l0)+10))
if v==0{goto d
}
w= *_i32(a,uint32(l0)+68)
an= *_i32(a,uint32(w))
ao= *_i32(a,uint32(an)+20)
x=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,w,v)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if x!=0{b=x
goto b
}
d:y= *_i32(a,uint32(l0)+68)
aE= *_i64(a,uint32(l0)+88)
aq= *_i32(a,uint32(y))
ar= *_i32(a,uint32(aq)+12)
z=m.T0[ar].(func(*base.Module,int32,int32,int32,int64)int32)(m,y,c+8,12,aE)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if z!=0{b=z
goto b
}
A=h
B=0
goto o
f:aB= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+88)=aB
goto c
n:h=0
goto g
u:l=0
goto v
w:aD= *_i64(a,uint32(c)+24)
if aD!= -2926318169871755815{goto j
}
u= *_i32(a,uint32(l0)+68)
ai= *_i32(a,uint32(u))
aj= *_i32(a,uint32(ai)+12)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int64)int32)(m,u,24563564,1,l)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=ak
goto x
p:D=16
goto q
r:e=I
y:ax=int32(*_u16(a,uint32(e)+28))
ay=ax&65527
*_u16(a,uint32(e)+28)=uint16(ay)
J= *_i32(a,uint32(e)+40)
if J!=0{e=J
goto y
}
goto i
goto i
}
func Fn23190(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,A,B,C,f,D,j,k,l,E,F,G,n,H,I int32
var J,d,K,L,N,O,P,g,Q,R,S,h,T,o,U,V int32
var i,W,p,X,q,Y,Z,aa,ab,c,ac,e,r,ad,ae,af int32
var ag,s,ah,b,ai,aj,t,ak int32
var u,v,w,x int64
_=R
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
m.G0=A-32
B= *_i32(a,uint32(l0)+24)
if B<=l1{goto f
}
g:E=int32(*_u8(a,uint32(l0)+43))
if E==2{goto h
}
q= *_i32(a,uint32(l0)+4)
Y=int32(*_u8(a,uint32(l0)+44))
Z= *_i32(a,uint32(l0)+32)
aa= *_i32(a,uint32(q))
ab= *_i32(a,uint32(aa)+52)
c=m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,q,l1,32768,Y,Z+l1<<2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if c==0{goto i
}
if c&255!=8{b=c
goto a
}
af=int32(*_u8(a,uint32(l0)+46))
ag=af|2
*_u8(a,uint32(l0)+46)=uint8(ag)
if c!=8{goto j
}
s=0
k:b=s
a:ai= *_i32(a,uint32(l0)+32)
aj= *_i32(a,uint32(ai+l1<<2))
*_i32(a,uint32(l2))=aj
t=b
l:ak=m.G0
m.G0=ak+32
return t
e:base.Wasm_trap_unreachable()
for{}
f:C= *_i32(a,uint32(l0)+32)
f=Fn22861(m,C,base.I64_extend_i32_u(l1<<2+4))
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if f==0{goto m
}
j=l1+1
k= *_i32(a,uint32(l0)+24)
l=(j-k)<<2
if l!=0{goto n
}
o: *_i32(a,uint32(l0)+24)=j
*_i32(a,uint32(l0)+32)=f
goto g
b:return 0
m: *_i32(a,uint32(l2))=0
t=7
goto l
n:base.MemoryFill(m,f+k<<2,int32(0),l)
goto o
c:ah= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(ah+l1<<2))=0
b=7
goto a
h:F= *(*int32)(unsafe.Add(a,_consts[106]))
if F!=0{goto p
}
V= *(*int32)(unsafe.Add(a,_consts[108]))
i=m.T0[V].(func(*base.Module,int32)int32)(m,32768)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if i==0{goto c
}
p=0
base.MemoryFill(m,i,p,int32(32768))
X= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(X+l1<<2))=i
b=p
goto a
p:G= *(*int32)(unsafe.Add(a,_consts[107]))
n=m.T0[G].(func(*base.Module,int32)int32)(m,32768)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[109]))
if uint32(I)<=32767{goto q
}
r:u= *(*int64)(unsafe.Add(a,_consts[110]))
if u<=0{goto d
}
v=base.I64_extend_i32_s(n)
w=int64(*(*uint32)(unsafe.Add(a,_consts[111])))
if u-v<=w{goto s
}
*(*int32)(unsafe.Add(a,_consts[112]))=0
d:J= *(*int32)(unsafe.Add(a,_consts[108]))
d=m.T0[J].(func(*base.Module,int32)int32)(m,n)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if d==0{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[113]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *(*int32)(unsafe.Add(a,_consts[111]))
g=N+P
*(*int32)(unsafe.Add(a,_consts[111]))=g
Q= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(Q)<uint32(g){goto t
}
u:R=28166884
S= *(*int32)(unsafe.Add(a,_consts[115]))
h=S+1
*(*int32)(unsafe.Add(a,_consts[115]))=h
T= *(*int32)(unsafe.Add(a,_consts[116]))
if uint32(T)<uint32(h){goto v
}
w:o=0
base.MemoryFill(m,d,o,int32(32768))
U= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(U+l1<<2))=d
b=o
goto a
q: *(*int32)(unsafe.Add(a,_consts[109]))=32768
goto r
s: *(*int32)(unsafe.Add(a,_consts[112]))=1
x= *(*int64)(unsafe.Add(a,_consts[117]))
if x==0{goto d
}
if w<x-v{goto d
}
goto c
t: *(*int32)(unsafe.Add(a,_consts[114]))=g
goto u
v: *(*int32)(unsafe.Add(a,_consts[116]))=h
goto w
i:e=0
if l1==e{b=e
goto a
}
r= *(*int32)(unsafe.Add(a,_consts[118]))
if r==0{b=e
goto a
}
ad=m.T0[r].(func(*base.Module,int32)int32)(m,600)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{b=e
goto a
}
b=7
goto a
j:s=c
goto k
}
func Fn23329(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,T,b,e,U,c,V,W,y,z,o,g,A,X,B,Y int32
var C,D,p,E,F,Z,q,h,r,G,H,I,J,K,L,N int32
var s,t,u,aa,d,ab,i,O,P,ac,Q,ad,v,f,j,R int32
var ae,w,S,af,k,ag,l,ah,ai,aj,n int32
x=l2
T=m.G0
b=T-48
m.G0=b
e= *_i32(a,uint32(l3)+56)
U=int32(*_u8(a,uint32(l3)+9))
c=e+U
V=int32(*_u8(a,uint32(c)+5))
W=int32(*_u8(a,uint32(c)+6))
y=V<<8|W
z= *_i32(a,uint32(l3)+52)
o= *_i32(a,uint32(z)+40)
if uint32(y)<=uint32(o){goto e
}
g=0
f:A=e+g
X= *_i32(a,uint32(z))
B= *_i32(a,uint32(X)+224)
Y= *_i32(a,uint32(l3)+64)
C=o-g
if C!=0{goto g
}
h:D=l0+40
p=D
E= -1
i:F=E+1
Z= *_i32(a,uint32(p))
if Z<=l1{p=p+4
E=F
goto i
}
q=o+e
h=l1
r=F
G=q
H=Y
j:I=2
J=r<<(uint(I)%32)
K= *_i32(a,uint32(J+(l0+16)))
L=h
N=G
s=H
t=h<<(uint(I)%32)
u=h<<1
k:aa= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(aa+t))
ab= *_i32(a,uint32(l0)+12)
i=int32(*_u16(a,uint32(ab+u)))
O=d+i
if uint32(d)<uint32(A){goto c
}
if uint32(q)<=uint32(d){goto c
}
if uint32(O)<=uint32(q){goto l
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=80904
*_i32(a,uint32(b))=8713303
P=11
Fn22847(m,P,9158234,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
n=P
a:m.G0=b+48
return n
e:g=y
goto f
g:base.MemoryCopy(m,g+B,A,C)
goto h
m:l=0
*_u8(a,uint32(l3)+12)=uint8(l)
*_u16(a,uint32(l3)+24)=uint16(x)
*_u16(a,uint32(c)+1)=uint16(l)
ah=int32(*_u8(a,uint32(l3)+25))
*_u8(a,uint32(c)+3)=uint8(ah)
ai=int32(*_u8(a,uint32(l3)+24))
*_u8(a,uint32(c)+7)=uint8(l)
*_u8(a,uint32(c)+6)=uint8(j)
aj=int32(uint32(j)>>8)
*_u8(a,uint32(c)+5)=uint8(aj)
*_u8(a,uint32(c)+4)=uint8(ai)
n=l
goto a
n:h=k
r=r+1
G=f
H=w
goto j
b:f=N-i
j=f-e
R=8
ae=j<<(uint(R)%32)|int32(uint32(j&65280)>>(uint(R)%32))
*_u16(a,uint32(s))=uint16(ae)
w=s+2
if uint32(f)<uint32(w){goto o
}
if i!=0{goto p
}
q:k=L+1
if l1+x<=k{goto m
}
ag= *_i32(a,uint32(D+J))
if k<ag{L=k
N=f
s=w
t=t+4
u=u+2
goto k
}
goto n
l:v=B+(d-e)
goto b
c:if uint32(K)<=uint32(d){v=d
goto b
}
if uint32(O)<=uint32(K){v=d
goto b
}
*_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=80909
*_i32(a,uint32(b)+32)=8713303
Q=11
Fn22847(m,Q,9158234,b+32)
a=m.M
ad=m.ExcPending
if ad==0{n=Q
goto a
}
d:return 0
o: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=80915
*_i32(a,uint32(b)+16)=8713303
S=11
Fn22847(m,S,9158234,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto d
}
n=S
goto a
p:base.MemoryCopy(m,f,v,i)
goto q
}
func Fn23341(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ag,bu,j,ah,z,A,B,ai,aj,o,ak,al,am,an,C,ao int32
var ap,aq,ar,D,bv,p,E,bw,q,as,at,r,bx,au,by,e int32
var k,bz,bA,av,h,s,bB,bC,bD,d,aw,t,ax,bE,ay,az int32
var F,bF,aA,aB,G,bG,aC,H,bH,aD,aE,I,bI,aF,aG,J int32
var bJ,aH,K,bK,aI,aJ,aK,L,bL,aL,f,g,bM,bN,l,bO int32
var N,u,aM,O,aN,c,P,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var bP,aX,aY,v,aZ,a0,a1,a2,a3,a4,Q,a5,a6,R,bQ,bR int32
var bS,S,T,U,V,bT,a7,a8,W,a9,ba,bb int32
var bc,i,X,bd,w,Y,be,Z,bf,aa,n,x,bg,bh,bi,bj int64
var bk,bl,bm,bn,bo,bp,b,bq,ab,ac,br,ad,bs,y,ae,bt int64
var af int64
ag=0
bu=m.G0
j=bu-16
m.G0=j
ah=int32(*_u8(a,uint32(l0)))
if ah==ag{r=l0
goto e
}
z=l0
A=ah
B=ag
k:if 9<uint32((A-48)&255){p=z
E=0
goto f
}
ai=z
aj=A
bc=0
l:i=bc*10+base.I64_extend_i32_u(aj)&255-48
o=ai+1
ak=int32(*_u8(a,uint32(o)))
if uint32((ak-48)&255)<10{ai=o
aj=ak
bc=i
goto l
}
if 8<=uint64(i){goto m
}
if uint64(i)<2{p=o
E=0
goto f
}
aq=40
Z=i
n:bf=Z<<1
ar=aq-10
if uint64(Z)<4{aq=ar
Z=bf
goto n
}
D=ar
aa=bf
g:bv=int32(*_u16(a,uint32(base.I32_wrap_i64(aa)&7<<1)+uint32(_consts[119])))
p=o
E=D+bv-10
f: *_u16(a,uint32(l2+B<<1))=uint16(E)
bw=int32(*_u8(a,uint32(p)))
q=p+base.B2i32(bw==32)
as=int32(*_u8(a,uint32(q)))
if as==0{r=q
goto e
}
at=B+1
if uint32(at)<uint32(l1){z=q
A=as
B=at
goto k
}
r=q
e:bx=int32(*_u16(a,uint32(l3)+55))
au=bx& -69
*_u16(a,uint32(l3)+55)=uint16(au)
by=int32(*_u8(a,uint32(r)))
if by!=0{goto o
}
h:m.G0=j+16
return
m:al=40
if 256<=uint64(i){goto p
}
C=al
w=i
q:if uint64(w)<16{D=C
aa=w
goto g
}
ao=C
Y=w
r:be=int64(uint64(Y)>>1)
ap=ao+10
if 31<uint64(Y){ao=ap
Y=be
goto r
}
D=ap
aa=be
goto g
p:am=al
X=i
s:bd=int64(uint64(X)>>4)
an=am+40
if 4095<uint64(X){am=an
X=bd
goto s
}
C=an
w=bd
goto q
o:e=r
k=au
t:bz=Fn23072(m,9511082,e,24560544,91)
a=m.M
if bz!=0{goto u
}
S=k|4
v: *_u16(a,uint32(l3)+55)=uint16(S)
T=S
i:U=e
V=e-1
w:bT=int32(*_u8(a,uint32(U)))
a7=32
if bT|a7==a7{goto x
}
ba=1
U=U+ba
V=V+ba
goto w
u:bA=Fn23072(m,9511107,e,24560544,91)
a=m.M
if bA==0{goto y
}
bS=Fn23072(m,9510987,e,24560544,91)
a=m.M
if bS!=0{T=k
goto i
}
S=k|64
goto v
y:av=0
*_i32(a,uint32(j)+12)=av
h=e+3
n=0
s=int32(*_u8(a,uint32(h)))
if s==45{goto z
}
switch s-43{case 0:goto A
default:N=h
u=s
bg=n
case 5:goto B
}
C:if uint32((u-58)&255)<246{goto c
}
if u&255==48{goto D
}
c=N
P=u
E:if 10<=uint32((P-48)&255){b=n
goto a
}
bh=base.I64_extend_i32_u(P)&15
aO=int32(*_u8(a,uint32(c)+1))
if 9<uint32((aO-48)&255){b=bh
goto a
}
bi=bh*10+base.I64_extend_i32_u(aO)&15
aP=int32(*_u8(a,uint32(c)+2))
if 9<uint32((aP-48)&255){b=bi
goto a
}
bj=bi*10+base.I64_extend_i32_u(aP)&15
aQ=int32(*_u8(a,uint32(c)+3))
if 9<uint32((aQ-48)&255){b=bj
goto a
}
bk=bj*10+base.I64_extend_i32_u(aQ)&15
aR=int32(*_u8(a,uint32(c)+4))
if 9<uint32((aR-48)&255){b=bk
goto a
}
bl=bk*10+base.I64_extend_i32_u(aR)&15
aS=int32(*_u8(a,uint32(c)+5))
if 9<uint32((aS-48)&255){b=bl
goto a
}
bm=bl*10+base.I64_extend_i32_u(aS)&15
aT=int32(*_u8(a,uint32(c)+6))
if 9<uint32((aT-48)&255){b=bm
goto a
}
bn=bm*10+base.I64_extend_i32_u(aT)&15
aU=int32(*_u8(a,uint32(c)+7))
if 9<uint32((aU-48)&255){b=bn
goto a
}
bo=bn*10+base.I64_extend_i32_u(aU)&15
aV=int32(*_u8(a,uint32(c)+8))
if 9<uint32((aV-48)&255){b=bo
goto a
}
bp=bo*10+base.I64_extend_i32_u(aV)&15
aW=int32(*_u8(a,uint32(c)+9))
if 9<uint32((aW-48)&255){b=bp
goto a
}
bP=int32(*_u8(a,uint32(c)+10))
if uint32((bP-48)&255)<10{goto c
}
b=bp*10+base.I64_extend_i32_u(aW)&15
a:if 2147483647<b+bg{goto c
}
if s==45{goto F
}
bq=b
G:aX=base.I32_wrap_i64(bq)
H: *_i32(a,uint32(j+12))=aX
c:aY=2
v= *_i32(a,uint32(j)+12)
if v<=aY{goto I
}
aZ=v
J:ab=base.I64_extend_i32_u(aZ)
if v<=7{goto K
}
a2=40
if 256<=uint32(v){goto L
}
Q=a2
y=ab
M:if uint64(y)<16{R=Q
af=y
goto j
}
a5=Q
ae=y
N:bt=int64(uint64(ae)>>1)
a6=a5+10
if 31<uint64(ae){a5=a6
ae=bt
goto N
}
R=a6
af=bt
j:bQ=int32(*_u16(a,uint32(base.I32_wrap_i64(af)&7<<1)+uint32(_consts[119])))
bR=R+bQ-10
*_u16(a,uint32(l3)+48)=uint16(bR)
T=k
goto i
d:bO=int32(*_u8(a,uint32(l)))
N=l
u=bO
bg=x
goto C
z:l=e+4
x= -1
goto d
A:l=e+4
x=n
goto d
B:bB=int32(*_u8(a,uint32(h)+1))
if bB|32!=120{l=h
x=n
goto d
}
bC=int32(*_u8(a,uint32(h)+2))
bD=int32(*_u8(a,uint32(bC)+uint32(_consts[120])))
if bD&8==0{l=h
x=n
goto d
}
d=h
O:aw=d+1
t=int32(*_u8(a,uint32(d+2)))
if t==48{d=aw
goto O
}
ax=0
bE=int32(*_u8(a,uint32(t)+uint32(_consts[120])))
if bE&8==ax{f=ax
g=av
goto b
}
ay=1
az=(int32(uint32(base.I32_extend8_s(t<<(uint(ay)%32)))>>7)&9+t)&15
F=int32(*_u8(a,uint32(d+3)))
bF=int32(*_u8(a,uint32(F)+uint32(_consts[120])))
if bF&8==0{f=az
g=ay
goto b
}
aA=4
aB=(int32(uint32(base.I32_extend8_s(F<<1))>>7)&9+F)&15|az<<(uint(aA)%32)
G=int32(*_u8(a,uint32(d+aA)))
bG=int32(*_u8(a,uint32(G)+uint32(_consts[120])))
if bG&8==0{goto P
}
aC=(int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15|aB<<4
H=int32(*_u8(a,uint32(d+5)))
bH=int32(*_u8(a,uint32(H)+uint32(_consts[120])))
if bH&8==0{f=aC
g=3
goto b
}
aD=4
aE=(int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15|aC<<(uint(aD)%32)
I=int32(*_u8(a,uint32(d+6)))
bI=int32(*_u8(a,uint32(I)+uint32(_consts[120])))
if bI&8==0{f=aE
g=aD
goto b
}
aF=7
aG=(int32(uint32(base.I32_extend8_s(I<<1))>>(uint(aF)%32))&9+I)&15|aE<<4
J=int32(*_u8(a,uint32(d+aF)))
bJ=int32(*_u8(a,uint32(J)+uint32(_consts[120])))
if bJ&8==0{goto Q
}
aH=(int32(uint32(base.I32_extend8_s(J<<1))>>7)&9+J)&15|aG<<4
bb=8
K=int32(*_u8(a,uint32(d+bb)))
bK=int32(*_u8(a,uint32(K)+uint32(_consts[120])))
if bK&bb==0{f=aH
g=6
goto b
}
aI=7
aJ=9
aK=(int32(uint32(base.I32_extend8_s(K<<1))>>(uint(aI)%32))&aJ+K)&15|aH<<4
L=int32(*_u8(a,uint32(d+aJ)))
bL=int32(*_u8(a,uint32(L)+uint32(_consts[120])))
if bL&8==0{f=aK
g=aI
goto b
}
aL=aK<<4
if aL<0{goto c
}
f=aL|(int32(uint32(base.I32_extend8_s(L<<1))>>7)&9+L)&15
g=8
b:bM=int32(*_u8(a,uint32(aw+g+1)))
bN=int32(*_u8(a,uint32(bM)+uint32(_consts[120])))
if bN&8==0{aX=f
goto H
}
goto c
P:f=aB
g=2
goto b
Q:f=aG
g=5
goto b
D:aM=N
R:O=aM+1
aN=int32(*_u8(a,uint32(O)))
if aN==48{aM=O
goto R
}
c=O
P=aN
goto E
F:bq=0-b
goto G
I:aZ=aY
goto J
K:a0=40
ac=ab
S:br=ac<<1
a1=a0-10
if uint64(ac)<4{a0=a1
ac=br
goto S
}
R=a1
af=br
goto j
L:a3=a2
ad=ab
T:bs=int64(uint64(ad)>>4)
a4=a3+40
if 4095<uint64(ad){a3=a4
ad=bs
goto T
}
Q=a4
y=bs
goto M
x:a8=V
U:W=a8+1
a9=int32(*_u8(a,uint32(W)))
if a9==32{a8=W
goto U
}
if a9!=0{e=W
k=T
goto t
}
goto h
goto h
}
func Fn23526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,v,d,b,L,w,j,N,k,l,O,x,y,P,z,Q int32
var n,A,B,o,R,p,S,q,r,C,T,U,V,D,E,W int32
var X,s,F,e,Y,Z,aa,c,ab,ac,ad,t,ae,af,ag,ah int32
var u,g,ai,G,H,I,J,aj,ak,al,am,an,K,ao,ap,aq int32
var ar,as,h int32
var f int64
i=0
v=int32(*_u8(a,uint32(l1)))
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(b)+16)
if L!=0{goto i
}
j:switch v-168{case 0,1,11:goto c
default:case 4:goto k
}
b:h=0
d:return h
i:if v!=168{goto b
}
w= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(w))
if j<=0{y=i
goto e
}
N= *_i32(a,uint32(l1)+28)
k=w+24
l=i
l:O= *_i32(a,uint32(k))
if N==O{y=l
goto e
}
x=l+1
if j!=x{k=k+48
l=x
goto l
}
goto b
e:if y==j{h=i
goto d
}
goto j
c:B=2
o= *_i32(a,uint32(d))
R=int32(*_u8(a,uint32(o)+87))
if R!=0{h=B
goto d
}
p= *_i32(a,uint32(b)+8)
if p==0{s=o
goto f
}
S= *_i32(a,uint32(p))
if S<=0{s=o
goto f
}
q=8
r=0
C=p
m:T= *_i32(a,uint32(q+C))
U=Fn23652(m,0,T,l1,-1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto n
}
D=r+1
E= *_i32(a,uint32(b)+8)
W= *_i32(a,uint32(E))
if D<W{q=q+16
r=D
C=E
goto m
}
X= *_i32(a,uint32(d))
s=X
f:F=0
e=Fn23499(m,s,l1,F,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if e==0{goto g
}
Z=int32(*_u8(a,uint32(e)))
if Z!=169{goto g
}
aa=172
*_u8(a,uint32(e))=uint8(aa)
g:c= *_i32(a,uint32(b)+8)
if c==0{goto o
}
t= *_i32(a,uint32(c))
ae= *_i32(a,uint32(c)+4)
if ae<=t{goto p
}
*_i32(a,uint32(c))=t+1
u=c+t<<4
*_i32(a,uint32(u+20))=0
*_i64(a,uint32(u+12))=0
*_i32(a,uint32(u+8))=e
g=c
h: *_i32(a,uint32(b)+8)=g
G=g
H= -1
I=1
q:if G!=0{goto r
}
s:ar= *_i32(a,uint32(d))
as=int32(*_u8(a,uint32(ar)+87))
if as!=0{h=B
goto d
}
goto b
k:P=int32(*_u8(a,uint32(l1)+7))
if P&1==0{goto b
}
z= *_i32(a,uint32(b))
if z==0{goto c
}
Q= *_i32(a,uint32(l1)+44)
n=z
t:if n==Q{return 1
}
A= *_i32(a,uint32(n)+36)
if A!=0{n=A
goto t
}
goto c
n:ai= *_i32(a,uint32(b)+8)
G=ai
H=r
I=0
goto q
a:return 0
o:ab= *_i32(a,uint32(d))
ac=Fn23443(m,ab,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=ac
goto h
p:af= *_i32(a,uint32(d))
ag=Fn23509(m,af,c,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g=ag
goto h
r:J= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=J|134217728
aj= *_i32(a,uint32(d))
Fn22853(m,aj,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=0
*_i64(a,uint32(l1))=f
*_i32(a,uint32(l1)+48)=0
*_i64(a,uint32(l1)+40)=f
*_i64(a,uint32(l1)+32)=f
*_i64(a,uint32(l1)+24)=f
*_i64(a,uint32(l1)+16)=f
*_i64(a,uint32(l1)+8)=f
al=168
*_u8(a,uint32(l1))=uint8(al)
if I!=0{goto u
}
K=H
v: *_u16(a,uint32(l1)+32)=uint16(K)
*_i32(a,uint32(l1)+4)=J&512
ao= *_i32(a,uint32(b))
ap= *_i32(a,uint32(ao)+48)
aq= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+44)=aq
*_i32(a,uint32(l1)+28)=ap
goto s
u:am= *_i32(a,uint32(b)+8)
an= *_i32(a,uint32(am))
K=an-1
goto v
}
func Fn23597(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var j,b,s,g,c,h,k,l,L,i,t,N,O,P,Q,d int32
var u,v,R,w,x,y,n,z,A,B,o,S,T,U,V,e int32
var C,W,D,E,F,X,Y,G,p,Z,aa,ab,ac,f,ad,ae int32
var af,ag,ah,H,ai,I,aj,J,q,r,K,ak int32
_,_,_=O,T,aa
j=0
b= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l1)+8)
if s==j{goto f
}
if l8!=0{goto g
}
g=0
h:c=s
h=l5
k=j
i:l= *_i32(a,uint32(h))
if l==0{goto a
}
L= *_i32(a,uint32(c)+36)
if L==0{goto b
}
i= *_i32(a,uint32(b)+108)
t=i+2
N= *_i32(a,uint32(b)+112)
if N<=i{goto j
}
*_i32(a,uint32(b)+108)=i+1
Q= *_i32(a,uint32(b)+104)
d=Q+i*20
u=0
*_i32(a,uint32(d)+16)=u
*_i32(a,uint32(d)+12)=u
*_i32(a,uint32(d)+8)=t
*_i32(a,uint32(d)+4)=l
*_i32(a,uint32(d))=51
b:v=int32(*_u16(a,uint32(c)+55))
if v&3==2{goto k
}
x=g
l:y=l3+k
n= *_i32(a,uint32(h))
z=n+1
if v&8!=0{goto m
}
A=52
n:B=int32(*_u16(a,uint32(c+A)))
o= *_i32(a,uint32(b)+108)
S= *_i32(a,uint32(b)+112)
if S<=o{goto o
}
*_i32(a,uint32(b)+108)=o+1
V= *_i32(a,uint32(b)+104)
e=V+o*20
*_i32(a,uint32(e)+16)=B
*_i32(a,uint32(e)+12)=z
*_i32(a,uint32(e)+8)=n
*_i32(a,uint32(e)+4)=y
*_i32(a,uint32(e))=64908
p:C= *_i32(a,uint32(b)+108)
if C<=0{goto a
}
W= *_i32(a,uint32(b)+104)
*_u16(a,uint32(W+C*20-18))=uint16(x)
a:D=k+1
E= *_i32(a,uint32(c)+20)
if E!=0{c=E
h=h+4
k=D
goto i
}
F=D
q:X=int32(*_u8(a,uint32(l1)+28))
if X&128!=0{goto c
}
Y=int32(*_u8(a,uint32(l0)+18))
G= *_i32(a,uint32(l5+F<<2))
p= *_i32(a,uint32(b)+108)
Z= *_i32(a,uint32(b)+112)
if Z<=p{goto r
}
*_i32(a,uint32(b)+108)=p+1
ac= *_i32(a,uint32(b)+104)
f=ac+p*20
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=l4
*_i32(a,uint32(f)+8)=G
*_i32(a,uint32(f)+4)=l2
*_i32(a,uint32(f))=130
s:ad=int32(*_u8(a,uint32(l0)+18))
if ad!=0{goto d
}
ae= *_i32(a,uint32(b))
af=int32(*_u8(a,uint32(ae)+87))
if af!=0{goto d
}
ag= *_i32(a,uint32(b)+104)
ah= *_i32(a,uint32(b)+108)
H=ag+ah*20
*_i32(a,uint32(H-4))=l1
ai=251
*_u8(a,uint32(H-19))=uint8(ai)
d:I= *_i32(a,uint32(b)+108)
if I<=0{goto c
}
aj= *_i32(a,uint32(b)+104)
if l6!=0{goto t
}
J=33
u:if Y!=0{goto v
}
q=J
w:if l7!=0{goto x
}
r=q
y:if l8!=0{goto z
}
K=r
A:ak=K&255
*_u16(a,uint32(aj+I*20-18))=uint16(ak)
c:return
f:F=j
goto q
g:g=16
goto h
j:O=Fn23055(m,b,51,l,t,0)
a=m.M
P=m.ExcPending
if P==0{goto b
}
e:return
k:R=int32(*_u8(a,uint32(l1)+28))
if R&128!=0{goto B
}
w=g
C:x=w
goto l
B:w=g|l6&2|1
goto C
m:A=50
goto n
o:T=Fn23044(m,b,140,y,n,z,B)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
goto p
r:aa=Fn23055(m,b,130,l2,G,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
goto s
t:J=l6|1
goto u
v:q=0
goto w
x:r=q|8
goto y
z:K=r|16
goto A
}
func Fn23646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,b,w,K,l,L,e,n,N,x,y,O,o,p,z,P int32
var Q,R,S,T,q,U,g,V,A,W,X,Y,h,r,Z,B int32
var aa,i,d,ab,ac,C,f,s,ad,D,E,ae,t,u,F,af int32
var ag,j,ah,G,ai,aj,ak,k,c,al,am,an,H,I,J int32
v=l1+12
b= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l1)+12)
K=int32(*_u8(a,uint32(w)+6))
if K&64==0{goto b
}
l= *_i32(a,uint32(l1)+16)
L=int32(*_u8(a,uint32(l)+6))
if L&64!=0{goto b
}
e=l
h:n=int32(*_u8(a,uint32(e)))
if 2<=uint32(n-173){goto i
}
R= *_i32(a,uint32(e)+12)
e=R
goto h
f: *_i32(a,uint32(l2))=H
*_i32(a,uint32(l3))=I
return J
g:d=0
ab= *_i32(a,uint32(l1)+16)
ac=int32(*_u8(a,uint32(ab)+6))
if ac&64==d{c=d
goto a
}
C=v
j:f= *_i32(a,uint32(C))
s=int32(*_u8(a,uint32(f)))
if 2<=uint32(s-173){goto k
}
C=f+12
goto j
d:q=Fn23644(m,l0,l,l5)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
g= *_i32(a,uint32(b)+108)
V= *_i32(a,uint32(b)+112)
if V<=g{goto l
}
*_i32(a,uint32(b)+108)=g+1
Y= *_i32(a,uint32(b)+104)
h=Y+g*20
*_i32(a,uint32(h)+16)=0
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+4)=q
*_i32(a,uint32(h))=51
r=g
m:Z= *_i32(a,uint32(v))
B=Fn23644(m,l0,Z,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if r!=0{H=B
I=q
J=r
goto f
}
i=B
goto g
b:S=Fn23644(m,l0,w,l4)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
i=S
goto g
i:if n==176{goto n
}
x=n
o:y=x&255
switch y-154{case 0,1,2:goto b
case 3,4,5,6,7,8,9,10,11,12,13:goto d
case 14:goto p
default:}
if y!=118{goto d
}
goto b
p:O=int32(*_u8(a,uint32(e)+6))
if O&32!=0{goto d
}
o= *_i32(a,uint32(e)+44)
if o==0{goto d
}
p=int32(*_i16(a,uint32(e)+32))
if p<0{goto b
}
z= *_i32(a,uint32(o)+4)
if z==0{goto b
}
P=int32(*_i16(a,uint32(o)+34))
if P<=p{goto b
}
Q=int32(*_u8(a,uint32(z+p*12)+4))
if Q&15!=0{goto b
}
goto d
n:N=int32(*_u8(a,uint32(e)+2))
x=N
goto o
c:return 0
l:A=0
W=Fn23055(m,b,51,q,A,A)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
r=W
goto m
a:al= *_i32(a,uint32(l1)+16)
am=Fn23644(m,l0,al,l5)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
H=i
I=am
J=c
goto f
q:c=j
goto a
k:if s==176{goto r
}
D=s
s:E=D&255
switch E-154{case 0,1,2:c=d
goto a
case 3,4,5,6,7,8,9,10,11,12,13:goto e
case 14:goto t
default:}
if E==118{c=d
goto a
}
e:j= *_i32(a,uint32(b)+108)
ah= *_i32(a,uint32(b)+112)
if ah<=j{goto u
}
*_i32(a,uint32(b)+108)=j+1
ak= *_i32(a,uint32(b)+104)
k=ak+j*20
*_i32(a,uint32(k)+16)=0
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+4)=i
*_i32(a,uint32(k))=51
goto q
t:ae=int32(*_u8(a,uint32(f)+6))
if ae&32!=0{goto e
}
t= *_i32(a,uint32(f)+44)
if t==0{goto e
}
u=int32(*_i16(a,uint32(f)+32))
if u<0{c=d
goto a
}
F= *_i32(a,uint32(t)+4)
if F==0{c=d
goto a
}
af=int32(*_i16(a,uint32(t)+34))
if af<=u{c=d
goto a
}
ag=int32(*_u8(a,uint32(F+u*12)+4))
if ag&15!=0{c=d
goto a
}
goto e
r:ad=int32(*_u8(a,uint32(f)+2))
D=ad
goto s
u:G=0
ai=Fn23055(m,b,51,i,G,G)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
c=ai
goto a
}
func Fn24008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,s,t,L,u,v,N,b,w,O,x,y,z,P,Q,R int32
var A,S,T,U,V,j,W,k,X,Y,B,Z,aa,ab,c,ac int32
var C,D,p,l,ad,E,n,F,o,G,ae,af,ag,ah,ai,g int32
var q,aj,ak,H,I,al,am,an,h,ao,r,J,ap,K,aq,ar int32
var as,at,au,av,d,e,f int32
i=l2+1
s=24564760
if l1==0{b=s
goto f
}
t= *_i32(a,uint32(l1)+120)
if t==0{goto g
}
L=int32(*_u16(a,uint32(l1)+144))
if uint32(L)<=uint32(i){goto g
}
b=t+i*40
f:w=int32(*_u16(a,uint32(b)+16))
if w&8192!=0{goto m
}
n:if l1!=0{goto o
}
p:S= *_i32(a,uint32(l0)+64)
if S==0{goto e
}
T= *_i32(a,uint32(l0)+36)
if T!=2{goto e
}
U=Fn23991(m,l0,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto e
}
j=Fn22979(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
k=int32(*_u16(a,uint32(b)+16))
if k&2==0{goto h
}
X=int32(*_u8(a,uint32(b)+18))
if X!=1{goto h
}
Y= *_i32(a,uint32(b)+12)
c=Y
c:ac=int32(*_u8(a,uint32(j)+16))
if ac==0{n=16
goto i
}
C=17
D=20
p=0
if c==C{d=p
e=D
f=p
goto b
}
l=C
q:ad=int32(*_u8(a,uint32(j+l)))
if ad==0{n=l
goto i
}
E=l+1
if c!=E{l=E
goto q
}
d=p
e=D
f=0
b: *_i32(a,uint32(l0)+104)=f
*_i32(a,uint32(l0)+100)=d
return e
g:u= *_i32(a,uint32(l1))
v=25
*_i32(a,uint32(u)+64)=v
Fn22921(m,u,v)
a=m.M
N=m.ExcPending
if N==0{b=s
goto f
}
a:return 0
m:O=w&40959|16384
*_u16(a,uint32(b)+16)=uint16(O)
goto n
o:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l1)+36)
if y==0{goto r
}
s:Q=Fn22912(m,x,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
A=Q
t: *_i32(a,uint32(l1)+36)=A
goto p
r:z=0
P=int32(*_u8(a,uint32(x)+87))
if P==z{A=z
goto t
}
goto s
e:o=int32(*_u16(a,uint32(b)+16))
G=514
if o&G!=G{goto j
}
ae=int32(*_u8(a,uint32(b)+18))
if ae!=1{goto j
}
af= *_i32(a,uint32(b)+8)
g=o
q=af
k: *_i32(a,uint32(l3))=q
if g&2==0{goto l
}
aj=int32(*_u8(a,uint32(b)+18))
if aj!=1{goto l
}
ak= *_i32(a,uint32(b)+12)
h=ak
d: *_i32(a,uint32(l4))=h
ao= *_i32(a,uint32(l0)+64)
if ao==0{goto u
}
J=0
ap= *_i32(a,uint32(l0)+36)
if ap!=0{goto v
}
aq= *_i32(a,uint32(l0)+16)
ar=Fn22923(m,l1,aq+i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+16)
au=Fn23017(m,l1,at+i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=ar
e=J
f=au
goto b
h:if k&16!=0{goto w
}
if k&1!=0{c=0
goto c
}
aa=Fn22983(m,b,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=aa
goto c
w:B= *_i32(a,uint32(b)+12)
if k&1024==0{c=B
goto c
}
Z= *_i32(a,uint32(b))
c=Z+B
goto c
i:F=16
*_i32(a,uint32(l4))=c+(n^ -1)
*_i32(a,uint32(l3))=j+n+1
d=j+F
e=0
f=n-F
goto b
j:if o&1!=0{g=o
q=0
goto k
}
ag=Fn22866(m,b,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u16(a,uint32(b)+16))
g=ai
q=ag
goto k
l:H=g&65535
if g&16!=0{goto x
}
if H&1!=0{h=0
goto d
}
am=Fn22983(m,b,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
h=am
goto d
x:I= *_i32(a,uint32(b)+12)
if H&1024==0{h=I
goto d
}
al= *_i32(a,uint32(b))
h=al+I
goto d
u:r=0
d=r
e=r
f=r
goto b
v:K=0
d=K
e=J
f=K
goto b
}
func Fn24040(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,w,x,c,y int64
var z,A,B,g,C,i,e,j,D,E,p,h,F,G,H,I int32
var J,q,d,r,K,s,L,N,k,O,P,Q,R,S,T,U int32
var V,W,X,Y,b,Z,aa,l,ab,t,ac,u,ad,ae,af,ag int32
var ah,f,v,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var n float64
_,_,_,_,_,_=I,S,U,aj,ap,ar
o=0
z=m.G0
A=m.G4
if z-A<65536{goto f
}
B=m.G0
g=B-16
m.G0=g
C= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(C)+8)
e= *_i32(a,uint32(l2))
j=int32(*_u16(a,uint32(e)+16))
if j&36!=0{goto g
}
if j&8!=0{goto h
}
if j&18==0{c=o
goto b
}
D= *_i32(a,uint32(e)+8)
if D==0{c=o
goto b
}
E=m.G0
p=16
h=E-p
m.G0=h
*_i64(a,uint32(h)+8)=0
F= *_i32(a,uint32(e)+8)
G= *_i32(a,uint32(e)+12)
H=int32(*_u8(a,uint32(e)+18))
I=Fn23037(m,F,h+8,G,H)
a=m.M
x= *_i64(a,uint32(h)+8)
m.G0=h+p
c=x
b:J= *_i32(a,uint32(i))
q= *_i32(a,uint32(J)+52)
if q==0{goto c
}
d=q
i:y= *_i64(a,uint32(d)+16)
if c!=y{goto j
}
K= *_i32(a,uint32(d)+24)
switch K{case 0,3:goto c
default:}
*_i32(a,uint32(d)+96)=i
s= *_i32(a,uint32(d))
L= *_i32(a,uint32(i)+12)
m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32))(m,24585268,d,l0,l1-1,l2+4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(d)+96)=0
k= *_i32(a,uint32(s)+8)
if k!=0{goto k
}
l: *_i32(a,uint32(s)+8)=0
m:m.G0=g+16
return
f:base.Wasm_trap_unreachable()
for{}
g:w= *_i64(a,uint32(e))
c=w
goto b
h:n= *_f64(a,uint32(e))
if base.F64_lt(n,float64(-9.223372036854775e+18))!=0{goto n
}
if base.F64_gt(n,float64(9.223372036854775e+18))!=0{goto o
}
c=base.I64_trunc_sat_f64_s(n)
goto b
n:c=int64(-9223372036854775807-1)
goto b
o:c=9223372036854775807
goto b
c: *_i64(a,uint32(g))=c
Y=m.G0
b=Y-112
m.G0=b
*_i32(a,uint32(b)+4)=g
Z=Fn22857(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{f=0
goto e
}
l=0
*_u16(a,uint32(b)+28)=uint16(l)
*_i32(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=4294967296000000070
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+12)=b+32
Fn22862(m,b+8,9012819,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t= *_i32(a,uint32(b)+12)
if t==0{goto d
}
ac= *_i32(a,uint32(b)+24)
u=0
*_u8(a,uint32(t+ac))=uint8(u)
ad= *_i32(a,uint32(b)+20)
if ad==u{goto d
}
ae=int32(*_u8(a,uint32(b)+29))
if ae&4!=0{goto d
}
af=Fn22875(m,b+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=af
e:v=1
*_i32(a,uint32(l0)+20)=v
ai= *_i32(a,uint32(l0))
aj=Fn22917(m,ai,f,-1,v,-1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if f!=0{goto p
}
q:m.G0=b+112
goto m
j:r= *_i32(a,uint32(d)+4)
if r!=0{d=r
goto i
}
goto c
a:return
k:O= *(*int32)(unsafe.Add(a,_consts[106]))
if O!=0{goto r
}
s:W= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[W].(func(*base.Module,int32))(m,k)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto l
r:P= *(*int32)(unsafe.Add(a,_consts[113]))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=28166848
T= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=T-Q
U=28166884
V= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=V-1
goto s
d:ah= *_i32(a,uint32(b)+12)
f=ah
goto e
p:al= *(*int32)(unsafe.Add(a,_consts[106]))
if al!=0{goto t
}
u:at= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[at].(func(*base.Module,int32))(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto q
t:am= *(*int32)(unsafe.Add(a,_consts[113]))
an=m.T0[am].(func(*base.Module,int32)int32)(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=28166848
aq= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=aq-an
ar=28166884
as= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=as-1
goto u
}
func Fn24604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,f,l,n,o,p,q,g,r,h,s,t,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,i,e,d,S,j,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,c int32
k=m.G0
b=k-288
m.G0=b
f=int32(*_u8(a,uint32(l0)+8))
switch f{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
default:}
ab= *_i32(a,uint32(l0))
ac=int32(*_u8(a,uint32(l0)+9))
*_i32(a,uint32(b)+8)=ac
*_i32(a,uint32(b)+4)=ab
*_i32(a,uint32(b))=f
ad=Fn24725(m,l1,255,9160718,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=ad
b:m.G0=b+288
return c
l:Y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+144)=Y
Z=Fn24725(m,l1,255,9160780,b+144)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
k:i=127
e= *_i32(a,uint32(l0)+24)
if uint32(i)<=uint32(e){goto m
}
d=e
n:if e==0{goto c
}
if d==0{goto c
}
S= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,b+160,S,d)
c:j=b+160
T=0
*_u8(a,uint32(j+d))=uint8(T)
U= *_i32(a,uint32(l0)+12)
V= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+128)=V
*_i32(a,uint32(b)+136)=U
*_i32(a,uint32(b)+132)=j
W=Fn24725(m,l1,255,9160873,b+128)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=W
goto b
j:O=int32(*_u8(a,uint32(l0)+9))
P= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+112)=P
*_i32(a,uint32(b)+116)=O&1
Q=Fn24725(m,l1,255,9160926,b+112)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=Q
goto b
i:J=int32(*_u8(a,uint32(l0)+9))
K= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+96)=K
*_i32(a,uint32(b)+100)=int32(uint32(J)>>2)&1
L=Fn24725(m,l1,255,9160954,b+96)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=L
goto b
h:D=int32(*_u8(a,uint32(l0)+9))
if D&1!=0{goto o
}
G= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+80)=G
H=Fn24725(m,l1,255,9160849,b+80)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=H
goto b
g:y= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(l0)+9))
A= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+72)=A
*_i32(a,uint32(b)+68)=z
*_i32(a,uint32(b)+64)=y
B=Fn24725(m,l1,255,9157693,b- -64)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto b
f:u= *_i32(a,uint32(l0))
v=int32(*_u8(a,uint32(l0)+9))
*_i32(a,uint32(b)+52)=v
*_i32(a,uint32(b)+48)=u
w=Fn24725(m,l1,255,9160746,b+48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=w
goto b
e:g=int32(*_u8(a,uint32(l0)+9))
r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=r
h=1
*_i32(a,uint32(b)+40)=g&h
*_i32(a,uint32(b)+36)=int32(uint32(g)>>2)&h
s=Fn24725(m,l1,255,9160678,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=s
goto b
d:l=int32(*_u8(a,uint32(l0)+9))
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+16)=n
*_i32(a,uint32(b)+20)=l&1
p=Fn24725(m,l1,255,9160810,b+16)
a=m.M
q=m.ExcPending
if q==0{c=p
goto b
}
a:return 0
o:E=Fn24725(m,l1,255,9163663,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
goto b
m:d=i
goto n
}
func Fn25202(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,c,u,r,k,l,v,w,P,Q,s,x,g,y,z,A int32
var B,f,b,d,t,R,S,T,U,V,W,C,X,Y,Z,aa int32
var n,o,ab,ac,ad,D,ae,E,F,af,ag,ah,ai,aj,ak,G int32
var al,H,h,i,j,e,I,J,K,p,q,L,N int32
O=m.G0
c=O-16
m.G0=c
if l3!=0{goto h
}
u=Fn38006(m,l1,9440391)
a=m.M
if u!=0{goto i
}
r=l1
j:k=r
l=r-l1
k:v=int32(*_u8(a,uint32(k)))
switch v-47{case 0,16:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto l
default:}
if v==0{goto e
}
l:w=1
k=k+w
l=l+w
goto k
f:y=0
z=base.B2i32(g==y)
if s==y{p=g
q=z
goto d
}
if g!=0{p=g
q=z
goto d
}
A=c+13
B=c+9
f=s
b=x
d=l4
m:t=int32(*_u8(a,uint32(b)))
if t==32{goto n
}
if uint32((t-127)&255)<=160{goto o
}
if uint32(f)<3{goto b
}
if t!=37{goto b
}
n=int32(*_u8(a,uint32(b)+1))
if uint32((n-48)&255)<10{goto g
}
switch n-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto g
default:}
b:aj=Fn25394(m,l0,b,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if d==3{goto p
}
G=d
q:al=int32(*_u8(a,uint32(b)))
if al==63{goto r
}
H=d
s:h=f
i=b
j=H
e=aj
c:I=0
J=base.B2i32(e==I)
K=h-1
if K==I{p=e
q=J
goto d
}
if e==0{f=K
b=i+1
d=j
goto m
}
p=e
q=J
d:m.G0=c+16
if p==100{goto t
}
L=7
u:if q!=0{goto v
}
N=L
w:return N
h:s=l2
x=l1
g=0
goto f
i:r=u+2
goto j
x:P=Fn25394(m,l0,l1,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
s=l2-l
x=k
g=P
goto f
e:goto x
a:return 0
n:if d!=4{goto y
}
T=Fn25394(m,l0,9510954,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=f
i=b
j=4
e=T
goto c
y:R=Fn25394(m,l0,9430629,3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=f
i=b
j=d
e=R
goto c
o:V=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
*_u8(a,uint32(c)+14)=uint8(V)
W=int32(*(*uint16)(unsafe.Add(a,_consts[123])))
*_u16(a,uint32(c)+12)=uint16(W)
C=int32(*_u8(a,uint32(b)))
X=int32(*_u8(a,uint32(C&15)+uint32(_consts[124])))
*_u8(a,uint32(A)+1)=uint8(X)
Y=int32(*_u8(a,uint32(int32(uint32(C)>>4))+uint32(_consts[124])))
*_u8(a,uint32(A))=uint8(Y)
Z=Fn25394(m,l0,c+12,3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h=f
i=b
j=d
e=Z
goto c
g:o=int32(*_u8(a,uint32(b)+2))
if uint32((o-48)&255)<10{goto z
}
switch o&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto b
}
z:if base.B2i32(uint32(o&255)<97)&base.B2i32(uint32(n)<=96)!=0{goto b
}
ab=int32(*(*uint8)(unsafe.Add(a,_consts[122])))
*_u8(a,uint32(c)+10)=uint8(ab)
ac=int32(*(*uint16)(unsafe.Add(a,_consts[123])))
*_u16(a,uint32(c)+8)=uint16(ac)
ad=int32(*_u8(a,uint32(o&255)+uint32(_consts[125])))
D=15
ae=int32(*_u8(a,uint32(n)+uint32(_consts[125])))
E=4
F=ad&D|ae<<(uint(E)%32)&240
af=int32(*_u8(a,uint32(F&D)+uint32(_consts[124])))
*_u8(a,uint32(B)+1)=uint8(af)
ag=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(E)%32)))+uint32(_consts[124])))
*_u8(a,uint32(B))=uint8(ag)
ah=Fn25394(m,l0,c+8,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h=f-2
i=b+2
j=d
e=ah
goto c
p:G=4
goto q
r:H=G
goto s
t:L=31
goto u
v:N=0
goto w
}
func Fn25618(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var t,aq,ar,as,b,R,S,h,u,at,T,v,U,w,x,V int32
var W,y,au,z,c,av,aw,ax,X,i,A,ay,Y,B,Z,C int32
var D,aa,ab,E,az,F,d,aA,aB,aC,aD,j,aE,ac,k,G int32
var aF,ad,H,ae,I,J,af,ag,K,aG,L,e,aH,aI,ah,r int32
var aJ,ai,aK,aL,aM,aN,aO,N,aP,aQ,aj,O,P,ak,aR,aS int32
var aT,aU,g,aV,aW,aX,s,aY,aZ,a0,l,n,a1,al,a2,am int32
var a3,o,a4,p,a5,an,a6,ao,a7,a8,a9,ba,bb,bc,Q,bd int32
var q,be,ap,bf,bg,f int32
var bh int64
_,_,_,_,_,_=aw,aB,aH,aS,aW,aZ
t=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto i
}
as=m.G0
b=as-32
m.G0=b
R=0
*_i32(a,uint32(b)+16)=R
S=b+16
h= -1
if l1==R{c=h
goto b
}
u= *_i32(a,uint32(l1)+8)
at= *_i32(a,uint32(l1))
T=u+at
v= *_i32(a,uint32(l1)+4)
U=T-v
if uint32(U)<4{c=h
goto b
}
if uint32(u)<uint32(U){c=h
goto b
}
w= *_i32(a,uint32(v))
x=v+4
*_i32(a,uint32(l1)+4)=x
V=T-x
if uint32(u)<uint32(V){c=h
goto b
}
W=8
y=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(w,W)
if uint32(V)<uint32(y){c=h
goto b
}
*_i32(a,uint32(b+28))=x
au= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=au+y
z=0
if S==z{c=z
goto b
}
*_i32(a,uint32(S))=y
c=z
b:if c==0{goto j
}
k:aw=Fn25714(m,l0,-14,8824285)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f= -1
c:m.G0=b+32
return f
i:base.Wasm_trap_unreachable()
for{}
l:X=b+16
i= -1
if l1==0{d=i
goto d
}
A= *_i32(a,uint32(l1)+8)
ay= *_i32(a,uint32(l1))
Y=A+ay
B= *_i32(a,uint32(l1)+4)
Z=Y-B
if uint32(Z)<4{d=i
goto d
}
if uint32(A)<uint32(Z){d=i
goto d
}
C= *_i32(a,uint32(B))
D=B+4
*_i32(a,uint32(l1)+4)=D
aa=Y-D
if uint32(A)<uint32(aa){d=i
goto d
}
ab=8
E=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(C,ab)
if uint32(aa)<uint32(E){d=i
goto d
}
*_i32(a,uint32(b+24))=D
az= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=az+E
F=0
if X==F{d=F
goto d
}
*_i32(a,uint32(X))=E
d=F
d:if d==0{goto m
}
n:aB=Fn25714(m,l0,-14,8824098)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f= -1
goto c
j:av= *_i32(a,uint32(b)+16)
if av==32{goto l
}
goto k
a:return 0
o:aD= *_i32(a,uint32(b)+24)
j=Fn18574(m,1087,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
ac=b+16
k= -1
if l1==0{e=k
goto e
}
G= *_i32(a,uint32(l1)+8)
aF= *_i32(a,uint32(l1))
ad=G+aF
H= *_i32(a,uint32(l1)+4)
ae=ad-H
if uint32(ae)<4{e=k
goto e
}
if uint32(G)<uint32(ae){e=k
goto e
}
I= *_i32(a,uint32(H))
J=H+4
*_i32(a,uint32(l1)+4)=J
af=ad-J
if uint32(G)<uint32(af){e=k
goto e
}
ag=8
K=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(ag)%32))^base.I32_rotr(I,ag)
if uint32(af)<uint32(K){e=k
goto e
}
*_i32(a,uint32(b+20))=J
aG= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aG+K
L=0
if ac==L{e=L
goto e
}
*_i32(a,uint32(ac))=K
e=L
e:if e!=0{goto p
}
ah= *_i32(a,uint32(b)+16)
if ah==0{goto g
}
r=Fn25725(m,l0,ah+1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if r==0{goto g
}
ai= *_i32(a,uint32(b)+16)
if ai!=0{goto q
}
r:aL= *_i32(a,uint32(b)+16)
aM=0
*_u8(a,uint32(r+aL))=uint8(aM)
aN= *_i32(a,uint32(l0)+12)
m.T0[aN].(func(*base.Module,int32,int32))(m,r,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g:N= *_i32(a,uint32(l1)+4)
aP= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(l1)+8)
aj=aP+aQ
if uint32(N)<uint32(aj){goto s
}
t:aU= *_i32(a,uint32(l0)+4)
g=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,11,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if g==0{goto u
}
s=Fn25725(m,l0,51)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if s==0{goto v
}
*_i32(a,uint32(b)+12)=s
l=b+12
n=11
a1= *_i32(a,uint32(l))
al=8
*_i32(a,uint32(a1))=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(n,al)
a2= *_i32(a,uint32(l))
am=a2+4
*_i32(a,uint32(l))=am
base.MemoryCopy(m,am,int32(9364121),n)
a3= *_i32(a,uint32(l))
*_i32(a,uint32(l))=a3+n
o=b+12
a4= *_i32(a,uint32(b)+28)
p=32
a5= *_i32(a,uint32(o))
an=8
*_i32(a,uint32(a5))=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(p,an)
a6= *_i32(a,uint32(o))
ao=a6+4
*_i32(a,uint32(o))=ao
base.MemoryCopy(m,ao,a4,p)
a7= *_i32(a,uint32(o))
*_i32(a,uint32(o))=a7+p
a8= *(*int32)(unsafe.Add(a,_consts[126]))
*_i32(a,uint32(g)+7)=a8
bh= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(g))=bh
if l2!=0{goto w
}
a9= *_i32(a,uint32(l0)+12)
m.T0[a9].(func(*base.Module,int32,int32))(m,g,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
x:if l3!=0{goto y
}
z:if l4!=0{goto A
}
bb= *_i32(a,uint32(l0)+12)
m.T0[bb].(func(*base.Module,int32,int32))(m,s,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
B:if l5!=0{goto C
}
D:if l6!=0{goto E
}
Q=0
if j==Q{f=Q
goto c
}
Fn18570(m,j)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
f=Q
goto c
m:aA= *_i32(a,uint32(b)+16)
if aA==64{goto o
}
goto n
f:if j!=0{goto F
}
h:ap= -1
if q==0{f=ap
goto c
}
bf= *_i32(a,uint32(l0)+12)
m.T0[bf].(func(*base.Module,int32,int32))(m,q,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f=ap
goto c
p:aH=Fn25714(m,l0,-14,8489578)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
q=t
goto f
q:aK= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,r,aK,ai)
goto r
s:O=0
G:P=O+1
ak=O+N
aR=int32(*_u8(a,uint32(ak)))
if P!=aR{goto H
}
*_i32(a,uint32(l1)+4)=ak+1
if aj-N!=P{O=P
goto G
}
goto t
H:aS=Fn25714(m,l0,-14,8859135)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=t
goto f
u:aW=Fn25714(m,l0,-6,8417716)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
q=t
goto f
v:aZ=Fn25714(m,l0,-6,8417716)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
q=g
goto f
w: *_i32(a,uint32(l2))=g
goto x
y: *_i32(a,uint32(l3))=11
goto z
A: *_i32(a,uint32(l4))=s
goto B
C: *_i32(a,uint32(l5))=51
goto D
E: *_i32(a,uint32(l6))=j
f=0
goto c
F:Fn18570(m,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto h
goto h
}
func Fn25620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var x,aB,b,c,aC,e,S,k,y,aD,T,z,U,A,B,V int32
var W,C,aE,D,f,aF,aG,aH,X,l,E,aI,Y,F,Z,G int32
var H,aa,ab,I,aJ,J,g,aK,aL,ac,r,K,aM,ad,L,ae int32
var N,s,af,ag,t,ah,u,O,aN,ai,aj,ak,al,am,an,aO int32
var h,aP,aQ,ao,n,aR,aS,i,aT,ap,aU,aq,ar,v,P,Q int32
var as,aV,at,aW,au,o,av,aX,aw,p,aY,aZ,a0,q,a1,a2 int32
var a3,R,a4,a5,a6,ax,a7,a8,a9,w,ay,ba,bb,j,bc,az int32
var bd,be,d int32
var bf,bg,bh,bi,aA,bj,bk int64
_,_,_=aG,aK,aP
x=0
aB=m.G0
b=aB-144
m.G0=b
*_i32(a,uint32(b)+116)=x
switch l1-713{case 0:goto j
case 1,4,5,6,7,9,11,12,15:e=x
goto h
case 2:goto k
case 3:goto l
case 8:goto m
case 10:c=24172224
goto a
case 13:goto n
case 14:goto o
case 16:goto p
case 17:goto q
case 18:goto r
case 19:goto s
case 20:goto t
case 21:goto u
default:}
switch l1-409{case 0:goto v
default:e=x
case 6:goto w
}
h:S=b+140
k= -1
if l2==0{f=k
goto d
}
y= *_i32(a,uint32(l2)+8)
aD= *_i32(a,uint32(l2))
T=y+aD
z= *_i32(a,uint32(l2)+4)
U=T-z
if uint32(U)<4{f=k
goto d
}
if uint32(y)<uint32(U){f=k
goto d
}
A= *_i32(a,uint32(z))
B=z+4
*_i32(a,uint32(l2)+4)=B
V=T-B
if uint32(y)<uint32(V){f=k
goto d
}
W=8
C=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(A,W)
if uint32(V)<uint32(C){f=k
goto d
}
*_i32(a,uint32(b+128))=B
aE= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=aE+C
D=0
if S==D{f=D
goto d
}
*_i32(a,uint32(S))=C
f=D
d:if f==0{goto x
}
y:aG=Fn25714(m,l0,-14,8873796)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
d= -1
c:m.G0=b+144
return d
a:aC= *_i32(a,uint32(c))
e=aC
goto h
l:c=24172336
goto a
k:c=24172328
goto a
w:c=24172320
goto a
j:c=24172312
goto a
v:c=24172304
goto a
t:c=24172296
goto a
r:c=24172288
goto a
p:c=24172280
goto a
n:c=24172272
goto a
m:c=24172264
goto a
u:c=24172256
goto a
s:c=24172248
goto a
q:c=24172240
goto a
o:c=24172232
goto a
z:X=b+132
l= -1
if l2==0{g=l
goto e
}
E= *_i32(a,uint32(l2)+8)
aI= *_i32(a,uint32(l2))
Y=E+aI
F= *_i32(a,uint32(l2)+4)
Z=Y-F
if uint32(Z)<4{g=l
goto e
}
if uint32(E)<uint32(Z){g=l
goto e
}
G= *_i32(a,uint32(F))
H=F+4
*_i32(a,uint32(l2)+4)=H
aa=Y-H
if uint32(E)<uint32(aa){g=l
goto e
}
ab=8
I=int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(G,ab)
if uint32(aa)<uint32(I){g=l
goto e
}
*_i32(a,uint32(b+120))=H
aJ= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=aJ+I
J=0
if X==J{g=J
goto e
}
*_i32(a,uint32(X))=I
g=J
e:if g!=0{goto A
}
ac=b+136
r= -1
K= *_i32(a,uint32(l2)+8)
aM= *_i32(a,uint32(l2))
ad=K+aM
L= *_i32(a,uint32(l2)+4)
ae=ad-L
if uint32(ae)<4{h=r
goto f
}
if uint32(K)<uint32(ae){h=r
goto f
}
N= *_i32(a,uint32(L))
s=L+4
*_i32(a,uint32(l2)+4)=s
af=ad-s
if uint32(K)<uint32(af){h=r
goto f
}
ag=8
t=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(ag)%32))^base.I32_rotr(N,ag)
if uint32(af)<uint32(t){h=r
goto f
}
ah=0
if t!=0{goto B
}
al=s
C:am=al
an=0
D: *_i32(a,uint32(b+124))=am
aO= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=aO+t
if ac==0{h=ah
goto f
}
*_i32(a,uint32(ac))=an
h=ah
f:if h!=0{goto E
}
if e==0{goto F
}
ao=0
n=Fn18626(m,408)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if n==0{d=ao
goto c
}
aS=Fn37997(m,e)
a=m.M
i=Fn18827(m,aS+1,9127305,3633)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if i==0{goto i
}
ap=Fn37997(m,e)
a=m.M
if ap!=0{goto G
}
H:aU= *_i32(a,uint32(b)+136)
aq=aU-1
if aq!=0{goto I
}
J:o=b+32
av=0
if i==av{aw=av
goto K
}
aX=Fn37997(m,i)
a=m.M
aw=aX
K: *_i32(a,uint32(o)+16)= -1
*_i32(a,uint32(o)+12)=aw
*_i32(a,uint32(o)+8)=i
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8687675
p=b+12
aY= *_i32(a,uint32(b)+120)
aZ= *_i32(a,uint32(b)+132)
*_i32(a,uint32(p)+16)= -1
*_i32(a,uint32(p)+12)=aZ
*_i32(a,uint32(p)+8)=aY
*_i32(a,uint32(p)+4)=5
*_i32(a,uint32(p))=9137268
a0= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=a0
bf= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=bf
bg= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=bg
q=b+12
a1= *_i32(a,uint32(b)+124)
a2= *_i32(a,uint32(b)+136)
*_i32(a,uint32(q)+16)= -1
*_i32(a,uint32(q)+12)=a2
*_i32(a,uint32(q)+8)=a1
*_i32(a,uint32(q)+4)=2
*_i32(a,uint32(q))=8438167
a3= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=a3
bh= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=bh
bi= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=bi
R=b+12
*_i32(a,uint32(R)+16)=0
aA=0
*_i64(a,uint32(R)+8)=aA
*_i64(a,uint32(R))=aA
a4= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=a4
bj= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=bj
bk= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=bk
a5=Fn18616(m,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5<=0{goto i
}
ax=Fn18617(m,n,b+116,135,b+32)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8=Fn37997(m,e)
a=m.M
Fn18831(m,i,a8,9127305,3659)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
w=base.B2i32(ax!=1)
if l3==0{j=w
goto g
}
if l5==0{j=w
goto g
}
if ax!=1{j=w
goto g
}
ay= *_i32(a,uint32(b)+116)
if ay==0{j=w
goto g
}
ba=Fn25632(m,l0,l3,l4,l5,l6,ay)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
j=ba
g:Fn18622(m,n)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
az= *_i32(a,uint32(b)+116)
if l7!=0{goto L
}
Fn18570(m,az)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
d=j
goto c
x:aF= *_i32(a,uint32(b)+140)
if aF!=0{goto z
}
goto y
b:return 0
A:aK=Fn25714(m,l0,-14,8479875)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
d= -1
goto c
B:u=s
O=t
M:aN=int32(*_u8(a,uint32(u)))
if aN!=0{am=u
an=O
goto D
}
ai=1
aj=u+ai
ak=O-ai
if ak!=0{u=aj
O=ak
goto M
}
al=aj
goto C
E:aP=Fn25714(m,l0,-14,8486209)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
d= -1
goto c
F:d= -1
goto c
i:Fn18622(m,n)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
d=ao
goto c
G:base.MemoryCopy(m,i,e,ap)
goto H
I:ar= *_i32(a,uint32(b)+124)
v=1
P=aq
N:Q=1
as=v+ar-Q
aV=int32(*_u8(a,uint32(as)))
at=P+ar
aW=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(as))=uint8(aW)
*_u8(a,uint32(at))=uint8(aV)
au=P-Q
if uint32(v)<uint32(au){v=v+Q
P=au
goto N
}
goto J
L: *_i32(a,uint32(l7))=az
d=j
goto c
}
func Fn25901(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,y,d,b,c,ae,af,z,ag,A,B,C,V,W,ah,X int32
var D,E,F,ai,j,G,Y,k,H,Z,I,J,aj,l,K,aa int32
var ab,ak,n,L,N,o,p,q,r,al,e,am,f,an,s,O int32
var g,P,t,Q,R,u,v,w,ao,h,ap,i,aq,x,S,ac int32
var ar,T,as,ad int32
_,_,_,_,_,_=al,am,an,ao,ap,aq
U=int32(*_u16(a,uint32(l0)+424))
if U==0{goto a
}
y=int32(*_u8(a,uint32(l1)+9))
if int32(1)<<(uint(y)%32)<=U{goto a
}
if base.I32_popcnt(y)!=1{goto a
}
d= *_i32(a,uint32(l0)+396)
b= *_i32(a,uint32(l1)+4)
c=d+b
ae= *_i32(a,uint32(l1))
af=int32(*_u8(a,uint32(l1)+11))
z=(0-ae*af)&7
switch base.I32_ctz(y){case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
a:return
d:if b==0{goto a
}
ar=int32(*_u8(a,uint32(c)))
if int32(uint32(ar)>>(uint(z)%32))!=0{goto h
}
i:if b<2{goto a
}
T=c-1
j:as=int32(*_u8(a,uint32(T)))
if as!=0{goto k
}
l:ad=T-1
if uint32(d)<uint32(ad){T=ad
goto j
}
goto a
e:if b==0{goto a
}
ak=int32(*_u8(a,uint32(c)))
n=int32(uint32(ak)>>(uint(z)%32))
L=int32(uint32(n)>>6)
N=3
o=int32(uint32(n)>>4)&N
p=int32(uint32(n)>>2)&N
q=n&N
r= *_i32(a,uint32(l0)+428)
al=base.B2i32(r<q)
if r<q{goto m
}
e=r
n:am=base.B2i32(uint32(e)<uint32(p))
if uint32(e)<uint32(p){goto o
}
f=e
p:an=base.B2i32(uint32(f)<uint32(o))
if uint32(f)<uint32(o){goto q
}
s=f
r:if uint32(s)<uint32(L){goto s
}
O=s
t:if r<q{goto b
}
if uint32(e)<uint32(p){goto b
}
if uint32(f)<uint32(o){goto b
}
if uint32(L)<=uint32(s){goto u
}
b: *_i32(a,uint32(l0)+428)=O
u:if b<2{goto a
}
g=O
P=c-1
v:t=int32(*_u8(a,uint32(P)))
Q=int32(uint32(t)>>6)
R=3
u=int32(uint32(t)>>4)&R
v=int32(uint32(t)>>2)&R
w=t&R
ao=base.B2i32(g<w)
if g<w{goto w
}
h=g
x:ap=base.B2i32(uint32(h)<uint32(v))
if uint32(h)<uint32(v){goto y
}
i=h
z:aq=base.B2i32(uint32(i)<uint32(u))
if uint32(i)<uint32(u){goto A
}
x=i
B:if uint32(x)<uint32(Q){goto C
}
S=x
D:if g<w{goto c
}
if uint32(h)<uint32(v){goto c
}
if uint32(i)<uint32(u){goto c
}
if uint32(Q)<=uint32(x){goto E
}
c: *_i32(a,uint32(l0)+428)=S
E:ac=P-1
if uint32(d)<uint32(ac){g=S
P=ac
goto v
}
goto a
f:if b==0{goto a
}
ah=int32(*_u8(a,uint32(c)))
X=int32(uint32(ah)>>(uint(z)%32))
D=int32(uint32(X)>>4)
E=X&15
F= *_i32(a,uint32(l0)+428)
ai=base.B2i32(F<E)
if F<E{goto F
}
j=F
G:if uint32(j)<uint32(D){goto H
}
G=j
I:Y=0
if base.B2i32(ai==Y)&base.B2i32(uint32(D)<=uint32(j))==Y{goto J
}
K:if b<2{goto a
}
k=G
H=c-1
L:Z=int32(*_u8(a,uint32(H)))
I=int32(uint32(Z)>>4)
J=Z&15
aj=base.B2i32(k<J)
if k<J{goto M
}
l=k
N:if uint32(l)<uint32(I){goto O
}
K=l
P:aa=0
if base.B2i32(aj==aa)&base.B2i32(uint32(I)<=uint32(l))==aa{goto Q
}
R:ab=H-1
if uint32(d)<uint32(ab){k=K
H=ab
goto L
}
goto a
g:if b==0{goto a
}
ag= *_i32(a,uint32(l0)+428)
A=c
B=ag
S:C=int32(*_u8(a,uint32(A)))
if B<C{goto T
}
V=B
U:W=A-1
if uint32(d)<uint32(W){A=W
B=V
goto S
}
goto a
T: *_i32(a,uint32(l0)+428)=C
V=C
goto U
F:j=E
goto G
H:G=D
goto I
J: *_i32(a,uint32(l0)+428)=G
goto K
M:l=J
goto N
O:K=I
goto P
Q: *_i32(a,uint32(l0)+428)=K
goto R
m:e=q
goto n
o:f=p
goto p
q:s=o
goto r
s:O=L
goto t
w:h=w
goto x
y:i=v
goto z
A:x=u
goto B
C:S=Q
goto D
h: *_i32(a,uint32(l0)+428)=1
goto i
k: *_i32(a,uint32(l0)+428)=1
goto l
}
func Fn29387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var c,ac,d,ad,ae,o,C,p,q,D,af,h,ag,ah,E,b int32
var i,F,ai,aj,ak,al,am,j,r,s,an,G,H,t,e,k int32
var ao,I,J,ap,aq,K,L,ar,as,at,au,N,av,aw,ax,ay int32
var u,O,P,Q,f,g,v,l,w,x,y,z,R,S,az,T int32
var U,V,W,aA,X,Y,Z,aB,aC,aa int32
var n,aD,A,ab,aE,aF,B,aG,aH int64
_=an
c=l11
ac=m.G0
d=ac-80
m.G0=d
ad= *_i32(a,uint32(l0)+uint32(_consts[128]))
ae= *_i32(a,uint32(l0)+uint32(_consts[129]))
o= *_i32(a,uint32(l8)+12)
C= *_i32(a,uint32(l8)+8)
p=int32(*_u8(a,uint32(l8)+44))
q=255
if c==q{h=q
goto c
}
D=Fn29358(m,p)
a=m.M
if 5<uint32(D){h=q
goto c
}
af=int32(*_u8(a,uint32(c*6+D)+uint32(_consts[130])))
h=af
c:n=0
*_i64(a,uint32(l8)+128)=n
*_i64(a,uint32(l8)+120)=n
*_i64(a,uint32(l8)+136)=n
*_i64(a,uint32(l8)+144)=n
ag=1
*_u8(a,uint32(l8)+152)=uint8(ag)
ah= *_i32(a,uint32(l8)+176)
E= *_i32(a,uint32(ah+c<<2))
*_i32(a,uint32(l8)+120)=E
aD=int64(*_i32(a,uint32(l4)+uint32(_consts[131])))
*_i64(a,uint32(l8)+136)=(aD*base.I64_extend_i32_s(E)+256)>>9
b=l8+120
i=0
e:if i!=16{goto f
}
al= *_i32(a,uint32(l10)+4)
am= *_i32(a,uint32(l10))
j=0
r=o
s=C
g:if j==32{goto h
}
aa=d+48+j
*_i32(a,uint32(aa))=s
*_i32(a,uint32(aa+4))=r
j=j+8
r=r+al
s=s+am
goto g
f:F=Fn27545(m,l0,h,l1+153028)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l7+i))=F
if F==0{goto i
}
j:i=i+4
goto e
a:return
i:aj= *_i32(a,uint32(l4)+uint32(_consts[132]))
Fn26098(m,aj,2,9180508,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto j
k:return
h:an=base.B2i32(c==8)
if c==8{goto l
}
G=ad
m:if c==8{goto n
}
H=4
o:t=l7
e=d+48
k=0
p:switch k{case 0:goto q
default:case 4:goto d
}
ao= *_i32(a,uint32(e+H))
if G<=ao{goto d
}
q:I= *_i32(a,uint32(t))
*_i32(a,uint32(I)+368)=0
J=4
ap= *_i32(a,uint32(e+J))
aq= *_i32(a,uint32(e))
K=8
L=d+K
base.MemoryCopy(m,L,l9,int32(40))
ar=Fn29386(m,l0,l1,l2,l3,base.B2i32(k==3),aq,ap,h,L,b,c,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{t=t+J
e=e+K
k=k+1
goto p
}
at=0
*_u8(a,uint32(l8)+152)=uint8(at)
A=9223372036854775807
*_i64(a,uint32(l8)+144)=A
*_i64(a,uint32(l8)+136)=A
*_i64(a,uint32(l8)+128)=A
*_i64(a,uint32(l8)+120)=2147483647
d:au= *_i32(a,uint32(l4)+uint32(_consts[131]))
N= *_i32(a,uint32(b))
if N==2147483647{goto b
}
ab= *_i64(a,uint32(b)+8)
if ab==9223372036854775807{goto b
}
aE= *_i64(a,uint32(b)+16)
if aE==9223372036854775807{goto b
}
aF=Fn29388(m,au,N,ab)
a=m.M
*_i64(a,uint32(b)+16)=aF
r:aG= *_i64(a,uint32(l8)+136)
aH= *_i64(a,uint32(l9)+16)
if aG<aH{goto s
}
t:ax= *_i32(a,uint32(l0)+uint32(_consts[133]))
ay=int32(*_u8(a,uint32(ax)+77))
if ay!=0{goto u
}
u=3
v:O=0
if O<u{goto w
}
P=O
x:Q=C&31
f=int32(*_u8(a,uint32(p)+uint32(_consts[134])))
g=int32(*_u8(a,uint32(p)+uint32(_consts[135])))
v=l5
l=l4+248
w=P
x=l5+96
y=l4+4344
z=l4+4332
y:if w!=0{goto z
}
V=0
W=base.B2i32(g==V)
if W==V{goto A
}
B:X=0
Y=base.B2i32(f==X)
if Y==X{goto C
}
D:Z= *_i32(a,uint32(l5)+256)
*_i32(a,uint32(l4)+uint32(_consts[136]))=Z
aB= *_i32(a,uint32(l5)+260)
*_i32(a,uint32(l4)+uint32(_consts[137]))=aB
if W==0{goto E
}
F:if Y==0{goto G
}
H:m.G0=d+80
goto k
l:G=ae
goto m
n:H=0
goto o
b:av=0
*_u8(a,uint32(b)+32)=uint8(av)
B=9223372036854775807
*_i64(a,uint32(b)+24)=B
*_i64(a,uint32(b)+16)=B
*_i64(a,uint32(b)+8)=B
*_i64(a,uint32(b))=2147483647
goto r
s:base.MemoryCopy(m,l9,b,int32(40))
*_u8(a,uint32(l6))=uint8(c)
aw=1
*_u8(a,uint32(l8)+316)=uint8(aw)
goto t
u:u=1
goto v
w:P=u
goto x
z:R= *_i32(a,uint32(l-4))
S=int32(uint32(g)>>(uint(R)%32))
if S!=0{goto I
}
J:T= *_i32(a,uint32(l))
U=int32(uint32(f)>>(uint(T)%32))
if U!=0{goto K
}
L:v=v+g
l=l+1336
w=w-1
x=f+x
y=y+32
z=z+4
goto y
I:az= *_i32(a,uint32(z))
base.MemoryCopy(m,az+o>>(uint(R)%32),v,S)
goto J
K:base.MemoryCopy(m,y+int32(uint32(Q)>>(uint(T)%32)),x,U)
goto L
A:aA= *_i32(a,uint32(l4)+uint32(_consts[138]))
base.MemoryCopy(m,aA+o,l5+192,g)
goto B
C:base.MemoryCopy(m,l4+Q+4444,l5+224,f)
goto D
E:base.MemoryCopy(m,Z,l5+264,g)
goto F
G:aC= *_i32(a,uint32(l4)+uint32(_consts[137]))
base.MemoryCopy(m,aC,l5+296,f)
goto H
}
func Fn29990(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,q,c,d,e,b,az,f,g,r,s,t,u,v,w,h int32
var x,y,z,A,B,C,D,aA,aB,i,E,F,G,H,I,J int32
var K,L,N,j,aC,O,P,Q,R,S,T,k,aD,U,V,W int32
var X,Y,aE,Z,aa,ab,ac,ad,ae,af,ag,l,aF,ah,n,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,o,aG,au,av,aw int32
var ax,ay,aH int32
p=l4<<1& -4
if p!=0{q=l3+p
c=l0
d=l1
e=l2
b=l3
for{az=int32(*_u8(a,uint32(c)))
f=8
g=int32(uint32(az*19077)>>(uint(f)%32))
r=int32(*_u8(a,uint32(e)))
s=int32(*_u8(a,uint32(d)))
t=int32(uint32(r*13320)>>(uint(f)%32))+int32(uint32(s*6419)>>(uint(f)%32))
u=g-t
v=u+8708
if-8708<=u{w=255
}else{w=0
}
if uint32(v)<16384{h=int32(uint32(v)>>6)
}else{h=w
}
x=int32(uint32(r*26149)>>8)
y=x+g
z=14234
A=y-z
B=248
if uint32(z)<=uint32(y){C=B
}else{C=0
}
if uint32(A)<16384{D=int32(uint32(A)>>6)&B
}else{D=C
}
aA=int32(uint32(h)>>5)|D
*_u8(a,uint32(b))=uint8(aA)
aB=int32(*_u8(a,uint32(c+1)))
i=int32(uint32(aB*19077)>>8)
E=i+x
F=14234
G=E-F
H=248
if uint32(F)<=uint32(E){I=H
}else{I=0
}
if uint32(G)<16384{J=int32(uint32(G)>>6)&H
}else{J=I
}
K=i-t
L=K+8708
if-8708<=K{N=255
}else{N=0
}
if uint32(L)<16384{j=int32(uint32(L)>>6)
}else{j=N
}
aC=J|int32(uint32(j)>>5)
*_u8(a,uint32(b+2))=uint8(aC)
O=int32(uint32(s*33050)>>8)
P=O+g
Q=17685
R=P-Q
if uint32(Q)<=uint32(P){S=248
}else{S=0
}
if uint32(R)<16384{T=int32(uint32(R)>>6)
}else{T=S
}
k=3
aD=h<<3&224|int32(uint32(T)>>(uint(k)%32))
*_u8(a,uint32(b+1))=uint8(aD)
U=i+O
V=17685
W=U-V
if uint32(V)<=uint32(U){X=248
}else{X=0
}
if uint32(W)<16384{Y=int32(uint32(W)>>6)
}else{Y=X
}
aE=j<<(uint(k)%32)&224|int32(uint32(Y)>>3)
*_u8(a,uint32(b+k))=uint8(aE)
Z=1
aa=e+Z
ab=d+Z
ac=c+2
ad=b+4
if ad!=q{c=ac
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
l=q
}else{ae=l0
af=l1
ag=l2
l=l3
}
if l4&1!=0{aF=int32(*_u8(a,uint32(ae)))
ah=8
n=int32(uint32(aF*19077)>>(uint(ah)%32))
ai=int32(*_u8(a,uint32(ag)))
aj=n+int32(uint32(ai*26149)>>(uint(ah)%32))
ak=14234
al=aj-ak
am=248
if uint32(ak)<=uint32(aj){an=am
}else{an=0
}
if uint32(al)<16384{ao=int32(uint32(al)>>6)&am
}else{ao=an
}
ap=int32(*_u8(a,uint32(af)))
aq=8
ar=n-(int32(uint32(ap*6419)>>(uint(aq)%32))+int32(uint32(ai*13320)>>(uint(aq)%32)))
as=ar+8708
if-8708<=ar{at=255
}else{at=0
}
if uint32(as)<16384{o=int32(uint32(as)>>6)
}else{o=at
}
aG=ao|int32(uint32(o)>>5)
*_u8(a,uint32(l))=uint8(aG)
au=int32(uint32(ap*33050)>>8)+n
av=17685
aw=au-av
if uint32(av)<=uint32(au){ax=248
}else{ax=0
}
if uint32(aw)<16384{ay=int32(uint32(aw)>>6)
}else{ay=ax
}
aH=o<<3&224|int32(uint32(ay)>>3)
*_u8(a,uint32(l)+1)=uint8(aH)
}else{}
return
}
func Fn30046(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,e,f,D,E,c,i,j,F,G,H,I,J,K,k,l int32
var n,o,L,N,O,au,P,Q,b,R,d,p,S,T,U,q int32
var V,W,r,X,Y,Z,aa,ab,ac,ad,ae,af,ag,av,g,s int32
var t,u,v,w,ah,x,ai,y,aj,ak,al,am,z,aw,an,ax int32
var A,ao,B,ap,aq,ar,C,as,at int32
h= *_i32(a,uint32(l1)+20)
e= *_i32(a,uint32(l1))
f=h+e*132+l0*44
D= *_i32(a,uint32(l1)+4)
if 0<=D{if e<=D{E= *_i32(a,uint32(l1)+8)
c=f
i=e
for{j= *_i32(a,uint32(c))
F=1
if 4294836223<uint32(j){G=int32(uint32(j+F)>>(uint(F)%32))&2147450879
}else{G=j
}
*_i32(a,uint32(c))=G+65537
H=1
I=i+H
J=i<<(uint(H)%32)
K=int32(*_u16(a,uint32(E+J)))
if K!=0{b=c
R=K
d=I
}else{k=c
l=J+(E+2)
n=I
for{o= *_i32(a,uint32(k)+4)
L=1
if 4294836223<uint32(o){N=int32(uint32(o+L)>>(uint(L)%32))&2147450879
}else{N=o
}
*_i32(a,uint32(k)+4)=N+65536
O=n+1
au=int32(*_u8(a,uint32(n)+uint32(_consts[139])))
P=h+au*132
Q=int32(*_u16(a,uint32(l)))
if Q==0{k=P
l=l+2
n=O
continue
}
break
break
}
b=P
R=Q
d=O
}
p= *_i32(a,uint32(b)+4)
S=1
if 4294836223<uint32(p){T=int32(uint32(p+S)>>(uint(S)%32))&2147450879
}else{T=p
}
U=65537
*_i32(a,uint32(b)+4)=T+U
q=base.I32_extend16_s(R)
V=q-2
if uint32(V)<4294967293{W=U
}else{W=65536
}
r= *_i32(a,uint32(b)+8)
X=1
if 4294836223<uint32(r){Y=int32(uint32(r+X)>>(uint(X)%32))&2147450879
}else{Y=r
}
*_i32(a,uint32(b)+8)=W+Y
if 4294967292<uint32(V){z=44
}else{Z=88
aa=67
ab=q>>31
ac=q^ab-ab
if uint32(aa)<=uint32(ac){ad=aa
}else{ad=ac
}
ae=ad<<2
af=int32(*_u16(a,uint32(ae)+uint32(_consts[140])))
ag=int32(uint32(af)>>1)
if ag==0{z=Z
}else{av=int32(*_u16(a,uint32(ae)+uint32(_consts[141])))
s=b+12
u=ag
w=0
x=af
g=s
t=u
v=w
ah=x
for{if ah&2!=0{if int32(uint32(av)>>(uint(v)%32))&2!=0{ai=65537
}else{ai=65536
}
y= *_i32(a,uint32(g))
aj=1
if 4294836223<uint32(y){ak=int32(uint32(y+aj)>>(uint(aj)%32))&2147450879
}else{ak=y
}
*_i32(a,uint32(g))=ai+ak
}else{}
al=1
am=int32(uint32(t)>>(uint(al)%32))
if am!=0{s=g+4
u=am
w=v+al
x=t
g=s
t=u
v=w
ah=x
continue
}
break
break
}
z=Z
}
}
aw=int32(*_u8(a,uint32(d)+uint32(_consts[139])))
an=h+aw*132+z
ax= *_i32(a,uint32(l1)+4)
if d<=ax{c=an
i=d
continue
}
break
break
}
A=an
ao=d
}else{A=f
ao=e
}
if ao<=15{B= *_i32(a,uint32(A))
ap=1
if 4294836223<uint32(B){aq=int32(uint32(B+ap)>>(uint(ap)%32))&2147450879
}else{aq=B
}
*_i32(a,uint32(A))=aq+65536
ar=1
}else{ar=1
}
return ar
}
C= *_i32(a,uint32(f))
as=1
if 4294836223<uint32(C){at=int32(uint32(C+as)>>(uint(as)%32))&2147450879
}else{at=C
}
*_i32(a,uint32(f))=at+65536
return 0
}
func Fn30541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,al,y,am,z,an,A,B,C,D,E,e,g,F,G,H int32
var I,J,K,b,c,h,i,p,q,L,ao,f,N,ap,aq,O int32
var ar,as,at,j,r,au,d,k,av,l,aw,P,s,ax,Q,ay int32
var R,az,t,aA,aB,aC,u,aD,aE,aF,S,T,U,V,W,X int32
var Y,Z,aG,n,o,aa,ab,ac,ad,ae,aH,af,ag,aI,aJ,ah int32
var aK,aL,aM,ai,v,aN,aj,aO,ak,aP,w,aQ,aR,aS int32
x=l2<<2
al= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(x+al))
am= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(am+x))
an= *_i32(a,uint32(l1))
A=an+l2<<3
B= *_i32(a,uint32(A)+4)
C= *_i32(a,uint32(A))
D= *_i32(a,uint32(l3)+4)
E= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
F= *_i32(a,uint32(g)+52)
G= *_i32(a,uint32(g)+48)
H= *_i32(a,uint32(g)+44)
I= *_i32(a,uint32(g)+40)
J= *_i32(a,uint32(l0)+112)
K=int32(uint32(J)>>1)
if K!=0{b=D
c=E
h=C
i=B
p=y
q=z
L=K
for{ao=int32(*_u8(a,uint32(q)))
f=2
N=ao<<(uint(f)%32)
ap= *_i32(a,uint32(H+N))
aq=int32(*_u8(a,uint32(p)))
O=aq<<(uint(f)%32)
ar= *_i32(a,uint32(G+O))
as= *_i32(a,uint32(N+F))
at= *_i32(a,uint32(O+I))
j=e+at
r=int32(*_u8(a,uint32(h)))
au=int32(*_u8(a,uint32(j+r)))
*_u8(a,uint32(c))=uint8(au)
d=1
k=e+(ar+as)>>16
av=int32(*_u8(a,uint32(r+k)))
*_u8(a,uint32(c+d))=uint8(av)
l=ap+e
aw=int32(*_u8(a,uint32(r+l)))
*_u8(a,uint32(c+f))=uint8(aw)
P=3
s=int32(*_u8(a,uint32(h+d)))
ax=int32(*_u8(a,uint32(j+s)))
*_u8(a,uint32(c+P))=uint8(ax)
Q=4
ay=int32(*_u8(a,uint32(s+k)))
*_u8(a,uint32(c+Q))=uint8(ay)
R=5
az=int32(*_u8(a,uint32(s+l)))
*_u8(a,uint32(c+R))=uint8(az)
t=int32(*_u8(a,uint32(i)))
aA=int32(*_u8(a,uint32(j+t)))
*_u8(a,uint32(b))=uint8(aA)
aB=int32(*_u8(a,uint32(t+k)))
*_u8(a,uint32(b+d))=uint8(aB)
aC=int32(*_u8(a,uint32(t+l)))
*_u8(a,uint32(b+f))=uint8(aC)
u=int32(*_u8(a,uint32(i+d)))
aD=int32(*_u8(a,uint32(j+u)))
*_u8(a,uint32(b+P))=uint8(aD)
aE=int32(*_u8(a,uint32(u+k)))
*_u8(a,uint32(b+Q))=uint8(aE)
aF=int32(*_u8(a,uint32(u+l)))
*_u8(a,uint32(b+R))=uint8(aF)
S=i+f
T=6
U=c+T
V=h+f
W=b+T
X=p+d
Y=q+d
Z=L-d
if Z!=0{b=W
c=U
h=V
i=S
p=X
q=Y
L=Z
continue
}
break
break
}
aG= *_i32(a,uint32(l0)+112)
n=W
o=U
aa=V
ab=S
ac=X
ad=Y
ae=aG
}else{n=D
o=E
aa=C
ab=B
ac=y
ad=z
ae=J
}
if ae&1!=0{aH=int32(*_u8(a,uint32(ad)))
af=2
ag=aH<<(uint(af)%32)
aI= *_i32(a,uint32(H+ag))
aJ=int32(*_u8(a,uint32(ac)))
ah=aJ<<(uint(af)%32)
aK= *_i32(a,uint32(G+ah))
aL= *_i32(a,uint32(ag+F))
aM= *_i32(a,uint32(ah+I))
ai=e+aM
v=int32(*_u8(a,uint32(aa)))
aN=int32(*_u8(a,uint32(ai+v)))
*_u8(a,uint32(o))=uint8(aN)
aj=e+(aL+aK)>>16
aO=int32(*_u8(a,uint32(v+aj)))
*_u8(a,uint32(o)+1)=uint8(aO)
ak=aI+e
aP=int32(*_u8(a,uint32(v+ak)))
*_u8(a,uint32(o)+2)=uint8(aP)
w=int32(*_u8(a,uint32(ab)))
aQ=int32(*_u8(a,uint32(ai+w)))
*_u8(a,uint32(n))=uint8(aQ)
aR=int32(*_u8(a,uint32(w+aj)))
*_u8(a,uint32(n)+1)=uint8(aR)
aS=int32(*_u8(a,uint32(w+ak)))
*_u8(a,uint32(n)+2)=uint8(aS)
}else{}
return
}
func Fn30617(m*base.Module,l0 int32){a:=m.M
var f,b,l,n,o,p,q,r,s,t,u,v,w,x,d,y int32
var z,A,B,C,D,E,F,G,g,H,I,J,K,L,h,N int32
var O,P,Q,R,S,T,U,i,c,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,j int32
var ar,e,as,at,au,av,k,aw,ax,ay,az,aA,aB,aC,aD int32
f=0
for{b=l0+f
l=b+16
n= *_i32(a,uint32(l))
o=b+12
p= *_i32(a,uint32(o))
q=n+p
r=b+28
s= *_i32(a,uint32(r))
t= *_i32(a,uint32(b))
u=s+t
v=q+u
w=b+20
x= *_i32(a,uint32(w))
d=8
y=b+d
z= *_i32(a,uint32(y))
A=x+z
B=b+24
C= *_i32(a,uint32(B))
D=b+4
E= *_i32(a,uint32(D))
F=C+E
G=A+F
*_i32(a,uint32(l))=v-G
*_i32(a,uint32(b))=v+G
g=u-q
H=181
I=(g+(F-A))*H>>(uint(d)%32)
*_i32(a,uint32(B))=g-I
*_i32(a,uint32(y))=g+I
J=z-x
K=p-n+J
L=E-C
h=t-s
N=L+h
O=(K-N)*98>>(uint(d)%32)
P=O+K*139>>(uint(d)%32)
Q=(J+L)*H>>(uint(d)%32)
R=h-Q
*_i32(a,uint32(w))=P+R
*_i32(a,uint32(o))=R-P
S=h+Q
T=O+N*334>>(uint(d)%32)
*_i32(a,uint32(r))=S-T
*_i32(a,uint32(D))=S+T
U=f+32
if U!=256{f=U
continue
}
break
break
}
i=0
for{c=l0+i
V=c+128
W= *_i32(a,uint32(V))
X=c+96
Y= *_i32(a,uint32(X))
Z=W+Y
aa=c+224
ab= *_i32(a,uint32(aa))
ac= *_i32(a,uint32(c))
ad=ab+ac
ae=Z+ad
af=c+160
ag= *_i32(a,uint32(af))
ah=c- -64
ai= *_i32(a,uint32(ah))
aj=ag+ai
ak=c+192
al= *_i32(a,uint32(ak))
am=32
an=c+am
ao= *_i32(a,uint32(an))
ap=al+ao
aq=aj+ap
*_i32(a,uint32(V))=ae-aq
*_i32(a,uint32(c))=ae+aq
j=ad-Z
ar=181
e=8
as=(j+(ap-aj))*ar>>(uint(e)%32)
*_i32(a,uint32(ak))=j-as
*_i32(a,uint32(ah))=j+as
at=ai-ag
au=Y-W+at
av=ao-al
k=ac-ab
aw=av+k
ax=(au-aw)*98>>(uint(e)%32)
ay=ax+au*139>>(uint(e)%32)
az=(at+av)*ar>>(uint(e)%32)
aA=k-az
*_i32(a,uint32(af))=ay+aA
*_i32(a,uint32(X))=aA-ay
aB=k+az
aC=ax+aw*334>>(uint(e)%32)
*_i32(a,uint32(aa))=aB-aC
*_i32(a,uint32(an))=aB+aC
aD=i+4
if aD!=am{i=aD
continue
}
break
break
}
return
}
func Fn31157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,am,f,p,I,c,an,J,ao,K,g,ap,L,N,O,P int32
var Q,aq,q,R,ar,as,h,r,at,S,T,s,U,t,d,u int32
var i,V,v,au,w,av,aw,ax,ay,x,az,W,e,aA,X,aB int32
var aC,aD,Y,j,aE,Z,k,aa,y,z,aF,aG,A,ab,ac,ad int32
var ae,af,l,ag,n,ah,B,C,aH,aI,D,o,ai,E,F,aJ int32
var aK,G,aj,ak,al,aL,aM,b int32
_=ap
H=0
am=m.G0
f=am-16
m.G0=f
p= *_i32(a,uint32(l1))
*_i32(a,uint32(f)+12)=H
if p==H{goto b
}
I=6
c= *_i32(a,uint32(p)+132)
if c==0{b=I
goto a
}
an= *_i32(a,uint32(p)+16)
if uint32(an)<=uint32(l2){b=I
goto a
}
J=3
if l2!=0{goto c
}
ao=int32(*_u8(a,uint32(c)+106))
K=ao
d:g=int32(*_u16(a,uint32(c)+4))
ap=base.B2i32(g==768)
if g==768{goto e
}
L=4
f:if g==768{goto g
}
N=118
h:O=K*L+N
P= *_i32(a,uint32(c)+8)
if g==768{goto i
}
Q= -2
j:if uint32(P+Q-2)<=uint32(O){b=J
goto a
}
aq= *_i32(a,uint32(c)+160)
q=aq+O
R=int32(*_u16(a,uint32(q)))
*_i32(a,uint32(l0)+80)=R
if g==768{goto k
}
as=int32(*_u16(a,uint32(q)+2))
h=as
l:if uint32(P)<=uint32(h){b=J
goto a
}
r=0
*_i32(a,uint32(l0)+100)=r
at=1
*_u8(a,uint32(l0)+94)=uint8(at)
*_i32(a,uint32(l0)+72)=1651078259
*_i32(a,uint32(l0)+32)=r
S=int32(*_u16(a,uint32(c)+96))
*_i32(a,uint32(l0)+76)=S
T=int32(*_u16(a,uint32(c)+80))
*_i32(a,uint32(l0)+104)=T
s=6
U=R<<(uint(s)%32)
*_i32(a,uint32(l0)+40)=U
*_i32(a,uint32(l0)+24)=U
t=S<<(uint(s)%32)
*_i32(a,uint32(l0)+28)=t
*_i32(a,uint32(l0)+36)=T<<(uint(s)%32)
d=l0+24
u= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d)+12)
if i<u{goto m
}
V=i
n:if i<0{goto o
}
v=u-i
p:if t==0{goto q
}
w=t
r: *_i32(a,uint32(d)+28)=w
av=base.I32_div_s(w-v,int32(2))
*_i32(a,uint32(d)+24)=av
aw= *_i32(a,uint32(d)+8)
ax= *_i32(a,uint32(d)+16)
ay=base.I32_div_s(ax,int32(-2))
*_i32(a,uint32(d)+20)=aw+ay
if l3&4194304!=0{b=r
goto a
}
x=3
az= *_i32(a,uint32(l0)+80)
W=az+7
e=int32(uint32(W)>>(uint(x)%32))
*_i32(a,uint32(l0)+84)=e
if e==0{b=x
goto a
}
aA= *_i32(a,uint32(c)+8)
X= *_i32(a,uint32(l0)+76)
if uint32(aA)<uint32(X*e+h){b=x
goto a
}
aB= *_i32(a,uint32(c)+160)
aC= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(aC)+100)
Y=0
j=Fn30786(m,aD,e,Y,X,Y,f+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto s
}
*_i32(a,uint32(l0)+88)=j
Z= *_i32(a,uint32(f)+12)
if Z!=0{b=Z
goto a
}
k=h+aB
if W&8!=0{goto t
}
ad=k
ae=j
af=e
u:if e!=1{goto v
}
w:aL= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(aL)+4)=1
aM= *_i32(a,uint32(f)+12)
b=aM
a:m.G0=f+16
return b
b:b=35
goto a
c:K=l2-1
goto d
e:L=6
goto f
g:N=148
goto h
i:Q= -4
goto j
k:ar= *_i32(a,uint32(q)+2)
h=ar
goto l
m:V=u
goto n
o:v=V
goto p
q:au=base.I32_div_s(v*12,int32(10))
w=au
goto r
s:return 0
t:aa= *_i32(a,uint32(l0)+76)
if aa!=0{goto x
}
ab=k
y:ac=1
ad=ab
ae=j+ac
af=e-ac
goto u
x:y=k
z=j
z:aF=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(z))=uint8(aF)
aG= *_i32(a,uint32(l0)+84)
A=y+1
if uint32(A)<uint32(k+aa){y=A
z=z+aG
goto z
}
ab=A
goto y
v:l=ad
ag=af
n=ae
A:ah= *_i32(a,uint32(l0)+76)
if ah!=0{goto B
}
o=l
C:ai= *_i32(a,uint32(l0)+76)
if ai!=0{goto D
}
aj=o
E:ak=2
al=ag-ak
if al!=0{l=aj
ag=al
n=n+ak
goto A
}
goto w
B:B=l
C=n
F:aH=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(C))=uint8(aH)
aI= *_i32(a,uint32(l0)+84)
D=B+1
if uint32(D)<uint32(l+ah){B=D
C=C+aI
goto F
}
o=D
goto C
D:E=o
F=n+1
G:aJ=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(F))=uint8(aJ)
aK= *_i32(a,uint32(l0)+84)
G=E+1
if uint32(G)<uint32(o+ai){E=G
F=F+aK
goto G
}
aj=G
goto E
}
func Fn31226(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,f,Q,R,g,x,y,S,T,U,V,W,X,h,Y,Z int32
var aa,i,b,z,j,k,ab,A,l,ac,B,n,C,ad,D,o int32
var p,q,ae,r,af,s,E,ag,t,u,d,ah,ai,aj,F,v int32
var G,ak,H,c,I,al,am,an,ao,J,K,ap,e,L,aq,ar int32
var N,O,P int32
w=0
f=l0+8208
Q= *_i32(a,uint32(l1)+168)
if uint32(Q)<uint32(f){goto e
}
f:g= *_i32(a,uint32(l0)+4)
x=8
y=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(g,x)
S= *_i32(a,uint32(l1)+168)
if base.B2i32(uint32(y)<=uint32(S-l0))&base.B2i32(8207<uint32(y))==0{goto g
}
h:U=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
V=int32(*_u8(a,uint32(l0)+uint32(_consts[143])))
W=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
X=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
h=U|(V<<16|W<<24|X<<8)
Y= *_i32(a,uint32(l1)+168)
Z=base.I32_div_u_s(Y-f,int32(12))
if uint32(Z)<uint32(h){goto i
}
if h==0{goto j
}
k:i=l0+12
b=f
z=w
j=w
l:k= *_i32(a,uint32(b)+8)
ab=int32(*_u8(a,uint32(b)+5))
A=16
l=ab<<(uint(A)%32)
ac=int32(*_u8(a,uint32(b)+4))
B=24
n=ac<<(uint(B)%32)
C=l|n
ad=int32(*_u8(a,uint32(b)+6))
D=8
o=ad<<(uint(D)%32)
p=int32(*_u8(a,uint32(b)+7))
q=C|(o|p)
ae=int32(*_u8(a,uint32(b)+1))
r=ae<<(uint(A)%32)
af=int32(*_u8(a,uint32(b)))
s=af<<(uint(B)%32)
E=r|s
ag=int32(*_u8(a,uint32(b)+2))
t=ag<<(uint(D)%32)
u=int32(*_u8(a,uint32(b)+3))
d=E|(t|u)
if uint32(q)<uint32(d){goto m
}
n:if j==0{goto c
}
if uint32(z)<uint32(d){goto c
}
Fn30746(m,l1,8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c:aj= *_i32(a,uint32(l1)+172)
if aj==0{goto b
}
F= *_i32(a,uint32(l1)+180)
v=q-d
if uint32(v)<=uint32(F){goto o
}
p:Fn30746(m,l1,16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
q:H=v+1
if E!=0{goto r
}
if C!=0{goto s
}
t:if H==0{goto b
}
e=d
L=r+s+t+u+(p^ -1)-o-l-n
u:aq=int32(*_u8(a,uint32(i+int32(uint32(e)>>3)&8191)))
if aq<<(uint(e&7)%32)&128!=0{goto v
}
d:N=1
O=L+N
if O!=0{e=e+N
L=O
goto u
}
b:P=j+1
if P!=h{b=b+12
z=q
j=P
goto l
}
j:return 0
e:Fn30746(m,l1,8)
a=m.M
R=m.ExcPending
if R==0{goto f
}
a:return 0
g:Fn30746(m,l1,8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto h
i:Fn30746(m,l1,8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto k
m:Fn30746(m,l1,8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto n
o:G=8
if uint32(int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(k,G))<uint32(F-v){goto q
}
goto p
r:if H==0{goto b
}
c=d
I=r+s+t+u+(p^ -1)-o-l-n
w:al=int32(*_u8(a,uint32(i+int32(uint32(c)>>19))))
if al<<(uint(int32(uint32(c)>>16)&7)%32)&128==0{goto x
}
y:an=int32(*_u8(a,uint32(i+int32(uint32(c)>>3)&8191)))
if an<<(uint(c&7)%32)&128==0{goto z
}
A:J=1
K=I+J
if K!=0{c=c+J
I=K
goto w
}
goto b
x:Fn30746(m,l1,8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto y
z:Fn30746(m,l1,8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto A
s:Fn30746(m,l1,8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto t
v:Fn30746(m,l1,8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
goto d
}
func Fn32041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,H,p,c,I,q,g,J,d,r,h,s,K,L int32
var t,u,v,b,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,w,i,x,j,ad,ae,y,z,k,af,ag,ah int32
var ai,A,aj,ak,al,am,an,l,ao,ap,aq,ar,as,e,at,au int32
var B,n,f,C,av,o,aw,ax,ay,az int32
var D,aA int64
var aB,aC float64
_,_,_,_,_,_,_,_,_,_,_,_=K,N,P,R,T,V,X,Z,ab,ad,ah,aq
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
m.G0=G-32
if l0==l1{goto d
}
Fn32040(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=p
switch p{case 0:goto g
case 1:goto h
case 2,5:goto i
case 3:goto j
case 4:goto k
case 6:goto l
default:}
b:an= *_i32(a,uint32(l1)+20)
if an!=0{goto m
}
n:as= *_i32(a,uint32(l1)+16)
if as==0{goto d
}
e=Fn34278(m,4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if e==0{goto c
}
au= *_i32(a,uint32(l1)+16)
B= *_i32(a,uint32(au))
if B!=0{goto o
}
n=9844351
p:f=Fn37997(m,n)
a=m.M
C=0
*_i32(a,uint32(e))=C
if f==C{goto c
}
Fn33742(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
o=Fn34278(m,f+1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(e))=o
if o==0{goto c
}
if f!=0{goto q
}
r:ax= *_i32(a,uint32(e))
ay=0
*_u8(a,uint32(ax+f))=uint8(ay)
c: *_i32(a,uint32(l0)+16)=e
d:az=m.G0
m.G0=az+32
return l0
f:base.Wasm_trap_unreachable()
for{}
a:return 0
l:A= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(A))
ak= *_i32(a,uint32(aj)+12)
al=m.T0[ak].(func(*base.Module,int32)int32)(m,A)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+8)=al
goto b
g:aC= *_f64(a,uint32(l1)+8)
*_f64(a,uint32(l0)+8)=aC
goto b
i:aA= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=aA
goto b
h:aB= *_f64(a,uint32(l1)+8)
*_f64(a,uint32(l0)+8)=aB
goto b
j:k=Fn34278(m,64)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if k!=0{goto s
}
t: *_i32(a,uint32(l0)+8)=k
goto b
k:c= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=c
I= *_i32(a,uint32(l1)+8)
D=base.I64_extend_i32_u(c)*96
if base.I32_wrap_i64(int64(uint64(D)>>32))!=0{goto u
}
q=base.I32_wrap_i64(D)|8
v:g=Fn34278(m,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if g==0{goto w
}
*_i32(a,uint32(g)+4)=c
d=g+8
if c==0{goto e
}
r=c&7
if r!=0{goto x
}
v=d
y:if 7<=uint32((c-1)&134217727){goto z
}
A:if c<=0{goto e
}
i=d
x=c
j=I
B:ad=Fn32041(m,i,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=96
z=x-1
if z!=0{i=i+y
x=z
j=j+y
goto B
}
e: *_i32(a,uint32(l0)+8)=d
goto b
u:q= -1
goto v
w: *_i32(a,uint32(l0)+8)=0
goto b
x:h=d
s=r
C:K=Fn32037(m,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=h+96
u=s-1
if u!=0{h=t
s=u
goto C
}
v=t
goto y
z:b=v
D:N=Fn32037(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn32037(m,b+96)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn32037(m,b+192)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn32037(m,b+288)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn32037(m,b+384)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn32037(m,b+480)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn32037(m,b+576)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn32037(m,b+672)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
w=b+768
if w!=d+c*96{b=w
goto D
}
goto A
s:ag= *_i32(a,uint32(l1)+8)
ah=Fn35514(m,k,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto t
m:l=Fn34278(m,64)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if l!=0{goto E
}
F: *_i32(a,uint32(l0)+20)=l
goto n
E:ap= *_i32(a,uint32(l1)+20)
aq=Fn32395(m,l,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto F
o:n=B
goto p
q:base.MemoryCopy(m,o,n,f)
goto r
}
func Fn32831(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,v,b,w,x,y,e,z,h,l,n,A,o,B,p,C int32
var c,D,i,E,f,q,r,F,G,H,I,J,s,K,d,L int32
var j,N,g,t,u,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am int64
_,_,_,_,_,_,_=T,V,X,Z,ab,ad,af
k=0
v=m.G0
b=v-528
m.G0=b
w= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+460)=6
*_i32(a,uint32(b)+456)=25863304
x=2
*_u16(a,uint32(b)+204)=uint16(x)
*_i32(a,uint32(b)+200)=26254004
ah= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+64)=ah
Fn35561(m,b+200,b- -64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if w&1!=0{goto b
}
e=25863340
c:z=int32(*_u16(a,uint32(e)))
if z==0{goto d
}
h=e+2
l=k
e:n=l+1
A=int32(*_u16(a,uint32(h)))
if A!=0{h=h+2
l=n
goto e
}
o=n
f: *_i32(a,uint32(b)+460)=o
*_i32(a,uint32(b)+456)=e
ai= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+56)=ai
Fn35504(m,b+264,b+200,b+56)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
p= *_i32(a,uint32(l1)+4)
if p!=0{goto g
}
*_i32(a,uint32(b)+460)=4
*_i32(a,uint32(b)+456)=25863344
G=2
*_u16(a,uint32(b)+140)=uint16(G)
*_i32(a,uint32(b)+136)=26254004
aj= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+40)=aj
Fn35561(m,b+136,b+40)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
h:Fn35501(m,b+328,b+264,b+136)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+460)=1
*_i32(a,uint32(b)+456)=25863354
ak= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+32)=ak
Fn35504(m,b+392,b+328,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s= *_i32(a,uint32(l1)+8)
if s!=0{goto i
}
*_i32(a,uint32(b)+460)=4
*_i32(a,uint32(b)+456)=25863344
P=2
*_u16(a,uint32(b)+76)=uint16(P)
*_i32(a,uint32(b)+72)=26254004
al= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+16)=al
Fn35561(m,b+72,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j:Fn35501(m,b+456,b+392,b+72)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+524)=1
*_i32(a,uint32(b)+520)=25863358
am= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+8)=am
Fn35504(m,l0,b+456,b+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,b+456)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn35521(m,b+72)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn35521(m,b+392)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn35521(m,b+328)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,b+136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn35521(m,b+264)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,b+200)
a=m.M
ag=m.ExcPending
if ag==0{m.G0=b+528
return
}
a:return
b:e=25863318
goto c
d:o=k
goto f
g:C= *_i32(a,uint32(p)+32)
*_i32(a,uint32(b)+456)=C
c=b+136
D=8
*_u16(a,uint32(c)+4)=uint16(D)
*_i32(a,uint32(c))=26254004
i= *_i32(a,uint32(b+456))
if i==0{goto k
}
f=Fn35766(m,i)
a=m.M
q=int32(*_u16(a,uint32(c)+4))
if f<=1023{goto l
}
*_i32(a,uint32(c)+8)=f
r=q| -32
m: *_i32(a,uint32(c)+16)=i
*_u16(a,uint32(c)+4)=uint16(r)
*_i32(a,uint32(c)+12)=f+1
n:F= *_i32(a,uint32(b)+456)
*_i32(a,uint32(b)+52)=F
goto h
k:E=2
*_u16(a,uint32(c)+4)=uint16(E)
goto n
l:r=q&31|f<<5
goto m
i:K= *_i32(a,uint32(s)+32)
*_i32(a,uint32(b)+456)=K
d=b+72
L=8
*_u16(a,uint32(d)+4)=uint16(L)
*_i32(a,uint32(d))=26254004
j= *_i32(a,uint32(b+456))
if j==0{goto o
}
g=Fn35766(m,j)
a=m.M
t=int32(*_u16(a,uint32(d)+4))
if g<=1023{goto p
}
*_i32(a,uint32(d)+8)=g
u=t| -32
q: *_i32(a,uint32(d)+16)=j
*_u16(a,uint32(d)+4)=uint16(u)
*_i32(a,uint32(d)+12)=g+1
r:O= *_i32(a,uint32(b)+456)
*_i32(a,uint32(b)+28)=O
goto j
o:N=2
*_u16(a,uint32(d)+4)=uint16(N)
goto r
p:u=t&31|g<<5
goto q
}
func Fn32968(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var C,am,D,q,an,E,ao,F,G,e,r,H,s,I,g,ap int32
var t,J,c,h,K,aq,ar,L,N,u,as int32
var O,d,i,P,j,v,Q,w,R,S,T,k,x,U,y,V int64
var W,b,X,l,z,Y,Z,at,aa,n,ab,ac,ad,ae,af,A int64
var au,B,ag,o,ah,ai,av int64
var p,aj,f,ak,al float64
_=ao
C= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(C))
O= *_i64(a,uint32(am))
D= *_i32(a,uint32(l0)+72)
if 2<=uint32(D){goto f
}
n=O
g:ab=0
p=base.F64_add(base.F64_mul(l1,base.F64_convert_i64_s(n)),float64(0.5))
if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(p)&9223372036854775807))==0{goto h
}
ae=ab
i:if base.B2i32(9218868437227405312<uint64(base.I64_reinterpret_f64(float64(1.8014398509481984e+16))&9223372036854775807))==0{goto j
}
af=ab
k:e= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(l0)+72)
if r==0{goto l
}
H=0
s=e
A=af
I=H
g=H
m:ap= *_i32(a,uint32(s))
au= *_i64(a,uint32(ap))
B=base.I64_rem_s(au*ae,n)
ag=n-B
if ag<B{goto n
}
o=B
o:if A<=o{ah=A
t=I
goto b
}
if o!=0{ah=o
t=g
goto b
}
c=g
c:h=c+1
if uint32(h)<uint32(r){goto p
}
if e!=0{u=c
goto a
}
return 0
f:d=O
q=1
q:an= *_i32(a,uint32(C+q<<2))
i= *_i64(a,uint32(an))
if base.I32_wrap_i64(i|d)&1!=0{goto r
}
j=d
v=i
Q=0
s:w=1
R=Q+w
S=v>>(uint(w)%64)
T=j>>(uint(w)%64)
if(j|v)&2==0{j=T
v=S
Q=R
goto s
}
k=T
x=S
U=R
E=base.B2i32(j&2==0)
t:if E!=0{goto u
}
y=0-x
v:if y!=0{goto w
}
Z=k
x:at=base.I64_div_s(d,Z<<(uint(U)%64))
aa=at*i
F=q+1
if F!=D{d=aa
q=F
goto q
}
n=aa
goto g
r:P=0
k=d
x=i
U=P
E=base.B2i32(d&1==P)
goto t
u:y=k
goto v
w:V=k
W=x
b=y
d:X=1
if b&X==0{b=b>>(uint(X)%64)
goto d
}
ao=base.B2i32(0<b)
if 0<b{goto y
}
l=V
z:if 0<b{goto A
}
z=0-b
B:Y=l-z
if Y!=0{V=l
W=z
b=Y
goto d
}
Z=l
goto x
y:l=b
goto z
A:z=W
goto B
h:aj=float64(-1.8014398509481984e+16)
if base.F64_lt(p,aj)!=0{f=aj
goto e
}
if base.F64_gt(p,float64(1.8014398509481984e+16))==0{f=p
goto e
}
f=float64(1.8014398509481984e+16)
e:G=base.F64_lt(f,float64(0))
if G!=0{goto C
}
ak=f
D:ac=base.I64_trunc_sat_f64_s(base.F64_floor(ak))
if G!=0{goto E
}
ad=ac
F:ae=ad
goto i
C:ak=base.F64_neg(f)
goto D
E:ad=0-ac
goto F
j:af=18014398509481984
goto k
l:c=0
goto c
G:c=t
goto c
b:J=g+1
if r!=J{s=s+4
A=ah
I=t
g=J
goto m
}
goto G
n:o=ag
goto o
a:as= *_i32(a,uint32(e+u<<2))
return as
p:K=2
aq= *_i32(a,uint32(e+h<<(uint(K)%32)))
ai= *_i64(a,uint32(aq))
ar= *_i32(a,uint32(e+c<<(uint(K)%32)))
av= *_i64(a,uint32(ar))
if ai!=av{u=c
goto a
}
al=base.F64_mul(l1,base.F64_convert_i64_s(ai))
if base.F64_ge(al,float64(2))!=0{goto H
}
L=c
I:if base.F64_lt(al,float64(0.5))!=0{goto J
}
N=L
K:u=N
goto a
H:L=h
goto I
J:N=h
goto K
}
func Fn34006(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,K,L,N,b,v,O,P,Q,g,w,R,S,d,T,x int32
var y,U,z,c,A,h,i,j,k,e,l,V,W,X,Y,f int32
var n,B,C,Z,D,aa,o,ab,p,ac,ad,ae,af,ag,ah,ai int32
var aj,q,ak,al,am,an,ao,ap,aq,ar,E,F,r,s,t,as int32
var G,H,at,I,J,au,av,aw,ax int32
_,_,_,_,_=ah,ak,an,aq,aw
u=0
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
b=N-144
m.G0=b
v=int32(*_u16(a,uint32(l1)+4))
if v&1!=0{goto h
}
Q= *_i32(a,uint32(l1)+8)
g=base.I32_extend16_s(v)
if g<0{goto i
}
w=g>>5
j:if w==0{goto b
}
R=g&30
*_u16(a,uint32(l1)+4)=uint16(R)
b:S=2
*_u16(a,uint32(b)+80)=uint16(S)
*_i32(a,uint32(b)+76)=26254004
d= *_i32(a,uint32(l0)+72)
T=int32(*_u8(a,uint32(l0)+76))
if T==0{goto k
}
if 0<=d{goto l
}
x=d
m:y=1
Fn35840(m,l1,64,y,l2,b+76)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
z=x+1
if z!=0{x=z
goto m
}
c=y
c:A= *_i32(a,uint32(l0)+16)
h=int32(*_i16(a,uint32(l0)+12))
if h<0{goto n
}
i=h>>5
o:if 0<i{goto p
}
t=i
q:as=int32(*_u8(a,uint32(l0)+76))
if as==0{goto d
}
if c<=t{goto d
}
G=c-t
if 0<G{goto r
}
e:Fn35840(m,l1,124,1,l2,b+76)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d:Fn35840(m,l1,-1,1,l2,b+76)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn35521(m,b+76)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
m.G0=b+144
return l1
g:base.Wasm_trap_unreachable()
for{}
h:O=int32(*_u8(a,uint32(l1)+4))
if O&1!=0{goto s
}
t:goto b
s:P=2
*_u16(a,uint32(l1)+4)=uint16(P)
goto t
i:w=Q
goto j
k:c=d
goto c
l:c=d
goto c
a:return 0
n:i=A
goto o
p:j=h
k=A
e=u
l=u
u:V=int32(*_u8(a,uint32(l0)+76))
if V==0{f=j
n=k
goto f
}
if c!=e{f=j
n=k
goto f
}
Fn35840(m,l1,124,1,l2,b+76)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+16)
Y=int32(*_u16(a,uint32(l0)+12))
f=Y
n=X
f:B=base.I32_extend16_s(f)
if B<0{goto v
}
C=B>>5
w:if uint32(e)<uint32(C){goto x
}
o=65535
y:ab= *_i32(a,uint32(l0)+80)
p=Fn33997(m,ab,o)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if p==0{goto z
}
*_i32(a,uint32(b)+12)=26254004
ae=2
*_u16(a,uint32(b)+16)=uint16(ae)
af= *_i32(a,uint32(p))
ag= *_i32(a,uint32(af)+12)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,p,b+12,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=32
*_u16(a,uint32(b)+142)=uint16(aj)
q=0
ak=Fn35518(m,b+12,q,q,b+142,q,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=32
*_u16(a,uint32(b)+142)=uint16(am)
an=Fn35502(m,b+12,b+142,0,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn35841(m,l1,b+12,l2,b+76)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn35521(m,b+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
A:E=e+1
F= *_i32(a,uint32(l0)+16)
r=int32(*_i16(a,uint32(l0)+12))
if r<0{goto B
}
s=r>>5
C:if E<s{j=r
k=F
e=E
l=l+2
goto u
}
t=s
goto q
v:C=n
goto w
x:Z= *_i32(a,uint32(l0)+24)
if f&2!=0{goto D
}
D=Z
E:aa=int32(*_u16(a,uint32(D+l)))
o=aa
goto y
D:D=l0+14
goto E
z:Fn35840(m,l1,o,0,l2,b+76)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto A
B:s=F
goto C
r:H=G+1
F:Fn35840(m,l1,64,1,l2,b+76)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I=1
J=H-I
if uint32(I)<uint32(J){H=J
goto F
}
goto e
goto e
}
func Fn34560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,N,x,y,O,i,at,au,av,P,Q,R,S,z,T,U int32
var V,j,A,B,C,D,E,k,W,f,X,d,l,Y,Z,aw int32
var ax,g,aa,F,r,ab,e,ay,az,s,aA,ac,aB,ad,ae,G int32
var af,ag,aC,H,ah,ai,aD,aj,aE,ak,aF,al,am,an,p,h int32
var q,n,b,o,c,aG,aH,ao,ap,aq,I,aI,aJ,ar,t,as int32
var u,aK,aL,v,J,K,w int32
_=at
L=0
N=int32(*_u16(a,uint32(l0)+4))
if l2!=0{goto i
}
x=L
j:y=x+2
O=int32(*_u16(a,uint32(l1+x)))
if O==0{goto k
}
if uint32(O)<uint32(N){x=y
goto j
}
k:i=l1+y-2
if l3==0{goto d
}
if y==2{goto d
}
at=Fn34550(m,l3,l1,i,l4)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
d:av= *_i32(a,uint32(l4))
if 0<av{goto l
}
P=0
Q=int32(*_u16(a,uint32(i)))
if Q==P{U=i
goto m
}
R=i
S=Q
n:if S==0{goto o
}
z=R+2
T=int32(*_u16(a,uint32(z)))
if T!=P{R=z
S=T
goto n
}
U=z
m:V=U
p:j=V
A=i
q:B=A
C=0
D=A
E=L
e:k=B
W=C
r:if j==k{w=k
goto c
}
f=k
X=W
s:d=int32(*_u16(a,uint32(f)))
if uint32(d)<uint32(N){F=X
goto f
}
l= *_i32(a,uint32(l0)+32)
Y= *_i32(a,uint32(l)+4)
Z=1
aw= *_i32(a,uint32(l))
ax=int32(*_u16(a,uint32(aw+int32(uint32(d)>>5)&2046)))
g=int32(*_u16(a,uint32(Y+d&63<<(uint(Z)%32)+ax<<(uint(Z)%32))))
if g&65023==64512{F=g
goto f
}
aa=int32(*_u16(a,uint32(l0)+10))
if uint32(aa)<=uint32(g){goto t
}
F=g
f:h=f+2
q=d
n=F
a:if h!=j{f=h
X=n
goto s
}
b=h
o=q
c=n
g:if b!=k{goto u
}
if uint32(o)<65536{goto v
}
ao=4
w:ap=b+ao
if l3!=0{I=ap
goto h
}
t=ap
as=E
u=D
x:aK=int32(*_u16(a,uint32(l0)+10))
if uint32(aK)<=uint32(c){goto y
}
z:if 64511<uint32(c){goto A
}
v=0
B:J=v&255
if uint32(J)<2{goto C
}
K=u
D:if J==0{B=t
C=c
D=K
E=v
goto e
}
if uint32(as&255)<=uint32(J){B=t
C=c
D=K
E=v
goto e
}
w=u
c:return w
i:j=l2
A=l1
goto q
b:return 0
l:return i
o:V=0
goto p
E:if uint32(o)<65536{goto F
}
ar=4
G:t=b+ar
as=0
u=b
goto x
t:if d&64512!=55296{b=f
o=d
c=g
goto g
}
r=f+2
if r==j{h=r
q=d
n=g
goto a
}
ab=int32(*_u16(a,uint32(r)))
if ab&64512!=56320{h=r
q=d
n=g
goto a
}
e=d<<10+ab-56613888
ay= *_i32(a,uint32(l)+16)
if ay<=e{goto H
}
s= *_i32(a,uint32(l))
aA=int32(*_u8(a,uint32(l)+22))
if aA!=0{goto I
}
ac=2040
J:aB=int32(*_u16(a,uint32(s+e>>14<<1+ac)))
ad=int32(*_i16(a,uint32(s+int32(uint32(e)>>8)&62+aB<<1)))
ae=ad&65535
G=int32(uint32(e)>>4)
af=G&31
if 0<=ad{goto K
}
H=1
ah=2
ai=s+ae&32767<<(uint(H)%32)+G&24<<(uint(H)%32)+int32(uint32(af)>>(uint(ah)%32))&6
aD=int32(*_u16(a,uint32(ai)))
aj=G&7<<(uint(H)%32)
aE=int32(*_u16(a,uint32(ai+aj)+2))
ak=aD<<(uint(aj+ah)%32)&196608|aE
L:aF=int32(*_u16(a,uint32(l0)+10))
al=ak+e&15
am=aF
M:an=f+4
p=int32(*_u16(a,uint32(Y+al<<1)))
if p&65023==64512{h=an
q=e
n=p
goto a
}
if uint32(am)<=uint32(p){b=f
o=e
c=p
goto g
}
h=an
q=e
n=p
goto a
H:az= *_i32(a,uint32(l)+12)
al=az-2
am=aa
goto M
I:ac=128
goto J
K:ag=1
aC=int32(*_u16(a,uint32(s+af<<(uint(ag)%32)+ae<<(uint(ag)%32))))
ak=aC
goto L
h:aI=Fn34562(m,l0,o,c,l3,l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI!=0{k=I
W=c
goto r
}
w=I
goto c
N:if uint32(o)<65536{goto O
}
aq=4
P:I=b+aq
goto h
u:if l3!=0{goto Q
}
if j!=b{goto E
}
return b
Q:aG=Fn34550(m,l3,k,b,l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if j==b{goto R
}
if aG!=0{goto N
}
return b
R:return b
v:ao=2
goto w
O:aq=2
goto P
F:ar=2
goto G
y:aL=int32(*_u16(a,uint32(l0)+30))
if uint32(c)<uint32(aL){w=u
goto c
}
goto z
A:v=int32(uint32(c)>>1)
goto B
C:K=t
goto D
}
func Fn34935(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh int32
b= *_i32(a,uint32(l1))
if b<=0{goto b
}
c:return
b:Fn35848(m,26053112,0,22637,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+4)
m.T0[e].(func(*base.Module,int32,int32))(m,d,9)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
m.T0[h].(func(*base.Module,int32,int32))(m,g,10)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+4)
m.T0[k].(func(*base.Module,int32,int32))(m,j,14)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+4)
m.T0[o].(func(*base.Module,int32,int32))(m,n,28)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l0)+4)
m.T0[r].(func(*base.Module,int32,int32))(m,q,32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+4)
m.T0[u].(func(*base.Module,int32,int32))(m,t,133)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
m.T0[x].(func(*base.Module,int32,int32))(m,w,134)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+4)
m.T0[A].(func(*base.Module,int32,int32))(m,z,127)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+4)
m.T0[D].(func(*base.Module,int32,int32))(m,C,8202)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
m.T0[G].(func(*base.Module,int32,int32))(m,F,8208)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l0)+4)
m.T0[J].(func(*base.Module,int32,int32))(m,I,8298)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(l0)+4)
m.T0[N].(func(*base.Module,int32,int32))(m,L,8304)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
m.T0[Q].(func(*base.Module,int32,int32))(m,P,65279)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l0)+4)
m.T0[T].(func(*base.Module,int32,int32))(m,S,65280)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(l0)+4)
m.T0[W].(func(*base.Module,int32,int32))(m,V,160)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+4)
m.T0[Z].(func(*base.Module,int32,int32))(m,Y,161)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(l0)+4)
m.T0[ac].(func(*base.Module,int32,int32))(m,ab,8199)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(l0)+4)
m.T0[af].(func(*base.Module,int32,int32))(m,ae,8200)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(l0)+4)
m.T0[ai].(func(*base.Module,int32,int32))(m,ah,8239)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(l0)+4)
m.T0[al].(func(*base.Module,int32,int32))(m,ak,8240)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+4)
m.T0[ao].(func(*base.Module,int32,int32))(m,an,97)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l0)+4)
m.T0[ar].(func(*base.Module,int32,int32))(m,aq,123)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(l0)+4)
m.T0[au].(func(*base.Module,int32,int32))(m,at,65)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(l0)+4)
m.T0[ax].(func(*base.Module,int32,int32))(m,aw,91)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l0)+4)
m.T0[aA].(func(*base.Module,int32,int32))(m,az,65345)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(l0)+4)
m.T0[aD].(func(*base.Module,int32,int32))(m,aC,65371)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(l0)+4)
m.T0[aG].(func(*base.Module,int32,int32))(m,aF,65313)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(l0)+4)
m.T0[aJ].(func(*base.Module,int32,int32))(m,aI,65339)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(l0)+4)
m.T0[aM].(func(*base.Module,int32,int32))(m,aL,103)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(l0)+4)
m.T0[aP].(func(*base.Module,int32,int32))(m,aO,71)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(l0)+4)
m.T0[aS].(func(*base.Module,int32,int32))(m,aR,65351)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(l0)+4)
m.T0[aV].(func(*base.Module,int32,int32))(m,aU,65319)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(l0)+4)
m.T0[aY].(func(*base.Module,int32,int32))(m,aX,8288)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(l0)+4)
m.T0[a1].(func(*base.Module,int32,int32))(m,a0,65520)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(l0)+4)
m.T0[a4].(func(*base.Module,int32,int32))(m,a3,65532)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(l0)+4)
m.T0[a7].(func(*base.Module,int32,int32))(m,a6,917504)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(l0)+4)
m.T0[ba].(func(*base.Module,int32,int32))(m,a9,921600)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(l0)+4)
m.T0[bd].(func(*base.Module,int32,int32))(m,bc,847)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(l0)+4)
m.T0[bg].(func(*base.Module,int32,int32))(m,bf,848)
a=m.M
bh=m.ExcPending
if bh==0{goto c
}
a:return
}
func Fn34996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,o,p,b,t,T,u,v,c,U,w,j,x,y,V,q int32
var r,d,z,W,A,B,e,X,C,k,D,E,F,G,Y,h int32
var H,f,Z,aa,I,l,J,K,L,N,O,i,P,g,ab,ac int32
var Q,n,R,S,ad int32
switch l2{case 0:goto f
case 1:goto g
case 2:goto h
default:}
a:ad= *_i32(a,uint32(l0)+8)
return ad
h:L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=L
if 0<=l1{goto a
}
N= *_i32(a,uint32(l0)+20)
O= *_i32(a,uint32(l0)+12)
i=L
P=1-l1
i:if i<=O{goto a
}
g=i-1
*_i32(a,uint32(l0)+8)=g
if g<=O{n=g
goto b
}
ab=int32(*_u16(a,uint32(N+g<<1)))
if ab&-1024!=56320{n=g
goto b
}
ac=int32(*_u16(a,uint32(N+i<<1-4)))
if ac&64512!=55296{n=g
goto b
}
Q=i-2
*_i32(a,uint32(l0)+8)=Q
n=Q
b:R=1
S=P-R
if R<S{i=n
P=S
goto i
}
goto a
g:if 0<l1{goto j
}
if 0<=l1{goto a
}
F= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(l0)+8)
h=Y
H=1-l1
k:if h<=G{goto a
}
f=h-1
*_i32(a,uint32(l0)+8)=f
if f<=G{l=f
goto c
}
Z=int32(*_u16(a,uint32(F+f<<1)))
if Z&-1024!=56320{l=f
goto c
}
aa=int32(*_u16(a,uint32(F+h<<1-4)))
if aa&64512!=55296{l=f
goto c
}
I=h-2
*_i32(a,uint32(l0)+8)=I
l=I
c:J=1
K=H-J
if J<K{h=l
H=K
goto k
}
goto a
f:s= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=s
if l1<=0{goto a
}
o= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(l0)+16)
b=s
t=l1+1
l:if b<p{goto m
}
if 0<=p{goto a
}
u=int32(*_u16(a,uint32(o+b<<1)))
if u==0{goto a
}
v=u
n:c=b+1
*_i32(a,uint32(l0)+8)=c
if v&64512!=55296{j=c
goto d
}
if c==p{j=c
goto d
}
U=int32(*_u16(a,uint32(o+c<<1)))
if U&64512!=56320{j=c
goto d
}
w=b+2
*_i32(a,uint32(l0)+8)=w
j=w
d:x=1
y=t-x
if x<y{b=j
t=y
goto l
}
goto a
m:T=int32(*_u16(a,uint32(o+b<<1)))
v=T
goto n
j:V= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+16)
d=V
z=l1+1
o:if d<r{goto p
}
if 0<=r{goto a
}
A=int32(*_u16(a,uint32(q+d<<1)))
if A==0{goto a
}
B=A
q:e=d+1
*_i32(a,uint32(l0)+8)=e
if B&64512!=55296{k=e
goto e
}
if e==r{k=e
goto e
}
X=int32(*_u16(a,uint32(q+e<<1)))
if X&64512!=56320{k=e
goto e
}
C=d+2
*_i32(a,uint32(l0)+8)=C
k=C
e:D=1
E=z-D
if D<E{d=k
z=E
goto o
}
goto a
p:W=int32(*_u16(a,uint32(q+d<<1)))
B=W
goto q
}
func Fn35104(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,t,b,k,aQ,u,v,ag,C,h,D,E,F,G,aR,H int32
var I,w,J,K,L,N,O,aS,P,Q,R,x,S,T,U,V int32
var W,l,y,e,ah,ai,X,aj,Y,aT,Z,ak,al,am,an,ao int32
var ap,c,aq,d,aU,ar,aV,as,aW,at,aX,au,aY,av,aZ,aw int32
var a0,ax,a1,z,ay,az,aa,a2,aA,aB,aC,g,ab,f,n,i int32
var A,o,aD,aE,j,aF,aG,aH,a3,ac,aI,a4,a5,p,ad,aJ int32
var a6,q,ae,aK,a7,r,af,aL,a8,aM,aN,a9,ba,bb,aO,aP int32
var s,bc int32
B= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
if uint32(B)<uint32(t){goto j
}
k:return
j:b= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(k)+52)
if aQ==1{goto l
}
aa=k
m:a2= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(aa)+56)
if aA==0{goto n
}
*_i32(a,uint32(aa)+56)=0
aB=0
aC=1
o:g=a2
ab=aC
f=B
n=aA
i=aB
d:if ab==0{goto p
}
if uint32(t)<=uint32(f){goto q
}
aD=int32(*_u16(a,uint32(f)))
if aD&64512!=56320{aM=f
aN=n
goto e
}
aE=f
j=n<<10+aD-56613888
aF=f+2
r:aG=int32(uint32(j)>>8)
aH=int32(uint32(j)>>16)&31
if uint32(g)<uint32(b){goto s
}
ac= *_i32(a,uint32(l0)+4)
aI=int32(*_i8(a,uint32(ac)+63))
a4=aI+1
*_u8(a,uint32(ac)+63)=uint8(a4)
a5=0
*_u8(a,uint32(ac+aI+76))=uint8(a5)
*_i32(a,uint32(l1))=15
p=g
t:if uint32(b)<=uint32(p){goto u
}
*_u8(a,uint32(p))=uint8(aH)
q=p+1
v:if uint32(b)<=uint32(q){goto w
}
*_u8(a,uint32(q))=uint8(aG)
r=q+1
x:if uint32(b)<=uint32(r){goto y
}
*_u8(a,uint32(r))=uint8(j)
aO=r+1
z:g=aO
ab=0
f=aE
n=j
i=aF
goto d
l:u=26237428
v=4
ag=l0+16
C=l0+24
h= *_i32(a,uint32(ag))
if C==0{goto f
}
D= *_i32(a,uint32(C))
if D==0{goto f
}
if uint32(h)<uint32(b){goto A
}
T=u
U=h
V=v
W=D
g: *_i32(a,uint32(C))=W
l=T
y=U
e=V
b: *_i32(a,uint32(ag))=y
if 0<e{goto B
}
C:az= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(az)+52)=0
aa=az
goto m
A:K=u
L=v
N=h
O=D
D:aS=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(N))=uint8(aS)
*_i32(a,uint32(O))= -1
P=1
Q=L-P
R=O+4
x=N+P
S=K+P
if uint32(L)<2{T=S
U=x
V=Q
W=R
goto g
}
if uint32(x)<uint32(b){K=S
L=Q
N=x
O=R
goto D
}
T=S
U=x
V=Q
W=R
goto g
f:if uint32(b)<=uint32(h){goto E
}
E=u
F=v
G=h
F:aR=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(G))=uint8(aR)
H=1
I=F-H
w=G+H
J=E+H
if uint32(F)<2{l=J
y=w
e=I
goto b
}
if uint32(w)<uint32(b){E=J
F=I
G=w
goto F
}
l=J
y=w
e=I
goto b
E:l=u
y=h
e=v
goto b
B:if k==0{goto h
}
*_u8(a,uint32(k)+63)=uint8(e)
ah=k+76
ai=e&7
if ai==0{goto G
}
X=l
aj=ai
Y=ah
H:aT=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(Y))=uint8(aT)
Z=1
ak=Y+Z
al=X+Z
am=aj-Z
if am!=0{X=al
aj=am
Y=ak
goto H
}
an=al
ao=ak
ap=e& -8
I:if uint32(e)<8{goto h
}
c=an
aq=ap+8
d=ao
J:aU=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(aU)
ar=1
aV=int32(*_u8(a,uint32(c+ar)))
*_u8(a,uint32(d+ar))=uint8(aV)
as=2
aW=int32(*_u8(a,uint32(c+as)))
*_u8(a,uint32(d+as))=uint8(aW)
at=3
aX=int32(*_u8(a,uint32(c+at)))
*_u8(a,uint32(d+at))=uint8(aX)
au=4
aY=int32(*_u8(a,uint32(c+au)))
*_u8(a,uint32(d+au))=uint8(aY)
av=5
aZ=int32(*_u8(a,uint32(c+av)))
*_u8(a,uint32(d+av))=uint8(aZ)
aw=6
a0=int32(*_u8(a,uint32(c+aw)))
*_u8(a,uint32(d+aw))=uint8(a0)
ax=7
a1=int32(*_u8(a,uint32(c+ax)))
*_u8(a,uint32(d+ax))=uint8(a1)
z=8
ay=aq-z
if z<ay{c=c+z
aq=ay
d=d+z
goto J
}
h: *_i32(a,uint32(l1))=15
goto C
G:an=l
ao=ah
ap=e
goto I
n:aB=B
aC=0
goto o
a:if uint32(t)<=uint32(s){goto c
}
if uint32(g)<uint32(b){goto c
}
bc= *_i32(a,uint32(l1))
if 0<bc{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+8)=s
*_i32(a,uint32(l0)+16)=g
goto k
K: *_i32(a,uint32(l1))=12
s=aP
goto a
i:goto K
q:ba= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ba)+56)=n
bb=int32(*_u8(a,uint32(l0)+2))
if bb!=0{aP=f
goto i
}
s=f
goto a
e:a9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(a9)+56)=aN
aP=aM
goto i
p:if uint32(t)<=uint32(i){goto L
}
if uint32(b)<=uint32(g){goto M
}
A=i+2
o=int32(*_u16(a,uint32(i)))
if o&63488!=55296{aE=A
j=o
aF=A
goto r
}
if o&56320!=55296{aM=A
aN=o
goto e
}
ab=1
f=A
n=o
goto d
L:s=i
goto a
M:s=i
goto a
s:a3=0
*_u8(a,uint32(g))=uint8(a3)
p=g+1
goto t
u:ad= *_i32(a,uint32(l0)+4)
aJ=int32(*_i8(a,uint32(ad)+63))
a6=aJ+1
*_u8(a,uint32(ad)+63)=uint8(a6)
*_u8(a,uint32(ad+aJ+76))=uint8(aH)
*_i32(a,uint32(l1))=15
q=p
goto v
w:ae= *_i32(a,uint32(l0)+4)
aK=int32(*_i8(a,uint32(ae)+63))
a7=aK+1
*_u8(a,uint32(ae)+63)=uint8(a7)
*_u8(a,uint32(ae+aK+76))=uint8(aG)
*_i32(a,uint32(l1))=15
r=q
goto x
y:af= *_i32(a,uint32(l0)+4)
aL=int32(*_i8(a,uint32(af)+63))
a8=aL+1
*_u8(a,uint32(af)+63)=uint8(a8)
*_u8(a,uint32(af+aL+76))=uint8(j)
*_i32(a,uint32(l1))=15
aO=r
goto z
}
func Fn35109(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,t,b,k,aQ,u,v,ag,C,h,D,E,F,G,aR,H int32
var I,w,J,K,L,N,O,aS,P,Q,R,x,S,T,U,V int32
var W,l,y,e,ah,ai,X,aj,Y,aT,Z,ak,al,am,an,ao int32
var ap,c,aq,d,aU,ar,aV,as,aW,at,aX,au,aY,av,aZ,aw int32
var a0,ax,a1,z,ay,az,aa,a2,aA,aB,aC,ab,g,f,n,i int32
var A,o,aD,aE,j,aF,aG,aH,ac,aI,a3,p,ad,aJ,a4,q int32
var ae,aK,a5,r,af,aL,a6,a7,a8,aM,aN,a9,ba,bb,aO,aP int32
var s,bc int32
B= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+12)
if uint32(B)<uint32(t){goto j
}
k:return
j:b= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(k)+52)
if aQ==1{goto l
}
aa=k
m:a2= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(aa)+56)
if aA==0{goto n
}
*_i32(a,uint32(aa)+56)=0
aB=0
aC=1
o:ab=aC
g=a2
f=B
n=aA
i=aB
d:if ab==0{goto p
}
if uint32(t)<=uint32(f){goto q
}
aD=int32(*_u16(a,uint32(f)))
if aD&64512!=56320{aM=f
aN=n
goto e
}
aE=f
j=n<<10+aD-56613888
aF=f+2
r:aG=int32(uint32(j)>>8)
aH=int32(uint32(j)>>16)&31
if uint32(g)<uint32(b){goto s
}
ac= *_i32(a,uint32(l0)+4)
aI=int32(*_i8(a,uint32(ac)+63))
a3=aI+1
*_u8(a,uint32(ac)+63)=uint8(a3)
*_u8(a,uint32(ac+aI+76))=uint8(j)
*_i32(a,uint32(l1))=15
p=g
t:if uint32(b)<=uint32(p){goto u
}
*_u8(a,uint32(p))=uint8(aG)
q=p+1
v:if uint32(b)<=uint32(q){goto w
}
*_u8(a,uint32(q))=uint8(aH)
r=q+1
x:if uint32(b)<=uint32(r){goto y
}
a8=0
*_u8(a,uint32(r))=uint8(a8)
aO=r+1
z:ab=0
g=aO
f=aE
n=j
i=aF
goto d
l:u=26237436
v=4
ag=l0+16
C=l0+24
h= *_i32(a,uint32(ag))
if C==0{goto f
}
D= *_i32(a,uint32(C))
if D==0{goto f
}
if uint32(h)<uint32(b){goto A
}
T=u
U=h
V=v
W=D
g: *_i32(a,uint32(C))=W
l=T
y=U
e=V
b: *_i32(a,uint32(ag))=y
if 0<e{goto B
}
C:az= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(az)+52)=0
aa=az
goto m
A:K=u
L=v
N=h
O=D
D:aS=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(N))=uint8(aS)
*_i32(a,uint32(O))= -1
P=1
Q=L-P
R=O+4
x=N+P
S=K+P
if uint32(L)<2{T=S
U=x
V=Q
W=R
goto g
}
if uint32(x)<uint32(b){K=S
L=Q
N=x
O=R
goto D
}
T=S
U=x
V=Q
W=R
goto g
f:if uint32(b)<=uint32(h){goto E
}
E=u
F=v
G=h
F:aR=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(G))=uint8(aR)
H=1
I=F-H
w=G+H
J=E+H
if uint32(F)<2{l=J
y=w
e=I
goto b
}
if uint32(w)<uint32(b){E=J
F=I
G=w
goto F
}
l=J
y=w
e=I
goto b
E:l=u
y=h
e=v
goto b
B:if k==0{goto h
}
*_u8(a,uint32(k)+63)=uint8(e)
ah=k+76
ai=e&7
if ai==0{goto G
}
X=l
aj=ai
Y=ah
H:aT=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(Y))=uint8(aT)
Z=1
ak=Y+Z
al=X+Z
am=aj-Z
if am!=0{X=al
aj=am
Y=ak
goto H
}
an=al
ao=ak
ap=e& -8
I:if uint32(e)<8{goto h
}
c=an
aq=ap+8
d=ao
J:aU=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(aU)
ar=1
aV=int32(*_u8(a,uint32(c+ar)))
*_u8(a,uint32(d+ar))=uint8(aV)
as=2
aW=int32(*_u8(a,uint32(c+as)))
*_u8(a,uint32(d+as))=uint8(aW)
at=3
aX=int32(*_u8(a,uint32(c+at)))
*_u8(a,uint32(d+at))=uint8(aX)
au=4
aY=int32(*_u8(a,uint32(c+au)))
*_u8(a,uint32(d+au))=uint8(aY)
av=5
aZ=int32(*_u8(a,uint32(c+av)))
*_u8(a,uint32(d+av))=uint8(aZ)
aw=6
a0=int32(*_u8(a,uint32(c+aw)))
*_u8(a,uint32(d+aw))=uint8(a0)
ax=7
a1=int32(*_u8(a,uint32(c+ax)))
*_u8(a,uint32(d+ax))=uint8(a1)
z=8
ay=aq-z
if z<ay{c=c+z
aq=ay
d=d+z
goto J
}
h: *_i32(a,uint32(l1))=15
goto C
G:an=l
ao=ah
ap=e
goto I
n:aB=B
aC=0
goto o
a:if uint32(t)<=uint32(s){goto c
}
if uint32(g)<uint32(b){goto c
}
bc= *_i32(a,uint32(l1))
if 0<bc{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+8)=s
*_i32(a,uint32(l0)+16)=g
goto k
K: *_i32(a,uint32(l1))=12
s=aP
goto a
i:goto K
q:ba= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ba)+56)=n
bb=int32(*_u8(a,uint32(l0)+2))
if bb!=0{aP=f
goto i
}
s=f
goto a
e:a9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(a9)+56)=aN
aP=aM
goto i
p:if uint32(t)<=uint32(i){goto L
}
if uint32(b)<=uint32(g){goto M
}
A=i+2
o=int32(*_u16(a,uint32(i)))
if o&63488!=55296{aE=A
j=o
aF=A
goto r
}
if o&56320!=55296{aM=A
aN=o
goto e
}
ab=1
f=A
n=o
goto d
L:s=i
goto a
M:s=i
goto a
s: *_u8(a,uint32(g))=uint8(j)
p=g+1
goto t
u:ad= *_i32(a,uint32(l0)+4)
aJ=int32(*_i8(a,uint32(ad)+63))
a4=aJ+1
*_u8(a,uint32(ad)+63)=uint8(a4)
*_u8(a,uint32(ad+aJ+76))=uint8(aG)
*_i32(a,uint32(l1))=15
q=p
goto v
w:ae= *_i32(a,uint32(l0)+4)
aK=int32(*_i8(a,uint32(ae)+63))
a5=aK+1
*_u8(a,uint32(ae)+63)=uint8(a5)
*_u8(a,uint32(ae+aK+76))=uint8(aH)
*_i32(a,uint32(l1))=15
r=q
goto x
y:af= *_i32(a,uint32(l0)+4)
aL=int32(*_i8(a,uint32(af)+63))
a6=aL+1
*_u8(a,uint32(af)+63)=uint8(a6)
a7=0
*_u8(a,uint32(af+aL+76))=uint8(a7)
*_i32(a,uint32(l1))=15
aO=r
goto z
}
func Fn35719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,ao,b,ap,e,Q,aq,ar,o,as,p,at,au,f,R,av int32
var g,aw,ax,ay,q,r,s,S,T,U,t,V,u,az,v,h int32
var W,aA,i,aB,aC,aD,w,x,y,X,Y,Z,z,aa,A,aE int32
var B,j,ab,aF,k,aG,aH,aI,C,D,E,ac,ad,ae,F,af int32
var G,l,ag,aJ,ah,n,aK,aL,H,I,J,ai,aj,ak,K,al int32
var L,aM,N,aN,am,aO,O,aP,aQ,an,c,aR,aS,aT,aU,aV int32
var aW,P int32
var aX int64
d=0
ao=m.G0
b=ao-160
m.G0=b
ap= *_i32(a,uint32(l3))
if d<ap{P=d
goto d
}
e=0
*_i32(a,uint32(b)+156)=e
Q=40
*_i32(a,uint32(b)+108)=Q
*_u16(a,uint32(b)+112)=uint16(e)
*_i32(a,uint32(b)+104)=b+113
*_i32(a,uint32(b)+100)=e
*_i32(a,uint32(b)+52)=Q
*_i32(a,uint32(b)+48)=b+57
*_u16(a,uint32(b)+56)=uint16(e)
if l0==e{goto m
}
o=l0
n: *_i32(a,uint32(b)+40)=o
as=Fn37997(m,o)
a=m.M
*_i32(a,uint32(b)+44)=as
aX= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b))=aX
p=0
Fn35307(m,b,b+104,b+48,p,p,p,l3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(l3))
if 0<au{c=d
goto a
}
f=b+32
R=9152607
*_i32(a,uint32(f))=R
av=Fn37997(m,R)
a=m.M
*_i32(a,uint32(f)+4)=av
g= *_i32(a,uint32(f)+4)
aw= *_i32(a,uint32(b)+156)
if g!=aw{goto e
}
if g!=0{goto o
}
p:az= *_i32(a,uint32(l3))
if 0<az{c=d
goto a
}
v=3
if v<=l2{goto q
}
*_i32(a,uint32(l3))=15
c=v
a:aR=int32(*_u8(a,uint32(b)+56))
if aR!=0{goto r
}
f:aU=int32(*_u8(a,uint32(b)+112))
if aU==0{P=c
goto d
}
aV= *_i32(a,uint32(b)+104)
Fn34280(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
P=c
d:m.G0=b+160
return P
m:aq=Fn34392(m)
a=m.M
ar=m.ExcPending
if ar==0{o=aq
goto n
}
b:return 0
e:h=b+24
W=8700192
*_i32(a,uint32(h))=W
aA=Fn37997(m,W)
a=m.M
*_i32(a,uint32(h)+4)=aA
i= *_i32(a,uint32(h)+4)
aB= *_i32(a,uint32(b)+156)
if i!=aB{goto g
}
if i!=0{goto s
}
t:aE= *_i32(a,uint32(l3))
if 0<aE{c=d
goto a
}
B=2
if B<=l2{goto u
}
*_i32(a,uint32(l3))=15
c=B
goto a
o:ax= *_i32(a,uint32(b)+104)
ay= *_i32(a,uint32(f))
q=0
if g==q{u=q
goto h
}
r=ax
s=ay
S=g
v:T=int32(*_u8(a,uint32(r)))
U=int32(*_u8(a,uint32(s)))
if T==U{goto w
}
u=T-U
h:if u!=0{goto e
}
goto p
w:t=1
V=S-t
if V!=0{r=r+t
s=s+t
S=V
goto v
}
u=q
goto h
q: *_i32(a,uint32(l1)+8)=17
*_i64(a,uint32(l1))=85899345942
c=v
goto a
g:j=b+16
ab=8821687
*_i32(a,uint32(j))=ab
aF=Fn37997(m,ab)
a=m.M
*_i32(a,uint32(j)+4)=aF
k= *_i32(a,uint32(j)+4)
aG= *_i32(a,uint32(b)+156)
if k!=aG{goto c
}
if k!=0{goto x
}
y:l=b+8
ag=8495485
*_i32(a,uint32(l))=ag
aJ=Fn37997(m,ag)
a=m.M
*_i32(a,uint32(l)+4)=aJ
ah= *_i32(a,uint32(b)+100)
n= *_i32(a,uint32(l)+4)
if ah!=n{am=ah
goto i
}
if n!=0{goto z
}
A:aM= *_i32(a,uint32(l3))
if 0<aM{c=d
goto a
}
N=2
if N<=l2{goto B
}
*_i32(a,uint32(l3))=15
c=N
goto a
s:aC= *_i32(a,uint32(b)+104)
aD= *_i32(a,uint32(h))
w=0
if i==w{A=w
goto j
}
x=aC
y=aD
X=i
C:Y=int32(*_u8(a,uint32(x)))
Z=int32(*_u8(a,uint32(y)))
if Y==Z{goto D
}
A=Y-Z
j:if A!=0{goto g
}
goto t
D:z=1
aa=X-z
if aa!=0{x=x+z
y=y+z
X=aa
goto C
}
A=w
goto j
u: *_i64(a,uint32(l1))=73014444050
c=B
goto a
i:if am==0{c=d
goto a
}
aO= *_i32(a,uint32(b)+48)
O=Fn34588(m,4106,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if O== -1{c=d
goto a
}
aQ= *_i32(a,uint32(l3))
if 0<aQ{c=d
goto a
}
if l2<=0{goto E
}
if uint32(O-73)<2{goto F
}
an=O
G: *_i32(a,uint32(l1))=an
H:c=1
goto a
c:aN= *_i32(a,uint32(b)+100)
am=aN
goto i
x:aH= *_i32(a,uint32(b)+104)
aI= *_i32(a,uint32(j))
C=0
if k==C{G=C
goto k
}
D=aH
E=aI
ac=k
I:ad=int32(*_u8(a,uint32(D)))
ae=int32(*_u8(a,uint32(E)))
if ad==ae{goto J
}
G=ad-ae
k:if G!=0{goto c
}
goto y
J:F=1
af=ac-F
if af!=0{D=D+F
E=E+F
ac=af
goto I
}
G=C
goto k
z:aK= *_i32(a,uint32(b)+48)
aL= *_i32(a,uint32(l))
H=0
if n==H{L=H
goto l
}
I=aK
J=aL
ai=n
K:aj=int32(*_u8(a,uint32(I)))
ak=int32(*_u8(a,uint32(J)))
if aj==ak{goto L
}
L=aj-ak
l:if L!=0{goto c
}
goto A
L:K=1
al=ai-K
if al!=0{I=I+K
J=J+K
ai=al
goto K
}
L=H
goto l
B: *_i64(a,uint32(l1))=21474836497
c=N
goto a
E: *_i32(a,uint32(l3))=15
goto H
F:an=17
goto G
r:aS= *_i32(a,uint32(b)+48)
Fn34280(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto f
goto f
}
func Fn35954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,k,s,d,l,t,u,v,e,i,n,w,b,c,x,f int32
var y,z,A,g,j,o,p,q,B,r,C,D,E int32
if l0!=0{goto f
}
Fn37790(m,9260736,9126149,2274,8636236)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn37790(m,9260621,9126149,2276,8636236)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9260458,9126149,2275,8636236)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:if l1==0{goto h
}
if l3==0{goto g
}
h= *_i32(a,uint32(l0))
if h==0{goto i
}
if l2&4!=0{goto j
}
s= *_i32(a,uint32(l0)+4)
d=int32(*_u8(a,uint32(s)))
switch d-9{case 0,1,4,23,25,26,34,35,50,51,52,53,83:goto b
default:}
l=0
if h-1!=0{e=l
i=d
goto c
}
switch d-9{case 0,1,4,23,25,34,35,50,51,83:goto b
default:e=l
i=d
}
c: *_u8(a,uint32(l1+e))=uint8(i)
n=e+1
w= *_i32(a,uint32(l0))
if 2<=uint32(w){goto k
}
r=n
l: *_i32(a,uint32(l3))=r
return 0
i:k=0
*_i32(a,uint32(l3))=k
return k
j: *_i32(a,uint32(l3))=0
return-1
b:t=92
*_u8(a,uint32(l1))=uint8(t)
u= *_i32(a,uint32(l0)+4)
v=int32(*_u8(a,uint32(u)))
e=1
i=v
goto c
k:b=n
c=1
m:x= *_i32(a,uint32(l0)+4)
f=int32(*_u8(a,uint32(x+c)))
switch f-34{case 0,9,10,25,26,27,28,58:goto d
default:}
if c+(2-h)!=1{g=b
j=f
goto e
}
switch f-9{case 0,1,4,23,25,34,35,50,51,83:goto d
default:g=b
j=f
}
e: *_u8(a,uint32(l1+g))=uint8(j)
o=1
p=g+o
q=c+o
B= *_i32(a,uint32(l0))
if uint32(q)<uint32(B){b=p
c=q
goto m
}
r=p
goto l
d:y=92
*_u8(a,uint32(l1+b))=uint8(y)
z= *_i32(a,uint32(l0)+4)
A=int32(*_u8(a,uint32(z+c)))
g=b+1
j=A
goto e
a:return 0
}
func Fn36945(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var N,Z,d,aa,ab,ac,O,ad,ae,af,bl,ag,ah,ai,P,z int64
var aj,Q,A,j,ak,k,l,n,o,p,al,q,B,am,an,ao int64
var ap,aq,r,ar,as,R,C,at,S,D,s,au,t,u,v,w int64
var x,av,y,E,aw,ax,ay,az,aA,i,aB,aC,aD,T,aE,aF int64
var aG,bm int64
var F,e,bn,G,bo,bp,bq,br,bs,bt,bu,aH,U,V,bv,bw int32
var aI,aJ,bx,aK,by,bz,bA,bB,bC,aL,aM,aN,aO,H,f,aP int32
var aQ,aR,aS,aT,bD,b,bE,aU,bF,bG,bH,aV,aW,aX,aY,aZ int32
var a0,I,bI,a1,bJ,bK,bL,bM,bN,a2,a3,a4,a5,J,g,a6 int32
var a7,a8,a9,ba,bO,c,bP,bb,bQ,bR,bS,bc,bd,be,bf,bg int32
var bh,W,K,h,bT,L,bU,bV,bW,bX,bY,bZ,b0,bi,X,Y int32
var b1,b2,bj,bk int32
N= *_i64(a,uint32(l0+56))
if N!=0{goto b
}
I=l1
r=l2
c:if 16<=uint64(r){goto d
}
W=I
i=r
e:if i==0{goto a
}
aB=i&3
aC=0
if 4<=uint64(i){goto f
}
aE=aC
g:bi=base.I32_wrap_i64(aE)
X=W+bi
Y=l0+bi- -64
aF=aB
h:b1= *_i32(a,uint32(l0+56))
b2=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(Y+b1))=uint8(b2)
bj=1
aG=aF-1
if aG!=0{X=X+bj
Y=Y+bj
aF=aG
goto h
}
i:bk=l0+56
bm= *_i64(a,uint32(bk))
*_i64(a,uint32(bk))=bm+i
a:return
b:Z=16-N
if uint64(Z)<uint64(l2){goto j
}
d=l2
k:if d!=0{goto l
}
ag=N
m:aJ=l0+56
ah=ag+d
*_i64(a,uint32(aJ))=ah
if uint64(ah)<16{goto a
}
bx=int32(*_u8(a,uint32(l0+80)))
if bx!=0{goto n
}
aK=16777216
o:by= *_i32(a,uint32(l0+36))
bz= *_i32(a,uint32(l0+32))
bA= *_i32(a,uint32(l0+28))
bB= *_i32(a,uint32(l0+24))
bC= *_i32(a,uint32(l0+20))
aL= *_i32(a,uint32(l0+16))
aM= *_i32(a,uint32(l0+12))
ai=base.I64_extend_i32_u(aM)
aN= *_i32(a,uint32(l0+8))
P=base.I64_extend_i32_u(aN)
aO= *_i32(a,uint32(l0+4))
z=base.I64_extend_i32_u(aO)
H=5
aj=base.I64_extend_i32_u(aN*H)
Q=base.I64_extend_i32_u(aM*H)
A=base.I64_extend_i32_u(aL*H)
j=int64(*_u32(a,uint32(l0)))
f=l0- -64
ak=16
aP=bC
aQ=by
aR=bz
aS=bA
aT=bB
p:bD= *_i32(a,uint32(f+3))
b=67108863
k=base.I64_extend_i32_u(int32(uint32(bD)>>2)&b+aT)
bE= *_i32(a,uint32(f))
l=base.I64_extend_i32_u(bE&b+aP)
aU=6
bF= *_i32(a,uint32(f+aU))
n=base.I64_extend_i32_u(int32(uint32(bF)>>4)&b+aS)
bG= *_i32(a,uint32(f+9))
o=base.I64_extend_i32_u(int32(uint32(bG)>>(uint(aU)%32))+aR)
bH= *_i32(a,uint32(f+12))
p=base.I64_extend_i32_u(aQ+aK+int32(uint32(bH)>>8))
al=k*A+l*j+n*Q+o*aj+p*base.I64_extend_i32_u(aO*H)
q=26
B=4294967295
am=k*j+l*z+n*A+o*Q+p*aj+int64(uint64(al)>>(uint(q)%64))&B
an=k*z+l*P+n*j+o*A+p*Q+int64(uint64(am)>>(uint(q)%64))&B
ao=k*P+l*ai+n*z+o*j+p*A+int64(uint64(an)>>(uint(q)%64))&B
ap=k*ai+l*base.I64_extend_i32_u(aL)+n*P+o*z+p*j+int64(uint64(ao)>>(uint(q)%64))&B
aV=base.I32_wrap_i64(int64(uint64(ap)>>(uint(q)%64)))*5+base.I32_wrap_i64(al)&b
aW=int32(uint32(aV)>>26)+base.I32_wrap_i64(am)&b
aX=base.I32_wrap_i64(an)&b
aY=base.I32_wrap_i64(ao)&b
aZ=base.I32_wrap_i64(ap)&b
a0=aV&b
aq=ak-16
if 15<uint64(aq){f=f+16
ak=aq
aP=a0
aQ=aZ
aR=aY
aS=aX
aT=aW
goto p
}
*_i32(a,uint32(l0+36))=aZ
*_i32(a,uint32(l0+32))=aY
*_i32(a,uint32(l0+28))=aX
*_i32(a,uint32(l0+24))=aW
*_i32(a,uint32(l0+20))=a0
*_i64(a,uint32(aJ))=0
I=l1+base.I32_wrap_i64(d)
r=l2-d
goto c
j:d=Z
goto k
l:aa=d&3
ab=0
if 4<=uint64(d){goto q
}
ad=ab
r:aH=base.I32_wrap_i64(ad)
U=l1+aH
V=l0+aH- -64
ae=aa
s:bv= *_i32(a,uint32(l0+56))
bw=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(V+bv))=uint8(bw)
aI=1
af=ae-1
if af!=0{U=U+aI
V=V+aI
ae=af
goto s
}
t:bl= *_i64(a,uint32(l0+56))
ag=bl
goto m
q:F=l0+56
e=0
ac=ab
u:bn= *_i32(a,uint32(F))
G=l1+e
bo=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(l0+(e+bn)- -64))=uint8(bo)
bp= *_i32(a,uint32(F))
bq=int32(*_u8(a,uint32(G+1)))
*_u8(a,uint32(l0+(e+bp)+65))=uint8(bq)
br= *_i32(a,uint32(F))
bs=int32(*_u8(a,uint32(G+2)))
*_u8(a,uint32(l0+(e+br)+66))=uint8(bs)
bt= *_i32(a,uint32(F))
bu=int32(*_u8(a,uint32(G+3)))
*_u8(a,uint32(l0+(e+bt)+67))=uint8(bu)
O=ac+4
if d&-4!=O{e=e+4
ac=O
goto u
}
if aa==0{goto t
}
ad=O
goto r
n:aK=0
goto o
d:ar=r& -16
bI=int32(*_u8(a,uint32(l0+80)))
if bI!=0{goto v
}
a1=16777216
w:bJ= *_i32(a,uint32(l0+36))
bK= *_i32(a,uint32(l0+32))
bL= *_i32(a,uint32(l0+28))
bM= *_i32(a,uint32(l0+24))
bN= *_i32(a,uint32(l0+20))
a2= *_i32(a,uint32(l0+16))
a3= *_i32(a,uint32(l0+12))
as=base.I64_extend_i32_u(a3)
a4= *_i32(a,uint32(l0+8))
R=base.I64_extend_i32_u(a4)
a5= *_i32(a,uint32(l0+4))
C=base.I64_extend_i32_u(a5)
J=5
at=base.I64_extend_i32_u(a4*J)
S=base.I64_extend_i32_u(a3*J)
D=base.I64_extend_i32_u(a2*J)
s=int64(*_u32(a,uint32(l0)))
g=I
au=ar
a6=bN
a7=bJ
a8=bK
a9=bL
ba=bM
x:bO= *_i32(a,uint32(g+3))
c=67108863
t=base.I64_extend_i32_u(int32(uint32(bO)>>2)&c+ba)
bP= *_i32(a,uint32(g))
u=base.I64_extend_i32_u(bP&c+a6)
bb=6
bQ= *_i32(a,uint32(g+bb))
v=base.I64_extend_i32_u(int32(uint32(bQ)>>4)&c+a9)
bR= *_i32(a,uint32(g+9))
w=base.I64_extend_i32_u(int32(uint32(bR)>>(uint(bb)%32))+a8)
bS= *_i32(a,uint32(g+12))
x=base.I64_extend_i32_u(a7+a1+int32(uint32(bS)>>8))
av=t*D+u*s+v*S+w*at+x*base.I64_extend_i32_u(a5*J)
y=26
E=4294967295
aw=t*s+u*C+v*D+w*S+x*at+int64(uint64(av)>>(uint(y)%64))&E
ax=t*C+u*R+v*s+w*D+x*S+int64(uint64(aw)>>(uint(y)%64))&E
ay=t*R+u*as+v*C+w*s+x*D+int64(uint64(ax)>>(uint(y)%64))&E
az=t*as+u*base.I64_extend_i32_u(a2)+v*R+w*C+x*s+int64(uint64(ay)>>(uint(y)%64))&E
bc=base.I32_wrap_i64(int64(uint64(az)>>(uint(y)%64)))*5+base.I32_wrap_i64(av)&c
bd=int32(uint32(bc)>>26)+base.I32_wrap_i64(aw)&c
be=base.I32_wrap_i64(ax)&c
bf=base.I32_wrap_i64(ay)&c
bg=base.I32_wrap_i64(az)&c
bh=bc&c
aA=au-16
if 15<uint64(aA){g=g+16
au=aA
a6=bh
a7=bg
a8=bf
a9=be
ba=bd
goto x
}
*_i32(a,uint32(l0+36))=bg
*_i32(a,uint32(l0+32))=bf
*_i32(a,uint32(l0+28))=be
*_i32(a,uint32(l0+24))=bd
*_i32(a,uint32(l0+20))=bh
W=I+base.I32_wrap_i64(ar)
i=r&15
goto e
v:a1=0
goto w
f:K=l0+56
h=0
aD=aC
y:bT= *_i32(a,uint32(K))
L=W+h
bU=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(l0+(h+bT)- -64))=uint8(bU)
bV= *_i32(a,uint32(K))
bW=int32(*_u8(a,uint32(L+1)))
*_u8(a,uint32(l0+(h+bV)+65))=uint8(bW)
bX= *_i32(a,uint32(K))
bY=int32(*_u8(a,uint32(L+2)))
*_u8(a,uint32(l0+(h+bX)+66))=uint8(bY)
bZ= *_i32(a,uint32(K))
b0=int32(*_u8(a,uint32(L+3)))
*_u8(a,uint32(l0+(h+bZ)+67))=uint8(b0)
T=aD+4
if i&12!=T{h=h+4
aD=T
goto y
}
if aB==0{goto i
}
aE=T
goto g
}
func Fn37242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,bd,be,bf,bg,b,bh,bi,aa,k,d,bj,l,bk,ab,ac int32
var ad,ae,z,af,ag,ah,A,ai,aj,ak,al,am,B,an,ao,C int32
var D,E,ap,bl,bm,bn,e,aq,bo,bp,ar,f,n,o,p,bq int32
var q,br,as,at,au,av,F,aw,ax,ay,G,az,aA,aB,aC,r int32
var H,aD,I,aE,aF,aG,J,aH,aI,K,L,N,aJ,aK,O,P int32
var Q,aL,bs,bt,bu,g,R,bv,S,aM,aN,aO,aP,bw,bx,aQ int32
var aR,aS,aT,s,by,bz,T,bA,bB,t,bC,bD,bE,bF,aU,bG int32
var bH,U,c,bI,bJ,bK,V,aV,u,aW,v,bL,aX,aY,W,aZ int32
var a0,a1,bM,bN,a2,a3,a4,a5,w,bO,h,bP,bQ,a6,x,bR int32
var bS,bT,X,a7,a8,a9,ba,bU,bV,i,bW,bb,Y,j,bc,bX int32
var y int32
Z=0
bd= *_i32(a,uint32(l2)+4)
if 1<uint32(bd-3){y=Z
goto g
}
be= *_i32(a,uint32(l2)+40)
if be==0{y=Z
goto g
}
if l1!=0{goto q
}
r: *_i32(a,uint32(l0)+180)=0
s:bg= *_i32(a,uint32(l0))
b= *_i32(a,uint32(bg)+28)
if b==0{goto h
}
if l1==0{goto h
}
bh= *_i32(a,uint32(l0)+4)
if bh!=0{goto h
}
bi= *_i32(a,uint32(l1)+4)
if bi!=1{goto b
}
aa= *_i32(a,uint32(l1)+36)
if aa!=0{goto t
}
k= *_i32(a,uint32(l1)+8)
d=0
bj=m.G0
l=bj-16
m.G0=l
if b==d{e=d
goto c
}
if k==0{e=d
goto c
}
bk= *_i32(a,uint32(b)+4)
if bk==0{e=d
goto c
}
ab= *_i32(a,uint32(b)+16)
ac=base.I32_rotl(ab,int32(15))
ad=ab^15104
ae=int32(*_u8(a,uint32(k)))
if ae!=0{goto u
}
ak=ac
al=ad
v:am=al*9
B=0
an=am*9
ao=5
C=base.I32_rotl(base.I32_rotl(ak+am,int32(7))*5+an,int32(7))*ao
D=C^an+base.I32_rotl(C,int32(14))
E=D^C+base.I32_rotl(D,int32(26))
ap=E^D+base.I32_rotl(E,ao)
bl=Fn15170(m,b,k,d,B,ap^E+base.I32_rotl(ap,int32(24)),l+12)
a=m.M
bm= *_i32(a,uint32(l)+12)
if bm==B{e=B
goto c
}
bn= *_i32(a,uint32(bl)+16)
e=bn
c:m.G0=l+16
if e!=0{goto w
}
aq= *_i32(a,uint32(l1)+36)
if aq==0{goto b
}
bo= *_i32(a,uint32(l0))
bp= *_i32(a,uint32(bo)+28)
ar=aq
f=bp
x:n= *_i32(a,uint32(l1)+8)
o= *_i32(a,uint32(ar)+8)
p=0
bq=m.G0
q=bq-16
m.G0=q
if f==p{g=p
goto d
}
if n==0{g=p
goto d
}
br= *_i32(a,uint32(f)+4)
if br==0{g=p
goto d
}
as= *_i32(a,uint32(f)+16)
at=base.I32_rotl(as,int32(15))
au=as^15104
av=int32(*_u8(a,uint32(n)))
if av!=0{goto y
}
aB=at
aC=au
z:r=aC*9
H=base.I32_rotl(aB+r,int32(7))*5
if o==0{K=H
L=r
goto k
}
aD=int32(*_u8(a,uint32(o)))
if aD==0{K=H
L=r
goto k
}
I=o+1
aE=aD
aF=H
aG=r
A:J=(aG+aE&255)*9
aH=base.I32_rotl(J+aF,int32(7))*5
aI=int32(*_u8(a,uint32(I)))
if aI!=0{I=I+1
aE=aI
aF=aH
aG=J
goto A
}
K=aH
L=J
k:N=0
aJ=L*9
aK=5
O=base.I32_rotl(K+aJ,int32(7))*aK
P=O^aJ+base.I32_rotl(O,int32(14))
Q=P^O+base.I32_rotl(P,int32(26))
aL=Q^P+base.I32_rotl(Q,aK)
bs=Fn15170(m,f,n,o,N,aL^Q+base.I32_rotl(aL,int32(24)),q+12)
a=m.M
bt= *_i32(a,uint32(q)+12)
if bt==N{g=N
goto d
}
bu= *_i32(a,uint32(bs)+16)
g=bu
d:m.G0=q+16
if g==0{goto b
}
w:R= *_i32(a,uint32(l1)+16)
if R==0{goto l
}
bv= *_i32(a,uint32(R)+4)
if bv!=4{goto l
}
S= *_i32(a,uint32(l2)+40)
if S==0{goto B
}
aM=Fn37997(m,S)
a=m.M
aN=0
if aN<aM{goto C
}
aO=aN
D:aP=aO
E:bw=Fn37239(m,l0,R,S,aP)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
i=bw
m:if i==0{goto F
}
bW= *_i32(a,uint32(i)+40)
bb=bW
Y=i
G:if bb!=0{y=Y
goto g
}
j=Y
e:bc=0
Fn37099(m,l0,bc,l1,9808702,bc)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
y=j
g:return y
q:bf= *_i32(a,uint32(l1)+12)
if bf!=0{goto s
}
goto r
n:X= *_i32(a,uint32(l2)+40)
if X==0{goto H
}
a7=Fn37997(m,X)
a=m.M
a8=0
if a8<a7{goto I
}
a9=a8
J:ba=a9
K:bU=Fn37239(m,l0,t,X,ba)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
i=bU
goto m
i:bR= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(x)+32)=bR
bS=Fn15399(m,l1,x)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
i=bS
goto m
o: *_i32(a,uint32(l0)+180)=0
x=c
goto i
f:a2= *_i32(a,uint32(l2)+40)
if a2==0{goto L
}
a3=Fn37997(m,a2)
a=m.M
a4=0
if a4<a3{goto M
}
a5=a4
N:w=a5
O:bO= *_i32(a,uint32(l2)+40)
h=Fn15385(m,bO,w)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if h==0{goto P
}
bQ= *_i32(a,uint32(l2)+8)
if bQ==24056021{goto Q
}
R: *_i32(a,uint32(l0)+188)=w
*_i32(a,uint32(l0)+184)=w
a6= *_i32(a,uint32(h)+40)
*_i32(a,uint32(l0)+180)=a6
if l1==0{bb=a6
Y=h
goto G
}
x=h
goto i
b:t= *_i32(a,uint32(l1)+16)
if t==0{goto j
}
bC= *_i32(a,uint32(t)+4)
switch bC-3{case 0:goto S
case 1:goto T
default:}
j:if l3==0{goto f
}
aU= *_i32(a,uint32(l1)+32)
if aU==0{goto f
}
bG= *_i32(a,uint32(aU)+80)
bH= *_i32(a,uint32(l0)+204)
if bG!=bH{goto f
}
U=0
c=Fn15385(m,U,U)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if c==0{j=U
goto e
}
bJ= *_i32(a,uint32(l2)+8)
if bJ==24056021{goto U
}
V:bK= *_i32(a,uint32(l0)+204)
V= *_i32(a,uint32(l2)+40)
aV= -1
if V==0{W=aV
goto p
}
u=bK
W:if u==0{W=aV
goto p
}
aW= *_i32(a,uint32(u)+16)
if aW!=0{goto X
}
Y:aY= *_i32(a,uint32(u)+20)
if aY!=0{u=aY
goto W
}
W=0
p:aZ=W
Z:a0= *_i32(a,uint32(l2)+40)
if aZ!=0{goto aa
}
a1=Fn15578(m,a0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(c)+40)=a1
if a1!=0{goto o
}
Fn15359(m,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
return 0
h:if l1==0{goto f
}
goto b
t:ar=aa
f=b
goto x
u:z=k+1
af=ae
ag=ac
ah=ad
ab:A=(ah+af&255)*9
ai=base.I32_rotl(A+ag,int32(7))*5
aj=int32(*_u8(a,uint32(z)))
if aj!=0{z=z+1
af=aj
ag=ai
ah=A
goto ab
}
ak=ai
al=A
goto v
y:F=n+1
aw=av
ax=at
ay=au
ac:G=(ay+aw&255)*9
az=base.I32_rotl(G+ax,int32(7))*5
aA=int32(*_u8(a,uint32(F)))
if aA!=0{F=F+1
aw=aA
ax=az
ay=G
goto ac
}
aB=az
aC=G
goto z
l:aQ= *_i32(a,uint32(l2)+40)
if aQ==0{goto ad
}
aR=Fn37997(m,aQ)
a=m.M
aS=0
if aS<aR{goto ae
}
aT=aS
af:s=aT
ag:by= *_i32(a,uint32(l0)+80)
bz= *_i32(a,uint32(l2)+40)
T=Fn15388(m,by,bz,s)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if T==0{goto ah
}
*_i32(a,uint32(l0)+188)=s
*_i32(a,uint32(l0)+184)=s
bB= *_i32(a,uint32(T)+40)
*_i32(a,uint32(l0)+180)=bB
x=T
goto i
B:aP=0
goto E
C:aO=aM
goto D
a:return 0
ad:s=0
goto ag
ae:aT=aR
goto af
ah:j=0
goto e
S:bE= *_i32(a,uint32(t)+8)
bF= *_i32(a,uint32(l2)+8)
if bE==bF{goto n
}
goto j
T:bD= *_i32(a,uint32(l2)+8)
if bD!=24056021{goto j
}
goto n
U: *_i32(a,uint32(c)+8)=24056021
goto V
X:v=aW
ai:if uint32(V)<uint32(v+20){goto aj
}
bL= *_i32(a,uint32(v)+4)
if!(uint32(bL)<uint32(V)){aZ=1
goto Z
}
aj:aX= *_i32(a,uint32(v))
if aX!=0{v=aX
goto ai
}
goto Y
aa: *_i32(a,uint32(c)+40)=a0
goto o
L:w=0
goto O
M:a5=a3
goto N
P:j=0
goto e
Q: *_i32(a,uint32(h)+8)=24056021
goto R
H:ba=0
goto K
I:a9=a7
goto J
F:j=0
goto e
}
func Fn37287(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,b,E,r,F,d,G,H,I,s,J,K,L,N int32
var O,e,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,c,ae,af,ag,ah,ai,aj,h,i,ak,t,j,u,k,l int32
var v,al,w,f,am,n,x,o,p,y,an,z,g,ao,q,ap int32
var A,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL int32
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
b=D-48
m.G0=b
if l0==0{goto b
}
if l1==0{goto b
}
E= *_i32(a,uint32(l1)+4)
if E!=1{goto b
}
r=Fn15438(m,l1,8939413)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=Fn15347(m,r,b+44)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[H].(func(*base.Module,int32))(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d!=0{goto h
}
i:J= *(*int32)(unsafe.Add(a,_consts[146]))
K= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[K].(func(*base.Module,int32,int32,int32))(m,J,9761356,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[N].(func(*base.Module,int32))(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b+48
return
g:base.Wasm_trap_unreachable()
for{}
a:return
j:e=Fn15433(m,l1,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e==0{goto k
}
Z= *_i32(a,uint32(b)+44)
aa= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aa].(func(*base.Module,int32))(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn37088(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[103]))
c=m.T0[ad].(func(*base.Module,int32)int32)(m,8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{goto l
}
*_i64(a,uint32(c))=0
h= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+4)=h
if h==0{goto c
}
i=h
m:ak= *_i32(a,uint32(i)+4)
if ak!=1{goto c
}
t= *_i32(a,uint32(i)+36)
if t==0{goto c
}
j= *_i32(a,uint32(t)+8)
u=8772801
if j==u{goto n
}
if j==0{goto o
}
k=j
l=u
p:v=int32(*_u8(a,uint32(k)))
al=int32(*_u8(a,uint32(l)))
if v!=al{goto q
}
w=1
if v!=0{k=k+w
l=l+w
goto p
}
f=1
d:if f==0{goto c
}
am= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(am)+8)
x=8781093
if n==x{goto r
}
if n==0{goto s
}
o=n
p=x
t:y=int32(*_u8(a,uint32(o)))
an=int32(*_u8(a,uint32(p)))
if y!=an{goto u
}
z=1
if y!=0{o=o+z
p=p+z
goto t
}
g=1
e:if g==0{goto c
}
ao= *_i32(a,uint32(c)+4)
q= *_i32(a,uint32(ao)+24)
*_i32(a,uint32(c)+4)=q
ap= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ap+1
if q!=0{i=q
goto m
}
c:A=Fn37163(m,l0,8562254)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if A==0{goto v
}
ay= *_i32(a,uint32(e)+8)
az=Fn15173(m,A,ay,d,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<0{goto w
}
aG= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+32)=aG
*_i32(a,uint32(b)+36)=d
aH= *(*int32)(unsafe.Add(a,_consts[148]))
aI= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[aI].(func(*base.Module,int32,int32,int32))(m,aH,9732450,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f:aK= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aK].(func(*base.Module,int32))(m,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
h:s= *_i32(a,uint32(b)+44)
if s!=0{goto j
}
goto i
k:Q= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=Q
R= *(*int32)(unsafe.Add(a,_consts[146]))
S= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[S].(func(*base.Module,int32,int32,int32))(m,R,9734460,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[U].(func(*base.Module,int32))(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+44)
X= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[X].(func(*base.Module,int32))(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
l:af= *(*int32)(unsafe.Add(a,_consts[146]))
ag= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[ag].(func(*base.Module,int32,int32,int32))(m,af,9722303,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ai].(func(*base.Module,int32))(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
n:f=1
goto d
o:f=0
goto d
q:f=0
goto d
r:g=1
goto e
s:g=0
goto e
u:g=0
goto e
v:ar= *(*int32)(unsafe.Add(a,_consts[146]))
as= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[as].(func(*base.Module,int32,int32,int32))(m,ar,9773809,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[au].(func(*base.Module,int32))(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aw].(func(*base.Module,int32))(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
w:aB= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=aB
Fn37099(m,0,l0,l1,9732576,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=aD+1
aE= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[aE].(func(*base.Module,int32))(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto f
goto f
}
func Fn37726(m*base.Module,l0 int32)int32{a:=m.M
var R,e,w,l,x,y,n,i,c,f,o,g,p,q,z,A int32
var S,B,C,j,T,r,D,U,k,s,E,V,F,b,h,W int32
var X,Y,Z,G,H,aa,ab,t,I,J,ac,ad,K,ae,L,af int32
var ag,ah,N,ai,O,u,aj,d,P int32
var Q,ak,al,am,v int64
R=m.G0
e=R-144
m.G0=e
d:w= *_i32(a,uint32(l0)+28)
l= *_i32(a,uint32(l0)+20)
x=w-l
if uint32(x)<=23{goto g
}
n= *_i32(a,uint32(l0)+16)
i=n+l
c= *_i32(a,uint32(i)+16)
f=c+24
if c!=0{goto h
}
i:P=l+f
j: *_i32(a,uint32(l0)+20)=P
goto d
a:m.G0=e+144
return d
e: *_u8(a,uint32(b)+8)=uint8(q)
h=b+9
if c!=0{goto k
}
l:W=0
*_u8(a,uint32(h+c))=uint8(W)
if Q!=0{u=q
v=Q
goto f
}
X=int32(*_u8(a,uint32(h)))
if X!=46{goto b
}
Y=int32(*_u8(a,uint32(b)+10))
if Y!=46{goto b
}
Z=int32(*_u8(a,uint32(b)+11))
if Z!=0{goto b
}
u=q
v=0
f: *_u8(a,uint32(b)+8)=uint8(u)
*_i64(a,uint32(b))=v
*_i64(a,uint32(l0)+8)=ak
aj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aj+f
d=b
goto a
m: *(*int32)(unsafe.Add(a,_consts[10]))=48
d=0
goto a
c: *_i32(a,uint32(l0)+28)=k
*_i32(a,uint32(l0)+20)=k
E=0
V= *_i32(a,uint32(l0))
al= *_i64(a,uint32(l0)+8)
F=Fn37749(m,V,s,k,al,l0+28)
a=m.M
if F==E{P=E
goto j
}
*(*int32)(unsafe.Add(a,_consts[10]))=F
d=0
goto a
n:U= *_i32(a,uint32(l0)+16)
k=y
s=U
goto c
g:y= *_i32(a,uint32(l0)+24)
if uint32(y)<=uint32(w){goto n
}
d=0
goto a
o:B= *_i32(a,uint32(l0)+36)
C=c+10
if uint32(B)<uint32(C){goto p
}
D= *_i32(a,uint32(l0)+32)
if D!=0{b=D
goto e
}
d=0
goto a
h:if uint32(x)<uint32(f){goto q
}
q=int32(*_u8(a,uint32(i)+20))
Q= *_i64(a,uint32(i)+8)
ak= *_i64(a,uint32(i))
z=i+24
A=0
S=Fn37982(m,z,A,c)
a=m.M
if S==A{goto o
}
goto i
q:o= *_i32(a,uint32(l0)+24)
if uint32(f)<=uint32(o){goto r
}
g=o
s:if uint32(g)<uint32(f){g=g<<1
goto s
}
p=Fn38025(m,n,g)
a=m.M
if p==0{goto m
}
*_i32(a,uint32(l0)+24)=g
*_i32(a,uint32(l0)+16)=p
k=g
s=p
goto c
r:k=o
s=n
goto c
p:j=B
t:if uint32(j)<uint32(C){j=j<<1
goto t
}
T= *_i32(a,uint32(l0)+32)
r=Fn38025(m,T,j)
a=m.M
if r==0{*(*int32)(unsafe.Add(a,_consts[10]))=48
d=0
goto a
}
*_i32(a,uint32(l0)+36)=j
*_i32(a,uint32(l0)+32)=r
b=r
goto e
k:base.MemoryCopy(m,h,z,c)
goto l
b:G= *_i32(a,uint32(l0))
H=1
if G!= -2{goto u
}
v:ab=m.G0
t=ab-16
m.G0=t
I=Fn14097(m,h,t+12,28254700,28254704,1)
a=m.M
J= -1
if I==J{goto w
}
ac= *(*int32)(unsafe.Add(a,_consts[9]))
ad=Fn37758(m,I,ac,e,H)
a=m.M
K=ad
x:m.G0=t+16
L=K
y:if L!=0{goto z
}
am= *_i64(a,uint32(e)+8)
ah= *_i32(a,uint32(e)+24)
N=base.I32_rotl(ah&61440,int32(20))-1
if uint32(N)<=11{goto A
}
O=0
B:u=O
v=am
goto f
C:ae=Fn37758(m,G,h,e,H)
a=m.M
L=ae
goto y
u:aa=int32(*_u8(a,uint32(h)))
if aa!=47{goto C
}
goto v
w: *(*int32)(unsafe.Add(a,_consts[10]))=44
K=J
goto x
z:af= *(*int32)(unsafe.Add(a,_consts[10]))
if af==44{ag= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ag+f
goto d
}
d=0
goto a
A:ai=int32(*_u8(a,uint32(N)+uint32(_consts[150])))
O=ai
goto B
}
func Fn37791(m*base.Module){a:=m.M
var p,q,r,e,s,f,b,g,h,i,j,k,t,u,v,w int32
var c,l,x,n,o,d,y,z int32
_=w
p=m.G0
q=m.G4
if p-q<65536{goto a
}
r=m.G0
m.G0=r-32
e= *(*int32)(unsafe.Add(a,_consts[151]))
if e!=0{goto b
}
c:y=1
*(*uint8)(unsafe.Add(a,_consts[152]))=uint8(y)
z=m.G0
m.G0=z+32
return
a:base.Wasm_trap_unreachable()
for{}
b:s= *(*int32)(unsafe.Add(a,_consts[153]))
f=e
b=s
d:g=b-1
*(*int32)(unsafe.Add(a,_consts[153]))=g
if 0<b{goto e
}
n=f
f:o=32
*(*int32)(unsafe.Add(a,_consts[153]))=o
d= *_i32(a,uint32(n))
*(*int32)(unsafe.Add(a,_consts[151]))=d
if d!=0{f=d
b=o
goto d
}
goto c
e:h=b
i=g
g:j= *(*int32)(unsafe.Add(a,_consts[151]))
k=2
t= *_i32(a,uint32(j+i<<(uint(k)%32)+132))
u= *_i32(a,uint32(j+h<<(uint(k)%32)))
m.T0[u].(func(*base.Module,int32))(m,t)
a=m.M
v=m.ExcPending
if v!=0{goto h
}
w=28254748
c= *(*int32)(unsafe.Add(a,_consts[153]))
l=c-1
*(*int32)(unsafe.Add(a,_consts[153]))=l
if 0<c{h=c
i=l
goto g
}
x= *(*int32)(unsafe.Add(a,_consts[151]))
n=x
goto f
h:return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
