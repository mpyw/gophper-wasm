//go:build !arm64 && !amd64

package p123
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p122"
"math"
"unsafe"
)
func Fn261(m*base.Module,l0 int32,l1 int32){a:=m.M
var aN,b,f,aO,Y,aP,Z,aa,ab,aQ,ac,aR,K,ad,aS,aT int32
var aU,ae,aV,af,aW,aX,aY,aZ,h,a0,a1,a2,a3,a4,ag,a5 int32
var a6,a7,i,ah,a8,a9,j,ai,ba,bb,k,aj,bc,bd,l,ak int32
var be,bf,n,al,bg,bh,o,am,bi,bj,p,bk,bl,bm,bn,bo int32
var q,r,an,bp,L,bq,s,ao,br,N,bs,ap,t,aq,bt,O int32
var bu,P,u,ar,bv,Q,bw,v,R,bx,by,as,bz,d,at,bA int32
var bB,bC,bD,au,bE,bF,S,w,av,bG,T,bH,x,aw,bI,ax int32
var bJ,e,ay,bK,bL,bM,bN,az,bO,bP,g,y,aA,bQ,U,bR int32
var z,aB,bS,V,bT,A,bU,bV,bW int32
var B,bX,bY,C,bZ,b0,D,E,b1,b2,F,b3,b4,G,H,b5 int64
var b6,I,b7,b8,J,W,b9,ca,aC,cb,cc,aD,cd,ce,aE,cf int64
var cg,aF,ch,ci,cj,aG,ck,cl,cm,aH,cn,co,aI,cp,cq,aJ int64
var cr,cs,aK,c,aL,X,aM float64
aN=m.G0
b=aN-32
m.G0=b
f=Fn13251(m,l1,8847249,11)
a=m.M
if f==0{goto j
}
aO=int32(*_u8(a,uint32(f)+8))
if aO!=6{goto j
}
*_i32(a,uint32(b)+28)=0
Y= *_i32(a,uint32(f))
aP= *_i32(a,uint32(Y)+16)
Z= *(*int32)(unsafe.Add(a,_consts[0]))
if Z!=0{goto u
}
aa=10236884
v:ab=Fn337(m,Y+20,aP,b+28,aa)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ac= *_i32(a,uint32(b)+28)
aR= *_i32(a,uint32(ac)+8)
if 0<aR{goto w
}
af= *_i32(a,uint32(l0))
if af!=0{goto x
}
y:aX=Fn374(m,ab+72)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l0))=aX
aZ=257
*_u16(a,uint32(l0)+8)=uint16(aZ)
*_i32(a,uint32(l0)+4)=1
h= *_i32(a,uint32(f))
a0=int32(*_u8(a,uint32(h)+4))
if a0&64==0{goto z
}
A: *_i32(a,uint32(l0)+12)=h
B:Fn369(m,ab)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+28)
Fn378(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
C:m.G0=b+32
return
j:ag= *_i32(a,uint32(l0))
if ag!=0{goto D
}
E:a6=Fn372(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l0))=a6
B= -1
i=Fn13251(m,l1,8424937,1)
a=m.M
if i==0{C=B
goto d
}
ah=int32(*_u8(a,uint32(i)+8))
if 6<uint32(ah){C=B
goto d
}
if ah==4{goto F
}
bY=Fn13641(m,i,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
C=bY
d:a9= *_i32(a,uint32(l0))
*_i64(a,uint32(a9))=C
j=Fn13251(m,l1,8784280,1)
a=m.M
if j==0{D=B
goto e
}
ai=int32(*_u8(a,uint32(j)+8))
if 6<uint32(ai){D=B
goto e
}
if ai==4{goto G
}
b0=Fn13641(m,j,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
D=b0
e:bb= *_i32(a,uint32(l0))
*_i64(a,uint32(bb)+8)=D
E= -1
k=Fn13251(m,l1,9106488,1)
a=m.M
if k==0{F=E
goto f
}
aj=int32(*_u8(a,uint32(k)+8))
if 6<uint32(aj){F=E
goto f
}
if aj==4{goto H
}
b2=Fn13641(m,k,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
F=b2
f:bd= *_i32(a,uint32(l0))
*_i64(a,uint32(bd)+16)=F
l=Fn13251(m,l1,8835491,1)
a=m.M
if l==0{G=E
goto g
}
ak=int32(*_u8(a,uint32(l)+8))
if 6<uint32(ak){G=E
goto g
}
if ak==4{goto I
}
b4=Fn13641(m,l,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
G=b4
g:bf= *_i32(a,uint32(l0))
*_i64(a,uint32(bf)+24)=G
H= -1
n=Fn13251(m,l1,8821675,1)
a=m.M
if n==0{I=H
goto h
}
al=int32(*_u8(a,uint32(n)+8))
if 6<uint32(al){I=H
goto h
}
if al==4{goto J
}
b6=Fn13641(m,n,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
I=b6
h:bh= *_i32(a,uint32(l0))
*_i64(a,uint32(bh)+32)=I
o=Fn13251(m,l1,8635180,1)
a=m.M
if o==0{J=H
goto i
}
am=int32(*_u8(a,uint32(o)+8))
if 6<uint32(am){J=H
goto i
}
if am==4{goto K
}
b8=Fn13641(m,o,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
J=b8
i:bj= *_i32(a,uint32(l0))
*_i64(a,uint32(bj)+40)=J
p=Fn13251(m,l1,8869253,1)
a=m.M
if p!=0{goto L
}
M:q= -1
r=Fn13251(m,l1,8424465,7)
a=m.M
if r==0{L=q
goto k
}
an=int32(*_u8(a,uint32(r)+8))
if 6<uint32(an){L=q
goto k
}
if an==4{goto N
}
ca=Fn13641(m,r,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aC=ca
O:L=base.I32_wrap_i64(aC)
k:bq= *_i32(a,uint32(l0))
*_i32(a,uint32(bq)+56)=L
s=Fn13251(m,l1,8650933,16)
a=m.M
if s==0{N=q
goto l
}
ao=int32(*_u8(a,uint32(s)+8))
if 6<uint32(ao){N=q
goto l
}
if ao==4{goto P
}
cc=Fn13641(m,s,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aD=cc
Q:N=base.I32_wrap_i64(aD)
l:bs= *_i32(a,uint32(l0))
*_i32(a,uint32(bs)+60)=N
ap= -1
t=Fn13251(m,l1,8864849,17)
a=m.M
if t==0{O=ap
goto m
}
aq=int32(*_u8(a,uint32(t)+8))
if 6<uint32(aq){O=ap
goto m
}
if aq==4{goto R
}
ce=Fn13641(m,t,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aE=ce
S:O=base.I32_wrap_i64(aE)
m:bu= *_i32(a,uint32(l0))
*_i32(a,uint32(bu)+64)=O
P=0
u=Fn13251(m,l1,8469882,6)
a=m.M
if u==P{Q=P
goto n
}
ar=int32(*_u8(a,uint32(u)+8))
if 6<uint32(ar){Q=P
goto n
}
if ar==4{goto T
}
cg=Fn13641(m,u,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aF=cg
U:Q=base.I32_wrap_i64(aF)
n:bw= *_i32(a,uint32(l0))
*_i32(a,uint32(bw)+68)=Q
v=Fn13251(m,l1,8529101,4)
a=m.M
if v==0{goto o
}
R=int32(*_u8(a,uint32(v)+8))
if R==2{goto V
}
if 6<uint32(R){goto o
}
if R==6{goto W
}
as=Fn13655(m,v)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d=as
at=as
X:ch=Fn37979(m,at+20,0,10)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l0))
*_i64(a,uint32(bB)+72)=ch
if d==0{goto b
}
bC=int32(*_u8(a,uint32(d)+4))
if bC&64!=0{goto b
}
bD= *_i32(a,uint32(d))
au=bD-1
*_i32(a,uint32(d))=au
if au!=0{goto b
}
Fn11415(m,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b:S=0
w=Fn13251(m,l1,8916120,12)
a=m.M
if w==S{T=S
goto p
}
av=int32(*_u8(a,uint32(w)+8))
if 6<uint32(av){T=S
goto p
}
if av==4{goto Y
}
cj=Fn13641(m,w,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aG=cj
Z:T=base.I32_wrap_i64(aG)
p:bH= *_i32(a,uint32(l0))
*_i32(a,uint32(bH)+80)=T
x=Fn13251(m,l1,8477155,14)
a=m.M
if x==0{goto q
}
aw=int32(*_u8(a,uint32(x)+8))
if 6<uint32(aw){goto q
}
if aw==6{goto aa
}
ax=Fn13655(m,x)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
e=ax
ay=ax
ab:ck=Fn37979(m,ay+20,0,10)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l0))
*_i64(a,uint32(bL)+88)=ck
if e==0{goto c
}
bM=int32(*_u8(a,uint32(e)+4))
if bM&64!=0{goto c
}
bN= *_i32(a,uint32(e))
az=bN-1
*_i32(a,uint32(e))=az
if az!=0{goto c
}
Fn11415(m,e)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
c:g=0
y=Fn13251(m,l1,8876491,21)
a=m.M
if y==g{U=g
goto r
}
aA=int32(*_u8(a,uint32(y)+8))
if 6<uint32(aA){U=g
goto r
}
if aA==4{goto ac
}
cm=Fn13641(m,y,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aH=cm
ad:U=base.I32_wrap_i64(aH)
r:bR= *_i32(a,uint32(l0))
*_i32(a,uint32(bR)+96)=U
z=Fn13251(m,l1,8876513,21)
a=m.M
if z==0{V=g
goto s
}
aB=int32(*_u8(a,uint32(z)+8))
if 6<uint32(aB){V=g
goto s
}
if aB==4{goto ae
}
co=Fn13641(m,z,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
aI=co
af:V=base.I32_wrap_i64(aI)
s:bT= *_i32(a,uint32(l0))
*_i32(a,uint32(bT)+100)=V
A=Fn13251(m,l1,8794773,13)
a=m.M
*_i32(a,uint32(l0)+4)=1
if A!=0{goto ag
}
ah:bW=1
*_u8(a,uint32(l0)+8)=uint8(bW)
goto C
u:aa=Z
goto v
a:return
w:K= *_i32(a,uint32(ac))
ad=int32(*_u8(a,uint32(K)+8))
aS= *_i32(a,uint32(f))
aT= *_i32(a,uint32(K)+4)
aU= *_i32(a,uint32(K)+12)
*_i32(a,uint32(b)+12)=aU
*_i32(a,uint32(b)+4)=aT
*_i32(a,uint32(b))=aS
if ad!=0{goto ai
}
ae=32
aj: *_i32(a,uint32(b)+8)=base.I32_extend8_s(ae)
Fn13876(m,0,8625922,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto B
ai:ae=ad
goto aj
x:Fn373(m,af)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto y
z:a1= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a1+1
goto A
D:Fn373(m,ag)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto E
F:bX= *_i64(a,uint32(i))
C=bX
goto d
G:bZ= *_i64(a,uint32(j))
D=bZ
goto e
H:b1= *_i64(a,uint32(k))
F=b1
goto f
I:b3= *_i64(a,uint32(l))
G=b3
goto g
J:b5= *_i64(a,uint32(n))
I=b5
goto h
K:b7= *_i64(a,uint32(o))
J=b7
goto i
L:bk=int32(*_u8(a,uint32(p)+8))
if bk==5{goto ak
}
cs=Fn13654(m,p)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aK=cs
al:c=base.F64_mul(aK,float64(1e+06))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto am
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto an
}
W=base.I64_trunc_sat_f64_s(c)
t:bo= *_i32(a,uint32(l0))
*_i64(a,uint32(bo)+48)=W
goto M
ak:cr= *_f64(a,uint32(p))
aK=cr
goto al
am:Fn13653(m,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
W=0
goto t
an:Fn13653(m,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aL=float64(1.8446744073709552e+19)
X=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),aL)),c)
if base.F64_lt(X,float64(0))!=0{goto ao
}
aM=X
ap:W=base.I64_trunc_sat_f64_u(aM)
goto t
ao:aM=base.F64_add(X,aL)
goto ap
N:b9= *_i64(a,uint32(r))
aC=b9
goto O
P:cb= *_i64(a,uint32(s))
aD=cb
goto Q
R:cd= *_i64(a,uint32(t))
aE=cd
goto S
T:cf= *_i64(a,uint32(u))
aF=cf
goto U
o:bF= *_i32(a,uint32(l0))
*_i64(a,uint32(bF)+72)= -1
goto b
V:bx= *_i32(a,uint32(l0))
*_i64(a,uint32(bx)+72)= -9999999
goto b
W:by= *_i32(a,uint32(v))
d=0
at=by
goto X
Y:ci= *_i64(a,uint32(w))
aG=ci
goto Z
q:bP= *_i32(a,uint32(l0))
*_i64(a,uint32(bP)+88)= -1
goto c
aa:bI= *_i32(a,uint32(x))
e=0
ay=bI
goto ab
ac:cl= *_i64(a,uint32(y))
aH=cl
goto ad
ae:cn= *_i64(a,uint32(z))
aI=cn
goto af
ag:bU=int32(*_u8(a,uint32(A)+8))
if bU==4{goto aq
}
cq=Fn13641(m,A,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aJ=cq
ar: *_u32(a,uint32(l0)+4)=uint32(aJ)
goto ah
aq:cp= *_i64(a,uint32(A))
aJ=cp
goto ar
}
func Fn403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,b,O,P,Q,R,k,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,l,a3,a4,n,a5,o,g,a6 int32
var p,q,a7,r,a8,c,a9,s,ba,bb,bc,bd,be,bf,i,f int32
var bg,d,bh,t,bi,bj,bk,bl,bm,bn,u,v,bo,bp,bq,br int32
var e,bs,w,bt,bu,bv,bw,bx,by,x,y,bz,bA,bB,bC,z int32
var bD,bE,bF,bG,A,bH,bI,bJ,bK,j,bL,bM,bN,bO,bP,h int32
var bQ,bR,B,bS,bT,bU,bV,C,bW,bX,D int32
var bY,bZ,b0,b1,b2,b3,E,F,G,H,I,J,b4,b5,b6 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=Q,U,W,Z,ab,ad,af,ah,aj,al,an,ap,ar,at,av,ax
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=az,aB,aD,aF,aH,aJ,aL,aN,aP,aR,aT,aV,aX,aZ,bk,bq
_,_,_,_,_,_,_=bv,bB,bF,bJ,bQ,bU,bX
K=m.G0
L=m.G4
if K-L<65536{goto f
}
N=m.G0
b=N-576
m.G0=b
O=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if O==0{goto g
}
h:U=Fn11936(m,9247751,14,21504,1,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11939(m,9247906,21,9395937,1,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[4]))
Z=Fn11939(m,9247928,21,Y,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9230434,14,1,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9188461,12,2,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9288145,13,8388608,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9319487,14,4,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11936(m,9223715,14,8,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9313733,15,16,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9228555,14,32,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9281509,16,64,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9214548,15,256,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9306354,15,1024,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9252568,14,8192,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9328532,14,16384,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9195120,12,2048,1,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9321755,15,128,1,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9197418,14,65536,1,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11936(m,9263603,16,2,1,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn11936(m,9304792,16,524288,1,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn11936(m,9220216,15,4194304,1,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn11936(m,9283882,17,4,1,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11936(m,9292782,20,1,1,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn11936(m,9317936,21,8192,1,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn11936(m,9310364,20,4,1,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11936(m,9297567,15,0,1,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn11936(m,9281276,18,1,1,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn11936(m,9226683,16,2,1,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn11936(m,9264385,16,3,1,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[5]))
a2=Fn13251(m,a1,8677197,28)
a=m.M
l= *_i32(a,uint32(a2))
a3= *(*int32)(unsafe.Add(a,_consts[6]))
a4= *_i32(a,uint32(a3)+336)
n=2
a5=int32(*_u8(a,uint32(l)))
o=0
g=Fn11708(m,l+32,a4,n,base.B2i32(a5!=n),o,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[6]))
q= *_i32(a,uint32(p)+356)
*_i32(a,uint32(g)+40)=q
a7= *_i32(a,uint32(q)+4)
if a7&64!=0{goto i
}
r=262
j: *_i32(a,uint32(g)+48)=r
a8= *_i32(a,uint32(p)+340)
*_i32(a,uint32(g)+32)=a8
c=Fn11413(m,72)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(c)+16)=49
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
s=0
*_u8(a,uint32(c)+69)=uint8(s)
ba=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
*_u8(a,uint32(c)+68)=uint8(ba)
bY= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(c)+60)=bY
bZ= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(c)+52)=bZ
b0= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(c)+44)=b0
b1= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(c)+36)=b1
b2= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(c)+28)=b2
b3= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(c)+20)=b3
*_i32(a,uint32(g)+72)=262
*_i32(a,uint32(g)+64)=c
bb= *(*int32)(unsafe.Add(a,_consts[6]))
bc= *_i32(a,uint32(bb)+112)
*_i32(a,uint32(g)+56)=bc
base.MemoryFill(m,b+200,s,int32(376))
bd= *(*int32)(unsafe.Add(a,_consts[14]))
be=m.T0[bd].(func(*base.Module,int32,int32,int32)int32)(m,8649897,11,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
i=0
*_i32(a,uint32(b)+560)=i
*_i32(a,uint32(b)+480)=23768808
*_i32(a,uint32(b)+204)=be
f=Fn11597(m,b+200,i,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+192)=0
d=Fn11413(m,32)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(d)+16)=5
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
t=0
*_u8(a,uint32(d)+25)=uint8(t)
bi=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
*_u8(a,uint32(d)+24)=uint8(bi)
bj= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(d)+20)=bj
E=68719476736
*_i64(a,uint32(b)+176)=E
*_i64(a,uint32(b)+48)=E
bk=Fn11611(m,f,d,b+184,1,t,b+48)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=int32(*_u8(a,uint32(d)+4))
if bm&64!=0{goto b
}
bn= *_i32(a,uint32(d))
u=bn-1
*_i32(a,uint32(d))=u
if u!=0{goto b
}
Fn38023(m,d)
a=m.M
b:v=0
*_i32(a,uint32(b)+168)=v
F=68719476736
*_i64(a,uint32(b)+152)=F
bo= *(*int32)(unsafe.Add(a,_consts[6]))
bp= *_i32(a,uint32(bo)+108)
*_i64(a,uint32(b)+40)=F
bq=Fn11611(m,f,bp,b+160,1,v,b+40)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+144)=0
e=Fn11413(m,32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(e)+16)=6
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
w=0
*_u8(a,uint32(e)+26)=uint8(w)
bt=int32(*(*uint16)(unsafe.Add(a,_consts[17])))
*_u16(a,uint32(e)+24)=uint16(bt)
bu= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(e)+20)=bu
G=68719476736
*_i64(a,uint32(b)+128)=G
*_i64(a,uint32(b)+32)=G
bv=Fn11611(m,f,e,b+136,1,w,b+32)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=int32(*_u8(a,uint32(e)+4))
if bx&64!=0{goto c
}
by= *_i32(a,uint32(e))
x=by-1
*_i32(a,uint32(e))=x
if x!=0{goto c
}
Fn38023(m,e)
a=m.M
c:y=0
*_i32(a,uint32(b)+120)=y
H=274877906944
*_i64(a,uint32(b)+104)=H
bz= *(*int32)(unsafe.Add(a,_consts[6]))
bA= *_i32(a,uint32(bz)+112)
*_i64(a,uint32(b)+24)=H
bB=Fn11611(m,f,bA,b+112,1,y,b+24)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
z=0
*_i32(a,uint32(b)+96)=z
I=274877906944
*_i64(a,uint32(b)+80)=I
bD= *(*int32)(unsafe.Add(a,_consts[6]))
bE= *_i32(a,uint32(bD))
*_i64(a,uint32(b)+16)=I
bF=Fn11611(m,f,bE,b+88,1,z,b+16)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
A=0
*_i32(a,uint32(b)+72)=A
J=68719476736
*_i64(a,uint32(b)+56)=J
bH= *(*int32)(unsafe.Add(a,_consts[6]))
bI= *_i32(a,uint32(bH)+4)
*_i64(a,uint32(b)+8)=J
bJ=Fn11611(m,f,bI,b- -64,1,A,b+8)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[19]))=f
j= *(*int32)(unsafe.Add(a,_consts[20]))
if j==0{goto d
}
bL=Fn37990(m,j,8817747)
a=m.M
if bL!=0{goto k
}
e:bN=1
*(*uint8)(unsafe.Add(a,_consts[21]))=uint8(bN)
l: *(*int32)(unsafe.Add(a,_consts[22]))=0
*(*int32)(unsafe.Add(a,_consts[23]))=172
*(*int32)(unsafe.Add(a,_consts[24]))=173
*(*int32)(unsafe.Add(a,_consts[25]))=174
m:bP=m.G0
h=bP-16
m.G0=h
b4=int64(*(*int32)(unsafe.Add(a,_consts[26])))
*_i32(a,uint32(h)+8)=13
*_i32(a,uint32(h))=10237920
bQ=Fn13297(m,28010096,b4,h)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[27]))
bS=Fn37997(m,B)
a=m.M
b5=int64(*(*int32)(unsafe.Add(a,_consts[26])))
bT= *(*int32)(unsafe.Add(a,_consts[28]))
bU=Fn11936(m,B,bS,b5,1,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
C=Fn11941(m,9187307,15)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
b6= *_i64(a,uint32(C))
*_i64(a,uint32(C))=b6+1
bX=27826160
D= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[26]))=D+1
m.G0=h+16
*(*int32)(unsafe.Add(a,_consts[29]))=D
m.G0=b+576
return 0
f:base.Wasm_trap_unreachable()
for{}
g:Fn15344(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=27899060
R= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[3]))=R
*(*int32)(unsafe.Add(a,_consts[2]))=171
k=0
Fn13253(m,27964192,k,k,1)
a=m.M
S=m.ExcPending
if S==0{T=1
*(*uint8)(unsafe.Add(a,_consts[1]))=uint8(T)
goto h
}
a:return 0
i:r=6
goto j
d:bO=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if bO==0{goto m
}
goto l
k:bM=Fn37990(m,j,9072620)
a=m.M
if bM!=0{goto d
}
goto e
goto e
}
func Fn1052(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var fh,B,fi,ac,fj,C,b3,fk,fl,fm,b4,fn,ad,ae,b5,b6 int32
var b7,D,af,b8,b9,fo,fp,fq,ca,fr,ag,ah,cb,cc,cd,E int32
var fs,ai,ft,ce,aj,ak,q,al,h,am,r,cf,fu,an,t,F int32
var cg,G,ao,ap,ch,ci,fv,cj,ck,cl,cm,cn,co,cp,cq,aq int32
var ar,cr,H,as,at,cs,au,ct,cu,cv,cw,av,fw,cx,aw,ax int32
var cy,cz,fx,cA,fy,ay,cB,cC,cD,fz,I,cE,az,aA,s,fA int32
var cF,J,u,K,aB,cG,L,aC,aD,cH,cI,fB,cJ,cK,cL,cM int32
var cN,cO,cP,cQ,cR,e,aE,n,aF,f,aG,cS,v,cT,cU,aH int32
var cV,cW,cX,N,aI,aJ,aK,aL,fC,aM,aN,cY,cZ,c0,aO,fD int32
var c1,c2,aP,c3,aQ,c4,w,O,c5,fE,fF,fG,c6,c7,fH,fI int32
var fJ,c8,aR,c9,da,db,fK,fL,fM,dc,dd,fN,aS,aT,de,df int32
var dg,aU,fO,dh,di,aV,dj,aW,fP,dk,j,P,dl,dm,Q,dn int32
var R,S,fQ,aX,fR,do,fS,dp,fT,aY,dq,dr,ds,aZ,a0,dt int32
var fU,du,dv,d,a1,g,a2,k,a3,c,a4,x,a5,dw,y,dx int32
var dy,a6,dz,dA,dB,T,a7,a8,a9,ba,fV,bb,bc,dC,dD,dE int32
var bd,fW,dF,dG,be,dH,bf,dI,z,U,dJ,fX,fY,fZ,dK,dL int32
var f0,f1,f2,dM,bg,dN,dO,dP,f3,f4,f5,dQ,dR,f6,bh,bi int32
var dS,dT,dU,bj,f7,dV,dW,dX,dY,dZ,bk,d0,bl,bm,d1,d2 int32
var l,f8,V,d3,f9,ga,bn,d4,d5,d6,W,bo,bp,bq,br,gb int32
var bs,bt,d7,d8,d9,bu,gc,ea,eb,bv,ec,bw,ed,A,X,ee int32
var gd,ge,gf,ef,eg,gg,gh,gi,eh,bx,ei,ej,ek,gj,gk,gl int32
var el,em,gm,by,bz,en,eo,ep,bA,gn,eq,er,bB,es,et,gp int32
var bC,bD,eu,bE,bF,o,gq,ev,ew,gr,bG,ex,Y,ey,ez,eA int32
var eB,bH,bI,bJ,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,bK int32
var gs,bL,bM,eN,eO,gt,eP,gu,b,eQ,gv,eR,Z,eS,bN,gw int32
var eT,gx,gy,gz,eU,gA,bO,bP,eV,eW,eX,aa,eY,gB,gC,gD int32
var gE,eZ,e0,gF,e1,e2,e3,gG,gH,gI,e4,gJ,bQ,bR,e5,e6 int32
var e7,ab,gK,i int32
var p,e8,bS,e9,bT,fa,fb,bU,bV,bW,fc,bX,bY,fd,bZ,fe int64
var b0,b1,ff,b2,fg int64
_=gq
fh=m.G0
B=fh-16
m.G0=B
if l1==0{goto A
}
if 0<=l1{goto B
}
b9=1
fo= *(*int32)(unsafe.Add(a,_consts[30]))
if l0==fo{E=b9
goto c
}
fp= *_i32(a,uint32(l0))
fq= *_i32(a,uint32(l0)+4)
ca=fp+fq
if ca==0{E=b9
goto c
}
fr= *_i32(a,uint32(l0)+8)
ag=fr
ah=ca-1
C:cb=int32(*_u8(a,uint32(ag)))
cc=base.B2i32(cb==0)
if cb!=0{E=cc
goto c
}
cd=1
if ah!=0{ag=ag+cd
ah=ah-cd
goto C
}
E=cc
c:if E==0{goto D
}
i=4
a:m.G0=B+16
return i
A:Fn1045(m,l2)
a=m.M
fi=m.ExcPending
if fi==0{ac= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l2))=ac
fj= *_i32(a,uint32(ac)+12)
*_i32(a,uint32(ac)+12)=fj+1
i=0
goto a
}
b:return 0
k:e8=base.I64_div_u_s(int64(4294967295),p)
aj= *_i32(a,uint32(l0))
if uint64(e8)<uint64(base.I64_extend_i32_u(aj)){goto E
}
ak= *_i32(a,uint32(l0)+4)
if uint64(e8)<uint64(base.I64_extend_i32_u(ak)){goto F
}
q=base.I32_wrap_i64(p)
al=aj*q
h=ak*q
if uint32(h^-1)<uint32(al){goto G
}
am= *_i32(a,uint32(l0)+8)
r=aj+ak
cf=am+r-1
fu= *_i32(a,uint32(l0)+16)
if 4<uint32(r){goto l
}
an=al+h
if 8<uint32(an){goto l
}
if r==0{goto H
}
t=r
F=cf
I:cg=4
if uint32(cg)<=uint32(t){goto J
}
G=t
K:if uint32(t)<=3{goto L
}
cm= *_i32(a,uint32(F-3))
cn=983055
co=int32(uint32(cm)>>8)&cn+cm&cn*10
cp=co&255*100+int32(uint32(co)>>16)
M:cq=t-G
if cq!=0{t=cq
F=F-G
goto I
}
aq=cp
N:if q&1==0{goto O
}
H=aq
bT=p
P:fa=int64(uint64(bT)>>1)
if fa!=0{goto Q
}
cw=H
R:av=Fn1044(m,al,h)
a=m.M
fw=m.ExcPending
if fw!=0{goto b
}
if an==0{b=av
goto m
}
cx= *_i32(a,uint32(av)+8)
aw=cx+an-1
ax=cw
S:cy=10
cz=base.I32_div_u_s(ax,cy)
fx=ax-cz*cy
*_u8(a,uint32(aw))=uint8(fx)
cA=aw-1
if uint32(cx)<=uint32(cA){aw=cA
ax=cz
goto S
}
b=av
m: *_i32(a,uint32(B)+12)=b
eQ= *_i32(a,uint32(b)+8)
gv=int32(*_u8(a,uint32(eQ)))
if gv!=0{goto d
}
eR= *_i32(a,uint32(b))
if uint32(eR)<2{goto d
}
Z=eQ+1
eS=eR
T: *_i32(a,uint32(b)+8)=Z
bN=eS-1
*_i32(a,uint32(b))=bN
gw=int32(*_u8(a,uint32(Z)))
if gw!=0{goto d
}
if 2<=uint32(bN){Z=Z+1
eS=bN
goto T
}
d:eT=1
gx= *(*int32)(unsafe.Add(a,_consts[30]))
if b==gx{aa=eT
goto e
}
gy= *_i32(a,uint32(b))
gz= *_i32(a,uint32(b)+4)
eU=gy+gz
if eU==0{aa=eT
goto e
}
gA= *_i32(a,uint32(b)+8)
bO=gA
bP=eU-1
U:eV=int32(*_u8(a,uint32(bO)))
eW=base.B2i32(eV==0)
if eV!=0{aa=eW
goto e
}
eX=1
if bP!=0{bO=bO+eX
bP=bP-eX
goto U
}
aa=eW
e:if aa!=0{goto V
}
*_i32(a,uint32(b)+16)=base.B2i32(fu==1)&q
W:if l1<0{goto X
}
e0=0
Fn1045(m,l2)
a=m.M
gF=m.ExcPending
if gF!=0{goto b
}
*_i32(a,uint32(l2))=b
e1= *_i32(a,uint32(b)+4)
if uint32(l3)<uint32(e1){goto Y
}
e2=e1
Z: *_i32(a,uint32(b)+4)=e2
e3=1
gG= *(*int32)(unsafe.Add(a,_consts[30]))
if b==gG{ab=e3
goto f
}
gH= *_i32(a,uint32(b))
gI= *_i32(a,uint32(b)+4)
e4=gH+gI
if e4==0{ab=e3
goto f
}
gJ= *_i32(a,uint32(b)+8)
bQ=gJ
bR=e4-1
aa:e5=int32(*_u8(a,uint32(bQ)))
e6=base.B2i32(e5==0)
if e5!=0{ab=e6
goto f
}
e7=1
if bR!=0{bQ=bQ+e7
bR=bR-e7
goto aa
}
ab=e6
f:if ab==0{i=e0
goto a
}
gK= *_i32(a,uint32(l2))
*_i32(a,uint32(gK)+16)=0
i=e0
goto a
D:ce=l3
p=0-l1
goto k
ab:Fn1045(m,l2)
a=m.M
fs=m.ExcPending
if fs!=0{goto b
}
ai= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(l2))=ai
ft= *_i32(a,uint32(ai)+12)
*_i32(a,uint32(ai)+12)=ft+1
i=0
goto a
B:C= *_i32(a,uint32(l0)+4)
b3=1
fk= *(*int32)(unsafe.Add(a,_consts[30]))
if l0==fk{D=b3
goto g
}
fl= *_i32(a,uint32(l0))
fm= *_i32(a,uint32(l0)+4)
b4=fl+fm
if b4==0{D=b3
goto g
}
fn= *_i32(a,uint32(l0)+8)
ad=fn
ae=b4-1
ac:b5=int32(*_u8(a,uint32(ad)))
b6=base.B2i32(b5==0)
if b5!=0{D=b6
goto g
}
b7=1
if ae!=0{ad=ad+b7
ae=ae-b7
goto ac
}
D=b6
g:if D!=0{goto ab
}
if uint32(C)<uint32(l3){goto ad
}
af=C
ae:if uint64(base.I64_extend_i32_u(af))<uint64(l1*base.I64_extend_i32_u(C)){goto af
}
b8=C*base.I32_wrap_i64(l1)
ag:ce=b8
p=l1
goto k
ad:af=l3
goto ae
af:b8=af
goto ag
E:i=1
goto a
F:i=2
goto a
G:i=3
goto a
l:fy=int32(*_u8(a,uint32(am)))
if fy==0{goto ah
}
I=r
ai:cE=0
az=int32(uint32(I+3)>>2)
aA=az*q
s=Fn11465(m,aA,12,cE)
a=m.M
fA=m.ExcPending
if fA!=0{goto b
}
cF=aA<<2
J=s+cF
if I!=0{goto aj
}
ak:cR=J+cF
if q&1!=0{goto al
}
aE=cR
aF=s
aG=az
bY=p
e=aE
n=aF
f=aG
bX=bY
am:cS=1
v=f<<(uint(cS)%32)
cT=0
if f!=cS{goto n
}
if f!=1{goto n
}
cU= *_i32(a,uint32(n))
aH=cU*cU
*_i32(a,uint32(e))=aH
if v!=2{goto h
}
cV=10000
cW=base.I32_div_u_s(aH,cV)
*_i32(a,uint32(e)+4)=cW
*_i32(a,uint32(e))=aH-cW*cV
an:aV=e+f<<3-4
dj=v|1
ao:aW=dj-1
fP= *_i32(a,uint32(aV))
if fP==0{aV=aV-4
dj=aW
goto ao
}
fd=int64(uint64(bX)>>1)
if bX&2==0{aE=n
aF=e
aG=aW
bY=fd
e=aE
n=aF
f=aG
bX=bY
goto am
}
dk=n
j=aW
P=e
bZ=fd
ap:if j==0{goto o
}
dl=j&3
dm=0
if 4<=uint32(j){goto aq
}
dq=dm
ar:dr=2
ds=dq<<(uint(dr)%32)
aZ=s+(ds+aA<<(uint(dr)%32))
a0=ds+P
dt=dl
as:fU= *_i32(a,uint32(a0))
*_i32(a,uint32(aZ))=fU
du=4
dv=dt-1
if dv!=0{aZ=aZ+du
a0=a0+du
dt=dv
goto as
}
o:fe=int64(uint64(bZ)>>1)
if fe!=0{goto at
}
bE=j
bF=J
au:o=bE<<2
gq=base.B2i32(uint32(h)<uint32(o))
if uint32(h)<uint32(o){goto av
}
ev=1
aw:ew=Fn1044(m,ev,h)
a=m.M
gr=m.ExcPending
if gr!=0{goto b
}
bG= *_i32(a,uint32(ew)+8)
ex=h+1
if uint32(h)<uint32(o){goto ax
}
Y=ex-o
ay:if Y!=0{goto az
}
aA:ey=bG+Y
if uint32(h)<uint32(o){goto aB
}
ez=ex
aC:eA=1
eB=bG+ez-eA
bH=bE-eA
if bH!=0{goto aD
}
bK=eB
aE:if uint32(ey)<=uint32(bK){goto aF
}
aG:Fn11415(m,s)
a=m.M
gu=m.ExcPending
if gu!=0{goto b
}
b=ew
goto m
H:aq=0
goto N
J:G=cg
goto K
L:ao=1
ap=F
ch=0
ci=G
aH:fv=int32(*_i8(a,uint32(ap)))
cj=ao*fv+ch
ck=1
cl=ci-ck
if cl!=0{ao=ao*10
ap=ap-ck
ch=cj
ci=cl
goto aH
}
cp=cj
goto M
O:ar=aq
bS=p
aI:e9=int64(uint64(bS)>>1)
cr=ar*ar
if bS&2==0{ar=cr
bS=e9
goto aI
}
H=cr
bT=e9
goto P
Q:at=H
au=H
bU=bT
bW=fa
as=at
cs=au
fb=bU
bV=bW
aJ:ct=as*as
if fb&2==0{goto aK
}
cu=ct
aL:cv=cu*cs
fc=int64(uint64(bV)>>1)
if fc!=0{at=ct
au=cv
bU=bV
bW=fc
as=at
cs=au
fb=bU
bV=bW
goto aJ
}
cw=cv
goto R
aK:cu=1
goto aL
ah:ay=am+1
cB=r
aM:cC=1
cD=cB-cC
fz=int32(*_u8(a,uint32(ay)))
if fz==0{ay=ay+cC
cB=cD
goto aM
}
I=cD
goto ai
aj:u=I
K=cf
aB=cE
aN:cG=4
if uint32(cG)<=uint32(u){goto aO
}
L=u
aP:if uint32(u)<=3{goto aQ
}
cM= *_i32(a,uint32(K-3))
cN=983055
cO=int32(uint32(cM)>>8)&cN+cM&cN*10
cP=cO&255*100+int32(uint32(cO)>>16)
aR: *_i32(a,uint32(s+aB<<2))=cP
cQ=u-L
if cQ!=0{u=cQ
K=K-L
aB=aB+1
goto aN
}
goto ak
aO:L=cG
goto aP
aQ:aC=1
aD=K
cH=0
cI=L
aS:fB=int32(*_i8(a,uint32(aD)))
cJ=aC*fB+cH
cK=1
cL=cI-cK
if cL!=0{aC=aC*10
aD=aD-cK
cH=cJ
cI=cL
goto aS
}
cP=cJ
goto aR
al:dk=cR
j=az
P=s
bZ=p
goto ap
h:goto an
n:if v==0{goto p
}
cX=v<<2
if cX==0{goto p
}
base.MemoryFill(m,e,int32(0),cX)
p:N=v-1
if f!=0{goto aT
}
aU:if N==0{goto h
}
fN= *_i32(a,uint32(e))
aS=e
aT=fN
de=N
aV:df=10000
dg=base.I32_div_u_s(aT,df)
*_i32(a,uint32(aS))=aT-dg*df
aU=aS+4
fO= *_i32(a,uint32(aU))
dh=fO+dg
*_i32(a,uint32(aU))=dh
di=de-1
if di!=0{aS=aU
aT=dh
de=di
goto aV
}
goto h
aT:aI=cT
aJ=cT
aK=e
aW:if uint32(aI)<42{aP=aI
goto q
}
aL=0
if N==aL{aP=aL
goto q
}
fC= *_i32(a,uint32(e))
aM=e
aN=fC
cY=N
aX:cZ=10000
c0=base.I32_div_u_s(aN,cZ)
*_i32(a,uint32(aM))=aN-c0*cZ
aO=aM+4
fD= *_i32(a,uint32(aO))
c1=fD+c0
*_i32(a,uint32(aO))=c1
c2=cY-1
if c2!=0{aM=aO
aN=c1
cY=c2
goto aX
}
aP=aL
q:if f==0{goto r
}
c3=aJ<<2
aQ=n+c3
c4=0
if f!=1{goto aY
}
c9=c4
aZ:da=c9<<2
db=da+(e+c3)
fK= *_i32(a,uint32(db))
fL= *_i32(a,uint32(n+da))
fM= *_i32(a,uint32(aQ))
*_i32(a,uint32(db))=fK+fL*fM
r:dc=1
dd=aJ+dc
if dd!=f{aI=aP+dc
aJ=dd
aK=aK+4
goto aW
}
goto aU
aY:w=aK
O=n
c5=c4
a0:fE= *_i32(a,uint32(w))
fF= *_i32(a,uint32(O))
fG= *_i32(a,uint32(aQ))
*_i32(a,uint32(w))=fE+fF*fG
c6=4
c7=w+c6
fH= *_i32(a,uint32(c7))
fI= *_i32(a,uint32(O+c6))
fJ= *_i32(a,uint32(aQ))
*_i32(a,uint32(c7))=fH+fI*fJ
c8=8
aR=c5+2
if f&-2!=aR{w=w+c8
O=O+c8
c5=aR
goto a0
}
if f&1==0{goto r
}
c9=aR
goto aZ
aq:Q=0
dn=dm
a1:R=Q+J
S=Q+P
fQ= *_i32(a,uint32(S))
*_i32(a,uint32(R))=fQ
aX=4
fR= *_i32(a,uint32(S+aX))
*_i32(a,uint32(R+aX))=fR
do=8
fS= *_i32(a,uint32(S+do))
*_i32(a,uint32(R+do))=fS
dp=12
fT= *_i32(a,uint32(S+dp))
*_i32(a,uint32(R+dp))=fT
aY=dn+aX
if j&-4!=aY{Q=Q+16
dn=aY
goto a1
}
if dl==0{goto o
}
dq=aY
goto ar
at:a1=dk
a2=j
a3=j
a4=P
b1=fe
b2=bZ
a5=J
d=a1
g=a2
k=a3
c=a4
b0=b1
ff=b2
x=a5
a2:dw=1
y=g<<(uint(dw)%32)
dx=0
if g!=dw{goto s
}
if g!=1{goto s
}
dy= *_i32(a,uint32(c))
a6=dy*dy
*_i32(a,uint32(d))=a6
if y!=2{goto i
}
dz=10000
dA=base.I32_div_u_s(a6,dz)
*_i32(a,uint32(d)+4)=dA
*_i32(a,uint32(d))=a6-dA*dz
a3:dX=g<<3
dY=4
dZ=y|1
bk=dX+d-dY
d0=dZ
bl=dZ+k
bm=c+(dX+k<<2)-dY
a4:d1=4
d2=1
l=d0-d2
f8= *_i32(a,uint32(bk))
if f8==0{bk=bk-d1
d0=l
bl=bl-d2
bm=bm-d1
goto a4
}
if ff&2==0{goto a5
}
V=l+k
d3=0
if k!=1{goto t
}
if l!=1{goto t
}
f9= *_i32(a,uint32(d))
ga= *_i32(a,uint32(x))
bn=f9*ga
*_i32(a,uint32(c))=bn
if V!=2{goto j
}
d4=10000
d5=base.I32_div_u_s(bn,d4)
*_i32(a,uint32(c)+4)=d5
*_i32(a,uint32(c))=bn-d5*d4
a6:bB=bm
es=bl
a7:et=es-1
gp= *_i32(a,uint32(bB))
if gp==0{bB=bB-4
es=et
goto a7
}
bC=et
bD=c
eu=x
a8:fg=int64(uint64(b0)>>1)
if fg!=0{a1=eu
a2=l
a3=bC
a4=d
b1=fg
b2=b0
a5=bD
d=a1
g=a2
k=a3
c=a4
b0=b1
ff=b2
x=a5
goto a2
}
bE=bC
bF=bD
goto au
i:goto a3
s:if y==0{goto u
}
dB=y<<2
if dB==0{goto u
}
base.MemoryFill(m,d,int32(0),dB)
u:T=y-1
if g!=0{goto a9
}
ba:if T==0{goto i
}
f6= *_i32(a,uint32(d))
bh=d
bi=f6
dS=T
bb:dT=10000
dU=base.I32_div_u_s(bi,dT)
*_i32(a,uint32(bh))=bi-dU*dT
bj=bh+4
f7= *_i32(a,uint32(bj))
dV=f7+dU
*_i32(a,uint32(bj))=dV
dW=dS-1
if dW!=0{bh=bj
bi=dV
dS=dW
goto bb
}
goto i
a9:a7=dx
a8=dx
a9=d
bc:if uint32(a7)<42{be=a7
goto v
}
ba=0
if T==ba{be=ba
goto v
}
fV= *_i32(a,uint32(d))
bb=d
bc=fV
dC=T
bd:dD=10000
dE=base.I32_div_u_s(bc,dD)
*_i32(a,uint32(bb))=bc-dE*dD
bd=bb+4
fW= *_i32(a,uint32(bd))
dF=fW+dE
*_i32(a,uint32(bd))=dF
dG=dC-1
if dG!=0{bb=bd
bc=dF
dC=dG
goto bd
}
be=ba
v:if g==0{goto w
}
dH=a8<<2
bf=c+dH
dI=0
if g!=1{goto be
}
dN=dI
bf:dO=dN<<2
dP=dO+(d+dH)
f3= *_i32(a,uint32(dP))
f4= *_i32(a,uint32(c+dO))
f5= *_i32(a,uint32(bf))
*_i32(a,uint32(dP))=f3+f4*f5
w:dQ=1
dR=a8+dQ
if dR!=g{a7=be+dQ
a8=dR
a9=a9+4
goto bc
}
goto ba
be:z=a9
U=c
dJ=dI
bg:fX= *_i32(a,uint32(z))
fY= *_i32(a,uint32(U))
fZ= *_i32(a,uint32(bf))
*_i32(a,uint32(z))=fX+fY*fZ
dK=4
dL=z+dK
f0= *_i32(a,uint32(dL))
f1= *_i32(a,uint32(U+dK))
f2= *_i32(a,uint32(bf))
*_i32(a,uint32(dL))=f0+f1*f2
dM=8
bg=dJ+2
if g&-2!=bg{z=z+dM
U=U+dM
dJ=bg
goto bg
}
if g&1==0{goto w
}
dN=bg
goto bf
a5:bC=k
bD=x
eu=c
goto a8
j:goto a6
t:if V==0{goto x
}
d6=V<<2
if d6==0{goto x
}
base.MemoryFill(m,c,int32(0),d6)
x:W=V-1
if k!=0{goto bh
}
bi:if W==0{goto j
}
gm= *_i32(a,uint32(c))
by=c
bz=gm
en=W
bj:eo=10000
ep=base.I32_div_u_s(bz,eo)
*_i32(a,uint32(by))=bz-ep*eo
bA=by+4
gn= *_i32(a,uint32(bA))
eq=gn+ep
*_i32(a,uint32(bA))=eq
er=en-1
if er!=0{by=bA
bz=eq
en=er
goto bj
}
goto j
bh:bo=d3
bp=d3
bq=c
bk:if uint32(bo)<42{bv=bo
goto y
}
br=0
if W==br{bv=br
goto y
}
gb= *_i32(a,uint32(c))
bs=c
bt=gb
d7=W
bl:d8=10000
d9=base.I32_div_u_s(bt,d8)
*_i32(a,uint32(bs))=bt-d9*d8
bu=bs+4
gc= *_i32(a,uint32(bu))
ea=gc+d9
*_i32(a,uint32(bu))=ea
eb=d7-1
if eb!=0{bs=bu
bt=ea
d7=eb
goto bl
}
bv=br
y:if l==0{goto z
}
ec=bp<<2
bw=x+ec
ed=0
if l!=1{goto bm
}
ei=ed
bn:ej=ei<<2
ek=ej+(c+ec)
gj= *_i32(a,uint32(ek))
gk= *_i32(a,uint32(d+ej))
gl= *_i32(a,uint32(bw))
*_i32(a,uint32(ek))=gj+gk*gl
z:el=1
em=bp+el
if em!=k{bo=bv+el
bp=em
bq=bq+4
goto bk
}
goto bi
bm:A=bq
X=d
ee=ed
bo:gd= *_i32(a,uint32(A))
ge= *_i32(a,uint32(X))
gf= *_i32(a,uint32(bw))
*_i32(a,uint32(A))=gd+ge*gf
ef=4
eg=A+ef
gg= *_i32(a,uint32(eg))
gh= *_i32(a,uint32(X+ef))
gi= *_i32(a,uint32(bw))
*_i32(a,uint32(eg))=gg+gh*gi
eh=8
bx=ee+2
if l&-2!=bx{A=A+eh
X=X+eh
ee=bx
goto bo
}
if l&1==0{goto z
}
ei=bx
goto bn
av:ev=o-h
goto aw
ax:Y=0
goto ay
az:base.MemoryFill(m,bG,int32(0),Y)
goto aA
aB:ez=o
goto aC
aD:bI=eB
bJ=bF
eC=bH
bp:eD= *_i32(a,uint32(bJ))
eE=100
eF=base.I32_div_u_s(eD,eE)
eG=int32(*_u8(a,uint32(eD-eF*eE)+uint32(_consts[32])))
eH=4
eI=3855
eJ=int32(*_u8(a,uint32(eF)+uint32(_consts[32])))
*_i32(a,uint32(bI-3))=(eG<<(uint(eH)%32)|eG)&eI<<16|(eJ<<(uint(eH)%32)|eJ)&eI
eK=4
eL=bI-eK
eM=eC-1
if eM!=0{bI=eL
bJ=bJ+eK
eC=eM
goto bp
}
bK=eL
goto aE
aF:gs= *_i32(a,uint32(bF+bH<<2))
bL=bK
bM=gs
bq:eN=10
eO=base.I32_div_u_s(bM,eN)
gt=bM-eO*eN
*_u8(a,uint32(bL))=uint8(gt)
eP=bL-1
if uint32(ey)<=uint32(eP){bL=eP
bM=eO
goto bq
}
goto aG
V:eY=0
*_i32(a,uint32(b)+4)=eY
*_i32(a,uint32(b)+16)=eY
goto W
X:gB= *(*int32)(unsafe.Add(a,_consts[31]))
gC=Fn1036(m,gB,b,l2,ce)
a=m.M
gD=m.ExcPending
if gD!=0{goto b
}
Fn1045(m,B+12)
a=m.M
gE=m.ExcPending
if gE!=0{goto b
}
if gC!=0{goto br
}
eZ=4
bs:i=eZ
goto a
br:eZ=0
goto bs
Y:e2=l3
goto Z
}
func Fn3692(m*base.Module,l0 int32,l1 int32){a:=m.M
var a1,o,a2,a3,a4,K,a5,w,a6,a7,a8,j,a9,ba,L,aj int32
var bb,bc,bd,k,be,b,c,bf,bg,ak,bh,bi,al,x,N,O int32
var am,an,B,C,ao,ap,aq,bj,ar,bk,bl,bm,bn,as,P,at int32
var au,p,Q,D,bo,bp,bq,av,br,bs,aw,h,R,S,ax,T int32
var bt,ay,az,U,V,bu,bv,bw,aA,bx,aB,aC,aD,E,W,X int32
var aE,by,bz,bA,bB,aF,aG,F,q,aH,g,Y,n,bC,u,bD int32
var bE,aI,bF,bG,bH,G,aJ,aK,Z,aa,bI,ab,aL,aM,r,H int32
var aN,bJ,aO,bK,bL,aP,ac,aQ,l,ad,ae,i,bM,s,v,bN int32
var bO,aR,bP,bQ,I,aS,aT,af,ag,bR,ah,aU,aV,t,bS,bT int32
var aW,bU,bV,bW,bX,ai,aX,aY,d,e,f,bY,bZ,b0,b1,b2 int32
var b3,y,b4,b5,b6,b7,aZ,b8,b9,ca,cb,J,z,A,cc,a0 int32
var cd,ce int32
a1=m.G0
o=a1-16
m.G0=o
a2= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(o)+4)=o+8
*_i32(a,uint32(o))=o+12
a3=Fn11538(m,a2,8696614,o)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto g
}
K= *_i32(a,uint32(o)+12)
a5=m.G0
w=a5-16
m.G0=w
*_i32(a,uint32(w)+12)=0
a6=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if a6&1!=0{goto m
}
n:a8=m.G0
j=a8-16
m.G0=j
*_i32(a,uint32(j)+4)=0
a9=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if a9&1!=0{goto o
}
p:L=w+12
if L!=0{goto q
}
Fn37790(m,9260321,9126149,371,8872460)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:m.G0=o+16
return
a:return
m:Fn36001(m,1,9745562,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto n
o:Fn36001(m,1,9757249,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto p
r:J= *_i32(a,uint32(w)+12)
m.G0=w+16
if J!=0{goto s
}
*_i32(a,uint32(l1)+8)=2
goto g
q:aj=0
*_i32(a,uint32(L))=aj
if K==aj{goto h
}
bb=Fn37997(m,K)
a=m.M
*_i32(a,uint32(j)+12)=K
*_i32(a,uint32(j)+8)=bb
bc=Fn35948(m,j+8,j+4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto h
}
k= *_i32(a,uint32(j)+4)
be=m.G0
b=be-32
m.G0=b
c=j+8
if c!=0{goto t
}
Fn37790(m,9260270,9126149,3031,8431899)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:m.G0=j+16
goto r
f:m.G0=b+32
b9= *_i32(a,uint32(j)+12)
*_i32(a,uint32(L))=b9
Fn35949(m,k)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto h
i:b4=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if b4&4==0{goto f
}
b5= *_i32(a,uint32(c)+4)
if y!=0{goto u
}
aZ=9844351
v: *_i32(a,uint32(b)+8)=aZ
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=b5
Fn36001(m,4,9739252,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto f
t: *_i64(a,uint32(c))=0
bf=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if bf&4!=0{goto w
}
x:if k!=0{goto y
}
z:bh=Fn36095(m,9844351)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(c)+4)=bh
goto f
w: *_i32(a,uint32(b)+16)=64
Fn36001(m,4,9823518,b+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto x
A:al= -1
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=al
x=0
N=ak
O=al
am=0
B:an= *_i32(a,uint32(N))
if an==0{goto j
}
B=an
C=N+4
ao=0
C:ap= *_i32(a,uint32(C))
aq= *_i32(a,uint32(B)+16)
if aq&2!=0{goto D
}
bk=Fn35950(m,B+8,aq|64,b+28)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto j
}
bm= *_i32(a,uint32(b)+28)
bn= *_i32(a,uint32(C))
as=bm
P=bn
E:if ap!=0{goto F
}
at=2
G:au=at+ao+as
if P!=0{B=P
C=C+4
ao=au
goto C
}
p= -1
Q= *_i32(a,uint32(k+x<<2))
if Q==0{h=p
goto c
}
D= *_i32(a,uint32(Q))
if D==0{h=p
goto c
}
bo= *_i32(a,uint32(Q)+4)
if bo!=0{h=p
goto c
}
bp=int32(*_u8(a,uint32(D)+16))
if bp&1==0{h=p
goto c
}
bq= *_i32(a,uint32(D))
if bq!=2{h=p
goto c
}
av= *_i32(a,uint32(D)+4)
br=int32(*_u8(a,uint32(av)))
if br|32!=100{h=p
goto c
}
bs=int32(*_u8(a,uint32(av)+1))
if bs|32!=99{h=p
goto c
}
if O== -1{goto H
}
aw=O
I:h=aw
c:R=au+am
S=x+1
*_i32(a,uint32(b)+24)=S
ax= *_i32(a,uint32(k+S<<2))
if ax!=0{x=S
N=ax
O=h
am=R
goto B
}
T=Fn36085(m,R+1,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(c)+4)=T
if T==0{goto J
}
if h== -1{goto K
}
*_i32(a,uint32(b)+20)=x
E=0
if E<h{goto L
}
F=E
M:q=0
aH=b+20
g= *_i32(a,uint32(aH))
if q<=g{goto N
}
Fn37790(m,9436182,9126149,2498,8748965)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:ak= *_i32(a,uint32(k))
if ak!=0{goto A
}
goto z
j:goto f
D:bj= *_i32(a,uint32(B)+8)
ar=1
as=bj<<(uint(ar)%32)|ar
P=ap
goto E
F:at=3
goto G
H:aw=x
goto I
J:y= -10
goto i
K:ay= *_i32(a,uint32(k))
if ay!=0{goto O
}
aB=T
P:aC=R-2
*_i32(a,uint32(c))=aC
aD=0
*_u8(a,uint32(aC+aB))=uint8(aD)
y=aD
goto i
O:az=ay
U=0
V=k+4
Q:bu= *_i32(a,uint32(c)+4)
Fn35955(m,az,bu+U,64,b+28)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(b)+28)
aA= *_i32(a,uint32(V))
if aA!=0{az=aA
U=bw+U
V=V+4
goto Q
}
bx= *_i32(a,uint32(c)+4)
aB=bx
goto P
L:W=E
X=k
aE=h
R:by= *_i32(a,uint32(X))
bz= *_i32(a,uint32(c)+4)
Fn35955(m,by,bz+W,64,b+28)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+28)
aF=bB+W
aG=aE-1
if aG!=0{W=aF
X=X+4
aE=aG
goto R
}
F=aF
goto M
S:if f!=0{y=E
goto i
}
b1= *_i32(a,uint32(c)+4)
Fn36083(m,b1,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(c)+4)=0
goto j
k:Fn37790(m,9260937,9126149,2509,8748965)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:Fn37790(m,9260921,9126149,2506,8748965)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
N:Y= *_i32(a,uint32(k+g<<2))
if Y==0{goto l
}
n= *_i32(a,uint32(Y))
if n==0{goto k
}
bC= *_i32(a,uint32(Y)+4)
if bC!=0{goto T
}
u=1
bD=int32(*_u8(a,uint32(n)+16))
if bD&u==0{d=g
e=u
f=q
goto b
}
bE= *_i32(a,uint32(n))
if bE!=2{d=g
e=u
f=q
goto b
}
aI= *_i32(a,uint32(n)+4)
bF=int32(*_u8(a,uint32(aI)))
if bF|32!=100{d=g
e=u
f=q
goto b
}
bG=int32(*_u8(a,uint32(aI)+1))
if bG|32!=99{d=g
e=u
f=q
goto b
}
bH= *_i32(a,uint32(c)+4)
G= *_i32(a,uint32(n)+12)
aJ= *_i32(a,uint32(n)+8)
aK= -1
if G==0{r=aK
goto d
}
if aJ==0{r=aK
goto d
}
Z=1
aa=int32(*_u8(a,uint32(G)))
if uint32((aa-127)&255)<162{r=Z
goto d
}
switch aa-58{case 0,2:r=Z
goto d
default:}
bI=int32(*_u8(a,uint32(G+aJ-1)))
if 93<uint32((bI-33)&255){r=Z
goto d
}
ab=G+1
aL=aa
U:if uint32((aL-32)&255)<95{goto V
}
r=1
d:if r!=0{d=g
e=u
f=q
goto b
}
H=F+bH
aN=1
bJ= *_i32(a,uint32(n)+8)
aO=bJ+aN
if aO!=0{goto W
}
X:bL= *_i32(a,uint32(n)+8)
aP=bL+1
if g==0{goto Y
}
ac=g<<2+k-4
aQ=g
l=aP
ad=g+1
Z:ae= *_i32(a,uint32(ac))
if ae==0{goto l
}
i= *_i32(a,uint32(ae))
if i==0{goto k
}
bM= *_i32(a,uint32(ae)+4)
if bM==0{goto aa
}
d=ad-2
e=l
f=1
b: *_i32(a,uint32(aH))=d
*_i32(a,uint32(c))=F+e-1
goto S
T:d=g
e=1
f=q
goto b
V:aM=int32(*_u8(a,uint32(ab)))
if aM!=0{ab=ab+1
aL=aM
goto U
}
r=0
goto d
W:bK= *_i32(a,uint32(n)+12)
base.MemoryCopy(m,H,bK,aO)
goto X
Y:d= -1
e=aP
f=aN
goto b
aa:s=1
v=aQ-s
bN=int32(*_u8(a,uint32(i)+16))
if bN&s==0{goto ab
}
bO= *_i32(a,uint32(i))
if bO!=2{goto ac
}
aR= *_i32(a,uint32(i)+4)
bP=int32(*_u8(a,uint32(aR)))
if bP|32!=100{goto ad
}
bQ=int32(*_u8(a,uint32(aR)+1))
if bQ|32!=99{goto ae
}
I= *_i32(a,uint32(i)+12)
aS= *_i32(a,uint32(i)+8)
aT= -1
if I==0{t=aT
goto e
}
if aS==0{t=aT
goto e
}
af=1
ag=int32(*_u8(a,uint32(I)))
if uint32((ag-127)&255)<162{t=af
goto e
}
switch ag-58{case 0,2:t=af
goto e
default:}
bR=int32(*_u8(a,uint32(I+aS-1)))
if 93<uint32((bR-33)&255){t=af
goto e
}
ah=I+1
aU=ag
af:if uint32((aU-32)&255)<95{goto ag
}
t=1
e:if t!=0{goto ah
}
if l!=0{goto ai
}
aj:aW= *_i32(a,uint32(i)+8)
if aW!=0{goto ak
}
al:bV= *_i32(a,uint32(i)+8)
bW=46
*_u8(a,uint32(H+bV))=uint8(bW)
bX= *_i32(a,uint32(i)+8)
ai=1
aX=bX+l+ai
aY=ad-ai
if uint32(ai)<uint32(aY){ac=ac-4
aQ=v
l=aX
ad=aY
goto Z
}
d= -1
e=aX
f=s
goto b
ab:d=v
e=l
f=s
goto b
ac:d=v
e=l
f=s
goto b
ad:d=v
e=l
f=s
goto b
ae:d=v
e=l
f=s
goto b
ag:aV=int32(*_u8(a,uint32(ah)))
if aV!=0{ah=ah+1
aU=aV
goto af
}
t=0
goto e
ah:d=v
e=l
f=0
goto b
ai:bS= *_i32(a,uint32(i)+8)
bT= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,H+bS+1,bT+F,l)
goto aj
ak:bU= *_i32(a,uint32(i)+12)
base.MemoryCopy(m,H,bU,aW)
goto al
u:b6=Fn35913(m,y)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aZ=b6
goto v
s:z=Fn37997(m,J)
a=m.M
A=Fn11462(m,(z+28)&-8)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(A)+16)=z
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
a0=A+20
if z!=0{goto am
}
an: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=A
cd=0
*_u8(a,uint32(z+a0))=uint8(cd)
Fn35945(m,J)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto g
am:base.MemoryCopy(m,a0,J,z)
goto an
}
func Fn4587(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,ad,ae,af,ag,ah,ai,B,a4,a5,aj,ak,al,am,C int32
var t,c,d,f,r,b,a6,a7,a8,a9,ba,bb,bc,an,bd,u int32
var D,E,F,G,ao,be,H,I,bf,bg,g,J,K,ap,L,aq int32
var N,O,bh,h,P,Q,R,ar,v,bi,bj,S,T,bk,w,bl int32
var U,as,bm,bn,bo,l,s,bp,V,at,bq,br,bs,bt,x,y int32
var au,av,aw,ax,ay,az,W,bu,bv,aA,aB,z,A,X,aC,aD int32
var aE,aF,aG,aH,Y,bw,bx,aI,aJ,Z,aK,aL,aM,aN,aO,aP int32
var aQ,aR,aS,aT,e,aa,aU,aV,aW,aX,aY,aZ,ab,by,bz,a0 int32
var a1,ac,a2,a3,bA,i,j,k,n,o int32
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l2))
if uint32(p-q)<uint32(l1){goto l
}
if l1==0{k=l2
n=q
o=p
goto c
}
al=q
am=p
m:C=l0
t=l1
c=l2
d=al
f=am
n:r=t-1
b= *_i32(a,uint32(C))
if b==0{goto o
}
if uint32(b)<=1105{goto p
}
if uint32(b+-8192)<=1602{goto q
}
if uint32(b-12288)<=981{goto r
}
if uint32(b-19968)<=20991{goto s
}
if uint32(b-63744)<=302{goto t
}
if uint32(b-65072)<=31{goto u
}
if uint32(b-65104)<=31{goto v
}
if uint32(b-65280)<=254{goto w
}
u=b-57344
if 2148<uint32(u){goto h
}
if uint32(b)<59238{goto x
}
D=32
E=0
y:F=int32(uint32(D+E)>>1)
G=F*6
ao=int32(*_u16(a,uint32(G)+uint32(_consts[34])))
if uint32(b)<uint32(ao){goto z
}
be=int32(*_u16(a,uint32(G)+uint32(_consts[35])))
if uint32(b&65535)<=uint32(be){goto A
}
H=D
I=F+1
B:if uint32(I)<uint32(H){D=H
E=I
goto y
}
h:if 7981<uint32(b-11905){h=0
goto f
}
J=78
K=0
C:ap=J+K
L=int32(uint32(ap)>>1)
aq=int32(*_u16(a,uint32(ap&-2)+uint32(_consts[36])))
if b<aq{goto D
}
if uint32(b)<=uint32(aq){goto E
}
N=J
O=L+1
F:if O<=N{J=N
K=O
goto C
}
h=0
f:if 65407<uint32(b-128){l=h
goto g
}
if h!=0{l=h
goto g
}
P=205
Q=0
G:R=P+Q
ar=1
v=R>>(uint(ar)%32)
bi=int32(*_u16(a,uint32(R&2147483646<<(uint(ar)%32))+uint32(_consts[37])))
if uint32(b)<uint32(bi){goto H
}
bj=int32(*_u16(a,uint32(R<<1|2)+uint32(_consts[37])))
if uint32(b&65535)<=uint32(bj){goto I
}
S=P
T=v+1
J:if T<=S{P=S
Q=T
goto G
}
i: *_i32(a,uint32(c)+4)=f
*_i32(a,uint32(c))=d
Fn4757(m,b,3357,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto d
}
x= *_i32(a,uint32(c)+4)
y= *_i32(a,uint32(c))
if uint32(r)<=uint32(x-y){i=y
j=x
goto e
}
au= *_i32(a,uint32(c)+24)
av=1
aw=x-au-20
ax=int32(uint32(aw)>>(uint(av)%32))
if uint32(r)<uint32(ax){goto K
}
ay=r
L:az=ay+aw
W=Fn11479(m,au,av,az,21)
a=m.M
bu=m.ExcPending
if bu!=0{goto d
}
if W==0{k=c
n=y
o=x
goto c
}
bv= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=W
aA=20
aB=W+aA
i=aB+(y-bv)-aA
j=az+aB
e:if r!=0{C=C+4
t=r
d=i
f=j
goto n
}
k=c
n=i
o=j
c: *_i32(a,uint32(k)+4)=o
*_i32(a,uint32(k))=n
return
l:ad= *_i32(a,uint32(l2)+24)
ae=1
af=p-ad-20
ag=int32(uint32(af)>>(uint(ae)%32))
if uint32(l1)<uint32(ag){goto M
}
ah=l1
N:ai=ah+af
B=Fn11479(m,ad,ae,ai,21)
a=m.M
a4=m.ExcPending
if a4!=0{goto d
}
if B==0{k=l2
n=q
o=p
goto c
}
a5= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
aj=20
ak=B+aj
al=ak+(q-a5)-aj
am=ai+ak
goto m
M:ah=ag
goto N
d:return
o:a6=0
*_u8(a,uint32(d))=uint8(a6)
i=d+1
j=f
goto e
a:aa=t+1
if uint32(f-d)<uint32(aa){goto O
}
ac=d
a2=f
P:a3=8
bA=e<<(uint(a3)%32)|int32(uint32(e&65280)>>(uint(a3)%32))
*_u16(a,uint32(ac))=uint16(bA)
i=ac+2
j=a2
goto e
x:if uint32(b)<=58565{goto Q
}
aO=b+6970
aP=65535
aQ=96
aR=base.I32_div_u_s(aO&aP,aQ)
aS=(aO-aR*aQ)&aP
if 62<uint32(aS){goto R
}
aT=64
S:e=aR<<8+(aT+aS)+41216
goto a
j:X=t+3
if uint32(f-d)<uint32(X){goto T
}
Z=d
aK=f
U:aL=8
*_i32(a,uint32(Z))=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(aL)%32))^base.I32_rotr(A,aL)
i=Z+4
j=aK
goto e
k:if uint32(z)<16777216{e=z
goto a
}
A=z
goto j
V:if 127<uint32(l){z=l
goto k
}
*_u8(a,uint32(d))=uint8(l)
i=d+1
j=f
goto e
g:s=b-65536
if uint32(s)<=1048575{goto W
}
if l!=0{goto V
}
goto i
b:if g!=0{l=g
goto g
}
goto h
A:bg=int32(*_u16(a,uint32(G)+uint32(_consts[38])))
g=bg+(b-ao)
goto b
X:e=64925
goto a
Y:bf=int32(*_u16(a,uint32(b<<1)+uint32(_consts[39])))
g=bf
goto b
p:if b!=505{goto Y
}
e=43199
goto a
q:if b!=8364{a7=int32(*_u16(a,uint32(b<<1)+uint32(_consts[40])))
g=a7
goto b
}
e=41699
goto a
r:a8=int32(*_u16(a,uint32(b<<1)+uint32(_consts[41])))
g=a8
goto b
s:a9=int32(*_u16(a,uint32(b<<1)+uint32(_consts[42])))
g=a9
goto b
t:if b<=63974{goto Z
}
switch b-63975{case 0:goto aa
default:case 10:goto ab
}
ac:if 29<uint32(b-64012){h=0
goto f
}
ba=int32(*_u16(a,uint32(b<<1)+uint32(_consts[43])))
g=ba
goto b
Z:if b==63788{goto ad
}
if b==63865{goto X
}
if b!=63893{goto ac
}
e=64926
goto a
ad:e=64924
goto a
ab:e=64928
goto a
aa:e=64927
goto a
u:bb=int32(*_u16(a,uint32(b<<1)+uint32(_consts[44])))
g=bb
goto b
v:bc=int32(*_u16(a,uint32(b<<1)+uint32(_consts[44])))
g=bc
goto b
w:an=b&255
if an==4{goto ae
}
if an==94{goto af
}
if uint32(b-65281)<=92{goto ag
}
if 5<uint32(b-65504){h=0
goto f
}
bd=int32(*_u16(a,uint32(b<<1)+uint32(_consts[45])))
g=bd
goto b
ae:e=41447
goto a
af:e=41387
goto a
ag:e=b-23392
goto a
z:H=F
I=E
goto B
E:bh=int32(*_u16(a,uint32(L<<1)+uint32(_consts[46])))
h=bh
goto f
D:N=L-1
O=K
goto F
I:if v<0{goto i
}
bk=int32(*_u16(a,uint32(v<<1)+uint32(_consts[47])))
w=b-bk
bl=base.I32_div_u_s(w,int32(12600))
U=10
as=base.I32_div_u_s(w,U)
bm=base.I32_rem_u_s(as,int32(126))
bn=base.I32_div_u_s(w,int32(1260))
bo=base.I32_rem_u_s(bn,U)
z=bl<<24+(bm<<8+(w-as*U)+33024|bo<<16)-2127560656
goto k
H:S=v-1
T=Q
goto J
W:bp=base.I32_div_u_s(s,int32(12600))
V=10
at=base.I32_div_u_s(s,V)
bq=base.I32_rem_u_s(at,int32(126))
br=base.I32_div_u_s(s,int32(1260))
bs=base.I32_rem_u_s(br&65535,V)
A=bp<<24-1879048192|(bq<<8+(s-at*V)+33024|bs<<16)|3145776
goto j
K:ay=ax
goto L
T:aC= *_i32(a,uint32(c)+24)
aD=1
aE=f-aC-20
aF=int32(uint32(aE)>>(uint(aD)%32))
if uint32(X)<uint32(aF){goto ah
}
aG=X
ai:aH=aG+aE
Y=Fn11479(m,aC,aD,aH,21)
a=m.M
bw=m.ExcPending
if bw!=0{goto d
}
if Y==0{k=c
n=d
o=f
goto c
}
bx= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=Y
aI=20
aJ=Y+aI
Z=aJ+(d-bx)-aI
aK=aJ+aH
goto U
ah:aG=aF
goto ai
Q:aM=base.I32_div_u_s(u&65535,int32(94))
if uint32(u)<564{goto aj
}
aN=242
ak:e=(aM+aN)<<8|(u-aM*94+161)&65535
goto a
aj:aN=170
goto ak
R:aT=65
goto S
O:aU= *_i32(a,uint32(c)+24)
aV=1
aW=f-aU-20
aX=int32(uint32(aW)>>(uint(aV)%32))
if uint32(aa)<uint32(aX){goto al
}
aY=aa
am:aZ=aY+aW
ab=Fn11479(m,aU,aV,aZ,21)
a=m.M
by=m.ExcPending
if by!=0{goto d
}
if ab==0{k=c
n=d
o=f
goto c
}
bz= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ab
a0=20
a1=ab+a0
ac=a1+(d-bz)-a0
a2=a1+aZ
goto P
al:aY=aX
goto am
}
func Fn6660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,bn,bo,bp,bq,br,j,bs,F,Z,l,x,G,H int64
var bt,b,bu,aa,bv,c,d,bw,bx,by,bz,n,bA,bB,ab,I int32
var bC,y,o,bD,bE,ac,ad,ae,bF,J,bG,bH,bI,af,bJ,bK int32
var bL,ag,bM,g,bN,ah,bO,z,ai,aj,A,B,ak,al,bP,am int32
var an,ao,ap,aq,ar,as,e,f,at,au,bQ,av,aw,bR,ax,ay int32
var bS,az,aA,bT,aB,aC,C,bU,bV,bW,bX,aD,bY,K,p,aE int32
var q,aF,bZ,aG,b0,aH,aI,b1,L,b2,b3,b4,aJ,k,aK,aL int32
var aM,b5,h,r,aN,aO,N,b6,O,b7,b8,P,b9,aP,ca,cb int32
var s,t,aQ,cc,aR,cd,aS,aT,ce,aU,cf,cg,aV,ch,aW,ci int32
var aX,aY,aZ,u,cj,a0,a1,a2,a3,v,ck,cl,cm,Q,R,S int32
var a4,cn,D,w,co,cp,a5,a6,a7,cq,T,cr,cs,ct,cu,U int32
var a8,a9,cv,ba,cw,bb,E,cx,bc,cy,cz,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,bd,cK,be,cL,cM,cN,bf,cO,bg,bh,cP int32
var cQ,cR,V,bi,cS,bj,cT,bk,cU,cV,W,X,cW,cX,cY,cZ int32
var bl,c0,c1,c2,bm,c3,c4,i int32
_,_,_,_,_=bH,b3,ct,cB,cH
Y=0
bt=m.G0
b=bt-80
m.G0=b
bu=int32(*_u8(a,uint32(l0)+24))
if bu==8{goto o
}
p: *_i32(a,uint32(l1)+8)=2
i=b
b:m.G0=i+80
return
q:d= *_i32(a,uint32(l0)+28)
bw= *_i32(a,uint32(c)+12)
if bw!=0{goto r
}
g=Fn11470(m,d,16)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[48]))
bO= *_i32(a,uint32(ah)+28)
if uint32(bO)<uint32(d){C= -1
goto d
}
z=0
if d==z{C=z
goto d
}
ai=ah+48
aj=d&3
if aj==0{goto s
}
A=g
B=ai
ak=aj
t:bn= *_i64(a,uint32(B))
al=8
bP= *_i32(a,uint32(B+al))
*_i32(a,uint32(A+al))=bP
*_i64(a,uint32(A))=bn
am=16
an=B+am
ao=A+am
ap=ak-1
if ap!=0{A=ao
B=an
ak=ap
goto t
}
aq=ao
ar=an
as=d& -4
u:if uint32(d)<4{C=z
goto d
}
e=aq
f=ar
at=as
v:bo= *_i64(a,uint32(f))
au=8
bQ= *_i32(a,uint32(f+au))
*_i32(a,uint32(e+au))=bQ
*_i64(a,uint32(e))=bo
av=16
bp= *_i64(a,uint32(f+av))
aw=24
bR= *_i32(a,uint32(f+aw))
*_i32(a,uint32(e+aw))=bR
*_i64(a,uint32(e+av))=bp
ax=32
bq= *_i64(a,uint32(f+ax))
ay=40
bS= *_i32(a,uint32(f+ay))
*_i32(a,uint32(e+ay))=bS
*_i64(a,uint32(e+ax))=bq
az=48
br= *_i64(a,uint32(f+az))
aA=56
bT= *_i32(a,uint32(f+aA))
*_i32(a,uint32(e+aA))=bT
*_i64(a,uint32(e+az))=br
aB= -64
aC=at-4
if aC!=0{e=e-aB
f=f-aB
at=aC
goto v
}
C=z
d:if C== -1{goto w
}
if d==1{goto x
}
aD=Fn13254(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if d<=0{k=aD
goto y
}
K=aD
z:p=g
aE=d
A:q= *_i32(a,uint32(p))
aF=p+8
bZ=int32(*_u8(a,uint32(aF)))
if bZ!=10{goto B
}
aH= *_i32(a,uint32(q)+8)
aI= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+56)=aI
b1= *_i32(a,uint32(q)+12)
*_i32(a,uint32(b)+52)=b1
*_i32(a,uint32(b)+48)=aH
if aI&65280==0{goto f
}
L=aH
C:b2= *_i32(a,uint32(L))
*_i32(a,uint32(L))=b2+1
f:b3=Fn13301(m,K,b+48)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aJ=aE-1
if aJ!=0{p=p+16
aE=aJ
goto A
}
k=K
y:aK= *_i32(a,uint32(k)+24)
if aK==0{goto D
}
h=k
r=aK
aN=3
aO=0
E:N=Fn11470(m,r,4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
O=Fn11470(m,r,4)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(c))
P=Fn11470(m,b8,4)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aP= *_i32(a,uint32(h)+20)
if aP!=0{goto F
}
G:u=Fn11462(m,(l3+28)&56)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(u)+16)=l3
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
a0=u+20
if l3!=0{goto H
}
I:a1=0
*_u8(a,uint32(l3+a0))=uint8(a1)
*_i32(a,uint32(b)+72)=262
*_i32(a,uint32(b)+64)=u
a2= *_i32(a,uint32(c))
if a1<a2{goto J
}
G=Y
K:bj= *_i32(a,uint32(b)+64)
cT= *_i32(a,uint32(bj))
bk=cT-1
*_i32(a,uint32(bj))=bk
if bk!=0{H=G
goto g
}
cU= *_i32(a,uint32(b)+64)
Fn13802(m,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
H=G
g: *_i64(a,uint32(l1))=H
W=b
X=4
h: *_i32(a,uint32(l1)+8)=X
Fn11415(m,N)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn11415(m,O)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn11415(m,P)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if aO|base.B2i32(aN&255==0)!=0{goto i
}
cZ= *_i32(a,uint32(h))
bl=cZ-1
*_i32(a,uint32(h))=bl
if bl!=0{goto i
}
Fn13802(m,h)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
i:Fn11415(m,g)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
i=W
goto b
o:aa=l0+16
bv= *_i32(a,uint32(aa))
c= *_i32(a,uint32(bv-8))
if c!=0{goto q
}
goto p
r: *_i32(a,uint32(b)+40)=0
bx= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+4)=bx
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+44
by=Fn11539(m,d,aa,9511120,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by== -1{goto L
}
n=Fn13254(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=n
bB= *_i32(a,uint32(b)+44)
if 0<bB{goto M
}
N:Fn6637(m,l0,l1,c,l2,l3,b- -64,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(n))
ag=bL-1
*_i32(a,uint32(n))=ag
if ag!=0{i=b
goto b
}
Fn13802(m,n)
a=m.M
bM=m.ExcPending
if bM==0{i=b
goto b
}
a:return
L: *_i32(a,uint32(l1)+8)=2
i=b
goto b
M:ab=0
I=8
O:bC= *_i32(a,uint32(b)+40)
y=bC+I
o= *_i32(a,uint32(y-8))
bD=int32(*_u8(a,uint32(y)))
if bD!=10{goto P
}
ad= *_i32(a,uint32(o)+8)
ae= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+56)=ae
bF= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+52)=bF
*_i32(a,uint32(b)+48)=ad
if ae&65280==0{goto j
}
J=ad
Q:bG= *_i32(a,uint32(J))
*_i32(a,uint32(J))=bG+1
j:bH=Fn13301(m,n,b+48)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
af=ab+1
bJ= *_i32(a,uint32(b)+44)
if af<bJ{ab=af
I=I+16
goto O
}
goto N
P:bE= *_i32(a,uint32(y-4))
ac= *_i32(a,uint32(y))
*_i32(a,uint32(b)+56)=ac
*_i32(a,uint32(b)+52)=bE
*_i32(a,uint32(b)+48)=o
if ac&65280!=0{J=o
goto Q
}
goto j
s:aq=g
ar=ai
as=d
goto u
w:Fn11415(m,g)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
i=b
goto b
e:Fn11415(m,g)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
i=b
goto b
D:c2= *_i32(a,uint32(k))
bm=c2-1
*_i32(a,uint32(k))=bm
if bm!=0{goto e
}
Fn13802(m,k)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto e
R:aL= *_i32(a,uint32(g))
aM= *_i32(a,uint32(aL)+24)
if aM==0{goto e
}
b5= *_i32(a,uint32(g)+8)
h=aL
r=aM
aN=int32(uint32(b5)>>8)
aO=1
goto E
x:bV=int32(*_u8(a,uint32(g)+8))
if bV==7{goto R
}
bW=Fn13254(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
K=bW
goto z
B: *_i32(a,uint32(b)+48)=q
aG= *_i32(a,uint32(aF))
*_i32(a,uint32(b)+56)=aG
b0= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+52)=b0
if aG&65280!=0{L=q
goto C
}
goto f
F:ca= *_i32(a,uint32(h)+8)
cb= *_i32(a,uint32(h)+16)
s=cb
t=0
aQ=aP
S:cc=int32(*_u8(a,uint32(s+8)))
switch cc{case 0:aY=t
goto k
default:case 6:goto T
}
aR=0
Fn10898(m,aR,1,9467377,aR)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
W=b
X=2
goto h
k:aZ=aQ-1
if aZ!=0{s=s+(32-ca<<2&16)
t=aY
aQ=aZ
goto S
}
goto G
T:aS=2
aT= *_i32(a,uint32(s))
ce= *_i32(a,uint32(aT)+16)
aU=O+t<<(uint(aS)%32)
cf=Fn6673(m,c,aT+20,ce,aU)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{W=b
X=aS
goto h
}
aV=2
*_i32(a,uint32(N+t<<(uint(aV)%32)))=s
ch= *_i32(a,uint32(aU))
aW=P+ch<<(uint(aV)%32)
ci= *_i32(a,uint32(aW))
aX=1
*_i32(a,uint32(aW))=ci+aX
aY=t+aX
goto k
H:base.MemoryCopy(m,a0,l2,l3)
goto I
J:a3=a2
v=0
j=Y
U:ck= *_i32(a,uint32(P+v<<2))
if ck!=0{goto V
}
V=a3
x=j
W:bi=v+1
if bi<V{a3=V
v=bi
j=x
goto U
}
cS=int32(*_u8(a,uint32(b)+73))
if cS==0{H=x
goto g
}
G=x
goto K
V:cl=Fn13254(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=cl
if 0<r{goto X
}
Y:cv=int32(*_u8(a,uint32(b)+33))
if cv==0{l=j
goto c
}
ba= *_i32(a,uint32(b)+24)
cw= *_i32(a,uint32(ba))
bb=cw-1
*_i32(a,uint32(ba))=bb
if bb!=0{l=j
goto c
}
Z=j
bh=b+24
Z:cP= *_i32(a,uint32(bh))
Fn13802(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
l=Z
c:cR= *_i32(a,uint32(c))
V=cR
x=l
goto W
aa:E=v<<4
cx= *_i32(a,uint32(c)+8)
bc=E+cx
cy=int32(*_u8(a,uint32(c)+16))
if cy==1{goto ab
}
cH=Fn12020(m,bc,b- -64,b+48,1,b+24)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
l:bs= *_i64(a,uint32(b)+48)
cJ=int32(*_u8(a,uint32(b)+33))
if cJ==0{goto m
}
bd= *_i32(a,uint32(b)+24)
cK= *_i32(a,uint32(bd))
be=cK-1
*_i32(a,uint32(bd))=be
if be!=0{goto m
}
cL= *_i32(a,uint32(b)+24)
Fn13802(m,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
m:F=j+bs
cN=int32(*_u8(a,uint32(b)+57))
if cN==0{l=F
goto c
}
bf= *_i32(a,uint32(b)+48)
cO= *_i32(a,uint32(bf))
bg=cO-1
*_i32(a,uint32(bf))=bg
if bg!=0{l=F
goto c
}
Z=F
bh=b+48
goto Z
X:Q=0
R=O
S=N
a4=r
ac:cn= *_i32(a,uint32(R))
if v==cn{goto ad
}
U=Q
ae:a8=4
a9=a4-1
if a9!=0{Q=U
R=R+a8
S=S+a8
a4=a9
goto ac
}
if U!=0{goto aa
}
goto Y
ad:D= *_i32(a,uint32(S))
w= *_i32(a,uint32(D))
co=int32(*_u8(a,uint32(D)+8))
if co!=10{goto af
}
a6= *_i32(a,uint32(w)+8)
a7= *_i32(a,uint32(w)+16)
*_i32(a,uint32(b)+56)=a7
cq= *_i32(a,uint32(w)+12)
*_i32(a,uint32(b)+52)=cq
*_i32(a,uint32(b)+48)=a6
if a7&65280==0{goto n
}
T=a6
ag:cr= *_i32(a,uint32(T))
*_i32(a,uint32(T))=cr+1
n:cs= *_i32(a,uint32(b)+24)
ct=Fn13301(m,cs,b+48)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
U=Q+1
goto ae
af: *_i32(a,uint32(b)+48)=w
cp= *_i32(a,uint32(D)+4)
a5= *_i32(a,uint32(D)+8)
*_i32(a,uint32(b)+56)=a5
*_i32(a,uint32(b)+52)=cp
if a5&65280!=0{T=w
goto ag
}
goto n
ab:Fn6675(m,bc,1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(c)+8)
cB=Fn12020(m,cA+E,b- -64,b+48,1,b+24)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(c)+8)
Fn6676(m,9254431,b+24,cD+E)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(c)+8)
Fn6678(m,cF+E,b+48,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto l
goto l
}
func Fn7091(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,bL,b,bM,aw,bN,A,ax,ay,bO,bP,bQ,j,q,bR,az int32
var T,bS,bT,bU,bV,s,aA,bW,bX,aB,bY,aC,bZ,aD,aE,B int32
var b0,aF,U,k,t,aG,b1,b2,aH,b3,aI,b4,aJ,aK,C,b5 int32
var aL,V,r,b6,b7,b8,b9,ca,cb,u,cc,cd,aM,ce,d,v int32
var cf,cg,ch,ci,aN,cj,aO,ck,aP,cl,aQ,cm,h,cn,w,co int32
var cp,aR,cq,e,c,cr,cs,ct,cu,aS,n,cv,aT,aU,aV,W int32
var X,aW,cw,aX,cx,aY,Y,aZ,Z,cy,a0,cz,a1,aa,cA,a2 int32
var ab,a3,D,E,a4,cB,cC,a5,ac,a6,ad,F,cD,x,a7,cE int32
var a8,cF,cG,cH,cI,a9,cJ,ba,cK,bb,cL,bc,cM,cN,bd,cO int32
var be,cP,bf,y,cQ,bg,bh,cR,bi,cS,o,ae,cT,bj,af,bk int32
var G,H,bl,cU,cV,bm,ag,bn,ah,I,cW,cX,cY,cZ,c0,c1 int32
var bo,bp,c2,bq,br,c3,c4,c5,bs,f,c6,c7,g,p,l,c8 int32
var c9,ai,aj,J,ak,bt,K,al,da,am,an,ao,bu,bv,bw,ap int32
var bx,aq,by,db,dc,dd,de,df,dg,dh,di,L,dj,dk,bz,dl int32
var dm,dn,bA,bB,ar,N,do,O,dp,dq,bC,dr,ds,dt,z,du int32
var as,dv,dw,dx,dy,dz,bD,P,dA,dB,Q,dC,dD,bE,bF,bG int32
var bH,dE int32
var dF,R,dG,dH,S,dI,dJ,bI,dK,dL,at,dM,bJ,dN,dO,au int64
var dP,av,bK int64
_,_,_,_,_,_,_,_,_=bU,b7,ch,cH,cZ,dc,dg,dK,dN
i=0
bL=m.G0
b=bL-96
m.G0=b
*_i32(a,uint32(b)+92)=i
bM= *_i32(a,uint32(l0)+28)
if bM!=2{goto H
}
A=l0- -64
ax=int32(*_u8(a,uint32(l0)+72))
if ax!=6{goto I
}
bQ= *_i32(a,uint32(A))
*_i32(a,uint32(b)+92)=bQ
n:j=l0+48
q= *_i32(a,uint32(l0)+16)
bR=int32(*_u8(a,uint32(l0)+56))
switch bR-6{case 0:goto J
case 1:goto K
case 2:goto L
default:}
c1= *(*int32)(unsafe.Add(a,_consts[50]))
bo=int32(*_u8(a,uint32(j)+8))
if bo==10{goto M
}
bq=j
br=bo
N:switch br&255-2{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
case 4:goto S
case 5:goto T
case 6:goto U
case 7:goto V
case 8,9,13,15:goto W
case 10:goto X
case 11:goto Y
case 12:goto Z
case 14:goto aa
case 16:goto ab
case 17:goto ac
default:bs=8793884
}
ad:f=bs
c: *_i32(a,uint32(b))=f
Fn11514(m,c1,1,8753952,b)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
b:m.G0=b+96
return
o:Fn11503(m,bG,bH,0,bF,bE)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto b
H:aw=2
Fn11502(m,aw,aw)
a=m.M
bN=m.ExcPending
if bN==0{bE=0
bF=i
bG=1
bH=i
goto o
}
a:return
I:if ax==4{goto ae
}
ay=2
bO=Fn11533(m,A,b+92,b+80,ay)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto n
}
bE=A
bF=28
bG=9
bH=ay
goto o
ae: *_i32(a,uint32(b)+92)=0
dF= *_i64(a,uint32(A))
*_i64(a,uint32(b)+80)=dF
goto n
d:c8= *_i32(a,uint32(g)+20)
c9= *_i32(a,uint32(g)+4)
ai=c8+int32(uint32(c9)>>14)&1
aj= *_i32(a,uint32(g)+28)
J= *_i32(a,uint32(b)+92)
if J!=0{goto af
}
bK= *_i64(a,uint32(b)+80)
if bK<0{goto ag
}
if uint64(bK)<uint64(base.I64_extend_i32_u(ai)){goto p
}
df= *(*int32)(unsafe.Add(a,_consts[50]))
dg=Fn11970(m,df,9004307,0)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
q:di=int32(*_u8(a,uint32(g)+6))
if di&4!=0{goto ah
}
ai:if l==0{goto b
}
Fn13803(m,j)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto b
aj:c7= *_i32(a,uint32(T)+12)
g=T
p=c7
l=i
goto d
L:bf= *_i32(a,uint32(j))
y= *_i32(a,uint32(bf)+16)
cQ= *(*int32)(unsafe.Add(a,_consts[51]))
if y==cQ{goto ak
}
bi=y+48
cS= *(*int32)(unsafe.Add(a,_consts[6]))
o= *_i32(a,uint32(cS)+100)
bJ= *_i64(a,uint32(o)+8)
if bJ==0{goto al
}
au=bJ
am:ae= *_i32(a,uint32(bi)+16)
cT= *_i32(a,uint32(bi)+12)
bj= *_i32(a,uint32(ae+(cT|base.I32_wrap_i64(au))<<2))
if bj== -1{goto an
}
af=bj+ae
bk= *_i32(a,uint32(af)+24)
if bk==o{ah=af
goto r
}
G=af
H=bk
ao:dP= *_i64(a,uint32(G)+16)
if dP!=au{goto g
}
if H==0{goto g
}
bl= *_i32(a,uint32(H)+16)
cU= *_i32(a,uint32(o)+16)
if bl!=cU{goto g
}
cV=Fn37983(m,H+20,o+20,bl)
a=m.M
if cV==0{ah=G
goto r
}
g:bm= *_i32(a,uint32(G)+12)
if bm== -1{goto ap
}
ag=bm+ae
bn= *_i32(a,uint32(ag)+24)
if bn!=o{G=ag
H=bn
goto ao
}
ah=ag
r:I=ah
s:if I!=0{goto aq
}
cX= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+64)=cX
*_i32(a,uint32(b)+68)=8956833
cY= *(*int32)(unsafe.Add(a,_consts[50]))
cZ=Fn11991(m,cY,0,8457039,b- -64)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto b
K:s= *_i32(a,uint32(j))
R=0
aA=0
bW=int32(*_u8(a,uint32(s)+8))
if bW&4!=0{goto ar
}
aC= *_i32(a,uint32(s)+16)
bZ= *_i32(a,uint32(s)+12)
aD= *_i32(a,uint32(aC+(bZ|base.I32_wrap_i64(R))<<2))
if aD== -1{U=aA
goto h
}
aE=aD
as:B=aE+aC
dH= *_i64(a,uint32(B)+16)
if dH!=R{goto t
}
b0= *_i32(a,uint32(B)+24)
if b0!=0{goto t
}
k=B
u:if k!=0{goto at
}
au:b6= *(*int32)(unsafe.Add(a,_consts[50]))
b7=Fn11970(m,b6,9531263,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
J:az= *_i32(a,uint32(j))
T=Fn12100(m,az)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if T!=0{goto aj
}
*_i32(a,uint32(b)+16)=az
bT= *(*int32)(unsafe.Add(a,_consts[50]))
bU=Fn11991(m,bT,0,8457133,b+16)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
av:b9=int32(*_u8(a,uint32(k)+8))
switch b9-6{case 0:goto aw
default:case 2:goto ax
}
aM=Fn13649(m,k)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aM==0{goto b
}
d=aM
v:v=Fn12028(m,d)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if v==0{goto ay
}
aP= *_i32(a,uint32(d)+4)
if aP&64!=0{h=v
goto e
}
cl= *_i32(a,uint32(d))
aQ=cl-1
*_i32(a,uint32(d))=aQ
if aQ!=0{h=v
goto e
}
if aP&128!=0{goto az
}
Fn11415(m,d)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
h=v
e:cn=int32(*_u8(a,uint32(r)+8))
if cn==6{goto aA
}
aR=Fn13649(m,r)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aR==0{goto b
}
e=aR
w:c=Fn13712(m,e,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=int32(*_u8(a,uint32(k)+8))
if cs!=8{goto f
}
ct= *(*int32)(unsafe.Add(a,_consts[51]))
if h!=ct{goto f
}
cu= *(*int32)(unsafe.Add(a,_consts[6]))
aS= *_i32(a,uint32(cu)+100)
n= *_i32(a,uint32(aS)+16)
cv= *_i32(a,uint32(c)+16)
if n!=cv{goto f
}
aT=20
aU=c+aT
aV=aS+aT
if aU==aV{goto aB
}
if n==0{goto x
}
W=aU
X=aV
aW=n
aC:cw=int32(*_u8(a,uint32(W)))
aX=int32(*_u8(a,uint32(cw)+uint32(_consts[52])))
cx=int32(*_u8(a,uint32(X)))
aY=int32(*_u8(a,uint32(cx)+uint32(_consts[52])))
if aX==aY{goto aD
}
Z=aX-aY
y:if Z!=0{goto f
}
cy= *_i32(a,uint32(k))
a0=Fn11802(m,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if a0!=0{x=a0
goto aE
}
f:a1=h+48
bI= *_i64(a,uint32(c)+8)
if bI==0{goto aF
}
at=bI
aG:aa= *_i32(a,uint32(a1)+16)
cA= *_i32(a,uint32(a1)+12)
a2= *_i32(a,uint32(aa+(cA|base.I32_wrap_i64(at))<<2))
if a2== -1{goto aH
}
ab=a2+aa
a3= *_i32(a,uint32(ab)+24)
if a3==c{ad=ab
goto z
}
D=ab
E=a3
aI:dM= *_i64(a,uint32(D)+16)
if dM!=at{goto i
}
if E==0{goto i
}
a4= *_i32(a,uint32(E)+16)
cB= *_i32(a,uint32(c)+16)
if a4!=cB{goto i
}
cC=Fn37983(m,E+20,c+20,a4)
a=m.M
if cC==0{ad=D
goto z
}
i:a5= *_i32(a,uint32(D)+12)
if a5== -1{goto aJ
}
ac=a5+aa
a6= *_i32(a,uint32(ac)+24)
if a6!=c{D=ac
E=a6
goto aI
}
ad=ac
z:F=ad
A:if F==0{goto aK
}
cD= *_i32(a,uint32(F))
x=cD
aE:a7= *_i32(a,uint32(e)+4)
if a7&64!=0{goto j
}
cE= *_i32(a,uint32(e))
a8=cE-1
*_i32(a,uint32(e))=a8
if a8!=0{goto j
}
if a7&128==0{goto aL
}
Fn38023(m,e)
a=m.M
j:bd= *_i32(a,uint32(c)+4)
if bd&64!=0{g=x
p=h
l=i
goto d
}
cO= *_i32(a,uint32(c))
be=cO-1
*_i32(a,uint32(c))=be
if be!=0{g=x
p=h
l=i
goto d
}
if bd&128!=0{goto aM
}
Fn11415(m,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
g=x
p=h
l=i
goto d
h:k=U
goto u
ar:dG=int64(*_u32(a,uint32(s)+20))
if uint64(R)<uint64(dG){goto aN
}
aO:k=0
goto u
aN:bX= *_i32(a,uint32(s)+16)
aB=bX+base.I32_wrap_i64(R)<<4
bY=int32(*_u8(a,uint32(aB)+8))
if bY!=0{U=aB
goto h
}
goto aO
aP:U=aA
goto h
t:aF= *_i32(a,uint32(B)+12)
if aF!= -1{aE=aF
goto as
}
goto aP
at:t= *_i32(a,uint32(j))
S=1
aG=0
b1=int32(*_u8(a,uint32(t)+8))
if b1&4!=0{goto aQ
}
aI= *_i32(a,uint32(t)+16)
b4= *_i32(a,uint32(t)+12)
aJ= *_i32(a,uint32(aI+(b4|base.I32_wrap_i64(S))<<2))
if aJ== -1{V=aG
goto k
}
aK=aJ
aR:C=aK+aI
dJ= *_i64(a,uint32(C)+16)
if dJ!=S{goto B
}
b5= *_i32(a,uint32(C)+24)
if b5!=0{goto B
}
r=C
C:if r!=0{goto av
}
goto au
k:r=V
goto C
aQ:dI=int64(*_u32(a,uint32(t)+20))
if uint64(S)<uint64(dI){goto aS
}
aT:r=0
goto C
aS:b2= *_i32(a,uint32(t)+16)
aH=b2+base.I32_wrap_i64(S)<<4
b3=int32(*_u8(a,uint32(aH)+8))
if b3!=0{V=aH
goto k
}
goto aT
aU:V=aG
goto k
B:aL= *_i32(a,uint32(C)+12)
if aL!= -1{aK=aL
goto aR
}
goto aU
aw:u= *_i32(a,uint32(k))
cc=int32(*_u8(a,uint32(u)+4))
if cc&64!=0{d=u
goto v
}
cd= *_i32(a,uint32(u))
*_i32(a,uint32(u))=cd+1
d=u
goto v
ax:ca= *_i32(a,uint32(k))
cb= *_i32(a,uint32(ca)+16)
h=cb
goto e
ay: *_i32(a,uint32(b)+32)=d
cg= *(*int32)(unsafe.Add(a,_consts[50]))
ch=Fn11991(m,cg,0,8457296,b+32)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aN= *_i32(a,uint32(d)+4)
if aN&64!=0{goto b
}
cj= *_i32(a,uint32(d))
aO=cj-1
*_i32(a,uint32(d))=aO
if aO!=0{goto b
}
if aN&128!=0{goto aV
}
Fn11415(m,d)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto b
aV:Fn38023(m,d)
a=m.M
goto b
az:Fn38023(m,d)
a=m.M
h=v
goto e
aA:w= *_i32(a,uint32(r))
co=int32(*_u8(a,uint32(w)+4))
if co&64!=0{e=w
goto w
}
cp= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cp+1
e=w
goto w
aL:Fn11415(m,e)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto j
aK:cF= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+48)=cF
*_i32(a,uint32(b)+52)=e
cG= *(*int32)(unsafe.Add(a,_consts[50]))
cH=Fn11991(m,cG,0,8457100,b+48)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
a9= *_i32(a,uint32(e)+4)
if a9&64!=0{goto l
}
cJ= *_i32(a,uint32(e))
ba=cJ-1
*_i32(a,uint32(e))=ba
if ba!=0{goto l
}
if a9&128!=0{goto aW
}
Fn11415(m,e)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
l:bb= *_i32(a,uint32(c)+4)
if bb&64!=0{goto b
}
cL= *_i32(a,uint32(c))
bc=cL-1
*_i32(a,uint32(c))=bc
if bc!=0{goto b
}
if bb&128!=0{goto aX
}
Fn11415(m,c)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
aB:Z=0
goto y
x:Z=base.B2i32(uint32(n)<uint32(n))-base.B2i32(uint32(n)<uint32(n))
goto y
aD:Y=1
aZ=aW-Y
if aZ!=0{W=W+Y
X=X+Y
aW=aZ
goto aC
}
goto x
aF:dK=Fn13772(m,c)
a=m.M
dL= *_i64(a,uint32(c)+8)
at=dL
goto aG
aH:F=0
goto A
aJ:F=0
goto A
aW:Fn38023(m,e)
a=m.M
goto l
aX:Fn38023(m,c)
a=m.M
goto b
aM:Fn38023(m,c)
a=m.M
g=x
p=h
l=i
goto d
ak:bg=1
bh= *_i32(a,uint32(j))
cR= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=cR+bg
g=bf+48
p=y
l=bg
goto d
al:dN=Fn13772(m,o)
a=m.M
dO= *_i64(a,uint32(o)+8)
au=dO
goto am
an:I=0
goto s
ap:I=0
goto s
aq:cW= *_i32(a,uint32(I))
g=cW
p=y
l=i
goto d
ab:bs=8787396
goto ad
P:f=8879606
goto c
O:f=8905609
goto c
W:base.Wasm_trap_unreachable()
for{}
ac:f=8524527
goto c
aa:f=9023364
goto c
Z:f=9017202
goto c
T:f=8423666
goto c
Y:f=8952703
goto c
X:f=8952984
goto c
V:f=8987399
goto c
S:f=8850815
goto c
R:f=8524692
goto c
Q:f=8482294
goto c
U:c3= *_i32(a,uint32(bq))
c4= *_i32(a,uint32(c3)+16)
c5= *_i32(a,uint32(c4)+4)
f=c5+20
goto c
M:bp= *_i32(a,uint32(j))
c2=int32(*_u8(a,uint32(bp)+16))
bq=bp+8
br=c2
goto N
p:bA=q-32
bB=q-16
ar= *_i32(a,uint32(bB))
if ar!=0{goto aY
}
aZ:z=Fn11435(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
as= *_i32(a,uint32(b)+80)
*_i32(a,uint32(z))=as
*_i32(a,uint32(z)+8)=aj+as*20
dv= *_i32(a,uint32(g)+24)
*_i32(a,uint32(q-12))=p
*_i32(a,uint32(q-8))=4
*_i32(a,uint32(bB))=z
*_i32(a,uint32(z)+12)=g
*_u8(a,uint32(z)+4)=uint8(base.B2i32(uint32(as)<uint32(dv)))
Fn13803(m,bA)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if l!=0{goto a0
}
bD=0
a1: *_i32(a,uint32(q-24))=bD
P= *_i32(a,uint32(l0)+16)
Fn13803(m,P+32)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(b)+80)
Q= *_i32(a,uint32(aj+dB*20))
*_i32(a,uint32(P)+32)=Q
dC=int32(*_u8(a,uint32(Q)+4))
if dC&64!=0{goto a2
}
dD= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=dD+1
*_i32(a,uint32(P)+40)=262
goto b
af: *_i64(a,uint32(b)+80)= -1
if ai!=0{goto a3
}
a4:db= *(*int32)(unsafe.Add(a,_consts[50]))
dc=Fn11970(m,db,9004909,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto q
a3:ak=aj
bt=ai
av=0
a5:K= *_i32(a,uint32(ak))
if K==0{goto m
}
if K!=J{goto a6
}
a7: *_i64(a,uint32(b)+80)=av
goto p
m:by=bt-1
if by!=0{ak=ak+20
bt=by
av=av+1
goto a5
}
goto a4
a6:al= *_i32(a,uint32(J)+16)
da= *_i32(a,uint32(K)+16)
if al!=da{goto m
}
am=0
if al==am{aq=am
goto D
}
an=J+20
ao=K+20
bu=al
a8:bv=int32(*_u8(a,uint32(an)))
bw=int32(*_u8(a,uint32(ao)))
if bv==bw{goto a9
}
aq=bv-bw
D:if aq!=0{goto m
}
goto a7
a9:ap=1
bx=bu-ap
if bx!=0{an=an+ap
ao=ao+ap
bu=bx
goto a8
}
aq=am
goto D
ag:Fn11511(m,2,9434711,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto q
ah:L= *_i32(a,uint32(g)+8)
dj=int32(*_u8(a,uint32(L)+4))
if dj&64!=0{goto E
}
dk= *_i32(a,uint32(L))
bz=dk-1
*_i32(a,uint32(L))=bz
if bz!=0{goto E
}
Fn11415(m,L)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
E:Fn13573(m,g)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto ai
aY:N= *_i32(a,uint32(ar)+12)
if N==0{goto F
}
do=int32(*_u8(a,uint32(N)+6))
if do&4==0{goto F
}
O= *_i32(a,uint32(N)+8)
dp=int32(*_u8(a,uint32(O)+4))
if dp&64!=0{goto G
}
dq= *_i32(a,uint32(O))
bC=dq-1
*_i32(a,uint32(O))=bC
if bC!=0{goto G
}
Fn11415(m,O)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
G:Fn13573(m,N)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
F:Fn11415(m,ar)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto aZ
a0:dx= *_i32(a,uint32(l0)+56)
dy= *_i32(a,uint32(l0)+48)
dz= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(q-28))=dz
*_i32(a,uint32(bA))=dy
bD=dx
goto a1
a2: *_i32(a,uint32(P)+40)=6
goto b
}
func Fn7192(m*base.Module,l0 int32,l1 int32){a:=m.M
var a4,a5,a6,b,a7,a8,a9,L,f,ah,ba,bb,ai,bc,aj,j int32
var N,bd,ak,O,al,t,u,am,be,bf,an,P,ao,Q,v,w int32
var bg,bh,h,bi,bj,bk,R,p,bl,bm,bn,S,ap,bo,bp,aq int32
var ar,bq,x,br,bs,as,bt,at,bu,bv,au,bw,k,T,bx,av int32
var U,aw,y,z,ax,by,bz,ay,V,az,W,X,i,bA,bB,bC int32
var Y,q,bD,aA,bE,bF,Z,aB,bG,bH,aC,aD,A,bI,bJ,aE int32
var aa,aF,B,aG,C,r,bK,o,d,bL,aH,bM,bN,bO,g,bP int32
var bQ,bR,bS,bT,bU,bV,aI,bW,D,bX,bY,aJ,bZ,aK,E,e int32
var b0,aL,b1,ab,ac,aM,aN,aO,F,aP,G,aQ,H,b2,b3,aR int32
var l,aS,b4,b5,b6,b7,b8,b9,ca,aT,I,cb,cc,c,cd,aU int32
var ce,cf,cg,ch,ad,s,ci,cj,ck,ae,aV,cl,cm,aW,aX,cn int32
var J,co,cp,aY,cq,cr,aZ,cs,K,ct,cu,a0,n,a1,cv,cw int32
var cx,cy,cz,cA,cB,cC,cD,cE int32
var a2,cF,cG,af,cH,a3,cI,cJ,ag,cK int64
_,_,_,_,_,_,_,_,_=bj,bB,bS,b8,cg,cy,cD,cF,cI
a4=m.G0
a5=m.G4
if a4-a5<65536{goto p
}
a6=m.G0
b=a6-80
m.G0=b
a7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+76
a8=Fn11538(m,a7,9223099,b- -64)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8== -1{goto b
}
L= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(L-16))
if f==0{goto q
}
aj=f+104
j= *_i32(a,uint32(b)+76)
a2= *_i64(a,uint32(j)+8)
if a2==0{goto r
}
af=a2
s:N= *_i32(a,uint32(aj)+16)
bd= *_i32(a,uint32(aj)+12)
ak= *_i32(a,uint32(N+(bd|base.I32_wrap_i64(af))<<2))
if ak== -1{goto t
}
O=ak+N
al= *_i32(a,uint32(O)+24)
if al==j{Q=O
goto g
}
t=O
u=al
u:cH= *_i64(a,uint32(t)+16)
if cH!=af{goto c
}
if u==0{goto c
}
am= *_i32(a,uint32(u)+16)
be= *_i32(a,uint32(j)+16)
if am!=be{goto c
}
bf=Fn37983(m,u+20,j+20,am)
a=m.M
if bf==0{Q=t
goto g
}
c:an= *_i32(a,uint32(t)+12)
if an== -1{goto v
}
P=an+N
ao= *_i32(a,uint32(P)+24)
if ao!=j{t=P
u=ao
goto u
}
Q=P
g:v=Q
h:if v==0{goto i
}
w= *_i32(a,uint32(v))
bg=int32(*_u8(a,uint32(w)+4))
if bg&4!=0{goto w
}
x:h= *_i32(a,uint32(b)+76)
bi= *(*int32)(unsafe.Add(a,_consts[53]))
bj=Fn11547(m,l1,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
R= *_i32(a,uint32(l1))
p=Fn11436(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(p))=w
bm=int32(*_u8(a,uint32(h)+4))
if bm&64==0{goto y
}
z: *_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+16)=0
S=6
*_i32(a,uint32(R-8))=S
*_i32(a,uint32(R-12))=f
*_i32(a,uint32(R-16))=p
*_i32(a,uint32(p)+4)=h
ap= *_i32(a,uint32(l1))
*_i32(a,uint32(ap)+32)=h
bo=int32(*_u8(a,uint32(h)+4))
if bo&64!=0{goto A
}
bp= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bp+1
aq=262
B: *_i32(a,uint32(ap)+40)=aq
ar= *_i32(a,uint32(l1))
bq= *_i32(a,uint32(w)+20)
x= *_i32(a,uint32(bq)+4)
*_i32(a,uint32(ar)+48)=x
br=int32(*_u8(a,uint32(x)+4))
if br&64!=0{goto C
}
bs= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bs+1
as=262
D: *_i32(a,uint32(ar)+56)=as
b:m.G0=b+80
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:ah= *(*int32)(unsafe.Add(a,_consts[54]))
if ah!=0{goto E
}
F:ai=0
Fn13876(m,ai,8521472,ai)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
E:ba= *_i32(a,uint32(ah)+16)
bb= *(*int32)(unsafe.Add(a,_consts[50]))
if ba==bb{goto b
}
goto F
i:bt=int32(*_u8(a,uint32(L-24)))
if bt==0{goto j
}
at= *_i32(a,uint32(L-32))
bu= *_i32(a,uint32(at)+20)
bv= *_i32(a,uint32(bu)+56)
au=m.T0[bv].(func(*base.Module,int32)int32)(m,at)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
k= *_i32(a,uint32(b)+76)
a3= *_i64(a,uint32(k)+8)
if a3==0{goto G
}
ag=a3
H:T= *_i32(a,uint32(au)+16)
bx= *_i32(a,uint32(au)+12)
av= *_i32(a,uint32(T+(bx|base.I32_wrap_i64(ag))<<2))
if av== -1{goto I
}
U=av+T
aw= *_i32(a,uint32(U)+24)
if aw==k{W=U
goto k
}
y=U
z=aw
J:cK= *_i64(a,uint32(y)+16)
if cK!=ag{goto d
}
if z==0{goto d
}
ax= *_i32(a,uint32(z)+16)
by= *_i32(a,uint32(k)+16)
if ax!=by{goto d
}
bz=Fn37983(m,z+20,k+20,ax)
a=m.M
if bz==0{W=y
goto k
}
d:ay= *_i32(a,uint32(y)+12)
if ay== -1{goto K
}
V=ay+T
az= *_i32(a,uint32(V)+24)
if az!=k{y=V
z=az
goto J
}
W=V
k:X=W
l:if X==0{goto j
}
i= *_i32(a,uint32(b)+76)
bA= *(*int32)(unsafe.Add(a,_consts[53]))
bB=Fn11547(m,l1,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Y= *_i32(a,uint32(l1))
q=Fn11436(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aA=0
*_i32(a,uint32(q))=aA
bE=int32(*_u8(a,uint32(i)+4))
if bE&64==aA{goto L
}
M: *_i64(a,uint32(q)+8)=0
*_i32(a,uint32(q)+16)=0
Z=6
*_i32(a,uint32(Y-8))=Z
*_i32(a,uint32(Y-12))=f
*_i32(a,uint32(Y-16))=q
*_i32(a,uint32(q)+4)=i
aB= *_i32(a,uint32(l1))
*_i32(a,uint32(aB)+32)=i
bG=int32(*_u8(a,uint32(i)+4))
if bG&64!=0{goto N
}
bH= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bH+1
aC=262
O: *_i32(a,uint32(aB)+40)=aC
aD= *_i32(a,uint32(l1))
A= *_i32(a,uint32(f)+4)
*_i32(a,uint32(aD)+48)=A
bI=int32(*_u8(a,uint32(A)+4))
if bI&64!=0{goto P
}
bJ= *_i32(a,uint32(A))
*_i32(a,uint32(A))=bJ+1
aE=262
Q: *_i32(a,uint32(aD)+56)=aE
goto b
r:cF=Fn13772(m,j)
a=m.M
cG= *_i64(a,uint32(j)+8)
af=cG
goto s
t:v=0
goto h
v:v=0
goto h
w:bh= *_i32(a,uint32(w)+20)
if bh!=f{goto i
}
goto x
y:bn= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bn+1
goto z
A:aq=S
goto B
C:as=S
goto D
j:aa= *_i32(a,uint32(b)+76)
aF= *_i32(a,uint32(aa)+16)
if uint32(aF)<2{goto e
}
B=aa+20
aG=B+aF
C=B
R:if uint32(aG-2)<uint32(C){goto e
}
r=Fn37982(m,C,58,aG-1-C)
a=m.M
if r==0{goto e
}
bK=int32(*_u8(a,uint32(r)+1))
if bK!=58{C=r+1
goto R
}
o=r-B
d=Fn11462(m,(o+28)&-8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aH=d+20
if o!=0{goto S
}
T:bM=0
*_u8(a,uint32(o+aH))=uint8(bM)
bN= *_i32(a,uint32(b)+76)
bO= *_i32(a,uint32(bN)+16)
g=Fn12028(m,d)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if g==0{goto U
}
D=bO-o
bX=int32(*_u8(a,uint32(d)+4))
if bX&64!=0{goto m
}
bY= *_i32(a,uint32(d))
aJ=bY-1
*_i32(a,uint32(d))=aJ
if aJ!=0{goto m
}
Fn11415(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
m:aK=2
E=r+aK
e=D-aK
if g==f{goto n
}
b0=int32(*_u8(a,uint32(g)+16))
if b0&1!=0{goto V
}
aO=f
W:F= *_i32(a,uint32(aO)+8)
aP=base.B2i32(F==g)
if F==g{G=aP
goto f
}
if F!=0{aO=F
goto W
}
G=aP
f:aQ=G
X:if aQ!=0{goto n
}
H=(D+26)& -8
if 32769<=uint32(H){goto Y
}
aR=b-(H+15)&-16
m.G0=aR
l=aR
Z: *_i32(a,uint32(l)+16)=e
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
aS=l+20
if e!=0{goto aa
}
ab:b4=0
*_u8(a,uint32(aS+e))=uint8(b4)
b5= *_i32(a,uint32(f)+4)
b6= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+48)=b6
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+56)=b5
b7= *(*int32)(unsafe.Add(a,_consts[50]))
b8=Fn11991(m,b7,-1,9203003,b+48)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if uint32(H)<32769{goto b
}
Fn11415(m,l)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
G:cI=Fn13772(m,k)
a=m.M
cJ= *_i64(a,uint32(k)+8)
ag=cJ
goto H
I:X=0
goto l
K:X=0
goto l
L:bF= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bF+1
goto M
N:aC=Z
goto O
P:aE=Z
goto Q
e:cB= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b))=cB
*_i32(a,uint32(b)+4)=aa
cC= *(*int32)(unsafe.Add(a,_consts[50]))
cD=Fn11991(m,cC,0,8456974,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
S:base.MemoryCopy(m,aH,B,o)
goto T
U:bQ= *(*int32)(unsafe.Add(a,_consts[54]))
if bQ==0{goto ac
}
ad:bU=int32(*_u8(a,uint32(d)+4))
if bU&64!=0{goto b
}
bV= *_i32(a,uint32(d))
aI=bV-1
*_i32(a,uint32(d))=aI
if aI!=0{goto b
}
Fn11415(m,d)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
ac: *_i32(a,uint32(b)+16)=d
bR= *(*int32)(unsafe.Add(a,_consts[50]))
bS=Fn11991(m,bR,-1,8457296,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto ad
n:aT=Fn13251(m,g+104,E,e)
a=m.M
if aT==0{goto o
}
I= *_i32(a,uint32(aT))
cb=int32(*_u8(a,uint32(I)+4))
if cb&4!=0{goto ae
}
af:c=Fn11462(m,(D+26)&-8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
aU=c+20
if e!=0{goto ag
}
ah:ce=0
*_u8(a,uint32(e+aU))=uint8(ce)
cf= *(*int32)(unsafe.Add(a,_consts[53]))
cg=Fn11547(m,l1,cf)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ad= *_i32(a,uint32(l1))
s=Fn11436(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(s))=I
cj=int32(*_u8(a,uint32(c)+4))
if cj&64==0{goto ai
}
aj: *_i64(a,uint32(s)+8)=0
*_i32(a,uint32(s)+16)=0
ae=6
*_i32(a,uint32(ad-8))=ae
*_i32(a,uint32(ad-12))=g
*_i32(a,uint32(ad-16))=s
*_i32(a,uint32(s)+4)=c
aV= *_i32(a,uint32(l1))
*_i32(a,uint32(aV)+32)=c
cl=int32(*_u8(a,uint32(c)+4))
if cl&64!=0{goto ak
}
cm= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cm+1
aW=262
al: *_i32(a,uint32(aV)+40)=aW
aX= *_i32(a,uint32(l1))
cn= *_i32(a,uint32(I)+20)
J= *_i32(a,uint32(cn)+4)
*_i32(a,uint32(aX)+48)=J
co=int32(*_u8(a,uint32(J)+4))
if co&64!=0{goto am
}
cp= *_i32(a,uint32(J))
*_i32(a,uint32(J))=cp+1
aY=262
an: *_i32(a,uint32(aX)+56)=aY
cq=int32(*_u8(a,uint32(c)+4))
if cq&64!=0{goto b
}
cr= *_i32(a,uint32(c))
aZ=cr-1
*_i32(a,uint32(c))=aZ
if aZ!=0{goto b
}
Fn11415(m,c)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
V:aL= *_i32(a,uint32(f)+312)
if aL==0{goto ao
}
b1= *_i32(a,uint32(f)+328)
ab=b1
ac=aL-1
ap:aM= *_i32(a,uint32(ab))
aN=base.B2i32(aM==g)
if aM==g{G=aN
goto f
}
if ac!=0{ab=ab+4
ac=ac-1
goto ap
}
G=aN
goto f
ao:aQ=0
goto X
Y:b2=Fn11462(m,H)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
l=b2
goto Z
aa:base.MemoryCopy(m,aS,E,e)
goto ab
o:K=(D+26)& -8
if 32769<=uint32(K){goto aq
}
a0=b-(K+15)&-16
m.G0=a0
n=a0
ar: *_i32(a,uint32(n)+16)=e
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
a1=n+20
if e!=0{goto as
}
at:cv=0
*_u8(a,uint32(a1+e))=uint8(cv)
cw= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+32)=cw
*_i32(a,uint32(b)+36)=n
cx= *(*int32)(unsafe.Add(a,_consts[50]))
cy=Fn11991(m,cx,0,8456974,b+32)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if uint32(K)<32769{goto b
}
Fn11415(m,n)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
ae:cc= *_i32(a,uint32(I)+20)
if cc!=g{goto o
}
goto af
ag:base.MemoryCopy(m,aU,E,e)
goto ah
ai:ck= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ck+1
goto aj
ak:aW=ae
goto al
am:aY=ae
goto an
aq:ct=Fn11462(m,K)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
n=ct
goto ar
as:base.MemoryCopy(m,a1,E,e)
goto at
}
func Fn7572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ab,bh,b,D,bi,ac,o,ad,ae,bj,bk,p,af,bl,bm,bn int32
var ag,c,bo,ah,d,bp,bq,br,bs,bt,bu,bv,bw,bx,by,ai int32
var E,aj,bz,bA,q,ak,bB,g,bC,al,r,s,am,t,bD,bE int32
var bF,bG,an,bH,ao,bI,bJ,u,F,ap,G,H,bK,aq,ar,as int32
var at,au,av,bL,aw,ax,ay,I,bM,bN,az,bO,aA,aB,J,aC int32
var aD,bP,bQ,bR,aE,K,bS,aF,L,bT,bU,bV,h,bW,bX,aG int32
var bY,bZ,aH,aI,b0,b1,b2,b3,b4,b5,b6,b7,v,b8,f,aJ int32
var b9,e,ca,w,cb,cc,aK,N,O,P,x,Q,aL,cd,R,S int32
var aM,aN,aO,aP,aQ,aR,i,ce,aS,aT,cf,y,cg,T,j,k int32
var ch,aU,ci,l,cj,ck,aV,z,A,aW,B,cl,cm,cn,co,aX int32
var cp,aY,cq,cr,U,C,aZ,V,W,cs,a0,a1,a2,a3,a4,a5 int32
var ct,a6,a7,a8,X,cu,cv,a9,cw,ba,bb,Y,bc,bd,cx,cy int32
var cz,Z,cA,be,aa,cB,cC,cD,n,cE,cF,bf,cG,cH,cI,bg int32
var cJ int32
_,_,_,_,_,_,_=bq,bv,bx,bE,bM,cm,cu
ab=0
bh=m.G0
b=bh-48
m.G0=b
D= *_i32(a,uint32(l0)+16)
if D==ab{c=ab
goto c
}
bi= *_i32(a,uint32(D))
if bi!=1{c=0
goto c
}
ac=0
o= *_i32(a,uint32(D)+16)
if o==ac{c=ac
goto c
}
ad=0
ae= *_i32(a,uint32(o)+20)
if ae==ad{c=ad
goto c
}
bj= *_i32(a,uint32(o)+8)
bk= *_i32(a,uint32(o)+16)
p=bk
af=ae
m:bl=int32(*_u8(a,uint32(p+8)))
if bl!=0{goto n
}
ag=af-1
if ag!=0{p=p+(32-bj<<2&16)
af=ag
goto m
}
c=0
c:bo= *_i32(a,uint32(l3)+32)
ah=0
d=Fn15378(m,bo,ah,9205761,ah)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn15399(m,l3,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if l1!=0{goto o
}
p:if l2!=1{goto g
}
bt=Fn7534(m,d,8991167)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn15420(m,d,bt,8796988,8879606)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
g:m.G0=b+48
return d
n:bm= *_i32(a,uint32(p))
bn= *_i32(a,uint32(bm)+28)
c=bn
goto c
a:return 0
q:bx=27997836
by= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=0
ai=int32(*_u8(a,uint32(l1)+8))
if ai==7{goto r
}
*_i64(a,uint32(b)+40)=0
switch ai-6{case 0:goto s
default:case 2:goto t
}
u:b6=Fn13655(m,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
v=b6
h:b8=int32(*_u8(a,uint32(v)+4))
f=v
aJ=int32(uint32(b8&64)>>6)
v:b9= *_i32(a,uint32(f)+16)
e=Fn11472(m,f+20,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
w=e
w:cb=int32(*_u8(a,uint32(w)))
switch cb{case 0:goto x
default:case 9,10,13:goto y
}
z:w=w+1
goto w
o:bs=int32(*_u8(a,uint32(l1)+8))
if bs!=1{goto q
}
goto p
b: *(*int32)(unsafe.Add(a,_consts[55]))=by
goto g
r: *_i64(a,uint32(b)+24)=0
E= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(E)+20)
if aj==0{goto d
}
bz= *_i32(a,uint32(E)+8)
bA= *_i32(a,uint32(E)+16)
q=bA
ak=aj
A:bB=int32(*_u8(a,uint32(q+8)))
if bB!=0{goto B
}
C:aE=ak-1
if aE!=0{q=q+(32-bz<<2&16)
ak=aE
goto A
}
K= *_i32(a,uint32(b)+24)
if K==0{goto d
}
bS= *_i32(a,uint32(K)+16)
aF=0
*_u8(a,uint32(K+bS)+20)=uint8(aF)
L= *_i32(a,uint32(b)+24)
if L==aF{goto d
}
bT= *_i32(a,uint32(L)+16)
Fn15428(m,d,L+20,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
D:h= *_i32(a,uint32(b)+24)
if h==0{goto b
}
bW=int32(*_u8(a,uint32(h)+4))
if bW&64!=0{goto b
}
bX= *_i32(a,uint32(h))
aG=bX-1
*_i32(a,uint32(h))=aG
if aG!=0{goto b
}
Fn11415(m,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
d:Fn15428(m,d,9844351,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto D
B:g=Fn7531(m,c,q,2,d,1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if g==0{goto e
}
al= *_i32(a,uint32(g)+12)
if al==0{goto e
}
r= *_i32(a,uint32(al)+40)
if r==0{goto e
}
s= *_i32(a,uint32(b)+24)
if s==0{goto E
}
am= *_i32(a,uint32(s)+16)
if am!=0{goto F
}
u=r
F=s
G:ap= *_i32(a,uint32(F)+16)
G=Fn37997(m,u)
a=m.M
H=ap+G
bK= *_i32(a,uint32(b)+28)
if uint32(H)<uint32(bK){aA=u
aB=F
J=G
aC=ap
aD=H
goto H
}
ax=u
ay=G
I=H
I:bM=Fn13743(m,b+24,I,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
az= *_i32(a,uint32(b)+24)
bO= *_i32(a,uint32(az)+16)
aA=ax
aB=az
J=ay
aC=bO
aD=I
H:if J!=0{goto J
}
K:bP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(bP)+16)=aD
L:Fn15401(m,g)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn15359(m,g)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto C
E:aw=Fn37997(m,r)
a=m.M
ax=r
ay=aw
I=aw
goto I
e:if c!=0{goto M
}
as=8707918
N:if l0!=0{goto O
}
av=8707918
P: *_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=as
Fn13870(m,1,9568314,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto L
F:t=am+1
bD= *_i32(a,uint32(b)+28)
if uint32(bD)<=uint32(t){goto Q
}
an=s
R:bH=32
*_u8(a,uint32(t+an+19))=uint8(bH)
ao= *_i32(a,uint32(b)+24)
*_i32(a,uint32(ao)+16)=t
bI= *_i32(a,uint32(g)+12)
bJ= *_i32(a,uint32(bI)+40)
u=bJ
F=ao
goto G
Q:bE=Fn13743(m,b+24,t,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+24)
an=bG
goto R
M:aq= *_i32(a,uint32(c)+4)
if aq!=0{goto S
}
ar=8707918
T:as=ar
goto N
S:ar=aq
goto T
O:at= *_i32(a,uint32(l0)+4)
if at!=0{goto U
}
au=8707918
V:av=au
goto P
U:au=at
goto V
J:base.MemoryCopy(m,aB+aC+20,aA,J)
goto K
t:aH= *_i32(a,uint32(l1))
aI= *_i32(a,uint32(aH)+16)
b0=int32(*_u8(a,uint32(aI)+19))
if b0&16==0{goto u
}
b1= *_i32(a,uint32(aI)+348)
if b1==0{goto W
}
b4=Fn13655(m,aH+48)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
v=b4
goto h
s:bZ= *_i32(a,uint32(l1))
f=bZ
aJ=1
goto v
W:Fn13880(m,8726849,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *(*int32)(unsafe.Add(a,_consts[56]))
v=b3
goto h
x:aK=e-1
X:N=aK+1
O=int32(*_u8(a,uint32(N)))
if O==32{aK=N
goto X
}
if O!=0{goto Y
}
aP=e
aQ=0
Z:aR=0
*_u8(a,uint32(aQ+aP))=uint8(aR)
if e==aR{goto i
}
i=e
aa:ce=int32(*_u8(a,uint32(i)))
if ce==0{goto i
}
aS=32
aT=Fn37989(m,i,aS)
a=m.M
cf=int32(*_u8(a,uint32(aT)))
if cf==aS{goto ab
}
y=0
ac:if y!=0{goto ad
}
T=0
ae:j=Fn37997(m,i)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
aU=k+20
if j!=0{goto af
}
ag:ci=0
*_u8(a,uint32(j+aU))=uint8(ci)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=k
l=Fn7531(m,c,b+24,2,d,1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn13803(m,b+24)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if l==0{goto f
}
aV= *_i32(a,uint32(l)+12)
if aV==0{goto f
}
z= *_i32(a,uint32(aV)+40)
if z==0{goto f
}
A= *_i32(a,uint32(b)+40)
if A==0{goto ah
}
aW= *_i32(a,uint32(A)+16)
if aW!=0{goto ai
}
U=A
C=z
aj:aZ= *_i32(a,uint32(U)+16)
V=Fn37997(m,C)
a=m.M
W=aZ+V
cs= *_i32(a,uint32(b)+44)
if uint32(W)<uint32(cs){ba=U
bb=C
Y=V
bc=W
bd=aZ
goto ak
}
a7=C
a8=V
X=W
al:cu=Fn13743(m,b+40,X,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
a9= *_i32(a,uint32(b)+40)
cw= *_i32(a,uint32(a9)+16)
ba=a9
bb=a7
Y=a8
bc=X
bd=cw
ak:if Y!=0{goto am
}
an:cx= *_i32(a,uint32(b)+40)
*_i32(a,uint32(cx)+16)=bc
ao:Fn15401(m,l)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn15359(m,l)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if T!=0{i=T
goto aa
}
i:Z= *_i32(a,uint32(b)+40)
if Z==0{goto j
}
cA= *_i32(a,uint32(Z)+16)
be=0
*_u8(a,uint32(Z+cA)+20)=uint8(be)
aa= *_i32(a,uint32(b)+40)
if aa==be{goto j
}
cB= *_i32(a,uint32(aa)+16)
Fn15428(m,d,aa+20,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ap:n= *_i32(a,uint32(b)+40)
if n!=0{goto aq
}
ar: *_i32(a,uint32(b)+44)=0
Fn11415(m,e)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aJ!=0{goto b
}
cI= *_i32(a,uint32(f))
bg=cI-1
*_i32(a,uint32(f))=bg
if bg!=0{goto b
}
Fn11415(m,f)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
y:cc=32
*_u8(a,uint32(w))=uint8(cc)
goto z
Y:P=N
x=e
Q=O
aL=0
as:if Q&255!=32{goto k
}
if aL&255!=32{goto k
}
R=x
S=32
at:aM=P+1
aN=int32(*_u8(a,uint32(aM)))
if aN!=0{P=aM
x=R
Q=aN
aL=S
goto as
}
if S&255==32{goto au
}
aO=0
av:aP=R
aQ=aO
goto Z
k: *_u8(a,uint32(x))=uint8(Q)
cd=int32(*_u8(a,uint32(P)))
R=x+1
S=cd
goto at
au:aO= -1
goto av
ab:y=aT
goto ac
ad:cg=0
*_u8(a,uint32(y))=uint8(cg)
T=y+1
goto ae
af:base.MemoryCopy(m,aU,i,j)
goto ag
ah:a6=Fn37997(m,z)
a=m.M
a7=z
a8=a6
X=a6
goto al
f:if c!=0{goto aw
}
a2=8707918
ax:if l0!=0{goto ay
}
a5=8707918
az: *_i32(a,uint32(b)+20)=a5
*_i32(a,uint32(b)+16)=a2
Fn13870(m,1,9568314,b+16)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto ao
ai:B=aW+1
cl= *_i32(a,uint32(b)+44)
if uint32(cl)<=uint32(B){goto aA
}
aX=A
aB:cp=32
*_u8(a,uint32(aX+B+19))=uint8(cp)
aY= *_i32(a,uint32(b)+40)
*_i32(a,uint32(aY)+16)=B
cq= *_i32(a,uint32(l)+12)
cr= *_i32(a,uint32(cq)+40)
U=aY
C=cr
goto aj
aA:cm=Fn13743(m,b+40,B,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b)+40)
aX=co
goto aB
aw:a0= *_i32(a,uint32(c)+4)
if a0!=0{goto aC
}
a1=8707918
aD:a2=a1
goto ax
aC:a1=a0
goto aD
ay:a3= *_i32(a,uint32(l0)+4)
if a3!=0{goto aE
}
a4=8707918
aF:a5=a4
goto az
aE:a4=a3
goto aF
am:base.MemoryCopy(m,ba+bd+20,bb,Y)
goto an
j:Fn15428(m,d,9844351,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto ap
aq:cE=int32(*_u8(a,uint32(n)+4))
if cE&64!=0{goto l
}
cF= *_i32(a,uint32(n))
bf=cF-1
*_i32(a,uint32(n))=bf
if bf!=0{goto l
}
Fn11415(m,n)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
l: *_i32(a,uint32(b)+40)=0
goto ar
}
func Fn7576(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,cb,b,cc,P,aF,Q,cd,R,ce,cf,aG,cg,aH,aI,aJ int32
var S,aK,ch,ci,cj,ck,cl,aL,cm,aM,cn,aN,aO,u,co,aP int32
var T,v,cp,U,aQ,cq,h,aR,aS,aT,w,aU,o,p,V,cr int32
var aV,cs,ct,q,W,aW,aX,cu,x,aY,aZ,y,cv,cw,a0,cx int32
var cy,X,cz,cA,cB,i,a1,a2,cC,cD,a3,cE,Y,a4,cF,cG int32
var Z,cH,cI,aa,a5,cJ,cK,ab,cL,cM,l,a6,cN,ac,cO,ad int32
var a7,cP,a8,a9,ba,cQ,r,bb,cR,bc,ae,cS,bd,be,bf,bg int32
var c,f,d,cT,cU,j,n,af,ag,bh,bi,bj,bk,ah,bl,ai int32
var cV,aj,cW,cX,bm,cY,bn,bo,bp,ak,bq,cZ,c0,c1,c2,c3 int32
var br,c4,bs,c5,bt,bu,z,c6,bv,al,A,c7,c8,c9,da,bw int32
var B,am,bx,an,db,ao,dc,dd,by,de,ap,bz,bA,bB,C,df int32
var dg,dh,di,bC,dj,dk,D,aq,bD,ar,dl,as,dm,dn,bE,do int32
var at,bF,bG,bH,E,dp,dq,dr,ds,bI,dt,du,F,au,bJ,av int32
var dv,aw,dw,dx,bK,dy,ax,bL,bM,bN,dz,G,ay,bO,az,dA int32
var aA,dB,dC,bP,dD,aB,bQ,bR,bS,s,bT,bU,bV,bW,bX,bY int32
var bZ,b0,dE,k,t,dF,dG,b1,dH,dI,b2,dJ,dK,b3,dL,b4 int32
var dM,b5,b6,H,dN,b7,aC,I,aD,dO,dP,dQ,dR,dS,e int32
var dT,J,dU,dV,b8,aE,K,b9,L,dW,ca,dX,N,dY,dZ,O int64
var d0,d1 int64
_,_,_,_,_,_,_,_,_,_,_=ce,cj,cW,c1,dc,dg,dm,dq,dw,dB,dI
g=0
cb=m.G0
b=cb-16
m.G0=b
cc=int32(*_u8(a,uint32(l1)+8))
if cc!=7{goto v
}
U= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(U)+20)
if aQ==0{goto d
}
cq= *_i32(a,uint32(U)+16)
h=cq
aR=g
aS=g
aT=g
w=g
aU=aQ
o=g
p=g
V=g
w:cr=int32(*_u8(a,uint32(U)+8))
if cr&4!=0{goto x
}
aV=h+32
cs=int32(*_u8(a,uint32(h)+8))
if cs!=12{q=h
W=aV
goto l
}
ct= *_i32(a,uint32(h))
q=ct
W=aV
l:aW=int32(*_u8(a,uint32(q)+8))
switch aW{case 0:j=aR
n=aS
af=aT
ag=w
bh=o
bi=p
bj=V
goto m
default:x=q
aY=aW
case 10:goto y
}
z:aZ=aY&255
switch aZ-7{case 0:goto A
case 1:goto B
default:}
c:bf=0
c=bf
f=aZ
d=bf
e:if w<=0{goto f
}
if f!=V{goto d
}
if c==0{goto n
}
if o==0{goto n
}
cT=Fn37990(m,c,o)
a=m.M
if cT==0{goto g
}
d:ah= *_i32(a,uint32(l2))
if ah==0{goto C
}
bl= *_i32(a,uint32(ah)+16)
ai=bl+11
cV= *_i32(a,uint32(l2)+4)
if uint32(ai)<uint32(cV){bn=ah
bo=ai
bp=bl
goto D
}
aj=ai
E:cW=Fn13743(m,l2,aj,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
bm= *_i32(a,uint32(l2))
cY= *_i32(a,uint32(bm)+16)
bn=bm
bo=aj
bp=cY
D:ak=0
bq=bn+bp
cZ= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(bq)+27)=cZ
dX= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(bq)+20)=dX
c0= *_i32(a,uint32(l2))
*_i32(a,uint32(c0)+16)=bo
c1=27997584
N=145
c2=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if c2&4!=0{goto F
}
bs= *(*int32)(unsafe.Add(a,_consts[60]))
c5= *(*int32)(unsafe.Add(a,_consts[61]))
bt= *_i32(a,uint32(bs+(c5|base.I32_wrap_i64(N))<<2))
if bt== -1{al=ak
goto h
}
bu=bt
G:z=bu+bs
dZ= *_i64(a,uint32(z)+16)
if dZ!=N{goto o
}
c6= *_i32(a,uint32(z)+24)
if c6!=0{goto o
}
A=z
p:if A!=0{goto H
}
Fn13870(m,1,8857045,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
e=ak
b:m.G0=b+16
return e
I:Fn13870(m,1,8857045,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
e=S
goto b
v:P= *_i32(a,uint32(l2))
if P==0{goto J
}
aF= *_i32(a,uint32(P)+16)
Q=aF+11
cd= *_i32(a,uint32(l2)+4)
if uint32(Q)<uint32(cd){aH=P
aI=Q
aJ=aF
goto K
}
R=Q
L:ce=Fn13743(m,l2,R,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aG= *_i32(a,uint32(l2))
cg= *_i32(a,uint32(aG)+16)
aH=aG
aI=R
aJ=cg
K:S=0
aK=aH+aJ
ch= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(aK)+27)=ch
dT= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(aK)+20)=dT
ci= *_i32(a,uint32(l2))
*_i32(a,uint32(ci)+16)=aI
cj=27997584
J=145
ck=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if ck&4!=0{goto M
}
aM= *(*int32)(unsafe.Add(a,_consts[60]))
cn= *(*int32)(unsafe.Add(a,_consts[61]))
aN= *_i32(a,uint32(aM+(cn|base.I32_wrap_i64(J))<<2))
if aN== -1{T=S
goto i
}
aO=aN
N:u=aO+aM
dV= *_i64(a,uint32(u)+16)
if dV!=J{goto q
}
co= *_i32(a,uint32(u)+24)
if co!=0{goto q
}
v=u
r:if v==0{goto I
}
cp= *_i32(a,uint32(v))
e=cp
goto b
J:R=11
goto L
a:return 0
i:v=T
goto r
M:dU=int64(*(*uint32)(unsafe.Add(a,_consts[62])))
if uint64(J)<uint64(dU){goto O
}
P:v=0
goto r
O:cl= *(*int32)(unsafe.Add(a,_consts[60]))
aL=cl+base.I32_wrap_i64(J)<<4
cm=int32(*_u8(a,uint32(aL)+8))
if cm!=0{T=aL
goto i
}
goto P
Q:T=S
goto i
q:aP= *_i32(a,uint32(u)+12)
if aP!= -1{aO=aP
goto N
}
goto Q
R:if j!=0{goto S
}
dI=27997584
O=base.I64_extend_i32_s(af)
b2=0
dJ=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if dJ&4!=0{goto T
}
b4= *(*int32)(unsafe.Add(a,_consts[60]))
dM= *(*int32)(unsafe.Add(a,_consts[61]))
b5= *_i32(a,uint32(b4+(dM|base.I32_wrap_i64(O))<<2))
if b5== -1{aC=b2
goto j
}
b6=b5
U:H=b6+b4
d1= *_i64(a,uint32(H)+16)
if d1!=O{goto s
}
dN= *_i32(a,uint32(H)+24)
if dN!=0{goto s
}
I=H
t:if I!=0{goto V
}
Fn13870(m,1,8857045,0)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
W:if ag!=0{goto R
}
goto d
x:q=h
W=h+16
goto l
m:bk=aU-1
if bk!=0{h=W
aR=j
aS=n
aT=af
w=ag
aU=bk
o=bh
p=bi
V=bj
goto w
}
goto W
y:aX= *_i32(a,uint32(q))
cu=int32(*_u8(a,uint32(aX)+16))
x=aX+8
aY=cu
goto z
X:bg=0
c=bg
f=200
d=bg
goto e
A:l= *_i32(a,uint32(x))
a6= *_i32(a,uint32(l)+24)
if a6==0{goto c
}
cN=int32(*_u8(a,uint32(l)+8))
if cN&4!=0{goto Y
}
ba= *_i32(a,uint32(l)+20)
if ba==0{goto c
}
cQ= *_i32(a,uint32(l)+16)
r=cQ+24
bb=ba<<5
L=0
Z:cR=int32(*_u8(a,uint32(r-16)))
if cR!=0{goto aa
}
ca=L
ab:bd=32
be=bb-bd
if be!=0{r=r+bd
bb=be
L=ca
goto Z
}
goto c
B:y= *_i32(a,uint32(x))
cv= *_i32(a,uint32(y)+16)
cw= *(*int32)(unsafe.Add(a,_consts[63]))
if cv!=cw{goto c
}
a0=y+32
cx=int32(*_u8(a,uint32(y)+40))
if cx==10{goto ac
}
X=a0
ad:cz=int32(*_u8(a,uint32(X)+8))
if cz!=4{goto ae
}
i=y
af:a1= *_i32(a,uint32(X))
if a1==999998{goto ag
}
Y=a1
ah:a4=i- -64
cF=int32(*_u8(a,uint32(i)+72))
if cF==10{goto ai
}
Z=a4
aj:cH=int32(*_u8(a,uint32(Z)+8))
if cH==6{goto ak
}
aa=0
al:a5=i+80
cJ=int32(*_u8(a,uint32(i)+88))
if cJ==10{goto am
}
ab=a5
an:cL=int32(*_u8(a,uint32(ab)+8))
if cL!=6{c=aa
f=Y
d=0
goto e
}
cM= *_i32(a,uint32(ab))
c=aa
f=Y
d=cM+20
goto e
ac:cy= *_i32(a,uint32(a0))
X=cy+8
goto ad
ae:Fn13870(m,1,8393893,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(x))
i=cB
goto af
ag:a2=i+48
cC=int32(*_u8(a,uint32(i)+56))
if cC==10{goto ao
}
a3=a2
ap:cE=int32(*_u8(a,uint32(a3)+8))
Y=cE
goto ah
ao:cD= *_i32(a,uint32(a2))
a3=cD+8
goto ap
ai:cG= *_i32(a,uint32(a4))
Z=cG+8
goto aj
ak:cI= *_i32(a,uint32(Z))
aa=cI+20
goto al
am:cK= *_i32(a,uint32(a5))
ab=cK+8
goto an
Y:ac= *_i32(a,uint32(l)+20)
if ac==a6{goto c
}
if ac==0{goto c
}
cO= *_i32(a,uint32(l)+16)
b8=0
ad=cO+8
a7=ac<<4
aE=b8
K=b8
aq:cP=int32(*_u8(a,uint32(ad)))
if cP!=0{goto ar
}
b9=K
as:a8=16
a9=a7-a8
if a9!=0{ad=ad+a8
a7=a9
aE=aE+1
K=b9
goto aq
}
goto c
ar:if aE!=K{goto X
}
b9=K+1
goto as
aa:bc=200
ae=0
cS= *_i32(a,uint32(r))
if cS!=0{c=ae
f=bc
d=ae
goto e
}
dW= *_i64(a,uint32(r-8))
if dW!=L{c=ae
f=bc
d=0
goto e
}
ca=L+1
goto ab
f:j=c
n=d
af=f
ag=w+1
bh=c
bi=d
bj=f
goto m
g:if d==0{goto u
}
if p==0{goto u
}
cU=Fn37990(m,d,p)
a=m.M
if cU==0{goto f
}
goto d
n:if c!=0{goto g
}
if o!=0{goto d
}
goto g
u:if d!=0{goto f
}
if p!=0{goto d
}
goto f
C:aj=11
goto E
h:A=al
goto p
F:dY=int64(*(*uint32)(unsafe.Add(a,_consts[62])))
if uint64(N)<uint64(dY){goto at
}
au:A=0
goto p
at:c3= *(*int32)(unsafe.Add(a,_consts[60]))
br=c3+base.I32_wrap_i64(N)<<4
c4=int32(*_u8(a,uint32(br)+8))
if c4!=0{al=br
goto h
}
goto au
av:al=ak
goto h
o:bv= *_i32(a,uint32(z)+12)
if bv!= -1{bu=bv
goto G
}
goto av
H:c7= *_i32(a,uint32(A))
e=c7
goto b
S: *_i64(a,uint32(b)+8)=0
if n!=0{goto aw
}
ax:F=Fn37997(m,j)
a=m.M
au= *_i32(a,uint32(l2))
if au!=0{goto ay
}
aw=F
az:dw=Fn13743(m,l2,aw,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bK= *_i32(a,uint32(l2))
dy= *_i32(a,uint32(bK)+16)
ax=aw
bL=bK
bM=dy
aA:if F!=0{goto aB
}
aC:bN= *_i32(a,uint32(l2))
*_i32(a,uint32(bN)+16)=ax
dz=0
*_u8(a,uint32(ax+bN)+20)=uint8(dz)
G=Fn37997(m,j)
a=m.M
ay= *_i32(a,uint32(b)+8)
if ay!=0{goto aD
}
aA=G
aE:dB=Fn13743(m,b+8,aA,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bP= *_i32(a,uint32(b)+8)
dD= *_i32(a,uint32(bP)+16)
aB=aA
bQ=bP
bR=dD
aF:if G!=0{goto aG
}
aH:bS= *_i32(a,uint32(b)+8)
s=0
*_u8(a,uint32(bS+aB)+20)=uint8(s)
*_i32(a,uint32(bS)+16)=aB
bT= *(*int32)(unsafe.Add(a,_consts[64]))
bU= *_i32(a,uint32(b)+8)
bV=bU+20
bW= *_i32(a,uint32(bU)+16)
bX=Fn13251(m,27997528,bV,bW)
a=m.M
if bX==s{goto aI
}
b0=bX
aJ:dE= *_i32(a,uint32(b0))
k=dE
k:t= *_i32(a,uint32(b)+8)
if t==0{e=k
goto b
}
dF=int32(*_u8(a,uint32(t)+4))
if dF&64!=0{e=k
goto b
}
dG= *_i32(a,uint32(t))
b1=dG-1
*_i32(a,uint32(t))=b1
if b1!=0{e=k
goto b
}
Fn11415(m,t)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
e=k
goto b
aw:c9=Fn7534(m,l0,n)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bw= *_i32(a,uint32(c9)+12)
B=Fn37997(m,bw)
a=m.M
am= *_i32(a,uint32(l2))
if am!=0{goto aK
}
ao=B
aL:dc=Fn13743(m,l2,ao,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
by= *_i32(a,uint32(l2))
de= *_i32(a,uint32(by)+16)
ap=ao
bz=by
bA=de
aM:if B!=0{goto aN
}
aO:bB= *_i32(a,uint32(l2))
*_i32(a,uint32(bB)+16)=ap
C=ap+1
df= *_i32(a,uint32(l2)+4)
if uint32(df)<=uint32(C){goto aP
}
bC=bB
aQ:dj=58
*_u8(a,uint32(C+bC+19))=uint8(dj)
dk= *_i32(a,uint32(l2))
*_i32(a,uint32(dk)+16)=C
D=Fn37997(m,n)
a=m.M
aq= *_i32(a,uint32(b)+8)
if aq!=0{goto aR
}
as=D
aS:dm=Fn13743(m,b+8,as,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bE= *_i32(a,uint32(b)+8)
do= *_i32(a,uint32(bE)+16)
at=as
bF=bE
bG=do
aT:if D!=0{goto aU
}
aV:bH= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bH)+16)=at
E=at+1
dp= *_i32(a,uint32(b)+12)
if uint32(dp)<=uint32(E){goto aW
}
bI=bH
aX:dt=58
*_u8(a,uint32(E+bI+19))=uint8(dt)
du= *_i32(a,uint32(b)+8)
*_i32(a,uint32(du)+16)=E
goto ax
aK:bx= *_i32(a,uint32(am)+16)
an=bx+B
db= *_i32(a,uint32(l2)+4)
if uint32(an)<uint32(db){ap=an
bz=am
bA=bx
goto aM
}
ao=an
goto aL
aN:base.MemoryCopy(m,bz+bA+20,bw,B)
goto aO
aP:dg=Fn13743(m,l2,C,0)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(l2))
bC=di
goto aQ
aR:bD= *_i32(a,uint32(aq)+16)
ar=bD+D
dl= *_i32(a,uint32(b)+12)
if uint32(ar)<uint32(dl){at=ar
bF=aq
bG=bD
goto aT
}
as=ar
goto aS
aU:base.MemoryCopy(m,bF+bG+20,n,D)
goto aV
aW:dq=Fn13743(m,b+8,E,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(b)+8)
bI=ds
goto aX
ay:bJ= *_i32(a,uint32(au)+16)
av=bJ+F
dv= *_i32(a,uint32(l2)+4)
if uint32(av)<uint32(dv){ax=av
bL=au
bM=bJ
goto aA
}
aw=av
goto az
aB:base.MemoryCopy(m,bL+bM+20,j,F)
goto aC
aD:bO= *_i32(a,uint32(ay)+16)
az=bO+G
dA= *_i32(a,uint32(b)+12)
if uint32(az)<uint32(dA){aB=az
bQ=ay
bR=bO
goto aF
}
aA=az
goto aE
aG:base.MemoryCopy(m,bQ+bR+20,j,G)
goto aH
aI:if bT==0{k=s
goto k
}
bY= *_i32(a,uint32(bT)+64)
if bY==0{k=s
goto k
}
bZ=Fn13251(m,bY,bV,bW)
a=m.M
if bZ==0{k=s
goto k
}
b0=bZ
goto aJ
j:I=aC
goto t
T:d0=int64(*(*uint32)(unsafe.Add(a,_consts[62])))
if uint64(O)<uint64(d0){goto aY
}
aZ:I=0
goto t
aY:dK= *(*int32)(unsafe.Add(a,_consts[60]))
b3=dK+base.I32_wrap_i64(O)<<4
dL=int32(*_u8(a,uint32(b3)+8))
if dL!=0{aC=b3
goto j
}
goto aZ
a0:aC=b2
goto j
s:b7= *_i32(a,uint32(H)+12)
if b7!= -1{b6=b7
goto U
}
goto a0
V:aD= *_i32(a,uint32(I))
dO= *_i32(a,uint32(aD)+8)
dP= *_i32(a,uint32(aD)+4)
Fn7537(m,l0,dO,dP,l2)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
e=aD
goto b
}
func Fn8926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,aQ,b,aR,T,aS,D,aT,U,aU,V,W,aV,X,aW,Y int32
var Z,aX,aa,ab,y,ac,ad,aY,aZ,ae,a0,a1,a2,af,a3,a4 int32
var ag,a5,c,a6,a7,a8,z,a9,ba,bb,bc,bd,be,bf,bg,E int32
var ah,bh,p,bi,bj,ai,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var d,aj,ak,bu,F,A,q,G,al,am,an,bv,ao,ap,aq,ar int32
var as,H,at,au,av,aw,bw,ax,I,r,bx,ay,by,h,j,bz int32
var az,aA,bA,bB,aB,bC,bD,bE,s,bF,bG,J,bH,K,aC,aD int32
var bI,bJ,aE,bK,bL,bM,L,bN,bO,N,bP,bQ,O,bR,t,P int32
var bS,bT,bU,bV,aF,bW,k,l,n,bX,bY,bZ,b0,Q,R,B int32
var aG,aH,b1,aI,b2,aJ,b3,b4,b5,S,g,b6,b7,b8,b9,C int32
var ca,cb,cc,cd,u,v,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn int32
var co,cp,cq,w,e,aK,cr,cs,aL,ct,cu,cv,cw,cx,o,aM int32
var cy,x,aN,cz,aO,cA,f int32
var aP,cB int64
_,_,_,_=a7,cb,cm,cu
i=0
aQ=m.G0
b=aQ-688
m.G0=b
*_i32(a,uint32(b)+684)=i
*_i32(a,uint32(b)+140)=i
*_i32(a,uint32(b)+132)=i
*_u8(a,uint32(b)+160)=uint8(i)
*_i32(a,uint32(b)+124)=i
aR=Fn37992(m,l2,9510924)
a=m.M
T=aR+l2
aS=int32(*_u8(a,uint32(T)))
if aS!=0{goto u
}
D=i
v:aT=Fn37992(m,l2,9510940)
a=m.M
U=aT+l2
aU=int32(*_u8(a,uint32(U)))
if aU!=0{goto w
}
V=0
x:if V!=0{goto y
}
if D!=0{y=1
goto h
}
X=0
Fn11194(m,l0,l5,l3,34,8971099,X)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f=X
b:m.G0=b+688
return f
u:D=T
goto v
h:if l5==0{goto i
}
ac=8688881
ad=8392374
aY= *_i32(a,uint32(l5)+8)
aZ=Fn37997(m,ac)
a=m.M
ae=Fn13251(m,aY,ac,aZ)
a=m.M
if ae==0{goto z
}
a0= *_i32(a,uint32(ae))
a1=Fn37997(m,ad)
a=m.M
a2=Fn13251(m,a0,ad,a1)
a=m.M
af=a2
A:if af==0{goto i
}
if y==1{goto B
}
ag=0
Fn11194(m,l0,l5,l3,36,8972005,ag)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=ag
goto b
C:Y=97
Z=Fn37989(m,l2,Y)
a=m.M
aX=int32(*_u8(a,uint32(Z)))
if aX==Y{goto D
}
aa=0
E:if aa!=0{goto F
}
ab=2
G:y=ab
goto h
w:V=U
goto x
y:if D==0{goto C
}
W=0
Fn11194(m,l0,l5,l3,36,8563152,W)
a=m.M
aV=m.ExcPending
if aV==0{f=W
goto b
}
a:return 0
D:aa=Z
goto E
F:ab=3
goto G
i:c=Fn8927(m,l0,l1,l3,l5,b+128,b+684,b+136,b+132)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if c==0{goto H
}
a7=Fn11217(m,c,9835846,8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
z=0
*_u8(a,uint32(b)+160)=uint8(z)
a9=Fn11221(m,c,b+160,511,z)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{e=z
goto c
}
I:bb=int32(*_u8(a,uint32(b)+160))
if 9<uint32((bb-48)&255){goto g
}
bc=int32(*_u8(a,uint32(b)+161))
if 9<uint32((bc-48)&255){goto g
}
bd=int32(*_u8(a,uint32(b)+162))
if 9<uint32((bd-48)&255){goto g
}
be=int32(*_u8(a,uint32(b)+163))
if be==32{goto J
}
g:bf=Fn11221(m,c,b+160,511,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto I
}
e=z
c:aK= *_i32(a,uint32(b)+684)
if aK!=0{goto K
}
L:if c!=0{goto M
}
N:cw=int32(*_u8(a,uint32(b)+160))
if cw!=0{goto O
}
P:o=0
aM= *_i32(a,uint32(b)+124)
if aM==o{f=o
goto b
}
*_i32(a,uint32(b))=aM
Fn11194(m,l0,l5,l3,54,9204909,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
x= *_i32(a,uint32(b)+124)
aN= *_i32(a,uint32(x)+4)
if aN&64!=0{f=o
goto b
}
cz= *_i32(a,uint32(x))
aO=cz-1
*_i32(a,uint32(x))=aO
if aO!=0{f=o
goto b
}
if aN&128!=0{goto Q
}
Fn11415(m,x)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
f=o
goto b
z:af=0
goto A
B:a3=Fn8965(m,l0,l1,l2,l3,l4,l5)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=a3
goto b
H:e=0
goto c
J:E=0
ah=Fn37981(m,b+160,E,10)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if uint32(ah-300)<4294967196{e=ah
goto c
}
p= *_i32(a,uint32(b)+684)
bi= *_i32(a,uint32(p)+24)
*_i32(a,uint32(b)+112)=bi
Fn11224(m,c,9835712,b+112)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ai=0
*_u8(a,uint32(b)+160)=uint8(ai)
bk=Fn11221(m,c,b+160,511,ai)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{d=E
goto j
}
R:bm=int32(*_u8(a,uint32(b)+160))
if 9<uint32((bm-48)&255){goto f
}
bn=int32(*_u8(a,uint32(b)+161))
if 9<uint32((bn-48)&255){goto f
}
bo=int32(*_u8(a,uint32(b)+162))
if 9<uint32((bo-48)&255){goto f
}
bp=int32(*_u8(a,uint32(b)+163))
if bp!=32{goto f
}
bq=Fn37981(m,b+160,0,10)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d=bq
j:switch y-1{case 0:goto S
case 1:goto T
default:t=d
}
k:P=Fn8928(m,c,b+144,b+140)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if P==0{w=t
goto e
}
if y!=2{goto U
}
bT=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
*_u8(a,uint32(b)+164)=uint8(bT)
bU= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+160)=bU
Q=P
R=t
B=0
l:aG= *_i32(a,uint32(p)+24)
if aG!=0{goto V
}
aH=9440401
W: *_i32(a,uint32(b)+52)=aH
*_i32(a,uint32(b)+48)=b+160
Fn11224(m,c,9834667,b+48)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aI= *_i32(a,uint32(b)+140)
if aI==0{goto X
}
aJ=aI
Y: *_i32(a,uint32(b)+36)=Q
*_i32(a,uint32(b)+32)=aJ
b3=Fn13850(m,b+120,0,9094623,b+32)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+120)
S=0
g=Fn11253(m,b5,b3,8,2,S,S,l5,b+124,S)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(b)+120)
Fn11415(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if g==0{goto Z
}
C=Fn8929(m,c,b+160)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if C==125{goto m
}
if C==150{goto m
}
cb=Fn11207(m,g,3)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
e=C
goto c
aa:d=E
goto j
f:bs=Fn11221(m,c,b+160,511,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto R
}
goto aa
e:e=w
goto c
ab:Fn11194(m,l0,l5,l3,18,9068785,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[67]))=20
w=d
goto e
ac: *(*int32)(unsafe.Add(a,_consts[67]))=44
w=d
goto e
U:bZ=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
*_u8(a,uint32(b)+164)=uint8(bZ)
b0= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(b)+160)=b0
Q=P
R=t
B=0
goto l
d:bX=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
*_u8(a,uint32(b)+164)=uint8(bX)
bY= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+160)=bY
Q=k
R=l
B=n
goto l
ad:aF=Fn8928(m,c,b+144,b+140)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if aF==0{e=d
goto c
}
k=aF
l=d
n=r
goto d
ae:cB= *_i64(a,uint32(s))
*_i64(a,uint32(b)+64)=cB
Fn11194(m,l0,l5,l3,57,9011545,b- -64)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
e=J
goto c
T:K=0
if l5==K{N=K
goto n
}
aC=8688881
aD=8889665
bI= *_i32(a,uint32(l5)+8)
bJ=Fn37997(m,aC)
a=m.M
aE=Fn13251(m,bI,aC,bJ)
a=m.M
if aE==0{goto af
}
bK= *_i32(a,uint32(aE))
bL=Fn37997(m,aD)
a=m.M
bM=Fn13251(m,bK,aD,bL)
a=m.M
L=bM
ag:if L==0{N=K
goto n
}
bN=Fn13668(m,L)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
N=bN
n:if 99<uint32(d-200){t=d
goto k
}
if N==0{goto ab
}
bP= *_i32(a,uint32(p)+24)
*_i32(a,uint32(b)+96)=bP
Fn11224(m,c,9835723,b+96)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
O=Fn8929(m,c,b+160)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if uint32(O-300)<4294967196{e=O
goto c
}
t=O
goto k
S:if uint32(d-300)<4294967196{goto ac
}
aj=32
ak=Fn37989(m,b+160,aj)
a=m.M
bu=int32(*_u8(a,uint32(ak)))
if bu==aj{goto ah
}
F=0
ai:if F==0{goto aj
}
A=F+1
o:q=A+1
G=int32(*_i8(a,uint32(A)))
al=G&255
if al==32{A=q
goto o
}
if 4294967290<uint32(G-14){A=q
goto o
}
am=1
switch al-43{case 0:an=am
goto p
default:case 2:goto ak
}
ao=q-1
ap=G
aq=am
al:ar=0
as=ap-48
if uint32(as)<=9{goto am
}
I=ar
an:if aq!=0{goto ao
}
r=I
ap:if l5==0{goto ad
}
bx= *_i32(a,uint32(l5))
if bx==0{h=r
goto q
}
ay=0
Fn11210(m,l5,5,ay,b+160,d,ay,r)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
h=r
q:j=Fn8928(m,c,b+144,b+140)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if j==0{w=d
goto e
}
if l5==0{k=j
l=d
n=h
goto d
}
az=8688881
aA=8560229
bA= *_i32(a,uint32(l5)+8)
bB=Fn37997(m,az)
a=m.M
aB=Fn13251(m,bA,az,bB)
a=m.M
if aB==0{goto aq
}
bC= *_i32(a,uint32(aB))
bD=Fn37997(m,aA)
a=m.M
bE=Fn13251(m,bC,aA,bD)
a=m.M
s=bE
ar:if s==0{k=j
l=d
n=h
goto d
}
bF=int32(*_u8(a,uint32(s)+8))
if bF!=4{k=j
l=d
n=h
goto d
}
aP= *_i64(a,uint32(s))
if aP<=0{k=j
l=d
n=h
goto d
}
*_i64(a,uint32(b)+80)=aP
Fn11224(m,c,9835257,b+80)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
J=Fn8929(m,c,b+160)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if uint32(J-400)<=4294967195{goto ae
}
k=j
l=J
n=h
goto d
ah:F=ak
goto ai
aj:h=0
goto q
p:bv=int32(*_i8(a,uint32(q)))
ao=q
ap=bv
aq=an
goto al
ak:an=0
goto p
am:H=ao+1
at=as
au=ar
as:av=10
aw=au*av-at
bw=int32(*_i8(a,uint32(H)))
ax=bw-48
if uint32(ax)<uint32(av){H=H+1
at=ax
au=aw
goto as
}
I=aw
goto an
ao:r=0-I
goto ap
aq:s=0
goto ar
af:L=0
goto ag
V:aH=aG+20
goto W
X:b2= *_i32(a,uint32(p)+12)
aJ=b2+20
goto Y
Z:b9=0
*_u8(a,uint32(b)+160)=uint8(b9)
w=R
goto e
m:Fn11242(m,g,l5)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if l5==0{goto r
}
u= *_i32(a,uint32(l5))
if u==0{goto r
}
*_i32(a,uint32(u)+20)=B
v=0
*_i32(a,uint32(u)+16)=v
ce= *_i32(a,uint32(u)+12)
*_i32(a,uint32(u)+12)=ce|1
Fn11210(m,l5,7,v,v,v,v,B)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
r:cg= *_i32(a,uint32(b)+132)
if cg==0{goto s
}
ch=Fn11254(m,g,57,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if 0<=ch{goto at
}
au:Fn11194(m,l0,l5,l3,56,8972281,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=Fn11207(m,g,3)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=0
*_u8(a,uint32(b)+160)=uint8(co)
e=C
goto c
s: *_i32(a,uint32(g)+60)=c
Fn9589(m,p)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
f=g
goto b
at:cj=Fn11255(m,g,1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if 0<=cj{goto s
}
goto au
K:Fn9589(m,aK)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto L
M:if l5==0{goto t
}
cs= *_i32(a,uint32(l5))
if cs==0{goto t
}
aL=0
Fn11210(m,l5,9,2,b+160,e,aL,aL)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
t:cu=Fn11207(m,c,3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto N
O: *_i32(a,uint32(b)+16)=b+160
Fn11194(m,l0,l5,l3,60,8611636,b+16)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto P
Q:Fn38023(m,x)
a=m.M
f=o
goto b
}
func Fn11416(m*base.Module,l0 int32)int32{a:=m.M
var ab,aS,aT,aU,aV,r,g,s,C,i,ac,ad,aW,D,E,F int32
var ae,aX,af,ag,ah,G,ai,aj,H,aY,aZ,ak,a0,I,al,a1 int32
var j,c,am,a2,an,ao,J,a3,ap,e,a4,a5,aq,a6,K,ar int32
var a7,as,a8,at,t,a9,ba,au,bb,L,av,bc,bd,be,N,u int32
var aw,bf,b,ax,O,ay,az,d,h,k,v,aA,w,P,x,Q int32
var R,bg,l,bh,S,y,aB,aC,aD,bi,z,n,o,aE,T,p int32
var bj,bk,aF,bl,bm,bn,A,aG,bo,bp,U,aH,q,bq,aI,br int32
var aJ,bs,f,bt,bu,bv,aK,bw,V,aL,W,bx,X,by,bz,aM int32
var Y,bA,bB,bC,bD,bE,bF,bG,bH,bI,aN,bJ,bK,Z,bL int32
var B,aO,aP,aQ,bM,aR,aa int64
var bN float64
ab=0
aS=m.G0
aT=m.G4
if aS-aT<65536{goto m
}
aU=m.G0
m.G0=aU-32
aV= *_i32(a,uint32(l0))
if aV==0{goto n
}
aN= *_i32(a,uint32(l0)+228)
if aN==0{goto o
}
bJ=m.T0[aN].(func(*base.Module)int32)(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Z=bJ
f:bL=m.G0
m.G0=bL+32
return Z
m:base.Wasm_trap_unreachable()
for{}
n:r=ab
p:g=r<<2
s=l0+20+g
C= *_i32(a,uint32(s))
if C==0{goto b
}
i=C
ac=0
q:ad=i& -2097152
aW= *_i32(a,uint32(ad))
if aW!=l0{goto r
}
D=ad+432
E=int32(uint32(i)>>12)&511
F= *_i32(a,uint32(D+E<<2))
if F&1073741824!=0{goto s
}
af=E
ag=F
t:ah=int32(uint32(ag)>>16)&1023
G= *_i32(a,uint32(g)+uint32(_consts[72]))
if uint32(G)<=uint32(ah){goto u
}
ai=ah+1
*_i32(a,uint32(D+af<<2))=ai<<16+(r| -2147483648)
aj=base.B2i32(ai==G)|ac
H= *_i32(a,uint32(i))
if H==0{goto v
}
aY= *_i32(a,uint32(l0)+16)
aZ= *_i32(a,uint32(g)+uint32(_consts[73]))
ak=i+aZ-4
a0= *_i32(a,uint32(ak))
I=aY^a0^ak
al=8
if int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(I,al)==H{i=H
ac=aj
goto q
}
Fn11412(m,9034478)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:Fn11412(m,9034478)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:Fn11412(m,9034478)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:bf= *_i32(a,uint32(l0)+180)
b=bf
ax=1
O=ab
x:ay= *_i32(a,uint32(b)+20)
if 2<=uint32(ay){goto y
}
T=O
z:p= *_i32(a,uint32(b)+4)
bj= *_i32(a,uint32(b)+16)
if ax|base.B2i32(bj!=511)!=0{goto c
}
bk= *_i32(a,uint32(p)+8)
if bk!=b{goto A
}
aF= *_i32(a,uint32(b)+8)
bl= *_i32(a,uint32(aF)+4)
if bl!=b{goto B
}
*_i32(a,uint32(p)+8)=aF
bm= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bm)+4)=p
bn= *_i32(a,uint32(l0)+188)
A=bn-1
*_i32(a,uint32(l0)+188)=A
aG= *_i32(a,uint32(l0)+196)
bN= *_f64(a,uint32(l0)+200)
if base.F64_lt(base.F64_convert_i32_s(aG+A),base.F64_add(bN,float64(0.1)))!=0{goto C
}
bp= *_i32(a,uint32(l0)+208)
if A!=bp{goto D
}
U= *_i32(a,uint32(l0)+184)
aH= *_i32(a,uint32(l0)+212)
if aH<4{goto E
}
q=U
F: *_i32(a,uint32(b)+4)=q
*_i32(a,uint32(l0)+184)=b
*_i32(a,uint32(l0)+196)=aG+1
bq= *_i32(a,uint32(l0)+16)
aI=8
*_i32(a,uint32(b)+12)=bq^(b+12)^(int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(aI)%32))^base.I32_rotr(q,aI))
c:bC= *_i32(a,uint32(l0)+180)
if p!=bC{b=p
ax=0
O=T
goto x
}
Z=T<<12
goto f
b:aw=r+1
if aw!=30{r=aw
goto p
}
goto w
v:if aj&1==0{goto b
}
j=s
c=C
G:am=c& -2097152
a2= *_i32(a,uint32(am))
if l0==a2{goto H
}
Fn11412(m,9034478)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:ae=E-int32(uint32(F)>>16)&511
aX= *_i32(a,uint32(D+ae<<2))
af=ae
ag=aX
goto t
a:return 0
d:if u!=0{j=N
c=u
goto G
}
goto b
I:Fn11412(m,9034478)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:an=am+432
ao=int32(uint32(c)>>12)&511
J= *_i32(a,uint32(an+ao<<2))
if J&1073741824!=0{goto J
}
ap=J
K:if G==int32(uint32(ap)>>16)&1023{goto L
}
t= *_i32(a,uint32(c))
if c==s{goto M
}
if t==0{goto b
}
a9= *_i32(a,uint32(g)+uint32(_consts[73]))
ba= *_i32(a,uint32(l0)+16)
au=c+a9-4
bb= *_i32(a,uint32(au))
L=ba^bb^au
av=8
if t==int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(av)%32))^base.I32_rotr(L,av){N=c
u=t
goto d
}
Fn11412(m,9034478)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:a3= *_i32(a,uint32(an+(ao-int32(uint32(J)>>16)&511)<<2))
ap=a3
goto K
L:e= *_i32(a,uint32(c))
if e!=0{goto N
}
O: *_i32(a,uint32(j))=e
if j!=s{goto P
}
Q:N=j
u=e
goto d
N:a4= *_i32(a,uint32(l0)+16)
a5= *_i32(a,uint32(g)+uint32(_consts[73]))
aq=c+a5-4
a6= *_i32(a,uint32(aq))
K=a4^a6^aq
ar=8
if e!=int32(uint32((K^base.I32_rotr(K,int32(16)))&-16711936)>>(uint(ar)%32))^base.I32_rotr(K,ar){goto I
}
goto O
P:a7= *_i32(a,uint32(g)+uint32(_consts[73]))
as=j+a7-4
a8= *_i32(a,uint32(l0)+16)
at=8
*_i32(a,uint32(as))=as^(a8^(int32(uint32((e^base.I32_rotr(e,int32(16)))&-16711936)>>(uint(at)%32))^base.I32_rotr(e,at)))
goto Q
M:N=c
u=t
goto d
R:Fn11412(m,9034478)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:Fn11412(m,9034478)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:Fn11412(m,9034478)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:Fn11412(m,9034478)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:az=b+368
d=1
h=ay
k=O
T:v=int32(uint32(d)>>6)
aA=v<<3
w=az+aA
B= *_i64(a,uint32(w))
aO=int64(1)<<(uint(base.I64_extend_i32_u(d))%64)
if B&aO==0{goto U
}
P=b+432+d<<2
x= *_i32(a,uint32(P))
if x<0{goto V
}
z=x&1023
n=h
o=k
e:aE=d+z
if uint32(aE)<uint32(n){d=aE
h=n
k=o
goto T
}
T=o
goto z
U:z=1
n=h
o=k
goto e
V:Q=x&31
R=Q<<2
bg= *_i32(a,uint32(R)+uint32(_consts[72]))
if bg!=int32(uint32(x)>>16)&1023{*_i32(a,uint32(P))=Q| -2147483648
bi= *_i32(a,uint32(R)+uint32(_consts[74]))
z=bi
n=h
o=k
goto e
}
l= *_i32(a,uint32(R)+uint32(_consts[74]))
bh= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=l+bh
if int32(1)<<(uint(Q)%32)&851967!=0{goto W
}
aP=base.I64_extend_i32_u(d&63)
S=d+l-1
y=int32(uint32(S)>>6)
if y!=v{goto X
}
aa= -1
*_i64(a,uint32(w))=B&(aa<<(uint(aP)%64)&int64(uint64(aa)>>(uint(base.I64_extend_i32_u(S^-1))%64))^aa)
g: *_i32(a,uint32(P))=0
if d+l==h{goto Y
}
aD=h
Z:z=l
n=aD
o=l+k
goto e
W: *_i64(a,uint32(w))=B&(aO^ -1)
goto g
X:aQ= -1
*_i64(a,uint32(w))=B&(aQ<<(uint(aP)%64)^aQ)
if v+1==y{goto h
}
aB=(y+(v^ -1))<<3
if aB==0{goto h
}
base.MemoryFill(m,aA+(b+376),int32(0),aB)
h:aC=az+y<<3
bM= *_i64(a,uint32(aC))
aR= -1
*_i64(a,uint32(aC))=bM&(int64(uint64(aR)>>(uint(base.I64_extend_i32_u(S^-1))%64))^aR)
goto g
Y: *_i32(a,uint32(b)+20)=d
aD=d
goto Z
i: *_i32(a,uint32(l0)+184)=b
goto c
aa:Fn38023(m,f)
a=m.M
goto i
j:Y= *_i32(a,uint32(l0)+4)
if Y!=0{goto ab
}
Fn38023(m,b)
a=m.M
goto c
k: *_i32(a,uint32(l0)+212)=aM
goto j
ac:aM=aH+1
goto k
l:bt= *_i32(a,uint32(b)+24)
bu= *_i32(a,uint32(f)+24)
if uint32(bu)<uint32(bt){goto j
}
bv= *_i32(a,uint32(f)+12)
aK=bv^(f+12)
bw= *_i32(a,uint32(l0)+16)
V=aK^bw
aL=8
W=int32(uint32((V^base.I32_rotr(V,int32(16)))&-16711936)>>(uint(aL)%32))^base.I32_rotr(V,aL)
if W&2097151!=0{goto S
}
bx= *_i32(a,uint32(f)+4)
if bx!=W{goto R
}
*_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b)+12)=aK^(b+12)
X= *_i32(a,uint32(l0)+4)
if X==0{goto aa
}
by= *_i32(a,uint32(X)+4)
m.T0[by].(func(*base.Module,int32,int32,int32))(m,X,f,2097152)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto i
E:bs= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=bs-2097152
if U==0{goto ac
}
f=U
goto l
D:br= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=br-2097152
aJ= *_i32(a,uint32(l0)+184)
if aJ!=0{f=aJ
goto l
}
*_i32(a,uint32(l0)+208)=A
aM=0
goto k
C:bo= *_i32(a,uint32(l0)+184)
q=bo
goto F
ab:bA= *_i32(a,uint32(Y)+4)
m.T0[bA].(func(*base.Module,int32,int32,int32))(m,Y,b,2097152)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto c
o:Z=0
goto f
}
func Fn14560(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,br,bs,bt,l,aq,ar,t,J,K,as,at,au,av,B,n int32
var aw,ax,d,ay,az,bu,aA,u,bv,aB,bw,aC,bx,aD,aE,L int32
var by,bz,C,aF,bA,aG,D,N,v,bB,bC,bD,O,aH,bE,b int32
var g,h,w,P,bF,bG,aI,Q,bH,bI,bJ,bK,bL,bM,R,x int32
var bN,bO,bP,E,aJ,aK,bQ,aL,bR,S,bS,aM,aN,bT,aO,aP int32
var bU,T,bV,aQ,bW,aR,bX,bY,U,V,o,aS,F,bZ,W,q int32
var b0,b1,b2,X,b3,b4,Y,r,b5,aT,aU,b6,aV,b7,aW,y int32
var b8,aX,aY,b9,Z,ca,cb,aZ,a0,aa,a1,cc,ab,ac,a2,cd int32
var ad,ce,a3,a4,cf,a5,cg,ae,s,ch,ci,cj,ck,cl,cm,a6 int32
var cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,af,a7,cA int32
var ag,z,c,cB,a8,a9,ah,ba,cC,ai,cD,bb,aj,bc,cE,bd int32
var cF,cG,cH,G,be,cI,bf,cJ,bg,ak,cK,cL,al,bh,cM,am int32
var bi,cN,bj,bk,cO,bl,cP,an,A,cQ,bm,bn,cR,i,j,cS int32
var cT,ao,H,ap,bo,cU,bp,cV,cW,cX,cY,k,cZ,p,c0,f int32
var e,bq,c1,c2 int32
I=0
br=m.G0
bs=m.G4
if br-bs<65536{goto K
}
bt=m.G0
m.G0=bt-32
l= *_i32(a,uint32(l0)+68)
aq= *_i32(a,uint32(l1))
if aq==0{goto f
}
ar= *_i32(a,uint32(aq)+12)
if ar==0{goto f
}
t=ar
J=I
K=I
L:as= *_i32(a,uint32(t)+28)
if as!=0{goto M
}
B=J
n=K
N:aw= *_i32(a,uint32(t)+8)
if aw!=0{t=aw
J=B
K=n
goto L
}
if B==0{goto f
}
if n==0{goto f
}
ax= *_i32(a,uint32(B)+12)
if ax==0{goto f
}
d=ax
O:ay= *_i32(a,uint32(d)+8)
az= *_i32(a,uint32(d)+28)
if az==0{goto i
}
bu= *_i32(a,uint32(az))
if bu!=76{goto i
}
aA= *_i32(a,uint32(d)+12)
if aA==0{goto i
}
u=aA
P:if u==0{goto Q
}
bv= *_i32(a,uint32(u)+44)
aB=base.B2i32(bv==4)
R:if aB!=0{goto S
}
T:aF= *_i32(a,uint32(u)+28)
if aF==0{goto m
}
bA= *_i32(a,uint32(aF))
if bA!=81{goto m
}
aG= *_i32(a,uint32(u)+8)
if aG!=0{u=aG
goto P
}
i:if ay!=0{d=ay
goto O
}
f:aH=Fn14735(m,l0,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if aH==0{goto n
}
b=aH
g=1
h=I
U:w= *_i32(a,uint32(b)+28)
P= *_i32(a,uint32(l1)+28)
if w==P{goto V
}
W:if w==0{goto r
}
bG= *_i32(a,uint32(w))
if bG!=48{goto r
}
if b==0{goto X
}
aI= *_i32(a,uint32(b)+44)
if aI==5{goto Y
}
Q=base.B2i32(aI==7)
s:if Q!=0{k=b
goto d
}
bH= *_i32(a,uint32(l)+80)
if bH!=0{k=b
goto d
}
*_i32(a,uint32(l)+80)=1
p=b
e:Fn14716(m,l0,p)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
f=g
e=h
b:bq=Fn14735(m,l0,e)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if bq!=0{b=bq
g=f
h=e
goto U
}
n:c2=m.G0
m.G0=c2+32
return
K:base.Wasm_trap_unreachable()
for{}
M:at= *_i32(a,uint32(as))
if at==16{goto Z
}
au=K
aa:if at==46{goto ab
}
av=J
ac:B=av
n=au
goto N
Z:au=t
goto aa
ab:av=t
goto ac
ad:D= *_i32(a,uint32(d)+8)
N= *_i32(a,uint32(d)+4)
if N!=0{goto ae
}
af:if D!=0{goto ag
}
ah:v= *_i32(a,uint32(d))
if v==0{goto t
}
bB= *_i32(a,uint32(v)+12)
if d==bB{goto ai
}
aj:bC= *_i32(a,uint32(v)+16)
if bC!=d{goto t
}
bD= *_i32(a,uint32(d)+4)
*_i32(a,uint32(v)+16)=bD
t: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
*_i32(a,uint32(d))=n
O= *_i32(a,uint32(n)+12)
if O==0{goto ak
}
*_i32(a,uint32(O)+4)=d
al: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d)+8)=O
*_i32(a,uint32(n)+12)=d
goto i
m:goto ad
Q:aB=0
goto R
S:bw= *_i32(a,uint32(l0)+68)
aC=0
if d==aC{goto am
}
bx= *_i32(a,uint32(d)+44)
aD=base.B2i32(bx==4)
an:if aD==0{C=aC
goto o
}
aE= *_i32(a,uint32(d)+40)
L= *_i32(a,uint32(d)+36)
if aE==L{C=1
goto o
}
if aE!=L+1{C=0
goto o
}
by= *_i32(a,uint32(bw)+84)
bz=int32(*_u8(a,uint32(by+L)))
C=base.B2i32(bz==32)
o:if C==0{goto m
}
goto T
am:aD=0
goto an
ae: *_i32(a,uint32(N)+8)=D
goto af
ag: *_i32(a,uint32(D)+4)=N
goto ah
ai: *_i32(a,uint32(v)+12)=D
goto aj
ak: *_i32(a,uint32(n)+16)=d
goto al
a:return
d:Fn14607(m,l0,l1,k,565,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
p=k
goto e
V:bF= *_i32(a,uint32(b)+44)
if bF==5{k=b
goto d
}
goto W
r:bI= *_i32(a,uint32(l)+76)
if bI==0{R=P
x=w
goto u
}
bJ= *_i32(a,uint32(b)+44)
if 2<uint32(bJ-5){R=P
x=w
goto u
}
Fn14607(m,l0,l1,b,563,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l1)+28)
bM= *_i32(a,uint32(b)+28)
R=bL
x=bM
u:if R!=x{goto v
}
bN= *_i32(a,uint32(b)+44)
if bN!=6{goto v
}
*_i32(a,uint32(l1)+56)=1
Fn14541(m,l0,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l)+76)=1
E=0
aJ= *_i32(a,uint32(l1))
if aJ==E{f=g
e=E
goto b
}
aK= *_i32(a,uint32(aJ)+28)
if aK==0{f=g
e=E
goto b
}
bQ= *_i32(a,uint32(aK))
if bQ!=72{f=g
e=E
goto b
}
goto n
X:Q=0
goto s
Y:Q=1
goto s
v:if x==0{goto c
}
aL= *_i32(a,uint32(x))
if 2<=uint32(aL-38){goto ao
}
aO= *_i32(a,uint32(l1))
if aO==0{goto c
}
aP= *_i32(a,uint32(aO)+28)
if aP==0{goto c
}
bU= *_i32(a,uint32(aP))
if bU==72{goto w
}
c:T=0
if b==T{goto ap
}
bV= *_i32(a,uint32(b)+44)
aQ=base.B2i32(bV==4)
aq:if aQ==0{U=T
goto x
}
bW= *_i32(a,uint32(b)+40)
aR= *_i32(a,uint32(b)+36)
if uint32(aR+1)<uint32(bW){U=T
goto x
}
bX= *_i32(a,uint32(l)+84)
bY=int32(*_u8(a,uint32(bX+aR)))
U=base.B2i32(bY==32)
x:V= *_i32(a,uint32(b)+44)
if 13<uint32(V){goto j
}
if int32(1)<<(uint(V)%32)&7948==0{goto ar
}
*_i32(a,uint32(b))=l1
W= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=W
if W==0{goto y
}
*_i32(a,uint32(W)+8)=b
z: *_i32(a,uint32(l1)+16)=b
as:r=1
g:if r!=0{f=g
e=h
goto b
}
if b==0{goto at
}
b5= *_i32(a,uint32(b)+44)
aT=base.B2i32(b5==4)
au:if aT!=0{goto av
}
ca= *_i32(a,uint32(b)+44)
if ca==1{goto aw
}
aZ= *_i32(a,uint32(b)+28)
if aZ==0{k=b
goto d
}
a0= *_i32(a,uint32(aZ))
if a0==81{k=b
goto d
}
*_i32(a,uint32(l)+20)=0
if a0!=53{goto ax
}
ay:ce= *_i32(a,uint32(l0)+uint32(_consts[75]))
if ce!=0{c=b
goto k
}
a3= *_i32(a,uint32(b)+28)
a4= *_i32(a,uint32(a3)+16)
if a4&4==0{goto az
}
ae=a3
s=a4
aA:if s&2!=0{goto aB
}
if s&4!=0{goto aC
}
if s&32!=0{goto aD
}
if s&64!=0{goto aE
}
if s&896!=0{goto aF
}
cw= *_i32(a,uint32(ae))
if cw==53{goto aG
}
af=0
if b==af{ag=af
goto A
}
a7= *_i32(a,uint32(b)+28)
if a7==0{ag=af
goto A
}
cA= *_i32(a,uint32(a7)+16)
ag=base.B2i32(cA&1536!=0)
A:if ag!=0{p=b
goto e
}
aH:cY= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(cY)+12)=1
goto n
w:Fn14541(m,l0,l1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto aH
ao:if aL!=72{goto c
}
bR= *_i32(a,uint32(b)+44)
switch bR-5{case 0:goto aI
case 1:default:goto c
}
aM= *_i32(a,uint32(l1))
if aM==0{goto c
}
aN= *_i32(a,uint32(aM)+28)
if aN==0{goto c
}
bT= *_i32(a,uint32(aN))
if bT!=72{goto c
}
goto w
aI: *_i32(a,uint32(b))=l1
S= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=S
if S!=0{goto aJ
}
*_i32(a,uint32(l1)+12)=b
aK: *_i32(a,uint32(l1)+16)=b
Fn14536(m,l0,b,h)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
f=g
e=h
goto b
aJ: *_i32(a,uint32(S)+8)=b
goto aK
ap:aQ=0
goto aq
B: *_i32(a,uint32(b))=o
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(o)+12)=b
goto as
aL: *_i32(a,uint32(o)+16)=b
goto B
y: *_i32(a,uint32(l1)+12)=b
goto z
j:q=0
b0= *_i32(a,uint32(b)+28)
if b0==q{r=q
goto g
}
b1=Fn14580(m,b)
a=m.M
if b1==0{r=q
goto g
}
b2=Fn14583(m,b)
a=m.M
if b2==0{r=q
goto g
}
X= *_i32(a,uint32(b)+28)
if X!=0{goto aM
}
aN:b4=int32(*_u8(a,uint32(X)+9))
if b4&224==0{r=q
goto g
}
*_i32(a,uint32(b))=l1
Y= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=Y
if Y==0{goto y
}
*_i32(a,uint32(Y)+8)=b
goto z
ar:if V!=13{goto j
}
o=l1
aO:if o==0{goto j
}
aS= *_i32(a,uint32(o))
if aS!=0{o=aS
goto aO
}
F= *_i32(a,uint32(o)+12)
if F==0{goto aL
}
bZ= *_i32(a,uint32(F)+44)
if bZ==13{goto j
}
*_i32(a,uint32(F)+4)=b
goto B
aM:b3= *_i32(a,uint32(X))
if b3!=0{r=q
goto g
}
goto aN
at:aT=0
goto au
av:aU=0
if U^1|base.B2i32(h!=aU)==aU{goto aP
}
aV= *_i32(a,uint32(l0)+68)
b7= *_i32(a,uint32(aV)+32)
*_i32(a,uint32(aV)+32)=b7& -294
if g!=0{goto aQ
}
aR: *_i32(a,uint32(b))=l1
Z= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=Z
if Z!=0{goto aS
}
*_i32(a,uint32(l1)+12)=b
aT: *_i32(a,uint32(l1)+16)=b
f=0
e=1
goto b
aP:Fn14716(m,l0,b)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
f=g
e=0
goto b
aQ:aW=0
y= *_i32(a,uint32(l0)+68)
b8= *_i32(a,uint32(y)+112)
aX= *_i32(a,uint32(y)+116)
aY=b8-aX
if aW<aY{goto aU
}
aV:if 0<aY{f=aW
e=h
goto b
}
goto aR
aU: *_i32(a,uint32(y)+96)=b
b9= *_i32(a,uint32(y)+104)
*_i32(a,uint32(y)+100)=b9+aX<<4
goto aV
aS: *_i32(a,uint32(Z)+8)=b
goto aT
aw:Fn14559(m,l0,l1,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
f=g
e=h
goto b
k:cB= *_i32(a,uint32(c)+44)
if cB!=6{goto l
}
a8= *_i32(a,uint32(c)+28)
if a8==0{goto C
}
a9= *_i32(a,uint32(a8))
if a9!=80{goto aW
}
*_i32(a,uint32(c)+60)=1
*_i32(a,uint32(c)+44)=7
l:if c==0{goto aX
}
bb= *_i32(a,uint32(c)+44)
if bb==5{goto aY
}
aj=base.B2i32(bb==7)
D:if aj==0{k=c
goto d
}
bc= *_i32(a,uint32(c)+28)
if bc==0{goto p
}
cE= *_i32(a,uint32(bc))
if cE!=138{goto p
}
bd= *_i32(a,uint32(l0)+12)
cF=m.G0
cG=m.G4
if cF-cG<65536{goto aZ
}
cH=m.G0
m.G0=cH-32
if bd!=0{goto a0
}
a1:ak=0
E:cK=m.G0
m.G0=cK+32
if ak==0{goto p
}
cL= *_i32(a,uint32(l0)+uint32(_consts[76]))
*_i32(a,uint32(l0)+uint32(_consts[76]))=cL|2
k=c
goto d
ax:aa=0
if b==aa{ab=aa
goto F
}
a1= *_i32(a,uint32(b)+28)
if a1==0{ab=aa
goto F
}
cc= *_i32(a,uint32(a1)+16)
ab=base.B2i32(cc&8!=0)
F:if ab!=0{c=b
goto k
}
ac=0
if b==ac{ad=ac
goto G
}
a2= *_i32(a,uint32(b)+28)
if a2==0{ad=ac
goto G
}
cd= *_i32(a,uint32(a2)+16)
ad=base.B2i32(cd&16!=0)
G:if ad!=0{c=b
goto k
}
goto ay
az:Fn14607(m,l0,l1,b,638,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
a5= *_i32(a,uint32(b)+28)
cg= *_i32(a,uint32(a5)+16)
ae=a5
s=cg
goto aA
aB:ch= *_i32(a,uint32(ae))
if ch!=16{p=b
goto e
}
ci= *_i32(a,uint32(l1)+60)
if ci==0{p=b
goto e
}
cj= *_i32(a,uint32(l1)+20)
if cj!=0{p=b
goto e
}
ck= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=ck
*_i32(a,uint32(b)+20)=0
p=b
goto e
aC:Fn14538(m,l0,l1,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
f=g
e=h
goto b
h: *_i32(a,uint32(l)+20)=1
c=z
goto k
aD:cm= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(cm)+12)=1
a6=Fn14731(m,l0,118)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn14539(m,l0,a6)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
z=a6
goto h
aE:cp= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(cp)+12)=1
cq=Fn14731(m,l0,31)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
z=cq
goto h
aF:cs= *_i32(a,uint32(b)+44)
if cs==6{z=b
goto h
}
ct= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ct)+12)=1
cu=Fn14731(m,l0,107)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
z=cu
goto h
aG:cx= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(cx)+12)=1
cy=Fn14731(m,l0,37)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
z=cy
goto h
C:ah=0
if c==ah{ai=ah
goto H
}
ba= *_i32(a,uint32(c)+28)
if ba==0{ai=ah
goto H
}
cC= *_i32(a,uint32(ba)+16)
ai=base.B2i32(cC&16!=0)
H:if ai==0{goto l
}
Fn14476(m,l0,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto l
aW:if a9!=17{goto C
}
*_i32(a,uint32(c)+44)=5
goto l
aX:aj=0
goto D
aY:aj=1
goto D
p:al=0
if c==al{am=al
goto I
}
bh= *_i32(a,uint32(c)+28)
if bh==0{am=al
goto I
}
cM= *_i32(a,uint32(bh)+16)
am=base.B2i32(cM&16!=0)
I:if am==0{goto a2
}
bi= *_i32(a,uint32(c)+28)
if bi!=0{goto a3
}
a4:bj= -294
a5:bk= *_i32(a,uint32(l0)+68)
cO= *_i32(a,uint32(bk)+32)
*_i32(a,uint32(bk)+32)=cO&(bj|57344)
if g==0{goto a6
}
bl=1
cP= *_i32(a,uint32(c)+60)
if cP!=0{goto a7
}
an=0
A= *_i32(a,uint32(l0)+68)
cQ= *_i32(a,uint32(A)+112)
bm= *_i32(a,uint32(A)+116)
bn=cQ-bm
if an<bn{goto a8
}
a9:if 0<bn{f=an
e=h
goto b
}
i=bl
j=an
q:cS= *_i32(a,uint32(c)+60)
if cS!=0{goto ba
}
bb: *_i32(a,uint32(c))=l1
ao= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c)+4)=ao
if ao!=0{goto bc
}
*_i32(a,uint32(l1)+12)=c
bd: *_i32(a,uint32(l1)+16)=c
H= *_i32(a,uint32(c)+28)
if H==0{goto be
}
ap= *_i32(a,uint32(l0)+68)
bo= *_i32(a,uint32(H)+16)
if bo&1!=0{goto bf
}
if bo&16!=0{goto J
}
*_i32(a,uint32(ap)+16)=0
J:bp= *_i32(a,uint32(H)+20)
if bp==0{goto bg
}
cV= *_i32(a,uint32(c)+44)
if cV==7{goto bh
}
*_i32(a,uint32(ap)+72)=c
m.T0[bp].(func(*base.Module,int32,int32,int32))(m,l0,c,i)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
f=j
e=i
goto b
aZ:base.Wasm_trap_unreachable()
for{}
a0:G=bd
bi:be= *_i32(a,uint32(G)+28)
if be==0{goto bj
}
cI= *_i32(a,uint32(be))
if cI==138{ak=1
goto E
}
bj:bf= *_i32(a,uint32(G)+12)
if bf==0{goto bk
}
cJ=Fn14561(m,bf)
a=m.M
if cJ!=0{ak=1
goto E
}
bk:bg= *_i32(a,uint32(G)+8)
if bg!=0{G=bg
goto bi
}
goto a1
a2:i=0
j=1
goto q
a3:cN= *_i32(a,uint32(bi))
if cN==52{bj= -293
goto a5
}
goto a4
a6:i=1
j=0
goto q
a7:i=bl
j=1
goto q
a8: *_i32(a,uint32(A)+96)=c
cR= *_i32(a,uint32(A)+104)
*_i32(a,uint32(A)+100)=cR+bm<<4
goto a9
ba:Fn14607(m,l0,l1,c,583,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto bb
bc: *_i32(a,uint32(ao)+8)=c
goto bd
be:f=j
e=i
goto b
bf: *_i32(a,uint32(ap)+8)=0
cU= *_i32(a,uint32(H)+20)
if cU!=0{goto J
}
f=j
e=i
goto b
bg:f=j
e=i
goto b
bh:f=j
e=i
goto b
}
func Fn14919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,b6,H,g,c,b7,Y,b8,Z,aA,aB,aa,I,J,b9,K int32
var w,L,aC,aD,aE,ca,cb,aF,ab,aG,cc,aH,aI,ac,aJ,aK int32
var cd,ce,ad,ae,n,aL,aM,aN,aO,aP,aQ,af,cf,cg,N,aR int32
var ch,aS,aT,O,ag,ah,ci,cj,x,aU,aV,ck,cl,aW,ai,aX int32
var cm,aY,aZ,aj,a0,a1,a2,cn,co,cp,y,cq,ak,a3,d,al int32
var a4,a5,e,h,cr,a6,b,i,P,Q,cs,a7,R,am,ct,a8 int32
var cu,a9,cv,ba,cw,bb,cx,bc,cy,bd,be,bf,bg,bh,bi,bj int32
var an,z,bk,bl,bm,ao,S,A,bn,bo,bp,ap,bq,br,T,bs int32
var bt,f,bu,aq,j,B,ar,bv,cz,cA,bw,bx,U,by,as,bz int32
var bA,bB,at,cB,cC,C,bC,V,bD,bE,bF,o,bG,bH,bI,bJ int32
var bK,D,p,cD,cE,bL,au,q,cF,cG,bM,k,W,bN,bO,bP int32
var bQ,bR,r,bS,bT,bU,bV,bW,E,s,cH,cI,bX,av,t,cJ int32
var cK,bY,aw,bZ,u,F,cL,cM,b0,v,ax,cN,cO,b1,l,G int32
var b2,ay,b3 int32
var b4,X,b5 int64
az=0
b6=m.G0
H=b6-256
m.G0=H
g= *_i32(a,uint32(l0)+4)
c=l1-g
b7= *_i32(a,uint32(l0)+184)
Y= *_i32(a,uint32(l0)+16)
b8= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(l0)+8)
aB= *_i32(a,uint32(l0)+196)
b4= *_i64(a,uint32(l0)+80)
aa= *_i32(a,uint32(l0)+36)
I= *_i32(a,uint32(l0)+40)
J= *_i32(a,uint32(l0)+92)
b9= *_i32(a,uint32(l0)+220)
if b9==az{goto m
}
cp= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=c
y=int32(uint32(base.I32_wrap_i64(b4)^cp*-1640531535)>>(uint(24-aa)%32))
n:cq= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cq+y
ak=3
a3=int32(uint32(y)>>(uint(ak)%32))&536870880
d=I+a3
al=int32(*_u8(a,uint32(d)))
a4=J+a3<<2
a5=0
e=16843009
h=y&255*e
cr= *_i32(a,uint32(d)+28)
a6=h^cr
b= -2139062144
i=2113665
P=24
Q=240
cs= *_i32(a,uint32(d)+24)
a7=cs^h
R=28
am=8
ct= *_i32(a,uint32(d)+20)
a8=ct^h
cu= *_i32(a,uint32(d)+16)
a9=cu^h
cv= *_i32(a,uint32(d)+12)
ba=cv^h
cw= *_i32(a,uint32(d)+8)
bb=cw^h
cx= *_i32(a,uint32(d)+4)
bc=cx^h
cy= *_i32(a,uint32(d))
bd=cy^h
be=(((int32(uint32((a6|b-e|a6)&b*i)>>(uint(P)%32))&Q|int32(uint32((a7|b-e|a7)&b*i)>>(uint(R)%32)))<<(uint(am)%32)|int32(uint32((a8|b-e|a8)&b*i)>>(uint(P)%32))&Q|int32(uint32((a9|b-e|a9)&b*i)>>(uint(R)%32)))<<(uint(am)%32)|int32(uint32((ba|b-e|ba)&b*i)>>(uint(P)%32))&Q|int32(uint32((bb|b-e|bb)&b*i)>>(uint(R)%32)))<<(uint(am)%32)|int32(uint32((bc|b-e|bc)&b*i)>>(uint(P)%32))&Q|int32(uint32((bd|b-e|bd)&b*i)>>(uint(R)%32))
if be== -1{A=a5
goto a
}
bf=int32(1)<<(uint(b7)%32)
if uint32(bf)<uint32(c-Y){goto o
}
bg=Y
p:if b8!=0{goto q
}
bh=bg
r:bi=5
if uint32(bi)<=uint32(aB){goto s
}
bj=aB
t:an=int32(1)<<(uint(bj)%32)
z=a5
X=base.I64_extend_i32_u(base.I32_rotr(be^-1,al))
u:bk=(base.I32_wrap_i64(base.I64_ctz(X))+al)&31
if bk!=0{goto v
}
ao=an
S=z
w:b5=(X-1)&X
if b5==0{A=S
goto a
}
if ao!=0{an=ao
z=S
X=b5
goto u
}
A=S
a:bn=31
bo=(al-1)&bn
if bo!=0{goto x
}
bp=bn
y:ap=bp+bo
*_u8(a,uint32(d))=uint8(ap)
*_u8(a,uint32(ap+d))=uint8(y)
bq= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bq+1
*_i32(a,uint32(a4+ap<<2))=bq
if A==0{ay=ak
goto e
}
br=Z+aA
T=g+Z
bs=4
bt=3
f=l1+bs
bu=l2-bt
aq=0
j=ak
z:B= *_i32(a,uint32(H+aq<<2))
if uint32(Z)<=uint32(B){goto A
}
at=B+aA
cB= *_i32(a,uint32(at))
cC= *_i32(a,uint32(l1))
if cB!=cC{G=j
goto b
}
C=at+4
bC=f+(br-C)
if uint32(bC)<uint32(l2){goto B
}
V=l2
C:bD=V-3
if uint32(f)<uint32(bD){goto D
}
D=C
p=f
E:if uint32(V-1)<=uint32(p){au=D
q=p
goto f
}
cD=int32(*_u16(a,uint32(D)))
cE=int32(*_u16(a,uint32(p)))
if cD!=cE{au=D
q=p
goto f
}
bL=2
au=D+bL
q=p+bL
f:if uint32(q)<uint32(V){goto F
}
bM=q
G:k=bM-f
g:if br==k+C{goto H
}
bZ=k
I:l=bZ+4
c:if uint32(l)<=uint32(j){G=j
goto b
}
*_i32(a,uint32(l3))=c+bt-B
if l1+l==l2{ay=l
goto e
}
G=l
b:b2=aq+1
if b2!=A{aq=b2
j=G
goto z
}
ay=G
e:m.G0=H+256
return ay
m:K=l0+44
w= *_i32(a,uint32(l0)+28)
if uint32(c-w)<385{goto J
}
if uint32(w)<=4294967199{goto K
}
ad=I
ae=J
L:n=c-32
aL=8
aM=1
aN=l1+aM
aO=n+g
aP=aN-aO+aM
if uint32(aL)<=uint32(aP){goto M
}
aQ=aP
N:if uint32(aO)<=uint32(aN){goto O
}
af=0
P:if uint32(n+af)<=uint32(n){O=n
ag=ad
ah=ae
goto h
}
cf= *_i32(a,uint32(l0)+36)
cg= *_i32(a,uint32(l0)+80)
N=n
aR=af
Q:ch= *_i32(a,uint32(N+g))
*_i32(a,uint32(K+N&7<<2))=int32(uint32(ch*-1640531535^cg)>>(uint(24-cf)%32))
aS=1
aT=aR-aS
if aT!=0{N=N+aS
aR=aT
goto Q
}
O=n
ag=ad
ah=ae
h:if uint32(O)<uint32(c){goto R
}
S: *_i32(a,uint32(l0)+28)=c
a2=K+c&7<<2
cn= *_i32(a,uint32(a2))
co= *_i32(a,uint32(c+g)+8)
*_i32(a,uint32(a2))=int32(uint32(base.I32_wrap_i64(b4)^co*-1640531535)>>(uint(24-aa)%32))
y=cn
goto n
J:O=w
ag=I
ah=J
goto h
K:L=az
T:aC=w+L
aD=K+aC&7<<2
aE= *_i32(a,uint32(aD))
ca= *_i32(a,uint32(l0)+80)
cb= *_i32(a,uint32(L+(w+g+8)))
*_i32(a,uint32(aD))=int32(uint32(ca^cb*-1640531535)>>(uint(24-aa)%32))
aF=int32(uint32(aE)>>3)&536870880
ab=I+aF
aG=31
cc=int32(*_u8(a,uint32(ab)))
aH=(cc-1)&aG
if aH!=0{goto U
}
aI=aG
V:ac=aI+aH
*_u8(a,uint32(ab))=uint8(ac)
*_u8(a,uint32(ac+ab))=uint8(aE)
aJ=2
*_i32(a,uint32(J+aF<<(uint(aJ)%32)+ac<<(uint(aJ)%32)))=aC
aK=L+1
if aK!=96{L=aK
goto T
}
cd= *_i32(a,uint32(l0)+92)
ce= *_i32(a,uint32(l0)+40)
ad=ce
ae=cd
goto L
U:aI=0
goto V
M:aQ=aL
goto N
O:af=aQ
goto P
R:ci= *_i32(a,uint32(l0)+4)
cj= *_i32(a,uint32(l0)+36)
x=O
W:aU=K+x&7<<2
aV= *_i32(a,uint32(aU))
ck= *_i32(a,uint32(l0)+80)
cl= *_i32(a,uint32(x+(ci+8)))
*_i32(a,uint32(aU))=int32(uint32(ck^cl*-1640531535)>>(uint(24-cj)%32))
aW=int32(uint32(aV)>>3)&536870880
ai=ag+aW
aX=31
cm=int32(*_u8(a,uint32(ai)))
aY=(cm-1)&aX
if aY!=0{goto X
}
aZ=aX
Y:aj=aZ+aY
*_u8(a,uint32(ai))=uint8(aj)
*_u8(a,uint32(ai+aj))=uint8(aV)
a0=2
*_i32(a,uint32(ah+aW<<(uint(a0)%32)+aj<<(uint(a0)%32)))=x
a1=x+1
if uint32(a1)<uint32(c){x=a1
goto W
}
goto S
X:aZ=0
goto Y
o:bg=c-bf
goto p
q:bh=Y
goto r
s:bj=bi
goto t
v:bl= *_i32(a,uint32(a4+bk<<2))
if uint32(bl)<uint32(bh){A=z
goto a
}
*_i32(a,uint32(H+z<<2))=bl
bm=1
ao=an-bm
S=z+bm
goto w
x:bp=0
goto y
i:if uint32(l2-1)<=uint32(u){v=u
ax=F
goto j
}
cL=int32(*_u16(a,uint32(F)))
cM=int32(*_u16(a,uint32(u)))
if cL!=cM{v=u
ax=F
goto j
}
b0=2
v=u+b0
ax=F+b0
j:if uint32(v)<uint32(l2){goto Z
}
b1=v
aa:l=b1-l1
goto c
ab:l=int32(uint32(base.I32_ctz(bw^bx))>>3)
goto c
A:ar=B+g
bv=3
cz= *_i32(a,uint32(ar+j-bv))
cA= *_i32(a,uint32(l1+j-bv))
if cz!=cA{G=j
goto b
}
if uint32(bu)<=uint32(l1){goto ac
}
bw= *_i32(a,uint32(ar))
bx= *_i32(a,uint32(l1))
if bw!=bx{goto ab
}
U=0
ad:by=U+(B+(g+bs))
as=U+f
if uint32(bu)<=uint32(as){u=as
F=by
goto i
}
bz=U+4
bA= *_i32(a,uint32(by))
bB= *_i32(a,uint32(as))
if bA==bB{U=bz
goto ad
}
l=int32(uint32(base.I32_ctz(bB^bA))>>3)+bz
goto c
ac:u=l1
F=ar
goto i
ae:k=int32(uint32(base.I32_ctz(bE^bF))>>3)
goto g
B:V=bC
goto C
D:bE= *_i32(a,uint32(C))
bF= *_i32(a,uint32(f))
if bE!=bF{goto ae
}
b3=8
o=0
af:bG=o+(l1+b3)
if uint32(bD)<=uint32(bG){goto ag
}
bH=o+4
bI= *_i32(a,uint32(o+(at+b3)))
bJ= *_i32(a,uint32(bG))
if bI==bJ{o=bH
goto af
}
k=int32(uint32(base.I32_ctz(bJ^bI))>>3)+bH
goto g
ag:bK=4
D=C+o+bK
p=f+o+bK
goto E
F:cF=int32(*_u8(a,uint32(au)))
cG=int32(*_u8(a,uint32(q)))
bM=q+base.B2i32(cF==cG)
goto G
H:W=f+k
bN=l2-3
if uint32(bN)<=uint32(W){goto ah
}
bO= *_i32(a,uint32(T))
bP= *_i32(a,uint32(W))
if bO!=bP{goto ai
}
bQ=4
bR=f+k
r=0
aj:bS=bR+bQ+r
if uint32(bN)<=uint32(bS){goto ak
}
bT=r+4
bU= *_i32(a,uint32(r+(T+bQ)))
bV= *_i32(a,uint32(bS))
if bU==bV{r=bT
goto aj
}
aw=int32(uint32(base.I32_ctz(bU^bV))>>3)+bT
k:bZ=aw+k
goto I
ai:aw=int32(uint32(base.I32_ctz(bO^bP))>>3)
goto k
d:if uint32(t)<uint32(l2){goto al
}
bY=t
am:aw=bY-W
goto k
l:if uint32(l2-1)<=uint32(s){av=E
t=s
goto d
}
cH=int32(*_u16(a,uint32(E)))
cI=int32(*_u16(a,uint32(s)))
if cH!=cI{av=E
t=s
goto d
}
bX=2
av=E+bX
t=s+bX
goto d
ah:E=T
s=W
goto l
ak:bW=4
E=T+r+bW
s=bR+r+bW
goto l
al:cJ=int32(*_u8(a,uint32(av)))
cK=int32(*_u8(a,uint32(t)))
bY=t+base.B2i32(cJ==cK)
goto am
Z:cN=int32(*_u8(a,uint32(ax)))
cO=int32(*_u8(a,uint32(v)))
b1=v+base.B2i32(cN==cO)
goto aa
}
func Fn15523(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,dm,b,dn,do,bI,dp,f,dq,dr,ds,dt,bJ,du,dv,dw int32
var Z,dx,aa,ab,B,bK,C,dy,ac,dz,dA,bL,dB,dC,dD,dE int32
var p,aO,bM,D,aP,bN,E,dF,ad,dG,dH,bO,dI,dJ,dK,dL int32
var F,G,bP,q,dM,ae,dN,dO,bQ,dP,dQ,dR,dS,H,aQ,bR int32
var I,bS,r,dT,af,dU,dV,bT,dW,dX,dY,dZ,ag,h,d0,d1 int32
var d2,ah,ai,aj,J,bU,K,d3,ak,d4,d5,bV,d6,d7,d8,d9 int32
var s,bW,L,aR,bX,bY,N,ea,al,eb,ec,bZ,ed,ee,ef,eg int32
var O,P,b0,t,eh,am,ei,ej,b1,ek,el,em,en,Q,b2,R int32
var b3,u,b4,eo,an,ep,eq,b5,er,es,et,eu,ao,aS,ap,aT int32
var aq,ev,ew,ar,ex,ey,d,ez,eA,v,w,aU,aV,b6,b7,as int32
var eB,aW,at,eC,b8,eD,x,S,eE,b9,ca,aX,aY,cb,au,cc int32
var cd,aZ,ce,eF,av,eG,cf,eH,c,T,aw,a0,ax,eI,eJ,ay int32
var eK,eL,az,eM,a1,a2,a3,cg,eN,ch,U,aA,aB,a4,ci,eO int32
var eP,aC,eQ,eR,y,cj,ck,cl,z,k,cm,cn,co,cp,cq,cr int32
var a5,cs,ct,a6,cu,cv,a7,cw,cx,cy,cz,a8,a9,ba,bb,cA int32
var cB,bc,cC,cD,cE,i,cF,bd,cG,eS,eT,eU,eV,eW,eX,cH int32
var be,bf,cI,eY,l,cJ,A,n,cK,cL,cM,cN,cO,cP,bg,cQ int32
var cR,bh,cS,cT,bi,cU,cV,cW,cX,bj,bk,bl,bm,cY,cZ,bn int32
var c0,c1,c2,j,c3,bo,c4,eZ,e0,e1,e2,e3,e4,c5,bp,bq int32
var c6,e5,o,aD,br,c7,e6,e7,aE,e8,e9,aF,bs,bt,bu,bv int32
var c8,fa,c9,V,da,aG,bw,db,fb,fc,aH,fd,fe,bx,ff,by int32
var dc,dd,bz,bA,bB,bC,de,fg,df,W,aI,bD,dg,fh,fi,aJ int32
var fj,fk,X,fl,bE,bF,bG,dh,fm,di,Y,aK,aL,bH,dj,fn int32
var fo,aM,fp,fq,aN,dk,dl,fr,fs,ft,e int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=ev,ex,eI,eK,eO,eQ,e6,e8,fb,fd,fh,fj,fn,fp
g=0
dm=m.G0
b=dm-288
m.G0=b
if l1==g{e=g
goto c
}
dn= *_i32(a,uint32(l1)+44)
if dn==0{goto P
}
if l2==0{e=g
goto c
}
Q:if l4==0{e=g
goto c
}
bI= *_i32(a,uint32(l2)+8)
if bI==0{e=g
goto c
}
dp= *_i32(a,uint32(l4)+8)
if dp==0{e=g
goto c
}
if l3!=0{goto R
}
S:ah= *_i32(a,uint32(l2)+8)
ai= *_i32(a,uint32(l1)+44)
aj= *_i32(a,uint32(l4)+12)
if aj!=0{goto T
}
if ai==0{goto D
}
P= *_i32(a,uint32(ai)+44)
if P==0{goto D
}
b0=8565601
t=0
eh=m.G0
am=eh-16
m.G0=am
if P==t{Q=t
goto r
}
ei= *_i32(a,uint32(P)+4)
if ei==0{Q=t
goto r
}
ej= *_i32(a,uint32(P)+16)
b1=0
ek=Fn15169(m,ej,b0,t,ah,b1)
a=m.M
el=Fn15170(m,P,b0,t,ah,ek,am+12)
a=m.M
em= *_i32(a,uint32(am)+12)
if em==b1{Q=t
goto r
}
en= *_i32(a,uint32(el)+16)
Q=en
r:m.G0=am+16
if Q!=0{d=Q
goto g
}
D:b2= *_i32(a,uint32(l1)+48)
if b2==0{goto h
}
R= *_i32(a,uint32(b2)+44)
if R==0{goto h
}
b3=8565601
u=0
b4= *_i32(a,uint32(l2)+8)
eo=m.G0
an=eo-16
m.G0=an
if R==u{ao=u
goto s
}
ep= *_i32(a,uint32(R)+4)
if ep==0{ao=u
goto s
}
eq= *_i32(a,uint32(R)+16)
b5=0
er=Fn15169(m,eq,b3,u,b4,b5)
a=m.M
es=Fn15170(m,R,b3,u,b4,er,an+12)
a=m.M
et= *_i32(a,uint32(an)+12)
if et==b5{ao=u
goto s
}
eu= *_i32(a,uint32(es)+16)
ao=eu
s:m.G0=an+16
aS=ao
U:if aS!=0{d=aS
goto g
}
h:ap= *_i32(a,uint32(l2)+8)
aT= *_i32(a,uint32(l4)+12)
if aT!=0{goto V
}
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=ap
ar=0
ex=Fn15486(m,l0,l2,533,2,ap,ar,ar,ar,9735106,b)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
e=ar
c:m.G0=b+288
return e
P:if l2==0{e=g
goto c
}
do= *_i32(a,uint32(l1)+48)
if do!=0{goto Q
}
e=g
goto c
g:ez= *_i32(a,uint32(d)+40)
if l1!=0{goto W
}
v=0
X:switch ez-2{case 0,1,3,8:goto Y
case 2,4:goto Z
case 5:goto aa
case 6,7:goto ab
default:c=1
}
b:T=c
i:if T!=0{az=1
goto E
}
aw= *_i32(a,uint32(l2)+8)
a0= *_i32(a,uint32(l4)+12)
if a0!=0{goto ac
}
*_i64(a,uint32(b)+196)=0
*_i32(a,uint32(b)+192)=aw
ay=0
eK=Fn15486(m,l0,l2,516,2,aw,ay,ay,ay,9764160,b+192)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
az=ay
E:eM= *_i32(a,uint32(d)+44)
if eM!=4{y=az
goto t
}
a1= *_i32(a,uint32(d)+48)
if l5==a1{goto ad
}
if l5==0{goto ae
}
if a1==0{goto af
}
a2=l5
a3=a1
ag:cg=int32(*_u8(a,uint32(a2)))
eN=int32(*_u8(a,uint32(a3)))
if cg!=eN{goto ah
}
ch=1
if cg!=0{a2=a2+ch
a3=a3+ch
goto ag
}
U=1
j:if U!=0{y=az
goto t
}
aA= *_i32(a,uint32(d)+48)
aB= *_i32(a,uint32(l2)+8)
a4= *_i32(a,uint32(l4)+12)
if a4!=0{goto ai
}
aC=0
*_i32(a,uint32(b)+168)=aC
*_i32(a,uint32(b)+164)=aA
*_i32(a,uint32(b)+160)=aB
eQ=Fn15486(m,l0,l2,500,2,aB,aA,aC,aC,9829118,b+160)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
y=aC
t:cj= *_i32(a,uint32(d)+40)
if cj==10{goto aj
}
by=y
dc=cj
ak:if dc!=9{X=by
goto u
}
dd=d+52
al:bz= *_i32(a,uint32(dd))
if bz!=0{goto am
}
aI= *_i32(a,uint32(l2)+8)
bD= *_i32(a,uint32(l4)+12)
if bD!=0{goto an
}
aJ=0
*_i32(a,uint32(b)+72)=aJ
*_i32(a,uint32(b)+68)=aI
*_i32(a,uint32(b)+64)=l5
fj=Fn15486(m,l0,l2,502,2,l5,aI,aJ,aJ,9728270,b- -64)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
X=aJ
u:fl= *_i32(a,uint32(d)+44)
if fl!=4{aN=X
goto v
}
bE= *_i32(a,uint32(d)+48)
if bE==l5{goto ao
}
if bE==0{goto ap
}
if l5==0{goto aq
}
bF=bE
bG=l5
ar:dh=int32(*_u8(a,uint32(bF)))
fm=int32(*_u8(a,uint32(bG)))
if dh!=fm{goto as
}
di=1
if dh!=0{bF=bF+di
bG=bG+di
goto ar
}
Y=1
k:if Y!=0{aN=X
goto v
}
aK= *_i32(a,uint32(d)+48)
aL= *_i32(a,uint32(l2)+8)
bH= *_i32(a,uint32(l4)+12)
if bH!=0{goto at
}
aM=0
*_i32(a,uint32(b)+40)=aM
*_i32(a,uint32(b)+36)=aK
*_i32(a,uint32(b)+32)=aL
fp=Fn15486(m,l0,l2,508,2,aL,aK,aM,aM,9829738,b+32)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
aN=aM
v:dk= *_i32(a,uint32(l4)+12)
if dk!=0{goto au
}
dl=8565601
av:fr= *_i32(a,uint32(d)+40)
fs=Fn15522(m,l0,l1,dl,fr,l5)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
e=fs&aN
goto c
R:f=Fn15346(m,bI,l3,b+224,50)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if f==0{goto aw
}
aa= *_i32(a,uint32(l1)+44)
ab= *_i32(a,uint32(l4)+12)
if ab!=0{goto ax
}
if aa==0{goto F
}
G= *_i32(a,uint32(aa)+44)
if G==0{goto F
}
bP=8565601
q=0
dM=m.G0
ae=dM-16
m.G0=ae
if G==q{H=q
goto w
}
dN= *_i32(a,uint32(G)+4)
if dN==0{H=q
goto w
}
dO= *_i32(a,uint32(G)+16)
bQ=0
dP=Fn15169(m,dO,bP,q,f,bQ)
a=m.M
dQ=Fn15170(m,G,bP,q,f,dP,ae+12)
a=m.M
dR= *_i32(a,uint32(ae)+12)
if dR==bQ{H=q
goto w
}
dS= *_i32(a,uint32(dQ)+16)
H=dS
w:m.G0=ae+16
if H!=0{h=H
goto d
}
F:aQ=0
bR= *_i32(a,uint32(l1)+48)
if bR==aQ{h=aQ
goto d
}
I= *_i32(a,uint32(bR)+44)
if I==0{h=aQ
goto d
}
bS=8565601
r=0
dT=m.G0
af=dT-16
m.G0=af
if I==r{ag=r
goto x
}
dU= *_i32(a,uint32(I)+4)
if dU==0{ag=r
goto x
}
dV= *_i32(a,uint32(I)+16)
bT=0
dW=Fn15169(m,dV,bS,r,f,bT)
a=m.M
dX=Fn15170(m,I,bS,r,f,dW,af+12)
a=m.M
dY= *_i32(a,uint32(af)+12)
if dY==bT{ag=r
goto x
}
dZ= *_i32(a,uint32(dX)+16)
ag=dZ
x:m.G0=af+16
h=ag
d:if f==b+224{goto G
}
d0= *_i32(a,uint32(l2)+8)
if f==d0{goto G
}
d1= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[d1].(func(*base.Module,int32))(m,f)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
G:if h!=0{d=h
goto g
}
goto S
a:return 0
aw:if l0!=0{goto ay
}
Z=0
Fn15147(m,Z,Z,Z,23,Z)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
e=g
goto c
ay:dr=int32(*_u8(a,uint32(l0)+28))
if dr&2!=0{goto az
}
bJ=0
du= *_i32(a,uint32(l0)+4)
dv= *_i32(a,uint32(l0))
Fn15147(m,bJ,du,dv,23,bJ)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
e=g
goto c
az:ds= *_i32(a,uint32(l0))
Fn15273(m,ds)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
e=g
goto c
ax:if aa==0{goto H
}
B= *_i32(a,uint32(aa)+44)
if B==0{goto H
}
bK=8565601
C=0
dy=m.G0
ac=dy-16
m.G0=ac
if B==C{p=C
goto l
}
if ab==0{p=C
goto l
}
dz= *_i32(a,uint32(B)+4)
if dz==0{p=C
goto l
}
dA= *_i32(a,uint32(B)+16)
bL=0
dB=Fn15169(m,dA,ab,bK,f,bL)
a=m.M
dC=Fn15170(m,B,ab,bK,f,dB,ac+12)
a=m.M
dD= *_i32(a,uint32(ac)+12)
if dD==bL{p=C
goto l
}
dE= *_i32(a,uint32(dC)+16)
p=dE
l:m.G0=ac+16
if p!=0{h=p
goto d
}
H:aO=0
bM= *_i32(a,uint32(l1)+48)
if bM==aO{h=aO
goto d
}
D= *_i32(a,uint32(bM)+44)
if D==0{h=aO
goto d
}
aP= *_i32(a,uint32(l4)+12)
bN=8565601
E=0
dF=m.G0
ad=dF-16
m.G0=ad
if D==E{F=E
goto m
}
if aP==0{F=E
goto m
}
dG= *_i32(a,uint32(D)+4)
if dG==0{F=E
goto m
}
dH= *_i32(a,uint32(D)+16)
bO=0
dI=Fn15169(m,dH,aP,bN,f,bO)
a=m.M
dJ=Fn15170(m,D,aP,bN,f,dI,ad+12)
a=m.M
dK= *_i32(a,uint32(ad)+12)
if dK==bO{F=E
goto m
}
dL= *_i32(a,uint32(dJ)+16)
F=dL
m:m.G0=ad+16
h=F
goto d
T:if ai==0{goto I
}
J= *_i32(a,uint32(ai)+44)
if J==0{goto I
}
bU=8565601
K=0
d3=m.G0
ak=d3-16
m.G0=ak
if J==K{s=K
goto n
}
if aj==0{s=K
goto n
}
d4= *_i32(a,uint32(J)+4)
if d4==0{s=K
goto n
}
d5= *_i32(a,uint32(J)+16)
bV=0
d6=Fn15169(m,d5,aj,bU,ah,bV)
a=m.M
d7=Fn15170(m,J,aj,bU,ah,d6,ak+12)
a=m.M
d8= *_i32(a,uint32(ak)+12)
if d8==bV{s=K
goto n
}
d9= *_i32(a,uint32(d7)+16)
s=d9
n:m.G0=ak+16
if s!=0{d=s
goto g
}
I:bW= *_i32(a,uint32(l1)+48)
if bW==0{goto h
}
L= *_i32(a,uint32(bW)+44)
if L==0{goto h
}
aR= *_i32(a,uint32(l4)+12)
bX=8565601
bY= *_i32(a,uint32(l2)+8)
N=0
ea=m.G0
al=ea-16
m.G0=al
if L==N{O=N
goto o
}
if aR==0{O=N
goto o
}
eb= *_i32(a,uint32(L)+4)
if eb==0{O=N
goto o
}
ec= *_i32(a,uint32(L)+16)
bZ=0
ed=Fn15169(m,ec,aR,bX,bY,bZ)
a=m.M
ee=Fn15170(m,L,aR,bX,bY,ed,al+12)
a=m.M
ef= *_i32(a,uint32(al)+12)
if ef==bZ{O=N
goto o
}
eg= *_i32(a,uint32(ee)+16)
O=eg
o:m.G0=al+16
aS=O
goto U
V:aq=0
*_i32(a,uint32(b)+24)=aq
*_i32(a,uint32(b)+20)=ap
*_i32(a,uint32(b)+16)=aT
ev=Fn15486(m,l0,l2,533,2,aT,ap,aq,aq,9735156,b+16)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
e=aq
goto c
W:eA= *_i32(a,uint32(l1)+92)
v=eA&4
goto X
aA:T=base.B2i32(cb==0)
goto i
aa:av=0
if l5==av{c=av
goto b
}
eG=int32(*_u8(a,uint32(l5)))
if eG==0{c=av
goto b
}
cf=Fn15204(m,l5,-1,v|2)
a=m.M
if cf==0{c=av
goto b
}
eH=int32(*_u8(a,uint32(cf)))
T=base.B2i32(eH==0)
goto i
ab:x=0
if l5==x{c=x
goto b
}
S=l5
aB:eE=int32(*_u8(a,uint32(S)))
b9=eE-9
if 23<uint32(b9){goto J
}
if int32(1)<<(uint(b9)%32)&8388627==0{goto J
}
S=S+1
goto aB
Y:at=0
if l5==at{c=at
goto b
}
eC=int32(*_u8(a,uint32(l5)))
if eC==0{c=at
goto b
}
b8=Fn15204(m,l5,-1,v)
a=m.M
if b8==0{c=at
goto b
}
eD=int32(*_u8(a,uint32(b8)))
T=base.B2i32(eD==0)
goto i
Z:w=0
if l5==w{c=w
goto b
}
aU=Fn15204(m,l5,-1,v)
a=m.M
if aU==0{c=w
goto b
}
if aU==l5{c=w
goto b
}
aV=aU
aC:b6=int32(*_u8(a,uint32(aV)))
if b6!=32{T=base.B2i32(b6==0)
goto i
}
b7=aV
aD:as=b7+1
eB=int32(*_u8(a,uint32(as)))
if eB==32{b7=as
goto aD
}
aW=Fn15204(m,as,-1,v)
a=m.M
if aW==0{c=w
goto b
}
if aW!=as{aV=aW
goto aC
}
c=w
goto b
aE:ca=v|2
aX=Fn15204(m,S,-1,ca)
a=m.M
if aX==0{c=x
goto b
}
if S==aX{c=x
goto b
}
aY=aX
aF:cb=int32(*_u8(a,uint32(aY)))
if cb!=32{goto aA
}
au=aY
cc=32
aG:cd=cc&255
if cd!=32{goto aH
}
ce=au+1
eF=int32(*_u8(a,uint32(ce)))
au=ce
cc=eF
goto aG
J:goto aE
aH:if cd==0{c=1
goto b
}
aZ=Fn15204(m,au,-1,ca)
a=m.M
if aZ==0{c=x
goto b
}
if au!=aZ{aY=aZ
goto aF
}
c=x
goto b
ac:ax=0
*_i32(a,uint32(b)+216)=ax
*_i32(a,uint32(b)+212)=aw
*_i32(a,uint32(b)+208)=a0
eI=Fn15486(m,l0,l2,516,2,a0,aw,ax,ax,9764216,b+208)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
az=ax
goto E
ad:U=1
goto j
ae:U=0
goto j
af:U=0
goto j
ah:U=0
goto j
ai: *_i32(a,uint32(b)+184)=aA
*_i32(a,uint32(b)+180)=aB
*_i32(a,uint32(b)+176)=a4
ci=0
eO=Fn15486(m,l0,l2,500,2,a4,aB,aA,ci,9829182,b+176)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
y=ci
goto t
aj:ck= *_i32(a,uint32(d)+52)
cl= *_i32(a,uint32(l1)+44)
if cl==0{goto K
}
z= *_i32(a,uint32(cl)+36)
if z==0{goto K
}
k=0
if z==k{l=k
goto e
}
if l5==0{l=k
goto e
}
cm= *_i32(a,uint32(z)+4)
if cm==0{l=k
goto e
}
cn= *_i32(a,uint32(z)+16)
co=base.I32_rotl(cn,int32(15))
cp=cn^15104
cq=int32(*_u8(a,uint32(l5)))
if cq!=0{goto aI
}
a7=cp
cw=co
aJ:cx= *_i32(a,uint32(z))
cy=a7*81
cz=7
a8=5
a9=base.I32_rotl(cy+base.I32_rotl(cw+a7*9,cz)*a8,cz)*a8
ba=a9^cy+base.I32_rotl(a9,int32(14))
bb=ba^a9+base.I32_rotl(ba,int32(26))
cA=bb^ba+base.I32_rotl(bb,a8)
cB=cA^bb+base.I32_rotl(cA,int32(24))
bc=cm-1
cC=cB&bc
cD=cx+cC*20
cE= *_i32(a,uint32(cD))
if cE==0{l=k
goto e
}
i=cD
cF=cE
bd=0
aK:if cF!=cB|-2147483648{goto y
}
cG= *_i32(a,uint32(i)+4)
eS= *_i32(a,uint32(z)+12)
if eS==0{goto z
}
if l5!=cG{goto z
}
eT= *_i32(a,uint32(i)+8)
if eT!=0{goto z
}
eU= *_i32(a,uint32(i)+12)
if eU==0{goto L
}
z:eV=Fn37990(m,cG,l5)
a=m.M
if eV!=0{goto y
}
eW= *_i32(a,uint32(i)+8)
if eW!=0{goto y
}
eX= *_i32(a,uint32(i)+12)
if eX==0{goto L
}
y:cH=bd+(cC+1)
if cH&bc!=0{goto aL
}
be=cx
aM:bf= *_i32(a,uint32(be))
if bf==0{l=k
goto e
}
cI=bd+1
if uint32(cI)<=uint32((cH-bf)&bc){i=be
cF=bf
bd=cI
goto aK
}
l=k
e:if l!=0{aF=y
goto A
}
K:cJ= *_i32(a,uint32(l1)+48)
if cJ==0{goto M
}
A= *_i32(a,uint32(cJ)+36)
if A==0{goto M
}
n=0
if A==n{o=n
goto f
}
if l5==0{o=n
goto f
}
cK= *_i32(a,uint32(A)+4)
if cK==0{o=n
goto f
}
cL= *_i32(a,uint32(A)+16)
cM=base.I32_rotl(cL,int32(15))
cN=cL^15104
cO=int32(*_u8(a,uint32(l5)))
if cO!=0{goto aN
}
bi=cN
cU=cM
aO:cV= *_i32(a,uint32(A))
cW=bi*81
cX=7
bj=5
bk=base.I32_rotl(cW+base.I32_rotl(cU+bi*9,cX)*bj,cX)*bj
bl=bk^cW+base.I32_rotl(bk,int32(14))
bm=bl^bk+base.I32_rotl(bl,int32(26))
cY=bm^bl+base.I32_rotl(bm,bj)
cZ=cY^bm+base.I32_rotl(cY,int32(24))
bn=cK-1
c0=cZ&bn
c1=cV+c0*20
c2= *_i32(a,uint32(c1))
if c2==0{o=n
goto f
}
j=c1
c3=c2
bo=0
aP:if c3!=cZ|-2147483648{goto B
}
c4= *_i32(a,uint32(j)+4)
eZ= *_i32(a,uint32(A)+12)
if eZ==0{goto C
}
if l5!=c4{goto C
}
e0= *_i32(a,uint32(j)+8)
if e0!=0{goto C
}
e1= *_i32(a,uint32(j)+12)
if e1==0{goto N
}
C:e2=Fn37990(m,c4,l5)
a=m.M
if e2!=0{goto B
}
e3= *_i32(a,uint32(j)+8)
if e3!=0{goto B
}
e4= *_i32(a,uint32(j)+12)
if e4==0{goto N
}
B:c5=bo+(c0+1)
if c5&bn!=0{goto aQ
}
bp=cV
aR:bq= *_i32(a,uint32(bp))
if bq==0{o=n
goto f
}
c6=bo+1
if uint32(c6)<=uint32((c5-bq)&bn){j=bp
c3=bq
bo=c6
goto aP
}
o=n
f:if o!=0{aF=y
goto A
}
M:aD= *_i32(a,uint32(l2)+8)
br= *_i32(a,uint32(l4)+12)
if br!=0{goto aS
}
aE=0
*_i32(a,uint32(b)+136)=aE
*_i32(a,uint32(b)+132)=aD
*_i32(a,uint32(b)+128)=l5
e8=Fn15486(m,l0,l2,537,2,l5,aD,aE,aE,9744805,b+128)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
aF=aE
A:if ck!=0{goto aT
}
aU:aG= *_i32(a,uint32(l2)+8)
bw= *_i32(a,uint32(l4)+12)
if bw!=0{goto aV
}
aH=0
*_i32(a,uint32(b)+104)=aH
*_i32(a,uint32(b)+100)=aG
*_i32(a,uint32(b)+96)=l5
fd=Fn15486(m,l0,l2,527,2,l5,aG,aH,aH,9730580,b+96)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
bx=aH
O:ff= *_i32(a,uint32(d)+40)
by=bx
dc=ff
goto ak
aI:cr=cq
a5=l5+1
cs=cp
ct=co
aW:a6=(cs+cr&255)*9
cu=base.I32_rotl(a6+ct,int32(7))*5
cv=int32(*_u8(a,uint32(a5)))
if cv!=0{cr=cv
a5=a5+1
cs=a6
ct=cu
goto aW
}
a7=a6
cw=cu
goto aJ
aX:eY= *_i32(a,uint32(i)+16)
l=eY
goto e
L:goto aX
aL:be=i+20
goto aM
aN:cP=cO
bg=l5+1
cQ=cN
cR=cM
aY:bh=(cQ+cP&255)*9
cS=base.I32_rotl(bh+cR,int32(7))*5
cT=int32(*_u8(a,uint32(bg)))
if cT!=0{cP=cT
bg=bg+1
cQ=bh
cR=cS
goto aY
}
bi=bh
cU=cS
goto aO
aZ:e5= *_i32(a,uint32(j)+16)
o=e5
goto f
N:goto aZ
aQ:bp=j+20
goto aR
aS: *_i32(a,uint32(b)+152)=aD
*_i32(a,uint32(b)+148)=br
*_i32(a,uint32(b)+144)=l5
c7=0
e6=Fn15486(m,l0,l2,537,2,l5,br,aD,c7,9744870,b+144)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
aF=c7
goto A
aT:bs=ck
a0:bt= *_i32(a,uint32(bs)+4)
if bt==l5{goto a1
}
if bt==0{goto a2
}
if l5==0{goto a3
}
bu=bt
bv=l5
a4:c8=int32(*_u8(a,uint32(bu)))
fa=int32(*_u8(a,uint32(bv)))
if c8!=fa{goto a5
}
c9=1
if c8!=0{bu=bu+c9
bv=bv+c9
goto a4
}
V=1
p:if V!=0{bx=aF
goto O
}
da= *_i32(a,uint32(bs))
if da!=0{bs=da
goto a0
}
goto aU
a1:V=1
goto p
a2:V=0
goto p
a3:V=0
goto p
a5:V=0
goto p
aV: *_i32(a,uint32(b)+120)=aG
*_i32(a,uint32(b)+116)=bw
*_i32(a,uint32(b)+112)=l5
db=0
fb=Fn15486(m,l0,l2,527,2,l5,bw,aG,db,9730656,b+112)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
bx=db
goto O
am:bA= *_i32(a,uint32(bz)+4)
if bA==l5{goto a6
}
if bA==0{goto a7
}
if l5==0{goto a8
}
bB=bA
bC=l5
a9:de=int32(*_u8(a,uint32(bB)))
fg=int32(*_u8(a,uint32(bC)))
if de!=fg{goto ba
}
df=1
if de!=0{bB=bB+df
bC=bC+df
goto a9
}
W=1
q:if W==0{dd=bz
goto al
}
X=by
goto u
a6:W=1
goto q
a7:W=0
goto q
a8:W=0
goto q
ba:W=0
goto q
an: *_i32(a,uint32(b)+88)=aI
*_i32(a,uint32(b)+84)=bD
*_i32(a,uint32(b)+80)=l5
dg=0
fh=Fn15486(m,l0,l2,502,2,l5,bD,aI,dg,9728340,b+80)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
X=dg
goto u
ao:Y=1
goto k
ap:Y=0
goto k
aq:Y=0
goto k
as:Y=0
goto k
at: *_i32(a,uint32(b)+56)=aK
*_i32(a,uint32(b)+52)=aL
*_i32(a,uint32(b)+48)=bH
dj=0
fn=Fn15486(m,l0,l2,508,2,bH,aL,aK,dj,9829784,b+48)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
aN=dj
goto v
au:dl=dk
goto av
}
func Fn16119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b4,b,b5,b6,b7,b8,b9,ca,aH,cb,cc,I,Y,Z,aI int32
var cd,aJ,y,aK,aL,aM,aN,aO,aP,aQ,aR,aS,ce,aa,cf,cg int32
var ch,aT,ci,cj,J,ck,c,aU,ab,ac,aV,cl,ad,aW,cm,aX int32
var aY,cn,aZ,co,a0,cp,g,t,ae,u,af,ag,ah,cq,a1,a2 int32
var a3,a4,ai,aj,ak,al,am,cr,a5,a6,a7,a8,an,cs,ct,cu int32
var cv,ao,ap,aq,ar,a9,cw,ba,z,bb,cx,bc,as,bd,be,cy int32
var bf,cz,A,o,K,cA,bg,cB,L,at,bh,au,bi,N,cC,bj int32
var O,av,j,bk,k,cD,bl,cE,bm,bn,cF,bo,cG,bp,bq,br int32
var bs,bt,B,C,cH,v,cI,bu,P,bv,cJ,cK,bw,bx,aw,by int32
var Q,bz,bA,bB,w,cL,cM,cN,R,ax,bC,cO,cP,cQ,bD,bE int32
var cR,bF,bG,d,e,f,cS,bH,cT,bI,D,S,E,bJ,F,G int32
var bK,bL,bM,bN,cU,ay,az,bO,cV,cW,cX,bP,x,T,U,p int32
var cY,bQ,cZ,c0,bR,l,V,H,bS,aA,bT,bU,bV,bW,aB,c1 int32
var W,X,c2,bX,c3,c4,bY,bZ,c5,c6,c7,b0,aC,c8,c9,da int32
var db,dc,b1,q,dd,aD,n,de,b2,h,df,s,dg,dh,di,dj int32
var dk,dl,dm,aE,aF,dn,r,do,dp,dq,dr,ds,dt,b3 int32
var aG int64
_,_=cF,c6
i=0
b4=m.G0
b=b4-32
m.G0=b
*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+24)=i
b5= *_i32(a,uint32(l1)+4)
if b5==1{goto v
}
b3=b
w:m.G0=b3+32
return
v:b6= *_i32(a,uint32(l1)+32)
b7=Fn15425(m,b6,l1,b+28)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7<0{goto x
}
y:I= *_i32(a,uint32(b)+28)
if I==0{aD=l2
n=b
goto j
}
if I==l3{goto z
}
if I==0{goto A
}
if l3==0{goto B
}
Y=I
Z=l3
C:aI=int32(*_u8(a,uint32(Y)))
cd=int32(*_u8(a,uint32(Z)))
if aI!=cd{goto D
}
aJ=1
if aI!=0{Y=Y+aJ
Z=Z+aJ
goto C
}
y=1
e:if y!=0{aD=l2
n=b
goto j
}
aK= *_i32(a,uint32(b)+28)
if aK==0{goto E
}
aL=Fn37997(m,aK)
a=m.M
aM=0
if aM<aL{goto F
}
aN=aM
G:aO=aN
H:if aO<=2000{goto I
}
J:ce= *_i32(a,uint32(b)+28)
aa=Fn15578(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(b)+24)=aa
if aa!=0{bR=l0
l=l2
V=aa
H=b
goto n
}
*_i64(a,uint32(l0)+44)=8589934593
cg= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=cg+1
ch= *_i32(a,uint32(l0)+76)
aT=0
ci= *_i32(a,uint32(l0)+80)
Fn15147(m,ch,aT,ci,11,aT)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
r=b
d:do= *_i32(a,uint32(r)+28)
dp= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[dp].(func(*base.Module,int32))(m,do)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(r)+24)
ds= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[ds].(func(*base.Module,int32))(m,dr)
a=m.M
dt=m.ExcPending
if dt==0{b3=r
goto w
}
a:return
x: *_i64(a,uint32(l0)+44)=8589934593
b9= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=b9+1
ca= *_i32(a,uint32(l0)+76)
aH=0
cb= *_i32(a,uint32(l0)+80)
Fn15147(m,ca,aH,cb,11,aH)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto y
j:aG=0
*_i64(a,uint32(n)+8)=aG
*_i64(a,uint32(n)+16)=aG
*_i64(a,uint32(n))=aG
*_i32(a,uint32(n)+8)=8994066
if n!=0{goto K
}
b2=0
L:h=Fn15396(m,aD,8908005,b2,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if h!=0{goto M
}
N:r=n
goto d
z:y=1
goto e
A:y=0
goto e
B:y=0
goto e
D:y=0
goto e
n:if V==0{goto o
}
bS=int32(*_u8(a,uint32(V)))
if bS==0{goto o
}
aA=V
bT=bS
O:if 47==bT{goto P
}
bU=aA+1
bV=int32(*_u8(a,uint32(bU)))
if bV!=0{aA=bU
bT=bV
goto O
}
o:bW=0
Q:if bW==0{aD=l
n=H
goto j
}
aB= *_i32(a,uint32(H)+24)
c1=m.G0
W=c1-16
m.G0=W
if l==0{goto R
}
X= -1
c2= *_i32(a,uint32(l)+4)
switch c2-1{case 0,1:goto S
default:q=X
case 8,12:goto T
}
c:m.G0=W+16
if 0<=q{r=H
goto d
}
Fn16117(m,bR)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
r=H
goto d
U:J= *_i32(a,uint32(b)+28)
ck=m.G0
c=ck-16
m.G0=c
aU=0
*_i32(a,uint32(c)+8)=aU
ab=1
ac=b+24
if ac==aU{x=l0
T=l2
U=ab
p=b
goto f
}
aV=0
*_i32(a,uint32(ac))=aV
if J==aV{x=l0
T=l2
U=ab
p=b
goto f
}
cl=int32(*_u8(a,uint32(J)))
if cl==0{x=l0
T=l2
U=ab
p=b
goto f
}
ad= -1
aW=Fn15469(m,J,c+12,c+4)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aW<0{F=ad
G=i
goto g
}
if aW!=0{goto V
}
if l3==0{goto p
}
co=int32(*_u8(a,uint32(l3)))
if co==0{goto p
}
a0=Fn15469(m,l3,c+8,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if a0<0{F=ad
G=i
goto g
}
g=0
if a0!=0{d=g
e=i
f=g
goto b
}
t= *_i32(a,uint32(c)+8)
ae= *_i32(a,uint32(t))
u= *_i32(a,uint32(c)+12)
af= *_i32(a,uint32(u))
if ae!=af{goto W
}
X:a4=0
Y:ai=a4
q:if ai!=0{d=g
e=i
f=g
goto b
}
aj= *_i32(a,uint32(t)+12)
ak= *_i32(a,uint32(u)+12)
if aj!=ak{goto Z
}
aa:a8=0
ab:an=a8
r:if an!=0{d=g
e=i
f=g
goto b
}
cs= *_i32(a,uint32(t)+20)
ct= *_i32(a,uint32(u)+20)
if cs!=ct{d=g
e=i
f=g
goto b
}
cu= *_i32(a,uint32(c))
cv= *_i32(a,uint32(c)+4)
if cu!=cv{d=g
e=i
f=g
goto b
}
ao= *_i32(a,uint32(t)+24)
ap= *_i32(a,uint32(u)+24)
if ao==ap{goto ac
}
if ao==0{goto ad
}
if ap==0{goto ae
}
aq=ao
ar=ap
af:a9=int32(*_u8(a,uint32(aq)))
cw=int32(*_u8(a,uint32(ar)))
if a9!=cw{goto ag
}
ba=1
if a9!=0{aq=aq+ba
ar=ar+ba
goto af
}
z=1
h:if z!=0{goto ah
}
as= *_i32(a,uint32(u)+24)
bd= *_i32(a,uint32(t)+24)
if bd==0{goto ai
}
if as==0{goto aj
}
A=as
o=g
K=bd
ak:cA=int32(*_u8(a,uint32(K)))
bg=47
cB=int32(*_u8(a,uint32(A)))
if base.B2i32(cA==bg)==base.B2i32(cB!=bg){d=g
e=i
f=o
goto b
}
L=0
al:at=L+1
bh=int32(*_u8(a,uint32(L+A)))
au=int32(*_u8(a,uint32(L+K)))
if au==0{goto am
}
if au==bh&255{L=at
goto al
}
am:if au==bh&255{goto an
}
bi=0
if at==1{O=bi
goto s
}
N=at-1
ao:cC=int32(*_u8(a,uint32(N+A-1)))
if cC==47{O=N
goto s
}
bj=N-1
if bj!=0{N=bj
goto ao
}
O=0
s:av=O+K
j=bi
ap:bk=int32(*_u8(a,uint32(av)))
if bk!=47{goto aq
}
bn=j+1
ar:av=av+1
j=bn
goto ap
E:aO=0
goto H
F:aN=aL
goto G
I:if l3==0{goto as
}
aP=Fn37997(m,l3)
a=m.M
aQ=0
if aQ<aP{goto at
}
aR=aQ
au:aS=aR
av:if aS<2001{goto U
}
goto J
as:aS=0
goto av
at:aR=aP
goto au
f:m.G0=c+16
if U<0{goto aw
}
bQ= *_i32(a,uint32(p)+24)
if bQ!=0{bR=x
l=T
V=bQ
H=p
goto n
}
cZ= *_i32(a,uint32(p)+28)
Fn16114(m,x,l1,1605,9740958,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
r=p
goto d
t:bO= *_i32(a,uint32(c)+8)
if bO!=0{goto ax
}
ay:if ay==0{goto az
}
cW= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[cW].(func(*base.Module,int32))(m,az)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
bP=0
aA: *_i32(a,uint32(ac))=bP
x=l0
T=l2
U=ay
p=b
goto f
u:Fn15450(m,bM)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
ay=bL
az=bN
goto t
g:bK= *_i32(a,uint32(c)+12)
if bK==0{ay=F
az=G
goto t
}
bL=F
bM=bK
bN=G
goto u
i:if S==0{F=E
G=D
goto g
}
bJ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(bJ)+24)=0
bL=E
bM=bJ
bN=D
goto u
b:if d!=0{D=e
S=f
E=d
goto i
}
if e!=0{D=e
S=f
E=d
goto i
}
cS= *_i32(a,uint32(c)+12)
bH=Fn15463(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bH!=0{goto aB
}
bI= -1
aC:D=bH
S=f
E=bI
goto i
V:aX=0
aY=Fn15578(m,J)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aY!=0{goto aD
}
aZ= -1
aE:d=aZ
e=aY
f=aX
goto b
aD:aZ=aX
goto aE
p:bG=0
d=bG
e=i
f=bG
goto b
W:if ae==0{goto aF
}
if af==0{goto aG
}
ag=ae
ah=af
aH:cq=int32(*_u8(a,uint32(ag)))
a1=int32(*_u8(a,uint32(ah)))
a2=cq-a1
if a2!=0{a4=a2
goto Y
}
a3=1
if a1!=0{ag=ag+a3
ah=ah+a3
goto aH
}
goto X
aF:ai= -1
goto q
aG:ai=1
goto q
Z:if aj==0{goto aI
}
if ak==0{goto aJ
}
al=aj
am=ak
aK:cr=int32(*_u8(a,uint32(al)))
a5=int32(*_u8(a,uint32(am)))
a6=cr-a5
if a6!=0{a8=a6
goto ab
}
a7=1
if a5!=0{al=al+a7
am=am+a7
goto aK
}
goto aa
aI:an= -1
goto r
aJ:an=1
goto r
ac:z=1
goto h
ad:z=0
goto h
ae:z=0
goto h
ag:z=0
goto h
ah:bb=Fn15578(m,9844351)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if bb!=0{goto aL
}
bc= -1
aM:d=bc
e=bb
f=g
goto b
aL:bc=0
goto aM
an:bE=Fn15578(m,9844351)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if bE!=0{goto aN
}
bF= -1
aO:d=bF
e=bE
f=o
goto b
k:bC=Fn15466(m,R,9510896)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[cP].(func(*base.Module,int32))(m,R)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if bC!=0{goto aP
}
bD= -1
aQ:d=bD
e=bC
f=ax
goto b
ai:be=Fn15578(m,as)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if be==0{F=ad
G=i
goto g
}
R=be
ax=g
goto k
aj:bf=9440401
*_i32(a,uint32(u)+24)=bf
cz= *_i32(a,uint32(t)+24)
A=bf
o=1
K=cz
goto ak
aR:bq=0
if k==bq{goto aS
}
br=Fn37997(m,k)
a=m.M
bs=0
if bs<br{goto aT
}
bt=bs
aU:B=bt
aV:C=B+1
cH= *(*int32)(unsafe.Add(a,_consts[78]))
v=m.T0[cH].(func(*base.Module,int32)int32)(m,C+j*3)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if v==0{D=bq
S=o
E= -1
goto i
}
bu=j&3
if bu==0{goto aW
}
P=v
bv=bu
aX:cJ=11822
*_u16(a,uint32(P))=uint16(cJ)
cK=47
*_u8(a,uint32(P+2))=uint8(cK)
bw=P+3
bx=bv-1
if bx!=0{P=bw
bv=bx
goto aX
}
aw=bw
by=j& -4
aY:if 4<=uint32(j){goto aZ
}
w=aw
a0:if C==0{goto l
}
if uint32(w)<=uint32(v){goto l
}
cL=int32(*_u8(a,uint32(k)))
if cL!=47{goto l
}
if B!=0{goto a1
}
a2:cM=0
*_u8(a,uint32(w+C-2))=uint8(cM)
R=v
ax=o
goto k
a3:if k==0{goto a4
}
cF=Fn37997(m,k)
a=m.M
a4:bo=Fn15466(m,k,9510896)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if bo!=0{goto a5
}
bp= -1
a6:d=bp
e=bo
f=o
goto b
aq:if bk!=0{bn=j
goto ar
}
k=O+A
if j!=0{goto aR
}
cD=int32(*_u8(a,uint32(k)))
if cD!=0{goto a3
}
bl=Fn15578(m,9440394)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if bl!=0{goto a7
}
bm= -1
a8:d=bm
e=bl
f=o
goto b
a7:bm=0
goto a8
a5:bp=0
goto a6
aS:B=0
goto aV
aT:bt=br
goto aU
aW:aw=v
by=j
goto aY
aZ:Q=aw
bz=by
a9: *_i64(a,uint32(Q))=3327649050063220270
*_i32(a,uint32(Q+8))=791555631
bA=Q+12
bB=bz-4
if bB!=0{Q=bA
bz=bB
goto a9
}
w=bA
goto a0
l:if C!=0{goto ba
}
bb:cN=0
*_u8(a,uint32(w+B))=uint8(cN)
R=v
ax=o
goto k
a1:base.MemoryCopy(m,w,k+1,B)
goto a2
ba:base.MemoryCopy(m,w,k,C)
goto bb
aP:bD=0
goto aQ
aN:bF=0
goto aO
aB:bI=0
goto aC
ax:Fn15450(m,bO)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto ay
az:bP=az
goto aA
aw:Fn16117(m,x)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
r=p
goto d
P:bW=aA
goto Q
R:q= -1
goto c
S:c6=Fn15414(m,l,8994066,W+12)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
b0= *_i32(a,uint32(W)+12)
if b0==0{q=X
goto c
}
aC=Fn15470(m,aB)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if aC==0{q=X
goto c
}
c9=Fn15420(m,l,b0,8908005,aC)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[db].(func(*base.Module,int32))(m,aC)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if c9!=0{goto bc
}
b1= -1
bd:q=b1
goto c
T:bX= *_i32(a,uint32(l)+72)
if bX!=0{goto be
}
bf:if aB==0{goto bg
}
bZ=Fn15470(m,aB)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(l)+72)=bZ
if bZ==0{q=X
goto c
}
q=0
goto c
be:c3= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[c3].(func(*base.Module,int32))(m,bX)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto bf
bg:bY=0
*_i32(a,uint32(l)+72)=bY
q=bY
goto c
bc:b1=0
goto bd
K:de= *_i32(a,uint32(n)+8)
b2=de
goto L
M:s= *_i32(a,uint32(h)+20)
if s!=0{goto bh
}
bi:aE= *_i32(a,uint32(h)+28)
aF= *_i32(a,uint32(h)+24)
if aF!=0{goto bj
}
bk:if aE!=0{goto bl
}
bm: *_i64(a,uint32(h)+24)=0
Fn15363(m,h)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto N
bh:dg= *_i32(a,uint32(h)+4)
if dg==2{goto bn
}
dj= *_i32(a,uint32(s)+12)
if h==dj{goto bo
}
bp:dl= *_i32(a,uint32(s)+16)
if dl!=h{goto m
}
dm= *_i32(a,uint32(h)+28)
*_i32(a,uint32(s)+16)=dm
m: *_i32(a,uint32(h)+20)=0
goto bi
bn:dh= *_i32(a,uint32(s)+44)
if dh!=h{goto m
}
di= *_i32(a,uint32(h)+24)
*_i32(a,uint32(s)+44)=di
goto m
bo:dk= *_i32(a,uint32(h)+24)
*_i32(a,uint32(s)+12)=dk
goto bp
bj: *_i32(a,uint32(aF)+28)=aE
goto bk
bl: *_i32(a,uint32(aE)+24)=aF
goto bm
}
func Fn16611(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,aC,g,i,L,aD,aE,N,aF,aG,O,aH,P,n,Q,R int32
var aI,S,b,aJ,T,aK,aL,aM,aN,aO,u,aP,U,aQ,V,aR int32
var aS,aT,W,aU,X,Y,aV,aW,Z,aX,j,aa,aY,aZ,ab,ac int32
var ad,ae,a0,a1,v,a2,a3,d,af,ag,ah,a4,w,x,a5,ai int32
var f,aj,ak,a6,a7,a8,a9,y,ba,z,bb,al,am,bc,bd,be int32
var bf,an,ao,ap,bg,bh,aq,ar,as,q,bi,r,bj,bk,k,bl int32
var e,bm,bn,bo,bp,bq,at,o,br,s,bs,bt,bu,bv,A,bw int32
var bx,by,bz,bA,B,bB,bC,bD,bE,bF,C,bG,l,p,bH,bI int32
var au,bJ,av,bK,aw,bL,bM,h,bN,D,E,bO,ax,bP,bQ,bR int32
var bS,bT,F,bU,bV,bW,bX,ay,bY,G,bZ,b0,H,b1,b2,b3 int32
var I,b4,J,az,b5,b6,aA,b7,b8,aB,b9,ca,cb,cc,K,cd int32
var c int32
t=0
aC=m.G0
g=aC-16
m.G0=g
i= *_i32(a,uint32(l2))
L= *_i32(a,uint32(l0)+12)
aD= *_i32(a,uint32(L)+116)
aE=int32(*_u8(a,uint32(aD)+40))
if aE&8!=0{n=i
goto g
}
N= *_i32(a,uint32(L))
if N<772{n=i
goto g
}
if N==65536{n=i
goto g
}
if i==116{goto u
}
if i==6{goto v
}
P=i
w:n=P
g:Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(Q)+960)
if R==0{goto h
}
aI= *_i32(a,uint32(Q)+968)
S=R
b=aI
x:aJ=int32(*_u16(a,uint32(b+8)))
if l1!=aJ{goto y
}
aK= *_i32(a,uint32(b+36))
if aK==0{goto h
}
aL=Fn16612(m,l0,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto z
}
h:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9134275,2856,8859831)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
u=0
Fn16899(m,l0,47,370,u,u)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=u
b:m.G0=g+16
return c
u:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9134275,2845,8859831)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
O=0
Fn16899(m,l0,47,370,O,O)
a=m.M
aH=m.ExcPending
if aH==0{c=t
goto b
}
a:return 0
v:P=912
goto w
z:if n!= -1{j=n
goto m
}
U=0
aQ= *_i32(a,uint32(l0)+4)
V=Fn16385(m,l2,U,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if V==0{goto A
}
X= -1
Y= *_i32(a,uint32(V))
if Y!=X{j=Y
goto m
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9134275,2873,8859831)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Z=0
Fn16899(m,l0,47,370,Z,Z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c=X
goto b
y:T=S-1
if T!=0{S=T
b=b+60
goto x
}
goto h
m:aa= *_i32(a,uint32(l0)+12)
aY= *_i32(a,uint32(aa)+116)
aZ=int32(*_u8(a,uint32(aY)+40))
if aZ&8!=0{goto i
}
ab= *_i32(a,uint32(aa))
if ab<772{goto i
}
if ab==65536{goto i
}
ac= *_i32(a,uint32(b+12))
if ac==64{goto j
}
if ac==675{goto j
}
i:ad= *_i32(a,uint32(b+20))
if j==ad{goto B
}
ae=6
if j!=ae{goto j
}
if ad==912{d=ae
goto k
}
j:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9134275,2885,8859831)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
v=0
Fn16899(m,l0,47,370,v,v)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
c=v
goto b
A:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9134275,2865,8859831)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
W=0
Fn16899(m,l0,47,370,W,W)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c=U
goto b
k:af= *_i32(a,uint32(l0)+4)
if d<=911{goto C
}
switch d-979{case 0:goto D
case 1:goto E
default:}
switch d-1087{case 0:goto F
case 1:goto G
default:}
if d==912{goto H
}
n:ag=0
ah= *_i32(a,uint32(af)+992)
if ah==ag{ak=ag
goto I
}
a4= *_i32(a,uint32(af)+220)
w=a4
x=t
J:a5= *_i32(a,uint32(w))
if d==a5{f=x+9
goto c
}
ai=x+1
if ah!=ai{w=w+8
x=ai
goto J
}
aj=t
K:ak=aj
I:if ak!=0{goto L
}
M:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9134275,2893,8859831)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
y=0
Fn16899(m,l0,47,370,y,y)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=y
goto b
B:if j!=912{d=j
goto k
}
a3= *_i32(a,uint32(l2))
d=a3
goto k
N:if j==408{goto O
}
bC= *_i32(a,uint32(l0)+1784)
bD=int32(*_u8(a,uint32(bC)+18))
if bD&3==0{goto e
}
Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9134275,2925,8859831)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
C=0
Fn16899(m,l0,40,370,C,C)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=C
goto b
c: *_i32(a,uint32(g+4))=f
aj=1
goto K
H:f=1
goto c
G:f=8
goto c
F:f=7
goto c
E:f=6
goto c
D:f=5
goto c
P:f=3
goto c
C:if d<=407{goto Q
}
if d==408{goto P
}
if d!=811{goto n
}
f=4
goto c
Q:if d==6{f=0
goto c
}
if d!=116{goto n
}
f=2
goto c
L:a6= *_i32(a,uint32(b+24))
a7= *_i32(a,uint32(g)+4)
if a6==a7{goto N
}
goto M
o:az=8
b5=l1<<(uint(az)%32)|int32(uint32(l1)>>(uint(az)%32))
*_u16(a,uint32(g)+10)=uint16(b5)
b6= *_i32(a,uint32(l0)+4)
aA=Fn16614(m,b6,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aA!=0{goto R
}
S:Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9134275,2952,8859831)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
K=0
Fn16899(m,l0,40,370,K,K)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=K
goto b
T:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9134275,2904,8859831)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
I=0
Fn16899(m,l0,47,378,I,I)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
c=I
goto b
e:l=g+12
p= *_i32(a,uint32(l0)+1784)
bH=int32(*_u16(a,uint32(p)+18))
switch bH&3-1{case 0:goto U
case 1:goto V
case 2:goto W
default:}
bI= *_i32(a,uint32(l0)+60)
if bI!=1{goto p
}
au= *_i32(a,uint32(p)+44)
if au==0{goto p
}
*_i32(a,uint32(l))=au
bJ= *_i32(a,uint32(p)+48)
h=bJ
d:if h==0{goto q
}
bN= *_i32(a,uint32(g)+12)
D=h
E=bN
X:bO=int32(*_u16(a,uint32(E)))
if bO!=l1{goto Y
}
if D!=0{goto Z
}
q:bP= *_i32(a,uint32(b+12))
if bP==64{goto aa
}
ab:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9134275,2937,8859831)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
F=0
Fn16899(m,l0,40,370,F,F)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
c=F
goto b
O:z= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(z)+116)
al= *_i32(a,uint32(bb)+40)
if al&8!=0{goto r
}
am= *_i32(a,uint32(z))
if am<772{goto r
}
if am!=65536{goto ac
}
r:bc= *_i32(a,uint32(l0)+1784)
bd=int32(*_u8(a,uint32(bc)+18))
if bd&3==0{aq=z
ar=al
goto ad
}
ac:be=Fn16613(m,l2)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
an= *_i32(a,uint32(b+32))
if be!=an{goto ae
}
ao=0
af:if ao!=0{goto T
}
ap= *_i32(a,uint32(l0)+12)
bg= *_i32(a,uint32(ap)+116)
bh= *_i32(a,uint32(bg)+40)
aq=ap
ar=bh
ad:if ar&8!=0{goto s
}
as= *_i32(a,uint32(aq))
if as<772{goto s
}
if as!=65536{goto e
}
s:q=0
bi=m.G0
r=bi+ -64
m.G0=r
bj=Fn18592(m,l2,r,50,q)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj<=0{s=q
goto l
}
k=Fn19066(m,r)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if k==0{s=q
goto l
}
e= -360
ag:bm= *_i32(a,uint32(e)+uint32(_consts[79]))
if k!=bm{goto ah
}
o=e+24120072
f:br=int32(*_u16(a,uint32(o)+4))
s=br
l:m.G0=r- -64
bs=Fn16604(m,l0,s,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto ai
}
if l1&65279==1027{goto e
}
bx= *_i32(a,uint32(l0)+1784)
by= *_i32(a,uint32(bx)+16)
if by&196608==0{goto e
}
Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9134275,2919,8859831)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
B=0
Fn16899(m,l0,40,370,B,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c=B
goto b
ae:ao=an
goto af
aj:o=e+24120080
goto f
ak:o=e+24120088
goto f
al:o=e+24120096
goto f
am:o=e+24120104
goto f
ah:bn= *_i32(a,uint32(e)+uint32(_consts[80]))
if bn==k{goto aj
}
bo= *_i32(a,uint32(e)+uint32(_consts[81]))
if bo==k{goto ak
}
bp= *_i32(a,uint32(e)+uint32(_consts[82]))
if bp==k{goto al
}
bq= *_i32(a,uint32(e)+uint32(_consts[83]))
if bq==k{goto am
}
at=e+40
if at!=0{e=at
goto ag
}
s=q
goto l
ai:Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9134275,2911,8859831)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
A=0
Fn16899(m,l0,47,378,A,A)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
c=A
goto b
t:bW= *_i32(a,uint32(l0)+4)
bX= *_i32(a,uint32(b+16))
ay=bX&255
if uint32(ay)<=14{goto an
}
G=0
ao:if G!=0{J=G
goto o
}
Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9134275,2941,8859831)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
H=0
Fn16899(m,l0,40,368,H,H)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
c=H
goto b
Z:bV= *_i32(a,uint32(b+12))
if bV!=0{goto t
}
J=0
goto o
V: *_i32(a,uint32(l))=24119702
h=1
goto d
U: *_i32(a,uint32(l))=24119700
h=1
goto d
W: *_i32(a,uint32(l))=24119700
h=2
goto d
p:av= *_i32(a,uint32(p)+36)
if av==0{aw= *_i32(a,uint32(l0)+4)
bL= *_i32(a,uint32(aw)+972)
*_i32(a,uint32(l))=bL
bM= *_i32(a,uint32(aw)+964)
h=bM
goto d
}
*_i32(a,uint32(l))=av
bK= *_i32(a,uint32(p)+40)
h=bK
goto d
Y:ax=D-1
if ax!=0{D=ax
E=E+2
goto X
}
goto q
aa:bQ= *_i32(a,uint32(l0)+1784)
bR= *_i32(a,uint32(bQ)+16)
if bR&196609==0{goto t
}
goto ab
an:bY= *_i32(a,uint32(bW+ay<<2)+840)
G=bY
goto ao
ap: *_i32(a,uint32(l0)+740)=b
c=1
goto b
R:if J!=0{goto aq
}
aB=0
ar:b9=Fn16383(m,l0,327693,aA,aB,g+10)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto ap
}
goto S
aq:b8= *_i32(a,uint32(J))
aB=b8
goto ar
}
func Fn17527(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,bi,A,bj,bk,bl,bm,bn,bo,bp,bq,br,B,bs,bt,aj int32
var bu,C,bv,ak,bw,bx,by,al,bz,bA,R,am,bB,bC,an,bD int32
var bE,q,bF,n,c,f,bG,ao,g,bH,h,bI,ap,r,D,bJ int32
var bK,bL,E,bM,bN,aq,bO,ar,bP,bQ,S,bR,bS,bT,bU,bV int32
var bW,bX,i,bY,bZ,T,b0,b1,as,b2,at,b3,b4,b5,b6,U int32
var b7,b8,b9,au,ca,cb,cc,cd,ce,V,cf,av,cg,ch,ci,aw int32
var cj,ck,ax,cl,cm,cn,o,co,cp,cq,ay,cr,cs,W,ct,X int32
var cu,az,cv,cw,cx,cy,cz,cA,cB,j,cC,cD,aA,cE,Y,cF int32
var cG,cH,cI,cJ,aB,cK,b,cL,cM,aC,cN,aD,s,Z,F,cO int32
var cP,cQ,G,cR,aE,cS,aF,cT,cU,aa,aG,aH,cV,aI,aJ,cW int32
var aK,t,ab,H,cX,cY,cZ,I,c0,c1,aL,aM,c2,aN,c3,c4 int32
var c5,c6,c7,aO,c8,aP,u,ac,J,c9,da,db,k,aQ,dc,dd int32
var de,aR,aS,df,aT,dg,aU,dh,aV,v,w,ad,K,di,dj,dk int32
var L,aW,ae,dl,dm,dn,af,aX,aY,do,aZ,dp,N,a0,dq,e int32
var x,d,dr,a1,ds,dt,a2,y,du,a3,a4,dv,dw,a5,a6,dx int32
var dy,a7,a8,dz,a9,dA,dB,dC,ag,ah,dD,dE,ba,dF,dG,dH int32
var dI,dJ,dK,l,dL,bb,z,O,dM,dN,dO,P,dP,dQ,bc,dR int32
var bd,dS,dT,be,dU,bf,dV,dW,dX,dY,dZ,bg,d0,d1,d2,Q int32
var p,d3,d4,bh,d5,d6 int32
_,_,_,_,_,_=bV,cr,cA,dm,dY,d5
if l1!=0{C=l1
goto r
}
ai=Fn17525(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ai!=0{goto F
}
G:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9133598,154,8500333)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aj=0
Fn17930(m,46,127,aj,aj)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
return 0
r:bv= *_i32(a,uint32(l0))
ak=Fn19065(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
switch ak-21{case 0:bh=C
goto s
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
default:}
if ak==1059{goto M
}
J:Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9133598,188,8500333)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aA=0
Fn17930(m,46,156,aA,aA)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
N:if l1==0{goto O
}
t:return 0
a:return 0
F:A= *_i32(a,uint32(ai))
if A==0{goto P
}
bl= *_i32(a,uint32(A)+12)
if bl==32{goto Q
}
bo= *_i32(a,uint32(A)+8)
bp= *_i32(a,uint32(A))
bq=Fn17258(m,bo,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
B=bq
u:if B!=0{C=B
goto r
}
goto G
P:bj=Fn17197(m,24127500)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
B=bj
goto u
Q:bm=Fn17197(m,24127388)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
B=bm
goto u
s:return bh
c:if p==0{goto N
}
d3=Fn17220(m,p,C)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
bh=d3
goto s
M:dq=m.G0
e=dq-16
m.G0=e
x= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(x)+12)
dr= *_i32(a,uint32(d)+12)
if dr==0{goto R
}
S:if l0!=0{goto T
}
a2=0
U:y=Fn17508(m,d,a2,1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if y==0{goto V
}
a3= *_i32(a,uint32(x)+16)
if a3!=0{goto W
}
X:dK= *_i32(a,uint32(d)+12)
if dK==0{goto Y
}
l= *_i32(a,uint32(x)+8)
if l==0{goto Z
}
dL= *_i32(a,uint32(l))
bb=dL
aa:if bb<=0{goto v
}
z=0
ab:O=0
if l==O{P=O
goto f
}
if z<0{P=O
goto f
}
dM= *_i32(a,uint32(l))
if dM<=z{P=O
goto f
}
dN= *_i32(a,uint32(l)+4)
dO= *_i32(a,uint32(dN+z<<2))
P=dO
f:dP=Fn17517(m,l0,P)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if 0<dP{goto ac
}
Fn17928(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn17929(m,9120591,1301,8700747)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
be=0
Fn17930(m,46,116,be,be)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
w:bf=0
*_i32(a,uint32(d)+12)=bf
dV= *_i32(a,uint32(d)+16)
dW= *_i32(a,uint32(d)+20)
Fn18831(m,dV,dW,9120591,1156)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i64(a,uint32(d)+16)=0
dY=Fn17198(m,y)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Q=bf
g:m.G0=e+16
p=Q
goto c
H:Y=0
cF= *_i32(a,uint32(l0))
cG=Fn19065(m,cF)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=22{goto ad
}
b= *_i32(a,uint32(l0)+4)
if b==0{N=Y
goto h
}
cL= *_i32(a,uint32(b)+8)
cM= *_i32(a,uint32(cL)+8)
if cM==0{goto x
}
aC= *_i32(a,uint32(b)+12)
if aC==0{goto ae
}
cN= *_i32(a,uint32(aC))
aD=cN
af:if 0<aD{goto ag
}
ah:aJ= *_i32(a,uint32(b)+16)
if aJ==0{goto ai
}
cW= *_i32(a,uint32(aJ))
aK=cW
aj:if 0<aK{goto ak
}
al:c3= *_i32(a,uint32(b)+8)
c4= *_i32(a,uint32(c3))
c5=Fn19065(m,c4)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==21{goto y
}
c7= *_i32(a,uint32(b))
if 2<c7{goto y
}
*_i32(a,uint32(b))=3
y:aO= *_i32(a,uint32(b)+20)
if aO==0{goto am
}
c8= *_i32(a,uint32(aO))
aP=c8
an:if 0<aP{goto ao
}
ap:dg= *_i32(a,uint32(b))
if 0<dg{goto x
}
*_i32(a,uint32(b))=1
x:aU= *_i32(a,uint32(b)+4)
if aU==0{goto aq
}
dh= *_i32(a,uint32(aU))
aV=dh
ar:if aV<=0{N=Y
goto h
}
v=0
w=Y
as:ad= *_i32(a,uint32(b)+4)
K=0
if ad==K{L=K
goto i
}
if v<0{L=K
goto i
}
di= *_i32(a,uint32(ad))
if di<=v{L=K
goto i
}
dj= *_i32(a,uint32(ad)+4)
dk= *_i32(a,uint32(dj+v<<2))
L=dk
i:if l0!=0{goto at
}
aW=0
au:ae=Fn17531(m,L,aW)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if ae!=0{goto av
}
Fn17223(m,w)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
N=0
h:a0=N
aw:p=a0
goto c
I:q=0
bF=m.G0
n=bF-16
m.G0=n
c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(c)+12)
bG= *_i32(a,uint32(f)+12)
if l0!=0{goto ax
}
ao=q
ay:g=Fn17508(m,f,ao,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto az
}
ay=0
*_i32(a,uint32(n)+12)=ay
if g==ay{j=q
goto b
}
cr=Fn17205(m,g,129,0,n+12)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
W= *_i32(a,uint32(n)+12)
if W==0{goto z
}
if W==0{goto aA
}
ct= *_i32(a,uint32(W))
X=ct
aB:if X==0{goto aC
}
cu= *_i32(a,uint32(X)+16)
az=cu
aD:if az&33554432==0{goto aE
}
cv= *_i32(a,uint32(n)+12)
cw= *_i32(a,uint32(l0)+4)
cx= *_i32(a,uint32(cw)+16)
cy=Fn18045(m,cv,40,0,cx)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy<=0{goto z
}
j=g
b:m.G0=n+16
p=j
goto c
L:R= *_i32(a,uint32(l0)+4)
am= *_i32(a,uint32(R)+4)
bB= *_i32(a,uint32(am)+12)
if bB==0{goto A
}
bC= *_i32(a,uint32(R)+8)
if bC==0{goto A
}
*_i32(a,uint32(R))=2
A:if l0!=0{goto aF
}
an=0
aG:bD=Fn17508(m,am,an,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
p=bD
goto c
K:bx= *_i32(a,uint32(l0)+4)
by= *_i32(a,uint32(bx)+4)
if l0!=0{goto aH
}
al=0
aI:bz=Fn17531(m,by,al)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
p=bz
goto c
aH:al=l0+8
goto aI
aF:an=l0+8
goto aG
ax:ao=l0+8
goto ay
az:if g==0{j=q
goto b
}
h= *_i32(a,uint32(c)+8)
if h==0{goto aJ
}
bI= *_i32(a,uint32(h))
ap=bI
aK:if ap<=0{goto B
}
r=q
aL:D=0
if h==D{E=D
goto j
}
if r<0{E=D
goto j
}
bJ= *_i32(a,uint32(h))
if bJ<=r{E=D
goto j
}
bK= *_i32(a,uint32(h)+4)
bL= *_i32(a,uint32(bK+r<<2))
E=bL
j:bM=Fn17517(m,l0,E)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if 0<bM{goto aM
}
Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9120591,1213,8700675)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
S=0
Fn17930(m,46,116,S,S)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(f)+12)=0
bS= *_i32(a,uint32(f)+16)
bT= *_i32(a,uint32(f)+20)
Fn18831(m,bS,bT,9120591,1156)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i64(a,uint32(f)+16)=0
bV=Fn17198(m,g)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
j=S
goto b
B:bX= *_i32(a,uint32(c))
if 3<bX{goto k
}
i= *_i32(a,uint32(c)+4)
if i==0{goto l
}
bY= *_i32(a,uint32(i))
bZ=Fn19452(m,bY)
a=m.M
if 0<bZ{goto aN
}
aO:b5= *_i32(a,uint32(i)+4)
b6=Fn19452(m,b5)
a=m.M
if b6<=0{goto l
}
U=0
aP:b7= *_i32(a,uint32(i)+4)
b8=Fn19453(m,b7,U)
a=m.M
b9= *_i32(a,uint32(b8))
if b9!=1{goto aQ
}
o=4
d: *_i32(a,uint32(c))=o
k: *_i32(a,uint32(f)+12)=0
co= *_i32(a,uint32(f)+16)
cp= *_i32(a,uint32(f)+20)
Fn18831(m,co,cp,9120591,1156)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i64(a,uint32(f)+16)=0
j=g
goto b
aJ:ap= -1
goto aK
aM:aq=r+1
if h==0{goto aR
}
bO= *_i32(a,uint32(h))
ar=bO
aS:if aq<ar{r=aq
goto aL
}
goto B
aR:ar= -1
goto aS
l:cc= *_i32(a,uint32(c))
if 2<cc{goto k
}
cd= *_i32(a,uint32(c)+8)
ce=Fn19452(m,cd)
a=m.M
if 0<ce{goto aT
}
aU:ax=2
cl= *_i32(a,uint32(c)+4)
if cl!=0{o=ax
goto d
}
cm= *_i32(a,uint32(c)+16)
if cm!=0{o=ax
goto d
}
cn= *_i32(a,uint32(c))
if cn==2{goto k
}
o=0
goto d
aN:T=0
aV:b0= *_i32(a,uint32(i))
b1=Fn19453(m,b0,T)
a=m.M
as= *_i32(a,uint32(b1))
switch as-3{case 0:goto aW
case 1:o=as
goto d
default:}
C:at=T+1
b3= *_i32(a,uint32(i))
b4=Fn19452(m,b3)
a=m.M
if at<b4{T=at
goto aV
}
goto aO
aW:b2= *_i32(a,uint32(c))
if 2<b2{goto C
}
*_i32(a,uint32(c))=3
goto C
aQ:au=U+1
ca= *_i32(a,uint32(i)+4)
cb=Fn19452(m,ca)
a=m.M
if au<cb{U=au
goto aP
}
goto l
aX:o=3
goto d
aT:V=0
aY:cf= *_i32(a,uint32(c)+8)
av=Fn19453(m,cf,V)
a=m.M
cg= *_i32(a,uint32(av)+8)
switch cg{case 0:goto aZ
default:case 3,4,5:goto aX
}
a0: *_i32(a,uint32(c))=2
a1:aw=V+1
cj= *_i32(a,uint32(c)+8)
ck=Fn19452(m,cj)
a=m.M
if aw<ck{V=aw
goto aY
}
goto aU
aZ:ch= *_i32(a,uint32(av)+4)
ci= *_i32(a,uint32(ch))
if ci==0{goto a1
}
goto a0
z:cA=Fn17198(m,g)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j=q
goto b
aA:X=0
goto aB
aC:az=0
goto aD
aE:j=g
goto b
ad:Fn17928(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn17929(m,9132289,30,9056823)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
aB=0
Fn17930(m,46,108,aB,aB)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a0=0
goto aw
ae:aD= -1
goto af
ag:s=0
a2:Z= *_i32(a,uint32(b)+12)
F=0
if Z==F{G=F
goto m
}
if s<0{G=F
goto m
}
cO= *_i32(a,uint32(Z))
if cO<=s{G=F
goto m
}
cP= *_i32(a,uint32(Z)+4)
cQ= *_i32(a,uint32(cP+s<<2))
G=cQ
m:cR= *_i32(a,uint32(G))
switch cR-2{case 0:goto a3
case 1:goto a4
case 2:goto a5
default:}
e:aG=s+1
aH= *_i32(a,uint32(b)+12)
if aH==0{goto a6
}
cV= *_i32(a,uint32(aH))
aI=cV
a7:if aG<aI{s=aG
goto a2
}
goto ah
n: *_i32(a,uint32(b))=aa
goto e
a3:cU= *_i32(a,uint32(b))
if 2<cU{goto e
}
aa=3
goto n
a4:aF=4
cT= *_i32(a,uint32(b))
if cT<aF{aa=aF
goto n
}
goto e
a5:aE=5
cS= *_i32(a,uint32(b))
if cS<aE{aa=aE
goto n
}
goto e
a6:aI= -1
goto a7
ai:aK= -1
goto aj
ak:t=0
a8:ab= *_i32(a,uint32(b)+16)
H=0
if ab==H{I=H
goto o
}
if t<0{I=H
goto o
}
cX= *_i32(a,uint32(ab))
if cX<=t{I=H
goto o
}
cY= *_i32(a,uint32(ab)+4)
cZ= *_i32(a,uint32(cY+t<<2))
I=cZ
o:c0= *_i32(a,uint32(I))
if c0!=1{goto D
}
c1= *_i32(a,uint32(b))
if 4<c1{goto D
}
*_i32(a,uint32(b))=5
D:aL=t+1
aM= *_i32(a,uint32(b)+16)
if aM==0{goto a9
}
c2= *_i32(a,uint32(aM))
aN=c2
ba:if aL<aN{t=aL
goto a8
}
goto al
a9:aN= -1
goto ba
am:aP= -1
goto an
ao:u=0
bb:ac= *_i32(a,uint32(b)+20)
J=0
if ac==J{k=J
goto p
}
if u<0{k=J
goto p
}
c9= *_i32(a,uint32(ac))
if c9<=u{k=J
goto p
}
da= *_i32(a,uint32(ac)+4)
db= *_i32(a,uint32(da+u<<2))
k=db
p:aQ= *_i32(a,uint32(k))
dc= *_i32(a,uint32(k)+4)
dd= *_i32(a,uint32(dc))
if dd==1{goto bc
}
if 0<aQ{goto q
}
*_i32(a,uint32(k))=1
q:aR=u+1
aS= *_i32(a,uint32(b)+20)
if aS==0{goto bd
}
df= *_i32(a,uint32(aS))
aT=df
be:if aR<aT{u=aR
goto bb
}
goto ap
bc:if aQ<=2{goto bf
}
bg:de= *_i32(a,uint32(b))
if 2<de{goto q
}
*_i32(a,uint32(b))=3
goto q
bf: *_i32(a,uint32(k))=3
goto bg
bd:aT= -1
goto be
aq:aV= -1
goto ar
at:aW=l0+8
goto au
av:if w==0{goto bh
}
dm=Fn17220(m,w,ae)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
af=w
bi:aX=v+1
aY= *_i32(a,uint32(b)+4)
if aY==0{goto bj
}
do= *_i32(a,uint32(aY))
aZ=do
bk:if aX<aZ{v=aX
w=af
goto as
}
N=af
goto h
bh:af=ae
goto bi
bj:aZ= -1
goto bk
R:a1= *_i32(a,uint32(x)+20)
ds= *_i32(a,uint32(a1)+8)
*_i32(a,uint32(d)+24)=ds
dt= *_i32(a,uint32(a1))
*_i32(a,uint32(d)+28)=dt
goto S
T:a2=l0+8
goto U
V:Q=0
goto g
v:bg=0
*_i32(a,uint32(d)+12)=bg
*_i32(a,uint32(x))=bg
d0= *_i32(a,uint32(d)+16)
d1= *_i32(a,uint32(d)+20)
Fn18831(m,d0,d1,9120591,1156)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
*_i64(a,uint32(d)+16)=0
Q=y
goto g
W:a4=0
*_i32(a,uint32(e)+8)=a4
dv=Fn17205(m,y,129,a4,e+12)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if dv==0{goto w
}
a5=524301
a6=1257
dx= *_i32(a,uint32(e)+12)
dy= *_i32(a,uint32(dx)+4)
if dy!=0{goto bl
}
a7=24145172
bm:a8=Fn17089(m,a3,e+8,a7)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if a8<=0{ag=a5
ah=a6
goto E
}
a9= *_i32(a,uint32(e)+8)
if a9==0{ag=a5
ah=a6
goto E
}
dA= *_i32(a,uint32(e)+12)
dB=Fn18035(m,dA,0,e+4,a9,a8)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if 0<dB{goto bn
}
ag=111
ah=1261
E:Fn17928(m)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn17929(m,9120591,ah,9090532)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
ba=0
Fn17930(m,46,ag,ba,ba)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(e)+8)
Fn18829(m,dG,9120591,1266)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto w
bn:dI= *_i32(a,uint32(e)+8)
Fn18829(m,dI,9120591,1266)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto X
bl:a7=24145124
goto bm
Y:Q=y
goto g
Z:bb= -1
goto aa
ac:bc=z+1
if l==0{goto bo
}
dR= *_i32(a,uint32(l))
bd=dR
bp:if bc<bd{z=bc
goto ab
}
goto v
bo:bd= -1
goto bp
O:d5=Fn17198(m,C)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto t
goto t
}
func Fn18331(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ca,b,cb,ah,cc,ai,s,d,aj,cd,ce,F,A,G,cf,ak int32
var cg,al,am,o,ch,p,an,ao,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,t,e,r,H,y,B,az,C,D,ci,aA,cj,aB,aC int32
var ck,aD,aE,cl,aF,I,cm,J,aG,aH,K,L,aI,z,aJ,E int32
var aK,cn,N,co,cp,aL,cq,aM,cr,cs,O,aN,aO,n,ct,aP int32
var u,v,aQ,cu,cv int32
var cw,cx,aR,cy,cz,q,aS,cA,cB,aT,cC,cD,aU,cE,cF,aV int64
var cG,cH,aW,cI,cJ,aX,cK,cL,aY,cM,cN,aZ,cO,cP,a0,cQ int64
var cR,a1,cS,cT,a2,cU,cV,a3,a4,cW,a5,cX,a6,a7,a8,a9 int64
var ba,c,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int64
var bp,bq,br,bs,bt,bu,bv,bw,cY,cZ,w,P,c0,c1,Q,c2 int64
var c3,R,c4,c5,S,c6,c7,bx,c8,c9,T,da,db,U,dc,dd int64
var f,g,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,de,df int64
var h,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int64
var dv,V,dw,dx,W,dy,dz,X,dA,dB,Y,dC,dD,bK,dE,dF int64
var Z,dG,dH,aa,dI,dJ,i,j,bL,bM,bN,bO,bP,bQ,bR,bS int64
var bT,bU,bV,bW,dK,dL,x,ab,dM,dN,ac,dO,dP,ad,dQ,dR int64
var ae,dS,dT,bX,dU,dV,af,dW,dX,ag,dY,dZ,k,l,bY,bZ int64
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,d0,d1,d2,d3,d4,d5 int64
var d6,d7 int64
_,_=cb,ct
ca=m.G0
b=ca-336
m.G0=b
cb=24235312
ah= *_i32(a,uint32(l2))
cc= *(*int32)(unsafe.Add(a,_consts[84]))
ai=ah+cc
*_i32(a,uint32(b))=ai
cw=int64(*(*uint32)(unsafe.Add(a,_consts[85])))
cx=int64(*_u32(a,uint32(l2)+4))
aR=cw+(cx+base.I64_extend_i32_u(base.B2i32(uint32(ai)<uint32(ah))))
*_u32(a,uint32(b)+4)=uint32(aR)
cy=int64(*(*uint32)(unsafe.Add(a,_consts[86])))
cz=int64(*_u32(a,uint32(l2)+8))
q=32
aS=cy+(cz+int64(uint64(aR)>>(uint(q)%64)))
*_u32(a,uint32(b)+8)=uint32(aS)
cA=int64(*(*uint32)(unsafe.Add(a,_consts[87])))
cB=int64(*_u32(a,uint32(l2)+12))
aT=cA+(cB+int64(uint64(aS)>>(uint(q)%64)))
*_u32(a,uint32(b)+12)=uint32(aT)
cC=int64(*(*uint32)(unsafe.Add(a,_consts[88])))
cD=int64(*_u32(a,uint32(l2)+16))
aU=cC+(cD+int64(uint64(aT)>>(uint(q)%64)))
*_u32(a,uint32(b)+16)=uint32(aU)
cE=int64(*(*uint32)(unsafe.Add(a,_consts[89])))
cF=int64(*_u32(a,uint32(l2)+20))
aV=cE+(cF+int64(uint64(aU)>>(uint(q)%64)))
*_u32(a,uint32(b)+20)=uint32(aV)
cG=int64(*(*uint32)(unsafe.Add(a,_consts[90])))
cH=int64(*_u32(a,uint32(l2)+24))
aW=cG+(cH+int64(uint64(aV)>>(uint(q)%64)))
*_u32(a,uint32(b)+24)=uint32(aW)
cI=int64(*(*uint32)(unsafe.Add(a,_consts[91])))
cJ=int64(*_u32(a,uint32(l2)+28))
aX=cI+(cJ+int64(uint64(aW)>>(uint(q)%64)))
*_u32(a,uint32(b)+28)=uint32(aX)
cK=int64(*(*uint32)(unsafe.Add(a,_consts[92])))
cL=int64(*_u32(a,uint32(l2)+32))
aY=cK+(cL+int64(uint64(aX)>>(uint(q)%64)))
*_u32(a,uint32(b)+32)=uint32(aY)
cM=int64(*(*uint32)(unsafe.Add(a,_consts[93])))
cN=int64(*_u32(a,uint32(l2)+36))
aZ=cM+(cN+int64(uint64(aY)>>(uint(q)%64)))
*_u32(a,uint32(b)+36)=uint32(aZ)
cO=int64(*(*uint32)(unsafe.Add(a,_consts[94])))
cP=int64(*_u32(a,uint32(l2)+40))
a0=cO+(cP+int64(uint64(aZ)>>(uint(q)%64)))
*_u32(a,uint32(b)+40)=uint32(a0)
cQ=int64(*(*uint32)(unsafe.Add(a,_consts[95])))
cR=int64(*_u32(a,uint32(l2)+44))
a1=cQ+(cR+int64(uint64(a0)>>(uint(q)%64)))
*_u32(a,uint32(b)+44)=uint32(a1)
cS=int64(*(*uint32)(unsafe.Add(a,_consts[96])))
cT=int64(*_u32(a,uint32(l2)+48))
a2=cS+(cT+int64(uint64(a1)>>(uint(q)%64)))
*_u32(a,uint32(b)+48)=uint32(a2)
cU=int64(*(*uint32)(unsafe.Add(a,_consts[97])))
cV=int64(*_u32(a,uint32(l2)+52))
a3=cU+(cV+int64(uint64(a2)>>(uint(q)%64)))
*_u32(a,uint32(b)+52)=uint32(a3)
Fn18325(m,b,b,24213424,base.I32_wrap_i64(int64(uint64(a3)>>(uint(q)%64))))
a=m.M
s=l0+128
d=l0- -64
aj=0
cd=m.G0
ce= *_i32(a,uint32(b))
F=aj-ce&1
*_i32(a,uint32(cd-16)+12)=F
A=aj
a4=0
b:G=b+A
cf= *_i32(a,uint32(A)+uint32(_consts[98]))
cW=int64(*_u32(a,uint32(G)))
a5=base.I64_extend_i32_u(cf&F)+(a4+cW)
*_u32(a,uint32(G))=uint32(a5)
ak=G+4
cg= *_i32(a,uint32(A)+uint32(_consts[99]))
cX=int64(*_u32(a,uint32(ak)))
a6=32
a7=base.I64_extend_i32_u(cg&F)+(cX+int64(uint64(a5)>>(uint(a6)%64)))
*_u32(a,uint32(ak))=uint32(a7)
a8=int64(uint64(a7)>>(uint(a6)%64))
al=A+8
if al!=56{A=al
a4=a8
goto b
}
am= *_i32(a,uint32(b)+4)
o=31
ch= *_i32(a,uint32(b))
p=1
*_i32(a,uint32(b))=am<<(uint(o)%32)|int32(uint32(ch)>>(uint(p)%32))
an= *_i32(a,uint32(b)+12)
ao= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=an<<(uint(o)%32)|int32(uint32(ao)>>(uint(p)%32))
*_i32(a,uint32(b)+4)=ao<<(uint(o)%32)|int32(uint32(am)>>(uint(p)%32))
ap= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=ap<<(uint(o)%32)|int32(uint32(an)>>(uint(p)%32))
aq= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=aq<<(uint(o)%32)|int32(uint32(ap)>>(uint(p)%32))
ar= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+20)=ar<<(uint(o)%32)|int32(uint32(aq)>>(uint(p)%32))
as= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=as<<(uint(o)%32)|int32(uint32(ar)>>(uint(p)%32))
at= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+28)=at<<(uint(o)%32)|int32(uint32(as)>>(uint(p)%32))
au= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=au<<(uint(o)%32)|int32(uint32(at)>>(uint(p)%32))
av= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+36)=av<<(uint(o)%32)|int32(uint32(au)>>(uint(p)%32))
aw= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+40)=aw<<(uint(o)%32)|int32(uint32(av)>>(uint(p)%32))
ax= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+44)=ax<<(uint(o)%32)|int32(uint32(aw)>>(uint(p)%32))
ay= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=base.I32_wrap_i64(a8)<<(uint(o)%32)|int32(uint32(ay)>>(uint(p)%32))
*_i32(a,uint32(b)+48)=ay<<(uint(o)%32)|int32(uint32(ax)>>(uint(p)%32))
t=b+192
e=b+128
r=18
c:if r!=18{goto d
}
e:H=r-1
y=0
f:B=y*90
az=B+(r+53)
C=3
D=536870908
ci= *_i32(a,uint32(b+int32(uint32(az)>>(uint(C)%32))&D))
aA=B+(r+35)
cj= *_i32(a,uint32(b+int32(uint32(aA)>>(uint(C)%32))&D))
aB=2
aC=B+(r+17)
ck= *_i32(a,uint32(b+int32(uint32(aC)>>(uint(C)%32))&D))
aD=1
aE=B+H
cl= *_i32(a,uint32(b+int32(uint32(aE)>>(uint(C)%32))&D))
aF=int32(uint32(ci)>>(uint(az)%32))<<(uint(C)%32)&8|(int32(uint32(cj)>>(uint(aA)%32))<<(uint(aB)%32)&4|(int32(uint32(ck)>>(uint(aC)%32))<<(uint(aD)%32)&aB|int32(uint32(cl)>>(uint(aE)%32))&aD))
I=B+(r+71)
if uint32(I)<=445{goto g
}
J=aF
h:aG=0
base.MemoryFill(m,b- -64,aG,int32(192))
aH=int32(uint32(J)>>4)-1
K=l1+y*3072
L=(aH^J)&15
aI=aG
i:if L!=0{goto j
}
z=255
k:aJ=z^ -1
E=0
l:aK=E+K
cn=int32(*_u8(a,uint32(aK)))
*_i32(a,uint32(b)+256)=z
N=b- -64+E
co=int32(*_u8(a,uint32(N)))
cp=co|z&cn
*_u8(a,uint32(N))=uint8(cp)
*_i32(a,uint32(b)+256)=aJ
aL=1
cq=int32(*_u8(a,uint32(aK+aL)))
*_i32(a,uint32(b)+256)=z
*_i32(a,uint32(b)+256)=aJ
aM=N+aL
cr=int32(*_u8(a,uint32(aM)))
cs=cr|cq&z
*_u8(a,uint32(aM))=uint8(cs)
O=E+2
if O!=192{E=O
goto l
}
aN=1
aO=aI+aN
if aO!=16{K=O+K
L=L-aN
aI=aO
goto i
}
a9= *_i64(a,uint32(b)+128)
ba= *_i64(a,uint32(b)+64)
c=base.I64_extend_i32_s(aH)
*_i64(a,uint32(b)+256)=c
bb=c&(ba^a9)
*_i64(a,uint32(b)+128)=a9^bb
*_i64(a,uint32(b)+64)=ba^bb
bc= *_i64(a,uint32(b)+72)
bd= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+256)=c
be=c&(bd^bc)
*_i64(a,uint32(b)+72)=bc^be
*_i64(a,uint32(b)+136)=bd^be
bf= *_i64(a,uint32(b)+80)
bg= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+256)=c
bh=c&(bg^bf)
*_i64(a,uint32(b)+144)=bg^bh
*_i64(a,uint32(b)+80)=bf^bh
bi= *_i64(a,uint32(b)+152)
bj= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+256)=c
bk=c&(bj^bi)
*_i64(a,uint32(b)+152)=bi^bk
*_i64(a,uint32(b)+88)=bj^bk
bl= *_i64(a,uint32(b)+160)
bm= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+256)=c
bn=c&(bm^bl)
*_i64(a,uint32(b)+160)=bl^bn
*_i64(a,uint32(b)+96)=bm^bn
bo= *_i64(a,uint32(b)+168)
bp= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+256)=c
bq=c&(bp^bo)
*_i64(a,uint32(b)+168)=bo^bq
*_i64(a,uint32(b)+104)=bp^bq
br= *_i64(a,uint32(b)+176)
bs= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+256)=c
bt=c&(bs^br)
*_i64(a,uint32(b)+176)=br^bt
*_i64(a,uint32(b)+112)=bs^bt
bu= *_i64(a,uint32(b)+184)
bv= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+256)=c
bw=c&(bv^bu)
*_i64(a,uint32(b)+184)=bu^bw
*_i64(a,uint32(b)+120)=bv^bw
n=b+256
ct=24235248
cY= *(*int64)(unsafe.Add(a,_consts[100]))
cZ= *_i64(a,uint32(t))
w=144115188075855870
P=cY-cZ+w
*_i64(a,uint32(n))=P
c0= *(*int64)(unsafe.Add(a,_consts[101]))
c1= *_i64(a,uint32(t)+8)
Q=c0-c1+w
*_i64(a,uint32(n)+8)=Q
c2= *(*int64)(unsafe.Add(a,_consts[102]))
c3= *_i64(a,uint32(t)+16)
R=c2-c3+w
*_i64(a,uint32(n)+16)=R
c4= *(*int64)(unsafe.Add(a,_consts[103]))
c5= *_i64(a,uint32(t)+24)
S=c4-c5+w
*_i64(a,uint32(n)+24)=S
c6= *(*int64)(unsafe.Add(a,_consts[104]))
c7= *_i64(a,uint32(t)+32)
bx=c6-c7+144115188075855868
*_i64(a,uint32(n)+32)=bx
c8= *(*int64)(unsafe.Add(a,_consts[105]))
c9= *_i64(a,uint32(t)+40)
T=c8-c9+w
*_i64(a,uint32(n)+40)=T
da= *(*int64)(unsafe.Add(a,_consts[106]))
db= *_i64(a,uint32(t)+48)
U=da-db+w
*_i64(a,uint32(n)+48)=U
dc= *_i64(a,uint32(t)+56)
dd= *(*int64)(unsafe.Add(a,_consts[107]))
f=72057594037927935
g=56
by=R&f+int64(uint64(Q)>>(uint(g)%64))
bz=S&f+int64(uint64(R)>>(uint(g)%64))
*_i64(a,uint32(n)+24)=int64(uint64(by)>>(uint(g)%64))+bz&f
bA=Q&f+int64(uint64(P)>>(uint(g)%64))
*_i64(a,uint32(n)+16)=by&f+int64(uint64(bA)>>(uint(g)%64))
bB=U&f+int64(uint64(T)>>(uint(g)%64))
bC=dd-dc+w
bD=int64(uint64(U)>>(uint(g)%64))+bC&f
*_i64(a,uint32(n)+56)=int64(uint64(bB)>>(uint(g)%64))+bD&f
bE=int64(uint64(bC)>>(uint(g)%64))
bF=P&f+bE
*_i64(a,uint32(n)+8)=bA&f+int64(uint64(bF)>>(uint(g)%64))
bG=int64(uint64(bD)>>(uint(g)%64))
*_i64(a,uint32(n))=bG+bF&f
bH=bE+bx
bI=T&f+int64(uint64(bH)>>(uint(g)%64))
*_i64(a,uint32(n)+48)=bB&f+int64(uint64(bI)>>(uint(g)%64))
bJ=bH&f+int64(uint64(S)>>(uint(g)%64))+bG
*_i64(a,uint32(n)+40)=bI&f+int64(uint64(bJ)>>(uint(g)%64))
*_i64(a,uint32(n)+32)=bJ&f+int64(uint64(bz)>>(uint(g)%64))
de= *_i64(a,uint32(b)+192)
df= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+328)=c
h=c^ -1
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+192)=de&h|df&c
dg= *_i64(a,uint32(b)+200)
dh= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+200)=dg&h|dh&c
di= *_i64(a,uint32(b)+208)
dj= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+208)=di&h|dj&c
dk= *_i64(a,uint32(b)+216)
dl= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+216)=dk&h|dl&c
dm= *_i64(a,uint32(b)+224)
dn= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+224)=dm&h|dn&c
do= *_i64(a,uint32(b)+232)
dp= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+232)=do&h|dp&c
dq= *_i64(a,uint32(b)+240)
dr= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+240)=dq&h|dr&c
ds= *_i64(a,uint32(b)+248)
dt= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+328)=h
*_i64(a,uint32(b)+248)=ds&h|dt&c
aP=0
if base.B2i32(y==aP)&base.B2i32(r==18)==aP{goto m
}
u=b- -64
du= *_i64(a,uint32(u))
dv= *_i64(a,uint32(e))
V=du+dv
*_i64(a,uint32(d))=V
dw= *_i64(a,uint32(u)+8)
dx= *_i64(a,uint32(e)+8)
W=dw+dx
*_i64(a,uint32(d)+8)=W
dy= *_i64(a,uint32(u)+16)
dz= *_i64(a,uint32(e)+16)
X=dy+dz
*_i64(a,uint32(d)+16)=X
dA= *_i64(a,uint32(u)+24)
dB= *_i64(a,uint32(e)+24)
Y=dA+dB
*_i64(a,uint32(d)+24)=Y
dC= *_i64(a,uint32(u)+32)
dD= *_i64(a,uint32(e)+32)
bK=dC+dD
*_i64(a,uint32(d)+32)=bK
dE= *_i64(a,uint32(u)+40)
dF= *_i64(a,uint32(e)+40)
Z=dE+dF
*_i64(a,uint32(d)+40)=Z
dG= *_i64(a,uint32(u)+48)
dH= *_i64(a,uint32(e)+48)
aa=dG+dH
*_i64(a,uint32(d)+48)=aa
dI= *_i64(a,uint32(u)+56)
dJ= *_i64(a,uint32(e)+56)
i=72057594037927935
j=56
bL=X&i+int64(uint64(W)>>(uint(j)%64))
bM=Y&i+int64(uint64(X)>>(uint(j)%64))
*_i64(a,uint32(d)+24)=int64(uint64(bL)>>(uint(j)%64))+bM&i
bN=W&i+int64(uint64(V)>>(uint(j)%64))
*_i64(a,uint32(d)+16)=bL&i+int64(uint64(bN)>>(uint(j)%64))
bO=aa&i+int64(uint64(Z)>>(uint(j)%64))
bP=dI+dJ
bQ=int64(uint64(aa)>>(uint(j)%64))+bP&i
*_i64(a,uint32(d)+56)=int64(uint64(bO)>>(uint(j)%64))+bQ&i
bR=int64(uint64(bP)>>(uint(j)%64))
bS=V&i+bR
*_i64(a,uint32(d)+8)=bN&i+int64(uint64(bS)>>(uint(j)%64))
bT=int64(uint64(bQ)>>(uint(j)%64))
*_i64(a,uint32(d))=bT+bS&i
bU=bR+bK
bV=Z&i+int64(uint64(bU)>>(uint(j)%64))
*_i64(a,uint32(d)+48)=bO&i+int64(uint64(bV)>>(uint(j)%64))
bW=bU&i+int64(uint64(Y)>>(uint(j)%64))+bT
*_i64(a,uint32(d)+40)=bV&i+int64(uint64(bW)>>(uint(j)%64))
*_i64(a,uint32(d)+32)=bW&i+int64(uint64(bM)>>(uint(j)%64))
v=b- -64
dK= *_i64(a,uint32(e))
dL= *_i64(a,uint32(v))
x=144115188075855870
ab=dK-dL+x
*_i64(a,uint32(l0))=ab
dM= *_i64(a,uint32(e)+8)
dN= *_i64(a,uint32(v)+8)
ac=dM-dN+x
*_i64(a,uint32(l0)+8)=ac
dO= *_i64(a,uint32(e)+16)
dP= *_i64(a,uint32(v)+16)
ad=dO-dP+x
*_i64(a,uint32(l0)+16)=ad
dQ= *_i64(a,uint32(e)+24)
dR= *_i64(a,uint32(v)+24)
ae=dQ-dR+x
*_i64(a,uint32(l0)+24)=ae
dS= *_i64(a,uint32(e)+32)
dT= *_i64(a,uint32(v)+32)
bX=dS-dT+144115188075855868
*_i64(a,uint32(l0)+32)=bX
dU= *_i64(a,uint32(e)+40)
dV= *_i64(a,uint32(v)+40)
af=dU-dV+x
*_i64(a,uint32(l0)+40)=af
dW= *_i64(a,uint32(e)+48)
dX= *_i64(a,uint32(v)+48)
ag=dW-dX+x
*_i64(a,uint32(l0)+48)=ag
dY= *_i64(a,uint32(v)+56)
dZ= *_i64(a,uint32(e)+56)
k=72057594037927935
l=56
bY=ad&k+int64(uint64(ac)>>(uint(l)%64))
bZ=ae&k+int64(uint64(ad)>>(uint(l)%64))
*_i64(a,uint32(l0)+24)=int64(uint64(bY)>>(uint(l)%64))+bZ&k
b0=ac&k+int64(uint64(ab)>>(uint(l)%64))
*_i64(a,uint32(l0)+16)=bY&k+int64(uint64(b0)>>(uint(l)%64))
b1=ag&k+int64(uint64(af)>>(uint(l)%64))
b2=dZ-dY+x
b3=int64(uint64(ag)>>(uint(l)%64))+b2&k
*_i64(a,uint32(l0)+56)=int64(uint64(b1)>>(uint(l)%64))+b3&k
b4=int64(uint64(b2)>>(uint(l)%64))
b5=ab&k+b4
*_i64(a,uint32(l0)+8)=b0&k+int64(uint64(b5)>>(uint(l)%64))
b6=int64(uint64(b3)>>(uint(l)%64))
*_i64(a,uint32(l0))=b6+b5&k
b7=b4+bX
b8=af&k+int64(uint64(b7)>>(uint(l)%64))
*_i64(a,uint32(l0)+48)=b1&k+int64(uint64(b8)>>(uint(l)%64))
b9=b7&k+int64(uint64(ae)>>(uint(l)%64))+b6
*_i64(a,uint32(l0)+40)=b8&k+int64(uint64(b9)>>(uint(l)%64))
*_i64(a,uint32(l0)+32)=b9&k+int64(uint64(bZ)>>(uint(l)%64))
Fn18313(m,l0+192,d,l0)
a=m.M
d0= *(*int64)(unsafe.Add(a,_consts[108]))
*_i64(a,uint32(s)+56)=d0
d1= *(*int64)(unsafe.Add(a,_consts[109]))
*_i64(a,uint32(s)+48)=d1
d2= *(*int64)(unsafe.Add(a,_consts[110]))
*_i64(a,uint32(s)+40)=d2
d3= *(*int64)(unsafe.Add(a,_consts[111]))
*_i64(a,uint32(s)+32)=d3
d4= *(*int64)(unsafe.Add(a,_consts[112]))
*_i64(a,uint32(s)+24)=d4
d5= *(*int64)(unsafe.Add(a,_consts[113]))
*_i64(a,uint32(s)+16)=d5
d6= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(s)+8)=d6
d7= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(s))=d7
n:aQ=y+1
if aQ!=5{y=aQ
goto f
}
if H!=0{r=H
goto c
}
Fn18832(m,b- -64,192)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn18832(m,b,56)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
m.G0=b+336
return
d:Fn18330(m,l0,l0,0)
a=m.M
goto e
g:cm= *_i32(a,uint32(b+int32(uint32(I)>>3)&536870908))
J=int32(uint32(cm)>>(uint(I)%32))<<4&16|aF
goto h
j:z=0
goto k
m:Fn18332(m,l0,b- -64,base.B2i32(y==4)&base.B2i32(r!=1))
a=m.M
goto n
a:return
}
func Fn19407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,cu,cv,cw,C,cx,c,cy,D,cz,f,cA,g,cB,E,cC int32
var bh,cD,W,l,cE,d,cF,X,cG,cH,cI,cJ,cK,Y,cL,cM int32
var cN,cO,cP,cQ,v,Z,F,cR,cS,cT,w,aa,cU,cV,cW,cX int32
var cY,bi,cZ,c0,c1,c2,x,ab,ac,ad,c3,bj,c4,ae,G,bk int32
var bl,bm,af,bn,bo,ag,ah,bp,bq,ai,aj,br,ak,al,bs,am int32
var an,bt,bu,bv,bw,bx,by,bz,bA,c5,ao,bB,bC,ap,bD,aq int32
var ar,bE,as,at,bF,au,av,bG,bH,aw,y,ax,ay,az,c6,bI int32
var c7,aA,H,bJ,bK,bL,aB,bM,bN,aC,aD,bO,bP,aE,aF,bQ int32
var aG,aH,bR,aI,aJ,bS,bT,bU,bV,bW,bX,bY,bZ,c8,aK,b0 int32
var b1,aL,b2,aM,aN,b3,aO,aP,b4,aQ,aR,b5,b6,aS,I,c9 int32
var da,db,dc,dd,i,de,df,dg,dh,di,dj,dk,dl,dm,dn,do int32
var dp,dq,dr,ds,dt,du,dv,dw,dx,J,dy,K,aT,dz,b7,aU int32
var b8,b9,dA,dB,L,dC,N,aV,dD,ca,aW,cb,cc,dE,dF,dG int32
var dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,h,dU,dV int32
var dW,cd,dX,dY,dZ,d0,n,d1,d2,aX,d3,d4,d5,d6,d7,d8 int32
var d9,ea,eb,ec,ed,e,ee,ef,eg,eh,q,ei,aY,ej,ek,el int32
var em,en,eo,ep,eq,er,j,es,k,et,eu,ev,aZ,z,a0,ew int32
var a1,O,ex,ey,ez,r,eA,eB,a2,eC,eD,eE,eF,eG,eH,eI int32
var eJ,eK,eL,eM,ce,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX int32
var eY,eZ,s,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb,fc int32
var fd,fe,ff,o,fg,a3,A,a4,P,fh,fi,fj,t,fk,fl,fm int32
var fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC int32
var fD,cf,fE,fF,cg,ch,fG,fH,fI,fJ,fK,Q,fL,R,a5,fM int32
var ci,a6,cj,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,B,fX,fY int32
var fZ,f0,f1,f2,f3,f4,u,f5,a7,f6,f7,f8,f9,ga,gb,gc int32
var gd,ge,S,gf,T,a8,gg,ck,a9,cl,b,cm,gh,cn,ba,gi int32
var U,co,V,bb,bc,cp,cq,gj,gk,bd,be,bf,cr,gl,gm,bg int32
var gn,gp,cs,ct int32
var gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF int64
var gG,gH,gI,gJ,gK,gL int64
p=0
cu=m.G0
cv=m.G4
if cu-cv<65536{goto u
}
cw=m.G0
C=cw-16
m.G0=C
Fn17286(m,l3)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
c=Fn17288(m,l3)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
D=Fn17288(m,l3)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
f=Fn17288(m,l3)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
g=Fn17288(m,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if g==0{b=p
goto b
}
E=1
cC= *_i32(a,uint32(l2)+8)
if cC!=E{l=p
goto j
}
bh= *_i32(a,uint32(l2)+72)
if bh==0{goto v
}
cD= *_i32(a,uint32(bh))
W=cD
w:if 4294967293<=uint32(W-4){l=W
goto j
}
b=p
b:if l3!=0{goto x
}
k:m.G0=C+16
return b
u:base.Wasm_trap_unreachable()
for{}
a:return 0
j:cE=int32(*_u8(a,uint32(l2)+88))
if cE&4==0{I=E
goto e
}
d=Fn17308(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if d==0{b=p
goto b
}
X= *_i32(a,uint32(l2)+28)
gq= *_i64(a,uint32(X))
*_i64(a,uint32(d))=gq
gr= *_i64(a,uint32(X)+8)
*_i64(a,uint32(d)+8)=gr
cG= *_i32(a,uint32(X)+16)
cH= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=cG&-4|(cH&1|4)|2
cI= *_i32(a,uint32(l2)+108)
cJ=Fn17376(m,l2+96,cI,d,l3)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ==0{goto l
}
Y= *_i32(a,uint32(l2)+32)
gs= *_i64(a,uint32(Y))
*_i64(a,uint32(d))=gs
gt= *_i64(a,uint32(Y)+8)
*_i64(a,uint32(d)+8)=gt
cL= *_i32(a,uint32(Y)+16)
cM= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=cL&-4|(cM&1|4)|2
cN= *_i32(a,uint32(l2)+108)
cO=Fn17376(m,l2+100,cN,d,l3)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO==0{goto l
}
if l==0{goto y
}
v=p
z:Z= *_i32(a,uint32(l2)+72)
F=0
if Z==F{w=F
goto f
}
if v<0{w=F
goto f
}
cR= *_i32(a,uint32(Z))
if cR<=v{w=F
goto f
}
cS= *_i32(a,uint32(Z)+4)
cT= *_i32(a,uint32(cS+v<<2))
w=cT
f:aa= *_i32(a,uint32(w))
gu= *_i64(a,uint32(aa))
*_i64(a,uint32(d))=gu
gv= *_i64(a,uint32(aa)+8)
*_i64(a,uint32(d)+8)=gv
cU= *_i32(a,uint32(aa)+16)
cV= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=cU&-4|(cV&1|4)|2
cW= *_i32(a,uint32(l2)+108)
cX=Fn17376(m,w+16,cW,d,l3)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto A
}
bi=v+1
if bi!=l{v=bi
goto z
}
y:Fn17307(m,d)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if l!=0{I=E
goto e
}
c1= *_i32(a,uint32(l2)+12)
c2= *_i32(a,uint32(c1)+24)
if c2!=11909{I=E
goto e
}
x= *_i32(a,uint32(l2)+32)
ab=0
ac= *_i32(a,uint32(x)+4)
ad=ac-1
c3=int32(*_u8(a,uint32(x)+16))
if c3&4!=0{goto B
}
if ac==0{goto C
}
c5= *_i32(a,uint32(x))
ao= *_i32(a,uint32(c5+ad<<2))
bB=0
bC=16
ap=int32(uint32(ao)>>(uint(bC)%32))
if ap!=0{goto D
}
bD=bB
E:if ap!=0{goto F
}
aq=ao
G:ar=int32(uint32(aq)>>8)
if ar!=0{goto H
}
bE=0
I:if ar!=0{goto J
}
as=aq
K:at=int32(uint32(as)>>4)
if at!=0{goto L
}
bF=0
M:if at!=0{goto N
}
au=as
O:av=int32(uint32(au)>>2)
if av!=0{goto P
}
bG=0
Q:if av!=0{goto R
}
bH=au
S:aw=ad<<5|base.B2i32(ao!=bB)|bD|bE|bF|bG+base.B2i32(1<uint32(bH))
m:y= *_i32(a,uint32(l2)+28)
ax=0
ay= *_i32(a,uint32(y)+4)
az=ay-1
c6=int32(*_u8(a,uint32(y)+16))
if c6&4!=0{goto T
}
if ay==0{goto U
}
c8= *_i32(a,uint32(y))
aK= *_i32(a,uint32(c8+az<<2))
b0=0
b1=16
aL=int32(uint32(aK)>>(uint(b1)%32))
if aL!=0{goto V
}
b2=b0
W:if aL!=0{goto X
}
aM=aK
Y:aN=int32(uint32(aM)>>8)
if aN!=0{goto Z
}
b3=0
aa:if aN!=0{goto ab
}
aO=aM
ac:aP=int32(uint32(aO)>>4)
if aP!=0{goto ad
}
b4=0
ae:if aP!=0{goto af
}
aQ=aO
ag:aR=int32(uint32(aQ)>>2)
if aR!=0{goto ah
}
b5=0
ai:if aR!=0{goto aj
}
b6=aQ
ak:aS=az<<5|base.B2i32(aK!=b0)|b2|b3|b4|b5+base.B2i32(1<uint32(b6))
n:I=base.B2i32(aw!=aS)
e:c9=int32(*_u8(a,uint32(l2)+88))
if c9&2==0{goto o
}
da= *_i32(a,uint32(l2)+108)
db= *_i32(a,uint32(l2)+16)
dc=Fn17376(m,l2+92,da,db,l3)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if dc!=0{goto o
}
b=0
goto b
v:W= -1
goto w
l:Fn17307(m,d)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
b=p
goto b
A:Fn17307(m,d)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
b=0
goto b
B:bj= *_i32(a,uint32(x)+8)
if 0<bj{goto al
}
bz=ab
am:if ac!=0{goto an
}
bA=0
ao:aw=bA
goto m
al:c4= *_i32(a,uint32(x))
ae=c4
G=ad
bk=ab
bl=bj
bm=ab
ap:if G!=0{goto aq
}
af= -1
ar:bn=0
bo=16
ag= *_i32(a,uint32(ae))
ah=int32(uint32(ag)>>(uint(bo)%32))
if ah!=0{goto as
}
bp=bn
at:bq=0
if ah!=0{goto au
}
ai=ag
av:aj=int32(uint32(ai)>>8)
if aj!=0{goto aw
}
br=bq
ax:if aj!=0{goto ay
}
ak=ai
az:al=int32(uint32(ak)>>4)
if al!=0{goto aA
}
bs=0
aB:if al!=0{goto aC
}
am=ak
aD:an=int32(uint32(am)>>2)
if an!=0{goto aE
}
bt=0
aF:if an!=0{goto aG
}
bu=am
aH:if G!=0{goto aI
}
bv=bp|base.B2i32(ag!=bq)|br|bs|bt+base.B2i32(1<uint32(bu))
aJ:bw=(af^-1)&32+bk+bv
bx=1
by=bl-bx
if by!=0{ae=ae+4
G=G-bx
bk=bw
bl=by
bm=af
goto ap
}
bz=bw
goto am
aq:af=bm
goto ar
as:bp=bo
goto at
au:ai=ah
goto av
aw:br=8
goto ax
ay:ak=aj
goto az
aA:bs=4
goto aB
aC:am=al
goto aD
aE:bt=2
goto aF
aG:bu=an
goto aH
aI:bv=bn
goto aJ
an:bA=bz
goto ao
C:aw=0
goto m
D:bD=bC
goto E
F:aq=ap
goto G
H:bE=8
goto I
J:as=ar
goto K
L:bF=4
goto M
N:au=at
goto O
P:bG=2
goto Q
R:bH=av
goto S
T:bI= *_i32(a,uint32(y)+8)
if 0<bI{goto aK
}
bY=ax
aL:if ay!=0{goto aM
}
bZ=0
aN:aS=bZ
goto n
aK:c7= *_i32(a,uint32(y))
aA=c7
H=az
bJ=ax
bK=bI
bL=ax
aO:if H!=0{goto aP
}
aB= -1
aQ:bM=0
bN=16
aC= *_i32(a,uint32(aA))
aD=int32(uint32(aC)>>(uint(bN)%32))
if aD!=0{goto aR
}
bO=bM
aS:bP=0
if aD!=0{goto aT
}
aE=aC
aU:aF=int32(uint32(aE)>>8)
if aF!=0{goto aV
}
bQ=bP
aW:if aF!=0{goto aX
}
aG=aE
aY:aH=int32(uint32(aG)>>4)
if aH!=0{goto aZ
}
bR=0
a0:if aH!=0{goto a1
}
aI=aG
a2:aJ=int32(uint32(aI)>>2)
if aJ!=0{goto a3
}
bS=0
a4:if aJ!=0{goto a5
}
bT=aI
a6:if H!=0{goto a7
}
bU=bO|base.B2i32(aC!=bP)|bQ|bR|bS+base.B2i32(1<uint32(bT))
a8:bV=(aB^-1)&32+bJ+bU
bW=1
bX=bK-bW
if bX!=0{aA=aA+4
H=H-bW
bJ=bV
bK=bX
bL=aB
goto aO
}
bY=bV
goto aL
aP:aB=bL
goto aQ
aR:bO=bN
goto aS
aT:aE=aD
goto aU
aV:bQ=8
goto aW
aX:aG=aF
goto aY
aZ:bR=4
goto a0
a1:aI=aH
goto a2
a3:bS=2
goto a4
a5:bT=aJ
goto a6
a7:bU=bM
goto a8
aM:bZ=bY
goto aN
U:aS=0
goto n
V:b2=b1
goto W
X:aM=aL
goto Y
Z:b3=8
goto aa
ab:aO=aN
goto ac
ad:b4=4
goto ae
af:aQ=aP
goto ag
ah:b5=2
goto ai
aj:b6=aR
goto ak
o:if I==0{goto a9
}
h=Fn17308(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if h==0{goto ba
}
gw= *_i64(a,uint32(l1))
*_i64(a,uint32(h))=gw
gx= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(h)+8)=gx
dV= *_i32(a,uint32(l1)+16)
dW= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=dV&-4|(dW&1|4)|2
cd=0
dX= *_i32(a,uint32(l2)+32)
dY=Fn17297(m,cd,c,h,dX,l3)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY==0{goto bb
}
n=Fn17308(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if n==0{goto bc
}
aX= *_i32(a,uint32(l2)+40)
gy= *_i64(a,uint32(aX))
*_i64(a,uint32(n))=gy
gz= *_i64(a,uint32(aX)+8)
*_i64(a,uint32(n)+8)=gz
d3= *_i32(a,uint32(aX)+16)
d4= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=d3&-4|(d4&1|4)|2
d5= *_i32(a,uint32(l2)+32)
d6= *_i32(a,uint32(l2)+100)
d7= *_i32(a,uint32(l2)+12)
d8= *_i32(a,uint32(d7)+24)
d9=m.T0[d8].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,f,c,n,d5,l3,d6)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9==0{goto bd
}
Fn17307(m,n)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
e=0
ee= *_i32(a,uint32(l2)+28)
ef=Fn17297(m,e,c,h,ee,l3)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
Fn17307(m,h)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if ef==0{b=e
goto b
}
q=Fn17308(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if q==0{b=e
goto b
}
aY= *_i32(a,uint32(l2)+36)
gA= *_i64(a,uint32(aY))
*_i64(a,uint32(q))=gA
gB= *_i64(a,uint32(aY)+8)
*_i64(a,uint32(q)+8)=gB
ej= *_i32(a,uint32(aY)+16)
ek= *_i32(a,uint32(q)+16)
*_i32(a,uint32(q)+16)=ej&-4|(ek&1|4)|2
el= *_i32(a,uint32(l2)+28)
em= *_i32(a,uint32(l2)+96)
en= *_i32(a,uint32(l2)+12)
eo= *_i32(a,uint32(en)+24)
ep=m.T0[eo].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,c,q,el,l3,em)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn17307(m,q)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if ep==0{b=e
goto b
}
if 0<l{goto be
}
bf:eR=Fn17351(m,l0,l0,f)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR==0{b=e
goto b
}
eT= *_i32(a,uint32(l0)+12)
if eT!=0{goto bg
}
bh:eX= *_i32(a,uint32(l2)+44)
eY=Fn17381(m,c,l0,eX,l3)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{b=e
goto b
}
s=Fn17308(m)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if s==0{b=e
goto b
}
gG= *_i64(a,uint32(c))
*_i64(a,uint32(s))=gG
gH= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=gH
e1= *_i32(a,uint32(c)+16)
e2= *_i32(a,uint32(s)+16)
*_i32(a,uint32(s)+16)=e1&-4|(e2&1|4)|2
e3= *_i32(a,uint32(l2)+28)
e4=Fn17297(m,0,l0,s,e3,l3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
Fn17307(m,s)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e4==0{b=e
goto b
}
e7= *_i32(a,uint32(l0)+12)
if e7!=0{goto bi
}
bj:fb= *_i32(a,uint32(l2)+32)
fc=Fn17381(m,c,l0,fb,l3)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc==0{b=e
goto b
}
fe=Fn17348(m,l0,c,f)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{b=e
goto b
}
if l<=0{goto p
}
o=Fn17308(m)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if o==0{b=e
goto b
}
a3=C+4
A=0
bk:a4= *_i32(a,uint32(l2)+72)
P=0
if a4==P{t=P
goto g
}
if A<0{t=P
goto g
}
fh= *_i32(a,uint32(a4))
if fh<=A{t=P
goto g
}
fi= *_i32(a,uint32(a4)+4)
fj= *_i32(a,uint32(fi+A<<2))
t=fj
g:fk= *_i32(a,uint32(a3))
fl=Fn17351(m,c,fk,l0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if fl==0{goto c
}
fn= *_i32(a,uint32(t)+8)
fo=Fn17381(m,D,c,fn,l3)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo==0{goto c
}
gI= *_i64(a,uint32(D))
*_i64(a,uint32(o))=gI
gJ= *_i64(a,uint32(D)+8)
*_i64(a,uint32(o)+8)=gJ
fq= *_i32(a,uint32(D)+16)
fr= *_i32(a,uint32(o)+16)
*_i32(a,uint32(o)+16)=fq&-4|(fr&1|4)|2
fs= *_i32(a,uint32(t))
ft=Fn17297(m,0,c,o,fs,l3)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft==0{goto c
}
fv= *_i32(a,uint32(c)+12)
if fv!=0{goto bl
}
bm:fz= *_i32(a,uint32(t)+12)
fA=Fn17381(m,c,c,fz,l3)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto c
}
fC=Fn17348(m,l0,l0,c)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if fC==0{goto c
}
cf=A+1
if cf!=l{a3=a3+4
A=cf
goto bk
}
Fn17307(m,o)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
p:cg= *_i32(a,uint32(l2)+20)
if cg==0{goto d
}
ch= *_i32(a,uint32(l2)+16)
if ch==0{goto d
}
fG= *_i32(a,uint32(l2)+12)
fH= *_i32(a,uint32(fG)+24)
if fH==11909{goto bn
}
Q= *_i32(a,uint32(l0)+4)
if 0<Q{goto bo
}
cj=Q
bp:if cj==0{goto bq
}
br:fN= *_i32(a,uint32(l2)+20)
fO= *_i32(a,uint32(l2)+16)
fP= *_i32(a,uint32(l2)+92)
fQ= *_i32(a,uint32(l2)+12)
fR= *_i32(a,uint32(fQ)+24)
fS=m.T0[fR].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,g,l0,fN,fO,l3,fP)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
if fS!=0{goto q
}
b=0
goto b
a9:i=0
de= *_i32(a,uint32(l2)+100)
df=Fn17370(m,f,l1,de,l3)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{b=i
goto b
}
dh= *_i32(a,uint32(l2)+100)
di=Fn17371(m,f,f,dh,l3)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di==0{b=i
goto b
}
dk= *_i32(a,uint32(l2)+96)
dl=Fn17370(m,c,l1,dk,l3)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{b=i
goto b
}
dn= *_i32(a,uint32(l2)+96)
do=Fn17371(m,c,c,dn,l3)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if do==0{b=i
goto b
}
dq= *_i32(a,uint32(l2)+36)
dr= *_i32(a,uint32(l2)+28)
ds= *_i32(a,uint32(l2)+96)
dt= *_i32(a,uint32(l2)+40)
du= *_i32(a,uint32(l2)+32)
dv= *_i32(a,uint32(l2)+100)
dw=Fn17300(m,f,f,dt,du,l3,dv)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw!=0{goto bs
}
b9=0
bt:dA=Fn17300(m,c,c,dq,dr,l3,ds)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=0{goto bu
}
cc=0
bv:if cc==0{b=i
goto b
}
dE= *_i32(a,uint32(l2)+28)
dF=Fn17357(m,c,c,f,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF==0{b=i
goto b
}
dH= *_i32(a,uint32(l2)+96)
dI=Fn17371(m,c,c,dH,l3)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI==0{b=i
goto b
}
dK= *_i32(a,uint32(l2)+44)
dL= *_i32(a,uint32(l2)+96)
dM=Fn17367(m,c,c,dK,dL,l3)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM==0{b=i
goto b
}
dO= *_i32(a,uint32(l2)+32)
dP=Fn17382(m,l0,c,dO,l3)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP==0{b=i
goto b
}
dR= *_i32(a,uint32(l2)+16)
dS=Fn17354(m,l0,l0,f,dR)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=0{goto p
}
b=i
goto b
bs:J= *_i32(a,uint32(f)+4)
if 0<J{goto bw
}
b8=J
bx:if b8==0{goto by
}
bz:b9=1
goto bt
bw:dy= *_i32(a,uint32(f))
K=J
aT=dy+J<<2-4
bA:dz= *_i32(a,uint32(aT))
if dz!=0{aU=K
goto bB
}
b7=1
if b7<K{K=K-b7
aT=aT-4
goto bA
}
aU=0
bB: *_i32(a,uint32(f)+4)=aU
b8=aU
goto bx
by: *_i32(a,uint32(f)+12)=0
goto bz
bu:L= *_i32(a,uint32(c)+4)
if 0<L{goto bC
}
cb=L
bD:if cb==0{goto bE
}
bF:cc=b9
goto bv
bC:dC= *_i32(a,uint32(c))
N=L
aV=dC+L<<2-4
bG:dD= *_i32(a,uint32(aV))
if dD!=0{aW=N
goto bH
}
ca=1
if ca<N{N=N-ca
aV=aV-4
goto bG
}
aW=0
bH: *_i32(a,uint32(c)+4)=aW
cb=aW
goto bD
bE: *_i32(a,uint32(c)+12)=0
goto bF
ba:b=0
goto b
bb:Fn17307(m,h)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
b=cd
goto b
bc:Fn17307(m,h)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
b=0
goto b
bd:Fn17307(m,h)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17307(m,n)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
b=0
goto b
be:j=Fn17308(m)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
k=Fn17308(m)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if k==0{goto r
}
if j==0{goto r
}
aZ=C+4
z=p
bI:a0=Fn17288(m,l3)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(aZ))=a0
if a0==0{goto h
}
a1= *_i32(a,uint32(l2)+72)
O=0
if a1==O{r=O
goto i
}
if z<0{r=O
goto i
}
ex= *_i32(a,uint32(a1))
if ex<=z{r=O
goto i
}
ey= *_i32(a,uint32(a1)+4)
ez= *_i32(a,uint32(ey+z<<2))
r=ez
i:gC= *_i64(a,uint32(l1))
*_i64(a,uint32(k))=gC
gD= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(k)+8)=gD
eA= *_i32(a,uint32(l1)+16)
eB= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=eA&-4|(eB&1|4)|2
a2= *_i32(a,uint32(r)+4)
gE= *_i64(a,uint32(a2))
*_i64(a,uint32(j))=gE
gF= *_i64(a,uint32(a2)+8)
*_i64(a,uint32(j)+8)=gF
eC= *_i32(a,uint32(a2)+16)
eD= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=eC&-4|(eD&1|4)|2
eE= *_i32(a,uint32(r))
eF=Fn17297(m,0,c,k,eE,l3)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if eF==0{goto h
}
eH= *_i32(a,uint32(r))
eI= *_i32(a,uint32(r)+16)
eJ= *_i32(a,uint32(l2)+12)
eK= *_i32(a,uint32(eJ)+24)
eL=m.T0[eK].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,a0,c,j,eH,l3,eI)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL==0{goto h
}
ce=z+1
if ce!=l{aZ=aZ+4
z=ce
goto bI
}
Fn17307(m,k)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17307(m,j)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto bf
r:Fn17307(m,k)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn17307(m,j)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
b=e
goto b
bJ:Fn17307(m,k)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
Fn17307(m,j)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
b=e
goto b
h:goto bJ
bg:eU= *_i32(a,uint32(l2)+28)
eV=Fn17348(m,l0,l0,eU)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{b=e
goto b
}
goto bh
bi:e8= *_i32(a,uint32(l2)+28)
e9=Fn17348(m,l0,l0,e8)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if e9==0{b=e
goto b
}
goto bj
bK:Fn17307(m,o)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
b=0
goto b
c:goto bK
bl:fw= *_i32(a,uint32(t))
fx=Fn17348(m,c,c,fw)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if fx==0{goto c
}
goto bm
d:S= *_i32(a,uint32(l0)+4)
if 0<S{goto bL
}
cl=S
bM:if cl==0{goto bN
}
bO:b=1
goto b
q:fU=Fn17351(m,g,g,l1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if fU==0{goto bP
}
fW= *_i32(a,uint32(g)+4)
if fW==0{goto d
}
B=0
fX= *_i32(a,uint32(l2)+16)
fY=Fn17297(m,B,g,g,fX,l3)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY==0{b=B
goto b
}
f0= *_i32(a,uint32(g)+12)
if f0!=0{goto bQ
}
bR:f4= *_i32(a,uint32(g)+4)
if f4==0{goto d
}
u=Fn17308(m)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if u==0{b=B
goto b
}
a7= *_i32(a,uint32(l2)+24)
gK= *_i64(a,uint32(a7))
*_i64(a,uint32(u))=gK
gL= *_i64(a,uint32(a7)+8)
*_i64(a,uint32(u)+8)=gL
f6= *_i32(a,uint32(a7)+16)
f7= *_i32(a,uint32(u)+16)
*_i32(a,uint32(u)+16)=f6&-4|(f7&1|4)|2
f8= *_i32(a,uint32(l2)+16)
f9= *_i32(a,uint32(l2)+92)
ga= *_i32(a,uint32(l2)+12)
gb= *_i32(a,uint32(ga)+24)
gc=m.T0[gb].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,u,f8,l3,f9)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
Fn17307(m,u)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if gc==0{b=B
goto b
}
goto d
bn:fI= *_i32(a,uint32(l2)+92)
fJ=Fn17299(m,g,l0,cg,ch,l3,fI)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if fJ!=0{goto q
}
b=0
goto b
bo:fL= *_i32(a,uint32(l0))
R=Q
a5=fL+Q<<2-4
bS:fM= *_i32(a,uint32(a5))
if fM!=0{a6=R
goto bT
}
ci=1
if ci<R{R=R-ci
a5=a5-4
goto bS
}
a6=0
bT: *_i32(a,uint32(l0)+4)=a6
cj=a6
goto bp
bq: *_i32(a,uint32(l0)+12)=0
goto br
bP:b=0
goto b
bQ:f1= *_i32(a,uint32(l2)+16)
f2=Fn17348(m,g,g,f1)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if f2==0{b=B
goto b
}
goto bR
bL:gf= *_i32(a,uint32(l0))
T=S
a8=gf+S<<2-4
bU:gg= *_i32(a,uint32(a8))
if gg!=0{a9=T
goto bV
}
ck=1
if ck<T{T=T-ck
a8=a8-4
goto bU
}
a9=0
bV: *_i32(a,uint32(l0)+4)=a9
cl=a9
goto bM
bN: *_i32(a,uint32(l0)+12)=0
goto bO
x:cm= *_i32(a,uint32(l3)+36)
if cm!=0{goto bW
}
gh= *_i32(a,uint32(l3)+24)
cn=gh-1
*_i32(a,uint32(l3)+24)=cn
ba= *_i32(a,uint32(l3)+32)
gi= *_i32(a,uint32(l3)+20)
U= *_i32(a,uint32(gi+cn<<2))
if uint32(ba)<=uint32(U){goto s
}
co= *_i32(a,uint32(l3)+12)
V=ba-U
*_i32(a,uint32(l3)+12)=co-V
bb=1
bc=(co-bb)&15
if V&bb==0{bd=V
be=bc
goto t
}
cp=1
cq=V-cp
if bc!=0{bd=cq
be=bc-cp
goto t
}
gj= *_i32(a,uint32(l3)+4)
gk= *_i32(a,uint32(gj)+320)
*_i32(a,uint32(l3)+4)=gk
bd=cq
be=15
t:if ba==U+bb{goto s
}
bf=be
cr=bd
bX:if bf==0{goto bY
}
bg=bf-1
bZ:if bg!=0{goto b0
}
gn= *_i32(a,uint32(l3)+4)
gp= *_i32(a,uint32(gn)+320)
*_i32(a,uint32(l3)+4)=gp
cs=15
b1:ct=cr-2
if ct!=0{bf=cs
cr=ct
goto bX
}
s: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=U
goto k
bW: *_i32(a,uint32(l3)+36)=cm-1
goto k
bY:gl= *_i32(a,uint32(l3)+4)
gm= *_i32(a,uint32(gl)+320)
*_i32(a,uint32(l3)+4)=gm
bg=15
goto bZ
b0:cs=bg-1
goto b1
}
func Fn19457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,a6,a7,a8,b,a9,ba,ad,bb,ae,z,af,ag,ah,A,ai int32
var aj,bc,bd,ak,al,be,r,bf,B,G,bg,H,bh,am,an,bi int32
var ao,bj,ap,bk,aq,ar,as,I,bl,bm,J,at,K,au,av,i int32
var bn,bo,L,bp,g,bq,br,bs,bt,bu,aw,bv,bw,bx,ax,j int32
var by,bz,bA,N,bB,ay,az,bC,bD,bE,bF,O,h,bG,bH,aA int32
var P,bI,bJ,Q,bK,bL,bM,bN,bO,bP,p,aB,s,c,e,bQ int32
var R,bR,bS,l,bT,aC,aD,bU,bV,aE,bW,C,n,bX,bY,bZ int32
var b0,b1,b2,b3,S,b4,b5,b6,b7,T,aF,b8,b9,aG,ca,t int32
var aH,U,aI,aJ,aK,D,cb,cc,cd,aL,ce,aM,cf,cg,E,V int32
var ch,ci,cj,ck,cl,aN,aO,cm,cn,d,aP,co,W,aQ,cp,cq int32
var X,aR,aS,u,cr,aT,cs,aU,Y,ct,cu,cv,cw,cx,cy,cz int32
var aV,cA,cB,aW,F,v,cC,w,k,o,x,aX,aY,cD,cE,cF int32
var Z,aa,f,cG,aZ,cH,cI,a0,cJ,cK,a1,cL,a2,cM,cN,a3 int32
var cO,ab int32
var ac,a4,cP,cQ,cR,a5,cS,cT,cU,cV,cW,q int64
_,_,_,_,_,_,_,_,_,_=bd,bl,bn,bG,bN,cg,cy,cE,cH,cJ
y=0
a6=m.G0
a7=m.G4
if a6-a7<65536{goto n
}
a8=m.G0
b=a8-384
m.G0=b
ac=0
*_i64(a,uint32(b)+352)=ac
*_i64(a,uint32(b)+344)=ac
*_i64(a,uint32(b)+336)=ac
if l0==0{goto o
}
*_i32(a,uint32(b)+72)=8947381
ae=b+80
z=0
p:af=ae+z
ag=l0+z
ah=int32(*_u8(a,uint32(ag)))
if ah==0{goto q
}
*_u8(a,uint32(af))=uint8(ah)
A=z+1
if 255!=A{z=A
goto p
}
ai=ae+A
aj=l0+A
r:bc=0
*_u8(a,uint32(ai))=uint8(bc)
bd=Fn37997(m,aj)
a=m.M
ak=58
al=Fn37989(m,b+80,ak)
a=m.M
be=int32(*_u8(a,uint32(al)))
if be==ak{goto s
}
r=0
t:if r==0{I=y
goto g
}
bf=0
*_u8(a,uint32(r))=uint8(bf)
B=b+80
G=8947381
u:bg=int32(*_i8(a,uint32(B)))
H=Fn18778(m,bg)
a=m.M
bh=int32(*_i8(a,uint32(G)))
am=Fn18778(m,bh)
a=m.M
if H!=am{ao=am
goto v
}
an=1
bi=int32(*_u8(a,uint32(B)))
if bi!=0{B=B+an
G=G+an
goto u
}
ao=H
v:if H-ao==0{I=y
goto g
}
bj=int32(*_u8(a,uint32(r)+1))
if bj!=47{goto w
}
ap=int32(*_u8(a,uint32(r)+2))
bk=base.B2i32(ap!=47)
if ap!=47{goto x
}
aq=0
y:ar=bk
as=aq
z: *_i32(a,uint32(as+(b+72)))=b+80
I=ar
g:bl=Fn17932(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
J=b+20
at=b+72
K=y
au=I
av=1
A:i= *_i32(a,uint32(at))
bn=Fn17932(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
L=0
bp=m.G0
g=bp-112
m.G0=g
a4=0
*_i64(a,uint32(g)+44)=a4
*_i64(a,uint32(g)+32)=a4
*_i32(a,uint32(g)+8)=i
*_i32(a,uint32(g)+12)=L
bq=Fn19032(m,28164248,11929)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto B
}
C:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9124280,223,8481352)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aw=0
Fn17930(m,44,524303,aw,aw)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
h=L
h:m.G0=g+112
if h!=0{goto D
}
bN=Fn17933(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=m.G0
p=bP-32
m.G0=p
aB=0
*_i32(a,uint32(p)+24)=aB
*_i32(a,uint32(p)+8)=l1
s=m.G0
c=s+ -64
m.G0=c
e=p+8
bQ= *_i32(a,uint32(e))
R=Fn18739(m,bQ,15)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(e))
l=Fn18764(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aC=0
*_i32(a,uint32(c)+60)=aC
if l!=0{goto E
}
aD=aC
F:if aD==0{goto G
}
if l2!=0{goto H
}
C=9844351
I:n=Fn18763(m,l,i)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if n!=0{goto J
}
K:b0= *(*int32)(unsafe.Add(a,_consts[116]))
*_i32(a,uint32(c)+56)=b0
cP= *(*int64)(unsafe.Add(a,_consts[117]))
*_i64(a,uint32(c)+48)=cP
cQ= *(*int64)(unsafe.Add(a,_consts[118]))
*_i64(a,uint32(c)+40)=cQ
cR= *(*int64)(unsafe.Add(a,_consts[119]))
*_i64(a,uint32(c)+32)=cR
*_i32(a,uint32(e)+12)=C
*_i32(a,uint32(e)+8)=i
*_i32(a,uint32(e)+4)=n
b1=int32(*_u8(a,uint32(e)+20))
b2=b1&254
*_u8(a,uint32(e)+20)=uint8(b2)
*_i32(a,uint32(c)+28)=0
b3= *_i32(a,uint32(e))
S=Fn18745(m,b3,22,s+-36,s+-32,e)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(c)+60)=S
if S!=0{goto L
}
aG=n
M:ca=int32(*_u8(a,uint32(e)+20))
t=aG
aH=ca
N:U= *_i32(a,uint32(c)+60)
if i|t==0{d=U
goto b
}
if U!=0{d=U
goto b
}
aI=aH&1
if aI!=0{goto O
}
aJ=9613141
P:if aI!=0{goto Q
}
aK=524556
R:if i==0{goto S
}
V=i
T:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9129079,362,8831448)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(e))
ck=Fn18741(m,cj)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if l2!=0{goto U
}
aN=9338874
V: *_i32(a,uint32(s+-48))=aN
*_i32(a,uint32(c)+12)=t
if V!=0{goto W
}
aO=9338874
X: *_i32(a,uint32(c)+8)=aO
*_i32(a,uint32(c)+4)=ck
*_i32(a,uint32(c))=aJ
Fn17930(m,44,aK,9520571,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(c)+60)
d=cn
b:m.G0=c- -64
aP= *_i32(a,uint32(p)+24)
if aP!=0{goto Y
}
Z:m.G0=p+32
if d==0{goto aa
}
aQ=Fn19475(m,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if aQ==0{goto ab
}
cq= *_i32(a,uint32(aQ)+108)
X=cq
ac:aR= *_i32(a,uint32(d)+100)
if aR==0{goto ad
}
aV=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,X,l0,0,11249,b+336)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if aV!=0{F=aV
v=d
goto c
}
d:Fn19473(m,d)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aW=0
F=aW
v=aW
c:Fn18938(m,b+336)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
w=v
k=F
o=v
x=0
e:aX=0
if base.B2i32(k==aX)&au!=0{at=b+76
K=o
au=aX
av=x
goto A
}
if k==0{goto i
}
if x!=0{goto i
}
if l2==0{goto ae
}
aY=Fn18840(m,l2,9134088,189)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if aY!=0{aa=aY
goto j
}
a0=0
af:cJ=Fn17935(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a1=a0
ag: *_i32(a,uint32(b)+60)=0
q=0
*_i64(a,uint32(b)+52)=q
*_i64(a,uint32(b)+44)=q
*_i64(a,uint32(b)+36)=q
*_i64(a,uint32(b)+28)=q
*_i64(a,uint32(b)+20)=q
*_i64(a,uint32(b)+12)=q
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b))=w
Fn19458(m,b)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
a2=a1
ah:Fn19473(m,o)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn18829(m,a2,9134088,235)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
a3=0
Fn18829(m,a3,9134088,236)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
ab=a3
k:m.G0=b+384
return ab
n:base.Wasm_trap_unreachable()
for{}
o:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9134088,82,8429968)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ad=0
Fn17930(m,44,786690,ad,ad)
a=m.M
bb=m.ExcPending
if bb==0{ab=y
goto k
}
a:return 0
q:ai=af
aj=ag
goto r
s:r=al
goto t
w:ar=1
as=4
goto z
x:aq=4
goto y
ai:bw= *(*int32)(unsafe.Add(a,_consts[120]))
bx= *_i32(a,uint32(bw))
if base.B2i32(bx==1)==0{h=L
goto h
}
ax= *(*int32)(unsafe.Add(a,_consts[121]))
if ax!=0{ay=ax
goto l
}
j=Fn18710(m,11930,11931)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if j!=0{goto aj
}
ak: *(*int32)(unsafe.Add(a,_consts[121]))=j
if j!=0{ay=j
goto l
}
Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9124280,230,8481352)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
N=0
Fn17930(m,44,786691,N,N)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
O=N
m:h=O
goto h
B:bs= *(*int32)(unsafe.Add(a,_consts[122]))
if bs!=0{goto ai
}
goto C
l:az=Fn18716(m,ay,g+8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if az!=0{O=az
goto m
}
Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9124280,234,8481352)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(g))=i
Fn17930(m,44,105,8607854,g)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
O=0
goto m
aj: *_i32(a,uint32(j)+24)=11935
*_i32(a,uint32(j)+20)=11934
*_i32(a,uint32(j)+12)=11932
*_i32(a,uint32(j)+16)=11933
goto ak
D:bG=Fn17935(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aA= *_i32(a,uint32(h)+40)
if aA!=0{goto al
}
Q=0
bK= *_i32(a,uint32(h)+4)
bL=m.T0[bK].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,l0,Q,Q)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
w=h
k=bL
o=K
x=Q
goto e
al:P=0
bI=m.T0[aA].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,h,l0,l1,l2,P,P)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
w=h
k=bI
o=K
x=P
goto e
E:aD=R
goto F
G:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9129079,300,8831448)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aE=0
Fn17930(m,44,524550,aE,aE)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
d=aB
goto b
H:C=l2
goto I
J:bY=Fn19232(m,R,0,n,C,s+-4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{t=n
aH=1
goto N
}
goto K
L:if n==0{goto am
}
T=n
aF=S
an:b8= *_i32(a,uint32(c)+28)
Fn19233(m,R,b8,T,C,aF,11920,11921)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aG=T
goto M
am:b5=Fn18763(m,l,i)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(c)+60)
T=b5
aF=b7
goto an
O:aJ=9844351
goto P
Q:aK=524557
goto R
S:D=0
if l==D{E=D
goto f
}
if t<=0{E=D
goto f
}
cb= *_i32(a,uint32(l)+8)
cc=Fn19030(m,cb)
a=m.M
if cc==0{E=D
goto f
}
cd= *_i32(a,uint32(l)+12)
aL=Fn19453(m,cd,t-1)
a=m.M
if aL!=0{goto ao
}
aM=0
ap:cf= *_i32(a,uint32(l)+8)
cg=Fn19030(m,cf)
a=m.M
E=aM
f:V=E
goto T
ao:ce=Fn19453(m,aL,0)
a=m.M
aM=ce
goto ap
U:aN=l2
goto V
W:aO=V
goto X
Y:Fn19216(m,aP)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto Z
aa:W=0
w=W
k=W
o=W
x=av
goto e
ab:X=0
goto ac
ad:aS= *_i32(a,uint32(d)+64)
if aS==0{goto d
}
u=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,X,l0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if u==0{goto d
}
if l2==0{F=u
v=d
goto c
}
aT=0
if l2==aT{aU=aT
goto aq
}
cs=Fn37997(m,l2)
a=m.M
aU=cs
aq: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=aU
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8594220
Y=b+364
*_i32(a,uint32(Y)+16)=0
a5=0
*_i64(a,uint32(Y)+8)=a5
*_i64(a,uint32(Y))=a5
ct= *_i32(a,uint32(b)+380)
*_i32(a,uint32(J)+16)=ct
cS= *_i64(a,uint32(b)+372)
*_i64(a,uint32(J)+8)=cS
cT= *_i64(a,uint32(b)+364)
*_i64(a,uint32(J))=cT
cu= *_i32(a,uint32(d)+76)
cv=m.T0[cu].(func(*base.Module,int32,int32)int32)(m,u,b)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{F=u
v=d
goto c
}
cx= *_i32(a,uint32(d)+88)
cy=m.T0[cx].(func(*base.Module,int32)int32)(m,u)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto d
j:f=Fn18827(m,64,9134088,190)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if f==0{a0=aa
goto af
}
*_i32(a,uint32(f)+4)=o
*_i32(a,uint32(f)+24)=aa
aZ=0
*_i32(a,uint32(f)+16)=aZ
*_i32(a,uint32(f)+12)=aZ
*_i32(a,uint32(f)+8)=k
*_i32(a,uint32(f))=w
cU= *_i64(a,uint32(b)+336)
*_i64(a,uint32(f)+40)=cU
cV= *_i64(a,uint32(b)+344)
*_i64(a,uint32(f)+48)=cV
cW= *_i64(a,uint32(b)+352)
*_i64(a,uint32(f)+56)=cW
cH=Fn17933(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
ab=f
goto k
i:cE=Fn17935(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Z=0
if k==Z{a2=Z
goto ah
}
a1=Z
goto ag
ae:aa=0
goto j
}
func Fn23032(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,dB,b,Q,dC,dD,bm,R,bn,o,bo,am,bp,bq,an,br int32
var dE,dF,dG,dH,bs,dI,dJ,bt,ao,bu,dK,dL,bv,dM,dN,A int32
var B,d,c,C,dO,bw,ap,dP,bx,dQ,dR,aq,dS,dT,dU,by int32
var S,bz,dV,bA,dW,dX,dY,dZ,d0,bB,d1,bC,d2,bD,bE,d3 int32
var d4,d5,ar,as,d6,at,bF,au,d7,bG,bH,av,d8,aw,T,bI int32
var d9,ea,bJ,eb,ec,ax,bK,ed,ee,ef,bL,bM,bN,U,ay,eg int32
var eh,ei,az,aA,ej,ek,bO,bP,el,em,bQ,aB,bR,en,aC,aD int32
var eo,ep,aE,eq,er,V,W,D,bS,bT,bU,es,bV,aF,E,aG int32
var aH,bW,aI,aJ,bX,aK,bY,F,bZ,b0,b1,et,aL,aM,G,eu int32
var aN,ev,ew,ex,b2,ey,b3,v,b4,ez,eA,eB,p,eC,q,X int32
var eD,eE,eF,i,b5,Y,b6,eG,b7,b8,aO,eH,b9,ca,aP,eI int32
var cb,aQ,eJ,cc,cd,aR,eK,ce,cf,aS,eL,cg,aT,eM,ch,ci int32
var cj,aU,eN,ck,k,l,eO,eP,H,eQ,aV,Z,cl,aW,cm,g int32
var aX,cn,co,cp,cq,cr,cs,ct,cu,cv,eR,cw,eS,aY,aZ,a0 int32
var eT,a1,aa,cx,cy,a2,w,a3,I,cz,a4,cA,cB,ab,ac,cC int32
var cD,eU,cE,eV,eW,eX,cF,ad,ae,cG,cH,cI,eY,r,J,cJ int32
var cK,eZ,e0,e1,a5,e2,e3,cL,cM,e4,e5,e6,e7,e8,e9,fa int32
var fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,cN,cO,fm,fn,fo int32
var fp,cP,a6,fq,fr,fs,cQ,cR,cS,ft,fu,fv,fw,cT,fx,fy int32
var fz,fA,fB,h,j,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM int32
var fN,fO,fP,fQ,fR,fS,cU,fT,cV,fU,fV,fW,fX,fY,cW,cX int32
var a7,af,K,cY,cZ,a8,c0,ag,c1,c2,a9,ah,c3,ba,c4,bb int64
var bc,c5,c6,c7,s,x,bd,c8,c9,da,be,bf,ai,bg,db,dc int64
var n,fZ,f0,f1,f2,dd,de,df,aj,dg,bh,dh,di,t,dj,dk int64
var ak,bi,bj,dl,bk,y,bl,u,dm,dn,z,e,do,L,dp,N int64
var al,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,f,dA,f3,O,f4 int64
var f5 int64
var f6 float64
_,_,_=e5,fN,fP
P=0
dB=m.G0
b=dB-160
m.G0=b
*_i32(a,uint32(b)+152)=P
*_u16(a,uint32(b)+148)=uint16(P)
*_i32(a,uint32(b)+144)=P
*_i32(a,uint32(b)+136)=P
*_i64(a,uint32(b)+128)=0
Q= *_i32(a,uint32(l0))
dC= *_i32(a,uint32(Q)+120)
*_i32(a,uint32(b)+140)=dC
dD= *_i32(a,uint32(Q)+200)
if 2<=dD{goto O
}
dM=int32(*_u16(a,uint32(l0)+16))
if dM!=0{goto P
}
fy=Fn37997(m,l1)
a=m.M
Fn22863(m,b+128,l1,fy&1073741823)
a=m.M
fz=m.ExcPending
if fz!=0{goto b
}
h:fA=int32(*_u8(a,uint32(b)+148))
if fA!=0{goto Q
}
cU= *_i32(a,uint32(b)+132)
if cU==0{goto m
}
fT= *_i32(a,uint32(b)+144)
cV=0
*_u8(a,uint32(cU+fT))=uint8(cV)
fU= *_i32(a,uint32(b)+140)
if fU==cV{goto m
}
fV=int32(*_u8(a,uint32(b)+149))
if fV&4!=0{goto m
}
fW=Fn22875(m,b+128)
a=m.M
fX=m.ExcPending
if fX!=0{goto b
}
cW=fW
R:m.G0=b+160
return cW
O:bm=int32(*_u8(a,uint32(l1)))
if bm==0{goto h
}
R=l1
bn=bm
S:o=1
bo=bn
T:am=R+o
if bo&255==10{goto U
}
bp=int32(*_u8(a,uint32(am)))
if bp!=0{o=o+1
bo=bp
goto T
}
U:bq= *_i32(a,uint32(b)+144)
an=bq+3
br= *_i32(a,uint32(b)+136)
if uint32(br)<=uint32(an){goto V
}
*_i32(a,uint32(b)+144)=an
dH= *_i32(a,uint32(b)+132)
bs=dH+bq
dI=int32(*(*uint8)(unsafe.Add(a,_consts[123])))
*_u8(a,uint32(bs)+2)=uint8(dI)
dJ=int32(*(*uint16)(unsafe.Add(a,_consts[124])))
*_u16(a,uint32(bs))=uint16(dJ)
bt=br
ao=an
W:bu=o+ao
if uint32(bt)<=uint32(bu){goto X
}
*_i32(a,uint32(b)+144)=bu
if o==0{goto u
}
dL= *_i32(a,uint32(b)+132)
base.MemoryCopy(m,dL+ao,R,o)
u:bv=int32(*_u8(a,uint32(am)))
if bv!=0{R=am
bn=bv
goto S
}
goto h
V:Fn22863(m,b+128,9716359,3)
a=m.M
dE=m.ExcPending
if dE==0{dF= *_i32(a,uint32(b)+136)
dG= *_i32(a,uint32(b)+144)
bt=dF
ao=dG
goto W
}
b:return 0
X:Fn22863(m,b+128,R,o)
a=m.M
dK=m.ExcPending
if dK!=0{goto b
}
goto u
P:dN=int32(*_u8(a,uint32(l1)))
if dN==0{goto h
}
A=l1
B=1
Y:d=A
a7=0
Z:c=b+156
af=0
K=1
C=int32(*_u8(a,uint32(d)))
dO=int32(*_u8(a,uint32(C)+uint32(_consts[125])))
switch dO{case 0:goto aa
case 1:goto ab
case 2,27:t=K
goto g
case 3:goto v
case 4,5:goto ac
case 6:goto ad
case 7:goto ae
case 8:goto af
case 9:goto ag
case 10:goto ah
case 11:goto ai
case 12:goto aj
case 13:goto ak
case 14:goto al
case 15:goto am
case 16:goto an
case 17:goto ao
case 18:goto ap
case 19:goto aq
case 20:goto ar
case 21:goto as
case 22:goto at
case 23:goto au
case 24:goto av
case 25:goto aw
case 26:goto ax
default:case 29:goto ay
case 30:goto az
}
*_i32(a,uint32(c))=186
c:z=1
i:e=z
a:ex= *_i32(a,uint32(b)+156)
if ex==157{L=e
dp=a7
goto aA
}
do=e+a7
b2=d+base.I32_wrap_i64(e)
ey=int32(*_u8(a,uint32(b2)))
if ey!=0{d=b2
a7=do
goto Z
}
L=0
dp=do
aA:b3= *_i32(a,uint32(b)+144)
v=base.I32_wrap_i64(dp)
b4=b3+v
ez= *_i32(a,uint32(b)+136)
if uint32(ez)<=uint32(b4){goto aB
}
if v==0{goto p
}
*_i32(a,uint32(b)+144)=b4
if v==0{goto p
}
eB= *_i32(a,uint32(b)+132)
base.MemoryCopy(m,eB+b3,A,v)
p:if L==0{goto h
}
p=A+v
eC=int32(*_u8(a,uint32(p)))
if eC==63{goto aC
}
aY=0
aZ= *_i32(a,uint32(l0)+128)
if aZ==aY{ad=aY
goto w
}
a0=base.I32_wrap_i64(L)
eT= *_i32(a,uint32(aZ)+4)
a1=2
aD:aa=aZ+a1<<2
cx=aa+8
if a0==0{goto aE
}
cy=int32(*_u8(a,uint32(cx)))
if cy==0{goto aF
}
a2=aa+9
w=p
a3=a0-1
I=cy
aG:cz=int32(*_u8(a,uint32(w)))
if I!=cz{ab=w
ac=I
goto q
}
if cz==0{ab=w
ac=I
goto q
}
if a3==0{ab=w
ac=I
goto q
}
a4=1
cA=w+a4
cB=int32(*_u8(a,uint32(a2)))
if cB!=0{a2=a2+a4
w=cA
a3=a3-a4
I=cB
goto aG
}
ab=cA
ac=0
q:cC=ab
cD=ac
aH:eU=int32(*_u8(a,uint32(cC)))
cE=cD-eU
aI:if cE!=0{goto x
}
eV=int32(*_u8(a,uint32(cx+a0)))
if eV!=0{goto x
}
eW= *_i32(a,uint32(aa))
ad=eW
w: *_i32(a,uint32(b)+152)=ad
ae=ad
y:cG=1
cH=ae+cG
cI=p+base.I32_wrap_i64(L)
eY= *_i32(a,uint32(l0)+100)
r=eY+ae*40
J=int32(*_u16(a,uint32(r-24)))
if J&cG!=0{goto aJ
}
a5=r-40
if J&36!=0{goto aK
}
if J&8!=0{goto aL
}
if J&2!=0{goto aM
}
if J&1024!=0{goto aN
}
cN= *_i32(a,uint32(b)+144)
cO=cN+2
fm= *_i32(a,uint32(b)+136)
if uint32(fm)<=uint32(cO){goto aO
}
*_i32(a,uint32(b)+144)=cO
fo= *_i32(a,uint32(b)+132)
fp=10104
*_u16(a,uint32(fo+cN))=uint16(fp)
aP:cP= *_i32(a,uint32(r-28))
if 0<cP{goto aQ
}
aR:cR= *_i32(a,uint32(b)+144)
cS=cR+1
ft= *_i32(a,uint32(b)+136)
if uint32(ft)<=uint32(cS){goto aS
}
*_i32(a,uint32(b)+144)=cS
fv= *_i32(a,uint32(b)+132)
fw=39
*_u8(a,uint32(fv+cR))=uint8(fw)
e:if B<cH{goto aT
}
cT=B
aU:fx=int32(*_u8(a,uint32(cI)))
if fx!=0{A=cI
B=cT
goto Y
}
goto h
j:eu=int32(*_u8(a,uint32(G&255)+uint32(_consts[126])))
if eu&70==0{z=u
goto i
}
*_i32(a,uint32(c))=186
aN=base.I32_wrap_i64(u)+d+1
dm=u
aV:dn=dm+1
ev=int32(*_u8(a,uint32(aN)))
ew=int32(*_u8(a,uint32(ev)+uint32(_consts[126])))
if ew&70!=0{aN=aN+1
dm=dn
goto aV
}
z=dn
goto i
r:V=0
ak=af
W=bE
D=bD
aW:if uint32((W-58)&255)<=245{goto aX
}
bU=D
aY:es=int32(*_u8(a,uint32(V+(d+1))))
V=V+1
ak=ak+1
W=es
D=bU
goto aW
g:aE=d+base.I32_wrap_i64(t)
dj=t-1
aZ:dk=dj+1
eq=int32(*_u8(a,uint32(aE)))
er=int32(*_u8(a,uint32(eq)+uint32(_consts[126])))
if er&70!=0{aE=aE+1
dj=dk
goto aZ
}
*_i32(a,uint32(c))=60
e=dk
goto a
z: *_i32(a,uint32(c))=110
goto c
ay: *_i32(a,uint32(c))=186
e=0
goto a
az:eo=int32(*_u8(a,uint32(d)+1))
if eo!=187{t=K
goto g
}
ep=int32(*_u8(a,uint32(d)+2))
if ep!=191{t=K
goto g
}
*_i32(a,uint32(c))=184
e=3
goto a
aa:em=int32(*_u8(a,uint32(d)+1))
if em!=39{t=K
goto g
}
*_i32(a,uint32(c))=155
bQ=d+1
df=1
a0:aj=df+1
aB=bQ+1
bR=int32(*_u8(a,uint32(aB)))
en=int32(*_u8(a,uint32(bR)+uint32(_consts[126])))
if en&8!=0{bQ=aB
df=aj
goto a0
}
if bR==39{goto a1
}
a2: *_i32(a,uint32(c))=186
aC=aB
bh=aj
a3:aD=int32(*_u8(a,uint32(aC)))
if aD==0{goto A
}
if aD==39{goto A
}
aC=aC+1
bh=bh+1
goto a3
ab:eb=int32(*_u8(a,uint32(d)+1))
ec=int32(*_u8(a,uint32(eb)+uint32(_consts[125])))
if 2<uint32(ec){t=K
goto g
}
ax=d+2
dc=1
a4:n=dc+1
bK=int32(*_u8(a,uint32(ax)))
ed=int32(*_u8(a,uint32(bK)+uint32(_consts[125])))
if uint32(ed)<3{ax=ax+1
dc=n
goto a4
}
ee=int32(*_u8(a,uint32(bK)+uint32(_consts[126])))
if ee&70!=0{goto a5
}
*_i32(a,uint32(c))=60
ef=int32(*_u8(a,uint32(d+base.I32_wrap_i64(n)-1)))
fZ=int64(*_u8(a,uint32(ef)+uint32(_consts[127])))
bL=int32(*_u8(a,uint32(d)))
f0=int64(*_u8(a,uint32(bL)+uint32(_consts[127])))
f1=base.I64_rem_s(n^(fZ*3^f0<<2),int64(127))
bM=int32(*_u8(a,uint32(base.I32_wrap_i64(f1))+uint32(_consts[128])))
if bM!=0{goto a6
}
B:e=n
goto a
ac: *_i32(a,uint32(c))=157
bG=int32(*_u8(a,uint32(d)+1))
if bG==0{goto a7
}
bH=bG
s=1
x=af
a8:av=bH&255
d8=int32(*_u8(a,uint32(av)+uint32(_consts[126])))
if d8&70!=0{goto a9
}
if av!=40{goto C
}
if x<=0{goto C
}
aw=d+base.I32_wrap_i64(s)+1
bd=s+1
ba:T=int32(*_u8(a,uint32(aw)))
if T==0{goto bb
}
c8=bd+1
if T!=41{goto bc
}
bd:if T==41{z=c8
goto i
}
bb: *_i32(a,uint32(c))=186
e=bd
goto a
ad: *_i32(a,uint32(c))=157
au=d+1
c6=af
be:c7=c6+1
d7=int32(*_u8(a,uint32(au)))
if 246<=uint32((d7-58)&255){au=au+1
c6=c7
goto be
}
z=c7
goto i
bf:at=d+1
bc=1
bg:bF=int32(*_u8(a,uint32(at)))
if bF==0{goto bh
}
c5=bc+1
if bF!=93{at=at+1
bc=c5
goto bg
}
*_i32(a,uint32(c))=60
e=c5
goto a
v:bD=156
*_i32(a,uint32(c))=bD
bE=int32(*_u8(a,uint32(d)))
if bE!=48{goto r
}
d3=int32(*_u8(a,uint32(d)+1))
if d3|32!=120{goto r
}
d4=int32(*_u8(a,uint32(d)+2))
d5=int32(*_u8(a,uint32(d4)+uint32(_consts[126])))
if d5&8==0{goto r
}
ar=d+3
bb=3
bi:as=int32(*_u8(a,uint32(ar)))
d6=int32(*_u8(a,uint32(as)+uint32(_consts[126])))
if d6&8==0{goto bj
}
bk:ar=ar+1
bb=bb+1
goto bi
ax:d2=int32(*_u8(a,uint32(d)+1))
if 245<uint32((d2-58)&255){goto v
}
*_i32(a,uint32(c))=142
goto c
bl:if C==39{goto bm
}
*_i32(a,uint32(c))=60
e=ah
goto a
D: *_i32(a,uint32(c))=186
e=c4
goto a
bn:a9=1
bB=bw
bo:if C==bB&255{goto bp
}
c3=a9
bq:ba=c3+1
bC=int32(*_u8(a,uint32(d+base.I32_wrap_i64(ba))))
if bC!=0{a9=ba
bB=bC
goto bo
}
c4=ba
goto D
aw: *_i32(a,uint32(c))=115
goto c
av: *_i32(a,uint32(c))=103
goto c
au: *_i32(a,uint32(c))=25
goto c
ah:d0=int32(*_u8(a,uint32(d)+1))
if d0!=124{goto br
}
*_i32(a,uint32(c))=112
e=2
goto a
am:dZ=int32(*_u8(a,uint32(d)+1))
if dZ!=61{goto bs
}
*_i32(a,uint32(c))=53
e=2
goto a
ak:dY=int32(*_u8(a,uint32(d)+1))
switch dY-61{case 0:goto bt
case 1:goto bu
default:}
*_i32(a,uint32(c))=55
goto c
aj:dX=int32(*_u8(a,uint32(d)+1))
switch dX-60{case 0:goto bv
case 1:goto bw
case 2:goto bx
default:}
*_i32(a,uint32(c))=57
goto c
al: *_i32(a,uint32(c))=54
dW=int32(*_u8(a,uint32(d)+1))
if dW==61{goto by
}
c2=1
bz:e=c2
goto a
at: *_i32(a,uint32(c))=111
goto c
an:dU=int32(*_u8(a,uint32(d)+1))
if dU!=42{goto z
}
by=int32(*_u8(a,uint32(d)+2))
if by==0{goto z
}
S=d+3
ag=3
bz=by
bA:if bz&255==42{goto bB
}
bC:bA=int32(*_u8(a,uint32(S)))
if bA==0{c1=ag
goto E
}
S=S+1
ag=ag+1
bz=bA
goto bA
as: *_i32(a,uint32(c))=109
goto c
ar: *_i32(a,uint32(c))=107
goto c
aq: *_i32(a,uint32(c))=1
goto c
ap: *_i32(a,uint32(c))=23
goto c
ao: *_i32(a,uint32(c))=22
goto c
ai:dR=int32(*_u8(a,uint32(d)+1))
switch dR-45{case 0:goto bD
default:case 17:goto bE
}
*_i32(a,uint32(c))=108
goto c
ae:ap=d+1
cY=af
bF:cZ=cY+1
dP=int32(*_u8(a,uint32(ap)))
bx=1
dQ=int32(*_u8(a,uint32(dP)+uint32(_consts[126])))
if dQ&bx!=0{ap=ap+bx
cY=cZ
goto bF
}
*_i32(a,uint32(c))=184
e=cZ
goto a
af:bw=int32(*_u8(a,uint32(d)+1))
if bw!=0{goto bn
}
c4=1
goto D
ag:if C!=93{goto bf
}
*_i32(a,uint32(c))=60
e=1
goto a
bE: *_i32(a,uint32(c))=113
dT=int32(*_u8(a,uint32(d)+2))
if dT==62{goto bG
}
c0=2
bH:e=c0
goto a
bD:aq=d+2
a8=2
bI:dS=int32(*_u8(a,uint32(aq)))
switch dS{case 0,10:goto bJ
default:}
aq=aq+1
a8=a8+1
goto bI
bJ: *_i32(a,uint32(c))=185
e=a8
goto a
bG:c0=3
goto bH
E: *_i32(a,uint32(c))=185
e=c1
goto a
bK:c1=ag+1
goto E
bB:dV=int32(*_u8(a,uint32(S)))
if dV==47{goto bK
}
goto bC
by:c2=2
goto bz
bv: *_i32(a,uint32(c))=105
e=2
goto a
bx: *_i32(a,uint32(c))=53
e=2
goto a
bw: *_i32(a,uint32(c))=56
e=2
goto a
bu: *_i32(a,uint32(c))=106
e=2
goto a
bt: *_i32(a,uint32(c))=58
e=2
goto a
bs: *_i32(a,uint32(c))=186
goto c
br: *_i32(a,uint32(c))=104
goto c
bp:ah=a9+1
d1=int32(*_u8(a,uint32(d+base.I32_wrap_i64(ah))))
if d1!=C{goto bl
}
c3=ah
goto bq
bm: *_i32(a,uint32(c))=118
e=ah
goto a
bj:if as!=95{u=bb
G=as
goto j
}
*_i32(a,uint32(c))=183
goto bk
bh: *_i32(a,uint32(c))=186
e=bc
goto a
F: *_i32(a,uint32(c))=186
e=db
goto a
a7:db=1
goto F
bL:if bg!=0{z=ai
goto i
}
db=ai
goto F
s:goto bL
G:bf=da+1
bJ=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bf))))
if bJ!=0{bH=bJ
s=bf
x=be
goto a8
}
ai=bf
bg=be
goto s
a9:da=s
be=x+1
goto G
C:if av!=58{ai=s
bg=x
goto s
}
c9=s+1
ea=int32(*_u8(a,uint32(d+base.I32_wrap_i64(c9))))
if ea!=58{ai=s
bg=x
goto s
}
da=c9
be=x
goto G
bc:bI=1
d9=int32(*_u8(a,uint32(T)+uint32(_consts[126])))
if d9&bI==0{aw=aw+bI
bd=c8
goto ba
}
goto bd
a5:t=n+1
goto g
H:el=int32(*_u8(a,uint32(U)+uint32(_consts[129])))
*_i32(a,uint32(c))=el
goto B
a6:bN=bM
bM:U=bN&255
f2=int64(*_u8(a,uint32(U)+uint32(_consts[130])))
if n!=f2{goto n
}
ay=int32(*_u16(a,uint32(U<<1)+uint32(_consts[131])))
eg=int32(*_u8(a,uint32(ay)+uint32(_consts[132])))
if bL&223!=eg{goto n
}
eh=int32(*_u8(a,uint32(ay)+uint32(_consts[133])))
ei=int32(*_u8(a,uint32(d)+1))
if eh!=ei&223{goto n
}
if n<3{goto H
}
dd=n-2
az=d+2
aA=ay+24560834
bN:ej=int32(*_u8(a,uint32(aA)))
ek=int32(*_u8(a,uint32(az)))
if ej!=ek&223{goto n
}
bO=1
de=dd-1
if de!=0{dd=de
az=az+bO
aA=aA+bO
goto bN
}
goto H
n:bP=int32(*_u8(a,uint32(U)+uint32(_consts[134])))
if bP!=0{bN=bP
goto bM
}
goto B
I:e=di+dh
goto a
a1:dg=1
if aj&dg==0{dh=aj
di=dg
goto I
}
goto a2
bO:dh=bh
di=base.I64_extend_i32_u(base.B2i32(aD!=0))
goto I
A:goto bO
J:if(F|32)&255!=101{u=y
G=F
goto j
}
b0=d+bY
b1=int32(*_u8(a,uint32(b0+1)))
if uint32((b1-58)&255)<=245{goto bP
}
bQ:if bZ==156{goto bR
}
bS:aL=base.I32_wrap_i64(y)+d+2
bl=y+2
bT:aM=int32(*_u8(a,uint32(aL)))
if uint32((aM-58)&255)<=245{goto bU
}
bV:aL=aL+1
bl=bl+1
goto bT
K:E=bV
bj=ak
aH=154
aI=D
aF=E
bi=bj
aG=aH
bW=aI
L:if aF==0{goto bW
}
aJ=base.I32_wrap_i64(bi)
dl=bi
bX:bX=aJ+1
bk=dl+1
aK=int32(*_u8(a,uint32(aJ+(d+1))))
if 245<uint32((aK-58)&255){aJ=bX
dl=bk
goto bX
}
if aK&255!=95{bY=bX
y=bk
F=aK
bZ=bW
goto J
}
E=0
bj=bk
aH=183
aF=E
bi=bj
aG=aH
goto L
bY:bV=1
goto K
aX:bS=W&255
if bS==95{bT=183
*_i32(a,uint32(c))=bT
bU=bT
goto aY
}
if bS!=46{bY=V
y=ak
F=W
bZ=D
goto J
}
if D!=156{goto bY
}
bV=0
goto K
bW: *_i32(a,uint32(c))=aG
E=1
aI=aG
aF=E
bW=aI
goto L
bP:switch b1-43{case 0,2:default:u=y
G=F
goto j
}
et=int32(*_u8(a,uint32(b0+2)))
if uint32((et-58)&255)<246{u=y
G=F
goto j
}
goto bQ
bR: *_i32(a,uint32(c))=154
goto bS
bU:if aM&255==95{*_i32(a,uint32(c))=183
goto bV
}
u=bl
G=aM
goto j
aB:Fn22863(m,b+128,A,v)
a=m.M
eA=m.ExcPending
if eA!=0{goto b
}
goto p
aC:if!(2<=L){*_i32(a,uint32(b)+152)=B
ae=B
goto y
}
q=p+1
N=0
X=int32(*_u8(a,uint32(q)))
if X==45{goto bZ
}
switch X-43{case 0:goto b0
default:aV=q
Z=X
dq=N
case 5:goto b1
}
b2:if uint32((Z-58)&255)<246{goto k
}
if Z&255==48{goto b3
}
g=aV
aX=Z
b4:if 10<=uint32((aX-48)&255){f=N
goto d
}
dr=base.I64_extend_i32_u(aX)&15
cn=int32(*_u8(a,uint32(g)+1))
if 9<uint32((cn-48)&255){f=dr
goto d
}
ds=dr*10+base.I64_extend_i32_u(cn)&15
co=int32(*_u8(a,uint32(g)+2))
if 9<uint32((co-48)&255){f=ds
goto d
}
dt=ds*10+base.I64_extend_i32_u(co)&15
cp=int32(*_u8(a,uint32(g)+3))
if 9<uint32((cp-48)&255){f=dt
goto d
}
du=dt*10+base.I64_extend_i32_u(cp)&15
cq=int32(*_u8(a,uint32(g)+4))
if 9<uint32((cq-48)&255){f=du
goto d
}
dv=du*10+base.I64_extend_i32_u(cq)&15
cr=int32(*_u8(a,uint32(g)+5))
if 9<uint32((cr-48)&255){f=dv
goto d
}
dw=dv*10+base.I64_extend_i32_u(cr)&15
cs=int32(*_u8(a,uint32(g)+6))
if 9<uint32((cs-48)&255){f=dw
goto d
}
dx=dw*10+base.I64_extend_i32_u(cs)&15
ct=int32(*_u8(a,uint32(g)+7))
if 9<uint32((ct-48)&255){f=dx
goto d
}
dy=dx*10+base.I64_extend_i32_u(ct)&15
cu=int32(*_u8(a,uint32(g)+8))
if 9<uint32((cu-48)&255){f=dy
goto d
}
dz=dy*10+base.I64_extend_i32_u(cu)&15
cv=int32(*_u8(a,uint32(g)+9))
if 9<uint32((cv-48)&255){f=dz
goto d
}
eR=int32(*_u8(a,uint32(g)+10))
if uint32((eR-48)&255)<10{goto k
}
f=dz*10+base.I64_extend_i32_u(cv)&15
d:if 2147483647<f+dq{goto k
}
if X==45{goto b5
}
dA=f
b6:cw=base.I32_wrap_i64(dA)
b7: *_i32(a,uint32(b+152))=cw
k:eS= *_i32(a,uint32(b)+152)
ae=eS
goto y
o:eQ=int32(*_u8(a,uint32(H)))
aV=H
Z=eQ
dq=al
goto b2
bZ:H=p+2
al= -1
goto o
b0:H=p+2
al=N
goto o
b1:eD=int32(*_u8(a,uint32(q)+1))
if eD|32!=120{H=q
al=N
goto o
}
eE=int32(*_u8(a,uint32(q)+2))
eF=int32(*_u8(a,uint32(eE)+uint32(_consts[126])))
if eF&8==0{H=q
al=N
goto o
}
i=q
b8:b5=i+1
Y=int32(*_u8(a,uint32(i+2)))
if Y==48{i=b5
goto b8
}
b6=0
eG=int32(*_u8(a,uint32(Y)+uint32(_consts[126])))
if eG&8==b6{k=b6
l=0
goto f
}
b7=1
b8=(int32(uint32(base.I32_extend8_s(Y<<(uint(b7)%32)))>>7)&9+Y)&15
aO=int32(*_u8(a,uint32(i+3)))
eH=int32(*_u8(a,uint32(aO)+uint32(_consts[126])))
if eH&8==0{k=b8
l=b7
goto f
}
b9=4
ca=(int32(uint32(base.I32_extend8_s(aO<<1))>>7)&9+aO)&15|b8<<(uint(b9)%32)
aP=int32(*_u8(a,uint32(i+b9)))
eI=int32(*_u8(a,uint32(aP)+uint32(_consts[126])))
if eI&8==0{goto b9
}
cb=(int32(uint32(base.I32_extend8_s(aP<<1))>>7)&9+aP)&15|ca<<4
aQ=int32(*_u8(a,uint32(i+5)))
eJ=int32(*_u8(a,uint32(aQ)+uint32(_consts[126])))
if eJ&8==0{k=cb
l=3
goto f
}
cc=4
cd=(int32(uint32(base.I32_extend8_s(aQ<<1))>>7)&9+aQ)&15|cb<<(uint(cc)%32)
aR=int32(*_u8(a,uint32(i+6)))
eK=int32(*_u8(a,uint32(aR)+uint32(_consts[126])))
if eK&8==0{k=cd
l=cc
goto f
}
ce=7
cf=(int32(uint32(base.I32_extend8_s(aR<<1))>>(uint(ce)%32))&9+aR)&15|cd<<4
aS=int32(*_u8(a,uint32(i+ce)))
eL=int32(*_u8(a,uint32(aS)+uint32(_consts[126])))
if eL&8==0{goto ca
}
cg=(int32(uint32(base.I32_extend8_s(aS<<1))>>7)&9+aS)&15|cf<<4
cX=8
aT=int32(*_u8(a,uint32(i+cX)))
eM=int32(*_u8(a,uint32(aT)+uint32(_consts[126])))
if eM&cX==0{k=cg
l=6
goto f
}
ch=7
ci=9
cj=(int32(uint32(base.I32_extend8_s(aT<<1))>>(uint(ch)%32))&ci+aT)&15|cg<<4
aU=int32(*_u8(a,uint32(i+ci)))
eN=int32(*_u8(a,uint32(aU)+uint32(_consts[126])))
if eN&8==0{k=cj
l=ch
goto f
}
ck=cj<<4
if ck<0{goto k
}
k=ck|(int32(uint32(base.I32_extend8_s(aU<<1))>>7)&9+aU)&15
l=8
f:eO=int32(*_u8(a,uint32(b5+l+1)))
eP=int32(*_u8(a,uint32(eO)+uint32(_consts[126])))
if eP&8==0{cw=k
goto b7
}
goto k
b9:k=ca
l=2
goto f
ca:k=cf
l=5
goto f
b3:cl=aV
cb:aW=cl+1
cm=int32(*_u8(a,uint32(aW)))
if cm==48{cl=aW
goto cb
}
g=aW
aX=cm
goto b4
b5:dA=0-f
goto b6
cc:ad=aY
goto w
x:eX= *_i32(a,uint32(aa+4))
cF=eX+a1
if cF<eT{a1=cF
goto aD
}
goto cc
aE:cE=0
goto aI
aF:cC=p
cD=0
goto aH
aJ:cJ= *_i32(a,uint32(b)+144)
cK=cJ+4
eZ= *_i32(a,uint32(b)+136)
if!(uint32(eZ)<=uint32(cK)){*_i32(a,uint32(b)+144)=cK
e1= *_i32(a,uint32(b)+132)
*_i32(a,uint32(e1+cJ))=1280070990
goto e
}
Fn22863(m,b+128,9260975,4)
a=m.M
e0=m.ExcPending
if e0!=0{goto b
}
goto e
aK:f3= *_i64(a,uint32(a5))
*_i64(a,uint32(b)+80)=f3
Fn22868(m,b+128,9012999,b+80)
a=m.M
e2=m.ExcPending
if e2!=0{goto b
}
goto e
aL:f6= *_f64(a,uint32(a5))
*_f64(a,uint32(b)+64)=f6
Fn22868(m,b+128,8863021,b- -64)
a=m.M
e3=m.ExcPending
if e3!=0{goto b
}
goto e
aM:cL=r-32
cM=int32(*_u8(a,uint32(Q)+84))
if cM!=1{goto cd
}
fh= *_i32(a,uint32(r-28))
fi= *_i32(a,uint32(cL))
*_i32(a,uint32(b)+36)=fi
*_i32(a,uint32(b)+32)=fh
Fn22868(m,b+128,9572029,b+32)
a=m.M
fj=m.ExcPending
if fj!=0{goto b
}
goto e
cd:O=0
*_i64(a,uint32(b)+104)=O
*_i64(a,uint32(b)+120)=O
*_i64(a,uint32(b)+112)=O
*_i64(a,uint32(b)+96)=O
*_i64(a,uint32(b)+88)=O
*_i32(a,uint32(b)+108)=Q
e4= *_i32(a,uint32(cL))
f4=int64(*_i32(a,uint32(r-28)))
e5=Fn22917(m,b+88,e4,f4,cM,0)
a=m.M
e6=m.ExcPending
if e6!=0{goto b
}
e7=int32(*_u8(a,uint32(b)+104))
if e7&2==0{goto ce
}
e9=int32(*_u8(a,uint32(b)+106))
if e9==1{goto t
}
fa=Fn22994(m,b+88,1)
a=m.M
fb=m.ExcPending
if fb!=0{goto b
}
if fa!=7{goto t
}
*_i32(a,uint32(b)+136)=0
fc=7
*_u8(a,uint32(b)+148)=uint8(fc)
t:f5= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+48)=base.I64_rotl(f5,int64(32))
Fn22868(m,b+128,9572029,b+48)
a=m.M
fd=m.ExcPending
if fd!=0{goto b
}
fe=int32(*_u8(a,uint32(b)+105))
if fe&144==0{goto cf
}
cg:Fn22978(m,b+88)
a=m.M
fg=m.ExcPending
if fg!=0{goto b
}
goto e
ce:e8=1
*_u8(a,uint32(b)+106)=uint8(e8)
goto t
cf:ff= *_i32(a,uint32(b)+112)
if ff==0{goto e
}
goto cg
aN:fk= *_i32(a,uint32(a5))
*_i32(a,uint32(b)+16)=fk
Fn22868(m,b+128,9535336,b+16)
a=m.M
fl=m.ExcPending
if fl!=0{goto b
}
goto e
aO:Fn22863(m,b+128,9561172,2)
a=m.M
fn=m.ExcPending
if fn!=0{goto b
}
goto aP
aQ:a6=0
ch:fq= *_i32(a,uint32(r-32))
fr=int32(*_u8(a,uint32(fq+a6)))
*_i32(a,uint32(b))=fr
Fn22868(m,b+128,8432604,b)
a=m.M
fs=m.ExcPending
if fs!=0{goto b
}
cQ=a6+1
if cP!=cQ{a6=cQ
goto ch
}
goto aR
aS:Fn22863(m,b+128,9582284,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto b
}
goto e
aT:cT=cH
goto aU
m:fY= *_i32(a,uint32(b)+132)
cW=fY
goto R
Q:fB=int32(*_u8(a,uint32(b)+149))
if fB&4==0{goto l
}
h= *_i32(a,uint32(b)+132)
if h==0{goto l
}
j= *_i32(a,uint32(b)+128)
if j==0{goto M
}
fC= *_i32(a,uint32(j)+356)
if uint32(fC)<=uint32(h){goto N
}
fD= *_i32(a,uint32(j)+348)
if uint32(fD)<=uint32(h){goto ci
}
fF= *_i32(a,uint32(j)+352)
if uint32(h)<uint32(fF){goto N
}
fG= *_i32(a,uint32(j)+336)
*_i32(a,uint32(h))=fG
*_i32(a,uint32(j)+336)=h
l: *_i32(a,uint32(b)+132)=0
goto m
M:fJ= *(*int32)(unsafe.Add(a,_consts[135]))
if fJ!=0{goto cj
}
ck:fR= *(*int32)(unsafe.Add(a,_consts[136]))
m.T0[fR].(func(*base.Module,int32))(m,h)
a=m.M
fS=m.ExcPending
if fS!=0{goto b
}
goto l
N:fH= *_i32(a,uint32(j)+528)
if fH==0{goto M
}
Fn22852(m,j,h)
a=m.M
fI=m.ExcPending
if fI!=0{goto b
}
goto l
ci:fE= *_i32(a,uint32(j)+344)
*_i32(a,uint32(h))=fE
*_i32(a,uint32(j)+344)=h
goto l
cj:fK= *(*int32)(unsafe.Add(a,_consts[137]))
fL=m.T0[fK].(func(*base.Module,int32)int32)(m,h)
a=m.M
fM=m.ExcPending
if fM!=0{goto b
}
fN=28166848
fO= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=fO-fL
fP=28166884
fQ= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=fQ-1
goto ck
}
func Fn23468(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b1,c,b,b2,b3,aE,b4,aF,b5,b6,aG,aH,b7,L,aI int32
var N,O,b8,b9,ca,aJ,cb,aK,cc,cd,ce,cf,aL,cg,u,i int32
var ch,aM,aN,P,ci,v,w,x,aO,aP,cj,aQ,aR,aS,ck,Q int32
var cl,cm,cn,aT,co,cp,cq,R,y,aU,z,j,cr,S,T,cs int32
var A,B,C,aV,aW,ct,aX,aY,aZ,cu,cv,a0,g,q,D,E int32
var U,cw,cx,a1,cy,a2,a3,V,a4,a5,a6,W,cz,a7,cA,cB int32
var a8,a9,ba,bb,bc,bd,be,F,cC,cD,X,Y,Z,bf,cE,cF int32
var bg,bh,aa,r,bi,bj,bk,k,ab,o,ac,ad,bl,bm,bn,cG int32
var s,bo,bp,G,cH,ae,af,ag,bq,cI,cJ,br,H,ah,bs,cK int32
var cL,bt,bu,ai,bv,bw,bx,aj,by,cM,cN,bz,bA,bB,bC,bD int32
var bE,bF,I,cO,cP,ak,al,am,bG,cQ,cR,bH,bI,an,bJ,bK int32
var ao,bL,J,ap,aq,ar,as,at,bM,cS,au,cT,av,bN,cU,cV int32
var bO,bP,t,cW,cX,cY,aw,cZ,bQ,ax,ay,az,c0,bR,l,c1 int32
var bS,c2,aA,c3,aB,aC,aD,bT,c4,c5,bU,bV,bW,p,bX,c6 int32
var c7,c8,c9,bY,bZ,da,K,b0,db,e,d,n,dc,dd,de,df int32
var dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,f int32
_,_,_=c6,dn,dp
h=0
b1=m.G0
c=b1-16
m.G0=c
b= *_i32(a,uint32(l0))
b2=int32(*_u8(a,uint32(b)+181))
if b2!=0{goto o
}
b3= *_i32(a,uint32(b)+16)
aE= *_i32(a,uint32(b3)+12)
b4=int32(*_u8(a,uint32(aE)+77))
*_u8(a,uint32(b)+84)=uint8(b4)
aF=l0+4
b5= *_i32(a,uint32(b)+24)
b6=int32(*_u8(a,uint32(aE)+78))
if b6&1==0{goto w
}
x:L= *_i32(a,uint32(b)+20)
if 2<=L{goto y
}
z:if b5&1==0{goto A
}
B:cd=int32(*_u8(a,uint32(b)+95))
if cd==0{goto o
}
ce= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ce|16
o:if l1==0{goto C
}
if l2!=0{goto D
}
E:aL= *_i32(a,uint32(l1))
if aL==0{f=c
goto b
}
cg= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1)+4)
i=Fn22872(m,cg,base.I64_extend_i32_u(u)+1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if i==0{f=c
goto b
}
if u!=0{goto F
}
G:aM=0
*_u8(a,uint32(u+i))=uint8(aM)
aN= -1
P=int32(*_u8(a,uint32(i)))
ci=int32(*_i8(a,uint32(P)+uint32(_consts[126])))
if aM<=ci{g=i
q=aN
goto d
}
if P==91{goto H
}
v=P
I:w=1
x=i
J:aO=int32(*_u8(a,uint32(w+i)))
if v==aO{goto K
}
aQ=aO
aR=w
L: *_u8(a,uint32(x))=uint8(aQ)
aS=1
w=aR+aS
x=x+aS
goto J
b:m.G0=f+16
return
e:if d==0{f=n
goto b
}
if e==0{goto p
}
dc= *_i32(a,uint32(e)+356)
if uint32(dc)<=uint32(d){goto q
}
dd= *_i32(a,uint32(e)+348)
if uint32(dd)<=uint32(d){goto M
}
df= *_i32(a,uint32(e)+352)
if uint32(d)<uint32(df){goto q
}
dg= *_i32(a,uint32(e)+336)
*_i32(a,uint32(d))=dg
*_i32(a,uint32(e)+336)=d
f=n
goto b
N:Fn22913(m,l0,9023420,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
e=b
d=k
n=c
goto e
f:bM= *_i32(a,uint32(b)+20)
if bM<=0{e=b
d=J
n=c
goto e
}
cS= *_i32(a,uint32(b)+16)
au=l0
cT=l1
av=bM
bN=b
cU=J
cV=ap
bO=aq
bP=at
t=h
cW=ar
cX=c
cY=as
aw=cS
O:if base.B2i32(bO!=t)&base.B2i32(0<=bO)!=0{K=av
goto g
}
cZ= *_i32(a,uint32(aw)+12)
bQ= *_i32(a,uint32(cZ)+16)
if bQ==0{K=av
goto g
}
ax=int32(1)<<(uint(t)%32)
ay=bQ
P:az= *_i32(a,uint32(ay)+8)
c0=int32(*_u8(a,uint32(az)+43))
if c0==1{goto h
}
bR= *_i32(a,uint32(az)+8)
if bR==0{goto h
}
l=bR
Q:if base.B2i32(l==cV)|(base.B2i32(cT==0)|base.B2i32(az==cW))!=0{goto i
}
if cY!=0{goto R
}
S:if bP==0{goto c
}
bS=int32(*_u16(a,uint32(l)+52))
if bS==0{goto c
}
c2= *_i32(a,uint32(l)+32)
aA=0
T:c3= *_i32(a,uint32(c2+aA<<2))
aB=c3
aC=bP
U:aD=int32(*_u8(a,uint32(aB)))
bT=int32(*_u8(a,uint32(aC)))
if aD==bT{goto V
}
c4=int32(*_u8(a,uint32(aD)+uint32(_consts[127])))
c5=int32(*_u8(a,uint32(bT)+uint32(_consts[127])))
if c4!=c5{goto W
}
X:bU=1
aB=aB+bU
aC=aC+bU
goto U
j:bl=Fn23050(m,b,k,o)
a=m.M
bm=0
bn= *_i32(a,uint32(b)+20)
if bm<bn{goto Y
}
Z:ao=0
aa:if ao==0{goto ab
}
bL=ao
ac:J=k
ap=bL
aq=ac
ar=bl
as=ad
at=0
goto f
r:a2=int32(*_u8(a,uint32(g)))
if a2==0{goto ad
}
a3=a2
V=g+1
a4=h
ae:a5=(a4+a3&223)* -1640531535
a6=int32(*_u8(a,uint32(V)))
if a6!=0{a3=a6
V=V+1
a4=a5
goto ae
}
W=a5
af:cz=int32(*_u8(a,uint32(b)+84))
a7= *_i32(a,uint32(b)+444)
if a7!=0{goto ag
}
a9=b+436
ba=b+440
ah:bb=28167332
bc= *_i32(a,uint32(a9))
if bc==0{aa=bb
goto k
}
bd=ba
be=bc
ai:F= *_i32(a,uint32(bd))
cC= *_i32(a,uint32(F)+16)
if W!=cC{goto s
}
cD= *_i32(a,uint32(F)+12)
X=cD
Y=g
aj:Z=int32(*_u8(a,uint32(X)))
bf=int32(*_u8(a,uint32(Y)))
if Z==bf{goto ak
}
cE=int32(*_u8(a,uint32(Z)+uint32(_consts[127])))
cF=int32(*_u8(a,uint32(bf)+uint32(_consts[127])))
if cE!=cF{goto s
}
al:bg=1
X=X+bg
Y=Y+bg
goto aj
t: *_i32(a,uint32(l0)+12)=a1
cy= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=cy+1
f=c
goto b
w:aG=0
aH=Fn23049(m,b,aG,aF,aG)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aH!=0{a1=aH
goto t
}
goto x
a:return
y:aI=4
N=L<<(uint(aI)%32)-aI
O=L+1
am:b8= *_i32(a,uint32(b)+16)
b9= *_i32(a,uint32(b8+N))
ca=int32(*_u8(a,uint32(b9)+78))
if ca&1==0{goto an
}
ao:aK=O-1
if 2<uint32(aK){N=N-16
O=aK
goto am
}
goto z
an:aJ=Fn23049(m,b,O-2,aF,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aJ!=0{a1=aJ
goto t
}
goto ao
A:cc= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=cc& -2
goto B
C:J=h
ap=h
aq= -1
ar=h
as=h
at=0
goto f
d:D=0
ap:E=int32(*_u8(a,uint32(D+g)))
U=int32(*_u8(a,uint32(D)+uint32(_consts[140])))
if E==U{goto aq
}
cw=int32(*_u8(a,uint32(E)+uint32(_consts[127])))
cx=int32(*_u8(a,uint32(U)+uint32(_consts[127])))
if cw!=cx{goto r
}
ar:D=D+1
goto ap
as:Q= *_i32(a,uint32(l0))
cl= *_i32(a,uint32(l2)+4)
if cl!=0{goto at
}
cq=int32(*_u8(a,uint32(Q)+180))
R=l1
y=cq
au:aU= *_i32(a,uint32(R))
if aU==0{f=c
goto b
}
z= *_i32(a,uint32(R)+4)
j=Fn22872(m,b,base.I64_extend_i32_u(z)+1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if j==0{f=c
goto b
}
if z!=0{goto av
}
aw:S=0
*_u8(a,uint32(z+j))=uint8(S)
T=int32(*_u8(a,uint32(j)))
cs=int32(*_i8(a,uint32(T)+uint32(_consts[126])))
if cs<S{goto ax
}
ay:cv= *_i32(a,uint32(b)+16)
a0= *_i32(a,uint32(cv+y<<4))
if a0!=0{k=j
ab=S
o=a0
ac=y
ad=h
goto j
}
g=j
q=y
goto d
D:cf= *_i32(a,uint32(l2))
if cf!=0{goto as
}
goto E
F:base.MemoryCopy(m,i,aL,u)
goto G
H:v=93
goto I
az:ck=0
*_u8(a,uint32(x))=uint8(ck)
g=i
q=aN
goto d
K:aP=w+1
cj=int32(*_u8(a,uint32(i+aP)))
if cj!=v{goto az
}
aQ=v
aR=aP
goto L
at:cm=int32(*_u8(a,uint32(Q)+181))
if cm!=0{goto aA
}
aT=Fn23481(m,Q,l1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if 0<=aT{R=l2
y=aT
goto au
}
*_i32(a,uint32(c))=l1
Fn22913(m,l0,9198220,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
f=c
goto b
aA:Fn22913(m,l0,8907397,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
f=c
goto b
av:base.MemoryCopy(m,j,aU,z)
goto aw
ax:if T==91{goto aB
}
A=T
aC:B=1
C=j
aD:aV=int32(*_u8(a,uint32(B+j)))
if A==aV{goto aE
}
aX=aV
aY=B
aF: *_u8(a,uint32(C))=uint8(aX)
aZ=1
B=aY+aZ
C=C+aZ
goto aD
aB:A=93
goto aC
aG:cu=0
*_u8(a,uint32(C))=uint8(cu)
goto ay
aE:aW=B+1
ct=int32(*_u8(a,uint32(j+aW)))
if ct!=A{goto aG
}
aX=A
aY=aW
goto aF
aq:if E!=0{goto ar
}
goto r
ad:W=h
goto af
ag:cA= *_i32(a,uint32(b)+432)
cB=base.I32_rem_u_s(W,cA)
a8=a7+cB<<3
a9=a8
ba=a8+4
goto ah
k:r=base.B2i32(E==U)
bi= *_i32(a,uint32(aa)+8)
if bi==0{goto aH
}
bj=0
bk=20
if bi+cz*bk!=bk{J=g
ap=bj
aq=q
ar=h
as=r
at=g
goto f
}
k=g
ab=r
o=bj
ac=q
ad=r
goto j
aI:aa=bb
goto k
s:bh=be-1
if bh!=0{bd=F
be=bh
goto ai
}
goto aI
ak:if Z!=0{goto al
}
aa=F
goto k
aH:k=g
ab=r
o=0
ac=q
ad=r
goto j
Y:cG= *_i32(a,uint32(b)+16)
s=bm
aJ:bo=base.B2i32(uint32(s)<2)
bp=cG+(s^bo)<<4
G= *_i32(a,uint32(bp)+12)
if o==0{goto l
}
cH= *_i32(a,uint32(bp))
ae=cH
af=o
aK:ag=int32(*_u8(a,uint32(ae)))
bq=int32(*_u8(a,uint32(af)))
if ag==bq{goto aL
}
cI=int32(*_u8(a,uint32(ag)+uint32(_consts[127])))
cJ=int32(*_u8(a,uint32(bq)+uint32(_consts[127])))
if cI!=cJ{goto aM
}
aN:br=1
ae=ae+br
af=af+br
goto aK
m:bK=s+1
if bK!=bn{s=bK
goto aJ
}
goto Z
l:bt=int32(*_u8(a,uint32(k)))
if bt==0{goto aO
}
bu=bt
ai=k+1
bv=0
aP:bw=(bv+bu&223)* -1640531535
bx=int32(*_u8(a,uint32(ai)))
if bx!=0{bu=bx
ai=ai+1
bv=bw
goto aP
}
aj=bw
aQ:by= *_i32(a,uint32(G)+36)
if by!=0{goto aR
}
bA=G+28
bB=G+32
aS:bC=28167332
bD= *_i32(a,uint32(bA))
if bD==0{an=bC
goto n
}
bE=bB
bF=bD
aT:I= *_i32(a,uint32(bE))
cO= *_i32(a,uint32(I)+16)
if aj!=cO{goto u
}
cP= *_i32(a,uint32(I)+12)
ak=cP
al=k
aU:am=int32(*_u8(a,uint32(ak)))
bG=int32(*_u8(a,uint32(al)))
if am==bG{goto aV
}
cQ=int32(*_u8(a,uint32(am)+uint32(_consts[127])))
cR=int32(*_u8(a,uint32(bG)+uint32(_consts[127])))
if cQ!=cR{goto u
}
aW:bH=1
ak=ak+bH
al=al+bH
goto aU
aM:if bo!=s{goto m
}
H=0
aX:ah=int32(*_u8(a,uint32(H)+uint32(_consts[141])))
bs=int32(*_u8(a,uint32(H+o)))
if ah==bs{goto aY
}
cK=int32(*_u8(a,uint32(ah)+uint32(_consts[127])))
cL=int32(*_u8(a,uint32(bs)+uint32(_consts[127])))
if cK!=cL{goto m
}
aZ:H=H+1
goto aX
aL:if ag!=0{goto aN
}
goto l
aY:if ah!=0{goto aZ
}
goto l
aO:aj=0
goto aQ
aR:cM= *_i32(a,uint32(G)+24)
cN=base.I32_rem_u_s(aj,cM)
bz=by+cN<<3
bA=bz
bB=bz+4
goto aS
n:bJ= *_i32(a,uint32(an)+8)
if bJ!=0{ao=bJ
goto aa
}
goto m
a0:an=bC
goto n
u:bI=bF-1
if bI!=0{bE=I
bF=bI
goto aT
}
goto a0
aV:if am!=0{goto aW
}
an=I
goto n
ab:if base.B2i32(bl==0)&(ab^1)!=0{goto N
}
bL=0
goto ac
a1:e=bN
d=cU
n=cX
goto e
g:b0=t+1
if b0<K{av=K
t=b0
aw=aw+16
goto O
}
goto a1
a2:da= *_i32(a,uint32(bN)+20)
K=da
goto g
h:bZ= *_i32(a,uint32(ay))
if bZ!=0{ay=bZ
goto P
}
goto a2
c:bY= *_i32(a,uint32(l)+20)
if bY!=0{l=bY
goto Q
}
goto h
i:bW= *_i32(a,uint32(au)+120)
if bW!=0{goto a3
}
p=au
a4:bX= *_i32(a,uint32(p)+92)
if bX&ax!=0{goto v
}
*_i32(a,uint32(p)+92)=int32(int64(bX)|int64(ax))
if t!=1{goto v
}
c6=Fn22931(m,p)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
v:c8= *_i32(a,uint32(p)+88)
*_i32(a,uint32(p)+88)=int32(int64(c8)|int64(ax))
Fn23508(m,au,l,-1)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto c
R:c1=int32(*_u8(a,uint32(l)+56))
if c1&8!=0{goto i
}
goto S
W:bV=aA+1
if bV!=bS{aA=bV
goto T
}
goto c
V:if aD!=0{goto X
}
goto i
a3:p=bW
goto a4
p:dj= *(*int32)(unsafe.Add(a,_consts[135]))
if dj!=0{goto a5
}
a6:dr= *(*int32)(unsafe.Add(a,_consts[136]))
m.T0[dr].(func(*base.Module,int32))(m,d)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
f=n
goto b
q:dh= *_i32(a,uint32(e)+528)
if dh==0{goto p
}
Fn22852(m,e,d)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
f=n
goto b
M:de= *_i32(a,uint32(e)+344)
*_i32(a,uint32(d))=de
*_i32(a,uint32(e)+344)=d
f=n
goto b
a5:dk= *(*int32)(unsafe.Add(a,_consts[137]))
dl=m.T0[dk].(func(*base.Module,int32)int32)(m,d)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=28166848
do= *(*int32)(unsafe.Add(a,_consts[138]))
*(*int32)(unsafe.Add(a,_consts[138]))=do-dl
dp=28166884
dq= *(*int32)(unsafe.Add(a,_consts[139]))
*(*int32)(unsafe.Add(a,_consts[139]))=dq-1
goto a6
}
func Fn24655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,ah,d,ai,aj,ak,al,am,an,ao,ap,aq,s,n,g,c int32
var e,ar,o,t,as,D,at,au,E,av,aw,F,G,H,I,J int32
var K,p,L,N,u,O,ax,ay,az,P,aA,aB,aC,aD,aE,h int32
var aF,aG,aH,aI,aJ,aK,aL,aM,v,aN,aO,Q,aP,aQ,aR,aS int32
var w,R,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,S,a4,q int32
var x,T,a5,a6,a7,y,a8,a9,ba,bb,bc,bd,z,be,U,bf int32
var bg,bh,bi,bj,bk,bl,bm,V,bn,bo,bp,bq,br,A,W,B int32
var bs,X,bt,bu,Y,bv,bw,bx,by,j,bz,Z,bA,bB,bC,bD int32
var bE,r,k,bF,aa,ab,b int32
var ac,C,ad,ae,af,ag,bG,i,bH,l int64
f=0
ah=m.G0
d=ah-112
m.G0=d
*_i32(a,uint32(l5))=f
ai= *_i32(a,uint32(l1)+8)
switch ai-8{case 0:b=f
goto a
case 1:goto c
default:}
aj=int32(*_u8(a,uint32(l0)+1076))
if aj&16==0{goto i
}
ak=int32(*_u8(a,uint32(l1)+50))
if ak&1!=0{goto i
}
if l2!=0{goto r
}
ap=Fn25019(m,l0,1,l3,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
s=ap
s:if s==0{goto i
}
*_i64(a,uint32(l1)+8)=25769803785
b=s
a:m.G0=d+112
return b
c:b=56
goto a
i:if l4==0{b=f
goto a
}
n=l1+33
g=l1+16
c=l3
e=l4
d:ar= *_i32(a,uint32(l1)+8)
switch ar{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8:b=f
goto a
case 9:goto c
default:r=c
k=e
}
j:if k!=0{c=r
e=k
goto d
}
b=f
goto a
r:al= *_i32(a,uint32(l2))
am= *_i32(a,uint32(al)+16)
an=m.T0[am].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l2,1,l3,l4)
a=m.M
ao=m.ExcPending
if ao==0{s=an
goto s
}
b:return 0
B:b=f
goto a
f:aa=1
ab=e-aa
if ab!=0{c=c+aa
e=ab
goto d
}
goto B
l:bF= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bF+1
goto f
C: *_i64(a,uint32(l1)+8)=12884901897
goto c
D: *_i32(a,uint32(l1)+8)=1
r=c
k=e
goto j
x:bs=int32(*_u8(a,uint32(c)))
if bs==10{goto E
}
*_i64(a,uint32(l1)+8)=12884901897
j=56
bz=int32(*_u8(a,uint32(l0)+1075))
if bz&64==0{b=j
goto a
}
Z= *_i32(a,uint32(l0)+2064)
if Z!=0{goto F
}
bC= *(*int32)(unsafe.Add(a,_consts[142]))
if bC<=0{b=j
goto a
}
G:bD=int32(*_i8(a,uint32(c)))
*_i32(a,uint32(d)+96)=bD
Fn24496(m,l0,8425035,d+96)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
b=j
goto a
A:bq=int32(*_u8(a,uint32(c)))
switch bq-10{case 0:W=c
B=e
goto m
default:case 3:goto H
}
*_i32(a,uint32(l1)+8)=5
if e!=0{goto d
}
b=f
goto a
z:bo=int32(*_u8(a,uint32(c)))
if bo==10{goto I
}
*_i64(a,uint32(l1)+8)=12884901897
goto c
y:a2=int32(*_u8(a,uint32(c)))
switch a2-10{case 0,3:goto J
default:}
V=Fn25394(m,g,c,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if V==0{goto l
}
*_i64(a,uint32(l1)+8)=21474836489
b=V
goto a
w:aT=int32(*_u8(a,uint32(c)))
switch aT-10{case 0:goto K
default:goto C
case 3:goto n
}
v:ag= *_i64(a,uint32(l1))
if ag<base.I64_extend_i32_u(e){goto L
}
h=e
M:aF=int32(*_u8(a,uint32(l0)+1076))
if aF&16!=0{goto k
}
aG=int32(*_u8(a,uint32(l1)+50))
if aG&1!=0{goto k
}
if l2!=0{goto N
}
aL=Fn25019(m,l0,1,c,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
v=aL
O:if v==0{goto k
}
*_i64(a,uint32(l1)+8)=25769803785
b=v
goto a
u:ay=int32(*_u8(a,uint32(c)))
if ay!=10{goto e
}
af= *_i64(a,uint32(l1))
if af==0{goto P
}
*_i32(a,uint32(l1)+8)=2
az=int32(*_u8(a,uint32(l0)+1075))
if az&64==0{goto e
}
P= *_i32(a,uint32(l0)+2064)
if P!=0{goto Q
}
aC= *(*int32)(unsafe.Add(a,_consts[142]))
if aC<=0{goto e
}
R: *_i64(a,uint32(d)+48)=af
Fn24496(m,l0,8583155,d+48)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
e:aE= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aE+1
goto f
t:o=int32(*_u8(a,uint32(c)))
if uint32((o-48)&255)<10{goto o
}
switch o&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto o
default:}
E=int32(*_u8(a,uint32(l1)+32))
if E==0{goto S
}
*_i32(a,uint32(d)+108)=n
aw=0
*_u8(a,uint32(E+n))=uint8(aw)
F=d+108
ac=0
*_i64(a,uint32(l1))=ac
G=8
H= *_i32(a,uint32(F))
I=int32(*_u8(a,uint32(H)))
if uint32((I-103)&255)<201{u=G
goto p
}
J=int32(*_u8(a,uint32(I)+uint32(_consts[143])))
if J==0{u=G
goto p
}
K=J
p=H+1
C=ac
T:ad=base.I64_extend_i32_u(K)&15
if int64(uint64(9223372036854775807-ad)>>4)<C{goto U
}
ae=C<<4|ad
L=int32(*_u8(a,uint32(p)))
if uint32((L-103)&255)<201{goto V
}
N=int32(*_u8(a,uint32(L)+uint32(_consts[143])))
if N!=0{K=N
p=p+1
C=ae
goto T
}
V: *_i32(a,uint32(F))=p
*_i64(a,uint32(l1))=ae
u=0
p:O=u
W:if O==0{goto D
}
*_i32(a,uint32(d)+32)=n
Fn24486(m,l0,9571160,d+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
X: *_i64(a,uint32(l1)+8)=8589934601
goto c
o:t=int32(*_u8(a,uint32(l1)+32))
if!(16<=uint32(t)){*_u8(a,uint32(t+n))=uint8(o)
D=1
at=t+D
*_u8(a,uint32(l1)+32)=uint8(at)
au= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=au+D
goto f
}
*_i32(a,uint32(d))=16
Fn24486(m,l0,9099567,d)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i64(a,uint32(l1)+8)=4294967305
goto c
S: *_i32(a,uint32(d)+16)=base.I32_extend8_s(o)
Fn24486(m,l0,8432822,d+16)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto X
U:O=7
goto W
P: *_i32(a,uint32(l1)+8)=5
goto e
Q:aA= *_i32(a,uint32(P)+4)
if aA<=0{goto e
}
aB= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<aB{goto R
}
goto e
L:h=base.I32_wrap_i64(ag)
goto M
k:aN= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aN+h
bG= *_i64(a,uint32(l1))
i=bG-base.I64_extend_i32_u(h)
*_i64(a,uint32(l1))=i
aO=int32(*_u8(a,uint32(l0)+1075))
if aO&64==0{l=i
goto g
}
Q= *_i32(a,uint32(l0)+2064)
if Q!=0{goto Y
}
aR= *(*int32)(unsafe.Add(a,_consts[142]))
if aR<=0{l=i
goto g
}
Z: *_i64(a,uint32(d)+72)=i
*_i32(a,uint32(d)+64)=h
Fn24496(m,l0,8749250,d- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
bH= *_i64(a,uint32(l1))
l=bH
g:w=e-h
R=c+h
if l!=0{r=R
k=w
goto j
}
*_i32(a,uint32(l1)+8)=3
if w!=0{c=R
e=w
goto d
}
b=f
goto a
N:aH= *_i32(a,uint32(l2))
aI= *_i32(a,uint32(aH)+16)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l2,1,c,h)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
v=aJ
goto O
Y:aP= *_i32(a,uint32(Q)+4)
if aP<=0{l=i
goto g
}
aQ= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<aQ{goto Z
}
l=i
goto g
n:a1= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a1+1
goto f
K:aU=0
*_u8(a,uint32(l1)+32)=uint8(aU)
*_i64(a,uint32(l1)+8)=0
aV=int32(*_u8(a,uint32(l1)+50))
aW= *_i32(a,uint32(g)+4)
if aW!=0{goto aa
}
ab: *_i32(a,uint32(g)+4)=0
aZ=int32(*_u8(a,uint32(l1)+50))
a0=aZ&254|aV&1
*_u8(a,uint32(l1)+50)=uint8(a0)
goto n
aa:aX= *_i32(a,uint32(g))
aY=0
*_u8(a,uint32(aX))=uint8(aY)
goto ab
J:a3= *_i32(a,uint32(g))
if a3!=0{goto ac
}
*_i32(a,uint32(l1)+8)=7
if e!=0{goto d
}
b=f
goto a
ac:S=Fn25394(m,g,9836296,2)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if S!=0{goto ad
}
q= *_i32(a,uint32(g))
x= *_i32(a,uint32(g)+4)
T=Fn24588(m,l0,q,x)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if T!=0{goto ae
}
a6=int32(*_u8(a,uint32(l0)+1076))
if a6&16!=0{goto q
}
a7=int32(*_u8(a,uint32(l1)+50))
if a7&2!=0{goto af
}
y=68
ag:if l2!=0{goto ah
}
bc=Fn25019(m,l0,y,q,x)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
z=bc
ai:be=int32(*_u8(a,uint32(l0)+1075))
if be&64==0{goto h
}
U= *_i32(a,uint32(l0)+2064)
if U!=0{goto aj
}
bh= *(*int32)(unsafe.Add(a,_consts[142]))
if bh<=0{goto h
}
ak: *_i32(a,uint32(d)+80)=q
Fn24496(m,l0,9565273,d+80)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
h:if z==0{goto q
}
*_i64(a,uint32(l1)+8)=25769803785
b=z
goto a
ad: *_i64(a,uint32(l1)+8)=21474836489
b=S
goto a
ae: *_i64(a,uint32(l1)+8)=12884901897
b=T
goto a
q:bj= *_i32(a,uint32(g)+4)
if bj!=0{goto al
}
am: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(l1)+8)=6
bm=int32(*_u8(a,uint32(c)))
if bm==10{r=c
k=e
goto j
}
goto l
af:y=84
goto ag
ah:a8= *_i32(a,uint32(l2))
a9= *_i32(a,uint32(a8)+16)
ba=m.T0[a9].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l2,y,q,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
z=ba
goto ai
aj:bf= *_i32(a,uint32(U)+4)
if bf<=0{goto h
}
bg= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<bg{goto ak
}
goto h
al:bk= *_i32(a,uint32(g))
bl=0
*_u8(a,uint32(bk))=uint8(bl)
goto am
I: *_i32(a,uint32(l1)+8)=7
bp= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bp+1
goto f
m: *_i32(a,uint32(l1)+8)=4
if B!=0{c=W
e=B
goto d
}
b=f
goto a
H:br= *_i32(a,uint32(l5))
A=1
*_i32(a,uint32(l5))=br+A
W=c+A
B=e-A
goto m
E: *_i32(a,uint32(l1)+8)=8
X=1
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e-X)
bt= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bt+X
bu=int32(*_u8(a,uint32(l0)+1075))
if bu&64==0{b=f
goto a
}
Y= *_i32(a,uint32(l0)+2064)
if Y!=0{goto an
}
bx= *(*int32)(unsafe.Add(a,_consts[142]))
if bx<=0{b=f
goto a
}
ao:Fn24496(m,l0,8890381,0)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
b=f
goto a
an:bv= *_i32(a,uint32(Y)+4)
if bv<=0{b=f
goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<bw{goto ao
}
b=f
goto a
F:bA= *_i32(a,uint32(Z)+4)
if bA<=0{b=j
goto a
}
bB= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<bB{goto G
}
b=j
goto a
}
func Fn24979(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,dx,dy,dz,b,h,s,dA,dB,L,dC,aG,aH,dD,dE,dF int32
var aI,dG,aJ,dH,c,aK,aL,aM,dI,aN,aO,aP,dJ,dK,N,aQ int32
var aR,dL,O,P,aS,dM,aT,Q,R,aU,aV,aW,dN,aX,aY,aZ int32
var dO,dP,S,a0,a1,dQ,T,U,a2,dR,a3,V,a4,a5,a6,a7 int32
var dS,a8,a9,ba,dT,dU,W,bb,bc,dV,X,Y,bd,dW,be,Z int32
var bf,aa,bg,bh,t,dX,dY,bi,dZ,bj,n,bk,bl,bm,bn,bo int32
var d0,bp,bq,br,d1,d2,ab,bs,bt,d3,ac,ad,bu,d4,bv,ae int32
var bw,bx,by,bz,d5,bA,bB,bC,d6,d7,af,bD,bE,d8,ag,ah int32
var bF,d9,bG,ai,aj,ea,eb,bH,ec,ed,bI,bJ,u,ee,ef,bK int32
var eg,bL,bM,q,bN,bO,v,eh,ei,bP,ej,bQ,bR,bS,bT,bU int32
var ek,bV,bW,bX,el,em,ak,bY,bZ,en,al,am,b0,eo,b1,an int32
var b2,b3,b4,b5,ep,b6,b7,b8,eq,er,ao,b9,ca,es,ap,aq int32
var cb,et,cc,ar,as,eu,ev,cd,ew,j,k,l,p,ce,ex,cf int32
var cg,ch,ey,ci,cj,w,ez,eA,ck,eB,cl,cm,eC,cn,eD,d int32
var eE,co,cp,x,eF,eG,cq,eH,cr,cs,ct,eI,eJ,eK,at,eL int32
var o,cu,cv,y,eM,eN,cw,eO,cx,cy,eP,cz,cA,z,eQ,eR int32
var cB,eS,cC,cD,eT,eU,cE,eV,cF,eW,cG,cH,cI,cJ,cK,au int32
var eX,cL,cM,cN,eY,cO,cP,cQ,eZ,e0,av,cR,cS,e1,aw,ax int32
var cT,e2,cU,ay,A,e3,cV,cW,B,e4,e5,cX,e6,cY,cZ,e7 int32
var e8,C,c0,c1,c2,e9,c3,fa,c4,fb,az,fc,D,fd,fe,c5 int32
var ff,aA,fg,aB,fh,fi,fj,fk,fl,fm,E,c6,c7,F,fn,fo int32
var c8,fp,c9,da,db,fq,dc,dd,de,G,fr,fs,df,ft,dg,dh int32
var di,fu,aC,dj,dk,H,fv,fw,dl,fx,dm,dn,do,fy,dp,fz int32
var fA,fB,fC,fD,r,i,dq,fE,fF,dr,fG,fH,fI,fJ,fK,f int32
var g,fL,fM,ds,I,J,K,fN,fO,fP,fQ,fR,dt int32
var du,dv,aD,aE,aF,dw int64
e=0
dx=m.G0
dy=m.G4
if dx-dy<65536{goto w
}
dz=m.G0
b=dz-176
m.G0=b
h=int32(*_u8(a,uint32(l0)+1058))
s=Fn24524(m,l0,8398601)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=1
*_u8(a,uint32(l1))=uint8(dB)
if s==0{goto x
}
L=b+160
*_i32(a,uint32(L)+12)=65536
*_i32(a,uint32(L)+8)=0
*_i64(a,uint32(L))=0
*_i32(a,uint32(s)+4)=0
dC= *_i32(a,uint32(l0)+2144)
*_i32(a,uint32(s))=dC
aG=43
if uint32((h-12)&255)<245{ds=aG
goto i
}
aH=h<<3
dD=int32(*_u8(a,uint32(aH)+uint32(_consts[144])))
dE=int32(*_u8(a,uint32(l0)+279))
dF=dD|dE&254
*_u8(a,uint32(l0)+279)=uint8(dF)
if h==11{goto y
}
aJ= *_i32(a,uint32(aH)+uint32(_consts[145]))
dH= *_i32(a,uint32(l0)+16)
c=l0+804
aK=51
aL=0
aM= *_i32(a,uint32(c))
dI=int32(*_u8(a,uint32(c)+62))
aN=int32(*_u8(a,uint32(dI)+uint32(_consts[146])))
aO=aN&aK
aP= *_i32(a,uint32(aM+aO<<2))
if aP==aL{goto z
}
dJ= *_i32(a,uint32(c)+4)
dK= *_i32(a,uint32(c)+8)
N=aO
aQ=aP
aR=aL
A:dL=int32(*_u8(a,uint32(N+dJ)))
if dL==aK{Q=aQ
goto j
}
O=0
P=(N+1)&aN
aS= *_i32(a,uint32(aM+P<<2))
if aS==O{Q=O
goto j
}
dM=int32(*_u8(a,uint32(P+dK)))
aT=aR+1
if uint32(aT&255)<=uint32(dM){N=P
aQ=aS
aR=aT
goto A
}
Q=O
j:R=Q
B:aU=52
aV=0
aW= *_i32(a,uint32(c))
dN=int32(*_u8(a,uint32(c)+62))
aX=int32(*_u8(a,uint32(dN)+uint32(_consts[146])))
aY=aX&aU
aZ= *_i32(a,uint32(aW+aY<<2))
if aZ==aV{goto C
}
dO= *_i32(a,uint32(c)+4)
dP= *_i32(a,uint32(c)+8)
S=aY
a0=aZ
a1=aV
D:dQ=int32(*_u8(a,uint32(S+dO)))
if dQ==aU{V=a0
goto k
}
T=0
U=(S+1)&aX
a2= *_i32(a,uint32(aW+U<<2))
if a2==T{V=T
goto k
}
dR=int32(*_u8(a,uint32(U+dP)))
a3=a1+1
if uint32(a3&255)<=uint32(dR){S=U
a0=a2
a1=a3
goto D
}
V=T
k:a4=V
E:if a4!=0{goto F
}
aa=9511338
G:bg=9
bh= *_i32(a,uint32(l0)+488)
if bh!=0{goto H
}
I:n=0
J:bk=0
bl=base.B2i32(h!=4)|base.B2i32(n!=bk)
if bl==bk{goto K
}
if h!=2{j=n
k=e
l=e
goto d
}
bI=6
bJ= *_i32(a,uint32(l0)+488)
if bJ!=0{goto L
}
M:bM=0
N:if bM!=0{goto O
}
q=9834924
P:bN=15
bO= *_i32(a,uint32(l0)+488)
if bO!=0{goto Q
}
R:bR=0
S:if bR!=0{j=n
k=e
l=q
goto d
}
bS=33
bT=0
bU= *_i32(a,uint32(c))
ek=int32(*_u8(a,uint32(c)+62))
bV=int32(*_u8(a,uint32(ek)+uint32(_consts[146])))
bW=bV&bS
bX= *_i32(a,uint32(bU+bW<<2))
if bX==bT{goto T
}
el= *_i32(a,uint32(c)+4)
em= *_i32(a,uint32(c)+8)
ak=bW
bY=bX
bZ=bT
U:en=int32(*_u8(a,uint32(ak+el)))
if en==bS{an=bY
goto l
}
al=0
am=(ak+1)&bV
b0= *_i32(a,uint32(bU+am<<2))
if b0==al{an=al
goto l
}
eo=int32(*_u8(a,uint32(am+em)))
b1=bZ+1
if uint32(b1&255)<=uint32(eo){ak=am
bY=b0
bZ=b1
goto U
}
an=al
l:b2=an
V:if b2==0{j=n
k=e
l=q
goto d
}
b3=33
b4=0
b5= *_i32(a,uint32(c))
ep=int32(*_u8(a,uint32(c)+62))
b6=int32(*_u8(a,uint32(ep)+uint32(_consts[146])))
b7=b6&b3
b8= *_i32(a,uint32(b5+b7<<2))
if b8==b4{goto W
}
eq= *_i32(a,uint32(c)+4)
er= *_i32(a,uint32(c)+8)
ao=b7
b9=b8
ca=b4
X:es=int32(*_u8(a,uint32(ao+eq)))
if es==b3{ar=b9
goto m
}
ap=0
aq=(ao+1)&b6
cb= *_i32(a,uint32(b5+aq<<2))
if cb==ap{ar=ap
goto m
}
et=int32(*_u8(a,uint32(aq+er)))
cc=ca+1
if uint32(cc&255)<=uint32(et){ao=aq
b9=cb
ca=cc
goto X
}
ar=ap
m:as=ar
Y:if as==0{j=n
k=e
l=q
goto d
}
eu= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[eu].(func(*base.Module,int32))(m,0)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
*_i32(a,uint32(b)+132)=as
*_i32(a,uint32(b)+128)=8857705
cd=Fn24729(m,9834829,b+128)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if cd!=0{j=n
k=cd
l=q
goto d
}
Z:I=27
J=0
K=e
g:fN= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[fN].(func(*base.Module,int32))(m,K)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[fP].(func(*base.Module,int32))(m,J)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn25153(m,b+160)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
dt=I
aa:m.G0=b+176
return dt
w:base.Wasm_trap_unreachable()
for{}
a:return 0
x:dt=2
goto aa
i:I=ds
J=0
K=e
goto g
y:aI=0
Fn25142(m,l0,aI,-1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
ds=aI
goto i
z:R=0
goto B
C:a4=0
goto E
F:a5=52
a6=0
a7= *_i32(a,uint32(c))
dS=int32(*_u8(a,uint32(c)+62))
a8=int32(*_u8(a,uint32(dS)+uint32(_consts[146])))
a9=a8&a5
ba= *_i32(a,uint32(a7+a9<<2))
if ba==a6{goto ab
}
dT= *_i32(a,uint32(c)+4)
dU= *_i32(a,uint32(c)+8)
W=a9
bb=ba
bc=a6
ac:dV=int32(*_u8(a,uint32(W+dT)))
if dV==a5{Z=bb
goto n
}
X=0
Y=(W+1)&a8
bd= *_i32(a,uint32(a7+Y<<2))
if bd==X{Z=X
goto n
}
dW=int32(*_u8(a,uint32(Y+dU)))
be=bc+1
if uint32(be&255)<=uint32(dW){W=Y
bb=bd
bc=be
goto ac
}
Z=X
n:bf=Z
ad:aa=bf
goto G
ab:bf=0
goto ad
d:p=0
ce=Fn24574(m,l0,dH,aJ,p,aa,p,p)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ce!=0{f=ce
g=p
goto b
}
cf= *_i32(a,uint32(l0)+264)
cg= *_i32(a,uint32(l0)+268)
ch=l0+1972
ey= *_i32(a,uint32(ch)+4)
if ey==0{d=p
goto h
}
ci=7
cj= *_i32(a,uint32(l0)+488)
if cj!=0{goto ae
}
af:cm=0
ag:if cm!=0{d=p
goto h
}
eC= *_i32(a,uint32(ch)+4)
*_i32(a,uint32(b)+112)=eC
cn=Fn24729(m,9834838,b+112)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if cn!=0{d=cn
goto h
}
f=27
g=0
b:if bl==0{goto ah
}
o:I=f
J=g
K=k
goto g
H:t=bh
ai:dX= *_i32(a,uint32(t))
dY=Fn25110(m,dX,8466101,bg)
a=m.M
if dY!=0{goto aj
}
ak:bj= *_i32(a,uint32(t)+4)
if bj!=0{t=bj
goto ai
}
goto I
aj:bi= *_i32(a,uint32(t))
dZ=int32(*_u8(a,uint32(bi+bg)))
if dZ&254==58{n=bi
goto J
}
goto ak
K:bm=53
bn=0
bo= *_i32(a,uint32(c))
d0=int32(*_u8(a,uint32(c)+62))
bp=int32(*_u8(a,uint32(d0)+uint32(_consts[146])))
bq=bp&bm
br= *_i32(a,uint32(bo+bq<<2))
if br==bn{goto al
}
d1= *_i32(a,uint32(c)+4)
d2= *_i32(a,uint32(c)+8)
ab=bq
bs=br
bt=bn
am:d3=int32(*_u8(a,uint32(ab+d1)))
if d3==bm{ae=bs
goto p
}
ac=0
ad=(ab+1)&bp
bu= *_i32(a,uint32(bo+ad<<2))
if bu==ac{ae=ac
goto p
}
d4=int32(*_u8(a,uint32(ad+d2)))
bv=bt+1
if uint32(bv&255)<=uint32(d4){ab=ad
bs=bu
bt=bv
goto am
}
ae=ac
p:bw=ae
an:if bw!=0{goto ao
}
Fn24486(m,l0,9455624,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
I=aG
J=0
K=e
goto g
al:bw=0
goto an
ao:bx=53
by=0
bz= *_i32(a,uint32(c))
d5=int32(*_u8(a,uint32(c)+62))
bA=int32(*_u8(a,uint32(d5)+uint32(_consts[146])))
bB=bA&bx
bC= *_i32(a,uint32(bz+bB<<2))
if bC==by{goto ap
}
d6= *_i32(a,uint32(c)+4)
d7= *_i32(a,uint32(c)+8)
af=bB
bD=bC
bE=by
aq:d8=int32(*_u8(a,uint32(af+d6)))
if d8==bx{ai=bD
goto q
}
ag=0
ah=(af+1)&bA
bF= *_i32(a,uint32(bz+ah<<2))
if bF==ag{ai=ag
goto q
}
d9=int32(*_u8(a,uint32(ah+d7)))
bG=bE+1
if uint32(bG&255)<=uint32(d9){af=ah
bD=bF
bE=bG
goto aq
}
ai=ag
q:aj=ai
ar:if aj==0{goto as
}
ea= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[ea].(func(*base.Module,int32))(m,0)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*_i32(a,uint32(b)+148)=aj
*_i32(a,uint32(b)+144)=8466101
bH=Fn24729(m,9834829,b+144)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if bH==0{goto Z
}
j=bH
k=e
l=e
goto d
ap:aj=0
goto ar
as:j=0
k=e
l=e
goto d
L:u=bJ
at:ee= *_i32(a,uint32(u))
ef=Fn25110(m,ee,8475596,bI)
a=m.M
if ef!=0{goto au
}
av:bL= *_i32(a,uint32(u)+4)
if bL!=0{u=bL
goto at
}
goto M
au:bK= *_i32(a,uint32(u))
eg=int32(*_u8(a,uint32(bK+bI)))
if eg&254==58{bM=bK
goto N
}
goto av
O:q=0
goto P
Q:v=bO
aw:eh= *_i32(a,uint32(v))
ei=Fn25110(m,eh,8857705,bN)
a=m.M
if ei!=0{goto ax
}
ay:bQ= *_i32(a,uint32(v)+4)
if bQ!=0{v=bQ
goto aw
}
goto R
ax:bP= *_i32(a,uint32(v))
ej=int32(*_u8(a,uint32(bP+bN)))
if ej&254==58{bR=bP
goto S
}
goto ay
T:b2=0
goto V
W:as=0
goto Y
h:eE=int32(*_u8(a,uint32(l0)+2165))
if eE&2==0{o=e
goto e
}
if 10<uint32(h){o=e
goto e
}
if int32(1)<<(uint(h)%32)&1120==0{o=e
goto e
}
co=5
cp= *_i32(a,uint32(l0)+488)
if cp!=0{goto az
}
aA:cs=0
aB:if cs!=0{o=e
goto e
}
ct= *_i32(a,uint32(l0)+1916)
if ct==0{o=e
goto e
}
eI= *_i32(a,uint32(l0)+2096)
eJ= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[eJ].(func(*base.Module,int32))(m,eI)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(b)+100)=ct
*_i32(a,uint32(b)+96)=8963220
at=Fn24729(m,9834829,b+96)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(l0)+2096)=at
if at!=0{o=at
goto e
}
f=27
g=d
goto b
ae:w=cj
aC:ez= *_i32(a,uint32(w))
eA=Fn25110(m,ez,8661800,ci)
a=m.M
if eA!=0{goto aD
}
aE:cl= *_i32(a,uint32(w)+4)
if cl!=0{w=cl
goto aC
}
goto af
aD:ck= *_i32(a,uint32(w))
eB=int32(*_u8(a,uint32(ck+ci)))
if eB&254==58{cm=ck
goto ag
}
goto aE
e:cu=4
cv= *_i32(a,uint32(l0)+488)
if cv!=0{goto aF
}
aG:cy=0
aH:if cy!=0{goto aI
}
cz=7
cA= *_i32(a,uint32(l0)+488)
if cA!=0{goto aJ
}
aK:cD=0
aL:if cD!=0{goto aM
}
eU= *_i32(a,uint32(s))
*_i32(a,uint32(b)+88)=eU
*_i32(a,uint32(b)+84)=aa
*_i32(a,uint32(b)+80)=aJ
cE=Fn25396(m,b+160,9834496,b+80)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if cE!=0{f=cE
g=d
goto b
}
if R!=0{goto aN
}
aO:if d!=0{goto aP
}
cG=9844351
aQ: *_i32(a,uint32(b+48))=cG
if o!=0{goto aR
}
cH=9844351
aS: *_i32(a,uint32(b)+44)=cH
if k!=0{goto aT
}
cI=9844351
aU: *_i32(a,uint32(b)+40)=cI
if l!=0{goto aV
}
cJ=9844351
aW: *_i32(a,uint32(b)+36)=cJ
if j!=0{goto aX
}
cK=9844351
aY: *_i32(a,uint32(b)+32)=cK
au=Fn25396(m,b+160,8605724,b+32)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
cL=43
cM=0
cN= *_i32(a,uint32(c))
eY=int32(*_u8(a,uint32(c)+62))
cO=int32(*_u8(a,uint32(eY)+uint32(_consts[146])))
cP=cO&cL
cQ= *_i32(a,uint32(cN+cP<<2))
if cQ==cM{goto aZ
}
eZ= *_i32(a,uint32(c)+4)
e0= *_i32(a,uint32(c)+8)
av=cP
cR=cQ
cS=cM
a0:e1=int32(*_u8(a,uint32(av+eZ)))
if e1==cL{ay=cR
goto r
}
aw=0
ax=(av+1)&cO
cT= *_i32(a,uint32(cN+ax<<2))
if cT==aw{ay=aw
goto r
}
e2=int32(*_u8(a,uint32(ax+e0)))
cU=cS+1
if uint32(cU&255)<=uint32(e2){av=ax
cR=cT
cS=cU
goto a0
}
ay=aw
r:A=ay
a1:if au!=0{C=au
goto s
}
if A==0{C=au
goto s
}
e3=int32(*_u8(a,uint32(A)))
if e3==0{goto t
}
cV=10
cW= *_i32(a,uint32(l0)+488)
if cW!=0{goto a2
}
a3:cZ=0
a4:if cZ!=0{goto t
}
*_i32(a,uint32(b)+16)=A
e7=Fn25396(m,b+160,9834778,b+16)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
C=e7
s:if C!=0{f=C
g=d
goto b
}
t:if cf!=0{goto a5
}
c0=9844351
a6: *_i32(a,uint32(b)+4)=c0
if cg!=0{goto a7
}
c1=9844351
a8: *_i32(a,uint32(b))=c1
c2=Fn25396(m,b+160,8606821,b)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if c2!=0{f=c2
g=d
goto b
}
switch h-2{case 0,2:goto a9
default:}
ba:c4=Fn24583(m,l0,11,b+160)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if c4!=0{f=c4
g=d
goto b
}
az=b+160
fc=m.G0
D=fc-16
m.G0=D
if 9<uint32(h){goto u
}
if int32(1)<<(uint(h)%32)&776==0{goto u
}
fd=int32(*_u8(a,uint32(l0)+2166))
if fd&1!=0{goto bb
}
aA= *_i32(a,uint32(l0)+312)
if aA!=0{goto bc
}
aD= *_i64(a,uint32(l0)+1928)
if 0<=aD{goto bd
}
fl=Fn25036(m,l0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
E=fl
aE=0
v:if E!=0{r=E
goto f
}
aF=aE
be:if 0<aF{goto bf
}
dp=0
if h!=8{i=dp
goto c
}
fz=5
*_u8(a,uint32(l0)+2163)=uint8(fz)
fA=int32(*_u8(a,uint32(l0)+279))
fB=fA|1
*_u8(a,uint32(l0)+279)=uint8(fB)
i=dp
c:m.G0=D+16
if i!=0{f=i
g=d
goto b
}
dq=Fn25394(m,b+160,9836296,2)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if dq!=0{f=dq
g=d
goto b
}
Fn25140(m,l0)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
dr=Fn24972(m,l0,b+160,11)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if dr!=0{goto bg
}
fI= *_i32(a,uint32(l0)+2144)
*_i32(a,uint32(l0)+2144)=fI+1
dw= *_i64(a,uint32(l0)+144)
if dw==0{goto bh
}
*_i64(a,uint32(l0)+1136)=dw
fJ=Fn24805(m,l0)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
f=fJ
g=d
goto b
az:x=cp
bi:eF= *_i32(a,uint32(x))
eG=Fn25110(m,eF,8963220,co)
a=m.M
if eG!=0{goto bj
}
bk:cr= *_i32(a,uint32(x)+4)
if cr!=0{x=cr
goto bi
}
goto aA
bj:cq= *_i32(a,uint32(x))
eH=int32(*_u8(a,uint32(cq+co)))
if eH&254==58{cs=cq
goto aB
}
goto bk
aF:y=cv
bl:eM= *_i32(a,uint32(y))
eN=Fn25110(m,eM,8686354,cu)
a=m.M
if eN!=0{goto bm
}
bn:cx= *_i32(a,uint32(y)+4)
if cx!=0{y=cx
goto bl
}
goto aG
bm:cw= *_i32(a,uint32(y))
eO=int32(*_u8(a,uint32(cw+cu)))
if eO&254==58{cy=cw
goto aH
}
goto bn
aI:Fn24486(m,l0,9455483,0)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
f=85
g=d
goto b
aJ:z=cA
bo:eQ= *_i32(a,uint32(z))
eR=Fn25110(m,eQ,8739717,cz)
a=m.M
if eR!=0{goto bp
}
bq:cC= *_i32(a,uint32(z)+4)
if cC!=0{z=cC
goto bo
}
goto aK
bp:cB= *_i32(a,uint32(z))
eS=int32(*_u8(a,uint32(cB+cz)))
if eS&254==58{cD=cB
goto aL
}
goto bq
aM:Fn24486(m,l0,9455522,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
f=43
g=d
goto b
aN: *_i32(a,uint32(b)+64)=R
cF=Fn25396(m,b+160,9834852,b- -64)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if cF!=0{f=cF
g=d
goto b
}
goto aO
aP:cG=d
goto aQ
aR:cH=o
goto aS
aT:cI=k
goto aU
aV:cJ=l
goto aW
aX:cK=j
goto aY
aZ:A=0
goto a1
a2:B=cW
br:e4= *_i32(a,uint32(B))
e5=Fn25110(m,e4,8494042,cV)
a=m.M
if e5!=0{goto bs
}
bt:cY= *_i32(a,uint32(B)+4)
if cY!=0{B=cY
goto br
}
goto a3
bs:cX= *_i32(a,uint32(B))
e6=int32(*_u8(a,uint32(cX+cV)))
if e6&254==58{cZ=cX
goto a4
}
goto bt
a5:c0=cf
goto a6
a7:c1=cg
goto a8
a9:c3=Fn24584(m,l0,b+160)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if c3!=0{f=c3
g=d
goto b
}
goto ba
f:i=r
goto c
u:fC=Fn25036(m,l0)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
i=fC
goto c
bb:fe=4
*_u8(a,uint32(l0)+2163)=uint8(fe)
du= *_i64(a,uint32(l0)+1928)
c5=Fn25032(m,l0,du)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if c5==0{aF=du
goto be
}
r=c5
goto f
bc:dv= *_i64(a,uint32(l0)+328)
if 0<=dv{goto bu
}
fg=Fn37997(m,aA)
a=m.M
aB=fg
bv:fh=Fn25037(m,l0,aA,aB)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
E=fh
aE=base.I64_extend_i32_u(aB)
goto v
bu:aB=base.I32_wrap_i64(dv)
goto bv
bd:fj=Fn25032(m,l0,aD)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
E=fj
aE=aD
goto v
bf:c6=14
c7= *_i32(a,uint32(l0)+488)
if c7!=0{goto bw
}
bx:da=0
by:if da==0{goto bz
}
bA:if h&10==8{goto bB
}
aC=0
if h!=3{i=aC
goto c
}
dj=12
dk= *_i32(a,uint32(l0)+488)
if dk!=0{goto bC
}
bD:dn=0
bE:if dn!=0{i=aC
goto c
}
do=Fn25394(m,az,9834950,31)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if do!=0{r=do
goto f
}
i=aC
goto c
bw:F=c7
bF:fn= *_i32(a,uint32(F))
fo=Fn25110(m,fn,8826541,c6)
a=m.M
if fo!=0{goto bG
}
bH:c9= *_i32(a,uint32(F)+4)
if c9!=0{F=c9
goto bF
}
goto bx
bG:c8= *_i32(a,uint32(F))
fp=int32(*_u8(a,uint32(c8+c6)))
if fp&254==58{da=c8
goto by
}
goto bH
bz: *_i64(a,uint32(D))=aF
db=Fn25396(m,az,9835269,D)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if db!=0{r=db
goto f
}
goto bA
bB:dc=0
dd=12
de= *_i32(a,uint32(l0)+488)
if de!=0{goto bI
}
bJ:dh=0
bK:if dh!=0{i=dc
goto c
}
di=Fn25394(m,az,9834564,31)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if di!=0{r=di
goto f
}
i=dc
goto c
bI:G=de
bL:fr= *_i32(a,uint32(G))
fs=Fn25110(m,fr,8924402,dd)
a=m.M
if fs!=0{goto bM
}
bN:dg= *_i32(a,uint32(G)+4)
if dg!=0{G=dg
goto bL
}
goto bJ
bM:df= *_i32(a,uint32(G))
ft=int32(*_u8(a,uint32(df+dd)))
if ft&254==58{dh=df
goto bK
}
goto bN
bC:H=dk
bO:fv= *_i32(a,uint32(H))
fw=Fn25110(m,fv,8924402,dj)
a=m.M
if fw!=0{goto bP
}
bQ:dm= *_i32(a,uint32(H)+4)
if dm!=0{H=dm
goto bO
}
goto bD
bP:dl= *_i32(a,uint32(H))
fx=int32(*_u8(a,uint32(dl+dj)))
if fx&254==58{dn=dl
goto bE
}
goto bQ
bg:Fn24486(m,l0,8463710,0)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
f=dr
g=d
goto b
bh:f=0
g=d
goto b
ah:fL= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[fL].(func(*base.Module,int32))(m,j)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto o
goto o
}
func Fn25776(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bX,h,b,bY,bZ,b0,b1,b2,aE,b3,G,b4,b5,b6,H,I int32
var aF,b7,p,b8,J,b9,ca,cb,aG,K,aH,L,aI,i,N,cc int32
var aJ,aK,cd,u,O,aL,ce,P,Q,R,aM,S,aN,cf,cg,aO int32
var aP,e,ch,ci,cj,T,ck,cl,v,cm,U,cn,co,cp,w,aQ int32
var V,aR,aS,aT,aU,aV,cq,aW,aX,aY,q,W,aZ,a0,x,a1 int32
var a2,f,g,cr,r,a3,cs,a4,X,ct,a5,cu,a6,cv,a7,s int32
var y,z,Y,a8,a9,Z,cw,cx,ba,cy,bb,bc,bd,be,bf,bg int32
var aa,t,cz,ab,A,B,bh,cA,cB,bi,bj,bk,ac,bl,cC,ad int32
var ae,cD,j,bm,cE,C,c,cF,bn,bo,cG,af,D,bp,cH,ag int32
var ah,ai,bq,aj,cI,ak,al,cJ,br,am,E,bs,cK,an,cL,cM int32
var cN,bt,ao,F,ap,bu,bv,bw,bx,cO,by,aq,bz,bA,bB,k int32
var l,ar,bC,bD,bE,bF,bG,as,at,bH,bI,n,o,bJ,au,bK int32
var av,aw,bL,bM,bN,bO,ax,bP,bQ,ay,az,bR,bS,bT,aA,bU int32
var bV,bW,aB,aC,aD,d int32
bX=m.G0
h=bX-16
m.G0=h
b=l3+8
bY= *_i32(a,uint32(l3)+648)
switch bY{case 0:goto t
case 1:goto f
case 2:goto u
case 3:goto v
case 4:goto c
default:d= -31
}
a:m.G0=h+16
return d
d: *_i32(a,uint32(l3)+2440)=f
*_i32(a,uint32(l3)+2448)=aD
d=2
goto a
c:bs= *_i32(a,uint32(l3)+12)
if bs!=0{goto w
}
an= *_i32(a,uint32(l3)+16)
cL= *_i32(a,uint32(l3)+24)
if an==cL{goto x
}
cM=int32(*_u8(a,uint32(an)))
*_i32(a,uint32(l3)+16)=an+1
cN= *_i32(a,uint32(l3)+8)
bt=7
ao=cM|cN
y: *_i32(a,uint32(l3)+12)=bt
F=1
*_i32(a,uint32(l3)+8)=int32(uint32(ao)>>(uint(F)%32))
ap=0
if ao&F==ap{aB=F
aC=ap
goto g
}
bu= *_i32(a,uint32(l2))
bv=0
*_i32(a,uint32(l3)+276)=50462976
bw=1
bx=2
cO= *_i32(a,uint32(l3)+268)
by=cO+bw
if uint32(by)<=uint32(bx){goto z
}
aq=by
A:bz=aq-1
bA=3
bB=bz&bA
if uint32(bA)<=uint32(aq-2){goto B
}
bF=bw
bG=50462976
C:as=bG+67372036
at=bF<<2+l3+276
bH=bB
D: *_i32(a,uint32(at))=as
bI=bH-1
if bI!=0{as=as+67372036
at=at+4
bH=bI
goto D
}
E:if l0==0{goto F
}
n=l3+276
o=l3+275
bJ=0
if l0!=1{goto G
}
bR=bJ
bS=bv
H:bT=bR+bu
aA=int32(*_u8(a,uint32(bT)))
bU=int32(*_u8(a,uint32(n+aA)))
*_u8(a,uint32(bT))=uint8(bU)
*_u8(a,uint32(o))=uint8(bU)
bV=aA+1
if bV!=0{goto I
}
J:bW=aA|bS
K: *_i32(a,uint32(l3)+268)=int32(uint32(bW)>>2)
L:aB=F
aC=ap
g: *_i32(a,uint32(l3)+648)=aC
d=aB
goto a
h:W= *_i32(a,uint32(l2))
aZ= *_i32(a,uint32(l3)+2444)
a0= *_i32(a,uint32(l3)+2440)
*_i32(a,uint32(h)+12)=q
if base.B2i32(q==65535)&base.B2i32(uint32(l0)<=uint32(a0))!=0{goto c
}
x=l3+2452
a1=base.B2i32(q!=65535)
a2=q
f=a0
M:g= *_i32(a,uint32(l3)+12)
if a1&1==0{goto N
}
C=g
c=a2
O:if uint32(c)<=uint32(C){goto P
}
bn= *_i32(a,uint32(l3)+16)
bo= *_i32(a,uint32(l3)+24)
if bn==bo{aD=c
goto d
}
cG= *_i32(a,uint32(b))
af=bn
D=C
bp=cG
Q:cH=int32(*_u8(a,uint32(af)))
ag=af+1
*_i32(a,uint32(l3)+16)=ag
ah=D+8
*_i32(a,uint32(l3)+12)=ah
ai=int32(int64(cH<<(uint(D)%32))|int64(bp))
*_i32(a,uint32(l3)+8)=ai
if uint32(c)<=uint32(ah){goto R
}
if bo!=ag{af=ag
D=ah
bp=ai
goto Q
}
aD=c
goto d
i:cq= *_i32(a,uint32(l1))
aW=aV+cq
aX=Fn25774(m,aW,aW,l3+2452,0,l3)
a=m.M
if aX!=1{d=aX
goto a
}
*_i32(a,uint32(l3)+648)=3
aY=65535
*_i32(a,uint32(l3)+2448)=aY
q=aY
goto h
f:v= *_i32(a,uint32(l3)+12)
if 5<=uint32(v){goto S
}
U= *_i32(a,uint32(l3)+16)
cn= *_i32(a,uint32(l3)+24)
if U==cn{goto T
}
co=int32(*_u8(a,uint32(U)))
*_i32(a,uint32(l3)+16)=U+1
cp= *_i32(a,uint32(l3)+8)
w=int32(int64(cp)|int64(co<<(uint(v)%32)))
aQ=v|8
U: *_i32(a,uint32(l3)+648)=2
V=w&1
if V!=0{goto V
}
aR= -1
W: *_i32(a,uint32(l3)+12)=aQ+aR
if V!=0{goto X
}
aS=1
Y: *_i32(a,uint32(l3)+8)=int32(uint32(w)>>(uint(aS)%32))
aT=1
aU=(int32(uint32(w)>>(uint(aT)%32))&15+aT)&(0-V)
*_i32(a,uint32(l3)+2444)=aU
aV=aU
goto i
t:b1= *_i32(a,uint32(l3)+576)
switch b1{case 0:goto Z
case 1:goto aa
case 2:goto ab
default:aO= -31
}
ac:e=aO
b:if e!=1{d=e
goto a
}
ch= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ch+1
*_i32(a,uint32(l3)+2440)=0
ci= *_i32(a,uint32(l3)+36)
cj= *_i32(a,uint32(l3)+28)
T=m.T0[cj].(func(*base.Module,int32,int32)int32)(m,ci,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto ad
}
*_i32(a,uint32(l2))=T
if T==0{goto ae
}
cl= *_i32(a,uint32(l1))
if uint32(cl)<=1{goto af
}
*_i32(a,uint32(l3)+648)=1
goto f
u:b0= *_i32(a,uint32(l3)+2444)
aV=b0
goto i
v:bZ= *_i32(a,uint32(l3)+2448)
q=bZ
goto h
j:aP=2
*_i32(a,uint32(l3)+576)=aP
e=aP
goto b
ag: *_i32(a,uint32(l3)+576)=1
e=2
goto b
k:N= *_i32(a,uint32(b)+4)
if uint32(i)<=uint32(N){goto ah
}
aJ= *_i32(a,uint32(b)+8)
aK= *_i32(a,uint32(b)+16)
if aJ==aK{goto j
}
cd= *_i32(a,uint32(b))
u=N
O=aJ
aL=cd
ai:ce=int32(*_u8(a,uint32(O)))
P=O+1
*_i32(a,uint32(b)+8)=P
Q=u+8
*_i32(a,uint32(b)+4)=Q
R=int32(int64(ce<<(uint(u)%32))|int64(aL))
*_i32(a,uint32(b))=R
if uint32(i)<=uint32(Q){goto aj
}
if aK!=P{u=Q
O=P
aL=R
goto ai
}
goto j
l:if 3<=uint32(p){goto ak
}
J= *_i32(a,uint32(b)+8)
b9= *_i32(a,uint32(b)+16)
if J==b9{goto ag
}
ca=int32(*_u8(a,uint32(J)))
*_i32(a,uint32(b)+8)=J+1
cb= *_i32(a,uint32(b))
aG=p|8
K=int32(int64(cb)|int64(ca<<(uint(p)%32)))
al:aH=3
*_i32(a,uint32(b))=int32(uint32(K)>>(uint(aH)%32))
*_i32(a,uint32(b)+4)=aG-aH
L=K&7
if L==0{goto am
}
*_i32(a,uint32(l1))=L
i=L
goto k
aa:b7= *_i32(a,uint32(b)+4)
p=b7
goto l
Z:aE= *_i32(a,uint32(b)+4)
if aE!=0{goto an
}
G= *_i32(a,uint32(b)+8)
b4= *_i32(a,uint32(b)+16)
if G==b4{goto ao
}
b5=int32(*_u8(a,uint32(G)))
*_i32(a,uint32(b)+8)=G+1
b6= *_i32(a,uint32(b))
H=7
I=b5|b6
ap: *_i32(a,uint32(b)+4)=H
aF=1
*_i32(a,uint32(b))=int32(uint32(I)>>(uint(aF)%32))
if I&aF!=0{p=H
goto l
}
*_i32(a,uint32(l1))=0
e=1
goto b
ab:b2= *_i32(a,uint32(l1))
i=b2
goto k
an:b3= *_i32(a,uint32(b))
H=aE-1
I=b3
goto ap
ao:e=2
goto b
ak:b8= *_i32(a,uint32(b))
aG=p
K=b8
goto al
am:aI=1
*_i32(a,uint32(l1))=aI
*_i32(a,uint32(l3)+576)=0
e=aI
goto b
m: *_i32(a,uint32(b))=int32(uint32(S)>>(uint(i)%32))
*_i32(a,uint32(b)+4)=aM-i
aN=1
cf= *_i32(a,uint32(i<<2)+uint32(_consts[148]))
cg= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=int32(int64(cf&S)+int64(aN<<(uint(cg)%32)))
*_i32(a,uint32(l3)+576)=0
aO=aN
goto ac
ah:cc= *_i32(a,uint32(b))
aM=N
S=cc
goto m
aj:aM=u+8
S=R
goto m
ad:return 0
ae:d= -25
goto a
af:if l0!=0{goto aq
}
ar:d=1
goto a
aq:base.MemoryFill(m,T,int32(0),l0)
goto ar
S:cm= *_i32(a,uint32(b))
w=cm
aQ=v
goto U
T:d=2
goto a
V:aR= -5
goto W
X:aS=5
goto Y
e:if uint32(E)<uint32(l0){a1=0
a2=am
f=E
goto M
}
goto c
n:am=br
E=f+1
goto e
as:cJ=j-aZ
*_u8(a,uint32(f+W))=uint8(cJ)
br=j
goto n
N:if 15<=uint32(g){goto at
}
r= *_i32(a,uint32(l3)+16)
a3= *_i32(a,uint32(l3)+24)
if r==a3{goto o
}
cs=int32(*_u8(a,uint32(r)))
a4=r+1
*_i32(a,uint32(l3)+16)=a4
X=g+8
*_i32(a,uint32(l3)+12)=X
ct= *_i32(a,uint32(l3)+8)
a5=int32(int64(ct)|int64(cs<<(uint(g)%32)))
*_i32(a,uint32(l3)+8)=a5
if 6<uint32(g){goto au
}
if a3==a4{goto o
}
cu=int32(*_u8(a,uint32(r)+1))
*_i32(a,uint32(l3)+16)=r+2
a6=g|16
*_i32(a,uint32(l3)+12)=a6
cv= *_i32(a,uint32(l3)+8)
a7=int32(int64(cv)|int64(cu<<(uint(X)%32)))
*_i32(a,uint32(l3)+8)=a7
s=a7
y=a6
p:z=x+s&255<<2
Y=int32(*_u8(a,uint32(z)))
if 9<=uint32(Y){goto av
}
bb=s
bc=y
bd=Y
be=z
aw:bf=bd&255
*_i32(a,uint32(l3)+8)=int32(uint32(bb)>>(uint(bf)%32))
*_i32(a,uint32(l3)+12)=bc-bf
bg=int32(*_u16(a,uint32(be)+2))
*_i32(a,uint32(h)+12)=bg
j=bg
ax:if j==0{goto ay
}
if uint32(aZ)<uint32(j){goto as
}
cE= *_i32(a,uint32(l3)+12)
C=cE
c=j
goto O
o:aa=0
t= *_i32(a,uint32(b)+4)
if t==aa{goto az
}
ab= *_i32(a,uint32(b))
A=x+ab&255<<2
B=int32(*_u8(a,uint32(A)))
if uint32(B)<=8{goto aA
}
if uint32(t)<9{ad=aa
goto q
}
bh=2
cA= *_i32(a,uint32(B<<(uint(bh)%32))+uint32(_consts[148]))
cB=int32(*_u16(a,uint32(A)+2))
bi=A+int32(uint32(cA&ab)>>6)&67108860+cB<<(uint(bh)%32)
bj=int32(*_u8(a,uint32(bi)))
if uint32(t-8)<uint32(bj){ad=aa
goto q
}
bk=bi
ac=bj+8
aB: *_i32(a,uint32(b))=int32(uint32(ab)>>(uint(ac)%32))
*_i32(a,uint32(b)+4)=t-ac
bl=bk
aC:cC=int32(*_u16(a,uint32(bl)+2))
*_i32(a,uint32(h+12))=cC
ad=1
q:ae=ad
r:if ae==0{goto aD
}
cD= *_i32(a,uint32(h)+12)
j=cD
goto ax
at:cr= *_i32(a,uint32(b))
s=cr
y=g
goto p
au:s=a5
y=X
goto p
av:a8=8
a9=int32(uint32(s)>>(uint(a8)%32))
Z=2
cw= *_i32(a,uint32(Y<<(uint(Z)%32))+uint32(_consts[149]))
cx=int32(*_u16(a,uint32(z)+2))
ba=z+a9&cw&127<<(uint(Z)%32)+cx<<(uint(Z)%32)
cy=int32(*_u8(a,uint32(ba)))
bb=a9
bc=y-a8
bd=cy
be=ba
goto aw
az:cz=int32(*_u8(a,uint32(x)))
if cz==0{bl=x
goto aC
}
ae=0
goto r
aA:if uint32(B)<=uint32(t){bk=A
ac=B
goto aB
}
ae=0
goto r
aD:aD=65535
goto d
ay:bm=0
*_u8(a,uint32(f+W))=uint8(bm)
br=bm
goto n
s: *_i32(a,uint32(l3)+8)=int32(uint32(aj)>>(uint(c)%32))
*_i32(a,uint32(l3)+12)=bq-c
cI= *_i32(a,uint32(c<<2)+uint32(_consts[148]))
ak=int32(int64(cI&aj)+int64(int32(1)<<(uint(c)%32)))
al=ak+f
if uint32(l0)<uint32(al){goto aE
}
if ak==0{am=c
E=al
goto e
}
base.MemoryFill(m,f+W,int32(0),ak)
am=c
E=al
goto e
P:cF= *_i32(a,uint32(b))
bq=C
aj=cF
goto s
R:bq=D+8
aj=ai
goto s
aE:d= -8
goto a
w:cK= *_i32(a,uint32(b))
bt=bs-1
ao=cK
goto y
x:aB=2
aC=4
goto g
z:aq=bx
goto A
B:k=319951120
l=l3+292
ar=0
aF: *_i32(a,uint32(l))=k
bC=4
*_i32(a,uint32(l-bC))=k-67372036
*_i32(a,uint32(l-8))=k-134744072
*_i32(a,uint32(l-12))=k-202116108
bD=k+269488144
bE=ar+bC
if bz&-4!=bE{k=bD
l=l+16
ar=bE
goto aF
}
if bB==0{goto E
}
bF=ar+5
bG=bD-269488144
goto C
F: *_i32(a,uint32(l3)+268)=0
goto L
G:au=bJ
bK=bv
aG:av=au+bu
aw=int32(*_u8(a,uint32(av)))
bL=int32(*_u8(a,uint32(n+aw)))
*_u8(a,uint32(av))=uint8(bL)
*_u8(a,uint32(o))=uint8(bL)
bM=aw+1
if bM!=0{goto aH
}
aI:bN=1
bO=av+bN
ax=int32(*_u8(a,uint32(bO)))
bP=int32(*_u8(a,uint32(n+ax)))
*_u8(a,uint32(bO))=uint8(bP)
*_u8(a,uint32(o))=uint8(bP)
bQ=ax+bN
if bQ!=0{goto aJ
}
aK:ay=aw|bK|ax
az=au+2
if l0&-2!=az{au=az
bK=ay
goto aG
}
if l0&1==0{bW=ay
goto K
}
bR=az
bS=ay
goto H
aH:base.MemoryCopy(m,n,o,bM)
goto aI
aJ:base.MemoryCopy(m,n,o,bQ)
goto aK
I:base.MemoryCopy(m,n,o,bV)
goto J
}
func Fn31251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,bW,aE,v,h,P,aF,aG,Q,R,S,A,bX,bY,bZ,aH int32
var T,U,d,aI,b0,aJ,V,aK,W,B,aL,b1,aM,b2,aN,b3 int32
var aO,C,aP,aQ,b4,b5,b6,b7,o,X,aR,Y,i,b,b8,b9 int32
var ca,aS,j,aT,Z,aU,aV,p,aW,aX,cb,cc,aa,cd,ce,ab int32
var aY,aZ,a0,a1,ac,a2,a3,cf,a4,a5,a6,ad,cg,ch,a7,ae int32
var ci,cj,a8,ck,cl,c,cm,cn,af,co,a9,cp,cq,cr,w,cs int32
var ba,bb,bc,bd,be,bf,bg,ag,ah,x,D,k,E,e,f,l int32
var bh,bi,ai,bj,q,aj,F,bk,G,bl,ak,bm,al,am,bn,bo int32
var bp,an,ao,ct,cu,cv,cw,ap,aq,cx,cy,cz,n,H,I,bq int32
var br,bs,ar,y,bt,cA,bu,cB,cC,bv,bw,bx,by,bz,as,bA int32
var r,at,J,bB,K,bC,au,bD,av,aw,bE,bF,bG,ax,L,bH int32
var s,cD,bI,cE,bJ,bK,bL,bM,ay,bN,bO,t,az,N,bP,O int32
var bQ,aA,bR,aB,aC,bS,bT,bU,aD,bV,z,cF,cG,g int32
u=0
bW=m.G0
aE=16
v=bW-aE
m.G0=v
h= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(h)+6)
aF=8
aG=int32(uint32((P^base.I32_rotr(P,aE))&-16711936)>>(uint(aF)%32))^base.I32_rotr(P,aF)
if aG==u{d=u
goto d
}
Q=aG
R=u
g:S=int32(uint32(Q+R)>>1)
A=h+6+S*11
bX=int32(*_u8(a,uint32(A)+5))
bY=int32(*_u8(a,uint32(A)+4))
bZ=int32(*_u8(a,uint32(A)+6))
aH=bX<<8|bY<<16|bZ
if uint32(l2)<uint32(aH){goto h
}
if uint32(l2)<=uint32(aH){goto i
}
T=Q
U=S+1
j:if uint32(U)<uint32(T){Q=T
R=U
goto g
}
d=0
d:aI= *_i32(a,uint32(l0)+24)
if aI==0{goto k
}
aJ=aI
l:if d==0{g=u
goto a
}
V= *_i32(a,uint32(d))
aK=16
W=8
B=int32(uint32((V^base.I32_rotr(V,aK))&-16711936)>>(uint(W)%32))^base.I32_rotr(V,W)
aL=int32(*_u8(a,uint32(d)+7))
b1=int32(*_u8(a,uint32(d)+6))
aM=b1<<(uint(W)%32)
b2=int32(*_u8(a,uint32(d)+5))
aN=b2<<(uint(aK)%32)
b3=int32(*_u8(a,uint32(d)+4))
aO=b3<<24
C=aL|(aM|(aN|aO))
if B|C==0{g=u
goto a
}
aP= *_i32(a,uint32(aJ)+40)
aQ=base.B2i32(aP==15)
if B==0{goto m
}
if C==0{goto n
}
o=C+h
X= *_i32(a,uint32(o))
aR=16
Y=8
i=int32(uint32((X^base.I32_rotr(X,aR))&-16711936)>>(uint(Y)%32))^base.I32_rotr(X,Y)
b=B+h
b8=int32(*_u8(a,uint32(b)+1))
b9=int32(*_u8(a,uint32(b)))
ca=int32(*_u8(a,uint32(b)+2))
aS=int32(*_u8(a,uint32(b)+3))
j=b8<<(uint(aR)%32)|b9<<24|ca<<(uint(Y)%32)|aS
if j!=0{goto o
}
if i!=0{goto e
}
p:cg=Fn31253(m,l0,b,l1)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
g=cg
a:m.G0=v+16
return g
i:d=A+7
goto d
h:T=S
U=R
goto j
k:b0= *_i32(a,uint32(l0)+12)
aJ=b0
goto l
m:b4=Fn31252(m,l0,C+h,l1,aQ)
a=m.M
b5=m.ExcPending
if b5==0{g=b4
goto a
}
b:return 0
n:b6=Fn31253(m,l0,B+h,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
g=b6
goto a
e:cF=Fn31252(m,l0,o,l1,aQ)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
g=cF
goto a
q:a7= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(v)+12)=0
ae=ad+i+1
if uint32(ae)<=uint32(a7){goto r
}
*_i32(a,uint32(l0)+44)=l1
cj= *_i32(a,uint32(l0)+40)
a8=Fn30786(m,l1,4,a7,ae,cj,v+12)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
*_i32(a,uint32(l0)+40)=a8
cl= *_i32(a,uint32(v)+12)
if cl!=0{goto s
}
*_i32(a,uint32(l0)+36)=ae
c=a8
t:cm=int32(*_u8(a,uint32(o)+6))
cn=int32(*_u8(a,uint32(o)+5))
af=8
co=int32(*_u8(a,uint32(o)+4))
a9=16
cp=int32(*_u8(a,uint32(b)+6))
cq=int32(*_u8(a,uint32(b)+5))
cr=int32(*_u8(a,uint32(b)+4))
if aP==15{goto u
}
w=2
v:cs=int32(*_u8(a,uint32(b)+7))
ba=1
bb=0
bc=ba
bd=cp|(cq<<(uint(af)%32)|cr<<(uint(a9)%32))
be=o+7
bf=b+af
bg=cs
ag=h+(aO+w+aN+aM+aL)
ah=ba
x=cm|(cn<<(uint(af)%32)|co<<(uint(a9)%32))
w:D=be+w
k=bb
E=bc
e=bd
f=bf
l=bg
x:if uint32(e+l)<uint32(x){goto y
}
if uint32(x)<uint32(e){goto z
}
ap=k
A:aq=ah+1
if uint32(i)<uint32(aq){n=ap
H=E
I=aq
goto f
}
cx=int32(*_u8(a,uint32(D)+2))
cy=int32(*_u8(a,uint32(D)+1))
cz=int32(*_u8(a,uint32(D)))
bb=ap
bc=E
bd=e
be=D+3
bf=f
bg=l
ag=ag+(w+3)
ah=aq
x=cx|(cy<<8|cz<<16)
goto w
o:aT=3
Z=aS&aT
aU=b+7
aV=0
if uint32(aT)<=uint32(j-1){goto B
}
a0=aU
a1=aV
C:ac=a0
a2=a1
a3=Z
D:cf=int32(*_u8(a,uint32(ac)))
a4=1
a5=a2+cf+a4
a6=a3-a4
if a6!=0{ac=ac+4
a2=a5
a3=a6
goto D
}
ad=a5
E:if i==0{goto p
}
if ad!=0{goto q
}
goto e
B:p=aU
aW=aV
aX=j-Z
F:cb=int32(*_u8(a,uint32(p+12)))
cc=int32(*_u8(a,uint32(p+8)))
aa=4
cd=int32(*_u8(a,uint32(p+aa)))
ce=int32(*_u8(a,uint32(p)))
ab=cb+(cc+(cd+(aW+ce)))+aa
aY=p+16
aZ=aX-aa
if aZ!=0{p=aY
aW=ab
aX=aZ
goto F
}
if Z==0{ad=ab
goto E
}
a0=aY
a1=ab
goto C
s:g=0
goto a
r:ci= *_i32(a,uint32(l0)+40)
c=ci
goto t
u:w=3
goto v
G:if uint32(I)<=uint32(i){goto H
}
if uint32(j)<uint32(H){z=n
goto c
}
by=l+1
bz=3
as=by&bz
bA=0
if uint32(bz)<=uint32(l){goto I
}
au=n
bD=bA
J:av=e+bD
aw=c+au<<2
bE=as
K: *_i32(a,uint32(aw))=av
bF=1
bG=bE-bF
if bG!=0{av=av+bF
aw=aw+4
bE=bG
goto K
}
ax=au+as
L:if uint32(j)<=uint32(H){z=ax
goto c
}
L=ax
bH=H
s=f
M:cD=int32(*_u8(a,uint32(s)+1))
bI=cD<<8
cE=int32(*_u8(a,uint32(s)))
bJ=cE<<16
bK=int32(*_u8(a,uint32(s)+3))
bL=bK+1
bM=3
ay=bL&bM
bN=int32(*_u8(a,uint32(s)+2))
bO=0
if uint32(bM)<=uint32(bK){goto N
}
aA=L
bR=bO
O:aB=c+aA<<2
aC=bR+bJ+bI+bN
bS=ay
P: *_i32(a,uint32(aB))=aC
bT=1
bU=bS-bT
if bU!=0{aB=aB+4
aC=aC+bT
bS=bU
goto P
}
aD=aA+ay
Q:bV=bH+1
if uint32(bV)<uint32(j){L=aD
bH=bV
s=s+4
goto M
}
z=aD
c: *_i32(a,uint32(c+z<<2))=0
g=c
goto a
f:goto G
y:bh=l+1
bi=3
ai=bh&bi
bj=0
if uint32(bi)<=uint32(l){goto R
}
ak=k
bm=bj
S:al=e+bm
am=c+ak<<2
bn=ai
T: *_i32(a,uint32(am))=al
bo=1
bp=bn-bo
if bp!=0{al=al+bo
am=am+4
bn=bp
goto T
}
an=ak+ai
U:ao=E+1
if uint32(j)<uint32(ao){n=an
H=ao
I=ah
goto f
}
ct=int32(*_u8(a,uint32(f)+2))
cu=int32(*_u8(a,uint32(f)+1))
cv=int32(*_u8(a,uint32(f)))
cw=int32(*_u8(a,uint32(f)+3))
k=an
E=ao
e=ct|(cu<<8|cv<<16)
f=f+4
l=cw
goto x
R:q=c+k<<2
aj=bj
V:F=e+aj
*_i32(a,uint32(q))=F
*_i32(a,uint32(q+12))=F+3
*_i32(a,uint32(q+8))=F+2
bk=4
*_i32(a,uint32(q+bk))=F+1
G=aj+bk
if bh&508!=G{q=q+16
aj=G
goto V
}
bl=k+G
if ai==0{an=bl
goto U
}
ak=bl
bm=G
goto S
z: *_i32(a,uint32(c+k<<2))=x
ap=k+1
goto A
H:bq=c+n<<2
*_i32(a,uint32(bq))=x
br=n+1
if uint32(i)<=uint32(I){z=br
goto c
}
bs=br
ar=bq+4
y=ag
bt=I
W:cA=int32(*_u8(a,uint32(y+9)))
bu=8
cB=int32(*_u8(a,uint32(y+bu)))
cC=int32(*_u8(a,uint32(y+7)))
*_i32(a,uint32(ar))=cA|(cB<<(uint(bu)%32)|cC<<16)
bv=1
bw=bs+bv
bx=bt+bv
if uint32(bx)<uint32(i){bs=bw
ar=ar+4
y=w+3+y
bt=bx
goto W
}
z=bw
goto c
I:r=c+n<<2
at=bA
X:J=e+at
*_i32(a,uint32(r))=J
*_i32(a,uint32(r+12))=J+3
*_i32(a,uint32(r+8))=J+2
bB=4
*_i32(a,uint32(r+bB))=J+1
K=at+bB
if by&508!=K{r=r+16
at=K
goto X
}
bC=n+K
if as==0{ax=bC
goto L
}
au=bC
bD=K
goto J
N:t=c+L<<2
az=bO
Y:N=az+(bI+bJ+bN)
*_i32(a,uint32(t))=N
*_i32(a,uint32(t+12))=N+3
*_i32(a,uint32(t+8))=N+2
bP=4
*_i32(a,uint32(t+bP))=N+1
O=az+bP
if bL&508!=O{t=t+16
az=O
goto Y
}
bQ=L+O
if ay==0{aD=bQ
goto Q
}
aA=bQ
bR=O
goto O
}
func Fn31492(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,bl,b,s,C,D,bm,bn,bo,bp,bq,br,bs,O,ae,aA int32
var aB,aC,af,w,bt,aD,aE,aF,aG,aH,P,aI,aJ,aK,aL,aM int32
var ag,E,ah,F,t,ai,x,aj,f,ak,q,G,al,bu,bv,bw int32
var Q,aN,bx,am,by,bz,aO,bA,y,aP,aQ,bB,bC,aR,an,bD int32
var r,bE,R,bF,ao,bG,bH,aS,bI,ap,bJ,aT,bK,bL,aU,H int32
var aq,u,d,c,aV,aW,aX,z,S,bM,ar,g,aY,aZ,a0,a1 int32
var T,U,as,h,bN,bO,bP,at,bQ,a2,i,bR,a3,a4,V,a5 int32
var A,W,bS,a6,a7,a8,a9,au,X,Y,e,bT,bU,bV,ba,bW int32
var bb,av,bc,bX,bY,bd,be,aw,I,Z,aa,bf,B,ab,bZ,ax int32
var j,bg,bh,bi,bj,ac,ad,ay,k,b0,b1,b2,az,bk,b3,l int32
var n,o,p,J,K,L,N int32
var b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj int64
var ck,cl,cm,cn,co,cp,cq,cr int64
v=0
bl=m.G0
b=bl-16
m.G0=b
s= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+64)
D= *_i32(a,uint32(l0)+68)
if l2==v{goto s
}
bm= *_i32(a,uint32(l0))
switch bm{case 0:goto t
case 1:aE=D
aF=s
aG=v
aH=C
goto g
case 2:goto u
default:J=v
K=D
L=s
N=C
}
c: *_i32(a,uint32(l0)+72)=L
*_i32(a,uint32(l0)+68)=K
*_i32(a,uint32(l0)+64)=N
m.G0=b+16
return J
s:J=v
K=D
L=s
N=C
goto c
b: *_i32(a,uint32(l0))=3
J=p
K=l
L=n
N=o
goto c
h:E=v
F=aM
ai=aI
aj=aJ
ak=aK
G=aL
ag=E
ah=F
t=ai
x=aj
f=ak
q=G
i:if ah==0{goto v
}
y=ag
w:aP= *_i32(a,uint32(l0)+92)
if aP==0{goto x
}
aQ=aP-1
*_i32(a,uint32(l0)+92)=aQ
if l1!=0{goto y
}
z:aR=y+1
if l2!=aR{y=aR
goto w
}
J=l2
K=t
L=x
N=q
goto c
u:aI=D
aJ=s
aK=v
aL=C
aM=1
goto h
d:l=D
n=P
o=C
p=0
goto b
A:J=1
K=w
L=af
N=w
goto c
g:aI=aE
aJ=aF
aK=aG
aL=aH
aM=0
goto h
t:bn= *_i32(a,uint32(l0)+164)
bo=Fn30803(m,bn,2)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=0{P=s
goto d
}
bq= *_i32(a,uint32(l0)+164)
br=Fn30817(m,bq,b+12,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=1{P=s
goto d
}
O=int32(*_u8(a,uint32(b)+12))
*_i32(a,uint32(l0)+44)=O&128
ae=O&31
*_i32(a,uint32(l0)+40)=ae
aA=int32(1)<<(uint(O)%32)
*_i32(a,uint32(l0)+48)=aA-256
if 16<uint32(ae){P=s
goto d
}
aB=9
*_i32(a,uint32(l0)+52)=aB
*_i32(a,uint32(l0)+56)=int32(uint32(O)>>7)
if uint32(aB)<uint32(ae){goto B
}
aC=aA-255
C: *_i32(a,uint32(l0)+60)=aC
af=0
w=Fn31493(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if 255<uint32(w){P=af
goto d
}
if l1!=0{goto D
}
E:aD=1
if l2==aD{goto A
}
*_i32(a,uint32(l0))=1
aE=w
aF=af
aG=aD
aH=w
goto g
a:return 0
B:aC=256
goto C
D: *_u8(a,uint32(l1))=uint8(w)
goto E
j:l=Q
n=x
o=0
p=f
goto b
k:l=u
n=d
o=c
p=f
goto b
l:l=I
n=Z
o=aa
p=f
goto b
F:l=u
n=d
o=c
p=f
goto b
m:goto F
e:bf= *_i32(a,uint32(l0)+92)
B= *_i32(a,uint32(l0)+96)
if uint32(B)<=uint32(bf){goto G
}
az=bf
H:bk=1
*_i32(a,uint32(l0)+92)=az+bk
b3= *_i32(a,uint32(l0)+88)
*_u8(a,uint32(b3+az))=uint8(I)
*_i32(a,uint32(l0))=2
E=f
F=bk
ai=I
aj=Z
G=aa
ag=E
ah=F
t=ai
x=aj
q=G
goto i
f:aV=d-256
aW= *_i32(a,uint32(l0)+56)
if uint32(aV)<uint32(aW){a2=d
goto n
}
if uint32(aW)<uint32(aV){l=u
n=d
o=c
p=f
goto b
}
aX= *_i32(a,uint32(l0)+92)
z= *_i32(a,uint32(l0)+96)
if uint32(z)<=uint32(aX){goto I
}
at=aX
J: *_i32(a,uint32(l0)+92)=at+1
bQ= *_i32(a,uint32(l0)+88)
*_u8(a,uint32(bQ+at))=uint8(u)
if 256<=uint32(c){a2=c
goto n
}
I=c
Z=d
aa=c
goto e
o:if uint32(H)<256{I=H
Z=H
aa=aq
goto e
}
u=aU
d=H
c=aq
goto f
v:al=Fn31493(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if al<0{l=t
n=x
o=q
p=f
goto b
}
if al!=256{goto K
}
bv= *_i32(a,uint32(l0)+44)
if bv==0{goto L
}
bw=1
*_u8(a,uint32(l0)+32)=uint8(bw)
Q=0
*_i32(a,uint32(l0)+56)=Q
aN=Fn31493(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if aN<0{goto j
}
am=aN
M:if am!=256{goto N
}
by= *_i32(a,uint32(l0)+44)
if by==0{goto O
}
bz=1
*_u8(a,uint32(l0)+32)=uint8(bz)
*_i32(a,uint32(l0)+56)=0
aO=Fn31493(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if 0<=aO{am=aO
goto M
}
goto j
K:aU=t
H=al
aq=q
goto o
L:u=t
d=256
c=q
goto f
N:aU=Q
H=am
aq=0
goto o
O:u=Q
d=256
c=0
goto f
x:an= *_i32(a,uint32(l0)+56)
bD= *_i32(a,uint32(l0)+48)
if uint32(an)<uint32(bD){goto P
}
Q: *_i32(a,uint32(l0))=1
E=y
F=0
ak=y
G=x
ag=E
ah=F
f=ak
q=G
goto i
y:bB= *_i32(a,uint32(l0)+88)
bC=int32(*_u8(a,uint32(bB+aQ)))
*_u8(a,uint32(l1+y))=uint8(bC)
goto z
P:r= *_i32(a,uint32(l0)+84)
if uint32(r)<=uint32(an){goto R
}
ap=an
S:bJ= *_i32(a,uint32(l0)+76)
aT=1
*_u16(a,uint32(bJ+ap<<(uint(aT)%32)))=uint16(q)
bK= *_i32(a,uint32(l0)+80)
*_u8(a,uint32(bK+ap))=uint8(t)
bL= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=bL+aT
goto Q
R:bE= *_i32(a,uint32(l0)+168)
if r!=0{goto T
}
R=512
U:bF= *_i32(a,uint32(l0)+76)
ao=Fn30732(m,bE,3,r,R,bF,b+12)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0)+76)=ao
bH= *_i32(a,uint32(b)+12)
if bH!=0{l=t
n=x
o=q
p=y
goto b
}
aS=ao+R<<1
*_i32(a,uint32(l0)+80)=aS
if r!=0{goto V
}
W: *_i32(a,uint32(l0)+84)=R
bI= *_i32(a,uint32(l0)+56)
ap=bI
goto S
T:R=int32(uint32(r)>>2)+r
goto U
V:base.MemoryCopy(m,aS,ao+r<<1,r)
goto W
n:i=l0+100
bR= *_i32(a,uint32(l0)+76)
a3=bR
a4=a2
X:if a3==0{l=u
n=d
o=c
p=f
goto b
}
V= *_i32(a,uint32(l0)+88)
a5= *_i32(a,uint32(l0)+92)
A= *_i32(a,uint32(l0)+96)
if uint32(A)<=uint32(a5){goto Y
}
bb=V
av=a5
Z:bc=a4-256
bX= *_i32(a,uint32(l0)+80)
bY=int32(*_u8(a,uint32(bc+bX)))
bd=1
*_i32(a,uint32(l0)+92)=av+bd
*_u8(a,uint32(bb+av))=uint8(bY)
be= *_i32(a,uint32(l0)+76)
aw=int32(*_u16(a,uint32(be+bc<<(uint(bd)%32))))
if 255<uint32(aw){a3=be
a4=aw
goto X
}
I=aw
Z=d
aa=c
goto e
I:S=z+int32(uint32(z)>>1)+4
bM= *_i32(a,uint32(l0)+168)
ar= *_i32(a,uint32(l0)+88)
g=l0+100
if ar!=g{goto aa
}
aZ=0
*_i32(a,uint32(l0)+88)=aZ
a0=65536
if uint32(a0)<=uint32(S){goto ab
}
a1=S
ac:T=aZ
U=a1
as=0
p:h=Fn30786(m,bM,1,T,U,as,b+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+88)=h
bO= *_i32(a,uint32(b)+12)
if bO!=0{goto k
}
if T==0{goto ad
}
ae: *_i32(a,uint32(l0)+96)=U
bP= *_i32(a,uint32(l0)+92)
at=bP
goto J
af:if z==65536{goto k
}
T=z
U=aY
as=ar
goto p
aa:aY=65536
if uint32(aY)<uint32(S){goto af
}
T=z
U=S
as=ar
goto p
ab:a1=a0
goto ac
ad:b4= *_i64(a,uint32(g)+56)
*_i64(a,uint32(h)+56)=b4
b5= *_i64(a,uint32(g)+48)
*_i64(a,uint32(h)+48)=b5
b6= *_i64(a,uint32(g)+40)
*_i64(a,uint32(h)+40)=b6
b7= *_i64(a,uint32(g)+32)
*_i64(a,uint32(h)+32)=b7
b8= *_i64(a,uint32(g)+24)
*_i64(a,uint32(h)+24)=b8
b9= *_i64(a,uint32(g)+16)
*_i64(a,uint32(h)+16)=b9
ca= *_i64(a,uint32(g)+8)
*_i64(a,uint32(h)+8)=ca
cb= *_i64(a,uint32(g))
*_i64(a,uint32(h))=cb
goto ae
Y:W=A+int32(uint32(A)>>1)+4
bS= *_i32(a,uint32(l0)+168)
if V!=i{goto ag
}
a7=0
*_i32(a,uint32(l0)+88)=a7
a8=65536
if uint32(a8)<=uint32(W){goto ah
}
a9=W
ai:au=a7
X=a9
Y=0
q:e=Fn30786(m,bS,1,Y,X,au,b+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(l0)+88)=e
bU= *_i32(a,uint32(b)+12)
if bU!=0{goto m
}
if Y==0{goto aj
}
ba=e
ak: *_i32(a,uint32(l0)+96)=X
bW= *_i32(a,uint32(l0)+92)
bb=ba
av=bW
goto Z
ag:if uint32(W)<=65536{au=V
X=W
Y=A
goto q
}
a6=65536
if A==a6{goto m
}
au=V
X=a6
Y=A
goto q
ah:a9=a8
goto ai
aj:cc= *_i64(a,uint32(i)+56)
*_i64(a,uint32(e)+56)=cc
cd= *_i64(a,uint32(i)+48)
*_i64(a,uint32(e)+48)=cd
ce= *_i64(a,uint32(i)+40)
*_i64(a,uint32(e)+40)=ce
cf= *_i64(a,uint32(i)+32)
*_i64(a,uint32(e)+32)=cf
cg= *_i64(a,uint32(i)+24)
*_i64(a,uint32(e)+24)=cg
ch= *_i64(a,uint32(i)+16)
*_i64(a,uint32(e)+16)=ch
ci= *_i64(a,uint32(i)+8)
*_i64(a,uint32(e)+8)=ci
cj= *_i64(a,uint32(i))
*_i64(a,uint32(e))=cj
bV= *_i32(a,uint32(l0)+88)
ba=bV
goto ak
G:ab=B+int32(uint32(B)>>1)+4
bZ= *_i32(a,uint32(l0)+168)
ax= *_i32(a,uint32(l0)+88)
j=l0+100
if ax!=j{goto al
}
bh=0
*_i32(a,uint32(l0)+88)=bh
bi=65536
if uint32(bi)<=uint32(ab){goto am
}
bj=ab
an:ac=bh
ad=bj
ay=0
r:k=Fn30786(m,bZ,1,ac,ad,ay,b+12)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(l0)+88)=k
b1= *_i32(a,uint32(b)+12)
if b1!=0{goto l
}
if ac==0{goto ao
}
ap: *_i32(a,uint32(l0)+96)=ad
b2= *_i32(a,uint32(l0)+92)
az=b2
goto H
aq:if B==65536{goto l
}
ac=B
ad=bg
ay=ax
goto r
al:bg=65536
if uint32(bg)<uint32(ab){goto aq
}
ac=B
ad=ab
ay=ax
goto r
am:bj=bi
goto an
ao:ck= *_i64(a,uint32(j)+56)
*_i64(a,uint32(k)+56)=ck
cl= *_i64(a,uint32(j)+48)
*_i64(a,uint32(k)+48)=cl
cm= *_i64(a,uint32(j)+40)
*_i64(a,uint32(k)+40)=cm
cn= *_i64(a,uint32(j)+32)
*_i64(a,uint32(k)+32)=cn
co= *_i64(a,uint32(j)+24)
*_i64(a,uint32(k)+24)=co
cp= *_i64(a,uint32(j)+16)
*_i64(a,uint32(k)+16)=cp
cq= *_i64(a,uint32(j)+8)
*_i64(a,uint32(k)+8)=cq
cr= *_i64(a,uint32(j))
*_i64(a,uint32(k))=cr
goto ap
}
func Fn32235(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,cq,i,cr,e,cs,ct,cu,cv,cw,cx,cy,cz,cA,j,b int32
var cB,cC,cD,cE,aR,q,g,cF,cG,cH,H,c,cI,cJ,cK,ab int32
var cL,cM,cN,cO,I,r,cP,cQ,cR,aS,aT,cS,cT,aU,J,aV int32
var cU,aW,cV,cW,cX,cY,aX,K,h,cZ,c0,c1,ac,c2,aY,aZ int32
var c3,c4,a0,a1,c5,ad,c6,a2,ae,a3,s,c7,c8,a4,a5,a6 int32
var c9,da,db,dc,a7,dd,de,df,a8,a9,L,ba,dg,af,ag,ah int32
var bb,bc,dh,ai,bd,be,N,bf,bg,O,di,dj,dk,bh,bi,dl int32
var dm,dn,do,dp,bj,aj,dq,dr,ds,bk,ak,k,bl,bm,dt,t int32
var du,dv,bn,dw,bo,al,bp,dx,bq,br,dy,bs,bt,bu,am,P int32
var an,ao,dz,u,dA,dB,bv,dC,bw,ap,bx,dD,by,bz,dE,bA int32
var bB,aq,bC,bD,bE,ar,dF,bF,l,Q,R,dG,dH,S,bG,dI int32
var bH,dJ,bI,as,bJ,dK,bK,bL,dL,bM,bN,at,dM,dN,v,w int32
var x,y,n,z,dO,T,bO,bP,bQ,U,bR,V,W,dP,au,dQ int32
var bS,dR,bT,dS,av,bU,bV,bW,aw,ax,dT,bX,bY,f,dU,bZ int32
var dV,b0,dW,dX,b1,dY,d,dZ,b2,A,d0,B,d1,d2,d3,d4 int32
var d5,d6,d7,d8,d9,b3,b4,ea,X,C,eb,ay,D,ec,E,ed int32
var ee,ef,az,b5,eg,b6,b7,eh,aA,b8,ei,b9,Y,ej,ca,cb int32
var aB,aC,aD,aE,cc,cd,ek,el,em,ce,en,o,eo,aF,aG,cf int32
var ep,p,eq,cg,er,ch,aH,aI,aJ,ci,es,aK,aL,aM,et,cj int32
var ck,eu,cl,ev,Z,ew,cm,ex,ey,cn,ez,F,eA,eB,aN,eC int32
var aO int32
var eD,eE,co,eF int64
var aP,aQ,cp,aa float64
_,_,_,_,_,_=ct,cv,cx,cM,d0,eA
G=0
cq=m.G0
i=cq-32
m.G0=i
cr= *_i32(a,uint32(l2))
if G<cr{aO=G
goto n
}
e=Fn35679(m,0,9148276,l2)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn35666(m,e,9148086,e,l2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn35666(m,e,l0,e,l2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn35666(m,e,8602484,e,l2)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l2))
if cz<=0{goto A
}
aN=G
B:if e==0{aO=aN
goto n
}
Fn35641(m,e)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
aO=aN
n:m.G0=i+32
return aO
a:return 0
A:if e==0{goto C
}
cA= *_i32(a,uint32(e)+108)
j=cA
D:b=Fn35895(m,i+12,j,l2)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(l2))
if 0<cC{F=G
goto c
}
if e==0{goto E
}
cD= *_i32(a,uint32(e)+104)
cE= *_i32(a,uint32(e)+108)
aR=base.B2i32(cD<cE-1)
F:if aR==0{goto G
}
q=2147483647
H:g=Fn35654(m,e,0,l2)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(l2))
if 0<cG{goto b
}
if g==0{goto I
}
cH= *_i32(a,uint32(g))
H=cH
J:c=Fn37981(m,H,i+8,10)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(i)+8)
cK=Fn37997(m,H)
a=m.M
if cJ-H!=cK{goto f
}
if c<0{goto f
}
ab= *_i32(a,uint32(b)+4)
if ab<=c{goto K
}
aW=ab
L:if c<aW{goto M
}
N:if g==0{goto O
}
cX= *_i32(a,uint32(g)+104)
cY= *_i32(a,uint32(g)+108)
aX=base.B2i32(cX<cY-1)
P:if aX!=0{goto Q
}
bi=0
R:dl= *_i32(a,uint32(b)+4)
if c<dl{goto S
}
T:if c<0{goto g
}
do= *_i32(a,uint32(b)+4)
if do<=c{goto g
}
dp= *_i32(a,uint32(b)+16)
*_i32(a,uint32(dp+c<<2))= -2147483391
g:if bi==0{goto U
}
if c<q{goto V
}
bj=q
W:aj=bj
X:if g!=0{goto Y
}
Z:if e==0{goto aa
}
dr= *_i32(a,uint32(e)+104)
ds= *_i32(a,uint32(e)+108)
bk=base.B2i32(dr<ds-1)
ab:if bk!=0{q=aj
goto H
}
ak=aj
ac:k= *_i32(a,uint32(b)+4)
if l1==0{goto ad
}
bD=b+4
bE=b+16
if 0<k{bF=k
l=bE
Q=j
R=bD
goto o
}
v=k
w=bE
x=0
y=j
n=bD
d:z=Fn34278(m,v<<2)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(i)+8)=z
if z!=0{goto ae
}
*_i32(a,uint32(l2))=7
cn=0
af:Fn34280(m,cn)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
F=0
c:eA=Fn35896(m,b)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
aN=F
goto B
C:j=0
goto D
o:dG= *_i32(a,uint32(l))
dH= *_i32(a,uint32(dG))
if dH!=0{goto ag
}
S=1
ah:bG=0
dI= *_i32(a,uint32(b)+4)
bH=dI-1
if bG<bH{goto ai
}
bN=bH
aj: *_i32(a,uint32(b)+4)=bN
at= *_i32(a,uint32(b)+4)
if at<=0{v=at
w=l
x=S
y=Q
n=R
goto d
}
dM= *_i32(a,uint32(l))
dN= *_i32(a,uint32(dM))
if dN==0{S=S+1
goto ah
}
v=at
w=l
x=S
y=Q
n=R
goto d
b:ar=0
if g==ar{F=ar
goto c
}
Fn35641(m,g)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
F=ar
goto c
f: *_i32(a,uint32(l2))=3
goto b
E:aR=0
goto F
G:ak=2147483647
goto ac
I:H=0
goto J
K:cL= *_i32(a,uint32(b)+8)
if cL<=c{goto ak
}
I=ab
al:if I<=c{goto am
}
aV=I
an:cU= *_i32(a,uint32(l2))
if 0<cU{goto b
}
aW=aV
goto L
ak:cM=Fn35902(m,b,c+1,l2)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(b)+4)
I=cO
goto al
am:r=I
ao:if-1<=r{goto ap
}
aq:cQ=Fn35902(m,b,r+1,l2)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aS= *_i32(a,uint32(b)+4)
if cQ==0{J=aS
goto ar
}
aT=aS
as:cS= *_i32(a,uint32(b)+16)
*_i32(a,uint32(cS+aT<<2))=0
cT= *_i32(a,uint32(b)+4)
aU=cT+1
*_i32(a,uint32(b)+4)=aU
J=aU
ar:if J<=c{r=J
goto ao
}
aV=J
goto an
ap:cP= *_i32(a,uint32(b)+8)
if r<cP{aT=r
goto as
}
goto aq
M:cV= *_i32(a,uint32(b)+16)
cW= *_i32(a,uint32(cV+c<<2))
if cW!=0{goto f
}
goto N
O:aX=0
goto P
Q:K=1
at:h=Fn35654(m,g,0,l2)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(l2))
if 0<c0{goto p
}
if h==0{goto au
}
c1= *_i32(a,uint32(h))
ac=c1
av:c2=Fn37990(m,ac,8471742)
a=m.M
if c2!=0{goto aw
}
aY=i+4
aZ=0
if l2!=0{goto ax
}
ay:s=0
q:c7= *_i32(a,uint32(l2))
if 0<c7{goto p
}
c8= *_i32(a,uint32(i)+4)
if c8!=3{goto h
}
a4= *_i32(a,uint32(s))
if uint32(a4-32768)<4294901760{goto h
}
a5= *_i32(a,uint32(s)+4)
if uint32(a5-13)<4294967284{goto h
}
a6= *_i32(a,uint32(s)+8)
if 4294967264<uint32(a6-32){goto az
}
h: *_i32(a,uint32(l2))=3
p:if h==0{goto b
}
Fn35641(m,h)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto b
aA:bi=base.B2i32(O&255==0)
goto R
i:if h!=0{goto aB
}
aC:if g==0{goto aD
}
dj= *_i32(a,uint32(g)+104)
dk= *_i32(a,uint32(g)+108)
bh=base.B2i32(dj<dk-1)
aE:if bh!=0{K=O
goto at
}
goto aA
aw:dc=Fn37990(m,ac,9057743)
a=m.M
if dc!=0{O=K
goto i
}
a7=0
if l2!=0{goto aF
}
aG:L=0
r:ba=int32(*_u16(a,uint32(L)))
dg=int32(*(*uint16)(unsafe.Add(a,_consts[150])))
af=ba-dg
if ba==0{N=af
goto e
}
if af!=0{N=af
goto e
}
ag=L+2
ah=25848798
bb=4
aH:bc=int32(*_u16(a,uint32(ag)))
dh=int32(*_u16(a,uint32(ah)))
ai=bc-dh
if bc==0{N=ai
goto e
}
if ai!=0{N=ai
goto e
}
bd=2
be=bb-1
if be!=0{ag=ag+bd
ah=ah+bd
bb=be
goto aH
}
bf=0
aI:if bf!=0{goto aJ
}
bg=a7
aK:O=bg
goto i
az:if c<0{goto s
}
da= *_i32(a,uint32(b)+4)
if da<=c{goto s
}
db= *_i32(a,uint32(b)+16)
*_i32(a,uint32(db+c<<2))=a5<<8|a4<<16|a6
s:O=K
goto i
au:ac=0
goto av
ax:c3= *_i32(a,uint32(l2))
if 0<c3{s=aZ
goto q
}
if h!=0{goto aL
}
a3=1
aM: *_i32(a,uint32(l2))=a3
goto ay
aL:c4= *_i32(a,uint32(h)+4)
a0= *_i32(a,uint32(h)+88)
if a0&-268435456== -536870912{goto aN
}
a2=0
ae=aZ
aO:if aY!=0{goto aP
}
aQ:if ae!=0{s=ae
goto q
}
a3=17
goto aM
aN:a1=a0&268435455
if a1!=0{goto aR
}
ad=26272376
aS:c6= *_i32(a,uint32(ad))
a2=c6
ae=ad+4
goto aO
aR:c5= *_i32(a,uint32(c4+20)+4)
ad=c5+a1<<2
goto aS
aP: *_i32(a,uint32(aY))=a2
goto aQ
aF:dd= *_i32(a,uint32(l2))
if 0<dd{L=a7
goto r
}
if h!=0{goto aT
}
a9=1
aU: *_i32(a,uint32(l2))=a9
goto aG
aT:de= *_i32(a,uint32(h)+4)
df= *_i32(a,uint32(h)+88)
a8=Fn35694(m,de+20,df,i+4)
a=m.M
if a8!=0{L=a8
goto r
}
a9=17
goto aU
e:bf=N
goto aI
aJ:bg=K
goto aK
aB:Fn35641(m,h)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto aC
aD:bh=0
goto aE
S:dm= *_i32(a,uint32(b)+16)
dn= *_i32(a,uint32(dm+c<<2))
if dn!=0{goto g
}
goto T
U:if c<q{aj=q
goto X
}
*_i32(a,uint32(l2))=3
goto b
V:bj=c
goto W
Y:Fn35641(m,g)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto Z
aa:bk=0
goto ab
ad:if ak<k{goto aV
}
P=k
an=j
aW:if 0<P{goto aX
}
bC=P
aY:v=bC
w=b+16
x=0
y=an
n=b+4
goto d
aV:bl=k
bm=j
aZ:dt= *_i32(a,uint32(b)+16)
t=bl-1
du= *_i32(a,uint32(dt+t<<2))
if 0<=t{goto a0
}
a1:bu=bm-base.B2i32(du!=0)
am= *_i32(a,uint32(b)+4)
if ak<am{bl=am
bm=bu
goto aZ
}
P=am
an=bu
goto aW
a0:dv= *_i32(a,uint32(b)+4)
bn=dv-1
if t<bn{goto a2
}
bt=bn
a3: *_i32(a,uint32(b)+4)=bt
goto a1
a2:dw= *_i32(a,uint32(b)+16)
bo=t
al=dw+t<<2
a4:bp=al+4
dx= *_i32(a,uint32(bp))
*_i32(a,uint32(al))=dx
bq=1
br=bo+bq
dy= *_i32(a,uint32(b)+4)
bs=dy-bq
if br<bs{bo=br
al=bp
goto a4
}
bt=bs
goto a3
aX:ao=P
a5:dz= *_i32(a,uint32(b)+16)
u=ao-1
dA= *_i32(a,uint32(dz+u<<2))
if dA!=0{goto a6
}
if 0<=u{goto a7
}
a8:aq= *_i32(a,uint32(b)+4)
if 0<aq{ao=aq
goto a5
}
bC=aq
goto aY
a6:bF=ao
l=b+16
Q=an
R=b+4
goto o
a7:dB= *_i32(a,uint32(b)+4)
bv=dB-1
if u<bv{goto a9
}
bB=bv
ba: *_i32(a,uint32(b)+4)=bB
goto a8
a9:dC= *_i32(a,uint32(b)+16)
bw=u
ap=dC+u<<2
bb:bx=ap+4
dD= *_i32(a,uint32(bx))
*_i32(a,uint32(ap))=dD
by=1
bz=bw+by
dE= *_i32(a,uint32(b)+4)
bA=dE-by
if bz<bA{bw=bz
ap=bx
goto bb
}
bB=bA
goto ba
ag:v=bF
w=l
x=0
y=Q
n=R
goto d
ai:dJ= *_i32(a,uint32(b)+16)
bI=bG
as=dJ+0
bc:bJ=as+4
dK= *_i32(a,uint32(bJ))
*_i32(a,uint32(as))=dK
bK=1
bL=bI+bK
dL= *_i32(a,uint32(b)+4)
bM=dL-bK
if bL<bM{bI=bL
as=bJ
goto bc
}
bN=bM
goto aj
ae:T= *_i32(a,uint32(n))
if T<=0{goto t
}
bO=T&3
bP= *_i32(a,uint32(w))
bQ=0
if 4<=uint32(T){goto bd
}
bU=bQ
be:bV=bU<<2
bW=bO
aw=bP+bV
ax=bV+z
bf:dT= *_i32(a,uint32(aw))
*_i32(a,uint32(ax))=dT
bX=4
bY=bW-1
if bY!=0{bW=bY
aw=aw+bX
ax=ax+bX
goto bf
}
t:f=Fn34278(m,20)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if f!=0{goto bg
}
*_i32(a,uint32(l2))=7
cn=z
goto af
bd:U=0
bR=bQ
bh:V=U+z
W=U+bP
dP= *_i32(a,uint32(W))
*_i32(a,uint32(V))=dP
au=4
dQ= *_i32(a,uint32(W+au))
*_i32(a,uint32(V+au))=dQ
bS=8
dR= *_i32(a,uint32(W+bS))
*_i32(a,uint32(V+bS))=dR
bT=12
dS= *_i32(a,uint32(W+bT))
*_i32(a,uint32(V+bT))=dS
av=bR+au
if T&2147483644!=av{U=U+16
bR=av
goto bh
}
if bO==0{goto t
}
bU=av
goto be
bg:bZ=i+8
dV= *_i32(a,uint32(n))
*_i32(a,uint32(f)+12)=y
*_i32(a,uint32(f)+8)=x
*_i32(a,uint32(f)+4)=dV
b0=0
*_i32(a,uint32(f))=b0
Fn34280(m,b0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dX= *_i32(a,uint32(bZ))
*_i32(a,uint32(f))=dX
b1=0
*_i32(a,uint32(bZ))=b1
dY=m.G0
d=dY-32
m.G0=d
*_i32(a,uint32(d)+28)=b1
dZ=m.G0
b2=16
A=dZ-b2
m.G0=A
d0=Fn37732(m,A)
a=m.M
eD= *_i64(a,uint32(A))
eE= *_i64(a,uint32(A)+8)
m.G0=A+b2
co=1000
eF=base.I64_div_s(eE,co)
aP=base.F64_convert_i64_s(eD*co+eF)
B=Fn33572(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if B!=0{goto bi
}
aQ=aP
bj:b3=16
b4=d+b3
ea=m.G0
X=ea-b3
m.G0=X
C=d+28
eb= *_i32(a,uint32(C))
if 0<eb{goto u
}
cp=float64(8.64e+07)
aa=base.F64_floor(base.F64_div(aQ,cp))
*_i32(a,uint32(d+12))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aQ),base.F64_mul(aa,cp)))
if base.F64_lt(aa,float64(-2.147483648e+09))|base.F64_gt(aa,float64(2.147483647e+09))!=0{goto bk
}
ay=base.I32_trunc_sat_f64_s(aa)
D=X+14
ec=m.G0
E=ec-16
m.G0=E
*_i32(a,uint32(E)+12)=ay
ed=Fn32145(m,ay,D,C)
a=m.M
*_i32(a,uint32(b4))=ed
ee= *_i32(a,uint32(C))
if 0<ee{goto v
}
ef=Fn34595(m,ay,719162,E+12)
a=m.M
if ef!=0{goto bl
}
az=0
b5=1
eg= *_i32(a,uint32(E)+12)
b6=base.I32_rem_s(eg+b5,int32(7))
if b6<az{goto bm
}
b7=b5
bn:eh=b7+b6
*_u8(a,uint32(X+13))=uint8(eh)
aA= *_i32(a,uint32(b4))
if aA&3!=0{goto bo
}
ei=base.I32_rem_s(aA,int32(100))
if ei!=0{goto bp
}
Y=int32(*_i16(a,uint32(D)))
ej=base.I32_rem_s(aA,int32(400))
if ej!=0{goto bq
}
ca=Y
cb=base.B2i32(60<Y)
br:aB=12
aC=cb
aD=ca
aE=1
w:if aC!=0{goto bs
}
cc=0
bt:cd=base.I32_div_s((cc+aD)*12-6,int32(367))
*_u8(a,uint32(d+11))=uint8(cd)
ek=int32(*_u8(a,uint32(D)))
el=int32(*_u8(a,uint32(aB<<1+cd<<24>>23)+uint32(_consts[151])))
em=ek-el
*_u8(a,uint32(d+10))=uint8(em)
v:m.G0=E+16
u:m.G0=X+16
ce= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+16)=ce
en= *_i32(a,uint32(d)+28)
if en<=0{goto bu
}
bv:m.G0=d+32
ex= *_i32(a,uint32(i)+8)
Fn34280(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
F=f
goto c
bi:d2= *_i32(a,uint32(B))
d3= *_i32(a,uint32(d2)+24)
m.T0[d3].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,B,aP,0,d+24,d+20,d+28)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(B))
d6= *_i32(a,uint32(d5)+4)
m.T0[d6].(func(*base.Module,int32))(m,B)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(d)+20)
d9= *_i32(a,uint32(d)+24)
aQ=base.F64_add(aP,base.F64_convert_i32_s(d8+d9))
goto bj
bk: *_i32(a,uint32(C))=1
goto u
bl: *_i32(a,uint32(C))=1
goto v
bm:b7=8
goto bn
bo:b8=int32(*_i16(a,uint32(D)))
aB=az
aC=base.B2i32(59<b8)
aD=b8
aE=2
goto w
bp:b9=int32(*_i16(a,uint32(D)))
ca=b9
cb=base.B2i32(60<b9)
goto br
bq:aB=az
aC=base.B2i32(59<Y)
aD=Y
aE=2
goto w
bs:cc=aE
goto bt
bu:o= *_i32(a,uint32(d)+16)
eo=int32(*_i8(a,uint32(d)+11))
aF=eo+1
aG=int32(*_i8(a,uint32(d)+10))
cf=d+28
ep= *_i32(a,uint32(cf))
if 0<ep{cl= -1
goto x
}
if base.B2i32(4294967264<uint32(aG-32))&base.B2i32(4294967284<=uint32(aF-13))==0{goto bw
}
p= *_i32(a,uint32(f)+4)
eq= *_i32(a,uint32(f)+12)
if eq<2{goto j
}
cg= *_i32(a,uint32(f))
er= *_i32(a,uint32(cg+p<<2-4))
if er!= -2147483391{goto j
}
if p<=0{goto j
}
ch=0
aH=cg
aI=ch
bx:aJ= *_i32(a,uint32(aH))
if aJ==0{goto y
}
if base.B2i32(-32769<o)==0{goto by
}
if 32767<o{goto k
}
if aJ<=aF<<8|o<<16|aG{goto k
}
y:ci=aI-1
if ch-p!=ci{aH=aH+4
aI=ci
goto bx
}
j:if 0<p{goto bz
}
bA:eu= *_i32(a,uint32(f)+8)
Z=eu
l:ew= *_i32(a,uint32(d)+28)
if ew<=0{goto bB
}
cm=ce
bC: *_i32(a,uint32(f)+16)=cm
goto bv
k:ev= *_i32(a,uint32(f)+8)
Z=ev-aI
goto l
x:Z=cl
goto l
bw: *_i32(a,uint32(cf))=1
Z= -1
goto l
by:if aJ!= -2147483391{goto y
}
goto k
bz:es= *_i32(a,uint32(f))
aK=es+p<<2-4
aL=p+1
bD:aM= *_i32(a,uint32(aK))
if aM==0{goto m
}
if base.B2i32(-32769<o)==0{goto bE
}
if 32767<o{goto z
}
if aF<<8|o<<16|aG<aM{goto m
}
z:et= *_i32(a,uint32(f)+8)
cl=et+aL-2
goto x
m:cj=1
ck=aL-cj
if uint32(cj)<uint32(ck){aK=aK-4
aL=ck
goto bD
}
goto bA
bE:if aM!= -2147483391{goto m
}
goto z
bB:cm=Z
goto bC
}
func Fn32404(m*base.Module,l0 int32,l1 int64){a:=m.M
var h,r,L,s,t,i,u,v,w,x,y,e,j,z,A,N int64
var O,b,c,l,f,P,Q,R,S,T,U,V,W,B,C,k int32
var D,E,X,n,F,G,H,o,Y,d,Z,g,p,aa,I,J int32
var ab,ac,q,ad,K int32
h=0
O=m.G0
b=O-96
m.G0=b
if l1==int64(-9223372036854775807-1){goto d
}
if l1<=2147483647{goto e
}
if l1<=9999999999999999{goto f
}
Y=int32(*_u8(a,uint32(l0)+56))
if Y==0{goto g
}
g= *_i32(a,uint32(l0)+52)
if 39<g{goto c
}
p=Fn34278(m,80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
I= *_i32(a,uint32(l0)+48)
if g!=0{goto h
}
i:J=40-g
if J!=0{goto j
}
k:Fn34280(m,I)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+52)=80
*_i32(a,uint32(l0)+48)=p
c:ac=1
*_u8(a,uint32(l0)+56)=uint8(ac)
j=l1
q=0
l:ad= *_i32(a,uint32(l0)+48)
z=10
A=base.I64_div_s(j,z)
N=j-A*z
*_u8(a,uint32(ad+q))=uint8(N)
K=q+1
if 18<uint64(j+9){j=A
q=K
goto l
}
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+12)=K
b:m.G0=b+96
return
d:c=b+8
l=0
*_u8(a,uint32(c)+8)=uint8(l)
*_i32(a,uint32(c)+4)=34
*_i32(a,uint32(c))=b+20
f=b+68
*_u8(a,uint32(f)+24)=uint8(l)
*_i64(a,uint32(f)+16)=8927
*_i64(a,uint32(f)+8)=11884901889
*_i64(a,uint32(f))=4294967291705032713
*_i32(a,uint32(f)+12)=3
*_i32(a,uint32(c)+76)=l
*_i32(a,uint32(b)+4)=0
Fn32752(m,c,9369618,b+4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+4)
if Q<=0{goto m
}
n:U=int32(*_u8(a,uint32(c)+8))
if U==0{goto b
}
V= *_i32(a,uint32(c))
Fn34280(m,V)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return
m:R=int32(*_u8(a,uint32(l0)+16))
S=R|1
*_u8(a,uint32(l0)+16)=uint8(S)
Fn32428(m,l0,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto n
e:B=16
C=base.I32_wrap_i64(l1)
if C!=0{goto o
}
n=B
t=h
p: *_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+12)=16-n
*_i64(a,uint32(l0)+48)=int64(uint64(t)>>(uint(base.I64_extend_i32_u(n<<2))%64))
goto b
o:k=C
D=B
r=h
q:L=base.I64_rem_u_s(base.I64_extend_i32_s(k),int64(10))
s=L<<60|int64(uint64(r)>>4)
E=D-1
X=base.I32_div_s(k,int32(10))
if 18<uint32(k+9){k=X
D=E
r=s
goto q
}
n=E
t=s
goto p
f:F=16
if l1!=0{goto r
}
o=F
y=h
s: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0)+48)=int64(uint64(y)>>(uint(base.I64_extend_i32_u(o<<2))%64))
*_i32(a,uint32(l0)+12)=16-o
goto b
r:i=l1
G=F
u=h
t:v=10
w=base.I64_div_s(i,v)
x=(i-w*v)<<60|int64(uint64(u)>>4)
H=G-1
if 18<uint64(i+9){i=w
G=H
u=x
goto t
}
o=H
y=x
goto s
g:d=Fn34278(m,40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+52)=40
*_i32(a,uint32(l0)+48)=d
e=0
*_i64(a,uint32(d))=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+32)=e
goto c
h:base.MemoryCopy(m,p,I,g)
goto i
j:base.MemoryFill(m,g+p,int32(0),J)
goto k
}
func Fn33067(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,cj,b,aJ,ck,aK,s,cl,aL,N,cm,aM,t,O,aN,cn int32
var P,aO,aP,aQ,Q,aR,u,co,aS,aT,v,k,cp,aU,cq,cr int32
var aV,cs,aW,aX,ct,cu,aY,R,l,S,cv,T,U,cw,aZ,cx int32
var g,V,cy,W,a0,w,cz,cA,cB,X,c,a1,cC,Y,Z,aa int32
var cD,a2,n,x,a3,cE,ab,a4,cF,a5,f,a6,y,h,ac,cG int32
var ad,a7,ae,a8,cH,cI,af,z,ag,a9,cJ,ah,ba,cK,bb,o int32
var bc,bd,A,i,ai,cL,aj,be,ak,bf,B,C,bg,cM,bh,bi int32
var bj,bk,bl,al,bm,bn,bo,bp,am,an,ao,j,D,cN,ap,E int32
var aq,bq,cO,br,ar,as,bs,cP,bt,at,cQ,bu,cR,cS,p,F int32
var au,bv,G,bw,cT,av,H,aw,bx,by,bz,q,cU,bA,cV,ax int32
var ay,bB,bC,az,bD,aA,bE,bF,bG,bH,bI,r,bJ,bK,cW,aB int32
var bL,cX,bM,bN,cY,bO,bP,cZ,aC,bQ,c0,bR,bS,c1,bT,bU int32
var c2,aD,bV,c3,bW,bX,c4,bY,aE,bZ,c5,b0,b1,c6,c7,c8 int32
var c9,aF,b2,da,b3,b4,db,dc,dd,de,df,dg,aG,dh,b5,b6 int32
var di,b7,dj,I,dk,dl int32
var d,b8,dm,J,e,b9,dn,K,ca,cb,cc,aH,aI,cd,ce,cf int64
var cg,ch,ci,do int64
var dp,dq float64
_,_,_,_,_=ct,cz,cR,df,dk
L=0
cj=m.G0
b=cj-96
m.G0=b
aJ=58
ck= *_i32(a,uint32(l1)+8)
aK=int32(*_i16(a,uint32(l1)+4))
if aK<L{goto r
}
s=aK>>5
s:cl= *_i32(a,uint32(l1)+16)
aL=int32(*_u16(a,uint32(l1)+4))
if aL&2!=0{goto t
}
N=cl
u:cm= *_i32(a,uint32(l1)+8)
aM=base.I32_extend16_s(aL)
if aM<0{goto v
}
t=aM>>5
w:if L<t{goto x
}
O=t
y:aN=0
cn=m.G0
P=cn-16
m.G0=P
*_u16(a,uint32(P)+14)=uint16(aJ)
aO=t-O
if s<aO{goto z
}
aP=aO
A:aQ=0
if aQ<=s{goto B
}
Q=aQ
C:if Q<=0{v=aN
goto h
}
aR=Q<<1
u=N+O<<1
D:co=int32(*_u16(a,uint32(u)))
if aJ==co{goto E
}
aS=2
aT=aR-aS
if aT!=0{aR=aT
u=u+aS
goto D
}
v=aN
h:m.G0=P+16
if v!=0{goto F
}
k= -1
G:if k!= -1{goto H
}
I:aG=int32(*_u16(a,uint32(l1)+4))
if uint32(aG)<32{goto d
}
dh= *_i32(a,uint32(l1)+8)
b5=base.I32_extend16_s(aG)
if b5<0{goto J
}
b6=b5>>5
K:if b6==0{goto d
}
di= *_i32(a,uint32(l1)+16)
if aG&2!=0{goto L
}
b7=di
M:dj=int32(*_u16(a,uint32(b7)))
if dj!=39{goto d
}
I=0
dk=Fn35518(m,l1,I,1,I,I,I)
a=m.M
dl=m.ExcPending
if dl!=0{goto c
}
d:m.G0=b+96
return
r:s=ck
goto s
t:N=l1+6
goto u
v:t=cm
goto w
x:O=L
goto y
z:aP=s
goto A
B:Q=aP
goto C
E:v=u
goto h
F:k=(v-N)>>1
goto G
H: *_i32(a,uint32(b)+32)=26254004
cp=2
*_u16(a,uint32(b)+36)=uint16(cp)
aU=b+32
cq=int32(*_u8(a,uint32(aU)+4))
if cq&1!=0{goto N
}
O:aV=0
cs= *_i32(a,uint32(b)+40)
aW=int32(*_i16(a,uint32(b)+36))
if aW<aV{goto P
}
aX=aW>>5
Q:ct=Fn35558(m,b+32,aV,aX,l1,0,k)
a=m.M
cu=m.ExcPending
if cu!=0{goto c
}
aY=1
R=b+40
l=k+aY
S=k<<(uint(aY)%32)+2
R:cv= *_i32(a,uint32(l1)+8)
T=int32(*_i16(a,uint32(l1)+4))
if T<0{goto S
}
U=T>>5
T:if l<U{goto U
}
V:w=0
cz=Fn35518(m,l1,w,l,w,w,w)
a=m.M
cA=m.ExcPending
if cA!=0{goto c
}
cB= *_i32(a,uint32(b)+40)
X=int32(*_i16(a,uint32(b)+36))
if X<0{goto W
}
c=X>>5
X:if c==0{goto Y
}
cC= *_i32(a,uint32(b)+48)
if X&2!=0{goto Z
}
Y=cC
aa:Z=int32(*_u16(a,uint32(Y+c<<1-2)))
aa=int32(*_u16(a,uint32(Y)))
if 9<uint32((aa-48)&65535){p=Z
F=aa
goto f
}
if Z&65535==120{p=Z
F=aa
goto f
}
if c<=0{goto ab
}
a2=b+38
n=0
x=2
d=0
ac:a3=65535
cE= *_i32(a,uint32(b)+40)
ab=int32(*_i16(a,uint32(b)+36))
if ab<0{goto ad
}
a4=ab>>5
ae:if uint32(a4)<=uint32(n){y=a3
h=a3
goto af
}
cF= *_i32(a,uint32(b)+48)
if ab&2!=0{goto ag
}
a5=cF
ah:f=int32(*_u16(a,uint32(a5+x-2)))
a6=f-48
if uint32(a6&65535)<=9{goto ai
}
switch f-47{case 0,15:goto aj
default:y=f
h=f
}
af:ac=0
if h<ac{ad=ac
goto i
}
if uint32(h)<=255{goto ak
}
if 27<uint32(h-8206){ad=ac
goto i
}
ad=base.B2i32(uint32(h-8232)<4294967272)
i:a7=ad
al:if y&65533==44{ae=y
J=d
goto j
}
if a7==0{goto b
}
ae=y
J=d
j:a8=n+1
if c!=a8{n=a8
x=x+2
d=J
goto ac
}
Fn33068(m,l0,J,l2)
a=m.M
cH=m.ExcPending
if cH!=0{goto c
}
j=c
D=ae
g:if D!=62{goto a
}
cN= *_i32(a,uint32(b)+40)
ap=int32(*_i16(a,uint32(b)+36))
if ap<0{goto am
}
E=ap>>5
an:if E<=j{goto a
}
aq=E-j
if uint32(aq)<=uint32(E){goto ao
}
bq=0
ap:cO= *_i32(a,uint32(b)+48)
if ap&2!=0{goto aq
}
br=cO
ar:ar=j<<1+br
as=bq
bs=aq
as:if as==0{goto b
}
cP=int32(*_u16(a,uint32(ar)))
if cP!=62{goto b
}
bt=int32(*_i16(a,uint32(l0)+12))
if bt<=0{goto b
}
at=1
cQ=bt-at
*_u16(a,uint32(l0)+12)=uint16(cQ)
bu=bs-at
if bu!=0{ar=ar+2
as=as-at
bs=bu
goto as
}
a:df=Fn35521(m,b+32)
a=m.M
dg=m.ExcPending
if dg!=0{goto c
}
goto I
N:cr=2
*_u16(a,uint32(aU)+4)=uint16(cr)
goto O
P:aX=cs
goto Q
c:return
S:U=cv
goto T
U:if uint32(l)<uint32(U){goto at
}
g=65535
au:V=0
if g<V{W=V
goto k
}
if uint32(g)<=255{goto av
}
if 27<uint32(g-8206){W=V
goto k
}
W=base.B2i32(uint32(g-8232)<4294967272)
k:a0=W
aw:if a0!=0{l=l+1
S=S+2
goto R
}
goto V
at:cw= *_i32(a,uint32(l1)+16)
if T&2!=0{goto ax
}
aZ=cw
ay:cx=int32(*_u16(a,uint32(aZ+S)))
g=cx
goto au
ax:aZ=l1+6
goto ay
av:cy=int32(*_u8(a,uint32(g)+uint32(_consts[152])))
a0=int32(uint32(cy)>>2)&1
goto aw
f:au=b+32
bv=0
G=2
bw=int32(*_u16(a,uint32(au)+4))
if bw&1!=0{r=255
goto e
}
cT= *_i32(a,uint32(au)+8)
av=base.I32_extend16_s(bw)
if av<0{goto az
}
H=av>>5
aA:if bv<H{goto aB
}
aw=H
aC:bx=H-aw
if c<bx{goto aD
}
by=bx
aE:bz=0
if bz<=c{goto aF
}
q=bz
aG:cU= *_i32(a,uint32(au)+16)
bA=25873828
cV=base.B2i32(q<G)
ax=base.B2i32(G<q)-cV
if q<G{goto aH
}
ay=G
aI:if ay<=0{r=ax
goto e
}
if av&2!=0{goto aJ
}
bB=cU
aK:bC=aw<<1+bB
if bC==bA{r=ax
goto e
}
az=bC
bD=ay+1
aA=bA
aL:bE=int32(*_u16(a,uint32(az)))
bF=int32(*_u16(a,uint32(aA)))
if bE==bF{goto aM
}
r=int32(uint32(bE-bF)>>15)|1
e: *_i32(a,uint32(b)+20)=25873828
if base.I32_extend8_s(r)==0{goto aN
}
if c!=3{goto a
}
bJ=F&65535
if bJ!=48{goto l
}
if p&65535!=120{goto l
}
bK=0
*_u16(a,uint32(l0)+12)=uint16(bK)
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))= -3
cW= *_i32(a,uint32(b)+40)
aB=int32(*_i16(a,uint32(b)+36))
if aB<bK{goto aO
}
bL=aB>>5
aP:if 2<=uint32(bL){goto aQ
}
bO=65535
aR: *_u16(a,uint32(l0)+14)=uint16(bO)
goto a
W:c=cB
goto X
Y:a1=65535
p=a1
F=a1
goto f
Z:Y=b+38
goto aa
b: *_i32(a,uint32(l2))=9
cR=Fn35521(m,b+32)
a=m.M
cS=m.ExcPending
if cS!=0{goto c
}
goto d
ab:Fn33068(m,l0,0,l2)
a=m.M
cD=m.ExcPending
if cD!=0{goto c
}
j=0
D=32
goto g
aj:Fn33068(m,l0,d,l2)
a=m.M
cI=m.ExcPending
if cI!=0{goto c
}
if f!=47{j=n
D=f
goto g
}
af=n+1
if af<c{goto aS
}
*_i32(a,uint32(l0)+8)=0
bo=af
bp=47
aT: *_i32(a,uint32(l2))=9
am=bo
an=bp
ao=0
m: *_u16(a,uint32(l0)+12)=uint16(ao)
j=am
D=an
goto g
ad:a4=cE
goto ae
ag:a5=a2
goto ah
ai:b8=base.I64_extend_i32_u(a6)
if 0<d{goto aU
}
if d< -922337203685477580{goto b
}
aV:ae=f
J=d*10+b8
goto j
aU:dm=base.I64_div_u_s(b8^9223372036854775806,int64(10))
if uint64(d)<=uint64(dm){goto aV
}
goto b
ak:cG=int32(*_u8(a,uint32(h)+uint32(_consts[152])))
a7=int32(uint32(cG)>>2)&1
goto al
aS:z=af
ag=x
e=0
aW:a9=65535
cJ= *_i32(a,uint32(b)+40)
ah=int32(*_i16(a,uint32(b)+36))
if ah<0{goto aX
}
ba=ah>>5
aY:if uint32(z)<uint32(ba){goto aZ
}
A=a9
i=a9
a0:ai=0
if i<ai{aj=ai
goto n
}
if uint32(i)<=255{goto a1
}
if 27<uint32(i-8206){aj=ai
goto n
}
aj=base.B2i32(uint32(i-8232)<4294967272)
n:be=aj
a2:if A&65533==44{ak=A
K=e
goto o
}
if be==0{goto b
}
ak=A
K=e
o:bf=z+1
if c!=bf{z=bf
ag=ag+2
e=K
goto aW
}
B=c
ca=K
C=ak
a3:bg=base.I32_wrap_i64(ca)
*_i32(a,uint32(l0)+8)=bg
if bg==0{bo=B
bp=C
goto aT
}
cb= *_i64(a,uint32(l0))
if cb<=0{am=B
an=C
ao=0
goto m
}
dp=Fn37880(m,base.F64_convert_i64_u(cb))
a=m.M
cM= *_i32(a,uint32(l0)+8)
dq=Fn37880(m,base.F64_convert_i32_s(cM))
a=m.M
bh=base.I32_trunc_sat_f64_s(base.F64_div(dp,dq))
bi=bh+1
bj= *_i32(a,uint32(l0)+8)
bk=bi&65535
if bj==0{goto a4
}
cc=base.I64_extend_i32_u(bj)
if bk&1!=0{goto a5
}
aH=1
a6:bl=int32(uint32(bk)>>1)
if bl!=0{goto a7
}
ch=aH
a8:ci=ch
a9:do= *_i64(a,uint32(l0))
if do<ci{goto ba
}
bn=bi
bb:am=B
an=C
ao=bn
goto m
aX:ba=cJ
goto aY
aZ:cK= *_i32(a,uint32(b)+48)
if ah&2!=0{goto bc
}
bb=cK
bd:o=int32(*_u16(a,uint32(bb+ag)))
bc=o-48
if uint32(bc&65535)<=9{goto be
}
bd=62
if o==bd{B=z
ca=e
C=bd
goto a3
}
A=o
i=o
goto a0
bc:bb=a2
goto bd
be:b9=base.I64_extend_i32_u(bc)
if 0<e{goto bf
}
if e< -922337203685477580{goto b
}
bg:ak=o
K=e*10+b9
goto o
bf:dn=base.I64_div_u_s(b9^9223372036854775806,int64(10))
if uint64(e)<=uint64(dn){goto bg
}
goto b
a1:cL=int32(*_u8(a,uint32(i)+uint32(_consts[152])))
be=int32(uint32(cL)>>2)&1
goto a2
a4:ci=0
goto a9
a5:aH=cc
goto a6
a7:al=bl
aI=cc
cd=aH
bh:ce=aI*aI
if al&1!=0{goto bi
}
cf=1
bj:cg=cf*cd
bm=int32(uint32(al)>>1)&32767
if bm!=0{al=bm
aI=ce
cd=cg
goto bh
}
ch=cg
goto a8
bi:cf=ce
goto bj
ba:bn=bh
goto bb
am:E=cN
goto an
ao:bq=aq
goto ap
aq:br=b+38
goto ar
az:H=cT
goto aA
aB:aw=bv
goto aC
aD:by=c
goto aE
aF:q=by
goto aG
aH:ay=q
goto aI
aJ:bB=b+38
goto aK
aM:bG=2
bH=1
bI=bD-bH
if bH<bI{az=az+bG
bD=bI
aA=aA+bG
goto aL
}
r=ax
goto e
aN: *_i64(a,uint32(l0))= -1
goto a
l:if bJ!=120{goto p
}
if p&65535!=120{goto p
}
bP=0
*_u16(a,uint32(l0)+12)=uint16(bP)
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))= -2
cZ= *_i32(a,uint32(b)+40)
aC=int32(*_i16(a,uint32(b)+36))
if aC<bP{goto bk
}
bQ=aC>>5
bl:if 2<=uint32(bQ){goto bm
}
bT=65535
bn: *_u16(a,uint32(l0)+14)=uint16(bT)
goto a
aO:bL=cW
goto aP
aQ:cX= *_i32(a,uint32(b)+48)
bM=2
if aB&bM!=0{goto bo
}
bN=cX+bM
bp:cY=int32(*_u16(a,uint32(bN)))
bO=cY
goto aR
bo:bN=R
goto bp
p:if F&65535!=120{goto q
}
if p&65535!=48{goto q
}
bU=0
*_u16(a,uint32(l0)+12)=uint16(bU)
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))= -4
c2= *_i32(a,uint32(b)+40)
aD=int32(*_i16(a,uint32(b)+36))
if aD<bU{goto bq
}
bV=aD>>5
br:if 2<=uint32(bV){goto bs
}
bY=65535
bt: *_u16(a,uint32(l0)+14)=uint16(bY)
goto a
bk:bQ=cZ
goto bl
bm:c0= *_i32(a,uint32(b)+48)
bR=2
if aC&bR!=0{goto bu
}
bS=c0+bR
bv:c1=int32(*_u16(a,uint32(bS)))
bT=c1
goto bn
bu:bS=R
goto bv
q: *_i32(a,uint32(b)+28)=25873834
aE=b+32
bZ=0
c5= *_i32(a,uint32(aE)+8)
b0=int32(*_i16(a,uint32(aE)+4))
if b0<bZ{goto bw
}
b1=b0>>5
bx:c6= *_i32(a,uint32(b+28))
c7=Fn35535(m,aE,bZ,b1,c6,0,3)
a=m.M
c8= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+16)=c8
if c7==0{goto by
}
*_i32(a,uint32(b)+24)=25873842
aF=b+32
b2=0
da= *_i32(a,uint32(aF)+8)
b3=int32(*_i16(a,uint32(aF)+4))
if b3<b2{goto bz
}
b4=b3>>5
bA:db= *_i32(a,uint32(b+24))
dc=Fn35535(m,aF,b2,b4,db,0,3)
a=m.M
dd= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=dd
if dc!=0{goto a
}
de=0
*_u16(a,uint32(l0)+12)=uint16(de)
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))= -5
goto a
bq:bV=c2
goto br
bs:c3= *_i32(a,uint32(b)+48)
bW=2
if aD&bW!=0{goto bB
}
bX=c3+bW
bC:c4=int32(*_u16(a,uint32(bX)))
bY=c4
goto bt
bB:bX=R
goto bC
bw:b1=c5
goto bx
by:c9=0
*_u16(a,uint32(l0)+12)=uint16(c9)
*_i32(a,uint32(l0)+8)=10
*_i64(a,uint32(l0))= -6
goto a
bz:b4=da
goto bA
J:b6=dh
goto K
L:b7=l1+6
goto M
}
func Fn34625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var al,b8,b,b9,ca,cb,cc,U,V,cd,ce,cf,am,cg,ch,ci int32
var cj,ck,cl,cm,cn,t,co,cp,cq,cr,u,cs,ct,cu,cv,cw int32
var an,ao,cx,cy,cz,cA,ap,cB,cC,cD,cE,cF,cG,cH,cI,v int32
var cJ,cK,cL,cM,w,cN,cO,cP,cQ,cR,aq,ar,cS,cT,cU,cV int32
var as,cW,cX,cY,cZ,at,au,av,q,aw,ax,ay,W,az,aA,aB int32
var X,c0,c1,aC,aD,r,aE,aF,aG,Y,aH,aI,aJ,c2,Z,c3 int32
var x,c4,c5,aa,ab,c6,c7,c8,y,aK,c9,da,aL,db,aM,dc int32
var aN,aO,aP,s,aQ,aR,aS,ac,aT,aU,aV,aW,dd,de,df,dg int32
var dh,di,aX,ad,ae,dj,dk,dl,aY,aZ,dm,dn,do,dp,a0,a1 int32
var a2,dq,dr,ds,dt,a3,z,af,du,dv,dw,dx,dy,a4,a5,dz int32
var dA,dB,dC,dD,a6,dE,dF,dG,dH,dI,dJ,a7,ag,ah,dK,dL int32
var dM,A,a8,dN,dO,ai,dP,dQ,dR,dS,aj,ak,dT,dU,dV,a9 int32
var ba,dW,dX,dY,dZ,d0,bb,d1 int32
var d2,d3,d4,d5,d6,d7,d8,d9,e,ea,eb,bc,B,bd,ec,f float32
var ed,ee,be,C,ef,g,eg,eh,bf,D,ei,h,ej,ek,bg,E float32
var bh,el,i,em,en,bi,F,eo,j,ep,eq,bj,G,bk,c,bl float32
var er,bm,bn,o,bo,es,k,et,eu,bp,H,bq,ev,l,ew,ex float32
var br,I,ey,n,ez,eA,bs,J,eB,eC,eD,eE,eF,bt,d,bu float32
var eG,bv,bw,p,bx,eH,eI float32
var eJ,eK,by,bz,bA,K,eL,eM,eN,eO,bB,bC,bD,L,eP,eQ float64
var eR,eS,bE,bF,bG,N,eT,eU,eV,eW,bH,bI,bJ,O,eX,eY float64
var eZ,e0,bK,bL,bM,P,e1,e2,e3,e4,bN,bO,bP,Q,e5,e6 float64
var e7,e8,bQ,bR,bS,R,e9,fa,fb,fc,bT,bU,bV,S,fd,fe float64
var ff,fg,bW,bX,bY,T,fh,fi float64
var bZ,fj,b0,fk,b1,fl,b2,fm,b3,fn,b4,fo,b5,fp,b6,fq int64
var b7,fr int64
al=0
b8=m.G0
b=b8-48
m.G0=b
b9= *_i32(a,uint32(l7))
ca= *_i32(a,uint32(b9)+8)
cb=m.T0[ca].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if 0<cb{goto G
}
H:ck= *_i32(a,uint32(l7))
cl= *_i32(a,uint32(ck)+8)
cm=m.T0[cl].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if 0<cm{goto I
}
J:cF= *_i32(a,uint32(l7))
cG= *_i32(a,uint32(cF)+8)
cH=m.T0[cG].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if 0<cH{goto K
}
L:if 0<l0{goto M
}
Fn34280(m,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
m:Z=0
Fn34280(m,Z)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
x=0
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+32)=25984444
*_i32(a,uint32(b)+44)=l0
c4= *_i32(a,uint32(l7)+8)
*_i32(a,uint32(b)+40)=c4+l0<<3
c5=base.B2i32(l0<=x)
if c5==x{goto N
}
aL=Z
O: *_i32(a,uint32(b)+32)=25984444
Fn34280(m,aL)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aM=l0*3
if l0<=x{goto n
}
dc= *_i32(a,uint32(l7)+8)
aN=dc+aM<<2
aO=0
if l0!=1{goto P
}
aT=aO
Q:aU=aN+aT<<2
ey= *_f32(a,uint32(aU))
n=base.F32_neg(ey)
aV=int32(uint32(base.I32_reinterpret_f32(n))>>20)&2047
if uint32(aV)<1067{goto o
}
if base.F32_eq(n,math.Float32frombits(uint32(0xff800000)))!=0{bs=float32(0)
goto p
}
if 2040<=uint32(aV){goto R
}
if base.F32_gt(n,float32(88.72283))!=0{goto S
}
if base.F32_lt(n,float32(-103.97208))==0{goto o
}
eA=Fn37874(m,float32(2.524355e-29))
a=m.M
J=eA
d: *_f32(a,uint32(aU))=base.F32_div(float32(1),base.F32_add(J,float32(1)))
n:aW=0
Fn34280(m,aW)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(b)+44)=l0
de= *_i32(a,uint32(l7)+8)
*_i32(a,uint32(b)+40)=de+l0<<2
*_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+32)=25984444
df= *_i32(a,uint32(l6))
dg= *_i32(a,uint32(df)+8)
dh=m.T0[dg].(func(*base.Module,int32)int32)(m,l6)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if 0<dh{goto T
}
U: *_i32(a,uint32(b)+28)=l0
a0=0
*_i32(a,uint32(b)+20)=a0
a1=25984444
*_i32(a,uint32(b)+16)=a1
a2= *_i32(a,uint32(l7)+8)
*_i32(a,uint32(b)+24)=a2
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=a2+l0<<1<<2
*_i32(a,uint32(b)+4)=a0
*_i32(a,uint32(b))=a1
dq= *_i32(a,uint32(l6))
dr= *_i32(a,uint32(dq)+8)
ds=m.T0[dr].(func(*base.Module,int32)int32)(m,l6)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if 0<ds{goto V
}
a6=aW
W: *_i32(a,uint32(b))=25984444
Fn34280(m,a6)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(b)+16)=25984444
dF= *_i32(a,uint32(b)+20)
Fn34280(m,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(b)+32)=25984444
dH= *_i32(a,uint32(b)+36)
Fn34280(m,dH)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(l5)+12)
if 0<dJ{goto X
}
Y: *_i32(a,uint32(b)+44)=l0
dO= *_i32(a,uint32(l7)+8)
*_i32(a,uint32(b)+40)=dO+aM<<2
ai=0
*_i32(a,uint32(b)+36)=ai
*_i32(a,uint32(b)+32)=25984444
dP= *_i32(a,uint32(l5))
dQ= *_i32(a,uint32(dP)+8)
dR=m.T0[dQ].(func(*base.Module,int32)int32)(m,l5)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if 0<dR{goto Z
}
bb=ai
aa: *_i32(a,uint32(b)+32)=25984444
Fn34280(m,bb)
a=m.M
d1=m.ExcPending
if d1==0{m.G0=b+48
return
}
a:return
G:U=al
V=al
ab:cd= *_i32(a,uint32(l3))
ce= *_i32(a,uint32(cd)+12)
d2=m.T0[ce].(func(*base.Module,int32,int32)float32)(m,l3,V)
a=m.M
cf= *_i32(a,uint32(l7)+8)
*_f32(a,uint32(cf+U))=d2
am=V+1
cg= *_i32(a,uint32(l7))
ch= *_i32(a,uint32(cg)+8)
ci=m.T0[ch].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if am<ci{U=U+4
V=am
goto ab
}
goto H
I:t=0
ac:co= *_i32(a,uint32(l4))
cp= *_i32(a,uint32(co)+8)
cq=m.T0[cp].(func(*base.Module,int32)int32)(m,l4)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if 0<cq{goto ad
}
ae:ap=t+1
cB= *_i32(a,uint32(l7))
cC= *_i32(a,uint32(cB)+8)
cD=m.T0[cC].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if ap<cD{t=ap
goto ac
}
goto J
ad:u=0
af:cs= *_i32(a,uint32(l4))
ct= *_i32(a,uint32(cs)+12)
d3=m.T0[ct].(func(*base.Module,int32,int32)float32)(m,l4,u)
a=m.M
cu= *_i32(a,uint32(l1))
cv= *_i32(a,uint32(cu)+16)
d4=m.T0[cv].(func(*base.Module,int32,int32,int32)float32)(m,l1,u,t)
a=m.M
cw= *_i32(a,uint32(l7)+8)
an=cw+t<<2
d5= *_f32(a,uint32(an))
*_f32(a,uint32(an))=base.F32_add(base.F32_mul(d3,d4),d5)
ao=u+1
cx= *_i32(a,uint32(l4))
cy= *_i32(a,uint32(cx)+8)
cz=m.T0[cy].(func(*base.Module,int32)int32)(m,l4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if ao<cz{u=ao
goto af
}
goto ae
K:v=0
ag:cJ= *_i32(a,uint32(l5))
cK= *_i32(a,uint32(cJ)+8)
cL=m.T0[cK].(func(*base.Module,int32)int32)(m,l5)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if 0<cL{goto ah
}
ai:as=v+1
cW= *_i32(a,uint32(l7))
cX= *_i32(a,uint32(cW)+8)
cY=m.T0[cX].(func(*base.Module,int32)int32)(m,l7)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if as<cY{v=as
goto ag
}
goto L
ah:w=0
aj:cN= *_i32(a,uint32(l5))
cO= *_i32(a,uint32(cN)+12)
d6=m.T0[cO].(func(*base.Module,int32,int32)float32)(m,l5,w)
a=m.M
cP= *_i32(a,uint32(l2))
cQ= *_i32(a,uint32(cP)+16)
d7=m.T0[cQ].(func(*base.Module,int32,int32,int32)float32)(m,l2,w,v)
a=m.M
cR= *_i32(a,uint32(l7)+8)
aq=cR+v<<2
d8= *_f32(a,uint32(aq))
*_f32(a,uint32(aq))=base.F32_add(base.F32_mul(d6,d7),d8)
ar=w+1
cS= *_i32(a,uint32(l5))
cT= *_i32(a,uint32(cS)+8)
cU=m.T0[cT].(func(*base.Module,int32)int32)(m,l5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if ar<cU{w=ar
goto aj
}
goto ai
M:at= *_i32(a,uint32(l7)+8)
au=l0-1
if au==0{goto ak
}
av=0
q=at
al:d9= *_f32(a,uint32(q))
e=base.F32_neg(d9)
aw=int32(uint32(base.I32_reinterpret_f32(e))>>20)&2047
if uint32(aw)<1067{goto q
}
if base.F32_eq(e,math.Float32frombits(uint32(0xff800000)))!=0{bc=float32(0)
goto r
}
if 2040<=uint32(aw){goto am
}
if base.F32_gt(e,float32(88.72283))!=0{goto an
}
if base.F32_lt(e,float32(-103.97208))==0{goto q
}
eb=Fn37874(m,float32(2.524355e-29))
a=m.M
B=eb
e:bd=float32(1)
*_f32(a,uint32(q))=base.F32_div(float32(1),base.F32_add(B,bd))
ax=q+4
ec= *_f32(a,uint32(ax))
f=base.F32_neg(ec)
ay=int32(uint32(base.I32_reinterpret_f32(f))>>20)&2047
if uint32(ay)<1067{goto s
}
if base.F32_eq(f,math.Float32frombits(uint32(0xff800000)))!=0{be=float32(0)
goto t
}
if 2040<=uint32(ay){goto ao
}
if base.F32_gt(f,float32(88.72283))!=0{goto ap
}
if base.F32_lt(f,float32(-103.97208))==0{goto s
}
ee=Fn37874(m,float32(2.524355e-29))
a=m.M
C=ee
f: *_f32(a,uint32(ax))=base.F32_div(bd,base.F32_add(C,float32(1)))
W=av+2
if l0&2147483646!=W{av=W
q=q+8
goto al
}
if l0&1==0{goto aq
}
az=W
ar:aA=at+az<<2
ef= *_f32(a,uint32(aA))
g=base.F32_neg(ef)
aB=int32(uint32(base.I32_reinterpret_f32(g))>>20)&2047
if uint32(aB)<1067{goto u
}
if base.F32_eq(g,math.Float32frombits(uint32(0xff800000)))!=0{bf=float32(0)
goto v
}
if 2040<=uint32(aB){goto as
}
if base.F32_gt(g,float32(88.72283))!=0{goto at
}
if base.F32_lt(g,float32(-103.97208))==0{goto u
}
eh=Fn37874(m,float32(2.524355e-29))
a=m.M
D=eh
g: *_f32(a,uint32(aA))=base.F32_div(float32(1),base.F32_add(D,float32(1)))
aq:X=0
Fn34280(m,X)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(l7)+8)
aC=c1+l0<<2
if au!=0{goto au
}
aH=X
av:aI=aC+aH<<2
eo= *_f32(a,uint32(aI))
j=base.F32_neg(eo)
aJ=int32(uint32(base.I32_reinterpret_f32(j))>>20)&2047
if uint32(aJ)<1067{goto w
}
if base.F32_eq(j,math.Float32frombits(uint32(0xff800000)))!=0{bj=float32(0)
goto x
}
if 2040<=uint32(aJ){goto aw
}
if base.F32_gt(j,float32(88.72283))!=0{goto ax
}
if base.F32_lt(j,float32(-103.97208))==0{goto w
}
eq=Fn37874(m,float32(2.524355e-29))
a=m.M
G=eq
h: *_f32(a,uint32(aI))=base.F32_div(float32(1),base.F32_add(G,float32(1)))
goto m
ak:az=0
goto ar
r:B=bc
goto e
q:eJ= *(*float64)(unsafe.Add(a,_consts[153]))
eK= *(*float64)(unsafe.Add(a,_consts[154]))
by=base.F64_mul(eK,base.F64_promote_f32(e))
bz= *(*float64)(unsafe.Add(a,_consts[155]))
bA=base.F64_add(by,bz)
K=base.F64_sub(by,base.F64_sub(bA,bz))
eL= *(*float64)(unsafe.Add(a,_consts[156]))
eM= *(*float64)(unsafe.Add(a,_consts[157]))
bZ=base.I64_reinterpret_f64(bA)
fj= *_i64(a,uint32(base.I32_wrap_i64(bZ)&31<<3)+uint32(_consts[158]))
bc=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eJ,K),eL),base.F64_mul(K,K)),base.F64_add(base.F64_mul(eM,K),float64(1))),base.F64_reinterpret_i64(bZ<<47+fj)))
goto r
am:B=base.F32_add(e,e)
goto e
an:ea=Fn37874(m,float32(1.5845633e+29))
a=m.M
B=ea
goto e
t:C=be
goto f
s:eN= *(*float64)(unsafe.Add(a,_consts[153]))
eO= *(*float64)(unsafe.Add(a,_consts[154]))
bB=base.F64_mul(eO,base.F64_promote_f32(f))
bC= *(*float64)(unsafe.Add(a,_consts[155]))
bD=base.F64_add(bB,bC)
L=base.F64_sub(bB,base.F64_sub(bD,bC))
eP= *(*float64)(unsafe.Add(a,_consts[156]))
eQ= *(*float64)(unsafe.Add(a,_consts[157]))
b0=base.I64_reinterpret_f64(bD)
fk= *_i64(a,uint32(base.I32_wrap_i64(b0)&31<<3)+uint32(_consts[158]))
be=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eN,L),eP),base.F64_mul(L,L)),base.F64_add(base.F64_mul(eQ,L),float64(1))),base.F64_reinterpret_i64(b0<<47+fk)))
goto t
ao:C=base.F32_add(f,f)
goto f
ap:ed=Fn37874(m,float32(1.5845633e+29))
a=m.M
C=ed
goto f
v:D=bf
goto g
u:eR= *(*float64)(unsafe.Add(a,_consts[153]))
eS= *(*float64)(unsafe.Add(a,_consts[154]))
bE=base.F64_mul(eS,base.F64_promote_f32(g))
bF= *(*float64)(unsafe.Add(a,_consts[155]))
bG=base.F64_add(bE,bF)
N=base.F64_sub(bE,base.F64_sub(bG,bF))
eT= *(*float64)(unsafe.Add(a,_consts[156]))
eU= *(*float64)(unsafe.Add(a,_consts[157]))
b1=base.I64_reinterpret_f64(bG)
fl= *_i64(a,uint32(base.I32_wrap_i64(b1)&31<<3)+uint32(_consts[158]))
bf=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eR,N),eT),base.F64_mul(N,N)),base.F64_add(base.F64_mul(eU,N),float64(1))),base.F64_reinterpret_i64(b1<<47+fl)))
goto v
as:D=base.F32_add(g,g)
goto g
at:eg=Fn37874(m,float32(1.5845633e+29))
a=m.M
D=eg
goto g
au:aD=X
r=aC
ay:ei= *_f32(a,uint32(r))
h=base.F32_neg(ei)
aE=int32(uint32(base.I32_reinterpret_f32(h))>>20)&2047
if uint32(aE)<1067{goto y
}
if base.F32_eq(h,math.Float32frombits(uint32(0xff800000)))!=0{bg=float32(0)
goto z
}
if 2040<=uint32(aE){goto az
}
if base.F32_gt(h,float32(88.72283))!=0{goto aA
}
if base.F32_lt(h,float32(-103.97208))==0{goto y
}
ek=Fn37874(m,float32(2.524355e-29))
a=m.M
E=ek
i:bh=float32(1)
*_f32(a,uint32(r))=base.F32_div(float32(1),base.F32_add(E,bh))
aF=r+4
el= *_f32(a,uint32(aF))
i=base.F32_neg(el)
aG=int32(uint32(base.I32_reinterpret_f32(i))>>20)&2047
if uint32(aG)<1067{goto A
}
if base.F32_eq(i,math.Float32frombits(uint32(0xff800000)))!=0{bi=float32(0)
goto B
}
if 2040<=uint32(aG){goto aB
}
if base.F32_gt(i,float32(88.72283))!=0{goto aC
}
if base.F32_lt(i,float32(-103.97208))==0{goto A
}
en=Fn37874(m,float32(2.524355e-29))
a=m.M
F=en
j: *_f32(a,uint32(aF))=base.F32_div(bh,base.F32_add(F,float32(1)))
Y=aD+2
if l0&2147483646!=Y{aD=Y
r=r+8
goto ay
}
if l0&1==0{goto m
}
aH=Y
goto av
z:E=bg
goto i
y:eV= *(*float64)(unsafe.Add(a,_consts[153]))
eW= *(*float64)(unsafe.Add(a,_consts[154]))
bH=base.F64_mul(eW,base.F64_promote_f32(h))
bI= *(*float64)(unsafe.Add(a,_consts[155]))
bJ=base.F64_add(bH,bI)
O=base.F64_sub(bH,base.F64_sub(bJ,bI))
eX= *(*float64)(unsafe.Add(a,_consts[156]))
eY= *(*float64)(unsafe.Add(a,_consts[157]))
b2=base.I64_reinterpret_f64(bJ)
fm= *_i64(a,uint32(base.I32_wrap_i64(b2)&31<<3)+uint32(_consts[158]))
bg=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eV,O),eX),base.F64_mul(O,O)),base.F64_add(base.F64_mul(eY,O),float64(1))),base.F64_reinterpret_i64(b2<<47+fm)))
goto z
az:E=base.F32_add(h,h)
goto i
aA:ej=Fn37874(m,float32(1.5845633e+29))
a=m.M
E=ej
goto i
B:F=bi
goto j
A:eZ= *(*float64)(unsafe.Add(a,_consts[153]))
e0= *(*float64)(unsafe.Add(a,_consts[154]))
bK=base.F64_mul(e0,base.F64_promote_f32(i))
bL= *(*float64)(unsafe.Add(a,_consts[155]))
bM=base.F64_add(bK,bL)
P=base.F64_sub(bK,base.F64_sub(bM,bL))
e1= *(*float64)(unsafe.Add(a,_consts[156]))
e2= *(*float64)(unsafe.Add(a,_consts[157]))
b3=base.I64_reinterpret_f64(bM)
fn= *_i64(a,uint32(base.I32_wrap_i64(b3)&31<<3)+uint32(_consts[158]))
bi=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eZ,P),e1),base.F64_mul(P,P)),base.F64_add(base.F64_mul(e2,P),float64(1))),base.F64_reinterpret_i64(b3<<47+fn)))
goto B
aB:F=base.F32_add(i,i)
goto j
aC:em=Fn37874(m,float32(1.5845633e+29))
a=m.M
F=em
goto j
x:G=bj
goto h
w:e3= *(*float64)(unsafe.Add(a,_consts[153]))
e4= *(*float64)(unsafe.Add(a,_consts[154]))
bN=base.F64_mul(e4,base.F64_promote_f32(j))
bO= *(*float64)(unsafe.Add(a,_consts[155]))
bP=base.F64_add(bN,bO)
Q=base.F64_sub(bN,base.F64_sub(bP,bO))
e5= *(*float64)(unsafe.Add(a,_consts[156]))
e6= *(*float64)(unsafe.Add(a,_consts[157]))
b4=base.I64_reinterpret_f64(bP)
fo= *_i64(a,uint32(base.I32_wrap_i64(b4)&31<<3)+uint32(_consts[158]))
bj=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e3,Q),e5),base.F64_mul(Q,Q)),base.F64_add(base.F64_mul(e6,Q),float64(1))),base.F64_reinterpret_i64(b4<<47+fo)))
goto x
aw:G=base.F32_add(j,j)
goto h
ax:ep=Fn37874(m,float32(1.5845633e+29))
a=m.M
G=ep
goto h
N:aa=Z
ab=0
aD:c6= *_i32(a,uint32(b)+32)
c7= *_i32(a,uint32(c6)+12)
bk=m.T0[c7].(func(*base.Module,int32,int32)float32)(m,b+32,ab)
a=m.M
c8= *_i32(a,uint32(b)+40)
c=base.F32_abs(bk)
y=base.I32_reinterpret_f32(c)
if 1057791829<=uint32(y){goto aE
}
if 1048757625<=uint32(y){goto aF
}
if uint32(y)<8388608{o=c
goto b
}
bn=Fn37897(m,base.F32_mul(c,float32(-2)))
a=m.M
o=base.F32_div(base.F32_neg(bn),base.F32_add(bn,float32(2)))
b:if base.I32_reinterpret_f32(bk)<0{goto aG
}
bo=o
aH: *_f32(a,uint32(c8+aa))=bo
aK=ab+1
c9= *_i32(a,uint32(b)+44)
if aK<c9{aa=aa+4
ab=aK
goto aD
}
da= *_i32(a,uint32(b)+36)
aL=da
goto O
aE:if!(1092616193<=uint32(y)){bl=float32(2)
er=Fn37897(m,base.F32_add(c,c))
a=m.M
o=base.F32_sub(float32(1),base.F32_div(bl,base.F32_add(er,bl)))
goto b
}
o=base.F32_add(base.F32_div(float32(0),c),float32(1))
goto b
aF:bm=Fn37897(m,base.F32_add(c,c))
a=m.M
o=base.F32_div(bm,base.F32_add(bm,float32(2)))
goto b
aG:bo=base.F32_neg(o)
goto aH
P:aP=aO
s=aN
aI:es= *_f32(a,uint32(s))
k=base.F32_neg(es)
aQ=int32(uint32(base.I32_reinterpret_f32(k))>>20)&2047
if uint32(aQ)<1067{goto C
}
if base.F32_eq(k,math.Float32frombits(uint32(0xff800000)))!=0{bp=float32(0)
goto D
}
if 2040<=uint32(aQ){goto aJ
}
if base.F32_gt(k,float32(88.72283))!=0{goto aK
}
if base.F32_lt(k,float32(-103.97208))==0{goto C
}
eu=Fn37874(m,float32(2.524355e-29))
a=m.M
H=eu
k:bq=float32(1)
*_f32(a,uint32(s))=base.F32_div(float32(1),base.F32_add(H,bq))
aR=s+4
ev= *_f32(a,uint32(aR))
l=base.F32_neg(ev)
aS=int32(uint32(base.I32_reinterpret_f32(l))>>20)&2047
if uint32(aS)<1067{goto E
}
if base.F32_eq(l,math.Float32frombits(uint32(0xff800000)))!=0{br=float32(0)
goto F
}
if 2040<=uint32(aS){goto aL
}
if base.F32_gt(l,float32(88.72283))!=0{goto aM
}
if base.F32_lt(l,float32(-103.97208))==0{goto E
}
ex=Fn37874(m,float32(2.524355e-29))
a=m.M
I=ex
l: *_f32(a,uint32(aR))=base.F32_div(bq,base.F32_add(I,float32(1)))
ac=aP+2
if l0&2147483646!=ac{aP=ac
s=s+8
goto aI
}
if l0&1==0{goto n
}
aT=ac
goto Q
D:H=bp
goto k
C:e7= *(*float64)(unsafe.Add(a,_consts[153]))
e8= *(*float64)(unsafe.Add(a,_consts[154]))
bQ=base.F64_mul(e8,base.F64_promote_f32(k))
bR= *(*float64)(unsafe.Add(a,_consts[155]))
bS=base.F64_add(bQ,bR)
R=base.F64_sub(bQ,base.F64_sub(bS,bR))
e9= *(*float64)(unsafe.Add(a,_consts[156]))
fa= *(*float64)(unsafe.Add(a,_consts[157]))
b5=base.I64_reinterpret_f64(bS)
fp= *_i64(a,uint32(base.I32_wrap_i64(b5)&31<<3)+uint32(_consts[158]))
bp=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e7,R),e9),base.F64_mul(R,R)),base.F64_add(base.F64_mul(fa,R),float64(1))),base.F64_reinterpret_i64(b5<<47+fp)))
goto D
aJ:H=base.F32_add(k,k)
goto k
aK:et=Fn37874(m,float32(1.5845633e+29))
a=m.M
H=et
goto k
F:I=br
goto l
E:fb= *(*float64)(unsafe.Add(a,_consts[153]))
fc= *(*float64)(unsafe.Add(a,_consts[154]))
bT=base.F64_mul(fc,base.F64_promote_f32(l))
bU= *(*float64)(unsafe.Add(a,_consts[155]))
bV=base.F64_add(bT,bU)
S=base.F64_sub(bT,base.F64_sub(bV,bU))
fd= *(*float64)(unsafe.Add(a,_consts[156]))
fe= *(*float64)(unsafe.Add(a,_consts[157]))
b6=base.I64_reinterpret_f64(bV)
fq= *_i64(a,uint32(base.I32_wrap_i64(b6)&31<<3)+uint32(_consts[158]))
br=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(fb,S),fd),base.F64_mul(S,S)),base.F64_add(base.F64_mul(fe,S),float64(1))),base.F64_reinterpret_i64(b6<<47+fq)))
goto F
aL:I=base.F32_add(l,l)
goto l
aM:ew=Fn37874(m,float32(1.5845633e+29))
a=m.M
I=ew
goto l
p:J=bs
goto d
o:ff= *(*float64)(unsafe.Add(a,_consts[153]))
fg= *(*float64)(unsafe.Add(a,_consts[154]))
bW=base.F64_mul(fg,base.F64_promote_f32(n))
bX= *(*float64)(unsafe.Add(a,_consts[155]))
bY=base.F64_add(bW,bX)
T=base.F64_sub(bW,base.F64_sub(bY,bX))
fh= *(*float64)(unsafe.Add(a,_consts[156]))
fi= *(*float64)(unsafe.Add(a,_consts[157]))
b7=base.I64_reinterpret_f64(bY)
fr= *_i64(a,uint32(base.I32_wrap_i64(b7)&31<<3)+uint32(_consts[158]))
bs=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ff,T),fh),base.F64_mul(T,T)),base.F64_add(base.F64_mul(fi,T),float64(1))),base.F64_reinterpret_i64(b7<<47+fr)))
goto p
R:J=base.F32_add(n,n)
goto d
S:ez=Fn37874(m,float32(1.5845633e+29))
a=m.M
J=ez
goto d
T:aX=0
ad=aX
ae=aX
aN:dj= *_i32(a,uint32(b)+32)
dk= *_i32(a,uint32(dj)+12)
eB=m.T0[dk].(func(*base.Module,int32,int32)float32)(m,b+32,ae)
a=m.M
dl= *_i32(a,uint32(l6)+8)
aY=dl+ad
eC= *_f32(a,uint32(aY))
*_f32(a,uint32(aY))=base.F32_mul(eB,eC)
aZ=ae+1
dm= *_i32(a,uint32(l6))
dn= *_i32(a,uint32(dm)+8)
do=m.T0[dn].(func(*base.Module,int32)int32)(m,l6)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if aZ<do{ad=ad+4
ae=aZ
goto aN
}
goto U
V:a3=0
z=a3
af=a3
aO:du= *_i32(a,uint32(b)+16)
dv= *_i32(a,uint32(du)+12)
eD=m.T0[dv].(func(*base.Module,int32,int32)float32)(m,b+16,z)
a=m.M
dw= *_i32(a,uint32(b))
dx= *_i32(a,uint32(dw)+12)
eE=m.T0[dx].(func(*base.Module,int32,int32)float32)(m,b,z)
a=m.M
dy= *_i32(a,uint32(l6)+8)
a4=dy+af
eF= *_f32(a,uint32(a4))
*_f32(a,uint32(a4))=base.F32_add(base.F32_mul(eD,eE),eF)
a5=z+1
dz= *_i32(a,uint32(l6))
dA= *_i32(a,uint32(dz)+8)
dB=m.T0[dA].(func(*base.Module,int32)int32)(m,l6)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if a5<dB{z=a5
af=af+4
goto aO
}
dD= *_i32(a,uint32(b)+4)
a6=dD
goto W
X:a7=0
ag=a7
ah=a7
aP:dK= *_i32(a,uint32(l6))
dL= *_i32(a,uint32(dK)+12)
bt=m.T0[dL].(func(*base.Module,int32,int32)float32)(m,l6,ah)
a=m.M
dM= *_i32(a,uint32(l5)+8)
d=base.F32_abs(bt)
A=base.I32_reinterpret_f32(d)
if 1057791829<=uint32(A){goto aQ
}
if 1048757625<=uint32(A){goto aR
}
if uint32(A)<8388608{p=d
goto c
}
bw=Fn37897(m,base.F32_mul(d,float32(-2)))
a=m.M
p=base.F32_div(base.F32_neg(bw),base.F32_add(bw,float32(2)))
c:if base.I32_reinterpret_f32(bt)<0{goto aS
}
bx=p
aT: *_f32(a,uint32(dM+ag))=bx
a8=ah+1
dN= *_i32(a,uint32(l5)+12)
if a8<dN{ag=ag+4
ah=a8
goto aP
}
goto Y
aQ:if!(1092616193<=uint32(A)){bu=float32(2)
eG=Fn37897(m,base.F32_add(d,d))
a=m.M
p=base.F32_sub(float32(1),base.F32_div(bu,base.F32_add(eG,bu)))
goto c
}
p=base.F32_add(base.F32_div(float32(0),d),float32(1))
goto c
aR:bv=Fn37897(m,base.F32_add(d,d))
a=m.M
p=base.F32_div(bv,base.F32_add(bv,float32(2)))
goto c
aS:bx=base.F32_neg(p)
goto aT
Z:aj=ai
ak=0
aU:dT= *_i32(a,uint32(b)+32)
dU= *_i32(a,uint32(dT)+12)
eH=m.T0[dU].(func(*base.Module,int32,int32)float32)(m,b+32,ak)
a=m.M
dV= *_i32(a,uint32(l5)+8)
a9=dV+aj
eI= *_f32(a,uint32(a9))
*_f32(a,uint32(a9))=base.F32_mul(eH,eI)
ba=ak+1
dW= *_i32(a,uint32(l5))
dX= *_i32(a,uint32(dW)+8)
dY=m.T0[dX].(func(*base.Module,int32)int32)(m,l5)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if ba<dY{aj=aj+4
ak=ba
goto aU
}
d0= *_i32(a,uint32(b)+36)
bb=d0
goto aa
}
func Fn35019(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,bl,i,O,y,b,D,u,ak,bm,bn,bo,bp,bq,br,bs int32
var P,Q,R,E,n,l,t,p,j,q,bt,e,r,bu,bv,bw int32
var bx,al,by,am,an,ao,S,bz,T,ap,w,bA,k,o,aq,bB int32
var ar,bC,as,bD,bE,bF,at,bG,au,bH,bI,bJ,bK,av,aw,ax int32
var v,ay,az,U,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,V,bL int32
var aK,aL,bM,bN,W,aM,f,d,g,h,aN,bO,aO,bP,bQ,X int32
var Y,bR,aP,aQ,bS,aR,F,bT,aS,Z,aT,aU,bU,bV,bW,bX int32
var aa,aV,aW,aX,z,bY,A,ab,aY,bZ,c,b0,ac,aZ,a0,a1 int32
var a2,b1,a3,B,a4,ad,a5,ae,s,a6,af,ag,G,a7,H,C int32
var a8,b2,a9,b3,b4,ba,b5,I,b6,bb,b7,b8,bc,b9,ca,cb int32
var cc,cd,bd,ce,be,cf,ah,J,ai,bf,bg,bh,aj,cg,ch,ci int32
var cj,bi,ck,bj,cl,cm,cn,co,bk,cp,cq,cr,cs,K,L,N int32
x=0
bl=m.G0
i=bl-16
m.G0=i
O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(i)+8)=O
y= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(y)+8)
D=b+48
u= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(l0)+16)
bm= *_i32(a,uint32(b)+60)
if bm==x{goto v
}
P=x
Q=x
R=1
l:E=R
n=O
l=ak
t=P
p=Q
j=y
h:switch E{case 0:goto w
case 1:goto x
default:}
v=int32(*_u8(a,uint32(n)))
ay=v-33
if 93<uint32((t+223)&254){goto m
}
if 93<uint32(ay&255){goto m
}
az=n+1
*_i32(a,uint32(i)+8)=az
U=t<<8|v
switch p-4{case 0:goto y
default:V=U
case 3:goto z
}
A:bL=int32(uint32(V)>>8)
*_u8(a,uint32(i)+14)=uint8(bL)
aK=V
B: *_u8(a,uint32(i)+15)=uint8(aK)
aL=2
bM= *_i32(a,uint32(b+base.I32_extend8_s(p)<<(uint(aL)%32)))
bN=Fn35162(m,bM,i+14,aL)
a=m.M
f=U
d=bN
g=az
h=p
a:if uint32(d)<=65533{goto C
}
if 65536<=uint32(d){goto D
}
aa= *_i32(a,uint32(l0)+4)
if 256<=uint32(f){goto E
}
aV=1
aW=f
F: *_u8(a,uint32(aa)+37)=uint8(aW)
*_u8(a,uint32(aa)+36)=uint8(aV)
if d==65534{goto G
}
aX=12
H: *_i32(a,uint32(l1))=aX
z=g
e: *_i32(a,uint32(l0)+8)=z
*_i32(a,uint32(l0)+16)=l
I:m.G0=i+16
return
J:P=bs
Q=br
R=2
goto l
v:bn=int32(*_u8(a,uint32(y)+36))
if bn!=1{goto n
}
if uint32(u)<=uint32(O){goto n
}
bo= *_i32(a,uint32(l0)+20)
if!(uint32(bo)<=uint32(ak)){bp=0
*_u8(a,uint32(y)+36)=uint8(bp)
bq=int32(*_i8(a,uint32(b)+52))
br=int32(*_u8(a,uint32(D+bq)))
bs=int32(*_u8(a,uint32(y)+37))
goto J
}
n:P=x
Q=x
R=0
goto l
f:E=0
n=K
l=L
p=N
goto h
x:bY=int32(*_u8(a,uint32(j)+36))
A=i+8
ab=0
aY= *_i32(a,uint32(A))
if uint32(u)<=uint32(aY){goto d
}
bZ=int32(*_u8(a,uint32(j)+36))
c= *_i32(a,uint32(j)+8)
b0= *_i32(a,uint32(c)+60)
ac=aY
aZ=b0
K:a0=1
*_i32(a,uint32(A))=ac+a0
a1=int32(*_u8(a,uint32(ac)))
a2=int32(*_i8(a,uint32(j)+36))
b1=a2+a0
*_u8(a,uint32(j)+36)=uint8(b1)
*_u8(a,uint32(a2+(j+37)))=uint8(a1)
a3=int32(*_i8(a,uint32(a1)+uint32(_consts[159])))
if a3==0{goto L
}
B=aZ<<5+a3
a4=0
ad=74
a5=a4
ae=a4
M:s=(ad+ae)>>1
if s==a5{H=ab
goto i
}
a6= *_i32(a,uint32(s<<2)+uint32(_consts[160]))
if a6<=B{goto N
}
af=s
ag=ae
O:if af!=ag{ad=af
a5=s
ae=ag
goto M
}
H=ab
i: *_i32(a,uint32(c)+60)=H
g: *_i32(a,uint32(l1))=18
P:ah=int32(*_i8(a,uint32(j)+36))
if ah<2{goto d
}
J=base.I32_extend8_s(ah-bZ)
ai=base.I32_extend8_s(ah-1)
if ai<=J{goto Q
}
bf=J-ai
*_u8(a,uint32(j)+254)=uint8(bf)
bg=0
bh=bg-base.I32_extend8_s(bf)
if bh==bg{aj=J
goto o
}
base.MemoryCopy(m,j+222,j+38,bh)
aj=J
o:cg=1
*_u8(a,uint32(j)+36)=uint8(cg)
ch= *_i32(a,uint32(A))
*_i32(a,uint32(A))=ch-aj
d:ci= *_i32(a,uint32(b)+64)
if ci!=0{goto R
}
bi= *_i32(a,uint32(l1))
ck= *_i32(a,uint32(b)+60)
if ck==0{goto S
}
bj=bi
T:if 0<bj{goto j
}
U:cm= *_i32(a,uint32(b)+60)
if cm==0{goto V
}
W:co= *_i32(a,uint32(i)+8)
K=co
L=l
N=p
goto f
w:if uint32(u)<=uint32(n){z=n
goto e
}
q=n
X:bt= *_i32(a,uint32(l0)+20)
if uint32(l)<uint32(bt){goto Y
}
*_i32(a,uint32(l1))=15
z=q
goto e
Z:z=u
goto e
p: *_u8(a,uint32(b)+52)=uint8(aw)
ax=q+1
if ax!=u{q=ax
goto X
}
goto Z
Y:e=int32(*_u8(a,uint32(q)))
r=base.I32_extend8_s(e)
switch e-10{case 0,3:goto aa
default:case 4:goto ab
case 5:goto ac
case 17:goto ad
}
bz=0
*_u8(a,uint32(b)+68)=uint8(bz)
T=q+1
*_i32(a,uint32(i)+8)=T
ap=int32(*_i8(a,uint32(b)+52))
w=int32(*_u8(a,uint32(D+ap)))
if 62<uint32((r+95)&255){k=w
goto k
}
bA= *_i32(a,uint32(b)+64)
if bA!=4{k=w
goto k
}
if w&252!=4{goto ae
}
k=w
k:o=q+1
switch k{case 0:goto af
case 1:goto ag
case 2:goto ah
case 3:goto ai
default:case 8:goto aj
}
if uint32(o)<uint32(u){goto ak
}
bH= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(bH)+37)=uint8(r)
bI= *_i32(a,uint32(l0)+4)
bJ=1
*_u8(a,uint32(bI)+36)=uint8(bJ)
z=o
goto e
al:bK=0
*_u8(a,uint32(b)+68)=uint8(bK)
av=q+1
*_i32(a,uint32(i)+8)=av
f=15
d=65535
g=av
h=p
goto a
aj:if 63<=uint32((r-33)&255){goto am
}
au=e+65344
an:f=e
d=au
g=o
h=k
goto a
ai:if r<0{f=e
d=65535
g=o
h=k
goto a
}
if uint32(r)<92{goto ao
}
if e!=126{goto ap
}
f=e
d=8254
g=o
h=k
goto a
ah:if 0<=r{goto aq
}
at=65535
ar:bG=int32(*_u8(a,uint32(b)+53))
*_u8(a,uint32(b)+52)=uint8(bG)
f=e
d=at
g=o
h=k
goto a
ag:bC=int32(*_u8(a,uint32(b)+53))
*_u8(a,uint32(b)+52)=uint8(bC)
if r<0{goto as
}
as=e|128
at:f=e
d=as
g=o
h=k
goto a
af:if r<0{goto au
}
ar=e
av:f=e
d=ar
g=o
h=k
goto a
ae:aq=e+65216
if ap<2{goto aw
}
bB=int32(*_u8(a,uint32(b)+53))
*_u8(a,uint32(b)+52)=uint8(bB)
f=e
d=aq
g=T
h=w
goto a
aa: *_i32(a,uint32(i)+8)=q+1
am=int32(*_u8(a,uint32(D)))
switch am{case 0,3:ao=am
goto ax
default:}
an=0
*_u8(a,uint32(D))=uint8(an)
ao=an
ax:S=0
*_u8(a,uint32(b)+68)=uint8(S)
*_u8(a,uint32(b)+52)=uint8(S)
*_u8(a,uint32(b)+50)=uint8(S)
k=ao
goto k
ad: *_i32(a,uint32(i)+8)=q
by= *_i32(a,uint32(l0)+4)
E=1
n=q
j=by
goto h
ab:bv= *_i32(a,uint32(b)+64)
if bv==3{goto ay
}
bx=0
*_u8(a,uint32(b)+68)=uint8(bx)
al=q+1
*_i32(a,uint32(i)+8)=al
f=14
d=65535
g=al
h=p
goto a
ac:bu= *_i32(a,uint32(b)+64)
if bu!=3{goto al
}
aw=0
goto p
ay:bw=8
*_u8(a,uint32(b)+49)=uint8(bw)
aw=1
goto p
aw:f=e
d=aq
g=T
h=w
goto a
au:ar=65535
goto av
as:as=65535
goto at
aq:bD= *_i32(a,uint32(b)+8)
bE= *_i32(a,uint32(bD)+36)
bF=int32(*_u16(a,uint32(bE+(r|128)&255<<2)))
at=bF
goto ar
ao:f=e
d=e
g=o
h=k
goto a
ap:if e==92{f=e
d=165
g=o
h=k
goto a
}
f=e
d=e
g=o
h=k
goto a
am:au=65535
goto an
ak:E=2
n=o
t=e
p=k
goto h
m:W=65535
if uint32(ay&255)<94{goto az
}
if 31<uint32(v){goto q
}
if int32(1)<<(uint(v)%32)&134266880==0{goto q
}
f=t
d=W
g=n
h=p
goto a
z:V=U+32896
goto A
y:aA=1
aB=t&aA
aC=aB+t
aD=aC&255
aE=int32(uint32(aD)>>(uint(aA)%32))
aF=0
if aF<=base.I32_extend8_s(aC){goto aA
}
aG=aF
aB:if uint32(aD)<96{goto aC
}
aH=aG
aD: *_u8(a,uint32(i)+14)=uint8(aH)
if uint32(v)<96{goto aE
}
aI=32
aF:if aB!=0{goto aG
}
aJ=126
aH:aK=v+aJ
goto B
aA:aG=aE-80
goto aB
aC:aH=aE+112
goto aD
aE:aI=31
goto aF
aG:aJ=aI
goto aH
az:f=t
d=W
g=n
h=p
goto a
q:aM=n+1
*_i32(a,uint32(i)+8)=aM
f=t<<8|v+65536
d=W
g=aM
h=p
goto a
C:aN= *_i32(a,uint32(l0)+24)
if aN!=0{goto aI
}
aJ: *_u16(a,uint32(l))=uint16(d)
K=g
L=l+2
N=h
goto f
aI:bO= *_i32(a,uint32(l0)+16)
if uint32(f)<256{goto aK
}
aO= -2
aL:bP= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aN+(l-bO)<<1))=aO+g-bP
goto aJ
aK:aO= -1
goto aL
D:bQ=int32(uint32(d+67043328)>>10)-10240
*_u16(a,uint32(l))=uint16(bQ)
X= *_i32(a,uint32(l0)+24)
if X==0{goto aM
}
aP= *_i32(a,uint32(l0)+16)
if uint32(f)<256{goto aN
}
aQ= -2
aO:bS= *_i32(a,uint32(l0)+8)
aR=aQ+g-bS
*_i32(a,uint32(X+(l-aP)<<1))=aR
F=l+2
bT= *_i32(a,uint32(l0)+20)
if uint32(F)<uint32(bT){goto aP
}
aS=F
aQ:Z= *_i32(a,uint32(l0)+4)
aT=int32(*_i8(a,uint32(Z)+65))
aU=1
bU=aT+aU
*_u8(a,uint32(Z)+65)=uint8(bU)
bV=d&1023|56320
*_u16(a,uint32(Z+aT<<(uint(aU)%32)+116))=uint16(bV)
K=g
L=aS
N=h
goto f
r:K=g
L=l+4
N=h
goto f
aP:bX=d&1023|56320
*_u16(a,uint32(F))=uint16(bX)
*_i32(a,uint32(X+(F-aP)<<1))=aR
goto r
aR:bW=d&1023|56320
*_u16(a,uint32(Y))=uint16(bW)
goto r
aM:Y=l+2
bR= *_i32(a,uint32(l0)+20)
if uint32(Y)<uint32(bR){goto aR
}
aS=Y
goto aQ
aN:aQ= -1
goto aO
E: *_u8(a,uint32(aa)+38)=uint8(f)
aV=2
aW=int32(uint32(f)>>8)
goto F
G:aX=10
goto H
s:switch int32(-1){case 0:goto aS
case 1:goto aT
default:}
C=int32(*_u8(a,uint32(s)+uint32(_consts[161])))
a8=base.I32_extend8_s(C)
switch C-1{case 0,1:goto aU
case 2,3,4,5,6,7,8,9,10,11,12,13,14:goto aV
case 15:goto aW
default:}
if C==255{goto c
}
aV:cd= *_i32(a,uint32(c)+64)
bd=1
ce=int32(*_u16(a,uint32(cd<<(uint(bd)%32))+uint32(_consts[162])))
if int32(uint32(ce)>>(uint(a8)%32))&bd==0{goto c
}
*_u8(a,uint32(c)+48)=uint8(C)
b:be= *_i32(a,uint32(l1))
if be<=0{goto aX
}
switch be-18{case 0:goto P
case 1:goto t
default:goto d
}
aY: *_i32(a,uint32(c)+60)=0
goto s
aZ: *_i32(a,uint32(c)+60)=B
if G==0{goto d
}
if G==255{goto g
}
goto s
a0:H=B
goto i
L:H=ab
goto i
a1:G=int32(*_u8(a,uint32(s)+uint32(_consts[163])))
if uint32(G-1)<2{goto aY
}
if G!=255{goto a2
}
goto a0
N:if B<=a6{goto a1
}
af=ad
ag=s
goto O
a2:a7= *_i32(a,uint32(A))
if uint32(u)<=uint32(a7){goto aZ
}
ac=a7
aZ=B
goto K
t: *_i32(a,uint32(j)+256)=0
goto d
c: *_i32(a,uint32(l1))=19
goto t
aS:if s!=48{goto c
}
goto b
aT:I=int32(*_u8(a,uint32(s)+uint32(_consts[164])))
switch I-1{case 0,32:goto u
case 1:goto a3
case 2,3,4,5,6,7,8,9,10,11,12,13,14,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto a4
case 15:goto a5
case 16:goto a6
case 33:goto a7
default:}
if I==255{goto c
}
a4:cc= *_i32(a,uint32(c)+64)
if cc==0{goto c
}
*_u8(a,uint32(c)+51)=uint8(I)
goto b
aU:b4= *_i32(a,uint32(c)+64)
ba=1
b5=int32(*_u16(a,uint32(b4<<(uint(ba)%32))+uint32(_consts[162])))
if int32(uint32(b5)>>(uint(a8)%32))&ba==0{goto c
}
*_u8(a,uint32(c)+50)=uint8(C)
goto b
aW:b2=int32(*_u8(a,uint32(c)+50))
if b2==0{goto g
}
a9=int32(*_i8(a,uint32(c)+52))
if a9<=1{goto a8
}
a9:b3=2
*_u8(a,uint32(c)+52)=uint8(b3)
goto b
a8: *_u8(a,uint32(c)+53)=uint8(a9)
goto a9
a7:cb=34
*_u8(a,uint32(c)+50)=uint8(cb)
goto b
u: *_u8(a,uint32(c)+49)=uint8(I)
goto b
a3:ca= *_i32(a,uint32(c)+64)
if ca==0{goto c
}
goto u
a6:b8=int32(*_u8(a,uint32(c)+51))
if b8==0{goto g
}
bc=int32(*_i8(a,uint32(c)+52))
if bc<=1{goto ba
}
bb:b9=3
*_u8(a,uint32(c)+52)=uint8(b9)
goto b
a5:b6=int32(*_u8(a,uint32(c)+50))
if b6==0{goto g
}
bb=int32(*_i8(a,uint32(c)+52))
if bb<=1{goto bc
}
bd:b7=2
*_u8(a,uint32(c)+52)=uint8(b7)
goto b
bc: *_u8(a,uint32(c)+53)=uint8(bb)
goto bd
ba: *_u8(a,uint32(c)+53)=uint8(bc)
goto bb
aX:cf=0
*_u8(a,uint32(j)+36)=uint8(cf)
goto d
Q:aj=ai
goto o
j: *_i32(a,uint32(l0)+16)=l
cr= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+8)=cr
cs=0
*_u8(a,uint32(b)+68)=uint8(cs)
goto I
be: *_i32(a,uint32(l1))=18
bk= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bk)+256)=2
cp= *_i32(a,uint32(i)+8)
cq=bY+(cp-n)
*_u8(a,uint32(bk)+36)=uint8(cq)
goto j
S:if 0<bi{goto j
}
cl=int32(*_u8(a,uint32(b)+68))
if cl!=0{goto be
}
goto U
R:cj= *_i32(a,uint32(l1))
bj=cj
goto T
V:cn=1
*_u8(a,uint32(b)+68)=uint8(cn)
goto W
}
func Fn35129(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,h,aG,a1,a2,ck,aa,a3,k,cl,a4,a5,a6,a7,aH,a8 int32
var a9,aI,x,aJ,l,aK,f,i,N,ab,ac,aL,ba,bb,bc,aM int32
var ad,O,y,z,P,A,Q,R,aN,bd,aO,ae,be,bf,bg,bh int32
var af,ag,ah,ai,aj,ak,s,al,am,an,ao,cm,ap,aP,aq,bi int32
var bj,ar,bk,bl,bm,bn,bo,bp,bq,br,bs,n,o,bt,bu,aQ int32
var S,T,d,b,as,at,bv,j,p,U,e,c,t,B,bw,q int32
var V,u,bx,C,r,g,v,by,bz,bA,au,bB,W,bC,bD,bE int32
var bF,w,bG,X,D,bH,bI,aR,bJ,bK,aS,aT,bL,Y,cn,aU int32
var bM,aV,av,aW,bN,bO,aX,bP,aw,co,bQ,bR,cp,bS,bT,bU int32
var bV,bW,bX,bY,ax,bZ,b0,b1,b2,aY,b3,b4,aZ,Z,cq,b5 int32
var cr,cs,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ay,az int32
var aA,aB,aC,aD,aE,aF,E,F,G,H,I,J,K,a0,ct,ci int32
var cj int32
_=ct
L=0
h= *_i32(a,uint32(l0)+4)
aG=h+37
a1= *_i32(a,uint32(h)+44)
if a1!=0{goto r
}
a2=64
s:ck= *_i32(a,uint32(l0)+24)
aa= *_i32(a,uint32(l0)+20)
a3= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+12)
cl= *_i32(a,uint32(l0)+8)
a4=int32(*_i8(a,uint32(h)+36))
a5= *_i32(a,uint32(h)+48)
a6=a5&3
if a6==0{goto t
}
if a4<=0{goto u
}
a7= -1
if uint32(a3)<uint32(aa){goto v
}
aH=a7
f:a8=aH
a9=0
w:aI=a9
x=cl
aJ=a8
l=ck
aK=L
f=a3
i=a2
N=L
ab=a4
ac=a6
aL=L
ba=aa
bb=a5
g:if aI==0{goto x
}
s=x
al=ab
am=ac
an=bb>>2
y:if uint32(k)<=uint32(s){E=s
F=l
G=f
H=i
I=al
J=am
K=an
goto a
}
ao=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(aG+base.I32_extend8_s(al)))=uint8(ao)
if uint32(ao)<=32{goto z
}
ap=ao-13
A:aP=am-1
switch aP{case 0:aq=ap
goto h
case 1:goto B
default:}
aq=ap*59049
h:bi=al+1
if aq<0{goto C
}
bj=s+1
ar=aq+an
if aP!=0{s=bj
al=bi
am=aP
an=ar
goto y
}
bk=0
bl=i+ar
if 1114111<uint32(bl){goto D
}
bm=1
bn=bj
bo=l
bp=bl
bq=f
br=i
bs=N+ac
n=0
o=bk
bt=f
bu=ar
E:aQ=bm
S=bn
T=aJ
d=bo
b=bp
as=bq
at=br
bv=bs
j=bt
p=bu
i:if aQ==0{goto F
}
if 4294924444<=uint32(b-55204){goto G
}
aZ=b&2147483520|64
if 65535<uint32(b){goto H
}
Z=aZ
b: *_i32(a,uint32(d))=T
*_u16(a,uint32(j))=uint16(b)
cf=d+4
cg=j+2
ch=Z
I:aQ=0
d=cf
as=cg
at=ch
goto i
r:a2=a1
goto s
v:a8=a7
a9=1
goto w
t:aH=L
goto f
u:aH=L
goto f
a: *_u8(a,uint32(h)+36)=uint8(I)
*_i32(a,uint32(l0)+24)=F
*_i32(a,uint32(l0)+16)=G
*_i32(a,uint32(l0)+8)=E
a0= *_i32(a,uint32(l1))
ct=base.B2i32(a0==12)
if a0==12{goto J
}
ci=K<<2|J
K: *_i32(a,uint32(h)+48)=ci
if a0==12{goto L
}
cj=H
M: *_i32(a,uint32(h)+44)=cj
return
N: *_i32(a,uint32(l1))=ay
E=az
F=aA
G=aB
H=aC
I=aD
J=aE
K=aF
goto a
c:goto N
x:bc=(ba-f)>>1
aM=k-x
if bc<aM{goto O
}
ad=aM
P:if ad<=0{af=x
ag=l
ah=f
ai=i
aj=N
ak=ad
goto e
}
O=x
y=l
z=f
P=i
A=N
Q=ad
Q:R=int32(*_u8(a,uint32(O)))
if 0<=base.I32_extend8_s(R-80){goto R
}
if 32<uint32(R){af=O
ag=y
ah=z
ai=P
aj=A
ak=Q
goto e
}
*_i32(a,uint32(y))=A
*_u16(a,uint32(z))=uint16(R)
if R!=32{goto S
}
bd=P
T:aO=bd
U:ae=1
be=O+ae
bf=z+2
bg=y+4
bh=A+ae
if ae<Q{O=be
y=bg
z=bf
P=aO
A=bh
Q=Q-ae
goto Q
}
af=be
ag=bg
ah=bf
ai=aO
aj=bh
ak=0
e:bm=0
bn=af
bo=ag
bp=aK
bq=ah
br=ai
bs=aj
n=ab
o=ak
bt=aL
bu=aM
goto E
O:ad=bc
goto P
R:aN=R+P-144
if 12287<aN{af=O
ag=y
ah=z
ai=P
aj=A
ak=Q
goto e
}
*_i32(a,uint32(y))=A
*_u16(a,uint32(z))=uint16(aN)
aO=aN&-128|64
goto U
S:bd=64
goto T
D:ay=12
az=s+1
aA=l
aB=f
aC=i
aD=0
aE=bk
aF=ar
goto c
C:ay=12
az=s+1
aA=l
aB=f
aC=i
aD=bi
aE=am
aF=an
goto c
z:cm=int32(*_i8(a,uint32(ao)+uint32(_consts[165])))
ap=cm
goto A
B:aq=ap*243
goto h
j: *_u8(a,uint32(b8+h))=uint8(ce)
ay=b6
az=b7
aA=b9
aB=ca
aC=cb
aD=cc
aE=o
aF=cd
goto c
F:if uint32(k)<=uint32(S){E=S
F=d
G=as
H=at
I=n
J=o
K=p
goto a
}
U=S
e=d
c=as
t=at
B=bv
V:if uint32(aa)<=uint32(c){goto W
}
bw=1
q=U+bw
V=B+bw
u=int32(*_u8(a,uint32(U)))
if base.I32_extend8_s(u-80)<0{goto X
}
bI=u
aR=q
bJ=V
bK=t
aS=V
aT=B
bL=t-144
Y:Y=bL+bI&255
if 12287<Y{goto Z
}
*_i32(a,uint32(e))=aT
*_u16(a,uint32(c))=uint16(Y)
cn= *_i32(a,uint32(l0)+20)
aI=0
x=aR
aJ=bJ
l=e+4
aK=Y
f=c+2
i=Y&-128|64
N=aS
ab=n
ac=o
aL=j
ba=cn
goto g
aa:E=ax
F=b3
G=b4
H=aY
I=n
J=o
K=p
goto a
W:ay=15
az=U
aA=e
aB=c
aC=t
aD=n
aE=o
aF=p
goto c
k: *_i32(a,uint32(e))=bZ
b2=bY&255
*_u16(a,uint32(c))=uint16(b2)
if b2!=32{goto ab
}
aY=b0
ac:b3=e+4
b4=c+2
if uint32(ax)<uint32(k){U=ax
e=b3
c=b4
t=aY
B=b1
goto V
}
goto aa
l:aQ=1
S=bS
T=bT
d=e
b=bU
as=c
at=bV
bv=bW
j=c
p=bX
goto i
m:bN=aU&255
if 143<uint32(bN){goto ad
}
bO= -19504
ae:aX=bN*243+bO
bP=bM+2
aw=int32(*_u8(a,uint32(aW)))
if 33<=uint32(aw){goto af
}
co=int32(*_i8(a,uint32(aw)+uint32(_consts[165])))
if int64(1)<<(uint(base.I64_extend_i32_u(aw))%64)&4496359297!=0{goto n
}
bQ=co
ag:bR=av+aX+bQ
if 1114112<=uint32(bR){goto n
}
bS=bP
bT=aV
bU=bR
bV=av
bW=aV+2
bX=aX
goto l
X:bx=u&255
if uint32(bx)<33{goto ah
}
if 213<uint32((u-37)&255){goto o
}
if uint32(k)<=uint32(q){goto o
}
aU=u
bM=U
aV=B
av=t
aW=q
goto m
ah:bY=u
ax=q
bZ=B
b0=t
b1=V
goto k
o:if bx!=255{goto ai
}
C=64
if uint32(k)<=uint32(q){goto aj
}
r=q
g=V
ak:v=int32(*_u8(a,uint32(r)))
if 0<=base.I32_extend8_s(v-80){goto al
}
bz=v&255
if uint32(bz)<=32{goto am
}
au=r+1
if 213<uint32((v-37)&255){goto p
}
if uint32(k)<=uint32(au){goto p
}
aU=v
bM=r
aV=g
av=C
aW=r+1
goto m
q: *_u8(a,uint32(aG))=uint8(W)
w=W&255
if 80<=uint32(w){goto an
}
if 37<=uint32(w){goto ao
}
if W&255==33{X= -14536567
D=3
goto d
}
bG=w*59049-2195326
ap:X=bG
D=2
d:bH=1
aI=bH
x=bF
aJ=bC
l=e
aK=b
f=c
i=bD
N=bE
ab=bH
ac=D
aL=j
bb=D|X<<2
goto g
ai:W=u
bC=B
bD=t
bE=V
bF=q
goto q
aj:E=q
F=e
G=c
H=C
I=n
J=o
K=p
goto a
aq:bB=1
W=v
bC=g
bD=C
bE=g+bB
bF=r+bB
goto q
al:by=1
bI=v
aR=r+by
bJ=g
bK=C
aS=g+by
aT=g
bL= -80
goto Y
am:bA=1
bY=v
ax=r+bA
bZ=g
b0=C
b1=g+bA
goto k
p:if bz!=255{goto aq
}
if uint32(k)<=uint32(au){E=au
F=e
G=c
H=C
I=n
J=o
K=p
goto a
}
r=au
g=g+1
goto ak
an:if uint32(w)<=250{goto ar
}
if W&255==254{X=187660
D=3
goto d
}
bG=w*59049-14810786
goto ap
ar:X=w*243-50480
D=1
goto d
ao:X=w*243-19504
D=1
goto d
Z:bS=aR
bT=aT
bU=Y
bV=bK
bW=aS
bX=p
goto l
ad:bO= -50480
goto ae
n: *_u8(a,uint32(aG))=uint8(aU)
cp=int32(*_u8(a,uint32(aW)))
b6=12
b7=bP
b8=38
b9=e
ca=c
cb=av
cc=2
cd=aX
ce=cp
goto j
af:bQ=aw-13
goto ag
ab:aY=64
goto ac
H:cq=int32(uint32(b)>>10)-10304
*_u16(a,uint32(j))=uint16(cq)
b5=j+2
if uint32(b5)<uint32(aa){goto as
}
*_i32(a,uint32(d))=T
cs=b&1023|56320
*_u16(a,uint32(h)+116)=uint16(cs)
b6=15
b7=S
b8=65
b9=d+4
ca=b5
cb=aZ
cc=n
cd=p
ce=1
goto j
G:if uint32(b)<12448{Z=12400
goto b
}
if uint32(b-19968)<20902{Z=30481
goto b
}
if 44031<uint32(b){Z=49617
goto b
}
Z=b&65408|64
goto b
as: *_i32(a,uint32(d)+4)=T
*_i32(a,uint32(d))=T
cr=b&1023|56320
*_u16(a,uint32(j)+2)=uint16(cr)
cf=d+8
cg=j+4
ch=aZ
goto I
J:ci=0
goto K
L:cj=64
goto M
}
func Fn35985(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,eR,e,b8,eS,eT,b9,ca,eU,cb,cc,cd,eV,ce,s,eW int32
var a0,eX,eY,cf,eZ,cg,e0,ac,ad,a1,p,e1,e2,e3,e4,e5 int32
var ae,b,e6,e7,e8,e9,fa,ch,fb,fc,fd,ci,c,fe,ff,cj int32
var ck,fg,fh,cl,cm,fi,az,cn,co,fj,aA,cp,cq,cr,fk,f int32
var cs,ct,fl,cu,cv,fm,aB,fn,cw,a2,cx,cy,cz,fo,af,fp int32
var cA,cB,fq,cC,t,u,fr,q,v,ag,a3,w,cD,cE,a4,cF int32
var cG,ah,cH,a5,cI,cJ,cK,a6,fs,ft,fu,fv,cL,fw,cM,aC int32
var fx,fy,ai,n,x,aj,a7,y,cN,cO,a8,cP,cQ,ak,cR,a9 int32
var cS,cT,cU,ba,fz,cV,aD,fA,fB,fC,fD,fE,fF,al,z,am int32
var bb,A,cW,cX,bc,cY,cZ,an,c0,bd,c1,c2,c3,be,fG,c4 int32
var c5,fH,fI,c6,c7,fJ,aE,fK,h,fL,B,ao,bf,C,c8,c9 int32
var bg,da,db,ap,dc,bh,dd,de,df,bi,fM,dg,dh,fN,fO,di int32
var dj,fP,aF,fQ,i,fR,D,aq,bj,E,dk,dl,bk,dm,dn,ar int32
var do,bl,dp,dq,dr,bm,fS,ds,fT,fU,fV,dt,du,fW,aG,fX int32
var g,fY,F,as,bn,G,dv,dw,bo,dx,dy,at,dz,bp,dA,dB int32
var dC,bq,fZ,f0,aH,f1,r,j,f2,dD,dE,dF,br,H,bs,I int32
var bt,f3,f4,bu,dG,dH,dI,aI,aJ,f5,f6,f7,dJ,dK,dL,bv int32
var J,bw,K,bx,f8,f9,by,dM,dN,dO,aK,aL,ga,gb,gc,dP int32
var dQ,dR,bz,L,bA,N,bB,gd,ge,bC,dS,dT,dU,aM,aN,gf int32
var gg,gh,dV,dW,dX,bD,O,bE,P,bF,gi,gj,bG,dY,dZ,d0 int32
var aO,aP,gk,gl,gm,d1,d2,d3,bH,Q,bI,R,bJ,gn,gp,bK int32
var d4,d5,d6,aQ,aR,gq,gr,gs,d7,d8,d9,bL,S,bM,T,bN int32
var gt,gu,bO,ea,eb,ec,aS,aT,gv,gw,gx,ed,ee,ef,bP,U int32
var bQ,V,bR,gy,gz,bS,eg,eh,ei,aU,aV,gA,gB,gC,ej,ek int32
var el,bT,W,bU,X,bV,gD,gE,bW,em,en,eo,aW,aX,gF,gG int32
var gH,o,gI,k,gJ,gK,ep,eq,gL,aY,gM,aZ,gN,Y,au,bX int32
var Z,er,es,bY,et,eu,av,ev,bZ,ew,ex,ey,b0,gO,gP,gQ int32
var gR,ez,gS,gT,eA,eB,gU,eC,gV,b1,gW,eD,aw,b2,aa,ax int32
var b3,ab,eE,eF,b4,eG,eH,ay,eI,b5,eJ,eK,eL,b6,gX,gY int32
var eM,gZ,g0,g1,eN,eO,eP,g2,g3,g4,g5,g6,g7,g8,eQ,g9 int32
var ha,d int32
var b7 int64
l=0
eR=m.G0
e=eR-16
m.G0=e
*_i32(a,uint32(e)+8)=l
b8=2
if l0==l{d=b8
goto b
}
if l1==0{d=b8
goto b
}
eS=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if eS&1!=0{goto ax
}
ay:b9=0
*_i32(a,uint32(l1))=b9
ca=3
eU=int32(*_u8(a,uint32(l0)))
cb=base.B2i32(eU==60)
*_i32(a,uint32(e+12))=cb
cc=l0+cb
cd=4
eV=Fn37998(m,cc,9362219,cd)
a=m.M
if eV!=0{goto az
}
ce=cd
aA:s=cc+ce
eW=Fn37998(m,s,9439262,7)
a=m.M
if eW==0{ac=7
ad=8695704
goto g
}
a0=8
eX=Fn37998(m,s,9439261,a0)
a=m.M
if eX==0{ac=a0
ad=8695686
goto g
}
eY=Fn37998(m,s,9439077,8)
a=m.M
if eY==0{ac=a0
ad=8559708
goto g
}
cf=9
eZ=Fn37998(m,s,9439076,cf)
a=m.M
if eZ==0{ac=cf
ad=8559707
goto g
}
cg=8
e0=Fn37998(m,s,9439270,cg)
a=m.M
if e0!=0{a1=0
goto aB
}
ac=cg
ad=8814902
g: *_i32(a,uint32(e+8))=ad
a1=ac+s
aB:if a1==0{d=ca
goto b
}
p= *_i32(a,uint32(e)+8)
if p!=0{goto aC
}
Fn37790(m,9260772,9127409,856,8451355)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=e+16
return d
ax: *_i32(a,uint32(e))=l0
Fn36001(m,1,9823754,e)
a=m.M
eT=m.ExcPending
if eT==0{goto ay
}
a:return 0
az:ce=b9
goto aA
f:Fn35987(m,c)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
d=1
goto b
c:eQ=0
Fn36083(m,b,eQ)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
*_i32(a,uint32(l1))=c
d=eQ
goto b
t:Fn35987(m,c)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
d=10
goto b
aC:e1=Fn37990(m,8695704,p)
a=m.M
if e1==0{ae=l
goto h
}
e2=Fn37990(m,8695686,p)
a=m.M
if e2==0{ae=l
goto h
}
e3=Fn37990(m,8814902,p)
a=m.M
if e3==0{goto aD
}
e4=Fn37990(m,8559708,p)
a=m.M
if e4==0{ae=l
goto h
}
e5=Fn37990(m,8559707,p)
a=m.M
if e5!=0{d=ca
goto b
}
ae=l
h:b=Fn36095(m,a1)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if b==0{goto aE
}
e7= *_i32(a,uint32(e)+12)
if e7!=0{goto aF
}
aG:ci=1
c=Fn36087(m,ci,40)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if c==0{goto aH
}
b7=0
*_i64(a,uint32(c)+8)=b7
*_i32(a,uint32(c))=0
*_i64(a,uint32(c)+16)=b7
*_i64(a,uint32(c)+28)=b7
cj=1
*_i32(a,uint32(c)+24)=int32(uint32(l2)>>3)&cj-cj
ck=Fn36095(m,p)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
*_i32(a,uint32(c)+4)=ck
if ck==0{goto aI
}
cl=47
cm=Fn37989(m,b,cl)
a=m.M
fi=int32(*_u8(a,uint32(cm)))
if fi==cl{goto aJ
}
az=0
aK:if az!=0{goto aL
}
cn=63
co=Fn37989(m,b,cn)
a=m.M
fj=int32(*_u8(a,uint32(co)))
if fj==cn{goto aM
}
aA=0
aN:if aA==0{goto aO
}
cp=aA
cq=aA+1
cr=0
aP:fk=0
*_u8(a,uint32(cp))=uint8(fk)
f=cr
cs=cq
aQ:ct=0
if ae!=0{ai=ct
n=cs
goto i
}
fl=int32(*_u8(a,uint32(b)))
if fl==91{goto aR
}
cA=58
cB=Fn37989(m,b,cA)
a=m.M
fq=int32(*_u8(a,uint32(cB)))
if fq==cA{goto aS
}
cC=0
aT:t=ct
u=cC
u:if u!=0{goto aU
}
aC=0
if l2&2==aC{ai=t
n=aC
goto i
}
fx= *_i32(a,uint32(c)+4)
fy=Fn37990(m,fx,8559708)
a=m.M
if fy==0{goto aV
}
*_i32(a,uint32(c)+12)=389
ai=t
n=aC
i:x=b
aj=b
aW:a7=int32(*_u8(a,uint32(x)))
if a7!=37{goto aX
}
y=int32(*_u8(a,uint32(x)+1))
cN=y-48
if uint32(cN&255)<10{goto v
}
switch y&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto v
default:ba=b
}
w:fz=0
*_u8(a,uint32(ba))=uint8(fz)
cV=c+8
aD=Fn36095(m,ai+b)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
*_i32(a,uint32(cV))=aD
if aD==0{goto aY
}
if l2&1==0{goto x
}
fC=int32(*_u8(a,uint32(aD)))
if fC!=0{goto x
}
Fn36083(m,aD,0)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
*_i32(a,uint32(cV))=0
x:if f!=0{goto y
}
if n==0{goto y
}
fE=int32(*_u8(a,uint32(n)))
if fE!=63{goto c
}
fF=int32(*_u8(a,uint32(n)+1))
if fF!=0{goto aZ
}
if l2&4!=0{goto c
}
c4=9844351
a0:c5=Fn36095(m,c4)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
*_i32(a,uint32(c)+16)=c5
if c5!=0{goto c
}
Fn36083(m,b,0)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto f
aD:ae=1
goto h
aE:d=1
goto b
aF:e8=int32(*_u8(a,uint32(b)))
if e8==0{goto a1
}
fa=Fn37997(m,b)
a=m.M
ch=fa+b-1
fb=int32(*_u8(a,uint32(ch)))
if fb!=62{goto a2
}
fd=0
*_u8(a,uint32(ch))=uint8(fd)
goto aG
a1:Fn36083(m,b,0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
d=4
goto b
a2:Fn36083(m,b,0)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
d=4
goto b
aH:Fn36083(m,b,0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
d=ci
goto b
aI:Fn36083(m,b,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto f
aJ:az=cm
goto aK
aL:cp=az
cq=l
cr=az+1
goto aP
aM:aA=co
goto aN
aO:f=0
cs=l
goto aQ
j:Fn35987(m,c)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
d=5
goto b
k:Fn36083(m,b,0)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
goto j
aR:cu=93
cv=Fn37989(m,b,cu)
a=m.M
fm=int32(*_u8(a,uint32(cv)))
if fm==cu{goto a3
}
aB=0
a4:if aB==0{goto a5
}
cw=0
*_u8(a,uint32(aB))=uint8(cw)
a2=1
cx=aB+a2
cy=58
cz=Fn37989(m,cx,cy)
a=m.M
fo=int32(*_u8(a,uint32(cz)))
if fo==cy{goto a6
}
af=cw
a7:if af==0{t=a2
u=af
goto u
}
if af==cx{t=a2
u=af
goto u
}
Fn36083(m,b,0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto j
a3:aB=cv
goto a4
a5:Fn36083(m,b,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto j
a6:af=cz
goto a7
aS:cC=cB
goto aT
aU:fr=0
*_u8(a,uint32(u))=uint8(fr)
q=u+1
v=q
ag=q
a8:a3=int32(*_u8(a,uint32(v)))
if a3!=37{goto a9
}
w=int32(*_u8(a,uint32(v)+1))
cD=w-48
if uint32(cD&255)<10{goto z
}
switch w&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto z
default:a6=q
}
A:fs=0
*_u8(a,uint32(a6))=uint8(fs)
ft=int32(*_u8(a,uint32(u)+1))
if ft==0{goto k
}
fu=Fn37981(m,q,e+4,10)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i32(a,uint32(c)+12)=fu
cL= *_i32(a,uint32(e)+4)
if cL==q{goto k
}
fw=int32(*_u8(a,uint32(cL)))
if fw!=0{goto k
}
if f!=0{goto ba
}
cM=0
bb:ai=t
n=cM
goto i
bc:a6=ag
goto A
B:goto bc
C: *_u8(a,uint32(ag))=uint8(cI)
cK=1
v=cJ+cK
ag=ag+cK
goto a8
a9:if a3!=0{cI=a3
cJ=v
goto C
}
goto B
z:cE=int32(*_u8(a,uint32(v)+2))
if uint32((cE-48)&255)<10{goto bd
}
switch cE&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:a6=q
goto A
}
bd:if uint32(w&255)<58{a4=cD
goto D
}
if uint32((w-65)&255)<=5{goto be
}
a4=w-87
D:cF=a4<<4
*_u8(a,uint32(ag))=uint8(cF)
cG=v+2
ah=int32(*_i8(a,uint32(cG)))
if ah==0{goto B
}
cH=ah-48
if uint32(cH)<10{a5=cH
goto E
}
if uint32(ah-65)<=5{goto bf
}
a5=ah-87
E:cI=a5+cF
cJ=cG
goto C
be:a4=w-55
goto D
bf:a5=ah-55
goto E
ba:cM=q
goto bb
aV: *_i32(a,uint32(c)+12)=636
ai=t
n=aC
goto i
bg:ba=aj
goto w
F:goto bg
G: *_u8(a,uint32(aj))=uint8(cS)
cU=1
x=cT+cU
aj=aj+cU
goto aW
aX:if a7!=0{cS=a7
cT=x
goto G
}
goto F
v:cO=int32(*_u8(a,uint32(x)+2))
if uint32((cO-48)&255)<10{goto bh
}
switch cO&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:ba=b
goto w
}
bh:if uint32(y&255)<58{a8=cN
goto H
}
if uint32((y-65)&255)<=5{goto bi
}
a8=y-87
H:cP=a8<<4
*_u8(a,uint32(aj))=uint8(cP)
cQ=x+2
ak=int32(*_i8(a,uint32(cQ)))
if ak==0{goto F
}
cR=ak-48
if uint32(cR)<10{a9=cR
goto I
}
if uint32(ak-65)<=5{goto bj
}
a9=ak-87
I:cS=a9+cP
cT=cQ
goto G
bi:a8=y-55
goto H
bj:a9=ak-55
goto I
aY:Fn36083(m,b,0)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto f
y:if f==0{goto c
}
c6=63
c7=Fn37989(m,f,c6)
a=m.M
fJ=int32(*_u8(a,uint32(c7)))
if fJ==c6{goto bk
}
aE=0
bl:if aE!=0{goto bm
}
h=0
bn:fL=int32(*_u8(a,uint32(f)))
if fL!=0{goto bo
}
if l2&4!=0{goto J
}
dg=9844351
bp:dh=Fn36095(m,dg)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(c)+16)=dh
if dh!=0{goto J
}
Fn36083(m,b,0)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
goto f
aZ:al=n+1
z=al
am=al
bq:bb=int32(*_u8(a,uint32(z)))
if bb!=37{goto br
}
A=int32(*_u8(a,uint32(z)+1))
cW=A-48
if uint32(cW&255)<10{goto K
}
switch A&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto K
default:be=al
}
L:fG=0
*_u8(a,uint32(be))=uint8(fG)
c4=al
goto a0
bs:be=am
goto L
M:goto bs
N: *_u8(a,uint32(am))=uint8(c1)
c3=1
z=c2+c3
am=am+c3
goto bq
br:if bb!=0{c1=bb
c2=z
goto N
}
goto M
K:cX=int32(*_u8(a,uint32(z)+2))
if uint32((cX-48)&255)<10{goto bt
}
switch cX&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:be=al
goto L
}
bt:if uint32(A&255)<58{bc=cW
goto O
}
if uint32((A-65)&255)<=5{goto bu
}
bc=A-87
O:cY=bc<<4
*_u8(a,uint32(am))=uint8(cY)
cZ=z+2
an=int32(*_i8(a,uint32(cZ)))
if an==0{goto M
}
c0=an-48
if uint32(c0)<10{bd=c0
goto P
}
if uint32(an-65)<=5{goto bv
}
bd=an-87
P:c1=bd+cY
c2=cZ
goto N
bu:bc=A-55
goto O
bv:bd=an-55
goto P
bk:aE=c7
goto bl
bm:fK=0
*_u8(a,uint32(aE))=uint8(fK)
h=aE+1
goto bn
J:if h==0{goto c
}
di=63
dj=Fn37989(m,h,di)
a=m.M
fP=int32(*_u8(a,uint32(dj)))
if fP==di{goto bw
}
aF=0
bx:if aF!=0{goto by
}
i=0
bz:fR=int32(*_u8(a,uint32(h)))
if fR==0{goto Q
}
D=h
aq=h
bA:bj=int32(*_u8(a,uint32(D)))
if bj!=37{goto bB
}
E=int32(*_u8(a,uint32(D)+1))
dk=E-48
if uint32(dk&255)<10{goto R
}
switch E&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto R
default:bm=h
}
S:fS=0
*_u8(a,uint32(bm))=uint8(fS)
ds=Fn36004(m,h,9510910)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
*_i32(a,uint32(c)+20)=ds
if ds!=0{goto Q
}
Fn36083(m,b,0)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
Fn35987(m,c)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
d=7
goto b
bo:B=f
ao=f
bC:bf=int32(*_u8(a,uint32(B)))
if bf!=37{goto bD
}
C=int32(*_u8(a,uint32(B)+1))
c8=C-48
if uint32(c8&255)<10{goto T
}
switch C&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto T
default:bi=f
}
U:fM=0
*_u8(a,uint32(bi))=uint8(fM)
dg=f
goto bp
bE:bi=ao
goto U
V:goto bE
W: *_u8(a,uint32(ao))=uint8(dd)
df=1
B=de+df
ao=ao+df
goto bC
bD:if bf!=0{dd=bf
de=B
goto W
}
goto V
T:c9=int32(*_u8(a,uint32(B)+2))
if uint32((c9-48)&255)<10{goto bF
}
switch c9&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:bi=f
goto U
}
bF:if uint32(C&255)<58{bg=c8
goto X
}
if uint32((C-65)&255)<=5{goto bG
}
bg=C-87
X:da=bg<<4
*_u8(a,uint32(ao))=uint8(da)
db=B+2
ap=int32(*_i8(a,uint32(db)))
if ap==0{goto V
}
dc=ap-48
if uint32(dc)<10{bh=dc
goto Y
}
if uint32(ap-65)<=5{goto bH
}
bh=ap-87
Y:dd=bh+da
de=db
goto W
bG:bg=C-55
goto X
bH:bh=ap-55
goto Y
bw:aF=dj
goto bx
by:fQ=0
*_u8(a,uint32(aF))=uint8(fQ)
i=aF+1
goto bz
Q:if i==0{goto c
}
dt=63
du=Fn37989(m,i,dt)
a=m.M
fW=int32(*_u8(a,uint32(du)))
if fW==dt{goto bI
}
aG=0
bJ:if aG!=0{goto bK
}
g=0
bL:fY=int32(*_u8(a,uint32(i)))
if fY==0{goto Z
}
F=i
as=i
bM:bn=int32(*_u8(a,uint32(F)))
if bn!=37{goto bN
}
G=int32(*_u8(a,uint32(F)+1))
dv=G-48
if uint32(dv&255)<10{goto aa
}
switch G&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto aa
default:bq=i
}
ab:fZ=0
*_u8(a,uint32(bq))=uint8(fZ)
f0=m.G0
aH=f0-16
m.G0=aH
Fn36094(m,i,aH+8)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
r= -1
j=aH+8
f2= *_i32(a,uint32(j))
switch f2-3{case 0:goto bO
case 1:goto bP
default:k=r
case 3:goto bQ
case 4:goto bR
case 5:goto bS
case 8:goto bT
}
e:m.G0=aH+16
*_i32(a,uint32(c)+24)=k
if k!= -1{goto Z
}
Fn36083(m,b,0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
Fn35987(m,c)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
d=8
goto b
bU:bm=aq
goto S
ac:goto bU
ad: *_u8(a,uint32(aq))=uint8(dp)
dr=1
D=dq+dr
aq=aq+dr
goto bA
bB:if bj!=0{dp=bj
dq=D
goto ad
}
goto ac
R:dl=int32(*_u8(a,uint32(D)+2))
if uint32((dl-48)&255)<10{goto bV
}
switch dl&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:bm=h
goto S
}
bV:if uint32(E&255)<58{bk=dk
goto ae
}
if uint32((E-65)&255)<=5{goto bW
}
bk=E-87
ae:dm=bk<<4
*_u8(a,uint32(aq))=uint8(dm)
dn=D+2
ar=int32(*_i8(a,uint32(dn)))
if ar==0{goto ac
}
do=ar-48
if uint32(do)<10{bl=do
goto af
}
if uint32(ar-65)<=5{goto bX
}
bl=ar-87
af:dp=bl+dm
dq=dn
goto ad
bW:bk=E-55
goto ae
bX:bl=ar-55
goto af
bI:aG=du
goto bJ
bK:fX=0
*_u8(a,uint32(aG))=uint8(fX)
g=aG+1
goto bL
Z:if g==0{goto c
}
ep=63
eq=Fn37989(m,g,ep)
a=m.M
gL=int32(*_u8(a,uint32(eq)))
if gL==ep{goto bY
}
aY=0
bZ:if aY!=0{goto b0
}
aZ=0
b1:gN=int32(*_u8(a,uint32(g)))
if gN==0{goto ag
}
Y=g
au=g
b2:bX=int32(*_u8(a,uint32(Y)))
if bX!=37{goto b3
}
Z=int32(*_u8(a,uint32(Y)+1))
er=Z-48
if uint32(er&255)<10{goto ah
}
switch Z&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto ah
default:b0=g
}
ai:gO=0
*_u8(a,uint32(b0))=uint8(gO)
gP=int32(*_u8(a,uint32(g)))
if gP==0{goto b4
}
ez=Fn36095(m,g)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
*_i32(a,uint32(c)+28)=ez
if ez!=0{goto ag
}
Fn36083(m,b,0)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
goto f
b5:bq=as
goto ab
aj:goto b5
ak: *_u8(a,uint32(as))=uint8(dA)
dC=1
F=dB+dC
as=as+dC
goto bM
bN:if bn!=0{dA=bn
dB=F
goto ak
}
goto aj
aa:dw=int32(*_u8(a,uint32(F)+2))
if uint32((dw-48)&255)<10{goto b6
}
switch dw&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:bq=i
goto ab
}
b6:if uint32(G&255)<58{bo=dv
goto al
}
if uint32((G-65)&255)<=5{goto b7
}
bo=G-87
al:dx=bo<<4
*_u8(a,uint32(as))=uint8(dx)
dy=F+2
at=int32(*_i8(a,uint32(dy)))
if at==0{goto aj
}
dz=at-48
if uint32(dz)<10{bp=dz
goto am
}
if uint32(at-65)<=5{goto b8
}
bp=at-87
am:dA=bp+dx
dB=dy
goto ak
b7:bo=G-55
goto al
b8:bp=at-55
goto am
d:gI= *_i32(a,uint32(o)+8)
k=gI
goto e
b9:ej= *_i32(a,uint32(j)+4)
ek=8761207
el=int32(*_u8(a,uint32(ej)))
if el!=0{goto ca
}
eo=ek
cb:aW=eo
aX=0
l:gF=Fn37838(m,aX)
a=m.M
gG=int32(*_u8(a,uint32(aW)))
gH=Fn37838(m,gG)
a=m.M
if gF-gH!=0{k=r
goto e
}
o=26277044
goto d
bT:ed= *_i32(a,uint32(j)+4)
ee=8893149
ef=int32(*_u8(a,uint32(ed)))
if ef!=0{goto cc
}
ei=ee
cd:aU=ei
aV=0
m:gA=Fn37838(m,aV)
a=m.M
gB=int32(*_u8(a,uint32(aU)))
gC=Fn37838(m,gB)
a=m.M
if gA-gC!=0{k=r
goto e
}
o=26277032
goto d
bQ:d7= *_i32(a,uint32(j)+4)
d8=8999600
d9=int32(*_u8(a,uint32(d7)))
if d9!=0{goto ce
}
ec=d8
cf:aS=ec
aT=0
n:gv=Fn37838(m,aT)
a=m.M
gw=int32(*_u8(a,uint32(aS)))
gx=Fn37838(m,gw)
a=m.M
if gv-gx!=0{k=r
goto e
}
o=26277020
goto d
bR:d1= *_i32(a,uint32(j)+4)
d2=8967385
d3=int32(*_u8(a,uint32(d1)))
if d3!=0{goto cg
}
d6=d2
ch:aQ=d6
aR=0
o:gq=Fn37838(m,aR)
a=m.M
gr=int32(*_u8(a,uint32(aQ)))
gs=Fn37838(m,gr)
a=m.M
if gq-gs!=0{k=r
goto e
}
o=26277008
goto d
ci:dV= *_i32(a,uint32(j)+4)
dW=9136730
dX=int32(*_u8(a,uint32(dV)))
if dX!=0{goto cj
}
d0=dW
ck:aO=d0
aP=0
p:gk=Fn37838(m,aP)
a=m.M
gl=int32(*_u8(a,uint32(aO)))
gm=Fn37838(m,gl)
a=m.M
if gk-gm!=0{k=r
goto e
}
o=26276996
goto d
bP:dP= *_i32(a,uint32(j)+4)
dQ=8908005
dR=int32(*_u8(a,uint32(dP)))
if dR!=0{goto cl
}
dU=dQ
cm:aM=dU
aN=0
q:gf=Fn37838(m,aN)
a=m.M
gg=int32(*_u8(a,uint32(aM)))
gh=Fn37838(m,gg)
a=m.M
if gf-gh!=0{k=r
goto e
}
o=26276984
goto d
bS:dJ= *_i32(a,uint32(j)+4)
dK=8797796
dL=int32(*_u8(a,uint32(dJ)))
if dL!=0{goto cn
}
dO=dK
co:aK=dO
aL=0
r:ga=Fn37838(m,aL)
a=m.M
gb=int32(*_u8(a,uint32(aK)))
gc=Fn37838(m,gb)
a=m.M
if ga-gc!=0{goto b9
}
o=26276972
goto d
bO:dD= *_i32(a,uint32(j)+4)
dE=8927518
dF=int32(*_u8(a,uint32(dD)))
if dF!=0{goto cp
}
dI=dE
cq:aI=dI
aJ=0
s:f5=Fn37838(m,aJ)
a=m.M
f6=int32(*_u8(a,uint32(aI)))
f7=Fn37838(m,f6)
a=m.M
if f5-f7!=0{goto ci
}
o=26276960
goto d
cp:br=dD+1
H=dE
bs=2
I=dF
cr:bt=int32(*_u8(a,uint32(H)))
if bt==0{aI=H
aJ=I
goto s
}
if bs==0{aI=H
aJ=I
goto s
}
if I!=bt{goto cs
}
ct:bu=1
dG=H+bu
dH=int32(*_u8(a,uint32(br)))
if dH!=0{br=br+bu
H=dG
bs=bs-bu
I=dH
goto cr
}
dI=dG
goto cq
cs:f3=Fn37838(m,I)
a=m.M
f4=Fn37838(m,bt)
a=m.M
if f3!=f4{aI=H
aJ=I
goto s
}
goto ct
cn:bv=dJ+1
J=dK
bw=7
K=dL
cu:bx=int32(*_u8(a,uint32(J)))
if bx==0{aK=J
aL=K
goto r
}
if bw==0{aK=J
aL=K
goto r
}
if K!=bx{goto cv
}
cw:by=1
dM=J+by
dN=int32(*_u8(a,uint32(bv)))
if dN!=0{bv=bv+by
J=dM
bw=bw-by
K=dN
goto cu
}
dO=dM
goto co
cv:f8=Fn37838(m,K)
a=m.M
f9=Fn37838(m,bx)
a=m.M
if f8!=f9{aK=J
aL=K
goto r
}
goto cw
cl:bz=dP+1
L=dQ
bA=3
N=dR
cx:bB=int32(*_u8(a,uint32(L)))
if bB==0{aM=L
aN=N
goto q
}
if bA==0{aM=L
aN=N
goto q
}
if N!=bB{goto cy
}
cz:bC=1
dS=L+bC
dT=int32(*_u8(a,uint32(bz)))
if dT!=0{bz=bz+bC
L=dS
bA=bA-bC
N=dT
goto cx
}
dU=dS
goto cm
cy:gd=Fn37838(m,N)
a=m.M
ge=Fn37838(m,bB)
a=m.M
if gd!=ge{aM=L
aN=N
goto q
}
goto cz
cj:bD=dV+1
O=dW
bE=2
P=dX
cA:bF=int32(*_u8(a,uint32(O)))
if bF==0{aO=O
aP=P
goto p
}
if bE==0{aO=O
aP=P
goto p
}
if P!=bF{goto cB
}
cC:bG=1
dY=O+bG
dZ=int32(*_u8(a,uint32(bD)))
if dZ!=0{bD=bD+bG
O=dY
bE=bE-bG
P=dZ
goto cA
}
d0=dY
goto ck
cB:gi=Fn37838(m,P)
a=m.M
gj=Fn37838(m,bF)
a=m.M
if gi!=gj{aO=O
aP=P
goto p
}
goto cC
cg:bH=d1+1
Q=d2
bI=6
R=d3
cD:bJ=int32(*_u8(a,uint32(Q)))
if bJ==0{aQ=Q
aR=R
goto o
}
if bI==0{aQ=Q
aR=R
goto o
}
if R!=bJ{goto cE
}
cF:bK=1
d4=Q+bK
d5=int32(*_u8(a,uint32(bH)))
if d5!=0{bH=bH+bK
Q=d4
bI=bI-bK
R=d5
goto cD
}
d6=d4
goto ch
cE:gn=Fn37838(m,R)
a=m.M
gp=Fn37838(m,bJ)
a=m.M
if gn!=gp{aQ=Q
aR=R
goto o
}
goto cF
ce:bL=d7+1
S=d8
bM=5
T=d9
cG:bN=int32(*_u8(a,uint32(S)))
if bN==0{aS=S
aT=T
goto n
}
if bM==0{aS=S
aT=T
goto n
}
if T!=bN{goto cH
}
cI:bO=1
ea=S+bO
eb=int32(*_u8(a,uint32(bL)))
if eb!=0{bL=bL+bO
S=ea
bM=bM-bO
T=eb
goto cG
}
ec=ea
goto cf
cH:gt=Fn37838(m,T)
a=m.M
gu=Fn37838(m,bN)
a=m.M
if gt!=gu{aS=S
aT=T
goto n
}
goto cI
cc:bP=ed+1
U=ee
bQ=10
V=ef
cJ:bR=int32(*_u8(a,uint32(U)))
if bR==0{aU=U
aV=V
goto m
}
if bQ==0{aU=U
aV=V
goto m
}
if V!=bR{goto cK
}
cL:bS=1
eg=U+bS
eh=int32(*_u8(a,uint32(bP)))
if eh!=0{bP=bP+bS
U=eg
bQ=bQ-bS
V=eh
goto cJ
}
ei=eg
goto cd
cK:gy=Fn37838(m,V)
a=m.M
gz=Fn37838(m,bR)
a=m.M
if gy!=gz{aU=U
aV=V
goto m
}
goto cL
ca:bT=ej+1
W=ek
bU=7
X=el
cM:bV=int32(*_u8(a,uint32(W)))
if bV==0{aW=W
aX=X
goto l
}
if bU==0{aW=W
aX=X
goto l
}
if X!=bV{goto cN
}
cO:bW=1
em=W+bW
en=int32(*_u8(a,uint32(bT)))
if en!=0{bT=bT+bW
W=em
bU=bU-bW
X=en
goto cM
}
eo=em
goto cb
cN:gD=Fn37838(m,X)
a=m.M
gE=Fn37838(m,bV)
a=m.M
if gD!=gE{aW=W
aX=X
goto l
}
goto cO
bY:aY=eq
goto bZ
b0:gM=0
*_u8(a,uint32(aY))=uint8(gM)
aZ=aY+1
goto b1
ag:if aZ==0{goto c
}
eA=63
eB=Fn37989(m,aZ,eA)
a=m.M
gU=int32(*_u8(a,uint32(eB)))
if gU==eA{goto cP
}
eC=0
cQ:if eC!=0{goto cR
}
b1=Fn36004(m,aZ,9510910)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*_i32(a,uint32(c)+32)=b1
if b1!=0{goto cS
}
Fn36083(m,b,0)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
goto t
cT:b0=au
goto ai
an:goto cT
ao: *_u8(a,uint32(au))=uint8(ew)
ey=1
Y=ex+ey
au=au+ey
goto b2
b3:if bX!=0{ew=bX
ex=Y
goto ao
}
goto an
ah:es=int32(*_u8(a,uint32(Y)+2))
if uint32((es-48)&255)<10{goto cU
}
switch es&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:b0=g
goto ai
}
cU:if uint32(Z&255)<58{bY=er
goto ap
}
if uint32((Z-65)&255)<=5{goto cV
}
bY=Z-87
ap:et=bY<<4
*_u8(a,uint32(au))=uint8(et)
eu=Y+2
av=int32(*_i8(a,uint32(eu)))
if av==0{goto an
}
ev=av-48
if uint32(ev)<10{bZ=ev
goto aq
}
if uint32(av-65)<=5{goto cW
}
bZ=av-87
aq:ew=bZ+et
ex=eu
goto ao
cV:bY=Z-55
goto ap
cW:bZ=av-55
goto aq
b4:Fn36083(m,b,0)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
Fn35987(m,c)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
d=9
goto b
cP:eC=eB
goto cQ
cR:Fn36083(m,b,0)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto j
cX:Fn36083(m,b,0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
goto t
cS:eD= *_i32(a,uint32(b1))
if eD==0{goto cX
}
aw=eD
b2=0
cY:aa=aw
ax=aw
cZ:b3=int32(*_u8(a,uint32(aa)))
if b3!=37{goto c0
}
ab=int32(*_u8(a,uint32(aa)+1))
eE=ab-48
if uint32(eE&255)<10{goto ar
}
switch ab&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto ar
default:b6=aw
}
as:gX=0
*_u8(a,uint32(b6))=uint8(gX)
gY= *_i32(a,uint32(c)+32)
eM=gY+b2
gZ= *_i32(a,uint32(eM))
g0=int32(*_u8(a,uint32(gZ)))
if g0==33{goto c1
}
c2:eN=4
eO= *_i32(a,uint32(eM+eN))
if eO!=0{aw=eO
b2=b2+eN
goto cY
}
*_i32(a,uint32(l1))=c
eP=0
Fn36083(m,b,eP)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
d=eP
goto b
c3:b6=ax
goto as
at:goto c3
au: *_u8(a,uint32(ax))=uint8(eJ)
eL=1
aa=eK+eL
ax=ax+eL
goto cZ
c0:if b3!=0{eJ=b3
eK=aa
goto au
}
goto at
ar:eF=int32(*_u8(a,uint32(aa)+2))
if uint32((eF-48)&255)<10{goto c4
}
switch eF&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:b6=aw
goto as
}
c4:if uint32(ab&255)<58{b4=eE
goto av
}
if uint32((ab-65)&255)<=5{goto c5
}
b4=ab-87
av:eG=b4<<4
*_u8(a,uint32(ax))=uint8(eG)
eH=aa+2
ay=int32(*_i8(a,uint32(eH)))
if ay==0{goto at
}
eI=ay-48
if uint32(eI)<10{b5=eI
goto aw
}
if uint32(ay-65)<=5{goto c6
}
b5=ay-87
aw:eJ=b5+eG
eK=eH
goto au
c5:b4=ab-55
goto av
c6:b5=ay-55
goto aw
c1:g1= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=g1+1
goto c2
}
func Fn36877(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32){a:=m.M
var bx,b,by,be,bz,bf,bA,bg,bh,l,bB,bi,n,o,k,p int32
var q,r,bj,bk,bl,bm,s,t,u,bC,v,w,c,bD,x,y int32
var bE,z,A,bF,B,C,D,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,E,F,G,bW,H,I,d,bX,J int32
var K,bY,L,N,bZ,O,P,Q,b0,b1,b2,b3,b4,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce,cf,R,S,T,cg,U,V,e,ch int32
var W,X,ci,Y,Z,cj,aa,ab,ac,ck,cl,cm,cn,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,cy,cz,ad,ae,af,cA,ag,ah,f int32
var cB,ai,aj,cC,ak,al,cD,am,an,ao,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,ap,aq,ar,cU,as,at int32
var g,cV,au,av,cW,aw,ax,cX,ay,az,aA,cY,cZ,c0,c1,c2 int32
var c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,aB,aC,aD,de,aE int32
var aF,h,df,aG,aH,dg,aI,aJ,dh,aK,aL,aM,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,aN,aO,aP,dy int32
var aQ,aR,i,dz,aS,aT,dA,aU,aV,dB,aW,aX,aY,dC,dD,dE int32
var dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,aZ,a0,dS int32
var a1,a2,j,dT,a3,a4,dU,a5,a6,dV,a7,a8,a9,dW,dX,dY int32
var dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ba,ed int32
var bb,ee,bc,ef,bd,eg,bn,eh,bo,ei,bp,ej,bq,br,ek,el int32
var em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB int32
var eC,eD,bs,eE,eF,eG,bt,eH,eI,eJ,bu,eK,eL,eM,bv,eN int32
var eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3 int32
var e4,e5 int32
var bw,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk int64
var fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA int64
var fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ int64
var fR,fS,fT int64
bx=m.G0
b=bx-288
m.G0=b
by= *_i32(a,uint32(l4+44))
bw=29
be=by^base.I32_wrap_i64(int64(uint64(l3)>>(uint(bw)%64)))
bz= *_i32(a,uint32(l4+36))
bf=bz^base.I32_wrap_i64(int64(uint64(l2)>>(uint(bw)%64)))
bA= *_i32(a,uint32(l4+40))
bg=3
bh=bA^base.I32_wrap_i64(l3)<<(uint(bg)%32)
l=l4+32
bB= *_i32(a,uint32(l))
bi=bB^base.I32_wrap_i64(l2)<<(uint(bg)%32)
n=l4+16
o=l4+48
k=l4- -64
p=l4+80
q=l4+96
r=l4+112
bj=l4+68
bk=l4+72
bl=l4+76
bm=7
for{e6= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+280)=e6
e7= *_i64(a,uint32(r))
*_i64(a,uint32(b)+272)=e7
e8= *_i64(a,uint32(q))
*_i64(a,uint32(b)+240)=e8
e9= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+248)=e9
fa= *_i64(a,uint32(r))
*_i64(a,uint32(b)+224)=fa
fb= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+232)=fb
s=b+256
t=b+240
u=b+224
bC= *_i32(a,uint32(u))
v= *_i32(a,uint32(t)+12)
w=22
c=1020
bD= *_i32(a,uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[166]))
x= *_i32(a,uint32(t)+8)
y=14
bE= *_i32(a,uint32(int32(uint32(x)>>(uint(y)%32))&c)+uint32(_consts[167]))
z= *_i32(a,uint32(t)+4)
A=6
bF= *_i32(a,uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[168]))
B= *_i32(a,uint32(t))
C=255
D=2
bG= *_i32(a,uint32(B&C<<(uint(D)%32))+uint32(_consts[169]))
*_i32(a,uint32(s))=bC^(bD^(bE^(bF^bG)))
bH= *_i32(a,uint32(u)+4)
bI= *_i32(a,uint32(int32(uint32(B)>>(uint(w)%32))&c)+uint32(_consts[166]))
bJ= *_i32(a,uint32(int32(uint32(v)>>(uint(y)%32))&c)+uint32(_consts[167]))
bK= *_i32(a,uint32(int32(uint32(x)>>(uint(A)%32))&c)+uint32(_consts[168]))
bL= *_i32(a,uint32(z&C<<(uint(D)%32))+uint32(_consts[169]))
*_i32(a,uint32(s)+4)=bH^(bI^(bJ^(bK^bL)))
bM= *_i32(a,uint32(u)+8)
bN= *_i32(a,uint32(int32(uint32(z)>>(uint(w)%32))&c)+uint32(_consts[166]))
bO= *_i32(a,uint32(int32(uint32(B)>>(uint(y)%32))&c)+uint32(_consts[167]))
bP= *_i32(a,uint32(int32(uint32(v)>>(uint(A)%32))&c)+uint32(_consts[168]))
bQ= *_i32(a,uint32(x&C<<(uint(D)%32))+uint32(_consts[169]))
*_i32(a,uint32(s)+8)=bM^(bN^(bO^(bP^bQ)))
bR= *_i32(a,uint32(u)+12)
bS= *_i32(a,uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[166]))
bT= *_i32(a,uint32(int32(uint32(z)>>(uint(y)%32))&c)+uint32(_consts[167]))
bU= *_i32(a,uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[168]))
bV= *_i32(a,uint32(v&C<<(uint(D)%32))+uint32(_consts[169]))
*_i32(a,uint32(s)+12)=bR^(bS^(bT^(bU^bV)))
fc= *_i64(a,uint32(b)+264)
*_i64(a,uint32(r)+8)=fc
fd= *_i64(a,uint32(b)+256)
*_i64(a,uint32(r))=fd
fe= *_i64(a,uint32(p))
*_i64(a,uint32(b)+208)=fe
ff= *_i64(a,uint32(p)+8)
*_i64(a,uint32(b)+216)=ff
fg= *_i64(a,uint32(q))
*_i64(a,uint32(b)+192)=fg
fh= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+200)=fh
E=b+256
F=b+208
G=b+192
bW= *_i32(a,uint32(G))
H= *_i32(a,uint32(F)+12)
I=22
d=1020
bX= *_i32(a,uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[166]))
J= *_i32(a,uint32(F)+8)
K=14
bY= *_i32(a,uint32(int32(uint32(J)>>(uint(K)%32))&d)+uint32(_consts[167]))
L= *_i32(a,uint32(F)+4)
N=6
bZ= *_i32(a,uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[168]))
O= *_i32(a,uint32(F))
P=255
Q=2
b0= *_i32(a,uint32(O&P<<(uint(Q)%32))+uint32(_consts[169]))
*_i32(a,uint32(E))=bW^(bX^(bY^(bZ^b0)))
b1= *_i32(a,uint32(G)+4)
b2= *_i32(a,uint32(int32(uint32(O)>>(uint(I)%32))&d)+uint32(_consts[166]))
b3= *_i32(a,uint32(int32(uint32(H)>>(uint(K)%32))&d)+uint32(_consts[167]))
b4= *_i32(a,uint32(int32(uint32(J)>>(uint(N)%32))&d)+uint32(_consts[168]))
b5= *_i32(a,uint32(L&P<<(uint(Q)%32))+uint32(_consts[169]))
*_i32(a,uint32(E)+4)=b1^(b2^(b3^(b4^b5)))
b6= *_i32(a,uint32(G)+8)
b7= *_i32(a,uint32(int32(uint32(L)>>(uint(I)%32))&d)+uint32(_consts[166]))
b8= *_i32(a,uint32(int32(uint32(O)>>(uint(K)%32))&d)+uint32(_consts[167]))
b9= *_i32(a,uint32(int32(uint32(H)>>(uint(N)%32))&d)+uint32(_consts[168]))
ca= *_i32(a,uint32(J&P<<(uint(Q)%32))+uint32(_consts[169]))
*_i32(a,uint32(E)+8)=b6^(b7^(b8^(b9^ca)))
cb= *_i32(a,uint32(G)+12)
cc= *_i32(a,uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[166]))
cd= *_i32(a,uint32(int32(uint32(L)>>(uint(K)%32))&d)+uint32(_consts[167]))
ce= *_i32(a,uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[168]))
cf= *_i32(a,uint32(H&P<<(uint(Q)%32))+uint32(_consts[169]))
*_i32(a,uint32(E)+12)=cb^(cc^(cd^(ce^cf)))
fi= *_i64(a,uint32(b)+264)
*_i64(a,uint32(q)+8)=fi
fj= *_i64(a,uint32(b)+256)
*_i64(a,uint32(q))=fj
fk= *_i64(a,uint32(k))
*_i64(a,uint32(b)+176)=fk
fl= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+184)=fl
fm= *_i64(a,uint32(p))
*_i64(a,uint32(b)+160)=fm
fn= *_i64(a,uint32(p)+8)
*_i64(a,uint32(b)+168)=fn
R=b+256
S=b+176
T=b+160
cg= *_i32(a,uint32(T))
U= *_i32(a,uint32(S)+12)
V=22
e=1020
ch= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[166]))
W= *_i32(a,uint32(S)+8)
X=14
ci= *_i32(a,uint32(int32(uint32(W)>>(uint(X)%32))&e)+uint32(_consts[167]))
Y= *_i32(a,uint32(S)+4)
Z=6
cj= *_i32(a,uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[168]))
aa= *_i32(a,uint32(S))
ab=255
ac=2
ck= *_i32(a,uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[169]))
*_i32(a,uint32(R))=cg^(ch^(ci^(cj^ck)))
cl= *_i32(a,uint32(T)+4)
cm= *_i32(a,uint32(int32(uint32(aa)>>(uint(V)%32))&e)+uint32(_consts[166]))
cn= *_i32(a,uint32(int32(uint32(U)>>(uint(X)%32))&e)+uint32(_consts[167]))
co= *_i32(a,uint32(int32(uint32(W)>>(uint(Z)%32))&e)+uint32(_consts[168]))
cp= *_i32(a,uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[169]))
*_i32(a,uint32(R)+4)=cl^(cm^(cn^(co^cp)))
cq= *_i32(a,uint32(T)+8)
cr= *_i32(a,uint32(int32(uint32(Y)>>(uint(V)%32))&e)+uint32(_consts[166]))
cs= *_i32(a,uint32(int32(uint32(aa)>>(uint(X)%32))&e)+uint32(_consts[167]))
ct= *_i32(a,uint32(int32(uint32(U)>>(uint(Z)%32))&e)+uint32(_consts[168]))
cu= *_i32(a,uint32(W&ab<<(uint(ac)%32))+uint32(_consts[169]))
*_i32(a,uint32(R)+8)=cq^(cr^(cs^(ct^cu)))
cv= *_i32(a,uint32(T)+12)
cw= *_i32(a,uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[166]))
cx= *_i32(a,uint32(int32(uint32(Y)>>(uint(X)%32))&e)+uint32(_consts[167]))
cy= *_i32(a,uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[168]))
cz= *_i32(a,uint32(U&ab<<(uint(ac)%32))+uint32(_consts[169]))
*_i32(a,uint32(R)+12)=cv^(cw^(cx^(cy^cz)))
fo= *_i64(a,uint32(b)+264)
*_i64(a,uint32(p)+8)=fo
fp= *_i64(a,uint32(b)+256)
*_i64(a,uint32(p))=fp
fq= *_i64(a,uint32(o))
*_i64(a,uint32(b)+144)=fq
fr= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+152)=fr
fs= *_i64(a,uint32(k))
*_i64(a,uint32(b)+128)=fs
ft= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+136)=ft
ad=b+256
ae=b+144
af=b+128
cA= *_i32(a,uint32(af))
ag= *_i32(a,uint32(ae)+12)
ah=22
f=1020
cB= *_i32(a,uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[166]))
ai= *_i32(a,uint32(ae)+8)
aj=14
cC= *_i32(a,uint32(int32(uint32(ai)>>(uint(aj)%32))&f)+uint32(_consts[167]))
ak= *_i32(a,uint32(ae)+4)
al=6
cD= *_i32(a,uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[168]))
am= *_i32(a,uint32(ae))
an=255
ao=2
cE= *_i32(a,uint32(am&an<<(uint(ao)%32))+uint32(_consts[169]))
*_i32(a,uint32(ad))=cA^(cB^(cC^(cD^cE)))
cF= *_i32(a,uint32(af)+4)
cG= *_i32(a,uint32(int32(uint32(am)>>(uint(ah)%32))&f)+uint32(_consts[166]))
cH= *_i32(a,uint32(int32(uint32(ag)>>(uint(aj)%32))&f)+uint32(_consts[167]))
cI= *_i32(a,uint32(int32(uint32(ai)>>(uint(al)%32))&f)+uint32(_consts[168]))
cJ= *_i32(a,uint32(ak&an<<(uint(ao)%32))+uint32(_consts[169]))
*_i32(a,uint32(ad)+4)=cF^(cG^(cH^(cI^cJ)))
cK= *_i32(a,uint32(af)+8)
cL= *_i32(a,uint32(int32(uint32(ak)>>(uint(ah)%32))&f)+uint32(_consts[166]))
cM= *_i32(a,uint32(int32(uint32(am)>>(uint(aj)%32))&f)+uint32(_consts[167]))
cN= *_i32(a,uint32(int32(uint32(ag)>>(uint(al)%32))&f)+uint32(_consts[168]))
cO= *_i32(a,uint32(ai&an<<(uint(ao)%32))+uint32(_consts[169]))
*_i32(a,uint32(ad)+8)=cK^(cL^(cM^(cN^cO)))
cP= *_i32(a,uint32(af)+12)
cQ= *_i32(a,uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[166]))
cR= *_i32(a,uint32(int32(uint32(ak)>>(uint(aj)%32))&f)+uint32(_consts[167]))
cS= *_i32(a,uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[168]))
cT= *_i32(a,uint32(ag&an<<(uint(ao)%32))+uint32(_consts[169]))
*_i32(a,uint32(ad)+12)=cP^(cQ^(cR^(cS^cT)))
fu= *_i64(a,uint32(b)+264)
*_i64(a,uint32(k)+8)=fu
fv= *_i64(a,uint32(b)+256)
*_i64(a,uint32(k))=fv
fw= *_i64(a,uint32(l))
*_i64(a,uint32(b)+112)=fw
fx= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+120)=fx
fy= *_i64(a,uint32(o))
*_i64(a,uint32(b)+96)=fy
fz= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+104)=fz
ap=b+256
aq=b+112
ar=b+96
cU= *_i32(a,uint32(ar))
as= *_i32(a,uint32(aq)+12)
at=22
g=1020
cV= *_i32(a,uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[166]))
au= *_i32(a,uint32(aq)+8)
av=14
cW= *_i32(a,uint32(int32(uint32(au)>>(uint(av)%32))&g)+uint32(_consts[167]))
aw= *_i32(a,uint32(aq)+4)
ax=6
cX= *_i32(a,uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[168]))
ay= *_i32(a,uint32(aq))
az=255
aA=2
cY= *_i32(a,uint32(ay&az<<(uint(aA)%32))+uint32(_consts[169]))
*_i32(a,uint32(ap))=cU^(cV^(cW^(cX^cY)))
cZ= *_i32(a,uint32(ar)+4)
c0= *_i32(a,uint32(int32(uint32(ay)>>(uint(at)%32))&g)+uint32(_consts[166]))
c1= *_i32(a,uint32(int32(uint32(as)>>(uint(av)%32))&g)+uint32(_consts[167]))
c2= *_i32(a,uint32(int32(uint32(au)>>(uint(ax)%32))&g)+uint32(_consts[168]))
c3= *_i32(a,uint32(aw&az<<(uint(aA)%32))+uint32(_consts[169]))
*_i32(a,uint32(ap)+4)=cZ^(c0^(c1^(c2^c3)))
c4= *_i32(a,uint32(ar)+8)
c5= *_i32(a,uint32(int32(uint32(aw)>>(uint(at)%32))&g)+uint32(_consts[166]))
c6= *_i32(a,uint32(int32(uint32(ay)>>(uint(av)%32))&g)+uint32(_consts[167]))
c7= *_i32(a,uint32(int32(uint32(as)>>(uint(ax)%32))&g)+uint32(_consts[168]))
c8= *_i32(a,uint32(au&az<<(uint(aA)%32))+uint32(_consts[169]))
*_i32(a,uint32(ap)+8)=c4^(c5^(c6^(c7^c8)))
c9= *_i32(a,uint32(ar)+12)
da= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[166]))
db= *_i32(a,uint32(int32(uint32(aw)>>(uint(av)%32))&g)+uint32(_consts[167]))
dc= *_i32(a,uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[168]))
dd= *_i32(a,uint32(as&az<<(uint(aA)%32))+uint32(_consts[169]))
*_i32(a,uint32(ap)+12)=c9^(da^(db^(dc^dd)))
fA= *_i64(a,uint32(b)+264)
*_i64(a,uint32(o)+8)=fA
fB= *_i64(a,uint32(b)+256)
*_i64(a,uint32(o))=fB
fC= *_i64(a,uint32(n))
*_i64(a,uint32(b)+80)=fC
fD= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+88)=fD
fE= *_i64(a,uint32(l))
*_i64(a,uint32(b)+64)=fE
fF= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+72)=fF
aB=b+256
aC=b+80
aD=b- -64
de= *_i32(a,uint32(aD))
aE= *_i32(a,uint32(aC)+12)
aF=22
h=1020
df= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[166]))
aG= *_i32(a,uint32(aC)+8)
aH=14
dg= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[167]))
aI= *_i32(a,uint32(aC)+4)
aJ=6
dh= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[168]))
aK= *_i32(a,uint32(aC))
aL=255
aM=2
di= *_i32(a,uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[169]))
*_i32(a,uint32(aB))=de^(df^(dg^(dh^di)))
dj= *_i32(a,uint32(aD)+4)
dk= *_i32(a,uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[166]))
dl= *_i32(a,uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[167]))
dm= *_i32(a,uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[168]))
dn= *_i32(a,uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[169]))
*_i32(a,uint32(aB)+4)=dj^(dk^(dl^(dm^dn)))
do= *_i32(a,uint32(aD)+8)
dp= *_i32(a,uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[166]))
dq= *_i32(a,uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[167]))
dr= *_i32(a,uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[168]))
ds= *_i32(a,uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[169]))
*_i32(a,uint32(aB)+8)=do^(dp^(dq^(dr^ds)))
dt= *_i32(a,uint32(aD)+12)
du= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[166]))
dv= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[167]))
dw= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[168]))
dx= *_i32(a,uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[169]))
*_i32(a,uint32(aB)+12)=dt^(du^(dv^(dw^dx)))
fG= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l)+8)=fG
fH= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l))=fH
fI= *_i64(a,uint32(l4))
*_i64(a,uint32(b)+48)=fI
fJ= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+56)=fJ
fK= *_i64(a,uint32(n))
*_i64(a,uint32(b)+32)=fK
fL= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+40)=fL
aN=b+256
aO=b+48
aP=b+32
dy= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(aO)+12)
aR=22
i=1020
dz= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aR)%32))&i)+uint32(_consts[166]))
aS= *_i32(a,uint32(aO)+8)
aT=14
dA= *_i32(a,uint32(int32(uint32(aS)>>(uint(aT)%32))&i)+uint32(_consts[167]))
aU= *_i32(a,uint32(aO)+4)
aV=6
dB= *_i32(a,uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[168]))
aW= *_i32(a,uint32(aO))
aX=255
aY=2
dC= *_i32(a,uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[169]))
*_i32(a,uint32(aN))=dy^(dz^(dA^(dB^dC)))
dD= *_i32(a,uint32(aP)+4)
dE= *_i32(a,uint32(int32(uint32(aW)>>(uint(aR)%32))&i)+uint32(_consts[166]))
dF= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aT)%32))&i)+uint32(_consts[167]))
dG= *_i32(a,uint32(int32(uint32(aS)>>(uint(aV)%32))&i)+uint32(_consts[168]))
dH= *_i32(a,uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[169]))
*_i32(a,uint32(aN)+4)=dD^(dE^(dF^(dG^dH)))
dI= *_i32(a,uint32(aP)+8)
dJ= *_i32(a,uint32(int32(uint32(aU)>>(uint(aR)%32))&i)+uint32(_consts[166]))
dK= *_i32(a,uint32(int32(uint32(aW)>>(uint(aT)%32))&i)+uint32(_consts[167]))
dL= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aV)%32))&i)+uint32(_consts[168]))
dM= *_i32(a,uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[169]))
*_i32(a,uint32(aN)+8)=dI^(dJ^(dK^(dL^dM)))
dN= *_i32(a,uint32(aP)+12)
dO= *_i32(a,uint32(int32(uint32(aS)>>(uint(aR)%32))&i)+uint32(_consts[166]))
dP= *_i32(a,uint32(int32(uint32(aU)>>(uint(aT)%32))&i)+uint32(_consts[167]))
dQ= *_i32(a,uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[168]))
dR= *_i32(a,uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[169]))
*_i32(a,uint32(aN)+12)=dN^(dO^(dP^(dQ^dR)))
fM= *_i64(a,uint32(b)+264)
*_i64(a,uint32(n)+8)=fM
fN= *_i64(a,uint32(b)+256)
*_i64(a,uint32(n))=fN
fO= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=fO
fP= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=fP
fQ= *_i64(a,uint32(l4))
*_i64(a,uint32(b))=fQ
fR= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+8)=fR
aZ=b+256
a0=b+16
dS= *_i32(a,uint32(b))
a1= *_i32(a,uint32(a0)+12)
a2=22
j=1020
dT= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&j)+uint32(_consts[166]))
a3= *_i32(a,uint32(a0)+8)
a4=14
dU= *_i32(a,uint32(int32(uint32(a3)>>(uint(a4)%32))&j)+uint32(_consts[167]))
a5= *_i32(a,uint32(a0)+4)
a6=6
dV= *_i32(a,uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[168]))
a7= *_i32(a,uint32(a0))
a8=255
a9=2
dW= *_i32(a,uint32(a7&a8<<(uint(a9)%32))+uint32(_consts[169]))
*_i32(a,uint32(aZ))=dS^(dT^(dU^(dV^dW)))
dX= *_i32(a,uint32(b)+4)
dY= *_i32(a,uint32(int32(uint32(a7)>>(uint(a2)%32))&j)+uint32(_consts[166]))
dZ= *_i32(a,uint32(int32(uint32(a1)>>(uint(a4)%32))&j)+uint32(_consts[167]))
d0= *_i32(a,uint32(int32(uint32(a3)>>(uint(a6)%32))&j)+uint32(_consts[168]))
d1= *_i32(a,uint32(a5&a8<<(uint(a9)%32))+uint32(_consts[169]))
*_i32(a,uint32(aZ)+4)=dX^(dY^(dZ^(d0^d1)))
d2= *_i32(a,uint32(b)+8)
d3= *_i32(a,uint32(int32(uint32(a5)>>(uint(a2)%32))&j)+uint32(_consts[166]))
d4= *_i32(a,uint32(int32(uint32(a7)>>(uint(a4)%32))&j)+uint32(_consts[167]))
d5= *_i32(a,uint32(int32(uint32(a1)>>(uint(a6)%32))&j)+uint32(_consts[168]))
d6= *_i32(a,uint32(a3&a8<<(uint(a9)%32))+uint32(_consts[169]))
*_i32(a,uint32(aZ)+8)=d2^(d3^(d4^(d5^d6)))
d7= *_i32(a,uint32(b)+12)
d8= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&j)+uint32(_consts[166]))
d9= *_i32(a,uint32(int32(uint32(a5)>>(uint(a4)%32))&j)+uint32(_consts[167]))
ea= *_i32(a,uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[168]))
eb= *_i32(a,uint32(a1&a8<<(uint(a9)%32))+uint32(_consts[169]))
*_i32(a,uint32(aZ)+12)=d7^(d8^(d9^(ea^eb)))
fS= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l4)+8)=fS
fT= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l4))=fT
ec= *_i32(a,uint32(l4)+12)
ba=ec^be
*_i32(a,uint32(l4)+12)=ba
ed= *_i32(a,uint32(l4)+8)
bb=ed^bh
*_i32(a,uint32(l4)+8)=bb
ee= *_i32(a,uint32(l4)+4)
bc=ee^bf
*_i32(a,uint32(l4)+4)=bc
ef= *_i32(a,uint32(l4))
bd=ef^bi
*_i32(a,uint32(l4))=bd
eg= *_i32(a,uint32(k))
bn=eg^bi
*_i32(a,uint32(k))=bn
eh= *_i32(a,uint32(bj))
bo=eh^bf
*_i32(a,uint32(bj))=bo
ei= *_i32(a,uint32(bk))
bp=ei^bh
*_i32(a,uint32(bk))=bp
ej= *_i32(a,uint32(bl))
bq=ej^be
*_i32(a,uint32(bl))=bq
br=bm-1
if br!=0{bm=br
continue
}
break
break
}
switch l1-16{case 0:ek= *_i32(a,uint32(l4+16))
el= *_i32(a,uint32(l4+48))
em= *_i32(a,uint32(l4+32))
en= *_i32(a,uint32(l4+96))
eo= *_i32(a,uint32(l4+80))
ep= *_i32(a,uint32(l4+20))
eq= *_i32(a,uint32(l4+52))
er= *_i32(a,uint32(l4+36))
es= *_i32(a,uint32(l4+100))
et= *_i32(a,uint32(l4+84))
eu= *_i32(a,uint32(l4+24))
ev= *_i32(a,uint32(l4+56))
ew= *_i32(a,uint32(l4+40))
ex= *_i32(a,uint32(l4+104))
ey= *_i32(a,uint32(l4+88))
ez= *_i32(a,uint32(l4+28))
eA= *_i32(a,uint32(l4+60))
eB= *_i32(a,uint32(l4+44))
eC= *_i32(a,uint32(l4+92))
eD= *_i32(a,uint32(l4+108))
*_i32(a,uint32(l0+12))=ez^(eA^(eB^(eC^eD)))^bq^ba
*_i32(a,uint32(l0+8))=eu^(ev^(ew^(ex^ey)))^bp^bb
*_i32(a,uint32(l0+4))=ep^(eq^(er^(es^et)))^bo^bc
*_i32(a,uint32(l0))=ek^(el^(em^(en^eo)))^bn^bd
default:if l1==0{}else{base.MemoryFill(m,l0,int32(0),l1)
}
case 16:bs=16
eE= *_i32(a,uint32(l4+bs))
eF= *_i32(a,uint32(l4+48))
eG= *_i32(a,uint32(l4+32))
bt=20
eH= *_i32(a,uint32(l4+bt))
eI= *_i32(a,uint32(l4+52))
eJ= *_i32(a,uint32(l4+36))
bu=24
eK= *_i32(a,uint32(l4+bu))
eL= *_i32(a,uint32(l4+56))
eM= *_i32(a,uint32(l4+40))
bv=28
eN= *_i32(a,uint32(l4+bv))
eO= *_i32(a,uint32(l4+60))
eP= *_i32(a,uint32(l4+44))
*_i32(a,uint32(l0+12))=eN^(eO^eP)^ba
*_i32(a,uint32(l0+8))=eK^(eL^eM)^bb
*_i32(a,uint32(l0+4))=eH^(eI^eJ)^bc
*_i32(a,uint32(l0))=eE^(eF^eG)^bd
eQ= *_i32(a,uint32(l4+80))
eR= *_i32(a,uint32(l4- -64))
eS= *_i32(a,uint32(l4+112))
eT= *_i32(a,uint32(l4+96))
eU= *_i32(a,uint32(l4+84))
eV= *_i32(a,uint32(l4+68))
eW= *_i32(a,uint32(l4+116))
eX= *_i32(a,uint32(l4+100))
eY= *_i32(a,uint32(l4+88))
eZ= *_i32(a,uint32(l4+72))
e0= *_i32(a,uint32(l4+120))
e1= *_i32(a,uint32(l4+104))
e2= *_i32(a,uint32(l4+92))
e3= *_i32(a,uint32(l4+76))
e4= *_i32(a,uint32(l4+124))
e5= *_i32(a,uint32(l4+108))
*_i32(a,uint32(l0+bv))=e2^(e3^(e4^e5))
*_i32(a,uint32(l0+bu))=eY^(eZ^(e0^e1))
*_i32(a,uint32(l0+bt))=eU^(eV^(eW^eX))
*_i32(a,uint32(l0+bs))=eQ^(eR^(eS^eT))
}
m.G0=b+288
return
}
func Fn37796(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b6,g,an,P,ao,b7,ap,u,k,aq,b8,Q,ar,as,at int32
var v,b9,au,av,R,aw,ca,ax,w,l,ay,cb,S,az,aA,aB int32
var x,cc,aC,aD,T,aE,cd,aF,y,n,aG,ce,U,aH,aI,aJ int32
var z,cf,aK,aL,V,aM,cg,aN,A,o,aO,ch,W,aP,aQ,aR int32
var ci,aS,cj,aT,f,h,X,i,aU,aV,aW,aX,Y,aY,aZ,a0 int32
var Z,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var B,C,aa,D,ab,bg,bh,ck,ac,bi,bj,p,E,F,ad,bk int32
var ae,bl,bm,bn,bo,bp,j,G,bq,c,cl,br,cm,bs,cn,bt int32
var co,bu,cp,bv,cq,bw,cr,bx,cs,ct,by,bz,bA,e,bB,af int32
var bC,cu,bD,H,q,bE,cv,ag,bF,bG,bH,I,cw,bI,bJ,ah int32
var bK,cx,bL,J,r,bM,cy,ai,bN,bO,bP,K,cz,bQ,bR,aj int32
var bS,cA,bT,L,s,bU,cB,ak,bV,bW,bX,N,cC,bY,bZ,al int32
var b0,cD,b1,O,t,b2,cE,am,b3,b4,b5,cF,b int32
_,_,_,_,_,_,_,_=b8,cb,ce,ch,cv,cy,cB,cE
d=0
b6=m.G0
g=b6-16
switch l0-1{case 0:goto h
case 1:goto i
default:}
*(*int32)(unsafe.Add(a,_consts[67]))=5
return-1
a:return b
i:aS=int32(*_u8(a,uint32(l1)))
if aS==58{goto j
}
aT=l1
k:f=0
h=aT
X=aS
i= -1
l:aU=0
if base.B2i32(X&255==58)&base.B2i32(i<aU)==aU{goto m
}
Z=1
a1=0
*_u16(a,uint32(g|f&7<<(uint(Z)%32)))=uint16(a1)
a2=h+Z
a3=int32(*_u8(a,uint32(h)+1))
if a3==a1{goto n
}
if f!=7{by=a3
bz=a2
bA=f
goto d
}
o:return 0
h:an=int32(*_i8(a,uint32(l1)))
P=an-48
if 9<uint32(P){b=d
goto a
}
ao=int32(*_i8(a,uint32(l1)+1))
if 9<uint32(ao-48){goto p
}
if an==48{b=d
goto a
}
b7=int32(*_i8(a,uint32(l1)+2))
ap=48
u=b7-ap
k=10
aq=P*k+ao-ap
b8=base.B2i32(uint32(u)<uint32(k))
if uint32(u)<uint32(k){goto q
}
Q=aq
r:if 255<uint32(Q){b=d
goto a
}
if uint32(u)<uint32(k){goto s
}
ar=2
t:as=Q
at=ar
u: *_u8(a,uint32(l2))=uint8(as)
v=l1+at
b9=int32(*_u8(a,uint32(v)))
if b9!=46{b=d
goto a
}
au=v+1
av=int32(*_i8(a,uint32(au)))
R=av-48
if 9<uint32(R){b=d
goto a
}
aw=int32(*_i8(a,uint32(v)+2))
if 9<uint32(aw-48){goto v
}
if av==48{b=d
goto a
}
ca=int32(*_i8(a,uint32(v)+3))
ax=48
w=ca-ax
l=10
ay=R*l+aw-ax
cb=base.B2i32(uint32(w)<uint32(l))
if uint32(w)<uint32(l){goto w
}
S=ay
x:if 255<uint32(S){b=d
goto a
}
if uint32(w)<uint32(l){goto y
}
az=2
z:aA=S
aB=az
A: *_u8(a,uint32(l2)+1)=uint8(aA)
x=aB+au
cc=int32(*_u8(a,uint32(x)))
if cc!=46{b=d
goto a
}
aC=x+1
aD=int32(*_i8(a,uint32(aC)))
T=aD-48
if 9<uint32(T){b=d
goto a
}
aE=int32(*_i8(a,uint32(x)+2))
if 9<uint32(aE-48){goto B
}
if aD==48{b=d
goto a
}
cd=int32(*_i8(a,uint32(x)+3))
aF=48
y=cd-aF
n=10
aG=T*n+aE-aF
ce=base.B2i32(uint32(y)<uint32(n))
if uint32(y)<uint32(n){goto C
}
U=aG
D:if 255<uint32(U){b=d
goto a
}
if uint32(y)<uint32(n){goto E
}
aH=2
F:aI=U
aJ=aH
G: *_u8(a,uint32(l2)+2)=uint8(aI)
z=aJ+aC
cf=int32(*_u8(a,uint32(z)))
if cf!=46{b=d
goto a
}
aK=z+1
aL=int32(*_i8(a,uint32(aK)))
V=aL-48
if 9<uint32(V){b=d
goto a
}
aM=int32(*_i8(a,uint32(z)+2))
if uint32(aM-48)<=9{goto H
}
aQ=V
aR=1
I: *_u8(a,uint32(l2)+3)=uint8(aQ)
ci=int32(*_u8(a,uint32(aK+aR)))
return base.B2i32(ci==0)
p:as=P
at=1
goto u
q:Q=u+aq*k
goto r
s:ar=3
goto t
v:aA=R
aB=1
goto A
w:S=w+ay*l
goto x
y:az=3
goto z
B:aI=T
aJ=1
goto G
C:U=y+aG*n
goto D
E:aH=3
goto F
H:if aL==48{b=d
goto a
}
cg=int32(*_i8(a,uint32(z)+3))
aN=48
A=cg-aN
o=10
aO=V*o+aM-aN
ch=base.B2i32(uint32(A)<uint32(o))
if uint32(A)<uint32(o){goto J
}
W=aO
K:if 255<uint32(W){b=d
goto a
}
if uint32(A)<uint32(o){goto L
}
aP=2
M:aQ=W
aR=aP
goto I
J:W=A+aO*o
goto K
L:aP=3
goto M
j:cj=int32(*_u8(a,uint32(l1)+1))
if cj==58{aT=l1+1
goto k
}
return 0
N:e=0
bB=int32(*_i8(a,uint32(j)))
af=bB-48
if 9<uint32(af){b=e
goto a
}
bC=int32(*_i8(a,uint32(j)+1))
if 9<uint32(bC-48){goto O
}
if bB==48{b=e
goto a
}
cu=int32(*_i8(a,uint32(j)+2))
bD=48
H=cu-bD
q=10
bE=af*q+bC-bD
cv=base.B2i32(uint32(H)<uint32(q))
if uint32(H)<uint32(q){goto P
}
ag=bE
Q:if 255<uint32(ag){b=e
goto a
}
if uint32(H)<uint32(q){goto R
}
bF=2
S:bG=ag
bH=bF
T: *_u8(a,uint32(l2)+12)=uint8(bG)
I=j+bH
cw=int32(*_u8(a,uint32(I)))
if cw!=46{b=e
goto a
}
bI=I+1
bJ=int32(*_i8(a,uint32(bI)))
ah=bJ-48
if 9<uint32(ah){b=e
goto a
}
bK=int32(*_i8(a,uint32(I)+2))
if 9<uint32(bK-48){goto U
}
if bJ==48{b=e
goto a
}
cx=int32(*_i8(a,uint32(I)+3))
bL=48
J=cx-bL
r=10
bM=ah*r+bK-bL
cy=base.B2i32(uint32(J)<uint32(r))
if uint32(J)<uint32(r){goto V
}
ai=bM
W:if 255<uint32(ai){b=e
goto a
}
if uint32(J)<uint32(r){goto X
}
bN=2
Y:bO=ai
bP=bN
Z: *_u8(a,uint32(l2)+13)=uint8(bO)
K=bP+bI
cz=int32(*_u8(a,uint32(K)))
if cz!=46{b=e
goto a
}
bQ=K+1
bR=int32(*_i8(a,uint32(bQ)))
aj=bR-48
if 9<uint32(aj){b=e
goto a
}
bS=int32(*_i8(a,uint32(K)+2))
if 9<uint32(bS-48){goto aa
}
if bR==48{b=e
goto a
}
cA=int32(*_i8(a,uint32(K)+3))
bT=48
L=cA-bT
s=10
bU=aj*s+bS-bT
cB=base.B2i32(uint32(L)<uint32(s))
if uint32(L)<uint32(s){goto ab
}
ak=bU
ac:if 255<uint32(ak){b=e
goto a
}
if uint32(L)<uint32(s){goto ad
}
bV=2
ae:bW=ak
bX=bV
af: *_u8(a,uint32(l2)+14)=uint8(bW)
N=bX+bQ
cC=int32(*_u8(a,uint32(N)))
if cC!=46{b=e
goto a
}
bY=N+1
bZ=int32(*_i8(a,uint32(bY)))
al=bZ-48
if 9<uint32(al){b=e
goto a
}
b0=int32(*_i8(a,uint32(N)+2))
if uint32(b0-48)<=9{goto ag
}
b4=al
b5=1
ah: *_u8(a,uint32(l2)+15)=uint8(b4)
cF=int32(*_u8(a,uint32(bY+b5)))
b=base.B2i32(cF==0)
goto a
d:f=f+1
h=bz
X=by
i=bA
goto l
ai:ct=int32(*_u8(a,uint32(aa)+1))
by=ct
bz=aa+1
bA=i
goto d
b:bq=int32(*_u16(a,uint32(g)))
c=8
cl=bq<<(uint(c)%32)|int32(uint32(bq)>>(uint(c)%32))
*_u16(a,uint32(l2))=uint16(cl)
br=int32(*_u16(a,uint32(g)+2))
cm=br<<(uint(c)%32)|int32(uint32(br)>>(uint(c)%32))
*_u16(a,uint32(l2)+2)=uint16(cm)
bs=int32(*_u16(a,uint32(g)+4))
cn=bs<<(uint(c)%32)|int32(uint32(bs)>>(uint(c)%32))
*_u16(a,uint32(l2)+4)=uint16(cn)
bt=int32(*_u16(a,uint32(g)+6))
co=bt<<(uint(c)%32)|int32(uint32(bt)>>(uint(c)%32))
*_u16(a,uint32(l2)+6)=uint16(co)
bu=int32(*_u16(a,uint32(g)+8))
cp=bu<<(uint(c)%32)|int32(uint32(bu)>>(uint(c)%32))
*_u16(a,uint32(l2)+8)=uint16(cp)
bv=int32(*_u16(a,uint32(g)+10))
cq=bv<<(uint(c)%32)|int32(uint32(bv)>>(uint(c)%32))
*_u16(a,uint32(l2)+10)=uint16(cq)
bw=int32(*_u16(a,uint32(g)+12))
cr=bw<<(uint(c)%32)|int32(uint32(bw)>>(uint(c)%32))
*_u16(a,uint32(l2)+12)=uint16(cr)
bx=int32(*_u16(a,uint32(g)+14))
cs=bx<<(uint(c)%32)|int32(uint32(bx)>>(uint(c)%32))
*_u16(a,uint32(l2)+14)=uint16(cs)
if G==0{goto N
}
return 1
e:bk=1
ae=g+ad<<(uint(bk)%32)
bl=(p-ad)<<(uint(bk)%32)+2
if bl!=0{goto aj
}
ak:if 6<p{j=E
G=F
goto b
}
bm=1
bn=7-p
if bn<=bm{goto al
}
bo=bn
am:bp=bo<<1
if bp==0{j=E
G=F
goto b
}
base.MemoryFill(m,ae,int32(0),bp)
j=E
G=F
goto b
c: *_u16(a,uint32(g|f&7<<1))=uint16(B)
aa=h+C
D=int32(*_u8(a,uint32(aa)))
if D==0{goto an
}
ab=0
if f==7{b=ab
goto a
}
if D==58{goto ai
}
if D!=46{b=ab
goto a
}
if base.B2i32(i<0)&base.B2i32(uint32(f)<=5)!=0{b=ab
goto a
}
bg=1
bh=f+bg
ck=0
*_u16(a,uint32(g|bh&7<<(uint(bg)%32)))=uint16(ck)
ac=bh
f:bi=0
bj=base.B2i32(D==bi)
if i<bi{j=h
G=bj
goto b
}
p=ac
E=h
F=bj
ad=i
goto e
g:a5=4
a6=a4+Y<<(uint(a5)%32)
a7=int32(*_i8(a,uint32(h)+2))
a8=a7-48
if 10<=uint32(a8){goto ao
}
ba=a8
ap:bb=a6<<(uint(a5)%32)+ba
bc=int32(*_i8(a,uint32(h)+3))
bd=bc-48
if 10<=uint32(bd){goto aq
}
bf=bd
ar:B=bb<<4+bf
C=4
goto c
as:a4=a0-87
goto g
m:aV=base.I32_extend8_s(X)
aW=aV-48
if 10<=uint32(aW){goto at
}
Y=aW
au:aY=int32(*_i8(a,uint32(h)+1))
aZ=aY-48
if uint32(aZ)<10{a4=aZ
goto g
}
a0=aY|32
if uint32(a0-97)<=5{goto as
}
B=Y
C=1
goto c
at:aX=aV|32
if 5<uint32(aX-97){goto o
}
Y=aX-87
goto au
n:p=f
E=a2
F=Z
ad=f
goto e
av:B=bb
C=3
goto c
aw:B=a6
C=2
goto c
ao:a9=a7|32
if 5<uint32(a9-97){goto aw
}
ba=a9-87
goto ap
aq:be=bc|32
if 5<uint32(be-97){goto av
}
bf=be-87
goto ar
an:if 0<=i{ac=f
goto f
}
if f==7{ac=f
goto f
}
return 0
aj:base.MemoryCopy(m,ae-p<<1+14,ae,bl)
goto ak
al:bo=bm
goto am
O:bG=af
bH=1
goto T
P:ag=H+bE*q
goto Q
R:bF=3
goto S
U:bO=ah
bP=1
goto Z
V:ai=J+bM*r
goto W
X:bN=3
goto Y
aa:bW=aj
bX=1
goto af
ab:ak=L+bU*s
goto ac
ad:bV=3
goto ae
ag:if bZ==48{b=e
goto a
}
cD=int32(*_i8(a,uint32(N)+3))
b1=48
O=cD-b1
t=10
b2=al*t+b0-b1
cE=base.B2i32(uint32(O)<uint32(t))
if uint32(O)<uint32(t){goto ax
}
am=b2
ay:if 255<uint32(am){b=e
goto a
}
if uint32(O)<uint32(t){goto az
}
b3=2
aA:b4=am
b5=b3
goto ah
ax:am=O+b2*t
goto ay
az:b3=3
goto aA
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
