//go:build !arm64 && !amd64

package p136
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p135"
"unsafe"
)
func Fn921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int64,l6 int32){a:=m.M
var P,aC,b,Q,v,R,aD,S,aE,aF,aG,aH,T,aI,aJ,U int32
var V,c,W,aK,q,aL,X,Y,f,w,aM,x,y,z,Z,aa int32
var ab,A,ac,B,aN,aO,aP,ad,aQ,aR,ae,aS,aT,aU,aV,aW int32
var aX,i,af,aY,aZ,a0,a1,a2,a3,a4,a5,h,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,ag,j,C,t,ah,ai,bi,bj int32
var bk,aj,ak,al,am,D,an,E,F,ao,r,ap,bl,aq,ar,G int32
var as,at,bm,H,bn,bo int32
var I,d,e,p,au,J,g,av,bp,bq,br,bs,aw,bt,bu,K int64
var bv,bw,bx,by,s,bz,ax,L,u,ay,bA,az,N,aA,aB,k int64
var l,O,bB,n,o,bC,bD,bE,bF int64
_,_,_,_,_=aD,aI,aO,bb,bg
P=0
I=0
aC=m.G0
b=aC-240
m.G0=b
Q=P
v=P
d=I
e=I
p=I
R= -1
n:if R!=1{goto o
}
c=v
W=Q
p:if W==0{goto q
}
*(*int32)(unsafe.Add(a,_consts[0]))=c
bb=27970092
bc= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=bc-1
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=p
*_i32(a,uint32(b)+236)=c
bd= *(*int32)(unsafe.Add(a,_consts[1]))
if bd==0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[0]))=c
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=p
*_i32(a,uint32(b)+236)=c
Fn13860(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+240
return
t: *(*int32)(unsafe.Add(a,_consts[0]))=c
goto c
h:goto t
a:bl=int32(m.ExcTag)
bC=int64(m.ExcVals[0])
m.ExcPending=0
if bl==0{goto u
}
m.ExcPending=1
v:return
b:bg=27970092
bh= *(*int32)(unsafe.Add(a,_consts[1]))
ag=bh-1
*(*int32)(unsafe.Add(a,_consts[1]))=ag
if ag!=0{goto h
}
*_i64(a,uint32(b)+208)=n
*_i64(a,uint32(b)+216)=o
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
j= *_i32(a,uint32(l0))
C=0
t= *_i32(a,uint32(j))
ah=t&128
ai=t&15
if ai==C{E=C
F=C
goto d
}
bi=28255056
bj= *(*int32)(unsafe.Add(a,_consts[2]))
if bj!=bi{goto w
}
x:bk= *(*int32)(unsafe.Add(a,_consts[3]))
aj= *_i32(a,uint32(j)+4)
if bk!=aj&1073741823{goto i
}
if t&3!=1{goto j
}
ak= *_i32(a,uint32(j)+20)
if ak==0{goto j
}
*_i32(a,uint32(j)+20)=ak-1
y:goto h
o:if l0==0{goto c
}
aD=27970092
S= *(*int32)(unsafe.Add(a,_consts[1]))
if S!=0{goto z
}
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=p
*_i32(a,uint32(b)+236)=v
aE= *_i32(a,uint32(l0))
aF=Fn876(m,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto c
}
aH= *(*int32)(unsafe.Add(a,_consts[1]))
T=aH
A: *(*int32)(unsafe.Add(a,_consts[1]))=T+1
aI=28089328
aJ= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+32
U=b+32
V=b+12
if V==0{goto B
}
*_i32(a,uint32(U)+4)=1
*_i32(a,uint32(U))=V
c=aJ
W=0
goto p
z:T=S
goto A
B:base.Wasm_trap_unreachable()
for{}
q:au= *_i64(a,uint32(l1)+8)
if au==0{goto C
}
g=p
av=au
D:q= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(l0)+4)
bp=int64(*_u32(a,uint32(l0)+16))
bq=base.I64_rem_u_s(av,bp)
X= *_i32(a,uint32(aL+base.I32_wrap_i64(bq)<<2))
if X==0{goto e
}
br= *_i64(a,uint32(l1)+8)
Y=X
E:f=Y+q
bs= *_i64(a,uint32(f)+96)
if bs!=br{goto f
}
w= *_i32(a,uint32(f)+104)
aM= *_i32(a,uint32(l1)+16)
if w!=aM{goto f
}
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
x=0
if w==x{B=x
goto k
}
y=f+108
z=l1+20
Z=w
F:aa=int32(*_u8(a,uint32(y)))
ab=int32(*_u8(a,uint32(z)))
if aa==ab{goto G
}
B=aa-ab
k:if B!=0{goto f
}
aw= *_i64(a,uint32(f)+8)
if aw!=0{goto H
}
I: *_i64(a,uint32(f)+56)=l5
bu= *_i64(a,uint32(q)+24)
K=1
*_i64(a,uint32(q)+24)=bu+K
bv= *_i64(a,uint32(f)+24)
*_i64(a,uint32(f)+24)=bv+K
bw= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f)+16)=bw+K
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
aN= *_i32(a,uint32(l0)+12)
aO=Fn954(m,l6,f,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
bx= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f)+16)=bx-1
n=d
o=e
goto b
C: *_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=p
*_i32(a,uint32(b)+236)=c
aK= *_i32(a,uint32(l1)+16)
J=Fn13773(m,l1+20,aK)
a=m.M
*_i64(a,uint32(l1)+8)=J
g=J
av=J
goto D
e:by= *_i64(a,uint32(q)+32)
*_i64(a,uint32(q)+32)=by+1
*_i32(a,uint32(b)+16)=l1
aQ=int32(*_u8(a,uint32(l1)+4))
if aQ&64==0{goto J
}
ae=6
K: *_i32(a,uint32(l2)+36)=1
*_i32(a,uint32(l2)+24)=l6
*_i32(a,uint32(b)+24)=ae
*_i32(a,uint32(l2)+28)=b+16
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
aS=Fn12021(m,l2,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
Fn13803(m,b+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aS!=0{n=d
o=e
goto b
}
aV= *(*int32)(unsafe.Add(a,_consts[4]))
if aV!=0{n=d
o=e
goto b
}
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
s=Fn934(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=int32(*_u8(a,uint32(l0)+48))
if aX==1{goto L
}
k=d
l=e
M: *_i64(a,uint32(b)+208)=k
*_i64(a,uint32(b)+216)=l
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
a4= *_i32(a,uint32(l0)+8)
a5= *_i32(a,uint32(l0)+12)
h=Fn950(m,a4,a5,l1,l6)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if h==0{n=k
o=l
goto b
}
*_i64(a,uint32(h)+56)=s
*_i64(a,uint32(h)+40)=s
*_i64(a,uint32(h)+32)=s
O=0
*_i64(a,uint32(h)+24)=O
*_i64(a,uint32(h))=O
*_i64(a,uint32(h)+8)=l4
*_i64(a,uint32(h)+48)=O
*_i64(a,uint32(b)+208)=k
*_i64(a,uint32(b)+216)=l
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
a7=Fn905(m,l0,h,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto N
}
bB= *_i64(a,uint32(h)+16)
*_i64(a,uint32(h)+16)=bB-1
n=k
o=l
goto b
f:ad= *_i32(a,uint32(f))
if ad!=0{Y=ad
goto E
}
goto e
G:A=1
ac=Z-A
if ac!=0{y=y+A
z=z+A
Z=ac
goto F
}
B=x
goto k
H:bt= *_i64(a,uint32(f)+32)
if bt+aw<l5{goto e
}
goto I
J:aR= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aR+1
ae=262
goto K
L: *_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
i= *_i32(a,uint32(l0))
af=Fn14000(m)
a=m.M
bz= *_i64(a,uint32(i)+96)
ax= *_i64(a,uint32(l1)+8)
if ax==0{goto O
}
u=e
ay=ax
P:if bz!=ay{goto g
}
aZ= *_i32(a,uint32(i)+104)
a0= *_i32(a,uint32(l1)+16)
if aZ!=a0{goto g
}
bA= *_i64(a,uint32(i)+112)
if bA!=s{goto g
}
a1= *_i32(a,uint32(i)+120)
if a1!=af{n=d
o=u
goto b
}
g:az= *_i64(a,uint32(l1)+8)
if az==0{goto Q
}
aA=d
aB=az
R: *_i64(a,uint32(i)+96)=aB
*_i32(a,uint32(i)+120)=af
*_i64(a,uint32(i)+112)=s
a3= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(i)+104)=a3
k=aA
l=u
goto M
O: *_i64(a,uint32(b)+216)=e
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
aY= *_i32(a,uint32(l1)+16)
L=Fn13773(m,l1+20,aY)
a=m.M
*_i64(a,uint32(l1)+8)=L
u=L
ay=L
goto P
Q: *_i64(a,uint32(b)+216)=u
*_i64(a,uint32(b)+208)=d
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
a2= *_i32(a,uint32(l1)+16)
N=Fn13773(m,l1+20,a2)
a=m.M
*_i64(a,uint32(l1)+8)=N
aA=N
aB=N
goto R
N: *_i64(a,uint32(b)+208)=k
*_i64(a,uint32(b)+216)=l
*_i64(a,uint32(b)+224)=g
*_i32(a,uint32(b)+236)=c
a9= *_i32(a,uint32(l0)+8)
Fn924(m,a9,h)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
n=k
o=l
goto b
r:be= *_i32(a,uint32(l0))
Fn37808(m,be)
a=m.M
goto s
i:goto y
d:ao=j+4
S:r= *_i32(a,uint32(ao))
if r==r{goto T
}
ap=r
U: *_i32(a,uint32(ao))=ap
if r!=r{goto S
}
if ai==0{goto l
}
if ah==0{goto l
}
*_i32(a,uint32(F)+80)=0
l:goto i
w:Fn37797(m)
a=m.M
goto x
j:if ah!=0{goto V
}
W:al=aj<<1&(t<<29)>>31&2147483647
am= *_i32(a,uint32(j)+12)
D= *_i32(a,uint32(j)+16)
*_i32(a,uint32(am))=D
an=28255056
if D==28255128{E=al
F=an
goto d
}
*_i32(a,uint32(D-4))=am
E=al
F=an
goto d
V: *(*int32)(unsafe.Add(a,_consts[5]))=j+16
goto W
T:ap=E
goto U
u:aq=int32(bC)
m.G0=b
ar= *_i32(a,uint32(aq+4))
G= *_i32(a,uint32(aq))
as=b+12
at= *_i32(a,uint32(G)+4)
if at==0{goto m
}
if as==0{goto m
}
bm= *_i32(a,uint32(G))
if bm==as{goto X
}
H=0
Y:if H!=0{goto Z
}
Fn14365(m,G,ar)
a=m.M
bo=m.ExcPending
if bo!=0{goto v
}
base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
X:H=at
goto Y
Z:bn= *_i32(a,uint32(b)+236)
bD= *_i64(a,uint32(b)+224)
bE= *_i64(a,uint32(b)+216)
bF= *_i64(a,uint32(b)+208)
Q=ar
v=bn
d=bF
e=bE
p=bD
R=H
goto n
}
func Fn937(m*base.Module,l0 int32)int32{a:=m.M
var p,aT,b,A,B,t,u,ab,C,D,aU,aV,aW,aX,aY,aZ int32
var a0,ac,ad,E,F,v,ae,a1,a2,af,ag,ah,c,d,e,f int32
var w,ai,aj,a3,G,ak,al,am,an,q,a4,a5,g,a6,H,a7 int32
var a8,a9,ba,bb,ao,bc,bd,ap,I,be,l,J,bf,aq,K,ar int32
var x,y,as,bg,bh,at,L,au,N,O,av,aw,bi,bj,P,ax int32
var n,ay,bk,bl,bm,h,Q,z,az,aA,bn,bo,bp,aB,aC,aD int32
var aE,R,aF,S,T,aG,r,aH,s,bq,br,U,bs,bt,bu,bv int32
var bw,bx,by,aI,bz,bA,aJ,aK,bB,bC,bD,j,k,i,V,W int32
var o,bE,bF,X,bG,aL,bH,aM,bI,bJ,bK,bL,aN,aO,Y,aP int32
var aQ,bM,Z,bN,bO,bP,bQ,bR,aR int32
var aS,bS,bT,aa,bU,bV,bW,bX int64
_,_,_=aZ,a1,bS
p=0
aT=m.G0
b=aT-384
m.G0=b
A=p
B=p
t=p
u=p
ab= -1
C=p
q:switch ab-1{case 0:ah=A
c=B
d=t
e=u
f=C
goto f
case 1:E=A
F=B
v=u
goto g
default:}
D= *(*int32)(unsafe.Add(a,_consts[6]))
aU= *(*int32)(unsafe.Add(a,_consts[1]))
if aU!=0{goto h
}
*_i32(a,uint32(b)+368)=t
*_i32(a,uint32(b)+376)=u
aV=C&1
*_u8(a,uint32(b)+375)=uint8(aV)
*_i32(a,uint32(b)+380)=D
aW= *_i32(a,uint32(D))
aX=Fn877(m,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto h
}
aR=0
r:m.G0=b+384
return aR
s:base.Wasm_trap_unreachable()
for{}
i:goto s
a:bL=int32(m.ExcTag)
bX=int64(m.ExcVals[0])
m.ExcPending=0
if bL==0{goto t
}
m.ExcPending=1
u:return 0
b: *_i32(a,uint32(b)+368)=k
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
o=V&1
*_u8(a,uint32(b)+375)=uint8(o)
bE= *_i32(a,uint32(l0)+32)
bF= *_i32(a,uint32(bE)+8)
if 0<bF{goto j
}
v: *(*int32)(unsafe.Add(a,_consts[0]))=i
if o!=0{aR=W
goto r
}
*_i32(a,uint32(b)+368)=k
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_u8(a,uint32(b)+375)=uint8(o)
Fn13860(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto i
w: *(*int32)(unsafe.Add(a,_consts[0]))=v
j=F
k=t
i=v
V=ae
W=0
goto b
f:if ah==0{goto x
}
aJ=0
*_i32(a,uint32(l0)+36)=aJ
*(*int32)(unsafe.Add(a,_consts[0]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
aK=f&1
*_u8(a,uint32(b)+375)=uint8(aK)
bB= *(*int32)(unsafe.Add(a,_consts[1]))
if bB==aJ{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[0]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(aK)
Fn13860(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto i
g:ae=base.B2i32(E==0)
if E!=0{goto w
}
a1=28089328
a2= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+16
af=b+16
ag=b+12
if ag==0{goto A
}
*_i32(a,uint32(af)+4)=1
*_i32(a,uint32(af))=ag
ah=0
c=F
d=a2
e=v
f=ae
goto f
h:aZ=28089328
a0= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+192
ac=b+192
ad=b+12
if ad!=0{*_i32(a,uint32(ac)+4)=2
*_i32(a,uint32(ac))=ad
E=0
F=D
v=a0
goto g
}
base.Wasm_trap_unreachable()
for{}
A:base.Wasm_trap_unreachable()
for{}
x:w=0
ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(ai)+128)
if aj==w{n=w
goto c
}
a3= *_i32(a,uint32(l0)+20)
G=aj
ak= -1
B:al=ak+1
if uint32(al)<=uint32(a3){goto C
}
an=G
q=w
D:a4= *_i32(a,uint32(l0)+24)
if uint32(a4)<=uint32(q){n=q
goto c
}
a5= *_i32(a,uint32(c))
g=an+a5
a6= *_i32(a,uint32(l0)+48)
if a6!=0{goto E
}
ap=1
F:I= *_i32(a,uint32(l0)+52)
if I!=0{goto G
}
av=ap
H:if av!=0{goto I
}
P=q
J:ax= *_i32(a,uint32(g))
if ax!=0{an=ax
q=P
goto D
}
n=P
c:ay=0
*_i32(a,uint32(l0)+36)=ay
bk= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bk+n
bl= *(*int32)(unsafe.Add(a,_consts[1]))
if bl==ay{goto K
}
L: *(*int32)(unsafe.Add(a,_consts[0]))=d
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
s=f&1
*_u8(a,uint32(b)+375)=uint8(s)
bq= *_i32(a,uint32(l0)+32)
br= *_i32(a,uint32(bq)+8)
if br<=0{j=c
k=d
i=e
V=f
W=n
goto b
}
U=0
M: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(s)
bs= *_i32(a,uint32(l0)+28)
bt= *_i32(a,uint32(l0)+32)
bu= *_i32(a,uint32(bt))
bv= *_i32(a,uint32(bu+U<<2))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(s)
bw=Fn938(m,l0,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(s)
Fn928(m,bs,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(s)
aI=U+1
bz= *_i32(a,uint32(l0)+32)
bA= *_i32(a,uint32(bz)+8)
if aI<bA{U=aI
goto M
}
j=c
k=d
i=e
V=f
W=n
goto b
C:am= *_i32(a,uint32(G+ai))
if am!=0{G=am
ak=al
goto B
}
n=w
goto c
E: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
H=f&1
*_u8(a,uint32(b)+375)=uint8(H)
a7= *_i32(a,uint32(l0)+40)
a8= *_i32(a,uint32(a7))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(H)
a9= *_i32(a,uint32(l0)+44)
ba= *_i32(a,uint32(g)+104)
bb= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(H)
ao=0
bc=Fn675(m,a8,g+108,ba,ao,ao,a9,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ap=int32(uint32(bc^-1)>>31)
goto F
G: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
be=f&1
*_u8(a,uint32(b)+375)=uint8(be)
l=g+88
aS= *_i64(a,uint32(l)+8)
if aS==0{goto N
}
aa=aS
O:J= *_i32(a,uint32(I)+16)
bf= *_i32(a,uint32(I)+12)
aq= *_i32(a,uint32(J+(bf|base.I32_wrap_i64(aa))<<2))
if aq== -1{goto P
}
K=aq+J
ar= *_i32(a,uint32(K)+24)
if ar==l{N=K
goto k
}
x=K
y=ar
Q:bU= *_i64(a,uint32(x)+16)
if bU!=aa{goto d
}
if y==0{goto d
}
as= *_i32(a,uint32(y)+16)
bg= *_i32(a,uint32(l)+16)
if as!=bg{goto d
}
bh=Fn37983(m,y+20,g+108,as)
a=m.M
if bh==0{N=x
goto k
}
d:at= *_i32(a,uint32(x)+12)
if at== -1{goto R
}
L=at+J
au= *_i32(a,uint32(L)+24)
if au!=l{x=L
y=au
goto Q
}
N=L
k:O=N
l:av=O
goto H
N:bS=Fn13772(m,l)
a=m.M
bT= *_i64(a,uint32(l)+8)
aa=bT
goto O
P:O=0
goto l
R:O=0
goto l
I: *_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
aw=f&1
*_u8(a,uint32(b)+375)=uint8(aw)
bi= *_i32(a,uint32(l0)+32)
Fn928(m,bi,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
*_u8(a,uint32(b)+375)=uint8(aw)
bV= *_i64(a,uint32(g)+16)
*_i64(a,uint32(g)+16)=bV+1
P=q+1
goto J
K:bm=f&1
*_u8(a,uint32(b)+375)=uint8(bm)
h= *_i32(a,uint32(c))
*_i32(a,uint32(b)+368)=d
*_i32(a,uint32(b)+376)=e
*_i32(a,uint32(b)+380)=c
Q=0
z= *_i32(a,uint32(h))
az=z&128
aA=z&15
if aA==Q{S=Q
T=Q
goto e
}
bn=28255056
bo= *(*int32)(unsafe.Add(a,_consts[2]))
if bo!=bn{goto S
}
T:bp= *(*int32)(unsafe.Add(a,_consts[3]))
aB= *_i32(a,uint32(h)+4)
if bp!=aB&1073741823{goto m
}
if z&3!=1{goto n
}
aC= *_i32(a,uint32(h)+20)
if aC==0{goto n
}
*_i32(a,uint32(h)+20)=aC-1
U:goto L
m:goto U
e:aG=h+4
V:r= *_i32(a,uint32(aG))
if r==r{goto W
}
aH=r
X: *_i32(a,uint32(aG))=aH
if r!=r{goto V
}
if aA==0{goto o
}
if az==0{goto o
}
*_i32(a,uint32(T)+80)=0
o:goto m
S:Fn37797(m)
a=m.M
goto T
n:if az!=0{goto Y
}
Z:aD=aB<<1&(z<<29)>>31&2147483647
aE= *_i32(a,uint32(h)+12)
R= *_i32(a,uint32(h)+16)
*_i32(a,uint32(aE))=R
aF=28255056
if R==28255128{S=aD
T=aF
goto e
}
*_i32(a,uint32(R-4))=aE
S=aD
T=aF
goto e
Y: *(*int32)(unsafe.Add(a,_consts[5]))=h+16
goto Z
W:aH=S
goto X
y:bC= *_i32(a,uint32(c))
Fn37808(m,bC)
a=m.M
goto z
j: *_i32(a,uint32(b)+368)=k
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_u8(a,uint32(b)+375)=uint8(o)
X= *_i32(a,uint32(l0)+32)
bG= *_i32(a,uint32(X)+8)
aL=bG-1
*_i32(a,uint32(X)+8)=aL
bH= *_i32(a,uint32(X))
aM= *_i32(a,uint32(bH+aL<<2))
*_i32(a,uint32(b)+368)=k
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_u8(a,uint32(b)+375)=uint8(o)
bW= *_i64(a,uint32(aM)+16)
*_i64(a,uint32(aM)+16)=bW-1
*_i32(a,uint32(b)+368)=k
*_i32(a,uint32(b)+376)=i
*_i32(a,uint32(b)+380)=j
*_u8(a,uint32(b)+375)=uint8(o)
bI= *_i32(a,uint32(l0)+32)
bJ= *_i32(a,uint32(bI)+8)
if 0<bJ{goto j
}
goto v
t:aN=int32(bX)
m.G0=b
aO= *_i32(a,uint32(aN+4))
Y= *_i32(a,uint32(aN))
aP=b+12
aQ= *_i32(a,uint32(Y)+4)
if aQ==0{goto p
}
if aP==0{goto p
}
bM= *_i32(a,uint32(Y))
if bM==aP{goto aa
}
Z=0
ab:if Z!=0{goto ac
}
Fn14365(m,Y,aO)
a=m.M
bR=m.ExcPending
if bR!=0{goto u
}
base.Wasm_trap_unreachable()
for{}
p:base.Wasm_trap_unreachable()
for{}
aa:Z=aQ
goto ab
ac:bN= *_i32(a,uint32(b)+380)
bO= *_i32(a,uint32(b)+376)
bP=int32(*_u8(a,uint32(b)+375))
bQ= *_i32(a,uint32(b)+368)
A=aO
B=bN
t=bQ
u=bO
ab=Z
C=bP
goto q
}
func Fn953(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,aw,ax,ay,c,az,aA,f,o,aB,O,aC,aD,p,P,aE int32
var aF,Q,aG,R,aH,S,T,u,aI,U,A,v,aJ,g,aK,i int32
var q,aL,d,V,aM,aN,aO,aP,r,aQ,W,e,aR,aS,b,aT int32
var aU,aV,X,B,aW,Y,aX,Z,aa,l,ab,C,aY,ac,ad,ae int32
var D,E,af,aZ,ag,a0,a1,a2,a3,F,a4,ah,a5,G,a6,ai int32
var aj,H,ak,I,a7,w,a8,a9,al,j,s,ba,k,am,bb,bc int32
var bd,be,bf,J,an,bg,ao,bh,n,K,h,bi,bj,bk,bl,bm int32
var L,x,y,bn int32
var z,bo,bp,ap,aq,ar,bq,br,bs,bt,bu,bv,bw,t,bx,as int64
var at,au,av,by,bz int64
_,_,_=aO,aU,bj
N=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto k
}
ay=m.G0
c=ay-16
m.G0=c
az=int32(*_u8(a,uint32(l1)+8))
if 6<=uint32(az){goto l
}
m:m.G0=c+16
return
k:base.Wasm_trap_unreachable()
for{}
n:base.Wasm_trap_unreachable()
for{}
l:aA=int32(*_u8(a,uint32(l0)+9))
if aA==1{goto o
}
aD=int32(*_u8(a,uint32(l0)+8))
if aD!=1{g=N
goto e
}
p=l0+88
z=int64(*_u32(a,uint32(l1)))
P=0
aE=int32(*_u8(a,uint32(p)+8))
if aE&4!=0{goto p
}
R= *_i32(a,uint32(p)+16)
aH= *_i32(a,uint32(p)+12)
S= *_i32(a,uint32(R+(aH|base.I32_wrap_i64(z))<<2))
if S== -1{A=P
goto c
}
T=S
q:u=T+R
bp= *_i64(a,uint32(u)+16)
if bp!=z{goto f
}
aI= *_i32(a,uint32(u)+24)
if aI!=0{goto f
}
v=u
g:if v==0{g=N
goto e
}
aJ= *_i32(a,uint32(v))
g=aJ
e:aK=int32(*_u8(a,uint32(l1)+8))
switch aK-7{case 0:goto r
case 1,2:goto n
case 3:goto s
default:}
if g!=0{r=g
goto h
}
i= *_i32(a,uint32(l1))
q= *_i32(a,uint32(i)+16)
ap= *_i64(a,uint32(i)+8)
if ap==0{goto t
}
ar=ap
u:d= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=d+(q+28)&-8
*_i32(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=ar
*_i32(a,uint32(d))=1
*_i32(a,uint32(d)+4)=134
V=d+20
if q!=0{goto v
}
w:aM=0
*_u8(a,uint32(q+V))=uint8(aM)
aN=int32(*_u8(a,uint32(l0)+8))
if aN!=1{r=d
goto h
}
*_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=d
aO=Fn13300(m,l0+88,base.I64_extend_i32_u(i),c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
r=d
h: *_i32(a,uint32(l1))=r
aQ=int32(*_u8(a,uint32(r)+4))
if aQ&64!=0{goto x
}
W=262
y:x=r
y=W
d: *_i32(a,uint32(l1)+8)=y
bn= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1))=x-bn
goto m
o:f= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+24)=f+(o+28)&-8
*_i32(a,uint32(f)+16)=o
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
aB= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(f)+4)=134
O=f+20
if o!=0{goto z
}
A:aC=0
*_u8(a,uint32(o+O))=uint8(aC)
*_i32(a,uint32(l1))=f
x=f
y=13
goto d
z:base.MemoryCopy(m,O,aB,o)
goto A
c:v=A
goto g
p:bo=int64(*_u32(a,uint32(p)+20))
if uint64(z)<uint64(bo){goto B
}
C:v=0
goto g
B:aF= *_i32(a,uint32(p)+16)
Q=aF+base.I32_wrap_i64(z)<<4
aG=int32(*_u8(a,uint32(Q)+8))
if aG!=0{A=Q
goto c
}
goto C
D:A=P
goto c
f:U= *_i32(a,uint32(u)+12)
if U!= -1{T=U
goto q
}
goto D
s:if g==0{goto E
}
L=g
F: *_i32(a,uint32(l1))=L
x=L
y=778
goto d
r:if g!=0{n=g
goto b
}
e= *_i32(a,uint32(l1))
aR= *_i32(a,uint32(e)+24)
if aR==0{goto G
}
b= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=b+56
bq= *_i64(a,uint32(e)+48)
*_i64(a,uint32(b)+48)=bq
br= *_i64(a,uint32(e)+40)
*_i64(a,uint32(b)+40)=br
bs= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+32)=bs
bt= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=bt
bu= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=bu
bv= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=bv
bw= *_i64(a,uint32(e))
*_i64(a,uint32(b))=bw
aT=int32(*_u8(a,uint32(l0)+8))
if aT==1{goto H
}
I: *_i32(a,uint32(b)+48)=501
*_i64(a,uint32(b))=579820584961
X= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=X|16
B= *_i32(a,uint32(b)+20)
if B==0{goto J
}
*_i32(a,uint32(b)+32)= -1
*_i64(a,uint32(b)+40)=0
aW= *_i32(a,uint32(b)+12)
Y=aW<<2
aX= *_i32(a,uint32(b)+16)
Z=Y+aX
aa=0-Y
l= *_i32(a,uint32(l0)+24)
if X&4!=0{goto K
}
G=aa+B<<5
*_i32(a,uint32(l0)+24)=l+(G+4)&-8
if G!=0{goto L
}
M:a6= *_i32(a,uint32(b)+12)
ai=l-a6<<2
*_i32(a,uint32(b)+16)=ai
aj= *_i32(a,uint32(b)+20)
if aj!=0{goto N
}
ao=ai
O:bh= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+16)=ao-bh
n=b
b: *_i32(a,uint32(l1))=n
x=n
y=775
goto d
t:aL= *_i32(a,uint32(i)+16)
aq=Fn13773(m,i+20,aL)
a=m.M
*_i64(a,uint32(i)+8)=aq
ar=aq
goto u
v:base.MemoryCopy(m,V,i+20,q)
goto w
a:return
x:W=6
goto y
G:aS= *_i32(a,uint32(l0)+20)
n=aS
goto b
H: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
aU=Fn13300(m,l0+88,base.I64_extend_i32_u(e),c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto I
J: *_i64(a,uint32(b)+40)=0
*_i64(a,uint32(b)+8)= -8589934584
*_i32(a,uint32(b)+16)=10387576
n=b
goto b
K:ab=4
C=aa+B<<(uint(ab)%32)
*_i32(a,uint32(l0)+24)=l+(C+ab)&-8
if C!=0{goto P
}
Q:aY= *_i32(a,uint32(b)+12)
ac=l-aY<<2
*_i32(a,uint32(b)+16)=ac
ad= *_i32(a,uint32(b)+20)
if ad!=0{goto R
}
ah=ac
S:a5= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+16)=ah-a5
n=b
goto b
P:base.MemoryCopy(m,l,Z,C)
goto Q
R:ae=0
D=ae
E=ae
t=1
af=ad
T:aZ= *_i32(a,uint32(b)+16)
ag=aZ+D
a0=int32(*_u8(a,uint32(ag+8)))
if a0!=0{goto U
}
F=af
V:if uint64(t)<uint64(base.I64_extend_i32_u(F)){D=D+16
E=E+1
t=t+1
af=F
goto T
}
a4= *_i32(a,uint32(b)+16)
ah=a4
goto S
U:a1= *_i32(a,uint32(b)+32)
if a1== -1{goto W
}
X:bx= *_i64(a,uint32(b)+40)
if bx<=t-1{goto Y
}
Z:Fn953(m,l0,ag)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+20)
F=a3
goto V
W: *_i32(a,uint32(b)+32)=E
goto X
Y: *_i64(a,uint32(b)+40)=t
goto Z
L:base.MemoryCopy(m,l,Z,G)
goto M
N:H=16
ak=aj
I=0
aa:a7= *_i32(a,uint32(b)+16)
w=a7+H
a8=int32(*_u8(a,uint32(w-8)))
if a8!=0{goto ab
}
J=ak
ac:an=I+1
if uint32(an)<uint32(J){H=H+32
ak=J
I=an
goto aa
}
bg= *_i32(a,uint32(b)+16)
ao=bg
goto O
ab:a9= *_i32(a,uint32(b)+32)
if a9== -1{goto ad
}
ae:al=w+8
j= *_i32(a,uint32(al))
if j!=0{goto af
}
av= *_i64(a,uint32(w))
by= *_i64(a,uint32(b)+40)
if av<by{goto i
}
*_i64(a,uint32(b)+40)=av+1
i:Fn953(m,l0,w-16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+20)
J=bf
goto ac
ad: *_i32(a,uint32(b)+32)=I
goto ae
af:s= *_i32(a,uint32(j)+16)
as= *_i64(a,uint32(j)+8)
if as==0{goto ag
}
au=as
ah:k= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=k+(s+28)&-8
*_i32(a,uint32(k)+16)=s
*_i64(a,uint32(k)+8)=au
*_i32(a,uint32(k))=1
*_i32(a,uint32(k)+4)=134
am=k+20
if s!=0{goto ai
}
aj:bb=0
*_u8(a,uint32(s+am))=uint8(bb)
bc= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(al))=k-bc
bd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bd& -17
goto i
ag:ba= *_i32(a,uint32(j)+16)
at=Fn13773(m,j+20,ba)
a=m.M
*_i64(a,uint32(j)+8)=at
au=at
goto ah
ai:base.MemoryCopy(m,am,j+20,s)
goto aj
E:K= *_i32(a,uint32(l1))
h= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=h+32
bi=int32(*_u8(a,uint32(l0)+8))
if bi==1{goto ak
}
j: *_i32(a,uint32(h)+24)=0
*_i64(a,uint32(h))=661424963585
bz= *_i64(a,uint32(K)+8)
bl= *_i32(a,uint32(K)+16)
*_i32(a,uint32(h)+16)=bl
*_i64(a,uint32(h)+8)=bz
Fn953(m,l0,h+8)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
L=h
goto F
ak: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=h
bj=Fn13300(m,l0+88,base.I64_extend_i32_u(K),c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto j
goto j
}
func Fn1012(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,b5,b,ay,az,b6,g,aA,X,k,z,b7,aB,b8,Y,Z int32
var aC,aD,aE,A,aF,B,aG,b9,ca,aH,aI,aJ,aK,cb,cc,cd int32
var ce,aL,aM,cf,aN,aO,cg,ch,ci,aP,c,cj,ck,h,aQ,aa int32
var aR,aS,aT,cl,cm,d,aU,ab,cn,aV,co,cp,aW,cq,cr,cs int32
var ct,cu,ac,cv,i,cw,q,l,r,s,aX,ad,C,n,cx,aY int32
var aZ,a0,cy,cz,cA,a1,cB,ae,af,a2,a3,a4,D,w,ag,cC int32
var cD,a5,cE,E,a6,cF,a7,ah,F,o,cG,a8,a9,ba,cH,cI int32
var cJ,bb,cK,ai,aj,bc,bd,be,G,x,ak,cL,cM,bf,cN,H int32
var bg,cO,bh,I,cP,J,p,cQ,bi,bj,bk,cR,cS,cT,bl,cU int32
var al,am,bm,bn,bo,K,y,an,cV,cW,bp,cX,L,bq,cY,br int32
var bs,cZ,N,c0,c1,c2,c3,c4,O,ao,c5,c6,bt,c7,P,bu int32
var c8,bv,c9,da,bw,bx,by,ap,bz,db,dc,dd,de,df,Q,aq int32
var dg,dh,bA,di,R,bB,dj,dk,dl,dm,dn,do,dp,dq,j,dr int32
var ds,t,dt,ar,du,bC,S,as,dv,bD,dw,dx,bE,T,bF,dy int32
var u,v,bG,dz,at,bH,bI,dA,bJ,dB,bK,bL,bM,U,bN,V int32
var bO,bP,bQ,bR,bS,bT,e,f,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var au,av,aw,ax,dC int32
var b2,dD,dE,dF,b3,b4,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP int64
_,_=c3,de
W=0
b2=0
b5=m.G0
b=b5-80
m.G0=b
*_i32(a,uint32(b)+72)=W
*_i64(a,uint32(b)+64)=b2
*_i64(a,uint32(b)+56)=b2
ay= *_i32(a,uint32(l0)+28)
if uint32(ay-3)<=4294967293{goto w
}
g=l0+48
aA=int32(*_u8(a,uint32(l0)+56))
if aA==8{goto x
}
aH=aA
y:aI=aH&255
if aI!=6{goto z
}
ck= *_i32(a,uint32(g))
*_i32(a,uint32(b)+72)=ck
A:h=0
e:aQ=1
if ay==aQ{d=aQ
goto f
}
aa=l0- -64
aR=int32(*_u8(a,uint32(l0)+72))
if aR!=4{goto B
}
dE= *_i64(a,uint32(aa))
*_i64(a,uint32(b)+56)=dE
d=0
f:aU=0
*_i32(a,uint32(b)+52)=aU
ab= *_i32(a,uint32(b)+72)
dF= *_i64(a,uint32(b)+64)
*_i32(a,uint32(b)+76)=aU
if h!=0{goto C
}
if ab==0{goto D
}
aW=ab+20
cq= *_i32(a,uint32(ab)+16)
cr=Fn1060(m,b+52,aW,aW+cq,0,b+76,1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto E
}
cu= *_i32(a,uint32(b)+76)
ac=cu
F:if 0<=ac{i=ac
goto s
}
*_i32(a,uint32(b)+16)=2147483647
Fn11511(m,1,9102204,b+16)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
c:if h!=0{goto g
}
Fn1045(m,b+52)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
g:m.G0=b+80
return
h:Fn11503(m,ax,av,0,aw,au)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto g
w:az=1
Fn11502(m,az,2)
a=m.M
b6=m.ExcPending
if b6==0{au=W
av=W
aw=0
ax=az
goto h
}
a:return
x:X= *_i32(a,uint32(g))
k= *(*int32)(unsafe.Add(a,_consts[8]))
if k==0{h=X
goto e
}
z= *_i32(a,uint32(X)+16)
if z==k{h=X
goto e
}
b7=int32(*_u8(a,uint32(k)+16))
if b7&1!=0{goto G
}
aE=z
H:A= *_i32(a,uint32(aE)+8)
aF=base.B2i32(A==k)
if A==k{B=aF
goto i
}
if A!=0{aE=A
goto H
}
B=aF
i:aG=B
I:if aG!=0{goto J
}
ca=int32(*_u8(a,uint32(l0)+56))
aH=ca
goto y
G:aB= *_i32(a,uint32(z)+312)
if aB==0{goto K
}
b8= *_i32(a,uint32(z)+328)
Y=b8
Z=aB-1
L:aC= *_i32(a,uint32(Y))
aD=base.B2i32(aC==k)
if aC==k{B=aD
goto i
}
if Z!=0{Y=Y+4
Z=Z-1
goto L
}
B=aD
goto i
K:aG=0
goto I
J:b9= *_i32(a,uint32(g))
h=b9
goto e
z:if aI==4{goto M
}
aK=1
cb=Fn11533(m,g,b+72,b- -64,aK)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{goto A
}
cd= *(*int32)(unsafe.Add(a,_consts[8]))
ce= *_i32(a,uint32(cd)+4)
aL=int32(*_u8(a,uint32(g)+8))
if aL==10{goto N
}
aN=g
aO=aL
O:switch aO&255-2{case 0:goto P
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
default:aP=8793884
}
ae:c=aP
b: *_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=ce
Fn11510(m,1,8757232,b+32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
au=g
av=1
aw=0
ax=aK
goto h
M:aJ=0
*_i32(a,uint32(b)+72)=aJ
dD= *_i64(a,uint32(g))
*_i64(a,uint32(b)+64)=dD
h=aJ
goto e
ac:aP=8787396
goto ae
Q:c=8879606
goto b
P:c=8905609
goto b
X:base.Wasm_trap_unreachable()
for{}
ad:c=8524527
goto b
ab:c=9023364
goto b
aa:c=9017202
goto b
U:c=8423666
goto b
Z:c=8952703
goto b
Y:c=8952984
goto b
W:c=8987399
goto b
T:c=8850815
goto b
S:c=8524692
goto b
R:c=8482294
goto b
V:cg= *_i32(a,uint32(aN))
ch= *_i32(a,uint32(cg)+16)
ci= *_i32(a,uint32(ch)+4)
c=ci+20
goto b
N:aM= *_i32(a,uint32(g))
cf=int32(*_u8(a,uint32(aM)+16))
aN=aM+8
aO=cf
goto O
af:aT=2
cl=Fn11526(m,aa,b+56,aT)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{au=aa
av=aT
aw=aS
ax=9
goto h
}
d=0
goto f
B:aS=1
if aR!=aS{goto af
}
*_i64(a,uint32(b)+56)=0
d=1
goto f
d:if h==0{goto ag
}
ah:dp= *_i32(a,uint32(b)+48)
dq= *_i32(a,uint32(b)+44)
j= *(*int32)(unsafe.Add(a,_consts[8]))
dr= *_i32(a,uint32(j)+24)
ds= *_i32(a,uint32(j)+16)
t=Fn11462(m,(dr-int32(uint32(ds^-1)>>30)&1)<<4- -64)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
b4=0
*_i64(a,uint32(t)+8)=b4
*_i64(a,uint32(t))=b4
ar=t+16
Fn13598(m,ar,j)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bC=0
*_i32(a,uint32(ar)+24)=bC
S= *_i32(a,uint32(j)+24)
if S==bC{goto j
}
as=t+48
dv=int32(*_u8(a,uint32(j)+19))
if dv&2==0{goto t
}
bD= *_i32(a,uint32(j)+216)
if bD==0{goto t
}
dw= *(*int32)(unsafe.Add(a,_consts[9]))
dx= *_i32(a,uint32(dw+bD))
bE=dx
ai:T= *_i32(a,uint32(bE))
bF=T+S<<4
dy=int32(*_u8(a,uint32(j)))
if dy!=1{goto aj
}
bM=S&3
if bM!=0{goto ak
}
bS=as
bT=T
al:if uint32((S-1)&268435455)<3{goto j
}
e=bS
f=bT
am:dI= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=dI
dJ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=dJ
bU=24
dK= *_i64(a,uint32(f+bU))
*_i64(a,uint32(e+bU))=dK
bV=16
dL= *_i64(a,uint32(f+bV))
*_i64(a,uint32(e+bV))=dL
bW=40
dM= *_i64(a,uint32(f+bW))
*_i64(a,uint32(e+bW))=dM
bX=32
dN= *_i64(a,uint32(f+bX))
*_i64(a,uint32(e+bX))=dN
bY=48
dO= *_i64(a,uint32(f+bY))
*_i64(a,uint32(e+bY))=dO
bZ=56
dP= *_i64(a,uint32(f+bZ))
*_i64(a,uint32(e+bZ))=dP
b0= -64
b1=f-b0
if b1!=bF{e=e-b0
f=b1
goto am
}
j: *_i32(a,uint32(t)+4)=dq
*_i32(a,uint32(t)+8)=dp
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ar
goto g
s:b3= *_i64(a,uint32(b)+56)
if 2147483648<=uint64(b3){goto an
}
*_i32(a,uint32(b)+48)=0
q=base.I32_wrap_i64(b3)
*_i32(a,uint32(b)+44)=q
l= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l-8))
s= *_i32(a,uint32(b)+52)
switch l2-2{case 0:goto ao
case 1:goto ap
case 2:goto aq
case 3:goto ar
case 4,5,6,7,8,9:goto as
case 10:goto at
default:}
if d!=0{goto au
}
C=q
av:n=Fn1030(m,r,s,C)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aY= *_i32(a,uint32(n)+4)
if uint32(C)<uint32(aY){goto aw
}
aZ=aY
ax: *_i32(a,uint32(n)+4)=aZ
*_i32(a,uint32(b)+48)=n
a0=1
cy= *(*int32)(unsafe.Add(a,_consts[10]))
if n==cy{D=a0
goto k
}
cz= *_i32(a,uint32(n))
cA= *_i32(a,uint32(n)+4)
a1=cz+cA
if a1==0{D=a0
goto k
}
cB= *_i32(a,uint32(n)+8)
ae=cB
af=a1-1
ay:a2=int32(*_u8(a,uint32(ae)))
a3=base.B2i32(a2==0)
if a2!=0{D=a3
goto k
}
a4=1
if af!=0{ae=ae+a4
af=af-a4
goto ay
}
D=a3
k:w= *_i32(a,uint32(b)+48)
if D!=0{goto az
}
aA:ag= *_i32(a,uint32(w)+4)
if ag==0{goto l
}
cC= *_i32(a,uint32(w)+8)
cD= *_i32(a,uint32(w))
a5=cC+cD
cE=int32(*_u8(a,uint32(a5+ag-1)))
if cE!=0{goto l
}
E=ag-1
aB: *_i32(a,uint32(w)+4)=E
a6=E-1
cF=int32(*_u8(a,uint32(a6+a5)))
if cF!=0{goto l
}
if E!=0{E=a6
goto aB
}
l:goto d
C:cn= *_i32(a,uint32(h-8))
*_i32(a,uint32(b)+52)=cn
aV= *_i32(a,uint32(h-12))
*_i32(a,uint32(b)+76)=aV
ac=aV
goto F
D:co=Fn1042(m,dF)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b)+52)=co
i=0
goto s
E:Fn11511(m,1,9057686,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto c
an: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9102204,b)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto c
at:dk= *_i32(a,uint32(l-12))
dl=Fn1013(m,r,s,b+48,dk,b+44,d,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl!= -1{goto d
}
goto c
aC:Q= *_i32(a,uint32(b)+48)
aq= *_i32(a,uint32(Q)+4)
if aq==0{goto m
}
dg= *_i32(a,uint32(Q)+8)
dh= *_i32(a,uint32(Q))
bA=dg+dh
di=int32(*_u8(a,uint32(bA+aq-1)))
if di!=0{goto m
}
R=aq-1
aD: *_i32(a,uint32(Q)+4)=R
bB=R-1
dj=int32(*_u8(a,uint32(bB+bA)))
if dj!=0{goto m
}
if R!=0{R=bB
goto aD
}
m:goto d
as:base.Wasm_trap_unreachable()
for{}
ar:if d!=0{goto aE
}
bz=q
aF:db=Fn1038(m,r,s,b+48,bz)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db!=0{goto aC
}
dd= *(*int32)(unsafe.Add(a,_consts[11]))
de=Fn11991(m,dd,0,8698476,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto c
aq:if d==0{N=q
goto u
}
br= *_i32(a,uint32(l-12))
bs=br+10
*_i32(a,uint32(b)+44)=bs
if uint32(br)<2147483638{N=bs
goto u
}
Fn13880(m,8959521,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto c
ap:if d==0{J=q
goto v
}
bh= *_i32(a,uint32(l-12))
I=bh+i
*_i32(a,uint32(b)+44)=I
if base.B2i32(0<=I)&base.B2i32(uint32(bh)<=uint32(I))!=0{J=I
goto v
}
Fn13880(m,8959521,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto c
ao:if d!=0{goto aG
}
F=q
aH:o=Fn1061(m,r,s,F)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
a8= *_i32(a,uint32(o)+4)
if uint32(F)<uint32(a8){goto aI
}
a9=a8
aJ: *_i32(a,uint32(o)+4)=a9
*_i32(a,uint32(b)+48)=o
ba=1
cH= *(*int32)(unsafe.Add(a,_consts[10]))
if o==cH{G=ba
goto n
}
cI= *_i32(a,uint32(o))
cJ= *_i32(a,uint32(o)+4)
bb=cI+cJ
if bb==0{G=ba
goto n
}
cK= *_i32(a,uint32(o)+8)
ai=cK
aj=bb-1
aK:bc=int32(*_u8(a,uint32(ai)))
bd=base.B2i32(bc==0)
if bc!=0{G=bd
goto n
}
be=1
if aj!=0{ai=ai+be
aj=aj-be
goto aK
}
G=bd
n:x= *_i32(a,uint32(b)+48)
if G!=0{goto aL
}
aM:ak= *_i32(a,uint32(x)+4)
if ak==0{goto o
}
cL= *_i32(a,uint32(x)+8)
cM= *_i32(a,uint32(x))
bf=cL+cM
cN=int32(*_u8(a,uint32(bf+ak-1)))
if cN!=0{goto o
}
H=ak-1
aN: *_i32(a,uint32(x)+4)=H
bg=H-1
cO=int32(*_u8(a,uint32(bg+bf)))
if cO!=0{goto o
}
if H!=0{H=bg
goto aN
}
o:goto d
au:aX= *_i32(a,uint32(l-12))
if uint32(i)<uint32(aX){goto aO
}
ad=i
aP: *_i32(a,uint32(b)+44)=ad
C=ad
goto av
aO:ad=aX
goto aP
aw:aZ=C
goto ax
az: *_i32(a,uint32(w)+16)=0
goto aA
aG:a7= *_i32(a,uint32(l-12))
if uint32(i)<uint32(a7){goto aQ
}
ah=i
aR: *_i32(a,uint32(b)+44)=ah
F=ah
goto aH
aQ:ah=a7
goto aR
aI:a9=F
goto aJ
aL: *_i32(a,uint32(x)+16)=0
goto aM
v:p=Fn1054(m,r,s,J)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
bi= *_i32(a,uint32(p)+4)
if uint32(J)<uint32(bi){goto aS
}
bj=bi
aT: *_i32(a,uint32(p)+4)=bj
*_i32(a,uint32(b)+48)=p
bk=1
cR= *(*int32)(unsafe.Add(a,_consts[10]))
if p==cR{K=bk
goto p
}
cS= *_i32(a,uint32(p))
cT= *_i32(a,uint32(p)+4)
bl=cS+cT
if bl==0{K=bk
goto p
}
cU= *_i32(a,uint32(p)+8)
al=cU
am=bl-1
aU:bm=int32(*_u8(a,uint32(al)))
bn=base.B2i32(bm==0)
if bm!=0{K=bn
goto p
}
bo=1
if am!=0{al=al+bo
am=am-bo
goto aU
}
K=bn
p:y= *_i32(a,uint32(b)+48)
if K!=0{goto aV
}
aW:an= *_i32(a,uint32(y)+4)
if an==0{goto q
}
cV= *_i32(a,uint32(y)+8)
cW= *_i32(a,uint32(y))
bp=cV+cW
cX=int32(*_u8(a,uint32(bp+an-1)))
if cX!=0{goto q
}
L=an-1
aX: *_i32(a,uint32(y)+4)=L
bq=L-1
cY=int32(*_u8(a,uint32(bq+bp)))
if cY!=0{goto q
}
if L!=0{L=bq
goto aX
}
q:goto d
aS:bj=J
goto aT
aV: *_i32(a,uint32(y)+16)=0
goto aW
u:c0=Fn1036(m,r,s,b+48,N)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0==0{goto aY
}
O= *_i32(a,uint32(b)+48)
ao= *_i32(a,uint32(O)+4)
if ao==0{goto r
}
c5= *_i32(a,uint32(O)+8)
c6= *_i32(a,uint32(O))
bt=c5+c6
c7=int32(*_u8(a,uint32(bt+ao-1)))
if c7!=0{goto r
}
P=ao-1
aZ: *_i32(a,uint32(O)+4)=P
bu=P-1
c8=int32(*_u8(a,uint32(bu+bt)))
if c8!=0{goto r
}
if P!=0{P=bu
goto aZ
}
r:if d==0{goto d
}
bv=10
c9= *_i32(a,uint32(b)+48)
da= *_i32(a,uint32(c9)+4)
bw=N-da
if uint32(bv)<=uint32(bw){goto a0
}
bx=bw
a1: *_i32(a,uint32(b)+44)=N-bx
goto d
aY:c2= *(*int32)(unsafe.Add(a,_consts[11]))
c3=Fn11991(m,c2,0,8698491,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto c
a0:bx=bv
goto a1
aE:by= *_i32(a,uint32(l-12))
if uint32(i)<uint32(by){goto a2
}
ap=i
a3: *_i32(a,uint32(b)+44)=ap
bz=ap
goto aF
a2:ap=by
goto a3
ag:Fn1045(m,b+52)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto ah
t:bE=j+32
goto ai
aj:u=as
v=T
a4:bG=4
dz= *_i32(a,uint32(v+bG))
at= *_i32(a,uint32(v))
bH=8
bI= *_i32(a,uint32(v+bH))
*_i32(a,uint32(u+bH))=bI
*_i32(a,uint32(u+bG))=dz
*_i32(a,uint32(u))=at
if bI&65280!=0{goto a5
}
a6:bJ=12
dB= *_i32(a,uint32(v+bJ))
*_i32(a,uint32(u+bJ))=dB
bK=16
bL=v+bK
if bL!=bF{u=u+bK
v=bL
goto a4
}
goto j
a5:dA= *_i32(a,uint32(at))
*_i32(a,uint32(at))=dA+1
goto a6
ak:U=as
bN=bM
V=T
a7:dG= *_i64(a,uint32(V)+8)
*_i64(a,uint32(U)+8)=dG
dH= *_i64(a,uint32(V))
*_i64(a,uint32(U))=dH
bO=16
bP=U+bO
bQ=V+bO
bR=bN-1
if bR!=0{U=bP
bN=bR
V=bQ
goto a7
}
bS=bP
bT=bQ
goto al
}
func Fn2591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,a9,b,ba,bb,bc,bd,be,bf,bg,c,bh,bi,bj,ag,ah int32
var bk,p,ai,aj,ak,C,al,j,am,an,ao,ap,D,E,F,q int32
var G,aq,ar,H,I,as,at,J,au,av,aw,K,bl,ax,L,N int32
var bm,ay,bn,bo,bp,az,aA,e,g,aB,r,aC,bq,br,aD,aE int32
var O,aF,aG,aH,P,aI,aJ,aK,Q,aL,s,aM,R,bs,S,k int32
var aN,t,aO,aP,u,aQ,l,T,v,w,U,bt,aR,bu,aS,bv int32
var bw,bx,by,aT,bz,aU,V,aV,bA,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,W,aW,X,h,Y,aX,i,f,Z,aY,bK,bL,bM,aZ int32
var bN,a0,aa,a1,bO,x,y,ab,bP,bQ,a2,bR,bS,bT,bU,bV int32
var a3,ac,a4,ad,a5,bW,bX,bY,bZ,a6,a7,b0,ae,af,b1,n int32
var o,z,a8,b2,A,B int32
_=bC
d=0
a9=m.G0
b=a9-48
m.G0=b
*_i32(a,uint32(b)+12)=d
if l3<=d{A=b
B=d
goto d
}
if l4<=0{A=b
B=d
goto d
}
ba=Fn2590(m,l0,b+44,b+40,b+28,b+20,b+16,b+36,b+32,b+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{n=b
goto c
}
bc= *_i32(a,uint32(b)+16)
if uint32(bc-3)<=1{goto l
}
bf=Fn2711(m,l3,l4)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=bf
m:if c==0{n=b
goto c
}
bh= *_i32(a,uint32(b)+20)
bi=Fn2583(m,l0,c,base.B2i32(bh==2))
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto e
}
ag= *_i32(a,uint32(b)+36)
ah= *_i32(a,uint32(b)+32)
bk= *_i32(a,uint32(b)+16)
switch bk-2{case 0,2:goto n
default:az=ah
aA=ag
e=d
g=d
aB=d
}
o:r= *_i32(a,uint32(b)+28)
aC=base.I32_div_s(l1,r)
bq=Fn2657(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aD=base.I32_div_s(l2,r)
aE=0
if aE<aD{goto p
}
O=aE
q:aF=l2+l4
aG=base.I32_div_s(aF,r)
aH=az-1
if aG<aH{goto r
}
P=aH
s:if O<=P{goto t
}
u:if e!=0{goto v
}
g:if g==0{o=b
z=c
goto h
}
Fn11415(m,g)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
o=b
z=c
h:a8= *_i32(a,uint32(o)+12)
if a8==0{A=o
B=z
goto d
}
Fn11415(m,a8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
A=o
B=z
d:m.G0=A+48
return B
c:o=n
z=0
goto h
a:return 0
l:bd=Fn2712(m,l3,l4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=bd
goto m
i:if af==0{n=ae
goto c
}
Fn11415(m,af)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
n=ae
goto c
j:Fn11415(m,a6)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
ae=b
af=a7
goto i
w:Fn2713(m,c)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
a6=N
a7=0
goto j
e:Fn2713(m,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
n=b
goto c
n:p=ah*ag
if 0<p{goto x
}
aw=1
y:K= *_i32(a,uint32(b)+28)
bl= *_i32(a,uint32(c)+uint32(_consts[12]))
if bl!=0{goto z
}
ax=K
A:L=ax*K
if L<=0{goto e
}
N=Fn11475(m,L,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if N==0{goto e
}
ay=Fn11475(m,aw,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ay==0{goto w
}
bo= *_i32(a,uint32(b)+32)
bp= *_i32(a,uint32(b)+36)
az=bo
aA=bp
e=N
g=ay
aB=L
goto o
x:ai=p&3
aj=0
ak= *_i32(a,uint32(b)+12)
if 4<=uint32(p){goto B
}
aq=aj
ar=d
C:H=aq
I=ar<<3+ak+4
as=ai
D:at= *_i32(a,uint32(I))
if H<at{goto E
}
J=H
F:au=as-1
if au!=0{H=J
I=I+8
as=au
goto D
}
av=J
G:aw=av+1
goto y
B:C=aj
al=d
j=ak+28
H:am= *_i32(a,uint32(j))
an= *_i32(a,uint32(j-8))
ao= *_i32(a,uint32(j-16))
ap= *_i32(a,uint32(j-24))
if C<ap{goto I
}
D=C
J:if D<ao{goto K
}
E=D
L:if E<an{goto M
}
F=E
N:if F<am{goto O
}
q=F
P:G=al+4
if p&2147483644!=G{C=q
al=G
j=j+32
goto H
}
if ai==0{av=q
goto G
}
aq=q
ar=G
goto C
I:D=ap
goto J
K:E=ao
goto L
M:F=an
goto N
O:q=am
goto P
E:J=at
goto F
z:ax=K<<2
goto A
p:O=aD
goto q
r:P=aG
goto s
t:aI=l1+l3
aJ=base.I32_div_s(aI,r)
aK=aA-1
if aJ<aK{goto Q
}
Q=aK
R:aL=0
if aL<aC{goto S
}
s=aL
T:aM=2
R=0
bs= *_i32(a,uint32(b)+12)
S=R
k=O
U:if s<=Q{goto V
}
a5=S
W:if k!=P{S=a5
k=k+1
goto U
}
goto u
Q:Q=aJ
goto R
S:s=aC
goto T
V:aN= *_i32(a,uint32(b)+28)
t=aN*k
aO=t+aN
aP= *_i32(a,uint32(b)+40)
if aO<aP{goto X
}
u=aP
Y:aQ=S
l=s
T=s<<(uint(aM)%32)
Z:v= *_i32(a,uint32(b)+28)
w=v*l
U= *_i32(a,uint32(b)+44)
bt= *_i32(a,uint32(b)+16)
switch bt-2{case 0,2:goto aa
default:}
aR=v*k*U+w*(u-t)
bu= *_i32(a,uint32(c)+uint32(_consts[12]))
if bu!=0{goto ab
}
aS=aR
ac:bv=Fn2656(m,l0,aS+bq)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{W=aQ
goto k
}
bx= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b))=bx
Fn2709(m,2,9104998,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ad:Fn2713(m,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if e!=0{a6=e
a7=g
goto j
}
ae=b
af=g
goto i
X:u=aO
goto Y
ae:a5=ad
goto W
k:if t<u{goto af
}
ad=W
ag:if l!=Q{aQ=ad
l=l+1
T=T+4
goto Z
}
goto ae
aa: *_i32(a,uint32(b)+8)=aB
aT=3
bz= *_i32(a,uint32(b)+36)
aU=bs+l<<(uint(aT)%32)+bz*k<<(uint(aT)%32)
V= *_i32(a,uint32(aU)+4)
aV= *_i32(a,uint32(aU))
bA=Fn2657(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if aV!=bA{goto ah
}
ai:bE=Fn2655(m,g,V,l0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==V{goto aj
}
ak:Fn2708(m,8807373,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto ad
ab:aS=aR<<2
goto ac
ah:bC=Fn2656(m,l0,aV)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto ai
aj:bG=Fn15024(m,e,b+8,g,V)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{W=0
goto k
}
goto ak
af:aW=v+w
if aW<U{goto al
}
X=U
am:h=t
Y=W
an:if w<X{goto ao
}
ac=Y
ap:a4=h+1
if a4<u{h=a4
Y=ac
goto an
}
ad=ac
goto ag
al:X=aW
goto am
ao:aX=h-l2
i=w
f=Y
Z=R-l1<<(uint(aM)%32)+v*T
aq:aY= *_i32(a,uint32(c)+uint32(_consts[12]))
bK= *_i32(a,uint32(b)+16)
switch bK-2{case 0,2:goto ar
default:}
if aY!=0{goto as
}
aZ=Fn2648(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aZ!= -1{goto at
}
a0=0
au:x=a0
y=f
f: *_i32(a,uint32(b)+24)=x
ab=y
av:if i<l1{goto b
}
if aI<=i{goto b
}
if h<l2{goto b
}
if i<0{goto b
}
bP= *_i32(a,uint32(b)+44)
if bP<=i{goto b
}
if aF<=h{goto b
}
if h<0{goto b
}
bQ= *_i32(a,uint32(b)+40)
if bQ<=h{goto b
}
a2= *_i32(a,uint32(b)+24)
bR= *_i32(a,uint32(c)+uint32(_consts[12]))
if bR!=0{goto aw
}
bU= *_i32(a,uint32(c))
bV= *_i32(a,uint32(bU+aX<<2))
*_u8(a,uint32(bV+(R-l1)+i))=uint8(a2)
b:a3=i+1
if a3<X{i=a3
f=ab
Z=Z+4
goto aq
}
ac=ab
goto ap
ar:if aY!=0{goto ax
}
bO=int32(*_u8(a,uint32(f+e)))
x=bO
y=f+1
goto f
as:bL=Fn2652(m,b+24,l0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{ab=f
goto av
}
x=0
y=f
goto f
at:a0=aZ
goto au
ax:aa= *_i32(a,uint32(f+e))
a1=8
x=int32(uint32((aa^base.I32_rotr(aa,int32(16)))&-16711936)>>(uint(a1)%32))^base.I32_rotr(aa,a1)
y=f+4
goto f
aw:bS= *_i32(a,uint32(c)+uint32(_consts[14]))
bT= *_i32(a,uint32(bS+aX<<2))
*_i32(a,uint32(bT+Z))=a2
goto b
v:Fn11415(m,e)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto g
goto g
}
func Fn2935(m*base.Module,l0 int32,l1 int32){a:=m.M
var cn,b,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,co,cp,j,P int32
var g,Q,k,R,l,S,n,T,U,V,o,W,X,Y,bf,Z int32
var bg,aa,p,ab,cq,bh,cr,bi,bj,bk,bl,cs,ct,bm,bn,bo int32
var bp,bq,br,bs,q,ac,c,ad,r,ae,h,af,s,ag,t,ah int32
var u,ai,aj,ak,bt,al,bu,am,v,an,cu,ao,cv,bv,cw,bw int32
var bx,ap,by,cx,cy,cz,bz,bA,bB,bC,bD,bE,bF,w,aq,d int32
var ar,x,as,y,at,z,au,A,av,aw,ax,ay,az,bG,aA,bH int32
var aB,B,aC,cA,aD,cB,bI,bJ,cC,bK,bL,bM,bN,cD,cE,cF int32
var bO,bP,bQ,bR,bS,bT,bU,C,aE,e,aF,D,aG,i,aH,E int32
var aI,F,aJ,G,aK,aL,aM,bV,aN,bW,aO,H,aP,cG,aQ,cH int32
var bX,cI,bY,bZ,b0,b1,cJ,cK,cL,b2,b3,b4,b5,b6,b7,b8 int32
var I,aR,f,aS,J,aT,K,aU,L,aV,aW,aX,aY,aZ,N,a0 int32
var b9,a1,ca,a2,O,a3,cM,a4,cN,cb,cO,cc,cd,ce,cf,cP int32
var cQ,cR,cg,ch,ci,cj,ck,cl,cm int32
var cS,cT,cU,cV,cW,cX,cY int64
cn=m.G0
b=cn+ -64
m.G0=b
a5= *_i32(a,uint32(l0)+36)
a6= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(l0)+28)
a8= *_i32(a,uint32(l0)+24)
a9= *_i32(a,uint32(l0)+20)
ba= *_i32(a,uint32(l0)+16)
bb= *_i32(a,uint32(l0)+12)
bc= *_i32(a,uint32(l0)+8)
bd= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(l0))
co= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=co
cS= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(b)+4)=cS
cT= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(b)+12)=cT
cU= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(b)+20)=cU
cV= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+28)=cV
cW= *_i64(a,uint32(l1)+36)
*_i64(a,uint32(b)+36)=cW
cX= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=cX
cY= *_i64(a,uint32(l1)+52)
*_i64(a,uint32(b)+52)=cY
cp= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=cp
P=a6
Q= -16
R=a8
S=bb
T=bd
V=bc
W=a5
Y=a7
Z=a9
aa=be
ab=ba
j=P
g=Q
k=R
l=S
n=T
U=V
o=W
X=Y
bf=Z
bg=aa
p=ab
for{cq=int32(*_u8(a,uint32(g)+uint32(_consts[15])))
bh=2
cr= *_i32(a,uint32(b+cq<<(uint(bh)%32)))
bi=cr+(l^(U^n)+bg)
bj=int32(*_u8(a,uint32(g)+uint32(_consts[16])))
bk=32
bl=int32(int64(bi<<(uint(bj)%32))+int64(p))+int32(uint32(bi)>>(uint(bk-bj)%32))
cs=int32(*_u8(a,uint32(g)+uint32(_consts[17])))
ct= *_i32(a,uint32(b+cs<<(uint(bh)%32)))
bm=ct+(bf+(k^(X|(j^ -1))))+1352829926
bn=int32(*_u8(a,uint32(g)+uint32(_consts[18])))
bo=int32(int64(bm<<(uint(bn)%32))+int64(o))+int32(uint32(bm)>>(uint(bk-bn)%32))
bp=10
bq=base.I32_rotl(X,bp)
br=base.I32_rotl(U,bp)
bs=g+1
if bs!=0{P=bq
Q=bs
R=bo
S=br
T=bl
V=n
W=j
Y=k
Z=o
aa=p
ab=l
j=P
g=Q
k=R
l=S
n=T
U=V
o=W
X=Y
bf=Z
bg=aa
p=ab
continue
}
break
break
}
ac=bq
ad=16
ae=bo
af=br
ag=bl
ah=k
ai=l
ak=n
al=o
am=p
an=j
q=ac
c=ad
r=ae
h=af
s=ag
t=ah
u=ai
aj=ak
bt=al
bu=am
v=an
for{cu=int32(*_u8(a,uint32(c)+uint32(_consts[19])))
ao=2
cv= *_i32(a,uint32(b+cu<<(uint(ao)%32)))
bv=int32(uint32(c)>>(uint(ao)%32))&1073741820
cw= *_i32(a,uint32(bv)+uint32(_consts[20]))
bw=cv+(q&(s^t)^t+bt)+cw
bx=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
ap=32
by=int32(int64(bw<<(uint(bx)%32))+int64(v))+int32(uint32(bw)>>(uint(ap-bx)%32))
cx= *_i32(a,uint32(bv)+uint32(_consts[22]))
cy=int32(*_u8(a,uint32(c)+uint32(_consts[23])))
cz= *_i32(a,uint32(b+cy<<(uint(ao)%32)))
bz=cx+(cz+(h^r&(aj^h)+bu))
bA=int32(*_u8(a,uint32(c)+uint32(_consts[24])))
bB=int32(int64(bz<<(uint(bA)%32))+int64(u))+int32(uint32(bz)>>(uint(ap-bA)%32))
bC=10
bD=base.I32_rotl(t,bC)
bE=base.I32_rotl(aj,bC)
bF=c+1
if bF!=ap{ac=bD
ad=bF
ae=bB
af=bE
ag=by
ah=s
ai=h
ak=r
al=v
am=u
an=q
q=ac
c=ad
r=ae
h=af
s=ag
t=ah
u=ai
aj=ak
bt=al
bu=am
v=an
continue
}
break
break
}
aq=bD
ar=32
as=bB
at=bE
au=by
av=h
ax=r
az=s
aA=v
aB=u
aC=q
w=aq
d=ar
x=as
y=at
z=au
A=av
aw=ax
ay=az
bG=aA
bH=aB
B=aC
for{cA=int32(*_u8(a,uint32(d)+uint32(_consts[19])))
aD=2
cB= *_i32(a,uint32(b+cA<<(uint(aD)%32)))
bI= -1
bJ=int32(uint32(d)>>(uint(aD)%32))&1073741820
cC= *_i32(a,uint32(bJ)+uint32(_consts[20]))
bK=cB+(y^(z|(ay^bI))+bG)+cC
bL=int32(*_u8(a,uint32(d)+uint32(_consts[21])))
bM=32
bN=int32(int64(bK<<(uint(bL)%32))+int64(B))+int32(uint32(bK)>>(uint(bM-bL)%32))
cD= *_i32(a,uint32(bJ)+uint32(_consts[22]))
cE=int32(*_u8(a,uint32(d)+uint32(_consts[23])))
cF= *_i32(a,uint32(b+cE<<(uint(aD)%32)))
bO=cD+(cF+(w^(x|(aw^bI))+bH))
bP=int32(*_u8(a,uint32(d)+uint32(_consts[24])))
bQ=int32(int64(bO<<(uint(bP)%32))+int64(A))+int32(uint32(bO)>>(uint(bM-bP)%32))
bR=10
bS=base.I32_rotl(ay,bR)
bT=base.I32_rotl(aw,bR)
bU=d+1
if bU!=48{aq=bT
ar=bU
as=bQ
at=bS
au=bN
av=w
ax=x
az=z
aA=B
aB=A
aC=y
w=aq
d=ar
x=as
y=at
z=au
A=av
aw=ax
ay=az
bG=aA
bH=aB
B=aC
continue
}
break
break
}
aE=bT
aF=48
aG=bQ
aH=bS
aI=bN
aJ=x
aK=y
aM=z
aN=B
aO=A
aP=w
C=aE
e=aF
D=aG
i=aH
E=aI
F=aJ
G=aK
aL=aM
bV=aN
bW=aO
H=aP
for{cG=int32(*_u8(a,uint32(e)+uint32(_consts[19])))
aQ=2
cH= *_i32(a,uint32(b+cG<<(uint(aQ)%32)))
bX=int32(uint32(e)>>(uint(aQ)%32))&1073741820
cI= *_i32(a,uint32(bX)+uint32(_consts[20]))
bY=cH+(i^E&(aL^i)+bW)+cI
bZ=int32(*_u8(a,uint32(e)+uint32(_consts[21])))
b0=32
b1=int32(int64(bY<<(uint(bZ)%32))+int64(G))+int32(uint32(bY)>>(uint(b0-bZ)%32))
cJ= *_i32(a,uint32(bX)+uint32(_consts[22]))
cK=int32(*_u8(a,uint32(e)+uint32(_consts[23])))
cL= *_i32(a,uint32(b+cK<<(uint(aQ)%32)))
b2=cJ+(cL+(C&(D^F)^F+bV))
b3=int32(*_u8(a,uint32(e)+uint32(_consts[24])))
b4=int32(int64(b2<<(uint(b3)%32))+int64(H))+int32(uint32(b2)>>(uint(b0-b3)%32))
b5=10
b6=base.I32_rotl(aL,b5)
b7=base.I32_rotl(F,b5)
b8=e+1
if b8!=64{aE=b7
aF=b8
aG=b4
aH=b6
aI=b1
aJ=D
aK=i
aM=E
aN=H
aO=G
aP=C
C=aE
e=aF
D=aG
i=aH
E=aI
F=aJ
G=aK
aL=aM
bV=aN
bW=aO
H=aP
continue
}
break
break
}
aR=b7
aS=64
aT=b4
aU=b6
aV=b1
aX=E
aZ=D
a0=i
a1=H
a2=G
a3=C
I=aR
f=aS
J=aT
K=aU
L=aV
aW=aX
aY=aZ
N=a0
b9=a1
ca=a2
O=a3
for{cM=int32(*_u8(a,uint32(f)+uint32(_consts[19])))
a4=2
cN= *_i32(a,uint32(b+cM<<(uint(a4)%32)))
cb=int32(uint32(f)>>(uint(a4)%32))&1073741820
cO= *_i32(a,uint32(cb)+uint32(_consts[20]))
cc=cN+(K^(aY^L)+ca)+cO
cd=int32(*_u8(a,uint32(f)+uint32(_consts[21])))
ce=32
cf=int32(int64(cc<<(uint(cd)%32))+int64(N))+int32(uint32(cc)>>(uint(ce-cd)%32))
cP= *_i32(a,uint32(cb)+uint32(_consts[22]))
cQ=int32(*_u8(a,uint32(f)+uint32(_consts[23])))
cR= *_i32(a,uint32(b+cQ<<(uint(a4)%32)))
cg=cP+(cR+(J^(aW|(I^ -1))+b9))
ch=int32(*_u8(a,uint32(f)+uint32(_consts[24])))
ci=int32(int64(cg<<(uint(ch)%32))+int64(O))+int32(uint32(cg)>>(uint(ce-ch)%32))
cj=10
ck=base.I32_rotl(aY,cj)
cl=base.I32_rotl(aW,cj)
cm=f+1
if cm!=80{aR=cl
aS=cm
aT=ci
aU=ck
aV=cf
aX=J
aZ=L
a0=K
a1=O
a2=N
a3=I
I=aR
f=aS
J=aT
K=aU
L=aV
aW=aX
aY=aZ
N=a0
b9=a1
ca=a2
O=a3
continue
}
break
break
}
*_i32(a,uint32(l0)+36)=I+a5
*_i32(a,uint32(l0)+32)=ck+a6
*_i32(a,uint32(l0)+28)=L+a7
*_i32(a,uint32(l0)+24)=cf+a8
*_i32(a,uint32(l0)+20)=N+a9
*_i32(a,uint32(l0)+16)=K+ba
*_i32(a,uint32(l0)+12)=cl+bb
*_i32(a,uint32(l0)+8)=J+bc
*_i32(a,uint32(l0)+4)=ci+bd
*_i32(a,uint32(l0))=O+be
base.MemoryFill(m,b,int32(0),int32(64))
m.G0=b- -64
return
}
func Fn2996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var at,au,dG,t,av,dH,u,c,aw,ax,v,ay,az,aA,aB,aC int64
var aD,dI,w,aE,aF,dJ,x,d,aG,aH,y,aI,aJ,aK,aL,aM int64
var aN,dK,z,aO,aP,dL,A,e,aQ,aR,B,aS,aT,aU,aV,aW int64
var aX,dM,C,aY,aZ,dN,D,f,a0,a1,E,a2,a3,a4,a5,a6 int64
var a7,dO,F,a8,a9,dP,G,g,ba,bb,H,bc,bd,be,bf,bg int64
var bh,dQ,I,bi,bj,dR,J,h,bk,bl,K,bm,bn,bo,bp,bq int64
var br,dS,L,bs,bt,dT,N,i,bu,bv,O,bw,bx,by,bz,bA int64
var bB,dU,P,bC,bD,dV,Q,j,bE,bF,R,bG,bH,bI,bJ,bK int64
var dW,dX,dY,dZ,bL,bM,bN,bO,bP,bQ,d0,d1,d2,bR,d3,bS int64
var bT,bU,bV,d4,S,bW,bX,d5,T,k,bY,bZ,U,b0,b1,b2 int64
var b3,b4,b5,d6,V,b6,b7,d7,W,l,b8,b9,X,ca,cb,cc int64
var cd,ce,d8,cf,d9,cg,ch,ea,Y,ci,cj,eb,Z,n,ck,cl int64
var aa,cm,cn,co,cp,cq,cr,ec,ab,cs,ct,ed,ac,o,cu,cv int64
var ad,cw,cx,cy,cz,cA,ee,cB,ef,cC,cD,eg,ae,cE,cF,eh int64
var af,p,cG,cH,ag,cI,cJ,cK,cL,cM,cN,ei,ah,cO,cP,ej int64
var ai,q,cQ,cR,aj,cS,cT,cU,cV,cW,ek,el,ak,al,cX,em int64
var am,cY,cZ,en,an,r,c0,c1,ao,c2,c3,c4,c5,c6,c7,eo int64
var ap,c8,c9,ep,aq,s,da,db,ar,dc,dd,de,df,dg,eq,dh int64
var er,di,dj,dk,dl,dm,dn,do,dp int64
var es,b,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD int32
var dE,dF,as int32
at=0
es=m.G0
b=es-256
m.G0=b
dq=b+240
au= *_i64(a,uint32(l1)+8)
dG= *_i64(a,uint32(l3)+8)
t=au^(dG-l4)
av= *_i64(a,uint32(l1))
dH= *_i64(a,uint32(l3))
u=av^(dH+l4)
c=32
aw=int64(uint64(u)>>(uint(c)%64))
ax=int64(uint64(t)>>(uint(c)%64))
v=4294967295
ay=u&v
az=t&v
aA=ay*az
aB=int64(uint64(aA)>>(uint(c)%64))+ay*ax
aC=az*aw+aB&v
*_i64(a,uint32(dq)+8)=t*at+at*u+aw*ax+int64(uint64(aB)>>(uint(c)%64))+int64(uint64(aC)>>(uint(c)%64))
*_i64(a,uint32(dq))=aA&v|aC<<(uint(c)%64)
dr=b+224
aD= *_i64(a,uint32(l1)+24)
dI= *_i64(a,uint32(l3)+24)
w=aD^(dI-l4)
aE=0
aF= *_i64(a,uint32(l1)+16)
dJ= *_i64(a,uint32(l3)+16)
x=aF^(dJ+l4)
d=32
aG=int64(uint64(x)>>(uint(d)%64))
aH=int64(uint64(w)>>(uint(d)%64))
y=4294967295
aI=x&y
aJ=w&y
aK=aI*aJ
aL=int64(uint64(aK)>>(uint(d)%64))+aI*aH
aM=aJ*aG+aL&y
*_i64(a,uint32(dr)+8)=w*aE+aE*x+aG*aH+int64(uint64(aL)>>(uint(d)%64))+int64(uint64(aM)>>(uint(d)%64))
*_i64(a,uint32(dr))=aK&y|aM<<(uint(d)%64)
ds=b+208
aN= *_i64(a,uint32(l1)+40)
dK= *_i64(a,uint32(l3)+40)
z=aN^(dK-l4)
aO=0
aP= *_i64(a,uint32(l1)+32)
dL= *_i64(a,uint32(l3)+32)
A=aP^(dL+l4)
e=32
aQ=int64(uint64(A)>>(uint(e)%64))
aR=int64(uint64(z)>>(uint(e)%64))
B=4294967295
aS=A&B
aT=z&B
aU=aS*aT
aV=int64(uint64(aU)>>(uint(e)%64))+aS*aR
aW=aT*aQ+aV&B
*_i64(a,uint32(ds)+8)=z*aO+aO*A+aQ*aR+int64(uint64(aV)>>(uint(e)%64))+int64(uint64(aW)>>(uint(e)%64))
*_i64(a,uint32(ds))=aU&B|aW<<(uint(e)%64)
dt=b+192
aX= *_i64(a,uint32(l1)+56)
dM= *_i64(a,uint32(l3)+56)
C=aX^(dM-l4)
aY=0
aZ= *_i64(a,uint32(l1)+48)
dN= *_i64(a,uint32(l3)+48)
D=aZ^(dN+l4)
f=32
a0=int64(uint64(D)>>(uint(f)%64))
a1=int64(uint64(C)>>(uint(f)%64))
E=4294967295
a2=D&E
a3=C&E
a4=a2*a3
a5=int64(uint64(a4)>>(uint(f)%64))+a2*a1
a6=a3*a0+a5&E
*_i64(a,uint32(dt)+8)=C*aY+aY*D+a0*a1+int64(uint64(a5)>>(uint(f)%64))+int64(uint64(a6)>>(uint(f)%64))
*_i64(a,uint32(dt))=a4&E|a6<<(uint(f)%64)
du=b+176
a7= *_i64(a,uint32(l1)+72)
dO= *_i64(a,uint32(l3)+72)
F=a7^(dO-l4)
a8=0
a9= *_i64(a,uint32(l1)+64)
dP= *_i64(a,uint32(l3)+64)
G=a9^(dP+l4)
g=32
ba=int64(uint64(G)>>(uint(g)%64))
bb=int64(uint64(F)>>(uint(g)%64))
H=4294967295
bc=G&H
bd=F&H
be=bc*bd
bf=int64(uint64(be)>>(uint(g)%64))+bc*bb
bg=bd*ba+bf&H
*_i64(a,uint32(du)+8)=F*a8+a8*G+ba*bb+int64(uint64(bf)>>(uint(g)%64))+int64(uint64(bg)>>(uint(g)%64))
*_i64(a,uint32(du))=be&H|bg<<(uint(g)%64)
dv=b+160
bh= *_i64(a,uint32(l1)+88)
dQ= *_i64(a,uint32(l3)+88)
I=bh^(dQ-l4)
bi=0
bj= *_i64(a,uint32(l1)+80)
dR= *_i64(a,uint32(l3)+80)
J=bj^(dR+l4)
h=32
bk=int64(uint64(J)>>(uint(h)%64))
bl=int64(uint64(I)>>(uint(h)%64))
K=4294967295
bm=J&K
bn=I&K
bo=bm*bn
bp=int64(uint64(bo)>>(uint(h)%64))+bm*bl
bq=bn*bk+bp&K
*_i64(a,uint32(dv)+8)=I*bi+bi*J+bk*bl+int64(uint64(bp)>>(uint(h)%64))+int64(uint64(bq)>>(uint(h)%64))
*_i64(a,uint32(dv))=bo&K|bq<<(uint(h)%64)
dw=b+144
br= *_i64(a,uint32(l1)+104)
dS= *_i64(a,uint32(l3)+104)
L=br^(dS-l4)
bs=0
bt= *_i64(a,uint32(l1)+96)
dT= *_i64(a,uint32(l3)+96)
N=bt^(dT+l4)
i=32
bu=int64(uint64(N)>>(uint(i)%64))
bv=int64(uint64(L)>>(uint(i)%64))
O=4294967295
bw=N&O
bx=L&O
by=bw*bx
bz=int64(uint64(by)>>(uint(i)%64))+bw*bv
bA=bx*bu+bz&O
*_i64(a,uint32(dw)+8)=L*bs+bs*N+bu*bv+int64(uint64(bz)>>(uint(i)%64))+int64(uint64(bA)>>(uint(i)%64))
*_i64(a,uint32(dw))=by&O|bA<<(uint(i)%64)
dx=b+128
bB= *_i64(a,uint32(l1)+120)
dU= *_i64(a,uint32(l3)+120)
P=bB^(dU-l4)
bC=0
bD= *_i64(a,uint32(l1)+112)
dV= *_i64(a,uint32(l3)+112)
Q=bD^(dV+l4)
j=32
bE=int64(uint64(Q)>>(uint(j)%64))
bF=int64(uint64(P)>>(uint(j)%64))
R=4294967295
bG=Q&R
bH=P&R
bI=bG*bH
bJ=int64(uint64(bI)>>(uint(j)%64))+bG*bF
bK=bH*bE+bJ&R
*_i64(a,uint32(dx)+8)=P*bC+bC*Q+bE*bF+int64(uint64(bJ)>>(uint(j)%64))+int64(uint64(bK)>>(uint(j)%64))
*_i64(a,uint32(dx))=bI&R|bK<<(uint(j)%64)
dW= *_i64(a,uint32(b)+136)
dX= *_i64(a,uint32(b)+168)
dY= *_i64(a,uint32(b)+200)
dZ= *_i64(a,uint32(b)+232)
bL=dW^P*Q+(dX^I*J+(dY^C*D+(au+av^(dZ^w*x))^(aN+aP))^(a7+a9))^(br+bt)
bM=37
bN=1609587791953885689
bO=(int64(uint64(bL)>>(uint(bM)%64))^bL)*bN
bP=32
bQ=int64(uint64(bO)>>(uint(bP)%64))^bO
d0= *_i64(a,uint32(b)+152)
d1= *_i64(a,uint32(b)+184)
d2= *_i64(a,uint32(b)+216)
bR=base.I64_extend_i32_u(l2)
d3= *_i64(a,uint32(b)+248)
bS=d0^L*N+(d1^F*G+(d2^z*A+(bR*-7046029288634856825+(d3^t*u)^(aD+aF))^(aX+aZ))^(bh+bj))^(bB+bD)
bT=(int64(uint64(bS)>>(uint(bM)%64))^bS)*bN
bU=int64(uint64(bT)>>(uint(bP)%64))^bT
if uint32(l2)<160{ak=bQ
al=bU
}else{dy=b+112
bV= *_i64(a,uint32(l1)+136)
d4= *_i64(a,uint32(l3)+11)
S=bV^(d4-l4)
bW=0
bX= *_i64(a,uint32(l1)+128)
d5= *_i64(a,uint32(l3)+3)
T=bX^(d5+l4)
k=32
bY=int64(uint64(T)>>(uint(k)%64))
bZ=int64(uint64(S)>>(uint(k)%64))
U=4294967295
b0=T&U
b1=S&U
b2=b0*b1
b3=int64(uint64(b2)>>(uint(k)%64))+b0*bZ
b4=b1*bY+b3&U
*_i64(a,uint32(dy)+8)=S*bW+bW*T+bY*bZ+int64(uint64(b3)>>(uint(k)%64))+int64(uint64(b4)>>(uint(k)%64))
*_i64(a,uint32(dy))=b2&U|b4<<(uint(k)%64)
dz=b+96
b5= *_i64(a,uint32(l1)+152)
d6= *_i64(a,uint32(l3)+27)
V=b5^(d6-l4)
b6=0
b7= *_i64(a,uint32(l1)+144)
d7= *_i64(a,uint32(l3)+19)
W=b7^(d7+l4)
l=32
b8=int64(uint64(W)>>(uint(l)%64))
b9=int64(uint64(V)>>(uint(l)%64))
X=4294967295
ca=W&X
cb=V&X
cc=ca*cb
cd=int64(uint64(cc)>>(uint(l)%64))+ca*b9
ce=cb*b8+cd&X
*_i64(a,uint32(dz)+8)=V*b6+b6*W+b8*b9+int64(uint64(cd)>>(uint(l)%64))+int64(uint64(ce)>>(uint(l)%64))
*_i64(a,uint32(dz))=cc&X|ce<<(uint(l)%64)
d8= *_i64(a,uint32(b)+104)
cf=d8^V*W+bQ^(bV+bX)
d9= *_i64(a,uint32(b)+120)
cg=d9^S*T+bU^(b5+b7)
if uint32(l2)<192{ak=cf
al=cg
}else{dA=b+80
ch= *_i64(a,uint32(l1)+168)
ea= *_i64(a,uint32(l3)+43)
Y=ch^(ea-l4)
ci=0
cj= *_i64(a,uint32(l1)+160)
eb= *_i64(a,uint32(l3)+35)
Z=cj^(eb+l4)
n=32
ck=int64(uint64(Z)>>(uint(n)%64))
cl=int64(uint64(Y)>>(uint(n)%64))
aa=4294967295
cm=Z&aa
cn=Y&aa
co=cm*cn
cp=int64(uint64(co)>>(uint(n)%64))+cm*cl
cq=cn*ck+cp&aa
*_i64(a,uint32(dA)+8)=Y*ci+ci*Z+ck*cl+int64(uint64(cp)>>(uint(n)%64))+int64(uint64(cq)>>(uint(n)%64))
*_i64(a,uint32(dA))=co&aa|cq<<(uint(n)%64)
dB=b- -64
cr= *_i64(a,uint32(l1)+184)
ec= *_i64(a,uint32(l3)+59)
ab=cr^(ec-l4)
cs=0
ct= *_i64(a,uint32(l1)+176)
ed= *_i64(a,uint32(l3)+51)
ac=ct^(ed+l4)
o=32
cu=int64(uint64(ac)>>(uint(o)%64))
cv=int64(uint64(ab)>>(uint(o)%64))
ad=4294967295
cw=ac&ad
cx=ab&ad
cy=cw*cx
cz=int64(uint64(cy)>>(uint(o)%64))+cw*cv
cA=cx*cu+cz&ad
*_i64(a,uint32(dB)+8)=ab*cs+cs*ac+cu*cv+int64(uint64(cz)>>(uint(o)%64))+int64(uint64(cA)>>(uint(o)%64))
*_i64(a,uint32(dB))=cy&ad|cA<<(uint(o)%64)
ee= *_i64(a,uint32(b)+72)
cB=ee^ab*ac+cf^(ch+cj)
ef= *_i64(a,uint32(b)+88)
cC=ef^Y*Z+cg^(cr+ct)
if uint32(l2)<224{ak=cB
al=cC
}else{dC=b+48
cD= *_i64(a,uint32(l1)+200)
eg= *_i64(a,uint32(l3)+75)
ae=cD^(eg-l4)
cE=0
cF= *_i64(a,uint32(l1)+192)
eh= *_i64(a,uint32(l3)+67)
af=cF^(eh+l4)
p=32
cG=int64(uint64(af)>>(uint(p)%64))
cH=int64(uint64(ae)>>(uint(p)%64))
ag=4294967295
cI=af&ag
cJ=ae&ag
cK=cI*cJ
cL=int64(uint64(cK)>>(uint(p)%64))+cI*cH
cM=cJ*cG+cL&ag
*_i64(a,uint32(dC)+8)=ae*cE+cE*af+cG*cH+int64(uint64(cL)>>(uint(p)%64))+int64(uint64(cM)>>(uint(p)%64))
*_i64(a,uint32(dC))=cK&ag|cM<<(uint(p)%64)
dD=b+32
cN= *_i64(a,uint32(l1)+216)
ei= *_i64(a,uint32(l3)+91)
ah=cN^(ei-l4)
cO=0
cP= *_i64(a,uint32(l1)+208)
ej= *_i64(a,uint32(l3)+83)
ai=cP^(ej+l4)
q=32
cQ=int64(uint64(ai)>>(uint(q)%64))
cR=int64(uint64(ah)>>(uint(q)%64))
aj=4294967295
cS=ai&aj
cT=ah&aj
cU=cS*cT
cV=int64(uint64(cU)>>(uint(q)%64))+cS*cR
cW=cT*cQ+cV&aj
*_i64(a,uint32(dD)+8)=ah*cO+cO*ai+cQ*cR+int64(uint64(cV)>>(uint(q)%64))+int64(uint64(cW)>>(uint(q)%64))
*_i64(a,uint32(dD))=cU&aj|cW<<(uint(q)%64)
ek= *_i64(a,uint32(b)+40)
el= *_i64(a,uint32(b)+56)
ak=ek^ah*ai+cB^(cD+cF)
al=el^ae*af+cC^(cN+cP)
}
}
}
dE=16
dF=b+dE
as=l1+l2
cX= *_i64(a,uint32(as-8))
em= *_i64(a,uint32(l3)+111)
am=cX^(em+l4)
cY=0
cZ= *_i64(a,uint32(as-dE))
en= *_i64(a,uint32(l3)+103)
an=cZ^(en-l4)
r=32
c0=int64(uint64(an)>>(uint(r)%64))
c1=int64(uint64(am)>>(uint(r)%64))
ao=4294967295
c2=an&ao
c3=am&ao
c4=c2*c3
c5=int64(uint64(c4)>>(uint(r)%64))+c2*c1
c6=c3*c0+c5&ao
*_i64(a,uint32(dF)+8)=am*cY+cY*an+c0*c1+int64(uint64(c5)>>(uint(r)%64))+int64(uint64(c6)>>(uint(r)%64))
*_i64(a,uint32(dF))=c4&ao|c6<<(uint(r)%64)
c7= *_i64(a,uint32(as-24))
eo= *_i64(a,uint32(l3)+127)
ap=c7^(eo+l4)
c8=0
c9= *_i64(a,uint32(as-32))
ep= *_i64(a,uint32(l3)+119)
aq=c9^(ep-l4)
s=32
da=int64(uint64(aq)>>(uint(s)%64))
db=int64(uint64(ap)>>(uint(s)%64))
ar=4294967295
dc=aq&ar
dd=ap&ar
de=dc*dd
df=int64(uint64(de)>>(uint(s)%64))+dc*db
dg=dd*da+df&ar
*_i64(a,uint32(b)+8)=ap*c8+c8*aq+da*db+int64(uint64(df)>>(uint(s)%64))+int64(uint64(dg)>>(uint(s)%64))
*_i64(a,uint32(b))=de&ar|dg<<(uint(s)%64)
eq= *_i64(a,uint32(b)+8)
dh=eq^ap*aq+ak^(cX+cZ)
er= *_i64(a,uint32(b)+24)
di=er^am*an+al^(c7+c9)
dj=dh+di
dk=37
dl=1609587791953885689
dm=(int64(uint64(dj)>>(uint(dk)%64))^dj)*dl
dn=32
*_i64(a,uint32(l0))=int64(uint64(dm)>>(uint(dn)%64))^dm
do=di*-7046029288634856825+(bR-l4)*-4417276706812531889+dh*-8796714831421723037
dp=(int64(uint64(do)>>(uint(dk)%64))^do)*dl
*_i64(a,uint32(l0)+8)=0-(int64(uint64(dp)>>(uint(dn)%64))^dp)
m.G0=b+256
return
}
func Fn3042(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int64,l5 int32)int32{a:=m.M
var q,aO,b,Z,t,u,i,v,G,aa,w,aP,ab,H,I,aQ int32
var J,aR,aS,aT,K,L,ac,ad,aU,aV,ae,af,aW,aX,ag,ah int32
var c,e,g,j,N,ai,aj,x,O,r,aY,ak,P,al,am,aZ int32
var a0,a1,B,a2,C,D,a3,a4,Q,R,y,z,a5,an,ao,k int32
var ap,n,S,aq,a6,a7,T,ar,a8,s,d,l,as,at,au,a9 int32
var av,ba,aw,ax,ay,bb,az,bc,bd,be,aA,aB,U,aC,aD,bf int32
var V,bg,bh,bi,bj,bk,bl,E int32
var aE,W,X,o,aF,aG,aH,aI,p,aJ,aK,aL,aM,Y,A,f int64
var h,F,aN,bm,bn,bo int64
_,_,_,_=aR,aW,aZ,a6
q=0
aE=0
aO=m.G0
b=aO-256
m.G0=b
W=aE
Z= -1
t=q
X=aE
u=q
i=q
v=q
G=q
aa=q
f:if Z!=1{goto g
}
f=W
c=t
h=X
e=u
g=v
j=G
N=aa
h:if N!=0{goto i
}
*_i32(a,uint32(b)+204)=l2
*_i32(a,uint32(b)+208)=l1
ai=0
if l2==ai{goto j
}
if f<=0{goto k
}
aj=0
x=aj
O=aj
r=i
F=f
l: *_i32(a,uint32(b)+196)=4
*_i32(a,uint32(b)+216)=r
*_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
aY= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b)+200)=b+212
ak=0
P=base.B2i32(aY!=ak)&base.B2i32(0<F)
if P!=0{goto m
}
al=ak
n:if P!=0{goto o
}
am=0
p:aZ=Fn14357(m,c,al,am,b+200,b+196)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+196)
if a1==4{y=x
z=r
goto c
}
if h<=base.I64_extend_i32_u(O){goto q
}
Q=x
R=r
aN=F
r:if P!=0{x=Q
O=O+1
r=R
F=aN
goto l
}
y=Q
z=R
c:a5= *_i32(a,uint32(e))
k=y
ap=a5
n=z
S=ai
s:switch ap-25{case 0:goto t
default:case 3:s=5
d=k
l=n
goto b
}
if S!=0{goto u
}
if k!=0{goto v
}
w:T= *_i32(a,uint32(l0))
if T==0{goto x
}
ar=0
a8= *_i32(a,uint32(T)+16)
*_u8(a,uint32(T+a8)+20)=uint8(ar)
s=ar
d=k
l=n
b: *(*int32)(unsafe.Add(a,_consts[0]))=g
if c!=0{goto y
}
z:if d!=0{goto A
}
B:if N==0{E=s
goto d
}
*_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=l
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
Fn13860(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:m.G0=b+256
return E
a:be=int32(m.ExcTag)
bm=int64(m.ExcVals[0])
m.ExcPending=0
if be==0{goto C
}
m.ExcPending=1
D:return 0
g: *_i32(a,uint32(b)+216)=i
*_i32(a,uint32(b)+220)=v
*_i32(a,uint32(b)+224)=u
*_i32(a,uint32(b)+228)=t
*_i64(a,uint32(b)+232)=W
*_i64(a,uint32(b)+240)=X
*_i32(a,uint32(b)+252)=G
w=Fn3039(m,b+192,l1,l2,l5)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if w!=0{goto E
}
ab= *_i32(a,uint32(b)+192)
o=base.I64_extend_i32_u(ab)
if l3<0{goto F
}
if uint64(l3)<uint64(o){goto G
}
aI=o
H:p=aI
I:if l4<0{goto J
}
if uint64(l4)<uint64(o){goto K
}
aM=o
L:Y=aM
M:if uint32(ab)<uint32(base.I32_wrap_i64(p+Y)){goto N
}
A=Y
O:if A==0{goto P
}
*_i32(a,uint32(b)+220)=v
*_i32(a,uint32(b)+216)=i
*_i32(a,uint32(b)+224)=u
*_i32(a,uint32(b)+228)=t
*_i64(a,uint32(b)+232)=A
*_i64(a,uint32(b)+240)=p
*_i32(a,uint32(b)+252)=w
ad=Fn14354(m,21322912,l5)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if ad== -1{goto Q
}
af=0
*(*int32)(unsafe.Add(a,_consts[13]))=af
aW=28089328
aX= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+16
ag=b+16
ah=b+12
if ah==0{goto R
}
*_i32(a,uint32(ag)+4)=1
*_i32(a,uint32(ag))=ah
f=A
c=ad
h=p
e=28254668
g=aX
j=w
N=af
goto h
E:E=w
goto d
F:aF=l3+o
aG=0
if aG<aF{goto S
}
aH=aG
T:p=aH
goto I
S:aH=aF
goto T
G:aI=l3
goto H
J:aJ=l4-p+o
aK=0
if aK<aJ{goto U
}
aL=aK
V:Y=aL
goto M
U:aL=aJ
goto V
K:aM=l4
goto L
N:A=o-p
goto O
P:H= *_i32(a,uint32(l0))
if H==0{goto W
}
I= *_i32(a,uint32(H)+16)
aQ= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(aQ){K=I
L=H
goto X
}
J=I
Y: *_i32(a,uint32(b)+220)=v
*_i32(a,uint32(b)+216)=i
*_i32(a,uint32(b)+224)=u
*_i32(a,uint32(b)+228)=t
*_i64(a,uint32(b)+232)=A
*_i64(a,uint32(b)+240)=p
*_i32(a,uint32(b)+252)=w
aR=Fn13743(m,l0,J,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0))
K=J
L=aT
X: *_i32(a,uint32(L)+16)=K
ac=0
*_u8(a,uint32(K+L)+20)=uint8(ac)
E=ac
goto d
W:J=0
goto Y
Q:aV= *(*int32)(unsafe.Add(a,_consts[13]))
if aV==28{goto Z
}
ae=1
aa:E=ae
goto d
Z:ae=2
goto aa
R:base.Wasm_trap_unreachable()
for{}
i:s=0
d=0
l=i
goto b
ab:an= *_i32(a,uint32(e))
if an==28{goto ac
}
ao=1
ad:k=0
ap=an
n=B
S=ao
goto s
j:y=0
z=i
goto c
k:y=0
z=i
goto c
m:al=b+208
goto n
o:am=b+204
goto p
q:if x==0{goto ae
}
C=x
D=r
af: *_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=D
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
a3=Fn3043(m,l0,b+212,4,C)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{y=C
z=D
goto c
}
Q=C
R=D
aN=F-1
goto r
ae: *_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=r
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
B=Fn14354(m,l5,21322912)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if B== -1{goto ab
}
C=B
D=B
goto af
ac:ao=2
goto ad
t:s=4
d=k
l=n
goto b
u:s=S
d=k
l=n
goto b
v: *_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=n
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
aq=0
a6=Fn3043(m,l0,aq,aq,k)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto w
x:s=0
d=k
l=n
goto b
y: *_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=l
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
as= *_i32(a,uint32(c))
if as!= -1{goto ag
}
ah:at= *_i32(a,uint32(c)+4)
if at!= -1{goto ai
}
aj:au= *_i32(a,uint32(c)+8)
if au!= -1{goto ak
}
al:a9= *_i32(a,uint32(c)+20)
Fn38023(m,a9)
a=m.M
av= *_i32(a,uint32(c)+24)
ba= *_i32(a,uint32(c)+20)
if av!=ba{goto am
}
an:Fn38023(m,c)
a=m.M
goto z
ag:Fn37849(m,as)
a=m.M
goto ah
ai:Fn37849(m,at)
a=m.M
goto aj
ak:Fn37849(m,au)
a=m.M
goto al
am:Fn38023(m,av)
a=m.M
goto an
A: *_i32(a,uint32(b)+220)=g
*_i32(a,uint32(b)+216)=l
*_i32(a,uint32(b)+224)=e
*_i32(a,uint32(b)+228)=c
*_i64(a,uint32(b)+232)=f
*_i64(a,uint32(b)+240)=h
*_i32(a,uint32(b)+252)=j
aw= *_i32(a,uint32(d))
if aw!= -1{goto ao
}
ap:ax= *_i32(a,uint32(d)+4)
if ax!= -1{goto aq
}
ar:ay= *_i32(a,uint32(d)+8)
if ay!= -1{goto as
}
at:bb= *_i32(a,uint32(d)+20)
Fn38023(m,bb)
a=m.M
az= *_i32(a,uint32(d)+24)
bc= *_i32(a,uint32(d)+20)
if az!=bc{goto au
}
av:Fn38023(m,d)
a=m.M
goto B
ao:Fn37849(m,aw)
a=m.M
goto ap
aq:Fn37849(m,ax)
a=m.M
goto ar
as:Fn37849(m,ay)
a=m.M
goto at
au:Fn38023(m,az)
a=m.M
goto av
C:aA=int32(bm)
m.G0=b
aB= *_i32(a,uint32(aA+4))
U= *_i32(a,uint32(aA))
aC=b+12
aD= *_i32(a,uint32(U)+4)
if aD==0{goto e
}
if aC==0{goto e
}
bf= *_i32(a,uint32(U))
if bf==aC{goto aw
}
V=0
ax:if V!=0{goto ay
}
Fn14365(m,U,aB)
a=m.M
bl=m.ExcPending
if bl!=0{goto D
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
aw:V=aD
goto ax
ay:bg= *_i32(a,uint32(b)+252)
bn= *_i64(a,uint32(b)+240)
bo= *_i64(a,uint32(b)+232)
bh= *_i32(a,uint32(b)+228)
bi= *_i32(a,uint32(b)+224)
bj= *_i32(a,uint32(b)+220)
bk= *_i32(a,uint32(b)+216)
W=bo
Z=V
t=bh
X=bn
u=bi
i=bk
v=bj
G=bg
aa=aB
goto f
}
func Fn3229(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,a0,a1,a2,b,K,ag,a3,ah,ai,a4,L,a5,a6,N,aj int32
var ak,al,a7,O,P,Q,R,a8,am,an,a9,ba,l,c,e,S int32
var bb,v,bc,bd,ao,be,ap,bf,T,n,U,w,aq,bg,ar,bh int32
var as,at,V,au,W,av,bi,bj,bk,bl,bm,bn,aw,X,ax,ay int32
var az,o,p,q,r,f,d,h,bo,aA,bp,Y,Z,aB,aC,aD int32
var x,aE,y,aF,s,bq,aG,br,bs,aH,bt,bu,aI,bv,i,bw int32
var aJ,bx,aa,ab,aK,aL,aM,z,aN,A,aO,B,by,bz,aP,C int32
var bA,bB,bC,bD,bE,bF,aQ,bG,aR,aS,bH,bI,bJ,bK,D,E int32
var F,bL,ac,bM,G,bN,bO,bP,bQ,bR,bS,bT,bU,bV,aT,bW int32
var bX,aU,bY,bZ,b0,b1,b2,g,b3,b4,b5,b6,b7,b8,aV,b9 int32
var j,ca,ad,cb,cc,cd,ce,aW,aX,cf,cg,ch,H,I,t,ci int32
var cj,ck,aY,ae,cl,cm,cn,u,co,cp,cq int32
var J,af,aZ int64
var cr,cs float64
_,_,_,_,_,_,_=bC,bE,bQ,bS,bU,bZ,cf
k=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto t
}
a2=m.G0
b=a2-144
m.G0=b
*_i32(a,uint32(b)+132)=0
K= *_i32(a,uint32(l0)+28)
if uint32(K-4)<=4294967292{goto u
}
ah=l0+48
ai=9
a4=int32(*_u8(a,uint32(l0)+56))
if a4!=8{goto v
}
L= *_i32(a,uint32(ah))
if K==1{goto w
}
if K!=3{goto d
}
N=l0+80
aj=int32(*_u8(a,uint32(l0)+88))
if aj==6{goto x
}
if aj==1{goto d
}
ak=3
al=Fn11520(m,N,ak)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if al!=0{an=al
goto h
}
O=N
P=5
Q=ai
R=ak
i:Fn11503(m,Q,R,0,P,O)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b:m.G0=b+144
return
t:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(L)+16)
h= *(*int32)(unsafe.Add(a,_consts[25]))
if d!=h{goto y
}
z:s= *_i32(a,uint32(L-8))
if s==0{goto A
}
aG= *_i32(a,uint32(s)+136)
br= *_i32(a,uint32(aG))
bs= *_i32(a,uint32(br)+48)
aH=m.T0[bs].(func(*base.Module,int32)int32)(m,aG)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
cr=Fn31681(m,s,b+132)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_f64(a,uint32(b)+136)=cr
aI= *_i32(a,uint32(b)+132)
if aI<=0{goto B
}
Fn3101(m,aI,8684628)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
u=aH
j:if u==0{goto b
}
co= *_i32(a,uint32(u))
cp= *_i32(a,uint32(co)+4)
m.T0[cp].(func(*base.Module,int32))(m,u)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto b
k:c=l0- -64
e=2
S=0
bb=int32(*_u8(a,uint32(l0)+72))
switch bb-1{case 0:o=c
p=e
q=e
r=S
f=l
goto c
default:case 3:goto C
case 5:goto D
case 6:goto E
}
bj=Fn13648(m,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto b
}
D:bl= *_i32(a,uint32(c))
bm= *_i32(a,uint32(bl)+16)
if bm!=0{o=c
p=e
q=e
r=1
f=l
goto c
}
Fn3101(m,1,8394514)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:a9=Fn3107(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
l=a9
goto k
h:l=an+20
goto k
x:am= *_i32(a,uint32(N))
if am==0{goto d
}
an=am
goto h
u:ag=1
Fn11502(m,ag,3)
a=m.M
a3=m.ExcPending
if a3==0{O=k
P=k
Q=ag
R=k
goto i
}
a:return
v:O=ah
P=18
Q=ai
R=1
goto i
w:a5=Fn3107(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
o=0
p=2
q=2
r=k
f=a5
goto c
l:ay= -1
if X==ay{goto F
}
az=X& -129
G:o=c
p=ax
q=az
r=S
f=l
goto c
m:aw=base.I32_wrap_i64(af)
X=aw
ax=aw
goto l
C:af= *_i64(a,uint32(c))
if uint64(af+1)<5{goto m
}
if uint64(af-128)<4{goto m
}
Fn3101(m,1,9018163)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
E:v= *_i32(a,uint32(c))
bc= *_i32(a,uint32(v)+24)
if bc!=2{goto H
}
ao= *_i32(a,uint32(v)+20)
if ao==0{o=c
p=e
q=e
r=S
f=l
goto c
}
be= *_i32(a,uint32(v)+8)
ap=2
bf= *_i32(a,uint32(v)+16)
T=ap
n=k
U=e
w=bf
aq=ao
I:bg=int32(*_u8(a,uint32(w+8)))
switch bg{case 0:V=T
au=n
W=U
goto n
default:case 4:goto J
}
K:if n!=0{goto L
}
ar=9019159
M:Fn3101(m,1,ar)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
H:Fn3101(m,1,8538143)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
N:X=V
ax=W
goto l
n:av=aq-1
if av!=0{T=V
n=au
U=W
w=w+(32-be<<(uint(ap)%32)&16)
aq=av
goto I
}
goto N
o:if n==0{goto O
}
as=base.I32_wrap_i64(J)
at=U
P:V=as
au=n+1
W=at
goto n
J:J= *_i64(a,uint32(w))
if uint64(J+1)<5{goto o
}
if uint64(J-128)<4{goto o
}
goto K
L:ar=9019229
goto M
O:as=T
at=base.I32_wrap_i64(J)
goto P
F:az=ay
goto G
p:cl= *_i32(a,uint32(ae))
cm= *_i32(a,uint32(cl)+4)
m.T0[cm].(func(*base.Module,int32))(m,ae)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
u=aY
goto j
e:if t!=0{goto Q
}
q:if I==0{u=H
goto j
}
aY=H
ae=I
goto p
R:Fn3101(m,0,8995839)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:if r!=0{goto S
}
Fn34412(m,b+56,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aU=Fn31858(m,p,q,b+56)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn34397(m,b+56)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aU!=0{g=aU
goto s
}
b1= *_i32(a,uint32(b)+132)
Fn3101(m,b1,8526708)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
H=D
I=0
t=E
goto e
B:bH= *_i32(a,uint32(s))
bI= *_i32(a,uint32(bH)+12)
bJ=m.T0[bI].(func(*base.Module,int32)int32)(m,s)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
D=aH
E=bJ
goto r
T:i= *(*int32)(unsafe.Add(a,_consts[26]))
if i!=d{goto U
}
V:B=0
by=Fn3165(m,L,b+136,b+12,B)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!= -1{goto W
}
aR=B
aS=B
X: *_i32(a,uint32(l1)+8)=2
H=aR
I=B
t=aS
goto e
y:bo=int32(*_u8(a,uint32(h)+16))
if bo&1!=0{goto Y
}
aD=d
Z:x= *_i32(a,uint32(aD)+8)
aE=base.B2i32(x==h)
if x==h{y=aE
goto f
}
if x!=0{aD=x
goto Z
}
y=aE
f:aF=y
aa:if aF==0{goto T
}
goto z
Y:aA= *_i32(a,uint32(d)+312)
if aA==0{goto ab
}
bp= *_i32(a,uint32(d)+328)
Y=bp
Z=aA-1
ac:aB= *_i32(a,uint32(Y))
aC=base.B2i32(aB==h)
if aB==h{y=aC
goto f
}
if Z!=0{Y=Y+4
Z=Z-1
goto ac
}
y=aC
goto f
ab:aF=0
goto aa
A:Fn3101(m,1,8406682)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
U:bw=int32(*_u8(a,uint32(i)+16))
if bw&1!=0{goto ad
}
aM=d
ae:z= *_i32(a,uint32(aM)+8)
aN=base.B2i32(z==i)
if z==i{A=aN
goto g
}
if z!=0{aM=z
goto ae
}
A=aN
g:aO=A
af:if aO==0{goto R
}
goto V
ad:aJ= *_i32(a,uint32(d)+312)
if aJ==0{goto ag
}
bx= *_i32(a,uint32(d)+328)
aa=bx
ab=aJ-1
ah:aK= *_i32(a,uint32(aa))
aL=base.B2i32(aK==i)
if aK==i{A=aL
goto g
}
if ab!=0{aa=aa+4
ab=ab-1
goto ah
}
A=aL
goto g
ag:aO=0
goto af
W:aP= *_i32(a,uint32(b)+12)
C=Fn34278(m,256)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if C!=0{goto ai
}
aj:aQ= *_i32(a,uint32(b)+132)
if aQ<=0{D=aP
E=C
goto r
}
Fn3101(m,aQ,8684593)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aR=aP
aS=C
goto X
ai:Fn34412(m,b+56,f)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn32112(m,C,b+56,b+132)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn34397(m,b+56)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto aj
s:b3= *_i32(a,uint32(g))
b4= *_i32(a,uint32(b3)+68)
m.T0[b4].(func(*base.Module,int32,int32))(m,g,E)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(g))
b7= *_i32(a,uint32(b6)+92)
m.T0[b7].(func(*base.Module,int32,int32))(m,g,D)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aV=2
*_u16(a,uint32(b)+60)=uint16(aV)
*_i32(a,uint32(b)+56)=26254004
cs= *_f64(a,uint32(b)+136)
b9=m.G0
j=b9-16
m.G0=j
*_i32(a,uint32(j)+12)=0
*_i64(a,uint32(j)+4)=4294967295
*_i32(a,uint32(j))=25842244
Fn31851(m,g,cs,b+56,j)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
m.G0=j+16
ad=Fn3116(m,b+56,b+132)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ad==0{goto ak
}
*_i32(a,uint32(l1))=ad
ce=int32(*_u8(a,uint32(ad)+4))
if ce&64!=0{goto al
}
aW=262
am:aX=aW
an: *_i32(a,uint32(l1)+8)=aX
cf=Fn35521(m,b+56)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aY=0
ae=g
goto p
S:F=b+120
bL= *_i32(a,uint32(o))
ac=bL+20
*_i32(a,uint32(F))=ac
if ac==0{goto ao
}
bM=Fn37997(m,ac)
a=m.M
*_i32(a,uint32(F)+4)=bM
ap:G=Fn34278(m,360)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if G!=0{goto aq
}
ar:aT= *_i32(a,uint32(b)+132)
if aT<=0{g=G
goto s
}
Fn3101(m,aT,8526674)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
H=D
I=G
t=E
goto e
ao: *_i32(a,uint32(F)+4)=0
goto ap
aq:aZ= *_i64(a,uint32(F))
*_i64(a,uint32(b)+48)=aZ
*_i64(a,uint32(b))=aZ
Fn35523(m,b+56,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn34412(m,b+12,f)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn33492(m,G,b+56,b+12,b+132)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn34397(m,b+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn35521(m,b+56)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto ar
ak:cc= *_i32(a,uint32(b)+132)
Fn3101(m,cc,9370428)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aX=aV
goto an
al:aW=6
goto am
Q:ci= *_i32(a,uint32(t))
cj= *_i32(a,uint32(ci)+4)
m.T0[cj].(func(*base.Module,int32))(m,t)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto q
goto q
}
func Fn4199(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aK,aL,aM,b,C,ab,D,ac,ad,i,E,ae,q,aN,af,aO int32
var ag,F,aP,ah,G,ai,aj,j,H,ak,r,aQ,al,aR,I,am int32
var s,f,t,k,l,J,an,u,aS,ao,aT,K,ap,n,L,aq int32
var v,aU,ar,aV,N,as,at,w,au,O,aW,av,aw,ax,P,ay int32
var o,Q,az,x,aX,aA,aY,R,aB,g,aZ,d,a0,a1,aC,a2 int32
var a3,a4,S,a5,a6,a7,aD,a8,a9,T,ba,bb,e,bc,aE,U int32
var aF,y,bd,z,be,bf,bg,bh,A,V,bi,W,X,aG,Y,p int32
var Z,aH,B,bj,aI,bk,aa,aJ,c,bl int32
var h int64
_=aW
aK=m.G0
aL=m.G4
if aK-aL<65536{goto e
}
aM=m.G0
m.G0=aM-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:C=int32(*_u8(a,uint32(b)))
switch C{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:A=b
goto c
case 13:goto i
default:}
if C!=38{goto j
}
ah= *_i32(a,uint32(l0)+72)
G= *_i32(a,uint32(l0)+68)
ai=b+1
aj= *_i32(a,uint32(l0)+76)
j=ai-aj
if uint32(ah)<uint32(G+j){goto k
}
I=G
am=aj
l:if j!=0{goto m
}
n: *_i32(a,uint32(l0)+4)=3125
*_i32(a,uint32(l0))=3127
*_i32(a,uint32(l0)+68)=j+I
c=ai
a:bl=m.G0
m.G0=bl+32
return c
e:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
t: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
u: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
f:W=l1
X=l1
v:aG= *_i32(a,uint32(l0)+72)
Y= *_i32(a,uint32(l0)+68)
p=W-X
if uint32(aG)<uint32(Y+p){goto w
}
aa=Y
aJ=X
x:if p!=0{goto y
}
z: *_i32(a,uint32(l0)+68)=p+aa
c=W
goto a
A:bi= *_i32(a,uint32(l0)+76)
W=V
X=bi
goto v
c:V=A+1
if V!=l2{b=V
goto g
}
goto A
h:ax= *_i32(a,uint32(l0)+72)
P= *_i32(a,uint32(l0)+68)
ay= *_i32(a,uint32(l0)+76)
o=b-ay
if uint32(ax)<uint32(P+o){goto B
}
R=P
aB=ay
C:if o!=0{goto D
}
E:g=o+R
*_i32(a,uint32(l0)+68)=g
aZ=int32(*_u8(a,uint32(l0)+128))
if aZ==1{goto F
}
*_i32(a,uint32(l0)+76)=b+1
aE= *_i32(a,uint32(l0)+72)
if uint32(aE)<uint32(g+3){goto G
}
z=g
H:be=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
*_u8(a,uint32(z)+2)=uint8(be)
bf=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(z))=uint16(bf)
*_i32(a,uint32(l0)+68)=z+3
bg= *_i32(a,uint32(l0)+44)
Fn3912(m,bg,b,45)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
A=b
goto c
i:s= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(l0)+76)
k=b+1
if uint32(l2)<=uint32(k){goto I
}
n=k-t
if uint32(s)<uint32(f+n){goto J
}
N=f
as=t
K:if n!=0{goto L
}
M:at=N+n
*_i32(a,uint32(l0)+68)=at
w=10
*_u8(a,uint32(at-1))=uint8(w)
au=b+2
*_i32(a,uint32(l0)+76)=au
O=int32(*_u8(a,uint32(b)+1))
aW=base.B2i32(O==w)
if O==w{goto N
}
av=k
O: *_i32(a,uint32(l0)+76)=av
if O==w{goto P
}
aw=b
Q:A=aw
goto c
j:if C!=60{A=b
goto c
}
ab= *_i32(a,uint32(l0)+72)
D= *_i32(a,uint32(l0)+68)
ac=b+1
ad= *_i32(a,uint32(l0)+76)
i=ac-ad
if uint32(ab)<uint32(D+i){goto R
}
ag=ad
F=D
S:if i!=0{goto T
}
U: *_i32(a,uint32(l0)+68)=i+F
*_i32(a,uint32(l0))=3126
aP= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aP)+4)=b
c=ac
goto a
R:E= *_i32(a,uint32(l0)+64)
ae=i+ab-E+4096
q=Fn4328(m,E,ae)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto u
}
*_i32(a,uint32(l0)+72)=q+ae
af=q+(D-E)
*_i32(a,uint32(l0)+68)=af
aO= *_i32(a,uint32(l0)+76)
ag=aO
F=af
goto S
b:return 0
T:base.MemoryCopy(m,F,ag,i)
goto U
k:H= *_i32(a,uint32(l0)+64)
ak=j+ah-H+4096
r=Fn4328(m,H,ak)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto t
}
*_i32(a,uint32(l0)+72)=ak+r
al=r+(G-H)
*_i32(a,uint32(l0)+68)=al
aR= *_i32(a,uint32(l0)+76)
I=al
am=aR
goto l
m:base.MemoryCopy(m,I,am,j)
goto n
I:l=b-t
if uint32(s)<uint32(f+l){goto V
}
K=f
ap=t
W:if l!=0{goto X
}
Y: *_i32(a,uint32(l0)+4)=3125
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=l+K
c=k
goto a
V:J= *_i32(a,uint32(l0)+64)
an=l+s-J+4096
u=Fn4328(m,J,an)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto s
}
*_i32(a,uint32(l0)+72)=u+an
ao=u+(f-J)
*_i32(a,uint32(l0)+68)=ao
aT= *_i32(a,uint32(l0)+76)
K=ao
ap=aT
goto W
X:base.MemoryCopy(m,K,ap,l)
goto Y
J:L= *_i32(a,uint32(l0)+64)
aq=n+s-L+4096
v=Fn4328(m,L,aq)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto r
}
*_i32(a,uint32(l0)+72)=v+aq
ar=v+(f-L)
*_i32(a,uint32(l0)+68)=ar
aV= *_i32(a,uint32(l0)+76)
N=ar
as=aV
goto K
L:base.MemoryCopy(m,N,as,n)
goto M
N:av=au
goto O
P:aw=k
goto Q
B:Q= *_i32(a,uint32(l0)+64)
az=o+ax-Q+4096
x=Fn4328(m,Q,az)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto q
}
*_i32(a,uint32(l0)+72)=az+x
aA=x+(P-Q)
*_i32(a,uint32(l0)+68)=aA
aY= *_i32(a,uint32(l0)+76)
R=aA
aB=aY
goto C
D:base.MemoryCopy(m,R,aB,o)
goto E
F:d= *_i32(a,uint32(l0)+32)
a0= *_i32(a,uint32(d))
if a0!=0{goto Z
}
aa: *_i32(a,uint32(d)+40)=2
*_i32(a,uint32(d)+20)=g
aC= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=aC
if g==aC{e=d
goto d
}
a2=int32(*_u8(a,uint32(l0)+120))
if a2&16==0{goto ab
}
S=d
ac:a5=int32(*_u8(a,uint32(S)+44))
if a5&1!=0{goto ad
}
aD=S
ae:a8= *_i32(a,uint32(l0)+12)
a9= *_i32(a,uint32(l0)+8)
T=m.T0[a9].(func(*base.Module,int32,int32,int32)int32)(m,l0,aD,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
*_i32(a,uint32(l0)+32)=T
if T!=0{e=T
goto d
}
bb= *_i32(a,uint32(l0)+124)
if bb!=0{goto af
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
Z:a1= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=a1
goto aa
d:h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
bc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bc
c=l2
goto a
ab:Fn4163(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
a4= *_i32(a,uint32(l0)+32)
S=a4
goto ac
ad:Fn4164(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(l0)+32)
aD=a7
goto ae
af:c=l2
goto a
G:U= *_i32(a,uint32(l0)+64)
aF=aE-U+4099
y=Fn4328(m,U,aF)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto p
}
*_i32(a,uint32(l0)+72)=aF+y
z=y+(g-U)
goto H
w:Z= *_i32(a,uint32(l0)+64)
aH=p+aG-Z+4096
B=Fn4328(m,Z,aH)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
*_i32(a,uint32(l0)+64)=B
if B==0{goto o
}
*_i32(a,uint32(l0)+72)=aH+B
aI=B+(Y-Z)
*_i32(a,uint32(l0)+68)=aI
bk= *_i32(a,uint32(l0)+76)
aa=aI
aJ=bk
goto x
y:base.MemoryCopy(m,aa,aJ,p)
goto z
}
func Fn6688(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,ag,ah,c,e,ai,aj,ak,x,al,am,y,an,z,ao,ap int32
var aq,ar,f,k,d,b,l,A,as,at,B,au,av,n,o,aw int32
var ax,ay,az,aA,C,D,aB,aC,E,aD,aE,p,q,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,F,aO,G,aP,aQ,aR,H,aS,aT,r int32
var s,aU,aV,aW,aX,aY,aZ,a0,a1,a2,I,a3,J,a4,a5,a6 int32
var K,a7,a8,t,u,a9,ba,bb,bc,bd,be,bf,bg,bh,L,bi int32
var N,bj,bk,bl,O,bm,bn,v,w,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,P,bx,Q,by,bz,bA,bB,bC,bD,bE,R,bF,S,bG int32
var bH,g,T,bI,U,bJ,V,bK,W,bL,bM,bN,bO,bP,bQ,h int32
var X,bR,Y,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,i,Z int32
var b3,aa,b4,j,ab,b5,ac,b6 int32
var ad,ae int64
var b7,b8,b9,ca float64
_,_,_=ap,bO,bU
af=m.G0
ag=m.G4
if af-ag<65536{goto l
}
ah=m.G0
c=ah-96
m.G0=c
e=0
*_i32(a,uint32(c)+88)=e
*_i32(a,uint32(c)+84)=e
*_i32(a,uint32(c)+80)=e
*_i32(a,uint32(c)+76)=e
*_i32(a,uint32(c)+72)=e
ad=0
*_i64(a,uint32(c)+64)=ad
*_i64(a,uint32(c)+56)=ad
*_u8(a,uint32(c)+51)=uint8(e)
ai= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+28)
ak= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(c)+4)=ak
x=16
*_i32(a,uint32(c+x))=c+88
*_i32(a,uint32(c+20))=c- -64
*_i32(a,uint32(c+24))=c+56
*_i32(a,uint32(c+28))=c+51
*_i32(a,uint32(c+32))=c+84
*_i32(a,uint32(c+36))=c+80
*_i32(a,uint32(c))=c+92
*_i32(a,uint32(c)+8)=c+44
*_i32(a,uint32(c)+12)=c+52
al=Fn11539(m,aj,l0+x,9602769,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto m
}
y=ai-83320
an= *_i32(a,uint32(l0)+28)
if uint32(an)<=1{goto n
}
bT= *_i32(a,uint32(c)+84)
bU=Fn6482(m,bT,c+76,c+72)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(c)+88)
bX= *_i32(a,uint32(bW))
b9= *_f64(a,uint32(c)+64)
ca= *_f64(a,uint32(c)+56)
bY=int32(*_u8(a,uint32(c)+51))
bZ= *_i32(a,uint32(c)+76)
b0= *_i32(a,uint32(c)+72)
b1= *_i32(a,uint32(c)+80)
Fn6687(m,y,bX,b9,ca,bY,bZ,b0,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
i= *_i32(a,uint32(c)+76)
if i==0{goto e
}
Z= *_i32(a,uint32(i)+4)
if Z&64!=0{goto e
}
b3= *_i32(a,uint32(i))
aa=b3-1
*_i32(a,uint32(i))=aa
if aa!=0{goto e
}
if Z&128!=0{goto o
}
Fn11415(m,i)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e:j= *_i32(a,uint32(c)+72)
if j==0{goto b
}
ab= *_i32(a,uint32(j)+4)
if ab&64!=0{goto b
}
b5= *_i32(a,uint32(j))
ac=b5-1
*_i32(a,uint32(j))=ac
if ac!=0{goto b
}
if ab&128!=0{goto p
}
Fn11415(m,j)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b:m.G0=c+96
return
l:base.Wasm_trap_unreachable()
for{}
a:return
m: *_i32(a,uint32(l1)+8)=2
goto b
n:z= *_i32(a,uint32(c)+52)
if z==0{goto q
}
f=z
r:k= *_i32(a,uint32(c)+44)
d=m.G0
b=d+ -64
m.G0=b
l=0
*_i32(a,uint32(b)+28)=l
*_i32(a,uint32(b)+24)=l
ae=0
*_i64(a,uint32(b)+16)=ae
*_i64(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+4)=l
A=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=A
at= *(*int32)(unsafe.Add(a,_consts[31]))
B=Fn13251(m,at,8600285,20)
a=m.M
if B!=0{goto s
}
n=0
t:if n!=0{goto u
}
o=0
v:if o!=0{goto w
}
C=A
x:D=Fn13251(m,C,k,f)
a=m.M
if D!=0{goto y
}
bJ=int32(*_u8(a,uint32(b)+57))
if bJ==0{goto j
}
V= *_i32(a,uint32(b)+48)
bK= *_i32(a,uint32(V))
W=bK-1
*_i32(a,uint32(V))=W
if W!=0{goto j
}
bL= *_i32(a,uint32(b)+48)
Fn13802(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
j:bN= *(*int32)(unsafe.Add(a,_consts[30]))
bO=Fn11970(m,bN,8656543,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c:m.G0=b- -64
goto b
q:ao= *(*int32)(unsafe.Add(a,_consts[30]))
ap=Fn11970(m,ao,9600204,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(c)+52)
f=ar
goto r
d:h= *_i32(a,uint32(b)+24)
if h==0{goto c
}
X= *_i32(a,uint32(h)+4)
if X&64!=0{goto c
}
bR= *_i32(a,uint32(h))
Y=bR-1
*_i32(a,uint32(h))=Y
if Y!=0{goto c
}
if X&128!=0{goto z
}
Fn11415(m,h)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto c
A:Fn11415(m,g)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto d
s:au= *_i32(a,uint32(B))
av= *_i32(a,uint32(au)+20)
n=av
goto t
u:o=n+20
goto v
w:aw= *(*int32)(unsafe.Add(a,_consts[32]))
ax=Fn11471(m,o)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
m.T0[aw].(func(*base.Module,int32,int32,int32))(m,3,ax,d+-16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+48)
C=aA
goto x
y:aB= *_i32(a,uint32(D))
aC= *(*int32)(unsafe.Add(a,_consts[31]))
E=Fn13251(m,aC,8453222,22)
a=m.M
if E!=0{goto B
}
p=0
C:if p!=0{goto D
}
q=0
E:if q==0{goto f
}
aF=Fn13254(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=aF
aH= *(*int32)(unsafe.Add(a,_consts[32]))
aI=Fn11471(m,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
m.T0[aH].(func(*base.Module,int32,int32,int32))(m,3,aI,d+-32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+32)
Fn6603(m,aL,k,f,d+-48)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(b)+41))
if aN==0{goto f
}
F= *_i32(a,uint32(b)+32)
aO= *_i32(a,uint32(F))
G=aO-1
*_i32(a,uint32(F))=G
if G!=0{goto f
}
aP= *_i32(a,uint32(b)+32)
Fn13802(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f:aR= *(*int32)(unsafe.Add(a,_consts[31]))
H=Fn13251(m,aR,8453194,27)
a=m.M
if H!=0{goto F
}
r=0
G:if r!=0{goto H
}
s=0
I:if s==0{goto g
}
aU=Fn13254(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=aU
aW= *(*int32)(unsafe.Add(a,_consts[32]))
aX=Fn11471(m,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
m.T0[aW].(func(*base.Module,int32,int32,int32))(m,3,aX,d+-32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+32)
Fn6603(m,a0,k,f,d+-56)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(b)+41))
if a2==0{goto g
}
I= *_i32(a,uint32(b)+32)
a3= *_i32(a,uint32(I))
J=a3-1
*_i32(a,uint32(I))=J
if J!=0{goto g
}
a4= *_i32(a,uint32(b)+32)
Fn13802(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
g:a6= *(*int32)(unsafe.Add(a,_consts[31]))
K=Fn13251(m,a6,8482544,25)
a=m.M
if K!=0{goto J
}
t=0
K:if t!=0{goto L
}
u=0
M:if u==0{goto h
}
a9=Fn13254(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=a9
bb= *(*int32)(unsafe.Add(a,_consts[32]))
bc=Fn11471(m,u)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
m.T0[bb].(func(*base.Module,int32,int32,int32))(m,3,bc,d+-32)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+32)
Fn6604(m,bf,k,f,d+-60)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=int32(*_u8(a,uint32(b)+41))
if bh==0{goto h
}
L= *_i32(a,uint32(b)+32)
bi= *_i32(a,uint32(L))
N=bi-1
*_i32(a,uint32(L))=N
if N!=0{goto h
}
bj= *_i32(a,uint32(b)+32)
Fn13802(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
h:bl= *(*int32)(unsafe.Add(a,_consts[31]))
O=Fn13251(m,bl,8821887,19)
a=m.M
if O!=0{goto N
}
v=0
O:if v!=0{goto P
}
w=0
Q:if w==0{goto i
}
bo=Fn13254(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=bo
bq= *(*int32)(unsafe.Add(a,_consts[32]))
br=Fn11471(m,w)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
m.T0[bq].(func(*base.Module,int32,int32,int32))(m,3,br,d+-32)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+32)
Fn6610(m,bu,k,f,d+-36,d+-40)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(b)+41))
if bw==0{goto i
}
P= *_i32(a,uint32(b)+32)
bx= *_i32(a,uint32(P))
Q=bx-1
*_i32(a,uint32(P))=Q
if Q!=0{goto i
}
by= *_i32(a,uint32(b)+32)
Fn13802(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
i:b7= *_f64(a,uint32(b)+16)
b8= *_f64(a,uint32(b)+8)
bA= *_i32(a,uint32(b)+4)
bB= *_i32(a,uint32(b)+28)
bC= *_i32(a,uint32(b)+24)
Fn6687(m,y,aB,b7,b8,bA,bB,bC,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=int32(*_u8(a,uint32(b)+57))
if bE==0{goto k
}
R= *_i32(a,uint32(b)+48)
bF= *_i32(a,uint32(R))
S=bF-1
*_i32(a,uint32(R))=S
if S!=0{goto k
}
bG= *_i32(a,uint32(b)+48)
Fn13802(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
k:g= *_i32(a,uint32(b)+28)
if g==0{goto d
}
T= *_i32(a,uint32(g)+4)
if T&64!=0{goto d
}
bI= *_i32(a,uint32(g))
U=bI-1
*_i32(a,uint32(g))=U
if U!=0{goto d
}
if T&128==0{goto A
}
Fn38023(m,g)
a=m.M
goto d
B:aD= *_i32(a,uint32(E))
aE= *_i32(a,uint32(aD)+20)
p=aE
goto C
D:q=p+20
goto E
F:aS= *_i32(a,uint32(H))
aT= *_i32(a,uint32(aS)+20)
r=aT
goto G
H:s=r+20
goto I
J:a7= *_i32(a,uint32(K))
a8= *_i32(a,uint32(a7)+20)
t=a8
goto K
L:u=t+20
goto M
N:bm= *_i32(a,uint32(O))
bn= *_i32(a,uint32(bm)+20)
v=bn
goto O
P:w=v+20
goto Q
z:Fn38023(m,h)
a=m.M
goto c
o:Fn38023(m,i)
a=m.M
goto e
p:Fn38023(m,j)
a=m.M
goto b
}
func Fn7922(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ab,c,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,g,av,aw,E,ax,b,F,u,G,v int32
var h,ay,w,H,az,aA,aB,aC,aD,aE,aF,aG,aH,q,r,aI int32
var s,aJ,aK,aL,aM,x,f,y,i,z,j,A,I,o,aN,aO int32
var J,B,aP,k,C,D,aQ,aR,aS,aT,p,aU,e,aV,aW,K int32
var L,N,aX,aY,aZ,a0,a1 int32
var O,a2,a3,P,a4,a5,Q,R,t,S,l,T,U,n,V,W int64
var X,Y,Z,aa int64
_,_,_=aC,aN,aZ
d=0
ab=m.G0
c=ab-80
m.G0=c
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+44)=c- -64
*_i32(a,uint32(c)+40)=c+56
*_i32(a,uint32(c)+36)=c+52
*_i32(a,uint32(c)+32)=c+76
ad=Fn11538(m,ac,8794247,c+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto i
}
O= *_i64(a,uint32(c)+56)
if O<=0{goto j
}
a2= *_i64(a,uint32(c)+64)
if uint64(a2-4294967296)<=18446744069414584320{goto k
}
an= *_i32(a,uint32(c)+52)
if an!=0{goto l
}
Fn13870(m,2,8998563,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
a3= *_i64(a,uint32(c)+56)
P=a3
m:if P<=524287{goto n
}
a4= *_i64(a,uint32(c)+64)
if a4<=16777215{goto o
}
g=Fn11445(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(g)+16)=101
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
aw= *_i32(a,uint32(c)+76)
a5=int64(*_u32(a,uint32(c)+52))
Q= *_i64(a,uint32(c)+56)
E= *_i32(a,uint32(c)+64)
ax=m.G0
b=ax-112
m.G0=b
F=g+20
base.MemoryFill(m,F,int32(0),int32(102))
R=32768
if uint64(Q)<=uint64(R){goto p
}
t=Q
q:if uint64(base.I64_extend_i32_u(int32(uint32(E)>>5)))<=uint64(t){goto r
}
U=int64(uint64(t)>>6)
n=2
s:if int64(uint64(U)>>(uint(n-1)%64))==0{goto t
}
if int64(uint64(U)>>(uint(n)%64))==0{aa=n
goto d
}
V=n+2
if V!=64{n=V
goto s
}
G=63
u:v=G
h=1
v:Fn37028(m,b+80,32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
w=b+80
H=b+16
if 63<uint32(v){e=d
goto b
}
if 1073741823<uint64(base.I64_extend_i32_u(h)<<3){e=d
goto b
}
az=14116
*_u16(a,uint32(H))=uint16(az)
aA=36
*_u8(a,uint32(b+18))=uint8(aA)
aB=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
*_u8(a,uint32(b+20))=uint8(aB)
aC=8391206
aD=int32(*_u8(a,uint32(v)+uint32(_consts[34])))
*_u8(a,uint32(b+19))=uint8(aD)
aE=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(b+24))=uint8(aE)
aF=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(b+23))=uint8(aF)
aG=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(b+22))=uint8(aG)
aH=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(b+21))=uint8(aH)
q=b+25
if q==0{e=d
goto b
}
r=b+74
if r==q{e=d
goto b
}
aI=int32(*_u8(a,uint32(h&63)+uint32(_consts[34])))
*_u8(a,uint32(q))=uint8(aI)
s=r-q
if s==1{e=d
goto b
}
aJ=int32(*_u8(a,uint32(int32(uint32(h)>>6)&63)+uint32(_consts[34])))
*_u8(a,uint32(b+26))=uint8(aJ)
if s==2{e=d
goto b
}
aK=int32(*_u8(a,uint32(int32(uint32(h)>>12)&63)+uint32(_consts[34])))
*_u8(a,uint32(b+27))=uint8(aK)
if s==3{e=d
goto b
}
aL=int32(*_u8(a,uint32(int32(uint32(h)>>18)&63)+uint32(_consts[34])))
*_u8(a,uint32(b+28))=uint8(aL)
if s==4{e=d
goto b
}
aM=int32(*_u8(a,uint32(int32(uint32(h)>>24)&63)+uint32(_consts[34])))
*_u8(a,uint32(b+29))=uint8(aM)
x=b+30
if x==0{e=d
goto b
}
y=x
z=r-x
A=d
f=y
i=z
j=A
w:if 32<=uint32(j){goto x
}
I=int32(*_u8(a,uint32(j+w)))
o=j+1
aN=base.B2i32(32<=uint32(o))
if 32<=uint32(o){goto y
}
aO=int32(*_u8(a,uint32(o+w)))
J=aO<<8|I
B=j+2
if 32<=uint32(B){goto z
}
aP=int32(*_u8(a,uint32(B+w)))
k=aP<<16|J
C=j+3
D=1
e:if i==0{e=d
goto b
}
aQ=int32(*_u8(a,uint32(k&63)+uint32(_consts[34])))
*_u8(a,uint32(f))=uint8(aQ)
if i==1{e=d
goto b
}
aR=int32(*_u8(a,uint32(int32(uint32(k)>>6)&63)+uint32(_consts[34])))
*_u8(a,uint32(f+1))=uint8(aR)
if 32<=uint32(o){p=f+2
goto f
}
if i==2{e=d
goto b
}
aS=int32(*_u8(a,uint32(int32(uint32(k)>>12)&63)+uint32(_consts[34])))
*_u8(a,uint32(f+2))=uint8(aS)
if D==0{p=f+3
goto f
}
if i==3{e=d
goto b
}
aT=int32(*_u8(a,uint32(int32(uint32(k)>>18))+uint32(_consts[34])))
*_u8(a,uint32(f+3))=uint8(aT)
p=f+4
f:if p!=0{y=p
z=f+i-p
A=C
f=y
i=z
j=A
goto w
}
e=d
b:if e==0{goto A
}
*_i64(a,uint32(b+4))=0
*_i32(a,uint32(b+12))=0
aV=Fn37049(m,b+4,aw,base.I32_wrap_i64(a5),b+16,F)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
K=b+4
L= *_i32(a,uint32(K))
if L!=0{goto B
}
C: *_i64(a,uint32(K))=0
*_i32(a,uint32(b+12))=0
if aV!=0{N=0
goto D
}
*(*int32)(unsafe.Add(a,_consts[13]))=28
E:N= -1
D:m.G0=b+112
if N!=0{goto F
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
a1=0
*_u8(a,uint32(g)+121)=uint8(a1)
c:m.G0=c+80
return
a:return
i:af= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
j:Fn11511(m,2,9435437,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
k:Fn11511(m,3,9435437,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
l:P=O
goto m
n: *_i32(a,uint32(c))=524288
Fn11511(m,2,9098386,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
o: *_i32(a,uint32(c)+16)=16777216
Fn11511(m,3,9098386,c+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
d:G=base.I32_wrap_i64(aa)
goto u
t:aa=n-1
goto d
g:X=1073741823
Y=int64(uint64(int64(uint64(t)>>2))>>(uint(base.I64_extend_i32_u(u))%64))
if uint64(X)<=uint64(Y){goto G
}
Z=Y
H:v=u
h=int32(uint32(base.I32_wrap_i64(Z))>>3)
goto v
h:u=base.I32_wrap_i64(W)
goto g
I:W=l-1
goto h
p:t=R
goto q
r:S=base.I64_extend_i32_u(int32(uint32(E)>>11))
l=2
J:if int64(uint64(S)>>(uint(l-1)%64))==0{goto I
}
if int64(uint64(S)>>(uint(l)%64))==0{W=l
goto h
}
T=l+2
if T!=64{l=T
goto J
}
u=63
goto g
G:Z=X
goto H
x:if uint32(r)<=uint32(f){e=d
goto b
}
aU=0
*_u8(a,uint32(f))=uint8(aU)
e=H
goto b
y:k=I
C=o
D=0
goto e
z:k=J
C=B
D=0
goto e
A: *(*int32)(unsafe.Add(a,_consts[13]))=28
goto E
B:Fn38023(m,L)
a=m.M
goto C
F:Fn11415(m,g)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[35]))
aZ=Fn11970(m,aY,8647430,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto c
goto c
}
func Fn8679(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,X,l,k,y,Y,t,Z,z,aa,ab,f,ac,n,ad,ae int32
var A,af,g,b,ag,ah,ai,aj,ak,al,B,am,an,ao,C,ap int32
var aq,o,ar,as,D,at,h,c,au,av,aw,ax,ay,az,aA,E int32
var aB,aC,aD,F,aE,aF,p,aG,aH,G,aI,i,d,aJ,aK,aL int32
var aM,aN,aO,H,aP,aQ,aR,I,aS,aT,J,aU,u,aV,v,q int32
var r,aW,K,aX,aY,aZ,L,a0,w,a1,a2,s,a3,a4,N,a5 int32
var j,e,a6,a7,a8,a9,ba,bb,O,bc,bd,be,P,bf,bg,Q int32
var R,S,T,bh int32
var U,bi,V,W,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int64
_,_,_,_=ai,ax,aL,a8
x=0
X=m.G0
l=X-16
m.G0=l
k= *_i32(a,uint32(l0)+28)
if uint32(k-3)<=4294967293{goto q
}
t=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==4{goto r
}
z=1
aa=Fn11526(m,t,l+8,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{Q=t
R=9
S=z
goto h
}
bi= *_i64(a,uint32(l)+8)
V=bi
s:W=V-1
if uint64(W)<=4{goto t
}
Fn11511(m,1,8494563,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
b:m.G0=l+16
return
h:T=0
Fn11503(m,R,S,T,T,Q)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
q:y=1
Fn11502(m,y,2)
a=m.M
Y=m.ExcPending
if Y==0{Q=x
R=y
S=x
goto h
}
a:return
r:U= *_i64(a,uint32(t))
*_i64(a,uint32(l)+8)=U
V=U
goto s
t:f=l0- -64
switch base.I32_wrap_i64(W)-1{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
default:}
bj=int64(*(*uint8)(unsafe.Add(a,_consts[36])))
if k!=2{goto c
}
ac=int32(*_u8(a,uint32(l0)+72))
if ac==6{goto y
}
A=Fn13649(m,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if A==0{goto b
}
g=A
i:b=Fn11438(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+16)=13
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
ah=0
*_u8(a,uint32(b)+33)=uint8(ah)
bk= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(b)+20)=bk
bl= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+25)=bl
ai=Fn13409(m,b,g,1,64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{goto j
}
al= *_i32(a,uint32(b))
B=al-1
*_i32(a,uint32(b))=B
if B!=0{goto j
}
Fn11415(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j:an=int32(*_u8(a,uint32(g)+4))
if an&64!=0{goto c
}
ao= *_i32(a,uint32(g))
C=ao-1
*_i32(a,uint32(g))=C
if C!=0{goto c
}
Fn11415(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=bj
goto b
x:br=int64(*(*uint8)(unsafe.Add(a,_consts[39])))
if k!=2{goto d
}
a2=int32(*_u8(a,uint32(l0)+72))
if a2==6{goto z
}
N=Fn13649(m,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if N==0{goto b
}
j=N
k:e=Fn11438(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(e)+16)=16
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
a7=0
*_u8(a,uint32(e)+36)=uint8(a7)
bs= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(e)+20)=bs
bt= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(e)+28)=bt
a8=Fn13409(m,e,j,1,64)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=int32(*_u8(a,uint32(j)+4))
if ba&64!=0{goto l
}
bb= *_i32(a,uint32(j))
O=bb-1
*_i32(a,uint32(j))=O
if O!=0{goto l
}
Fn11415(m,j)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
l:bd=int32(*_u8(a,uint32(e)+4))
if bd&64!=0{goto d
}
be= *_i32(a,uint32(e))
P=be-1
*_i32(a,uint32(e))=P
if P!=0{goto d
}
Fn11415(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=br
goto b
u:aT=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if aT!=0{goto A
}
v= *(*int32)(unsafe.Add(a,_consts[43]))
if v!=0{goto B
}
*_i32(a,uint32(l1)+8)=1
e:if k!=2{goto b
}
Fn13803(m,28000416)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(l0)+72))
if aZ==1{goto C
}
L= *_i32(a,uint32(l0)+72)
*(*int32)(unsafe.Add(a,_consts[42]))=L
a0= *_i32(a,uint32(l0)+68)
*(*int32)(unsafe.Add(a,_consts[44]))=a0
w= *_i32(a,uint32(l0)+64)
*(*int32)(unsafe.Add(a,_consts[45]))=w
if L&65280==0{goto b
}
a1= *_i32(a,uint32(w))
*_i32(a,uint32(w))=a1+1
goto b
w:bo=int64(*(*uint8)(unsafe.Add(a,_consts[46])))
if k!=2{goto f
}
aF=int32(*_u8(a,uint32(l0)+72))
if aF==6{goto D
}
G=Fn13649(m,f)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if G==0{goto b
}
i=G
m:d=Fn11438(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(d)+16)=14
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aK=0
*_u8(a,uint32(d)+34)=uint8(aK)
bp= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(d)+20)=bp
bq= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(d)+26)=bq
aL=Fn13409(m,d,i,1,64)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(d)+4))
if aN&64!=0{goto n
}
aO= *_i32(a,uint32(d))
H=aO-1
*_i32(a,uint32(d))=H
if H!=0{goto n
}
Fn11415(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n:aQ=int32(*_u8(a,uint32(i)+4))
if aQ&64!=0{goto f
}
aR= *_i32(a,uint32(i))
I=aR-1
*_i32(a,uint32(i))=I
if I!=0{goto f
}
Fn11415(m,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=bo
goto b
v:bm=int64(*(*uint8)(unsafe.Add(a,_consts[49])))
if k!=2{goto g
}
aq=int32(*_u8(a,uint32(l0)+72))
if aq==6{goto E
}
D=Fn13649(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if D==0{goto b
}
h=D
o:c=Fn11437(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(c)+16)=11
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
av=0
*_u8(a,uint32(c)+31)=uint8(av)
bn= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(c)+20)=bn
aw= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(c)+27)=aw
ax=Fn13409(m,c,h,1,64)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(c)+4))
if az&64!=0{goto p
}
aA= *_i32(a,uint32(c))
E=aA-1
*_i32(a,uint32(c))=E
if E!=0{goto p
}
Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
p:aC=int32(*_u8(a,uint32(h)+4))
if aC&64!=0{goto g
}
aD= *_i32(a,uint32(h))
F=aD-1
*_i32(a,uint32(h))=F
if F!=0{goto g
}
Fn11415(m,h)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=bm
goto b
y:n= *_i32(a,uint32(f))
ad=int32(*_u8(a,uint32(n)+4))
if ad&64!=0{g=n
goto i
}
ae= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ae+1
g=n
goto i
E:o= *_i32(a,uint32(f))
ar=int32(*_u8(a,uint32(o)+4))
if ar&64!=0{h=o
goto o
}
as= *_i32(a,uint32(o))
*_i32(a,uint32(o))=as+1
h=o
goto o
D:p= *_i32(a,uint32(f))
aG=int32(*_u8(a,uint32(p)+4))
if aG&64!=0{i=p
goto m
}
aH= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aH+1
i=p
goto m
A:J= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l1)+8)=J
aU= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(l1)+4)=aU
u= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(l1))=u
if J&65280==0{goto e
}
aV= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aV+1
goto e
B:q=Fn37997(m,v)
a=m.M
r=Fn11462(m,(q+28)&-8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
K=r+20
if q!=0{goto F
}
G: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=r
aX=0
*_u8(a,uint32(q+K))=uint8(aX)
goto e
F:base.MemoryCopy(m,K,v,q)
goto G
C: *(*int32)(unsafe.Add(a,_consts[42]))=0
goto b
z:s= *_i32(a,uint32(f))
a3=int32(*_u8(a,uint32(s)+4))
if a3&64!=0{j=s
goto k
}
a4= *_i32(a,uint32(s))
*_i32(a,uint32(s))=a4+1
j=s
goto k
}
func Fn8810(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,aO,b,aP,aQ,H,aR,u,aS,aa,ab,aT,ac,aU,v,ad int32
var aV,I,w,J,aW,ae,aX,aY,K,L,N,af,ag,ah,ai,O int32
var P,Q,R,aZ,n,h,a0,a1,a2,aj,a3,ak,a4,a5,a6,a7 int32
var a8,al,am,a9,f,o,p,an,S,x,ba,bb,ao,ap,aq,T int32
var i,U,j,V,bc,bd,W,ar,as,at,y,z,be,bf,bg,au int32
var bh,bi,k,av,e,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,aw int32
var bt,bu,bv,bw,g,bx,by,bz,bA,ax,bB,ay,az,A,bC,bD int32
var aA,bE,B,C,bF,aB,bG,bH,q,D,aC,aD,aE,bI,bJ,d int32
var E,X,bK,bL,aF,r,bM,bN,aG,bO,l,aH,bP,F,bQ,bR int32
var aI,bS,aJ,bT,bU,bV,aK,bW,G,bX,bY,aL,bZ,s,b0,aM int32
var b1,aN,b2,b3,c,b4,b5,b6,Y int32
var b7,Z int64
_,_=bq,bv
t=0
aO=m.G0
b=aO-80
m.G0=b
*_i64(a,uint32(b)+72)=0
aP=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
*_u8(a,uint32(b)+70)=uint8(aP)
aQ=int32(*(*uint16)(unsafe.Add(a,_consts[53])))
*_u16(a,uint32(b)+68)=uint16(aQ)
H= *_i32(a,uint32(l0)+28)
if uint32(H-5)<=4294967292{goto p
}
u=l0+48
aS=int32(*_u8(a,uint32(l0)+56))
if aS!=6{goto q
}
ac= *_i32(a,uint32(u))
if ac!=0{v=ac
goto i
}
aU= *_i32(a,16)
I=0
w=aU
r:if H==2{n=0
goto e
}
J=l0+80
aW=int32(*_u8(a,uint32(l0)+88))
if aW==4{goto s
}
ae=3
aX=Fn11526(m,J,b+72,ae)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto j
}
K=J
L=ae
N=0
k:O=K
P=L
Q=N
R=9
l:Fn11503(m,R,P,0,Q,O)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c:m.G0=b+80
return
e:h=l0- -64
a0=int32(*_u8(a,uint32(l0)+72))
if a0==9{goto t
}
ak=t
u:Fn11185(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if n!=0{goto v
}
a8=int32(*_u8(a,uint32(b)+72))
if a8&16!=0{f=0
goto g
}
al= *(*int32)(unsafe.Add(a,_consts[54]))
if al!=0{f=al
goto g
}
am=Fn11243(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=am
f=am
g:o=I+20
Z= *_i64(a,uint32(b)+72)
if Z&8!=0{k=97
goto d
}
if Z&2==0{goto w
}
p=99
if uint32(w)<3{k=p
goto d
}
if w<3{k=p
goto d
}
an=w+o-3
S=o
x:x=Fn37982(m,S,58,an+1-S)
a=m.M
if x==0{k=p
goto d
}
ba=int32(*_u8(a,uint32(x)+2))
if ba==47{goto y
}
z:ao=x+1
if uint32(ao)<=uint32(an){S=ao
goto x
}
k=p
d: *_u8(a,uint32(b)+68)=uint8(k)
w:av=0
*_u8(a,uint32(b)+70)=uint8(av)
e=Fn11241(m,o,b+68,base.I32_wrap_i64(Z)&1|8,av,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if e==0{goto A
}
bl=int32(*_u8(a,uint32(b)+72))
if bl&2==0{goto m
}
bm=Fn11214(m,e,6,0,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto B
}
C:bq=Fn11207(m,e,3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn11186(m,f)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aw=0
Fn10898(m,aw,2,8782164,aw)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
D:n=0
goto e
p:Fn11502(m,2,4)
a=m.M
aR=m.ExcPending
if aR==0{O=t
P=t
Q=t
R=1
goto l
}
a:return
j:af=4
if H!=af{n=0
goto e
}
ag=9
ah=l0+96
ai=int32(*_u8(a,uint32(l0)+104))
if ai==ag{n=ah
goto e
}
if ai==1{goto D
}
O=ah
P=af
Q=15
R=ag
goto l
i:ad= *_i32(a,uint32(v)+16)
aV=Fn37997(m,v+20)
a=m.M
if ad==aV{I=v
w=ad
goto r
}
K=u
L=1
N=16
goto k
q:aa=1
ab=Fn11520(m,u,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ab!=0{v=ab
goto i
}
K=u
L=aa
N=16
goto k
s:b7= *_i64(a,uint32(J))
*_i64(a,uint32(b)+72)=b7
goto j
t:a1= *(*int32)(unsafe.Add(a,_consts[55]))
a2= *(*int32)(unsafe.Add(a,_consts[56]))
aj=Fn13506(m,h,8783558,a1,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if aj==0{goto c
}
ak=aj
goto u
v:a5= *(*int32)(unsafe.Add(a,_consts[57]))
a6=Fn13505(m,n,8450230,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f=a6
goto g
E:ap=9439286
aq=int32(*_u8(a,uint32(o)))
if aq!=0{goto F
}
at=ap
G:y=at
z=0
h:be=Fn37838(m,z)
a=m.M
bf=int32(*_u8(a,uint32(y)))
bg=Fn37838(m,bf)
a=m.M
if be-bg==0{k=p
goto d
}
au=0
Fn10898(m,au,2,8592122,au)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn11186(m,f)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
y:bb=int32(*_u8(a,uint32(x)+1))
if bb==47{goto E
}
goto z
F:T=I+21
i=ap
U=6
j=aq
H:V=int32(*_u8(a,uint32(i)))
if V==0{y=i
z=j
goto h
}
if U==0{y=i
z=j
goto h
}
if j!=V{goto I
}
J:W=1
ar=i+W
as=int32(*_u8(a,uint32(T)))
if as!=0{T=T+W
i=ar
U=U-W
j=as
goto H
}
at=ar
goto G
I:bc=Fn37838(m,j)
a=m.M
bd=Fn37838(m,V)
a=m.M
if bc!=bd{y=i
z=j
goto h
}
goto J
A:Fn11186(m,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:bu=int32(*_u8(a,uint32(b)+68))
if bu==99{goto K
}
L:g= -1
bx=int32(*_u8(a,uint32(l0)+72))
switch bx-1{case 0,1,2,3,4:goto M
case 5:goto n
case 6:goto N
case 7:goto O
case 8:goto P
default:c=g
}
b:b4=Fn11207(m,e,3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn11186(m,f)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Y=0
if base.B2i32(b4==Y)&base.B2i32(Y<=c)==Y{goto Q
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(c)
goto c
B:bo=Fn11214(m,e,6,2,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{goto m
}
goto C
K:bv=Fn11227(m,e,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto L
O:aJ= *_i32(a,uint32(h))
bT= *_i32(a,uint32(aJ)+20)
if bT==0{c=g
goto b
}
bU=Fn13564(m,aJ,b+48,6)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU!=0{c=g
goto b
}
aK= *_i32(a,uint32(b)+48)
bW= *_i32(a,uint32(aK)+16)
G=Fn11217(m,e,aK+20,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if G== -1{s=g
goto o
}
bY= *_i32(a,uint32(b)+48)
aL= *_i32(a,uint32(bY)+16)
if aL==G{goto R
}
*_i32(a,uint32(b)+36)=aL
*_i32(a,uint32(b)+32)=G
Fn10898(m,0,2,8994847,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
s=g
o:b0=int32(*_u8(a,uint32(b)+57))
if b0==0{c=s
goto b
}
aM= *_i32(a,uint32(b)+48)
b1= *_i32(a,uint32(aM))
aN=b1-1
*_i32(a,uint32(aM))=aN
if aN!=0{c=s
goto b
}
b2= *_i32(a,uint32(b)+48)
Fn11415(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
c=s
goto b
N:B=0
C= *_i32(a,uint32(h))
bF= *_i32(a,uint32(C)+24)
if bF==B{c=B
goto b
}
aB= *_i32(a,uint32(C)+20)
if aB==0{c=B
goto b
}
bG= *_i32(a,uint32(C)+8)
bH= *_i32(a,uint32(C)+16)
q=bH
D=B
aC=aB
S:aD=int32(*_u8(a,uint32(q+8)))
if aD!=6{goto T
}
bJ= *_i32(a,uint32(q))
d=0
E=bJ
U:X= *_i32(a,uint32(E)+16)
if X!=0{goto V
}
r=D
W:if d==0{l=r
goto f
}
bM=int32(*_u8(a,uint32(d)+4))
if bM&64!=0{l=r
goto f
}
bN= *_i32(a,uint32(d))
aG=bN-1
*_i32(a,uint32(d))=aG
if aG!=0{l=r
goto f
}
Fn11415(m,d)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
l=r
f:aH=aC-1
if aH!=0{q=q+(32-bG<<2&16)
D=l
aC=aH
goto S
}
c=l
goto b
n:ay= *_i32(a,uint32(h))
az= *_i32(a,uint32(ay)+16)
if az==0{goto X
}
A=Fn11217(m,e,ay+20,az)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if A== -1{c=g
goto b
}
bD= *_i32(a,uint32(h))
aA= *_i32(a,uint32(bD)+16)
if aA==A{goto Y
}
*_i32(a,uint32(b)+4)=aA
*_i32(a,uint32(b))=A
Fn10898(m,0,2,8994847,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=g
goto b
M:Fn13646(m,h)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto n
P:by=Fn11230(m,ak,e,-1,b+48)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+48)
if by!=0{goto Z
}
ax=bA
aa:c=ax
goto b
Z:ax= -1
goto aa
X:c=0
goto b
Y:c=A
goto b
ab: *_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)=aF
Fn10898(m,0,2,8614158,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
F= -1
if d==0{c=F
goto b
}
bQ=int32(*_u8(a,uint32(d)+4))
if bQ&64!=0{c=F
goto b
}
bR= *_i32(a,uint32(d))
aI=bR-1
*_i32(a,uint32(d))=aI
if aI!=0{c=F
goto b
}
Fn11415(m,d)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=F
goto b
T:if aD==0{l=D
goto f
}
aE=Fn13655(m,q)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d=aE
E=aE
goto U
V:bK=Fn11217(m,e,E+20,X)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aF= *_i32(a,uint32(E)+16)
if bK!=aF{goto ab
}
r=D+X
goto W
R:s=G
goto o
Q: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn9210(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,aI,b,D,aJ,V,E,o,aK,aL,t,W,c,X,aM,aN int32
var u,Y,d,Z,aO,aP,v,aa,e,F,ab,ac,ad,aQ,aR,w int32
var G,ae,af,ag,aS,aT,r,ah,ai,aj,h,i,j,k,aU,H int32
var I,ak,J,aV,aW,aX,aY,al,am,aZ,f,a0,a1,a2,K,a3 int32
var a4,a5,L,a6,a7,a8,an,a9,ba,x,bb,bc,ao,bd,be,bf int32
var bg,bh,bi,ap,bj,bk,y,bl,N,aq,bm,ar,z,as,at,g int32
var s,bn,bo,au,A,av,bp,bq,B,br,bs,O,bt,bu,bv,bw int32
var bx,l,by,p,P,bz,Q,bA,aw,bB,R,S,q,ax,bC,ay int32
var bD,T,az,bE,bF,U,aA,aB,aC,aD,bG,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ int32
var bR,bS,C,aE,aF,aG,bT,aH,bU,bV int64
n=0
aI=m.G0
b=aI-12352
m.G0=b
*_i32(a,uint32(b)+32)=n
*_i64(a,uint32(b)+16)=0
D= *_i32(a,uint32(l0)+28)
if uint32(D-7)<=4294967292{goto n
}
V=l0+48
E=7
o=9
aK=int32(*_u8(a,uint32(l0)+56))
if aK==10{goto o
}
t=V
p:W=int32(*_u8(a,uint32(t)+8))
if W==7{c=t
goto q
}
if W!=1{goto r
}
c=0
q:X=l0- -64
aM=int32(*_u8(a,uint32(l0)+72))
if aM==10{goto s
}
u=X
t:Y=int32(*_u8(a,uint32(u)+8))
if Y==7{d=u
goto u
}
if Y!=1{goto v
}
d=0
u:Z=l0+80
aO=int32(*_u8(a,uint32(l0)+88))
if aO==10{goto w
}
v=Z
x:aa=int32(*_u8(a,uint32(v)+8))
if aa==7{e=v
goto y
}
if aa!=1{goto z
}
e=0
y:F=l0+96
ab=int32(*_u8(a,uint32(l0)+104))
if ab!=4{goto A
}
bR= *_i64(a,uint32(F))
*_i64(a,uint32(b)+24)=bR
w=0
f:if D==4{goto B
}
G=l0+112
ae=int32(*_u8(a,uint32(l0)+120))
if ae!=4{goto C
}
bS= *_i64(a,uint32(G))
*_i64(a,uint32(b)+16)=bS
r=0
g:ah=6
if D!=ah{H=r
goto d
}
ai=l0+128
aj=int32(*_u8(a,uint32(l0)+136))
if aj==9{I=ai
ak=r
goto h
}
if aj==1{H=r
goto d
}
h=ai
i=ah
j=15
k=o
c:Fn11503(m,k,i,0,j,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+12352
return
h:J=0
*_i32(a,uint32(b)+uint32(_consts[58]))=J
*_i32(a,uint32(b)+uint32(_consts[59]))=J
*_i32(a,uint32(b)+36)=J
Fn11185(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if I!=0{goto D
}
al= *(*int32)(unsafe.Add(a,_consts[54]))
if al!=0{f=al
goto i
}
am=Fn11243(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=am
f=am
i:if c!=0{goto E
}
K=0
F:if d!=0{goto G
}
L=K
H:if e!=0{goto I
}
an=L
J:if an==0{goto K
}
x= *_i32(a,uint32(b)+32)
if 1024<=x{goto L
}
C= *_i64(a,uint32(b)+16)
ao=1
if w&(ak^ao)!=ao{goto j
}
if C==0{goto j
}
Fn11186(m,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn11511(m,5,8793386,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
d:I=0
ak=H
goto h
n:Fn11502(m,4,6)
a=m.M
aJ=m.ExcPending
if aJ==0{h=n
i=n
j=n
k=1
goto c
}
a:return
o:aL= *_i32(a,uint32(V))
t=aL+8
goto p
r:h=t
i=1
j=E
k=o
goto c
s:aN= *_i32(a,uint32(X))
u=aN+8
goto t
v:h=u
i=2
j=E
k=o
goto c
w:aP= *_i32(a,uint32(Z))
v=aP+8
goto x
z:h=v
i=3
j=E
k=o
goto c
M:ad=4
aQ=Fn11526(m,F,b+24,ad)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{h=F
i=ad
j=ac
k=o
goto c
}
w=0
goto f
A:ac=1
if ab!=ac{goto M
}
*_i64(a,uint32(b)+24)=0
w=1
goto f
B:H=1
goto d
N:ag=5
aS=Fn11526(m,G,b+16,ag)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{h=G
i=ag
j=af
k=o
goto c
}
r=0
goto g
C:af=1
if ae!=af{goto N
}
*_i64(a,uint32(b)+16)=0
r=1
goto g
D:aW= *(*int32)(unsafe.Add(a,_consts[57]))
aX=Fn13505(m,I,8450230,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
f=aX
goto i
E:a0= *_i32(a,uint32(c))
a1=Fn9211(m,a0,b+8236,b+32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
K=a1
goto F
G:a3= *_i32(a,uint32(d))
a4=Fn9211(m,a3,b+4136,b+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
L=a4+K
goto H
I:a6= *_i32(a,uint32(e))
a7=Fn9211(m,a6,b+36,b+32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
an=a7+L
goto J
K:Fn11186(m,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn13880(m,9047242,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
L:Fn10952(m,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn11186(m,f)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:if w==0{goto O
}
ap=n
P:if c!=0{goto Q
}
T=x
R:az=Fn14049(m,T+1,b+8236,b+4136,b+36,ap)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn11186(m,f)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if az!= -1{goto S
}
U= *(*int32)(unsafe.Add(a,_consts[13]))
aA= *(*int32)(unsafe.Add(a,_consts[60]))
if aA==0{goto T
}
aC=aA
U:if uint32(U)<=76{goto V
}
aD=0
W:bG=int32(*_u16(a,uint32(aD<<1)+uint32(_consts[61])))
bH= *_i32(a,uint32(aC)+20)
bI=Fn37851(m,bG+26781896,bH)
a=m.M
*_i32(a,uint32(b)+8)=T
*_i32(a,uint32(b)+4)=bI
*_i32(a,uint32(b))=U
Fn10898(m,0,2,9534166,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
O:aE= *_i64(a,uint32(b)+24)
if aE<0{goto X
}
if C<0{goto Y
}
aF=1000000
aG=base.I64_div_u_s(C,aF)
*_i64(a,uint32(b)+uint32(_consts[62]))=aE+aG
*_i64(a,uint32(b)+uint32(_consts[63]))=C-aG*aF
ap=b+12336
goto P
X:Fn11186(m,f)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn11511(m,4,9434711,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
Y:Fn11186(m,f)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn11511(m,5,9434711,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
S:if c!=0{goto Z
}
aa:if d!=0{goto ab
}
ac:if e!=0{goto ad
}
k: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(az)
goto b
ae:Fn13803(m,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=y
Fn11186(m,f)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if d!=0{goto af
}
ag:if e!=0{goto ah
}
ai: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(q)
goto b
Q:bj= *_i32(a,uint32(c))
bk= *_i32(a,uint32(bj)+24)
y=Fn13257(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
N= *_i32(a,uint32(c))
aq= *_i32(a,uint32(N)+20)
if aq!=0{goto aj
}
ay=x
ak:Fn13315(m,y)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
T=ay
goto R
aj:bm= *_i32(a,uint32(N)+16)
ar=0
z=ar
as=aq
at=ar
g=bm
s=n
al:bn=int32(*_u8(a,uint32(N)+8))
if bn&4!=0{goto am
}
bo= *_i32(a,uint32(g)+24)
bT= *_i64(a,uint32(g)+16)
au=z
aH=bT
A=bo
av=g+32
an:bp=int32(*_u8(a,uint32(g)+8))
switch bp{case 0:q=s
goto e
default:B=g
case 10:goto ao
}
ap:br= *(*int32)(unsafe.Add(a,_consts[55]))
bs= *(*int32)(unsafe.Add(a,_consts[56]))
O=Fn13506(m,B,8783558,br,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if O==0{q=s
goto e
}
bU= *_i64(a,uint32(O)+144)
bV= *_i64(a,uint32(O)+136)
if bU<=bV{q=s
goto e
}
if A==0{goto aq
}
bw=Fn13286(m,y,A,B)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
l=bw
ar:by=int32(*_u8(a,uint32(l)+9))
if by==0{goto l
}
p= *_i32(a,uint32(l))
P= *_i32(a,uint32(p))
bz=int32(*_u8(a,uint32(l)+8))
if bz!=10{goto as
}
if P!=1{goto at
}
Q= *_i32(a,uint32(p)+8)
bA= *_i32(a,uint32(p)+12)
aw= *_i32(a,uint32(p)+16)
*_i32(a,uint32(l)+8)=aw
*_i32(a,uint32(l)+4)=bA
*_i32(a,uint32(l))=Q
if aw&65280==0{goto l
}
bB= *_i32(a,uint32(Q))
R=bB
S=Q
m: *_i32(a,uint32(S))=R+1
l:q=s+1
e:ax=as-1
if ax!=0{z=au
as=ax
at=A
g=av
s=q
goto al
}
if 0<q{goto ae
}
bC= *_i32(a,uint32(b)+32)
ay=bC
goto ak
am:au=z+1
aH=base.I64_extend_i32_u(z)
A=at
av=g+16
goto an
ao:bq= *_i32(a,uint32(g))
B=bq+8
goto ap
aq:bu=Fn13303(m,y,aH,B)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
l=bu
goto ar
as:R=P
S=p
goto m
at:R=P
S=p
goto m
T:aB=28255024
*(*int32)(unsafe.Add(a,_consts[60]))=aB
aC=aB
goto U
V:aD=U
goto W
af:Fn13803(m,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(d)+8)=7
*_i32(a,uint32(d))=23707240
goto ag
ah:Fn13803(m,e)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(e)+8)=7
*_i32(a,uint32(e))=23707240
goto ai
Z:Fn9212(m,c,b+8236)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto aa
ab:Fn9212(m,d,b+4136)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto ac
ad:Fn9212(m,e,b+36)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto k
goto k
}
func Fn9403(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,T,b,x,y,U,t,V,W,z,A,X,u,Y,v,Z int32
var B,aa,ab,C,D,E,F,G,H,I,ac,c,ad,d,ae,af int32
var e,ag,ah,ai,f,aj,ak,g,al,am,h,an,ao,i,ap,aq int32
var j,ar,as,at,J,au,k,av,aw,ax,K,L,ay,az,aA,aB int32
var l,aC,aD,N,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,n int32
var aP,aQ,O,aR,aS,aT,aU,aV,o,aW,aX,P,aY,aZ,a0,a1 int32
var a2,p,a3,a4,Q,a5,a6,a7,a8,a9,q,ba,bb,R,bc,bd int32
var be,bf,bg,r,bh,bi,S,bj,bk,bl,bm,bn,bo int32
var bp,s,bq,br int64
_,_,_,_,_,_,_,_=aA,aH,aN,aU,a1,a8,bf,bm
w=0
T=m.G0
b=T-48
m.G0=b
*_i64(a,uint32(b)+40)= -1
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto g
}
t=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==6{goto h
}
z=1
A=Fn11520(m,t,z)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if A!=0{u=A
goto d
}
F=9
G=t
H=z
I=4
i:Fn11503(m,F,H,0,I,G)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
e:m.G0=b+48
return
c:c=Fn9401(m,u+20,Y,b+23)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if c==0{goto j
}
s= *_i64(a,uint32(b)+40)
if 0<=s{goto k
}
J=Fn13254(m)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
k= *_i32(a,uint32(c))
if k!=0{goto l
}
m:l= *_i32(a,uint32(c)+12)
if l!=0{goto n
}
o:aJ=int32(*_u8(a,uint32(b)+23))
if aJ==1{goto p
}
q:n= *_i32(a,uint32(c)+4)
if n!=0{goto r
}
s:o= *_i32(a,uint32(c)+8)
if o!=0{goto t
}
u:p= *_i32(a,uint32(c)+20)
if p!=0{goto v
}
w:q= *_i32(a,uint32(c)+24)
if q!=0{goto x
}
y:r= *_i32(a,uint32(c)+28)
if r==0{goto a
}
*_i32(a,uint32(b)+24)=r
bh=int32(*_u8(a,uint32(r)+4))
if bh&64!=0{goto z
}
bi= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bi+1
S=262
A: *_i32(a,uint32(b)+32)=S
bj= *_i32(a,uint32(l1))
bk= *(*int32)(unsafe.Add(a,_consts[64]))
bl= *_i32(a,uint32(bk)+164)
bm=Fn13285(m,bj,bl,b+24)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
a:Fn9400(m,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
goto e
f:F=C
G=D
H=E
I=0
goto i
g:y=1
Fn11502(m,y,2)
a=m.M
U=m.ExcPending
if U==0{C=y
D=w
E=w
goto f
}
b:return
d:Y= *_i32(a,uint32(u)+16)
if x==1{goto c
}
v=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{goto B
}
B=2
aa=Fn11526(m,v,b+40,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!=0{goto c
}
C=9
D=v
E=B
goto f
h:W= *_i32(a,uint32(t))
u=W
goto d
B:bp= *_i64(a,uint32(v))
*_i64(a,uint32(b)+40)=bp
goto c
j: *_i32(a,uint32(l1)+8)=2
goto e
k:if uint64(s)<=7{goto C
}
*_i64(a,uint32(b))=s
Fn11511(m,2,8758262,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto a
C:switch base.I32_wrap_i64(s)-1{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
default:}
d= *_i32(a,uint32(c))
if d==0{goto a
}
*_i32(a,uint32(l1))=d
ae=int32(*_u8(a,uint32(d)+4))
if ae&64!=0{goto K
}
af= *_i32(a,uint32(d))
*_i32(a,uint32(d))=af+1
*_i32(a,uint32(l1)+8)=262
goto a
J:j= *_i32(a,uint32(c)+28)
if j==0{goto a
}
*_i32(a,uint32(l1))=j
ar=int32(*_u8(a,uint32(j)+4))
if ar&64!=0{goto L
}
as= *_i32(a,uint32(j))
*_i32(a,uint32(j))=as+1
*_i32(a,uint32(l1)+8)=262
goto a
I:i= *_i32(a,uint32(c)+24)
if i==0{goto a
}
*_i32(a,uint32(l1))=i
ap=int32(*_u8(a,uint32(i)+4))
if ap&64!=0{goto M
}
aq= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aq+1
*_i32(a,uint32(l1)+8)=262
goto a
H:h= *_i32(a,uint32(c)+20)
if h==0{goto a
}
*_i32(a,uint32(l1))=h
an=int32(*_u8(a,uint32(h)+4))
if an&64!=0{goto N
}
ao= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ao+1
*_i32(a,uint32(l1)+8)=262
goto a
G:g= *_i32(a,uint32(c)+8)
if g==0{goto a
}
*_i32(a,uint32(l1))=g
al=int32(*_u8(a,uint32(g)+4))
if al&64!=0{goto O
}
am= *_i32(a,uint32(g))
*_i32(a,uint32(g))=am+1
*_i32(a,uint32(l1)+8)=262
goto a
F:f= *_i32(a,uint32(c)+4)
if f==0{goto a
}
*_i32(a,uint32(l1))=f
aj=int32(*_u8(a,uint32(f)+4))
if aj&64!=0{goto P
}
ak= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ak+1
*_i32(a,uint32(l1)+8)=262
goto a
E:ai=int32(*_u8(a,uint32(b)+23))
if ai!=1{goto a
}
bq=int64(*_u16(a,uint32(c)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=bq
goto a
D:e= *_i32(a,uint32(c)+12)
if e==0{goto a
}
*_i32(a,uint32(l1))=e
ag=int32(*_u8(a,uint32(e)+4))
if ag&64!=0{goto Q
}
ah= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ah+1
*_i32(a,uint32(l1)+8)=262
goto a
K: *_i32(a,uint32(l1)+8)=6
goto a
Q: *_i32(a,uint32(l1)+8)=6
goto a
P: *_i32(a,uint32(l1)+8)=6
goto a
O: *_i32(a,uint32(l1)+8)=6
goto a
N: *_i32(a,uint32(l1)+8)=6
goto a
M: *_i32(a,uint32(l1)+8)=6
goto a
L: *_i32(a,uint32(l1)+8)=6
goto a
l: *_i32(a,uint32(b)+24)=k
av=int32(*_u8(a,uint32(k)+4))
if av&64==0{goto R
}
K=J
L=6
S: *_i32(a,uint32(b)+32)=L
ay= *(*int32)(unsafe.Add(a,_consts[64]))
az= *_i32(a,uint32(ay)+128)
aA=Fn13285(m,K,az,b+24)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto m
R:aw= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aw+1
ax= *_i32(a,uint32(l1))
K=ax
L=262
goto S
n: *_i32(a,uint32(b)+24)=l
aC=int32(*_u8(a,uint32(l)+4))
if aC&64!=0{goto T
}
aD= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aD+1
N=262
U: *_i32(a,uint32(b)+32)=N
aE= *_i32(a,uint32(l1))
aF= *(*int32)(unsafe.Add(a,_consts[64]))
aG= *_i32(a,uint32(aF)+132)
aH=Fn13285(m,aE,aG,b+24)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
goto o
T:N=6
goto U
p: *_i32(a,uint32(b)+32)=4
br=int64(*_u16(a,uint32(c)+16))
*_i64(a,uint32(b)+24)=br
aK= *_i32(a,uint32(l1))
aL= *(*int32)(unsafe.Add(a,_consts[64]))
aM= *_i32(a,uint32(aL)+136)
aN=Fn13285(m,aK,aM,b+24)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto q
r: *_i32(a,uint32(b)+24)=n
aP=int32(*_u8(a,uint32(n)+4))
if aP&64!=0{goto V
}
aQ= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aQ+1
O=262
W: *_i32(a,uint32(b)+32)=O
aR= *_i32(a,uint32(l1))
aS= *(*int32)(unsafe.Add(a,_consts[64]))
aT= *_i32(a,uint32(aS)+140)
aU=Fn13285(m,aR,aT,b+24)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
goto s
V:O=6
goto W
t: *_i32(a,uint32(b)+24)=o
aW=int32(*_u8(a,uint32(o)+4))
if aW&64!=0{goto X
}
aX= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aX+1
P=262
Y: *_i32(a,uint32(b)+32)=P
aY= *_i32(a,uint32(l1))
aZ= *(*int32)(unsafe.Add(a,_consts[64]))
a0= *_i32(a,uint32(aZ)+148)
a1=Fn13285(m,aY,a0,b+24)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
goto u
X:P=6
goto Y
v: *_i32(a,uint32(b)+24)=p
a3=int32(*_u8(a,uint32(p)+4))
if a3&64!=0{goto Z
}
a4= *_i32(a,uint32(p))
*_i32(a,uint32(p))=a4+1
Q=262
aa: *_i32(a,uint32(b)+32)=Q
a5= *_i32(a,uint32(l1))
a6= *(*int32)(unsafe.Add(a,_consts[64]))
a7= *_i32(a,uint32(a6)+156)
a8=Fn13285(m,a5,a7,b+24)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
goto w
Z:Q=6
goto aa
x: *_i32(a,uint32(b)+24)=q
ba=int32(*_u8(a,uint32(q)+4))
if ba&64!=0{goto ab
}
bb= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bb+1
R=262
ac: *_i32(a,uint32(b)+32)=R
bc= *_i32(a,uint32(l1))
bd= *(*int32)(unsafe.Add(a,_consts[64]))
be= *_i32(a,uint32(bd)+160)
bf=Fn13285(m,bc,be,b+24)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
goto y
ab:R=6
goto ac
z:S=6
goto A
}
func Fn10043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aX,aY,aZ,b,g,q,a0,K,ad,ae,af,ag,L,ah,r,a1 int32
var ai,a2,a3,a4,a5,a6,a7,a8,a9,aj,s,ba,N,ak,al,am int32
var an,O,ao,t,bb,ap,bc,bd,be,c,P,n,e,u,Q,h int32
var R,aq,bf,bg,bh,bi,ar,v,w,bj,as,at,bk,bl,bm,au int32
var bn,bo,x,o,S,y,av,z,aw,T,ax,bp,bq,f,i,ay int32
var az,br,bs,A,U,bt,B,aA,C,bu,aB,aC,d,bv,V,j int32
var D,bw,bx,k,E,by,W,aD,aE,aF,aG,X,aH,F,bz,aI int32
var bA,bB,aJ,Y,bC,aK,l,G,bD,Z,aL,aM,aN,aO,aa,aP int32
var H,bE,aQ,bF,bG,bH,bI,bJ,p,I,bK,ab,aR,aS,aT,aU int32
var ac,aV,J,bL,aW,bM,bN,bO int32
var bP,bQ int64
_=bj
aX=m.G0
aY=m.G4
if aX-aY<65536{goto z
}
aZ=m.G0
b=aZ-256
m.G0=b
if l3!=0{goto A
}
B:a7= *_i32(a,uint32(l2))
if uint32(l1)<uint32(a7){goto C
}
aj=0
D:if aj!=0{goto b
}
s= *_i32(a,uint32(l2))
if uint32(l1)<uint32(s){goto c
}
ba=int32(*_u8(a,uint32(l2)+8))
if ba==0{goto c
}
N=l1+1
ak=3
al=7
am=0
an=int32(uint32(N)>>(uint(ak)%32))+base.B2i32(N&al!=am)
O=int32(uint32(s)>>(uint(ak)%32))+base.B2i32(s&al!=am)
if an!=O{goto E
}
F: *_i32(a,uint32(l2))=N
c:bb= *_i32(a,uint32(l2)+4)
ap=bb+int32(uint32(l1)>>3)
bc=int32(*_u8(a,uint32(ap)))
bd=int32(int64(bc)|int64(int32(1)<<(uint(l1&7)%32)))
*_u8(a,uint32(ap))=uint8(bd)
be= *_i32(a,uint32(l0)+64)
if uint32(be)<=uint32(l1){goto b
}
c=l1
P=l1*272
n=l1*28
G:e= *_i32(a,uint32(l0)+68)
u=e+n
Q= *_i32(a,uint32(u+16))
h= *_i32(a,uint32(u+8))
R= *_i32(a,uint32(u+4))
aq=int32(*_u8(a,uint32(u+24)))
switch aq-42{case 0:goto H
case 1,2,4,5:goto I
default:case 19:goto J
case 20,66,119,155:goto K
case 35,83:goto L
case 36,84:goto M
case 65:goto N
case 69:goto O
case 120:goto P
case 121:goto Q
case 145,146,153:goto R
case 166:goto S
case 211:goto T
}
d:p=c+1
I= *_i32(a,uint32(l2))
if uint32(p)<uint32(I){goto e
}
bK=int32(*_u8(a,uint32(l2)+8))
if bK==0{goto e
}
ab=c+2
aR=3
aS=7
aT=0
aU=int32(uint32(ab)>>(uint(aR)%32))+base.B2i32(ab&aS!=aT)
ac=int32(uint32(I)>>(uint(aR)%32))+base.B2i32(I&aS!=aT)
if aU!=ac{goto U
}
V: *_i32(a,uint32(l2))=ab
e:bL= *_i32(a,uint32(l2)+4)
aW=bL+int32(uint32(p)>>3)
bM=int32(*_u8(a,uint32(aW)))
bN=int32(int64(bM)|int64(int32(1)<<(uint(p&7)%32)))
*_u8(a,uint32(aW))=uint8(bN)
bO= *_i32(a,uint32(l0)+64)
if uint32(p)<uint32(bO){c=p
P=P+272
n=n+28
goto G
}
b:m.G0=b+256
return
z:base.Wasm_trap_unreachable()
for{}
A:g= *_i32(a,uint32(l3)+8)
q= *_i32(a,uint32(g))
if uint32(l1)<uint32(q){goto f
}
a0=int32(*_u8(a,uint32(g)+8))
if a0==0{goto f
}
K=l1+1
ad=3
ae=7
af=0
ag=int32(uint32(K)>>(uint(ad)%32))+base.B2i32(K&ae!=af)
L=int32(uint32(q)>>(uint(ad)%32))+base.B2i32(q&ae!=af)
if ag!=L{goto W
}
X: *_i32(a,uint32(g))=K
f:a1= *_i32(a,uint32(g)+4)
ai=a1+int32(uint32(l1)>>3)
a2=int32(*_u8(a,uint32(ai)))
a3=int32(int64(a2)|int64(int32(1)<<(uint(l1&7)%32)))
*_u8(a,uint32(ai))=uint8(a3)
a4= *_i32(a,uint32(l3)+16)
a5= *_i32(a,uint32(l0)+68)
a6= *_i32(a,uint32(a5+l1*28)+20)
*_i32(a,uint32(a4+l1*272))=a6
goto B
W:ah=Fn38024(m,1,ag)
a=m.M
r= *_i32(a,uint32(g)+4)
if q!=0{goto Y
}
if r==0{goto g
}
h:Fn38023(m,r)
a=m.M
g: *_i32(a,uint32(g)+4)=ah
goto X
Y:if r==0{goto g
}
if L==0{goto h
}
base.MemoryCopy(m,ah,r,L)
goto h
C:a8= *_i32(a,uint32(l2)+4)
a9=int32(*_u8(a,uint32(a8+int32(uint32(l1)>>3))))
aj=a9&(int32(1)<<(uint(l1&7)%32))
goto D
E:ao=Fn38024(m,1,an)
a=m.M
t= *_i32(a,uint32(l2)+4)
if s!=0{goto Z
}
if t==0{goto i
}
j:Fn38023(m,t)
a=m.M
i: *_i32(a,uint32(l2)+4)=ao
goto F
Z:if t==0{goto i
}
if O==0{goto j
}
base.MemoryCopy(m,ao,t,O)
goto j
O:if l3==0{goto b
}
l= *_i32(a,uint32(l3)+12)
G= *_i32(a,uint32(l))
if uint32(c)<uint32(G){goto k
}
bD=int32(*_u8(a,uint32(l)+8))
if bD==0{goto k
}
Z=c+1
aL=3
aM=7
aN=0
aO=int32(uint32(Z)>>(uint(aL)%32))+base.B2i32(Z&aM!=aN)
aa=int32(uint32(G)>>(uint(aL)%32))+base.B2i32(G&aM!=aN)
if aO!=aa{goto aa
}
ab: *_i32(a,uint32(l))=Z
k:bE= *_i32(a,uint32(l)+4)
aQ=bE+int32(uint32(c)>>3)
bF=int32(*_u8(a,uint32(aQ)))
bG=int32(int64(bF)|int64(int32(1)<<(uint(c&7)%32)))
*_u8(a,uint32(aQ))=uint8(bG)
bH= *_i32(a,uint32(l3)+16)
bI= *_i32(a,uint32(l0)+68)
bJ= *_i32(a,uint32(bI+n+20))
*_i32(a,uint32(bH+P))=bJ
goto b
a:if l3==0{goto l
}
bv= *_i32(a,uint32(l3)+20)
if uint32(d)<=uint32(bv){goto l
}
*_i32(a,uint32(l3)+20)=d
ac:V=b
j=0
ad:D= *_i32(a,uint32(V))
if D==2147483646{goto m
}
if l3!=0{goto ae
}
af:if D==2147483645{goto m
}
Fn10043(m,l0,D,l2,l3)
a=m.M
m:aK=j+1
if d!=aK{V=V+4
j=aK
goto ad
}
goto b
R:T= *_i32(a,uint32(h))
ax= *_i32(a,uint32(T)+20)
if ax==0{goto ag
}
bp= *_i32(a,uint32(T)+8)
bq= *_i32(a,uint32(T)+16)
f=bq
i=0
ay=ax
ah:if bp&4!=0{goto ai
}
az=f+32
br=int32(*_u8(a,uint32(f)+8))
if br!=12{A=f
U=az
goto n
}
bs= *_i32(a,uint32(f))
A=bs
U=az
n:bt=int32(*_u8(a,uint32(A)+8))
if bt==0{B=i
goto o
}
if 61<uint32(i){B=i
goto o
}
bP= *_i64(a,uint32(A))
bQ=base.I64_div_s(bP,int64(28))
*_i32(a,uint32(b+i<<2))=c+base.I32_wrap_i64(bQ)
B=i+1
o:aA=ay-1
if aA!=0{f=U
i=B
ay=aA
goto ah
}
C=B
aj:bu=base.I32_div_u_s(Q,int32(28))
*_i32(a,uint32(b+C<<2))=bu+c
aB=C+1
if aq==195{d=aB
goto a
}
aC=2
*_i32(a,uint32(b+aB<<(uint(aC)%32)))=c+1
d=C+aC
goto a
J:au= *_i32(a,uint32(h))
bn= *_i32(a,uint32(au)+16)
if bn!=4{goto d
}
bo= *_i32(a,uint32(au)+20)
if bo!=1953069157{goto d
}
x=c
o=0
p:S=x
y=e+52+x*28
q:av=y+28
z=S+1
aw=int32(*_u8(a,uint32(y)))
switch aw-59{case 0,2,9,10,53,54,59,69:goto ak
case 1,70,71,72:goto al
case 3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,55,56,57,58,60,61,62,63,64,65,66,67,68:S=z
y=av
goto q
default:}
if aw!=209{S=z
y=av
goto q
}
ak:x=z
o=o+1
goto p
K: *_i32(a,uint32(b))=2147483645
d=1
goto a
S: *_i32(a,uint32(b))=c+1
bm=base.I32_div_u_s(h-e,int32(28))
*_i32(a,uint32(b)+4)=bm
d=2
goto a
Q: *_i32(a,uint32(b))=2147483645
d=1
goto a
P: *_i32(a,uint32(b)+4)=c+1
bl=base.I32_div_u_s(R-e,int32(28))
*_i32(a,uint32(b))=bl
d=2
goto a
T:bk=base.I32_div_u_s(R-e,int32(28))
*_i32(a,uint32(b))=bk
d=1
goto a
N:ar=1
v=c+ar
*_i32(a,uint32(b))=v
if Q&ar==0{goto am
}
*_i32(a,uint32(b)+4)=2147483645
d=2
goto a
L: *_i32(a,uint32(b))=c+1
bi=base.I32_div_u_s(h-e,int32(28))
*_i32(a,uint32(b)+4)=bi
d=2
goto a
M: *_i32(a,uint32(b))=c+1
bh=base.I32_div_u_s(Q,int32(28))
*_i32(a,uint32(b)+4)=bh+c
d=2
goto a
I: *_i32(a,uint32(b))=c+1
bg=base.I32_div_u_s(h-e,int32(28))
*_i32(a,uint32(b)+4)=bg
d=2
goto a
H:bf=base.I32_div_u_s(R-e,int32(28))
*_i32(a,uint32(b))=bf
d=1
goto a
am:w=base.I32_div_u_s(h-e,int32(28))
bj=base.B2i32(v==w)
if v==w{goto an
}
as=w
ao: *_i32(a,uint32(b)+4)=as
if v==w{goto ap
}
at=2
aq:d=at
goto a
an:as=2147483646
goto ao
ap:at=1
goto aq
ar: *_i32(a,uint32(b))=2147483645
d=1
goto a
al:if o==0{goto ar
}
x=z
o=o-1
goto p
ag:C=0
goto aj
ai:A=f
U=f+16
goto n
l:if d==0{goto b
}
goto ac
ae:bw= *_i32(a,uint32(l0)+68)
bx= *_i32(a,uint32(bw+n+20))
k= *_i32(a,uint32(l3)+12)
E= *_i32(a,uint32(k))
if uint32(c)<uint32(E){goto r
}
by=int32(*_u8(a,uint32(k)+8))
if by==0{goto r
}
W=c+1
aD=3
aE=7
aF=0
aG=int32(uint32(W)>>(uint(aD)%32))+base.B2i32(W&aE!=aF)
X=int32(uint32(E)>>(uint(aD)%32))+base.B2i32(E&aE!=aF)
if aG!=X{goto as
}
at: *_i32(a,uint32(k))=W
r:bz= *_i32(a,uint32(k)+4)
aI=bz+int32(uint32(c)>>3)
bA=int32(*_u8(a,uint32(aI)))
bB=int32(int64(bA)|int64(int32(1)<<(uint(c&7)%32)))
*_u8(a,uint32(aI))=uint8(bB)
aJ= *_i32(a,uint32(l3)+16)
if 63<uint32(j){goto s
}
Y=aJ+c*272
*_i32(a,uint32(Y+j<<2)+16)=D
bC= *_i32(a,uint32(Y)+12)
if uint32(j)<uint32(bC){goto s
}
*_i32(a,uint32(Y)+12)=j+1
s: *_i32(a,uint32(aJ+c*272))=bx
goto af
as:aH=Fn38024(m,1,aG)
a=m.M
F= *_i32(a,uint32(k)+4)
if E!=0{goto au
}
if F==0{goto t
}
u:Fn38023(m,F)
a=m.M
t: *_i32(a,uint32(k)+4)=aH
goto at
au:if F==0{goto t
}
if X==0{goto u
}
base.MemoryCopy(m,aH,F,X)
goto u
aa:aP=Fn38024(m,1,aO)
a=m.M
H= *_i32(a,uint32(l)+4)
if G!=0{goto av
}
if H==0{goto v
}
w:Fn38023(m,H)
a=m.M
v: *_i32(a,uint32(l)+4)=aP
goto ab
av:if H==0{goto v
}
if aa==0{goto w
}
base.MemoryCopy(m,aP,H,aa)
goto w
U:aV=Fn38024(m,1,aU)
a=m.M
J= *_i32(a,uint32(l2)+4)
if I!=0{goto aw
}
if J==0{goto x
}
y:Fn38023(m,J)
a=m.M
x: *_i32(a,uint32(l2)+4)=aV
goto V
aw:if J==0{goto x
}
if ac==0{goto y
}
base.MemoryCopy(m,aV,J,ac)
goto y
}
func Fn11131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aG,aH,aI,d,r,b,H,I,aJ,J,j,K,s,aK,t,aL int32
var L,aM,h,N,k,O,aN,P,l,aO,aP,aQ,aR,Q,R,e int32
var u,S,v,T,n,U,V,aS,W,aT,X,aU,aV,aW,aX,Y int32
var Z,f,w,aa,x,ab,o,ac,ad,aY,ae,aZ,af,a0,a1,a2 int32
var a3,ag,ah,c,y,ai,a4,z,aj,a5,a6,a7,a8,a9,A,ba int32
var B,ak,bb,C,al,D,am,p,an,ao,bc,ap,bd,aq,be,bf int32
var bg,bh,ar,as,g,E,at,F,au,q,av,aw,bi,ax,bj,ay int32
var bk,bl,bm,bn,az,aA,bo,i int32
var bp,aB,G,bq,br,bs,aC,aD,aE,bt,aF,bu,bv int64
aG=m.G0
aH=m.G4
if aG-aH<65536{goto q
}
aI=m.G0
d=aI-32
m.G0=d
*_i32(a,uint32(l1)+24)=0
r= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+28)=r
b= *_i32(a,uint32(l0)+16)
if r!=0{goto r
}
*_i32(a,uint32(l0))=l1
s: *_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l1)+44)=l0
bp= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=bp+1
H=0
if b+8!=l0{i=H
goto b
}
aB= *_i64(a,uint32(b)+144)
G= *_i64(a,uint32(b)+136)
if aB<=G{i=H
goto b
}
*_i64(a,uint32(d)+16)=0
I=0
*_i32(a,uint32(d)+12)=I
aJ= *_i32(a,uint32(b)+128)
J=aJ+base.I32_wrap_i64(G)
j=base.I32_wrap_i64(aB-G)
K=int32(*_u16(a,uint32(b)+80))
if K&1==I{goto t
}
t=Fn11413(m,28)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i64(a,uint32(t))=0
L=Fn11413(m,j)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(t)+12)=L
if j!=0{goto u
}
v:h=t
N=1
w:k=b+136
O=1
*_i32(a,uint32(h)+24)=O
*_u8(a,uint32(h)+20)=uint8(N)
*_i32(a,uint32(h)+16)=j
*_i64(a,uint32(h))=0
aN=K&O
*_u8(a,uint32(h)+21)=uint8(aN)
*_i32(a,uint32(d)+28)=h
*_i32(a,uint32(d)+24)=h
P=d+24
*_i32(a,uint32(h)+8)=P
l=0
aO= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(aO))
aQ=m.T0[aP].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,l1,P,d+16,d+12,l)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
bq=int64(*_u32(a,uint32(b)+144))
br= *_i64(a,uint32(b)+136)
bs=int64(*_u32(a,uint32(d)+12))
if br+bs<=bq{goto x
}
Q=0
y:switch Q{case 0:goto z
case 1:goto A
case 2:goto B
default:i=l
}
b:m.G0=d+32
return i
q:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(r)+24)=l1
goto s
t:s=Fn11437(m)
a=m.M
aK=m.ExcPending
if aK==0{*_i32(a,uint32(s)+12)=J
*_i64(a,uint32(s))=0
h=s
N=0
goto w
}
a:return 0
u:base.MemoryCopy(m,L,J,j)
goto v
c:as= *_i32(a,uint32(d)+16)
if as!=0{goto C
}
D:aA=0
Fn11193(m,b,aA,2,1,49,9147139,aA)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
i= -1
goto b
d:i=0
goto b
B:aD=0
*_i64(a,uint32(k)+8)=aD
*_i64(a,uint32(k))=aD
ah= *_i32(a,uint32(d)+16)
if ah==0{i=l
goto b
}
c=ah
E:y= *_i32(a,uint32(c)+16)
ai= *_i32(a,uint32(b)+132)
aE= *_i64(a,uint32(b)+144)
if base.I64_extend_i32_u(y)<=base.I64_extend_i32_u(ai)-aE{goto F
}
z=y+ai
*_i32(a,uint32(b)+132)=z
aj= *_i32(a,uint32(b)+128)
a5=int32(*_u8(a,uint32(b)+80))
if a5&1!=0{goto G
}
a8=Fn11463(m,aj,z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
A=a8
H: *_i32(a,uint32(b)+128)=A
ba= *_i32(a,uint32(c)+16)
bt= *_i64(a,uint32(b)+144)
B=ba
ak=A
aF=bt
I:if B!=0{goto J
}
K:bu= *_i64(a,uint32(b)+144)
bv=int64(*_u32(a,uint32(c)+16))
*_i64(a,uint32(b)+144)=bu+bv
C= *_i32(a,uint32(c)+4)
if C!=0{goto L
}
D= *_i32(a,uint32(c))
am= *_i32(a,uint32(c)+8)
if am==0{p=D
goto e
}
*_i32(a,uint32(am))=D
p=D
e:if p==0{goto M
}
ao=p
N: *_i32(a,uint32(ao)+4)=C
O: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
bc= *_i32(a,uint32(c)+24)
ap=bc-1
*_i32(a,uint32(c)+24)=ap
if ap!=0{goto f
}
bd=int32(*_u8(a,uint32(c)+20))
if bd!=1{goto g
}
aq= *_i32(a,uint32(c)+12)
be=int32(*_u8(a,uint32(c)+21))
if be==1{goto P
}
Fn11415(m,aq)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
g:bg=int32(*_u8(a,uint32(c)+21))
if bg==1{goto Q
}
Fn11415(m,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
f:ar= *_i32(a,uint32(d)+16)
if ar!=0{c=ar
goto E
}
goto d
A:aC=0
*_i64(a,uint32(k)+8)=aC
*_i64(a,uint32(k))=aC
Z= *_i32(a,uint32(d)+16)
if Z==0{i=l
goto b
}
f=Z
R:w= *_i32(a,uint32(f)+4)
if w!=0{goto S
}
x= *_i32(a,uint32(f))
ab= *_i32(a,uint32(f)+8)
if ab==0{o=x
goto h
}
*_i32(a,uint32(ab))=x
o=x
h:if o==0{goto T
}
ad=o
U: *_i32(a,uint32(ad)+4)=w
V: *_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
aY= *_i32(a,uint32(f)+24)
ae=aY-1
*_i32(a,uint32(f)+24)=ae
if ae!=0{goto i
}
aZ=int32(*_u8(a,uint32(f)+20))
if aZ!=1{goto j
}
af= *_i32(a,uint32(f)+12)
a0=int32(*_u8(a,uint32(f)+21))
if a0==1{goto W
}
Fn11415(m,af)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j:a2=int32(*_u8(a,uint32(f)+21))
if a2==1{goto X
}
Fn11415(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
i:ag= *_i32(a,uint32(d)+16)
if ag!=0{f=ag
goto R
}
goto d
z:R= *_i32(a,uint32(d)+24)
if R==0{goto c
}
e=R
Y:u= *_i32(a,uint32(e)+4)
if u!=0{goto Z
}
v= *_i32(a,uint32(e))
T= *_i32(a,uint32(e)+8)
if T==0{n=v
goto k
}
*_i32(a,uint32(T))=v
n=v
k:if n==0{goto aa
}
V=n
ab: *_i32(a,uint32(V)+4)=u
ac: *_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
aS= *_i32(a,uint32(e)+24)
W=aS-1
*_i32(a,uint32(e)+24)=W
if W!=0{goto l
}
aT=int32(*_u8(a,uint32(e)+20))
if aT!=1{goto m
}
X= *_i32(a,uint32(e)+12)
aU=int32(*_u8(a,uint32(e)+21))
if aU==1{goto ad
}
Fn11415(m,X)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
m:aW=int32(*_u8(a,uint32(e)+21))
if aW==1{goto ae
}
Fn11415(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
l:Y= *_i32(a,uint32(d)+24)
if Y!=0{e=Y
goto Y
}
goto c
x:Q=aQ
goto y
Z:S= *_i32(a,uint32(e))
*_i32(a,uint32(u))=S
n=S
goto k
aa:U= *_i32(a,uint32(e)+8)
if U==0{goto ac
}
V=U
goto ab
ad:Fn38023(m,X)
a=m.M
goto m
ae:Fn38023(m,e)
a=m.M
goto l
S:aa= *_i32(a,uint32(f))
*_i32(a,uint32(w))=aa
o=aa
goto h
T:ac= *_i32(a,uint32(f)+8)
if ac==0{goto V
}
ad=ac
goto U
W:Fn38023(m,af)
a=m.M
goto j
X:Fn38023(m,f)
a=m.M
goto i
F:a4= *_i32(a,uint32(b)+128)
B=y
ak=a4
aF=aE
goto I
G:a6=Fn11469(m,aj,z)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
A=a6
goto H
J:bb= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,ak+base.I32_wrap_i64(aF),bb,B)
goto K
L:al= *_i32(a,uint32(c))
*_i32(a,uint32(C))=al
p=al
goto e
M:an= *_i32(a,uint32(c)+8)
if an==0{goto O
}
ao=an
goto N
P:Fn38023(m,aq)
a=m.M
goto g
Q:Fn38023(m,c)
a=m.M
goto f
C:g=as
af:E= *_i32(a,uint32(g)+4)
if E!=0{goto ag
}
F= *_i32(a,uint32(g))
au= *_i32(a,uint32(g)+8)
if au==0{q=F
goto n
}
*_i32(a,uint32(au))=F
q=F
n:if q==0{goto ah
}
aw=q
ai: *_i32(a,uint32(aw)+4)=E
aj: *_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
bi= *_i32(a,uint32(g)+24)
ax=bi-1
*_i32(a,uint32(g)+24)=ax
if ax!=0{goto o
}
bj=int32(*_u8(a,uint32(g)+20))
if bj!=1{goto p
}
ay= *_i32(a,uint32(g)+12)
bk=int32(*_u8(a,uint32(g)+21))
if bk==1{goto ak
}
Fn11415(m,ay)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
p:bm=int32(*_u8(a,uint32(g)+21))
if bm==1{goto al
}
Fn11415(m,g)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o:az= *_i32(a,uint32(d)+16)
if az!=0{g=az
goto af
}
goto D
ag:at= *_i32(a,uint32(g))
*_i32(a,uint32(E))=at
q=at
goto n
ah:av= *_i32(a,uint32(g)+8)
if av==0{goto aj
}
aw=av
goto ai
ak:Fn38023(m,ay)
a=m.M
goto p
al:Fn38023(m,g)
a=m.M
goto o
}
func Fn11546(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,aE,b,U,aF,V,t,W,c,aG,aH,e,X,Y,aI,aJ int32
var aK,aL,aM,p,f,aN,Z,aa,aO,u,aP,q,h,aQ,ab,aR int32
var aS,aT,aU,aV,ac,aW,v,aX,ad,aY,ae,af,aZ,a0,r,w int32
var ag,a1,x,a2,ah,a3,a4,a5,a6,i,a7,a8,ai,a9,y,ba int32
var aj,bb,ak,al,bc,bd,s,z,am,be,A,bf,an,bg,bh,bi int32
var bj,j,d,E,bk,bl,bm,bn,bo,bp,bq,br,g,bs,ao,bt int32
var bu,bv,bw,B,bx,ap,by,bz,aq,bA,bB,bC,bD,F,bE,ar int32
var bF,bG,bH,bI,G,bJ,as,bK,H,at,bL,bM,bN,bO,au,bP int32
var bQ,bR,bS,bT,av,bU,bV,bW,bX,aw,bY,bZ,I,k,b0,b1 int32
var l,J,b2,K,b3,ax,b4,L,N,O,ay,b5,b6,b7,b8,b9 int32
var ca,cb,az,cc,cd,P,n,ce,cf,o,Q,cg,R,ch,aA,ci int32
var S,T,cj,aB,ck,cl,cm,cn,co,aC,cp,cq,aD int32
var cr,C,cs int64
_,_,_,_=bn,bM,bR,cp
D=0
aE=m.G0
b=aE-128
m.G0=b
U= *_i32(a,uint32(l1)+20)
if U==D{goto b
}
aF= *_i32(a,uint32(l1)+16)
V=D
t=D
W=U
c=aF
v:aG=int32(*_u8(a,uint32(l1)+8))
if aG&4!=0{goto w
}
aH= *_i32(a,uint32(c)+24)
cr= *_i64(a,uint32(c)+16)
e=aH
C=cr
X=t
Y=c+32
x:aI=int32(*_u8(a,uint32(c)+8))
if aI==0{goto c
}
if e!=0{goto y
}
O= *_i32(a,uint32(l0)+16)
ay= *_i32(a,uint32(O)+16)
if ay&8192!=0{goto z
}
if ay&32768==0{goto A
}
B:b9= *_i32(a,uint32(l0)+12)
if 1073741824<=uint32(b9){goto C
}
az= *_i32(a,uint32(l0)+24)
if az!=0{P=az
goto k
}
cc=Fn13538(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
P=cc
k:n=Fn13303(m,P,C,c)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=int32(*_u8(a,uint32(n)+9))
if cf==0{goto c
}
o= *_i32(a,uint32(n))
Q= *_i32(a,uint32(o))
cg=int32(*_u8(a,uint32(n)+8))
if cg!=10{goto D
}
if Q!=1{goto E
}
R= *_i32(a,uint32(o)+8)
ch= *_i32(a,uint32(o)+12)
aA= *_i32(a,uint32(o)+16)
*_i32(a,uint32(n)+8)=aA
*_i32(a,uint32(n)+4)=ch
*_i32(a,uint32(n))=R
if aA&65280==0{goto c
}
ci= *_i32(a,uint32(R))
S=ci
T=R
l: *_i32(a,uint32(T))=S+1
c:aD=W-1
if aD!=0{V=e
t=X
W=aD
c=Y
goto v
}
b:m.G0=b+128
return
w:e=V
C=base.I64_extend_i32_u(t)
X=t+1
Y=c+16
goto x
f:cm= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=cm& -3
Fn13803(m,g)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b)+88)
*_i32(a,uint32(g)+8)=co
cs= *_i64(a,uint32(b)+80)
*_i64(a,uint32(g))=cs
aC= *_i32(a,uint32(l0)+24)
if aC==0{goto c
}
*_i32(a,uint32(b)+112)=12
*_i32(a,uint32(b)+104)=g
cp=Fn13286(m,aC,e,b+104)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto c
m:cj=int32(*_u8(a,uint32(g)+8))
if cj!=10{goto f
}
aB= *_i32(a,uint32(g))
ck= *_i32(a,uint32(aB)+24)
if ck==0{goto f
}
Fn12097(m,aB+24,d)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto f
y:aJ=int32(*_u8(a,uint32(e)+20))
if aJ==0{goto F
}
y= *_i32(a,uint32(l0)+16)
ba=m.G0
aj=ba-16
m.G0=aj
bb= *_i32(a,uint32(y)+128)
if bb!=0{goto G
}
H:al=0
bc=int32(*_u8(a,uint32(e)+20))
if bc!=0{j=al
goto d
}
bd= *_i32(a,uint32(e)+16)
if bd==0{j=al
goto d
}
j= -1
d:m.G0=aj+16
d=j
n:if 4294967293<uint32(d-1){goto o
}
E= *_i32(a,uint32(d)+4)
if E&16!=0{goto o
}
if E&512!=0{goto I
}
br= *_i32(a,uint32(d))
g=l0+br
bs= *_i32(a,uint32(d)+28)
if bs&33554431!=0{goto J
}
G= *_i32(a,uint32(c))
bJ= *_i32(a,uint32(c)+4)
as= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+88)=as
*_i32(a,uint32(b)+84)=bJ
*_i32(a,uint32(b)+80)=G
if as&65280==0{goto f
}
bK= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bK+1
goto f
F:aK=Fn11837(m,e,b+80,b+124,b+100)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{d= -1
goto n
}
aM= *_i32(a,uint32(b)+124)
p= *_i32(a,uint32(b)+100)
f=Fn11462(m,(p+28)&-8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(f)+16)=p
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
Z=f+20
if p!=0{goto K
}
L:aa=0
*_u8(a,uint32(p+Z))=uint8(aa)
aO= *(*int32)(unsafe.Add(a,_consts[65]))
u= *_i32(a,uint32(b)+80)
if u==aa{goto g
}
aP=int32(*_u8(a,uint32(u)))
if aP==42{goto g
}
q=Fn37997(m,u)
a=m.M
h=Fn11462(m,(q+28)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(h)+16)=q
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
ab=h+20
if q!=0{goto M
}
N:aR=0
*_u8(a,uint32(q+ab))=uint8(aR)
aS=Fn12028(m,h)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=aS
aU=int32(*_u8(a,uint32(h)+4))
if aU&64!=0{goto g
}
aV= *_i32(a,uint32(h))
ac=aV-1
*_i32(a,uint32(h))=ac
if ac!=0{goto g
}
Fn11415(m,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
g:v= *_i32(a,uint32(l0)+16)
aX=m.G0
ad=aX-16
m.G0=ad
aY= *_i32(a,uint32(v)+128)
if aY!=0{goto O
}
P:af=0
aZ=int32(*_u8(a,uint32(f)+20))
if aZ!=0{i=af
goto e
}
a0= *_i32(a,uint32(f)+16)
if a0==0{i=af
goto e
}
i= -1
e:m.G0=ad+16
a7=int32(*_u8(a,uint32(f)+4))
if a7&64!=0{goto p
}
a8= *_i32(a,uint32(f))
ai=a8-1
*_i32(a,uint32(f))=ai
if ai!=0{goto p
}
Fn11415(m,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
p: *(*int32)(unsafe.Add(a,_consts[65]))=aO
d=i
goto n
a:return
K:base.MemoryCopy(m,Z,aM,p)
goto L
M:base.MemoryCopy(m,ab,u,q)
goto N
Q:r= *_i32(a,uint32(ae))
w= *_i32(a,uint32(r)+4)
if w&14==0{goto h
}
ag= *(*int32)(unsafe.Add(a,_consts[65]))
if ag==0{goto R
}
x=ag
S:a2= *_i32(a,uint32(r)+20)
if a2==x{goto h
}
if w&8!=0{goto T
}
U:if w&4!=0{goto V
}
a4= *_i32(a,uint32(r)+32)
a5= *_i32(a,uint32(a4)+20)
a6=Fn13547(m,a5,x)
a=m.M
if a6==0{goto q
}
h:i=r
goto e
O:ae=Fn13325(m,v+104,f)
a=m.M
if ae!=0{goto Q
}
goto P
q:i= -1
goto e
R:a1=Fn12017(m)
a=m.M
x=a1
goto S
T:ah=Fn13546(m,x,v,f)
a=m.M
if ah!=0{goto W
}
if w&1!=0{goto h
}
goto U
W:i=ah
goto e
V:a3= *_i32(a,uint32(r)+20)
if a3!=v{i=0
goto e
}
goto q
X:s= *_i32(a,uint32(ak))
z= *_i32(a,uint32(s)+4)
if z&14==0{goto i
}
am= *(*int32)(unsafe.Add(a,_consts[65]))
if am==0{goto Y
}
A=am
Z:bf= *_i32(a,uint32(s)+20)
if bf==A{goto i
}
if z&8!=0{goto aa
}
ab:if z&4!=0{goto ac
}
bh= *_i32(a,uint32(s)+32)
bi= *_i32(a,uint32(bh)+20)
bj=Fn13547(m,bi,A)
a=m.M
if bj==0{goto r
}
i:j=s
goto d
G:ak=Fn13325(m,y+104,e)
a=m.M
if ak!=0{goto X
}
goto H
r:j= -1
goto d
Y:be=Fn12017(m)
a=m.M
A=be
goto Z
aa:an=Fn13546(m,A,y,e)
a=m.M
if an!=0{goto ad
}
if z&1!=0{goto i
}
goto ab
ad:j=an
goto d
ac:bg= *_i32(a,uint32(s)+20)
if bg!=y{j=0
goto d
}
goto r
o:H= *_i32(a,uint32(l0)+16)
at= *_i32(a,uint32(H)+16)
if at&8192!=0{goto ae
}
if at&32768==0{goto af
}
ag:bV= *_i32(a,uint32(l0)+12)
if 1073741824<=uint32(bV){goto ah
}
aw= *_i32(a,uint32(l0)+24)
if aw!=0{I=aw
goto s
}
bY=Fn13538(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
I=bY
s:k=Fn13286(m,I,e,c)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=int32(*_u8(a,uint32(k)+9))
if b1==0{goto t
}
l= *_i32(a,uint32(k))
J= *_i32(a,uint32(l))
b2=int32(*_u8(a,uint32(k)+8))
if b2!=10{goto ai
}
if J!=1{goto aj
}
K= *_i32(a,uint32(l)+8)
b3= *_i32(a,uint32(l)+12)
ax= *_i32(a,uint32(l)+16)
*_i32(a,uint32(k)+8)=ax
*_i32(a,uint32(k)+4)=b3
*_i32(a,uint32(k))=K
if ax&65280==0{goto t
}
b4= *_i32(a,uint32(K))
L=b4
N=K
u: *_i32(a,uint32(N))=L+1
t:goto c
I:bk= *_i32(a,uint32(l0)+16)
bl= *_i32(a,uint32(bk)+4)
bm= *_i32(a,uint32(d)+8)
bn=Fn11837(m,bm,b+80,b+124,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+32)=bl+20
bp= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+36)=bp
Fn13876(m,0,8610644,b+32)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
J:ao=E&128
bt=int32(*_u8(a,uint32(c)+8))
if bt==10{goto ak
}
if ao==0{goto j
}
bB=int32(*_u8(a,uint32(g)+8))
if bB==0{goto j
}
bC=int32(*_u8(a,uint32(g)+12))
if bC&2!=0{goto j
}
Fn12052(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
ak:if ao!=0{goto al
}
bv=Fn12095(m,d,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{goto b
}
B= *_i32(a,uint32(c))
bx= *_i32(a,uint32(c)+4)
ap= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+88)=ap
*_i32(a,uint32(b)+84)=bx
*_i32(a,uint32(b)+80)=B
if ap&65280!=0{goto am
}
aq=B
an:Fn12096(m,aq+24,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto m
al:Fn12054(m,d)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
am:by= *_i32(a,uint32(B))
*_i32(a,uint32(B))=by+1
bz= *_i32(a,uint32(b)+80)
aq=bz
goto an
j:F= *_i32(a,uint32(c))
bE= *_i32(a,uint32(c)+4)
ar= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+88)=ar
*_i32(a,uint32(b)+84)=bE
*_i32(a,uint32(b)+80)=F
if ar&65280!=0{goto ao
}
ap:bG=Fn12057(m,d,b+80,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto m
}
Fn13803(m,b+80)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
ao:bF= *_i32(a,uint32(F))
*_i32(a,uint32(F))=bF+1
goto ap
ae:bL= *_i32(a,uint32(H)+4)
if d!= -1{goto aq
}
au=9844351
ar: *_i32(a,uint32(b)+68)=au
*_i32(a,uint32(b)+64)=bL
Fn13876(m,0,8610928,b- -64)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
aq:bM=Fn11837(m,e,b+80,b+124,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(b)+124)
au=bO
goto ar
af:bQ= *_i32(a,uint32(H)+4)
if d!= -1{goto as
}
av=9844351
at: *_i32(a,uint32(b)+52)=av
*_i32(a,uint32(b)+48)=bQ
Fn13870(m,8192,9042289,b+48)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto ag
as:bR=Fn11837(m,e,b+80,b+124,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(b)+124)
av=bT
goto at
ah:bW=Fn13497(m,l0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
I=bW
goto s
ai:L=J
N=l
goto u
aj:L=J
N=l
goto u
z:b5= *_i32(a,uint32(O)+4)
*_i64(a,uint32(b)+24)=C
*_i32(a,uint32(b)+16)=b5
Fn13876(m,0,9010886,b+16)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
A:b7= *_i32(a,uint32(O)+4)
*_i64(a,uint32(b)+8)=C
*_i32(a,uint32(b))=b7
Fn13870(m,8192,9044703,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto B
C:ca=Fn13497(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
P=ca
goto k
D:S=Q
T=o
goto l
E:S=Q
T=o
goto l
}
func Fn13378(m*base.Module,l0 int32){a:=m.M
var w,aU,b,x,J,K,aV,r,L,f,aW,N,O,P,n,Q int32
var R,s,S,aX,aY,t,e,T,aZ,a0,y,z,a1,g,A,a2 int32
var j,U,c,B,o,V,d,p,a3,W,a4,X,Y,Z,h,a5 int32
var aa,a6,ab,ac,ad,u,k,ae,a7,af,a8,ag,ah,ai,aj,ak int32
var C,al,a9,D,am,an,ao,E,ap,aq,ar,F,ba,as,at,bb int32
var q,bc,au,bd,av,aw,ax,i,be,ay,bf,az,aA,aB,v,l int32
var aC,bg,aD,bh,aE,aF,aG,aH,aI,aJ,bi,G,aK,aL,aM,H int32
var aN,aO,aP,I,bj,aQ,aR,aS,bk int32
var aT int64
_,_=a9,bi
w=0
aU=m.G0
b=aU-176
m.G0=b
aT=0
*_i64(a,uint32(b)+152)=aT
*_i64(a,uint32(b)+160)=aT
*_i32(a,uint32(b)+168)=w
x= *_i32(a,uint32(l0)+16)
J=x&64
K= *_i32(a,uint32(l0)+68)
if K!=0{goto g
}
s=w
h:if J!=0{c=s
goto d
}
S= *_i32(a,uint32(l0)+124)
if S==0{c=s
goto d
}
aX= *_i32(a,uint32(l0)+112)
aY= *_i32(a,uint32(l0)+120)
t=aY
e=s
T=S
i:aZ=int32(*_u8(a,uint32(t+8)))
if aZ==0{j=e
goto a
}
a0= *_i32(a,uint32(t))
y= *_i32(a,uint32(a0)+36)
if y==0{j=e
goto a
}
z= *_i32(a,uint32(y))
if z==0{g=e
goto e
}
a1=int32(*_u8(a,uint32(z)+4))
if a1&64==0{g=e
goto e
}
if e<=2{goto j
}
k:g=e+1
e:A= *_i32(a,uint32(y)+4)
if A==0{j=g
goto a
}
a2=int32(*_u8(a,uint32(A)+4))
if a2&64==0{j=g
goto a
}
if g<=2{goto l
}
m:j=g+1
a:U=T-1
if U!=0{t=t+(32-aX<<2&16)
e=j
T=U
goto i
}
c=j
d:if c!=0{goto n
}
*_i32(a,uint32(l0)+16)=x& -17
m.G0=b+176
return
g:aV= *_i32(a,uint32(l0)+64)
r=aV
L=K<<5
f=w
o:aW=int32(*_u8(a,uint32(r+8)))
if aW==0{n=f
goto b
}
N= *_i32(a,uint32(r))
O= *_i32(a,uint32(N)+4)
if O&64==0{n=f
goto b
}
if O&4!=0{goto p
}
P=J
q:if P!=0{n=f
goto b
}
if f<=2{goto r
}
s:n=f+1
b:Q=32
R=L-Q
if R!=0{r=r+Q
L=R
f=n
goto o
}
s=n
goto h
p:P=0
goto q
r: *_i32(a,uint32(b+152+f<<2))=N
goto s
j: *_i32(a,uint32(b+152+e<<2))=z
goto k
l: *_i32(a,uint32(b+152+g<<2))=A
goto m
n:B= *_i32(a,uint32(l0)+16)
if B&2!=0{goto t
}
if B&1!=0{goto u
}
if B&268435456!=0{goto v
}
o=8549520
c:V= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+152)
if x&268435524==0{goto w
}
q=9844351
if d!=0{goto x
}
aw=q
ax=q
y:i= *_i32(a,uint32(b)+156)
if i!=0{goto z
}
aA=q
aB=9844351
A:v=9844351
l= *_i32(a,uint32(b)+160)
if l!=0{goto B
}
aE=v
aF=v
aG=v
C: *_i32(a,uint32(b+96))=aw
if d!=0{goto D
}
aH=9844351
E: *_i32(a,uint32(b+100))=aH
*_i32(a,uint32(b+104))=ax
*_i32(a,uint32(b+112))=aA
if i!=0{goto F
}
aI=9844351
G: *_i32(a,uint32(b+116))=aI
*_i32(a,uint32(b+120))=aB
*_i32(a,uint32(b+128))=aF
*_i32(a,uint32(b+132))=aE
*_i32(a,uint32(b+136))=aG
*_i32(a,uint32(b)+88)=c
if d!=0{goto H
}
aJ=9844351
I:bi=base.B2i32(3<c)
if 3<c{goto J
}
G=9844351
K:if i!=0{goto L
}
aK=G
M:if d!=0{goto N
}
aL=G
O: *_i32(a,uint32(b+108))=aL
if i!=0{goto P
}
aM=9844351
Q:if 3<c{goto R
}
H=9844351
S:if l!=0{goto T
}
aN=H
U:if i!=0{goto V
}
aO=H
W: *_i32(a,uint32(b+124))=aO
if l!=0{goto X
}
aP=9844351
Y:if 3<c{goto Z
}
I=9844351
aa:bj= *_i32(a,uint32(b)+164)
if bj!=0{goto ab
}
aQ=I
ac:if l!=0{goto ad
}
aR=I
ae: *_i32(a,uint32(b+140))=aR
*_i32(a,uint32(b)+80)=o
*_i32(a,uint32(b)+84)=V
if 1<c{goto af
}
aS=9844351
ag: *_i32(a,uint32(b)+92)=aS
Fn13872(m,1,9519339,b+80)
a=m.M
bk=m.ExcPending
if bk!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
t:o=8502995
goto c
u:o=8996001
goto c
v:o=8771524
goto c
w:p=9844351
if d!=0{goto ah
}
Y=p
Z=p
ai:h= *_i32(a,uint32(b)+156)
if h!=0{goto aj
}
ac=p
ad=9844351
ak:u=9844351
k= *_i32(a,uint32(b)+160)
if k!=0{goto al
}
ag=u
ah=u
ai=u
am: *_i32(a,uint32(b+20))=Y
if d!=0{goto an
}
aj=9844351
ao: *_i32(a,uint32(b+24))=aj
*_i32(a,uint32(b+28))=Z
*_i32(a,uint32(b+36))=ac
if h!=0{goto ap
}
ak=9844351
aq: *_i32(a,uint32(b+40))=ak
*_i32(a,uint32(b+44))=ad
*_i32(a,uint32(b+52))=ah
*_i32(a,uint32(b+56))=ag
*_i32(a,uint32(b+60))=ai
*_i32(a,uint32(b)+8)=c
if 1<c{goto ar
}
C=9844351
as: *_i32(a,uint32(b+16))=C
if d!=0{goto at
}
al=9844351
au:a9=base.B2i32(3<c)
if 3<c{goto av
}
D=9844351
aw:if h!=0{goto ax
}
am=D
ay:if d!=0{goto az
}
an=D
aA: *_i32(a,uint32(b+32))=an
if h!=0{goto aB
}
ao=9844351
aC:if 3<c{goto aD
}
E=9844351
aE:if k!=0{goto aF
}
ap=E
aG:if h!=0{goto aH
}
aq=E
aI: *_i32(a,uint32(b+48))=aq
if k!=0{goto aJ
}
ar=9844351
aK:if 3<c{goto aL
}
F=9844351
aM:ba= *_i32(a,uint32(b)+164)
if ba!=0{goto aN
}
as=F
aO:if k!=0{goto aP
}
at=F
aQ: *_i32(a,uint32(b- -64))=at
*_i32(a,uint32(b))=o
*_i32(a,uint32(b)+4)=V
*_i32(a,uint32(b)+12)=C
Fn13872(m,1,9519409,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
ah:a3= *_i32(a,uint32(d)+8)
W= *_i32(a,uint32(d)+12)
if W!=0{goto aR
}
X=p
aS:Y=X
Z=a3+20
goto ai
aR:a4= *_i32(a,uint32(W)+4)
X=a4+20
goto aS
aj:a5= *_i32(a,uint32(h)+8)
aa= *_i32(a,uint32(h)+12)
if aa!=0{goto aT
}
ab=p
aU:ac=ab
ad=a5+20
goto ak
aT:a6= *_i32(a,uint32(aa)+4)
ab=a6+20
goto aU
al:ae= *_i32(a,uint32(k)+12)
if ae!=0{goto aV
}
af=u
aW:a8= *_i32(a,uint32(k)+8)
ag=9362338
ah=af
ai=a8+20
goto am
aV:a7= *_i32(a,uint32(ae)+4)
af=a7+20
goto aW
an:aj=9362338
goto ao
ap:ak=9362338
goto aq
ar:C=8635180
goto as
at:al=9490603
goto au
av:D=al
goto aw
ax:am=9716809
goto ay
az:an=am
goto aA
aB:ao=9490603
goto aC
aD:E=ao
goto aE
aF:ap=9716809
goto aG
aH:aq=ap
goto aI
aJ:ar=9490603
goto aK
aL:F=ar
goto aM
aN:as=9716809
goto aO
aP:at=as
goto aQ
f:return
x:bc= *_i32(a,uint32(d)+8)
au= *_i32(a,uint32(d)+12)
if au!=0{goto aX
}
av=q
aY:aw=av
ax=bc+20
goto y
aX:bd= *_i32(a,uint32(au)+4)
av=bd+20
goto aY
z:be= *_i32(a,uint32(i)+8)
ay= *_i32(a,uint32(i)+12)
if ay!=0{goto aZ
}
az=q
a0:aA=az
aB=be+20
goto A
aZ:bf= *_i32(a,uint32(ay)+4)
az=bf+20
goto a0
B:aC= *_i32(a,uint32(l)+12)
if aC!=0{goto a1
}
aD=v
a2:bh= *_i32(a,uint32(l)+8)
aE=9362338
aF=aD
aG=bh+20
goto C
a1:bg= *_i32(a,uint32(aC)+4)
aD=bg+20
goto a2
D:aH=9362338
goto E
F:aI=9362338
goto G
H:aJ=9490603
goto I
J:G=aJ
goto K
L:aK=9716809
goto M
N:aL=aK
goto O
P:aM=9490603
goto Q
R:H=aM
goto S
T:aN=9716809
goto U
V:aO=aN
goto W
X:aP=9490603
goto Y
Z:I=aP
goto aa
ab:aQ=9716809
goto ac
ad:aR=aQ
goto ae
af:aS=8635180
goto ag
}
func Fn13751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var ao,ap,aq,i,b,p,v,c,P,q,r,ar,Q,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,j,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,s,aT,B,R,d,aU,aV int32
var C,S,k,aW,aX,T,aY,U,g,V,aZ,D,a0,a1,a2,a3 int32
var a4,a5,E,w,a,F,W,a6,a7,a8,e,l,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,X,Y,bo,n,G int32
var o,t,bp,Z,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB int32
var aa,H,ab,ac,ad,I,h,J,K,bC,bD,x,ae,bE,bF,L int32
var y,bG,af,ag,M,ah,N,f,O,bH,bI,u,bJ,bK,ai,bL int32
var bM,aj,ak,bN,bO,al,z,A,bP,am,an,bQ int32
ao=m.G0
ap=m.G4
if ao-ap<65536{goto h
}
aq=m.G0
m.G0=aq-32
if 17<=uint32(l1){goto i
}
a=l0
F=l1
j:switch F{case 0,1:goto b
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
default:}
aa=l2+a
H=l2*6
ab=a+H
ac=F*l2
if uint32(l2)<uint32(H){goto o
}
p:if uint32(ac)<=uint32(H){goto b
}
M=0
ah=l2<<2
N=M
f=ab
O=a+l2*5
q:bH=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,f+(M-l2),f)
bI=m.ExcPending
if bI!=0{goto a
}
if bH<=0{goto e
}
u=N
r:bJ=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,u+(a+l2*3),f)
bK=m.ExcPending
if bK!=0{goto a
}
if bJ<=0{goto s
}
if u==l2*-3{z=a
goto f
}
ak=u-l2<<1
if M-ah!=ak{u=ak
goto r
}
bN=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,f,a)
bO=m.ExcPending
if bO!=0{goto a
}
if 0<bN{goto t
}
al=a
u:z=al
f:if uint32(f)<=uint32(z){goto e
}
A=0
v:m.T0[l4].(func(*base.Module,int32,int32))(m,A+f,A+O)
bP=m.ExcPending
if bP!=0{goto a
}
am=A-l2
if uint32(z)<uint32(f+am){A=am
goto v
}
e:an=l2+f
if uint32(an)<uint32(a+ac){N=N+l2
f=an
O=l2+O
goto q
}
b:bQ=m.G0
m.G0=bQ+32
return
h:base.Wasm_trap_unreachable()
for{}
i:i=0-l2
b=l0
p=l1
w:v=b+p*l2
c=b+int32(uint32(p)>>1)*l2
if 1024<=uint32(p){goto x
}
j=i+v
aE=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b,c)
aF=m.ExcPending
if aF!=0{goto a
}
if aE<=0{goto y
}
aM=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,j,c)
aN=m.ExcPending
if aN!=0{goto a
}
if aM<=0{goto z
}
m.T0[l4].(func(*base.Module,int32,int32))(m,b,c)
aP=m.ExcPending
if aP!=0{goto a
}
aQ=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,c,j)
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,c,j)
aS=m.ExcPending
if aS!=0{goto a
}
c:s=b+l2
m.T0[l4].(func(*base.Module,int32,int32))(m,s,c)
aT=m.ExcPending
if aT!=0{goto a
}
B=i+v
R=l2+s
A:d=R
B:aU=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,s,d)
aV=m.ExcPending
if aV!=0{goto a
}
if 0<aU{goto C
}
S=B+i
if d==S{g=d
goto d
}
k=S
D:aW=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,k,s)
aX=m.ExcPending
if aX!=0{goto a
}
if 0<aW{goto E
}
m.T0[l4].(func(*base.Module,int32,int32))(m,d,k)
aY=m.ExcPending
if aY!=0{goto a
}
U=l2+d
if k!=U{B=k
R=U
goto A
}
g=l2+d
d:V=g+i
m.T0[l4].(func(*base.Module,int32,int32))(m,s,V)
aZ=m.ExcPending
if aZ!=0{goto a
}
D=v-g
if V-b<D{goto F
}
a3=base.I32_div_u_s(D,l2)
Fn13751(m,g,a3,l2,l3,l4)
a4=m.ExcPending
if a4!=0{goto a
}
a5=base.I32_div_u_s(g-b,l2)
E=b
w=a5-1
G:if 17<=uint32(w){b=E
p=w
goto w
}
a=E
F=w
goto j
x:P=int32(uint32(p)>>2)*l2
q=b+P
r=P+c
Fn13750(m,b,q,c,r,l3,l4)
ar=m.ExcPending
if ar!=0{goto a
}
Q=i+v
as=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,r,Q)
at=m.ExcPending
if at!=0{goto a
}
if as<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,r,Q)
au=m.ExcPending
if au!=0{goto a
}
av=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,c,r)
aw=m.ExcPending
if aw!=0{goto a
}
if av<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,c,r)
ax=m.ExcPending
if ax!=0{goto a
}
ay=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,q,c)
az=m.ExcPending
if az!=0{goto a
}
if ay<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,q,c)
aA=m.ExcPending
if aA!=0{goto a
}
aB=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b,q)
aC=m.ExcPending
if aC!=0{goto a
}
if aB<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,b,q)
aD=m.ExcPending
if aD==0{goto c
}
a:return
y:aG=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,c,j)
aH=m.ExcPending
if aH!=0{goto a
}
if aG<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,c,j)
aI=m.ExcPending
if aI!=0{goto a
}
aJ=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b,c)
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<=0{goto c
}
m.T0[l4].(func(*base.Module,int32,int32))(m,b,c)
aL=m.ExcPending
if aL!=0{goto a
}
goto c
z:m.T0[l4].(func(*base.Module,int32,int32))(m,b,j)
aO=m.ExcPending
if aO!=0{goto a
}
goto c
C:C=l2+d
if C!=B{d=C
goto B
}
g=C
goto d
E:T=k+i
if T!=d{k=T
goto D
}
g=d
goto d
F:a0=base.I32_div_u_s(g-b,l2)
Fn13751(m,b,a0-1,l2,l3,l4)
a1=m.ExcPending
if a1!=0{goto a
}
a2=base.I32_div_u_s(D,l2)
E=g
w=a2
goto G
n:n=l2+a
G=l2<<1
o=a+G
t=n+G
Fn13750(m,a,n,o,t,l3,l4)
bp=m.ExcPending
if bp!=0{goto a
}
Z=o+G
bq=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,t,Z)
br=m.ExcPending
if br!=0{goto a
}
if bq<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,t,Z)
bs=m.ExcPending
if bs!=0{goto a
}
bt=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,o,t)
bu=m.ExcPending
if bu!=0{goto a
}
if bt<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,o,t)
bv=m.ExcPending
if bv!=0{goto a
}
bw=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,n,o)
bx=m.ExcPending
if bx!=0{goto a
}
if bw<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,n,o)
by=m.ExcPending
if by!=0{goto a
}
bz=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,a,n)
bA=m.ExcPending
if bA!=0{goto a
}
if bz<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,a,n)
bB=m.ExcPending
if bB!=0{goto a
}
goto b
m:X=l2+a
Y=l2<<1
Fn13750(m,a,X,a+Y,X+Y,l3,l4)
bo=m.ExcPending
if bo!=0{goto a
}
goto b
l:e=l2+a
l=e+l2
a9=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,a,e)
ba=m.ExcPending
if ba!=0{goto a
}
if a9<=0{goto H
}
bh=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,l,e)
bi=m.ExcPending
if bi!=0{goto a
}
if bh<=0{goto I
}
m.T0[l4].(func(*base.Module,int32,int32))(m,a,e)
bk=m.ExcPending
if bk!=0{goto a
}
bl=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,e,l)
bm=m.ExcPending
if bm!=0{goto a
}
if bl<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,e,l)
bn=m.ExcPending
if bn!=0{goto a
}
goto b
k:W=l2+a
a6=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,a,W)
a7=m.ExcPending
if a7!=0{goto a
}
if a6<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,a,W)
a8=m.ExcPending
if a8!=0{goto a
}
goto b
H:bb=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,e,l)
bc=m.ExcPending
if bc!=0{goto a
}
if bb<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,e,l)
bd=m.ExcPending
if bd!=0{goto a
}
be=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,a,e)
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto b
}
m.T0[l4].(func(*base.Module,int32,int32))(m,a,e)
bg=m.ExcPending
if bg!=0{goto a
}
goto b
I:m.T0[l4].(func(*base.Module,int32,int32))(m,a,l)
bj=m.ExcPending
if bj!=0{goto a
}
goto b
o:ad=0-l2
I=a
h=aa
J=0
K=a-l2
J:bC=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,h+ad,h)
bD=m.ExcPending
if bD!=0{goto a
}
if bC<=0{goto g
}
x=0
K:if x==J{L=a
goto L
}
ae=x-l2
bE=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,x+K,h)
bF=m.ExcPending
if bF!=0{goto a
}
if 0<bE{x=ae
goto K
}
L=h+ae
L:if uint32(h)<=uint32(L){goto g
}
y=I
M:m.T0[l4].(func(*base.Module,int32,int32))(m,y+l2,y)
bG=m.ExcPending
if bG!=0{goto a
}
af=y+ad
if uint32(L)<uint32(af+l2){y=af
goto M
}
g:ag=l2+h
if uint32(ag)<uint32(ab){I=I+l2
h=ag
J=J-l2
K=l2+K
goto J
}
goto p
s:ai=u+(ah+a)
bL=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,ai,f)
bM=m.ExcPending
if bM!=0{goto a
}
if bL<=0{goto N
}
aj=0
O:z=aj+ai
goto f
N:aj=l2
goto O
t:al=aa
goto u
}
func Fn14048(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a2,b,G,aa,h,H,ab,a3,a4,k,p,ac,ad,q,ae,af int32
var a5,ag,ah,r,ai,I,s,t,aj,a6,u,a7,ak,al,e,a8 int32
var a9,i,J,K,v,am,an,ao,L,ba,N,O,P,bb,Q,R int32
var S,ap,aq,T,bc,U,f,bd,l,be,ar,as,bf,at,c,au int32
var n,bg,d,V,av,aw,bh,bi,ax,j,ay,w,x,az,y,bj int32
var aA,aB,aC,aD,aE,aF,W,bk,z,bl,aG,aH,aI,aJ,bm,o int32
var aK,aL,aM,aN,aO,bn,A,bo,aP,bp,bq,br,B,bs,bt,X int32
var C,aQ,aR,D,E,Y,bu,F,bv,Z,aS,aT,aU,aV,bw,bx int32
var g int32
var by,aW,aX,aY,bz,aZ,a0,a1,bA,bB,bC int64
_,_=a8,bw
a2=m.G0
b=a2-112
m.G0=b
if 9<=uint32(l1){goto k
}
if l1==0{goto l
}
aa=b+16
h=aa
H=aa+l1<<3
m:ab=h+l1<<2
a3= *(*int32)(unsafe.Add(a,_consts[66]))
a4= *(*int32)(unsafe.Add(a,_consts[67]))
k=l0
p=0
ac=l1
n:ad=0
*_u16(a,uint32(k+6))=uint16(ad)
q= *_i32(a,uint32(k))
if ad<=q{goto o
}
r=p
p:ai=ac-1
if ai!=0{k=k+8
p=r
ac=ai
goto n
}
if r<=0{goto q
}
I=m.Gophper.Sock_poll(m,h,ab,H,r,l2)
a=m.M
if I<=0{e=I
goto e
}
s=l0
t=0
aj=l1
r:a6= *_i32(a,uint32(s))
if 0<=a6{goto s
}
ak=t
t:al=aj-1
if al!=0{s=s+8
t=ak
aj=al
goto r
}
e=I
e:if b+16!=h{goto u
}
v:if e!= -58{goto w
}
i=0
J= *(*int32)(unsafe.Add(a,_consts[66]))
K= *(*int32)(unsafe.Add(a,_consts[67]))
if l1!=1{goto x
}
ap=i
aq=i
y:T= *_i32(a,uint32(l0+ap<<3))
if T<0{U=i
goto f
}
if K<=T{U=i
goto f
}
bc=int32(*_u8(a,uint32(J+T*12)))
U=bc
f:f=aq+U
z:if f!=0{goto A
}
l:bd=m.G0
l=bd-16
m.G0=l
if l2<0{goto B
}
ar=1000
as=base.I32_div_u_s(l2,ar)
*_i64(a,uint32(l))=base.I64_extend_i32_u(as)
*_i32(a,uint32(l)+8)=(l2-as*ar)*1000000
bf=Fn37779(m,l0,l1,l)
a=m.M
at=bf
C:m.G0=l+16
g=at
a:m.G0=b+112
return g
A:c=Fn38022(m,f*12)
a=m.M
au=0
n=l1-f
if au<n{goto D
}
d=au
E:if c!=0{goto F
}
G:Fn38023(m,c)
a=m.M
Fn38023(m,d)
a=m.M
*(*int32)(unsafe.Add(a,_consts[13]))=48
g= -1
goto a
k:G=Fn38022(m,l1*12)
a=m.M
if G==0{*(*int32)(unsafe.Add(a,_consts[13]))=48
g= -1
goto a
}
h=G
H=G+l1<<3
goto m
o:ae=p<<2
*_i32(a,uint32(h+ae))=q
af=int32(*_u16(a,uint32(k+4)))
if q<a4{goto H
}
ah=32
I: *_i32(a,uint32(ae+ab))=ah|(int32(uint32(af)>>5)&16|af&3)
r=p+1
goto p
H:a5=int32(*_u8(a,uint32(a3+q*12)))
if a5!=0{goto J
}
ag=32
K:ah=ag
goto I
J:ag=0
goto K
q:e= -58
goto e
s:u= *_i32(a,uint32(H+t<<2))
a7=u<<5&512|u&3|u<<11&8192|u<<9&4096
*_u16(a,uint32(s+6))=uint16(a7)
ak=t+1
goto t
u:Fn38023(m,h)
a=m.M
goto v
w:if 0<=e{g=e
goto a
}
if e== -27{goto L
}
M: *(*int32)(unsafe.Add(a,_consts[13]))=0-e
g= -1
goto a
L:a8=Fn14117(m)
a=m.M
a9=m.ExcPending
if a9==0{goto M
}
N:return 0
x:v=l0
am=i
an=i
O:ao=0
L= *_i32(a,uint32(v))
if L<ao{N=ao
goto g
}
if K<=L{N=0
goto g
}
ba=int32(*_u8(a,uint32(J+L*12)))
N=ba
g:O=0
P= *_i32(a,uint32(v+8))
if P<O{Q=O
goto h
}
if K<=P{Q=O
goto h
}
bb=int32(*_u8(a,uint32(J+P*12)))
Q=bb
h:R=Q+(N+an)
S=am+2
if l1&-2!=S{v=v+16
am=S
an=R
goto O
}
if l1&1==0{f=R
goto z
}
ap=S
aq=R
goto y
B:be=Fn37779(m,l0,l1,0)
a=m.M
at=be
goto C
D:bg=Fn38022(m,n<<3)
a=m.M
d=bg
goto E
P:av=c+f<<3
aw=c+f<<2
bh= *(*int32)(unsafe.Add(a,_consts[66]))
bi= *(*int32)(unsafe.Add(a,_consts[67]))
ax=0
j=l0
ay=l1
w=ax
x=ax
Q:az=0
*_u16(a,uint32(j+6))=uint16(az)
y= *_i32(a,uint32(j))
if y<az{goto b
}
if bi<=y{goto b
}
bj=int32(*_u8(a,uint32(bh+y*12)))
if bj!=1{goto b
}
aA=x<<2
*_i32(a,uint32(c+aA))=y
aB=int32(*_u16(a,uint32(j+4)))
*_i32(a,uint32(aw+aA))=int32(uint32(aB)>>5)&16|aB&3
aC=w
aD=x+1
R:aE=ay-1
if aE!=0{j=j+8
ay=aE
w=aC
x=aD
goto Q
}
aF=16
W=b+aF
bk=m.G0
z=bk-aF
m.G0=z
bl= *(*int32)(unsafe.Add(a,_consts[68]))
aG=Fn37745(m,bl,1,z+8)
a=m.M
if aG!=0{goto S
}
*_i32(a,uint32(W)+12)=0
aW= *_i64(a,uint32(z)+8)
aX=1000000000
aY=base.I64_div_u_s(aW,aX)
*_i64(a,uint32(W))=aY
bz=aW-aY*aX
*_u32(a,uint32(W)+8)=uint32(bz)
T:m.G0=z+16
aH=10
if uint32(aH)<=uint32(l2){goto U
}
aI=l2
c:if base.B2i32(n<=0)==0{goto V
}
aN=l2
W:aO=m.Gophper.Sock_poll(m,c,aw,av,f,aN)
a=m.M
if aO!=0{B=aO
goto i
}
if l2<0{goto c
}
bn=m.G0
A=bn-16
m.G0=A
bo= *(*int32)(unsafe.Add(a,_consts[68]))
aP=Fn37745(m,bo,1,A+8)
a=m.M
if aP!=0{goto X
}
*_i32(a,uint32(b)+12)=0
aZ= *_i64(a,uint32(A)+8)
a0=1000000000
a1=base.I64_div_u_s(aZ,a0)
*_i64(a,uint32(b))=a1
bA=aZ-a1*a0
*_u32(a,uint32(b)+8)=uint32(bA)
Y:m.G0=A+16
bB= *_i64(a,uint32(b))
bC= *_i64(a,uint32(b)+16)
bp= *_i32(a,uint32(b)+8)
bq= *_i32(a,uint32(b)+24)
br=base.I32_div_s(bp-bq,int32(1000000))
if base.I32_wrap_i64(bB-bC)*1000+br<l2{goto c
}
Z:bs= *(*int32)(unsafe.Add(a,_consts[66]))
bt= *(*int32)(unsafe.Add(a,_consts[67]))
X=0
C=l0
aQ=l1
aR=X
D=X
E=X
aa:Y= *_i32(a,uint32(C))
if Y<0{goto d
}
if bt<=Y{goto d
}
bu=int32(*_u8(a,uint32(bs+Y*12)))
if bu!=1{goto d
}
F= *_i32(a,uint32(av+E<<2))
Z=F<<5&512|F&3|F<<11&8192|F<<9&4096
aS=D
aT=E+1
ab: *_u16(a,uint32(C+6))=uint16(Z)
aU=aR+base.B2i32(Z&65535!=0)
aV=aQ-1
if aV!=0{C=C+8
aQ=aV
aR=aU
D=aS
E=aT
goto aa
}
Fn38023(m,c)
a=m.M
Fn38023(m,d)
a=m.M
g=aU
goto a
F:V=0
if base.B2i32(d==V)&base.B2i32(V<n)==V{goto P
}
goto G
b:by= *_i64(a,uint32(j))
*_i64(a,uint32(d+w<<3))=by
aC=w+1
aD=x
goto R
S: *(*int32)(unsafe.Add(a,_consts[13]))=aG
goto T
U:aI=aH
goto c
ac:Fn38023(m,c)
a=m.M
Fn38023(m,d)
a=m.M
if B== -27{goto ad
}
j: *(*int32)(unsafe.Add(a,_consts[13]))=0-B
g= -1
goto a
ae:if B<0{goto ac
}
goto Z
i:goto ae
V:aJ=0
bm=m.G0
o=bm-16
m.G0=o
aK=1000
aL=base.I32_div_u_s(aJ,aK)
*_i64(a,uint32(o))=base.I64_extend_i32_u(aL)
*_i32(a,uint32(o)+8)=(aJ-aL*aK)*1000000
aM=Fn37779(m,d,n,o)
a=m.M
m.G0=o+16
if aM!=0{B=aM
goto i
}
aN=aI
goto W
X: *(*int32)(unsafe.Add(a,_consts[13]))=aP
goto Y
d:bv=int32(*_u16(a,uint32(d+D<<3)+6))
Z=bv
aS=D+1
aT=E
goto ab
ad:bw=Fn14117(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto N
}
goto j
goto j
}
func Fn14501(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,aU,h,R,S,aV,aW,aX,T,aY,U,u,V,aZ,v,W int32
var c,X,Y,a0,a1,a2,Z,w,a3,aa,a4,ab,x,ac,ad,a5 int32
var ae,a6,af,a7,a8,a9,l,d,ag,n,y,ah,ba,z,ai,A int32
var B,C,D,bb,aj,bc,E,o,F,ak,al,G,p,bd,be,bf int32
var bg,bh,bi,bj,b,bk,bl,am,an,ao,bm,bn,bo,bp,bq,br int32
var ap,q,e,i,bs,bt,aq,H,ar,j,as,bu,bv,bw,I,bx int32
var at,au,by,bz,av,bA,aw,bB,bC,bD,bE,bF,ax,bG,J,r int32
var g,bH,bI,bJ,bK,s,ay,K,az,aA,aB,L,aC,k,aD,bL int32
var bM,bN,N,bO,aE,aF,bP,bQ,aG,aH,aI,aJ,bR,aK,aL,aM int32
var bS,bT,aN,aO,bU,O,P,aP,bV,t,bW,aQ,bX,bY,aR,aS int32
var bZ,Q,b0,b1,b2,aT,b3,b4,b5,b6 int32
f=0
aU=m.G0
h=aU-16
m.G0=h
R= *_i32(a,uint32(l0)+224)
S= *_i32(a,uint32(l0)+212)
aV= *_i32(a,uint32(l0)+408)
aW= *_i32(a,uint32(l0)+436)
aX= *_i32(a,uint32(l0)+464)
T= *_i32(a,uint32(l0)+472)
aY= *_i32(a,uint32(l2)+32)
if aY==f{o=R
goto j
}
U=l2+32
u=0
if l2==u{v=u
goto k
}
V= *_i32(a,uint32(l2)+28)
if V==0{v=u
goto k
}
aZ= *_i32(a,uint32(V)+16)
v=base.B2i32(aZ&16!=0)
k:if v==0{B=U
goto l
}
W= *_i32(a,uint32(l2))
if W!=0{goto B
}
c=l2
C:X= *_i32(a,uint32(l0)+220)
if X==0{goto D
}
Y= *_i32(a,uint32(c)+28)
if Y==0{goto m
}
a0= *_i32(a,uint32(Y))
if a0!=110{goto m
}
d=0
b:if d==0{B=U
goto l
}
if l2==0{goto n
}
ag= *_i32(a,uint32(l2))
if ag==0{goto n
}
n=ag
E:y=0
if n==y{z=y
goto o
}
ah= *_i32(a,uint32(n)+28)
if ah==0{z=y
goto o
}
ba= *_i32(a,uint32(ah)+16)
z=base.B2i32(ba&16!=0)
o:if z==0{A=n
goto F
}
ai= *_i32(a,uint32(n))
if ai!=0{n=ai
goto E
}
n:A=0
F:if A==0{o=R
goto j
}
B=A+32
l:C= *_i32(a,uint32(B))
D=0
if C==D{E=D
goto p
}
bb=int32(*_u8(a,uint32(C)))
if bb==0{E=D
goto p
}
aj=1
bc=Fn37997(m,C+aj)
a=m.M
E=bc+aj
p:o=E+2
j:F= *_i32(a,uint32(l3)+20)
ak= *_i32(a,uint32(l2)+20)
if S==0{b=l1
goto g
}
if l2==0{goto G
}
al= *_i32(a,uint32(l2)+44)
if al==5{goto H
}
G=base.B2i32(al==7)
q:if G==0{b=l1
goto g
}
if l3==ak{b=l1
goto g
}
p=l1+o
bd= *_i32(a,uint32(l0)+uint32(_consts[69]))
if bd==0{goto r
}
Fn14482(m,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+420)
if bf==2{goto r
}
bg= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14471(m,10,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l0)+uint32(_consts[71]))
*_i32(a,uint32(l0)+uint32(_consts[71]))=bi+1
r:bj= *_i32(a,uint32(l0)+uint32(_consts[72]))
if bj==p{b=p
goto g
}
*_i32(a,uint32(l0)+uint32(_consts[72]))=p
b=p
g:bk= *_i32(a,uint32(l0)+444)
bl= *_i32(a,uint32(l0)+uint32(_consts[69]))
am= *_i32(a,uint32(l0)+uint32(_consts[72]))
an=0
if an<am{goto I
}
ao=an
J:if uint32(bl+ao)<uint32(bk){goto s
}
Fn14483(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+uint32(_consts[72]))
if 0<=bn{goto s
}
*_i32(a,uint32(l0)+uint32(_consts[72]))=b
s:if aX|T!=0{e=f
goto c
}
bo= *_i32(a,uint32(l3)+4)
if bo==0{e=f
goto c
}
bp=Fn14634(m,l0,F)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{goto K
}
ap= *_i32(a,uint32(l3)+4)
if ap!=0{goto L
}
M:if aW==0{e=f
goto c
}
e=1
c:i= *_i32(a,uint32(l0)+uint32(_consts[69]))
if l3!=ak{goto N
}
O:if i==0{goto h
}
aq=i+1
H= *_i32(a,uint32(l0)+uint32(_consts[73]))
if uint32(aq)<uint32(H){goto t
}
if H!=0{goto P
}
ar=256
Q:j=ar
R:if uint32(j)<=uint32(aq){j=j<<1
goto R
}
as= *_i32(a,uint32(l0)+uint32(_consts[74]))
bu= *_i32(a,uint32(l0)+uint32(_consts[75]))
bv= *_i32(a,uint32(as))
bw= *_i32(a,uint32(bv)+4)
I=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,as,bu,j<<2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if I==0{goto t
}
at= *_i32(a,uint32(l0)+uint32(_consts[73]))
au=(j-at)<<2
if au!=0{goto S
}
T: *_i32(a,uint32(l0)+uint32(_consts[75]))=I
*_i32(a,uint32(l0)+uint32(_consts[73]))=j
t:by= *_i32(a,uint32(l0)+uint32(_consts[75]))
*_i32(a,uint32(by+i<<2))=32
bz= *_i32(a,uint32(l0)+uint32(_consts[69]))
*_i32(a,uint32(l0)+uint32(_consts[69]))=bz+1
h:ax=int32(*_u8(a,uint32(F)))
if ax==0{goto U
}
J=ax
r=F
V:g=J&255
*_i32(a,uint32(h)+12)=g
if base.I32_extend8_s(J)<0{goto W
}
if base.B2i32(aV!=1)==0{goto X
}
ay=g
Y:K=r
az=ay
Z:aA= *_i32(a,uint32(l0)+uint32(_consts[69]))
aB=aA+1
L= *_i32(a,uint32(l0)+uint32(_consts[73]))
if uint32(aB)<uint32(L){goto u
}
if L!=0{goto aa
}
aC=256
ab:k=aC
ac:if uint32(k)<=uint32(aB){k=k<<1
goto ac
}
aD= *_i32(a,uint32(l0)+uint32(_consts[74]))
bL= *_i32(a,uint32(l0)+uint32(_consts[75]))
bM= *_i32(a,uint32(aD))
bN= *_i32(a,uint32(bM)+4)
N=m.T0[bN].(func(*base.Module,int32,int32,int32)int32)(m,aD,bL,k<<2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if N==0{goto u
}
aE= *_i32(a,uint32(l0)+uint32(_consts[73]))
aF=(k-aE)<<2
if aF!=0{goto ad
}
ae: *_i32(a,uint32(l0)+uint32(_consts[75]))=N
*_i32(a,uint32(l0)+uint32(_consts[73]))=k
u:bP= *_i32(a,uint32(l0)+uint32(_consts[75]))
*_i32(a,uint32(bP+aA<<2))=az
bQ= *_i32(a,uint32(l0)+uint32(_consts[69]))
aG=1
aH=bQ+aG
*_i32(a,uint32(l0)+uint32(_consts[69]))=aH
aI=int32(*_u8(a,uint32(K)+1))
if aI!=0{J=aI
r=K+aG
goto V
}
aJ=aH
af:bR= *_i32(a,uint32(l0)+444)
aK= *_i32(a,uint32(l0)+uint32(_consts[72]))
aL=0
if aL<aK{goto ag
}
aM=aL
ah:if uint32(aM+aJ)<uint32(bR){goto v
}
Fn14483(m,l0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0)+uint32(_consts[72]))
if 0<=bT{goto v
}
*_i32(a,uint32(l0)+uint32(_consts[72]))=b
v:aN= *_i32(a,uint32(l3)+24)
if aN==0{goto ai
}
b5= *_i32(a,uint32(l3)+16)
Fn14507(m,l0,b,aN,b5,e,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
e:m.G0=h+16
return
B:c=W
goto C
D:d=0
goto b
m:if X!=2{goto d
}
a1= *_i32(a,uint32(c)+12)
if a1==0{goto w
}
a2=Fn14581(m,c,262144)
a=m.M
if a2==0{goto w
}
Z= *_i32(a,uint32(c)+12)
if Z==0{goto aj
}
w=Z
ak:a3=Fn14581(m,w,8)
a=m.M
if a3!=0{goto al
}
aa= *_i32(a,uint32(w)+8)
if aa!=0{w=aa
goto ak
}
d=0
goto b
f:d=l
goto b
d:ae=1
a6=Fn14581(m,c,3072)
a=m.M
if a6!=0{l=ae
goto f
}
af= *_i32(a,uint32(c)+28)
if af!=0{goto am
}
an:a8=Fn14581(m,c,16)
a=m.M
if a8!=0{l=0
goto f
}
a9= *_i32(a,uint32(c)+12)
l=base.B2i32(a9!=0)
goto f
w:a4=Fn14581(m,c,16384)
a=m.M
if a4!=0{goto ao
}
ab= *_i32(a,uint32(c)+28)
if ab==0{goto d
}
x= *_i32(a,uint32(ab))
switch x-30{case 0:goto ap
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto d
case 18:l=0
goto f
default:}
if x==80{goto aq
}
if x!=114{goto d
}
d=0
goto b
aj:d=0
goto b
al:d=1
goto b
ao:d=0
goto b
ap:ac= *_i32(a,uint32(c)+16)
if ac==0{goto d
}
ad= *_i32(a,uint32(ac)+28)
if ad==0{goto d
}
a5= *_i32(a,uint32(ad))
if a5!=52{goto d
}
d=0
goto b
aq:d=0
goto b
am:a7= *_i32(a,uint32(af))
if a7==64{l=ae
goto f
}
goto an
G:G=0
goto q
H:G=1
goto q
a:return
I:ao=am
goto J
K:br= *_i32(a,uint32(l0)+452)
e=br
goto c
L:q= *_i32(a,uint32(ap))
if q==10{e=f
goto c
}
if q==36{e=f
goto c
}
if q==156{e=f
goto c
}
if q==150{e=f
goto c
}
goto M
ar:if S!=0{goto as
}
av=0
at:bA= *_i32(a,uint32(l0)+uint32(_consts[76]))
if bA==0{goto au
}
av:aw=b+av
if i!=0{goto aw
}
ax:bC= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14471(m,10,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+uint32(_consts[71]))
*_i32(a,uint32(l0)+uint32(_consts[71]))=bE+1
bF= *_i32(a,uint32(l0)+uint32(_consts[72]))
if bF==aw{goto h
}
*_i32(a,uint32(l0)+uint32(_consts[72]))=aw
goto h
N:bs= *_i32(a,uint32(l0)+444)
if uint32(bs)<=uint32(b+i){goto ar
}
bt= *_i32(a,uint32(l0)+uint32(_consts[72]))
if bt<0{goto ay
}
az: *_i32(a,uint32(l0)+uint32(_consts[77]))=i
goto O
ay: *_i32(a,uint32(l0)+uint32(_consts[72]))=b
goto az
P:ar=H
goto Q
S:base.MemoryFill(m,I+at<<2,int32(0),au)
goto T
as:av=o
goto at
au: *_i32(a,uint32(l0)+uint32(_consts[76]))=1
*_i32(a,uint32(l0)+uint32(_consts[78]))=b
goto av
aw:Fn14482(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto ax
U:bG= *_i32(a,uint32(l0)+uint32(_consts[69]))
aJ=bG
goto af
W:bH=Fn14453(m,r,h+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(h)+12)
K=bH+r
az=bJ
goto Z
X:if 127<uint32(g){s=g
goto x
}
bK= *_i32(a,uint32(g<<2)+uint32(_consts[79]))
if bK&32==0{s=g
goto x
}
s=g-32
x: *_i32(a,uint32(h)+12)=s
ay=s
goto Y
aa:aC=L
goto ab
ad:base.MemoryFill(m,N+aE<<2,int32(0),aF)
goto ae
ag:aM=aK
goto ah
ai:if l3==0{goto i
}
aO= *_i32(a,uint32(l3)+4)
if aO==0{goto i
}
bU= *_i32(a,uint32(aO)+8)
if bU!=10179{goto i
}
O=1
aA:P=0
if l3==P{t=P
goto y
}
aP= *_i32(a,uint32(l3)+4)
if aP==0{t=P
goto y
}
bV= *_i32(a,uint32(aP))
t=base.B2i32(uint32(bV-93)<27)
y:if T!=0{goto aB
}
if O!=0{goto z
}
aR=1
if l2==0{Q=aR
goto A
}
aS= *_i32(a,uint32(l2)+28)
if aS==0{Q=aR
goto A
}
bZ= *_i32(a,uint32(aS)+16)
Q=bZ&1048576
A:if Q!=0{goto z
}
b0= *_i32(a,uint32(l3)+16)
Fn14507(m,l0,b,9844351,b0,1,t)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto e
i:O=0
goto aA
aB:if O!=0{goto aC
}
aQ=9844351
aD:bX= *_i32(a,uint32(l3)+16)
Fn14507(m,l0,b,aQ,bX,0,t)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto e
aC:bW= *_i32(a,uint32(l3)+20)
aQ=bW
goto aD
z:b2= *_i32(a,uint32(l0)+444)
aT= *_i32(a,uint32(l0)+uint32(_consts[69]))
if uint32(aT+b)<uint32(b2){goto aE
}
b4= *_i32(a,uint32(l0)+uint32(_consts[76]))
if b4!=0{goto e
}
*_i32(a,uint32(l0)+uint32(_consts[76]))=1
*_i32(a,uint32(l0)+uint32(_consts[78]))=b
goto e
aE:b3= *_i32(a,uint32(l0)+uint32(_consts[72]))
if b3<0{goto aF
}
aG: *_i32(a,uint32(l0)+uint32(_consts[77]))=aT
goto e
aF: *_i32(a,uint32(l0)+uint32(_consts[72]))=b
goto aG
}
func Fn14798(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ah,ai,aj,s,c,d,t,I,J,u,v,ak,K,w,x,i int32
var y,L,al,N,O,z,A,am,P,Q,B,R,j,C,S,D int32
var E,k,b,an,T,ao,U,V,W,ap,F,aq,ar,G,H,X int32
var as,q,at,au,av,r,Y,Z,aw,o,ax,ay,az,aA,p,aa int32
var ab,aB,l,aC,aD,aE,aF,aG,n,ac,ad,aH,g,aI,aJ,aK int32
var aL,aM,aN,h,ae,af,aO,e,aP,aQ,aR,aS,aT,aU,aV,f int32
var ag,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int64
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int64
var bt,bu int64
ah=m.G0
ai=m.G4
if ah-ai<65536{base.Wasm_trap_unreachable()
for{}
}else{aj=m.G0
m.G0=aj-32
s=l2-l1
if 8<=s{if l2<=l1{}else{c=l1
d=l2
for{t=1
I=c+t
J=c-t
u=l0+d<<3
v= *_i32(a,uint32(u))
if(d-c)&t!=0{ak= *_i32(a,uint32(l0+c<<3))
if uint32(v)<uint32(ak){K=c
}else{K=J
}
w=K
x=I
}else{w=J
x=c
}
if d!=I{i=l0+x<<3
y=w
L=d-x
for{al= *_i32(a,uint32(i))
if uint32(v)<uint32(al){N=y+1
O=l0+N<<3
aX= *_i64(a,uint32(O))
aY= *_i64(a,uint32(i))
*_i64(a,uint32(O))=aY
*_i64(a,uint32(i))=aX
z=N
}else{z=y
}
A=i+8
am= *_i32(a,uint32(A))
if uint32(v)<uint32(am){P=z+1
Q=l0+P<<3
aZ= *_i64(a,uint32(Q))
a0= *_i64(a,uint32(A))
*_i64(a,uint32(Q))=a0
*_i64(a,uint32(A))=aZ
B=P
}else{B=z
}
R=L-2
if R!=0{i=i+16
y=B
L=R
continue
}
break
break
}
j=B
}else{j=w
}
C=j+1
S=l0+C<<3
a1= *_i64(a,uint32(S))
a2= *_i64(a,uint32(u))
*_i64(a,uint32(S))=a2
*_i64(a,uint32(u))=a1
if C-c<d-C{Fn14798(m,l0,c,j)
a=m.M
D=j+2
E=d
}else{Fn14798(m,l0,j+2,d)
a=m.M
D=c
E=j
}
if D<E{c=D
d=E
continue
}
break
break
}
}
}else{if s<=0{}else{k=s+1
b=l0+l1<<3
an= *_i32(a,uint32(b)+12)
T= *_i32(a,uint32(b)+8)
ao= *_i32(a,uint32(b))
if uint32(ao)<uint32(T){a3= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=a3
U=0
}else{U=1
}
V=b+U<<3
*_i32(a,uint32(V)+4)=an
*_i32(a,uint32(V))=T
W=2
if k==W{}else{ap= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(b)+8)
if uint32(F)<=uint32(aq){G=W
}else{a4= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=a4
ar= *_i32(a,uint32(b))
if uint32(F)<=uint32(ar){G=1
}else{a5= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=a5
G=0
}
}
H=3
X=b+G<<(uint(H)%32)
*_i32(a,uint32(X)+4)=ap
*_i32(a,uint32(X))=F
if k==H{}else{as= *_i32(a,uint32(b)+28)
q= *_i32(a,uint32(b)+24)
at= *_i32(a,uint32(b)+16)
if uint32(q)<=uint32(at){r=H
}else{a6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+24)=a6
au= *_i32(a,uint32(b)+8)
if uint32(q)<=uint32(au){r=2
}else{a7= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=a7
av= *_i32(a,uint32(b))
if uint32(q)<=uint32(av){r=1
}else{a8= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=a8
r=0
}
}
}
Y=b+r<<3
*_i32(a,uint32(Y)+4)=as
*_i32(a,uint32(Y))=q
Z=4
if k==Z{}else{aw= *_i32(a,uint32(b)+36)
o= *_i32(a,uint32(b)+32)
ax= *_i32(a,uint32(b)+24)
if uint32(o)<=uint32(ax){p=Z
}else{a9= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=a9
ay= *_i32(a,uint32(b)+16)
if uint32(o)<=uint32(ay){p=3
}else{ba= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+24)=ba
az= *_i32(a,uint32(b)+8)
if uint32(o)<=uint32(az){p=2
}else{bb= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=bb
aA= *_i32(a,uint32(b))
if uint32(o)<=uint32(aA){p=1
}else{bc= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=bc
p=0
}
}
}
}
aa=b+p<<3
*_i32(a,uint32(aa)+4)=aw
*_i32(a,uint32(aa))=o
ab=5
if k==ab{}else{aB= *_i32(a,uint32(b)+44)
l= *_i32(a,uint32(b)+40)
aC= *_i32(a,uint32(b)+32)
if uint32(l)<=uint32(aC){n=ab
}else{bd= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+40)=bd
aD= *_i32(a,uint32(b)+24)
if uint32(l)<=uint32(aD){n=4
}else{be= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=be
aE= *_i32(a,uint32(b)+16)
if uint32(l)<=uint32(aE){n=3
}else{bf= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+24)=bf
aF= *_i32(a,uint32(b)+8)
if uint32(l)<=uint32(aF){n=2
}else{bg= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=bg
aG= *_i32(a,uint32(b))
if uint32(l)<=uint32(aG){n=1
}else{bh= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=bh
n=0
}
}
}
}
}
ac=b+n<<3
*_i32(a,uint32(ac)+4)=aB
*_i32(a,uint32(ac))=l
ad=6
if k==ad{}else{aH= *_i32(a,uint32(b)+52)
g= *_i32(a,uint32(b)+48)
aI= *_i32(a,uint32(b)+40)
if uint32(g)<=uint32(aI){h=ad
}else{bi= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+48)=bi
aJ= *_i32(a,uint32(b)+32)
if uint32(g)<=uint32(aJ){h=5
}else{bj= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+40)=bj
aK= *_i32(a,uint32(b)+24)
if uint32(g)<=uint32(aK){h=4
}else{bk= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=bk
aL= *_i32(a,uint32(b)+16)
if uint32(g)<=uint32(aL){h=3
}else{bl= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+24)=bl
aM= *_i32(a,uint32(b)+8)
if uint32(g)<=uint32(aM){h=2
}else{bm= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=bm
aN= *_i32(a,uint32(b))
if uint32(g)<=uint32(aN){h=1
}else{bn= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=bn
h=0
}
}
}
}
}
}
ae=b+h<<3
*_i32(a,uint32(ae)+4)=aH
*_i32(a,uint32(ae))=g
af=7
if k==af{}else{aO= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(b)+56)
aP= *_i32(a,uint32(b)+48)
if uint32(e)<=uint32(aP){f=af
}else{bo= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+56)=bo
aQ= *_i32(a,uint32(b)+40)
if uint32(e)<=uint32(aQ){f=6
}else{bp= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+48)=bp
aR= *_i32(a,uint32(b)+32)
if uint32(e)<=uint32(aR){f=5
}else{bq= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+40)=bq
aS= *_i32(a,uint32(b)+24)
if uint32(e)<=uint32(aS){f=4
}else{br= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+32)=br
aT= *_i32(a,uint32(b)+16)
if uint32(e)<=uint32(aT){f=3
}else{bs= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+24)=bs
aU= *_i32(a,uint32(b)+8)
if uint32(e)<=uint32(aU){f=2
}else{bt= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=bt
aV= *_i32(a,uint32(b))
if uint32(e)<=uint32(aV){f=1
}else{bu= *_i64(a,uint32(b))
*_i64(a,uint32(b)+8)=bu
f=0
}
}
}
}
}
}
}
ag=b+f<<3
*_i32(a,uint32(ag)+4)=aO
*_i32(a,uint32(ag))=e
}
}
}
}
}
}
}
}
aW=m.G0
m.G0=aW+32
return
}
}
func Fn14958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ax,cH,ad,ae,ay,S,az,cI,aX,aY,i,f,aA,cJ,aZ,a0 int32
var cK,T,cL,cM,cN,cO,a1,a2,a3,u,j,af,ag,a4,cP,a5 int32
var a6,a7,a8,a9,ba,d,v,h,k,cQ,cR,U,aB,bb,cS,cT int32
var bc,bd,be,bf,ah,bg,aC,bh,bi,bj,cU,aD,cV,V,bk,ai int32
var bl,bm,bn,w,bo,bp,bq,br,bs,W,x,cW,cX,bt,aE,y int32
var cY,cZ,bu,o,aj,bv,bw,bx,by,bz,z,bA,bB,bC,bD,bE int32
var X,A,c0,c1,bF,aF,B,c2,c3,bG,aG,bH,C,Y,c4,c5 int32
var bI,D,aH,c6,c7,bJ,ak,Z,bK,aI,l,n,aJ,bL,bM,bN int32
var aK,aL,aM,bO,aN,bP,aO,bQ,bR,bS,bT,bU,al,b,am,E int32
var an,ao,F,aP,bV,g,e,bW,bX,bY,bZ,ap,b0,aQ,b1,b2 int32
var b3,G,b4,aq,b5,b6,b7,b8,H,b9,ca,cb,cc,cd,aa,I int32
var c8,c9,ce,aR,J,da,db,cf,p,ar,cg,ch,ci,cj,ck,K int32
var cl,cm,cn,co,cp,ab,L,dc,dd,cq,aS,N,de,df,cr,aT int32
var cs,ct,cu,ac,O,dg,dh,cv,aU,P,di,dj,cw,c,as,cx int32
var at,aV,Q,R,cy,aW,dk,dl,cz,cA,cB,au,cC,av,cD,cE int32
var q,r,s,t,cF,aw,cG int32
ax=0
cH=m.G0
ad=cH-16
m.G0=ad
ae= *_i32(a,uint32(l1)+4)
ay= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ae+ay){aw=ax
goto c
}
S=l3-ae
if uint32(S)<=uint32(ay){goto u
}
az=ay
v:cI=Fn14939(m,l1,az+ae,l4,S,4,1)
a=m.M
aX=cI+az
if uint32(aX)<uint32(S){az=aX
goto v
}
aY= *_i32(a,uint32(l1)+4)
i=aY
f=l3-aY
w: *_i32(a,uint32(l1)+28)=S
aA= *_i32(a,uint32(l1)+16)
cJ= *_i32(a,uint32(l1)+184)
aZ=int32(1)<<(uint(cJ)%32)
if uint32(aZ)<uint32(f-aA){goto x
}
a0=aA
y:cK= *_i32(a,uint32(l1)+24)
if cK!=0{goto z
}
T=a0
A:cL= *_i32(a,uint32(l1)+188)
cM= *_i32(a,uint32(l1)+92)
cN= *_i32(a,uint32(l3))
cO= *_i32(a,uint32(l1)+192)
a1=cM+int32(uint32(cN*-1640531535)>>(uint(32-cO)%32))<<2
a2= *_i32(a,uint32(a1))
a3=l7-1
u= *_i32(a,uint32(l1)+12)
j=i+u
af= *_i32(a,uint32(l1)+8)
ag=af+u
a4= *_i32(a,uint32(l1)+100)
cP= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto B
}
a5=4095
a6= *_i32(a,uint32(l1)+204)
if uint32(a5)<=uint32(a6){goto C
}
a7=a6
D:a8=l3+8
a9=1
ba=l4-3
d=l3+4
v=l6
h=ax
k=a3
E:if v==3{goto F
}
cR= *_i32(a,uint32(l5+v<<2))
U=cR
G:aB=f-U
bb=U-1
if uint32(bb)<uint32(f-u){goto H
}
if uint32(f-T)<=uint32(bb){l=h
n=k
goto a
}
if 4294967292<uint32(aB-u){l=h
n=k
goto a
}
cU= *_i32(a,uint32(l3))
aD=aB+af
cV= *_i32(a,uint32(aD))
if cU!=cV{l=h
n=k
goto a
}
V=aD+4
bk=d+(ag-V)
if uint32(bk)<uint32(l4){goto I
}
ai=l4
J:bl=ai-3
if uint32(d)<uint32(bl){goto K
}
W=V
x=d
L:if uint32(ai-1)<=uint32(x){aE=W
y=x
goto h
}
cW=int32(*_u16(a,uint32(W)))
cX=int32(*_u16(a,uint32(x)))
if cW!=cX{aE=W
y=x
goto h
}
bt=2
aE=W+bt
y=x+bt
h:if uint32(y)<uint32(ai){goto M
}
bu=y
N:o=bu-d
i:if ag==o+V{goto O
}
bH=o
P:ak=bH
d:Z=ak+4
if uint32(Z)<=uint32(k){l=h
n=k
goto a
}
bK=l0+h<<3
*_i32(a,uint32(bK)+4)=Z
*_i32(a,uint32(bK))=v+(a9-l6)
aI=h+1
if uint32(a7)<uint32(Z){aw=aI
goto c
}
if Z+l3==l4{aw=aI
goto c
}
l=aI
n=Z
a:if v!=l6+2{v=v+1
h=l
k=n
goto E
}
aJ=l
bL=n
Q:bM=f+9
bN= -1
aK=1
aL=int32(int64(bN<<(uint(cL-aK)%32))^int64(bN))
aM=a4+f&aL<<3
bO=aM+4
*_i32(a,uint32(a1))=f
if uint32(T)<=uint32(aK){goto R
}
aN=T
S:if uint32(a2)<uint32(aN){q=aJ
r=bO
s=bM
t=aM
goto b
}
bP=f-aL
if uint32(bP)<=uint32(f){goto T
}
aO=0
U:bQ=1
bR=4
bS=3
bT=l4-bS
bU=0
al=bU
b=a2
am=aJ
E=bO
an=bU
ao=bM
F=aM
aP=bL
bV=bQ<<(uint(cP)%32)
V:if uint32(al)<uint32(an){goto W
}
g=an
X:e=l3+g
bW=b+g
if uint32(u)<=uint32(bW){goto Y
}
G=b+af+g
b4=e+(ag-G)
if uint32(b4)<uint32(l4){goto Z
}
aq=l4
aa:b5=aq-3
if uint32(e)<uint32(b5){goto ab
}
aa=G
I=e
ac:if uint32(aq-1)<=uint32(I){aR=aa
J=I
goto j
}
c8=int32(*_u16(a,uint32(aa)))
c9=int32(*_u16(a,uint32(I)))
if c8!=c9{aR=aa
J=I
goto j
}
ce=2
aR=aa+ce
J=I+ce
j:if uint32(J)<uint32(aq){goto ad
}
cf=J
ae:p=cf-e
k:if ag==p+G{goto af
}
cs=p
ag:ct=cs+g
if uint32(ct+b)<uint32(u){goto ah
}
cu=i
ai:c=ct
as=cu
e:if uint32(aP)<uint32(c){goto aj
}
Q=am
R=ao
cy=aP
ak:aW=a4+b&aL<<3
dk=int32(*_u8(a,uint32(as+b+c)))
dl=int32(*_u8(a,uint32(c+l3)))
if uint32(dk)<uint32(dl){goto al
}
*_i32(a,uint32(E))=b
if uint32(aO)<uint32(b){goto am
}
q=Q
r=ad+12
s=R
t=F
b:cF=0
*_i32(a,uint32(r))=cF
*_i32(a,uint32(t))=cF
*_i32(a,uint32(l1)+28)=s-8
aw=q
c:m.G0=ad+16
return aw
u:i=ae
f=S
goto w
x:a0=f-aZ
goto y
z:T=aA
goto A
B:aJ=ax
bL=a3
goto Q
C:a7=a5
goto D
F:cQ= *_i32(a,uint32(l5))
U=cQ-1
goto G
l:if uint32(l4-a9)<=uint32(C){D=C
aH=Y
goto m
}
c4=int32(*_u16(a,uint32(Y)))
c5=int32(*_u16(a,uint32(C)))
if c4!=c5{D=C
aH=Y
goto m
}
bI=2
D=C+bI
aH=Y+bI
m:if uint32(D)<uint32(l4){goto an
}
bJ=D
ao:ak=bJ-d
goto d
ap:ak=int32(uint32(base.I32_ctz(be^bf))>>3)
goto d
H:if uint32(aB)<uint32(T){l=h
n=k
goto a
}
cS= *_i32(a,uint32(l3))
cT= *_i32(a,uint32(l3-U))
if cS!=cT{l=h
n=k
goto a
}
bc=0-U
bd=d+bc
if uint32(ba)<=uint32(d){goto aq
}
be= *_i32(a,uint32(bd))
bf= *_i32(a,uint32(d))
if be!=bf{goto ap
}
ah=0
ar:bg=ah+(bc+a8)
aC=ah+a8
if uint32(ba)<=uint32(aC){C=aC
Y=bg
goto l
}
bh=ah+4
bi= *_i32(a,uint32(bg))
bj= *_i32(a,uint32(aC))
if bi==bj{ah=bh
goto ar
}
ak=int32(uint32(base.I32_ctz(bj^bi))>>3)+bh
goto d
aq:C=d
Y=bd
goto l
as:o=int32(uint32(base.I32_ctz(bm^bn))>>3)
goto i
I:ai=bk
goto J
K:bm= *_i32(a,uint32(V))
bn= *_i32(a,uint32(d))
if bm!=bn{goto as
}
cG=8
w=0
at:bo=w+(l3+cG)
if uint32(bl)<=uint32(bo){goto au
}
bp=w+4
bq= *_i32(a,uint32(w+(aD+cG)))
br= *_i32(a,uint32(bo))
if bq==br{w=bp
goto at
}
o=int32(uint32(base.I32_ctz(br^bq))>>3)+bp
goto i
au:bs=4
W=V+w+bs
x=d+w+bs
goto L
M:cY=int32(*_u8(a,uint32(aE)))
cZ=int32(*_u8(a,uint32(y)))
bu=y+base.B2i32(cY==cZ)
goto N
O:aj=d+o
bv=l4-3
if uint32(bv)<=uint32(aj){goto av
}
bw= *_i32(a,uint32(j))
bx= *_i32(a,uint32(aj))
if bw!=bx{goto aw
}
by=4
bz=d+o
z=0
ax:bA=bz+by+z
if uint32(bv)<=uint32(bA){goto ay
}
bB=z+4
bC= *_i32(a,uint32(z+(j+by)))
bD= *_i32(a,uint32(bA))
if bC==bD{z=bB
goto ax
}
aG=int32(uint32(base.I32_ctz(bC^bD))>>3)+bB
n:bH=aG+o
goto P
aw:aG=int32(uint32(base.I32_ctz(bw^bx))>>3)
goto n
f:if uint32(B)<uint32(l4){goto az
}
bG=B
aA:aG=bG-aj
goto n
o:if uint32(l4-1)<=uint32(A){aF=X
B=A
goto f
}
c0=int32(*_u16(a,uint32(X)))
c1=int32(*_u16(a,uint32(A)))
if c0!=c1{aF=X
B=A
goto f
}
bF=2
aF=X+bF
B=A+bF
goto f
av:X=j
A=aj
goto o
ay:bE=4
X=j+z+bE
A=bz+z+bE
goto o
az:c2=int32(*_u8(a,uint32(aF)))
c3=int32(*_u8(a,uint32(B)))
bG=B+base.B2i32(c2==c3)
goto aA
an:c6=int32(*_u8(a,uint32(aH)))
c7=int32(*_u8(a,uint32(D)))
bJ=D+base.B2i32(c6==c7)
goto ao
R:aN=aK
goto S
T:aO=bP
goto U
aB:q=Q
r=au
s=R
t=av
goto b
W:g=al
goto X
p:if uint32(l4-bQ)<=uint32(O){aU=ac
P=O
goto q
}
dg=int32(*_u16(a,uint32(ac)))
dh=int32(*_u16(a,uint32(O)))
if dg!=dh{aU=ac
P=O
goto q
}
cv=2
aU=ac+cv
P=O+cv
q:if uint32(P)<uint32(l4){goto aC
}
cw=P
aD:c=cw-e+g
as=i
goto e
aE:c=int32(uint32(base.I32_ctz(bZ^bY))>>3)+g
as=i
goto e
Y:bX=b+i+g
if uint32(bT)<=uint32(e){goto aF
}
bY= *_i32(a,uint32(bX))
bZ= *_i32(a,uint32(e))
if bY!=bZ{goto aE
}
ap=0
aG:b0=ap+(bW+(i+bR))
aQ=ap+(g+(l3+bR))
if uint32(bT)<=uint32(aQ){ac=b0
O=aQ
goto p
}
b1=ap+4
b2= *_i32(a,uint32(b0))
b3= *_i32(a,uint32(aQ))
if b2==b3{ap=b1
goto aG
}
c=int32(uint32(base.I32_ctz(b2^b3))>>3)+b1+g
as=i
goto e
aF:ac=bX
O=e
goto p
aH:p=int32(uint32(base.I32_ctz(b6^b7))>>3)
goto k
Z:aq=b4
goto aa
ab:b6= *_i32(a,uint32(G))
b7= *_i32(a,uint32(e))
if b6!=b7{goto aH
}
b8=4
H=0
aI:b9=H+(e+b8)
if uint32(b5)<=uint32(b9){goto aJ
}
ca=H+4
cb= *_i32(a,uint32(H+(G+b8)))
cc= *_i32(a,uint32(b9))
if cb==cc{H=ca
goto aI
}
p=int32(uint32(base.I32_ctz(cc^cb))>>3)+ca
goto k
aJ:cd=4
aa=G+H+cd
I=e+H+cd
goto ac
ad:da=int32(*_u8(a,uint32(aR)))
db=int32(*_u8(a,uint32(J)))
cf=J+base.B2i32(da==db)
goto ae
af:ar=e+p
cg=l4-3
if uint32(cg)<=uint32(ar){goto aK
}
ch= *_i32(a,uint32(j))
ci= *_i32(a,uint32(ar))
if ch!=ci{goto aL
}
cj=4
ck=e+p
K=0
aM:cl=ck+cj+K
if uint32(cg)<=uint32(cl){goto aN
}
cm=K+4
cn= *_i32(a,uint32(K+(j+cj)))
co= *_i32(a,uint32(cl))
if cn==co{K=cm
goto aM
}
aT=int32(uint32(base.I32_ctz(cn^co))>>3)+cm
r:cs=aT+p
goto ag
aL:aT=int32(uint32(base.I32_ctz(ch^ci))>>3)
goto r
g:if uint32(N)<uint32(l4){goto aO
}
cr=N
aP:aT=cr-ar
goto r
s:if uint32(l4-1)<=uint32(L){aS=ab
N=L
goto g
}
dc=int32(*_u16(a,uint32(ab)))
dd=int32(*_u16(a,uint32(L)))
if dc!=dd{aS=ab
N=L
goto g
}
cq=2
aS=ab+cq
N=L+cq
goto g
aK:ab=j
L=ar
goto s
aN:cp=4
ab=j+K+cp
L=ck+K+cp
goto s
aO:de=int32(*_u8(a,uint32(aS)))
df=int32(*_u8(a,uint32(N)))
cr=N+base.B2i32(de==df)
goto aP
ah:cu=af
goto ai
aC:di=int32(*_u8(a,uint32(aU)))
dj=int32(*_u8(a,uint32(P)))
cw=P+base.B2i32(di==dj)
goto aD
aj:cx=l0+am<<3
*_i32(a,uint32(cx)+4)=c
*_i32(a,uint32(cx))=f+bS-b
if uint32(ao-b)<uint32(c){goto aQ
}
at=ao
aR:aV=am+1
if 4096<uint32(c){q=aV
r=E
s=at
t=F
goto b
}
if c+l3==l4{q=aV
r=E
s=at
t=F
goto b
}
Q=aV
R=at
cy=c
goto ak
aQ:at=c+b
goto aR
t:cD=bV-1
if cD==0{q=Q
r=au
s=R
t=av
goto b
}
cE= *_i32(a,uint32(cB))
if uint32(aN)<=uint32(cE){al=cA
b=cE
am=Q
E=au
an=cC
ao=R
F=av
aP=cy
bV=cD
goto V
}
goto aB
aS:cz=aW+4
cA=c
cB=cz
au=E
cC=an
av=cz
goto t
al: *_i32(a,uint32(F))=b
if uint32(aO)<uint32(b){goto aS
}
q=Q
r=E
s=R
t=ad+12
goto b
am:cA=al
cB=aW
au=aW
cC=c
av=F
goto t
}
func Fn15019(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,J,K,L,p,d,q,r,b,s,N,O,e,j,P int32
var aZ,Q,k,a0,R,S,t,T,U,a1,V,a2,a3,W,X,a4 int32
var u,Y,c,a5,Z,aa,ab,v,ac,ad,a6,ae,a7,a8,af,ag int32
var a9,w,l,ah,ba,ai,x,y,aj,ak,bb,al,bc,bd,am,an int32
var f,z,A,ao,ap,aq,be,ar,bf,bg,as,bh,bi,at,au,B int32
var C,av,aw,bj,ax,bk,bl,ay,az,g,D,E,aA,aB,aC,bm int32
var aD,bn,bo,aE,bp,bq,aF,F,G,aG,aH,br,aI,bs,bt,aJ int32
var aK,h,H,I,aL,aM,aN,bu,aO,bv,bw,aP,bx,by,i,aQ int32
var bz,aR,aS,aT,aU,aV,aW,aX,aY int32
_=bz
n=0
if n<=l2{goto c
}
d:return
c:o=int32(*_u16(a,uint32(l1)+2))
if o!=0{goto e
}
J=3
f:if o!=0{goto g
}
K=138
h:L=l0+2684
p=K
d=n
q=J
r= -1
b=o
s=n
i:N=1
O=s+N
e=int32(*_u16(a,uint32(l1+O<<2)+2))
j=d+N
if p<=j{goto b
}
if b!=e{goto b
}
aV=p
aW=j
aX=q
aY=r
j:if l2!=s{p=aV
d=aW
q=aX
r=aY
b=e
s=O
goto i
}
goto d
e:J=4
goto f
g:K=7
goto h
b:if j<q{goto k
}
c= *_i32(a,uint32(l0)+uint32(_consts[80]))
if b!=0{goto l
}
at=int32(*_u16(a,uint32(l0)+uint32(_consts[81])))
if d<=9{goto m
}
aF=int32(*_u16(a,uint32(l0)+2756))
F=int32(int64(at)|int64(aF<<(uint(c)%32)))
G=int32(*_u16(a,uint32(l0)+2758))
if 16-G<c{goto n
}
h=G+c
H=F
o: *_i32(a,uint32(l0)+uint32(_consts[80]))=h
I=d+65526
if 10<=h{goto p
}
by=int32(int64(H)|int64(I<<(uint(h)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(by)
i=h+7
a: *_i32(a,uint32(l0)+uint32(_consts[80]))=i
q:aQ=0
if e==aQ{goto r
}
bz=base.B2i32(b==e)
if b==e{goto s
}
aR=7
t:if b==e{goto u
}
aS=4
v:aT=aR
aU=aS
w:aV=aT
aW=aQ
aX=aU
aY=b
goto j
k:P=L+b<<2
aZ= *_i32(a,uint32(l0)+uint32(_consts[80]))
Q=j
k=aZ
x:a0=int32(*_u16(a,uint32(l0)+uint32(_consts[81])))
R=int32(*_u16(a,uint32(P)))
S=int32(int64(a0)|int64(R<<(uint(k)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(S)
t=int32(*_u16(a,uint32(P)+2))
if 16-t<k{goto y
}
u=k+t
z: *_i32(a,uint32(l0)+uint32(_consts[80]))=u
Y=Q-1
if Y!=0{Q=Y
k=u
goto x
}
goto q
y:T= *_i32(a,uint32(l0)+20)
U=1
*_i32(a,uint32(l0)+20)=T+U
a1= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(T+a1))=uint8(S)
V= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=V+U
a2= *_i32(a,uint32(l0)+8)
a3=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(V+a2))=uint8(a3)
W=16
X= *_i32(a,uint32(l0)+uint32(_consts[80]))
a4=int32(uint32(R)>>(uint(W-X)%32))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(a4)
u=X+t-W
goto z
l:if r==b{goto A
}
a5=int32(*_u16(a,uint32(l0)+uint32(_consts[81])))
Z=L+b<<2
aa=int32(*_u16(a,uint32(Z)))
ab=int32(int64(a5)|int64(aa<<(uint(c)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(ab)
v=int32(*_u16(a,uint32(Z)+2))
if 16-v<c{goto B
}
w=v+c
C: *_i32(a,uint32(l0)+uint32(_consts[80]))=w
l=w
ah=d
D:ba=int32(*_u16(a,uint32(l0)+uint32(_consts[81])))
ai=int32(*_u16(a,uint32(l0)+2748))
x=int32(int64(ba)|int64(ai<<(uint(l)%32)))
y=int32(*_u16(a,uint32(l0)+2750))
if 16-y<l{goto E
}
f=y+l
z=x
F: *_i32(a,uint32(l0)+uint32(_consts[80]))=f
A=ah+65533
if 15<=f{goto G
}
bi=int32(int64(z)|int64(A<<(uint(f)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(bi)
i=f+2
goto a
A:l=c
ah=j
goto D
B:ac= *_i32(a,uint32(l0)+20)
ad=1
*_i32(a,uint32(l0)+20)=ac+ad
a6= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ac+a6))=uint8(ab)
ae= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ae+ad
a7= *_i32(a,uint32(l0)+8)
a8=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(ae+a7))=uint8(a8)
af=16
ag= *_i32(a,uint32(l0)+uint32(_consts[80]))
a9=int32(uint32(aa)>>(uint(af-ag)%32))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(a9)
w=v+ag-af
goto C
E: *_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(x)
aj= *_i32(a,uint32(l0)+20)
ak=1
*_i32(a,uint32(l0)+20)=aj+ak
bb= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aj+bb))=uint8(x)
al= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=al+ak
bc= *_i32(a,uint32(l0)+8)
bd=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(al+bc))=uint8(bd)
am= *_i32(a,uint32(l0)+uint32(_consts[80]))
an=16
f=y+am-an
z=int32(uint32(ai)>>(uint(an-am)%32))
goto F
G:ao=int32(int64(z)|int64(A<<(uint(f)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(ao)
ap= *_i32(a,uint32(l0)+20)
aq=1
*_i32(a,uint32(l0)+20)=ap+aq
be= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ap+be))=uint8(ao)
ar= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ar+aq
bf= *_i32(a,uint32(l0)+8)
bg=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(ar+bf))=uint8(bg)
as= *_i32(a,uint32(l0)+uint32(_consts[80]))
bh=int32(uint32(A&65535)>>(uint(16-as)%32))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(bh)
i=as-14
goto a
m:au=int32(*_u16(a,uint32(l0)+2752))
B=int32(int64(at)|int64(au<<(uint(c)%32)))
C=int32(*_u16(a,uint32(l0)+2754))
if 16-C<c{goto H
}
g=C+c
D=B
I: *_i32(a,uint32(l0)+uint32(_consts[80]))=g
E=d+65534
if 14<=g{goto J
}
bq=int32(int64(D)|int64(E<<(uint(g)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(bq)
i=g+3
goto a
H: *_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(B)
av= *_i32(a,uint32(l0)+20)
aw=1
*_i32(a,uint32(l0)+20)=av+aw
bj= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(av+bj))=uint8(B)
ax= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ax+aw
bk= *_i32(a,uint32(l0)+8)
bl=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(ax+bk))=uint8(bl)
ay= *_i32(a,uint32(l0)+uint32(_consts[80]))
az=16
g=C+ay-az
D=int32(uint32(au)>>(uint(az-ay)%32))
goto I
J:aA=int32(int64(D)|int64(E<<(uint(g)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(aA)
aB= *_i32(a,uint32(l0)+20)
aC=1
*_i32(a,uint32(l0)+20)=aB+aC
bm= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aB+bm))=uint8(aA)
aD= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aD+aC
bn= *_i32(a,uint32(l0)+8)
bo=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(aD+bn))=uint8(bo)
aE= *_i32(a,uint32(l0)+uint32(_consts[80]))
bp=int32(uint32(E&65535)>>(uint(16-aE)%32))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(bp)
i=aE-13
goto a
n: *_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(F)
aG= *_i32(a,uint32(l0)+20)
aH=1
*_i32(a,uint32(l0)+20)=aG+aH
br= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aG+br))=uint8(F)
aI= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aI+aH
bs= *_i32(a,uint32(l0)+8)
bt=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(aI+bs))=uint8(bt)
aJ= *_i32(a,uint32(l0)+uint32(_consts[80]))
aK=16
h=G+aJ-aK
H=int32(uint32(aF)>>(uint(aK-aJ)%32))
goto o
p:aL=int32(int64(H)|int64(I<<(uint(h)%32)))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(aL)
aM= *_i32(a,uint32(l0)+20)
aN=1
*_i32(a,uint32(l0)+20)=aM+aN
bu= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aM+bu))=uint8(aL)
aO= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aO+aN
bv= *_i32(a,uint32(l0)+8)
bw=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(aO+bv))=uint8(bw)
aP= *_i32(a,uint32(l0)+uint32(_consts[80]))
bx=int32(uint32(I&65535)>>(uint(16-aP)%32))
*_u16(a,uint32(l0)+uint32(_consts[81]))=uint16(bx)
i=aP-9
goto a
r:aT=138
aU=3
goto w
s:aR=6
goto t
u:aS=3
goto v
}
func Fn15890(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,aK,aL,aM,l,aN,aO,S,aP,n,T,aQ,d,aR,aS,U int32
var V,W,aT,aU,aV,aW,X,aX,Y,Z,aY,o,aa,ab,ac,ad int32
var aZ,a0,a1,a2,a3,ae,a4,a5,a6,a7,a8,a9,ba,bb,z,bc int32
var bd,af,k,be,ag,bf,bg,ah,bh,p,bi,b,bj,q,bk,bl int32
var bm,bn,r,bo,ai,bp,A,s,bq,B,br,bs,C,aj,bt,ak int32
var al,am,an,ao,ap,h,bu,bv,t,bw,aq,bx,by,ar,bz,bA int32
var bB,bC,u,bD,j,D,bE,bF,E,bG,as,bH,bI,bJ,F,at int32
var bK,bL,bM,bN,au,av,bO,aw,ax,bP,G,ay,H,I,az,bQ int32
var aA,v,J,aB,K,L,aC,bR,aD,w,N,aE,O,P,aF,bS int32
var aG,x,bT,bU,Q,bV,bW,R,aH,bX,bY,y,aI,aJ,bZ,b0 int32
var b1,i,e,g,b2,c,b3 int32
f=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto r
}
aM=m.G0
m.G0=aM-32
l= -1
if l0==0{i=l
goto c
}
if l1==0{i=l
goto c
}
aN= *_i32(a,uint32(l0))
switch aN-1000{case 0,1,2,3,7:goto s
case 4:as=34
goto k
case 5,9,10,11:goto t
case 6:goto u
case 8:goto v
default:e=f
g=l2
}
d:if l2!=0{goto w
}
if g==0{goto x
}
Fn15885(m,g)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
c=e
b:b3=m.G0
m.G0=b3+32
return c
r:base.Wasm_trap_unreachable()
for{}
c:c=i
goto b
l:aI=1717
aJ=0
Fn15893(m,d,aI,ab,l0,9568532,aa,y,aJ,aJ)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if y==0{i=aI
goto c
}
b0= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[b0].(func(*base.Module,int32))(m,y)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
c=1717
goto b
m:bX=Fn15592(m,aH,9542285)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
y=bX
goto l
e: *_i32(a,uint32(l0)+28)=R
e=f
g=l2
goto d
n:i= -1
goto c
y:Fn15885(m,d)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto n
v:G= *_i32(a,uint32(l0)+8)
ay=8873963
if G==ay{goto z
}
if G==0{goto A
}
H=G
I=ay
B:az=int32(*_u8(a,uint32(H)))
bQ=int32(*_u8(a,uint32(I)))
if az!=bQ{goto C
}
aA=1
if az!=0{H=H+aA
I=I+aA
goto B
}
v=1
f:if v!=0{goto D
}
J= *_i32(a,uint32(l0)+8)
aB=8995438
if J==aB{goto E
}
if J==0{goto F
}
K=J
L=aB
G:aC=int32(*_u8(a,uint32(K)))
bR=int32(*_u8(a,uint32(L)))
if aC!=bR{goto H
}
aD=1
if aC!=0{K=K+aD
L=L+aD
goto G
}
w=1
g:if w!=0{goto I
}
N= *_i32(a,uint32(l0)+8)
aE=8902272
if N==aE{goto J
}
if N==0{goto K
}
O=N
P=aE
L:aF=int32(*_u8(a,uint32(O)))
bS=int32(*_u8(a,uint32(P)))
if aF!=bS{goto M
}
aG=1
if aF!=0{O=O+aG
P=P+aG
goto L
}
x=1
h:if x!=0{goto N
}
if l2==0{goto O
}
bT= *_i32(a,uint32(l0)+20)
bU= *_i32(a,uint32(l0)+8)
Q=0
Fn15893(m,l2,1717,bT,l1,9019376,bU,Q,Q,Q)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
c=1717
goto b
k:bH=Fn16054(m,as)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l0)+8)
F=0
at=Fn16063(m,bH,bJ,l0+32,F,F,1,F)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if at==0{e=f
g=l2
goto d
}
if at<0{goto P
}
if l2==0{goto Q
}
bM= *_i32(a,uint32(l0)+20)
bN= *_i32(a,uint32(l0)+8)
au= *_i32(a,uint32(l0))
av=au-1000
if uint32(av)<=11{goto R
}
aw=8650182
S:if au==1004{goto T
}
ax=8669007
U:Fn15893(m,l2,1717,bM,l1,9570211,bN,aw,ax,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c=1717
goto b
t:as=33
goto k
u:ah= *_i32(a,uint32(l0)+8)
bh=m.G0
p=bh-16
m.G0=p
if ah==0{j=f
goto i
}
bi= *(*int32)(unsafe.Add(a,_consts[84]))
b=m.T0[bi].(func(*base.Module,int32)int32)(m,88)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if b==0{j=f
goto i
}
base.MemoryFill(m,b,int32(0),int32(88))
q=Fn15578(m,ah)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b))=q
if q==0{goto V
}
bn=Fn37997(m,q)
a=m.M
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b)+8)=bn
*_i64(a,uint32(b)+72)=4294967295
*_i64(a,uint32(b)+12)=0
r=Fn15747(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+28)=r
if r==0{u=f
goto j
}
ai=0
*_i32(a,uint32(b)+24)=ai
*_i32(a,uint32(b)+20)=r
Fn15748(m,b,ai)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
A= *_i32(a,uint32(b)+28)
*_i32(a,uint32(A))=2
s= *_i32(a,uint32(b)+4)
bq=int32(*_u8(a,uint32(s)))
if bq==124{goto W
}
*_i32(a,uint32(b)+24)=A
bt=int32(*_u8(a,uint32(s)))
ak=s
al=bt
X:if al==0{goto o
}
am=ak
Y:an=1450
*_i32(a,uint32(b)+12)=an
ao= *_i32(a,uint32(b))
ap=8554134
*_i32(a,uint32(p))=ap
h=0
bu=Fn15158(m,h,h,h,h,h,14,an,3,h,ap,ao,h,am-ao,9740734,p)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if 0<=bu{goto o
}
*_i32(a,uint32(b)+12)=2
t=0
Fn15147(m,t,t,t,14,t)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
o:aq=0
bx= *_i32(a,uint32(b)+12)
if bx!=0{u=aq
goto j
}
by= *_i32(a,uint32(b)+20)
*_i32(a,uint32(by))=1
ar= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=ar
*_i32(a,uint32(ar))=2
Fn15749(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+12)
if bA!=0{u=aq
goto j
}
bB=Fn15750(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
u=bB
j:Fn15751(m,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j=u
i:m.G0=p+16
*_i32(a,uint32(l0)+36)=j
if j!=0{goto Z
}
D=1756
aa:if l2==0{e=D
g=l2
goto d
}
if j!=0{e=D
g=l2
goto d
}
bE= *_i32(a,uint32(l0)+20)
bF= *_i32(a,uint32(l0)+8)
E=0
Fn15893(m,l2,1756,bE,l1,8738174,bF,E,E,E)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=1756
goto b
s:aO= *_i32(a,uint32(l1))
if aO==1{n=l1
goto p
}
S= *_i32(a,uint32(l1)+64)
if S!=0{n=S
goto p
}
Fn15891(m,l2,8516112,8920590)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c= -1
goto b
p:if l2==0{goto ab
}
d=l2
ac:aR= *_i32(a,uint32(l0)+20)
aS= *_i32(a,uint32(l0)+8)
U=l0+32
V=1
W=Fn15892(m,d,aR,n,aS,U,V,V,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if W!=0{goto ad
}
if l2==0{e=f
g=d
goto d
}
a7= *_i32(a,uint32(U))
if a7!=0{e=f
g=d
goto d
}
a8=Fn15578(m,9716496)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn15592(m,a8,9027271)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
z=Fn15592(m,ba,9822789)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(d))
switch bd-1{case 0:goto ae
case 1:af=1818
goto q
default:}
af:ag=0
if z==ag{i=ag
goto c
}
bf= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bf].(func(*base.Module,int32))(m,z)
a=m.M
bg=m.ExcPending
if bg==0{c=0
goto b
}
a:return 0
ab:T=Fn15884(m,9511338)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if T==0{i=l
goto c
}
d=T
goto ac
ad:if W<0{goto ag
}
if l2==0{goto ah
}
o= *_i32(a,uint32(n)+8)
aa= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(l0)+20)
ac= *_i32(a,uint32(n)+112)
if ac==0{goto ai
}
a0=Fn15578(m,8391101)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn15592(m,a0,ac)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ae=Fn15592(m,a2,8390771)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if o==0{aH=ae
goto m
}
a5=Fn15592(m,ae,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
y=a5
goto l
ag:if l2==0{goto y
}
aU= *_i32(a,uint32(l0)+20)
aV= *_i32(a,uint32(l0)+8)
aW= *_i32(a,uint32(l0))
X=aW-1000
if uint32(X)<=11{goto aj
}
Y=8650182
ak:Z=0
Fn15893(m,d,3069,aU,0,8920678,aV,Y,Z,Z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto n
aj:aX= *_i32(a,uint32(X<<2)+uint32(_consts[85]))
Y=aX
goto ak
ah:e=1717
g=d
goto d
ai:if o==0{goto al
}
ad=0
Fn15893(m,d,1717,ab,l0,9568532,aa,o,ad,ad)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=1717
goto b
al:aH=0
goto m
q:k=0
Fn15894(m,d,2,af,k,k,z,8516112,k,k,k)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto af
ae:af=3069
goto q
V:bl= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bl].(func(*base.Module,int32))(m,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
j=f
goto i
W:B=s
am:br= *_i32(a,uint32(b)+12)
if br!=0{am=B
goto Y
}
*_i32(a,uint32(b)+28)=r
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+4)=B+1
Fn15748(m,b,A)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
C= *_i32(a,uint32(b)+4)
aj=int32(*_u8(a,uint32(C)))
if aj==124{B=C
goto am
}
ak=C
al=aj
goto X
Z:D=0
goto aa
P:if l2==0{i=l
goto c
}
Fn15891(m,l2,8516112,8881566)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
c= -1
goto b
Q:c=1717
goto b
R:bO= *_i32(a,uint32(av<<2)+uint32(_consts[85]))
aw=bO
goto S
T:ax=8668953
goto U
z:v=1
goto f
A:v=0
goto f
C:v=0
goto f
D:R=1
goto e
E:w=1
goto g
F:w=0
goto g
H:w=0
goto g
I:R=2
goto e
J:x=1
goto h
K:x=0
goto h
M:x=0
goto h
N:R=3
goto e
O:c=1717
goto b
w:c=e
goto b
x:c=e
goto b
}
func Fn16690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32)int32{a:=m.M
var ae,e,f,af,c,ag,ah,ai,aj,C,ak,al,am,an,h,ao int32
var D,ap,aq,ar,n,as,at,E,au,av,F,aw,ax,ay,az,i int32
var aA,j,g,aB,aC,aD,aE,aF,aG,aH,aI,aJ,G,aK,aL,aM int32
var aN,o,aO,H,k,p,l,I,aP,J,q,u,aQ,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,a0,K,a1,a2,r,a3,L,a4,a5,a6 int32
var a7,a8,a9,N,ba,bb,O,P,bc,bd,be,bf,bg,bh,bi,bj int32
var Q,bk,bl,bm,bn,R,bo,bp,bq,br,bs,S,bt,bu,T,bv int32
var bw,bx,by,U,bz,bA,V,bB,bC,b,W,bD,X,bE,Y,bF int32
var s,t,bG,v,bH,bI,bJ,bK,bL,w,bM,Z,x,y,bN,z int32
var bO,aa,A,bP,bQ,bR,bS,ab,B,d int32
var ac,bT,bU,bV,bW,ad,bX,bY int64
_=aL
ae=m.G0
e=ae-80
m.G0=e
f= -2
if l1!=3{d=f
goto b
}
af= *_i32(a,uint32(l0)+20)
c=Fn18029(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+2476)=c
if c==0{goto m
}
C=Fn17984(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+2488)=C
if C==0{goto n
}
if l12==0{goto h
}
if l12==0{goto i
}
h=Fn18827(m,24,9133796,25)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if h==0{goto i
}
*_i32(a,uint32(h))=l12
D= *_i32(a,uint32(l12)+8)
if D==0{n=h
goto j
}
ap=m.T0[D].(func(*base.Module,int32)int32)(m,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{n=h
goto j
}
Fn18829(m,h,9133796,29)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i:n=0
j: *_i32(a,uint32(l0)+2492)=n
if n!=0{goto h
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9129159,53,8891659)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
E=0
Fn17930(m,20,142,E,E)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=f
b:m.G0=e+80
return d
a:return 0
m:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9129159,38,8891659)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn16699(m,l0,80,524294)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=f
goto b
n:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9129159,46,8891659)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=f
goto b
h:if l8==0{goto o
}
av= *_i32(a,uint32(l8)+16)
F=av
p:if F&2097152==0{goto q
}
r:r=base.B2i32(af==1)
if l8==0{goto s
}
a3= *_i32(a,uint32(l8)+16)
L=a3&983047
t:if L==6{goto u
}
if l8==0{goto v
}
bb= *_i32(a,uint32(l8)+16)
O=bb&983047
w:if O==7{goto x
}
bp=Fn18031(m,c,l8,l2,l4,r)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{goto d
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9129159,125,8891659)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
S=0
Fn17930(m,20,786691,S,S)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
d=f
goto b
o:F=0
goto p
q:if l10==855{goto y
}
i=0
aA=m.G0
j=aA-16
m.G0=j
*_i32(a,uint32(j)+12)=i
g=Fn18626(m,l10)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if g!=0{goto z
}
H=i
A:m.G0=j+16
k=H
B:p= *_i32(a,uint32(l0)+4)
if p!=0{goto C
}
q=e+32
D:u=e+12
*_i32(a,uint32(u)+16)=0
ac=0
*_i64(a,uint32(u)+8)=ac
*_i64(a,uint32(u))=ac
aQ= *_i32(a,uint32(e)+28)
*_i32(a,uint32(q)+16)=aQ
bT= *_i64(a,uint32(e)+20)
*_i64(a,uint32(q)+8)=bT
bU= *_i64(a,uint32(e)+12)
*_i64(a,uint32(q))=bU
if k!=0{goto E
}
F:Fn18570(m,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9129159,94,8891659)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
K=0
Fn17930(m,20,786691,K,K)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=f
goto b
y:aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(l0)+4)
ay=Fn18572(m,aw,ax,l6,l7)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
k=ay
goto B
z:aC=Fn18610(m,g,4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<=0{o=i
goto e
}
aE= *_i32(a,uint32(g)+20)
aF=Fn18640(m,g,base.B2i32(aE==0),8438167,4,6,l6,l7)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<=0{o=i
goto e
}
aH= *_i32(a,uint32(g))
if aH!=4{goto G
}
aL=Fn18612(m,g,j+12)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(j)+12)
o=aN
e:Fn18622(m,g)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
H=o
goto A
G:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9126013,212,8764677)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
G=0
Fn17930(m,6,151,G,G)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
o=i
goto e
C:l=e+32
I=0
if p==I{J=I
goto H
}
aP=Fn37997(m,p)
a=m.M
J=aP
H: *_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=J
*_i32(a,uint32(l)+8)=p
*_i32(a,uint32(l)+4)=4
*_i32(a,uint32(l))=8594220
q=e+52
goto D
I:Fn18570(m,k)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto r
E:aR= *_i32(a,uint32(l0)+2488)
aS=Fn18080(m,l11)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(l0)+4)
aW=Fn18447(m,aR,0,aS,aU,aV,k,e+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<aW{goto I
}
goto F
d:if l8==0{goto J
}
bu= *_i32(a,uint32(l8)+16)
T=bu
K:if l7==0{goto f
}
if T&2097152==0{goto f
}
bv=Fn18045(m,c,23,l7,l6)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if 0<bv{goto f
}
Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9129159,135,8891659)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
U=0
Fn17930(m,20,786691,U,U)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d=f
goto b
s:L=0
goto t
u:a4=Fn18031(m,c,l8,l2,0,r)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto L
}
M:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9129159,105,8891659)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
N=0
Fn17930(m,20,786691,N,N)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
d=f
goto b
L:a6=Fn18045(m,c,18,l5,l4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if 0<a6{goto d
}
goto M
v:O=0
goto w
x:P=0
bc=Fn18031(m,c,l8,P,P,r)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto c
}
be=Fn18045(m,c,9,12,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto c
}
bg=Fn18045(m,c,17,l9,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg<=0{goto c
}
bi=Fn18045(m,c,18,l5,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<=0{goto c
}
Q=0
bk=Fn18031(m,c,Q,l2,Q,r)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto d
}
c:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9129159,120,8891659)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
R=0
Fn17930(m,20,786691,R,R)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d=f
goto b
J:T=0
goto K
f:if c==0{goto N
}
bA= *_i32(a,uint32(c))
V=bA
O:bB= *_i32(a,uint32(V)+36)
if bB!=0{goto P
}
Q:x=1
y= *_i32(a,uint32(l0)+12)
if uint32(y-770)<2{goto k
}
switch y-65277{case 0,2:goto k
case 1:d=x
goto b
default:}
if y!=256{d=x
goto b
}
k:if c==0{goto R
}
bN= *_i32(a,uint32(c))
z=bN
S:if z==0{goto T
}
bO= *_i32(a,uint32(z)+16)
aa=bO&983047
U:switch aa-2{case 0:goto V
default:case 4,5:B=8
goto l
}
B=0
l: *_i32(a,uint32(l0)+2484)=B
d=x
goto b
N:V=0
goto O
P:bC=m.G0
b=bC-96
m.G0=b
W=0
*_i32(a,uint32(b)+28)=W
if l8==W{goto W
}
bD= *_i32(a,uint32(l8)+16)
X=bD
X:if X&2097152!=0{goto g
}
bE= *_i32(a,uint32(l0)+2584)
if bE!=0{goto g
}
Y=Fn18082(m,l11)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if Y<=0{goto g
}
*_i32(a,uint32(b)+28)=Y
g:s=b+32
*_i64(a,uint32(s)+12)= -4294967292
*_i32(a,uint32(s)+8)=l0+12
*_i32(a,uint32(s)+4)=1
*_i32(a,uint32(s))=8740806
t=b+8
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=b+28
*_i32(a,uint32(t)+4)=2
*_i32(a,uint32(t))=8870686
bG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=bG
bV= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=bV
bW= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=bW
v=b+8
*_i32(a,uint32(v)+16)=0
ad=0
*_i64(a,uint32(v)+8)=ad
*_i64(a,uint32(v))=ad
bH= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=bH
bX= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=bX
bY= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=bY
bI=Fn18034(m,c,b+32)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto Y
}
Z=1
Z:m.G0=b+96
if Z==0{d=f
goto b
}
goto Q
W:X=0
goto X
Y:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9125522,86,8552040)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
w=0
Fn17930(m,20,786691,w,w)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Z=w
goto Z
V:A=Fn18070(m,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if A<0{goto aa
}
if 2<=uint32(A){goto ab
}
ab=0
ac:B=ab
goto l
R:z=0
goto S
T:aa=0
goto U
aa:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9129159,153,8891659)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn16699(m,l0,80,274)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
d= -2
goto b
ab:ab=A
goto ac
}
func Fn16694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Y,b,Z,aa,ab,d,g,e,ac,ad,ae,af,ag,u,ah,ai int32
var aj,v,ak,al,w,am,an,ao,ap,f,x,y,aq,ar,as,l int32
var at,au,av,z,aw,ax,ay,A,az,aA,aB,B,aC,aD,aE,C int32
var aF,aG,aH,D,aI,aJ,aK,E,aL,aM,aN,F,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,G,a3,H,a4,a5 int32
var a6,a7,a8,a9,ba,I,h,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,bs,p,i,bt,bu,j,J,n int32
var K,L,bv,N,bw,O,bx,by,q,r,s,P,bz,bA,Q,R int32
var S,bB,bC,o,bD,bE,bF,k,bG,T,U,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,V,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,t,W,X,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,c int32
var cg,ch int64
Y=m.G0
b=Y-128
m.G0=b
if l2!=1{goto i
}
d= *_i32(a,uint32(l0)+2600)
g= *_i32(a,uint32(l0)+2596)
e= *_i32(a,uint32(l0)+2476)
if e!=0{goto e
}
ac= *_i32(a,uint32(l0)+2480)
if ac!=0{goto e
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9129127,116,8667183)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=0
b:m.G0=b+128
return c
i:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9129127,107,8667183)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
ab=m.ExcPending
if ab==0{c=0
goto b
}
a:return 0
e:ag= *_i32(a,uint32(l1)+4)
if ag==21{goto j
}
v= *_i32(a,uint32(l0)+2480)
if v!=0{goto k
}
w=Fn18070(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=w{f=w
goto f
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9129127,140,8667183)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=0
goto b
g:c=1
goto b
j:u= *_i32(a,uint32(l1)+8)
if u!=0{goto l
}
m:aj= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+24)=aj
goto g
l:ah= *_i32(a,uint32(l1)+20)
ai= *_i32(a,uint32(l1)+24)
base.MemoryCopy(m,ah,ai,u)
goto m
f:if l3==0{goto n
}
o:if uint32(f)<=7{goto p
}
l=f-8
if l!=0{goto q
}
r:at=int32(*_u8(a,uint32(l0)+2452))
au=int32(*_u8(a,uint32(g+l)))
av=at^au
*_u8(a,uint32(l+d))=uint8(av)
z=f-7
aw=int32(*_u8(a,uint32(l0)+2453))
ax=int32(*_u8(a,uint32(g+z)))
ay=aw^ax
*_u8(a,uint32(d+z))=uint8(ay)
A=f-6
az=int32(*_u8(a,uint32(l0)+2454))
aA=int32(*_u8(a,uint32(g+A)))
aB=az^aA
*_u8(a,uint32(d+A))=uint8(aB)
B=f-5
aC=int32(*_u8(a,uint32(l0)+2455))
aD=int32(*_u8(a,uint32(g+B)))
aE=aC^aD
*_u8(a,uint32(d+B))=uint8(aE)
C=f-4
aF=int32(*_u8(a,uint32(l0)+2456))
aG=int32(*_u8(a,uint32(g+C)))
aH=aF^aG
*_u8(a,uint32(d+C))=uint8(aH)
D=f-3
aI=int32(*_u8(a,uint32(l0)+2457))
aJ=int32(*_u8(a,uint32(g+D)))
aK=aI^aJ
*_u8(a,uint32(d+D))=uint8(aK)
E=f-2
aL=int32(*_u8(a,uint32(l0)+2458))
aM=int32(*_u8(a,uint32(g+E)))
aN=aL^aM
*_u8(a,uint32(d+E))=uint8(aN)
F=f-1
aO=int32(*_u8(a,uint32(l0)+2459))
aP=int32(*_u8(a,uint32(g+F)))
aQ=aO^aP
*_u8(a,uint32(d+F))=uint8(aQ)
aR=Fn16736(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto s
}
aT=Fn18862(m,b+12,b+123,5)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto c
}
cg=int64(*_i32(a,uint32(l1)+4))
aV=Fn18870(m,b+12,cg,1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto c
}
ch=int64(*_i32(a,uint32(l1)))
aX=Fn18870(m,b+12,ch,2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto c
}
aZ= *_i32(a,uint32(l0)+2612)
a0= *_i32(a,uint32(l1)+8)
a1=Fn18870(m,b+12,base.I64_extend_i32_u(aZ+a0),2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto c
}
G=b+44
if G==0{goto t
}
a3= *_i32(a,uint32(b+12)+12)
*_i32(a,uint32(G))=a3
H=1
u:if H==0{goto c
}
a4= *_i32(a,uint32(b)+44)
if a4!=5{goto c
}
a5=Fn18868(m,b+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto v
}
c:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9129127,180,8667183)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn18876(m,b+12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=0
goto b
k:ak=Fn18461(m,v)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=ak
goto f
n:x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l0)+2612)
if!(uint32(x)<uint32(y+1)){*_i32(a,uint32(l1)+8)=x-y
goto o
}
c=0
goto b
p:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9129127,159,8667183)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=0
goto b
q:base.MemoryCopy(m,d,g,l)
goto r
s:c=0
goto b
v:I= *_i32(a,uint32(l0)+2480)
if I!=0{goto w
}
if e==0{goto x
}
bC= *_i32(a,uint32(e))
o=bC
y:if o==0{goto z
}
k=0
if o==k{goto A
}
bG= *_i32(a,uint32(o)+16)
T=bG&983047
B:U=0
bH=Fn18031(m,e,U,U,d,l3)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if 0<bH{goto C
}
D:Fn17928(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17929(m,9129127,220,8667183)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
c=k
goto b
t:H=0
goto u
w:h=Fn18460(m,I)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if h==0{goto d
}
bc=Fn18463(m,h,d,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto d
}
be=Fn18463(m,h,b+123,5)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto d
}
bg= *_i32(a,uint32(l1)+24)
bh= *_i32(a,uint32(l1)+8)
bi=Fn18463(m,h,bg,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto d
}
bk= *_i32(a,uint32(l0)+2612)
bl=Fn18464(m,h,b+48,b+40,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto E
}
d:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9129127,193,8667183)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn18459(m,h)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=0
goto b
E:br= *_i32(a,uint32(l1)+20)
bs= *_i32(a,uint32(l1)+8)
p=br+bs
i= *_i32(a,uint32(l0)+2612)
if l3!=0{goto F
}
j=0
J=b+48
if i==j{goto G
}
if i!=1{goto H
}
s=j
P=j
I:bz=int32(*_u8(a,uint32(J+s)))
bA=int32(*_u8(a,uint32(p+s)))
Q=P|(bz^bA)
J:R=Q
K:if R!=0{S=j
goto L
}
M:S=1
L:Fn18459(m,h)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c=S
goto b
F:if i!=0{goto N
}
O:bt= *_i32(a,uint32(l1)+8)
bu= *_i32(a,uint32(l0)+2612)
*_i32(a,uint32(l1)+8)=bt+bu
goto M
N:base.MemoryCopy(m,p,b+48,i)
goto O
G:R=0
goto K
H:n=j
K=j
P:L=J+n
bv=int32(*_u8(a,uint32(L)))
N=p+n
bw=int32(*_u8(a,uint32(N)))
O=1
bx=int32(*_u8(a,uint32(L+O)))
by=int32(*_u8(a,uint32(N+O)))
q=K|(bv^bw)|(bx^by)
r=n+2
if i&-2!=r{n=r
K=q
goto P
}
if i&1==0{Q=q
goto J
}
s=r
P=q
goto I
x:o=0
goto y
z:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9129127,213,8667183)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
c=0
goto b
A:T=0
goto B
h:if T==7{goto Q
}
R:bU=Fn18035(m,e,0,b+48,b+123,5)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU<=0{c=k
goto b
}
bW= *_i32(a,uint32(l1)+20)
bX= *_i32(a,uint32(l1)+24)
bY= *_i32(a,uint32(l1)+8)
bZ=Fn18035(m,e,bW,b+48,bX,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ<=0{c=k
goto b
}
b1= *_i32(a,uint32(l1)+20)
b2= *_i32(a,uint32(b)+48)
b3=Fn18038(m,e,b1+b2,b+40)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3<=0{c=k
goto b
}
b5= *_i32(a,uint32(b)+40)
b6= *_i32(a,uint32(b)+48)
t=b5+b6
W= *_i32(a,uint32(l1)+8)
X=base.B2i32(t==W)
if l3==0{c=X
goto b
}
if W!=t{c=X
goto b
}
b7= *_i32(a,uint32(l0)+2612)
b8= *_i32(a,uint32(l1)+20)
b9=Fn18045(m,e,16,b7,b8+t)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9<=0{goto S
}
ce= *_i32(a,uint32(l1)+8)
cf= *_i32(a,uint32(l0)+2612)
*_i32(a,uint32(l1)+8)=ce+cf
goto g
C:if l3!=0{goto h
}
bJ= *_i32(a,uint32(l0)+2612)
bK= *_i32(a,uint32(l1)+20)
bL= *_i32(a,uint32(l1)+8)
bM=Fn18045(m,e,17,bJ,bK+bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if 0<bM{goto h
}
goto D
Q:V=0
bR= *_i32(a,uint32(l1)+8)
bS=Fn18035(m,e,V,b+48,V,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS<=0{c=k
goto b
}
goto R
S:Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9129127,247,8667183)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=0
goto b
}
func Fn16975(m*base.Module,l0 int32)int32{a:=m.M
var j,K,L,k,p,q,N,O,P,r,Q,R,S,T,s,U int32
var V,t,W,e,X,Y,Z,u,v,aa,w,ab,ac,ad,ae,af int32
var ag,x,ah,ai,aj,ak,al,am,an,ao,ap,y,aq,ar,as,at int32
var au,av,aw,l,ax,ay,az,f,aA,aB,aC,aD,g,aE,b,aF int32
var aG,c,h,z,aH,aI,A,aJ,aK,aL,B,C,D,aM,aN,d int32
var aO,aP,i,E,aQ,aR,aS,F,G,aT,aU,aV,aW,H,aX,I int32
var n int32
var aY,aZ,J,a0,o,a1,a2 int64
j= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(j)+116)
L= *_i32(a,uint32(K)+40)
k=L&8
if k!=0{goto j
}
p= *_i32(a,uint32(j))
if p<772{goto j
}
if p==65536{goto j
}
q=2
N= *_i32(a,uint32(l0)+116)
switch N-1{case 0:goto t
default:case 21:goto u
case 23:goto v
case 24,25:goto w
case 27:goto x
case 35:goto y
case 36:goto z
case 38:goto A
case 39:goto B
case 40:goto C
case 43:goto D
case 45,47:goto b
case 49:n=q
goto k
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9123781,608,8717780)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r=0
Fn16899(m,l0,80,786691,r,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return 0
k:return n
b:I=1
*_i32(a,uint32(l0)+116)=I
n=I
goto k
j:an= *_i32(a,uint32(l0)+116)
switch an{case 0,23:goto n
case 1:goto E
default:case 21:goto b
case 22:goto F
case 24:goto G
case 25:goto H
case 27:goto o
case 28:goto c
case 29:goto I
case 36:goto J
case 37:goto K
case 38:goto p
case 39:goto L
case 40:goto M
}
Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9123781,750,8717706)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return 0
z:ah= *_i32(a,uint32(l0)+464)
if ah==0{goto l
}
ai= *_i32(a,uint32(l0)+596)
if ai==0{goto l
}
aj= *_i32(a,uint32(l0)+2136)
if aj<=0{goto l
}
return 1
y:aZ=Fn19039(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(l0)+88)=aZ
ad= *_i32(a,uint32(l0)+2616)
if ad==4{goto N
}
ae= *_i32(a,uint32(l0)+2132)
if ae==0{goto b
}
O:af= *_i32(a,uint32(l0)+uint32(_consts[86]))
ag= *_i32(a,uint32(l0)+uint32(_consts[87]))
if uint32(ag)<uint32(af){goto P
}
x=1
Q: *_i32(a,uint32(l0)+116)=x
return 1
B: *_i32(a,uint32(l0)+116)=50
aY=Fn19039(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i64(a,uint32(l0)+80)=aY
return 1
D: *_i32(a,uint32(l0)+116)=40
return 1
w: *_i32(a,uint32(l0)+116)=44
return 1
x:aa= *_i32(a,uint32(l0)+2616)
if aa==3{goto R
}
w=25
S: *_i32(a,uint32(l0)+116)=w
return 1
C:W= *_i32(a,uint32(l0)+952)
if W!=0{goto T
}
e= *_i32(a,uint32(l0)+1952)
if e&1==0{goto d
}
if e&8!=0{goto U
}
V:if e&4!=0{goto W
}
X:Z= *_i32(a,uint32(l0)+608)
u= *_i32(a,uint32(Z)+20)
if u&80!=0{goto d
}
v=0
if base.B2i32(u&4==v)|int32(uint32(e&2)>>1)==v{goto d
}
*_i32(a,uint32(l0)+116)=28
return 1
A:V= *_i32(a,uint32(l0)+1856)
if V==1{goto Y
}
t=41
Z: *_i32(a,uint32(l0)+116)=t
return 1
v:s= *_i32(a,uint32(l0)+1856)
U=int32(*_u8(a,uint32(l0)+2010))
if U&16!=0{goto aa
}
if s!=1{goto q
}
*_i32(a,uint32(l0)+116)=50
return 1
u: *_i32(a,uint32(l0)+116)=24
return 1
t:R= *_i32(a,uint32(l0)+2612)
if R!= -1{goto ab
}
S= *_i32(a,uint32(l0)+2616)
if S==3{goto ac
}
T= *_i32(a,uint32(l0)+2136)
if T<=0{n=q
goto k
}
*_i32(a,uint32(l0)+116)=37
return 1
a:return 0
ab: *_i32(a,uint32(l0)+116)=46
return 1
ac: *_i32(a,uint32(l0)+116)=28
return 1
q: *_i32(a,uint32(l0)+116)=41
return 1
aa:if s==2{goto q
}
*_i32(a,uint32(l0)+116)=39
return 1
Y:t=50
goto Z
T: *_i32(a,uint32(l0)+116)=40
return 1
d: *_i32(a,uint32(l0)+116)=25
return 1
U:X= *_i32(a,uint32(l0)+2616)
if X!=3{goto d
}
goto V
W:Y= *_i32(a,uint32(l0)+2632)
if 0<Y{goto d
}
goto X
R: *_i32(a,uint32(l0)+2616)=4
w=1
goto S
N: *_i32(a,uint32(l0)+2616)=2
goto O
P:x=37
goto Q
l:ak= *_i32(a,uint32(l0)+952)
if ak!=0{goto b
}
al= *_i32(a,uint32(l0)+uint32(_consts[86]))
am= *_i32(a,uint32(l0)+uint32(_consts[87]))
if uint32(al)<=uint32(am){goto b
}
return 1
M:aX= *_i32(a,uint32(l0)+952)
if aX==0{goto b
}
return 2
L: *_i32(a,uint32(l0)+116)=40
return 1
K: *_i32(a,uint32(l0)+116)=39
return 1
J:a2=Fn19039(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i64(a,uint32(l0)+88)=a2
aV= *_i32(a,uint32(l0)+952)
if aV!=0{goto b
}
aW= *_i32(a,uint32(l0)+2132)
if aW!=0{goto ad
}
H=39
ae: *_i32(a,uint32(l0)+116)=H
return 1
I:a1=Fn19039(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(l0)+80)=a1
return 2
c: *_i32(a,uint32(l0)+116)=29
return 1
o:i= *_i32(a,uint32(l0)+1952)
if i&1==0{goto c
}
if k!=0{goto e
}
if i&8==0{goto e
}
E= *_i32(a,uint32(j))
if E<772{goto e
}
if E==65536{goto e
}
aQ= *_i32(a,uint32(l0)+2616)
if aQ!=3{goto c
}
e:if i&4!=0{goto af
}
ag:aS= *_i32(a,uint32(l0)+608)
F= *_i32(a,uint32(aS)+20)
if F&80!=0{goto c
}
G=0
if base.B2i32(F&4==G)|int32(uint32(i&2)>>1)==G{goto c
}
*_i32(a,uint32(l0)+116)=28
return 1
p:aN= *_i32(a,uint32(l0)+608)
d= *_i32(a,uint32(aN)+16)
if d&6!=0{goto f
}
if d&72!=0{goto ah
}
if d&384!=0{goto f
}
ai:if d&32==0{goto o
}
f: *_i32(a,uint32(l0)+116)=27
return 1
H:aM= *_i32(a,uint32(l0)+2108)
if aM==0{goto p
}
*_i32(a,uint32(l0)+116)=38
return 1
G:aA= *_i32(a,uint32(l0)+952)
if aA!=0{goto aj
}
aC= *_i32(a,uint32(l0)+608)
aD=int32(*_u8(a,uint32(aC)+20))
if aD&84==0{goto ak
}
g=1
aE= *_i32(a,uint32(l0)+608)
b= *_i32(a,uint32(aE)+16)
if b&6!=0{c=g
goto g
}
if b&72!=0{goto al
}
if b&384!=0{c=g
goto g
}
am:c=int32(uint32(b)>>5)&1
g:if c!=0{goto an
}
h= *_i32(a,uint32(l0)+1952)
if h&1==0{goto h
}
z= *_i32(a,uint32(l0)+12)
aH= *_i32(a,uint32(z)+116)
aI=int32(*_u8(a,uint32(aH)+40))
if aI&8!=0{goto i
}
if h&8==0{goto i
}
A= *_i32(a,uint32(z))
if A<772{goto i
}
if A==65536{goto i
}
aJ= *_i32(a,uint32(l0)+2616)
if aJ!=3{goto h
}
i:if h&4!=0{goto ao
}
ap:aL= *_i32(a,uint32(l0)+608)
B= *_i32(a,uint32(aL)+20)
if B&80!=0{goto h
}
C=1
if base.B2i32(B&4==0)|int32(uint32(h&2)>>(uint(C)%32))!=0{D=C
goto aq
}
h:D=0
aq:if D!=0{goto ar
}
*_i32(a,uint32(l0)+116)=29
return 1
F:if k==0{goto r
}
au= *_i32(a,uint32(l0)+940)
av= *_i32(a,uint32(au)+260)
if av!=0{goto r
}
J=0
if l0==0{o=J
goto s
}
aw= *_i32(a,uint32(l0))
if aw!=0{o=J
goto s
}
a0= *_i64(a,uint32(l0)+2008)
o=a0
s:if o&8192!=0{f=23
goto m
}
r:l=24
ax= *_i32(a,uint32(l0)+2608)
if ax!=0{f=l
goto m
}
ay= *_i32(a,uint32(l0)+464)
if ay==0{f=l
goto m
}
az= *_i32(a,uint32(l0)+596)
if az!=0{goto b
}
f=l
m: *_i32(a,uint32(l0)+116)=f
return 1
n:return 2
E:ar= *_i32(a,uint32(l0)+120)
if ar==21{goto as
}
as=Fn16938(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto n
}
return 0
as: *_i64(a,uint32(l0)+116)=21
return 1
aj:aB= *_i32(a,uint32(l0)+2132)
if aB==0{*_i32(a,uint32(l0)+116)=39
return 1
}
*_i32(a,uint32(l0)+116)=37
return 1
ak: *_i32(a,uint32(l0)+116)=25
return 1
al:if b&384!=0{c=g
goto g
}
aF= *_i32(a,uint32(l0)+1784)
aG= *_i32(a,uint32(aF)+88)
if aG==0{goto am
}
c=g
goto g
an: *_i32(a,uint32(l0)+116)=27
return 1
ao:aK= *_i32(a,uint32(l0)+2632)
if 0<aK{goto h
}
goto ap
ar: *_i32(a,uint32(l0)+116)=28
return 1
ah:if d&384!=0{goto f
}
aO= *_i32(a,uint32(l0)+1784)
aP= *_i32(a,uint32(aO)+88)
if aP==0{goto ai
}
goto f
af:aR= *_i32(a,uint32(l0)+2632)
if 0<aR{goto c
}
goto ag
ad:H=37
goto ae
}
func Fn17601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,be,d,ag,l,ah,bf,ai,n,v,b,bg,w,o,bh,bi int32
var aj,x,ak,bj,bk,bl,bm,al,J,bn,am,K,an,ao,y,bo int32
var bp,bq,ap,br,bs,bt,aq,bu,L,bv,bw,bx,ar,by,bz,bA int32
var as,bB,bC,bD,bE,N,bF,bG,at,bH,O,bI,bJ,au,bK,av int32
var z,bL,aw,ax,ay,P,Q,bM,bN,az,bO,aA,R,aB,A,aC int32
var bP,S,bQ,bR,aD,bS,aE,T,aF,B,aG,bT,U,bU,bV,aH int32
var bW,aI,V,aJ,C,aK,bX,W,bY,bZ,aL,b0,aM,aN,aO,b1 int32
var aP,aQ,f,g,c,h,b2,b3,aR,b4,aS,aT,X,i,Y,p int32
var aU,Z,aV,aW,D,E,aX,aY,b5,aZ,a0,aa,j,ab,q,a1 int32
var ac,a2,a3,F,G,a4,a5,b6,b7,b8,b9,a6,a7,ad,k,ae int32
var r,a8,af,a9,ba,H,I,bb,bc,ca,cb,cc,bd,cd,s,t int32
var e int32
u=0
be=m.G0
d=be-16
m.G0=d
if l0==u{goto b
}
ag=0
if l1<=ag{n=l1
v=u
b=ag
goto k
}
l=u
n:ah=l0+l
bf=int32(*_u8(a,uint32(ah)))
if bf==58{goto o
}
ai=l+1
if l1!=ai{l=ai
goto n
}
n=l1
v=u
b=0
k:if n== -1{goto p
}
w=n
q:o= -588
r:bh= *_i32(a,uint32(o)+uint32(_consts[88]))
if bh==w{goto s
}
t:ao=o+12
if ao!=0{o=ao
goto r
}
u:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9126126,275,9140203)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(d))=l0
Fn17930(m,13,194,8607671,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b:e= -1
c:m.G0=d+16
return e
f:e=1
goto c
e: *_i32(a,uint32(s)+12)=t
goto f
o:n=l
v=l^ -1+l1
b=ah+1
goto k
p:bg=Fn37997(m,l0)
a=m.M
w=bg
goto q
v:if y&65536==0{goto w
}
switch y-65537{case 0:goto x
case 1:goto y
default:goto f
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:goto D
}
E:y= *_i32(a,uint32(o)+uint32(_consts[89]))
if y!= -1{goto v
}
goto u
s:bi= *_i32(a,uint32(o)+uint32(_consts[90]))
aj=0
if w==aj{goto F
}
x=aj
G:ak=bi+x
bj=int32(*_i8(a,uint32(ak)))
bk=Fn18778(m,bj)
a=m.M
bl=int32(*_i8(a,uint32(l0+x)))
bm=Fn18778(m,bl)
a=m.M
al=bk-bm
if al!=0{K=al
goto l
}
J=0
bn=int32(*_u8(a,uint32(ak)))
if bn==J{K=J
goto l
}
am=x+1
if uint32(am)<uint32(w){x=am
goto G
}
K=J
l:an=K
H:if an==0{goto E
}
goto t
F:an=0
goto H
a:return 0
w: *_i32(a,uint32(l2)+16)=b
*_i32(a,uint32(l2)+8)=y
ap=0
if b!=0{e=ap
goto c
}
br=int32(*_u8(a,uint32(l0+n)))
if br==0{e=ap
goto c
}
Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9126126,285,9140203)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aq=0
Fn17930(m,13,189,aq,aq)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
D:if b==0{goto I
}
aS=9272088
aT=int32(*_u8(a,uint32(b)))
if aT==0{goto J
}
X=b+1
i=aS
Y=4
p=aT
K:aU=int32(*_u8(a,uint32(i)))
if p!=aU{D=i
E=p
goto g
}
if aU==0{D=i
E=p
goto g
}
if Y==0{D=i
E=p
goto g
}
Z=1
aV=i+Z
aW=int32(*_u8(a,uint32(X)))
if aW!=0{X=X+Z
i=aV
Y=Y-Z
p=aW
goto K
}
D=aV
E=0
g:aX=D
aY=E
L:b5=int32(*_u8(a,uint32(aX)))
if aY-b5==0{goto M
}
aZ=9367206
a0=int32(*_u8(a,uint32(b)))
if a0==0{goto N
}
aa=b+1
j=aZ
ab=3
q=a0
O:a1=int32(*_u8(a,uint32(j)))
if q!=a1{F=j
G=q
goto h
}
if a1==0{F=j
G=q
goto h
}
if ab==0{F=j
G=q
goto h
}
ac=1
a2=j+ac
a3=int32(*_u8(a,uint32(aa)))
if a3!=0{aa=aa+ac
j=a2
ab=ab-ac
q=a3
goto O
}
F=a2
G=0
h:a4=F
a5=G
P:b6=int32(*_u8(a,uint32(a4)))
if a5-b6==0{goto Q
}
b7=int32(*_u8(a,uint32(b)))
if b7!=72{goto i
}
b8=int32(*_u8(a,uint32(b)+1))
if b8!=69{goto i
}
b9=int32(*_u8(a,uint32(b)+2))
if b9!=88{goto i
}
s=l2
t=3
goto e
d: *_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=g
s=c
t=h
goto e
A:W= *_i32(a,uint32(l2)+420)
if W==20{goto R
}
aM= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+420)=W+1
aN=20
aO=l2+W*aN+aN
if aM== -1{goto S
}
b1= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(l2))= -1
aP=b1
aQ=aM
T: *_i32(a,uint32(aO))=aQ
f=0
g=aP
c=aO
h=0
goto d
z:U= *_i32(a,uint32(l2)+420)
if U==20{goto U
}
aI= *_i32(a,uint32(l2))
V=1
*_i32(a,uint32(l2)+420)=U+V
aJ=20
C=l2+U*aJ+aJ
aK=0
if aI== -1{goto V
}
bX= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(l2))= -1
*_i32(a,uint32(C))=aI
f=aK
g=bX
c=C
h=V
goto d
C:S= *_i32(a,uint32(l2)+420)
if S==20{goto W
}
aE= *_i32(a,uint32(l2))
T=1
*_i32(a,uint32(l2)+420)=S+T
aF=20
B=l2+S*aF+aF
aG=0
if aE== -1{goto X
}
bT= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(l2))= -1
*_i32(a,uint32(B))=aE
f=T
g=bT
c=B
h=aG
goto d
B:Q= *_i32(a,uint32(l2)+420)
if Q==20{goto Y
}
aA= *_i32(a,uint32(l2))
R=1
*_i32(a,uint32(l2)+420)=Q+R
aB=20
A=l2+Q*aB+aB
aC=0
if aA== -1{goto Z
}
bP= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(l2))= -1
*_i32(a,uint32(A))=aA
f=R
g=bP
c=A
h=aC
goto d
y:as= -1
bB=Fn17604(m,b,v,d+12,d+8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{e=as
goto c
}
bD= *_i32(a,uint32(d)+12)
bE= *_i32(a,uint32(d)+8)
N= *_i32(a,uint32(l2))
if N!= -1{goto aa
}
O= *_i32(a,uint32(l2)+420)
if O==20{goto ab
}
*_i32(a,uint32(l2)+420)=O+1
av=20
z=l2+O*av+av
if N!= -1{goto ac
}
aw=bD
ax=bE
ad: *_i32(a,uint32(z)+12)=0
ay=1
*_i32(a,uint32(z)+8)=ay
*_i32(a,uint32(z)+4)=ax
*_i32(a,uint32(z))=aw
P=ay
m:if P!=0{goto f
}
e=as
goto c
x:L= -1
bv= *_i32(a,uint32(l2))
if bv!=L{goto ae
}
bz=Fn17604(m,b,v,l2,l2+4)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto f
}
e=L
goto c
ae:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9126126,296,9140203)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ar=0
Fn17930(m,13,181,ar,ar)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
e=L
goto c
aa:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9126126,475,8686781)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
at=0
Fn17930(m,13,179,at,at)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
P=0
goto m
ab:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9126126,480,8686781)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
au=0
Fn17930(m,13,174,au,au)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
P=0
goto m
ac:bL= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(l2))= -1
aw=N
ax=bL
goto ad
Y:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9126126,480,8686781)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
az=0
Fn17930(m,13,174,az,az)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
Z: *_i32(a,uint32(A))=16
f=R
g=0
c=A
h=aC
goto d
W:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9126126,480,8686781)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aD=0
Fn17930(m,13,174,aD,aD)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
X: *_i32(a,uint32(B))=17
f=T
g=0
c=B
h=aG
goto d
U:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9126126,480,8686781)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aH=0
Fn17930(m,13,174,aH,aH)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
V: *_i32(a,uint32(C))=3
f=aK
g=0
c=C
h=V
goto d
R:Fn17928(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17929(m,9126126,480,8686781)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aL=0
Fn17930(m,13,174,aL,aL)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto b
S:aP=0
aQ=4
goto T
I:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9126126,333,9140203)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aR=0
Fn17930(m,13,160,aR,aR)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
J:aX=aS
aY=0
goto L
M:s=l2
t=1
goto e
N:a4=aZ
a5=0
goto P
Q:s=l2
t=2
goto e
i:a6=9183104
a7=int32(*_u8(a,uint32(b)))
if a7==0{goto af
}
ad=b+1
k=a6
ae=6
r=a7
ag:a8=int32(*_u8(a,uint32(k)))
if r!=a8{H=k
I=r
goto j
}
if a8==0{H=k
I=r
goto j
}
if ae==0{H=k
I=r
goto j
}
af=1
a9=k+af
ba=int32(*_u8(a,uint32(ad)))
if ba!=0{ad=ad+af
k=a9
ae=ae-af
r=ba
goto ag
}
H=a9
I=0
j:bb=H
bc=I
ah:ca=int32(*_u8(a,uint32(bb)))
if bc-ca==0{goto ai
}
Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9126126,345,9140203)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
bd=0
Fn17930(m,13,160,bd,bd)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto b
af:bb=a6
bc=0
goto ah
ai:s=l2
t=4
goto e
}
func Fn19346(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,aY,c,U,s,V,aZ,W,X,t,Y,u,Z,a0,aa,ab int32
var v,a1,a2,a3,a4,a5,a6,w,a7,l,ac,x,ad,a8,ae,af int32
var y,a9,ba,ag,z,ah,bb,ai,aj,o,bc,bd,be,bf,ak,bg int32
var bh,bi,A,bj,al,B,am,bk,an,ao,C,ap,D,aq,bl,ar int32
var as,E,bm,bn,bo,bp,bq,br,at,bs,f,F,bt,bu,au,bv int32
var bw,n,b,bx,av,G,H,aw,I,ax,by,ay,az,J,bz,bA int32
var bB,bC,bD,bE,bF,aA,d,bG,bH,bI,e,bJ,bK,bL,bM,bN int32
var aB,bO,aC,bP,aD,bQ,bR,aE,bS,bT,aF,bU,bV,aG,bW,bX int32
var aH,r,bY,bZ,b0,K,L,b1,b2,b3,N,b4,b5,b6,b7,aI int32
var b8,O,b9,P,ca,cb,cc,cd,ce,cf,cg,aJ,ch,ci,cj,ck int32
var cl,cm,cn,aK,co,cp,cq,cr,cs,aL,ct,cu,aM,cv,cw,cx int32
var aN,cy,aO,cz,aP,cA,cB,cC,aQ,cD,aR,cE,aS,cF,Q,R int32
var S,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,p,q,aT int32
var T,aU,g,h,i,j,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,aV,aW,c5,aX int32
_=cj
k=0
aY=m.G0
c=aY-48
m.G0=c
*_i32(a,uint32(c)+40)=k
*_i32(a,uint32(c)+36)=k
*_i32(a,uint32(c)+32)=k
*_i32(a,uint32(c)+28)=k
*_i32(a,uint32(c)+24)=k
*_i32(a,uint32(c)+20)=k
if l0!=0{goto A
}
aX=k
B:m.G0=c+48
return aX
A:if l1==0{goto j
}
U= *_i32(a,uint32(l1))
if U==0{goto j
}
s=l1
V=U
C:aZ=Fn37990(m,8768921,V)
a=m.M
if aZ==0{goto D
}
W=s+20
X= *_i32(a,uint32(W))
if X!=0{s=W
V=X
goto C
}
j:t=0
E:if l1==0{goto k
}
Y= *_i32(a,uint32(l1))
if Y==0{goto k
}
u=l1
Z=Y
F:a0=Fn37990(m,8996497,Z)
a=m.M
if a0==0{goto G
}
aa=u+20
ab= *_i32(a,uint32(aa))
if ab!=0{u=aa
Z=ab
goto F
}
k:v=0
H:if t==0{goto e
}
a1=Fn18909(m,t,c+32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto e
}
if v==0{goto e
}
a3=Fn18909(m,v,c+28)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto I
}
e:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9132442,83,9141834)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
w=0
Fn17930(m,4,786690,w,w)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
T=w
l:aU=0
g=aU
h=T
i=k
j=aU
b:cS= *_i32(a,uint32(c)+32)
Fn17307(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(c)+28)
Fn17307(m,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(c)+24)
Fn17307(m,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(c)+40)
Fn17305(m,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(c)+36)
Fn17305(m,c0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if h!=0{goto J
}
K:Fn19451(m,h,11895)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if i!=0{goto L
}
M:Fn19451(m,i,11895)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if g!=0{goto N
}
O:Fn19451(m,g,11895)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
aV=j
aW=0
P:Fn17285(m,aV)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aX=aW
goto B
D:t=s
goto E
G:v=u
goto H
I:l=0
if l2==l{f=l
F=k
goto f
}
if l1==0{goto m
}
ac= *_i32(a,uint32(l1))
if ac==0{goto m
}
x=l1
ad=ac
Q:a8=Fn37990(m,8685566,ad)
a=m.M
if a8==0{goto R
}
ae=x+20
af= *_i32(a,uint32(ae))
if af!=0{x=ae
ad=af
goto Q
}
m:y=0
S:if y!=0{goto T
}
U:if l1==0{goto n
}
ag= *_i32(a,uint32(l1))
if ag==0{goto n
}
z=l1
ah=ag
V:bb=Fn37990(m,9106488,ah)
a=m.M
if bb==0{goto W
}
ai=z+20
aj= *_i32(a,uint32(ai))
if aj!=0{z=ai
ah=aj
goto V
}
n:o=0
X:if o==0{goto o
}
bc=Fn18909(m,o,c+24)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto o
}
Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9132442,97,9141834)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ak=0
Fn17930(m,4,786690,ak,ak)
a=m.M
bg=m.ExcPending
if bg==0{T=l
goto l
}
a:return 0
p:T=l
goto l
c:aT=0
g=aT
h=p
i=aT
j=q
goto b
f:bt= *_i32(a,uint32(c)+32)
bu= *_i32(a,uint32(c)+28)
au= *_i32(a,uint32(c)+24)
bv=Fn19372(m,l0,bt,bu,au)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{p=l
q=f
goto c
}
n=0
*_i32(a,uint32(c)+28)=n
*_i32(a,uint32(c)+24)=n
*_i32(a,uint32(c)+32)=n
if au==n{Q=n
R=l
S=n
goto q
}
b=Fn19435(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if b!=0{goto Y
}
Z:if b==0{goto aa
}
av= *(*int32)(unsafe.Add(a,_consts[91]))
if av!=0{goto ab
}
ac:d=Fn19435(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if d!=0{goto ad
}
ae:bH=Fn19347(m,d,l1,27910880)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{g=n
h=b
i=d
j=f
goto b
}
e=Fn19435(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if e!=0{goto af
}
ag:bK=Fn19347(m,e,l1,27910928)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{g=e
h=b
i=d
j=f
goto b
}
bM= *_i32(a,uint32(c)+20)
if bM==0{goto g
}
if d==0{goto ah
}
bN= *_i32(a,uint32(d))
aB=bN
ai:if aB!=0{goto g
}
if e==0{goto aj
}
bO= *_i32(a,uint32(e))
aC=bO
ak:if aC!=0{goto g
}
if b==0{goto al
}
bP= *_i32(a,uint32(b))
aD=bP
am:if aD<=1{goto an
}
if b==0{goto ao
}
bT= *_i32(a,uint32(b))
aF=bT
ap:if F!=0{goto r
}
if aF<3{goto r
}
Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9132442,149,9141834)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aG=0
Fn17930(m,4,786690,aG,aG)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
R:y=x
goto S
T:a9=Fn18895(m,y,c+20)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto p
}
goto U
o:bh= *_i32(a,uint32(c)+20)
if bh==0{goto aq
}
bi= *_i32(a,uint32(l0)+4)
A=Fn17281(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if A==0{goto p
}
if l1==0{goto s
}
al= *_i32(a,uint32(l1))
if al==0{goto s
}
B=l1
am=al
ar:bk=Fn37990(m,9417561,am)
a=m.M
if bk==0{goto as
}
an=B+20
ao= *_i32(a,uint32(an))
if ao!=0{B=an
am=ao
goto ar
}
s:C=0
at:if l1==0{goto t
}
ap= *_i32(a,uint32(l1))
if ap==0{goto t
}
D=l1
aq=ap
au:bl=Fn37990(m,9403664,aq)
a=m.M
if bl==0{goto av
}
ar=D+20
as= *_i32(a,uint32(ar))
if as!=0{D=ar
aq=as
goto au
}
t:E=0
aw:if C==0{goto h
}
bm=Fn18909(m,C,c+40)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto h
}
if E==0{goto h
}
bo=Fn18909(m,E,c+36)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=0{f=A
F=o
goto f
}
h:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9132442,111,9141834)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
at=0
Fn17930(m,4,786690,at,at)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
p=l
q=A
goto c
W:o=z
goto X
aq:f=0
F=o
goto f
as:C=B
goto at
av:E=D
goto aw
q:cG=Fn19385(m,l0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG==0{goto ax
}
cL= *_i32(a,uint32(c)+40)
Fn17305(m,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(c)+36)
Fn17305(m,cN)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn19439(m,R)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn19439(m,S)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn19439(m,Q)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aV=f
aW=1
goto P
Y: *_i32(a,uint32(b)+24)=11894
goto Z
aa:p=0
q=f
goto c
ab:G=av
H=27910836
ay:if l1==0{goto i
}
if G==0{goto i
}
aw= *_i32(a,uint32(l1))
if aw==0{goto i
}
I=l1
ax=aw
az:by=Fn37990(m,G,ax)
a=m.M
if by==0{goto aA
}
ay=I+20
az= *_i32(a,uint32(ay))
if az!=0{I=ay
ax=az
goto az
}
i:J=0
aB:if J==0{goto u
}
*_i32(a,uint32(c)+44)=0
bz=Fn18909(m,J,c+44)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{p=b
q=f
goto c
}
bB= *_i32(a,uint32(c)+44)
bC=Fn19448(m,b,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=0{goto u
}
bE= *_i32(a,uint32(c)+44)
Fn17305(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
p=b
q=f
goto c
u:aA= *_i32(a,uint32(H))
if aA!=0{G=aA
H=H+4
goto ay
}
goto ac
aA:J=I
goto aB
ad: *_i32(a,uint32(d)+24)=11894
goto ae
af: *_i32(a,uint32(e)+24)=11894
goto ag
d:if b==0{goto aC
}
cx= *_i32(a,uint32(b))
aN=cx
aD:if aN!=0{goto v
}
if d==0{goto aE
}
cy= *_i32(a,uint32(d))
aO=cy
aF:if aO!=0{goto v
}
if e==0{goto aG
}
cz= *_i32(a,uint32(e))
aP=cz
aH:if aP==0{Q=e
R=b
S=d
goto q
}
v:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9132442,223,9141834)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if b==0{goto aI
}
cC= *_i32(a,uint32(b))
aQ=cC
aJ:if d==0{goto aK
}
cD= *_i32(a,uint32(d))
aR=cD
aL:if e==0{goto aM
}
cE= *_i32(a,uint32(e))
aS=cE
aN: *_i32(a,uint32(c)+8)=aS
*_i32(a,uint32(c)+4)=aR
*_i32(a,uint32(c))=aQ
Fn17930(m,4,786691,9731022,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
g:if b==0{goto aO
}
cu= *_i32(a,uint32(b))
aM=cu
aP:if aM==0{goto d
}
cv=Fn19383(m,l0,b,d,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{g=e
h=b
i=d
j=f
goto b
}
goto d
ah:aB= -1
goto ai
aj:aC= -1
goto ak
al:aD= -1
goto am
an:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9132442,139,9141834)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aE=0
Fn17930(m,4,786690,aE,aE)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
ao:aF= -1
goto ap
r:if b==0{goto aQ
}
bX= *_i32(a,uint32(b))
aH=bX
aR:if aH==2{goto aS
}
ci= *_i32(a,uint32(l0)+16)
cj=Fn17304(m,ci)
a=m.M
if b!=0{}
ck=Fn19367(m,l0,b,d,e)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck==0{goto aT
}
cp=Fn19383(m,l0,b,d,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{goto d
}
Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9132442,199,9141834)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aL=0
Fn17930(m,4,786691,aL,aL)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
aQ:aH= -1
goto aR
aS:r=0
if b==r{K=r
goto w
}
bY= *_i32(a,uint32(b))
if bY<=r{K=r
goto w
}
bZ= *_i32(a,uint32(b)+4)
b0= *_i32(a,uint32(bZ+0))
K=b0
w:L=0
if b==L{N=L
goto x
}
b1= *_i32(a,uint32(b))
if b1<=1{N=L
goto x
}
b2= *_i32(a,uint32(b)+4)
b3= *_i32(a,uint32(b2+4))
N=b3
x:b4=Fn19373(m,l0,K,N)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{goto aU
}
if b==0{goto y
}
O= *_i32(a,uint32(b))
if O==0{goto y
}
*_i32(a,uint32(b))=O-1
b9= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(b9!=0)|base.B2i32(O<3)
y:if b==0{goto z
}
P= *_i32(a,uint32(b))
if P==0{goto z
}
*_i32(a,uint32(b))=P-1
ca= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(ca!=0)|base.B2i32(P<3)
z:cb= *_i32(a,uint32(l0)+16)
cc=Fn17304(m,cb)
a=m.M
cd=Fn19428(m,l0,cc,0,f)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto d
}
Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9132442,177,9141834)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aJ=0
Fn17930(m,4,786691,aJ,aJ)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
aU:Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9132442,158,9141834)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aI=0
Fn17930(m,4,786691,aI,aI)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
aT:Fn17928(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn17929(m,9132442,190,9141834)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aK=0
Fn17930(m,4,786691,aK,aK)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
g=e
h=b
i=d
j=f
goto b
aO:aM= -1
goto aP
aC:aN= -1
goto aD
aE:aO= -1
goto aF
aG:aP= -1
goto aH
aI:aQ= -1
goto aJ
aK:aR= -1
goto aL
aM:aS= -1
goto aN
ax:Fn17928(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn17929(m,9132442,232,9141834)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17930(m,4,171,9729402,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
g=Q
h=R
i=S
j=f
goto b
J: *_i32(a,uint32(h)+24)=11894
goto K
L: *_i32(a,uint32(i)+24)=11894
goto M
N: *_i32(a,uint32(g)+24)=11894
goto O
}
func Fn21577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,aR,g,aS,aT,j,aU,aV,D,aW,w,aX,aY,E,aZ,p int32
var a0,a1,F,a2,i,k,a3,G,a4,a5,H,a6,d,a7,I,a8 int32
var a9,ba,bb,bc,bd,J,be,bf,bg,bh,x,K,bi,h,bj,bk int32
var L,bl,bm,bn,N,bo,O,y,q,z,P,bp,Q,R,n,bq int32
var S,br,bs,T,U,bt,bu,V,W,bv,bw,X,Y,Z,aa,r int32
var ab,bx,A,ac,by,bz,s,o,ad,bA,bB,bC,bD,bE,ae,bF int32
var af,t,ag,bG,bH,ah,bI,bJ,bK,bL,bM,bN,ai,bO,bP,bQ int32
var bR,aj,B,bS,bT,ak,bU,al,bV,am,an,bW,bX,bY,ao,ap int32
var bZ,b0,aq,b1,b2,f,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,ar,co,as,cp,at int32
var cq,cr,cs,e,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,au,av,aw,ax,ay,az,aA,aB,aC,cJ,cK,cL int32
var cM,cN,cO,cP,cQ,cR,cS,aD,u,aE,aF,cT,aG,cU,aH,cV int32
var cW,aI,aJ,aK,v,aL,aM,cX,aN,cY,aO,cZ,c0,aP,aQ,c1 int32
var c2,C,c3,c,c4,c5,l int32
b=0
aR=m.G0
g=aR-80
m.G0=g
aS=Fn21578(m,l0,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{l=b
goto c
}
j= *_i32(a,uint32(l0+4))
if j==0{goto j
}
w= *_i32(a,uint32(l0)+12)
if w==0{goto k
}
p= *_i32(a,uint32(l0)+20)
if p==0{goto l
}
i= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
if k==l2{goto e
}
if j==0{goto m
}
a3= *_i32(a,uint32(j))
G=a3
n:if l2!=21{goto f
}
if k!=24{goto f
}
if G==44{goto e
}
f:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9130974,395,9286580)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
H=0
Fn17930(m,57,139,H,H)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
l=b
c:m.G0=g+80
return l
a:return 0
j:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9130974,137,8877687)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
D=0
Fn17930(m,57,155,D,D)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
l=b
goto c
k:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9130974,141,8877687)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
E=0
Fn17930(m,57,128,E,E)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
l=b
goto c
l:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9130974,145,8877687)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
F=0
Fn17930(m,57,156,F,F)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
l=b
goto c
e:d=Fn18029(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if d==0{l=b
goto c
}
I=0
a8=Fn18041(m,d,j,I,I)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{c=b
goto b
}
ba=Fn18078(m,d)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=k{goto o
}
p:J=0
be=Fn18041(m,d,J,w,J)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{c=b
goto b
}
bg=Fn18044(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{c=b
goto b
}
x=0
if d==x{h=x
goto g
}
K= *_i32(a,uint32(d))
if K==0{h=x
goto g
}
bi= *_i32(a,uint32(K)+4)
h=bi
g:if h==0{goto q
}
if uint32(h)<=uint32(i-1){goto r
}
if i!=h{goto s
}
if i==0{goto d
}
base.MemoryCopy(m,g+16,p,i)
d:if l2==0{goto h
}
ac=g+48
by=Fn18036(m,d,ac,g+12,g+16,h)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{c=b
goto b
}
s=0
o=ac
t:ad= *_i32(a,uint32(g)+12)
bA=Fn18039(m,d,o,g+12)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{c=b
goto b
}
bC= *_i32(a,uint32(g)+12)
if bC!=0{goto u
}
af=l2-s
if uint32(ad)<uint32(af){goto v
}
t=af
w:if t!=0{goto x
}
y:ag=s+t
if uint32(l2)<=uint32(ag){goto h
}
bG=Fn18027(m,d)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{c=b
goto b
}
ah=0
bI=Fn18041(m,d,j,ah,ah)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{c=b
goto b
}
bK=Fn18078(m,d)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=k{goto z
}
A:ai=0
bO=Fn18041(m,d,ai,w,ai)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{c=b
goto b
}
bQ=Fn18044(m,d)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{c=b
goto b
}
aj=g+16
if o==aj{goto B
}
B=aj
C:bS=Fn18036(m,d,B,g+12,o,h)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{s=ag
o=B
goto t
}
c=b
b:Fn18030(m,d)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn18832(m,g+16,64)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
l=c
goto c
m:G=0
goto n
o:bc=Fn18043(m,d,k)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<=0{c=b
goto b
}
goto p
q:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9130974,414,9286580)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
L=0
Fn17930(m,57,155,L,L)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c=b
goto b
r:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9130974,420,9286580)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
N=0
Fn17930(m,57,157,N,N)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
c=b
goto b
s:y=h
z=i
O=y
q=z
D:P=base.I32_rem_u_s(O,q)
if P!=0{y=q
z=P
O=y
q=z
goto D
}
if h!=0{goto E
}
F:bp=base.I32_div_u_s(i*h,q)
Q=bp-1
if Q<0{goto d
}
R=0
n=Q
G:bq=base.I32_rem_u_s(n,h)
S=g+16+bq
br=int32(*_u8(a,uint32(S)))
bs=base.I32_div_u_s(n,i)
T=bs*13
U=n-int32(uint32(T)>>3)
bt=base.I32_rem_u_s(U,i)
bu=int32(*_u8(a,uint32(p+bt)))
V=T&7
W=1
bv=base.I32_rem_u_s(U-W,i)
bw=int32(*_u8(a,uint32(p+bv)))
X=8
Y=R+br+(int32(uint32(bu)>>(uint(V)%32))|bw<<(uint(X-V)%32)&254)
*_u8(a,uint32(S))=uint8(Y)
Z=int32(uint32(Y)>>(uint(X)%32))
if n!=0{R=Z
n=n-W
goto G
}
aa=h-1
if aa<0{goto d
}
if Z==0{goto d
}
r=aa
H:ab=g+16+r
bx=int32(*_u8(a,uint32(ab)))
A=bx+1
*_u8(a,uint32(ab))=uint8(A)
if r==0{goto d
}
if A&255!=A{r=r-1
goto H
}
goto d
E:base.MemoryFill(m,g+16,int32(0),h)
goto F
h:ak=1
if j==0{goto I
}
bU= *_i32(a,uint32(j))
al=bU
J:if l2!=k{c=ak
goto b
}
if al!=44{c=ak
goto b
}
bV= *_i32(a,uint32(l1)+17)
am= *_i32(a,uint32(l1)+14)
*_i32(a,uint32(l1)+16)=am
*_i32(a,uint32(l1)+19)=bV
an=1
bW=int32(*_u8(a,uint32(l1)+21))
bX=int32(*_u8(a,uint32(l1)+20))
bY=int32(*_u8(a,uint32(l1)+19))
ao=4
ap=16
bZ=int32(*_u8(a,uint32(l1)+18))
b0=int32(*_u8(a,uint32(l1)+17))
aq=2
b1=int32(*_u8(a,uint32(l1)+22))
b2=bW<<6&64|(bX<<5&32|(bY<<(uint(ao)%32)&ap|(bZ<<3&8|(b0<<(uint(aq)%32)&ao|am<<(uint(an)%32)&aq))))|b1<<7
*_u8(a,uint32(l1)+23)=uint8(b2)
f=l1+ap
b3=int32(*_u8(a,uint32(f)))
b4=int32(*_u8(a,uint32(b3)+uint32(_consts[92])))
*_u8(a,uint32(f))=uint8(b4)
b5=int32(*_u8(a,uint32(f)+1))
b6=int32(*_u8(a,uint32(b5)+uint32(_consts[92])))
*_u8(a,uint32(f)+1)=uint8(b6)
b7=int32(*_u8(a,uint32(f)+2))
b8=int32(*_u8(a,uint32(b7)+uint32(_consts[92])))
*_u8(a,uint32(f)+2)=uint8(b8)
b9=int32(*_u8(a,uint32(f)+3))
ca=int32(*_u8(a,uint32(b9)+uint32(_consts[92])))
*_u8(a,uint32(f)+3)=uint8(ca)
cb=int32(*_u8(a,uint32(f)+4))
cc=int32(*_u8(a,uint32(cb)+uint32(_consts[92])))
*_u8(a,uint32(f)+4)=uint8(cc)
cd=int32(*_u8(a,uint32(f)+5))
ce=int32(*_u8(a,uint32(cd)+uint32(_consts[92])))
*_u8(a,uint32(f)+5)=uint8(ce)
cf=int32(*_u8(a,uint32(f)+6))
cg=int32(*_u8(a,uint32(cf)+uint32(_consts[92])))
*_u8(a,uint32(f)+6)=uint8(cg)
ch=int32(*_u8(a,uint32(f)+7))
ci=int32(*_u8(a,uint32(ch)+uint32(_consts[92])))
*_u8(a,uint32(f)+7)=uint8(ci)
cj= *_i32(a,uint32(l1)+10)
ck= *_i32(a,uint32(l1)+7)
*_i32(a,uint32(l1)+8)=ck
*_i32(a,uint32(l1)+11)=cj
cl=int32(*_u8(a,uint32(l1)+13))
cm=int32(*_u8(a,uint32(l1)+12))
cn=int32(*_u8(a,uint32(l1)+11))
ar=4
co=int32(*_u8(a,uint32(l1)+10))
as=8
cp=int32(*_u8(a,uint32(l1)+9))
at=2
cq=int32(*_u8(a,uint32(l1)+8))
cr=int32(*_u8(a,uint32(l1)+14))
cs=cl<<6&64|(cm<<5&32|(cn<<(uint(ar)%32)&16|(co<<3&as|(cp<<(uint(at)%32)&ar|cq<<1&at))))|cr<<7
*_u8(a,uint32(l1)+15)=uint8(cs)
e=l1+as
ct=int32(*_u8(a,uint32(e)))
cu=int32(*_u8(a,uint32(ct)+uint32(_consts[92])))
*_u8(a,uint32(e))=uint8(cu)
cv=int32(*_u8(a,uint32(e)+1))
cw=int32(*_u8(a,uint32(cv)+uint32(_consts[92])))
*_u8(a,uint32(e)+1)=uint8(cw)
cx=int32(*_u8(a,uint32(e)+2))
cy=int32(*_u8(a,uint32(cx)+uint32(_consts[92])))
*_u8(a,uint32(e)+2)=uint8(cy)
cz=int32(*_u8(a,uint32(e)+3))
cA=int32(*_u8(a,uint32(cz)+uint32(_consts[92])))
*_u8(a,uint32(e)+3)=uint8(cA)
cB=int32(*_u8(a,uint32(e)+4))
cC=int32(*_u8(a,uint32(cB)+uint32(_consts[92])))
*_u8(a,uint32(e)+4)=uint8(cC)
cD=int32(*_u8(a,uint32(e)+5))
cE=int32(*_u8(a,uint32(cD)+uint32(_consts[92])))
*_u8(a,uint32(e)+5)=uint8(cE)
cF=int32(*_u8(a,uint32(e)+6))
cG=int32(*_u8(a,uint32(cF)+uint32(_consts[92])))
*_u8(a,uint32(e)+6)=uint8(cG)
cH=int32(*_u8(a,uint32(e)+7))
cI=int32(*_u8(a,uint32(cH)+uint32(_consts[92])))
*_u8(a,uint32(e)+7)=uint8(cI)
au=int32(*_u8(a,uint32(l1)+5))
av=int32(*_u8(a,uint32(l1)+4))
aw=int32(*_u8(a,uint32(l1)+3))
ax=4
ay=int32(*_u8(a,uint32(l1)+2))
az=int32(*_u8(a,uint32(l1)+1))
aA=2
aB=int32(*_u8(a,uint32(l1)))
aC=int32(*_u8(a,uint32(l1)+6))
cJ=au<<6&64|(av<<5&32|(aw<<(uint(ax)%32)&16|(ay<<3&8|(az<<(uint(aA)%32)&ax|aB<<1&aA))))|aC<<7
*_u8(a,uint32(l1)+7)=uint8(cJ)
cK=int32(*_u8(a,uint32(aB)+uint32(_consts[92])))
*_u8(a,uint32(l1))=uint8(cK)
cL=int32(*_u8(a,uint32(az)+uint32(_consts[92])))
*_u8(a,uint32(l1)+1)=uint8(cL)
cM=int32(*_u8(a,uint32(ay)+uint32(_consts[92])))
*_u8(a,uint32(l1)+2)=uint8(cM)
cN=int32(*_u8(a,uint32(aw)+uint32(_consts[92])))
*_u8(a,uint32(l1)+3)=uint8(cN)
cO=int32(*_u8(a,uint32(av)+uint32(_consts[92])))
*_u8(a,uint32(l1)+4)=uint8(cO)
cP=int32(*_u8(a,uint32(au)+uint32(_consts[92])))
*_u8(a,uint32(l1)+5)=uint8(cP)
cQ=int32(*_u8(a,uint32(aC)+uint32(_consts[92])))
*_u8(a,uint32(l1)+6)=uint8(cQ)
cR=int32(*_u8(a,uint32(l1)+7))
cS=int32(*_u8(a,uint32(cR)+uint32(_consts[92])))
*_u8(a,uint32(l1)+7)=uint8(cS)
aD=0
u=aD
aE=aD
K:aF=l1+u
cT=int32(*_u8(a,uint32(aF)))
aG=e+u
cU=int32(*_u8(a,uint32(aG)))
aH=1
cV=int32(*_u8(a,uint32(aF+aH)))
cW=int32(*_u8(a,uint32(aG+aH)))
aI=aE|(cT^cU)|(cV^cW)
aJ=u+2
if 8!=aJ{u=aJ
aE=aI
goto K
}
if aI!=0{goto L
}
i:Fn17928(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn17929(m,9130974,475,9286580)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
C=0
Fn17930(m,57,121,C,C)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c=C
goto b
u:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9130974,441,9286580)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ae=0
Fn17930(m,57,107,ae,ae)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
c=b
goto b
v:t=ad
goto w
x:base.MemoryCopy(m,l1+s,o,t)
goto y
z:bM=Fn18043(m,d,k)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM<=0{c=b
goto b
}
goto A
B:B=o+32
goto C
I:al=0
goto J
L:aK=0
v=aK
aL=aK
M:aM=e+v
cX=int32(*_u8(a,uint32(aM)))
aN=f+v
cY=int32(*_u8(a,uint32(aN)))
aO=1
cZ=int32(*_u8(a,uint32(aM+aO)))
c0=int32(*_u8(a,uint32(aN+aO)))
aP=aL|(cX^cY)|(cZ^c0)
aQ=v+2
if 8!=aQ{v=aQ
aL=aP
goto M
}
if aP!=0{c=an
goto b
}
goto i
goto i
}
func Fn22150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,aN,l,b,aO,P,aP,c,Q,aQ,R,aR,S,aS,T,aT int32
var U,aU,V,aV,W,aW,X,aX,Y,aY,Z,aZ,aa,a0,ab,a1 int32
var ac,a2,ad,a3,a4,n,a5,a6,ae,af,ag,o,p,a7,w,a8 int32
var d,x,a9,y,ba,z,bb,A,bc,B,bd,C,be,D,bf,E int32
var bg,F,bh,G,bi,H,bj,I,bk,J,bl,K,bm,ah,e,ai int32
var f,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,bn int32
var q,bo,bp,r,s,i,bq,br,bs,L,ax,N,ay,t,O,bt int32
var az,bu,g,aA,bv,aB,bw,aC,bx,aD,by,aE,bz,aF,bA,aG int32
var bB,aH,bC,aI,bD,aJ,bE,bF,aK,j,u,aL,bG,bH,bI,bJ int32
var aM,v,bK,bL,h int32
k=0
aN=m.G0
l=aN-16
m.G0=l
b= *_i32(a,uint32(l0)+140)
if l3==k{o=l3
p=k
goto c
}
if l4==0{o=l3
p=k
goto c
}
aO=int32(*_u8(a,uint32(b)+75))
P=aO+1
*_u8(a,uint32(b)+75)=uint8(P)
aP=int32(*_u8(a,uint32(b)+74))
c=8
Q=aP+int32(uint32(P)>>(uint(c)%32))
*_u8(a,uint32(b)+74)=uint8(Q)
aQ=int32(*_u8(a,uint32(b)+73))
R=aQ+int32(uint32(Q)>>(uint(c)%32))
*_u8(a,uint32(b)+73)=uint8(R)
aR=int32(*_u8(a,uint32(b)+72))
S=aR+int32(uint32(R)>>(uint(c)%32))
*_u8(a,uint32(b)+72)=uint8(S)
aS=int32(*_u8(a,uint32(b)+71))
T=aS+int32(uint32(S)>>(uint(c)%32))
*_u8(a,uint32(b)+71)=uint8(T)
aT=int32(*_u8(a,uint32(b)+70))
U=aT+int32(uint32(T)>>(uint(c)%32))
*_u8(a,uint32(b)+70)=uint8(U)
aU=int32(*_u8(a,uint32(b)+69))
V=aU+int32(uint32(U)>>(uint(c)%32))
*_u8(a,uint32(b)+69)=uint8(V)
aV=int32(*_u8(a,uint32(b)+68))
W=aV+int32(uint32(V)>>(uint(c)%32))
*_u8(a,uint32(b)+68)=uint8(W)
aW=int32(*_u8(a,uint32(b)+67))
X=aW+int32(uint32(W)>>(uint(c)%32))
*_u8(a,uint32(b)+67)=uint8(X)
aX=int32(*_u8(a,uint32(b)+66))
Y=aX+int32(uint32(X)>>(uint(c)%32))
*_u8(a,uint32(b)+66)=uint8(Y)
aY=int32(*_u8(a,uint32(b)+65))
Z=aY+int32(uint32(Y)>>(uint(c)%32))
*_u8(a,uint32(b)+65)=uint8(Z)
aZ=int32(*_u8(a,uint32(b)+64))
aa=aZ+int32(uint32(Z)>>(uint(c)%32))
*_u8(a,uint32(b)+64)=uint8(aa)
a0=int32(*_u8(a,uint32(b)+63))
ab=a0+int32(uint32(aa)>>(uint(c)%32))
*_u8(a,uint32(b)+63)=uint8(ab)
a1=int32(*_u8(a,uint32(b)+62))
ac=a1+int32(uint32(ab)>>(uint(c)%32))
*_u8(a,uint32(b)+62)=uint8(ac)
a2=int32(*_u8(a,uint32(b)+61))
ad=a2+int32(uint32(ac)>>(uint(c)%32))
*_u8(a,uint32(b)+61)=uint8(ad)
a3=int32(*_u8(a,uint32(b)+60))
a4=a3+int32(uint32(ad)>>(uint(c)%32))
*_u8(a,uint32(b)+60)=uint8(a4)
n=0
a5=Fn22162(m,l0,l3,l4,n,n,n,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{h=k
goto b
}
ae= *_i32(a,uint32(b)+24)
if ae!=0{goto d
}
af=l4
e:if ae!=0{goto f
}
ag=l3
g:o=ag
p=af
c:a7=int32(*_u8(a,uint32(b)+75))
w=a7+1
*_u8(a,uint32(b)+75)=uint8(w)
a8=int32(*_u8(a,uint32(b)+74))
d=8
x=a8+int32(uint32(w)>>(uint(d)%32))
*_u8(a,uint32(b)+74)=uint8(x)
a9=int32(*_u8(a,uint32(b)+73))
y=a9+int32(uint32(x)>>(uint(d)%32))
*_u8(a,uint32(b)+73)=uint8(y)
ba=int32(*_u8(a,uint32(b)+72))
z=ba+int32(uint32(y)>>(uint(d)%32))
*_u8(a,uint32(b)+72)=uint8(z)
bb=int32(*_u8(a,uint32(b)+71))
A=bb+int32(uint32(z)>>(uint(d)%32))
*_u8(a,uint32(b)+71)=uint8(A)
bc=int32(*_u8(a,uint32(b)+70))
B=bc+int32(uint32(A)>>(uint(d)%32))
*_u8(a,uint32(b)+70)=uint8(B)
bd=int32(*_u8(a,uint32(b)+69))
C=bd+int32(uint32(B)>>(uint(d)%32))
*_u8(a,uint32(b)+69)=uint8(C)
be=int32(*_u8(a,uint32(b)+68))
D=be+int32(uint32(C)>>(uint(d)%32))
*_u8(a,uint32(b)+68)=uint8(D)
bf=int32(*_u8(a,uint32(b)+67))
E=bf+int32(uint32(D)>>(uint(d)%32))
*_u8(a,uint32(b)+67)=uint8(E)
bg=int32(*_u8(a,uint32(b)+66))
F=bg+int32(uint32(E)>>(uint(d)%32))
*_u8(a,uint32(b)+66)=uint8(F)
bh=int32(*_u8(a,uint32(b)+65))
G=bh+int32(uint32(F)>>(uint(d)%32))
*_u8(a,uint32(b)+65)=uint8(G)
bi=int32(*_u8(a,uint32(b)+64))
H=bi+int32(uint32(G)>>(uint(d)%32))
*_u8(a,uint32(b)+64)=uint8(H)
bj=int32(*_u8(a,uint32(b)+63))
I=bj+int32(uint32(H)>>(uint(d)%32))
*_u8(a,uint32(b)+63)=uint8(I)
bk=int32(*_u8(a,uint32(b)+62))
J=bk+int32(uint32(I)>>(uint(d)%32))
*_u8(a,uint32(b)+62)=uint8(J)
bl=int32(*_u8(a,uint32(b)+61))
K=bl+int32(uint32(J)>>(uint(d)%32))
*_u8(a,uint32(b)+61)=uint8(K)
bm=int32(*_u8(a,uint32(b)+60))
ah=bm+int32(uint32(K)>>(uint(d)%32))
*_u8(a,uint32(b)+60)=uint8(ah)
if l2==0{goto h
}
if l2!=0{goto i
}
j:r=l1
s=l2
k:i=0
bq= *_i32(a,uint32(b)+4)
br=Fn18031(m,bq,i,i,b+60,-1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{h=i
goto b
}
L= *_i32(a,uint32(b)+72)
ax=8
N=int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(ax)%32))^base.I32_rotr(L,ax)
ay=1073741824
if uint32(ay)<=uint32(s){goto l
}
t=s
m:O=N+int32(uint32(t+15)>>4)
if uint32(N)<=uint32(O){goto n
}
bt=int32(*_u8(a,uint32(b)+71))
az=bt+1
*_u8(a,uint32(b)+71)=uint8(az)
bu=int32(*_u8(a,uint32(b)+70))
g=8
aA=bu+int32(uint32(az)>>(uint(g)%32))
*_u8(a,uint32(b)+70)=uint8(aA)
bv=int32(*_u8(a,uint32(b)+69))
aB=bv+int32(uint32(aA)>>(uint(g)%32))
*_u8(a,uint32(b)+69)=uint8(aB)
bw=int32(*_u8(a,uint32(b)+68))
aC=bw+int32(uint32(aB)>>(uint(g)%32))
*_u8(a,uint32(b)+68)=uint8(aC)
bx=int32(*_u8(a,uint32(b)+67))
aD=bx+int32(uint32(aC)>>(uint(g)%32))
*_u8(a,uint32(b)+67)=uint8(aD)
by=int32(*_u8(a,uint32(b)+66))
aE=by+int32(uint32(aD)>>(uint(g)%32))
*_u8(a,uint32(b)+66)=uint8(aE)
bz=int32(*_u8(a,uint32(b)+65))
aF=bz+int32(uint32(aE)>>(uint(g)%32))
*_u8(a,uint32(b)+65)=uint8(aF)
bA=int32(*_u8(a,uint32(b)+64))
aG=bA+int32(uint32(aF)>>(uint(g)%32))
*_u8(a,uint32(b)+64)=uint8(aG)
bB=int32(*_u8(a,uint32(b)+63))
aH=bB+int32(uint32(aG)>>(uint(g)%32))
*_u8(a,uint32(b)+63)=uint8(aH)
bC=int32(*_u8(a,uint32(b)+62))
aI=bC+int32(uint32(aH)>>(uint(g)%32))
*_u8(a,uint32(b)+62)=uint8(aI)
bD=int32(*_u8(a,uint32(b)+61))
aJ=bD+int32(uint32(aI)>>(uint(g)%32))
*_u8(a,uint32(b)+61)=uint8(aJ)
bE=int32(*_u8(a,uint32(b)+60))
bF=bE+int32(uint32(aJ)>>(uint(g)%32))
*_u8(a,uint32(b)+60)=uint8(bF)
if O!=0{goto o
}
aK=t
p:j=aK
u=0
q:aL=8
*_i32(a,uint32(b)+72)=int32(uint32((base.I32_rotr(u,int32(16))^u)&-16711936)>>(uint(aL)%32))^base.I32_rotr(u,aL)
bG= *_i32(a,uint32(b)+4)
bH=Fn18035(m,bG,r,l+12,r,j)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{h=i
goto b
}
bJ= *_i32(a,uint32(l)+12)
if bJ!=j{h=i
goto b
}
aM=s-j
if aM!=0{r=r+j
s=aM
goto k
}
v=0
bK=Fn22162(m,l0,o,p,v,v,v,v)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
h=bK
b:m.G0=l+16
return h
a:return 0
d:af=1
goto e
f:ag=0
goto g
h:e=255
ai=w&e+1
*_u8(a,uint32(b)+75)=uint8(ai)
f=8
aj=x&e+int32(uint32(ai)>>(uint(f)%32))
*_u8(a,uint32(b)+74)=uint8(aj)
ak=y&e+int32(uint32(aj)>>(uint(f)%32))
*_u8(a,uint32(b)+73)=uint8(ak)
al=z&e+int32(uint32(ak)>>(uint(f)%32))
*_u8(a,uint32(b)+72)=uint8(al)
am=A&e+int32(uint32(al)>>(uint(f)%32))
*_u8(a,uint32(b)+71)=uint8(am)
an=B&e+int32(uint32(am)>>(uint(f)%32))
*_u8(a,uint32(b)+70)=uint8(an)
ao=C&e+int32(uint32(an)>>(uint(f)%32))
*_u8(a,uint32(b)+69)=uint8(ao)
ap=D&e+int32(uint32(ao)>>(uint(f)%32))
*_u8(a,uint32(b)+68)=uint8(ap)
aq=E&e+int32(uint32(ap)>>(uint(f)%32))
*_u8(a,uint32(b)+67)=uint8(aq)
ar=F&e+int32(uint32(aq)>>(uint(f)%32))
*_u8(a,uint32(b)+66)=uint8(ar)
as=G&e+int32(uint32(ar)>>(uint(f)%32))
*_u8(a,uint32(b)+65)=uint8(as)
at=H&e+int32(uint32(as)>>(uint(f)%32))
*_u8(a,uint32(b)+64)=uint8(at)
au=I&e+int32(uint32(at)>>(uint(f)%32))
*_u8(a,uint32(b)+63)=uint8(au)
av=J&e+int32(uint32(au)>>(uint(f)%32))
*_u8(a,uint32(b)+62)=uint8(av)
aw=K&e+int32(uint32(av)>>(uint(f)%32))
*_u8(a,uint32(b)+61)=uint8(aw)
bn=ah+int32(uint32(aw)>>(uint(f)%32))
*_u8(a,uint32(b)+60)=uint8(bn)
q=0
bo=Fn22162(m,l0,o,p,q,q,q,q)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
h=bo
goto b
i:base.MemoryFill(m,l1,int32(0),l2)
goto j
l:t=ay
goto m
n:j=t
u=O
goto q
o:aK=0-N<<4
goto p
}
func Fn22768(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aK,aL,aM,aN,b,aC,h,ai,i,z,aj,ak,al,am,an,e int32
var A,Q,B,f,C,R,D,E,ao,ap,aq,ar,F,G,H,I int32
var as,at,au,av,J,K,L,N,aw,ax,ay,O,j,k,c,l int32
var S,n,g,o,T,p,q,r,s,t,u,v,w,x,y,P int32
var az,aA,aD,d,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,aE,aB,aF,aG,aH,aI,aJ int32
if l2!=0{aK= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(l0)+4)
aM= *_i32(a,uint32(l0)+8)
aN= *_i32(a,uint32(l0)+12)
b=l1
aC=l2
h=aL
ai=aK
i=aM
z=aN
for{aj= *_i32(a,uint32(b+12))
ak= *_i32(a,uint32(b+4))
al= *_i32(a,uint32(b+8))
am= *_i32(a,uint32(b))
an= *_i32(a,uint32(b+16))
e=3
A=base.I32_rotl(am+((i^z)&h^z+ai),e)
Q=7
B=base.I32_rotl(z+ak+(A&(h^i)^i),Q)
f=11
C=base.I32_rotl(i+al+(B&(A^h)^h),f)
R=19
D=base.I32_rotl(h+aj+(C&(A^B)^A),R)
E=base.I32_rotl(an+A+(D&(C^B)^B),e)
ao= *_i32(a,uint32(b+32))
ap= *_i32(a,uint32(b+28))
aq= *_i32(a,uint32(b+24))
ar= *_i32(a,uint32(b+20))
F=base.I32_rotl(B+ar+(E&(D^C)^C),Q)
G=base.I32_rotl(C+aq+(F&(D^E)^D),f)
H=base.I32_rotl(D+ap+(G&(F^E)^E),R)
I=base.I32_rotl(E+ao+(H&(G^F)^F),e)
as= *_i32(a,uint32(b+48))
at= *_i32(a,uint32(b+44))
au= *_i32(a,uint32(b+40))
av= *_i32(a,uint32(b+36))
J=base.I32_rotl(F+av+(I&(G^H)^G),Q)
K=base.I32_rotl(G+au+(J&(H^I)^H),f)
L=base.I32_rotl(H+at+(K&(J^I)^I),R)
N=base.I32_rotl(I+as+(L&(J^K)^J),e)
aw= *_i32(a,uint32(b+60))
ax= *_i32(a,uint32(b+56))
ay= *_i32(a,uint32(b+52))
O=base.I32_rotl(J+ay+(N&(L^K)^K),Q)
j=base.I32_rotl(K+ax+(O&(L^N)^L),f)
k=base.I32_rotl(L+aw+(j&(N^O)^N),R)
c=1518500249
l=base.I32_rotl(am+N+(k&(j|O)|j&O)+c,e)
S=5
n=base.I32_rotl(O+an+(l&(j|k)|j&k)+c,S)
g=9
o=base.I32_rotl(j+ao+(n&(l|k)|l&k)+c,g)
T=13
p=base.I32_rotl(k+as+(o&(n|l)|n&l)+c,T)
q=base.I32_rotl(ak+l+(p&(n|o)|n&o)+c,e)
r=base.I32_rotl(n+ar+(q&(p|o)|p&o)+c,S)
s=base.I32_rotl(o+av+(r&(p|q)|p&q)+c,g)
t=base.I32_rotl(p+ay+(s&(r|q)|r&q)+c,T)
u=base.I32_rotl(al+q+(t&(r|s)|r&s)+c,e)
v=base.I32_rotl(r+aq+(u&(t|s)|t&s)+c,S)
w=base.I32_rotl(s+au+(v&(t|u)|t&u)+c,g)
x=base.I32_rotl(t+ax+(w&(v|u)|v&u)+c,T)
y=base.I32_rotl(aj+u+(x&(v|w)|v&w)+c,e)
P=base.I32_rotl(v+ap+(y&(x|w)|x&w)+c,S)
az=base.I32_rotl(w+at+(P&(x|y)|x&y)+c,g)
aA=base.I32_rotl(x+aw+(az&(P|y)|P&y)+c,T)
aD=aA^az
d=1859775393
U=base.I32_rotl(am+y+(aD^P)+d,e)
V=base.I32_rotl(P+ao+(U^aD)+d,g)
W=base.I32_rotl(az+an+(V^(U^aA))+d,f)
X=15
Y=base.I32_rotl(aA+as+(V^U^W)+d,X)
Z=base.I32_rotl(al+U+(W^V^Y)+d,e)
aa=base.I32_rotl(V+au+(W^Y^Z)+d,g)
ab=base.I32_rotl(W+aq+(aa^(Y^Z))+d,f)
ac=base.I32_rotl(Y+ax+(aa^Z^ab)+d,X)
ad=base.I32_rotl(ak+Z+(ab^aa^ac)+d,e)
ae=base.I32_rotl(aa+av+(ab^ac^ad)+d,g)
af=base.I32_rotl(ab+ar+(ae^(ac^ad))+d,f)
ag=base.I32_rotl(ac+ay+(ae^ad^af)+d,X)
ah=base.I32_rotl(aj+ad+(af^ae^ag)+d,e)
aE=ai+ah
*_i32(a,uint32(l0))=aE
aB=base.I32_rotl(ae+at+(af^ag^ah)+d,g)
aF=aB+z
*_i32(a,uint32(l0)+12)=aF
aG=base.I32_rotl(af+ap+(ag^ah^aB)+d,f)
aH=aG+i
*_i32(a,uint32(l0)+8)=aH
aI=base.I32_rotl(ag+aw+(aB^ah^aG)+d,X)+h
*_i32(a,uint32(l0)+4)=aI
aJ=aC-1
if aJ!=0{b=b- -64
aC=aJ
h=aI
ai=aE
i=aH
z=aF
continue
}
break
break
}
}else{}
return
}
func Fn22879(m*base.Module,l0 int32,l1 int32){a:=m.M
var bn,bo,bp,bq,br,L,N,bs,bt,bu,bv,l,O,P,bw,bx int32
var by,bz,n,o,p,q,r,i,s,Q,R,j,t,bA,bB,u int32
var S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,v int32
var w,x,y,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,b,av,aw,c,ax,ay,az,aA,aB,aC,aD,d,aE,aF,e int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,z,A,B,aY,aZ,a0,a1,a2,a3,a4,a5,C,D,E int32
var a6,a7,a8,a9,ba,bb,bc,F,G,H,bd,be,bf,bg,bh,bi int32
var I,J,K,bj,bk,k,f,bl,bm,bC,bD,bE,bF int32
var bG,bH,bI,bJ,g,h int64
_,_,_=bx,bA,bC
bn=m.G0
bo=m.G4
if bn-bo<65536{goto d
}
bp=m.G0
m.G0=bp-32
bq=Fn22857(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto e
}
b:bF=m.G0
m.G0=bF+32
return
d:base.Wasm_trap_unreachable()
for{}
f:bs= *(*int32)(unsafe.Add(a,_consts[93]))
if bs!=0{goto g
}
bu=Fn22857(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto h
}
bI= *(*int64)(unsafe.Add(a,_consts[126]))
*(*int64)(unsafe.Add(a,_consts[93]))=bI
bJ= *(*int64)(unsafe.Add(a,_consts[127]))
*(*int64)(unsafe.Add(a,_consts[103]))=bJ
l= *(*int32)(unsafe.Add(a,_consts[128]))
if l!=0{goto i
}
j:g=0
*(*int64)(unsafe.Add(a,_consts[95]))=g
*(*int64)(unsafe.Add(a,_consts[105]))=g
*(*int64)(unsafe.Add(a,_consts[97]))=g
*(*int64)(unsafe.Add(a,_consts[102]))=g
*(*int64)(unsafe.Add(a,_consts[96]))=g
O=0
*(*int32)(unsafe.Add(a,_consts[104]))=O
n=O
c: *(*int32)(unsafe.Add(a,_consts[108]))=n
o=0
*(*uint8)(unsafe.Add(a,_consts[94]))=uint8(o)
*(*int32)(unsafe.Add(a,_consts[95]))=o
p=o
k:q=p&255
if uint32(q)<uint32(l0){goto l
}
f=l0
bl=l1
bm=q
m:if f!=0{goto n
}
o:bC=28167060
bD=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
bE=bD-f
*(*uint8)(unsafe.Add(a,_consts[94]))=uint8(bE)
goto b
a:return
e:L=0
if l1!=0{goto p
}
N=L
q:if N!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[93]))=0
goto b
p:N=base.B2i32(L<l0)
goto q
g:bt=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
p=bt
goto k
i:P= *(*int32)(unsafe.Add(a,_consts[129]))
if P!=0{goto r
}
bw= *_i32(a,uint32(l)+56)
bx=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,l,44,28166948)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[95]))
n=bz
goto c
h:bG= *(*int64)(unsafe.Add(a,_consts[127]))
*(*int64)(unsafe.Add(a,_consts[103]))=bG
bH= *(*int64)(unsafe.Add(a,_consts[126]))
*(*int64)(unsafe.Add(a,_consts[93]))=bH
goto j
r:h=0
*(*int64)(unsafe.Add(a,_consts[100]))=h
*(*int64)(unsafe.Add(a,_consts[109]))=h
*(*int64)(unsafe.Add(a,_consts[101]))=h
*(*int64)(unsafe.Add(a,_consts[106]))=h
*(*int64)(unsafe.Add(a,_consts[98]))=h
*(*int32)(unsafe.Add(a,_consts[96]))=P
n=0
goto c
l:r=l0
i=l1
s=q
Q=base.B2i32(p&255==0)
s:if Q&1==0{goto t
}
j=r
t=i
u:bA=28166980
bB= *(*int32)(unsafe.Add(a,_consts[95]))
u=bB+1
*(*int32)(unsafe.Add(a,_consts[95]))=u
S= *(*int32)(unsafe.Add(a,_consts[96]))
T= *(*int32)(unsafe.Add(a,_consts[93]))
U= *(*int32)(unsafe.Add(a,_consts[97]))
V= *(*int32)(unsafe.Add(a,_consts[98]))
W= *(*int32)(unsafe.Add(a,_consts[99]))
X= *(*int32)(unsafe.Add(a,_consts[100]))
Y= *(*int32)(unsafe.Add(a,_consts[101]))
Z= *(*int32)(unsafe.Add(a,_consts[102]))
aa= *(*int32)(unsafe.Add(a,_consts[103]))
ab= *(*int32)(unsafe.Add(a,_consts[104]))
ac= *(*int32)(unsafe.Add(a,_consts[105]))
ad= *(*int32)(unsafe.Add(a,_consts[106]))
ae= *(*int32)(unsafe.Add(a,_consts[107]))
af= *(*int32)(unsafe.Add(a,_consts[108]))
ag= *(*int32)(unsafe.Add(a,_consts[109]))
v=S
w=Z
x=V
y=ad
ah=T
ai=u
aj=U
ak=W
al=X
am=aa
an=ac
ao=af
ap=ag
aq=Y
ar=ab
as=ae
at=10
v:au=y+as
b=16
av=base.I32_rotl(ao^au,b)
aw=av+ap
c=12
ax=base.I32_rotl(aw^y,c)
ay=ax+au
az=v+ah
aA=base.I32_rotl(ai^az,b)
aB=aA+aj
aC=base.I32_rotl(aB^v,c)
aD=aC+az
d=8
aE=base.I32_rotl(aD^aA,d)
aF=aE+aB
e=7
aG=base.I32_rotl(aF^aC,e)
aH=ay+aG
aI=w+am
aJ=base.I32_rotl(ar^aI,b)
aK=aJ+an
aL=base.I32_rotl(aK^w,c)
aM=aL+aI
aN=base.I32_rotl(aM^aJ,d)
aO=base.I32_rotl(aH^aN,b)
aP=x+ak
aQ=base.I32_rotl(al^aP,b)
aR=aQ+aq
aS=base.I32_rotl(aR^x,c)
aT=aS+aP
aU=base.I32_rotl(aT^aQ,d)
aV=aU+aR
aW=aO+aV
aX=base.I32_rotl(aW^aG,c)
z=aX+aH
A=base.I32_rotl(z^aO,d)
B=A+aW
aY=base.I32_rotl(B^aX,e)
aZ=base.I32_rotl(av^ay,d)
a0=aZ+aw
a1=base.I32_rotl(a0^ax,e)
a2=a1+aM
a3=base.I32_rotl(a2^aU,b)
a4=a3+aF
a5=base.I32_rotl(a4^a1,c)
C=a5+a2
D=base.I32_rotl(C^a3,d)
E=D+a4
a6=base.I32_rotl(E^a5,e)
a7=aK+aN
a8=base.I32_rotl(a7^aL,e)
a9=a8+aT
ba=base.I32_rotl(a9^aE,b)
bb=ba+a0
bc=base.I32_rotl(bb^a8,c)
F=bc+a9
G=base.I32_rotl(F^ba,d)
H=G+bb
bd=base.I32_rotl(H^bc,e)
be=base.I32_rotl(aS^aV,e)
bf=be+aD
bg=base.I32_rotl(aZ^bf,b)
bh=bg+a7
bi=base.I32_rotl(bh^be,c)
I=bi+bf
J=base.I32_rotl(I^bg,d)
K=J+bh
bj=base.I32_rotl(K^bi,e)
bk=at-1
if bk!=0{v=aY
w=bd
x=bj
y=a6
ah=I
ai=G
aj=E
ak=F
al=D
am=C
an=K
ao=J
ap=H
aq=B
ar=A
as=z
at=bk
goto v
}
k=64
*(*uint8)(unsafe.Add(a,_consts[94]))=uint8(k)
*(*int32)(unsafe.Add(a,_consts[110]))=J+af
*(*int32)(unsafe.Add(a,_consts[111]))=A+ab
*(*int32)(unsafe.Add(a,_consts[112]))=D+X
*(*int32)(unsafe.Add(a,_consts[113]))=G+u
*(*int32)(unsafe.Add(a,_consts[114]))=H+ag
*(*int32)(unsafe.Add(a,_consts[115]))=K+ac
*(*int32)(unsafe.Add(a,_consts[116]))=B+Y
*(*int32)(unsafe.Add(a,_consts[117]))=E+U
*(*int32)(unsafe.Add(a,_consts[118]))=a6+ad
*(*int32)(unsafe.Add(a,_consts[119]))=bd+Z
*(*int32)(unsafe.Add(a,_consts[120]))=bj+V
*(*int32)(unsafe.Add(a,_consts[121]))=aY+S
*(*int32)(unsafe.Add(a,_consts[122]))=z+ae
*(*int32)(unsafe.Add(a,_consts[123]))=C+aa
*(*int32)(unsafe.Add(a,_consts[124]))=F+W
*(*int32)(unsafe.Add(a,_consts[125]))=I+T
if k<j{r=j
i=t
s=k
Q=0
goto s
}
f=j
bl=t
bm=k
goto m
t:if s!=0{goto w
}
x:R=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
j=r-R
t=i+R
goto u
w:base.MemoryCopy(m,i,int32(28166996),s)
goto x
n:base.MemoryCopy(m,bl,bm-f+28166996,f)
goto o
}
func Fn24405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aP,aQ,aR,b,T,aS,aT,aU,U,c,aV,aW,V,i,aX,s int32
var W,aY,aZ,a0,y,a1,a2,a3,j,a4,a5,X,a6,a7,a8,a9 int32
var ba,bb,z,bc,bd,be,A,Y,Z,B,bf,C,D,aa,k,bg int32
var bh,bi,bj,bk,bl,ab,E,t,bm,d,bn,ac,bo,ad,bp,u int32
var bq,ae,br,bs,af,v,ag,ah,ai,bt,w,bu,bv,bw,g,bx int32
var by,aj,ak,f,F,bz,l,bA,bB,al,bC,am,bD,bE,bF,bG int32
var x,bH,bI,bJ,bK,G,an,bL,bM,ao,bN,bO,bP,bQ,bR,bS int32
var bT,H,n,bU,bV,bW,bX,ap,bY,bZ,b0,aq,b1,b2,b3,b4 int32
var o,I,b5,b6,J,ar,as,at,K,b7,au,b8,b9,av,ca,aw int32
var cb,cc,ax,ay,cd,ce,az,cf,cg,ch,ci,e,cj,ck,p int32
var aA,cl,cm,L,aB,N,aC,aD,aE,aF,aG,O,aH,P,aI,aJ int64
var Q,aK,aL,q,r,aM,aN,R,h,S,aO int64
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto w
}
aR=m.G0
b=aR-144
m.G0=b
if 1<uint32(l1){goto x
}
T= *_i32(a,uint32(l0)+16)
aS= *_i32(a,uint32(T)+36)
aT=int32(*_u8(a,uint32(aS)+24))
if aT&16!=0{goto y
}
U=2
c= *_i32(a,uint32(T+l1<<(uint(U)%32))+192)
if c==0{goto z
}
aW=int32(*_u8(a,uint32(c)+17))
V=aW&1
*_u8(a,uint32(l3))=uint8(V)
if V!=0{goto A
}
i=b+68
aX=0
*_u16(a,uint32(i)+24)=uint16(aX)
*_i64(a,uint32(i)+16)= -1
*_i64(a,uint32(i)+8)=8589934592
*_i32(a,uint32(i)+4)=b+92
*_i32(a,uint32(i))=b+84
s=b+52
W=b+96
aA=0
*_i64(a,uint32(s)+8)=aA
*_i64(a,uint32(s))=aA
if W==0{goto n
}
*_i32(a,uint32(s)+8)=5
*_i32(a,uint32(s))=W
n:aY=int32(*_u8(a,uint32(l3)))
if aY!=0{goto B
}
aZ=Fn24330(m,l0,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto o
}
y=Fn24336(m,l0,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if y==81{goto o
}
if y!=0{e=y
goto b
}
o:a2= *_i32(a,uint32(c))
a3= *_i32(a,uint32(a2)+16)
j=m.T0[a3].(func(*base.Module,int32,int32,int32)int32)(m,c,l0,l3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(l0)+1075))
if a5&64==0{goto g
}
X= *_i32(a,uint32(l0)+2064)
if X!=0{goto C
}
D:a7= *_i32(a,uint32(c))
a8= *_i32(a,uint32(a7)+8)
if a8<=0{goto g
}
a9=int32(*_u8(a,uint32(l3)))
*_i32(a,uint32(b)+40)=a9
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=l2
Fn24491(m,l0,c,9093458,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g:if j==0{goto E
}
bM=int32(*_u8(a,uint32(l0)+1075))
if bM&64==0{goto h
}
ao= *_i32(a,uint32(l0)+2064)
if ao!=0{goto F
}
G:bO= *_i32(a,uint32(c))
bP= *_i32(a,uint32(bO)+8)
if bP<=0{goto h
}
*_i32(a,uint32(b)+16)=j
Fn24491(m,l0,c,9102380,b+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
h:Fn24298(m,l0,l1,8519536)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if l1!=0{e=j
goto b
}
bS= *_i32(a,uint32(l0)+16)
Fn24315(m,l0,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e=j
b:Fn24995(m,b+68)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn24990(m,b+52)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
p=e
d:m.G0=b+144
return p
w:base.Wasm_trap_unreachable()
for{}
x:p=43
goto d
y:aU=1
*_u8(a,uint32(l3))=uint8(aU)
p=0
goto d
z:aV=0
*_u8(a,uint32(l3))=uint8(aV)
p=U
goto d
A:p=0
goto d
H:e=7
goto b
B:e=0
goto b
a:return 0
C:a6= *_i32(a,uint32(X)+4)
if a6<=0{goto g
}
goto D
I:if l2==0{goto J
}
H=l0+1096
Fn25425(m,H)
a=m.M
L=0
n= *_i32(a,uint32(l0)+16)
if n==0{goto p
}
aB= *_i64(a,uint32(n)+224)
if 0<aB{goto q
}
bU= *_i32(a,uint32(n)+232)
if bU<=0{goto p
}
if aB!=0{goto q
}
h=0
e:ap=Fn24334(m,c,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if h<0{goto K
}
b0=int32(*_u8(a,uint32(l0)+1075))
if b0&64==0{goto i
}
aq= *_i32(a,uint32(l0)+2064)
if aq!=0{goto L
}
M:b2= *_i32(a,uint32(c))
b3= *_i32(a,uint32(b2)+8)
if b3<=0{goto i
}
Fn24491(m,l0,c,8794407,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
i:o=b+68
I=0
*_i32(a,uint32(o)+8)=I
b5= *_i32(a,uint32(o)+12)
if b5!=0{goto N
}
K=I
O:if K!=0{goto P
}
Q: *_i32(a,uint32(b+52)+4)=0
if ap!= -1{goto R
}
S:b9= *_i32(a,uint32(l0)+16)
av=Fn24332(m,l0,b9,b+68)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if av!=0{e=av
goto b
}
aw=Fn24991(m,b+52,b+68)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aw!=0{e=aw
goto b
}
cc= *_i32(a,uint32(b)+52)
ax= *_i32(a,uint32(b)+56)
if ax!=0{goto T
}
S=10
U:if uint64(h)<uint64(S){goto V
}
aO=S
W:ay=Fn24987(m,cc,ax,aO)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=int32(*_u8(a,uint32(l0)+1075))
if ce&64==0{goto j
}
az= *_i32(a,uint32(l0)+2064)
if az!=0{goto X
}
r:cg= *_i32(a,uint32(c))
ch= *_i32(a,uint32(cg)+8)
if ch<=0{goto j
}
*_i32(a,uint32(b))=ay
Fn24491(m,l0,c,9104203,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
j:if 0<=ay{goto n
}
goto H
E:bb=int32(*_u8(a,uint32(l3)))
if bb!=1{goto I
}
z= *_i32(a,uint32(l0)+16)
if l1!=0{goto s
}
bc= *_i32(a,uint32(l0)+1580)
bd= *_i32(a,uint32(bc))
be= *_i32(a,uint32(bd)+24)
if be&1==0{goto s
}
A=0
if z==A{k=A
goto f
}
Y=0
Z= *_i32(a,uint32(z+Y)+192)
if Z==Y{k=A
goto f
}
B=Z
Y:bf= *_i32(a,uint32(B))
C= *_i32(a,uint32(bf)+4)
D=base.B2i32(C&10==2)
if C&10==2{k=D
goto f
}
if C&1!=0{k=D
goto f
}
aa= *_i32(a,uint32(B)+4)
if aa!=0{B=aa
goto Y
}
k=D
f:if k!=0{goto Z
}
Fn24486(m,l0,9256451,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e=2
goto b
t:ab= *_i32(a,uint32(l0)+16)
E=l0+1096
Fn25425(m,E)
a=m.M
cl= *_i64(a,uint32(E)+8)
*_i64(a,uint32(ab)+160)=cl
cm= *_i64(a,uint32(E))
*_i64(a,uint32(ab)+152)=cm
t=0
bm=m.G0
d=bm-128
m.G0=d
if l0==t{g=t
goto c
}
bn=int32(*_u8(a,uint32(l0)+1075))
if bn&64==0{g=t
goto c
}
ac= *_i32(a,uint32(l0)+2064)
if ac!=0{goto aa
}
ab:ad=Fn24322(m,c,l0,d+29,d+30)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if ad!=0{g=ad
goto c
}
u=0
bq=int32(*_u8(a,uint32(l0)+1075))
if bq&64==u{g=u
goto c
}
ae= *_i32(a,uint32(l0)+2064)
if ae!=0{goto ac
}
ad:bs=int32(*_u8(a,uint32(c)+16))
if bs==1{goto ae
}
af=9844351
af:v= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(v)+168)
if ag!=0{w=ag
goto k
}
ah= *_i32(a,uint32(v)+180)
if ah!=0{w=ah
goto k
}
ai= *_i32(a,uint32(v)+16)
if ai!=0{w=ai
goto k
}
bt= *_i32(a,uint32(v)+12)
w=bt
k: *_i32(a,uint32(d+16))=d+76
bu=int32(*_u16(a,uint32(d)+124))
*_i32(a,uint32(d+20))=bu
*_i32(a,uint32(d))=af
bv=int32(*_u16(a,uint32(d)+122))
*_i32(a,uint32(d)+12)=bv
*_i32(a,uint32(d)+4)=w+23
*_i32(a,uint32(d)+8)=d+30
Fn24489(m,l0,9603972,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
g=u
c:m.G0=d+128
Fn24298(m,l0,l1,9039235)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0)+16)
aj=by+l1<<2+192
ak= *_i32(a,uint32(aj))
if ak!=0{goto ag
}
ah:Fn24298(m,l0,l1,8697698)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
e=g
goto b
u:bk= *_i32(a,uint32(l0)+16)
Fn24315(m,l0,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto t
s:Fn24313(m,l0,z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if l1!=0{goto t
}
goto u
Z:bg= *_i32(a,uint32(l0)+16)
Fn24313(m,l0,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto u
aa:bo= *_i32(a,uint32(ac)+4)
if bo<=0{g=t
goto c
}
goto ab
ac:br= *_i32(a,uint32(ae)+4)
if br<=0{g=u
goto c
}
goto ad
ae:af=9606942
goto af
ag:f=ak
F=aj
ai:bz=int32(*_u8(a,uint32(f)+17))
if bz&1==0{goto v
}
l= *_i32(a,uint32(f))
bA=int32(*_u8(a,uint32(l)+4))
if bA&32==0{goto v
}
bB= *_i32(a,uint32(f)+4)
*_i32(a,uint32(F))=bB
al=0
*_i32(a,uint32(f)+4)=al
bC=int32(*_u8(a,uint32(l0)+1075))
if bC&64==al{x=l
goto l
}
am= *_i32(a,uint32(l0)+2064)
if am!=0{goto aj
}
ak:bE= *_i32(a,uint32(l)+8)
if bE<=0{x=l
goto l
}
Fn24491(m,l0,f,8658064,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(f))
x=bG
l:bH= *_i32(a,uint32(x)+12)
m.T0[bH].(func(*base.Module,int32,int32))(m,f,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bJ].(func(*base.Module,int32))(m,f)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
G=F
al:an= *_i32(a,uint32(G))
if an!=0{f=an
F=G
goto ai
}
goto ah
v:G=f+4
goto al
aj:bD= *_i32(a,uint32(am)+4)
if bD<=0{x=l
goto l
}
goto ak
F:bN= *_i32(a,uint32(ao)+4)
if bN<=0{goto h
}
goto G
J:e=0
goto b
m:h=R
goto e
p:bW= *_i32(a,uint32(l0)+8)
if 7<=uint32(bW){goto am
}
aF=0
aG= *_i64(a,uint32(l0)+960)
if aG<=aF{goto an
}
O=aG
ao:aH=Fn24820(m,l0,H,2)
a=m.M
if O==aH{goto ap
}
P=O-aH
aq:aI= *_i64(a,uint32(l0)+952)
if aI==0{q=aF
r=P
goto ar
}
aJ=P
Q=aI
as:aK=Fn24820(m,l0,H,1)
a=m.M
if aK==Q{goto at
}
aL=Q-aK
au:q=aL
r=aJ
ar:if r==0{goto av
}
if r<q{goto aw
}
aM=q
ax:if q==0{goto ay
}
aN=aM
az:R=aN
goto m
q:N= *_i64(a,uint32(n)+256)
if N<=0{R=L
goto m
}
bV=Fn24802(m,l0)
a=m.M
aC=Fn25426(m,bV,n+224)
a=m.M
if N==aC{goto aA
}
aD=N-aC
aB:h=aD
goto e
aA:aD= -1
goto aB
am:aE= *_i64(a,uint32(l0)+952)
if aE==0{goto aC
}
bX=int32(*_u8(a,uint32(l0)+1072))
if bX&1==0{aJ=L
Q=aE
goto as
}
R=L
goto m
aC:h=0
goto e
an:O=300000
goto ao
ap:P= -1
goto aq
at:aL= -1
goto au
av:h=q
goto e
aw:aM=r
goto ax
ay:aN=r
goto az
K:Fn24486(m,l0,8453283,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
e=28
goto b
L:b1= *_i32(a,uint32(aq)+4)
if b1<=0{goto i
}
goto M
N:b6= *_i32(a,uint32(o))
J=b6
ar=I
aD: *_i32(a,uint32(J))= -1
as=ar+1
at= *_i32(a,uint32(o)+12)
if uint32(as)<uint32(at){J=J+4
ar=as
goto aD
}
K=at
goto O
P:b7= *_i32(a,uint32(o)+4)
base.MemoryFill(m,b7,int32(0),K)
goto Q
R:au=Fn24996(m,l0,b+68,ap,2,1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if au!=0{e=au
goto b
}
goto S
T:S=1000
goto U
V:aO=h
goto W
X:cf= *_i32(a,uint32(az)+4)
if cf<=0{goto j
}
goto r
goto r
}
func Fn25741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,bh,g,e,U,I,bi,bj,bk,bl,bm,V,W,y,bn,X int32
var bo,bp,Y,bq,Z,br,aa,bs,bt,bu,ab,ac,c,d,J,h int32
var j,k,l,n,ad,z,ae,af,ag,o,A,ah,B,bv,ai,bw int32
var aj,bx,K,by,L,ak,C,al,bz,am,an,ao,ap,aq,bA,ar int32
var as,at,au,av,aw,D,N,ax,ay,az,aA,aB,E,p,aC,aD int32
var aE,aF,aG,aH,b,aI,aJ,aK,O,aL,f,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,q,aY,F,aZ,a0,a1,a2 int32
var a3,a4,P,a5,a6,Q,r,R,s,a7,t,G,u,v,w,H int64
var a8,x,a9,S,T,ba,bb,bc,bd,bB,bC,bD,be,bf,bg,bE int64
i=0
bh=m.G0
g=16
e=bh-g
U=int32(*_u8(a,uint32(l3)+3))
I=24
bi=int32(*_u16(a,uint32(l3)))
bj=int32(*_u8(a,uint32(l3)+2))
bk=int32(*_u8(a,uint32(l3)+13))
bl=int32(*_u8(a,uint32(l3)+15))
bm=int32(*_u8(a,uint32(l3)+14))
V=8
W=bk|(bl<<(uint(g)%32)&983040|bm<<(uint(V)%32))
y=5
bn=int32(*_u8(a,uint32(l3)+9))
X=bn<<(uint(V)%32)
bo=int32(*_u8(a,uint32(l3)+8))
bp=int32(*_u8(a,uint32(l3)+6))
Y=bp<<(uint(g)%32)
bq=int32(*_u8(a,uint32(l3)+7))
Z=((X|bo)<<12|int32(uint32(Y|bq<<(uint(I)%32))>>20))&67092735
br=int32(*_u16(a,uint32(l3)+4))
aa=((br|Y)<<6|int32(uint32(U)>>2))&67108611
bs=int32(*_u8(a,uint32(l3)+12))
bt=int32(*_u8(a,uint32(l3)+10))
bu=int32(*_u8(a,uint32(l3)+11))
ab=(bs<<18|int32(uint32(bt<<(uint(g)%32)|bu<<(uint(I)%32)|X)>>14))&66076671
if uint32(g)<=uint32(l2){goto c
}
ac=1
d:c=l1
d=l2
J=ac
h=i
j=i
k=i
l=i
n=i
a:if J==0{goto e
}
if d==0{goto f
}
ag=d&3
if 4<=uint32(d){goto g
}
ak=0
h:C=ak
al=ag
i:bz=int32(*_u8(a,uint32(c+C)))
*_u8(a,uint32(C+e))=uint8(bz)
am=1
an=C+am
ao=al-am
if ao!=0{C=an
al=ao
goto i
}
ap=an-1
j:aq=d+e
bA=1
*_u8(a,uint32(aq))=uint8(bA)
if 13<uint32(ap){goto b
}
ar=14
as=ar-d
if uint32(as)<=uint32(ar){goto k
}
at=0
l:au=at+1
if au==0{goto b
}
base.MemoryFill(m,aq+1,int32(0),au)
b:av= *_i32(a,uint32(e)+12)
aw= *_i32(a,uint32(e))
D=67108863
a5=int64(*_u32(a,uint32(e)+4))
a6=int64(*_u32(a,uint32(e)+8))
Q=32
N=c
ax=aw&D+h
ay=int32(uint32(av)>>8)+j
az=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aw)|a5<<(uint(Q)%64))>>26))&D+n
aA=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(av)<<(uint(Q)%64)|a6)>>14))&D+k
aB=base.I32_wrap_i64(int64(uint64(a5|a6<<(uint(Q)%64))>>20))&D+l
E=0
m:r=base.I64_extend_i32_u(aA)
R=base.I64_extend_i32_u(ab*y)
s=base.I64_extend_i32_u(ay)
a7=base.I64_extend_i32_u(Z*y)
t=base.I64_extend_i32_u(aB)
G=base.I64_extend_i32_u(W*y)
u=base.I64_extend_i32_u(az)
v=base.I64_extend_i32_u(U<<(uint(I)%32)&50331648|(bi|bj<<(uint(g)%32)))
w=base.I64_extend_i32_u(ax)
H=base.I64_extend_i32_u(aa)
a8=r*a7+s*base.I64_extend_i32_u(aa*y)+t*R+G*u+v*w
x=26
a9=r*R+s*a7+t*G+u*v+w*H+int64(uint64(a8)>>(uint(x)%64))
p=67108863
aC=base.I32_wrap_i64(a9)&p
S=base.I64_extend_i32_u(Z)
T=4294967295
ba=r*G+s*R+t*v+u*H+w*S+int64(uint64(a9)>>(uint(x)%64))&T
aD=base.I32_wrap_i64(ba)&p
bb=base.I64_extend_i32_u(ab)
bc=r*v+s*G+t*H+S*u+w*bb+int64(uint64(ba)>>(uint(x)%64))&T
aE=base.I32_wrap_i64(bc)&p
bd=r*H+s*v+t*S+bb*u+w*base.I64_extend_i32_u(W)+int64(uint64(bc)>>(uint(x)%64))&T
aF=base.I32_wrap_i64(bd)&p
aG=base.I32_wrap_i64(int64(uint64(bd)>>(uint(x)%64)))*5+base.I32_wrap_i64(a8)&p
if 15<uint32(E){goto n
}
c=N
d=E
J=1
h=aG
j=aF
k=aE
l=aD
n=aC
goto a
c:ac=0
goto d
n:c=N
d=E
J=0
h=aG
j=aF
k=aE
l=aD
n=aC
goto a
f:bB=int64(*_u32(a,uint32(l3)+28))
bC=int64(*_u32(a,uint32(l3)+24))
bD=int64(*_u32(a,uint32(l3)+20))
aH= *_i32(a,uint32(l3)+16)
b=26
aI=int32(uint32(h)>>(uint(b)%32))+n
aJ=int32(uint32(aI)>>(uint(b)%32))+l
aK=int32(uint32(aJ)>>(uint(b)%32))+k
O=int32(uint32(aK)>>(uint(b)%32))+j
aL=5
f=67108863
aM=int32(uint32(O)>>(uint(b)%32))*aL+h&f
aN=aM&f
aO=aN+aL
aP=aI&f+int32(uint32(aM)>>(uint(b)%32))
aQ=int32(uint32(aO)>>(uint(b)%32))+aP
aR=aJ&f
aS=int32(uint32(aQ)>>(uint(b)%32))+aR
aT=aK&f
aU=int32(uint32(aS)>>(uint(b)%32))+aT
aV=int32(uint32(aU)>>(uint(b)%32))+O&f
aW=aV-67108864
aX=31
q=aW>>(uint(aX)%32)
aY=int32(uint32(aW)>>(uint(aX)%32))-1
F=aY&f
aZ=q&aP|F&aQ
a0=aH+(aZ<<(uint(b)%32)|(aO&F|q&aN))
*_i32(a,uint32(l0))=a0
a1=q&aR|F&aS
be=base.I64_extend_i32_u(base.B2i32(uint32(a0)<uint32(aH)))+(bD+base.I64_extend_i32_u(a1<<20|int32(uint32(aZ)>>6)))
*_u32(a,uint32(l0)+4)=uint32(be)
a2=aT&q|F&aU
bf=32
bg=bC+base.I64_extend_i32_u(a2<<14|int32(uint32(a1)>>12))+int64(uint64(be)>>(uint(bf)%64))
*_u32(a,uint32(l0)+8)=uint32(bg)
bE=bB+base.I64_extend_i32_u((aY&aV|q&O)<<8|int32(uint32(a2)>>18))+int64(uint64(bg)>>(uint(bf)%64))
*_u32(a,uint32(l0)+12)=uint32(bE)
return
e:ad= *_i32(a,uint32(c))
z=67108863
ae= *_i32(a,uint32(c)+12)
a3=int64(*_u32(a,uint32(c)+4))
a4=int64(*_u32(a,uint32(c)+8))
P=32
af=16
N=c+af
ax=ad&z+h
ay=j+int32(uint32(ae)>>8)+16777216
az=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ad)|a3<<(uint(P)%64))>>26))&z+n
aA=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ae)<<(uint(P)%64)|a4)>>14))&z+k
aB=base.I32_wrap_i64(int64(uint64(a3|a4<<(uint(P)%64))>>20))&z+l
E=d-af
goto m
g:o= -1
o:A=o+e
ah=1
B=c+o
bv=int32(*_u8(a,uint32(B+ah)))
*_u8(a,uint32(A+ah))=uint8(bv)
ai=2
bw=int32(*_u8(a,uint32(B+ai)))
*_u8(a,uint32(A+ai))=uint8(bw)
aj=3
bx=int32(*_u8(a,uint32(B+aj)))
*_u8(a,uint32(A+aj))=uint8(bx)
K=4
by=int32(*_u8(a,uint32(B+K)))
*_u8(a,uint32(A+K))=uint8(by)
L=o+K
if 0-d&-4+L!= -1{o=L
goto o
}
if ag==0{ap=L
goto j
}
ak=o+5
goto h
k:at=as
goto l
}
func Fn30576(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,bi,bj,bk,b,A,k,c,ax,bl,bm,R,bn,bo,bp,bq int32
var br,bs,S,ay,az,bt,T,bu,B,bv,q,bw,g,U,V,W int32
var X,aA,C,h,Y,d,bx,by,aB,Z,D,E,aa,aC,ab,aD int32
var aE,aF,aG,bz,bA,bB,ac,i,f,j,aH,bC,bD,bE,bF,bG int32
var bH,aI,ad,aJ,aK,aL,bI,bJ,bK,bL,aM,ae,aN,aO,aP,aQ int32
var aR,af,aS,aT,ag,l,ah,r,n,bM,ai,bN,bO,bP,bQ,bR int32
var aU,s,aV,F,aj,aW,bS,t,u,G,aX,ak,al,H,aY,aZ int32
var a0,a1,a2,I,v,J,am,an,ao,w,a3,K,bT,ap,bU,bV int32
var bW,bX,bY,a4,x,a5,L,aq,a6,bZ,y,z,a7,a8,a9,ar int32
var as,at,b0,b1,ba,bb,b2,e,N,bc,au,bd,b3,be,b4,bf int32
var av,o,bg,b5,O,P,b6,aw,b7,b8,bh,p int32
var b9,ca int64
Q=0
bi=m.G0
bj=m.G4
if bi-bj<65536{goto k
}
bk=m.G0
b=bk-288
m.G0=b
A= *_i32(a,uint32(l0)+412)
k= *_i32(a,uint32(l0)+404)
c= *_i32(a,uint32(l0)+444)
ax= *_i32(a,uint32(l0)+276)
if ax==0{goto l
}
bl= *_i32(a,uint32(c)+48)
if bl!=0{B=ax
goto d
}
bm= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=0
R= *_i32(a,uint32(l0)+440)
bn= *_i32(a,uint32(R)+24)
bo=base.I32_div_s(bm,int32(8))
*_i32(a,uint32(R)+24)=bn+bo
bp= *_i32(a,uint32(R)+8)
bq=m.T0[bp].(func(*base.Module,int32)int32)(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{p=Q
goto c
}
bs= *_i32(a,uint32(l0)+328)
if 0<bs{goto m
}
n: *_i32(a,uint32(c)+28)=0
T= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(c)+48)=T
bu= *_i32(a,uint32(l0)+416)
if bu!=0{B=T
goto d
}
*_i32(a,uint32(c)+16)=0
B=T
d:bv= *_i32(a,uint32(c)+16)
if bv==0{goto o
}
ba=B
p:bb=1
if ba==0{p=bb
goto c
}
b2= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=b2-1
p=bb
c:m.G0=b+288
return p
k:base.Wasm_trap_unreachable()
for{}
l:B=0
goto d
a:return 0
m:S=c+32
ay=0
q: *_i32(a,uint32(S))=0
az=ay+1
bt= *_i32(a,uint32(l0)+328)
if az<bt{S=S+4
ay=az
goto q
}
goto n
b:N=0
if e<=N{p=N
goto c
}
bc=e&3
if bc!=0{goto r
}
av=e
s:if uint32(e)<4{p=N
goto c
}
o=av<<2+b-16
bg=av+4
t:b5= *_i32(a,uint32(o+12))
O=1
P=0
*_u16(a,uint32(g+b5<<(uint(O)%32)))=uint16(P)
b6= *_i32(a,uint32(o+8))
*_u16(a,uint32(g+b6<<(uint(O)%32)))=uint16(P)
aw=4
b7= *_i32(a,uint32(o+aw))
*_u16(a,uint32(g+b7<<(uint(O)%32)))=uint16(P)
b8= *_i32(a,uint32(o))
*_u16(a,uint32(g+b8<<(uint(O)%32)))=uint16(P)
bh=bg-aw
if aw<bh{o=o-16
bg=bh
goto t
}
p=N
goto c
o:q=int32(1)<<(uint(A)%32)
*_i32(a,uint32(b)+284)=l0
bw= *_i32(a,uint32(l0)+24)
b9= *_i64(a,uint32(bw))
*_i64(a,uint32(b)+268)=b9
g= *_i32(a,uint32(l1))
U= *_i32(a,uint32(c)+24)
V= *_i32(a,uint32(c)+20)
W= *_i32(a,uint32(l0)+400)
X= *_i32(a,uint32(c)+28)
if X!=0{goto h
}
if k<W{goto h
}
aA= *_i32(a,uint32(c)+68)
C=U
h=W
Y=V
d=Q
u:if C<=7{goto v
}
D=C
E=Y
w:aa=8
aC= *_i32(a,uint32(aA+148+int32(uint32(E)>>(uint(D-aa)%32))&255<<2))
ab=aC>>(uint(aa)%32)
if aa<ab{aD=D
aE=E
aF=ab
goto i
}
ac=aC&255
i=E
f=D-ab
x:j=int32(uint32(ac)>>4)
switch ac&15{case 0:goto y
case 1:goto z
default:}
aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH)+20)=118
bC= *_i32(a,uint32(aH)+4)
m.T0[bC].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
z:if f<=0{goto A
}
aI=f
ad=i
B:aJ=1
aK=aI-aJ
if int32(uint32(ad)>>(uint(aK)%32))&aJ!=0{goto C
}
aL=int32(-1)<<(uint(A)%32)
D:aQ=aK
aR=ad
af=aL
E:if k<h{goto F
}
aS=k
G:aT=aS+1
ag=h<<2+25722816
l=aQ
ah=h
r=aR
n=j
H:bM= *_i32(a,uint32(ag))
ai=g+bM<<1
bN=int32(*_u16(a,uint32(ai)))
if bN!=0{goto I
}
if n<=0{goto J
}
t=l
u=r
G=n-1
e:aX=ah+1
if aT!=aX{ag=ag+4
l=t
ah=aX
r=u
n=G
goto H
}
ak=t
al=u
H=aT
K:if af!=0{goto L
}
a1=d
M:if H<k{C=ak
h=H+1
Y=al
d=a1
goto u
}
ar=ak
as=al
at=0
j: *_i32(a,uint32(c)+28)=at
*_i32(a,uint32(c)+24)=ar
*_i32(a,uint32(c)+20)=as
b0= *_i32(a,uint32(l0)+24)
ca= *_i64(a,uint32(b)+268)
*_i64(a,uint32(b0))=ca
b1= *_i32(a,uint32(l0)+276)
ba=b1
goto p
f:if v<=k{goto N
}
a8=I
a9=J
O:ar=a8
as=a9
at=an-1
goto j
h:a2=0
if X==a2{ar=U
as=V
at=a2
goto j
}
I=U
v=W
J=V
am=Q
an=X
goto f
i:aG=Fn30499(m,b+268,aE,aD,aA,aF)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if aG<0{e=d
goto b
}
bA= *_i32(a,uint32(b)+276)
bB= *_i32(a,uint32(b)+280)
ac=aG
i=bA
f=bB
goto x
v:bx=Fn30498(m,b+268,Y,C,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{e=d
goto b
}
aB= *_i32(a,uint32(b)+276)
Z= *_i32(a,uint32(b)+280)
if Z<8{aD=Z
aE=aB
aF=1
goto i
}
D=Z
E=aB
goto w
y:if j==15{aQ=f
aR=i
af=0
goto E
}
if j==0{I=f
v=h
J=i
am=d
an=1
goto f
}
if f<j{goto P
}
aM=f
ae=i
Q:aN=1
aO=aN<<(uint(j)%32)
aP=aM-j
I=aP
v=h
J=ae
am=d
an=int32(int64((aO-aN)&int32(uint32(ae)>>(uint(aP)%32)))+int64(aO))
goto f
A:bE=Fn30498(m,b+268,i,f,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{e=d
goto b
}
bG= *_i32(a,uint32(b)+276)
bH= *_i32(a,uint32(b)+280)
aI=bH
ad=bG
goto B
C:aL=q
goto D
P:bI=Fn30498(m,b+268,i,f,j)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{e=d
goto b
}
bK= *_i32(a,uint32(b)+276)
bL= *_i32(a,uint32(b)+280)
aM=bL
ae=bK
goto Q
F:aS=h
goto G
I:if l<=0{goto R
}
aU=l
s=r
S:aV=1
F=aU-aV
if int32(uint32(s)>>(uint(F)%32))&aV==0{t=F
u=s
G=n
goto e
}
aj=int32(*_i16(a,uint32(ai)))
if q&aj!=0{t=F
u=s
G=n
goto e
}
if aj<0{goto T
}
aW=q
U:bS=aj+aW
*_u16(a,uint32(ai))=uint16(bS)
t=F
u=s
G=n
goto e
R:bO=Fn30498(m,b+268,r,l,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{e=d
goto b
}
bQ= *_i32(a,uint32(b)+276)
bR= *_i32(a,uint32(b)+280)
aU=bR
s=bQ
goto S
T:aW=int32(65535)<<(uint(A)%32)
goto U
J:ak=l
al=r
H=ah
goto K
L:aY=2
aZ= *_i32(a,uint32(H<<(uint(aY)%32))+uint32(_consts[131]))
*_i32(a,uint32(b+d<<(uint(aY)%32)))=aZ
a0=1
*_u16(a,uint32(g+aZ<<(uint(a0)%32)))=uint16(af)
a1=d+a0
goto M
N:ao=v<<2+25722816
w=I
a3=k-v+1
K=J
V:bT= *_i32(a,uint32(ao))
ap=g+bT<<1
bU=int32(*_u16(a,uint32(ap)))
if bU==0{y=w
z=K
goto g
}
if w<=0{goto W
}
a4=w
x=K
X:a5=1
L=a4-a5
if int32(uint32(x)>>(uint(L)%32))&a5==0{y=L
z=x
goto g
}
aq=int32(*_i16(a,uint32(ap)))
if q&aq!=0{y=L
z=x
goto g
}
if aq<0{goto Y
}
a6=q
Z:bZ=aq+a6
*_u16(a,uint32(ap))=uint16(bZ)
y=L
z=x
g:a7=a3-1
if a7!=0{ao=ao+4
w=y
a3=a7
K=z
goto V
}
a8=y
a9=z
goto O
W:bV=Fn30498(m,b+268,K,w,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{e=am
goto b
}
bX= *_i32(a,uint32(b)+276)
bY= *_i32(a,uint32(b)+280)
a4=bY
x=bX
goto X
Y:a6=int32(65535)<<(uint(A)%32)
goto Z
r:au=e<<2+b-4
bd=bc
aa:b3= *_i32(a,uint32(au))
be=1
b4=0
*_u16(a,uint32(g+b3<<(uint(be)%32)))=uint16(b4)
bf=bd-be
if bf!=0{au=au-4
bd=bf
goto aa
}
av=e& -4
goto s
}
func Fn31690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var bw,bx,by,l,bz,bA,bB,bC,ak,bD,al,g,b,t,am,u int32
var v,w,x,an,y,ao,z,ap,aq,ar,as,n,at,au,av,aw int32
var bE,ax,A,bF,ay,o,az,bG,aA,h,c,B,aB,C,D,E int32
var F,aC,G,aD,H,aE,aF,aG,aH,p,aI,aJ,aK,aL,bH,aM int32
var bI,I,J,aN,bJ,aO,i,d,K,aP,L,N,O,P,aQ,Q int32
var aR,R,aS,aT,aU,aV,q,aW,aX,aY,aZ,bK,a0,bL,a1,S int32
var a2,a3,bM,a4,j,e,T,a5,U,V,W,X,a6,Y,a7,Z int32
var a8,a9,ba,bb,r,bc,bd,be,bf,bN,bg,bO,aa,ab,bh,bP int32
var bi,k,f,ac,bj,ad,ae,af,ag,bk,ah,bl,ai,bm,bn,bo int32
var bp,s,bq,br,bs,bt,bQ,bu,bR,bv,aj,bS,bT int32
bw=m.G0
bx=m.G4
if bw-bx<65536{goto a
}
by=m.G0
l=by-16
m.G0=l
bz=int32(*_u8(a,uint32(l0)+140))
if bz&8!=0{goto b
}
c: *_i32(a,uint32(l0)+8)=l1
ak=int32(*_u8(a,uint32(l0)+124))
if ak==127{goto d
}
A=ak
e: *_u8(a,uint32(l0)+101)=uint8(A)
*_i32(a,uint32(l0)+12)=l2
bF=int32(*_u8(a,uint32(l0)+140))
ay=bF& -12
*_u8(a,uint32(l0)+140)=uint8(ay)
o=l0+100
az=A+1
if az&255==127{goto f
}
I=ay
J=az
g: *_u8(a,uint32(l0)+140)=uint8(I)
*_u8(a,uint32(l0)+102)=uint8(J)
*_i32(a,uint32(l0)+24)=l3
aN=J+1
if aN&255==127{goto h
}
a1=I
S=aN
i: *_u8(a,uint32(l0)+105)=uint8(S)
*_i32(a,uint32(l0)+48)=l4
a2=a1&244
*_u8(a,uint32(l0)+140)=uint8(a2)
a3=S+1
if a3&255==127{goto j
}
aa=a2
ab=a3
k: *_u8(a,uint32(l0)+140)=uint8(aa)
*_u8(a,uint32(l0)+111)=uint8(ab)
*_i32(a,uint32(l0)+52)=l5
bh=ab+1
if bh&255==127{goto l
}
bv=aa
aj=bh
m: *_u8(a,uint32(l0)+112)=uint8(aj)
bS=bv&244
*_u8(a,uint32(l0)+140)=uint8(bS)
bT=aj+1
*_u8(a,uint32(l0)+124)=uint8(bT)
m.G0=l+16
return
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l)+12)=0
bA= *_i32(a,uint32(l0))
bB= *_i32(a,uint32(bA)+128)
m.T0[bB].(func(*base.Module,int32,int32))(m,l0,l+12)
a=m.M
bC=m.ExcPending
if bC==0{goto c
}
return
d:bD=1
*_u8(a,uint32(l0)+124)=uint8(bD)
al=0
n:g=int32(*_i8(a,uint32(l0)+124))
b=0
t=127
am= -1
o:u=l0+b
v=int32(*_i8(a,uint32(u+102)))
w=int32(*_i8(a,uint32(u+101)))
x=int32(*_i8(a,uint32(u+100)))
an=base.B2i32(g<x)&base.B2i32(x<t)
if an!=0{goto p
}
y=t
q:ao=base.B2i32(g<w)&base.B2i32(w<y)
if ao!=0{goto r
}
z=y
s:ap=base.B2i32(g<v)&base.B2i32(v<z)
if ap!=0{goto t
}
aq=z
u:if an!=0{goto v
}
ar=am
w:if ao!=0{goto x
}
as=ar
y:if ap!=0{goto z
}
n=as
A:at=b+3
if at!=24{b=at
t=aq
am=n
goto o
}
if n<0{ax=g
goto B
}
au=1
av=g+au
*_u8(a,uint32(l0)+124)=uint8(av)
*_u8(a,uint32(n+(l0+100)))=uint8(av)
aw=al+au
if aw!=24{al=aw
goto n
}
bE=int32(*_u8(a,uint32(l0)+124))
ax=bE
B:A=ax+1
goto e
p:y=x
goto q
r:z=w
goto s
t:aq=v
goto u
v:ar=b
goto w
x:as=b+1
goto y
z:n=b+2
goto A
f:bG=1
*_u8(a,uint32(l0)+124)=uint8(bG)
aA=0
C:h=int32(*_i8(a,uint32(l0)+124))
c=0
B=127
aB= -1
D:C=l0+c
D=int32(*_i8(a,uint32(C+102)))
E=int32(*_i8(a,uint32(C+101)))
F=int32(*_i8(a,uint32(C+100)))
aC=base.B2i32(h<F)&base.B2i32(F<B)
if aC!=0{goto E
}
G=B
F:aD=base.B2i32(h<E)&base.B2i32(E<G)
if aD!=0{goto G
}
H=G
H:aE=base.B2i32(h<D)&base.B2i32(D<H)
if aE!=0{goto I
}
aF=H
J:if aC!=0{goto K
}
aG=aB
L:if aD!=0{goto M
}
aH=aG
N:if aE!=0{goto O
}
p=aH
P:aI=c+3
if aI!=24{c=aI
B=aF
aB=p
goto D
}
if p<0{aM=h
goto Q
}
aJ=1
aK=h+aJ
*_u8(a,uint32(l0)+124)=uint8(aK)
*_u8(a,uint32(p+o))=uint8(aK)
aL=aA+aJ
if aL!=24{aA=aL
goto C
}
bH=int32(*_u8(a,uint32(l0)+124))
aM=bH
Q:bI=int32(*_u8(a,uint32(l0)+140))
I=bI& -12
J=aM+1
goto g
E:G=F
goto F
G:H=E
goto H
I:aF=D
goto J
K:aG=c
goto L
M:aH=c+1
goto N
O:p=c+2
goto P
h:bJ=1
*_u8(a,uint32(l0)+124)=uint8(bJ)
aO=0
R:i=int32(*_i8(a,uint32(l0)+124))
d=0
K=127
aP= -1
S:L=l0+d
N=int32(*_i8(a,uint32(L+102)))
O=int32(*_i8(a,uint32(L+101)))
P=int32(*_i8(a,uint32(L+100)))
aQ=base.B2i32(i<P)&base.B2i32(P<K)
if aQ!=0{goto T
}
Q=K
U:aR=base.B2i32(i<O)&base.B2i32(O<Q)
if aR!=0{goto V
}
R=Q
W:aS=base.B2i32(i<N)&base.B2i32(N<R)
if aS!=0{goto X
}
aT=R
Y:if aQ!=0{goto Z
}
aU=aP
aa:if aR!=0{goto ab
}
aV=aU
ac:if aS!=0{goto ad
}
q=aV
ae:aW=d+3
if aW!=24{d=aW
K=aT
aP=q
goto S
}
if q<0{a0=i
goto af
}
aX=1
aY=i+aX
*_u8(a,uint32(l0)+124)=uint8(aY)
*_u8(a,uint32(q+o))=uint8(aY)
aZ=aO+aX
if aZ!=24{aO=aZ
goto R
}
bK=int32(*_u8(a,uint32(l0)+124))
a0=bK
af:bL=int32(*_u8(a,uint32(l0)+140))
a1=bL
S=a0+1
goto i
T:Q=P
goto U
V:R=O
goto W
X:aT=N
goto Y
Z:aU=d
goto aa
ab:aV=d+1
goto ac
ad:q=d+2
goto ae
j:bM=1
*_u8(a,uint32(l0)+124)=uint8(bM)
a4=0
ag:j=int32(*_i8(a,uint32(l0)+124))
e=0
T=127
a5= -1
ah:U=l0+e
V=int32(*_i8(a,uint32(U+102)))
W=int32(*_i8(a,uint32(U+101)))
X=int32(*_i8(a,uint32(U+100)))
a6=base.B2i32(j<X)&base.B2i32(X<T)
if a6!=0{goto ai
}
Y=T
aj:a7=base.B2i32(j<W)&base.B2i32(W<Y)
if a7!=0{goto ak
}
Z=Y
al:a8=base.B2i32(j<V)&base.B2i32(V<Z)
if a8!=0{goto am
}
a9=Z
an:if a6!=0{goto ao
}
ba=a5
ap:if a7!=0{goto aq
}
bb=ba
ar:if a8!=0{goto as
}
r=bb
at:bc=e+3
if bc!=24{e=bc
T=a9
a5=r
goto ah
}
if r<0{bg=j
goto au
}
bd=1
be=j+bd
*_u8(a,uint32(l0)+124)=uint8(be)
*_u8(a,uint32(r+o))=uint8(be)
bf=a4+bd
if bf!=24{a4=bf
goto ag
}
bN=int32(*_u8(a,uint32(l0)+124))
bg=bN
au:bO=int32(*_u8(a,uint32(l0)+140))
aa=bO& -12
ab=bg+1
goto k
ai:Y=X
goto aj
ak:Z=W
goto al
am:a9=V
goto an
ao:ba=e
goto ap
aq:bb=e+1
goto ar
as:r=e+2
goto at
l:bP=1
*_u8(a,uint32(l0)+124)=uint8(bP)
bi=0
av:k=int32(*_i8(a,uint32(l0)+124))
f=0
ac=127
bj= -1
aw:ad=l0+f
ae=int32(*_i8(a,uint32(ad+102)))
af=int32(*_i8(a,uint32(ad+101)))
ag=int32(*_i8(a,uint32(ad+100)))
bk=base.B2i32(k<ag)&base.B2i32(ag<ac)
if bk!=0{goto ax
}
ah=ac
ay:bl=base.B2i32(k<af)&base.B2i32(af<ah)
if bl!=0{goto az
}
ai=ah
aA:bm=base.B2i32(k<ae)&base.B2i32(ae<ai)
if bm!=0{goto aB
}
bn=ai
aC:if bk!=0{goto aD
}
bo=bj
aE:if bl!=0{goto aF
}
bp=bo
aG:if bm!=0{goto aH
}
s=bp
aI:bq=f+3
if bq!=24{f=bq
ac=bn
bj=s
goto aw
}
if s<0{bu=k
goto aJ
}
br=1
bs=k+br
*_u8(a,uint32(l0)+124)=uint8(bs)
*_u8(a,uint32(s+o))=uint8(bs)
bt=bi+br
if bt!=24{bi=bt
goto av
}
bQ=int32(*_u8(a,uint32(l0)+124))
bu=bQ
aJ:bR=int32(*_u8(a,uint32(l0)+140))
bv=bR
aj=bu+1
goto m
ax:ah=ag
goto ay
az:ai=af
goto aA
aB:bn=ae
goto aC
aD:bo=f
goto aE
aF:bp=f+1
goto aG
aH:s=f+2
goto aI
}
func Fn33228(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Q,R,S,d,T,c,U,b,V,j,W,X,Y,Z,q,B int32
var C,r,e,f,D,s,g,E,t,h,i,F,u,v,G,w int32
var l,H,x,n,I,J,y,aa,ab,K,ac,ad,L,N,ae,z int32
var af,ag,O,ah,ai,aj,ak int32
var k,P,A,o,p int64
Q= *_i32(a,uint32(l2))
if 0<Q{goto c
}
R= *_i32(a,uint32(l0)+16)
if R!=0{goto e
}
if l1==0{goto f
}
*_i32(a,uint32(l0)+8)=l1
S=int32(*_u8(a,uint32(l0)+609))
if S!=0{goto g
}
d= -195323
h:T= *_i32(a,uint32(l2))
if T<=0{goto i
}
L=0
j:N=L
k: *_i32(a,uint32(l0)+16)=N
ae=int32(*_u8(a,uint32(l0)+609))
if ae!=0{goto c
}
z=192
l:af= *_i32(a,uint32(l0)+16)
Fn35851(m,af,z,192,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
O=z+1
if O!=256{z=O
goto l
}
ah= *_i32(a,uint32(l0)+16)
Fn35852(m,ah,44032,55203,204,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+48)
Fn35434(m,l0+304,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:return
e: *_i32(a,uint32(l2))=27
return
f: *_i32(a,uint32(l2))=1
return
g:d=192
goto h
i:c=Fn34278(m,56)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=Fn34278(m,283580)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
j=Fn34278(m,65536)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c==0{goto d
}
if b==0{goto d
}
if j!=0{goto m
}
d:Fn34280(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn34280(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn34280(m,j)
a=m.M
Z=m.ExcPending
if Z==0{*_i32(a,uint32(l2))=7
N=0
goto k
}
a:return
m:k=0
*_i64(a,uint32(c)+32)=k
*_i64(a,uint32(c)+24)=k
q=0
*_i32(a,uint32(c)+48)=q
*_i64(a,uint32(c)+40)=k
*_i64(a,uint32(c)+16)=k
*_i64(a,uint32(c)+8)=k
*_i64(a,uint32(c))=k
*_i32(a,uint32(c)+52)=b
*_i32(a,uint32(b)+uint32(_consts[132]))=16384
*_i32(a,uint32(b)+uint32(_consts[133]))=j
B=1114112
*_i32(a,uint32(b)+uint32(_consts[134]))=B
*_i32(a,uint32(b)+uint32(_consts[135]))=d
C=192
*_i32(a,uint32(b)+uint32(_consts[136]))=C
*_u8(a,uint32(b)+uint32(_consts[137]))=uint8(q)
*_i32(a,uint32(b)+uint32(_consts[138]))=q
*_i32(a,uint32(c)+32)=B
*_i32(a,uint32(c)+28)=d
*_i32(a,uint32(c)+24)=C
r= -512
n:e=r+j
f=192
*_i32(a,uint32(e+540))=f
*_i32(a,uint32(e+536))=f
*_i32(a,uint32(e+532))=f
*_i32(a,uint32(e+528))=f
*_i32(a,uint32(e+524))=f
*_i32(a,uint32(e+520))=f
*_i32(a,uint32(e+516))=f
*_i32(a,uint32(e+512))=f
D=r+32
if D!=0{r=D
goto n
}
s= -256
o:g=s+j
*_i32(a,uint32(g+796))=d
*_i32(a,uint32(g+792))=d
*_i32(a,uint32(g+788))=d
*_i32(a,uint32(g+784))=d
*_i32(a,uint32(g+780))=d
*_i32(a,uint32(g+776))=d
*_i32(a,uint32(g+772))=d
*_i32(a,uint32(g+768))=d
E=s+32
if E!=0{s=E
goto o
}
t= -256
p:h=t+j
i=192
*_i32(a,uint32(h+1052))=i
*_i32(a,uint32(h+1048))=i
*_i32(a,uint32(h+1044))=i
*_i32(a,uint32(h+1040))=i
*_i32(a,uint32(h+1036))=i
*_i32(a,uint32(h+1032))=i
*_i32(a,uint32(h+1028))=i
*_i32(a,uint32(h+1024))=i
F=t+32
if F!=0{t=F
goto p
}
*_i32(a,uint32(b)+uint32(_consts[139]))=256
*_i32(a,uint32(b)+uint32(_consts[140]))=192
P=4294967297
*_i64(a,uint32(b)+uint32(_consts[141]))=P
*_i64(a,uint32(b)+2176)=137438953472
*_i64(a,uint32(b)+uint32(_consts[142]))=34845
*_i64(a,uint32(b)+uint32(_consts[143]))=0
*_i64(a,uint32(b)+uint32(_consts[144]))=P
*_i64(a,uint32(b)+2184)=412316860480
u=0
q:v=b+u
A=824633721024
*_i64(a,uint32(v+2208))=A
*_i64(a,uint32(v+2200))=A
*_i64(a,uint32(v+2192))=A
G=u+24
if G!=8304{u=G
goto q
}
base.MemoryFill(m,b+10496,int32(255),int32(2304))
w=0
r:l=b+w
o=824633721024
*_i64(a,uint32(l)+uint32(_consts[145]))=o
*_i64(a,uint32(l)+uint32(_consts[146]))=o
*_i64(a,uint32(l)+uint32(_consts[147]))=o
*_i64(a,uint32(l)+uint32(_consts[148]))=o
H=w+32
if H!=256{w=H
goto r
}
*_i32(a,uint32(b)+uint32(_consts[149]))=2720
*_i32(a,uint32(b)+uint32(_consts[150]))=2656
*_i64(a,uint32(b)+120)=8521215117184
*_i64(a,uint32(b)+112)=7971459303168
*_i64(a,uint32(b)+104)=7421703489152
*_i64(a,uint32(b)+96)=6871947675136
*_i64(a,uint32(b)+88)=6322191861120
*_i64(a,uint32(b)+80)=5772436047104
*_i64(a,uint32(b)+72)=5222680233088
*_i64(a,uint32(b)+64)=4672924419072
*_i64(a,uint32(b)+56)=4123168605056
*_i64(a,uint32(b)+48)=3573412791040
*_i64(a,uint32(b)+40)=3023656977024
*_i64(a,uint32(b)+32)=2473901163008
*_i64(a,uint32(b)+24)=1924145348992
*_i64(a,uint32(b)+16)=1374389534976
*_i64(a,uint32(b)+8)=824633720960
*_i64(a,uint32(b))=274877906944
x=0
s:n=b+x
p=11407433140832
*_i64(a,uint32(n+152))=p
*_i64(a,uint32(n+144))=p
*_i64(a,uint32(n+136))=p
*_i64(a,uint32(n+128))=p
I=x+32
if I!=2048{x=I
goto s
}
J=96
t:y=J+32
aa= *_i32(a,uint32(l2))
if 0<aa{goto b
}
ab=int32(*_u8(a,uint32(b)+uint32(_consts[137])))
if ab!=0{goto u
}
K=Fn35850(m,b,y,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if K<0{goto v
}
ad= *_i32(a,uint32(b)+uint32(_consts[133]))
*_i32(a,uint32(ad+K<<2))=192
b:if uint32(y)<2016{J=y
goto t
}
L=c
goto j
u: *_i32(a,uint32(l2))=30
goto b
v: *_i32(a,uint32(l2))=7
goto b
}
func Fn34409(m*base.Module,l0 int32){a:=m.M
var b,c int32
Fn34395(m,l0+4)
a=m.M
b=m.ExcPending
if b!=0{return
}
c=0
*_u8(a,uint32(l0)+4)=uint8(c)
return
}
func Fn34688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bq,br,bs,i,z,t,p,bt,d,bu,bv,bw,j,aj,ak,bx int32
var by,bz,bA,A,al,bB,am,an,H,ao,ap,bC,I,aq,ar,bD int32
var as,bE,at,bF,q,J,bG,bH,bI,bJ,au,K,bK,bL,bM,bN int32
var L,u,B,av,bO,bP,bQ,bR,N,bS,bT,bU,e,bV,bW,bX int32
var k,aw,ax,bY,bZ,b0,b1,C,ay,b2,az,aA,O,aB,aC,b3 int32
var P,aD,aE,b4,aF,b5,aG,b6,r,Q,b7,b8,b9,ca,aH,R int32
var b,cb,aI,cc,cd,aJ,aK,aL,aM,S,aN,ce,c,aO,aP,cf int32
var v,cg,ch,ci,cj,ck,aQ,aR,T,aS,U,V,cl,cm,cn,w int32
var co,cp,cq,cr,aT,aU,g,cs,ct,cu,cv,aV,cw,cx,cy,cz int32
var l,cA,cB,aW,cC,W,cD,cE,cF,cG,cH,cI,cJ,cK,cL,aX int32
var cM,cN,aY,X,aZ,Y,Z,cO,cP,cQ,D,cR,cS,x,cT,a0 int32
var aa,cU,cV,cW,a1,y,cX,ab,cY,cZ,c0,E,c1,c2,c3,c4 int32
var a2,ac,c5,c6,c7,c8,h,c9,da,db,dc,dd,de,ad,f,df int32
var dg,dh,n,a3,a4,di,dj,dk,dl,F,a5,dm,a6,a7,ae,a8 int32
var a9,dn,af,ba,bb,do,bc,dp,bd,dq,s,ag,dr,ds,dt,du int32
var be,ah,dv,bf,bg,dw,dx,bh,dy,dz,o,dA,dB,bi,dC,dD int32
var dE,bj,bk,dF,dG,bl,G,ai,bm,dH,dI,bn int32
var bo,dJ,dK,bp int64
_=bT
bq=m.G0
br=m.G4
if bq-br<65536{goto w
}
bs=m.G0
i=bs-16
m.G0=i
if l2-l1<2{goto g
}
bo=0
*_i64(a,uint32(l0)+28)=bo
*_i32(a,uint32(l0)+24)= -1
*_i64(a,uint32(l0)+36)=bo
z=l0+4
*_i32(a,uint32(z)+4)=0
*_i32(a,uint32(l0)+40)=l4
*_i32(a,uint32(l0)+36)=l3
*_i32(a,uint32(i)+12)=0
t= *_i32(a,uint32(l0))
p=t+112
Fn35793(m,p,base.I64_extend_i32_s(l1))
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
d=Fn35795(m,p)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(bv)+224)
j= *_i32(a,uint32(bw)+24)
if uint32(d)<128{q=d
goto d
}
aj=int32(*_u8(a,uint32(j)+22))
if aj!=0{goto x
}
ak=65535
y:if uint32(d)<=uint32(ak){goto z
}
if uint32(d)<=1114111{goto A
}
bF= *_i32(a,uint32(j)+12)
q=bF-1
d:J= *_i32(a,uint32(j)+4)
bG=int32(*_u8(a,uint32(j)+23))
switch bG{case 0:goto B
case 1:goto C
case 2:goto D
default:au= -1
}
E:K=au
j:bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(bK)+224)
bM= *_i32(a,uint32(bL)+4)
bN= *_i32(a,uint32(bM)+8)
L=K
u=d
B=0
k:av= *_i32(a,uint32(t)+152)
bO= *_i32(a,uint32(t)+140)
if av<=bO{goto F
}
bP= *_i32(a,uint32(t)+164)
bQ= *_i32(a,uint32(bP)+40)
dK=m.T0[bQ].(func(*base.Module,int32)int64)(m,p)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bp=dK
G:N=base.I32_wrap_i64(bp)
bS=base.B2i32(l2<=N)
if l2<=N{goto l
}
if uint32(bN)<=uint32(L&65535){goto l
}
bT=Fn35789(m,p)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
e=Fn35795(m,p)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(bW)+224)
k= *_i32(a,uint32(bX)+24)
if uint32(e)<128{r=e
goto e
}
aw=int32(*_u8(a,uint32(k)+22))
if aw!=0{goto H
}
ax=65535
I:if uint32(e)<=uint32(ax){goto J
}
if uint32(e)<=1114111{goto K
}
b6= *_i32(a,uint32(k)+12)
r=b6-1
e:Q= *_i32(a,uint32(k)+4)
b7=int32(*_u8(a,uint32(k)+23))
switch b7{case 0:goto L
case 1:goto M
case 2:goto N
default:aH= -1
}
O:R=aH
m:L=R
u=e
goto k
w:base.Wasm_trap_unreachable()
for{}
g:m.G0=i+16
return
a:return
x:ak=4095
goto y
z:bx= *_i32(a,uint32(j))
by=int32(*_u16(a,uint32(bx+int32(uint32(d)>>5)&134217726)))
q=by+d&63
goto d
A:bz= *_i32(a,uint32(j)+16)
if bz<=d{goto P
}
A= *_i32(a,uint32(j))
if aj!=0{goto Q
}
al=2040
R:bB=int32(*_u16(a,uint32(A+int32(uint32(d)>>13)&524286+al)))
am=int32(*_i16(a,uint32(A+int32(uint32(d)>>8)&62+bB<<1)))
an=am&65535
H=int32(uint32(d)>>4)
ao=H&31
if 0<=am{goto S
}
I=1
aq=2
ar=A+an&32767<<(uint(I)%32)+H&24<<(uint(I)%32)+int32(uint32(ao)>>(uint(aq)%32))&6
bD=int32(*_u16(a,uint32(ar)))
as=H&7<<(uint(I)%32)
bE=int32(*_u16(a,uint32(ar+as)+2))
at=bD<<(uint(as+aq)%32)&196608|bE
T:q=at+d&15
goto d
P:bA= *_i32(a,uint32(j)+12)
q=bA-2
goto d
Q:al=128
goto R
S:ap=1
bC=int32(*_u16(a,uint32(A+ao<<(uint(ap)%32)+an<<(uint(ap)%32))))
at=bC
goto T
D:bJ=int32(*_u8(a,uint32(q+J)))
au=bJ
goto E
C:bI= *_i32(a,uint32(J+q<<2))
K=bI
goto j
B:bH=int32(*_u16(a,uint32(J+q<<1)))
K=bH
goto j
U:if bf<=0{goto g
}
bg= *_i32(a,uint32(l0)+8)
if bg<=0{goto V
}
dw= *_i32(a,uint32(l0)+20)
dx= *_i32(a,uint32(dw))
bh=dx
W:if l1<bh{goto X
}
o=bg
Y:if o<=0{goto Z
}
dA= *_i32(a,uint32(l0)+20)
dB= *_i32(a,uint32(dA+o<<2-4))
bi=dB
aa:if l2<=bi{G=o
goto n
}
if-1<=o{goto ab
}
ac:dD=Fn35902(m,z,o+1,i+12)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bj= *_i32(a,uint32(l0)+8)
if dD==0{G=bj
goto n
}
bk=bj
ad:dF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(dF+bk<<2))=l2
dG= *_i32(a,uint32(l0)+8)
bl=dG+1
*_i32(a,uint32(l0)+8)=bl
G=bl
n:ai=0
*_i32(a,uint32(l0)+24)=ai
if G<=ai{goto ae
}
bm= *_i32(a,uint32(l0)+20)
dH= *_i32(a,uint32(bm))
*_i32(a,uint32(l0)+28)=dH
dI= *_i32(a,uint32(bm+G<<2-4))
bn=dI
af: *_i32(a,uint32(l0)+32)=bn
goto g
l:if bS==0{goto ag
}
bf=B
ah:goto U
F:dJ= *_i64(a,uint32(t)+144)
bp=dJ+base.I64_extend_i32_u(av)
goto G
H:ax=4095
goto I
J:bY= *_i32(a,uint32(k))
bZ=int32(*_u16(a,uint32(bY+int32(uint32(e)>>5)&134217726)))
r=bZ+e&63
goto e
K:b0= *_i32(a,uint32(k)+16)
if b0<=e{goto ai
}
C= *_i32(a,uint32(k))
if aw!=0{goto aj
}
ay=2040
ak:b2=int32(*_u16(a,uint32(C+int32(uint32(e)>>13)&524286+ay)))
az=int32(*_i16(a,uint32(C+int32(uint32(e)>>8)&62+b2<<1)))
aA=az&65535
O=int32(uint32(e)>>4)
aB=O&31
if 0<=az{goto al
}
P=1
aD=2
aE=C+aA&32767<<(uint(P)%32)+O&24<<(uint(P)%32)+int32(uint32(aB)>>(uint(aD)%32))&6
b4=int32(*_u16(a,uint32(aE)))
aF=O&7<<(uint(P)%32)
b5=int32(*_u16(a,uint32(aE+aF)+2))
aG=b4<<(uint(aF+aD)%32)&196608|b5
am:r=aG+e&15
goto e
ai:b1= *_i32(a,uint32(k)+12)
r=b1-2
goto e
aj:ay=128
goto ak
al:aC=1
b3=int32(*_u16(a,uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32))))
aG=b3
goto am
N:ca=int32(*_u8(a,uint32(r+Q)))
aH=ca
goto O
M:b9= *_i32(a,uint32(Q+r<<2))
R=b9
goto m
L:b8=int32(*_u16(a,uint32(Q+r<<1)))
R=b8
goto m
ag:b= *_i32(a,uint32(l0))
cb= *_i32(a,uint32(i+12))
if cb<=0{goto an
}
S=0
ao:aN=0
ce=m.G0
c=ce-16
m.G0=c
*_i32(a,uint32(c)+8)=aN
aO= *_i32(a,uint32(b)+248)
if aO!=0{aQ=aO
goto o
}
aP=Fn34278(m,24)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if aP!=0{goto ap
}
aq: *_i32(a,uint32(b)+248)=0
h=aN
b:m.G0=c+16
if h!=0{goto ar
}
ad=B
as:f=Fn35795(m,p)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(l0))
dh= *_i32(a,uint32(dg)+224)
n= *_i32(a,uint32(dh)+24)
if uint32(f)<128{s=f
goto f
}
a3=int32(*_u8(a,uint32(n)+22))
if a3!=0{goto at
}
a4=65535
au:if uint32(f)<=uint32(a4){goto av
}
if uint32(f)<=1114111{goto aw
}
dq= *_i32(a,uint32(n)+12)
s=dq-1
f:ag= *_i32(a,uint32(n)+4)
dr=int32(*_u8(a,uint32(n)+23))
switch dr{case 0:goto ax
case 1:goto ay
case 2:goto az
default:be= -1
}
aA:ah=be
p:dv= *_i32(a,uint32(i)+12)
if dv<=0{L=ah
u=f
B=ad
goto k
}
bf=ad
goto ah
an:aI=b+76
cc=int32(*_u8(a,uint32(aI)+4))
switch cc{case 0:aL=9844351
goto q
case 1:goto aB
case 2:goto aC
default:}
base.Wasm_trap_unreachable()
for{}
r:S=aM
goto ao
q:aM=aL
goto r
aB:aL=b+95
goto q
aC:cd= *_i32(a,uint32(aI)+28)
aJ= *_i32(a,uint32(cd)+4)
if aJ!=0{goto aD
}
aK=9844351
aE:aM=aK
goto r
aD:aK=aJ
goto aE
o:aR= *_i32(a,uint32(aQ)+4)
if 0<aR{goto aF
}
aG:aU=0
*_i32(a,uint32(c)+12)=aU
g=c+12
cs= *_i32(a,uint32(g))
if aU<cs{goto h
}
ct= *(*int32)(unsafe.Add(a,_consts[151]))
if ct==2{goto s
}
cu=Fn35370(m,28250360)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{goto s
}
aV=Fn34278(m,24)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aV==0{goto aH
}
cx=Fn35729(m,aV,22503,g)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[152]))=cx
cz= *_i32(a,uint32(g))
if 0<cz{goto c
}
l=Fn34278(m,8)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if l==0{goto aI
}
aW=0
*_i32(a,uint32(l)+4)=aW
*_i32(a,uint32(l))=25985356
cC= *_i32(a,uint32(g))
if cC<=aW{goto aJ
}
cG= *_i32(a,uint32(l))
cH= *_i32(a,uint32(cG)+4)
m.T0[cH].(func(*base.Module,int32))(m,l)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
c:Fn34999(m,3,22504)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(g))
*(*int32)(unsafe.Add(a,_consts[153]))=cK
Fn35371(m,28250360)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
h:cM= *_i32(a,uint32(c)+12)
if 0<cM{goto i
}
cN= *(*int32)(unsafe.Add(a,_consts[152]))
aY= *_i32(a,uint32(cN)+4)
if aY<=0{goto i
}
X=aY+1
aK:aZ= *(*int32)(unsafe.Add(a,_consts[152]))
Y=X-2
Z=0
if Y<Z{D=Z
goto t
}
cO= *_i32(a,uint32(aZ)+4)
if cO<=Y{D=Z
goto t
}
cP= *_i32(a,uint32(aZ)+12)
cQ= *_i32(a,uint32(cP+Y<<2))
D=cQ
t:cR= *_i32(a,uint32(D))
cS= *_i32(a,uint32(cR)+8)
x=m.T0[cS].(func(*base.Module,int32,int32,int32)int32)(m,D,u,S)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if x==0{goto aL
}
aa= *_i32(a,uint32(b)+248)
cU= *_i32(a,uint32(aa)+16)
if cU!=0{goto aM
}
Fn35878(m,aa,x,c+8)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
h=x
goto b
ap:v=Fn35870(m,aP,c+8)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(v))=26273432
*_i32(a,uint32(b)+248)=v
ch= *_i32(a,uint32(c)+8)
if ch<=0{aQ=v
goto o
}
ci= *_i32(a,uint32(v))
cj= *_i32(a,uint32(ci)+4)
m.T0[cj].(func(*base.Module,int32))(m,v)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto aq
aF:T=aR+1
aN:aS= *_i32(a,uint32(b)+248)
U=T-2
V=0
if U<V{w=V
goto u
}
cl= *_i32(a,uint32(aS)+4)
if cl<=U{w=V
goto u
}
cm= *_i32(a,uint32(aS)+12)
cn= *_i32(a,uint32(cm+U<<2))
w=cn
u:co= *_i32(a,uint32(w))
cp= *_i32(a,uint32(co)+12)
cq=m.T0[cp].(func(*base.Module,int32,int32,int32)int32)(m,w,u,S)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq!=0{h=w
goto b
}
aT=T-1
if 2<=aT{T=aT
goto aN
}
goto aG
s:aX= *(*int32)(unsafe.Add(a,_consts[153]))
if aX<=0{goto h
}
*_i32(a,uint32(g))=aX
goto h
aH: *(*int32)(unsafe.Add(a,_consts[152]))=0
goto c
aI:cB= *_i32(a,uint32(g))
if 0<cB{goto c
}
*_i32(a,uint32(g))=7
goto c
aJ: *(*int32)(unsafe.Add(a,_consts[154]))=l
W= *(*int32)(unsafe.Add(a,_consts[152]))
cD= *_i32(a,uint32(W)+16)
if cD!=0{goto aO
}
Fn35878(m,W,l,g)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto c
aO:Fn35879(m,W,l,g)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto c
i:a1= *_i32(a,uint32(b)+252)
if a1!=0{ac=a1
goto v
}
y=Fn34278(m,8)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if y!=0{goto aP
}
ab=0
*_i32(a,uint32(b)+252)=ab
cY= *_i32(a,uint32(c)+8)
if cY<=ab{h=ab
goto b
}
aQ:cZ= *_i32(a,uint32(b)+248)
Fn35882(m,cZ,y,0,c+8)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
E= *_i32(a,uint32(b)+252)
c1= *_i32(a,uint32(c)+8)
if c1<=0{ac=E
goto v
}
if E!=0{goto aR
}
aS:a2=0
*_i32(a,uint32(b)+252)=a2
h=a2
goto b
aL:a0=X-1
if 2<=a0{X=a0
goto aK
}
goto i
aM:Fn35879(m,aa,x,c+8)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
h=x
goto b
v:c5= *_i32(a,uint32(ac))
c6= *_i32(a,uint32(c5)+20)
m.T0[c6].(func(*base.Module,int32,int32))(m,ac,u)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(b)+252)
h=c8
goto b
aP: *_i32(a,uint32(y)+4)=0
*_i32(a,uint32(y))=25985324
*_i32(a,uint32(b)+252)=y
goto aQ
aR:c2= *_i32(a,uint32(E))
c3= *_i32(a,uint32(c2)+4)
m.T0[c3].(func(*base.Module,int32))(m,E)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto aS
ar:c9= *_i32(a,uint32(l0))
da=int32(*_i8(a,uint32(c9)+296))
db= *_i32(a,uint32(h))
dc= *_i32(a,uint32(db)+16)
dd=m.T0[dc].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,h,p,N,l2,z,da,i+12)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
ad=dd+B
goto as
at:a4=4095
goto au
av:di= *_i32(a,uint32(n))
dj=int32(*_u16(a,uint32(di+int32(uint32(f)>>5)&134217726)))
s=dj+f&63
goto f
aw:dk= *_i32(a,uint32(n)+16)
if dk<=f{goto aT
}
F= *_i32(a,uint32(n))
if a3!=0{goto aU
}
a5=2040
aV:dm=int32(*_u16(a,uint32(F+int32(uint32(f)>>13)&524286+a5)))
a6=int32(*_i16(a,uint32(F+int32(uint32(f)>>8)&62+dm<<1)))
a7=a6&65535
ae=int32(uint32(f)>>4)
a8=ae&31
if 0<=a6{goto aW
}
af=1
ba=2
bb=F+a7&32767<<(uint(af)%32)+ae&24<<(uint(af)%32)+int32(uint32(a8)>>(uint(ba)%32))&6
do=int32(*_u16(a,uint32(bb)))
bc=ae&7<<(uint(af)%32)
dp=int32(*_u16(a,uint32(bb+bc)+2))
bd=do<<(uint(bc+ba)%32)&196608|dp
aX:s=bd+f&15
goto f
aT:dl= *_i32(a,uint32(n)+12)
s=dl-2
goto f
aU:a5=128
goto aV
aW:a9=1
dn=int32(*_u16(a,uint32(F+a8<<(uint(a9)%32)+a7<<(uint(a9)%32))))
bd=dn
goto aX
az:du=int32(*_u8(a,uint32(s+ag)))
be=du
goto aA
ay:dt= *_i32(a,uint32(ag+s<<2))
ah=dt
goto p
ax:ds=int32(*_u16(a,uint32(ag+s<<1)))
ah=ds
goto p
V:bh=0
goto W
X:Fn35900(m,z,l1,0,i+12)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz= *_i32(a,uint32(l0)+8)
o=dz
goto Y
Z:bi=0
goto aa
ab:dC= *_i32(a,uint32(l0)+12)
if o<dC{bk=o
goto ad
}
goto ac
ae: *_i32(a,uint32(l0+28))=0
bn=ai
goto af
}
func Fn35599(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,c,G,p,H,I,J,d,q,K,L,r,N,O,P,e int32
var Q,R,s,S,T,U,f,j,V,t,W,u,X,Y,Z,g int32
var k,aa,v,ab,w,ac,ad,ae,h,af,ag,x,ah,ai,aj,i int32
var y,ak,z,al,am,A,B,an,ao,l,ap,aq,n,C,ar,as int32
var D,E,at,au,o,av,aw,b int32
F=m.G0
c=F-16
m.G0=c
switch l2-22{case 0:goto i
default:b=0
case 5:goto j
case 8:goto k
case 12:goto l
case 27:goto m
case 28:goto n
case 29:goto o
case 30:goto p
case 31:goto q
case 33:goto r
}
a:m.G0=c+16
return base.I32_extend8_s(b)
r:n=1
C=0
ar=Fn34908(m,l1,C,C,c+12,n)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if 0<=ar{b=n
goto a
}
D=0
E=1
at=Fn34911(m,l1,D,D,c+12,E,E)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if 0<=at{b=n
goto a
}
o=0
av=Fn34911(m,l1,o,o,c+12,1,o)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
b=int32(uint32(av^-1)>>31)
goto a
q:l=0
ap=Fn34911(m,l1,l,l,c+12,1,l)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
b=int32(uint32(ap^-1)>>31)
goto a
p:A=0
B=1
an=Fn34911(m,l1,A,A,c+12,B,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
b=int32(uint32(an^-1)>>31)
goto a
o:z=0
al=Fn34908(m,l1,z,z,c+12,1)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
b=int32(uint32(al^-1)>>31)
goto a
n:if uint32(l1)<=55295{goto s
}
if uint32(l1)<=65535{goto t
}
if 1114111<uint32(l1){i=3596
goto c
}
if 919551<uint32(l1){i=13540
goto c
}
ai=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
aj=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+ai<<1)+uint32(_consts[155])))
i=l1&31+aj<<2
c:y=1
ak=int32(*_u16(a,uint32(i<<(uint(y)%32))+uint32(_consts[155])))
b=int32(uint32(ak)>>2)&y
goto a
m:if uint32(l1)<=55295{goto u
}
if uint32(l1)<=65535{goto v
}
if 1114111<uint32(l1){h=3596
goto d
}
if 919551<uint32(l1){h=13540
goto d
}
ad=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
ae=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+ad<<1)+uint32(_consts[155])))
h=l1&31+ae<<2
d:af=int32(*_u8(a,uint32(h<<1)+uint32(_consts[155])))
b=base.B2i32(af&3!=0)
goto a
l:if uint32(l1)<=55295{goto w
}
if uint32(l1)<=65535{goto x
}
if 1114111<uint32(l1){g=3596
goto e
}
if 919551<uint32(l1){g=13540
goto e
}
Y=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
Z=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+Y<<1)+uint32(_consts[155])))
g=l1&31+Z<<2
e:k=int32(*_u16(a,uint32(g<<1)+uint32(_consts[155])))
if k&8==0{goto y
}
aa=int32(*_u16(a,uint32(int32(uint32(k)>>3)&8190)+uint32(_consts[157])))
v=int32(uint32(aa)>>11)
z:b=v&1
goto a
j:if uint32(l1)<=55295{goto A
}
if uint32(l1)<=65535{goto B
}
if 1114111<uint32(l1){f=3596
goto f
}
if 919551<uint32(l1){f=13540
goto f
}
T=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
U=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+T<<1)+uint32(_consts[155])))
f=l1&31+U<<2
f:j=int32(*_u16(a,uint32(f<<1)+uint32(_consts[155])))
if j&8==0{goto C
}
V=int32(*_u16(a,uint32(int32(uint32(j)>>3)&8190)+uint32(_consts[157])))
t=int32(uint32(V)>>7)&96
D:b=base.B2i32(t==32)
goto a
k:if uint32(l1)<=55295{goto E
}
if uint32(l1)<=65535{goto F
}
if 1114111<uint32(l1){e=3596
goto g
}
if 919551<uint32(l1){e=13540
goto g
}
O=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
P=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+O<<1)+uint32(_consts[155])))
e=l1&31+P<<2
g:Q=int32(*_u16(a,uint32(e<<1)+uint32(_consts[155])))
b=base.B2i32(Q&3==2)
goto a
i:if uint32(l1)<=55295{goto G
}
if uint32(l1)<=65535{goto H
}
if 1114111<uint32(l1){d=3596
goto h
}
if 919551<uint32(l1){d=13540
goto h
}
I=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[156])))
J=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+I<<1)+uint32(_consts[155])))
d=l1&31+J<<2
h:q=1
K=int32(*_u16(a,uint32(d<<(uint(q)%32))+uint32(_consts[155])))
b=base.B2i32(K&3==q)
goto a
G:G=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
d=l1&31+G<<2
goto h
H:if uint32(l1)<56320{goto I
}
p=0
J:H=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+p)+uint32(_consts[155])))
d=l1&31+H<<2
goto h
I:p=640
goto J
E:L=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
e=l1&31+L<<2
goto g
F:if uint32(l1)<56320{goto K
}
r=0
L:N=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+r)+uint32(_consts[155])))
e=l1&31+N<<2
goto g
K:r=640
goto L
A:R=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
f=l1&31+R<<2
goto f
B:if uint32(l1)<56320{goto M
}
s=0
N:S=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+s)+uint32(_consts[155])))
f=l1&31+S<<2
goto f
M:s=640
goto N
C:t=j&96
goto D
w:W=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
g=l1&31+W<<2
goto e
x:if uint32(l1)<56320{goto O
}
u=0
P:X=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+u)+uint32(_consts[155])))
g=l1&31+X<<2
goto e
O:u=640
goto P
y:v=int32(uint32(k&240)>>4)
goto z
u:ab=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
h=l1&31+ab<<2
goto d
v:if uint32(l1)<56320{goto Q
}
w=0
R:ac=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+w)+uint32(_consts[155])))
h=l1&31+ac<<2
goto d
Q:w=640
goto R
s:ag=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[155])))
i=l1&31+ag<<2
goto c
t:if uint32(l1)<56320{goto S
}
x=0
T:ah=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+x)+uint32(_consts[155])))
i=l1&31+ah<<2
goto c
S:x=640
goto T
b:return 0
}
func Fn36876(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bG,b,bh,n,bH,o,bI,bl,bm,bi,bJ,bK,bn,bo,bj,p int32
var bL,q,bM,bp,bq,bk,bN,bO,r,br,bs,s,bP,t,bQ,u int32
var bt,bu,bv,bR,bS,bw,v,bx,by,w,bT,x,bU,y,bz,bA int32
var bB,bV,bC,bW,bD,z,A,B,bX,C,D,c,bY,E,F,bZ int32
var G,H,b0,I,J,K,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,cf,cg,L,N,O,ch,P,Q,d,ci,R,S int32
var cj,T,U,ck,V,W,X,cl,cm,cn,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,k,l,Y,Z,aa,cB,ab,ac,e int32
var cC,ad,ae,cD,af,ag,cE,ah,ai,aj,cF,cG,cH,cI,cJ,cK int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,ak,al,am,cV,an,ao int32
var f,cW,ap,aq,cX,ar,as,cY,at,au,av,cZ,c0,c1,c2,c3 int32
var c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,aw,ax,ay,df,az int32
var aA,g,dg,aB,aC,dh,aD,aE,di,aF,aG,aH,dj,dk,dl,dm int32
var dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,aI,aJ,aK,dz int32
var aL,aM,h,dA,aN,aO,dB,aP,aQ,dC,aR,aS,aT,dD,dE,dF int32
var dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,aU,aV,aW int32
var dT,aX,aY,i,dU,aZ,a0,dV,a1,a2,dW,a3,a4,a5,dX,dY int32
var dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,a6,a7 int32
var ed,a8,a9,j,ee,ba,bb,ef,bc,bd,eg,be,bf,bg,eh,ei int32
var ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey int32
var ez,eA,eB,bE,eC,eD,bF,eE int32
var eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU int64
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa int64
var fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq int64
var fr,fs int64
bG=m.G0
b=bG-288
m.G0=b
bh=16
n=l2+bh
bH= *_i32(a,uint32(n))
o=l2+48
bI= *_i32(a,uint32(o))
bl=4
bm= *_i32(a,uint32(l1+bl))
bi=20
bJ= *_i32(a,uint32(l2+bi))
bK= *_i32(a,uint32(l2+52))
bn=8
bo= *_i32(a,uint32(l1+bn))
bj=24
p=l2+bj
bL= *_i32(a,uint32(p))
q=l2+56
bM= *_i32(a,uint32(q))
bp=12
bq= *_i32(a,uint32(l1+bp))
bk=28
bN= *_i32(a,uint32(l2+bk))
bO= *_i32(a,uint32(l2+60))
r=l2+32
br= *_i32(a,uint32(r))
bs= *_i32(a,uint32(l1+bh))
s=l2+80
bP= *_i32(a,uint32(s))
t=l2+112
bQ= *_i32(a,uint32(t))
u=l2+96
bt= *_i32(a,uint32(u))
bu= *_i32(a,uint32(l2+36))
bv= *_i32(a,uint32(l1+bi))
bR= *_i32(a,uint32(l2+84))
bS= *_i32(a,uint32(l2+116))
bw= *_i32(a,uint32(l2+100))
v=l2+40
bx= *_i32(a,uint32(v))
by= *_i32(a,uint32(l1+bj))
w=l2+88
bT= *_i32(a,uint32(w))
x=l2+120
bU= *_i32(a,uint32(x))
y=l2+104
bz= *_i32(a,uint32(y))
bA= *_i32(a,uint32(l1))
bB= *_i32(a,uint32(l1+bk))
bV= *_i32(a,uint32(l2+92))
bC= *_i32(a,uint32(l2+108))
bW= *_i32(a,uint32(l2+124))
bD= *_i32(a,uint32(l2+44))
*_i32(a,uint32(l0+bk))=bB^(bV^bC&bW)^bD
*_i32(a,uint32(l0+bj))=bx^(by^(bT^bz&bU))
*_i32(a,uint32(l0+bi))=bu^(bv^(bR^bw&bS))
*_i32(a,uint32(l0+bh))=br^(bs^(bP^bt&bQ))
*_i32(a,uint32(l0+bp))=bC^(bq^(bN^bD&bO))
*_i32(a,uint32(l0+bn))=bz^(bo^(bL^bx&bM))
*_i32(a,uint32(l0+bl))=bw^(bm^(bJ^bu&bK))
*_i32(a,uint32(l0))=bt^(bA^(bH^br&bI))
eF= *_i64(a,uint32(x))
*_i64(a,uint32(b)+280)=eF
eG= *_i64(a,uint32(t))
*_i64(a,uint32(b)+272)=eG
eH= *_i64(a,uint32(u))
*_i64(a,uint32(b)+240)=eH
eI= *_i64(a,uint32(y))
*_i64(a,uint32(b)+248)=eI
eJ= *_i64(a,uint32(t))
*_i64(a,uint32(b)+224)=eJ
eK= *_i64(a,uint32(x))
*_i64(a,uint32(b)+232)=eK
z=b+256
A=b+240
B=b+224
bX= *_i32(a,uint32(B))
C= *_i32(a,uint32(A)+12)
D=22
c=1020
bY= *_i32(a,uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[158]))
E= *_i32(a,uint32(A)+8)
F=14
bZ= *_i32(a,uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[159]))
G= *_i32(a,uint32(A)+4)
H=6
b0= *_i32(a,uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[160]))
I= *_i32(a,uint32(A))
J=255
K=2
b1= *_i32(a,uint32(I&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z))=bX^(bY^(bZ^(b0^b1)))
b2= *_i32(a,uint32(B)+4)
b3= *_i32(a,uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[158]))
b4= *_i32(a,uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[159]))
b5= *_i32(a,uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[160]))
b6= *_i32(a,uint32(G&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+4)=b2^(b3^(b4^(b5^b6)))
b7= *_i32(a,uint32(B)+8)
b8= *_i32(a,uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[158]))
b9= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[159]))
ca= *_i32(a,uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[160]))
cb= *_i32(a,uint32(E&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+8)=b7^(b8^(b9^(ca^cb)))
cc= *_i32(a,uint32(B)+12)
cd= *_i32(a,uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[158]))
ce= *_i32(a,uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[159]))
cf= *_i32(a,uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[160]))
cg= *_i32(a,uint32(C&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+12)=cc^(cd^(ce^(cf^cg)))
eL= *_i64(a,uint32(b)+264)
*_i64(a,uint32(x))=eL
eM= *_i64(a,uint32(b)+256)
*_i64(a,uint32(t))=eM
eN= *_i64(a,uint32(s))
*_i64(a,uint32(b)+208)=eN
eO= *_i64(a,uint32(w))
*_i64(a,uint32(b)+216)=eO
eP= *_i64(a,uint32(u))
*_i64(a,uint32(b)+192)=eP
eQ= *_i64(a,uint32(y))
*_i64(a,uint32(b)+200)=eQ
L=b+256
N=b+208
O=b+192
ch= *_i32(a,uint32(O))
P= *_i32(a,uint32(N)+12)
Q=22
d=1020
ci= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[158]))
R= *_i32(a,uint32(N)+8)
S=14
cj= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[159]))
T= *_i32(a,uint32(N)+4)
U=6
ck= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[160]))
V= *_i32(a,uint32(N))
W=255
X=2
cl= *_i32(a,uint32(V&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L))=ch^(ci^(cj^(ck^cl)))
cm= *_i32(a,uint32(O)+4)
cn= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[158]))
co= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[159]))
cp= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[160]))
cq= *_i32(a,uint32(T&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+4)=cm^(cn^(co^(cp^cq)))
cr= *_i32(a,uint32(O)+8)
cs= *_i32(a,uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[158]))
ct= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[159]))
cu= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[160]))
cv= *_i32(a,uint32(R&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+8)=cr^(cs^(ct^(cu^cv)))
cw= *_i32(a,uint32(O)+12)
cx= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[158]))
cy= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[159]))
cz= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[160]))
cA= *_i32(a,uint32(P&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+12)=cw^(cx^(cy^(cz^cA)))
eR= *_i64(a,uint32(b)+264)
*_i64(a,uint32(y))=eR
eS= *_i64(a,uint32(b)+256)
*_i64(a,uint32(u))=eS
k=l2- -64
eT= *_i64(a,uint32(k))
*_i64(a,uint32(b)+176)=eT
l=l2+72
eU= *_i64(a,uint32(l))
*_i64(a,uint32(b)+184)=eU
eV= *_i64(a,uint32(s))
*_i64(a,uint32(b)+160)=eV
eW= *_i64(a,uint32(w))
*_i64(a,uint32(b)+168)=eW
Y=b+256
Z=b+176
aa=b+160
cB= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(Z)+12)
ac=22
e=1020
cC= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[158]))
ad= *_i32(a,uint32(Z)+8)
ae=14
cD= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[159]))
af= *_i32(a,uint32(Z)+4)
ag=6
cE= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[160]))
ah= *_i32(a,uint32(Z))
ai=255
aj=2
cF= *_i32(a,uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y))=cB^(cC^(cD^(cE^cF)))
cG= *_i32(a,uint32(aa)+4)
cH= *_i32(a,uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[158]))
cI= *_i32(a,uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[159]))
cJ= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[160]))
cK= *_i32(a,uint32(af&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+4)=cG^(cH^(cI^(cJ^cK)))
cL= *_i32(a,uint32(aa)+8)
cM= *_i32(a,uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[158]))
cN= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[159]))
cO= *_i32(a,uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[160]))
cP= *_i32(a,uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+8)=cL^(cM^(cN^(cO^cP)))
cQ= *_i32(a,uint32(aa)+12)
cR= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[158]))
cS= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[159]))
cT= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[160]))
cU= *_i32(a,uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+12)=cQ^(cR^(cS^(cT^cU)))
eX= *_i64(a,uint32(b)+264)
*_i64(a,uint32(w))=eX
eY= *_i64(a,uint32(b)+256)
*_i64(a,uint32(s))=eY
eZ= *_i64(a,uint32(o))
*_i64(a,uint32(b)+144)=eZ
e0= *_i64(a,uint32(q))
*_i64(a,uint32(b)+152)=e0
e1= *_i64(a,uint32(k))
*_i64(a,uint32(b)+128)=e1
e2= *_i64(a,uint32(l))
*_i64(a,uint32(b)+136)=e2
ak=b+256
al=b+144
am=b+128
cV= *_i32(a,uint32(am))
an= *_i32(a,uint32(al)+12)
ao=22
f=1020
cW= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[158]))
ap= *_i32(a,uint32(al)+8)
aq=14
cX= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[159]))
ar= *_i32(a,uint32(al)+4)
as=6
cY= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[160]))
at= *_i32(a,uint32(al))
au=255
av=2
cZ= *_i32(a,uint32(at&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak))=cV^(cW^(cX^(cY^cZ)))
c0= *_i32(a,uint32(am)+4)
c1= *_i32(a,uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[158]))
c2= *_i32(a,uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[159]))
c3= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[160]))
c4= *_i32(a,uint32(ar&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+4)=c0^(c1^(c2^(c3^c4)))
c5= *_i32(a,uint32(am)+8)
c6= *_i32(a,uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[158]))
c7= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[159]))
c8= *_i32(a,uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[160]))
c9= *_i32(a,uint32(ap&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+8)=c5^(c6^(c7^(c8^c9)))
da= *_i32(a,uint32(am)+12)
db= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[158]))
dc= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[159]))
dd= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[160]))
de= *_i32(a,uint32(an&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+12)=da^(db^(dc^(dd^de)))
e3= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l))=e3
e4= *_i64(a,uint32(b)+256)
*_i64(a,uint32(k))=e4
e5= *_i64(a,uint32(r))
*_i64(a,uint32(b)+112)=e5
e6= *_i64(a,uint32(v))
*_i64(a,uint32(b)+120)=e6
e7= *_i64(a,uint32(o))
*_i64(a,uint32(b)+96)=e7
e8= *_i64(a,uint32(q))
*_i64(a,uint32(b)+104)=e8
aw=b+256
ax=b+112
ay=b+96
df= *_i32(a,uint32(ay))
az= *_i32(a,uint32(ax)+12)
aA=22
g=1020
dg= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[158]))
aB= *_i32(a,uint32(ax)+8)
aC=14
dh= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[159]))
aD= *_i32(a,uint32(ax)+4)
aE=6
di= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[160]))
aF= *_i32(a,uint32(ax))
aG=255
aH=2
dj= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw))=df^(dg^(dh^(di^dj)))
dk= *_i32(a,uint32(ay)+4)
dl= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[158]))
dm= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[159]))
dn= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[160]))
do= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+4)=dk^(dl^(dm^(dn^do)))
dp= *_i32(a,uint32(ay)+8)
dq= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[158]))
dr= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[159]))
ds= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[160]))
dt= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+8)=dp^(dq^(dr^(ds^dt)))
du= *_i32(a,uint32(ay)+12)
dv= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[158]))
dw= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[159]))
dx= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[160]))
dy= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+12)=du^(dv^(dw^(dx^dy)))
e9= *_i64(a,uint32(b)+264)
*_i64(a,uint32(q))=e9
fa= *_i64(a,uint32(b)+256)
*_i64(a,uint32(o))=fa
fb= *_i64(a,uint32(n))
*_i64(a,uint32(b)+80)=fb
fc= *_i64(a,uint32(p))
*_i64(a,uint32(b)+88)=fc
fd= *_i64(a,uint32(r))
*_i64(a,uint32(b)+64)=fd
fe= *_i64(a,uint32(v))
*_i64(a,uint32(b)+72)=fe
aI=b+256
aJ=b+80
aK=b- -64
dz= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(aJ)+12)
aM=22
h=1020
dA= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[158]))
aN= *_i32(a,uint32(aJ)+8)
aO=14
dB= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[159]))
aP= *_i32(a,uint32(aJ)+4)
aQ=6
dC= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
aR= *_i32(a,uint32(aJ))
aS=255
aT=2
dD= *_i32(a,uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI))=dz^(dA^(dB^(dC^dD)))
dE= *_i32(a,uint32(aK)+4)
dF= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dG= *_i32(a,uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dH= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
dI= *_i32(a,uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+4)=dE^(dF^(dG^(dH^dI)))
dJ= *_i32(a,uint32(aK)+8)
dK= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dL= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dM= *_i32(a,uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
dN= *_i32(a,uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+8)=dJ^(dK^(dL^(dM^dN)))
dO= *_i32(a,uint32(aK)+12)
dP= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dQ= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dR= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
dS= *_i32(a,uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+12)=dO^(dP^(dQ^(dR^dS)))
ff= *_i64(a,uint32(b)+264)
*_i64(a,uint32(v))=ff
fg= *_i64(a,uint32(b)+256)
*_i64(a,uint32(r))=fg
fh= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+48)=fh
fi= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+56)=fi
fj= *_i64(a,uint32(n))
*_i64(a,uint32(b)+32)=fj
fk= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=fk
aU=b+256
aV=b+48
aW=b+32
dT= *_i32(a,uint32(aW))
aX= *_i32(a,uint32(aV)+12)
aY=22
i=1020
dU= *_i32(a,uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[158]))
aZ= *_i32(a,uint32(aV)+8)
a0=14
dV= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[159]))
a1= *_i32(a,uint32(aV)+4)
a2=6
dW= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[160]))
a3= *_i32(a,uint32(aV))
a4=255
a5=2
dX= *_i32(a,uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU))=dT^(dU^(dV^(dW^dX)))
dY= *_i32(a,uint32(aW)+4)
dZ= *_i32(a,uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[158]))
d0= *_i32(a,uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[159]))
d1= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[160]))
d2= *_i32(a,uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+4)=dY^(dZ^(d0^(d1^d2)))
d3= *_i32(a,uint32(aW)+8)
d4= *_i32(a,uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[158]))
d5= *_i32(a,uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[159]))
d6= *_i32(a,uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[160]))
d7= *_i32(a,uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+8)=d3^(d4^(d5^(d6^d7)))
d8= *_i32(a,uint32(aW)+12)
d9= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[158]))
ea= *_i32(a,uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[159]))
eb= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[160]))
ec= *_i32(a,uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+12)=d8^(d9^(ea^(eb^ec)))
fl= *_i64(a,uint32(b)+264)
*_i64(a,uint32(p))=fl
fm= *_i64(a,uint32(b)+256)
*_i64(a,uint32(n))=fm
fn= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=fn
fo= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=fo
fp= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=fp
fq= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=fq
a6=b+256
a7=b+16
ed= *_i32(a,uint32(b))
a8= *_i32(a,uint32(a7)+12)
a9=22
j=1020
ee= *_i32(a,uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[158]))
ba= *_i32(a,uint32(a7)+8)
bb=14
ef= *_i32(a,uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[159]))
bc= *_i32(a,uint32(a7)+4)
bd=6
eg= *_i32(a,uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[160]))
be= *_i32(a,uint32(a7))
bf=255
bg=2
eh= *_i32(a,uint32(be&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6))=ed^(ee^(ef^(eg^eh)))
ei= *_i32(a,uint32(b)+4)
ej= *_i32(a,uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[158]))
ek= *_i32(a,uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[159]))
el= *_i32(a,uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[160]))
em= *_i32(a,uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+4)=ei^(ej^(ek^(el^em)))
en= *_i32(a,uint32(b)+8)
eo= *_i32(a,uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[158]))
ep= *_i32(a,uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[159]))
eq= *_i32(a,uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[160]))
er= *_i32(a,uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+8)=en^(eo^(ep^(eq^er)))
es= *_i32(a,uint32(b)+12)
et= *_i32(a,uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[158]))
eu= *_i32(a,uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[159]))
ev= *_i32(a,uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[160]))
ew= *_i32(a,uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+12)=es^(et^(eu^(ev^ew)))
fr= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l2)+8)=fr
fs= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l2))=fs
ex= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=bq^ex
ey= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=bo^ey
ez= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=bm^ez
eA= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bA^eA
eB= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bs^eB
bE=l2+68
eC= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=bv^eC
eD= *_i32(a,uint32(l))
*_i32(a,uint32(l))=by^eD
bF=l2+76
eE= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=bB^eE
m.G0=b+288
return
}
func Fn36879(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bG,b,bh,n,bH,o,bI,bi,bJ,bl,bK,bL,bj,p,bM,bm int32
var bN,q,bO,bk,bP,bn,bQ,bR,r,bo,s,bS,bT,t,bU,u int32
var bp,bq,bV,bW,bX,br,v,bs,w,bY,bZ,x,b0,y,bt,b1 int32
var bu,b2,b3,bv,b4,bw,bx,by,bz,bA,bB,bC,bD,z,A,B int32
var b5,C,D,c,b6,E,F,b7,G,H,b8,I,J,K,b9,ca int32
var cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,L,N int32
var O,cp,P,Q,d,cq,R,S,cr,T,U,cs,V,W,X,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,k int32
var l,Y,Z,aa,cJ,ab,ac,e,cK,ad,ae,cL,af,ag,cM,ah int32
var ai,aj,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int32
var c1,c2,ak,al,am,c3,an,ao,f,c4,ap,aq,c5,ar,as,c6 int32
var at,au,av,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj int32
var dk,dl,dm,aw,ax,ay,dn,az,aA,g,do,aB,aC,dp,aD,aE int32
var dq,aF,aG,aH,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC int32
var dD,dE,dF,dG,aI,aJ,aK,dH,aL,aM,h,dI,aN,aO,dJ,aP int32
var aQ,dK,aR,aS,aT,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV int32
var dW,dX,dY,dZ,d0,aU,aV,aW,d1,aX,aY,i,d2,aZ,a0,d3 int32
var a1,a2,d4,a3,a4,a5,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee int32
var ef,eg,eh,ei,ej,ek,a6,a7,el,a8,a9,j,em,ba,bb,en int32
var bc,bd,eo,be,bf,bg,ep,eq,er,es,et,eu,ev,ew,ex,ey int32
var ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,bE,eK,eL,bF,eM int32
var eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2 int64
var e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi int64
var fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy int64
var fz,fA int64
bG=m.G0
b=bG-288
m.G0=b
bh=16
n=l2+bh
bH= *_i32(a,uint32(n))
o=l2+48
bI= *_i32(a,uint32(o))
bi=20
bJ= *_i32(a,uint32(l2+bi))
bl=4
bK= *_i32(a,uint32(l1+bl))
bL= *_i32(a,uint32(l2+52))
bj=24
p=l2+bj
bM= *_i32(a,uint32(p))
bm=8
bN= *_i32(a,uint32(l1+bm))
q=l2+56
bO= *_i32(a,uint32(q))
bk=28
bP= *_i32(a,uint32(l2+bk))
bn=12
bQ= *_i32(a,uint32(l1+bn))
bR= *_i32(a,uint32(l2+60))
r=l2+32
bo= *_i32(a,uint32(r))
s=l2+80
bS= *_i32(a,uint32(s))
bT= *_i32(a,uint32(l1+bh))
t=l2+112
bU= *_i32(a,uint32(t))
u=l2+96
bp= *_i32(a,uint32(u))
bq= *_i32(a,uint32(l2+36))
bV= *_i32(a,uint32(l2+84))
bW= *_i32(a,uint32(l1+bi))
bX= *_i32(a,uint32(l2+116))
br= *_i32(a,uint32(l2+100))
v=l2+40
bs= *_i32(a,uint32(v))
w=l2+88
bY= *_i32(a,uint32(w))
bZ= *_i32(a,uint32(l1+bj))
x=l2+120
b0= *_i32(a,uint32(x))
y=l2+104
bt= *_i32(a,uint32(y))
b1= *_i32(a,uint32(l1))
bu= *_i32(a,uint32(l2+44))
b2= *_i32(a,uint32(l2+92))
b3= *_i32(a,uint32(l1+bk))
bv= *_i32(a,uint32(l2+108))
b4= *_i32(a,uint32(l2+124))
bw=bu^(b2^b3^bv&b4)
*_i32(a,uint32(l0+bk))=bw
bx=bs^(bt&b0^(bY^bZ))
*_i32(a,uint32(l0+bj))=bx
by=bq^(br&bX^(bV^bW))
*_i32(a,uint32(l0+bi))=by
bz=bo^(bp&bU^(bS^bT))
*_i32(a,uint32(l0+bh))=bz
bA=bv^(bR&bu^(bP^bQ))
*_i32(a,uint32(l0+bn))=bA
bB=bt^(bs&bO^(bM^bN))
*_i32(a,uint32(l0+bm))=bB
bC=br^(bq&bL^(bJ^bK))
*_i32(a,uint32(l0+bl))=bC
bD=bp^(bo&bI^(bH^b1))
*_i32(a,uint32(l0))=bD
eN= *_i64(a,uint32(x))
*_i64(a,uint32(b)+280)=eN
eO= *_i64(a,uint32(t))
*_i64(a,uint32(b)+272)=eO
eP= *_i64(a,uint32(u))
*_i64(a,uint32(b)+240)=eP
eQ= *_i64(a,uint32(y))
*_i64(a,uint32(b)+248)=eQ
eR= *_i64(a,uint32(t))
*_i64(a,uint32(b)+224)=eR
eS= *_i64(a,uint32(x))
*_i64(a,uint32(b)+232)=eS
z=b+256
A=b+240
B=b+224
b5= *_i32(a,uint32(B))
C= *_i32(a,uint32(A)+12)
D=22
c=1020
b6= *_i32(a,uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[158]))
E= *_i32(a,uint32(A)+8)
F=14
b7= *_i32(a,uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[159]))
G= *_i32(a,uint32(A)+4)
H=6
b8= *_i32(a,uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[160]))
I= *_i32(a,uint32(A))
J=255
K=2
b9= *_i32(a,uint32(I&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z))=b5^(b6^(b7^(b8^b9)))
ca= *_i32(a,uint32(B)+4)
cb= *_i32(a,uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[158]))
cc= *_i32(a,uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[159]))
cd= *_i32(a,uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[160]))
ce= *_i32(a,uint32(G&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+4)=ca^(cb^(cc^(cd^ce)))
cf= *_i32(a,uint32(B)+8)
cg= *_i32(a,uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[158]))
ch= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[159]))
ci= *_i32(a,uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[160]))
cj= *_i32(a,uint32(E&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+8)=cf^(cg^(ch^(ci^cj)))
ck= *_i32(a,uint32(B)+12)
cl= *_i32(a,uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[158]))
cm= *_i32(a,uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[159]))
cn= *_i32(a,uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[160]))
co= *_i32(a,uint32(C&J<<(uint(K)%32))+uint32(_consts[161]))
*_i32(a,uint32(z)+12)=ck^(cl^(cm^(cn^co)))
eT= *_i64(a,uint32(b)+264)
*_i64(a,uint32(x))=eT
eU= *_i64(a,uint32(b)+256)
*_i64(a,uint32(t))=eU
eV= *_i64(a,uint32(s))
*_i64(a,uint32(b)+208)=eV
eW= *_i64(a,uint32(w))
*_i64(a,uint32(b)+216)=eW
eX= *_i64(a,uint32(u))
*_i64(a,uint32(b)+192)=eX
eY= *_i64(a,uint32(y))
*_i64(a,uint32(b)+200)=eY
L=b+256
N=b+208
O=b+192
cp= *_i32(a,uint32(O))
P= *_i32(a,uint32(N)+12)
Q=22
d=1020
cq= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[158]))
R= *_i32(a,uint32(N)+8)
S=14
cr= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[159]))
T= *_i32(a,uint32(N)+4)
U=6
cs= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[160]))
V= *_i32(a,uint32(N))
W=255
X=2
ct= *_i32(a,uint32(V&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L))=cp^(cq^(cr^(cs^ct)))
cu= *_i32(a,uint32(O)+4)
cv= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[158]))
cw= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[159]))
cx= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[160]))
cy= *_i32(a,uint32(T&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+4)=cu^(cv^(cw^(cx^cy)))
cz= *_i32(a,uint32(O)+8)
cA= *_i32(a,uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[158]))
cB= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[159]))
cC= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[160]))
cD= *_i32(a,uint32(R&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+8)=cz^(cA^(cB^(cC^cD)))
cE= *_i32(a,uint32(O)+12)
cF= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[158]))
cG= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[159]))
cH= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[160]))
cI= *_i32(a,uint32(P&W<<(uint(X)%32))+uint32(_consts[161]))
*_i32(a,uint32(L)+12)=cE^(cF^(cG^(cH^cI)))
eZ= *_i64(a,uint32(b)+264)
*_i64(a,uint32(y))=eZ
e0= *_i64(a,uint32(b)+256)
*_i64(a,uint32(u))=e0
k=l2- -64
e1= *_i64(a,uint32(k))
*_i64(a,uint32(b)+176)=e1
l=l2+72
e2= *_i64(a,uint32(l))
*_i64(a,uint32(b)+184)=e2
e3= *_i64(a,uint32(s))
*_i64(a,uint32(b)+160)=e3
e4= *_i64(a,uint32(w))
*_i64(a,uint32(b)+168)=e4
Y=b+256
Z=b+176
aa=b+160
cJ= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(Z)+12)
ac=22
e=1020
cK= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[158]))
ad= *_i32(a,uint32(Z)+8)
ae=14
cL= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[159]))
af= *_i32(a,uint32(Z)+4)
ag=6
cM= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[160]))
ah= *_i32(a,uint32(Z))
ai=255
aj=2
cN= *_i32(a,uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y))=cJ^(cK^(cL^(cM^cN)))
cO= *_i32(a,uint32(aa)+4)
cP= *_i32(a,uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[158]))
cQ= *_i32(a,uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[159]))
cR= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[160]))
cS= *_i32(a,uint32(af&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+4)=cO^(cP^(cQ^(cR^cS)))
cT= *_i32(a,uint32(aa)+8)
cU= *_i32(a,uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[158]))
cV= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[159]))
cW= *_i32(a,uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[160]))
cX= *_i32(a,uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+8)=cT^(cU^(cV^(cW^cX)))
cY= *_i32(a,uint32(aa)+12)
cZ= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[158]))
c0= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[159]))
c1= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[160]))
c2= *_i32(a,uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[161]))
*_i32(a,uint32(Y)+12)=cY^(cZ^(c0^(c1^c2)))
e5= *_i64(a,uint32(b)+264)
*_i64(a,uint32(w))=e5
e6= *_i64(a,uint32(b)+256)
*_i64(a,uint32(s))=e6
e7= *_i64(a,uint32(o))
*_i64(a,uint32(b)+144)=e7
e8= *_i64(a,uint32(q))
*_i64(a,uint32(b)+152)=e8
e9= *_i64(a,uint32(k))
*_i64(a,uint32(b)+128)=e9
fa= *_i64(a,uint32(l))
*_i64(a,uint32(b)+136)=fa
ak=b+256
al=b+144
am=b+128
c3= *_i32(a,uint32(am))
an= *_i32(a,uint32(al)+12)
ao=22
f=1020
c4= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[158]))
ap= *_i32(a,uint32(al)+8)
aq=14
c5= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[159]))
ar= *_i32(a,uint32(al)+4)
as=6
c6= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[160]))
at= *_i32(a,uint32(al))
au=255
av=2
c7= *_i32(a,uint32(at&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak))=c3^(c4^(c5^(c6^c7)))
c8= *_i32(a,uint32(am)+4)
c9= *_i32(a,uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[158]))
da= *_i32(a,uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[159]))
db= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[160]))
dc= *_i32(a,uint32(ar&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+4)=c8^(c9^(da^(db^dc)))
dd= *_i32(a,uint32(am)+8)
de= *_i32(a,uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[158]))
df= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[159]))
dg= *_i32(a,uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[160]))
dh= *_i32(a,uint32(ap&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+8)=dd^(de^(df^(dg^dh)))
di= *_i32(a,uint32(am)+12)
dj= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[158]))
dk= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[159]))
dl= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[160]))
dm= *_i32(a,uint32(an&au<<(uint(av)%32))+uint32(_consts[161]))
*_i32(a,uint32(ak)+12)=di^(dj^(dk^(dl^dm)))
fb= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l))=fb
fc= *_i64(a,uint32(b)+256)
*_i64(a,uint32(k))=fc
fd= *_i64(a,uint32(r))
*_i64(a,uint32(b)+112)=fd
fe= *_i64(a,uint32(v))
*_i64(a,uint32(b)+120)=fe
ff= *_i64(a,uint32(o))
*_i64(a,uint32(b)+96)=ff
fg= *_i64(a,uint32(q))
*_i64(a,uint32(b)+104)=fg
aw=b+256
ax=b+112
ay=b+96
dn= *_i32(a,uint32(ay))
az= *_i32(a,uint32(ax)+12)
aA=22
g=1020
do= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[158]))
aB= *_i32(a,uint32(ax)+8)
aC=14
dp= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[159]))
aD= *_i32(a,uint32(ax)+4)
aE=6
dq= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[160]))
aF= *_i32(a,uint32(ax))
aG=255
aH=2
dr= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw))=dn^(do^(dp^(dq^dr)))
ds= *_i32(a,uint32(ay)+4)
dt= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[158]))
du= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[159]))
dv= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[160]))
dw= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+4)=ds^(dt^(du^(dv^dw)))
dx= *_i32(a,uint32(ay)+8)
dy= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[158]))
dz= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[159]))
dA= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[160]))
dB= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+8)=dx^(dy^(dz^(dA^dB)))
dC= *_i32(a,uint32(ay)+12)
dD= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[158]))
dE= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[159]))
dF= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[160]))
dG= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[161]))
*_i32(a,uint32(aw)+12)=dC^(dD^(dE^(dF^dG)))
fh= *_i64(a,uint32(b)+264)
*_i64(a,uint32(q))=fh
fi= *_i64(a,uint32(b)+256)
*_i64(a,uint32(o))=fi
fj= *_i64(a,uint32(n))
*_i64(a,uint32(b)+80)=fj
fk= *_i64(a,uint32(p))
*_i64(a,uint32(b)+88)=fk
fl= *_i64(a,uint32(r))
*_i64(a,uint32(b)+64)=fl
fm= *_i64(a,uint32(v))
*_i64(a,uint32(b)+72)=fm
aI=b+256
aJ=b+80
aK=b- -64
dH= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(aJ)+12)
aM=22
h=1020
dI= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[158]))
aN= *_i32(a,uint32(aJ)+8)
aO=14
dJ= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[159]))
aP= *_i32(a,uint32(aJ)+4)
aQ=6
dK= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
aR= *_i32(a,uint32(aJ))
aS=255
aT=2
dL= *_i32(a,uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI))=dH^(dI^(dJ^(dK^dL)))
dM= *_i32(a,uint32(aK)+4)
dN= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dO= *_i32(a,uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dP= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
dQ= *_i32(a,uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+4)=dM^(dN^(dO^(dP^dQ)))
dR= *_i32(a,uint32(aK)+8)
dS= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dT= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dU= *_i32(a,uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
dV= *_i32(a,uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+8)=dR^(dS^(dT^(dU^dV)))
dW= *_i32(a,uint32(aK)+12)
dX= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[158]))
dY= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[159]))
dZ= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[160]))
d0= *_i32(a,uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[161]))
*_i32(a,uint32(aI)+12)=dW^(dX^(dY^(dZ^d0)))
fn= *_i64(a,uint32(b)+264)
*_i64(a,uint32(v))=fn
fo= *_i64(a,uint32(b)+256)
*_i64(a,uint32(r))=fo
fp= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+48)=fp
fq= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+56)=fq
fr= *_i64(a,uint32(n))
*_i64(a,uint32(b)+32)=fr
fs= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=fs
aU=b+256
aV=b+48
aW=b+32
d1= *_i32(a,uint32(aW))
aX= *_i32(a,uint32(aV)+12)
aY=22
i=1020
d2= *_i32(a,uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[158]))
aZ= *_i32(a,uint32(aV)+8)
a0=14
d3= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[159]))
a1= *_i32(a,uint32(aV)+4)
a2=6
d4= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[160]))
a3= *_i32(a,uint32(aV))
a4=255
a5=2
d5= *_i32(a,uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU))=d1^(d2^(d3^(d4^d5)))
d6= *_i32(a,uint32(aW)+4)
d7= *_i32(a,uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[158]))
d8= *_i32(a,uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[159]))
d9= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[160]))
ea= *_i32(a,uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+4)=d6^(d7^(d8^(d9^ea)))
eb= *_i32(a,uint32(aW)+8)
ec= *_i32(a,uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[158]))
ed= *_i32(a,uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[159]))
ee= *_i32(a,uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[160]))
ef= *_i32(a,uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+8)=eb^(ec^(ed^(ee^ef)))
eg= *_i32(a,uint32(aW)+12)
eh= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[158]))
ei= *_i32(a,uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[159]))
ej= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[160]))
ek= *_i32(a,uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[161]))
*_i32(a,uint32(aU)+12)=eg^(eh^(ei^(ej^ek)))
ft= *_i64(a,uint32(b)+264)
*_i64(a,uint32(p))=ft
fu= *_i64(a,uint32(b)+256)
*_i64(a,uint32(n))=fu
fv= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=fv
fw= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=fw
fx= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=fx
fy= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=fy
a6=b+256
a7=b+16
el= *_i32(a,uint32(b))
a8= *_i32(a,uint32(a7)+12)
a9=22
j=1020
em= *_i32(a,uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[158]))
ba= *_i32(a,uint32(a7)+8)
bb=14
en= *_i32(a,uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[159]))
bc= *_i32(a,uint32(a7)+4)
bd=6
eo= *_i32(a,uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[160]))
be= *_i32(a,uint32(a7))
bf=255
bg=2
ep= *_i32(a,uint32(be&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6))=el^(em^(en^(eo^ep)))
eq= *_i32(a,uint32(b)+4)
er= *_i32(a,uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[158]))
es= *_i32(a,uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[159]))
et= *_i32(a,uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[160]))
eu= *_i32(a,uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+4)=eq^(er^(es^(et^eu)))
ev= *_i32(a,uint32(b)+8)
ew= *_i32(a,uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[158]))
ex= *_i32(a,uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[159]))
ey= *_i32(a,uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[160]))
ez= *_i32(a,uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+8)=ev^(ew^(ex^(ey^ez)))
eA= *_i32(a,uint32(b)+12)
eB= *_i32(a,uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[158]))
eC= *_i32(a,uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[159]))
eD= *_i32(a,uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[160]))
eE= *_i32(a,uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[161]))
*_i32(a,uint32(a6)+12)=eA^(eB^(eC^(eD^eE)))
fz= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l2)+8)=fz
fA= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l2))=fA
eF= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=eF^bA
eG= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=eG^bB
eH= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=eH^bC
eI= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=eI^bD
eJ= *_i32(a,uint32(k))
*_i32(a,uint32(k))=eJ^bz
bE=l2+68
eK= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=eK^by
eL= *_i32(a,uint32(l))
*_i32(a,uint32(l))=eL^bx
bF=l2+76
eM= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=eM^bw
m.G0=b+288
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
