//go:build !arm64 && !amd64

package p139
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p138"
"math"
"unsafe"
)
func Fn917(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,ab,b,u,j,v,w,k,x,ac,ad,ae,af,ag,ah,y int32
var z,d,c,A,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,B,aO,aP,aQ,aR,aS,C,D,aT,E,aU,aV int32
var aW,F,aX,G,aY,aZ,H,I,a0,J,a1,a2,a3,K,a4,a5 int32
var a6,a7,e,l,g,L,N,a8,a9,ba,O,P,Q,R,n,S int32
var o,p,T,f,U,q,bb,bc,bd,be,V,W,r,X,Y,bf int32
var s,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,h,Z,t,aa,bu int64
var bv int64
_,_,_,_,_,_=ag,an,as,aL,aV,a2
i=0
ab=m.G0
b=ab-320
m.G0=b
u=i
j=i
v=i
w= -1
i:if w!=1{goto j
}
d=u
c=j
A=v
k:if A!=0{goto l
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
ai=Fn13254(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0))=ai
*_i32(a,uint32(d))=775
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
bj=int64(*_u32(a,uint32(l1)+16))
Fn11550(m,l0,8534613,9,bj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
al= *(*int32)(unsafe.Add(a,_consts[0]))
bk= *_i64(a,uint32(l1)+32)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=bk
am= *_i32(a,uint32(l0))
an=Fn13285(m,am,al,b+264)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
ap= *(*int32)(unsafe.Add(a,_consts[1]))
aq= *_i32(a,uint32(l1))
bl= *_i64(a,uint32(aq)+24)
*_i32(a,uint32(b)+288)=5
*_f64(a,uint32(b)+280)=base.F64_convert_i64_s(bl)
ar= *_i32(a,uint32(l0))
as=Fn13285(m,ar,ap,b+280)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
au= *_i32(a,uint32(l1))
bm= *_i64(a,uint32(au)+32)
Fn11553(m,l0,8586700,10,base.F64_convert_i64_s(bm))
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aw= *_i32(a,uint32(l1))
bn= *_i64(a,uint32(aw)+40)
Fn11553(m,l0,8533854,11,base.F64_convert_i64_s(bn))
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
ay= *_i32(a,uint32(l1))
bo= *_i64(a,uint32(ay)+72)
Fn11550(m,l0,8594932,11,bo)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aA= *_i32(a,uint32(l1))
bp= *_i64(a,uint32(aA)+48)
Fn11550(m,l0,8559418,8,bp)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aC= *_i32(a,uint32(l1))
bq= *_i64(a,uint32(aC)+56)
Fn11550(m,l0,8563439,16,bq)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aE= *_i32(a,uint32(l1))
br= *_i64(a,uint32(aE)+64)
Fn11550(m,l0,8596422,8,br)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aG= *_i32(a,uint32(l1))
bs= *_i64(a,uint32(aG)+88)
Fn11550(m,l0,8929942,10,bs)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aI= *(*int32)(unsafe.Add(a,_consts[2]))
aJ= *_i32(a,uint32(l1))
bt= *_i64(a,uint32(aJ)+80)
*_i32(a,uint32(b)+304)=5
*_f64(a,uint32(b)+296)=base.F64_convert_i64_s(bt)
aK= *_i32(a,uint32(l0))
aL=Fn13285(m,aK,aI,b+296)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
Fn11556(m,l0,8915469,11,8694960,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l2==0{goto m
}
n:a7= *(*int32)(unsafe.Add(a,_consts[3]))
if a7==0{goto o
}
p: *(*int32)(unsafe.Add(a,_consts[4]))=c
q=1
c:m.G0=b+320
return q
q:base.Wasm_trap_unreachable()
for{}
r:goto q
a:be=int32(m.ExcTag)
bv=int64(m.ExcVals[0])
m.ExcPending=0
if be==0{goto s
}
m.ExcPending=1
t:return 0
l: *(*int32)(unsafe.Add(a,_consts[4]))=c
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
bb= *(*int32)(unsafe.Add(a,_consts[3]))
if bb==0{goto u
}
v: *(*int32)(unsafe.Add(a,_consts[4]))=c
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
Fn13860(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto r
j: *_i32(a,uint32(l0)+8)=1
k=0
if l1==k{q=k
goto c
}
x=l0+8
ac= *(*int32)(unsafe.Add(a,_consts[3]))
if ac==0{goto w
}
x:ag=28089328
ah= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=b+48
y=b+48
z=b+12
if z==0{goto y
}
*_i32(a,uint32(y)+4)=1
*_i32(a,uint32(y))=z
d=x
c=ah
A=0
goto k
w: *_i32(a,uint32(b)+312)=j
*_i32(a,uint32(b)+316)=x
ad= *_i32(a,uint32(l1))
ae=Fn877(m,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{q=k
goto c
}
goto x
y:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
B=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+256)=775
*_i32(a,uint32(b)+248)=B
*_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aP=Fn13254(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+224)=775
*_i32(a,uint32(b)+216)=aP
aR= *_i32(a,uint32(l1)+16)
if aR!=0{goto z
}
A: *_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
G=Fn13254(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+240)=775
*_i32(a,uint32(b)+232)=G
aZ= *_i32(a,uint32(l1))
H= *_i32(a,uint32(aZ)+128)
if H!=0{goto B
}
C: *_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
Fn11557(m,l0,8459633,10,b+248)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
Fn11557(m,l0,8459679,12,b+232)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
Fn11557(m,l0,8712539,17,b+216)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto n
z:h=0
D:aS= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(aS+base.I32_wrap_i64(h)<<2))
if C==0{goto d
}
D=C
Z=0
E: *_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
aT= *_i32(a,uint32(l1))
E=D+aT
Fn918(m,b+32,E)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
aV=Fn13301(m,B,b+32)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
t=Z+1
F= *_i32(a,uint32(E))
if F!=0{D=F
Z=t
goto E
}
if t==0{goto d
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
Fn11558(m,b+216,h,t)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d:aa=h+1
bu=int64(*_u32(a,uint32(l1)+16))
if uint64(aa)<uint64(bu){h=aa
goto D
}
goto A
B:I=H
F: *_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
a0= *_i32(a,uint32(l1))
J=I+a0
Fn918(m,b+16,J)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+316)=d
*_i32(a,uint32(b)+312)=c
a2=Fn13301(m,G,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
K= *_i32(a,uint32(J))
if K!=0{I=K
goto F
}
goto C
o: *_i32(a,uint32(b)+312)=c
*_i32(a,uint32(b)+316)=d
e= *_i32(a,uint32(l1))
l=0
g= *_i32(a,uint32(e))
L=g&128
N=g&15
if N==l{o=l
p=l
goto b
}
a8=28255056
a9= *(*int32)(unsafe.Add(a,_consts[5]))
if a9!=a8{goto G
}
H:ba= *(*int32)(unsafe.Add(a,_consts[6]))
O= *_i32(a,uint32(e)+4)
if ba!=O&1073741823{goto e
}
if g&3!=1{goto f
}
P= *_i32(a,uint32(e)+20)
if P==0{goto f
}
*_i32(a,uint32(e)+20)=P-1
I:goto p
e:goto I
b:T=e+4
J:f= *_i32(a,uint32(T))
if f==f{goto K
}
U=f
L: *_i32(a,uint32(T))=U
if f!=f{goto J
}
if N==0{goto g
}
if L==0{goto g
}
*_i32(a,uint32(p)+80)=0
g:goto e
G:Fn37797(m)
a=m.M
goto H
f:if L!=0{goto M
}
N:Q=O<<1&(g<<29)>>31&2147483647
R= *_i32(a,uint32(e)+12)
n= *_i32(a,uint32(e)+16)
*_i32(a,uint32(R))=n
S=28255056
if n==28255128{o=Q
p=S
goto b
}
*_i32(a,uint32(n-4))=R
o=Q
p=S
goto b
M: *(*int32)(unsafe.Add(a,_consts[7]))=e+16
goto N
K:U=o
goto L
u:bc= *_i32(a,uint32(l1))
Fn37808(m,bc)
a=m.M
goto v
s:V=int32(bv)
m.G0=b
W= *_i32(a,uint32(V+4))
r= *_i32(a,uint32(V))
X=b+12
Y= *_i32(a,uint32(r)+4)
if Y==0{goto h
}
if X==0{goto h
}
bf= *_i32(a,uint32(r))
if bf==X{goto O
}
s=0
P:if s!=0{goto Q
}
Fn14365(m,r,W)
a=m.M
bi=m.ExcPending
if bi!=0{goto t
}
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
O:s=Y
goto P
Q:bg= *_i32(a,uint32(b)+316)
bh= *_i32(a,uint32(b)+312)
u=bg
j=bh
v=W
w=s
goto i
}
func Fn919(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,am,b,p,G,l,H,I,q,J,r,an,K,ao,ap,aq int32
var ar,as,at,L,N,c,O,d,e,f,au,P,av,Q,h,s int32
var aw,t,u,v,R,S,T,w,U,x,V,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,W,aZ,i,y,n,X,Y,a0,a1 int32
var a2,Z,aa,ab,ac,z,ad,A,B,ae,k,af,a3,a4,a5,a6 int32
var ag,ah,C,ai,aj,a7,D,a8,a9,ba,bb,bc int32
var o,ak,E,F,al,bd,be,g,bf,bg,bh,bi,bj,bk,bl,bm int64
var bn,bo,bp int64
_,_,_,_,_,_,_,_=as,az,aD,aH,aL,aP,aT,aX
j=0
am=m.G0
b=am-320
m.G0=b
p=l2+8
G= -1
l=j
H=j
I=j
q=j
o=0
J=j
k:if G!=1{goto l
}
c=l
O=H
d=I
e=q
g=o
f=J
m:if O!=0{goto n
}
au= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(au+e<<2))
if P==0{goto d
}
bf= *_i64(a,uint32(d))
av= *_i32(a,uint32(l0))
Q=P
o:h=av+Q
bg= *_i64(a,uint32(h)+96)
if bg!=bf{goto b
}
s= *_i32(a,uint32(h)+104)
aw= *_i32(a,uint32(l1)+16)
if s!=aw{goto b
}
*_i32(a,uint32(b)+300)=e
*_i32(a,uint32(b)+296)=c
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
t=0
if s==t{x=t
goto e
}
u=h+108
v=l1+20
R=s
p:S=int32(*_u8(a,uint32(u)))
T=int32(*_u8(a,uint32(v)))
if S==T{goto q
}
x=S-T
e:if x!=0{goto b
}
*_i32(a,uint32(b)+300)=e
*_i32(a,uint32(b)+296)=c
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
V=Fn13254(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l2))=V
*_i32(a,uint32(f))=775
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
ay= *(*int32)(unsafe.Add(a,_consts[8]))
bh= *_i64(a,uint32(h)+24)
*_i32(a,uint32(b)+192)=4
*_i64(a,uint32(b)+184)=bh
az=Fn13285(m,V,ay,b+184)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aB= *(*int32)(unsafe.Add(a,_consts[9]))
bi= *_i64(a,uint32(h)+56)
*_i32(a,uint32(b)+208)=4
*_i64(a,uint32(b)+200)=bi
aC= *_i32(a,uint32(l2))
aD=Fn13285(m,aC,aB,b+200)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aF= *(*int32)(unsafe.Add(a,_consts[10]))
bj= *_i64(a,uint32(h)+40)
*_i32(a,uint32(b)+224)=4
*_i64(a,uint32(b)+216)=bj
aG= *_i32(a,uint32(l2))
aH=Fn13285(m,aG,aF,b+216)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aJ= *(*int32)(unsafe.Add(a,_consts[11]))
bk= *_i64(a,uint32(h)+32)
*_i32(a,uint32(b)+240)=4
*_i64(a,uint32(b)+232)=bk
aK= *_i32(a,uint32(l2))
aL=Fn13285(m,aK,aJ,b+232)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aN= *(*int32)(unsafe.Add(a,_consts[12]))
bl= *_i64(a,uint32(h)+48)
*_i32(a,uint32(b)+256)=4
*_i64(a,uint32(b)+248)=bl
aO= *_i32(a,uint32(l2))
aP=Fn13285(m,aO,aN,b+248)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aR= *(*int32)(unsafe.Add(a,_consts[0]))
bm= *_i64(a,uint32(h)+8)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=bm
aS= *_i32(a,uint32(l2))
aT=Fn13285(m,aS,aR,b+264)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
aV= *(*int32)(unsafe.Add(a,_consts[13]))
bn= *_i64(a,uint32(h)+16)
*_i32(a,uint32(b)+288)=4
*_i64(a,uint32(b)+280)=bn
aW= *_i32(a,uint32(l2))
aX=Fn13285(m,aW,aV,b+280)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d:aZ= *(*int32)(unsafe.Add(a,_consts[3]))
if aZ==0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[4]))=c
f:m.G0=b+320
return
t:base.Wasm_trap_unreachable()
for{}
u:goto t
a:a6=int32(m.ExcTag)
bo=int64(m.ExcVals[0])
m.ExcPending=0
if a6==0{goto v
}
m.ExcPending=1
w:return
n: *(*int32)(unsafe.Add(a,_consts[4]))=c
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
a3= *(*int32)(unsafe.Add(a,_consts[3]))
if a3==0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[4]))=c
*_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
Fn13860(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto u
l: *_i32(a,uint32(l2)+8)=1
if l0==0{goto f
}
r=l1+8
ak= *_i64(a,uint32(l1)+8)
if ak==0{goto z
}
F=o
al=ak
A:bd=int64(*_u32(a,uint32(l0)+16))
be=base.I64_rem_u_s(al,bd)
K=base.I32_wrap_i64(be)
ao= *(*int32)(unsafe.Add(a,_consts[3]))
if ao==0{goto B
}
C:as=28089328
at= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=b+16
L=b+16
N=b+12
if N==0{goto D
}
*_i32(a,uint32(L)+4)=1
*_i32(a,uint32(L))=N
c=at
O=0
d=r
e=K
g=F
f=p
goto m
z: *_i32(a,uint32(b)+300)=q
*_i32(a,uint32(b)+296)=l
*_i64(a,uint32(b)+304)=o
*_i32(a,uint32(b)+312)=r
*_i32(a,uint32(b)+316)=p
an= *_i32(a,uint32(l1)+16)
E=Fn13773(m,l1+20,an)
a=m.M
*_i64(a,uint32(l1)+8)=E
F=E
al=E
goto A
B: *_i32(a,uint32(b)+296)=l
*_i32(a,uint32(b)+300)=K
*_i64(a,uint32(b)+304)=F
*_i32(a,uint32(b)+312)=r
*_i32(a,uint32(b)+316)=p
ap= *_i32(a,uint32(l0))
aq=Fn877(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto f
}
goto C
D:base.Wasm_trap_unreachable()
for{}
E:goto d
b:W= *_i32(a,uint32(h))
if W!=0{Q=W
goto o
}
goto E
q:w=1
U=R-w
if U!=0{u=u+w
v=v+w
R=U
goto p
}
x=t
goto e
r: *_i32(a,uint32(b)+296)=c
*_i32(a,uint32(b)+300)=e
*_i64(a,uint32(b)+304)=g
*_i32(a,uint32(b)+312)=d
*_i32(a,uint32(b)+316)=f
i= *_i32(a,uint32(l0))
y=0
n= *_i32(a,uint32(i))
X=n&128
Y=n&15
if Y==y{A=y
B=y
goto c
}
a0=28255056
a1= *(*int32)(unsafe.Add(a,_consts[5]))
if a1!=a0{goto F
}
G:a2= *(*int32)(unsafe.Add(a,_consts[6]))
Z= *_i32(a,uint32(i)+4)
if a2!=Z&1073741823{goto g
}
if n&3!=1{goto h
}
aa= *_i32(a,uint32(i)+20)
if aa==0{goto h
}
*_i32(a,uint32(i)+20)=aa-1
H:goto s
g:goto H
c:ae=i+4
I:k= *_i32(a,uint32(ae))
if k==k{goto J
}
af=k
K: *_i32(a,uint32(ae))=af
if k!=k{goto I
}
if Y==0{goto i
}
if X==0{goto i
}
*_i32(a,uint32(B)+80)=0
i:goto g
F:Fn37797(m)
a=m.M
goto G
h:if X!=0{goto L
}
M:ab=Z<<1&(n<<29)>>31&2147483647
ac= *_i32(a,uint32(i)+12)
z= *_i32(a,uint32(i)+16)
*_i32(a,uint32(ac))=z
ad=28255056
if z==28255128{A=ab
B=ad
goto c
}
*_i32(a,uint32(z-4))=ac
A=ab
B=ad
goto c
L: *(*int32)(unsafe.Add(a,_consts[7]))=i+16
goto M
J:af=A
goto K
x:a4= *_i32(a,uint32(l0))
Fn37808(m,a4)
a=m.M
goto y
v:ag=int32(bo)
m.G0=b
ah= *_i32(a,uint32(ag+4))
C= *_i32(a,uint32(ag))
ai=b+12
aj= *_i32(a,uint32(C)+4)
if aj==0{goto j
}
if ai==0{goto j
}
a7= *_i32(a,uint32(C))
if a7==ai{goto N
}
D=0
O:if D!=0{goto P
}
Fn14365(m,C,ah)
a=m.M
bc=m.ExcPending
if bc!=0{goto w
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
N:D=aj
goto O
P:a8= *_i32(a,uint32(b)+316)
a9= *_i32(a,uint32(b)+312)
bp= *_i64(a,uint32(b)+304)
ba= *_i32(a,uint32(b)+300)
bb= *_i32(a,uint32(b)+296)
G=D
l=bb
H=ah
I=a9
q=ba
o=bp
J=a8
goto k
}
func Fn1020(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,bl,b,Y,bm,g,Z,I,l,s,bn,aa,bo,J,K,ab int32
var ac,ad,t,ae,u,af,bp,bq,ag,ah,ai,aj,br,bs,bt,bu int32
var ak,al,bv,am,an,bw,bx,by,ao,c,bz,bA,h,i,ap,L int32
var n,v,bB,aq,bC,N,O,ar,as,at,w,au,x,av,bD,bE int32
var aw,ax,ay,az,bF,bG,bH,bI,aA,aB,bJ,aC,aD,bK,bL,bM int32
var aE,d,bN,bO,j,P,aF,aG,aH,bP,bQ,Q,R,bR,aI,bS int32
var bT,aJ,bU,bV,bW,bX,bY,aK,bZ,S,b0,aL,b1,b2,aM,b3 int32
var b4,b5,b6,b7,aN,b8,b9,ca,cb,cc,cd,aO,aP,ce,cf,cg int32
var ch,ci,cj,ck,y,T,cl,cm,aQ,cn,z,aR,co,cp,cq,cr int32
var k,cs,ct,o,cu,U,cv,aS,A,V,cw,aT,cx,cy,aU,B int32
var aV,cz,p,q,aW,cA,W,aX,aY,cB,aZ,cC,a0,a1,a2,C int32
var a3,D,a4,a5,a6,a7,a8,a9,e,f,ba,bb,bc,bd,be,bf int32
var bg,bh,cD,cE,cF,E,F,G,H,cG int32
var X,cH,cI,cJ,bi,cK,cL,bj,bk,cM,cN,cO,cP,cQ,cR,cS int64
var cT,cU,cV int64
_=cj
r=0
X=0
bl=m.G0
b=bl-128
m.G0=b
*_i32(a,uint32(b)+120)=r
*_i64(a,uint32(b)+112)=X
*_i32(a,uint32(b)+108)=r
*_i64(a,uint32(b)+96)=X
*_i64(a,uint32(b)+88)=X
Y= *_i32(a,uint32(l0)+28)
if Y&-2!=2{goto r
}
g=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==8{goto s
}
ag=Z
t:ah=ag&255
if ah!=6{goto u
}
bA= *_i32(a,uint32(g))
*_i32(a,uint32(b)+120)=bA
v:h=0
e:i=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap==8{goto w
}
aw=ap
x:ax=aw&255
if ax!=6{goto y
}
bO= *_i32(a,uint32(i))
*_i32(a,uint32(b)+108)=bO
z:j=0
f:if Y==2{goto m
}
P=l0+80
aF=int32(*_u8(a,uint32(l0)+88))
if aF!=4{goto A
}
cJ= *_i64(a,uint32(P))
bi=cJ
B: *_i64(a,uint32(b)+88)=bi
m:Q=0
*_i32(a,uint32(b)+84)=Q
*_i32(a,uint32(b)+80)=Q
R= *_i32(a,uint32(b)+120)
cK= *_i64(a,uint32(b)+112)
*_i32(a,uint32(b)+124)=Q
if h!=0{goto C
}
if R==0{goto D
}
aJ=R+20
bU= *_i32(a,uint32(R)+16)
bV=Fn1060(m,b+84,aJ,aJ+bU,0,b+124,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{goto E
}
bY= *_i32(a,uint32(b)+124)
aK=bY
F:if 0<=aK{goto n
}
*_i32(a,uint32(b)+32)=2147483647
Fn11511(m,1,9102204,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
d:if h==0{goto G
}
o:if j!=0{goto h
}
Fn1045(m,b+80)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
h:m.G0=b+128
return
g:Fn11503(m,H,F,0,G,E)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto h
r:Fn11502(m,2,3)
a=m.M
bm=m.ExcPending
if bm==0{E=r
F=r
G=0
H=1
goto g
}
a:return
s:I= *_i32(a,uint32(g))
l= *(*int32)(unsafe.Add(a,_consts[14]))
if l==0{h=I
goto e
}
s= *_i32(a,uint32(I)+16)
if s==l{h=I
goto e
}
bn=int32(*_u8(a,uint32(l)+16))
if bn&1!=0{goto H
}
ad=s
I:t= *_i32(a,uint32(ad)+8)
ae=base.B2i32(t==l)
if t==l{u=ae
goto i
}
if t!=0{ad=t
goto I
}
u=ae
i:af=u
J:if af!=0{goto K
}
bq=int32(*_u8(a,uint32(l0)+56))
ag=bq
goto t
H:aa= *_i32(a,uint32(s)+312)
if aa==0{goto L
}
bo= *_i32(a,uint32(s)+328)
J=bo
K=aa-1
M:ab= *_i32(a,uint32(J))
ac=base.B2i32(ab==l)
if ab==l{u=ac
goto i
}
if K!=0{J=J+4
K=K-1
goto M
}
u=ac
goto i
L:af=0
goto J
K:bp= *_i32(a,uint32(g))
h=bp
goto e
u:if ah==4{goto N
}
aj=1
br=Fn11533(m,g,b+120,b+112,aj)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto v
}
bt= *(*int32)(unsafe.Add(a,_consts[14]))
bu= *_i32(a,uint32(bt)+4)
ak=int32(*_u8(a,uint32(g)+8))
if ak==10{goto O
}
am=g
an=ak
P:switch an&255-2{case 0:goto Q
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
default:ao=8793884
}
af:c=ao
b: *_i32(a,uint32(b)+68)=c
*_i32(a,uint32(b)+64)=bu
Fn11510(m,1,8757232,b- -64)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
E=g
F=aj
G=0
H=1
goto g
N:ai=0
*_i32(a,uint32(b)+120)=ai
cH= *_i64(a,uint32(g))
*_i64(a,uint32(b)+112)=cH
h=ai
goto e
ad:ao=8787396
goto af
R:c=8879606
goto b
Q:c=8905609
goto b
Y:base.Wasm_trap_unreachable()
for{}
ae:c=8524527
goto b
ac:c=9023364
goto b
ab:c=9017202
goto b
V:c=8423666
goto b
aa:c=8952703
goto b
Z:c=8952984
goto b
X:c=8987399
goto b
U:c=8850815
goto b
T:c=8524692
goto b
S:c=8482294
goto b
W:bw= *_i32(a,uint32(am))
bx= *_i32(a,uint32(bw)+16)
by= *_i32(a,uint32(bx)+4)
c=by+20
goto b
O:al= *_i32(a,uint32(g))
bv=int32(*_u8(a,uint32(al)+16))
am=al+8
an=bv
goto P
w:L= *_i32(a,uint32(i))
n= *(*int32)(unsafe.Add(a,_consts[14]))
if n==0{j=L
goto f
}
v= *_i32(a,uint32(L)+16)
if v==n{j=L
goto f
}
bB=int32(*_u8(a,uint32(n)+16))
if bB&1!=0{goto ag
}
at=v
ah:w= *_i32(a,uint32(at)+8)
au=base.B2i32(w==n)
if w==n{x=au
goto j
}
if w!=0{at=w
goto ah
}
x=au
j:av=x
ai:if av!=0{goto aj
}
bE=int32(*_u8(a,uint32(l0)+72))
aw=bE
goto x
ag:aq= *_i32(a,uint32(v)+312)
if aq==0{goto ak
}
bC= *_i32(a,uint32(v)+328)
N=bC
O=aq-1
al:ar= *_i32(a,uint32(N))
as=base.B2i32(ar==n)
if ar==n{x=as
goto j
}
if O!=0{N=N+4
O=O-1
goto al
}
x=as
goto j
ak:av=0
goto ai
aj:bD= *_i32(a,uint32(i))
j=bD
goto f
y:if ax==4{goto am
}
az=2
bF=Fn11533(m,i,b+108,b+96,az)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto z
}
bH= *(*int32)(unsafe.Add(a,_consts[14]))
bI= *_i32(a,uint32(bH)+4)
aA=int32(*_u8(a,uint32(i)+8))
if aA==10{goto an
}
aC=i
aD=aA
ao:switch aD&255-2{case 0:goto ap
case 1:goto aq
case 2:goto ar
case 3:goto as
case 4:goto at
case 5:goto au
case 6:goto av
case 7:goto aw
case 8,9,13,15:goto ax
case 10:goto ay
case 11:goto az
case 12:goto aA
case 14:goto aB
case 16:goto aC
case 17:goto aD
default:aE=8793884
}
aE:d=aE
c: *_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=bI
Fn11510(m,2,8757232,b+48)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
E=i
F=az
G=0
H=1
goto g
am:ay=0
*_i32(a,uint32(b)+108)=ay
cI= *_i64(a,uint32(i))
*_i64(a,uint32(b)+96)=cI
j=ay
goto f
aC:aE=8787396
goto aE
aq:d=8879606
goto c
ap:d=8905609
goto c
ax:base.Wasm_trap_unreachable()
for{}
aD:d=8524527
goto c
aB:d=9023364
goto c
aA:d=9017202
goto c
au:d=8423666
goto c
az:d=8952703
goto c
ay:d=8952984
goto c
aw:d=8987399
goto c
at:d=8850815
goto c
as:d=8524692
goto c
ar:d=8482294
goto c
av:bK= *_i32(a,uint32(aC))
bL= *_i32(a,uint32(bK)+16)
bM= *_i32(a,uint32(bL)+4)
d=bM+20
goto c
an:aB= *_i32(a,uint32(i))
bJ=int32(*_u8(a,uint32(aB)+16))
aC=aB+8
aD=bJ
goto ao
A:aG=1
if aF==aG{bi=0
goto B
}
aH=3
bP=Fn11526(m,P,b+88,aH)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{E=P
F=aH
G=aG
H=9
goto g
}
goto m
n:S= *_i32(a,uint32(b)+108)
cL= *_i64(a,uint32(b)+96)
*_i32(a,uint32(b)+124)=0
if j!=0{goto aF
}
if S==0{goto aG
}
aM=S+20
b3= *_i32(a,uint32(S)+16)
b4=Fn1060(m,b+80,aM,aM+b3,0,b+124,1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{goto aH
}
b7= *_i32(a,uint32(b)+124)
aN=b7
aI:if 0<=aN{goto p
}
*_i32(a,uint32(b)+16)=2147483647
Fn11511(m,2,9102204,b+16)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto d
C:bR= *_i32(a,uint32(h-8))
*_i32(a,uint32(b)+84)=bR
aI= *_i32(a,uint32(h-12))
*_i32(a,uint32(b)+124)=aI
aK=aI
goto F
D:bS=Fn1042(m,cK)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+84)=bS
goto n
E:Fn11511(m,1,9057686,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto d
p:bj= *_i64(a,uint32(b)+88)
if 2147483648<=uint64(bj){goto aJ
}
*_i32(a,uint32(b)+76)=0
ca= *_i32(a,uint32(l0)+16)
cb= *_i32(a,uint32(ca-8))
cc= *_i32(a,uint32(b)+84)
cd= *_i32(a,uint32(b)+80)
aO=base.I32_wrap_i64(bj)
aP=Fn1053(m,cb,cc,cd,b+76,aO)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aP!=0{goto aK
}
y= *_i32(a,uint32(b)+76)
T= *_i32(a,uint32(y)+4)
if T==0{goto k
}
cl= *_i32(a,uint32(y)+8)
cm= *_i32(a,uint32(y))
aQ=cl+cm
cn=int32(*_u8(a,uint32(aQ+T-1)))
if cn!=0{goto k
}
z=T-1
aL: *_i32(a,uint32(y)+4)=z
aR=z-1
co=int32(*_u8(a,uint32(aR+aQ)))
if co!=0{goto k
}
if z!=0{z=aR
goto aL
}
k:if h==0{goto aM
}
aN:if j==0{goto aO
}
aP:cr= *_i32(a,uint32(b)+76)
k= *(*int32)(unsafe.Add(a,_consts[14]))
cs= *_i32(a,uint32(k)+24)
ct= *_i32(a,uint32(k)+16)
o=Fn11462(m,(cs-int32(uint32(ct^-1)>>30)&1)<<4- -64)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
bk=0
*_i64(a,uint32(o)+8)=bk
*_i64(a,uint32(o))=bk
U=o+16
Fn13598(m,U,k)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aS=0
*_i32(a,uint32(U)+24)=aS
A= *_i32(a,uint32(k)+24)
if A==aS{goto l
}
V=o+48
cw=int32(*_u8(a,uint32(k)+19))
if cw&2==0{goto q
}
aT= *_i32(a,uint32(k)+216)
if aT==0{goto q
}
cx= *(*int32)(unsafe.Add(a,_consts[15]))
cy= *_i32(a,uint32(cx+aT))
aU=cy
aQ:B= *_i32(a,uint32(aU))
aV=B+A<<4
cz=int32(*_u8(a,uint32(k)))
if cz!=1{goto aR
}
a2=A&3
if a2!=0{goto aS
}
a8=V
a9=B
aT:if uint32((A-1)&268435455)<3{goto l
}
e=a8
f=a9
aU:cO= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=cO
cP= *_i64(a,uint32(f))
*_i64(a,uint32(e))=cP
ba=24
cQ= *_i64(a,uint32(f+ba))
*_i64(a,uint32(e+ba))=cQ
bb=16
cR= *_i64(a,uint32(f+bb))
*_i64(a,uint32(e+bb))=cR
bc=40
cS= *_i64(a,uint32(f+bc))
*_i64(a,uint32(e+bc))=cS
bd=32
cT= *_i64(a,uint32(f+bd))
*_i64(a,uint32(e+bd))=cT
be=48
cU= *_i64(a,uint32(f+be))
*_i64(a,uint32(e+be))=cU
bf=56
cV= *_i64(a,uint32(f+bf))
*_i64(a,uint32(e+bf))=cV
bg= -64
bh=f-bg
if bh!=aV{e=e-bg
f=bh
goto aU
}
l: *_i32(a,uint32(o)+4)=aO
*_i32(a,uint32(o)+8)=cr
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=U
goto h
aF:b0= *_i32(a,uint32(j-8))
*_i32(a,uint32(b)+80)=b0
aL= *_i32(a,uint32(j-12))
*_i32(a,uint32(b)+124)=aL
aN=aL
goto aI
aG:b1=Fn1042(m,cL)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(b)+80)=b1
goto p
aH:Fn11511(m,2,9057686,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto d
aJ: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto d
aV:Fn13880(m,8471984,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto d
aK:switch aP-2{case 0:goto aW
case 1:goto aX
case 2:goto aY
case 3:default:goto aV
}
ci= *(*int32)(unsafe.Add(a,_consts[16]))
cj=Fn11991(m,ci,0,8698476,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto d
aY:Fn11511(m,2,8471996,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto d
aX:Fn11511(m,1,9434711,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto d
aW:Fn11511(m,1,8471996,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto d
aM:Fn1045(m,b+84)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto aN
aO:Fn1045(m,b+80)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto aP
q:aU=k+32
goto aQ
aR:p=V
q=B
aZ:aW=4
cA= *_i32(a,uint32(q+aW))
W= *_i32(a,uint32(q))
aX=8
aY= *_i32(a,uint32(q+aX))
*_i32(a,uint32(p+aX))=aY
*_i32(a,uint32(p+aW))=cA
*_i32(a,uint32(p))=W
if aY&65280!=0{goto a0
}
a1:aZ=12
cC= *_i32(a,uint32(q+aZ))
*_i32(a,uint32(p+aZ))=cC
a0=16
a1=q+a0
if a1!=aV{p=p+a0
q=a1
goto aZ
}
goto l
a0:cB= *_i32(a,uint32(W))
*_i32(a,uint32(W))=cB+1
goto a1
aS:C=V
a3=a2
D=B
a2:cM= *_i64(a,uint32(D)+8)
*_i64(a,uint32(C)+8)=cM
cN= *_i64(a,uint32(D))
*_i64(a,uint32(C))=cN
a4=16
a5=C+a4
a6=D+a4
a7=a3-1
if a7!=0{C=a5
a3=a7
D=a6
goto a2
}
a8=a5
a9=a6
goto aT
G:Fn1045(m,b+84)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto o
goto o
}
func Fn2164(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,at,b,N,au,av,aw,w,ax,ay,az,c,x,O,l,y int32
var aA,s,aB,k,p,d,aC,P,aD,z,A,aE,Q,R,e,n int32
var t,S,aF,aG,aH,aI,aJ,aK,aL,aM,g,T,U,aN,aO,B int32
var V,aP,C,aQ,W,aR,X,Y,Z,aa,ab,aS,ac,ad,ae,u int32
var af,aT,D,aU,aV,aW,aX,E,q,h,aY,ag,aZ,F,G,a0 int32
var ah,ai,f,o,v,aj,a1,ak,a2,a3,i,al,am,a4,a5,H int32
var an,a6,I,a7,ao,a8,ap,aq,ar,J,K,as,L,a9,ba,bb int32
var j,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int64
var br int64
r=0
at=m.G0
b=at-160
m.G0=b
N= *_i32(a,uint32(l0)+28)
if N!=0{goto e
}
aW= *_i32(a,uint32(l0)+16)
aX= *_i32(a,uint32(aW-8))
E= *_i32(a,uint32(aX))
q= *_i32(a,uint32(E)+16)
h=Fn11470(m,1,28)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ag=Fn11470(m,q,32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(h))=ag
F=q<<2
G=Fn11462(m,F)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(h)+20)=q
*_i32(a,uint32(h)+16)=q
*_i32(a,uint32(h)+4)=G
*_i64(a,uint32(h)+8)=0
if F!=0{goto f
}
g:ah= *_i32(a,uint32(E)+8)
if ah!=0{goto h
}
i:L=Fn11470(m,1,4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(L))=h
if L!=0{goto j
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+160
return
e:j=0
*_i64(a,uint32(b)+152)=j
*_i64(a,uint32(b)+144)=j
*_i64(a,uint32(b)+136)=j
*_i64(a,uint32(b)+128)=j
*_i64(a,uint32(b)+120)=j
*_i64(a,uint32(b)+112)=j
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=j
*_i64(a,uint32(b)+88)=j
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
au=Fn11538(m,N,8869253,b+80)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{goto b
}
aw= *_i32(a,uint32(l0)+16)
w=8
ax= *_i32(a,uint32(aw-w))
bc= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=bc
bd= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=bd
be= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=be
bf= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=bf
bg= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=bg
bh= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=bh
bi= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=bi
bj= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=bj
ay= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=ay
az=m.G0
c=az-80
m.G0=c
x= *_i32(a,uint32(ax))
O=32
l=b+O
bk= *_i64(a,uint32(l)+40)
*_i64(a,uint32(c)+72)=bk
bl= *_i64(a,uint32(l)+32)
*_i64(a,uint32(c)+64)=bl
bm= *_i64(a,uint32(l)+24)
*_i64(a,uint32(c)+56)=bm
bn= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+48)=bn
bo= *_i64(a,uint32(l)+8)
*_i64(a,uint32(c)+40)=bo
bp= *_i64(a,uint32(l))
*_i64(a,uint32(c)+32)=bp
y=b+w
bq= *_i64(a,uint32(y))
*_i64(a,uint32(c)+8)=bq
br= *_i64(a,uint32(y)+8)
*_i64(a,uint32(c)+16)=br
aA= *_i32(a,uint32(y)+16)
*_i32(a,uint32(c)+24)=aA
s=c+O
aB=m.G0
k=aB-16
m.G0=k
p= *_i32(a,uint32(x)+16)
d=Fn11470(m,1,28)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
P=Fn11470(m,p,32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(d))=P
z=p<<2
A=Fn11462(m,z)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(d)+20)=p
*_i32(a,uint32(d)+16)=p
*_i32(a,uint32(d)+4)=A
*_i64(a,uint32(d)+8)=0
if z!=0{goto k
}
l:Q= *_i32(a,uint32(x)+8)
if Q==0{u=d
goto c
}
R= *_i32(a,uint32(x))
e=R
n=r
t=r
m:S=e+8
aF=int32(*_u8(a,uint32(S)))
if aF!=0{goto n
}
ac=n
ad=t
o:ae=e+32
if uint32(ae)<uint32(R+Q<<5){e=ae
n=ac
t=ad
goto m
}
u=d
c:m.G0=k+16
if u==0{goto p
}
af=Fn11470(m,1,4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(af))=u
D=af
q:m.G0=c+80
if D==0{goto r
}
aU=Fn1997(m,D)
a=m.M
aV=m.ExcPending
if aV==0{*_i32(a,uint32(l1))=aU
*_i32(a,uint32(l1)+8)=776
goto b
}
a:return
k:base.MemoryFill(m,A,int32(255),z)
goto l
n: *_i32(a,uint32(s)+28)=e
*_i32(a,uint32(s)+36)=2
*_i32(a,uint32(s)+24)=k
aG=Fn12021(m,s,c+w)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!= -1{goto s
}
t:Fn1941(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn13803(m,k)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
u=0
goto c
u:aL=Fn13668(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto v
}
aa=n
ab=t
w:Fn13803(m,k)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ac=aa
ad=ab
goto o
s:aI=int32(*_u8(a,uint32(k)+8))
if aI!=0{goto u
}
goto t
v:g=P+n<<5
T= *_i32(a,uint32(e+12))
*_i32(a,uint32(g)+12)=T
U=A+T&(p-1)<<2
aN= *_i32(a,uint32(U))
*_i32(a,uint32(U))=n
*_i32(a,uint32(g)+28)=aN
aO= *_i32(a,uint32(e+4))
B= *_i32(a,uint32(e))
V= *_i32(a,uint32(S))
*_i32(a,uint32(g)+8)=V
*_i32(a,uint32(g)+4)=aO
*_i32(a,uint32(g))=B
if V&65280!=0{goto x
}
y:C= *_i32(a,uint32(e+16))
aQ= *_i32(a,uint32(e+20))
W= *_i32(a,uint32(e+24))
*_i32(a,uint32(g)+24)=W
*_i32(a,uint32(g)+20)=aQ
*_i32(a,uint32(g)+16)=C
if W&65280!=0{goto z
}
A:X=1
Y=t+X
*_i32(a,uint32(d)+12)=Y
Z=n+X
*_i32(a,uint32(d)+8)=Z
aa=Z
ab=Y
goto w
x:aP= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aP+1
goto y
z:aR= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aR+1
goto A
p:D=0
goto q
r: *_i32(a,uint32(l1)+8)=1
goto b
f:base.MemoryFill(m,G,int32(255),F)
goto g
h:ai= *_i32(a,uint32(E))
f=ai
o=r
v=r
B:aj=f+8
a1=int32(*_u8(a,uint32(aj)))
if a1==0{J=o
K=v
goto d
}
ak=f+16
a2=Fn13668(m,ak)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{J=o
K=v
goto d
}
i=ag+o<<5
al= *_i32(a,uint32(f+12))
*_i32(a,uint32(i)+12)=al
am=G+al&(q-1)<<2
a4= *_i32(a,uint32(am))
*_i32(a,uint32(am))=o
*_i32(a,uint32(i)+28)=a4
a5= *_i32(a,uint32(f+4))
H= *_i32(a,uint32(f))
an= *_i32(a,uint32(aj))
*_i32(a,uint32(i)+8)=an
*_i32(a,uint32(i)+4)=a5
*_i32(a,uint32(i))=H
if an&65280!=0{goto C
}
D:I= *_i32(a,uint32(ak))
a7= *_i32(a,uint32(f+20))
ao= *_i32(a,uint32(f+24))
*_i32(a,uint32(i)+24)=ao
*_i32(a,uint32(i)+20)=a7
*_i32(a,uint32(i)+16)=I
if ao&65280!=0{goto E
}
F:ap=1
aq=v+ap
*_i32(a,uint32(h)+12)=aq
ar=o+ap
*_i32(a,uint32(h)+8)=ar
J=ar
K=aq
d:as=f+32
if uint32(as)<uint32(ai+ah<<5){f=as
o=J
v=K
goto B
}
goto i
C:a6= *_i32(a,uint32(H))
*_i32(a,uint32(H))=a6+1
goto D
E:a8= *_i32(a,uint32(I))
*_i32(a,uint32(I))=a8+1
goto F
j:ba=Fn1997(m,L)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ba
goto b
}
func Fn2529(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,bs,c,bt,aC,bu,o,bv,p,f,bw,bx,q,by,aD,bz int32
var D,E,aE,aF,aG,r,aH,s,aI,bA,F,bB,k,aJ,aK,t int32
var h,bC,aL,bD,G,H,aM,aN,aO,u,aP,v,aQ,bE,bF,aR int32
var bG,bH,w,I,bI,bJ,bK,aS,bL,bM,bN,bO,bP,bQ,J,bR int32
var bS,bT,aT,bU,K,bV,bW,aU,bX,bY,L,N,bZ,b0,b1,aV int32
var b2,aW,b3,x,b4,b5,aX,b6,b7,g,l,n,b8,b9,ca,cb int32
var cc,cd,aY,ce,b,y,d,e,aZ,O,i,P,Q,cf,a0,R int32
var S,T,U,V,W,X,z,cg,ch,ci,a1,a2,a3,a4,cj,a5 int32
var a6,Y,j,Z,aa,ck,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var cl,cm,cn,a7,a8,a9,ba,bb,co,bc,al,cp,am,bd,be,A int32
var an,ao,B,bf,cq,cr,cs,ct,C,bg,cu,ap,bh,bi,bj,aq int32
var cv,ar,as,at,au,av,aw,ax,ay,az,aA,cw,cx,cy,bk,bl int32
var bm,bn,cz int32
var cA,cB,cC,bo,cD,bp,bq,br int64
aB=0
bs=m.G0
c=bs-32
m.G0=c
*_i64(a,uint32(c))=0
bt= *_i32(a,uint32(l0)+28)
if bt!=6{goto o
}
p=l0+48
f= *(*int32)(unsafe.Add(a,_consts[17]))
bw=int32(*_u8(a,uint32(l0)+56))
if bw==8{goto p
}
F=f
q:if F!=0{goto r
}
Fn11503(m,9,1,0,18,p)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c:m.G0=c+32
return
o:aC=6
Fn11502(m,aC,aC)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
bv=m.ExcPending
if bv==0{goto c
}
a:return
j:J=l0+96
bR=int32(*_u8(a,uint32(l0)+104))
if bR==4{goto s
}
bS=Fn11526(m,J,c+16,4)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto k
}
aT=0
Fn11503(m,9,4,aT,aT,J)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto c
t:bO= *(*int32)(unsafe.Add(a,_consts[18]))
bP= *_i32(a,uint32(bO)+4)
Fn11503(m,7,2,bP+20,0,k)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto c
r:bM= *_i32(a,uint32(F)+4)
Fn11503(m,3,1,bM+20,0,p)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto c
g:k=l0- -64
aJ=int32(*_u8(a,uint32(l0)+72))
if aJ==8{goto u
}
aR=aJ
v:if aR&255==4{goto w
}
bG=Fn11526(m,k,c,2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto t
}
x:w=0
l:I=l0+80
bI=int32(*_u8(a,uint32(l0)+88))
if bI==4{goto y
}
bJ=Fn11526(m,I,c+24,3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto j
}
aS=0
Fn11503(m,9,3,aS,aS,I)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto c
p:if f==0{goto g
}
bx= *_i32(a,uint32(p))
q= *_i32(a,uint32(bx)+16)
if q==f{goto g
}
by=int32(*_u8(a,uint32(f)+16))
if by&1!=0{goto z
}
aG=q
A:r= *_i32(a,uint32(aG)+8)
aH=base.B2i32(r==f)
if r==f{s=aH
goto h
}
if r!=0{aG=r
goto A
}
s=aH
h:aI=s
B:if aI!=0{goto g
}
bA= *(*int32)(unsafe.Add(a,_consts[17]))
F=bA
goto q
z:aD= *_i32(a,uint32(q)+312)
if aD==0{goto C
}
bz= *_i32(a,uint32(q)+328)
D=bz
E=aD-1
D:aE= *_i32(a,uint32(D))
aF=base.B2i32(aE==f)
if aE==f{s=aF
goto h
}
if E!=0{D=D+4
E=E-1
goto D
}
s=aF
goto h
C:aI=0
goto B
u:aK= *_i32(a,uint32(k))
t= *_i32(a,uint32(aK)+16)
h= *(*int32)(unsafe.Add(a,_consts[18]))
if t==h{w=aK
goto l
}
bC=int32(*_u8(a,uint32(h)+16))
if bC&1!=0{goto E
}
aO=t
F:u= *_i32(a,uint32(aO)+8)
aP=base.B2i32(u==h)
if u==h{v=aP
goto i
}
if u!=0{aO=u
goto F
}
v=aP
i:aQ=v
G:if aQ!=0{goto H
}
bF=int32(*_u8(a,uint32(l0)+72))
aR=bF
goto v
E:aL= *_i32(a,uint32(t)+312)
if aL==0{goto I
}
bD= *_i32(a,uint32(t)+328)
G=bD
H=aL-1
J:aM= *_i32(a,uint32(G))
aN=base.B2i32(aM==h)
if aM==h{v=aN
goto i
}
if H!=0{G=G+4
H=H-1
goto J
}
v=aN
goto i
I:aQ=0
goto G
H:bE= *_i32(a,uint32(k))
w=bE
goto l
w:cA= *_i64(a,uint32(k))
*_i64(a,uint32(c))=cA
goto x
y:cB= *_i64(a,uint32(I))
*_i64(a,uint32(c)+24)=cB
goto j
k:K=l0+112
bV=int32(*_u8(a,uint32(l0)+120))
if bV==6{goto K
}
aU=Fn11520(m,K,5)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if aU!=0{L=aU
goto m
}
Fn11503(m,9,5,0,4,K)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto c
s:cC= *_i64(a,uint32(J))
*_i64(a,uint32(c)+16)=cC
goto k
m:N=l0+128
bZ=int32(*_u8(a,uint32(l0)+136))
if bZ==4{goto L
}
b0=Fn11526(m,N,c+8,6)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{goto M
}
cD= *_i64(a,uint32(c)+8)
bp=cD
N:aW=L+20
b3= *_i32(a,uint32(p))
x= *_i32(a,uint32(b3-8))
if uint32(l2)<=1{goto O
}
b5= *_i32(a,uint32(L)+16)
aX=Fn11472(m,aW,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn37997(m,aX)
a=m.M
g=aB
l=aX
n=b7
P:if w!=0{goto Q
}
bq= *_i64(a,uint32(c))
br=bq-1
if uint64(br)<=4{goto R
}
if bq<=0{goto S
}
aY=26996420
T:ce= *_i32(a,uint32(aY))
b=ce
d:y=base.I32_wrap_i64(bp)
d= *_i32(a,uint32(c)+24)
e= *_i32(a,uint32(c)+16)
switch l2-1{case 0:goto U
case 1:goto V
case 2:goto W
default:}
aq= *_i32(a,uint32(b)+4)
if g<aq{goto b
}
cv= *_i32(a,uint32(b))
if cv+aq<=g{goto b
}
ar= *_i32(a,uint32(b)+12)
as=ar+e
if base.B2i32(e<0)^base.B2i32(as<ar)!=0{goto X
}
at=as
Y:if at<=e{goto b
}
au= *_i32(a,uint32(b)+8)
av=au+d
if base.B2i32(d<0)^base.B2i32(av<au)!=0{goto Z
}
aw=av
aa:if aw<=d{goto b
}
ax=e
ay=0
ab:az=(g-aq)*(ar*au)
aA=d
ac:cw= *_i32(a,uint32(b)+16)
cx= *_i32(a,uint32(b)+8)
cy=int32(*_u8(a,uint32(cw+ay*cx+az)))
if cy!=0{goto ad
}
ae:bk=1
bl=aA+bk
if aw!=bl{az=az+bk
aA=bl
goto ac
}
bm=1
bn=ay+bm
if bn!=at-e{ax=ax+bm
ay=bn
goto ab
}
b:if l==0{goto af
}
n:Fn11415(m,l)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
af: *_i32(a,uint32(l1)+8)=3
goto c
K:bW= *_i32(a,uint32(K))
L=bW
goto m
L:bo= *_i64(a,uint32(N))
*_i64(a,uint32(c)+8)=bo
bp=bo
goto N
M:aV=0
Fn11503(m,9,6,aV,aV,N)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto c
O:b4=int32(*_u8(a,uint32(aW)))
g=b4
l=aB
n=0
goto P
Q:b8= *_i32(a,uint32(w-8))
b=b8
goto d
R:switch base.I32_wrap_i64(br)-1{case 0:goto ag
case 1:goto ah
case 2:goto ai
case 3:goto aj
default:}
b9= *(*int32)(unsafe.Add(a,_consts[19]))
b=b9
goto d
aj:cd= *(*int32)(unsafe.Add(a,_consts[20]))
b=cd
goto d
ai:cc= *(*int32)(unsafe.Add(a,_consts[21]))
b=cc
goto d
ah:cb= *(*int32)(unsafe.Add(a,_consts[22]))
b=cb
goto d
ag:ca= *(*int32)(unsafe.Add(a,_consts[23]))
b=ca
goto d
S:aY=27082820
goto T
U:al= *_i32(a,uint32(b)+4)
if g<al{goto b
}
cp= *_i32(a,uint32(b))
if cp+al<=g{goto b
}
am= *_i32(a,uint32(b)+8)
if am<=0{goto b
}
bd= *_i32(a,uint32(b)+12)
be=am
A=bd
an=0
ao=e
ak:if 0<A{goto al
}
ap=be
bh=A
am:bi=1
bj=ao-bi
if e-ap<bj{be=ap
A=bh
an=an+bi
ao=bj
goto ak
}
goto b
V:if n==0{goto b
}
a6=n
Y=l
j=d
an:Z=int32(*_u8(a,uint32(Y)))
aa= *_i32(a,uint32(b)+4)
if Z<aa{goto e
}
ck= *_i32(a,uint32(b))
if ck+aa<=Z{goto e
}
ab= *_i32(a,uint32(b)+12)
ac=ab+e
if base.B2i32(e<0)^base.B2i32(ac<ab)!=0{goto ao
}
ad=ac
ap:if ad<=e{goto e
}
ae= *_i32(a,uint32(b)+8)
af=ae+j
if base.B2i32(j<0)^base.B2i32(af<ae)!=0{goto aq
}
ag=af
ar:if ag<=j{goto e
}
ah=e
ai=0
as:aj=(Z-aa)*(ab*ae)
ak=j
at:cl= *_i32(a,uint32(b)+16)
cm= *_i32(a,uint32(b)+8)
cn=int32(*_u8(a,uint32(cl+ai*cm+aj)))
if cn!=0{goto au
}
av:a7=1
a8=ak+a7
if ag!=a8{aj=aj+a7
ak=a8
goto at
}
a9=1
ba=ai+a9
if ba!=ad-e{ah=ah+a9
ai=ba
goto as
}
e:bb=1
co= *_i32(a,uint32(b)+8)
bc=a6-bb
if bc!=0{a6=bc
Y=Y+bb
j=co+j
goto an
}
goto n
W:if n==0{goto b
}
aZ=n
O=l
i=e
aw:P= *_i32(a,uint32(b)+4)
Q=int32(*_u8(a,uint32(O)))
if Q<P{goto f
}
cf= *_i32(a,uint32(b))
if cf+P<=Q{goto f
}
a0= -2147483648
R= *_i32(a,uint32(b)+8)
if i<R|a0{goto ax
}
S=i-R
ay:if i<=S{goto f
}
T= *_i32(a,uint32(b)+12)
U=T+d
if base.B2i32(d<0)^base.B2i32(U<T)!=0{goto az
}
V=U
aA:if V<=d{goto f
}
W=i
X=0
aB:z=0
aC:cg= *_i32(a,uint32(b)+16)
ch= *_i32(a,uint32(b)+8)
ci=int32(*_u8(a,uint32(cg+(Q-P)*(R*T)+ch*z+X)))
if ci!=0{goto aD
}
aE:a1=z+1
if V-d!=a1{z=a1
goto aC
}
a2=1
a3=W-a2
if S<a3{W=a3
X=X+a2
goto aB
}
f:a4=1
cj= *_i32(a,uint32(b)+8)
a5=aZ-a4
if a5!=0{aZ=a5
O=O+a4
i=i-cj
goto aw
}
goto n
ax:S=a0
goto ay
az:V=U>>31^ -2147483648
goto aA
aD:Fn2721(m,x,d+z,W,y)
a=m.M
goto aE
ao:ad=ac>>31^ -2147483648
goto ap
aq:ag=af>>31^ -2147483648
goto ar
au:Fn2721(m,x,ak,ah,y)
a=m.M
goto av
al:B=0
bf=A
aF:cq= *_i32(a,uint32(b)+16)
cr= *_i32(a,uint32(b)+8)
cs=int32(*_u8(a,uint32(cq+bd*(g-al)*am+cr*B+an)))
if cs!=0{goto aG
}
C=bf
aH:bg=B+1
if d+bg<C+d{B=bg
bf=C
goto aF
}
cu= *_i32(a,uint32(b)+8)
ap=cu
bh=C
goto am
aG:Fn2721(m,x,B+d,ao,y)
a=m.M
ct= *_i32(a,uint32(b)+12)
C=ct
goto aH
X:at=as>>31^ -2147483648
goto Y
Z:aw=av>>31^ -2147483648
goto aa
ad:Fn2721(m,x,aA,ax,y)
a=m.M
goto ae
}
func Fn3254(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,br,D,P,bs,Q,bt,bu,au,av,bv,R,S,c,bw,bx int32
var aw,ax,by,s,b,ay,az,aA,aB,aC,aD,bz,E,T,bA,aE int32
var aF,bB,aG,F,bC,bD,aH,G,U,aI,d,k,V,aJ,aK,aL int32
var bE,aM,W,aN,aO,aP,bF,aQ,bG,bH,X,aR,aS,aT,bI,aU int32
var bJ,Y,t,bK,Z,aa,ab,aV,aW,aX,ac,aY,ad,aZ,ae,bL int32
var g,a0,i,af,j,a1,a2,a3,o,ag,H,bM,p,a4,bN,bO int32
var a5,bP,a6,ah,ai,aj,ak,a7,bQ,al,a8,am,l,u,bR,bS int32
var a9,ba,bT,bU,bb,q,an,I,r,v,bV,bc,bW,w,x,bX int32
var bd,bY,J,bZ,b0,be,h,ao,n,y,bf,bg,b1,ap,b2,bh int32
var bi,b3,aq,b4,ar,b5,bj,f,e,z,b6,bk,b7,A,B,b8 int32
var bl,b9,bm,bn,bo,K,L,N,O,ca int32
var bp,as,bq,at int64
C=0
br=m.G0
D=br-16
m.G0=D
P= *_i32(a,uint32(l0)+28)
if uint32(P-5)<=4294967292{goto r
}
Q=l0+48
bt=int32(*_u8(a,uint32(l0)+56))
if bt==6{goto s
}
au=1
av=Fn11520(m,Q,au)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if av==0{bn=Q
bo=au
goto j
}
R=av
t:S=l0- -64
c= *_i32(a,uint32(R)+16)
bw=int32(*_u8(a,uint32(l0)+72))
if bw==6{goto u
}
aw=2
ax=Fn11520(m,S,aw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if ax==0{bn=S
bo=aw
goto j
}
s=ax
v:b= *_i32(a,uint32(s)+16)
ay=9844351
if P==2{goto w
}
az=int32(*_u8(a,uint32(l0)+88))
if az==3{E=1
goto k
}
aA=2
if az!=aA{goto x
}
E=0
k:if P!=4{G=E
U=ay
goto l
}
T=l0+96
bA=int32(*_u8(a,uint32(l0)+104))
if bA!=6{goto y
}
aG= *_i32(a,uint32(T))
if aG!=0{F=aG
goto m
}
aH=0
z:G=E
U=aH+20
l:aI=20
d=R+aI
k=s+aI
if l2!=0{goto h
}
if c!=0{goto A
}
B:as=base.I64_extend_i32_s(c)
n:if as<0{goto h
}
if b!=0{goto C
}
D:at=base.I64_extend_i32_s(b)
o:if at<0{goto h
}
switch b{case 0:I=d
goto i
case 1:goto E
default:}
if uint32(c)<uint32(b){goto f
}
X=c+d
if base.B2i32(8<uint32(b))&base.B2i32(1024<=uint32(c))==0{goto F
}
ae=0
bL=m.G0
g=bL-1024
m.G0=g
a0=b-1
if uint32(X-d)<=uint32(a0){goto G
}
i=b+1
af= -1024
H:j=g+af
*_i32(a,uint32(j+1052))=i
*_i32(a,uint32(j+1048))=i
*_i32(a,uint32(j+1044))=i
*_i32(a,uint32(j+1040))=i
*_i32(a,uint32(j+1036))=i
*_i32(a,uint32(j+1032))=i
*_i32(a,uint32(j+1028))=i
*_i32(a,uint32(j+1024))=i
a1=af+32
if a1!=0{af=a1
goto H
}
a2=3
a3=b&a2
if uint32(a2)<=uint32(a0){goto I
}
ai=ae
J:aj=b-ai
ak=k+ai
a7=a3
K:bQ=int32(*_u8(a,uint32(ak)))
*_i32(a,uint32(g+bQ<<2))=aj
al=1
a8=a7-al
if a8!=0{aj=aj-al
ak=ak+al
a7=a8
goto K
}
L:am=X-b
if uint32(am)<uint32(d){goto M
}
l=d
N:u=0
O:bR=int32(*_u8(a,uint32(k+u)))
bS=int32(*_u8(a,uint32(l+u)))
if bR!=bS{goto P
}
a9=u+1
if b!=a9{u=a9
goto O
}
q=l
e:m.G0=g+1024
an=q
Q:if an!=0{I=an
goto i
}
f: *_i32(a,uint32(l1)+8)=2
c:m.G0=D+16
return
g:Fn11503(m,O,N,0,L,K)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto c
r:Fn11502(m,2,4)
a=m.M
bs=m.ExcPending
if bs==0{K=C
L=C
N=C
O=1
goto g
}
a:return
j:K=bn
L=4
N=bo
O=9
goto g
s:bu= *_i32(a,uint32(Q))
R=bu
goto t
u:bx= *_i32(a,uint32(S))
s=bx
goto v
p:K=T
L=16
N=bm
O=9
goto g
w:G=C
U=ay
goto l
x:aB=3
aC=l0+80
aD=Fn11523(m,aC,aB)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if aD==2{K=aC
L=aA
N=aB
O=9
goto g
}
E=base.B2i32(aD!=0)
goto k
m:bC= *_i32(a,uint32(F)+16)
bD=Fn37997(m,F+20)
a=m.M
if bC==bD{aH=F
goto z
}
bm=4
goto p
y:aE=4
aF=Fn11520(m,T,aE)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if aF!=0{F=aF
goto m
}
bm=aE
goto p
h:J=0
bZ=Fn3263(m,d,c,k,b,J,D+12,l2,J,U)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ<0{goto R
}
be= *_i32(a,uint32(D)+12)
if be<=0{e=J
goto d
}
if c==0{e=J
goto d
}
h=0
ao=be
S:n=h+1
y=int32(*_u8(a,uint32(h+d)))
if uint32((y+11)&255)<205{f=n
goto b
}
if n==c{f=n
goto b
}
bf=int32(*_u8(a,uint32(n+d)))
bg=base.I32_extend8_s(bf)
if y&240==224{goto T
}
if uint32(y)<=223{goto U
}
b3=int32(*_u8(a,uint32(int32(uint32(bf)>>4))+uint32(_consts[24])))
if int32(uint32(b3)>>(uint(y&7)%32))&1==0{f=n
goto b
}
aq=h+2
if c==aq{goto V
}
b4=int32(*_i8(a,uint32(aq+d)))
if-65<b4{f=aq
goto b
}
ar=h+3
if c==ar{goto W
}
b5=int32(*_i8(a,uint32(ar+d)))
if b5< -64{goto X
}
bj=ar
Y:f=bj
b:if uint32(ao)<2{e=f
goto d
}
if uint32(f)<uint32(c){h=f
ao=ao-1
goto S
}
e=f
d:if G!=0{goto Z
}
A=c-e
B=Fn11462(m,(A+28)&-8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(B)+16)=A
*_i64(a,uint32(B)+8)=0
*_i64(a,uint32(B))=94489280513
bl=B+20
if A!=0{goto aa
}
ab: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=B
b9=0
*_u8(a,uint32(A+bl))=uint8(b9)
goto c
A:V=d
aJ=c
ac:bp= -1
aK=int32(*_i8(a,uint32(V)))
if aK<0{as=bp
goto n
}
aL=V+1
if aK==13{goto ad
}
ae:aM=aJ-1
if aM!=0{V=aL
aJ=aM
goto ac
}
goto B
ad:bE=int32(*_u8(a,uint32(aL)))
if bE==10{as=bp
goto n
}
goto ae
C:W=k
aN=b
af:bq= -1
aO=int32(*_i8(a,uint32(W)))
if aO<0{at=bq
goto o
}
aP=W+1
if aO==13{goto ag
}
ah:aQ=aN-1
if aQ!=0{W=aP
aN=aQ
goto af
}
goto D
ag:bF=int32(*_u8(a,uint32(aP)))
if bF==10{at=bq
goto o
}
goto ah
i:r=I-d
if G!=0{goto ai
}
w=c-r
x=Fn11462(m,(w+28)&-8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(x)+16)=w
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
bd=x+20
if w!=0{goto aj
}
ak: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=x
bY=0
*_u8(a,uint32(w+bd))=uint8(bY)
goto c
E:bG=int32(*_i8(a,uint32(k)))
bH=Fn37982(m,d,bG,c)
a=m.M
an=bH
goto Q
F:if c-b<0{goto f
}
aR=b-2
aS=X-b
aT=1
bI=int32(*_i8(a,uint32(s)+20))
aU=b-aT
bJ=int32(*_u8(a,uint32(k+aU)))
Y=d
al:t=Fn37982(m,Y,bI,aS+aT-Y)
a=m.M
if t==0{goto f
}
bK=int32(*_u8(a,uint32(t+aU)))
if bK==bJ{goto am
}
an:aZ=t+1
if uint32(aZ)<=uint32(aS){Y=aZ
goto al
}
goto f
am:Z=0
if aR==Z{ad=Z
goto q
}
aa=s+21
ab=t+1
aV=aR
ao:aW=int32(*_u8(a,uint32(aa)))
aX=int32(*_u8(a,uint32(ab)))
if aW==aX{goto ap
}
ad=aW-aX
q:if ad==0{I=t
goto i
}
goto an
ap:ac=1
aY=aV-ac
if aY!=0{aa=aa+ac
ab=ab+ac
aV=aY
goto ao
}
ad=Z
goto q
G:q=ae
goto e
I:o=b
ag=ae
aq:H=k+ag
bM=int32(*_u8(a,uint32(H)))
p=2
*_i32(a,uint32(g+bM<<(uint(p)%32)))=o
a4=1
bN=int32(*_u8(a,uint32(H+a4)))
*_i32(a,uint32(g+bN<<(uint(p)%32)))=o-a4
bO=int32(*_u8(a,uint32(H+p)))
*_i32(a,uint32(g+bO<<(uint(p)%32)))=o-p
a5=3
bP=int32(*_u8(a,uint32(H+a5)))
*_i32(a,uint32(g+bP<<(uint(p)%32)))=o-a5
a6=4
ah=ag+a6
if b&-4!=ah{o=o-a6
ag=ah
goto aq
}
if a3==0{goto L
}
ai=ah
goto J
M:q=0
goto e
ar:q=ba
goto e
P:if b==u{goto as
}
ba=0
if l==am{q=ba
goto e
}
bT=int32(*_u8(a,uint32(l+b)))
bU= *_i32(a,uint32(g+bT<<2))
bb=l+bU
if uint32(bb)<=uint32(am){l=bb
goto N
}
goto ar
as:q=l
goto e
ai:v=Fn11462(m,(r+28)&-8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(v)+16)=r
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
bc=v+20
if r!=0{goto at
}
au: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=v
bW=0
*_u8(a,uint32(r+bc))=uint8(bW)
goto c
at:base.MemoryCopy(m,bc,d,r)
goto au
aj:base.MemoryCopy(m,bd,I,w)
goto ak
R: *_i32(a,uint32(l1)+8)=2
goto c
T:b1=int32(*_u8(a,uint32(y&15)+uint32(_consts[25])))
if int32(uint32(b1)>>(uint(int32(uint32(bg&224)>>5))%32))&1==0{f=n
goto b
}
ap=h+2
if c==ap{goto av
}
b2=int32(*_i8(a,uint32(ap+d)))
if b2< -64{goto aw
}
bh=ap
ax:f=bh
goto b
av:e=c
goto d
aw:bh=h+3
goto ax
U:if bg< -64{goto ay
}
bi=n
az:f=bi
goto b
ay:bi=h+2
goto az
V:e=c
goto d
W:e=c
goto d
X:bj=h+4
goto Y
Z:z=Fn11462(m,(e+28)&-8)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(z)+16)=e
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
bk=z+20
if e!=0{goto aA
}
aB: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=z
b7=0
*_u8(a,uint32(e+bk))=uint8(b7)
goto c
aA:base.MemoryCopy(m,bk,d,e)
goto aB
aa:base.MemoryCopy(m,bl,e+d,A)
goto ab
}
func Fn3276(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,aN,b,aO,H,aP,v,aQ,aR,I,J,aS,w,x,aT,aU int32
var aV,K,L,aW,y,z,N,aX,O,aY,aZ,A,P,a0,a1,a2 int32
var Q,R,S,T,U,a3,a4,a5,o,B,V,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,l,bf,W,bg,bh,X,bi,bj,bk,bl,bm,p int32
var bn,bo,bp,n,C,Y,bq,e,br,Z,bs,aa,bt,bu,ab,q int32
var bv,bw,bx,by,bz,h,ac,bA,i,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,ad,bN,bO,bP,ae,bQ,bR,bS,bT,bU,bV int32
var bW,bX,bY,bZ,b0,b1,b2,f,b3,b4,g,b5,D,b6,af,r int32
var E,b7,ag,b8,b9,ah,s,ai,ca,j,k,aj,cb,F,ak,al int32
var cc,am,cd,an,ao,ap,t,aq,u,ar,as,at,au,av,aw,c int32
var d,ax,ay,az,aA,aB,aC,aD,aE,aF,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co,cp,cq,aG,aH,aI,aJ,aK,aL,cr int32
var cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,aM,cC,cD,cE,cF,cG int64
var cH,cI,cJ,cK,cL int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ba,bi,bl,bo,bv,bC,bE,bT,bV,bX,bZ,b1,ce,ck,cm,co
G=0
aN=m.G0
b=aN-2496
m.G0=b
aO= *_i32(a,uint32(l0)+28)
if aO!=4{goto g
}
v=l0+48
aQ=int32(*_u8(a,uint32(l0)+56))
if aQ==6{goto h
}
I=1
J=Fn11520(m,v,I)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if J==0{aG=I
aH=v
goto d
}
w=J
i:x=l0- -64
aT= *_i32(a,uint32(w)+16)
aU=int32(*_u8(a,uint32(l0)+72))
if aU==6{goto j
}
K=2
L=Fn11520(m,x,K)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if L==0{aG=K
aH=x
goto d
}
y=L
k:z=l0+80
N= *_i32(a,uint32(y)+16)
aX=int32(*_u8(a,uint32(l0)+88))
if aX==4{goto l
}
O=3
aY=Fn11526(m,z,b+2488,O)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{Q=O
R=z
goto m
}
n:A=l0+96
P=4
a0=int32(*_u8(a,uint32(l0)+104))
if a0==P{goto o
}
a1=Fn11526(m,A,b+2480,4)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto e
}
Q=P
R=A
m:S=Q
T=R
U=9
p:aI=U
aJ=S
aK=T
aL=0
q:Fn11503(m,aI,aJ,0,aL,aK)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
b:m.G0=b+2496
return
d:aI=9
aJ=aG
aK=aH
aL=4
goto q
e:Fn3096(m,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if N==0{goto r
}
if 157<=uint32(N){goto s
}
o=y+20
t:B=0
V=Fn34401(m,b+1648,o,B,B,B)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn34414(m,V)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(a7)))
ba=Fn34397(m,V)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if a9==0{goto u
}
cu= *_i64(a,uint32(b)+2488)
if 4<=uint64(cu){goto v
}
cv= *_i64(a,uint32(b)+2480)
if 4<=uint64(cv){goto w
}
*_i32(a,uint32(b)+2476)=0
l=b+2412
bf=2
*_u16(a,uint32(l)+4)=uint16(bf)
*_i32(a,uint32(l))=26254004
W=w+20
if W!=0{goto x
}
y:Fn32707(m,b+2176,l,b+2476)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
X= *_i32(a,uint32(b)+2476)
if 0<X{goto z
}
p=Fn34278(m,528)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if p!=0{goto A
}
B:f= *(*int32)(unsafe.Add(a,_consts[26]))
b3= *_i32(a,uint32(f)+24)
b4= *_i32(a,uint32(f)+16)
g=Fn11462(m,(b3-int32(uint32(b4^-1)>>30)&1)<<4- -64)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aM=0
*_i64(a,uint32(g)+8)=aM
*_i64(a,uint32(g))=aM
D=g+16
Fn13598(m,D,f)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
af=0
*_i32(a,uint32(D)+24)=af
r= *_i32(a,uint32(f)+24)
if r==af{goto c
}
E=g+48
b7=int32(*_u8(a,uint32(f)+19))
if b7&2==0{goto f
}
ag= *_i32(a,uint32(f)+216)
if ag==0{goto f
}
b8= *(*int32)(unsafe.Add(a,_consts[15]))
b9= *_i32(a,uint32(b8+ag))
ah=b9
C:s= *_i32(a,uint32(ah))
ai=s+r<<4
ca=int32(*_u8(a,uint32(f)))
if ca!=1{goto D
}
ap=r&3
if ap!=0{goto E
}
av=E
aw=s
F:if uint32((r-1)&268435455)<3{goto c
}
c=av
d=aw
G:cE= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=cE
cF= *_i64(a,uint32(d))
*_i64(a,uint32(c))=cF
ax=24
cG= *_i64(a,uint32(d+ax))
*_i64(a,uint32(c+ax))=cG
ay=16
cH= *_i64(a,uint32(d+ay))
*_i64(a,uint32(c+ay))=cH
az=40
cI= *_i64(a,uint32(d+az))
*_i64(a,uint32(c+az))=cI
aA=32
cJ= *_i64(a,uint32(d+aA))
*_i64(a,uint32(c+aA))=cJ
aB=48
cK= *_i64(a,uint32(d+aB))
*_i64(a,uint32(c+aB))=cK
aC=56
cL= *_i64(a,uint32(d+aC))
*_i64(a,uint32(c+aC))=cL
aD= -64
aE=d-aD
if aE!=ai{c=c-aD
d=aE
goto G
}
c:if g!=0{goto H
}
aF=27981276
I: *_i64(a,uint32(aF))=0
*_i32(a,uint32(g)+8)=p
*_i32(a,uint32(g)+36)=27981956
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=D
J:ce=Fn34397(m,b+2360)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn32724(m,b+2336)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn32724(m,b+2324)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn32607(m,b+2312)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn32717(m,b+2288)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn32298(m,b+2204)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=Fn32298(m,b+2192)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=Fn35521(m,l)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
g:H=4
Fn11502(m,H,H)
a=m.M
aP=m.ExcPending
if aP==0{S=G
T=G
U=1
goto p
}
a:return
h:aR= *_i32(a,uint32(v))
w=aR
goto i
j:aV= *_i32(a,uint32(x))
y=aV
goto k
l:cs= *_i64(a,uint32(z))
*_i64(a,uint32(b)+2488)=cs
goto n
o:ct= *_i64(a,uint32(A))
*_i64(a,uint32(b)+2480)=ct
goto e
s: *_i32(a,uint32(b)+16)=156
Fn11511(m,2,8553796,b+16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto b
r:a4=Fn3107(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
o=a4
goto t
u: *_i32(a,uint32(b))=o
Fn11511(m,2,9018444,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
v:Fn11511(m,3,9261974,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
w:Fn11511(m,4,9305174,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
x:Fn35581(m,l,W,aT)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto y
z:bi=27981296
bj=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
bk=1
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(bk)
bl=27981288
cw= *(*int64)(unsafe.Add(a,_consts[28]))
*(*int64)(unsafe.Add(a,_consts[28]))=0
Fn3101(m,X,8710383)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[28]))=cw
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(bj)
goto J
A:bo=Fn32898(m,b- -64)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
n=b- -64
C=0
Y=Fn34401(m,b+28,o,C,C,C)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
e=Fn32898(m,b+592)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(e)+520)=0
Z=8
Fn32444(m,e+Z,n+Z)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aa=240
Fn32444(m,e+aa,n+aa)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(n)+480)
*_i32(a,uint32(e)+480)=bu
cx= *_i64(a,uint32(n)+472)
*_i64(a,uint32(e)+472)=cx
ab=484
q=e+ab
bv=Fn34405(m,q,n+ab)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn34404(m,q,Y)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn34404(m,e+192,q)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn34404(m,e+424,q)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
h=b+2176
ac=b+1120
Fn32899(m,ac,b+592)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
i=b+1128
bB= *_i32(a,uint32(h)+12)
*_i32(a,uint32(i)+12)=bB
cy= *_i64(a,uint32(h)+4)
*_i64(a,uint32(i)+4)=cy
bC=Fn32290(m,b+1144,b+2192)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn32290(m,b+1156,b+2204)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
base.MemoryCopy(m,b+1168,b+2216,int32(69))
Fn32715(m,b+1240,b+2288)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
cz= *_i64(a,uint32(h)+128)
*_i64(a,uint32(i)+128)=cz
cA= *_i64(a,uint32(h)+120)
*_i64(a,uint32(i)+120)=cA
Fn32604(m,b+1264,b+2312)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn32721(m,b+1276,b+2324)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn32721(m,b+1288,b+2336)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(h)+180)
*_i32(a,uint32(i)+180)=bK
cB= *_i64(a,uint32(h)+172)
*_i64(a,uint32(i)+172)=cB
Fn34404(m,b+1312,b+2360)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=1
*_u8(a,uint32(ac)+472)=uint8(bM)
ad=b+1604
Fn34404(m,b+1312,ad)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn34404(m,b+1544,ad)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+2488)
ae=b+1648
Fn32899(m,ae,b+1120)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(ae)+476)=bP
bR= *_i32(a,uint32(b)+2480)
Fn32899(m,p,b+1648)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(p)+480)=bR
bT=Fn32900(m,b+1648)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn32900(m,b+1120)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn32900(m,b+592)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn34397(m,Y)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn3277(m,b- -64)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto B
f:ah=f+32
goto C
D:j=E
k=s
K:aj=4
cb= *_i32(a,uint32(k+aj))
F= *_i32(a,uint32(k))
ak=8
al= *_i32(a,uint32(k+ak))
*_i32(a,uint32(j+ak))=al
*_i32(a,uint32(j+aj))=cb
*_i32(a,uint32(j))=F
if al&65280!=0{goto L
}
M:am=12
cd= *_i32(a,uint32(k+am))
*_i32(a,uint32(j+am))=cd
an=16
ao=k+an
if ao!=ai{j=j+an
k=ao
goto K
}
goto c
L:cc= *_i32(a,uint32(F))
*_i32(a,uint32(F))=cc+1
goto M
E:t=E
aq=ap
u=s
N:cC= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=cC
cD= *_i64(a,uint32(u))
*_i64(a,uint32(t))=cD
ar=16
as=t+ar
at=u+ar
au=aq-1
if au!=0{t=as
aq=au
u=at
goto N
}
av=as
aw=at
goto F
H:aF=g
goto I
}
func Fn3397(m*base.Module,l0 int32,l1 int32){a:=m.M
var aE,aF,aG,b,j,aH,aI,aJ,aK,P,aL,aM,s,aN,aO,aP int32
var A,Q,aQ,R,aR,S,aS,aT,aU,aV,c,aW,aX,aY,aZ,a0 int32
var a1,a2,B,a3,t,T,U,k,a4,V,a5,u,a6,a7,a8,a9 int32
var W,ba,bb,bc,bd,X,be,l,bf,bg,Y,bh,bi,bj,bk,bl int32
var bm,bn,bo,e,Z,aa,bp,bq,h,ab,br,bs,C,v,ac,bt int32
var i,D,E,bu,n,bv,bw,bx,F,by,bz,bA,bB,bC,bD,ad int32
var G,bE,o,H,I,ae,af,bF,bG,bH,ag,bI,ah,ai,aj,ak int32
var J,al,bJ,am,p,bK,bL,bM,bN,w,bO,K,d,an,bP,g int32
var x,ao,bQ,bR,q,ap,aq,ar,as,y,bS,r,bT,bU,bV,bW int32
var bX,bY,bZ,b0,L,b1,b2,b3,b4,at,b5 int32
var b6,b7,N,au,b8,av,b9,aw,ax,ay,az,aA,aB,O,aC,aD int64
var f,ca int64
var z,cb float64
_,_,_,_,_=aW,bb,bB,bW,b2
aE=m.G0
aF=m.G4
if aE-aF<65536{goto p
}
aG=m.G0
b=aG-272
m.G0=b
*_i64(a,uint32(b)+264)=3
j=0
*_i32(a,uint32(b)+260)=j
*_i32(a,uint32(b)+252)=j
*_i32(a,uint32(b)+248)=j
*_i32(a,uint32(b)+244)=j
Fn3096(m,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0)+28)
aJ=int32(*_u8(a,uint32(l0)+24))
aK= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+36)=aK
*_i32(a,uint32(b+48))=b+264
*_i32(a,uint32(b+52))=b+248
*_i32(a,uint32(b)+32)=b+244
*_i32(a,uint32(b)+40)=b+260
*_i32(a,uint32(b)+44)=b+256
if aJ==8{goto q
}
P=0
r:aL=Fn11539(m,aI,P,9599245,b+32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL== -1{goto g
}
s= *_i32(a,uint32(b)+248)
if s!=0{goto s
}
t:aP= *_i32(a,uint32(b)+244)
A= *_i32(a,uint32(aP))
Q=A-16
Fn3096(m,Q)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
R=A-8
aR= *_i32(a,uint32(R))
if aR==0{goto u
}
aT=2
*_u16(a,uint32(b)+184)=uint16(aT)
*_i32(a,uint32(b)+180)=26254004
aU= *_i32(a,uint32(b)+260)
aV= *_i32(a,uint32(b)+256)
c=A-12
aW=Fn3115(m,b+180,aU,aV,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[30]))=aY
aZ= *_i32(a,uint32(c))
if 0<aZ{L=9063762
goto k
}
a0= *_i32(a,uint32(b)+248)
if a0==0{goto h
}
a1= *_i32(a,uint32(b)+260)
a2= *_i32(a,uint32(b)+256)
B=b+252
a3=m.G0
t=a3-16
m.G0=t
T=1
U= *_i32(a,uint32(B))
if U<0{u=T
goto i
}
if uint32(a2)<uint32(U){u=T
goto i
}
k=0
*_i32(a,uint32(c))=k
a4= *_i32(a,uint32(B))
Fn35785(m,k,k,t+12,a1,a4,c)
a=m.M
V= *_i32(a,uint32(c))
if base.B2i32(V!=15)&base.B2i32(k<V)!=0{u=k
goto i
}
*_i32(a,uint32(c))=0
a5= *_i32(a,uint32(t)+12)
*_i32(a,uint32(B))=a5
u=1
i:m.G0=t+16
if u!=0{goto h
}
a6= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[30]))=a6
a7= *_i32(a,uint32(c))
if a7<=0{goto h
}
L=8507228
k:Fn3104(m,Q,L)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
v:b2=Fn35521(m,b+180)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
g:m.G0=b+272
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:P=l0+16
goto r
w:b4=int32(*_u8(a,uint32(l0)+24))
*_i64(a,uint32(b)+16)=9223372034707292160
if b4==8{goto x
}
at=4
y:Fn11511(m,at,9101494,b+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto g
s:aN=int32(*_u8(a,uint32(s)+8))
if aN==4{goto z
}
b7=Fn13641(m,s,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
N=b7
A:if 4294967295<uint64(N+2147483648){goto w
}
*_u32(a,uint32(b)+252)=uint32(N)
goto t
z:b6= *_i64(a,uint32(s))
N=b6
goto A
u:S=0
Fn13876(m,S,8656183,S)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto g
h:a8=Fn14212(m,1,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
W=Fn11471(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn14212(m,1,9324597)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
au= *_i64(a,uint32(b)+264)
if 3<=uint64(au-1){goto B
}
l=Fn32037(m,b+80)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+68)=25935596
*_i32(a,uint32(b)+76)= -1
bg= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+72)=bg
Y= *_i32(a,uint32(R))
bh= *_i32(a,uint32(Y))
bi= *_i32(a,uint32(bh)+80)
m.T0[bi].(func(*base.Module,int32,int32,int32,int32))(m,Y,b+180,l,b+68)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+76)
if 0<=bk{goto C
}
bl= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+252)=bl
b8= *_i64(a,uint32(b)+264)
av=b8-1
if 2<uint64(av){goto d
}
switch base.I32_wrap_i64(av)-1{case 0:goto D
case 1:goto E
default:}
bm=Fn32047(m,l,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(bm)
d:bB=Fn32044(m,l)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+248)
if bD==0{goto c
}
ad=int32(*_u16(a,uint32(b)+184))
G=base.I32_extend16_s(ad)
if ad&17!=0{w=0
goto l
}
if G&2==0{goto F
}
w=b+186
l:bO= *_i32(a,uint32(b)+188)
if G<0{goto G
}
K=G>>5
H:d= *_i32(a,uint32(b)+252)
an=0
bP=m.G0
g=bP-16
m.G0=g
*_i32(a,uint32(g)+8)=an
if d<an{y=d
goto m
}
if K<d{y=d
goto m
}
x=0
if d==x{q=x
goto j
}
if K<=d{q=d
goto j
}
ao=w+d<<1
bQ=int32(*_u16(a,uint32(ao-2)))
if bQ&64512!=55296{q=d
goto j
}
bR=int32(*_u16(a,uint32(ao)))
q=d-base.B2i32(bR&64512==56320)
j:Fn35787(m,x,x,g+12,w,q,g+8)
a=m.M
ap= *_i32(a,uint32(g)+12)
aq= *_i32(a,uint32(g)+8)
if 0<aq{goto I
}
ar=ap
J:if aq!=15{goto K
}
as=ap
L:y=as
m:m.G0=g+16
*_i32(a,uint32(b)+252)=y
bS= *_i32(a,uint32(b)+248)
r= *_i32(a,uint32(bS))
bT= *_i32(a,uint32(r)+24)
if bT!=0{goto M
}
Fn13804(m,r+8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(r)+16)=4
ca=int64(*_i32(a,uint32(b)+252))
*_i64(a,uint32(r)+8)=ca
c:bW=Fn14212(m,1,W)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn11415(m,W)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[30]))=bZ
b0= *_i32(a,uint32(c))
if b0<=0{goto v
}
L=9062100
goto k
F:bN= *_i32(a,uint32(b)+196)
w=bN
goto l
N:bE=int32(*_u8(a,uint32(l0)+24))
if bE==8{goto O
}
Fn11511(m,3,9080996,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto c
B:if au==4{goto N
}
bd=int32(*_u8(a,uint32(l0)+24))
if bd==8{goto P
}
X=3
Q:Fn11511(m,X,8494754,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto c
P:X=2
goto Q
C: *_i32(a,uint32(c))=9
goto d
E:cb=Fn32048(m,l,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=cb
goto d
D:bo= *_i32(a,uint32(c))
if bo<=0{goto R
}
S:f=0
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto d
R:e=l
T:Z= *_i32(a,uint32(e)+24)
if Z!=6{goto U
}
F= *_i32(a,uint32(e)+8)
if F==0{goto V
}
by=Fn15043(m,F,26254212,25852228,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{e=F+8
goto T
}
W: *_i32(a,uint32(c))=3
goto S
U:switch Z-1{case 0:case 1,4:goto X
default:goto W
}
z= *_f64(a,uint32(e)+8)
if base.F64_gt(z,float64(9.223372036854776e+18))!=0{goto Y
}
if base.F64_lt(z,float64(-9.223372036854776e+18))!=0{goto Z
}
if base.F64_gt(base.F64_abs(z),float64(9.007199254740992e+15))==0{goto n
}
aa= *_i32(a,uint32(e)+20)
if aa==0{goto n
}
bp=Fn32432(m,aa,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{goto aa
}
*_i32(a,uint32(c))=3
bw= *_i32(a,uint32(e)+20)
bx=int32(*_u8(a,uint32(bw)+16))
if bx&1!=0{goto ab
}
aD=9223372036854775807
ac:f=aD
goto b
X:b9= *_i64(a,uint32(e)+8)
f=b9
goto b
Y: *_i32(a,uint32(c))=3
f=9223372036854775807
goto b
Z: *_i32(a,uint32(c))=3
f=int64(-9223372036854775807-1)
goto b
n:f=base.I64_trunc_sat_f64_s(z)
goto b
aa:h= *_i32(a,uint32(e)+20)
aw=0
ab= *_i32(a,uint32(h)+12)
br= *_i32(a,uint32(h)+8)
bs= *_i32(a,uint32(h)+44)
C=br+bs
v=ab+C-1
if 0<=v{goto ad
}
O=aw
ae:bv=int32(*_u8(a,uint32(h)+16))
if bv&1!=0{goto af
}
aC=O
ag:f=aC
goto b
ad:ac=2
ax= *_i64(a,uint32(h)+48)
bt=int32(*_u8(a,uint32(h)+56))
i=v-C
ay=aw
D=v<<(uint(ac)%32)-C<<(uint(ac)%32)
az=base.I64_extend_i32_u(v)+1
ah:if bt&1!=0{goto ai
}
if 15<uint32(i){n=0
goto e
}
n=base.I32_wrap_i64(int64(uint64(ax)>>(uint(base.I64_extend_i32_u(D))%64)))&15
e:aA=base.I64_extend8_s(base.I64_extend_i32_u(n))+ay*10
aB=az-1
if 0<aB{i=i-1
ay=aA
D=D-4
az=aB
goto ah
}
O=aA
goto ae
ai:E=0
if i<E{n=E
goto e
}
if ab<=i{n=E
goto e
}
bu=int32(*_u8(a,uint32(i+base.I32_wrap_i64(ax))))
n=bu
goto e
af:aC=0-O
goto ag
ab:aD=int64(-9223372036854775807-1)
goto ac
V: *_i32(a,uint32(c))=7
f=0
goto b
O:o=b+80
H= *(*int32)(unsafe.Add(a,_consts[31]))
if H==0{goto aj
}
I= *_i32(a,uint32(H)+12)
ae=int32(*_u8(a,uint32(I)))
if ae!=1{goto ak
}
ak=I
al:J= *_i32(a,uint32(ak)+12)
if o!=0{goto am
}
an:if J==0{goto ao
}
bJ= *_i32(a,uint32(J)+4)
p=bJ+20
f: *_i32(a,uint32(b))=p
bK= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+4)=bK
Fn11511(m,2,9082254,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto c
o:am=9844351
*_i32(a,uint32(o))=am
p=am
goto f
aj:if o!=0{goto o
}
p=9844351
goto f
ap:if o!=0{goto o
}
p=9844351
goto f
ak:af= *_i32(a,uint32(H))
bF=int32(*_u8(a,uint32(af)+24))
if bF&252==204{goto aq
}
ah=I
ai=ae
ar:aj=1
if uint32(aj)<uint32((ai-aj)&255){goto ap
}
ak=ah
goto al
aq:bG= *(*int32)(unsafe.Add(a,_consts[32]))
bH= *_i32(a,uint32(af)+16)
ag= *_i32(a,uint32(bG+bH<<2))
bI=int32(*_u8(a,uint32(ag)))
ah=ag
ai=bI
goto ar
am:if J!=0{goto as
}
al=9844351
at: *_i32(a,uint32(o))=al
goto an
as:al=9362338
goto at
ao:p=9844351
goto f
G:K=bO
goto H
I:ar=q
goto J
K:as=ar
goto L
M:Fn11616(m,r,base.I64_extend_i32_s(y))
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto c
x:at=3
goto y
}
func Fn3671(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,aY,b,R,S,aZ,a0,a1,a2,a3,k,a4,t,a5,T,U int32
var V,a6,W,g,a7,C,a8,a9,X,ba,Y,bb,l,n,Z,aa int32
var bc,ab,ac,bd,be,bf,bg,e,bh,ad,ae,D,h,E,o,af int32
var F,ag,ah,u,v,ai,aj,bi,ak,bj,bk,bl,bm,al,bn,bo int32
var p,bp,bq,br,bs,bt,w,am,an,ao,bu,bv,bw,bx,by,ap int32
var c,bz,G,bA,bB,H,bC,bD,aq,ar,bE,x,bF,I,bG,as int32
var bH,bI,bJ,q,bK,J,at,bL,bM,bN,K,au,av,bO,aw,ax int32
var bP,ay,az,bQ,y,aA,aB,bR,L,aC,bS,aD,bT,N,r,bU int32
var bV,bW,bX,bY,aE,aF,bZ,aG,b0,b1,O,z,i,aH,b2,b3 int32
var b4,aI,aJ,A,b5,aK,aL,P,aM,b6,j,aN,b7,f,aO,d int32
var aP,b8,b9,ca,cb,cc,cd,ce,cf,aQ,aR,aS,aT,Q,aU,cg int32
var s,ch,ci,cj,ck,cl,cm,aV,cn,co,cp int32
var aW,aX,cq,cr,cs int64
_,_,_=bf,bq,co
B=0
aY=m.G0
b=aY-96
m.G0=b
*_i32(a,uint32(b)+92)=B
*_i32(a,uint32(b)+88)=B
*_i64(a,uint32(b)+80)=389
*_i32(a,uint32(b)+76)=B
R= *_i32(a,uint32(l0)+28)
if 2<uint32(R){goto p
}
if R!=2{goto q
}
S=9041949
r:Fn13870(m,8192,S,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
q:a0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+56)=b+80
*_i32(a,uint32(b)+52)=b+88
*_i32(a,uint32(b)+48)=b+92
a1=Fn11538(m,a0,8805172,b+48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto b
}
aW= *(*int64)(unsafe.Add(a,_consts[33]))
if aW== -1{goto l
}
aX= *(*int64)(unsafe.Add(a,_consts[34]))
if aX<aW{goto l
}
*_i64(a,uint32(b)+32)=aX
Fn10898(m,0,2,9531767,b+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
p:S=9042004
goto r
a:return
l:k= *_i32(a,uint32(b)+92)
if k!=0{goto s
}
p=0
t:bp= *(*int32)(unsafe.Add(a,_consts[35]))
bq=Fn11547(m,l1,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l1))
bt=m.G0
w=bt-16
m.G0=w
am=b+76
an=0
*_i32(a,uint32(am))=an
ao=w+12
*_i32(a,uint32(ao))=an
bu=int32(*(*uint16)(unsafe.Add(a,_consts[36])))
if bu!=1{goto u
}
v:bx=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if bx&1!=0{goto w
}
x:ap= -10
c=Fn36087(m,1,20)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if c==0{O=ap
goto f
}
G=Fn36087(m,1,336)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(c))=G
if G==0{goto y
}
base.MemoryCopy(m,G+48,int32(27933216),int32(288))
H= *_i32(a,uint32(c))
bC= *_i32(a,uint32(H)+320)
if bC!=0{goto z
}
bI= *_i32(a,uint32(H)+324)
if bI==0{goto g
}
Fn36093(m,H+324,27933492)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
g:q= *_i32(a,uint32(c))
*_i64(a,uint32(q)+140)=0
bK=2
*_u16(a,uint32(q)+48)=uint16(bK)
J=0
*_i32(a,uint32(q)+172)=J
*_i32(a,uint32(q)+104)=J
at= *(*int32)(unsafe.Add(a,_consts[38]))
if at!=0{goto A
}
K=q
au=J
B: *_i32(a,uint32(K)+112)=au
av=0
base.MemoryFill(m,K+224,av,int32(76))
bO= *_i32(a,uint32(c))
*_i32(a,uint32(bO)+212)=av
aw= *(*int32)(unsafe.Add(a,_consts[39]))
if aw!=0{goto C
}
D:az=Fn36087(m,1,8196)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
y= *_i32(a,uint32(c))
*_i32(a,uint32(y)+40)=az
if az==0{r=y
goto c
}
*_i32(a,uint32(y)+180)=0
aA= *(*int32)(unsafe.Add(a,_consts[40]))
if aA!=0{goto E
}
aC=y
F:bS=1
*_u16(a,uint32(aC)+4)=uint16(bS)
aD=Fn36097(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
N= *_i32(a,uint32(c))
*_i32(a,uint32(N))=aD
if aD==0{r=N
goto c
}
*_i32(a,uint32(ao))=c
*_i32(a,uint32(N)+44)=1
z=0
m:if z!=0{s=z
goto h
}
i= *_i32(a,uint32(w)+12)
if p==0{goto n
}
aH=Fn35999(m,i,20486,p)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if aH!=0{goto G
}
b4= *_i32(a,uint32(i))
aI= *_i32(a,uint32(b4)+104)
if aI!=0{goto H
}
I:Q=0
o:if Q==0{goto n
}
aU= -12
*_i32(a,uint32(i)+4)=aU
Fn35935(m,i)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
s=aU
h:m.G0=w+16
ch= *_i32(a,uint32(b)+92)
if ch!=p{goto J
}
K:if s!=0{goto L
}
aV= *_i32(a,uint32(b)+76)
if aV==0{goto M
}
*_i32(a,uint32(bs-24))=aV
co=27983320
cs= *(*int64)(unsafe.Add(a,_consts[34]))
*(*int64)(unsafe.Add(a,_consts[34]))=cs+1
goto b
N:Fn11511(m,2,9387041,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
s:a4=m.G0
t=a4-16
m.G0=t
if k!=0{goto O
}
aa=0
P:m.G0=t+16
if aa==0{goto Q
}
e=k
R:if e==0{goto i
}
bh=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if bh&1==0{goto i
}
ad=9361025
ae=int32(*_u8(a,uint32(e)))
if ae==0{goto S
}
D=e+1
h=ad
E=5
o=ae
T:af=int32(*_u8(a,uint32(h)))
if o!=af{u=h
v=o
goto j
}
if af==0{u=h
v=o
goto j
}
if E==0{u=h
v=o
goto j
}
F=1
ag=h+F
ah=int32(*_u8(a,uint32(D)))
if ah!=0{D=D+F
h=ag
E=E-F
o=ah
goto T
}
u=ag
v=0
j:ai=u
aj=v
U:bi=int32(*_u8(a,uint32(ai)))
if aj-bi!=0{goto i
}
ak=0
*_i32(a,uint32(b)+72)=ak
bj=Fn35999(m,ak,24591,b+72)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto V
}
bo=0
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(bo)
i:p=e
goto t
O:a5=int32(*_u8(a,uint32(k)))
T=base.B2i32(a5==60)
*_i32(a,uint32(t+12))=T
U=k+T
V=4
a6=Fn37998(m,U,9362219,V)
a=m.M
if a6!=0{goto W
}
W=V
X:g=U+W
a7=Fn37998(m,g,9439262,7)
a=m.M
if a7==0{l=7
n=8695704
goto d
}
C=8
a8=Fn37998(m,g,9439261,C)
a=m.M
if a8==0{l=C
n=8695686
goto d
}
a9=Fn37998(m,g,9439077,8)
a=m.M
if a9==0{l=C
n=8559708
goto d
}
X=9
ba=Fn37998(m,g,9439076,X)
a=m.M
if ba==0{l=X
n=8559707
goto d
}
Y=8
bb=Fn37998(m,g,9439270,Y)
a=m.M
if bb!=0{Z=0
goto Y
}
l=Y
n=8814902
d: *_i32(a,uint32(t+8))=n
Z=l+g
Y:aa=base.B2i32(Z!=0)
goto P
W:W=0
goto X
Q:cq= *_i64(a,uint32(b)+80)
if 65534<uint64(cq-1){goto N
}
bc= *_i32(a,uint32(b)+88)
ab=bc+14
ac=Fn11462(m,ab)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+16)=be
cr= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+24)=cr
bf=Fn11088(m,ac,ab,9010784,b+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=ac
goto R
S:ai=ad
aj=0
goto U
V:bl= *_i32(a,uint32(b)+92)
if bl!=e{goto Z
}
aa:al=0
Fn10898(m,al,2,8448272,al)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
Z:Fn11415(m,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto aa
f:z=O
goto m
u:Fn35994(m,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*(*uint16)(unsafe.Add(a,_consts[36])))
if bw!=1{O= -2
goto f
}
goto v
w:Fn36001(m,1,9759578,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto x
y:Fn36083(m,c,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
z= -10
goto m
c:bU= *_i32(a,uint32(r)+40)
Fn35945(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(c))
bX= *_i32(a,uint32(bW)+104)
Fn35991(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aE= *_i32(a,uint32(c))
aF= *_i32(a,uint32(aE)+320)
if aF!=0{goto ab
}
bZ= *_i32(a,uint32(aE)+328)
aG=bZ
ac:Fn36083(m,aG,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn36083(m,c,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
O=ap
goto f
z:bD= *(*int32)(unsafe.Add(a,_consts[42]))
aq=Fn37997(m,bD)
a=m.M
ar=aq+1
bE= *(*int32)(unsafe.Add(a,_consts[43]))
x=Fn36085(m,ar+bE,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
I= *_i32(a,uint32(c))
*_i32(a,uint32(I)+320)=x
if x==0{r=I
goto c
}
*_i32(a,uint32(I)+328)=x+aq+1
bG= *(*int32)(unsafe.Add(a,_consts[43]))
as=bG+ar
if as==0{goto g
}
bH= *(*int32)(unsafe.Add(a,_consts[42]))
base.MemoryCopy(m,x,bH,as)
goto g
A:bL=Fn36095(m,at)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(c))
K=bN
au=bL
goto B
C:ax=Fn35990(m,aw)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ay= *_i32(a,uint32(c))
*_i32(a,uint32(ay)+104)=ax
if ax==0{r=ay
goto c
}
goto D
E:aB=Fn36095(m,aA)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
L= *_i32(a,uint32(c))
*_i32(a,uint32(L)+180)=aB
if aB==0{r=L
goto c
}
aC=L
goto F
ab:aG=aF
goto ac
n: *_i32(a,uint32(am))=i
s=0
goto h
G:Fn35935(m,i)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
s=aH
goto h
H:aJ= *(*int32)(unsafe.Add(a,_consts[44]))
A=aI
ad:b5= *_i32(a,uint32(A)+36)
if b5==0{goto k
}
aK= *_i32(a,uint32(A)+32)
aL= *_i32(a,uint32(aK))
if aL==0{goto k
}
P=aL
aM=0
ae:b6=int32(*_u8(a,uint32(P)))
if b6!=33{goto e
}
j=P+1
aN=Fn37988(m,j,61)
a=m.M
if aN!=0{goto af
}
b7=Fn37997(m,j)
a=m.M
f=b7
ag:aO=10
if aJ==0{Q=aO
goto o
}
d=27933192
aP=aJ
ah:if f==aP{goto ai
}
aj:ca= *_i32(a,uint32(d-16))
if ca==f{goto ak
}
al:cd= *_i32(a,uint32(d-8))
if cd==f{goto am
}
an:aQ= *_i32(a,uint32(d))
if aQ!=0{d=d+24
aP=aQ
goto ah
}
Q=aO
goto o
k:aT= *_i32(a,uint32(A))
if aT!=0{A=aT
goto ad
}
goto I
e:aR=aM+1
aS= *_i32(a,uint32(aK+aR<<2))
if aS!=0{P=aS
aM=aR
goto ae
}
goto k
af:f=aN-j
goto ag
ai:b8= *_i32(a,uint32(d-20))
b9=Fn38000(m,j,b8,f)
a=m.M
if b9==0{goto e
}
goto aj
ak:cb= *_i32(a,uint32(d-12))
cc=Fn37998(m,j,cb,f)
a=m.M
if cc==0{goto e
}
goto al
am:ce= *_i32(a,uint32(d-4))
cf=Fn37998(m,j,ce,f)
a=m.M
if cf==0{goto e
}
goto an
J:Fn11415(m,p)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto K
L:Fn13803(m,l1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn35913(m,s)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(b))=ck
Fn10898(m,0,2,8627559,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
M:Fn13803(m,l1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4544(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,w,aa,ab,ac,ad,ae,af,D,bm,bn,ag,ah,ai,aj,E int32
var ak,al,j,g,c,d,F,f,am,bo,bp,bq,an,ao,ap,aq int32
var ar,as,at,G,br,bs,au,av,x,aw,bt,bu,bv,y,H,ax int32
var bw,I,bx,ay,J,k,b,az,by,z,aA,K,bz,L,aB,aC int32
var aD,A,B,C,bA,bB,aE,l,n,bC,bD,bE,bF,aF,o,aG int32
var aH,aI,N,aJ,e,bG,O,aK,aL,aM,aN,aO,aP,P,bH,bI int32
var aQ,aR,p,aS,bJ,bK,bL,Q,R,aT,aU,aV,aW,aX,aY,S int32
var bM,bN,aZ,a0,q,a1,bO,bP,bQ,T,bR,U,a2,a3,a4,a5 int32
var a6,a7,V,bS,bT,a8,a9,r,ba,bU,bV,bW,bb,W,bc,bX int32
var X,bd,be,bf,bg,bh,bi,Y,bY,bZ,bj,bk,s,bl,b0,b1 int32
var b2,Z,b3,b4,b5,b6,t,u,h,i int32
v= *_i32(a,uint32(l2)+4)
w= *_i32(a,uint32(l2))
if uint32(v-w)<uint32(l1){goto t
}
ai=w
aj=v
u:E= *_i32(a,uint32(l2)+8)
if E&16776960!=0{goto v
}
ak=0
al=0
w:j=l0
g=l1
c=ai
d=aj
F=al
f=ak
l:if F==0{goto x
}
if l3!=0{goto f
}
if g!=0{goto f
}
if uint32(f-65440)<4294967233{goto f
}
bp= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=bp|f<<8
y:if l3==0{h=c
i=d
goto a
}
bq= *_i32(a,uint32(l2)+8)
if bq==0{h=c
i=d
goto a
}
if uint32(d-c)<=2{goto z
}
x=c
aw=d
A:bt=66
*_u8(a,uint32(x)+2)=uint8(bt)
bu=10267
*_u16(a,uint32(x))=uint16(bu)
h=x+3
i=aw
a: *_i32(a,uint32(l2)+4)=i
*_i32(a,uint32(l2))=h
return
t:aa= *_i32(a,uint32(l2)+24)
ab=1
ac=v-aa-20
ad=int32(uint32(ac)>>(uint(ab)%32))
if uint32(l1)<uint32(ad){goto B
}
ae=l1
C:af=ae+ac
D=Fn11479(m,aa,ab,af,21)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if D==0{h=w
i=v
goto a
}
bn= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=D
ag=20
ah=D+ag
ai=ah+(w-bn)-ag
aj=ah+af
goto u
B:ae=ad
goto C
b:return
D:ak=int32(uint32(E)>>8)
al=1
goto w
v: *_i32(a,uint32(l2)+8)=E&255
goto D
f:if g!=0{goto E
}
y=0
F:if 62<uint32(f-65377){J=j
k=g
b=f
goto m
}
H=f-65376
if 62<uint32(y-65377){goto g
}
if y==65438{goto G
}
if 4<uint32(f-65418){goto g
}
if y==65439{I=12290
goto h
}
g:bw=int32(*_u8(a,uint32(H)+uint32(_consts[45])))
J=j
k=g
b=bw|12288
m:if uint32(b)<=1119{z=b<<1+22603168
goto i
}
if b==8254{A=65662
goto d
}
if uint32(b+-8192)<=4351{z=b<<1+22589024
goto i
}
if uint32(b-19968)<=20991{z=b<<1+22574176
goto i
}
az= *(*int32)(unsafe.Add(a,_consts[46]))
if uint32(b)<uint32(az){goto n
}
by= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(by)<=uint32(b){goto n
}
z=(b-az)<<1+22656096
i:aA=int32(*_u16(a,uint32(z)))
if aA!=0{L=aA
goto o
}
H:if b<=65292{goto I
}
switch b-65504{case 0:goto J
case 1:goto K
case 2:goto L
default:}
if b!=65293{goto M
}
e=8541
c:if b==0{goto p
}
if e!=0{goto p
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3338,l2)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
N:b5= *_i32(a,uint32(l2)+4)
b6= *_i32(a,uint32(l2))
t=b5
u=b6
e:j=J
g=k
c=u
d=t
F=0
f=b
goto l
x:if g==0{goto y
}
am=1
bo= *_i32(a,uint32(j))
j=j+4
g=g-am
F=am
f=bo
goto l
z:an= *_i32(a,uint32(l2)+24)
ao=1
ap=3
aq=d-an-20
ar=int32(uint32(aq)>>(uint(ao)%32))
if uint32(ar)<=uint32(ap){goto O
}
as=ar
P:at=as+aq
G=Fn11479(m,an,ao,at,21)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
if G==0{h=c
i=d
goto a
}
bs= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=G
au=20
av=G+au
x=av+(c-bs)-au
aw=at+av
goto A
O:as=ap
goto P
E:bv= *_i32(a,uint32(j))
y=bv
goto F
q:J=j+4
k=g-1
b=ay
goto m
h:bx=int32(*_u8(a,uint32(H)+uint32(_consts[45])))
ay=I+bx
goto q
G:ax=12289
if uint32(f-65398)<15{I=ax
goto h
}
if uint32(f-65418)<5{I=ax
goto h
}
if H!=19{goto g
}
ay=12532
goto q
Q:e=8514
goto c
r:e=aJ+11553
goto c
j:e=N
goto c
d:B=22656560
C=1
R:bA=int32(*_u16(a,uint32(B)))
if bA==b{goto S
}
bB=int32(*_u16(a,uint32(B+2)))
if b==bB{aJ=C
goto r
}
aE=C+2
if aE!=95{B=B+4
C=aE
goto R
}
l=22657088
n=3
T:bC=int32(*_u16(a,uint32(l)))
if bC!=b{goto U
}
o=n-3
k:aG=65535
aH=94
aI=base.I32_div_u_s(o&aG,aH)
N=(o-aI*aH+aI<<8+31009)&aG
goto j
o:aB=65535
aC=L&aB
aD=32640
if uint32((L+aD)&aB)<=uint32(aD){A=aC
goto d
}
N=aC
goto j
n:K=b-57344
if 1879<uint32(K){goto H
}
bz=base.I32_div_u_s(K&65535,int32(94))
L=bz*162+K+32545
goto o
s:A=0
goto d
V:if b==8741{goto Q
}
goto s
I:if b==0{goto W
}
if b!=165{goto V
}
A=65628
goto d
W:e=b
goto c
L:e=8780
goto c
K:e=8562
goto c
J:e=8561
goto c
M:if b!=65340{goto s
}
e=8512
goto c
S:aJ=C-1
goto r
X:o=n-1
goto k
Y:o=n-2
goto k
U:bD=int32(*_u16(a,uint32(l+2)))
if b==bD{goto Y
}
bE=int32(*_u16(a,uint32(l+4)))
if b==bE{goto X
}
bF=int32(*_u16(a,uint32(l+6)))
if b==bF{o=n
goto k
}
aF=n+4
if aF!=379{l=l+8
n=aF
goto T
}
N=A
goto j
p:if uint32(e)<=127{goto Z
}
if uint32(e-160)<=63{goto aa
}
if uint32(e)<=37502{goto ab
}
if 65536<=uint32(e){goto ac
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3338,l2)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
goto N
Z:O=k+4
if uint32(d-c)<uint32(O){goto ad
}
p=c
aS=d
ae:bJ= *_i32(a,uint32(l2)+8)
if bJ!=0{goto af
}
Q=p
ag: *_u8(a,uint32(Q))=uint8(e)
t=aS
u=Q+1
goto e
ad:aK= *_i32(a,uint32(l2)+24)
aL=1
aM=d-aK-20
aN=int32(uint32(aM)>>(uint(aL)%32))
if uint32(O)<uint32(aN){goto ah
}
aO=O
ai:aP=aO+aM
P=Fn11479(m,aK,aL,aP,21)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
if P==0{h=c
i=d
goto a
}
bI= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aQ=20
aR=P+aQ
p=c-bI+aR-aQ
aS=aR+aP
goto ae
ah:aO=aN
goto ai
af:bK=66
*_u8(a,uint32(p)+2)=uint8(bK)
bL=10267
*_u16(a,uint32(p))=uint16(bL)
*_i32(a,uint32(l2)+8)=0
Q=p+3
goto ag
aa:R=k+4
if uint32(d-c)<uint32(R){goto aj
}
q=c
a1=d
ak:bO= *_i32(a,uint32(l2)+8)
if bO!=2{goto al
}
T=q
am:bR=e&127
*_u8(a,uint32(T))=uint8(bR)
t=a1
u=T+1
goto e
aj:aT= *_i32(a,uint32(l2)+24)
aU=1
aV=d-aT-20
aW=int32(uint32(aV)>>(uint(aU)%32))
if uint32(R)<uint32(aW){goto an
}
aX=R
ao:aY=aX+aV
S=Fn11479(m,aT,aU,aY,21)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if S==0{h=c
i=d
goto a
}
bN= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
aZ=20
a0=S+aZ
q=c-bN+a0-aZ
a1=a0+aY
goto ak
an:aX=aW
goto ao
al:bP=73
*_u8(a,uint32(q)+2)=uint8(bP)
bQ=10267
*_u16(a,uint32(q))=uint16(bQ)
*_i32(a,uint32(l2)+8)=2
T=q+3
goto am
ab:U=k+5
if uint32(d-c)<uint32(U){goto ap
}
r=c
ba=d
aq:bU= *_i32(a,uint32(l2)+8)
if bU!=3{goto ar
}
W=r
as:bc=8
bX=e<<(uint(bc)%32)|int32(uint32(e&65280)>>(uint(bc)%32))
*_u16(a,uint32(W))=uint16(bX)
t=ba
u=W+2
goto e
ap:a2= *_i32(a,uint32(l2)+24)
a3=1
a4=d-a2-20
a5=int32(uint32(a4)>>(uint(a3)%32))
if uint32(U)<uint32(a5){goto at
}
a6=U
au:a7=a6+a4
V=Fn11479(m,a2,a3,a7,21)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
if V==0{h=c
i=d
goto a
}
bT= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=V
a8=20
a9=V+a8
r=c-bT+a9-a8
ba=a9+a7
goto aq
at:a6=a5
goto au
ar:bV=66
*_u8(a,uint32(r)+2)=uint8(bV)
bW=9243
*_u16(a,uint32(r))=uint16(bW)
bb=3
*_i32(a,uint32(l2)+8)=bb
W=r+bb
goto as
ac:X=k+4
if uint32(d-c)<uint32(X){goto av
}
s=c
bl=d
aw:b0= *_i32(a,uint32(l2)+8)
if b0!=1{goto ax
}
Z=s
ay:b3=e&127
*_u8(a,uint32(Z))=uint8(b3)
t=bl
u=Z+1
goto e
av:bd= *_i32(a,uint32(l2)+24)
be=1
bf=d-bd-20
bg=int32(uint32(bf)>>(uint(be)%32))
if uint32(X)<uint32(bg){goto az
}
bh=X
aA:bi=bh+bf
Y=Fn11479(m,bd,be,bi,21)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if Y==0{h=c
i=d
goto a
}
bZ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Y
bj=20
bk=Y+bj
s=c-bZ+bk-bj
bl=bk+bi
goto aw
az:bh=bg
goto aA
ax:b1=74
*_u8(a,uint32(s)+2)=uint8(b1)
b2=10267
*_u16(a,uint32(s))=uint16(b2)
*_i32(a,uint32(l2)+8)=1
Z=s+3
goto ay
}
func Fn5588(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ah,aX,h,aY,i,ai,J,c,j,aZ,aj,a0,K,L,ak,al int32
var am,k,an,l,ao,a1,N,ap,aq,a2,a3,ar,as,a4,a5,a6 int32
var at,au,a7,a8,b,av,a9,ba,bb,O,aw,bc,bd,ax,be,ay int32
var az,bf,P,bg,aA,aB,aC,aD,bh,aE,Q,bi,R,bj,S,aF int32
var bk,bl,bm,T,bn,bo,U,bp,V,aG,n,bq,br,bs,W,bt int32
var X,aH,o,bu,bv,bw,p,bx,by,Y,aI,q,bz,bA,bB,r int32
var bC,bD,Z,aJ,s,bE,bF,bG,t,bH,bI,aa,aK,u,bJ,bK int32
var bL,v,bM,bN,ab,aL,w,bO,bP,bQ,x,bR,bS,ac,aM,y int32
var bT,bU,bV,z,bW,bX,ad,aN,A,bY,bZ,b0,B,b1,b2,ae int32
var aO,C,b3,b4,b5,D,b6,b7,af,aP,E,b8,b9,ca,F,cb int32
var cc,ag,aQ,G,cd,ce,cf,H,cg,ch,ci,cj,I,ck,cl,aR int32
var cm,aS,cn,co,cp,cq,e,cr,cs,aT,ct,cu,aU,cv,cw,cx int32
var cy,cz,aV,d,f,g,cA,aW,cB,cC int32
ah= *_i32(a,uint32(l0)+28)
if 2<=uint32(ah){goto w
}
if ah==0{goto d
}
i=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==8{goto x
}
ar=ai
y:if ar&255==1{goto d
}
as= *(*int32)(unsafe.Add(a,_consts[48]))
if as==0{goto z
}
a5= *_i32(a,uint32(as)+4)
Fn11503(m,4,1,a5+20,0,i)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
return
w:Fn11502(m,0,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
aY=m.ExcPending
if aY==0{return
}
a:return
b:if d!=0{goto A
}
*_i32(a,uint32(l1)+8)=6
cC= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l1))=cC
return
B:if b==0{goto C
}
cz= *_i32(a,uint32(b)+36)
aV=cz
D:d=aV
goto b
E:ci=Fn13254(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ci
I=Fn36649(m,b,8676850)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if I==0{goto F
}
cl= *_i32(a,uint32(I)+28)
aR=cl
G:if aR!=2{goto H
}
aS=0
cn=Fn36673(m,I,aS,aS)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn11555(m,l1,8676855,12,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
I:Fn36628(m,I)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
e=Fn36649(m,b,8501311)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if e==0{goto J
}
cs= *_i32(a,uint32(e)+28)
aT=cs
K:if aT!=2{goto L
}
aU=0
cv=Fn36673(m,e,aU,aU)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn11555(m,l1,8501316,3,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn36628(m,e)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
return
M:bk=Fn13254(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bk
Fn11555(m,l1,8493685,6,27992336)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
T=0
if b==T{U=T
goto e
}
bn= *_i32(a,uint32(b)+256)
if bn==1{U=T
goto e
}
bo=int32(*_u16(a,uint32(b)+626))
U=bo
e:Fn11550(m,l1,8787982,8,base.I64_extend_i32_s(U))
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
V=0
if b==V{W=V
goto f
}
aG=b+740
N:n= *_i32(a,uint32(aG))
if n==0{W=V
goto f
}
bq= *_i32(a,uint32(n)+4)
br=Fn37990(m,bq,8740420)
a=m.M
if br!=0{aG=n
goto N
}
bs= *_i32(a,uint32(n)+8)
W=bs
f:Fn11555(m,l1,8654641,6,W)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
X=0
if b==X{p=X
goto g
}
aH=b+740
O:o= *_i32(a,uint32(aH))
if o==0{p=X
goto g
}
bu= *_i32(a,uint32(o)+4)
bv=Fn37990(m,bu,8855829)
a=m.M
if bv!=0{aH=o
goto O
}
bw= *_i32(a,uint32(o)+8)
p=bw
g:if p!=0{goto P
}
Fn11551(m,l1,8855829,15)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Q:Y=0
if b==Y{r=Y
goto h
}
aI=b+740
R:q= *_i32(a,uint32(aI))
if q==0{r=Y
goto h
}
bz= *_i32(a,uint32(q)+4)
bA=Fn37990(m,bz,8855756)
a=m.M
if bA!=0{aI=q
goto R
}
bB= *_i32(a,uint32(q)+8)
r=bB
h:if r!=0{goto S
}
Fn11551(m,l1,8855756,15)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
T:Z=0
if b==Z{t=Z
goto i
}
aJ=b+740
U:s= *_i32(a,uint32(aJ))
if s==0{t=Z
goto i
}
bE= *_i32(a,uint32(s)+4)
bF=Fn37990(m,bE,8661357)
a=m.M
if bF!=0{aJ=s
goto U
}
bG= *_i32(a,uint32(s)+8)
t=bG
i:if t!=0{goto V
}
Fn11551(m,l1,8661357,12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
W:aa=0
if b==aa{v=aa
goto j
}
aK=b+740
X:u= *_i32(a,uint32(aK))
if u==0{v=aa
goto j
}
bJ= *_i32(a,uint32(u)+4)
bK=Fn37990(m,bJ,8725706)
a=m.M
if bK!=0{aK=u
goto X
}
bL= *_i32(a,uint32(u)+8)
v=bL
j:if v!=0{goto Y
}
Fn11551(m,l1,8725706,21)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Z:ab=0
if b==ab{x=ab
goto k
}
aL=b+740
aa:w= *_i32(a,uint32(aL))
if w==0{x=ab
goto k
}
bO= *_i32(a,uint32(w)+4)
bP=Fn37990(m,bO,8941439)
a=m.M
if bP!=0{aL=w
goto aa
}
bQ= *_i32(a,uint32(w)+8)
x=bQ
k:if x!=0{goto ab
}
Fn11551(m,l1,8941439,9)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
ac:ac=0
if b==ac{z=ac
goto l
}
aM=b+740
ad:y= *_i32(a,uint32(aM))
if y==0{z=ac
goto l
}
bT= *_i32(a,uint32(y)+4)
bU=Fn37990(m,bT,8941373)
a=m.M
if bU!=0{aM=y
goto ad
}
bV= *_i32(a,uint32(y)+8)
z=bV
l:if z!=0{goto ae
}
Fn11551(m,l1,8941373,13)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
af:ad=0
if b==ad{B=ad
goto m
}
aN=b+740
ag:A= *_i32(a,uint32(aN))
if A==0{B=ad
goto m
}
bY= *_i32(a,uint32(A)+4)
bZ=Fn37990(m,bY,8927295)
a=m.M
if bZ!=0{aN=A
goto ag
}
b0= *_i32(a,uint32(A)+8)
B=b0
m:if B!=0{goto ah
}
Fn11551(m,l1,8927295,8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ai:ae=0
if b==ae{D=ae
goto n
}
aO=b+740
aj:C= *_i32(a,uint32(aO))
if C==0{D=ae
goto n
}
b3= *_i32(a,uint32(C)+4)
b4=Fn37990(m,b3,8589893)
a=m.M
if b4!=0{aO=C
goto aj
}
b5= *_i32(a,uint32(C)+8)
D=b5
n:if D!=0{goto ak
}
Fn11551(m,l1,8589893,17)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
al:af=0
if b==af{F=af
goto o
}
aP=b+740
am:E= *_i32(a,uint32(aP))
if E==0{F=af
goto o
}
b8= *_i32(a,uint32(E)+4)
b9=Fn37990(m,b8,8575831)
a=m.M
if b9!=0{aP=E
goto am
}
ca= *_i32(a,uint32(E)+8)
F=ca
o:if F!=0{goto an
}
Fn11551(m,l1,8575831,27)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
ao:ag=0
if b==ag{H=ag
goto p
}
aQ=b+740
ap:G= *_i32(a,uint32(aQ))
if G==0{H=ag
goto p
}
cd= *_i32(a,uint32(G)+4)
ce=Fn37990(m,cd,8935853)
a=m.M
if ce!=0{aQ=G
goto ap
}
cf= *_i32(a,uint32(G)+8)
H=cf
p:if H!=0{goto aq
}
Fn11551(m,l1,8935853,16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
return
ar:if b!=0{goto as
}
aF=0
at:d=aF
goto b
au:if b!=0{goto av
}
aC=0
aw:d=aC
goto b
ax:if b!=0{goto ay
}
aB=0
az:d=aB
goto b
aA:if b==0{goto aB
}
be= *_i32(a,uint32(b)+24)
ay=be
aC:d=ay
goto b
aD:if b==0{goto aE
}
ba= *_i32(a,uint32(b)+892)
if ba==0{goto aF
}
bb= *_i32(a,uint32(b)+884)
O=bb
q:aw=Fn5583(m,O)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l1))=aw
bd= *_i32(a,uint32(aw)+4)
if bd&64!=0{goto aG
}
ax=262
aH: *_i32(a,uint32(l1)+8)=ax
return
aI:av=0
Fn13876(m,av,8505735,av)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
return
r:switch l2-2{case 0:goto aD
case 1:goto aA
case 2:goto ax
case 3:goto au
case 4:goto ar
case 5:goto M
case 6:goto E
default:goto B
}
d:at= *(*int32)(unsafe.Add(a,_consts[50]))
au=0
Fn10898(m,au,8192,9042920,au)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if at==0{goto aI
}
a8= *_i32(a,uint32(at-16))
b=a8
goto r
x:J= *_i32(a,uint32(i))
c= *(*int32)(unsafe.Add(a,_consts[48]))
if c==0{N=J
goto s
}
j= *_i32(a,uint32(J)+16)
if j==c{N=J
goto s
}
aZ=int32(*_u8(a,uint32(c)+16))
if aZ&1!=0{goto aJ
}
am=j
aK:k= *_i32(a,uint32(am)+8)
an=base.B2i32(k==c)
if k==c{l=an
goto c
}
if k!=0{am=k
goto aK
}
l=an
c:ao=l
aL:if ao==0{goto aM
}
a1= *_i32(a,uint32(i))
N=a1
s:ap= *_i32(a,uint32(N-16))
if ap!=0{b=ap
goto r
}
aq=0
Fn13876(m,aq,9048978,aq)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
return
aM:a3=int32(*_u8(a,uint32(l0)+56))
ar=a3
goto y
aJ:aj= *_i32(a,uint32(j)+312)
if aj==0{goto aN
}
a0= *_i32(a,uint32(j)+328)
K=a0
L=aj-1
aO:ak= *_i32(a,uint32(K))
al=base.B2i32(ak==c)
if ak==c{l=al
goto c
}
if L!=0{K=K+4
L=L-1
goto aO
}
l=al
goto c
aN:ao=0
goto aL
z:Fn11503(m,9,1,0,19,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return
aE:O=9775526
goto q
aF:O=9722635
goto q
aG:ax=6
goto aH
aB:ay=0
goto aC
ay:az= *_i32(a,uint32(b)+312)
if az==0{goto t
}
bf= *_i32(a,uint32(b)+308)
P= *_i32(a,uint32(az+bf*20)+12)
if P==0{goto t
}
bg=int32(*_u8(a,uint32(P)))
if bg!=0{aA=P
goto aP
}
t:aA=9408053
aP:aB=aA
goto az
av:aC=9844351
goto aw
as:aD= *_i32(a,uint32(b)+312)
if aD==0{goto u
}
bh= *_i32(a,uint32(b)+308)
aE=aD+bh*20
Q= *_i32(a,uint32(aE)+4)
if Q!=0{goto aQ
}
aR:R= *_i32(a,uint32(aE)+8)
if R==0{goto u
}
bj=int32(*_u8(a,uint32(R)))
if bj!=0{S=R
goto v
}
u:S=9844351
v:aF=S
goto at
aQ:bi=int32(*_u8(a,uint32(Q)))
if bi!=0{S=Q
goto v
}
goto aR
P:Fn11555(m,l1,8855829,15,p)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto Q
S:Fn11555(m,l1,8855756,15,r)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto T
V:Fn11555(m,l1,8661357,12,t)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto W
Y:Fn11555(m,l1,8725706,21,v)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto Z
ab:Fn11555(m,l1,8941439,9,x)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto ac
ae:Fn11555(m,l1,8941373,13,z)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto af
ah:Fn11555(m,l1,8927295,8,B)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto ai
ak:Fn11555(m,l1,8589893,17,D)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto al
an:Fn11555(m,l1,8575831,27,F)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto ao
aq:Fn11555(m,l1,8935853,16,H)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
return
F:aR=7
goto G
H:Fn11551(m,l1,8676855,12)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto I
J:aT=7
goto K
L:Fn11551(m,l1,8501316,3)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn36628(m,e)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
return
C:aV=0
goto D
A:f=Fn37997(m,d)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
aW=g+20
if f!=0{goto aS
}
aT: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
cB=0
*_u8(a,uint32(f+aW))=uint8(cB)
return
aS:base.MemoryCopy(m,aW,d,f)
goto aT
}
func Fn6969(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,ax,c,ay,i,az,h,O,e,f,P,Q,v,w,x,y int32
var R,S,T,q,r,aA,aB,U,V,aC,s,aD,aE,aF,z,aG int32
var aH,d,aI,aJ,W,aK,X,aL,aM,A,aN,Y,aO,aP,aQ,aR int32
var aS,aT,aU,Z,aV,aW,aX,b,aY,n,j,B,aZ,C,a0,D int32
var a1,a2,a3,a4,a5,aa,E,ab,a6,a7,ac,a8,a9,ba,bb,bc int32
var F,ad,bd,ae,be,af,bf,k,bg,o,bh,p,G,bi,H,bj int32
var I,bk,bl,bm,bn,J,ag,bo,ah,bp,bq,ai,br,bs,aj,bt int32
var ak,bu,K,al,l,L,am,t,N,an,ao,ap,g,aq,ar,as int32
var at,au,bv,bw int32
var bx,av,by,aw int64
var bz,bA,bB,bC,bD,bE float64
_,_,_,_=aA,aS,ba,br
u=0
ax=m.G0
c=ax-288
m.G0=c
ay= *_i32(a,uint32(l1)+8)
i=Fn11462(m,ay<<2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
h= *_i32(a,uint32(l1)+8)
if h==0{goto b
}
O=h&7
if 8<=uint32(h){goto d
}
w=u
e:x=i+w<<2
y=w
R=O
f: *_i32(a,uint32(x))=y
S=1
T=R-S
if T!=0{x=x+4
y=y+S
R=T
goto f
}
g:if h<2{goto b
}
q=h<<2+i-4
r=h
h:aA=28255512
bx= *(*int64)(unsafe.Add(a,_consts[51]))
av=bx*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[51]))=av
aB= *_i32(a,uint32(q))
U=2
V=i+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(av)>>33))),float64(4.656612873077393e-10)),base.F64_convert_i32_u(r)))<<(uint(U)%32)
aC= *_i32(a,uint32(V))
*_i32(a,uint32(q))=aC
*_i32(a,uint32(V))=aB
if uint32(U)<uint32(r){q=q-4
r=r-1
goto h
}
b:s= *_i32(a,uint32(l1))
aD=int32(*_u8(a,uint32(s)+4))
if aD&64==0{goto i
}
j: *_i32(a,uint32(l0)+uint32(_consts[52]))=s
aF= *_i32(a,uint32(l1)+8)
if aF!=0{goto k
}
l:Fn11415(m,i)
a=m.M
bw=m.ExcPending
if bw==0{m.G0=c+288
return
}
a:return
d:e=i
f=u
m: *_i32(a,uint32(e))=f
*_i32(a,uint32(e+28))=f+7
*_i32(a,uint32(e+24))=f+6
*_i32(a,uint32(e+20))=f+5
P=4
*_i32(a,uint32(e+16))=f+P
*_i32(a,uint32(e+12))=f+3
Q=8
*_i32(a,uint32(e+Q))=f+2
*_i32(a,uint32(e+P))=f+1
v=f+Q
if v!=h&-8{e=e+32
f=v
goto m
}
if O==0{goto g
}
w=v
goto e
i:aE= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aE+1
goto j
k:z=u
n:aG= *_i32(a,uint32(l1)+4)
aH= *_i32(a,uint32(i+z<<2))
d=aG+aH*24
aI= *_i32(a,uint32(d))
aJ=int32(*_u16(a,uint32(d)+4))
*_i32(a,uint32(c)+4)=aJ
*_i32(a,uint32(c))=aI+20
W=Fn11088(m,c+16,255,8444626,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
X= *_i32(a,uint32(d))
aL= *_i32(a,uint32(X)+16)
aM=int32(*_u16(a,uint32(d)+4))
A= *_i32(a,uint32(l0))
bz= *_f64(a,uint32(A)+24)
bA= *_f64(a,uint32(A)+32)
aN=int32(*_u8(a,uint32(A)+92))
Y=Fn6589(m,X+20,aL,aM,bz,bA,aN,0,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+4)
*_i32(a,uint32(Y)+4)=aQ
aR= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+280)=13
*_i32(a,uint32(c)+272)=Y
aS=Fn13293(m,aR,c+16,W,c+272)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*_u16(a,uint32(d)+4))
Z= *_i32(a,uint32(d))
aV= *_i32(a,uint32(Z)+16)
aW= *_i32(a,uint32(d)+8)
aX=int32(*_u16(a,uint32(aW)))
b=Fn11439(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
n=0
*_i32(a,uint32(b)+40)=n
*_u16(a,uint32(b)+36)=uint16(n)
*_u16(a,uint32(b)+4)=uint16(aX)
j=b+8
*_u8(a,uint32(j)+20)=uint8(n)
*_i32(a,uint32(j)+16)=n
*_i32(a,uint32(j)+12)=4
*_i32(a,uint32(j)+8)=n
*_i64(a,uint32(j))=0
B= *_i32(a,uint32(l0))
bB= *_f64(a,uint32(B)+24)
bC= *_f64(a,uint32(B)+32)
aZ=int32(*_u8(a,uint32(B)+92))
C=Fn6589(m,Z+20,aV,aU,bB,bC,aZ,0,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b))=C
D= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(D)+4)
*_i32(a,uint32(C)+4)=a1
a2= *_i32(a,uint32(D)+16)
a3= *_i32(a,uint32(D)+20)
Fn6479(m,C,a2,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(d)+12)
if a5!=0{goto o
}
p:a9= *_i32(a,uint32(l0)+uint32(_consts[53]))
*_i32(a,uint32(c)+280)=13
*_i32(a,uint32(c)+272)=b
ba=Fn13293(m,a9,c+16,W,c+272)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(d)+20)
if bc!=0{goto q
}
r:ak= *_i32(a,uint32(d)+12)
if ak!=0{goto s
}
t:au=z+1
bv= *_i32(a,uint32(l1)+8)
if uint32(au)<uint32(bv){z=au
goto n
}
goto l
o:aa=0
E=aa
ab=aa
u:a6= *_i32(a,uint32(d)+8)
Fn13516(m,j,a6+E)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ac=ab+1
a8= *_i32(a,uint32(d)+12)
if uint32(ac)<uint32(a8){E=E+4
ab=ac
goto u
}
goto p
q:F=4
ad=0
v:bd= *_i32(a,uint32(d)+16)
ae=bd+F
be=int32(*_u16(a,uint32(ae)))
af= *_i32(a,uint32(ae-4))
bf= *_i32(a,uint32(af)+16)
k=Fn11439(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
o=0
*_i32(a,uint32(k)+40)=o
bh=1
*_u16(a,uint32(k)+36)=uint16(bh)
*_u16(a,uint32(k)+4)=uint16(o)
p=k+8
*_u8(a,uint32(p)+20)=uint8(o)
*_i32(a,uint32(p)+16)=o
*_i32(a,uint32(p)+12)=4
*_i32(a,uint32(p)+8)=o
*_i64(a,uint32(p))=0
G= *_i32(a,uint32(l0))
bD= *_f64(a,uint32(G)+24)
bE= *_f64(a,uint32(G)+32)
bi=int32(*_u8(a,uint32(G)+92))
H=Fn6589(m,af+20,bf,be,bD,bE,bi,0,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(k))=H
I= *_i32(a,uint32(l0))
bk= *_i32(a,uint32(I)+4)
*_i32(a,uint32(H)+4)=bk
bl= *_i32(a,uint32(I)+16)
bm= *_i32(a,uint32(I)+20)
Fn6479(m,H,bl,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
J= *_i32(a,uint32(b)+40)
if J==0{goto w
}
by= *_i64(a,uint32(J)+40)
ai=J
aw=by
x: *_i32(a,uint32(c)+280)=13
*_i32(a,uint32(c)+272)=k
br=Fn13303(m,ai,aw,c+272)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aj=ad+1
bt= *_i32(a,uint32(d)+20)
if uint32(aj)<uint32(bt){F=F+8
ad=aj
goto v
}
goto r
w:ag=Fn11440(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+40)=ag
ah=0
Fn13253(m,ag,ah,5281,ah)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+40)
ai=bq
aw=1
goto x
s:bu= *_i32(a,uint32(d)+8)
K=0
y:al=bu+K<<2
l=int32(*_u16(a,uint32(al)))
L=int32(*_u16(a,uint32(al)+2))
if uint32(L)<uint32(l){goto c
}
am=L-l
t=(am+1)&7
if t!=0{goto z
}
ap=l
A:if uint32(am)<7{goto c
}
g=l0+ap<<2
aq=l+t+(L^ -1)
B: *_i32(a,uint32(g+52))=b
*_i32(a,uint32(g+48))=b
*_i32(a,uint32(g+44))=b
*_i32(a,uint32(g+40))=b
*_i32(a,uint32(g+36))=b
ar=g+32
*_i32(a,uint32(ar))=b
*_i32(a,uint32(g+28))=b
*_i32(a,uint32(g+24))=b
as=aq+8
if as!=0{g=ar
aq=as
goto B
}
c:at=K+1
if at!=ak{K=at
goto y
}
goto t
z:N=l0+24+l<<2
an=t
C: *_i32(a,uint32(N))=b
ao=an-1
if ao!=0{N=N+4
an=ao
goto C
}
ap=l+t
goto A
}
func Fn7274(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,bI,i,ay,az,bJ,P,aA,aB,aC,bK,bL,r,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,bM,bN,c,Q,g,aN,bO,bP,aO int32
var bQ,n,bR,bS,bT,bU,s,o,bV,aP,bW,R,S,aQ,aR,aS int32
var y,aT,z,aU,bX,bY,t,A,bZ,j,b0,aV,T,b1,aW,U int32
var aX,B,C,aY,b2,b3,aZ,V,a0,W,D,b4,E,a1,X,Y int32
var Z,k,aa,b5,a2,ab,a3,F,G,a4,b6,b7,a5,ac,a6,ad int32
var ae,b8,b9,ca,e,h,af,a7,cb,cc,cd,ce,cf,d,p,f int32
var cg,a8,ch,ag,ah,a9,ba,bb,H,bc,I,bd,ci,cj,be,ck int32
var ai,aj,bf,bg,bh,J,bi,K,bj,bk,ak,u,bl,cl,bm,cm int32
var v,cn,bn,co,bo,cp,bp,cq,cr,al,cs,ct,bq,cu,am,cv int32
var cw,br,cx,cy,bs,b,q,cz,cA,cB,w,cC,cD,cE,cF,bt int32
var cG,bu,cH,cI,bv,cJ,cK,x,bw,cL,cM,an,ao,cN,bx,cO int32
var cP,cQ,by,cR,cS,cT,cU,bz,cV,ap,l,aq,cW,bA,ar,bB int32
var L,N,bC,cX,cY,bD,as,bE,at,au int32
var bF,cZ,c0,av,c1,bG,c2,c3,aw,c4,c5,bH,c6,c7,ax,c8 int64
_,_,_,_,_=bT,ce,cZ,c2,c6
O=0
bI=m.G0
i=bI-32
m.G0=i
ay= *_i32(a,uint32(l0)+28)
if uint32(ay-3)<=4294967293{goto E
}
P=l0+48
aA=int32(*_u8(a,uint32(l0)+56))
if aA!=6{goto F
}
bL= *_i32(a,uint32(P))
r=bL
r:aD=0
if ay==1{c=aD
goto g
}
aE=l0- -64
aF=int32(*_u8(a,uint32(l0)+72))
if aF==8{goto G
}
if aF==1{c=aD
goto g
}
aG=aE
aH=2
aI=19
H:aJ=aI
aK=9
aL=aG
aM=aH
I:Fn11503(m,aK,aM,0,aJ,aL)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
a:m.G0=i+32
return
g:Q= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(Q-16))
if g==0{goto J
}
n= *_i32(a,uint32(g))
if n==0{E=n
goto h
}
if c==0{E=n
goto h
}
bR=int32(*_u8(a,uint32(n)+4))
if bR&16!=0{goto K
}
s= *_i32(a,uint32(c)+16)
o= *_i32(a,uint32(n)+20)
if s!=o{goto L
}
t=n
A=s
M:bZ= *_i32(a,uint32(Q-12))
if bZ==A{E=t
goto h
}
j= *_i32(a,uint32(g)+4)
if t!=0{goto N
}
O:aV=A+104
bF= *_i64(a,uint32(j)+8)
if bF==0{goto P
}
av=bF
Q:T= *_i32(a,uint32(aV)+16)
b1= *_i32(a,uint32(aV)+12)
aW= *_i32(a,uint32(T+(b1|base.I32_wrap_i64(av))<<2))
if aW== -1{goto R
}
U=aW+T
aX= *_i32(a,uint32(U)+24)
if aX==j{W=U
goto s
}
B=U
C=aX
S:c1= *_i64(a,uint32(B)+16)
if c1!=av{goto i
}
if C==0{goto i
}
aY= *_i32(a,uint32(C)+16)
b2= *_i32(a,uint32(j)+16)
if aY!=b2{goto i
}
b3=Fn37983(m,C+20,j+20,aY)
a=m.M
if b3==0{W=B
goto s
}
i:aZ= *_i32(a,uint32(B)+12)
if aZ== -1{goto T
}
V=aZ+T
a0= *_i32(a,uint32(V)+24)
if a0!=j{B=V
C=a0
goto S
}
W=V
s:D=W
t:if D!=0{goto U
}
b4= *_i32(a,uint32(c)+16)
Y=b4
V:Z= *_i32(a,uint32(c)+24)
if Z==0{b=c
q=Y
goto d
}
k= *_i32(a,uint32(g)+4)
bG= *_i64(a,uint32(k)+8)
if bG==0{goto W
}
aw=bG
X:aa= *_i32(a,uint32(Z)+16)
b5= *_i32(a,uint32(Z)+12)
a2= *_i32(a,uint32(aa+(b5|base.I32_wrap_i64(aw))<<2))
if a2== -1{goto Y
}
ab=a2+aa
a3= *_i32(a,uint32(ab)+24)
if a3==k{ad=ab
goto u
}
F=ab
G=a3
Z:c4= *_i64(a,uint32(F)+16)
if c4!=aw{goto j
}
if G==0{goto j
}
a4= *_i32(a,uint32(G)+16)
b6= *_i32(a,uint32(k)+16)
if a4!=b6{goto j
}
b7=Fn37983(m,G+20,k+20,a4)
a=m.M
if b7==0{ad=F
goto u
}
j:a5= *_i32(a,uint32(F)+12)
if a5== -1{goto aa
}
ac=a5+aa
a6= *_i32(a,uint32(ac)+24)
if a6!=k{F=ac
G=a6
goto Z
}
ad=ac
u:ae=ad
v:if ae==0{b=c
q=Y
goto d
}
*_i32(a,uint32(l1)+8)=3
goto a
G:bN= *_i32(a,uint32(aE))
c=bN
goto g
E:az=1
Fn11502(m,az,2)
a=m.M
bJ=m.ExcPending
if bJ==0{aJ=0
aK=az
aL=O
aM=O
goto I
}
b:return
F:aB=1
if aA==aB{r=O
goto r
}
aC=Fn11520(m,P,1)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
if aC!=0{r=aC
goto r
}
aG=P
aH=aB
aI=5
goto H
J:aN= *(*int32)(unsafe.Add(a,_consts[54]))
if aN!=0{goto ab
}
ac:aO=0
Fn13876(m,aO,8521472,aO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
goto a
ab:bO= *_i32(a,uint32(aN)+16)
bP= *(*int32)(unsafe.Add(a,_consts[55]))
if bO==bP{goto a
}
goto ac
c: *_i32(a,uint32(l1)+8)=2
goto a
ad:if b==0{goto c
}
cU= *_i32(a,uint32(b)+12)
if uint32(cU)<1073741824{goto c
}
bz=Fn13494(m,b)
a=m.M
cV=m.ExcPending
if cV!=0{goto b
}
if bz==0{goto a
}
ap= *_i32(a,uint32(bz)+24)
if ap==0{goto c
}
l= *_i32(a,uint32(g)+4)
bH= *_i64(a,uint32(l)+8)
if bH==0{goto ae
}
ax=bH
af:aq= *_i32(a,uint32(ap)+16)
cW= *_i32(a,uint32(ap)+12)
bA= *_i32(a,uint32(aq+(cW|base.I32_wrap_i64(ax))<<2))
if bA== -1{goto ag
}
ar=bA+aq
bB= *_i32(a,uint32(ar)+24)
if bB==l{at=ar
goto w
}
L=ar
N=bB
ah:c8= *_i64(a,uint32(L)+16)
if c8!=ax{goto k
}
if N==0{goto k
}
bC= *_i32(a,uint32(N)+16)
cX= *_i32(a,uint32(l)+16)
if bC!=cX{goto k
}
cY=Fn37983(m,N+20,l+20,bC)
a=m.M
if cY==0{at=L
goto w
}
k:bD= *_i32(a,uint32(L)+12)
if bD== -1{goto ai
}
as=bD+aq
bE= *_i32(a,uint32(as)+24)
if bE!=l{L=as
N=bE
goto ah
}
at=as
w:au=at
x:if au==0{goto c
}
*_i32(a,uint32(l1)+8)=3
goto a
e: *_i32(a,uint32(l1)+8)=3
goto a
d:cz= *_i32(a,uint32(q)+240)
if cz==0{goto ad
}
if b==0{goto e
}
cA= *_i32(a,uint32(q)+252)
if cA==0{goto e
}
cB= *_i32(a,uint32(g)+4)
w=Fn13551(m,b,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
cD=int32(*_u8(a,uint32(w)))
if cD&8!=0{goto e
}
cE= *_i32(a,uint32(b))
*_i32(a,uint32(b))=cE+1
cF= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cF|8
bt= *_i32(a,uint32(g)+4)
*_i32(a,uint32(i)+16)=bt
cG= *_i32(a,uint32(bt)+4)
if cG&64!=0{goto aj
}
bu=262
ak: *_i32(a,uint32(i)+24)=bu
cH= *_i32(a,uint32(q)+252)
cI= *_i32(a,uint32(b)+16)
bv=0
Fn12023(m,cH,b,cI,l1,1,i+16,bv,bv)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
cK=int32(*_u8(a,uint32(l1)+8))
if cK!=10{goto l
}
x= *_i32(a,uint32(l1))
bw= *_i32(a,uint32(x))
if bw==1{goto al
}
*_i32(a,uint32(x))=bw-1
an= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(an)+8)
cN= *_i32(a,uint32(an)+12)
bx= *_i32(a,uint32(an)+16)
*_i32(a,uint32(l1)+8)=bx
*_i32(a,uint32(l1)+4)=cN
*_i32(a,uint32(l1))=ao
if bx&65280==0{goto l
}
cO= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=cO+1
l:cP= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cP& -9
cQ= *_i32(a,uint32(b))
by=cQ-1
*_i32(a,uint32(b))=by
if by==0{goto am
}
cS= *_i32(a,uint32(b)+4)
if cS&-1008!=0{goto a
}
Fn13207(m,b)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
goto a
y:p= *_i32(a,uint32(e)+4)
f= *_i32(a,uint32(e)+20)
if d==f{u=p
goto f
}
if p&1!=0{u=p
goto f
}
if d==0{ak=p
goto z
}
if 3<uint32(p&7){ak=p
goto z
}
cg=int32(*_u8(a,uint32(f)+16))
if cg&1!=0{goto an
}
bb=d
ao:H= *_i32(a,uint32(bb)+8)
bc=base.B2i32(H==f)
if H==f{I=bc
goto m
}
if H!=0{bb=H
goto ao
}
I=bc
m:bd=I
ap:if bd!=0{goto aq
}
cj=int32(*_u8(a,uint32(d)+16))
if cj&1!=0{goto ar
}
bh=f
as:J= *_i32(a,uint32(bh)+8)
bi=base.B2i32(J==d)
if J==d{K=bi
goto n
}
if J!=0{bh=J
goto as
}
K=bi
n:bj=K
at:bk= *_i32(a,uint32(e)+4)
if bj!=0{u=bk
goto f
}
ak=bk
z:if ak&16==0{b=c
q=h
goto d
}
*_i32(a,uint32(l1)+8)=2
goto a
au:cd= *(*int32)(unsafe.Add(a,_consts[55]))
ce=Fn11970(m,cd,8749854,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
goto a
o:if r==0{goto av
}
a7=Fn12028(m,r)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if a7!=0{d=a7
goto y
}
*_i32(a,uint32(i))=r
Fn13876(m,0,9003118,i)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
goto a
U:b9= *_i32(a,uint32(c)+16)
ca= *_i32(a,uint32(D))
e=ca
h=b9
af=0
goto o
aw:b8= *_i32(a,uint32(X)+240)
if b8!=0{goto e
}
goto c
h:if c!=0{goto ax
}
a1=Q-12
ay:X= *_i32(a,uint32(a1))
if E!=0{e=E
h=X
af=base.B2i32(c==0)
goto o
}
if c==0{goto aw
}
Y=X
goto V
K:bS= *(*int32)(unsafe.Add(a,_consts[55]))
bT=Fn11970(m,bS,8594083,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
goto a
L:bV=int32(*_u8(a,uint32(o)+16))
if bV&1!=0{goto az
}
aS=s
aA:y= *_i32(a,uint32(aS)+8)
aT=base.B2i32(y==o)
if y==o{z=aT
goto p
}
if y!=0{aS=y
goto aA
}
z=aT
p:aU=z
aB:if aU==0{goto au
}
bX= *_i32(a,uint32(c)+16)
bY= *_i32(a,uint32(g))
t=bY
A=bX
goto M
az:aP= *_i32(a,uint32(s)+312)
if aP==0{goto aC
}
bW= *_i32(a,uint32(s)+328)
R=bW
S=aP-1
aD:aQ= *_i32(a,uint32(R))
aR=base.B2i32(aQ==o)
if aQ==o{z=aR
goto p
}
if S!=0{R=R+4
S=S-1
goto aD
}
z=aR
goto p
aC:aU=0
goto aB
N:b0=int32(*_u8(a,uint32(t)+4))
if b0&4!=0{e=t
h=A
af=0
goto o
}
goto O
P:cZ=Fn13772(m,j)
a=m.M
c0= *_i64(a,uint32(j)+8)
av=c0
goto Q
R:D=0
goto t
T:D=0
goto t
ax:a1=c+16
goto ay
W:c2=Fn13772(m,k)
a=m.M
c3= *_i64(a,uint32(k)+8)
aw=c3
goto X
Y:ae=0
goto v
aa:ae=0
goto v
av:d=0
goto y
f:if u&512==0{goto A
}
bl= *_i32(a,uint32(e)+36)
if bl==0{goto A
}
cl= *_i32(a,uint32(bl))
if cl!=0{goto q
}
*_i32(a,uint32(l1)+8)=2
goto a
an:a8= *_i32(a,uint32(d)+312)
if a8==0{goto aE
}
ch= *_i32(a,uint32(d)+328)
ag=ch
ah=a8-1
aF:a9= *_i32(a,uint32(ag))
ba=base.B2i32(a9==f)
if a9==f{I=ba
goto m
}
if ah!=0{ag=ag+4
ah=ah-1
goto aF
}
I=ba
goto m
aE:bd=0
goto ap
aq:ci= *_i32(a,uint32(e)+4)
u=ci
goto f
ar:be= *_i32(a,uint32(f)+312)
if be==0{goto aG
}
ck= *_i32(a,uint32(f)+328)
ai=ck
aj=be-1
aH:bf= *_i32(a,uint32(ai))
bg=base.B2i32(bf==d)
if bf==d{K=bg
goto n
}
if aj!=0{ai=ai+4
aj=aj-1
goto aH
}
K=bg
goto n
aG:bj=0
goto at
q: *_i32(a,uint32(l1)+8)=3
goto a
A:if af!=0{goto B
}
bm= *_i32(a,uint32(e)+36)
if bm!=0{goto aI
}
aJ:v=c
aK:cn= *_i32(a,uint32(e))
bn=v+cn
co=int32(*_u8(a,uint32(bn)+8))
if co!=0{goto q
}
bo= *_i32(a,uint32(bn)+12)
cp= *_i32(a,uint32(v)+12)
if uint32(cp)<1073741824{goto C
}
if bo&4==0{goto C
}
bp=Fn13494(m,v)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
if bp!=0{v=bp
goto aK
}
goto a
B:if u&16==0{goto q
}
cr= *_i32(a,uint32(h)+28)
if cr==0{goto D
}
al= *_i32(a,uint32(h)+40)
if al&1!=0{goto aL
}
bq=al
aM:if bq!=0{goto D
}
Fn13581(m,h)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
D:am= *_i32(a,uint32(h)+40)
if am&1!=0{goto aN
}
br=am
aO:cx= *_i32(a,uint32(e))
cy=int32(*_u8(a,uint32(br+cx<<4)+8))
if cy!=0{goto aP
}
bs=2
aQ: *_i32(a,uint32(l1)+8)=bs
goto a
aI:cm= *_i32(a,uint32(bm))
if cm!=0{goto B
}
goto aJ
aR:if bo&1==0{b=v
q=h
goto d
}
*_i32(a,uint32(l1)+8)=2
goto a
C:goto aR
aL:cs= *(*int32)(unsafe.Add(a,_consts[15]))
ct= *_i32(a,uint32(cs+al))
bq=ct
goto aM
aN:cv= *(*int32)(unsafe.Add(a,_consts[15]))
cw= *_i32(a,uint32(cv+am))
br=cw
goto aO
aP:bs=3
goto aQ
aj:bu=6
goto ak
al:c5= *_i64(a,uint32(x)+8)
cL= *_i32(a,uint32(x)+16)
*_i32(a,uint32(l1)+8)=cL
*_i64(a,uint32(l1))=c5
Fn11458(m,x)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
goto l
am:Fn13596(m,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
goto a
ae:c6=Fn13772(m,l)
a=m.M
c7= *_i64(a,uint32(l)+8)
ax=c7
goto af
ag:au=0
goto x
ai:au=0
goto x
}
func Fn8372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aq,ar,as,b,c,x,at,au,av,aw,ax,N,y,z,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,d,g,aM,O int32
var aN,A,B,P,Q,R,n,S,o,T,U,e,aO,aP,V,aQ int32
var C,D,W,X,Y,p,Z,q,aa,aR,aS,aT,aU,E,aV,aW int32
var aX,aY,aZ,ab,F,a0,a1,a2,ac,r,a3,a4,a5,G,a6,a7 int32
var s,a8,a9,ba,ad,bb,ae,H,bc,I,bd,be,bf,bg,af,bh int32
var bi,f,h,bj,ag,bk,J,K,ah,ai,aj,t,ak,u,al,v int32
var i,am,bl,bm,bn,bo,bp,bq,br,bs,an,ao,bt,j,w,bu int32
var bv,bw,bx int32
var by,bz,k,l,ap,L,bA,bB,bC,bD,bE int64
_,_=aw,aT
aq=m.G0
ar=m.G4
if aq-ar<65536{goto l
}
as=m.G0
b=as-192
m.G0=b
c= *_i32(a,uint32(l0)+16)
x=c-56
at= *_i32(a,uint32(x))
if at!= -1{goto m
}
N=c-128
switch l3-1{case 0:goto n
case 1,2:goto o
case 3:goto p
default:case 7,8:goto q
case 9,10:goto r
}
be= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=b+188
bf=Fn11538(m,be,9242667,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!= -1{goto c
}
b:m.G0=b+192
return
l:base.Wasm_trap_unreachable()
for{}
m:au= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+112)=au
av= *(*int32)(unsafe.Add(a,_consts[56]))
aw=Fn11991(m,av,0,8991349,b+112)
a=m.M
ax=m.ExcPending
if ax==0{goto b
}
a:return
e: *_i32(a,uint32(c-112))=j
bu= *_i32(a,uint32(w))
*_i32(a,uint32(c-108))=bu
bv= *_i32(a,uint32(j)+296)
bw=m.T0[bv].(func(*base.Module,int32,int32,int32)int32)(m,j,w,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(c-104))=bw
goto b
i:bp= *_i32(a,uint32(b)+188)
bq= *_i32(a,uint32(bp))
br=Fn8347(m,b+128,f,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br== -1{goto b
}
an=b+128
*_i32(a,uint32(b)+188)=an
ao= *_i32(a,uint32(b)+128)
bt= *_i32(a,uint32(ao)+16)
*_i32(a,uint32(N))=ao
*_i32(a,uint32(x))=4
*_i32(a,uint32(c-120))=776
j=bt
w=an
goto e
d: *_i32(a,uint32(x))=l3
i= *_i32(a,uint32(b)+188)
am= *_i32(a,uint32(i))
bl= *_i32(a,uint32(am))
*_i32(a,uint32(am))=bl+1
bm= *_i32(a,uint32(i))
*_i32(a,uint32(c-120))=776
*_i32(a,uint32(N))=bm
if l3==4{j=v
w=i
goto e
}
bn= *_i32(a,uint32(i))
bo= *_i32(a,uint32(bn)+16)
j=bo
w=i
goto e
j:h= *(*int32)(unsafe.Add(a,_consts[57]))
if f==h{goto i
}
bj=int32(*_u8(a,uint32(h)+16))
if bj&1!=0{goto s
}
aj=f
t:t= *_i32(a,uint32(aj)+8)
ak=base.B2i32(t==h)
if t==h{u=ak
goto f
}
if t!=0{aj=t
goto t
}
u=ak
f:al=u
u:if al!=0{goto i
}
v=f
goto d
c:v=0
goto d
v:af=c-48
bE= *_i64(a,uint32(af))
*_i64(a,uint32(af))=bE|k&65535
bh=Fn13254(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(c-8))=775
*_i32(a,uint32(c-16))=bh
goto c
r:a7= *_i32(a,uint32(l0)+28)
s=c-48
*_i32(a,uint32(b)+108)=s
*_i32(a,uint32(b)+100)=l2
*_i32(a,uint32(b)+104)=b+128
*_i32(a,uint32(b)+96)=b+188
a8=Fn11538(m,a7,9285079,b+96)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8== -1{goto b
}
ba= *_i32(a,uint32(s))
if ba==28090144{goto w
}
x:H= *_i32(a,uint32(c-36))
if H!=0{goto y
}
z:I= *_i32(a,uint32(c-32))
if I==0{goto c
}
bd= *_i32(a,uint32(I))
*_i32(a,uint32(I))=bd+1
goto c
q:E=c-48
L=0
*_i64(a,uint32(E)+8)=L
*_i64(a,uint32(b)+176)=L
*_i64(a,uint32(E))=L
aV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+84))=c-40
*_i32(a,uint32(b+80))=E
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b)+76)=b+176
*_i32(a,uint32(b)+72)=b+184
*_i32(a,uint32(b)+64)=b+188
aW=Fn11538(m,aV,8794512,b- -64)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW== -1{goto b
}
bA= *_i64(a,uint32(b)+176)
if 5<=uint64(bA){goto A
}
aZ= *(*int32)(unsafe.Add(a,_consts[58]))
ab=b+128
if ab!=0{goto B
}
C: *(*int32)(unsafe.Add(a,_consts[59]))=aZ
*(*int32)(unsafe.Add(a,_consts[60]))=1
F=c-32
a0= *_i32(a,uint32(b)+184)
a1=Fn693(m,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(F))=a1
bC= *_i64(a,uint32(b+128))
*(*int64)(unsafe.Add(a,_consts[59]))=base.I64_rotl(bC,int64(32))
ac= *_i32(a,uint32(F))
if ac==0{goto b
}
bD= *_i64(a,uint32(b)+176)
*_u32(a,uint32(c-24))=uint32(bD)
r= *_i32(a,uint32(b)+184)
a3=int32(*_u8(a,uint32(r)+4))
if a3&64==0{goto D
}
G=ac
E: *_i32(a,uint32(c-28))=r
a6= *_i32(a,uint32(G)+24)
*_i32(a,uint32(G)+24)=a6+1
goto c
p: *_i32(a,uint32(b)+176)=0
aH= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+52)=l2
*_i32(a,uint32(b)+48)=b+188
*_i32(a,uint32(b)+56)=b+176
aI=Fn11538(m,aH,9602889,b+48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI== -1{goto b
}
aK= *_i32(a,uint32(b)+188)
aL= *_i32(a,uint32(aK))
d= *_i32(a,uint32(aL)+16)
g= *(*int32)(unsafe.Add(a,_consts[61]))
if d==g{v=d
goto d
}
aM=int32(*_u8(a,uint32(g)+16))
if aM&1!=0{goto F
}
R=d
G:n= *_i32(a,uint32(R)+8)
S=base.B2i32(n==g)
if n==g{o=S
goto g
}
if n!=0{R=n
goto G
}
o=S
g:T=o
H:if T!=0{v=d
goto d
}
U= *_i32(a,uint32(b)+176)
if U==0{goto I
}
e=Fn12028(m,U)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if e==0{goto k
}
if d!=e{goto J
}
K:aR= *_i32(a,uint32(e)+296)
if aR!=0{f=e
goto j
}
k:aS= *(*int32)(unsafe.Add(a,_consts[62]))
aT=Fn11970(m,aS,8952329,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
o: *_i64(a,uint32(b)+128)=1
aD= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=b+188
*_i32(a,uint32(b)+40)=b+128
aE=Fn11538(m,aD,8784391,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE== -1{goto b
}
k= *_i64(a,uint32(b)+128)
l=1
ap=2
if uint64(int64(uint64(k)>>(uint(l)%64))&l+k&l+int64(uint64(k)>>(uint(ap)%64))&l+int64(uint64(k)>>3)&l)<uint64(ap){goto v
}
Fn11511(m,2,9232062,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
n:y=c-40
*_i64(a,uint32(y))= -1
z=c-48
*_i64(a,uint32(z))=0
ay= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=y
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=b+188
az=Fn11538(m,ay,8792726,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az== -1{goto b
}
by= *_i64(a,uint32(z))
if by<0{goto L
}
bz= *_i64(a,uint32(y))
if-2<bz{goto c
}
Fn11511(m,3,9425809,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
L:Fn11511(m,2,9434711,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
F:O= *_i32(a,uint32(d)+312)
if O==0{goto M
}
aN= *_i32(a,uint32(d)+328)
A=aN
B=O-1
N:P= *_i32(a,uint32(A))
Q=base.B2i32(P==g)
if P==g{o=Q
goto g
}
if B!=0{A=A+4
B=B-1
goto N
}
o=Q
goto g
M:T=0
goto H
I:f=d
goto j
J:aP=int32(*_u8(a,uint32(e)+16))
if aP&1!=0{goto O
}
Y=d
P:p= *_i32(a,uint32(Y)+8)
Z=base.B2i32(p==e)
if p==e{q=Z
goto h
}
if p!=0{Y=p
goto P
}
q=Z
h:aa=q
Q:if aa==0{goto k
}
goto K
O:V= *_i32(a,uint32(d)+312)
if V==0{goto R
}
aQ= *_i32(a,uint32(d)+328)
C=aQ
D=V-1
S:W= *_i32(a,uint32(C))
X=base.B2i32(W==e)
if W==e{q=X
goto h
}
if D!=0{C=C+4
D=D-1
goto S
}
q=X
goto h
R:aa=0
goto Q
A:Fn11511(m,3,9308829,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
B:bB= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(ab))=base.I64_rotl(bB,int64(32))
goto C
D:a4= *_i32(a,uint32(r))
*_i32(a,uint32(r))=a4+1
a5= *_i32(a,uint32(F))
G=a5
goto E
w:ad=Fn11446(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ae= *_i32(a,uint32(s))
base.MemoryCopy(m,ad,ae,int32(156))
*_i32(a,uint32(ae)+8)=0
*_i32(a,uint32(s))=ad
goto x
y:bc= *_i32(a,uint32(H))
*_i32(a,uint32(H))=bc+1
goto z
s:ag= *_i32(a,uint32(f)+312)
if ag==0{goto T
}
bk= *_i32(a,uint32(f)+328)
J=bk
K=ag-1
U:ah= *_i32(a,uint32(J))
ai=base.B2i32(ah==h)
if ah==h{u=ai
goto f
}
if K!=0{J=J+4
K=K-1
goto U
}
u=ai
goto f
T:al=0
goto u
}
func Fn10109(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aU,cw,b,cx,g,h,cy,cz,aV,cA,aW,r,cB,ai,aX,cC int32
var cD,aY,cE,aZ,s,cF,aj,a0,ak,cG,cH,a1,t,cI,al,a2 int32
var a3,cJ,am,J,cK,K,Y,cL,a4,cM,an,a5,cN,ao,a6,cO int32
var i,j,cP,cQ,a7,cR,a8,u,cS,ap,a9,cT,cU,ba,cV,bb int32
var v,cW,aq,bc,ar,cX,cY,bd,w,cZ,as,be,bf,c0,at,L int32
var c1,N,Z,c2,bg,c3,au,bh,c4,av,bi,c5,bj,c6,c7,c8 int32
var k,bk,c9,da,db,O,aa,aw,bl,dc,dd,l,ax,P,ab,ay int32
var bm,de,df,Q,bn,az,bo,dg,bp,bq,dh,di,dj,br,dk,bs int32
var dl,aA,bt,bu,d,bv,bw,bx,c,R,by,bz,ac,S,x,bA int32
var bB,bC,f,aB,bD,dm,bE,bF,dn,bG,do,dp,bH,dq,bI,dr int32
var ds,bJ,dt,du,T,bK,bL,bM,bN,ad,U,ae,dv,af,n,o int32
var dw,dx,bO,dy,bP,y,dz,aC,bQ,dA,dB,bR,dC,bS,z,dD int32
var aD,bT,aE,dE,dF,bU,A,dG,aF,bV,aG,dH,dI,V,ag,dJ int32
var bW,dK,aH,bX,dL,aI,bY,bZ,aJ,e,dM,dN,dO,dP,dQ,b0 int32
var B,dR,aK,b1,C,D,b2,b3,dS,dT,dU,b4,dV,dW,b5,dX int32
var dY,dZ,d0,b6,E,d1,aL,b7,d2,b8,d3,b9,d4,d5,d6,ca int32
var F,d7,aM,cb,p,q,d8,d9,cc,ea,cd,G,eb,aN,ce,ec int32
var ed,cf,ee,cg,H,ef,aO,ch,aP,eg,eh,ci,I,ei,aQ,cj int32
var ck,ej,aR,W,ek,X,ah,el,cl,em,aS,cm,en,aT,cn int32
var co,cp,cq,cr,cs,ct,cu,cv int64
_=dS
aU=0
cw=m.G0
b=cw-128
m.G0=b
*_i32(a,uint32(b)+124)=aU
cx= *_i32(a,uint32(l2)+52)
if cx==aU{goto r
}
cO= *_i32(a,uint32(l2)+104)
if cO==0{goto s
}
c5= *_i32(a,uint32(l1)+8)
bj= *_i32(a,uint32(l2)+12)
if bj!=0{goto t
}
k=0
u:bk= *_i32(a,uint32(l2)+8)
if bk==0{goto h
}
c9= *_i32(a,uint32(bk)+8)
da=Fn37981(m,c9,0,10)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{goto h
}
bp=28089216
v: *(*int32)(unsafe.Add(a,_consts[63]))=bp
bq= *_i32(a,uint32(l2)+60)
if bq!=0{goto w
}
br=0
x:dk= *_i32(a,uint32(c5)+28)
*_i32(a,uint32(dk))=br
bs= *_i32(a,uint32(l2)+104)
dl= *_i32(a,uint32(bs)+8)
aA= *_i32(a,uint32(bs))
bt=b+124
bu=0
d=Fn38022(m,aA+1)
a=m.M
bv= *_i32(a,uint32(bt))
if aA!=0{goto y
}
bM=bv
bN=bu
z:ad=bM
U=0
ae=bN
i:if ae&3==1{goto b
}
if U!=0{goto A
}
B: *_i32(a,uint32(bt))=ad
dv=0
*_u8(a,uint32(ad+d))=uint8(dv)
af=d
C:if af==0{goto D
}
bZ=9844351
aJ= *_i32(a,uint32(l2)+76)
if aJ==0{C=bZ
D=aJ
goto c
}
e= *_i32(a,uint32(aJ)+8)
dM=Fn37990(m,e,8787396)
a=m.M
if dM==0{goto E
}
dN=Fn37990(m,e,8482294)
a=m.M
if dN==0{goto F
}
dO=Fn37990(m,e,8524692)
a=m.M
if dO==0{goto G
}
dP=Fn37990(m,e,8850815)
a=m.M
if dP==0{goto H
}
dQ= *_i32(a,uint32(l0))
b0=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+4)=7
*_i32(a,uint32(B))=8546690
dR=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(B)+16)=b0
*_i32(a,uint32(B)+12)=b0
*_i32(a,uint32(B)+8)=dR
aK=dQ+8
I:b1= *_i32(a,uint32(aK))
if b1!=0{aK=b1+12
goto I
}
*_i32(a,uint32(aK))=B
C=bZ
D=e
c:b2=0
b3=base.B2i32(k<=b2)
if b3==b2{goto J
}
b4=D
K:dV= *_i32(a,uint32(l2)+52)
dW= *_i32(a,uint32(dV)+8)
*_i32(a,uint32(b)+88)=af
*_i32(a,uint32(b)+84)=C
*_i32(a,uint32(b)+80)=dW
b5=Fn9949(m,8612918,b+80)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=Fn10052(m,b5,b+104,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if b3==0{goto L
}
M:Fn38023(m,b5)
a=m.M
Fn38023(m,af)
a=m.M
if dY==0{goto N
}
d2=int32(*_u8(a,uint32(b)+113))
if d2==0{goto j
}
b8= *_i32(a,uint32(b)+104)
d3= *_i32(a,uint32(b8))
b9=d3-1
*_i32(a,uint32(b8))=b9
if b9!=0{goto j
}
d4= *_i32(a,uint32(b)+104)
Fn13802(m,d4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
j:d6= *_i32(a,uint32(l0))
ca=0
F=Fn38022(m,20)
a=m.M
*_i32(a,uint32(F)+4)=7
*_i32(a,uint32(F))=8546690
d7=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(F)+16)=ca
*_i32(a,uint32(F)+12)=ca
*_i32(a,uint32(F)+8)=d7
aM=d6+8
O:cb= *_i32(a,uint32(aM))
if cb!=0{aM=cb+12
goto O
}
*_i32(a,uint32(aM))=F
d:m.G0=b+128
return
r:g=Fn38022(m,24)
a=m.M
co=0
*_i64(a,uint32(g)+4)=co
*_i32(a,uint32(g))=8649546
*_i64(a,uint32(g)+12)=co
*_i32(a,uint32(g)+20)=0
h=Fn38022(m,24)
a=m.M
cp=0
*_i64(a,uint32(h)+4)=cp
*_i32(a,uint32(h))=8965495
*_i64(a,uint32(h)+12)=cp
*_i32(a,uint32(h)+20)=0
cy= *_i32(a,uint32(l0))
cz= *(*int32)(unsafe.Add(a,_consts[64]))
aV= *_i32(a,uint32(cz<<2)+uint32(_consts[65]))
cA=Fn37997(m,aV)
a=m.M
aW=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=6
*_i32(a,uint32(r))=8530283
cB=Fn9952(m,aV,cA)
a=m.M
*_i32(a,uint32(r)+16)=aW
*_i32(a,uint32(r)+12)=aW
*_i32(a,uint32(r)+8)=cB
ai=cy+8
P:aX= *_i32(a,uint32(ai))
if aX!=0{ai=aX+12
goto P
}
*_i32(a,uint32(ai))=r
cC= *_i32(a,uint32(l0))
cD= *(*int32)(unsafe.Add(a,_consts[66]))
aY= *_i32(a,uint32(cD<<2)+uint32(_consts[67]))
cE=Fn37997(m,aY)
a=m.M
aZ=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=6
*_i32(a,uint32(s))=8711517
cF=Fn9952(m,aY,cE)
a=m.M
*_i32(a,uint32(s)+16)=aZ
*_i32(a,uint32(s)+12)=aZ
*_i32(a,uint32(s)+8)=cF
aj=cC+8
Q:a0= *_i32(a,uint32(aj))
if a0!=0{aj=a0+12
goto Q
}
*_i32(a,uint32(aj))=s
*_i32(a,uint32(b))=3
ak=Fn9949(m,8447544,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn37997(m,ak)
a=m.M
a1=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=4
*_i32(a,uint32(t))=8984818
cI=Fn9952(m,ak,cH)
a=m.M
*_i32(a,uint32(t)+16)=a1
*_i32(a,uint32(t)+12)=a1
*_i32(a,uint32(t)+8)=cI
Fn38023(m,ak)
a=m.M
al=g+8
R:a2= *_i32(a,uint32(al))
if a2!=0{al=a2+12
goto R
}
*_i32(a,uint32(al))=t
a3=8561648
cJ=Fn37997(m,a3)
a=m.M
am=cJ+1
J=Fn38022(m,am)
a=m.M
if J==0{goto k
}
if am==0{goto k
}
base.MemoryCopy(m,J,a3,am)
k:cK=Fn37997(m,J)
a=m.M
K=Fn38022(m,16)
a=m.M
*_i64(a,uint32(K)+4)=1
Y= *_i32(a,uint32(h)+4)
if Y!=0{goto S
}
T: *_i32(a,uint32(K)+12)=cK
*_i32(a,uint32(K))=J
*_i32(a,uint32(h)+4)=K
cM=Fn38006(m,J,9357596)
a=m.M
if cM!=0{goto U
}
V:an=g+12
W:a5= *_i32(a,uint32(an))
if a5!=0{an=a5+16
goto W
}
*_i32(a,uint32(an))=h
cN= *_i32(a,uint32(l0))
ao=cN+12
X:a6= *_i32(a,uint32(ao))
if a6!=0{ao=a6+16
goto X
}
*_i32(a,uint32(ao))=g
goto d
a:return
S:cL= *_i32(a,uint32(Y)+4)
if cL==0{goto l
}
a4= *_i32(a,uint32(Y))
if a4==0{goto l
}
Fn38023(m,a4)
a=m.M
l:Fn38023(m,Y)
a=m.M
goto T
U: *_i32(a,uint32(K)+8)=1
goto V
s:i=Fn38022(m,24)
a=m.M
cq=0
*_i64(a,uint32(i)+4)=cq
*_i32(a,uint32(i))=8649546
*_i64(a,uint32(i)+12)=cq
*_i32(a,uint32(i)+20)=0
j=Fn38022(m,24)
a=m.M
cr=0
*_i64(a,uint32(j)+4)=cr
*_i32(a,uint32(j))=8965495
*_i64(a,uint32(j)+12)=cr
*_i32(a,uint32(j)+20)=0
cP= *_i32(a,uint32(l0))
cQ= *(*int32)(unsafe.Add(a,_consts[64]))
a7= *_i32(a,uint32(cQ<<2)+uint32(_consts[65]))
cR=Fn37997(m,a7)
a=m.M
a8=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=6
*_i32(a,uint32(u))=8530283
cS=Fn9952(m,a7,cR)
a=m.M
*_i32(a,uint32(u)+16)=a8
*_i32(a,uint32(u)+12)=a8
*_i32(a,uint32(u)+8)=cS
ap=cP+8
Y:a9= *_i32(a,uint32(ap))
if a9!=0{ap=a9+12
goto Y
}
*_i32(a,uint32(ap))=u
cT= *_i32(a,uint32(l0))
cU= *(*int32)(unsafe.Add(a,_consts[66]))
ba= *_i32(a,uint32(cU<<2)+uint32(_consts[67]))
cV=Fn37997(m,ba)
a=m.M
bb=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=6
*_i32(a,uint32(v))=8711517
cW=Fn9952(m,ba,cV)
a=m.M
*_i32(a,uint32(v)+16)=bb
*_i32(a,uint32(v)+12)=bb
*_i32(a,uint32(v)+8)=cW
aq=cT+8
Z:bc= *_i32(a,uint32(aq))
if bc!=0{aq=bc+12
goto Z
}
*_i32(a,uint32(aq))=v
*_i32(a,uint32(b)+16)=3
ar=Fn9949(m,8447544,b+16)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=Fn37997(m,ar)
a=m.M
bd=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=4
*_i32(a,uint32(w))=8984818
cZ=Fn9952(m,ar,cY)
a=m.M
*_i32(a,uint32(w)+16)=bd
*_i32(a,uint32(w)+12)=bd
*_i32(a,uint32(w)+8)=cZ
Fn38023(m,ar)
a=m.M
as=i+8
aa:be= *_i32(a,uint32(as))
if be!=0{as=be+12
goto aa
}
*_i32(a,uint32(as))=w
bf=8561648
c0=Fn37997(m,bf)
a=m.M
at=c0+1
L=Fn38022(m,at)
a=m.M
if L==0{goto m
}
if at==0{goto m
}
base.MemoryCopy(m,L,bf,at)
m:c1=Fn37997(m,L)
a=m.M
N=Fn38022(m,16)
a=m.M
*_i64(a,uint32(N)+4)=1
Z= *_i32(a,uint32(j)+4)
if Z!=0{goto ab
}
ac: *_i32(a,uint32(N)+12)=c1
*_i32(a,uint32(N))=L
*_i32(a,uint32(j)+4)=N
c3=Fn38006(m,L,9357596)
a=m.M
if c3!=0{goto ad
}
ae:au=i+12
af:bh= *_i32(a,uint32(au))
if bh!=0{au=bh+16
goto af
}
*_i32(a,uint32(au))=j
c4= *_i32(a,uint32(l0))
av=c4+12
ag:bi= *_i32(a,uint32(av))
if bi!=0{av=bi+16
goto ag
}
*_i32(a,uint32(av))=i
goto d
ab:c2= *_i32(a,uint32(Z)+4)
if c2==0{goto n
}
bg= *_i32(a,uint32(Z))
if bg==0{goto n
}
Fn38023(m,bg)
a=m.M
n:Fn38023(m,Z)
a=m.M
goto ac
ad: *_i32(a,uint32(N)+8)=1
goto ae
t:c6= *_i32(a,uint32(bj)+8)
c7=Fn37981(m,c6,0,10)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
k=c7
goto u
ah:p=Fn38022(m,24)
a=m.M
cu=0
*_i64(a,uint32(p)+4)=cu
*_i32(a,uint32(p))=8649546
*_i64(a,uint32(p)+12)=cu
*_i32(a,uint32(p)+20)=0
q=Fn38022(m,24)
a=m.M
cv=0
*_i64(a,uint32(q)+4)=cv
*_i32(a,uint32(q))=8965495
*_i64(a,uint32(q)+12)=cv
*_i32(a,uint32(q)+20)=0
d8= *_i32(a,uint32(l0))
d9= *(*int32)(unsafe.Add(a,_consts[64]))
cc= *_i32(a,uint32(d9<<2)+uint32(_consts[65]))
ea=Fn37997(m,cc)
a=m.M
cd=0
G=Fn38022(m,20)
a=m.M
*_i32(a,uint32(G)+4)=6
*_i32(a,uint32(G))=8530283
eb=Fn9952(m,cc,ea)
a=m.M
*_i32(a,uint32(G)+16)=cd
*_i32(a,uint32(G)+12)=cd
*_i32(a,uint32(G)+8)=eb
aN=d8+8
ai:ce= *_i32(a,uint32(aN))
if ce!=0{aN=ce+12
goto ai
}
*_i32(a,uint32(aN))=G
ec= *_i32(a,uint32(l0))
ed= *(*int32)(unsafe.Add(a,_consts[66]))
cf= *_i32(a,uint32(ed<<2)+uint32(_consts[67]))
ee=Fn37997(m,cf)
a=m.M
cg=0
H=Fn38022(m,20)
a=m.M
*_i32(a,uint32(H)+4)=6
*_i32(a,uint32(H))=8711517
ef=Fn9952(m,cf,ee)
a=m.M
*_i32(a,uint32(H)+16)=cg
*_i32(a,uint32(H)+12)=cg
*_i32(a,uint32(H)+8)=ef
aO=ec+8
aj:ch= *_i32(a,uint32(aO))
if ch!=0{aO=ch+12
goto aj
}
*_i32(a,uint32(aO))=H
*_i32(a,uint32(b)+32)=301
aP=Fn9949(m,8447544,b+32)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=Fn37997(m,aP)
a=m.M
ci=0
I=Fn38022(m,20)
a=m.M
*_i32(a,uint32(I)+4)=4
*_i32(a,uint32(I))=8984818
ei=Fn9952(m,aP,eh)
a=m.M
*_i32(a,uint32(I)+16)=ci
*_i32(a,uint32(I)+12)=ci
*_i32(a,uint32(I)+8)=ei
Fn38023(m,aP)
a=m.M
aQ=p+8
ak:cj= *_i32(a,uint32(aQ))
if cj!=0{aQ=cj+12
goto ak
}
*_i32(a,uint32(aQ))=I
ck=9018704
ej=Fn37997(m,ck)
a=m.M
aR=ej+1
W=Fn38022(m,aR)
a=m.M
if W==0{goto o
}
if aR==0{goto o
}
base.MemoryCopy(m,W,ck,aR)
o:ek=Fn37997(m,W)
a=m.M
X=Fn38022(m,16)
a=m.M
*_i64(a,uint32(X)+4)=1
ah= *_i32(a,uint32(q)+4)
if ah!=0{goto al
}
am: *_i32(a,uint32(X)+12)=ek
*_i32(a,uint32(X))=W
*_i32(a,uint32(q)+4)=X
em=Fn38006(m,W,9357596)
a=m.M
if em!=0{goto an
}
ao:aS=p+12
ap:cm= *_i32(a,uint32(aS))
if cm!=0{aS=cm+16
goto ap
}
*_i32(a,uint32(aS))=q
en= *_i32(a,uint32(l0))
aT=en+12
aq:cn= *_i32(a,uint32(aT))
if cn!=0{aT=cn+16
goto aq
}
*_i32(a,uint32(aT))=p
goto d
h:O=0
if k<O{l=O
goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[68]))
if aa==0{l=O
goto e
}
aw= *_i32(a,uint32(aa)+4)
if uint32(aw)<=uint32(k){l=O
goto e
}
bl=aw+(k^ -1)
if uint32(aw)<=uint32(bl){l=O
goto e
}
dc= *_i32(a,uint32(aa)+12)
dd= *_i32(a,uint32(aa)+8)
l=dc+dd*bl
e:if l==0{goto ah
}
ax=k-1
P=0
if ax<P{Q=P
goto f
}
ab= *(*int32)(unsafe.Add(a,_consts[68]))
if ab==0{Q=P
goto f
}
ay= *_i32(a,uint32(ab)+4)
if uint32(ay)<=uint32(ax){Q=P
goto f
}
bm=ay+(ax^ -1)
if uint32(ay)<=uint32(bm){Q=P
goto f
}
de= *_i32(a,uint32(ab)+12)
df= *_i32(a,uint32(ab)+8)
Q=de+df*bm
f:if k<=0{goto ar
}
bn=Q+48
as:az= *_i32(a,uint32(bn))
*(*int32)(unsafe.Add(a,_consts[69]))=az
if az!=0{goto at
}
bo=0
au: *(*int32)(unsafe.Add(a,_consts[70]))=bo
*(*int32)(unsafe.Add(a,_consts[71]))=l
dg= *_i32(a,uint32(l)+44)
bp=dg
goto v
ar:bn=28089392
goto as
at:bo=az+16
goto au
w:dh= *_i32(a,uint32(bq)+8)
di=Fn37981(m,dh,0,10)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
br=di
goto x
b:Fn38023(m,d)
a=m.M
af=0
goto C
y:bw=dl
bx=aA
c=bv
R=bu
av:by=bw
bz=bx
ac=0
aw:S=by
x=1-bz
ax:bA=int32(*_u8(a,uint32(S)))
if bA==61{goto ay
}
f=int32(*_u16(a,uint32(bA<<1)+uint32(_consts[72])))
if f==65535{goto az
}
if f==65534{goto b
}
if ac!=0{goto b
}
switch R&3-1{case 0:goto aA
case 1:goto aB
case 2:goto aC
default:}
dm=f<<2
*_u8(a,uint32(c+d))=uint8(dm)
T=c
g:bK=1
bL=R+bK
if x!=0{bw=S+bK
bx=0-x
c=T
R=bL
goto av
}
bM=T
bN=bL
goto z
ay:bB=1
bC=ac+bB
if x!=0{by=S+bB
bz=0-x
ac=bC
goto aw
}
ad=c
U=bC
ae=R
goto i
az:aB=1
bD=x+aB
if bD==aB{ad=c
U=ac
ae=R
goto i
}
S=S+aB
x=bD
goto ax
aC:bJ=c+d
dt=int32(*_u8(a,uint32(bJ)))
du=dt|f
*_u8(a,uint32(bJ))=uint8(du)
T=c+1
goto g
aB:bH=c+1
dq=f<<6
*_u8(a,uint32(d+bH))=uint8(dq)
bI=c+d
dr=int32(*_u8(a,uint32(bI)))
ds=dr|int32(uint32(f)>>2)
*_u8(a,uint32(bI))=uint8(ds)
T=bH
goto g
aA:bE=c+1
bF=4
dn=f<<(uint(bF)%32)
*_u8(a,uint32(d+bE))=uint8(dn)
bG=c+d
do=int32(*_u8(a,uint32(bG)))
dp=do|int32(uint32(f)>>(uint(bF)%32))
*_u8(a,uint32(bG))=uint8(dp)
T=bE
goto g
A:if 2<uint32(U){goto b
}
if(U+ae)&3!=0{goto b
}
goto B
D:n=Fn38022(m,24)
a=m.M
cs=0
*_i64(a,uint32(n)+4)=cs
*_i32(a,uint32(n))=8649546
*_i64(a,uint32(n)+12)=cs
*_i32(a,uint32(n)+20)=0
o=Fn38022(m,24)
a=m.M
ct=0
*_i64(a,uint32(o)+4)=ct
*_i32(a,uint32(o))=8965495
*_i64(a,uint32(o)+12)=ct
*_i32(a,uint32(o)+20)=0
dw= *_i32(a,uint32(l0))
dx= *(*int32)(unsafe.Add(a,_consts[64]))
bO= *_i32(a,uint32(dx<<2)+uint32(_consts[65]))
dy=Fn37997(m,bO)
a=m.M
bP=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=6
*_i32(a,uint32(y))=8530283
dz=Fn9952(m,bO,dy)
a=m.M
*_i32(a,uint32(y)+16)=bP
*_i32(a,uint32(y)+12)=bP
*_i32(a,uint32(y)+8)=dz
aC=dw+8
aD:bQ= *_i32(a,uint32(aC))
if bQ!=0{aC=bQ+12
goto aD
}
*_i32(a,uint32(aC))=y
dA= *_i32(a,uint32(l0))
dB= *(*int32)(unsafe.Add(a,_consts[66]))
bR= *_i32(a,uint32(dB<<2)+uint32(_consts[67]))
dC=Fn37997(m,bR)
a=m.M
bS=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=6
*_i32(a,uint32(z))=8711517
dD=Fn9952(m,bR,dC)
a=m.M
*_i32(a,uint32(z)+16)=bS
*_i32(a,uint32(z)+12)=bS
*_i32(a,uint32(z)+8)=dD
aD=dA+8
aE:bT= *_i32(a,uint32(aD))
if bT!=0{aD=bT+12
goto aE
}
*_i32(a,uint32(aD))=z
*_i32(a,uint32(b)+64)=206
aE=Fn9949(m,8447544,b- -64)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF=Fn37997(m,aE)
a=m.M
bU=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=4
*_i32(a,uint32(A))=8984818
dG=Fn9952(m,aE,dF)
a=m.M
*_i32(a,uint32(A)+16)=bU
*_i32(a,uint32(A)+12)=bU
*_i32(a,uint32(A)+8)=dG
Fn38023(m,aE)
a=m.M
aF=n+8
aF:bV= *_i32(a,uint32(aF))
if bV!=0{aF=bV+12
goto aF
}
*_i32(a,uint32(aF))=A
*_i32(a,uint32(b)+52)=8884630
*_i32(a,uint32(b)+48)=8984604
aG=Fn9949(m,8623275,b+48)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=Fn37997(m,aG)
a=m.M
V=Fn38022(m,16)
a=m.M
*_i64(a,uint32(V)+4)=1
ag= *_i32(a,uint32(o)+4)
if ag!=0{goto aG
}
aH: *_i32(a,uint32(V)+12)=dI
*_i32(a,uint32(V))=aG
*_i32(a,uint32(o)+4)=V
dK=Fn38006(m,aG,9357596)
a=m.M
if dK!=0{goto aI
}
aJ:aH=n+12
aK:bX= *_i32(a,uint32(aH))
if bX!=0{aH=bX+16
goto aK
}
*_i32(a,uint32(aH))=o
dL= *_i32(a,uint32(l0))
aI=dL+12
aL:bY= *_i32(a,uint32(aI))
if bY!=0{aI=bY+16
goto aL
}
*_i32(a,uint32(aI))=n
goto d
aG:dJ= *_i32(a,uint32(ag)+4)
if dJ==0{goto p
}
bW= *_i32(a,uint32(ag))
if bW==0{goto p
}
Fn38023(m,bW)
a=m.M
p:Fn38023(m,ag)
a=m.M
goto aH
aI: *_i32(a,uint32(V)+8)=1
goto aJ
E:C=9716896
D=e
goto c
F:C=9716837
D=e
goto c
G:C=9716887
D=e
goto c
H:C=9716904
D=e
goto c
J:dS=28089392
dT= *(*int32)(unsafe.Add(a,_consts[31]))
dU= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[31]))=dU
b4=dT
goto K
L: *(*int32)(unsafe.Add(a,_consts[31]))=b4
goto M
N:d0= *_i32(a,uint32(l0))
b6=0
E=Fn38022(m,20)
a=m.M
*_i32(a,uint32(E)+4)=7
*_i32(a,uint32(E))=8546690
d1=Fn9952(m,9436744,1)
a=m.M
*_i32(a,uint32(E)+16)=b6
*_i32(a,uint32(E)+12)=b6
*_i32(a,uint32(E)+8)=d1
aL=d0+8
aM:b7= *_i32(a,uint32(aL))
if b7!=0{aL=b7+12
goto aM
}
*_i32(a,uint32(aL))=E
goto d
al:el= *_i32(a,uint32(ah)+4)
if el==0{goto q
}
cl= *_i32(a,uint32(ah))
if cl==0{goto q
}
Fn38023(m,cl)
a=m.M
q:Fn38023(m,ah)
a=m.M
goto am
an: *_i32(a,uint32(X)+8)=1
goto ao
}
func Fn10554(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,i,R,s,t,u,e,S,T,U,V,v,w,j,x,y int32
var W,X,z,k,Y,A,B,l,Z,n,C,f,aa,D,ab,E int32
var g,h,ac,ad,ae,af,ag,c,ah,F,ai,G,o,aj,ak,H int32
var p,I,al,am,J,K,L,q,N,O,P,an,Q,r,ao,ap int32
var b int32
_=ac
d=2
switch l0-d{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:b=d
goto b
case 7:goto l
case 8:goto m
case 9:goto n
case 10:goto c
case 11:goto o
case 12:goto p
default:}
i=0
if l2-l1<2{b=i
goto b
}
R=int32(*_u8(a,uint32(l1)))
if 88<uint32((R+95)&255){b=i
goto b
}
s=int32(*_u8(a,uint32(l1)+1))
if uint32((s+-64)&255)<63{goto q
}
t=s&255
if uint32(t)<161{b=i
goto b
}
if t!=255{goto r
}
u=0
s:return u
a:return 0
b:return b
c:b=4
goto b
p:O=0
P=l2-l1
if P<2{b=O
goto b
}
an=int32(*_u8(a,uint32(l1)))
if uint32((an+1)&255)<130{b=O
goto b
}
Q=2
r=int32(*_i8(a,uint32(l1)+1))
if r< -1{b=Q
goto b
}
if 192<uint32((r-127)&255){b=Q
goto b
}
if uint32(P)<4{goto a
}
if 9<uint32((r-48)&255){goto a
}
ao=int32(*_u8(a,uint32(l1)+2))
if uint32((ao+1)&255)<130{goto a
}
ap=int32(*_u8(a,uint32(l1)+3))
if 10<=uint32((ap-48)&255){goto a
}
goto c
o:K=int32(*_u8(a,uint32(l1)))
if 31<=uint32((K+127)&255){goto t
}
if l2-l1<2{goto a
}
u:q=int32(*_u8(a,uint32(l1)+1))
if uint32((q+-64)&255)<63{b=2
goto b
}
if 0<=base.I32_extend8_s(q){goto a
}
if uint32(q&255)<253{goto v
}
N=0
w:return N
n:p=0
I=l1+2
if uint32(l2)<uint32(I){b=p
goto b
}
al=int32(*_u8(a,uint32(l1)))
switch al&252-216{case 0:goto x
default:case 4:b=p
goto b
}
return 2
m:if uint32(l2)<=uint32(l1){goto a
}
c=int32(*_u8(a,uint32(l1)))
if uint32(c)<194{goto a
}
if uint32(c)<=223{goto y
}
if uint32(c)<=239{goto z
}
if 244<uint32(c){goto a
}
if uint32(l2)<uint32(l1+4){goto a
}
o=int32(*_i8(a,uint32(l1)+1))
if-65<o{goto a
}
aj=int32(*_i8(a,uint32(l1)+2))
if-65<aj{goto a
}
ak=int32(*_i8(a,uint32(l1)+3))
if-65<ak{goto a
}
if base.B2i32(c==240)&base.B2i32(uint32(o)<4294967184)!=0{goto a
}
H=4
if c!=244{b=H
goto b
}
if uint32(o)<4294967184{b=H
goto b
}
goto a
l:g=int32(*_i8(a,uint32(l1)))
if 0<=g{goto a
}
h=l2-l1
ac=base.B2i32(h<2)
if h<2{goto d
}
if 93<uint32((g+95)&255){goto d
}
ad=int32(*_u8(a,uint32(l1)+1))
if uint32((ad+1)&255)<162{goto a
}
return 2
k:if uint32(l2)<=uint32(l1){goto a
}
f=int32(*_u8(a,uint32(l1)))
if uint32(f)<194{goto a
}
if uint32(f)<=223{goto A
}
if 239<uint32(f){goto a
}
if uint32(l2)<uint32(l1+3){goto a
}
D=int32(*_i8(a,uint32(l1)+1))
if-65<D{goto a
}
ab=int32(*_i8(a,uint32(l1)+2))
if-65<ab{goto a
}
E=3
if f!=224{b=E
goto b
}
if uint32(D)<=4294967199{goto a
}
b=E
goto b
j:l=0
if l2-l1<2{b=l
goto b
}
Z=int32(*_u8(a,uint32(l1)))
if 125<uint32((Z+127)&255){b=l
goto b
}
n=int32(*_i8(a,uint32(l1)+1))
if uint32((n+-64)&255)<63{goto B
}
if 0<=n{b=l
goto b
}
if n!= -1{goto C
}
C=0
D:return C
i:k=0
if l2-l1<2{b=k
goto b
}
Y=int32(*_u8(a,uint32(l1)))
if 86<uint32((Y+95)&255){b=k
goto b
}
A=int32(*_u8(a,uint32(l1)+1))
if uint32(A)<161{b=k
goto b
}
if A!=255{goto E
}
B=0
F:return B
h:y=0
if l2-l1<2{b=y
goto b
}
W=int32(*_i8(a,uint32(l1)))
if 0<=W{b=y
goto b
}
X=int32(*_u8(a,uint32(l1)+1))
if 162<=uint32((X+1)&255){goto G
}
z=0
H:return z
g:v=int32(*_u8(a,uint32(l1)))
if 31<=uint32((v+127)&255){goto I
}
if l2-l1<2{goto a
}
J:j=int32(*_u8(a,uint32(l1)+1))
if uint32((j+-64)&255)<63{b=2
goto b
}
if 0<=base.I32_extend8_s(j){goto a
}
if uint32(j&255)<253{goto K
}
x=0
L:return x
f:e=int32(*_i8(a,uint32(l1)))
if 0<=e{goto a
}
if 162<=uint32((e+1)&255){goto M
}
if e== -114{goto N
}
if l2-l1<3{goto a
}
if e!= -113{goto a
}
U=int32(*_u8(a,uint32(l1)+1))
if uint32((U+1)&255)<162{goto a
}
V=int32(*_u8(a,uint32(l1)+2))
if uint32((V+1)&255)<162{goto a
}
return 3
q:return 2
r:u=2
goto s
M:S=int32(*_u8(a,uint32(l1)+1))
if uint32((S+1)&255)<162{goto a
}
b=2
goto b
N:T=int32(*_u8(a,uint32(l1)+1))
if 63<=uint32((T+95)&255){goto a
}
b=2
goto b
I:w=0
if l2-l1<2{b=w
goto b
}
if uint32((v+32)&255)<29{goto J
}
b=w
goto b
K:x=2
goto L
G:z=2
goto H
E:B=2
goto F
B:return 2
C:C=2
goto D
A:if uint32(l2)<uint32(l1+2){goto a
}
aa=int32(*_i8(a,uint32(l1)+1))
if-64<=aa{goto a
}
b=d
goto b
d:if h<2{goto e
}
if g!= -114{goto e
}
ae=int32(*_u8(a,uint32(l1)+1))
if 63<=uint32((ae+95)&255){goto a
}
return 2
e:if h<3{goto a
}
if g!= -113{goto a
}
af=int32(*_u8(a,uint32(l1)+1))
if uint32((af+1)&255)<162{goto a
}
ag=int32(*_u8(a,uint32(l1)+2))
if uint32((ag+1)&255)<162{goto a
}
return 3
y:if uint32(l2)<uint32(l1+2){goto a
}
ah=int32(*_i8(a,uint32(l1)+1))
if-64<=ah{goto a
}
b=d
goto b
z:if uint32(l2)<uint32(l1+3){goto a
}
F=int32(*_i8(a,uint32(l1)+1))
if-65<F{goto a
}
ai=int32(*_i8(a,uint32(l1)+2))
if-65<ai{goto a
}
G=3
if c!=224{b=G
goto b
}
if uint32(F)<=4294967199{goto a
}
b=G
goto b
x:if uint32(l2)<uint32(l1+4){b=p
goto b
}
am=int32(*_u8(a,uint32(I)))
if am&252==220{goto O
}
J=0
P:return J
O:J=4
goto P
t:L=0
if l2-l1<2{b=L
goto b
}
if uint32((K+32)&255)<29{goto u
}
b=L
goto b
v:N=2
goto w
}
func Fn11856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,i,g,e,aa,s,ab,ac,E,c,b,ad,A,B,ae,j int32
var af,F,G,t,ag,H,u,ah,I,J,K,L,N,ai,aj,O int32
var k,ak,al,am,an,v,ao,ap,aq,ar,w,as,at,au,av,aw int32
var h,P,Q,R,ax,ay,az,aA,aB,aC,aD,f,aE,aF,aG,aH int32
var aI,S,l,n,aJ,T,aK,x,aL,U,aM,o,aN,aO,aP,y int32
var aQ,V,aR,aS,p,aT,aU,q,aV,aW,W,aX,aY,z,C,D int32
var aZ,a0,a1,a2,r,a3,X,d,Y int32
var a4 int64
_,_=aH,a1
Z=m.G0
i=Z-16
m.G0=i
g= *(*int32)(unsafe.Add(a,_consts[73]))
e= *(*int32)(unsafe.Add(a,_consts[74]))
aa=int32(*_u16(a,uint32(l1)+2))
switch aa-347{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
default:}
a4=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(l0))=a4
d=4
b: *_i32(a,uint32(l0)+8)=d
Y=1
x:m.G0=i+16
return Y
d: *_i32(a,uint32(l0))=r
a3=int32(*_u8(a,uint32(r)+4))
if a3&64!=0{goto y
}
X=262
z:d=X
goto b
i:if V&255!=46{r=b
goto d
}
aR=int32(*_u8(a,uint32(b)+4))
if aR&64!=0{goto j
}
aS= *_i32(a,uint32(b))
if aS!=1{goto j
}
p=Fn11467(m,b,1,4096,24)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
*_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+16)=4096
aU= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=aU& -513
z=p
A:C=z+20
D= *(*int32)(unsafe.Add(a,_consts[75]))
if C==0{goto B
}
a0=Fn37997(m,D)
a=m.M
if 4096<uint32(a0+1){goto C
}
a1=Fn37991(m,C,D)
a=m.M
e:a2=Fn37997(m,C)
a=m.M
*_i32(a,uint32(z)+16)=a2
r=z
goto d
f:aQ=0
*_u8(a,uint32(b)+21)=uint8(aQ)
*_u8(a,uint32(b)+20)=uint8(y)
*_i32(a,uint32(b)+16)=1
V=y
goto i
g:y=47
goto f
a:d=6
goto b
u:if e==0{goto k
}
o= *_i32(a,uint32(e)+8)
if o==0{goto k
}
*_i32(a,uint32(l0))=o
aN=int32(*_u8(a,uint32(o)+4))
if aN&64!=0{goto a
}
aO= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aO+1
d=262
goto b
v:f= *(*int32)(unsafe.Add(a,_consts[76]))
if f!=0{goto D
}
aM= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=aM
goto a
t:if e==0{goto l
}
if g==0{goto l
}
av= *_i32(a,uint32(e)+12)
if av!=0{goto h
}
aw=int32(*_u8(a,uint32(e)+6))
if aw&64!=0{goto h
}
m:aD= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=aD
goto a
r:if g!=0{goto E
}
au= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=au
goto a
s:if g==0{goto n
}
an=int32(*_u8(a,uint32(g)+16))
if an&2==0{goto n
}
v= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l0))=v
ao=int32(*_u8(a,uint32(v)+4))
if ao&64!=0{goto a
}
ap= *_i32(a,uint32(v))
*_i32(a,uint32(v))=ap+1
d=262
goto b
w:k= *(*int32)(unsafe.Add(a,_consts[77]))
if k!=0{goto F
}
am= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=am
goto a
q:E= *(*int32)(unsafe.Add(a,_consts[78]))
c= *_i32(a,uint32(E)+16)
b=Fn11462(m,(c+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
*_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
A=b+20
if c!=0{goto G
}
H:B=b+c
ae=0
*_u8(a,uint32(B+20))=uint8(ae)
if c!=0{goto I
}
*_i32(a,uint32(b)+16)=0
r=b
goto d
p:s= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(l0))=s
ab=int32(*_u8(a,uint32(s)+4))
if ab&64!=0{goto a
}
ac= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ac+1
d=262
goto b
c:return 0
G:base.MemoryCopy(m,A,E+20,c)
goto H
J:j=0
K:af=int32(*_u8(a,uint32(j+B+19)))
if af==47{goto L
}
G=46
if j+c+20<22{y=G
goto f
}
t=j
M:ag=int32(*_u8(a,uint32(t+B+18)))
if ag==47{goto N
}
O=t-1
if 22<=c+O+20{t=O
goto M
}
y=G
goto f
I:if c<=0{goto g
}
goto J
L:F=j-1
if 22<=c+F+21{j=F
goto K
}
goto g
N:H=c+18
u=t
O:ah=int32(*_u8(a,uint32(u+(b+H))))
if ah==47{goto P
}
K=u+c
L=K+18
N=1
ai=0
*_u8(a,uint32(L+b+N))=uint8(ai)
*_i32(a,uint32(b)+16)=K-N
if L!=20{r=b
goto d
}
aj=int32(*_u8(a,uint32(A)))
V=aj
goto i
P:I=1
J=u-I
if 20<H+J+I{u=J
goto O
}
goto g
F: *_i32(a,uint32(l0))=k
ak=int32(*_u8(a,uint32(k)+4))
if ak&64!=0{goto a
}
al= *_i32(a,uint32(k))
*_i32(a,uint32(k))=al+1
d=262
goto b
n:aq= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=aq
goto a
E:ar=int32(*_u8(a,uint32(g)+16))
if ar&2!=0{Y=0
goto x
}
w= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l0))=w
as=int32(*_u8(a,uint32(w)+4))
if as&64!=0{goto a
}
at= *_i32(a,uint32(w))
*_i32(a,uint32(w))=at+1
d=262
goto b
h:h= *_i32(a,uint32(e)+8)
if h==0{goto m
}
P= *_i32(a,uint32(e)+12)
if P!=0{goto Q
}
*_i32(a,uint32(l0))=h
aB=int32(*_u8(a,uint32(h)+4))
if aB&64!=0{goto a
}
aC= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aC+1
d=262
goto b
l:if e==0{goto m
}
goto h
Q:Q= *_i32(a,uint32(P)+4)
R=20
ax= *_i32(a,uint32(Q)+16)
ay= *_i32(a,uint32(h)+16)
az=Fn13786(m,Q+R,ax,9362338,2,h+R,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
*_i32(a,uint32(l0))=az
d=262
goto b
D:aE=int32(*_u8(a,uint32(f)+20))
if aE!=0{goto R
}
aH=Fn11837(m,f,i+12,i+8,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
S= *_i32(a,uint32(i)+8)
l=Fn37997(m,S)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
T=n+20
if l!=0{goto S
}
T:aK=0
*_u8(a,uint32(T+l))=uint8(aK)
x=n
o: *_i32(a,uint32(l0))=x
aL=int32(*_u8(a,uint32(x)+4))
if aL&64!=0{goto U
}
U=262
V:d=U
goto b
R:aF=int32(*_u8(a,uint32(f)+4))
if aF&64!=0{x=f
goto o
}
aG= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aG+1
x=f
goto o
S:base.MemoryCopy(m,T,S,l)
goto T
U:U=6
goto V
k:aP= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(l0))=aP
goto a
j:q=Fn11454(m,4120)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
*_i32(a,uint32(q)+16)=4096
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
aW= *_i32(a,uint32(b)+16)
W=aW+1
if W!=0{goto W
}
X:aX=int32(*_u8(a,uint32(b)+4))
if aX&64==0{goto Y
}
Z:z=q
goto A
W:base.MemoryCopy(m,q+20,A,W)
goto X
Y:aY= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aY-1
goto Z
B:aZ=Fn37993(m,D)
a=m.M
if aZ!=0{goto e
}
*(*int32)(unsafe.Add(a,_consts[79]))=48
goto e
C: *(*int32)(unsafe.Add(a,_consts[79]))=68
goto e
y:X=6
goto z
}
func Fn13324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var U,u,V,aV,aW,aX,W,aY,X,aZ,v,Y,a0,a1,a2,Z int64
var a3,a4,aa,a5,a6 int64
var a7,ab,l,w,a8,ac,a9,ba,bb,bc,x,bd,g,ad,ae,be int32
var d,af,b,bf,ag,bg,bh,y,bi,ah,z,ai,n,o,A,bj int32
var B,C,D,aj,ak,al,E,am,F,an,G,ao,h,bk,bl,p int32
var ap,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,aq,ar int32
var bz,as,at,i,bA,au,bB,bC,bD,bE,q,av,aw,bF,bG,ax int32
var bH,ay,bI,H,bJ,az,bK,aA,bL,bM,I,bN,j,aB,aC,bO int32
var e,aD,c,bP,aE,bQ,bR,J,bS,aF,K,aG,r,s,L,bT int32
var N,O,P,aH,aI,aJ,Q,aK,R,aL,S,aM,t,bU,k,bV int32
var aN,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,aO,aP,b7,aQ int32
var aR,f,b8,aS,b9,ca,aT,cb,T,cc,aU,cd int32
_,_,_,_,_,_=bg,bq,bu,bQ,bY,b2
U=0
a7= *_i32(a,uint32(l1)+8)
ab=a7&4
l= *_i32(a,uint32(l1)+20)
if l3!=0{goto r
}
if ab!=0{goto s
}
if l==0{goto b
}
I=0
t:bN= *_i32(a,uint32(l1)+16)
j=bN+I<<5
aB=int32(*_u8(a,uint32(j)+8))
if aB==12{goto u
}
e=j
aD=aB
v:if aD&255==0{goto c
}
c= *_i32(a,uint32(j)+24)
if c!=0{goto w
}
a6= *_i64(a,uint32(j)+16)
aT=Fn13297(m,l0,a6,e)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if l2==0{goto c
}
if aT==0{goto c
}
T=aT
l:m.T0[l2].(func(*base.Module,int32))(m,T)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
c:aU=I+1
cd= *_i32(a,uint32(l1)+20)
if uint32(aU)<uint32(cd){I=aU
goto t
}
b:return
r:if ab!=0{goto x
}
if l==0{goto b
}
x=0
y:bd= *_i32(a,uint32(l1)+16)
g=bd+x<<5
ad=int32(*_u8(a,uint32(g)+8))
if ad==12{goto z
}
d=g
af=ad
A:if af&255==0{goto d
}
b= *_i32(a,uint32(g)+24)
if b!=0{goto B
}
aZ= *_i64(a,uint32(g)+16)
bF=Fn13303(m,l0,aZ,d)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if l2==0{goto d
}
ax=bF
C:m.T0[l2].(func(*base.Module,int32))(m,ax)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
d:ay=x+1
bI= *_i32(a,uint32(l1)+20)
if uint32(ay)<uint32(bI){x=ay
goto y
}
goto b
x:if l==0{goto b
}
w=8
u=U
D:a8= *_i32(a,uint32(l1)+16)
ac=a8+w
a9=int32(*_u8(a,uint32(ac)))
if a9==0{goto m
}
ba=Fn13303(m,l0,u,ac-8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if l2==0{goto m
}
m.T0[l2].(func(*base.Module,int32))(m,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
m:V=u+1
aV=int64(*_u32(a,uint32(l1)+20))
if uint64(V)<uint64(aV){w=w+16
u=V
goto D
}
goto b
a:return
z:ae= *_i32(a,uint32(g))
be=int32(*_u8(a,uint32(ae)+8))
d=ae
af=be
goto A
B:aW= *_i64(a,uint32(b)+8)
if aW==0{goto E
}
F:ag= *_i32(a,uint32(l0)+8)
if ag&12!=0{goto G
}
y= *_i32(a,uint32(l0)+16)
bi= *_i32(a,uint32(l0)+12)
W= *_i64(a,uint32(b)+8)
ah= *_i32(a,uint32(y+(bi|base.I32_wrap_i64(W))<<2))
if ah== -1{goto e
}
z=ah+y
ai= *_i32(a,uint32(z)+24)
if ai==b{h=z
goto n
}
n=z
o=ai
H:aY= *_i64(a,uint32(n)+16)
if aY!=W{goto f
}
if o==0{goto f
}
A= *_i32(a,uint32(o)+16)
bj= *_i32(a,uint32(b)+16)
if A!=bj{goto f
}
B=0
if A==B{F=B
goto o
}
C=o+20
D=b+20
aj=A
I:ak=int32(*_u8(a,uint32(C)))
al=int32(*_u8(a,uint32(D)))
if ak==al{goto J
}
F=ak-al
o:if F==0{h=n
goto n
}
f:an= *_i32(a,uint32(n)+12)
if an== -1{goto e
}
G=an+y
ao= *_i32(a,uint32(G)+24)
if ao!=b{n=G
o=ao
goto H
}
h=G
n:bk=int32(*_u8(a,uint32(h)+8))
if bk==12{goto K
}
p=h
L:ap= *_i32(a,uint32(l0)+48)
if ap!=0{goto M
}
N:bn= *_i32(a,uint32(d)+4)
bo= *_i32(a,uint32(d)+8)
bp= *_i32(a,uint32(d))
*_i32(a,uint32(p))=bp
q=p
av=bn
aw=bo
O: *_i32(a,uint32(q)+8)=aw
*_i32(a,uint32(q)+4)=av
if l2!=0{ax=q
goto C
}
goto d
E:bf= *_i32(a,uint32(b)+16)
aX=Fn13773(m,b+20,bf)
a=m.M
*_i64(a,uint32(b)+8)=aX
goto F
g:bw=int32(*_u8(a,uint32(b)+4))
if bw&64==0{goto P
}
Q:aq= *_i32(a,uint32(l0)+20)
ar=1
*_i32(a,uint32(l0)+20)=aq+ar
bz= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=bz+ar
as= *_i32(a,uint32(l0)+16)
at=aq<<5
i=as+at
bA= *_i32(a,uint32(l0)+12)
X= *_i64(a,uint32(b)+8)
au=as+(bA|base.I32_wrap_i64(X))<<2
bB= *_i32(a,uint32(au))
*_i32(a,uint32(i)+12)=bB
*_i32(a,uint32(i)+24)=b
*_i64(a,uint32(i)+16)=X
*_i32(a,uint32(au))=at
bC= *_i32(a,uint32(d)+4)
bD= *_i32(a,uint32(d)+8)
bE= *_i32(a,uint32(d))
*_i32(a,uint32(i))=bE
q=i
av=bC
aw=bD
goto O
e:bs= *_i32(a,uint32(l0)+20)
bt= *_i32(a,uint32(l0)+28)
if uint32(bs)<uint32(bt){goto g
}
bu=Fn13288(m,l0,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto g
R:bq=Fn13267(m,l0,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto e
G:if ag&8==0{goto R
}
bg=Fn13266(m,l0,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto g
J:E=1
am=aj-E
if am!=0{C=C+E
D=D+E
aj=am
goto I
}
F=B
goto o
K:bl= *_i32(a,uint32(h))
p=bl
goto L
M:m.T0[ap].(func(*base.Module,int32))(m,p)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto N
P:bx= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bx+1
by= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=by& -17
goto Q
s:if l==0{goto b
}
H=8
v=U
S:bJ= *_i32(a,uint32(l1)+16)
az=bJ+H
bK=int32(*_u8(a,uint32(az)))
if bK==0{goto h
}
aA=Fn13297(m,l0,v,az-8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if l2==0{goto h
}
if aA==0{goto h
}
m.T0[l2].(func(*base.Module,int32))(m,aA)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
h:Y=v+1
a0=int64(*_u32(a,uint32(l1)+20))
if uint64(Y)<uint64(a0){H=H+16
v=Y
goto S
}
goto b
u:aC= *_i32(a,uint32(j))
bO=int32(*_u8(a,uint32(aC)+8))
e=aC
aD=bO
goto v
w:a1= *_i64(a,uint32(c)+8)
if a1==0{goto T
}
U:aE= *_i32(a,uint32(l0)+8)
if aE&12!=0{goto V
}
J= *_i32(a,uint32(l0)+16)
bS= *_i32(a,uint32(l0)+12)
Z= *_i64(a,uint32(c)+8)
aF= *_i32(a,uint32(J+(bS|base.I32_wrap_i64(Z))<<2))
if aF== -1{goto i
}
K=aF+J
aG= *_i32(a,uint32(K)+24)
if aG==c{t=K
goto p
}
r=K
s=aG
W:a3= *_i64(a,uint32(r)+16)
if a3!=Z{goto j
}
if s==0{goto j
}
L= *_i32(a,uint32(s)+16)
bT= *_i32(a,uint32(c)+16)
if L!=bT{goto j
}
N=0
if L==N{R=N
goto q
}
O=s+20
P=c+20
aH=L
X:aI=int32(*_u8(a,uint32(O)))
aJ=int32(*_u8(a,uint32(P)))
if aI==aJ{goto Y
}
R=aI-aJ
q:if R==0{t=r
goto p
}
j:aL= *_i32(a,uint32(r)+12)
if aL== -1{goto i
}
S=aL+J
aM= *_i32(a,uint32(S)+24)
if aM!=c{r=S
s=aM
goto W
}
t=S
p:bU=int32(*_u8(a,uint32(t)+8))
if bU!=12{goto c
}
k= *_i32(a,uint32(t))
bV=int32(*_u8(a,uint32(k)+8))
if bV!=0{goto c
}
aN= *_i32(a,uint32(l0)+48)
if aN!=0{goto Z
}
aa:a4= *_i64(a,uint32(e))
bX= *_i32(a,uint32(e)+8)
*_i32(a,uint32(k)+8)=bX
*_i64(a,uint32(k))=a4
if l2!=0{T=k
goto l
}
goto c
T:bP= *_i32(a,uint32(c)+16)
a2=Fn13773(m,c+20,bP)
a=m.M
*_i64(a,uint32(c)+8)=a2
goto U
k:b4=int32(*_u8(a,uint32(c)+4))
if b4&64==0{goto ab
}
ac:aO= *_i32(a,uint32(l0)+20)
aP=1
*_i32(a,uint32(l0)+20)=aO+aP
b7= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=b7+aP
aQ= *_i32(a,uint32(l0)+16)
aR=aO<<5
f=aQ+aR
b8= *_i32(a,uint32(l0)+12)
aa= *_i64(a,uint32(c)+8)
aS=aQ+(b8|base.I32_wrap_i64(aa))<<2
b9= *_i32(a,uint32(aS))
*_i32(a,uint32(f)+12)=b9
*_i32(a,uint32(f)+24)=c
*_i64(a,uint32(f)+16)=aa
*_i32(a,uint32(aS))=aR
a5= *_i64(a,uint32(e))
ca= *_i32(a,uint32(e)+8)
*_i32(a,uint32(f)+8)=ca
*_i64(a,uint32(f))=a5
if l2!=0{T=f
goto l
}
goto c
i:b0= *_i32(a,uint32(l0)+20)
b1= *_i32(a,uint32(l0)+28)
if uint32(b0)<uint32(b1){goto k
}
b2=Fn13288(m,l0,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto k
ad:bY=Fn13267(m,l0,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto i
V:if aE&8==0{goto ad
}
bQ=Fn13266(m,l0,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto k
Y:Q=1
aK=aH-Q
if aK!=0{O=O+Q
P=P+Q
aH=aK
goto X
}
R=N
goto q
Z:m.T0[aN].(func(*base.Module,int32))(m,k)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto aa
ab:b5= *_i32(a,uint32(c))
*_i32(a,uint32(c))=b5+1
b6= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=b6& -17
goto ac
}
func Fn16079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bC,e,c,ae,af,F,k,bD,ag,bE,G,H,ah,ai,aj,I int32
var ak,al,am,an,bF,ao,J,K,ap,aq,ar,L,as,at,au,av int32
var bG,aw,N,O,ax,ay,az,P,aA,aB,aC,aD,bH,aE,Q,R int32
var aF,aG,aH,S,aI,aJ,aK,aL,bI,aM,w,T,U,aN,bJ,aO int32
var l,n,aP,bK,bL,bM,bN,bO,bP,x,aQ,aR,aS,g,o,aT int32
var aU,y,bQ,aV,aW,bR,aX,bS,p,V,aY,aZ,a0,q,W,a1 int32
var a2,h,r,a3,a4,z,bT,a5,a6,bU,a7,bV,s,X,a8,a9 int32
var ba,t,Y,Z,A,bb,f,B,aa,C,D,bW,bc,bd,bX,be int32
var bY,bf,ab,bg,bh,bZ,i,bi,bj,j,ac,d,b0,bk,b1,b2 int32
var b3,bl,bm,b4,b5,b6,bn,b7,b8,b9,bo,u,ca,cb,E,cc int32
var cd,bp,v,bq,ce,br,cf,cg,ad,bs,bt,ch,ci,bu,bv,bw int32
var cj,ck,bx,cl,cm,cn,co,cp,cq,cr,by,cs,ct,bz,cu,bA int32
var bB,b int32
_=co
bC=m.G0
e=bC-16
m.G0=e
c= -1
if l0==0{b=c
goto a
}
ae= *_i32(a,uint32(l0))
switch ae-1000{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4,5:goto z
case 6:goto A
case 7:goto B
default:case 9:goto C
case 10,11:goto D
}
c:b=0
a:m.G0=e+16
return b
E:by= *_i32(a,uint32(l0)+32)
cs= *_i32(a,uint32(by))
ct= *_i32(a,uint32(l0)+8)
bz=Fn16073(m,cs,by,ct,l1,l2,l4,l3,l5)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
if bz!=0{goto F
}
bA=0
G:if bz== -2{goto H
}
bB=bA
I:b=bB
goto a
z:u= *_i32(a,uint32(l0)+32)
if u==0{b=c
goto a
}
ca= *_i32(a,uint32(u))
if 1<uint32(ca-33){b=c
goto a
}
cb= *_i32(a,uint32(u)+16)
if cb!=1{b=c
goto a
}
if l4==0{b=c
goto a
}
E= *_i32(a,uint32(u)+8)
cc= *_i32(a,uint32(u)+12)
cd=int32(*_u8(a,uint32(E+cc)+2))
if cd!=48{b=c
goto a
}
bp= *_i32(a,uint32(l4))
if base.B2i32(13<=uint32(bp-30))&base.B2i32(bp!=3)!=0{b=c
goto a
}
if ae==1004{goto J
}
bx= *_i32(a,uint32(l4)+16)
if bx!=1{goto n
}
cl= *_i32(a,uint32(l4)+8)
cm= *_i32(a,uint32(l4)+12)
cn=int32(*_u8(a,uint32(cl+cm)+2))
if cn!=48{goto n
}
co=Fn37980(m,E+1,e+12,10)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
goto c
o:n= *_i32(a,uint32(l0)+32)
if n==0{goto K
}
aP= *_i32(a,uint32(n))
if aP==33{goto p
}
if aP==3{goto p
}
b= -1
goto a
D:switch l2-21{case 0,7:b=0
goto a
default:goto o
}
C:switch l2-21{case 0,7:b=0
goto a
default:goto o
}
B:if l5!=0{goto E
}
w= *_i32(a,uint32(l0)+8)
if w!=0{goto L
}
M:b=1840
goto a
v:if l4==0{b=c
goto a
}
Q= *_i32(a,uint32(l0)+32)
if Q==0{b=c
goto a
}
R= *_i32(a,uint32(l4))
aF=2
if R==aF{goto N
}
aG=3
O:if R==1{goto P
}
aH=aG
Q:S= *_i32(a,uint32(Q))
aI=2
if S==aI{goto R
}
aJ=3
S:if S==1{goto T
}
aK=aJ
U:aL=Fn16073(m,R,l4,0,aH,S,Q,0,aK)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if aL== -2{b=c
goto a
}
if 2<=uint32(aL){goto V
}
aM=0
W:b=aM
goto a
e:b= -1
goto a
w:if l4==0{goto e
}
N= *_i32(a,uint32(l0)+32)
if N==0{goto e
}
O= *_i32(a,uint32(l4))
ax=2
if O==ax{goto X
}
ay=3
Y:if O==1{goto Z
}
az=ay
aa:P= *_i32(a,uint32(N))
aA=2
if P==aA{goto ab
}
aB=3
ac:if P==1{goto ad
}
aC=aB
ae:aD=Fn16073(m,O,l4,0,az,P,N,0,aC)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
if aD== -2{goto e
}
if aD!=1{goto af
}
aE=0
ag:b=aE
goto a
x:if l4==0{b=c
goto a
}
J= *_i32(a,uint32(l0)+32)
if J==0{b=c
goto a
}
K= *_i32(a,uint32(l4))
ap=2
if K==ap{goto ah
}
aq=3
ai:if K==1{goto aj
}
ar=aq
ak:L= *_i32(a,uint32(J))
as=2
if L==as{goto al
}
at=3
am:if L==1{goto an
}
au=at
ao:av=Fn16073(m,K,l4,0,ar,L,J,0,au)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
if av== -2{b=c
goto a
}
if 2<=uint32(av+1){goto ap
}
aw=0
aq:b=aw
goto a
y:if l4==0{goto e
}
G= *_i32(a,uint32(l0)+32)
if G==0{goto e
}
H= *_i32(a,uint32(l4))
ah=2
if H==ah{goto ar
}
ai=3
as:if H==1{goto at
}
aj=ai
au:I= *_i32(a,uint32(G))
ak=2
if I==ak{goto av
}
al=3
aw:if I==1{goto ax
}
am=al
ay:an=Fn16073(m,H,l4,0,aj,I,G,0,am)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if an== -2{goto e
}
if an!= -1{goto az
}
ao=0
aA:b=ao
goto a
A:if l3==0{b=c
goto a
}
if l4==0{k=l3
goto g
}
af= *_i32(a,uint32(l4)+8)
if af==0{k=l3
goto g
}
F= *_i32(a,uint32(l4))
if 2<=uint32(F-1){goto aB
}
aC:k=af
g:bD= *_i32(a,uint32(l0)+36)
ag=Fn15758(m,bD,k)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
switch ag{case 0:goto aD
case 1:b=0
goto a
default:}
b=ag
goto a
aB:if F==21{k=l3
goto g
}
if uint32(F-28)<4294967284{k=l3
goto g
}
goto aC
aD:b=1839
goto a
b:return 0
ar:ai=ah
goto as
at:aj=1
goto au
av:al=ak
goto aw
ax:am=1
goto ay
az:ao=1836
goto aA
ah:aq=ap
goto ai
aj:ar=1
goto ak
al:at=as
goto am
an:au=1
goto ao
ap:aw=1834
goto aq
X:ay=ax
goto Y
Z:az=1
goto aa
ab:aB=aA
goto ac
ad:aC=1
goto ae
af:aE=1835
goto ag
N:aG=aF
goto O
P:aH=1
goto Q
R:aJ=aI
goto S
T:aK=1
goto U
V:aM=1833
goto W
L:if w==l3{goto aE
}
if w==0{goto aF
}
if l3==0{goto aG
}
T=w
U=l3
aH:aN=int32(*_u8(a,uint32(T)))
bJ=int32(*_u8(a,uint32(U)))
if aN!=bJ{goto aI
}
aO=1
if aN!=0{T=T+aO
U=U+aO
goto aH
}
l=1
h:if l!=0{goto c
}
goto M
aE:l=1
goto h
aF:l=0
goto h
aG:l=0
goto h
aI:l=0
goto h
K:b= -1
goto a
p:bK= *_i32(a,uint32(n)+16)
if bK!=1{goto aJ
}
bL= *_i32(a,uint32(n)+8)
bM= *_i32(a,uint32(n)+12)
bN=int32(*_u8(a,uint32(bL+bM)+2))
if bN!=48{b= -1
goto a
}
if l4==0{goto aK
}
bO= *_i32(a,uint32(l4))
switch bO-43{case 0,1:goto aL
default:}
aK:x=0
if 29<uint32(l2){d=x
goto d
}
aQ=int32(1)<<(uint(l2)%32)
if aQ&567738368==0{goto aM
}
if l3==0{d=x
goto d
}
q:Z=0
if l3==Z{goto aN
}
A=l3
aO:bb=int32(*_u8(a,uint32(A)))
switch bb{case 0:goto aP
default:case 9,10,13,32:goto aQ
}
f=A
B=bb
aa=Z
aR:C=B&255
if base.I32_extend8_s(B)<0{goto aS
}
bf=C-9
if 23<uint32(bf){goto r
}
if int32(1)<<(uint(bf)%32)&8388627==0{goto r
}
ab=f
bg=B
aT:switch bg&255{case 0:goto aU
default:i=ab
case 9,10,13,32:goto aV
}
i:bi=aa+1
bj=int32(*_u8(a,uint32(i)))
if bj!=0{f=i
B=bj
aa=bi
goto aR
}
j=bi
f:ac=j
s:d=ac
d:b0= *_i32(a,uint32(l0))
switch b0-1009{case 0:goto aW
default:case 2:goto aX
}
bn= *_i32(a,uint32(l0)+32)
if bn!=0{goto aY
}
bo=0
aZ:if uint32(d)<=uint32(bo){goto c
}
b=1832
goto a
aJ:b= -1
goto a
aL:bP= *_i32(a,uint32(l4)+12)
d=bP
goto d
aM:if aQ&6==0{d=x
goto d
}
if l5==0{goto a0
}
if l3==0{d=x
goto d
}
if l5==3{goto q
}
a1=0
if l3==a1{goto a1
}
a2=int32(*_u8(a,uint32(l3)))
if a2==0{goto a2
}
h=l3
r=a2
a3=a1
a3:a4=h+1
if 0<=base.I32_extend8_s(r){s=a4
goto l
}
z= -1
bT=int32(*_i8(a,uint32(a4)))
if-65<bT{t=z
goto j
}
a5=h+2
a6=224
if r&a6!=a6{s=a5
goto l
}
bU=int32(*_i8(a,uint32(a5)))
if-65<bU{t=z
goto j
}
a7=240
if r&a7==a7{goto a4
}
s=h+3
l:X=a3+1
a8=int32(*_u8(a,uint32(s)))
if a8!=0{h=s
r=a8
a3=X
goto a3
}
a9=0
if a9<X{goto a5
}
ba=a9
a6:t=ba
j:Y=t
t:d=Y
goto d
a0:if l2!=1{goto q
}
aR=0
if l3==aR{goto a7
}
aS=int32(*_u8(a,uint32(l3)))
if aS==0{goto a8
}
g=l3
o=aS
aT=aR
a9:aU=g+1
if 0<=base.I32_extend8_s(o){p=aU
goto m
}
y= -1
bQ=int32(*_i8(a,uint32(aU)))
if-65<bQ{q=y
goto k
}
aV=g+2
aW=224
if o&aW!=aW{p=aV
goto m
}
bR=int32(*_i8(a,uint32(aV)))
if-65<bR{q=y
goto k
}
aX=240
if o&aX==aX{goto ba
}
p=g+3
m:V=aT+1
aY=int32(*_u8(a,uint32(p)))
if aY!=0{g=p
o=aY
aT=V
goto a9
}
aZ=0
if aZ<V{goto bb
}
a0=aZ
bc:q=a0
k:W=q
u:d=W
goto d
a7:W= -1
goto u
a8:W=0
goto u
ba:if o&248!=240{q=y
goto k
}
bS=int32(*_i8(a,uint32(g)+3))
if-65<bS{q=y
goto k
}
p=g+4
goto m
bb:a0=V
goto bc
a1:Y= -1
goto t
a2:Y=0
goto t
a4:if r&248!=240{t=z
goto j
}
bV=int32(*_i8(a,uint32(h)+3))
if-65<bV{t=z
goto j
}
s=h+4
goto l
a5:ba=X
goto a6
aN:ac= -1
goto s
aP:j=Z
goto f
aQ:A=A+1
goto aO
aU:ac=aa
goto s
aS:D= -1
bW=int32(*_i8(a,uint32(f)+1))
if-65<bW{j=D
goto f
}
bc=f+2
bd=224
if C&bd!=bd{goto bd
}
bX=int32(*_i8(a,uint32(bc)))
if-65<bX{j=D
goto f
}
be=240
if C&be==be{goto be
}
i=f+3
goto i
bd:i=bc
goto i
be:if C&248!=240{j=D
goto f
}
bY=int32(*_i8(a,uint32(f)+3))
if-65<bY{j=D
goto f
}
i=f+4
goto i
r:i=f+1
goto i
aV:bh=ab+1
bZ=int32(*_u8(a,uint32(bh)))
ab=bh
bg=bZ
goto aT
aX:bm= *_i32(a,uint32(l0)+32)
if bm==0{goto c
}
b4= *_i32(a,uint32(bm)+8)
b5=Fn37980(m,b4+1,e+12,10)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if uint32(b5)<=uint32(d){goto c
}
b=1831
goto a
aW:bk= *_i32(a,uint32(l0)+32)
if bk!=0{goto bf
}
bl=0
bg:if bl==d{goto c
}
b=1830
goto a
bf:b1= *_i32(a,uint32(bk)+8)
b2=Fn37980(m,b1+1,e+12,10)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
bl=b2
goto bg
aY:b7= *_i32(a,uint32(bn)+8)
b8=Fn37980(m,b7+1,e+12,10)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
bo=b8
goto aZ
J:v=l4+8
bq= *_i32(a,uint32(v)+8)
if bq!=1{goto bh
}
br= *_i32(a,uint32(v)+4)
cf= *_i32(a,uint32(v))
cg=int32(*_u8(a,uint32(br+cf)+2))
ad=br
bs=base.B2i32(cg!=48)
bi:bt=1
if ad==bt{goto bj
}
bu=ad
bk:bv=bu+bs
if uint32(bv)<=1{goto bl
}
bw=bv
bm:cj=Fn37980(m,E+1,e+12,10)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if uint32(bw)<=uint32(cj){goto c
}
b=1837
goto a
bh:ce= *_i32(a,uint32(v)+4)
ad=ce
bs=bq
goto bi
bj:ch= *_i32(a,uint32(v))
ci=int32(*_u8(a,uint32(ch)+1))
bu=base.B2i32(ci!=48)
goto bk
bl:bw=bt
goto bm
n:cq=Fn37980(m,E+1,e+12,10)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
if uint32(bx)<=uint32(cq){goto c
}
b=1838
goto a
F:bA=1840
goto G
H:bB= -1
goto I
}
func Fn16243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var x,y,z,b,p,d,A,q,r,s,t,i,B,C,j,D int32
var f,E,F,G,g,H,I,J,K,h,k,c,u,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,v,w,e,l int32
var n,o,ab int32
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
m.G0=z-32
b= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+4)
if p<d{goto h
}
if d<=0{goto i
}
if 999999<uint32(d){goto j
}
q=1000000
r=1
s=int32(uint32(d+r)>>(uint(r)%32))
if uint32(q-s)<uint32(d){goto k
}
t=s+d
l:i=t
m:B= *_i32(a,uint32(b)+8)
C= *(*int32)(unsafe.Add(a,_consts[80]))
j=m.T0[C].(func(*base.Module,int32,int32)int32)(m,B,i*40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j!=0{goto n
}
*_i32(a,uint32(l0)+8)=15
f= *_i32(a,uint32(l0)+12)
if f==0{n= -1
goto b
}
E= *_i32(a,uint32(f)+132)
F= *_i32(a,uint32(f)+128)
Fn15147(m,E,0,F,12,f+136)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o= -1
c:ab=m.G0
m.G0=ab+32
return o
g:base.Wasm_trap_unreachable()
for{}
b:o=n
goto c
d: *_i32(a,uint32(b)+12)=h
c=k+h*40
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c)+20)=l6
*_i32(a,uint32(c)+16)=l5
*_i32(a,uint32(c)+12)=l4
*_i32(a,uint32(c))=l3
u= *_i32(a,uint32(b)+20)
if u==0{goto e
}
if base.B2i32(l3!=10)&base.B2i32(l3&30!=12)!=0{goto e
}
if l7!=0{goto o
}
*_i32(a,uint32(c)+24)=0
p:if l8!=0{goto q
}
v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(b))
*_i32(a,uint32(v+w*40)+28)=0
e=w
l=v
f: *_i32(a,uint32(b))=e+1
*_i32(a,uint32(l+e*40)+32)=0
n=e
goto b
h:A= *_i32(a,uint32(b)+8)
h=p
k=A
goto d
n: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b)+8)=j
K= *_i32(a,uint32(b))
h=K
k=j
goto d
j: *_i32(a,uint32(l0)+8)=15
g= *_i32(a,uint32(l0)+12)
if g==0{n= -1
goto b
}
H= *_i32(a,uint32(g)+132)
I= *_i32(a,uint32(g)+128)
Fn15147(m,H,0,I,12,g+136)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o= -1
goto c
i:i=10
goto m
k:t=q
goto l
a:return 0
e: *_i32(a,uint32(c)+28)=l8
*_i32(a,uint32(c)+24)=l7
e=h
l=k
goto f
o:L=Fn15102(m,u,l7,-1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+8)
P= *_i32(a,uint32(b))
*_i32(a,uint32(O+P*40)+24)=L
Q= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[Q].(func(*base.Module,int32))(m,l7)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto p
q:S= *_i32(a,uint32(b)+20)
T=Fn15102(m,S,l8,-1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+8)
W= *_i32(a,uint32(b))
*_i32(a,uint32(V+W*40)+28)=T
X= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[X].(func(*base.Module,int32))(m,l8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b))
aa= *_i32(a,uint32(b)+8)
e=Z
l=aa
goto f
}
func Fn16880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,Y,c,g,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,r int32
var ak,C,D,al,am,an,ao,s,ap,E,aq,ar,as,at,au,av int32
var aw,ax,ay,t,az,F,aA,u,G,aB,j,H,aC,I,k,aD int32
var aE,v,aF,aG,f,aH,aI,aJ,w,aK,J,aL,aM,aN,x,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,y,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,e,a6,d,a7,a8,K,a9,L,ba,bb,l,bc,bd,be int32
var N,bf,bg,O,bh,bi,bj,P,bk,h,bl,bm,i,bn,Q,bo int32
var bp,z,bq,br,bs,bt,bu,R,bv,bw,bx,n,o,p,by,bz int32
var bA,bB,S,T,U,V,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var bM,W,A,B,bN,bO,X,bP,bQ,bR,b int32
var bS,bT int64
q=0
Y=m.G0
c=Y-16
m.G0=c
g= *_i32(a,uint32(l0)+932)
Z= *_i32(a,uint32(l0)+1856)
if Z==1{goto j
}
C= *_i32(a,uint32(l0)+952)
if g==0{goto k
}
if C!=0{goto l
}
m:ar=Fn18870(m,l1,51,2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto g
}
at=Fn18859(m,l1,2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto g
}
bT=int64(*_u16(a,uint32(l0)+930))
av=Fn18870(m,l1,bT,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto n
}
g:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9123752,1989,8914284)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b=t
b:m.G0=c+16
return b
j:if g!=0{goto o
}
aa=Fn18870(m,l1,51,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto c
}
ac=Fn18859(m,l1,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto c
}
bS=int64(*_u16(a,uint32(l0)+930))
ae=Fn18870(m,l1,bS,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto c
}
ag=Fn18860(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto c
}
b=1
goto b
o:b=2
goto b
c:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9123752,1960,8914284)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
r=0
Fn16899(m,l0,80,786691,r,r)
a=m.M
ak=m.ExcPending
if ak==0{b=r
goto b
}
a:return 0
k:if C==0{goto p
}
D=0
al=Fn16645(m,l0,D,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{b=2
goto b
}
p:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9123752,1970,8914284)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=0
Fn16899(m,l0,80,786691,s,s)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b=s
goto b
l:E=2
aq=int32(*_u8(a,uint32(l0)+2224))
if aq&E==0{b=E
goto b
}
goto m
n:F= *_i32(a,uint32(l0)+4)
aA=int32(*_u16(a,uint32(l0)+930))
u=0
G= *_i32(a,uint32(F)+980)
if G==u{k=u
goto h
}
aB= *_i32(a,uint32(F)+976)
j=aB
H=G
q:aC=int32(*_u16(a,uint32(j+16)))
if aA!=aC{goto r
}
k=j
h:if k==0{goto s
}
aG=int32(*_u8(a,uint32(k)+36))
if aG==0{goto t
}
e=0
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+4)=e
a6=m.G0
d=a6-16
m.G0=d
*_i32(a,uint32(d)+12)=e
*_i32(a,uint32(d)+8)=e
if g==e{goto u
}
L= *_i32(a,uint32(l0)+4)
ba= *_i32(a,uint32(L))
bb= *_i32(a,uint32(L)+672)
l=Fn18623(m,ba,g,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn18413(m,l,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<=0{goto d
}
N=0
bf=Fn18414(m,l,N,d+8,N,d+12)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<=0{goto d
}
O= *_i32(a,uint32(d)+12)
if O==0{goto d
}
bh= *_i32(a,uint32(d)+8)
if bh!=0{goto v
}
d:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9134262,5617,8893247)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
P=0
Fn16899(m,l0,80,786691,P,P)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
n=0
o=q
p=q
e:by= *_i32(a,uint32(d)+12)
Fn18831(m,o,by,9134262,5652)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn18829(m,p,9134262,5653)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn18622(m,l)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
S=n
w:m.G0=d+16
if S==0{b=e
goto b
}
T= *_i32(a,uint32(c)+4)
if T==0{goto x
}
U=2059
V=2058
bC= *_i32(a,uint32(c)+8)
bD=Fn18873(m,l1,bC,T,2)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{A=V
B=U
goto f
}
bF=Fn18860(m,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{A=V
B=U
goto f
}
bH= *_i32(a,uint32(c)+8)
Fn18829(m,bH,9123752,2062)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l0)+700)
bK= *_i32(a,uint32(l0)+704)
bL=Fn16346(m,l0,bJ,bK)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto i
}
b=e
goto b
r:I=H-1
if I!=0{j=j+40
H=I
goto q
}
k=u
goto h
s:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9123752,1996,8914284)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
v=0
Fn16899(m,l0,80,786691,v,v)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b=v
goto b
f:Fn17928(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17929(m,9123752,A,8914284)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
X=0
Fn16899(m,l0,80,786691,X,X)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(c)+8)
Fn18829(m,bQ,9123752,B)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
b=e
goto b
i:W=1
*_u8(a,uint32(l0)+929)=uint8(W)
b=W
goto b
y: *_i32(a,uint32(l0)+612)=f
goto i
t:f=Fn16343(m,l0,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if f==0{goto z
}
J=Fn18596(m,f,c+12)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if J==0{goto A
}
aQ= *_i32(a,uint32(c)+12)
aR=Fn18873(m,l1,aQ,J,2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto B
}
C:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9123752,2018,8914284)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn18570(m,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(c)+12)
Fn18829(m,aZ,9123752,2020)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=y
goto b
z:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9123752,2004,8914284)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
w=0
Fn16899(m,l0,80,524308,w,w)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=w
goto b
A:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9123752,2011,8914284)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
x=0
Fn16899(m,l0,80,524304,x,x)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn18570(m,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b=x
goto b
D:a1= *_i32(a,uint32(c)+12)
Fn18829(m,a1,9123752,2023)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn16347(m,l0,f,g,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto y
}
Fn18570(m,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b=0
goto b
B:aT=Fn18860(m,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto D
}
goto C
u:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9134262,5608,8893247)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
K=0
Fn16899(m,l0,80,786691,K,K)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
S=q
goto w
E: *_i32(a,uint32(c+8))=i
bx= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c+4))=bx
n=1
o=0
p=0
goto e
v:h=Fn18826(m,O,9134262,5621)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(d)+8)
i=Fn18826(m,bm,9134262,5622)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if i!=0{goto F
}
Q=0
G:if Q==0{goto H
}
br=Fn18414(m,l,i,d+8,h,d+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br<=0{goto I
}
*_i32(a,uint32(l0)+700)=h
bw= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+704)=bw
goto E
F:Q=h
goto G
H:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9134262,5624,8893247)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
z=0
Fn16899(m,l0,80,524303,z,z)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
n=z
o=h
p=i
goto e
I:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9134262,5629,8893247)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
R=0
Fn16899(m,l0,47,108,R,R)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
n=0
o=h
p=i
goto e
x:A=2051
B=2052
goto f
}
func Fn18128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var a5,do,dp,a6,dq,dr,ds,a7,dt,f,du,dv,B,dw,C,a8 int32
var a9,ba,bb,bc,i,bd,be,bf,bg,c,dx,bh,dy,dz,dA,dB int32
var k,bi,bj,d,bk,bl,l,bm,bn,bo,bp,bq,n,br,g,o int32
var bs,D,bt,dC,dD,E,dE,bu,bv,bw,bx,dF,dG,F,G,H int32
var dH,by,dI,I,p,bz,bA,bB,J,bC,bD,K,L,bE,bF,N int32
var O,bG,P,Q,bH,R,S,bI,bJ,bK,bL,bM,bN,bO,bP,dJ int32
var T,bQ,bR,U,bS,V,W,bT,X,Y,bU,Z,aa,bV,bW,ab int32
var bX,dK,dL,dM,bY,ac,dN,bZ,dO,dP,ad,b0,dQ,dR,ae,b1 int32
var dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,af,ag,ah,d2,b2,d3 int32
var ai,q,b3,b4,b5,aj,b6,b7,ak,al,b8,b9,am,an,ca,ao int32
var ap,cb,aq,ar,cc,cd,ce,cf,cg,ch,ci,cj,d4,as,ck,cl int32
var at,cm,au,av,cn,aw,ax,co,ay,az,cp,cq,aA,cr,d5,d6 int32
var aB,d7,d8,r,cs,ct,e,cu,cv,s,cw,cx,cy,cz,cA,t int32
var cB,h,u,cC,aC,cD,d9,ea,aD,eb,cE,cF,ec,ed,aE,cG int32
var cH,ee,ef,cI,eg,cJ,aF,eh,v,cK,w,aG,aH,cL,cM,ei int32
var ej,aI,aJ,aK,cN,ek,el,aL,em,en,cO,cP,eo,ep,cQ,eq int32
var cR,aM,er,x,cS,y,aN,aO,cT,cU,es,et,aP,aQ,aR,cV int32
var eu,ev,aS,ew,ex,cW,cX,cY,ey,cZ,ez,eA,eB,eC,eD,aT int32
var c0,c1,eE,eF,eG,c2,j,eH,eI,eJ,eK,eL,c3,eM,eN,eO int32
var eP,eQ,c4,c5,b,eR,c6,eS,c7,aU,eT,z,c8,A,aV,aW int32
var c9,da,eU,eV,aX,aY,aZ,db,eW,eX,a0,eY,eZ,dc,dd int32
var de,a1,df,e0,e1,dg,e2,a2,dh,e3,e4,di,dj,a3,dk,e5 int64
var e6,dl,e7,a4,dm,e8,e9,dn int64
a5=0
if l1<=1{goto G
}
if 5<uint32(l1){goto d
}
if l1==3{goto d
}
if l2==0{goto d
}
if l3!=0{goto d
}
Fn17928(m)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
Fn17929(m,9131654,143,9402995)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
a7=0
Fn17930(m,3,118,a7,a7)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
return 0
G:Fn17928(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn17929(m,9131654,135,9402995)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
a6=0
Fn17930(m,3,118,a6,a6)
a=m.M
dq=m.ExcPending
if dq==0{return 0
}
a:return 0
d:f=Fn18721(m,2048,2,9131654,147)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if f==0{goto H
}
Fn17286(m,l6)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
B=Fn17288(m,l6)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if B==0{goto I
}
if 2048<l1{goto J
}
C=64
K:if l2!=0{goto L
}
a8=3
M:if l2!=0{goto N
}
a9=1
O:if uint32(l1)<513{goto P
}
ba=128
Q:if uint32(l1)<4097{goto R
}
bb=2048
S:if uint32(l1)<2049{goto T
}
bc=bb
U:if uint32(l1)<1025{goto V
}
i=bc
W:bd=1
be=i-bd
bf=i<<(uint(bd)%32)
bg=base.B2i32(uint32(l1)<32)
c=a5
g:if l3==0{goto X
}
Fn17286(m,l6)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bY=int32(*_u16(a,uint32(bf)+uint32(_consts[82])))
ac=Fn17288(m,l6)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if ac==0{goto c
}
bZ= *_i32(a,uint32(l3)+4)
if 1<bZ{goto Y
}
if bZ!=1{goto Z
}
dO= *_i32(a,uint32(l3))
dP= *_i32(a,uint32(dO))
ad=dP
h:if uint32(bY)<uint32(ad){goto aa
}
b1=bY
ab:dS=Fn17646(m,l0,l1,l6)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==0{goto c
}
ac:dU=Fn17297(m,0,ac,l0,l3,l6)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU==0{goto c
}
dW=Fn17351(m,l0,l0,ac)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW==0{goto c
}
if l4==0{goto ad
}
d0=Fn17348(m,l0,l0,l4)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{goto c
}
ae:af=0
ag= *_i32(a,uint32(l0)+4)
ah=ag-1
d2=int32(*_u8(a,uint32(l0)+16))
if d2&4!=0{goto af
}
if ag==0{goto ag
}
d4= *_i32(a,uint32(l0))
as= *_i32(a,uint32(d4+ah<<2))
ck=0
cl=16
at=int32(uint32(as)>>(uint(cl)%32))
if at!=0{goto ah
}
cm=ck
ai:if at!=0{goto aj
}
au=as
ak:av=int32(uint32(au)>>8)
if av!=0{goto al
}
cn=0
am:if av!=0{goto an
}
aw=au
ao:ax=int32(uint32(aw)>>4)
if ax!=0{goto ap
}
co=0
aq:if ax!=0{goto ar
}
ay=aw
as:az=int32(uint32(ay)>>2)
if az!=0{goto at
}
cp=0
au:if az!=0{goto av
}
cq=ay
aw:aA=ah<<5|base.B2i32(as!=ck)|cm|cn|co|cp+base.B2i32(1<uint32(cq))
i:if l1<=aA{goto ax
}
ay:d7=Fn17348(m,l0,l0,l3)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7==0{goto c
}
az:r=2
cs=1
aA:ct=int32(*_u16(a,uint32(r)+uint32(_consts[83])))
dj=0
if ct==0{goto aB
}
e= *_i32(a,uint32(l0)+4)
if e<=0{goto aC
}
a3=base.I64_extend_i32_u(ct)
cu= *_i32(a,uint32(l0))
if e!=1{goto aD
}
cA=e
dm=dj
aE:e8=int64(*_u32(a,uint32(cu+cA<<2-4)))
e9=base.I64_rem_u_s(e8|dm<<32,a3)
dn=e9
aF:t=base.I32_wrap_i64(dn)
j:if t== -1{goto c
}
*_u16(a,uint32(r+f))=uint16(t)
cB=cs+1
if i!=cB{r=r+2
cs=cB
goto aA
}
h=0
aG:u=2
cC=be
aH:aC=int32(*_u16(a,uint32(u)+uint32(_consts[83])))
if bg&base.B2i32(0<=h)!=0{goto aI
}
aJ:eb=int32(*_u16(a,uint32(u+f)))
cE=base.I32_rem_u_s(h+eb,aC)
if l2!=0{goto aK
}
if cE!=0{goto k
}
aL:cF= *_i32(a,uint32(l3)+4)
if 1<cF{goto aM
}
if cF!=1{goto aN
}
ec= *_i32(a,uint32(l3))
ed= *_i32(a,uint32(ec))
aE=ed
l:cG=aE+h
if uint32(b1^-1)<uint32(cG){goto aO
}
h=cG
goto aG
H:return 0
b:Fn18829(m,f,9131654,204)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if l6!=0{goto aP
}
m:return b
I:b=a5
goto b
J:C=128
goto K
L:a8=5
goto M
N:a9=3
goto O
P:ba=64
goto Q
R:bb=1024
goto S
T:bc=384
goto U
V:i=ba
goto W
aQ:b=c4
goto b
n:if l5==0{goto e
}
cY=0
ey= *_i32(a,uint32(l5))
switch ey-1{case 0:goto aR
case 1:goto aS
default:b=cY
goto b
}
X:dx=int32(*_u16(a,uint32(bf)+uint32(_consts[82])))
bh=1
dy=Fn17648(m,l0,l1,bh,bh,l6)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if dy==0{goto aT
}
aU:if l2==0{goto o
}
dA=Fn17327(m,l0,1)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=0{goto o
}
b=0
goto b
aT:b=0
goto b
aV:b=0
goto b
o:k=2
bi=1
aW:bj=int32(*_u16(a,uint32(k)+uint32(_consts[83])))
de=0
if bj==0{goto aX
}
d= *_i32(a,uint32(l0)+4)
if d<=0{goto aY
}
a1=base.I64_extend_i32_u(bj)
bk= *_i32(a,uint32(l0))
if d!=1{goto aZ
}
bq=d
dh=de
a0:e3=int64(*_u32(a,uint32(bk+bq<<2-4)))
e4=base.I64_rem_u_s(e3|dh<<32,a1)
di=e4
a1:n=base.I32_wrap_i64(di)
p:if n== -1{goto a2
}
*_u16(a,uint32(k+f))=uint16(n)
br=bi+1
if i!=br{k=k+2
bi=br
goto aW
}
g=0
a3:o=2
bs=be
a4:D=int32(*_u16(a,uint32(o)+uint32(_consts[83])))
if bg&base.B2i32(0<=g)!=0{goto a5
}
a6:dE=int32(*_u16(a,uint32(o+f)))
bu=base.I32_rem_u_s(g+dE,D)
if l2!=0{goto a7
}
if bu!=0{goto q
}
bv=2
a8:bw=bv+g
if uint32(bw)<=uint32(dx^-1){g=bw
goto a3
}
a9:bX=1
dK=Fn17648(m,l0,l1,bX,bX,l6)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if dK!=0{goto aU
}
goto aV
aX:n= -1
goto p
aY:n=0
goto p
aZ:bl=d&2147483646
l=d<<2+bk-8
bm=d
df=de
ba:e0=int64(*_u32(a,uint32(l)))
e1=int64(*_u32(a,uint32(l+4)))
dg=32
e2=base.I64_rem_u_s(e1|df<<(uint(dg)%64),a1)
a2=base.I64_rem_u_s(e0|e2<<(uint(dg)%64),a1)
bn=2
bo=bm-bn
bp=bl-bn
if bp!=0{bl=bp
l=l-8
bm=bo
df=a2
goto ba
}
if d&1==0{di=a2
goto a1
}
bq=bo
dh=a2
goto a0
a2:b=0
goto b
bb:dF=Fn17397(m,l0,g)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF==0{goto bc
}
F=0
G= *_i32(a,uint32(l0)+4)
H=G-1
dH=int32(*_u8(a,uint32(l0)+16))
if dH&4!=0{goto bd
}
if G==0{goto be
}
dJ= *_i32(a,uint32(l0))
T= *_i32(a,uint32(dJ+H<<2))
bQ=0
bR=16
U=int32(uint32(T)>>(uint(bR)%32))
if U!=0{goto bf
}
bS=bQ
bg:if U!=0{goto bh
}
V=T
bi:W=int32(uint32(V)>>8)
if W!=0{goto bj
}
bT=0
bk:if W!=0{goto bl
}
X=V
bm:Y=int32(uint32(X)>>4)
if Y!=0{goto bn
}
bU=0
bo:if Y!=0{goto bp
}
Z=X
bq:aa=int32(uint32(Z)>>2)
if aa!=0{goto br
}
bV=0
bs:if aa!=0{goto bt
}
bW=Z
bu:ab=H<<5|base.B2i32(T!=bQ)|bS|bT|bU|bV+base.B2i32(1<uint32(bW))
r:if ab==l1{goto n
}
goto a9
s:goto bb
a5:bt= *_i32(a,uint32(l0)+4)
if 1<bt{goto bv
}
if bt!=1{goto bw
}
dC= *_i32(a,uint32(l0))
dD= *_i32(a,uint32(dC))
E=dD
t:if uint32(E+g)<uint32(D*D){goto s
}
goto a6
bv:E= -1
goto t
bw:E=0
goto t
q:bx=bs-1
if bx!=0{o=o+2
bs=bx
goto a4
}
goto s
a7:if 2<=uint32(bu){goto q
}
bv=4
goto a8
bc:b=0
goto b
bd:by= *_i32(a,uint32(l0)+8)
if 0<by{goto bx
}
bO=F
by:if G!=0{goto bz
}
bP=0
bA:ab=bP
goto r
bx:dI= *_i32(a,uint32(l0))
I=dI
p=H
bz=F
bA=by
bB=F
bB:if p!=0{goto bC
}
J= -1
bD:bC=0
bD=16
K= *_i32(a,uint32(I))
L=int32(uint32(K)>>(uint(bD)%32))
if L!=0{goto bE
}
bE=bC
bF:bF=0
if L!=0{goto bG
}
N=K
bH:O=int32(uint32(N)>>8)
if O!=0{goto bI
}
bG=bF
bJ:if O!=0{goto bK
}
P=N
bL:Q=int32(uint32(P)>>4)
if Q!=0{goto bM
}
bH=0
bN:if Q!=0{goto bO
}
R=P
bP:S=int32(uint32(R)>>2)
if S!=0{goto bQ
}
bI=0
bR:if S!=0{goto bS
}
bJ=R
bT:if p!=0{goto bU
}
bK=bE|base.B2i32(K!=bF)|bG|bH|bI+base.B2i32(1<uint32(bJ))
bV:bL=(J^-1)&32+bz+bK
bM=1
bN=bA-bM
if bN!=0{I=I+4
p=p-bM
bz=bL
bA=bN
bB=J
goto bB
}
bO=bL
goto by
bC:J=bB
goto bD
bE:bE=bD
goto bF
bG:N=L
goto bH
bI:bG=8
goto bJ
bK:P=O
goto bL
bM:bH=4
goto bN
bO:R=Q
goto bP
bQ:bI=2
goto bR
bS:bJ=S
goto bT
bU:bK=bC
goto bV
bz:bP=bO
goto bA
be:ab=0
goto r
bf:bS=bR
goto bg
bh:V=U
goto bi
bj:bT=8
goto bk
bl:X=W
goto bm
bn:bU=4
goto bo
bp:Z=Y
goto bq
br:bV=2
goto bs
bt:bW=aa
goto bu
c:if l6!=0{goto bW
}
u:b=0
goto b
Y:ad= -1
goto h
Z:ad=0
goto h
aa:b0= *_i32(a,uint32(l3)+4)
if 1<b0{goto bX
}
if b0!=1{goto bY
}
dQ= *_i32(a,uint32(l3))
dR= *_i32(a,uint32(dQ))
ae=dR
v:b1=ae
goto ab
bX:ae= -1
goto v
bY:ae=0
goto v
ad:dY=Fn17397(m,l0,a9)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY!=0{goto ae
}
goto c
af:b2= *_i32(a,uint32(l0)+8)
if 0<b2{goto bZ
}
ci=af
b0:if ag!=0{goto b1
}
cj=0
b2:aA=cj
goto i
bZ:d3= *_i32(a,uint32(l0))
ai=d3
q=ah
b3=af
b4=b2
b5=af
b3:if q!=0{goto b4
}
aj= -1
b5:b6=0
b7=16
ak= *_i32(a,uint32(ai))
al=int32(uint32(ak)>>(uint(b7)%32))
if al!=0{goto b6
}
b8=b6
b7:b9=0
if al!=0{goto b8
}
am=ak
b9:an=int32(uint32(am)>>8)
if an!=0{goto ca
}
ca=b9
cb:if an!=0{goto cc
}
ao=am
cd:ap=int32(uint32(ao)>>4)
if ap!=0{goto ce
}
cb=0
cf:if ap!=0{goto cg
}
aq=ao
ch:ar=int32(uint32(aq)>>2)
if ar!=0{goto ci
}
cc=0
cj:if ar!=0{goto ck
}
cd=aq
cl:if q!=0{goto cm
}
ce=b8|base.B2i32(ak!=b9)|ca|cb|cc+base.B2i32(1<uint32(cd))
cn:cf=(aj^-1)&32+b3+ce
cg=1
ch=b4-cg
if ch!=0{ai=ai+4
q=q-cg
b3=cf
b4=ch
b5=aj
goto b3
}
ci=cf
goto b0
b4:aj=b5
goto b5
b6:b8=b7
goto b7
b8:am=al
goto b9
ca:ca=8
goto cb
cc:ao=an
goto cd
ce:cb=4
goto cf
cg:aq=ap
goto ch
ci:cc=2
goto cj
ck:cd=ar
goto cl
cm:ce=b6
goto cn
b1:cj=ci
goto b2
ag:aA=0
goto i
ah:cm=cl
goto ai
aj:au=at
goto ak
al:cn=8
goto am
an:aw=av
goto ao
ap:co=4
goto aq
ar:ay=ax
goto as
at:cp=2
goto au
av:cq=az
goto aw
ax:cr= *_i32(a,uint32(l0)+4)
if 1<cr{goto co
}
if cr!=1{goto cp
}
d5= *_i32(a,uint32(l0))
d6= *_i32(a,uint32(d5))
aB=d6
w:if uint32(a8)<=uint32(aB){goto az
}
goto ay
co:aB= -1
goto w
cp:aB=0
goto w
aB:t= -1
goto j
aC:t=0
goto j
aD:cv=e&2147483646
s=e<<2+cu-8
cw=e
dk=dj
cq:e5=int64(*_u32(a,uint32(s)))
e6=int64(*_u32(a,uint32(s+4)))
dl=32
e7=base.I64_rem_u_s(e6|dk<<(uint(dl)%64),a3)
a4=base.I64_rem_u_s(e5|e7<<(uint(dl)%64),a3)
cx=2
cy=cw-cx
cz=cv-cx
if cz!=0{cv=cz
s=s-8
cw=cy
dk=a4
goto cq
}
if e&1==0{dn=a4
goto aF
}
cA=cy
dm=a4
goto aE
aO:eo=Fn17646(m,l0,l1,l6)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo!=0{goto ac
}
goto c
cr:ee=Fn17397(m,l0,h)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if l6!=0{goto cs
}
x:if ee!=0{goto n
}
b=0
goto b
y:goto cr
aI:cD= *_i32(a,uint32(l0)+4)
if 1<cD{goto ct
}
if cD!=1{goto cu
}
d9= *_i32(a,uint32(l0))
ea= *_i32(a,uint32(d9))
aD=ea
z:if uint32(aD+h)<uint32(aC*aC){goto y
}
goto aJ
ct:aD= -1
goto z
cu:aD=0
goto z
k:cH=cC-1
if cH!=0{u=u+2
cC=cH
goto aH
}
goto y
aK:if uint32(cE)<2{goto aL
}
goto k
aM:aE= -1
goto l
aN:aE=0
goto l
cs:cI= *_i32(a,uint32(l6)+36)
if cI!=0{goto cv
}
eg= *_i32(a,uint32(l6)+24)
cJ=eg-1
*_i32(a,uint32(l6)+24)=cJ
aF= *_i32(a,uint32(l6)+32)
eh= *_i32(a,uint32(l6)+20)
v= *_i32(a,uint32(eh+cJ<<2))
if uint32(aF)<=uint32(v){goto A
}
cK= *_i32(a,uint32(l6)+12)
w=aF-v
*_i32(a,uint32(l6)+12)=cK-w
aG=1
aH=(cK-aG)&15
if w&aG==0{aI=w
aJ=aH
goto B
}
cL=1
cM=w-cL
if aH!=0{aI=cM
aJ=aH-cL
goto B
}
ei= *_i32(a,uint32(l6)+4)
ej= *_i32(a,uint32(ei)+320)
*_i32(a,uint32(l6)+4)=ej
aI=cM
aJ=15
B:if aF==v+aG{goto A
}
aK=aJ
cN=aI
cw:if aK==0{goto cx
}
aL=aK-1
cy:if aL!=0{goto cz
}
em= *_i32(a,uint32(l6)+4)
en= *_i32(a,uint32(em)+320)
*_i32(a,uint32(l6)+4)=en
cO=15
cA:cP=cN-2
if cP!=0{aK=cO
cN=cP
goto cw
}
A: *_i32(a,uint32(l6)+40)=0
*_i32(a,uint32(l6)+32)=v
goto x
cv: *_i32(a,uint32(l6)+36)=cI-1
goto x
cx:ek= *_i32(a,uint32(l6)+4)
el= *_i32(a,uint32(ek)+320)
*_i32(a,uint32(l6)+4)=el
aL=15
goto cy
cz:cO=aL-1
goto cA
bW:cQ= *_i32(a,uint32(l6)+36)
if cQ!=0{goto cB
}
eq= *_i32(a,uint32(l6)+24)
cR=eq-1
*_i32(a,uint32(l6)+24)=cR
aM= *_i32(a,uint32(l6)+32)
er= *_i32(a,uint32(l6)+20)
x= *_i32(a,uint32(er+cR<<2))
if uint32(aM)<=uint32(x){goto C
}
cS= *_i32(a,uint32(l6)+12)
y=aM-x
*_i32(a,uint32(l6)+12)=cS-y
aN=1
aO=(cS-aN)&15
if y&aN==0{aP=y
aQ=aO
goto D
}
cT=1
cU=y-cT
if aO!=0{aP=cU
aQ=aO-cT
goto D
}
es= *_i32(a,uint32(l6)+4)
et= *_i32(a,uint32(es)+320)
*_i32(a,uint32(l6)+4)=et
aP=cU
aQ=15
D:if aM==x+aN{goto C
}
aR=aQ
cV=aP
cC:if aR==0{goto cD
}
aS=aR-1
cE:if aS!=0{goto cF
}
ew= *_i32(a,uint32(l6)+4)
ex= *_i32(a,uint32(ew)+320)
*_i32(a,uint32(l6)+4)=ex
cW=15
cG:cX=cV-2
if cX!=0{aR=cW
cV=cX
goto cC
}
C: *_i32(a,uint32(l6)+40)=0
*_i32(a,uint32(l6)+32)=x
goto u
cB: *_i32(a,uint32(l6)+36)=cQ-1
goto u
cD:eu= *_i32(a,uint32(l6)+4)
ev= *_i32(a,uint32(eu)+320)
*_i32(a,uint32(l6)+4)=ev
aS=15
goto cE
cF:cW=aS-1
goto cG
e:aT=c+1
if l2==0{goto cH
}
eF=Fn17386(m,B,l0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if eF==0{goto cI
}
c2=C
cJ:j=0
eH=Fn18129(m,l0,1,l6,j,l5)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
switch eH+1{case 0:b=j
goto b
case 1:c=aT
goto g
default:}
eJ=Fn18129(m,B,1,l6,0,l5)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
switch eJ+1{case 0:b=j
goto b
case 1:c=aT
goto g
default:}
if l5==0{goto f
}
eL= *_i32(a,uint32(l5))
switch eL-1{case 0:goto cK
case 1:goto cL
default:b=j
goto b
}
aS:eB= *_i32(a,uint32(l5)+8)
eC=m.T0[eB].(func(*base.Module,int32,int32,int32)int32)(m,0,c,l5)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC==0{b=cY
goto b
}
goto e
aR:cZ= *_i32(a,uint32(l5)+8)
if cZ==0{goto e
}
ez= *_i32(a,uint32(l5)+4)
m.T0[cZ].(func(*base.Module,int32,int32,int32))(m,0,c,ez)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto e
cH:c0=0
c1=Fn18129(m,l0,C,l6,c0,l5)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if c1==0{c=aT
goto g
}
if c1== -1{b=c0
goto b
}
b=1
goto b
cI:b=0
goto b
f:c4=1
c5=c2-c4
if c5!=0{c2=c5
goto cJ
}
goto aQ
cL:eO= *_i32(a,uint32(l5)+8)
eP=m.T0[eO].(func(*base.Module,int32,int32,int32)int32)(m,2,c,l5)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if eP==0{b=j
goto b
}
goto f
cK:c3= *_i32(a,uint32(l5)+8)
if c3==0{goto f
}
eM= *_i32(a,uint32(l5)+4)
m.T0[c3].(func(*base.Module,int32,int32,int32))(m,2,c,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
goto f
aP:c6= *_i32(a,uint32(l6)+36)
if c6!=0{goto cM
}
eS= *_i32(a,uint32(l6)+24)
c7=eS-1
*_i32(a,uint32(l6)+24)=c7
aU= *_i32(a,uint32(l6)+32)
eT= *_i32(a,uint32(l6)+20)
z= *_i32(a,uint32(eT+c7<<2))
if uint32(aU)<=uint32(z){goto E
}
c8= *_i32(a,uint32(l6)+12)
A=aU-z
*_i32(a,uint32(l6)+12)=c8-A
aV=1
aW=(c8-aV)&15
if A&aV==0{aX=A
aY=aW
goto F
}
c9=1
da=A-c9
if aW!=0{aX=da
aY=aW-c9
goto F
}
eU= *_i32(a,uint32(l6)+4)
eV= *_i32(a,uint32(eU)+320)
*_i32(a,uint32(l6)+4)=eV
aX=da
aY=15
F:if aU==z+aV{goto E
}
aZ=aY
db=aX
cN:if aZ==0{goto cO
}
a0=aZ-1
cP:if a0!=0{goto cQ
}
eY= *_i32(a,uint32(l6)+4)
eZ= *_i32(a,uint32(eY)+320)
*_i32(a,uint32(l6)+4)=eZ
dc=15
cR:dd=db-2
if dd!=0{aZ=dc
db=dd
goto cN
}
E: *_i32(a,uint32(l6)+40)=0
*_i32(a,uint32(l6)+32)=z
goto m
cM: *_i32(a,uint32(l6)+36)=c6-1
goto m
cO:eW= *_i32(a,uint32(l6)+4)
eX= *_i32(a,uint32(eW)+320)
*_i32(a,uint32(l6)+4)=eX
a0=15
goto cP
cQ:dc=a0-1
goto cR
}
func Fn19164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var av,b,aw,ax,ay,az,aA,aB,P,aC,x,aD,aE,aF,y,aG int32
var n,o,z,Q,R,S,T,aH,aI,aJ,A,U,B,aK,V,aL int32
var W,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,g,aY,aZ int32
var a0,X,a1,p,a2,Y,a3,Z,a4,q,a5,r,a6,a7,a8,aa int32
var a9,ab,ba,bb,bc,bd,be,bf,bg,ac,bh,bi,bj,bk,bl,ad int32
var bm,e,bn,bo,C,bp,ae,af,bq,br,bs,bt,f,D,c,bu int32
var s,bv,bw,h,bx,by,bz,E,bA,F,bB,bC,bD,bE,ag,ah int32
var t,bF,ai,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,aj int32
var bS,k,G,ak,bT,bU,al,u,v,am,H,bV,I,an,J,K int32
var bW,ao,bX,ap,l,aq,w,bY,ar,d,bZ,b0,b1,as,b2,b3 int32
var L,b4,b5,b6,b7,b8,N,b9,O,at,ca,au,cb,cc,cd,ce int32
var cf,i,cg,ch,j int32
var ci,cj,ck,cl int64
av=m.G0
b=av-256
m.G0=b
aw= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(aw)+16)
ay=Fn19065(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=21{goto j
}
x= *_i32(a,uint32(l0)+8)
aD= *_i32(a,uint32(x)+20)
if aD==0{goto k
}
n= *_i32(a,uint32(x)+28)
o= *_i32(a,uint32(x)+24)
z= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(z)+4)
R= *_i32(a,uint32(Q))
S= *_i32(a,uint32(Q)+8)
T= *_i32(a,uint32(z)+8)
if T==0{goto l
}
aH=Fn17001(m,T)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+4)
A=aH
U=aJ
m:B=0
aK= *_i32(a,uint32(U))
V=b+156
if V!=0{goto n
}
o:W=b+152
aM= *_i32(a,uint32(b)+156)
if W!=0{goto p
}
q:aO= *_i32(a,uint32(b)+152)
aP=Fn19065(m,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==162{goto r
}
aV= *_i32(a,uint32(b)+152)
aW=Fn19064(m,b+160,80,aV,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<0{j=B
goto c
}
s:g=Fn18003(m,o,b+160,n)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if g==0{goto t
}
p=Fn18082(m,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Y= *_i32(a,uint32(g))
if p<=0{goto u
}
if l5!=0{goto v
}
if base.B2i32(Y!=809)&base.B2i32(2<=uint32(Y-982))!=0{goto i
}
u=9408651
v=0
Fn37763(m)
a=m.M
am=Fn37989(m,u,61)
a=m.M
if u==am{goto w
}
H=am-u
bV=int32(*_u8(a,uint32(H)+uint32(_consts[84])))
if bV!=0{l=v
goto e
}
I= *(*int32)(unsafe.Add(a,_consts[85]))
if I==0{l=v
goto e
}
an= *_i32(a,uint32(I))
if an==0{l=v
goto e
}
J=an
K=I+4
x:bW=Fn38000(m,u,J,H)
a=m.M
if bW==0{goto y
}
z:ap= *_i32(a,uint32(K))
if ap!=0{J=ap
K=K+4
goto x
}
l=v
e:aq=l
A:if aq!=0{goto i
}
w=b+16
bY=m.G0
ar=96
d=bY-ar
m.G0=d
bZ=Fn18485(m,l1,l2,S,R,A,g,ar,d)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto B
}
as=0
C:m.G0=d+96
if as!=0{O=32
goto g
}
Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9127078,252,9117867)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
L=0
Fn17930(m,35,107,L,L)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
i=L
d:Fn18832(m,b+16,64)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17981(m,g)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
j=i
c:m.G0=b+256
return j
a:return 0
j:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9127078,201,9117867)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
P=0
Fn17930(m,35,121,P,P)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
j=0
goto c
k:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9127078,206,9117867)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
y=0
Fn17930(m,35,101,y,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
j=y
goto c
l:A=1
U=z
goto m
n:aL= *_i32(a,uint32(aK))
*_i32(a,uint32(V))=aL
goto o
p:aN= *_i32(a,uint32(aM))
*_i32(a,uint32(W))=aN
goto q
r:aR=Fn19055(m,l5)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn19064(m,b+160,80,aR,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if 0<=aT{goto s
}
j=B
goto c
t:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9127078,230,9117867)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
X=0
Fn17930(m,35,118,X,X)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j=B
goto c
u:i=0
goto d
g:at=0
ca= *_i32(a,uint32(l0)+8)
au= *_i32(a,uint32(ca)+20)
cb= *_i32(a,uint32(au)+8)
cc= *_i32(a,uint32(au))
cd=Fn18467(m,o,n,b+160,at,b+16,O,cb,cc,l3,p,b+252)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{i=at
goto d
}
cf= *_i32(a,uint32(b)+252)
*_i32(a,uint32(l4))=cf
i=1
goto d
v:a3= *_i32(a,uint32(b)+156)
Z=0
a4=m.G0
q=a4-16
m.G0=q
a5= *_i32(a,uint32(a3)+4)
r=Fn17040(m,24147152,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if r==0{goto D
}
ab=q+12
ba= *_i32(a,uint32(r))
if ab!=0{goto E
}
F:bc= *_i32(a,uint32(q)+12)
bd=Fn19065(m,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=69{goto G
}
bi= *_i32(a,uint32(r))
bj= *_i32(a,uint32(bi)+4)
bk=Fn17040(m,24147032,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ad=bk
H:Fn17541(m,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=ad
I:m.G0=q+16
if e==0{goto J
}
ae= *_i32(a,uint32(e)+12)
if ae!=0{goto K
}
f=163
L:D=0
if f<=987{goto M
}
switch f-1102{case 0:goto N
case 1:goto O
case 2:goto P
case 3:goto Q
default:}
switch f-988{case 0:goto R
case 1:goto S
default:}
switch f-1193{case 0:goto T
case 1:goto U
default:s=D
}
h:bv=Fn19057(m,s)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
h=Fn18003(m,o,bv,n)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if h==0{goto V
}
F= *_i32(a,uint32(e))
if F!=0{goto W
}
X:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9127078,145,9324013)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17930(m,35,114,8498080,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
k=h
f:G= -1
ak=k
Y:Fn17981(m,ak)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17540(m,e)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
al=0
if G<al{i=al
goto d
}
O=G
goto g
D:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9127078,93,8780993)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
aa=0
Fn17930(m,35,524550,aa,aa)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e=Z
goto I
E:bb= *_i32(a,uint32(ba))
*_i32(a,uint32(ab))=bb
goto F
G:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9127078,99,8780993)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ac=0
Fn17930(m,35,524550,ac,ac)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ad=Z
goto H
J:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9127078,125,9324013)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
C=0
Fn17930(m,35,524556,C,C)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
k=C
goto f
K:af=b+252
if af!=0{goto Z
}
aa:br= *_i32(a,uint32(b)+252)
bs=Fn19065(m,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=bs
goto L
Z:bq= *_i32(a,uint32(ae))
*_i32(a,uint32(af))=bq
goto aa
b:bu= *_i32(a,uint32(c))
s=bu
goto h
U:c=24170192
goto b
T:c=24170184
goto b
Q:c=24170176
goto b
P:c=24170168
goto b
O:c=24170160
goto b
N:c=24170152
goto b
S:c=24170144
goto b
R:c=24170136
goto b
ab:c=24170128
goto b
ac:c=24170120
goto b
ad:c=24170112
goto b
ae:c=24170104
goto b
af:c=24170096
goto b
ag:c=24170088
goto b
M:switch f-797{case 0:goto ag
case 1:goto af
case 2:goto ae
case 3:goto ad
case 4:goto ac
case 5,6,7,8,9,10,11,12:s=D
goto h
case 13:goto ab
default:}
if f==163{c=24170080
goto b
}
s=D
goto h
V:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9127078,138,9324013)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
E=0
Fn17930(m,35,524557,E,E)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
k=E
goto f
ah:ag= *_i32(a,uint32(e)+8)
if ag==0{goto ai
}
ah= *_i32(a,uint32(F)+4)
t=Fn17001(m,ag)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 4294967250<uint32(t-65){goto aj
}
ai=t
ak:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9127078,155,9324013)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b))=ai
Fn17930(m,35,114,9544586,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k=h
goto f
W:bB= *_i32(a,uint32(F))
if bB==4{goto ah
}
goto X
aj:bJ= *_i32(a,uint32(ah)+8)
bK= *_i32(a,uint32(ah))
bL= *_i32(a,uint32(e)+4)
bM=Fn17001(m,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn18485(m,l1,l2,bJ,bK,bM,h,t,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if 0<bO{G=t
ak=h
goto Y
}
Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9127078,163,9324013)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aj=0
Fn17930(m,35,786691,aj,aj)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
k=h
goto f
ai:ai=0
goto ak
i:b5=Fn19160(m,l1,l2,S,R,3,A,p,b+16,g,o,n)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{O=p
goto g
}
Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9127078,285,9117867)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
N=0
Fn17930(m,35,107,N,N)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
i=N
goto d
w:aq=0
goto A
al:l=ao+1
goto e
y:ao=J+H
bX=int32(*_u8(a,uint32(ao)))
if bX==61{goto al
}
goto z
B:ci= *_i64(a,uint32(d)+88)
*_i64(a,uint32(w)+24)=ci
cj= *_i64(a,uint32(d)+80)
*_i64(a,uint32(w)+16)=cj
ck= *_i64(a,uint32(d)+72)
*_i64(a,uint32(w)+8)=ck
cl= *_i64(a,uint32(d)+64)
*_i64(a,uint32(w))=cl
Fn18832(m,d,96)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
as=1
goto C
}
func Fn20093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,aZ,a0,ci,a1,cj,L,ck,N,a2,aa,cl,cm,cn,a3,co int32
var cp,cq,cr,a4,O,t,cs,P,H,F,ab,ac,ad,ct,a5,cu int32
var ae,Q,a6,a7,a8,af,a9,ba,ag,ah,bb,bc,ai,aj,bd,ak int32
var al,be,am,an,bf,bg,bh,bi,bj,bk,bl,bm,cv,ao,bn,bo int32
var ap,bp,aq,ar,bq,as,at,br,au,av,bs,bt,aw,cw,w,x int32
var cx,bu,cy,bv,bw,b,cz,ax,cA,cB,bx,by,cC,bz,v,cD int32
var c,cE,cF,bA,cG,ay,cH,d,cI,e,cJ,f,cK,g,cL,az int32
var cM,cN,cO,cP,cQ,cR,cS,cT,cU,aA,cV,bB,bC,cW,bD,bE int32
var cX,cY,bF,bG,R,bH,aB,S,cZ,c0,c1,c2,aC,aD,bI,bJ int32
var bK,aE,bL,c3,bM,bN,bO,bP,bQ,I,bR,bS,c4,bT,c5,c6 int32
var aF,c7,c8,c9,aG,T,da,db,dc,G,u,dd,J,de,df,dg int32
var dh,di,dj,dk,dl,dm,dn,K,U,bU,bV,do,bW,dp,bX,dq int32
var dr,aH,aI,aJ,bY,ds,dt,bZ,b0,V,W,X,b1,b2,b3,b4 int32
var b5,b6,j,k,l,n,o,p,q,r,s,du,dv,b7,dw,y int32
var z,A,B,C,D,E,aK,b8,aL,h,aM,aN,aO,aP,aQ,aR int32
var dx,dy,dz,dA,b9,dB,ca,aS,dC,Y,cb,Z,aT,aU,cc,cd int32
var dD,dE,aV,aW,aX,ce,dF,dG,aY,dH,dI,cf,cg,dJ,dK,dL int32
var ch int32
i=0
aZ=l0+8
a0= *_i32(a,uint32(aZ))
if a0==i{goto l
}
L=a0
m:if l1==0{goto n
}
O= *_i32(a,uint32(l0)+4)
t=0
cs=m.G0
P=cs-16
m.G0=P
*_i32(a,uint32(P)+12)=l4
H= *_i32(a,uint32(O)+8)
F= *_i32(a,uint32(H)+40)
if F!=0{goto o
}
w=i
p:x=Fn18082(m,L)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
bu= *_i32(a,uint32(O)+44)
cy= *_i32(a,uint32(O)+48)
if l5<0{goto e
}
if w==0{goto e
}
bv=0
if x<=bv{y=bv
z=t
A=i
B=i
C=i
D=i
E=i
goto c
}
bw= *_i32(a,uint32(l2))
if bw!=0{goto q
}
r:b=Fn17080(m,0,P+12,l5,24390556)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if b==0{goto s
}
ax=104
cA= *_i32(a,uint32(b)+8)
cB= *_i32(a,uint32(cA))
if x!=cB{goto t
}
bx= *_i32(a,uint32(b)+12)
by= *_i32(a,uint32(bx)+8)
cC= *_i32(a,uint32(b)+8)
bz= *_i32(a,uint32(cC)+8)
v= *_i32(a,uint32(bx))
cD= *_i32(a,uint32(l2))
if uint32(cD)<uint32(v){goto u
}
c=Fn17281(m,bu)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if c==0{goto v
}
Fn17286(m,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bA=Fn17288(m,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ay=Fn17288(m,c)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if ay==0{goto w
}
d=Fn18827(m,v,9121230,357)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
e=Fn18721(m,2,w,9121230,358)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
f=Fn18827(m,x,9121230,359)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if d==0{y=c
z=t
A=b
B=d
C=i
D=e
E=f
goto c
}
if e==0{y=c
z=t
A=b
B=d
C=i
D=e
E=f
goto c
}
if f==0{y=c
z=t
A=b
B=d
C=i
D=e
E=f
goto c
}
g=Fn17759(m,H)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if g==0{goto x
}
az=375
cM= *_i32(a,uint32(b))
cN= *_i32(a,uint32(b)+4)
cO=Fn17774(m,H,g,cM,cN,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO==0{goto y
}
cQ= *_i32(a,uint32(O)+16)
cR=Fn17781(m,H,g,0,g,cQ,c)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto z
}
cT=Fn17776(m,H,g,bA,ay,c)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==0{goto A
}
aA=383
if w<0{goto B
}
cV=Fn17320(m,bA,e,w,0,1)
a=m.M
bB=cV
C:if bB<0{goto D
}
bC=w+e
if w<0{goto E
}
cW=Fn17320(m,ay,bC,w,0,1)
a=m.M
bD=cW
F:if bD<0{goto G
}
bE=0
cX=Fn20088(m,d,v,e,w<<1,bE,bE,L,bu,cy)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto H
}
bF=388
if v==0{j=c
k=ax
l=t
n=bF
o=b
p=d
q=g
r=e
s=f
goto b
}
bG=v&3
R=0
if 4<=uint32(v){goto I
}
bI=R
bJ=R
J:bK=bI
aE=bJ+d
bL=bG
K:c3=int32(*_u8(a,uint32(aE)))
bM=bK|c3
bN=1
bO=bL-bN
if bO!=0{bK=bM
aE=aE+bN
bL=bO
goto K
}
bP=bM
L:if bP==0{goto M
}
bQ=0
if v!=1{goto N
}
T=bQ
O:da=int32(*_u8(a,uint32(T+d)))
db=int32(*_u8(a,uint32(T+by)))
dc=da^db
*_u8(a,uint32(T+l1))=uint8(dc)
P:G=524294
u=Fn17984(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if u==0{goto Q
}
J=406
de=Fn17990(m,u,L)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de==0{j=c
k=G
l=u
n=J
o=b
p=d
q=g
r=e
s=f
goto b
}
dg=Fn17992(m,u,e,w)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{j=c
k=G
l=u
n=J
o=b
p=d
q=g
r=e
s=f
goto b
}
di=Fn17992(m,u,l1,v)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di==0{j=c
k=G
l=u
n=J
o=b
p=d
q=g
r=e
s=f
goto b
}
dk=Fn17992(m,u,bC,w)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk==0{j=c
k=G
l=u
n=J
o=b
p=d
q=g
r=e
s=f
goto b
}
dm=Fn17993(m,u,f,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm==0{j=c
k=G
l=u
n=J
o=b
p=d
q=g
r=e
s=f
goto b
}
K=0
if x==K{goto R
}
if x!=1{goto S
}
aJ=K
bY=K
T:ds=int32(*_u8(a,uint32(f+aJ)))
dt=int32(*_u8(a,uint32(bz+aJ)))
bZ=bY|(ds^dt)
U:b0=bZ
V:if b0!=0{goto W
}
*_i32(a,uint32(l2))=v
aL=1
h=c
aM=u
aN=b
aO=d
aP=g
aQ=e
aR=f
f:Fn18829(m,aO,9121230,422)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Fn18829(m,aQ,9121230,423)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn18829(m,aR,9121230,424)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn17756(m,aP)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if h!=0{goto X
}
g:Fn17285(m,h)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn17094(m,aN,24390556)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn17985(m,aM)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
m.G0=P+16
ch=aL
Y:return ch
l:ci= *_i32(a,uint32(l0))
a1=Fn20069(m,aZ,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if a1==0{ch=i
goto Y
}
L=a1
goto m
a:return 0
n:ck=m.G0
N=ck-16
m.G0=N
*_i32(a,uint32(N)+12)=l4
a2=0
aa=Fn17080(m,a2,N+12,l5,24390556)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if aa==0{goto Z
}
cp= *_i32(a,uint32(aa)+12)
cq= *_i32(a,uint32(cp))
*_i32(a,uint32(l2))=cq
Fn17094(m,aa,24390556)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
a4=1
aa:m.G0=N+16
return base.B2i32(a4!=0)
Z:Fn17928(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn17929(m,9121230,77,8869777)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
a3=0
Fn17930(m,53,104,a3,a3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
a4=a2
goto aa
o:ab=0
ac= *_i32(a,uint32(F)+4)
ad=ac-1
ct=int32(*_u8(a,uint32(F)+16))
if ct&4!=0{goto ab
}
if ac==0{goto ac
}
cv= *_i32(a,uint32(F))
ao= *_i32(a,uint32(cv+ad<<2))
bn=0
bo=16
ap=int32(uint32(ao)>>(uint(bo)%32))
if ap!=0{goto ad
}
bp=bn
ae:if ap!=0{goto af
}
aq=ao
ag:ar=int32(uint32(aq)>>8)
if ar!=0{goto ah
}
bq=0
ai:if ar!=0{goto aj
}
as=aq
ak:at=int32(uint32(as)>>4)
if at!=0{goto al
}
br=0
am:if at!=0{goto an
}
au=as
ao:av=int32(uint32(au)>>2)
if av!=0{goto ap
}
bs=0
aq:if av!=0{goto ar
}
bt=au
as:aw=ad<<5|base.B2i32(ao!=bn)|bp|bq|br|bs+base.B2i32(1<uint32(bt))
h:cw=base.I32_div_s(aw+7,int32(8))
w=cw
goto p
ab:a5= *_i32(a,uint32(F)+8)
if 0<a5{goto at
}
bl=ab
au:if ac!=0{goto av
}
bm=0
aw:aw=bm
goto h
at:cu= *_i32(a,uint32(F))
ae=cu
Q=ad
a6=ab
a7=a5
a8=ab
ax:if Q!=0{goto ay
}
af= -1
az:a9=0
ba=16
ag= *_i32(a,uint32(ae))
ah=int32(uint32(ag)>>(uint(ba)%32))
if ah!=0{goto aA
}
bb=a9
aB:bc=0
if ah!=0{goto aC
}
ai=ag
aD:aj=int32(uint32(ai)>>8)
if aj!=0{goto aE
}
bd=bc
aF:if aj!=0{goto aG
}
ak=ai
aH:al=int32(uint32(ak)>>4)
if al!=0{goto aI
}
be=0
aJ:if al!=0{goto aK
}
am=ak
aL:an=int32(uint32(am)>>2)
if an!=0{goto aM
}
bf=0
aN:if an!=0{goto aO
}
bg=am
aP:if Q!=0{goto aQ
}
bh=bb|base.B2i32(ag!=bc)|bd|be|bf+base.B2i32(1<uint32(bg))
aR:bi=(af^-1)&32+a6+bh
bj=1
bk=a7-bj
if bk!=0{ae=ae+4
Q=Q-bj
a6=bi
a7=bk
a8=af
goto ax
}
bl=bi
goto au
ay:af=a8
goto az
aA:bb=ba
goto aB
aC:ai=ah
goto aD
aE:bd=8
goto aF
aG:ak=aj
goto aH
aI:be=4
goto aJ
aK:am=al
goto aL
aM:bf=2
goto aN
aO:bg=an
goto aP
aQ:bh=a9
goto aR
av:bm=bl
goto aw
ac:aw=0
goto h
ad:bp=bo
goto ae
af:aq=ap
goto ag
ah:bq=8
goto ai
aj:as=ar
goto ak
al:br=4
goto am
an:au=at
goto ao
ap:bs=2
goto aq
ar:bt=av
goto as
c:aK=0
b8= *_i32(a,uint32(l2))
if b8==aK{aL=aK
h=y
aM=z
aN=A
aO=B
aP=C
aQ=D
aR=E
goto f
}
base.MemoryFill(m,l1,int32(0),b8)
aL=aK
h=y
aM=z
aN=A
aO=B
aP=C
aQ=D
aR=E
goto f
e:y=0
z=t
A=i
B=i
C=i
D=i
E=i
goto c
q:base.MemoryFill(m,l1,int32(255),bw)
goto r
b:Fn17928(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn17929(m,9121230,n,8474085)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
b7=0
Fn17930(m,53,k,b7,b7)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
y=j
z=l
A=o
B=p
C=q
D=r
E=s
goto c
i:j=b2
k=b3
l=t
n=b4
o=b5
p=i
q=b6
r=i
s=i
goto b
d:b1=0
b2=b1
b3=V
b4=W
b5=X
b6=b1
goto i
s:V=100
W=325
X=0
goto d
t:V=ax
W=330
X=b
goto d
u:V=107
W=338
X=b
goto d
v:V=524291
W=344
X=b
goto d
w:b2=c
b3=524291
b4=353
b5=b
b6=0
goto i
x:j=c
k=524304
l=t
n=366
o=b
p=d
q=0
r=e
s=f
goto b
y:j=c
k=524304
l=t
n=az
o=b
p=d
q=g
r=e
s=f
goto b
z:j=c
k=524304
l=t
n=az
o=b
p=d
q=g
r=e
s=f
goto b
A:j=c
k=524304
l=t
n=az
o=b
p=d
q=g
r=e
s=f
goto b
B:bB= -1
goto C
D:j=c
k=786691
l=t
n=aA
o=b
p=d
q=g
r=e
s=f
goto b
E:bD= -1
goto F
G:j=c
k=786691
l=t
n=aA
o=b
p=d
q=g
r=e
s=f
goto b
H:j=c
k=786691
l=t
n=aA
o=b
p=d
q=g
r=e
s=f
goto b
I:bH=R
aB=R
aS:S=aB+d
cZ=int32(*_u8(a,uint32(S)))
c0=int32(*_u8(a,uint32(S+1)))
c1=int32(*_u8(a,uint32(S+2)))
c2=int32(*_u8(a,uint32(S+3)))
aC=bH|cZ|c0|c1|c2
aD=aB+4
if v&-4!=aD{bH=aC
aB=aD
goto aS
}
if bG==0{bP=aC
goto L
}
bI=aC
bJ=aD
goto J
M:j=c
k=ax
l=0
n=bF
o=b
p=d
q=g
r=e
s=f
goto b
N:I=bQ
aT:bR=I+l1
bS=I+d
c4=int32(*_u8(a,uint32(bS)))
bT=I+by
c5=int32(*_u8(a,uint32(bT)))
c6=c4^c5
*_u8(a,uint32(bR))=uint8(c6)
aF=1
c7=int32(*_u8(a,uint32(bS+aF)))
c8=int32(*_u8(a,uint32(bT+aF)))
c9=c7^c8
*_u8(a,uint32(bR+aF))=uint8(c9)
aG=I+2
if v&-2!=aG{I=aG
goto aT
}
if v&1==0{goto P
}
T=aG
goto O
Q:j=c
k=G
l=0
n=397
o=b
p=d
q=g
r=e
s=f
goto b
R:b0=0
goto V
S:U=K
bU=K
aU:bV=f+U
do=int32(*_u8(a,uint32(bV)))
bW=bz+U
dp=int32(*_u8(a,uint32(bW)))
bX=1
dq=int32(*_u8(a,uint32(bV+bX)))
dr=int32(*_u8(a,uint32(bW+bX)))
aH=bU|(do^dp)|(dq^dr)
aI=U+2
if x&-2!=aI{U=aI
bU=aH
goto aU
}
if x&1==0{bZ=aH
goto U
}
aJ=aI
bY=aH
goto T
W:j=c
k=102
l=u
n=411
o=b
p=d
q=g
r=e
s=f
goto b
X:b9= *_i32(a,uint32(h)+36)
if b9!=0{goto aV
}
dB= *_i32(a,uint32(h)+24)
ca=dB-1
*_i32(a,uint32(h)+24)=ca
aS= *_i32(a,uint32(h)+32)
dC= *_i32(a,uint32(h)+20)
Y= *_i32(a,uint32(dC+ca<<2))
if uint32(aS)<=uint32(Y){goto j
}
cb= *_i32(a,uint32(h)+12)
Z=aS-Y
*_i32(a,uint32(h)+12)=cb-Z
aT=1
aU=(cb-aT)&15
if Z&aT==0{aV=Z
aW=aU
goto k
}
cc=1
cd=Z-cc
if aU!=0{aV=cd
aW=aU-cc
goto k
}
dD= *_i32(a,uint32(h)+4)
dE= *_i32(a,uint32(dD)+320)
*_i32(a,uint32(h)+4)=dE
aV=cd
aW=15
k:if aS==Y+aT{goto j
}
aX=aW
ce=aV
aW:if aX==0{goto aX
}
aY=aX-1
aY:if aY!=0{goto aZ
}
dH= *_i32(a,uint32(h)+4)
dI= *_i32(a,uint32(dH)+320)
*_i32(a,uint32(h)+4)=dI
cf=15
a0:cg=ce-2
if cg!=0{aX=cf
ce=cg
goto aW
}
j: *_i32(a,uint32(h)+40)=0
*_i32(a,uint32(h)+32)=Y
goto g
aV: *_i32(a,uint32(h)+36)=b9-1
goto g
aX:dF= *_i32(a,uint32(h)+4)
dG= *_i32(a,uint32(dF)+320)
*_i32(a,uint32(h)+4)=dG
aY=15
goto aY
aZ:cf=aY-1
goto a0
}
func Fn20177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aZ,a0,a1,s,t,a2,a3,a4,a5,af,k,I,ag,J,K,L int32
var N,O,ah,a6,a7,l,ai,aj,P,ak,Q,a8,a9,n,o,b int32
var c,al,R,am,an,S,T,U,u,V,ao,ba,v,ap,aq,ar int32
var bb,bc,as,bd,be,W,w,at,bf,bg,e,p,x,au,av,bh int32
var bi,aw,y,bj,f,ax,z,A,bk,B,bl,ay,bm,bn,bo,bp int32
var az,bq,br,g,X,C,Y,Z,D,aA,bs,bt,h,i,aB,aC int32
var bu,q,E,F,bv,bw,aD,bx,by,bz,bA,aE,bB,bC,aF,aG int32
var aa,ab,ac,aH,r,aI,bD,aJ,ad,aK,aL,j,aM,aN,aO,aP int32
var aQ,bE,bF,aR,aS,bG,bH,G,aT,H,ae,aU,bI,bJ,d,aV int32
var aW,bK int32
var bL,aX,bM,bN,aY int64
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto d
}
a1=m.G0
m.G0=a1-32
bL= *_i64(a,uint32(l0)+56)
aX=bL+base.I64_extend_i32_u(l3)
if uint64(aX)<=68719476704{goto e
}
aV= -1
f:aW=aV
g:bK=m.G0
m.G0=bK+32
return aW
d:base.Wasm_trap_unreachable()
for{}
e:s= *_i32(a,uint32(l0)+376)
t= *_i32(a,uint32(l0)+372)
*_i64(a,uint32(l0)+56)=aX
a2= *_i32(a,uint32(l0)+368)
if a2==0{goto h
}
if l3==0{goto i
}
*_i32(a,uint32(l0)+368)=0
bM= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+388)=bM
bN= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+380)=bN
aY=0
*_i64(a,uint32(l0)+64)=aY
*_i64(a,uint32(l0)+72)=aY
k=16
j:I= *_i32(a,uint32(l0)+12)
ag=k&15
if ag==0{goto k
}
if l3==0{d=k
goto b
}
J=l1
K=l2
L=l3
N=ag
O=k
l:ah=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(O+(l0+380)))=uint8(ah)
a6=int32(*_u8(a,uint32(N+(l0+16))))
a7=ah^a6
*_u8(a,uint32(K))=uint8(a7)
l=1
ai=L-l
aj=K+l
P=O+l
ak=J+l
Q=(N+l)&15
if Q==0{goto m
}
if L!=1{J=ak
K=aj
L=ai
N=Q
O=P
goto l
}
m:if Q!=0{d=P
goto b
}
a8= *_i32(a,uint32(l0)+356)
m.T0[a8].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,l0+380,P)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
n=ak
o=aj
b=0
c=ai
n:al=8
R=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(I,al)
if(n|o)&3!=0{goto o
}
if b==0{e=b
goto c
}
if uint32(c)<16{e=b
goto c
}
bf= *_i32(a,uint32(l0)+356)
m.T0[bf].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,l0+380,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=0
c:if 3072<=uint32(c){goto p
}
C=n
Y=o
Z=R
D=c
q:aA=D&4080
if aA!=0{goto r
}
ab=C
ac=Y
aH=Z
r=D
s:if r==0{d=e
goto b
}
aI=l0+16
m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,aI,s)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aJ=1
ad=aH+aJ
aK=8
*_i32(a,uint32(l0)+12)=int32(uint32((ad^base.I32_rotr(ad,int32(16)))&-16711936)>>(uint(aK)%32))^base.I32_rotr(ad,aK)
aL=0
if r!=aJ{goto t
}
H=aL
ae=e
u:aU=int32(*_u8(a,uint32(ab+H)))
*_u8(a,uint32(l0+380+ae))=uint8(aU)
bI=int32(*_u8(a,uint32(H+aI)))
bJ=aU^bI
*_u8(a,uint32(ac+H))=uint8(bJ)
d=ae+1
b: *_i32(a,uint32(l0)+364)=d
aV=0
goto f
h:a3= *_i32(a,uint32(l0)+364)
k=a3
goto j
i:a4= *_i32(a,uint32(l0)+360)
m.T0[a4].(func(*base.Module,int32,int32))(m,l0- -64,l0+96)
a=m.M
a5=m.ExcPending
if a5==0{af=0
*_i32(a,uint32(l0)+368)=af
aW=af
goto g
}
a:return 0
k:n=l1
o=l2
b=k
c=l3
goto n
o:if c==0{d=b
goto b
}
am=l0+380
an=l0+16
S=n
T=o
U=R
u=0
V=b
ao=c
v:if u==0{goto w
}
aq=U
x:ar=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(V+am))=uint8(ar)
bb=int32(*_u8(a,uint32(u+an)))
bc=ar^bb
*_u8(a,uint32(T))=uint8(bc)
as=V+1
if as==48{goto y
}
W=as
z:w=1
at=ao-w
if at!=0{S=S+w
T=T+w
U=aq
u=(u+w)&15
V=W
ao=at
goto v
}
d=W
goto b
w:m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,an,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
v=U+1
ap=8
*_i32(a,uint32(l0)+12)=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(v,ap)
aq=v
goto x
y:bd= *_i32(a,uint32(l0)+356)
m.T0[bd].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,am,48)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
W=0
goto z
p:p=n
x=o
au=R
av=c
A:bh= *_i32(a,uint32(l0)+356)
m.T0[bh].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,p,3072)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aw=au
y=0
B:m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,l0+16,s)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f=aw+1
ax=16
z=8
*_i32(a,uint32(l0)+12)=int32(uint32((f^base.I32_rotr(f,ax))&-16711936)>>(uint(z)%32))^base.I32_rotr(f,z)
A=y+x
bk= *_i32(a,uint32(l0)+16)
B=y+p
bl= *_i32(a,uint32(B))
*_i32(a,uint32(A))=bk^bl
ay=4
bm= *_i32(a,uint32(l0)+20)
bn= *_i32(a,uint32(B+ay))
*_i32(a,uint32(A+ay))=bm^bn
bo= *_i32(a,uint32(l0)+24)
bp= *_i32(a,uint32(B+z))
*_i32(a,uint32(A+z))=bo^bp
az=12
bq= *_i32(a,uint32(l0)+28)
br= *_i32(a,uint32(B+az))
*_i32(a,uint32(A+az))=bq^br
g=y+ax
if g!=3072{aw=f
y=g
goto B
}
X=av-3072
if 3071<uint32(X){p=g+p
x=g+x
au=f
av=X
goto A
}
C=g+p
Y=g+x
Z=f
D=X
goto q
r:bs= *_i32(a,uint32(l0)+356)
m.T0[bs].(func(*base.Module,int32,int32,int32,int32))(m,l0- -64,l0+96,C,aA)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
h=C
i=Y
aB=Z
aC=D
C:m.T0[t].(func(*base.Module,int32,int32,int32))(m,l0,l0+16,s)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
q=aB+1
E=16
F=8
*_i32(a,uint32(l0)+12)=int32(uint32((q^base.I32_rotr(q,E))&-16711936)>>(uint(F)%32))^base.I32_rotr(q,F)
bv= *_i32(a,uint32(l0)+16)
bw= *_i32(a,uint32(h))
*_i32(a,uint32(i))=bv^bw
aD=4
bx= *_i32(a,uint32(l0)+20)
by= *_i32(a,uint32(h+aD))
*_i32(a,uint32(i+aD))=bx^by
bz= *_i32(a,uint32(l0)+24)
bA= *_i32(a,uint32(h+F))
*_i32(a,uint32(i+F))=bz^bA
aE=12
bB= *_i32(a,uint32(l0)+28)
bC= *_i32(a,uint32(h+aE))
*_i32(a,uint32(i+aE))=bB^bC
aF=h+E
aG=i+E
aa=aC-E
if 15<uint32(aa){h=aF
i=aG
aB=q
aC=aa
goto C
}
ab=aF
ac=aG
aH=q
r=aa
goto s
t:j=aL
D:aM=j+(l0+e)
aN=ab+j
aO=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(aM+380))=uint8(aO)
aP=ac+j
aQ=l0+j
bE=int32(*_u8(a,uint32(aQ+16)))
bF=aO^bE
*_u8(a,uint32(aP))=uint8(bF)
aR=1
aS=int32(*_u8(a,uint32(aN+aR)))
*_u8(a,uint32(aM+381))=uint8(aS)
bG=int32(*_u8(a,uint32(aQ+17)))
bH=aS^bG
*_u8(a,uint32(aP+aR))=uint8(bH)
G=j+2
if r&-2!=G{j=G
goto D
}
aT=G+e
if r&1==0{d=aT
goto b
}
H=G
ae=aT
goto u
}
func Fn22160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,ac,I,Q,R,H,G,b,c,d,e,f,g,h,i,j int32
var k,l,n,o,p,q,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,S,aF,aG,aH,T,U,aI,O,aJ,aK,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,V,W,aL,aM,aN int32
var X,Y,aO,Z,aP,aQ,aR,aa,P,ab,aS,aT,aU,aV,aW,aX int32
var N,aY,K,aZ,a0,a1,L int32
J=0
ac=m.G0
I=ac-80
m.G0=I
*_i32(a,uint32(I)+8)=J
if l0==J{L=J
goto d
}
Q=0
base.MemoryFill(m,I+12,Q,int32(68))
if l1==Q{goto f
}
R= *_i32(a,uint32(l1))
if R==0{goto f
}
H=l1
G=R
b=J
c=J
d=J
e=J
f=J
g=J
h=J
i=J
j=J
k=J
l=J
n=J
o=J
p=J
q=J
j:ad=int32(*_u8(a,uint32(G)))
switch ad-99{case 0:goto k
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
case 10:goto l
case 15:goto m
case 16:goto n
case 18:goto o
}
a:V=H+20
W= *_i32(a,uint32(V))
if W!=0{H=V
G=W
b=r
c=s
d=t
e=u
f=v
g=w
h=x
i=y
j=z
k=A
l=B
n=C
o=D
p=E
q=F
goto j
}
f:aL=Fn22141(m,l0,I+12,l1,I+8)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
if aL==0{L=J
goto d
}
aN= *_i32(a,uint32(I)+8)
if aN!=0{L=1
goto d
}
X= *_i32(a,uint32(l0)+140)
Y= *_i32(a,uint32(l0))
if Y!=0{goto p
}
q:Z= *_i32(a,uint32(I)+72)
if Z==0{goto g
}
aP= *_i32(a,uint32(X)+24)
aQ=Fn18897(m,Z,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
if aQ!=0{goto g
}
N=0
e:aY= *_i32(a,uint32(l0))
if aY==0{L=N
goto d
}
L=N
d:m.G0=I+80
return L
b:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
Fn17929(m,9110360,K,8674423)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
*_i32(a,uint32(I))=G
Fn17930(m,57,252,9040380,I)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
L=J
goto d
o:aK=Fn37990(m,8720376,G+1)
a=m.M
if aK!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if q!=0{goto r
}
*_i32(a,uint32(I)+72)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=H
goto a
n:aG=int32(*_u8(a,uint32(G)+1))
if aG!=116{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aH=int32(*_u8(a,uint32(G)+2))
switch aH-97{case 0:goto s
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
case 17:goto t
}
m:at=int32(*_u8(a,uint32(G)+1))
if at!=101{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
au=int32(*_u8(a,uint32(G)+2))
if au!=115{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
av=int32(*_u8(a,uint32(G)+3))
if av!=101{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aw=int32(*_u8(a,uint32(G)+4))
if aw!=101{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
ax=int32(*_u8(a,uint32(G)+5))
if ax!=100{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
ay=int32(*_u8(a,uint32(G)+6))
if ay!=95{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
az=int32(*_u8(a,uint32(G)+7))
switch az-99{case 0:goto u
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
case 15:goto v
case 17:goto w
}
l:af=int32(*_u8(a,uint32(G)+1))
switch af-97{case 0:goto x
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
case 8:goto y
}
k:ae=Fn37990(m,8667469,G+1)
a=m.M
if ae!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if b==0{*_i32(a,uint32(I)+68)=H
r=H
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
K=76
goto b
y:ao=int32(*_u8(a,uint32(G)+2))
if ao!=110{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
ap=int32(*_u8(a,uint32(G)+3))
if ap!=95{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aq=int32(*_u8(a,uint32(G)+4))
switch aq-101{case 0:goto z
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
case 9:goto A
}
x:ag=int32(*_u8(a,uint32(G)+2))
if ag!=120{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
ah=int32(*_u8(a,uint32(G)+3))
if ah!=95{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
ai=int32(*_u8(a,uint32(G)+4))
switch ai-97{case 0:goto B
default:r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
case 4:goto C
case 13:goto D
case 15:goto E
case 17:}
an=Fn37990(m,8464015,G+5)
a=m.M
if an!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if g!=0{goto F
}
*_i32(a,uint32(I)+20)=H
r=b
s=c
t=d
u=e
v=f
w=H
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
E:am=Fn37990(m,8762708,G+5)
a=m.M
if am!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if f!=0{goto G
}
*_i32(a,uint32(I)+40)=H
r=b
s=c
t=d
u=e
v=H
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
D:al=Fn37990(m,8762924,G+5)
a=m.M
if al!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if e!=0{goto H
}
*_i32(a,uint32(I)+36)=H
r=b
s=c
t=d
u=H
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
C:ak=Fn37990(m,8762340,G+5)
a=m.M
if ak!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if d!=0{goto I
}
*_i32(a,uint32(I)+28)=H
r=b
s=c
t=H
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
B:aj=Fn37990(m,8762811,G+5)
a=m.M
if aj!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if c==0{*_i32(a,uint32(I)+44)=H
r=b
s=H
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
K=116
goto b
I:K=127
goto b
H:K=138
goto b
G:K=149
goto b
F:K=160
goto b
A:as=Fn37990(m,8762924,G+5)
a=m.M
if as!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if i!=0{goto J
}
*_i32(a,uint32(I)+32)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=H
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
z:ar=Fn37990(m,8762340,G+5)
a=m.M
if ar!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if h==0{*_i32(a,uint32(I)+24)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=H
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
K=186
goto b
J:K=197
goto b
w:aC=int32(*_u8(a,uint32(G)+8))
if aC!=105{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aD=int32(*_u8(a,uint32(G)+9))
if aD!=109{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aE=int32(*_u8(a,uint32(G)+10))
if aE!=101{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
S=int32(*_u8(a,uint32(G)+11))
if S!=0{goto K
}
if n!=0{goto L
}
*_i32(a,uint32(I)+52)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=H
D=o
E=p
F=q
goto a
v:aB=Fn37990(m,8533634,G+8)
a=m.M
if aB!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if k!=0{goto M
}
*_i32(a,uint32(I)+56)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=H
B=l
C=n
D=o
E=p
F=q
goto a
u:aA=Fn37990(m,8657191,G+8)
a=m.M
if aA!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if j==0{*_i32(a,uint32(I)+48)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=H
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
K=240
goto b
M:K=251
goto b
K:if S!=95{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
aF=Fn37990(m,8800706,G+12)
a=m.M
if aF!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if l==0{*_i32(a,uint32(I)+60)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=H
C=n
D=o
E=p
F=q
goto a
}
K=278
goto b
L:K=287
goto b
t:aJ=Fn37990(m,8826550,G+3)
a=m.M
if aJ!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if p!=0{goto N
}
*_i32(a,uint32(I)+16)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=H
F=q
goto a
s:T=int32(*_u8(a,uint32(G)+3))
if T!=116{goto O
}
U=int32(*_u8(a,uint32(G)+4))
if U!=101{goto P
}
aI=int32(*_u8(a,uint32(G)+5))
O=aI
h:if O!=0{r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=o
E=p
F=q
goto a
}
if o!=0{goto Q
}
*_i32(a,uint32(I)+12)=H
r=b
s=c
t=d
u=e
v=f
w=g
x=h
y=i
z=j
A=k
B=l
C=n
D=H
E=p
F=q
goto a
O:O=116-T
goto h
P:O=101-U
goto h
Q:K=316
goto b
N:K=327
goto b
r:K=340
goto b
c:return 0
p:aO= *_i32(a,uint32(Y))
if base.B2i32(aO==1)==0{L=0
goto d
}
goto q
g:aa= *_i32(a,uint32(I)+68)
if aa!=0{goto R
}
i:aW=Fn22140(m,l0,I+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
N=aW
goto e
R:P=0
ab= *_i32(a,uint32(X)+16)
if ab==P{N=P
goto e
}
aS=Fn18079(m,ab)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
aU=Fn18915(m,aa,aS)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
if aU==0{N=P
goto e
}
goto i
goto i
}
func Fn22741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,ab,ac,ad,d,e,ae,af,f,n,c,ag,o,ah,ai,aj int32
var bn,bo,bp,p,ak,q,al,am,an,bq,br,bs,r,ao,s,ap int32
var aq,ar,bt,bu,bv,t,as,u,at,au,av,bw,bx,by,v,aw int32
var w,ax,ay,az,bz,bA,bB,x,aA,y,aB,aC,aD,bC,bD,bE int32
var z,aE,A,aF,aG,aH,bF,bG,bH,B,C,aI,D,E,aJ,aK int32
var bI,bJ,bK,aL,aM,aN,h,i,F,g,l,aO,aP,G,aQ,H int32
var I,aR,aS,bL,bM,bN,aT,aU,J,aV,K,L,aW,aX,bO,bP int32
var bQ,aY,aZ,N,a0,O,P,a1,a2,bR,bS,bT,a3,a4,Q,a5 int32
var R,S,a6,a7,bU,bV,bW,a8,a9,T,ba,U,V,bb,bc,bX int32
var bY,bZ,bd,be,W,bf,X,Y,bg,bh,b0,b1,b2,bi,Z,bj int32
var aa,bk,bl,bm,b3,b4,b5,j,k int32
b=l0+2
ab=int32(*_u8(a,uint32(l0)+1))
ac=int32(*_u8(a,uint32(l0)))
ad=int32(uint32(l1)>>3)
if ad!=0{d=l2
e=l3
ae=ab
af=ad
f=ac
for{n=1
c=255
ag=b+(f+n)&c
o=int32(*_u8(a,uint32(ag)))
ah=o+ae
ai=b+ah&c
aj=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(ag))=uint8(aj)
*_u8(a,uint32(ai))=uint8(o)
bn=int32(*_u8(a,uint32(d)))
bo=int32(*_u8(a,uint32(b+(o+aj)&c)))
bp=bn^bo
*_u8(a,uint32(e))=uint8(bp)
p=2
ak=b+(f+p)&c
q=int32(*_u8(a,uint32(ak)))
al=q+ah
am=b+al&c
an=int32(*_u8(a,uint32(am)))
*_u8(a,uint32(ak))=uint8(an)
*_u8(a,uint32(am))=uint8(q)
bq=int32(*_u8(a,uint32(d+n)))
br=int32(*_u8(a,uint32(b+(q+an)&c)))
bs=bq^br
*_u8(a,uint32(e+n))=uint8(bs)
r=3
ao=b+(f+r)&c
s=int32(*_u8(a,uint32(ao)))
ap=s+al
aq=b+ap&c
ar=int32(*_u8(a,uint32(aq)))
*_u8(a,uint32(ao))=uint8(ar)
*_u8(a,uint32(aq))=uint8(s)
bt=int32(*_u8(a,uint32(d+p)))
bu=int32(*_u8(a,uint32(b+(s+ar)&c)))
bv=bt^bu
*_u8(a,uint32(e+p))=uint8(bv)
t=4
as=b+(f+t)&c
u=int32(*_u8(a,uint32(as)))
at=u+ap
au=b+at&c
av=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(as))=uint8(av)
*_u8(a,uint32(au))=uint8(u)
bw=int32(*_u8(a,uint32(d+r)))
bx=int32(*_u8(a,uint32(b+(u+av)&c)))
by=bw^bx
*_u8(a,uint32(e+r))=uint8(by)
v=5
aw=b+(f+v)&c
w=int32(*_u8(a,uint32(aw)))
ax=w+at
ay=b+ax&c
az=int32(*_u8(a,uint32(ay)))
*_u8(a,uint32(aw))=uint8(az)
*_u8(a,uint32(ay))=uint8(w)
bz=int32(*_u8(a,uint32(d+t)))
bA=int32(*_u8(a,uint32(b+(w+az)&c)))
bB=bz^bA
*_u8(a,uint32(e+t))=uint8(bB)
x=6
aA=b+(f+x)&c
y=int32(*_u8(a,uint32(aA)))
aB=y+ax
aC=b+aB&c
aD=int32(*_u8(a,uint32(aC)))
*_u8(a,uint32(aA))=uint8(aD)
*_u8(a,uint32(aC))=uint8(y)
bC=int32(*_u8(a,uint32(d+v)))
bD=int32(*_u8(a,uint32(b+(y+aD)&c)))
bE=bC^bD
*_u8(a,uint32(e+v))=uint8(bE)
z=7
aE=b+(f+z)&c
A=int32(*_u8(a,uint32(aE)))
aF=A+aB
aG=b+aF&c
aH=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(aE))=uint8(aH)
*_u8(a,uint32(aG))=uint8(A)
bF=int32(*_u8(a,uint32(d+x)))
bG=int32(*_u8(a,uint32(b+(A+aH)&c)))
bH=bF^bG
*_u8(a,uint32(e+x))=uint8(bH)
B=8
C=f+B
aI=b+C&c
D=int32(*_u8(a,uint32(aI)))
E=D+aF
aJ=b+E&c
aK=int32(*_u8(a,uint32(aJ)))
*_u8(a,uint32(aI))=uint8(aK)
*_u8(a,uint32(aJ))=uint8(D)
bI=int32(*_u8(a,uint32(d+z)))
bJ=int32(*_u8(a,uint32(b+(D+aK)&c)))
bK=bI^bJ
*_u8(a,uint32(e+z))=uint8(bK)
aL=e+B
aM=d+B
aN=af-n
if aN!=0{d=aM
e=aL
ae=E
af=aN
f=C
continue
}
break
break
}
h=aM
i=aL
F=E
g=C
}else{h=l2
i=l3
F=ab
g=ac
}
l=l1&7
if l==0{j=F
k=g
}else{aO=1
aP=g+aO
G=255
aQ=b+aP&G
H=int32(*_u8(a,uint32(aQ)))
I=H+F
aR=b+I&G
aS=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(aQ))=uint8(aS)
*_u8(a,uint32(aR))=uint8(H)
bL=int32(*_u8(a,uint32(h)))
bM=int32(*_u8(a,uint32(b+(H+aS)&G)))
bN=bL^bM
*_u8(a,uint32(i))=uint8(bN)
if l==aO{j=I
k=aP
}else{aT=2
aU=g+aT
J=255
aV=b+aU&J
K=int32(*_u8(a,uint32(aV)))
L=K+I
aW=b+L&J
aX=int32(*_u8(a,uint32(aW)))
*_u8(a,uint32(aV))=uint8(aX)
*_u8(a,uint32(aW))=uint8(K)
bO=int32(*_u8(a,uint32(h)+1))
bP=int32(*_u8(a,uint32(b+(K+aX)&J)))
bQ=bO^bP
*_u8(a,uint32(i)+1)=uint8(bQ)
if l==aT{j=L
k=aU
}else{aY=3
aZ=g+aY
N=255
a0=b+aZ&N
O=int32(*_u8(a,uint32(a0)))
P=O+L
a1=b+P&N
a2=int32(*_u8(a,uint32(a1)))
*_u8(a,uint32(a0))=uint8(a2)
*_u8(a,uint32(a1))=uint8(O)
bR=int32(*_u8(a,uint32(h)+2))
bS=int32(*_u8(a,uint32(b+(O+a2)&N)))
bT=bR^bS
*_u8(a,uint32(i)+2)=uint8(bT)
if l==aY{j=P
k=aZ
}else{a3=4
a4=g+a3
Q=255
a5=b+a4&Q
R=int32(*_u8(a,uint32(a5)))
S=R+P
a6=b+S&Q
a7=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(a5))=uint8(a7)
*_u8(a,uint32(a6))=uint8(R)
bU=int32(*_u8(a,uint32(h)+3))
bV=int32(*_u8(a,uint32(b+(R+a7)&Q)))
bW=bU^bV
*_u8(a,uint32(i)+3)=uint8(bW)
if l==a3{j=S
k=a4
}else{a8=5
a9=g+a8
T=255
ba=b+a9&T
U=int32(*_u8(a,uint32(ba)))
V=U+S
bb=b+V&T
bc=int32(*_u8(a,uint32(bb)))
*_u8(a,uint32(ba))=uint8(bc)
*_u8(a,uint32(bb))=uint8(U)
bX=int32(*_u8(a,uint32(h)+4))
bY=int32(*_u8(a,uint32(b+(U+bc)&T)))
bZ=bX^bY
*_u8(a,uint32(i)+4)=uint8(bZ)
bd=l-a8
if bd==0{j=V
k=a9
}else{be=g+6
W=255
bf=b+be&W
X=int32(*_u8(a,uint32(bf)))
Y=X+V
bg=b+Y&W
bh=int32(*_u8(a,uint32(bg)))
*_u8(a,uint32(bf))=uint8(bh)
*_u8(a,uint32(bg))=uint8(X)
b0=int32(*_u8(a,uint32(h)+5))
b1=int32(*_u8(a,uint32(b+(X+bh)&W)))
b2=b0^b1
*_u8(a,uint32(i)+5)=uint8(b2)
if bd==1{j=Y
k=be
}else{bi=g+7
Z=255
bj=b+bi&Z
aa=int32(*_u8(a,uint32(bj)))
bk=aa+Y
bl=b+bk&Z
bm=int32(*_u8(a,uint32(bl)))
*_u8(a,uint32(bj))=uint8(bm)
*_u8(a,uint32(bl))=uint8(aa)
b3=int32(*_u8(a,uint32(h)+6))
b4=int32(*_u8(a,uint32(b+(aa+bm)&Z)))
b5=b3^b4
*_u8(a,uint32(i)+6)=uint8(b5)
j=bk
k=bi
}
}
}
}
}
}
}
*_u8(a,uint32(l0)+1)=uint8(j)
*_u8(a,uint32(l0))=uint8(k)
return
}
func Fn23782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,B,b,e,ay,az,Q,h,aA,R,aB,S,T,aC,d,C int32
var aD,aE,aF,aG,i,U,D,aH,aI,aJ,aK,j,V,E,aL,W int32
var o,aM,X,k,F,p,Y,Z,aN,aO,aP,G,H,aQ,aa,q int32
var ab,I,aR,aS,aT,aU,l,ac,r,aV,aW,aX,aY,n,ad,aZ int32
var a0,ae,J,a1,a2,a3,a4,a5,a6,af,ag,a7,a8,a9,ba,ah int32
var c,K,s,bb,t,bc,u,ai,f,aj,bd,v,w,x,be,bf int32
var bg,L,N,ak,al,am,O,an,bh,ao,ap,aq,y,bi,bj,z int32
var bk,ar,P,bl,as,bm,bn,bo,A,at,au,bp,bq,br,bs,av int32
var aw,bt,bu,ax,bv int32
_,_,_,_,_=aE,aI,aS,aZ,bm
g= *_i32(a,uint32(l1)+40)
B= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+8)
e=l1
h:ay= *_i32(a,uint32(e))
if ay==0{h=e
goto d
}
az= *_i32(a,uint32(e)+28)
if az==l3{h=e
goto d
}
Q= *_i32(a,uint32(e)+16)
if Q!=0{e=Q
goto h
}
h=0
d:if l3==0{goto b
}
if l4==g{goto b
}
aA=int32(*_u8(a,uint32(l2)+28))
if aA&128==0{goto i
}
W=l2+8
j:o= *_i32(a,uint32(W))
aM=int32(*_u16(a,uint32(o)+55))
if aM&3!=2{W=o+20
goto j
}
X= *_i32(a,uint32(l0)+48)
k=int32(*_u16(a,uint32(o)+50))
*_i32(a,uint32(l0)+48)=X+k
F=X+1
if k!=0{goto k
}
l:r= *_i32(a,uint32(b)+108)
aV= *_i32(a,uint32(b)+112)
if aV<=r{goto m
}
*_i32(a,uint32(b)+108)=r+1
aY= *_i32(a,uint32(b)+104)
n=aY+r*20
*_i32(a,uint32(n)+16)=k
*_i32(a,uint32(n)+12)=F
*_i32(a,uint32(n)+8)=0
*_i32(a,uint32(n)+4)=g
*_i32(a,uint32(n))=64797
ad=r
n:aZ=Fn23478(m,b,72,11,2,0,8907397,-1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ae= *_i32(a,uint32(l0)+120)
if ae!=0{goto o
}
J=l0
p:a1=int32(*_u16(a,uint32(J)+27))
a2=a1|2
*_u16(a,uint32(J)+27)=uint16(a2)
a3= *_i32(a,uint32(b)+108)
a4= *_i32(a,uint32(b))
a5=int32(*_u8(a,uint32(a4)+87))
if a5!=0{goto q
}
a6= *_i32(a,uint32(b)+104)
af=a6+ad*20
r: *_i32(a,uint32(af)+8)=a3
b:ag=0
a7= *_i32(a,uint32(l1)+32)
a8=Fn23623(m,B,a7,ag)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=int32(*_i16(a,uint32(l2)+34))
if 0<ba{goto s
}
t:bq= *_i32(a,uint32(h)+8)
br=Fn23514(m,B,bq,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
av= *_i32(a,uint32(h)+12)
if av!=0{goto u
}
ax=ag
v:Fn23447(m,l0,a8,br,ax,2,h)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
return
i:R=int32(*_u8(a,uint32(l0)+19))
if R==0{goto w
}
T=R-1
*_u8(a,uint32(l0)+19)=uint8(T)
aC= *_i32(a,uint32(l0+T&255<<2)+136)
d=aC
x:C= *_i32(a,uint32(b)+108)
aD= *_i32(a,uint32(b)+112)
if aD<=C{goto y
}
*_i32(a,uint32(b)+108)=C+1
aG= *_i32(a,uint32(b)+104)
i=aG+C*20
U=0
*_i32(a,uint32(i)+16)=U
*_i32(a,uint32(i)+12)=U
*_i32(a,uint32(i)+8)=d
*_i32(a,uint32(i)+4)=l4
*_i32(a,uint32(i))=144
z:D= *_i32(a,uint32(b)+108)
aH= *_i32(a,uint32(b)+112)
if aH<=D{goto A
}
*_i32(a,uint32(b)+108)=D+1
aK= *_i32(a,uint32(b)+104)
j=aK+D*20
V=0
*_i32(a,uint32(j)+16)=V
*_i32(a,uint32(j)+12)=d
*_i32(a,uint32(j)+8)=V
*_i32(a,uint32(j)+4)=g
*_i32(a,uint32(j))=30
B:if d==0{goto b
}
E=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(E){goto b
}
aL=E+1
*_u8(a,uint32(l0)+19)=uint8(aL)
*_i32(a,uint32(l0+E<<2)+136)=d
goto b
w:aB= *_i32(a,uint32(l0)+48)
S=aB+1
*_i32(a,uint32(l0)+48)=S
d=S
goto x
y:aE=Fn23055(m,b,144,l4,d,0)
a=m.M
aF=m.ExcPending
if aF==0{goto z
}
a:return
A:aI=Fn23055(m,b,30,g,0,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto B
k:p=0
C:Y= -1
Z=int32(*_u16(a,uint32(l3)+52))
if Z==0{q=Y
goto e
}
aN= *_i32(a,uint32(l3)+4)
aO= *_i32(a,uint32(o)+4)
aP=int32(*_u16(a,uint32(aO+p<<1)))
G=0
H=aN
D:aQ=int32(*_u16(a,uint32(H)))
if aQ==aP{goto E
}
aa=G+1
if Z!=aa{G=aa
H=H+2
goto D
}
q=Y
e:ab=p+F
I= *_i32(a,uint32(b)+108)
aR= *_i32(a,uint32(b)+112)
if aR<=I{goto F
}
*_i32(a,uint32(b)+108)=I+1
aU= *_i32(a,uint32(b)+104)
l=aU+I*20
*_i32(a,uint32(l)+16)=0
*_i32(a,uint32(l)+12)=ab
*_i32(a,uint32(l)+8)=q
*_i32(a,uint32(l)+4)=l4
*_i32(a,uint32(l))=96
G:ac=p+1
if ac!=k{p=ac
goto C
}
goto l
E:q=G
goto e
F:aS=Fn23055(m,b,96,l4,q,ab)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto G
m:aW=Fn23044(m,b,29,g,0,F,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ad=aW
goto n
o:J=ae
goto p
q:af=28167352
goto r
s:ah=0
c=ah
K=ah
H:s= *_i32(a,uint32(l2)+4)
bb=int32(*_u8(a,uint32(s+c*12)+5))
if bb!=69{goto f
}
t=base.I32_extend16_s(c)
if t<0{z=t
goto c
}
bc= *_i32(a,uint32(l2)+28)
if bc&32==0{z=t
goto c
}
if c&65535==0{goto I
}
u=0
if 3<=uint32(c-1){goto J
}
ak=u
al=u
K:am=ak
O=s+al*12+10
an=K&3
L:bh=int32(*_u16(a,uint32(O)))
ao=1
ap=int32(uint32(bh^-1)>>5)&ao+am
aq=an-ao
if aq!=0{am=ap
O=O+12
an=aq
goto L
}
y=ap
g:bi=int32(*_u8(a,uint32(s+t*12)+10))
if bi&32==0{goto M
}
bj=int32(*_u16(a,uint32(l2)+36))
z=bj+(c-y)
c:bk= *_i32(a,uint32(l1)+36)
ar=bk+base.I32_extend16_s(z)
P= *_i32(a,uint32(b)+108)
bl= *_i32(a,uint32(b)+112)
if bl<=P{goto N
}
*_i32(a,uint32(b)+108)=P+1
bo= *_i32(a,uint32(b)+104)
A=bo+P*20
*_i32(a,uint32(A)+16)=0
*_i64(a,uint32(A)+8)=0
*_i32(a,uint32(A)+4)=ar
*_i32(a,uint32(A))=89
f:at=1
au=c+at
bp=int32(*_i16(a,uint32(l2)+34))
if au<bp{c=au
K=K+at
goto H
}
goto t
I:y=0
goto g
J:ai=u
f=s+46
aj=u
O:bd=int32(*_u16(a,uint32(f-36)))
v= -1
w=5
x=1
be=int32(*_u16(a,uint32(f-24)))
bf=int32(*_u16(a,uint32(f-12)))
bg=int32(*_u16(a,uint32(f)))
L=int32(uint32(bd^v)>>(uint(w)%32))&x+ai+int32(uint32(be^v)>>(uint(w)%32))&x+int32(uint32(bf^v)>>(uint(w)%32))&x+int32(uint32(bg^v)>>(uint(w)%32))&x
N=aj+4
if c&2147450876!=N{ai=L
f=f+48
aj=N
goto O
}
if c&3==0{y=L
goto g
}
ak=L
al=N
goto K
M:z=y
goto c
N:as=0
bm=Fn23055(m,b,89,ar,as,as)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto f
u:aw=0
bt=Fn23499(m,B,av,aw,aw)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ax=bt
goto v
}
func Fn24083(m*base.Module,l0 int32){a:=m.M
var e,a9,v,b,O,P,w,Q,R,ba,ap,f,x,bb,bc,n int32
var bd,y,be,bf,bg,bh,bi,S,bj,z,T,bk,aq,bl,bm,bn int32
var bo,A,bp,ar,U,V,o,W,B,bq,br,g,as,at,bs,bt int32
var bu,X,Y,p,Z,c,bv,au,aa,av,bw,bx,by,bz,aw,bA int32
var bB,bC,bD,ax,bE,bF,ay,az,C,i,D,ab,bG,bH,aA,ac int32
var bI,bJ,aB,E,ad,ae,af,aC,bK,bL,aD,F,aE,bM,ag,aF int32
var bN,bO,bP,G,aG,bQ,bR,bS,ah,bT,aH,aI,bU,H,aJ,bV int32
var bW,bX,ai,bY,bZ,q,b0,b1,b2,b3,aK,b4,aL,b5,aM,b6 int32
var b7 int32
var aN,aO,aP,r,aj,b8,h,aQ,I,b9,ak,ca,aR,aS,al,aT int64
var aU,am,aV,aW,cb,aX,cc,an,aY,s,aZ,a0,cd,a1,a2,j int64
var J,a3,k,K,a4,L,l,N,a5,d,ao,a6,a7,t,a8,u int64
var ce,cf int64
_,_,_=bH,bJ,bL
e=0
aN=0
a9=m.G0
v=a9-16
m.G0=v
*_i64(a,uint32(l0)+8)=aN
b= *_i32(a,uint32(l0)+24)
aO= *_i64(a,uint32(b)+32)
if aN<aO{goto n
}
o:bb=1
*_u8(a,uint32(l0)+16)=uint8(bb)
a:m.G0=v+16
return
p:bc=0
*_u8(a,uint32(l0)+16)=uint8(bc)
*_i64(a,uint32(l0))=h
n= *_i32(a,uint32(l0)+28)
bd= *_i32(a,uint32(n))
y= *_i32(a,uint32(bd)+68)
if f!=1{goto d
}
if y!=0{goto d
}
be= *_i32(a,uint32(n)+44)
if be!=0{goto a
}
I= *_i64(a,uint32(b)+8)
b9= *_i64(a,uint32(b))
if I!=b9{goto q
}
bg= *_i32(a,uint32(b)+16)
bh=Fn22857(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if bh!=0{goto e
}
if I==0{goto r
}
ak=I<<1
s:S=Fn22861(m,bg,ak*24)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
if S==0{goto e
}
*_i64(a,uint32(b))=ak
*_i32(a,uint32(b)+16)=S
ca= *_i64(a,uint32(b)+8)
aR=ca
z=S
t:T=24
*_i64(a,uint32(z+base.I32_wrap_i64(aR)*T))=h
bk= *_i32(a,uint32(b)+8)
*_i64(a,uint32(z+bk*T)+8)= -1
aS= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=aS+1
aq=z+base.I32_wrap_i64(aS)*T
*_i32(a,uint32(aq)+20)=0
*_i32(a,uint32(aq)+16)=x
goto a
n:O=b+56
aP=aO
P=e
w=e
Q=e
r=int64(-9223372036854775807-1)
u:R= *_i32(a,uint32(O))
ba=int32(*_u8(a,uint32(R)+16))
if ba!=0{f=w
x=Q
h=r
goto f
}
aj= *_i64(a,uint32(R))
if r<=aj{goto v
}
ap=0
w:if ap==0{goto x
}
f=w+base.B2i32(aj==r)
x=Q
h=r
f:aQ=aP-1
if aQ!=0{O=O+4
aP=aQ
P=P+1
w=f
Q=x
r=h
goto u
}
if f!=0{goto p
}
goto o
v:ap=w
goto w
x:b8= *_i64(a,uint32(R)+8)
*_i64(a,uint32(l0)+8)=b8
f=1
x=P
h=aj
goto f
e: *_i32(a,uint32(n)+44)=7
goto a
d:if f<2{goto a
}
if y==1{goto a
}
*_i64(a,uint32(v)+8)=0
al= *_i64(a,uint32(b)+32)
bl= *_i32(a,uint32(b)+48)
if bl==0{goto y
}
am=al
z:if am<=0{goto A
}
aV=0
U=b+56
aW=am
V=0
o=e
W=e
B:B= *_i32(a,uint32(U))
cb= *_i64(a,uint32(B))
if cb==h{goto C
}
an=aW
X=o
Y=W
D:aY=aV+1
if aY<an{aV=aY
U=U+4
aW=an
V=V+1
o=X
W=Y
goto B
}
p=X
Z=Y
E:c=l0+32
bv= *_i32(a,uint32(l0)+36)
au=bv+(Z+f*10)
aa= *_i32(a,uint32(l0)+40)
if uint32(aa)<uint32(au){goto F
}
G:if y!=0{goto c
}
aZ= *_i64(a,uint32(b))
a0=base.I64_extend_i32_s(Z)
cd= *_i64(a,uint32(b)+8)
if a0+cd<=aZ{goto c
}
bB= *_i32(a,uint32(b)+16)
bC=Fn22857(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
if bC==0{goto H
}
I:bF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(bF)+44)=7
goto a
q:bf= *_i32(a,uint32(b)+16)
aR=I
z=bf
goto t
b:return
r:ak=64
goto s
y:bm= *_i32(a,uint32(n)+44)
if bm!=0{goto g
}
bn=Fn22857(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if bn==0{goto J
}
K:if al<=0{goto g
}
*_i32(a,uint32(n)+44)=7
g: *_i32(a,uint32(b)+48)=0
goto a
L:ar=base.I32_wrap_i64(aT)
if ar!=0{goto M
}
N: *_i32(a,uint32(b)+48)=A
aU= *_i64(a,uint32(b)+32)
*_i32(a,uint32(b)+52)=A+base.I32_wrap_i64(aU)*24
am=aU
goto z
J:aT=al*28
A=Fn22859(m,aT)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
if A!=0{goto L
}
goto K
M:base.MemoryFill(m,A,int32(0),ar)
goto N
A:p=e
Z=e
goto E
C:bq= *_i32(a,uint32(b)+52)
*_i32(a,uint32(bq+o<<2))=V
br= *_i32(a,uint32(b)+48)
g=br+o*24
as= *_i32(a,uint32(B)+8)
*_i32(a,uint32(g))=as
at= *_i32(a,uint32(B)+12)
*_i32(a,uint32(g)+4)=at
aX=0
*_i64(a,uint32(g)+16)=aX
*_i64(a,uint32(g)+8)=aX
bs=Fn24092(m,as,at,g+8,g+16)
a=m.M
if bs!=0{goto O
}
P:bu= *_i32(a,uint32(B)+12)
cc= *_i64(a,uint32(b)+32)
an=cc
X=o+1
Y=bu+W
goto D
O:bt=1
*_u8(a,uint32(g)+13)=uint8(bt)
goto P
h: *_i32(a,uint32(bw)+44)=7
goto a
F:if aa!=0{goto Q
}
av=64
R:bw= *_i32(a,uint32(l0)+28)
s=base.I64_extend_i32_s(av)
S:if uint64(s)<uint64(base.I64_extend_i32_u(au)){s=s<<1
goto S
}
bx= *_i32(a,uint32(c))
by=Fn22857(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if by!=0{goto h
}
aw=Fn22861(m,bx,s)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if aw==0{goto h
}
*_i32(a,uint32(l0)+32)=aw
*_u32(a,uint32(l0)+40)=uint32(s)
goto G
Q:av=aa
goto R
c:ay=0
*_i32(a,uint32(l0)+36)=ay
if p<=ay{goto i
}
j:az= *_i32(a,uint32(b)+48)
C=0
a2=9223372036854775807
if p!=1{goto T
}
l=a2
ae=C
af=C
U:aC=az+ae*24
bK=int32(*_u8(a,uint32(aC)+13))
if bK!=0{d=l
F=af
goto k
}
N= *_i64(a,uint32(aC)+16)
bL=base.B2i32(N<l)
if N<l{goto V
}
a5=l
W:if N<l{goto X
}
aD=af
Y:d=a5
F=aD
k:if d==9223372036854775807{goto i
}
aE=v+8
ao= *_i64(a,uint32(aE))
if ao<=d{goto Z
}
aa:bZ= *_i32(a,uint32(b)+48)
q=bZ+F*24
b0= *_i32(a,uint32(q))
b1= *_i32(a,uint32(q)+4)
b2=Fn24092(m,b0,b1,q+8,q+16)
a=m.M
if b2!=0{goto ab
}
ac:if y!=0{goto j
}
aK= *_i32(a,uint32(b)+16)
b4= *_i32(a,uint32(b)+8)
aL=24
*_i64(a,uint32(aK+b4*aL)+8)=d
b5= *_i32(a,uint32(b)+8)
aM=aK+b5*aL
*_i64(a,uint32(aM))=h
b6= *_i32(a,uint32(b)+52)
b7= *_i32(a,uint32(b6+F<<2))
*_i32(a,uint32(aM)+16)=b7
ce= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=ce+1
goto j
ad: *_i32(a,uint32(b)+16)=ax
*_i64(a,uint32(b))=a1<<1
goto c
H:a1=aZ+a0
ax=Fn22861(m,bB,a1*48)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
if ax!=0{goto ad
}
goto I
i:cf= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+8)=cf
goto a
T:i=az+40
j=a2
D=C
ab=C
ae:bG=int32(*_u8(a,uint32(i-27)))
if bG==0{goto af
}
k=j
ac=ab
ag:bI=int32(*_u8(a,uint32(i-3)))
if bI==0{goto ah
}
L=k
E=ac
ai:ad=D+2
if p&2147483646!=ad{i=i+48
j=L
D=ad
ab=E
goto ae
}
if p&1==0{d=L
F=E
goto k
}
l=L
ae=ad
af=E
goto U
af:J= *_i64(a,uint32(i-24))
bH=base.B2i32(J<j)
if J<j{goto aj
}
a3=j
ak:if J<j{goto al
}
aA=ab
am:k=a3
ac=aA
goto ag
aj:a3=J
goto ak
al:aA=D
goto am
ah:K= *_i64(a,uint32(i))
bJ=base.B2i32(K<k)
if K<k{goto an
}
a4=k
ao:if K<k{goto ap
}
aB=ac
aq:L=a4
E=aB
goto ai
an:a4=K
goto ao
ap:aB=D+1
goto aq
V:a5=N
goto W
X:aD=ae
goto Y
Z:a6=9223372032559808512
a7=d&a6
if a7==ao&a6{goto ar
}
ag=1
aF= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aF+ag
bN= *_i32(a,uint32(c))
*_u8(a,uint32(aF+bN))=uint8(ag)
bO= *_i32(a,uint32(c))
bP= *_i32(a,uint32(c)+4)
G=bO+bP
t=d>>32
if uint64(t)<=127{goto as
}
if uint64(t)<=16383{goto at
}
bS=Fn23282(m,G,t)
a=m.M
ah=bS
l:bT= *_i32(a,uint32(c)+4)
aH=bT+ah
*_i32(a,uint32(c)+4)=aH
aI=aH
a8=a7
au:bU= *_i32(a,uint32(c))
H=bU+aI
u=d-a8+2
if uint64(u)<=127{goto av
}
if uint64(u)<=16383{goto aw
}
bX=Fn23282(m,H,u)
a=m.M
ai=bX
m: *_i64(a,uint32(aE))=d
bY= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bY+ai
goto aa
ar:bM= *_i32(a,uint32(c)+4)
aI=bM
a8=ao
goto au
as: *_u8(a,uint32(G))=uint8(t)
ah=ag
goto l
at:aG=base.I32_wrap_i64(t)
bQ=aG&127
*_u8(a,uint32(G)+1)=uint8(bQ)
bR=int32(uint32(aG)>>7)|128
*_u8(a,uint32(G))=uint8(bR)
ah=2
goto l
av: *_u8(a,uint32(H))=uint8(u)
ai=1
goto m
aw:aJ=base.I32_wrap_i64(u)
bV=aJ&127
*_u8(a,uint32(H)+1)=uint8(bV)
bW=int32(uint32(aJ)>>7)|128
*_u8(a,uint32(H))=uint8(bW)
ai=2
goto m
ab:b3=1
*_u8(a,uint32(q)+13)=uint8(b3)
goto ac
}
func Fn24553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dj,d,l,bQ,i,k,bR,n,c,aG,bS,o,b,p,bT,bU int32
var bV,dk,bW,dl,bX,dm,dn,do,dp,aH,bY,aI,aJ,aK,aL,bZ int32
var dq,dr,ds,b0,aM,aN,q,b1,aO,aP,aQ,dt,du,dv,r,aR int32
var j,dw,b2,b3,aS,b4,dx,b5,b6,b7,s,aT,aU,aV,b8,dy int32
var dz,dA,b9,aW,aX,t,ca,u,v,w,dB,dC,dD,cb,x,dE int32
var dF,aY,cc,aZ,a0,a1,a2,cd,dG,dH,dI,ce,a3,a4,y,cf int32
var a5,a6,a7,dJ,dK,dL,z,cg,dM,ch,dN,dO,dP,dQ,a8,dR int32
var dS,dT,ci,cj,a9,ck,dU,cl,cm,cn,dV,A,ba,bb,bc,co int32
var dW,dX,dY,cp,bd,be,B,cq,C,D,E,dZ,d0,d1,cr,F int32
var d2,g,cs,ct,G,H,bf,bg,bh,cu,d3,d4,d5,cv,bi,bj int32
var I,cw,J,K,L,d6,d7,d8,cx,N,cy,O,P,bk,bl,bm int32
var cz,d9,ea,eb,cA,bn,bo,Q,cB,R,S,T,ec,ed,ee,cC int32
var U,cD,cE,V,W,bp,bq,br,cF,ef,eg,eh,cG,bs,bt,X int32
var cH,Y,Z,aa,ei,ej,ek,cI,ab,cJ,ac,ad,bu,bv,bw,cK int32
var el,em,en,cL,bx,by,ae,cM,af,ag,ah,eo,ep,eq,cN,ai int32
var cO,cP,aj,ak,bz,bA,bB,cQ,er,es,et,cR,bC,bD,al,cS int32
var am,an,ao,eu,ev,ew,cT,ap,cU,aq,ar,bE,bF,bG,cV,ex int32
var ey,ez,cW,bH,bI,as,cX,at,au,av,eA,eB,eC,cY,aw,cZ int32
var ax,ay,bJ,bK,bL,c0,eD,eE,eF,c1,bM,bN,az,c2,aA,aB int32
var aC,eG,eH,eI,c3,aD,c4,c5,e,f,c6,aE,eJ,eK,eL,c7 int32
var c8,eM,c9,da,aF,eN,db,dc,eO,dd,eP,eQ,eR,eS,bO,bP int32
var eT,eU,de,eV,eW,eX,eY,eZ,e0,df,e1,e2,e3,dg,e4,dh int32
var di,h int32
dj=m.G0
d=dj-96
m.G0=d
if l2!=0{goto S
}
l=8483064
T:if l2!=0{goto U
}
bQ=4
V:i= *(*int32)(unsafe.Add(a,_consts[86]))
k= *(*int32)(unsafe.Add(a,_consts[87]))
bR=l1
n=0
W:c=bR
X:aG=int32(*_u8(a,uint32(c)))
switch aG-32{case 0,12:goto D
case 1,2,3,4,5,6,7,8,9,10,11:goto Y
default:}
if aG==9{goto D
}
Y:bS=0
o=bS
b=bS
p=aG
Z:bT=p&255
if bT==0{goto E
}
if bT==44{goto E
}
bU=o+1
if 32<base.I32_extend8_s(p){goto aa
}
bV=b
ab:dk=int32(*_u8(a,uint32(o+c+1)))
o=bU
b=bV
p=dk
goto Z
S:l=8669293
goto T
U:bQ=1
goto V
b:m.G0=d+96
return h
ac:h=0
goto b
F:if dh&255!=0{bR=bW
n=di
goto W
}
goto ac
G:e4=int32(*_u8(a,uint32(bW)))
dh=e4
di=dg
goto F
ad:dg=f|n
goto G
d:goto ad
D:c=c+1
goto X
ae:bW=o+c
if b==0{dh=p
di=n
goto F
}
if l0==0{goto e
}
dl=int32(*_u8(a,uint32(l0)+1075))
if dl&64==0{goto e
}
bX= *_i32(a,uint32(l0)+2064)
if bX!=0{goto af
}
do= *(*int32)(unsafe.Add(a,_consts[88]))
if do<=0{goto e
}
ag: *_i32(a,uint32(d)+88)=c
*_i32(a,uint32(d)+84)=b
*_i32(a,uint32(d)+80)=l
Fn24496(m,l0,8605031,d+80)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
e:if l2==0{goto H
}
if b!=7{goto H
}
aH=9067252
bY=7
if c==0{goto ah
}
aI=int32(*_u8(a,uint32(c)))
if aI==0{goto ai
}
aJ=c+1
aK=aH
aL=bY
bZ=aI
aj:dq=int32(*_u8(a,uint32(bZ)+uint32(_consts[89])))
dr=int32(*_u8(a,uint32(aK)))
ds=int32(*_u8(a,uint32(dr)+uint32(_consts[89])))
if dq!=ds{goto ak
}
b0=1
aM=aK+b0
aN=aL-b0
q=int32(*_u8(a,uint32(aJ)))
if q==0{aO=aM
aP=q
aQ=aN
goto I
}
b1=1
if aL!=b1{aJ=aJ+b1
aK=aM
aL=aN
bZ=q
goto aj
}
aO=aM
aP=q
aQ=aN
I:if aQ==0{goto al
}
dt=int32(*_u8(a,uint32(aP)+uint32(_consts[89])))
du=int32(*_u8(a,uint32(aO)))
dv=int32(*_u8(a,uint32(du)+uint32(_consts[89])))
r=base.B2i32(dt==dv)
i:j=base.B2i32(r!=0)
am:dw=int32(*_u8(a,uint32(l0)+1075))
if dw&1|j==0{goto J
}
b2=0
b3= *_i32(a,uint32(l0)+200)
if b3==b2{goto an
}
aS=b3
b4=b2
ao:dx= *_i32(a,uint32(aS)+12)
b5=b4+base.B2i32(dx==1)
b6= *_i32(a,uint32(aS)+4)
if b6!=0{aS=b6
b4=b5
goto ao
}
b7=b5
ap:if 4<uint32(b7){goto K
}
if c==0{goto L
}
if k==0{goto L
}
s=int32(*_u8(a,uint32(c)))
if b==0{goto aq
}
if s==0{goto ar
}
aT=c+1
aU=k
aV=b
b8=s
as:dy=int32(*_u8(a,uint32(b8)+uint32(_consts[89])))
dz=int32(*_u8(a,uint32(aU)))
dA=int32(*_u8(a,uint32(dz)+uint32(_consts[89])))
if dy!=dA{goto at
}
b9=1
aW=aU+b9
aX=aV-b9
t=int32(*_u8(a,uint32(aT)))
if t==0{u=aW
v=t
w=aX
goto j
}
ca=1
if aV!=ca{aT=aT+ca
aU=aW
aV=aX
b8=t
goto as
}
u=aW
v=t
w=aX
j:if w==0{goto au
}
dB=int32(*_u8(a,uint32(v)+uint32(_consts[89])))
dC=int32(*_u8(a,uint32(u)))
dD=int32(*_u8(a,uint32(dC)+uint32(_consts[89])))
x=base.B2i32(dB==dD)
k:if x==0{goto M
}
dE=int32(*_u8(a,uint32(b+k)))
if dE!=0{goto M
}
e=24601044
f=j
c:if l2==0{goto l
}
if f!=0{goto l
}
c6= *_i32(a,uint32(l0)+200)
if c6!=0{goto av
}
aw:c8=0
ax:if c8==0{goto l
}
Fn24486(m,l0,8857788,0)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
h=61
goto b
E:goto ae
aa:bV=bU
goto ab
af:dm= *_i32(a,uint32(bX)+4)
if dm<=0{goto e
}
dn= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<dn{goto ag
}
goto e
a:return 0
g:cs=24600568
ct=0
G=8396244
if c==ct{goto ay
}
H=int32(*_u8(a,uint32(c)))
if b==0{goto az
}
if H==0{goto aA
}
bf=c+1
bg=G
bh=b
cu=H
aB:d3=int32(*_u8(a,uint32(cu)+uint32(_consts[89])))
d4=int32(*_u8(a,uint32(bg)))
d5=int32(*_u8(a,uint32(d4)+uint32(_consts[89])))
if d3!=d5{goto aC
}
cv=1
bi=bg+cv
bj=bh-cv
I=int32(*_u8(a,uint32(bf)))
if I==0{J=bi
K=I
L=bj
goto m
}
cw=1
if bh!=cw{bf=bf+cw
bg=bi
bh=bj
cu=I
goto aB
}
J=bi
K=I
L=bj
m:if L==0{goto aD
}
d6=int32(*_u8(a,uint32(K)+uint32(_consts[89])))
d7=int32(*_u8(a,uint32(J)))
d8=int32(*_u8(a,uint32(d7)+uint32(_consts[89])))
N=base.B2i32(d6==d8)
n:if N!=0{goto aE
}
cy=ct
aF:if cy!=0{e=cs
f=g
goto c
}
O=8926596
if c==0{goto aG
}
P=int32(*_u8(a,uint32(c)))
if b==0{goto aH
}
if P==0{goto aI
}
bk=c+1
bl=O
bm=b
cz=P
aJ:d9=int32(*_u8(a,uint32(cz)+uint32(_consts[89])))
ea=int32(*_u8(a,uint32(bl)))
eb=int32(*_u8(a,uint32(ea)+uint32(_consts[89])))
if d9!=eb{goto aK
}
cA=1
bn=bl+cA
bo=bm-cA
Q=int32(*_u8(a,uint32(bk)))
if Q==0{R=bn
S=Q
T=bo
goto o
}
cB=1
if bm!=cB{bk=bk+cB
bl=bn
bm=bo
cz=Q
goto aJ
}
R=bn
S=Q
T=bo
o:if T==0{goto aL
}
ec=int32(*_u8(a,uint32(S)+uint32(_consts[89])))
ed=int32(*_u8(a,uint32(R)))
ee=int32(*_u8(a,uint32(ed)+uint32(_consts[89])))
U=base.B2i32(ec==ee)
p:cD=base.B2i32(b!=4)
if U!=0{goto aM
}
cE=1
aN:if cE==0{e=cs
f=g
goto c
}
V=8894581
if c==0{goto aO
}
W=int32(*_u8(a,uint32(c)))
if b==0{goto aP
}
if W==0{goto aQ
}
bp=c+1
bq=V
br=b
cF=W
aR:ef=int32(*_u8(a,uint32(cF)+uint32(_consts[89])))
eg=int32(*_u8(a,uint32(bq)))
eh=int32(*_u8(a,uint32(eg)+uint32(_consts[89])))
if ef!=eh{goto aS
}
cG=1
bs=bq+cG
bt=br-cG
X=int32(*_u8(a,uint32(bp)))
if X==0{Y=bs
Z=X
aa=bt
goto q
}
cH=1
if br!=cH{bp=bp+cH
bq=bs
br=bt
cF=X
goto aR
}
Y=bs
Z=X
aa=bt
q:if aa==0{goto aT
}
ei=int32(*_u8(a,uint32(Z)+uint32(_consts[89])))
ej=int32(*_u8(a,uint32(Y)))
ek=int32(*_u8(a,uint32(ej)+uint32(_consts[89])))
ab=base.B2i32(ei==ek)
r:if b!=7{goto N
}
if ab==0{goto N
}
e=24600600
f=g
goto c
M:if i==0{g=j
goto g
}
if c==0{goto O
}
if i==0{goto O
}
A=int32(*_u8(a,uint32(c)))
if b==0{goto aU
}
if A==0{goto aV
}
ba=c+1
bb=i
bc=b
co=A
aW:dW=int32(*_u8(a,uint32(co)+uint32(_consts[89])))
dX=int32(*_u8(a,uint32(bb)))
dY=int32(*_u8(a,uint32(dX)+uint32(_consts[89])))
if dW!=dY{goto aX
}
cp=1
bd=bb+cp
be=bc-cp
B=int32(*_u8(a,uint32(ba)))
if B==0{C=bd
D=B
E=be
goto s
}
cq=1
if bc!=cq{ba=ba+cq
bb=bd
bc=be
co=B
goto aW
}
C=bd
D=B
E=be
s:if E==0{goto aY
}
dZ=int32(*_u8(a,uint32(D)+uint32(_consts[89])))
d0=int32(*_u8(a,uint32(C)))
d1=int32(*_u8(a,uint32(d0)+uint32(_consts[89])))
F=base.B2i32(dZ==d1)
t:if F==0{g=j
goto g
}
d2=int32(*_u8(a,uint32(b+i)))
if d2!=0{g=j
goto g
}
e=24601044
f=j
goto c
K: *_i32(a,uint32(d)+4)=l
*_i32(a,uint32(d))=5
Fn24486(m,l0,8576663,d)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
h=61
goto b
aZ:ci=0
cj= *_i32(a,uint32(l0)+200)
if cj==ci{goto a0
}
a9=cj
ck=ci
a1:dU= *_i32(a,uint32(a9)+12)
cl=ck+base.B2i32(dU==4)
cm= *_i32(a,uint32(a9)+4)
if cm!=0{a9=cm
ck=cl
goto a1
}
cn=cl
a2:if uint32(cn)<5{g=aR
goto g
}
goto K
J:if b==8{goto a3
}
cg=0
a4:dM=int32(*_u8(a,uint32(l0)+1075))
if dM&64==0{goto h
}
ch= *_i32(a,uint32(l0)+2064)
if ch!=0{goto a5
}
dP= *(*int32)(unsafe.Add(a,_consts[88]))
if dP<=0{goto h
}
a6: *_i32(a,uint32(d)+68)=c
*_i32(a,uint32(d)+64)=b
Fn24496(m,l0,8605126,d- -64)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
h:a8=0
if l2==a8{h=a8
goto b
}
dR=int32(*_u8(a,uint32(l0)+1076))
if dR&16!=0{h=a8
goto b
}
if n&1!=0{goto a7
}
if cg!=0{dg=0
goto G
}
*_i32(a,uint32(d)+52)=c
*_i32(a,uint32(d)+48)=b
Fn24486(m,l0,9005369,d+48)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
h=61
goto b
a8:dF=int32(*_u8(a,uint32(l0)+1076))
if dF&32==0{goto aZ
}
goto J
H:aR=0
if l2==aR{goto a8
}
j=aR
goto am
ah:r=base.B2i32(c|aH==0)&1
goto i
ai:aO=aH
aP=aI
aQ=bY
goto I
ak:r=0
goto i
al:r=1
goto i
an:b7=0
goto ap
L:cb=0
x=base.B2i32(c|k==cb)&base.B2i32(b!=cb)
goto k
aq:u=k
v=s
w=b
goto j
ar:u=k
v=s
w=b
goto j
at:x=0
goto k
au:x=1
goto k
a3:aY=8396244
cc=8
if c==0{goto a9
}
aZ=int32(*_u8(a,uint32(c)))
if aZ==0{goto ba
}
a0=c+1
a1=aY
a2=cc
cd=aZ
bb:dG=int32(*_u8(a,uint32(cd)+uint32(_consts[89])))
dH=int32(*_u8(a,uint32(a1)))
dI=int32(*_u8(a,uint32(dH)+uint32(_consts[89])))
if dG!=dI{goto bc
}
ce=1
a3=a1+ce
a4=a2-ce
y=int32(*_u8(a,uint32(a0)))
if y==0{a5=a3
a6=y
a7=a4
goto P
}
cf=1
if a2!=cf{a0=a0+cf
a1=a3
a2=a4
cd=y
goto bb
}
a5=a3
a6=y
a7=a4
P:if a7==0{goto bd
}
dJ=int32(*_u8(a,uint32(a6)+uint32(_consts[89])))
dK=int32(*_u8(a,uint32(a5)))
dL=int32(*_u8(a,uint32(dK)+uint32(_consts[89])))
z=base.B2i32(dJ==dL)
u:cg=base.B2i32(z!=0)
goto a4
a9:z=base.B2i32(c|aY==0)&1
goto u
ba:a5=aY
a6=aZ
a7=cc
goto P
bc:z=0
goto u
bd:z=1
goto u
a5:dN= *_i32(a,uint32(ch)+4)
if dN<=0{goto h
}
dO= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<dO{goto a6
}
goto h
a7: *_i32(a,uint32(d)+36)=c
*_i32(a,uint32(d)+32)=b
Fn24486(m,l0,9067130,d+32)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
h=61
goto b
a0:cn=0
goto a2
O:cr=0
F=base.B2i32(c|i==cr)&base.B2i32(b!=cr)
goto t
aU:C=i
D=A
E=b
goto s
aV:C=i
D=A
E=b
goto s
aX:F=0
goto t
aY:F=1
goto t
ay:cx=0
N=base.B2i32(c|G==cx)&base.B2i32(b!=cx)
goto n
az:J=G
K=H
L=b
goto m
aA:J=G
K=H
L=b
goto m
aC:N=0
goto n
aD:N=1
goto n
aE:cy=base.B2i32(b==8)
goto aF
aG:cC=0
U=base.B2i32(c|O==cC)&base.B2i32(b!=cC)
goto p
aH:R=O
S=P
T=b
goto o
aI:R=O
S=P
T=b
goto o
aK:U=0
goto p
aL:U=1
goto p
aM:cE=cD
goto aN
aO:cI=0
ab=base.B2i32(c|V==cI)&base.B2i32(b!=cI)
goto r
aP:Y=V
Z=W
aa=b
goto q
aQ:Y=V
Z=W
aa=b
goto q
aS:ab=0
goto r
aT:ab=1
goto r
N:cJ=24600632
ac=8692068
if c==0{goto be
}
ad=int32(*_u8(a,uint32(c)))
if b==0{goto bf
}
if ad==0{goto bg
}
bu=c+1
bv=ac
bw=b
cK=ad
bh:el=int32(*_u8(a,uint32(cK)+uint32(_consts[89])))
em=int32(*_u8(a,uint32(bv)))
en=int32(*_u8(a,uint32(em)+uint32(_consts[89])))
if el!=en{goto bi
}
cL=1
bx=bv+cL
by=bw-cL
ae=int32(*_u8(a,uint32(bu)))
if ae==0{af=bx
ag=ae
ah=by
goto v
}
cM=1
if bw!=cM{bu=bu+cM
bv=bx
bw=by
cK=ae
goto bh
}
af=bx
ag=ae
ah=by
v:if ah==0{goto bj
}
eo=int32(*_u8(a,uint32(ag)+uint32(_consts[89])))
ep=int32(*_u8(a,uint32(af)))
eq=int32(*_u8(a,uint32(ep)+uint32(_consts[89])))
ai=base.B2i32(eo==eq)
w:if ai!=0{goto bk
}
cO=1
bl:if cO==0{e=cJ
f=g
goto c
}
cP=0
aj=8692043
if c==cP{goto bm
}
ak=int32(*_u8(a,uint32(c)))
if b==0{goto bn
}
if ak==0{goto bo
}
bz=c+1
bA=aj
bB=b
cQ=ak
bp:er=int32(*_u8(a,uint32(cQ)+uint32(_consts[89])))
es=int32(*_u8(a,uint32(bA)))
et=int32(*_u8(a,uint32(es)+uint32(_consts[89])))
if er!=et{goto bq
}
cR=1
bC=bA+cR
bD=bB-cR
al=int32(*_u8(a,uint32(bz)))
if al==0{am=bC
an=al
ao=bD
goto x
}
cS=1
if bB!=cS{bz=bz+cS
bA=bC
bB=bD
cQ=al
goto bp
}
am=bC
an=al
ao=bD
x:if ao==0{goto br
}
eu=int32(*_u8(a,uint32(an)+uint32(_consts[89])))
ev=int32(*_u8(a,uint32(am)))
ew=int32(*_u8(a,uint32(ev)+uint32(_consts[89])))
ap=base.B2i32(eu==ew)
y:if ap!=0{goto bs
}
cU=cP
bt:if cU!=0{e=cJ
f=g
goto c
}
aq=8682150
if c==0{goto bu
}
ar=int32(*_u8(a,uint32(c)))
if b==0{goto bv
}
if ar==0{goto bw
}
bE=c+1
bF=aq
bG=b
cV=ar
bx:ex=int32(*_u8(a,uint32(cV)+uint32(_consts[89])))
ey=int32(*_u8(a,uint32(bF)))
ez=int32(*_u8(a,uint32(ey)+uint32(_consts[89])))
if ex!=ez{goto by
}
cW=1
bH=bF+cW
bI=bG-cW
as=int32(*_u8(a,uint32(bE)))
if as==0{at=bH
au=as
av=bI
goto z
}
cX=1
if bG!=cX{bE=bE+cX
bF=bH
bG=bI
cV=as
goto bx
}
at=bH
au=as
av=bI
z:if av==0{goto bz
}
eA=int32(*_u8(a,uint32(au)+uint32(_consts[89])))
eB=int32(*_u8(a,uint32(at)))
eC=int32(*_u8(a,uint32(eB)+uint32(_consts[89])))
aw=base.B2i32(eA==eC)
A:if b!=2{goto Q
}
if aw==0{goto Q
}
e=24600664
f=g
goto c
be:cN=0
ai=base.B2i32(c|ac==cN)&base.B2i32(b!=cN)
goto w
bf:af=ac
ag=ad
ah=b
goto v
bg:af=ac
ag=ad
ah=b
goto v
bi:ai=0
goto w
bj:ai=1
goto w
bk:cO=cD
goto bl
bm:cT=0
ap=base.B2i32(c|aj==cT)&base.B2i32(b!=cT)
goto y
bn:am=aj
an=ak
ao=b
goto x
bo:am=aj
an=ak
ao=b
goto x
bq:ap=0
goto y
br:ap=1
goto y
bs:cU=base.B2i32(b==6)
goto bt
bu:cY=0
aw=base.B2i32(c|aq==cY)&base.B2i32(b!=cY)
goto A
bv:at=aq
au=ar
av=b
goto z
bw:at=aq
au=ar
av=b
goto z
by:aw=0
goto A
bz:aw=1
goto A
Q:cZ=0
ax=8996862
if c==cZ{goto bA
}
ay=int32(*_u8(a,uint32(c)))
if b==0{goto bB
}
if ay==0{goto bC
}
bJ=c+1
bK=ax
bL=b
c0=ay
bD:eD=int32(*_u8(a,uint32(c0)+uint32(_consts[89])))
eE=int32(*_u8(a,uint32(bK)))
eF=int32(*_u8(a,uint32(eE)+uint32(_consts[89])))
if eD!=eF{goto bE
}
c1=1
bM=bK+c1
bN=bL-c1
az=int32(*_u8(a,uint32(bJ)))
if az==0{aA=bM
aB=az
aC=bN
goto B
}
c2=1
if bL!=c2{bJ=bJ+c2
bK=bM
bL=bN
c0=az
goto bD
}
aA=bM
aB=az
aC=bN
B:if aC==0{goto bF
}
eG=int32(*_u8(a,uint32(aB)+uint32(_consts[89])))
eH=int32(*_u8(a,uint32(aA)))
eI=int32(*_u8(a,uint32(eH)+uint32(_consts[89])))
aD=base.B2i32(eG==eI)
C:if aD!=0{goto bG
}
c4=cZ
bH:if b==4{goto bI
}
c5=0
bJ:e=c5
f=g
goto c
bA:c3=0
aD=base.B2i32(c|ax==c3)&base.B2i32(b!=c3)
goto C
bB:aA=ax
aB=ay
aC=b
goto B
bC:aA=ax
aB=ay
aC=b
goto B
bE:aD=0
goto C
bF:aD=1
goto C
bG:c4=24600696
goto bH
bI:c5=c4
goto bJ
l:c9=0
if base.B2i32(e!=c9)&f==c9{goto R
}
da= *_i32(a,uint32(l0)+200)
if da!=0{goto bK
}
bL:dc=0
bM:if dc==0{goto R
}
eO=int32(*_u8(a,uint32(l0)+1075))
if eO&64==0{goto d
}
dd= *_i32(a,uint32(l0)+2064)
if dd!=0{goto bN
}
eR= *(*int32)(unsafe.Add(a,_consts[88]))
if eR<=0{goto d
}
bO:Fn24496(m,l0,8676541,0)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto d
av:aE=c6
bP:eJ= *_i32(a,uint32(aE))
eK= *_i32(a,uint32(eJ))
eL=Fn37990(m,9067252,eK)
a=m.M
if eL==0{goto bQ
}
c7= *_i32(a,uint32(aE)+4)
if c7!=0{aE=c7
goto bP
}
goto aw
bQ:c8=aE
goto ax
R:if e!=0{goto bR
}
bO=24600728
bS:bP=Fn25021(m,d+92,l0,bO,bQ)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU=int32(*_u8(a,uint32(l0)+1075))
if eU&64==0{goto f
}
de= *_i32(a,uint32(l0)+2064)
if de!=0{goto bT
}
eX= *(*int32)(unsafe.Add(a,_consts[88]))
if eX<=0{goto f
}
bU:eY= *_i32(a,uint32(bO))
*_i32(a,uint32(d)+24)=bP
*_i32(a,uint32(d)+20)=eY
*_i32(a,uint32(d)+16)=l
Fn24496(m,l0,9103010,d+16)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
f:if bP!=0{h=bP
goto b
}
e0= *_i32(a,uint32(d)+92)
df=Fn25024(m,l0,e0)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if df==0{goto d
}
e2= *_i32(a,uint32(d)+92)
Fn25022(m,l0,e2)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
h=df
goto b
bK:aF=da
bV:eN= *_i32(a,uint32(aF))
if e==eN{goto bW
}
db= *_i32(a,uint32(aF)+4)
if db!=0{aF=db
goto bV
}
goto bL
bW:dc=aF
goto bM
bN:eP= *_i32(a,uint32(dd)+4)
if eP<=0{goto d
}
eQ= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<eQ{goto bO
}
goto d
bR:bO=e
goto bS
bT:eV= *_i32(a,uint32(de)+4)
if eV<=0{goto f
}
eW= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<eW{goto bU
}
goto f
goto f
}
func Fn24577(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,a3,a4,a5,b,P,a6,Q,a7,R,S,T,a8,U,a9,j int32
var V,ba,d,bb,W,bc,bd,be,X,bf,bg,Y,bh,bi,Z,bj int32
var bk,aa,bl,bm,k,bn,ab,ac,bo,l,e,bp,bq,n,br,f int32
var ad,o,ae,g,af,bs,p,t,bt,ag,q,u,x,y,ah,z int32
var A,B,C,D,bu,ai,aj,ak,al,E,am,an,r,bv,bw,ao int32
var bx,ap,aq,by,ar,bz,as,bA,s,bB,bC,at,bD,bE,au,av int32
var bF,aw,bG,ax,ay,bH,az,bI,bJ,bK,bL,bM,bN,bO,bP,bQ int32
var bR,bS,aA,bT,bU,aB,bV,bW,bX,bY,bZ,v,aC,aD,aE,b0 int32
var aF,aG,aH,b1,b2,F,aI,aJ,b3,G,H,aK,b4,aL,I,aM int32
var b5,b6,aN,b7,b8,aO,b9,ca,cb,cc,cd,ce,cf,h,w,aP int32
var aQ,aR,cg,aS,aT,aU,ch,ci,J,aV,aW,cj,K,L,aX,ck int32
var aY,N,O,cl,cm,cn,co,aZ,cp,cq,cr,a0,cs,ct,cu,a1 int32
var cv,cw,cx,cy,cz,c int32
var a2 int64
i=0
a3=m.G0
a4=m.G4
if a3-a4<65536{goto w
}
a5=m.G0
b=a5-48
m.G0=b
*_i32(a,uint32(b)+44)=0
P=1
if l2==P{l=P
e=i
goto f
}
a6= *_i32(a,uint32(l0)+1624)
*_i32(a,uint32(l0)+1624)=a6+1
switch l2-2{case 0:goto x
case 1:goto y
default:l=l2
e=i
}
f:bp= *_i32(a,uint32(l0)+192)
switch bp-401{case 0,6:u=i
goto z
default:}
n=0
br=int32(*_u8(a,uint32(l1)))
if 25<uint32((br&223-65)&255){q=n
goto g
}
f=2
A:ad=l1+f
o=int32(*_u8(a,uint32(ad-1)))
if o==0{q=n
goto g
}
if uint32((o-48)&255)<10{goto m
}
if uint32((o&-33-65)&255)<26{goto m
}
ae=o-43
if 3<uint32(ae){goto n
}
if ae==1{goto n
}
m:if f!=40{goto B
}
bs=int32(*_u8(a,uint32(l1)+40))
p=40
t=bs
j:if t!=58{q=n
goto g
}
bt=int32(*_u8(a,uint32(l1+p)+1))
if n&base.B2i32(bt!=47)!=0{goto C
}
ag=p
D:q=ag
g:u=base.B2i32(q!=0)
z:x=l0+1944
y= *_i32(a,uint32(l0)+1944)
ah=1
switch l-ah{case 0:ai=8
aj=0
ak=y
al=e
E=x
am=ah
an=u
goto E
default:z=y
A=e
B=x
C=2048
D=u
case 2:goto F
}
o:bu= *_i32(a,uint32(l0)+1076)
ai=int32(uint32(bu)>>7)&16|C
aj=1
ak=z
al=A
E=B
am=0
an=D
E:r=Fn25203(m,ak,0,l1,ai)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if r!=0{goto G
}
s=Fn25198(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if s==0{goto H
}
bC= *_i32(a,uint32(l0+1960)+4)
at=Fn25203(m,s,0,bC,2176)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if at==0{goto I
}
aw=at
J:Fn25199(m,s)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
ax=3
ay=aw-5
if uint32(ay)<=uint32(ax){goto K
}
az=ax
L:c=az
b:m.G0=b+48
return c
w:base.Wasm_trap_unreachable()
for{}
x:bq= *_i32(a,uint32(l0)+1944)
z=bq
A=i
B=l0+1944
C=2048
D=i
goto o
k:c=27
goto b
y:Q=int32(*_i16(a,uint32(l0)+1044))
if Q== -1{goto M
}
R=1
S=int32(*_u16(a,uint32(l0)+2160))
if Q<=S{l=R
e=R
goto f
}
T=S
N:a8=T+1
*_u16(a,uint32(l0)+2160)=uint16(a8)
U=3
a9=int32(*_u8(a,uint32(l0)+1075))
if a9&16==0{goto O
}
j=0
*_i32(a,uint32(b)+40)=j
V=l0+1972
Fn24512(m,V)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
d=Fn25198(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if d==0{goto k
}
W=0
bc= *_i32(a,uint32(l0+1960)+4)
bd=Fn25203(m,d,W,bc,W)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{k=j
goto h
}
X=0
bf=Fn25203(m,d,9,X,X)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{k=j
goto h
}
Y=0
bh=Fn25203(m,d,2,Y,Y)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{k=j
goto h
}
Z=0
bj=Fn25203(m,d,3,Z,Z)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{k=j
goto h
}
aa=0
bl=Fn25201(m,d,aa,b+40,aa)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
k=base.B2i32(bl==0)
h:Fn25199(m,d)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if k==0{goto k
}
ab= *_i32(a,uint32(b)+40)
if ab==0{goto k
}
ac=0
Fn24513(m,V,ab,ac,16188)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
l=U
e=ac
goto f
M:a7=int32(*_u16(a,uint32(l0)+2160))
T=a7
goto N
O:l=U
e=0
goto f
a:return 0
n:p=f-1
t=o
goto j
B:g=int32(*_u8(a,uint32(ad)))
if g==0{q=n
goto g
}
if uint32((g-48)&255)<10{goto p
}
if uint32((g&-33-65)&255)<26{goto p
}
af=g-43
if 3<uint32(af){p=f
t=g
goto j
}
if af==1{p=f
t=g
goto j
}
p:f=f+2
goto A
C:ag=0
goto D
F:z=y
A=e
B=x
C=2176
D=u
goto o
l:if am!=0{goto P
}
if an!=0{goto Q
}
R:bR= *_i32(a,uint32(b)+44)
Fn24513(m,l0+1960,bR,0,16188)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
aA=Fn24966(m,l0+120,l0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=int32(*_u8(a,uint32(l0)+1075))
if bU&64==0{goto q
}
aB= *_i32(a,uint32(l0)+2064)
if aB!=0{goto S
}
T:bW= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+16)=bW
Fn24489(m,l0,9571418,b+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
q:bY=int32(*_u8(a,uint32(l0)+1071))
if bY!=3{goto d
}
bZ=int32(*_u8(a,uint32(l0)+2166))
if bZ&4!=0{goto d
}
v=l0+804
aC=28
aD=0
aE= *_i32(a,uint32(v))
b0=int32(*_u8(a,uint32(v)+62))
aF=int32(*_u8(a,uint32(b0)+uint32(_consts[90])))
aG=aF&aC
aH= *_i32(a,uint32(aE+aG<<2))
if aH==aD{goto U
}
b1= *_i32(a,uint32(v)+4)
b2= *_i32(a,uint32(v)+8)
F=aG
aI=aH
aJ=aD
V:b3=int32(*_u8(a,uint32(F+b1)))
if b3==aC{I=aI
goto r
}
G=0
H=(F+1)&aF
aK= *_i32(a,uint32(aE+H<<2))
if aK==G{I=G
goto r
}
b4=int32(*_u8(a,uint32(H+b2)))
aL=aJ+1
if uint32(aL&255)<=uint32(b4){F=H
aI=aK
aJ=aL
goto V
}
I=G
r:aM=I
W:if aM==0{goto d
}
b5= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=b5|262144
b6=int32(*_u8(a,uint32(l0)+1075))
if b6&64==0{goto d
}
aN= *_i32(a,uint32(l0)+2064)
if aN!=0{goto X
}
Y:Fn24489(m,l0,8462015,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
d:aO= *_i32(a,uint32(l0)+2332)
switch aO-301{case 0:goto Z
case 1:goto aa
case 2:goto ab
default:}
e:if aA!=0{c=aA
goto b
}
ac:Fn24812(m,l0,10)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
a2=0
*_i64(a,uint32(l0)+1232)=a2
*_i64(a,uint32(l0)+1128)=a2
cy=int32(*_u8(a,uint32(l0)+1564))
cz=cy&249
*_u8(a,uint32(l0)+1564)=uint8(cz)
ad:c=0
goto b
G:if(aj^-1)&base.B2i32(r!=7)==0{goto ae
}
bz= *(*int32)(unsafe.Add(a,_consts[91]))
as=m.T0[bz].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+44)=as
if as!=0{goto l
}
c=27
goto b
ae:if uint32(r)<=32{goto af
}
ao=8707871
ag: *_i32(a,uint32(b)+32)=ao
Fn24486(m,l0,8628787,b+32)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ap=3
aq=r-5
if uint32(aq)<=uint32(ap){goto ah
}
ar=ap
ai:c=ar
goto b
af:bw= *_i32(a,uint32(r<<2)+uint32(_consts[92]))
ao=bw
goto ag
ah:by=int32(*_u8(a,uint32(aq)+uint32(_consts[93])))
ar=by
goto ai
H:c=27
goto b
aj:bI= *_i32(a,uint32(E))
bJ=Fn25205(m,s,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn25199(m,s)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bJ!=0{goto l
}
Fn25226(m,l0+1632)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto l
I:bE= *_i32(a,uint32(E))
au=0
av=Fn25201(m,bE,au,b+44,au)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if av==0{goto aj
}
aw=av
goto J
K:bH=int32(*_u8(a,uint32(ay)+uint32(_consts[93])))
az=bH
goto L
P:bN= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l0)+2316)=bN
if al==0{goto ad
}
bO=int32(*_i16(a,uint32(l0)+1044))
*_i32(a,uint32(b))=bO
Fn24486(m,l0,9023681,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c=47
goto b
Q:bQ= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=bQ& -33
goto R
S:bV= *_i32(a,uint32(aB)+4)
if bV<=0{goto q
}
goto T
U:aM=0
goto W
X:b7= *_i32(a,uint32(aN)+4)
if b7<=0{goto d
}
goto Y
i:cf=m.G0
h=cf-32
m.G0=h
w=l0+804
aP=28
aQ=0
aR= *_i32(a,uint32(w))
cg=int32(*_u8(a,uint32(w)+62))
aS=int32(*_u8(a,uint32(cg)+uint32(_consts[90])))
aT=aS&aP
aU= *_i32(a,uint32(aR+aT<<2))
if aU==aQ{goto ak
}
ch= *_i32(a,uint32(w)+4)
ci= *_i32(a,uint32(w)+8)
J=aT
aV=aU
aW=aQ
al:cj=int32(*_u8(a,uint32(J+ch)))
if cj==aP{N=aV
goto s
}
K=0
L=(J+1)&aS
aX= *_i32(a,uint32(aR+L<<2))
if aX==K{N=K
goto s
}
ck=int32(*_u8(a,uint32(L+ci)))
aY=aW+1
if uint32(aY&255)<=uint32(ck){J=L
aV=aX
aW=aY
goto al
}
N=K
s:O=N
am:if O==0{goto an
}
cn=int32(*_u8(a,uint32(l0)+1071))
switch cn-2{case 0:goto t
case 1:goto c
default:}
co=int32(*_u8(a,uint32(l0)+1075))
if co&64==0{goto c
}
aZ= *_i32(a,uint32(l0)+2064)
if aZ!=0{goto ao
}
ap: *_i32(a,uint32(h)+16)=O
Fn24489(m,l0,9195978,h+16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
c:a1=0
*_u8(a,uint32(l0)+2163)=uint8(a1)
cv=int32(*_u16(a,uint32(l0)+277))
cw=cv&65407|a1
*_u16(a,uint32(l0)+277)=uint16(cw)
m.G0=h+32
goto ac
ab:cd=int32(*_u8(a,uint32(l0)+2163))
if 2<uint32((cd-1)&255){goto i
}
ce=int32(*_u8(a,uint32(l0)+1079))
if ce&8==0{goto i
}
goto e
aa:cb=int32(*_u8(a,uint32(l0)+2163))
if 2<uint32((cb-1)&255){goto e
}
cc=int32(*_u8(a,uint32(l0)+1079))
if cc&4!=0{goto e
}
goto i
Z:b9=int32(*_u8(a,uint32(l0)+2163))
if 2<uint32((b9-1)&255){goto e
}
ca=int32(*_u8(a,uint32(l0)+1079))
if ca&2==0{goto i
}
goto e
t:cr=int32(*_u8(a,uint32(l0)+1075))
if cr&64==0{goto u
}
a0= *_i32(a,uint32(l0)+2064)
if a0!=0{goto aq
}
v: *_i32(a,uint32(h))=aO
Fn24489(m,l0,8904377,h)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
u:cu= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=cu|262144
goto c
ak:O=0
goto am
an:cl=int32(*_u8(a,uint32(l0)+2163))
if cl==0{goto c
}
cm=int32(*_u8(a,uint32(l0)+1071))
if cm!=2{goto c
}
goto t
ao:cp= *_i32(a,uint32(aZ)+4)
if cp<=0{goto c
}
goto ap
aq:cs= *_i32(a,uint32(a0)+4)
if cs<=0{goto u
}
goto v
goto v
}
func Fn27624(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,cz,b,C,aA,D,aB,aC,aD,aE,l,aF,E,aG,aH,aI int32
var cA,aJ,aK,F,aL,G,aM,aN,aO,aP,n,aQ,H,aR,aS,aT int32
var cB,aU,aV,I,aW,J,aX,aY,aZ,a0,o,a1,K,a2,a3,a4 int32
var cC,a5,p,L,a6,N,a7,O,a8,a9,ba,bb,q,bc,P,bd int32
var be,bf,cD,bg,bh,r,Q,bi,R,bj,S,bk,bl,bm,bn,s int32
var bo,T,bp,bq,br,cE,bs,bt,U,bu,V,bv,bw,bx,by,t int32
var bz,W,bA,bB,bC,cF,bD,bE,X,bF,Y,bG,bH,bI,bJ,u int32
var bK,Z,bL,bM,bN,cG,bO,bP,aa,bQ,ab,bR,bS,bT,bU,v int32
var bV,ac,bW,bX,bY,cH,bZ,b0,ad,b1,w,ae,x,af,cI,cJ int32
var y,ag,b2,b3,cK,b4,b5,b6,b7,cL,b8,b9,e,ah,ca,cM int32
var cb,cN,f,g,cc,ai,aj,cd,ak,al,am,an,ao,cO,cP,ce int32
var ap,cQ,cf,cg,ch,ci,c,h,cj,aq,ck,cl,z,ar,as,cR int32
var cS,cm,cn,cT,cU,co,cp,cq,cr,A,at,au,cV,cs,ct,cu int32
var cW,i,av,aw,cX,B,ax,ay,cY,j,az,cZ,cv,cw,cx,cy int32
var d int64
k=0
cz=m.G0
b=cz-272
m.G0=b
d=0
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
C=l1+54
aA=k
D=k
for{aB=4
aC=int32(*_u16(a,uint32(C)))
aD= -32768-aC
aE=(aD-aA)&65535
if uint32(aE)<=uint32(aB){l=aB
}else{l=aE
}
if 32767<=uint32(l){aF=32767
}else{aF=l
}
if l!=0{E=aF
}else{E=1
}
aG=14-(base.I32_clz(E)^31)
aH=255
aI=int32(uint32(E<<(uint(aG)%32)<<8+16384)>>15)
cA=int32(*_u16(a,uint32((int32(uint32(aH-aI)>>23)|aI)&aH<<1)+uint32(_consts[94])))
aJ=2
*_i32(a,uint32(b+264+D<<(uint(aJ)%32)))=aG<<9+cA
if aC!=0{C=C+aJ
aA=aD
D=D+1
continue
}
break
break
}
aK=0
F=l1
aL=aK
G=aK
for{aM=4
aN=int32(*_u16(a,uint32(F)))
aO= -32768-aN
aP=(aO-aL)&65535
if uint32(aP)<=uint32(aM){n=aM
}else{n=aP
}
if 32767<=uint32(n){aQ=32767
}else{aQ=n
}
if n!=0{H=aQ
}else{H=1
}
aR=14-(base.I32_clz(H)^31)
aS=255
aT=int32(uint32(H<<(uint(aR)%32)<<8+16384)>>15)
cB=int32(*_u16(a,uint32((int32(uint32(aS-aT)>>23)|aT)&aS<<1)+uint32(_consts[94])))
aU=2
*_i32(a,uint32(b+208+G<<(uint(aU)%32)))=aR<<9+cB
if aN!=0{F=F+aU
aL=aO
G=G+1
continue
}
break
break
}
aV=0
I=l1+72
aW=aV
J=aV
for{aX=4
aY=int32(*_u16(a,uint32(I)))
aZ= -32768-aY
a0=(aZ-aW)&65535
if uint32(a0)<=uint32(aX){o=aX
}else{o=a0
}
if 32767<=uint32(o){a1=32767
}else{a1=o
}
if o!=0{K=a1
}else{K=1
}
a2=14-(base.I32_clz(K)^31)
a3=255
a4=int32(uint32(K<<(uint(a2)%32)<<8+16384)>>15)
cC=int32(*_u16(a,uint32((int32(uint32(a3-a4)>>23)|a4)&a3<<1)+uint32(_consts[94])))
a5=2
*_i32(a,uint32(b+200+J<<(uint(a5)%32)))=a2<<9+cC
if aY!=0{I=I+a5
aW=aZ
J=J+1
continue
}
break
break
}
p=k
L=b+112
for{if p!=60{a6=0
N=p+(l1+78)
a7=a6
O=a6
for{a8=4
a9=int32(*_u16(a,uint32(N)))
ba= -32768-a9
bb=(ba-a7)&65535
if uint32(bb)<=uint32(a8){q=a8
}else{q=bb
}
if 32767<=uint32(q){bc=32767
}else{bc=q
}
if q!=0{P=bc
}else{P=1
}
bd=14-(base.I32_clz(P)^31)
be=255
bf=int32(uint32(P<<(uint(bd)%32)<<8+16384)>>15)
cD=int32(*_u16(a,uint32((int32(uint32(be-bf)>>23)|bf)&be<<1)+uint32(_consts[94])))
bg=2
*_i32(a,uint32(L+O<<(uint(bg)%32)))=bd<<9+cD
if a9!=0{N=N+bg
a7=ba
O=O+1
continue
}
break
break
}
p=p+6
L=L+8
continue
}
break
break
}
bh=0
if l2<bh{}else{r=0
Q=b+80
for{if r!=20{bi=0
R=r+(l1+24)
bj=bi
S=bi
for{bk=4
bl=int32(*_u16(a,uint32(R)))
bm= -32768-bl
bn=(bm-bj)&65535
if uint32(bn)<=uint32(bk){s=bk
}else{s=bn
}
if 32767<=uint32(s){bo=32767
}else{bo=s
}
if s!=0{T=bo
}else{T=1
}
bp=14-(base.I32_clz(T)^31)
bq=255
br=int32(uint32(T<<(uint(bp)%32)<<8+16384)>>15)
cE=int32(*_u16(a,uint32((int32(uint32(bq-br)>>23)|br)&bq<<1)+uint32(_consts[94])))
bs=2
*_i32(a,uint32(Q+S<<(uint(bs)%32)))=bp<<9+cE
if bl!=0{R=R+bs
bj=bm
S=S+1
continue
}
break
break
}
r=r+10
Q=Q+16
continue
}
break
break
}
bt=0
U=l1+44
bu=bt
V=bt
for{bv=4
bw=int32(*_u16(a,uint32(U)))
bx= -32768-bw
by=(bx-bu)&65535
if uint32(by)<=uint32(bv){t=bv
}else{t=by
}
if 32767<=uint32(t){bz=32767
}else{bz=t
}
if t!=0{W=bz
}else{W=1
}
bA=14-(base.I32_clz(W)^31)
bB=255
bC=int32(uint32(W<<(uint(bA)%32)<<8+16384)>>15)
cF=int32(*_u16(a,uint32((int32(uint32(bB-bC)>>23)|bC)&bB<<1)+uint32(_consts[94])))
bD=2
*_i32(a,uint32(b- -64+V<<(uint(bD)%32)))=bA<<9+cF
if bw!=0{U=U+bD
bu=bx
V=V+1
continue
}
break
break
}
if l2==0{}else{bE=0
X=l1+60
bF=bE
Y=bE
for{bG=4
bH=int32(*_u16(a,uint32(X)))
bI= -32768-bH
bJ=(bI-bF)&65535
if uint32(bJ)<=uint32(bG){u=bG
}else{u=bJ
}
if 32767<=uint32(u){bK=32767
}else{bK=u
}
if u!=0{Z=bK
}else{Z=1
}
bL=14-(base.I32_clz(Z)^31)
bM=255
bN=int32(uint32(Z<<(uint(bL)%32)<<8+16384)>>15)
cG=int32(*_u16(a,uint32((int32(uint32(bM-bN)>>23)|bN)&bM<<1)+uint32(_consts[94])))
bO=2
*_i32(a,uint32(b+56+Y<<(uint(bO)%32)))=bL<<9+cG
if bH!=0{X=X+bO
bF=bI
Y=Y+1
continue
}
break
break
}
bP=0
aa=l1+66
bQ=bP
ab=bP
for{bR=4
bS=int32(*_u16(a,uint32(aa)))
bT= -32768-bS
bU=(bT-bQ)&65535
if uint32(bU)<=uint32(bR){v=bR
}else{v=bU
}
if 32767<=uint32(v){bV=32767
}else{bV=v
}
if v!=0{ac=bV
}else{ac=1
}
bW=14-(base.I32_clz(ac)^31)
bX=255
bY=int32(uint32(ac<<(uint(bW)%32)<<8+16384)>>15)
cH=int32(*_u16(a,uint32((int32(uint32(bX-bY)>>23)|bY)&bX<<1)+uint32(_consts[94])))
bZ=2
*_i32(a,uint32(b+48+ab<<(uint(bZ)%32)))=bW<<9+cH
if bS!=0{aa=aa+bZ
bQ=bT
ab=ab+1
continue
}
break
break
}
}
}
base.MemoryFill(m,b,int32(0),int32(40))
b0=4
ad= *_i32(a,uint32(b)+264)
b1= *_i32(a,uint32(b)+268)
w=1
ae=b+112|b0
x=bh
for{if w==10{break
}
b6=b|b0+x
b7= *_i32(a,uint32(ae))
*_i32(a,uint32(b6))=b7
if 2<=uint32(w){cL= *_i32(a,uint32(b+208+x))
*_i32(a,uint32(b6))=b7-cL
}else{}
w=w+1
ae=ae+8
x=x+4
continue
break
}
af=b1-ad
cI= *_i32(a,uint32(b)+52)
cJ= *_i32(a,uint32(b)+48)
y=0
ag=b- -64
for{if y==32{break
}
b2=l0+y
b3=8
cK= *_i32(a,uint32(ag))
b4=cK+ad
*_i32(a,uint32(b2+b3))=b4+cI
b5=4
*_i32(a,uint32(b2+b5))=cJ+b4
y=y+b3
ag=ag+b5
continue
break
}
*_i32(a,uint32(l0))=0
b8=4
b9=l0+b8
e=k
ah=1
for{if base.B2i32(e==10)==0{ca=0
if e!=0{cM= *_i32(a,uint32(b+208+e<<2))
cb=cM
}else{cb=ca
}
cN= *_i32(a,uint32(b+112+e<<3))
f=ca
g=0
for{if base.B2i32(g==ah)==0{cc=int32(8)<<(uint(g)%32)
if cc<f{ai=f
}else{ai=cc
}
aj=2
cd=int32(int64(f)+int64(int32(8)<<(uint(e)%32)))<<(uint(aj)%32)
ak=b+g<<(uint(aj)%32)
al=ai-f
am=b9+cd
an=b9+f<<(uint(aj)%32)
ao=l0-b8-cd
for{if al!=0{cO= *_i32(a,uint32(ak))
cP= *_i32(a,uint32(an))
ce=cO+(cP+cb)
*_i32(a,uint32(am))=ce
*_i32(a,uint32(ao))=ce+af
ap=4
al=al-1
am=am+ap
an=an+ap
ao=ao-ap
continue
}
break
break
}
cQ= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=cQ+cN
f=ai
g=g+1
continue
}
break
break
}
cf=1
e=e+cf
ah=ah+cf
continue
}
break
break
}
cg=32772
ch=0
ci= *_i32(a,uint32(b)+248)
c=ch
h=ch
for{if base.B2i32(h==10)==0{cj=int32(8)<<(uint(h)%32)
if cj<c{aq=c
}else{aq=cj
}
ck=2
cl=c<<(uint(ck)%32)
z=cl+(l0+cg)
ar=l0-cg-cl
as=aq-c
for{if as!=0{cR= *_i32(a,uint32(b+h<<(uint(ck)%32)))
cS= *_i32(a,uint32(z-32768))
cm=cR+(cS+ci)
*_i32(a,uint32(z))=cm
*_i32(a,uint32(ar))=cm+af
cn=4
z=z+cn
ar=ar-cn
as=as-1
continue
}
break
break
}
c=aq
h=h+1
continue
}
break
break
}
cT= *_i32(a,uint32(b)+188)
cU= *_i32(a,uint32(b)+244)
co=8191
if c<=co{cp=co
}else{cp=c
}
cq=c<<2
cr=32772
A=l0+cq+cr
at=l0-cq-cr
au=cp-c
for{if au!=0{cV= *_i32(a,uint32(A-32768))
cs=cT-cU+ci+cV
*_i32(a,uint32(A))=cs
*_i32(a,uint32(at))=cs+af
ct=4
A=A+ct
at=at-ct
au=au-1
continue
}
break
break
}
cu=4
cW= *_i32(a,uint32(b)+208)
i=0
av=l0-cu
aw=l0+cu
for{if base.B2i32(i==2)==0{cX= *_i32(a,uint32(b+200+i<<2))
B=0
ax=aw
ay=av
for{if base.B2i32(B==4)==0{cY= *_i32(a,uint32(b+80+i<<4+B<<2))
j=0
az=ay
for{if base.B2i32(j==8)==0{cZ= *_i32(a,uint32(b+56+j))
cv=cY+(cW+cX)+cZ
*_i32(a,uint32(j+ax))=cv+ad
*_i32(a,uint32(az))=cv+b1
cw=4
j=j+cw
az=az-cw
continue
}
break
break
}
cx=8
B=B+1
ax=ax+cx
ay=ay-cx
continue
}
break
break
}
cy=32
i=i+1
av=av-cy
aw=aw+cy
continue
}
break
break
}
m.G0=b+272
return
}
func Fn29274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var H,c,b,g,bV,ac,p,bW,ad,d,au,ae,bX,bY,af,bZ int32
var b0,av,aw,b1,I,ag,l,h,q,ax,ay,ah,r,az,aA,aB int32
var e,ai,s,n,aj,ak,b2,b3,b4,b5,b6,aC,b7,b8,b9,ca int32
var cb,cc,cd,aD,al,aE,ce,cf,aF,cg,ch,J,ci,aG,cj,aH int32
var ck,t,cl,cm,cn,co,cp,aI,K,cq,cr,L,cs,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,u,N,ct,aY int32
var aZ,am,an,a0,O,v,P,cu,cv,a1,Q,f,k,R,w,x int32
var y,ao,cw,a2,i,cx,cy,cz,cA,a3,cB,cC,cD,o,j,cE int32
var cF,cG,cH,cI,cJ,a4,a5,cK,z,a6,a7,cL,cM,cN,cO,cP int32
var cQ,cR,a8,a9,ba,bb,cS,A,bc,bd,cT,cU,cV,cW,cX,cY int32
var cZ,be,bf,bg,bh,c0,B,bi,bj,c1,c2,c3,c4,c5,c6,c7 int32
var bk,bl,bm,bn,c8,C,bo,bp,c9,da,db,dc,dd,de,df,bq int32
var ap,br,aq,D,bs,dg,dh,di,dj,dk,dl,dm,bt,ar,bu,dn int32
var do,bv,dp,dq,S,dr,ds,dt,du,bw,dv,bx,by,dw,E,dx int32
var dy,dz,dA,dB,bz,T,dC,dD,U,dE,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,bL,bM,bN,bO,F,bP,bQ,as,at,dF,dG int32
var dH,dI,dJ,bR,V,W,G,dK,dL,bS,X,Y,Z,aa,ab,bT int32
var bU int32
_=ct
H=0
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l2)+44)
bV= *_i32(a,uint32(g)+2992)
ac= *_i32(a,uint32(l2)+8)
p= *_i32(a,uint32(l2)+12)
if l6!=0{goto q
}
ad=H
r:d=l2+100
au=bV-l3
ae= *_i32(a,uint32(ac)+16)
bX= *_i32(a,uint32(p)+16)
bY= *_i32(a,uint32(p))
af= *_i32(a,uint32(l0))
*_i32(a,uint32(l5))=af
bZ= *_i32(a,uint32(ac))
b0= *_i32(a,uint32(ac)+16)
*_i32(a,uint32(b)+60)=l1
av=bZ+b0*base.I32_extend16_s(af)+af>>16
aw=g+2996
b1= *_i32(a,uint32(l2)+16)
if b1!=0{goto s
}
Q=l2+48
f=av
k=au
R=H
w=ad
x=H
t:if k<=0{bT=R
bU=w
goto j
}
y=k-1
ao= *_i32(a,uint32(aw+y<<2))
*_i32(a,uint32(b)+56)=0
cw= *_i32(a,uint32(l2)+56)
a2=int32(*_i16(a,uint32(l5)))
i=g+y*136
cx=int32(*_i16(a,uint32(i)+8))
if a2+cx<cw{goto a
}
cy= *_i32(a,uint32(l2)+60)
cz=int32(*_i16(a,uint32(i)+16))
if cy<cz+a2{goto a
}
cA= *_i32(a,uint32(l2)+48)
a3=int32(*_i16(a,uint32(l5)+2))
cB=int32(*_i16(a,uint32(i)+26))
if a3+cB<cA{goto a
}
cC= *_i32(a,uint32(l2)+52)
cD=int32(*_i16(a,uint32(i)+34))
if cC<cD+a3{goto a
}
o=g-124+k*136
j=1
u:if ao<j{goto k
}
cE= *_i32(a,uint32(o))
*_i32(a,uint32(b)+32)=f+cE
cF= *_i32(a,uint32(o+8))
*_i32(a,uint32(b)+36)=f+cF
cG= *_i32(a,uint32(o+16))
*_i32(a,uint32(b)+40)=f+cG
cH= *_i32(a,uint32(o+24))
*_i32(a,uint32(b)+44)=f+cH
cI= *_i32(a,uint32(l2)+136)
m.T0[cI].(func(*base.Module,int32,int32,int32,int32,int32))(m,bY,bX,c+-32,ae,c+-48)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto f
}
a4= *_i32(a,uint32(b)+16)
a5=c+ -4
cK=m.G0
z=cK-16
m.G0=z
a6= *_i32(a,uint32(a5))
if uint32(a6)<=uint32(a4){goto l
}
a7=i+j<<3
cL=int32(*_u16(a,uint32(a7)))
cM=int32(*_u16(a,uint32(l5)))
cN=cL+cM
*_u16(a,uint32(z)+12)=uint16(cN)
cO=int32(*_u16(a,uint32(a7)+2))
cP=int32(*_u16(a,uint32(l5)+2))
cQ=cO+cP
*_u16(a,uint32(z)+14)=uint16(cQ)
cR=Fn29270(m,z+12,d)
a=m.M
a8=cR+a4
if uint32(a6)<=uint32(a8){goto l
}
*_i32(a,uint32(a5))=a8
*_i32(a,uint32(c+-8))=j
l:m.G0=z+16
a9= *_i32(a,uint32(b)+20)
ba=j+1
bb=c+ -4
cS=m.G0
A=cS-16
m.G0=A
bc= *_i32(a,uint32(bb))
if uint32(bc)<=uint32(a9){goto m
}
bd=i+ba<<3
cT=int32(*_u16(a,uint32(bd)))
cU=int32(*_u16(a,uint32(l5)))
cV=cT+cU
*_u16(a,uint32(A)+12)=uint16(cV)
cW=int32(*_u16(a,uint32(bd)+2))
cX=int32(*_u16(a,uint32(l5)+2))
cY=cW+cX
*_u16(a,uint32(A)+14)=uint16(cY)
cZ=Fn29270(m,A+12,d)
a=m.M
be=cZ+a9
if uint32(bc)<=uint32(be){goto m
}
*_i32(a,uint32(bb))=be
*_i32(a,uint32(c+-8))=ba
m:m.G0=A+16
bf= *_i32(a,uint32(b)+24)
bg=j+2
bh=c+ -4
c0=m.G0
B=c0-16
m.G0=B
bi= *_i32(a,uint32(bh))
if uint32(bi)<=uint32(bf){goto n
}
bj=i+bg<<3
c1=int32(*_u16(a,uint32(bj)))
c2=int32(*_u16(a,uint32(l5)))
c3=c1+c2
*_u16(a,uint32(B)+12)=uint16(c3)
c4=int32(*_u16(a,uint32(bj)+2))
c5=int32(*_u16(a,uint32(l5)+2))
c6=c4+c5
*_u16(a,uint32(B)+14)=uint16(c6)
c7=Fn29270(m,B+12,d)
a=m.M
bk=c7+bf
if uint32(bi)<=uint32(bk){goto n
}
*_i32(a,uint32(bh))=bk
*_i32(a,uint32(c+-8))=bg
n:m.G0=B+16
bl= *_i32(a,uint32(b)+28)
bm=j+3
bn=c+ -4
c8=m.G0
C=c8-16
m.G0=C
bo= *_i32(a,uint32(bn))
if uint32(bo)<=uint32(bl){goto o
}
bp=i+bm<<3
c9=int32(*_u16(a,uint32(bp)))
da=int32(*_u16(a,uint32(l5)))
db=c9+da
*_u16(a,uint32(C)+12)=uint16(db)
dc=int32(*_u16(a,uint32(bp)+2))
dd=int32(*_u16(a,uint32(l5)+2))
de=dc+dd
*_u16(a,uint32(C)+14)=uint16(de)
df=Fn29270(m,C+12,d)
a=m.M
bq=df+bl
if uint32(bo)<=uint32(bq){goto o
}
*_i32(a,uint32(bn))=bq
*_i32(a,uint32(c+-8))=bm
o:m.G0=C+16
o=o+32
j=j+4
goto u
q:bW= *_i32(a,uint32(l6))
ad=bW
goto r
j: *_i32(a,uint32(l4))=bT
if l6!=0{goto v
}
w:m.G0=b- -64
return
x: *_i32(a,uint32(b)+60)=l
bT=q
bU=ax
goto j
s:I=l2+48
ag=av
l=l1
h=au
q=H
ax=ad
ay=1
b:if h<=0{goto x
}
ah=0
r=h-1
az= *_i32(a,uint32(aw+r<<2))
if ah<az{goto y
}
aA=ah
z:aB=136
e=l
ai=ah
s=g-128+h*aB
n=0
A:if ai==aA{goto B
}
aC=ai+1
b7=int32(*_u16(a,uint32(s)))
b8=int32(*_u16(a,uint32(l5)))
b9=b7+b8
*_u16(a,uint32(b)+32)=uint16(b9)
ca=int32(*_u16(a,uint32(s+2)))
cb=int32(*_u16(a,uint32(l5)+2))
cc=ca+cb
*_u16(a,uint32(b)+34)=uint16(cc)
cd= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+12)=cd
aD=c+ -52
al=0
aE=int32(*_i16(a,uint32(aD)+2))
ce= *_i32(a,uint32(I))
if aE<ce{J=al
goto g
}
cf= *_i32(a,uint32(I)+4)
if cf<aE{J=al
goto g
}
aF=int32(*_i16(a,uint32(aD)))
cg= *_i32(a,uint32(I)+8)
if aF<cg{J=al
goto g
}
ch= *_i32(a,uint32(I)+12)
J=base.B2i32(aF<=ch)
g:if J==0{am=e
an=n
goto p
}
ci= *_i32(a,uint32(s+4))
aG=Fn29269(m,l2,p,ag+ci,ae)
a=m.M
cj=m.ExcPending
if cj!=0{goto f
}
if uint32(e)<=uint32(aG){am=e
an=n
goto p
}
aH=c+ -32
ck=m.G0
t=ck-16
m.G0=t
cl= *_i32(a,uint32(d)+28)
cm= *_i32(a,uint32(d)+12)
cn=int32(*_u8(a,uint32(d)+8))
co=int32(*_u16(a,uint32(aH)))
cp=int32(*_u16(a,uint32(d)+4))
aI=3
K=(co-cp)<<(uint(aI)%32)
*_u16(a,uint32(t)+12)=uint16(K)
cq=int32(*_u16(a,uint32(aH)+2))
cr=int32(*_u16(a,uint32(d)+6))
L=(cq-cr)<<(uint(aI)%32)
*_u16(a,uint32(t)+14)=uint16(L)
switch cn{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
default:u=0
}
c:m.G0=t+16
N=u+aG
ct=base.B2i32(uint32(N)<uint32(e))
if uint32(N)<uint32(e){goto G
}
aY=e
H:if uint32(N)<uint32(e){goto I
}
aZ=n
J:am=aY
an=aZ
p:e=am
ai=aC
s=s+8
n=an
goto A
y:aA=az
goto z
K:a0=q+ay
if h<4{l=e
h=r
q=a0
goto b
}
O=g+3076+h<<2
v=r
P=a0
L:cu= *_i32(a,uint32(O+4))
cv= *_i32(a,uint32(O))
if v<3{l=e
h=v
q=P
goto b
}
if cu!=cv{l=e
h=v
q=P
goto b
}
a1=1
O=O-4
v=v-a1
P=P+a1
goto L
B:if n==0{goto K
}
aj= *_i32(a,uint32(l5))
ak=g+r*aB+n<<3
b2=int32(*_u16(a,uint32(ak)))
b3=aj+b2
*_u16(a,uint32(l5))=uint16(b3)
b4=int32(*_u16(a,uint32(ak)+2))
b5=b4+int32(uint32(aj)>>16)
*_u16(a,uint32(l5)+2)=uint16(b5)
b6= *_i32(a,uint32(ak)+4)
ag=ag+b6
l=e
h=r
ax=aj
ay=0
goto b
f:return
F:aT=base.I32_extend16_s(L)
aU=31
aV=aT>>(uint(aU)%32)
aW=base.I32_extend16_s(K)
aX=aW>>(uint(aU)%32)
u=aT^aV-aV+(aW^aX-aX)
goto c
E:aO=base.I32_extend16_s(L)
aP=31
aQ=aO>>(uint(aP)%32)
aR=base.I32_extend16_s(K)
aS=aR>>(uint(aP)%32)
u=int32(uint32((aO^aQ-aQ+(aR^aS-aS))*15)>>3)
goto c
D:aJ=base.I32_extend16_s(L)
aK=31
aL=aJ>>(uint(aK)%32)
aM=base.I32_extend16_s(K)
aN=aM>>(uint(aK)%32)
u=(aJ^aL-aL+(aM^aN-aN))<<2
goto c
C:cs=Fn29264(m,t+12,cm,l2+116)
a=m.M
u=int32(uint32(cs*cl+256)>>9)
goto c
G:aY=N
goto H
I:aZ=aC
goto J
k:bQ= *_i32(a,uint32(b)+56)
if bQ!=0{goto M
}
bR=R+base.B2i32(x==0)
if k<4{X=f
Y=bR
Z=y
aa=w
ab=x
goto d
}
V=g+3076+k<<2
W=bR
G=y
N:if G<3{X=f
Y=W
Z=G
aa=w
ab=x
goto d
}
dK= *_i32(a,uint32(V))
dL= *_i32(a,uint32(V+4))
if dK!=dL{X=f
Y=W
Z=G
aa=w
ab=x
goto d
}
bS=1
V=V-4
W=W+bS
G=G-bS
goto N
a:ap=0
if ap<ao{goto O
}
br=ap
P:aq=ap
D=g-128+k*136
Q:if aq==br{goto k
}
bs=aq+1
dg=int32(*_u16(a,uint32(D)))
dh=int32(*_u16(a,uint32(l5)))
di=dg+dh
*_u16(a,uint32(b)+32)=uint16(di)
dj=int32(*_u16(a,uint32(D+2)))
dk=int32(*_u16(a,uint32(l5)+2))
dl=dj+dk
*_u16(a,uint32(b)+34)=uint16(dl)
dm= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=dm
bt=c+ -56
ar=0
bu=int32(*_i16(a,uint32(bt)+2))
dn= *_i32(a,uint32(Q))
if bu<dn{S=ar
goto h
}
do= *_i32(a,uint32(Q)+4)
if do<bu{S=ar
goto h
}
bv=int32(*_i16(a,uint32(bt)))
dp= *_i32(a,uint32(Q)+8)
if bv<dp{S=ar
goto h
}
dq= *_i32(a,uint32(Q)+12)
S=base.B2i32(bv<=dq)
h:if S==0{goto i
}
dr= *_i32(a,uint32(p))
ds= *_i32(a,uint32(p)+16)
dt= *_i32(a,uint32(D+4))
du= *_i32(a,uint32(l2)+132)
bw=m.T0[du].(func(*base.Module,int32,int32,int32,int32)int32)(m,dr,ds,f+dt,ae)
a=m.M
dv=m.ExcPending
if dv!=0{goto f
}
bx= *_i32(a,uint32(b)+60)
if uint32(bx)<=uint32(bw){goto i
}
by=c+ -32
dw=m.G0
E=dw-16
m.G0=E
dx= *_i32(a,uint32(d)+28)
dy= *_i32(a,uint32(d)+12)
dz=int32(*_u8(a,uint32(d)+8))
dA=int32(*_u16(a,uint32(by)))
dB=int32(*_u16(a,uint32(d)+4))
bz=3
T=(dA-dB)<<(uint(bz)%32)
*_u16(a,uint32(E)+12)=uint16(T)
dC=int32(*_u16(a,uint32(by)+2))
dD=int32(*_u16(a,uint32(d)+6))
U=(dC-dD)<<(uint(bz)%32)
*_u16(a,uint32(E)+14)=uint16(U)
switch dz{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
default:F=0
}
e:m.G0=E+16
bP=F+bw
if uint32(bx)<=uint32(bP){goto i
}
*_i32(a,uint32(b)+56)=bs
*_i32(a,uint32(b)+60)=bP
i:aq=bs
D=D+8
goto Q
O:br=ao
goto P
U:bK=base.I32_extend16_s(U)
bL=31
bM=bK>>(uint(bL)%32)
bN=base.I32_extend16_s(T)
bO=bN>>(uint(bL)%32)
F=bK^bM-bM+(bN^bO-bO)
goto e
T:bF=base.I32_extend16_s(U)
bG=31
bH=bF>>(uint(bG)%32)
bI=base.I32_extend16_s(T)
bJ=bI>>(uint(bG)%32)
F=int32(uint32((bF^bH-bH+(bI^bJ-bJ))*15)>>3)
goto e
S:bA=base.I32_extend16_s(U)
bB=31
bC=bA>>(uint(bB)%32)
bD=base.I32_extend16_s(T)
bE=bD>>(uint(bB)%32)
F=(bA^bC-bC+(bD^bE-bE))<<2
goto e
R:dE=Fn29264(m,E+12,dy,l2+116)
a=m.M
F=int32(uint32(dE*dx+256)>>9)
goto e
d:f=X
k=Z
R=Y
w=aa
x=ab
goto t
M:as= *_i32(a,uint32(l5))
at=i+bQ<<3
dF=int32(*_u16(a,uint32(at)))
dG=as+dF
*_u16(a,uint32(l5))=uint16(dG)
dH=int32(*_u16(a,uint32(at)+2))
dI=dH+int32(uint32(as)>>16)
*_u16(a,uint32(l5)+2)=uint16(dI)
dJ= *_i32(a,uint32(at)+4)
X=f+dJ
Y=R
Z=y
aa=as
ab=1
goto d
v: *_i32(a,uint32(l6))=bU
goto w
}
func Fn29490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,P,q,a4,a5,Q,y,R,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,S,br int32
var T,bs,l,z,bt,bu,bv,bw,bx,by,bz,U,V,bA,bB,bC int32
var bD,W,X,bE,Y,bF,bG,bH,bI,Z,aa,bJ,ab,bK,bL,bM int32
var bN,ac,ad,ae,af,bO,ag,bP,bQ,bR,bS,ah,ai,aj,ak,A int32
var bT,bU,bV,bW,al,am,B,C,an,bX,bY,c,ao,ap,aq,ar int32
var as,at,bZ,b0,d,b1,au,av,D,b2,b3,b4,b5,n,aw,b6 int32
var ax,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ay,ci,o,az,E,aA,e,aB,F,aC,r,s,t,aD float64
var u,aE,aF,aG,G,aH,b,aI,aJ,j,H,I,aK,aL,aM,J float64
var K,k,aN,aO,v,w,aP,aQ,aR,x,cj,aS,aT,ck,aU,aV float64
var aW,aX,L,aY,p,aZ,N,a0,f float64
var a1,g,a2,a3,O int64
_=a4
h=0
i= *_i32(a,uint32(l0))
P=int32(*_u8(a,uint32(l0)+uint32(_consts[95])))
q= *_i32(a,uint32(i+P<<2)+uint32(_consts[96]))
a4=base.B2i32(h<q)
a5=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if a5==h{goto o
}
if h<q{goto p
}
y=i+45208
q:ch= *_f64(a,uint32(y))
if h<q{goto r
}
R=i+45224
s:ay= *_f64(a,uint32(R))
a6=Fn27238(m,l0)
a=m.M
if a6!=0{goto t
}
a9=int32(*_u8(a,uint32(l0)+uint32(_consts[99])))
if a9==0{goto u
}
v:bb= *_i32(a,uint32(l0)+uint32(_consts[101]))
if bb!=0{goto g
}
bc= *_i32(a,uint32(i)+uint32(_consts[102]))
if bc!=0{goto g
}
bd= *_i32(a,uint32(l0)+uint32(_consts[103]))
if bd!=1{o=ay
goto b
}
be= *_i32(a,uint32(l0)+uint32(_consts[104]))
if 20<uint32(be){o=ay
goto b
}
g:o=ch
b:az=float64(50)
bf= *_i32(a,uint32(l0)+uint32(_consts[105]))
bg= *_i32(a,uint32(l0)+uint32(_consts[106]))
E=base.F64_mul(o,base.F64_div(base.F64_convert_i32_s(bf*bg),base.F64_convert_i32_s(l2*l3)))
if base.F64_gt(E,az)!=0{goto w
}
aA=E
x:if base.F64_lt(E,float64(0.005))!=0{goto y
}
e=aA
z:bh=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if bh==3{goto A
}
br= *_i32(a,uint32(l0)+uint32(_consts[101]))
if br!=0{goto h
}
af=l0+383480
B:bO= *_i32(a,uint32(l0)+uint32(_consts[108]))
ag=200
bP= *_i32(a,uint32(l0)+uint32(_consts[109]))
bQ=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bR= *_i32(a,uint32(l0)+uint32(_consts[110]))
bS=Fn29486(m,l0,bQ,bO,e,bR)
a=m.M
ah=bP*bS>>9
if ah<=ag{goto C
}
ai=ah
D:aj=h
ak=af
A=ai
E:if 201<=A{goto F
}
G=float64(1)
G:bU= *_i32(a,uint32(l0)+uint32(_consts[111]))
*_i32(a,uint32(l0)+uint32(_consts[112]))=bU
bV= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(l0)+uint32(_consts[111]))=bV
bW= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l0)+uint32(_consts[114]))=bW
aH=float64(0.25)
if base.F64_gt(G,aH)!=0{goto H
}
b=aH
I:if base.F64_gt(b,float64(1.1))!=0{goto J
}
al=base.F64_lt(b,float64(0.9))
K: *_i32(a,uint32(l0)+uint32(_consts[113]))=al
if base.F64_gt(b,float64(0))==0{x=float64(0.75)
goto k
}
g=base.I64_reinterpret_f64(b)
if g<=4503599627370495{goto L
}
if 9218868437227405311<uint64(g){aO=b
goto l
}
am= -1023
a2=int64(uint64(g)>>32)
if a2!=1072693248{goto M
}
if base.I32_wrap_i64(g)!=0{O=g
B=am
C=1072693248
goto i
}
v=float64(0)
j:w=base.F64_abs(v)
aP=float64(0.5)
if base.F64_gt(w,aP)!=0{goto N
}
aQ=base.F64_add(base.F64_mul(w,aP),float64(0.25))
O:bX= *_i32(a,uint32(l0)+uint32(_consts[115]))
if bX!=0{x=aQ
goto k
}
if base.F64_gt(w,float64(0.5))!=0{goto P
}
aR=base.F64_add(base.F64_mul(w,float64(0.75)),float64(0.25))
Q:x=aR
k:if aj==0{goto c
}
bY= *_i32(a,uint32(l0)+uint32(_consts[116]))
if bY<=0{goto c
}
c= *_i32(a,uint32(l0)+uint32(_consts[117]))
if base.F64_gt(b,float64(1.25))!=0{goto R
}
if base.F64_lt(b,float64(0.5))==0{goto c
}
ar=4
as= *_i32(a,uint32(c)+4)
if ar<=as{goto S
}
at=as
T: *_i32(a,uint32(c)+4)=at+1
ck= *_f64(a,uint32(c)+80)
aU=base.F64_add(ck,float64(0.05))
aV=float64(0.25)
if base.F64_lt(aU,aV)!=0{goto U
}
aW=aV
V: *_f64(a,uint32(c)+80)=aW
c:if base.F64_gt(b,float64(1.01))!=0{goto W
}
if base.F64_lt(b,float64(0.99))==0{p=e
goto d
}
L=float64(1)
aY=base.F64_mul(e,base.F64_div(L,base.F64_add(base.F64_mul(base.F64_add(base.F64_div(L,b),float64(-1)),x),L)))
if base.F64_lt(aY,float64(0.005))==0{p=aY
goto d
}
p=float64(0.005)
d:aZ=float64(50)
bZ= *_i32(a,uint32(l0)+uint32(_consts[105]))
b0= *_i32(a,uint32(l0)+uint32(_consts[106]))
N=base.F64_div(p,base.F64_div(base.F64_convert_i32_s(bZ*b0),base.F64_convert_i32_s(l2*l3)))
if base.F64_gt(N,aZ)!=0{goto X
}
a0=N
Y:if base.F64_lt(N,float64(0.005))!=0{goto Z
}
f=a0
aa:d= *_i32(a,uint32(l0))
b1=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if b1==0{goto ab
}
au=1
av= *_i32(a,uint32(l0)+uint32(_consts[118]))
if uint32(au)<uint32(av){n=au
goto e
}
D=0
if av!=0{n=D
goto e
}
b2=int32(*_u8(a,uint32(l0)+uint32(_consts[119])))
if b2!=0{n=D
goto e
}
b3= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(b3)+uint32(_consts[120]))
if b4==0{n=D
goto e
}
b5=int32(*_u8(a,uint32(l0)+uint32(_consts[121])))
n=base.B2i32(b5!=1)
e:if n!=0{goto ac
}
b8=int32(*_u8(a,uint32(l0)+uint32(_consts[99])))
if b8==0{goto ad
}
ae:ca= *_i32(a,uint32(ak))
if ca!=0{goto f
}
cb= *_i32(a,uint32(d)+uint32(_consts[102]))
if cb!=0{goto f
}
cc= *_i32(a,uint32(l0)+uint32(_consts[103]))
if cc==1{goto af
}
ag: *_f64(a,uint32(d)+uint32(_consts[122]))=f
return
o:if h<q{goto ah
}
Q=i+45232
ai:cg= *_f64(a,uint32(Q))
o=cg
goto b
ah:Q=l0+384104
goto ai
p:y=l0+384080
goto q
r:R=l0+384096
goto s
t:a7=int32(*_u8(a,uint32(i+P)+256))
a8=int32(*_u8(a,uint32(a7)+uint32(_consts[98])))
ci= *_f64(a,uint32(y+a8<<3))
o=ci
goto b
u:ba=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
if ba!=1{goto g
}
goto v
w:aA=az
goto x
y:e=float64(0.005)
goto z
h:return
a:T=l0+383480
if bj&255==0{af=T
goto B
}
bs= *_i32(a,uint32(l0)+uint32(_consts[109]))
aB=base.F64_convert_i32_s(bs<<4)
l= *_i32(a,uint32(l0)+uint32(_consts[117]))
z= *_i32(a,uint32(l0)+uint32(_consts[108]))
bt= *_i32(a,uint32(l0)+uint32(_consts[123]))
if bt==0{goto aj
}
bw= *_i32(a,uint32(l0)+uint32(_consts[124]))
bx= *_i32(a,uint32(l0)+uint32(_consts[125]))
by= *_i32(a,uint32(l))
bz=base.I32_div_s(bw*(bx*by),int32(100))
U=bz
F=float64(0)
ak:V=200
bA= *_i32(a,uint32(l0)+uint32(_consts[109]))
bB=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bC= *_i32(a,uint32(l0)+uint32(_consts[110]))
bD=Fn29486(m,l0,bB,z,e,bC)
a=m.M
W=bA*bD>>9
if W<=V{goto al
}
X=W
am:bE= *_i32(a,uint32(l)+96)
Y=200
bF= *_i32(a,uint32(l0)+uint32(_consts[109]))
bG=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bH= *_i32(a,uint32(l0)+uint32(_consts[110]))
bI=Fn29486(m,l0,bG,bE+z,e,bH)
a=m.M
Z=bF*bI>>9
if Z<=Y{goto an
}
aa=Z
ao:bJ= *_i32(a,uint32(l)+100)
ab=200
bK= *_i32(a,uint32(l0)+uint32(_consts[109]))
bL=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bM= *_i32(a,uint32(l0)+uint32(_consts[110]))
bN=Fn29486(m,l0,bL,bJ+z,e,bM)
a=m.M
ac=bK*bN>>9
if ac<=ab{goto ap
}
ad=ac
aq:aC=base.F64_div(base.F64_convert_i32_s(U),aB)
r=base.F64_add(base.F64_mul(F,base.F64_convert_i32_s(ad)),base.F64_add(base.F64_mul(base.F64_sub(base.F64_sub(float64(1),aC),F),base.F64_convert_i32_s(X)),base.F64_mul(aC,base.F64_convert_i32_s(aa))))
a1=base.I64_reinterpret_f64(r)
ae=base.I32_wrap_i64(int64(uint64(a1)>>52))&2047
if uint32(ae)<=1074{goto ar
}
aF=r
as:aG=aF
at:aj=1
ak=T
A=base.I32_trunc_sat_f64_s(aG)
goto E
A:bi= *_i32(a,uint32(l0)+uint32(_consts[101]))
if bi!=0{goto h
}
bj=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
bk=int32(*_u8(a,uint32(l0)+uint32(_consts[127])))
if bk!=1{goto a
}
bl= *_i32(a,uint32(l0)+uint32(_consts[128]))
if bl==0{goto a
}
bm= *_i32(a,uint32(l0)+uint32(_consts[117]))
bn= *_i32(a,uint32(bm)+112)
if bn!=0{goto a
}
bo=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if bo&253==0{goto a
}
bp= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(bp)+uint32(_consts[102]))
if bq!=0{goto a
}
*_i64(a,uint32(l0)+uint32(_consts[113]))=0
S= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(l0)+uint32(_consts[112]))=S
*_i32(a,uint32(l0)+uint32(_consts[111]))=S
return
aj:bu= *_i32(a,uint32(l)+28)
bv= *_i32(a,uint32(l)+32)
U=bu
F=base.F64_div(base.F64_convert_i32_s(bv),aB)
goto ak
al:X=V
goto am
an:aa=Y
goto ao
ap:ad=ab
goto aq
ar:if uint32(ae)<=1021{goto au
}
s=base.F64_abs(r)
t=base.F64_sub(base.F64_add(base.F64_add(s,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),s)
if base.F64_gt(t,float64(0.5))!=0{goto av
}
aD=base.F64_add(s,t)
if base.F64_le(t,float64(-0.5))==0{u=aD
goto m
}
u=base.F64_add(aD,float64(1))
m:if a1<0{goto aw
}
aE=u
ax:aF=aE
goto as
au:aG=base.F64_mul(r,float64(0))
goto at
av:u=base.F64_add(base.F64_add(s,t),float64(-1))
goto m
aw:aE=base.F64_neg(u)
goto ax
C:ai=ag
goto D
F:bT= *_i32(a,uint32(l0)+uint32(_consts[129]))
G=base.F64_div(base.F64_convert_i32_s(bT),base.F64_convert_i32_u(A))
goto G
H:b=G
goto I
J:al= -1
goto K
l:v=aO
goto j
i:an=C+614242
aI=base.F64_convert_i32_s(int32(uint32(an)>>20)+B)
aJ=base.F64_mul(aI,float64(0.30102999566361177))
j=base.F64_add(base.F64_reinterpret_i64(O&4294967295|base.I64_extend_i32_u(an&1048575+1072079006)<<32),float64(-1))
H=base.F64_mul(j,base.F64_mul(j,float64(0.5)))
I=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(j,H))& -4294967296)
aK=float64(0.4342944818781689)
aL=base.F64_mul(I,aK)
aM=base.F64_add(aJ,aL)
J=base.F64_div(j,base.F64_add(j,float64(2)))
K=base.F64_mul(J,J)
k=base.F64_mul(K,K)
aN=base.F64_add(base.F64_mul(J,base.F64_add(H,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(K,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(j,I),H))
aO=base.F64_add(aM,base.F64_add(base.F64_add(aL,base.F64_sub(aJ,aM)),base.F64_add(base.F64_mul(aN,aK),base.F64_add(base.F64_mul(aI,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(aN,I),float64(2.5082946711645275e-11))))))
goto l
ay:a3=base.I64_reinterpret_f64(base.F64_mul(b,float64(1.8014398509481984e+16)))
O=a3
B= -1077
C=base.I32_wrap_i64(int64(uint64(a3)>>32))
goto i
L:if base.F64_eq(b,float64(0))!=0{goto az
}
if 0<=g{goto ay
}
v=base.F64_div(base.F64_sub(b,b),float64(0))
goto j
az:v=math.Float64frombits(uint64(0xfff0000000000000))
goto j
M:O=g
B=am
C=base.I32_wrap_i64(a2)
goto i
N:aQ=float64(0.5)
goto O
P:aR=float64(0.625)
goto Q
R:ao= -4
ap= *_i32(a,uint32(c)+4)
if ap<=ao{goto aA
}
aq=ap
aB: *_i32(a,uint32(c)+4)=aq-1
cj= *_f64(a,uint32(c)+80)
aS=base.F64_add(cj,float64(-0.05))
if base.F64_gt(aS,float64(0))!=0{goto aC
}
aT=math.Float64frombits(uint64(0x8000000000000000))
aD: *_f64(a,uint32(c)+80)=aT
goto c
aA:aq=ao
goto aB
aC:aT=aS
goto aD
S:at=ar
goto T
U:aW=aU
goto V
W:aX=base.F64_mul(e,base.F64_add(base.F64_mul(base.F64_add(b,float64(-1)),x),float64(1)))
if base.F64_gt(aX,float64(50))==0{p=aX
goto d
}
p=float64(50)
goto d
X:a0=aZ
goto Y
Z:f=float64(0.005)
goto aa
ab: *_f64(a,uint32(d)+uint32(_consts[130]))=f
return
ac:aw=int32(*_u8(a,uint32(l0)+uint32(_consts[95])))
b6=int32(*_u8(a,uint32(d+aw)+256))
ax=int32(*_u8(a,uint32(b6)+uint32(_consts[98])))
if l1==0{goto aE
}
b7= *_i32(a,uint32(d+aw<<2)+uint32(_consts[96]))
if!(b7<=0){*_f64(a,uint32(l0+ax<<3)+uint32(_consts[131]))=f
return
}
aE: *_f64(a,uint32(d+ax<<3)+uint32(_consts[132]))=f
return
f:if l1==0{goto n
}
ce=int32(*_u8(a,uint32(l0)+uint32(_consts[95])))
cf= *_i32(a,uint32(d+ce<<2)+uint32(_consts[96]))
if cf<=0{goto n
}
*_f64(a,uint32(l0)+uint32(_consts[131]))=f
return
ad:b9=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
if b9!=1{goto f
}
goto ae
af:cd= *_i32(a,uint32(l0)+uint32(_consts[104]))
if uint32(cd)<21{goto f
}
goto ag
n: *_f64(a,uint32(d)+uint32(_consts[132]))=f
goto h
}
func Fn29527(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,b0,h,F,G,l,H,b,I,J,aD,n,K,d,f,aE int32
var L,aF,N,aG,aH,aI,aJ,o,aK,O,aL,aM,aN,b1,aO,P int32
var g,Q,R,S,T,U,aP,aQ,c,V,i,W,X,Y,Z,aR int32
var p,aa,q,ab,r,ac,s,t,ad,u,ae,aS,j,af,ag,v int32
var aT,aU,b2,w,ah,b3,b4,ai,aj,aV,ak,aW,aX,aY,aZ,x int32
var a0,al,a1,a2,a3,b5,a4,b6,y,am,an,k,b7,a5,ao,a6 int32
var ap,a7,a8,a9,ba,z,bb,aq,bc,bd,be,b8,bf,bg,ar,bh int32
var as,bi,bj,bk,bl,A,bm,at,bn,bo,bp,b9,bq,e,br,bs int32
var ca,cb,bt,au,bu,av,bv,bw,bx,by,B,bz,aw,bA,bB,bC int32
var cc,bD,bE,ax,bF,ay,bG,bH,bI,bJ,C,bK,az,bL,bM,bN int32
var cd,bO,bP,aA,bQ,aB,bR,bS,bT,bU,D,bV,aC,bW,bX,bY int32
var ce,bZ int32
E=0
b0=m.G0
h=b0-16
m.G0=h
if E<l2{F=l2
}else{F=E
}
if 2<=F{G=2
}else{G=F
}
l=E
H=l0+37760
for{if l!=7{b=0
I=l1+1374
J=H
for{if b==G{break
}
aD=0
n=aD
K=J
d=aD
for{if n==48{break
}
switch l{case 0:f=l1+966+b*24+d*12
case 1:f=l1+1014+b*28+d*14
case 2:f=l1+1070+b<<5+d<<4
case 3:f=l1+1134+b*36+d*18
case 4:f=l1+1206+b*40+d*20
case 5:f=l1+1286+b*44+d*22
default:f=n+I
}
aE=0
L=f
aF=aE
N=aE
for{aG=4
aH=int32(*_u16(a,uint32(L)))
aI= -32768-aH
aJ=(aI-aF)&65535
if uint32(aJ)<=uint32(aG){o=aG
}else{o=aJ
}
if 32767<=uint32(o){aK=32767
}else{aK=o
}
if o!=0{O=aK
}else{O=1
}
aL=14-(base.I32_clz(O)^31)
aM=255
aN=int32(uint32(O<<(uint(aL)%32)<<8+16384)>>15)
b1=int32(*_u16(a,uint32((int32(uint32(aM-aN)>>23)|aN)&aM<<1)+uint32(_consts[94])))
aO=2
*_i32(a,uint32(K+N<<(uint(aO)%32)))=aL<<9+b1
if aH!=0{L=L+aO
aF=aI
N=N+1
continue
}
break
break
}
n=n+24
K=K+44
d=d+1
continue
break
}
b=b+1
I=I+48
J=J+88
continue
break
}
l=l+1
H=H+176
continue
}
break
break
}
P=l1
g=0
Q=l0+1592
R=l1+390
S=l1+1790
T=l1+1470
U=l0
for{if g!=5{aP=3
if uint32(aP)<=uint32(g){aQ=aP
}else{aQ=g
}
c=U
V=l1+930
i=0
W=R
X=S
Y=T
Z=Q
for{if i==G{break
}
p=0
aa=c
for{if p==78{break
}
bP=0
aA=P+p
bQ=bP
aB=bP
for{bR=4
bS=int32(*_u16(a,uint32(aA)))
bT= -32768-bS
bU=(bT-bQ)&65535
if uint32(bU)<=uint32(bR){D=bR
}else{D=bU
}
if 32767<=uint32(D){bV=32767
}else{bV=D
}
if D!=0{aC=bV
}else{aC=1
}
bW=14-(base.I32_clz(aC)^31)
bX=255
bY=int32(uint32(aC<<(uint(bW)%32)<<8+16384)>>15)
ce=int32(*_u16(a,uint32((int32(uint32(bX-bY)>>23)|bY)&bX<<1)+uint32(_consts[94])))
bZ=2
*_i32(a,uint32(aa+aB<<(uint(bZ)%32)))=bW<<9+ce
if bS!=0{aA=aA+bZ
bQ=bT
aB=aB+1
continue
}
break
break
}
p=p+6
aa=aa+8
continue
break
}
q=104
ab=Y
for{if q==152{break
}
bE=0
ax=ab
bF=bE
ay=bE
for{bG=4
bH=int32(*_u16(a,uint32(ax)))
bI= -32768-bH
bJ=(bI-bF)&65535
if uint32(bJ)<=uint32(bG){C=bG
}else{C=bJ
}
if 32767<=uint32(C){bK=32767
}else{bK=C
}
if C!=0{az=bK
}else{az=1
}
bL=14-(base.I32_clz(az)^31)
bM=255
bN=int32(uint32(az<<(uint(bL)%32)<<8+16384)>>15)
cd=int32(*_u16(a,uint32((int32(uint32(bM-bN)>>23)|bN)&bM<<1)+uint32(_consts[94])))
bO=2
*_i32(a,uint32(q+c+ay<<(uint(bO)%32)))=bL<<9+cd
if bH!=0{ax=ax+bO
bF=bI
ay=ay+1
continue
}
break
break
}
q=q+12
ab=ab+8
continue
break
}
r=152
ac=X
for{if r==1496{break
}
bt=0
au=ac
bu=bt
av=bt
for{bv=4
bw=int32(*_u16(a,uint32(au)))
bx= -32768-bw
by=(bx-bu)&65535
if uint32(by)<=uint32(bv){B=bv
}else{B=by
}
if 32767<=uint32(B){bz=32767
}else{bz=B
}
if B!=0{aw=bz
}else{aw=1
}
bA=14-(base.I32_clz(aw)^31)
bB=255
bC=int32(uint32(aw<<(uint(bA)%32)<<8+16384)>>15)
cc=int32(*_u16(a,uint32((int32(uint32(bB-bC)>>23)|bC)&bB<<1)+uint32(_consts[94])))
bD=2
*_i32(a,uint32(r+c+av<<(uint(bD)%32)))=bA<<9+cc
if bw!=0{au=au+bD
bu=bx
av=av+1
continue
}
break
break
}
r=r+32
ac=ac+10
continue
break
}
s=0
for{if s==1344{break
}
e=s+c
*_i32(a,uint32(e+168))=0
br= *_i32(a,uint32(e+160))
bs= *_i32(a,uint32(e+156))
*_i32(a,uint32(e+176))=br-bs
ca= *_i32(a,uint32(e+164))
*_i32(a,uint32(e+180))=ca-br
cb= *_i32(a,uint32(e+152))
*_i32(a,uint32(e+172))=bs-cb+512
s=s+32
continue
break
}
t=1496
ad=W
for{if t==1568{break
}
bg=0
ar=ad
bh=bg
as=bg
for{bi=4
bj=int32(*_u16(a,uint32(ar)))
bk= -32768-bj
bl=(bk-bh)&65535
if uint32(bl)<=uint32(bi){A=bi
}else{A=bl
}
if 32767<=uint32(A){bm=32767
}else{bm=A
}
if A!=0{at=bm
}else{at=1
}
bn=14-(base.I32_clz(at)^31)
bo=255
bp=int32(uint32(at<<(uint(bn)%32)<<8+16384)>>15)
b9=int32(*_u16(a,uint32((int32(uint32(bo-bp)>>23)|bp)&bo<<1)+uint32(_consts[94])))
bq=2
*_i32(a,uint32(t+c+as<<(uint(bq)%32)))=bn<<9+b9
if bj!=0{ar=ar+bq
bh=bk
as=as+1
continue
}
break
break
}
t=t+8
ad=ad+6
continue
break
}
u=1568
ae=V
for{if u==1592{break
}
a5=0
ao=ae
a6=a5
ap=a5
for{a7=4
a8=int32(*_u16(a,uint32(ao)))
a9= -32768-a8
ba=(a9-a6)&65535
if uint32(ba)<=uint32(a7){z=a7
}else{z=ba
}
if 32767<=uint32(z){bb=32767
}else{bb=z
}
if z!=0{aq=bb
}else{aq=1
}
bc=14-(base.I32_clz(aq)^31)
bd=255
be=int32(uint32(aq<<(uint(bc)%32)<<8+16384)>>15)
b8=int32(*_u16(a,uint32((int32(uint32(bd-be)>>23)|be)&bd<<1)+uint32(_consts[94])))
bf=2
*_i32(a,uint32(u+c+ap<<(uint(bf)%32)))=bc<<9+b8
if a8!=0{ao=ao+bf
a6=a9
ap=ap+1
continue
}
break
break
}
u=u+8
ae=ae+6
continue
break
}
aS=l0+g*7552+i*3776+1592
j=0
af=Z
for{if j==21{break
}
ai=0
aj=l1+5990+aQ*420+i*210+j*10
aV=ai
ak=ai
for{aW=4
aX=int32(*_u16(a,uint32(aj)))
aY= -32768-aX
aZ=(aY-aV)&65535
if uint32(aZ)<=uint32(aW){x=aW
}else{x=aZ
}
if 32767<=uint32(x){a0=32767
}else{a0=x
}
if x!=0{al=a0
}else{al=1
}
a1=14-(base.I32_clz(al)^31)
a2=255
a3=int32(uint32(al<<(uint(a1)%32)<<8+16384)>>15)
b5=int32(*_u16(a,uint32((int32(uint32(a2-a3)>>23)|a3)&a2<<1)+uint32(_consts[94])))
a4=2
*_i32(a,uint32(h+ak<<(uint(a4)%32)))=a1<<9+b5
if aX!=0{aj=aj+a4
aV=aY
ak=ak+1
continue
}
break
break
}
b6= *_i32(a,uint32(h)+12)
y=ai
am=af
an=0
for{if base.B2i32(11<uint32(an))==0{k=0
for{if base.B2i32(k==12)==0{b7= *_i32(a,uint32(k+h))
*_i32(a,uint32(k+am))=b7+y
k=k+4
continue
}
break
break
}
y=y+b6
am=am+12
an=an+3
continue
}
break
break
}
*_i32(a,uint32(aS+j*104)+48)=y
j=j+1
af=af+104
continue
break
}
ag=c
v=0
for{if v==21{break
}
aU=aS+v*104
b2= *_i32(a,uint32(aU))
*_i32(a,uint32(aU)+52)=b2
w=0
for{if w==48{break
}
ah=w+ag
b3= *_i32(a,uint32(ah+1596))
b4= *_i32(a,uint32(ah+1592))
*_i32(a,uint32(ah+1648))=b3-b4
w=w+4
continue
break
}
ag=ag+104
v=v+1
continue
break
}
aT=3776
c=c+aT
V=V+18
i=i+1
W=W+54
X=X+420
Y=Y+32
Z=Z+aT
continue
break
}
aR=7552
P=P+78
g=g+1
Q=Q+aR
R=R+108
S=S+840
T=T- -64
U=U+aR
continue
}
break
break
}
m.G0=h+16
return
}
func Fn29676(m*base.Module,l0 int32){a:=m.M
var ac,bk,b,f,n,D,bl,ad,bm,bn,bo,E,ae,bp,t,F int32
var af,bq,ag,br,bs,bt,bu,bv,bw,bx,by,ah,bz,o,ai,bA int32
var bB,bC,bD,bE,bF,aj,bG,bH,bI,bJ,bK,G,bL,H,bM,ak int32
var bN,al,bO,bP,bQ,am,bR,bS,bT,an,bU,bV,ao,bW,bX,bY int32
var bZ,b0,b1,b2,I,b3,J,b4,ap,b5,aq,b6,b7,b8,ar,b9 int32
var ca,cb,as,cc,at,au,cd,ce,cf,cg,ch,c,g,av,h,ci int32
var K,aw,ax,ay,u,az,aA,L,v,p,aB,cj,aC,ck,aD,N int32
var O,P,cl,aE,cm,cn,w,q,co,k,l,cp,Q,d,e,aF int32
var aG,R,cq,S,aH,aI,T,aJ,cr,cs,ct int32
var aK,aL,aM,aN,aO,aP,U,aQ,i,x,aR,y,V,aS,aT,aU int64
var W,X,z,aV,aW,r,aX,aY,aZ,a0,a1,a2,a3,a4,Y,a5 int64
var j,A,a6,B,Z,a7,a8,a9,aa,ab,C,ba,bb,s,bc,bd int64
var cu,be,bf,bg,cv,bh,bi,bj float64
_,_,_=bx,bE,ck
ac=0
bk=m.G0
b=bk-32
m.G0=b
f=8
*_u8(a,uint32(l0)+uint32(_consts[133]))=uint8(f)
*_u16(a,uint32(b)+21)=uint16(ac)
*_u8(a,uint32(b)+20)=uint8(f)
*_u8(a,uint32(b)+23)=uint8(ac)
n= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(b)+12)=n
D= *_i32(a,uint32(l0)+uint32(_consts[105]))
*_i32(a,uint32(b)+16)=D
bl= *_i32(a,uint32(l0)+uint32(_consts[118]))
switch bl{case 0:goto o
case 1:d=f
e=n
goto a
default:}
e:bp=int32(*_u8(a,uint32(l0)+uint32(_consts[119])))
if bp==1{d=f
e=n
goto a
}
t=b+16
F= *_i32(a,uint32(l0)+uint32(_consts[134]))
if F==0{goto h
}
af= *_i32(a,uint32(l0)+uint32(_consts[135]))
if af==0{goto h
}
*_i64(a,uint32(l0)+uint32(_consts[134]))=0
*_i32(a,uint32(b)+16)=af
*_i32(a,uint32(b)+12)=F
bq= *_i32(a,uint32(l0)+uint32(_consts[136]))
if bq!=0{goto i
}
d=f
e=F
a: *_i32(a,uint32(b)+28)=e
*_u8(a,uint32(l0)+uint32(_consts[133]))=uint8(d)
aF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+uint32(_consts[137]))=aF
*_i32(a,uint32(l0)+uint32(_consts[138]))=e
*_i32(a,uint32(b)+24)=aF
aG=b+28
R=d&255
if R!=8{goto p
}
q:cr= *_i32(a,uint32(b)+28)
cs= *_i32(a,uint32(b)+24)
Fn29069(m,l0,cr,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto c
}
m.G0=b+32
return
o:ad= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(ad)+uint32(_consts[120]))
if bm!=0{goto r
}
s:bo= *_i32(a,uint32(ad)+uint32(_consts[102]))
if bo==0{goto e
}
E= *_i32(a,uint32(l0)+uint32(_consts[139]))
ae= *_i32(a,uint32(l0)+uint32(_consts[140]))
if base.B2i32(n==E)&base.B2i32(ae==D)!=0{goto e
}
*_i32(a,uint32(b)+16)=ae
*_i32(a,uint32(b)+12)=E
d=f
e=E
goto a
r:bn=int32(*_u8(a,uint32(l0)+uint32(_consts[121])))
if bn!=1{goto e
}
goto s
b:g= *_i32(a,uint32(b)+12)
*_u8(a,uint32(b)+20)=uint8(c)
av=g<<3
h= *_i32(a,uint32(l0)+uint32(_consts[106]))
ci=base.I32_div_s(h*(c&255),int32(2))
if ci<=av{d=c
e=g
goto a
}
K= *_i32(a,uint32(l0)+uint32(_consts[141]))
aw=3
ax=1
ay=base.I32_div_s(h<<(uint(aw)%32)+g>>(uint(ax)%32),g)
u= *_i32(a,uint32(l0)+uint32(_consts[105]))
az= *_i32(a,uint32(b)+16)
aA=base.I32_div_s(u<<(uint(aw)%32)+az>>(uint(ax)%32),az)
if aA<ay{goto t
}
L=aA
u:v=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
if v==2{goto j
}
if K!=2{goto j
}
p=base.I32_div_s(int32(128),L)
*_u8(a,uint32(b)+20)=uint8(p)
aB=p&255
cj=base.I32_div_s(aB*h,int32(2))
if uint32(aB)<9{d=p
e=g
goto a
}
if cj<=av{d=p
e=g
goto a
}
aC=p-1
*_u8(a,uint32(b)+20)=uint8(aC)
d=aC
e=g
goto a
i:bC= *_i32(a,uint32(l0)+uint32(_consts[141]))
switch bC-1{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
default:c=f
goto b
}
h:ag=8
br= *_i32(a,uint32(l0)+uint32(_consts[143]))
bs=int32(*_u8(a,uint32(br)+58))
if bs!=0{o=ag
goto d
}
bt=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
switch bt-1{case 0:goto z
case 1:goto A
default:o=ag
}
d: *_i32(a,uint32(b)+16)=D
*_i32(a,uint32(b)+12)=n
ai=o&255
Fn26170(m,b+12,ai)
a=m.M
Fn26170(m,t,ai)
a=m.M
bA= *_i32(a,uint32(l0)+uint32(_consts[118]))
if bA==1{c=f
goto b
}
bB=int32(*_u8(a,uint32(l0)+uint32(_consts[119])))
if bB==1{c=f
goto b
}
goto i
A:bx=27924220
by= *(*int32)(unsafe.Add(a,_consts[144]))
ah=by*1103515245+12345
*(*int32)(unsafe.Add(a,_consts[144]))=ah
bz=base.I32_rem_u_s(int32(uint32(ah)>>16)&32767,int32(9))
o=bz+8
goto d
z:bu=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if bu!=0{bw=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
o=bw
goto d
}
bv=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
o=bv
goto d
k:ch=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
c=ch
goto b
B:cf=Fn29677(m,l0,as)
a=m.M
cg=m.ExcPending
if cg!=0{goto c
}
c=cf
goto b
l:ce=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
c=ce
goto b
y:bZ=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if bZ!=0{c=f
goto b
}
b0= *_i32(a,uint32(l0)+uint32(_consts[103]))
switch b0{case 0,2:goto C
default:}
D:b9= *_i32(a,uint32(l0)+uint32(_consts[106]))
ca= *_i32(a,uint32(l0)+uint32(_consts[105]))
cb=int32(*_u8(a,uint32(l0)+uint32(_consts[95])))
as=Fn29495(m,l0,b9,ca,cb,b+28,b+24)
a=m.M
cc=m.ExcPending
if cc!=0{goto c
}
at=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if at==2{goto E
}
au=0
F:if as<=au{c=f
goto b
}
if at!=0{goto B
}
cd=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if cd==0{goto k
}
goto l
x:bH=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
if bH!=0{c=f
goto b
}
bI= *_i32(a,uint32(l0)+uint32(_consts[103]))
switch bI{case 0,2:goto G
default:}
H:bR= *_i32(a,uint32(l0)+uint32(_consts[106]))
bS= *_i32(a,uint32(l0)+uint32(_consts[105]))
bT=int32(*_u8(a,uint32(l0)+uint32(_consts[95])))
an=Fn29495(m,l0,bR,bS,bT,b+28,b+24)
a=m.M
bU=m.ExcPending
if bU!=0{goto c
}
bV=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if bV&253!=0{goto I
}
ao=260036
J:bW= *_i32(a,uint32(l0+ao))
if an<=bW{c=f
goto b
}
bX=Fn29677(m,l0,an)
a=m.M
bY=m.ExcPending
if bY!=0{goto c
}
c=bX
goto b
w:bE=27924224
bF= *(*int32)(unsafe.Add(a,_consts[151]))
aj=bF*1103515245+12345
*(*int32)(unsafe.Add(a,_consts[151]))=aj
bG=base.I32_rem_u_s(int32(uint32(aj)>>16)&32767,int32(9))
c=bG+8
goto b
v:bD=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if bD!=0{goto l
}
goto k
G:bJ= *_i32(a,uint32(l0)+uint32(_consts[106]))
bK= *_i32(a,uint32(l0)+uint32(_consts[105]))
G= *_i32(a,uint32(l0)+uint32(_consts[152]))
bL= *_i32(a,uint32(l0)+uint32(_consts[103]))
switch bL{case 0,2:goto K
default:am=G
}
L:Fn29505(m,l0,am,bJ,bK)
a=m.M
goto H
K:aK=base.I64_extend_i32_s(G)
H= *_i32(a,uint32(l0))
bM= *_i32(a,uint32(H)+uint32(_consts[153]))
ak= *_i32(a,uint32(bM)+12)
if ak!=0{goto M
}
be=float64(0)
N:bN= *_i32(a,uint32(l0)+uint32(_consts[154]))
bf=base.F64_sub(be,base.F64_convert_i32_u(bN))
if base.F64_ge(bf,float64(16))!=0{goto O
}
bg=bf
P:al=base.I32_trunc_sat_f64_s(bg)
if 0<al{goto Q
}
i=aK
R:bP=Fn29501(m,l0)
a=m.M
if bP!=0{r=i
goto f
}
x= *_i64(a,uint32(H)+uint32(_consts[155]))
if x==0{r=i
goto f
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[101]))
if bQ!=0{r=i
goto f
}
*_i32(a,uint32(l0)+uint32(_consts[156]))=1
aR=int64(*_i32(a,uint32(l0)+uint32(_consts[157])))
if aR<i{goto S
}
y=aR
T:if x<y{goto U
}
V=y
V:aS=8
aT=base.I64_div_s(y,aS)
aU=base.I64_div_s(x,aS)
if aU<aT{goto W
}
W=aU
X:if V<W{goto Y
}
X=W
Z:if 2147483647<=X{goto aa
}
z=X
ab: *_u32(a,uint32(l0)+uint32(_consts[158]))=uint32(z)
aV=0
if aV<z{goto ac
}
aW=aV
ad:r=aW+i
f:aX=2147483647
if aX<=r{goto ae
}
aY=r
af:am=base.I32_wrap_i64(aY)
goto L
M:cu= *_f64(a,uint32(ak)+184)
be=cu
goto N
O:bg=float64(16)
goto P
Q:aL= *_i64(a,uint32(H)+uint32(_consts[159]))
aM=base.I64_div_s(aL,base.I64_extend_i32_u(al))
aN=aM>>63
aO=aM^aN-aN
bO=base.I32_div_s(G,int32(2))
aP=base.I64_extend_i32_s(bO)
if aO<aP{goto ag
}
U=aP
ah:if aL<0{goto ai
}
aQ=U
aj:i=aQ+aK
goto R
ag:U=aO
goto ah
ai:aQ=0-U
goto aj
S:y=i
goto T
U:V=x
goto V
W:W=aT
goto X
Y:X=V
goto Z
aa:z=2147483647
goto ab
ac:aW=z
goto ad
ae:aY=aX
goto af
c:return
I:ao=260032
goto J
C:b1= *_i32(a,uint32(l0)+uint32(_consts[106]))
b2= *_i32(a,uint32(l0)+uint32(_consts[105]))
I= *_i32(a,uint32(l0)+uint32(_consts[152]))
b3= *_i32(a,uint32(l0)+uint32(_consts[103]))
switch b3{case 0,2:goto ak
default:ar=I
}
al:Fn29505(m,l0,ar,b1,b2)
a=m.M
goto D
ak:aZ=base.I64_extend_i32_s(I)
J= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(J)+uint32(_consts[153]))
ap= *_i32(a,uint32(b4)+12)
if ap!=0{goto am
}
bh=float64(0)
an:b5= *_i32(a,uint32(l0)+uint32(_consts[154]))
bi=base.F64_sub(bh,base.F64_convert_i32_u(b5))
if base.F64_ge(bi,float64(16))!=0{goto ao
}
bj=bi
ap:aq=base.I32_trunc_sat_f64_s(bj)
if 0<aq{goto aq
}
j=aZ
ar:b7=Fn29501(m,l0)
a=m.M
if b7!=0{s=j
goto g
}
A= *_i64(a,uint32(J)+uint32(_consts[155]))
if A==0{s=j
goto g
}
b8= *_i32(a,uint32(l0)+uint32(_consts[101]))
if b8!=0{s=j
goto g
}
*_i32(a,uint32(l0)+uint32(_consts[156]))=1
a6=int64(*_i32(a,uint32(l0)+uint32(_consts[157])))
if a6<j{goto as
}
B=a6
at:if A<B{goto au
}
Z=B
av:a7=8
a8=base.I64_div_s(B,a7)
a9=base.I64_div_s(A,a7)
if a9<a8{goto aw
}
aa=a9
ax:if Z<aa{goto ay
}
ab=aa
az:if 2147483647<=ab{goto aA
}
C=ab
aB: *_u32(a,uint32(l0)+uint32(_consts[158]))=uint32(C)
ba=0
if ba<C{goto aC
}
bb=ba
aD:s=bb+j
g:bc=2147483647
if bc<=s{goto aE
}
bd=s
aF:ar=base.I32_wrap_i64(bd)
goto al
am:cv= *_f64(a,uint32(ap)+184)
bh=cv
goto an
ao:bj=float64(16)
goto ap
aq:a0= *_i64(a,uint32(J)+uint32(_consts[159]))
a1=base.I64_div_s(a0,base.I64_extend_i32_u(aq))
a2=a1>>63
a3=a1^a2-a2
b6=base.I32_div_s(I,int32(2))
a4=base.I64_extend_i32_s(b6)
if a3<a4{goto aG
}
Y=a4
aH:if a0<0{goto aI
}
a5=Y
aJ:j=a5+aZ
goto ar
aG:Y=a3
goto aH
aI:a5=0-Y
goto aJ
as:B=j
goto at
au:Z=A
goto av
aw:aa=a8
goto ax
ay:ab=Z
goto az
aA:C=2147483647
goto aB
aC:bb=C
goto aD
aE:bd=bc
goto aF
E:au=128
goto F
t:L=ay
goto u
j:ck=base.B2i32(v&255!=2)
if v&255!=2{goto m
}
if K==2{goto m
}
*_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=h
aD=c&255
N=base.I32_div_u_s(int32(128),aD)
Fn26170(m,b+12,N)
a=m.M
Fn26170(m,t,N)
a=m.M
O= *_i32(a,uint32(b)+12)
P=int32(*_u8(a,uint32(b)+20))
cl=base.I32_div_s(h*P,int32(2))
if 14<uint32(aD){d=P
e=O
goto a
}
if cl<=O<<3{d=P
e=O
goto a
}
*_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=h
aE=N-1
Fn26170(m,b+12,aE)
a=m.M
Fn26170(m,t,aE)
a=m.M
cm=int32(*_u8(a,uint32(b)+20))
cn= *_i32(a,uint32(b)+12)
d=cm
e=cn
goto a
m:if v&255!=2{d=c
e=g
goto a
}
if K!=2{d=c
e=g
goto a
}
w=c
q=L
n:if w&255<q{goto aK
}
co=w-1
*_u8(a,uint32(b)+20)=uint8(co)
k=q
aL: *_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=h
Fn26170(m,b+12,k)
a=m.M
Fn26170(m,t,k)
a=m.M
l=int32(*_u8(a,uint32(b)+20))
cp=base.I32_div_s(h*l,int32(2))
Q= *_i32(a,uint32(b)+12)
if cp<=Q<<3{d=l
e=Q
goto a
}
if 8<k{w=l
q=k
goto n
}
if 8<uint32(l){w=l
q=k
goto n
}
d=l
e=Q
goto a
aK:k=q-1
goto aL
p:cq=base.I32_div_s(R,int32(2))
S= *_i32(a,uint32(aG))
aH=base.I32_div_s(cq+S<<3,R)
aI=16
if aI<=S{goto aM
}
T=S
aN:if T<aH{goto aO
}
aJ=T
aP: *_i32(a,uint32(aG))=aJ
goto q
aM:T=aI
goto aN
aO:aJ=aH
goto aP
}
func Fn30624(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aV,p,aW,aX,b,q,H,f,d,I,J,r,aY,aZ,a0,a1 int32
var a2,a3,a4,h,o,K,a5,w,a6,L,a7,a8,N,O,P,Q int32
var a9,x,ba,R,bb,S,T,U,t,V,W,bc,y,X,bd,be int32
var z,Y,Z,bf,bg,A,aa,bh,bi,B,ab,ac,ad,ae,i,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,g,C,D int32
var bj,c,e,u,at,s,bk,bl,bm,bn,bo,bp,j,n,au,av int32
var aw,ax,ay,az,aA,v,aB,E,aC,F,aD,G,aE,aF,aG,aH int32
var k,l,bq,br,aI,aJ,aK,aL,aM,aN,bs,bt,aO,aP,bu,bv int32
var aQ,aR,bw,bx,aS,aT,aU int32
aV=m.G0
p=aV-256
m.G0=p
aW= *_i32(a,uint32(l0)+324)
aX= *_i32(a,uint32(l1)+80)
b=l2
q=0
H=9
c:f=q+aX
d=q+p
I=int32(*_i16(a,uint32(b+16)))
J=int32(*_u16(a,uint32(b+32)))
if(I|J)&65535!=0{o=J
goto a
}
r=0
aY=int32(*_u16(a,uint32(b+48)))
if aY!=0{o=r
goto a
}
aZ=int32(*_u16(a,uint32(b- -64)))
if aZ!=0{o=r
goto a
}
a0=int32(*_u16(a,uint32(b+80)))
if a0!=0{o=r
goto a
}
a1=int32(*_u16(a,uint32(b+96)))
if a1!=0{o=r
goto a
}
a2=int32(*_u16(a,uint32(b+112)))
if a2!=0{o=r
goto a
}
a3=int32(*_i16(a,uint32(b)))
a4= *_i32(a,uint32(f))
h=a3*a4<<2
*_i32(a,uint32(d))=h
*_i32(a,uint32(d+192))=h
*_i32(a,uint32(d+160))=h
*_i32(a,uint32(d+128))=h
*_i32(a,uint32(d+96))=h
*_i32(a,uint32(d- -64))=h
*_i32(a,uint32(d+32))=h
ap=h
aq=224
d: *_i32(a,uint32(p+(aq+q)))=ap
ar=1
as=H-ar
if uint32(ar)<uint32(as){b=b+2
q=q+4
H=as
goto c
}
g=aW+128
C=l3
D=0
e:bj= *_i32(a,uint32(C))
c=bj+l4
e=D+p
u= *_i32(a,uint32(e+4))
at= *_i32(a,uint32(e+8))
if u|at!=0{n=at
goto b
}
s=0
bk= *_i32(a,uint32(e+12))
if bk!=0{n=s
goto b
}
bl= *_i32(a,uint32(e+16))
if bl!=0{n=s
goto b
}
bm= *_i32(a,uint32(e+20))
if bm!=0{n=s
goto b
}
bn= *_i32(a,uint32(e+24))
if bn!=0{n=s
goto b
}
bo= *_i32(a,uint32(e+28))
if bo!=0{n=s
goto b
}
bp= *_i32(a,uint32(e))
j=int32(*_u8(a,uint32(g+int32(uint32(bp+16)>>5)&1023)))
*_u8(a,uint32(c)+6)=uint8(j)
*_u8(a,uint32(c)+5)=uint8(j)
*_u8(a,uint32(c)+4)=uint8(j)
*_u8(a,uint32(c)+3)=uint8(j)
*_u8(a,uint32(c)+2)=uint8(j)
*_u8(a,uint32(c)+1)=uint8(j)
*_u8(a,uint32(c))=uint8(j)
aS=j
aT=7
f: *_u8(a,uint32(c+aT))=uint8(aS)
aU=D+32
if aU!=256{C=C+4
D=aU
goto e
}
m.G0=p+256
return
a:K=128
a5= *_i32(a,uint32(f+K))
w= -64
a6=int32(*_i16(a,uint32(b-w)))
L=a5*a6
a7= *_i32(a,uint32(f))
a8=int32(*_i16(a,uint32(b)))
N=a7*a8
O=13
P=(L+N)<<(uint(O)%32)
Q=192
a9= *_i32(a,uint32(f+Q))
x=96
ba=int32(*_i16(a,uint32(b+x)))
R=a9*ba
bb= *_i32(a,uint32(f-w))
S=bb*base.I32_extend16_s(o)
T=(R+S)*4433
U=T+S*6270
t=1024
V=P+U+t
W=32
bc= *_i32(a,uint32(f+W))
y=bc*I
X=224
bd= *_i32(a,uint32(f+X))
be=int32(*_i16(a,uint32(b+112)))
z=bd*be
Y=(y+z)* -7373
Z=160
bf= *_i32(a,uint32(f+Z))
bg=int32(*_i16(a,uint32(b+80)))
A=bf*bg
aa=y+A
bh= *_i32(a,uint32(f+x))
bi=int32(*_i16(a,uint32(b+48)))
B=bh*bi
ab=B+z
ac=(aa+ab)*9633
ad=ac+aa*-3196
ae=Y+y*12299+ad
i=11
*_i32(a,uint32(d))=(V+ae)>>(uint(i)%32)
*_i32(a,uint32(d+X))=(V-ae)>>(uint(i)%32)
af=(N-L)<<(uint(O)%32)
ag=T+R*-15137
ah=af+ag+t
ai=(B+A)* -20995
aj=ac+ab*-16069
ak=ai+B*25172+aj
*_i32(a,uint32(d+Q))=(ah-ak)>>(uint(i)%32)
*_i32(a,uint32(d+W))=(ah+ak)>>(uint(i)%32)
al=af-ag+t
am=ai+A*16819+ad
*_i32(a,uint32(d+Z))=(al-am)>>(uint(i)%32)
*_i32(a,uint32(d-w))=(am+al)>>(uint(i)%32)
an=P-U+t
ao=Y+z*2446+aj
*_i32(a,uint32(d+x))=(an+ao)>>(uint(i)%32)
ap=(an-ao)>>(uint(i)%32)
aq=K
goto d
b:au= *_i32(a,uint32(e+16))
av= *_i32(a,uint32(e))
aw=13
ax=(au+av)<<(uint(aw)%32)
ay= *_i32(a,uint32(e+24))
az=(ay+n)*4433
aA=az+n*6270
v=131072
aB=ax+aA+v
E= *_i32(a,uint32(e+28))
aC=(E+u)* -7373
F= *_i32(a,uint32(e+12))
aD=F+E
G= *_i32(a,uint32(e+20))
aE=G+u
aF=(aD+aE)*9633
aG=aF+aE*-3196
aH=aC+u*12299+aG
k=18
l=1023
bq=int32(*_u8(a,uint32(g+int32(uint32(aB+aH)>>(uint(k)%32))&l)))
*_u8(a,uint32(c))=uint8(bq)
br=int32(*_u8(a,uint32(g+int32(uint32(aB-aH)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+7)=uint8(br)
aI=(av-au)<<(uint(aw)%32)
aJ=az+ay*-15137
aK=aI+aJ+v
aL=(G+F)* -20995
aM=aF+aD*-16069
aN=aL+F*25172+aM
bs=int32(*_u8(a,uint32(g+int32(uint32(aK+aN)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+1)=uint8(bs)
bt=int32(*_u8(a,uint32(g+int32(uint32(aK-aN)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+6)=uint8(bt)
aO=aI-aJ+v
aP=aL+G*16819+aG
bu=int32(*_u8(a,uint32(g+int32(uint32(aO+aP)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+2)=uint8(bu)
bv=int32(*_u8(a,uint32(g+int32(uint32(aO-aP)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+5)=uint8(bv)
aQ=ax-aA+v
aR=aC+E*2446+aM
bw=int32(*_u8(a,uint32(g+int32(uint32(aQ+aR)>>(uint(k)%32))&l)))
*_u8(a,uint32(c)+3)=uint8(bw)
bx=int32(*_u8(a,uint32(g+int32(uint32(aQ-aR)>>(uint(k)%32))&l)))
aS=bx
aT=4
goto f
}
func Fn30645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aV,o,aW,aX,aY,aZ,H,j,c,a0,h,p,d,k,I,a1 int32
var x,a2,J,K,L,y,a3,q,a4,z,N,O,a5,a6,P,a7 int32
var a8,r,Q,R,a9,ba,A,S,bb,bc,s,T,bd,be,l,U int32
var bf,bg,t,V,B,W,X,e,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,i,C,bh,f,D int32
var ar,as,u,v,at,n,E,au,av,aw,F,ax,G,ay,bi,w int32
var b,bj,az,aA,aB,g,bk,bl,aC,aD,aE,aF,aG,aH,bm,bn int32
var aI,aJ,aK,aL,aM,aN,bo,bp,aO,aP,bq,br,aQ,aR,bs,bt int32
var aS,aT,bu,bv,aU int32
aV=m.G0
o=aV-384
m.G0=o
aW= *_i32(a,uint32(l0)+324)
aX= *_i32(a,uint32(l0)+420)
aY= *_i32(a,uint32(aX)+124)
if aY==8{aZ= *_i32(a,uint32(l0)+212)
if aZ==12{H=16
}else{H=1
}
j=H
}else{j=1
}
c=aW+4096
a0= *_i32(a,uint32(l1)+80)
h=l2
p=0
for{d=p+o
k=p+a0
I=192
a1= *_i32(a,uint32(k+I))
x=96
a2=int32(*_i16(a,uint32(h+x)))
J=a1*(j*a2)
K=13
L=J<<(uint(K)%32)
y= -64
a3= *_i32(a,uint32(k-y))
q=32
a4=int32(*_i16(a,uint32(h+q)))
z=a3*(j*a4)
N=L+z*11190
O=128
a5= *_i32(a,uint32(k+O))
a6=int32(*_i16(a,uint32(h-y)))
P=a5*(j*10033*a6)
a7= *_i32(a,uint32(k))
a8=int32(*_i16(a,uint32(h)))
r=a7*(j<<13*a8)|2048
Q=P+r
R=N+Q
a9= *_i32(a,uint32(k+x))
ba=int32(*_i16(a,uint32(h+48)))
A=a9*(j*ba)
S=A*10703
bb= *_i32(a,uint32(k+q))
bc=int32(*_i16(a,uint32(h+16)))
s=bb*(j*bc)
T=224
bd= *_i32(a,uint32(k+T))
be=int32(*_i16(a,uint32(h+112)))
l=bd*(j*be)
U=160
bf= *_i32(a,uint32(k+U))
bg=int32(*_i16(a,uint32(h+80)))
t=bf*(j*bg)
V=t+s
B=(l+V)*7053
W=B+V*2139
X=S+s*2295+W
e=12
*_i32(a,uint32(d+352))=(R-X)>>(uint(e)%32)
*_i32(a,uint32(d))=(R+X)>>(uint(e)%32)
Y=(z-J)<<(uint(K)%32)
Z=Y+r
aa=s-l
ab=A-t
ac=(aa+ab)*4433
ad=ac+aa*6270
*_i32(a,uint32(d+320))=(Z-ad)>>(uint(e)%32)
*_i32(a,uint32(d+q))=(Z+ad)>>(uint(e)%32)
ae=A* -4433
af=(t+l)* -8565
ag=ae+t*-12112+af+W
ah=z*2998-L
ai=r-P
aj=ah+ai
*_i32(a,uint32(d-y))=(ag+aj)>>(uint(e)%32)
*_i32(a,uint32(d+288))=(aj-ag)>>(uint(e)%32)
ak=l*12998-S+B+af
al=ai-ah
*_i32(a,uint32(d+x))=(ak+al)>>(uint(e)%32)
*_i32(a,uint32(d+256))=(al-ak)>>(uint(e)%32)
am=ac+ab*-15137
an=r-Y
*_i32(a,uint32(d+O))=(am+an)>>(uint(e)%32)
*_i32(a,uint32(d+T))=(an-am)>>(uint(e)%32)
ao=ae+s*-5540+l*-16244+B
ap=Q-N
*_i32(a,uint32(d+U))=(ao+ap)>>(uint(e)%32)
*_i32(a,uint32(d+I))=(ap-ao)>>(uint(e)%32)
aq=p+4
if aq!=q{h=h+2
p=aq
continue
}
break
break
}
i=o
C=0
for{bh= *_i32(a,uint32(l3+C))
f=bh+l4<<1
D= *_i32(a,uint32(i+12))
ar=D*10703
as=4
u= *_i32(a,uint32(i+as))
v= *_i32(a,uint32(i+20))
at=v+u
n= *_i32(a,uint32(i+28))
E=(at+n)*7053
au=E+at*2139
av=ar+u*2295+au
aw= *_i32(a,uint32(i+24))
F=13
ax=aw<<(uint(F)%32)
G= *_i32(a,uint32(i+8))
ay=ax+G*11190
bi= *_i32(a,uint32(i))
w=bi<<(uint(F)%32)+65536
b=16
bj= *_i32(a,uint32(i+b))
az=bj*10033
aA=w+az
aB=ay+aA
g=32766
bk=int32(*_u16(a,uint32(c+int32(uint32(av+aB)>>(uint(b)%32))&g)))
*_u16(a,uint32(f))=uint16(bk)
bl=int32(*_u16(a,uint32(c+int32(uint32(aB-av)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+22)=uint16(bl)
aC=u-n
aD=D-v
aE=(aC+aD)*4433
aF=aE+aC*6270
aG=(G-aw)<<(uint(F)%32)
aH=aG+w
bm=int32(*_u16(a,uint32(c+int32(uint32(aF+aH)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+2)=uint16(bm)
bn=int32(*_u16(a,uint32(c+int32(uint32(aH-aF)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+20)=uint16(bn)
aI=D* -4433
aJ=(n+v)* -8565
aK=aI+v*-12112+aJ+au
aL=G*2998-ax
aM=w-az
aN=aL+aM
bo=int32(*_u16(a,uint32(c+int32(uint32(aK+aN)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+4)=uint16(bo)
bp=int32(*_u16(a,uint32(c+int32(uint32(aN-aK)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+18)=uint16(bp)
aO=n*12998-ar+E+aJ
aP=aM-aL
bq=int32(*_u16(a,uint32(c+int32(uint32(aO+aP)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+6)=uint16(bq)
br=int32(*_u16(a,uint32(c+int32(uint32(aP-aO)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+16)=uint16(br)
aQ=aE+aD*-15137
aR=w-aG
bs=int32(*_u16(a,uint32(c+int32(uint32(aQ+aR)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+8)=uint16(bs)
bt=int32(*_u16(a,uint32(c+int32(uint32(aR-aQ)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+14)=uint16(bt)
aS=aI+u*-5540+n*-16244+E
aT=aA-ay
bu=int32(*_u16(a,uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+10)=uint16(bu)
bv=int32(*_u16(a,uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+12)=uint16(bv)
aU=C+as
if aU!=48{i=i+32
C=aU
continue
}
break
break
}
m.G0=o+384
return
}
func Fn30920(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,aH,b,e,h,aI,J,aJ,i,aK,aL,aM,aN,aO,aP,f int32
var aQ,aR,K,d,aS,aT,L,aU,N,q,O,r,x,P,Q,j int32
var R,y,S,z,T,U,A,V,aV,W,aW,s,aX,aY,o,aZ int32
var a0,a1,a2,X,Y,a3,a4,a5,Z,a6,a7,B,C,aa,ab,ac int32
var a8,a9,ba,ad,k,p,ae,t,af,ag,ah,bb,l,ai,bc,aj int32
var ak,D,E,al,F,am,an,ao,ap,aq,ar,as,bd,at,be,bf int32
var bg,u,bh,bi,au,bj,G,bk,bl,av,bm,bn,n,bo,bp,H int32
var bq,g,aw,br,bs,bt,ax,ay,bu,bv,bw,bx,v,I,az,by int32
var bz,aA,bA,bB,aB,bC,bD,aC,aD,aE,bE,bF,aF,bG,aG,bH int32
var c,bI,bJ int32
w=0
aH=m.G0
b=aH-16
m.G0=b
e= *_i32(a,uint32(l0)+104)
h= *_i32(a,uint32(e)+28)
aI= *_i32(a,uint32(l0)+784)
J=Fn30803(m,e,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*_i32(a,uint32(b)+12)=J
i=0
if J!=0{c=i
goto a
}
aK=Fn30802(m,e,b+12)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
aM= *_i32(a,uint32(b)+12)
if aM!=0{c=i
goto a
}
if aK!=1{goto c
}
aN=Fn30806(m,e,b+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP= *_i32(a,uint32(b)+12)
if aP!=0{c=i
goto a
}
f=Fn30802(m,e,b+12)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(b)+12)
if aR!=0{c=i
goto a
}
if f==0{goto d
}
K=0
d=Fn30786(m,h,4,K,f,K,b+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *_i32(a,uint32(b)+12)
if aT!=0{c=d
goto a
}
L=Fn30819(m,e,f<<2)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(b)+12)=L
if L!=0{c=d
goto a
}
N= *_i32(a,uint32(e)+32)
if f!=1{goto e
}
T=N
U=w
f:A= *_i32(a,uint32(T))
V=8
*_i32(a,uint32(d+U<<2))=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(A,V)
g:Fn30821(m,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
W=Fn30803(m,e,l1+aN)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i32(a,uint32(b)+12)=W
if W!=0{c=d
goto a
}
s=Fn30802(m,e,b+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(b)+12)
if aY!=0{c=d
goto a
}
o=Fn30802(m,e,b+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
a0= *_i32(a,uint32(b)+12)
if a0!=0{c=d
goto a
}
a1= *_i32(a,uint32(aI)+12)
a2= *_i32(a,uint32(a1))
if s!=a2{goto h
}
*_u16(a,uint32(l2)+8)=uint16(s)
X=base.I32_extend16_s(o)
if X<0{goto i
}
Y=0
a3=Fn30732(m,h,4,Y,o,Y,b+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
*_i32(a,uint32(l2)+16)=a3
a5= *_i32(a,uint32(b)+12)
if a5!=0{c=d
goto a
}
*_i32(a,uint32(l2)+12)=o
Z=Fn30819(m,e,s*o*6)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
*_i32(a,uint32(b)+12)=Z
if Z!=0{goto j
}
if X!=0{goto k
}
l:Fn30821(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
at=0
be=Fn30732(m,h,20,at,f,at,b+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
*_i32(a,uint32(l2)+4)=be
bg= *_i32(a,uint32(b)+12)
if bg!=0{c=d
goto a
}
*_i32(a,uint32(l2))=f
u=0
m:bh= *_i32(a,uint32(l2)+4)
bi= *_i32(a,uint32(d+u<<2))
au=Fn30803(m,e,bi+l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
*_i32(a,uint32(b)+12)=au
if au!=0{c=d
goto a
}
G=Fn30802(m,e,b+12)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
bl= *_i32(a,uint32(b)+12)
if bl!=0{c=d
goto a
}
av=Fn30802(m,e,b+12)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(b)+12)
if bn!=0{c=d
goto a
}
n=Fn30802(m,e,b+12)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
bp= *_i32(a,uint32(b)+12)
if bp!=0{c=d
goto a
}
H=av&32767
if uint32(n)<uint32(H){goto n
}
bq= *_i32(a,uint32(l2)+12)
if uint32(bq)<uint32(n){goto o
}
g=bh+u*20
aw=0
br=Fn30732(m,h,4,aw,n,aw,b+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
*_i32(a,uint32(g)+8)=br
bt= *_i32(a,uint32(b)+12)
if bt!=0{c=d
goto a
}
ax=int32(uint32(av)>>15)
*_u8(a,uint32(g)+18)=uint8(ax)
*_u16(a,uint32(g)+16)=uint16(H)
*_i32(a,uint32(g)+4)=n
ay=Fn30819(m,e,n<<1)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
*_i32(a,uint32(b)+12)=ay
if ay!=0{goto p
}
bv= *_i32(a,uint32(g)+4)
if bv!=0{goto q
}
r:Fn30821(m,e)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
aC=(n+H)<<(uint(ax)%32)
aD=0
aE=Fn30786(m,h,aC,aD,G,aD,b+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
*_i32(a,uint32(g)+12)=aE
bF= *_i32(a,uint32(b)+12)
if bF!=0{c=d
goto a
}
aF=Fn30801(m,e,aE,aC*G)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
*_i32(a,uint32(b)+12)=aF
if aF!=0{goto s
}
*_i32(a,uint32(g))=G
aG=u+1
if aG!=f{u=aG
goto m
}
c=d
a:Fn30730(m,h,c)
a=m.M
bI=m.ExcPending
if bI==0{bJ= *_i32(a,uint32(b)+12)
m.G0=b+16
return bJ
}
b:return 0
c: *_i32(a,uint32(b)+12)=8
c=i
goto a
d: *_i32(a,uint32(b)+12)=8
c=i
goto a
e:q=N
O=w
r=d
t:x= *_i32(a,uint32(q))
P=16
Q= -16711936
j=8
*_i32(a,uint32(r))=int32(uint32((x^base.I32_rotr(x,P))&Q)>>(uint(j)%32))^base.I32_rotr(x,j)
R=4
y= *_i32(a,uint32(q+R))
*_i32(a,uint32(r+R))=int32(uint32((y^base.I32_rotr(y,P))&Q)>>(uint(j)%32))^base.I32_rotr(y,j)
S=q+j
z=O+2
if f&65534!=z{q=S
O=z
r=r+j
goto t
}
if f&1==0{goto g
}
T=S
U=z
goto f
h: *_i32(a,uint32(b)+12)=8
c=d
goto a
i: *_i32(a,uint32(b)+12)=8
c=d
goto a
j: *_i32(a,uint32(b)+12)=8
c=d
goto a
u:Fn30821(m,e)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
c=d
goto a
k:a7= *_i32(a,uint32(e)+32)
B=a7
C=w
v:aa=12
ab=0
ac=Fn30732(m,h,aa,ab,s,ab,b+aa)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
a9= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(a9+C<<2))=ac
ba= *_i32(a,uint32(b)+12)
if ba!=0{goto u
}
ad=int32(*_u16(a,uint32(l2)+8))
if ad!=0{goto w
}
ar=B
x:as=C+1
if as!=o{B=ar
C=as
goto v
}
goto l
w:k=B
p=ac
ae=ad
y:t=2
af=int32(*_u16(a,uint32(k+t)))
ag=4
ah=int32(*_u16(a,uint32(k+ag)))
bb=int32(*_u8(a,uint32(k)))
l=8
ai=bb<<(uint(l)%32)
bc=int32(*_u8(a,uint32(k+1)))
aj=base.I32_extend16_s(ai|bc)
*_i32(a,uint32(p))=aj<<(uint(t)%32)
ak=65280
D=base.I32_extend16_s(ah<<(uint(l)%32)|int32(uint32(ah&ak)>>(uint(l)%32)))
*_i32(a,uint32(p+l))=D<<(uint(t)%32)
E=base.I32_extend16_s(af<<(uint(l)%32)|int32(uint32(af&ak)>>(uint(l)%32)))
if E<=D{goto z
}
al=0
A:if aj<=E{goto B
}
F=0
C:am=0
if D<=am{goto D
}
an=am
E:if base.I32_extend16_s(ai)<0{goto F
}
ao=F
G: *_i32(a,uint32(p+ag))=ao
ap=k+6
aq=ae-1
if aq!=0{k=ap
p=p+12
ae=aq
goto y
}
ar=ap
goto x
z:al=E<<(uint(t)%32)
goto A
B:F=al
goto C
D:an=F
goto E
F:ao=an
goto G
n: *_i32(a,uint32(b)+12)=8
c=d
goto a
o: *_i32(a,uint32(b)+12)=8
c=d
goto a
p: *_i32(a,uint32(b)+12)=8
c=d
goto a
q:bw= *_i32(a,uint32(g)+8)
bx= *_i32(a,uint32(e)+32)
v=bx
I=bw
az=0
H:by=int32(*_u8(a,uint32(v+1)))
bz=int32(*_u8(a,uint32(v)))
aA=by|bz<<8
*_i32(a,uint32(I))=aA
bA= *_i32(a,uint32(l2)+12)
if uint32(bA)<=uint32(aA){goto I
}
aB=az+1
bC= *_i32(a,uint32(g)+4)
if uint32(aB)<uint32(bC){v=v+2
I=I+4
az=aB
goto H
}
goto r
I:Fn30821(m,e)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
*_i32(a,uint32(b)+12)=8
c=d
goto a
s: *_i32(a,uint32(b)+12)=8
c=d
goto a
}
func Fn31086(m*base.Module,l0 int32)int32{a:=m.M
var ae,b,bf,af,c,r,bg,s,w,x,h,t,d,i,bh,u int32
var ag,bi,bj,bk,bl,bm,T,bn,e,ah,j,ai,y,bo,aj,U int32
var V,bp,W,ak,X,bq,Y,al,br,bs,g,v,z,am,an,f int32
var Z,ao,k,bt,ap,A,aq,ar,as,at,au,bu,l,bv,av,B int32
var aw,ax,ay,az,aA,bw,n,bx,aB,C,aC,aD,aE,aF,aG,by int32
var o,bz,aH,D,aI,aJ,aK,aL,aM,bA,p,bB,aN,E,aO,aP int32
var aQ,aR,aS,bC,q,bD,aT,F,aU,aV,aW,aX,aY,bE,bF,bG int32
var bH,bI,bJ,aa,G,H,aZ,I,a0,J,a1,K,a2,ab,L,N int32
var O,P,Q,a3,a4,a5,a6,a7,ac,a8,ad int32
var a9,R,ba,bb,bK,bc,S,bd,be,bL,bM int64
ae=m.G0
b=ae+ -64
m.G0=b
bf= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(l0)+16)
if uint32(bf)<uint32(af+24){ad=161
goto e
}
c= *_i32(a,uint32(l0)+32)
r=c+44
bg=1
*_u8(a,uint32(c)+60)=uint8(bg)
s=0
w= -2147483648
x=2147483647
i:h= *_i32(a,uint32(l0)+8)
t=s+b
d= *_i32(a,uint32(s+af))
i=int32(*_u8(a,uint32(d)))
if i==30{goto j
}
u=d+1
switch i-28{case 0:goto k
case 1:goto l
default:}
if uint32(i)<=246{goto m
}
ag=base.B2i32(uint32(h)<uint32(u))|base.B2i32(uint32(d+2)<=uint32(h))
if uint32(i)<=250{goto n
}
if ag==0{goto o
}
bj=int32(*_u8(a,uint32(u)))
g=64148-(bj|i<<8)
a: *_i32(a,uint32(t))=0
v=g<<16
c: *_i32(a,uint32(ae+-32+s))=v
if v!=0{goto p
}
f=w
Z=x
q:ao=s+4
if ao!=24{s=ao
w=f
x=Z
goto i
}
if uint32(f-1)<4294967286{goto d
}
if 9<uint32(f-Z){goto d
}
k= *_i32(a,uint32(b)+32)
if k!=0{goto r
}
s:l= *_i32(a,uint32(b)+36)
if l!=0{goto t
}
u:n= *_i32(a,uint32(b)+40)
if n!=0{goto v
}
w:o= *_i32(a,uint32(b)+44)
if o!=0{goto x
}
y:p= *_i32(a,uint32(b)+48)
if p!=0{goto z
}
A:q= *_i32(a,uint32(b)+52)
if q!=0{goto B
}
C:bF= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c)+44)=bF
bG= *_i32(a,uint32(b)+36)
*_i32(a,uint32(c)+52)=bG
bH= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+48)=bH
bI= *_i32(a,uint32(b)+44)
*_i32(a,uint32(c)+56)=bI
bM= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+68)=bM
bJ= *_i32(a,uint32(25731392-f<<2))
*_i32(a,uint32(c)+64)=bJ
aa=0
if r==aa{ac=aa
goto f
}
G= *_i32(a,uint32(r)+4)
H=31
aZ=G>>(uint(H)%32)
I= *_i32(a,uint32(r))
a0=I>>(uint(H)%32)
J= *_i32(a,uint32(r)+8)
a1=J>>(uint(H)%32)
K= *_i32(a,uint32(r)+12)
a2=K>>(uint(H)%32)
ab=G^aZ-aZ|(I^a0-a0)|(J^a1-a1)|(K^a2-a2)
if ab<=0{ac=aa
goto f
}
if 32768<=uint32(ab){goto D
}
N=K
O=I
P=J
Q=G
E:a3=0
a4=P*Q
a5=N*O
a6=a5-a4
if a6<a3{goto F
}
a7=a6
G:ac=base.B2i32(uint32(int32(uint32(P*P+N*N+Q*Q+O*O)>>5))<uint32(a7))
f:if ac==0{goto d
}
ad=0
e:m.G0=b- -64
return ad
j:bh=Fn31085(m,d,h,0,t)
a=m.M
v=bh
goto c
g:br=int32(*_u8(a,uint32(d)+2))
bs=int32(*_u8(a,uint32(d)+1))
g=br|bs<<8
goto a
h:bk=int32(*_u8(a,uint32(d)+2))
bl=int32(*_u8(a,uint32(d)+1))
bm=int32(*_u8(a,uint32(d)+3))
T=bk<<16|bl<<24|bm<<8
bn=int32(*_u8(a,uint32(d)+4))
e=T|bn
if e<32768{g=e
goto a
}
if uint32(e)<100000{j=5
goto b
}
if uint32(e)<1000000{j=6
goto b
}
if uint32(e)<10000000{j=7
goto b
}
if uint32(T)<100000000{j=8
goto b
}
if uint32(T)<1000000000{goto H
}
ah=10
I:j=ah
b:ai=j-5
y= *_i32(a,uint32(ai<<2)+uint32(_consts[160]))
bo=base.I32_div_s(e,y)
if 32768<=bo{goto J
}
*_i32(a,uint32(t))=ai
X=0
bc=base.I64_extend_i32_s(y)
bq=base.B2i32(y<X)
if y<X{goto K
}
S=bc
L:if S==0{goto M
}
bd=base.I64_extend_i32_s(e)
if e<0{goto N
}
be=bd
O:bL=base.I64_div_u_s(be<<16+int64(uint64(S)>>1),S)
Y=base.I32_wrap_i64(bL)
P:if base.B2i32(e<0)^bq!=0{goto Q
}
al=Y
R:v=al
goto c
l:if uint32(d+5)<=uint32(h){goto h
}
if uint32(h)<uint32(u){goto h
}
g=0
goto a
k:if uint32(d+3)<=uint32(h){goto g
}
if uint32(h)<uint32(u){goto g
}
g=0
goto a
m:g=i-139
goto a
n:if ag!=0{bi=int32(*_u8(a,uint32(u)))
g=bi|i<<8-63124
goto a
}
g=0
goto a
o:g=0
goto a
H:ah=9
goto I
J:aj=j-4
*_i32(a,uint32(t))=aj
U= *_i32(a,uint32(aj<<2)+uint32(_consts[160]))
V=0
a9=base.I64_extend_i32_s(U)
bp=base.B2i32(U<V)
if U<V{goto S
}
R=a9
T:if R==0{goto U
}
ba=base.I64_extend_i32_s(e)
if e<0{goto V
}
bb=ba
W:bK=base.I64_div_u_s(bb<<16+int64(uint64(R)>>1),R)
W=base.I32_wrap_i64(bK)
X:if base.B2i32(e<0)^bp!=0{goto Y
}
ak=W
Z:v=ak
goto c
S:R=0-a9
goto T
U:W=2147483647
goto X
V:bb=0-ba
goto W
Y:ak=V-W
goto Z
K:S=0-bc
goto L
M:Y=2147483647
goto P
N:be=0-bd
goto O
Q:al=X-Y
goto R
p:z= *_i32(a,uint32(t))
if z<x{goto aa
}
am=x
ab:if w<z{goto ac
}
an=w
ad:f=an
Z=am
goto q
aa:am=z
goto ab
ac:an=z
goto ad
d: *_i64(a,uint32(c)+44)=65536
a8=0
*_i32(a,uint32(c)+72)=a8
*_i64(a,uint32(c)+52)=281474976710656
*_i64(a,uint32(c)+64)=1
ad=a8
goto e
r:bt= *_i32(a,uint32(b))
ap= *_i32(a,uint32((f-bt)<<2)+uint32(_consts[160]))
A=ap>>1
if k<0{goto ae
}
as=2147483647
if uint32(A^as)<=uint32(k){goto af
}
at=A+k
ag:au=at
ah:bu=base.I32_div_s(au,ap)
*_i32(a,uint32(b)+32)=bu
goto s
ae:aq= -2147483648
if uint32(k)<=uint32(A|aq){goto ai
}
ar=k-A
aj:au=ar
goto ah
ai:ar=aq
goto aj
af:at=as
goto ag
t:bv= *_i32(a,uint32(b)+4)
av= *_i32(a,uint32((f-bv)<<2)+uint32(_consts[160]))
B=av>>1
if 0<=l{goto ak
}
ay= -2147483648
if uint32(l)<=uint32(B|ay){goto al
}
az=l-B
am:aA=az
an:bw=base.I32_div_s(aA,av)
*_i32(a,uint32(b)+36)=bw
goto u
ak:aw=2147483647
if uint32(B^aw)<=uint32(l){goto ao
}
ax=B+l
ap:aA=ax
goto an
ao:ax=aw
goto ap
al:az=ay
goto am
v:bx= *_i32(a,uint32(b)+8)
aB= *_i32(a,uint32((f-bx)<<2)+uint32(_consts[160]))
C=aB>>1
if 0<=n{goto aq
}
aE= -2147483648
if uint32(n)<=uint32(C|aE){goto ar
}
aF=n-C
as:aG=aF
at:by=base.I32_div_s(aG,aB)
*_i32(a,uint32(b)+40)=by
goto w
aq:aC=2147483647
if uint32(C^aC)<=uint32(n){goto au
}
aD=C+n
av:aG=aD
goto at
au:aD=aC
goto av
ar:aF=aE
goto as
x:bz= *_i32(a,uint32(b)+12)
aH= *_i32(a,uint32((f-bz)<<2)+uint32(_consts[160]))
D=aH>>1
if 0<=o{goto aw
}
aK= -2147483648
if uint32(o)<=uint32(D|aK){goto ax
}
aL=o-D
ay:aM=aL
az:bA=base.I32_div_s(aM,aH)
*_i32(a,uint32(b)+44)=bA
goto y
aw:aI=2147483647
if uint32(D^aI)<=uint32(o){goto aA
}
aJ=D+o
aB:aM=aJ
goto az
aA:aJ=aI
goto aB
ax:aL=aK
goto ay
z:bB= *_i32(a,uint32(b)+16)
aN= *_i32(a,uint32((f-bB)<<2)+uint32(_consts[160]))
E=aN>>1
if 0<=p{goto aC
}
aQ= -2147483648
if uint32(p)<=uint32(E|aQ){goto aD
}
aR=p-E
aE:aS=aR
aF:bC=base.I32_div_s(aS,aN)
*_i32(a,uint32(b)+48)=bC
goto A
aC:aO=2147483647
if uint32(E^aO)<=uint32(p){goto aG
}
aP=E+p
aH:aS=aP
goto aF
aG:aP=aO
goto aH
aD:aR=aQ
goto aE
B:bD= *_i32(a,uint32(b)+20)
aT= *_i32(a,uint32((f-bD)<<2)+uint32(_consts[160]))
F=aT>>1
if 0<=q{goto aI
}
aW= -2147483648
if uint32(q)<=uint32(F|aW){goto aJ
}
aX=q-F
aK:aY=aX
aL:bE=base.I32_div_s(aY,aT)
*_i32(a,uint32(b)+52)=bE
goto C
aI:aU=2147483647
if uint32(F^aU)<=uint32(q){goto aM
}
aV=F+q
aN:aY=aV
goto aL
aM:aV=aU
goto aN
aJ:aX=aW
goto aK
D:L=17-base.I32_clz(ab)
N=K>>(uint(L)%32)
O=I>>(uint(L)%32)
P=J>>(uint(L)%32)
Q=G>>(uint(L)%32)
goto E
F:a7=a3-(a4+a5)
goto G
}
func Fn31726(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,a4,a5,a6,b,ac,a7,f,ad,a8,a9,ba,bb,bc,k,ae int32
var af,ag,q,ah,r,ai,s,aj,t,ak,u,al,v,am,w,an int32
var x,ao,y,ap,z,aq,A,ar,B,as,at,bd,be,bf,l,bg int32
var au,av,C,D,aw,ax,c,n,E,F,g,ay,az,aA,G,H int32
var I,J,aB,K,L,bh,bi,N,o,aC,d,O,aD,aE,aF,aG int32
var aH,bj,bk,bl,bm,aI,bn,aJ,bo,bp,bq,P,Q,R,S,T int32
var aK,U,aL,V,aM,W,aN,aO,br,aP,aQ,aR,aS,aT,p,X int32
var aU,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,aV,bE,aW int32
var bF,bG,bH,Y,bI,bJ,bK,aX,bL,bM,aY,bN,bO,bP,h int32
var Z,aZ,e,i,aa,a0,bQ,a1,a2,j,a3 float64
ab=0
a4=m.G0
a5=m.G4
if a4-a5<65536{goto i
}
a6=m.G0
b=a6-16
m.G0=b
ac= *_i32(a,uint32(l1))
if 0<ac{goto b
}
a7=int32(*_u8(a,uint32(l0)+140))
if a7&16==0{goto j
}
k:ae=int32(*_i8(a,uint32(l0)+120))
if ae<2{goto d
}
af=int32(*_i8(a,uint32(l0)+100))
ag=int32(*_i8(a,uint32(l0)+101))
if ag<af{goto l
}
q=ag
m:ah=int32(*_i8(a,uint32(l0)+102))
if ah<q{goto n
}
r=ah
o:ai=int32(*_i8(a,uint32(l0)+103))
if ai<r{goto p
}
s=ai
q:aj=int32(*_i8(a,uint32(l0)+104))
if aj<s{goto r
}
t=aj
s:ak=int32(*_i8(a,uint32(l0)+105))
if ak<t{goto t
}
u=ak
u:al=int32(*_i8(a,uint32(l0)+106))
if al<u{goto v
}
v=al
w:am=int32(*_i8(a,uint32(l0)+107))
if am<v{goto x
}
w=am
y:an=int32(*_i8(a,uint32(l0)+108))
if an<w{goto z
}
x=an
A:ao=int32(*_i8(a,uint32(l0)+117))
if ao<x{goto B
}
y=ao
C:ap=int32(*_i8(a,uint32(l0)+118))
if ap<y{goto D
}
z=ap
E:aq=int32(*_i8(a,uint32(l0)+119))
if aq<z{goto F
}
A=aq
G:ar=int32(*_i8(a,uint32(l0)+123))
if ar<A{goto H
}
B=ar
I:as=0
if as<B{goto J
}
at=as
K:if uint32(ae)<uint32(at){goto d
}
bd= *_i32(a,uint32(l0)+84)
aI=bd
L:bn= *_i32(a,uint32(l1))
if 0<bn{goto b
}
aJ=int32(*_i8(a,uint32(l0)+121))
if aJ<=1{goto M
}
P=int32(*_i8(a,uint32(l0)+109))
Q=int32(*_i8(a,uint32(l0)+110))
if Q<P{goto N
}
R=Q
O:S=int32(*_i8(a,uint32(l0)+111))
if S<R{goto P
}
T=S
Q:aK=int32(*_i8(a,uint32(l0)+112))
if aK<T{goto R
}
U=aK
S:aL=int32(*_i8(a,uint32(l0)+113))
if aL<U{goto T
}
V=aL
U:aM=int32(*_i8(a,uint32(l0)+114))
if aM<V{goto V
}
W=aM
W:aN=0
if aN<W{goto X
}
aO=aN
Y:if uint32(aJ)<uint32(aO){aP=P
aQ=Q
aR=S
goto e
}
br= *_i32(a,uint32(l0)+88)
e=base.F64_convert_i32_s(br)
Z:i=base.F64_mul(base.F64_add(base.F64_convert_i32_s(aI),float64(-2.440588e+06)),float64(8.64e+07))
by=int32(*_i8(a,uint32(l0)+115))
if by<=1{goto aa
}
ab:bA= *_i32(a,uint32(l0)+64)
bB= *_i32(a,uint32(l0)+68)
a3=base.F64_sub(base.F64_sub(base.F64_add(i,e),base.F64_convert_i32_s(bA)),base.F64_convert_i32_s(bB))
ac: *_f64(a,uint32(l0)+128)=a3
b:m.G0=b+16
return
i:base.Wasm_trap_unreachable()
for{}
j:f=ab
ad=ac
ad:a8=int32(*_i8(a,uint32(l0+f+100)))
if 2<=a8{goto ae
}
k=ad
af:if k<=0{goto ag
}
ah:if 0<k{goto b
}
goto k
ae:a9= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(a9)+184)
m.T0[ba].(func(*base.Module,int32,int32,int32))(m,l0,f,l1)
a=m.M
bb=m.ExcPending
if bb==0{bc= *_i32(a,uint32(l1))
k=bc
goto af
}
a:return
ag:if uint32(f)<23{f=f+1
ad=k
goto ad
}
goto ah
d:be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+188)
l=m.T0[bf].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
au= *_i32(a,uint32(l))
if au!= -1{goto ai
}
aj:aH=5
ak:bj= *_i32(a,uint32(l0))
bk= *_i32(a,uint32(bj)+176)
bl=m.T0[bk].(func(*base.Module,int32,int32,int32)int32)(m,l0,aH,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
aI=bl
goto L
l:q=af
goto m
n:r=q
goto o
p:s=r
goto q
r:t=s
goto s
t:u=t
goto u
v:v=u
goto w
x:w=v
goto y
z:x=w
goto A
B:y=x
goto C
D:z=y
goto E
F:A=z
goto G
H:B=A
goto I
J:at=B
goto K
ai:av=au
C=l+4
D=ab
al:aw=l+D*384
ax=0
c=av
n=24
E=C
F=ax
g=ax
am:ay=base.B2i32(31<c)<<2
az= *_i32(a,uint32(ay+(aw+F<<5)))
if az== -1{goto an
}
aA=az
G=ay+E
H=0
ao:I=int32(*_i8(a,uint32(aA+(l0+100))))
if I==0{d=n
O=g
goto f
}
if I<H{goto ap
}
J=I
aq:aB= *_i32(a,uint32(G))
if aB!= -1{aA=aB
G=G+4
H=J
goto ao
}
K=J
ar:if K<=g{d=n
O=g
goto f
}
if c<32{goto as
}
L=c&31
if L==5{goto at
}
au:N=L
o=L
g:if N==o{goto av
}
aC=g
aw:d=o
O=aC
f:aD=F+1
aE= *_i32(a,uint32(aw+aD<<5))
if aE!= -1{c=aE
n=d
E=E+32
F=aD
g=O
goto am
}
aF=D+1
aG= *_i32(a,uint32(l+aF*384))
if aG!= -1{goto ax
}
ay:if d!=24{aH=d
goto ak
}
goto aj
an:K=0
goto ar
ap:J=H
goto aq
as:N=c
o=c
goto g
at:bh=int32(*_i8(a,uint32(l0)+104))
bi=int32(*_i8(a,uint32(l0)+105))
if bi<=bh{N=5
o=n
goto g
}
goto au
av:aC=K
goto aw
ax:if d==24{av=aG
C=C+384
D=aF
goto al
}
goto ay
e:aS=base.I32_extend8_s(aQ)
aT=base.I32_extend8_s(aP)
if aT<aS{goto az
}
p=aT
aA:X=base.I32_extend8_s(aR)
if X<p{goto aB
}
aU=X
aC:if aU==0{Z=float64(0)
goto h
}
if p<=X{goto aD
}
bt= *_i32(a,uint32(l0)+44)
bu= *_i32(a,uint32(l0)+40)
Z=base.F64_add(base.F64_convert_i32_s(bt),base.F64_convert_i32_u((0-bu&1)&12))
h:aZ=float64(60)
bv= *_i32(a,uint32(l0)+52)
bw= *_i32(a,uint32(l0)+56)
bx= *_i32(a,uint32(l0)+60)
e=base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(Z,aZ),base.F64_convert_i32_s(bv)),aZ),base.F64_convert_i32_s(bw)),float64(1000)),base.F64_convert_i32_s(bx))
goto Z
M:bo=int32(*_u8(a,uint32(l0)+109))
bp=int32(*_u8(a,uint32(l0)+110))
bq=int32(*_u8(a,uint32(l0)+111))
aP=bo
aQ=bp
aR=bq
goto e
N:R=P
goto O
P:T=R
goto Q
R:U=T
goto S
T:V=U
goto U
V:W=V
goto W
X:aO=W
goto Y
az:p=aS
goto aA
aB:aU=p
goto aC
aD:bs= *_i32(a,uint32(l0)+48)
Z=base.F64_convert_i32_s(bs)
goto h
aE:bC=int32(*_u8(a,uint32(l0)+140))
if bC&16!=0{goto aF
}
aG:aV=Fn31727(m,l0,i,e,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aW= *_i32(a,uint32(l0)+136)
aa=base.F64_sub(base.F64_add(i,e),base.F64_convert_i32_s(aV))
bF= *_i32(a,uint32(aW))
bG= *_i32(a,uint32(bF)+24)
m.T0[bG].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,aW,aa,0,b+12,b+8,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
a0=float64(0)
Y= *_i32(a,uint32(l1))
if 0<Y{h=Y
j=a0
goto c
}
bI= *_i32(a,uint32(b)+8)
bJ= *_i32(a,uint32(b)+12)
if bI+bJ==aV{goto aH
}
bK=int32(*_u8(a,uint32(l0)+140))
if bK&16==0{goto aI
}
bL=Fn31704(m,l0,aa,b,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bQ= *_f64(a,uint32(b))
aY= *_i32(a,uint32(l1))
if aY<=0{goto aJ
}
a1=float64(0)
aK:if bL!=0{goto aL
}
a2=float64(0)
aM:h=aY
j=a2
c:if 0<h{goto b
}
a3=j
goto ac
aa:bz=int32(*_i8(a,uint32(l0)+116))
if bz<2{goto aE
}
goto ab
aN:bN=Fn31727(m,l0,i,e,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(l1))
h=bP
j=base.F64_sub(base.F64_add(i,e),base.F64_convert_i32_s(bN))
goto c
aF:bD=int32(*_u16(a,uint32(l0)+141))
if bD&7!=2{goto aN
}
goto aG
aH:h=Y
j=aa
goto c
aI:aX=1
*_i32(a,uint32(l1))=aX
h=aX
j=a0
goto c
aJ:a1=bQ
goto aK
aL:a2=a1
goto aM
}
func Fn33173(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,du,b,dv,dw,dx,dy,dz,dA,P,dB,dC,e,f,dD,Q int32
var dE,A,aK,aL,R,dF,dG,dH,dI,g,dJ,aM,dK,dL,dM,dN int32
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,aN,dX,dY,dZ,d0,d1,d2 int32
var S,d3,d4,aO,d5,T,d6,d7,aP,d8,c,U,d9,ea,eb,aQ int32
var aR,aS,aT,ec,aU,aV,aW,aX,V,ed,aY,W,aZ,ee,ef,eg int32
var eh,a0,ei,ej,ek,a1,B,el,em,en,a2,a3,a4,a5,X,Y int32
var k,C,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,Z,bg,bh,bi int32
var aa,ab,l,D,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,ac,bt int32
var bu,bv,ad,ae,n,E,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var af,bG,bH,bI,ag,ah,o,F,bJ,bK,bL,bM,bN,bO,bP,bQ int32
var bR,bS,ai,bT,bU,bV,aj,ak,p,G,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,al,b6,b7,b8,am,an,q,H,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,ao,cj,ck,cl,ap,aq,r,I,cm,cn int32
var co,cp,cq,cr,cs,ct,cu,cv,ar,cw,cx,cy,as,at,s,J int32
var cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,au,cJ,cK,cL,av,aw int32
var t,K,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,ax,cW,cX,cY int32
var ay,az,u,L,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,aA,c9 int32
var da,db,aB,aC,v,N,dc,dd,de,df,dg,dh,di,dj,dk,dl int32
var aD,d,eo,ep,eq,er,es,dm,et,eu,dn,h,aE,O,aF,aG int32
var ev,ew,ex,ey,ez,eA,eB,eC,do,w,aH,aI,eD,eE,eF,eG int32
var eH,aJ,x,eI,eJ,eK,eL,eM,dp,j,eN,eO,eP,eQ,dq,dr int32
var ds,dt,i,eR,eS,eT,y int32
_,_,_,_,_,_=dG,dM,dO,dS,d1,eP
z=0
du=m.G0
b=du-1904
m.G0=b
dv= *_i32(a,uint32(l1))
if z<dv{y=z
goto e
}
dw=int32(*_u8(a,uint32(l0)+4))
if dw==0{goto B
}
dx= *(*int32)(unsafe.Add(a,_consts[161]))
if dx==0{goto i
}
dy= *(*int32)(unsafe.Add(a,_consts[161]))
if dy==2{goto j
}
dz=Fn35370(m,28248200)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz==0{goto j
}
P=Fn34278(m,192)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if P!=0{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[162]))=P
Fn33793(m,28,21468)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn35371(m,28248200)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
j:dW= *(*int32)(unsafe.Add(a,_consts[162]))
if dW==0{goto i
}
aN=Fn34399(m,b+880)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *(*int32)(unsafe.Add(a,_consts[162]))
dZ=Fn34793(m,dY,l0,-1,aN,l1)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1=Fn34397(m,aN)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
c=dZ
k:U=0
d9= *_i32(a,uint32(l1))
if U<d9{y=U
goto e
}
ea=int32(*_u8(a,uint32(l0)+4))
switch ea{case 0:aS=9844351
goto l
case 1:goto E
case 2:goto F
default:}
base.Wasm_trap_unreachable()
for{}
e:m.G0=b+1904
return y
B: *_i32(a,uint32(l1))=1
y=z
goto e
i:S=Fn33805(m,l0,l1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(l1))
if d4<=0{goto G
}
H:T=0
if S==T{c=T
goto k
}
aP=T
I:Fn34825(m,S)
a=m.M
d8=m.ExcPending
if d8==0{c=aP
goto k
}
a:return 0
C:dC=m.G0
e=dC-80
m.G0=e
*_i32(a,uint32(e)+12)=25878376
f=e+16
dD=8
*_u16(a,uint32(f)+4)=uint16(dD)
*_i32(a,uint32(f))=26254004
Q= *_i32(a,uint32(e+12))
if Q==0{goto J
}
A=Fn35766(m,Q)
a=m.M
aK=int32(*_u16(a,uint32(f)+4))
if A<=1023{goto K
}
*_i32(a,uint32(f)+8)=A
aL=aK| -32
L: *_i32(a,uint32(f)+16)=Q
*_u16(a,uint32(f)+4)=uint16(aL)
*_i32(a,uint32(f)+12)=A+1
M:R=Fn34791(m,P,f)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn35521(m,f)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+4)=dI
*_i32(a,uint32(R))=25878044
*_i32(a,uint32(e)+8)=0
g=Fn34278(m,136)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if g!=0{goto N
}
O:dQ= *_i32(a,uint32(R))
dR= *_i32(a,uint32(dQ)+36)
dS=m.T0[dR].(func(*base.Module,int32,int32,int32)int32)(m,R,g,e+8)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
m.G0=e+80
goto D
J:dE=2
*_u16(a,uint32(f)+4)=uint16(dE)
goto M
K:aL=aK&31|A<<5
goto L
N:aM=Fn35512(m,e+16,8794451,-1)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
*_i32(a,uint32(g)+68)=0
dL=2
*_u16(a,uint32(g)+8)=uint16(dL)
*_i32(a,uint32(g)+4)=26254004
*_i32(a,uint32(g))=25987932
*_i32(a,uint32(g))=25988368
dM=Fn35514(m,g+72,aM)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=Fn35521(m,aM)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(g))=25877956
goto O
P:d6=Fn33365(m,aO,S)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
aP=d6
goto I
G:aO=Fn34278(m,64)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if aO!=0{goto P
}
*_i32(a,uint32(l1))=7
goto H
d:if i<=0{goto Q
}
eR= *_i32(a,uint32(c))
eS= *_i32(a,uint32(eR)+4)
m.T0[eS].(func(*base.Module,int32))(m,c)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
y=U
goto e
m:ec=int32(*_u8(a,uint32(l0)+4))
switch ec{case 0:W=9844351
goto h
case 1:goto R
case 2:goto S
default:}
base.Wasm_trap_unreachable()
for{}
l:aT=aS
goto m
E:aS=l0+19
goto l
F:eb= *_i32(a,uint32(l0)+28)
aQ= *_i32(a,uint32(eb)+4)
if aQ!=0{goto T
}
aR=9844351
U:aT=aR
goto m
T:aR=aQ
goto U
n:ee=Fn37990(m,aT,aZ)
a=m.M
if ee==0{goto V
}
eg=Fn34420(m,l0,8405184,b+880,1024,l1)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
a0=1
ei= *_i32(a,uint32(l1))
if 0<ei{goto W
}
if eg!=0{goto o
}
ej=Fn34420(m,l0,8690174,b+880,1024,l1)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
a1= *_i32(a,uint32(l1))
if 0<a1{goto X
}
if ej!=0{goto o
}
if a1== -124{goto Y
}
Z:B= -56
aa:el= *_i32(a,uint32(B)+uint32(_consts[163]))
em=Fn34420(m,l0,el,b+880,1024,l1)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
a2= *_i32(a,uint32(l1))
if 0<a2{goto b
}
if a2== -124{goto b
}
if em!=0{goto ab
}
ac:dm=B+8
if dm!=0{B=dm
goto aa
}
et=Fn34420(m,l0,8671462,b+880,1024,l1)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
dn= *_i32(a,uint32(l1))
if 0<dn{goto b
}
if dn== -124{goto b
}
if et!=0{goto ad
}
ae:eG=Fn34420(m,l0,8437987,b+880,1024,l1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
aJ= *_i32(a,uint32(l1))
if 0<aJ{goto b
}
if aJ== -124{goto b
}
if eG==0{i=aJ
goto d
}
x=b+880
eI=Fn34287(m,x,8995086)
a=m.M
if eI==0{goto af
}
eJ=Fn34287(m,x,8517870)
a=m.M
if eJ==0{goto ag
}
eK=Fn34287(m,x,8788359)
a=m.M
if eK==0{goto ah
}
eL=Fn34287(m,x,8420285)
a=m.M
if eL==0{goto ai
}
eM=Fn34287(m,x,8501532)
a=m.M
if eM!=0{goto aj
}
dp=4100
ak:j=dp
f:if j<0{goto b
}
eN= *_i32(a,uint32(c))
eO= *_i32(a,uint32(eN)+100)
eP=m.T0[eO].(func(*base.Module,int32,int32,int32)int32)(m,c,j,l1)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
dq= *_i32(a,uint32(l1))
if dq<=0{i=dq
goto d
}
dr=1
*_i32(a,uint32(l1))=dr
i=dr
goto d
h:aZ=W
goto n
R:W=l0+19
goto h
S:aU= *_i32(a,uint32(l0)+28)
aV= *_i32(a,uint32(aU)+8)
if aV!=0{W=aV
goto h
}
aW=9844351
aX= *_i32(a,uint32(aU)+4)
if aX!=0{goto al
}
V=aW
am:ed=int32(*_u8(a,uint32(V)))
if ed==64{goto an
}
aY=V
ao:aZ=aY
goto n
al:V=aX
goto am
an:aY=aW
goto ao
V:ef= *_i32(a,uint32(l1))
i=ef
goto d
W: *_i32(a,uint32(l1))=1
i=a0
goto d
o:dt=16
*_i32(a,uint32(l1))=dt
i=dt
goto d
X: *_i32(a,uint32(l1))=1
i=a0
goto d
Y: *_i32(a,uint32(l1))=0
goto Z
b:ds=1
*_i32(a,uint32(l1))=ds
i=ds
goto d
ab:a3=b+880
if a3==0{goto ap
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
a5=int32(*_u8(a,uint32(a3)))
if a5!=0{goto aq
}
bd=a4
ar:if bd&255!=0{goto as
}
be=0
at:bf=be
au:Z=bf
p:if Z==0{d=25878288
goto c
}
bg=b+880
if bg==0{goto av
}
bh=int32(*(*uint8)(unsafe.Add(a,_consts[165])))
bi=int32(*_u8(a,uint32(bg)))
if bi!=0{goto aw
}
bq=bh
ax:if bq&255!=0{goto ay
}
br=0
az:bs=br
aA:ac=bs
q:if ac==0{d=25878296
goto c
}
bt=b+880
if bt==0{goto aB
}
bu=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
bv=int32(*_u8(a,uint32(bt)))
if bv!=0{goto aC
}
bD=bu
aD:if bD&255!=0{goto aE
}
bE=0
aF:bF=bE
aG:af=bF
r:if af==0{d=25878304
goto c
}
bG=b+880
if bG==0{goto aH
}
bH=int32(*(*uint8)(unsafe.Add(a,_consts[167])))
bI=int32(*_u8(a,uint32(bG)))
if bI!=0{goto aI
}
bQ=bH
aJ:if bQ&255!=0{goto aK
}
bR=0
aL:bS=bR
aM:ai=bS
s:if ai==0{d=25878312
goto c
}
bT=b+880
if bT==0{goto aN
}
bU=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
bV=int32(*_u8(a,uint32(bT)))
if bV!=0{goto aO
}
b3=bU
aP:if b3&255!=0{goto aQ
}
b4=0
aR:b5=b4
aS:al=b5
t:if al==0{d=25878320
goto c
}
b6=b+880
if b6==0{goto aT
}
b7=int32(*(*uint8)(unsafe.Add(a,_consts[169])))
b8=int32(*_u8(a,uint32(b6)))
if b8!=0{goto aU
}
cg=b7
aV:if cg&255!=0{goto aW
}
ch=0
aX:ci=ch
aY:ao=ci
u:if ao==0{d=25878328
goto c
}
cj=b+880
if cj==0{goto aZ
}
ck=int32(*(*uint8)(unsafe.Add(a,_consts[170])))
cl=int32(*_u8(a,uint32(cj)))
if cl!=0{goto a0
}
ct=ck
a1:if ct&255!=0{goto a2
}
cu=0
a3:cv=cu
a4:ar=cv
v:if ar==0{d=25878336
goto c
}
cw=b+880
if cw==0{goto a5
}
cx=int32(*(*uint8)(unsafe.Add(a,_consts[171])))
cy=int32(*_u8(a,uint32(cw)))
if cy!=0{goto a6
}
cG=cx
a7:if cG&255!=0{goto a8
}
cH=0
a9:cI=cH
ba:au=cI
w:if au==0{d=25878344
goto c
}
cJ=b+880
if cJ==0{goto bb
}
cK=int32(*(*uint8)(unsafe.Add(a,_consts[172])))
cL=int32(*_u8(a,uint32(cJ)))
if cL!=0{goto bc
}
cT=cK
bd:if cT&255!=0{goto be
}
cU=0
bf:cV=cU
bg:ax=cV
x:if ax==0{d=25878352
goto c
}
cW=b+880
if cW==0{goto bh
}
cX=int32(*(*uint8)(unsafe.Add(a,_consts[173])))
cY=int32(*_u8(a,uint32(cW)))
if cY!=0{goto bi
}
c6=cX
bj:if c6&255!=0{goto bk
}
c7=0
bl:c8=c7
bm:aA=c8
y:if aA==0{d=25878360
goto c
}
c9=b+880
if c9==0{goto bn
}
da=int32(*(*uint8)(unsafe.Add(a,_consts[174])))
db=int32(*_u8(a,uint32(c9)))
if db!=0{goto bo
}
dj=da
bp:if dj&255!=0{goto bq
}
dk=0
br:dl=dk
bs:aD=dl
z:if aD!=0{goto b
}
d=25878368
c:eo= *_i32(a,uint32(B)+uint32(_consts[175]))
ep= *_i32(a,uint32(d)+4)
eq= *_i32(a,uint32(c))
er= *_i32(a,uint32(eq)+92)
m.T0[er].(func(*base.Module,int32,int32,int32,int32))(m,c,eo,ep,l1)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto ac
ap:Z= -1
goto p
aq:X=b+881
Y=8405577
k=a4
C=a5
bt:if k&255==0{goto bu
}
if uint32((C-65)&255)<26{goto bv
}
a6=C
bw:a7=255
if uint32((k-65)&a7)<26{goto bx
}
a8=k
by:a9=a6&a7-a8&255
if a9!=0{bf=a9
goto au
}
ba=int32(*_u8(a,uint32(Y)))
bb=int32(*_u8(a,uint32(X)))
bc=1
if bb!=0{X=X+bc
Y=Y+bc
k=ba
C=bb
goto bt
}
bd=ba
goto ar
bu:Z=1
goto p
bv:a6=C|32
goto bw
bx:a8=k|32
goto by
as:be= -1
goto at
av:ac= -1
goto q
aw:aa=b+881
ab=8405752
l=bh
D=bi
bz:if l&255==0{goto bA
}
if uint32((D-65)&255)<26{goto bB
}
bj=D
bC:bk=255
if uint32((l-65)&bk)<26{goto bD
}
bl=l
bE:bm=bj&bk-bl&255
if bm!=0{bs=bm
goto aA
}
bn=int32(*_u8(a,uint32(ab)))
bo=int32(*_u8(a,uint32(aa)))
bp=1
if bo!=0{aa=aa+bp
ab=ab+bp
l=bn
D=bo
goto bz
}
bq=bn
goto ax
bA:ac=1
goto q
bB:bj=D|32
goto bC
bD:bl=l|32
goto bE
ay:br= -1
goto az
aB:af= -1
goto r
aC:ad=b+881
ae=8405585
n=bu
E=bv
bF:if n&255==0{goto bG
}
if uint32((E-65)&255)<26{goto bH
}
bw=E
bI:bx=255
if uint32((n-65)&bx)<26{goto bJ
}
by=n
bK:bz=bw&bx-by&255
if bz!=0{bF=bz
goto aG
}
bA=int32(*_u8(a,uint32(ae)))
bB=int32(*_u8(a,uint32(ad)))
bC=1
if bB!=0{ad=ad+bC
ae=ae+bC
n=bA
E=bB
goto bF
}
bD=bA
goto aD
bG:af=1
goto r
bH:bw=E|32
goto bI
bJ:by=n|32
goto bK
aE:bE= -1
goto aF
aH:ai= -1
goto s
aI:ag=b+881
ah=8405174
o=bH
F=bI
bL:if o&255==0{goto bM
}
if uint32((F-65)&255)<26{goto bN
}
bJ=F
bO:bK=255
if uint32((o-65)&bK)<26{goto bP
}
bL=o
bQ:bM=bJ&bK-bL&255
if bM!=0{bS=bM
goto aM
}
bN=int32(*_u8(a,uint32(ah)))
bO=int32(*_u8(a,uint32(ag)))
bP=1
if bO!=0{ag=ag+bP
ah=ah+bP
o=bN
F=bO
goto bL
}
bQ=bN
goto aJ
bM:ai=1
goto s
bN:bJ=F|32
goto bO
bP:bL=o|32
goto bQ
aK:bR= -1
goto aL
aN:al= -1
goto t
aO:aj=b+881
ak=8804693
p=bU
G=bV
bR:if p&255==0{goto bS
}
if uint32((G-65)&255)<26{goto bT
}
bW=G
bU:bX=255
if uint32((p-65)&bX)<26{goto bV
}
bY=p
bW:bZ=bW&bX-bY&255
if bZ!=0{b5=bZ
goto aS
}
b0=int32(*_u8(a,uint32(ak)))
b1=int32(*_u8(a,uint32(aj)))
b2=1
if b1!=0{aj=aj+b2
ak=ak+b2
p=b0
G=b1
goto bR
}
b3=b0
goto aP
bS:al=1
goto t
bT:bW=G|32
goto bU
bV:bY=p|32
goto bW
aQ:b4= -1
goto aR
aT:ao= -1
goto u
aU:am=b+881
an=8699617
q=b7
H=b8
bX:if q&255==0{goto bY
}
if uint32((H-65)&255)<26{goto bZ
}
b9=H
b0:ca=255
if uint32((q-65)&ca)<26{goto b1
}
cb=q
b2:cc=b9&ca-cb&255
if cc!=0{ci=cc
goto aY
}
cd=int32(*_u8(a,uint32(an)))
ce=int32(*_u8(a,uint32(am)))
cf=1
if ce!=0{am=am+cf
an=an+cf
q=cd
H=ce
goto bX
}
cg=cd
goto aV
bY:ao=1
goto u
bZ:b9=H|32
goto b0
b1:cb=q|32
goto b2
aW:ch= -1
goto aX
aZ:ar= -1
goto v
a0:ap=b+881
aq=8578817
r=ck
I=cl
b3:if r&255==0{goto b4
}
if uint32((I-65)&255)<26{goto b5
}
cm=I
b6:cn=255
if uint32((r-65)&cn)<26{goto b7
}
co=r
b8:cp=cm&cn-co&255
if cp!=0{cv=cp
goto a4
}
cq=int32(*_u8(a,uint32(aq)))
cr=int32(*_u8(a,uint32(ap)))
cs=1
if cr!=0{ap=ap+cs
aq=aq+cs
r=cq
I=cr
goto b3
}
ct=cq
goto a1
b4:ar=1
goto v
b5:cm=I|32
goto b6
b7:co=r|32
goto b8
a2:cu= -1
goto a3
a5:au= -1
goto w
a6:as=b+881
at=9036036
s=cx
J=cy
b9:if s&255==0{goto ca
}
if uint32((J-65)&255)<26{goto cb
}
cz=J
cc:cA=255
if uint32((s-65)&cA)<26{goto cd
}
cB=s
ce:cC=cz&cA-cB&255
if cC!=0{cI=cC
goto ba
}
cD=int32(*_u8(a,uint32(at)))
cE=int32(*_u8(a,uint32(as)))
cF=1
if cE!=0{as=as+cF
at=at+cF
s=cD
J=cE
goto b9
}
cG=cD
goto a7
ca:au=1
goto w
cb:cz=J|32
goto cc
cd:cB=s|32
goto ce
a8:cH= -1
goto a9
bb:ax= -1
goto x
bc:av=b+881
aw=8952504
t=cK
K=cL
cf:if t&255==0{goto cg
}
if uint32((K-65)&255)<26{goto ch
}
cM=K
ci:cN=255
if uint32((t-65)&cN)<26{goto cj
}
cO=t
ck:cP=cM&cN-cO&255
if cP!=0{cV=cP
goto bg
}
cQ=int32(*_u8(a,uint32(aw)))
cR=int32(*_u8(a,uint32(av)))
cS=1
if cR!=0{av=av+cS
aw=aw+cS
t=cQ
K=cR
goto cf
}
cT=cQ
goto bd
cg:ax=1
goto x
ch:cM=K|32
goto ci
cj:cO=t|32
goto ck
be:cU= -1
goto bf
bh:aA= -1
goto y
bi:ay=b+881
az=8653725
u=cX
L=cY
cl:if u&255==0{goto cm
}
if uint32((L-65)&255)<26{goto cn
}
cZ=L
co:c0=255
if uint32((u-65)&c0)<26{goto cp
}
c1=u
cq:c2=cZ&c0-c1&255
if c2!=0{c8=c2
goto bm
}
c3=int32(*_u8(a,uint32(az)))
c4=int32(*_u8(a,uint32(ay)))
c5=1
if c4!=0{ay=ay+c5
az=az+c5
u=c3
L=c4
goto cl
}
c6=c3
goto bj
cm:aA=1
goto y
cn:cZ=L|32
goto co
cp:c1=u|32
goto cq
bk:c7= -1
goto bl
bn:aD= -1
goto z
bo:aB=b+881
aC=8661859
v=da
N=db
cr:if v&255==0{goto cs
}
if uint32((N-65)&255)<26{goto ct
}
dc=N
cu:dd=255
if uint32((v-65)&dd)<26{goto cv
}
de=v
cw:df=dc&dd-de&255
if df!=0{dl=df
goto bs
}
dg=int32(*_u8(a,uint32(aC)))
dh=int32(*_u8(a,uint32(aB)))
di=1
if dh!=0{aB=aB+di
aC=aC+di
v=dg
N=dh
goto cr
}
dj=dg
goto bp
cs:aD=1
goto z
ct:dc=N|32
goto cu
cv:de=v|32
goto cw
bq:dk= -1
goto br
ad:h=b+880
aE=z
cx:O=0
cy:aF=O+h
aG=int32(*_u8(a,uint32(aF)))
if aG==0{goto A
}
if aG==45{goto A
}
O=O+1
goto cy
cz:eD= *_i32(a,uint32(c))
eE= *_i32(a,uint32(eD)+84)
m.T0[eE].(func(*base.Module,int32,int32,int32,int32))(m,c,b,aI,l1)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
goto ae
cA:ev=0
*_u8(a,uint32(aF))=uint8(ev)
if O==4{goto cB
}
ey=Fn34287(m,h,8995086)
a=m.M
if ey==0{goto cC
}
ez=Fn34287(m,h,8517870)
a=m.M
if ez==0{goto cD
}
eA=Fn34287(m,h,8788359)
a=m.M
if eA==0{goto cE
}
eB=Fn34287(m,h,8420285)
a=m.M
if eB==0{goto cF
}
eC=Fn34287(m,h,8501532)
a=m.M
if eC!=0{goto cG
}
do=4100
cH:w=do
g:aH=w
cI:if aH<0{goto b
}
*_i32(a,uint32(b+aE<<2))=aH
aI=aE+1
if aG!=0{goto cJ
}
goto cz
A:goto cA
cB:ew=Fn34588(m,4106,h)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
aH=ew
goto cI
cC:w=4096
goto g
cD:w=4097
goto g
cE:w=4098
goto g
cF:w=4099
goto g
cG:do= -1
goto cH
cJ:if aI==218{goto b
}
h=aF+1
aE=aI
goto cx
af:j=4096
goto f
ag:j=4097
goto f
ah:j=4098
goto f
ai:j=4099
goto f
aj:dp= -1
goto ak
Q:y=c
goto e
}
func Fn34548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var L,ai,bq,k,br,aj,ak,l,x,bs,al,p,bt,q,y,bu int32
var N,O,am,z,an,bv,P,ao,bw,bx,Q,R,ap,A,by,aq int32
var bz,bA,ar,as,bB,at,S,au,av,T,aw,ax,U,V,bC,ay int32
var az,aA,aB,W,aC,d,e,bD,aD,bE,aE,bF,aF,bG,aG,bH int32
var aH,bI,aI,bJ,aJ,bK,aK,aL,aM,aN,r,B,aO,s,f,X int32
var Y,bL,bM,aP,bN,Z,C,bO,aa,t,bP,aQ,aR,c,aS,bQ int32
var n,bR,bS,bT,bU,bV,bW,bX,D,aT,aU,aV,E,aW,ab,aX int32
var bY,aY,h,bZ,b0,aZ,a0,F,a1,u,v,a2,b,o,w,i int32
var b1,b2,b3,b4,b5,G,b6,a3,b7,a4,a5,ac,a6,a7,b8,ad int32
var a8,a9,b9,ba,ca,bb,cb,H,bc,bd,be,j,cc,cd,ce,cf int32
var cg,I,ch,bf,ci,bg,bh,ae,bi,bj,cj,af,bk,bl,ck,bm int32
var cl,bn,cm,J,ag,K,ah,cn,co,cp,bo,cq,cr,g,cs,ct int32
var cu,cv,bp int32
_,_=cs,cu
L=l5
if l2==0{goto k
}
ai= *_i32(a,uint32(l0)+20)
if ai<l2{goto p
}
as=ai
q: *_i32(a,uint32(l0)+20)=as-l2
if l4!=0{goto r
}
s:if uint32(L)<=1{goto t
}
S= *_i32(a,uint32(l0)+16)
if 1<uint32(l4){T=S
goto u
}
au=S
av=S+2
v: *_i32(a,uint32(l0)+12)=av
T=au
u:aw=l2&7
if aw==0{goto w
}
ax=aw
U=T
V=l1
x:bC=int32(*_u16(a,uint32(V)))
*_u16(a,uint32(U))=uint16(bC)
ay=2
az=U+ay
aA=V+ay
aB=ax-1
if aB!=0{ax=aB
U=az
V=aA
goto x
}
W=az
aC=aA
y:if 7<=uint32((l2-1)&2147483647){goto z
}
aN=W
A: *_u8(a,uint32(l0)+24)=uint8(L)
*_i32(a,uint32(l0)+16)=aN
k:bp=1
B:return bp
p:bq= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(l0)+4)
br= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+8)
ak=br-aj
l=ak>>1
if l< -1{goto l
}
x=int32(*_u16(a,uint32(k)+4))
if x&16==0{goto l
}
bs= *_i32(a,uint32(k)+12)
al=x&2
if al!=0{goto C
}
p=bs
D:if l== -1{goto E
}
if l<p{goto F
}
am=p
G:z=am
H:if z<=1023{goto I
}
*_i32(a,uint32(k)+8)=z
an=x| -32
J:bv=an&65519
*_u16(a,uint32(k)+4)=uint16(bv)
l:P= *_i32(a,uint32(l0)+4)
ao=l2+l
bw= *_i32(a,uint32(P)+12)
bx=int32(*_u16(a,uint32(P)+4))
if bx&2!=0{goto K
}
Q=bw<<1
L:if Q<ao{goto M
}
R=Q
N:if R<=256{goto O
}
ap=R
P:A=Fn35525(m,P,ap)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
*_i32(a,uint32(l0)+8)=A
if A==0{goto Q
}
*_i32(a,uint32(l0)+16)=A+ak
*_i32(a,uint32(l0)+12)=A+(bq-aj)
aq= *_i32(a,uint32(l0)+4)
bz= *_i32(a,uint32(aq)+12)
bA=int32(*_u8(a,uint32(aq)+4))
if bA&2!=0{goto R
}
ar=bz
S:as=ar-l
goto q
C:p=29
goto D
E:bt= *_i32(a,uint32(k)+16)
if al!=0{goto T
}
q=bt
U:if p<=0{O=q
goto m
}
y=q
V:bu=int32(*_u16(a,uint32(y)))
if bu==0{O=y
goto m
}
N=y+2
if uint32(N)<uint32(q+p<<1){y=N
goto V
}
O=N
m:z=(O-q)>>1
goto H
T:q=k+6
goto U
F:am=l
goto G
I:an=x&31|z<<5
goto J
K:Q=58
goto L
M:R=ao
goto N
O:ap=256
goto P
c:return 0
Q: *_i32(a,uint32(l6))=7
return 0
R:ar=29
goto S
W:r=int32(*_u16(a,uint32(l1)))
B=1
if l2==B{s=B
f=r
goto d
}
if r&64512!=55296{s=B
f=r
goto d
}
aO=int32(*_u16(a,uint32(l1)+2))
if aO&64512!=56320{s=B
f=r
goto d
}
s=2
f=r<<10+aO-56613888
d:X= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+32)=X
Y=X-2
*_i32(a,uint32(l0)+28)=Y
bL=int32(*_u16(a,uint32(Y)))
if bL&64512!=56320{goto b
}
bM= *_i32(a,uint32(l0)+8)
if uint32(Y)<=uint32(bM){goto b
}
aP=X-4
bN=int32(*_u16(a,uint32(aP)))
if bN&64512!=55296{goto b
}
*_i32(a,uint32(l0)+28)=aP
b:Z=0
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+32)=C
bO= *_i32(a,uint32(l0)+12)
if uint32(C)<=uint32(bO){E=Z
goto e
}
aa=C-2
*_i32(a,uint32(l0)+28)=aa
t=int32(*_u16(a,uint32(aa)))
if t&64512!=56320{c=t
goto f
}
bP= *_i32(a,uint32(l0)+8)
if uint32(aa)<=uint32(bP){c=t
goto f
}
aQ=C-4
aR=int32(*_u16(a,uint32(aQ)))
if aR&64512!=55296{c=t
goto f
}
*_i32(a,uint32(l0)+28)=aQ
c=t+aR<<10-56613888
f:if c&-1024==55296{E=Z
goto e
}
aS= *_i32(a,uint32(l0))
bQ=int32(*_u16(a,uint32(aS)+6))
if uint32(c)<uint32(bQ){E=Z
goto e
}
n= *_i32(a,uint32(aS)+32)
bR= *_i32(a,uint32(n)+4)
if uint32(c)<=65535{goto X
}
if uint32(c)<=1114111{goto Y
}
bX= *_i32(a,uint32(n)+12)
D=bX-1
g:aT=1
aU=int32(*_u16(a,uint32(bR+D<<(uint(aT)%32))))
if 64511<uint32(aU){goto Z
}
aV=0
aa:E=aV
e:if uint32(l4)<uint32(E&255){goto b
}
aW= *_i32(a,uint32(l0)+16)
if uint32(f)<65536{goto ab
}
ab=2
ac:aX=ab<<1
*_i32(a,uint32(l0)+16)=aW+aX
bY= *_i32(a,uint32(l0)+32)
aY=aW
ad:h=aY-2
bZ=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(h+aX))=uint16(bZ)
if h!=bY{aY=h
goto ad
}
if 65535<uint32(f){goto ae
}
aZ=f
af: *_u16(a,uint32(h))=uint16(aZ)
a0=1
if uint32(l4)<=uint32(a0){goto ag
}
ah:if l2<=s{bp=a0
goto B
}
F=s
ai:a1=1
u=F+a1
v=int32(*_u16(a,uint32(l1+F<<(uint(a1)%32))))
if v&64512!=55296{b=v
o=u
goto h
}
if l2==u{b=v
o=u
goto h
}
a2=int32(*_u16(a,uint32(l1+u<<1)))
if a2&64512!=56320{b=v
o=u
goto h
}
b=v<<10+a2-56613888
o=F+2
h:if l2<=o{g=L
goto a
}
w= *_i32(a,uint32(l0))
if l3!=0{goto aj
}
if b&-1024==55296{K=1
goto n
}
j= *_i32(a,uint32(w)+32)
cc= *_i32(a,uint32(j)+4)
if uint32(b)<=65535{goto ak
}
if uint32(b)<=1114111{goto al
}
cm= *_i32(a,uint32(j)+12)
J=cm-1
i:ag=int32(*_u16(a,uint32(cc+J<<1)))
if uint32(ag)<64512{K=ag
goto n
}
g=int32(uint32(ag)>>1)
a:if uint32(b)<=65535{goto am
}
cu=Fn34547(m,l0,b,g&255,l6)
a=m.M
cv=m.ExcPending
if cv!=0{goto c
}
o:if o<l2{F=o
goto ai
}
goto k
r:bB=int32(*_u8(a,uint32(l0)+24))
if uint32(l4)<uint32(bB){goto W
}
goto s
t:at= *_i32(a,uint32(l0)+16)
au=at
av=at+l2<<1
goto v
w:W=T
aC=l1
goto y
z:d=W
e=aC
an:bD=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(d))=uint16(bD)
aD=2
bE=int32(*_u16(a,uint32(e+aD)))
*_u16(a,uint32(d+aD))=uint16(bE)
aE=4
bF=int32(*_u16(a,uint32(e+aE)))
*_u16(a,uint32(d+aE))=uint16(bF)
aF=6
bG=int32(*_u16(a,uint32(e+aF)))
*_u16(a,uint32(d+aF))=uint16(bG)
aG=8
bH=int32(*_u16(a,uint32(e+aG)))
*_u16(a,uint32(d+aG))=uint16(bH)
aH=10
bI=int32(*_u16(a,uint32(e+aH)))
*_u16(a,uint32(d+aH))=uint16(bI)
aI=12
bJ=int32(*_u16(a,uint32(e+aI)))
*_u16(a,uint32(d+aI))=uint16(bJ)
aJ=14
bK=int32(*_u16(a,uint32(e+aJ)))
*_u16(a,uint32(d+aJ))=uint16(bK)
aK=16
aL=d+aK
aM=e+aK
if aM!=l1+l2<<1{d=aL
e=aM
goto an
}
aN=aL
goto A
X:bS= *_i32(a,uint32(n))
bT=int32(*_u16(a,uint32(bS+int32(uint32(c)>>5)&134217726)))
D=bT+c&63
goto g
Y:bU= *_i32(a,uint32(n)+16)
if!(bU<=c){bW=Fn35190(m,n,c)
a=m.M
D=bW
goto g
}
bV= *_i32(a,uint32(n)+12)
D=bV-2
goto g
Z:aV=int32(uint32(aU)>>(uint(aT)%32))
goto aa
ab:ab=1
goto ac
ae:b0=f&1023|56320
*_u16(a,uint32(h+2))=uint16(b0)
aZ=int32(uint32(f)>>10)-10304
goto af
ag: *_i32(a,uint32(l0)+12)=h+ab<<1
goto ah
aj:i= *_i32(a,uint32(w)+32)
b1= *_i32(a,uint32(i)+4)
if uint32(b)<=65535{goto ao
}
if uint32(b)<=1114111{goto ap
}
cb= *_i32(a,uint32(i)+12)
H=cb-1
j:bc=1
bd=int32(*_u16(a,uint32(b1+H<<(uint(bc)%32))))
if 64511<uint32(bd){goto aq
}
be=0
ar:g=be
goto a
ao:b2= *_i32(a,uint32(i))
b3=int32(*_u16(a,uint32(b2+int32(uint32(b)>>5)&134217726)))
H=b3+b&63
goto j
ap:b4= *_i32(a,uint32(i)+16)
if b4<=b{goto as
}
G= *_i32(a,uint32(i))
b6=int32(*_u8(a,uint32(i)+22))
if b6!=0{goto at
}
a3=2040
au:b7=int32(*_u16(a,uint32(G+b>>14<<1+a3)))
a4=int32(*_i16(a,uint32(G+int32(uint32(b)>>8)&62+b7<<1)))
a5=a4&65535
ac=int32(uint32(b)>>4)
a6=ac&31
if 0<=a4{goto av
}
ad=1
a8=2
a9=G+a5&32767<<(uint(ad)%32)+ac&24<<(uint(ad)%32)+int32(uint32(a6)>>(uint(a8)%32))&6
b9=int32(*_u16(a,uint32(a9)))
ba=ac&7<<(uint(ad)%32)
ca=int32(*_u16(a,uint32(a9+ba)+2))
bb=b9<<(uint(ba+a8)%32)&196608|ca
aw:H=bb+b&15
goto j
as:b5= *_i32(a,uint32(i)+12)
H=b5-2
goto j
at:a3=128
goto au
av:a7=1
b8=int32(*_u16(a,uint32(G+a6<<(uint(a7)%32)+a5<<(uint(a7)%32))))
bb=b8
goto aw
aq:be=int32(uint32(bd)>>(uint(bc)%32))
goto ar
n:ah=0
cn=int32(*_u16(a,uint32(w)+14))
if uint32(K)<uint32(cn){g=ah
goto a
}
co=int32(*_u16(a,uint32(w)+22))
if uint32(co)<=uint32(K){g=ah
goto a
}
cp= *_i32(a,uint32(w)+36)
bo=cp+K&65534
cq=int32(*_u8(a,uint32(bo)))
if cq&128==0{g=ah
goto a
}
cr=int32(*_u8(a,uint32(bo-2)))
g=cr
goto a
ak:cd= *_i32(a,uint32(j))
ce=int32(*_u16(a,uint32(cd+int32(uint32(b)>>5)&134217726)))
J=ce+b&63
goto i
al:cf= *_i32(a,uint32(j)+16)
if cf<=b{goto ax
}
I= *_i32(a,uint32(j))
ch=int32(*_u8(a,uint32(j)+22))
if ch!=0{goto ay
}
bf=2040
az:ci=int32(*_u16(a,uint32(I+b>>14<<1+bf)))
bg=int32(*_i16(a,uint32(I+int32(uint32(b)>>8)&62+ci<<1)))
bh=bg&65535
ae=int32(uint32(b)>>4)
bi=ae&31
if 0<=bg{goto aA
}
af=1
bk=2
bl=I+bh&32767<<(uint(af)%32)+ae&24<<(uint(af)%32)+int32(uint32(bi)>>(uint(bk)%32))&6
ck=int32(*_u16(a,uint32(bl)))
bm=ae&7<<(uint(af)%32)
cl=int32(*_u16(a,uint32(bl+bm)+2))
bn=ck<<(uint(bm+bk)%32)&196608|cl
aB:J=bn+b&15
goto i
ax:cg= *_i32(a,uint32(j)+12)
J=cg-2
goto i
ay:bf=128
goto az
aA:bj=1
cj=int32(*_u16(a,uint32(I+bi<<(uint(bj)%32)+bh<<(uint(bj)%32))))
bn=cj
goto aB
am:cs=Fn34549(m,l0,b,g&255,l6)
a=m.M
ct=m.ExcPending
if ct!=0{goto c
}
goto o
goto o
}
func Fn35024(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,bc,d,D,t,c,P,p,aj,bd,be,bf,bg,bh,Q,R int32
var S,E,j,k,e,q,f,bi,g,o,ak,bj,bk,al,bl,am int32
var bm,bn,an,ao,bo,ap,bp,bq,u,T,aq,br,b,bs,U,ar int32
var as,at,au,bt,av,v,aw,V,ax,W,n,ay,X,Y,F,az int32
var G,w,aA,bu,aB,bv,bw,aC,bx,H,by,aD,bz,bA,aE,bB int32
var bC,bD,bE,bF,aF,bG,aG,bH,Z,I,aa,aH,aI,aJ,ab,bI int32
var bJ,aK,bK,bL,aL,bM,bN,bO,aM,aN,bP,ac,aO,aP,aQ,x int32
var bQ,r,aR,aS,bR,ad,bS,aT,bT,aU,aV,aW,aX,bU,ae,aY int32
var aZ,y,z,A,bV,bW,bX,bY,bZ,a0,i,l,h,s,a1,b0 int32
var a2,b1,b2,af,ag,b3,a3,a4,b4,a5,J,b5,a6,ah,a7,a8 int32
var b6,b7,b8,b9,ai,a9,ba,bb,B,K,L,N,O int32
C=0
bc=m.G0
d=bc-16
m.G0=d
D= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d)+8)=D
t= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(t)+8)
P=c+48
p= *_i32(a,uint32(l0)+12)
aj= *_i32(a,uint32(l0)+16)
bd= *_i32(a,uint32(c)+60)
if bd!=0{goto v
}
be=int32(*_u8(a,uint32(t)+36))
if be!=1{goto h
}
if uint32(p)<=uint32(D){goto h
}
bf= *_i32(a,uint32(l0)+20)
if uint32(bf)<=uint32(aj){goto h
}
bg=0
*_u8(a,uint32(t)+36)=uint8(bg)
bh=int32(*_u8(a,uint32(t)+37))
Q=bh
R=C
S=2
l:E=S
j=D
k=Q
e=aj
q=R
f=t
i:switch E{case 0:goto w
case 1:goto x
default:}
r=int32(*_u8(a,uint32(j)))
aR=r-33
if 93<uint32((k+223)&254){goto m
}
if 93<uint32(aR&255){goto m
}
aS=j+1
*_i32(a,uint32(d)+8)=aS
bR=int32(*_i8(a,uint32(c)+52))
ad=int32(*_i8(a,uint32(P+bR)))
if 32<=ad{goto y
}
aT=2
bT= *_i32(a,uint32(c+ad<<(uint(aT)%32)))
aU=k
aV=bT
aW=aT
aX=r
z: *_u8(a,uint32(d)+14)=uint8(aX)
*_u8(a,uint32(d)+13)=uint8(aU)
bU=Fn35162(m,aV,d+13,aW)
a=m.M
y=bU
z=aS
A=k<<8|r
j:bV=int32(*_i8(a,uint32(c)+52))
if bV<2{i=y
l=z
h=A
s=q
goto d
}
bW=int32(*_u8(a,uint32(c)+53))
*_u8(a,uint32(c)+52)=uint8(bW)
i=y
l=z
h=A
s=q
d:if uint32(i)<=65533{goto A
}
if 65536<=uint32(i){goto B
}
ai= *_i32(a,uint32(l0)+4)
if 256<=uint32(h){goto C
}
a9=1
ba=h
D: *_u8(a,uint32(ai)+37)=uint8(ba)
*_u8(a,uint32(ai)+36)=uint8(a9)
if i==65534{goto E
}
bb=12
F: *_i32(a,uint32(l1))=bb
B=l
e: *_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+16)=e
n:m.G0=d+16
return
v:Q=C
R=D
S=1
goto l
h:Q=C
R=C
S=0
goto l
f:E=0
j=K
k=L
e=N
q=O
goto i
G: *_i32(a,uint32(l1))=15
B=j
goto e
H:if aP<0{goto I
}
a0=o
J:i=a0
l=x
h=o
s=g
goto d
K:bX= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(bX)+37)=uint8(aP)
bY= *_i32(a,uint32(l0)+4)
bZ=1
*_u8(a,uint32(bY)+36)=uint8(bZ)
B=x
goto e
L:aP=base.I32_extend8_s(o)
aQ=0
*_u8(a,uint32(c)+68)=uint8(aQ)
x=g+1
*_i32(a,uint32(d)+8)=x
bQ=int32(*_u8(a,uint32(c)+52))
if bQ==aQ{goto H
}
if uint32(p)<=uint32(x){goto K
}
E=2
j=x
k=o
q=g
goto i
M:ac=0
*_i32(a,uint32(P))=ac
*_u16(a,uint32(P)+4)=uint16(ac)
*_u8(a,uint32(c)+68)=uint8(ac)
aO=g+1
*_i32(a,uint32(d)+8)=aO
i=o
l=aO
h=o
s=g
goto d
x:bq=int32(*_u8(a,uint32(f)+36))
u=d+8
T=0
aq= *_i32(a,uint32(u))
if uint32(p)<=uint32(aq){goto c
}
br=int32(*_u8(a,uint32(f)+36))
b= *_i32(a,uint32(f)+8)
bs= *_i32(a,uint32(b)+60)
U=aq
ar=bs
N:as=1
*_i32(a,uint32(u))=U+as
at=int32(*_u8(a,uint32(U)))
au=int32(*_i8(a,uint32(f)+36))
bt=au+as
*_u8(a,uint32(f)+36)=uint8(bt)
*_u8(a,uint32(au+(f+37)))=uint8(at)
av=int32(*_i8(a,uint32(at)+uint32(_consts[176])))
if av==0{goto O
}
v=ar<<5+av
aw=0
V=74
ax=aw
W=aw
P:n=(V+W)>>1
if n==ax{G=T
goto k
}
ay= *_i32(a,uint32(n<<2)+uint32(_consts[177]))
if ay<=v{goto Q
}
X=n
Y=W
R:if X!=Y{V=X
ax=n
W=Y
goto P
}
G=T
k: *_i32(a,uint32(b)+60)=G
g: *_i32(a,uint32(l1))=18
S:Z=int32(*_i8(a,uint32(f)+36))
if Z<2{goto c
}
I=base.I32_extend8_s(Z-br)
aa=base.I32_extend8_s(Z-1)
if aa<=I{goto T
}
aH=I-aa
*_u8(a,uint32(f)+254)=uint8(aH)
aI=0
aJ=aI-base.I32_extend8_s(aH)
if aJ==aI{ab=I
goto o
}
base.MemoryCopy(m,f+222,f+38,aJ)
ab=I
o:bI=1
*_u8(a,uint32(f)+36)=uint8(bI)
bJ= *_i32(a,uint32(u))
*_i32(a,uint32(u))=bJ-ab
c:aK= *_i32(a,uint32(l1))
bK= *_i32(a,uint32(c)+60)
if bK!=0{goto p
}
if aK<=0{goto U
}
V:bO= *_i32(a,uint32(d)+8)
aN=bO
W: *_i32(a,uint32(l0)+8)=aN
*_i32(a,uint32(l0)+16)=e
bP=0
*_u8(a,uint32(c)+68)=uint8(bP)
goto n
w:if uint32(p)<=uint32(j){B=j
goto e
}
bi= *_i32(a,uint32(l0)+20)
g=j
X:if uint32(bi)<=uint32(e){goto G
}
o=int32(*_u8(a,uint32(g)))
switch o-10{case 0,3:goto M
default:goto L
case 4:goto Y
case 5:goto Z
case 17:}
*_i32(a,uint32(d)+8)=g
bp= *_i32(a,uint32(l0)+4)
E=1
k=o
q=g
f=bp
goto i
aa:bo=0
*_u8(a,uint32(c)+68)=uint8(bo)
ap=g+1
*_i32(a,uint32(d)+8)=ap
i=65535
l=ap
h=14
s=g
goto d
ab:B=p
goto e
q:ao=g+1
if ao!=p{g=ao
goto X
}
goto ab
Y:bn=int32(*_u8(a,uint32(c)+49))
if bn==0{goto aa
}
an=1
*_u8(a,uint32(c)+68)=uint8(an)
*_u8(a,uint32(c)+52)=uint8(an)
goto q
Z:ak=0
*_u8(a,uint32(c)+52)=uint8(ak)
bj=int32(*_u8(a,uint32(c)+68))
if bj==ak{goto q
}
*_i32(a,uint32(l1))=18
bk=0
*_u8(a,uint32(c)+68)=uint8(bk)
al= *_i32(a,uint32(l0)+4)
bl=15
*_u8(a,uint32(al)+37)=uint8(bl)
*_i32(a,uint32(al)+256)=2
*_i32(a,uint32(l0)+16)=e
am=1
*_i32(a,uint32(l0)+8)=g+am
bm= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(bm)+36)=uint8(am)
goto n
r:switch int32(1){case 0:goto ac
case 1:goto ad
default:}
w=int32(*_u8(a,uint32(n)+uint32(_consts[178])))
aA=base.I32_extend8_s(w)
switch w-1{case 0,1:goto ae
case 2,3,4,5,6,7,8,9,10,11,12,13,14:goto af
case 15:goto ag
default:}
if w==255{goto b
}
af:bF= *_i32(a,uint32(b)+64)
aF=1
bG=int32(*_u16(a,uint32(bF<<(uint(aF)%32))+uint32(_consts[179])))
if int32(uint32(bG)>>(uint(aA)%32))&aF==0{goto b
}
*_u8(a,uint32(b)+48)=uint8(w)
a:aG= *_i32(a,uint32(l1))
if aG<=0{goto ah
}
switch aG-18{case 0:goto S
case 1:goto s
default:goto c
}
ai: *_i32(a,uint32(b)+60)=0
goto r
aj: *_i32(a,uint32(b)+60)=v
if F==0{goto c
}
if F==255{goto g
}
goto r
ak:G=v
goto k
O:G=T
goto k
al:F=int32(*_u8(a,uint32(n)+uint32(_consts[180])))
if uint32(F-1)<2{goto ai
}
if F!=255{goto am
}
goto ak
Q:if v<=ay{goto al
}
X=V
Y=n
goto R
am:az= *_i32(a,uint32(u))
if uint32(p)<=uint32(az){goto aj
}
U=az
ar=v
goto N
s: *_i32(a,uint32(f)+256)=0
goto c
b: *_i32(a,uint32(l1))=19
goto s
ac:if n!=48{goto b
}
goto a
ad:H=int32(*_u8(a,uint32(n)+uint32(_consts[181])))
switch H-1{case 0,32:goto t
case 1:goto an
case 2,3,4,5,6,7,8,9,10,11,12,13,14,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto ao
case 15:goto ap
case 16:goto aq
case 33:goto ar
default:}
if H==255{goto b
}
ao:bE= *_i32(a,uint32(b)+64)
if bE==0{goto b
}
*_u8(a,uint32(b)+51)=uint8(H)
goto a
ae:bw= *_i32(a,uint32(b)+64)
aC=1
bx=int32(*_u16(a,uint32(bw<<(uint(aC)%32))+uint32(_consts[179])))
if int32(uint32(bx)>>(uint(aA)%32))&aC==0{goto b
}
*_u8(a,uint32(b)+50)=uint8(w)
goto a
ag:bu=int32(*_u8(a,uint32(b)+50))
if bu==0{goto g
}
aB=int32(*_i8(a,uint32(b)+52))
if aB<=1{goto as
}
at:bv=2
*_u8(a,uint32(b)+52)=uint8(bv)
goto a
as: *_u8(a,uint32(b)+53)=uint8(aB)
goto at
ar:bD=34
*_u8(a,uint32(b)+50)=uint8(bD)
goto a
t: *_u8(a,uint32(b)+49)=uint8(H)
goto a
an:bC= *_i32(a,uint32(b)+64)
if bC==0{goto b
}
goto t
aq:bA=int32(*_u8(a,uint32(b)+51))
if bA==0{goto g
}
aE=int32(*_i8(a,uint32(b)+52))
if aE<=1{goto au
}
av:bB=3
*_u8(a,uint32(b)+52)=uint8(bB)
goto a
ap:by=int32(*_u8(a,uint32(b)+50))
if by==0{goto g
}
aD=int32(*_i8(a,uint32(b)+52))
if aD<=1{goto aw
}
ax:bz=2
*_u8(a,uint32(b)+52)=uint8(bz)
goto a
aw: *_u8(a,uint32(b)+53)=uint8(aD)
goto ax
au: *_u8(a,uint32(b)+53)=uint8(aE)
goto av
ah:bH=0
*_u8(a,uint32(f)+36)=uint8(bH)
goto c
T:ab=aa
goto o
p:aM= *_i32(a,uint32(d)+8)
if aK<=0{K=aM
L=k
N=e
O=q
goto f
}
aN=aM
goto W
U:bL=int32(*_u8(a,uint32(c)+68))
if bL==0{goto p
}
*_i32(a,uint32(l1))=18
aL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aL)+256)=2
bM= *_i32(a,uint32(d)+8)
bN=bq+(bM-q)
*_u8(a,uint32(aL)+36)=uint8(bN)
goto V
m:ae=65535
if uint32(aR&255)<94{y=ae
z=j
A=k
goto j
}
if int32(1)<<(uint(r)%32)&134266880!=0{goto ay
}
aY=0
az:if aY!=0{y=ae
z=j
A=k
goto j
}
aZ=j+1
*_i32(a,uint32(d)+8)=aZ
y=ae
z=aZ
A=k<<8|r|65536
goto j
y: *_u8(a,uint32(d)+15)=uint8(r)
bS= *_i32(a,uint32(c)+12)
aU=ad+96
aV=bS
aW=3
aX=k
goto z
ay:aY=base.B2i32(uint32(r)<=31)
goto az
I:a0=65535
goto J
A:a1= *_i32(a,uint32(l0)+24)
if a1!=0{goto aA
}
aB: *_u16(a,uint32(e))=uint16(i)
K=l
L=h
N=e+2
O=s
goto f
aA:b0= *_i32(a,uint32(l0)+16)
if uint32(h)<256{goto aC
}
a2= -2
aD:b1= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(a1+(e-b0)<<1))=a2+l-b1
goto aB
aC:a2= -1
goto aD
B:b2=int32(uint32(i+67043328)>>10)-10240
*_u16(a,uint32(e))=uint16(b2)
af= *_i32(a,uint32(l0)+24)
if af==0{goto aE
}
a3= *_i32(a,uint32(l0)+16)
if uint32(h)<256{goto aF
}
a4= -2
aG:b4= *_i32(a,uint32(l0)+8)
a5=a4+l-b4
*_i32(a,uint32(af+(e-a3)<<1))=a5
J=e+2
b5= *_i32(a,uint32(l0)+20)
if uint32(J)<uint32(b5){goto aH
}
a6=J
aI:ah= *_i32(a,uint32(l0)+4)
a7=int32(*_i8(a,uint32(ah)+65))
a8=1
b6=a7+a8
*_u8(a,uint32(ah)+65)=uint8(b6)
b7=i&1023|56320
*_u16(a,uint32(ah+a7<<(uint(a8)%32)+116))=uint16(b7)
K=l
L=h
N=a6
O=s
goto f
u:K=l
L=h
N=e+4
O=s
goto f
aH:b9=i&1023|56320
*_u16(a,uint32(J))=uint16(b9)
*_i32(a,uint32(af+(J-a3)<<1))=a5
goto u
aJ:b8=i&1023|56320
*_u16(a,uint32(ag))=uint16(b8)
goto u
aE:ag=e+2
b3= *_i32(a,uint32(l0)+20)
if uint32(ag)<uint32(b3){goto aJ
}
a6=ag
goto aI
aF:a4= -1
goto aG
C: *_u8(a,uint32(ai)+38)=uint8(h)
a9=2
ba=int32(uint32(h)>>8)
goto D
E:bb=10
goto F
}
func Fn35195(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ao,aS,aT,aU,w,aV,aW,K,L,aX,aY,aZ,n,a0,a1,ap int32
var aq,a2,a3,c,ar,as,d,N,x,y,z,A,O,at,au,av int32
var aw,ax,a4,o,a5,ay,P,a6,B,h,az,aA,aB,Q,R,e int32
var S,C,p,i,j,a7,T,aC,a8,aD,aE,a9,k,ba,aF,U int32
var D,V,bb,bc,bd,b,be,bf,bg,aG,W,bh,X,bi,bj,q int32
var r,s,aH,aI,aJ,Y,l,Z,aa,ab,ac,ad,bk,bl,bm,g int32
var bn,bo,bp,aK,ae,aL,aM,aN,aO,aP,E,F,G,H,I,aQ int32
var t,af,ag,ah,J,ai,bq,br,aj,ak,bs,bt,bu,f,al,bv int32
var am,bw,bx,an,aR,u,v,by int32
_,_=bh,bv
ao=0
aS=m.G0
aT=m.G4
if aS-aT<65536{goto r
}
aU=m.G0
m.G0=aU-32
if 1114111<uint32(l1){u= -1
goto b
}
w=int32(*_u8(a,uint32(l0)+23))
aV= *_i32(a,uint32(l0)+16)
if aV<=l1{goto s
}
aq= *_i32(a,uint32(l0)+36)
if l2!=0{goto t
}
c=aq
u:ar= *_i32(a,uint32(l0))
as= -1
d=l1
N=as
x=ao
y=ao
z=c
A=as
v:O=int32(*_u8(a,uint32(l0)+22))
if 65535<d{goto i
}
if O&255!=0{goto w
}
at=0
x:if at!=0{goto i
}
au=64
if O&255!=0{goto y
}
av=1024
z:B=0
h=au
az=A
aA=av
aB=d>>6
A:Q=1
R=h-Q
e=d
S=N
C=x
p=y
i=z
j=aB
B:if uint32(B)<=32767{goto C
}
T=1
aC=ar+B&32767<<(uint(Q)%32)+j&2147483640<<(uint(T)%32)+j>>3<<(uint(T)%32)
a8=int32(*_u16(a,uint32(aC)))
aD=j<<(uint(T)%32)&14
aE=2
a9=int32(*_u16(a,uint32(aC+aD+aE)))
k=a8<<(uint(aD+aE)%32)&196608|a9
D:if k!=S{goto j
}
if e-l1<h{goto j
}
E=e+h
F=S
G=C
H=p
I=i
k:aQ=j+1
if aQ<aA{e=E
S=F
C=G
p=H
i=I
j=aQ
goto B
}
t=E
af=F
ag=G
ah=H
J=I
ai=az
l:bq= *_i32(a,uint32(l0)+16)
if t<bq{d=t
N=af
x=ag
y=ah
z=J
A=ai
goto v
}
br= *_i32(a,uint32(l0)+12)
aj=br-2
ak= *_i32(a,uint32(l0)+4)
switch w{case 0:goto E
case 1:goto F
case 2:goto G
default:f= -1
}
d:al= *_i32(a,uint32(l0)+36)
bv=base.B2i32(f==al)
if f==al{goto H
}
am=f
I:if l2==0{an=am
goto m
}
if f==al{an=am
goto m
}
bw=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,f)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
an=bw
m:if an==J{goto J
}
aR=t-1
K:u=aR
b:v=u
c:by=m.G0
m.G0=by+32
return v
r:base.Wasm_trap_unreachable()
for{}
s:if l3==0{u=1114111
goto b
}
aW= *_i32(a,uint32(l0)+12)
K=aW-2
L= *_i32(a,uint32(l0)+4)
switch w{case 0:goto L
case 1:goto M
case 2:goto N
default:n= -1
}
e:if l2!=0{goto O
}
ap=n
P: *_i32(a,uint32(l3))=ap
v=1114111
goto c
N:aZ=int32(*_u8(a,uint32(L+K)))
n=aZ
goto e
M:aY= *_i32(a,uint32(L+K<<2))
n=aY
goto e
L:aX=int32(*_u16(a,uint32(L+K<<1)))
n=aX
goto e
O:a0=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,n)
a=m.M
a1=m.ExcPending
if a1==0{ap=a0
goto P
}
a:return 0
t:a2=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,aq)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=a2
goto u
i:aw= *_i32(a,uint32(l0))
if O&255!=0{goto Q
}
ax=2040
R:a4=int32(*_u16(a,uint32(aw+int32(uint32(d)>>13)&524286+ax)))
o=int32(*_u16(a,uint32(aw+int32(uint32(d)>>8)&62+a4<<1)))
if A!=o{goto n
}
if d-l1<512{goto n
}
t=d+512
af=N
ag=x
ah=y
J=z
ai=A
goto l
w:at=base.B2i32(4096<=d)
goto x
y:av=au
goto z
n:a5=int32(*_u16(a,uint32(l0)+30))
if a5==o{goto S
}
B=o
h=16
az=o
aA=32
aB=int32(uint32(d)>>4)&31
goto A
Q:ax=128
goto R
S:if x&1!=0{goto T
}
ay= *_i32(a,uint32(l0)+36)
if l3==0{P=ay
goto o
}
*_i32(a,uint32(l3))=c
P=ay
o:a6= *_i32(a,uint32(l0)+32)
t=d&-512+512
af=a6
ag=1
ah=P
J=c
ai=o
goto l
T:if c==z{P=y
goto o
}
v=d-1
goto c
j:ba= *_i32(a,uint32(l0)+32)
if ba==k{goto U
}
D=k+e&R
V= *_i32(a,uint32(l0)+4)
switch w{case 0:goto V
case 1:goto W
case 2:goto X
default:b= -1
}
f:if C&1!=0{goto Y
}
W= *_i32(a,uint32(l0)+36)
bh=base.B2i32(b==W)
if b==W{goto Z
}
X=b
aa:if l2==0{q=X
goto p
}
if b==W{q=X
goto p
}
bi=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
q=bi
p:if l3==0{r=b
s=q
goto g
}
*_i32(a,uint32(l3))=q
r=b
s=q
g:aH=1
aI=e+aH
if aI&R==0{goto ab
}
aJ=1
Y=D+aJ
l=e
Z=Y
aa=Y<<2
ab=r
ac=Y<<(uint(aJ)%32)
ac:ad= *_i32(a,uint32(l0)+4)
switch w{case 0:goto ad
case 1:goto ae
case 2:goto af
default:g= -1
}
h:if g!=ab{goto ag
}
ae=ab
ah:aL=1
aM=2
if(l+aM)&R!=0{l=l+aL
Z=Z+aL
aa=aa+4
ab=ae
ac=ac+aM
goto ac
}
aN=l+2
aO=1
aP=ae
ai:E=aN
F=k
G=aO
H=aP
I=s
goto k
C:a7=int32(*_u16(a,uint32(ar+B<<(uint(Q)%32)+j<<1)))
k=a7
goto D
U:if C&1!=0{goto aj
}
aF= *_i32(a,uint32(l0)+36)
if l3==0{U=aF
goto q
}
*_i32(a,uint32(l3))=c
U=aF
q:E=(e+h)&(0-h)
F=k
G=1
H=U
I=c
goto k
aj:if c==i{U=p
goto q
}
v=e-1
goto c
X:bd=int32(*_u8(a,uint32(D+V)))
b=bd
goto f
W:bc= *_i32(a,uint32(V+D<<2))
b=bc
goto f
V:bb=int32(*_u16(a,uint32(V+D<<1)))
b=bb
goto f
Y:if p==b{goto ak
}
if l2!=0{goto al
}
am:v=e-1
goto c
ak:r=p
s=i
goto g
al:be= *_i32(a,uint32(l0)+36)
if be!=b{goto an
}
aG=c
ao:if aG==i{r=b
s=i
goto g
}
goto am
an:bf=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
aG=bf
goto ao
Z:X=c
goto aa
ab:aN=aI
aO=aH
aP=r
goto ai
af:bm=int32(*_u8(a,uint32(Z+ad)))
g=bm
goto h
ae:bl= *_i32(a,uint32(aa+ad))
g=bl
goto h
ad:bk=int32(*_u16(a,uint32(ad+ac)))
g=bk
goto h
ag:if l2==0{u=l
goto b
}
bn= *_i32(a,uint32(l0)+36)
if bn!=g{goto ap
}
aK=c
aq:if aK!=s{u=l
goto b
}
ae=g
goto ah
ap:bo=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,0,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aK=bo
goto aq
G:bu=int32(*_u8(a,uint32(aj+ak)))
f=bu
goto d
F:bt= *_i32(a,uint32(ak+aj<<2))
f=bt
goto d
E:bs=int32(*_u16(a,uint32(ak+aj<<1)))
f=bs
goto d
H:am=c
goto I
J:aR=1114111
goto K
}
func Fn36884(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32){a:=m.M
var aU,b,aV,aW,aX,aM,i,aY,j,k,l,n,aN,o,p,q int32
var aZ,r,s,c,a0,t,u,a1,v,w,a2,x,y,z,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,A,B int32
var C,bj,D,E,d,bk,F,G,bl,H,I,bm,J,K,L,bn int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,N int32
var O,P,bD,Q,R,e,bE,S,T,bF,U,V,bG,W,X,Y int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var Z,aa,ab,bX,ac,ad,f,bY,ae,af,bZ,ag,ah,b0,ai,aj int32
var ak,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,al,am,an,ch,ao,ap,g,ci,aq,ar,cj,as,at,ck,au int32
var av,aw,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,ax,ay,cB,az,aA,h,cC,aB,aC,cD,aD,aE,cE,aF int32
var aG,aH,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,cV,aI,cW,aJ,cX,aK,cY,aL,aO,cZ,c0,c1,c2,c3 int32
var c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj int32
var aP,dk,dl,aQ,dm,dn,aR,do,dp,aS,dq,dr,ds,dt,du,dv int32
var dw,dx,dy,dz,dA,dB,dC int32
var aT,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR int64
var dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7 int64
var d8,d9,ea,eb,ec int64
aU=m.G0
b=aU-224
m.G0=b
aV= *_i32(a,uint32(l4+60))
aT=29
aW= *_i32(a,uint32(l4+52))
aX= *_i32(a,uint32(l4+56))
aM=3
i=l4+48
aY= *_i32(a,uint32(i))
j=l4+16
k=l4+32
l=l4- -64
n=l4+80
aN=7
for{dD= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+216)=dD
dE= *_i64(a,uint32(n))
*_i64(a,uint32(b)+208)=dE
dF= *_i64(a,uint32(l))
*_i64(a,uint32(b)+176)=dF
dG= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+184)=dG
dH= *_i64(a,uint32(n))
*_i64(a,uint32(b)+160)=dH
dI= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+168)=dI
o=b+192
p=b+176
q=b+160
aZ= *_i32(a,uint32(q))
r= *_i32(a,uint32(p)+12)
s=22
c=1020
a0= *_i32(a,uint32(int32(uint32(r)>>(uint(s)%32))&c)+uint32(_consts[182]))
t= *_i32(a,uint32(p)+8)
u=14
a1= *_i32(a,uint32(int32(uint32(t)>>(uint(u)%32))&c)+uint32(_consts[183]))
v= *_i32(a,uint32(p)+4)
w=6
a2= *_i32(a,uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[184]))
x= *_i32(a,uint32(p))
y=255
z=2
a3= *_i32(a,uint32(x&y<<(uint(z)%32))+uint32(_consts[185]))
*_i32(a,uint32(o))=aZ^(a0^(a1^(a2^a3)))
a4= *_i32(a,uint32(q)+4)
a5= *_i32(a,uint32(int32(uint32(x)>>(uint(s)%32))&c)+uint32(_consts[182]))
a6= *_i32(a,uint32(int32(uint32(r)>>(uint(u)%32))&c)+uint32(_consts[183]))
a7= *_i32(a,uint32(int32(uint32(t)>>(uint(w)%32))&c)+uint32(_consts[184]))
a8= *_i32(a,uint32(v&y<<(uint(z)%32))+uint32(_consts[185]))
*_i32(a,uint32(o)+4)=a4^(a5^(a6^(a7^a8)))
a9= *_i32(a,uint32(q)+8)
ba= *_i32(a,uint32(int32(uint32(v)>>(uint(s)%32))&c)+uint32(_consts[182]))
bb= *_i32(a,uint32(int32(uint32(x)>>(uint(u)%32))&c)+uint32(_consts[183]))
bc= *_i32(a,uint32(int32(uint32(r)>>(uint(w)%32))&c)+uint32(_consts[184]))
bd= *_i32(a,uint32(t&y<<(uint(z)%32))+uint32(_consts[185]))
*_i32(a,uint32(o)+8)=a9^(ba^(bb^(bc^bd)))
be= *_i32(a,uint32(q)+12)
bf= *_i32(a,uint32(int32(uint32(t)>>(uint(s)%32))&c)+uint32(_consts[182]))
bg= *_i32(a,uint32(int32(uint32(v)>>(uint(u)%32))&c)+uint32(_consts[183]))
bh= *_i32(a,uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[184]))
bi= *_i32(a,uint32(r&y<<(uint(z)%32))+uint32(_consts[185]))
*_i32(a,uint32(o)+12)=be^(bf^(bg^(bh^bi)))
dJ= *_i64(a,uint32(b)+200)
*_i64(a,uint32(n)+8)=dJ
dK= *_i64(a,uint32(b)+192)
*_i64(a,uint32(n))=dK
dL= *_i64(a,uint32(i))
*_i64(a,uint32(b)+144)=dL
dM= *_i64(a,uint32(i)+8)
*_i64(a,uint32(b)+152)=dM
dN= *_i64(a,uint32(l))
*_i64(a,uint32(b)+128)=dN
dO= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+136)=dO
A=b+192
B=b+144
C=b+128
bj= *_i32(a,uint32(C))
D= *_i32(a,uint32(B)+12)
E=22
d=1020
bk= *_i32(a,uint32(int32(uint32(D)>>(uint(E)%32))&d)+uint32(_consts[182]))
F= *_i32(a,uint32(B)+8)
G=14
bl= *_i32(a,uint32(int32(uint32(F)>>(uint(G)%32))&d)+uint32(_consts[183]))
H= *_i32(a,uint32(B)+4)
I=6
bm= *_i32(a,uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[184]))
J= *_i32(a,uint32(B))
K=255
L=2
bn= *_i32(a,uint32(J&K<<(uint(L)%32))+uint32(_consts[185]))
*_i32(a,uint32(A))=bj^(bk^(bl^(bm^bn)))
bo= *_i32(a,uint32(C)+4)
bp= *_i32(a,uint32(int32(uint32(J)>>(uint(E)%32))&d)+uint32(_consts[182]))
bq= *_i32(a,uint32(int32(uint32(D)>>(uint(G)%32))&d)+uint32(_consts[183]))
br= *_i32(a,uint32(int32(uint32(F)>>(uint(I)%32))&d)+uint32(_consts[184]))
bs= *_i32(a,uint32(H&K<<(uint(L)%32))+uint32(_consts[185]))
*_i32(a,uint32(A)+4)=bo^(bp^(bq^(br^bs)))
bt= *_i32(a,uint32(C)+8)
bu= *_i32(a,uint32(int32(uint32(H)>>(uint(E)%32))&d)+uint32(_consts[182]))
bv= *_i32(a,uint32(int32(uint32(J)>>(uint(G)%32))&d)+uint32(_consts[183]))
bw= *_i32(a,uint32(int32(uint32(D)>>(uint(I)%32))&d)+uint32(_consts[184]))
bx= *_i32(a,uint32(F&K<<(uint(L)%32))+uint32(_consts[185]))
*_i32(a,uint32(A)+8)=bt^(bu^(bv^(bw^bx)))
by= *_i32(a,uint32(C)+12)
bz= *_i32(a,uint32(int32(uint32(F)>>(uint(E)%32))&d)+uint32(_consts[182]))
bA= *_i32(a,uint32(int32(uint32(H)>>(uint(G)%32))&d)+uint32(_consts[183]))
bB= *_i32(a,uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[184]))
bC= *_i32(a,uint32(D&K<<(uint(L)%32))+uint32(_consts[185]))
*_i32(a,uint32(A)+12)=by^(bz^(bA^(bB^bC)))
dP= *_i64(a,uint32(b)+200)
*_i64(a,uint32(l)+8)=dP
dQ= *_i64(a,uint32(b)+192)
*_i64(a,uint32(l))=dQ
dR= *_i64(a,uint32(k))
*_i64(a,uint32(b)+112)=dR
dS= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+120)=dS
dT= *_i64(a,uint32(i))
*_i64(a,uint32(b)+96)=dT
dU= *_i64(a,uint32(i)+8)
*_i64(a,uint32(b)+104)=dU
N=b+192
O=b+112
P=b+96
bD= *_i32(a,uint32(P))
Q= *_i32(a,uint32(O)+12)
R=22
e=1020
bE= *_i32(a,uint32(int32(uint32(Q)>>(uint(R)%32))&e)+uint32(_consts[182]))
S= *_i32(a,uint32(O)+8)
T=14
bF= *_i32(a,uint32(int32(uint32(S)>>(uint(T)%32))&e)+uint32(_consts[183]))
U= *_i32(a,uint32(O)+4)
V=6
bG= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[184]))
W= *_i32(a,uint32(O))
X=255
Y=2
bH= *_i32(a,uint32(W&X<<(uint(Y)%32))+uint32(_consts[185]))
*_i32(a,uint32(N))=bD^(bE^(bF^(bG^bH)))
bI= *_i32(a,uint32(P)+4)
bJ= *_i32(a,uint32(int32(uint32(W)>>(uint(R)%32))&e)+uint32(_consts[182]))
bK= *_i32(a,uint32(int32(uint32(Q)>>(uint(T)%32))&e)+uint32(_consts[183]))
bL= *_i32(a,uint32(int32(uint32(S)>>(uint(V)%32))&e)+uint32(_consts[184]))
bM= *_i32(a,uint32(U&X<<(uint(Y)%32))+uint32(_consts[185]))
*_i32(a,uint32(N)+4)=bI^(bJ^(bK^(bL^bM)))
bN= *_i32(a,uint32(P)+8)
bO= *_i32(a,uint32(int32(uint32(U)>>(uint(R)%32))&e)+uint32(_consts[182]))
bP= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&e)+uint32(_consts[183]))
bQ= *_i32(a,uint32(int32(uint32(Q)>>(uint(V)%32))&e)+uint32(_consts[184]))
bR= *_i32(a,uint32(S&X<<(uint(Y)%32))+uint32(_consts[185]))
*_i32(a,uint32(N)+8)=bN^(bO^(bP^(bQ^bR)))
bS= *_i32(a,uint32(P)+12)
bT= *_i32(a,uint32(int32(uint32(S)>>(uint(R)%32))&e)+uint32(_consts[182]))
bU= *_i32(a,uint32(int32(uint32(U)>>(uint(T)%32))&e)+uint32(_consts[183]))
bV= *_i32(a,uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[184]))
bW= *_i32(a,uint32(Q&X<<(uint(Y)%32))+uint32(_consts[185]))
*_i32(a,uint32(N)+12)=bS^(bT^(bU^(bV^bW)))
dV= *_i64(a,uint32(b)+200)
*_i64(a,uint32(i)+8)=dV
dW= *_i64(a,uint32(b)+192)
*_i64(a,uint32(i))=dW
dX= *_i64(a,uint32(j))
*_i64(a,uint32(b)+80)=dX
dY= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+88)=dY
dZ= *_i64(a,uint32(k))
*_i64(a,uint32(b)+64)=dZ
d0= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+72)=d0
Z=b+192
aa=b+80
ab=b- -64
bX= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(aa)+12)
ad=22
f=1020
bY= *_i32(a,uint32(int32(uint32(ac)>>(uint(ad)%32))&f)+uint32(_consts[182]))
ae= *_i32(a,uint32(aa)+8)
af=14
bZ= *_i32(a,uint32(int32(uint32(ae)>>(uint(af)%32))&f)+uint32(_consts[183]))
ag= *_i32(a,uint32(aa)+4)
ah=6
b0= *_i32(a,uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[184]))
ai= *_i32(a,uint32(aa))
aj=255
ak=2
b1= *_i32(a,uint32(ai&aj<<(uint(ak)%32))+uint32(_consts[185]))
*_i32(a,uint32(Z))=bX^(bY^(bZ^(b0^b1)))
b2= *_i32(a,uint32(ab)+4)
b3= *_i32(a,uint32(int32(uint32(ai)>>(uint(ad)%32))&f)+uint32(_consts[182]))
b4= *_i32(a,uint32(int32(uint32(ac)>>(uint(af)%32))&f)+uint32(_consts[183]))
b5= *_i32(a,uint32(int32(uint32(ae)>>(uint(ah)%32))&f)+uint32(_consts[184]))
b6= *_i32(a,uint32(ag&aj<<(uint(ak)%32))+uint32(_consts[185]))
*_i32(a,uint32(Z)+4)=b2^(b3^(b4^(b5^b6)))
b7= *_i32(a,uint32(ab)+8)
b8= *_i32(a,uint32(int32(uint32(ag)>>(uint(ad)%32))&f)+uint32(_consts[182]))
b9= *_i32(a,uint32(int32(uint32(ai)>>(uint(af)%32))&f)+uint32(_consts[183]))
ca= *_i32(a,uint32(int32(uint32(ac)>>(uint(ah)%32))&f)+uint32(_consts[184]))
cb= *_i32(a,uint32(ae&aj<<(uint(ak)%32))+uint32(_consts[185]))
*_i32(a,uint32(Z)+8)=b7^(b8^(b9^(ca^cb)))
cc= *_i32(a,uint32(ab)+12)
cd= *_i32(a,uint32(int32(uint32(ae)>>(uint(ad)%32))&f)+uint32(_consts[182]))
ce= *_i32(a,uint32(int32(uint32(ag)>>(uint(af)%32))&f)+uint32(_consts[183]))
cf= *_i32(a,uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[184]))
cg= *_i32(a,uint32(ac&aj<<(uint(ak)%32))+uint32(_consts[185]))
*_i32(a,uint32(Z)+12)=cc^(cd^(ce^(cf^cg)))
d1= *_i64(a,uint32(b)+200)
*_i64(a,uint32(k)+8)=d1
d2= *_i64(a,uint32(b)+192)
*_i64(a,uint32(k))=d2
d3= *_i64(a,uint32(l4))
*_i64(a,uint32(b)+48)=d3
d4= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+56)=d4
d5= *_i64(a,uint32(j))
*_i64(a,uint32(b)+32)=d5
d6= *_i64(a,uint32(j)+8)
*_i64(a,uint32(b)+40)=d6
al=b+192
am=b+48
an=b+32
ch= *_i32(a,uint32(an))
ao= *_i32(a,uint32(am)+12)
ap=22
g=1020
ci= *_i32(a,uint32(int32(uint32(ao)>>(uint(ap)%32))&g)+uint32(_consts[182]))
aq= *_i32(a,uint32(am)+8)
ar=14
cj= *_i32(a,uint32(int32(uint32(aq)>>(uint(ar)%32))&g)+uint32(_consts[183]))
as= *_i32(a,uint32(am)+4)
at=6
ck= *_i32(a,uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[184]))
au= *_i32(a,uint32(am))
av=255
aw=2
cl= *_i32(a,uint32(au&av<<(uint(aw)%32))+uint32(_consts[185]))
*_i32(a,uint32(al))=ch^(ci^(cj^(ck^cl)))
cm= *_i32(a,uint32(an)+4)
cn= *_i32(a,uint32(int32(uint32(au)>>(uint(ap)%32))&g)+uint32(_consts[182]))
co= *_i32(a,uint32(int32(uint32(ao)>>(uint(ar)%32))&g)+uint32(_consts[183]))
cp= *_i32(a,uint32(int32(uint32(aq)>>(uint(at)%32))&g)+uint32(_consts[184]))
cq= *_i32(a,uint32(as&av<<(uint(aw)%32))+uint32(_consts[185]))
*_i32(a,uint32(al)+4)=cm^(cn^(co^(cp^cq)))
cr= *_i32(a,uint32(an)+8)
cs= *_i32(a,uint32(int32(uint32(as)>>(uint(ap)%32))&g)+uint32(_consts[182]))
ct= *_i32(a,uint32(int32(uint32(au)>>(uint(ar)%32))&g)+uint32(_consts[183]))
cu= *_i32(a,uint32(int32(uint32(ao)>>(uint(at)%32))&g)+uint32(_consts[184]))
cv= *_i32(a,uint32(aq&av<<(uint(aw)%32))+uint32(_consts[185]))
*_i32(a,uint32(al)+8)=cr^(cs^(ct^(cu^cv)))
cw= *_i32(a,uint32(an)+12)
cx= *_i32(a,uint32(int32(uint32(aq)>>(uint(ap)%32))&g)+uint32(_consts[182]))
cy= *_i32(a,uint32(int32(uint32(as)>>(uint(ar)%32))&g)+uint32(_consts[183]))
cz= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[184]))
cA= *_i32(a,uint32(ao&av<<(uint(aw)%32))+uint32(_consts[185]))
*_i32(a,uint32(al)+12)=cw^(cx^(cy^(cz^cA)))
d7= *_i64(a,uint32(b)+200)
*_i64(a,uint32(j)+8)=d7
d8= *_i64(a,uint32(b)+192)
*_i64(a,uint32(j))=d8
d9= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+16)=d9
ea= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+24)=ea
eb= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=eb
ec= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+8)=ec
ax=b+192
ay=b+16
cB= *_i32(a,uint32(b))
az= *_i32(a,uint32(ay)+12)
aA=22
h=1020
cC= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&h)+uint32(_consts[182]))
aB= *_i32(a,uint32(ay)+8)
aC=14
cD= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&h)+uint32(_consts[183]))
aD= *_i32(a,uint32(ay)+4)
aE=6
cE= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&h)+uint32(_consts[184]))
aF= *_i32(a,uint32(ay))
aG=255
aH=2
cF= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[185]))
*_i32(a,uint32(ax))=cB^(cC^(cD^(cE^cF)))
cG= *_i32(a,uint32(b)+4)
cH= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&h)+uint32(_consts[182]))
cI= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&h)+uint32(_consts[183]))
cJ= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&h)+uint32(_consts[184]))
cK= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[185]))
*_i32(a,uint32(ax)+4)=cG^(cH^(cI^(cJ^cK)))
cL= *_i32(a,uint32(b)+8)
cM= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&h)+uint32(_consts[182]))
cN= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&h)+uint32(_consts[183]))
cO= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&h)+uint32(_consts[184]))
cP= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[185]))
*_i32(a,uint32(ax)+8)=cL^(cM^(cN^(cO^cP)))
cQ= *_i32(a,uint32(b)+12)
cR= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&h)+uint32(_consts[182]))
cS= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&h)+uint32(_consts[183]))
cT= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&h)+uint32(_consts[184]))
cU= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[185]))
*_i32(a,uint32(ax)+12)=cQ^(cR^(cS^(cT^cU)))
cV= *_i32(a,uint32(b)+204)
aI=aV^base.I32_wrap_i64(int64(uint64(l3)>>(uint(aT)%64)))^cV
*_i32(a,uint32(l4)+12)=aI
cW= *_i32(a,uint32(b)+200)
aJ=aX^base.I32_wrap_i64(l3)<<(uint(aM)%32)^cW
*_i32(a,uint32(l4)+8)=aJ
cX= *_i32(a,uint32(b)+196)
aK=aW^base.I32_wrap_i64(int64(uint64(l2)>>(uint(aT)%64)))^cX
*_i32(a,uint32(l4)+4)=aK
cY= *_i32(a,uint32(b)+192)
aL=aY^base.I32_wrap_i64(l2)<<(uint(aM)%32)^cY
*_i32(a,uint32(l4))=aL
aO=aN-1
if aO!=0{aN=aO
continue
}
break
break
}
switch l1-16{case 0:cZ= *_i32(a,uint32(l4+16))
c0= *_i32(a,uint32(l4+48))
c1= *_i32(a,uint32(l4+32))
c2= *_i32(a,uint32(l4+80))
c3= *_i32(a,uint32(l4- -64))
c4= *_i32(a,uint32(l4+20))
c5= *_i32(a,uint32(l4+52))
c6= *_i32(a,uint32(l4+36))
c7= *_i32(a,uint32(l4+84))
c8= *_i32(a,uint32(l4+68))
c9= *_i32(a,uint32(l4+24))
da= *_i32(a,uint32(l4+56))
db= *_i32(a,uint32(l4+40))
dc= *_i32(a,uint32(l4+88))
dd= *_i32(a,uint32(l4+72))
de= *_i32(a,uint32(l4+28))
df= *_i32(a,uint32(l4+60))
dg= *_i32(a,uint32(l4+44))
dh= *_i32(a,uint32(l4+92))
di= *_i32(a,uint32(l4+76))
*_i32(a,uint32(l0+12))=de^(df^(dg^(dh^di)))^aI
*_i32(a,uint32(l0+8))=c9^(da^(db^(dc^dd)))^aJ
*_i32(a,uint32(l0+4))=c4^(c5^(c6^(c7^c8)))^aK
*_i32(a,uint32(l0))=cZ^(c0^(c1^(c2^c3)))^aL
default:if l1==0{}else{base.MemoryFill(m,l0,int32(0),l1)
}
case 16:dj= *_i32(a,uint32(l4+32))
aP=16
dk= *_i32(a,uint32(l4+aP))
dl= *_i32(a,uint32(l4+36))
aQ=20
dm= *_i32(a,uint32(l4+aQ))
dn= *_i32(a,uint32(l4+40))
aR=24
do= *_i32(a,uint32(l4+aR))
dp= *_i32(a,uint32(l4+44))
aS=28
dq= *_i32(a,uint32(l4+aS))
*_i32(a,uint32(l0+12))=dp^dq^aI
*_i32(a,uint32(l0+8))=dn^do^aJ
*_i32(a,uint32(l0+4))=dl^dm^aK
*_i32(a,uint32(l0))=dj^dk^aL
dr= *_i32(a,uint32(l4+48))
ds= *_i32(a,uint32(l4+80))
dt= *_i32(a,uint32(l4- -64))
du= *_i32(a,uint32(l4+52))
dv= *_i32(a,uint32(l4+84))
dw= *_i32(a,uint32(l4+68))
dx= *_i32(a,uint32(l4+56))
dy= *_i32(a,uint32(l4+88))
dz= *_i32(a,uint32(l4+72))
dA= *_i32(a,uint32(l4+60))
dB= *_i32(a,uint32(l4+92))
dC= *_i32(a,uint32(l4+76))
*_i32(a,uint32(l0+aS))=dA^(dB^dC)
*_i32(a,uint32(l0+aR))=dx^(dy^dz)
*_i32(a,uint32(l0+aQ))=du^(dv^dw)
*_i32(a,uint32(l0+aP))=dr^(ds^dt)
}
m.G0=b+224
return
}
func Fn37508(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aW,aX,aY,b,K,j,aZ,L,N,a0,O,a1,P,Q,R,a2 int32
var a3,S,T,U,a4,V,W,a5,k,X,Y,r,Z,aa,ab,ac int32
var ad,ae,s,a6,t,af,d,a7,u,g,a8,a9,ba,bb,bc,bd int32
var ag,be,ah,ai,v,aj,w,bf,ak,bg,al,bh,bi,e,am,an int32
var ao,bj,bk,bl,x,y,bm,bn,z,ap,bo,aq,A,bp,ar,bq int32
var as,br,bs,at,au,av,bt,B,h,aw,ax,ay,az,bu,aA,aB int32
var C,bv,aC,aD,aE,D,bw,bx,aF,by,l,bz,aG,bA,bB,n int32
var aH,bC,bD,o,i,E,F,bE,bF,bG,c int32
var bH,G,H,aI,f,bI,bJ,I,bK,bL,aJ,J,aK,bM,aL,aM int64
var aN,aO,bN,aP,aQ,p,bO,aR,aS,aT,aU,q,aV int64
aW=m.G0
aX=m.G4
if aW-aX<65536{goto p
}
aY=m.G0
b=aY-160
m.G0=b
if l0!=0{goto q
}
r:K=0
if l4!=0{goto s
}
t:c=K
a:m.G0=b+160
return c
p:base.Wasm_trap_unreachable()
for{}
u:j=int32(uint32(l2)>>3)&4|l2
if l2&8!=0{goto f
}
aZ= *_i32(a,uint32(l0)+64)
L=aZ+base.I32_wrap_i64(l1)<<4
N= *_i32(a,uint32(L)+8)
if N!=0{goto v
}
a1=int32(*_u8(a,uint32(L)+12))
if a1!=1{goto f
}
P=0
if l4!=0{goto w
}
x:c=P
goto a
q:bH= *_i64(a,uint32(l0)+48)
if uint64(l1)<uint64(bH){goto u
}
goto r
s: *_i32(a,uint32(l4)+4)=K
*_i32(a,uint32(l4))=18
goto t
g:a2=Fn37510(m,l0,l1,R,b+96)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2<0{goto y
}
T=j&4
G= *_i64(a,uint32(b)+96)
H=G&4
if H==0{f= -1
goto h
}
aI= *_i64(a,uint32(b)+120)
if 0<=aI{f=aI
goto h
}
U=0
if l4!=0{goto z
}
A:c=U
goto a
f:Q=0
R=j|8
goto g
v:if j&4==0{goto B
}
C:O=0
if l4!=0{goto D
}
E:c=O
goto a
B:a0=int32(*_u8(a,uint32(N)+26))
if int32(uint32(a0&16)>>4)!=0{Q=1
R=j
goto g
}
goto C
D: *_i32(a,uint32(l4)+4)=O
*_i32(a,uint32(l4))=15
goto E
w: *_i32(a,uint32(l4)+4)=P
*_i32(a,uint32(l4))=15
goto x
b:return 0
y:S=0
if l4!=0{goto F
}
G:c=S
goto a
F: *_i32(a,uint32(l4)+4)=S
*_i32(a,uint32(l4))=20
goto G
h:a4=int32(*_u16(a,uint32(b)+148))
V=0
W=base.I32_wrap_i64(G)
a5=int32(*_u16(a,uint32(b)+150))
k=base.B2i32(l2&32==V)&(int32(uint32(W)>>7)&base.B2i32(a5!=V))
bI= *_i64(a,uint32(b)+120)
if l3!=0{r=l3
goto d
}
if k==0{r=l3
goto d
}
X= *_i32(a,uint32(l0)+28)
if X!=0{r=X
goto d
}
Y=0
if l4!=0{goto H
}
I:c=Y
goto a
z: *_i32(a,uint32(l4)+4)=U
*_i32(a,uint32(l4))=18
goto A
d:Z=18
bJ= *_i64(a,uint32(l0)+48)
if uint64(bJ)<=uint64(l1){t=Z
goto i
}
aa=base.I32_wrap_i64(l1)
ab= *_i32(a,uint32(l0)+64)
ac=j&8
if ac==0{goto J
}
K:ae=ab+aa<<4
s= *_i32(a,uint32(ae))
if s==0{t=Z
goto i
}
if ac!=0{d=s
goto e
}
a6=int32(*_u8(a,uint32(ae)+12))
if a6&1==0{d=s
goto e
}
t=23
i:if l4!=0{goto L
}
af=l0+8
M:Fn37398(m,af,t,0)
a=m.M
d=0
e:if d==0{goto N
}
I=0
a7=base.B2i32(H==I)
u=a7|base.B2i32(uint64(f)<uint64(bI))
g=b+72
a8=1
*_u8(a,uint32(g)+8)=uint8(a8)
*_i64(a,uint32(g))=I
*_i64(a,uint32(g))=27
a9=2110
*_u16(a,uint32(g)+18)=uint16(a9)
ba=int32(*_u8(a,uint32(d)+9))
*_u8(a,uint32(g)+9)=uint8(ba)
bb= *_i32(a,uint32(d)+68)
*_i32(a,uint32(g)+12)=bb
bc=int32(*_u16(a,uint32(d)+12))
*_u16(a,uint32(g)+16)=uint16(bc)
bd=int32(*_u8(a,uint32(d)+64))
ag=1
be=bd&ag
*_u8(a,uint32(g)+10)=uint8(be)
ah=0
ai=int32(uint32(W)>>6)&base.B2i32(a4!=ah)
v=ai&base.B2i32(T==ah)
aj=k|v
if aj&ag!=0{goto O
}
ak=0
if H==I{e=ak
goto c
}
bL= *_i64(a,uint32(b)+120)
if bL!=0{e=ak
goto c
}
P:bg=m.G0
al=bg-16
m.G0=al
bh=Fn37451(m,b+72,l4)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
m.G0=al+16
e=bh
c:am=0
an=Q|base.B2i32(e!=am)
if(k|(u^-1)|v)&1==am{goto Q
}
if an==0{goto R
}
as=0
if e!=0{goto S
}
br= *_i32(a,uint32(l0)+64)
bs= *_i32(a,uint32(br+base.I32_wrap_i64(l1)<<4)+8)
at=bs
T:aM=0
au=0
av=Fn37506(m,at,aM,f,b+96,1,b+72,d+20,au,aM,base.B2i32(e!=au),l4)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if av==0{c=as
goto a
}
B=as
h=av
j: *_i32(a,uint32(h)+44)=l0
aN= *_i64(a,uint32(l0)+72)
aO=aN+1
bN= *_i64(a,uint32(l0)+80)
if uint64(bN)<=uint64(aO){goto U
}
aS=aN
aT=aO
V: *_i64(a,uint32(l0)+72)=aT
bv= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bv+base.I32_wrap_i64(aS)<<2))=h
aC=0
W:if aC<0{goto k
}
if k==0{goto X
}
aD=int32(*_u16(a,uint32(b)+150))
if 3<=uint32(aD-257){goto Y
}
aE=23623
Z:D=aE
aa:if D==0{goto ab
}
bx=int32(*_u16(a,uint32(b)+150))
aF=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,h,bx,0,r)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if aF==0{goto k
}
l=aF
ac:if v==0{goto ad
}
bz=int32(*_u16(a,uint32(b)+148))
aG=Fn37468(m,l0,l,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if aG!=0{n=aG
goto l
}
Fn37479(m,l)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
c=0
goto a
H: *_i32(a,uint32(l4)+4)=Y
*_i32(a,uint32(l4))=26
goto I
J:ad= *_i32(a,uint32(ab+aa<<4)+4)
if ad!=0{d=ad
goto e
}
goto K
L:af=l4
goto M
N:c=0
goto a
O:w=0
bf=int32(*_u8(a,uint32(b)+96))
if bf&8==w{e=w
goto c
}
bK= *_i64(a,uint32(b)+128)
if bK==0{goto P
}
e=w
goto c
Q:if an!=0{goto ae
}
bl= *_i32(a,uint32(l0))
x=l0
J=l1
y=bl
m: *_i64(a,uint32(b)+8)=64
bm=0
*_u16(a,uint32(b)+60)=uint16(bm)
if f<0{goto af
}
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+8)=76
aK=92
ag:bn=int32(*_u8(a,uint32(b)+96))
if bn&16!=0{goto ah
}
ai:z=0
ap=Fn37506(m,y,0,f,b+8,1,b+72,d+20,x,J,base.B2i32(e!=z),l4)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if ap!=0{B=z
h=ap
goto j
}
c=z
goto a
ae:aJ=0
ao=0
if e!=0{x=ao
J=aJ
y=e
goto m
}
bj= *_i32(a,uint32(l0)+64)
bk= *_i32(a,uint32(bj+base.I32_wrap_i64(l1)<<4)+8)
x=ao
J=aJ
y=bk
goto m
af:aK=80
goto ag
ah:bM= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+48)=bM
*_i64(a,uint32(b)+8)=aK
goto ai
R:aL= *_i64(a,uint32(b)+128)
if aL<0{goto aj
}
A=0
bp= *_i32(a,uint32(l0))
ar=Fn37506(m,bp,0,aL,b+96,1,b+72,d+20,l0,l1,A,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if ar!=0{B=A
h=ar
goto j
}
c=A
goto a
aj:aq=0
if l4!=0{goto ak
}
al:c=aq
goto a
ak: *_i32(a,uint32(l4)+4)=aq
*_i32(a,uint32(l4))=18
goto al
S:at=e
goto T
U:aw=l0+88
ax=l0+80
aP=4
ay=l0+8
aQ= *_i64(a,uint32(ax))
p=aQ+10
if uint64(aQ)<=uint64(p){goto am
}
an:az=0
Fn37398(m,ay,14,az)
a=m.M
C=az
n:if C==0{aC= -1
goto W
}
aR= *_i64(a,uint32(l0)+72)
aS=aR
aT=aR+1
goto V
ao:C=1
goto n
ap:bu= *_i32(a,uint32(aw))
aA=Fn38025(m,bu,base.I32_wrap_i64(aP*p))
a=m.M
if aA==0{goto aq
}
*_i64(a,uint32(ax))=p
*_i32(a,uint32(aw))=aA
goto ao
am:bO=base.I64_div_u_s(int64(4294967295),aP)
if uint64(p)<=uint64(bO){goto ap
}
goto an
aq:aB=0
Fn37398(m,ay,14,aB)
a=m.M
C=aB
goto n
k:Fn37479(m,h)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
c=0
goto a
X:l=h
goto ac
Y:if aD!=1{aE=0
goto Z
}
D=23621
goto aa
ab:Fn37479(m,h)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if l4!=0{goto ar
}
as:c=B
goto a
ar: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=24
goto as
l:if base.B2i32(G&32==0)|(base.B2i32(T!=0)&ai|u)!=0{goto at
}
aH=Fn37469(m,n,1,l4)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
if aH!=0{o=aH
goto o
}
Fn37479(m,n)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
c=0
goto a
ad:n=l
goto l
o:if u&aj==0{goto au
}
i=b+8
aU= -1
*_i64(a,uint32(i)+16)=aU
*_i32(a,uint32(i)+8)=0
q=0
*_i64(a,uint32(i))=q
*_i64(a,uint32(i)+48)=q
*_i64(a,uint32(i)+40)=aU
*_i64(a,uint32(i)+24)=q
*_i64(a,uint32(i)+32)=q
if 0<=f{goto av
}
aw:aV=0
E=0
F=Fn37506(m,o,aV,f,b+8,1,E,E,E,aV,1,l4)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
if F!=0{c=F
goto a
}
Fn37479(m,o)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
c=F
goto a
at:o=n
goto o
au:c=o
goto a
av: *_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+8)=4
goto aw
}
func Fn38006(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,U,V,ax,bB,b,W,X,ay,bC,az,aA,aB,Y,aC,aD int32
var Z,aE,aF,aG,bD,aH,aI,bE,aJ,aK,aL,aa,aM,aN,ab,aO int32
var aP,bF,bG,ac,ad,aQ,aR,bH,aS,bI,bJ,ae,aT,af,aU,aV int32
var aW,F,ag,aX,aY,aZ,G,H,a0,a1,bK,d,a2,a3,I,J int32
var bL,a4,h,a5,bM,a6,a7,a8,ah,p,K,L,q,k,a9,ba int32
var ai,r,s,t,u,bb,aj,v,N,O,l,w,bc,bd,ak,x int32
var y,z,A,be,B,bf,f,bg,C,n,bN,P,D,i,al,am int32
var an,bh,bi,bj,ao,bk,ap,bl,bm,bn,bo,aq,bp,e,c,g int32
var bq,Q,ar,o,br,bs,bt,as,bO,bu,bv,bw,R,bx,S,by int32
var at,bP,bz,bA,au,bQ,av,bR,aw,E int32
var T int64
_=bN
j=0
U=int32(*_i8(a,uint32(l1)))
V=U&255
if V==j{goto j
}
ax=Fn37989(m,l0,U)
a=m.M
bB=int32(*_u8(a,uint32(ax)))
if bB==U&255{goto k
}
b=0
l:if b==0{E=j
goto a
}
W=int32(*_u8(a,uint32(l1)+1))
if W==0{goto m
}
X=int32(*_u8(a,uint32(b)+1))
if X==0{E=j
goto a
}
ay=int32(*_u8(a,uint32(l1)+2))
if ay==0{goto n
}
aG=int32(*_u8(a,uint32(b)+2))
if aG==0{E=j
goto a
}
bD=int32(*_u8(a,uint32(l1)+3))
if bD==0{goto o
}
bF=int32(*_u8(a,uint32(b)+3))
if bF==0{E=j
goto a
}
bG=int32(*_u8(a,uint32(l1)+4))
if bG==0{goto p
}
a1=0
bK=m.G0
d=bK-1056
m.G0=d
T=0
*_i64(a,uint32(d)+1048)=T
*_i64(a,uint32(d)+1040)=T
*_i64(a,uint32(d)+1032)=T
*_i64(a,uint32(d)+1024)=T
a2= -1
a3=int32(*_u8(a,uint32(l1)))
if a3!=0{goto q
}
a7=a1
r:a8=1
B= -1
bf=a8
f=a7
bg=a8
C=a2
s:n=1
bN=base.B2i32(uint32(C+n)<uint32(B+n))
if uint32(C+n)<uint32(B+n){goto t
}
P=bg
u:if uint32(C+n)<uint32(B+n){goto v
}
D=C
w:i=D+1
al=0
if i==al{ap=al
goto f
}
am=l1
an=l1+P
bh=i
x:bi=int32(*_u8(a,uint32(am)))
bj=int32(*_u8(a,uint32(an)))
if bi==bj{goto y
}
ap=bi-bj
f:if ap!=0{goto z
}
bn=P
bo=f-P
A:aq=1
bp=f|63
e=0
c=b
g=b
b:if uint32(f)<=uint32(g-c){o=g
goto g
}
bq=0
Q=Fn37982(m,g,bq,bp)
a=m.M
if Q!=0{goto B
}
ar=g+bp
C:if Q==0{o=ar
goto g
}
if uint32(Q-c)<uint32(f){aw=bq
goto h
}
o=ar
g:br=0
bs=c+f
bt=1
as=int32(*_u8(a,uint32(bs-bt)))
bO= *_i32(a,uint32(d+1024+int32(uint32(as)>>3)&28))
if int32(uint32(bO)>>(uint(as)%32))&bt==br{e=br
c=bs
g=o
goto b
}
bu= *_i32(a,uint32(d+as<<2))
if bu!=f{goto D
}
if uint32(e)<uint32(i){goto E
}
R=e
F:bx=int32(*_u8(a,uint32(l1+R)))
if bx!=0{goto G
}
H:if uint32(e)<uint32(i){goto I
}
i:aw=c
h:m.G0=d+1056
E=aw
a:return E
j:return l0
k:b=ax
goto l
m:return b
n:bC=int32(*_u8(a,uint32(b)))
az=8
aA=bC<<(uint(az)%32)|X
aB=V<<(uint(az)%32)|W
if aA==aB{goto J
}
Y=b
aC=aA
K:aD=Y+1
Z=int32(*_u8(a,uint32(Y+2)))
if Z==0{goto L
}
aE=aC<<8&65280|Z
if aE!=aB{Y=aD
aC=aE
goto K
}
L:if Z&255!=0{goto M
}
aF=0
N:return aF
J:return b
M:aF=aD
goto N
o:aH=8
aI=16
bE=int32(*_u8(a,uint32(b)))
aJ=24
aK=aG<<(uint(aH)%32)|X<<(uint(aI)%32)|bE<<(uint(aJ)%32)
aL=W<<(uint(aI)%32)|V<<(uint(aJ)%32)|ay<<(uint(aH)%32)
if aK==aL{goto O
}
aa=b
aM=aK
P:aN=aa+1
ab=int32(*_u8(a,uint32(aa+3)))
if ab==0{goto Q
}
aO=(aM|ab)<<8
if aO!=aL{aa=aN
aM=aO
goto P
}
Q:if ab&255!=0{goto R
}
aP=0
S:return aP
O:return b
R:aP=aN
goto S
p:ac=b+3
ad=int32(*_u8(a,uint32(b)+3))
aQ=0
aR=base.B2i32(ad!=aQ)
if ad==aQ{G=aR
H=ac
goto c
}
bH=int32(*_u8(a,uint32(b)+1))
aS=16
bI=int32(*_u8(a,uint32(b)))
bJ=int32(*_u8(a,uint32(b)+2))
ae=8
aT=bH<<(uint(aS)%32)|bI<<24|bJ<<(uint(ae)%32)|ad
af= *_i32(a,uint32(l1))
aU=int32(uint32((af^base.I32_rotr(af,aS))&-16711936)>>(uint(ae)%32))^base.I32_rotr(af,ae)
if aT==aU{G=aR
H=ac
goto c
}
aV=aT
aW=ac
T:F=aW+1
ag=int32(*_u8(a,uint32(F)))
aX=0
aY=base.B2i32(ag!=aX)
if ag==aX{G=aY
H=F
goto c
}
aZ=aV<<8|ag
if aZ!=aU{aV=aZ
aW=F
goto T
}
G=aY
H=F
c:if G!=0{goto U
}
a0=0
V:return a0
U:a0=H-3
goto V
W:ah=1
p=0
K=ah
L=ah
q=ah
k=a2
X:a9=int32(*_u8(a,uint32(l1+k+L)))
ba=int32(*_u8(a,uint32(K+l1)))
if a9==ba{goto Y
}
if uint32(ba)<uint32(a9){goto Z
}
ai=1
r=p+ai
s=ai
t=p
u=ai
d:bb=u+r
if uint32(bb)<uint32(h){p=r
K=bb
L=u
q=s
k=t
goto X
}
aj=1
v=0
N=aj
O=aj
l= -1
w=aj
aa:bc=int32(*_u8(a,uint32(l+l1+O)))
bd=int32(*_u8(a,uint32(N+l1)))
if bc==bd{goto ab
}
if uint32(bc)<uint32(bd){goto ac
}
ak=1
x=v+ak
y=v
z=ak
A=ak
e:be=A+x
if uint32(be)<uint32(h){v=x
N=be
O=A
l=y
w=z
goto aa
}
B=y
bf=z
f=h
bg=s
C=t
goto s
q:I=a1
J=a3
ad:bL=int32(*_u8(a,uint32(I+b)))
if bL==0{aw=j
goto h
}
a4=1
h=I+a4
*_i32(a,uint32(d+J&255<<2))=h
a5=d+1024+int32(uint32(J)>>3)&28
bM= *_i32(a,uint32(a5))
*_i32(a,uint32(a5))=int32(int64(bM)|int64(a4<<(uint(J)%32)))
a6=int32(*_u8(a,uint32(I+(l1+1))))
if a6!=0{I=h
J=a6
goto ad
}
if 2<=uint32(h){goto W
}
a7=h
goto r
Y:if L!=q{r=p
s=q
t=k
u=L+1
goto d
}
r=p+q
s=q
t=k
u=1
goto d
Z:r=K
s=K-k
t=k
u=1
goto d
ab:if O!=w{x=v
y=l
z=w
A=O+1
goto e
}
x=v+w
y=l
z=w
A=1
goto e
ac:x=N
y=l
z=N-l
A=1
goto e
t:P=bf
goto u
v:D=B
goto w
y:ao=1
bk=bh-ao
if bk!=0{am=am+ao
an=an+ao
bh=bk
goto x
}
ap=al
goto f
z:bl=f+(D^ -1)
if uint32(bl)<uint32(D){goto ae
}
bm=bl
af:bn=bm+1
bo=0
goto A
ae:bm=D
goto af
B:ar=Q
goto C
D:bv=f-bu
if uint32(e)<uint32(bv){goto ag
}
bw=e
ah:e=0
c=c+bw
g=o
goto b
ag:bw=bv
goto ah
I:au=i
ai:bQ=int32(*_u8(a,uint32(au+(l1-aq))))
av=au-1
bR=int32(*_u8(a,uint32(av+c)))
if bQ==bR{goto aj
}
e=bo
c=c+bn
g=o
goto b
ak:e=0
c=S+(aq-i)
g=o
goto b
E:R=i
goto F
G:S=R+c
by=bx
at=R+(l1+aq)
al:bP=int32(*_u8(a,uint32(S)))
if bP!=by&255{goto ak
}
bz=1
bA=int32(*_u8(a,uint32(at)))
if bA!=0{S=S+bz
by=bA
at=at+bz
goto al
}
goto H
aj:if uint32(e)<uint32(av){au=av
goto ai
}
goto i
goto i
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
