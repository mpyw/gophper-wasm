//go:build !arm64 && !amd64

package p146
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p145"
"math"
"unsafe"
)
func Fn284(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var al,c,d,i,am,a1,E,a2,an,a3,a4,ao,F,a5,ap,a6 int32
var a7,G,aq,ar,as,a8,at,H,I,au,av,aw,a9,o,ax,J int32
var ay,az,aA,ba,y,aB,K,aC,aD,bb,j,p,q,bc,bd,z int32
var A,aE,aF,be,bf,L,bg,bh,N,bi,aG,bj,f,bk,bl,O int32
var bm,bn,bo,b,k,aH,r,bp,bq,br,bs,P,Q,R,S,bt int32
var T,s,aI,bu,bv,bw,bx,by,bz,bA,bB,bC,aJ,g,bD,bE int32
var bF,bG,aK,aL,aM,bH,bI,U,V,W,X,bJ int32
var e,Y,bK,aN,aO,Z,bL,aP,t,aa,bM,aQ,B,ab,bN,aR float64
var u,v,l,bO,ac,bP,ad,bQ,bR,ae,af,ag,bS,bT,C,D float64
var ah,ai,aS,bU,w,aT,n float64
var aj,bV,bW,bX,h,aU,bY,aV,aW,ak,bZ,aX,b0,x,b1,aY int64
var b2,aZ,a0 int64
_=bt
al=0
e=float64(0)
aj=0
c=m.G0
d=c+ -64
m.G0=d
*_i64(a,uint32(d)+8)=1
i= *_i32(a,uint32(l0)+28)
if uint32(i-7)<=4294967289{goto l
}
E=l0+48
a2=int32(*_u8(a,uint32(l0)+56))
if a2==4{goto m
}
an=1
a3=Fn11526(m,E,c+-48,an)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{aE=E
aF=an
goto h
}
n:ao=1
if i==ao{goto i
}
F=l0- -64
a5=int32(*_u8(a,uint32(l0)+72))
if a5==4{goto o
}
ap=2
a6=Fn11526(m,F,c+-56,ap)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{aE=F
aF=ap
goto h
}
p:if uint32(i)<3{goto i
}
G=l0+80
aq=int32(*_u8(a,uint32(l0)+88))
if aq!=5{goto q
}
bK= *_f64(a,uint32(G))
aN=bK
r:aO=aN
at=0
s:if i==3{goto t
}
I=l0+96
au=int32(*_u8(a,uint32(l0)+104))
if au!=5{goto u
}
bL= *_f64(a,uint32(I))
aP=bL
v:t=aP
o=0
w:if uint32(i)<5{goto x
}
J=l0+112
ay=int32(*_u8(a,uint32(l0)+120))
if ay!=5{goto y
}
bM= *_f64(a,uint32(J))
aQ=bM
z:B=aQ
y=0
A:aB=1
if i!=6{j=aB
u=t
v=B
l=e
p=y
q=o
goto d
}
K=l0+128
aC=int32(*_u8(a,uint32(l0)+136))
if aC!=5{goto B
}
bN= *_f64(a,uint32(K))
aR=bN
C:j=0
u=t
v=B
l=aR
p=y
q=o
d:if at!=0{goto D
}
ac=aO
E:if q!=0{goto F
}
ad=u
G:if p==0{C=ac
N=j
D=ad
ah=v
ai=l
goto j
}
ae=ac
L=j
af=ad
ag=l
H:if l2!=0{goto I
}
bT=Fn13412(m,8823224,19)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
C=ae
N=L
D=af
ah=bT
ai=ag
j:bX= *_i64(a,uint32(d)+8)
if 3<=uint64(bX){goto J
}
if uint64(base.I64_reinterpret_f64(C)<<1)<=18437736874454810623{goto K
}
L: *_i32(a,uint32(l1)+8)=2
b:m.G0=d- -64
return
g:Fn11503(m,U,X,0,W,V)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
l:am=1
Fn11502(m,am,6)
a=m.M
a1=m.ExcPending
if a1==0{U=am
V=al
W=0
X=al
goto g
}
a:return
i:bQ=Fn13412(m,8967910,21)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bR=Fn13412(m,8967960,22)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ae=bQ
L=ao
af=bR
ag=e
goto H
h:U=9
V=aE
W=0
X=aF
goto g
m:bV= *_i64(a,uint32(E))
*_i64(a,uint32(d)+16)=bV
goto n
o:bW= *_i64(a,uint32(F))
*_i64(a,uint32(d)+8)=bW
goto p
e:U=9
V=z
W=21
X=A
goto g
q:ar=1
if aq==ar{aO=e
at=ar
goto s
}
as=3
Y=Fn11529(m,G,as)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if base.F64_eq(Y,Y)!=0{aN=Y
goto r
}
z=G
A=as
goto e
t:H=1
j=H
u=e
v=e
l=e
p=H
q=H
goto d
u:av=1
if au==av{t=e
o=av
goto w
}
aw=4
Z=Fn11529(m,I,aw)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if base.F64_ne(Z,Z)!=0{z=I
A=aw
goto e
}
aP=Z
goto v
x:ax=1
j=ax
u=t
v=e
l=e
p=ax
q=o
goto d
y:az=1
if ay==az{B=e
y=az
goto A
}
aA=5
aa=Fn11529(m,J,aA)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if base.F64_ne(aa,aa)!=0{z=J
A=aA
goto e
}
aQ=aa
goto z
B:if aC==1{j=aB
u=t
v=B
l=e
p=y
q=o
goto d
}
aD=6
ab=Fn11529(m,K,aD)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if base.F64_ne(ab,ab)!=0{z=K
A=aD
goto e
}
aR=ab
goto C
D:bO=Fn13412(m,8967910,21)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ac=bO
goto E
F:bP=Fn13412(m,8967960,22)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ad=bP
goto G
I:bS=Fn13412(m,8823205,18)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
C=ae
N=L
D=af
ah=bS
ai=ag
goto j
J:Fn11511(m,2,9303311,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
M:aG=Fn166(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if aG==0{goto b
}
f=Fn368(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(f)+216)=3
*_i32(a,uint32(f)+64)=aG
if N!=0{goto N
}
aS=ai
O:b1= *_i64(a,uint32(d)+16)
Fn391(m,f,b1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn323(m,f,D,C,base.F64_sub(float64(90),ah),1,c+-8,c+-16,c+-24,c+-32,c+-40)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn369(m,f)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bE!=0{goto P
}
aY= *_i64(a,uint32(d)+8)
if aY==0{goto Q
}
if l2&1!=0{goto R
}
aL=c+ -8
S:bU= *_f64(a,uint32(aL))
w=base.F64_add(aS,bU)
if base.F64_gt(w,float64(24))|base.F64_lt(w,float64(0))!=0{goto T
}
n=w
U:if base.F64_le(n,float64(24))&base.F64_ge(n,float64(0))==0{goto V
}
aZ=1
a0=aY-aZ
if uint64(aZ)<uint64(a0){goto b
}
if base.I32_wrap_i64(a0)!=1{goto W
}
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=n
goto b
K:if uint64(base.I64_reinterpret_f64(D)<<1)<=18437736874454810623{goto M
}
goto L
N:bl=m.G0
O=bl-16
m.G0=O
bm= *_i32(a,uint32(f)+216)
switch bm-1{case 0,1:goto X
case 2:goto Y
default:x=aj
}
f:m.G0=O+16
aS=base.F64_div(base.F64_convert_i64_s(x),float64(3600))
goto O
Y:b= *_i32(a,uint32(f)+64)
if b==0{x=aj
goto f
}
h= *_i64(a,uint32(f)+176)
k=O+8
aH=0
aU= *_i64(a,uint32(b)+56)
if aU!=0{goto Z
}
aa:bp= *_i32(a,uint32(b)+140)
if bp!=0{goto ab
}
bY= *_i64(a,uint32(b)+64)
if bY!=1{aJ=0
goto k
}
*_i64(a,uint32(k))=int64(-9223372036854775807-1)
br= *_i32(a,uint32(b)+88)
g=br
c:if g==0{x=aj
goto f
}
b0=int64(*_i32(a,uint32(g)))
x=b0
goto f
X:bn= *_i32(a,uint32(f)+56)
bo= *_i32(a,uint32(f)+68)
x=base.I64_extend_i32_s(bn+bo*3600)
goto f
k:g=aJ
goto c
ac:aV= *_i64(a,uint32(r))
if h<aV{goto ad
}
P=base.I32_wrap_i64(aU)-1
aW= *_i64(a,uint32(r+P<<3))
if h<aW{goto ae
}
bx= *_i32(a,uint32(b)+140)
if bx!=0{goto af
}
*_i64(a,uint32(k))=aW
bz= *_i32(a,uint32(b)+88)
bA= *_i32(a,uint32(b)+84)
bB= *_i32(a,uint32(b)+56)
bC=int32(*_u8(a,uint32(bA+bB-1)))
aJ=bz+bC*20
goto k
Z:r= *_i32(a,uint32(b)+80)
if r!=0{goto ac
}
goto aa
ab: *_i64(a,uint32(k))=int64(-9223372036854775807-1)
bq=Fn366(m,b,h,0)
a=m.M
g=bq
goto c
ad: *_i64(a,uint32(k))=int64(-9223372036854775807-1)
bs= *_i32(a,uint32(b)+88)
g=bs
goto c
ae:if 2<=uint32(P){goto ag
}
aI=aH
aX=aV
ah: *_i64(a,uint32(k))=aX
bu= *_i32(a,uint32(b)+88)
bv= *_i32(a,uint32(b)+84)
bw=int32(*_u8(a,uint32(bv+aI)))
g=bu+bw*20
goto c
ag:Q=aH
R=P
ai:S=int32(uint32(Q+R)>>1)
ak= *_i64(a,uint32(r+S<<3))
bt=base.B2i32(h<ak)
if h<ak{goto aj
}
T=R
ak:if h<ak{goto al
}
s=S
am:if 1<uint32(T-s){Q=s
R=T
goto ai
}
bZ= *_i64(a,uint32(r+s<<3))
aI=s
aX=bZ
goto ah
aj:T=S
goto ak
al:s=Q
goto am
af:by=Fn366(m,b,h,k)
a=m.M
g=by
goto c
P: *_i32(a,uint32(l1)+8)=2
goto b
Q: *_i32(a,uint32(l1)+8)=4
if l2&1!=0{goto an
}
aK=c+ -24
ao:b2= *_i64(a,uint32(aK))
*_i64(a,uint32(l1))=b2
goto b
an:aK=c+ -32
goto ao
R:aL=c+ -16
goto S
T:aT=float64(24)
n=base.F64_sub(w,base.F64_mul(base.F64_floor(base.F64_div(w,aT)),aT))
goto U
V: *_i32(a,uint32(l1)+8)=2
goto b
W:aM=base.I32_trunc_sat_f64_s(n)
*_i32(a,uint32(d))=aM
*_i32(a,uint32(d)+4)=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(n,base.F64_convert_i32_s(aM)),float64(60)))
bH=Fn13852(m,0,9091493,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=bH
goto b
}
func Fn1637(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,cB,cC,cD,d,cE,cF,bc,cG,bd,cH,N,O,P,Q,be int32
var cI,bf,f,bg,cJ,y,bh,cK,z,R,S,bi,cL,bj,g,bk int32
var cM,A,bl,cN,B,T,U,bm,cO,bn,h,C,D,bo,bp,bq int32
var br,V,bs,bt,bu,bv,W,bw,X,Y,Z,bx,cP,by,bz,i int32
var E,F,G,bA,bB,bC,bD,aa,bE,bF,bG,bH,ab,bI,bJ,ac int32
var ad,bK,cQ,bL,bM,j,ae,H,af,bN,bO,bP,bQ,I,bR,bS int32
var bT,bU,bV,ag,ah,bW,bX,cR,cS,cT,bY,ai,aj,ak,al,am int32
var bZ,cU,b0,k,an,ao,ap,aq,b1,cV,b2,l,ar,as,at,au int32
var b3,cW,b4,n,av,aw,ax,ay,b5,cX,b6,o,az,aA,aB,aC int32
var b7,cY,b8,p,aD,aE,aF,aG,b9,cZ,ca,q,c0,c1,aH,aI int32
var aJ,aK,cb,c2,cc,r,c3,c4,aL,aM,aN,aO,cd,c5,ce,s int32
var aP,aQ,aR,aS,cf,c6,cg,t,aT,aU,aV,aW,ch,c7,ci,u int32
var J,c8,K,c9,aX,aY,cj,da,ck,v,db,dc,dd,de,aZ,a0 int32
var a1,a2,cl,df,cm,w,a3,a4,a5,a6,cn,dg,co,x,a7,cp int32
var a8,cq,cr,cs,ct,L,cu,cv,cw,cx,cy,cz,a9,ba,bb,dh int32
var di,dj,cA,c,e,dk int32
b=0
cB=m.G0
cC=m.G4
if cB-cC<65536{goto w
}
cD=m.G0
m.G0=cD-32
d=m.G0
cE= *(*int32)(unsafe.Add(a,_consts[0]))
if uint32(d)<=uint32(cE){goto x
}
bd= *_i32(a,uint32(l0)+4)
cH= *_i32(a,uint32(l1)+4)
if bd!=cH{c=b
goto a
}
switch bd-1{case 0:goto y
case 1:goto z
case 2,3,7:goto A
case 4:goto B
case 5,11,16:goto C
case 6:goto D
case 8,10,12:goto E
default:c=b
case 13:goto F
case 17:goto G
}
a:m.G0=d
e=c
b:dk=m.G0
m.G0=dk+32
return e
w:base.Wasm_trap_unreachable()
for{}
x:cF= *(*int32)(unsafe.Add(a,_consts[1]))
if cF!=0{goto H
}
bc=0
Fn13876(m,bc,9479136,bc)
a=m.M
cG=m.ExcPending
if cG!=0{goto c
}
m.G0=d
e=0
goto b
H:m.G0=d
e=0
goto b
c:return 0
E:a7= *_i32(a,uint32(l1)+12)
cp=0
a8= *_i32(a,uint32(l0)+12)
if a8!=0{goto I
}
L=cp
J:if a7!=0{goto K
}
cy=b
L:if L!=cy{goto M
}
if L==0{goto N
}
cz=L
a9=a7
ba=a8
O:bb=Fn1637(m,ba,a9,l2)
a=m.M
dh=m.ExcPending
if dh!=0{goto c
}
if bb==0{c=bb
goto a
}
di= *_i32(a,uint32(a9)+24)
dj= *_i32(a,uint32(ba)+24)
cA=cz-1
if cA!=0{cz=cA
a9=di
ba=dj
goto O
}
c=bb
goto a
G:aZ= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(l1)+12)
if aZ==a0{goto P
}
if aZ==0{goto Q
}
if a0==0{goto R
}
a1=aZ
a2=a0
S:cl=int32(*_u8(a,uint32(a1)))
df=int32(*_u8(a,uint32(a2)))
if cl!=df{goto T
}
cm=1
if cl!=0{a1=a1+cm
a2=a2+cm
goto S
}
w=1
d:if w==0{c=b
goto a
}
a3= *_i32(a,uint32(l0)+8)
a4= *_i32(a,uint32(l1)+8)
if a3==a4{goto U
}
if a3==0{goto V
}
if a4==0{goto W
}
a5=a3
a6=a4
X:cn=int32(*_u8(a,uint32(a5)))
dg=int32(*_u8(a,uint32(a6)))
if cn!=dg{goto Y
}
co=1
if cn!=0{a5=a5+co
a6=a6+co
goto X
}
x=1
e:m.G0=d
e=base.B2i32(x!=0)
goto b
C:c3= *_i32(a,uint32(l0)+48)
c4= *_i32(a,uint32(l1)+48)
if c3!=c4{c=b
goto a
}
aL= *_i32(a,uint32(l0)+8)
aM= *_i32(a,uint32(l1)+8)
if aL==aM{goto Z
}
if aL==0{goto aa
}
if aM==0{goto ab
}
aN=aL
aO=aM
ac:cd=int32(*_u8(a,uint32(aN)))
c5=int32(*_u8(a,uint32(aO)))
if cd!=c5{goto ad
}
ce=1
if cd!=0{aN=aN+ce
aO=aO+ce
goto ac
}
s=1
f:if s==0{c=b
goto a
}
aP= *_i32(a,uint32(l0)+52)
aQ= *_i32(a,uint32(l1)+52)
if aP==aQ{goto ae
}
if aP==0{goto af
}
if aQ==0{goto ag
}
aR=aP
aS=aQ
ah:cf=int32(*_u8(a,uint32(aR)))
c6=int32(*_u8(a,uint32(aS)))
if cf!=c6{goto ai
}
cg=1
if cf!=0{aR=aR+cg
aS=aS+cg
goto ah
}
t=1
g:if t==0{c=b
goto a
}
aT= *_i32(a,uint32(l0)+56)
aU= *_i32(a,uint32(l1)+56)
if aT==aU{goto aj
}
if aT==0{goto ak
}
if aU==0{goto al
}
aV=aT
aW=aU
am:ch=int32(*_u8(a,uint32(aV)))
c7=int32(*_u8(a,uint32(aW)))
if ch!=c7{goto an
}
ci=1
if ch!=0{aV=aV+ci
aW=aW+ci
goto am
}
u=1
h:if u==0{c=b
goto a
}
J=Fn15408(m,l0)
a=m.M
c8=m.ExcPending
if c8!=0{goto c
}
K=Fn15408(m,l1)
a=m.M
c9=m.ExcPending
if c9!=0{goto c
}
if J==K{goto ao
}
if J==0{goto ap
}
if K==0{goto aq
}
aX=J
aY=K
ar:cj=int32(*_u8(a,uint32(aX)))
da=int32(*_u8(a,uint32(aY)))
if cj!=da{goto as
}
ck=1
if cj!=0{aX=aX+ck
aY=aY+ck
goto ar
}
v=1
i:db= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[db].(func(*base.Module,int32))(m,J)
a=m.M
dc=m.ExcPending
if dc!=0{goto c
}
dd= *(*int32)(unsafe.Add(a,_consts[2]))
m.T0[dd].(func(*base.Module,int32))(m,K)
a=m.M
de=m.ExcPending
if de!=0{goto c
}
m.G0=d
e=base.B2i32(v!=0)
goto b
B:aH= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(l1)+8)
if aH==aI{goto at
}
if aH==0{goto au
}
if aI==0{goto av
}
aJ=aH
aK=aI
aw:cb=int32(*_u8(a,uint32(aJ)))
c2=int32(*_u8(a,uint32(aK)))
if cb!=c2{goto ax
}
cc=1
if cb!=0{aJ=aJ+cc
aK=aK+cc
goto aw
}
r=1
j:m.G0=d
e=base.B2i32(r!=0)
goto b
z:c0=Fn1659(m,l0,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto c
}
m.G0=d
e=c0
goto b
A:aD= *_i32(a,uint32(l0)+40)
aE= *_i32(a,uint32(l1)+40)
if aD==aE{goto ay
}
if aD==0{goto az
}
if aE==0{goto aA
}
aF=aD
aG=aE
aB:b9=int32(*_u8(a,uint32(aF)))
cZ=int32(*_u8(a,uint32(aG)))
if b9!=cZ{goto aC
}
ca=1
if b9!=0{aF=aF+ca
aG=aG+ca
goto aB
}
q=1
k:m.G0=d
e=base.B2i32(q!=0)
goto b
D:av= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(l1)+8)
if av==aw{goto aD
}
if av==0{goto aE
}
if aw==0{goto aF
}
ax=av
ay=aw
aG:b5=int32(*_u8(a,uint32(ax)))
cX=int32(*_u8(a,uint32(ay)))
if b5!=cX{goto aH
}
b6=1
if b5!=0{ax=ax+b6
ay=ay+b6
goto aG
}
o=1
l:if o==0{c=b
goto a
}
az= *_i32(a,uint32(l0)+40)
aA= *_i32(a,uint32(l1)+40)
if az==aA{goto aI
}
if az==0{goto aJ
}
if aA==0{goto aK
}
aB=az
aC=aA
aL:b7=int32(*_u8(a,uint32(aB)))
cY=int32(*_u8(a,uint32(aC)))
if b7!=cY{goto aM
}
b8=1
if b7!=0{aB=aB+b8
aC=aC+b8
goto aL
}
p=1
m:m.G0=d
e=base.B2i32(p!=0)
goto b
F:aj= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l1)+8)
if aj==ak{goto aN
}
if aj==0{goto aO
}
if ak==0{goto aP
}
al=aj
am=ak
aQ:bZ=int32(*_u8(a,uint32(al)))
cU=int32(*_u8(a,uint32(am)))
if bZ!=cU{goto aR
}
b0=1
if bZ!=0{al=al+b0
am=am+b0
goto aQ
}
k=1
n:if k==0{c=b
goto a
}
an= *_i32(a,uint32(l0)+52)
ao= *_i32(a,uint32(l1)+52)
if an==ao{goto aS
}
if an==0{goto aT
}
if ao==0{goto aU
}
ap=an
aq=ao
aV:b1=int32(*_u8(a,uint32(ap)))
cV=int32(*_u8(a,uint32(aq)))
if b1!=cV{goto aW
}
b2=1
if b1!=0{ap=ap+b2
aq=aq+b2
goto aV
}
l=1
o:if l==0{c=b
goto a
}
ar= *_i32(a,uint32(l0)+56)
as= *_i32(a,uint32(l1)+56)
if ar==as{goto aX
}
if ar==0{goto aY
}
if as==0{goto aZ
}
at=ar
au=as
a0:b3=int32(*_u8(a,uint32(at)))
cW=int32(*_u8(a,uint32(au)))
if b3!=cW{goto a1
}
b4=1
if b3!=0{at=at+b4
au=au+b4
goto a0
}
n=1
p:m.G0=d
e=base.B2i32(n!=0)
goto b
y:N= *_i32(a,uint32(l0)+8)
O= *_i32(a,uint32(l1)+8)
if N==O{goto a2
}
if N==0{goto a3
}
if O==0{goto a4
}
P=N
Q=O
a5:be=int32(*_u8(a,uint32(P)))
cI=int32(*_u8(a,uint32(Q)))
if be!=cI{goto a6
}
bf=1
if be!=0{P=P+bf
Q=Q+bf
goto a5
}
f=1
q:if f==0{c=b
goto a
}
bg= *_i32(a,uint32(l0)+36)
if bg!=0{goto a7
}
y=0
a8:bh= *_i32(a,uint32(l1)+36)
if bh!=0{goto a9
}
z=0
ba:if y==z{goto bb
}
if y==0{goto bc
}
if z==0{goto bd
}
R=y
S=z
be:bi=int32(*_u8(a,uint32(R)))
cL=int32(*_u8(a,uint32(S)))
if bi!=cL{goto bf
}
bj=1
if bi!=0{R=R+bj
S=S+bj
goto be
}
g=1
r:if g==0{c=b
goto a
}
bk= *_i32(a,uint32(l0)+36)
if bk!=0{goto bg
}
A=0
bh:bl= *_i32(a,uint32(l1)+36)
if bl!=0{goto bi
}
B=0
bj:if A==B{goto bk
}
if A==0{goto bl
}
if B==0{goto bm
}
T=A
U=B
bn:bm=int32(*_u8(a,uint32(T)))
cO=int32(*_u8(a,uint32(U)))
if bm!=cO{goto bo
}
bn=1
if bm!=0{T=T+bn
U=U+bn
goto bn
}
h=1
s:if h==0{c=b
goto a
}
C= *_i32(a,uint32(l1)+44)
D= *_i32(a,uint32(l0)+44)
if D!=0{goto bp
}
V=b
bq:if C!=0{goto br
}
W=b
bs:bw=base.B2i32(W==V)
if W!=V{i=bw
goto t
}
if D==0{i=bw
goto t
}
X=D
bt:Y=0
if C==Y{i=Y
goto t
}
Z=C
bu:bx=Fn1637(m,X,Z,l2)
a=m.M
cP=m.ExcPending
if cP!=0{goto c
}
by= *_i32(a,uint32(Z)+24)
if by==0{goto bv
}
if bx==0{Z=by
goto bu
}
bv:if bx==0{i=Y
goto t
}
bz= *_i32(a,uint32(X)+24)
if bz!=0{X=bz
goto bt
}
i=1
t:if i==0{c=b
goto a
}
if l2==0{goto bw
}
bx:ae= *_i32(a,uint32(l1)+12)
H=0
af= *_i32(a,uint32(l0)+12)
if af!=0{goto by
}
I=H
bz:if ae!=0{goto bA
}
bV=H
bB:if bV!=I{ai=0
goto v
}
if I==0{ai=1
goto v
}
ag=af
ah=ae
bW=I
bC:bX=Fn1637(m,ag,ah,l2)
a=m.M
cR=m.ExcPending
if cR!=0{goto c
}
if bX!=0{goto bD
}
bE:ai=bX
v:m.G0=d
e=ai
goto b
a2:f=1
goto q
a3:f=0
goto q
a4:f=0
goto q
a6:f=0
goto q
a7:cJ= *_i32(a,uint32(bg)+12)
y=cJ
goto a8
a9:cK= *_i32(a,uint32(bh)+12)
z=cK
goto ba
bb:g=1
goto r
bc:g=0
goto r
bd:g=0
goto r
bf:g=0
goto r
bg:cM= *_i32(a,uint32(bk)+8)
A=cM
goto bh
bi:cN= *_i32(a,uint32(bl)+8)
B=cN
goto bj
bk:h=1
goto s
bl:h=0
goto s
bm:h=0
goto s
bo:h=0
goto s
bp:bo=D
bp=b
bF:bq=bp+1
br= *_i32(a,uint32(bo)+24)
if br!=0{bo=br
bp=bq
goto bF
}
V=bq
goto bq
br:bs=C
bt=b
bG:bu=bt+1
bv= *_i32(a,uint32(bs)+24)
if bv!=0{bs=bv
bt=bu
goto bG
}
W=bu
goto bs
bw:E= *_i32(a,uint32(l1)+48)
F=0
G= *_i32(a,uint32(l0)+48)
if G!=0{goto bH
}
aa=F
bI:if E!=0{goto bJ
}
ab=F
bK:bI=base.B2i32(ab==aa)
if ab!=aa{j=bI
goto u
}
if G==0{j=bI
goto u
}
bJ=0
ac=G
bL:if E==0{j=bJ
goto u
}
ad=E
bM:bK=Fn1637(m,ac,ad,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto c
}
bL= *_i32(a,uint32(ad))
if bL==0{goto bN
}
if bK==0{ad=bL
goto bM
}
bN:if bK==0{j=bJ
goto u
}
bM= *_i32(a,uint32(ac))
if bM!=0{ac=bM
goto bL
}
j=1
u:if j==0{c=b
goto a
}
goto bx
bH:bA=G
bB=F
bO:bC=bB+1
bD= *_i32(a,uint32(bA))
if bD!=0{bA=bD
bB=bC
goto bO
}
aa=bC
goto bI
bJ:bE=E
bF=F
bP:bG=bF+1
bH= *_i32(a,uint32(bE))
if bH!=0{bE=bH
bF=bG
goto bP
}
ab=bG
goto bK
by:bN=af
bO=H
bQ:bP=bO+1
bQ= *_i32(a,uint32(bN)+24)
if bQ!=0{bN=bQ
bO=bP
goto bQ
}
I=bP
goto bz
bA:bR=ae
bS=H
bR:bT=bS+1
bU= *_i32(a,uint32(bR)+24)
if bU!=0{bR=bU
bS=bT
goto bR
}
bV=bT
goto bB
bD:cS= *_i32(a,uint32(ah)+24)
cT= *_i32(a,uint32(ag)+24)
bY=bW-1
if bY!=0{ag=cT
ah=cS
bW=bY
goto bC
}
goto bE
aN:k=1
goto n
aO:k=0
goto n
aP:k=0
goto n
aR:k=0
goto n
aS:l=1
goto o
aT:l=0
goto o
aU:l=0
goto o
aW:l=0
goto o
aX:n=1
goto p
aY:n=0
goto p
aZ:n=0
goto p
a1:n=0
goto p
aD:o=1
goto l
aE:o=0
goto l
aF:o=0
goto l
aH:o=0
goto l
aI:p=1
goto m
aJ:p=0
goto m
aK:p=0
goto m
aM:p=0
goto m
ay:q=1
goto k
az:q=0
goto k
aA:q=0
goto k
aC:q=0
goto k
at:r=1
goto j
au:r=0
goto j
av:r=0
goto j
ax:r=0
goto j
Z:s=1
goto f
aa:s=0
goto f
ab:s=0
goto f
ad:s=0
goto f
ae:t=1
goto g
af:t=0
goto g
ag:t=0
goto g
ai:t=0
goto g
aj:u=1
goto h
ak:u=0
goto h
al:u=0
goto h
an:u=0
goto h
ao:v=1
goto i
ap:v=0
goto i
aq:v=0
goto i
as:v=0
goto i
P:w=1
goto d
Q:w=0
goto d
R:w=0
goto d
T:w=0
goto d
U:x=1
goto e
V:x=0
goto e
W:x=0
goto e
Y:x=0
goto e
I:cq=a8
cr=cp
bS:cs=cr+1
ct= *_i32(a,uint32(cq)+24)
if ct!=0{cq=ct
cr=cs
goto bS
}
L=cs
goto J
K:cu=a7
cv=b
bT:cw=cv+1
cx= *_i32(a,uint32(cu)+24)
if cx!=0{cu=cx
cv=cw
goto bT
}
cy=cw
goto L
M:m.G0=d
e=0
goto b
N:m.G0=d
e=1
goto b
}
func Fn1967(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var Y,l,aU,c,Z,o,aV,aW,aX,p,aY,b,aZ,j,u,a0 int32
var B,q,a1,a2,a3,aa,a4,v,C,f,ab,k,ac,ad,a5,D int32
var ae,a6,af,ag,a7,ah,E,ai,a8,aj,ak,a9,al,F,am,d int32
var w,g,an,ao,ba,G,bb,ap,bc,H,bd,aq,be,I,J,ar int32
var bf,K,as,bg,at,e,r,L,au,bh,h,av,aw,bi,bj,N int32
var ax,bk,O,bl,ay,bm,az,aA,aB,aC,aD,n,aE,bn int32
var x,s,y,aF,aG,aH,z,P,aI,aJ,Q,aK,aL,aM,R,aN int64
var S,T,aO,A,i,t,U,aP,aQ,V,aR,aS,W,aT,X int64
Y=0
x=0
l= *_i32(a,uint32(l0))
aU=m.G0
c=aU-16
m.G0=c
*_i64(a,uint32(c))=l2
*_i64(a,uint32(c)+8)=l1
Z=c+8
s=int64(*_u32(a,uint32(l)+12))
if s==x{S=x
T=x
goto c
}
y= *_i64(a,uint32(Z))
if s<=y{S=x
T=0
goto c
}
aF=s+y
aG=0
if aG<aF{goto d
}
aH=aG
e:if y<0{goto f
}
z=y
g:P=s-z
aI=0
if aI<P{goto h
}
aJ=aI
i:Q= *_i64(a,uint32(c))
aK=P+Q
aL=0
if aL<aK{goto j
}
aM=aL
k:if Q<0{goto l
}
R=Q
m:if s<R+z{goto n
}
aN=R
o:S=z
T=aN
c: *_i64(a,uint32(Z))=S
*_i64(a,uint32(c))=T
aO= *_i64(a,uint32(c))
if aO==0{goto p
}
b=Fn11470(m,1,28)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
j=base.I32_wrap_i64(aO)
u=Fn11470(m,j,32)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b))=u
B=j<<2
q=Fn11462(m,B)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+4)=q
*_i64(a,uint32(b)+8)=0
if B!=0{goto q
}
r:i= *_i64(a,uint32(c))
t= *_i64(a,uint32(c)+8)
a2= *_i32(a,uint32(l)+12)
a3= *_i32(a,uint32(l)+8)
if a2!=a3{goto s
}
t: *_i64(a,uint32(c))=i-1
if i<=0{n=b
goto b
}
a4= *_i32(a,uint32(l))
U=i
v=0
C=Y
u:f=v+u
ab=12
k=v+(a4+base.I32_wrap_i64(t)<<5)
ac= *_i32(a,uint32(k+ab))
*_i32(a,uint32(f+ab))=ac
ad=q+ac&(j-1)<<2
a5= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=C
*_i32(a,uint32(f+28))=a5
D= *_i32(a,uint32(k))
ae=4
a6= *_i32(a,uint32(k+ae))
af=8
ag= *_i32(a,uint32(k+af))
*_i32(a,uint32(f+af))=ag
*_i32(a,uint32(f+ae))=a6
*_i32(a,uint32(f))=D
if ag&65280!=0{goto v
}
w:ah=16
E= *_i32(a,uint32(k+ah))
ai=20
a8= *_i32(a,uint32(k+ai))
aj=24
ak= *_i32(a,uint32(k+aj))
*_i32(a,uint32(f+aj))=ak
*_i32(a,uint32(f+ai))=a8
*_i32(a,uint32(f+ah))=E
if ak&65280!=0{goto x
}
y: *_i64(a,uint32(c))=U-2
al=C+1
aP=U-1
if 0<aP{U=aP
v=v+32
C=al
goto u
}
*_u32(a,uint32(b)+12)=uint32(i)
*_i32(a,uint32(b)+8)=al
n=b
b:m.G0=c+16
aE=Fn11470(m,1,4)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(aE))=n
return aE
d:aH=aF
goto e
f:z=aH
goto g
h:aJ=P
goto i
j:aM=aK
goto k
l:R=aM
goto m
n:aN=aJ
goto o
p:o=Fn11470(m,1,28)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn11470(m,8,32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(o))=aW
p=Fn11437(m)
a=m.M
aY=m.ExcPending
if aY==0{*_i64(a,uint32(o)+16)=34359738376
*_i32(a,uint32(o)+4)=p
*_i64(a,uint32(o)+8)=0
A= -1
*_i64(a,uint32(p))=A
*_i64(a,uint32(p)+8)=A
*_i64(a,uint32(p)+16)=A
*_i64(a,uint32(p)+24)=A
n=o
goto b
}
a:return 0
q:base.MemoryFill(m,q,int32(255),B)
goto r
z:F= *_i32(a,uint32(l))
am=base.I32_wrap_i64(t)
if uint32(am)<uint32(aa){goto A
}
if 0<t{goto B
}
at=F
C:if i<=0{n=b
goto b
}
e=at
W=i
r=0
L=Y
D:au=e+8
bh=int32(*_u8(a,uint32(au)))
if bh!=0{goto E
}
X=W
aC=r
aD=L
F:if 0<X{e=e+32
W=X
r=aC
L=aD
goto D
}
n=b
goto b
s:aa= *_i32(a,uint32(l)+20)
if uint32(aa)<uint32(base.I32_wrap_i64(i+t)){goto z
}
goto t
v:a7= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a7+1
goto w
x:a9= *_i32(a,uint32(E))
*_i32(a,uint32(E))=a9+1
goto y
A:d=F+am<<5
aQ=i
w=0
G:g=u+w<<5
an= *_i32(a,uint32(d)+12)
*_i32(a,uint32(g)+12)=an
ao=q+an&(j-1)<<2
ba= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=w
*_i32(a,uint32(g)+28)=ba
G= *_i32(a,uint32(d))
bb= *_i32(a,uint32(d)+4)
ap= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=ap
*_i32(a,uint32(g)+4)=bb
*_i32(a,uint32(g))=G
if ap&65280!=0{goto H
}
I:H= *_i32(a,uint32(d)+16)
bd= *_i32(a,uint32(d)+20)
aq= *_i32(a,uint32(d)+24)
*_i32(a,uint32(g)+24)=aq
*_i32(a,uint32(g)+20)=bd
*_i32(a,uint32(g)+16)=H
if aq&65280!=0{goto J
}
K:I=w+1
*_i32(a,uint32(b)+12)=I
*_i32(a,uint32(b)+8)=I
V=aQ-1
*_i64(a,uint32(c))=V
if V==0{n=b
goto b
}
J=d
L:ar=J+32
bf=int32(*_u8(a,uint32(J+40)))
if bf==0{J=ar
goto L
}
d=ar
aQ=V
w=I
goto G
H:bc= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bc+1
goto I
J:be= *_i32(a,uint32(H))
*_i32(a,uint32(H))=be+1
goto K
B:K=F
aR=0
M:as=K+32
bg=int32(*_u8(a,uint32(K+8)))
aS=aR+base.I64_extend_i32_u(base.B2i32(bg!=0))
if aS<t{K=as
aR=aS
goto M
}
at=as
goto C
E:h=u+r<<5
av= *_i32(a,uint32(e+12))
*_i32(a,uint32(h)+12)=av
aw=q+av&(j-1)<<2
bi= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=r
*_i32(a,uint32(h)+28)=bi
bj= *_i32(a,uint32(e+4))
N= *_i32(a,uint32(e))
ax= *_i32(a,uint32(au))
*_i32(a,uint32(h)+8)=ax
*_i32(a,uint32(h)+4)=bj
*_i32(a,uint32(h))=N
if ax&65280!=0{goto N
}
O:O= *_i32(a,uint32(e+16))
bl= *_i32(a,uint32(e+20))
ay= *_i32(a,uint32(e+24))
*_i32(a,uint32(h)+24)=ay
*_i32(a,uint32(h)+20)=bl
*_i32(a,uint32(h)+16)=O
if ay&65280!=0{goto P
}
Q:az=1
aA=L+az
*_i32(a,uint32(b)+12)=aA
aB=r+az
*_i32(a,uint32(b)+8)=aB
aT=W-1
*_i64(a,uint32(c))=aT
X=aT
aC=aB
aD=aA
goto F
N:bk= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bk+1
goto O
P:bm= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bm+1
goto Q
}
func Fn2103(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,aV,d,aW,aX,aY,aZ,a0,a1,b,g,a2,k,I,s,J int32
var K,L,N,O,P,a3,l,Q,a4,t,a5,u,R,a6,S,v int32
var T,U,V,W,X,Y,a7,n,Z,a8,w,a9,x,aa,ba,bb int32
var ab,bc,ac,y,ad,ae,af,ag,ah,ai,bd,be,aj,ak,al,am int32
var an,ao,bf,ap,aq,ar,bg,i,z,bh,as,at,au,av,bi,A int32
var B,e,f,aw,bj,C,ax,ay,bk,az,D,aA,bl,aB,aC,bm int32
var aD int32
var h,c,j,aE,bn,bo,aF,aG,bp,q,bq,br,aH,aI,aJ,bs int64
var bt,aK,bu,aL,bv,aM,aN,aO,aP,bw,E,o,p,F,bx,aQ int64
var r,aR,by,bz,bA,aS,G,aT,aU int64
H=0
aV=m.G0
d=aV-32
m.G0=d
*_i32(a,uint32(d)+28)=H
*_i32(a,uint32(d)+24)=H
*_i64(a,uint32(d)+16)=0
aW= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+16
*_i32(a,uint32(d)+4)=d+28
*_i32(a,uint32(d)+8)=d+24
aX=Fn11538(m,aW,9511000,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX!= -1{goto d
}
e:m.G0=d+32
return
b:return
d:aZ= *_i32(a,uint32(l0)+16)
Fn1922(m,aZ-8)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(a1-8))
h= *_i64(a,uint32(d)+16)
c=int64(*_i32(a,uint32(d)+24))
g= *_i32(a,uint32(d)+28)
a2=m.G0
k=a2-16
m.G0=k
j= *_i64(a,uint32(b)+32)
if j==h{goto f
}
if h==0{goto g
}
if base.B2i32(h<j)&base.B2i32(0<=h)==0{goto h
}
if c<=0{goto a
}
ac=base.I32_wrap_i64(c+j)
if 8<=uint32(ac){goto i
}
ai=8
j:aO= *_i64(a,uint32(b)+8)
aP=base.I64_extend_i32_u(ai)
if aO<aP{goto k
}
E=aO
l:o= *_i64(a,uint32(b)+16)
p=(E-1)&(o+h)
F= *_i64(a,uint32(b)+24)
if p<=F{goto m
}
ap=base.I32_wrap_i64(p-o)<<4
if ap!=0{goto n
}
o:bz= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=bz-c
bg= *_i32(a,uint32(b))
i=bg+base.I32_wrap_i64(p-c)<<4
p:bA= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=bA+c
if c&1==0{goto q
}
z= *_i32(a,uint32(g))
bh= *_i32(a,uint32(g)+4)
as= *_i32(a,uint32(g)+8)
*_i32(a,uint32(i)+8)=as
*_i32(a,uint32(i)+4)=bh
*_i32(a,uint32(i))=z
at=16
au=g+at
av=i+at
aS=c-1
if as&65280==0{A=av
G=aS
B=au
goto c
}
bi= *_i32(a,uint32(z))
*_i32(a,uint32(z))=bi+1
A=av
G=aS
B=au
c:if c==1{goto a
}
e=A
aT=G
f=B
r:aw=4
bj= *_i32(a,uint32(f+aw))
C= *_i32(a,uint32(f))
ax=8
ay= *_i32(a,uint32(f+ax))
*_i32(a,uint32(e+ax))=ay
*_i32(a,uint32(e+aw))=bj
*_i32(a,uint32(e))=C
if ay&65280!=0{goto s
}
t:az=16
D= *_i32(a,uint32(f+az))
aA=20
bl= *_i32(a,uint32(f+aA))
aB=24
aC= *_i32(a,uint32(f+aB))
*_i32(a,uint32(e+aB))=aC
*_i32(a,uint32(e+aA))=bl
*_i32(a,uint32(e+az))=D
if aC&65280!=0{goto u
}
v:aD=32
aU=aT-2
if aU!=0{e=e+aD
aT=aU
f=f+aD
goto r
}
a:m.G0=k+16
goto e
f:I=base.I32_wrap_i64(h+c)
if 8<=uint32(I){goto w
}
P=8
x:aE=base.I64_extend_i32_u(P)
bn= *_i64(a,uint32(b)+8)
if bn<aE{goto y
}
z:if c==0{goto a
}
bo= *_i64(a,uint32(b)+24)
aF=bo
l=g
aG=c
A:Q=4
a4= *_i32(a,uint32(l+Q))
t= *_i32(a,uint32(l))
a5= *_i32(a,uint32(b))
u=a5+base.I32_wrap_i64(aF)<<(uint(Q)%32)
R= *_i32(a,uint32(l+8))
*_i32(a,uint32(u)+8)=R
*_i32(a,uint32(u)+4)=a4
*_i32(a,uint32(u))=t
if R&65280!=0{goto B
}
C:bp= *_i64(a,uint32(b)+32)
q=1
*_i64(a,uint32(b)+32)=bp+q
bq= *_i64(a,uint32(b)+8)
br= *_i64(a,uint32(b)+24)
aH=(bq-q)&(br+q)
*_i64(a,uint32(b)+24)=aH
aI=aG-q
if aI!=0{aF=aH
l=l+16
aG=aI
goto A
}
goto a
w:s=1
J=I-s
K=int32(uint32(J)>>(uint(s)%32))|J
L=int32(uint32(K)>>2)|K
N=int32(uint32(L)>>4)|L
O=int32(uint32(N)>>8)|N
P=int32(uint32(O)>>16)|O+s
goto x
y:Fn1925(m,b,aE)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
goto z
B:a6= *_i32(a,uint32(t))
*_i32(a,uint32(t))=a6+1
goto C
g:S=base.I32_wrap_i64(c+j)
if 8<=uint32(S){goto D
}
Y=8
E:aJ=base.I64_extend_i32_u(Y)
bs= *_i64(a,uint32(b)+8)
if bs<aJ{goto F
}
G:bt= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=bt+c
if c==0{goto a
}
n=base.I32_wrap_i64(c)<<4+g-16
aK=c
H:bu= *_i64(a,uint32(b)+8)
aL=1
bv= *_i64(a,uint32(b)+16)
aM=(bu-aL)&(bv-aL)
*_i64(a,uint32(b)+16)=aM
Z=4
a8= *_i32(a,uint32(n+Z))
w= *_i32(a,uint32(n))
a9= *_i32(a,uint32(b))
x=a9+base.I32_wrap_i64(aM)<<(uint(Z)%32)
aa= *_i32(a,uint32(n+8))
*_i32(a,uint32(x)+8)=aa
*_i32(a,uint32(x)+4)=a8
*_i32(a,uint32(x))=w
if aa&65280!=0{goto I
}
J:aN=aK-1
if aN!=0{n=n-16
aK=aN
goto H
}
goto a
D:v=1
T=S-v
U=int32(uint32(T)>>(uint(v)%32))|T
V=int32(uint32(U)>>2)|U
W=int32(uint32(V)>>4)|V
X=int32(uint32(W)>>8)|W
Y=int32(uint32(X)>>16)|X+v
goto E
F:Fn1925(m,b,aJ)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
goto G
I:ba= *_i32(a,uint32(w))
*_i32(a,uint32(w))=ba+1
goto J
h: *_i64(a,uint32(k))=h
*_i64(a,uint32(k)+8)=j-1
bb= *(*int32)(unsafe.Add(a,_consts[3]))
if j==0{goto K
}
ab=9012659
L:Fn1920(m,bb,ab,k)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
goto a
K:ab=9012897
goto L
i:y=1
ad=ac-y
ae=int32(uint32(ad)>>(uint(y)%32))|ad
af=int32(uint32(ae)>>2)|ae
ag=int32(uint32(af)>>4)|af
ah=int32(uint32(ag)>>8)|ag
ai=int32(uint32(ah)>>16)|ah+y
goto j
k:Fn1925(m,b,aP)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
bw= *_i64(a,uint32(b)+8)
E=bw
goto l
m:if E<c+F{goto M
}
r=p
aR=F
N:al=4
am=base.I32_wrap_i64(r)<<(uint(al)%32)
an=base.I32_wrap_i64(aR-r)<<(uint(al)%32)
if an!=0{goto O
}
P:by= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=by+c
bf= *_i32(a,uint32(b))
i=bf+am
goto p
M:be= *_i32(a,uint32(b)+32)
aj=be<<4
if aj!=0{goto Q
}
R:bx= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=0
aQ= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+24)=aQ
r=p-bx
aR=aQ
goto N
Q:ak= *_i32(a,uint32(b))
base.MemoryCopy(m,ak,ak+base.I32_wrap_i64(o)<<4,aj)
goto R
O:ao= *_i32(a,uint32(b))
base.MemoryCopy(m,ao+base.I32_wrap_i64(r+c)<<4,am+ao,an)
goto P
n:aq= *_i32(a,uint32(b))
ar=4
base.MemoryCopy(m,aq+base.I32_wrap_i64(o-c)<<(uint(ar)%32),aq+base.I32_wrap_i64(o)<<(uint(ar)%32),ap)
goto o
q:A=i
G=c
B=g
goto c
s:bk= *_i32(a,uint32(C))
*_i32(a,uint32(C))=bk+1
goto t
u:bm= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bm+1
goto v
}
func Fn2218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,U,b,n,x,V,W,X,Y,Z,aa,y,z,A,g,o int32
var q,ab,k,B,ac,ad,c,C,e,ae,af,i,r,D,E,ag int32
var ah,F,s,ai,aj,ak,G,al,am,H,an,d,ao,t,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,u,az,aA,I,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,f,aP,aQ,aR,aS,j int32
var aT,J,aU,aV,v,aW,aX,aY,K,L,aZ,p int32
var N,h,w,a0,O,P,a1,a2,Q,a3,R int64
var a4 float32
var S,T float64
_,_,_=ac,au,aE
l=0
U=m.G0
b=U-208
m.G0=b
n=l2+l3*12+180
x= *_i32(a,uint32(n))
if x==l{goto h
}
if l1!=0{goto i
}
Y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+196)=Y
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(l0)+8)
y=x
z=Z
A=aa
j: *_i32(a,uint32(b)+200)=A
*_i32(a,uint32(b)+192)=z
if 0<y{goto k
}
l:if l1!=0{goto m
}
n:aY= *(*int32)(unsafe.Add(a,_consts[4]))
if aY!=0{goto o
}
K=0
p:p=K
d:m.G0=b+208
return p
h:p=0
goto d
i:V=Fn13254(m)
a=m.M
W=m.ExcPending
if W==0{X= *_i32(a,uint32(n))
y=X
z=V
A=775
goto j
}
a:return 0
e:L= -1
if l1==0{p=L
goto d
}
Fn13803(m,b+192)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
p=L
goto d
k:g=l
o=l
q=l
q:ab= *_i32(a,uint32(n)+8)
k=ab+q*24
B= *_i32(a,uint32(k)+12)
if B==0{goto r
}
c=B
C=o
s:e= *_i32(a,uint32(k)+4)
if e==0{goto t
}
i=k+16
r=int32(*_u16(a,uint32(k)+2))
if uint32(r)<=12{goto u
}
v:D=Fn37997(m,c)
a=m.M
E= *_i32(a,uint32(i))
if E==0{goto w
}
Fn11556(m,b+192,c,D,E,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=g
c:aT= *(*int32)(unsafe.Add(a,_consts[4]))
if aT!=0{goto e
}
J=q+1
aU= *_i32(a,uint32(n))
if J<aU{g=j
o=C
q=J
goto q
}
goto l
r: *_i32(a,uint32(b)+32)=o
ac=Fn11088(m,b+128,64,9106399,b+32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=b+128
C=o+1
goto s
t:ae=Fn37997(m,c)
a=m.M
Fn11551(m,b+192,c,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
j=g
goto c
x:G=base.B2i32(e<2)
if G==0{goto y
}
if e!=1{j=g
goto c
}
z:N=base.I64_extend_i32_u(e)
H=i
h=0
A:if G==0{goto B
}
d=H
C:ao=int32(*_u16(a,uint32(k)+2))
switch ao-1{case 0:goto D
default:f=d
case 2,3:goto f
case 4:goto E
case 5:goto F
case 7,8:goto g
case 9:goto G
case 10:goto H
case 11:goto I
}
b:aP= *(*int32)(unsafe.Add(a,_consts[4]))
if aP!=0{goto J
}
R=h+1
if R!=N{H=f
h=R
goto A
}
if e<2{j=g
goto c
}
aR=Fn37997(m,c)
a=m.M
Fn11557(m,b+192,c,aR,b+112)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
j=g
goto c
K:F= *_i32(a,uint32(i))
if F!=0{goto L
}
s=9844351
M:if base.B2i32(l3!=5)==0{goto N
}
aj=Fn37997(m,c)
a=m.M
Fn11555(m,b+192,c,aj,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=g
goto c
u:if int32(1)<<(uint(r)%32)&7992!=0{goto x
}
if r==2{goto K
}
goto v
w:Fn11556(m,b+192,c,D,9844351,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j=g
goto c
L:s=F
goto M
N:Fn11563(m,b+192,base.I64_extend_i32_s(g),s)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=g+1
goto c
y:al=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+120)=775
*_i32(a,uint32(b)+112)=al
goto z
B:an= *_i32(a,uint32(i))
d=an+base.I32_wrap_i64(h)<<3
goto C
I:T= *_f64(a,uint32(d))
if e==1{goto O
}
Fn11561(m,b+112,h,T)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f=d
goto b
H:a4= *_f32(a,uint32(d))
S=base.F64_promote_f32(a4)
if e==1{goto P
}
Fn11561(m,b+112,h,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f=d
goto b
G:a3= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=a3
aE=Fn11088(m,b+48,64,8821573,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if e==1{goto Q
}
Fn11563(m,b+112,h,b+48)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
f=d
goto b
g:Q=int64(*_i32(a,uint32(d)))
if e==1{goto R
}
Fn11558(m,b+112,h,Q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=d
goto b
F:if e<2{goto g
}
u=0
S:az= *_i32(a,uint32(i))
a2=int64(*_i8(a,uint32(az+u)))
Fn11558(m,b+112,h,a2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
I=u+1
if e!=I{u=I
goto S
}
f=i
goto b
E:a1= *_i64(a,uint32(d))
*_i64(a,uint32(b))=a1
au=Fn11088(m,b+48,64,8444712,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e==1{goto T
}
Fn11563(m,b+112,h,b+48)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f=d
goto b
f:P=int64(*_i32(a,uint32(d)))
if e==1{goto U
}
Fn11558(m,b+112,h,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=d
goto b
D:if e<2{goto f
}
t=0
w=0
V:ap= *_i32(a,uint32(i))
a0=int64(*_i8(a,uint32(ap+t)))
Fn11558(m,b+112,w,a0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
O=w+1
if N!=O{t=t+1
w=O
goto V
}
f=i
goto b
U:ar=Fn37997(m,c)
a=m.M
Fn11550(m,b+192,c,ar,P)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
f=d
goto b
T:aw=Fn37997(m,c)
a=m.M
Fn11555(m,b+192,c,aw,b+48)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f=d
goto b
R:aB=Fn37997(m,c)
a=m.M
Fn11550(m,b+192,c,aB,Q)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=d
goto b
Q:aG=Fn37997(m,c)
a=m.M
Fn11555(m,b+192,c,aG,b+48)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=d
goto b
P:aJ=Fn37997(m,c)
a=m.M
Fn11553(m,b+192,c,aJ,S)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f=d
goto b
O:aM=Fn37997(m,c)
a=m.M
Fn11553(m,b+192,c,aM,T)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f=d
goto b
J:if e<2{goto e
}
Fn13803(m,b+112)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto e
m:if uint32(l3)<=13{goto W
}
v=9844351
X:aW=Fn37997(m,v)
a=m.M
Fn11557(m,l0,v,aW,b+192)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto n
W:aV= *_i32(a,uint32(l3<<2)+uint32(_consts[5]))
v=aV
goto X
o:K= -1
goto p
}
func Fn2360(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var a8,o,a9,ba,bb,bc,bd,be,bf,y,bg,bh,bi,p,bj,q int32
var ai,aj,bk,ak,al,bl,h,am,an,ao,bm,f,z,A,B,ap int32
var aq,bn,bo,bp,ar,bq,C,as,at,au,av,br,D,aw,bs,E int32
var bt,bu,bv,F,ax,bw,c,bx,by,bz,bA,r,ay,az,aA,G int32
var H,aB,bB,aC,bC,aD,I,aE,J,aF,bD,K,aG,aH,aI,L int32
var N,aJ,bE,aK,bF,aL,O,aM,P,i,bG,Q,bH,bI,bJ,bK int32
var bL,aN,bM,aO,bN,bO,R,S,T,U,V,aP,aQ,bP,aR,W int32
var aS,bQ,e,X,Y,aT,bR,bS,bT,bU,bV,aU,d,bW,Z,bX int32
var bY,bZ,aV,g,b0,b1,b2,b3,b4,b5,b6,b7,b8,aa,b9,ca int32
var cb,cc,cd,ab,aW,ac,aX,j,aY,ad,s,ce,t,cf,cg,ch int32
var u,aZ,a0,k,a1,ae,a2,af,a3,l,a4,ag,v,ci,w,cj int32
var ck,cl,x,a5,a6,n,a7,cm,ah,cn,co,cp,cq,b int32
_=bb
a8=m.G0
o=a8-16
m.G0=o
a9= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(a9)+16)
bb=Fn2350(m,l0,l1,l2,l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
bd=int32(*_u8(a,uint32(l0)+8))
if bd==6{goto x
}
y:y=0
bg= *(*int32)(unsafe.Add(a,_consts[1]))
if bg!=0{b=y
goto a
}
if l1&268435456!=0{goto z
}
Fn13803(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if l1&134217728!=0{goto A
}
*_i32(a,uint32(l0)+8)=2
b=y
a:m.G0=o+16
return b
b:return 0
B:p=0
if l2==p{h=p
goto i
}
bj= *_i32(a,uint32(l2))
q=Fn13251(m,bj,8547686,16)
a=m.M
if q==0{h=p
goto i
}
ai=int32(*_u8(a,uint32(q)+8))
if ai==10{goto C
}
ak=q
al=ai
D:if al&255!=6{h=p
goto i
}
bl= *_i32(a,uint32(ak))
h=bl
i:if h==0{goto E
}
an=Fn13325(m,28081088,h)
a=m.M
if an!=0{ao=an
goto m
}
f=0
n:if f==0{goto F
}
F=0
ax= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(ax)+16)
c=Fn9588(m,f,ax+20,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if c==0{goto G
}
r= *_i32(a,uint32(c))
if r==0{goto d
}
ay= *_i32(a,uint32(r)+16)
if ay==4{goto H
}
K=r
aG=ay
I:if aG!=5{g=K
goto o
}
aH=K+20
aI=8559508
if aH==aI{goto J
}
L=aH
N=aI
aJ=5
K:bE=int32(*_u8(a,uint32(L)))
aK=int32(*_u8(a,uint32(bE)+uint32(_consts[6])))
bF=int32(*_u8(a,uint32(N)))
aL=int32(*_u8(a,uint32(bF)+uint32(_consts[6])))
if aK==aL{goto L
}
P=aK-aL
p:if P!=0{goto e
}
M:i= *_i32(a,uint32(c)+12)
if i==0{goto N
}
bK= *_i32(a,uint32(f))
bL=Fn37990(m,bK,8785535)
a=m.M
if bL!=0{goto e
}
aN=0
bM=int32(*_u8(a,uint32(i)+20))
if bM!=91{R=aN
goto q
}
aO= *_i32(a,uint32(i)+16)
bN=int32(*_u8(a,uint32(i+aO+19)))
if bN!=93{R=aN
goto q
}
bO=Fn2362(m,i+21,aO-2,0)
a=m.M
R=bO
q:if R!=0{goto e
}
S= *_i32(a,uint32(c)+12)
T=S+20
U= *_i32(a,uint32(S)+16)
V=T+U
if U!=0{goto O
}
W=V
P:aS=int32(*_u8(a,uint32(T)))
if aS==46{goto Q
}
bQ=Fn37826(m,aS)
a=m.M
if bQ!=0{goto R
}
d=0
c:if d!=0{goto e
}
Fn9589(m,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
Z=0
bX= *(*int32)(unsafe.Add(a,_consts[1]))
if bX!=0{b=Z
goto a
}
if l1&268435456!=0{goto S
}
Fn13803(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
if l1&134217728!=0{goto T
}
*_i32(a,uint32(l0)+8)=2
b=Z
goto a
x:be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+16)
if ba==bf{goto B
}
goto y
z:Fn13803(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
A: *_i32(a,uint32(l0)+8)=1
b=y
goto a
C:aj= *_i32(a,uint32(q))
bk=int32(*_u8(a,uint32(aj)+16))
ak=aj+8
al=bk
goto D
m:bm= *_i32(a,uint32(ao))
f=bm
goto n
E:am=Fn13251(m,28081088,8785535,9)
a=m.M
if am!=0{ao=am
goto m
}
f=0
goto n
F:z=0
A= *(*int32)(unsafe.Add(a,_consts[7]))
if A==z{D=z
goto r
}
B= *_i32(a,uint32(A)+12)
ap=int32(*_u8(a,uint32(B)))
if ap==1{av=B
goto s
}
aq= *_i32(a,uint32(A))
bn=int32(*_u8(a,uint32(aq)+24))
if bn&252==204{goto U
}
C=B
as=ap
V:switch as-1{case 0:av=C
goto s
case 1:goto W
default:D=z
}
r:aw=D
X: *_i32(a,uint32(o))=aw
Fn13880(m,8884489,o)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
E=0
bt= *(*int32)(unsafe.Add(a,_consts[1]))
if bt!=0{b=E
goto a
}
if l1&268435456!=0{goto Y
}
Fn13803(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
if l1&134217728!=0{goto Z
}
*_i32(a,uint32(l0)+8)=2
b=E
goto a
s:br= *_i32(a,uint32(av)+8)
D=br+20
goto r
W:at= *_i32(a,uint32(C)+8)
if at!=0{goto aa
}
au=8749315
ab:aw=au
goto X
U:bo= *(*int32)(unsafe.Add(a,_consts[8]))
bp= *_i32(a,uint32(aq)+16)
ar= *_i32(a,uint32(bo+bp<<2))
bq=int32(*_u8(a,uint32(ar)))
C=ar
as=bq
goto V
aa:au=at+20
goto ab
Y:Fn13803(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
Z: *_i32(a,uint32(l0)+8)=1
b=E
goto a
G:by= *(*int32)(unsafe.Add(a,_consts[1]))
if by!=0{b=F
goto a
}
if l1&268435456!=0{goto ac
}
Fn13803(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if l1&134217728!=0{goto ad
}
*_i32(a,uint32(l0)+8)=2
b=F
goto a
ac:Fn13803(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
ad: *_i32(a,uint32(l0)+8)=1
b=F
goto a
t:cc= *_i32(a,uint32(f))
cd=Fn37990(m,cc,8785535)
a=m.M
if cd!=0{goto j
}
ab= *_i32(a,uint32(c)+4)
if ab!=0{goto ae
}
af:ae= *_i32(a,uint32(c)+8)
if ae==0{goto j
}
a2=0
af= *_i32(a,uint32(ae)+16)
if af==a2{goto ag
}
a3=ae+20
l=a3
a4=a2
ah:ag=1
v=int32(*_i8(a,uint32(l)))
if uint32((v-48)&255)<10{x=ag
goto k
}
if uint32((v|32-97)&255)<26{x=ag
goto k
}
ci=Fn37982(m,9362297,v,17)
a=m.M
if ci!=0{x=ag
goto k
}
w=0
if uint32(af-3)<uint32(a4){n=w
goto f
}
if v!=37{n=w
goto f
}
cj=int32(*_u8(a,uint32(l)+1))
if 9<uint32((cj-48)&255){n=w
goto f
}
ck=int32(*_u8(a,uint32(l)+2))
cl=Fn37837(m,ck)
a=m.M
if cl==0{n=w
goto f
}
x=3
k:a5=l+x
a6=a5-a3
if uint32(a6)<uint32(af){l=a5
a4=a6
goto ah
}
n=1
f:a7=n
ai:if a7!=0{goto j
}
aj:Fn9589(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
ah=0
cn= *(*int32)(unsafe.Add(a,_consts[1]))
if cn!=0{b=ah
goto a
}
if l1&268435456!=0{goto ak
}
Fn13803(m,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if l1&134217728!=0{goto al
}
*_i32(a,uint32(l0)+8)=2
b=ah
goto a
d:Fn9589(m,c)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
aa=0
b9= *(*int32)(unsafe.Add(a,_consts[1]))
if b9!=0{b=aa
goto a
}
if l1&268435456!=0{goto am
}
Fn13803(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if l1&134217728!=0{goto an
}
*_i32(a,uint32(l0)+8)=2
b=aa
goto a
o:b0= *_i32(a,uint32(c)+12)
if b0!=0{goto g
}
b1= *_i32(a,uint32(g)+16)
switch b1-4{case 0:goto ao
default:goto d
case 2:goto ap
}
e:aV= *_i32(a,uint32(c))
if aV==0{goto d
}
g=aV
goto o
H:az=r+20
aA=8688729
if az==aA{goto aq
}
G=az
H=aA
aB=4
ar:bB=int32(*_u8(a,uint32(G)))
aC=int32(*_u8(a,uint32(bB)+uint32(_consts[6])))
bC=int32(*_u8(a,uint32(H)))
aD=int32(*_u8(a,uint32(bC)+uint32(_consts[6])))
if aC==aD{goto as
}
J=aC-aD
u:if J==0{goto M
}
aF= *_i32(a,uint32(c))
bD= *_i32(a,uint32(aF)+16)
K=aF
aG=bD
goto I
aq:J=0
goto u
at:J=0
goto u
as:I=1
aE=aB-I
if aE!=0{G=G+I
H=H+I
aB=aE
goto ar
}
goto at
J:P=0
goto p
au:P=0
goto p
L:O=1
aM=aJ-O
if aM!=0{L=L+O
N=N+O
aJ=aM
goto K
}
goto au
N:Fn9589(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
Q=0
bH= *(*int32)(unsafe.Add(a,_consts[1]))
if bH!=0{b=Q
goto a
}
if l1&268435456!=0{goto av
}
Fn13803(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
if l1&134217728!=0{goto aw
}
*_i32(a,uint32(l0)+8)=2
b=Q
goto a
av:Fn13803(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
aw: *_i32(a,uint32(l0)+8)=1
b=Q
goto a
O:aP=V-1
aQ=int32(*_u8(a,uint32(aP)))
bP=base.B2i32(aQ==46)
if 253<uint32(U-bP){goto ax
}
if aQ==46{goto ay
}
aR=V
az:W=aR
goto P
ax:d=0
goto c
ay:aR=aP
goto az
Q:d=0
goto c
R:if uint32(W)<=uint32(T){goto aA
}
e=S+21
X=1
aB:Y=int32(*_u8(a,uint32(e-1)))
if Y==46{goto aC
}
if 63<uint32(X&255){goto aD
}
if Y==45{goto aE
}
aF:bV=Fn37826(m,Y)
a=m.M
if bV!=0{goto v
}
d=0
goto c
aA:d=1
goto c
aG:d=1
goto c
w:if e!=W{e=e+1
X=aU
goto aB
}
goto aG
aC:aT=int32(*_u8(a,uint32(e)))
if aT==46{goto aH
}
bR=int32(*_u8(a,uint32(e-2)))
bS=Fn37826(m,bR)
a=m.M
if bS==0{goto aI
}
bT=Fn37826(m,aT)
a=m.M
if bT!=0{aU=1
goto w
}
d=0
goto c
aH:d=0
goto c
aI:d=0
goto c
aD:d=0
goto c
v:aU=X+1
goto w
aE:bU=int32(*_u8(a,uint32(e)))
if bU!=0{goto v
}
goto aF
S:Fn13803(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
T: *_i32(a,uint32(l0)+8)=1
b=Z
goto a
g:if l1&262144!=0{goto aJ
}
aK:if l1&524288==0{goto t
}
b7= *_i32(a,uint32(c)+28)
if b7!=0{goto t
}
goto d
ao:b4= *_i32(a,uint32(g)+20)
if b4==1937204590{goto g
}
b5= *_i32(a,uint32(g)+20)
if b5!=1701603686{goto d
}
goto g
ap:b2= *_i32(a,uint32(g)+20)
b3=int32(*_u16(a,uint32(g+24)))
if b2^1818845549|(b3^28532)==0{goto g
}
goto d
aJ:b6= *_i32(a,uint32(c)+24)
if b6==0{goto d
}
goto aK
am:Fn13803(m,l0)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
an: *_i32(a,uint32(l0)+8)=1
b=aa
goto a
j:Fn9589(m,c)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
b=0
goto a
ae:aW=0
ac= *_i32(a,uint32(ab)+16)
if ac==aW{goto aL
}
aX=ab+20
j=aX
aY=aW
aM:ad=1
s=int32(*_i8(a,uint32(j)))
if uint32((s-48)&255)<10{u=ad
goto l
}
if uint32((s|32-97)&255)<26{u=ad
goto l
}
ce=Fn37982(m,9362297,s,17)
a=m.M
if ce!=0{u=ad
goto l
}
t=0
if uint32(ac-3)<uint32(aY){k=t
goto h
}
if s!=37{k=t
goto h
}
cf=int32(*_u8(a,uint32(j)+1))
if 9<uint32((cf-48)&255){k=t
goto h
}
cg=int32(*_u8(a,uint32(j)+2))
ch=Fn37837(m,cg)
a=m.M
if ch==0{k=t
goto h
}
u=3
l:aZ=j+u
a0=aZ-aX
if uint32(a0)<uint32(ac){j=aZ
aY=a0
goto aM
}
k=1
h:a1=k
aN:if a1==0{goto aj
}
goto af
aL:a1=1
goto aN
ag:a7=1
goto ai
ak:Fn13803(m,l0)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
al: *_i32(a,uint32(l0)+8)=1
b=ah
goto a
}
func Fn2374(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,h,d,W,X,Y,Z,aa,ab,b,ac,ad,ae,af,ag,ah int32
var ai,aj,i,ak,al,am,an,ao,ap,s,t,u,v,aq,ar,as int32
var w,x,at,au,av,aw,ax,ay,j,az,y,aA,aB,aC,z,aD int32
var aE,aF,aG,A,B,aH,aI,aJ,aK,aL,C,aM,f,aN,D,E int32
var l,aO,aP,aQ,F,G,H,aR,aS,I,n,aT,aU,aV,J,K int32
var L,aW,aX,N,aY,aZ,a0,p,e,O,a1,a2,P,Q,a3,a4 int32
var a5,q,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,o,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,k,bq,br,bs,bt,R,S,T,U int32
var bu,bv,bw,r,V,bx,by,bz,bA,bB,c,bC,bD int32
var bE int64
_,_,_,_,_,_=ad,aB,aE,aJ,a8,bd
g=0
h=m.G0
d=h+ -64
m.G0=d
W= *_i32(a,uint32(l0)+28)
X= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(d)+20)=X
*_i32(a,uint32(h+-32))=h+ -12
*_i32(a,uint32(h+-28))=h+ -20
*_i32(a,uint32(d)+16)=h+ -4
*_i32(a,uint32(d)+24)=h+ -8
*_i32(a,uint32(d)+28)=h+ -16
Y=Fn11538(m,W,8549569,h+-48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto e
}
aa= *_i32(a,uint32(d)+60)
ab= *_i32(a,uint32(aa))
b= *_i32(a,uint32(ab-8))
if b==0{goto m
}
af= *_i32(a,uint32(d)+56)
ag= *_i32(a,uint32(d)+48)
ah= *_i32(a,uint32(d)+52)
ai= *_i32(a,uint32(d)+44)
aj=m.G0
i=aj-16
m.G0=i
if b==0{c=g
goto b
}
ak=int32(*_u8(a,uint32(b)+uint32(_consts[10])))
if ak!=1{goto d
}
al=int32(*_u8(a,uint32(b)+uint32(_consts[11])))
if al!=0{goto d
}
am=Fn2415(m,b,9272815,4,9213163,3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{c=g
goto b
}
*_i32(a,uint32(b)+144)=0
ao=Fn2408(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=g
goto b
}
s=b+148
n:t=int32(*_u8(a,uint32(s)))
if 9<uint32((t-48)&255){goto f
}
u=int32(*_u8(a,uint32(b)+149))
if 9<uint32((u-48)&255){goto f
}
v=int32(*_u8(a,uint32(b)+150))
if 9<uint32((v-48)&255){goto f
}
aq=int32(*_u8(a,uint32(b)+151))
if aq==32{goto o
}
f:ar=Fn2408(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto n
}
c=g
b:m.G0=i+16
if c==0{goto p
}
*_i32(a,uint32(l1)+8)=3
e:m.G0=d- -64
return
a:return
m:ac= *(*int32)(unsafe.Add(a,_consts[12]))
ad=Fn11970(m,ac,9048492,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
d:k=0
bq=Fn2415(m,b,9231825,4,af,ag)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{c=k
goto b
}
*_i32(a,uint32(b)+144)=0
bs=Fn2408(m,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{c=k
goto b
}
R=b+148
q:S=int32(*_u8(a,uint32(R)))
if 9<uint32((S-48)&255){goto g
}
T=int32(*_u8(a,uint32(b)+149))
if 9<uint32((T-48)&255){goto g
}
U=int32(*_u8(a,uint32(b)+150))
if 9<uint32((U-48)&255){goto g
}
bu=int32(*_u8(a,uint32(b)+151))
if bu==32{goto r
}
g:bv=Fn2408(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto q
}
c=k
goto b
o:w=t*100+u*10+v-5328
*_i32(a,uint32(b)+144)=w
base.MemoryCopy(m,s,b+152,int32(4092))
x= *_i32(a,uint32(b)+uint32(_consts[13]))
if x!=0{goto s
}
t:if w!=234{goto u
}
v:j=Fn16470(m,24108600)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if j==0{goto w
}
bE= *_i64(a,uint32(j)+192)
*_i64(a,uint32(j)+192)=bE| -2147483568
aB=Fn16463(m,j,44,771,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(j)+56)=1593
z=Fn16426(m,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[14]))=z
aE=Fn16492(m,z,0,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn16427(m,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
A= *_i32(a,uint32(b)+uint32(_consts[14]))
if A==0{goto x
}
aI= *_i32(a,uint32(b))
aJ=Fn16441(m,A,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
y:aL= *_i32(a,uint32(b)+uint32(_consts[14]))
C=Fn16451(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f= *_i32(a,uint32(b)+uint32(_consts[14]))
if f!=0{goto z
}
e=base.B2i32(C<=0)
c:O=2
if uint32(O)<=uint32(e-O){goto A
}
a1= *_i32(a,uint32(b))
a2=0
*_u16(a,uint32(i)+14)=uint16(a2)
P=2
if e==P{goto B
}
Q=P
C: *_u16(a,uint32(i)+12)=uint16(Q)
*_i32(a,uint32(i)+8)=a1
a3=Fn14047(m,i+8,1,300)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<=0{goto h
}
a5=int32(*_i16(a,uint32(i)+14))
if 0<a5{goto y
}
h:bf=1
*_u8(a,uint32(b)+uint32(_consts[11]))=uint8(bf)
bg=int32(*_u8(a,uint32(b)+uint32(_consts[15])))
if bg!=0{goto d
}
o=0
bh=Fn2415(m,b,9166236,4,9436744,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{c=o
goto b
}
bj=Fn2409(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{c=o
goto b
}
bl=Fn2415(m,b,9186838,4,9240643,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{c=o
goto b
}
bn=Fn2409(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{c=o
goto b
}
bp= *_i32(a,uint32(b)+144)
*_u8(a,uint32(b)+uint32(_consts[16]))=uint8(base.B2i32(uint32(bp-200)<100))
goto d
s: *_i32(a,uint32(b)+uint32(_consts[13]))=x-4
goto t
u:at=Fn2415(m,b,9272815,4,9256496,3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{c=g
goto b
}
av=Fn2409(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{c=g
goto b
}
ax= *_i32(a,uint32(b)+144)
if ax!=334{c=g
goto b
}
ay=257
*_u16(a,uint32(b)+uint32(_consts[16]))=uint16(ay)
goto v
w:y=0
Fn10898(m,y,2,8450000,y)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=g
goto b
x:B=0
Fn10898(m,B,2,8948920,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=g
goto b
D:bc= *_i32(a,uint32(b)+uint32(_consts[14]))
bd=Fn16462(m,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto h
E:q=0
Fn10898(m,q,2,9062868,q)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+uint32(_consts[14]))
a8=Fn16462(m,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+uint32(_consts[14]))
Fn16430(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c=q
goto b
z:if 0<C{p=0
goto i
}
aN= *_i32(a,uint32(f))
if aN!=0{goto F
}
D= *_i32(a,uint32(f)+124)
switch D-1{case 0:p=D
goto i
case 1:goto j
default:}
E= *_i32(a,uint32(f)+52)
if E==3{goto G
}
I=E
H:if I==2{goto I
}
J:aX= *_i32(a,uint32(f)+52)
N=aX-4
if uint32(N)<5{goto K
}
k:aY=int32(*_u8(a,uint32(f)+72))
if aY&2==0{goto j
}
aZ= *_i32(a,uint32(f)+304)
if aZ!=0{goto j
}
e=6
goto c
i:e=p
goto c
F:e=1
goto c
K:a0=int32(*_u8(a,uint32(N)+uint32(_consts[17])))
p=a0
goto i
j:e=5
goto c
G:l= *_i32(a,uint32(f)+40)
aO=Fn17203(m,l,1)
a=m.M
if aO!=0{goto L
}
aP=Fn17203(m,l,2)
a=m.M
if aP!=0{goto M
}
aQ=Fn17203(m,l,4)
a=m.M
if aQ!=0{goto N
}
aR= *_i32(a,uint32(f))
if aR!=0{goto k
}
aS= *_i32(a,uint32(f)+52)
I=aS
goto H
L:e=2
goto c
M:e=3
goto c
N:F= *_i32(a,uint32(l)+32)
if F==3{goto O
}
G=5
P:if F==2{goto Q
}
H=G
R:e=H
goto c
O:G=8
goto P
Q:H=7
goto R
I:n= *_i32(a,uint32(f)+44)
aT=Fn17203(m,n,2)
a=m.M
if aT!=0{goto S
}
aU=Fn17203(m,n,1)
a=m.M
if aU!=0{goto T
}
aV=Fn17203(m,n,4)
a=m.M
if aV!=0{goto U
}
aW= *_i32(a,uint32(f))
if aW!=0{goto k
}
goto J
S:e=3
goto c
T:e=2
goto c
U:J= *_i32(a,uint32(n)+32)
if J==3{goto V
}
K=5
W:if J==2{goto X
}
L=K
Y:e=L
goto c
V:K=8
goto W
X:L=7
goto Y
A:switch e{case 0:goto h
default:goto E
case 6:goto D
}
B:Q=513
goto C
r:r=S*100+T*10+U-5328
*_i32(a,uint32(b)+144)=r
base.MemoryCopy(m,R,b+152,int32(4092))
V= *_i32(a,uint32(b)+uint32(_consts[13]))
if V!=0{goto Z
}
aa:if r==230{goto ab
}
if r!=331{c=k
goto b
}
bx=Fn2415(m,b,9208304,4,ah,ai)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{c=k
goto b
}
bz=Fn2409(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{c=k
goto b
}
bB= *_i32(a,uint32(b)+144)
c=base.B2i32(bB==230)
goto b
Z: *_i32(a,uint32(b)+uint32(_consts[13]))=V-4
goto aa
ab:c=1
goto b
p:bC=int32(*_u8(a,uint32(b)+148))
if bC!=0{goto ac
}
l: *_i32(a,uint32(l1)+8)=2
goto e
ac: *_i32(a,uint32(d))=b+148
Fn10898(m,0,2,8635152,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto l
goto l
}
func Fn3047(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,aQ,b,D,aR,E,aS,F,aT,G,d,aU,aV,aW,S,T int32
var U,aX,i,H,aY,V,I,W,u,v,X,aZ,a0,Y,J,Z int32
var K,j,aa,ab,a1,ac,ad,ae,a2,a3,k,a4,a5,w,af,ag int32
var a6,ah,ai,aj,ak,a7,al,n,a8,a9,x,am,an,ba,ao,ap int32
var aq,ar,bb,as,o,bc,bd,y,at,au,be,L,av,bf,N,bg int32
var bh,z,aw,ax,bi,O,ay,P,bj,bk,e,p,q,A,B,az int32
var aA,bl,aB,bm,aC,bn,bo,f,bp,aD,c,g,bq,br,bs,r int32
var bt,bu,l,bv,aE,aF,aG,aH,bw,bx,Q,aI,by,C,bz,aJ int32
var bA,bB,aK,bC,aL,bD,bE,aM,bF int32
var aN,bG,bH,R,bI,bJ,bK,s,t,aO,aP int64
_=bG
h=0
aQ=m.G0
b=aQ-80
m.G0=b
*_i32(a,uint32(b)+76)=h
*_i32(a,uint32(b)+72)=h
*_i32(a,uint32(b)+68)=h
*_i64(a,uint32(b)+56)=0
D= *(*int32)(unsafe.Add(a,_consts[18]))
if D!=0{goto p
}
q:E= *(*int32)(unsafe.Add(a,_consts[19]))
if E!=0{goto r
}
s:F= *(*int32)(unsafe.Add(a,_consts[20]))
if F!=0{goto t
}
u:G=9370927
f:d=G
v:aU= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+68
*_i32(a,uint32(b)+36)=b+72
*_i32(a,uint32(b)+32)=b+76
aV=Fn11538(m,aU,9140603,b+32)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV== -1{goto b
}
S=9836296
T= *_i32(a,uint32(b)+68)
if T==0{goto w
}
U= *_i32(a,uint32(T))
aX= *(*int32)(unsafe.Add(a,_consts[21]))
i= *_i32(a,uint32(aX)+128)
aN= *_i64(a,uint32(i)+8)
if aN==0{goto x
}
R=aN
y:H= *_i32(a,uint32(U)+16)
aY= *_i32(a,uint32(U)+12)
V= *_i32(a,uint32(H+(aY|base.I32_wrap_i64(R))<<2))
if V== -1{goto z
}
I=V+H
W= *_i32(a,uint32(I)+24)
if W==i{K=I
goto g
}
u=I
v=W
A:bI= *_i64(a,uint32(u)+16)
if bI!=R{goto c
}
if v==0{goto c
}
X= *_i32(a,uint32(v)+16)
aZ= *_i32(a,uint32(i)+16)
if X!=aZ{goto c
}
a0=Fn37983(m,v+20,i+20,X)
a=m.M
if a0==0{K=u
goto g
}
c:Y= *_i32(a,uint32(u)+12)
if Y== -1{goto B
}
J=Y+H
Z= *_i32(a,uint32(J)+24)
if Z!=i{u=J
v=Z
goto A
}
K=J
g:j=K
h:if j==0{k=h
goto d
}
aa=int32(*_u8(a,uint32(j)+8))
if aa==10{goto C
}
ac=j
ad=aa
D:if ad&255!=6{k=h
goto d
}
ae= *_i32(a,uint32(ac))
a2= *_i32(a,uint32(ae)+16)
if a2==0{k=h
goto d
}
a3=int32(*_u8(a,uint32(ae)+20))
k=base.B2i32((a3-81)&223==0)
d:a4= *_i32(a,uint32(b)+68)
a5= *_i32(a,uint32(a4))
w=Fn13251(m,a5,8506342,13)
a=m.M
if w==0{n=d
goto i
}
af=int32(*_u8(a,uint32(w)+8))
if af==10{goto E
}
ah=w
ai=af
F:if ai&255!=6{n=d
goto i
}
aj= *_i32(a,uint32(ah))
ak= *_i32(a,uint32(aj)+16)
if 64<=uint32(ak){goto G
}
if ak!=0{goto H
}
al=d
I:n=al
i:a8= *_i32(a,uint32(b)+68)
a9= *_i32(a,uint32(a8))
x=Fn13251(m,a9,8506327,14)
a=m.M
if x==0{o=d
goto j
}
am=int32(*_u8(a,uint32(x)+8))
if am==10{goto J
}
ao=x
ap=am
K:if ap&255!=6{o=d
goto j
}
aq= *_i32(a,uint32(ao))
ar= *_i32(a,uint32(aq)+16)
if 64<=uint32(ar){goto L
}
if ar!=0{goto M
}
as=d
N:o=as
j:bc= *_i32(a,uint32(b)+68)
bd= *_i32(a,uint32(bc))
y=Fn13251(m,bd,8824056,11)
a=m.M
if y==0{s=76
goto k
}
at=int32(*_u8(a,uint32(y)+8))
if at==10{goto O
}
L=y
av=at
P:if av&255==4{goto Q
}
bK=Fn13641(m,L,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
s=bK
k:N=0
bg= *_i32(a,uint32(b)+68)
bh= *_i32(a,uint32(bg))
z=Fn13251(m,bh,8558239,16)
a=m.M
if z==N{e=N
p=o
q=n
A=S
B=k
t=s
goto e
}
aw=int32(*_u8(a,uint32(z)+8))
if aw==10{goto R
}
O=z
ay=aw
S:if ay&255!=6{goto T
}
bk= *_i32(a,uint32(O))
e=N
p=o
q=n
A=bk+20
B=k
t=s
e:az= *_i32(a,uint32(b)+76)
aA=20
bl= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(b)+72)
bm= *_i32(a,uint32(aB)+16)
aO=4026531840
if aO<=t{goto U
}
aP=t
V:aC=Fn3048(m,b+56,az+aA,bl,aB+aA,bm,base.I32_wrap_i64(aP),A,B,p,q)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn3040(m,aC,p,q)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
f= *_i32(a,uint32(b)+56)
if aC==0{goto W
}
if f!=0{goto X
}
Y: *_i32(a,uint32(b)+60)=0
aL=2
Z: *_i32(a,uint32(l1)+8)=aL
if e==0{goto b
}
bD=int32(*_u8(a,uint32(e)+4))
if bD&64!=0{goto b
}
bE= *_i32(a,uint32(e))
aM=bE-1
*_i32(a,uint32(e))=aM
if aM!=0{goto b
}
Fn11415(m,e)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
b:m.G0=b+80
return
p:aR=int32(*_u8(a,uint32(D)))
if aR!=0{d=D
goto v
}
goto q
r:aS=int32(*_u8(a,uint32(E)))
if aS!=0{G=E
goto f
}
goto s
t:aT=int32(*_u8(a,uint32(F)))
if aT!=0{G=F
goto f
}
goto u
a:return
w:e=0
p=d
q=d
A=S
B=h
t=76
goto e
x:bG=Fn13772(m,i)
a=m.M
bH= *_i64(a,uint32(i)+8)
R=bH
goto y
z:j=0
goto h
B:j=0
goto h
C:ab= *_i32(a,uint32(j))
a1=int32(*_u8(a,uint32(ab)+16))
ac=ab+8
ad=a1
goto D
E:ag= *_i32(a,uint32(w))
a6=int32(*_u8(a,uint32(ag)+16))
ah=ag+8
ai=a6
goto F
G: *_i32(a,uint32(b)+16)=64
Fn10898(m,0,2,8553942,b+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
H:al=aj+20
goto I
J:an= *_i32(a,uint32(x))
ba=int32(*_u8(a,uint32(an)+16))
ao=an+8
ap=ba
goto K
L: *_i32(a,uint32(b))=64
Fn10898(m,0,2,8553942,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
M:as=aq+20
goto N
O:au= *_i32(a,uint32(y))
be=int32(*_u8(a,uint32(au)+16))
L=au+8
av=be
goto P
Q:bJ= *_i64(a,uint32(L))
s=bJ
goto k
R:ax= *_i32(a,uint32(z))
bi=int32(*_u8(a,uint32(ax)+16))
O=ax+8
ay=bi
goto S
T:P=Fn13649(m,O)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if P==0{goto b
}
e=P
p=o
q=n
A=P+20
B=k
t=s
goto e
U:aP=aO
goto V
W:if f!=0{goto aa
}
by= *(*int32)(unsafe.Add(a,_consts[22]))
C=by
l: *_i32(a,uint32(l1))=C
bz=int32(*_u8(a,uint32(C)+4))
if bz&64!=0{goto ab
}
aJ=262
ac:aL=aJ
goto Z
aa:bp= *_i32(a,uint32(f)+16)
aD=0
*_u8(a,uint32(f+bp)+20)=uint8(aD)
c= *_i32(a,uint32(b)+56)
if c!=0{goto ad
}
aI=aD
ae: *_i32(a,uint32(b)+56)=0
C=aI
goto l
ad:g= *_i32(a,uint32(c)+16)
bq= *_i32(a,uint32(b)+60)
if uint32(bq)<=uint32(g){goto af
}
br=int32(*_u8(a,uint32(c)+4))
if br&64!=0{goto m
}
bs= *_i32(a,uint32(c))
if bs!=1{goto m
}
r=Fn11467(m,c,1,g,24)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i64(a,uint32(r)+8)=0
*_i32(a,uint32(r)+16)=g
bu= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=bu& -513
Q=r
n: *_i32(a,uint32(b)+60)=g
aI=Q
goto ae
af: *_i32(a,uint32(b)+56)=0
C=c
goto l
m:l=Fn11462(m,(g+28)&-8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l)+16)=g
*_i64(a,uint32(l))=94489280513
*_i64(a,uint32(l)+8)=0
aE= *_i32(a,uint32(c)+16)
if uint32(g)<uint32(aE){goto ag
}
aF=aE
ah:aG=aF+1
if aG!=0{goto ai
}
aj:bw=int32(*_u8(a,uint32(c)+4))
if bw&64!=0{Q=l
goto n
}
bx= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bx-1
Q=l
goto n
ag:aF=g
goto ah
ai:aH=20
base.MemoryCopy(m,l+aH,c+aH,aG)
goto aj
ab:aJ=6
goto ac
X:bA=int32(*_u8(a,uint32(f)+4))
if bA&64!=0{goto o
}
bB= *_i32(a,uint32(f))
aK=bB-1
*_i32(a,uint32(f))=aK
if aK!=0{goto o
}
Fn11415(m,f)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
o: *_i32(a,uint32(b)+56)=0
goto Y
}
func Fn3803(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var j,Y,k,h,Z,aa,ab,ac,ad,ae,l,af,x,y,a9,ag int64
var ba,z,ah,A,ai,aj,B,C,ak,e,al,n,am,an,ao,ap int64
var aq,o,D,ar,as,at,au,av,p,aw,ax,ay,az,E,aA,aB int64
var aC,F,G,aD,q,aE,H,I,aF,J,aG,aH,aI int64
var bb,c,aJ,i,bc,K,r,b,L,aK,s,bd,N,O,aL,P int32
var t,aM,Q,aN,aO,be,aP,aQ,f,bf,aR,aS,aT,R,aU,bg int32
var S,bh,bi,aV,aW,aX,aY,bj,aZ,a0,bk,T,a1,a2,U,u int32
var a3,a4,v,a5,a6,a7,g,V,W,a8,w,X int32
var d float64
j=0
bb=m.G0
c=bb-32
m.G0=c
aJ=l0+l1
if l1==0{r=l0
b=l0
goto b
}
i=l0
h:bc=int32(*_u8(a,uint32(i)))
if bc!=48{r=i
b=i
goto b
}
K=i+1
if uint32(K)<uint32(aJ){i=K
goto h
}
r=K
b=l0
b:L=aJ-r
aK=b+L-1
if L<2{O=aK
goto c
}
s=aK
i:bd=int32(*_u8(a,uint32(s)))
if bd!=48{O=s
goto c
}
N=s-1
if uint32(b)<uint32(N){s=N
goto i
}
O=N
c:aL=O-b
P=aL+1
if P==0{d=float64(0)
goto a
}
t=l2+L
if 309<t{d=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
}
if t< -323{d=float64(0)
goto a
}
aM=2
Y=j
Q=0
aN=(l1+l2+l0)<<(uint(aM)%32)-r<<(uint(aM)%32)-4
j:aO=Q+b
be=int32(*_u8(a,uint32(aO)))
k=Y*10+base.I64_extend_i32_u(be-48)&255
aP=aN-4
aQ=1
f=Q+aQ
if uint32(b+P)<=uint32(aO+aQ){goto k
}
if uint64(k)<1844674407370955161{Y=k
Q=f
aN=aP
goto j
}
k:if f!=P{goto l
}
h=k
Z=j
m:aR=t-f
if h==0{goto n
}
if h<0{l=j
goto d
}
aa=j
ab=h
o:ac=1
ad=aa+ac
ae=ab<<(uint(ac)%64)
if 0<=ae{aa=ad
ab=ae
goto o
}
l=ad
d:if aR< -348{d=float64(0)
goto a
}
af=l&4294967295
x=Z<<(uint(af)%64)
y=h<<(uint(af)%64)
aS=base.I32_wrap_i64(l)
aT=8
R=c+aT
aU=0
*_i32(a,uint32(R)+12)=aU
bg=base.I32_div_s(aR+348,aT)
S=bg<<4
bh=int32(*_i16(a,uint32(S)+uint32(_consts[23])))
*_i32(a,uint32(R)+8)=bh
a9= *_i64(a,uint32(S)+uint32(_consts[24]))
*_i64(a,uint32(R))=a9
bi=int32(*_i16(a,uint32(S)+uint32(_consts[25])))
*_i32(a,uint32(c+28))=bi
ag= *_i64(a,uint32(c)+8)
aV= *_i32(a,uint32(c)+28)
aW=t-aV
if f==aW{goto p
}
aX=aW-f
if uint32(aX)<=7{goto q
}
aZ=aU
z=0
r:if 18-aL<aX{goto s
}
ah=x
t:A=32
ai=z*(y&4294967295)
aj=2147483648
B=z*int64(uint64(y)>>(uint(A)%64))+int64(uint64(ai)>>(uint(A)%64))+int64(uint64(ai&aj+aj)>>(uint(A)%64))
C=ah
a0=aZ-aS- -64
u:bk= *_i32(a,uint32(c)+16)
if C==0{goto v
}
ak=9
w:e=32
al=int64(uint64(B)>>(uint(e)%64))
n=4294967295
am=ag&n
an=al*am
ao=int64(uint64(ag)>>(uint(e)%64))
ap=B&n
aq=ap*ao
o=int64(uint64(an)>>(uint(e)%64))+al*ao+int64(uint64(aq)>>(uint(e)%64))+int64(uint64(an&n+int64(uint64(ap*am)>>(uint(e)%64))+aq&n+2147483648)>>(uint(e)%64))
if o==0{goto x
}
D=0
if o<D{p=D
goto e
}
ar=D
as=o
y:at=1
au=ar+at
av=as<<(uint(at)%64)
if 0<=av{ar=au
as=av
goto y
}
p=au
e:aw=p&4294967295
ax=(ak+C)<<(uint(aw)%64)
ay=o<<(uint(aw)%64)
T=a0+bk-base.I32_wrap_i64(p)
a1=T+1202
if uint32(a1)<=uint32(T+128){goto z
}
a2=0
A:U=T- -64
if-1086<U{goto B
}
u=a2
C:if 3<uint32(u){goto D
}
a3=4-u
az=base.I64_extend_i32_u(a3)
a4=a3+U
E=int64(uint64(ay)>>(uint(az)%64))
aA=ax>>(uint(az)%64)+9
v=60
E:a5=v+a4
aB=base.I64_extend_i32_u(v)
aC= -1
F=int64(uint64(E)>>(uint(aB)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(v-1))%64)+aA)<=uint64(E&(aC<<(uint(aB)%64)^aC)<<3)))
if 9007199254740992<=uint64(F){goto F
}
q=F
g=a5
G:if 971<g{d=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
}
if g< -1074{d=float64(0)
goto a
}
aE=q&4503599627370496
if g== -1074{goto f
}
if aE!=0{goto f
}
H=q
V=g
H:W=V-1
I=H<<1
aF=H&2251799813685248
a8=base.B2i32(aF==0)
if V< -1072{w=W
J=I
X=a8
goto g
}
if aF==0{H=I
V=W
goto H
}
w=W
J=I
X=a8
g:aG=base.I64_extend_i32_u(w+1075)<<52
if X&1!=0{goto I
}
aH=aG
J:if w== -1074{goto K
}
aI=aG
L:d=base.F64_reinterpret_i64(J&4503599627370495|aI)
a:m.G0=c+32
return d
l:bf=int32(*_u8(a,uint32(f+b)))
h=k+base.I64_extend_i32_u(base.B2i32(52<uint32(bf)))
Z=4
goto m
n:l=64
goto d
p:B=y
C=x
a0=0-aS
goto u
q:aY=aP-aV<<2
ba=int64(*_u32(a,uint32(aY)+uint32(_consts[26])))
bj= *_i32(a,uint32(aY)+uint32(_consts[27]))
aZ=bj
z=ba
goto r
s:ah=x+4
goto t
v:ak=8
goto w
x:p=64
goto e
z:a2=a1
goto A
B:u=53
goto C
D:a4=U
E=ay
aA=ax
v=64-u
goto E
F:G=F
a6=a5
M:a7=a6+1
aD=int64(uint64(G)>>1)
if 18014398509481983<uint64(G){G=aD
a6=a7
goto M
}
q=aD
g=a7
goto G
f:w=g
J=q
X=base.B2i32(aE==0)
goto g
I:aH=0
goto J
K:aI=aH
goto L
}
func Fn3952(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,H,I,at,n,J,au,K,L,N,O,av,aw,ax,o,p int32
var q,i,r,ay,az,aA,s,t,u,v,w,x,j,b,f,k int32
var d,l,P,Q,aB,g,e,y,z,h,R,aC,S,T,U,aD int32
var aE,aF,V,aG,W,aH,A,X,Y,aI,Z,aa,ab,ac,aJ,aK int32
var aL,ad,ae,af,ag,ah,ai,aM,aN,aO,aj,B,ak,al,am,an int32
var aP,aQ,aR,aS,ao,ap,aT,aq,C,aU,ar,aV,D,E,F,as int32
var G int32
c=0
*_i32(a,uint32(l0)+36)=c
H=int32(*_u8(a,uint32(l0)+40))
if H!=0{goto j
}
k:s=c
t=c
u=c
v=c
w=c
x=0
d:j=x
b=s
f=H
k=t
d=u
l=v
P=w
b:switch j{case 0:goto l
case 1:goto m
default:}
Y=f&255-161
if uint32(Y)<=93{goto n
}
o:if 0<=base.I32_extend8_s(l){goto p
}
q:Z= *_i32(a,uint32(l0)+16)
if Z==0{goto r
}
aa= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(aa+b){goto s
}
ac=aa<<2
if ac!=0{goto t
}
u:aK= *_i32(a,uint32(l0)+12)
aL= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aK+aL
a:j=0
goto b
c:return G
e:as=14
*_i32(a,uint32(l0)+36)=as
G=as
goto c
v:o= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(o){goto e
}
p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(p){goto w
}
i=1
*_i32(a,uint32(l1))=o+i
r=int32(*_u8(a,uint32(o)))
ay=0
*_u8(a,uint32(l0)+40)=uint8(ay)
az=int32(*_u8(a,uint32(l0)+41))
if az!=i{goto x
}
aA=0
*_u8(a,uint32(l0)+41)=uint8(aA)
s=p
t=q
u=c
v=r
w=i
x=2
goto d
j:I=1
at=int32(*_u8(a,uint32(l0)+33))
if at!=I{goto v
}
n=0
*_u8(a,uint32(l0)+40)=uint8(n)
*_u8(a,uint32(l0)+33)=uint8(n)
J= *_i32(a,uint32(l0)+16)
if J==n{G=I
goto c
}
au= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(l0)+20)
L= *_i32(a,uint32(l0)+12)
if uint32(au)<uint32(K+L){goto y
}
O=K<<2
if O!=0{goto z
}
A:aw= *_i32(a,uint32(l0)+12)
ax= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aw+ax
goto k
y:N=1
*_u8(a,uint32(l0)+40)=uint8(N)
*_u8(a,uint32(l0)+33)=uint8(N)
return 15
z:av= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,av+L<<2,J,O)
goto A
w:return 15
x:s=p
t=q
u=r
v=r
w=i
x=1
goto d
m:ao=d+95
ap=f&255
if ap!=142{goto f
}
if 62<uint32(ao&255){goto f
}
*_i32(a,uint32(l0)+12)=b+1
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aT+b<<2))=d&255+65216
goto a
l:Q= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(Q){goto B
}
aB= *_i32(a,uint32(l0)+12)
g=Q
e=aB
C:y= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(e){G=15
goto c
}
z=g+1
*_i32(a,uint32(l1))=z
h=int32(*_i8(a,uint32(g)))
if 0<=h{goto D
}
if 161<uint32((h+1)&255){goto g
}
if 253<uint32((h+112)&255){goto g
}
S= *_i32(a,uint32(l0)+16)
if S==0{goto E
}
T= *_i32(a,uint32(l0)+20)
if uint32(y)<uint32(T+e){goto F
}
U=T<<2
if U!=0{goto G
}
H:aE= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(l0)+20)
V=aE+aF
*_i32(a,uint32(l0)+12)=V
aG= *_i32(a,uint32(l1))
A=aG
X=V
I:if uint32(A)<uint32(l2){g=A
e=X
goto C
}
return 0
B:return 0
D:R=e+1
*_i32(a,uint32(l0)+12)=R
aC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aC+e<<2))=h
A=z
X=R
goto I
g:if uint32(l2)<=uint32(z){goto J
}
*_i32(a,uint32(l1))=g+2
aH=int32(*_u8(a,uint32(g)+1))
j=1
b=e
f=h
k=y
d=aH
goto b
E:return 1
F: *_i32(a,uint32(l1))=g
return 15
G:aD= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aD+e<<2,S,U)
goto H
J:W=14
*_i32(a,uint32(l0)+36)=W
*_u8(a,uint32(l0)+40)=uint8(h)
return W
K:ad=Y*94+l&255
ae=ad-161
*_i32(a,uint32(l0)+24)=ae
if P==0{aj=27385856
goto h
}
if uint32(ad)<7372{aj=27357008
goto h
}
af= *_i32(a,uint32(l0)+16)
if af==0{goto L
}
ag= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(ag+b){goto M
}
ai=ag<<2
if ai!=0{goto N
}
O:aN= *_i32(a,uint32(l0)+12)
aO= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aN+aO
goto a
n:if 161<uint32((l+1)&255){goto K
}
goto o
p:aI= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aI-1
goto q
r:return 1
s:ab=1
*_u8(a,uint32(l0)+40)=uint8(ab)
*_u8(a,uint32(l0)+33)=uint8(ab)
return 15
t:aJ= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aJ+b<<2,Z,ac)
goto u
h:B= *_i32(a,uint32(aj+ae<<2))
*_i32(a,uint32(l0)+24)=B
if B==2097151{goto P
}
*_i32(a,uint32(l0)+12)=b+1
aS= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aS+b<<2))=B
goto a
L:return 1
M:ah=1
*_u8(a,uint32(l0)+40)=uint8(ah)
*_u8(a,uint32(l0)+33)=uint8(ah)
return 15
N:aM= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aM+b<<2,af,ai)
goto O
P:ak= *_i32(a,uint32(l0)+16)
if ak==0{goto Q
}
al= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(al+b){goto R
}
an=al<<2
if an!=0{goto S
}
T:aQ= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aQ+aR
goto a
Q:return 1
R:am=1
*_u8(a,uint32(l0)+40)=uint8(am)
*_u8(a,uint32(l0)+33)=uint8(am)
return 15
S:aP= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aP+b<<2,ak,an)
goto T
f:aq=0
if ap!=143{D=f
E=aq
F=d
goto i
}
if 93<uint32(ao&255){D=f
E=aq
F=d
goto i
}
C= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(C){goto U
}
ar=1
*_i32(a,uint32(l1))=C+ar
aV=int32(*_u8(a,uint32(C)))
D=d
E=ar
F=aV
i:j=2
f=D
l=F
P=E
goto b
U:aU=1
*_u8(a,uint32(l0)+41)=uint8(aU)
*_u8(a,uint32(l0)+40)=uint8(d)
goto e
}
func Fn4734(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ab,ac,ad,p,v,J,i,g,b,e,o,h,K,w,x,ae int32
var L,q,N,O,r,af,y,s,P,Q,c,z,A,ag,R,B int32
var ah,S,C,ai,T,D,aj,U,E,ak,V,F,al,W,G,am int32
var X,H,an,Y,k,l,Z,ao,aa,n,j,d,f,t,u,I int32
ab=m.G0
ac=m.G4
if ab-ac<65536{goto o
}
ad=m.G0
p=ad-16
m.G0=p
v= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l1))
i=v+J
if J==0{goto e
}
if uint32(l3)<2{goto e
}
g=v
b=l2
p:e=g+1
o=int32(*_u8(a,uint32(g)))
h=base.I32_extend8_s(o)
if 0<=h{goto q
}
if 29<uint32((h+62)&255){goto f
}
if uint32(i)<=uint32(e){goto f
}
K=int32(*_u8(a,uint32(e)))
if K&192==128{goto r
}
*_i32(a,uint32(b))= -1
d=e
f=b
a:t=f+4
if uint32(i)<=uint32(d){u=d
I=t
goto g
}
if uint32(t)<uint32(l2+l3<<2-4){g=d
b=t
goto p
}
u=d
I=t
g: *_i32(a,uint32(l0))=u
*_i32(a,uint32(l1))=i-u
m.G0=p+16
return(I-l2)>>2
o:base.Wasm_trap_unreachable()
for{}
e:u=v
I=l2
goto g
q: *_i32(a,uint32(b))=o
d=e
f=b
goto a
h: *_i32(a,uint32(b))= -1
d=g+2
f=b
goto a
d: *_i32(a,uint32(p)+12)=0
A=int32(*_u16(a,uint32(l4)+4))
if uint32(A)<=uint32(c){goto s
}
t:B=int32(*_u16(a,uint32(l4)+10))
if uint32(B)<=uint32(c){goto u
}
v:C=int32(*_u16(a,uint32(l4)+16))
if uint32(C)<=uint32(c){goto w
}
x:D=int32(*_u16(a,uint32(l4)+22))
if uint32(D)<=uint32(c){goto y
}
z:if l6==4{n=c
j=b
goto b
}
E=int32(*_u16(a,uint32(l4)+28))
if uint32(E)<=uint32(c){goto A
}
B:if l6==5{n=c
j=b
goto b
}
F=int32(*_u16(a,uint32(l4)+34))
if uint32(F)<=uint32(c){goto C
}
D:if l6==6{n=c
j=b
goto b
}
G=int32(*_u16(a,uint32(l4)+40))
if uint32(G)<=uint32(c){goto E
}
F:if l6==7{n=c
j=b
goto b
}
H=int32(*_u16(a,uint32(l4)+46))
if uint32(c)<uint32(H){n=c
j=b
goto b
}
an=int32(*_u16(a,uint32(l4)+44))
Y=int32(*_u16(a,uint32(l4)+42))
if an+(H-Y)<c{n=c
j=b
goto b
}
k=H
l=Y
c:Z=m.T0[l5].(func(*base.Module,int32,int32)int32)(m,c-k+l,p+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto G
}
aa= *_i32(a,uint32(p)+12)
if aa==0{n=Z
j=b
goto b
}
*_i32(a,uint32(b))=aa
n=Z
j=b+4
b: *_i32(a,uint32(j))=n
d=z
f=j
goto a
f:if h&-16== -32{goto H
}
if uint32((h+16)&255)<=4{goto I
}
*_i32(a,uint32(b))= -1
d=e
f=b
goto a
r:c=K&63|o<<6&1984
z=g+2
goto d
J:c=N&63|(q<<6&4032|o<<12&61440)
z=g+3
goto d
H:if i-e<=1{goto K
}
q=int32(*_u8(a,uint32(g)+1))
if q&192!=128{goto i
}
N=int32(*_u8(a,uint32(g)+2))
if base.B2i32(h== -32)&base.B2i32(uint32(q)<160)!=0{goto i
}
if h!= -19{goto j
}
if uint32(q)<160{goto j
}
i: *_i32(a,uint32(b))= -1
d=e
f=b
goto a
K: *_i32(a,uint32(b))= -1
if uint32(i)<=uint32(e){d=e
f=b
goto a
}
w=int32(*_i8(a,uint32(e)))
switch o-224{case 0:goto L
default:case 13:goto M
}
if-65<w{d=e
f=b
goto a
}
k:x=g+2
if uint32(i)<=uint32(x){d=x
f=b
goto a
}
ae=int32(*_i8(a,uint32(g)+2))
if ae< -64{goto N
}
L=x
O:d=L
f=b
goto a
M:if w< -96{goto k
}
d=e
f=b
goto a
L:if w&-32== -96{goto k
}
d=e
f=b
goto a
N:L=g+3
goto O
j:if N&192==128{goto J
}
goto h
I:if i-e<=2{goto P
}
s=int32(*_u8(a,uint32(g)+1))
if s&192!=128{goto l
}
P=int32(*_u8(a,uint32(g)+3))
Q=int32(*_u8(a,uint32(g)+2))
if base.B2i32(h== -16)&base.B2i32(uint32(s)<144)!=0{goto l
}
if h!= -12{goto m
}
if uint32(s)<144{goto m
}
l: *_i32(a,uint32(b))= -1
d=e
f=b
goto a
P: *_i32(a,uint32(b))= -1
if uint32(i)<=uint32(e){d=e
f=b
goto a
}
O=int32(*_u8(a,uint32(e)))
if base.B2i32(h== -16)&base.B2i32(143<uint32(O))!=0{goto n
}
if base.B2i32(h== -12)&base.B2i32(uint32(O&255)<144)!=0{goto n
}
if 2<uint32((h+15)&255){d=e
f=b
goto a
}
n:r=e
Q:af=int32(*_i8(a,uint32(r)))
if-65<af{d=r
f=b
goto a
}
y=r+1
if uint32(y)<uint32(i){r=y
goto Q
}
d=y
f=b
goto a
m:if Q&192!=128{goto h
}
if P&192==128{c=P&63|(Q<<6&4032|(s<<12&258048|o<<18&1835008))
z=g+4
goto d
}
*_i32(a,uint32(b))= -1
d=g+3
f=b
goto a
s:ag=int32(*_u16(a,uint32(l4)+2))
R=int32(*_u16(a,uint32(l4)))
if c<=ag+(A-R){k=A
l=R
goto c
}
goto t
u:ah=int32(*_u16(a,uint32(l4)+8))
S=int32(*_u16(a,uint32(l4)+6))
if c<=ah+(B-S){k=B
l=S
goto c
}
goto v
w:ai=int32(*_u16(a,uint32(l4)+14))
T=int32(*_u16(a,uint32(l4)+12))
if c<=ai+(C-T){k=C
l=T
goto c
}
goto x
y:aj=int32(*_u16(a,uint32(l4)+20))
U=int32(*_u16(a,uint32(l4)+18))
if c<=aj+(D-U){k=D
l=U
goto c
}
goto z
A:ak=int32(*_u16(a,uint32(l4)+26))
V=int32(*_u16(a,uint32(l4)+24))
if c<=ak+(E-V){k=E
l=V
goto c
}
goto B
C:al=int32(*_u16(a,uint32(l4)+32))
W=int32(*_u16(a,uint32(l4)+30))
if c<=al+(F-W){k=F
l=W
goto c
}
goto D
E:am=int32(*_u16(a,uint32(l4)+38))
X=int32(*_u16(a,uint32(l4)+36))
if c<=am+(G-X){k=G
l=X
goto c
}
goto F
G:return 0
}
func Fn4744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a4,a5,J,K,w,n,o,L,N,O,P,Q,R,x,a6,a7 int32
var S,T,a8,h,c,U,y,d,p,V,W,a9,ba,bb,q,bc int32
var bd,X,Y,Z,aa,ab,ac,ad,ae,af,be,ag,ah,bf,ai,z int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,A,B,at,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,r,s,aJ,f int32
var e,C,b,i,bg,aK,aL,aM,bh,D,E,g,F,aN,aO,aP int32
var t,aQ,aR,G,aS,aT,bi,H,I,u,v,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,bj,j,k,l,bk,a3 int32
_=bd
a4=base.I32_div_u_s(l1<<2+8,int32(3))
a5=base.I32_div_u_s(l1+44,int32(45))
J= *_i32(a,uint32(l2)+8)
if J!=0{goto k
}
K=21
l:w=a4+a5<<1+K+4
n= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(l2))
if uint32(n-o)<uint32(w){goto m
}
h=J
c=o
U=n
n:y=int32(uint32(h)>>16)
d=int32(uint32(h)>>8)&255
p=int32(uint32(h)>>1)&127
if h==0{goto o
}
if l3==0{goto b
}
if l1|p|d!=0{goto b
}
bb= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bb-1
return
c:f=aG
e=aH
C=aJ
b=aI
i=p
d:if C!=0{goto p
}
if e==0{goto q
}
g= *_i32(a,uint32(f))
if e==1{goto r
}
t= *_i32(a,uint32(f)+4)
if e==2{goto s
}
bi= *_i32(a,uint32(f)+8)
H=f+12
I=e-3
u=t
v=bi
e:aU=v&63
if aU!=0{goto t
}
aV=96
u: *_u8(a,uint32(b)+3)=uint8(aV)
aW=int32(uint32(g)>>2)&63
if aW!=0{goto v
}
aX=96
w: *_u8(a,uint32(b))=uint8(aX)
aY=int32(uint32(v)>>6)&3|u<<2&60
if aY!=0{goto x
}
aZ=96
y: *_u8(a,uint32(b)+2)=uint8(aZ)
a0=4
a1=int32(uint32(u)>>(uint(a0)%32))&15|g<<(uint(a0)%32)&48
if a1!=0{goto z
}
a2=96
A: *_u8(a,uint32(b)+1)=uint8(a2)
f=H
e=I
C=1
b=b+4
goto d
f:aG=aB
aH=aC
aI=aF
r=aD
s=aE
aJ=1
goto c
g:au=B&63
if au!=0{goto B
}
av=96
C: *_u8(a,uint32(c)+2)=uint8(av)
aw=int32(uint32(B)>>6)&3|A<<2&60
if aw!=0{goto D
}
ax=96
E: *_u8(a,uint32(c)+1)=uint8(ax)
ay=4
az=int32(uint32(A)>>(uint(ay)%32))&15|y<<(uint(ay)%32)
if az!=0{goto F
}
aA=96
G: *_u8(a,uint32(c))=uint8(aA)
aB=as
aC=at
aD=ae
aE=0
aF=c+3
goto f
h:ar=0
as=ap
A=aq
B=ar
at=ar
goto g
i:aG=l0
aH=l1
aI=ao
r=d
s=y
aJ=0
goto c
H: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=o
return
k:K=0
goto l
m:L= *_i32(a,uint32(l2)+24)
N=1
O=n-L-20
P=int32(uint32(O)>>(uint(N)%32))
if uint32(w)<uint32(P){goto I
}
Q=w
J:R=Q+O
x=Fn11479(m,L,N,R,21)
a=m.M
a6=m.ExcPending
if a6!=0{goto K
}
if x==0{goto H
}
a7= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=x
S=20
T=x+S
a8= *_i32(a,uint32(l2)+8)
h=a8
c=T+(o-a7)-S
U=T+R
goto n
I:Q=P
goto J
K:return
o: *_i32(a,uint32(c)+16)=174419297
*_i64(a,uint32(c)+8)=7954883516760601652
*_i64(a,uint32(c))=3904656535517095266
V=45
if uint32(V)<=uint32(l1){goto L
}
W=l1
M:a9=W+32
*_u8(a,uint32(c)+20)=uint8(a9)
ba= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=ba|1
ao=c+21
goto i
L:W=V
goto M
b:q=2
bc=base.I32_div_u_s(p<<(uint(q)%32),int32(3))
bd=base.B2i32(d==q)
if d==q{goto N
}
X= -2
O:if d!=0{goto P
}
Y=0
Q:Z=1
if d==q{goto R
}
aa=2
S:if d!=0{goto T
}
ab=0
U:ac=l1+p+ab
if 45<=uint32(ac){goto V
}
ad=ac+32
W: *_u8(a,uint32(c-bc+Y-Z))=uint8(ad)
if d==0{ao=c
goto i
}
if d==2{goto X
}
ag=0
if l1==ag{goto Y
}
bf= *_i32(a,uint32(l0))
ai=l0+4
z=bf
aj=l1-1
Z:ak=z&63
if ak!=0{goto aa
}
al=96
ab: *_u8(a,uint32(c)+1)=uint8(al)
am=int32(uint32(z)>>6)&3|y<<2
if am!=0{goto ac
}
an=96
ad: *_u8(a,uint32(c))=uint8(an)
aB=ai
aC=aj
aD=ag
aE=0
aF=c+2
goto f
N:X= -1
goto O
P:Y=X
goto Q
R:aa=Z
goto S
T:ab=aa
goto U
V:ad=77
goto W
X:ae=0
if l1==ae{goto ae
}
af= *_i32(a,uint32(l0))
if l1==1{goto af
}
be= *_i32(a,uint32(l0)+4)
as=l0+8
A=af
B=be
at=l1-2
goto g
ae:ap=l0
aq=0
goto h
af:ap=l0+4
aq=af
goto h
Y:ah=0
ai=l0
z=ah
aj=ah
goto Z
aa:al=ak+32
goto ab
ac:an=am+32
goto ad
B:av=au+32
goto C
D:ax=aw+32
goto E
F:aA=az+32
goto G
a: *_i32(a,uint32(l2)+4)=U
*_i32(a,uint32(l2))=j
bk= *_i32(a,uint32(l2)+8)
a3=1
*_i32(a,uint32(l2)+8)=bk&a3|(l<<16&16711680|(k<<8|i<<(uint(a3)%32)))
return
q:if l3==0{j=b
k=r
l=s
goto a
}
if i==0{j=b
k=r
l=s
goto a
}
bj=10
*_u8(a,uint32(b))=uint8(bj)
j=b+1
k=r
l=s
goto a
p:if uint32(i)<42{goto ag
}
bg=10
*_u8(a,uint32(b))=uint8(bg)
aK=0
if l3!=0{goto ah
}
ai:aL=45
if uint32(aL)<=uint32(e){goto aj
}
aM=e
ak:bh=aM+32
*_u8(a,uint32(b)+1)=uint8(bh)
D=b+2
E=aK
j:C=0
b=D
i=E
goto d
ag:D=b
E=i+3
goto j
al:D=b+1
E=aK
goto j
ah:if e==0{goto al
}
goto ai
aj:aM=aL
goto ak
r:F=0
if l3!=0{H=f+4
I=F
u=F
v=F
goto e
}
aN=2
aO=int32(uint32(g)>>(uint(aN)%32))&63
if aO!=0{goto am
}
aP=96
an: *_u8(a,uint32(b))=uint8(aP)
j=b+1
k=aN
l=g&3
goto a
am:aP=aO+32
goto an
s:if l3!=0{goto ao
}
aQ=int32(uint32(g)>>2)&63
if aQ!=0{goto ap
}
aR=96
aq: *_u8(a,uint32(b))=uint8(aR)
G=4
aS=int32(uint32(t)>>(uint(G)%32))&15|g<<(uint(G)%32)&48
if aS!=0{goto ar
}
aT=96
as: *_u8(a,uint32(b)+1)=uint8(aT)
j=b+2
k=G
l=t&15
goto a
ao:H=f+8
I=0
u=t
v=0
goto e
ap:aR=aQ+32
goto aq
ar:aT=aS+32
goto as
t:aV=aU+32
goto u
v:aX=aW+32
goto w
x:aZ=aY+32
goto y
z:a2=a1+32
goto A
}
func Fn4853(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var U,e,y,V,c,W,X,Y,Z,aa,ab,ac,ad,l,ae,af int32
var f,ag,ah,ai,aj,d,ak,al,z,am,an,n,A,ao,B,h int32
var ap,C,aq,ar,o,as,at,au,p,av,aw,ax,D,ay,az,aA int32
var aB,aC,E,aD,aE,aF,g,aG,i,F,q,G,aH,r,aI,H int32
var I,aJ,aK,aL,aM,j,aN,J,s,K,aO,t,aP,L,aQ,N int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,b int32
var a0,a1,O,a2,a3,u,P,a4,a5,Q,a6,a7,v,a8,a9,R int64
var S,ba,bb,k,bc,bd,T,be,bf,w,bg,bh,bi,x int64
_,_,_=aS,aV,aY
U=m.G0
e=U-48
m.G0=e
y= *_i32(a,uint32(l0))
if y==0{goto i
}
V= *_i32(a,uint32(y)+104)
c=V
j:switch l1+1008{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
default:}
if l1!=16{goto s
}
aK=int32(*_u8(a,uint32(l2)+8))
if aK==4{goto t
}
bi=Fn13641(m,l2,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
x=bi
u:aM= *_i32(a,uint32(l0))
j=Fn36443(m,aM,16,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=j
switch j{case 0,15,21,22,24,32:goto v
default:}
J= *_i32(a,uint32(l0))
s=0
if J==s{t=s
goto e
}
K= *_i32(a,uint32(J)+540)
if K==0{t=s
goto e
}
aO= *_i32(a,uint32(K)+24)
t=aO
e: *_i32(a,uint32(l0)+12)=t
if 48<uint32(j){goto w
}
aP= *_i32(a,uint32(j<<2)+uint32(_consts[28]))
L=aP
x: *_i32(a,uint32(e)+16)=L
Fn10898(m,0,2,8624731,e+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
b=0
a:m.G0=e+48
return b
i:c=0
goto j
n:az=int32(*_u8(a,uint32(l2)+8))
if az==4{goto y
}
bd=Fn13641(m,l2,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
T=bd
z: *_i64(a,uint32(c)+32)=T
b=1
goto a
m:aw=int32(*_u8(a,uint32(l2)+8))
if aw==4{goto A
}
bb=Fn13641(m,l2,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
k=bb
B:if k<0{goto C
}
if 65536<=uint64(k){goto D
}
*_i64(a,uint32(c)+40)=k
b=1
goto a
p:at=int32(*_u8(a,uint32(l2)+8))
if at==4{goto E
}
a9=Fn13641(m,l2,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
R=a9
F:S=R-1
if uint64(S)<=4{goto G
}
*_i32(a,uint32(l0)+8)=38
*_i64(a,uint32(c)+8)=1
p=0
Fn10898(m,p,2,9074026,p)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
b=p
goto a
q:af=int32(*_u8(a,uint32(l2)+8))
if af==6{goto H
}
ai=Fn13655(m,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
d=ai
f:ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(d)+16)
if al!=0{goto I
}
z=0
J:am=Fn36450(m,ak,z)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
n= *_i32(a,uint32(d)+4)
A=n&64
if am==33{goto K
}
h=1
if A!=0{b=h
goto a
}
ap= *_i32(a,uint32(d))
C=ap-1
*_i32(a,uint32(d))=C
if C!=0{b=h
goto a
}
if n&128!=0{goto L
}
Fn11415(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
b=h
goto a
k:ac=int32(*_u8(a,uint32(l2)+8))
if ac==4{goto M
}
a7=Fn13641(m,l2,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
v=a7
N:if v<0{goto O
}
*_i64(a,uint32(c)+48)=v
b=1
goto a
l:aa=int32(*_u8(a,uint32(l2)+8))
if aa==4{goto P
}
a5=Fn13641(m,l2,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
Q=a5
Q: *_i64(a,uint32(c)+24)=Q
b=1
goto a
o:Y=int32(*_u8(a,uint32(l2)+8))
if Y==4{goto R
}
a3=Fn13641(m,l2,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
u=a3
S:P=1
if uint64(u-P)<=uint64(P){goto T
}
*_i32(a,uint32(l0)+8)=38
b=0
goto a
r:W=int32(*_u8(a,uint32(l2)+8))
if W==4{goto U
}
a1=Fn13641(m,l2,0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
O=a1
V: *_u8(a,uint32(c)+1)=uint8(base.B2i32(O!=0))
b=1
goto a
U:a0= *_i64(a,uint32(l2))
O=a0
goto V
b:return 0
R:a2= *_i64(a,uint32(l2))
u=a2
goto S
T: *_i64(a,uint32(c)+16)=u
b=1
goto a
P:a4= *_i64(a,uint32(l2))
Q=a4
goto Q
M:a6= *_i64(a,uint32(l2))
v=a6
goto N
O:l=0
Fn10898(m,l,2,9436109,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=l
goto a
H:f= *_i32(a,uint32(l2))
ag=int32(*_u8(a,uint32(f)+4))
if ag&64!=0{d=f
goto f
}
ah= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ah+1
d=f
goto f
I:z=d+20
goto J
c: *_i32(a,uint32(l0)+8)=38
o=0
Fn10898(m,o,2,9073541,o)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
b=o
goto a
W:Fn11415(m,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto c
K:if A!=0{goto c
}
ao= *_i32(a,uint32(d))
B=ao-1
*_i32(a,uint32(d))=B
if B!=0{goto c
}
if n&128==0{goto W
}
Fn38023(m,d)
a=m.M
goto c
L:Fn38023(m,d)
a=m.M
b=h
goto a
E:a8= *_i64(a,uint32(l2))
R=a8
goto F
G:switch base.I32_wrap_i64(S)-1{case 0:goto X
case 1:goto Y
case 2:goto Z
case 3:goto aa
default:}
*_i64(a,uint32(c)+8)=1
b=1
goto a
aa: *_i64(a,uint32(c)+8)=5
b=1
goto a
Z: *_i64(a,uint32(c)+8)=4
b=1
goto a
Y: *_i64(a,uint32(c)+8)=3
b=1
goto a
X: *_i64(a,uint32(c)+8)=2
b=1
goto a
A:ba= *_i64(a,uint32(l2))
k=ba
goto B
C: *_i64(a,uint32(c)+40)= -1
b=1
goto a
D: *_i32(a,uint32(e)+32)=65535
D=0
Fn10898(m,D,2,8447288,e+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
b=D
goto a
y:bc= *_i64(a,uint32(l2))
T=bc
goto z
s:if l1<0{goto g
}
aB=int32(*_u8(a,uint32(l2)+8))
if aB==4{goto ab
}
bf=Fn13641(m,l2,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
w=bf
ac:if 37<uint32(l1){goto g
}
E=1
aD= *_i32(a,uint32(l0))
bg=Fn36448(m,aD,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if bg==w{b=E
goto a
}
aF= *_i32(a,uint32(l0))
g=Fn36443(m,aF,l1,w)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=g
if 33<=uint32(g){i=g
goto d
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(g))%64)))&1==0{i=g
goto d
}
b=E
goto a
d:F= *_i32(a,uint32(l0))
q=0
if F==q{r=q
goto h
}
G= *_i32(a,uint32(F)+540)
if G==0{r=q
goto h
}
aH= *_i32(a,uint32(G)+24)
r=aH
h: *_i32(a,uint32(l0)+12)=r
if 48<uint32(i){goto ad
}
aI= *_i32(a,uint32(i<<2)+uint32(_consts[28]))
H=aI
ae: *_i32(a,uint32(e))=H
I=0
Fn10898(m,I,2,8624731,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
b=I
goto a
g: *_i64(a,uint32(l0)+8)=38
i=38
goto d
ab:be= *_i64(a,uint32(l2))
w=be
goto ac
ad:H=8527166
goto ae
t:bh= *_i64(a,uint32(l2))
x=bh
goto u
v:N=1
if x!=0{b=N
goto a
}
aR= *_i32(a,uint32(l0))
aS=Fn36445(m,aR,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(l0))
aV=Fn36446(m,aU,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
aX= *_i32(a,uint32(l0))
aY=Fn36444(m,aX,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
b=N
goto a
w:L=8527166
goto x
}
func Fn6402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,bF,b,ao,bG,B,bH,bI,ap,aq,bJ,ar,C,bK,bL,as int32
var at,bM,au,av,aw,ax,ay,bN,q,d,bO,e,bP,bQ,az,bR int32
var bS,aA,bT,aB,bU,aC,bV,u,aD,bW,aE,bX,aF,s,aG,bY int32
var aH,c,aI,n,j,o,bZ,b0,k,aJ,aK,aL,v,aM,D,E int32
var aN,b1,aO,b2,aP,F,aQ,G,b3,b4,aR,aS,H,I,aT,b5 int32
var aU,b6,aV,J,aW,K,b7,b8,b9,w,aX,aY,L,N,aZ,ca int32
var a0,cb,a1,O,a2,P,cc,cd,ce,a3,a4,a5,Q,R,a6,cf int32
var a7,cg,a8,S,a9,T,ch,ci,cj,U,ba,bb,bc,V,W,bd int32
var ck,be,cl,bf,X,bg,Y,Z,bh,bi,bj,aa,ab,bk,cm,bl int32
var cn,bm,ac,bn,ad,bo,co,ae,af,bp,bq,ag,ah,br,cp,bs int32
var cq,bt,ai,bu,aj,bv,f,g,h,bw,x,y,z,bx,cr,by int32
var cs,ct,cu,cv,cw,cx,cy,cz,bz,cA,bA,cB,bB,cC,bC,cD int32
var cE,cF,bD,bE,ak,al,am,an,cG,r int32
var A,l,cH,cI,i,t int64
p=0
A=0
bF=m.G0
b=bF-32
m.G0=b
*_i32(a,uint32(b)+24)=p
*_i64(a,uint32(b)+16)=A
ao= *_i32(a,uint32(l0)+28)
if ao&-2!=2{goto v
}
B=l0+48
bH=int32(*_u8(a,uint32(l0)+56))
if bH==6{goto w
}
ap=1
aq=Fn11520(m,B,ap)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if aq==0{bD=B
bE=ap
goto h
}
ar=aq
x:C=l0- -64
bK=int32(*_u8(a,uint32(l0)+72))
if bK==6{goto y
}
as=2
at=Fn11520(m,C,as)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if at==0{bD=C
bE=as
goto h
}
au=at
z:av=0
if ao==2{q=av
goto i
}
aw=l0+80
ax=7
ay=int32(*_u8(a,uint32(l0)+88))
if ay!=ax{goto A
}
bN= *_i32(a,uint32(aw))
q=bN
i:d=Fn6599(m,l1,ar)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
e=Fn6599(m,l1,au)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if l4==0{goto j
}
bQ= *_i32(a,uint32(d)+16)
az=Fn6962(m,d+20,bQ)
a=m.M
*_u16(a,uint32(l4))=uint16(az)
bR= *_i32(a,uint32(e)+16)
bS=Fn6962(m,e+20,bR)
a=m.M
if bS==base.I32_extend16_s(az){goto j
}
aA=0
Fn10898(m,aA,2,9599697,aA)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aB= *_i32(a,uint32(d)+4)
if aB&64!=0{goto d
}
bU= *_i32(a,uint32(d))
aC=bU-1
*_i32(a,uint32(d))=aC
if aC!=0{goto d
}
if aB&128!=0{goto B
}
Fn11415(m,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d:u= -1
aD= *_i32(a,uint32(e)+4)
if aD&64!=0{r=u
goto c
}
bW= *_i32(a,uint32(e))
aE=bW-1
*_i32(a,uint32(e))=aE
if aE!=0{r=u
goto c
}
if aD&128!=0{goto C
}
Fn11415(m,e)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
r=u
c:m.G0=b+32
return r
e:Fn11503(m,an,am,0,al,ak)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
r= -1
goto c
v:Fn11502(m,2,3)
a=m.M
bG=m.ExcPending
if bG==0{ak=p
al=0
am=p
an=1
goto e
}
a:return 0
h:ak=bD
al=4
am=bE
an=9
goto e
w:bI= *_i32(a,uint32(B))
ar=bI
goto x
y:bL= *_i32(a,uint32(C))
au=bL
goto z
A:if ay==1{q=av
goto i
}
ak=aw
al=ax
am=3
an=9
goto e
j:if q==0{goto D
}
s=0
aG= *_i32(a,uint32(q)+20)
if aG==s{x=s
y=s
z=p
t=A
goto k
}
bY= *_i32(a,uint32(q)+16)
aH=aG
c=bY
aI=0
n=s
j=s
o=p
l=A
E:bZ=int32(*_u8(a,uint32(q)+8))
if bZ&4!=0{goto F
}
b0= *_i32(a,uint32(c)+24)
k=b0
aJ=c+32
G:aK=int32(*_u8(a,uint32(c)+8))
if aK==0{f=n
g=j
h=o
i=l
goto b
}
if k!=0{goto H
}
if aK!=6{f=n
g=j
h=o
i=l
goto b
}
U= *_i32(a,uint32(c))
ba= *_i32(a,uint32(U)+16)
if ba!=3{ae=U
af=ba
goto l
}
bb=U+20
bc=9250559
if bb==bc{goto I
}
V=bb
W=bc
bd=3
J:ck=int32(*_u8(a,uint32(V)))
be=int32(*_u8(a,uint32(ck)+uint32(_consts[6])))
cl=int32(*_u8(a,uint32(W)))
bf=int32(*_u8(a,uint32(cl)+uint32(_consts[6])))
if be==bf{goto K
}
Y=be-bf
m:if Y==0{goto L
}
Z= *_i32(a,uint32(c))
bh= *_i32(a,uint32(Z)+16)
if bh!=3{ae=Z
af=bh
goto l
}
bi=Z+20
bj=9175172
if bi==bj{goto M
}
aa=bi
ab=bj
bk=3
N:cm=int32(*_u8(a,uint32(aa)))
bl=int32(*_u8(a,uint32(cm)+uint32(_consts[6])))
cn=int32(*_u8(a,uint32(ab)))
bm=int32(*_u8(a,uint32(cn)+uint32(_consts[6])))
if bl==bm{goto O
}
ad=bl-bm
n:if ad==0{goto P
}
bo= *_i32(a,uint32(c))
co= *_i32(a,uint32(bo)+16)
ae=bo
af=co
l:if af!=12{f=n
g=j
h=o
i=l
goto b
}
bp=ae+20
bq=9250499
if bp==bq{goto Q
}
ag=bp
ah=bq
br=12
R:cp=int32(*_u8(a,uint32(ag)))
bs=int32(*_u8(a,uint32(cp)+uint32(_consts[6])))
cq=int32(*_u8(a,uint32(ah)))
bt=int32(*_u8(a,uint32(cq)+uint32(_consts[6])))
if bs==bt{goto S
}
aj=bs-bt
o:if aj!=0{goto T
}
bv=1
U:f=n
g=bv
h=o
i=l
b:bw=aH-1
if bw!=0{aH=bw
c=aJ
aI=k
n=f
j=g
o=h
l=i
goto E
}
x=f
y=g
z=h
t=i
k:bx=2
cr=base.B2i32(t==0)
if t==0{goto V
}
by=bx
W:Fn6483(m,b+16,(x+z+y+bx)&255+by,9221942,3)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn6524(m,b+16,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn6524(m,b+16,e)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if z&1!=0{goto X
}
Y:if x&1!=0{goto Z
}
aa:if y&1!=0{goto ab
}
ac:if cr==0{goto ad
}
ae:bz= *_i32(a,uint32(d)+4)
if bz&64!=0{goto f
}
cA= *_i32(a,uint32(d))
bA=cA-1
*_i32(a,uint32(d))=bA
if bA!=0{goto f
}
if bz&128!=0{goto af
}
Fn11415(m,d)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
f:bB= *_i32(a,uint32(e)+4)
if bB&64!=0{goto g
}
cC= *_i32(a,uint32(e))
bC=cC-1
*_i32(a,uint32(e))=bC
if bC!=0{goto g
}
if bB&128!=0{goto ag
}
Fn11415(m,e)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
g:cE= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=cE
cF= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=cF
r=0
goto c
B:Fn38023(m,d)
a=m.M
goto d
C:Fn38023(m,e)
a=m.M
r=u
goto c
D:aF=0
x=aF
y=aF
z=p
t=A
goto k
F:k=aI
aJ=c+16
goto G
H:aL= *_i32(a,uint32(k)+16)
if aL!=3{w=aL
goto p
}
v=k+20
aM=9250559
if v==aM{goto ah
}
D=v
E=aM
aN=3
ai:b1=int32(*_u8(a,uint32(D)))
aO=int32(*_u8(a,uint32(b1)+uint32(_consts[6])))
b2=int32(*_u8(a,uint32(E)))
aP=int32(*_u8(a,uint32(b2)+uint32(_consts[6])))
if aO==aP{goto aj
}
G=aO-aP
q:if G==0{goto ak
}
aR= *_i32(a,uint32(k)+16)
if aR!=3{w=aR
goto p
}
aS=9175172
if v==aS{goto al
}
H=v
I=aS
aT=3
am:b5=int32(*_u8(a,uint32(H)))
aU=int32(*_u8(a,uint32(b5)+uint32(_consts[6])))
b6=int32(*_u8(a,uint32(I)))
aV=int32(*_u8(a,uint32(b6)+uint32(_consts[6])))
if aU==aV{goto an
}
K=aU-aV
r:if K==0{goto ao
}
b9= *_i32(a,uint32(k)+16)
w=b9
p:if w==11{goto ap
}
a3=w
aq:if a3!=12{goto s
}
a4=k+20
a5=9250499
if a4==a5{goto ar
}
Q=a4
R=a5
a6=12
as:cf=int32(*_u8(a,uint32(Q)))
a7=int32(*_u8(a,uint32(cf)+uint32(_consts[6])))
cg=int32(*_u8(a,uint32(R)))
a8=int32(*_u8(a,uint32(cg)+uint32(_consts[6])))
if a7==a8{goto at
}
T=a7-a8
t:if T!=0{goto s
}
ch=Fn13668(m,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
f=n
g=ch
h=o
i=l
goto b
ah:G=0
goto q
au:G=0
goto q
aj:F=1
aQ=aN-F
if aQ!=0{D=D+F
E=E+F
aN=aQ
goto ai
}
goto au
ak:b3=Fn13668(m,c)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
f=b3
g=j
h=0
i=l
goto b
al:K=0
goto r
av:K=0
goto r
an:J=1
aW=aT-J
if aW!=0{H=H+J
I=I+J
aT=aW
goto am
}
goto av
ao:b7=Fn13668(m,c)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
f=0
g=j
h=b7
i=l
goto b
s: *_i32(a,uint32(b))=k+20
Fn10898(m,0,2,9565883,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
f=n
g=j
h=o
i=l
goto b
ap:aX=k+20
aY=9250487
if aX==aY{goto aw
}
L=aX
N=aY
aZ=11
ax:ca=int32(*_u8(a,uint32(L)))
a0=int32(*_u8(a,uint32(ca)+uint32(_consts[6])))
cb=int32(*_u8(a,uint32(N)))
a1=int32(*_u8(a,uint32(cb)+uint32(_consts[6])))
if a0==a1{goto ay
}
P=a0-a1
u:if P==0{goto az
}
ce= *_i32(a,uint32(k)+16)
a3=ce
goto aq
aw:P=0
goto u
aA:P=0
goto u
ay:O=1
a2=aZ-O
if a2!=0{L=L+O
N=N+O
aZ=a2
goto ax
}
goto aA
az:cc=int32(*_u8(a,uint32(c)+8))
if cc==4{goto aB
}
cI=Fn13641(m,c,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
f=n
g=j
h=o
i=cI
goto b
aB:cH= *_i64(a,uint32(c))
f=n
g=j
h=o
i=cH
goto b
ar:T=0
goto t
aC:T=0
goto t
at:S=1
a9=a6-S
if a9!=0{Q=Q+S
R=R+S
a6=a9
goto as
}
goto aC
I:Y=0
goto m
aD:Y=0
goto m
K:X=1
bg=bd-X
if bg!=0{V=V+X
W=W+X
bd=bg
goto J
}
goto aD
L:f=1
g=j
h=0
i=l
goto b
M:ad=0
goto n
aE:ad=0
goto n
O:ac=1
bn=bk-ac
if bn!=0{aa=aa+ac
ab=ab+ac
bk=bn
goto N
}
goto aE
P:f=0
g=j
h=1
i=l
goto b
Q:aj=0
goto o
aF:aj=0
goto o
S:ai=1
bu=br-ai
if bu!=0{ag=ag+ai
ah=ah+ai
br=bu
goto R
}
goto aF
T:bv=j
goto U
V:by=0
goto W
X:Fn6484(m,b+16,9175172,3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto Y
Z:Fn6484(m,b+16,9250559,3)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto aa
ab:Fn6484(m,b+16,9250499,12)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto ac
ad:Fn6484(m,b+16,9250487,11)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn6521(m,b+16,t)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto ae
af:Fn38023(m,d)
a=m.M
goto f
ag:Fn38023(m,e)
a=m.M
goto g
}
func Fn11083(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var C,D,aT,b,Y,E,c,aU,aV,h,p,aW,Z,t,aa,ab int32
var aX,aY,ac,ad,ae,af,q,u,F,ag,G,ah,H,ai,aZ,v int32
var I,aj,ak,al,J,am,K,k,l,n,a0,L,N,a1,O,a2 int32
var a3,P,an,ao,ap,r,w,x,aq,ar,a4,f,g,i,as,Q int32
var at,R,au,av,aw,j,ax,y,ay,az,S,aA,T,a5,U,aB int32
var o,aC,aD,V,aE,z,a6,s,W,aF,aG,d,e,aH,a7,aI int32
var a8,aJ,a9,aK,ba,aL,bb,aM,bc,aN,bd,aO,be,X,aP,aQ int32
var bf,A,aR int32
var B,aS int64
C=l0
D=l4
aT=m.G0
b=aT-16
m.G0=b
Y=318
if Y<=l3{goto g
}
E=l3
h:if C==70{goto i
}
p=Fn11084(m,l1,E+1,b+12,l5,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
Z=int32(*_u8(a,uint32(p)))
if 25<uint32((Z|32-97)&255){goto j
}
t=p
k:aa=Fn37997(m,t)
a=m.M
*_i32(a,uint32(l7))=aa
ab=aa+1
if ab!=0{goto l
}
m:aX=0
*_u8(a,uint32(l5))=uint8(aX)
aR=t
n:Fn38023(m,aR)
a=m.M
m.G0=b+16
return l6
g:E=Y
goto h
a:as=int32(*_u8(a,uint32(g)))
if as!=0{goto o
}
j=f
p:if C==70{A=j
goto b
}
*_u8(a,uint32(j))=uint8(C)
ax= *_i32(a,uint32(b)+12)
y=ax-1
*_i32(a,uint32(b)+12)=y
if y!=0{goto q
}
bf=12331
*_u16(a,uint32(j)+1)=uint16(bf)
A=j+3
b: *_i32(a,uint32(l7))=A-l6
aR=i
goto n
j: *_u8(a,uint32(l6))=uint8(Z)
ar=p+1
if l2!=0{goto d
}
if 0<l3{goto d
}
f=l6+1
g=ar
i=p
goto a
r:af=h-319
if uint32(af)<=uint32(h){goto s
}
q=0
t:u=h-q
F=u-1
*_i32(a,uint32(b)+12)=F
if u<=0{r=l6
w=c
goto e
}
ag=u&3
if ag!=0{goto u
}
J=l6
am=F
K=c
v:if uint32(u)<4{r=J
w=K
goto e
}
k=J
l=am-4
n=K
w:a0=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(k))=uint8(a0)
L=3
*_i32(a,uint32(b)+12)=l+L
N=1
a1=int32(*_u8(a,uint32(n+N)))
*_u8(a,uint32(k+N))=uint8(a1)
O=2
*_i32(a,uint32(b)+12)=l+O
a2=int32(*_u8(a,uint32(n+O)))
*_u8(a,uint32(k+O))=uint8(a2)
*_i32(a,uint32(b)+12)=l+N
a3=int32(*_u8(a,uint32(n+L)))
*_u8(a,uint32(k+L))=uint8(a3)
*_i32(a,uint32(b)+12)=l
P=4
an=k+P
ao=n+P
ap=l-P
if ap!= -5{k=an
l=ap
n=ao
goto w
}
r=an
w=ao
e:if 320<=uint32(h){goto x
}
x=r
y:aq=0
if base.B2i32(l2==aq)&base.B2i32(l3<=aq)!=0{f=x
g=w
i=c
goto a
}
*_u8(a,uint32(x))=uint8(D)
f=x+1
g=w
i=c
goto a
f:aY=48
*_u8(a,uint32(l6))=uint8(aY)
if 0<l3{goto z
}
if l2==0{goto A
}
*_u8(a,uint32(l6)+1)=uint8(D)
f=l6+2
g=c
i=c
goto a
i:c=Fn11084(m,l1,E,b+12,l5,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
aV=int32(*_u8(a,uint32(c)))
if uint32((aV|32-97)&255)<26{t=c
goto k
}
h= *_i32(a,uint32(b)+12)
if 0<h{goto r
}
if base.F64_ne(l1,float64(0))!=0{goto f
}
if 0<l3{goto f
}
f=l6
g=c
i=c
goto a
c:return 0
l:base.MemoryCopy(m,l6,t,ab)
goto m
z: *_u8(a,uint32(l6)+1)=uint8(D)
ac=l6+2
if h<0{goto B
}
ae=ac
C: *_i32(a,uint32(b)+12)=1
f=ae
g=c
i=c
goto a
B:ad=0-h
if ad!=0{goto D
}
E:ae=l6-h+2
goto C
D:base.MemoryFill(m,ac,int32(48),ad)
goto E
A:f=l6+1
g=c
i=c
goto a
s:q=af
goto t
u:G=l6
ah=F
H=c
ai=ag
F:aZ=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(aZ)
v=1
I=ah-v
*_i32(a,uint32(b)+12)=I
aj=G+v
ak=H+v
al=ai-v
if al!=0{G=aj
ah=I
H=ak
ai=al
goto F
}
J=aj
am=I
K=ak
goto v
x:if q!=0{goto G
}
H:x=r+q
goto y
G:base.MemoryFill(m,r,int32(48),q)
goto H
d:a4=46
*_u8(a,uint32(l6)+1)=uint8(a4)
f=l6+2
g=ar
i=p
goto a
o:Q=f
at=as
R=g+1
I: *_u8(a,uint32(Q))=uint8(at)
au=1
av=Q+au
aw=int32(*_u8(a,uint32(R)))
if aw!=0{Q=av
at=aw
R=R+au
goto I
}
j=av
goto p
q:ay=y>>31
az=0
S=az
aA=az
T=1
B=base.I64_extend_i32_u(y^ay-ay)
J:aS=base.I64_div_u_s(B,int64(10))
a5=base.I32_wrap_i64(aS*246+B)+48
*_u8(a,uint32(S+b+11))=uint8(a5)
U=1
aB=S-U
o=aA+U
if 9<uint64(B){S=aB
aA=o
T=T+U
B=aS
goto J
}
if ax<=0{goto K
}
aC=43
L: *_u8(a,uint32(j)+1)=uint8(aC)
aD=2
V=j+aD
aE=b+aD-o
if o&7!=0{goto M
}
W=V
aF=o
aG=aE+10
N:if uint32(o-1)<7{A=W
goto b
}
d=W
e=aG
aH=aF
O:a7=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(d))=uint8(a7)
aI=1
a8=int32(*_u8(a,uint32(e+aI)))
*_u8(a,uint32(d+aI))=uint8(a8)
aJ=2
a9=int32(*_u8(a,uint32(e+aJ)))
*_u8(a,uint32(d+aJ))=uint8(a9)
aK=3
ba=int32(*_u8(a,uint32(e+aK)))
*_u8(a,uint32(d+aK))=uint8(ba)
aL=4
bb=int32(*_u8(a,uint32(e+aL)))
*_u8(a,uint32(d+aL))=uint8(bb)
aM=5
bc=int32(*_u8(a,uint32(e+aM)))
*_u8(a,uint32(d+aM))=uint8(bc)
aN=6
bd=int32(*_u8(a,uint32(e+aN)))
*_u8(a,uint32(d+aN))=uint8(bd)
aO=7
be=int32(*_u8(a,uint32(e+aO)))
*_u8(a,uint32(d+aO))=uint8(be)
X=8
aP=d+X
aQ=aH-X
if aQ!=0{d=aP
e=e+X
aH=aQ
goto O
}
A=aP
goto b
K:aC=45
goto L
M:z=0
P:a6=int32(*_u8(a,uint32(b+2+aB+z+10)))
*_u8(a,uint32(V+z))=uint8(a6)
s=z+1
if T&7!=s{z=s
goto P
}
W=V+s
aF=o-s
aG=aE+s+10
goto N
}
func Fn11478(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[29]))
c=int32(*_u8(a,uint32(b)+172))
d=1
*_u8(a,uint32(b)+172)=uint8(d)
e=Fn11464(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(a,_consts[29]))
*_u8(a,uint32(g)+172)=uint8(c)
return e
}
func Fn13317(m*base.Module,l0 int32){a:=m.M
var aB,aC,aD,b,f,aE,aF,l,v,w,n,q,aG,aH,E,F int32
var o,aI,x,y,aJ,r,c,G,H,aK,I,g,z,J,K,aL int32
var aM,L,N,O,h,aN,P,Q,R,aO,S,T,U,V,aP,aQ int32
var aR,aS,aT,aU,aV,W,e,X,s,t,aW,Y,aX,Z,aY,aa int32
var ab,ac,ad,ae,A,af,i,ag,aZ,ah,a0,ai,a1,a2,a3,a4 int32
var aj,ak,p,a5,B,C,a6,u,d,al,am,a7,an,j,D,ao int32
var ap,a8,a9,aq,ar,as,k,ba,at,au,av,bb,aw,ax,ay,az int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,aA,bl,bm int32
aB=m.G0
aC=m.G4
if aB-aC<65536{goto k
}
aD=m.G0
b=aD-16
m.G0=b
f= *_i32(a,uint32(l0)+20)
aE=int32(*_u8(a,uint32(l0)+8))
if aE&4!=0{goto l
}
if f==0{goto a
}
aV= *_i32(a,uint32(l0)+16)
W=f
e=aV+f<<5
m:X=e-32
s=W-1
t=e-24
aW=int32(*_u8(a,uint32(t)))
if aW==0{goto f
}
Y= *_i32(a,uint32(l0)+16)
aX= *_i32(a,uint32(l0)+12)
Z=e-16
aY= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(Y+(aX|aY)<<2))
ab=s<<5
if aa!=ab{goto n
}
A=0
o:af=e-8
i= *_i32(a,uint32(af))
if i!=0{goto p
}
q:ai= *_i32(a,uint32(e-20))
if A!=0{goto r
}
a1= *_i32(a,uint32(l0)+16)
a2= *_i32(a,uint32(l0)+12)
a3= *_i32(a,uint32(Z))
*_i32(a,uint32(a1+(a2|a3)<<2))=ai
s:a4= *_i32(a,uint32(l0)+24)
aj=1
*_i32(a,uint32(l0)+24)=a4-aj
ak= *_i32(a,uint32(l0)+20)
p=ak-aj
if p!=s&134217727{goto b
}
*_i32(a,uint32(l0)+20)=p
if p==0{d=p
goto g
}
a5= *_i32(a,uint32(l0)+16)
B=p
C=a5+ak<<5-56
t:a6=int32(*_u8(a,uint32(C)))
if a6!=0{d=B
goto g
}
u=B-1
*_i32(a,uint32(l0)+20)=u
if u!=0{B=u
C=C-32
goto t
}
d=u
g:al= *_i32(a,uint32(l0)+32)
if uint32(al)<uint32(d){goto u
}
am=d
v: *_i32(a,uint32(l0)+32)=am
a7=int32(*_u8(a,uint32(l0)+10))
if a7==0{goto b
}
an= *(*int32)(unsafe.Add(a,_consts[30]))
if an==0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[31]))
D=12
ao=an*D
ap=ao-D
a8=base.I32_div_u_s(ap,D)
if a8&1==0{goto w
}
as=j
x:if uint32(ap)<12{goto b
}
k=as
y:ba= *_i32(a,uint32(k))
if l0==ba{goto z
}
A:bb= *_i32(a,uint32(k+12))
if l0==bb{goto B
}
C:az=k+24
if az!=j+ao{k=az
goto y
}
b:bc= *_i32(a,uint32(l0)+48)
if bc!=0{goto D
}
*_i32(a,uint32(t))=0
f:if s!=0{W=s
e=X
goto m
}
a:bi=int32(*_u8(a,uint32(l0)+8))
if bi&8!=0{goto h
}
bj= *_i32(a,uint32(l0)+16)
bk= *_i32(a,uint32(l0)+12)
aA=bj+bk<<2
bl=int32(*_u8(a,uint32(l0)+4))
if bl&128!=0{goto E
}
Fn11415(m,aA)
a=m.M
bm=m.ExcPending
if bm!=0{goto c
}
h:m.G0=b+16
return
k:base.Wasm_trap_unreachable()
for{}
l:if f==0{goto a
}
aF= *_i32(a,uint32(l0)+16)
l=aF+f<<4
v=f
i:w=l-16
n=v-1
q=l-8
aG=int32(*_u8(a,uint32(q)))
if aG!=0{goto F
}
G:if n!=0{l=w
v=n
goto i
}
goto a
F:aH= *_i32(a,uint32(l0)+24)
E=1
*_i32(a,uint32(l0)+24)=aH-E
F= *_i32(a,uint32(l0)+20)
o=F-E
if o!=n&134217727{goto d
}
*_i32(a,uint32(l0)+20)=o
if o==0{c=o
goto j
}
aI= *_i32(a,uint32(l0)+16)
x=o
y=aI+F<<4-24
H:aJ=int32(*_u8(a,uint32(y)))
if aJ!=0{c=x
goto j
}
r=x-1
*_i32(a,uint32(l0)+20)=r
if r!=0{x=r
y=y-16
goto H
}
c=r
j:G= *_i32(a,uint32(l0)+32)
if uint32(G)<uint32(c){goto I
}
H=c
J: *_i32(a,uint32(l0)+32)=H
aK=int32(*_u8(a,uint32(l0)+10))
if aK==0{goto d
}
I= *(*int32)(unsafe.Add(a,_consts[30]))
if I==0{goto d
}
g= *(*int32)(unsafe.Add(a,_consts[31]))
z=12
J=I*z
K=J-z
aL=base.I32_div_u_s(K,z)
if aL&1==0{goto K
}
O=g
L:if uint32(K)<12{goto d
}
h=O
M:aN= *_i32(a,uint32(h))
if l0==aN{goto N
}
O:aO= *_i32(a,uint32(h+12))
if l0==aO{goto P
}
Q:V=h+24
if V!=g+J{h=V
goto M
}
d:aP= *_i32(a,uint32(l0)+48)
if aP!=0{goto R
}
*_i32(a,uint32(q))=0
goto G
I:H=G
goto J
K:aM= *_i32(a,uint32(g))
if l0==aM{goto S
}
T:O=g+12
goto L
S:L= *_i32(a,uint32(g)+4)
if uint32(L)<uint32(c){goto U
}
N=c
V: *_i32(a,uint32(g)+4)=N
goto T
U:N=L
goto V
N:P=h+4
Q= *_i32(a,uint32(P))
if uint32(Q)<uint32(c){goto W
}
R=c
X: *_i32(a,uint32(P))=R
goto O
W:R=Q
goto X
P:S=h+16
T= *_i32(a,uint32(S))
if uint32(T)<uint32(c){goto Y
}
U=c
Z: *_i32(a,uint32(S))=U
goto Q
Y:U=T
goto Z
R:aQ= *_i32(a,uint32(l-12))
aR= *_i32(a,uint32(w))
aS= *_i32(a,uint32(q))
*_i32(a,uint32(b)+8)=aS
*_i32(a,uint32(b)+4)=aQ
*_i32(a,uint32(b))=aR
*_i32(a,uint32(q))=0
aT= *_i32(a,uint32(l0)+48)
m.T0[aT].(func(*base.Module,int32))(m,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
if n!=0{l=w
v=n
goto i
}
goto a
c:return
n:ac=aa
aa:ad=ac+Y
ae= *_i32(a,uint32(ad)+12)
if ae!=ab{ac=ae
goto aa
}
A=ad
goto o
p:ag= *_i32(a,uint32(i)+4)
if ag&64!=0{goto e
}
aZ= *_i32(a,uint32(i))
ah=aZ-1
*_i32(a,uint32(i))=ah
if ah!=0{goto e
}
if ag&128!=0{goto ab
}
Fn11415(m,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
e: *_i32(a,uint32(af))=0
goto q
ab:Fn38023(m,i)
a=m.M
goto e
r: *_i32(a,uint32(A)+12)=ai
goto s
u:am=al
goto v
w:a9= *_i32(a,uint32(j))
if l0==a9{goto ac
}
ad:as=j+12
goto x
ac:aq= *_i32(a,uint32(j)+4)
if uint32(aq)<uint32(d){goto ae
}
ar=d
af: *_i32(a,uint32(j)+4)=ar
goto ad
ae:ar=aq
goto af
z:at=k+4
au= *_i32(a,uint32(at))
if uint32(au)<uint32(d){goto ag
}
av=d
ah: *_i32(a,uint32(at))=av
goto A
ag:av=au
goto ah
B:aw=k+16
ax= *_i32(a,uint32(aw))
if uint32(ax)<uint32(d){goto ai
}
ay=d
aj: *_i32(a,uint32(aw))=ay
goto C
ai:ay=ax
goto aj
D:bd= *_i32(a,uint32(e-28))
be= *_i32(a,uint32(X))
bf= *_i32(a,uint32(t))
*_i32(a,uint32(b)+8)=bf
*_i32(a,uint32(b)+4)=bd
*_i32(a,uint32(b))=be
*_i32(a,uint32(t))=0
bg= *_i32(a,uint32(l0)+48)
m.T0[bg].(func(*base.Module,int32))(m,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
goto f
E:Fn38023(m,aA)
a=m.M
goto h
}
func Fn13320(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,aC,aD,b,o,aE,D,aF,E,f,aG,F,aH,aI,G,H int32
var l,aJ,t,u,aK,p,d,I,J,aL,K,g,v,L,N,aM int32
var aN,O,P,Q,h,aO,R,S,T,aP,U,V,W,X,aQ,aR int32
var aS,aT,aU,w,Y,q,x,aV,c,aW,aX,Z,aY,aa,aZ,a0 int32
var ab,ac,ad,ae,y,i,af,a1,ag,a2,ah,a3,a4,a5,a6,ai int32
var aj,n,a7,z,A,a8,r,e,ak,al,a9,am,j,B,an,ao int32
var ba,bb,ap,aq,ar,k,bc,as,at,au,bd,av,aw,ax,ay,be int32
var bf,bg,bh,bi,C,az int32
var s,bj,aA,bk,bl int64
aB=m.G0
aC=m.G4
if aB-aC<65536{goto j
}
aD=m.G0
b=aD-48
m.G0=b
o= *_i32(a,uint32(l0)+20)
aE=int32(*_u8(a,uint32(l0)+8))
if aE&4!=0{goto k
}
if o==0{goto a
}
Y=o
q=0
l:x=q<<5
aV= *_i32(a,uint32(l0)+16)
c=x+aV
aW=int32(*_u8(a,uint32(c)+8))
if aW!=0{goto m
}
C=Y
n:az=q+1
if uint32(az)<uint32(C){Y=C
q=az
goto l
}
a:m.G0=b+48
return
j:base.Wasm_trap_unreachable()
for{}
k:if o==0{goto a
}
D=o
s=0
o:aF= *_i32(a,uint32(l0)+16)
E=base.I32_wrap_i64(s)
f=aF+E<<4
aG=int32(*_u8(a,uint32(f)+8))
if aG!=0{goto p
}
w=D
q:aA=s+1
if uint64(aA)<uint64(base.I64_extend_i32_u(w)){D=w
s=aA
goto o
}
goto a
p: *_i64(a,uint32(b)+8)=s
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+28)=l2
F=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,1,l2,b+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if F&1==0{goto g
}
aI= *_i32(a,uint32(l0)+24)
G=1
*_i32(a,uint32(l0)+24)=aI-G
H= *_i32(a,uint32(l0)+20)
l=H-G
if l!=E&134217727{goto c
}
*_i32(a,uint32(l0)+20)=l
if l==0{d=l
goto h
}
aJ= *_i32(a,uint32(l0)+16)
t=l
u=aJ+H<<4-24
r:aK=int32(*_u8(a,uint32(u)))
if aK!=0{d=t
goto h
}
p=t-1
*_i32(a,uint32(l0)+20)=p
if p!=0{t=p
u=u-16
goto r
}
d=p
h:I= *_i32(a,uint32(l0)+32)
if uint32(I)<uint32(d){goto s
}
J=d
t: *_i32(a,uint32(l0)+32)=J
aL=int32(*_u8(a,uint32(l0)+10))
if aL==0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[30]))
if K==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[31]))
v=12
L=K*v
N=L-v
aM=base.I32_div_u_s(N,v)
if aM&1==0{goto u
}
Q=g
v:if uint32(N)<12{goto c
}
h=Q
w:aO= *_i32(a,uint32(h))
if l0==aO{goto x
}
y:aP= *_i32(a,uint32(h+12))
if l0==aP{goto z
}
A:X=h+24
if X!=g+L{h=X
goto w
}
c:aQ= *_i32(a,uint32(l0)+48)
if aQ!=0{goto B
}
*_i32(a,uint32(f)+8)=0
g:if F&2!=0{goto a
}
aU= *_i32(a,uint32(l0)+20)
w=aU
goto q
b:return
s:J=I
goto t
u:aN= *_i32(a,uint32(g))
if l0==aN{goto C
}
D:Q=g+12
goto v
C:O= *_i32(a,uint32(g)+4)
if uint32(O)<uint32(d){goto E
}
P=d
F: *_i32(a,uint32(g)+4)=P
goto D
E:P=O
goto F
x:R=h+4
S= *_i32(a,uint32(R))
if uint32(S)<uint32(d){goto G
}
T=d
H: *_i32(a,uint32(R))=T
goto y
G:T=S
goto H
z:U=h+16
V= *_i32(a,uint32(U))
if uint32(V)<uint32(d){goto I
}
W=d
J: *_i32(a,uint32(U))=W
goto A
I:W=V
goto J
B:bj= *_i64(a,uint32(f))
aR= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+40)=aR
*_i64(a,uint32(b)+32)=bj
*_i32(a,uint32(f)+8)=0
aS= *_i32(a,uint32(l0)+48)
m.T0[aS].(func(*base.Module,int32))(m,b+32)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto g
m: *_i32(a,uint32(b)+28)=l2
bk= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+8)=bk
aX= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+16)=aX
Z=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,1,l2,b+8)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if Z&1==0{goto e
}
aa= *_i32(a,uint32(l0)+16)
aZ= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(aa+(aZ|a0)<<2))
if x!=ab{goto K
}
y=0
L:i= *_i32(a,uint32(c)+24)
if i!=0{goto M
}
N:ah= *_i32(a,uint32(c)+12)
if y!=0{goto O
}
a3= *_i32(a,uint32(l0)+16)
a4= *_i32(a,uint32(l0)+12)
a5= *_i32(a,uint32(c)+16)
*_i32(a,uint32(a3+(a4|a5)<<2))=ah
P:a6= *_i32(a,uint32(l0)+24)
ai=1
*_i32(a,uint32(l0)+24)=a6-ai
aj= *_i32(a,uint32(l0)+20)
n=aj-ai
if n!=q&134217727{goto d
}
*_i32(a,uint32(l0)+20)=n
if n==0{e=n
goto i
}
a7= *_i32(a,uint32(l0)+16)
z=n
A=a7+aj<<5-56
Q:a8=int32(*_u8(a,uint32(A)))
if a8!=0{e=z
goto i
}
r=z-1
*_i32(a,uint32(l0)+20)=r
if r!=0{z=r
A=A-32
goto Q
}
e=r
i:ak= *_i32(a,uint32(l0)+32)
if uint32(ak)<uint32(e){goto R
}
al=e
S: *_i32(a,uint32(l0)+32)=al
a9=int32(*_u8(a,uint32(l0)+10))
if a9==0{goto d
}
am= *(*int32)(unsafe.Add(a,_consts[30]))
if am==0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[31]))
B=12
an=am*B
ao=an-B
ba=base.I32_div_u_s(ao,B)
if ba&1==0{goto T
}
ar=j
U:if uint32(ao)<12{goto d
}
k=ar
V:bc= *_i32(a,uint32(k))
if l0==bc{goto W
}
X:bd= *_i32(a,uint32(k+12))
if l0==bd{goto Y
}
Z:ay=k+24
if ay!=j+an{k=ay
goto V
}
d:be= *_i32(a,uint32(l0)+48)
if be!=0{goto aa
}
*_i32(a,uint32(c)+8)=0
e:if Z&2!=0{goto a
}
bi= *_i32(a,uint32(l0)+20)
C=bi
goto n
K:ac=ab
ab:ad=ac+aa
ae= *_i32(a,uint32(ad)+12)
if ae!=x{ac=ae
goto ab
}
y=ad
goto L
M:af= *_i32(a,uint32(i)+4)
if af&64!=0{goto f
}
a1= *_i32(a,uint32(i))
ag=a1-1
*_i32(a,uint32(i))=ag
if ag!=0{goto f
}
if af&128!=0{goto ac
}
Fn11415(m,i)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
f: *_i32(a,uint32(c)+24)=0
goto N
ac:Fn38023(m,i)
a=m.M
goto f
O: *_i32(a,uint32(y)+12)=ah
goto P
R:al=ak
goto S
T:bb= *_i32(a,uint32(j))
if l0==bb{goto ad
}
ae:ar=j+12
goto U
ad:ap= *_i32(a,uint32(j)+4)
if uint32(ap)<uint32(e){goto af
}
aq=e
ag: *_i32(a,uint32(j)+4)=aq
goto ae
af:aq=ap
goto ag
W:as=k+4
at= *_i32(a,uint32(as))
if uint32(at)<uint32(e){goto ah
}
au=e
ai: *_i32(a,uint32(as))=au
goto X
ah:au=at
goto ai
Y:av=k+16
aw= *_i32(a,uint32(av))
if uint32(aw)<uint32(e){goto aj
}
ax=e
ak: *_i32(a,uint32(av))=ax
goto Z
aj:ax=aw
goto ak
aa:bl= *_i64(a,uint32(c))
bf= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+40)=bf
*_i64(a,uint32(b)+32)=bl
*_i32(a,uint32(c)+8)=0
bg= *_i32(a,uint32(l0)+48)
m.T0[bg].(func(*base.Module,int32))(m,b+32)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
goto e
goto e
}
func Fn14847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,r,w,x,y,f,z,s,t,b,k,H,g,I,h int32
var A,J,K,i,B,L,C,u,v,j,c,N,l,O,n,D int32
var P,Q,o,E,R,F,G int32
var d,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,e,ae,af int64
var ag,ah,ai,aj,ak,al,am,an,ao,ap int64
p=l1-6
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+28)
w=q+r
x=w+3
y= *_i32(a,uint32(l0)+200)
f= *_i32(a,uint32(l0)+92)
if l3==1{if uint32(p)<=uint32(x){}else{z= *_i32(a,uint32(l0)+192)
s=24-z
d=base.I64_extend_i32_u(56-z)
t=y-5
b=w
k=r<<8
for{switch t{case 0:S= *_i64(a,uint32(b))
g=base.I32_wrap_i64(int64(uint64(S*-3523014627271114752)>>(uint(d)%64)))
case 1:T= *_i64(a,uint32(b))
g=base.I32_wrap_i64(int64(uint64(T*-3523014627193847808)>>(uint(d)%64)))
case 2:U= *_i64(a,uint32(b))
g=base.I32_wrap_i64(int64(uint64(U*-3523014627193167104)>>(uint(d)%64)))
case 3:V= *_i64(a,uint32(b))
g=base.I32_wrap_i64(int64(uint64(V*-3523014627327384477)>>(uint(d)%64)))
default:H= *_i32(a,uint32(b))
g=int32(uint32(H*-1640531535)>>(uint(s)%32))
}
*_i32(a,uint32(f+int32(uint32(g)>>6)&67108860))=k+g&255
if l2==0{}else{switch t{case 0:W= *_i64(a,uint32(b+1))
h=base.I32_wrap_i64(int64(uint64(W*-3523014627271114752)>>(uint(d)%64)))
case 1:X= *_i64(a,uint32(b+1))
h=base.I32_wrap_i64(int64(uint64(X*-3523014627193847808)>>(uint(d)%64)))
case 2:Y= *_i64(a,uint32(b+1))
h=base.I32_wrap_i64(int64(uint64(Y*-3523014627193167104)>>(uint(d)%64)))
case 3:Z= *_i64(a,uint32(b+1))
h=base.I32_wrap_i64(int64(uint64(Z*-3523014627327384477)>>(uint(d)%64)))
default:I= *_i32(a,uint32(b+1))
h=int32(uint32(I*-1640531535)>>(uint(s)%32))
}
A=f+int32(uint32(h)>>6)&67108860
J= *_i32(a,uint32(A))
if J==0{*_i32(a,uint32(A))=k+h&255+256
}else{}
switch t{case 0:ac= *_i64(a,uint32(b+2))
i=base.I32_wrap_i64(int64(uint64(ac*-3523014627271114752)>>(uint(d)%64)))
case 1:ab= *_i64(a,uint32(b+2))
i=base.I32_wrap_i64(int64(uint64(ab*-3523014627193847808)>>(uint(d)%64)))
case 2:aa= *_i64(a,uint32(b+2))
i=base.I32_wrap_i64(int64(uint64(aa*-3523014627193167104)>>(uint(d)%64)))
case 3:ad= *_i64(a,uint32(b+2))
i=base.I32_wrap_i64(int64(uint64(ad*-3523014627327384477)>>(uint(d)%64)))
default:K= *_i32(a,uint32(b+2))
i=int32(uint32(K*-1640531535)>>(uint(s)%32))
}
B=f+int32(uint32(i)>>6)&67108860
L= *_i32(a,uint32(B))
if L!=0{}else{*_i32(a,uint32(B))=k+i&255+512
}
}
if uint32(b+6)<uint32(p){b=b+3
k=k+768
continue
}
break
break
}
}
}else{if uint32(p)<=uint32(x){}else{C= *_i32(a,uint32(l0)+192)
u=32-C
e=base.I64_extend_i32_u(64-C)
v=y-5
j=r
for{c=j+q
switch v{case 0:ae= *_i64(a,uint32(c))
l=base.I32_wrap_i64(int64(uint64(ae*-3523014627271114752)>>(uint(e)%64)))
case 1:af= *_i64(a,uint32(c))
l=base.I32_wrap_i64(int64(uint64(af*-3523014627193847808)>>(uint(e)%64)))
case 2:ag= *_i64(a,uint32(c))
l=base.I32_wrap_i64(int64(uint64(ag*-3523014627193167104)>>(uint(e)%64)))
case 3:ah= *_i64(a,uint32(c))
l=base.I32_wrap_i64(int64(uint64(ah*-3523014627327384477)>>(uint(e)%64)))
default:N= *_i32(a,uint32(c))
l=int32(uint32(N*-1640531535)>>(uint(u)%32))
}
*_i32(a,uint32(f+l<<2))=j
if l2==0{}else{switch v{case 0:ai= *_i64(a,uint32(c+1))
n=base.I32_wrap_i64(int64(uint64(ai*-3523014627271114752)>>(uint(e)%64)))
case 1:aj= *_i64(a,uint32(c+1))
n=base.I32_wrap_i64(int64(uint64(aj*-3523014627193847808)>>(uint(e)%64)))
case 2:ak= *_i64(a,uint32(c+1))
n=base.I32_wrap_i64(int64(uint64(ak*-3523014627193167104)>>(uint(e)%64)))
case 3:al= *_i64(a,uint32(c+1))
n=base.I32_wrap_i64(int64(uint64(al*-3523014627327384477)>>(uint(e)%64)))
default:O= *_i32(a,uint32(c+1))
n=int32(uint32(O*-1640531535)>>(uint(u)%32))
}
D=f+n<<2
P= *_i32(a,uint32(D))
if P==0{*_i32(a,uint32(D))=j+1
}else{}
switch v{case 0:ao= *_i64(a,uint32(c+2))
o=base.I32_wrap_i64(int64(uint64(ao*-3523014627271114752)>>(uint(e)%64)))
case 1:an= *_i64(a,uint32(c+2))
o=base.I32_wrap_i64(int64(uint64(an*-3523014627193847808)>>(uint(e)%64)))
case 2:am= *_i64(a,uint32(c+2))
o=base.I32_wrap_i64(int64(uint64(am*-3523014627193167104)>>(uint(e)%64)))
case 3:ap= *_i64(a,uint32(c+2))
o=base.I32_wrap_i64(int64(uint64(ap*-3523014627327384477)>>(uint(e)%64)))
default:Q= *_i32(a,uint32(c+2))
o=int32(uint32(Q*-1640531535)>>(uint(u)%32))
}
E=f+o<<2
R= *_i32(a,uint32(E))
if R!=0{}else{*_i32(a,uint32(E))=j+2
}
}
F=3
G=j+F
if uint32(q+G+F)<uint32(p){j=G
continue
}
break
break
}
}
}
return
}
func Fn15524(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ai,a8,b,i,a9,f,G,ba,aj,ak,u,bb,bc,v,bd,al int32
var am,w,be,bf,an,l,ao,n,ap,aq,bg,ar,bh,x,e,j int32
var bi,bj,H,I,J,as,bk,at,o,y,bl,bm,K,L,N,au int32
var bn,av,p,aw,g,bo,z,ax,O,P,Q,bp,ay,az,R,aA int32
var S,T,U,V,aB,bq,aC,q,W,br,A,aD,X,Y,Z,bs int32
var aE,aF,aa,aG,ab,bt,ac,ad,ae,aH,bu,aI,r,aJ,k,bv int32
var bw,aK,aL,aM,s,aN,aO,bx,by,aP,aQ,B,bz,bA,aR,aS int32
var bB,bC,aT,aU,C,bD,bE,c,h,bF,aV,t,bG,aW,af,bH int32
var bI,ag,bJ,bK,bL,bM,bN,bO,bP,aX,bQ,bR,bS,aY,bT,bU int32
var bV,bW,D,aZ,ah,bX,a0,bY,bZ,a1,a2,a3,a4,b0,b1,a5 int32
var b2,b3,b4,a6,b5,b6,b7,b8,b9,E,a7,ca,cb,cc,F,d int32
_,_,_,_,_,_,_=bb,be,bv,bz,bD,bY,ca
ai=0
a8=m.G0
b=a8-96
m.G0=b
if l0==ai{goto w
}
i=1
a9= *_i32(a,uint32(l0)+44)
if a9<=0{c=i
goto b
}
f= *_i32(a,uint32(l0)+40)
if f==0{c=i
goto b
}
G= *_i32(a,uint32(f))
if G==0{c=i
goto b
}
ba= *_i32(a,uint32(G)+36)
switch ba{case 0:goto x
case 1:goto y
default:c=i
case 3:goto z
case 4:goto A
}
b:h=Fn15525(m,l0,l1,l2,b+92)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aV= *_i32(a,uint32(l0)+44)
t= *_i32(a,uint32(l0)+48)
if aV<t{goto B
}
if t<=0{goto C
}
if 178956970<uint32(t){goto D
}
aW=1
af=int32(uint32(t+aW)>>(uint(aW)%32))+t
E:bH= *_i32(a,uint32(l0)+52)
bI= *(*int32)(unsafe.Add(a,_consts[32]))
ag=m.T0[bI].(func(*base.Module,int32,int32)int32)(m,bH,af*12)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if ag!=0{goto F
}
bK=int32(*_u8(a,uint32(l0)+28))
if bK&2==0{goto G
}
bL= *_i32(a,uint32(l0))
Fn15273(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
d=c
c:m.G0=b+96
return d
w:d=ai
goto c
g:c=1
goto b
A:aR= *_i32(a,uint32(f)+8)
if aR==0{c=i
goto b
}
aS=Fn15741(m,aR,l3,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if aS== -5{goto H
}
if 0<=aS{c=i
goto b
}
aT= *_i32(a,uint32(f)+4)
aU= *_i32(a,uint32(aT)+8)
C=0
*_i32(a,uint32(b)+40)=C
*_i32(a,uint32(b)+36)=l3
*_i32(a,uint32(b)+32)=aU
bD=Fn15486(m,l0,aT,504,2,aU,l3,C,C,9739062,b+32)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=C
goto b
z:v= *_i32(a,uint32(G)+40)
if v!=0{goto I
}
aK=b+92
aL=0
if l3==aL{goto h
}
if aK==0{goto h
}
aM=int32(*_u8(a,uint32(l3)))
if aM==58{goto h
}
s=aL
aN=aM
J:aO=aN&255
if aO==0{goto r
}
if aO!=58{goto K
}
by=int32(*_u8(a,uint32(l3+s+1)))
if by==0{goto r
}
*_i32(a,uint32(aK))=s
i:aP= *_i32(a,uint32(f)+4)
aQ= *_i32(a,uint32(aP)+8)
B=0
*_i32(a,uint32(b)+56)=B
*_i32(a,uint32(b)+52)=aQ
*_i32(a,uint32(b)+48)=l3
bz=Fn15486(m,l0,aP,515,2,l3,aQ,B,B,9745974,b+48)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c=B
goto b
y:aj= *_i32(a,uint32(f)+4)
ak= *_i32(a,uint32(aj)+8)
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=ak
u=0
bb=Fn15486(m,l0,aj,528,2,ak,u,u,u,9725673,b+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=u
goto b
x:c=0
goto b
a:return 0
I:bd= *_i32(a,uint32(v))
if bd==1{goto L
}
an=b+92
l=0
if l3==l{x=l
goto j
}
if an==0{x=l
goto j
}
ao=int32(*_u8(a,uint32(l3)))
if ao==58{x=l
goto j
}
n=l
ap=ao
M:aq=ap&255
if aq==0{goto s
}
if aq!=58{goto N
}
ar=l3+n+1
bh=int32(*_u8(a,uint32(ar)))
if bh==0{goto s
}
*_i32(a,uint32(an))=n
e=ar
O:if e==0{goto P
}
g=v
Q:bo= *_i32(a,uint32(g))
switch bo-2{case 0:goto R
default:case 2:goto S
}
e:k=0
*_i32(a,uint32(b)+80)=k
bv=Fn15486(m,l0,k,519,2,k,k,k,k,9764881,b+80)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto i
L:al= *_i32(a,uint32(f)+4)
am= *_i32(a,uint32(al)+8)
*_i64(a,uint32(b)+68)=0
*_i32(a,uint32(b)+64)=am
w=0
be=Fn15486(m,l0,al,529,2,am,w,w,w,9731662,b- -64)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=w
goto b
j:e=x
goto O
s:x=0
goto j
N:bg=int32(*_u8(a,uint32(n+(l3+1))))
n=n+1
ap=bg
goto M
P:j=v
T:bi= *_i32(a,uint32(j))
switch bi-2{case 0:goto U
default:goto e
case 2:goto V
}
f:aw= *_i32(a,uint32(j)+16)
if aw!=0{j=aw
goto T
}
goto i
V:y= *_i32(a,uint32(j)+12)
if y==0{goto e
}
bl= *_i32(a,uint32(y))
switch bl-1{case 0:goto f
case 1:goto W
default:goto e
}
U:bj= *_i32(a,uint32(j)+24)
if bj!=0{goto f
}
H= *_i32(a,uint32(j)+8)
if H==l3{goto X
}
if H==0{goto Y
}
if l3==0{goto Z
}
I=H
J=l3
aa:as=int32(*_u8(a,uint32(I)))
bk=int32(*_u8(a,uint32(J)))
if as!=bk{goto ab
}
at=1
if as!=0{I=I+at
J=J+at
goto aa
}
o=1
k:if o==0{goto f
}
goto g
X:o=1
goto k
Y:o=0
goto k
Z:o=0
goto k
ab:o=0
goto k
W:bm= *_i32(a,uint32(y)+24)
if bm!=0{goto f
}
K= *_i32(a,uint32(y)+8)
if K==l3{goto ac
}
if K==0{goto ad
}
if l3==0{goto ae
}
L=K
N=l3
af:au=int32(*_u8(a,uint32(L)))
bn=int32(*_u8(a,uint32(N)))
if au!=bn{goto ag
}
av=1
if au!=0{L=L+av
N=N+av
goto af
}
p=1
l:if p!=0{goto g
}
goto f
ac:p=1
goto l
ad:p=0
goto l
ae:p=0
goto l
ag:p=0
goto l
d:aJ= *_i32(a,uint32(g)+16)
if aJ!=0{g=aJ
goto Q
}
goto i
S:W= *_i32(a,uint32(g)+12)
if W==0{goto e
}
br= *_i32(a,uint32(W))
switch br-1{case 0:goto d
case 1:goto ah
default:goto e
}
R:z= *_i32(a,uint32(g)+24)
if z==0{goto d
}
ax= *_i32(a,uint32(b)+92)
if z==l3{goto p
}
if ax<=0{goto p
}
if z==0{goto ai
}
if l3==0{goto aj
}
O=z
P=l3
Q=ax-1
ak:bp=int32(*_u8(a,uint32(O)))
ay=int32(*_u8(a,uint32(P)))
az=bp-ay
if az!=0{aA=az
goto al
}
if Q==0{goto p
}
R=1
if ay!=0{O=O+R
P=P+R
Q=Q-R
goto ak
}
p:aA=0
al:S=aA
t:if S!=0{goto d
}
T= *_i32(a,uint32(g)+8)
if T==e{goto am
}
if T==0{goto an
}
if e==0{goto ao
}
U=T
V=e
ap:aB=int32(*_u8(a,uint32(U)))
bq=int32(*_u8(a,uint32(V)))
if aB!=bq{goto aq
}
aC=1
if aB!=0{U=U+aC
V=V+aC
goto ap
}
q=1
m:if q==0{goto d
}
goto g
ai:S= -1
goto t
aj:S=1
goto t
am:q=1
goto m
an:q=0
goto m
ao:q=0
goto m
aq:q=0
goto m
ah:A= *_i32(a,uint32(W)+24)
if A==0{goto d
}
aD= *_i32(a,uint32(b)+92)
if A==l3{goto q
}
if aD<=0{goto q
}
if A==0{goto ar
}
if l3==0{goto as
}
X=A
Y=l3
Z=aD-1
at:bs=int32(*_u8(a,uint32(X)))
aE=int32(*_u8(a,uint32(Y)))
aF=bs-aE
if aF!=0{aG=aF
goto au
}
if Z==0{goto q
}
aa=1
if aE!=0{X=X+aa
Y=Y+aa
Z=Z-aa
goto at
}
q:aG=0
au:ab=aG
u:if ab!=0{goto d
}
bt= *_i32(a,uint32(g)+12)
ac= *_i32(a,uint32(bt)+8)
if ac==e{goto av
}
if ac==0{goto aw
}
if e==0{goto ax
}
ad=ac
ae=e
ay:aH=int32(*_u8(a,uint32(ad)))
bu=int32(*_u8(a,uint32(ae)))
if aH!=bu{goto az
}
aI=1
if aH!=0{ad=ad+aI
ae=ae+aI
goto ay
}
r=1
n:if r!=0{goto g
}
goto d
ar:ab= -1
goto u
as:ab=1
goto u
av:r=1
goto n
aw:r=0
goto n
ax:r=0
goto n
az:r=0
goto n
h:goto i
r:goto h
K:bx=int32(*_u8(a,uint32(s+(l3+1))))
s=s+1
aN=bx
goto J
H:Fn15483(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
d=0
goto c
v:ah=aZ+D*12
*_i32(a,uint32(ah)+4)=l2
*_i32(a,uint32(ah))=h
*_i32(a,uint32(l0)+40)=ah
if h==0{F=D
goto o
}
bX= *_i32(a,uint32(h)+36)
if bX!=4{F=D
goto o
}
a0= *_i32(a,uint32(h)+52)
if a0==0{goto aA
}
a2=a0
aB:a3=0
a4=Fn15739(m,a2,a3,a3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0)+52)
a5= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b1+a5*12)+8)=a4
if a4!=0{F=a5
goto o
}
b2=int32(*_u8(a,uint32(l0)+28))
if b2&2!=0{goto aC
}
a6=0
b5= *_i32(a,uint32(l0)+4)
b6= *_i32(a,uint32(l0))
Fn15147(m,a6,b5,b6,23,a6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
d=c
goto c
B:bG= *_i32(a,uint32(l0)+52)
D=aV
aZ=bG
goto v
F: *_i32(a,uint32(l0)+48)=af
*_i32(a,uint32(l0)+52)=ag
bW= *_i32(a,uint32(l0)+44)
D=bW
aZ=ag
goto v
G:aY=0
bT= *_i32(a,uint32(l0)+4)
bU= *_i32(a,uint32(l0))
Fn15147(m,aY,bT,bU,23,aY)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d=c
goto c
D:bN=int32(*_u8(a,uint32(l0)+28))
if bN&2!=0{goto aD
}
aX=0
bQ= *_i32(a,uint32(l0)+4)
bR= *_i32(a,uint32(l0))
Fn15147(m,aX,bQ,bR,23,aX)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
d=c
goto c
C:af=10
goto E
aD:bO= *_i32(a,uint32(l0))
Fn15273(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
d=c
goto c
o: *_i32(a,uint32(l0)+44)=F+1
d=c
goto c
aE:b8= *_i32(a,uint32(l0)+52)
b9= *_i32(a,uint32(l0)+44)
E=0
*_i32(a,uint32(b8+b9*12)+8)=E
a7= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=a7
ca=Fn15486(m,l0,h,1,2,a7,E,E,E,9736148,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+44)
F=cc
goto o
aA:bY=Fn15482(m,l0,h)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
a1= *_i32(a,uint32(h)+52)
if a1==0{goto aE
}
a2=a1
goto aB
aC:b3= *_i32(a,uint32(l0))
Fn15273(m,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
d=c
goto c
}
func Fn16620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,ao,b,x,o,G,ap,aq,H,I,ar,g,as,j,at,J int32
var K,au,av,aw,ax,ay,az,y,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,L,aJ,aK,N,O,P,Q,aL,aM,aN,aO,A,t,R,aP int32
var aQ,aR,aS,aT,aU,k,u,B,aV,S,r,aW,aX,aY,aZ,T int32
var v,z,U,V,a0,W,a1,X,a2,a3,C,D,E,Y,a4,a5 int32
var Z,aa,ab,p,l,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,ac int32
var bg,bh,s,bi,bj,bk,bl,bm,bn,bo,ad,c,d,e,bp,bq int32
var br,bs,bt,w,bu,F,n,h,ae,af,ag,ah,ai,bv,aj,bw int32
var bx,by,ak,al,i,q,bz,am,bA,bB,an int32
var bC,bD,bE,bF int64
f=0
ao=m.G0
b=ao-80
m.G0=b
if l2==f{goto l
}
x= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(l0)+2596)
G= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(G)+116)
aq=int32(*_u8(a,uint32(ap)+40))
if aq&8!=0{goto g
}
H= *_i32(a,uint32(G))
if H<772{goto g
}
if H!=65536{goto m
}
g:I=4
if uint32(l2)<32{w=I
goto d
}
ar= *_i32(a,uint32(l0)+2200)
if ar!=0{w=I
goto d
}
n:g=Fn16621(m,o)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g==0{goto o
}
j=Fn18029(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if j==0{goto p
}
J= *_i32(a,uint32(o)+368)
if J==0{goto q
}
aL= *_i32(a,uint32(l0)+32)
aM= *_i32(a,uint32(g))
aN=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aL,l1,l1+16,j,aM,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
A=aN
r:if A<0{goto s
}
switch A{case 0:c=l2
d=4
e=f
goto b
default:case 2:t=6
goto f
}
t=5
f:R= *_i32(a,uint32(g))
if R!=0{goto t
}
aR= *_i32(a,uint32(g)+4)
if aR!=0{goto u
}
v:c=l2
d=1
e=f
b:Fn18030(m,j)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(g))
Fn18459(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn16656(m,g)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn18829(m,g,9134275,5032)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
F=c
n=d
h=e
w:if uint32(n)<3{goto x
}
ae= *_i32(a,uint32(l0)+2596)
af= *_i32(a,uint32(ae)+640)
if af==0{goto y
}
ag=1
ah=16
if uint32(ah)<=uint32(F){goto z
}
ai=F
A:bv= *_i32(a,uint32(ae)+644)
aj=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,h,l1,ai,n,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
switch aj-1{case 0:goto B
case 1:goto C
case 2,3:goto D
default:i=ag
q=h
}
c:bz= *_i32(a,uint32(l0)+2200)
if bz!=0{goto E
}
h:if 6<uint32(i){goto e
}
if int32(1)<<(uint(i)%32)&88==0{goto e
}
*_i32(a,uint32(l0)+2132)=1
e: *_i32(a,uint32(l5))=q
m.G0=b+80
return i
d:Fn18030(m,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
F=l2
n=w
h=f
goto w
l:w=3
goto d
m:if 32<=uint32(l2){goto n
}
w=4
goto d
a:return 0
o:w=0
goto d
p:c=l2
d=0
e=f
goto b
i:c=ad
d=4
e=0
goto b
j:u=1
if k==0{c=l2
d=u
e=f
goto b
}
B=Fn18070(m,j)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if B<0{c=l2
d=u
e=f
goto b
}
S=B+16
if uint32(l2)<=uint32(S+k){goto F
}
r=l2-k
aW=Fn16623(m,g,l1,r)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<=0{c=r
d=u
e=f
goto b
}
aY=Fn16624(m,g,b,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<=0{c=r
d=u
e=f
goto b
}
T=l1+r
v=0
if k==v{goto G
}
if k!=1{goto H
}
E=v
Y=v
I:a4=int32(*_u8(a,uint32(b+E)))
a5=int32(*_u8(a,uint32(T+E)))
Z=Y|(a4^a5)
J:aa=Z
K:if aa!=0{goto L
}
ab=l1+B+16
*_i32(a,uint32(b)+76)=ab
p=r-S
l=Fn18826(m,p,9134275,3345)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if l!=0{goto M
}
N:Fn18829(m,l,9134275,3347)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=p
d=u
e=f
goto b
u:aS= *_i32(a,uint32(g)+4)
aT=Fn18692(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
k=aT
goto j
q:K= *_i32(a,uint32(o)+364)
if K!=0{goto O
}
bC= *_i64(a,uint32(l1))
bD= *_i64(a,uint32(o)+344)
bE= *_i64(a,uint32(l1+8))
bF= *_i64(a,uint32(o+352))
if bC^bD|(bE^bF)!=0{ad=l2
goto i
}
ay= *_i32(a,uint32(x))
az= *_i32(a,uint32(x)+672)
y=Fn18049(m,ay,9323543,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if y==0{goto k
}
aB= *_i32(a,uint32(o)+360)
aC=Fn16622(m,g,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<=0{goto k
}
aE= *_i32(a,uint32(o)+360)
aF=Fn18042(m,j,y,aE+32,l1+16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if 0<aF{goto P
}
k:Fn18028(m,y)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto v
O:au= *_i32(a,uint32(l0)+32)
av= *_i32(a,uint32(g)+4)
aw=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,au,l1,l1+16,j,av,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
A=aw
goto r
P:Fn18028(m,y)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
L= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(L)+116)
aK=int32(*_u8(a,uint32(aJ)+40))
if aK&8!=0{goto Q
}
N=5
O= *_i32(a,uint32(L))
if O==65536{goto R
}
P=6
S:if O<772{goto T
}
Q=P
U:t=Q
goto f
Q:t=5
goto f
R:P=N
goto S
T:Q=N
goto U
s:c=l2
d=1
e=f
goto b
t:aP=Fn18461(m,R)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
k=aP
goto j
F:c=l2
d=4
e=f
goto b
G:aa=0
goto K
H:z=v
U=v
V:V=b+z
a0=int32(*_u8(a,uint32(V)))
W=T+z
a1=int32(*_u8(a,uint32(W)))
X=1
a2=int32(*_u8(a,uint32(V+X)))
a3=int32(*_u8(a,uint32(W+X)))
C=U|(a0^a1)|(a2^a3)
D=z+2
if k&-2!=D{z=D
U=C
goto V
}
if k&1==0{Z=C
goto J
}
E=D
Y=C
goto I
L:c=r
d=4
e=f
goto b
W:ba= *_i32(a,uint32(b)+72)
bb=Fn18040(m,j,l+ba,b+68)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb<=0{goto X
}
*_i32(a,uint32(b)+76)=l
be= *_i32(a,uint32(b)+72)
bf= *_i32(a,uint32(b)+68)
ac=be+bf
*_i32(a,uint32(b)+72)=ac
bg= *_i32(a,uint32(x))
bh= *_i32(a,uint32(x)+672)
s=Fn16352(m,0,b+76,ac,bg,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+72)
bk= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+72)=bj+(l-bk)
Fn18829(m,l,9134275,3361)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if s==0{goto Y
}
bm= *_i32(a,uint32(b)+72)
if bm==0{goto Z
}
Fn16556(m,s)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aa:c=p
d=4
e=0
goto b
M:a7=Fn18037(m,j,l,b+72,ab,p)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 0<a7{goto W
}
goto N
Y:Fn17914(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ad=p
goto i
Z:if l4==0{goto ab
}
if l4!=0{goto ac
}
ad: *_i32(a,uint32(s)+584)=l4
c=p
d=t
e=s
goto b
X:Fn18829(m,l,9134275,3352)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto aa
ab:c=p
d=t
e=s
goto b
ac:base.MemoryCopy(m,s+588,l3,l4)
goto ad
x:i=n
q=h
goto c
y:i=n
q=h
goto c
D:if uint32(n)<5{i=ag
q=h
goto c
}
if aj==3{goto ae
}
al=6
af:i=al
q=h
goto c
C:Fn16556(m,h)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if uint32(n-5)<4294967294{goto ag
}
ak=n
ah:i=ak
q=0
goto c
B:Fn16556(m,h)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
i=2
q=0
goto c
z:ai=ah
goto A
ag:ak=4
goto ah
ae:al=5
goto af
E:am= *_i32(a,uint32(l0)+12)
bA= *_i32(a,uint32(am)+116)
bB=int32(*_u8(a,uint32(bA)+40))
if bB&8!=0{goto e
}
an= *_i32(a,uint32(am))
if an<772{goto e
}
if an==65536{goto e
}
goto h
goto h
}
func Fn17550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,T,b,U,k,V,g,W,X,v,Y,w,l,Z,aa,ab int32
var x,ac,h,n,ad,ae,af,o,ag,ah,y,ai,p,aj,ak,al int32
var z,am,an,ao,ap,aq,j,A,q,ar,as,at,B,au,av,aw int32
var ax,C,D,r,ay,az,E,aA,aB,F,aC,aD,aE,s,aF,G int32
var aG,aH,aI,aJ,H,aK,aL,aM,aN,t,aO,aP,aQ,u,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,I,e,a1,a2,a3,J,a4,a5 int32
var a6,a7,a8,a9,K,ba,L,i,bb,N,O,bc,bd,be,bf,P int32
var bg,bh,bi,Q,bj,R,c,d,bk,bl,bm,bn,bo int32
var S,bp,bq int64
f=0
T=m.G0
b=T-224
m.G0=b
*_i32(a,uint32(b)+220)=f
*_i32(a,uint32(b)+216)=f
*_i32(a,uint32(b)+212)=f
if l5==f{goto f
}
U= *_i32(a,uint32(l5))
k=U
g:V= *_i32(a,uint32(l5)+12)
g= *_i32(a,uint32(V)+64)
if g==0{goto h
}
w= *_i32(a,uint32(g)+8)
if w==0{goto i
}
D= *_i32(a,uint32(w)+108)
if D!=0{goto j
}
k:if k==0{goto l
}
G=1172
aG= *_i32(a,uint32(k))
aH= *_i32(a,uint32(g))
if aH!=G{goto m
}
H=G
n:aK=Fn19077(m,b+32,aG,H)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto o
}
aP= *_i32(a,uint32(g)+8)
aQ=int32(*_u8(a,uint32(aP)+8))
if aQ&4!=0{goto p
}
u= -1
q:if l1==0{goto e
}
aR= *_i32(a,uint32(b)+32)
aS=Fn19055(m,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn17141(m,l1,aS,u,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto e
}
c=0
d=0
b:bk= *_i32(a,uint32(b)+220)
Fn18831(m,bk,d,9125970,287)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+212)
Fn18831(m,c,bm,9125970,288)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(b)+216)
m.G0=b+224
return bo
f:k=0
goto g
h:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9125970,176,8425456)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
v=0
Fn17930(m,13,217,v,v)
a=m.M
Y=m.ExcPending
if Y==0{c=0
d=f
goto b
}
a:return 0
c:R=0
c=R
d=R
goto b
d:I=0
e=Fn17089(m,l4,b+220,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if e<=0{goto r
}
a5= *_i32(a,uint32(b)+220)
a6=Fn18455(m,l5,0,b+212,a5,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto s
}
L= *_i32(a,uint32(b)+212)
*_i32(a,uint32(b)+216)=L
i=Fn18826(m,L,9125970,268)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
N= *_i32(a,uint32(b)+220)
if i!=0{goto t
}
O=0
u:if O==0{goto v
}
bc=Fn18455(m,l5,i,b+216,N,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto w
}
bh= *_i32(a,uint32(b)+216)
Fn17053(m,l3,i,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Q=0
bj= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l3)+12)=Q|bj&-16|8
c=Q
d=e
goto b
i:l= *_i32(a,uint32(l5)+12)
if l!=0{goto x
}
y:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9125970,188,8425456)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
x=0
Fn17930(m,13,217,x,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
z:h=b+160
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=128
*_i32(a,uint32(h)+8)=b+32
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=9021160
n=b+12
*_i32(a,uint32(n)+16)=0
S=0
*_i64(a,uint32(n)+8)=S
*_i64(a,uint32(n))=S
ad= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+196)=ad
bp= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+188)=bp
bq= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+180)=bq
ae=Fn18630(m,l,b+160)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{goto c
}
o= *_i32(a,uint32(b)+176)
if o==0{goto A
}
if l1!=0{goto B
}
C:if l2==0{goto d
}
aq=m.G0
j=aq-16
m.G0=j
*_i32(a,uint32(j)+12)=b+32
A=0
q=Fn17138(m,A,j+12,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if q==0{goto D
}
av=Fn17146(m,l2,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17140(m,q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
C=av
E:m.G0=j+16
if C!=0{goto d
}
goto c
x:Z=int32(*_u16(a,uint32(l)))
if Z&49648!=0{goto z
}
goto y
A:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9125970,200,8425456)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y=0
Fn17930(m,13,198,y,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
B: *_i32(a,uint32(b)+12)=b+32
p=Fn17138(m,0,b+12,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if p==0{goto F
}
an=Fn17146(m,l1,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17140(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if an==0{goto c
}
goto C
F:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9125970,153,9233314)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
z=0
Fn17930(m,13,110,z,z)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
D:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9125970,153,9233314)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
B=0
Fn17930(m,13,110,B,B)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
C=A
goto E
j:r=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l5,l0,l4,l1,l2,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if r==1{goto G
}
E=0
if r<=E{goto H
}
if r!=2{goto d
}
goto k
G:az= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+216)=az
goto c
H:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9125970,222,8425456)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
F=0
Fn17930(m,13,524294,F,F)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=0
d=E
goto b
l:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9125970,231,8425456)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
s=0
Fn17930(m,13,217,s,s)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=0
d=s
goto b
m:aI= *_i32(a,uint32(g)+8)
aJ= *_i32(a,uint32(aI))
H=aJ
goto n
o:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9125970,242,8425456)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t=0
Fn17930(m,13,198,t,t)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=0
d=t
goto b
p:u=5
goto q
e:if l2==0{goto d
}
aW= *_i32(a,uint32(b)+32)
aX=Fn19055(m,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn17141(m,l2,aX,u,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto d
}
c=0
d=0
goto b
r: *_i32(a,uint32(b)+216)=0
Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9125970,258,8425456)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
J=0
Fn17930(m,13,786691,J,J)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
c=I
d=0
goto b
s: *_i32(a,uint32(b)+216)=0
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9125970,264,8425456)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
K=0
Fn17930(m,13,524294,K,K)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=I
d=e
goto b
t:O=N
goto u
v: *_i32(a,uint32(b)+216)=0
c=i
d=e
goto b
w: *_i32(a,uint32(b)+216)=0
Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9125970,276,8425456)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
P=0
Fn17930(m,13,524294,P,P)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=i
d=e
goto b
}
func Fn17582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,d,aJ,aK,aL,aM,b,c,Z,e,G,q,h,r,aa,f int32
var ab,ac,ad,ae,k,aN,H,I,s,t,aO,i,u,af,l,aP int32
var aQ,aR,ag,ah,ai,aj,aS,n,aT,J,aU,K,aV,o,ak,al int32
var am,aW,v,an,ao,p,ap,L,g,aq,ar,N,O,as,aX,at int32
var w,P,aY,x,y,au,aZ,Q,R,z,A,a0,av,a1,a2,a3 int32
var a4,a5,a6,aw,S,T,B,ax,j,ay,U,V,az,W,C,a7 int32
var a8,a9,aA,ba,bb,aB,aC,X,Y,bc,aD,aE,aF,aG,aH,D int32
var E,bd,be,aI,bf,bg int32
F=0
d=Fn17400(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if d==0{aH=F
goto g
}
aK=Fn37997(m,l3)
a=m.M
aL=Fn17402(m,d,aK+1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto h
}
b=l3
c=F
Z=F
b:e=int32(*_i8(a,uint32(b)))
if e<0{goto e
}
G= *_i32(a,uint32(l0)+4)
q=int32(*_u16(a,uint32(G+e<<1)))
if q&64!=0{goto q
}
if q&1024!=0{goto r
}
if q&32!=0{goto s
}
if q&8!=0{goto i
}
if e!=36{goto e
}
o=int32(*_u8(a,uint32(b)+1))
ak= *_i32(a,uint32(l0)+12)
if ak==0{goto j
}
if o==123{goto j
}
if o!=40{goto e
}
j:if o==123{goto t
}
if o!=40{goto u
}
am=41
v:aW=int32(*_u8(a,uint32(b)+2))
v=aW
an=0
ao=am
p=b+2
w:ap=0
if base.I32_extend8_s(v)<ap{S=v
T=p
goto k
}
L=v
g=p
x:aq=L&255
ar=int32(*_u16(a,uint32(G+aq<<1)))
if ar&263==0{goto y
}
z:N=g+1
O=int32(*_i8(a,uint32(N)))
if 0<=O{L=O
g=N
goto x
}
S=O
T=N
k:B=S
ax=p
j=T
ay=l1
U=ap
V=Z
A:az=0
*_u8(a,uint32(j))=uint8(az)
if an==az{goto B
}
W=j
C:C=Fn17569(m,l0,ay,ax)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if U!=0{goto D
}
E: *_u8(a,uint32(j))=uint8(B)
if C==0{goto F
}
a8=Fn37997(m,C)
a=m.M
a9= *_i32(a,uint32(d))
aA=a8+(b-W)+a9
if 65536<uint32(aA){goto G
}
ba=Fn17403(m,d,aA)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto H
}
aB=int32(*_u8(a,uint32(C)))
if aB!=0{goto I
}
aG=c
J: *_u8(a,uint32(j))=uint8(B)
b=W
c=aG
Z=V
goto b
h:Fn17401(m,d)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9130627,D,8405966)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
aI=0
Fn17930(m,14,E,aI,aI)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto h
g:return aH
a:return 0
l:S=aw
T=g
goto k
i:a1= *_i32(a,uint32(d)+4)
a2=0
*_u8(a,uint32(a1+c))=uint8(a2)
a3= *_i32(a,uint32(l2))
Fn18829(m,a3,9130627,784)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l2))=a5
Fn18829(m,d,9130627,786)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
aH=1
goto g
e:a0= *_i32(a,uint32(d)+4)
*_u8(a,uint32(a0+c))=uint8(e)
av=1
b=b+av
c=c+av
goto b
q:h=b
r=c
K:aa=h+1
f=int32(*_i8(a,uint32(h)+1))
if f<0{s=aa
t=f
goto d
}
ab=1
if f==e{H=f
I=ab
goto m
}
ac= *_i32(a,uint32(l0)+4)
ad=int32(*_u16(a,uint32(ac+f<<1)))
if ad&8!=0{H=f
I=ab
goto m
}
if ad&32==0{s=aa
t=f
goto d
}
ae=h+2
k=int32(*_i8(a,uint32(h)+2))
if k<0{s=ae
t=k
goto d
}
aN=int32(*_u8(a,uint32(ac+k<<1)))
if aN&8==0{s=ae
t=k
goto d
}
H=k
I=2
m:b=h+I+base.B2i32(H==e)
c=r
goto b
d:aO= *_i32(a,uint32(d)+4)
*_u8(a,uint32(aO+r))=uint8(t)
h=s
r=r+1
goto K
r:i=b
u=c
L:af=i+1
l=int32(*_i8(a,uint32(i)+1))
if 0<=l{goto M
}
N:if l!=e{ai=l
aj=af
goto n
}
aR=int32(*_u8(a,uint32(i)+2))
if aR==e&255{goto O
}
ag=e
P:if ag==e{goto Q
}
ah=af
R:b=ah
c=u
goto b
n:aS= *_i32(a,uint32(d)+4)
*_u8(a,uint32(aS+u))=uint8(ai)
i=aj
u=u+1
goto L
O:ai=e
aj=i+2
goto n
M:aP= *_i32(a,uint32(l0)+4)
aQ=int32(*_u8(a,uint32(aP+l<<1)))
if aQ&8!=0{ag=l
goto P
}
goto N
Q:ah=i+2
goto R
s:n=int32(*_i8(a,uint32(b)+1))
if 0<=n{goto S
}
T:J=(n-98)&255
if 18<uint32(J){K=n
goto o
}
if int32(base.Ui32(int32(331777))>>(uint(J)%32))&1==0{K=n
goto o
}
aU=int32(*_u8(a,uint32(J)+uint32(_consts[33])))
K=aU
o:aV= *_i32(a,uint32(d)+4)
*_u8(a,uint32(aV+c))=uint8(K)
b=b+2
c=c+1
goto b
S:aT=int32(*_u8(a,uint32(G+n<<1)))
if aT&8!=0{goto i
}
goto T
t:am=125
goto v
u:al=1
v=o
an=al
ao=0
p=b+al
goto w
p:if aq!=58{aw=L
goto l
}
as=58
aX=int32(*_u8(a,uint32(g+1)))
if aX!=as{aw=as
goto l
}
at=0
*_u8(a,uint32(g))=uint8(at)
w=g+2
P=int32(*_i8(a,uint32(w)))
if P<at{goto U
}
aY= *_i32(a,uint32(l0)+4)
x=P
y=w
V:au=int32(*_u16(a,uint32(aY+x&255<<1)))
if au&263==0{goto W
}
X:Q=y+1
R=int32(*_i8(a,uint32(Q)))
if 0<=R{x=R
y=Q
goto V
}
z=R
A=Q
f:B=z
ax=w
j=A
ay=p
U=g
V=58
goto A
y:if ak==0{goto p
}
if ar&4096==0{goto p
}
goto z
U:z=P
A=w
goto f
W:aZ= *_i32(a,uint32(l0)+12)
if aZ==0{z=x
A=y
goto f
}
if au&4096==0{z=x
A=y
goto f
}
goto X
B:if base.I32_extend8_s(B)==ao{W=j+1
goto C
}
D=737
E=102
goto c
D: *_u8(a,uint32(U))=uint8(V)
goto E
F:D=757
E=104
goto c
G:D=762
E=116
goto c
H:D=766
E=524295
goto c
I:aC=aB
X=C+1
Y=c
Y:bc= *_i32(a,uint32(d)+4)
*_u8(a,uint32(bc+Y))=uint8(aC)
aD=1
aE=Y+aD
aF=int32(*_u8(a,uint32(X)))
if aF!=0{aC=aF
X=X+aD
Y=aE
goto Y
}
aG=aE
goto J
}
func Fn19161(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,aB,aC,I,aD,aE,aF,B,aG,aH,J,aI,aJ,aK,aL,aM int32
var g,l,aN,b,aO,aP,aQ,aR,aS,aT,K,aU,L,N,aV,aW int32
var O,aX,n,aY,P,aZ,Q,e,a0,a1,R,i,o,a2,a3,a4 int32
var f,S,a5,T,U,a6,V,a7,a8,W,X,a9,Y,ba,C,d int32
var bb,Z,j,p,bc,bd,be,c,bf,bg,bh,bi,bj,bk,bl,bm int32
var aa,bn,ab,bo,bp,ac,bq,q,br,ad,bs,ae,bt,bu,D,bv int32
var bw,bx,af,by,bz,ag,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var ah,ai,r,bK,bL,bM,bN,bO,aj,bP,ak,bQ,s,al,E,bR int32
var am,an,ao,ap,aq,ar,bS,t,h,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,u,as,F,b5,at,au,av,aw,ax,ay,b6 int32
var v,b7,b8,az,G,b9,aA,w,x,y,ca,cb,H,cc,z,A int32
var cd,ce,cf,cg,ch,ci int32
_,_=bV,b0
k=0
if l2!=0{goto r
}
s:if l3!=0{goto t
}
u:if l0==0{goto v
}
aE= *_i32(a,uint32(l0)+4)
if aE!=0{goto w
}
if l1!=0{goto x
}
y:g=0
c:if l3|l4==0{b=k
goto h
}
l=Fn19435(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l!=0{goto z
}
A:if l!=0{b=l
goto h
}
w=524303
x=0
y=81
d:Fn17928(m)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn17929(m,9122759,y,8902196)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
H=0
Fn17930(m,35,w,H,H)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
z=H
A=x
e:if l2!=0{goto B
}
C:if l3!=0{goto D
}
E:Fn20024(m,z)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn19522(m,A)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
return 0
r: *_i32(a,uint32(l2))=0
goto s
t: *_i32(a,uint32(l3))=0
goto u
v:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9122759,49,8902196)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
I=0
Fn17930(m,35,105,I,I)
a=m.M
aD=m.ExcPending
if aD==0{return 0
}
a:return 0
w:if l1!=0{goto F
}
G:B=0
aG=Fn19165(m,l0,B,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{g=B
goto c
}
J=9844351
aI=Fn19165(m,l0,J,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{g=J
goto c
}
w=113
x=k
y=67
goto d
H:aK=Fn19165(m,l0,l1,-1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{g=l1
goto c
}
w=113
x=k
y=71
goto d
F:aF=int32(*_u8(a,uint32(l1)))
if aF!=0{goto H
}
goto G
x:aM=int32(*_u8(a,uint32(l1)))
if aM!=0{g=l1
goto c
}
goto y
h:aO= *_i32(a,uint32(l0)+8)
aP= *_i32(a,uint32(aO)+16)
aQ=Fn19065(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=21{goto I
}
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(L)+20)
if N==0{goto J
}
n=L+24
if n==0{goto K
}
aY= *_i32(a,uint32(n))
P=aY
L:if n==0{goto M
}
aZ= *_i32(a,uint32(n)+4)
Q=aZ
N:e=Fn17062(m,N,24338732,P,Q)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if e!=0{goto O
}
P:C=0
i:d=C
j:if d!=0{goto Q
}
R:az=0
G=Fn17921(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if G&-8388608==50331648{z=az
A=b
goto e
}
if G<0{goto S
}
aA=8388607
T:if aA&G==156{z=az
A=b
goto e
}
w=114
x=b
y=90
goto d
z: *_i32(a,uint32(l)+24)=11798
goto A
I:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9132852,199,8597027)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=0
Fn17930(m,35,121,K,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=0
goto j
J:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9132852,204,8597027)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
O=0
Fn17930(m,35,101,O,O)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=0
goto j
K:P=0
goto L
M:Q=0
goto N
O:if e==0{goto U
}
a1= *_i32(a,uint32(e))
R=a1
V:if R<=0{C=e
goto i
}
i=0
W:o=0
if e==o{f=o
goto f
}
if i<0{f=o
goto f
}
a2= *_i32(a,uint32(e))
if a2<=i{f=o
goto f
}
a3= *_i32(a,uint32(e)+4)
a4= *_i32(a,uint32(a3+i<<2))
f=a4
f:S= *_i32(a,uint32(l0)+8)
a5= *_i32(a,uint32(S)+24)
*_i32(a,uint32(f)+24)=a5
T= *_i32(a,uint32(S)+28)
U= *_i32(a,uint32(f)+28)
if U!=0{goto X
}
Y:if T==0{goto k
}
V=Fn18840(m,T,9134218,501)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(f)+28)=V
if V!=0{goto k
}
W=0
Z:if W!=0{goto aa
}
Fn19451(m,e,11794)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto P
U:R= -1
goto V
X:Fn18829(m,U,9134218,497)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(f)+28)=0
goto Y
k:Fn19203(m,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
W=1
goto Z
aa:X=i+1
if e==0{goto ab
}
a9= *_i32(a,uint32(e))
Y=a9
ac:if X<Y{i=X
goto W
}
C=e
goto i
ab:Y= -1
goto ac
Q:if d==0{goto ad
}
bb= *_i32(a,uint32(d))
Z=bb
ae:if 0<Z{goto af
}
ag:Fn19451(m,d,11794)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
s=0
if b==s{t=s
goto l
}
al= *_i32(a,uint32(b))
if al==0{t=s
goto l
}
E= *_i32(a,uint32(b)+4)
bR= *_i32(a,uint32(E))
am=1
an=al-am
if an!=0{goto ah
}
aq=am
ar=s
ai: *_i32(a,uint32(b))=ar
bS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=aq|base.B2i32(bS!=0)
t=bR
l:if t!=0{goto aj
}
ak:Fn19439(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
return 1
m:Fn19451(m,d,11794)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto R
ad:Z= -1
goto ae
af:j=k
al:p=0
if d==p{c=p
goto g
}
if j<0{c=p
goto g
}
bc= *_i32(a,uint32(d))
if bc<=j{c=p
goto g
}
bd= *_i32(a,uint32(d)+4)
be= *_i32(a,uint32(bd+j<<2))
c=be
g:bf= *_i32(a,uint32(c)+16)
bg=Fn19065(m,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
switch bg-21{case 0:goto am
default:case 5:goto an
}
ao:aj=j+1
if d==0{goto ap
}
bP= *_i32(a,uint32(d))
ak=bP
aq:if aj<ak{j=aj
goto al
}
goto ag
n:if r==0{goto m
}
bK= *_i32(a,uint32(c)+24)
bL= *_i32(a,uint32(c)+28)
bM=Fn19162(m,r,g,l2,b,bK,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn19451(m,r,11795)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bM==0{goto m
}
goto ao
an:bv= *_i32(a,uint32(c)+16)
bw=Fn19065(m,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==26{goto ar
}
ai=0
as:r=ai
goto n
am:bi= *_i32(a,uint32(c)+16)
bj=Fn19065(m,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=21{goto at
}
ab= *_i32(a,uint32(c)+20)
if ab==0{goto au
}
q=c+24
if q==0{goto av
}
br= *_i32(a,uint32(q))
ad=br
aw:if q==0{goto ax
}
bs= *_i32(a,uint32(q)+4)
ae=bs
ay:bt=Fn17062(m,ab,24338684,ad,ae)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
D=bt
o:r=D
goto n
at:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9132852,78,9143962)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
aa=0
Fn17930(m,35,121,aa,aa)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
D=0
goto o
au:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9132852,83,9143962)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ac=0
Fn17930(m,35,101,ac,ac)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
D=0
goto o
av:ad=0
goto aw
ax:ae=0
goto ay
ar:af= *_i32(a,uint32(c)+20)
if af==0{goto az
}
bB= *_i32(a,uint32(af)+4)
bC= *_i32(a,uint32(bB)+4)
bD= *_i32(a,uint32(c)+20)
bE= *_i32(a,uint32(bD)+4)
bF= *_i32(a,uint32(bE)+8)
bG= *_i32(a,uint32(c)+24)
bH= *_i32(a,uint32(c)+28)
bI=Fn19158(m,bC,24338684,g,-1,bF,bG,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ah=bI
aA:ai=ah
goto as
az:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9132852,159,9141943)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ag=0
Fn17930(m,35,101,ag,ag)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ah=0
goto aA
ap:ak= -1
goto aq
ah:ao=an<<2
if ao!=0{goto aB
}
aC:ap= *_i32(a,uint32(b))
aq=base.B2i32(ap<3)
ar=ap-1
goto ai
aB:base.MemoryCopy(m,E,E+4,ao)
goto aC
aj:h=t
aD:if l2==0{goto b
}
if l3==0{goto b
}
bT= *_i32(a,uint32(l2))
if bT==0{goto b
}
bU= *_i32(a,uint32(l3))
if bU!=0{goto b
}
bV=Fn17932(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(l2))
bY=Fn19830(m,h,bX)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn17933(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if bY==0{goto b
}
*_i32(a,uint32(l3))=h
p:u=0
if b==u{v=u
goto q
}
as= *_i32(a,uint32(b))
if as==0{v=u
goto q
}
F= *_i32(a,uint32(b)+4)
b5= *_i32(a,uint32(F))
at=1
au=as-at
if au!=0{goto aE
}
ax=at
ay=u
aF: *_i32(a,uint32(b))=ay
b6= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=ax|base.B2i32(b6!=0)
v=b5
q:if v!=0{h=v
goto aD
}
goto ak
b:if l4!=0{goto aG
}
Fn20024(m,h)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto p
aG:b2=Fn19823(m,l4,h,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{z=h
A=b
goto e
}
goto p
aE:av=au<<2
if av!=0{goto aH
}
aI:aw= *_i32(a,uint32(b))
ax=base.B2i32(aw<3)
ay=aw-1
goto aF
aH:base.MemoryCopy(m,F,F+4,av)
goto aI
S:aA=2147483647
goto T
B:cd= *_i32(a,uint32(l2))
Fn18570(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(l2))=0
goto C
D:cf= *_i32(a,uint32(l3))
Fn20024(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l3))=0
goto E
}
func Fn20156(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Y,L,r,s,g,Z,N,aa,O,ab,P,ac,V,W,f,n int32
var o,p,q,Q,ad,t,u,ae,v,c,af,w,ag,x,ah,h int32
var ai,aj,ak,al,am,i,an,ao,ap,aq,ar,j,as,at,au,av int32
var aw,k,ax,y,z,ay,A,d,az,B,aA,C,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,X,aM,aN,aO,aP,aQ,D,aR,E int32
var F,aS,G,e,aT,l,H,aU,I,J,aV,b,R,K,aW,aX int32
var aY,aZ,a0,S,a1,a2,a3,a4,a5,T,a6,a7,a8,a9,ba,U int32
Y= *_i32(a,uint32(l2)+12)
L= *_i32(a,uint32(l0)+12)
r=16
s= -16711936
g=8
Z= *_i32(a,uint32(l2)+8)
N= *_i32(a,uint32(l0)+8)
aa= *_i32(a,uint32(l2)+4)
O= *_i32(a,uint32(l0)+4)
ab= *_i32(a,uint32(l2))
P= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(l2)+240)
V=1
W=ac>>(uint(V)%32)
f=l2
n=Y^(int32(uint32((L^base.I32_rotr(L,r))&s)>>(uint(g)%32))^base.I32_rotr(L,g))
o=ab^(int32(uint32((P^base.I32_rotr(P,r))&s)>>(uint(g)%32))^base.I32_rotr(P,g))
p=Z^(int32(uint32((N^base.I32_rotr(N,r))&s)>>(uint(g)%32))^base.I32_rotr(N,g))
q=aa^(int32(uint32((O^base.I32_rotr(O,r))&s)>>(uint(g)%32))^base.I32_rotr(O,g))
Q=W-V
for{ad= *_i32(a,uint32(f+28))
t=255
u=2
ae= *_i32(a,uint32(p&t<<(uint(u)%32))+uint32(_consts[34]))
v=6
c=1020
af= *_i32(a,uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[35]))
w=14
ag= *_i32(a,uint32(int32(uint32(o)>>(uint(w)%32))&c)+uint32(_consts[36]))
x=22
ah= *_i32(a,uint32(int32(uint32(n)>>(uint(x)%32))&c)+uint32(_consts[37]))
h=ad^(ae^(af^(ag^ah)))
ai= *_i32(a,uint32(f+24))
aj= *_i32(a,uint32(q&t<<(uint(u)%32))+uint32(_consts[34]))
ak= *_i32(a,uint32(int32(uint32(o)>>(uint(v)%32))&c)+uint32(_consts[35]))
al= *_i32(a,uint32(int32(uint32(n)>>(uint(w)%32))&c)+uint32(_consts[36]))
am= *_i32(a,uint32(int32(uint32(p)>>(uint(x)%32))&c)+uint32(_consts[37]))
i=ai^(aj^(ak^(al^am)))
an= *_i32(a,uint32(f+20))
ao= *_i32(a,uint32(o&t<<(uint(u)%32))+uint32(_consts[34]))
ap= *_i32(a,uint32(int32(uint32(n)>>(uint(v)%32))&c)+uint32(_consts[35]))
aq= *_i32(a,uint32(int32(uint32(p)>>(uint(w)%32))&c)+uint32(_consts[36]))
ar= *_i32(a,uint32(int32(uint32(q)>>(uint(x)%32))&c)+uint32(_consts[37]))
j=an^(ao^(ap^(aq^ar)))
as= *_i32(a,uint32(f+16))
at= *_i32(a,uint32(n&t<<(uint(u)%32))+uint32(_consts[34]))
au= *_i32(a,uint32(int32(uint32(p)>>(uint(v)%32))&c)+uint32(_consts[35]))
av= *_i32(a,uint32(int32(uint32(q)>>(uint(w)%32))&c)+uint32(_consts[36]))
aw= *_i32(a,uint32(int32(uint32(o)>>(uint(x)%32))&c)+uint32(_consts[37]))
k=as^(at^(au^(av^aw)))
if Q!=0{ax= *_i32(a,uint32(f+44))
y=255
z=2
ay= *_i32(a,uint32(i&y<<(uint(z)%32))+uint32(_consts[34]))
A=6
d=1020
az= *_i32(a,uint32(int32(uint32(j)>>(uint(A)%32))&d)+uint32(_consts[35]))
B=14
aA= *_i32(a,uint32(int32(uint32(k)>>(uint(B)%32))&d)+uint32(_consts[36]))
C=22
aB= *_i32(a,uint32(int32(uint32(h)>>(uint(C)%32))&d)+uint32(_consts[37]))
aC= *_i32(a,uint32(f+40))
aD= *_i32(a,uint32(j&y<<(uint(z)%32))+uint32(_consts[34]))
aE= *_i32(a,uint32(int32(uint32(k)>>(uint(A)%32))&d)+uint32(_consts[35]))
aF= *_i32(a,uint32(int32(uint32(h)>>(uint(B)%32))&d)+uint32(_consts[36]))
aG= *_i32(a,uint32(int32(uint32(i)>>(uint(C)%32))&d)+uint32(_consts[37]))
aH= *_i32(a,uint32(f+36))
aI= *_i32(a,uint32(k&y<<(uint(z)%32))+uint32(_consts[34]))
aJ= *_i32(a,uint32(int32(uint32(h)>>(uint(A)%32))&d)+uint32(_consts[35]))
aK= *_i32(a,uint32(int32(uint32(i)>>(uint(B)%32))&d)+uint32(_consts[36]))
aL= *_i32(a,uint32(int32(uint32(j)>>(uint(C)%32))&d)+uint32(_consts[37]))
X=f+32
aM= *_i32(a,uint32(X))
aN= *_i32(a,uint32(h&y<<(uint(z)%32))+uint32(_consts[34]))
aO= *_i32(a,uint32(int32(uint32(i)>>(uint(A)%32))&d)+uint32(_consts[35]))
aP= *_i32(a,uint32(int32(uint32(j)>>(uint(B)%32))&d)+uint32(_consts[36]))
aQ= *_i32(a,uint32(int32(uint32(k)>>(uint(C)%32))&d)+uint32(_consts[37]))
f=X
n=ax^(ay^(az^(aA^aB)))
o=aM^(aN^(aO^(aP^aQ)))
p=aC^(aD^(aE^(aF^aG)))
q=aH^(aI^(aJ^(aK^aL)))
Q=Q-1
continue
}
break
break
}
D=l2+W<<5
aR= *_i32(a,uint32(D))
E=255
F=2
aS=int32(*_u8(a,uint32(h&E<<(uint(F)%32))+uint32(_consts[36])))
G=14
e=1020
aT=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(G)%32))&e)+uint32(_consts[38])))
l=16
H=22
aU=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(H)%32))&e)+uint32(_consts[39])))
I=24
J=6
aV=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(J)%32))&e)+uint32(_consts[40])))
b=8
R=aR^(aS|(aT<<(uint(l)%32)|aU<<(uint(I)%32)|aV<<(uint(b)%32)))
K= -16711936
*_i32(a,uint32(l1))=int32(uint32((R^base.I32_rotr(R,l))&K)>>(uint(b)%32))^base.I32_rotr(R,b)
aW= *_i32(a,uint32(D+4))
aX=int32(*_u8(a,uint32(k&E<<(uint(F)%32))+uint32(_consts[36])))
aY=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(G)%32))&e)+uint32(_consts[38])))
aZ=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(H)%32))&e)+uint32(_consts[39])))
a0=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(J)%32))&e)+uint32(_consts[40])))
S=aW^(aX|(aY<<(uint(l)%32)|aZ<<(uint(I)%32)|a0<<(uint(b)%32)))
*_i32(a,uint32(l1)+4)=int32(uint32((S^base.I32_rotr(S,l))&K)>>(uint(b)%32))^base.I32_rotr(S,b)
a1= *_i32(a,uint32(D+b))
a2=int32(*_u8(a,uint32(j&E<<(uint(F)%32))+uint32(_consts[36])))
a3=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(G)%32))&e)+uint32(_consts[38])))
a4=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(H)%32))&e)+uint32(_consts[39])))
a5=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(J)%32))&e)+uint32(_consts[40])))
T=a1^(a2|(a3<<(uint(l)%32)|a4<<(uint(I)%32)|a5<<(uint(b)%32)))
*_i32(a,uint32(l1)+8)=int32(uint32((T^base.I32_rotr(T,l))&K)>>(uint(b)%32))^base.I32_rotr(T,b)
a6= *_i32(a,uint32(D+12))
a7=int32(*_u8(a,uint32(i&E<<(uint(F)%32))+uint32(_consts[36])))
a8=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(G)%32))&e)+uint32(_consts[38])))
a9=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(H)%32))&e)+uint32(_consts[39])))
ba=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(J)%32))&e)+uint32(_consts[40])))
U=a6^(a7|(a8<<(uint(l)%32)|a9<<(uint(I)%32)|ba<<(uint(b)%32)))
*_i32(a,uint32(l1)+12)=int32(uint32((U^base.I32_rotr(U,l))&K)>>(uint(b)%32))^base.I32_rotr(U,b)
return
}
func Fn20549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,ag,o,N,O,g,j,c,p,q,r,k,l,n,s,ah int32
var ai,aj,P,ak,Q,al,am,R,S,an,A,ao,z,ap,aq,ar int32
var t,d,e,f,u,v,w,h,T,U,as,at,au,B,av,x int32
var V,aw,ax,C,ay,W,X,az,aA,D,aB,aC,aD,Y,aE,aF int32
var aG,aH,E,aI,Z,aJ,aK,F,aL,aa,aM,aN,aO,aP,aQ,aR int32
var G,aS,ab,aT,aU,aV,ac,ad,H,y,aW,I,ae,aX,af,aY int32
var aZ,a0,J,a1,a2,a3,a4,a5,a6,K,a7,a8,a9,L,ba,b int32
var bb,bc int64
i=0
ag=m.G0
o=ag-16
m.G0=o
if l0==i{b=i
goto b
}
N=1
if l1==0{b=N
goto b
}
O= *_i32(a,uint32(l1))
if O==0{b=N
goto b
}
g=l1
j=0
c=O
p=i
q=i
r=i
k=i
l=i
n=i
s=i
j:ah=int32(*_u8(a,uint32(c)))
switch ah-105{case 0:goto k
default:t=j
d=p
e=q
f=r
u=k
v=l
w=n
h=s
case 11:goto l
}
c:T=g+20
U= *_i32(a,uint32(T))
if U!=0{g=T
j=t
c=U
p=d
q=e
r=f
k=u
l=v
n=w
s=h
goto j
}
if d!=0{goto m
}
n:if h==0{goto g
}
aE=Fn18900(m,h,o+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto o
}
Z= *_i32(a,uint32(o)+12)
if uint32(Z-14)<=4294967288{goto p
}
aa=15-Z
aM= *_i32(a,uint32(l0)+4)
if aa==aM{goto g
}
*_i32(a,uint32(l0)+4)=aa
aN=int32(*_u8(a,uint32(l0)))
aO=aN&251
*_u8(a,uint32(l0))=uint8(aO)
g:if e!=0{goto q
}
r:af=1
if f==0{b=af
goto b
}
aY= *_i32(a,uint32(f)+4)
if aY!=5{goto s
}
a2= *_i32(a,uint32(f)+12)
if a2==4{goto t
}
Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9126856,141,8567994)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
K=0
Fn17930(m,57,109,K,K)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b=K
b:m.G0=o+16
return b
d:t=j
d=p
e=q
f=r
u=k
v=l
w=n
h=s
goto c
e:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9110844,z,8672905)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(o))=c
Fn17930(m,57,252,9040380,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=0
goto b
l:aj=int32(*_u8(a,uint32(c)+1))
switch aj-97{case 0:goto u
default:t=j
d=p
e=q
f=r
u=k
v=l
w=n
h=s
goto c
case 11:goto v
}
k:ai=Fn37990(m,8762365,c+1)
a=m.M
if ai!=0{goto d
}
if j==0{t=g
d=p
e=q
f=r
u=k
v=l
w=n
h=g
goto c
}
z=48
goto e
v:al=int32(*_u8(a,uint32(c)+2))
if al!=115{goto d
}
am=int32(*_u8(a,uint32(c)+3))
switch am-97{case 0:goto w
default:t=j
d=p
e=q
f=r
u=k
v=l
w=n
h=s
goto c
case 8:goto x
}
u:P=int32(*_u8(a,uint32(c)+2))
if P!=103{goto y
}
ak=int32(*_u8(a,uint32(c)+3))
Q=ak
z:if Q!=0{goto d
}
if l==0{t=j
d=g
e=q
f=r
u=k
v=g
w=n
h=s
goto c
}
z=63
goto e
y:Q=103-P
goto z
x:ao=Fn37990(m,9023374,c+4)
a=m.M
if ao!=0{goto d
}
if k==0{t=j
d=p
e=q
f=g
u=g
v=l
w=n
h=s
goto c
}
z=93
goto e
w:R=int32(*_u8(a,uint32(c)+4))
if R!=97{goto A
}
S=int32(*_u8(a,uint32(c)+5))
if S!=100{goto B
}
an=int32(*_u8(a,uint32(c)+6))
A=an
h:if A!=0{goto d
}
if n==0{t=j
d=p
e=g
f=r
u=k
v=l
w=g
h=s
goto c
}
z=82
goto e
A:A=97-R
goto h
B:A=100-S
goto h
a:return 0
m:as= *_i32(a,uint32(d)+4)
if as!=5{goto C
}
x= *_i32(a,uint32(d)+12)
V=0
if base.B2i32(4294967283<=uint32(x-17))&base.B2i32(x&1==V)==V{goto D
}
W= *_i32(a,uint32(d)+8)
if W!=0{goto E
}
Y=x
F: *_i32(a,uint32(l0)+8)=Y
goto n
C:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9126856,87,8567994)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
B=0
Fn17930(m,57,103,B,B)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b=B
goto b
D:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9126856,91,8567994)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
C=0
Fn17930(m,57,118,C,C)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=C
goto b
E:X=int32(*_u8(a,uint32(l0)))
if X&1!=0{goto G
}
if x!=0{goto H
}
I:aC=X|8
*_u8(a,uint32(l0))=uint8(aC)
aD= *_i32(a,uint32(d)+12)
Y=aD
goto F
G:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9126856,97,8567994)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
D=0
Fn17930(m,57,120,D,D)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=D
goto b
H:base.MemoryCopy(m,l0+40,W,x)
goto I
o:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9126856,108,8567994)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
E=0
Fn17930(m,57,103,E,E)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b=E
goto b
p:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9126856,113,8567994)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
F=0
Fn17930(m,57,109,F,F)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
b=F
goto b
i:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9126856,129,8567994)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
L=0
Fn17930(m,57,115,L,L)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b=L
goto b
f: *_i32(a,uint32(o)+12)=0
goto i
q:aP= *_i32(a,uint32(e)+4)
if aP!=5{goto J
}
ab= *_i32(a,uint32(e)+8)
aT= *_i32(a,uint32(e)+12)
if aT!=13{goto f
}
bb= *_i64(a,uint32(ab)+5)
*_i64(a,uint32(l0)+45)=bb
bc= *_i64(a,uint32(ab))
*_i64(a,uint32(l0)+40)=bc
*_i32(a,uint32(l0)+16)=13
aU=int32(*_u8(a,uint32(l0)+52))
aV=int32(*_u8(a,uint32(l0)+51))
ac=8
ad=aU|aV<<(uint(ac)%32)
if uint32(ad)<uint32(ac){goto f
}
H=ad-8
y= *_i32(a,uint32(l0)+8)
aW=int32(*_u8(a,uint32(l0)))
if aW&1==0{goto K
}
I=H
L:ae=8
aX=I<<(uint(ae)%32)|int32(uint32(I&65280)>>(uint(ae)%32))
*_u16(a,uint32(l0)+51)=uint16(aX)
*_i32(a,uint32(o)+12)=y
if y==0{goto i
}
*_i32(a,uint32(l0)+20)=y
goto r
J:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9126856,124,8567994)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
G=0
Fn17930(m,57,103,G,G)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b=G
goto b
K:if uint32(H)<uint32(y){goto f
}
I=H-y
goto L
s:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9126856,137,8567994)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
J=0
Fn17930(m,57,103,J,J)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b=J
goto b
t:a3= *_i32(a,uint32(f)+8)
a4= *_i32(a,uint32(a3))
*_i32(a,uint32(l0)+24)=a4
b=af
goto b
}
func Fn21934(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,ai,b,o,aj,L,e,j,c,k,l,p,q,r,ak,al int32
var N,O,am,B,P,an,Q,ao,C,ap,aq,ar,s,t,u,f int32
var g,h,R,S,x,as,at,au,av,aw,T,ax,ay,az,U,aA int32
var aB,aC,V,aD,aE,aF,aG,D,aH,aI,aJ,W,aK,aL,X,i int32
var E,v,F,aM,aN,Y,aO,aP,aQ,G,H,I,Z,aa,ab,J int32
var ac,K,aR,aS,aT,aU,ad,aV,y,aW,ae,z,aX,aY,A,aZ int32
var a0,a1,a2,a3,af,a4,ag,a5,a6,a7,a8,a9,ba,bb,ah,bc int32
var bd,be,bf,bg,bh,bi,bj,n,bk,bl,bm,bn,w int32
var bo,bp,bq,br,bs,bt,bu,bv int64
d=0
ai=m.G0
b=ai-48
m.G0=b
if l1&3==d{w=d
goto c
}
if l0==0{w=d
goto c
}
o=0
*_i32(a,uint32(b)+44)=o
*_i32(a,uint32(b)+40)=o
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=o
aj= *_i32(a,uint32(l0)+32)
if aj!=0{goto b
}
if l2==0{goto m
}
L= *_i32(a,uint32(l2))
if L==0{goto m
}
e=l2
j=d
c=L
k=d
l=d
p=d
q=d
r=d
q:ak=int32(*_u8(a,uint32(c)))
switch ak-112{case 0:goto r
default:s=j
t=k
u=l
f=p
g=q
h=r
case 3:goto s
}
d:R=e+20
S= *_i32(a,uint32(R))
if S!=0{e=R
j=s
c=S
k=t
l=u
p=f
q=g
r=h
goto q
}
x= *_i32(a,uint32(l0))
if h==0{goto f
}
if l1&1==0{goto f
}
as=Fn18931(m,h,b+36,b+24)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=1{goto b
}
au= *_i32(a,uint32(b)+24)
if au&-65==0{goto f
}
Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9121808,418,9141748)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
T=0
Fn17930(m,57,154,T,T)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:w=0
c:m.G0=b+48
return w
g:v= *_i32(a,uint32(b)+28)
F= *_i32(a,uint32(b)+24)
if F!=0{goto h
}
if i!=0{goto h
}
if v!=0{goto h
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121808,444,9141748)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=0
Fn17930(m,57,128,Y,Y)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
n:i=0
E=X
goto g
m:aL= *_i32(a,uint32(l0))
X=aL
goto n
i:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9109779,C,8676355)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+16)=c
Fn17930(m,57,252,9040380,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
t:if l==0{s=j
t=k
u=e
f=p
g=q
h=e
goto d
}
C=73
goto i
j:s=j
t=k
u=l
f=p
g=q
h=r
goto d
s:ao=Fn37990(m,9072677,c+1)
a=m.M
if ao==0{goto t
}
goto j
r:al=int32(*_u8(a,uint32(c)+1))
switch al-114{case 0:goto u
default:s=j
t=k
u=l
f=p
g=q
h=r
goto d
case 3:}
P=int32(*_u8(a,uint32(c)+2))
if P!=98{goto v
}
an=int32(*_u8(a,uint32(c)+3))
Q=an
w:if Q!=0{goto j
}
if k==0{s=j
t=e
u=l
f=p
g=e
h=r
goto d
}
C=61
goto i
u:N=int32(*_u8(a,uint32(c)+2))
if N!=105{goto x
}
O=int32(*_u8(a,uint32(c)+3))
if O!=118{goto y
}
am=int32(*_u8(a,uint32(c)+4))
B=am
o:if B!=0{goto j
}
if j==0{s=e
t=k
u=l
f=e
g=q
h=r
goto d
}
C=50
goto i
x:B=105-N
goto o
y:B=118-O
goto o
v:Q=98-P
goto w
a:return 0
f:if f==0{goto e
}
if l1&1==0{goto e
}
ay=Fn18931(m,f,b+40,b+28)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=1{goto b
}
U= *_i32(a,uint32(b)+28)
if U==0{goto e
}
aA= *_i32(a,uint32(x)+4)
if U==aA{goto e
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9121808,427,9141748)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
V=0
Fn17930(m,57,105,V,V)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
e:if g==0{goto z
}
aF=Fn18931(m,g,b+44,b+32)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=1{goto b
}
D= *_i32(a,uint32(b)+32)
if D==0{X=x
goto n
}
aH= *_i32(a,uint32(x)+12)
if D==aH{i=D
E=x
goto g
}
Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9121808,437,9141748)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
W=0
Fn17930(m,57,105,W,W)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
z:aE= *_i32(a,uint32(b)+32)
i=aE
E=x
goto g
h:if i==0{goto k
}
if v==0{goto k
}
aP= *_i32(a,uint32(b)+44)
aQ= *_i32(a,uint32(b)+40)
G=0
if i==G{K=G
goto p
}
H=aP
I=aQ+(v-i)+ -64
Z=i
A:aa=int32(*_u8(a,uint32(H)))
ab=int32(*_u8(a,uint32(I)))
if aa==ab{goto B
}
K=aa-ab
p:if K==0{goto k
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9121808,453,9141748)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(E))
*_i32(a,uint32(b))=aT
Fn17930(m,57,158,8891125,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
k:if F!=0{goto C
}
if v==0{goto D
}
bb= *_i32(a,uint32(b)+40)
ah=bb
E:bc=Fn20915(m,ah,v,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
n=bc
l:if n<=0{w=n
goto c
}
if l1&1==0{w=n
goto c
}
bk= *_i32(a,uint32(l0)+52)
bl=Fn21924(m,l0,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{w=n
goto c
}
Fn20904(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
B:J=1
ac=Z-J
if ac!=0{H=H+J
I=I+J
Z=ac
goto A
}
K=G
goto p
F:bh= *_i32(a,uint32(b)+40)
bi=Fn21932(m,bh,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
n=bi
goto l
D:be= *_i32(a,uint32(b)+44)
bf=Fn20912(m,be,i,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
n=bf
goto l
C:if v!=0{goto G
}
ag=F
H:a5= *_i32(a,uint32(b)+36)
a6=Fn20911(m,a5,ag,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto b
}
a8=Fn20916(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto b
}
ba= *_i32(a,uint32(b)+28)
if ba!=0{goto F
}
n=1
goto l
G:ad= *_i32(a,uint32(b)+40)
aV=int32(*_u8(a,uint32(l0)+52))
if aV&4==0{ah=ad
goto E
}
y= *_i32(a,uint32(b)+36)
aW=m.G0
ae=16
z=aW-ae
m.G0=z
bo= *_i64(a,uint32(y)+32)
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(aX)+4)
A=ad+aY-32
bp= *_i64(a,uint32(A))
bq= *_i64(a,uint32(y+40))
br= *_i64(a,uint32(A+8))
bs= *_i64(a,uint32(y+48))
bt= *_i64(a,uint32(A+ae))
bu= *_i64(a,uint32(y+56))
bv= *_i64(a,uint32(A+24))
if bo^bp|(bq^br)|(bs^bt|(bu^bv))==0{goto I
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9121808,361,9072275)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1))
*_i32(a,uint32(z))=a2
Fn17930(m,57,158,9072479,z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
af=0
J:m.G0=z+16
if af==0{goto b
}
a4= *_i32(a,uint32(b)+24)
ag=a4
goto H
I:af=1
goto J
}
func Fn21943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,af,b,P,Q,g,c,n,t,o,u,p,q,r,s,v int32
var w,x,y,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,F,aw,ax,ay,z,e,A,f,B,C,D,E,i int32
var j,k,l,R,S,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,T,I,aR,aS,aT,aU,aV,J,U int32
var V,aW,aX,aY,aZ,a0,G,K,a1,W,a2,a3,a4,L,X,a5 int32
var a6,a7,a8,a9,Y,ba,N,Z,aa,ab,bb,ac,bc,bd,be,bf int32
var ad,bg,bh,bi,bj,bk,O,ae,bl,bm,bn,bo,bp,d int32
var H int64
h=0
af=m.G0
b=af-80
m.G0=b
if l0==h{d=h
goto a
}
P=1
if l1==0{d=P
goto a
}
Q= *_i32(a,uint32(l1))
if Q==0{d=P
goto a
}
g=l1
c=Q
n=0
t=h
o=h
u=h
p=h
q=h
r=h
s=h
v=h
w=h
x=h
y=h
k:ag=int32(*_u8(a,uint32(c)))
switch ag-98{case 0:goto l
default:z=n
e=t
A=o
f=u
B=p
C=q
D=r
E=s
i=v
j=w
k=x
l=y
case 3:goto m
case 11:goto n
case 14:goto o
case 17:goto p
}
d:R=g+20
S= *_i32(a,uint32(R))
if S!=0{g=R
c=S
n=z
t=e
o=A
u=f
p=B
q=C
r=D
s=E
v=i
w=j
x=k
y=l
goto k
}
if i==0{goto g
}
az= *_i32(a,uint32(l0)+8)
aA= *_i32(a,uint32(az)+36)
aB=Fn18897(m,i,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if aB!=0{goto g
}
d=0
a:m.G0=b+80
return d
c:z=n
e=t
A=o
f=u
B=p
C=q
D=r
E=s
i=v
j=w
k=x
l=y
goto d
e:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
Fn17929(m,9109683,F,8676037)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(b)+32)=c
Fn17930(m,57,252,9040380,b+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
d=0
goto a
p:al=int32(*_u8(a,uint32(c)+1))
if al!=101{goto c
}
am=int32(*_u8(a,uint32(c)+2))
if am!=99{goto c
}
an=int32(*_u8(a,uint32(c)+3))
if an!=117{goto c
}
ao=int32(*_u8(a,uint32(c)+4))
if ao!=114{goto c
}
ap=int32(*_u8(a,uint32(c)+5))
if ap!=105{goto c
}
aq=int32(*_u8(a,uint32(c)+6))
if aq!=116{goto c
}
ar=int32(*_u8(a,uint32(c)+7))
if ar!=121{goto c
}
as=int32(*_u8(a,uint32(c)+8))
if as!=45{goto c
}
at=int32(*_u8(a,uint32(c)+9))
switch at-98{case 0:goto q
case 1:goto r
default:z=n
e=t
A=o
f=u
B=p
C=q
D=r
E=s
i=v
j=w
k=x
l=y
goto d
}
o:ak=Fn37990(m,8438168,c+1)
a=m.M
if ak!=0{goto c
}
if s==0{z=n
e=t
A=o
f=g
B=p
C=q
D=r
E=g
i=v
j=w
k=x
l=y
goto d
}
F=145
goto e
n:aj=Fn37990(m,8870586,c+1)
a=m.M
if aj!=0{goto c
}
if o==0{z=n
e=t
A=g
f=u
B=p
C=q
D=r
E=s
i=v
j=g
k=x
l=y
goto d
}
F=134
goto e
m:ai=Fn37990(m,8414208,c+1)
a=m.M
if ai!=0{goto c
}
if p==0{z=n
e=g
A=o
f=u
B=g
C=q
D=r
E=s
i=v
j=w
k=x
l=y
goto d
}
F=123
goto e
l:ah=Fn37990(m,8541645,c+1)
a=m.M
if ah!=0{goto c
}
if n==0{z=g
e=t
A=o
f=u
B=p
C=q
D=r
E=s
i=g
j=w
k=x
l=y
goto d
}
F=112
goto e
r:av=Fn37990(m,8404101,c+10)
a=m.M
if av!=0{goto c
}
if q==0{z=n
e=t
A=o
f=u
B=p
C=g
D=r
E=s
i=v
j=w
k=x
l=g
goto d
}
F=203
goto e
q:au=Fn37990(m,8541645,c+10)
a=m.M
if au!=0{goto c
}
if r==0{z=n
e=t
A=o
f=u
B=p
C=q
D=g
E=s
i=v
j=w
k=g
l=y
goto d
}
F=192
goto e
b:return 0
g:if k==0{goto s
}
aD= *_i32(a,uint32(l0)+8)
aE= *_i32(a,uint32(aD)+52)
aF=Fn18897(m,k,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF==0{d=0
goto a
}
s:if l==0{goto t
}
aH= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(aH)+56)
aJ=Fn18897(m,l,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ==0{d=0
goto a
}
t:if j==0{goto u
}
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(aL)+8)
aN= *_i32(a,uint32(l0)+8)
aO= *_i32(a,uint32(aN)+20)
aP=Fn18902(m,j,aM+aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP==0{d=0
goto a
}
u:T= *_i32(a,uint32(l0)+24)
if T==0{goto v
}
I=0
*_i32(a,uint32(b)+72)=I
H=0
*_i64(a,uint32(b)+64)=H
*_i64(a,uint32(b)+56)=H
*_i64(a,uint32(b)+48)=H
*_i64(a,uint32(b)+40)=H
if e==I{G=I
goto h
}
aR= *_i32(a,uint32(e)+4)
if aR!=5{goto w
}
aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(aS)+8)
aU= *_i32(a,uint32(l0)+8)
aV= *_i32(a,uint32(aU)+12)
J=aT+aV
*_i32(a,uint32(e)+16)=J
U=0
V= *_i32(a,uint32(e)+8)
if V==U{G=U
goto h
}
aW= *_i32(a,uint32(e)+12)
if uint32(aW)<uint32(J){goto x
}
*_i32(a,uint32(b)+44)=V
G=e
h:K=1
if T==K{goto f
}
if f==0{goto f
}
a1= *_i32(a,uint32(f)+4)
if a1!=5{goto y
}
W= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(W)+12)
a3= *_i32(a,uint32(l0)+8)
a4= *_i32(a,uint32(a3)+4)
L=a2+a4
*_i32(a,uint32(f)+16)=L
X= *_i32(a,uint32(f)+8)
if X==0{goto f
}
a5= *_i32(a,uint32(f)+12)
if uint32(a5)<uint32(L){goto z
}
*_i32(a,uint32(b)+48)=X
if G!=0{goto A
}
Y=1
B:N=Y
Z=base.B2i32(G!=0)
aa=W
ab=1
C:bb= *_i32(a,uint32(aa)+4)
if bb!=0{goto D
}
ac=N
E:bc=Fn21944(m,b+40,ac,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if bc==0{goto i
}
be= *_i32(a,uint32(b)+52)
if Z&base.B2i32(be!=2)!=0{goto i
}
bf= *_i32(a,uint32(b)+56)
if ab&base.B2i32(bf!=2)==0{d=K
goto a
}
i:ad= *_i32(a,uint32(b)+44)
if ad!=0{goto F
}
j:O=0
ae= *_i32(a,uint32(b)+48)
if ae==O{d=O
goto a
}
bl= *_i32(a,uint32(l0)+12)
bm= *_i32(a,uint32(bl)+12)
bn= *_i32(a,uint32(l0)+8)
bo= *_i32(a,uint32(bn)+4)
Fn18832(m,ae,bm+bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
d=O
goto a
v:d=1
goto a
w:d=0
goto a
x:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
Fn17929(m,9121716,531,8569538)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
aZ= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+20)=J
*_i32(a,uint32(b)+16)=aZ
Fn17930(m,57,106,8442448,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
d=0
goto a
f:if G==0{d=K
goto a
}
ba= *_i32(a,uint32(l0)+12)
N=2
Z=1
aa=ba
ab=0
goto C
y:d=0
goto a
z:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
Fn17929(m,9121716,550,8569538)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(f)+12)
*_i32(a,uint32(b)+4)=L
*_i32(a,uint32(b))=a8
Fn17930(m,57,106,8442401,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
d=0
goto a
A:Y=3
goto B
D:ac=N|4
goto E
F:bg= *_i32(a,uint32(l0)+12)
bh= *_i32(a,uint32(bg)+8)
bi= *_i32(a,uint32(l0)+8)
bj= *_i32(a,uint32(bi)+12)
Fn18832(m,ad,bh+bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
goto j
goto j
}
func Fn22129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,as,at,au,b,x,e,av,aw,y,ax,t,ay,az,aA,z int32
var aB,aC,aD,aE,A,aF,aG,aH,B,aI,k,l,n,C,D,aJ int32
var f,aK,aL,aM,E,aN,u,aO,aP,aQ,F,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,G,a1,a2,H,I,J,K,a3,a4,g,L int32
var a5,N,O,a6,P,Q,R,a7,a8,o,a9,p,ba,bb,bc,bd int32
var be,bf,bg,bh,S,T,bi,U,V,W,bj,X,Y,Z,aa,bk int32
var bl,ab,h,bm,bn,bo,bp,ac,bq,q,i,v,r,w,ad,ae int32
var af,ag,s,br,bs,bt,ah,bu,bv,bw,ai,bx,by,bz,bA,bB int32
var bC,bD,aj,bE,ak,bF,j,bG,bH,c,al,am,bI,an,ao,ap int32
var aq,bJ,bK int32
var ar,bL,bM int64
_=bG
d=0
as=m.G0
at=m.G4
if as-at<65536{goto f
}
au=m.G0
b=au-16
m.G0=b
x=0
*_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+8)=x
e= *_i32(a,uint32(l0)+64)
if uint32(e)<uint32(l1){goto g
}
if l3!=0{goto h
}
t=29
i:ay= *_i32(a,uint32(l0)+88)
if uint32(ay)<uint32(t){goto j
}
aC= *_i32(a,uint32(l0)+136)
switch aC{case 0:goto k
default:case 2:goto l
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9130260,379,8894753)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
B=0
Fn17930(m,57,185,B,B)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c=d
b:al= *_i32(a,uint32(b)+12)
if al!=0{goto m
}
n:bK= *_i32(a,uint32(l0)+136)
m.G0=b+16
return base.B2i32(bK==1)
f:base.Wasm_trap_unreachable()
for{}
g:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9130260,359,8894753)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
y=0
Fn17930(m,57,181,y,y)
a=m.M
ax=m.ExcPending
if ax==0{c=d
goto b
}
a:return 0
h:t=l4
goto i
j:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9130260,371,8894753)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
z=0
Fn17930(m,57,195,z,z)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=d
goto b
k:k= *_i32(a,uint32(l0)+76)
l= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+136)=2
n= *_i32(a,uint32(l0)+80)
if n!=0{goto o
}
H=l
I=e
J=k
p:q=H
i=d
v=I
r=J
d:w=1
ad= *_i32(a,uint32(l0)+120)
ae=ad+w
if uint32(ae)<=uint32(w){goto q
}
af=ae
r:if ad!=0{goto s
}
ag=0
t: *_i32(a,uint32(l0)+124)=ag
s=Fn22133(m,l0,b+8,v,q,r,l2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if base.B2i32(uint32(q)<=uint32(s))&base.B2i32(uint32(s)<=uint32(r))==0{goto u
}
bv= *_i32(a,uint32(b)+8)
bw= *_i32(a,uint32(b)+12)
if l3!=0{goto v
}
ai=24503376
w:bx= *_i32(a,uint32(l0)+8)
by=m.T0[bx].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,bv,s,bw,i,ai,t)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+8)
Fn22134(m,l0,bA,s)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if by==0{goto x
}
ak=1
*_i32(a,uint32(l0)+96)=ak
*_i32(a,uint32(l0)+136)=ak
bF=m.G0
j=bF-16
m.G0=j
*_i64(a,uint32(j)+8)=0
ar=1000000000
bG=Fn37745(m,0,ar,j+8)
a=m.M
bL= *_i64(a,uint32(j)+8)
bM=base.I64_div_u_s(bL,ar)
m.G0=j+16
*_i64(a,uint32(l0)+104)=bM
bH= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l0)+120)=bH
c=i
goto b
l:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9130260,377,8894753)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
A=0
Fn17930(m,57,192,A,A)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=d
goto b
y:K=b+12
a3= *_i32(a,uint32(l0)+84)
a4=m.G0
g=a4-16
m.G0=g
L= *_i32(a,uint32(l0)+4)
if L==0{goto z
}
a5= *_i32(a,uint32(L)+4)
N=a5
A:O=Fn18739(m,N,6)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if O==0{h=d
goto e
}
P= *_i32(a,uint32(l0)+24)
if P==0{goto c
}
Q= *_i32(a,uint32(l0)+44)
if Q==0{goto c
}
R=0
a7= *_i32(a,uint32(l0)+80)
a8= *_i32(a,uint32(l0)+84)
o=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,P,R,R,a7,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if o==0{goto c
}
p=Fn18826(m,o,9130260,319)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if p==0{goto c
}
bb= *_i32(a,uint32(l0)+24)
bc= *_i32(a,uint32(l0)+80)
bd= *_i32(a,uint32(l0)+84)
be= *_i32(a,uint32(l0)+44)
bf=m.T0[be].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,bb,p,0,bc,bd)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==o{goto B
}
Fn18829(m,p,9130260,326)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+8)=l0
S=4
T=O+S
bi= *_i32(a,uint32(T))
U=bi+1
*_i32(a,uint32(T))=U
*_i32(a,uint32(g+8|S))=U
V=0
W= *_i32(a,uint32(l0)+4)
if W==V{goto C
}
bj= *_i32(a,uint32(W))
X=bj
D:Y= *(*int32)(unsafe.Add(a,_consts[41]))
if Y==0{goto E
}
aa=Y
F:bk=m.T0[aa].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,X,K,n,a3,g+8,8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ab=bk
G:h=ab
e:m.G0=g+16
bm= *_i32(a,uint32(l0)+80)
if uint32(bm)<=uint32(h){goto H
}
I:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9130260,423,8894753)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ac=0
Fn17930(m,57,190,ac,ac)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=h
goto b
o:C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l0)+44)
if D!=0{goto J
}
if C==0{goto y
}
a2= *_i32(a,uint32(l0)+84)
H=l+n
I=int32(uint32(e)>>1)+e
J=a2+k
goto p
J:aJ= *_i32(a,uint32(l0)+84)
f=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,C,0,e,n,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if f==0{goto K
}
u=Fn18826(m,f,9130260,394)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+12)=u
if u==0{goto L
}
aS= *_i32(a,uint32(l0)+24)
aT= *_i32(a,uint32(l0)+64)
aU= *_i32(a,uint32(l0)+80)
aV= *_i32(a,uint32(l0)+84)
aW= *_i32(a,uint32(l0)+44)
aX=m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aS,u,aT,aU,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==f{goto M
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9130260,400,8894753)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
G=0
Fn17930(m,57,190,G,G)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
c=f
goto b
K:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9130260,391,8894753)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
E=0
Fn17930(m,57,190,E,E)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c=d
goto b
L:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9130260,396,8894753)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
F=0
Fn17930(m,57,190,F,F)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=f
goto b
M:q=l
i=f
v=e
r=k
goto d
z:N=0
goto A
B: *_i32(a,uint32(K))=p
h=o
goto e
C:X=0
goto D
E:Z= *(*int32)(unsafe.Add(a,_consts[42]))
if Z==0{ab=V
goto G
}
aa=Z
goto F
H:bn= *_i32(a,uint32(l0)+84)
if uint32(h)<=uint32(bn){q=l
i=h
v=e
r=k
goto d
}
goto I
q:af=w
goto r
s:ag=af
goto t
u:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9130260,442,8894753)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ah=0
Fn17930(m,57,189,ah,ah)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c=i
goto b
v:ai=l3
goto w
x:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9130260,449,8894753)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aj=0
Fn17930(m,57,188,aj,aj)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=i
goto b
m:am= *_i32(a,uint32(l0)+4)
if am==0{goto N
}
bI= *_i32(a,uint32(am))
an=bI
O:ao= *(*int32)(unsafe.Add(a,_consts[43]))
if ao==0{goto P
}
aq=ao
Q:m.T0[aq].(func(*base.Module,int32,int32,int32))(m,an,al,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
R:goto n
N:an=0
goto O
P:ap= *(*int32)(unsafe.Add(a,_consts[44]))
if ap==0{goto R
}
aq=ap
goto Q
}
func Fn22573(m*base.Module,l0 int32)int32{a:=m.M
var ai,s,aj,be,bf,n,bg,bh,t,bi,u,bj,j,o,ak,al int32
var bk,bl,am,bm,c,bn,bo,bp,an,bq,br,d,bs,bt,bu,ao int32
var bv,ap,bw,k,bx,aq,by,ar,bz,as,bA,at,bB,au,bC,v int32
var bD,bE,bF,w,bG,bH,bI,bJ,bK,x,bL,l,bM,bN,y,bO int32
var bP,bQ,bR,bS,bT,z,bU,bV,bW,bX,bY,bZ,A,b0,av,b1 int32
var b2,b3,b4,B,b5,b6,b7,b8,b9,C,ca,D,E,F,cb,aw int32
var cc,G,p,ax,ay,az,H,aA,aB,I,J,aC,aD,K,L,aE int32
var N,O,aF,P,Q,aG,aH,aI,aJ,aK,aL,aM,aN,cd,R,aO int32
var aP,S,aQ,T,U,aR,V,W,aS,X,Y,aT,aU,Z,e,f int32
var ce,aV,aW,cf,aX,cg,ch,ci,aY,cj,ck,cl,cm,cn,co,aZ int32
var cp,cq,cr,a0,cs,ct,cu,cv,cw,a1,cx,cy,cz,a2,cA,cB int32
var cC,cD,cE,cF,a3,cG,aa,g,b,h,i,cH,a4,cI,a5,ab int32
var cJ,q,a6,r,ac,ad,a7,a8,cK,cL,ae,af,ag,a9,cM,cN int32
var ah,cO,cP,ba,bb,cQ,cR,cS,cT,cU,cV,bc,cW,bd int32
ai=0
s=1
aj=int32(*_u8(a,uint32(l0)+12))
if aj&s!=0{goto k
}
bd=s
l:return bd
k:be=aj&254
*_u8(a,uint32(l0)+12)=uint8(be)
bf= *_i32(a,uint32(l0)+332)
n=Fn18827(m,bf,9130214,273)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if n==0{goto d
}
bh= *_i32(a,uint32(l0)+324)
t= *_i32(a,uint32(l0)+336)
bi= *_i32(a,uint32(l0)+340)
u= *_i32(a,uint32(l0)+8)
bj=m.G0
j=bj-16
m.G0=j
o= *_i32(a,uint32(u)+8)
ak= *_i32(a,uint32(u)+12)
al=0
*_u8(a,uint32(j)+15)=uint8(al)
if ak==al{goto m
}
c=Fn17984(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if c==0{goto n
}
br= *_i32(a,uint32(u)+44)
d=Fn17281(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if d==0{goto o
}
Fn17286(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
k=Fn17288(m,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aq=Fn17288(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ar=Fn17288(m,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
as=Fn17288(m,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
at=Fn17288(m,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
au=Fn17288(m,d)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
v=Fn17288(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if v==0{goto p
}
bH=Fn17990(m,c,bh)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto q
}
if t!=0{goto r
}
l=16
s:if 8191<=uint32(l){goto t
}
bP=int32(uint32(l)>>5)
*_u8(a,uint32(j)+15)=uint8(bP)
bQ=Fn17992(m,c,j+15,1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto u
}
bV=l<<3
*_u8(a,uint32(j)+15)=uint8(bV)
bW=Fn17992(m,c,j+15,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{goto v
}
if l==0{goto e
}
if t!=0{goto w
}
av=24517120
x:b1=Fn17992(m,c,av,l)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{goto e
}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9125991,125,8464265)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
B=0
Fn17930(m,53,524294,B,B)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g=0
b=d
h=B
i=c
c:Fn18829(m,g,9125991,165)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if b!=0{goto y
}
f:Fn17285(m,b)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn17985(m,i)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
m.G0=j+16
if h==0{goto d
}
cS= *_i32(a,uint32(l0)+328)
cT= *_i32(a,uint32(l0)+332)
cU=Fn17992(m,cS,n,cT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU!=0{bc=s
goto z
}
d:bc=0
z:Fn18829(m,n,9130214,279)
a=m.M
cW=m.ExcPending
if cW==0{bd=bc
goto l
}
a:return 0
g:aa=0
g=aa
b=aa
h=ai
i=aa
goto c
m:Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9125991,64,8464265)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
am=0
Fn17930(m,53,786690,am,am)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto g
n:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9125991,70,8464265)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
an=0
Fn17930(m,53,524294,an,an)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto g
o:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9125991,75,8464265)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ao=0
Fn17930(m,53,524291,ao,ao)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ap=0
g=ap
b=ap
h=ai
i=c
goto c
p:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9125991,89,8464265)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
w=0
Fn17930(m,53,524291,w,w)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
g=0
b=d
h=w
i=c
goto c
q:Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9125991,94,8464265)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
x=0
Fn17930(m,53,524294,x,x)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g=0
b=d
h=x
i=c
goto c
r:l=bi
goto s
t:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9125991,107,8464265)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
y=0
Fn17930(m,53,111,y,y)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=0
b=d
h=y
i=c
goto c
u:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9125991,115,8464265)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
z=0
Fn17930(m,53,524294,z,z)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
g=0
b=d
h=z
i=c
goto c
v:Fn17928(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17929(m,9125991,120,8464265)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
A=0
Fn17930(m,53,524294,A,A)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
g=0
b=d
h=A
i=c
goto c
e:b6=Fn17769(m,o,k,aq,ar,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto A
}
D=0
E= *_i32(a,uint32(k)+4)
F=E-1
cb=int32(*_u8(a,uint32(k)+16))
if cb&4!=0{goto B
}
if E==0{goto C
}
cd= *_i32(a,uint32(k))
R= *_i32(a,uint32(cd+F<<2))
aO=0
aP=16
S=int32(uint32(R)>>(uint(aP)%32))
if S!=0{goto D
}
aQ=aO
E:if S!=0{goto F
}
T=R
G:U=int32(uint32(T)>>8)
if U!=0{goto H
}
aR=0
I:if U!=0{goto J
}
V=T
K:W=int32(uint32(V)>>4)
if W!=0{goto L
}
aS=0
M:if W!=0{goto N
}
X=V
O:Y=int32(uint32(X)>>2)
if Y!=0{goto P
}
aT=0
Q:if Y!=0{goto R
}
aU=X
S:Z=F<<5|base.B2i32(R!=aO)|aQ|aR|aS|aT+base.B2i32(1<uint32(aU))
h:e=base.I32_div_s(Z+7,int32(8))
f=Fn18827(m,e,9125991,135)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if f==0{goto T
}
aW=0
if e<aW{goto U
}
cf=Fn17320(m,aq,f,e,0,1)
a=m.M
aX=cf
V:if aX<0{goto b
}
cg=Fn17992(m,c,f,e)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{goto b
}
if e<0{goto W
}
ci=Fn17320(m,ar,f,e,0,1)
a=m.M
aY=ci
X:if aY<0{goto b
}
cj=Fn17992(m,c,f,e)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{goto b
}
cl= *_i32(a,uint32(o)+4)
cm=Fn17776(m,o,cl,as,at,d)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==0{goto b
}
if e<0{goto Y
}
co=Fn17320(m,as,f,e,0,1)
a=m.M
aZ=co
Z:if aZ<0{goto b
}
cp=Fn17992(m,c,f,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{goto b
}
if e<0{goto aa
}
cr=Fn17320(m,at,f,e,0,1)
a=m.M
a0=cr
ab:if a0<0{goto b
}
cs=Fn17992(m,c,f,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto b
}
cu=Fn17776(m,o,ak,au,v,d)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{goto b
}
if e<0{goto ac
}
cw=Fn17320(m,au,f,e,0,1)
a=m.M
a1=cw
ad:if a1<0{goto b
}
cx=Fn17992(m,c,f,e)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{goto b
}
if e<0{goto ae
}
cz=Fn17320(m,v,f,e,0,1)
a=m.M
a2=cz
af:if a2<0{goto b
}
cA=Fn17992(m,c,f,e)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{goto b
}
cC=Fn17993(m,c,n,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC==0{goto b
}
g=f
b=d
h=1
i=c
goto c
w:av=t
goto x
A:Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9125991,130,8464265)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
C=0
Fn17930(m,53,524304,C,C)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
g=0
b=d
h=C
i=c
goto c
B:aw= *_i32(a,uint32(k)+8)
if 0<aw{goto ag
}
aM=D
ah:if E!=0{goto ai
}
aN=0
aj:Z=aN
goto h
ag:cc= *_i32(a,uint32(k))
G=cc
p=F
ax=D
ay=aw
az=D
ak:if p!=0{goto al
}
H= -1
am:aA=0
aB=16
I= *_i32(a,uint32(G))
J=int32(uint32(I)>>(uint(aB)%32))
if J!=0{goto an
}
aC=aA
ao:aD=0
if J!=0{goto ap
}
K=I
aq:L=int32(uint32(K)>>8)
if L!=0{goto ar
}
aE=aD
as:if L!=0{goto at
}
N=K
au:O=int32(uint32(N)>>4)
if O!=0{goto av
}
aF=0
aw:if O!=0{goto ax
}
P=N
ay:Q=int32(uint32(P)>>2)
if Q!=0{goto az
}
aG=0
aA:if Q!=0{goto aB
}
aH=P
aC:if p!=0{goto aD
}
aI=aC|base.B2i32(I!=aD)|aE|aF|aG+base.B2i32(1<uint32(aH))
aE:aJ=(H^-1)&32+ax+aI
aK=1
aL=ay-aK
if aL!=0{G=G+4
p=p-aK
ax=aJ
ay=aL
az=H
goto ak
}
aM=aJ
goto ah
al:H=az
goto am
an:aC=aB
goto ao
ap:K=J
goto aq
ar:aE=8
goto as
at:N=L
goto au
av:aF=4
goto aw
ax:P=O
goto ay
az:aG=2
goto aA
aB:aH=Q
goto aC
aD:aI=aA
goto aE
ai:aN=aM
goto aj
C:Z=0
goto h
D:aQ=aP
goto E
F:T=S
goto G
H:aR=8
goto I
J:V=U
goto K
L:aS=4
goto M
N:X=W
goto O
P:aT=2
goto Q
R:aU=Y
goto S
T:aV=0
g=aV
b=d
h=aV
i=c
goto c
b:Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9125991,158,8464265)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
a3=0
Fn17930(m,53,786691,a3,a3)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
g=f
b=d
h=aW
i=c
goto c
U:aX= -1
goto V
W:aY= -1
goto X
Y:aZ= -1
goto Z
aa:a0= -1
goto ab
ac:a1= -1
goto ad
ae:a2= -1
goto af
y:a4= *_i32(a,uint32(b)+36)
if a4!=0{goto aF
}
cI= *_i32(a,uint32(b)+24)
a5=cI-1
*_i32(a,uint32(b)+24)=a5
ab= *_i32(a,uint32(b)+32)
cJ= *_i32(a,uint32(b)+20)
q= *_i32(a,uint32(cJ+a5<<2))
if uint32(ab)<=uint32(q){goto i
}
a6= *_i32(a,uint32(b)+12)
r=ab-q
*_i32(a,uint32(b)+12)=a6-r
ac=1
ad=(a6-ac)&15
if r&ac==0{ae=r
af=ad
goto j
}
a7=1
a8=r-a7
if ad!=0{ae=a8
af=ad-a7
goto j
}
cK= *_i32(a,uint32(b)+4)
cL= *_i32(a,uint32(cK)+320)
*_i32(a,uint32(b)+4)=cL
ae=a8
af=15
j:if ab==q+ac{goto i
}
ag=af
a9=ae
aG:if ag==0{goto aH
}
ah=ag-1
aI:if ah!=0{goto aJ
}
cO= *_i32(a,uint32(b)+4)
cP= *_i32(a,uint32(cO)+320)
*_i32(a,uint32(b)+4)=cP
ba=15
aK:bb=a9-2
if bb!=0{ag=ba
a9=bb
goto aG
}
i: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=q
goto f
aF: *_i32(a,uint32(b)+36)=a4-1
goto f
aH:cM= *_i32(a,uint32(b)+4)
cN= *_i32(a,uint32(cM)+320)
*_i32(a,uint32(b)+4)=cN
ah=15
goto aI
aJ:ba=ah-1
goto aK
}
func Fn23227(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,F,G,H,d,r,h,I,J,K,L,N,O,P int32
var Q,R,S,e,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,b,c,ap,j,s,t int32
var aq,ar,k,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,f,i int32
var aT,aU,g,u,aV,l,n,aW,aX,aY,v,w,x,aZ,a0,a1 int32
var o,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,p,bc,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,y,q,bp,bq,br,bs,bt int32
var bu int32
var z,bv,A,bw,B,bx int64
_,_,_,_,_,_,_,_,_,_,_,_,_=N,P,ah,aj,aw,ay,aN,aP,a6,a8,bg,bi,bs
C=m.G0
D=m.G4
if C-D<65536{goto l
}
E=m.G0
m.G0=E-32
F=int32(*_u8(a,uint32(l1)+5))
if F&16!=0{goto m
}
ao=int32(*_u8(a,uint32(l1)))
switch ao{case 0:goto n
case 1:goto o
case 2:goto p
default:}
b:bu=m.G0
m.G0=bu+32
return
l:base.Wasm_trap_unreachable()
for{}
m:G=int32(*_u8(a,uint32(l1)+5))
H=G&239
*_u8(a,uint32(l1)+5)=uint8(H)
d= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=0
r= *_i32(a,uint32(d))
if r!=0{goto q
}
r:e= *_i32(a,uint32(l0))
if e==0{goto f
}
T= *_i32(a,uint32(e)+356)
if uint32(T)<=uint32(d){goto g
}
U= *_i32(a,uint32(e)+348)
if uint32(U)<=uint32(d){goto s
}
X= *_i32(a,uint32(e)+352)
if uint32(d)<uint32(X){goto g
}
Y= *_i32(a,uint32(e)+336)
*_i32(a,uint32(d))=Y
*_i32(a,uint32(e)+336)=d
Fn23227(m,l0,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c:goto b
q:h=r-8
z= *_i64(a,uint32(h))
if 2<=uint64(z){goto t
}
I= *(*int32)(unsafe.Add(a,_consts[45]))
if I!=0{goto u
}
v:R= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[R].(func(*base.Module,int32))(m,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
w: *_i32(a,uint32(d))=0
goto r
t: *_i64(a,uint32(h))=z-1
goto w
u:J= *(*int32)(unsafe.Add(a,_consts[47]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,h)
a=m.M
L=m.ExcPending
if L==0{N=28166848
O= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=Q-1
goto v
}
a:return
f:ad= *(*int32)(unsafe.Add(a,_consts[45]))
if ad!=0{goto x
}
y:al= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[al].(func(*base.Module,int32))(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn23227(m,l0,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
g:aa= *_i32(a,uint32(e)+528)
if aa==0{goto f
}
Fn22852(m,e,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn23227(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
s:V= *_i32(a,uint32(e)+344)
*_i32(a,uint32(d))=V
*_i32(a,uint32(e)+344)=d
Fn23227(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
x:ae= *(*int32)(unsafe.Add(a,_consts[47]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=28166848
ai= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=ai-af
aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=ak-1
goto y
p:y= *_i32(a,uint32(l1)+36)
q= *_i32(a,uint32(y))
bp= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=bp-1
bq= *_i32(a,uint32(q))
br= *_i32(a,uint32(bq)+28)
bs=m.T0[br].(func(*base.Module,int32)int32)(m,y)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
n:f= *_i32(a,uint32(l1)+36)
i= *_i32(a,uint32(f)+8)
if i==0{goto b
}
aT= *_i32(a,uint32(i)+4)
aU= *_i32(a,uint32(i))
*_i32(a,uint32(aT)+4)=aU
g= *_i32(a,uint32(f)+20)
u= *_i32(a,uint32(g)+8)
if f==u{goto z
}
l=u
A:n= *_i32(a,uint32(l)+24)
if f==n{goto B
}
if n!=0{l=n
goto A
}
h:Fn23215(m,f)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(g)+20))
if aY!=0{goto d
}
v= *_i32(a,uint32(g)+12)
if v==0{goto d
}
*_i32(a,uint32(g)+12)=0
w= *_i32(a,uint32(v)+72)
x= *_i32(a,uint32(w)+20)
Fn22906(m,w)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(x)+228)
bx= *_i64(a,uint32(a0)+16)
if bx!=0{goto d
}
Fn22970(m,x)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d:o= *_i32(a,uint32(f)+12)
if o!=0{goto C
}
D:p= *_i32(a,uint32(f)+16)
if p!=0{goto E
}
F:bm=int32(*_u8(a,uint32(g)+16))
if bm&4==0{goto i
}
bn= *_i32(a,uint32(g)+8)
if bn!=0{goto i
}
Fn22973(m,i)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
i: *_i32(a,uint32(f)+8)=0
goto b
o:b= *_i32(a,uint32(l1)+36)
if b==0{goto b
}
c= *_i32(a,uint32(l0))
ap=int32(*_u8(a,uint32(b)+67))
if ap!=0{goto G
}
H:Fn23232(m,c,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
k= *_i32(a,uint32(b)+44)
if k!=0{goto I
}
J:if c==0{goto j
}
aC= *_i32(a,uint32(c)+356)
if uint32(aC)<=uint32(b){goto k
}
aD= *_i32(a,uint32(c)+348)
if uint32(aD)<=uint32(b){goto K
}
aF= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(aF){goto k
}
aG= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=aG
*_i32(a,uint32(c)+336)=b
e: *_i32(a,uint32(l1)+36)=0
goto b
G:bv= *_i64(a,uint32(c)+536)
j=b+152
s=0
A=bv
L:bw= *_i64(a,uint32(j))
B=bw+A
*_i64(a,uint32(c)+536)=B
t=s+1
aq=int32(*_u8(a,uint32(b)+67))
if uint32(t)<uint32(aq){j=j+88
s=t
A=B
goto L
}
goto H
I:as= *(*int32)(unsafe.Add(a,_consts[45]))
if as!=0{goto M
}
N:aA= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[aA].(func(*base.Module,int32))(m,k)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto J
M:at= *(*int32)(unsafe.Add(a,_consts[47]))
au=m.T0[at].(func(*base.Module,int32)int32)(m,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=28166848
ax= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=ax-au
ay=28166884
az= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=az-1
goto N
j:aJ= *(*int32)(unsafe.Add(a,_consts[45]))
if aJ!=0{goto O
}
P:aR= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[aR].(func(*base.Module,int32))(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto e
k:aH= *_i32(a,uint32(c)+528)
if aH==0{goto j
}
Fn22852(m,c,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto e
K:aE= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=aE
*_i32(a,uint32(c)+344)=b
goto e
O:aK= *(*int32)(unsafe.Add(a,_consts[47]))
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=28166848
aO= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=aO-aL
aP=28166884
aQ= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=aQ-1
goto P
z:aV= *_i32(a,uint32(f)+24)
*_i32(a,uint32(g)+8)=aV
goto h
B:aW= *_i32(a,uint32(f)+24)
*_i32(a,uint32(l)+24)=aW
goto h
C:a2= *(*int32)(unsafe.Add(a,_consts[45]))
if a2!=0{goto Q
}
R:ba= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[ba].(func(*base.Module,int32))(m,o)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto D
Q:a3= *(*int32)(unsafe.Add(a,_consts[47]))
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,o)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=28166848
a7= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=a7-a4
a8=28166884
a9= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=a9-1
goto R
E:bc= *(*int32)(unsafe.Add(a,_consts[45]))
if bc!=0{goto S
}
T:bk= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[bk].(func(*base.Module,int32))(m,p)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto F
S:bd= *(*int32)(unsafe.Add(a,_consts[47]))
be=m.T0[bd].(func(*base.Module,int32)int32)(m,p)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=28166848
bh= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=bh-be
bi=28166884
bj= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=bj-1
goto T
}
func Fn23865(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,al,b,am,c,i,L,N,an,ao,ap,aq,d,j,O,P int32
var ar,as,at,au,k,e,x,av,aw,Q,l,ax,ay,az,aA,y int32
var n,R,S,aB,aC,aD,aE,o,f,z,aF,aG,T,p,aH,aI int32
var aJ,aK,aL,U,aM,aN,V,A,aO,W,aP,aQ,aR,X,aS,Y int32
var aT,aU,aV,Z,aa,aW,B,ab,ac,aX,ad,ae,C,aY,q,D int32
var af,E,F,G,ag,aZ,a0,ah,s,H,ai,a1,a2,t,u,a3 int32
var a4,a5,I,a6,a7,a8,a9 int32
var v,ba,bb,g,bc,bd,be,h,aj,ak,w,bf int64
var J,K float64
_,_=aA,aK
r=0
v=0
al=m.G0
b=al-320
m.G0=b
am= *_i32(a,uint32(l0))
c= *_i32(a,uint32(am)+20)
i= *_i32(a,uint32(l2))
if i==r{d=r
goto f
}
L=int32(*_u16(a,uint32(i)+16))
N=514
if L&N!=N{goto j
}
an=int32(*_u8(a,uint32(i)+18))
if an!=1{goto j
}
ao= *_i32(a,uint32(i)+8)
d=ao
f:j= *_i32(a,uint32(l2)+4)
if j==0{k=r
goto g
}
O=int32(*_u16(a,uint32(j)+16))
P=514
if O&P!=P{goto k
}
ar=int32(*_u8(a,uint32(j)+18))
if ar!=1{goto k
}
as= *_i32(a,uint32(j)+8)
k=as
g:e= *_i32(a,uint32(l2)+16)
x=int32(*_u16(a,uint32(e)+16))
if x&36!=0{goto q
}
if x&8!=0{goto r
}
if x&18==0{g=v
goto c
}
av= *_i32(a,uint32(e)+8)
if av==0{g=v
goto c
}
aw=m.G0
Q=16
l=aw-Q
m.G0=l
*_i64(a,uint32(l)+8)=0
ax= *_i32(a,uint32(e)+8)
ay= *_i32(a,uint32(e)+12)
az=int32(*_u8(a,uint32(e)+18))
aA=Fn23037(m,ax,l+8,ay,az)
a=m.M
bb= *_i64(a,uint32(l)+8)
m.G0=l+Q
g=bb
c:bc= *_i64(a,uint32(c)+32)
y=0
n= *_i32(a,uint32(l2)+20)
if n==y{o=y
goto h
}
R=int32(*_u16(a,uint32(n)+16))
S=514
if R&S!=S{goto l
}
aB=int32(*_u8(a,uint32(n)+18))
if aB!=1{goto l
}
aC= *_i32(a,uint32(n)+8)
o=aC
h:f= *_i32(a,uint32(l2)+24)
z=int32(*_u16(a,uint32(f)+16))
if z&36!=0{goto s
}
if z&8!=0{goto t
}
if z&18==0{h=v
goto d
}
aF= *_i32(a,uint32(f)+8)
if aF==0{h=v
goto d
}
aG=m.G0
T=16
p=aG-T
m.G0=p
*_i64(a,uint32(p)+8)=0
aH= *_i32(a,uint32(f)+8)
aI= *_i32(a,uint32(f)+12)
aJ=int32(*_u8(a,uint32(f)+18))
aK=Fn23037(m,aH,p+8,aI,aJ)
a=m.M
be= *_i64(a,uint32(p)+8)
m.G0=p+T
h=be
d:aL= *_i32(a,uint32(c)+364)
U=0
*_i32(a,uint32(c)+364)=U
if d==U{goto m
}
if k==0{goto m
}
aj= *_i64(a,uint32(c)+32)
if base.I32_wrap_i64(h)!=0{goto u
}
v:aM=Fn23854(m,b+36,d,c,k,base.I32_wrap_i64(g))
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i64(a,uint32(c)+32)=aj
V=1
if aM!=0{I=V
goto n
}
ak=bc&67108864
if ak!=0{goto i
}
A= *_i32(a,uint32(b)+284)
if A==0{goto i
}
aO=int32(*_u8(a,uint32(A)+43))
if aO!=2{goto i
}
w=0
*_i64(a,uint32(b)+28)=w
*_i64(a,uint32(b)+20)=w
*_i64(a,uint32(b)+12)=w
*_i64(a,uint32(b)+4)=w
W=b+36
*_i32(a,uint32(b))=W
aP= *_i32(a,uint32(A)+44)
Fn23517(m,W,aP,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+76)
X=0
aS= *_i32(a,uint32(b)+48)
I=base.B2i32(aR!=X)&base.B2i32(aS!=X)
n:if I==0{goto b
}
if o==0{goto b
}
bf= *_i64(a,uint32(c)+32)
if bf&268435457==1{goto b
}
a6= *_i32(a,uint32(l2)+8)
a7= *_i32(a,uint32(l2)+12)
Fn23860(m,l0,o,a6,a7,b+36)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b:Fn23861(m,b+36)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
m: *_i32(a,uint32(c)+364)=aL
m.G0=b+320
return
j:if L&1!=0{d=0
goto f
}
ap=Fn22866(m,i,1)
a=m.M
aq=m.ExcPending
if aq==0{d=ap
goto f
}
a:return
k:if O&1!=0{k=r
goto g
}
at=Fn22866(m,j,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
k=at
goto g
q:ba= *_i64(a,uint32(e))
g=ba
goto c
r:J= *_f64(a,uint32(e))
if base.F64_lt(J,float64(-9.223372036854775e+18))!=0{goto w
}
if base.F64_gt(J,float64(9.223372036854775e+18))!=0{goto x
}
g=base.I64_trunc_sat_f64_s(J)
goto c
w:g=int64(-9223372036854775807-1)
goto c
x:g=9223372036854775807
goto c
l:if R&1!=0{o=y
goto h
}
aD=Fn22866(m,n,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
o=aD
goto h
s:bd=int64(*_u32(a,uint32(f)))
h=bd
goto d
t:K= *_f64(a,uint32(f))
if base.F64_lt(K,float64(-9.223372036854775e+18))!=0{goto y
}
if base.F64_gt(K,float64(9.223372036854775e+18))!=0{goto z
}
h=base.I64_trunc_sat_f64_s(K)
goto d
y:h=int64(-9223372036854775807-1)
goto d
z:h=9223372036854775807
goto d
u: *_i64(a,uint32(c)+32)=aj& -1610612737
goto v
i:Y= *_i32(a,uint32(b)+292)
if Y==0{goto b
}
if ak==0{goto A
}
Z=Y
B:aa= *_i32(a,uint32(Z)+24)
if aa==0{goto C
}
aW= *_i32(a,uint32(c)+16)
B=aW+12
ab= -1
D:ac=ab+1
aX= *_i32(a,uint32(B))
if aa!=aX{B=B+16
ab=ac
goto D
}
ad=ac
E:ae= *_i32(a,uint32(c)+20)
C=ae-1
if ae<=0{goto F
}
aY= *_i32(a,uint32(c)+16)
q=C
D=aY+C<<4
G:af= *_i32(a,uint32(D))
if af==0{goto o
}
E=af
F=d
H:G=int32(*_u8(a,uint32(E)))
ag=int32(*_u8(a,uint32(F)))
if G==ag{goto I
}
aZ=int32(*_u8(a,uint32(G)+uint32(_consts[50])))
a0=int32(*_u8(a,uint32(ag)+uint32(_consts[50])))
if aZ!=a0{goto o
}
J:ah=1
E=E+ah
F=F+ah
goto H
A:aT=Fn23857(m,b+36)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{I=V
goto n
}
aV= *_i32(a,uint32(b)+292)
Z=aV
goto B
C:ad= -32768
goto E
e:if t!=ad{goto b
}
u= *_i32(a,uint32(l0))
a3=int32(*_u8(a,uint32(u)+17))
if a3&144!=0{goto K
}
a5=4
*_u16(a,uint32(u)+16)=uint16(a5)
*_i64(a,uint32(u))=1
goto b
F:t=C
goto e
L:t= -1
goto e
o:if q!=0{goto p
}
s=0
M:H=int32(*_u8(a,uint32(s)+uint32(_consts[51])))
ai=int32(*_u8(a,uint32(s+d)))
if H==ai{goto N
}
a1=int32(*_u8(a,uint32(H)+uint32(_consts[50])))
a2=int32(*_u8(a,uint32(ai)+uint32(_consts[50])))
if a1!=a2{goto p
}
O:s=s+1
goto M
I:if G!=0{goto J
}
t=q
goto e
p:if 0<q{q=q-1
D=D-16
goto G
}
goto L
N:if H!=0{goto O
}
t=0
goto e
K:Fn22916(m,u,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
goto b
}
func Fn24168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Z,aa,ab,c,ac,E,ad,f,ae,af,u,ag,v,F,ah,ai int32
var aj,ak,al,w,am,an,G,ao,g,ap,aq,ar,h,H,x,as int32
var d,y,z,at,au,I,av,e,aw,ax,ay,az,aA,J,aB,aC int32
var aD,p,aE,aF,aG,aH,aI,A,aJ,aK,aL,B,aM,aN,K,aO int32
var L,aP,aQ,i,aR,aS,aT,aU,aV,N,aW,aX,O,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,a8,P,a9,j,Q,ba,q,r,k int32
var l,n,o,bb,bc,R,bd,S,be,bf,bg,bh,C,b int32
var bi,bj,bk,bl,s,t,T,U,V,W,X,Y,D int64
_,_,_=aK,a3,a5
Z=m.G0
aa=m.G4
if Z-aa<65536{goto m
}
ab=m.G0
c=ab-16
m.G0=c
ac=int32(*_u8(a,uint32(l0)+60))
if ac&8!=0{goto n
}
o:f=25
if l1<0{b=f
goto b
}
ae= *_i32(a,uint32(l0)+112)
if ae<=l1{b=f
goto b
}
af= *_i32(a,uint32(l0)+116)
u=af+l1*12
ag= *_i32(a,uint32(u)+8)
bi=int64(*_i32(a,uint32(u)+4))
v= *_i32(a,uint32(u))
F= *_i32(a,uint32(l0)+56)
if F!=0{goto p
}
ah= *_i32(a,uint32(l0)+24)
if 5<=ah{goto q
}
ak= *_i32(a,uint32(l0)+52)
al= *_i32(a,uint32(ak)+8)
bl= *_i64(a,uint32(al)+24)
s=bl
i:if v<0{b=f
goto b
}
w= *_i32(a,uint32(l0)+52)
am= *_i32(a,uint32(w)+16)
if am<=v{b=f
goto b
}
if l2<0{b=f
goto b
}
an= *_i32(a,uint32(w)+20)
G= *_i32(a,uint32(an+v<<2))
ao= *_i32(a,uint32(G)+16)
if ao<=l2{b=f
goto b
}
g=G+l2*24+20
ap= *_i32(a,uint32(w)+4)
aq= *_i32(a,uint32(ap)+60)
if aq==0{goto r
}
s:h= *_i32(a,uint32(g)+16)
H= *_i32(a,uint32(h)+24)
if H!=0{j=H
goto t
}
x= *_i32(a,uint32(g)+8)
as= *_i32(a,uint32(g)+4)
d= *_i32(a,uint32(h)+28)
y=0
*_i32(a,uint32(c)+8)=y
*_i64(a,uint32(c))=0
z=x+1
if z==y{e=y
goto j
}
t=64
u:if uint64(t)<uint64(base.I64_extend_i32_u(z)){t=t<<1
goto u
}
at=Fn22857(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto v
}
w: *_i32(a,uint32(d)+44)=7
e=0
j:aw= *_i32(a,uint32(d)+44)
if aw==0{goto x
}
y:L=0
*_i32(a,uint32(c))=L
O=L
z:Fn24060(m,O)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if e!=0{goto c
}
A:P= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+44)=0
if P!=0{b=P
goto b
}
a9= *_i32(a,uint32(h)+24)
j=a9
t:Q= *_i32(a,uint32(j)+8)
if Q<=0{goto k
}
X=base.I64_extend_i32_s(l2+ag)+bi<<32
ba= *_i32(a,uint32(j)+16)
q=0
r=Q
B:k=int32(uint32(q+r)>>1)
l=ba+k*24
Y= *_i64(a,uint32(l))
if Y<s{goto C
}
if s<Y{goto D
}
D= *_i64(a,uint32(l)+8)
if D<X{goto E
}
if D<=X{goto l
}
n=q
o=k
d:if n<o{q=n
r=o
goto B
}
b=0
b:m.G0=c+16
return b
m:base.Wasm_trap_unreachable()
for{}
n:E=Fn24152(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if E!=0{b=E
goto b
}
goto o
a:return 0
p:bj= *_i64(a,uint32(F)+8)
s=bj
goto i
q:ai= *_i32(a,uint32(l0)+48)
bk=Fn22902(m,ai,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
s=bk
goto i
k:b=0
goto b
e: *_i32(a,uint32(l4))=C
goto k
c:aZ= *(*int32)(unsafe.Add(a,_consts[45]))
if aZ!=0{goto F
}
G:a7= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[a7].(func(*base.Module,int32))(m,e)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto A
H: *_i32(a,uint32(h)+24)=N
goto c
f:base.MemoryFill(m,i,int32(0),int32(136))
*_i32(a,uint32(c))=i
aR= *_i32(a,uint32(d)+44)
if aR!=0{O=i
goto z
}
aS=48
*_u8(a,uint32(e))=uint8(aS)
if x!=0{goto I
}
J:Fn24113(m,d,0,e,z,1,15724,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(c))
Fn24114(m,d,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
N= *_i32(a,uint32(c))
aW= *_i32(a,uint32(d)+44)
if aW==0{goto H
}
Fn24060(m,N)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
K:aP= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l3))=aP
aQ= *_i32(a,uint32(g)+12)
C=aQ
goto e
r:ar=int32(*_u8(a,uint32(g)))
if ar==0{goto K
}
goto s
v:I=Fn22859(m,t)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if I!=0{e=I
goto j
}
goto w
x:ax=Fn22857(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto g
}
az= *(*int32)(unsafe.Add(a,_consts[45]))
if az!=0{goto L
}
aN= *(*int32)(unsafe.Add(a,_consts[52]))
K=m.T0[aN].(func(*base.Module,int32)int32)(m,136)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if K!=0{i=K
goto f
}
g: *_i32(a,uint32(d)+44)=7
goto y
L:aA= *(*int32)(unsafe.Add(a,_consts[53]))
J=m.T0[aA].(func(*base.Module,int32)int32)(m,136)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[54]))
if uint32(aC)<=135{goto M
}
N:T= *(*int64)(unsafe.Add(a,_consts[55]))
if T<=0{goto h
}
U=base.I64_extend_i32_s(J)
V=int64(*(*uint32)(unsafe.Add(a,_consts[48])))
if T-U<=V{goto O
}
*(*int32)(unsafe.Add(a,_consts[56]))=0
h:aD= *(*int32)(unsafe.Add(a,_consts[52]))
p=m.T0[aD].(func(*base.Module,int32)int32)(m,J)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if p==0{goto g
}
aF= *(*int32)(unsafe.Add(a,_consts[47]))
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[48]))
A=aG+aI
*(*int32)(unsafe.Add(a,_consts[48]))=A
aJ= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(aJ)<uint32(A){goto P
}
Q:aK=28166884
aL= *(*int32)(unsafe.Add(a,_consts[49]))
B=aL+1
*(*int32)(unsafe.Add(a,_consts[49]))=B
aM= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(B)<=uint32(aM){i=p
goto f
}
*(*int32)(unsafe.Add(a,_consts[58]))=B
i=p
goto f
M: *(*int32)(unsafe.Add(a,_consts[54]))=136
goto N
O: *(*int32)(unsafe.Add(a,_consts[56]))=1
W= *(*int64)(unsafe.Add(a,_consts[59]))
if W==0{goto h
}
if V<W-U{goto h
}
goto g
P: *(*int32)(unsafe.Add(a,_consts[57]))=A
goto Q
I:base.MemoryCopy(m,e+1,as,x)
goto J
F:a0= *(*int32)(unsafe.Add(a,_consts[47]))
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=28166848
a4= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=a4-a1
a5=28166884
a6= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=a6-1
goto G
R:bb= *_i32(a,uint32(h)+52)
if bb==0{goto S
}
bf= *_i32(a,uint32(l)+20)
bg= *_i32(a,uint32(j)+20)
bh= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l3))=bg+bh
C=bf
goto e
l:goto R
C:n=k+1
o=r
goto d
D:n=q
o=k
goto d
E:if D<0{goto l
}
n=k+1
o=r
goto d
S:bc= *_i32(a,uint32(l)+16)
R= *_i32(a,uint32(j+bc<<2+56))
bd= *_i32(a,uint32(R)+156)
S=1
be= *_i32(a,uint32(R)+152)
*_i32(a,uint32(l3))=be+S
C=bd-S
goto e
}
func Fn24889(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,b,o,H,p,I,J,K,c,L,q,N,O,P,r,Q int32
var R,S,s,T,U,V,t,W,X,Y,u,Z,aa,ab,v,ac int32
var ad,ae,w,af,ag,j,ah,x,ai,aj,g,ak,y,al,am,an int32
var z,ao,ap,aq,e,ar,as,A,l,at,B,au,av,aw,ax,d int32
var ay,az,aA,C,aB,aC,aD,aE,h,k,aF,aG,D,i,n,aH int32
var E,aI,aJ,aK,aL,f,aM,aN,aO,F,aP,aQ int32
G=m.G0
b=G-160
m.G0=b
o=int32(*_u16(a,uint32(l0)+12))
if o==0{goto p
}
K=int32(*_u16(a,uint32(l0)+14))
c=K&o
if c==0{goto q
}
if l1==0{goto j
}
P=int32(*_u8(a,uint32(l1)+1075))
if P&64==0{goto j
}
r= *_i32(a,uint32(l1)+2064)
if r!=0{goto r
}
s:Fn24489(m,l1,9039391,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j:if c&32==0{goto c
}
S= *_i32(a,uint32(l1)+16)
s= *_i32(a,uint32(S)+28)
if s==0{goto c
}
if l1==0{goto c
}
T= *_i32(a,uint32(s)+4)
U=int32(*_u8(a,uint32(T)))
if U==0{goto c
}
V=int32(*_u8(a,uint32(l1)+1075))
if V&64==0{goto c
}
t= *_i32(a,uint32(l1)+2064)
if t!=0{goto t
}
u:Fn24489(m,l1,8998651,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:if c&16==0{goto k
}
if l1==0{goto d
}
Y=int32(*_u8(a,uint32(l1)+1075))
if Y&64==0{goto k
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto v
}
w: *_i32(a,uint32(b)+144)=9271535
Fn24489(m,l1,8746894,b+144)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k:if l1==0{goto e
}
if c&1024==0{goto e
}
ab=int32(*_u8(a,uint32(l1)+1075))
if ab&64==0{goto e
}
v= *_i32(a,uint32(l1)+2064)
if v!=0{goto x
}
y: *_i32(a,uint32(b)+128)=9380580
Fn24489(m,l1,8746894,b+128)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:if l1==0{goto f
}
if c&512==0{goto f
}
ae=int32(*_u8(a,uint32(l1)+1075))
if ae&64==0{goto f
}
w= *_i32(a,uint32(l1)+2064)
if w!=0{goto z
}
A: *_i32(a,uint32(b)+112)=9425635
Fn24489(m,l1,8746894,b+112)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f:if c&8==0{goto B
}
if l1==0{goto d
}
j=0
ah=int32(*_u8(a,uint32(l1)+1075))
if ah&64==j{g=j
goto l
}
x= *_i32(a,uint32(l1)+2064)
if x!=0{goto C
}
D: *_i32(a,uint32(b)+96)=9385405
Fn24489(m,l1,8746894,b+96)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g=j
l:if g!=0{goto g
}
if c&4==0{goto g
}
ak=int32(*_u8(a,uint32(l1)+1075))
if ak&64==0{goto g
}
y= *_i32(a,uint32(l1)+2064)
if y!=0{goto E
}
F: *_i32(a,uint32(b)+80)=9385427
Fn24489(m,l1,8746894,b+80)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
g:if g|base.B2i32(c&64==0)!=0{goto d
}
an=int32(*_u8(a,uint32(l1)+1075))
if an&64==0{goto d
}
z= *_i32(a,uint32(l1)+2064)
if z!=0{goto G
}
H: *_i32(a,uint32(b)+64)=9253979
Fn24489(m,l1,8595718,b- -64)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d:aq= *_i32(a,uint32(l1)+16)
e= *_i32(a,uint32(aq)+28)
if e!=0{goto I
}
l=9231912
J:if c&256==0{h=e
goto m
}
if l1==0{d=e
goto h
}
if l==0{d=e
goto h
}
at=int32(*_u8(a,uint32(l1)+1075))
if at&64==0{d=e
goto h
}
B= *_i32(a,uint32(l1)+2064)
if B!=0{goto K
}
L: *_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+48)=9231935
Fn24489(m,l1,8616953,b+48)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l1)+16)
ax= *_i32(a,uint32(aw)+28)
d=ax
h:if d!=0{goto M
}
N:aA=int32(*_u8(a,uint32(l1)+1075))
if aA&64==0{h=d
goto m
}
C= *_i32(a,uint32(l1)+2064)
if C!=0{goto O
}
P: *_i32(a,uint32(b)+32)=9231935
Fn24489(m,l1,8933948,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l1)+16)
aE= *_i32(a,uint32(aD)+28)
h=aE
m:if h!=0{k=h
goto n
}
i=0
n=9231912
Q:if c&128==0{goto b
}
if l1==0{f=i
goto i
}
if n==0{f=i
goto i
}
aH=int32(*_u8(a,uint32(l1)+1075))
if aH&64==0{f=i
goto i
}
E= *_i32(a,uint32(l1)+2064)
if E!=0{goto R
}
S: *_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=9405288
Fn24489(m,l1,8616953,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l1)+16)
aL= *_i32(a,uint32(aK)+28)
f=aL
i:if f!=0{goto T
}
U:aO=int32(*_u8(a,uint32(l1)+1075))
if aO&64==0{goto b
}
F= *_i32(a,uint32(l1)+2064)
if F!=0{goto V
}
o: *_i32(a,uint32(b))=9405288
Fn24489(m,l1,8933948,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:m.G0=b+160
return 67
p:if l1==0{goto b
}
H=int32(*_u8(a,uint32(l1)+1075))
if H&64==0{goto b
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto W
}
X:Fn24489(m,l1,9022054,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
W:I= *_i32(a,uint32(p)+4)
if I<=0{goto b
}
goto X
a:return 0
q:if l1==0{goto b
}
L=int32(*_u8(a,uint32(l1)+1075))
if L&64==0{goto b
}
q= *_i32(a,uint32(l1)+2064)
if q!=0{goto Y
}
Z:Fn24489(m,l1,8566361,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
Y:N= *_i32(a,uint32(q)+4)
if N<=0{goto b
}
goto Z
r:Q= *_i32(a,uint32(r)+4)
if Q<=0{goto j
}
goto s
t:W= *_i32(a,uint32(t)+4)
if W<=0{goto c
}
goto u
v:Z= *_i32(a,uint32(u)+4)
if Z<=0{goto k
}
goto w
x:ac= *_i32(a,uint32(v)+4)
if ac<=0{goto e
}
goto y
z:af= *_i32(a,uint32(w)+4)
if af<=0{goto f
}
goto A
B:g=base.B2i32(l1==0)
goto l
C:ai= *_i32(a,uint32(x)+4)
if ai<=0{g=j
goto l
}
goto D
E:al= *_i32(a,uint32(y)+4)
if al<=0{goto g
}
goto F
G:ao= *_i32(a,uint32(z)+4)
if ao<=0{goto d
}
goto H
I:ar= *_i32(a,uint32(e)+8)
as=int32(*_u8(a,uint32(ar)))
if as!=0{goto aa
}
A=9231912
ab:l=A
goto J
aa:A=0
goto ab
n:aF= *_i32(a,uint32(k)+8)
aG=int32(*_u8(a,uint32(aF)))
if aG!=0{goto ac
}
D=9231912
ad:i=k
n=D
goto Q
K:au= *_i32(a,uint32(B)+4)
if au<=0{d=e
goto h
}
goto L
M:if l1==0{k=d
goto n
}
ay= *_i32(a,uint32(d))
az=int32(*_u8(a,uint32(ay)))
if az!=0{k=d
goto n
}
goto N
O:aB= *_i32(a,uint32(C)+4)
if aB<=0{h=d
goto m
}
goto P
ac:D=0
goto ad
R:aI= *_i32(a,uint32(E)+4)
if aI<=0{f=i
goto i
}
goto S
T:if l1==0{goto b
}
aM= *_i32(a,uint32(f))
aN=int32(*_u8(a,uint32(aM)))
if aN!=0{goto b
}
goto U
V:aP= *_i32(a,uint32(F)+4)
if aP<=0{goto b
}
goto o
goto o
}
func Fn25751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var au,j,av,g,c,K,b,L,t,u,v,N,O,P,aw,w int32
var ax,ay,az,Q,x,aA,R,y,aB,S,aC,T,U,k,z,aD int32
var V,aE,l,aF,W,aG,X,aH,A,aI,Y,aJ,B,f,aK,i int32
var aL,Z,aM,C,aa,aN,aO,aP,D,aQ,aR,ab,ac,aS,aT,aU int32
var ad,aV,ae,af,aW,aX,p,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var ag,a7,a8,a9,ba,bb,ah,h,bc,E,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,n,bo,bp,bq,br,bs,bt,F,ai,aj,bu int32
var bv,bw,ak,bx,by,al,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var am,bJ,bK,bL,bM,bN,e,bO,bP,bQ,bR,bS,bT,G,H,an int32
var ao,ap,I,q,bU,bV,r,J,d,bW,aq,bX,ar,bY,bZ,b0 int32
var b1,b2,s int32
var as,b3,b4,o,b5,at int64
_,_,_,_,_,_,_,_,_,_,_,_=av,ay,aZ,a1,be,bk,bm,bq,bz,bH,bJ,bP
if l0==0{goto f
}
au=m.G0
j=au-16
m.G0=j
*_i64(a,uint32(j)+8)=0
as=1000000000
av=Fn37745(m,0,as,j+8)
a=m.M
b3= *_i64(a,uint32(j)+8)
b4=base.I64_div_u_s(b3,as)
m.G0=j+16
g:g=m.G0
c=g+ -64
m.G0=c
K= *_i32(a,uint32(l0))
b= *_i32(a,uint32(K)+76)
o=0
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+56)=o
*_i64(a,uint32(c)+48)=o
*_i64(a,uint32(c)+40)=o
*_i64(a,uint32(c)+32)=o
*_i32(a,uint32(c)+24)=4
L= *_i32(a,uint32(l0)+80)
switch L{case 0:goto h
default:ah=L
case 2:goto d
}
i:if ah!=3{d=0
goto b
}
j:h=0
*_i32(a,uint32(c)+16)=h
bc= *_i32(a,uint32(l0)+96)
E=Fn25753(m,l0,24646220,bc,g+-52,g+-48,1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
switch E+38{case 0:goto k
case 1:goto l
default:}
*_i32(a,uint32(l0)+80)=0
if E!=0{goto m
}
n= *_i32(a,uint32(c)+12)
bo=int32(*_u8(a,uint32(n)))
if bo!=101{goto e
}
bp= *_i32(a,uint32(c)+16)
if uint32(bp)<=8{goto n
}
F= *_i32(a,uint32(n+5))
ai=8
aj=int32(uint32((F^base.I32_rotr(F,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(F,ai)
*_i32(a,uint32(l0)+40)=aj
if aj==0{goto o
}
al=n
p:bz=Fn25714(m,b,-31,8946465)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+12)
m.T0[bB].(func(*base.Module,int32,int32))(m,al,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
d=h
b:m.G0=c- -64
bW= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(bW)+76)
bX= *_i32(a,uint32(aq)+96)
if bX==0{s=d
goto c
}
if d!=0{s=d
goto c
}
ar=0
bY= *_i32(a,uint32(aq)+372)
if bY!= -37{s=ar
goto c
}
bZ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(bZ)+76)
b1=Fn25744(m,b0,b4)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto g
}
s=ar
c:return s
f:return 0
d:ae=0
af= *_i32(a,uint32(l0)+92)
aW= *_i32(a,uint32(l0)+84)
aX= *_i32(a,uint32(l0)+88)
p=Fn25601(m,K,af+aW,aX-af)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if p== -37{goto q
}
if p<0{goto r
}
a6= *_i32(a,uint32(l0)+92)
ag=a6+p
*_i32(a,uint32(l0)+92)=ag
a7= *_i32(a,uint32(l0)+88)
if ag==a7{goto s
}
bb= *_i32(a,uint32(l0)+80)
ah=bb
goto i
h:t=0
*_i32(a,uint32(l0)+40)=t
if l5==t{goto t
}
N=t
u:O=0
*_i32(a,uint32(l0)+92)=O
P=l2+13+N
*_i32(a,uint32(l0)+88)=P
aw= *_i32(a,uint32(b)+4)
w=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,P,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+84)=w
*_i32(a,uint32(c)+20)=w
if w==0{goto v
}
if l5!=0{goto w
}
Q=32768
x: *_i32(a,uint32(c)+48)=Q|l4
x=g+ -44
aA= *_i32(a,uint32(l0)+88)
R=4
y=aA-R
aB= *_i32(a,uint32(x))
S=8
*_i32(a,uint32(aB))=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(y,S)
aC= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aC+R
T= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=T+1
if l5!=0{goto y
}
U=3
z: *_u8(a,uint32(T))=uint8(U)
k= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+96)=k
*_i32(a,uint32(l0)+4)=k+1
z=g+ -44
aD= *_i32(a,uint32(z))
V=8
*_i32(a,uint32(aD))=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(k,V)
aE= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aE+4
l=g+ -44
aF= *_i32(a,uint32(l))
W=8
*_i32(a,uint32(aF))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(l2,W)
aG= *_i32(a,uint32(l))
X=aG+4
*_i32(a,uint32(l))=X
if l2!=0{goto A
}
B:if l5==0{goto C
}
D: *_i32(a,uint32(l0)+80)=2
goto d
t:u= *_i32(a,uint32(c)+24)
v=8
N=u&12+u<<3&v+u<<2&v+v
goto u
a:return 0
v:ay=Fn25714(m,b,-6,8514141)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=O
goto b
w:Q=16384
goto x
y:U=11
goto z
A:if l2!=0{goto E
}
F:aH= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aH+l2
goto B
E:base.MemoryCopy(m,X,l1,l2)
goto F
C:A=g+ -44
aI= *_i32(a,uint32(A))
Y=8
*_i32(a,uint32(aI))=int32(uint32((l3^base.I32_rotr(l3,int32(16)))&-16711936)>>(uint(Y)%32))^base.I32_rotr(l3,Y)
aJ= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aJ+4
B= *_i32(a,uint32(c)+20)
f=g+ -40
aK=m.G0
i=aK-16
m.G0=i
*_i32(a,uint32(i)+12)=B
if f==0{goto G
}
aL= *_i32(a,uint32(f))
Fn25718(m,i+12,aL&15)
a=m.M
Z= *_i32(a,uint32(f))
if Z&1!=0{goto H
}
C=Z
I:if C&2!=0{goto J
}
D=C
K:if D&4!=0{goto L
}
ab=D
M:if ab&8!=0{goto N
}
O:aU= *_i32(a,uint32(i)+12)
ad=aU-B
P:m.G0=i+16
aV= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=ad+aV
goto D
G:Fn20854(m,B,0)
a=m.M
ad=4
goto P
H:b5= *_i64(a,uint32(f)+8)
Fn25719(m,i+12,b5)
a=m.M
aM= *_i32(a,uint32(f))
C=aM
goto I
J:aa=i+12
aN= *_i32(a,uint32(f)+16)
Fn25718(m,aa,aN)
a=m.M
aO= *_i32(a,uint32(f)+20)
Fn25718(m,aa,aO)
a=m.M
aP= *_i32(a,uint32(f))
D=aP
goto K
L:aQ= *_i32(a,uint32(f)+24)
Fn25718(m,i+12,aQ)
a=m.M
aR= *_i32(a,uint32(f))
ab=aR
goto M
N:ac=i+12
aS= *_i32(a,uint32(f)+28)
Fn25718(m,ac,aS)
a=m.M
aT= *_i32(a,uint32(f)+32)
Fn25718(m,ac,aT)
a=m.M
goto O
q:aZ=Fn25714(m,b,-37,9008016)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
d=ae
goto b
r:a1=Fn25714(m,b,p,9511136)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+84)
a4= *_i32(a,uint32(b)+12)
m.T0[a4].(func(*base.Module,int32,int32))(m,a3,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i64(a,uint32(l0)+80)=0
d=ae
goto b
s:a8= *_i32(a,uint32(l0)+84)
a9= *_i32(a,uint32(b)+12)
m.T0[a9].(func(*base.Module,int32,int32))(m,a8,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i64(a,uint32(l0)+80)=3
goto j
k:bg= *_i32(a,uint32(c)+16)
if bg!=0{goto Q
}
R:bk=Fn25714(m,b,-31,8795721)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d=h
goto b
l:be=Fn25714(m,b,-37,8964909)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d=h
goto b
Q:bh= *_i32(a,uint32(c)+12)
bi= *_i32(a,uint32(b)+12)
m.T0[bi].(func(*base.Module,int32,int32))(m,bh,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto R
m:bm=Fn25714(m,b,E,8964841)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
d=h
goto b
e:am= *_i32(a,uint32(c)+16)
if uint32(am)<=9{goto S
}
e=Fn25725(m,b,4184)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if e==0{goto T
}
*_i32(a,uint32(e)+uint32(_consts[60]))=base.B2i32(l5!=0)
G= *_i32(a,uint32(c)+12)
H= *_i32(a,uint32(G+5))
an=8
ao=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(H,an)
ap=am-9
if uint32(ao)<uint32(ap){goto U
}
I=ap
V:if 4092<=uint32(I){goto W
}
q=I
X: *_i32(a,uint32(e)+uint32(_consts[61]))=q
if q!=0{goto Y
}
Z:bU= *_i32(a,uint32(b)+12)
m.T0[bU].(func(*base.Module,int32,int32))(m,G,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
r=l0+32
*_i32(a,uint32(e))=0
*_i32(a,uint32(e)+8)=r
J= *_i32(a,uint32(r))
*_i32(a,uint32(r))=e
*_i32(a,uint32(e)+4)=J
if J!=0{goto aa
}
*_i32(a,uint32(r)+4)=e
ab:at=0
*_i64(a,uint32(e)+uint32(_consts[62]))=at
*_i32(a,uint32(e)+12)=l0
*_i64(a,uint32(e)+uint32(_consts[63]))=at
d=e
goto b
n:bq=Fn25714(m,b,-31,9205442)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+12)
m.T0[bs].(func(*base.Module,int32,int32))(m,n,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
d=h
goto b
ac:bD= *_i32(a,uint32(c)+16)
if bD!=0{goto ad
}
ae:bH=Fn25714(m,b,-31,9303144)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d=h
goto b
af: *_i32(a,uint32(l0)+80)=3
d=h
goto b
o:bu= *_i32(a,uint32(b)+12)
m.T0[bu].(func(*base.Module,int32,int32))(m,n,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(l0)+96)
ak=Fn25749(m,l0,102,bw,g+-52,g+-48,10)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
switch ak+38{case 0:goto ac
case 1:goto af
default:}
if ak==0{goto e
}
by= *_i32(a,uint32(c)+12)
al=by
goto p
ad:bE= *_i32(a,uint32(c)+12)
bF= *_i32(a,uint32(b)+12)
m.T0[bF].(func(*base.Module,int32,int32))(m,bE,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto ae
S:bJ=Fn25714(m,b,-31,9303144)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(c)+12)
bM= *_i32(a,uint32(b)+12)
m.T0[bM].(func(*base.Module,int32,int32))(m,bL,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d=h
goto b
T:bP=Fn25714(m,b,-6,8908697)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(c)+12)
bS= *_i32(a,uint32(b)+12)
m.T0[bS].(func(*base.Module,int32,int32))(m,bR,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
d=h
goto b
U:I=ao
goto V
W:q=4092
goto X
Y:base.MemoryCopy(m,e+16,G+9,q)
goto Z
aa: *_i32(a,uint32(J))=e
goto ab
}
func Fn30066(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e8,e9,fa,b,fb,e,fc,fd,fe,ff,bI,fg,f,fh,u,l int32
var h,bJ,av,d,bK,fi,D,j,g,fj,bL,fk,fl,fm,aw,v int32
var ax,n,bM,fn,o,bN,ay,bO,bP,bQ,fo,bR,bS,fp,bT,bU int32
var bV,bW,E,bX,bY,fq,bZ,az,b0,aA,w,b1,aB,b2,b3,b4 int32
var b5,b6,b7,i,b8,b9,ca,cb,aC,c,x,y,cc,cd,p,ce int32
var fr,z,aD,cf,cg,ch,ci,cj,fs,ck,cl,ft,cm,cn,co,cp int32
var F,cq,cr,fu,cs,aE,ct,aF,G,cu,cv,cw,cx,cy,cz,q int32
var cA,cB,cC,fv,cD,fw,cE,aG,r,cF,fx,s,aH,cG,cH,cI int32
var cJ,fy,cK,cL,fz,cM,cN,cO,cP,H,cQ,cR,fA,cS,aI,cT int32
var aJ,I,cU,cV,cW,cX,cY,cZ,t,c0,c1,c2,fB,fC,J,fD int32
var c3,fE,c4,fF,fG,c5,fH,fI,c6,aK,fJ,fK,c7,fL,aL,fM int32
var fN,fO,fP,fQ,fR,c8,c9,fS,K,A,da,db,dc,aM,aN,L int32
var fT,dd,fU,de,fV,df,fW,dg,aO,dh,di,aP,aQ,dj,fX,dk int32
var dl,aR,dm,fY,N,B,dn,do,dp,dq,dr,aS,aT,O,fZ,ds int32
var f0,dt,f1,du,f2,dv,aU,dw,dx,aV,aW,dy,f3,dz,dA,f4 int32
var aX,dB,f5,dC,P,dD,dE,dF,dG,C,dH,aY,aZ,Q,f6,dI int32
var f7,dJ,f8,dK,f9,dL,a0,dM,dN,a1,a2,dO,ga,dP,dQ,a3 int32
var a4,dR,gb,dS,dT,gc,a5,dU,R,S,T,gd,dV,ge,dW,gf int32
var dX,gg,U,dY,dZ,a6,a7,d0,gh,a8,d1,a9,d2,gi,d3,d4 int32
var gj,ba,d5,V,W,X,gk,gl,gm,gn,Y,d6,d7,bb,bc,d8 int32
var gp,bd,d9,be,ea,gq,eb,ec,ed,ee,gr,bf,ef,Z,aa,ab int32
var gs,gt,gu,gv,ac,eg,eh,bg,bh,ei,gw,bi,ej,bj,ek,el int32
var gx,gy,ad,em,gz,gA,en,gB,gC,eo,gD,gE,ep,gF,gG,eq int32
var gH,gI,er,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV int32
var gW,gX,gY,gZ,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,g0,es,ae,et,g1,g2,eu,g3,g4,ev,g5,g6 int32
var ew,g7,g8,af,ex,g9,ha,hb,ey,hc,hd,he,ez,hf,hg,hh int32
var hi,eA,hj,hk,hl,hm,hn,eB,ho,hp,eC,hq,hr,eD,hs,ht int32
var hu,hv,eE,hw,eF,ag,hx,hy,hz,hA,eG,hB,hC,ah,hD,eH int32
var ai,hE,hF,eI,hG,hH,eJ,hI,hJ,eK,hK,hL,eL,bA,hM,hN int32
var hO,eM,hP,hQ,eN,hR,hS,hT,eO,hU,hV,hW,eP,hX,hY,aj int32
var hZ,eQ,h0,h1,h2,eR,h3,h4,ak,eS,h5,h6,bB,eT,h7,h8 int32
var bC,eU,eV,eW,al,h9,eX,ia,ib,bD,ic,id,bE,k,ie,eY int32
var ig,eZ,bF,am,ih,ii,e0,ij,ik,il,an,im,e1,in,e2,io int32
var ip,e3,iq,ir,bG,is,it,iu,e4,iv,e5,e6,bH int32
var iw,ix,ao,ap,iy,aq,iz,ar,as,at,e7,iA,au int64
var iB float32
_,_,_=fn,fr,fx
e8=m.G0
e9=m.G4
if e8-e9<65536{goto w
}
fa=m.G0
b=fa-144
m.G0=b
fb= *_i32(a,uint32(l1)+288)
if fb<=0{bH=1
goto d
}
e=(b+16)& -32
fc=int32(*(*uint16)(unsafe.Add(a,_consts[64])))
fd=int32(*(*uint16)(unsafe.Add(a,_consts[65])))
fe=int32(*(*uint16)(unsafe.Add(a,_consts[66])))
ff=int32(*(*uint16)(unsafe.Add(a,_consts[67])))
x:bI=16
fg= *_i32(a,uint32(l1)+24)
f= *_i32(a,uint32(fg)+4)
fh= *_i32(a,uint32(f)+12)
u= *_i32(a,uint32(l1)+4)
l=fh-u<<4
if bI<=l{goto y
}
h=l
z:bJ=1
av=h+bJ
d=av>>(uint(bJ)%32)
bK=16
fi= *_i32(a,uint32(f)+8)
D= *_i32(a,uint32(l1))
j=fi-D<<4
if bK<=j{goto A
}
g=j
B:fj= *_i32(a,uint32(f)+32)
bL=(fj*u+D)<<3
fk= *_i32(a,uint32(f)+24)
fl= *_i32(a,uint32(f)+20)
fm= *_i32(a,uint32(f)+16)
aw= *_i32(a,uint32(f)+28)
v=fm+(aw*u+D)<<4
ax= *_i32(a,uint32(l1)+8)
if 0<l{goto C
}
az=ax
D:b0=0
aA=(b0-h)&3
if aA==b0{goto E
}
w=az
b1=aA<<5
F:aB=32
b2=w-aB
iw= *_i64(a,uint32(b2)+8)
*_i64(a,uint32(w)+8)=iw
ix= *_i64(a,uint32(b2))
*_i64(a,uint32(w))=ix
b3=w+aB
b4=b1-aB
if b4!=0{w=b3
b1=b4
goto F
}
b5=b3
b6=aA+h
G:b7=1
if uint32(h-13)<3{aC=b7
goto e
}
i=b5
b8=b6-16
H:b9=32
ca=i-b9
ao= *_i64(a,uint32(ca)+8)
*_i64(a,uint32(i)+8)=ao
ap= *_i64(a,uint32(ca))
*_i64(a,uint32(i))=ap
*_i64(a,uint32(i+b9))=ap
*_i64(a,uint32(i+40))=ao
*_i64(a,uint32(i- -64))=ap
*_i64(a,uint32(i+72))=ao
*_i64(a,uint32(i+96))=ap
*_i64(a,uint32(i+104))=ao
cb=b8+4
if cb!=0{i=i+128
b8=cb
goto H
}
aC=b7
e:c=(g+1)>>1
x=fk+bL
y=bL+fl
cc= *_i32(a,uint32(l1)+8)
cd=cc+16
if 0<d{goto I
}
aE=cd
J:ct=0
aF=(ct-d)&3
if aF==ct{goto K
}
G=aE
cu=aF
L:cv=32
iy= *_i64(a,uint32(G-cv))
*_i64(a,uint32(G))=iy
cw=G+cv
cx=cu-1
if cx!=0{G=cw
cu=cx
goto L
}
cy=cw
cz=aF+d
M:if 3<=uint32(d-5){goto N
}
O:fv= *_i32(a,uint32(l1)+8)
cD=fv+24
if 0<d{cE=1
aG=cD
goto f
}
aI=cD
P:cT=0
aJ=(cT-d)&3
if aJ==cT{goto Q
}
I=aI
cU=aJ
R:cV=32
iz= *_i64(a,uint32(I-cV))
*_i64(a,uint32(I))=iz
cW=I+cV
cX=cU-1
if cX!=0{I=cW
cU=cX
goto R
}
cY=cW
cZ=aJ+d
S:if uint32(d-5)<3{goto g
}
t=cY-32
c0=cZ-8
T:c1=t+128
ar= *_i64(a,uint32(t))
*_i64(a,uint32(c1))=ar
*_i64(a,uint32(t+96))=ar
*_i64(a,uint32(t- -64))=ar
*_i64(a,uint32(t+32))=ar
c2=c0+4
if c2!=0{t=c1
c0=c2
goto T
}
g:if e==0{goto b
}
if D==0{goto U
}
if u==0{goto V
}
fK= *_i32(a,uint32(l1)+308)
c7=1
fL= *_i32(a,uint32(f)+28)
aL= -1
fM=int32(*_u8(a,uint32(v+(fL^aL))))
*_u8(a,uint32(fK-c7))=uint8(fM)
fN= *_i32(a,uint32(l1)+312)
fO= *_i32(a,uint32(f)+32)
fP=int32(*_u8(a,uint32(y+(fO^aL))))
*_u8(a,uint32(fN-c7))=uint8(fP)
fQ= *_i32(a,uint32(f)+32)
fR=int32(*_u8(a,uint32(x+(fQ^aL))))
c8=316
c9=fR
W:fS= *_i32(a,uint32(l1+c8))
*_u8(a,uint32(fS-1))=uint8(c9)
K= *_i32(a,uint32(l1)+308)
if l<=0{goto X
}
A= *_i32(a,uint32(f)+28)
da=h&3
db=v-1
dc=0
if 4<=l{goto Y
}
dh=db
di=dc
Z:aP=dh
aQ=di+K
dj=da
aa:fX=int32(*_u8(a,uint32(aP)))
*_u8(a,uint32(aQ))=uint8(fX)
dk=1
dl=dj-dk
if dl!=0{aP=aP+A
aQ=aQ+dk
dj=dl
goto aa
}
ab:if aC==0{goto h
}
aR=h
ac:dm=16-aR
if dm==0{goto h
}
fY=int32(*_u8(a,uint32(K+h-1)))
base.MemoryFill(m,aR+K,fY,dm)
h:N= *_i32(a,uint32(l1)+312)
if d<=0{goto ad
}
B= *_i32(a,uint32(f)+32)
dn=3
do=d&dn
dp=1
dq=y-dp
dr=0
if uint32(dn)<=uint32(d-dp){goto ae
}
dw=dq
dx=dr
af:aV=dw
aW=dx+N
dy=do
ag:f3=int32(*_u8(a,uint32(aV)))
*_u8(a,uint32(aW))=uint8(f3)
dz=1
dA=dy-dz
if dA!=0{aV=aV+B
aW=aW+dz
dy=dA
goto ag
}
ah:if uint32(d)<8{aX=d
goto i
}
f4= *_i32(a,uint32(l1)+316)
P=f4
ai:dD=3
dE=d&dD
dF=1
dG=x-dF
C= *_i32(a,uint32(f)+32)
dH=0
if uint32(dD)<=uint32(d-dF){goto aj
}
dM=dG
dN=dH
ak:a1=dM
a2=dN+P
dO=dE
al:ga=int32(*_u8(a,uint32(a1)))
*_u8(a,uint32(a2))=uint8(ga)
dP=1
dQ=dO-dP
if dQ!=0{a1=a1+C
a2=a2+dP
dO=dQ
goto al
}
am:if 7<uint32(d){goto c
}
a3=d
a4=P
an:dR=8-a3
if dR==0{goto c
}
gb=int32(*_u8(a,uint32(a4+d-1)))
base.MemoryFill(m,a3+a4,gb,dR)
c: *_i32(a,uint32(l1)+320)=e
dS=e+16
*_i32(a,uint32(l1)+324)=dS
if u==0{goto ao
}
if j<=0{goto ap
}
dT=g&3
gc= *_i32(a,uint32(f)+28)
a5=v-gc
dU=0
if 4<=j{goto aq
}
dY=a5
dZ=dU
ar:a6=dY
a7=e+dZ
d0=dT
as:gh=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(a7))=uint8(gh)
a8=1
d1=d0-a8
if d1!=0{a6=a6+a8
a7=a7+a8
d0=d1
goto as
}
at:if 15<uint32(j){goto j
}
a9=g
au:d2=16-a9
if d2==0{goto j
}
gi=int32(*_u8(a,uint32(e+g-1)))
base.MemoryFill(m,e+a9,gi,d2)
j:if c<=0{goto av
}
d3=3
d4=c&d3
gj= *_i32(a,uint32(f)+32)
ba=y-gj
d5=0
if uint32(d3)<=uint32(c-1){goto aw
}
d6=ba
d7=d5
ax:bb=d6
bc=e+d7+16
d8=d4
ay:gp=int32(*_u8(a,uint32(bb)))
*_u8(a,uint32(bc))=uint8(gp)
bd=1
d9=d8-bd
if d9!=0{bb=bb+bd
bc=bc+bd
d8=d9
goto ay
}
az:if uint32(c)<8{be=c
goto k
}
ec=e+24
aA:ed=3
ee=c&ed
gr= *_i32(a,uint32(f)+32)
bf=x-gr
ef=0
if uint32(ed)<=uint32(c-1){goto aB
}
eg=bf
eh=ef
aC:bg=eg
bh=e+eh+24
ei=ee
aD:gw=int32(*_u8(a,uint32(bg)))
*_u8(a,uint32(bh))=uint8(gw)
bi=1
ej=ei-bi
if ej!=0{bg=bg+bi
bh=bh+bi
ei=ej
goto aD
}
aE:if 7<uint32(c){goto b
}
bj=c
ek=ec
aF:el=8-bj
if el==0{goto b
}
gx=int32(*_u8(a,uint32(c+ek-1)))
base.MemoryFill(m,e+bj+24,gx,el)
b:gy= *_i32(a,uint32(l1)+24)
ad=0
em= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(em))=ad
gz= *_i32(a,uint32(l1)+24)
gA= *_i32(a,uint32(gz)+48)
en=em+gA
*_i32(a,uint32(en))=ad
gB= *_i32(a,uint32(l1)+24)
gC= *_i32(a,uint32(gB)+48)
eo=en+gC
*_i32(a,uint32(eo))=ad
gD= *_i32(a,uint32(l1)+24)
gE= *_i32(a,uint32(gD)+48)
*_i32(a,uint32(eo+gE))=ad
ep= *_i32(a,uint32(l1)+28)
gF=int32(*_u8(a,uint32(ep)))
gG=gF&252|1
*_u8(a,uint32(ep))=uint8(gG)
eq= *_i32(a,uint32(l1)+28)
gH=int32(*_u8(a,uint32(eq)))
gI=gH&239|0
*_u8(a,uint32(eq))=uint8(gI)
er= *_i32(a,uint32(l1)+28)
gJ=int32(*_u8(a,uint32(er)))
gK=gJ&159
*_u8(a,uint32(er))=uint8(gK)
gL= *_i32(a,uint32(gy)+uint32(_consts[68]))
if gL<=1{goto aG
}
hl= *_i32(a,uint32(l1)+20)
hm= *_i32(a,uint32(l1))
if hm!=0{goto aH
}
eB=0
aI:ho= *_i32(a,uint32(l1)+4)
if ho!=0{goto aJ
}
eC=0
aK:hq= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[hq].(func(*base.Module,int32,int32,int32))(m,hl,eB,eC)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
*_i64(a,uint32(b)+80)=4294967296
eD=0
hs= *_i32(a,uint32(l1)+8)
ht= *_i32(a,uint32(l1)+20)
hu= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[hu].(func(*base.Module,int32,int32,int32,int32,int32))(m,hs,ht+ff,eD,16,b+80)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
eE= *_i32(a,uint32(b)+80)
if 2<=eE{goto aL
}
ag=0
aM: *_i64(a,uint32(b)+80)=4294967296
hx= *_i32(a,uint32(l1)+8)
hy= *_i32(a,uint32(l1)+20)
hz= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[hz].(func(*base.Module,int32,int32,int32,int32,int32))(m,hx,hy+fe,0,16,b+80)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
eG= *_i32(a,uint32(b)+80)
if 2<=eG{goto aN
}
ah=eD
aO:hD=base.B2i32(ag<ah)
eH= *_i32(a,uint32(l1)+36)
ai=hD&255*16843009
*_i32(a,uint32(eH))=ai
hE= *_i32(a,uint32(l1)+24)
hF= *_i32(a,uint32(hE)+48)
eI=eH+hF
*_i32(a,uint32(eI))=ai
hG= *_i32(a,uint32(l1)+24)
hH= *_i32(a,uint32(hG)+48)
eJ=eI+hH
*_i32(a,uint32(eJ))=ai
hI= *_i32(a,uint32(l1)+24)
hJ= *_i32(a,uint32(hI)+48)
*_i32(a,uint32(eJ+hJ))=ai
eK= *_i32(a,uint32(l1)+28)
hK=int32(*_u8(a,uint32(eK)))
hL=hK&252|1
*_u8(a,uint32(eK))=uint8(hL)
if ag<ah{goto aP
}
eL=ag
aQ:bA=eL*3+2
l:hM= *_i32(a,uint32(l1)+20)
hN= *_i32(a,uint32(l1))
if hN!=0{goto aR
}
eM=0
aS:hP= *_i32(a,uint32(l1)+4)
if hP!=0{goto aT
}
eN=0
aU:hR= *(*int32)(unsafe.Add(a,_consts[71]))
m.T0[hR].(func(*base.Module,int32,int32,int32))(m,hM,eM,eN)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
*_i64(a,uint32(b)+80)=4294967296
hT= *_i32(a,uint32(l1)+8)
eO=16
hU= *_i32(a,uint32(l1)+20)
hV= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[hV].(func(*base.Module,int32,int32,int32,int32,int32))(m,hT+eO,hU+fd,eO,24,b+80)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
eP= *_i32(a,uint32(b)+80)
if 2<=eP{goto aV
}
aj=0
aW: *_i64(a,uint32(b)+80)=4294967296
hZ= *_i32(a,uint32(l1)+8)
eQ=16
h0= *_i32(a,uint32(l1)+20)
h1= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[h1].(func(*base.Module,int32,int32,int32,int32,int32))(m,hZ+eQ,h0+fc,eQ,24,b+80)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
eR= *_i32(a,uint32(b)+80)
if 2<=eR{goto aX
}
ak=0
aY:eS= *_i32(a,uint32(l1)+28)
h5=int32(*_u8(a,uint32(eS)))
h6=h5&243|base.B2i32(ak<aj)<<2&12
*_u8(a,uint32(eS))=uint8(h6)
if ak<aj{goto aZ
}
bB=ak
a0:eT=bB|bB>>31
h7= *_i32(a,uint32(l0)+1052)
*_i32(a,uint32(l0)+1052)=eT+h7
h8= *_i32(a,uint32(l1)+28)
bC=255
eU=(eT+bA)>>2
eV=bC-eU
if uint32(bC)<=uint32(eV){goto a1
}
eW=eV
a2:if eU<=255{goto a3
}
al=0
a4: *_u8(a,uint32(h8)+1)=uint8(al)
h9= *_i32(a,uint32(l0)+1048)
*_i32(a,uint32(l0)+1048)=h9+al
eX=l0+24+al<<2
ia= *_i32(a,uint32(eX))
*_i32(a,uint32(eX))=ia+1
ib= *_i32(a,uint32(l0)+uint32(_consts[72]))
bD=Fn30053(m,l1,ib)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
if bD==0{bH=bD
goto d
}
id= *_i32(a,uint32(l1))
bE=id+1
*_i32(a,uint32(l1))=bE
k= *_i32(a,uint32(l1)+24)
ie= *_i32(a,uint32(k)+40)
if ie==bE{goto a5
}
ir= *_i32(a,uint32(l1)+36)
bG=4
*_i32(a,uint32(l1)+36)=ir+bG
is= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=is+bG
it= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=it+bG
iu= *_i32(a,uint32(l1)+320)
e4=16
*_i32(a,uint32(l1)+320)=iu+e4
iv= *_i32(a,uint32(l1)+324)
*_i32(a,uint32(l1)+324)=iv+e4
m:e5= *_i32(a,uint32(l1)+288)
e6=1
*_i32(a,uint32(l1)+288)=e5-e6
if e6<e5{goto x
}
bH=bD
d:m.G0=b+144
return bH
w:base.Wasm_trap_unreachable()
for{}
y:h=bI
goto z
A:g=bK
goto B
C:n=16-g
if l==1{goto a6
}
bM=1
fn=base.B2i32(15<j)
o=ax-bM
bN=h&30
ay=v
a7:bO=0
bP=base.B2i32(g==bO)
if bP==bO{goto a8
}
a9:if 15<j{goto n
}
if n==0{goto n
}
bQ=o+g
fo=int32(*_u8(a,uint32(bQ)))
base.MemoryFill(m,bQ+1,fo,n)
n:bR=aw+ay
if bP==0{goto ba
}
bb:if 15<j{goto o
}
if n==0{goto o
}
bS=o+g
fp=int32(*_u8(a,uint32(bS+32)))
base.MemoryFill(m,bS+33,fp,n)
o:bT=o- -64
bU=aw+bR
bV=bN-2
if bV!=0{o=bT
bN=bV
ay=bU
goto a7
}
bW=bT+1
if h&bM==0{bZ=bW
goto bc
}
E=bW
bX=bU
bd:if g!=0{goto be
}
bf:if 15<j{goto p
}
if n==0{goto p
}
bY=E+g
fq=int32(*_u8(a,uint32(bY-1)))
base.MemoryFill(m,bY,fq,n)
p:bZ=E+32
bc:if 15<l{aC=0
goto e
}
az=bZ
goto D
a6:E=ax
bX=v
goto bd
a8:base.MemoryCopy(m,o+1,ay,g)
goto a9
ba:base.MemoryCopy(m,o+33,bR,g)
goto bb
be:base.MemoryCopy(m,E,bX,g)
goto bf
E:b5=az
b6=h
goto G
f:r=8-c
if d==1{goto bg
}
cF= *_i32(a,uint32(f)+32)
fx=base.B2i32(7<c)
s=aG-1
aH=x
cG=d& -2
bh:cH=0
cI=base.B2i32(c==cH)
if cI==cH{goto bi
}
bj:if 7<c{goto q
}
if r==0{goto q
}
cJ=s+c
fy=int32(*_u8(a,uint32(cJ)))
base.MemoryFill(m,cJ+1,fy,r)
q:cK=aH+cF
if cI==0{goto bk
}
bl:if 7<c{goto r
}
if r==0{goto r
}
cL=s+c
fz=int32(*_u8(a,uint32(cL+32)))
base.MemoryFill(m,cL+33,fz,r)
r:cM=s- -64
cN=cK+cF
cO=cG-2
if cO!=0{s=cM
aH=cN
cG=cO
goto bh
}
cP=cM+1
if av&2==0{cS=cP
goto bm
}
H=cP
cQ=cN
bn:if c!=0{goto bo
}
bp:if 7<c{goto s
}
if r==0{goto s
}
cR=H+c
fA=int32(*_u8(a,uint32(cR-1)))
base.MemoryFill(m,cR,fA,r)
s:cS=H+32
bm:if cE==0{goto g
}
aI=cS
goto P
bq:fw= *_i32(a,uint32(l1)+8)
cE=0
aG=fw+24
goto f
I:p=8-c
if d!=1{goto br
}
F=cd
cq=y
bs:if c!=0{goto bt
}
bu:if 7<c{goto t
}
if p==0{goto t
}
cr=F+c
fu=int32(*_u8(a,uint32(cr-1)))
base.MemoryFill(m,cr,fu,p)
t:cs=F+32
bv:if 7<d{goto bq
}
aE=cs
goto J
br:ce= *_i32(a,uint32(f)+32)
fr=base.B2i32(7<c)
z=cc+48
aD=y
cf=d&2147483646
bw:cg=z-32
ch=0
ci=base.B2i32(c==ch)
if ci==ch{goto bx
}
by:if 7<c{goto u
}
if p==0{goto u
}
cj=z+c
fs=int32(*_u8(a,uint32(cj-33)))
base.MemoryFill(m,cj-32,fs,p)
u:ck=aD+ce
if ci==0{goto bz
}
bA:if 7<c{goto v
}
if p==0{goto v
}
cl=z+c
ft=int32(*_u8(a,uint32(cl-1)))
base.MemoryFill(m,cl,ft,p)
v:cm=z- -64
cn=ck+ce
co=cf-2
if co!=0{z=cm
aD=cn
cf=co
goto bw
}
cp=cm-32
if av&2==0{cs=cp
goto bv
}
F=cp
cq=cn
goto bs
bx:base.MemoryCopy(m,cg,aD,c)
goto by
bz:base.MemoryCopy(m,cg+32,ck,c)
goto bA
bt:base.MemoryCopy(m,F,cq,c)
goto bu
K:cy=aE
cz=d
goto M
N:q=cy-32
cA=cz-8
bB:cB=q+128
aq= *_i64(a,uint32(q))
*_i64(a,uint32(cB))=aq
*_i64(a,uint32(q+96))=aq
*_i64(a,uint32(q- -64))=aq
*_i64(a,uint32(q+32))=aq
cC=cA+4
if cC!=0{q=cB
cA=cC
goto bB
}
goto O
bg:H=aG
cQ=x
goto bn
bi:base.MemoryCopy(m,s+1,aH,c)
goto bj
bk:base.MemoryCopy(m,s+33,cK,c)
goto bl
bo:base.MemoryCopy(m,H,cQ,c)
goto bp
Q:cY=aI
cZ=d
goto S
U:fB= *_i32(a,uint32(l1)+316)
fC= *_i32(a,uint32(l1)+4)
if 0<fC{goto bC
}
J=127
bD: *_u8(a,uint32(fB-1))=uint8(J)
fD= *_i32(a,uint32(l1)+312)
c3=1
*_u8(a,uint32(fD-c3))=uint8(J)
fE= *_i32(a,uint32(l1)+308)
*_u8(a,uint32(fE-c3))=uint8(J)
c4= *_i32(a,uint32(l1)+308)
as= -9114861777597660799
*_i64(a,uint32(c4)+8)=as
*_i64(a,uint32(c4))=as
fF= *_i32(a,uint32(l1)+312)
*_i64(a,uint32(fF))=as
fG= *_i32(a,uint32(l1)+316)
*_i64(a,uint32(fG))=as
c5=0
*_i32(a,uint32(l1)+160)=c5
fH= *_i32(a,uint32(l1)+304)
if fH==c5{goto c
}
*_i32(a,uint32(l1)+300)=0
goto c
bC:J= -127
goto bD
V:fI= *_i32(a,uint32(l1)+316)
c6=1
aK=127
*_u8(a,uint32(fI-c6))=uint8(aK)
fJ= *_i32(a,uint32(l1)+312)
*_u8(a,uint32(fJ-c6))=uint8(aK)
c8=308
c9=aK
goto W
X:aR=0
goto ac
Y:aM=db
aN=dc
bE:L=aN+K
fT=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(L))=uint8(fT)
dd=aM+A
fU=int32(*_u8(a,uint32(dd)))
*_u8(a,uint32(L+1))=uint8(fU)
de=dd+A
fV=int32(*_u8(a,uint32(de)))
*_u8(a,uint32(L+2))=uint8(fV)
df=de+A
fW=int32(*_u8(a,uint32(df)))
*_u8(a,uint32(L+3))=uint8(fW)
dg=df+A
aO=aN+4
if h&28!=aO{aM=dg
aN=aO
goto bE
}
if da==0{goto ab
}
dh=dg
di=aO
goto Z
i:dB=8-aX
if dB!=0{goto bF
}
bG:dC= *_i32(a,uint32(l1)+316)
if 0<d{P=dC
goto ai
}
a3=0
a4=dC
goto an
ad:aX=0
goto i
ae:aS=dq
aT=dr
bH:O=aT+N
fZ=int32(*_u8(a,uint32(aS)))
*_u8(a,uint32(O))=uint8(fZ)
ds=aS+B
f0=int32(*_u8(a,uint32(ds)))
*_u8(a,uint32(O+1))=uint8(f0)
dt=ds+B
f1=int32(*_u8(a,uint32(dt)))
*_u8(a,uint32(O+2))=uint8(f1)
du=dt+B
f2=int32(*_u8(a,uint32(du)))
*_u8(a,uint32(O+3))=uint8(f2)
dv=du+B
aU=aT+4
if d&2147483644!=aU{aS=dv
aT=aU
goto bH
}
if do==0{goto ah
}
dw=dv
dx=aU
goto af
bF:f5=int32(*_u8(a,uint32(N+d-1)))
base.MemoryFill(m,aX+N,f5,dB)
goto bG
aj:aY=dG
aZ=dH
bI:Q=aZ+P
f6=int32(*_u8(a,uint32(aY)))
*_u8(a,uint32(Q))=uint8(f6)
dI=aY+C
f7=int32(*_u8(a,uint32(dI)))
*_u8(a,uint32(Q+1))=uint8(f7)
dJ=dI+C
f8=int32(*_u8(a,uint32(dJ)))
*_u8(a,uint32(Q+2))=uint8(f8)
dK=dJ+C
f9=int32(*_u8(a,uint32(dK)))
*_u8(a,uint32(Q+3))=uint8(f9)
dL=dK+C
a0=aZ+4
if d&-4!=a0{aY=dL
aZ=a0
goto bI
}
if dE==0{goto am
}
dM=dL
dN=a0
goto ak
ao:at=9187201950435737471
*_i64(a,uint32(e)+24)=at
*_i64(a,uint32(e)+16)=at
*_i64(a,uint32(e)+8)=at
*_i64(a,uint32(e))=at
goto b
ap:a9=0
goto au
aq:R=dU
bJ:S=e+R
T=a5+R
gd=int32(*_u8(a,uint32(T)))
*_u8(a,uint32(S))=uint8(gd)
dV=1
ge=int32(*_u8(a,uint32(T+dV)))
*_u8(a,uint32(S+dV))=uint8(ge)
dW=2
gf=int32(*_u8(a,uint32(T+dW)))
*_u8(a,uint32(S+dW))=uint8(gf)
dX=3
gg=int32(*_u8(a,uint32(T+dX)))
*_u8(a,uint32(S+dX))=uint8(gg)
U=R+4
if g&28!=U{R=U
goto bJ
}
if dT==0{goto at
}
dY=a5+U
dZ=U
goto ar
k:ea=8-be
if ea!=0{goto bK
}
bL:eb=e+24
if 0<c{ec=eb
goto aA
}
bj=0
ek=eb
goto aF
av:be=0
goto k
aw:V=d5
bM:W=e+V
X=ba+V
gk=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(W+16))=uint8(gk)
gl=int32(*_u8(a,uint32(X+1)))
*_u8(a,uint32(W+17))=uint8(gl)
gm=int32(*_u8(a,uint32(X+2)))
*_u8(a,uint32(W+18))=uint8(gm)
gn=int32(*_u8(a,uint32(X+3)))
*_u8(a,uint32(W+19))=uint8(gn)
Y=V+4
if c&2147483644!=Y{V=Y
goto bM
}
if d4==0{goto az
}
d6=ba+Y
d7=Y
goto ax
bK:gq=int32(*_u8(a,uint32(c+dS-1)))
base.MemoryFill(m,e+be+16,gq,ea)
goto bL
aB:Z=ef
bN:aa=e+Z
ab=bf+Z
gs=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(aa+24))=uint8(gs)
gt=int32(*_u8(a,uint32(ab+1)))
*_u8(a,uint32(aa+25))=uint8(gt)
gu=int32(*_u8(a,uint32(ab+2)))
*_u8(a,uint32(aa+26))=uint8(gu)
gv=int32(*_u8(a,uint32(ab+3)))
*_u8(a,uint32(aa+27))=uint8(gv)
ac=Z+4
if c&-4!=ac{Z=ac
goto bN
}
if ee==0{goto aE
}
eg=bf+ac
eh=ac
goto aC
aG:gM= *_i32(a,uint32(l1)+24)
gN= *_i32(a,uint32(gM))
iB= *_f32(a,uint32(gN)+4)
gO= *_i32(a,uint32(l1)+8)
gP= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[gP].(func(*base.Module,int32,int32))(m,gO,b+80)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
gR= *_i32(a,uint32(l1)+8)
gS= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[gS].(func(*base.Module,int32,int32))(m,gR+128,b+96)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(l1)+8)
gV= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[gV].(func(*base.Module,int32,int32))(m,gU+256,b+112)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX= *_i32(a,uint32(l1)+8)
gY= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[gY].(func(*base.Module,int32,int32))(m,gX+384,b+128)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
bk= *_i32(a,uint32(b)+84)
bl= *_i32(a,uint32(b)+80)
bm= *_i32(a,uint32(b)+88)
bn= *_i32(a,uint32(b)+92)
bo= *_i32(a,uint32(b)+96)
bp= *_i32(a,uint32(b)+100)
bq= *_i32(a,uint32(b)+104)
br= *_i32(a,uint32(b)+108)
bs= *_i32(a,uint32(b)+112)
bt= *_i32(a,uint32(b)+116)
bu= *_i32(a,uint32(b)+120)
bv= *_i32(a,uint32(b)+124)
bw= *_i32(a,uint32(b)+128)
bx= *_i32(a,uint32(b)+132)
by= *_i32(a,uint32(b)+136)
bz= *_i32(a,uint32(b)+140)
g0=base.I32_div_s(base.I32_trunc_sat_f32_s(iB)*9,int32(100))
es=bk+bl+bm+bn+bo+bp+bq+br+bs+bt+bu+bv+bw+bx+by+bz
if uint32((bk*bk+bl*bl+bm*bm+bn*bn+bo*bo+bp*bp+bq*bq+br*br+bs*bs+bt*bt+bu*bu+bv*bv+bw*bw+bx*bx+by*by+bz*bz)*(g0+8))<uint32(es*es){goto bO
}
e7=0
*_i64(a,uint32(b)+72)=e7
*_i64(a,uint32(b)+64)=e7
af=b- -64
ex= *_i32(a,uint32(l1)+36)
g9= *_i32(a,uint32(af))
*_i32(a,uint32(ex))=g9
ha= *_i32(a,uint32(l1)+24)
hb= *_i32(a,uint32(ha)+48)
ey=ex+hb
hc= *_i32(a,uint32(af)+4)
*_i32(a,uint32(ey))=hc
hd= *_i32(a,uint32(l1)+24)
he= *_i32(a,uint32(hd)+48)
ez=ey+he
hf= *_i32(a,uint32(af)+8)
*_i32(a,uint32(ez))=hf
hg= *_i32(a,uint32(l1)+24)
hh= *_i32(a,uint32(hg)+48)
hi= *_i32(a,uint32(af)+12)
*_i32(a,uint32(ez+hh))=hi
eA= *_i32(a,uint32(l1)+28)
hj=int32(*_u8(a,uint32(eA)))
hk=hj&252
*_u8(a,uint32(eA))=uint8(hk)
bA=2
goto l
a:return 0
bO:ae=0
et= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(et))=ae
g1= *_i32(a,uint32(l1)+24)
g2= *_i32(a,uint32(g1)+48)
eu=et+g2
*_i32(a,uint32(eu))=ae
g3= *_i32(a,uint32(l1)+24)
g4= *_i32(a,uint32(g3)+48)
ev=eu+g4
*_i32(a,uint32(ev))=ae
g5= *_i32(a,uint32(l1)+24)
g6= *_i32(a,uint32(g5)+48)
*_i32(a,uint32(ev+g6))=ae
ew= *_i32(a,uint32(l1)+28)
g7=int32(*_u8(a,uint32(ew)))
g8=g7&252|1
*_u8(a,uint32(ew))=uint8(g8)
bA=2
goto l
aH:hn= *_i32(a,uint32(l1)+308)
eB=hn
goto aI
aJ:hp= *_i32(a,uint32(l1)+320)
eC=hp
goto aK
aL:hw= *_i32(a,uint32(b)+84)
eF=base.I32_div_s(hw*510,eE)
ag=eF|eF>>31
goto aM
aN:hB= *_i32(a,uint32(b)+84)
hC=base.I32_div_s(hB*510,eG)
ah=hC
goto aO
aP:eL=ah
goto aQ
aR:hO= *_i32(a,uint32(l1)+312)
eM=hO
goto aS
aT:hQ= *_i32(a,uint32(l1)+324)
eN=hQ
goto aU
aV:hX= *_i32(a,uint32(b)+84)
hY=base.I32_div_s(hX*510,eP)
aj=hY
goto aW
aX:h3= *_i32(a,uint32(b)+84)
h4=base.I32_div_s(h3*510,eR)
ak=h4
goto aY
aZ:bB=aj
goto a0
a1:eW=bC
goto a2
a3:al=eW
goto a4
a5:eY=0
*_i32(a,uint32(l1))=eY
ig= *_i32(a,uint32(k)+uint32(_consts[74]))
*_i32(a,uint32(l1)+40)=ig
iA= *_i64(a,uint32(k)+uint32(_consts[75]))
*_i64(a,uint32(l1)+320)=iA
eZ= *_i32(a,uint32(l1)+4)
bF=1
am=eZ+bF
*_i32(a,uint32(l1)+4)=am
ih= *_i32(a,uint32(k)+uint32(_consts[76]))
ii= *_i32(a,uint32(k)+48)
e0=2
*_i32(a,uint32(l1)+36)=ih+am*ii<<(uint(e0)%32)
ij= *_i32(a,uint32(k)+uint32(_consts[77]))
*_i32(a,uint32(l1)+28)=ij+am*bE<<(uint(e0)%32)
ik= *_i32(a,uint32(k)+52)
*_i32(a,uint32(l1)+32)=k+(ik-bF)&am<<5+88
il= *_i32(a,uint32(l1)+316)
if eY<=eZ{goto bP
}
an=127
bQ: *_u8(a,uint32(il-bF))=uint8(an)
im= *_i32(a,uint32(l1)+312)
e1=1
*_u8(a,uint32(im-e1))=uint8(an)
in= *_i32(a,uint32(l1)+308)
*_u8(a,uint32(in-e1))=uint8(an)
e2= *_i32(a,uint32(l1)+308)
au= -9114861777597660799
*_i64(a,uint32(e2)+8)=au
*_i64(a,uint32(e2))=au
io= *_i32(a,uint32(l1)+312)
*_i64(a,uint32(io))=au
ip= *_i32(a,uint32(l1)+316)
*_i64(a,uint32(ip))=au
e3=0
*_i32(a,uint32(l1)+160)=e3
iq= *_i32(a,uint32(l1)+304)
if iq==e3{goto m
}
*_i32(a,uint32(l1)+300)=0
goto m
bP:an= -127
goto bQ
}
func Fn30124(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var V,aX,aY,aZ,a0,W,C,D,E,a1,a2,X,Y,a3,a4,Z int32
var a5,F,c,a6,a7,aa,a8,a9,b,e,G,ab,ac,ad,f,ae int32
var af,ag,ah,ai,d,k,aj,H,ak,al,I,l,J,g,am,w int32
var n,an,ao,ap,aq,K,o,ar,L,N,O,p,h,as,x,at int32
var q,au,av,aw,ax,P,ay,Q,az,aA,R,r,i,aB,y,s int32
var aC,t,aD,aE,aF,aG,aH,aI,S,u,j,aJ,z,v,aK,aL int32
var aM,aN,aO,aP,A,aQ,aR,aS,aT,aU,aV,T,U,ba,B,aW int32
if l10!=0{goto e
}
if l6<l7{goto f
}
g:return
e:V=l7-l6
if l6==0{goto h
}
C=l6
D=V
E=l12
i:if l8==0{goto j
}
X=2
Y=C<<(uint(X)%32)
a3= *_i32(a,uint32(l5<<(uint(X)%32))+uint32(_consts[78]))
m.T0[a3].(func(*base.Module,int32,int32,int32,int32))(m,l3+Y,Y+l2,D,E)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
return
h:if l8==0{goto k
}
aZ= *(*int32)(unsafe.Add(a,_consts[79]))
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32))(m,l3,l2,1,l12)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
l:W=1
C=W
D=V-W
E=l12+4
goto i
k:aX= *(*int32)(unsafe.Add(a,_consts[78]))
m.T0[aX].(func(*base.Module,int32,int32,int32,int32))(m,l3,0,1,l12)
a=m.M
aY=m.ExcPending
if aY==0{goto l
}
b:return
j:a1= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[a1].(func(*base.Module,int32,int32,int32,int32))(m,l3+C<<2,0,D,E)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
return
f:Z=2
a5= *_i32(a,uint32(l5<<(uint(Z)%32))+uint32(_consts[81]))
F=1
c=l6
m:if l8==0{goto n
}
if c==0{goto o
}
aa=c<<2
a8=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,l3+aa-4,l2+aa)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
b=a8
p:if base.B2i32(l5==0)|base.B2i32(l9==F)!=0{e=b
goto a
}
if l8==l1-F{e=b
goto a
}
if c==0{e=b
goto a
}
if c!=l0-F{goto q
}
e=b
a:G= *_i32(a,uint32(l3+c<<2))
ab= -16711936
ac=16711935
aU=G
aV=e
T=(G|16711680-e&ab)&ab|(G|65280-e&ac)&ac
r:if 16777215<uint32(aU){B=T
goto c
}
*_i32(a,uint32(l3+c<<2))=aV&16777215
U=T& -16777216
if l8==0{B=U
goto c
}
if c!=0{B=U
goto c
}
ba= *_i32(a,uint32(l3))
*_i32(a,uint32(l2+l0<<(uint(Z)%32)))=ba
B=U
c: *_i32(a,uint32(l12+(c-l6)<<2))=B
aW=c+1
if aW!=l7{c=aW
goto m
}
goto g
q:ad=l3+c<<2
f= *_i32(a,uint32(ad))
ae=int32(*_u8(a,uint32(l4+c)))
if uint32(ae)<3{goto s
}
d=l9
t:k=int32(uint32(d)>>1)
if ae<=d{d=k
goto t
}
aj=24
H=int32(uint32(f)>>(uint(aj)%32))
ak=int32(uint32(b)>>(uint(aj)%32))
al=H-ak
if 254<=uint32(H-1){goto u
}
I=255
l=al&I
J=0-d
g=l&J
am=g+k
w=d+g
n=ak^I
if l-g<w+(base.B2i32(uint32(H^I)<uint32(n))-l){goto v
}
if n<w{goto w
}
ap=w
x:if uint32(l)<=uint32(n){goto y
}
aq=w
z:K=aq
o=J
d:ar=8
L=int32(uint32(f)>>(uint(ar)%32))
N=int32(uint32(b)>>(uint(ar)%32))
O=255
p=(L-N)&O
h=o&p
as=h+k
x=d+h
at= -1
q=(N^at)&O
if p-h<x+(base.B2i32(uint32((L^at)&O)<uint32(q))-p){goto A
}
if q<x{goto B
}
aw=x
C:if uint32(p)<=uint32(q){goto D
}
ax=x
E:P=ax
F:ay=P+N
if l11!=0{goto G
}
Q=0
H:az=int32(uint32(f)>>16)-Q
aA=int32(uint32(b)>>16)
R=255
r=(az-aA)&R
i=r&o
aB=i+k
y=d+i
if l11!=0{goto I
}
s=R
J:aC=255
t=(s-aA)&aC
if r-i<y-r+base.B2i32(uint32((s-az)&aC)<uint32(t)){goto K
}
if t<y{goto L
}
aF=y
M:if uint32(r)<=uint32(t){goto N
}
aG=y
O:aH=aG
P:aI=f-Q
S=255
u=(aI-b)&S
j=u&o
aJ=j+k
z=d+j
v=(s-b)&S
if u-j<z-u+base.B2i32(uint32((s-aI)&S)<uint32(v)){goto Q
}
if v<z{goto R
}
aM=z
S:if uint32(u)<=uint32(v){goto T
}
aN=z
U:aO=aN
V:aP=b& -16711936
A=aO&255|(P<<8&65280|(aH<<16&16711680|K<<24))
aQ=b&16711935
W:aR= -16711936
aS=16711935
aT=(A&aR+aP)&aR|(A&aS+aQ)&aS
*_i32(a,uint32(ad))=aT
aU=aT
aV=b
T=A
goto r
n:if c!=0{a6= *_i32(a,uint32(l3+c<<2-4))
e=a6
goto a
}
e= -16777216
goto a
o:a7= *_i32(a,uint32(l2))
b=a7
goto p
s:af= -16711936
ag=b&af
ah=16711935
ai=b&ah
aP=ag
A=(f|16711680-ag)&af|(f|65280-ai)&ah
aQ=ai
goto W
u:K=al
o=0-d
goto d
v:if uint32(n)<uint32(g){goto X
}
an=am
Y:if uint32(l)<=uint32(n){goto Z
}
ao=an
aa:K=ao
o=J
goto d
X:an=g
goto Y
Z:ao=g
goto aa
w:ap=am
goto x
y:aq=ap
goto z
A:if uint32(q)<uint32(h){goto ab
}
au=as
ac:if uint32(p)<=uint32(q){goto ad
}
av=au
ae:P=av
goto F
ab:au=h
goto ac
ad:av=h
goto ae
B:aw=as
goto C
D:ax=aw
goto E
G:Q=ay-L
goto H
I:s=(ay^ -1)&R
goto J
K:if uint32(t)<uint32(i){goto af
}
aD=aB
ag:if uint32(r)<=uint32(t){goto ah
}
aE=aD
ai:aH=aE
goto P
af:aD=i
goto ag
ah:aE=i
goto ai
L:aF=aB
goto M
N:aG=aF
goto O
Q:if uint32(v)<uint32(j){goto aj
}
aK=aJ
ak:if uint32(u)<=uint32(v){goto al
}
aL=aK
am:aO=aL
goto V
aj:aK=j
goto ak
al:aL=j
goto am
R:aM=aJ
goto S
T:aN=aM
goto U
}
func Fn30622(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aO,o,aP,aQ,b,p,H,f,d,I,J,q,aR,aS,aT,aU int32
var aV,aW,aX,h,n,K,aY,aZ,L,N,a0,O,P,Q,a1,a2 int32
var R,u,a3,a4,S,T,v,U,a5,a6,V,w,a7,W,x,X int32
var a8,a9,Y,ba,bb,Z,aa,ab,ac,r,ad,ae,af,ag,ah,ai int32
var y,aj,z,ak,al,am,an,ao,ap,g,A,B,bc,c,e,C int32
var aq,s,bd,be,bf,bg,bh,bi,i,l,ar,as,at,au,av,D int32
var aw,E,ax,ay,az,aA,j,k,bj,bk,aB,t,aC,aD,F,aE int32
var aF,aG,aH,bl,bm,G,aI,bn,bo,aJ,aK,bp,bq,aL,aM,aN int32
aO=m.G0
o=aO-256
m.G0=o
aP= *_i32(a,uint32(l0)+324)
aQ= *_i32(a,uint32(l1)+80)
b=l2
p=0
H=9
c:f=p+aQ
d=p+o
I=int32(*_i16(a,uint32(b+16)))
J=int32(*_u16(a,uint32(b+32)))
if(I|J)&65535!=0{n=J
goto a
}
q=0
aR=int32(*_u16(a,uint32(b+48)))
if aR!=0{n=q
goto a
}
aS=int32(*_u16(a,uint32(b- -64)))
if aS!=0{n=q
goto a
}
aT=int32(*_u16(a,uint32(b+80)))
if aT!=0{n=q
goto a
}
aU=int32(*_u16(a,uint32(b+96)))
if aU!=0{n=q
goto a
}
aV=int32(*_u16(a,uint32(b+112)))
if aV!=0{n=q
goto a
}
aW= *_i32(a,uint32(f))
aX=int32(*_i16(a,uint32(b)))
h=aW*aX
*_i32(a,uint32(d))=h
*_i32(a,uint32(d+192))=h
*_i32(a,uint32(d+160))=h
*_i32(a,uint32(d+128))=h
*_i32(a,uint32(d+96))=h
*_i32(a,uint32(d- -64))=h
*_i32(a,uint32(d+32))=h
am=h
an=224
d: *_i32(a,uint32(o+(an+p)))=am
ao=1
ap=H-ao
if uint32(ao)<uint32(ap){b=b+2
p=p+4
H=ap
goto c
}
g=aP+128
A=l3
B=0
e:bc= *_i32(a,uint32(A))
c=bc+l4
e=B+o
C= *_i32(a,uint32(e+4))
aq= *_i32(a,uint32(e+8))
if C|aq!=0{l=aq
goto b
}
s=0
bd= *_i32(a,uint32(e+12))
if bd!=0{l=s
goto b
}
be= *_i32(a,uint32(e+16))
if be!=0{l=s
goto b
}
bf= *_i32(a,uint32(e+20))
if bf!=0{l=s
goto b
}
bg= *_i32(a,uint32(e+24))
if bg!=0{l=s
goto b
}
bh= *_i32(a,uint32(e+28))
if bh!=0{l=s
goto b
}
bi= *_i32(a,uint32(e))
i=int32(*_u8(a,uint32(g+int32(uint32(bi)>>5)&1023)))
*_u8(a,uint32(c)+6)=uint8(i)
*_u8(a,uint32(c)+5)=uint8(i)
*_u8(a,uint32(c)+4)=uint8(i)
*_u8(a,uint32(c)+3)=uint8(i)
*_u8(a,uint32(c)+2)=uint8(i)
*_u8(a,uint32(c)+1)=uint8(i)
*_u8(a,uint32(c))=uint8(i)
aL=i
aM=7
f: *_u8(a,uint32(c+aM))=uint8(aL)
aN=B+32
if aN!=256{A=A+4
B=aN
goto e
}
m.G0=o+256
return
a:K=224
aY= *_i32(a,uint32(f+K))
aZ=int32(*_i16(a,uint32(b+112)))
L=aY*aZ
N=32
a0= *_i32(a,uint32(f+N))
O=a0*I
P=L+O
Q=160
a1= *_i32(a,uint32(f+Q))
a2=int32(*_i16(a,uint32(b+80)))
R=a1*a2
u=96
a3= *_i32(a,uint32(f+u))
a4=int32(*_i16(a,uint32(b+48)))
S=a3*a4
T=R+S
v=P+T
U=192
a5= *_i32(a,uint32(f+U))
a6=int32(*_i16(a,uint32(b+u)))
V=a5*a6
w= -64
a7= *_i32(a,uint32(f-w))
W=a7*base.I32_extend16_s(n)
x=V+W
X=128
a8= *_i32(a,uint32(f+X))
a9=int32(*_i16(a,uint32(b-w)))
Y=a8*a9
ba= *_i32(a,uint32(f))
bb=int32(*_i16(a,uint32(b)))
Z=ba*bb
aa=Y+Z
ab=x+aa
*_i32(a,uint32(d))=v+ab
*_i32(a,uint32(d+K))=ab-v
ac=362
r=8
ad=(W-V)*ac>>(uint(r)%32)-x
ae=Z-Y
af=ad+ae
ag=R-S
ah=O-L
ai=(ah+ag)*473>>(uint(r)%32)
y=ag*-669>>(uint(r)%32)-v+ai
*_i32(a,uint32(d+U))=af-y
*_i32(a,uint32(d+N))=y+af
aj=ae-ad
z=(P-T)*ac>>(uint(r)%32)-y
*_i32(a,uint32(d+Q))=aj-z
*_i32(a,uint32(d-w))=z+aj
ak=z+(ah*277>>(uint(r)%32)-ai)
al=aa-x
*_i32(a,uint32(d+X))=ak+al
am=al-ak
an=u
goto d
b:ar= *_i32(a,uint32(e+28))
as=ar+C
at= *_i32(a,uint32(e+12))
au= *_i32(a,uint32(e+20))
av=at+au
D=as+av
aw= *_i32(a,uint32(e+24))
E=aw+l
ax= *_i32(a,uint32(e+16))
ay= *_i32(a,uint32(e))
az=ax+ay
aA=E+az
j=5
k=1023
bj=int32(*_u8(a,uint32(g+int32(uint32(D+aA)>>(uint(j)%32))&k)))
*_u8(a,uint32(c))=uint8(bj)
bk=int32(*_u8(a,uint32(g+int32(uint32(aA-D)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+7)=uint8(bk)
aB=au-at
t=8
aC=C-ar
aD=(aC+aB)*473>>(uint(t)%32)
F=aB*-669>>(uint(t)%32)-D+aD
aE=362
aF=(l-aw)*aE>>(uint(t)%32)-E
aG=ay-ax
aH=aF+aG
bl=int32(*_u8(a,uint32(g+int32(uint32(F+aH)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+1)=uint8(bl)
bm=int32(*_u8(a,uint32(g+int32(uint32(aH-F)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+6)=uint8(bm)
G=(as-av)*aE>>(uint(t)%32)-F
aI=aG-aF
bn=int32(*_u8(a,uint32(g+int32(uint32(G+aI)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+2)=uint8(bn)
bo=int32(*_u8(a,uint32(g+int32(uint32(aI-G)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+5)=uint8(bo)
aJ=G+(aC*277>>(uint(t)%32)-aD)
aK=az-E
bp=int32(*_u8(a,uint32(g+int32(uint32(aJ+aK)>>(uint(j)%32))&k)))
*_u8(a,uint32(c)+4)=uint8(bp)
bq=int32(*_u8(a,uint32(g+int32(uint32(aK-aJ)>>(uint(j)%32))&k)))
aL=bq
aM=3
goto f
}
func Fn30713(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aO,L,aP,aQ,aR,aS,N,aT,O,q,r,P,aU,s,Q int32
var t,R,aV,d,aW,j,c,S,T,aX,k,aY,aZ,U,V,W int32
var X,Y,a0,Z,u,v,a1,a2,aa,ab,ac,w,ad,a3,x,ae int32
var af,ag,e,l,ah,a4,ai,a5,aj,a6,a7,ak,al,y,a8,am int32
var z,f,g,a9,ba,bb,bc,bd,be,an,ao,n,ap,aq,h,bf int32
var ar,A,bg,as,bh,at,B,C,au,bi,av,aw,ax,bj,ay,D int32
var i,az,aA,bk,E,bl,F,aB,o,bm,bn,bo,bp,aC,G,aD int32
var p,aE,aF,bq,H,aG,I,aH,br,bs,bt,aI,aJ,J,bu,aK int32
var aL,K,bv,aM,bw,aN,bx int32
b= *_i32(a,uint32(l0)+364)
aO= *_i32(a,uint32(l0)+200)
if aO!=0{goto h
}
i:aT= *_i32(a,uint32(l0)+272)
if 0<aT{goto j
}
k:return 1
h:L= *_i32(a,uint32(b)+76)
if L!=0{goto l
}
aP= *_i32(a,uint32(b)+80)
Fn30714(m,l0,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=(aR+1)&7
aS= *_i32(a,uint32(l0)+200)
N=aS
m: *_i32(a,uint32(b)+76)=N-1
goto i
l:N=L
goto m
a:return 0
j:O=b+148
q=0
n:r=2
P=q<<(uint(r)%32)
aU= *_i32(a,uint32(l0+276+P))
s=aU<<(uint(r)%32)
Q= *_i32(a,uint32(l0+248+s))
t= *_i32(a,uint32(Q)+20)
R=b+84+t<<(uint(r)%32)
aV= *_i32(a,uint32(R))
d=s+(b+60)
aW= *_i32(a,uint32(d))
j=aV+aW
c= *_i32(a,uint32(l1+P))
S=int32(*_i16(a,uint32(c)))
T=s+(b+44)
aX= *_i32(a,uint32(T))
k=S-aX
if k==0{goto o
}
*_i32(a,uint32(T))=S
Fn30715(m,l0,j,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
U=0
if U<k{goto p
}
V=0-k
W=3
X=1
Y=8
q:Fn30715(m,l0,j+1,X)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(d))=Y
Z=j+W
u=V-1
if u==0{e=U
l=Z
goto c
}
v=1
Fn30715(m,l0,Z,v)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(R))
aa=a2+20
ab=int32(uint32(u)>>1)
if ab==0{e=v
l=aa
goto c
}
ac=v
w=aa
ad=ab
r:Fn30715(m,l0,w,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
x=1
ae=w+x
af=ac<<(uint(x)%32)
ag=int32(uint32(ad)>>(uint(x)%32))
if ag!=0{ac=af
w=ae
ad=ag
goto r
}
e=af
l=ae
c:ah=0
Fn30715(m,l0,l,ah)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ai=1
a5=int32(*_u8(a,uint32(t+(l0+120))))
if ai<<(uint(a5)%32)>>(uint(ai)%32)<=e{goto s
}
ak=ah
t: *_i32(a,uint32(d))=ak
u:al=e>>1
if al==0{goto d
}
y=al
v:Fn30715(m,l0,l+14,base.B2i32(y&u!=0))
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
am=y>>1
if am!=0{y=am
goto v
}
d:z= *_i32(a,uint32(Q)+24)
f=25723060
g=66
w:a9= *_i32(a,uint32(f+8))
ba=int32(*_u16(a,uint32(c+a9<<1)))
if ba!=0{goto x
}
bb= *_i32(a,uint32(f+4))
bc=int32(*_u16(a,uint32(c+bb<<1)))
if bc!=0{goto y
}
bd= *_i32(a,uint32(f))
be=int32(*_u16(a,uint32(c+bd<<1)))
if be!=0{goto z
}
an=3
ao=g-an
if an<ao{f=f-12
g=ao
goto w
}
K=1
e:bv= *_i32(a,uint32(O+z<<2))
aM=3
Fn30715(m,l0,bv+K*aM-aM,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
A:aN=q+1
bx= *_i32(a,uint32(l0)+272)
if aN<bx{q=aN
goto n
}
goto k
o:Fn30715(m,l0,j,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(d))=0
goto d
p:V=k
W=2
X=0
Y=4
goto q
s:aj=1
a6=int32(*_u8(a,uint32(t+(l0+136))))
if e<=aj<<(uint(a6)%32)>>(uint(aj)%32){goto u
}
a7= *_i32(a,uint32(d))
ak=a7+8
goto t
b:ap=1
if n<=0{K=ap
goto e
}
aq=O+z<<2
h=ap
B:bf= *_i32(a,uint32(aq))
ar=3
A=bf+h*ar-ar
Fn30715(m,l0,A,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
as=h<<2
bh= *_i32(a,uint32(as)+uint32(_consts[82]))
at=int32(*_u16(a,uint32(c+bh<<1)))
if at!=0{goto C
}
B=A
C=as+25722820
au=h
D:Fn30715(m,l0,B+1,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
av=1
aw=au+av
ax=B+3
bj= *_i32(a,uint32(C))
ay=int32(*_u16(a,uint32(c+bj<<(uint(av)%32))))
if ay==0{B=ax
C=C+4
au=aw
goto D
}
D=ax
i=aw
az=ay
E:aA=1
Fn30715(m,l0,D+aA,aA)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
E=base.I32_extend16_s(az)
Fn30715(m,l0,b+212,base.B2i32(E<=0))
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
F=D+2
aB=E>>31
o=aB^ -1+(E^aB)
if o==0{goto f
}
Fn30715(m,l0,F,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if o==1{goto f
}
Fn30715(m,l0,F,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(aq))
bp=int32(*_u8(a,uint32(z+(l0+152))))
if bp<i{goto F
}
aC=189
G:G=bo+aC
aD=o>>2
if aD!=0{goto H
}
Fn30715(m,l0,G,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aI=1
aJ=G+14
I:J=aI
J:Fn30715(m,l0,aJ,base.B2i32(J&o!=0))
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aK=J>>1
if aK!=0{J=aK
goto J
}
g:aL=i+1
if i<n{h=aL
goto B
}
if 62<i{goto A
}
K=aL
goto e
z:n=g-5
goto b
x:n=g-3
goto b
y:n=g-4
goto b
C:D=A
i=h
az=at
goto E
f:Fn30715(m,l0,F,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto g
F:aC=217
goto G
H:p=G
aE=2
aF=aD
K:Fn30715(m,l0,p,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
H=1
aG=p+H
I=aE<<(uint(H)%32)
aH=aF>>(uint(H)%32)
if aH!=0{p=aG
aE=I
aF=aH
goto K
}
Fn30715(m,l0,aG,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if I==0{goto g
}
aI=I>>1
aJ=p+15
goto I
}
func Fn30715(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var au,av,aw,b,ax,p,l,n,c,x,y,ay,q,az,aA,aB int32
var aC,z,A,B,r,s,t,C,o,D,aD,d,E,F,aE,aF int32
var G,aG,aH,aI,H,aJ,aK,aL,I,aM,J,e,K,u,aN,aO int32
var L,aP,aQ,aR,N,aS,aT,aU,f,O,P,aV,aW,Q,aX,aY int32
var aZ,R,a0,a1,a2,a3,a4,v,a5,a6,g,S,T,a7,a8,U int32
var a9,ba,bb,V,bc,bd,be,W,bf,X,h,Y,Z,bg,aa,bh int32
var bi,bj,ab,bk,bl,bm,bn,i,ac,ad,bo,bp,ae,bq,br,bs int32
var af,bt,bu,bv,ag,j,ah,ai,bw,bx,aj,by,bz,bA,ak,bB int32
var bC,k,al,am,bD,bE,an,bF,bG,bH,ao,bI,bJ,bK,ap,bL int32
var aq,bM,ar,bN,as,w,at,bO int32
au=m.G0
av=m.G4
if au-av<65536{goto p
}
aw=m.G0
m.G0=aw-32
b= *_i32(a,uint32(l0)+364)
ax= *_i32(a,uint32(b)+24)
p=int32(*_u8(a,uint32(l1)))
l= *_i32(a,uint32(p&127<<2)+uint32(_consts[83]))
n=l>>16
c=ax-n
*_i32(a,uint32(b)+24)=c
if int32(uint32(p)>>7)!=l2{goto q
}
if 32767<c{goto r
}
x=int32(uint32(l)>>8)
if n<=c{q=x
goto e
}
y=x
s: *_i32(a,uint32(b)+24)=n
ay= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ay+c
q=y
e:az=p&128^q
*_u8(a,uint32(l1))=uint8(az)
aA= *_i32(a,uint32(b)+36)
aB= *_i32(a,uint32(b)+20)
aC= *_i32(a,uint32(b)+24)
z=aA
A=aC
B=aB
t:r=1
s=z-r
*_i32(a,uint32(b)+36)=s
t=B<<(uint(r)%32)
*_i32(a,uint32(b)+20)=t
C=A<<(uint(r)%32)
*_i32(a,uint32(b)+24)=C
if s==0{goto u
}
as=s
w=C
at=t
v:if w<32768{z=as
A=w
B=at
goto t
}
r:bO=m.G0
m.G0=bO+32
return
p:base.Wasm_trap_unreachable()
for{}
q:if n<=c{y=l
goto s
}
q=l
goto e
u:o=t>>19
if 256<=o{goto w
}
if o==255{goto x
}
v= *_i32(a,uint32(b)+40)
if v==0{goto y
}
if v<0{goto b
}
a6= *_i32(a,uint32(b)+32)
if a6!=0{goto f
}
X=v
z:h= *_i32(a,uint32(l0)+24)
Y= *_i32(a,uint32(h))
Z=1
*_i32(a,uint32(h))=Y+Z
*_u8(a,uint32(Y))=uint8(X)
bg= *_i32(a,uint32(h)+4)
aa=bg-Z
*_i32(a,uint32(h)+4)=aa
if aa!=0{goto b
}
bh= *_i32(a,uint32(h)+12)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto b
}
ab= *_i32(a,uint32(l0))
*_i32(a,uint32(ab)+20)=24
bk= *_i32(a,uint32(ab))
m.T0[bk].(func(*base.Module,int32))(m,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
b:bm= *_i32(a,uint32(b)+28)
if bm!=0{goto A
}
B: *_i32(a,uint32(b)+40)=o&255
g:bL= *_i32(a,uint32(b)+20)
aq=bL&524287
*_i32(a,uint32(b)+20)=aq
bM= *_i32(a,uint32(b)+36)
ar=bM+8
*_i32(a,uint32(b)+36)=ar
bN= *_i32(a,uint32(b)+24)
as=ar
w=bN
at=aq
goto v
w:D= *_i32(a,uint32(b)+40)
if D<0{goto c
}
aD= *_i32(a,uint32(b)+32)
if aD!=0{goto h
}
J=D
C:e= *_i32(a,uint32(l0)+24)
K= *_i32(a,uint32(e))
u=1
*_i32(a,uint32(e))=K+u
aN=J+u
*_u8(a,uint32(K))=uint8(aN)
aO= *_i32(a,uint32(e)+4)
L=aO-u
*_i32(a,uint32(e)+4)=L
if L!=0{goto i
}
aP= *_i32(a,uint32(e)+12)
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto i
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+20)=24
aS= *_i32(a,uint32(N))
m.T0[aS].(func(*base.Module,int32))(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
i:aU= *_i32(a,uint32(b)+40)
if aU!=254{goto c
}
f= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(f))
P=1
*_i32(a,uint32(f))=O+P
aV=0
*_u8(a,uint32(O))=uint8(aV)
aW= *_i32(a,uint32(f)+4)
Q=aW-P
*_i32(a,uint32(f)+4)=Q
if Q!=0{goto c
}
aX= *_i32(a,uint32(f)+12)
aY=m.T0[aX].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto c
}
R= *_i32(a,uint32(l0))
*_i32(a,uint32(R)+20)=24
a0= *_i32(a,uint32(R))
m.T0[a0].(func(*base.Module,int32))(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
c: *_i32(a,uint32(b)+40)=o&255
a2= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=0
a3= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=a2+a3
goto g
h:d= *_i32(a,uint32(l0)+24)
E= *_i32(a,uint32(d))
F=1
*_i32(a,uint32(d))=E+F
aE=0
*_u8(a,uint32(E))=uint8(aE)
aF= *_i32(a,uint32(d)+4)
G=aF-F
*_i32(a,uint32(d)+4)=G
if G!=0{goto j
}
aG= *_i32(a,uint32(d)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto j
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=24
aJ= *_i32(a,uint32(H))
m.T0[aJ].(func(*base.Module,int32))(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j:aL= *_i32(a,uint32(b)+32)
I=aL-1
*_i32(a,uint32(b)+32)=I
if I!=0{goto h
}
aM= *_i32(a,uint32(b)+40)
J=aM
goto C
a:return
x:a4= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=a4+1
goto g
y:a5= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=a5+1
goto b
f:g= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(g))
T=1
*_i32(a,uint32(g))=S+T
a7=0
*_u8(a,uint32(S))=uint8(a7)
a8= *_i32(a,uint32(g)+4)
U=a8-T
*_i32(a,uint32(g)+4)=U
if U!=0{goto k
}
a9= *_i32(a,uint32(g)+12)
ba=m.T0[a9].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{goto k
}
V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+20)=24
bc= *_i32(a,uint32(V))
m.T0[bc].(func(*base.Module,int32))(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
k:be= *_i32(a,uint32(b)+32)
W=be-1
*_i32(a,uint32(b)+32)=W
if W!=0{goto f
}
bf= *_i32(a,uint32(b)+40)
X=bf
goto z
A:bn= *_i32(a,uint32(b)+32)
if bn!=0{goto l
}
d:j= *_i32(a,uint32(l0)+24)
ah= *_i32(a,uint32(j))
ai=1
*_i32(a,uint32(j))=ah+ai
bw=255
*_u8(a,uint32(ah))=uint8(bw)
bx= *_i32(a,uint32(j)+4)
aj=bx-ai
*_i32(a,uint32(j)+4)=aj
if aj!=0{goto m
}
by= *_i32(a,uint32(j)+12)
bz=m.T0[by].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto m
}
ak= *_i32(a,uint32(l0))
*_i32(a,uint32(ak)+20)=24
bB= *_i32(a,uint32(ak))
m.T0[bB].(func(*base.Module,int32))(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
m:k= *_i32(a,uint32(l0)+24)
al= *_i32(a,uint32(k))
am=1
*_i32(a,uint32(k))=al+am
bD=0
*_u8(a,uint32(al))=uint8(bD)
bE= *_i32(a,uint32(k)+4)
an=bE-am
*_i32(a,uint32(k)+4)=an
if an!=0{goto n
}
bF= *_i32(a,uint32(k)+12)
bG=m.T0[bF].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto n
}
ao= *_i32(a,uint32(l0))
*_i32(a,uint32(ao)+20)=24
bI= *_i32(a,uint32(ao))
m.T0[bI].(func(*base.Module,int32))(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
n:bK= *_i32(a,uint32(b)+28)
ap=bK-1
*_i32(a,uint32(b)+28)=ap
if ap!=0{goto d
}
goto B
l:i= *_i32(a,uint32(l0)+24)
ac= *_i32(a,uint32(i))
ad=1
*_i32(a,uint32(i))=ac+ad
bo=0
*_u8(a,uint32(ac))=uint8(bo)
bp= *_i32(a,uint32(i)+4)
ae=bp-ad
*_i32(a,uint32(i)+4)=ae
if ae!=0{goto o
}
bq= *_i32(a,uint32(i)+12)
br=m.T0[bq].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto o
}
af= *_i32(a,uint32(l0))
*_i32(a,uint32(af)+20)=24
bt= *_i32(a,uint32(af))
m.T0[bt].(func(*base.Module,int32))(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
o:bv= *_i32(a,uint32(b)+32)
ag=bv-1
*_i32(a,uint32(b)+32)=ag
if ag!=0{goto l
}
goto d
goto d
}
func Fn30716(m*base.Module,l0 int32){a:=m.M
var ah,ai,aj,g,b,ak,n,al,y,am,z,an,A,B,ao,ap int32
var aq,ar,as,at,au,av,aw,C,o,ax,p,q,r,ay,D,E int32
var az,F,aA,aB,aC,aD,aE,h,s,i,G,aF,aG,H,I,J int32
var t,K,u,j,k,aH,L,N,O,P,aI,aJ,aK,aL,aM,aN int32
var Q,R,e,S,aO,aP,aQ,aR,T,aS,aT,aU,f,l,U,V int32
var aV,aW,aX,v,W,aY,aZ,a0,X,Y,a1,a2,Z,a3,c,aa int32
var w,a4,a5,x,ab,a6,a7,a8,ac,ad,a9,ba,ae,bb,af,ag int32
var bc,bd,be int32
var d int64
ah=m.G0
ai=m.G4
if ah-ai<65536{goto h
}
aj=m.G0
m.G0=aj-32
g= *_i32(a,uint32(l0)+400)
b= *_i32(a,uint32(l0)+444)
ak= *_i32(a,uint32(l0)+220)
if ak!=0{goto i
}
if g!=0{goto d
}
aP= *_i32(a,uint32(l0)+404)
if aP!=63{goto d
}
aQ= *_i32(a,uint32(l0)+408)
if aQ!=0{goto d
}
aR= *_i32(a,uint32(l0)+412)
if aR==0{goto j
}
d:T= *_i32(a,uint32(l0))
*_i32(a,uint32(T)+20)=122
aS= *_i32(a,uint32(T)+4)
m.T0[aS].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
j: *_i32(a,uint32(b)+4)=19623
aU= *_i32(a,uint32(l0)+328)
f=aU
c:if 0<f{goto k
}
l: *_i64(a,uint32(b)+24)= -68719476736
*_i64(a,uint32(b)+16)=0
bd= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(b)+64)=bd
be=m.G0
m.G0=be+32
return
h:base.Wasm_trap_unreachable()
for{}
i:n= *_i32(a,uint32(l0)+404)
if g==0{goto m
}
if n<g{goto b
}
if 63<n{goto b
}
al= *_i32(a,uint32(l0)+328)
if al!=1{goto b
}
n:y= *_i32(a,uint32(l0)+408)
if y==0{goto o
}
z=y-1
an= *_i32(a,uint32(l0)+412)
if z!=an{goto b
}
A=z
p:if A<14{goto q
}
b:B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+24)=g
*_i32(a,uint32(B)+20)=16
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(ao)+28)=ap
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(aq)+32)=ar
as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(as)+36)=at
au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au))
m.T0[av].(func(*base.Module,int32))(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
q:C= *_i32(a,uint32(l0)+328)
if 0<C{goto r
}
e=C
s:S= *_i32(a,uint32(l0)+400)
aO= *_i32(a,uint32(l0)+408)
if aO==0{goto t
}
if S==0{goto u
}
*_i32(a,uint32(b)+4)=19622
f=e
goto c
m:if n==0{goto n
}
goto b
o:am= *_i32(a,uint32(l0)+412)
A=am
goto p
a:return
r:o=0
v:ax= *_i32(a,uint32(l0+332+o<<2))
p= *_i32(a,uint32(ax)+4)
q=p<<8
r= *_i32(a,uint32(l0)+160)
ay= *_i32(a,uint32(l0)+36)
D=0
E= *_i32(a,uint32(l0)+400)
if E==D{h=D
goto e
}
az= *_i32(a,uint32(q+r))
if 0<=az{h=E
goto e
}
F= *_i32(a,uint32(l0))
*_i32(a,uint32(F)+24)=p
*_i32(a,uint32(F)+20)=115
aA= *_i32(a,uint32(l0))
*_i32(a,uint32(aA)+28)=0
aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB)+4)
m.T0[aC].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+400)
h=aE
e:if 0<h{goto w
}
s=h
x:i=r+(q+s<<2)
G=s-1
y:aF= *_i32(a,uint32(l0)+144)
if 2<=aF{goto z
}
H=0
A: *_i32(a,uint32(i+ay<<8))=H
I=G+1
J=9
t= *_i32(a,uint32(l0)+404)
if t<=J{goto B
}
K=t
C:if I<K{i=i+4
G=I
goto y
}
u= *_i32(a,uint32(l0)+400)
if u<=t{goto D
}
E:Q=o+1
R= *_i32(a,uint32(l0)+328)
if Q<R{o=Q
goto v
}
e=R
goto s
w:s=1
goto x
z:aG= *_i32(a,uint32(i))
H=aG
goto A
B:K=J
goto C
D:j=r+(q+u<<2)
k=u
F:aH= *_i32(a,uint32(l0)+408)
L= *_i32(a,uint32(j))
N=0
if N<L{goto G
}
O=N
H:if aH!=O{goto I
}
J:aM= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(j))=aM
aN= *_i32(a,uint32(l0)+404)
if k<aN{j=j+4
k=k+1
goto F
}
goto E
G:O=L
goto H
I:P= *_i32(a,uint32(l0))
*_i32(a,uint32(P)+24)=p
*_i32(a,uint32(P)+20)=115
aI= *_i32(a,uint32(l0))
*_i32(a,uint32(aI)+28)=k
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto J
t:if S!=0{*_i32(a,uint32(b)+4)=19620
f=e
goto c
}
*_i32(a,uint32(b)+4)=19619
f=e
goto c
u: *_i32(a,uint32(b)+4)=19621
f=e
goto c
k:l=332
U=0
K:V= *_i32(a,uint32(l0+l))
aV= *_i32(a,uint32(l0)+220)
if aV!=0{goto L
}
M:v= *_i32(a,uint32(V)+20)
if 16<=uint32(v){goto N
}
O:X=b+68+v<<2
Y= *_i32(a,uint32(X))
if Y==0{goto P
}
c=Y
Q:d=0
*_i64(a,uint32(c)+56)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
aa=l+b
w=0
*_i32(a,uint32(aa-284))=w
*_i32(a,uint32(aa-300))=w
a4= *_i32(a,uint32(l0)+220)
if a4==w{goto f
}
a5= *_i32(a,uint32(l0)+400)
if a5==0{goto g
}
f:x= *_i32(a,uint32(V)+24)
if 16<=uint32(x){goto R
}
S:ac=b+132+x<<2
ad= *_i32(a,uint32(ac))
if ad==0{goto T
}
af=ad
U:base.MemoryFill(m,af,int32(0),int32(256))
g:ag=U+1
bc= *_i32(a,uint32(l0)+328)
if ag<bc{l=l+4
U=ag
goto K
}
goto l
L:aW= *_i32(a,uint32(l0)+400)
if aW!=0{goto f
}
aX= *_i32(a,uint32(l0)+408)
if aX!=0{goto g
}
goto M
N:W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+24)=v
*_i32(a,uint32(W)+20)=125
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY))
m.T0[aZ].(func(*base.Module,int32))(m,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto O
P:a1= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(a1))
Z=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,64)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(X))=Z
c=Z
goto Q
R:ab= *_i32(a,uint32(l0))
*_i32(a,uint32(ab)+24)=x
*_i32(a,uint32(ab)+20)=125
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(a6))
m.T0[a7].(func(*base.Module,int32))(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto S
T:a9= *_i32(a,uint32(l0)+4)
ba= *_i32(a,uint32(a9))
ae=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,256)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(ac))=ae
af=ae
goto U
}
func Fn30979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bk,bl,bm,b,c,bn,bo,D,bp,bq,br,i,Y,bs,bt,Z int32
var aa,ab,ac,ad,bu,bv,bw,ae,bx,af,by,ag,bz,bA,f,g int32
var bB,bC,j,ah,ai,bD,bE,aj,bF,ak,al,am,bG,bH,an,bI int32
var bJ,ao,ap,aq,ar,e,bK,bL,bM,bN,k,E,as,l,at,au int32
var s,av,aw,d,ax,bO,ay,az,bP,aA,bQ,aB,bR,aC,bS,aD int32
var bT,aE,bU,aF,bV,aG,aH,aI,n,aJ,bW,aK,bX,aL,bY,bZ int32
var b0,aM,aN,b1,aO,aP,b2,o,aQ,aR,aS,aT,p,q,F,t int32
var u,v,w,G,H,I,J,x,K,L,y,N,O,aU,P,Q int32
var R,S,aV,aW,b3,b4,h,aX,T,z,aY,U,b5,V,b6,b7 int32
var b8,b9,W,ca,X,cb,cc,cd,ce,cf,cg,r int32
var ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,aZ,a0,A,B,C int64
var a1,a2,a3,a4,cs,ct,a5,a6,a7,a8,cu,cv,cw,a9,cx,cy int64
var ba,bb,bc,bd,cz,cA,be,cB,cC,bf,bg,bh,bi,cD,cE,bj int64
var cF,cG int64
bk=m.G0
bl=m.G4
if bk-bl<65536{goto l
}
bm=m.G0
b=bm-1568
m.G0=b
c= *_i32(a,uint32(l0)+4)
bn=0
*_u8(a,uint32(b)+51)=uint8(bn)
bo= *_i32(a,uint32(c)+492)
D= *_i32(a,uint32(bo)+12)
bp= *_i32(a,uint32(c)+16)
if uint32(l2)<uint32(bp){goto f
}
bq= *_i32(a,uint32(c)+128)
br= *_i32(a,uint32(bq)+52)
if br!=0{goto f
}
r=6
b:m.G0=b+1568
return r
l:base.Wasm_trap_unreachable()
for{}
f:if l3&1024!=0{goto m
}
i=l3
n:if l1==0{goto o
}
bs= *_i32(a,uint32(l1)+20)
bt= *_i32(a,uint32(l1)+16)
Z=bs
aa=bt
p: *_i32(a,uint32(l0)+168)=Z
*_i32(a,uint32(l0)+164)=aa
ab=i&1
ac=0
*_u8(a,uint32(l0)+161)=uint8(base.B2i32(ab==ac))
ad=base.B2i32(i&3==ac)
*_u8(a,uint32(l0)+160)=uint8(ad)
bu= *_i32(a,uint32(c)+424)
bv= *_i32(a,uint32(c)+532)
bw= *_i32(a,uint32(D))
ae=m.T0[bw].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b+52,c,l1,l0,bu,bv,ad,int32(uint32(i)>>16)&15,19734)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if ae!=0{r=ae
goto b
}
ch= *_i64(a,uint32(c)+404)
*_i64(a,uint32(b)+1416)=ch
ci= *_i64(a,uint32(c)+412)
*_i64(a,uint32(b)+1424)=ci
af=i&1024
by=int32(uint32(af)>>10)
*_u8(a,uint32(b)+121)=uint8(by)
cj= *_i64(a,uint32(c)+544)
*_i64(a,uint32(b)+1548)=base.I64_rotl(cj,int64(32))
ag=Fn30973(m,b+52,l2,b+24,b+51)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ag==0{goto q
}
cf= *_i32(a,uint32(D)+4)
m.T0[cf].(func(*base.Module,int32))(m,b+52)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
r=ag
goto b
m:i=l3|3
goto n
o:Y=65536
Z=Y
aa=Y
goto p
a:return 0
q:ck= *_i64(a,uint32(b)+1432)
*_i64(a,uint32(b)+32)=ck
cl= *_i64(a,uint32(b)+1440)
*_i64(a,uint32(b)+40)=cl
bA=int32(*_u8(a,uint32(l0)+160))
f= *_i32(a,uint32(b)+1448)
g= *_i32(a,uint32(b)+1452)
bB= *_i32(a,uint32(D)+4)
m.T0[bB].(func(*base.Module,int32))(m,b+52)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if af!=0{goto r
}
*_i32(a,uint32(l0)+72)=1869968492
bE= *_i32(a,uint32(l0)+124)
aj=bE&1
*_i32(a,uint32(l0)+124)=aj|4
if l1==0{goto g
}
bF=int32(*_u16(a,uint32(l1)+14))
if 23<uint32(bF){goto g
}
*_i32(a,uint32(l0)+124)=aj|260
g:ak= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+40)=(ak+ak>>31+32768)& -65536>>16
al= *_i32(a,uint32(b)+92)
am=16
*_i32(a,uint32(l0)+56)=(al+al>>31+32768)& -65536>>(uint(am)%32)
bG= *_i32(a,uint32(l0)+156)
bH=0
*_u8(a,uint32(bG)+8)=uint8(bH)
an=i&am
if an!=0{goto s
}
ap= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l0)+52)=(ap+ap>>31+32768)& -65536>>16
aq= *_i32(a,uint32(b)+96)
ar=(aq+aq>>31+32768)& -65536>>16
t:e=l0+108
*_i32(a,uint32(l0)+60)=ar
bK= *_i32(a,uint32(b)+32)
if bK!=65536{goto d
}
bL= *_i32(a,uint32(b)+44)
if bL!=65536{goto d
}
bM= *_i32(a,uint32(b)+36)
if bM!=0{goto d
}
bN= *_i32(a,uint32(b)+40)
if bN==0{goto u
}
d:k=b+32
if e==0{goto c
}
if k==0{goto c
}
E= *_i32(a,uint32(e)+4)
if E==0{goto c
}
as=int32(*_u16(a,uint32(e)+2))
if as==0{goto c
}
co=int64(*_i32(a,uint32(k)+12))
cp=int64(*_i32(a,uint32(k)+8))
cq=int64(*_i32(a,uint32(k)+4))
cr=int64(*_i32(a,uint32(k)))
l=E
v:at=l+4
aZ=int64(*_i32(a,uint32(at)))
a0=co*aZ
A=63
B=32768
C=16
a1=int64(*_i32(a,uint32(l)))
a2=cp*a1
*_i32(a,uint32(at))=base.I32_wrap_i64(int64(uint64(a0+a0>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(a2+a2>>(uint(A)%64)+B)>>(uint(C)%64)))
a3=aZ*cq
a4=a1*cr
*_i32(a,uint32(l))=base.I32_wrap_i64(int64(uint64(a3+a3>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(a4+a4>>(uint(A)%64)+B)>>(uint(C)%64)))
au=l+8
if uint32(au)<uint32(E+as<<3){l=au
goto v
}
c:cs=int64(*_i32(a,uint32(b)+32))
ct=int64(*_i32(a,uint32(l0)+40))
a5=cs*ct
a6=63
a7=32768
a8=16
cu=int64(uint64(a5+a5>>(uint(a6)%64)+a7)>>(uint(a8)%64))
*_u32(a,uint32(l0)+40)=uint32(cu)
cv=int64(*_i32(a,uint32(b)+44))
cw=int64(*_i32(a,uint32(l0)+52))
a9=cv*cw
cx=int64(uint64(a9+a9>>(uint(a6)%64)+a7)>>(uint(a8)%64))
*_u32(a,uint32(l0)+52)=uint32(cx)
u:if g|f!=0{goto w
}
x:if ab!=0{goto y
}
z:aM= *_i32(a,uint32(l0)+168)
aN= *_i32(a,uint32(l0)+164)
if bA!=0{goto A
}
B:aO= *_i32(a,uint32(b)+68)
aP=int32(*_u16(a,uint32(aO)+2))
if aP==0{goto h
}
b2= *_i32(a,uint32(aO)+4)
o=b2
aQ=aP+1
C:cy=int64(*_i32(a,uint32(o)))
ba=cy*base.I64_extend_i32_s(aN)
bb=63
bc=32768
bd=16
cz=int64(uint64(ba+ba>>(uint(bb)%64)+bc)>>(uint(bd)%64))
*_u32(a,uint32(o))=uint32(cz)
aR=o+4
cA=int64(*_i32(a,uint32(aR)))
be=cA*base.I64_extend_i32_s(aM)
cB=int64(uint64(be+be>>(uint(bb)%64)+bc)>>(uint(bd)%64))
*_u32(a,uint32(aR))=uint32(cB)
aS=1
aT=aQ-aS
if uint32(aS)<uint32(aT){o=o+8
aQ=aT
goto C
}
h:cC=int64(*_i32(a,uint32(l0)+40))
bf=cC*base.I64_extend_i32_s(aN)
bg=63
bh=32768
bi=16
cD=int64(uint64(bf+bf>>(uint(bg)%64)+bh)>>(uint(bi)%64))
*_u32(a,uint32(l0)+40)=uint32(cD)
cE=int64(*_i32(a,uint32(l0)+52))
bj=cE*base.I64_extend_i32_s(aM)
cF=int64(uint64(bj+bj>>(uint(bg)%64)+bh)>>(uint(bi)%64))
*_u32(a,uint32(l0)+52)=uint32(cF)
D:p=b+8
q=0
if e==q{goto i
}
if p==0{goto i
}
F=int32(*_u16(a,uint32(e)+2))
if F==0{goto E
}
t= *_i32(a,uint32(e)+4)
u= *_i32(a,uint32(t)+4)
v= *_i32(a,uint32(t))
if F==1{goto F
}
w=t+8
G=u
H=v
I=u
J=v
G:x= *_i32(a,uint32(w+4))
if I<x{goto H
}
K=I
I:if x<G{goto J
}
L=G
K:y= *_i32(a,uint32(w))
if J<y{goto L
}
N=J
M:if y<H{goto N
}
O=H
O:aU=w+8
if uint32(aU)<uint32(t+F<<3){w=aU
G=L
H=O
I=K
J=N
goto G
}
P=L
Q=O
R=K
S=N
j: *_i32(a,uint32(p)+8)=S
*_i32(a,uint32(p))=Q
*_i32(a,uint32(p)+12)=R
*_i32(a,uint32(p)+4)=P
i:aV= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+36)=aV
aW= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+32)=aW
b3= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+24)=b3-aW
b4= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+28)=aV-b4
if an==0{goto k
}
h=l0+24
aX= *_i32(a,uint32(l0)+52)
T= *_i32(a,uint32(h)+4)
z= *_i32(a,uint32(h)+12)
if z<T{goto P
}
aY=z
Q:if z<0{goto R
}
U=T-z
S:if aX==0{goto T
}
V=aX
U: *_i32(a,uint32(h)+28)=V
b6=base.I32_div_s(V-U,int32(2))
*_i32(a,uint32(h)+24)=b6
b7= *_i32(a,uint32(h)+8)
b8= *_i32(a,uint32(h)+16)
b9=base.I32_div_s(b8,int32(-2))
*_i32(a,uint32(h)+20)=b7+b9
k:cG= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+136)=cG
W=0
ca= *_i32(a,uint32(c)+128)
X= *_i32(a,uint32(ca)+52)
if X==W{r=W
goto b
}
cb= *_i32(a,uint32(X)+4)
cc= *_i32(a,uint32(X))
cd= *_i32(a,uint32(cc)+4)
m.T0[cd].(func(*base.Module,int32,int32))(m,cb,b+24)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i64(a,uint32(l0)+136)=0
r=W
goto b
r:j= *_i32(a,uint32(l0)+156)
ah= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l0)+32)=(ah+ah>>31+32768)& -65536>>16
ai= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+40)=(ai+ai>>31+32768)& -65536>>16
cm= *_i64(a,uint32(b)+40)
bD=1
*_u8(a,uint32(j)+8)=uint8(bD)
*_i64(a,uint32(j)+20)=cm
cn= *_i64(a,uint32(b)+32)
*_i64(a,uint32(j)+12)=cn
*_i32(a,uint32(j)+32)=g
*_i32(a,uint32(j)+28)=f
goto k
s:bI= *_i32(a,uint32(c)+476)
bJ= *_i32(a,uint32(c)+468)
ao=(bI-bJ)>>16
*_i32(a,uint32(l0)+52)=ao
ar=ao
goto t
w:if e==0{goto e
}
s=int32(*_u16(a,uint32(e)+2))
if s==0{goto e
}
av=s&3
aw= *_i32(a,uint32(e)+4)
if 4<=uint32(s){goto V
}
aI=aw
W:n=aI
aJ=0
X:bW= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bW+f
aK=n+4
bX= *_i32(a,uint32(aK))
*_i32(a,uint32(aK))=bX+g
aL=aJ+1
if aL&65535!=av{n=n+8
aJ=aL
goto X
}
e:bY= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bY+f
bZ= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=bZ+g
goto x
V:d=aw
ax=0
Y:bO= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bO+f
ay=4
az=d+ay
bP= *_i32(a,uint32(az))
*_i32(a,uint32(az))=bP+g
aA=d+8
bQ= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=bQ+f
aB=d+12
bR= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=bR+g
aC=d+16
bS= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=bS+f
aD=d+20
bT= *_i32(a,uint32(aD))
*_i32(a,uint32(aD))=bT+g
aE=d+24
bU= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=bU+f
aF=d+28
bV= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=bV+g
aG=d+32
aH=ax+ay
if aH&65535!=s&65532{d=aG
ax=aH
goto Y
}
if av==0{goto e
}
aI=aG
goto W
y:b0=int32(*_u8(a,uint32(b)+51))
if b0==0{goto D
}
goto z
A:b1= *_i32(a,uint32(b)+124)
if b1!=0{goto h
}
goto B
E:P=q
Q=q
R=q
S=q
goto j
F:P=u
Q=v
R=u
S=v
goto j
H:K=x
goto I
J:L=x
goto K
L:N=y
goto M
N:O=y
goto O
P:aY=T
goto Q
R:U=aY
goto S
T:b5=base.I32_div_s(U*12,int32(10))
V=b5
goto U
}
func Fn31384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bC,t,ag,bD,ah,ai,aj,k,bE,n,ak,bF,I,bG,J,bH int32
var bI,al,am,d,bJ,an,e,bK,ao,ap,aq,ar,as,at,au,av int32
var aw,K,ax,bL,u,bM,v,bN,ay,bO,az,aA,o,aB,L,bP int32
var bQ,aC,aD,f,aE,bR,bS,p,bT,w,bU,bV,aF,h,bW,x int32
var N,bX,O,aG,aH,P,Q,bY,R,aI,aJ,aK,y,S,bZ,T int32
var U,b,aL,b0,V,b1,aM,aN,b2,aO,b3,l,aP,b4,aQ,aR int32
var b5,aS,aT,aU,b6,c,b7,aV,aW,b8,aX,b9,aY,i,ca,aZ int32
var cb,cc,q,a0,cd,a1,a2,a3,ce,a4,cf,a5,W,z,a6,a7 int32
var A,X,Y,a8,a9,g,B,Z,ba,bb,j,bc,bd,cg,be,C int32
var bf,bg,bh,bi,bj,aa,ab,ch,bk,D,ac,ad,ae,ci,cj,bl int32
var bm,bn,ck,cl,bo,bp,cm,r,cn,co,af,bq,br,bs,cp,cq int32
var cr,bt,s int32
var bu,E,cs,bv,F,ct,bw,cu,bx,by,G,bz,bA,cv,H,bB int64
bC=m.G0
t=bC-16
m.G0=t
ag=Fn31374(m,l0,l3)
a=m.M
bD=m.ExcPending
if bD!=0{goto g
}
if ag!=0{s=ag
goto b
}
ah=0
ai=l0+l3*1348
aj=ai+52
k= *_i32(a,uint32(ai)+60)
if k!=0{goto k
}
n=ah
l:if l1!=0{goto m
}
I=ah
n:bG= *_i32(a,uint32(l0)+2756)
J= *_i32(a,uint32(bG)+44)
bH=base.I32_div_s(J,int32(256))
if uint32(k)<uint32(n){goto o
}
p:aD=l0+l3*1348
f=aD+52
aE= *_i32(a,uint32(l0)+2756)
bR= *_i32(a,uint32(aE))
bS= *_i32(a,uint32(bR)+8)
p= *_i32(a,uint32(aD)+60)
if p!=0{goto q
}
w=0
r:bU= *_i32(a,uint32(bS<<2)+uint32(_consts[84]))
bV= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=0
if l3!=0{goto s
}
aF=4
t:h= *_i32(a,uint32(l0+aF))
if l3!=0{goto u
}
x=0
N= *_i32(a,uint32(l0)+12)
bu=base.I64_extend_i32_s(N)
bX=base.B2i32(N<x)
if N<x{goto v
}
E=bu
w:if E==0{goto x
}
cs=base.I64_div_u_s(base.I64_extend_i32_s(int32(64))<<16+int64(uint64(E)>>1),E)
O=base.I32_wrap_i64(cs)
y:if 0^bX!=0{goto z
}
aG=O
A:aH=x
P=aG
B:Q=0
bv=base.I64_extend_i32_s(h)
bY=base.B2i32(h<Q)
if h<Q{goto C
}
F=bv
D:if F==0{goto E
}
ct=base.I64_div_u_s(base.I64_extend_i32_s(int32(32))<<16+int64(uint64(F)>>1),F)
R=base.I32_wrap_i64(ct)
F:if 0^bY!=0{goto G
}
aI=R
H:aJ=16
bw=base.I64_extend_i32_s(h)
cu=int64(*_i32(a,uint32(aE+l3*516)+252))
bx=bw*cu
aK=base.I32_wrap_i64(int64(uint64(bx+bx>>63+32768)>>16))
if aJ<=aK{goto I
}
y=aK
J:S=0
by=base.I64_extend_i32_s(h)
bZ=base.B2i32(h<S)
if h<S{goto K
}
G=by
L:if G==0{goto M
}
bz=base.I64_extend_i32_s(y)
if y<0{goto N
}
bA=bz
O:cv=base.I64_div_u_s(bA<<16+int64(uint64(G)>>1),G)
T=base.I32_wrap_i64(cv)
P:if base.B2i32(y<0)^bZ!=0{goto Q
}
U=T
R:if uint32(p)<uint32(w){goto S
}
T:W=0
z= *_i32(a,uint32(f)+20)
if z==W{s=W
goto b
}
a6= *_i32(a,uint32(f)+12)
if a6==0{s=W
goto b
}
a7=z+a6*44
A=z
U:X= *_i32(a,uint32(A)+36)
if X!=0{goto V
}
W:a9=A+44
if uint32(a9)<uint32(a7){A=a9
goto U
}
g=z
X:B=g+28
Z=g+24
ba= *_i32(a,uint32(g)+36)
bb=0
j=ba
bc=bb
bd=bb
Y:cg=int32(*_u8(a,uint32(j)))
be=cg&1
C= *_i32(a,uint32(j)+24)
if C!=0{goto Z
}
bi=0
bj= *_i32(a,uint32(j)+20)
if bj==bi{goto c
}
aa=bi
ab=bj
aa:if aa&1==0{goto ab
}
ac:bk=1
if aa&bk!=0{D=C
ac=bk
ad=B
goto h
}
D=ab
ac=0
ad=Z
h:ae= *_i32(a,uint32(ad))
if ae!=0{goto ad
}
ae:cm= *_i32(a,uint32(D)+12)
r=cm
af:if ac!=0{goto ag
}
*_i32(a,uint32(Z))=r
c:af=bd+be
bq=bc+base.B2i32(be==0)
br= *_i32(a,uint32(j)+16)
if br!=ba{j=br
bc=bq
bd=af
goto Y
}
bs=0
cp=base.B2i32(af!=bs)&base.B2i32(uint32(bq)<=uint32(af))
*_u8(a,uint32(g)+12)=uint8(cp)
cq= *_i32(a,uint32(g)+28)
if cq==bs{goto i
}
cr= *_i32(a,uint32(Z))
if cr==0{goto i
}
*_i32(a,uint32(B))=0
i:bt=g+44
if uint32(bt)<uint32(a7){g=bt
goto X
}
s=0
b:m.G0=t+16
return s
g:return 0
k:bE= *_i32(a,uint32(aj))
n=k+bE*44
goto l
m:ak=12
bF= *_i32(a,uint32(l2+l1*ak-ak))
I=bF
goto n
o:bI=base.I32_div_s(J*6000,int32(2048))
if uint32(J+255)<511{goto ah
}
al=bH
ai:am= *_i32(a,uint32(aj)+24)
d=k
aj:bJ=int32(*_i8(a,uint32(d)+1))
if bJ==am{goto ak
}
al:aA=d+44
if uint32(aA)<uint32(n){d=aA
goto aj
}
o=k
am:aB=o+20
L= *_i32(a,uint32(aB))
if L==0{goto j
}
bP= *_i32(a,uint32(L)+20)
if o==bP{goto j
}
*_i32(a,uint32(aB))=0
bQ= *_i32(a,uint32(L)+20)
*_i32(a,uint32(o+24))=bQ
j:aC=o+44
if uint32(aC)<uint32(n){o=aC
goto am
}
goto p
ah:al=1
goto ai
ak:an=int32(*_i16(a,uint32(d)+2))
e=k
an:bK=int32(*_i8(a,uint32(e+1)))
if am!=0-bK{goto d
}
ao=int32(*_i16(a,uint32(e+2)))
if ao<=an{goto d
}
ap=int32(*_i16(a,uint32(d)+8))
aq=int32(*_i16(a,uint32(e+8)))
if ap<aq{goto ao
}
ar=aq
ap:as=int32(*_i16(a,uint32(d)+6))
at=int32(*_i16(a,uint32(e+6)))
if at<as{goto aq
}
au=at
ar:av=ar-au
if av<al{goto d
}
aw=ao-an
if I==0{u=aw
goto e
}
K=base.I32_div_s(aw<<10,I)
if 11024<K{u=32000
goto e
}
if K<1025{u=0
goto e
}
ax=K-1024
bL=base.I32_div_u_s(ax*ax,int32(3000))
u=bL
e:bM=base.I32_div_s(bI,av)
v=u+bM
bN= *_i32(a,uint32(d)+28)
if v<bN{goto as
}
at:ay=e+28
bO= *_i32(a,uint32(ay))
if bO<=v{goto d
}
*_i32(a,uint32(e+20))=d
*_i32(a,uint32(ay))=v
d:az=e+44
if uint32(az)<uint32(n){e=az
goto an
}
goto al
ao:ar=ap
goto ap
aq:au=as
goto ar
as: *_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+28)=v
goto at
q:bT= *_i32(a,uint32(f))
w=p+bT*44
goto r
s:aF=12
goto t
u:bW=int32(*_u8(a,uint32(bU)+12))
aH=bW
P=0
goto B
v:E=0-bu
goto w
x:O=2147483647
goto y
z:aG=x-O
goto A
C:F=0-bv
goto D
E:R=2147483647
goto F
G:aI=Q-R
goto H
I:y=aJ
goto J
K:G=0-by
goto L
M:T=2147483647
goto P
N:bA=0-bz
goto O
Q:U=S-T
goto R
S:b=p
au:aL=int32(*_i16(a,uint32(b)+10))
if aL<P{goto a
}
b0=int32(*_i16(a,uint32(b)+4))
if aI<b0{goto a
}
V=int32(*_u8(a,uint32(b)+1))
if V==4{goto a
}
b1= *_i32(a,uint32(b)+24)
if aL<<1<P*3{goto av
}
aM=0
aw:if aM!=0{goto a
}
aN= *_i32(a,uint32(f)+12)
if aN==0{goto ax
}
aO=int32(*_i16(a,uint32(b)+2))
b3= *_i32(a,uint32(f)+20)
l=b3
aP=aN
ay:b4=int32(*_i16(a,uint32(l)))
aQ=aO-b4
aR=aQ>>31
if aQ^aR-aR<U{goto az
}
aA:aS=aP-1
if aS!=0{l=l+44
aP=aS
goto ay
}
aT=aO
aB:aU=Fn31392(m,f,aT,base.I32_extend8_s(V),aH&255,bV,t+12)
a=m.M
b6=m.ExcPending
if b6!=0{goto g
}
if aU!=0{s=aU
goto b
}
c= *_i32(a,uint32(t)+12)
H=0
*_i64(a,uint32(c)+16)=H
*_i64(a,uint32(c)+24)=H
*_i32(a,uint32(c)+32)=0
*_i64(a,uint32(c)+8)=H
*_i64(a,uint32(c))=H
*_i32(a,uint32(c)+40)=b
*_i32(a,uint32(c)+36)=b
b7=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(c)+13)=uint8(b7)
aV=int32(*_u16(a,uint32(b)+2))
*_u16(a,uint32(c))=uint16(aV)
bB=base.I64_extend16_s(base.I64_extend_i32_u(aV))*bw
aW=base.I32_wrap_i64(int64(uint64(bB+bB>>63+32768)>>16))
*_i32(a,uint32(c)+4)=aW
*_i32(a,uint32(c)+8)=aW
*_i32(a,uint32(b)+16)=b
a:aY=b+44
if uint32(aY)<uint32(w){b=aY
goto au
}
i=p
aC:ca=int32(*_u8(a,uint32(i)+1))
if ca!=4{goto f
}
aZ= *_i32(a,uint32(f)+12)
if aZ==0{goto f
}
cb=int32(*_i16(a,uint32(i)+2))
cc= *_i32(a,uint32(f)+20)
q=cc
a0=aZ
aD:cd=int32(*_i16(a,uint32(q)))
a1=cb-cd
a2=a1>>31
if U<=a1^a2-a2{goto aE
}
ce= *_i32(a,uint32(q+36))
*_i32(a,uint32(i)+16)=ce
a4=q+40
cf= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=i
*_i32(a,uint32(cf)+16)=i
f:a5=i+44
if uint32(a5)<uint32(w){i=a5
goto aC
}
goto T
av:aM=b1
goto aw
aF:b8= *_i32(a,uint32(l+36))
*_i32(a,uint32(b)+16)=b8
aX=l+40
b9= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=b
*_i32(a,uint32(b9)+16)=b
goto a
ax:b2=int32(*_i16(a,uint32(b)+2))
aT=b2
goto aB
az:b5=int32(*_u8(a,uint32(l+13)))
if b5==V{goto aF
}
goto aA
aE:a3=a0-1
if a3!=0{q=q+44
a0=a3
goto aD
}
goto f
V:Y=X
aG: *_i32(a,uint32(Y)+12)=A
a8= *_i32(a,uint32(Y)+16)
if a8!=X{Y=a8
goto aG
}
goto W
Z:bf= *_i32(a,uint32(C)+12)
bg=base.B2i32(bf!=0)&base.B2i32(bf!=g)
bh= *_i32(a,uint32(j)+20)
if bh!=0{aa=bg
ab=bh
goto aa
}
if bg!=0{D=C
ac=1
ad=B
goto h
}
goto c
ab:ch= *_i32(a,uint32(ab)+12)
if ch==0{goto c
}
goto ac
ad:ci=int32(*_i16(a,uint32(j)+2))
cj=int32(*_i16(a,uint32(D)+2))
bl=ci-cj
bm=31
bn=bl>>(uint(bm)%32)
ck=int32(*_i16(a,uint32(g)))
cl=int32(*_i16(a,uint32(ae)))
bo=ck-cl
bp=bo>>(uint(bm)%32)
if uint32(bo^bp-bp)<=uint32(bl^bn-bn){r=ae
goto af
}
goto ae
ag: *_i32(a,uint32(B))=r
cn=int32(*_u8(a,uint32(r)+12))
co=cn|2
*_u8(a,uint32(r)+12)=uint8(co)
goto c
}
func Fn32445(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,S,w,p,T,U,V,B,W,X,C,D,Y,Z,E,aa int32
var ab,F,ac,ad,G,ae,af,ag,H,ah,ai,aj,l,I,ak,al int32
var am,g,x,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,j,aB,aC,e,aD,J,aE,f,c,d,h,b,K,aF,q int32
var r,k,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,y,aR,s int32
var n,o,aS,aT,aU,aV,aW,aX,aY,aZ,a0,L,a1,N,a2,a3 int32
var O,a4,t,a5,a6,P,a7,a8,a9,ba,bb,bc,z,bd,be,bf int32
var bg,u,i,A,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,Q int32
var bv,bw,bx,by,R int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=U,W,Y,aa,ac,ae,ah,aq,as,au,aw,ay,aH,aJ,aL,aN
_,_,_,_,_,_,_,_,_=aS,aU,aW,aY,bk,bm,bo,bq,bs
v=0
S=m.G0
w=16
p=S-w
m.G0=p
T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=T
bv= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(l0)+4)=bv
U=Fn32289(m,l0+w,l1+w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
B=28
W=Fn32289(m,l0+B,l1+B)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
C=40
base.MemoryCopy(m,l0+C,l1+C,int32(69))
D=112
Y=Fn32714(m,l0+D,l1+D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
bw= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+128)=bw
bx= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+120)=bx
E=136
aa=Fn32603(m,l0+E,l1+E)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
F=148
ac=Fn32720(m,l0+F,l1+F)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
G=160
ae=Fn32720(m,l0+G,l1+G)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1)+180)
*_i32(a,uint32(l0)+180)=ag
by= *_i64(a,uint32(l1)+172)
*_i64(a,uint32(l0)+172)=by
H=184
ah=Fn34402(m,l0+H,l1+H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
R=0
*_i64(a,uint32(l0)+232)=R
*_i64(a,uint32(l0)+224)=R
*_i32(a,uint32(p)+12)=0
aj=m.G0
l=aj-16
m.G0=l
I= *_i32(a,uint32(l0)+224)
if I!=0{goto h
}
i: *_i64(a,uint32(l0)+224)=0
g= *_i32(a,uint32(l0)+236)
if g!=0{goto j
}
k:j=p+12
aB= *_i32(a,uint32(l0)+172)
if aB==0{goto l
}
m:e=Fn34278(m,2392)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if e==0{goto n
}
base.MemoryFill(m,e,int32(0),int32(2392))
f=1
*_u8(a,uint32(e)+266)=uint8(f)
c=2
*_u16(a,uint32(e)+204)=uint16(c)
d=26254004
*_i32(a,uint32(e)+200)=d
*_u16(a,uint32(e)+140)=uint16(c)
*_i32(a,uint32(e)+136)=d
*_u16(a,uint32(e)+76)=uint16(c)
*_i32(a,uint32(e)+72)=d
*_u16(a,uint32(e)+12)=uint16(c)
*_i32(a,uint32(e)+8)=d
h=25857024
*_i32(a,uint32(e)+4)=h
b=e+268
*_u8(a,uint32(b)+2116)=uint8(f)
*_u8(a,uint32(b)+2114)=uint8(f)
*_u16(a,uint32(b)+2052)=uint16(c)
*_u16(a,uint32(b)+1988)=uint16(c)
*_u16(a,uint32(b)+1924)=uint16(c)
*_u16(a,uint32(b)+1860)=uint16(c)
*_u8(a,uint32(b)+1850)=uint8(f)
*_u16(a,uint32(b)+1788)=uint16(c)
*_u16(a,uint32(b)+1724)=uint16(c)
*_u16(a,uint32(b)+1660)=uint16(c)
*_u16(a,uint32(b)+1596)=uint16(c)
*_u8(a,uint32(b)+1586)=uint8(f)
*_u16(a,uint32(b)+1524)=uint16(c)
*_u16(a,uint32(b)+1460)=uint16(c)
*_u16(a,uint32(b)+1396)=uint16(c)
*_u16(a,uint32(b)+1332)=uint16(c)
*_u8(a,uint32(b)+1322)=uint8(f)
*_u16(a,uint32(b)+1260)=uint16(c)
*_u16(a,uint32(b)+1196)=uint16(c)
*_u16(a,uint32(b)+1132)=uint16(c)
*_u16(a,uint32(b)+1068)=uint16(c)
*_u8(a,uint32(b)+1058)=uint8(f)
*_u16(a,uint32(b)+996)=uint16(c)
*_u16(a,uint32(b)+932)=uint16(c)
*_u16(a,uint32(b)+868)=uint16(c)
*_u16(a,uint32(b)+804)=uint16(c)
*_u8(a,uint32(b)+794)=uint8(f)
*_u16(a,uint32(b)+732)=uint16(c)
*_u16(a,uint32(b)+668)=uint16(c)
*_u16(a,uint32(b)+604)=uint16(c)
*_u16(a,uint32(b)+540)=uint16(c)
*_u8(a,uint32(b)+530)=uint8(f)
*_u16(a,uint32(b)+468)=uint16(c)
*_u16(a,uint32(b)+404)=uint16(c)
*_u16(a,uint32(b)+340)=uint16(c)
*_u16(a,uint32(b)+276)=uint16(c)
*_u8(a,uint32(b)+266)=uint8(f)
*_u16(a,uint32(b)+204)=uint16(c)
*_u16(a,uint32(b)+140)=uint16(c)
*_u16(a,uint32(b)+76)=uint16(c)
*_u16(a,uint32(b)+12)=uint16(c)
*_i32(a,uint32(b)+2048)=d
*_i32(a,uint32(b)+1984)=d
*_i32(a,uint32(b)+1920)=d
*_i32(a,uint32(b)+1856)=d
*_i32(a,uint32(b)+1852)=h
*_i32(a,uint32(b)+1784)=d
*_i32(a,uint32(b)+1720)=d
*_i32(a,uint32(b)+1656)=d
*_i32(a,uint32(b)+1592)=d
*_i32(a,uint32(b)+1588)=h
*_i32(a,uint32(b)+1520)=d
*_i32(a,uint32(b)+1456)=d
*_i32(a,uint32(b)+1392)=d
*_i32(a,uint32(b)+1328)=d
*_i32(a,uint32(b)+1324)=h
*_i32(a,uint32(b)+1256)=d
*_i32(a,uint32(b)+1192)=d
*_i32(a,uint32(b)+1128)=d
*_i32(a,uint32(b)+1064)=d
*_i32(a,uint32(b)+1060)=h
*_i32(a,uint32(b)+992)=d
*_i32(a,uint32(b)+928)=d
*_i32(a,uint32(b)+864)=d
*_i32(a,uint32(b)+800)=d
*_i32(a,uint32(b)+796)=h
*_i32(a,uint32(b)+728)=d
*_i32(a,uint32(b)+664)=d
*_i32(a,uint32(b)+600)=d
*_i32(a,uint32(b)+536)=d
*_i32(a,uint32(b)+532)=h
*_i32(a,uint32(b)+464)=d
*_i32(a,uint32(b)+400)=d
*_i32(a,uint32(b)+336)=d
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+268)=h
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+136)=d
*_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=25857168
K=0
*_i32(a,uint32(e)+2388)=K
*_i32(a,uint32(l)+12)=e
aF= *_i32(a,uint32(j))
if K<aF{u=v
goto b
}
q= *_i32(a,uint32(l0)+172)
if q!=0{goto o
}
p:a4= *_i32(a,uint32(l0)+176)
if a4!=0{goto q
}
r: *_i32(a,uint32(l)+12)=0
u=e
b: *_i32(a,uint32(l0)+236)=u
i= *_i32(a,uint32(l+12))
if i!=0{goto s
}
d:Q=16
m.G0=l+Q
m.G0=p+Q
return
a:return
h:ak=Fn32446(m,I)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn33742(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto i
j:x= *_i32(a,uint32(g)+2388)
if x!=0{goto t
}
u:aq=Fn31912(m,g+268)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(g)+4)=25857024
as=Fn35521(m,g+200)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35521(m,g+136)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn35521(m,g+72)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn35521(m,g+8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn33742(m,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto k
t:an= *_i32(a,uint32(x))
ao= *_i32(a,uint32(an)+4)
m.T0[ao].(func(*base.Module,int32))(m,x)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto u
v: *_i32(a,uint32(l0)+236)=0
goto d
l:aC= *_i32(a,uint32(l0)+176)
if aC==0{goto v
}
goto m
n:J=0
*_i32(a,uint32(l)+12)=J
aE= *_i32(a,uint32(j))
if J<aE{u=v
goto b
}
*_i32(a,uint32(j))=7
u=v
goto b
o:r=e+4
if q==0{goto e
}
k=Fn15043(m,q,25858544,25857072,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if k!=0{goto w
}
y=Fn15043(m,q,25858544,25857216,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if y==0{goto e
}
s=0
x:n=s+r
o=s+y
aS=Fn35527(m,n+272,o+8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn35527(m,n+336,o+72)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn35527(m,n+400,o+136)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn35527(m,n+464,o+200)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_u8(a,uint32(o+266)))
*_u8(a,uint32(n+530))=uint8(a0)
L=264
a1=int32(*_u16(a,uint32(o+L)))
*_u16(a,uint32(n+528))=uint16(a1)
N=s+L
if N!=2112{s=N
goto x
}
a2=int32(*_u8(a,uint32(y)+2116))
*_u8(a,uint32(r)+2380)=uint8(a2)
f:a3=int32(*_u8(a,uint32(e)+2384))
if a3!=0{goto y
}
O=268
z: *_i32(a,uint32(l0)+172)=e+O
goto p
e: *_i32(a,uint32(j))=5
goto f
w:aH=Fn35527(m,e+8,k+4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn35527(m,e+72,k+68)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn35527(m,e+136,k+132)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn35527(m,e+200,k+196)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*_u8(a,uint32(k)+262))
*_u8(a,uint32(r)+262)=uint8(aP)
aQ=int32(*_u16(a,uint32(k)+260))
*_u16(a,uint32(r)+260)=uint16(aQ)
goto f
y:O=4
goto z
q:t=Fn34278(m,16)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if t!=0{goto A
}
bc= *_i32(a,uint32(j))
if 0<bc{goto c
}
B:z= *_i32(a,uint32(e)+2388)
if z!=0{goto C
}
D: *_i32(a,uint32(e)+2388)=t
if t!=0{goto c
}
*_i32(a,uint32(j))=7
c:bg= *_i32(a,uint32(e)+2388)
*_i32(a,uint32(l0)+176)=bg
goto r
A:a6= *_i32(a,uint32(l0)+176)
P=Fn33103(m,t,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(j))
if a8<=0{goto B
}
a9= *_i32(a,uint32(P))
ba= *_i32(a,uint32(a9)+4)
m.T0[ba].(func(*base.Module,int32))(m,P)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
C:bd= *_i32(a,uint32(z))
be= *_i32(a,uint32(bd)+4)
m.T0[be].(func(*base.Module,int32))(m,z)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto D
s:A= *_i32(a,uint32(i)+2388)
if A!=0{goto E
}
g:bk=Fn31912(m,i+268)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(i)+4)=25857024
bm=Fn35521(m,i+200)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn35521(m,i+136)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35521(m,i+72)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn35521(m,i+8)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn33742(m,i)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto d
E:bh= *_i32(a,uint32(A))
bi= *_i32(a,uint32(bh)+4)
m.T0[bi].(func(*base.Module,int32))(m,A)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto g
goto g
}
func Fn32835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,n,x,N,j,o,au,av,aw,ax,O,ay,az,P,aA,Q int32
var p,R,S,aB,aC,aD,T,aE,U,aF,aG,aH,aI,q,aJ,aK int32
var y,aL,aM,aN,d,aO,aP,V,aQ,z,A,aR,B,k,W,r int32
var X,aS,aT,aU,aV,Y,aW,aX,aY,aZ,a0,C,Z,a1,aa,ab int32
var D,a2,a3,a4,a5,a6,a7,e,a8,a9,ac,ba,E,F,bb,G int32
var l,ad,s,ae,bc,bd,be,bf,af,bg,bh,bi,bj,bk,bl,ag int32
var bm,bn,f,bo,bp,bq,br,bs,bt,bu,bv,ah,bw,bx,by,ai int32
var b,bz,aj,bA,bB,bC,u,bD,bE,ak,bF,bG,bH,v,al,am int32
var an,t,ao,ap,c,bI,h,i,g,w,aq,ar,H,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,I,b6,b7,b8,b9,ca int32
var as,J,K,L int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=au,aw,ay,aC,aJ,aS,aU,a3,bc,be,bu,bM,bO,bQ,bS,bU
_,_,_,_,_=bW,bY,b0,b2,b4
at=m.G0
n=at-192
m.G0=n
as=0
*_i64(a,uint32(l0)+156)=as
x=2
*_u16(a,uint32(l0)+80)=uint16(x)
*_u16(a,uint32(l0)+16)=uint16(x)
*_i32(a,uint32(l0))=25863604
*_i64(a,uint32(l0)+164)=as
N=26254004
*_i32(a,uint32(l0)+76)=N
*_i32(a,uint32(l0)+12)=N
j=l0+12
o=l0+76
if l3&x!=0{goto l
}
aw=Fn35527(m,j,l1+68)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
O=l1+4
m:ay=Fn35527(m,o,O)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
P=Fn35514(m,n+128,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Q=9
p=l3&4
if p!=0{goto n
}
R=Q
o:S=Fn34838(m,P,Q-p,R)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn35521(m,P)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if S<0{goto p
}
y=S
q:aL=Fn34834(m,y)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+140)=aL
C=y
g:Z=Fn35514(m,n,o)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if p!=0{goto r
}
aa=3
s:if p!=0{goto t
}
ab=4
u:D=Fn34838(m,Z,aa,ab)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn35521(m,Z)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<=D{goto v
}
a7=int32(*_u16(a,uint32(l0)+80))
if 32<=uint32(a7){goto w
}
bj=Fn34834(m,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+144)=bj
h:if 0<=D|C{goto x
}
f=Fn34278(m,152)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
L=0
*_i64(a,uint32(f)+24)=L
bp=0
*_u8(a,uint32(f)+20)=uint8(bp)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=L
*_i64(a,uint32(f)+40)=L
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=f+52
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
bq= *_i32(a,uint32(l0)+140)
Fn35434(m,f,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l0)+144)
Fn35434(m,f,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn35455(m,f)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l0)+148)=f
ah= *_i32(a,uint32(l0)+164)
if ah!=0{goto y
}
z: *_i32(a,uint32(l0)+164)=f
ai=0
A: *_i32(a,uint32(l0)+152)=ai
b= *_i32(a,uint32(l1)+1924)
if b== -1{goto i
}
if uint32(b)<=55295{goto B
}
if uint32(b)<=65535{goto C
}
if 1114111<uint32(b){u=4756
goto e
}
bB=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[85])))
bC=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bB<<1)+uint32(_consts[86])))
u=b&31+bC<<2
e:bD=int32(*_u16(a,uint32(u<<1)+uint32(_consts[86])))
if base.B2i32(bD&31==9)==0{goto i
}
if uint32(b)<=55295{goto D
}
if uint32(b)<=65535{goto E
}
if 1114111<uint32(b){v=4756
goto f
}
bG=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[85])))
bH=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bG<<1)+uint32(_consts[86])))
v=b&31+bH<<2
f:al=int32(*_u16(a,uint32(v<<1)+uint32(_consts[86])))
if 703<uint32(al){goto j
}
am=int32(uint32(al)>>6)
if am==0{goto j
}
t=am-1
b:ao=base.I32_extend8_s(t)
if 10<=ao{goto F
}
ap=ao
G:if ap==0{goto H
}
i:c=Fn34278(m,644)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if c!=0{goto I
}
g=0
J:w= *_i32(a,uint32(l0)+168)
if w!=0{goto K
}
L: *_i32(a,uint32(l0)+168)=g
bM=Fn35527(m,g,l1+260)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn35527(m,g- -64,l1+1156)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn35527(m,g+128,l1+1220)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn35527(m,g+192,l1+1284)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn35527(m,g+256,l1+1348)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=Fn35527(m,g+320,l1+1412)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn35527(m,g+384,l1+1476)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn35527(m,g+448,l1+1540)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn35527(m,g+512,l1+1604)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn35527(m,g+576,l1+1668)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
H:I=1
b6=int32(uint32(l3)>>4)&I
*_u8(a,uint32(l0)+6)=uint8(b6)
b7=int32(uint32(l3)>>5)&I
*_u8(a,uint32(l0)+5)=uint8(b7)
b8=int32(uint32(l3)>>3)&I
*_u8(a,uint32(l0)+4)=uint8(b8)
b9=int32(*_i16(a,uint32(l2)))
*_u16(a,uint32(l0)+8)=uint16(b9)
ca=int32(*_i16(a,uint32(l2)+2))
*_u16(a,uint32(l0)+10)=uint16(ca)
m.G0=n+192
return l0
l:au=Fn35527(m,j,l1+1092)
a=m.M
av=m.ExcPending
if av==0{O=l1+644
goto m
}
a:return 0
n:R=6
goto o
M:aN=int32(*_u16(a,uint32(l0)+16))
if 32<=uint32(aN){goto N
}
aZ=Fn34834(m,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l0)+140)=aZ
C=q
goto g
p:T=Fn35514(m,n- -64,j)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
U=8
aF=Fn34834(m,U)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn35426(m,aF,T)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto O
}
q= -1
P:aJ=Fn35521(m,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if q<0{goto M
}
y=q
goto q
O:q=U
goto P
N:d=Fn34278(m,152)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if d!=0{goto Q
}
R:V=0
aQ= *_i32(a,uint32(j)+8)
z=int32(*_i16(a,uint32(j)+4))
if z<V{goto S
}
A=z>>5
T:if uint32(A)<=uint32(V){r=65535
goto c
}
aR= *_i32(a,uint32(j)+16)
if z&2!=0{goto U
}
B=aR
V:k=int32(*_u16(a,uint32(B+0)))
if k&63488!=55296{r=k
goto c
}
if k&1024==0{goto W
}
r=k
c:X=r
X:aS=Fn35407(m,d,X)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn35455(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l0)+140)=d
Y= *_i32(a,uint32(l0)+160)
if Y!=0{goto Y
}
Z: *_i32(a,uint32(l0)+160)=d
C=q
goto g
Q:J=0
*_i64(a,uint32(d)+24)=J
aP=0
*_u8(a,uint32(d)+20)=uint8(aP)
*_i64(a,uint32(d)+12)=4294967321
*_i64(a,uint32(d)+32)=J
*_i64(a,uint32(d)+40)=J
*_i64(a,uint32(d)+48)=4785074604081152
*_i32(a,uint32(d)+8)=d+52
*_i32(a,uint32(d)+4)=26253776
*_i32(a,uint32(d))=26253720
goto R
S:A=aQ
goto T
U:B=l0+18
goto V
W:if 1==A{r=k
goto c
}
W=int32(*_u16(a,uint32(B+2)))
if W&64512!=56320{r=k
goto c
}
X=k<<10+W-56613888
goto X
Y:aW=Fn35414(m,Y)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn33742(m,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto Z
r:aa=5
goto s
t:ab=6
goto u
v:a5=Fn34834(m,D)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+144)=a5
goto h
w:e=Fn34278(m,152)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if e!=0{goto aa
}
ab:ac=0
ba= *_i32(a,uint32(o)+8)
E=int32(*_i16(a,uint32(o)+4))
if E<ac{goto ac
}
F=E>>5
ad:if uint32(F)<=uint32(ac){s=65535
goto d
}
bb= *_i32(a,uint32(o)+16)
if E&2!=0{goto ae
}
G=bb
af:l=int32(*_u16(a,uint32(G+0)))
if l&63488!=55296{s=l
goto d
}
if l&1024==0{goto ag
}
s=l
d:ae=s
ah:bc=Fn35407(m,e,ae)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn35455(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l0)+144)=e
af= *_i32(a,uint32(l0)+156)
if af!=0{goto ai
}
aj: *_i32(a,uint32(l0+156))=e
goto h
aa:K=0
*_i64(a,uint32(e)+24)=K
a9=0
*_u8(a,uint32(e)+20)=uint8(a9)
*_i64(a,uint32(e)+12)=4294967321
*_i64(a,uint32(e)+32)=K
*_i64(a,uint32(e)+40)=K
*_i64(a,uint32(e)+48)=4785074604081152
*_i32(a,uint32(e)+8)=e+52
*_i32(a,uint32(e)+4)=26253776
*_i32(a,uint32(e))=26253720
goto ab
ac:F=ba
goto ad
ae:G=l0+82
goto af
ag:if 1==F{s=l
goto d
}
ad=int32(*_u16(a,uint32(G+2)))
if ad&64512!=56320{s=l
goto d
}
ae=l<<10+ad-56613888
goto ah
ai:bg=Fn35414(m,af)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn33742(m,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto aj
x:bl= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+148)=bl
if p!=0{goto ak
}
ag=24
al:bm=Fn34834(m,ag)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ai=bm
goto A
ak:ag=23
goto al
y:bw=Fn35414(m,ah)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn33742(m,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto z
B:bz=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[86])))
u=b&31+bz<<2
goto e
C:if uint32(b)<56320{goto am
}
aj=0
an:bA=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aj)+uint32(_consts[86])))
u=b&31+bA<<2
goto e
am:aj=640
goto an
j:if uint32(b-97)<=25{t=b-87
goto b
}
if uint32(b-65)<=25{t=b-55
goto b
}
if uint32(b-65345)<=25{t=b-55
goto b
}
if 26<=uint32(b-65313){goto ao
}
an=b-23
ap:t=an
goto b
D:bE=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[86])))
v=b&31+bE<<2
goto f
E:if uint32(b)<56320{goto aq
}
ak=0
ar:bF=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+ak)+uint32(_consts[86])))
v=b&31+bF<<2
goto f
aq:ak=640
goto ar
ao:an= -1
goto ap
F:ap= -1
goto G
I:h=2
*_u16(a,uint32(c)+584)=uint16(h)
*_u16(a,uint32(c)+520)=uint16(h)
*_u16(a,uint32(c)+456)=uint16(h)
*_u16(a,uint32(c)+392)=uint16(h)
*_u16(a,uint32(c)+328)=uint16(h)
*_u16(a,uint32(c)+264)=uint16(h)
*_u16(a,uint32(c)+200)=uint16(h)
*_u16(a,uint32(c)+136)=uint16(h)
*_u16(a,uint32(c)+72)=uint16(h)
*_u16(a,uint32(c)+8)=uint16(h)
*_i32(a,uint32(c))=10
i=26254004
*_i32(a,uint32(c)+580)=i
*_i32(a,uint32(c)+516)=i
*_i32(a,uint32(c)+452)=i
*_i32(a,uint32(c)+388)=i
*_i32(a,uint32(c)+324)=i
*_i32(a,uint32(c)+260)=i
*_i32(a,uint32(c)+196)=i
*_i32(a,uint32(c)+132)=i
*_i32(a,uint32(c)+68)=i
*_i32(a,uint32(c)+4)=i
g=c+4
goto J
K:aq=w-4
ar= *_i32(a,uint32(aq))
if ar!=0{goto as
}
k:Fn33742(m,aq)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto L
as:H=ar<<6+w+ -64
at:bJ=Fn35521(m,H)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if w!=bJ{H=H+ -64
goto at
}
goto k
goto k
}
func Fn33081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var as,b,c,at,x,au,av,y,z,f,A,aw,ax,B,C,j int32
var ay,D,az,aA,E,aB,F,G,t,aC,aD,n,aE,H,I,k int32
var aF,aG,J,K,L,o,aH,aI,g,N,aJ,O,aK,aL,aM,aN int32
var P,Q,aO,R,p,d,S,aP,aQ,T,aR,U,V,aS,aT,aU int32
var aV,e,aW,aX,aY,W,X,aZ,a0,Y,a1,Z,aa,ab,a2,a3 int32
var a4,ac,ad,a5,a6,ae,a7,af,ag,ah,a8,a9,ba,bb,ai,bc int32
var q,bd,aj,be,ak,bf,u,bg,bh,bi,al,bj,r,l,bk,am int32
var an,ao,bl,bm,bn,bo,bp,bq,br,bs int32
var v,ap int64
var aq,i,bt,bu,ar,w,h,s float64
_,_,_,_,_,_,_,_,_,_=aC,aH,aS,a2,a8,bd,bg,bn,bp,br
as=m.G0
b=as-288
m.G0=b
*_i64(a,uint32(b)+280)= -4294967296
*_i32(a,uint32(b)+276)=25935596
c=Fn35514(m,b+212,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
x= *_i32(a,uint32(l0)+80)
if x!=0{goto i
}
av= *_i32(a,uint32(l0)+24)
y=int32(*_i16(a,uint32(l0)+20))
if y<0{goto j
}
z=y>>5
k:f=z
l:A= *_i32(a,uint32(l0)+84)
if A!=0{goto m
}
ax= *_i32(a,uint32(l0)+24)
B=int32(*_i16(a,uint32(l0)+20))
if B<0{goto n
}
C=B>>5
o:j=C
p:ay=2
*_u16(a,uint32(b)+152)=uint16(ay)
*_i32(a,uint32(b)+148)=26254004
D=b+148
az=int32(*_u8(a,uint32(D)+4))
if az&1!=0{goto q
}
r:E=0
aB= *_i32(a,uint32(b)+156)
F=int32(*_i16(a,uint32(b)+152))
if F<E{goto s
}
G=F>>5
t:t=l0+16
aC=Fn35558(m,b+148,E,G,t,0,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
n=0
aE= *_i32(a,uint32(b)+156)
H=int32(*_i16(a,uint32(b)+152))
if H<n{goto u
}
I=H>>5
v:if I==0{g=n
goto b
}
*_i32(a,uint32(b)+84)=0
k=Fn33082(m,l0,c,b+148,b+84)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if k==0{g=n
goto b
}
aG= *_i32(a,uint32(b)+84)
if 0<aG{g=n
goto b
}
*_i32(a,uint32(b)+280)=k
J=2147483647
if k==J{goto w
}
o=0
aH=Fn35518(m,c,o,k,o,o,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=k
b:N=int32(*_i16(a,uint32(c)+4))
aJ= *_i32(a,uint32(c)+8)
O=int32(*_i16(a,uint32(l1)+4))
aK= *_i32(a,uint32(l1)+8)
if f==0{goto f
}
if g!=0{goto f
}
*_i32(a,uint32(l2)+8)= -1
Fn32051(m,l7,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c:bp=Fn35521(m,b+148)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn35521(m,c)
a=m.M
bs=m.ExcPending
if bs==0{m.G0=b+288
return 1
}
a:return 0
i:au= *_i32(a,uint32(x)+4)
f=au
goto l
j:z=av
goto k
m:aw= *_i32(a,uint32(A)+4)
j=aw
goto p
n:C=ax
goto o
q:aA=2
*_u16(a,uint32(D)+4)=uint16(aA)
goto r
s:G=aB
goto t
u:I=aE
goto v
w:K=int32(*_u16(a,uint32(c)+4))
if K&1!=0{goto x
}
L=K&30
y: *_u16(a,uint32(c)+4)=uint16(L)
g=J
goto b
x:L=2
goto y
f:v= *_i64(a,uint32(l0))
ap=v+6
if uint64(ap)<=1{goto z
}
if O<0{goto A
}
P=O>>5
B:if N<0{goto C
}
Q=N>>5
D:aO=2
*_u16(a,uint32(b)+88)=uint16(aO)
*_i32(a,uint32(b)+84)=26254004
if v<=0{goto E
}
aq=base.F64_convert_i64_u(v)
F:R=0
p=R
d=R
i=float64(0)
G: *_i32(a,uint32(b)+280)=0
S=b+84
aP=int32(*_u8(a,uint32(S)+4))
if aP&1!=0{goto H
}
I:T=0
aR= *_i32(a,uint32(b)+92)
U=int32(*_i16(a,uint32(b)+88))
if U<T{goto J
}
V=U>>5
K:aS=Fn35558(m,b+84,T,V,t,f,j-f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+80)
bt=Fn33083(m,l0,c,p,aq,b+84,b+276,aU,l5,l6,l4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e= *_i32(a,uint32(b)+280)
if e==0{goto L
}
M:aX=2
*_u16(a,uint32(b)+24)=uint16(aX)
*_i32(a,uint32(b)+20)=26254004
aY= *_i32(a,uint32(c)+8)
W=int32(*_i16(a,uint32(c)+4))
X=b+20
aZ=int32(*_u8(a,uint32(X)+4))
if aZ&1!=0{goto N
}
O:Y=0
a1= *_i32(a,uint32(b)+28)
Z=int32(*_i16(a,uint32(b)+24))
if Z<Y{goto P
}
aa=Z>>5
Q:if W<0{goto R
}
ab=W>>5
S:a2=Fn35558(m,b+20,Y,aa,c,e,ab-e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i64(a,uint32(b)+12)= -4294967296
*_i32(a,uint32(b)+8)=25935596
a4= *_i32(a,uint32(l0)+24)
ac=int32(*_i16(a,uint32(l0)+20))
ad=b+84
a5=int32(*_u8(a,uint32(ad)+4))
if a5&1!=0{goto T
}
U:ae=0
a7= *_i32(a,uint32(b)+92)
af=int32(*_i16(a,uint32(b)+88))
if af<ae{goto V
}
ag=af>>5
W:if ac<0{goto X
}
ah=ac>>5
Y:a8=Fn35558(m,b+84,ae,ag,t,j,ah-j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0)+84)
bu=Fn33083(m,l0,b+20,0,bt,b+84,b+8,ba,l5,l6,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ai= *_i32(a,uint32(b)+12)
if ai==0{goto Z
}
aa:q=ai+(P-Q)+e
bd=base.B2i32(d<q)
if d<q{goto ab
}
aj=d
ac:if d<q{goto ad
}
ar=i
ae:u=aj
w=ar
g:bg=Fn35521(m,b+20)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
r=e
l=u
h=w
h:if f==j{goto d
}
if e<=0{goto d
}
bk= *_i32(a,uint32(c)+8)
am=int32(*_i16(a,uint32(c)+4))
if am<0{goto af
}
an=am>>5
ag:if an<=e{goto d
}
if e!=r{p=r
d=l
i=h
goto G
}
d: *_i32(a,uint32(l2)+4)=l
if l<=0{s=h
goto e
}
ao=0
*_i32(a,uint32(l2)+8)=ao
if l3==ao{s=h
goto e
}
bl= *_i32(a,uint32(l0)+80)
if bl!=0{s=h
goto e
}
s=base.F64_div(float64(1),h)
e:Fn32050(m,l7,s)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn35521(m,b+84)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto c
z:if base.I32_wrap_i64(ap)==1{goto ah
}
*_i32(a,uint32(l2)+4)=g
Fn32050(m,l7,math.Float64frombits(uint64(0x7ff8000000000000)))
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
ah: *_i32(a,uint32(l2)+4)=g
Fn32050(m,l7,math.Float64frombits(uint64(0x7ff0000000000000)))
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto c
A:P=aK
goto B
C:Q=aJ
goto D
E:aq=float64(0)
goto F
H:aQ=2
*_u16(a,uint32(S)+4)=uint16(aQ)
goto I
J:V=aR
goto K
ai:bi= *_i32(a,uint32(b)+284)
al=bi+f
bj= *_i32(a,uint32(l2)+8)
if al<=bj{r=p
l=d
h=i
goto h
}
*_i32(a,uint32(l2)+8)=al
r=p
l=d
h=i
goto h
L:aW= *_i32(a,uint32(l0)+80)
if aW!=0{goto ai
}
goto M
N:a0=2
*_u16(a,uint32(X)+4)=uint16(a0)
goto O
P:aa=a1
goto Q
R:ab=aY
goto S
T:a6=2
*_u16(a,uint32(ad)+4)=uint16(a6)
goto U
V:ag=a7
goto W
X:ah=a4
goto Y
aj:be= *_i32(a,uint32(b)+16)
ak=be+f+e
bf= *_i32(a,uint32(l2)+8)
if ak<=bf{u=d
w=i
goto g
}
*_i32(a,uint32(l2)+8)=ak
u=d
w=i
goto g
Z:bc= *_i32(a,uint32(l0)+84)
if bc!=0{goto aj
}
goto aa
ab:aj=q
goto ac
ad:ar=bu
goto ae
af:an=bk
goto ag
}
func Fn34293(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aj,C,ak,e,i,b,D,al,am,f,E,an,F,ao,G,g int32
var H,I,j,k,ap,r,J,K,aq,ar,L,N,s,O,P,h int32
var Q,R,l,n,as,t,S,T,at,au,U,V,u,W,av,aw int32
var o,X,ax,Y,p,v,ay,w,az,Z,aA,q,aB,d,x,aC int32
var aD,aa,ab,ac,aE,aF,c,y,aG,ad,ae,aH,af,ag,ah,aI int32
var ai,aJ,z,A,B,aK int32
aj= *_i32(a,uint32(l0)+20)
if 0<aj{goto b
}
C=l1|l2
if C<0{goto j
}
if C==0{goto b
}
ak= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ak+1
if l1!=l2{goto k
}
l:b= *_i32(a,uint32(l0)+8)
if 5<uint32(l1-1){goto f
}
if 7<l2{goto f
}
D=l2<<9|l1<<12
if b<=0{goto m
}
al= *_i32(a,uint32(l0))
am=int32(*_u16(a,uint32(al+b<<1-2)))
f=am
n:E=511
if f&E==E{goto d
}
if uint32(f-28671)<4294942721{goto d
}
if f&32256!=D{goto d
}
an= *_i32(a,uint32(l0))
F=1
ao=f+F
*_u16(a,uint32(an+b<<(uint(F)%32)-2))=uint16(ao)
return
b:return
j: *_i32(a,uint32(l0)+20)=1
return
k:e= *_i32(a,uint32(l0)+12)
i=l2-l1
if 0<i{goto o
}
if 0<=e{goto c
}
if-2147483648-e<=i{goto c
}
p: *_i32(a,uint32(l0)+20)=8
return
c: *_i32(a,uint32(l0)+12)=i+e
goto l
o:if e<0{goto c
}
if uint32(e^2147483647)<uint32(i){goto p
}
goto c
f:if 60<l1{goto g
}
if 60<l2{goto g
}
P= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
if h<=b{goto q
}
V=P
u=b
r:W=1
*_i32(a,uint32(l0)+8)=u+W
av=l1<<6|l2|28672
*_u16(a,uint32(V+u<<(uint(W)%32)))=uint16(av)
return
d:G= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
if g<=b{goto s
}
N=G
s=b
t:O=1
*_i32(a,uint32(l0)+8)=s+O
*_u16(a,uint32(N+s<<(uint(O)%32)))=uint16(D)
return
m:f=65535
goto n
s:H=l0+24
if H==G{goto u
}
if g==2147483647{goto v
}
if 1073741822<g{goto w
}
I=g<<1
x:j=I
y:if j-g<=4{goto z
}
k=Fn34278(m,j<<1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if k==0{goto A
}
r= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l0)+8)
K=J<<1
if K!=0{goto B
}
C:if r!=H{goto D
}
L=J
E: *_i32(a,uint32(l0)+4)=j
*_i32(a,uint32(l0))=k
N=k
s=L
goto t
u:j=2000
goto y
v: *_i32(a,uint32(l0)+20)=8
return
w:I=2147483647
goto x
z: *_i32(a,uint32(l0)+20)=8
return
a:return
A: *_i32(a,uint32(l0)+20)=7
return
B:base.MemoryCopy(m,k,r,K)
goto C
D:Fn34280(m,r)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+8)
L=ar
goto E
g:aw= *_i32(a,uint32(l0)+4)
if aw-b<=4{goto F
}
d=b
G:x=d+1
if l1<=60{c=x
y=l1<<6|28672
goto h
}
if uint32(l1)<=32767{goto H
}
aa= *_i32(a,uint32(l0))
ab=1
ac=32768
aE=int32(uint32(l1)>>15)|ac
*_u16(a,uint32(aa+x<<(uint(ab)%32)))=uint16(aE)
aF=l1|ac
*_u16(a,uint32(aa+d<<(uint(ab)%32)+4))=uint16(aF)
c=d+3
y=int32(uint32(l1)>>24)&64|32640
h:if l2<=60{goto I
}
if uint32(l2)<=32767{goto J
}
af= *_i32(a,uint32(l0))
ag=af+c<<1
ah=32768
aI=int32(uint32(l2)>>15)|ah
*_u16(a,uint32(ag))=uint16(aI)
ai=2
aJ=l2|ah
*_u16(a,uint32(ag+ai))=uint16(aJ)
z=int32(uint32(l2)>>30)|62
A=c+ai
B=af
i: *_i32(a,uint32(l0)+8)=A
aK=y|z
*_u16(a,uint32(B+d<<1))=uint16(aK)
goto b
q:Q=l0+24
if Q==P{goto K
}
if h==2147483647{goto L
}
if 1073741822<h{goto M
}
R=h<<1
N:l=R
O:if l-h<=4{goto P
}
n=Fn34278(m,l<<1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if n==0{goto Q
}
t= *_i32(a,uint32(l0))
S= *_i32(a,uint32(l0)+8)
T=S<<1
if T!=0{goto R
}
S:if t!=Q{goto T
}
U=S
U: *_i32(a,uint32(l0)+4)=l
*_i32(a,uint32(l0))=n
V=n
u=U
goto r
K:l=2000
goto O
L: *_i32(a,uint32(l0)+20)=8
return
M:R=2147483647
goto N
P: *_i32(a,uint32(l0)+20)=8
return
Q: *_i32(a,uint32(l0)+20)=7
return
R:base.MemoryCopy(m,n,t,T)
goto S
T:Fn34280(m,t)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+8)
U=au
goto U
F:o= *_i32(a,uint32(l0)+4)
X=l0+24
ax= *_i32(a,uint32(l0))
if X==ax{goto V
}
if o==2147483647{goto W
}
if 1073741822<o{goto X
}
Y=o<<1
Y:p=Y
Z:if p-o<=4{goto aa
}
v=Fn34278(m,p<<1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if v==0{goto ab
}
w= *_i32(a,uint32(l0))
az= *_i32(a,uint32(l0)+8)
Z=az<<1
if Z!=0{goto ac
}
ad:if w!=X{goto ae
}
af: *_i32(a,uint32(l0)+4)=p
*_i32(a,uint32(l0))=v
q=1
e:if q==0{goto b
}
aB= *_i32(a,uint32(l0)+8)
d=aB
goto G
V:p=2000
goto Z
W: *_i32(a,uint32(l0)+20)=8
q=0
goto e
X:Y=2147483647
goto Y
aa: *_i32(a,uint32(l0)+20)=8
q=0
goto e
ab: *_i32(a,uint32(l0)+20)=7
q=0
goto e
ac:base.MemoryCopy(m,v,w,Z)
goto ad
ae:Fn34280(m,w)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto af
H:aC= *_i32(a,uint32(l0))
aD=l1|32768
*_u16(a,uint32(aC+x<<1))=uint16(aD)
c=d+2
y=32576
goto h
I:aG= *_i32(a,uint32(l0))
z=l2
A=c
B=aG
goto i
J:ad= *_i32(a,uint32(l0))
ae=1
aH=l2|32768
*_u16(a,uint32(ad+c<<(uint(ae)%32)))=uint16(aH)
z=61
A=c+ae
B=ad
goto i
}
func Fn34574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aU,cc,ax,ay,aV,aW,d,cd,ce,L,cf,aX,e,cg,ch,aY int32
var r,ci,cj,ck,cl,cm,cn,co,ae,N,cp,az,cq,s,cr,cs int32
var aZ,t,ct,cu,u,cv,cw,cx,cy,cz,cA,af,cB,l,a0,a1 int32
var cC,cD,cE,cF,a2,a3,a4,a5,a6,cG,O,ag,a7,P,Q,a8 int32
var a9,ba,bb,aA,bc,bd,be,bf,v,ah,bg,bh,i,bi,c,n int32
var f,cH,cI,bj,bk,bl,b,w,cJ,cK,cL,cM,cN,cO,cP,ai int32
var R,cQ,aB,cR,x,cS,cT,bm,y,cU,cV,z,cW,cX,cY,cZ int32
var c0,c1,aj,c2,o,bn,bo,c3,c4,c5,c6,bp,bq,br,bs,bt int32
var c7,S,j,bu,aC,g,c8,c9,da,db,h,dc,A,dd,de,df int32
var dg,dh,di,dj,ak,T,dk,aD,dl,B,dm,dn,bv,C,do,dp int32
var D,dq,dr,ds,dt,du,dv,al,dw,p,bw,bx,dx,dy,dz,dA int32
var by,bz,bA,bB,bC,dB,U,am,bD,V,bE,bF,bG,k,E,dC int32
var dD,dE,dF,dG,dH,dI,an,W,dJ,aE,dK,F,dL,dM,bH,G int32
var dN,dO,H,dP,dQ,dR,dS,dT,dU,ao,dV,q,bI,bJ,dW,dX int32
var dY,dZ,bK,bL,bM,bN,bO,d0,X,aF,ap,Y,bP,bQ,bR,aG int32
var I,aH,bS,Z,aI,bT,aq,d1,J,d2,bU,bV,K,ar,d3,bW int32
var aa,d4,ab,as,d5,aJ,aK,bX,at,bY,d6,aL,bZ,d7,d8,aM int32
var aN,b0,au,d9,b1,ea,eb,b2,b3,b4,aO,ec,ed,aP,ee,b5 int32
var aQ,b6,aR,b7,ef,b8,eg,eh,b9,ca,cb,av,aw,ei,ej,ek int32
var aS,ac,aT,ad int32
_,_,_=cd,c8,ei
aU=0
if l2!=0{goto G
}
cc=int32(*_u16(a,uint32(l0)+8))
ax=aU
H:ay=ax+2
aV=int32(*_u16(a,uint32(l1+ax)))
if aV==0{goto I
}
if uint32(aV)<uint32(cc){ax=ay
goto H
}
I:aW=l1+ay
d=aW-2
if l3==0{goto w
}
if ay==2{goto w
}
cd=Fn34550(m,l3,l1,d,l4)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
w:L=0
cf= *_i32(a,uint32(l4))
if L<cf{ad=d
goto b
}
if uint32(d)<=uint32(l1){P=l1
Q=L
goto g
}
aX=aW-4
e=int32(*_u16(a,uint32(aX)))
cg=int32(*_u16(a,uint32(l0)+4))
if uint32(e)<uint32(cg){goto J
}
ch= *_i32(a,uint32(l0)+40)
aY=int32(*_u8(a,uint32(ch+int32(uint32(e)>>8))))
if aY==0{goto K
}
if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&aY==0{P=d
Q=L
goto g
}
if e&-1024!=55296{goto L
}
az=1
cq=int32(*_u16(a,uint32(l0)+22))
if uint32(az)<uint32(cq){l=az
goto h
}
s=az
M:cr=int32(*_u16(a,uint32(l0)+30))
if uint32(cr)<=uint32(s){O=0
goto c
}
cs=int32(*_u16(a,uint32(l0)+26))
if uint32(cs)<=uint32(s){l=s
goto h
}
aZ=s&6
if 3<=uint32(aZ){goto N
}
ag=int32(uint32(aZ)>>1)
x:if 1<uint32(ag){goto O
}
a7=d
P:P=a7
Q=ag
g:a8=0
a9=int32(*_u16(a,uint32(d)))
if a9==a8{bd=d
goto Q
}
ba=d
bb=a9
R:if bb==0{goto S
}
aA=ba+2
bc=int32(*_u16(a,uint32(aA)))
if bc!=a8{ba=aA
bb=bc
goto R
}
bd=aA
Q:be=bd
T:bf=P
v=be
ah=d
bg=Q
U:if v==ah{ad=ah
goto b
}
bh=bf
i=ah
bi=bg
V:c=i
n=bi
W:f=int32(*_u16(a,uint32(c)))
cH=int32(*_u16(a,uint32(l0)+8))
if uint32(f)<uint32(cH){goto X
}
cI= *_i32(a,uint32(l0)+40)
bj=int32(*_u8(a,uint32(cI+int32(uint32(f)>>8))))
if bj!=0{goto Y
}
Z:aC=0
g=c+2
y:if g!=v{c=g
n=aC
goto W
}
if l3==0{goto aa
}
if g==i{goto ab
}
c8=Fn34550(m,l3,i,g,l4)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
return g
b:return ad
G:bf=l1
v=l2
ah=l1
bg=aU
goto U
a:return 0
J:P=d
Q=L
goto g
K:P=d
Q=L
goto g
c:ag=O
goto x
h:a0=0
a1=l&65535
cC=int32(*_u16(a,uint32(l0)+10))
if uint32(a1)<=uint32(cC){O=a0
goto c
}
cD=int32(*_u16(a,uint32(l0)+12))
if a1==cD|1{O=a0
goto c
}
cE= *_i32(a,uint32(l0)+36)
cF=int32(*_u16(a,uint32(l0)+22))
a2=int32(*_u16(a,uint32(l0)+26))
if uint32(l&65535)<uint32(a2){goto ac
}
a3=cF+(l-a2)
ad:a4=cE+a3&65534
a5=int32(*_u16(a,uint32(a4)))
a6=int32(uint32(a5)>>8)
if a5&128==0{O=a6
goto c
}
cG=int32(*_u8(a,uint32(a4-1)))
O=cG<<8|a6
goto c
L:r= *_i32(a,uint32(l0)+32)
ci= *_i32(a,uint32(r)+4)
if uint32(e)<=65535{goto ae
}
if uint32(e)<=1114111{goto af
}
co= *_i32(a,uint32(r)+12)
ae=co-1
l:N=int32(*_u16(a,uint32(ci+ae<<1)))
cp=int32(*_u16(a,uint32(l0)+22))
if uint32(N)<uint32(cp){l=N
goto h
}
if uint32(N)<64512{s=N
goto M
}
ag=int32(uint32(N)>>1)&255*257
goto x
ae:cj= *_i32(a,uint32(r))
ck=int32(*_u16(a,uint32(cj+int32(uint32(e)>>5)&134217726)))
ae=ck+e&63
goto l
af:cl= *_i32(a,uint32(r)+16)
if!(cl<=e){cn=Fn35190(m,r,e)
a=m.M
ae=cn
goto l
}
cm= *_i32(a,uint32(r)+12)
ae=cm-2
goto l
N:t= *_i32(a,uint32(l0)+32)
ct= *_i32(a,uint32(t)+4)
cu=int32(*_u16(a,uint32(l0)+24))
u=e+int32(uint32(s)>>3)-cu
if uint32(u)<=65535{goto ag
}
if uint32(u)<=1114111{goto ah
}
cA= *_i32(a,uint32(t)+12)
af=cA-1
m:cB=int32(*_u16(a,uint32(ct+af<<1)))
l=cB
goto h
ag:cv= *_i32(a,uint32(t))
cw=int32(*_u16(a,uint32(cv+int32(uint32(u)>>5)&134217726)))
af=cw+u&63
goto m
ah:cx= *_i32(a,uint32(t)+16)
if!(cx<=u){cz=Fn35190(m,t,u)
a=m.M
af=cz
goto m
}
cy= *_i32(a,uint32(t)+12)
af=cy-2
goto m
ac:a3=l
goto ad
O:a7=aX
goto P
S:be=0
goto T
ai:ad=ac
goto b
aj:if c==i{goto ak
}
if l3==0{goto z
}
da=Fn34550(m,l3,i,c,l4)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da!=0{goto z
}
return c
X:aC=f^ -1
g=c+2
goto y
al:if f&64512!=55296{b=f
goto n
}
bk=c+2
if bk==v{b=f
goto n
}
bl=int32(*_u16(a,uint32(bk)))
if bl&64512!=56320{b=f
goto n
}
b=f<<10+bl-56613888
n:if b&-1024!=55296{goto am
}
aB=1
cR=int32(*_u16(a,uint32(l0)+22))
if uint32(aB)<uint32(cR){o=aB
goto i
}
x=aB
an:cS=int32(*_u16(a,uint32(l0)+30))
if uint32(cS)<=uint32(x){S=0
goto d
}
cT=int32(*_u16(a,uint32(l0)+26))
if uint32(cT)<=uint32(x){o=x
goto i
}
bm=x&6
if 3<=uint32(bm){goto ao
}
j=int32(uint32(bm)>>1)
A:if 255<uint32(j){goto aj
}
if uint32(b)<65536{goto ap
}
bu=4
aq:aC=j
g=c+bu
goto y
Y:if int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&bj!=0{goto al
}
goto Z
d:j=S
goto A
i:bn=0
bo=o&65535
c3=int32(*_u16(a,uint32(l0)+10))
if uint32(bo)<=uint32(c3){S=bn
goto d
}
c4=int32(*_u16(a,uint32(l0)+12))
if bo==c4|1{S=bn
goto d
}
c5= *_i32(a,uint32(l0)+36)
c6=int32(*_u16(a,uint32(l0)+22))
bp=int32(*_u16(a,uint32(l0)+26))
if uint32(o&65535)<uint32(bp){goto ar
}
bq=c6+(o-bp)
as:br=c5+bq&65534
bs=int32(*_u16(a,uint32(br)))
bt=int32(uint32(bs)>>8)
if bs&128==0{S=bt
goto d
}
c7=int32(*_u8(a,uint32(br-1)))
S=c7<<8|bt
goto d
am:w= *_i32(a,uint32(l0)+32)
cJ= *_i32(a,uint32(w)+4)
if uint32(b)<=65535{goto at
}
if uint32(b)<=1114111{goto au
}
cP= *_i32(a,uint32(w)+12)
ai=cP-1
o:R=int32(*_u16(a,uint32(cJ+ai<<1)))
cQ=int32(*_u16(a,uint32(l0)+22))
if uint32(R)<uint32(cQ){o=R
goto i
}
if uint32(R)<64512{x=R
goto an
}
j=int32(uint32(R)>>1)&255*257
goto A
at:cK= *_i32(a,uint32(w))
cL=int32(*_u16(a,uint32(cK+int32(uint32(b)>>5)&134217726)))
ai=cL+b&63
goto o
au:cM= *_i32(a,uint32(w)+16)
if!(cM<=b){cO=Fn35190(m,w,b)
a=m.M
ai=cO
goto o
}
cN= *_i32(a,uint32(w)+12)
ai=cN-2
goto o
ao:y= *_i32(a,uint32(l0)+32)
cU= *_i32(a,uint32(y)+4)
cV=int32(*_u16(a,uint32(l0)+24))
z=b+int32(uint32(x)>>3)-cV
if uint32(z)<=65535{goto av
}
if uint32(z)<=1114111{goto aw
}
c1= *_i32(a,uint32(y)+12)
aj=c1-1
p:c2=int32(*_u16(a,uint32(cU+aj<<1)))
o=c2
goto i
av:cW= *_i32(a,uint32(y))
cX=int32(*_u16(a,uint32(cW+int32(uint32(z)>>5)&134217726)))
aj=cX+z&63
goto p
aw:cY= *_i32(a,uint32(y)+16)
if!(cY<=z){c0=Fn35190(m,y,z)
a=m.M
aj=c0
goto p
}
cZ= *_i32(a,uint32(y)+12)
aj=cZ-2
goto p
ar:bq=o
goto as
ap:bu=2
goto aq
aa:return g
ab:return g
q:if uint32(b)<65536{goto ax
}
bS=4
ay:Z=c+bS
if uint32(aG&255)<=uint32(int32(uint32(j)>>8)){goto az
}
if l3==0{goto aA
}
aQ=aH-I
b6= *_i32(a,uint32(l3)+16)
aR= *_i32(a,uint32(l3)+8)
if aQ<b6-aR{goto aB
}
*_i32(a,uint32(l3)+16)=aR
b8= *_i32(a,uint32(l3)+4)
eg= *_i32(a,uint32(b8)+12)
eh=int32(*_u8(a,uint32(b8)+4))
if eh&2!=0{goto aC
}
b9=eg
aD:ca=aR
cb=b9
aE:av=0
*_u8(a,uint32(l3)+24)=uint8(av)
*_i32(a,uint32(l3)+20)=cb
*_i32(a,uint32(l3)+12)=ca
aw=Fn34575(m,l0,Z,v)
a=m.M
ei=Fn34563(m,l0,I,aw,av,av,l3,l4)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(l4))
if 0<ek{ad=aw
goto b
}
aS=aw
ac=aw
aT=av
B:if v!=ac{bh=aS
i=ac
bi=aT
goto V
}
goto ai
ak:aG=n
I=bh
aH=i
goto q
z:if n<0{goto aF
}
V=c-2
bE=int32(*_u16(a,uint32(V)))
if bE&64512!=56320{ap=V
Y=n
goto r
}
if uint32(V)<=uint32(i){ap=V
Y=n
goto r
}
bF=c-4
bG=int32(*_u16(a,uint32(bF)))
if bG&64512!=55296{ap=V
Y=n
goto r
}
k=bE+bG<<10-56613888
if k&-1024!=55296{goto aG
}
aE=1
dK=int32(*_u16(a,uint32(l0)+22))
if uint32(aE)<uint32(dK){q=aE
goto j
}
F=aE
aH:dL=int32(*_u16(a,uint32(l0)+30))
if uint32(dL)<=uint32(F){X=0
goto e
}
dM=int32(*_u16(a,uint32(l0)+26))
if uint32(dM)<=uint32(F){q=F
goto j
}
bH=F&6
if 3<=uint32(bH){goto aI
}
aF=int32(uint32(bH)>>1)
C:ap=bF
Y=aF
r:if 1<uint32(Y){goto aJ
}
bP=c
aK:bQ=Y
bR=bP
aL:aG=bQ
I=bR
aH=c
goto q
aF:h=n^ -1
dc=int32(*_u16(a,uint32(l0)+4))
if uint32(h)<uint32(dc){aG=0
I=c
aH=c
goto q
}
if h&-1024!=55296{goto aM
}
aD=1
dl=int32(*_u16(a,uint32(l0)+22))
if uint32(aD)<uint32(dl){p=aD
goto k
}
B=aD
aN:dm=int32(*_u16(a,uint32(l0)+30))
if uint32(dm)<=uint32(B){U=0
goto f
}
dn=int32(*_u16(a,uint32(l0)+26))
if uint32(dn)<=uint32(B){p=B
goto k
}
bv=B&6
if 3<=uint32(bv){goto aO
}
am=int32(uint32(bv)>>1)
D:if 1<uint32(am){goto aP
}
bD=0
aQ:bQ=am
bR=c+bD
goto aL
f:am=U
goto D
k:bw=0
bx=p&65535
dx=int32(*_u16(a,uint32(l0)+10))
if uint32(bx)<=uint32(dx){U=bw
goto f
}
dy=int32(*_u16(a,uint32(l0)+12))
if bx==dy|1{U=bw
goto f
}
dz= *_i32(a,uint32(l0)+36)
dA=int32(*_u16(a,uint32(l0)+22))
by=int32(*_u16(a,uint32(l0)+26))
if uint32(p&65535)<uint32(by){goto aR
}
bz=dA+(p-by)
aS:bA=dz+bz&65534
bB=int32(*_u16(a,uint32(bA)))
bC=int32(uint32(bB)>>8)
if bB&128==0{U=bC
goto f
}
dB=int32(*_u8(a,uint32(bA-1)))
U=dB<<8|bC
goto f
aM:A= *_i32(a,uint32(l0)+32)
dd= *_i32(a,uint32(A)+4)
if uint32(h)<=65535{goto aT
}
if uint32(h)<=1114111{goto aU
}
dj= *_i32(a,uint32(A)+12)
ak=dj-1
s:T=int32(*_u16(a,uint32(dd+ak<<1)))
dk=int32(*_u16(a,uint32(l0)+22))
if uint32(T)<uint32(dk){p=T
goto k
}
if uint32(T)<64512{B=T
goto aN
}
am=int32(uint32(T)>>1)&255*257
goto D
aT:de= *_i32(a,uint32(A))
df=int32(*_u16(a,uint32(de+int32(uint32(h)>>5)&134217726)))
ak=df+h&63
goto s
aU:dg= *_i32(a,uint32(A)+16)
if!(dg<=h){di=Fn35190(m,A,h)
a=m.M
ak=di
goto s
}
dh= *_i32(a,uint32(A)+12)
ak=dh-2
goto s
aO:C= *_i32(a,uint32(l0)+32)
do= *_i32(a,uint32(C)+4)
dp=int32(*_u16(a,uint32(l0)+24))
D=h+int32(uint32(B)>>3)-dp
if uint32(D)<=65535{goto aV
}
if uint32(D)<=1114111{goto aW
}
dv= *_i32(a,uint32(C)+12)
al=dv-1
t:dw=int32(*_u16(a,uint32(do+al<<1)))
p=dw
goto k
aV:dq= *_i32(a,uint32(C))
dr=int32(*_u16(a,uint32(dq+int32(uint32(D)>>5)&134217726)))
al=dr+D&63
goto t
aW:ds= *_i32(a,uint32(C)+16)
if!(ds<=D){du=Fn35190(m,C,D)
a=m.M
al=du
goto t
}
dt= *_i32(a,uint32(C)+12)
al=dt-2
goto t
aR:bz=p
goto aS
aP:bD= -2
goto aQ
e:aF=X
goto C
j:bI=0
bJ=q&65535
dW=int32(*_u16(a,uint32(l0)+10))
if uint32(bJ)<=uint32(dW){X=bI
goto e
}
dX=int32(*_u16(a,uint32(l0)+12))
if bJ==dX|1{X=bI
goto e
}
dY= *_i32(a,uint32(l0)+36)
dZ=int32(*_u16(a,uint32(l0)+22))
bK=int32(*_u16(a,uint32(l0)+26))
if uint32(q&65535)<uint32(bK){goto aX
}
bL=dZ+(q-bK)
aY:bM=dY+bL&65534
bN=int32(*_u16(a,uint32(bM)))
bO=int32(uint32(bN)>>8)
if bN&128==0{X=bO
goto e
}
d0=int32(*_u8(a,uint32(bM-1)))
X=d0<<8|bO
goto e
aG:E= *_i32(a,uint32(l0)+32)
dC= *_i32(a,uint32(E)+4)
if uint32(k)<=65535{goto aZ
}
if uint32(k)<=1114111{goto a0
}
dI= *_i32(a,uint32(E)+12)
an=dI-1
u:W=int32(*_u16(a,uint32(dC+an<<1)))
dJ=int32(*_u16(a,uint32(l0)+22))
if uint32(W)<uint32(dJ){q=W
goto j
}
if uint32(W)<64512{F=W
goto aH
}
aF=int32(uint32(W)>>1)&255*257
goto C
aZ:dD= *_i32(a,uint32(E))
dE=int32(*_u16(a,uint32(dD+int32(uint32(k)>>5)&134217726)))
an=dE+k&63
goto u
a0:dF= *_i32(a,uint32(E)+16)
if!(dF<=k){dH=Fn35190(m,E,k)
a=m.M
an=dH
goto u
}
dG= *_i32(a,uint32(E)+12)
an=dG-2
goto u
aI:G= *_i32(a,uint32(l0)+32)
dN= *_i32(a,uint32(G)+4)
dO=int32(*_u16(a,uint32(l0)+24))
H=k+int32(uint32(F)>>3)-dO
if uint32(H)<=65535{goto a1
}
if uint32(H)<=1114111{goto a2
}
dU= *_i32(a,uint32(G)+12)
ao=dU-1
v:dV=int32(*_u16(a,uint32(dN+ao<<1)))
q=dV
goto j
a1:dP= *_i32(a,uint32(G))
dQ=int32(*_u16(a,uint32(dP+int32(uint32(H)>>5)&134217726)))
ao=dQ+H&63
goto v
a2:dR= *_i32(a,uint32(G)+16)
if!(dR<=H){dT=Fn35190(m,G,H)
a=m.M
ao=dT
goto v
}
dS= *_i32(a,uint32(G)+12)
ao=dS-2
goto v
aX:bL=q
goto aY
aJ:bP=ap
goto aK
ax:bS=2
goto ay
az:if j&254!=0{goto a3
}
aI=Z
a4:if l3==0{goto a5
}
bT= *_i32(a,uint32(l3)+20)
if uint32(b)<65536{goto a6
}
aq=2
a7:if bT<aq{goto a8
}
b3=bT
a9: *_i32(a,uint32(l3)+20)=b3-aq
if uint32(b)<=65535{goto ba
}
aO= *_i32(a,uint32(l3)+16)
ec=b&1023|56320
*_u16(a,uint32(aO)+2)=uint16(ec)
ed=int32(uint32(b)>>10)-10304
*_u16(a,uint32(aO))=uint16(ed)
aP=aO+4
bb: *_i32(a,uint32(l3)+16)=aP
*_i32(a,uint32(l3)+12)=aP
ee=0
*_u8(a,uint32(l3)+24)=uint8(ee)
b5=1
bc:if b5==0{ad=Z
goto b
}
aS=aI
ac=Z
aT=j
goto B
a3:aI=I
goto a4
a5:aS=aI
ac=Z
aT=j
goto B
a6:aq=1
goto a7
a8:d1= *_i32(a,uint32(l3)+12)
J= *_i32(a,uint32(l3)+4)
d2= *_i32(a,uint32(l3)+16)
bU= *_i32(a,uint32(l3)+8)
bV=d2-bU
K=bV>>1
if K< -1{goto E
}
ar=int32(*_u16(a,uint32(J)+4))
if ar&16==0{goto E
}
d3= *_i32(a,uint32(J)+12)
bW=ar&2
if bW!=0{goto bd
}
aa=d3
be:if K== -1{goto bf
}
if K<aa{goto bg
}
bX=aa
bh:at=bX
bi:if at<=1023{goto bj
}
*_i32(a,uint32(J)+8)=at
bY=ar| -32
bk:d6=bY&65519
*_u16(a,uint32(J)+4)=uint16(d6)
E:aL= *_i32(a,uint32(l3)+4)
bZ=aq+K
d7= *_i32(a,uint32(aL)+12)
d8=int32(*_u16(a,uint32(aL)+4))
if d8&2!=0{goto bl
}
aM=d7<<1
bm:if aM<bZ{goto bn
}
aN=aM
bo:if aN<=256{goto bp
}
b0=aN
bq:au=Fn35525(m,aL,b0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(l3)+8)=au
if au==0{goto br
}
*_i32(a,uint32(l3)+16)=au+bV
*_i32(a,uint32(l3)+12)=au+(d1-bU)
b1= *_i32(a,uint32(l3)+4)
ea= *_i32(a,uint32(b1)+12)
eb=int32(*_u8(a,uint32(b1)+4))
if eb&2!=0{goto bs
}
b2=ea
bt:b3=b2-K
goto a9
bd:aa=29
goto be
bf:d4= *_i32(a,uint32(J)+16)
if bW!=0{goto bu
}
ab=d4
bv:if aa<=0{aK=ab
goto F
}
as=ab
bw:d5=int32(*_u16(a,uint32(as)))
if d5==0{aK=as
goto F
}
aJ=as+2
if uint32(aJ)<uint32(ab+aa<<1){as=aJ
goto bw
}
aK=aJ
F:at=(aK-ab)>>1
goto bi
bu:ab=J+6
goto bv
bg:bX=K
goto bh
bj:bY=ar&31|at<<5
goto bk
bl:aM=58
goto bm
bn:aN=bZ
goto bo
bp:b0=256
goto bq
br: *_i32(a,uint32(l4))=7
b5=0
goto bc
bs:b2=29
goto bt
ba:b4= *_i32(a,uint32(l3)+16)
*_u16(a,uint32(b4))=uint16(b)
aP=b4+2
goto bb
aA:return I
aB:b7=b6-aQ
*_i32(a,uint32(l3)+16)=b7
ef= *_i32(a,uint32(l3)+20)
ca=b7
cb=ef+aQ>>1
goto aE
aC:b9=29
goto aD
}
func Fn34611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,ab,c,ac,p,ad,ae,e,af,k,ag,b,ah,z,ai,A int32
var aj,ak,al,am,an,B,ao,ap,C,aq,D,E,ar,F,h,as int32
var G,at,au,av,aw,ax,ay,az,aA,H,I,aB,aC,aD,aE,aF int32
var aG,J,K,aH,aI,aJ,aK,L,aL,aM,aN,aO,aP,N,aQ,aR int32
var d,f,q,aS,aT,O,aU,aV,aW,aX,aY,aZ,a0,a1,P,a2 int32
var r,Q,l,R,S,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,T,U,V,s,bh,t,u,bi,W,v,X,bj,bk int32
var bl,bm,bn,bo,bp,Y,bq,Z,n,o,br,bs,bt,bu,aa,bv int32
var bw,bx,i,w,by,bz,j int32
var x,y,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int64
_=bn
g=0
ab=m.G0
c=ab-544
m.G0=c
ac= *_i32(a,uint32(l6))
if g<ac{j=g
goto b
}
if l3-l2<4{j=g
goto b
}
p=0
*_i32(a,uint32(c)+376)=p
x=4294967295
*_i64(a,uint32(c)+368)=x
y=0
*_i64(a,uint32(c)+360)=y
*_i32(a,uint32(c)+196)=p
*_i64(a,uint32(c)+188)=x
*_i64(a,uint32(c)+180)=y
*_i32(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=x
*_i64(a,uint32(c))=y
Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l6))
if 0<ae{i=g
goto e
}
e=g
m:bA=Fn35792(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=base.I32_wrap_i64(bA)
if l3<=k{i=e
goto e
}
ag=base.I32_rem_u_s(e,int32(3))
b=c+ag*180
ah= *_i32(a,uint32(l0)+612)
z=Fn34605(m,b,l1,ah,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if z==1{goto n
}
if z<2{goto o
}
C=e+1
bB=Fn35792(m,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if base.I64_extend_i32_s(l3)<=bB{goto c
}
D=20
E=3
ar=base.I32_rem_u_s(C,E)
F=180
h=c+ar*F
as=base.I32_rem_u_s(e+2,E)
G=c+as*F
p:at= *_i32(a,uint32(l0)+612)
au=Fn34605(m,h,l1,at,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<=0{goto f
}
aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aw
bC=Fn35792(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l3<=base.I32_wrap_i64(bC){goto c
}
ay= *_i32(a,uint32(l0)+612)
az=Fn34605(m,G,l1,ay,l3)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto q
}
r:H= *_i32(a,uint32(h)+16)
if H<=0{goto f
}
I=H-1
*_i32(a,uint32(h)+16)=I
aB= *_i32(a,uint32(h+D+I<<2))
aC= *_i32(a,uint32(h)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aB+aC))
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+612)
aF=Fn34605(m,G,l1,aE,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto r
}
q:aK= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aK
c:L=b+20
aL= *_i32(a,uint32(b)+12)
aM= *_i32(a,uint32(L+aL<<2))
aN= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aM+aN))
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+12)
N=aP<<2
aQ= *_i32(a,uint32(L+N))
aR= *_i32(a,uint32(N+b+100))
d=aQ
f=C
q=aR
g:bD=Fn35792(m,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 2<q{goto d
}
if l3<=base.I32_wrap_i64(bD){goto d
}
aT=base.I32_rem_u_s(f,int32(3))
O=c+aT*180
aU= *_i32(a,uint32(l0)+612)
aV=Fn34605(m,O,l1,aU,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 0<aV{goto h
}
if d!=0{goto s
}
t:bE=Fn35792(m,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35789(m,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=base.I32_rem_u_s(f+1,int32(3))
P=d+k
bF=Fn35792(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
r=base.I32_wrap_i64(bF)-base.I32_wrap_i64(bE)
Q=l3-(P+r)
if Q<=0{s=r
goto i
}
l=r
R=aZ
S=Q
u:a3=Fn35795(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn35425(m,l0+156,R)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto j
}
a7=Fn35425(m,l0+308,a3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto j
}
a9= *_i32(a,uint32(l0)+612)
ba=Fn34605(m,c+a1*180,l1,a9,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn35793(m,l1,base.I64_extend_i32_s(l+P))
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if 0<ba{s=l
goto i
}
j:bG=Fn35792(m,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn35789(m,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bH=Fn35792(m,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
T=base.I32_wrap_i64(bH)-base.I32_wrap_i64(bG)
U=T+l
V=S-T
if 0<V{l=U
R=be
S=V
goto u
}
s=U
i:t=f+base.B2i32(d<=0)
u=s+d
v:bI=Fn35792(m,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
W=base.I32_wrap_i64(bI)
if l3<=W{n=u
goto k
}
v=u
X=W
w:bj=Fn35795(m,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn35425(m,l0+460,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{n=v
goto k
}
bn=Fn35789(m,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bJ=Fn35792(m,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Y=base.I32_wrap_i64(bJ)+(v-X)
bK=Fn35792(m,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Z=base.I32_wrap_i64(bK)
if Z<l3{v=Y
X=Z
goto w
}
n=Y
k:if n<=0{goto l
}
o= *_i32(a,uint32(l4)+4)
if-1<=o{goto x
}
y:bs=Fn35902(m,l4,o+1,l6)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto l
}
bu= *_i32(a,uint32(l4)+4)
aa=bu
z:bv= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(bv+aa<<2))=n+k
bw= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=bw+1
l:bx= *_i32(a,uint32(l6))
if bx<=0{e=t
goto m
}
i=t
e:w= *_i32(a,uint32(l4)+4)
if 0<w{goto A
}
if 0<l3{j=i
goto b
}
B:j=i-1
b:m.G0=c+544
return j
a:return 0
n:A=b+20
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(A+aj<<2))
al= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(ak+al))
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+12)
B=an<<2
ao= *_i32(a,uint32(A+B))
ap= *_i32(a,uint32(B+b+100))
d=ao
f=e+1
q=ap
goto g
o:d=0
f=e
q=0
goto g
f:J= *_i32(a,uint32(b)+16)
if J<=0{goto c
}
K=J-1
*_i32(a,uint32(b)+16)=K
aH= *_i32(a,uint32(b+D+K<<2))
aI= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aH+aI))
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto p
d:t=f
u=d
goto v
h:Fn35793(m,l1,base.I64_extend_i32_s(d+k))
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto d
s:aX= *_i32(a,uint32(O)+4)
if 2<aX{goto h
}
goto t
x:br= *_i32(a,uint32(l4)+8)
if o<br{aa=o
goto z
}
goto y
A:by= *_i32(a,uint32(l4)+16)
bz= *_i32(a,uint32(by+w<<2-4))
if bz<l3{j=i
goto b
}
*_i32(a,uint32(l4)+4)=w-1
goto B
}
func Fn34911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,V,W,t,X,u,Y,Z,aa,g,h,v,f,d,b,ab int32
var ac,ad,w,ae,af,i,n,ag,o,c,ah,ai,x,aj,ak,al int32
var j,p,am,q,y,z,A,B,C,r,l,D,E,F,G,H int32
var I,J,K,an,L,ao,ap,s,N,O,P,Q,R,aq,S,ar int32
var as,k,T,e,at int32
U=m.G0
V=m.G4
if U-V<65536{goto l
}
W=m.G0
m.G0=W-32
t=0
*_i32(a,uint32(l3))=t
if uint32(l0)<=55295{goto m
}
if uint32(l0)<=65535{goto n
}
if 1114111<uint32(l0){g=3596
goto c
}
if 919551<uint32(l0){g=13540
goto c
}
Z=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[87])))
aa=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+Z<<1)+uint32(_consts[88])))
g=l0&31+aa<<2
c:h=int32(*_u16(a,uint32(g<<1)+uint32(_consts[88])))
if h&8==0{goto o
}
v=int32(uint32(h)>>3)&8190
f=v+26021906
d=int32(*_u16(a,uint32(v)+uint32(_consts[89])))
if d&16384!=0{goto p
}
if d&128==0{goto a
}
B=int32(*_u8(a,uint32(d&127)+uint32(_consts[90])))
C=2
if d&256!=0{goto q
}
r=f+B<<1
r:l=int32(*_u16(a,uint32(r)))
D=int32(uint32(l)>>8)
if l5!=0{goto s
}
E=int32(uint32(l)>>12)
t:F=E&15
if F==0{goto a
}
G=15
if l5!=0{goto u
}
H=D&G
v: *_i32(a,uint32(l3))=r+l&G<<1+int32(uint32(l)>>3)&30+H<<1+2
e=F
b:at=m.G0
m.G0=at+32
return e
l:base.Wasm_trap_unreachable()
for{}
h:e=0
goto b
d:if k==l0{goto w
}
T=t
x:e=T^k
goto b
m:X=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[88])))
g=l0&31+X<<2
goto c
n:if uint32(l0)<56320{goto y
}
u=0
z:Y=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[88])))
g=l0&31+Y<<2
goto c
y:u=640
goto z
o:if h&3!=1{k=l0
goto d
}
k=l0+base.I32_extend16_s(h)>>7
goto d
a:I=3
if h&I!=1{goto i
}
if d&16==0{goto i
}
J=int32(*_u8(a,uint32(d&15)+uint32(_consts[90])))
K=0
if d&256==K{goto A
}
L=f+J<<2
ao=int32(*_u16(a,uint32(L)))
ap=int32(*_u16(a,uint32(L)+2))
s=ao<<16|ap
B:if d&1024!=0{goto C
}
N=s
D:e=N+l0
goto b
p:if l0!=105{goto E
}
if l4==2{e=304
goto b
}
E:if l0!=775{goto g
}
if l4!=3{goto g
}
if l1==0{goto a
}
b=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,l2,-1)
a=m.M
ab=m.ExcPending
if ab!=0{goto j
}
if b<0{goto a
}
if 55296<=uint32(b){goto F
}
af=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[88])))
i=b&31+af<<2
e:n=int32(*_u16(a,uint32(i<<1)+uint32(_consts[88])))
if n&8!=0{goto G
}
o=n&96
H:if o==32{goto h
}
if o!=96{goto a
}
I:c=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,l2,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto j
}
if c<0{goto g
}
if uint32(c)<=55295{goto J
}
if uint32(c)<=65535{goto K
}
if 1114111<uint32(c){j=3596
goto f
}
if 919551<uint32(c){j=13540
goto f
}
ak=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[87])))
al=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+ak<<1)+uint32(_consts[88])))
j=c&31+al<<2
f:p=int32(*_u16(a,uint32(j<<1)+uint32(_consts[88])))
if p&8==0{goto L
}
am=int32(*_u16(a,uint32(int32(uint32(p)>>3)&8190)+uint32(_consts[89])))
q=int32(uint32(am)>>7)&96
M:if q==96{goto I
}
if q==32{goto h
}
g:if l0!=1415{goto a
}
if l5!=0{goto N
}
y=26053094
O:if l5!=0{goto P
}
z=26053106
Q:if l4==6{goto R
}
A=z
S: *_i32(a,uint32(l3))=A
e=2
goto b
j:return 0
F:if 65536<=uint32(b){goto T
}
if uint32(b)<56320{goto U
}
w=0
V:ae=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+w)+uint32(_consts[88])))
i=b&31+ae<<2
goto e
T:if 1114111<uint32(b){i=3596
goto e
}
if 919551<uint32(b){i=13540
goto e
}
ac=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[87])))
ad=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+ac<<1)+uint32(_consts[88])))
i=b&31+ad<<2
goto e
U:w=640
goto V
G:ag=int32(*_u16(a,uint32(int32(uint32(n)>>3)&8190)+uint32(_consts[89])))
o=int32(uint32(ag)>>7)&96
goto H
J:ai=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[88])))
j=c&31+ai<<2
goto f
K:if uint32(c)<56320{goto W
}
x=0
X:aj=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+x)+uint32(_consts[88])))
j=c&31+aj<<2
goto f
W:x=640
goto X
L:q=p&96
goto M
N:y=26053088
goto O
P:z=26053100
goto Q
R:A=y
goto S
q:r=f+B<<(uint(C)%32)+C
goto r
s:E=D
goto t
u:H=0
goto v
i:if d&8!=0{goto Y
}
O=1
Z:if O==0{P=I
goto k
}
if d&4!=0{P=2
goto k
}
e=l0^ -1
goto b
A:an=int32(*_u16(a,uint32(f+J<<1)))
s=an
goto B
C:N=K-s
goto D
k:Q= -1
R=int32(*_u8(a,uint32(int32(int64(Q<<(uint(P)%32))^int64(Q))&d)+uint32(_consts[90])))
if d&256==0{goto aa
}
S=f+R<<2
ar=int32(*_u16(a,uint32(S)))
as=int32(*_u16(a,uint32(S)+2))
k=ar<<16|as
goto d
Y:O=l5
goto Z
aa:aq=int32(*_u16(a,uint32(f+R<<1)))
k=aq
goto d
w:T= -1
goto x
}
func Fn35431(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var T,aL,aM,aN,f,U,r,x,V,y,aO,aP,aQ,aR,z,aS int32
var A,i,aT,W,s,X,Y,B,aU,t,u,Z,j,aa,ab,ac int32
var aV,aW,aX,ad,aY,ae,aZ,C,k,d,D,a0,a1,a2,b,g int32
var af,a3,ag,ah,ai,aj,ak,E,al,a4,am,a5,F,a6,an,e int32
var l,ao,n,v,G,a7,a8,a9,ba,bb,H,ap,bc,aq,bd,ar int32
var as,at,o,I,J,K,L,au,be,bf,bg,bh,bi,N,av,bj int32
var aw,bk,ax,O,ay,c,az,aA,bl,aB,aC,w,h,aD,aE,bm int32
var p,bn,aF,P,bo,bp,aG,bq,br,bs,bt,bu,aH,aI,Q,bv int32
var bw,bx,by,bz,bA,bB,bC,aJ,aK,bD,bE,bF,bG,bH,bI,R int32
var S,q,bJ int32
_=aU
T=0
aL=m.G0
aM=m.G4
if aL-aM<65536{goto p
}
aN=m.G0
m.G0=aN-32
f= *_i32(a,uint32(l2))
if l3==f{goto q
}
ac= *_i32(a,uint32(l0)+44)
if ac==0{goto c
}
aV= *_i32(a,uint32(ac)+4)
if aV==0{goto c
}
aW= *_i32(a,uint32(l1))
aX= *_i32(a,uint32(aW)+36)
ad=m.T0[aX].(func(*base.Module,int32,int32)int32)(m,l1,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ae= *_i32(a,uint32(l0)+44)
aZ= *_i32(a,uint32(ae)+4)
if aZ<=0{goto c
}
C=ae
k=0
d=T
r:D=0
if k<D{b=D
goto i
}
a0= *_i32(a,uint32(C)+4)
if a0<=k{b=D
goto i
}
a1= *_i32(a,uint32(C)+12)
a2= *_i32(a,uint32(a1+k<<2))
b=a2
i:g=int32(*_i16(a,uint32(b)+4))
if uint32(g)<32{h=d
goto b
}
af=base.B2i32(l3<=f)
if af==0{goto s
}
ag= *_i32(a,uint32(b)+8)
ah=g>>5
if g<0{goto t
}
ai=ah
u:aj=ah
ak=ag
E=ai-1
v:if g<0{goto w
}
al=aj
x:if uint32(E)<uint32(al){goto y
}
F=65535
z:if base.B2i32(af==0)&base.B2i32(uint32(ad)<uint32(F&65535))!=0{p=d
goto g
}
if F&65535!=ad{h=d
goto b
}
a6= *_i32(a,uint32(b)+8)
an=int32(*_i16(a,uint32(b)+4))
if an<0{goto A
}
e=an>>5
B:l= *_i32(a,uint32(l2))
if l<l3{goto C
}
at=l-l3
if at<e{goto D
}
o=e
E:if o<2{c=o
goto d
}
I=1
J=e-2
K=e<<(uint(I)%32)-4
L=l-I
au=o-I
F:be= *_i32(a,uint32(l1))
bf= *_i32(a,uint32(be)+36)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,l1,L)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+8)
N=int32(*_i16(a,uint32(b)+4))
if N<0{goto G
}
av=N>>5
H:if uint32(J)<uint32(av){goto I
}
ax=65535
J:if bg!=ax&65535{goto j
}
O=1
ay=au-O
if ay!=0{J=J-O
K=K-2
L=L-O
au=ay
goto F
}
c=o
d:if l4==0{goto k
}
az= *_i32(a,uint32(l2))
if f<l3{goto K
}
aA=az-l3
L:if c!=aA{goto k
}
q=1
e:bJ=m.G0
m.G0=bJ+32
return q
p:base.Wasm_trap_unreachable()
for{}
q:U= *_i32(a,uint32(l0)+24)
if U==0{goto M
}
y=U
N:aO= *_i32(a,uint32(y))
aP= *_i32(a,uint32(aO)+8)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,y,65535)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aa=aQ
O:if aa==0{goto P
}
if l4!=0{goto Q
}
ab=2
R:q=ab
goto e
S:z= *_i32(a,uint32(r)+8)
aS= *_i32(a,uint32(z))
if 65535<aS{j=T
goto f
}
A= *_i32(a,uint32(r)+16)
i=A-1
if A<2{j=i
goto f
}
aT= *_i32(a,uint32(z+A<<2-8))
if aT<65536{j=i
goto f
}
W=int32(uint32(i)>>1)
if W==0{j=i
goto f
}
s=W
X=i
Y=0
T:B= *_i32(a,uint32(z+s<<2))
aU=base.B2i32(65535<B)
if 65535<B{goto U
}
t=s
V:if 65535<B{goto W
}
u=X
X:Z=int32(uint32(t+u)>>1)
if t!=Z{s=Z
X=u
Y=t
goto T
}
j=u
f:aa=j&1
goto O
M:r=l0
Y:x= *_i32(a,uint32(r)+48)
if x==0{goto S
}
V= *_i32(a,uint32(x)+28)
if V==0{r=x+4
goto Y
}
y=V
goto N
a:return 0
U:t=Y
goto V
W:u=s
goto X
P:q=0
goto e
Q:ab=1
goto R
c:P= *_i32(a,uint32(l2))
if l3<=P{Q=P
goto l
}
bo= *_i32(a,uint32(l1))
bp= *_i32(a,uint32(bo)+40)
aG=m.T0[bp].(func(*base.Module,int32,int32)int32)(m,l1,P)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(br)+28)
bt=m.T0[bs].(func(*base.Module,int32,int32)int32)(m,l0,aG)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aH= *_i32(a,uint32(l2))
if bt==0{Q=aH
goto l
}
if uint32(aG)<65536{goto Z
}
aI=2
aa: *_i32(a,uint32(l2))=aH+aI
S=2
m:q=S
goto e
ab:if p==0{goto c
}
bn= *_i32(a,uint32(l2))
if f<l3{goto ac
}
aF=0-p
ad: *_i32(a,uint32(l2))=bn+aF
q=2
goto e
g:goto ab
b:aD=k+1
aE= *_i32(a,uint32(l0)+44)
bm= *_i32(a,uint32(aE)+4)
if aD<bm{C=aE
k=aD
d=h
goto r
}
p=h
goto g
s:a3= *_i32(a,uint32(b)+8)
aj=g>>5
ak=a3
E=0
goto v
t:ai=ag
goto u
w:al=ak
goto x
y:a4= *_i32(a,uint32(b)+16)
if g&2!=0{goto ae
}
am=a4
af:a5=int32(*_u16(a,uint32(E<<1+am)))
F=a5
goto z
ae:am=b+6
goto af
A:e=a6
goto B
j:c=0
goto d
C:ao=l3-l
if ao<e{goto ag
}
n=e
ah:if n<2{c=n
goto d
}
v=1
G=2
ai:a7= *_i32(a,uint32(l1))
a8= *_i32(a,uint32(a7)+36)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,l1,v+l)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+8)
H=int32(*_i16(a,uint32(b)+4))
if H<0{goto aj
}
ap=H>>5
ak:if uint32(v)<uint32(ap){goto al
}
ar=65535
am:if a9!=ar&65535{goto j
}
as=v+1
if as!=n{v=as
G=G+2
goto ai
}
c=n
goto d
ag:n=ao
goto ah
aj:ap=bb
goto ak
al:bc= *_i32(a,uint32(b)+16)
if H&2!=0{goto an
}
aq=bc
ao:bd=int32(*_u16(a,uint32(aq+G)))
ar=bd
goto am
an:aq=b+6
goto ao
D:o=at
goto E
G:av=bi
goto H
I:bj= *_i32(a,uint32(b)+16)
if N&2!=0{goto ap
}
aw=bj
aq:bk=int32(*_u16(a,uint32(aw+K)))
ax=bk
goto J
ap:aw=b+6
goto aq
k:bl= *_i32(a,uint32(b)+8)
aB=int32(*_i16(a,uint32(b)+4))
if aB<0{goto ar
}
aC=aB>>5
as:if c!=aC{h=d
goto b
}
if d<c{goto at
}
w=d
au:if l3<=f{goto av
}
if c<d{p=w
goto g
}
h=w
goto b
K:aA=l3-az
goto L
ar:aC=bl
goto as
at:w=c
goto au
av:h=w
goto b
ac:aF=p
goto ad
l:if Q<=l3{goto n
}
bv= *_i32(a,uint32(l1))
bw= *_i32(a,uint32(bv)+40)
bx=m.T0[bw].(func(*base.Module,int32,int32)int32)(m,l1,Q)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0))
bA= *_i32(a,uint32(bz)+28)
bB=m.T0[bA].(func(*base.Module,int32,int32)int32)(m,l0,bx)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{goto n
}
aJ= *_i32(a,uint32(l2))
aK=aJ-1
*_i32(a,uint32(l2))=aK
if aJ<=0{R=2
goto h
}
bD= *_i32(a,uint32(l1))
bE= *_i32(a,uint32(bD)+40)
bF=m.T0[bE].(func(*base.Module,int32,int32)int32)(m,l1,aK)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bH-base.B2i32(65535<uint32(bF))
S=2
goto m
Z:aI=1
goto aa
h:S=R
goto m
n:if l4!=0{goto aw
}
o:R=0
goto h
aw:bI= *_i32(a,uint32(l2))
if bI==l3{R=1
goto h
}
goto o
goto o
}
func Fn35488(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,ap,h,aq,ar,as,w,at,au,av,aw,ax,D,x,j,ay int32
var E,az,aA,F,b,e,aB,G,aC,aD,aE,k,aF,H,aG,aH int32
var l,I,n,J,aI,aJ,aK,aL,aM,aN,K,aO,L,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,y,a0,a1,a2,a3,a4,N,z int32
var o,a5,O,a6,a7,P,c,f,a8,Q,a9,ba,bb,p,bc,R int32
var S,T,U,V,W,bd,be,q,X,r,Y,bf,bg,bh,bi,A int32
var bj,bk,bl,bm,bn,Z,B,s,bo,aa,bp,bq,ab,d,g,br int32
var ac,bs,bt,bu,t,bv,ad,ae,af,ag,ah,bw,ai,C,aj,ak int32
var al,am,bx,by,u,an,v,ao,bz,bA,bB,bC int32
_,_,_,_,_,_,_,_,_,_,_=av,aG,aI,aQ,aV,a2,bd,bf,bl,bx,bz
i=0
ap=m.G0
h=ap-16
m.G0=h
aq= *_i32(a,uint32(l3))
if i<aq{goto a
}
ar= *_i32(a,uint32(l0)+24)
as= *_i32(a,uint32(l0)+48)
if ar|as!=0{goto a
}
switch l1-28672{case 0:goto l
case 1:goto m
default:}
if l1==8192{goto n
}
if uint32(l1)<=75{goto o
}
if uint32(l1-4096)<=26{goto p
}
*_i32(a,uint32(l3))=1
a:m.G0=h+16
return l0
l:A=Fn35468(m,28672,l3)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l3))
if 0<bk{goto a
}
bl=Fn35438(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(A)+16)
Z=base.I32_div_s(bn,int32(2))
if Z<=0{goto f
}
B= -1
s=i
q:bo= *_i32(a,uint32(A)+8)
aa= *_i32(a,uint32(bo+s<<3))
bp= *_i32(a,uint32(A)+8)
bq= *_i32(a,uint32(bp+s<<3+4))
ab=bq-1
if aa<=ab{goto r
}
v=B
s:ao=s+1
if ao!=Z{B=v
s=ao
goto q
}
if v<0{goto f
}
bz=Fn35404(m,l0,v,1114111)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
f:bB=int32(*_u8(a,uint32(l0)+20))
if bB&1==0{goto a
}
bC= *_i32(a,uint32(l3))
if 0<bC{goto a
}
*_i32(a,uint32(l3))=7
goto a
m:y=Fn35468(m,28673,l3)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *_i32(a,uint32(l3))
if 0<a1{goto a
}
a2=Fn35438(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
a4= *_i32(a,uint32(y)+16)
N=base.I32_div_s(a4,int32(2))
if N<=0{goto g
}
z= -1
o=i
t:a5= *_i32(a,uint32(y)+8)
O= *_i32(a,uint32(a5+o<<3))
a6= *_i32(a,uint32(y)+8)
a7= *_i32(a,uint32(a6+o<<3+4))
P=a7-1
if O<=P{goto u
}
r=z
v:Y=o+1
if Y!=N{z=r
o=Y
goto t
}
if r<0{goto g
}
bf=Fn35404(m,l0,r,1114111)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
g:bh=int32(*_u8(a,uint32(l0)+20))
if bh&1==0{goto a
}
bi= *_i32(a,uint32(l3))
if 0<bi{goto a
}
*_i32(a,uint32(l3))=7
goto a
n:w=Fn35468(m,8192,l3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(l3))
if 0<au{goto a
}
av=Fn35438(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *_i32(a,uint32(w)+16)
D=base.I32_div_s(ax,int32(2))
if D<=0{goto h
}
x= -1
j=i
w:ay= *_i32(a,uint32(w)+8)
E= *_i32(a,uint32(ay+j<<3))
az= *_i32(a,uint32(w)+8)
aA= *_i32(a,uint32(az+j<<3+4))
F=aA-1
if E<=F{goto x
}
n=x
y:J=j+1
if J!=D{x=n
j=J
goto w
}
if n<0{goto h
}
aI=Fn35404(m,l0,n,1114111)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
h:aK=int32(*_u8(a,uint32(l0)+20))
if aK&1==0{goto a
}
aL= *_i32(a,uint32(l3))
if 0<aL{goto a
}
*_i32(a,uint32(l3))=7
goto a
b:return 0
x:b=E
e=x
z:if uint32(b)<=55295{goto A
}
if uint32(b)<=65535{goto B
}
if 1114111<uint32(b){k=4756
goto c
}
aD=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[85])))
aE=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aD<<1)+uint32(_consts[86])))
k=b&31+aE<<2
c:aF=int32(*_u16(a,uint32(k<<1)+uint32(_consts[86])))
if int32(uint32(l2)>>(uint(aF&31)%32))&1!=0{goto C
}
if e<0{l=e
goto i
}
aG=Fn35404(m,l0,e,b-1)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
l= -1
i:I=b+1
if F+1!=I{b=I
e=l
goto z
}
n=l
goto y
A:aB=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[86])))
k=b&31+aB<<2
goto c
B:if uint32(b)<56320{goto D
}
G=0
E:aC=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+G)+uint32(_consts[86])))
k=b&31+aC<<2
goto c
D:G=640
goto E
C:if e<0{goto F
}
H=e
G:l=H
goto i
F:H=b
goto G
o:if uint32(l2)<=1{goto H
}
aV=Fn35438(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto a
H:aM=Fn35474(m,l1,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
K=0
aO= *_i32(a,uint32(l3))
if aO<=K{goto I
}
L=K
J:aP= *_i32(a,uint32(l3))
if 0<aP{goto a
}
aQ=Fn35409(m,l0,L,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if l2!=0{goto a
}
aS=Fn35448(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
Fn35445(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto a
I:L=aM
goto J
p:aX=Fn35468(m,l1,l3)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(h)+12)=l2
*_i32(a,uint32(h)+8)=l1
Fn35487(m,l0,22910,h+8,aX,l3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto a
u:c=O
f=z
K:if uint32(l2)<=11{goto L
}
V=0
M:if V!=0{goto N
}
if f<0{q=f
goto j
}
bd=Fn35404(m,l0,f,c-1)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
q= -1
j:X=c+1
if P+1!=X{c=X
f=q
goto K
}
r=q
goto v
L:if uint32(c)<=55295{goto O
}
if uint32(c)<=65535{goto P
}
if 1114111<uint32(c){p=6052
goto d
}
ba=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[91])))
bb=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+ba<<1)+uint32(_consts[92])))
p=c&31+bb<<2
d:bc=int32(*_u16(a,uint32(p<<1)+uint32(_consts[92])))
R= *_i32(a,uint32(bc<<2)+uint32(_consts[93]))
S=int32(uint32(R)>>26)
T=int32(*_u8(a,uint32(l2)+uint32(_consts[94])))
if 4294967290<=uint32(l2-10){U=base.B2i32(S&T!=0)&base.B2i32(uint32(R)<3221225472)
goto Q
}
U=base.B2i32(T==S)
Q:V=U
goto M
O:a8=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[92])))
p=c&31+a8<<2
goto d
P:if uint32(c)<56320{goto R
}
Q=0
S:a9=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+Q)+uint32(_consts[92])))
p=c&31+a9<<2
goto d
R:Q=640
goto S
N:if f<0{goto T
}
W=f
U:q=W
goto j
T:W=c
goto U
r:d=aa
g=B
V:if uint32(d)<=55295{goto W
}
if uint32(d)<=65535{goto X
}
if 1114111<uint32(d){t=6052
goto e
}
bt=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[91])))
bu=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+bt<<1)+uint32(_consts[92])))
t=d&31+bu<<2
e:bv=int32(*_u16(a,uint32(t<<1)+uint32(_consts[92])))
ad= *_i32(a,uint32(bv<<2)+uint32(_consts[95]))
ae=1023
af=ad&ae
ag=ad&4095
if uint32(ag)<=uint32(ae){al=base.B2i32(af==l2)
goto Y
}
ah=af<<1
if 3072<=uint32(ag){goto Z
}
ai=ah+26080496
aa:if uint32(l2)<=32767{goto ab
}
ak=0
ac:al=ak
Y:if al!=0{goto ad
}
if g<0{u=g
goto k
}
bx=Fn35404(m,l0,g,d-1)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
u= -1
k:an=d+1
if ab+1!=an{d=an
g=u
goto V
}
v=u
goto s
W:br=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[92])))
t=d&31+br<<2
goto e
X:if uint32(d)<56320{goto ae
}
ac=0
af:bs=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+ac)+uint32(_consts[92])))
t=d&31+bs<<2
goto e
ae:ac=640
goto af
Z:bw=int32(*_u16(a,uint32(ah)+uint32(_consts[96])))
ai=bw<<1+26080496
goto aa
ab:C=ai
ag:aj=int32(*_u16(a,uint32(C)))
if uint32(aj)<uint32(l2){C=C+2
goto ag
}
ak=base.B2i32(l2==aj&32767)
goto ac
ad:if g<0{goto ah
}
am=g
ai:u=am
goto k
ah:am=d
goto ai
}
func Fn36448(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var F,c,q,G,r,l,s,d,t,n,f,o,u,e,v,p int32
var g,w,H,h,x,I,y,J,K,L,N,O,P,Q,z,R int32
var i,A,S,B,T,U,C,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae int32
var af,ag,ah,ai,aj,D,ak,al,am,an,ao,ap,E,aq,ar,as int64
var at,au,av,aw,ax,ay,az,aA,aB,aC,j,aD,k,aE,aF,aG int64
var aH,aI,aJ,b int64
_,_,_=P,Y,aa
F=m.G0
c=F-16
m.G0=c
if l0==0{goto g
}
switch l1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6,31:b=1
goto a
case 7:goto n
case 8:goto o
case 9:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 13:goto t
case 14:goto u
case 15:goto v
case 16:goto w
case 17:goto x
case 18:goto y
case 19:goto z
case 20:goto A
case 21:goto B
case 22:goto C
case 23:goto D
case 24:goto E
case 25:goto F
case 26:goto G
case 27:goto H
case 28:goto I
case 29:goto J
case 30:goto K
case 32:goto L
case 33:goto M
case 34:goto N
case 35:goto O
case 36:goto P
case 37:goto Q
default:}
R:b=0
a:m.G0=c+16
return b
g:b=38
goto a
S:aJ=int64(*_u8(a,uint32(r)+uint32(_consts[97])))
b=aJ
goto a
N:ad= *_i32(a,uint32(l0)+560)
ae=Fn1794(m,ad)
a=m.M
b=base.I64_extend_i32_u(base.B2i32(ae!=0))
goto a
L:aI=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(aI)>>12)&1
goto a
K:aH=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(aH)>>6)&1
goto a
I:aG=int64(*_u16(a,uint32(l0)+1))
b=aG&1
goto a
G:ac=int32(*_u8(a,uint32(l0)+1))
b=base.I64_extend_i32_u(base.B2i32(ac&32==0))
goto a
F:aF=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(aF)>>3)&1
goto a
r:aa=Fn36456(m,l0,45,9381379,9477650,40)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b=0
goto a
m: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(c)+8)=4
z= *_i32(a,uint32(l0)+100)
if z!= -1{goto T
}
k=0
if l0==0{goto U
}
R= *_i32(a,uint32(l0)+40)
i=R+0
V:if i==0{b=k
goto a
}
A=Fn36452(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if(base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(A))%64)))|base.B2i32(42<uint32(A)))&1!=0{b=k
goto a
}
B=Fn36497(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if(base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(B))%64)))|base.B2i32(42<uint32(B)))&1!=0{b=k
goto a
}
U= *_i32(a,uint32(i)+20)
C=8
V=Fn14029(m,U,2147483647,C,c+12,c+C)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if 0<=V{goto W
}
X= *(*int32)(unsafe.Add(a,_consts[98]))
Y=Fn36464(m,l0,X,9372848)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
b=k
goto a
l: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(c)+8)=4
w= *_i32(a,uint32(l0)+96)
if w!= -1{goto X
}
j=0
if l0==0{goto Y
}
H= *_i32(a,uint32(l0)+40)
h=H+0
Z:if h==0{b=j
goto a
}
x=Fn36452(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if(base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(x))%64)))|base.B2i32(42<uint32(x)))&1!=0{b=j
goto a
}
y=Fn36497(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if(base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(y))%64)))|base.B2i32(42<uint32(y)))&1!=0{b=j
goto a
}
K= *_i32(a,uint32(h)+20)
L=Fn14029(m,K,2147483647,7,c+12,c+8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if 0<=L{goto aa
}
O= *(*int32)(unsafe.Add(a,_consts[98]))
P=Fn36464(m,l0,O,9383329)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
b=j
goto a
M:aC=int64(*_u32(a,uint32(l0)+76))
b=aC
goto a
A:aB=int64(*_i32(a,uint32(l0)+52))
b=aB
goto a
z:aA=int64(*_i32(a,uint32(l0)+48))
b=aA
goto a
P:az=int64(*_i32(a,uint32(l0)+92))
b=az
goto a
v:ay=int64(*_i32(a,uint32(l0)+88))
b=ay
goto a
u:ax=int64(*_i32(a,uint32(l0)+84))
b=ax
goto a
o:aw=int64(*_i32(a,uint32(l0)+80))
b=aw
goto a
s:av=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(av)>>9)&1
goto a
Q:au=int64(*_u32(a,uint32(l0)+60))
b=au
goto a
B:at=int64(*_u32(a,uint32(l0)+56))
b=at
goto a
O:as=int64(*_u16(a,uint32(l0)+1))
b=as&1
goto a
x:o=0
u=l0+8
if u==o{p=o
goto e
}
e= *_i32(a,uint32(u)+8)
if e==23360{p=o
goto e
}
if e==23351{g=1
goto c
}
if e==23361{g=2
goto c
}
if e==23352{g=3
goto c
}
if e==23353{g=4
goto c
}
if e==23354{g=5
goto c
}
if e==23355{g=6
goto c
}
if e==23356{g=7
goto c
}
if e==23358{g=8
goto c
}
if e==23357{g=10
goto c
}
if e==23359{goto ab
}
v=11
ac:p=v
e:g=p
c:b=base.I64_extend_i32_u(g)
goto a
j:l=0
s=l0+8
if s==l{n=l
goto f
}
d= *_i32(a,uint32(s))
if d==23360{n=l
goto f
}
if d==23351{f=1
goto d
}
if d==23361{f=2
goto d
}
if d==23352{f=3
goto d
}
if d==23353{f=4
goto d
}
if d==23354{f=5
goto d
}
if d==23355{f=6
goto d
}
if d==23356{f=7
goto d
}
if d==23358{f=8
goto d
}
if d==23357{f=10
goto d
}
if d==23359{goto ad
}
t=11
ae:n=t
f:f=n
d:b=base.I64_extend_i32_u(f)
goto a
k:G= *_i32(a,uint32(l0)+4)
r=G-1
if uint32(r)<5{goto S
}
goto R
p:ar=int64(*_u32(a,uint32(l0)+4))
b=ar
goto a
w:E=0
q= *_i32(a,uint32(l0)+4)
if 5<uint32(q){b=E
goto a
}
if int32(1)<<(uint(q)%32)&54==0{b=E
goto a
}
aq=int64(*_u8(a,uint32(l0)+456))
b=aq
goto a
t:ap=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(ap)>>11)&1
goto a
i:ao=int64(*_u8(a,uint32(l0)+2))
b=ao&1
goto a
H:an=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(an)>>10)&1
goto a
q:am=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(am)>>2)&1
goto a
h:al=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(al)>>4)&1
goto a
n:ak=int64(*_u16(a,uint32(l0)+1))
b=int64(uint64(ak)>>7)&1
goto a
y:aj=int64(*_u16(a,uint32(l0)+1))
D=1
b=int64(uint64(aj)>>(uint(D)%64))&D
goto a
E:ai=int64(*_u32(a,uint32(l0)+72))
b=ai
goto a
D:ah=int64(*_u32(a,uint32(l0)+68))
b=ah
goto a
C:ag=int64(*_u32(a,uint32(l0)+64))
b=ag
goto a
J:af=int64(*_u32(a,uint32(l0)+120))
b=af
goto a
ad:t=9
goto ae
ab:v=9
goto ac
X:b=base.I64_extend_i32_s(w)
goto a
Y:h=0
goto Z
b:return 0
aa:aD=int64(*_i32(a,uint32(c)+12))
b=aD
goto a
T:b=base.I64_extend_i32_s(z)
goto a
U:i=0
goto V
W:aE=int64(*_i32(a,uint32(c)+12))
b=aE
goto a
}
func Fn37794(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,a6,b,ag,ah,v,ai,aj,f,c,g,w,I,d,a7,J int32
var ak,a8,al,a9,ba,K,am,x,an,y,ao,ap,z,aq,j,L int32
var ar,N,as,at,au,O,P,av,Q,aw,B,ax,i,R,k,bb int32
var bc,ay,az,bd,C,r,aA,D,be,e,S,aB,bf,bg,aC,E int32
var l,bh,s,bi,aD,aE,aF,bj,aG,aH,aI,bk,T,bl,U,aJ int32
var bm,aK,V,aL,aM,bn,aN,W,aO,bo,bp,aP,X,aQ,F,Y int32
var aR,G,bq,aS,aT,aU,aV,aW,aX,Z,aY,aZ,A,H,a0,a1 int32
var br,bs,t,aa,a2,ab,a3,bt,ac,ad,a4,n,o,p,q,ae int32
var a5,bu,af,h int32
u=0
a6=m.G0
b=a6-8208
m.G0=b
if l0==u{goto r
}
ag=4097
ah=Fn37982(m,l0,0,ag)
a=m.M
if ah!=0{goto s
}
v=ag
t:if v==0{goto u
}
if 4096<=uint32(v){goto e
}
ai=4096-v
aj=v+1
if aj!=0{goto v
}
w:f=ai
c=u
g=u
w=u
I=u
f:d=b+4096+f
a7=int32(*_u8(a,uint32(d)))
if a7==47{goto x
}
if d&3==0{j=d
goto d
}
am=int32(*_u8(a,uint32(d)))
if am==0{goto y
}
if am!=47{goto z
}
R=d
i:k=R-d
if k|w!=0{goto A
}
aM=0
*_u8(a,uint32(b+c))=uint8(aM)
bn=int32(*_u8(a,uint32(b)))
if bn==47{ab=c
goto j
}
aN=b+4096
W= *(*int32)(unsafe.Add(a,_consts[99]))
if aN==0{goto B
}
bo=Fn37997(m,W)
a=m.M
if 4097<uint32(bo+1){goto C
}
bp=Fn37991(m,aN,W)
a=m.M
aP=bp
D:X=aP
k:if X==0{h=aM
goto a
}
aQ=Fn37997(m,b+4096)
a=m.M
if g==0{goto E
}
F=aQ
Y=0
aR=g
F:if 2<=uint32(F){goto G
}
aU=F
H:aV=aU
aW=0
I:aX=Y+2
if uint32(aX)<uint32(c){goto J
}
Z=aX
K:aY=aV+aW
aZ=aR-1
if aZ!=0{F=aY
Y=Z
aR=aZ
goto F
}
A=aY
H=Z
L:a0=c-H
if H==c{t=A
goto l
}
a1=b+4096+A
br=int32(*_u8(a,uint32(a1-1)))
if br==47{t=A
goto l
}
bs=47
*_u8(a,uint32(a1))=uint8(bs)
t=A+1
l:aa=a0+t
if uint32(aa-4095)<4294963200{goto e
}
a2=a0+1
if a2!=0{goto M
}
N:if t==0{ab=aa
goto j
}
base.MemoryCopy(m,b,b+4096,t)
ab=aa
j:if l1!=0{goto O
}
bt=Fn37997(m,b)
a=m.M
ac=bt+1
ad=Fn38022(m,ac)
a=m.M
if ad==0{goto m
}
if ac==0{goto m
}
base.MemoryCopy(m,ad,b,ac)
m:h=ad
a:m.G0=b+8208
return h
r: *(*int32)(unsafe.Add(a,_consts[98]))=28
h=0
goto a
s:v=ah-l0
goto t
u: *(*int32)(unsafe.Add(a,_consts[98]))=44
h=0
goto a
g: *_i32(a,uint32(af))=37
h=0
goto a
e:af=28254668
goto g
v:base.MemoryCopy(m,b+4096+ai,l0,aj)
goto w
c:ae=n
P:a5=ae+1
bu=int32(*_u8(a,uint32(b+4096+ae)))
if bu==47{ae=a5
goto P
}
f=a5-1
c=o
g=p
w=q
goto f
x:J=1
ak=f+J
a8=int32(*_u8(a,uint32(ak+(b+4096))))
al=47
*_u8(a,uint32(b))=uint8(al)
if a8!=al{K=J
goto n
}
a9=int32(*_u8(a,uint32(d+2)))
if a9==47{K=J
goto n
}
ba=47
*_u8(a,uint32(b)+1)=uint8(ba)
K=2
n:n=ak
o=K
p=0
q=0
goto c
o:a4=0
n=e
o=a4
p=g
q=a4
goto c
b:R=i
goto i
d:L= *_i32(a,uint32(j))
ar= -2139062144
if(16843008-L|L)&ar!=ar{Q=j
goto p
}
N=j
as=L
Q:at=as^791621423
au= -2139062144
if(16843008-at|at)&au!=au{Q=N
goto p
}
O=N+4
P= *_i32(a,uint32(O))
av= -2139062144
if(16843008-P|P)&av==av{N=O
as=P
goto Q
}
Q=O
p:aw=Q-1
R:B=aw+1
ax=int32(*_u8(a,uint32(B)))
if ax==0{i=B
goto b
}
if ax!=47{aw=B
goto R
}
i=B
goto b
z:x=d+1
if x&3==0{goto S
}
an=int32(*_u8(a,uint32(x)))
if an==0{i=x
goto b
}
if an==47{i=x
goto b
}
y=d+2
if y&3==0{goto T
}
ao=int32(*_u8(a,uint32(y)))
if ao==0{i=y
goto b
}
if ao==47{i=y
goto b
}
ap=3
z=d+ap
if z&ap==0{goto U
}
aq=int32(*_u8(a,uint32(z)))
if aq==0{i=z
goto b
}
if aq==47{i=z
goto b
}
j=d+4
goto d
y:R=d
goto i
S:j=x
goto d
T:j=y
goto d
U:j=z
goto d
A:if k!=1{goto V
}
bb=int32(*_u8(a,uint32(d)))
if bb==46{n=f+1
o=c
p=g
q=w
goto c
}
V:if c==0{C=f
r=k
goto q
}
bc=int32(*_u8(a,uint32(b+c-1)))
if bc==47{C=f
r=k
goto q
}
if f==0{goto e
}
ay=1
az=f-ay
bd=47
*_u8(a,uint32(az+(b+4096)))=uint8(bd)
C=az
r=k+ay
q:aA=28254668
D=r+c
if 4095<uint32(D){af=aA
goto g
}
if r!=0{goto W
}
X:be=0
*_u8(a,uint32(b+D))=uint8(be)
e=r+C
S=1
if k!=2{E=S
goto h
}
aB=b+4096+e
bf=int32(*_u8(a,uint32(aB-2)))
if bf!=46{E=S
goto h
}
bg=int32(*_u8(a,uint32(aB-1)))
if bg!=46{E=S
goto h
}
if uint32(c)<=uint32(g*3){goto Y
}
aC=0
if w==aC{goto Z
}
E=aC
h:l=Fn37772(m,b,b+4096,e)
a=m.M
if l==e{af=aA
goto g
}
if l==0{goto aa
}
if 0<=l{goto ab
}
bh= *(*int32)(unsafe.Add(a,_consts[98]))
if bh!=28{h=0
goto a
}
if E!=0{goto ac
}
if c==0{goto o
}
Z:s=c
ad:bi=int32(*_u8(a,uint32(s+(b-1))))
if bi!=47{goto ae
}
aE=0
if s==1{goto af
}
aF=s-1
bj=int32(*_u8(a,uint32(b)))
if bj==47{goto ag
}
aG=aF
ah:if s!=2{goto ai
}
aH=aG
aj:n=e
o=aH
p=g
q=aE
goto c
W:base.MemoryCopy(m,b+c,b+4096+C,r)
goto X
ab:T=I+1
if T==40{goto ak
}
bl=int32(*_u8(a,uint32(l+b+4095)))
if bl==47{goto al
}
aK=e
am:V=aK-l
if l==0{f=V
I=T
goto f
}
aL=b+4096
base.MemoryCopy(m,aL+V,aL,l)
f=V
I=T
goto f
ac:if k!=0{goto an
}
aI=c
ao:bk=int32(*_i8(a,uint32(b+4096+e)))
n=e
o=aI
p=g
q=bk
goto c
Y:n=e
o=D
p=g+1
q=w
goto c
aa: *(*int32)(unsafe.Add(a,_consts[98]))=44
h=0
goto a
ae:aD=s-1
if aD!=0{s=aD
goto ad
}
goto o
af:n=e
o=1
p=g
q=aE
goto c
ag:aG=2
goto ah
ai:aH=aF
goto aj
an:aI=D
goto ao
ak: *(*int32)(unsafe.Add(a,_consts[98]))=32
h=0
goto a
al:U=e
ap:aJ=U+1
bm=int32(*_u8(a,uint32(b+4096+U)))
if bm==47{U=aJ
goto ap
}
aK=aJ-1
goto am
B:aO=Fn37993(m,W)
a=m.M
if aO!=0{aP=aO
goto D
}
*(*int32)(unsafe.Add(a,_consts[98]))=48
X=0
goto k
C: *(*int32)(unsafe.Add(a,_consts[98]))=68
X=0
goto k
E:A=aQ
H=0
goto L
G:G=F
aq:bq=int32(*_u8(a,uint32(b+4095+G)))
if bq==47{aV=G
aW= -1
goto I
}
aS=1
aT=G-aS
if uint32(aS)<uint32(aT){G=aT
goto aq
}
aU=1
goto H
J:Z=Y+3
goto K
M:base.MemoryCopy(m,t+b,b+H,a2)
goto N
O:a3=ab+1
if a3!=0{base.MemoryCopy(m,l1,b,a3)
h=l1
goto a
}
h=l1
goto a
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
