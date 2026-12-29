//go:build !arm64 && !amd64

package p140
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p139"
"unsafe"
)
func Fn580(m*base.Module,l0 int32)int32{a:=m.M
var k,al,c,O,P,Q,am,C,an,h,i,j,ao,ap,aq,ar int32
var q,as,at,au,R,r,s,av,t,aw,ax,l,ay,az,aA,S int32
var aB,aC,aD,aE,n,D,T,aF,aG,U,aH,aI,aJ,V,aK,E int32
var W,aL,aM,b,aN,aO,aP,aQ,aR,aS,d,aT,aU,aV,X,aW int32
var aX,u,F,aY,aZ,a0,G,a1,a2,a3,e,a4,a5,a6,Y,a7 int32
var a8,Z,v,H,a9,ba,bb,I,bc,aa,ab,bd,be,bf,bg,bh int32
var bi,bj,bk,bl,bm,bn,bo,bp,w,bq,br,bs,bt,bu,ac,bv int32
var bw,bx,f,by,bz,bA,ad,bB,bC,bD,bE,bF,x,J,bG,bH int32
var bI,K,bJ,y,bK,bL,bM,bN,bO,g,ae,z,A,bP,B,bQ int32
var bR,o,bS,bT,bU,af,bV,bW,bX,bY,p,L,ag,bZ,b0,b1 int32
var ah,b2,b3,b4,b5,b6,N int32
var ai,b7,b8,aj,b9,ca,ak,cb,cc int64
_,_=aq,at
k=0
al=m.G0
c=al-4112
m.G0=c
O= *_i32(a,uint32(l0)+40)
if 2<uint32(O){goto g
}
P= *_i32(a,uint32(l0)+36)
if 383<P{goto g
}
*_i32(a,uint32(c)+4)=P
*_i32(a,uint32(c))=384
Q=0
Fn10898(m,Q,2,9098512,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
N=Q
h:m.G0=c+4112
return N
g:switch O{case 0:goto s
case 1:h=116
i=9328846
j=k
goto c
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
default:}
C=0
Fn10898(m,C,2,8917151,C)
a=m.M
an=m.ExcPending
if an==0{N=C
goto h
}
a:return 0
c:ao= *_i32(a,uint32(l0)+16)
ap= *_i32(a,uint32(l0)+4)
aq=Fn17932(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
q=Fn17592(m,ap,ao,9303019)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn17933(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if q==0{goto z
}
T=q
A:aF=Fn19303(m,T)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if 0<=aF{E=0
goto i
}
B:U=1
aH=Fn19277(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{E=U
goto i
}
Fn492(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
V=0
Fn10898(m,V,2,9602781,V)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
E=U
i:W=0
*_i32(a,uint32(c)+12)=W
*_i32(a,uint32(c)+8)=W
aL= *(*int32)(unsafe.Add(a,_consts[0]))
aM= *(*int32)(unsafe.Add(a,_consts[1]))
b=Fn18620(m,aL,i,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if b==0{goto j
}
if j==0{goto C
}
bt=Fn18611(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<bt{goto D
}
ac=b
E:Fn492(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
g=ac
b:if E!=0{goto k
}
if q==0{goto F
}
ag=q
G:bZ=Fn19304(m,ag)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if 0<=bZ{goto k
}
H:Fn492(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
ah=0
Fn10898(m,ah,2,8892204,ah)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
k:b3= *_i32(a,uint32(c)+8)
Fn18570(m,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn18622(m,g)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(c)+12)
N=b6
goto h
y:h=1088
i=9368472
j=k
goto c
x:h=1035
i=9368451
j=k
goto c
w:h=1087
i=9364180
j=k
goto c
v:h=1034
i=9364157
j=k
goto c
u:h=408
i=9323131
j=k
goto c
t:h=28
i=9276512
j=k
goto c
s:h=6
i=9328761
j=1
goto c
z:R=c+16
r=0
s=Fn37783(m,9303019)
a=m.M
if s!=0{goto I
}
J:t=Fn37783(m,9298737)
a=m.M
if t==0{n=r
goto d
}
aw=int32(*_u8(a,uint32(t)))
if aw==0{n=r
goto d
}
ax=Fn37997(m,t)
a=m.M
if 4096<=uint32(ax+6){n=r
goto d
}
l=Fn37991(m,R,t)
a=m.M
ay=Fn37997(m,l)
a=m.M
az=47
*_u16(a,uint32(ay+l))=uint16(az)
aA=Fn37997(m,l)
a=m.M
S=aA+l
aB=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
*_u8(a,uint32(S)+4)=uint8(aB)
aC= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(S))=aC
D=l
K:if D==0{goto B
}
T=D
goto A
d:D=n
goto K
L:aD=Fn37997(m,s)
a=m.M
if 4096<=uint32(aD+1){n=r
goto d
}
aE=Fn37991(m,R,s)
a=m.M
n=aE
goto d
I:av=int32(*_u8(a,uint32(s)))
if av!=0{goto L
}
goto J
j:Fn492(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=0
goto b
l:bK=Fn18615(m,y,c+12)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK<=0{goto M
}
bN= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+52)=bN
g=y
goto b
D:bw= *_i32(a,uint32(l0)+36)
bx=m.G0
f=bx-80
m.G0=f
*_i32(a,uint32(f)+28)=bw
if b!=0{goto N
}
O:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9134176,1277,8541349)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ad=0
Fn17930(m,6,147,ad,ad)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
K= -2
m:m.G0=f+80
if 0<K{y=b
goto l
}
Fn492(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
g=b
goto b
C:aO=Fn18609(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<=0{goto P
}
if 1033<h{goto f
}
if h!=28{goto Q
}
a2= *_i32(a,uint32(l0)+36)
a3=m.G0
e=a3-80
m.G0=e
*_i32(a,uint32(e)+28)=a2
if b!=0{goto R
}
S:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9127447,22,8810186)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Y=0
Fn17930(m,6,147,Y,Y)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
I= -2
n:m.G0=e+80
if 0<I{goto f
}
Fn492(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=b
goto b
P:Fn492(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=b
goto b
f:bj=Fn18614(m,b,c+8)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj<=0{goto T
}
Fn18622(m,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *(*int32)(unsafe.Add(a,_consts[0]))
bo= *_i32(a,uint32(c)+8)
bp= *(*int32)(unsafe.Add(a,_consts[1]))
w=Fn18623(m,bn,bo,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if w==0{goto j
}
br=Fn18611(m,w)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br<=0{ac=w
goto E
}
y=w
goto l
U:aa= *_i32(a,uint32(l0)+48)
if aa==0{goto V
}
be=Fn18014(m,b,aa)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<be{goto W
}
X:Fn492(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g=b
goto b
Q:if h!=116{goto U
}
aR= *_i32(a,uint32(l0)+36)
aS=m.G0
d=aS-80
m.G0=d
*_i32(a,uint32(d)+28)=aR
if b!=0{goto Y
}
Z:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9127489,20,8810204)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
X=0
Fn17930(m,6,147,X,X)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
G= -2
o:m.G0=d+80
if 0<G{goto f
}
Fn492(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
g=b
goto b
aa:aX= *_i32(a,uint32(b)+60)
if aX!=116{G= -1
goto o
}
u=d+32
*_i64(a,uint32(u)+12)= -4294967292
*_i32(a,uint32(u)+8)=d+28
*_i32(a,uint32(u)+4)=2
*_i32(a,uint32(u))=8541236
F=d+8
*_i32(a,uint32(F)+16)=0
ai=0
*_i64(a,uint32(F)+8)=ai
*_i64(a,uint32(F))=ai
aY= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+68)=aY
b7= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+60)=b7
b8= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d)+52)=b8
aZ=Fn18629(m,b,d+32)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
G=aZ
goto o
Y:aT=int32(*_u8(a,uint32(b)))
if aT&6!=0{goto aa
}
goto Z
ab:a8= *_i32(a,uint32(b)+16)
if a8!=0{goto p
}
Z= *_i32(a,uint32(b)+60)
if Z==920{goto p
}
if Z!=28{I= -1
goto n
}
p:v=e+32
*_i64(a,uint32(v)+12)= -4294967292
*_i32(a,uint32(v)+8)=e+28
*_i32(a,uint32(v)+4)=2
*_i32(a,uint32(v))=8541236
H=e+8
*_i32(a,uint32(H)+16)=0
aj=0
*_i64(a,uint32(H)+8)=aj
*_i64(a,uint32(H))=aj
a9= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+68)=a9
b9= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e)+60)=b9
ca= *_i64(a,uint32(e)+8)
*_i64(a,uint32(e)+52)=ca
ba=Fn18632(m,b,e+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
I=ba
goto n
R:a4=int32(*_u8(a,uint32(b)))
if a4&6!=0{goto ab
}
goto S
V:ab=0
Fn10898(m,ab,2,8508877,ab)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
g=b
goto b
W:bg=Fn18636(m,b,408,6,4098,1,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if 0<bg{goto f
}
goto X
T:Fn492(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
g=b
goto b
ac:bC=Fn18628(m,b,9328761)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=0{goto q
}
bE=Fn18628(m,b,9207618)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{goto q
}
K= -1
goto m
N:by=int32(*_u8(a,uint32(b)))
if by&6!=0{goto ac
}
goto O
q:x=f+32
*_i64(a,uint32(x)+12)= -4294967292
*_i32(a,uint32(x)+8)=f+28
*_i32(a,uint32(x)+4)=2
*_i32(a,uint32(x))=8541551
J=f+8
*_i32(a,uint32(J)+16)=0
ak=0
*_i64(a,uint32(J)+8)=ak
*_i64(a,uint32(J))=ak
bG= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+68)=bG
cb= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f)+60)=cb
cc= *_i64(a,uint32(f)+8)
*_i64(a,uint32(f)+52)=cc
bH=Fn18632(m,b,f+32)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
K=bH
goto m
M:Fn492(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
g=y
goto b
F:ae=c+16
z=0
A=Fn37783(m,9303019)
a=m.M
if A!=0{goto ad
}
r:B=Fn37783(m,9298737)
a=m.M
if B==0{p=z
goto e
}
bQ=int32(*_u8(a,uint32(B)))
if bQ==0{p=z
goto e
}
bR=Fn37997(m,B)
a=m.M
if 4096<=uint32(bR+6){p=z
goto e
}
o=Fn37991(m,ae,B)
a=m.M
bS=Fn37997(m,o)
a=m.M
bT=47
*_u16(a,uint32(bS+o))=uint16(bT)
bU=Fn37997(m,o)
a=m.M
af=bU+o
bV=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
*_u8(a,uint32(af)+4)=uint8(bV)
bW= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(af))=bW
L=o
ae:if L==0{goto H
}
ag=L
goto G
e:L=p
goto ae
af:bX=Fn37997(m,A)
a=m.M
if 4096<=uint32(bX+1){p=z
goto e
}
bY=Fn37991(m,ae,A)
a=m.M
p=bY
goto e
ad:bP=int32(*_u8(a,uint32(A)))
if bP!=0{goto af
}
goto r
goto r
}
func Fn2600(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var j,a6,Z,aa,ab,z,a7,a8,b,a9,ba,bb,ac,bc,ad,p int32
var A,ae,bd,B,C,af,D,be,bf,bg,ag,ah,ai,E,q,aj int32
var k,ak,al,f,c,d,am,an,F,G,l,r,ao,bh,H,I int32
var ap,bi,bj,bk,aq,bl,J,ar,n,as,at,au,g,av,bm,h int32
var o,aw,bn,ax,K,ay,az,bo,bp,s,L,aA,bq,aB,t,N int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var br,aS,O,aT,bs,bt,bu,aU,aV,bv,P,bw,u,v,bx,Q int32
var by,R,bz int32
var S,w,x,T,U,aW,bA,aX,i,bB,bC,bD,e,aY,aZ,a0 float64
var a1,y,a2,a3,a4,a5,V,W,X,Y float64
j=0
if l1!=l3{goto h
}
Fn37790(m,8763339,9125737,989,8549546)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:a6= *_i32(a,uint32(l6))
S= *_f64(a,uint32(l6)+8)
w=base.F64_div(base.F64_convert_i32_u(l3),base.F64_convert_i32_u(l1))
Z=base.F64_lt(w,float64(1))
if Z!=0{goto i
}
x=S
j:aa=1
ab=base.I32_trunc_sat_f64_s(base.F64_ceil(x))<<(uint(aa)%32)
z=ab|aa
a7=Fn2686(m,z,8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{R=j
goto d
}
b=Fn11474(m,12)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if b==0{R=j
goto d
}
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=z
ba=Fn2686(m,l3,12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{Q=j
goto e
}
ac=Fn11474(m,l3*12)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b))=ac
if ac==0{Q=j
goto e
}
if Z!=0{goto k
}
T=float64(1)
l:ad=0
p=ad
A=ad
m:ae=Fn11474(m,z<<3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
B= *_i32(a,uint32(b))
*_i32(a,uint32(B+A))=ae
if ae==0{goto n
}
ah=p+1
if l3!=ah{p=ah
A=A+12
goto m
}
ai=l1-1
E=B
q=j
o:U=base.F64_div(base.F64_convert_i32_u(q),w)
aj=base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(x,U)))
if ai<aj{goto p
}
k=aj
q:ak=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_sub(U,x)))
al=0
if al<ak{goto r
}
f=al
s:if k-f<=ab{c=f
d=k
goto f
}
if f<l1{goto t
}
c=f
d=k-1
f:am=q*12
an=E+am
*_i32(a,uint32(an)+8)=d
*_i32(a,uint32(an)+4)=c
if d<c{g=E
goto b
}
F=0
G=c
aW=float64(0)
u:bA=m.T0[a6].(func(*base.Module,float64,float64)float64)(m,base.F64_mul(T,base.F64_sub(U,base.F64_convert_i32_u(G))),S)
a=m.M
l= *_i32(a,uint32(b))
r= *_i32(a,uint32(l+am))
aX=base.F64_mul(T,bA)
*_f64(a,uint32(r+F))=aX
i=base.F64_add(aW,aX)
ao=G+1
if d+1!=ao{F=F+8
G=ao
aW=i
goto u
}
if base.F64_lt(i,float64(0))!=0{goto v
}
if base.F64_gt(i,float64(0))==0{g=l
goto b
}
if(c+d)&1==0{goto w
}
J=c
x:if c==d{g=l
goto b
}
ar=3
n=r+(J<<(uint(ar)%32)-c<<(uint(ar)%32))
as=d-J+1
y:bC= *_f64(a,uint32(n))
*_f64(a,uint32(n))=base.F64_div(bC,i)
at=n+8
bD= *_f64(a,uint32(at))
*_f64(a,uint32(at))=base.F64_div(bD,i)
au=as-2
if au!=0{n=n+16
as=au
goto y
}
g=l
b:av=q+1
if av!=l3{E=g
q=av
goto o
}
if l4!=0{goto z
}
A:br= *_i32(a,uint32(b)+8)
if br==0{goto B
}
aS=0
O=aS
aT=aS
C:bs= *_i32(a,uint32(b))
bt= *_i32(a,uint32(bs+O))
Fn11415(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aU=1
aV=aT+aU
bv= *_i32(a,uint32(b)+8)
if uint32(aV)<uint32(bv){O=O+12
aT=aV
goto C
}
P=aU
g:bw= *_i32(a,uint32(b))
u=P
v=bw
c:Fn11415(m,v)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Q=u
e:Fn11415(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
R=Q
d:return R
i:x=base.F64_div(S,w)
goto j
a:return 0
k:T=w
goto l
n:C=0
if p==C{u=C
v=B
goto c
}
af=p
D=0
D:be= *_i32(a,uint32(b))
bf= *_i32(a,uint32(be+D))
Fn11415(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ag=af-1
if ag!=0{af=ag
D=D+12
goto D
}
P=C
goto g
p:k=ai
goto q
r:f=ak
goto s
t:c=f+1
d=k
goto f
v:bh= *_i32(a,uint32(b)+8)
if bh==0{goto E
}
H=0
I=H
ap=H
F:bi= *_i32(a,uint32(b))
bj= *_i32(a,uint32(bi+I))
Fn11415(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aq=ap+1
bl= *_i32(a,uint32(b)+8)
if uint32(aq)<uint32(bl){I=I+12
ap=aq
goto F
}
P=H
goto g
E:u=0
v=l
goto c
w:bB= *_f64(a,uint32(r))
*_f64(a,uint32(r))=base.F64_div(bB,i)
J=c+1
goto x
z:bm= *_i32(a,uint32(l2)+uint32(_consts[4]))
h=0
G:o=0
H:if l5!=0{goto I
}
aw=h
J:bn= *_i32(a,uint32(bm+aw<<2))
if l5!=0{goto K
}
ax=o
L:e=float64(0)
K=g+o*12
ay= *_i32(a,uint32(K)+4)
az= *_i32(a,uint32(K)+8)
if ay<=az{goto M
}
V=e
W=e
X=e
Y=e
N:if base.F64_lt(Y,float64(0))!=0{goto O
}
aE= -1
P:aF=base.I32_trunc_sat_f64_s(base.F64_add(Y,float64(0.5)))
if 255<uint32(aF){goto Q
}
aG=aF
R:if base.F64_lt(X,float64(0))!=0{goto S
}
aH=127
T:aI=base.I32_trunc_sat_f64_s(base.F64_add(X,float64(0.5)))
if 127<uint32(aI){goto U
}
aJ=aI
V:if base.F64_lt(W,float64(0))!=0{goto W
}
aK= -1
X:aL=base.I32_trunc_sat_f64_s(base.F64_add(W,float64(0.5)))
if 255<uint32(aL){goto Y
}
aM=aL
Z:if base.F64_lt(V,float64(0))!=0{goto aa
}
aN= -1
ab:aO=base.I32_trunc_sat_f64_s(base.F64_add(V,float64(0.5)))
if 255<uint32(aO){goto ac
}
aP=aO
ad: *_i32(a,uint32(bn+ax<<2))=aG<<16&16711680|aJ<<24|aM<<8&65280|aP&255
aQ=o+1
if aQ!=l3{o=aQ
goto H
}
aR=h+1
if aR!=l4{h=aR
goto G
}
goto A
I:aw=o
goto J
K:ax=h
goto L
M:bo= *_i32(a,uint32(l0)+uint32(_consts[4]))
bp= *_i32(a,uint32(K))
s=ay
L=bp
aY=e
aZ=e
a0=e
a1=e
ae:y= *_f64(a,uint32(L))
if l5!=0{goto af
}
aA=h
ag:bq= *_i32(a,uint32(bo+aA<<2))
if l5!=0{goto ah
}
aB=s
ai:t= *_i32(a,uint32(bq+aB<<2))
N=255
a2=base.F64_add(aY,base.F64_mul(y,base.F64_convert_i32_u(t&N)))
a3=base.F64_add(a0,base.F64_mul(y,base.F64_convert_i32_u(int32(uint32(t)>>24)&127)))
aC=8
a4=base.F64_add(aZ,base.F64_mul(y,base.F64_convert_i32_u(int32(uint32(t)>>(uint(aC)%32))&N)))
a5=base.F64_add(a1,base.F64_mul(y,base.F64_convert_i32_u(int32(uint32(t)>>16)&N)))
aD=s+1
if az+1!=aD{s=aD
L=L+aC
aY=a2
aZ=a4
a0=a3
a1=a5
goto ae
}
V=a2
W=a4
X=a3
Y=a5
goto N
af:aA=s
goto ag
ah:aB=h
goto ai
O:aE=0
goto P
Q:aG=aE
goto R
S:aH=0
goto T
U:aJ=aH
goto V
W:aK=0
goto X
Y:aM=aK
goto Z
aa:aN=0
goto ab
ac:aP=aN
goto ad
B:u=1
v=g
goto c
}
func Fn2694(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,g,j,k,t,G,l,aD,u,H,S,aE,T,c,n int32
var aF,v,I,U,aG,V,e,o,w,aH,J,W,aI,X,f,p int32
var x,aJ,K,Y,aK,Z,i,q,y,aL,L,aa,aM,ab,h,r int32
var z,aN,N,ac,aO,ad,A,ae,af,ag,ah,ai,aj,ak,al,O int32
var B,aP,C,D,am,P,an,ao,ap,aq,ar,as,aQ,at,au,av int32
var aw,Q,s,ax,ay,aR,E,aS,az,aT,aU,aA,aB,F,R,aC int32
d= *_i32(a,uint32(l1)+20)
b= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l1)+4)
G= *_i32(a,uint32(l1))
if G<t{goto b
}
c:c=G
d:if c<t{goto e
}
f:e=t
g:if j<g{goto h
}
i:f=j
j:if f<g{goto k
}
l:i=g
m:if b<d{goto n
}
o:h=b
p:if h<d{goto q
}
r:A=d
s:ae=(i-f)*12
af=(e-c)<<4
ag=A-h
ah=ag<<3
*_i32(a,uint32(l1)+24)=ae*ae+af*af+ah*ah
ai=0
if c<=e{goto t
}
aC=ai
u: *_i32(a,uint32(l1)+28)=aC
return
b:l=G
v:if j<=g{goto w
}
x:if l!=t{l=l+1
goto v
}
goto c
w:aD= *_i32(a,uint32(k+l<<2))
u=j
y:if b<=d{goto z
}
A:if u!=g{u=u+1
goto y
}
goto x
z:H=aD+b<<1+u<<6
S=d-b+1
B:aE=int32(*_u16(a,uint32(H)))
if aE!=0{goto C
}
T=S-1
if T!=0{H=H+2
S=T
goto B
}
goto A
C: *_i32(a,uint32(l1))=l
c=l
goto d
e:n=t
D:if j<=g{goto E
}
F:if c<n{n=n-1
goto D
}
goto f
E:aF= *_i32(a,uint32(k+n<<2))
v=j
G:if b<=d{goto H
}
I:if v!=g{v=v+1
goto G
}
goto F
H:I=aF+b<<1+v<<6
U=d-b+1
J:aG=int32(*_u16(a,uint32(I)))
if aG!=0{goto K
}
V=U-1
if V!=0{I=I+2
U=V
goto J
}
goto I
K: *_i32(a,uint32(l1)+4)=n
e=n
goto g
h:o=j
L:if c<=e{goto M
}
N:if g!=o{o=o+1
goto L
}
goto i
M:w=c
O:if b<=d{goto P
}
Q:if w!=e{w=w+1
goto O
}
goto N
P:aH= *_i32(a,uint32(k+w<<2))
J=aH+o<<6+b<<1
W=d-b+1
R:aI=int32(*_u16(a,uint32(J)))
if aI!=0{goto S
}
X=W-1
if X!=0{J=J+2
W=X
goto R
}
goto Q
S: *_i32(a,uint32(l1)+8)=o
f=o
goto j
k:p=g
T:if c<=e{goto U
}
V:if f<p{p=p-1
goto T
}
goto l
U:x=c
W:if b<=d{goto X
}
Y:if x!=e{x=x+1
goto W
}
goto V
X:aJ= *_i32(a,uint32(k+x<<2))
K=aJ+p<<6+b<<1
Y=d-b+1
Z:aK=int32(*_u16(a,uint32(K)))
if aK!=0{goto aa
}
Z=Y-1
if Z!=0{K=K+2
Y=Z
goto Z
}
goto Y
aa: *_i32(a,uint32(l1)+12)=p
i=p
goto m
n:q=b
ab:if c<=e{goto ac
}
ad:if q!=d{q=q+1
goto ab
}
goto o
ac:y=c
ae:if f<=i{goto af
}
ag:if y!=e{y=y+1
goto ae
}
goto ad
af:aL= *_i32(a,uint32(k+y<<2))
L=aL+f<<6+q<<1
aa=i-f+1
ah:aM=int32(*_u16(a,uint32(L)))
if aM!=0{goto ai
}
ab=aa-1
if ab!=0{L=L- -64
aa=ab
goto ah
}
goto ag
ai: *_i32(a,uint32(l1)+16)=q
h=q
goto p
q:r=d
aj:if c<=e{goto ak
}
al:if h<r{r=r-1
goto aj
}
goto r
ak:z=c
am:if f<=i{goto an
}
ao:if z!=e{z=z+1
goto am
}
goto al
an:aN= *_i32(a,uint32(k+z<<2))
N=aN+f<<6+r<<1
ac=i-f+1
ap:aO=int32(*_u16(a,uint32(N)))
if aO!=0{goto aq
}
ad=ac-1
if ad!=0{N=N- -64
ac=ad
goto ap
}
goto ao
aq: *_i32(a,uint32(l1)+20)=r
A=r
goto s
t:aj=A+1
ak=3
al=(aj-h)&ak
O=ai
B=c
ar:if f<=i{goto as
}
R=O
at:if B!=e{O=R
B=B+1
goto ar
}
aC=R
goto u
as:aP= *_i32(a,uint32(k+B<<2))
C=f
D=O
au:if A<h{F=D
goto a
}
am=aP+h<<1+C<<6
if al==0{goto av
}
P=am
an=h
ao=D
ap=al
aw:aq=P+2
ar=1
as=an+ar
aQ=int32(*_u16(a,uint32(P)))
at=ao+base.B2i32(aQ!=0)
au=ap-ar
if au!=0{P=aq
an=as
ao=at
ap=au
goto aw
}
av=aq
aw=as
Q=at
ax:if uint32(ag)<uint32(ak){F=Q
goto a
}
s=av
ax=aj-aw
ay=Q
ay:aR=int32(*_u16(a,uint32(s)))
E=0
aS=int32(*_u16(a,uint32(s+2)))
az=4
aT=int32(*_u16(a,uint32(s+az)))
aU=int32(*_u16(a,uint32(s+6)))
aA=ay+base.B2i32(aR!=E)+base.B2i32(aS!=E)+base.B2i32(aT!=E)+base.B2i32(aU!=E)
aB=ax-az
if aB!=0{s=s+8
ax=aB
ay=aA
goto ay
}
F=aA
a:if i!=C{C=C+1
D=F
goto au
}
R=F
goto at
av:av=am
aw=h
Q=D
goto ax
}
func Fn2754(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,bT,bU,bV,b,bW,H,c,bX,g,bY,bZ,o,b0,b1,I int32
var J,aC,af,b2,ag,aD,ah,ai,b3,aE,b4,aF,u,aj,K,b5 int32
var h,b6,b7,p,b8,b9,L,aG,aH,ca,aI,i,aJ,ak,aK,aL int32
var aM,al,cb,v,aN,cc,aO,N,aP,cd,O,am,aQ,P,aR,ce int32
var cf,aS,an,cg,ch,Q,w,aT,e,ci,cj,ck,d,cl,cm,cn int32
var co,aU,aV,cp,aW,aX,aY,cq,aZ,cr,cs,ct,a0,cu,a1,j int32
var a2,ao,a3,a4,a5,ap,cv,x,a6,cw,a7,R,a8,cx,S,aq int32
var a9,T,ba,cy,cz,bb,ar,cA,cB,U,y,q,bc,bd,cC,be int32
var cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,cV,cW,bf,cX,bg,k,bh,as,bi,bj,bk,bl,V,bm int32
var cY,bn,W,bo,cZ,X,at,bp,Y,bq,c0,c1,br,au,c2,c3 int32
var Z,z,bs,c4,bt,l,bu,av,bv,bw,bx,by,aa,bz,c5,bA int32
var ab,bB,c6,ac,aw,bC,ad,bD,c7,c8,bE,ax,c9,da,ae,A int32
var f,ay,db,dc,dd,bF,bG,de,B,df,dg,dh,C,di,dj,dk int32
var bH,dl,dm,dn,do,r,bI,dp,dq,bJ,bK,bL,bM,D,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,dA,az,bN,dB,n,bO,aA,dC,bP int32
var dD,s,dE,bQ,dF,dG,aB,bR,bS,dH,dI,dJ,t,dK,dL,E int32
var F int32
_,_,_,_,_,_,_=ci,cr,cD,cH,cL,cP,cT
G=0
bT=m.G0
bU=m.G4
if bT-bU<65536{goto o
}
bV=m.G0
b=bV-80
m.G0=b
bW= *_i32(a,uint32(l1))
H=Fn37997(m,bW)
a=m.M
*_i32(a,uint32(l0))=0
c=Fn11413(m,20)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if c==0{E=8399529
goto d
}
g=Fn11413(m,H+1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(c))=g
if g==0{goto p
}
if H!=0{goto q
}
r:o=0
*_u8(a,uint32(H+g))=uint8(o)
*_i32(a,uint32(c)+8)=o
b0= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+4)=b0
b1= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(c)+12)=b1
*_i32(a,uint32(b)+76)=o
I=Fn37997(m,g)
a=m.M
J=9274133
Fn37763(m)
a=m.M
aC=Fn37989(m,J,61)
a=m.M
if J==aC{goto s
}
af=aC-J
b2=int32(*_u8(a,uint32(af)+uint32(_consts[5])))
if b2!=0{u=o
goto e
}
ag= *(*int32)(unsafe.Add(a,_consts[6]))
if ag==0{u=o
goto e
}
aD= *_i32(a,uint32(ag))
if aD==0{u=o
goto e
}
ah=aD
ai=ag+4
t:b3=Fn38000(m,J,ah,af)
a=m.M
if b3==0{goto u
}
v:aF= *_i32(a,uint32(ai))
if aF!=0{ah=aF
ai=ai+4
goto t
}
u=o
e:aj=u
w:if aj!=0{goto x
}
K=9418388
y:b5=Fn37997(m,K)
a=m.M
h=Fn11474(m,b5+1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if h!=0{goto z
}
bF=8534773
A: *_i32(a,uint32(l0))=bF
B=G
f:Fn38023(m,g)
a=m.M
Fn11415(m,B)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
Fn38023(m,c)
a=m.M
dg= *_i32(a,uint32(l0))
if dg!=0{F=0
goto g
}
E=8934203
d: *_i32(a,uint32(l0))=E
F=0
g:m.G0=b+80
return F
o:base.Wasm_trap_unreachable()
for{}
a:return 0
p:Fn38023(m,c)
a=m.M
E=8534773
goto d
q:bZ= *_i32(a,uint32(l1))
base.MemoryCopy(m,g,bZ,H)
goto r
B:dh=Fn37997(m,f)
a=m.M
C=Fn11413(m,dh+1)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(c)+8)=C
if C==0{goto C
}
dk=Fn37997(m,f)
a=m.M
bH=dk+1
if bH!=0{goto D
}
E:Fn11415(m,f)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(l1)+8)
dn= *_i32(a,uint32(dm))
do=m.G0
r=do-32
m.G0=r
if C!=0{goto F
}
bJ=6
G:m.G0=r+32
if bJ==0{goto H
}
I:dK= *_i32(a,uint32(c))
Fn38023(m,dK)
a=m.M
dL= *_i32(a,uint32(c)+8)
Fn38023(m,dL)
a=m.M
Fn38023(m,c)
a=m.M
E=8478879
goto d
J:bG=0
*_i32(a,uint32(l0))=bG
if f==bG{B=G
goto f
}
de=int32(*_u8(a,uint32(f)))
if de!=0{goto B
}
B=f
goto f
s:aj=0
goto w
K:u=aE+1
goto e
u:aE=ah+af
b4=int32(*_u8(a,uint32(aE)))
if b4==61{goto K
}
goto v
x:K=aj
goto y
z:b7=0
*_u8(a,uint32(h))=uint8(b7)
p=Fn11474(m,I+1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if p==0{goto L
}
if I!=0{goto M
}
N:L=0
*_u8(a,uint32(I+p))=uint8(L)
aG=1
aH=b+76
ca=m.G0
aI=256
i=ca-aI
m.G0=i
base.MemoryFill(m,i,L,aI)
aJ=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if aJ!=0{goto O
}
P:al=0
if p==al{goto Q
}
v=p
R:aN=int32(*_u8(a,uint32(v)))
if aN==0{Q=v
w=al
goto h
}
cc=int32(*_u8(a,uint32(aN+i)))
if cc!=0{goto S
}
O=v
T:am=O
aQ=1
U:if aQ==0{Q=am
w=O
goto h
}
P=am+1
aR=int32(*_u8(a,uint32(P)))
ce=int32(*_u8(a,uint32(i+aR)))
if ce==0{am=P
aQ=aR
goto U
}
cf=0
*_u8(a,uint32(P))=uint8(cf)
aS=P
V:an=aS+1
cg=int32(*_u8(a,uint32(an)))
ch=int32(*_u8(a,uint32(i+cg)))
if ch!=0{aS=an
goto V
}
Q=an
w=O
h: *_i32(a,uint32(aH))=Q
m.G0=i+256
if w==0{f=L
ay=aG
goto l
}
aT=L
e=w
W: *_i32(a,uint32(b)+72)=0
ci=Fn37985(m,h,K)
a=m.M
cj=Fn37997(m,K)
a=m.M
ck=Fn37997(m,e)
a=m.M
d=Fn2757(m,aT,cj+ck+8)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if d==0{goto X
}
co=int32(*_u8(a,uint32(e)))
if co==47{goto m
}
aU=47
aV=Fn37989(m,e,aU)
a=m.M
cp=int32(*_u8(a,uint32(aV)))
if cp==aU{goto Y
}
aW=0
Z:if aW!=0{goto m
}
aX=92
aY=Fn37989(m,e,aX)
a=m.M
cq=int32(*_u8(a,uint32(aY)))
if cq==aX{goto aa
}
aZ=0
ab:if aZ==0{goto ac
}
m:cr=Fn37985(m,d,e)
a=m.M
cs=Fn14106(m,d,4)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto b
}
ac:a0=b+72
cu=m.G0
a1=256
j=cu-a1
m.G0=j
base.MemoryFill(m,j,int32(0),a1)
a2=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if a2!=0{goto ad
}
ae:ap=0
if h==ap{goto af
}
x=h
ag:a6=int32(*_u8(a,uint32(x)))
if a6==0{U=x
y=ap
goto i
}
cw=int32(*_u8(a,uint32(a6+j)))
if cw!=0{goto ah
}
S=x
ai:aq=S
a9=1
aj:if a9==0{U=aq
y=S
goto i
}
T=aq+1
ba=int32(*_u8(a,uint32(T)))
cy=int32(*_u8(a,uint32(j+ba)))
if cy==0{aq=T
a9=ba
goto aj
}
cz=0
*_u8(a,uint32(T))=uint8(cz)
bb=T
ak:ar=bb+1
cA=int32(*_u8(a,uint32(ar)))
cB=int32(*_u8(a,uint32(j+cA)))
if cB!=0{bb=ar
goto ak
}
U=ar
y=S
i: *_i32(a,uint32(a0))=U
m.G0=j+256
if y!=0{goto al
}
am:bs=b+76
c4=m.G0
bt=256
l=c4-bt
m.G0=l
base.MemoryFill(m,l,int32(0),bt)
bu=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if bu!=0{goto an
}
ao:by=0
aa= *_i32(a,uint32(bs))
bz=int32(*_u8(a,uint32(aa)))
if bz==0{ae=aa
A=by
goto j
}
c5=int32(*_u8(a,uint32(bz+l)))
if c5!=0{goto ap
}
ac=aa
aq:aw=ac
bC=1
ar:if bC==0{ae=aw
A=ac
goto j
}
ad=aw+1
bD=int32(*_u8(a,uint32(ad)))
c7=int32(*_u8(a,uint32(l+bD)))
if c7==0{aw=ad
bC=bD
goto ar
}
c8=0
*_u8(a,uint32(ad))=uint8(c8)
bE=ad
as:ax=bE+1
c9=int32(*_u8(a,uint32(ax)))
da=int32(*_u8(a,uint32(l+c9)))
if da!=0{bE=ax
goto as
}
ae=ax
A=ac
j: *_i32(a,uint32(bs))=ae
m.G0=l+256
if A!=0{aT=d
e=A
goto W
}
f=d
ay=aG
l:Fn11415(m,h)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn11415(m,p)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if ay==0{goto J
}
Fn11415(m,f)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bF=8478801
goto A
L:Fn11415(m,h)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l0))=8534773
B=G
goto f
M:base.MemoryCopy(m,p,g,I)
goto N
O:ak=9360478
aK=aJ
at:aL=1
*_u8(a,uint32(aK+i))=uint8(aL)
aM=int32(*_u8(a,uint32(ak)))
if aM!=0{ak=ak+aL
aK=aM
goto at
}
goto P
Q:cb= *_i32(a,uint32(aH))
v=cb
goto R
S:aO=v
au:N=aO+1
aP=int32(*_u8(a,uint32(N)))
cd=int32(*_u8(a,uint32(i+aP)))
if cd!=0{aO=N
goto au
}
if aP==0{Q=N
w=al
goto h
}
O=N
goto T
av:f=d
ay=0
goto l
X:Fn11415(m,p)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn11415(m,h)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(l0))=8478845
B=G
goto f
b:goto av
Y:aW=aV
goto Z
aa:aZ=aY
goto ab
ad:ao=9362625
a3=a2
aw:a4=1
*_u8(a,uint32(a3+j))=uint8(a4)
a5=int32(*_u8(a,uint32(ao)))
if a5!=0{ao=ao+a4
a3=a5
goto aw
}
goto ae
af:cv= *_i32(a,uint32(a0))
x=cv
goto ag
ah:a7=x
ax:R=a7+1
a8=int32(*_u8(a,uint32(R)))
cx=int32(*_u8(a,uint32(j+a8)))
if cx!=0{a7=R
goto ax
}
if a8==0{U=R
y=ap
goto i
}
S=R
goto ai
al:q=y
ay:bc=46
bd=Fn37989(m,e,bc)
a=m.M
cC=int32(*_u8(a,uint32(bd)))
if cC==bc{goto az
}
be=0
aA:if be!=0{goto aB
}
*_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b)+48)=q
cH=Fn37959(m,d,8863832,b+48)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn14106(m,d,4)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ==0{goto b
}
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=q
cL=Fn37959(m,d,9153770,b+32)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn14106(m,d,4)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto b
}
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=q
cP=Fn37959(m,d,9138888,b+16)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn14106(m,d,4)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto b
}
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=q
cT=Fn37959(m,d,8478789,b)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn14106(m,d,4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto b
}
aC:bf=b+72
cX=m.G0
bg=256
k=cX-bg
m.G0=k
base.MemoryFill(m,k,int32(0),bg)
bh=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if bh!=0{goto aD
}
aE:bl=0
V= *_i32(a,uint32(bf))
bm=int32(*_u8(a,uint32(V)))
if bm==0{Z=V
z=bl
goto k
}
cY=int32(*_u8(a,uint32(bm+k)))
if cY!=0{goto aF
}
X=V
aG:at=X
bp=1
aH:if bp==0{Z=at
z=X
goto k
}
Y=at+1
bq=int32(*_u8(a,uint32(Y)))
c0=int32(*_u8(a,uint32(k+bq)))
if c0==0{at=Y
bp=bq
goto aH
}
c1=0
*_u8(a,uint32(Y))=uint8(c1)
br=Y
aI:au=br+1
c2=int32(*_u8(a,uint32(au)))
c3=int32(*_u8(a,uint32(k+c2)))
if c3!=0{br=au
goto aI
}
Z=au
z=X
k: *_i32(a,uint32(bf))=Z
m.G0=k+256
if z!=0{q=z
goto ay
}
goto am
az:be=bd
goto aA
aB: *_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=q
cD=Fn37959(m,d,8609615,b- -64)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=Fn14106(m,d,4)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF!=0{goto aC
}
goto b
aD:as=9362625
bi=bh
aJ:bj=1
*_u8(a,uint32(bi+k))=uint8(bj)
bk=int32(*_u8(a,uint32(as)))
if bk!=0{as=as+bj
bi=bk
goto aJ
}
goto aE
aF:bn=V
aK:W=bn+1
bo=int32(*_u8(a,uint32(W)))
cZ=int32(*_u8(a,uint32(k+bo)))
if cZ!=0{bn=W
goto aK
}
if bo==0{Z=W
z=bl
goto k
}
X=W
goto aG
an:av=9360478
bv=bu
aL:bw=1
*_u8(a,uint32(bv+l))=uint8(bw)
bx=int32(*_u8(a,uint32(av)))
if bx!=0{av=av+bw
bv=bx
goto aL
}
goto ao
ap:bA=aa
aM:ab=bA+1
bB=int32(*_u8(a,uint32(ab)))
c6=int32(*_u8(a,uint32(l+bB)))
if c6!=0{bA=ab
goto aM
}
if bB==0{ae=ab
A=by
goto j
}
ac=ab
goto aq
C:Fn38023(m,g)
a=m.M
Fn11415(m,f)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn38023(m,c)
a=m.M
E=8827521
goto d
D:base.MemoryCopy(m,C,f,bH)
goto E
F:bI=0
*_i32(a,uint32(r)+16)=bI
*_i32(a,uint32(r)+12)=C
*_i32(a,uint32(r))=4
dp=Fn30767(m,dn,r,bI,c+16,1)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
bJ=dp
goto G
H:bK= *_i32(a,uint32(c)+8)
bL=Fn38006(m,bK,9153775)
a=m.M
if bL==0{goto aN
}
D=bL
aO:dr=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*_u8(a,uint32(D)+4)=uint8(dr)
ds= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(D))=ds
dt= *_i32(a,uint32(c)+8)
du=Fn14106(m,dt,4)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du!=0{goto aP
}
aQ:az= *_i32(a,uint32(c)+16)
bN= *_i32(a,uint32(c)+8)
dB=m.G0
n=dB-48
m.G0=n
if bN==0{goto aR
}
*_i32(a,uint32(n)+24)=bN
*_i32(a,uint32(n)+12)=4
bO=0
*_i32(a,uint32(n)+28)=bO
if az==bO{goto aS
}
aA= *_i32(a,uint32(az)+96)
if aA==0{goto aT
}
dC= *_i32(a,uint32(aA)+4)
bP=Fn30747(m,dC,n+12,n+44)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if bP!=0{t=bP
goto c
}
s= *_i32(a,uint32(n)+44)
dE= *_i32(a,uint32(aA)+12)
bQ= *_i32(a,uint32(dE)+80)
if bQ!=0{goto aU
}
aB=7
aV:if s==0{t=aB
goto c
}
bR= *_i32(a,uint32(s)+28)
bS= *_i32(a,uint32(s)+24)
if bS!=0{goto aW
}
n:dI= *_i32(a,uint32(bR)+8)
m.T0[dI].(func(*base.Module,int32,int32))(m,bR,s)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
t=aB
c:m.G0=n+48
if t==0{F=c
goto g
}
goto I
aN:bM=Fn38006(m,bK,9138893)
a=m.M
if bM==0{F=c
goto g
}
D=bM
goto aO
aP:dw=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
*_u8(a,uint32(D)+4)=uint8(dw)
dx= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(D))=dx
dy= *_i32(a,uint32(c)+8)
dz=Fn14106(m,dy,4)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz!=0{F=c
goto g
}
goto aQ
aR:t=6
goto c
aS:t=35
goto c
aT:t=34
goto c
aU:dF=m.T0[bQ].(func(*base.Module,int32,int32)int32)(m,az,s)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
aB=dF
goto aV
aW:m.T0[bS].(func(*base.Module,int32))(m,s)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto n
goto n
}
func Fn2903(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,ai,aj,ak,aA,g,O,x,d,y,al,P,z,e,A,Q int32
var B,C,am,an,ao,ap,D,E,F,G,aq,ar,as,at,H,I int32
var J,K,au,av,aw,L,h,i,b,j,R,k,f,l,S,n int32
var o,p,q,r,s,t,u,v,w,N,ax,ay,aB,c,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,az,aC int32
ah= *_i32(a,uint32(l1)+12)
ai= *_i32(a,uint32(l1)+4)
aj= *_i32(a,uint32(l1)+8)
ak= *_i32(a,uint32(l1))
aA= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
d=3
y=base.I32_rotl(ak+aA+(g&(O^x)^O),d)
al= *_i32(a,uint32(l1)+16)
P=7
z=base.I32_rotl(O+ai+(y&(g^x)^x),P)
e=11
A=base.I32_rotl(x+aj+(z&(y^g)^g),e)
Q=19
B=base.I32_rotl(g+ah+(A&(y^z)^y),Q)
C=base.I32_rotl(y+al+(B&(z^A)^z),d)
am= *_i32(a,uint32(l1)+32)
an= *_i32(a,uint32(l1)+28)
ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(l1)+20)
D=base.I32_rotl(z+ap+(C&(B^A)^A),P)
E=base.I32_rotl(A+ao+(D&(B^C)^B),e)
F=base.I32_rotl(B+an+(E&(D^C)^C),Q)
G=base.I32_rotl(C+am+(F&(E^D)^D),d)
aq= *_i32(a,uint32(l1)+48)
ar= *_i32(a,uint32(l1)+44)
as= *_i32(a,uint32(l1)+40)
at= *_i32(a,uint32(l1)+36)
H=base.I32_rotl(D+at+(G&(E^F)^E),P)
I=base.I32_rotl(E+as+(H&(F^G)^F),e)
J=base.I32_rotl(F+ar+(I&(H^G)^G),Q)
K=base.I32_rotl(G+aq+(J&(H^I)^H),d)
au= *_i32(a,uint32(l1)+60)
av= *_i32(a,uint32(l1)+56)
aw= *_i32(a,uint32(l1)+52)
L=base.I32_rotl(H+aw+(K&(I^J)^I),P)
h=base.I32_rotl(I+av+(L&(J^K)^J),e)
i=base.I32_rotl(J+au+(h&(K^L)^K),Q)
b=1518500249
j=base.I32_rotl(ak+K+(i&(h|L)|h&L)+b,d)
R=5
k=base.I32_rotl(L+al+(j&(h|i)|h&i)+b,R)
f=9
l=base.I32_rotl(h+am+(k&(i|j)|i&j)+b,f)
S=13
n=base.I32_rotl(i+aq+(l&(k|j)|k&j)+b,S)
o=base.I32_rotl(ai+j+(n&(k|l)|k&l)+b,d)
p=base.I32_rotl(k+ap+(o&(l|n)|l&n)+b,R)
q=base.I32_rotl(l+at+(p&(n|o)|n&o)+b,f)
r=base.I32_rotl(n+aw+(q&(p|o)|p&o)+b,S)
s=base.I32_rotl(aj+o+(r&(p|q)|p&q)+b,d)
t=base.I32_rotl(p+ao+(s&(q|r)|q&r)+b,R)
u=base.I32_rotl(q+as+(t&(r|s)|r&s)+b,f)
v=base.I32_rotl(r+av+(u&(t|s)|t&s)+b,S)
w=base.I32_rotl(ah+s+(v&(t|u)|t&u)+b,d)
N=base.I32_rotl(t+an+(w&(u|v)|u&v)+b,R)
ax=base.I32_rotl(u+ar+(N&(v|w)|v&w)+b,f)
ay=base.I32_rotl(v+au+(ax&(N|w)|N&w)+b,S)
aB=ay^ax
c=1859775393
T=base.I32_rotl(ak+w+(aB^N)+c,d)
U=base.I32_rotl(N+am+(T^aB)+c,f)
V=base.I32_rotl(ax+al+(U^(T^ay))+c,e)
W=15
X=base.I32_rotl(ay+aq+(U^T^V)+c,W)
Y=base.I32_rotl(aj+T+(V^U^X)+c,d)
Z=base.I32_rotl(U+as+(X^V^Y)+c,f)
aa=base.I32_rotl(V+ao+(Z^(X^Y))+c,e)
ab=base.I32_rotl(X+av+(Z^Y^aa)+c,W)
ac=base.I32_rotl(ai+Y+(aa^Z^ab)+c,d)
ad=base.I32_rotl(Z+at+(ab^aa^ac)+c,f)
ae=base.I32_rotl(aa+ap+(ad^(ab^ac))+c,e)
af=base.I32_rotl(ab+aw+(ad^ac^ae)+c,W)
ag=base.I32_rotl(ah+ac+(ae^ad^af)+c,d)
*_i32(a,uint32(l0))=ag+aA
az=base.I32_rotl(ad+ar+(af^ae^ag)+c,f)
*_i32(a,uint32(l0)+12)=O+az
aC=base.I32_rotl(ae+an+(af^ag^az)+c,e)
*_i32(a,uint32(l0)+8)=x+aC
*_i32(a,uint32(l0)+4)=g+base.I32_rotl(af+au+(az^ag^aC)+c,W)
return
}
func Fn2927(m*base.Module,l0 int32,l1 int32){a:=m.M
var ci,b,P,Q,R,S,T,cj,ck,j,U,g,V,k,W,l int32
var X,n,Y,Z,aa,ab,ac,o,ad,ba,ae,bb,af,p,ag,cl int32
var bc,cm,bd,be,bf,bg,cn,co,bh,bi,bj,bk,bl,bm,bn,q int32
var ah,c,ai,h,aj,r,ak,s,al,t,am,u,an,bo,ao,bp int32
var ap,aq,ar,v,as,cp,at,cq,bq,cr,br,bs,au,bt,cs,ct int32
var cu,bu,bv,bw,bx,by,bz,bA,w,av,d,aw,x,ax,y,ay int32
var az,aA,z,aB,aC,aD,A,aE,bB,aF,bC,aG,B,aH,cv,aI int32
var cw,bD,bE,cx,bF,bG,bH,bI,cy,cz,cA,bJ,bK,bL,bM,bN int32
var bO,bP,i,aJ,e,aK,C,aL,D,aM,E,aN,F,aO,G,aP int32
var bQ,aQ,bR,aR,aS,aT,H,aU,cB,aV,cC,bS,cD,bT,bU,bV int32
var bW,cE,cF,cG,bX,bY,bZ,b0,b1,b2,b3,I,aW,f,aX,J int32
var aY,K,aZ,a0,a1,a2,a3,L,a4,N,a5,b4,a6,b5,a7,O int32
var a8,cH,a9,cI,b6,cJ,b7,b8,b9,ca,cK,cL,cM,cb,cc,cd int32
var ce,cf,cg,ch int32
var cN,cO,cP,cQ,cR,cS,cT int64
ci=m.G0
b=ci+ -64
m.G0=b
P= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+12)
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(l0))
cj= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=cj
cN= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(b)+4)=cN
cO= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(b)+12)=cO
cP= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(b)+20)=cP
cQ= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+28)=cQ
cR= *_i64(a,uint32(l1)+36)
*_i64(a,uint32(b)+36)=cR
cS= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=cS
cT= *_i64(a,uint32(l1)+52)
*_i64(a,uint32(b)+52)=cT
ck= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=ck
U=Q
V= -16
W=Q
X=S
Y=P
aa=R
ac=R
ad=S
ae=T
af=T
ag=P
j=U
g=V
k=W
l=X
n=Y
Z=aa
ab=ac
o=ad
ba=ae
bb=af
p=ag
for{cl=int32(*_u8(a,uint32(g)+uint32(_consts[13])))
bc=2
cm= *_i32(a,uint32(b+cl<<(uint(bc)%32)))
bd=cm+(k^(Z^o)+bb)
be=int32(*_u8(a,uint32(g)+uint32(_consts[14])))
bf=32
bg=int32(int64(bd<<(uint(be)%32))+int64(p))+int32(uint32(bd)>>(uint(bf-be)%32))
cn=int32(*_u8(a,uint32(g)+uint32(_consts[15])))
co= *_i32(a,uint32(b+cn<<(uint(bc)%32)))
bh=co+(ba+(l^(ab|(j^ -1))))+1352829926
bi=int32(*_u8(a,uint32(g)+uint32(_consts[16])))
bj=int32(int64(bh<<(uint(bi)%32))+int64(n))+int32(uint32(bh)>>(uint(bf-bi)%32))
bk=10
bl=base.I32_rotl(ab,bk)
bm=base.I32_rotl(Z,bk)
bn=g+1
if bn!=0{U=bl
V=bn
W=bm
X=bj
Y=j
aa=o
ac=l
ad=bg
ae=n
af=p
ag=k
j=U
g=V
k=W
l=X
n=Y
Z=aa
ab=ac
o=ad
ba=ae
bb=af
p=ag
continue
}
break
break
}
ah=bl
ai=16
aj=bm
ak=bj
al=l
am=bg
an=k
ao=n
ap=p
ar=o
as=j
q=ah
c=ai
h=aj
r=ak
s=al
t=am
u=an
bo=ao
bp=ap
aq=ar
v=as
for{cp=int32(*_u8(a,uint32(c)+uint32(_consts[17])))
at=2
cq= *_i32(a,uint32(b+cp<<(uint(at)%32)))
bq=int32(uint32(c)>>(uint(at)%32))&1073741820
cr= *_i32(a,uint32(bq)+uint32(_consts[18]))
br=cq+(q&(r^s)^s+bo)+cr
bs=int32(*_u8(a,uint32(c)+uint32(_consts[19])))
au=32
bt=int32(int64(br<<(uint(bs)%32))+int64(v))+int32(uint32(br)>>(uint(au-bs)%32))
cs= *_i32(a,uint32(bq)+uint32(_consts[20]))
ct=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
cu= *_i32(a,uint32(b+ct<<(uint(at)%32)))
bu=cs+(cu+(h^t&(aq^h)+bp))
bv=int32(*_u8(a,uint32(c)+uint32(_consts[22])))
bw=int32(int64(bu<<(uint(bv)%32))+int64(u))+int32(uint32(bu)>>(uint(au-bv)%32))
bx=10
by=base.I32_rotl(s,bx)
bz=base.I32_rotl(aq,bx)
bA=c+1
if bA!=au{ah=by
ai=bA
aj=bz
ak=bt
al=r
am=bw
an=h
ao=v
ap=u
ar=t
as=q
q=ah
c=ai
h=aj
r=ak
s=al
t=am
u=an
bo=ao
bp=ap
aq=ar
v=as
continue
}
break
break
}
av=by
aw=32
ax=bz
ay=bt
aA=t
aB=h
aD=r
aE=bw
aF=v
aG=u
aH=q
w=av
d=aw
x=ax
y=ay
az=aA
z=aB
aC=aD
A=aE
bB=aF
bC=aG
B=aH
for{cv=int32(*_u8(a,uint32(d)+uint32(_consts[17])))
aI=2
cw= *_i32(a,uint32(b+cv<<(uint(aI)%32)))
bD= -1
bE=int32(uint32(d)>>(uint(aI)%32))&1073741820
cx= *_i32(a,uint32(bE)+uint32(_consts[18]))
bF=cw+(w^(y|(aC^bD))+bB)+cx
bG=int32(*_u8(a,uint32(d)+uint32(_consts[19])))
bH=32
bI=int32(int64(bF<<(uint(bG)%32))+int64(B))+int32(uint32(bF)>>(uint(bH-bG)%32))
cy= *_i32(a,uint32(bE)+uint32(_consts[20]))
cz=int32(*_u8(a,uint32(d)+uint32(_consts[21])))
cA= *_i32(a,uint32(b+cz<<(uint(aI)%32)))
bJ=cy+(cA+(x^(A|(az^bD))+bC))
bK=int32(*_u8(a,uint32(d)+uint32(_consts[22])))
bL=int32(int64(bJ<<(uint(bK)%32))+int64(z))+int32(uint32(bJ)>>(uint(bH-bK)%32))
bM=10
bN=base.I32_rotl(aC,bM)
bO=base.I32_rotl(az,bM)
bP=d+1
if bP!=48{av=bN
aw=bP
ax=bO
ay=bI
aA=A
aB=x
aD=y
aE=bL
aF=B
aG=z
aH=w
w=av
d=aw
x=ax
y=ay
az=aA
z=aB
aC=aD
A=aE
bB=aF
bC=aG
B=aH
continue
}
break
break
}
aJ=bN
aK=48
aL=bO
aM=bI
aN=A
aO=bL
aP=w
aQ=B
aR=z
aT=y
aU=x
i=aJ
e=aK
C=aL
D=aM
E=aN
F=aO
G=aP
bQ=aQ
bR=aR
aS=aT
H=aU
for{cB=int32(*_u8(a,uint32(e)+uint32(_consts[17])))
aV=2
cC= *_i32(a,uint32(b+cB<<(uint(aV)%32)))
bS=int32(uint32(e)>>(uint(aV)%32))&1073741820
cD= *_i32(a,uint32(bS)+uint32(_consts[18]))
bT=cC+(i^D&(aS^i)+bQ)+cD
bU=int32(*_u8(a,uint32(e)+uint32(_consts[19])))
bV=32
bW=int32(int64(bT<<(uint(bU)%32))+int64(G))+int32(uint32(bT)>>(uint(bV-bU)%32))
cE= *_i32(a,uint32(bS)+uint32(_consts[20]))
cF=int32(*_u8(a,uint32(e)+uint32(_consts[21])))
cG= *_i32(a,uint32(b+cF<<(uint(aV)%32)))
bX=cE+(cG+(C&(F^E)^E+bR))
bY=int32(*_u8(a,uint32(e)+uint32(_consts[22])))
bZ=int32(int64(bX<<(uint(bY)%32))+int64(H))+int32(uint32(bX)>>(uint(bV-bY)%32))
b0=10
b1=base.I32_rotl(aS,b0)
b2=base.I32_rotl(E,b0)
b3=e+1
if b3!=64{aJ=b1
aK=b3
aL=b2
aM=bW
aN=F
aO=bZ
aP=i
aQ=G
aR=H
aT=D
aU=C
i=aJ
e=aK
C=aL
D=aM
E=aN
F=aO
G=aP
bQ=aQ
bR=aR
aS=aT
H=aU
continue
}
break
break
}
aW=b1
aX=64
aY=b2
aZ=bW
a1=F
a3=D
a4=i
a5=bZ
a6=G
a7=H
a8=C
I=aW
f=aX
J=aY
K=aZ
a0=a1
a2=a3
L=a4
N=a5
b4=a6
b5=a7
O=a8
for{cH=int32(*_u8(a,uint32(f)+uint32(_consts[17])))
a9=2
cI= *_i32(a,uint32(b+cH<<(uint(a9)%32)))
b6=int32(uint32(f)>>(uint(a9)%32))&1073741820
cJ= *_i32(a,uint32(b6)+uint32(_consts[18]))
b7=cI+(I^(a2^K)+b4)+cJ
b8=int32(*_u8(a,uint32(f)+uint32(_consts[19])))
b9=32
ca=int32(int64(b7<<(uint(b8)%32))+int64(L))+int32(uint32(b7)>>(uint(b9-b8)%32))
cK= *_i32(a,uint32(b6)+uint32(_consts[20]))
cL=int32(*_u8(a,uint32(f)+uint32(_consts[21])))
cM= *_i32(a,uint32(b+cL<<(uint(a9)%32)))
cb=cK+(cM+(N^(a0|(J^ -1))+b5))
cc=int32(*_u8(a,uint32(f)+uint32(_consts[22])))
cd=int32(int64(cb<<(uint(cc)%32))+int64(O))+int32(uint32(cb)>>(uint(b9-cc)%32))
ce=10
cf=base.I32_rotl(a2,ce)
cg=base.I32_rotl(a0,ce)
ch=f+1
if ch!=80{aW=cf
aX=ch
aY=cg
aZ=ca
a1=N
a3=K
a4=I
a5=cd
a6=L
a7=O
a8=J
I=aW
f=aX
J=aY
K=aZ
a0=a1
a2=a3
L=a4
N=a5
b4=a6
b5=a7
O=a8
continue
}
break
break
}
*_i32(a,uint32(l0)+16)=cd+T+K
*_i32(a,uint32(l0)+12)=O+P+ca
*_i32(a,uint32(l0)+8)=J+Q+L
*_i32(a,uint32(l0)+4)=cg+R+I
*_i32(a,uint32(l0))=N+S+cf
base.MemoryFill(m,b,int32(0),int32(64))
m.G0=b- -64
return
}
func Fn3851(m*base.Module,l0 int32)int32{a:=m.M
var c,al,b,am,an,o,l,p,ao,H,ap,q,aq,ar,as,I int32
var at,r,au,av,s,J,aw,ax,t,ay,az,aA,aB,K,aC,aD int32
var u,aE,aF,aG,aH,aI,aJ,L,aK,aL,v,aM,aN,aO,aP,aQ int32
var N,aR,aS,aT,w,aU,aV,O,aW,aX,f,aY,aZ,a0,a1,a2 int32
var P,a3,a4,a5,a6,a7,a8,a9,n,ba,bb,bc,Q,bd,be,R int32
var bf,bg,x,bh,bi,bj,bk,bl,S,bm,bn,bo,d,bp,g,y int32
var bq,z,br,bs,bt,bu,bv,T,bw,bx,by,h,bz,A,bA,bB int32
var U,B,V,bC,bD,C,bE,bF,bG,bH,bI,W,bJ,bK,bL,i int32
var j,bM,bN,bO,X,bP,bQ,D,bR,bS,bT,Y,bU,E,bV,bW int32
var Z,F,aa,bX,bY,ab,bZ,ac,b0,b1,b2,ad,b3,ae,b4,b5 int32
var af,ag,k,b6,ah,ai,aj,G,b7,ak,b8,b9,e,ca,cb,cc int32
var cd,ce,cf int32
var cg int64
c= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(c)+4)
b=Fn3826(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if b==0{goto k
}
o= *_i32(a,uint32(c)+4)
l= *_i32(a,uint32(o)+4)
if l!=0{goto l
}
*_i32(a,uint32(o))=b
H=o
m: *_i32(a,uint32(H)+4)=b
ap= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(b)+4)=ap
q=Fn3864(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if q==0{goto n
}
I= *_i32(a,uint32(q)+56)
if I==10{goto o
}
s=q
J=I
p:switch J-1{case 0:goto q
default:case 11:goto r
}
b:ak=12
*_i32(a,uint32(l0)+164)=ak
b8= *_i32(a,uint32(l0)+20)
b9=1
*_u8(a,uint32(b8)+51)=uint8(b9)
e=ak
d:return e
a:return 0
k:an=0
*_u8(a,uint32(l0)+160)=uint8(an)
*_i32(a,uint32(l0)+164)=2
return 1
l:p= *_i32(a,uint32(l)+40)
if p!=0{goto s
}
t: *_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+44)=l
*_i32(a,uint32(l)+40)=b
ao= *_i32(a,uint32(c)+4)
H=ao
goto m
s: *_i32(a,uint32(p)+44)=b
goto t
n:ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+52)
return as
u:ce= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(ce)+52)
return cf
v:cc= *_i32(a,uint32(l0))
cd= *_i32(a,uint32(cc)+52)
return cd
w:ca= *_i32(a,uint32(l0))
cb= *_i32(a,uint32(ca)+52)
return cb
g:ag= *_i32(a,uint32(c)+4)
k= *_i32(a,uint32(ag)+24)
b6= *_i32(a,uint32(c)+8)
if b6==0{G=k&261632+512|k&-261633
goto h
}
ah= *_i32(a,uint32(c)+12)
if 262144<=uint32(k){goto x
}
ai=512
if ah!=1{goto y
}
aj=k&511|ai
z:G=aj
h: *_i32(a,uint32(ag)+24)=G
A:Fn3865(m,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
return 0
e:bM= *_i32(a,uint32(i)+56)
switch bM-1{case 0,4:goto B
default:goto b
}
i:if V!=12{goto b
}
bC= *_i32(a,uint32(U)+12)
if bC!=61{goto b
}
Fn3865(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
C=Fn3864(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if C==0{goto C
}
bH= *_i32(a,uint32(C)+56)
if bH!=10{i=C
j=B
goto e
}
Fn3865(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
W=Fn3864(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if W!=0{i=W
j=B
goto e
}
bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(bK)+52)
return bL
c:bp= *_i32(a,uint32(d)+56)
switch bp-12{case 0:goto D
default:goto b
case 10:goto g
}
E:Fn3865(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
n=Fn3864(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if n==0{goto F
}
Q= *_i32(a,uint32(n)+56)
if Q!=1{goto G
}
cg= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+16)=cg
*_i64(a,uint32(w))=0
bd= *_i32(a,uint32(l0)+8)
be= *_i32(a,uint32(bd)+4)
R=Fn3909(m,n,w,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if R!=0{e=R
goto d
}
Fn3865(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
x=Fn3864(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if x==0{goto H
}
bk= *_i32(a,uint32(x)+56)
if bk!=10{d=x
goto c
}
Fn3865(m,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
S=Fn3864(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if S!=0{d=S
goto c
}
bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn)+52)
return bo
I:a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(a7)+52)
return a8
q: *_i32(a,uint32(b))=5
w=b+8
aU= *_i32(a,uint32(l0)+8)
aV= *_i32(a,uint32(aU)+4)
O=Fn3909(m,s,w,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if O!=0{e=O
goto d
}
Fn3865(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f=Fn3864(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if f==0{goto J
}
a1= *_i32(a,uint32(f)+56)
switch a1-10{case 0:goto K
default:d=f
goto c
case 2:goto L
}
r:aw= *_i32(a,uint32(s)+12)
if aw!=124{goto b
}
Fn3865(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
t=Fn3864(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if t==0{goto M
}
aB= *_i32(a,uint32(t)+56)
if aB!=1{goto b
}
*_i32(a,uint32(b))=5
K=2
aC= *_i32(a,uint32(l0)+8)
aD= *_i32(a,uint32(aC)+4)
u=Fn3779(m,aD,K)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+16)=u
if u==0{e=K
goto d
}
aF=42
*_u8(a,uint32(u))=uint8(aF)
aG= *_i32(a,uint32(b)+16)
aH=0
*_u8(a,uint32(aG)+1)=uint8(aH)
*_i32(a,uint32(b)+20)=1
aI= *_i32(a,uint32(l0)+8)
aJ= *_i32(a,uint32(aI)+4)
L=Fn3909(m,t,b+8,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if L!=0{e=L
goto d
}
Fn3865(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
v=Fn3864(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if v==0{goto N
}
aP= *_i32(a,uint32(v)+56)
if aP!=10{d=v
goto c
}
Fn3865(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
N=Fn3864(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if N!=0{d=N
goto c
}
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS)+52)
return aT
o:Fn3865(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
r=Fn3864(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if r==0{goto I
}
av= *_i32(a,uint32(r)+56)
s=r
J=av
goto p
M:az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(az)+52)
return aA
N:aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN)+52)
return aO
J:aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+52)
return a0
L:a6= *_i32(a,uint32(f)+12)
if a6==124{goto E
}
d=f
goto c
K:Fn3865(m,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
P=Fn3864(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if P!=0{d=P
goto c
}
a4= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(a4)+52)
return a5
F:bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb)+52)
return bc
G: *_i32(a,uint32(b)+24)=2
U=n
B=b+24
V=Q
goto i
H:bi= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(bi)+52)
return bj
D:g=b+24
y= *_i32(a,uint32(d)+12)
switch y-36{case 0:goto O
case 1,2,3,4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24:goto b
case 6:goto P
case 25:goto Q
default:}
switch y-124{case 0:goto R
case 1:goto b
case 2:h=1
goto f
default:}
if y!=94{goto b
}
h=3
f: *_i32(a,uint32(g))=h
Fn3865(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
A=Fn3864(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if A==0{goto w
}
bB= *_i32(a,uint32(A)+56)
U=A
B=g
V=bB
goto i
R:h=2
goto f
Q: *_i32(a,uint32(g))=0
Fn3865(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
z=Fn3864(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if z==0{goto S
}
bu= *_i32(a,uint32(z)+56)
if bu!=10{i=z
j=g
goto e
}
Fn3865(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
T=Fn3864(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if T!=0{i=T
j=g
goto e
}
bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(bx)+52)
return by
P:h=5
goto f
O:h=4
goto f
S:bs= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(bs)+52)
return bt
C:bF= *_i32(a,uint32(l0))
bG= *_i32(a,uint32(bF)+52)
return bG
B:bN= *_i32(a,uint32(l0)+8)
bO= *_i32(a,uint32(bN)+4)
X=Fn3909(m,i,j+8,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if X!=0{e=X
goto d
}
Fn3865(m,l0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
D=Fn3864(m,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if D==0{goto T
}
Y= *_i32(a,uint32(D)+56)
if Y==10{goto U
}
Z=D
F=Y
V:if F==22{goto g
}
aa=1
if F!=aa{goto b
}
bX= *_i32(a,uint32(Z)+12)
bY=int32(*_u8(a,uint32(bX)))
switch bY-105{case 0:ab=aa
goto j
default:goto b
case 10:goto W
}
T:bS= *_i32(a,uint32(l0))
bT= *_i32(a,uint32(bS)+52)
return bT
U:Fn3865(m,l0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
E=Fn3864(m,l0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if E==0{goto v
}
bW= *_i32(a,uint32(E)+56)
Z=E
F=bW
goto V
j: *_i32(a,uint32(j)+4)=ab
Fn3865(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ac=Fn3864(m,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if ac==0{goto X
}
ad= *_i32(a,uint32(ac)+56)
if ad==10{goto Y
}
af=ad
Z:if af!=22{goto b
}
goto g
W:ab=2
goto j
X:b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+52)
return b2
Y:Fn3865(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
ae=Fn3864(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if ae==0{goto u
}
b5= *_i32(a,uint32(ae)+56)
af=b5
goto Z
x:if ah!=1{goto A
}
G=k&-261633|512
goto h
y:aj=ai
goto z
}
func Fn5400(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,ab,d,ac,ad,ae,af,n,h,z,A,o,ag,ah,B,ai int32
var C,aj,p,ak,al,D,am,E,an,ao,F,G,ap,H,I,aq int32
var ar,as,J,e,at,au,K,q,av,aw,L,ax,N,ay,r,az int32
var aA,O,aB,P,aC,Q,s,aD,aE,R,aF,S,aG,aH,aI,aJ int32
var u,aK,aL,aM,aN,T,aO,aP,aQ,t,aR,aS,U,aT,V,aU int32
var aV,aW,aX,aY,f,g,j,k,v,aZ,a0,a1,i,l,x,a2 int32
var a3,a4,a5,a6,W,a7,X,a8,a9,ba,w,bb,bc,Y,bd,c int32
var y,Z,aa int64
b=0
ab=m.G0
d=ab-112
m.G0=d
ac= *_i32(a,uint32(l0)+64)
ad=int32(*_u16(a,uint32(ac)+38))
ae=Fn5380(m,ad,l1,l2,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{c=b
goto a
}
y=l1&15
if 12<uint64(y){goto g
}
n=l2+l4
h=l2+1
z=base.I32_wrap_i64(y)
switch z-7{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto g
default:}
A=0
if l4==A{f=A
g=b
j=b
k=b
goto d
}
o=Fn12010(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(d)+8)=n
*_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=o+20
Fn13879(m,8759116,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
B= *_i32(a,uint32(o)+4)
if B&64!=0{c=b
goto a
}
ai= *_i32(a,uint32(o))
C=ai-1
*_i32(a,uint32(o))=C
if C!=0{c=b
goto a
}
if B&128!=0{goto m
}
Fn11415(m,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
c=b
a:m.G0=d+112
return c
b:return 0
d:v=0
aZ= *_i32(a,uint32(l0)+36)
switch aZ&15-8{case 0:goto n
case 1:goto o
default:i=v
l=v
}
h: *_i32(a,uint32(l0)+56)=0
aa=0
*_i64(a,uint32(l0)+48)=aa
*_i64(a,uint32(l0)+40)=aa
if 9<uint64(y){goto e
}
x=l0+40
switch z-1{case 0,1,2,3,4,5:goto e
case 6:goto p
case 7:goto q
case 8:goto r
default:}
a5= *_i32(a,uint32(l0)+64)
a6=int32(*_u16(a,uint32(a5)+38))
W=a6
s: *_i32(a,uint32(l0)+36)=W
if i==0{goto f
}
a7= *_i32(a,uint32(i))
X=a7-1
*_i32(a,uint32(i))=X
if X==0{goto t
}
a9= *_i32(a,uint32(i)+4)
if a9&-1008!=0{goto f
}
Fn13207(m,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
f:w=1
if l==0{c=w
goto a
}
bb=int32(*_u8(a,uint32(l)+4))
if bb&64!=0{c=w
goto a
}
bc= *_i32(a,uint32(l))
Y=bc-1
*_i32(a,uint32(l))=Y
if Y!=0{c=w
goto a
}
Fn13315(m,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
c=w
goto a
i:f=0
g=b
j=u
k=b
goto d
u:f=0
g=b
j=b
k=base.I32_wrap_i64(Z)
goto d
g:Fn11511(m,l2,8539766,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
c=b
goto a
l:if l4!=1{goto v
}
aV=int32(*_u8(a,uint32(l3)+8))
if aV!=8{goto w
}
aX= *_i32(a,uint32(l3))
f=0
g=aX
j=b
k=b
goto d
k:if l1&128!=0{goto x
}
if l4==0{goto y
}
Q=l2+2
if 3<=uint32(l4){goto z
}
aH=int32(*_u8(a,uint32(l3)+8))
if aH!=6{goto A
}
aJ= *_i32(a,uint32(l3))
u=Fn12028(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if u==0{goto B
}
if l4!=2{goto i
}
aM=int32(*_u8(a,uint32(l3)+24))
switch aM-1{case 0:f=0
g=b
j=u
k=b
goto d
default:case 6:goto C
}
Fn11508(m,Q,7,l3+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
c=b
goto a
j:if l4!=1{goto D
}
ao=int32(*_u8(a,uint32(l3)+8))
if ao!=4{goto E
}
Z= *_i64(a,uint32(l3))
if 0<=Z{goto u
}
Fn11511(m,h,9434711,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
c=b
goto a
m:Fn38023(m,o)
a=m.M
c=b
goto a
D:p=Fn12010(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(d)+40)=n
*_i32(a,uint32(d)+36)=h
*_i32(a,uint32(d)+32)=p+20
Fn13879(m,8759116,d+32)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
D= *_i32(a,uint32(p)+4)
if D&64!=0{c=b
goto a
}
am= *_i32(a,uint32(p))
E=am-1
*_i32(a,uint32(p))=E
if E!=0{c=b
goto a
}
if D&128!=0{goto F
}
Fn11415(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
c=b
goto a
F:Fn38023(m,p)
a=m.M
c=b
goto a
E:F=int32(*_u8(a,uint32(l3)+8))
if F==10{goto G
}
H=l3
I=F
H:switch I&255-2{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6:goto O
case 7:goto P
case 8,9,13,15:goto Q
case 10:goto R
case 11:goto S
case 12:goto T
case 14:goto U
case 16:goto V
case 17:goto W
default:J=8793884
}
X:e=J
c: *_i32(a,uint32(d)+16)=e
Fn11510(m,h,8753489,d+16)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
c=b
goto a
V:J=8787396
goto X
J:e=8879606
goto c
I:e=8905609
goto c
Q:base.Wasm_trap_unreachable()
for{}
W:e=8524527
goto c
U:e=9023364
goto c
T:e=9017202
goto c
N:e=8423666
goto c
S:e=8952703
goto c
R:e=8952984
goto c
P:e=8987399
goto c
M:e=8850815
goto c
L:e=8524692
goto c
K:e=8482294
goto c
O:aq= *_i32(a,uint32(H))
ar= *_i32(a,uint32(aq)+16)
as= *_i32(a,uint32(ar)+4)
e=as+20
goto c
G:G= *_i32(a,uint32(l3))
ap=int32(*_u8(a,uint32(G)+16))
H=G+8
I=ap
goto H
x:K=0
if l4==K{f=K
g=b
j=b
k=b
goto d
}
q=Fn12010(m)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i32(a,uint32(d)+88)=n
*_i32(a,uint32(d)+84)=l2
*_i32(a,uint32(d)+80)=q+20
Fn13879(m,8759116,d+80)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
L= *_i32(a,uint32(q)+4)
if L&64!=0{c=b
goto a
}
ax= *_i32(a,uint32(q))
N=ax-1
*_i32(a,uint32(q))=N
if N!=0{c=b
goto a
}
if L&128!=0{goto Y
}
Fn11415(m,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
c=b
goto a
Y:Fn38023(m,q)
a=m.M
c=b
goto a
y:r=Fn12010(m)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
*_i32(a,uint32(d)+56)=n
*_i32(a,uint32(d)+52)=h
*_i32(a,uint32(d)+48)=r+20
Fn13879(m,8759260,d+48)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
O= *_i32(a,uint32(r)+4)
if O&64!=0{c=b
goto a
}
aB= *_i32(a,uint32(r))
P=aB-1
*_i32(a,uint32(r))=P
if P!=0{c=b
goto a
}
if O&128!=0{goto Z
}
Fn11415(m,r)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
c=b
goto a
Z:Fn38023(m,r)
a=m.M
c=b
goto a
z:s=Fn12010(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(d)+72)=n
*_i32(a,uint32(d)+68)=Q
*_i32(a,uint32(d)+64)=s+20
Fn13879(m,8759188,d- -64)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
R= *_i32(a,uint32(s)+4)
if R&64!=0{c=b
goto a
}
aF= *_i32(a,uint32(s))
S=aF-1
*_i32(a,uint32(s))=S
if S!=0{c=b
goto a
}
if R&128!=0{goto aa
}
Fn11415(m,s)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
c=b
goto a
aa:Fn38023(m,s)
a=m.M
c=b
goto a
A:Fn11508(m,h,4,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
c=b
goto a
B:Fn11510(m,h,8548867,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
c=b
goto a
C:T= *_i32(a,uint32(l3)+16)
aO= *_i32(a,uint32(T)+24)
if aO==0{goto i
}
aP= *_i32(a,uint32(u)+228)
if aP!=0{f=T
g=b
j=u
k=b
goto d
}
Fn11511(m,3,8639225,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
c=b
goto a
v:t=Fn12010(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(d)+104)=n
*_i32(a,uint32(d)+100)=h
*_i32(a,uint32(d)+96)=t+20
Fn13879(m,8759116,d+96)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
U= *_i32(a,uint32(t)+4)
if U&64!=0{c=b
goto a
}
aT= *_i32(a,uint32(t))
V=aT-1
*_i32(a,uint32(t))=V
if V!=0{c=b
goto a
}
if U&128!=0{goto ab
}
Fn11415(m,t)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
c=b
goto a
ab:Fn38023(m,t)
a=m.M
c=b
goto a
w:Fn11508(m,h,18,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
c=b
goto a
n:a1= *_i32(a,uint32(l0)+40)
i=v
l=a1
goto h
o:a0= *_i32(a,uint32(l0)+40)
i=a0
l=v
goto h
e:W=base.I32_wrap_i64(l1)
goto s
p: *_i32(a,uint32(x))=k
goto e
r:a4= *_i32(a,uint32(g))
*_i32(a,uint32(g))=a4+1
*_i32(a,uint32(x))=g
goto e
q: *_i32(a,uint32(l0)+44)=j
if f==0{goto e
}
a2=int32(*_u8(a,uint32(f)+4))
if a2&64==0{goto ac
}
ad: *_i32(a,uint32(x))=f
goto e
ac:a3= *_i32(a,uint32(f))
*_i32(a,uint32(f))=a3+1
goto ad
t:Fn13596(m,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto f
goto f
}
func Fn5694(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,at,c,l,au,n,av,o,e,aw,ax,p,ay,R,az,B int32
var C,S,T,U,q,V,r,W,aA,D,aB,aC,aD,s,aE,X int32
var aF,aG,Y,t,aH,aI,aJ,u,i,aK,aL,E,aM,aN,aO,Z int32
var aP,F,aQ,aR,aS,aa,aT,d,aU,aV,aW,aX,aY,aZ,f,ab int32
var a0,a1,a2,ac,a3,a4,a5,a6,G,a7,b,a8,a9,ad,ba,bb int32
var bc,bd,v,g,be,bf,H,bg,ae,af,bh,bi,I,ag,J,bj int32
var K,bk,bl,ah,bm,ai,aj,ak,al,bn,bo,bp,bq,br,bs,L int32
var bt,N,bu,O,bv,bw,bx,am,w,by,an,ao,bz,x,bA,bB int32
var ap,bC,bD,bE,P,bF,y,bG,z,bH,h,j,bI,bJ,aq,bK int32
var k,bL,bM,bN,ar,bO,as int32
var bP,bQ,bR,A,bS,bT int64
_,_,_=be,bk,bv
Q=0
at=m.G0
c=at-32
m.G0=c
*_i64(a,uint32(c)+24)=512
*_i64(a,uint32(c)+16)=1
*_i32(a,uint32(c)+12)=Q
l= *_i32(a,uint32(l0)+28)
if uint32(l-6)<=4294967291{goto l
}
o=l0+48
e= *(*int32)(unsafe.Add(a,_consts[23]))
aw=int32(*_u8(a,uint32(l0)+56))
if aw==8{goto m
}
D=e
n:if D==0{goto o
}
aC= *_i32(a,uint32(D)+4)
Fn11503(m,3,1,aC+20,0,o)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:m.G0=c+32
return
l:Fn11502(m,2,5)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
av=m.ExcPending
if av==0{goto b
}
a:return
e:s=l0- -64
aE=int32(*_u8(a,uint32(l0)+72))
if aE!=6{goto p
}
Y= *_i32(a,uint32(s))
if Y!=0{t=Y
goto j
}
u=0
q:if l==2{d=Q
goto c
}
i=l0+80
aK=int32(*_u8(a,uint32(l0)+88))
if aK!=7{goto r
}
if uint32(l)<4{d=i
goto c
}
E=l0+96
aM=int32(*_u8(a,uint32(l0)+104))
if aM==4{goto s
}
aN=Fn11526(m,E,c+24,4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto k
}
Z=0
Fn11503(m,9,4,Z,Z,E)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
m:if e==0{goto e
}
ax= *_i32(a,uint32(o))
p= *_i32(a,uint32(ax)+16)
if p==e{goto e
}
ay=int32(*_u8(a,uint32(e)+16))
if ay&1!=0{goto t
}
U=p
u:q= *_i32(a,uint32(U)+8)
V=base.B2i32(q==e)
if q==e{r=V
goto f
}
if q!=0{U=q
goto u
}
r=V
f:W=r
v:if W!=0{goto e
}
aA= *(*int32)(unsafe.Add(a,_consts[23]))
D=aA
goto n
t:R= *_i32(a,uint32(p)+312)
if R==0{goto w
}
az= *_i32(a,uint32(p)+328)
B=az
C=R-1
x:S= *_i32(a,uint32(B))
T=base.B2i32(S==e)
if S==e{r=T
goto f
}
if C!=0{B=B+4
C=C-1
goto x
}
r=T
goto f
w:W=0
goto v
o:Fn11503(m,9,1,0,18,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
j:aH= *_i32(a,uint32(t)+16)
aI=Fn37997(m,t+20)
a=m.M
if aH==aI{u=t
goto q
}
Fn11503(m,9,2,0,16,s)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
p:X=Fn11520(m,s,2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if X!=0{t=X
goto j
}
Fn11503(m,9,2,0,16,s)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
c:aU= *_i32(a,uint32(u)+16)
if aU==0{goto y
}
bR= *_i64(a,uint32(c)+24)
if bR&-7941!=0{goto z
}
aX=int32(*_u8(a,uint32(c)+16))
if aX&3==0{goto A
}
aZ= *_i32(a,uint32(o))
f= *_i32(a,uint32(aZ-16))
if f==0{goto B
}
a1=Fn5686(m,f)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto C
}
D:a4=Fn13254(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a4
A= *_i64(a,uint32(c)+24)
a6= *_i32(a,uint32(c)+16)
G=0
a7=m.G0
b=a7-32
m.G0=b
*_i64(a,uint32(b)+8)=0
if d==G{goto E
}
a8= *_i32(a,uint32(d))
a9= *_i32(a,uint32(a8)+24)
if a9==0{v=d
g=G
goto g
}
*_i32(a,uint32(b)+24)=0
ad=1
if A&4352!=0{v=d
g=ad
goto g
}
ba=Fn13254(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=ba
bc=Fn5683(m,f,u,d,b+16,A&14)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc== -1{y= -1
goto h
}
v=b+16
g=ad
g:be=Fn13743(m,b+8,14,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
H= *_i32(a,uint32(b)+8)
bg= *_i32(a,uint32(H)+16)
*_i32(a,uint32(H)+16)=14
ae=H+bg
bS= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(ae)+20)=bS
bT= *(*int64)(unsafe.Add(a,_consts[25]))
*_i64(a,uint32(ae)+26)=bT
af= -1
bh=Fn5688(m,b+8,f,u)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!= -1{goto F
}
if g==0{h=af
goto i
}
y=af
h:Fn13803(m,b+16)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
z=y
G:if A&2048==0{h=z
goto i
}
if z!=0{h=z
goto i
}
bH= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c+12))=bH
k=0
d:m.G0=b+32
if k== -1{goto H
}
bM=int32(*_u8(a,uint32(c)+25))
if bM&8==0{goto b
}
Fn13803(m,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ar= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=ar
bO= *_i32(a,uint32(ar)+4)
if bO&64!=0{goto I
}
as=262
J: *_i32(a,uint32(l1)+8)=as
goto b
r:Fn11503(m,9,3,0,6,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
k:if l!=5{d=i
goto c
}
F=l0+112
aQ=int32(*_u8(a,uint32(l0)+120))
if aQ==4{goto K
}
aR=Fn11526(m,F,c+16,5)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{d=i
goto c
}
aa=0
Fn11503(m,9,5,aa,aa,F)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
s:bP= *_i64(a,uint32(E))
*_i64(a,uint32(c)+24)=bP
goto k
K:bQ= *_i64(a,uint32(F))
*_i64(a,uint32(c)+16)=bQ
d=i
goto c
y:Fn11516(m,2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
z:Fn11511(m,4,9279783,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
A:Fn11511(m,5,9272937,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
B:ab=0
Fn13876(m,ab,9048978,ab)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
C:ac=0
Fn10898(m,ac,8,8723608,ac)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto D
i:j= *_i32(a,uint32(b)+8)
if j==0{k=h
goto d
}
bI=int32(*_u8(a,uint32(j)+4))
if bI&64!=0{k=h
goto d
}
bJ= *_i32(a,uint32(j))
aq=bJ-1
*_i32(a,uint32(j))=aq
if aq!=0{k=h
goto d
}
Fn11415(m,j)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
k=h
goto d
E:v=0
g=G
goto g
F:if g!=0{goto L
}
M:L= *_i32(a,uint32(b)+8)
if L==0{goto N
}
bt= *_i32(a,uint32(L)+16)
N=bt+1
bu= *_i32(a,uint32(b)+12)
if uint32(N)<uint32(bu){am=L
w=N
goto O
}
O=N
P:bv=Fn13743(m,b+8,O,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+8)
am=bx
w=O
O:by=59
*_u8(a,uint32(am+w+19))=uint8(by)
an=0
ao= *_i32(a,uint32(b)+8)
*_u8(a,uint32(ao+w)+20)=uint8(an)
*_i32(a,uint32(ao)+16)=w
bz= *_i32(a,uint32(b)+8)
x=Fn36649(m,f,bz+20)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if x==0{goto Q
}
bB= *_i32(a,uint32(x)+28)
ap=bB
R:if ap==2{goto S
}
bD= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=bD
Fn10898(m,0,8,9576391,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
P= -1
T:Fn36628(m,x)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if g!=0{y=P
goto h
}
z=P
goto G
L:I= *_i32(a,uint32(b)+8)
if I==0{goto U
}
ag= *_i32(a,uint32(I)+16)
J=ag+7
bj= *_i32(a,uint32(b)+12)
if uint32(J)<uint32(bj){ai=I
aj=J
ak=ag
goto V
}
K=J
W:bk=Fn13743(m,b+8,K,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ah= *_i32(a,uint32(b)+8)
bm= *_i32(a,uint32(ah)+16)
ai=ah
aj=K
ak=bm
V:al=ai+ak
bn= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(al)+23)=bn
bo= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(al)+20)=bo
bp= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bp)+16)=aj
bq= *_i32(a,uint32(v))
br=Fn5691(m,f,b+8,bq,1,9609263,5,A)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{y= -1
goto h
}
goto M
U:K=7
goto W
N:O=1
goto P
Q:ap=7
goto R
S:Fn5622(m,x,l1,a6)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
P=an
goto T
H:Fn13803(m,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
I:as=6
goto J
}
func Fn6881(m*base.Module,l0 int32,l1 int32){a:=m.M
var aC,aD,aE,c,b,aF,aG,y,aH,e,z,A,j,B,aI,aJ int32
var aK,C,aL,aM,D,aN,aO,aP,aQ,aR,E,o,F,aS,p,q int32
var f,G,r,k,aT,H,I,J,K,L,g,N,aU,O,P,Q int32
var R,aV,S,T,U,V,W,X,aW,aX,Y,Z,aa,aY,aZ,a0 int32
var a1,ab,ac,d,s,a2,a3,a4,a5,a6,a7,ad,a8,ae,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,af,bi,ag,bj,ah,bk,bl,l,bm int32
var t,bn,ai,bo,bp,aj,u,ak,bq,v,w,h,al,x,n,br int32
var am,an,ao,ap,aq,i,ar,bs,as,at,au,av,bt,aw,ax,ay int32
var az,aA,aB,bu int32
var bv,bw int64
_,_=aN,aQ
aC=m.G0
aD=m.G4
if aC-aD<65536{goto n
}
aE=m.G0
m.G0=aE-32
c= *_i32(a,uint32(l0)+16)
b=c-83320
aF= *_i32(a,uint32(b))
aG=int32(*_u16(a,uint32(aF)+148))
if aG!=1{goto o
}
e=c-17756
z= *_i32(a,uint32(e))
if z!=0{goto p
}
q:aY= *_i32(a,uint32(b))
aZ=int32(*_u8(a,uint32(aY)+200))
a0=Fn13254(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[28]))=775
*_i32(a,uint32(b)+uint32(_consts[29]))=a0
ab=b+81960
ac= *_i32(a,uint32(b)+uint32(_consts[30]))
if ac!=0{goto r
}
s:bi=int32(*_u8(a,uint32(l1)+9))
if bi==0{goto b
}
ag= *_i32(a,uint32(l1))
bj= *_i32(a,uint32(ag))
ah=bj-1
*_i32(a,uint32(ag))=ah
if ah!=0{goto b
}
bk= *_i32(a,uint32(l1))
Fn13802(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
b:l= *_i32(a,uint32(b)+uint32(_consts[29]))
bm=int32(*_u8(a,uint32(b)+uint32(_consts[28])))
if bm!=10{goto t
}
t= *_i32(a,uint32(l)+8)
bn= *_i32(a,uint32(l)+12)
ai= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l1)+8)=ai
*_i32(a,uint32(l1)+4)=bn
*_i32(a,uint32(l1))=t
if ai&65280!=0{goto u
}
v:Fn13803(m,ab)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c:aj= *_i32(a,uint32(e))
if aj!=0{goto w
}
x:v=0
*_i32(a,uint32(e))=v
*_i32(a,uint32(c-17752))=v
w= *_i32(a,uint32(c-17760))
h= *_i32(a,uint32(w)+20)
if h==v{goto d
}
al= *_i32(a,uint32(w)+8)
x=32-al<<2&16
n= *_i32(a,uint32(w)+16)
if h&1!=0{goto y
}
ap=n
aq=h
z:if h==1{goto d
}
i=ap
ar=aq
A:bs=int32(*_u8(a,uint32(i+8)))
if bs==0{goto e
}
as= *_i32(a,uint32(i))
if as==0{goto e
}
at= *_i32(a,uint32(as))
au=0
*_u16(a,uint32(at)+148)=uint16(au)
*_u8(a,uint32(at)+93)=uint8(au)
e:av=0-al<<2&16+i
bt=int32(*_u8(a,uint32(av+40)))
if bt==0{goto f
}
aw= *_i32(a,uint32(av+32))
if aw==0{goto f
}
ax= *_i32(a,uint32(aw))
ay=0
*_u16(a,uint32(ax)+148)=uint16(ay)
*_u8(a,uint32(ax)+93)=uint8(ay)
f:az=ar-2
if az!=0{i=i+x+x
ar=az
goto A
}
d:aA= *_i32(a,uint32(b))
aB=0
*_u16(a,uint32(aA)+148)=uint16(aB)
*_u8(a,uint32(aA)+93)=uint8(aB)
g:bu=m.G0
m.G0=bu+32
return
n:base.Wasm_trap_unreachable()
for{}
o:y=0
Fn10898(m,y,2,8972454,y)
a=m.M
aH=m.ExcPending
if aH==0{*_i32(a,uint32(l1)+8)=2
goto g
}
a:return
p:A=c-83296
j=z
B:B=int32(*_u16(a,uint32(j)+4))
aI= *_i32(a,uint32(A+B<<2))
aJ= *_i32(a,uint32(aI))
aK=int32(*_u16(a,uint32(aJ)+148))
if aK==1{goto C
}
D:aa= *_i32(a,uint32(j)+12)
if aa!=0{j=aa
goto B
}
goto q
C:C=base.I32_extend16_s(B)
aL=Fn6956(m,b,C,9835908,14,42)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
bv= *_i64(a,uint32(b)+uint32(_consts[31]))
if 0<bv{goto E
}
D= -1
F: *_u8(a,uint32(C+b)+uint32(_consts[32]))=uint8(D)
if aL<0{goto G
}
aW=int32(*_u16(a,uint32(j)+4))
aX= *_i32(a,uint32(A+aW<<2))
Y= *_i32(a,uint32(aX))
Z=0
*_u16(a,uint32(Y)+148)=uint16(Z)
*_u8(a,uint32(Y)+93)=uint8(Z)
goto D
E:D=1
goto F
G:aN=Fn6972(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[33]))
aQ=Fn11970(m,aP,8656575,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E= *_i32(a,uint32(e))
if E!=0{goto H
}
I:p=0
*_i32(a,uint32(e))=p
*_i32(a,uint32(c-17752))=p
q= *_i32(a,uint32(c-17760))
f= *_i32(a,uint32(q)+20)
if f==p{goto h
}
G= *_i32(a,uint32(q)+8)
r=32-G<<2&16
k= *_i32(a,uint32(q)+16)
if f&1!=0{goto J
}
K=k
L=f
K:if f==1{goto h
}
g=K
N=L
L:aU=int32(*_u8(a,uint32(g+8)))
if aU==0{goto i
}
O= *_i32(a,uint32(g))
if O==0{goto i
}
P= *_i32(a,uint32(O))
Q=0
*_u16(a,uint32(P)+148)=uint16(Q)
*_u8(a,uint32(P)+93)=uint8(Q)
i:R=0-G<<2&16+g
aV=int32(*_u8(a,uint32(R+40)))
if aV==0{goto j
}
S= *_i32(a,uint32(R+32))
if S==0{goto j
}
T= *_i32(a,uint32(S))
U=0
*_u16(a,uint32(T)+148)=uint16(U)
*_u8(a,uint32(T)+93)=uint8(U)
j:V=N-2
if V!=0{g=g+r+r
N=V
goto L
}
h:W= *_i32(a,uint32(b))
X=0
*_u16(a,uint32(W)+148)=uint16(X)
*_u8(a,uint32(W)+93)=uint8(X)
*_i32(a,uint32(l1)+8)=2
goto g
H:o=E
M:F= *_i32(a,uint32(o)+12)
Fn11415(m,o)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if F!=0{o=F
goto M
}
goto I
J:aT=int32(*_u8(a,uint32(k)+8))
if aT==0{goto k
}
H= *_i32(a,uint32(k))
if H==0{goto k
}
I= *_i32(a,uint32(H))
J=0
*_u16(a,uint32(I)+148)=uint16(J)
*_u8(a,uint32(I)+93)=uint8(J)
k:K=k+r
L=f-1
goto K
r:d=ac
N:s=int32(*_u16(a,uint32(d)+4))
a2=int32(*_i8(a,uint32(b+65572+s)))
if 0<=a2{goto O
}
Fn11567(m,ab,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
P:af= *_i32(a,uint32(d)+12)
if af!=0{d=af
goto N
}
goto s
O: *_u16(a,uint32(b)+uint32(_consts[34]))=uint16(s)
a3= *_i32(a,uint32(b+24+s<<2))
a4= *_i32(a,uint32(a3))
*_i32(a,uint32(b)+uint32(_consts[35]))=a4
a5=Fn6959(m,b,b+83032)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<0{goto Q
}
bb= *_i32(a,uint32(b))
bc=int32(*_u8(a,uint32(d)+16))
*_u8(a,uint32(bb)+200)=uint8(bc)
bd= *_i32(a,uint32(d)+8)
be= *_i32(a,uint32(d))
m.T0[be].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,b,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b))
*_u8(a,uint32(bg)+200)=uint8(aZ)
goto P
Q:a7=int32(*_u8(a,uint32(b)+uint32(_consts[36])))
if a7==0{goto l
}
ad= *_i32(a,uint32(b)+uint32(_consts[29]))
a8= *_i32(a,uint32(ad))
ae=a8-1
*_i32(a,uint32(ad))=ae
if ae!=0{goto l
}
a9= *_i32(a,uint32(b)+uint32(_consts[29]))
Fn13802(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
l: *_i32(a,uint32(l1)+8)=2
goto c
t:bw= *_i64(a,uint32(b)+uint32(_consts[37]))
*_i64(a,uint32(l1)+4)=bw
*_i32(a,uint32(l1))=l
goto c
u:bo= *_i32(a,uint32(t))
*_i32(a,uint32(t))=bo+1
goto v
w:u=aj
R:ak= *_i32(a,uint32(u)+12)
Fn11415(m,u)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ak!=0{u=ak
goto R
}
goto x
y:br=int32(*_u8(a,uint32(n)+8))
if br==0{goto m
}
am= *_i32(a,uint32(n))
if am==0{goto m
}
an= *_i32(a,uint32(am))
ao=0
*_u16(a,uint32(an)+148)=uint16(ao)
*_u8(a,uint32(an)+93)=uint8(ao)
m:ap=n+x
aq=h-1
goto z
}
func Fn6971(m*base.Module,l0 int32)int32{a:=m.M
var R,az,b,x,S,aA,T,aB,s,t,U,aC,g,aD,aE,u int32
var aF,h,aG,aH,aI,aJ,aK,l,aL,aM,aN,e,aO,aP,aQ,n int32
var y,V,aR,W,aS,z,aT,X,A,aU,Y,aV,B,o,Z,aa int32
var ab,aW,aX,ac,aY,d,aZ,p,q,C,a0,D,a1,E,a2,a3 int32
var a4,a5,a6,a7,a8,F,a9,G,ba,ad,H,bb,ae,bc,bd,be int32
var i,bf,v,bg,r,I,bh,J,bi,K,bj,bk,bl,bm,L,af int32
var bn,ag,bo,bp,ah,bq,br,c,N,j,w,ai,O,aj,ak,al int32
var f,am,an,bs,ao,bt,bu,bv,ap,bw,bx,k,aq,by,bz,bA int32
var bB,ar int32
var bC,bD,bE,P,bF,bG,bH,as,at,au,bI,av,bJ,aw,bK,Q int64
var ax,ay,bL int64
var bM,bN,bO,bP float64
_,_,_,_,_=a7,bq,bt,bw,bA
R=0
az=m.G0
b=az-1072
m.G0=b
x= *_i32(a,uint32(l0)+20)
S= *_i32(a,uint32(x)+20)
if S==R{goto e
}
aA= *_i32(a,uint32(x)+8)
T=l0+24
aB= *_i32(a,uint32(x)+16)
s=R
t=aB
U=S
j:aC=int32(*_u8(a,uint32(t)+8))
if aC==0{k=s
goto c
}
g= *_i32(a,uint32(t))
if g==0{k=s
goto c
}
aD=Fn6590(m,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{k=s
goto c
}
u=0
aF=m.G0
h=aF-16
m.G0=h
aG=Fn6489(m,g,9835754,28)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<0{e=u
goto d
}
aI=Fn6494(m,g,h+12,h)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<0{e=u
goto d
}
aK= *_i32(a,uint32(h)+12)
bC= *_i64(a,uint32(h))
l=Fn6954(m,g,aK,0,bC)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if l==0{e=u
goto d
}
aM= *_i32(a,uint32(l))
if aM!=42{goto f
}
bD= *_i64(a,uint32(l)+24)
if bD<=0{goto f
}
e=l
d:m.G0=h+16
if e==0{goto k
}
aO= *_i32(a,uint32(l0)+uint32(_consts[38]))
Fn13316(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
bE= *_i64(a,uint32(e)+24)
if 0<bE{goto l
}
m:ao=0
bt=Fn6490(m,g,ao,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn6952(m,e,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ar=ao
n:m.G0=b+1072
return ar
e:bz= *(*int32)(unsafe.Add(a,_consts[33]))
bA=Fn11970(m,bz,9072566,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ar= -1
goto n
o:if k==0{goto e
}
Fn6952(m,k,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto e
c:aq=U-1
if aq!=0{s=k
t=t+(32-aA<<2&16)
U=aq
goto j
}
goto o
a:return 0
f:Fn6952(m,l,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e=u
goto d
g:bw=Fn6490(m,g,0,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
k=ap
goto c
k:ap=0
goto g
b:base.MemoryFill(m,T,int32(0),int32(65536))
ap=e
goto g
l:P=0
p:aQ= *_i32(a,uint32(e)+32)
n= *_i32(a,uint32(aQ+base.I32_wrap_i64(P)<<2))
bF= *_i64(a,uint32(n)+24)
if bF<3{goto b
}
y= *_i32(a,uint32(n)+32)
V= *_i32(a,uint32(y))
aR= *_i32(a,uint32(V))
if aR!=58{goto b
}
W= *_i32(a,uint32(y)+4)
aS= *_i32(a,uint32(W))
if aS!=58{goto b
}
z= *_i32(a,uint32(y)+8)
aT= *_i32(a,uint32(z))
if aT!=42{goto b
}
bG= *_i64(a,uint32(z)+24)
if bG<2{goto b
}
X= *_i32(a,uint32(z)+32)
A= *_i32(a,uint32(X))
aU= *_i32(a,uint32(A))
if aU!=36{goto b
}
Y= *_i32(a,uint32(X)+4)
aV= *_i32(a,uint32(Y))
if aV!=58{goto b
}
bH= *_i64(a,uint32(A)+8)
B= *_i32(a,uint32(W)+4)
o= *_i32(a,uint32(V)+4)
Z= *_i32(a,uint32(A)+16)
aa=int32(*_u16(a,uint32(Y)+4))
*_i32(a,uint32(b)+4)=aa
*_i32(a,uint32(b))=Z
ab=Fn11088(m,b+16,1024,9094969,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0)+uint32(_consts[38]))
ac=Fn13251(m,aX,b+16,ab)
a=m.M
if ac!=0{goto q
}
d=Fn11439(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
p=0
*_i32(a,uint32(d)+40)=p
*_u16(a,uint32(d)+36)=uint16(p)
*_u16(a,uint32(d)+4)=uint16(o)
q=d+8
*_u8(a,uint32(q)+20)=uint8(p)
*_i32(a,uint32(q)+16)=p
*_i32(a,uint32(q)+12)=4
*_i32(a,uint32(q)+8)=p
*_i64(a,uint32(q))=0
C= *_i32(a,uint32(l0))
bM= *_f64(a,uint32(C)+24)
bN= *_f64(a,uint32(C)+32)
a0=int32(*_u8(a,uint32(C)+92))
D=Fn6589(m,Z,base.I32_wrap_i64(bH),aa,bM,bN,a0,0,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(d))=D
E= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(E)+4)
*_i32(a,uint32(D)+4)=a2
a3= *_i32(a,uint32(E)+16)
a4= *_i32(a,uint32(E)+20)
Fn6479(m,D,a3,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0)+uint32(_consts[38]))
*_i32(a,uint32(b)+1064)=13
*_i32(a,uint32(b)+1056)=d
a7=Fn13293(m,a6,b+16,ab,b+1056)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
as= *_i64(a,uint32(n)+24)
if as<4{c=d
goto h
}
F=12
at=as
au=3
r:a9= *_i32(a,uint32(n)+32)
G= *_i32(a,uint32(a9+F))
ba= *_i32(a,uint32(G))
if ba!=42{goto b
}
bI= *_i64(a,uint32(G)+24)
if bI<2{goto b
}
ad= *_i32(a,uint32(G)+32)
H= *_i32(a,uint32(ad))
bb= *_i32(a,uint32(H))
if bb!=36{goto b
}
ae= *_i32(a,uint32(ad)+4)
bc= *_i32(a,uint32(ae))
if bc!=58{goto b
}
av= *_i64(a,uint32(H)+8)
if av!=0{goto s
}
Q=at
t:ax=au+1
if ax<Q{F=F+4
at=Q
au=ax
goto r
}
c=d
h:N=base.I32_extend16_s(B)
j=base.I32_extend16_s(o)
if N<j{goto i
}
w=(B-o+1)&7
if w!=0{goto u
}
ak=j
v:if uint32(N-j)<7{goto i
}
al=j+w+(N^ -1)
f=l0+ak<<2
w: *_i32(a,uint32(f+52))=c
*_i32(a,uint32(f+48))=c
*_i32(a,uint32(f+44))=c
*_i32(a,uint32(f+40))=c
*_i32(a,uint32(f+36))=c
am=f+32
*_i32(a,uint32(am))=c
*_i32(a,uint32(f+28))=c
*_i32(a,uint32(f+24))=c
an=al+8
if an!=0{al=an
f=am
goto w
}
i: *_u16(a,uint32(b)+1054)=uint16(B)
*_u16(a,uint32(b)+1052)=uint16(o)
Fn13516(m,c+8,b+1052)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ay=P+1
bL= *_i64(a,uint32(e)+24)
if ay<bL{P=ay
goto p
}
goto m
q:aY= *_i32(a,uint32(ac))
c=aY
goto h
s:bd=int32(*_u16(a,uint32(ae)+4))
be= *_i32(a,uint32(H)+16)
i=Fn11439(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
v=0
*_i32(a,uint32(i)+40)=v
bg=1
*_u16(a,uint32(i)+36)=uint16(bg)
*_u16(a,uint32(i)+4)=uint16(o)
r=i+8
*_u8(a,uint32(r)+20)=uint8(v)
*_i32(a,uint32(r)+16)=v
*_i32(a,uint32(r)+12)=4
*_i32(a,uint32(r)+8)=v
*_i64(a,uint32(r))=0
I= *_i32(a,uint32(l0))
bO= *_f64(a,uint32(I)+24)
bP= *_f64(a,uint32(I)+32)
bh=int32(*_u8(a,uint32(I)+92))
J=Fn6589(m,be,base.I32_wrap_i64(av),bd,bO,bP,bh,0,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(i))=J
K= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(K)+4)
*_i32(a,uint32(J)+4)=bj
bk= *_i32(a,uint32(K)+16)
bl= *_i32(a,uint32(K)+20)
Fn6479(m,J,bk,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
L= *_i32(a,uint32(d)+40)
if L==0{goto x
}
bJ= *_i64(a,uint32(L)+40)
ah=L
aw=bJ
y: *_i32(a,uint32(b)+1064)=13
*_i32(a,uint32(b)+1056)=i
bq=Fn13303(m,ah,aw,b+1056)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bK= *_i64(a,uint32(n)+24)
Q=bK
goto t
x:af=Fn11440(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(d)+40)=af
ag=0
Fn13253(m,af,ag,5281,ag)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(d)+40)
ah=bp
aw=1
goto y
u:ai=w
O=T+j<<2
z: *_i32(a,uint32(O))=c
aj=ai-1
if aj!=0{ai=aj
O=O+4
goto z
}
ak=j+w
goto v
}
func Fn7651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var au,w,av,x,aw,y,ax,ay,az,j,L,N,aA,aB,k,aC int32
var aD,aE,aF,O,aG,aH,aI,P,aJ,d,z,aK,A,aL,B,aM int32
var aN,aO,e,Q,R,aP,l,aQ,aR,aS,aT,S,T,aU,n,aV int32
var aW,aX,aY,U,V,aZ,o,a0,a1,a2,a3,W,a4,X,Y,Z int32
var h,a5,b,a6,a7,a8,C,a9,D,ba,E,bb,bc,bd,p,aa int32
var ab,be,bf,q,bg,bh,bi,bj,ac,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,ad,bt,f,F,bu,G,bv,H,bw,bx,by,g,ae,af int32
var bz,r,bA,bB,bC,bD,ag,ah,bE,s,bF,bG,bH,bI,ai,aj int32
var bJ,t,bK,bL,bM,bN,ak,bO,al,am,bP,i,an,bQ,c,bR int32
var bS,bT,I,bU,J,bV,K,bW,bX,bY,ao,u,ap,bZ,b0,v int32
var b1,b2,b3,b4,aq,b5,b6,b7,b8,b9,ca,cb,cc,cd,ar,as int32
var at int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=ax,aD,aM,aR,aW,a1,bb,bh,bw,bB,bG,bL,bW,b2
au= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l3))
if w==0{goto d
}
av= *_i32(a,uint32(w)+16)
x=av+1
aw= *_i32(a,uint32(l3)+4)
if uint32(x)<uint32(aw){j=x
L=w
goto e
}
y=x
f:ax=Fn13743(m,l3,y,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l3))
j=y
L=az
e: *_u8(a,uint32(j+L+19))=uint8(au)
N= *_i32(a,uint32(l3))
*_i32(a,uint32(N)+16)=j
aA= *_i32(a,uint32(l0)+4)
if aA==1{goto g
}
h:aH= *_i32(a,uint32(l0))
Fn7647(m,aH,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P= *_i32(a,uint32(l0)+12)
if P!=0{goto i
}
d=0
j:z= *_i32(a,uint32(l3))
if z==0{goto k
}
aK= *_i32(a,uint32(z)+16)
A=aK+1
aL= *_i32(a,uint32(l3)+4)
if uint32(A)<uint32(aL){e=A
Q=z
goto l
}
B=A
m:aM=Fn13743(m,l3,B,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l3))
e=B
Q=aO
l: *_u8(a,uint32(e+Q+19))=uint8(d)
R= *_i32(a,uint32(l3))
*_i32(a,uint32(R)+16)=e
aP=int32(uint32(d)>>8)
l=e+1
aQ= *_i32(a,uint32(l3)+4)
if uint32(aQ)<=uint32(l){goto n
}
S=R
o: *_u8(a,uint32(l+S+19))=uint8(aP)
T= *_i32(a,uint32(l3))
*_i32(a,uint32(T)+16)=l
aU=int32(uint32(d)>>16)
n=e+2
aV= *_i32(a,uint32(l3)+4)
if uint32(aV)<=uint32(n){goto p
}
U=T
q: *_u8(a,uint32(n+U+19))=uint8(aU)
V= *_i32(a,uint32(l3))
*_i32(a,uint32(V)+16)=n
aZ=int32(uint32(d)>>24)
o=e+3
a0= *_i32(a,uint32(l3)+4)
if uint32(a0)<=uint32(o){goto r
}
W=V
s: *_u8(a,uint32(o+W+19))=uint8(aZ)
a4= *_i32(a,uint32(l3))
*_i32(a,uint32(a4)+16)=o
if d==0{goto c
}
X= *_i32(a,uint32(l0)+12)
Y= *_i32(a,uint32(X)+20)
if Y==0{goto c
}
Z= *_i32(a,uint32(X)+16)
h=Z
t:a5=int32(*_u8(a,uint32(h)+8))
if a5==0{goto b
}
b= *_i32(a,uint32(h))
a6= *_i32(a,uint32(h)+24)
Fn7648(m,a6,l3)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(b)+8)
C= *_i32(a,uint32(l3))
if C==0{goto u
}
a9= *_i32(a,uint32(C)+16)
D=a9+1
ba= *_i32(a,uint32(l3)+4)
if uint32(D)<uint32(ba){p=D
aa=C
goto v
}
E=D
w:bb=Fn13743(m,l3,E,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l3))
p=E
aa=bd
v: *_u8(a,uint32(p+aa+19))=uint8(a8)
ab= *_i32(a,uint32(l3))
*_i32(a,uint32(ab)+16)=p
be= *_i32(a,uint32(b)+8)
if be==1{goto x
}
y:bl= *_i32(a,uint32(b))
Fn7647(m,bl,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+4)
Fn7647(m,bn,l3)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+20)
Fn7650(m,bp,l1,l3)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b)+16)
Fn7650(m,br,l2,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ad= *_i32(a,uint32(b)+24)
if ad!=0{goto z
}
f=0
A:F= *_i32(a,uint32(l3))
if F==0{goto B
}
bu= *_i32(a,uint32(F)+16)
G=bu+1
bv= *_i32(a,uint32(l3)+4)
if uint32(G)<uint32(bv){g=G
ae=F
goto C
}
H=G
D:bw=Fn13743(m,l3,H,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l3))
g=H
ae=by
C: *_u8(a,uint32(g+ae+19))=uint8(f)
af= *_i32(a,uint32(l3))
*_i32(a,uint32(af)+16)=g
bz=int32(uint32(f)>>8)
r=g+1
bA= *_i32(a,uint32(l3)+4)
if uint32(bA)<=uint32(r){goto E
}
ag=af
F: *_u8(a,uint32(r+ag+19))=uint8(bz)
ah= *_i32(a,uint32(l3))
*_i32(a,uint32(ah)+16)=r
bE=int32(uint32(f)>>16)
s=g+2
bF= *_i32(a,uint32(l3)+4)
if uint32(bF)<=uint32(s){goto G
}
ai=ah
H: *_u8(a,uint32(s+ai+19))=uint8(bE)
aj= *_i32(a,uint32(l3))
*_i32(a,uint32(aj)+16)=s
bJ=int32(uint32(f)>>24)
t=g+3
bK= *_i32(a,uint32(l3)+4)
if uint32(bK)<=uint32(t){goto I
}
ak=aj
J: *_u8(a,uint32(t+ak+19))=uint8(bJ)
bO= *_i32(a,uint32(l3))
*_i32(a,uint32(bO)+16)=t
if f==0{goto b
}
al= *_i32(a,uint32(b)+24)
am= *_i32(a,uint32(al)+20)
if am==0{goto b
}
bP= *_i32(a,uint32(al)+16)
i=bP
an=am<<5
K:bQ=int32(*_u8(a,uint32(i+8)))
if bQ!=0{goto L
}
M:ar=32
as=an-ar
if as!=0{i=i+ar
an=as
goto K
}
b:at=h+32
if at!=Z+Y<<5{h=at
goto t
}
c:return
d:y=1
goto f
a:return
g:aB= *_i32(a,uint32(l0)+8)
k=j+1
aC= *_i32(a,uint32(l3)+4)
if uint32(aC)<=uint32(k){goto N
}
O=N
O: *_u8(a,uint32(O+k+19))=uint8(aB)
aG= *_i32(a,uint32(l3))
*_i32(a,uint32(aG)+16)=k
goto h
N:aD=Fn13743(m,l3,k,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l3))
O=aF
goto O
i:aJ= *_i32(a,uint32(P)+24)
d=aJ
goto j
k:B=1
goto m
n:aR=Fn13743(m,l3,l,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l3))
S=aT
goto o
p:aW=Fn13743(m,l3,n,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l3))
U=aY
goto q
r:a1=Fn13743(m,l3,o,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l3))
W=a3
goto s
u:E=1
goto w
x:bf= *_i32(a,uint32(b)+12)
q=p+1
bg= *_i32(a,uint32(l3)+4)
if uint32(bg)<=uint32(q){goto P
}
ac=ab
Q: *_u8(a,uint32(ac+q+19))=uint8(bf)
bk= *_i32(a,uint32(l3))
*_i32(a,uint32(bk)+16)=q
goto y
P:bh=Fn13743(m,l3,q,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l3))
ac=bj
goto Q
z:bt= *_i32(a,uint32(ad)+24)
f=bt
goto A
B:H=1
goto D
E:bB=Fn13743(m,l3,r,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(l3))
ag=bD
goto F
G:bG=Fn13743(m,l3,s,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l3))
ai=bI
goto H
I:bL=Fn13743(m,l3,t,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l3))
ak=bN
goto J
L:c= *_i32(a,uint32(i))
bR= *_i32(a,uint32(i+24))
Fn7648(m,bR,l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(l3))
if I==0{goto R
}
bU= *_i32(a,uint32(I)+16)
J=bU+1
bV= *_i32(a,uint32(l3)+4)
if uint32(J)<uint32(bV){ao=I
u=J
goto S
}
K=J
T:bW=Fn13743(m,l3,K,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l3))
ao=bY
u=K
S: *_u8(a,uint32(ao+u+19))=uint8(bT)
ap= *_i32(a,uint32(l3))
*_i32(a,uint32(ap)+16)=u
bZ= *_i32(a,uint32(c)+8)
if bZ==1{goto U
}
V:b6= *_i32(a,uint32(c))
Fn7647(m,b6,l3)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(c)+4)
Fn7647(m,b8,l3)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(c)+20)
Fn7650(m,ca,l1,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(c)+16)
Fn7650(m,cc,l2,l3)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto M
R:K=1
goto T
U:b0= *_i32(a,uint32(c)+12)
v=u+1
b1= *_i32(a,uint32(l3)+4)
if uint32(b1)<=uint32(v){goto W
}
aq=ap
X: *_u8(a,uint32(aq+v+19))=uint8(b0)
b5= *_i32(a,uint32(l3))
*_i32(a,uint32(b5)+16)=v
goto V
W:b2=Fn13743(m,l3,v,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(l3))
aq=b4
goto X
}
func Fn7801(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,aF,b,n,F,aG,y,aH,aI,G,H,aJ,I,z,J,K int32
var L,aK,aL,k,N,O,aM,aN,P,A,B,aO,aP,Q,aQ,c int32
var R,aR,i,aS,aT,aU,aV,S,T,aW,U,V,aX,aY,aZ,W int32
var d,a0,a1,X,a2,a3,Y,Z,a4,aa,ab,a5,a6,a7,ac,e int32
var a8,a9,ba,bb,ad,ae,bc,af,ag,bd,be,bf,ah,f,bg,bh int32
var bi,bj,ai,aj,bk,ak,al,bl,bm,bn,am,g,bo,bp,bq,br int32
var an,ao,ap,o,p,aq,ar,as,C,bs,l,bt,bu,bv,at,bw int32
var bx,au,h,by,av,bz,bA,bB,D,q,bC,aw,bD,ax,bE,ay int32
var bF,bG,bH,bI,bJ,az,bK,E,r,aA,bL,s,t,u,v,bM int32
var w,bN,aB,bO,bP,aC,bQ,bR,aD,bS,bT,aE,x,bU,bV,bW int64
var bX int64
_,_=bA,bI
j=0
aF=m.G0
b=aF-160
m.G0=b
n= *_i32(a,uint32(l0)+28)
if uint32(n-5)<=4294967291{goto p
}
y=l0+48
aH=int32(*_u8(a,uint32(l0)+56))
if aH==6{goto q
}
G=1
H=Fn11520(m,y,G)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if H!=0{I=H
goto k
}
s=9
t=y
u=4
v=G
h:Fn11503(m,s,v,0,u,t)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
b:m.G0=b+160
return
p:F=1
Fn11502(m,F,4)
a=m.M
aG=m.ExcPending
if aG==0{s=F
t=j
u=0
v=j
goto h
}
a:return
k:if n==1{ap=j
goto l
}
z=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J!=6{goto r
}
aL= *_i32(a,uint32(z))
k=aL
m:N=3
if uint32(n)<uint32(N){ap=k
goto l
}
O=l0+80
aM=int32(*_u8(a,uint32(l0)+88))
if aM!=7{goto s
}
if n!=4{goto t
}
aN=int32(*_u8(a,uint32(l0)+104))
if aN!=1{goto u
}
P=0
v:A=P
w:w=0
*_i64(a,uint32(b)+152)=w
*_i64(a,uint32(b)+144)=w
*_i64(a,uint32(b)+136)=w
*_i64(a,uint32(b)+128)=w
B= *_i32(a,uint32(O))
aO=int32(*_u8(a,uint32(B)+8))
if aO&4!=0{goto x
}
Q= *_i32(a,uint32(B)+20)
if Q==0{o=k
p=A
goto i
}
aQ= *_i32(a,uint32(B)+16)
c=aQ
R=Q<<5
y:aR=int32(*_u8(a,uint32(c+8)))
if aR==0{goto g
}
i= *_i32(a,uint32(c+24))
if i!=0{goto z
}
Fn11511(m,3,9582966,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
q:aI= *_i32(a,uint32(y))
I=aI
goto k
i:aq=0
ar=20
if o!=0{goto A
}
as=aq
B:C=Fn14053(m,I+ar,as,b+128,b+124)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if C!=0{goto C
}
at=Fn13254(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=at
Fn13263(m,at)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
au= *_i32(a,uint32(b)+124)
if au!=0{goto D
}
E=aq
E:if E!=0{goto F
}
n:goto b
l:x=0
*_i64(a,uint32(b)+152)=x
*_i64(a,uint32(b)+144)=x
*_i64(a,uint32(b)+136)=x
*_i64(a,uint32(b)+128)=x
o=ap
p=j
goto i
r:if J==1{k=j
goto m
}
K=2
L=Fn11520(m,z,K)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if L!=0{k=L
goto m
}
s=9
t=z
u=5
v=K
goto h
s:s=9
t=O
u=6
v=N
goto h
t:A=0
goto w
u:P=l0+96
goto v
x:Fn11511(m,3,9582966,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
G:o=k
p=A
goto i
g:an=32
ao=R-an
if ao!=0{c=c+an
R=ao
goto y
}
goto G
H: *_u32(a,uint32(b)+128)=uint32(aB)
goto g
z:aS=0
*_u8(a,uint32(b)+104)=uint8(aS)
aT= *_i32(a,uint32(i)+16)
switch aT-8{case 0:goto I
case 1:goto J
default:case 3:goto K
}
j:Fn11511(m,3,9582966,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
J:bS= *_i64(a,uint32(i)+20)
bT=int64(*_u8(a,uint32(i+28)))
if bS^7811895293747620193|(bT^121)!=0{goto j
}
aE=Fn13638(m,c,b+104)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=int32(*_u8(a,uint32(b)+104))
if bj==1{goto L
}
if 3<=uint64(aE){goto M
}
*_u32(a,uint32(b)+132)=uint32(aE)
goto g
K:bO= *_i64(a,uint32(i)+20)
X=i+23
bP= *_i64(a,uint32(X))
if bO^8388908061235833185|(bP^7309475736147160947)==0{goto N
}
bQ= *_i64(a,uint32(i)+20)
bR= *_i64(a,uint32(X))
if bQ^8031166572810692961|(bR^7813573208857080432)!=0{goto j
}
aD=Fn13638(m,c,b+104)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(b)+104))
if bb==1{goto O
}
if 2147483648<=uint64(aD){goto P
}
*_u32(a,uint32(b)+140)=uint32(aD)
goto g
I:bN= *_i64(a,uint32(i)+20)
if bN!=8315722355164801377{goto j
}
aB=Fn13638(m,c,b+104)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=int32(*_u8(a,uint32(b)+104))
if aV==1{goto Q
}
if uint64(aB)<2147483648{goto H
}
*_i32(a,uint32(b)+16)=2147483647
Fn11511(m,3,9101775,b+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
Q:S=int32(*_u8(a,uint32(c)+8))
if S==10{goto R
}
U=c
V=S
S:switch V&255-2{case 0,1,16:goto T
case 2:goto U
case 3:goto V
case 4:goto W
case 5:goto X
case 6:goto Y
case 7:goto Z
case 8,9,13,15:goto aa
case 10:goto ab
case 11:goto ac
case 12:goto ad
case 14:goto ae
case 17:goto af
default:W=8793884
}
ag:d=W
c: *_i32(a,uint32(b))=d
Fn11510(m,3,8752495,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
T:W=8787396
goto ag
aa:base.Wasm_trap_unreachable()
for{}
af:d=8524527
goto c
ae:d=9023364
goto c
ad:d=9017202
goto c
X:d=8423666
goto c
ac:d=8952703
goto c
ab:d=8952984
goto c
Z:d=8987399
goto c
W:d=8850815
goto c
V:d=8524692
goto c
U:d=8482294
goto c
Y:aX= *_i32(a,uint32(U))
aY= *_i32(a,uint32(aX)+16)
aZ= *_i32(a,uint32(aY)+4)
d=aZ+20
goto c
R:T= *_i32(a,uint32(c))
aW=int32(*_u8(a,uint32(T)+16))
U=T+8
V=aW
goto S
N:aC=Fn13638(m,c,b+104)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=int32(*_u8(a,uint32(b)+104))
if a3==1{goto ah
}
if 2147483648<=uint64(aC){goto ai
}
*_u32(a,uint32(b)+136)=uint32(aC)
goto g
ah:Y=int32(*_u8(a,uint32(c)+8))
if Y==10{goto aj
}
aa=c
ab=Y
ak:switch ab&255-2{case 0,1,16:goto al
case 2:goto am
case 3:goto an
case 4:goto ao
case 5:goto ap
case 6:goto aq
case 7:goto ar
case 8,9,13,15:goto as
case 10:goto at
case 11:goto au
case 12:goto av
case 14:goto aw
case 17:goto ax
default:ac=8793884
}
ay:e=ac
d: *_i32(a,uint32(b)+32)=e
Fn11510(m,3,8752627,b+32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
al:ac=8787396
goto ay
as:base.Wasm_trap_unreachable()
for{}
ax:e=8524527
goto d
aw:e=9023364
goto d
av:e=9017202
goto d
ap:e=8423666
goto d
au:e=8952703
goto d
at:e=8952984
goto d
ar:e=8987399
goto d
ao:e=8850815
goto d
an:e=8524692
goto d
am:e=8482294
goto d
aq:a5= *_i32(a,uint32(aa))
a6= *_i32(a,uint32(a5)+16)
a7= *_i32(a,uint32(a6)+4)
e=a7+20
goto d
aj:Z= *_i32(a,uint32(c))
a4=int32(*_u8(a,uint32(Z)+16))
aa=Z+8
ab=a4
goto ak
ai: *_i32(a,uint32(b)+48)=2147483647
Fn11511(m,3,9101858,b+48)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
O:ad=int32(*_u8(a,uint32(c)+8))
if ad==10{goto az
}
af=c
ag=ad
aA:switch ag&255-2{case 0,1,16:goto aB
case 2:goto aC
case 3:goto aD
case 4:goto aE
case 5:goto aF
case 6:goto aG
case 7:goto aH
case 8,9,13,15:goto aI
case 10:goto aJ
case 11:goto aK
case 12:goto aL
case 14:goto aM
case 17:goto aN
default:ah=8793884
}
aO:f=ah
e: *_i32(a,uint32(b)+64)=f
Fn11510(m,3,8752579,b- -64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
aB:ah=8787396
goto aO
aI:base.Wasm_trap_unreachable()
for{}
aN:f=8524527
goto e
aM:f=9023364
goto e
aL:f=9017202
goto e
aF:f=8423666
goto e
aK:f=8952703
goto e
aJ:f=8952984
goto e
aH:f=8987399
goto e
aE:f=8850815
goto e
aD:f=8524692
goto e
aC:f=8482294
goto e
aG:bd= *_i32(a,uint32(af))
be= *_i32(a,uint32(bd)+16)
bf= *_i32(a,uint32(be)+4)
f=bf+20
goto e
az:ae= *_i32(a,uint32(c))
bc=int32(*_u8(a,uint32(ae)+16))
af=ae+8
ag=bc
goto aA
P: *_i32(a,uint32(b)+80)=2147483647
Fn11511(m,3,9101815,b+80)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
L:ai=int32(*_u8(a,uint32(c)+8))
if ai==10{goto aP
}
ak=c
al=ai
aQ:switch al&255-2{case 0,1,16:goto aR
case 2:goto aS
case 3:goto aT
case 4:goto aU
case 5:goto aV
case 6:goto aW
case 7:goto aX
case 8,9,13,15:goto aY
case 10:goto aZ
case 11:goto a0
case 12:goto a1
case 14:goto a2
case 17:goto a3
default:am=8793884
}
a4:g=am
f: *_i32(a,uint32(b)+96)=g
Fn11510(m,3,8752449,b+96)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
aR:am=8787396
goto a4
aY:base.Wasm_trap_unreachable()
for{}
a3:g=8524527
goto f
a2:g=9023364
goto f
a1:g=9017202
goto f
aV:g=8423666
goto f
a0:g=8952703
goto f
aZ:g=8952984
goto f
aX:g=8987399
goto f
aU:g=8850815
goto f
aT:g=8524692
goto f
aS:g=8482294
goto f
aW:bl= *_i32(a,uint32(ak))
bm= *_i32(a,uint32(bl)+16)
bn= *_i32(a,uint32(bm)+4)
g=bn+20
goto f
aP:aj= *_i32(a,uint32(c))
bk=int32(*_u8(a,uint32(aj)+16))
ak=aj+8
al=bk
goto aQ
M:Fn11511(m,3,9374680,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
A:as=o+ar
goto B
C:if p==0{goto o
}
l= *_i32(a,uint32(p))
bt= *_i32(a,uint32(l)+24)
if bt!=0{goto a5
}
Fn13804(m,l+8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l)+16)=4
*_i64(a,uint32(l)+8)=base.I64_extend_i32_s(C)
o: *_i32(a,uint32(l1)+8)=2
goto b
a5:Fn11616(m,l,base.I64_extend_i32_s(C))
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto o
D:h=au
a6:by= *_i32(a,uint32(h)+4)
av=1
if uint32(by-av)<=uint32(av){goto a7
}
a8:az= *_i32(a,uint32(h)+28)
if az!=0{h=az
goto a6
}
bK= *_i32(a,uint32(b)+124)
E=bK
goto E
a7:bz= *(*int32)(unsafe.Add(a,_consts[39]))
bA=Fn11547(m,b+104,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
D= *_i32(a,uint32(b)+104)
q=D-32
bU= *_i64(a,uint32(h)+16)
*_i64(a,uint32(q)+16)=bU
bV= *_i64(a,uint32(h)+24)
*_i64(a,uint32(q)+24)=bV
bW= *_i64(a,uint32(h)+8)
*_i64(a,uint32(q)+8)=bW
bX= *_i64(a,uint32(h))
*_i64(a,uint32(q))=bX
bC= *_i32(a,uint32(h)+16)
aw=Fn11462(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(D-12))=aw
ax= *_i32(a,uint32(h)+16)
if ax!=0{goto a9
}
ba:ay= *_i32(a,uint32(h)+24)
if ay!=0{goto bb
}
bc:bH= *_i32(a,uint32(l1))
bI=Fn13301(m,bH,b+104)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto a8
a9:bE= *_i32(a,uint32(h)+20)
base.MemoryCopy(m,aw,bE,ax)
goto ba
bb:bF=Fn11471(m,ay)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(D-8))=bF
goto bc
F:r=E
bd:aA= *_i32(a,uint32(r)+28)
bL= *_i32(a,uint32(r)+24)
Fn38023(m,bL)
a=m.M
Fn38023(m,r)
a=m.M
if aA!=0{r=aA
goto bd
}
goto n
goto n
}
func Fn10888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var au,b,J,K,k,i,e,L,av,aw,ax,t,ay,az,N,u int32
var v,O,aA,P,l,w,n,o,Q,R,S,T,x,h,y,j int32
var U,z,V,W,p,q,X,Y,aB,Z,aC,aa,aD,A,ab,ac int32
var aE,aF,aG,aH,aI,aJ,aK,f,aL,ad,ae,af,aM,aN,aO,aP int32
var B,ag,ah,C,D,r,ai,aj,ak,E,aQ,aR,al,am,aS,aT int32
var aU,aV,aW,aX,aY,an,d,s,F,aZ,a0,a1,G,ao,H,a2 int32
var ap,a3,g,aq,a4,a5,a6,a7,a8,a9,ar,ba,as,bb,bc,I int32
var bd,be,at,bf,bg,bh,bi,c int32
_,_,_,_,_,_,_,_=aE,aI,aM,aO,aS,aW,a4,a8
au=m.G0
b=au-80
m.G0=b
*(*int32)(unsafe.Add(a,_consts[40]))= -1
if l3!=0{goto l
}
m:J= *(*int32)(unsafe.Add(a,_consts[41]))
if J==0{goto e
}
if l3==J{goto e
}
K=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(K)
*(*int32)(unsafe.Add(a,_consts[43]))=K
e: *(*int32)(unsafe.Add(a,_consts[41]))=l3
k= -1
i= *_i32(a,uint32(l4))
if l0<=i{c=k
goto a
}
e= *_i32(a,uint32(l1+i<<2))
L=int32(*_u8(a,uint32(e)))
av=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if av==0{goto n
}
if L&255!=45{goto f
}
ay=int32(*_u8(a,uint32(e)+1))
if ay!=45{goto f
}
o:az=int32(*_u8(a,uint32(e)+2))
if az==0{goto p
}
N=e+2
u=Fn37997(m,e)
a=m.M
v=Fn37982(m,N,61,u-3)
a=m.M
*(*int32)(unsafe.Add(a,_consts[40]))=0
O= -2
aA=int32(*_u8(a,uint32(l2)))
if aA!=45{goto q
}
r:A= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=A+1
if l5==0{c=O
goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+20)=ab+1
*_i32(a,uint32(b)+16)=A
ac= *(*int32)(unsafe.Add(a,_consts[44]))
aE=Fn37939(m,ac,9614475,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
aG= *_i32(a,uint32(l1+A<<2))
aH=int32(*_i8(a,uint32(ab+aG)))
*_i32(a,uint32(b))=aH
aI=Fn37939(m,ac,9773612,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
c=O
a:m.G0=b+80
return c
l: *_i32(a,uint32(l3))=0
goto m
g:aZ= *_i32(a,uint32(l2+an*12)+4)
if aZ!=0{goto s
}
if F<2{goto h
}
I= *_i32(a,uint32(l1+d<<2))
bd=int32(*_u8(a,uint32(I)))
if bd==45{goto t
}
u:at=s+1
bf=int32(*_u8(a,uint32(I+at)))
if bf==0{goto v
}
*(*int32)(unsafe.Add(a,_consts[43]))=at
i:bh= *(*int32)(unsafe.Add(a,_consts[40]))
bi=int32(*_i8(a,uint32(l2+bh*12)))
c=bi
goto a
w:ah= -1
C=l2
x:D=ah+1
*(*int32)(unsafe.Add(a,_consts[40]))=D
r= *_i32(a,uint32(l4))
ai=l1+r<<2
aj= *_i32(a,uint32(ai))
ak=int32(*_u8(a,uint32(C)))
if ak==45{goto y
}
aY=int32(*_u8(a,uint32(f+aj)))
if aY!=ak{ah=D
C=C+12
goto x
}
an=D
d=r
s=f
F=f+1
goto g
z:B=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(B)
*(*int32)(unsafe.Add(a,_consts[43]))=B
if v!=0{goto A
}
ag=u
B:an=w
d=Q
s=B
F=ag
goto g
j:aL=int32(*_u8(a,uint32(f+e)))
if aL!=58{goto w
}
ad=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(ad)
*_i32(a,uint32(l4))=i+1
ae= -2
if l5==ad{c=ae
goto a
}
*_i32(a,uint32(b)+32)=i
*_i32(a,uint32(b)+36)=f+1
af= *(*int32)(unsafe.Add(a,_consts[44]))
aM=Fn37939(m,af,9614475,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
aO=Fn37951(m,9731311,11,1,af)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
c=ae
goto a
f:aK= *(*int32)(unsafe.Add(a,_consts[43]))
f=aK
goto j
n:if L&255!=45{c=k
goto a
}
aw=int32(*_u8(a,uint32(e)+1))
if aw==0{c=k
goto a
}
ax=int32(*_u8(a,uint32(e)+1))
if ax==45{goto o
}
t=1
*(*int32)(unsafe.Add(a,_consts[43]))=t
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(t)
f=t
goto j
p: *_i32(a,uint32(l4))=i+1
c=k
goto a
q:P=v-N
if v!=0{goto C
}
l=u-2
D:w=0
n=l2+12
E:o= *_i32(a,uint32(n-4))
if o==0{goto k
}
Q= *_i32(a,uint32(l4))
R=2
S= *_i32(a,uint32(l1+Q<<(uint(R)%32)))
if l==0{goto F
}
T=int32(*_u8(a,uint32(S+R)))
if T==0{goto G
}
x=S+3
h=o
y=l-1
j=T
H:U=int32(*_u8(a,uint32(h)))
if j!=U{p=h
q=j
goto d
}
if U==0{p=h
q=j
goto d
}
if y==0{p=h
q=j
goto d
}
z=1
V=h+z
W=int32(*_u8(a,uint32(x)))
if W!=0{x=x+z
h=V
y=y-z
j=W
goto H
}
p=V
q=0
d:X=p
Y=q
I:aB=int32(*_u8(a,uint32(X)))
Z=Y-aB
J:if Z!=0{goto k
}
aC=Fn37997(m,o)
a=m.M
if aC==l{goto z
}
k:aa=w+1
*(*int32)(unsafe.Add(a,_consts[40]))=aa
aD=int32(*_u8(a,uint32(n)))
if aD!=45{w=aa
n=n+12
goto E
}
goto r
C:l=P
goto D
F:Z=0
goto J
G:X=o
Y=0
goto I
b:return 0
A:ag=P+3
goto B
y:E=f+1
aQ=int32(*_u8(a,uint32(aj+E)))
if aQ==0{goto K
}
*(*int32)(unsafe.Add(a,_consts[43]))=E
L:al= -2
if l5==0{c=al
goto a
}
*_i32(a,uint32(b)+68)=E
*_i32(a,uint32(b)+64)=r
am= *(*int32)(unsafe.Add(a,_consts[44]))
aS=Fn37939(m,am,9614475,b- -64)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(ai))
aV=int32(*_i8(a,uint32(aU+f)))
*_i32(a,uint32(b)+48)=aV
aW=Fn37939(m,am,9773656,b+48)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
c=al
goto a
K:aR=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(aR)
*_i32(a,uint32(l4))=r+1
goto L
s:a0=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(a0)
a1= *_i32(a,uint32(l1+d<<2))
G=a1+F
ao=int32(*_u8(a,uint32(G)))
if ao!=61{goto M
}
as=1
*_i32(a,uint32(l4))=d+as
*_i32(a,uint32(l3))=G+as
c:bb= *(*int32)(unsafe.Add(a,_consts[40]))
bc=int32(*_i8(a,uint32(l2+bb*12)))
c=bc
goto a
N: *_i32(a,uint32(l3))=G
*_i32(a,uint32(l4))=d+1
goto c
M:if ao!=0{goto N
}
H=d+1
*_i32(a,uint32(l4))=H
a2= *(*int32)(unsafe.Add(a,_consts[40]))
ap= *_i32(a,uint32(l2+a2*12)+4)
if l0==H{goto O
}
if ap!=1{goto c
}
ar=2
*_i32(a,uint32(l4))=d+ar
ba= *_i32(a,uint32(l1+H<<(uint(ar)%32)))
*_i32(a,uint32(l3))=ba
goto c
O:if ap!=1{goto c
}
a3=m.G0
g=a3-48
m.G0=g
if l5!=0{goto P
}
Q:m.G0=g+48
c= -2
goto a
P: *_i32(a,uint32(g)+32)=d
*_i32(a,uint32(g)+36)=s+1
aq= *(*int32)(unsafe.Add(a,_consts[44]))
a4=Fn37939(m,aq,9614475,g+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(l1+d<<2))
a7=int32(*_i8(a,uint32(a6+s)))
*_i32(a,uint32(g)+16)=a7
a8=Fn37939(m,aq,9773612,g+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
goto Q
h: *_i32(a,uint32(l4))=d+1
goto i
t:be=int32(*_u8(a,uint32(I)+1))
if be==45{goto h
}
goto u
v:bg=0
*(*uint8)(unsafe.Add(a,_consts[42]))=uint8(bg)
*_i32(a,uint32(l4))=d+1
goto i
}
func Fn10947(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var f7,b,f8,f9,aT,ga,D,gb,gc,bX,aU,bY,bZ,b0,aV,b1 int32
var g,h,w,r,aW,b2,b3,b4,gd,b5,b6,ge,b7,gf,aX,b8 int32
var b9,gg,ca,gh,gi,e,Z,f,gj,gk,i,gl,s,cb,aY,cc int32
var gm,cd,aa,E,ce,gn,aZ,cf,cg,ch,ab,gp,ci,cj,a0,ck int32
var gq,cl,ac,F,cm,gr,a1,cn,co,cp,ad,gs,cq,cr,a2,cs int32
var gt,ct,ae,G,cu,gu,a3,cv,cw,cx,af,gv,cy,cz,a4,cA int32
var gw,cB,ag,H,cC,gx,a5,cD,cE,cF,gy,cG,gz,cH,p,u int32
var a6,x,cI,cJ,cK,cL,a7,cM,cN,cO,a8,cP,cQ,cR,cS,cT int32
var cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,ah,ai,a9,aj,ba,c4 int32
var c5,gA,bb,c6,c7,I,ak,al,bc,c8,bd,c9,da,db,dc,dd int32
var y,am,de,j,gB,df,gC,dg,gD,dh,gE,di,gF,dj,gG,dk int32
var gH,dl,gI,gJ,dm,dn,do,l,dp,be,dq,gK,dr,an,J,ds int32
var gL,bf,dt,du,dv,ao,gM,dw,dx,bg,dy,gN,dz,ap,K,dA int32
var gO,bh,dB,dC,dD,aq,gP,dE,dF,bi,dG,gQ,dH,ar,L,dI int32
var gR,bj,dJ,dK,dL,as,gS,dM,dN,bk,dO,gT,dP,at,N,dQ int32
var gU,bl,dR,dS,dT,gV,c,z,n,gW,t,dU,bm,dV,gX,dW int32
var au,O,dX,gY,bn,dY,dZ,d0,av,gZ,d1,d2,bo,d3,g0,d4 int32
var aw,P,d5,g1,bp,d6,d7,d8,ax,g2,d9,ea,bq,eb,g3,ec int32
var ay,Q,ed,g4,br,ee,ef,eg,az,g5,eh,ei,bs,ej,g6,ek int32
var aA,R,el,g7,bt,em,en,eo,g8,ep,g9,eq,q,v,bu,A int32
var er,es,et,eu,bv,ev,ew,ex,bw,ey,ez,eA,eB,eC,eD,eE int32
var eF,eG,eH,eI,eJ,eK,eL,eM,aB,aC,bx,aD,by,eN,eO,ha int32
var bz,eP,eQ,S,aE,aF,bA,eR,bB,eS,eT,eU,eV,eW,B,aG int32
var eX,k,hb,eY,hc,eZ,hd,e0,he,e1,hf,e2,hg,e3,hh,e4 int32
var hi,hj,e5,e6,e7,o,e8,bC,e9,hk,fa,aH,T,fb,hl,bD int32
var fc,fd,fe,aI,hm,ff,fg,bE,fh,hn,fi,aJ,U,fj,ho,bF int32
var fk,fl,fm,aK,hp,fn,fo,bG,fp,hq,fq,aL,V,fr,hr,bH int32
var fs,ft,fu,aM,hs,fv,fw,bI,fx,ht,fy,aN,W,fz,hu,bJ int32
var fA,fB,fC,hv,d,C,fD,hw,fE,hx,hy,hz,hA,hB,fF,fG int32
var fH,fI,fJ,hC,hD,hE,hF,hG,hH,hI,X,hJ,hK,fK,hL,hM int32
var hN,hO,hP,hQ,hR,fL,aO,hS,fM,fN,fO,hT,hU,hV,bK,fP int32
var hW,hX,hY,bL,hZ,h0,h1,bM,fQ,h2,h3,h4,bN,h5,h6,h7 int32
var fR,h8,h9,ia,ib,bO,ic,Y,id,ie,ig,aP,fS,ih,bP,aQ int32
var fT,fU,bQ,ii,fV,ij,bR int32
var ik,il,fW,fX,fY,im,in,fZ,io,ip,bS,aR,f0,f1,f2,bT int64
var bU,f3,f4,iq,ir,f5,f6,aS,bV,bW int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gb,gn,gr,gu,gx,gL,gO,gR,gU,gY,g1,g4,g7,hl,ho,hr
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hu,hy,hG,hM,hO,hQ,hT,hW,hZ,h2,h5,h8,id,ig,ih
f7=m.G0
b=f7-128
m.G0=b
f8=Fn10942(m,l0,l2,b+124,l5)
a=m.M
f9=m.ExcPending
if f9!=0{goto c
}
if f8==0{goto F
}
if l4==0{goto G
}
ik= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+112)=ik
il= *_i64(a,uint32(l4))
*_i64(a,uint32(b)+104)=il
aT=b+88
ga=m.G0
D=ga-16
m.G0=D
if aT!=0{goto H
}
I:m.G0=D+16
im= *_i64(a,uint32(b)+104)
in= *_i64(a,uint32(b)+88)
fZ=im+in
*_i64(a,uint32(b)+88)=fZ
io= *_i64(a,uint32(b)+96)
ip= *_i64(a,uint32(b)+112)
bS=io+ip
*_i64(a,uint32(b)+96)=bS
bX=b+104
if bS<1000000{aU=bX
goto m
}
*_i64(a,uint32(b)+88)=fZ+1
*_i64(a,uint32(b)+96)=bS-1000000
aU=bX
m:bY= *_i32(a,uint32(b)+124)
bZ= *_i32(a,uint32(bY))
if bZ==0{goto n
}
b0=32
aV=4
b1=b+b0
g=b1|aV
h=b1|8
w=bZ
r=l7
aW=bY+aV
J:b2=int32(*_u16(a,uint32(w)))
switch b2-1{case 0:goto K
case 1:goto L
default:aP=r
}
k:fS= *_i32(a,uint32(aW))
if fS!=0{w=fS
r=aP
aW=aW+4
goto J
}
n:bP= -1
M:aQ= *_i32(a,uint32(b)+124)
if aQ==0{bR=bP
goto o
}
fT= *_i32(a,uint32(aQ))
if fT!=0{goto N
}
p:Fn11415(m,aQ)
a=m.M
ij=m.ExcPending
if ij!=0{goto c
}
bR=bP
o:m.G0=b+128
return bR
c:return 0
F:bR= -1
goto o
G:aU=0
goto m
H: *_i64(a,uint32(D)+8)=0
gb=Fn37745(m,0,1000,D+8)
a=m.M
fW= *_i64(a,uint32(D)+8)
fX=1000000000
fY=base.I64_div_u_s(fW,fX)
*_i64(a,uint32(aT))=fY
gc=base.I32_div_u_s(base.I32_wrap_i64(fW-fY*fX),int32(1000))
*_i64(a,uint32(aT)+8)=base.I64_extend_i32_u(gc)
goto I
O:ih=Fn14042(m,f)
a=m.M
goto n
q:goto O
f:f=Fn14016(m,b2,l2,0)
a=m.M
gj=m.ExcPending
if gj!=0{goto c
}
if f== -1{aP=e
goto k
}
if e==0{goto l
}
aR=0
*_i64(a,uint32(b)+56)=aR
*_i64(a,uint32(b)+48)=aR
*_i64(a,uint32(b)+40)=aR
*_i64(a,uint32(b)+32)=aR
gk=int32(*_u16(a,uint32(w)))
if gk==1{goto P
}
n=0
gW=m.G0
t=gW-16
switch int32(1){case 0:goto Q
case 1:goto R
default:}
*(*int32)(unsafe.Add(a,_consts[45]))=5
C= -1
d:if C!=1{goto r
}
fD=32
S:hw=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(b)+32)=uint16(hw)
fE=8
hx=(l8<<(uint(fE)%32)|int32(uint32(l8)>>(uint(fE)%32)))&65535
*_u16(a,uint32(b)+34)=uint16(hx)
*_i32(a,uint32(b)+28)=1
hy=Fn14030(m,f,0,24,b+28,4)
a=m.M
hz=m.ExcPending
if hz!=0{goto c
}
hA=Fn14020(m,f,b+32,fD)
a=m.M
hB=m.ExcPending
if hB!=0{goto c
}
if hA==0{goto l
}
fF= *(*int32)(unsafe.Add(a,_consts[45]))
fG= *(*int32)(unsafe.Add(a,_consts[46]))
if fG==0{goto T
}
fI=fG
U:if uint32(fF)<=76{goto V
}
fJ=0
W:hC=int32(*_u16(a,uint32(fJ<<1)+uint32(_consts[47])))
hD= *_i32(a,uint32(fI)+20)
hE=Fn37851(m,hC+26781896,hD)
a=m.M
*_i32(a,uint32(b)+8)=hE
*_i32(a,uint32(b)+4)=l8
*_i32(a,uint32(b))=e
Fn10898(m,0,2,8628538,b)
a=m.M
hF=m.ExcPending
if hF!=0{goto c
}
l:if l5==0{goto s
}
X= *_i32(a,uint32(l5))
if X==0{goto s
}
hJ=int32(*_u8(a,uint32(X)+4))
if hJ&64!=0{goto t
}
hK= *_i32(a,uint32(X))
fK=hK-1
*_i32(a,uint32(X))=fK
if fK!=0{goto t
}
Fn11415(m,X)
a=m.M
hL=m.ExcPending
if hL!=0{goto c
}
t: *_i32(a,uint32(l5))=0
s: *_i32(a,uint32(b)+32)=1
if l9&aV!=0{goto X
}
Y: *_i32(a,uint32(b)+32)=1
if l9&b0!=0{goto Z
}
aa: *_i32(a,uint32(b)+32)=1
if l9&128!=0{goto ab
}
ac:if l10==0{goto u
}
fL= *_i32(a,uint32(l10))
if fL&16!=0{goto ad
}
bK=fL
ae:if bK&2!=0{goto af
}
bL=bK
ag:if bL&8!=0{goto ah
}
bM=bL
ai:if bM&4!=0{goto aj
}
bN=bM
ak:if bN&32!=0{goto al
}
fR=bN
am:if fR&64==0{goto u
}
h8=Fn14030(m,f,2147483647,7,l10+16,4)
a=m.M
h9=m.ExcPending
if h9!=0{goto c
}
u:ia=Fn10943(m,f,w,Z,l3,aU,l5,l6)
a=m.M
ib=m.ExcPending
if ib!=0{goto c
}
if ia!= -1{bP=f
goto M
}
if l4==0{goto v
}
bO=b+72
ic=m.G0
Y=ic-16
m.G0=Y
if bO!=0{goto an
}
ao:m.G0=Y+16
bT= *_i64(a,uint32(b)+72)
bU= *_i64(a,uint32(b)+88)
if bT==bU{goto ap
}
if bU<=bT{goto q
}
iq= *_i64(a,uint32(b)+96)
ir= *_i64(a,uint32(b)+80)
f5=ir
f6=iq
aq:aS=f6-f5
if aS<0{goto ar
}
bV=aS
as: *_i64(a,uint32(b)+112)=bV
bW=bU+aS>>63-bT
*_i64(a,uint32(b)+104)=bW
if 0<=bW{goto v
}
*_i64(a,uint32(b)+112)=bV-1000000
*_i64(a,uint32(b)+104)=bW+1
v:ig=Fn14042(m,f)
a=m.M
aP=e
goto k
K:b7=8
gf=(l1<<(uint(b7)%32)|int32(uint32(l1)>>(uint(b7)%32)))&65535
*_u16(a,uint32(w)+2)=uint16(gf)
aX=16
if r==0{goto w
}
b8=58
b9=Fn37989(m,r,b8)
a=m.M
gg=int32(*_u8(a,uint32(b9)))
if gg==b8{goto at
}
ca=0
au:if ca!=0{goto w
}
gh=int32(*_u8(a,uint32(r)))
if gh!=48{e=r
Z=aX
goto f
}
gi=int32(*_u8(a,uint32(r)+1))
if gi!=0{e=r
Z=aX
goto f
}
w:e=0
Z=aX
goto f
L:if r!=0{goto av
}
aw:b6=8
ge=(l1<<(uint(b6)%32)|int32(uint32(l1)>>(uint(b6)%32)))&65535
*_u16(a,uint32(w)+2)=uint16(ge)
e=r
Z=32
goto f
av:b3=58
b4=Fn37989(m,r,b3)
a=m.M
gd=int32(*_u8(a,uint32(b4)))
if gd==b3{goto ax
}
b5=0
ay:if b5==0{aP=r
goto k
}
goto aw
ax:b5=b4
goto ay
at:ca=b9
goto au
r: *_i32(a,uint32(b)+28)=1
hG=Fn14030(m,f,0,24,b+28,4)
a=m.M
hH=m.ExcPending
if hH!=0{goto c
}
*_i32(a,uint32(b)+16)=e
Fn10898(m,0,2,8622457,b+16)
a=m.M
hI=m.ExcPending
if hI!=0{goto c
}
goto l
P:i=0
gl=m.G0
s=gl-16
switch i{case 0:goto az
case 1:goto aA
default:}
*(*int32)(unsafe.Add(a,_consts[45]))=5
z= -1
e:if z!=1{goto r
}
fD=16
goto S
a:z=c
goto e
aA:cG=int32(*_u8(a,uint32(e)))
if cG==58{goto aB
}
cH=e
aC:p=0
u=cH
a6=cG
x= -1
aD:cI=0
if base.B2i32(a6&255==58)&base.B2i32(x<cI)==cI{goto aE
}
a8=1
cP=0
*_u16(a,uint32(s|p&7<<(uint(a8)%32)))=uint16(cP)
cQ=u+a8
cR=int32(*_u8(a,uint32(u)+1))
if cR==cP{goto aF
}
if p!=7{dm=cR
dn=cQ
do=p
goto x
}
aG:z=0
goto e
az:cb=int32(*_i8(a,uint32(e)))
aY=cb-48
if 9<uint32(aY){c=i
goto a
}
cc=int32(*_i8(a,uint32(e)+1))
if 9<uint32(cc-48){goto aH
}
if cb==48{c=i
goto a
}
gm=int32(*_i8(a,uint32(e)+2))
cd=48
aa=gm-cd
E=10
ce=aY*E+cc-cd
gn=base.B2i32(uint32(aa)<uint32(E))
if uint32(aa)<uint32(E){goto aI
}
aZ=ce
aJ:if 255<uint32(aZ){c=i
goto a
}
if uint32(aa)<uint32(E){goto aK
}
cf=2
aL:cg=aZ
ch=cf
aM: *_u8(a,uint32(g))=uint8(cg)
ab=e+ch
gp=int32(*_u8(a,uint32(ab)))
if gp!=46{c=i
goto a
}
ci=ab+1
cj=int32(*_i8(a,uint32(ci)))
a0=cj-48
if 9<uint32(a0){c=i
goto a
}
ck=int32(*_i8(a,uint32(ab)+2))
if 9<uint32(ck-48){goto aN
}
if cj==48{c=i
goto a
}
gq=int32(*_i8(a,uint32(ab)+3))
cl=48
ac=gq-cl
F=10
cm=a0*F+ck-cl
gr=base.B2i32(uint32(ac)<uint32(F))
if uint32(ac)<uint32(F){goto aO
}
a1=cm
aP:if 255<uint32(a1){c=i
goto a
}
if uint32(ac)<uint32(F){goto aQ
}
cn=2
aR:co=a1
cp=cn
aS: *_u8(a,uint32(g)+1)=uint8(co)
ad=cp+ci
gs=int32(*_u8(a,uint32(ad)))
if gs!=46{c=i
goto a
}
cq=ad+1
cr=int32(*_i8(a,uint32(cq)))
a2=cr-48
if 9<uint32(a2){c=i
goto a
}
cs=int32(*_i8(a,uint32(ad)+2))
if 9<uint32(cs-48){goto aT
}
if cr==48{c=i
goto a
}
gt=int32(*_i8(a,uint32(ad)+3))
ct=48
ae=gt-ct
G=10
cu=a2*G+cs-ct
gu=base.B2i32(uint32(ae)<uint32(G))
if uint32(ae)<uint32(G){goto aU
}
a3=cu
aV:if 255<uint32(a3){c=i
goto a
}
if uint32(ae)<uint32(G){goto aW
}
cv=2
aX:cw=a3
cx=cv
aY: *_u8(a,uint32(g)+2)=uint8(cw)
af=cx+cq
gv=int32(*_u8(a,uint32(af)))
if gv!=46{c=i
goto a
}
cy=af+1
cz=int32(*_i8(a,uint32(cy)))
a4=cz-48
if 9<uint32(a4){c=i
goto a
}
cA=int32(*_i8(a,uint32(af)+2))
if uint32(cA-48)<=9{goto aZ
}
cE=a4
cF=1
a0: *_u8(a,uint32(g)+3)=uint8(cE)
gy=int32(*_u8(a,uint32(cy+cF)))
z=base.B2i32(gy==0)
goto e
aH:cg=aY
ch=1
goto aM
aI:aZ=aa+ce*E
goto aJ
aK:cf=3
goto aL
aN:co=a0
cp=1
goto aS
aO:a1=ac+cm*F
goto aP
aQ:cn=3
goto aR
aT:cw=a2
cx=1
goto aY
aU:a3=ae+cu*G
goto aV
aW:cv=3
goto aX
aZ:if cz==48{c=i
goto a
}
gw=int32(*_i8(a,uint32(af)+3))
cB=48
ag=gw-cB
H=10
cC=a4*H+cA-cB
gx=base.B2i32(uint32(ag)<uint32(H))
if uint32(ag)<uint32(H){goto a1
}
a5=cC
a2:if 255<uint32(a5){c=i
goto a
}
if uint32(ag)<uint32(H){goto a3
}
cD=2
a4:cE=a5
cF=cD
goto a0
a1:a5=ag+cC*H
goto a2
a3:cD=3
goto a4
aB:gz=int32(*_u8(a,uint32(e)+1))
if gz==58{cH=e+1
goto aC
}
z=0
goto e
a5:l=0
dp=int32(*_i8(a,uint32(y)))
be=dp-48
if 9<uint32(be){c=l
goto a
}
dq=int32(*_i8(a,uint32(y)+1))
if 9<uint32(dq-48){goto a6
}
if dp==48{c=l
goto a
}
gK=int32(*_i8(a,uint32(y)+2))
dr=48
an=gK-dr
J=10
ds=be*J+dq-dr
gL=base.B2i32(uint32(an)<uint32(J))
if uint32(an)<uint32(J){goto a7
}
bf=ds
a8:if 255<uint32(bf){c=l
goto a
}
if uint32(an)<uint32(J){goto a9
}
dt=2
ba:du=bf
dv=dt
bb: *_u8(a,uint32(g)+12)=uint8(du)
ao=y+dv
gM=int32(*_u8(a,uint32(ao)))
if gM!=46{c=l
goto a
}
dw=ao+1
dx=int32(*_i8(a,uint32(dw)))
bg=dx-48
if 9<uint32(bg){c=l
goto a
}
dy=int32(*_i8(a,uint32(ao)+2))
if 9<uint32(dy-48){goto bc
}
if dx==48{c=l
goto a
}
gN=int32(*_i8(a,uint32(ao)+3))
dz=48
ap=gN-dz
K=10
dA=bg*K+dy-dz
gO=base.B2i32(uint32(ap)<uint32(K))
if uint32(ap)<uint32(K){goto bd
}
bh=dA
be:if 255<uint32(bh){c=l
goto a
}
if uint32(ap)<uint32(K){goto bf
}
dB=2
bg:dC=bh
dD=dB
bh: *_u8(a,uint32(g)+13)=uint8(dC)
aq=dD+dw
gP=int32(*_u8(a,uint32(aq)))
if gP!=46{c=l
goto a
}
dE=aq+1
dF=int32(*_i8(a,uint32(dE)))
bi=dF-48
if 9<uint32(bi){c=l
goto a
}
dG=int32(*_i8(a,uint32(aq)+2))
if 9<uint32(dG-48){goto bi
}
if dF==48{c=l
goto a
}
gQ=int32(*_i8(a,uint32(aq)+3))
dH=48
ar=gQ-dH
L=10
dI=bi*L+dG-dH
gR=base.B2i32(uint32(ar)<uint32(L))
if uint32(ar)<uint32(L){goto bj
}
bj=dI
bk:if 255<uint32(bj){c=l
goto a
}
if uint32(ar)<uint32(L){goto bl
}
dJ=2
bm:dK=bj
dL=dJ
bn: *_u8(a,uint32(g)+14)=uint8(dK)
as=dL+dE
gS=int32(*_u8(a,uint32(as)))
if gS!=46{c=l
goto a
}
dM=as+1
dN=int32(*_i8(a,uint32(dM)))
bk=dN-48
if 9<uint32(bk){c=l
goto a
}
dO=int32(*_i8(a,uint32(as)+2))
if uint32(dO-48)<=9{goto bo
}
dS=bk
dT=1
bp: *_u8(a,uint32(g)+15)=uint8(dS)
gV=int32(*_u8(a,uint32(dM+dT)))
c=base.B2i32(gV==0)
goto a
x:p=p+1
u=dn
a6=dm
x=do
goto aD
bq:gJ=int32(*_u8(a,uint32(a9)+1))
dm=gJ
dn=a9+1
do=x
goto x
g:de=int32(*_u16(a,uint32(s)))
j=8
gB=de<<(uint(j)%32)|int32(uint32(de)>>(uint(j)%32))
*_u16(a,uint32(g))=uint16(gB)
df=int32(*_u16(a,uint32(s)+2))
gC=df<<(uint(j)%32)|int32(uint32(df)>>(uint(j)%32))
*_u16(a,uint32(g)+2)=uint16(gC)
dg=int32(*_u16(a,uint32(s)+4))
gD=dg<<(uint(j)%32)|int32(uint32(dg)>>(uint(j)%32))
*_u16(a,uint32(g)+4)=uint16(gD)
dh=int32(*_u16(a,uint32(s)+6))
gE=dh<<(uint(j)%32)|int32(uint32(dh)>>(uint(j)%32))
*_u16(a,uint32(g)+6)=uint16(gE)
di=int32(*_u16(a,uint32(s)+8))
gF=di<<(uint(j)%32)|int32(uint32(di)>>(uint(j)%32))
*_u16(a,uint32(g)+8)=uint16(gF)
dj=int32(*_u16(a,uint32(s)+10))
gG=dj<<(uint(j)%32)|int32(uint32(dj)>>(uint(j)%32))
*_u16(a,uint32(g)+10)=uint16(gG)
dk=int32(*_u16(a,uint32(s)+12))
gH=dk<<(uint(j)%32)|int32(uint32(dk)>>(uint(j)%32))
*_u16(a,uint32(g)+12)=uint16(gH)
dl=int32(*_u16(a,uint32(s)+14))
gI=dl<<(uint(j)%32)|int32(uint32(dl)>>(uint(j)%32))
*_u16(a,uint32(g)+14)=uint16(gI)
if am==0{goto a5
}
z=1
goto e
y:c8=1
bd=s+bc<<(uint(c8)%32)
c9=(I-bc)<<(uint(c8)%32)+2
if c9!=0{goto br
}
bs:if 6<I{y=ak
am=al
goto g
}
da=1
db=7-I
if db<=da{goto bt
}
dc=db
bu:dd=dc<<1
if dd==0{y=ak
am=al
goto g
}
base.MemoryFill(m,bd,int32(0),dd)
y=ak
am=al
goto g
h: *_u16(a,uint32(s|p&7<<1))=uint16(ah)
a9=u+ai
aj=int32(*_u8(a,uint32(a9)))
if aj==0{goto bv
}
ba=0
if p==7{c=ba
goto a
}
if aj==58{goto bq
}
if aj!=46{c=ba
goto a
}
if base.B2i32(x<0)&base.B2i32(uint32(p)<=5)!=0{c=ba
goto a
}
c4=1
c5=p+c4
gA=0
*_u16(a,uint32(s|c5&7<<(uint(c4)%32)))=uint16(gA)
bb=c5
z:c6=0
c7=base.B2i32(aj==c6)
if x<c6{y=u
am=c7
goto g
}
I=bb
ak=u
al=c7
bc=x
goto y
A:cT=4
cU=cS+a7<<(uint(cT)%32)
cV=int32(*_i8(a,uint32(u)+2))
cW=cV-48
if 10<=uint32(cW){goto bw
}
cY=cW
bx:cZ=cU<<(uint(cT)%32)+cY
c0=int32(*_i8(a,uint32(u)+3))
c1=c0-48
if 10<=uint32(c1){goto by
}
c3=c1
bz:ah=cZ<<4+c3
ai=4
goto h
bA:cS=cO-87
goto A
aE:cJ=base.I32_extend8_s(a6)
cK=cJ-48
if 10<=uint32(cK){goto bB
}
a7=cK
bC:cM=int32(*_i8(a,uint32(u)+1))
cN=cM-48
if uint32(cN)<10{cS=cN
goto A
}
cO=cM|32
if uint32(cO-97)<=5{goto bA
}
ah=a7
ai=1
goto h
bB:cL=cJ|32
if 5<uint32(cL-97){goto aG
}
a7=cL-87
goto bC
aF:I=p
ak=cQ
al=a8
bc=p
goto y
bD:ah=cZ
ai=3
goto h
bE:ah=cU
ai=2
goto h
bw:cX=cV|32
if 5<uint32(cX-97){goto bE
}
cY=cX-87
goto bx
by:c2=c0|32
if 5<uint32(c2-97){goto bD
}
c3=c2-87
goto bz
bv:if 0<=x{bb=p
goto z
}
if p==7{bb=p
goto z
}
z=0
goto e
br:base.MemoryCopy(m,bd-I<<1+14,bd,c9)
goto bs
bt:dc=da
goto bu
a6:du=be
dv=1
goto bb
a7:bf=an+ds*J
goto a8
a9:dt=3
goto ba
bc:dC=bg
dD=1
goto bh
bd:bh=ap+dA*K
goto be
bf:dB=3
goto bg
bi:dK=bi
dL=1
goto bn
bj:bj=ar+dI*L
goto bk
bl:dJ=3
goto bm
bo:if dN==48{c=l
goto a
}
gT=int32(*_i8(a,uint32(as)+3))
dP=48
at=gT-dP
N=10
dQ=bk*N+dO-dP
gU=base.B2i32(uint32(at)<uint32(N))
if uint32(at)<uint32(N){goto bF
}
bl=dQ
bG:if 255<uint32(bl){c=l
goto a
}
if uint32(at)<uint32(N){goto bH
}
dR=2
bI:dS=bl
dT=dR
goto bp
bF:bl=at+dQ*N
goto bG
bH:dR=3
goto bI
b:C=d
goto d
R:ep=int32(*_u8(a,uint32(e)))
if ep==58{goto bJ
}
eq=e
bK:q=0
v=eq
bu=ep
A= -1
bL:er=0
if base.B2i32(bu&255==58)&base.B2i32(A<er)==er{goto bM
}
bw=1
ey=0
*_u16(a,uint32(t|q&7<<(uint(bw)%32)))=uint16(ey)
ez=v+bw
eA=int32(*_u8(a,uint32(v)+1))
if eA==ey{goto bN
}
if q!=7{e5=eA
e6=ez
e7=q
goto B
}
bO:C=0
goto d
Q:dU=int32(*_i8(a,uint32(e)))
bm=dU-48
if 9<uint32(bm){d=n
goto b
}
dV=int32(*_i8(a,uint32(e)+1))
if 9<uint32(dV-48){goto bP
}
if dU==48{d=n
goto b
}
gX=int32(*_i8(a,uint32(e)+2))
dW=48
au=gX-dW
O=10
dX=bm*O+dV-dW
gY=base.B2i32(uint32(au)<uint32(O))
if uint32(au)<uint32(O){goto bQ
}
bn=dX
bR:if 255<uint32(bn){d=n
goto b
}
if uint32(au)<uint32(O){goto bS
}
dY=2
bT:dZ=bn
d0=dY
bU: *_u8(a,uint32(h))=uint8(dZ)
av=e+d0
gZ=int32(*_u8(a,uint32(av)))
if gZ!=46{d=n
goto b
}
d1=av+1
d2=int32(*_i8(a,uint32(d1)))
bo=d2-48
if 9<uint32(bo){d=n
goto b
}
d3=int32(*_i8(a,uint32(av)+2))
if 9<uint32(d3-48){goto bV
}
if d2==48{d=n
goto b
}
g0=int32(*_i8(a,uint32(av)+3))
d4=48
aw=g0-d4
P=10
d5=bo*P+d3-d4
g1=base.B2i32(uint32(aw)<uint32(P))
if uint32(aw)<uint32(P){goto bW
}
bp=d5
bX:if 255<uint32(bp){d=n
goto b
}
if uint32(aw)<uint32(P){goto bY
}
d6=2
bZ:d7=bp
d8=d6
b0: *_u8(a,uint32(h)+1)=uint8(d7)
ax=d8+d1
g2=int32(*_u8(a,uint32(ax)))
if g2!=46{d=n
goto b
}
d9=ax+1
ea=int32(*_i8(a,uint32(d9)))
bq=ea-48
if 9<uint32(bq){d=n
goto b
}
eb=int32(*_i8(a,uint32(ax)+2))
if 9<uint32(eb-48){goto b1
}
if ea==48{d=n
goto b
}
g3=int32(*_i8(a,uint32(ax)+3))
ec=48
ay=g3-ec
Q=10
ed=bq*Q+eb-ec
g4=base.B2i32(uint32(ay)<uint32(Q))
if uint32(ay)<uint32(Q){goto b2
}
br=ed
b3:if 255<uint32(br){d=n
goto b
}
if uint32(ay)<uint32(Q){goto b4
}
ee=2
b5:ef=br
eg=ee
b6: *_u8(a,uint32(h)+2)=uint8(ef)
az=eg+d9
g5=int32(*_u8(a,uint32(az)))
if g5!=46{d=n
goto b
}
eh=az+1
ei=int32(*_i8(a,uint32(eh)))
bs=ei-48
if 9<uint32(bs){d=n
goto b
}
ej=int32(*_i8(a,uint32(az)+2))
if uint32(ej-48)<=9{goto b7
}
en=bs
eo=1
b8: *_u8(a,uint32(h)+3)=uint8(en)
g8=int32(*_u8(a,uint32(eh+eo)))
C=base.B2i32(g8==0)
goto d
bP:dZ=bm
d0=1
goto bU
bQ:bn=au+dX*O
goto bR
bS:dY=3
goto bT
bV:d7=bo
d8=1
goto b0
bW:bp=aw+d5*P
goto bX
bY:d6=3
goto bZ
b1:ef=bq
eg=1
goto b6
b2:br=ay+ed*Q
goto b3
b4:ee=3
goto b5
b7:if ei==48{d=n
goto b
}
g6=int32(*_i8(a,uint32(az)+3))
ek=48
aA=g6-ek
R=10
el=bs*R+ej-ek
g7=base.B2i32(uint32(aA)<uint32(R))
if uint32(aA)<uint32(R){goto b9
}
bt=el
ca:if 255<uint32(bt){d=n
goto b
}
if uint32(aA)<uint32(R){goto cb
}
em=2
cc:en=bt
eo=em
goto b8
b9:bt=aA+el*R
goto ca
cb:em=3
goto cc
bJ:g9=int32(*_u8(a,uint32(e)+1))
if g9==58{eq=e+1
goto bK
}
C=0
goto d
cd:o=0
e8=int32(*_i8(a,uint32(B)))
bC=e8-48
if 9<uint32(bC){d=o
goto b
}
e9=int32(*_i8(a,uint32(B)+1))
if 9<uint32(e9-48){goto ce
}
if e8==48{d=o
goto b
}
hk=int32(*_i8(a,uint32(B)+2))
fa=48
aH=hk-fa
T=10
fb=bC*T+e9-fa
hl=base.B2i32(uint32(aH)<uint32(T))
if uint32(aH)<uint32(T){goto cf
}
bD=fb
cg:if 255<uint32(bD){d=o
goto b
}
if uint32(aH)<uint32(T){goto ch
}
fc=2
ci:fd=bD
fe=fc
cj: *_u8(a,uint32(h)+12)=uint8(fd)
aI=B+fe
hm=int32(*_u8(a,uint32(aI)))
if hm!=46{d=o
goto b
}
ff=aI+1
fg=int32(*_i8(a,uint32(ff)))
bE=fg-48
if 9<uint32(bE){d=o
goto b
}
fh=int32(*_i8(a,uint32(aI)+2))
if 9<uint32(fh-48){goto ck
}
if fg==48{d=o
goto b
}
hn=int32(*_i8(a,uint32(aI)+3))
fi=48
aJ=hn-fi
U=10
fj=bE*U+fh-fi
ho=base.B2i32(uint32(aJ)<uint32(U))
if uint32(aJ)<uint32(U){goto cl
}
bF=fj
cm:if 255<uint32(bF){d=o
goto b
}
if uint32(aJ)<uint32(U){goto cn
}
fk=2
co:fl=bF
fm=fk
cp: *_u8(a,uint32(h)+13)=uint8(fl)
aK=fm+ff
hp=int32(*_u8(a,uint32(aK)))
if hp!=46{d=o
goto b
}
fn=aK+1
fo=int32(*_i8(a,uint32(fn)))
bG=fo-48
if 9<uint32(bG){d=o
goto b
}
fp=int32(*_i8(a,uint32(aK)+2))
if 9<uint32(fp-48){goto cq
}
if fo==48{d=o
goto b
}
hq=int32(*_i8(a,uint32(aK)+3))
fq=48
aL=hq-fq
V=10
fr=bG*V+fp-fq
hr=base.B2i32(uint32(aL)<uint32(V))
if uint32(aL)<uint32(V){goto cr
}
bH=fr
cs:if 255<uint32(bH){d=o
goto b
}
if uint32(aL)<uint32(V){goto ct
}
fs=2
cu:ft=bH
fu=fs
cv: *_u8(a,uint32(h)+14)=uint8(ft)
aM=fu+fn
hs=int32(*_u8(a,uint32(aM)))
if hs!=46{d=o
goto b
}
fv=aM+1
fw=int32(*_i8(a,uint32(fv)))
bI=fw-48
if 9<uint32(bI){d=o
goto b
}
fx=int32(*_i8(a,uint32(aM)+2))
if uint32(fx-48)<=9{goto cw
}
fB=bI
fC=1
cx: *_u8(a,uint32(h)+15)=uint8(fB)
hv=int32(*_u8(a,uint32(fv+fC)))
d=base.B2i32(hv==0)
goto b
B:q=q+1
v=e6
bu=e5
A=e7
goto bL
cy:hj=int32(*_u8(a,uint32(bx)+1))
e5=hj
e6=bx+1
e7=A
goto B
i:eX=int32(*_u16(a,uint32(t)))
k=8
hb=eX<<(uint(k)%32)|int32(uint32(eX)>>(uint(k)%32))
*_u16(a,uint32(h))=uint16(hb)
eY=int32(*_u16(a,uint32(t)+2))
hc=eY<<(uint(k)%32)|int32(uint32(eY)>>(uint(k)%32))
*_u16(a,uint32(h)+2)=uint16(hc)
eZ=int32(*_u16(a,uint32(t)+4))
hd=eZ<<(uint(k)%32)|int32(uint32(eZ)>>(uint(k)%32))
*_u16(a,uint32(h)+4)=uint16(hd)
e0=int32(*_u16(a,uint32(t)+6))
he=e0<<(uint(k)%32)|int32(uint32(e0)>>(uint(k)%32))
*_u16(a,uint32(h)+6)=uint16(he)
e1=int32(*_u16(a,uint32(t)+8))
hf=e1<<(uint(k)%32)|int32(uint32(e1)>>(uint(k)%32))
*_u16(a,uint32(h)+8)=uint16(hf)
e2=int32(*_u16(a,uint32(t)+10))
hg=e2<<(uint(k)%32)|int32(uint32(e2)>>(uint(k)%32))
*_u16(a,uint32(h)+10)=uint16(hg)
e3=int32(*_u16(a,uint32(t)+12))
hh=e3<<(uint(k)%32)|int32(uint32(e3)>>(uint(k)%32))
*_u16(a,uint32(h)+12)=uint16(hh)
e4=int32(*_u16(a,uint32(t)+14))
hi=e4<<(uint(k)%32)|int32(uint32(e4)>>(uint(k)%32))
*_u16(a,uint32(h)+14)=uint16(hi)
if aG==0{goto cd
}
C=1
goto d
C:eR=1
bB=t+bA<<(uint(eR)%32)
eS=(S-bA)<<(uint(eR)%32)+2
if eS!=0{goto cz
}
cA:if 6<S{B=aE
aG=aF
goto i
}
eT=1
eU=7-S
if eU<=eT{goto cB
}
eV=eU
cC:eW=eV<<1
if eW==0{B=aE
aG=aF
goto i
}
base.MemoryFill(m,bB,int32(0),eW)
B=aE
aG=aF
goto i
j: *_u16(a,uint32(t|q&7<<1))=uint16(aB)
bx=v+aC
aD=int32(*_u8(a,uint32(bx)))
if aD==0{goto cD
}
by=0
if q==7{d=by
goto b
}
if aD==58{goto cy
}
if aD!=46{d=by
goto b
}
if base.B2i32(A<0)&base.B2i32(uint32(q)<=5)!=0{d=by
goto b
}
eN=1
eO=q+eN
ha=0
*_u16(a,uint32(t|eO&7<<(uint(eN)%32)))=uint16(ha)
bz=eO
D:eP=0
eQ=base.B2i32(aD==eP)
if A<eP{B=v
aG=eQ
goto i
}
S=bz
aE=v
aF=eQ
bA=A
goto C
E:eC=4
eD=eB+bv<<(uint(eC)%32)
eE=int32(*_i8(a,uint32(v)+2))
eF=eE-48
if 10<=uint32(eF){goto cE
}
eH=eF
cF:eI=eD<<(uint(eC)%32)+eH
eJ=int32(*_i8(a,uint32(v)+3))
eK=eJ-48
if 10<=uint32(eK){goto cG
}
eM=eK
cH:aB=eI<<4+eM
aC=4
goto j
cI:eB=ex-87
goto E
bM:es=base.I32_extend8_s(bu)
et=es-48
if 10<=uint32(et){goto cJ
}
bv=et
cK:ev=int32(*_i8(a,uint32(v)+1))
ew=ev-48
if uint32(ew)<10{eB=ew
goto E
}
ex=ev|32
if uint32(ex-97)<=5{goto cI
}
aB=bv
aC=1
goto j
cJ:eu=es|32
if 5<uint32(eu-97){goto bO
}
bv=eu-87
goto cK
bN:S=q
aE=ez
aF=bw
bA=q
goto C
cL:aB=eI
aC=3
goto j
cM:aB=eD
aC=2
goto j
cE:eG=eE|32
if 5<uint32(eG-97){goto cM
}
eH=eG-87
goto cF
cG:eL=eJ|32
if 5<uint32(eL-97){goto cL
}
eM=eL-87
goto cH
cD:if 0<=A{bz=q
goto D
}
if q==7{bz=q
goto D
}
C=0
goto d
cz:base.MemoryCopy(m,bB-S<<1+14,bB,eS)
goto cA
cB:eV=eT
goto cC
ce:fd=bC
fe=1
goto cj
cf:bD=aH+fb*T
goto cg
ch:fc=3
goto ci
ck:fl=bE
fm=1
goto cp
cl:bF=aJ+fj*U
goto cm
cn:fk=3
goto co
cq:ft=bG
fu=1
goto cv
cr:bH=aL+fr*V
goto cs
ct:fs=3
goto cu
cw:if fw==48{d=o
goto b
}
ht=int32(*_i8(a,uint32(aM)+3))
fy=48
aN=ht-fy
W=10
fz=bI*W+fx-fy
hu=base.B2i32(uint32(aN)<uint32(W))
if uint32(aN)<uint32(W){goto cN
}
bJ=fz
cO:if 255<uint32(bJ){d=o
goto b
}
if uint32(aN)<uint32(W){goto cP
}
fA=2
cQ:fB=bJ
fC=fA
goto cx
cN:bJ=aN+fz*W
goto cO
cP:fA=3
goto cQ
T:fH=28255024
*(*int32)(unsafe.Add(a,_consts[46]))=fH
fI=fH
goto U
V:fJ=fF
goto W
X:hM=Fn14030(m,f,2147483647,6,b+32,4)
a=m.M
hN=m.ExcPending
if hN!=0{goto c
}
goto Y
Z:hO=Fn14030(m,f,6,1,b+32,4)
a=m.M
hP=m.ExcPending
if hP!=0{goto c
}
goto aa
ab:hQ=Fn14030(m,f,2147483647,9,b+32,4)
a=m.M
hR=m.ExcPending
if hR!=0{goto c
}
goto ac
ad:aO= *_i32(a,uint32(l10)+8)
hS=base.B2i32(0<aO)
*_i32(a,uint32(b)+32)=hS
fM=65535
if fM<=aO{goto cR
}
fN=aO
cS:if 0<aO{goto cT
}
fO=0
cU: *_i32(a,uint32(b)+36)=fO
hT=Fn14030(m,f,2147483647,13,b+32,8)
a=m.M
hU=m.ExcPending
if hU!=0{goto c
}
hV= *_i32(a,uint32(l10))
bK=hV
goto ae
cR:fN=fM
goto cS
cT:fO=fN&65535
goto cU
af:fP=4
hW=Fn14030(m,f,6,fP,l10+20,fP)
a=m.M
hX=m.ExcPending
if hX!=0{goto c
}
hY= *_i32(a,uint32(l10))
bL=hY
goto ag
ah:hZ=Fn14030(m,f,6,5,l10+28,4)
a=m.M
h0=m.ExcPending
if h0!=0{goto c
}
h1= *_i32(a,uint32(l10))
bM=h1
goto ai
aj:fQ=6
h2=Fn14030(m,f,fQ,fQ,l10+24,4)
a=m.M
h3=m.ExcPending
if h3!=0{goto c
}
h4= *_i32(a,uint32(l10))
bN=h4
goto ak
al:h5=Fn14030(m,f,2147483647,8,l10+12,4)
a=m.M
h6=m.ExcPending
if h6!=0{goto c
}
h7= *_i32(a,uint32(l10))
fR=h7
goto am
an: *_i64(a,uint32(Y)+8)=0
id=Fn37745(m,0,1000,Y+8)
a=m.M
f0= *_i64(a,uint32(Y)+8)
f1=1000000000
f2=base.I64_div_u_s(f0,f1)
*_i64(a,uint32(bO))=f2
ie=base.I32_div_u_s(base.I32_wrap_i64(f0-f2*f1),int32(1000))
*_i64(a,uint32(bO)+8)=base.I64_extend_i32_u(ie)
goto ao
ap:f3= *_i64(a,uint32(b)+80)
f4= *_i64(a,uint32(b)+96)
if f3<f4{f5=f3
f6=f4
goto aq
}
goto q
ar:bV=aS+1000000
goto as
N:fU=fT
bQ=aQ+4
cV:Fn11415(m,fU)
a=m.M
ii=m.ExcPending
if ii!=0{goto c
}
fV= *_i32(a,uint32(bQ))
if fV!=0{fU=fV
bQ=bQ+4
goto cV
}
goto p
goto p
}
func Fn11379(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,O,e,l,P,Q,R,n,h,S,o,T,p,U,V,W int32
var X,Y,Z,q,aa,ab,ac,ad,ae,af,ag,ah,ai,r,aj,ak int32
var al,am,an,ao,ap,aq,s,ar,as,at,au,av,aw,ax,ay,az int32
var t,aA,aB,aC,aD,aE,aF,aG,aH,aI,u,aJ,aK,aL,aM,v int32
var aN,i,w,aO,x,aP,y,z,aQ,aR,aS,aT,aU,A,B,C int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,D,a8,E int32
var a9,ba,d,bb,bc,bd,be,bf,F,bg,bh,G,bi,bj,j,H int32
var bk,I,bl,J,K,bm,bn,L,k,f,bo,bp,N,bq,g,br int32
var b int32
var bs,bt,bu,bv int64
c=0
O=m.G0
e=O-16
m.G0=e
l=int32(*_u8(a,uint32(l1)+24))
switch l-8{case 0,45,66,72,75,78,81,84,87,106:goto g
default:case 15,16,18,19,20,24,42,58,68,76,77,79,80,85,88,89,98,103,116,124,125,126,127,130,132,147,148,149,159,177:b=c
goto b
case 17,21,25,30,31,32,33,165,166,167,168,169,170,171,172:goto h
case 40:goto i
case 41,62:goto j
case 60:goto k
case 99:goto l
case 105:goto m
case 109:goto n
case 114:goto o
case 128:goto p
case 129:goto q
case 173:goto r
case 188:goto s
}
e:j= *_i32(a,uint32(l0)+116)
H=j+1
*_i32(a,uint32(l0)+116)=H
bk= *_i32(a,uint32(l0)+124)
I=Fn11463(m,bk,H<<4)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+124)=I
bt= *_i64(a,uint32(l2))
J=j<<4
K=I+J
bm= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(K)+8)=bm
*_i64(a,uint32(K))=bt
bn= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(bn+J)+12)=0
*_i32(a,uint32(l1)+4)=j
c:f=1
*_u8(a,uint32(l1)+25)=uint8(f)
bo= *_i32(a,uint32(l0)+124)
bp= *_i32(a,uint32(l1)+4)
N=bo+bp<<4
bq=int32(*_u8(a,uint32(N)+8))
if bq!=6{b=f
goto b
}
g= *_i32(a,uint32(N))
bu= *_i64(a,uint32(g)+8)
if bu!=0{b=f
goto b
}
br= *_i32(a,uint32(g)+16)
bv=Fn13773(m,g+20,br)
a=m.M
*_i64(a,uint32(g)+8)=bv
b=f
b:m.G0=e+16
return b
f: *_i32(a,uint32(l0)+56)=k+12
*_i32(a,uint32(l1)+16)=L&3|k
goto c
g:F=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(F){b=c
goto b
}
if F!=6{goto t
}
G=l
u:if G&255!=8{goto e
}
bi=int32(*_u8(a,uint32(l1)+26))
if bi!=1{goto e
}
bj=53
*_u8(a,uint32(l1)+24)=uint8(bj)
goto e
p:a4=int32(*_u8(a,uint32(l2)+8))
if a4==6{goto v
}
a5=Fn11862(m,e,6,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto w
}
a7=int32(*_u8(a,uint32(l2)+9))
if a7==0{d=e
goto d
}
D= *_i32(a,uint32(l2))
a8= *_i32(a,uint32(D))
E=a8-1
*_i32(a,uint32(D))=E
if E!=0{d=e
goto d
}
a9= *_i32(a,uint32(l2))
Fn13802(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
d=e
d:bb=Fn11378(m,l0,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l1)+4)=bb
bd=int32(*_u8(a,uint32(d)+8))
if bd!=6{goto c
}
be= *_i32(a,uint32(d))
bf= *_i32(a,uint32(be)+16)
if bf!=0{goto c
}
*_i32(a,uint32(l1)+4)= -1
*_i32(a,uint32(l1)+24)=0
*_i64(a,uint32(l1)+8)= -1
b=1
goto b
s:a1=16
*_u8(a,uint32(l1)+24)=uint8(a1)
a2=Fn11378(m,l0,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l1)+4)=a2
goto c
i:aY=18
*_u8(a,uint32(l1)+24)=uint8(aY)
aZ=Fn11378(m,l0,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l1)+4)=aZ
goto c
n:aV=65
*_u8(a,uint32(l1)+24)=uint8(aV)
aW=Fn11378(m,l0,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+4)=aW
goto c
h:v=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(v){b=c
goto b
}
if v!=6{goto x
}
y:i= *_i32(a,uint32(l0)+116)
w=i+1
*_i32(a,uint32(l0)+116)=w
aO= *_i32(a,uint32(l0)+124)
x=Fn11463(m,aO,w<<4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+124)=x
bs= *_i64(a,uint32(l2))
y=i<<4
z=x+y
aQ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(z)+8)=aQ
*_i64(a,uint32(z))=bs
aR= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(aR+y)+12)=0
*_i32(a,uint32(l1)+4)=i
aS=int32(*_u8(a,uint32(l1)+26))
if aS!=1{goto z
}
A= *_i32(a,uint32(l0)+56)
B= *_i32(a,uint32(l1)+16)
C=B& -4
if A!=C+4{L=B
k=A
goto f
}
*_i32(a,uint32(l0)+56)=C+8
goto c
r:aE=int32(*_u8(a,uint32(l2)+8))
if aE!=6{b=c
goto b
}
Fn11380(m,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn11378(m,l0,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+4)=aG
aI=int32(*_u8(a,uint32(l1)+26))
if aI!=1{goto A
}
B:aJ= *_i32(a,uint32(l2))
aK=Fn13712(m,aJ,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn11381(m,l0,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto c
m:av=int32(*_u8(a,uint32(l2)+8))
if av!=6{b=c
goto b
}
Fn11380(m,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11378(m,l0,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+4)=ax
az=int32(*_u8(a,uint32(l1)+26))
if az!=1{goto C
}
D:aA= *_i32(a,uint32(l2))
aB=Fn13712(m,aA,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11381(m,l0,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
k:an=int32(*_u8(a,uint32(l2)+8))
if an!=6{b=c
goto b
}
Fn11380(m,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11378(m,l0,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+4)=ap
s= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=s+4
*_i32(a,uint32(l1)+8)=s
ar= *_i32(a,uint32(l2))
as=Fn13712(m,ar,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn11381(m,l0,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
o:af=int32(*_u8(a,uint32(l2)+8))
if af!=6{b=c
goto b
}
Fn11380(m,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11378(m,l0,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+4)=ah
r= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+16)=r
*_i32(a,uint32(l0)+56)=r+4
aj= *_i32(a,uint32(l2))
ak=Fn13712(m,aj,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn11381(m,l0,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
l:W=int32(*_u8(a,uint32(l2)+8))
if W!=6{b=c
goto b
}
Fn11380(m,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn11378(m,l0,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+4)=Y
q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=q+4
aa= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=q|aa&1
ab= *_i32(a,uint32(l2))
ac=Fn13712(m,ab,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11381(m,l0,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
j: *_i32(a,uint32(l1)+4)= -1
n=0
*_i32(a,uint32(l1)+24)=n
*_i64(a,uint32(l1)+8)= -1
h=1
S=int32(*_u8(a,uint32(l2)+9))
if S==n{b=h
goto b
}
o= *_i32(a,uint32(l2))
T= *_i32(a,uint32(o))
p=T-1
*_i32(a,uint32(o))=p
if p!=0{b=h
goto b
}
U= *_i32(a,uint32(l2))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=h
goto b
q:P=int32(*_u8(a,uint32(l1-4)))
if P&254==32{b=c
goto b
}
Q=Fn11378(m,l0,l2)
a=m.M
R=m.ExcPending
if R==0{*_i32(a,uint32(l1)+4)=Q
goto c
}
a:return 0
C:t= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=t+4
*_i32(a,uint32(l1)+12)=t
goto D
A:u= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+16)=u
*_i32(a,uint32(l0)+56)=u+4
goto B
x:Fn13646(m,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto y
z:aT= *_i32(a,uint32(l1)+16)
aU= *_i32(a,uint32(l0)+56)
L=aT
k=aU
goto f
v:d=l2
goto d
w:d=l2
goto d
t:Fn13646(m,l2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=int32(*_u8(a,uint32(l1)+24))
G=bh
goto u
}
func Fn12640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aW,aX,aY,c,aZ,b,C,aa,ab,ac,ad,h,o,ae,i,D int32
var s,a0,E,F,q,af,G,ag,ah,ai,H,a1,aj,ak,al,a2 int32
var p,a3,a4,a5,a6,I,J,j,a7,a8,a9,t,ba,am,an,bb int32
var bc,k,bd,ao,ap,aq,be,K,ar,bf,u,bg,g,f,L,bh int32
var N,bi,bj,as,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,at,bu int32
var bv,au,bw,bx,by,bz,bA,bB,r,av,bC,bD,O,P,bE,aw int32
var bF,bG,ax,bH,bI,bJ,d,Q,bK,ay,R,az,v,w,aA,bL int32
var bM,aB,S,aC,T,x,aD,bN,bO,aE,bP,aF,bQ,aG,aH,y int32
var bR,aI,U,l,aJ,aK,aL,bS,V,aM,bT,z,bU int32
var bV,aN,W,aO,X,A,bW,bX,bY,bZ,b0,e,aP,aQ,aR,aS int64
var b1,aT,b2,b3,Y,b4,B,b5,b6,b7 int64
var n,aU,Z,aV float64
_=b2
aW=m.G0
aX=m.G4
if aW-aX<65536{goto s
}
aY=m.G0
c=aY-32
m.G0=c
aZ= *_i32(a,uint32(l3)+12)
b=l4+aZ
C=int32(*_u8(a,uint32(l0)+8))
if C!=7{goto t
}
ad=l0
u:h= *_i32(a,uint32(ad))
o=l1
v:ae=int32(*_u8(a,uint32(o)+8))
if ae!=4{goto w
}
bV= *_i64(a,uint32(o))
*_i64(a,uint32(c)+24)=bV
j:B= *_i64(a,uint32(c)+24)
bN=int32(*_u8(a,uint32(h)+8))
if bN&4!=0{goto x
}
aF= *_i32(a,uint32(h)+16)
bQ= *_i32(a,uint32(h)+12)
aG= *_i32(a,uint32(aF+(bQ|base.I32_wrap_i64(B))<<2))
if aG!= -1{goto y
}
z:U=0
A:if U!=0{l=U
goto g
}
h:l=28089048
g:aJ= *_i32(a,uint32(l)+8)
if aJ&65280==0{z=l
goto k
}
if aJ&255==10{goto B
}
V=l
C:aM= *_i32(a,uint32(V))
bT= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=bT+1
z=V
k:b7= *_i64(a,uint32(z))
bU= *_i32(a,uint32(z)+8)
*_i32(a,uint32(b)+8)=bU
*_i64(a,uint32(b))=b7
b:m.G0=c+32
return
s:base.Wasm_trap_unreachable()
for{}
e:aT= *_i64(a,uint32(d)+8)
if aT==0{goto D
}
Y=aT
E:Q= *_i32(a,uint32(h)+16)
bK= *_i32(a,uint32(h)+12)
ay= *_i32(a,uint32(Q+(bK|base.I32_wrap_i64(Y))<<2))
if ay== -1{goto F
}
R=ay+Q
az= *_i32(a,uint32(R)+24)
if az==d{T=R
goto l
}
v=R
w=az
G:b4= *_i64(a,uint32(v)+16)
if b4!=Y{goto i
}
if w==0{goto i
}
aA= *_i32(a,uint32(w)+16)
bL= *_i32(a,uint32(d)+16)
if aA!=bL{goto i
}
bM=Fn37983(m,w+20,d+20,aA)
a=m.M
if bM==0{T=v
goto l
}
i:aB= *_i32(a,uint32(v)+12)
if aB== -1{goto H
}
S=aB+Q
aC= *_i32(a,uint32(S)+24)
if aC!=d{v=S
w=aC
goto G
}
T=S
l:x=T
m:if x!=0{goto I
}
aD=28089048
J:l=aD
goto g
n:if J!=6{goto K
}
g= *_i32(a,uint32(I))
f=l1
L:L=int32(*_u8(a,uint32(f)+8))
if L==4{goto M
}
switch L{case 0:goto N
case 1,2,3,5:au=L
goto o
default:case 6:goto O
case 10:goto P
}
Fn12085(m,f,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto b
t:if C!=10{I=l0
J=C
goto n
}
aa= *_i32(a,uint32(l0))
ab=aa+8
ac=int32(*_u8(a,uint32(aa)+16))
if ac!=7{I=ab
J=ac
goto n
}
ad=ab
goto u
Q:a4=Fn12082(m,h,o,c+16,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
switch a4-4{case 0:goto R
default:goto h
case 2:goto S
}
T:goto Q
U:a3= *_i32(a,uint32(o))
o=a3+8
goto v
V:i= *_i32(a,uint32(o))
D=int32(*_i8(a,uint32(i)+20))
if 57<D{d=i
goto e
}
s= *_i32(a,uint32(i)+16)
if D<=47{goto W
}
X:E=i+20
F=c+24
q=0
af=int32(*_u8(a,uint32(E)))
G=base.B2i32(af==45)
ag=E+G
aN=int64(*_i8(a,uint32(ag)))
if base.B2i32(1<uint32(s))&base.B2i32(aN==48)!=0{p=q
goto f
}
if 19<s-G{p=q
goto f
}
W=aN-48
*_i64(a,uint32(F))=W
if af==45{goto Y
}
ah=1
Z:if s!=ah{goto aa
}
A=W
ab:a2=int32(*_u8(a,uint32(E)))
if a2==45{goto ac
}
if A<0{p=q
goto f
}
ad:p=1
f:if p!=0{goto j
}
d=i
goto e
w:switch ae-6{case 0:goto V
default:goto T
case 4:goto U
}
W:if D!=45{d=i
goto e
}
a0=int32(*_u8(a,uint32(i)+21))
if uint32((a0-58)&255)<246{d=i
goto e
}
goto X
Y:ah=2
goto Z
aa:ai=G^ -1+s
aO=W
H=ag+1
ae:a1=int32(*_u8(a,uint32(H)))
aj=a1-48
if 9<uint32(aj&255){p=q
goto f
}
X=aO*10+base.I64_extend_i32_u(aj)&255
*_i64(a,uint32(F))=X
ak=1
al=ai-ak
if al!=0{ai=al
aO=X
H=H+ak
goto ae
}
A=X
goto ab
ac:if A-1<0{p=q
goto f
}
*_i64(a,uint32(F))=0-A
goto ad
R:bW= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+24)=bW
goto j
S:a6= *_i32(a,uint32(c)+16)
d=a6
goto e
a:return
p: *_i32(a,uint32(b)+8)=1
goto b
af:bI=int32(*_u8(a,uint32(l1)+8))
if bI==0{goto ag
}
ah: *_i32(a,uint32(b)+8)=1
goto b
c:bG= *_i32(a,uint32(j))
ax=bG-1
*_i32(a,uint32(j))=ax
if ax!=0{goto b
}
Fn13596(m,j)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
ai: *_i32(a,uint32(b)+8)=1
goto c
aj:bB=int32(*_u8(a,uint32(k)+8))
if bB!=10{goto c
}
r= *_i32(a,uint32(b))
av= *_i32(a,uint32(r))
if av==1{goto ak
}
*_i32(a,uint32(r))=av-1
O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+8)
bE= *_i32(a,uint32(O)+12)
aw= *_i32(a,uint32(O)+16)
*_i32(a,uint32(b)+8)=aw
*_i32(a,uint32(b)+4)=bE
*_i32(a,uint32(b))=P
if aw&65280==0{goto c
}
bF= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bF+1
goto c
K:if J!=8{goto af
}
j= *_i32(a,uint32(I))
a7= *_i32(a,uint32(j))
*_i32(a,uint32(j))=a7+1
a8=int32(*_u8(a,uint32(l1)+8))
if a8==0{goto al
}
t=l1
am:if l2==1{goto an
}
an=t
ao:bb= *_i32(a,uint32(j)+20)
bc= *_i32(a,uint32(bb)+28)
k=m.T0[bc].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,an,3,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if k==0{goto ai
}
if k==b{goto aj
}
ao= *_i32(a,uint32(k)+8)
if ao&65280==0{u=k
goto q
}
if ao&255==10{goto ap
}
K=k
aq:ar= *_i32(a,uint32(K))
bf= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=bf+1
u=K
q:bX= *_i64(a,uint32(u))
bg= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b)+8)=bg
*_i64(a,uint32(b))=bX
goto c
al:Fn12086(m,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
t=28089048
goto am
an:ba= *_i32(a,uint32(t)+12)
if ba==1{goto ar
}
am=0
as:an=t+am
goto ao
ar:am=16
goto as
ap:ap= *_i32(a,uint32(k))
aq=ap+8
be=int32(*_u8(a,uint32(ap)+17))
if be==0{u=aq
goto q
}
K=aq
goto aq
d:aP=int64(*_u32(a,uint32(g)+16))
aQ=0
if e<aQ{goto at
}
aR=e+1
au:if uint64(aP)<uint64(aR){goto av
}
if e<0{goto aw
}
aS=e
ax:bz=int32(*_u8(a,uint32(g+base.I32_wrap_i64(aS)+20)))
bA= *_i32(a,uint32(bz<<2)+uint32(_consts[48]))
*_i32(a,uint32(b))=bA
*_i32(a,uint32(b)+8)=6
goto b
M:b0= *_i64(a,uint32(f))
e=b0
goto d
ay:bZ=Fn13641(m,f,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
e=bZ
goto d
P:bw= *_i32(a,uint32(f))
f=bw+8
goto L
o:if au&255!=5{goto ay
}
n= *_f64(a,uint32(f))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(n)<<1){e=0
goto d
}
if base.F64_lt(n,float64(-9.223372036854776e+18))|base.F64_ge(n,float64(9.223372036854776e+18))!=0{goto az
}
e=base.I64_trunc_sat_f64_s(n)
goto d
N:bp=int32(*_u8(a,uint32(g)+4))
if bp&64==0{goto aA
}
aB:Fn12086(m,l4)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=int32(*_u8(a,uint32(g)+4))
if bs&64!=0{goto r
}
bt= *_i32(a,uint32(g))
at=bt-1
*_i32(a,uint32(g))=at
if at!=0{goto r
}
Fn11415(m,g)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto b
O:bh=0
*_u8(a,uint32(c)+16)=uint8(bh)
N= *_i32(a,uint32(f))
bi=int32(*_i8(a,uint32(N)+20))
if 57<bi{goto p
}
bj= *_i32(a,uint32(N)+16)
as=0
bk=Fn13637(m,N+20,bj,c+24,as,1,as,c+16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=4{goto p
}
bm=int32(*_u8(a,uint32(c)+16))
if bm==1{goto aC
}
aD:bY= *_i64(a,uint32(c)+24)
e=bY
goto d
aC:bn= *_i32(a,uint32(f))
*_i32(a,uint32(c))=bn
Fn13870(m,2,9595835,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto aD
aA:bq= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bq+1
goto aB
r:bv=int32(*_u8(a,uint32(f)+8))
au=bv
goto o
az:aU=float64(1.8446744073709552e+19)
Z=base.F64_copysign(base.F64_sub(n,base.F64_mul(base.F64_trunc(base.F64_mul(n,float64(5.421010862427522e-20))),aU)),n)
if base.F64_lt(Z,float64(0))!=0{goto aE
}
aV=Z
aF:e=base.I64_trunc_sat_f64_u(aV)
goto d
aE:aV=base.F64_add(Z,aU)
goto aF
at:aR=aQ-e
goto au
av: *_i32(a,uint32(b)+8)=1
goto b
aw:aS=e+aP
goto ax
ak:b1= *_i64(a,uint32(r)+8)
bC= *_i32(a,uint32(r)+16)
*_i32(a,uint32(b)+8)=bC
*_i64(a,uint32(b))=b1
Fn11458(m,r)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto c
ag:Fn12086(m,l4)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto ah
D:b2=Fn13772(m,d)
a=m.M
b3= *_i64(a,uint32(d)+8)
Y=b3
goto E
F:x=0
goto m
H:x=0
goto m
I:aD=x
goto J
x:b5=int64(*_u32(a,uint32(h)+20))
if uint64(b5)<=uint64(B){goto h
}
bO= *_i32(a,uint32(h)+16)
aE=bO+base.I32_wrap_i64(B)<<4
bP=int32(*_u8(a,uint32(aE)+8))
if bP!=0{l=aE
goto g
}
goto h
y:aH=aG
aG:y=aH+aF
b6= *_i64(a,uint32(y)+16)
if b6!=B{goto aH
}
bR= *_i32(a,uint32(y)+24)
if bR==0{U=y
goto A
}
aH:aI= *_i32(a,uint32(y)+12)
if aI!= -1{aH=aI
goto aG
}
goto z
B:aK= *_i32(a,uint32(l))
aL=aK+8
bS=int32(*_u8(a,uint32(aK)+17))
if bS==0{z=aL
goto k
}
V=aL
goto C
}
func Fn12991(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aI,f,aJ,c,aK,d,s,e,t,aL,F,u,G,k,l,H int32
var aM,aN,I,v,J,w,g,aO,K,aP,L,aQ,aR,N,aS,O int32
var aT,aU,P,Q,aV,aW,aX,aY,aZ,R,S,a0,a1,a2,a3,T int32
var a4,a5,U,a6,V,a7,W,X,n,a8,Y,x,h,Z,a9,aa int32
var ba,bb,ab,ac,bc,bd,be,bf,bg,ad,ae,bh,bi,bj,i,y int32
var bk,af,z,ag,o,p,ah,bl,bm,ai,A,aj,B,j,ak,bn int32
var al,bo,bp,am,an,bq,br,bs,bt,bu,ao,ap,bv,bw,bx,aq int32
var by,q,ar,bz,as,bA,at,bB,bC,bD,C,bE,au,bF,av,bG int32
var bH,bI,bJ,aw,bK,bL,ax,ay,bM,bN,bO,bP,az,aA,bQ,D int32
var bR,aB,bS,aC,bT,bU,bV,bW,aD,bX,bY,aE,aF,bZ,b0,b1 int32
var b2,b int32
var aG,b3,b4,E,b5,r,b6,b7,aH,b8 int64
_,_,_,_,_,_,_,_,_=aT,aY,ba,bf,bo,bt,bK,bX,b3
aI=m.G0
f=aI-16
m.G0=f
aJ= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(aJ))
aK= *_i32(a,uint32(l1)+4)
d=l0+aK
s=int32(*_u8(a,uint32(d)+8))
if s==6{goto q
}
a3= *_i32(a,uint32(l1)+16)
if a3!=0{goto r
}
if uint32(s)<=2{goto s
}
*_i32(a,uint32(l0))=l1
aq= *_i32(a,uint32(c)+20)
if aq==0{goto c
}
by= *_i32(a,uint32(c)+16)
q=by+24
ar=aq<<5
t:bz=int32(*_u8(a,uint32(q-16)))
if bz==0{goto g
}
as= *_i32(a,uint32(q))
*_i32(a,uint32(f))=as
bA= *_i32(a,uint32(as)+4)
if bA&64!=0{goto u
}
at=262
v: *_i32(a,uint32(f)+8)=at
bB=Fn13685(m,d,f)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
if bB!=0{goto g
}
bD= *_i32(a,uint32(l1)+4)
C=l0+bD
bE=int32(*_u8(a,uint32(C)+9))
if bE==0{goto h
}
au= *_i32(a,uint32(C))
bF= *_i32(a,uint32(au))
av=bF-1
*_i32(a,uint32(au))=av
if av!=0{goto h
}
bG= *_i32(a,uint32(C))
Fn13802(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
h:bI= *(*int32)(unsafe.Add(a,_consts[49]))
if bI!=0{goto w
}
aw=int32(*_u8(a,uint32(l1)+27))
if aw==18{goto x
}
if aw==34{goto y
}
bP= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bP)+8)=3
b=l1+28
a:m.G0=f+16
return b
q:e= *_i32(a,uint32(d))
aG= *_i64(a,uint32(e)+8)
if aG==0{goto z
}
E=aG
A:t= *_i32(a,uint32(c)+16)
aL= *_i32(a,uint32(c)+12)
F= *_i32(a,uint32(t+(aL|base.I32_wrap_i64(E))<<2))
if F== -1{goto B
}
u=F+t
G= *_i32(a,uint32(u)+24)
if G==e{w=u
goto i
}
k=u
l=G
C:b5= *_i64(a,uint32(k)+16)
if b5!=E{goto d
}
if l==0{goto d
}
H= *_i32(a,uint32(l)+16)
aM= *_i32(a,uint32(e)+16)
if H!=aM{goto d
}
aN=Fn37983(m,l+20,e+20,H)
a=m.M
if aN==0{w=k
goto i
}
d:I= *_i32(a,uint32(k)+12)
if I== -1{goto D
}
v=I+t
J= *_i32(a,uint32(v)+24)
if J!=e{k=v
l=J
goto C
}
w=v
i:g=w
j:aO=int32(*_u8(a,uint32(d)+9))
if aO==0{goto k
}
K= *_i32(a,uint32(d))
aP= *_i32(a,uint32(K))
L=aP-1
*_i32(a,uint32(K))=L
if L!=0{goto k
}
aQ= *_i32(a,uint32(d))
Fn11415(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
k:N=int32(*_u8(a,uint32(l1)+27))
if N!=18{goto E
}
if g!=0{goto F
}
aT=27830836
aU= *(*int32)(unsafe.Add(a,_consts[50]))
P=aU-1
*(*int32)(unsafe.Add(a,_consts[50]))=P
Q= *_i32(a,uint32(l1)+36)
if P==0{goto G
}
H:aV=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if aV!=1{b=Q
goto a
}
aW=Fn12112(m,l0,Q)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
b=aW
goto a
z:b3=Fn13772(m,e)
a=m.M
b4= *_i64(a,uint32(e)+8)
E=b4
goto A
B:g=0
goto j
D:g=0
goto j
b:return 0
I:if g==0{goto J
}
aY=27830836
aZ= *(*int32)(unsafe.Add(a,_consts[50]))
R=aZ-1
*(*int32)(unsafe.Add(a,_consts[50]))=R
S= *_i32(a,uint32(l1)+36)
if R==0{goto K
}
L:a0=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if a0!=1{b=S
goto a
}
a1=Fn12112(m,l0,S)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
b=a1
goto a
E:if N==34{goto I
}
aS= *_i32(a,uint32(l1)+12)
if g!=0{goto M
}
O=2
N: *_i32(a,uint32(l0+aS)+8)=O
b=l1+28
goto a
M:O=3
goto N
F:b=l1+56
goto a
G: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto H
J:b=l1+56
goto a
K: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto L
c:bQ= *_i32(a,uint32(l1)+4)
D=l0+bQ
bR=int32(*_u8(a,uint32(D)+9))
if bR==0{goto l
}
aB= *_i32(a,uint32(D))
bS= *_i32(a,uint32(aB))
aC=bS-1
*_i32(a,uint32(aB))=aC
if aC!=0{goto l
}
bT= *_i32(a,uint32(D))
Fn13802(m,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
l:bV= *(*int32)(unsafe.Add(a,_consts[49]))
if bV!=0{goto O
}
aD=int32(*_u8(a,uint32(l1)+27))
if aD!=18{goto P
}
bX=27830836
bY= *(*int32)(unsafe.Add(a,_consts[50]))
aE=bY-1
*(*int32)(unsafe.Add(a,_consts[50]))=aE
aF= *_i32(a,uint32(l1)+36)
if aE==0{goto Q
}
R:bZ=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bZ!=1{b=aF
goto a
}
b0=Fn12112(m,l0,aF)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
b=b0
goto a
S: *_i32(a,uint32(l0))=l1
goto c
r:if s!=4{goto S
}
r= *_i64(a,uint32(d))
T=0
a4=int32(*_u8(a,uint32(c)+8))
if a4&4!=0{goto T
}
V= *_i32(a,uint32(c)+16)
a7= *_i32(a,uint32(c)+12)
W= *_i32(a,uint32(V+(a7|base.I32_wrap_i64(r))<<2))
if W== -1{x=T
goto e
}
X=W
U:n=X+V
b7= *_i64(a,uint32(n)+16)
if b7!=r{goto m
}
a8= *_i32(a,uint32(n)+24)
if a8!=0{goto m
}
h=n
n:Z=int32(*_u8(a,uint32(l1)+27))
if Z!=18{goto V
}
if h!=0{goto W
}
ba=27830836
bb= *(*int32)(unsafe.Add(a,_consts[50]))
ab=bb-1
*(*int32)(unsafe.Add(a,_consts[50]))=ab
ac= *_i32(a,uint32(l1)+36)
if ab==0{goto X
}
Y:bc=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bc!=1{b=ac
goto a
}
bd=Fn12112(m,l0,ac)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
b=bd
goto a
e:h=x
goto n
T:b6=int64(*_u32(a,uint32(c)+20))
if uint64(r)<uint64(b6){goto Z
}
aa:h=0
goto n
Z:a5= *_i32(a,uint32(c)+16)
U=a5+base.I32_wrap_i64(r)<<4
a6=int32(*_u8(a,uint32(U)+8))
if a6!=0{x=U
goto e
}
goto aa
ab:x=T
goto e
m:Y= *_i32(a,uint32(n)+12)
if Y!= -1{X=Y
goto U
}
goto ab
ac:if h==0{goto ad
}
bf=27830836
bg= *(*int32)(unsafe.Add(a,_consts[50]))
ad=bg-1
*(*int32)(unsafe.Add(a,_consts[50]))=ad
ae= *_i32(a,uint32(l1)+36)
if ad==0{goto ae
}
af:bh=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bh!=1{b=ae
goto a
}
bi=Fn12112(m,l0,ae)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
b=bi
goto a
V:if Z==34{goto ac
}
a9= *_i32(a,uint32(l1)+12)
if h!=0{goto ag
}
aa=2
ah: *_i32(a,uint32(l0+a9)+8)=aa
b=l1+28
goto a
ag:aa=3
goto ah
W:b=l1+56
goto a
X: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto Y
ad:b=l1+56
goto a
ae: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto af
s:i= *(*int32)(unsafe.Add(a,_consts[52]))
y= *_i32(a,uint32(c)+16)
bk= *_i32(a,uint32(c)+12)
aH= *_i64(a,uint32(i)+8)
af= *_i32(a,uint32(y+(bk|base.I32_wrap_i64(aH))<<2))
if af== -1{goto ai
}
z=af+y
ag= *_i32(a,uint32(z)+24)
if ag==i{B=z
goto o
}
o=z
p=ag
aj:b8= *_i64(a,uint32(o)+16)
if b8!=aH{goto f
}
if p==0{goto f
}
ah= *_i32(a,uint32(p)+16)
bl= *_i32(a,uint32(i)+16)
if ah!=bl{goto f
}
bm=Fn37983(m,p+20,i+20,ah)
a=m.M
if bm==0{B=o
goto o
}
f:ai= *_i32(a,uint32(o)+12)
if ai== -1{goto ak
}
A=ai+y
aj= *_i32(a,uint32(A)+24)
if aj!=i{o=A
p=aj
goto aj
}
B=A
o:j=B
p:ak=int32(*_u8(a,uint32(l1)+27))
if ak!=18{goto al
}
if j!=0{goto am
}
bo=27830836
bp= *(*int32)(unsafe.Add(a,_consts[50]))
am=bp-1
*(*int32)(unsafe.Add(a,_consts[50]))=am
an= *_i32(a,uint32(l1)+36)
if am==0{goto an
}
ao:bq=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bq!=1{b=an
goto a
}
br=Fn12112(m,l0,an)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
b=br
goto a
ai:j=0
goto p
ak:j=0
goto p
ap:if j==0{goto aq
}
bt=27830836
bu= *(*int32)(unsafe.Add(a,_consts[50]))
ao=bu-1
*(*int32)(unsafe.Add(a,_consts[50]))=ao
ap= *_i32(a,uint32(l1)+36)
if ao==0{goto ar
}
as:bv=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bv!=1{b=ap
goto a
}
bw=Fn12112(m,l0,ap)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
b=bw
goto a
al:if ak==34{goto ap
}
bn= *_i32(a,uint32(l1)+12)
if j!=0{goto at
}
al=2
au: *_i32(a,uint32(l0+bn)+8)=al
b=l1+28
goto a
at:al=3
goto au
am:b=l1+56
goto a
an: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto ao
aq:b=l1+56
goto a
ar: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto as
x:b=l1+56
goto a
g:az=32
aA=ar-az
if aA!=0{q=q+az
ar=aA
goto t
}
goto c
u:at=6
goto v
w:bJ= *_i32(a,uint32(l0))
b=bJ
goto a
y:bK=27830836
bL= *(*int32)(unsafe.Add(a,_consts[50]))
ax=bL-1
*(*int32)(unsafe.Add(a,_consts[50]))=ax
ay= *_i32(a,uint32(l1)+36)
if ax==0{goto av
}
aw:bM=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bM!=1{b=ay
goto a
}
bN=Fn12112(m,l0,ay)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
b=bN
goto a
av: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto aw
O:bW= *_i32(a,uint32(l0))
b=bW
goto a
ax:b2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+b2)+8)=2
b=l1+28
goto a
P:if aD!=34{goto ax
}
b=l1+56
goto a
Q: *(*int32)(unsafe.Add(a,_consts[50]))=65536
m.Gophper.Yield(m)
a=m.M
goto R
}
func Fn14044(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,aK,b,d,D,aL,P,Q,R,aM,E,f,aN,aO,S,aP int32
var F,aQ,c,T,U,V,W,X,Y,k,Z,aR,aa,ab,ac,ad int32
var aS,aT,aU,ae,af,ag,g,ah,aV,s,aW,aX,t,h,l,aY int32
var G,aZ,a0,ai,u,n,i,a1,a2,a3,aj,a4,a5,ak,al,H int32
var j,I,o,am,J,an,ao,v,w,ap,aq,a6,a7,a8,ar,x int32
var a9,as,at,y,K,au,L,ba,bb,av,bc,aw,ax,ay,bd,be int32
var bf,az,aA,aB,aC,z,N,aD,O,bg,bh,aE,bi,aF,aG,aH int32
var bj,aI,bk,bl,bm,bn,bo,bp,A,B,bq,br,p,q,r,e int32
var bs,bt,bu,aJ,bv,bw,bx,by,bz,bA int64
_,_,_=aW,a4,bn
C=0
aK=m.G0
b=aK-256
m.G0=b
*_i32(a,uint32(b)+44)=l2+4
d= *_i32(a,uint32(l2))
D= -1
if l0<C{goto o
}
aL= *(*int32)(unsafe.Add(a,_consts[53]))
if aL<=l0{goto p
}
P= *(*int32)(unsafe.Add(a,_consts[54]))
if P==0{goto q
}
Q=P+l0*20
R= *_i32(a,uint32(Q))
if 0<=R{E=R
goto h
}
aM=int32(*_u8(a,uint32(Q)+8))
if aM!=1{E=l0
goto h
}
*(*int32)(unsafe.Add(a,_consts[45]))=8
E= -1
h:f=E
f:if f<0{e=D
goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[55]))
if f<aN{goto r
}
s: *_i32(a,uint32(b)+32)=d
F=b+32
aQ=m.G0
c=aQ-176
m.G0=c
switch l1-1{case 0:goto t
case 1:goto u
default:}
*(*int32)(unsafe.Add(a,_consts[45]))=28
g=D
b:m.G0=c+176
e=g
a:m.G0=b+256
return e
o:f=l0
goto f
p:f=l0
goto f
q:f=l0
goto f
v:switch l1-35088{case 0,2,3,5,17,35:goto w
case 1,4,6,7,8,9,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34:goto x
default:}
switch l1-1{case 0:goto y
case 1:goto z
default:}
x: *(*int32)(unsafe.Add(a,_consts[45]))=58
e=D
goto a
r:aO= *(*int32)(unsafe.Add(a,_consts[56]))
S=aO+f*12
aP=int32(*_u8(a,uint32(S)))
if aP!=0{goto v
}
goto s
u:ac=Fn37746(m,f,c+80)
a=m.M
if ac!=0{goto A
}
*_i32(a,uint32(c)+16)=F
*_i32(a,uint32(c)+16)=b+36
ad=0
aS=int32(*_u16(a,uint32(c)+82))
aT= *_i32(a,uint32(F))
aU= *_i32(a,uint32(aT))
if aU!=0{goto B
}
ae=ad
C:af=aS&65531|ae
*_u16(a,uint32(c)+82)=uint16(af)
ag=Fn37747(m,f,af)
a=m.M
if ag==0{g=ad
goto b
}
*(*int32)(unsafe.Add(a,_consts[45]))=ag
g= -1
goto b
t:T=c+80
base.MemoryFill(m,T,int32(0),int32(96))
U=1
*_i32(a,uint32(c)+144)=U
*_i32(a,uint32(c)+96)=f
*_u8(a,uint32(c)+88)=uint8(U)
V=Fn37752(m,T,c+16,2,c+12)
a=m.M
if V!=0{goto D
}
*_i32(a,uint32(c)+8)=b+36
W= *_i32(a,uint32(F))
X= *_i32(a,uint32(c)+12)
if X==0{goto i
}
Y=X
k=c+32
E:Z=int32(*_u16(a,uint32(k-8)))
if Z!=0{goto F
}
aR=int32(*_u8(a,uint32(k-6)))
if aR!=1{goto G
}
bs= *_i64(a,uint32(k))
*_u32(a,uint32(W))=uint32(bs)
g=0
goto b
D: *(*int32)(unsafe.Add(a,_consts[45]))=V
g= -1
goto b
i:ab=0
*_i32(a,uint32(W))=ab
g=ab
goto b
F: *(*int32)(unsafe.Add(a,_consts[45]))=Z
g= -1
goto b
G:aa=Y-1
if aa==0{goto i
}
Y=aa
k=k+32
goto E
A: *(*int32)(unsafe.Add(a,_consts[45]))=ac
g= -1
goto b
B:ae=4
goto C
w:t=4096
H:h=Fn38022(m,t+1)
a=m.M
if h==0{goto j
}
l=m.Gophper.Net_interfaces(m,h,t)
a=m.M
if uint32(l)<=uint32(t){goto I
}
Fn38023(m,h)
a=m.M
if 0<=l{t=l
goto H
}
*(*int32)(unsafe.Add(a,_consts[45]))=0-l
e= -1
goto a
y:s=m.Gophper.Sock_available(m,f)
a=m.M
if s<0{goto J
}
*_i32(a,uint32(d))=s
e=0
goto a
z:ah=0
aV= *_i32(a,uint32(d))
*_u8(a,uint32(S)+1)=uint8(base.B2i32(aV!=ah))
e=ah
goto a
J:if s== -27{goto K
}
L: *(*int32)(unsafe.Add(a,_consts[45]))=0-s
e= -1
goto a
K:aW=Fn14117(m)
a=m.M
aX=m.ExcPending
if aX==0{goto L
}
c:return 0
j:e= -1
goto a
I:aY=0
*_u8(a,uint32(h+l))=uint8(aY)
*_i32(a,uint32(b)+252)=h
G=43
aZ=Fn14045(m,b+252,b+92)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
if aZ==0{goto M
}
ai=b- -64
u=b+108
n=C
N:if base.B2i32(l1==35090)==0{goto O
}
P:aB=b+112
aC=Fn38004(m,u,9718121)
a=m.M
if aC!=0{goto Q
}
R:aH=0
S:if aH==0{B=n
goto k
}
bj=int32(*_u16(a,uint32(b)+112))
if bj!=1{goto P
}
aI=n+32
bk= *_i32(a,uint32(d)+4)
if bk!=0{goto T
}
U:B=aI
k:bq=Fn14045(m,b+252,b+92)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if bq!=0{n=B
goto N
}
p=0
q=B
r=G
d:Fn38023(m,h)
a=m.M
if l1==35090{goto V
}
if p!=0{e=0
goto a
}
*(*int32)(unsafe.Add(a,_consts[45]))=r
goto j
M:p=0
q=C
r=G
goto d
O:i=d+16
W:if l1==35088{goto X
}
ak= *_i32(a,uint32(b)+104)
al=int32(*_u8(a,uint32(ak)))
if al==0{goto Y
}
H=ak+1
j=d
I=14
o=al
Z:am=int32(*_u8(a,uint32(j)))
if o!=am{v=j
w=o
goto g
}
if am==0{v=j
w=o
goto g
}
if I==0{v=j
w=o
goto g
}
J=1
an=j+J
ao=int32(*_u8(a,uint32(H)))
if ao!=0{H=H+J
j=an
I=I-J
o=ao
goto Z
}
v=an
w=0
g:ap=v
aq=w
aa:a6=int32(*_u8(a,uint32(ap)))
if aq-a6==0{goto ab
}
ac:a7=Fn14045(m,b+252,b+92)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
if a7!=0{goto W
}
az=G
ad:aA=0
p=aA
q=aA
r=az
goto d
ae:az=4
goto ad
e:Fn38023(m,h)
a=m.M
e=0
goto a
af:ar=1
x=0
switch l1-35091{case 0:goto ag
default:p=ar
q=x
r=x
goto d
case 2:goto l
case 14:goto ah
case 32:goto ai
}
ab:goto af
X:a1= *_i32(a,uint32(b)+92)
a2= *_i32(a,uint32(i))
if a1!=a2{goto ac
}
a3= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+16)=a3
aj=16
a4=Fn37958(m,d,aj,8635152,b+aj)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
goto e
Y:ap=d
aq=0
goto aa
ai:bf= *_i32(a,uint32(b)+92)
*_i32(a,uint32(i))=bf
goto e
ah:be= *_i32(a,uint32(b)+100)
*_i32(a,uint32(i))=be
goto e
l:as=b+112
at=Fn38004(m,u,9718121)
a=m.M
if at!=0{goto aj
}
ak:ay=0
al:if ay==0{goto ae
}
bd=int32(*_u16(a,uint32(b)+112))
if bd!=1{goto l
}
bt= *_i64(a,uint32(b)+120)
*_i64(a,uint32(i)+8)=bt
bu= *_i64(a,uint32(b)+112)
*_i64(a,uint32(i))=bu
p=ar
q=x
r=x
goto d
ag:a9= *_i32(a,uint32(b)+96)
*_u16(a,uint32(i))=uint16(a9)
goto e
m: *_u16(a,uint32(as))=uint16(ax)
ay=1
goto al
aj:y=at
am:K=Fn37988(m,y,47)
a=m.M
if K!=0{goto an
}
ao:aw=Fn38004(m,u,9718121)
a=m.M
if aw!=0{y=aw
goto am
}
goto ak
an:au=0
*_u8(a,uint32(K))=uint8(au)
L=1
ba=Fn37968(m,K+L)
a=m.M
*_i32(a,uint32(b+48))=ba
base.MemoryFill(m,as,au,int32(128))
bb=Fn37796(m,L,y,b+116)
a=m.M
if bb==L{goto ap
}
av=2
bc=Fn37796(m,av,y,b+120)
a=m.M
if bc==1{ax=av
goto m
}
goto ao
ap:ax=1
goto m
n: *_u16(a,uint32(aB))=uint16(aG)
aH=1
goto S
Q:z=aC
aq:N=Fn37988(m,z,47)
a=m.M
if N!=0{goto ar
}
as:aF=Fn38004(m,u,9718121)
a=m.M
if aF!=0{z=aF
goto aq
}
goto R
ar:aD=0
*_u8(a,uint32(N))=uint8(aD)
O=1
bg=Fn37968(m,N+O)
a=m.M
*_i32(a,uint32(b+48))=bg
base.MemoryFill(m,aB,aD,int32(128))
bh=Fn37796(m,O,z,b+116)
a=m.M
if bh==O{goto at
}
aE=2
bi=Fn37796(m,aE,z,b+120)
a=m.M
if bi==1{aG=aE
goto n
}
goto as
at:aG=1
goto n
T:bl= *_i32(a,uint32(d))
if bl<aI{B=n
goto k
}
aJ=0
*_i64(a,uint32(b)+56)=aJ
*_i64(a,uint32(b)+48)=aJ
bm= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b))=bm
bn=Fn37958(m,b+48,16,8635152,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto c
}
bv= *_i64(a,uint32(b)+112)
*_i64(a,uint32(ai))=bv
bw= *_i64(a,uint32(b)+120)
*_i64(a,uint32(ai)+8)=bw
bp= *_i32(a,uint32(d)+4)
A=bp+n
bx= *_i64(a,uint32(b)+48)
*_i64(a,uint32(A))=bx
by= *_i64(a,uint32(b)+56)
*_i64(a,uint32(A)+8)=by
bz= *_i64(a,uint32(b)+64)
*_i64(a,uint32(A)+16)=bz
bA= *_i64(a,uint32(b)+72)
*_i64(a,uint32(A)+24)=bA
goto U
V: *_i32(a,uint32(d))=q
e=0
goto a
}
func Fn14549(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ay,az,aA,aB,aC,aD,S,aE,d,c,b,e,T,aF,aG,aH int32
var aI,k,aJ,w,aK,aL,aM,l,aN,x,aO,y,U,aP,z,h int32
var V,W,X,aQ,p,A,Y,B,Z,aR,aa,aS,ab,ac,C,ad int32
var aT,D,s,ae,aU,aV,aW,E,i,af,t,aX,F,n,aY,aZ int32
var a0,G,a1,a2,H,o,ag,a3,a4,I,ah,a5,J,a6,ai,a7 int32
var a8,aj,K,ak,a9,L,j,g,al,ba,bb,N,am,bc,an,bd int32
var O,ao,be,bf,bg,ap,u,P,aq,bh,ar,bi,as,bj,bk,bl int32
var bm,q,bn,bo,at,r,f,bp,v,bq,Q,br,R,au,bs,av int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,aw,bC,ax,bD,bE int32
ay=m.G0
az=m.G4
if ay-az<65536{goto z
}
aA=m.G0
m.G0=aA-32
aB= *_i32(a,uint32(l1)+28)
aC=int32(*_u8(a,uint32(aB)+16))
if aC&1!=0{goto b
}
aD= *_i32(a,uint32(l0)+68)
S=Fn14735(m,l0,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if S==0{goto b
}
d=l0
c=l1
b=S
e=aD
A:T= *_i32(a,uint32(b)+44)
aF= *_i32(a,uint32(b)+28)
aG= *_i32(a,uint32(c)+28)
if aF==aG{goto B
}
if T!=6{goto i
}
y=0
if b==y{z=y
goto l
}
U= *_i32(a,uint32(b)+28)
if U==0{z=y
goto l
}
aP= *_i32(a,uint32(U)+16)
z=base.B2i32(aP&130!=0)
l:h= *_i32(a,uint32(b)+28)
if z==0{goto C
}
if h==0{goto D
}
aQ= *_i32(a,uint32(h))
p=h
A=aQ
m:Y= *_i32(a,uint32(c))
if Y!=0{goto E
}
F:if p==0{goto n
}
aS= *_i32(a,uint32(p))
ab=aS
ac=p
G:if ab==37{ae=ac
goto H
}
n:C=0
if b==C{D=C
goto o
}
ad= *_i32(a,uint32(b)+28)
if ad==0{D=C
goto o
}
aT= *_i32(a,uint32(ad)+16)
D=base.B2i32(aT&24!=0)
o:s= *_i32(a,uint32(b)+28)
if D==0{goto I
}
if s==0{goto c
}
ae=s
H:aU= *_i32(a,uint32(ae))
if aU!=37{goto c
}
aV= *_i32(a,uint32(d)+uint32(_consts[57]))
*_i32(a,uint32(d)+uint32(_consts[57]))=aV|1
c:Fn14607(m,d,c,b,565,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
aw=b
J:Fn14716(m,d,aw)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
d:ax=Fn14735(m,d,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ax!=0{b=ax
goto A
}
b:bE=m.G0
m.G0=bE+32
return
z:base.Wasm_trap_unreachable()
for{}
a:return
B:if T==6{goto K
}
aL= *_i32(a,uint32(d)+68)
*_i32(a,uint32(aL)+12)=1
aM= *_i32(a,uint32(c)+12)
if aM!=0{goto b
}
l=Fn14731(m,d,109)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l))=c
x= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l)+4)=x
if x!=0{goto L
}
*_i32(a,uint32(c)+12)=l
M: *_i32(a,uint32(c)+16)=l
Fn14607(m,d,c,l,609,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
K:Fn14716(m,d,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(c)+56)=1
aI= *_i32(a,uint32(c)+12)
if aI!=0{goto b
}
k=Fn14731(m,d,109)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(k))=c
w= *_i32(a,uint32(c)+16)
*_i32(a,uint32(k)+4)=w
if w!=0{goto N
}
*_i32(a,uint32(c)+12)=k
O: *_i32(a,uint32(c)+16)=k
Fn14607(m,d,c,k,609,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
N: *_i32(a,uint32(w)+8)=k
goto O
L: *_i32(a,uint32(x)+8)=l
goto M
p:bA= *_i32(a,uint32(d)+68)
*_i32(a,uint32(bA)+12)=1
goto b
i:E= *_i32(a,uint32(b)+44)
if 13<uint32(E){goto g
}
if int32(1)<<(uint(E)%32)&7948==0{goto P
}
*_i32(a,uint32(b))=c
F= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=F
if F==0{goto q
}
*_i32(a,uint32(F)+8)=b
r: *_i32(a,uint32(c)+16)=b
Q:o=1
e:if o!=0{goto d
}
ag= *_i32(a,uint32(b)+28)
if ag==0{goto R
}
a4= *_i32(a,uint32(ag))
if a4==107{goto c
}
S:I=0
if b==I{J=I
goto s
}
ah= *_i32(a,uint32(b)+28)
if ah==0{J=I
goto s
}
a5= *_i32(a,uint32(ah)+16)
J=base.B2i32(a5&256!=0)
s:if J!=0{goto p
}
a6= *_i32(a,uint32(b)+44)
if a6==6{goto c
}
ai= *_i32(a,uint32(b)+28)
if ai!=0{goto T
}
U:if b==0{goto V
}
a8= *_i32(a,uint32(b)+44)
aj=base.B2i32(a8==4)
W:if aj==0{goto X
}
Y:j= *_i32(a,uint32(c))
if j!=0{goto Z
}
aa:bd= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=bd
*_i32(a,uint32(j)+4)=b
*_i32(a,uint32(b)+8)=j
O= *_i32(a,uint32(j))
*_i32(a,uint32(b))=O
ao= *_i32(a,uint32(b)+4)
if ao!=0{goto ab
}
ac:be= *_i32(a,uint32(O)+12)
if be!=j{goto j
}
*_i32(a,uint32(O)+12)=b
j:Fn14607(m,d,c,b,638,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(e)+20)
*_i64(a,uint32(e)+20)=4294967296
ap= *_i32(a,uint32(b)+44)
if ap==4{goto f
}
u= *_i32(a,uint32(b)+28)
if u==0{goto f
}
P= *_i32(a,uint32(d)+68)
aq= *_i32(a,uint32(u)+16)
if aq&1!=0{goto ad
}
if aq&16!=0{goto t
}
*_i32(a,uint32(P)+16)=0
t:if ap==7{goto f
}
ar= *_i32(a,uint32(u)+20)
if ar==0{goto f
}
*_i32(a,uint32(P)+72)=b
m.T0[ar].(func(*base.Module,int32,int32,int32))(m,d,b,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
f: *_i32(a,uint32(e)+20)=bg
*_i32(a,uint32(e)+24)=0
goto d
I:if s==0{goto i
}
aW= *_i32(a,uint32(s))
switch aW-109{case 0,3:goto c
default:goto i
}
C:if h==0{goto n
}
V=107
W= *_i32(a,uint32(h))
if W==V{p=h
A=V
goto m
}
ab=W
ac=h
goto G
D:X=0
p=X
A=X
goto m
E:B=Y
ae:Z= *_i32(a,uint32(B)+28)
if Z!=0{goto af
}
ag:aa= *_i32(a,uint32(B))
if aa!=0{B=aa
goto ae
}
goto F
af:aR= *_i32(a,uint32(Z))
if aR==A{goto p
}
goto ag
u: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(i)+12)=b
goto Q
ah: *_i32(a,uint32(i)+16)=b
goto u
q: *_i32(a,uint32(c)+12)=b
goto r
g:n=0
aY= *_i32(a,uint32(b)+28)
if aY==n{o=n
goto e
}
aZ=Fn14580(m,b)
a=m.M
if aZ==0{o=n
goto e
}
a0=Fn14583(m,b)
a=m.M
if a0==0{o=n
goto e
}
G= *_i32(a,uint32(b)+28)
if G!=0{goto ai
}
aj:a2=int32(*_u8(a,uint32(G)+9))
if a2&224==0{o=n
goto e
}
*_i32(a,uint32(b))=c
H= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=H
if H==0{goto q
}
*_i32(a,uint32(H)+8)=b
goto r
P:if E!=13{goto g
}
i=c
ak:if i==0{goto g
}
af= *_i32(a,uint32(i))
if af!=0{i=af
goto ak
}
t= *_i32(a,uint32(i)+12)
if t==0{goto ah
}
aX= *_i32(a,uint32(t)+44)
if aX==13{goto g
}
*_i32(a,uint32(t)+4)=b
goto u
ai:a1= *_i32(a,uint32(G))
if a1!=0{o=n
goto e
}
goto aj
R:a3= *_i32(a,uint32(b)+44)
if a3!=4{goto c
}
goto S
al: *_i32(a,uint32(f))=c
Q= *_i32(a,uint32(c)+16)
*_i32(a,uint32(f)+4)=Q
if Q!=0{goto am
}
*_i32(a,uint32(c)+12)=f
an: *_i32(a,uint32(c)+16)=f
br= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=0
R= *_i32(a,uint32(d)+68)
au= *_i32(a,uint32(r)+16)
if au&1!=0{goto ao
}
if au&16!=0{goto v
}
*_i32(a,uint32(R)+16)=0
v:av= *_i32(a,uint32(r)+20)
if av==0{goto h
}
bt= *_i32(a,uint32(f)+44)
if bt==7{goto h
}
*_i32(a,uint32(R)+72)=f
m.T0[av].(func(*base.Module,int32,int32,int32))(m,d,f,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
h: *_i32(a,uint32(e)+20)=br
bv= *_i32(a,uint32(e)+112)
bw= *_i32(a,uint32(e)+116)
if uint32(bv)<=uint32(bw){goto d
}
ap:Fn14476(m,d,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(e)+112)
bz= *_i32(a,uint32(e)+116)
if uint32(bz)<uint32(by){goto ap
}
goto d
k:Fn14607(m,d,c,v,638,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aw=v
goto J
w:bp= *_i32(a,uint32(r))
switch bp-109{case 0,3:goto al
default:v=f
goto k
}
aq:bm= *_i32(a,uint32(d)+68)
*_i32(a,uint32(bm)+12)=1
q=Fn14731(m,d,109)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn14607(m,d,c,q,609,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if q==0{v=0
goto k
}
at= *_i32(a,uint32(q)+28)
if at==0{v=q
goto k
}
r=at
f=q
goto w
T:a7= *_i32(a,uint32(ai))
if a7==37{goto aq
}
goto U
ar:as= *_i32(a,uint32(b)+28)
bj=int32(*_u8(a,uint32(as)+16))
if bj&4==0{r=as
f=b
goto w
}
Fn14607(m,d,c,b,638,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn14538(m,d,c,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto d
V:aj=0
goto W
X:K=0
if b==K{L=K
goto x
}
ak= *_i32(a,uint32(b)+28)
if ak==0{L=K
goto x
}
a9= *_i32(a,uint32(ak)+16)
L=base.B2i32(a9&24!=0)
x:if L==0{goto ar
}
goto Y
Z:g=j
as:al= *_i32(a,uint32(g)+28)
if al==0{goto y
}
ba= *_i32(a,uint32(al))
if ba!=107{goto y
}
bb= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+4)=bb
*_i32(a,uint32(g)+4)=b
*_i32(a,uint32(b)+8)=g
N= *_i32(a,uint32(g))
*_i32(a,uint32(b))=N
am= *_i32(a,uint32(b)+4)
if am!=0{goto at
}
au:bc= *_i32(a,uint32(N)+12)
if bc!=g{goto j
}
*_i32(a,uint32(N)+12)=b
goto j
y:an= *_i32(a,uint32(g))
if an!=0{g=an
goto as
}
goto aa
at: *_i32(a,uint32(am)+8)=b
goto au
ab: *_i32(a,uint32(ao)+8)=b
goto ac
ad: *_i32(a,uint32(P)+8)=0
bh= *_i32(a,uint32(u)+20)
if bh!=0{goto t
}
goto f
am: *_i32(a,uint32(Q)+8)=f
goto an
ao: *_i32(a,uint32(R)+8)=0
bs= *_i32(a,uint32(r)+20)
if bs!=0{goto v
}
goto h
goto h
}
func Fn14979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bY,j,aB,aC,bZ,ab,b0,ac,aD,x,y,b1,aE,b2,ad,b3 int32
var b4,b5,b6,z,aF,ae,aG,b7,aH,b8,aI,aJ,A,d,g,af int32
var b9,l,e,aK,aL,ca,cb,aM,aN,cc,aO,aP,ag,aQ,cd,aR int32
var ce,aS,aT,ah,u,ai,aj,h,aU,cf,cg,ch,B,k,aV,aW int32
var n,f,aX,ci,cj,aY,ak,ck,al,am,aZ,an,a0,a1,o,ao int32
var cl,a2,cm,cn,a3,co,cp,a4,C,cq,cr,cs,v,a5,ct,p int32
var c,cu,cv,w,cw,D,a6,cx,E,q,ap,F,aq,cy,cz,cA int32
var cB,cC,a7,G,a8,H,ar,a9,I,ba,bb,bc,as,bd,be,J int32
var K,bf,r,L,bg,bh,bi,N,bj,bk,bl,cD,at,b int32
var bm,au,bn,av,bo,bp,cE,s,cF,bq,br,cG,cH,cI,cJ,t int64
var O,bs,bt,bu,cK,cL,cM,cN,cO,P,Q,R,cP,cQ,cR,cS int64
var cT,cU,cV,cW,cX,cY,bv,bw,bx,by,cZ,S,T,U,bz,c0 int64
var bA,c1,bB,c2,bC,bD,c3,aw,bE,bF,bG,bH,V,W,i,X int64
var c4,bI,ax,c5,bJ,ay,bK,c6,bL,bM,Y,bN,bO,c7,bP,bQ int64
var az,c8,Z,c9,aA,bR,da,bS,db,bT,bU,bV,aa,bW,bX int64
bY=m.G0
j=bY-16
m.G0=j
aB= *_i32(a,uint32(l0)+uint32(_consts[58]))
if aB==0{goto t
}
if 2<=uint32(aB-3){goto u
}
ab= *_i32(a,uint32(l0)+uint32(_consts[59]))
b0= *_i32(a,uint32(l0)+uint32(_consts[66]))
if b0!=0{x=ab
goto g
}
if uint32(l4)<uint32(ab){goto v
}
ac=ab
w:if uint32(ac)<=1{goto x
}
aD=ac
y:x=aD
g:if l4!=x{b= -72
goto a
}
y= *_i32(a,uint32(l0)+uint32(_consts[60]))
if l2==0{goto l
}
if l1==y{goto l
}
*_i32(a,uint32(l0)+uint32(_consts[67]))=y
*_i32(a,uint32(l0)+uint32(_consts[60]))=l1
b1= *_i32(a,uint32(l0)+uint32(_consts[64]))
*_i32(a,uint32(l0)+uint32(_consts[64]))=l1
*_i32(a,uint32(l0)+uint32(_consts[65]))=l1+(b1-y)
aE=l1
z:b2= *_i32(a,uint32(l0)+uint32(_consts[61]))
if b2==0{goto d
}
bm= *_i64(a,uint32(l0)+uint32(_consts[62]))
if bm==0{goto d
}
au= *_i64(a,uint32(l0)+uint32(_consts[63]))
if uint64(bm)<uint64(au){goto d
}
ad= *_i32(a,uint32(l0)+uint32(_consts[64]))
bn=au-base.I64_extend_i32_u(aE-ad)
if uint64(bn)<=uint64(au){goto A
}
av=0
B:b3= *_i32(a,uint32(l0)+uint32(_consts[65]))
bo=base.I64_extend_i32_u(ad-b3)
if uint64(av)<uint64(bo){goto C
}
bp=bo
D: *_i32(a,uint32(l0)+uint32(_consts[65]))=ad-base.I32_wrap_i64(bp)
d:cE= *_i64(a,uint32(l0)+uint32(_consts[68]))
*_i64(a,uint32(l0)+uint32(_consts[68]))=cE+base.I64_extend_i32_u(l4)
b4= *_i32(a,uint32(l0)+uint32(_consts[58]))
switch b4{case 0:goto E
case 1:goto F
case 2:goto G
case 3,4:goto H
case 5:goto I
case 6:goto J
case 7:goto h
default:b= -1
}
a:m.G0=j+16
return b
t:aC= *_i32(a,uint32(l0)+uint32(_consts[59]))
if aC!=0{x=aC
goto g
}
b= -60
goto a
u:bZ= *_i32(a,uint32(l0)+uint32(_consts[59]))
x=bZ
goto g
v:ac=l4
goto w
x:aD=1
goto y
l:if l2==0{goto d
}
aE=y
goto z
A:av=bn
goto B
C:bp=av
goto D
h:at=0
*_i32(a,uint32(l0)+uint32(_consts[58]))=at
*_i32(a,uint32(l0)+uint32(_consts[59]))=at
b=at
goto a
J:if l4!=0{goto K
}
L: *_i32(a,uint32(l0)+uint32(_consts[58]))=7
cD= *_i32(a,uint32(l0)+uint32(_consts[69]))
*_i32(a,uint32(l0)+uint32(_consts[59]))=cD
b=0
goto a
I:cB= *_i32(a,uint32(l0)+uint32(_consts[70]))
if cB==0{goto h
}
cC= *_i32(a,uint32(l3))
aw= *_i64(a,uint32(l0)+uint32(_consts[71]))
if 32<=uint64(aw){goto M
}
c4= *_i64(a,uint32(l0)+uint32(_consts[72]))
bI=c4+2870177450012600261
N:a7=l0+30008
ax=bI+aw
G=base.I32_wrap_i64(aw)&31
if 8<=uint32(G){goto O
}
bQ=ax
bd=a7
be=G
P:az=bQ
J=bd
K=be
Q:if uint32(K)<4{goto R
}
bf=4
c8=int64(*_u32(a,uint32(J)))
Z=base.I64_rotl(c8*-7046029288634856825^az,int64(23))*-4417276706812531889+1609587929392839161
r=K-bf
L=J+bf
S:if r==0{aa=Z
goto m
}
if r&1==0{goto T
}
bg=1
c9=int64(*_u8(a,uint32(L)))
aA=base.I64_rotl(c9*2870177450012600261^Z,int64(11))* -7046029288634856825
bh=L+bg
bi=r-bg
U:if r==1{aa=aA
goto m
}
bR=aA
N=bh
bj=bi
V:da=int64(*_u8(a,uint32(N+1)))
bS=2870177450012600261
db=int64(*_u8(a,uint32(N)))
bT=11
bU= -7046029288634856825
bV=base.I64_rotl(da*bS^base.I64_rotl(db*bS^bR,bT)*bU,bT)*bU
bk=2
bl=bj-bk
if bl!=0{bR=bV
N=N+bk
bj=bl
goto V
}
aa=bV
m:bW=(int64(uint64(aa)>>33)^aa)* -4417276706812531889
bX=(int64(uint64(bW)>>29)^bW)*1609587929392839161
if cC==base.I32_wrap_i64(int64(uint64(bX)>>32)^bX){goto h
}
b= -22
goto a
H:cq= *_i32(a,uint32(l0)+uint32(_consts[66]))
switch cq{case 0:goto W
case 1:goto X
case 2:goto Y
default:b= -20
goto a
}
G:ak=j+4
ck=int32(*_u8(a,uint32(l3)+2))
al=int32(*_u16(a,uint32(l3)))
am=1
*_i32(a,uint32(ak)+4)=al&am
aZ=3
an=int32(uint32(al)>>(uint(am)%32))&aZ
*_i32(a,uint32(ak))=an
a0=int32(uint32(al|ck<<16)>>(uint(aZ)%32))
*_i32(a,uint32(ak)+8)=a0
switch an-am{case 0:a1=an
goto Z
default:case 2:goto aa
}
a1=a0
Z:o=a1
ab:if 4294967176<uint32(o){goto ac
}
ao= -20
cl= *_i32(a,uint32(l0)+uint32(_consts[73]))
if uint32(cl)<uint32(o){b=ao
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=o
a2= *_i32(a,uint32(j)+4)
*_i32(a,uint32(l0)+uint32(_consts[66]))=a2
cm= *_i32(a,uint32(j)+12)
*_i32(a,uint32(l0)+uint32(_consts[74]))=cm
if o!=0{goto ad
}
if a2!=0{b=ao
goto a
}
co= *_i32(a,uint32(j)+8)
if co!=0{goto ae
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=3
C=2
i: *_i32(a,uint32(l0)+uint32(_consts[58]))=C
b=0
goto a
F:d=l0+95784
g= *_i32(a,uint32(l0)+uint32(_consts[75]))
if l4!=0{goto af
}
ag:af= *_i32(a,uint32(l0)+uint32(_consts[76]))
b9=m.G0
l=b9-16
if d!=0{goto n
}
if g==0{goto n
}
f= -1
b:if 4294967176<uint32(f){goto ah
}
if f!=0{b= -72
goto a
}
aX= *_i32(a,uint32(l0)+uint32(_consts[77]))
if aX==0{goto o
}
ci= *_i32(a,uint32(l0)+uint32(_consts[78]))
if ci==aX{goto o
}
b= -32
goto a
E:b5= *_i32(a,uint32(l0)+uint32(_consts[76]))
if b5!=0{goto ai
}
b6= *_i32(a,uint32(l3))
if b6&-16==407710288{goto aj
}
z=5
ak:if!(uint32(z)<=uint32(l4)){aF= -72
*_i32(a,uint32(l0)+uint32(_consts[75]))=aF
b=aF
goto a
}
ae=int32(*_u8(a,uint32(l3+z-1)))
aG=2
b7= *_i32(a,uint32(ae&3<<(uint(aG)%32))+uint32(_consts[79]))
aH=int32(uint32(ae)>>6)
b8= *_i32(a,uint32(aH<<(uint(aG)%32))+uint32(_consts[80]))
aI=int32(uint32(ae&32)>>5)
aJ=0
A=b7+z+b8+base.B2i32(aI==aJ)+aI&base.B2i32(aH==aJ)
*_i32(a,uint32(l0)+uint32(_consts[75]))=A
if 4294967176<uint32(A){b=A
goto a
}
if l4!=0{goto al
}
am: *_i32(a,uint32(l0)+uint32(_consts[58]))=1
*_i32(a,uint32(l0)+uint32(_consts[59]))=A-l4
b=0
goto a
aj:if l4!=0{goto an
}
ao: *_i32(a,uint32(l0)+uint32(_consts[58]))=6
*_i32(a,uint32(l0)+uint32(_consts[59]))=8-l4
b=0
goto a
ai:z=1
goto ak
an:base.MemoryCopy(m,l0+95784,l3,l4)
goto ao
al:base.MemoryCopy(m,l0+95784,l3,l4)
goto am
af:base.MemoryCopy(m,d+(g-l4),l3,l4)
goto ag
n:if af!=0{goto ap
}
e=5
aq:if uint32(g)<uint32(e){goto ar
}
s=0
*_i64(a,uint32(l0)+uint32(_consts[81]))=s
*_i64(a,uint32(l0)+uint32(_consts[82]))=s
*_i64(a,uint32(l0)+uint32(_consts[83]))=s
*_i64(a,uint32(l0)+uint32(_consts[73]))=s
*_i64(a,uint32(l0)+uint32(_consts[63]))=s
*_i64(a,uint32(l0)+uint32(_consts[84]))=s
if af==1{goto p
}
aM= *_i32(a,uint32(l0)+uint32(_consts[85]))
if aM== -47205080{goto p
}
if aM&-16!=407710288{goto as
}
aN=8
if uint32(g)<uint32(aN){n=aN
goto c
}
*_i32(a,uint32(l0)+uint32(_consts[86]))=1
cc= *_i32(a,uint32(l0)+uint32(_consts[85]))
*_i32(a,uint32(l0)+uint32(_consts[83]))=8
*_i32(a,uint32(l0)+uint32(_consts[77]))=cc-407710288
cF=int64(*_u32(a,uint32(l0)+uint32(_consts[69])))
*_i64(a,uint32(l0)+uint32(_consts[84]))=cF
f=0
goto b
c:f=n
goto b
ap:e=1
goto aq
ar:if g==0{n=e
goto c
}
if af==1{n=e
goto c
}
*_i32(a,uint32(l)+12)= -47205080
aK=0
aL=base.B2i32(g==aK)
if aL==aK{goto at
}
au:ca= *_i32(a,uint32(l)+12)
if ca== -47205080{n=e
goto c
}
*_i32(a,uint32(l)+12)=407710288
if aL==0{goto av
}
aw:cb= *_i32(a,uint32(l)+12)
if cb&-16==407710288{n=e
goto c
}
f= -10
goto b
at:base.MemoryCopy(m,l+12,d,g)
goto au
av:base.MemoryCopy(m,l+12,d,g)
goto aw
p:aO=d+e
aP=aO-1
ag=int32(*_u8(a,uint32(aP)))
aQ=2
cd= *_i32(a,uint32(ag&3<<(uint(aQ)%32))+uint32(_consts[79]))
aR=int32(uint32(ag)>>6)
ce= *_i32(a,uint32(aR<<(uint(aQ)%32))+uint32(_consts[80]))
aS=int32(uint32(ag&32)>>5)
aT=0
ah=cd+e+ce+base.B2i32(aS==aT)+aS&base.B2i32(aR==aT)
if uint32(g)<uint32(ah){goto ax
}
*_i32(a,uint32(l0)+uint32(_consts[83]))=ah
u=int32(*_u8(a,uint32(aP)))
if u&8!=0{goto ay
}
ai=u&32
if ai==0{goto az
}
h=e
br=0
aA:aU=u&3
switch aU-1{case 0:goto aB
case 1:goto aC
case 2:goto aD
default:B=aU
k=h
}
j:aV=1
switch int32(uint32(u)>>6)-aV{case 0:goto aE
case 1:goto aF
case 2:goto aG
default:}
if ai==0{t= -1
goto e
}
cG=int64(*_u8(a,uint32(d+k)))
t=cG
e: *_i32(a,uint32(l0)+uint32(_consts[82]))=int32(uint32(u)>>2)&aV
*_i32(a,uint32(l0)+uint32(_consts[77]))=B
*_i64(a,uint32(l0)+uint32(_consts[84]))=t
aW=0
*_i32(a,uint32(l0)+uint32(_consts[86]))=aW
if ai!=0{goto aH
}
O=br
aI: *_i64(a,uint32(l0)+uint32(_consts[63]))=O
bs=131072
if uint64(bs)<=uint64(O){goto aJ
}
bt=O
aK: *_u32(a,uint32(l0)+uint32(_consts[73]))=uint32(bt)
n=aW
goto c
as:f= -10
goto b
ax:f=ah
goto b
ay:f= -14
goto b
az:aj=int32(*_u8(a,uint32(aO)))
if!(167<uint32(aj)){bq=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aj)>>3)+10))%64)
h=e+1
br=base.I64_extend_i32_u(aj&7)*int64(uint64(bq)>>3)+bq
goto aA
}
f= -16
goto b
aD:ch= *_i32(a,uint32(d+h))
B=ch
k=h+4
goto j
aC:cg=int32(*_u16(a,uint32(d+h)))
B=cg
k=h+2
goto j
aB:cf=int32(*_u8(a,uint32(d+h)))
B=cf
k=h+1
goto j
aG:cJ= *_i64(a,uint32(d+k))
t=cJ
goto e
aF:cI=int64(*_u32(a,uint32(d+k)))
t=cI
goto e
aE:cH=int64(*_u16(a,uint32(d+k)))
t=cH+256
goto e
aH:O=t
goto aI
aJ:bt=bs
goto aK
ah:b=f
goto a
o:cj= *_i32(a,uint32(l0)+uint32(_consts[82]))
if cj!=0{goto aL
}
*_i32(a,uint32(l0)+uint32(_consts[70]))=0
q: *_i32(a,uint32(l0)+uint32(_consts[58]))=2
*_i32(a,uint32(l0)+uint32(_consts[59]))=3
b=0
goto a
aL:aY= *_i32(a,uint32(l0)+uint32(_consts[87]))
*_i32(a,uint32(l0)+uint32(_consts[70]))=base.B2i32(aY==0)
if aY!=0{goto q
}
base.MemoryFill(m,l0+29968,int32(0),int32(88))
*_i64(a,uint32(l0)+uint32(_consts[88]))=7046029288634856825
*_i64(a,uint32(l0)+uint32(_consts[72]))=0
*_i64(a,uint32(l0)+uint32(_consts[89]))= -4417276706812531889
*_i64(a,uint32(l0)+uint32(_consts[90]))=6983438078262162902
goto q
aa:o= -20
goto ab
ac:b=o
goto a
ad:cn= *_i32(a,uint32(j)+8)
if cn!=0{goto aM
}
a3=3
aN:C=a3
goto i
aM:a3=4
goto aN
ae:bu= *_i64(a,uint32(l0)+uint32(_consts[84]))
if bu!= -1{goto aO
}
aP:cp= *_i32(a,uint32(l0)+uint32(_consts[82]))
if cp!=0{goto aQ
}
a4=0
*_i32(a,uint32(l0)+uint32(_consts[59]))=a4
C=a4
goto i
aO:cK= *_i64(a,uint32(l0)+uint32(_consts[62]))
if cK!=bu{b=ao
goto a
}
goto aP
aQ: *_i32(a,uint32(l0)+uint32(_consts[59]))=4
C=5
goto i
r:cu= *_i32(a,uint32(l0)+uint32(_consts[73]))
if uint32(cu)<uint32(c){goto aR
}
cL= *_i64(a,uint32(l0)+uint32(_consts[62]))
*_i64(a,uint32(l0)+uint32(_consts[62]))=cL+base.I64_extend_i32_u(c)
cv= *_i32(a,uint32(l0)+uint32(_consts[70]))
if cv!=0{goto aS
}
aT:if c!=0{goto aU
}
aV:cy= *_i32(a,uint32(l0)+uint32(_consts[59]))
if cy!=0{goto aW
}
cz= *_i32(a,uint32(l0)+uint32(_consts[58]))
if cz==4{goto aX
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=3
*_i32(a,uint32(l0)+uint32(_consts[58]))=2
b=c
goto a
f: *_i32(a,uint32(l0)+uint32(_consts[59]))=0
if 4294967176<uint32(p){b=p
goto a
}
c=p
goto r
X:v= *_i32(a,uint32(l0)+uint32(_consts[74]))
if uint32(l2)<uint32(v){p= -70
goto f
}
if v!=0{goto aY
}
a5=0
aZ:if l1==0{p=a5
goto f
}
if v!=0{goto a0
}
a1:p=v
goto f
W:if uint32(l2)<uint32(l4){goto a2
}
if l1==0{goto a3
}
if l4!=0{goto a4
}
a5:if uint32(l4)<=4294967176{goto s
}
b=l4
goto a
Y:cr=Fn14986(m,l0,l1,l2,l3,l4,1)
a=m.M
p=cr
goto f
a2:b= -70
goto a
s:cs= *_i32(a,uint32(l0)+uint32(_consts[59]))
*_i32(a,uint32(l0)+uint32(_consts[59]))=cs-l4
c=l4
goto r
a3:if l4==0{goto s
}
b= -74
goto a
a4:base.MemoryCopy(m,l1,l3,l4)
goto a5
aY:a5= -74
goto aZ
a0:ct=int32(*_u8(a,uint32(l3)))
base.MemoryFill(m,l1,ct,v)
goto a1
aR:b= -20
goto a
aS:if l1==0{goto k
}
cM= *_i64(a,uint32(l0)+uint32(_consts[71]))
*_i64(a,uint32(l0)+uint32(_consts[71]))=cM+base.I64_extend_i32_u(c)
w= *_i32(a,uint32(l0)+uint32(_consts[91]))
if uint32(w+c)<=31{goto a6
}
D=l1+c
if w!=0{goto a7
}
E=l1
a8:if uint32(E+32)<=uint32(D){goto a9
}
F=E
ba:if uint32(D)<=uint32(F){goto k
}
aq=D-F
if aq!=0{goto bb
}
bc: *_i32(a,uint32(l0)+uint32(_consts[91]))=aq
k:goto aT
a6:if c!=0{goto bd
}
be:cw= *_i32(a,uint32(l0)+uint32(_consts[91]))
*_i32(a,uint32(l0)+uint32(_consts[91]))=cw+c
goto k
bd:base.MemoryCopy(m,l0+29968+w+40,l1,c)
goto be
a7:a6=32-w
if a6!=0{goto bf
}
bg:cx= *_i32(a,uint32(l0)+uint32(_consts[91]))
*_i32(a,uint32(l0)+uint32(_consts[91]))=0
cN= *_i64(a,uint32(l0)+uint32(_consts[90]))
cO= *_i64(a,uint32(l0)+uint32(_consts[92]))
P= -4417276706812531889
Q=31
R= -7046029288634856825
*_i64(a,uint32(l0)+uint32(_consts[90]))=base.I64_rotl(cN+cO*P,Q)*R
cP= *_i64(a,uint32(l0)+uint32(_consts[89]))
cQ= *_i64(a,uint32(l0)+uint32(_consts[93]))
*_i64(a,uint32(l0)+uint32(_consts[89]))=base.I64_rotl(cP+cQ*P,Q)*R
cR= *_i64(a,uint32(l0)+uint32(_consts[72]))
cS= *_i64(a,uint32(l0)+uint32(_consts[94]))
*_i64(a,uint32(l0)+uint32(_consts[72]))=base.I64_rotl(cR+cS*P,Q)*R
cT= *_i64(a,uint32(l0)+uint32(_consts[88]))
cU= *_i64(a,uint32(l0)+uint32(_consts[95]))
*_i64(a,uint32(l0)+uint32(_consts[88]))=base.I64_rotl(cT+cU*P,Q)*R
E=l1-cx+32
goto a8
bf:base.MemoryCopy(m,l0+30008+w,l1,a6)
goto bg
a9:cV= *_i64(a,uint32(l0)+uint32(_consts[88]))
cW= *_i64(a,uint32(l0)+uint32(_consts[72]))
cX= *_i64(a,uint32(l0)+uint32(_consts[89]))
cY= *_i64(a,uint32(l0)+uint32(_consts[90]))
q=E
bv=cV
bw=cW
bx=cX
by=cY
bh:cZ= *_i64(a,uint32(q))
S= -4417276706812531889
T=31
U= -7046029288634856825
bz=base.I64_rotl(cZ*S+by,T)*U
*_i64(a,uint32(l0)+uint32(_consts[90]))=bz
c0= *_i64(a,uint32(q+8))
bA=base.I64_rotl(c0*S+bx,T)*U
*_i64(a,uint32(l0)+uint32(_consts[89]))=bA
c1= *_i64(a,uint32(q+16))
bB=base.I64_rotl(c1*S+bw,T)*U
*_i64(a,uint32(l0)+uint32(_consts[72]))=bB
c2= *_i64(a,uint32(q+24))
bC=base.I64_rotl(c2*S+bv,T)*U
*_i64(a,uint32(l0)+uint32(_consts[88]))=bC
ap=q+32
if uint32(ap)<=uint32(D-32){q=ap
bv=bC
bw=bB
bx=bA
by=bz
goto bh
}
F=ap
goto ba
bb:base.MemoryCopy(m,l0+30008,F,aq)
goto bc
aU: *_i32(a,uint32(l0)+uint32(_consts[60]))=l1+c
goto aV
aW:b=c
goto a
aX:bD= *_i64(a,uint32(l0)+uint32(_consts[84]))
if bD!= -1{goto bi
}
bj:cA= *_i32(a,uint32(l0)+uint32(_consts[82]))
if cA!=0{goto bk
}
*_i32(a,uint32(l0)+uint32(_consts[58]))=0
b=c
goto a
bi:c3= *_i64(a,uint32(l0)+uint32(_consts[62]))
if c3!=bD{b= -20
goto a
}
goto bj
bk: *_i32(a,uint32(l0)+uint32(_consts[58]))=5
*_i32(a,uint32(l0)+uint32(_consts[59]))=4
b=c
goto a
M:bE= *_i64(a,uint32(l0)+uint32(_consts[89]))
bF= *_i64(a,uint32(l0)+uint32(_consts[90]))
bG= *_i64(a,uint32(l0)+uint32(_consts[72]))
bH= *_i64(a,uint32(l0)+uint32(_consts[88]))
V= -4417276706812531889
W=31
i= -7046029288634856825
X=8796714831421723037
bI=((((base.I64_rotl(bE,int64(7))+base.I64_rotl(bF,int64(1))+base.I64_rotl(bG,int64(12))+base.I64_rotl(bH,int64(18))^base.I64_rotl(bF*V,W)*i)*i-X^base.I64_rotl(bE*V,W)*i)*i-X^base.I64_rotl(bG*V,W)*i)*i-X^base.I64_rotl(bH*V,W)*i)*i-X
goto N
O:a8=8
H=G-a8
if H&a8==0{goto bl
}
ay=ax
ar=a7
a9=G
bm:if uint32(H)<8{az=ay
J=ar
K=H
goto Q
}
bK=ay
I=ar
ba=a9
bn:c6= *_i64(a,uint32(I))
bL= -4417276706812531889
bM=31
Y= -7046029288634856825
bN=27
bO=8796714831421723037
c7= *_i64(a,uint32(I+8))
bP=base.I64_rotl(base.I64_rotl(base.I64_rotl(c6*bL,bM)*Y^bK,bN)*Y-bO^base.I64_rotl(c7*bL,bM)*Y,bN)*Y-bO
bb=16
bc=I+bb
as=ba-bb
if 7<uint32(as){bK=bP
I=bc
ba=as
goto bn
}
bQ=bP
bd=bc
be=as
goto P
bl:c5= *_i64(a,uint32(l0)+uint32(_consts[92]))
bJ= -7046029288634856825
ay=base.I64_rotl(base.I64_rotl(c5*-4417276706812531889,int64(31))*bJ^ax,int64(27))*bJ-8796714831421723037
ar=l0+30016
a9=H
goto bm
R:Z=az
r=K
L=J
goto S
T:aA=Z
bh=L
bi=r
goto U
K:base.MemoryCopy(m,l0-l4+95792,l3,l4)
goto L
}
func Fn15832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var g,a,h,i,e,c,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,d,aL,f,aM,aN,aO int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=l,o,q,w,y,E,G,I,K,N,P,R,T,V,Z,ab
_,_,_,_,_,_,_,_,_,_=ad,af,ah,aj,al,an,ap,ar,aB,aE
g=m.G0
a=g-1424
m.G0=a
h=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+28)))
if h&8!=0{goto d
}
i=0
*(*uint8)(unsafe.Add(b,uint32(a)+416))=uint8(i)
if l5!=0{goto e
}
e=9844351
f:if l4!=0{goto g
}
c=9844351
h:switch l1{case 0:goto d
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
default:case 10:goto q
case 11:goto r
case 12:goto s
case 13:goto t
case 15:goto u
case 17:goto v
case 19:goto w
case 21:goto x
case 22:goto y
case 23:goto z
case 24:goto A
case 25:goto B
case 26:goto C
case 27:goto D
case 28:goto E
case 29:goto F
case 30:goto G
case 31:goto H
case 32:goto I
case 33:goto J
case 34:goto K
case 35:goto L
case 36:goto M
case 37:goto N
case 38:goto O
case 39:goto P
}
az=Fn15579(m,9833269)
b=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=az
c:if d==0{goto d
}
aL= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if aL==0{goto Q
}
R:if l3!=0{goto S
}
f=l2
T:Fn15833(m,l0,f,l1,d,l4,l5)
b=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *(*int32)(unsafe.Add(b,_consts[96]))
m.T0[aN].(func(*base.Module,int32))(m,d)
b=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:m.G0=a+1424
return
e:e=l5
goto f
g:c=l4
goto h
b:aD=int32(*(*uint8)(unsafe.Add(b,uint32(a)+416)))
if aD==0{goto U
}
V:aG=0
*(*uint8)(unsafe.Add(b,uint32(a)+1415))=uint8(aG)
aH=Fn15579(m,a+416)
b=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+412))=aH
aJ=Fn15602(m,a+412)
b=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d=aJ
goto c
j: *(*int32)(unsafe.Add(b,uint32(a)+16))=c
aB=Fn37958(m,a+416,1000,9738197,a+16)
b=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
L:ax=Fn15579(m,9726313)
b=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=ax
goto c
K:av=Fn15579(m,9766977)
b=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=av
goto c
J:at=Fn15579(m,9725371)
b=m.M
au=m.ExcPending
if au!=0{goto a
}
d=at
goto c
I: *(*int32)(unsafe.Add(b,uint32(a)+400))=c
ar=Fn37958(m,a+416,1000,9737916,a+400)
b=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
H: *(*int32)(unsafe.Add(b,uint32(a)+384))=c
ap=Fn37958(m,a+416,1000,9738144,a+384)
b=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
G: *(*int32)(unsafe.Add(b,uint32(a)+368))=c
an=Fn37958(m,a+416,1000,9729661,a+368)
b=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
F: *(*int32)(unsafe.Add(b,uint32(a)+352))=c
al=Fn37958(m,a+416,1000,9729697,a+352)
b=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
E: *(*int32)(unsafe.Add(b,uint32(a)+336))=c
aj=Fn37958(m,a+416,1000,9729734,a+336)
b=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
M: *(*int32)(unsafe.Add(b,uint32(a)+320))=c
ah=Fn37958(m,a+416,1000,9773893,a+320)
b=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
D: *(*int32)(unsafe.Add(b,uint32(a)+308))=e
*(*int32)(unsafe.Add(b,uint32(a)+304))=c
af=Fn37958(m,a+416,1000,9734875,a+304)
b=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
C: *(*int32)(unsafe.Add(b,uint32(a)+292))=e
*(*int32)(unsafe.Add(b,uint32(a)+288))=c
ad=Fn37958(m,a+416,1000,9740057,a+288)
b=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
B: *(*int32)(unsafe.Add(b,uint32(a)+272))=c
ab=Fn37958(m,a+416,1000,9725905,a+272)
b=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
A: *(*int32)(unsafe.Add(b,uint32(a)+256))=c
Z=Fn37958(m,a+416,1000,9731421,a+256)
b=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
z:X=Fn15579(m,9724746)
b=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=X
goto c
y: *(*int32)(unsafe.Add(b,uint32(a)+240))=c
V=Fn37958(m,a+416,1000,9756694,a+240)
b=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
x: *(*int32)(unsafe.Add(b,uint32(a)+224))=c
T=Fn37958(m,a+416,1000,9721480,a+224)
b=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
w: *(*int32)(unsafe.Add(b,uint32(a)+208))=c
R=Fn37958(m,a+416,1000,9735029,a+208)
b=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
P: *(*int32)(unsafe.Add(b,uint32(a)+192))=c
P=Fn37958(m,a+416,1000,9725725,a+192)
b=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
O: *(*int32)(unsafe.Add(b,uint32(a)+176))=c
N=Fn37958(m,a+416,1000,9760012,a+176)
b=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
v: *(*int32)(unsafe.Add(b,uint32(a)+164))=e
*(*int32)(unsafe.Add(b,uint32(a)+160))=c
K=Fn37958(m,a+416,1000,9737348,a+160)
b=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
u: *(*int32)(unsafe.Add(b,uint32(a)+144))=c
I=Fn37958(m,a+416,1000,9735068,a+144)
b=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
t: *(*int32)(unsafe.Add(b,uint32(a)+132))=e
*(*int32)(unsafe.Add(b,uint32(a)+128))=c
G=Fn37958(m,a+416,1000,9734652,a+128)
b=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
s: *(*int32)(unsafe.Add(b,uint32(a)+112))=c
E=Fn37958(m,a+416,1000,9757648,a+112)
b=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
r:C=Fn15579(m,9757680)
b=m.M
D=m.ExcPending
if D!=0{goto a
}
d=C
goto c
q:A=Fn15579(m,9773931)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
d=A
goto c
p: *(*int32)(unsafe.Add(b,uint32(a)+96))=c
y=Fn37958(m,a+416,1000,9740033,a+96)
b=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
N: *(*int32)(unsafe.Add(b,uint32(a)+80))=c
w=Fn37958(m,a+416,1000,9740282,a+80)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
o:u=Fn15579(m,9760712)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
goto c
n:s=Fn15579(m,9759503)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
d=s
goto c
m: *(*int32)(unsafe.Add(b,uint32(a)+64))=c
q=Fn37958(m,a+416,1000,9738225,a- -64)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
l: *(*int32)(unsafe.Add(b,uint32(a)+48))=c
o=Fn37958(m,a+416,1000,9766446,a+48)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
k: *(*int32)(unsafe.Add(b,uint32(a)+36))=e
*(*int32)(unsafe.Add(b,uint32(a)+32))=c
l=Fn37958(m,a+416,1000,9827070,a+32)
b=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
i:j=Fn15579(m,9722635)
b=m.M
k=m.ExcPending
if k==0{d=j
goto c
}
a:return
U: *(*int32)(unsafe.Add(b,uint32(a)))=l1
aE=Fn37958(m,a+416,1000,9771937,a)
b=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto V
Q: *(*int32)(unsafe.Add(b,uint32(l0)+40))=l1
goto R
S:f=l3
goto T
}
func Fn16427(m*base.Module,l0 int32){a:=m.M
var n,o,x,y,z,A,B,C,p,D,E,F,G,H,I,J int32
var e,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,f,aM,aN,g,aO,aP,h,i,aQ,aR int32
var q,j,k,aS,aT,r,aU,d,s,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,t,a4,a5,a6,a7,u,b,v,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,by,w,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,l,bQ,bR,bS,bT,bU int32
var c int64
if l0==0{goto b
}
n= *_i32(a,uint32(l0)+112)
o=1
*_i32(a,uint32(l0)+112)=n-o
if o<n{goto b
}
x= *_i32(a,uint32(l0)+284)
Fn19936(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+580)
Fn18829(m,z,9133944,151)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+580)=0
B= *_i32(a,uint32(l0)+584)
Fn18829(m,B,9133944,154)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p=0
*_u8(a,uint32(l0)+588)=uint8(p)
*_i32(a,uint32(l0)+584)=p
D= *_i32(a,uint32(l0)+24)
if D!=0{goto h
}
i:Fn18789(m,1,l0,l0+152)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+24)
Fn18712(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+20)
Fn19852(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e= *_i32(a,uint32(l0)+292)
if e!=0{goto j
}
k:Q= *_i32(a,uint32(l0)+8)
Fn19439(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+12)
Fn19439(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+16)
Fn19439(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+216)
Fn16358(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+180)
Fn19451(m,Y,10555)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+184)
Fn19451(m,aa,10555)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+168)
Fn19522(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+172)=0
ae= *_i32(a,uint32(l0)+596)
Fn19439(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l0!=0{goto l
}
m:aA= *_i32(a,uint32(l0)+392)
Fn18829(m,aA,9133944,4613)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+400)
Fn18829(m,aC,9133944,4614)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+408)
Fn18829(m,aE,9133944,4615)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+416)
Fn18829(m,aG,9133944,4616)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0)+428)
Fn18829(m,aI,9133944,4617)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+360)
Fn18836(m,aK,64,9133944,4618)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f= *_i32(a,uint32(l0)+160)
if f==0{goto c
}
aM= *_i32(a,uint32(f)+36)
if aM==0{goto c
}
Fn17981(m,f)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c:g= *_i32(a,uint32(l0)+164)
if g==0{goto d
}
aO= *_i32(a,uint32(g)+36)
if aO==0{goto d
}
Fn17981(m,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d:h=736
n:i= *_i32(a,uint32(l0+h))
if i==0{goto e
}
aQ= *_i32(a,uint32(i)+36)
if aQ==0{goto e
}
Fn18028(m,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e:q=h+4
if q!=840{h=q
goto n
}
j=840
o:k= *_i32(a,uint32(l0+j))
if k==0{goto f
}
aS= *_i32(a,uint32(k)+36)
if aS==0{goto f
}
Fn17981(m,k)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f:r=j+4
if r!=900{j=r
goto o
}
aU= *_i32(a,uint32(l0)+980)
if aU!=0{goto p
}
q:a5= *_i32(a,uint32(l0)+976)
Fn18829(m,a5,9133944,4632)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l0)+992)
if a7!=0{goto r
}
s:bA= *_i32(a,uint32(l0)+988)
Fn18829(m,bA,9133944,4644)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(l0)+220)
Fn18829(m,bC,9133944,4645)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+968)
Fn18829(m,bE,9133944,4647)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l0)+972)
Fn18829(m,bG,9133944,4648)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l0)+1016)
Fn18829(m,bI,9133944,4650)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l0)+1024)
Fn18829(m,bK,9133944,4651)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(l0)+604)
Fn19031(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l0)+672)
Fn18829(m,bO,9133944,4659)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
l=l0+484
if l!=0{goto t
}
g:Fn18829(m,l0,9133944,4672)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
b:return
a:return
h:Fn16575(m,l0,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto i
j:K= *_i32(a,uint32(e)+4)
Fn18829(m,K,9129746,134)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(e)+8)
Fn19451(m,N,11131)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn18829(m,e,9129746,136)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto k
l:ag= *_i32(a,uint32(l0)+532)
Fn18829(m,ag,9124791,37)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+568)
Fn18829(m,ai,9124791,38)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+536)
Fn17307(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+540)
Fn17307(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+544)
Fn17307(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+548)
Fn17307(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+552)
Fn17307(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+556)
Fn17307(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0)+560)
Fn17307(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+564)
Fn17307(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=0
*_i64(a,uint32(l0)+572)=c
*_i64(a,uint32(l0)+564)=c
*_i64(a,uint32(l0)+556)=c
*_i64(a,uint32(l0)+548)=c
*_i64(a,uint32(l0)+540)=c
*_i64(a,uint32(l0)+532)=c
*_i64(a,uint32(l0)+524)=c
*_i64(a,uint32(l0)+516)=c
*_i32(a,uint32(l0)+572)=1024
goto m
p:d=8
s=0
u:aV= *_i32(a,uint32(l0)+976)
aW= *_i32(a,uint32(aV+d-8))
Fn18829(m,aW,9133944,4628)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0)+976)
aZ= *_i32(a,uint32(aY+d-4))
Fn18829(m,aZ,9133944,4629)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0)+976)
a2= *_i32(a,uint32(a1+d))
Fn18829(m,a2,9133944,4630)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
t=s+1
a4= *_i32(a,uint32(l0)+980)
if uint32(t)<uint32(a4){d=d+40
s=t
goto u
}
goto q
r:u=0
b=u
v=u
v:a8= *_i32(a,uint32(l0)+988)
a9= *_i32(a,uint32(a8+b))
Fn18829(m,a9,9133944,4634)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l0)+988)
bc= *_i32(a,uint32(bb+b+8))
Fn18829(m,bc,9133944,4635)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l0)+988)
bf= *_i32(a,uint32(be+b+12))
Fn18829(m,bf,9133944,4636)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l0)+988)
bi= *_i32(a,uint32(bh+b+16))
Fn18829(m,bi,9133944,4637)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0)+988)
bl= *_i32(a,uint32(bk+b+20))
Fn18829(m,bl,9133944,4638)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+988)
bo= *_i32(a,uint32(bn+b+24))
Fn18829(m,bo,9133944,4639)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(l0)+988)
br= *_i32(a,uint32(bq+b+28))
Fn18829(m,br,9133944,4640)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l0)+988)
bu= *_i32(a,uint32(bt+b+32))
Fn18829(m,bu,9133944,4641)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(l0)+988)
bx= *_i32(a,uint32(bw+b+36))
Fn18829(m,bx,9133944,4642)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
w=v+1
bz= *_i32(a,uint32(l0)+992)
if uint32(w)<uint32(bz){b=b+60
v=w
goto v
}
goto s
t:bQ= *_i32(a,uint32(l))
Fn16414(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l)+4)
Fn18829(m,bS,9127954,162)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto g
goto g
}
func Fn17618(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aq,ar,C,as,t,at,au,D,E,av,aw,F,ax,d,u,v int32
var G,ay,az,aA,n,aB,o,aC,f,w,x,aD,aE,H,I,e int32
var aF,aG,J,aH,aI,g,b,aJ,K,c,L,N,aK,O,aL,aM int32
var h,P,Q,aN,y,z,aO,aP,aQ,R,aR,aS,aT,S,aU,k int32
var aV,aW,T,aX,aY,U,V,W,A,aZ,a0,X,a1,a2,a3,i int32
var a4,p,Y,a5,a6,Z,a7,a8,a9,aa,ab,ba,ac,ad,ae,j int32
var bb,af,bc,ag,q,r,bd,be,ah,bf,l,bg,s,bh,bi,bj int32
var bk,bl,bm,ai,bn,bo,bp,B int32
var bq,aj,br,ak,bs,al,bt,am,bu,an,bv,ao,bw,ap,bx int64
if uint32(l2-65536)<=4294901761{goto n
}
t= *_i32(a,uint32(l1))
at=int32(*_u8(a,uint32(t)+1))
au=int32(*_u8(a,uint32(t)))
D=2
*_i32(a,uint32(l1))=t+D
E=at|au<<8
if E!=l2-D{goto o
}
if l0==0{goto h
}
d= *_i32(a,uint32(l0))
if d==0{goto h
}
p:u=0
if d==u{n=u
goto i
}
v= *_i32(a,uint32(d))
if v==0{n=u
goto i
}
G=v-1
*_i32(a,uint32(d))=G
ay= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(ay!=0)|base.B2i32(v<3)
az= *_i32(a,uint32(d)+4)
aA= *_i32(a,uint32(az+G<<2))
n=aA
i:if n==0{f=d
goto j
}
Fn17622(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto p
n:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9122469,262,9182824)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C=0
Fn17930(m,50,105,C,C)
a=m.M
as=m.ExcPending
if as==0{return 0
}
a:return 0
o:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9122469,268,9182824)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
F=0
Fn17930(m,50,105,F,F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
return 0
e:return B
f:B=0
goto e
j:w=E
q:switch w{case 0:goto r
case 1:goto s
default:}
x= *_i32(a,uint32(l1))
aD=int32(*_u8(a,uint32(x)+1))
aE=int32(*_u8(a,uint32(x)))
H=2
*_i32(a,uint32(l1))=x+H
I=w-H
e=aD|aE<<8
if uint32(I)<=uint32(e-1){goto t
}
aI=m.G0
g=aI-16
m.G0=g
if uint32(e-65536)<4294901761{goto u
}
b=Fn18827(m,64,9122450,24)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if b!=0{goto v
}
w:if b==0{goto x
}
c= *_i32(a,uint32(l1))
L=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(b))=L
if L==0{goto y
}
af=Fn18843(m,c,e,9122469,135)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+4)=af
if af==0{l=b
goto b
}
*_i32(a,uint32(b)+8)=e
ag=c+e
z: *_i32(a,uint32(l1))=ag
s=b
A:m.G0=g+16
if s==0{goto g
}
bh=Fn19448(m,f,s)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{w=I-e
goto q
}
Fn17622(m,s)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
g:if l0!=0{goto B
}
k:Fn17623(m,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto f
h:o=Fn19435(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if o!=0{goto C
}
D:if o==0{goto f
}
f=o
goto j
C: *_i32(a,uint32(o)+24)=11132
goto D
s:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9122469,289,9182824)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ai=0
Fn17930(m,50,105,ai,ai)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto g
r:if l0==0{B=f
goto e
}
bk= *_i32(a,uint32(l0))
if bk!=0{B=f
goto e
}
*_i32(a,uint32(l0))=f
return f
t:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9122469,296,9182824)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
J=0
Fn17930(m,50,105,J,J)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto g
b:Fn17622(m,l)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
s=0
goto A
c:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9122469,r,9196182)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ah=0
Fn17930(m,50,104,ah,ah)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
l=q
goto b
u:q=0
r=76
goto c
v:K= -1
*_i32(a,uint32(b))=K
*_i32(a,uint32(b)+52)=K
goto w
x:l=0
goto b
y:if uint32(e)<43{goto E
}
N=Fn18843(m,c+1,32,9122469,104)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+12)=N
if N==0{l=b
goto b
}
*_i32(a,uint32(b)+16)=32
bq=int64(*_u8(a,uint32(c)+33))
aj=bq<<56
*_i64(a,uint32(b)+24)=aj
br=int64(*_u8(a,uint32(c)+34))
ak=br<<48|aj
*_i64(a,uint32(b)+24)=ak
bs=int64(*_u8(a,uint32(c)+35))
al=bs<<40|ak
*_i64(a,uint32(b)+24)=al
bt=int64(*_u8(a,uint32(c)+36))
am=bt<<32|al
*_i64(a,uint32(b)+24)=am
bu=int64(*_u8(a,uint32(c)+37))
an=bu<<24|am
*_i64(a,uint32(b)+24)=an
bv=int64(*_u8(a,uint32(c)+38))
ao=bv<<16|an
*_i64(a,uint32(b)+24)=ao
bw=int64(*_u8(a,uint32(c)+39))
ap=bw<<8|ao
*_i64(a,uint32(b)+24)=ap
bx=int64(*_u8(a,uint32(c)+40))
*_i64(a,uint32(b)+24)=ap|bx
*_i32(a,uint32(g)+12)=c+36
O=e-43
aL=int32(*_u8(a,uint32(c)+42))
aM=int32(*_u8(a,uint32(c)+41))
h=aL|aM<<8
if uint32(O)<uint32(h){goto F
}
P=c+43
if h!=0{goto G
}
H: *_i32(a,uint32(b)+36)=h
*_i32(a,uint32(g)+12)=P+h
y=g+12
z=O-h
aO= *_i32(a,uint32(b))
if aO!=0{goto I
}
if uint32(z)<=4{goto J
}
k= *_i32(a,uint32(y))
aV=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(b)+40)=uint8(aV)
aW=int32(*_u8(a,uint32(k)+1))
*_u8(a,uint32(b)+41)=uint8(aW)
T=0
aX= *_i32(a,uint32(b))
if aX!=0{A=T
goto l
}
aY=int32(*_u8(a,uint32(b)+40))
if aY!=4{A=T
goto l
}
U=int32(*_u8(a,uint32(b)+41))
if U==1{goto K
}
V=0
L:if U==3{goto M
}
W=V
N:A=W
l:if A==0{goto O
}
a2=int32(*_u8(a,uint32(k)+3))
a3=int32(*_u8(a,uint32(k)+2))
i=a2|a3<<8
a4= *_i32(a,uint32(y))
p=k+4
Y=a4-p
if uint32(Y+z)<uint32(i){goto P
}
a8= *_i32(a,uint32(b)+44)
Fn18829(m,a8,9122450,172)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
aa=0
*_i32(a,uint32(b)+60)=aa
*_i64(a,uint32(b)+44)=0
if p==aa{goto m
}
if i==0{goto m
}
ab=Fn18843(m,p,i,9122450,178)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+44)=ab
ac=0
if ab==ac{ad=ac
goto Q
}
*_i32(a,uint32(b)+48)=i
m:ad=1
Q:if ad==1{goto R
}
ae= -1
S:j=ae
d:if j<=0{goto T
}
bb= *_i32(a,uint32(g)+12)
ag=bb+(z-j)
goto z
E:q=b
r=99
goto c
F:q=b
r=114
goto c
G:Q=Fn18843(m,P,h,9122469,118)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+32)=Q
if Q==0{l=b
goto b
}
goto H
I:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9122469,31,8909150)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
R=0
Fn17930(m,50,103,R,R)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
j= -1
goto d
J:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9122469,42,8909150)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
S=0
Fn17930(m,50,107,S,S)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
j= -1
goto d
K:V=668
goto L
M:W=794
goto N
O:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9122469,51,8909150)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
X=0
Fn17930(m,50,107,X,X)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j= -1
goto d
P:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9122469,58,8909150)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Z=0
Fn17930(m,50,107,Z,Z)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
j= -1
goto d
R: *_i32(a,uint32(y))=i+p
ae=i-Y
goto S
T:q=b
r=128
goto c
B:bo= *_i32(a,uint32(l0))
if bo!=0{goto f
}
goto k
goto k
}
func Fn19568(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aw,b,ax,y,j,ay,z,az,aA,aB,N,aC,aD,u,O int32
var P,aa,A,aE,aF,aG,e,B,aH,aI,aJ,v,Q,ab,ac,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,R,S,ad,k,C,aV int32
var d,aW,aX,T,aY,aZ,a0,U,a1,D,a2,a3,ae,a4,a5,a6 int32
var l,a7,a8,af,ag,a9,ah,ai,ba,aj,n,E,bb,bc,bd,ak int32
var al,am,V,be,bf,bg,bh,bi,an,bj,bk,w,f,bl,bm,W int32
var bn,ao,ap,F,aq,X,ar,as,G,bo,bp,bq,br,bs,o,g int32
var h,at,bt,bu,Y,bv,i,bw,x,bx,by,bz,Z,bA,bB,bC int32
var bD,bE,au,bF,H,I,J,K,L,p,q,r,s,t,bG,bH int32
var bI,bJ,bK,bL,av int32
var bM int64
_,_=a2,a7
c=0
aw=m.G0
b=aw-48
m.G0=b
if l2==c{goto v
}
ax= *_i32(a,uint32(l2))
y=ax
w:j=Fn17099(m,24350400)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if j==0{p=0
q=c
r=c
s=c
t=c
goto b
}
if y==1{goto x
}
if 0<y{goto j
}
k=c
C=c
y:if l1!=0{goto z
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9132691,163,9313117)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
U=0
Fn17930(m,34,786690,U,U)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
K=U
e:L=0
p=L
q=L
r=K
s=L
t=L
b:Fn19439(m,r)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn19549(m,t)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn19982(m,s)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17052(m,p)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17052(m,q)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn19566(m,j)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
av=c
A:m.G0=b+48
return av
v:y= -1
goto w
a:return 0
f:av=j
goto A
j:u=c
O=c
P=c
B:aa=2
A=0
if l2==A{e=A
goto g
}
if u<0{e=A
goto g
}
aE= *_i32(a,uint32(l2))
if aE<=u{e=A
goto g
}
aF= *_i32(a,uint32(l2)+4)
aG= *_i32(a,uint32(aF+u<<2))
e=aG
g:B= *_i32(a,uint32(e)+8)
if B==0{v=aa
goto h
}
aH=int32(*_u8(a,uint32(B)))
if aH==0{v=aa
goto h
}
aI=Fn37990(m,B,8528916)
a=m.M
if aI==0{goto C
}
aJ=Fn37990(m,B,8543737)
a=m.M
if aJ!=0{goto D
}
v=1
h:Q= *_i32(a,uint32(e)+4)
ab=Fn37990(m,Q,9016520)
a=m.M
if ab|P==0{goto E
}
ac=Fn37990(m,Q,8655574)
a=m.M
if ac|O==0{R=v
S=P
goto k
}
aK=Fn37990(m,Q,8926596)
a=m.M
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if ac==0{goto l
}
if ab==0{goto l
}
if aK!=0{goto F
}
l:Fn17929(m,9132691,149,9313117)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b))=aN
Fn17930(m,34,171,8607885,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
m:K=0
goto e
x:z=0
if l2==z{N=z
goto n
}
az= *_i32(a,uint32(l2))
if az<=z{N=z
goto n
}
aA= *_i32(a,uint32(l2)+4)
aB= *_i32(a,uint32(aA+0))
N=aB
n:aC= *_i32(a,uint32(N)+4)
aD=Fn37990(m,aC,8926596)
a=m.M
if aD==0{goto f
}
goto j
G:k=R
C=S
goto y
k:ad=u+1
if y!=ad{u=ad
O=R
P=S
goto B
}
goto G
D:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9132691,137,9313117)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
bM= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b)+32)=bM
Fn17930(m,34,120,8607600,b+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto m
C:v=3
goto h
E:R=O
S=v
goto k
F:Fn17929(m,9132691,153,9313117)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+16)=aQ
Fn17930(m,34,172,8607885,b+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto m
H:D= *_i32(a,uint32(l1)+8)
a2=Fn17932(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ae= *_i32(a,uint32(l1)+28)
if ae!=0{goto I
}
l=base.B2i32(d==D)
J:a7=Fn17933(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 1<uint32(C){goto o
}
af=1
if(base.B2i32(C!=af)|l)&af==0{goto o
}
if(base.B2i32(d!=D)|l)&1!=0{goto K
}
ao=0
L:ap=0
o=ao
g=ap
h=ap
M:if k==3{goto N
}
if g!=0{goto p
}
H=h
I=o
J=0
i: *_i32(a,uint32(j)+8)=H
*_i32(a,uint32(j)+4)=J
*_i32(a,uint32(j))=I
goto f
z:aV=int32(*_u8(a,uint32(l1)))
if aV&1!=0{goto f
}
d= *_i32(a,uint32(l1)+4)
if d!=0{goto H
}
Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9132691,167,9313117)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
T=0
Fn17930(m,34,121,T,T)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
K=T
goto e
I:a4= *_i32(a,uint32(l1)+8)
a5=Fn19830(m,a4,ae)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
l=base.B2i32(a5!=0)
goto J
c:bo= *_i32(a,uint32(d)+28)
bp=Fn19983(m,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn17050(m,d+4)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
o=G
g=bp
h=br
goto M
q:X=0
if k==2{G=X
goto c
}
ar=0
as=1
if(base.B2i32(k!=as)|l)&as!=0{H=ar
I=X
J=ar
goto i
}
G=X
goto c
r:if k==3{G=F
goto c
}
if F==0{goto q
}
aq=0
H=aq
I=F
J=aq
goto i
K:if k==3{G=0
goto c
}
goto q
o:ag=Fn19840(m,d,82,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ag<0{goto O
}
ai=base.B2i32(d!=D)|l
ba= *_i32(a,uint32(d)+56)
aj=Fn19877(m,ba,ag)
a=m.M
if aj==0{goto s
}
if ai&1==0{goto s
}
n=0
E=Fn19682(m,aj)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if E==0{p=n
q=n
r=n
s=n
t=n
goto b
}
bc= *_i32(a,uint32(E))
if bc!=0{goto P
}
Fn17052(m,E)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
w=1
f=n
d:if C!=3{goto t
}
if f!=0{goto t
}
Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9132691,216,9313117)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
W=0
Fn17930(m,34,123,W,W)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
K=W
goto e
u:al= *_i32(a,uint32(l1)+28)
if al==0{goto Q
}
V=0
*_i32(a,uint32(b)+44)=V
be=Fn20000(m,b+44,al)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto R
}
an=V
S:bj= *_i32(a,uint32(b)+44)
Fn19998(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
w=V
f=an
goto d
O:ah=1
if(base.B2i32(d!=D)|l)&ah==0{goto u
}
w=ah
f=0
goto d
s:ak=1
if ai&ak==0{goto u
}
w=ak
f=0
goto d
P:F=E
goto r
Q:am=0
w=am
f=am
goto d
R:bg= *_i32(a,uint32(b)+44)
bh=Fn19752(m,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
an=bh
goto S
t:if w!=0{F=f
goto r
}
ao=f
goto L
p:i=Fn19435(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if i!=0{goto T
}
U:if i!=0{goto V
}
W:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9132691,245,9313117)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Z=0
Fn17930(m,34,524301,Z,Z)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
p=h
q=o
r=i
s=g
t=Z
goto b
N:if h!=0{goto X
}
at=0
Y:if at!=0{goto p
}
Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9132691,238,9313117)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Y=0
Fn17930(m,34,122,Y,Y)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
p=h
q=o
r=Y
s=g
t=0
goto b
X:at=g
goto Y
Z:bB=Fn19448(m,i,x)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{goto aa
}
*_i32(a,uint32(x)+4)=g
*_i32(a,uint32(x))=4
H=h
I=o
J=i
goto i
T: *_i32(a,uint32(i)+24)=12004
goto U
V:x=Fn17099(m,24349032)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if x!=0{goto Z
}
goto W
aa:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9132691,249,9313117)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
au=0
Fn17930(m,34,524303,au,au)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
p=h
q=o
r=i
s=g
t=x
goto b
}
func Fn19743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,aI,j,c,aJ,aK,x,aL,d,J,K,L,N,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,e,aM,f,aN int32
var aO,at,aP,au,aQ,aR,aS,y,aT,b,av,aU,k,aV,g,aw int32
var ax,aW,z,h,aX,ay,aY,l,aZ,a0,a1,a2,A,n,a3,a4 int32
var a5,o,p,a6,a7,q,B,a8,r,az,a9,s,ba,bb,bc,bd int32
var t,C,be,bf,bg,u,bh,v,bi,bj,bk,bl,bm,bn,bo,aA int32
var aB,bp,w,D,bq,br,bs,aC,bt,bu,E,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,aD,bG,bH,bI,aE,bJ,F,bK,bL,bM int32
var bN,bO,aF,bP,bQ,bR,aG,bS,bT,bU,bV,G,bW,bX,bY,bZ int32
var aH,b0,b1,i,b2,b3,b4,H int32
I=0
aI=m.G0
j=aI-16
m.G0=j
c= *_i32(a,uint32(l2)+8)
if c==I{goto o
}
d= *_i32(a,uint32(l2)+4)
J=8797395
K=Fn37997(m,J)
a=m.M
L=Fn38000(m,d,J,K)
a=m.M
if L!=0{goto p
}
N=int32(*_u8(a,uint32(d+K)))
O=base.B2i32(N!=46)&base.B2i32(N!=0)
q:if O==0{e=1
goto b
}
P=9271213
Q=Fn37997(m,P)
a=m.M
R=Fn38000(m,d,P,Q)
a=m.M
if R!=0{goto r
}
S=int32(*_u8(a,uint32(d+Q)))
T=base.B2i32(S!=46)&base.B2i32(S!=0)
s:if T==0{e=6
goto b
}
U=9212277
V=Fn37997(m,U)
a=m.M
W=Fn38000(m,d,U,V)
a=m.M
if W!=0{goto t
}
X=int32(*_u8(a,uint32(d+V)))
Y=base.B2i32(X!=46)&base.B2i32(X!=0)
u:if Y==0{e=2
goto b
}
Z=9313279
aa=Fn37997(m,Z)
a=m.M
ab=Fn38000(m,d,Z,aa)
a=m.M
if ab!=0{goto v
}
ac=int32(*_u8(a,uint32(d+aa)))
ad=base.B2i32(ac!=46)&base.B2i32(ac!=0)
w:if ad==0{e=8
goto b
}
ae=9239335
af=Fn37997(m,ae)
a=m.M
ag=Fn38000(m,d,ae,af)
a=m.M
if ag!=0{goto x
}
ah=int32(*_u8(a,uint32(d+af)))
ai=base.B2i32(ah!=46)&base.B2i32(ah!=0)
y:if ai==0{e=7
goto b
}
aj=8939953
ak=Fn37997(m,aj)
a=m.M
al=Fn38000(m,d,aj,ak)
a=m.M
if al!=0{goto z
}
am=int32(*_u8(a,uint32(d+ak)))
an=base.B2i32(am!=46)&base.B2i32(am!=0)
A:if an==0{e=4
goto b
}
ao=8940020
ap=Fn37997(m,ao)
a=m.M
aq=Fn38000(m,d,ao,ap)
a=m.M
if aq!=0{goto B
}
ar=int32(*_u8(a,uint32(d+ap)))
as=base.B2i32(ar!=46)&base.B2i32(ar!=0)
C:if as!=0{goto D
}
e=0
b:aM=m.G0
f=aM-48
m.G0=f
if c==0{goto E
}
if l0!=0{b=l0
goto j
}
au=Fn17099(m,24349032)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if au!=0{b=au
goto j
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9126157,525,9300661)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
y=0
Fn17930(m,34,524301,y,y)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
i=y
d:m.G0=f+48
H=i
k:m.G0=j+16
return H
o:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9126157,608,8430619)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
x=0
Fn17930(m,34,124,x,x)
a=m.M
aL=m.ExcPending
if aL==0{H=x
goto k
}
a:return 0
D:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9126157,627,8430619)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(j))=d
Fn17930(m,34,117,8607885,j)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
H=0
goto k
p:O=L
goto q
r:T=R
goto s
t:Y=W
goto u
v:ad=ab
goto w
x:ai=ag
goto y
z:an=al
goto A
B:as=aq
goto C
E:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9126157,516,9300661)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
at=0
Fn17930(m,34,124,at,at)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
i=I
goto d
j:switch e{case 0:goto F
case 1,2,6:goto G
default:case 4:goto H
case 7:goto I
case 8:goto J
}
Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9126157,573,9300661)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aE=0
Fn17930(m,34,167,aE,aE)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
c:if l0==0{goto K
}
l:i=0
goto d
f:Fn19982(m,u)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn19532(m,l1,G)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17928(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17929(m,9126157,561,9300661)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aH=0
Fn17930(m,34,149,aH,aH)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto c
e: *_i32(a,uint32(b))=e
i=b
goto d
L:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9126157,540,9300661)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(f))=c
Fn17930(m,34,119,8607791,f)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto c
G:F=Fn17054(m,22)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(b)+4)=F
if F!=0{goto M
}
aF=0
N:Fn17052(m,aF)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+4)=0
Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9126157,581,9300661)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aG=0
Fn17930(m,34,524301,aG,aG)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto c
F:aA=59
aB=Fn37989(m,c,aA)
a=m.M
bp=int32(*_u8(a,uint32(aB)))
if bp==aA{goto O
}
w=0
P:if w==0{goto m
}
D=Fn17099(m,24348884)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+4)=D
if D==0{goto m
}
br= *_i32(a,uint32(D)+4)
Fn17124(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aC=Fn17600(m,w+1,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+4)
*_i32(a,uint32(bu)+4)=aC
if aC==0{goto n
}
E=Fn18841(m,c,w-c,9126157,653)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if E==0{goto n
}
bw=Fn19059(m,E,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+4)
*_i32(a,uint32(by))=bw
Fn18829(m,E,9126157,657)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+4)
bB= *_i32(a,uint32(bA))
if bB!=0{goto e
}
n:bC= *_i32(a,uint32(b)+4)
Fn17094(m,bC,24348884)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+4)=0
m:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9126157,568,9300661)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aD=0
Fn17930(m,34,147,aD,aD)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto c
H:u=Fn17099(m,24362904)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if u==0{G=0
goto f
}
v=Fn19531(m,l1,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if v==0{goto Q
}
bm=Fn19802(m,u,v)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{G=v
goto f
}
*_i32(a,uint32(b)+4)=u
Fn19532(m,l1,v)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto e
I:if l3!=0{goto R
}
B=0
a8=m.G0
r=a8-16
m.G0=r
az=Fn19798(m,r,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if az==0{t=B
goto g
}
s=Fn17054(m,4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if s==0{t=B
goto g
}
bb=Fn17049(m,s,r,az)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto S
}
Fn17052(m,s)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
t=B
g:m.G0=r+16
C=t
T: *_i32(a,uint32(b)+4)=C
if C!=0{goto e
}
Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9126157,553,9300661)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(f)+16)=c
Fn17930(m,34,118,8607791,f+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto c
J:av=Fn19059(m,c,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if av==0{goto L
}
*_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=e
i=b
goto d
R:k=0
aV=m.G0
g=aV-32
m.G0=g
aw=47
ax=Fn37989(m,c,aw)
a=m.M
aW=int32(*_u8(a,uint32(ax)))
if aW==aw{goto U
}
z=k
V:if z==0{q=k
goto h
}
h=Fn18840(m,c,9127126,1153)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if h==0{q=k
goto h
}
ay=h+(z-c)
aY=0
*_u8(a,uint32(ay))=uint8(aY)
l=Fn19798(m,g,h)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if l==0{o=k
p=h
goto i
}
a0=Fn19798(m,l+g,ay+1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn18829(m,h,9127126,1166)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
A=0
if l!=a0{goto W
}
n=Fn17054(m,4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if n==0{goto X
}
a4=Fn17049(m,n,g,l<<1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{q=n
goto h
}
o=n
p=A
i:Fn18829(m,p,9127126,1181)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17052(m,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
q=0
h:m.G0=g+32
C=q
goto T
U:z=ax
goto V
W:o=0
p=A
goto i
X:o=0
p=A
goto i
S:t=s
goto g
Q:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9126157,678,8933806)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(f)+32)=c
Fn17930(m,34,150,8607626,f+32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
G=0
goto f
O:w=aB
goto P
M:bL=Fn37997(m,c)
a=m.M
bM=Fn17049(m,F,c,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{goto e
}
bO= *_i32(a,uint32(b)+4)
aF=bO
goto N
K:Fn19549(m,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto l
goto l
}
func Fn20551(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,al,am,an,J,X,Y,d,n,b,o,p,q,r,u,s int32
var t,v,w,x,y,z,A,ao,ap,Z,aa,ab,aq,K,ar,as int32
var at,ac,ad,ae,au,L,av,aw,I,ax,ay,az,B,C,D,E int32
var F,f,G,H,g,h,i,j,k,l,af,ag,aA,aB,aC,aD int32
var aE,N,aF,aG,aH,aI,aJ,aK,O,aL,ah,aM,aN,aO,P,aP int32
var aQ,aR,aS,aT,Q,aU,ai,aV,aW,aX,R,aY,aZ,a0,a1,a2 int32
var S,a3,a4,a5,a6,a7,a8,T,a9,ba,bb,bc,bd,be,U,bf int32
var aj,bg,ak,bh,bi,V,bj,bk,bl,bm,W,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,c int32
e=0
al=m.G0
am=m.G4
if al-am<65536{goto n
}
an=m.G0
J=an-16
m.G0=J
if l0==0{c=e
goto b
}
X=1
if l1==0{c=X
goto b
}
Y= *_i32(a,uint32(l1))
if Y==0{c=X
goto b
}
d=l1
n=0
b=Y
o=e
p=e
q=e
r=e
u=e
s=e
t=e
v=e
w=e
x=e
y=e
z=e
A=e
o:ao=int32(*_u8(a,uint32(b)))
switch ao-105{case 0:goto p
default:B=n
C=o
D=p
E=q
F=r
f=u
G=s
H=t
g=v
h=w
i=x
j=y
k=z
l=A
case 2:goto q
case 11:goto r
case 12:goto s
}
c:af=d+20
ag= *_i32(a,uint32(af))
if ag!=0{d=af
n=B
b=ag
o=C
p=D
q=E
r=F
u=f
s=G
t=H
v=g
w=h
x=i
y=j
z=k
A=l
goto o
}
if i==0{goto f
}
aA= *_i32(a,uint32(l0)+4)
aB=Fn18902(m,i,15-aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto f
}
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9126856,163,8568851)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
N=0
Fn17930(m,57,104,N,N)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=N
b:m.G0=J+16
return c
n:base.Wasm_trap_unreachable()
for{}
d:B=n
C=o
D=p
E=q
F=r
f=u
G=s
H=t
g=v
h=w
i=x
j=y
k=z
l=A
goto c
e:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9110844,I,8674550)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(J))=b
Fn17930(m,57,252,9040380,J)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=0
goto b
s:aw=Fn37990(m,8438283,b+1)
a=m.M
if aw!=0{goto d
}
if n==0{B=d
C=o
D=p
E=q
F=r
f=u
G=s
H=t
g=v
h=d
i=x
j=y
k=z
l=A
goto c
}
I=247
goto e
r:as=int32(*_u8(a,uint32(b)+1))
switch as-97{case 0:goto t
default:B=n
C=o
D=p
E=q
F=r
f=u
G=s
H=t
g=v
h=w
i=x
j=y
k=z
l=A
goto c
case 11:goto u
}
q:ar=Fn37990(m,8762351,b+1)
a=m.M
if ar!=0{goto d
}
if q==0{B=n
C=o
D=p
E=d
F=r
f=u
G=s
H=t
g=v
h=w
i=x
j=d
k=z
l=A
goto c
}
I=191
goto e
p:ap=int32(*_u8(a,uint32(b)+1))
if ap!=118{goto d
}
Z=int32(*_u8(a,uint32(b)+2))
if Z!=0{goto v
}
if r==0{B=n
C=o
D=p
E=q
F=d
f=u
G=s
H=t
g=d
h=w
i=x
j=y
k=z
l=A
goto c
}
I=179
goto e
v:if Z!=108{goto d
}
aa=int32(*_u8(a,uint32(b)+3))
if aa!=101{goto w
}
ab=int32(*_u8(a,uint32(b)+4))
if ab!=110{goto x
}
aq=int32(*_u8(a,uint32(b)+5))
K=aq
g:if K!=0{goto d
}
if t==0{B=n
C=o
D=p
E=q
F=r
f=u
G=s
H=d
g=v
h=w
i=d
j=y
k=z
l=A
goto c
}
I=170
goto e
w:K=101-aa
goto g
x:K=110-ab
goto g
u:av=Fn37990(m,9077079,b+2)
a=m.M
if av!=0{goto d
}
if o==0{B=n
C=d
D=p
E=q
F=r
f=u
G=s
H=t
g=v
h=w
i=x
j=y
k=z
l=d
goto c
}
I=235
goto e
t:at=int32(*_u8(a,uint32(b)+2))
if at!=103{goto d
}
ac=int32(*_u8(a,uint32(b)+3))
if ac!=0{goto y
}
if p==0{B=n
C=o
D=d
E=q
F=r
f=d
G=s
H=t
g=v
h=w
i=x
j=y
k=z
l=A
goto c
}
I=223
goto e
y:if ac!=108{goto d
}
ad=int32(*_u8(a,uint32(b)+4))
if ad!=101{goto z
}
ae=int32(*_u8(a,uint32(b)+5))
if ae!=110{goto A
}
au=int32(*_u8(a,uint32(b)+6))
L=au
h:if L!=0{goto d
}
if s==0{B=n
C=o
D=p
E=q
F=r
f=u
G=d
H=t
g=v
h=w
i=x
j=y
k=d
l=A
goto c
}
I=214
goto e
z:L=101-ad
goto h
A:L=110-ae
goto h
a:return 0
f:if k==0{goto i
}
aG= *_i32(a,uint32(l0)+8)
aH=Fn18902(m,k,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto i
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9126856,168,8568851)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
O=0
Fn17930(m,57,104,O,O)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=O
goto b
i:if g==0{goto j
}
ah= *_i32(a,uint32(g)+12)
aM= *_i32(a,uint32(l0)+4)
if uint32(ah)<uint32(15-aM){goto B
}
aQ=Fn18932(m,g,l0+24,ah)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto j
}
Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9126856,178,8568851)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Q=0
Fn17930(m,57,104,Q,Q)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c=Q
goto b
j:if h==0{goto k
}
ai= *_i32(a,uint32(h)+12)
aV= *_i32(a,uint32(l0)+4)
if uint32(ai)<uint32(15-aV){goto C
}
aZ=Fn18932(m,h,l0+24,ai)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto k
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9126856,189,8568851)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
S=0
Fn17930(m,57,104,S,S)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=S
goto b
B:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9126856,174,8568851)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
P=0
Fn17930(m,57,109,P,P)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=P
goto b
k:if j==0{goto l
}
a4= *_i32(a,uint32(l0)+12)
a5=Fn18902(m,j,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto l
}
Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9126856,195,8568851)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
T=0
Fn17930(m,57,104,T,T)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=T
goto b
C:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9126856,185,8568851)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
R=0
Fn17930(m,57,109,R,R)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c=R
goto b
l:if l==0{goto m
}
ba= *_i32(a,uint32(l0)+20)
bb=Fn18902(m,l,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto m
}
Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9126856,200,8568851)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
U=0
Fn17930(m,57,104,U,U)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=U
goto b
m:aj=1
if f==0{c=aj
goto b
}
bg=int32(*_u8(a,uint32(l0)))
ak=9
if bg&ak!=ak{goto D
}
bk= *_i32(a,uint32(f)+4)
if bk!=5{goto E
}
bo= *_i32(a,uint32(f)+8)
bp= *_i32(a,uint32(f)+12)
bq= *_i32(a,uint32(l0)+108)
br= *_i32(a,uint32(bq)+20)
bs=m.T0[br].(func(*base.Module,int32,int32,int32)int32)(m,l0,bo,bp)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto F
}
bu=int32(*_u8(a,uint32(l0)))
bv=bu&227
*_u8(a,uint32(l0))=uint8(bv)
c=aj
goto b
D:Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9126856,206,8568851)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
V=0
Fn17930(m,57,119,V,V)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=V
goto b
E:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9126856,210,8568851)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
W=0
Fn17930(m,57,104,W,W)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=W
goto b
F:c=0
goto b
}
func Fn21674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,al,e,am,an,ao,ap,aq,ar,J,as,at,au,av,aw,ax int32
var ay,az,K,aA,aB,aC,aD,L,aE,t,aF,aG,u,aH,v,w int32
var aI,aJ,x,aK,y,aL,aM,aN,z,aO,aP,aQ,A,N,O,P int32
var Q,R,S,T,U,V,aR,b,W,B,X,aS,aT,Y,aU,Z int32
var aV,aW,f,aX,aY,aZ,a0,k,C,aa,ab,ac,D,a1,a2,a3 int32
var a4,E,ad,r,a5,a6,a7,h,i,a8,a9,ae,ba,bb,F,bc int32
var bd,af,ag,ah,ai,be,n,bf,bg,G,bh,o,bi,j,bj,p int32
var bk,bl,bm,bn,bo,s,l,q,bp,bq,br,bs,H,bt,bu,aj int32
var bv,bw,ak,bx,by,d,bz,bA,bB,I,bC,g int32
c=0
al=m.G0
e=al-16
m.G0=e
*_i32(a,uint32(e)+8)=c
*_i32(a,uint32(e)+4)=c
am=Fn21675(m,l0,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{g=c
goto c
}
ao= *_i32(a,uint32(l0)+72)
if ao==0{goto f
}
ap= *_i32(a,uint32(l0)+36)
if ap==0{goto f
}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9131015,484,8877717)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
J=0
Fn17930(m,57,198,J,J)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g=c
c:m.G0=e+16
return g
a:return 0
f:at= *_i32(a,uint32(l0)+20)
if at==0{goto g
}
au= *_i32(a,uint32(l0)+28)
if au!=0{goto e
}
av= *_i32(a,uint32(l0)+32)
if av!=0{goto e
}
aw= *_i32(a,uint32(l0)+36)
if aw!=0{goto e
}
ax= *_i32(a,uint32(l0)+40)
if ax==0{goto g
}
e:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9131015,496,8877717)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
K=0
Fn17930(m,57,115,K,K)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=c
goto c
g:aB= *_i32(a,uint32(l0)+12)
if aB==0{goto m
}
t= *_i32(a,uint32(l0+4))
if t==0{goto n
}
v= *_i32(a,uint32(l0)+64)
if v!=0{goto o
}
p:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9131015,509,8877717)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
x=0
Fn17930(m,57,144,x,x)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=x
goto c
m:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9131015,500,8877717)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
L=0
Fn17930(m,57,132,L,L)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
g=c
goto c
n:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9131015,505,8877717)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
u=0
Fn17930(m,57,129,u,u)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g=u
goto c
q:y= *_i32(a,uint32(l0)+28)
if y==0{goto h
}
aL= *_i32(a,uint32(l0)+44)
if uint32(aL)<1073741824{goto h
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9131015,517,8877717)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
z=0
Fn17930(m,57,200,z,z)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g=z
goto c
o:w= *_i32(a,uint32(l0)+68)
if w!=0{goto q
}
goto p
h:aP= *_i32(a,uint32(l0)+72)
if aP!=0{goto r
}
A=0
s:N= *_i32(a,uint32(l0)+20)
O= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+44)
Q= *_i32(a,uint32(l0)+32)
R= *_i32(a,uint32(l0)+48)
S= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(l0)+52)
U= *_i32(a,uint32(l0)+40)
V= *_i32(a,uint32(l0)+56)
aR=m.G0
b=aR-48
m.G0=b
W=0
*_i32(a,uint32(b)+44)=W
*_i32(a,uint32(b)+40)=W
if uint32(A)<=16777215{goto t
}
ae=c
u:m.G0=b+48
if ae==0{goto v
}
bd= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(e)+8)
ah= *_i32(a,uint32(e)+4)
ai= *_i32(a,uint32(e)+12)
be=m.G0
n=be+ -64
m.G0=n
if 1073741824<uint32(af){goto i
}
if 1073741824<uint32(ah){goto i
}
if 3221225471<uint32(l2-1073741825){goto w
}
i:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9131015,288,8780138)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
G=0
Fn17930(m,57,142,G,G)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
I=G
j:m.G0=n- -64
Fn18829(m,ag,9131015,534)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
g=I
goto c
r:aQ= *_i32(a,uint32(l0)+60)
A=aQ
goto s
t:B=0
X=A<<3
aS=Fn21679(m,b+12,B,B,v,w,N,O,y,P,Q,R,S,T,U,V,X,B)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto x
}
Y=b+40
if Y==0{goto y
}
aU= *_i32(a,uint32(b+12)+12)
*_i32(a,uint32(Y))=aU
Z=1
z:if Z==0{goto k
}
Fn18876(m,b+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+40)
f=Fn18827(m,aW,9131015,234)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if f==0{goto k
}
aY= *_i32(a,uint32(b)+40)
aZ=Fn21679(m,b+12,f,aY,v,w,N,O,y,P,Q,R,S,T,U,V,X,b+44)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{h=f
i=c
goto d
}
k=b+12
C=0
aa= *_i32(a,uint32(k)+4)
if aa==C{goto A
}
D=aa
B:a1=int32(*_u8(a,uint32(k)+24))
if a1&1!=0{goto C
}
a4= *_i32(a,uint32(k)+8)
E=D+a4
l:ad=E
D:if ad!=f{h=f
i=c
goto d
}
r= *_i32(a,uint32(b)+44)
if r==0{h=f
i=c
goto d
}
a5=int32(*_u8(a,uint32(r)))
if a5!=4{h=f
i=c
goto d
}
a6=int32(*_u8(a,uint32(r)+1))
if a6!=4{h=f
i=c
goto d
}
*_i32(a,uint32(e+12))=r+2
a7= *_i32(a,uint32(b)+40)
*_i32(a,uint32(e+4))=a7
*_i32(a,uint32(e+8))=f
h=0
i=1
d:Fn18829(m,h,9131015,267)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn18876(m,b+12)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ae=i
goto u
x:h=0
i=c
goto d
k:h=0
i=c
goto d
y:Z=0
goto z
A:ab= *_i32(a,uint32(k))
if ab==0{E=C
goto l
}
ac= *_i32(a,uint32(ab)+4)
if ac==0{E=C
goto l
}
D=ac
goto B
C:a2= *_i32(a,uint32(k)+16)
a3= *_i32(a,uint32(k)+8)
ad=D+a2-a3
goto D
v:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9131015,529,8877717)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
F=0
Fn17930(m,57,141,F,F)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=F
goto c
w:o=Fn18082(m,t)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if o<=0{goto E
}
j=Fn17984(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
p=Fn17984(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if j==0{goto F
}
if p==0{goto G
}
bl=Fn17990(m,p,t)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto H
}
*_i32(a,uint32(ai))=16777216
bn=Fn17999(m,j,p)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto I
}
s=l1
l=l2
q=2
J:bp=Fn17992(m,j,bd,af)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto K
}
br=Fn17992(m,j,ag,ah)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{goto L
}
if uint32(o)<=uint32(l){goto M
}
aj=0
bv=Fn17994(m,j,n,aj)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{d=aj
goto b
}
if l!=0{goto N
}
O:d=1
b:Fn17985(m,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17985(m,p)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn18832(m,n,64)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
I=d
goto j
E:I=0
goto j
F:d=0
goto b
G:d=0
goto b
H:d=0
goto b
I:d=0
goto b
P:d=H
goto b
K:d=0
goto b
L:d=0
goto b
Q:ak=8
*_i32(a,uint32(ai))=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(q,ak)
bx=Fn17999(m,j,p)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{s=s+o
l=l-o
q=q+1
goto J
}
goto P
M:H=0
bt=Fn17994(m,j,s,H)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{d=H
goto b
}
if l!=o{goto Q
}
d=1
goto b
N:base.MemoryCopy(m,s,n,l)
goto O
}
func Fn21745(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b6,b7,b8,u,at,au,b9,ca,cb,cc,cd,ce,av,cf,v int32
var cg,ch,c,ci,h,aw,cj,ck,cl,cm,cn,co,ax,ay,az,aA int32
var cp,g,cq,cr,e,aB,w,cs,aC,ct,cu,cv,cw,aD,cx,cy int32
var cz,aE,cA,cB,b,cC,cD,x,cE,p,cF,cG,aF,cH,cI,aG int32
var cJ,cK,cL,aH,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,X,aI,aJ,c7,aK,c8,aL int32
var c9,aM,da,aN,db,aO,dc,aP,dd,aQ,de,aR,df,aS,dg,aT int32
var dh,aU,di,aV,dj,aW,dk,aX,dl,aY,dm,aZ,dn,a0,do,dp int32
var a1,a2,Y,a3,dq,y,Z,dr,a4,ds,dt,du,aa,dv,a5,a6 int32
var dw,a7,ab,dx,z,a8,A,ac,ad,a9,ba,dy,dz,ae,af,ag int32
var bb,dA,dB,ah,dC,dD,bc,bd,dE,B,be,dF,C,bf,bg,dG int32
var dH,dI,dJ,ai,dK,bh,bi,aj,dL,bj,d,k,dM,dN,dO,dP int32
var bk,dQ,dR,dS,bl,dT,q,D,j,bm,f,dU,dV,dW,bn,dX int32
var dY,dZ,d0,d1,d2,d3,d4,d5,ak,al,d6,am,an,d7,l int32
var bo,n,ao,bp,r,bq,s,br,bs,E,bt,bu,F,bv,bw,G int64
var bx,by,H,bz,bA,I,bB,bC,J,bD,bE,K,bF,bG,L,bH int64
var bI,N,bJ,bK,O,bL,bM,P,bN,bO,Q,bP,bQ,R,bR,bS int64
var S,bT,bU,ap,bV,i,aq,t,bW,bX,bY,T,ar,bZ,b0,b1 int64
var U,b2,V,b3,b4,W,b5,as,d8 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm
_,_,_,_=dn,do,dp,dN
o=0
b6=m.G0
b7=m.G4
if b6-b7<65536{goto t
}
b8=m.G0
u=b8-16
m.G0=u
if l0==0{l=o
goto d
}
at= *_i32(a,uint32(l0)+12)
if at==0{goto u
}
*_i32(a,uint32(l0)+36)=3
cg= *_i32(a,uint32(l0)+4)
if cg==0{aj=at
goto j
}
k:ch= *_i32(a,uint32(l0))
c=Fn18146(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if c==0{l=o
goto d
}
h=c+8
aw= *_i32(a,uint32(l0)+4)
if aw!=0{goto v
}
w:cl= *_i32(a,uint32(l0)+24)
cm= *_i32(a,uint32(l0)+28)
cn=Fn18672(m,h,cl,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{goto l
}
ax= *_i32(a,uint32(l0)+32)
if ax!= -1{goto x
}
az= *_i32(a,uint32(l0)+48)
if az==0{goto e
}
*_i32(a,uint32(h)+36)=az
e:aA= *_i32(a,uint32(l0)+56)
if aA!=0{goto y
}
z: *_i32(a,uint32(l0)+68)=l2
*_i32(a,uint32(l0)+64)=l1
g=Fn17344(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if g!=0{goto A
}
B:cr=int32(*_u8(a,uint32(l0)+8))
if cr&4!=0{goto C
}
bi=1
D:D=g
j=h
bm=bi
f=c
E:dU=int32(*_u8(a,uint32(l0)+8))
if dU&3!=0{goto F
}
G:d3= *_i32(a,uint32(f)+76)
*_i32(a,uint32(f)+76)=d3& -61441
d4= *_i32(a,uint32(l0)+72)
d5= *_i32(a,uint32(f)+76)
*_i32(a,uint32(f)+76)=d5|d4
am=D
an=f
m:Fn17345(m,am)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
l=an
d:m.G0=u+16
return l
t:base.Wasm_trap_unreachable()
for{}
f:Fn18147(m,al)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
am=ak
an=0
goto m
j:dL= *_i32(a,uint32(l0))
switch aj-1126{case 0:bj=24243360
goto n
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85:goto L
case 86:goto M
case 87:goto N
case 88:goto O
case 89:goto P
case 90:goto Q
case 91:goto R
default:}
switch aj-1{case 0:goto S
case 1:goto T
case 2:goto U
default:}
L:d=0
c:if d!=0{goto V
}
Fn17928(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn17929(m,9123149,47,8430553)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
bl=0
Fn17930(m,5,114,bl,bl)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
q=0
o:if q==0{l=o
goto d
}
D=0
j=q+8
bm=1
f=q
goto E
u:au= *_i32(a,uint32(l0)+36)
if 4<=uint32(au){goto W
}
if au!=3{goto k
}
cd= *_i32(a,uint32(l0)+4)
if cd!=0{goto k
}
ce= *_i32(a,uint32(l0)+16)
av=base.I32_rotl(ce,int32(22))-2
if uint32(av)<=6{goto X
}
v=0
Y: *_i32(a,uint32(l0)+12)=v
if v==0{l=o
goto d
}
aj=v
goto j
W:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9121857,772,8765006)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(u))=cb
Fn17930(m,57,786691,9100148,u)
a=m.M
cc=m.ExcPending
if cc==0{l=o
goto d
}
a:return 0
X:cf=int32(*_u16(a,uint32(av<<1)+uint32(_consts[97])))
v=cf
goto Y
l:ak=0
al=c
goto f
v:cj=Fn18677(m,h,aw)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{goto l
}
goto w
x: *_i32(a,uint32(h)+32)=ax
ay= *_i32(a,uint32(l0)+44)
if ay== -1{goto e
}
*_i32(a,uint32(h)+24)=ay
goto e
y:cp= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(h)+48)=cp
*_i32(a,uint32(h)+44)=aA
goto z
A: *_i32(a,uint32(g)+8)=14560
*_i32(a,uint32(g)+4)=l0
*_i32(a,uint32(g))=2
goto B
C:e= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(l0)+36)
if aB==0{goto Z
}
be= *_i32(a,uint32(l0)+20)
dF=m.G0
C=dF-16
m.G0=C
bf=c+8
bg= *_i32(a,uint32(c)+96)
if aB==1{goto aa
}
dI=Fn18685(m,bg,bf,1,e,be,C+12,g)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
ai=dI
ab:if 0<ai{goto ac
}
ad:m.G0=C+16
bh=ai
ae:if bh<=0{goto af
}
bi=0
goto D
Z:w= *_i32(a,uint32(l0)+40)
cs= *_i32(a,uint32(c)+100)
aC= *_i32(a,uint32(cs)+32)
if aC!=0{goto ag
}
if 10001<=e{goto ah
}
if e<=511{goto ai
}
cB= *_i32(a,uint32(c)+96)
b=Fn17281(m,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if b==0{goto b
}
Fn17286(m,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
x=Fn17288(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
p=Fn17288(m,b)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if p==0{goto b
}
cG= *_i32(a,uint32(c)+8)
if cG==0{goto aj
}
ak:cI= *_i32(a,uint32(c)+16)
if cI==0{goto al
}
am:if w<=1{goto an
}
switch w-2{case 0:goto ao
default:case 3:goto ap
}
cV=Fn17316(m,x,12)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto b
}
cX=Fn17316(m,p,11)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto b
}
p:cZ= *_i32(a,uint32(c)+8)
c0=Fn18128(m,cZ,e,1,x,p,g,b)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0==0{goto b
}
c2=Fn18127(m,g,3,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2==0{goto b
}
c4= *_i32(a,uint32(c)+16)
c5=Fn17316(m,c4,w)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{goto b
}
X=base.I32_rotl(e-2048,int32(23))
if base.B2i32(uint32(X)<=26)&(int32(base.Ui32(int32(67115285))>>(uint(X)%32))&1)==0{goto aq
}
dq=int32(*_u16(a,uint32(X<<1)+uint32(_consts[98])))
y=dq
g:Z=1
dr= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+108)=dr+Z
a4=y&65535&65535<<(uint(Z)%32)+24
ds=base.I32_rem_u_s(a4,int32(25))
*_i32(a,uint32(c)+64)=a4-ds
a5=Z
ar:if b!=0{goto as
}
q:Fn17285(m,b)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
B=a5
h:bh=B
goto ae
ag:ct=m.T0[aC].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,e,w,g)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
B=ct
goto h
ah:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9126055,164,8567533)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aD=0
Fn17930(m,5,103,aD,aD)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
B=0
goto h
ai:Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn17929(m,9126055,169,8567533)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aE=0
Fn17930(m,5,126,aE,aE)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
B=0
goto h
b:Fn17928(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
Fn17929(m,9126055,231,8567533)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
aa=0
Fn17930(m,5,524291,aa,aa)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
a5=aa
goto ar
aj:aF=Fn17308(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(c)+8)=aF
if aF==0{goto b
}
goto ak
al:aG=Fn17308(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(c)+16)=aG
if aG==0{goto b
}
goto am
an:Fn17928(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn17929(m,9126055,189,8567533)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aH=0
Fn17930(m,5,101,aH,aH)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
ap:cR=Fn17316(m,x,60)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto b
}
cT=Fn17316(m,p,59)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT!=0{goto p
}
goto b
ao:cN=Fn17316(m,x,24)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto b
}
cP=Fn17316(m,p,23)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP==0{goto b
}
goto p
aq:if 687736<e{y=1200
goto g
}
if e<8{y=0
goto g
}
bo=base.I64_extend_i32_u(e)*181704
n=bo
aI=0
at:aJ=aI+262144
ao=int64(uint64(n)>>1)
if 1048575<uint64(n){n=ao
aI=aJ
goto at
}
c7=base.B2i32(741455<uint64(n))
if 741455<uint64(n){goto au
}
aK=0
av:if 741455<uint64(n){goto aw
}
bp=18
ax:r=int64(uint64(ao*ao)>>(uint(bp)%64))
c8=base.B2i32(370727<uint64(r))
if 370727<uint64(r){goto ay
}
aL=0
az:if 370727<uint64(r){goto aA
}
bq=18
aB:s=int64(uint64(r*r)>>(uint(bq)%64))
c9=base.B2i32(370727<uint64(s))
if 370727<uint64(s){goto aC
}
aM=0
aD:if 370727<uint64(s){goto aE
}
br=18
aF:bs=int64(uint64(s*s)>>(uint(br)%64))
E=bs*bs
da=base.B2i32(137438953471<uint64(E))
if 137438953471<uint64(E){goto aG
}
aN=0
aH:if 137438953471<uint64(E){goto aI
}
bt=18
aJ:bu=int64(uint64(E)>>(uint(bt)%64))
F=bu*bu
db=base.B2i32(137438953471<uint64(F))
if 137438953471<uint64(F){goto aK
}
aO=0
aL:if 137438953471<uint64(F){goto aM
}
bv=18
aN:bw=int64(uint64(F)>>(uint(bv)%64))
G=bw*bw
dc=base.B2i32(137438953471<uint64(G))
if 137438953471<uint64(G){goto aO
}
aP=0
aP:if 137438953471<uint64(G){goto aQ
}
bx=18
aR:by=int64(uint64(G)>>(uint(bx)%64))
H=by*by
dd=base.B2i32(137438953471<uint64(H))
if 137438953471<uint64(H){goto aS
}
aQ=0
aT:if 137438953471<uint64(H){goto aU
}
bz=18
aV:bA=int64(uint64(H)>>(uint(bz)%64))
I=bA*bA
de=base.B2i32(137438953471<uint64(I))
if 137438953471<uint64(I){goto aW
}
aR=0
aX:if 137438953471<uint64(I){goto aY
}
bB=18
aZ:bC=int64(uint64(I)>>(uint(bB)%64))
J=bC*bC
df=base.B2i32(137438953471<uint64(J))
if 137438953471<uint64(J){goto a0
}
aS=0
a1:if 137438953471<uint64(J){goto a2
}
bD=18
a3:bE=int64(uint64(J)>>(uint(bD)%64))
K=bE*bE
dg=base.B2i32(137438953471<uint64(K))
if 137438953471<uint64(K){goto a4
}
aT=0
a5:if 137438953471<uint64(K){goto a6
}
bF=18
a7:bG=int64(uint64(K)>>(uint(bF)%64))
L=bG*bG
dh=base.B2i32(137438953471<uint64(L))
if 137438953471<uint64(L){goto a8
}
aU=0
a9:if 137438953471<uint64(L){goto ba
}
bH=18
bb:bI=int64(uint64(L)>>(uint(bH)%64))
N=bI*bI
di=base.B2i32(137438953471<uint64(N))
if 137438953471<uint64(N){goto bc
}
aV=0
bd:if 137438953471<uint64(N){goto be
}
bJ=18
bf:bK=int64(uint64(N)>>(uint(bJ)%64))
O=bK*bK
dj=base.B2i32(137438953471<uint64(O))
if 137438953471<uint64(O){goto bg
}
aW=0
bh:if 137438953471<uint64(O){goto bi
}
bL=18
bj:bM=int64(uint64(O)>>(uint(bL)%64))
P=bM*bM
dk=base.B2i32(137438953471<uint64(P))
if 137438953471<uint64(P){goto bk
}
aX=0
bl:if 137438953471<uint64(P){goto bm
}
bN=18
bn:bO=int64(uint64(P)>>(uint(bN)%64))
Q=bO*bO
dl=base.B2i32(137438953471<uint64(Q))
if 137438953471<uint64(Q){goto bo
}
aY=0
bp:if 137438953471<uint64(Q){goto bq
}
bP=18
br:bQ=int64(uint64(Q)>>(uint(bP)%64))
R=bQ*bQ
dm=base.B2i32(137438953471<uint64(R))
if 137438953471<uint64(R){goto bs
}
aZ=0
bt:if 137438953471<uint64(R){goto bu
}
bR=18
bv:bS=int64(uint64(R)>>(uint(bR)%64))
S=bS*bS
dn=base.B2i32(137438953471<uint64(S))
if 137438953471<uint64(S){goto bw
}
a0=0
bx:if 137438953471<uint64(S){goto by
}
bT=18
bz:bU=int64(uint64(S)>>(uint(bT)%64))
ap=18
bV=base.I64_div_u_s(base.I64_extend_i32_u(aJ|(aK|aL|aM|aN|aO|aP)+aQ+aR+aS+aT+aU+aV+aW+aX+aY+aZ+a0+base.B2i32(137438953471<uint64(bU*bU)))<<(uint(ap)%64),int64(378193))
i=63
aq=0
t=int64(uint64(int64(uint64(bV*bo)>>(uint(ap)%64))*bV)>>(uint(ap)%64))
bA:bW=1
bX=aq<<(uint(bW)%64)
bY=bX|bW
T=aq*bY*6
do=base.B2i32(uint64(T)<uint64(int64(uint64(t)>>(uint(i)%64))))
if uint64(T)<uint64(int64(uint64(t)>>(uint(i)%64))){goto bB
}
ar=bX
bC:bZ=1
b0=ar<<(uint(bZ)%64)
b1=b0|bZ
U=ar*b1*6
b2= -1
V=i-3
b3=0
if uint64(T)<uint64(int64(uint64(t)>>(uint(i)%64))){goto bD
}
b4=b3
bE:W=b4+t
dp=base.B2i32(uint64(U)<uint64(int64(uint64(W)>>(uint(V)%64))))
if uint64(U)<uint64(int64(uint64(W)>>(uint(V)%64))){goto bF
}
b5=b3
bG:if uint64(U)<uint64(int64(uint64(W)>>(uint(V)%64))){goto bH
}
as=b0
bI:if 5<i{i=i-6
aq=as
t=b5+W
goto bA
}
d8=base.I64_div_u_s(int64(uint64(as*2064801792)>>18)-1229455,int64(181704))
a1=(base.I32_wrap_i64(d8)+4)&65528
if uint32(e)<15361{goto bJ
}
a2=1200
bK:if uint32(e)<7681{goto bL
}
Y=a2
bM:if uint32(a1)<uint32(Y){goto bN
}
a3=Y
bO:y=a3
goto g
au:aK=131072
goto av
aw:bp=19
goto ax
ay:aL=65536
goto az
aA:bq=19
goto aB
aC:aM=32768
goto aD
aE:br=19
goto aF
aG:aN=16384
goto aH
aI:bt=19
goto aJ
aK:aO=8192
goto aL
aM:bv=19
goto aN
aO:aP=4096
goto aP
aQ:bx=19
goto aR
aS:aQ=2048
goto aT
aU:bz=19
goto aV
aW:aR=1024
goto aX
aY:bB=19
goto aZ
a0:aS=512
goto a1
a2:bD=19
goto a3
a4:aT=256
goto a5
a6:bF=19
goto a7
a8:aU=128
goto a9
ba:bH=19
goto bb
bc:aV=64
goto bd
be:bJ=19
goto bf
bg:aW=32
goto bh
bi:bL=19
goto bj
bk:aX=16
goto bl
bm:bN=19
goto bn
bo:aY=8
goto bp
bq:bP=19
goto br
bs:aZ=4
goto bt
bu:bR=19
goto bv
bw:a0=2
goto bx
by:bT=19
goto bz
bB:ar=bY
goto bC
bD:b4=(T^b2)<<(uint(i)%64)
goto bE
bF:b5=(U^b2)<<(uint(V)%64)
goto bG
bH:as=b1
goto bI
bJ:a2=256
goto bK
bL:Y=192
goto bM
bN:a3=a1
goto bO
as:a6= *_i32(a,uint32(b)+36)
if a6!=0{goto bP
}
dw= *_i32(a,uint32(b)+24)
a7=dw-1
*_i32(a,uint32(b)+24)=a7
ab= *_i32(a,uint32(b)+32)
dx= *_i32(a,uint32(b)+20)
z= *_i32(a,uint32(dx+a7<<2))
if uint32(ab)<=uint32(z){goto r
}
a8= *_i32(a,uint32(b)+12)
A=ab-z
*_i32(a,uint32(b)+12)=a8-A
ac=1
ad=(a8-ac)&15
if A&ac==0{ae=A
af=ad
goto s
}
a9=1
ba=A-a9
if ad!=0{ae=ba
af=ad-a9
goto s
}
dy= *_i32(a,uint32(b)+4)
dz= *_i32(a,uint32(dy)+320)
*_i32(a,uint32(b)+4)=dz
ae=ba
af=15
s:if ab==z+ac{goto r
}
ag=af
bb=ae
bQ:if ag==0{goto bR
}
ah=ag-1
bS:if ah!=0{goto bT
}
dC= *_i32(a,uint32(b)+4)
dD= *_i32(a,uint32(dC)+320)
*_i32(a,uint32(b)+4)=dD
bc=15
bU:bd=bb-2
if bd!=0{ag=bc
bb=bd
goto bQ
}
r: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=z
goto q
bP: *_i32(a,uint32(b)+36)=a6-1
goto q
bR:dA= *_i32(a,uint32(b)+4)
dB= *_i32(a,uint32(dA)+320)
*_i32(a,uint32(b)+4)=dB
ah=15
goto bS
bT:bc=ah-1
goto bU
aa:dG=Fn18686(m,bg,bf,e,be,C+12,g)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
ai=dG
goto ab
ac:dK= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+108)=dK+1
goto ad
af:ak=g
al=c
goto f
n:d=bj
goto c
U:bj=24243724
goto n
T:d=24243696
goto c
S:d=24243668
goto c
R:d=24243640
goto c
Q:d=24243612
goto c
P:d=24243584
goto c
O:d=24243556
goto c
N:d=24243528
goto c
M:d=24243500
goto c
K:d=24243472
goto c
J:d=24243444
goto c
I:d=24243416
goto c
H:d=24243388
goto c
V:k=Fn18146(m,dL)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if k==0{q=0
goto o
}
dN=Fn18662(m,k+8,d)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if d==0{goto bV
}
dP= *_i32(a,uint32(d)+4)
bk=dP
bW: *_i32(a,uint32(k)+36)=bk
dQ= *_i32(a,uint32(k)+108)
*_i32(a,uint32(k)+108)=dQ+1
q=k
goto o
bV:bk=0
goto bW
i:if bm==0{am=D
an=f
goto m
}
ak=D
al=f
goto f
F:dV= *_i32(a,uint32(j))
if dV==0{goto i
}
dW= *_i32(a,uint32(j)+8)
if dW==0{goto i
}
bn= *_i32(a,uint32(l0)+52)
if 0<bn{goto bX
}
bY:dY= *_i32(a,uint32(l0)+36)
if dY==1{goto bZ
}
d0= *_i32(a,uint32(j)+40)
*_i32(a,uint32(j)+40)=d0& -5
b0:d1=Fn18138(m,f)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if d1<=0{goto i
}
goto G
bX: *_i32(a,uint32(f)+64)=bn
dX= *_i32(a,uint32(f)+108)
*_i32(a,uint32(f)+108)=dX+1
goto bY
bZ:dZ= *_i32(a,uint32(j)+40)
*_i32(a,uint32(j)+40)=dZ|4
goto b0
}
func Fn21750(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,ar,N,S,T,K,L,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,as,at,au,U,av,aw,ax,ay int32
var az,V,aA,aB,aC,W,aD,X,aE,Y,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,Z,aR,aa,b,c,d,e,f,g,z int32
var A,B,C,D,E,F,G,H,I,J,ab,ac,ad,aS,ae,aT int32
var aU,af,aV,ag,ah,ai,aj,aW,aX,ak,aY,aZ,al,a0,a1,am int32
var a2,a3,a4,an,a5,ao,a6,ap,a7,a8,R,aq,a9,ba,bb,bc int32
var bd,be,P,bf,bg,bh,Q int32
O=0
ar=m.G0
N=ar-96
m.G0=N
if l0==O{goto i
}
S=0
base.MemoryFill(m,N+8,S,int32(88))
if l1==S{R=O
goto e
}
T= *_i32(a,uint32(l1))
if T==0{R=O
goto e
}
K=l1
L=T
h=O
i=O
j=O
k=O
l=O
n=O
o=O
p=O
q=O
r=O
s=O
t=O
u=O
v=O
w=O
x=O
y=O
j:as=int32(*_u8(a,uint32(L)))
switch as-98{case 0:goto k
default:b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
case 3:goto l
case 5:goto m
case 6:goto n
case 8:goto o
case 11:goto p
case 14:goto q
case 15:goto r
case 17:goto s
}
a:ab=K+20
ac= *_i32(a,uint32(ab))
if ac!=0{K=ab
L=ac
h=b
i=c
j=d
k=e
l=f
n=g
o=z
p=A
q=B
r=C
s=D
t=E
u=F
v=G
w=H
x=I
y=J
goto j
}
if c==0{goto f
}
ad= *_i32(a,uint32(l0)+8)
if ad==0{goto t
}
aS=Fn17304(m,ad)
a=m.M
ae=aS
u:aT=Fn18897(m,c,ae)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
if aT!=0{goto f
}
Q=0
d:m.G0=N+96
return Q
i:Q=0
goto d
b:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto c
}
Fn17929(m,9109830,P,8676143)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
*_i32(a,uint32(N))=L
Fn17930(m,57,252,9040380,N)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
Q=0
goto d
e:aq=0
a9=Fn18182(m,l0,aq,R,N+8)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
if a9==0{Q=aq
goto d
}
bb= *_i32(a,uint32(N)+88)
bc= *_i32(a,uint32(N)+80)
bd=Fn18183(m,l0,0,bb,bc,1)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
Q=base.B2i32(bd!=0)
goto d
s:aG=int32(*_u8(a,uint32(L)+1))
if aG!=101{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aH=int32(*_u8(a,uint32(L)+2))
switch aH-99{case 0:goto v
default:b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
case 2:goto w
}
r:aF=int32(*_u8(a,uint32(L)+1))
if aF!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if x!=0{goto x
}
*_i32(a,uint32(N)+12)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=K
J=y
goto a
q:V=int32(*_u8(a,uint32(L)+1))
switch V-99{case 0:goto y
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,16,17:b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
case 15:goto z
case 18:goto A
default:}
if V!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if t==0{goto B
}
P=224
goto b
p:az=Fn37990(m,8870586,L+1)
a=m.M
if az!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if j!=0{goto C
}
*_i32(a,uint32(N)+72)=K
b=h
c=i
d=K
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
o:ay=int32(*_u8(a,uint32(L)+1))
if ay!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if s!=0{goto D
}
*_i32(a,uint32(N)+20)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=K
E=t
F=u
G=v
H=w
I=x
J=y
goto a
n:ax=Fn37990(m,8428798,L+1)
a=m.M
if ax!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if r!=0{goto E
}
*_i32(a,uint32(N)+32)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=K
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
m:U=int32(*_u8(a,uint32(L)+1))
switch U-105{case 0:goto F
case 1,2,3,4,5,6,7,8:b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
case 9:goto G
default:}
if U!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if o==0{goto H
}
P=120
goto b
l:au=Fn37990(m,8414208,L+1)
a=m.M
if au!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if h!=0{goto I
}
*_i32(a,uint32(N)+92)=K
b=K
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
k:at=Fn37990(m,8541645,L+1)
a=m.M
if at!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if i==0{*_i32(a,uint32(N)+64)=K
b=h
c=K
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
P=74
goto b
I:P=85
goto b
H: *_i32(a,uint32(N)+16)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=K
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
G:aw=Fn37990(m,8687891,L+2)
a=m.M
if aw!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if q!=0{goto J
}
*_i32(a,uint32(N)+40)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=K
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
F:av=Fn37990(m,8429099,L+2)
a=m.M
if av!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if p==0{*_i32(a,uint32(N)+24)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=K
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
P=100
goto b
J:P=111
goto b
E:P=131
goto b
D:P=144
goto b
C:P=155
goto b
B: *_i32(a,uint32(N)+8)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=K
F=u
G=v
H=w
I=x
J=y
goto a
A:X=int32(*_u8(a,uint32(L)+2))
if X!=98{goto K
}
aE=int32(*_u8(a,uint32(L)+3))
Y=aE
L:if Y!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if w!=0{goto M
}
*_i32(a,uint32(N)+88)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=K
I=x
J=y
goto a
z:aB=int32(*_u8(a,uint32(L)+2))
if aB!=105{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aC=int32(*_u8(a,uint32(L)+3))
if aC!=118{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
W=int32(*_u8(a,uint32(L)+4))
if W!=0{goto N
}
if v!=0{goto O
}
*_i32(a,uint32(N)+80)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=K
H=w
I=x
J=y
goto a
y:aA=Fn37990(m,8657191,L+2)
a=m.M
if aA!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if u==0{*_i32(a,uint32(N)+28)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=K
G=v
H=w
I=x
J=y
goto a
}
P=170
goto b
N:if W!=95{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aD=Fn37990(m,8763467,L+5)
a=m.M
if aD!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if n==0{*_i32(a,uint32(N)+84)=K
b=h
c=i
d=j
e=k
f=l
g=K
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
P=193
goto b
O:P=202
goto b
K:Y=98-X
goto L
M:P=215
goto b
x:P=237
goto b
w:Z=int32(*_u8(a,uint32(L)+3))
if Z!=100{goto P
}
aR=int32(*_u8(a,uint32(L)+4))
aa=aR
Q:if aa!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if y!=0{goto R
}
*_i32(a,uint32(N)+36)=K
b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=K
goto a
v:aI=int32(*_u8(a,uint32(L)+3))
if aI!=117{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aJ=int32(*_u8(a,uint32(L)+4))
if aJ!=114{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aK=int32(*_u8(a,uint32(L)+5))
if aK!=105{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aL=int32(*_u8(a,uint32(L)+6))
if aL!=116{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aM=int32(*_u8(a,uint32(L)+7))
if aM!=121{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aN=int32(*_u8(a,uint32(L)+8))
if aN!=45{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aO=int32(*_u8(a,uint32(L)+9))
switch aO-98{case 0:goto S
case 1:default:b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
aQ=Fn37990(m,8404101,L+10)
a=m.M
if aQ!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if l!=0{goto T
}
*_i32(a,uint32(N)+76)=K
b=h
c=i
d=j
e=k
f=K
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
S:aP=Fn37990(m,8541645,L+10)
a=m.M
if aP!=0{b=h
c=i
d=j
e=k
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
if k==0{*_i32(a,uint32(N)+68)=K
b=h
c=i
d=j
e=K
f=l
g=n
z=o
A=p
B=q
C=r
D=s
E=t
F=u
G=v
H=w
I=x
J=y
goto a
}
P=284
goto b
T:P=295
goto b
P:aa=100-Z
goto Q
R:P=313
goto b
f:if e==0{goto g
}
af= *_i32(a,uint32(l0)+12)
if af!=0{goto U
}
ag= *_i32(a,uint32(l0)+64)
if ag!=0{goto V
}
ah= -1
W:ai=ah
X:aj= *_i32(a,uint32(l0)+8)
if aj==0{goto Y
}
aW=Fn17304(m,aj)
a=m.M
aX=Fn17334(m,aW,ai)
a=m.M
ak=aX
Z:aY=Fn18897(m,e,ak)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
if aY!=0{goto g
}
Q=0
goto d
t:ae= -1
goto u
c:return 0
g:if d==0{goto h
}
al= *_i32(a,uint32(l0)+8)
if al==0{goto aa
}
a0=Fn17304(m,al)
a=m.M
a1=base.I32_div_s(a0+7,int32(8))
am=a1
ab:a2=Fn18897(m,d,am)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
if a2!=0{goto h
}
Q=0
goto d
U:aV=Fn17304(m,af)
a=m.M
ai=aV
goto X
V:ah=ag
goto W
Y:ak= -1
goto Z
h:if b!=0{goto ac
}
ad:if f==0{R=g
goto e
}
ap=0
a7=Fn18897(m,f,ap)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
if a7==0{Q=ap
goto d
}
R=g
goto e
aa:am= -1
goto ab
ac:a4= *_i32(a,uint32(b)+4)
if a4!=5{goto ae
}
an=0
a5= *_i32(a,uint32(b)+12)
ao=Fn18141(m,l0,b+8,a5,an)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
*_i32(a,uint32(b)+16)=ao
if ao==0{Q=an
goto d
}
goto ad
ae:Q=0
goto d
}
func Fn23047(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,aM,s,aN,aO,d,e,aP,aQ,aR,aS,x,aT,K,L,N int32
var O,C,y,aU,aV,P,aW,D,Q,R,S,aX,T,U,f,V int32
var aY,aZ,W,a0,X,a1,a2,Y,E,a3,Z,t,a4,a5,aa,F int32
var ab,G,ac,H,ad,I,a6,a7,ae,af,u,ag,ah,ai,aj,ak int32
var al,b,am,z,A,an,ao,ap,aq,v,ar,as,at,au,av,aw int32
var c,ax,g,ay,az,a8,aA,a9,ba int32
var o,h,aB,k,i,aC,l,j,aD,w,n,aE,aF,aG,aH,p int64
var aI,q,aJ,r,aK,B,aL int64
_,_,_,_=aZ,a0,a2,a3
J=0
aM=m.G0
s=aM-16
m.G0=s
aN= *_i32(a,uint32(l1)+236)
*_i32(a,uint32(l0)+128)=aN
*_i32(a,uint32(l1)+236)=J
aO= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(s)+12)=aO
d= *_i32(a,uint32(l0))
e=int32(*_i16(a,uint32(l1)+216))
aP= *_i32(a,uint32(l1)+52)
aQ= *_i32(a,uint32(l0)+104)
aR= *_i32(a,uint32(l0)+108)
aS= *_i32(a,uint32(l1)+48)
x= *_i32(a,uint32(l1)+44)
Fn23060(m,l0,s+12)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=0
L=x+aS
N= -8
O=(aR*20+4)&N
C=L+base.B2i32(x==K)&base.B2i32(K<L)
y=O+aQ
o=base.I64_extend_i32_s((aP-O)&N)
aU=int32(*_u8(a,uint32(l1)+20))
if aU!=0{goto j
}
P=J
k:aW=int32(*_u16(a,uint32(l0)+152))
D=P|aW&-33
*_u16(a,uint32(l0)+152)=uint16(D)
Q=int32(*_u8(a,uint32(l1)+219))
if Q!=0{goto l
}
f=C
V=D
m:aY=V&65532
*_u16(a,uint32(l0)+152)=uint16(aY)
h=base.I64_extend_i32_u(f*40)
aB=o-h
aZ=base.B2i32(o<h)
if o<h{goto n
}
W=y+base.I32_wrap_i64(aB)
o: *_i32(a,uint32(l0)+88)=W
if o<h{goto p
}
k=aB
q:i=base.I64_extend_i32_u(e*40)
aC=k-i
a0=base.B2i32(k<i)
if k<i{goto r
}
X=y+base.I32_wrap_i64(aC)
s: *_i32(a,uint32(l0)+100)=X
if k<i{goto t
}
l=aC
u:a1= *_i32(a,uint32(s)+12)
j=(base.I64_extend_i32_u(a1<<2)+4)&8589934584
aD=l-j
a2=base.B2i32(l<j)
if l<j{goto v
}
Y=y+base.I32_wrap_i64(aD)
w: *_i32(a,uint32(l0)+92)=Y
if l<j{goto x
}
w=aD
y:E=x<<2
n=(base.I64_extend_i32_u(E)+4)&8589934584
a3=base.B2i32(w<n)
if w<n{goto z
}
Z=y+base.I32_wrap_i64(w-n)
A: *_i32(a,uint32(l0)+96)=Z
if k<i{goto B
}
aE=0
C:if o<h{goto D
}
aF=0
E:if l<j{goto F
}
aG=0
G:if w<n{goto H
}
aH=0
I:p=aE+aF+aG+aH
if p!=0{goto J
}
a6=int32(*_u8(a,uint32(d)+87))
if a6==0{goto b
}
K:a7=0
*_u16(a,uint32(l0)+16)=uint16(a7)
*_i64(a,uint32(l0)+20)=0
c:aA=0
*_i32(a,uint32(l0)+36)=aA
a9=1
*_u8(a,uint32(l0)+151)=uint8(a9)
aL=0
*_i64(a,uint32(l0)+40)=aL
ba=65282
*_u16(a,uint32(l0)+148)=uint16(ba)
*_i64(a,uint32(l0)+28)= -4294967295
*_i64(a,uint32(l0)+64)=aL
*_i32(a,uint32(l0)+48)=aA
m.G0=s+16
return
a:return
j:aV=int32(*_u16(a,uint32(l1)+27))
P=aV<<4&32
goto k
l:R=12
S=Q<<2&R
aX=S^R
*_u16(a,uint32(l0)+144)=uint16(aX)
T=10
if C<=T{goto L
}
U=C
M:f=U
V=D&-13|S
goto m
L:U=T
goto M
n:W=0
goto o
p:k=o
goto q
r:X=0
goto s
t:l=k
goto u
v:Y=0
goto w
x:w=l
goto y
z:Z=0
goto A
b: *_u16(a,uint32(l0)+16)=uint16(e)
*_i32(a,uint32(l0)+24)=x
if e<=0{goto d
}
ae= *_i32(a,uint32(l0)+100)
if e&3==0{goto N
}
af=e&3
u=ae
ag=af
O: *_i32(a,uint32(u+24))=0
*_i32(a,uint32(u+20))=d
ah=1
*_u16(a,uint32(u+16))=uint16(ah)
ai=u+40
aj=ag-ah
if aj!=0{u=ai
ag=aj
goto O
}
ak=ai
al=e-af
P:if uint32(e)<4{goto d
}
b=ak
am=al+4
Q:z=0
*_i32(a,uint32(b+144))=z
*_i32(a,uint32(b+140))=d
A=1
*_u16(a,uint32(b+136))=uint16(A)
*_i32(a,uint32(b+104))=z
*_i32(a,uint32(b+100))=d
*_u16(a,uint32(b+96))=uint16(A)
*_i32(a,uint32(b- -64))=z
*_i32(a,uint32(b+60))=d
*_u16(a,uint32(b+56))=uint16(A)
*_i32(a,uint32(b+24))=z
*_i32(a,uint32(b+20))=d
*_u16(a,uint32(b+16))=uint16(A)
an=4
ao=am-an
if an<ao{b=b+160
am=ao
goto Q
}
d: *_i32(a,uint32(l0)+20)=f
if f<=0{goto e
}
ap= *_i32(a,uint32(l0)+88)
aq=f&3
if aq==0{goto R
}
v=ap
ar=aq
S:as=0
*_i32(a,uint32(v+24))=as
*_i32(a,uint32(v+20))=d
*_u16(a,uint32(v+16))=uint16(as)
at=v+40
au=ar-1
if au!=0{v=at
ar=au
goto S
}
av=at
aw=f& -4
T:if uint32(f)<4{goto e
}
c=av
ax=aw+4
U:g=0
*_i32(a,uint32(c+144))=g
*_i32(a,uint32(c+140))=d
*_u16(a,uint32(c+136))=uint16(g)
*_i32(a,uint32(c+104))=g
*_i32(a,uint32(c+100))=d
*_u16(a,uint32(c+96))=uint16(g)
*_i32(a,uint32(c- -64))=g
*_i32(a,uint32(c+60))=d
*_u16(a,uint32(c+56))=uint16(g)
*_i32(a,uint32(c+24))=g
*_i32(a,uint32(c+20))=d
*_u16(a,uint32(c+16))=uint16(g)
ay=4
az=ax-ay
if ay<az{c=c+160
ax=az
goto U
}
e:if E==0{goto c
}
a8= *_i32(a,uint32(l0)+96)
base.MemoryFill(m,a8,int32(0),E)
goto c
B:aE=i
goto C
D:aF=h
goto E
F:aG=j
goto G
H:aH=n
goto I
J:t=Fn22872(m,d,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0)+204)=t
a5=int32(*_u8(a,uint32(d)+87))
if a5!=0{goto K
}
aa= *_i32(a,uint32(l0)+88)
if aa!=0{F=aa
q=p
goto f
}
if uint64(p)<uint64(h){F=0
q=p
goto f
}
aI=p-h
F=t+base.I32_wrap_i64(aI)
q=aI
f: *_i32(a,uint32(l0)+88)=F
ab= *_i32(a,uint32(l0)+100)
if ab!=0{G=ab
r=q
goto g
}
if uint64(q)<uint64(i){G=0
r=q
goto g
}
aJ=q-i
G=t+base.I32_wrap_i64(aJ)
r=aJ
g: *_i32(a,uint32(l0)+100)=G
ac= *_i32(a,uint32(l0)+92)
if ac!=0{H=ac
B=r
goto h
}
if r<j{H=0
B=r
goto h
}
aK=r-j
H=t+base.I32_wrap_i64(aK)
B=aK
h: *_i32(a,uint32(l0)+92)=H
ad= *_i32(a,uint32(l0)+96)
if ad!=0{I=ad
goto i
}
if B<n{I=0
goto i
}
I=t+base.I32_wrap_i64(B-n)
i: *_i32(a,uint32(l0)+96)=I
goto b
N:ak=ae
al=e
goto P
R:av=ap
aw=f
goto T
}
func Fn23082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,f,aI,aJ,aK,h,k,N,aL,aM,x,O,aN,P,aO,Q int32
var aP,R,aQ,aR,aS,aT,l,t,y,aU,S,aV,aW,i,n,u int32
var b,aX,aY,aZ,a0,j,T,a1,a2,z,U,p,A,a3,B,C int32
var D,E,V,a4,W,X,a5,a6,Y,a7,a8,Z,aa,a9,ba,bb int32
var bc,ab,bd,be,bf,bg,ac,bh,bi,bj,bk,bl,F,ad,ae,bm int32
var bn,bo,bp,bq,c,br,af,bs,bt,o,bu,bv,bw,bx,G,by int32
var ag,ah,bz,H,ai,aj,v,bA,ak,I,J,al,am,K,an,ao int32
var ap,aq,bB,ar,as,at,bC,au,bD,bE,q,bF,bG,bH,bI,bJ int32
var d,e,av,bK,bL,bM,bN,aw,bO,ax,bP,ay,az,r,bQ,aA int32
var bR,w int32
var L,s,bS,aB,aC,aD,aE,aF,bT,aG,aH int64
var bU float64
_,_,_,_=aQ,be,bi,bD
g=l2
f=0
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto n
}
aK=m.G0
h=aK-32
m.G0=h
*_i32(a,uint32(h)+28)=0
k=l1
o:N=int32(*_u8(a,uint32(k)))
switch N-173{case 0,8:goto p
default:x=N
case 3:goto q
}
r:O=x&255
if O!=174{goto s
}
l= *_i32(a,uint32(k)+12)
t=int32(*_u8(a,uint32(l)))
switch t-154{case 0,2:goto t
default:}
u:bp=Fn23082(m,l0,l,g,l3,h+28)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c= *_i32(a,uint32(h)+28)
if bp!=0{d=c
e=f
goto b
}
if c==0{d=c
e=f
goto b
}
Fn23288(m,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
af=int32(*_u16(a,uint32(c)+16))
if af&8!=0{goto v
}
aH= *_i64(a,uint32(c))
if aH==int64(-9223372036854775807-1){goto w
}
*_i64(a,uint32(c))=0-aH
i:Fn23247(m,c,base.I32_extend8_s(l3),g)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
d=c
e=f
b: *_i32(a,uint32(l4))=d
w=e
f:m.G0=h+32
return w
n:base.Wasm_trap_unreachable()
for{}
q:aM=int32(*_u8(a,uint32(k)+2))
x=aM
goto r
p:aL= *_i32(a,uint32(k)+12)
k=aL
goto o
j:bK=int32(*_u8(a,uint32(l0)+87))
if bK!=0{goto c
}
bL=int32(*_u8(a,uint32(l0)+88))
if bL!=0{goto c
}
bM=1
*_u8(a,uint32(l0)+87)=uint8(bM)
bN= *_i32(a,uint32(l0)+200)
if 0<bN{goto x
}
y:aw=0
*_u16(a,uint32(l0)+308)=uint16(aw)
bO= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=bO+1
ax= *_i32(a,uint32(l0)+268)
if ax==aw{goto c
}
Fn22913(m,ax,8402340,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ay= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(ay)+12)=7
az= *_i32(a,uint32(ay)+168)
if az==0{goto c
}
r=az
z: *_i32(a,uint32(r)+12)=7
bQ= *_i32(a,uint32(r)+40)
*_i32(a,uint32(r)+40)=bQ+1
aA= *_i32(a,uint32(r)+168)
if aA!=0{r=aA
goto z
}
c:Fn22976(m,av)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
w=7
goto f
g:av=0
goto j
A:q=Fn22928(m,l0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if q==0{goto B
}
bG=4
*_u16(a,uint32(q)+16)=uint16(bG)
bH= *_i32(a,uint32(i)+8)
bI=int32(*_u8(a,uint32(bH)+4))
*_i64(a,uint32(q))=base.I64_extend_i32_u(base.B2i32(bI==0))
Fn23247(m,q,base.I32_extend8_s(l3),g)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d=q
e=f
goto b
C:G=Fn22928(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if G==0{goto g
}
ag= *_i32(a,uint32(i)+8)
ah=2
bz=Fn37997(m,ag+ah)
a=m.M
H=bz&1073741823
ai=1
aj=base.I32_div_s(H-ai,ah)
v=Fn22872(m,l0,base.I64_extend_i32_u(aj+ai))
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if v!=0{goto D
}
E:au=0
bD=Fn22917(m,G,v,base.I64_extend_i32_u(aj),au,15567)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
d=G
e=au
goto b
F:o=Fn22928(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if o==0{goto g
}
bv=int32(*_u8(a,uint32(o)+17))
if bv&144!=0{goto G
}
bx=1
*_u16(a,uint32(o)+16)=uint16(bx)
d=o
e=f
goto b
d:switch n&255-118{case 0,36,38:goto H
default:d=0
e=f
goto b
case 4:goto F
case 37:goto C
case 53:goto A
}
s:if O!=36{goto I
}
aN= *_i32(a,uint32(k)+8)
P=Fn23415(m,aN,0)
a=m.M
aO= *_i32(a,uint32(k)+12)
Q=Fn23082(m,l0,aO,g,P,l4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
R= *_i32(a,uint32(l4))
if R==0{w=Q
goto f
}
aQ=Fn23248(m,R,P,g)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l4))
Fn23247(m,aS,base.I32_extend8_s(l3),g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
w=Q
goto f
I:i=k
n=x
s=1
u=9844351
goto d
a:return 0
t:y=9510599
L= -1
aU=int32(*_u8(a,uint32(l)+5))
if aU&8!=0{i=l
n=t
s=L
u=y
goto d
}
S= *_i32(a,uint32(l)+8)
aV=int32(*_u8(a,uint32(S)))
if aV!=48{i=l
n=t
s=L
u=y
goto d
}
aW=int32(*_u8(a,uint32(S)+1))
if aW&223==88{goto u
}
i=l
n=t
s=L
u=y
goto d
H:b=Fn22928(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if b==0{goto g
}
aY=int32(*_u8(a,uint32(i)+5))
if aY&8!=0{goto J
}
if n&255!=156{goto k
}
j= *_i32(a,uint32(i)+8)
T=h+16
aC=0
a1=int32(*_u8(a,uint32(j)))
if a1!=48{goto l
}
a2=int32(*_u8(a,uint32(j)+1))
if a2|32!=120{goto l
}
z=1
K:U=1
p=z+U
A=int32(*_u8(a,uint32(j+z+U)))
if A==48{z=p
goto K
}
a3=int32(*_u8(a,uint32(A)+uint32(_consts[99])))
if a3&8==0{goto L
}
B=A
C=p
aD=aC
M:D=1
aE=base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(B<<(uint(D)%32)))>>7)&9+B)&15)|aD<<4
E=C+D
V=int32(*_u8(a,uint32(j+C+D)))
a4=int32(*_u8(a,uint32(V)+uint32(_consts[99])))
if a4&8!=0{B=V
C=E
aD=aE
goto M
}
W=E
aF=aE
X=j+E
N: *_i64(a,uint32(T))=aF
if 16<W-p{Z=2
goto m
}
a5=int32(*_u8(a,uint32(X)))
aa=base.B2i32(a5!=0)
O:if aa!=0{goto k
}
bT= *_i64(a,uint32(h)+16)
aG=bT*s
a9=int32(*_u8(a,uint32(b)+17))
if a9&144!=0{goto P
}
bb=4
*_u16(a,uint32(b)+16)=uint16(bb)
*_i64(a,uint32(b))=aG
e:if l3==65{goto Q
}
Fn23247(m,b,base.I32_extend8_s(l3),1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
h:F=int32(*_u16(a,uint32(b)+16))
if F&44!=0{goto R
}
ae=F
S:if g==1{d=b
e=f
goto b
}
if ae&2==0{goto T
}
bm=int32(*_u8(a,uint32(b)+18))
if g==bm{d=b
e=f
goto b
}
bn=Fn22994(m,b,g)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d=b
e=bn
goto b
U:bg=4
*_u16(a,uint32(b)+16)=uint16(bg)
*_i64(a,uint32(b))=aB
goto e
J:bS=int64(*_i32(a,uint32(i)+8))
aB=s*bS
aZ=int32(*_u8(a,uint32(b)+17))
if aZ&144==0{goto U
}
Fn22916(m,b,aB)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto e
k:bc= *_i32(a,uint32(i)+8)
*_i32(a,uint32(h)+4)=bc
*_i32(a,uint32(h))=u
ab=Fn23042(m,l0,8606821,h)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ab==0{av=b
goto j
}
be=Fn22917(m,b,ab,-1,1,15567)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto e
m:aa=Z
goto O
l:a6=Fn38005(m,j,9363044)
a=m.M
Y=a6&1073741823
a7=int32(*_u8(a,uint32(j+Y)))
a8=Fn23037(m,j,T,Y+base.B2i32(a7!=0),1)
a=m.M
Z=a8
goto m
L:W=p
aF=aC
X=j+p
goto N
P:Fn22916(m,b,aG)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto e
Q:ac=n&255
if ac==154{goto V
}
if ac!=156{goto h
}
Fn23247(m,b,67,1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto h
V:bh= *_i32(a,uint32(b)+8)
bi=Fn23116(m,bh,b)
a=m.M
bj=8
*_u16(a,uint32(b)+16)=uint16(bj)
goto h
R:ad=F&65533
*_u16(a,uint32(b)+16)=uint16(ad)
ae=ad
goto S
T: *_u8(a,uint32(b)+18)=uint8(g)
d=b
e=f
goto b
v:bU= *_f64(a,uint32(c))
*_f64(a,uint32(c))=base.F64_neg(bU)
goto i
w: *_i64(a,uint32(c))=4890909195324358656
bs=af&62016|8
*_u16(a,uint32(c)+16)=uint16(bs)
goto i
G:Fn22918(m,o)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
d=o
e=f
goto b
D:ak=0
if 3<=uint32(H){goto W
}
at=ak
X:bC=0
*_u8(a,uint32(at+v))=uint8(bC)
goto E
W:I=ak
J=0
Y:al=ag+J
am=int32(*_u8(a,uint32(al+3)))
K=1
an=7
ao=9
ap=2
aq=int32(*_u8(a,uint32(al+ap)))
bB=(int32(uint32(base.I32_extend8_s(am<<(uint(K)%32)))>>(uint(an)%32))&ao+am)&15|(int32(uint32(base.I32_extend8_s(aq<<(uint(K)%32)))>>(uint(an)%32))&ao+aq)<<4
*_u8(a,uint32(I+v))=uint8(bB)
ar=I+K
as=J+ap
if as<H-2{I=ar
J=as
goto Y
}
at=ar
goto X
B:d=0
e=f
goto b
x: *_i32(a,uint32(l0)+296)=1
goto y
}
func Fn23258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aa,b,ab,c,f,ac,ad,u,ae,v,w,af,j,x,ag,ah int32
var ai,aj,d,y,ak,z,al,A,am,B,n,o,an,C,ao,ap int32
var aq,D,E,ar,as,F,at,G,g,H,I,au,av,aw,e,J int32
var ax,K,ay,az,aA,L,N,aB,aC,aD,O,aE,P,Q,aF,aG int32
var R,S,aH,p,T,q,U,aI,aJ,aK,V,W,aL,aM,k,r int32
var X,Y,h,aN,l,aO,aP,aQ,s,t,aR,i,aS,Z,aT int32
aa=m.G0
b=aa-224
m.G0=b
ab= *_i32(a,uint32(l0)+20)
if l2==0{i=l3
goto c
}
c=l2
f=l3
n:ac= *_i32(a,uint32(l0)+16)
if ac==0{i=f
goto c
}
ad= *_i32(a,uint32(l0)+12)
if uint32(ad)<=uint32(c-1){goto o
}
u=int32(1)<<(uint(c&7)%32)
ae= *_i32(a,uint32(l0)+8)
v=ae+int32(uint32(c)>>3)
w=int32(*_u8(a,uint32(v)))
if u&w!=0{goto p
}
af=int32(int64(u)|int64(w))
*_u8(a,uint32(v))=uint8(af)
j=f-1
x= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(x)+220)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,c,b+212,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto q
}
aj= *_i32(a,uint32(b)+212)
d= *_i32(a,uint32(aj)+4)
if l1!=0{goto r
}
S= *_i32(a,uint32(l0))
aH=int32(*_u8(a,uint32(S)+17))
if aH==0{goto b
}
if j==0{goto b
}
p= *_i32(a,uint32(d))
T=8
q=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(p,T)
U=Fn23210(m,S,q,b+223,b+216)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
switch U{case 0:goto s
case 1,2,3,4,5,6:goto d
case 7:goto t
default:}
if U!=3082{goto d
}
t: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+24)=7
aJ= *_i32(a,uint32(l0)+20)
if aJ!=0{goto d
}
*_i32(a,uint32(l0)+20)=1
d: *_i32(a,uint32(b)+16)=q
Fn23259(m,l0,8443682,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:k=j
i:r= *_i32(a,uint32(d))
X=8
Y=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(X)%32))^base.I32_rotr(r,X)
h= *_i32(a,uint32(b)+212)
if h==0{goto j
}
aN=int32(*_u8(a,uint32(h)+28))
if aN&32!=0{goto u
}
Fn22906(m,h)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j:if Y!=0{c=Y
f=k
goto n
}
i=k
c:if i==0{goto k
}
aS= *_i32(a,uint32(l0)+20)
if ab!=aS{goto k
}
if l1!=0{goto v
}
Z=8824450
w: *_i32(a,uint32(b))=Z
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l3-i
Fn23259(m,l0,8446768,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
k:m.G0=b+224
return
x: *_i32(a,uint32(b)+208)=c
Fn23259(m,l0,s,b+208)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i=t
goto c
e:goto x
o:s=8445299
t=f
goto e
p:s=8446615
t=f
goto e
a:return
q:s=8446593
t=j
goto e
y: *_i32(a,uint32(b)+64)=c
Fn23259(m,l0,8446692,b- -64)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
k=f-2
goto i
r:y=int32(*_u8(a,uint32(d)+7))
ak=int32(*_u8(a,uint32(d)+6))
z=ak<<8
al=int32(*_u8(a,uint32(d)+5))
A=al<<16
am=int32(*_u8(a,uint32(d)+4))
B=am<<24
n=y|(z|(A|B))
o= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(o)+17))
if an!=0{goto z
}
F=o
A:at= *_i32(a,uint32(F)+40)
G=2
if uint32(int32(uint32(at)>>(uint(G)%32))-G)<uint32(n){goto y
}
if 0<n{goto B
}
C:k=j-n
goto i
z:C=Fn23210(m,o,c,b+223,b+216)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
switch C{case 0:goto D
case 1,2,3,4,5,6:goto f
case 7:goto E
default:}
if C!=3082{goto f
}
E: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+24)=7
ap= *_i32(a,uint32(l0)+20)
if ap!=0{goto f
}
*_i32(a,uint32(l0)+20)=1
f: *_i32(a,uint32(b)+160)=c
Fn23259(m,l0,8443682,b+160)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l:as= *_i32(a,uint32(l0))
F=as
goto A
D:D= *_i32(a,uint32(b)+216)
E=int32(*_u8(a,uint32(b)+223))
if base.B2i32(D==0)&base.B2i32(E==2)!=0{goto l
}
*_i32(a,uint32(b+192))=D
*_i32(a,uint32(b)+188)=E
*_i64(a,uint32(b)+180)=2
*_i32(a,uint32(b)+176)=c
Fn23259(m,l0,9514431,b+176)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto l
B:g=d+11
H=A+B+z+y
F:I=int32(*_u8(a,uint32(g)))
au=int32(*_u8(a,uint32(g-2)))
av=int32(*_u8(a,uint32(g-3)))
aw=int32(*_u8(a,uint32(g-1)))
e=I|(au<<16|av<<24|aw<<8)
J= *_i32(a,uint32(l0))
ax=int32(*_u8(a,uint32(J)+17))
if ax==0{goto g
}
K=Fn23210(m,J,e,b+223,b+216)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
switch K{case 0:goto G
case 1,2,3,4,5,6:goto h
case 7:goto H
default:}
if K!=3082{goto h
}
H: *_i32(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+24)=7
az= *_i32(a,uint32(l0)+20)
if az!=0{goto h
}
*_i32(a,uint32(l0)+20)=1
h: *_i32(a,uint32(b)+112)=e
Fn23259(m,l0,8443682,b+112)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g:aC= *_i32(a,uint32(l0)+12)
if uint32(aC)<=uint32(e-1){goto I
}
O=int32(1)<<(uint(I&7)%32)
aE= *_i32(a,uint32(l0)+8)
P=aE+int32(uint32(e)>>3)
Q=int32(*_u8(a,uint32(P)))
if O&Q!=0{goto J
}
aG=int32(int64(O)|int64(Q))
*_u8(a,uint32(P))=uint8(aG)
m:R=H-1
if R!=0{g=g+4
H=R
goto F
}
goto C
G:L= *_i32(a,uint32(b)+216)
N=int32(*_u8(a,uint32(b)+223))
if base.B2i32(L==0)&base.B2i32(N==2)!=0{goto g
}
*_i32(a,uint32(b+144))=L
*_i32(a,uint32(b)+140)=N
*_i64(a,uint32(b)+132)=2
*_i32(a,uint32(b)+128)=e
Fn23259(m,l0,9514431,b+128)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto g
I: *_i32(a,uint32(b)+96)=e
Fn23259(m,l0,8445299,b+96)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto m
J: *_i32(a,uint32(b)+80)=e
Fn23259(m,l0,8446615,b+80)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto m
s:V=int32(*_u8(a,uint32(b)+223))
W= *_i32(a,uint32(b)+216)
if base.B2i32(V==4)&base.B2i32(W==c)!=0{goto b
}
*_i32(a,uint32(b+48))=W
*_i32(a,uint32(b)+44)=V
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+36)=4
*_i32(a,uint32(b)+32)=q
Fn23259(m,l0,9514431,b+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
u:l= *_i32(a,uint32(h)+20)
aO= *_i32(a,uint32(l)+144)
*_i32(a,uint32(l)+144)=h
*_i32(a,uint32(h)+16)=aO
aP= *_i32(a,uint32(l)+128)
*_i32(a,uint32(l)+128)=aP-1
goto j
v:Z=8872313
goto w
}
func Fn23264(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,b,c,P,at,Q,t,au,av,R,aw,ax,B,S,T,ay int32
var U,h,u,C,V,az,aA,aB,W,aC,aD,X,Y,aE,aF,Z int32
var i,D,aG,aa,E,ab,ac,aH,aI,F,ad,n,aJ,v,aK,aL int32
var aM,ae,aN,af,aO,G,g,aP,aQ,ag,ah,aR,ai,aj,ak,aS int32
var aT,aU,aV,al,aW,aX,am,aY,H,aZ,I,a0,a1,an,j,a2 int32
var w,o,a3,x,a4,a5,a6,p,a7,q,a8,y,a9,ba,bb,J int32
var bc,bd,e,K,z,r,k,be,bf,ao,L,s,bg,ap,bh,bi int32
var bj,N,bk,bl,O,aq,ar,bm,bn,l,bo,A,bp,bq,br,bs int32
var as,bt,d int32
_=bk
f=m.G0
b=f+ -64
m.G0=b
c= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+4)=P
at=int32(*_u8(a,uint32(c)+17))
if at!=0{goto g
}
J=Fn23211(m,c,f+-8,f+-12,1,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+48)=J
if J!=0{d=J
goto b
}
bd= *_i32(a,uint32(b)+56)
e=bd
h:if l2&1!=0{goto i
}
K=10
j:z=int32(*_u8(a,uint32(e)+9))
r= *_i32(a,uint32(e)+56)
k= *_i32(a,uint32(e)+52)
be=int32(*_u8(a,uint32(k)+24))
if be&12==0{goto c
}
bf= *_i32(a,uint32(k)+40)
ao=bf-z
if ao==0{goto c
}
base.MemoryFill(m,z+r,int32(0),ao)
c:L=0
s=z+r
*_u8(a,uint32(s)+7)=uint8(L)
*_i32(a,uint32(s)+1)=L
*_u8(a,uint32(s))=uint8(K)
bg= *_i32(a,uint32(k)+40)
ap=8
bh=int32(uint32(bg)>>(uint(ap)%32))
*_u8(a,uint32(s)+5)=uint8(bh)
bi= *_i32(a,uint32(k)+40)
*_u8(a,uint32(s)+6)=uint8(bi)
bj= *_i32(a,uint32(k)+40)
N=z+ap
*_i32(a,uint32(e)+20)=(bj-N)&65535
bk=Fn23198(m,e,K)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_u16(a,uint32(e)+18)=uint16(N)
*_i32(a,uint32(e)+64)=r+N
O=0
*_u8(a,uint32(e)+12)=uint8(O)
*_u16(a,uint32(e)+24)=uint16(O)
aq=1
*_u8(a,uint32(e))=uint8(aq)
ar= *_i32(a,uint32(k)+36)
*_i32(a,uint32(e)+60)=r+ar
bm=int32(*_u8(a,uint32(e)+10))
*_i32(a,uint32(e)+68)=r+bm
bn=ar-aq
*_u16(a,uint32(e)+26)=uint16(bn)
l= *_i32(a,uint32(e)+72)
if l==O{goto d
}
bo=int32(*_u8(a,uint32(l)+28))
if bo&32!=0{goto k
}
Fn22906(m,l)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d:bs= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1))=bs
d=L
b:m.G0=b- -64
return d
l: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=83313
*_i32(a,uint32(b))=8713303
as=11
Fn22847(m,as,9158234,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
d=as
goto b
g:Q= *_i32(a,uint32(c)+8)
if Q!=0{goto m
}
n: *_i32(a,uint32(c)+4)=P
aw= *_i32(a,uint32(c)+12)
ax= *_i32(a,uint32(aw)+56)
B= *_i32(a,uint32(ax+52))
S=8
T=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(B,S)
ay= *_i32(a,uint32(c)+48)
if uint32(ay)<uint32(T){goto l
}
U= *(*int32)(unsafe.Add(a,_consts[100]))
h=T
e:u=h+1
if 2<=uint32(u){goto o
}
Y=0
p:if Y==u{h=u
goto e
}
aE= *_i32(a,uint32(c)+36)
aF=base.I32_div_u_s(U,aE)
if h==aF{h=u
goto e
}
Z=1
i=h+Z
*_i32(a,uint32(b)+52)=i
D=Fn23211(m,c,f+-24,f+-20,i,Z)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+48)=D
if D!=0{d=D
goto b
}
aa= *_i32(a,uint32(b)+44)
if h!=aa-1{goto q
}
an= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+56)=an
j=an
r:Fn23220(m,c,i,1,0,f+-16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
w= *_i32(a,uint32(b)+48)
if w!=0{goto s
}
p=Fn22939(m,l0,4,i)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+48)=p
if p==0{e=j
goto h
}
if j==0{d=p
goto b
}
q= *_i32(a,uint32(j)+72)
a8=int32(*_u8(a,uint32(q)+28))
if a8&32!=0{goto t
}
Fn22906(m,q)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d=p
goto b
m:t=Q
u:au=int32(*_u8(a,uint32(t)+1))
av=au&251
*_u8(a,uint32(t)+1)=uint8(av)
R= *_i32(a,uint32(t)+24)
if R!=0{t=R
goto u
}
goto n
o:C=1
V=h-C
az= *_i32(a,uint32(c)+40)
aA=base.I32_div_u_s(az,int32(5))
aB=base.I32_rem_u_s(V,aA+C)
W=V-aB
aC= *_i32(a,uint32(c)+36)
aD=base.I32_div_u_s(U,aC)
if W+C==aD{goto v
}
X=2
w:Y=X+W
goto p
v:X=3
goto w
a:return 0
q:E=0
*_u8(a,uint32(b)+39)=uint8(E)
*_i32(a,uint32(b)+32)=E
ab= *_i32(a,uint32(c)+8)
if ab!=0{goto x
}
F=E
y:ad= *_i32(a,uint32(b)+40)
if ad==0{goto f
}
n= *_i32(a,uint32(ad)+72)
aJ=int32(*_u8(a,uint32(n)+28))
if aJ&32!=0{goto z
}
Fn22906(m,n)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f:if F!=0{d=F
goto b
}
ae= *_i32(a,uint32(c))
aN= *_i32(a,uint32(ae)+220)
af=m.T0[aN].(func(*base.Module,int32,int32,int32,int32)int32)(m,ae,i,f+-4,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if af!=0{d=af
goto b
}
G= *_i32(a,uint32(b)+60)
g= *_i32(a,uint32(G)+8)
aP= *_i32(a,uint32(g)+4)
if h!=aP-1{goto A
}
B: *_i32(a,uint32(b)+56)=g
ah=Fn23210(m,c,i,f+-25,f+-32)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
ai=int32(*_u8(a,uint32(b)+39))
aj=1
if uint32((ai-aj)&255)<=uint32(aj){goto C
}
if ah!=0{goto D
}
aV= *_i32(a,uint32(b)+32)
al=Fn23213(m,c,g,ai&255,aV,aa,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn23212(m,g)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if al!=0{d=al
goto b
}
am=Fn23175(m,c,i,f+-8)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if am!=0{d=am
goto b
}
H= *_i32(a,uint32(b)+56)
aZ= *_i32(a,uint32(H)+72)
I=Fn22952(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+48)=I
if I==0{j=H
goto r
}
Fn23212(m,H)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=I
goto b
x:ac=0
aH=Fn22964(m,ab,ac,ac)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
F=aH
goto y
z:v= *_i32(a,uint32(n)+20)
aK= *_i32(a,uint32(v)+144)
*_i32(a,uint32(v)+144)=n
*_i32(a,uint32(n)+16)=aK
aL= *_i32(a,uint32(v)+128)
*_i32(a,uint32(v)+128)=aL-1
goto f
A: *_i32(a,uint32(g)+72)=G
*_i32(a,uint32(g)+52)=c
*_i32(a,uint32(g)+4)=i
aQ= *_i32(a,uint32(G)+4)
*_i32(a,uint32(g)+56)=aQ
if h!=0{goto E
}
ag=100
F: *_u8(a,uint32(g)+9)=uint8(ag)
goto B
E:ag=0
goto F
C: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=83361
*_i32(a,uint32(b)+16)=8713303
ak=11
Fn22847(m,ak,9158234,f+-48)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn23212(m,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=ak
goto b
D:Fn23212(m,g)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=ah
goto b
s:if j==0{d=w
goto b
}
o= *_i32(a,uint32(j)+72)
a3=int32(*_u8(a,uint32(o)+28))
if a3&32!=0{goto G
}
Fn22906(m,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
d=w
goto b
G:x= *_i32(a,uint32(o)+20)
a4= *_i32(a,uint32(x)+144)
*_i32(a,uint32(x)+144)=o
*_i32(a,uint32(o)+16)=a4
a5= *_i32(a,uint32(x)+128)
*_i32(a,uint32(x)+128)=a5-1
d=w
goto b
t:y= *_i32(a,uint32(q)+20)
a9= *_i32(a,uint32(y)+144)
*_i32(a,uint32(y)+144)=q
*_i32(a,uint32(q)+16)=a9
ba= *_i32(a,uint32(y)+128)
*_i32(a,uint32(y)+128)=ba-1
d=p
goto b
i:K=13
goto j
k:A= *_i32(a,uint32(l)+20)
bp= *_i32(a,uint32(A)+144)
*_i32(a,uint32(A)+144)=l
*_i32(a,uint32(l)+16)=bp
bq= *_i32(a,uint32(A)+128)
*_i32(a,uint32(A)+128)=bq-1
goto d
}
func Fn23859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,as,f,at,au,i,av,b,j,aw,ax,ay,az,aA,aB,k int32
var N,O,P,aC,aD,aE,aF,g,Q,R,d,e,l,p,S,n int32
var T,aG,U,q,o,r,aH,V,z,W,c,A,X,aI,B,aJ int32
var aK,aL,aM,Y,aN,Z,C,aO,s,t,u,aa,ab,aP,ac,ad int32
var ae,aQ,aR,aS,aT,af,ag,aU,aV,v,aW,D,E,ah,ai,aj int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,ak,al,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,F,am,G,bx,by,bz,bA,bB,bC,bD int32
var bE,bF,bG,w int32
var an,H,I,bH,J,ao,ap,K,L,x,h,bI,aq,ar int64
_,_,_,_,_,_,_=aH,a9,bb,br,bt,bB,bD
y=0
as=m.G0
f=as-32
m.G0=f
if l3!=0{goto k
}
an=0
l:au=Fn37997(m,l2)
a=m.M
i=au&1073741823
H=base.I64_extend_i32_u(i)
av= *_i32(a,uint32(l0))
b= *_i32(a,uint32(av)+20)
if l3!=0{goto m
}
ao=1
ap=H<<(uint(ao)%64)|ao
K=ap*3
if b!=0{goto n
}
aE=Fn22859(m,K)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=aE
o:if g==0{goto p
}
Q=base.I32_wrap_i64(K)
if Q!=0{goto q
}
r:R=2
d=g
e=g+base.I32_wrap_i64(ap)
l=y
L=0
p=g+i<<(uint(R)%32)+R
f:if i!=0{goto s
}
t:S= *_i32(a,uint32(l1))
if S!=0{goto u
}
v:al= -1
Fn22991(m,l0,d,al,1,al)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if b==0{goto g
}
bg= *_i32(a,uint32(b)+356)
if uint32(bg)<=uint32(d){goto h
}
bh= *_i32(a,uint32(b)+348)
if uint32(bh)<=uint32(d){goto w
}
bj= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(bj){goto h
}
bk= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=bk
*_i32(a,uint32(b)+336)=d
b:F=0
if l==F{w=F
goto c
}
am=F
G=l
x:bx= *(*int32)(unsafe.Add(a,_consts[101]))
if bx!=0{goto y
}
z:bF= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[bF].(func(*base.Module,int32))(m,G)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
w=am
c:m.G0=f+32
return w
k:at=Fn37997(m,l3)
a=m.M
an=base.I64_extend_i32_u(at&1073741823)
goto l
m: *_i32(a,uint32(f)+16)=l3
j=Fn23042(m,b,9717664,f+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if j==0{goto A
}
ax=Fn37997(m,j)
a=m.M
I=base.I64_extend_i32_s(ax&1073741823-1)
bH=int64(*_i32(a,uint32(l1)+4))
J=H+I*bH+1
if b!=0{goto B
}
aA=Fn22859(m,J)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k=aA
C:if k==0{goto D
}
N=0
O=base.I32_wrap_i64(J)
if O==N{d=k
e=y
l=j
L=I
p=N
goto f
}
P=0
base.MemoryFill(m,k,P,O)
d=k
e=y
l=j
L=I
p=P
goto f
a:return 0
A:w=7
goto c
B:ay=Fn22872(m,b,J)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
k=ay
goto C
D:am=7
G=j
goto x
n:aC=Fn22872(m,b,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=aC
goto o
p:w=7
goto c
q:base.MemoryFill(m,g,int32(0),Q)
goto r
s:base.MemoryCopy(m,d,l2,i)
goto t
u:n=S
x=H
E:T= *_i32(a,uint32(n)+12)
if T!=0{goto F
}
c=n
G:A=l1
H:X= *_i32(a,uint32(A))
if c!=X{A=X+12
goto H
}
aI= *_i32(a,uint32(c)+12)
*_i32(a,uint32(A))=aI
B= *_i32(a,uint32(c)+4)
if l3!=0{goto I
}
Y= *_i32(a,uint32(c)+8)
if Y!=0{goto J
}
K:aN= *_i32(a,uint32(c)+8)
Z=0
*_u8(a,uint32(e+aN))=uint8(Z)
C=int32(*_u8(a,uint32(e)))
aO=int32(*_i8(a,uint32(C)+uint32(_consts[99])))
if aO<Z{goto L
}
M:aR= *_i32(a,uint32(c)+4)
aS= *_i32(a,uint32(c)+8)
aT=int32(*_u8(a,uint32(aR+aS)))
*_i32(a,uint32(f))=e
if aT==39{goto N
}
af=9844351
O: *_i32(a,uint32(f)+4)=af
ag=Fn22878(m,i<<1,p,8607199,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if p==0{goto P
}
aV=Fn37997(m,ag)
a=m.M
v=ag
h=base.I64_extend_i32_u(aV&1073741823)
d:aW= *_i32(a,uint32(c)+4)
D=aW-l2
E=base.I32_wrap_i64(h)
ah= *_i32(a,uint32(c)+8)
if base.I64_extend_i32_u(ah)!=h{goto Q
}
ar=x
R:if E!=0{goto S
}
T:if b==0{goto i
}
aY= *_i32(a,uint32(b)+356)
if uint32(aY)<=uint32(c){goto j
}
aZ= *_i32(a,uint32(b)+348)
if uint32(aZ)<=uint32(c){goto U
}
a1= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(a1){goto j
}
a2= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=a2
*_i32(a,uint32(b)+336)=c
e:ak= *_i32(a,uint32(l1))
if ak!=0{n=ak
x=ar
goto E
}
goto v
F:aG= *_i32(a,uint32(n)+4)
U=n
q=T
o=aG
V:r= *_i32(a,uint32(q)+4)
aH=base.B2i32(uint32(o)<uint32(r))
if uint32(o)<uint32(r){goto W
}
V=o
X:if uint32(o)<uint32(r){goto Y
}
z=U
Z:W= *_i32(a,uint32(q)+12)
if W!=0{U=z
q=W
o=V
goto V
}
c=z
goto G
W:V=r
goto X
Y:z=q
goto Z
I:if l4==0{goto aa
}
ab:aL= *_i32(a,uint32(c)+8)
aM=int32(*_u8(a,uint32(B+aL)))
v=l
h=L+base.I64_extend_i32_u(base.B2i32(aM==34))
goto d
aa:aJ=int32(*_u8(a,uint32(B)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[99])))
if aK&70!=0{v=l3
h=an
goto d
}
goto ab
J:base.MemoryCopy(m,e,B,Y)
goto K
L:if C==91{goto ac
}
s=C
ad:t=1
u=e
ae:aa=int32(*_u8(a,uint32(t+e)))
if s==aa{goto af
}
ac=t
ad=aa
ag: *_u8(a,uint32(u))=uint8(ad)
ae=1
t=ac+ae
u=u+ae
goto ae
ac:s=93
goto ad
ah:aQ=0
*_u8(a,uint32(u))=uint8(aQ)
goto M
af:ab=t+1
aP=int32(*_u8(a,uint32(e+ab)))
if s!=aP{goto ah
}
ac=ab
ad=s
goto ag
N:af=9718121
goto O
P:v=0
h=0
goto d
Q:ai=D+ah
aj=base.I32_wrap_i64(x)-ai
if aj!=0{goto ai
}
aj:bI=int64(*_u32(a,uint32(c)+8))
aq=h-bI+x
aX=0
*_u8(a,uint32(d+base.I32_wrap_i64(aq)))=uint8(aX)
ar=aq
goto R
ai:base.MemoryCopy(m,d+D+E,d+ai,aj)
goto aj
S:base.MemoryCopy(m,d+D,v,E)
goto T
i:a5= *(*int32)(unsafe.Add(a,_consts[101]))
if a5!=0{goto ak
}
al:bd= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[bd].(func(*base.Module,int32))(m,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto e
j:a3= *_i32(a,uint32(b)+528)
if a3==0{goto i
}
Fn22852(m,b,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto e
U:a0= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=a0
*_i32(a,uint32(b)+344)=c
goto e
ak:a6= *(*int32)(unsafe.Add(a,_consts[103]))
a7=m.T0[a6].(func(*base.Module,int32)int32)(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=28166848
ba= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=ba-a7
bb=28166884
bc= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=bc-1
goto al
g:bn= *(*int32)(unsafe.Add(a,_consts[101]))
if bn!=0{goto am
}
an:bv= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[bv].(func(*base.Module,int32))(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
h:bl= *_i32(a,uint32(b)+528)
if bl==0{goto g
}
Fn22852(m,b,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
w:bi= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=bi
*_i32(a,uint32(b)+344)=d
goto b
am:bo= *(*int32)(unsafe.Add(a,_consts[103]))
bp=m.T0[bo].(func(*base.Module,int32)int32)(m,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=28166848
bs= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=bs-bp
bt=28166884
bu= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=bu-1
goto an
y:by= *(*int32)(unsafe.Add(a,_consts[103]))
bz=m.T0[by].(func(*base.Module,int32)int32)(m,G)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=28166848
bC= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=bC-bz
bD=28166884
bE= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=bE-1
goto z
}
func Fn25660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,bt,i,Q,R,bu,bv,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,j,s,d,k,l,t,ae,af,n,o,p,bw,ag int32
var bx,ah,by,ai,bz,u,aj,q,ak,bA,al,am,c,b,v,an int32
var w,x,y,z,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,e,aB,aC,f,aD,aE,g,aF,aG,h,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,A,B,C,a4,a5,a6,a7,a8,a9,ba,bb,D,E,F int32
var bc,bd,be,bf,bg,bh,bi,G,H,I,bj,bk,bl,bm,bn,bo int32
var J,K,L,bp,bq,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,N,br,r,bR,bs,O int32
P=0
bt=m.G0
i=bt+ -64
if l3!=0{goto b
}
c:return
b:Q= *_i32(a,uint32(l0)+60)
R= *_i32(a,uint32(l0)+56)
bu= *_i32(a,uint32(l0)+52)
bv= *_i32(a,uint32(l0)+48)
S= *_i32(a,uint32(l0)+44)
T= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l0)+36)
V= *_i32(a,uint32(l0)+32)
W= *_i32(a,uint32(l0)+28)
X= *_i32(a,uint32(l0)+24)
Y= *_i32(a,uint32(l0)+20)
Z= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(l0))
j=l1
s=l2
d=l3
k=bu
l=bv
t=P
ae=P
d:if 63<uint32(d){goto e
}
af=0
if uint32(t<<6-l3)<=4294967292{goto f
}
aj=af
g:q=aj
ak=l3&3
h:bA=int32(*_u8(a,uint32(j+q)))
*_u8(a,uint32(q+i))=uint8(bA)
al=1
am=ak-al
if am!=0{q=q+al
ak=am
goto h
}
i:c=i
b=i
v=s
j:an=ad
w=Z
x=Y
y=X
z=W
ao=ac
ap=ab
aq=V
ar=T
as=Q
at=k
au=l
av=S
aw=aa
ax=U
ay=R
az= -20
k:aA=an+w
e=16
aB=base.I32_rotl(aA^au,e)
aC=aB+aq
f=12
aD=base.I32_rotl(aC^w,f)
aE=aD+aA
g=8
aF=base.I32_rotl(aE^aB,g)
aG=aF+aC
h=7
aH=base.I32_rotl(aG^aD,h)
aI=z+aw
aJ=base.I32_rotl(aI^as,e)
aK=aJ+av
aL=base.I32_rotl(aK^z,f)
aM=aL+aI
aN=aH+aM
aO=y+ap
aP=base.I32_rotl(aO^ay,e)
aQ=aP+ar
aR=base.I32_rotl(aQ^y,f)
aS=aR+aO
aT=base.I32_rotl(aS^aP,g)
aU=base.I32_rotl(aN^aT,e)
aV=x+ao
aW=base.I32_rotl(aV^at,e)
aX=aW+ax
aY=base.I32_rotl(aX^x,f)
aZ=aY+aV
a0=base.I32_rotl(aZ^aW,g)
a1=a0+aX
a2=aU+a1
a3=base.I32_rotl(a2^aH,f)
A=a3+aN
B=base.I32_rotl(A^aU,g)
C=B+a2
a4=base.I32_rotl(C^a3,h)
a5=base.I32_rotl(aJ^aM,g)
a6=a5+aK
a7=base.I32_rotl(a6^aL,h)
a8=a7+aS
a9=base.I32_rotl(a8^a0,e)
ba=a9+aG
bb=base.I32_rotl(ba^a7,f)
D=bb+a8
E=base.I32_rotl(D^a9,g)
F=E+ba
bc=base.I32_rotl(F^bb,h)
bd=aQ+aT
be=base.I32_rotl(bd^aR,h)
bf=be+aZ
bg=base.I32_rotl(bf^aF,e)
bh=bg+a6
bi=base.I32_rotl(bh^be,f)
G=bi+bf
H=base.I32_rotl(G^bg,g)
I=H+bh
bj=base.I32_rotl(I^bi,h)
bk=base.I32_rotl(aY^a1,h)
bl=bk+aE
bm=base.I32_rotl(bl^a5,e)
bn=bm+bd
bo=base.I32_rotl(bn^bk,f)
J=bo+bl
K=base.I32_rotl(J^bm,g)
L=K+bn
bp=base.I32_rotl(L^bo,h)
bq=az+2
if bq!=0{an=J
w=a4
x=bp
y=bj
z=bc
ao=G
ap=D
aq=F
ar=L
as=K
at=E
au=H
av=I
aw=A
ax=C
ay=B
az=bq
goto k
}
bB= *_i32(a,uint32(c))
bC= *_i32(a,uint32(c)+4)
bD= *_i32(a,uint32(c)+8)
bE= *_i32(a,uint32(c)+12)
bF= *_i32(a,uint32(c)+16)
bG= *_i32(a,uint32(c)+20)
bH= *_i32(a,uint32(c)+24)
bI= *_i32(a,uint32(c)+28)
bJ= *_i32(a,uint32(c)+32)
bK= *_i32(a,uint32(c)+36)
bL= *_i32(a,uint32(c)+40)
bM= *_i32(a,uint32(c)+44)
bN= *_i32(a,uint32(c)+48)
bO= *_i32(a,uint32(c)+52)
bP= *_i32(a,uint32(c)+56)
bQ= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+60)=bQ^(K+Q)
*_i32(a,uint32(b)+56)=bP^(B+R)
*_i32(a,uint32(b)+52)=bO^(E+k)
*_i32(a,uint32(b)+48)=bN^(H+l)
*_i32(a,uint32(b)+44)=bM^(I+S)
*_i32(a,uint32(b)+40)=bL^(L+T)
*_i32(a,uint32(b)+36)=bK^(C+U)
*_i32(a,uint32(b)+32)=bJ^(F+V)
*_i32(a,uint32(b)+28)=bI^(bc+W)
*_i32(a,uint32(b)+24)=bH^(bj+X)
*_i32(a,uint32(b)+20)=bG^(bp+Y)
*_i32(a,uint32(b)+16)=bF^(a4+Z)
*_i32(a,uint32(b)+12)=bE^(A+aa)
*_i32(a,uint32(b)+8)=bD^(D+ab)
*_i32(a,uint32(b)+4)=bC^(G+ac)
*_i32(a,uint32(b))=bB^(J+ad)
N=l+1
br=k+base.B2i32(N==0)
if uint32(d)<=64{goto l
}
O= -64
j=c-O
s=b-O
d=d+O
k=br
l=N
t=t+1
ae=v
goto d
e:c=j
b=s
v=ae
goto j
f:n=af
m:o=n+i
p=j+n
bw=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(bw)
ag=1
bx=int32(*_u8(a,uint32(p+ag)))
*_u8(a,uint32(o+ag))=uint8(bx)
ah=2
by=int32(*_u8(a,uint32(p+ah)))
*_u8(a,uint32(o+ah))=uint8(by)
ai=3
bz=int32(*_u8(a,uint32(p+ai)))
*_u8(a,uint32(o+ai))=uint8(bz)
u=n+4
if d&60!=u{n=u
goto m
}
if d&3==0{goto i
}
aj=u
goto g
l:if d!=64{goto n
}
a: *_i32(a,uint32(l0)+52)=br
*_i32(a,uint32(l0)+48)=N
goto c
n:r=0
o:bR=int32(*_u8(a,uint32(r+b)))
*_u8(a,uint32(r+v))=uint8(bR)
bs=r+1
if uint32(bs)<uint32(d){r=bs
goto o
}
goto a
goto a
}
func Fn27057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ax,E,bM,b,ay,e,F,bN,bO,az,aA,bP,aB,G,bQ,bR int32
var bS,H,bT,bU,aC,bV,bW,I,aD,bX,bY,bZ,b0,b1,aE,c int32
var d,J,aF,aG,aH,p,K,q,r,h,b2,b3,i,b4,b5,aI int32
var j,aJ,s,aK,aL,aM,b6,b7,aN,b8,aO,t,aP,k,aQ,u int32
var l,L,N,aR,O,aS,aT,aU,aV,b9,aW,ca,cb,P,Q,R int32
var S,T,U,cc,aX,aY,v,V,aZ,a0,cd,a1,ce,n,a2,a3 int32
var w,W,a4,a5,x,X,Y,y,Z,aa,ab,ac,ad,cf,ae,af int32
var ag,cg,a6,a7,z,ah,a8,a9,ch,ba,ci,o,bb,bc,A,ai int32
var bd,be,B,aj,ak,C,al,cj,bf,bg,f,bh,bi,bj,bk,bl int32
var bm,am,an,D,ao,ck,bn,bo,g,bp,bq,br,bs,bt,bu,ap int32
var bv int32
var aq,cl,cm,ar,bw,bx,by,as,bz,bA,bB,cn,bC,at,bD,co int64
var cp,au,bE,bF,bG,av,bH,bI,bJ,cq,bK,aw,bL,cr,cs,ct int64
var cu int64
ax=l5
E=0
bM=m.G0
b=bM-80
m.G0=b
ay=4
e=b+ay
aq=0
*_i64(a,uint32(e)+18)=aq
*_u8(a,uint32(e))=uint8(ax)
*_i64(a,uint32(e)+26)=aq
*_i64(a,uint32(e)+34)=aq
F=(l4-ay)&255
if uint32(F)<=11{goto l
}
az=E
aA=E
m: *_i32(a,uint32(e)+8)=az
*_i32(a,uint32(e)+4)=aA
bP=3084
*_u16(a,uint32(e)+16)=uint16(bP)
aB=2
G=ax<<(uint(aB)%32)
bQ= *_i32(a,uint32(G)+uint32(_consts[106]))
*_i32(a,uint32(e)+12)=bQ
bR=int32(*_u8(a,uint32(l4)+uint32(_consts[107])))
bS= *_i32(a,uint32(G)+uint32(_consts[108]))
H=int32(*_u8(a,uint32(bR+bS<<(uint(aB)%32))+uint32(_consts[109])))
*_u8(a,uint32(e)+42)=uint8(H)
bT= *_i32(a,uint32(G)+uint32(_consts[110]))
bU=int32(*_u8(a,uint32(l4)+uint32(_consts[111])))
if H==5{goto n
}
o:I=int32(*_u8(a,uint32(bT<<2+bU)+uint32(_consts[109])))
*_u8(a,uint32(e)+43)=uint8(I)
if I==5{goto p
}
q:bZ=int32(*_i8(a,uint32(I)+uint32(_consts[112])))
*_i32(a,uint32(e)+48)=bZ
b0=int32(*_i8(a,uint32(H)+uint32(_consts[112])))
*_i32(a,uint32(e)+44)=b0
b1=int32(*_u8(a,uint32(b)+4))
aE=b1<<2
c= *_i32(a,uint32(aE)+uint32(_consts[113]))
d= *_i32(a,uint32(aE)+uint32(_consts[114]))
if c==d{J=0
goto c
}
if d<c{J=base.B2i32(c==d<<1)
goto c
}
J=base.B2i32(d==c<<1)
c:aF= *_i32(a,uint32(b)+16)
aG=b+56
aH=b+68
p=b+4
K=16
switch l6-8{case 0:q=K
r=K
goto d
default:case 2:goto r
}
q=20
r=18
d:h=0
s:b2= *_i32(a,uint32(p)+48)
if base.B2i32(uint32(h)<12)&base.B2i32(h<b2)!=0{goto t
}
i=0
u:b4= *_i32(a,uint32(p)+44)
if base.B2i32(uint32(i)<12)&base.B2i32(i<b4)!=0{goto v
}
aI=0
if aI<d{goto w
}
j=aI
x:aJ=0
if aJ<c{goto y
}
s=aJ
z:aK=d<<2
aL=base.I32_extend8_s(l6+8)
aM=int32(*_u8(a,uint32(b)+46))
b6=int32(*_i8(a,uint32(b)+21))
b7=int32(*_i8(a,uint32(b)+20))
aN=int32(*_u8(a,uint32(b)+47))
if uint32(aN)<=11{goto A
}
aO=0
B:if c<d{goto C
}
t=c
D:aP=t<<2
k=l3+aP
aQ=k+aP
u=l0
l=aQ
L=E
E:if j==L{goto F
}
if J!=0{goto G
}
S=l3
T=s
U=u
H:if T==0{goto e
}
cc= *_i32(a,uint32(U))
*_i32(a,uint32(S))=cc
S=S+4
T=T-1
U=U+aK
goto H
l:bN=int32(*_u8(a,uint32(F)+uint32(_consts[115])))
bO=int32(*_u8(a,uint32(F)+uint32(_consts[116])))
az=bN
aA=bO
goto m
n:aC=b+22
bV= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(aC)+3)=bV
bW= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(aC))=bW
goto o
p:aD=b+34
bX= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(aD)+3)=bX
bY= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(aD))=bY
goto q
r:q=18
r=K
goto d
t:if h!=1{goto f
}
b3=int32(*_u8(a,uint32(p)+43))
if b3!=5{goto f
}
*_u8(a,uint32(aH)+1)=uint8(q)
I:h=h+1
goto s
f: *_u8(a,uint32(h+aH))=uint8(q)
goto I
v:if i!=1{goto g
}
b5=int32(*_u8(a,uint32(p)+42))
if b5!=5{goto g
}
*_u8(a,uint32(aG)+1)=uint8(r)
J:i=i+1
goto u
g: *_u8(a,uint32(i+aG))=uint8(r)
goto J
w:j=d
goto x
y:s=c
goto z
A:b8= *_i32(a,uint32(aN<<2)+uint32(_consts[119]))
aO=b8
goto B
C:t=d
goto D
K:Y=0
y=l1
Z=O+t<<3+l3-aR
aa=aQ
L:if Y!=s{goto M
}
m.G0=b+80
return
F:N=2
aR=4
O=c<<(uint(N)%32)
aS=l2<<1
aT=10
if l6<=aT{goto N
}
aU=l6
O:aV=base.I32_extend8_s(aU+6)
if uint32(aM)<=11{goto P
}
aW=0
Q:ca= *_i32(a,uint32(b)+8)
cb= *_i32(a,uint32(b)+12)
goto K
N:aU=aT
goto O
P:b9= *_i32(a,uint32(aM<<2)+uint32(_consts[119]))
aW=b9
goto Q
e:aX=0
if aX<c{goto R
}
aY=aX
S:ar=1
bw=ar<<(uint(base.I64_extend_i32_u(aL)-ar)%64)
bx=0-bw
by=bw-ar
v=l3
V=aY
T:if V!=0{goto U
}
m.T0[aO].(func(*base.Module,int32,int32,int32,int32))(m,l3,l,b6,b+68)
a=m.M
cd=m.ExcPending
if cd!=0{goto h
}
a1=0
ce=int32(*_i8(a,uint32(aF)))
n=a1-ce
if n==a1{goto a
}
if n<=0{goto V
}
a4=0
if a4<c{goto W
}
a5=a4
X:x=l
X=a5
Y:if X==0{goto a
}
co=int64(*_i32(a,uint32(x)))
cp=(int64(1)<<(uint(base.I64_extend_i32_u(n-1))%64)+co)>>(uint(base.I64_extend_i32_u(n))%64)
*_u32(a,uint32(x))=uint32(cp)
x=x+4
X=X-1
goto Y
G:P=l3
Q=s
R=u
Z:if Q==0{goto e
}
cl=int64(*_i32(a,uint32(R)))
cm=int64(uint64(cl*2896+2048)>>12)
*_u32(a,uint32(P))=uint32(cm)
P=P+4
Q=Q-1
R=R+aK
goto Z
R:aY=c
goto S
U:aZ= *_i32(a,uint32(v))
as=base.I64_extend_i32_s(aZ)
if as<by{goto aa
}
bz=by
ab:if as<bx{goto ac
}
bA=bz
ad:if aL<=0{goto ae
}
a0=base.I32_wrap_i64(bA)
af: *_i32(a,uint32(v))=a0
v=v+4
V=V-1
goto T
aa:bz=as
goto ab
ac:bA=bx
goto ad
ae:a0=aZ
goto af
h:return
ag:u=u+4
l=l+c<<2
L=L+1
goto E
a:goto ag
V:a2=0
if a2<c{goto ah
}
a3=a2
ai:w=l
W=a3
aj:if W==0{goto a
}
bB= -2147483648
cn=int64(*_i32(a,uint32(w)))
bC=cn<<(uint(base.I64_extend_i32_u(0-n))%64)
if bC<=bB{goto ak
}
at=bC
al:if 2147483647<=at{goto am
}
bD=at
an: *_u32(a,uint32(w))=uint32(bD)
w=w+4
W=W-1
goto aj
ah:a3=c
goto ai
ak:at=bB
goto al
am:bD=2147483647
goto an
W:a5=c
goto X
i:bv=4
Y=Y+1
y=y+2
Z=Z-bv
aa=aa+bv
goto L
M:if cb==0{goto ao
}
ae=l3
af=j
ag=Z
ap:if af!=0{cg= *_i32(a,uint32(ag))
*_i32(a,uint32(ae))=cg
ae=ae+4
af=af-1
ag=ag+O
goto ap
}
aq:a6=0
if a6<d{goto ar
}
a7=a6
as:au=1
bE=au<<(uint(base.I64_extend_i32_u(aV)-au)%64)
bF=0-bE
bG=bE-au
z=l3
ah=a7
at:if ah!=0{goto au
}
m.T0[aW].(func(*base.Module,int32,int32,int32,int32))(m,l3,k,b7,b+56)
a=m.M
ch=m.ExcPending
if ch!=0{goto h
}
ba=0
ci=int32(*_i8(a,uint32(aF)+1))
o=ba-ci
if o==ba{goto b
}
if o<=0{goto av
}
bd=0
if bd<d{goto aw
}
be=bd
ax:B=k
aj=be
ay:if aj==0{goto b
}
cr=int64(*_i32(a,uint32(B)))
cs=(int64(1)<<(uint(base.I64_extend_i32_u(o-1))%64)+cr)>>(uint(base.I64_extend_i32_u(o))%64)
*_u32(a,uint32(B))=uint32(cs)
B=B+4
aj=aj-1
goto ay
ao:ab=l3
ac=j
ad=aa
az:if ac==0{goto aq
}
cf= *_i32(a,uint32(ad))
*_i32(a,uint32(ab))=cf
ab=ab+4
ac=ac-1
ad=ad+O
goto az
ar:a7=d
goto as
au:a8= *_i32(a,uint32(z))
av=base.I64_extend_i32_s(a8)
if av<bG{goto aA
}
bH=bG
aB:if av<bF{goto aC
}
bI=bH
aD:if aV<=0{goto aE
}
a9=base.I32_wrap_i64(bI)
aF: *_i32(a,uint32(z))=a9
z=z+4
ah=ah-1
goto at
aA:bH=av
goto aB
aC:bI=bF
goto aD
aE:a9=a8
goto aF
aG:if ca==0{goto aH
}
an=j
D=y
ao=d<<(uint(N)%32)+t<<(uint(N)%32)+l3-aR
aI:if an==0{goto i
}
ck=int32(*_u16(a,uint32(D)))
cu=int64(*_i32(a,uint32(ao)))
bn=base.I32_wrap_i64(cu)+ck
bo=0
if bo<bn{goto aJ
}
g=bo
aK:switch l6-10{case 0:goto aL
default:case 2:goto aM
}
bp=255
if uint32(bp)<=uint32(g){goto aN
}
bq=g
aO:ap=bq
j: *_u16(a,uint32(D))=uint16(ap)
an=an-1
D=D+aS
ao=ao-4
goto aI
b:goto aG
av:bb=0
if bb<d{goto aP
}
bc=bb
aQ:A=k
ai=bc
aR:if ai==0{goto b
}
bJ= -2147483648
cq=int64(*_i32(a,uint32(A)))
bK=cq<<(uint(base.I64_extend_i32_u(0-o))%64)
if bK<=bJ{goto aS
}
aw=bK
aT:if 2147483647<=aw{goto aU
}
bL=aw
aV: *_u32(a,uint32(A))=uint32(bL)
A=A+4
ai=ai-1
goto aR
aP:bc=d
goto aQ
aS:aw=bJ
goto aT
aU:bL=2147483647
goto aV
aw:be=d
goto ax
aH:ak=j
C=y
al=k
aW:if ak==0{goto i
}
cj=int32(*_u16(a,uint32(C)))
ct=int64(*_i32(a,uint32(al)))
bf=base.I32_wrap_i64(ct)+cj
bg=0
if bg<bf{goto aX
}
f=bg
aY:switch l6-10{case 0:goto aZ
default:case 2:goto a0
}
bh=255
if uint32(bh)<=uint32(f){goto a1
}
bi=f
a2:am=bi
k: *_u16(a,uint32(C))=uint16(am)
ak=ak-1
C=C+aS
al=al+4
goto aW
aX:f=bf
goto aY
a0:bl=4095
if uint32(bl)<=uint32(f){goto a3
}
bm=f
a4:am=bm
goto k
aZ:bj=1023
if uint32(bj)<=uint32(f){goto a5
}
bk=f
a6:am=bk
goto k
a1:bi=bh
goto a2
a5:bk=bj
goto a6
a3:bm=bl
goto a4
aJ:g=bn
goto aK
aM:bt=4095
if uint32(bt)<=uint32(g){goto a7
}
bu=g
a8:ap=bu
goto j
aL:br=1023
if uint32(br)<=uint32(g){goto a9
}
bs=g
ba:ap=bs
goto j
aN:bq=bp
goto aO
a9:bs=br
goto ba
a7:bu=bt
goto a8
}
func Fn27243(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,s,c,ap,d,t,aq,ar,g,z,h,i,j,k,u,l int32
var n,A,P,B,bm,bn,bo,as,bp,bq,at,br,au,bs,Q,bt int32
var C,D,R,bu,bv,av,aw,bw,S,T,v,w,ax,ay,bx,by int32
var U,bz,az,bA,aA,V,bB,bC,bD,W,bE,X,bF,bG,bH,bI int32
var bJ,x,aB,bK,Y,Z,aC,aD,aa,aE,bL,bM,aF,bN,aG,bO int32
var bP,aH,bQ,aI,bR,bS,bT,bU,bV,bW,bX,bY,aJ,aK,aL,bZ int32
var b0,aM,b1,b2,b3,b4,b5,b6,b7,aN,b8,b9,ca,cb,cc,E int32
var aO,cd,ab,ac,aP,ad,aQ,ce,cf,aR,cg,aS,ae,ch,ci,cj int32
var ck,cl,cm,cn,aT,aU,co,cp,cq,cr,cs,aV,aW,F,o,aX int32
var aY,ct,cu,cv,cw,cx,cy,cz,cA,af,cB,b,p,cC,aZ,cD int32
var cE,a0,cF,a1,G,H,I,a2,ag,q,r,J,K,a3,ah,cG int32
var a4,ai,a5,a6,a7,cH,cI,cJ,L,a8,a9,ba,bb,aj,bc,y int32
var ak,bd,be,al,bf,am,bg,N,cK,bh,cL,cM,cN,cO,bi,bj int32
var an,bk,bl,cP,ao,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int32
var c1,O,c2,c3,f int32
var c4 float64
var c5 int64
e=0
s=m.G0
c=s+ -64
m.G0=c
ap=l0+192
d=l0+1076
t=l0+1696
aq=l0+2824
ar= -1
g=e
z=e
h=e
i=e
j=e
k=e
u=e
l=e
n=e
A=e
P=e
B:switch ar-1{case 0:bb=g
aj=z
bc=h
y=i
ak=j
bd=k
be=u
al=l
bf=n
am=A
bg=P
goto h
case 1:goto C
default:}
*_i32(a,uint32(c)+20)=0
B= *_i32(a,uint32(l1)+12)
bm= *_i32(a,uint32(l0)+204)
if B==bm{goto D
}
E:as= *_i32(a,uint32(l1)+56)
if uint32(as)<=1{goto F
}
G: *_i32(a,uint32(l0))=8726160
f=8
c:m.G0=c- -64
return f
e:c2= *_i32(a,uint32(c)+20)
if c2==0{f=O
goto c
}
c3= *_i32(a,uint32(l0)+2968)
*_i32(a,uint32(l0)+2968)=c3|1
f=O
goto c
H:c1= *_i32(a,uint32(al))
*_i32(a,uint32(c1)+208)=0
O=aj
goto e
f:cO=int32(m.ExcTag)
c5=int64(m.ExcVals[0])
m.ExcPending=0
if cO==0{goto I
}
m.ExcPending=1
J:return 0
K: *_i32(a,uint32(y)+208)=1
*_i32(a,uint32(c)+24)=y
*_i32(a,uint32(c)+28)=al
*_i32(a,uint32(c)+32)=ak
*_i32(a,uint32(c)+36)=bc
*_i32(a,uint32(c)+40)=bf
*_i32(a,uint32(c)+44)=bd
*_i32(a,uint32(c)+48)=bb
*_i32(a,uint32(c)+52)=be
*_i32(a,uint32(c)+56)=am
*_i32(a,uint32(c)+60)=aj
cM=int32(*_u8(a,uint32(c)+19))
Fn29047(m,ak,am,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto f
}
goto H
i:cK= *_i32(a,uint32(N)+4)
if cK!=0{goto L
}
bh=0
M: *_i32(a,uint32(l0))=bh
cL= *_i32(a,uint32(N))
f=cL
goto c
h:if bg==0{goto K
}
*_i32(a,uint32(y)+208)=0
N=y
goto i
j:ag=a2
q=a1
r=h
J=k
K=n
a3=P
k:if ag==0{goto N
}
if a3!=0{goto O
}
*_i32(a,uint32(r)+208)=1
*_i32(a,uint32(c)+24)=i
*_i32(a,uint32(c)+28)=l
*_i32(a,uint32(c)+32)=j
*_i32(a,uint32(c)+36)=r
*_i32(a,uint32(c)+40)=K
*_i32(a,uint32(c)+44)=J
*_i32(a,uint32(c)+48)=q
*_i32(a,uint32(c)+52)=H
*_i32(a,uint32(c)+56)=I
*_i32(a,uint32(c)+60)=G
cH=int32(*_u8(a,uint32(c)+19))
Fn29047(m,J,I,cH)
a=m.M
cI=m.ExcPending
if cI!=0{goto f
}
cJ= *_i32(a,uint32(K))
*_i32(a,uint32(cJ)+208)=0
ag=0
q=q+1
goto k
C:a1=g
G=z
H=u
I=A
a2=1
goto j
b:bu=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
if bu!=1{goto l
}
bv= *_i32(a,uint32(l1)+188)
if bv!=0{goto l
}
*_i32(a,uint32(l0))=8929299
f=8
goto c
D:bn= *_i32(a,uint32(l1)+16)
bo= *_i32(a,uint32(l0)+208)
if bn==bo{goto b
}
goto E
P:bq= *_i32(a,uint32(l1)+24)
if bq!=0{goto Q
}
au=0
R:bs= *_i32(a,uint32(l0)+2824)
Q= *_i32(a,uint32(bs)+228)
bt= *_i32(a,uint32(Q)+uint32(_consts[121]))
if bt!=1{goto b
}
C= *_i32(a,uint32(Q)+uint32(_consts[122]))
if C==0{goto b
}
D= *_i32(a,uint32(Q)+uint32(_consts[123]))
if D==0{goto b
}
if B<<1<C{goto d
}
R= *_i32(a,uint32(l1)+16)
if R<<1<D{goto d
}
if C<<4<B{goto d
}
if D<<4<R{goto d
}
if au!=0{goto b
}
if C<B{goto d
}
if R<=D{goto b
}
d: *_i32(a,uint32(c)+20)=1
goto b
F:bp= *_i32(a,uint32(l1)+52)
if bp==0{goto P
}
goto G
Q:at=0
br= *_i32(a,uint32(l1)+28)
au=base.B2i32(as==at)&base.B2i32(br!=at)
goto R
l:av= *_i32(a,uint32(l1)+56)
aw= *_i32(a,uint32(l0)+248)
if uint32(aw)<uint32(av){goto S
}
if av==aw{goto m
}
bw= *_i32(a,uint32(l0)+uint32(_consts[124]))
if bw<=0{goto m
}
*_i32(a,uint32(l0))=9066888
f=8
goto c
S: *_i32(a,uint32(l0))=8590420
f=8
goto c
m: *_i32(a,uint32(c)+28)=l
*_i32(a,uint32(c)+24)=i
*_i32(a,uint32(c)+32)=j
*_i32(a,uint32(c)+36)=h
*_i32(a,uint32(c)+40)=n
*_i32(a,uint32(c)+44)=k
*_i32(a,uint32(c)+48)=g
*_i32(a,uint32(c)+52)=u
*_i32(a,uint32(c)+56)=A
*_i32(a,uint32(c)+60)=z
S= *_i32(a,uint32(l1)+12)
if 65535<uint32(S-1){goto T
}
T= *_i32(a,uint32(l1)+16)
if 65535<uint32(T-1){goto U
}
v= *_i32(a,uint32(l1)+24)
if 65536<uint32(v){goto V
}
w= *_i32(a,uint32(l1)+28)
if 65536<uint32(w){goto W
}
if v==0{goto n
}
if uint32(S)<=uint32(v){goto n
}
b=9159946
a: *_i32(a,uint32(l0))=b
p=8
X:if p!=0{O=p
goto e
}
base.MemoryCopy(m,ap,l1,int32(884))
*_i32(a,uint32(c)+28)=l
*_i32(a,uint32(c)+24)=i
*_i32(a,uint32(c)+32)=j
*_i32(a,uint32(c)+36)=h
*_i32(a,uint32(c)+40)=n
*_i32(a,uint32(c)+44)=k
*_i32(a,uint32(c)+48)=g
*_i32(a,uint32(c)+52)=u
*_i32(a,uint32(c)+56)=t
*_i32(a,uint32(c)+60)=p
Fn27229(m,t,ap,d)
a=m.M
cC= *_i32(a,uint32(c)+20)
aZ= *_i32(a,uint32(l0)+2824)
cD=int32(*_u8(a,uint32(aZ)+uint32(_consts[125])))
cE=int32(*_u8(a,uint32(l0)+2772))
*_i32(a,uint32(c)+20)=cC|base.B2i32(cD!=cE)
*_i32(a,uint32(c)+24)=i
*_i32(a,uint32(c)+28)=l
*_i32(a,uint32(c)+32)=j
*_i32(a,uint32(c)+36)=h
*_i32(a,uint32(c)+40)=n
*_i32(a,uint32(c)+44)=k
*_i32(a,uint32(c)+48)=g
*_i32(a,uint32(c)+56)=t
*_i32(a,uint32(c)+60)=p
*_i32(a,uint32(c)+52)=aq
a0=0
*_u8(a,uint32(c)+19)=uint8(a0)
Fn28618(m,aZ,t,s+-45)
a=m.M
cF=m.ExcPending
if cF!=0{goto f
}
a1=a0
G=p
H=aq
I=t
a2=0
goto j
T:b=9162364
goto a
U:b=9162392
goto a
V:b=9162316
goto a
W:b=9162267
goto a
n:if w==0{goto Y
}
if!(uint32(T)<=uint32(w)){b=9158142
goto a
}
Y:if w!=0{goto Z
}
ax=T
aa:if v!=0{goto ab
}
ay=S
ac:if 1073741824<uint64(base.I64_extend_i32_u(ax)*base.I64_extend_i32_u(ay)){goto ad
}
bx= *_i32(a,uint32(l1)+44)
if 999999999<uint32(bx-1){goto ae
}
by= *_i32(a,uint32(l1)+40)
if 999999999<uint32(by-1){goto af
}
U= *_i32(a,uint32(l1)+8)
if 2<uint32(U){goto ag
}
bz= *_i32(a,uint32(l1)+116)
if 2000000<uint32(bz){goto ah
}
az= *_i32(a,uint32(l1)+124)
if 63<uint32(az){goto ai
}
bA= *_i32(a,uint32(l1)+120)
if uint32(az)<uint32(bA){goto aj
}
aA= *_i32(a,uint32(d)+120)
if 1<uint32(aA){goto ak
}
V=int32(*_u8(a,uint32(d)+192))
if 3<uint32(V){goto al
}
bB=int32(*_u8(a,uint32(d)+193))
if 6<uint32(bB){goto am
}
bC= *_i32(a,uint32(d)+200)
if 1<bC{goto an
}
bD= *_i32(a,uint32(d)+204)
if 1<uint32(bD){goto ao
}
W= *_i32(a,uint32(l1))
if 2<uint32(W){goto ap
}
bE= *_i32(a,uint32(l1)+4)
if 64<uint32(bE){goto aq
}
X= *_i32(a,uint32(l1)+96)
if 3<uint32(X){goto ar
}
bF= *_i32(a,uint32(l1)+128)
if 100<uint32(bF){goto as
}
bG= *_i32(a,uint32(l1)+132)
if 100<uint32(bG){goto at
}
bH= *_i32(a,uint32(l1)+148)
if 100<uint32(bH){goto au
}
bI= *_i32(a,uint32(l1)+164)
if 1<uint32(bI){goto av
}
bJ= *_i32(a,uint32(l1)+60)
if 100<uint32(bJ){goto aw
}
x= *_i32(a,uint32(l1)+52)
if 3<uint32(x){goto ax
}
aB= *_i32(a,uint32(l1)+56)
if 48<uint32(aB){goto ay
}
if W!=2{goto o
}
if aB!=0{goto az
}
bK= *_i32(a,uint32(l1)+172)
if bK==0{goto o
}
b=9165563
goto a
Z:ax=w
goto aa
ab:ay=v
goto ac
ad:b=9165196
goto a
ae:b=9165475
goto a
af:b=9165519
goto a
ag:b=9164869
goto a
ah:b=9165432
goto a
ai:b=9162754
goto a
aj:b=9159059
goto a
ak:b=8767191
goto a
al:b=9164720
goto a
am:b=9164668
goto a
an:b=9164197
goto a
ao:b=9163766
goto a
ap:b=9161976
goto a
aq:b=9161379
goto a
ar:b=9161495
goto a
as:b=9165271
goto a
at:b=9165233
goto a
au:b=9165310
goto a
av:b=9161590
goto a
aw:b=9165353
goto a
ax:b=9161273
goto a
ay:b=9161330
goto a
o:Y= *_i32(a,uint32(d)+64)
if 47<uint32(Y){goto aA
}
Z= *_i32(a,uint32(d)+68)
if 47<uint32(Z){goto aB
}
if Z==0{goto p
}
aC=2
if uint32(Y)<=uint32(aC){goto aC
}
aD=Y
aD:if uint32(aD)<=uint32(Z){goto p
}
b=9165682
goto a
az:b=9165594
goto a
aA:b=9164816
goto a
aB:b=9164763
goto a
p:aa= *_i32(a,uint32(d)+72)
if 5<uint32(aa){goto aE
}
aE= *_i32(a,uint32(d)+76)
if 5<uint32(aE){goto aF
}
if uint32(aE)<uint32(aa){goto aG
}
bL= *_i32(a,uint32(l1)+64)
if 3<uint32(bL){goto aH
}
bM= *_i32(a,uint32(l1)+68)
aF=8
if uint32(aF)<uint32(bM-aF){goto aI
}
bN= *_i32(a,uint32(l1)+72)
aG=8
if uint32(aG)<uint32(bN-aG){goto aJ
}
bO= *_i32(a,uint32(l1)+76)
if 4<uint32(bO){goto aK
}
bP= *_i32(a,uint32(l1)+80)
aH=8
if uint32(aH)<uint32(bP-aH){goto aL
}
bQ= *_i32(a,uint32(l1)+84)
aI=8
if uint32(aI)<uint32(bQ-aI){goto aM
}
bR= *_i32(a,uint32(l1)+88)
if 62<uint32(bR-1){goto aN
}
bS= *_i32(a,uint32(l1)+92)
if 62<uint32(bS-1){goto aO
}
bT= *_i32(a,uint32(d)+268)
if 2<uint32(bT){goto aP
}
bU= *_i32(a,uint32(d)+264)
if 2<uint32(bU){goto aQ
}
bV= *_i32(a,uint32(d)+528)
if 1<uint32(bV){goto aR
}
bW= *_i32(a,uint32(d)+524)
if 1<uint32(bW){goto aS
}
bX= *_i32(a,uint32(d)+4)
if 1<uint32(bX){goto aT
}
bY= *_i32(a,uint32(d)+8)
if 2<uint32(bY){goto aU
}
aJ=9162042
aK= *_i32(a,uint32(d))
if aK<0{b=aJ
goto a
}
if W==1{goto aV
}
aL=9
aW:if uint32(aL)<uint32(aK){b=aJ
goto a
}
bZ= *_i32(a,uint32(d)+12)
if 6<uint32(bZ){goto aX
}
b0= *_i32(a,uint32(d)+240)
if 2<uint32(b0){goto aY
}
aM= *_i32(a,uint32(l1)+184)
if 1<uint32(aM){goto aZ
}
b1= *_i32(a,uint32(d)+244)
if 1<uint32(b1){goto a0
}
b2= *_i32(a,uint32(d)+92)
if 1<uint32(b2){goto a1
}
b3= *_i32(a,uint32(d)+28)
if 1<uint32(b3){goto a2
}
b4= *_i32(a,uint32(d)+32)
if 1<uint32(b4){goto a3
}
b5= *_i32(a,uint32(d)+36)
if 6<uint32(b5){goto a4
}
b6= *_i32(a,uint32(d)+40)
if 6<uint32(b6){goto a5
}
b7= *_i32(a,uint32(d)+44)
if 1<uint32(b7){goto a6
}
aN= *_i32(a,uint32(l1)+188)
if 1<uint32(aN){goto a7
}
if V==0{goto q
}
if aM==0{goto q
}
b=9467908
goto a
aC:aD=aC
goto aD
aE:b=9162668
goto a
aF:b=9162631
goto a
aG:b=8504267
goto a
aH:b=9164913
goto a
aI:b=9164593
goto a
aJ:b=9164515
goto a
aK:b=9161538
goto a
aL:b=9164358
goto a
aM:b=9164435
goto a
aN:b=9162820
goto a
aO:b=9162861
goto a
aP:b=9163510
goto a
aQ:b=9163388
goto a
aR:b=9163806
goto a
aS:b=9164018
goto a
aT:b=9164092
goto a
aU:b=9163471
goto a
aV:aL=12
goto aW
aX:b=9162464
goto a
aY:b=9161890
goto a
aZ:b=9164161
goto a
a0:b=9164052
goto a
a1:b=9163974
goto a
a2:b=9163848
goto a
a3:b=9163874
goto a
a4:b=9162530
goto a
a5:b=9162501
goto a
a6:b=9163944
goto a
a7:b=9164131
goto a
q:b8= *_i32(a,uint32(d)+16)
if 7<uint32(b8){goto a8
}
b9= *_i32(a,uint32(d)+20)
if 1<uint32(b9){goto a9
}
ca= *_i32(a,uint32(d)+56)
if 15<uint32(ca){goto ba
}
cb= *_i32(a,uint32(d)+60)
if 6<uint32(cb){goto bb
}
cc= *_i32(a,uint32(d)+104)
if 63<uint32(cc){goto bc
}
E= *_i32(a,uint32(l1)+32)
if 4<uint32(E-8){goto bd
}
aO= *_i32(a,uint32(l1)+36)
if 4<uint32(aO-8){goto be
}
if uint32(E)<uint32(aO){goto bf
}
cd= *_i32(a,uint32(d)+208)
if 2<uint32(cd){goto bg
}
if uint32(x)<2{goto r
}
ab= *_i32(a,uint32(l1)+104)
ac=base.I32_div_u_s(ab,int32(240))
aP= *_i32(a,uint32(l1)+100)
if aP==0{goto bh
}
if ac*240!=ab{goto bi
}
if uint32(ab)<480{goto bj
}
c4= *_f64(a,uint32(aP+ac*240-56))
if base.I32_trunc_sat_f64_s(base.F64_add(c4,float64(0.5)))==ac-1{goto r
}
b=8513686
goto a
a8:b=9162197
goto a
a9:b=9163899
goto a
ba:b=9162595
goto a
bb:b=9162562
goto a
bc:b=9162791
goto a
bd:b=9163298
goto a
be:b=9163349
goto a
bf:b=8822483
goto a
bg:b=9164962
goto a
r:ad= *_i32(a,uint32(d)+532)
if ad== -1{goto s
}
if x!=0{goto t
}
if ad==1{goto t
}
b=9489493
goto a
bh:b=9448101
goto a
bi:b=9448184
goto a
bj:b=9448833
goto a
s:if U==1{goto bk
}
if U==2{goto g
}
if uint32(E)<=10{goto g
}
bl:b=9413262
goto a
t:if x<=ad{goto s
}
b=9451091
goto a
g:aQ= *_i32(a,uint32(l1)+720)
if X==3{goto bm
}
if aQ==0{goto u
}
b=8686526
goto a
bn:if 10<uint32(E){goto bl
}
goto g
bk:if aN==0{goto bn
}
b=9426267
goto a
u:ce= *_i32(a,uint32(d)+212)
if 21<uint32(ce-1){goto bo
}
cf= *_i32(a,uint32(d)+216)
if 17<uint32(cf-1){goto bp
}
aR= *_i32(a,uint32(d)+220)
if 17<uint32(aR){goto bq
}
cg= *_i32(a,uint32(d)+228)
if 1<uint32(cg){goto br
}
aS= *_i32(a,uint32(d)+464)
if x|X==0{goto bs
}
if aS==0{goto v
}
b=9475399
goto a
bm:if uint32(aQ)<3{goto u
}
b=9163431
goto a
bo:b=9162905
goto a
bp:b=9161797
goto a
bq:b=9161642
goto a
br:b=9164326
goto a
v:ae= *_i32(a,uint32(d)+80)
if ae==8{goto bt
}
if ae&-4==4{goto bu
}
if 11<uint32(ae){goto bv
}
ch= *_i32(a,uint32(d)+100)
if 1<uint32(ch){goto bw
}
ci= *_i32(a,uint32(d)+176)
if 2<uint32(ci){goto bx
}
cj= *_i32(a,uint32(d)+256)
if 16<uint32(cj){goto by
}
if aA==0{goto w
}
if V!=0{goto bz
}
ck= *_i32(a,uint32(d)+188)
if ck==0{goto w
}
b=9489142
goto a
bs:if uint32(aS)<10001{goto v
}
b=9161164
goto a
bt:b=9457428
goto a
bu:b=9457555
goto a
bv:b=9163240
goto a
bw:b=9161422
goto a
bx:b=9161720
goto a
by:b=9162420
goto a
w:cl= *_i32(a,uint32(d)+316)
if 4<uint32(cl-3){goto bA
}
cm= *_i32(a,uint32(d)+320)
if 1<uint32(cm){goto bB
}
cn= *_i32(a,uint32(d)+428)
if 1<uint32(cn){goto bC
}
aT= *_i32(a,uint32(d)+432)
if 1<uint32(aT){goto bD
}
aU= *_i32(a,uint32(d)+436)
if 1<uint32(aU){goto bE
}
if aR!=0{goto x
}
if aT|aU==0{goto x
}
b=9480299
goto a
bz:b=9489203
goto a
bA:b=9162226
goto a
bB:b=9164277
goto a
bC:b=9164229
goto a
bD:b=9163726
goto a
bE:b=9163686
goto a
x:co= *_i32(a,uint32(d)+140)
if 3<uint32(co){goto bF
}
cp= *_i32(a,uint32(d)+508)
if 3<uint32(cp){goto bG
}
cq= *_i32(a,uint32(d)+512)
if 3<uint32(cq){goto bH
}
cr= *_i32(a,uint32(d)+516)
if 3<uint32(cr){goto bI
}
cs= *_i32(a,uint32(d)+520)
if 3<uint32(cs){goto bJ
}
aV= *_i32(a,uint32(d)+284)
if 124<uint32(aV-4){goto bK
}
aW= *_i32(a,uint32(d)+288)
if 124<uint32(aW-4){goto bL
}
if uint32(aW)<uint32(aV){goto bM
}
F=0
bN:if F!=32{goto bO
}
ct= *_i32(a,uint32(d)+196)
if 1000<uint32(ct){goto bP
}
cu= *_i32(a,uint32(d)+540)
if 3<uint32(cu){goto bQ
}
cv= *_i32(a,uint32(d)+544)
if 1<uint32(cv){goto bR
}
cw= *_i32(a,uint32(d)+548)
if 1<uint32(cw){goto bS
}
cx= *_i32(a,uint32(d)+124)
if 3<uint32(cx){goto bT
}
cy= *_i32(a,uint32(d)+560)
if 1<uint32(cy){goto bU
}
cz= *_i32(a,uint32(d)+564)
if 1<uint32(cz){goto bV
}
cA= *_i32(a,uint32(d)+572)
if 1<uint32(cA){goto bW
}
af= *_i32(a,uint32(d)+568)
if 6<uint32(af+1){goto bX
}
if af== -1{goto y
}
if aa<=af{goto y
}
b=8504418
goto a
bF:b=9162977
goto a
bG:b=9163161
goto a
bH:b=9163201
goto a
bI:b=9163087
goto a
bJ:b=9163124
goto a
bK:b=9162156
goto a
bL:b=9162115
goto a
bM:b=9160137
goto a
bO:o=int32(*_u8(a,uint32(F+(l0+1544))))
if o==31{goto z
}
if o==32{goto z
}
aX=28
aY=255
if base.B2i32(uint32(o)<uint32(aX))&base.B2i32(uint32((o-12)&aY)<254)&base.B2i32(o&250!=2)&base.B2i32(uint32((o-aX)&aY)<248)==0{b=9017900
goto a
}
z:F=F+1
goto bN
bP:b=9165394
goto a
bQ:b=9163018
goto a
bR:b=8767246
goto a
bS:b=8767367
goto a
bT:b=9163056
goto a
bU:b=8767287
goto a
bV:b=8767325
goto a
bW:b=8767217
goto a
bX:b=9162705
goto a
y:cB= *_i32(a,uint32(d)+576)
if uint32(cB-1)<2{p=0
goto X
}
b=9163545
goto a
bY:L= *_i32(a,uint32(ah)+232)
if L==0{O=G
goto e
}
a8= *_i32(a,uint32(L)+uint32(_consts[126]))
a9=a8+212
ba=s+ -52
if ba==0{goto bZ
}
*_i32(a,uint32(a9)+4)=1
*_i32(a,uint32(a9))=ba
bb=q
aj=G
bc=r
y=a8
ak=L
bd=J
be=H
al=L+243788
bf=K
am=I
bg=0
goto h
N:ah= *_i32(a,uint32(H))
cG= *_i32(a,uint32(ah)+208)
if cG<=q{goto bY
}
a4=2
ai= *_i32(a,uint32(ah+q<<(uint(a4)%32)))
a5= *_i32(a,uint32(ai)+uint32(_consts[126]))
a6=a5+212
a7=s+ -52
if a7!=0{*_i32(a,uint32(a6)+4)=a4
*_i32(a,uint32(a6))=a7
ag=1
r=a5
J=ai
K=ai+243788
a3=0
goto k
}
base.Wasm_trap_unreachable()
for{}
O: *_i32(a,uint32(r)+208)=0
N=r
goto i
bZ:base.Wasm_trap_unreachable()
for{}
L:bh=N+8
goto M
I:bi=int32(c5)
m.G0=c
bj= *_i32(a,uint32(bi+4))
an= *_i32(a,uint32(bi))
bk=s+ -52
bl= *_i32(a,uint32(an)+4)
if bl==0{goto A
}
if bk==0{goto A
}
cP= *_i32(a,uint32(an))
if cP==bk{goto b0
}
ao=0
b1:if ao!=0{goto b2
}
Fn14365(m,an,bj)
a=m.M
c0=m.ExcPending
if c0!=0{goto J
}
base.Wasm_trap_unreachable()
for{}
A:base.Wasm_trap_unreachable()
for{}
b0:ao=bl
goto b1
b2:cQ= *_i32(a,uint32(c)+60)
cR= *_i32(a,uint32(c)+56)
cS= *_i32(a,uint32(c)+52)
cT= *_i32(a,uint32(c)+48)
cU= *_i32(a,uint32(c)+44)
cV= *_i32(a,uint32(c)+40)
cW= *_i32(a,uint32(c)+36)
cX= *_i32(a,uint32(c)+32)
cY= *_i32(a,uint32(c)+28)
cZ= *_i32(a,uint32(c)+24)
ar=ao
g=cT
z=cQ
h=cW
i=cZ
j=cX
k=cU
u=cS
l=cY
n=cV
A=cR
P=bj
goto B
}
func Fn30179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,bF,b,N,ao,ap,aq,bG,ar,as,bH,at,au,c,av,r int32
var s,aw,ax,O,ay,az,bI,aA,bJ,aB,P,Q,aC,R,t,aD int32
var aE,aF,bK,S,aG,aH,aI,u,h,aJ,i,g,v,w,aK,aL int32
var aM,aN,T,U,aO,aP,aQ,V,x,bL,W,aR,aS,j,aT,aU int32
var aV,y,z,X,aW,aX,aY,aZ,a0,a1,Y,Z,A,aa,ab,ac int32
var B,a2,a3,ad,ae,a4,a5,a6,k,af,a7,a8,a9,ba,ag,bb int32
var l,C,n,D,E,o,p,ah,bc,ai,bM,bd,be,bf,bg,bh int32
var bi,F,bj,bk,aj,bl,bN,bm,bO,bn,G,bo,ak,bp,bP,al int32
var bq,br,H,I,J,K,L,q,bs,am,bt,bu,bv,bw,bx,an int32
var by,bz,bQ,bA,bB,bC,bD,bE,f int32
var d int64
e=0
bF=m.G0
b=bF-128
d=0
*_i64(a,uint32(b)+120)=d
*_i64(a,uint32(b)+112)=d
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
if e<l3{goto g
}
at=e
h:if at==l3{f=e
goto a
}
au=1
c=au<<(uint(l1)%32)
av=0
*_i32(a,uint32(b)+4)=av
r=av
s=au
i:aw=b- -64+r
ax= *_i32(a,uint32(aw+4))
if int32(1)<<(uint(s)%32)<ax{f=e
goto a
}
O=r+b
ay=8
az=O+ay
bI= *_i32(a,uint32(O+4))
*_i32(a,uint32(az))=bI+ax
aA= *_i32(a,uint32(aw+ay))
if int32(2)<<(uint(s)%32)<aA{f=e
goto a
}
bJ= *_i32(a,uint32(az))
*_i32(a,uint32(O+12))=bJ+aA
aB=r+8
if aB!=56{r=aB
s=s+2
goto i
}
if 0<l3{goto j
}
k:aF= *_i32(a,uint32(b)+60)
if aF==1{goto l
}
u=1
h=0
if l1<=h{aX=h
aY=h
aZ=u
a0=u
goto b
}
aJ=2
i=h
g=1
v=h
w=aJ
aK=u
aL=u
m:aM=aL<<1
aN=b- -64+g<<2
T= *_i32(a,uint32(aN))
U=aM-T
if U<0{f=e
goto a
}
if l0==0{y=i
z=v
goto c
}
if T<=0{y=i
z=v
goto c
}
aO=i+T
aP=w<<2
aQ=1
V=i
x=v
n:bL=int32(*_u16(a,uint32(l4+V<<1)))
W=l0+c<<(uint(aJ)%32)-aP+x<<2
aR=c
o: *_i32(a,uint32(W))=bL<<16|g&255
aS=aR-w
if 0<aS{W=W+(0-aP)
aR=aS
goto o
}
j=aQ<<(uint(g-aQ)%32)
p:if j&x!=0{j=int32(uint32(j)>>1)
goto p
}
aT=1
aU=(j-aT)&x+j
aV=V+aT
if aV!=aO{V=aV
x=aU
goto n
}
*_i32(a,uint32(aN))=0
y=aO
z=aU
c:X=aK+aM
aW=1
if l1!=g{i=y
g=g+aW
v=z
w=w<<(uint(aW)%32)
aK=X
aL=U
goto m
}
if l1<=14{aX=y
aY=z
aZ=X
a0=U
goto b
}
bA=c
bB=X
bC=aF
q:bD=1
if bB==bC<<(uint(bD)%32)-bD{goto r
}
bE=0
s:f=bE
a:return f
g:N=l2
ao=l3
t:ap= *_i32(a,uint32(N))
if 15<ap{f=e
goto a
}
aq=b- -64+ap<<2
bG= *_i32(a,uint32(aq))
ar=1
*_i32(a,uint32(aq))=bG+ar
as=ao-ar
if as!=0{N=N+4
ao=as
goto t
}
bH= *_i32(a,uint32(b)+64)
at=bH
goto h
j:P=l2
Q=0
u:aC= *_i32(a,uint32(P))
if aC<=0{goto d
}
R=b+aC<<2
t= *_i32(a,uint32(R))
if l4!=0{goto v
}
*_i32(a,uint32(R))=t+1
d:aE=Q+1
if l3!=aE{P=P+4
Q=aE
goto u
}
goto k
v:if!(l3<=t){aD=1
*_i32(a,uint32(R))=t+aD
*_u16(a,uint32(l4+t<<(uint(aD)%32)))=uint16(Q)
goto d
}
return 0
l:if l4==0{goto w
}
bK=int32(*_u16(a,uint32(l4)))
S=c<<2+l0-4
aG=int32(int64(c)+int64(int32(1)))
x: *_i32(a,uint32(S))=bK<<16
aH=1
aI=aG-aH
if aH<aI{S=S-4
aG=aI
goto x
}
return c
w:return c
b:a1=2
Y=aX
Z= -1
A=l1
aa=aY
ab=c
ac=c
B=a1
a2=aZ
a3=a0
ad=l0
ae=l1<<(uint(a1)%32)+b+68
y:a4=0
a5=1
a6=a3<<(uint(a5)%32)
k=A+a5
af=b- -64+k<<2
a7= *_i32(a,uint32(af))
a8=a6-a7
if a8<a4{f=a4
goto a
}
if 0<a7{goto z
}
bu=Y
bv=Z
bw=aa
bx=ab
an=ac
by=ad
A:bz=a2+a6
if k!=15{Y=bu
Z=bv
A=k
aa=bw
ab=bx
ac=an
B=B<<1
a2=bz
a3=a8
ad=by
ae=ae+4
goto y
}
bQ= *_i32(a,uint32(b)+60)
bA=an
bB=bz
bC=bQ
goto q
z:a9=1
ba=0-B<<2
ag=k-l1
bb=a9<<(uint(ag)%32)
l=Y
C=Z
n=aa
D=ab
E=ac
o=ad
B:p=n&(c-1)
if C!=p{goto C
}
if l0!=0{bn=C
G=D
bo=E
ak=o
goto e
}
H=l
I=C
J=D
K=E
L=o
f:q=a9<<(uint(A)%32)
D:if q&n!=0{q=int32(uint32(q)>>1)
goto D
}
bs= *_i32(a,uint32(af))
am=1
*_i32(a,uint32(af))=bs-am
bt=(q-am)&n+q
if am<bs{l=H
C=I
n=bt
D=J
E=K
o=L
goto B
}
bu=H
bv=I
bw=bt
bx=J
an=K
by=L
goto A
e:bp=2
bP=int32(*_u16(a,uint32(l4+l<<1)))
al=ba+ak+(G<<(uint(bp)%32)+int32(uint32(n)>>(uint(l1)%32))<<(uint(bp)%32))
bq=G
E: *_i32(a,uint32(al))=bP<<16|ag&255
br=bq-B
if 0<br{al=al+ba
bq=br
goto E
}
H=l+1
I=bn
J=G
K=bo
L=ak
goto f
F:aj=2
bl=l0+p<<(uint(aj)%32)
bN=l1+bj
*_u8(a,uint32(bl))=uint8(bN)
bm=o+D<<(uint(aj)%32)
bO=int32(uint32(bm-l0)>>(uint(aj)%32))-p
*_u16(a,uint32(bl)+2)=uint16(bO)
bn=p
G=F
bo=bk
ak=bm
goto e
C:if base.B2i32(A==14)==0{goto G
}
F=bb
bj=ag
H:bk=F+E
if l0!=0{goto F
}
H=l
I=p
J=F
K=bk
L=o
goto f
G:ah=ae
bc=bb
ai=k
I:bM= *_i32(a,uint32(ah))
bd=bc-bM
if bd<=0{goto J
}
be=1
bf=15
bg=ai+be
if bg!=bf{ah=ah+4
bc=bd<<(uint(be)%32)
ai=bg
goto I
}
bh=bf
K:bi=bh-l1
F=int32(1)<<(uint(bi)%32)
bj=bi
goto H
J:bh=ai
goto K
r:bE=bA
goto s
}
func Fn31589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bq,br,bs,b,d,at,G,bt,au,k,p,c,bu,H,bv,bw int32
var bx,by,bz,av,aw,bA,I,bB,bC,bD,bE,g,f,bF,l,z int32
var bG,J,ax,ay,K,L,az,aA,N,O,aB,aC,P,Q,aD,aE int32
var R,aF,aG,aH,aI,aJ,S,T,aK,aL,U,V,aM,aN,W,X int32
var aO,aP,Y,aQ,aR,Z,aS,aT,aa,aU,ab,aV,aW,ac,A,ad int32
var aX,n,ae,aY,aZ,bH,af,ag,a0,a1,bI,bJ,a2,ah,B,a3 int32
var a4,bK,ai,aj,a5,C,a6,ak,a7,al,a8,a9,am,ba,D,bb int32
var bL,bM,bc,bd,be,bf,an,ao,bg,E,bh,ap,bN,bO,bP,i int32
var bi,aq,e,h,ar,bQ,j,bj,bR,bS,o,bT,bU,q,bV,bW int32
var r,bX,bY,s,bZ,b0,t,b1,b2,u,b3,b4,v,b5,b6,w int32
var b7,b8,x,b9,ca,as,y,F,cb,bk,bl,bm,cc,bn,cd,ce int32
var bo,bp int32
_=bK
bq=m.G0
br=m.G4
if bq-br<65536{goto q
}
bs=m.G0
b=bs-112
m.G0=b
d=0
*_i32(a,uint32(b)+96)=d
*_i32(a,uint32(b)+92)=d
*_i32(a,uint32(b)+88)=d
*_i32(a,uint32(b)+84)=d
*_i32(a,uint32(b)+80)=d
*_i32(a,uint32(b)+76)=d
*_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+64)=d
*_i32(a,uint32(b)+60)=d
*_i32(a,uint32(l1)+16)=d
at=l2+10
G=Fn30786(m,l0,8,d,at,d,b+108)
a=m.M
bt=m.ExcPending
if bt!=0{goto d
}
*_i32(a,uint32(l1)+20)=G
au= *_i32(a,uint32(b)+108)
if au==0{goto r
}
bp=au
s:m.G0=b+112
return bp
q:base.Wasm_trap_unreachable()
for{}
d:return 0
r:if l2==0{o=G
goto k
}
k=G
p=0
t:c=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,l5,p)
a=m.M
bu=m.ExcPending
if bu!=0{goto d
}
if c==0{j=k
goto h
}
H=int32(*_u8(a,uint32(c)))
if H==0{j=k
goto h
}
bv=Fn37990(m,25828880,c)
a=m.M
if bv==0{goto u
}
bw=Fn37990(m,25828886,c)
a=m.M
if bw==0{goto v
}
bx=Fn37990(m,25828892,c)
a=m.M
if bx==0{goto w
}
by=Fn37990(m,25828901,c)
a=m.M
if by==0{goto x
}
bz=Fn37990(m,25828908,c)
a=m.M
if bz==0{goto y
}
av=109
if H!=av{I=av-H
goto l
}
aw=int32(*_u8(a,uint32(c)+1))
if aw!=117{goto z
}
bA=int32(*_u8(a,uint32(c)+2))
I=0-bA
l:if I==0{goto A
}
bB=Fn37990(m,25828918,c)
a=m.M
if bB==0{goto B
}
bC=Fn37990(m,25828933,c)
a=m.M
if bC==0{goto C
}
bD=Fn37990(m,25828939,c)
a=m.M
if bD==0{goto D
}
bE=Fn37990(m,25828952,c)
a=m.M
if bE!=0{goto m
}
g=b+12
f=b+60
b:bF= *_i32(a,uint32(f))
if bF!=0{goto m
}
*_i32(a,uint32(g))=p
*_i32(a,uint32(f))=1
m:l=int32(*_i8(a,uint32(c)))
if l!=117{goto e
}
z=int32(*_u8(a,uint32(c)+1))
if z!=110{goto c
}
bG=int32(*_u8(a,uint32(c)+2))
if bG!=105{goto c
}
J=int32(*_u8(a,uint32(c)+3))
if uint32((J-71)&255)<250{goto E
}
ax=J-55
F:ay=J-48
if 9<uint32(ay){goto G
}
K=ay
H:if 15<uint32(K){goto c
}
L=int32(*_u8(a,uint32(c)+4))
if uint32((L-71)&255)<250{goto I
}
az=L-55
J:aA=L-48
if 9<uint32(aA){goto K
}
N=aA
L:if 15<uint32(N){goto c
}
O=int32(*_u8(a,uint32(c)+5))
if uint32((O-71)&255)<250{goto M
}
aB=O-55
N:aC=O-48
if 9<uint32(aC){goto O
}
P=aC
P:if 15<uint32(P){goto c
}
Q=int32(*_u8(a,uint32(c)+6))
if uint32((Q-71)&255)<250{goto Q
}
aD=Q-55
R:aE=Q-48
if 9<uint32(aE){goto S
}
R=aE
T:if 15<uint32(R){goto c
}
aF=4
aG=R|(P|(K<<8|N<<(uint(aF)%32)))<<(uint(aF)%32)
aH=int32(*_u8(a,uint32(c+7)))
if aH==0{aq=aG
goto i
}
if aH!=46{goto c
}
e=aG| -2147483648
j:if e&2147483647!=0{goto U
}
ar=k
V:if l4==0{j=ar
goto h
}
m.T0[l4].(func(*base.Module,int32,int32))(m,l5,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto d
}
j=ar
h:bj=p+1
if l2!=bj{k=j
p=bj
goto t
}
bR= *_i32(a,uint32(b)+96)
if bR!=1{o=j
goto k
}
*_i32(a,uint32(j))=916
bS= *_i32(a,uint32(b)+48)
*_i32(a,uint32(j)+4)=bS
o=j+8
k:bT= *_i32(a,uint32(b)+92)
if bT==1{goto W
}
q=o
X:bV= *_i32(a,uint32(b)+88)
if bV==1{goto Y
}
r=q
Z:bX= *_i32(a,uint32(b)+84)
if bX==1{goto aa
}
s=r
ab:bZ= *_i32(a,uint32(b)+80)
if bZ==1{goto ac
}
t=s
ad:b1= *_i32(a,uint32(b)+76)
if b1==1{goto ae
}
u=t
af:b3= *_i32(a,uint32(b)+72)
if b3==1{goto ag
}
v=u
ah:b5= *_i32(a,uint32(b)+68)
if b5==1{goto ai
}
w=v
aj:b7= *_i32(a,uint32(b)+64)
if b7==1{goto ak
}
x=w
al:b9= *_i32(a,uint32(b)+60)
if b9==1{goto am
}
as=x
an:y= *_i32(a,uint32(l1)+20)
F=(as-y)>>3
if as==y{goto ao
}
if uint32(F)<uint32(int32(uint32(l2)>>1)){goto ap
}
bn=y
aq:Fn37972(m,bn,F,8,20282)
a=m.M
cd=m.ExcPending
if cd!=0{goto d
}
ce= *_i32(a,uint32(b)+108)
bo=ce
ar: *_i32(a,uint32(l1)+16)=F
bp=bo
goto s
u:g=b+48
f=b+96
goto b
v:g=b+44
f=b+92
goto b
w:g=b+40
f=b+88
goto b
x:g=b+36
f=b+84
goto b
y:g=b+32
f=b+80
goto b
z:I=117-aw
goto l
A:g=b+28
f=b+76
goto b
B:g=b+24
f=b+72
goto b
C:g=b+20
f=b+68
goto b
D:g=b+16
f=b- -64
goto b
as:e=A| -2147483648
goto j
i:e=aq
goto j
e:n=0
ae=l
at:aY=ae&255
if aY==0{goto n
}
if aY==46{goto n
}
aZ=1
bH=int32(*_u8(a,uint32(c+n+aZ)))
n=n+aZ
ae=bH
goto at
c:if uint32((z-71)&255)<250{goto au
}
aI=z-55
av:aJ=z-48
if 9<uint32(aJ){goto aw
}
S=aJ
ax:if 15<uint32(S){goto e
}
T=int32(*_u8(a,uint32(c)+2))
if uint32((T-71)&255)<250{goto ay
}
aK=T-55
az:aL=T-48
if 9<uint32(aL){goto aA
}
U=aL
aB:if 15<uint32(U){goto e
}
V=int32(*_u8(a,uint32(c)+3))
if uint32((V-71)&255)<250{goto aC
}
aM=V-55
aD:aN=V-48
if 9<uint32(aN){goto aE
}
W=aN
aF:if 15<uint32(W){goto e
}
X=int32(*_u8(a,uint32(c)+4))
if uint32((X-71)&255)<250{goto aG
}
aO=X-55
aH:aP=X-48
if 9<uint32(aP){goto aI
}
Y=aP
aJ:if 15<uint32(Y){goto e
}
aQ=4
aR=Y|(W|(S<<8|U<<(uint(aQ)%32)))<<(uint(aQ)%32)
Z=int32(*_u8(a,uint32(c)+5))
if uint32((Z-71)&255)<250{goto aK
}
aS=Z-55
aL:aT=Z-48
if 9<uint32(aT){goto aM
}
aa=aT
aN:if 15<uint32(aa){A=aR
ad=c+5
goto o
}
aU=aa|aR<<4
ab=int32(*_u8(a,uint32(c)+6))
if uint32((ab-71)&255)<250{goto aO
}
aV=ab-55
aP:aW=ab-48
if 9<uint32(aW){goto aQ
}
ac=aW
aR:if 15<uint32(ac){A=aU
ad=c+6
goto o
}
A=ac|aU<<4
ad=c+7
o:aX=int32(*_u8(a,uint32(ad)))
if aX==0{aq=A
goto i
}
if aX==46{goto as
}
goto e
E:ax=16
goto F
G:K=ax
goto H
I:az=16
goto J
K:N=az
goto L
M:aB=16
goto N
O:P=aB
goto P
Q:aD=16
goto R
S:R=aD
goto T
au:aI=16
goto av
aw:S=aI
goto ax
ay:aK=16
goto az
aA:U=aK
goto aB
aC:aM=16
goto aD
aE:W=aM
goto aF
aG:aO=16
goto aH
aI:Y=aO
goto aJ
aK:aS=16
goto aL
aM:aa=aS
goto aN
aO:aV=16
goto aP
aQ:ac=aV
goto aR
aS:if n==0{goto aT
}
af=52
ag=0
aU:a0=af+ag
a1=a0& -2
bI=int32(*_u8(a,uint32(a1)+uint32(_consts[127])))
bJ=int32(*_u8(a,uint32(a1)+uint32(_consts[128])))
a2=bI<<8|bJ
ah=int32(*_u8(a,uint32(a2)+uint32(_consts[129])))
B=ah&127
if B==l{goto aV
}
a3=1
a4=int32(uint32(a0)>>(uint(a3)%32))
bK=base.B2i32(B<l)
if B<l{goto aW
}
ai=ag
aX:if B<l{goto aY
}
aj=a4
aZ:if ai<aj{af=aj
ag=ai
goto aU
}
i=0
f:if ae&255==46{goto a0
}
bi=i
a1:aq=bi
goto i
n:goto aS
aT:e=0
goto j
aV:a5=a2+25772800
if n!=1{goto a2
}
E=a5
bh=ah
a3:ap=0
if base.I32_extend8_s(bh)<ap{i=ap
goto f
}
bN=int32(*_i8(a,uint32(E)+1))
if 0<=bN{i=ap
goto f
}
bO=int32(*_u8(a,uint32(E)+3))
bP=int32(*_u8(a,uint32(E)+2))
i=bO|bP<<8
goto f
aW:ai=a4+a3
goto aX
aY:aj=af
goto aZ
a2:C=a5
a6=ah
ak=c+1
a4:a7=int32(*_u8(a,uint32(C)+1))
al=a7&127
a8=int32(*_u8(a,uint32(ak)))
a9=base.I32_extend8_s(a7)
if base.I32_extend8_s(a6)<0{goto a5
}
am=0
if al==am{i=am
goto f
}
if 0<=a9{goto a6
}
ba=4
a7:D=C+ba
bb=al+1
a8:bL=int32(*_u8(a,uint32(D+1)))
bM=int32(*_u8(a,uint32(D)))
bc=bL|bM<<8
bd=int32(*_u8(a,uint32(bc)+uint32(_consts[129])))
if bd&127==a8&255{goto a9
}
be=1
bf=bb-be
if be<bf{D=D+2
bb=bf
goto a8
}
i=am
goto f
ba:E=an
bh=ao
goto a3
p:bg=ak+1
if c+n!=bg{C=an
a6=ao
ak=bg
goto a4
}
goto ba
bb:i=0
goto f
a5:if a8&255!=al{goto bb
}
an=C+1
ao=a9
goto p
a6:ba=2
goto a7
a9:an=bc+25772800
ao=bd
goto p
a0:bi=i| -2147483648
goto a1
U:if e<=915{goto bc
}
switch e-937{case 0:goto bd
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto g
case 19:goto be
default:}
switch e-8725{case 0:goto bf
case 1,2,3:goto g
case 4:goto bg
default:}
if e==916{h=b+96
goto a
}
g: *_i32(a,uint32(k)+4)=p
*_i32(a,uint32(k))=e
ar=k+8
goto V
a: *_i32(a,uint32(h))=2
goto g
bh:h=b+60
goto a
bi:h=b- -64
goto a
bj:h=b+68
goto a
bg:h=b+72
goto a
be:h=b+76
goto a
bk:if e!=713{goto g
}
h=b+80
goto a
bl:h=b+84
goto a
bc:switch e-160{case 0:goto bj
case 1,2,3,4,5,6,7,8,9,10,11,12:goto g
case 13:goto bl
default:}
switch e-538{case 0:goto bi
case 1:goto bh
default:goto bk
}
bf:h=b+88
goto a
bd:h=b+92
goto a
W: *_i32(a,uint32(o))=937
bU= *_i32(a,uint32(b)+44)
*_i32(a,uint32(o)+4)=bU
q=o+8
goto X
Y: *_i32(a,uint32(q))=8725
bW= *_i32(a,uint32(b)+40)
*_i32(a,uint32(q)+4)=bW
r=q+8
goto Z
aa: *_i32(a,uint32(r))=173
bY= *_i32(a,uint32(b)+36)
*_i32(a,uint32(r)+4)=bY
s=r+8
goto ab
ac: *_i32(a,uint32(s))=713
b0= *_i32(a,uint32(b)+32)
*_i32(a,uint32(s)+4)=b0
t=s+8
goto ad
ae: *_i32(a,uint32(t))=956
b2= *_i32(a,uint32(b)+28)
*_i32(a,uint32(t)+4)=b2
u=t+8
goto af
ag: *_i32(a,uint32(u))=8729
b4= *_i32(a,uint32(b)+24)
*_i32(a,uint32(u)+4)=b4
v=u+8
goto ah
ai: *_i32(a,uint32(v))=160
b6= *_i32(a,uint32(b)+20)
*_i32(a,uint32(v)+4)=b6
w=v+8
goto aj
ak: *_i32(a,uint32(w))=538
b8= *_i32(a,uint32(b)+16)
*_i32(a,uint32(w)+4)=b8
x=w+8
goto al
am: *_i32(a,uint32(x))=539
ca= *_i32(a,uint32(b)+12)
*_i32(a,uint32(x)+4)=ca
as=x+8
goto an
ao:Fn30730(m,l0,y)
a=m.M
cb=m.ExcPending
if cb!=0{goto d
}
*_i32(a,uint32(l1)+20)=0
bk= *_i32(a,uint32(b)+108)
if bk!=0{goto bm
}
bl=163
bn:bo=bl
goto ar
bm:bl=bk
goto bn
ap:bm=Fn30786(m,l0,8,at,F,y,b+108)
a=m.M
cc=m.ExcPending
if cc!=0{goto d
}
*_i32(a,uint32(l1)+20)=bm
*_i32(a,uint32(b)+108)=0
bn=bm
goto aq
}
func Fn32635(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,ai,h,d,e,aj,ak,al,o,t,am,I,an,ao,ap,u int32
var aq,J,ar,as,at,au,K,av,p,v,aw,L,ax,ay,az,aA int32
var aB,aC,aD,N,aE,aF,aG,aH,b,aI,O,aJ,aK,aL,aM,aN int32
var aO,i,aP,c,aQ,aR,f,aS,aT,g,aU,aV,B,aW,aX,aY int32
var aZ,a0,P,a1,l,a2,a3,a4,Q,q,R,w,C,a5,D,a6 int32
var x,r,j,S,T,U,n,E,V,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,W,X,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var F,bs,bt,bu,bv,Y,bw,Z,bx,by,bz,aa,ab,s,ac,y int32
var ad,bA,bB,bC,ae,bD,bE,bF,bG,bH,bI,bJ,af,ag,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,k,bV,ah,bW,bX,bY,bZ int32
var b0,b1,b2,b3,z,b4,b5 int32
var G,H int64
_,_,_,_,_,_,_,_,_,_,_,_=as,aC,bc,be,bi,bk,bo,bF,bH,bL,bN,bR
A=0
ai=m.G0
h=ai-272
m.G0=h
d=h+140
*_i64(a,uint32(d)+124)=20
*_u8(a,uint32(d))=uint8(A)
e=h+8
*_i64(a,uint32(e)+124)=20
aj=0
*_u8(a,uint32(e))=uint8(aj)
ak= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(l0)+252)
switch al{case 0,3:goto o
case 1,4:goto p
case 2:I=0
goto i
case 5,6:goto q
case 7,8:goto r
default:}
c:base.Wasm_trap_unreachable()
for{}
s:an=int32(*_u8(a,uint32(l0)+29))
ao= *_i32(a,uint32(l0)+256)
ap=int32(*_u8(a,uint32(l0)+28))
u=l0+264
Fn32683(m,ak,1,I,an,ao,ap,0,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
J=l0+8
ar=int32(*_u8(a,uint32(l0)+20))
as=Fn32356(m,u,d,0,J,ar,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+16)
K=0
av= *_i32(a,uint32(l0)+24)
p= *_i32(a,uint32(l0)+252)
switch av{case 0,3:goto t
case 1,4:goto u
case 2:L=K
goto j
case 5,6:goto v
case 7,8:goto w
default:}
d:base.Wasm_trap_unreachable()
for{}
i:goto s
e:am=int32(*_u8(a,uint32(t+o)))
I=am
goto i
r:if 4<=uint32(o){goto c
}
t=25859088
goto e
q:if 4<=uint32(o){goto c
}
t=25859084
goto e
p:if 4<=uint32(o){goto c
}
t=25859080
goto e
o:if 4<=uint32(o){goto c
}
t=25859076
goto e
a:return 0
x:ax=int32(*_u8(a,uint32(l0)+29))
ay= *_i32(a,uint32(l0)+256)
az=int32(*_u8(a,uint32(l0)+28))
Fn32683(m,au,K,L,ax,ay,az,0,u)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(l0)+20))
aC=Fn32356(m,u,e,0,J,aB,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
N= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(N))
aF= *_i32(a,uint32(aE)+20)
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,N)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto y
}
k=Fn34278(m,284)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if k==0{z=A
goto g
}
ah= *_i32(a,uint32(l0)+16)
bW= *_i32(a,uint32(ah))
bX= *_i32(a,uint32(bW)+40)
bY=m.T0[bX].(func(*base.Module,int32)int32)(m,ah)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(k))=25857664
b0=int32(*_u8(a,uint32(l0)+12))
Fn32070(m,k+4,d)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn32070(m,k+136,e)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_u8(a,uint32(k)+269)=uint8(b0)
b3=bY^1
*_u8(a,uint32(k)+268)=uint8(b3)
*_i32(a,uint32(k+272))=0
z=k
g:Fn32069(m,e)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn32069(m,d)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
m.G0=h+272
return z
j:goto x
f:aw=int32(*_u8(a,uint32(v+p)))
L=aw
goto j
w:if 4<=uint32(p){goto d
}
v=25859088
goto f
v:if 4<=uint32(p){goto d
}
v=25859084
goto f
u:if 4<=uint32(p){goto d
}
v=25859080
goto f
t:if 4<=uint32(p){goto d
}
v=25859076
goto f
y:b=Fn34278(m,716)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if b==0{z=A
goto g
}
O= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(O))
aK= *_i32(a,uint32(aJ)+40)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,O)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=aL^1
aO=int32(*_u8(a,uint32(l0)+12))
i= *_i32(a,uint32(l0)+32)
aP=m.G0
c=aP-304
m.G0=c
*_i32(a,uint32(b))=25857664
Fn32070(m,b+4,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn32070(m,b+136,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_u8(a,uint32(b)+269)=uint8(aO)
*_u8(a,uint32(b)+268)=uint8(aN)
*_i32(a,uint32(b+272))=0
*_i32(a,uint32(b))=25857568
f=b+284
G=0
*_i64(a,uint32(f)+24)=G
aS=0
*_u8(a,uint32(f)+20)=uint8(aS)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=G
*_i64(a,uint32(f)+40)=G
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=b+336
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
aT=2
*_u16(a,uint32(b)+440)=uint16(aT)
*_i32(a,uint32(b)+436)=26254004
g=b+500
H=0
*_i64(a,uint32(g)+24)=H
aU=0
*_u8(a,uint32(g)+20)=uint8(aU)
*_i64(a,uint32(g)+12)=4294967321
*_i64(a,uint32(g)+32)=H
*_i64(a,uint32(g)+40)=H
*_i64(a,uint32(g)+48)=4785074604081152
*_i32(a,uint32(g)+8)=b+552
*_i32(a,uint32(g)+4)=26253776
*_i32(a,uint32(g))=26253720
aV=2
*_u16(a,uint32(b)+656)=uint16(aV)
*_i32(a,uint32(b)+652)=26254004
B=b+436
aW= *_i32(a,uint32(d)+128)
if aW<=0{goto k
}
aX= *_i32(a,uint32(d)+128)
aY= *_i32(a,uint32(d)+124)
aZ= *_i32(a,uint32(d)+84)
a0=int32(*_u8(a,uint32(d)))
if a0!=0{goto z
}
P=h+224
A:a1=int32(*_u8(a,uint32(aX+(aY+P)-1)))
if a1!=39{goto k
}
l= *_i32(a,uint32(d)+128)
if l==0{E= -1
goto l
}
a2= *_i32(a,uint32(d)+124)
a3= *_i32(a,uint32(d)+4)
a4=int32(*_u8(a,uint32(d)))
if a4!=0{goto B
}
Q=h+144
C:q=a2<<1+Q
R=1
w=l-R
C=int32(*_u16(a,uint32(q+w<<(uint(R)%32))))
if l<2{x=C
r=w
goto m
}
if C&64512!=56320{x=C
r=w
goto m
}
a5=int32(*_u16(a,uint32(q+l<<1-4)))
if a5&64512==55296{goto D
}
D=w
E:a6=int32(*_u16(a,uint32(q+D<<1)))
x=a6
r=D
m:j=x&65535
if x&63488!=55296{n=j
goto b
}
if j&1024==0{goto F
}
if r<=0{n=j
goto b
}
U=int32(*_u16(a,uint32(q+r<<1-2)))
if U&64512!=55296{n=j
goto b
}
n=j+U<<10-56613888
b:E=n
l:V=0
Fn32592(m,c+152,i,V,V,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn35425(m,c+152,E)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto G
}
Fn35412(m,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn35503(m,B)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
H:bo=Fn35414(m,c+152)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
I:F=b+652
bs= *_i32(a,uint32(e)+128)
if bs<=0{goto n
}
bt= *_i32(a,uint32(e)+124)
bu= *_i32(a,uint32(e)+84)
bv=int32(*_u8(a,uint32(e)))
if bv!=0{goto J
}
Y=h+92
K:bw=int32(*_u8(a,uint32(bt+Y)))
if bw!=39{goto n
}
Z= *_i32(a,uint32(e)+128)
if Z!=0{goto L
}
ad= -1
M:Fn32592(m,c+152,i,0,1,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn35425(m,c+152,ad)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto N
}
Fn35412(m,g)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn35503(m,F)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
O:bR=Fn35414(m,c+152)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
P:m.G0=c+304
z=b
goto g
k:Fn35412(m,f)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn35503(m,B)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto I
z:P=aZ
goto A
B:Q=a3
goto C
D:D=l-2
goto E
F:S=r+1
if S==l{n=j
goto b
}
T=int32(*_u16(a,uint32(q+S<<1)))
if T&64512!=56320{n=j
goto b
}
E=j<<10+T-56613888
goto l
G:Fn32592(m,c,i,1,0,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn35410(m,f,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn35414(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn35455(m,f)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l1))
if 0<bg{goto Q
}
W=i+2360
R:X=Fn35514(m,c,W)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn35529(m,B,X)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn35521(m,X)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto H
Q:W=i+1860
goto R
n:Fn35412(m,g)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn35503(m,F)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto P
J:Y=bu
goto K
L:bx= *_i32(a,uint32(e)+124)
by= *_i32(a,uint32(e)+4)
bz=int32(*_u8(a,uint32(e)))
if bz!=0{goto S
}
aa=h+12
T:ab=bx<<1+aa
s=int32(*_u16(a,uint32(ab)))
if Z==1{y=s
goto h
}
if s&64512!=55296{y=s
goto h
}
ac=int32(*_u16(a,uint32(ab)+2))
if ac&64512!=56320{y=s
goto h
}
y=s<<10+ac-56613888
h:ad=y
goto M
S:aa=by
goto T
N:ae=1
Fn32592(m,c,i,ae,ae,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn35410(m,g,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn35414(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35455(m,g)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l1))
if 0<bJ{goto U
}
af=i+2168
V:ag=Fn35514(m,c,af)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn35529(m,F,ag)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn35521(m,ag)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto O
U:af=i+1860
goto V
}
func Fn33490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ao,bT,b,bU,bV,ap,aq,F,g,f,G,ar,as,bW,at,H int32
var au,av,h,aw,I,bX,ax,J,bY,ay,j,az,aA,K,aB,bZ int32
var L,aC,aD,aE,N,aF,k,b0,aG,aH,l,n,b1,aI,aJ,aK int32
var o,d,b2,aL,b3,aM,p,q,O,b4,aN,P,b5,aO,r,aP int32
var aQ,Q,aR,b6,R,aS,aT,aU,S,aV,s,b7,aW,aX,t,u int32
var b8,b9,ca,aY,cb,cc,v,cd,aZ,a0,a1,T,a2,a3,a4,U int32
var a5,ce,a6,a7,a8,cf,cg,a9,ch,ci,ba,cj,bb,bc,ck,cl int32
var V,cm,W,bd,cn,be,bf,X,w,co,bg,bh,cp,bi,cq,cr int32
var cs,x,bj,ct,cu,cv,e,Y,cw,Z,bk,cx,y,cy,aa,z int32
var ab,bl,bm,bn,A,cz,bo,cA,cB,bp,bq,cC,br,bs,bt,cD int32
var ac,bu,bv,bw,bx,ad,cE,by,bz,bA,bB,ae,bC,af,cF,i int32
var cG,ag,cH,cI,cJ,B,bD,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,c,C,bE,ah,cV,cW,bF,ai,cX,cY,bG,aj,cZ,c0 int32
var bH,ak,c1,c2,bI,c3,al,bJ,c4,bK,c5,bL,bM,bN,bO,am int32
var D,bP,c6,c7,c8,bQ,an,c9,da,db,dc,bR,E,bS,dd,de int32
var df,dg,dh,di,dj,dk int32
var dl int64
_,_,_,_,_,_,_,_,_,_,_,_=b8,cf,ck,cr,cA,cM,cQ,cT,db,df,dh,dj
ao=0
bT=m.G0
b=bT-352
m.G0=b
bU=int32(*_u8(a,uint32(l2)+4))
if bU&1!=0{goto e
}
bV= *_i32(a,uint32(l4))
if 0<bV{goto e
}
ap=2
*_u16(a,uint32(b)+292)=uint16(ap)
aq=26254004
*_i32(a,uint32(b)+288)=aq
*_u16(a,uint32(b)+228)=uint16(ap)
*_i32(a,uint32(b)+224)=aq
F=b+48|8
g=ao
f=ao
q:G=int32(*_i16(a,uint32(l2)+4))
ar=G>>5
as=59
if g<0{goto r
}
at= *_i32(a,uint32(l2)+8)
if G<0{goto s
}
H=ar
t:if g<H{goto u
}
au=H
v:av=at
h=au
w:if G<0{goto x
}
aw=ar
y:I=aw-h
bX= *_i32(a,uint32(l2)+16)
ax=int32(*_u16(a,uint32(l2)+4))
if ax&2!=0{goto z
}
J=bX
A:bY= *_i32(a,uint32(l2)+8)
ay=base.I32_extend16_s(ax)
if ay<0{goto B
}
j=ay>>5
C:if h<j{goto D
}
az=j
E:aA=0
if aA<=h{goto F
}
K=aA
G:aB=0
bZ=m.G0
L=bZ-16
m.G0=L
*_u16(a,uint32(L)+14)=uint16(as)
aC=j-K
if I<aC{goto H
}
aD=aC
I:aE=0
if aE<=I{goto J
}
N=aE
K:if N<=0{l=aB
goto f
}
aF=N<<1
k=J+K<<1
L:b0=int32(*_u16(a,uint32(k)))
if as==b0{goto M
}
aG=2
aH=aF-aG
if aH!=0{aF=aH
k=k+aG
goto L
}
l=aB
f:m.G0=L+16
if l!=0{goto N
}
n= -1
O:if n== -1{goto P
}
aK=n
Q:o=aK-g
d=Fn35519(m,b+160,l2,g,o)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aL=61
b3= *_i32(a,uint32(b)+168)
aM=int32(*_i16(a,uint32(b)+164))
if aM<0{goto R
}
p=aM>>5
S:q=p&(p>>31)
O=p-q
b4= *_i32(a,uint32(d)+16)
aN=int32(*_u16(a,uint32(d)+4))
if aN&2!=0{goto T
}
P=b4
U:b5= *_i32(a,uint32(d)+8)
aO=base.I32_extend16_s(aN)
if aO<0{goto V
}
r=aO>>5
W:if q<r{goto X
}
aP=r
Y:aQ=0
if aQ<=q{goto Z
}
Q=aQ
aa:aR=0
b6=m.G0
R=b6-16
m.G0=R
*_u16(a,uint32(R)+14)=uint16(aL)
aS=r-Q
if O<aS{goto ab
}
aT=aS
ac:aU=0
if aU<=O{goto ad
}
S=aU
ae:if S<=0{t=aR
goto g
}
aV=S<<1
s=P+Q<<1
af:b7=int32(*_u16(a,uint32(s)))
if aL==b7{goto ag
}
aW=2
aX=aV-aW
if aX!=0{aV=aX
s=s+aW
goto af
}
t=aR
g:m.G0=R+16
if t!=0{goto ah
}
u= -1
ai:if u== -1{goto aj
}
aY=b+288
cb=int32(*_u8(a,uint32(aY)+4))
if cb&1!=0{goto ak
}
al:v=int32(*_i16(a,uint32(b)+164))
if u<= -2{goto am
}
aZ=u+1
a0= *_i32(a,uint32(b)+168)
a1=v>>5
if v<0{goto an
}
T=a1
ao:if aZ<T{goto ap
}
a2=T
aq:a3=a1
a4=a0
U=a2
ar:a5=0
ce= *_i32(a,uint32(b)+296)
a6=int32(*_i16(a,uint32(b)+292))
if a6<a5{goto as
}
a7=a6>>5
at:if v<0{goto au
}
a8=a3
av:cf=Fn35558(m,b+288,a5,a7,d,U,a8-U)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
a9=b+224
ch=int32(*_u8(a,uint32(a9)+4))
if ch&1!=0{goto aw
}
ax:ba=0
cj= *_i32(a,uint32(b)+232)
bb=int32(*_i16(a,uint32(b)+228))
if bb<ba{goto ay
}
bc=bb>>5
az:ck=Fn35558(m,b+224,ba,bc,d,0,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aA:V=b+288
cm= *_i32(a,uint32(V)+16)
W=int32(*_i16(a,uint32(V)+4))
if W&2!=0{goto aB
}
bd=cm
aC:cn= *_i32(a,uint32(V)+8)
if W<0{goto aD
}
be=W>>5
aE:bf=Fn35782(m,bd,be)
a=m.M
if uint32(bf)<=1{goto aF
}
X=bf
aG:if f!=0{goto aH
}
bi=Fn34278(m,12)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if bi!=0{e=bi
goto h
}
*_i32(a,uint32(l4))=7
cr=Fn35521(m,d)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
c:dh=Fn35521(m,b+224)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj=Fn35521(m,b+288)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
e:m.G0=b+352
return
i:df=Fn35521(m,d)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto c
aI:E=C
aJ:bS= *_i32(a,uint32(E)+8)
Fn33486(m,E)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn33742(m,E)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if bS!=0{E=bS
goto aJ
}
goto c
r:bW= *_i32(a,uint32(l2)+8)
av=bW
h=0
goto w
s:H=at
goto t
u:au=g
goto v
x:aw=av
goto y
z:J=l2+6
goto A
B:j=bY
goto C
D:az=h
goto E
F:K=az
goto G
H:aD=I
goto I
J:N=aD
goto K
M:l=k
goto f
N:n=(l-J)>>1
goto O
P:b1= *_i32(a,uint32(l2)+8)
aI=int32(*_i16(a,uint32(l2)+4))
if aI<0{goto aK
}
aJ=aI>>5
aL:aK=aJ
goto Q
aK:aJ=b1
goto aL
a:return
R:p=b3
goto S
T:P=d+6
goto U
V:r=b5
goto W
X:aP=q
goto Y
Z:Q=aP
goto aa
ab:aT=O
goto ac
ad:S=aT
goto ae
ag:t=s
goto g
ah:u=(t-P)>>1
goto ai
aj:b8=Fn35515(m,b+288,d,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn35503(m,b+224)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto aA
ak:cc=2
*_u16(a,uint32(aY)+4)=uint16(cc)
goto al
am:cd= *_i32(a,uint32(b)+168)
a3=v>>5
a4=cd
U=0
goto ar
an:T=a0
goto ao
ap:a2=aZ
goto aq
as:a7=ce
goto at
au:a8=a4
goto av
aw:ci=2
*_u16(a,uint32(a9)+4)=uint16(ci)
goto ax
ay:bc=cj
goto az
aB:bd=b+294
goto aC
aD:be=cn
goto aE
aF:X=1
goto aG
j:bE=int32(*_u16(a,uint32(b)+228))
if bE&1!=0{goto aM
}
c3= *_i32(a,uint32(b)+232)
al=base.I32_extend16_s(bE)
if al<0{goto aN
}
bJ=al>>5
aO:if bJ!=0{goto aP
}
bL=65535
aQ:bM=bL&65535
if uint32(bM)<=127{goto aR
}
am=38
aS:if am==38{goto aT
}
c8= *_i32(a,uint32(l0)+344)
bQ=c8+am<<2
an= *_i32(a,uint32(bQ))
if c==an{goto b
}
if an!=0{goto aU
}
k: *_i32(a,uint32(bQ))=c
if c!=0{da= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=da+1
}
b:db=Fn35521(m,d)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
bR=n+1
if bR!=0{g=bR
f=C
goto q
}
goto aI
h:Y=0
*_i32(a,uint32(e)+8)=Y
*_i64(a,uint32(e))=0
cw=int32(*(*uint8)(unsafe.Add(a,_consts[130])))
*_u8(a,uint32(b)+56)=uint8(cw)
dl= *(*int64)(unsafe.Add(a,_consts[131]))
*_i64(a,uint32(b)+48)=dl
Z=b+288
bk=92
cx=m.G0
y=cx-16
m.G0=y
if F==0{goto aV
}
cy= *_i32(a,uint32(Z)+8)
aa=int32(*_i16(a,uint32(Z)+4))
if aa<0{goto aW
}
z=aa>>5
aX:if Y<z{goto aY
}
ab=z
aZ:bl=z-ab
if o<bl{goto a0
}
bm=bl
a1:bn=0
if bn<=o{goto a2
}
A=bn
a3:if A<=bk{goto a4
}
a5: *_i32(a,uint32(y)+12)=0
cA=Fn35781(m,F,bk,A,y+12)
a=m.M
aV:m.G0=y+16
cB=int32(*_u8(a,uint32(l1)+4))
switch cB{case 0:bp=9844351
goto l
case 1:goto a6
case 2:goto a7
default:}
base.Wasm_trap_unreachable()
for{}
a8:cv= *_i32(a,uint32(w))
c=cv
C=f
goto j
a9: *_i32(a,uint32(l4))=7
x=f
ba:bj= *_i32(a,uint32(x)+8)
Fn33486(m,x)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn33742(m,x)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if bj!=0{x=bj
goto ba
}
goto i
aH:w=f
bb:co= *_i32(a,uint32(w)+4)
if co==X{goto a8
}
bg= *_i32(a,uint32(w)+8)
if bg!=0{w=bg
goto bb
}
bh=Fn34278(m,12)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if bh==0{goto a9
}
e=bh
goto h
aW:z=cy
goto aX
aY:ab=Y
goto aZ
a0:bm=o
goto a1
a2:A=bm
goto a3
a4:cz= *_i32(a,uint32(Z)+16)
if aa&2!=0{goto bc
}
bo=cz
bd:Fn35272(m,ab<<1+bo,F,A)
a=m.M
goto a5
bc:bo=b+294
goto bd
m:cC=int32(*_u8(a,uint32(l1)+4))
switch cC{case 0:br=9844351
goto n
case 1:goto be
case 2:goto bf
default:}
base.Wasm_trap_unreachable()
for{}
l:bq=bp
goto m
a6:bp=l1+5
goto l
a7:bq=l1+5
goto m
o:bt=9844351
cD=int32(*_u8(a,uint32(l1)+4))
switch cD{case 0:ae=bt
goto d
case 1:goto bg
case 2:goto bh
default:}
base.Wasm_trap_unreachable()
for{}
n:bs=br
goto o
be:br=l1+14
goto n
bf:bs=l1+23
goto o
p:af=Fn34401(m,b+12,bq,bs,bC,b+48)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(e)+8)=f
*_i32(a,uint32(e)+4)=X
i=Fn33491(m,af,l4)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ag= *_i32(a,uint32(e))
if i==ag{goto bi
}
if ag!=0{goto bj
}
bk: *_i32(a,uint32(e))=i
if i!=0{cI= *_i32(a,uint32(i)+8)
*_i32(a,uint32(i)+8)=cI+1
}
bi:cJ= *_i32(a,uint32(l4))
if 0<cJ{goto bl
}
cS= *_i32(a,uint32(e))
cT=Fn34397(m,af)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
c=cS
C=e
goto j
d:bC=ae
goto p
bg:bA=int32(*_u8(a,uint32(l1)+18))
if bA!=0{goto bm
}
bB=9844351
bn:ae=bB
goto d
bh:ac= *_i32(a,uint32(l1)+28)
bu= *_i32(a,uint32(ac)+12)
if bu==0{ae=bt
goto d
}
bv= *_i32(a,uint32(ac)+8)
if bv!=0{goto bo
}
bw=9844351
bx= *_i32(a,uint32(ac)+4)
if bx!=0{goto bp
}
ad=bw
bq:cE=int32(*_u8(a,uint32(ad)))
if cE==64{goto br
}
by=ad
bs:bz=by
bt:bC=bz+bu
goto p
bo:bz=bv
goto bt
bp:ad=bx
goto bq
br:by=bw
goto bs
bm:bB=l1+bA+19
goto bn
bj:Fn34825(m,ag)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto bk
bl:if f!=0{goto bu
}
bv:cM=Fn34397(m,af)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn33486(m,e)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn33742(m,e)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=Fn35521(m,d)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto c
bu:B=f
bw:bD= *_i32(a,uint32(B)+8)
Fn33486(m,B)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn33742(m,B)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if bD!=0{B=bD
goto bw
}
goto bv
aM:switch l3{case 0,2:goto bx
case 1:default:goto b
}
by:aj= -40
bz:cZ= *_i32(a,uint32(l0)+344)
c0= *_i32(a,uint32(aj)+uint32(_consts[132]))
bH=cZ+c0<<2
ak= *_i32(a,uint32(bH))
if c==ak{goto bA
}
if ak!=0{goto bB
}
bC: *_i32(a,uint32(bH))=c
if c!=0{c2= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=c2+1
}
bA:bI=aj+4
if bI!=0{aj=bI
goto bz
}
goto b
bx:ah= -64
bD:cV= *_i32(a,uint32(l0)+344)
cW= *_i32(a,uint32(ah)+uint32(_consts[133]))
bF=cV+cW<<2
ai= *_i32(a,uint32(bF))
if c==ai{goto bE
}
if ai!=0{goto bF
}
bG: *_i32(a,uint32(bF))=c
if c!=0{cY= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=cY+1
}
bE:bG=ah+4
if bG!=0{ah=bG
goto bD
}
if l3==0{goto b
}
goto by
bF:Fn34825(m,ai)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto bG
bB:Fn34825(m,ak)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto bC
aN:bJ=c3
goto aO
aP:c4= *_i32(a,uint32(b)+240)
if al&2!=0{goto bH
}
bK=c4
bI:c5=int32(*_u16(a,uint32(bK)))
bL=c5
goto aQ
bH:bK=b+230
goto bI
aR:bN=int32(*_u8(a,uint32(bM)+uint32(_consts[134])))
if bN==255{goto bJ
}
bO=bN
bK:am=base.I32_extend8_s(bO)
goto aS
bJ:bO=38
goto bK
aT: *_i32(a,uint32(l4))=3
D=C
bL:bP= *_i32(a,uint32(D)+8)
Fn33486(m,D)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn33742(m,D)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if bP!=0{D=bP
goto bL
}
goto i
aU:Fn34825(m,an)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto k
goto k
}
func Fn33609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32,l5 int32)int32{a:=m.M
var aj,b,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,q,aG,aH,z,aI,aJ,j,aK int32
var aL,A,aM,B,C,D,aN,aO,aP,d,c,E,F,aQ,aR,G int32
var aS,H,f,aT,r,aU,k,I,J,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,K,L,a3,a4,N,g,O,s,a5,l,P,Q,a6,a7,a8 int32
var a9,ba,bb,bc,bd,R,S,be,bf,bg,bh,T,bi,U,V,bj int32
var bk,bl,bm,bn,h,bo,bp,W,bq,br,bs,bt,bu,bv,X,bw int32
var bx,i,Y,t,by,n,Z,aa,bz,bA,bB,bC,bD,bE,bF,ab int32
var bG,bH,bI,bJ,bK,bL,e,bM,bN,bO,bP,o,bQ,u,bR,v int32
var bS,ac,ad,bT,ae,af,bU,w,bV,ag,ah,bW,x,bX,y,bY int32
var p,bZ,b0,ai int32
_,_,_,_,_,_,_,_,_,_,_,_,_=aE,aN,aX,aZ,a3,a8,ba,be,bj,bl,bC,bM,bO
aj=m.G0
b=aj-16
m.G0=b
if l5!=0{goto h
}
i:switch l1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
default:case 17:goto o
case 18:goto p
case 19:goto q
}
c:bF=int32(*_u16(a,uint32(l4)+4))
if 31<uint32(bF){goto d
}
ab=0
*_i32(a,uint32(b)+12)=ab
bG= *_i32(a,uint32(l2))
bH= *_i32(a,uint32(bG)+24)
m.T0[bH].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l2,l3,ab,b+8,b+4,b+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+12)
if 0<bJ{goto d
}
bK= *_i32(a,uint32(b)+4)
bL= *_i32(a,uint32(b)+8)
e=bK+bL
switch l1{case 0,1,3,5:goto r
case 2,4,6:goto s
case 7:goto t
case 8:goto u
case 9:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 13:goto z
case 14:goto A
case 15:goto B
case 16:goto C
default:}
b:if l5==0{goto d
}
b0= *_i32(a,uint32(b)+4)
if b0!=0{goto D
}
ai=1
E: *_i32(a,uint32(l5))=ai
d:m.G0=b+16
return l4
h: *_i32(a,uint32(l5))=0
goto i
j:bn=m.G0
h=bn-80
m.G0=h
*_i32(a,uint32(h)+76)=0
Fn35368(m,28248920)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+120)
if bp==0{goto F
}
G:bs= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,bs)
a=m.M
bt= *_i32(a,uint32(h)+76)
if 0<bt{goto H
}
bv= *_i32(a,uint32(l0)+120)
X=Fn34197(m,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if X==0{goto I
}
*_i32(a,uint32(h)+8)=X
i=h+12
Y=8
*_u16(a,uint32(i)+4)=uint16(Y)
*_i32(a,uint32(i))=26254004
t= *_i32(a,uint32(h+Y))
if t==0{goto J
}
n=Fn35766(m,t)
a=m.M
Z=int32(*_u16(a,uint32(i)+4))
if n<=1023{goto K
}
*_i32(a,uint32(i)+8)=n
aa=Z| -32
L: *_i32(a,uint32(i)+16)=t
*_u16(a,uint32(i)+4)=uint16(aa)
*_i32(a,uint32(i)+12)=n+1
M:bz= *_i32(a,uint32(bv)+4)
bA= *_i32(a,uint32(bz))
Fn33644(m,bA,i,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn35521(m,i)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+4)=bE
e:m.G0=h+80
goto c
q:aP=m.G0
d=aP-400
m.G0=d
c=d+80
E=d+144
F=0
*_u16(a,uint32(c)+4)=uint16(F)
*_i32(a,uint32(c))=26254004
if E==F{goto N
}
aR=0
*_i32(a,uint32(c)+16)=E
*_u16(a,uint32(c)+4)=uint16(aR)
*_i32(a,uint32(c)+12)=128
O:G=Fn34197(m,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if G!=0{goto P
}
Q:a2= *_i32(a,uint32(c)+8)
K=int32(*_i16(a,uint32(c)+4))
if K<0{goto R
}
L=K>>5
S:if 0<L{goto T
}
*_i32(a,uint32(d)+8)=25885760
N= *_i32(a,uint32(l0)+116)
g=d+16
O=8
*_u16(a,uint32(g)+4)=uint16(O)
*_i32(a,uint32(g))=26254004
s= *_i32(a,uint32(d+O))
if s==0{goto U
}
l=Fn35766(m,s)
a=m.M
P=int32(*_u16(a,uint32(g)+4))
if l<=1023{goto V
}
*_i32(a,uint32(g)+8)=l
Q=P| -32
W: *_i32(a,uint32(g)+16)=s
*_u16(a,uint32(g)+4)=uint16(Q)
*_i32(a,uint32(g)+12)=l+1
X:a6= *_i32(a,uint32(N))
a7= *_i32(a,uint32(a6)+44)
a8=m.T0[a7].(func(*base.Module,int32,int32,int32)int32)(m,N,g,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn35521(m,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d))=bc
bd= *_i32(a,uint32(c)+8)
R=int32(*_i16(a,uint32(c)+4))
if R<0{goto Y
}
S=R>>5
Z:if 0<S{goto aa
}
bg=int32(*_u8(a,uint32(l4)+4))
if bg&1!=0{goto ab
}
ac:T=0
bi= *_i32(a,uint32(l4)+8)
U=int32(*_i16(a,uint32(l4)+4))
if U<T{goto ad
}
V=U>>5
ae:bj=Fn35518(m,l4,T,V,25885792,0,-1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f:bl=Fn35521(m,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
m.G0=d+400
goto d
p:q=0
aG=Fn15043(m,l2,25885348,25866540,q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{j=q
goto g
}
z= *_i32(a,uint32(l2)+116)
if z==0{j=q
goto g
}
aI=Fn34205(m,z)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
j=aI
g:aK=int32(*_u8(a,uint32(l4)+4))
if aK&1!=0{goto af
}
ag:A=0
aM= *_i32(a,uint32(l4)+8)
B=int32(*_i16(a,uint32(l4)+4))
if B<A{goto ah
}
C=B>>5
ai:if j!=0{goto aj
}
D=25885704
ak:aN=Fn35518(m,l4,A,C,D,0,-1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto d
o:aE=Fn35527(m,l4,l2+4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
n:Fn33610(m,l0,l2,16,32,l3,l4,l5)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
m:Fn33610(m,l0,l2,2,4,l3,l4,l5)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
l: *_i32(a,uint32(b)+12)=0
Fn35368(m,28248920)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+120)
if au==0{goto al
}
am:ax= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,ax)
a=m.M
ay= *_i32(a,uint32(b)+12)
if 0<ay{goto an
}
aA= *_i32(a,uint32(l0)+120)
Fn33653(m,aA,l2,4,l3,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
k: *_i32(a,uint32(b)+12)=0
Fn35368(m,28248920)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+120)
if al==0{goto ao
}
ap:ao= *(*int32)(unsafe.Add(a,_consts[135]))
Fn37808(m,ao)
a=m.M
ap= *_i32(a,uint32(b)+12)
if 0<ap{goto aq
}
ar= *_i32(a,uint32(l0)+120)
Fn33653(m,ar,l2,2,l3,l4)
a=m.M
as=m.ExcPending
if as==0{goto c
}
a:return 0
ao:am=Fn33648(m,l0+76,b+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0)+120)=am
goto ap
aq:Fn35503(m,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
al:av=Fn33648(m,l0+76,b+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+120)=av
goto am
an:Fn35503(m,l4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
af:aL=2
*_u16(a,uint32(l4)+4)=uint16(aL)
goto ag
ah:C=aM
goto ai
aj:D=j
goto ak
N:aQ=2
*_u16(a,uint32(c)+4)=uint16(aQ)
goto O
P: *_i32(a,uint32(d)+12)=G
H= *_i32(a,uint32(l0)+116)
f=d+16
aT=8
*_u16(a,uint32(f)+4)=uint16(aT)
*_i32(a,uint32(f))=26254004
r= *_i32(a,uint32(d+12))
if r==0{goto ar
}
k=Fn35766(m,r)
a=m.M
I=int32(*_u16(a,uint32(f)+4))
if k<=1023{goto as
}
*_i32(a,uint32(f)+8)=k
J=I| -32
at: *_i32(a,uint32(f)+16)=r
*_u16(a,uint32(f)+4)=uint16(J)
*_i32(a,uint32(f)+12)=k+1
au:aV= *_i32(a,uint32(H))
aW= *_i32(a,uint32(aV)+44)
aX=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,H,f,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35521(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+4)=a1
goto Q
ar:aU=2
*_u16(a,uint32(f)+4)=uint16(aU)
goto au
as:J=I&31|k<<5
goto at
R:L=a2
goto S
T:a3=Fn35515(m,l4,c,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto f
U:a5=2
*_u16(a,uint32(g)+4)=uint16(a5)
goto X
V:Q=P&31|l<<5
goto W
Y:S=bd
goto Z
aa:be=Fn35515(m,l4,c,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto f
ab:bh=2
*_u16(a,uint32(l4)+4)=uint16(bh)
goto ac
ad:V=bi
goto ae
F:W=76
bq=Fn33648(m,l0+W,h+W)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l0)+120)=bq
goto G
H:Fn35503(m,l4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto e
I:Fn35503(m,l4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto e
J:by=2
*_u16(a,uint32(i)+4)=uint16(by)
goto M
K:aa=Z&31|n<<5
goto L
C:p=0
Fn33612(m,e,p,p,p,p,l4,b+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
B:y=0
Fn33612(m,e,y,1,y,y,l4,b+12)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
y:x=0
Fn33612(m,e,1,x,x,x,l4,b+12)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
x:ag=1
ah=0
Fn33612(m,e,ag,ag,ah,ah,l4,b+12)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
A:w=0
Fn33612(m,e,w,w,w,1,l4,b+12)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
z:ae=0
af=1
Fn33612(m,e,ae,af,ae,af,l4,b+12)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
w:ac=1
ad=0
Fn33612(m,e,ac,ad,ad,ac,l4,b+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
v:v=1
Fn33612(m,e,v,v,0,v,l4,b+12)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
u:u=1
Fn33612(m,e,u,0,u,u,l4,b+12)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
t:o=1
Fn33612(m,e,o,o,o,o,l4,b+12)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto b
s:bO=Fn33611(m,l0,e,1,l4,b+12)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
r:bM=Fn33611(m,l0,e,0,l4,b+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
D:ai=2
goto E
}
func Fn34892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ac,N,O,ad,a1,ae,af,ag,u,l,ah,n,o,ai,c,p int32
var a2,aj,a3,a4,a5,v,a6,ak,w,al,am,a7,g,an,ao,a8 int32
var ap,a9,aq,h,d,q,r,P,x,Q,ar,as,at,R,au,y int32
var av,aw,S,ax,z,ay,az,A,aA,aB,T,aC,aD,U,B,aE int32
var V,C,D,E,e,s,aF,aG,b,f,i,F,j,aH,W,aI int32
var aJ,aK,aL,X,G,aM,aN,Y,aO,H,aP,aQ,I,aR,Z,aa int32
var aS,aT,ab,ba,aU,bb,bc,bd,J,be,aV,K,aW,aX,bf,k int32
var aY,aZ,bg,a0,bh,L,t int32
ac=0
switch l4&10-1{case 0,2,3,4,5,6,8:goto k
case 1:goto l
case 7:goto m
case 9:goto n
default:}
if l3<l1{goto o
}
N=l0
O=l2
ad=l1+1
p:a1=int32(*_u16(a,uint32(N)))
*_u16(a,uint32(O))=uint16(a1)
ae=2
af=1
ag=ad-af
if af<ag{N=N+ae
O=O+ae
ad=ag
goto p
}
return l1
q: *_i32(a,uint32(l5))=15
return l1
o: *_i32(a,uint32(l5))=15
return l1
n:C=l0
D=l1
E=l3
e=ac
r:s=int32(*_u16(a,uint32(C)))
if s&64512!=55296{b=s
f=1
goto a
}
aF=1
if D==aF{b=s
f=aF
goto a
}
aG=int32(*_u16(a,uint32(C)+2))
if aG&64512!=56320{b=s
f=1
goto a
}
b=s<<10+aG-56613888
f=2
a:i=D-f
F=C+f<<1
if b&-4==8204{L=E
t=e
goto b
}
switch b-8234{case 0,1,2,3,4,60,61,62,63:L=E
t=e
goto b
default:}
j=E-f
if j<0{goto s
}
if uint32(b)<=55295{goto t
}
if uint32(b)<=65535{goto u
}
if 1114111<uint32(b){J=3796
goto c
}
bc=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[136])))
bd=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bc<<1)+uint32(_consts[137])))
J=b&31+bd<<2
c:be=int32(*_i16(a,uint32(J<<1)+uint32(_consts[137])))
aV=be>>13
if aV== -4{goto v
}
k=b+aV
f:if uint32(k)<=65535{goto w
}
aZ=l2+e<<1
bg=int32(uint32(k)>>10)-10304
*_u16(a,uint32(aZ))=uint16(bg)
a0=2
bh=k&1023|56320
*_u16(a,uint32(aZ+a0))=uint16(bh)
L=j
t=e+a0
b:if 0<i{C=F
D=i
E=L
e=t
goto r
}
return t
k:base.Wasm_trap_unreachable()
for{}
m:h=l0+2
d=l1
q=l2
r=l3
x:P=int32(*_u16(a,uint32(h-2)))
if P&65532==8204{U=q
B=r
goto g
}
switch P&65535-8234{case 0,1,2,3,4,60,61,62,63:U=q
B=r
goto g
default:}
x=r-1
if r<=0{goto y
}
*_u16(a,uint32(q))=uint16(P)
U=q+2
B=x
g:aE=1
if aE<d{h=h+2
d=d-aE
q=U
r=B
goto x
}
V=B
h:return l3-V
l:if l3<l1{goto q
}
u=0
l=ac
z:ah=1
n=u+ah
o=int32(*_u16(a,uint32(l0+u<<(uint(ah)%32))))
if o&64512!=55296{c=o
p=n
goto d
}
if l1==n{c=o
p=n
goto d
}
ai=int32(*_u16(a,uint32(l0+n<<1)))
if ai&64512!=56320{c=o
p=n
goto d
}
c=o<<10+ai-56613888
p=u+2
d:if uint32(c)<=55295{goto A
}
if uint32(c)<=65535{goto B
}
if 1114111<uint32(c){v=3796
goto e
}
a4=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[136])))
a5=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+a4<<1)+uint32(_consts[137])))
v=c&31+a5<<2
e:a6=int32(*_i16(a,uint32(v<<1)+uint32(_consts[137])))
ak=a6>>13
if ak== -4{goto C
}
g=c+ak
i:if uint32(g)<=65535{goto D
}
ao=l2+l<<1
a8=int32(uint32(g)>>10)-10304
*_u16(a,uint32(ao))=uint16(a8)
ap=2
a9=g&1023|56320
*_u16(a,uint32(ao+ap))=uint16(a9)
aq=l+ap
E:if p<l1{u=p
l=aq
goto z
}
return l1
A:a2=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[137])))
v=c&31+a2<<2
goto e
B:if uint32(c)<56320{goto F
}
aj=0
G:a3=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+aj)+uint32(_consts[137])))
v=c&31+a3<<2
goto e
F:aj=640
goto G
C:w= -156
H:al= *_i32(a,uint32(w)+uint32(_consts[138]))
am=al&2097151
if am==c{goto I
}
if am<=c{goto J
}
K:g=c
goto i
I:a7= *_i32(a,uint32(int32(uint32(al)>>19)&8188)+uint32(_consts[139]))
g=a7&2097151
goto i
J:if w!=0{w=w+4
goto H
}
goto K
D:an=1
*_u16(a,uint32(l2+l<<(uint(an)%32)))=uint16(g)
aq=l+an
goto E
y: *_i32(a,uint32(l5))=15
if d<2{goto L
}
if d&1!=0{goto M
}
Q=int32(*_u16(a,uint32(h)))
ar=65535
as=65532
at=h+2
R=x-base.B2i32(uint32((Q-8239)&ar)<65531)&base.B2i32(uint32((Q-8298)&ar)<uint32(as))&base.B2i32(Q&as!=8204)
au=d-1
N:if d==2{V=R
goto h
}
y=at
av=au+2
aw=R
O:S=int32(*_u16(a,uint32(y)))
ax=8239
z=65535
ay=65531
az=8298
A=65532
aA=8204
aB=2
T=int32(*_u16(a,uint32(y+aB)))
aC=aw-base.B2i32(uint32((S-ax)&z)<uint32(ay))&base.B2i32(uint32((S-az)&z)<uint32(A))&base.B2i32(S&A!=aA)-base.B2i32(uint32((T-ax)&z)<uint32(ay))&base.B2i32(uint32((T-az)&z)<uint32(A))&base.B2i32(T&A!=aA)
aD=av-aB
if 3<aD{y=y+4
av=aD
aw=aC
goto O
}
V=aC
goto h
L:return l3-x
M:at=h
R=x
au=d
goto N
s: *_i32(a,uint32(l5))=15
if i<=0{ab=j
goto j
}
aH=1
if i&aH!=0{goto P
}
aK=F
aL=i
X=j
Q:if f+aH==D{ab=X
goto j
}
G=aK
aM=aL+2
aN=X
R:Y=int32(*_u16(a,uint32(G)))
aO=8239
H=65535
aP=65531
aQ=8298
I=65532
aR=8204
Z=2
aa=int32(*_u16(a,uint32(G+Z)))
aS=aN-base.B2i32(uint32((Y-aO)&H)<uint32(aP))&base.B2i32(uint32((Y-aQ)&H)<uint32(I))&base.B2i32(Y&I!=aR)-base.B2i32(uint32((aa-aO)&H)<uint32(aP))&base.B2i32(uint32((aa-aQ)&H)<uint32(I))&base.B2i32(aa&I!=aR)
aT=aM-Z
if Z<aT{G=G+4
aM=aT
aN=aS
goto R
}
ab=aS
j:return l3-ab
P:W=int32(*_u16(a,uint32(F)))
aI=65535
aJ=65532
aK=F+2
aL=i-1
X=j-base.B2i32(uint32((W-8239)&aI)<65531)&base.B2i32(uint32((W-8298)&aI)<uint32(aJ))&base.B2i32(W&aJ!=8204)
goto Q
t:ba=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[137])))
J=b&31+ba<<2
goto c
u:if uint32(b)<56320{goto S
}
aU=0
T:bb=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[137])))
J=b&31+bb<<2
goto c
S:aU=640
goto T
v:K= -156
U:aW= *_i32(a,uint32(K)+uint32(_consts[138]))
aX=aW&2097151
if aX==b{goto V
}
if aX<=b{goto W
}
X:k=b
goto f
V:bf= *_i32(a,uint32(int32(uint32(aW)>>19)&8188)+uint32(_consts[139]))
k=bf&2097151
goto f
W:if K!=0{K=K+4
goto U
}
goto X
w:aY=1
*_u16(a,uint32(l2+e<<(uint(aY)%32)))=uint16(k)
L=j
t=e+aY
goto b
}
func Fn35386(m*base.Module,l0 int32)int32{a:=m.M
var aa,cy,o,cz,cA,cB,p,aZ,a0,cC,a1,a2,cD,i,cE,a3 int32
var a4,j,b,a5,cF,a6,ab,ac,a7,cG,a8,a9,ba,bb,cH,bc int32
var bd,be,ad,bf,bg,bh,ae,af,bi,cI,bj,bk,bl,E,ag,bm int32
var ah,bn,F,ai,aj,bo,bp,ak,al,bq,cJ,br,bs,bt,G,am int32
var an,bu,bv,bw,bx,by,ao,bz,H,cK,bA,bB,c,ap,aq,bC int32
var bD,ar,as,bE,cL,bF,bG,bH,at,I,bI,cM,q,d,cN,J int32
var cO,bJ,bK,K,k,bL,L,au,cP,cQ,cR,bM,av,r,aw,e int32
var f,ax,N,s,bN,ay,az,t,bO,bP,bQ,bR,aA,aB,aC,O int32
var aD,aE,P,Q,bS,bT,R,u,aF,bU,v,w,aG,g,bV,cS int32
var bW,bX,cT,bY,cU,S,l,aH,bZ,cV,b0,aI,b1,b2,b3,aJ int32
var aK,b4,cW,b5,aL,b6,b7,aM,aN,b8,cX,b9,ca,cb,x,y int32
var T,U,V,cY,W,aO,cc,z,A,aP,h,cd,cZ,ce,cf,c0 int32
var cg,c1,X,n,aQ,ch,c2,ci,aR,cj,ck,cl,aS,aT,cm,c3 int32
var cn,aU,co,cp,aV,aW,cq,c4,cr,cs,ct,B,C,Y,Z,cu int32
var D,cv,cw,cx,c5,aX,aY int32
aa=0
cy=m.G0
o=cy-176
m.G0=o
cz= *(*int32)(unsafe.Add(a,_consts[140]))
if cz!=0{aX=1
aY=o
goto d
}
cA=Fn35373(m,l0)
a=m.M
cB=m.ExcPending
if cB!=0{goto c
}
if cA==0{aX=0
aY=o
goto d
}
p= -18
n:aZ=int32(*_u8(a,uint32(p)+uint32(_consts[141])))
a0=int32(uint32(aZ)>>3)&28
cC= *_i32(a,uint32(a0)+uint32(_consts[142]))
*_i32(a,uint32(a0)+uint32(_consts[142]))=int32(int64(cC)|int64(int32(1)<<(uint(aZ)%32)))
if p!=0{goto o
}
i= *(*int32)(unsafe.Add(a,_consts[143]))
cE= *_i32(a,uint32(i)+12)
a3=i+cE
a4= *_i32(a,uint32(a3))
if a4!=0{goto p
}
bB=aa
c=o
q:ap=bB
aq=aa
r:bC= *_i32(a,uint32(aq<<2)+uint32(_consts[144]))
bD=int32(*_u8(a,uint32(bC)))
if bD==0{goto s
}
ar=9
as=bD
t:bE=int32(uint32(as)>>3)&28
cL= *_i32(a,uint32(bE)+uint32(_consts[142]))
bF=1
*_i32(a,uint32(bE)+uint32(_consts[142]))=int32(int64(cL)|int64(bF<<(uint(as)%32)))
bG=ar+bF
bH=int32(*_u8(a,uint32(ar+bC-8)))
if bH!=0{ar=bG
as=bH
goto t
}
at=bG
u:if ap<at{goto v
}
I=ap
w:bI=aq+1
if bI!=33{ap=I
aq=bI
goto r
}
cM= *_i32(a,uint32(i))
q=int32(*_u16(a,uint32(i)+16))
d=Fn34278(m,q)
a=m.M
cN=m.ExcPending
if cN!=0{goto c
}
if d==0{goto e
}
if q==0{goto e
}
base.MemoryFill(m,d,int32(0),q)
e:J= *(*int32)(unsafe.Add(a,_consts[143]))
cO= *_i32(a,uint32(J)+4)
bJ=J+cO
bK=int32(*_u16(a,uint32(bJ)))
if bK!=0{goto x
}
cx=I
y:if d!=0{goto z
}
f: *(*int32)(unsafe.Add(a,_consts[140]))=cx
aX=1
aY=c
d:m.G0=aY+176
return aX
c:return 0
o:a1=int32(*_u8(a,uint32(p)+uint32(_consts[145])))
a2=int32(uint32(a1)>>3)&28
cD= *_i32(a,uint32(a2)+uint32(_consts[142]))
*_i32(a,uint32(a2)+uint32(_consts[142]))=int32(int64(cD)|int64(int32(1)<<(uint(a1)%32)))
p=p+2
goto n
p:j=aa
b=a3+4
a5=a4
A:cF=int32(*_u8(a,uint32(b)+8))
switch cF{case 0:goto B
case 1:goto C
default:H=j
}
g:cK=int32(*_u16(a,uint32(b)+10))
bA=a5-1
if bA!=0{j=H
b=b+cK
a5=bA
goto A
}
bB=H
c=o
goto q
C:be=b+12
ad=int32(*_u8(a,uint32(b)+9))
bf=ad<<1
bg=be+bf
bh=int32(*_u8(a,uint32(bg)))
if bh==0{goto D
}
ae=bh
af=0
E:bi=int32(uint32(ae)>>3)&28
cI= *_i32(a,uint32(bi)+uint32(_consts[142]))
bj=1
*_i32(a,uint32(bi)+uint32(_consts[142]))=int32(int64(cI)|int64(bj<<(uint(ae)%32)))
bk=af+bj
bl=int32(*_u8(a,uint32(af+(bf+b+13))))
if bl!=0{ae=bl
af=bk
goto E
}
E=bk
F:if ad!=0{goto G
}
ao=E
H:if j<ao{goto I
}
bz=j
J:H=bz
goto g
B:a6=int32(*_u8(a,uint32(b)+12))
if a6==0{goto K
}
ab=0
ac=a6
L:a7=int32(uint32(ac)>>3)&28
cG= *_i32(a,uint32(a7)+uint32(_consts[142]))
a8=1
*_i32(a,uint32(a7)+uint32(_consts[142]))=int32(int64(cG)|int64(a8<<(uint(ac)%32)))
a9=ab+a8
ba=int32(*_u8(a,uint32(ab+(b+13))))
if ba!=0{ab=a9
ac=ba
goto L
}
bb=a9
M:cH=int32(*_u8(a,uint32(b)+9))
bc=bb+cH
if j<bc{goto N
}
bd=j
O:H=bd
goto g
K:bb=0
goto M
N:bd=bc
goto O
D:E=0
goto F
G:ag=bg+E+1
bm=E
ah=0
P:bn=int32(*_u16(a,uint32(be+ah<<1)))
if bn==0{goto Q
}
F=ag
ai=bn
aj=0
R:bo=0
bp=int32(*_u8(a,uint32(F)))
if bp!=0{goto S
}
G=bo
T:if aj<G{goto U
}
am=aj
V:an=1
bu=G+F+an
if an<ai{F=bu
ai=ai-an
aj=am
goto R
}
bv=bu
bw=am
W:bx=bm+bw
by=ah+1
if by!=ad{ag=bv
bm=bx
ah=by
goto P
}
ao=bx
goto H
Q:bv=ag
bw=0
goto W
S:ak=bo
al=bp
X:bq=int32(uint32(al)>>3)&28
cJ= *_i32(a,uint32(bq)+uint32(_consts[142]))
br=1
*_i32(a,uint32(bq)+uint32(_consts[142]))=int32(int64(cJ)|int64(br<<(uint(al)%32)))
bs=ak+br
bt=int32(*_u8(a,uint32(ak+(F+1))))
if bt!=0{ak=bs
al=bt
goto X
}
G=bs
goto T
U:am=G
goto V
I:bz=ao
goto J
s:at=9
goto u
v:I=at
goto w
x:K=i+18
k=cM+i
bL=I
L=bJ+2
au=bK
Y:cP=int32(*_u16(a,uint32(L)+4))
cQ= *_i32(a,uint32(J)+8)
cR=int32(*_u16(a,uint32(L)+2))
bM=16
av=0
r=av
aw=cP+(J+cQ+cR<<(uint(bM)%32))
e=c+96
f=c+bM
ax=av
N=av
Z:s=int32(*_u8(a,uint32(aw)))
if 12<=uint32(ax&65535){goto aa
}
if 191<uint32(s&255){goto ab
}
ay=int32(uint32(s&240)>>4)
ac: *_u16(a,uint32(f))=uint16(ay)
*_u16(a,uint32(e))=uint16(r)
az=r+ay
t=s&15
if 11<uint32(t){goto ad
}
*_u16(a,uint32(f)+2)=uint16(t)
*_u16(a,uint32(e)+2)=uint16(az)
bP=4
aA=az+t
aB=f+bP
aC=t
O=N+2
aD=e+bP
h:aE=aw+1
if uint32(O&65535)<32{r=aA
aw=aE
e=aD
f=aB
ax=aC
N=O
goto Z
}
P=0
Q=bL
ae:bS=int32(*_u16(a,uint32(c+96+P)))
*_i32(a,uint32(c)+12)=aE+bS
bT=int32(*_u16(a,uint32(c+16+P)))
if bT==0{D=Q
goto i
}
R=c+12
u=aE+(bS+bT)
aF= *_i32(a,uint32(R))
if u==aF{goto af
}
bU=k+1
v=aF
w=0
ag:aG=v+1
g=int32(*_u8(a,uint32(v)))
if g==59{goto ah
}
if uint32(q)<=uint32(g){goto ai
}
bX=int32(*_u16(a,uint32(K+g<<1)))
if bX!=65534{goto aj
}
cT=int32(*_u8(a,uint32(v)+1))
bY=cT|g<<8
cU=int32(*_u16(a,uint32(K+bY<<1)))
S=bY
l=cU
aH=v+2
ak:if l==65535{goto al
}
if d!=0{goto am
}
b7=int32(*_u8(a,uint32(k+l)))
if b7==0{goto an
}
aM=0
aN=b7
ao:b8=int32(uint32(aN)>>3)&28
cX= *_i32(a,uint32(b8)+uint32(_consts[142]))
b9=1
*_i32(a,uint32(b8)+uint32(_consts[142]))=int32(int64(cX)|int64(b9<<(uint(aN)%32)))
ca=aM+b9
cb=int32(*_u8(a,uint32(aM+(l+bU))))
if cb!=0{aM=ca
aN=cb
goto ao
}
x=ca
a:y=aH
T=x+w
j:if u!=y{v=y
w=T
goto ag
}
*_i32(a,uint32(R))=y
U=T
k:if Q<U{goto ap
}
V=Q
aq:cY= *_i32(a,uint32(c)+12)
if u==cY{D=V
goto i
}
W=c+12
aO= *_i32(a,uint32(W))
if u==aO{goto ar
}
cc=k+1
z=aO
A=0
as:aP=z+1
h=int32(*_u8(a,uint32(z)))
if h==59{goto at
}
if uint32(q)<=uint32(h){goto au
}
cf=int32(*_u16(a,uint32(K+h<<1)))
if cf!=65534{goto av
}
c0=int32(*_u8(a,uint32(z)+1))
cg=c0|h<<8
c1=int32(*_u16(a,uint32(K+cg<<1)))
X=cg
n=c1
aQ=z+2
aw:if n==65535{goto ax
}
if d!=0{goto ay
}
cp=int32(*_u8(a,uint32(k+n)))
if cp==0{goto az
}
aV=0
aW=cp
aA:cq=int32(uint32(aW)>>3)&28
c4= *_i32(a,uint32(cq)+uint32(_consts[142]))
cr=1
*_i32(a,uint32(cq)+uint32(_consts[142]))=int32(int64(c4)|int64(cr<<(uint(aW)%32)))
cs=aV+cr
ct=int32(*_u8(a,uint32(aV+(n+cc))))
if ct!=0{aV=cs
aW=ct
goto aA
}
B=cs
b:C=aQ
Y=B+A
l:if u!=C{z=C
A=Y
goto as
}
*_i32(a,uint32(W))=C
Z=Y
m:if V<Z{goto aB
}
cu=V
aC:D=cu
i:cv=P+2
if cv!=64{P=cv
Q=D
goto ae
}
cw=1
if cw<au{bL=D
L=L+6
au=au-cw
goto Y
}
cx=D
goto y
ab: *_u16(a,uint32(e))=uint16(r)
bQ=s&63+12
*_u16(a,uint32(f))=uint16(bQ)
bR=2
aA=r+bQ
aB=f+bR
aC=0
O=N+1
aD=e+bR
goto h
aa:bN=4
ay=ax<<(uint(bN)%32)&48|int32(uint32(s&240)>>(uint(bN)%32))+12
goto ac
ad:bO=2
aA=az
aB=f+bO
aC=t
O=N+1
aD=e+bO
goto h
af: *_i32(a,uint32(R))=aF
U=0
goto k
ah: *_i32(a,uint32(R))=aG
U=w
goto k
ai:bV=int32(uint32(g)>>3)&28
cS= *_i32(a,uint32(bV)+uint32(_consts[142]))
bW=1
*_i32(a,uint32(bV)+uint32(_consts[142]))=int32(int64(cS)|int64(bW<<(uint(g)%32)))
y=aG
T=w+bW
goto j
aj:S=g
l=bX
aH=aG
goto ak
al:bZ=int32(uint32(S)>>3)&28
cV= *_i32(a,uint32(bZ)+uint32(_consts[142]))
b0=1
*_i32(a,uint32(bZ)+uint32(_consts[142]))=int32(int64(cV)|int64(b0<<(uint(S)%32)))
y=aH
T=w+b0
goto j
am:aI=d+S
b1=int32(*_i8(a,uint32(aI)))
if b1!=0{x=b1
goto a
}
b2=int32(*_u8(a,uint32(k+l)))
if b2==0{goto aD
}
aJ=0
aK=b2
aE:b4=int32(uint32(aK)>>3)&28
cW= *_i32(a,uint32(b4)+uint32(_consts[142]))
b5=1
*_i32(a,uint32(b4)+uint32(_consts[142]))=int32(int64(cW)|int64(b5<<(uint(aK)%32)))
aL=aJ+b5
b6=int32(*_u8(a,uint32(aJ+(l+bU))))
if b6!=0{aJ=aL
aK=b6
goto aE
}
*_u8(a,uint32(aI))=uint8(aL)
x=aL
goto a
aD:b3=0
*_u8(a,uint32(aI))=uint8(b3)
x=b3
goto a
an:x=0
goto a
ap:V=U
goto aq
ar: *_i32(a,uint32(W))=aO
Z=0
goto m
at: *_i32(a,uint32(W))=aP
Z=A
goto m
au:cd=int32(uint32(h)>>3)&28
cZ= *_i32(a,uint32(cd)+uint32(_consts[142]))
ce=1
*_i32(a,uint32(cd)+uint32(_consts[142]))=int32(int64(cZ)|int64(ce<<(uint(h)%32)))
C=aP
Y=A+ce
goto l
av:X=h
n=cf
aQ=aP
goto aw
ax:ch=int32(uint32(X)>>3)&28
c2= *_i32(a,uint32(ch)+uint32(_consts[142]))
ci=1
*_i32(a,uint32(ch)+uint32(_consts[142]))=int32(int64(c2)|int64(ci<<(uint(X)%32)))
C=aQ
Y=A+ci
goto l
ay:aR=d+X
cj=int32(*_i8(a,uint32(aR)))
if cj!=0{B=cj
goto b
}
ck=int32(*_u8(a,uint32(k+n)))
if ck==0{goto aF
}
aS=0
aT=ck
aG:cm=int32(uint32(aT)>>3)&28
c3= *_i32(a,uint32(cm)+uint32(_consts[142]))
cn=1
*_i32(a,uint32(cm)+uint32(_consts[142]))=int32(int64(c3)|int64(cn<<(uint(aT)%32)))
aU=aS+cn
co=int32(*_u8(a,uint32(aS+(n+cc))))
if co!=0{aS=aU
aT=co
goto aG
}
*_u8(a,uint32(aR))=uint8(aU)
B=aU
goto b
aF:cl=0
*_u8(a,uint32(aR))=uint8(cl)
B=cl
goto b
az:B=0
goto b
aB:cu=Z
goto aC
z:Fn34280(m,d)
a=m.M
c5=m.ExcPending
if c5!=0{goto c
}
goto f
goto f
}
func Fn35662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,a,e,f,g,h,i,c,j,k int32
d=m.G0
a=d-144
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=l2
*(*int32)(unsafe.Add(b,uint32(a)+4))=26255880
e= *(*int32)(unsafe.Add(b,uint32(l3)))
if 0<e{goto b
}
if l1==0{goto c
}
base.MemoryFill(m,a+32,int32(0),int32(112))
f=int32(*(*uint8)(unsafe.Add(b,uint32(l1))))
if f!=0{goto d
}
c=l0
e: *(*int32)(unsafe.Add(b,uint32(a)+24))= -1
*(*int64)(unsafe.Add(b,uint32(a)+16))=0
*(*int32)(unsafe.Add(b,uint32(a)+12))=26272392
Fn35663(m,c,a+12,a+4,l3)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
f:Fn35641(m,a+32)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
b:m.G0=a+144
return
c: *(*int32)(unsafe.Add(b,uint32(l3)))=1
goto b
d:g=Fn35660(m,l0,l1,a+32,l3)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
i= *(*int32)(unsafe.Add(b,uint32(l3)))
if 0<i{goto f
}
c=g
goto e
a:return
}
func Fn36873(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bA,b,bh,bi,bj,bk,bl,bm,s,t,u,bn,l,v,bo,n int32
var o,k,bp,p,q,r,bq,br,bs,be,bt,bf,bu,bg,bv,bw int32
var w,x,y,bB,z,A,c,bC,B,C,bD,D,E,bE,F,G int32
var H,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var bU,I,J,K,bV,L,N,d,bW,O,P,bX,Q,R,bY,S int32
var T,U,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce,V,W,X,cf,Y,Z,e,cg,aa,ab,ch,ac,ad,ci int32
var ae,af,ag,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,ah,ai,aj,cz,ak,al,f,cA,am,an,cB,ao,ap int32
var cC,aq,ar,as,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO int32
var cP,cQ,cR,cS,at,au,av,cT,aw,ax,g,cU,ay,az,cV,aA int32
var aB,cW,aC,aD,aE,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,da,db,dc,aF,aG,aH,dd,aI,aJ,h,de,aK,aL,df int32
var aM,aN,dg,aO,aP,aQ,dh,di,dj,dk,dl,dm,dn,do,dp,dq int32
var dr,ds,dt,du,dv,dw,aR,aS,aT,dx,aU,aV,i,dy,aW,aX int32
var dz,aY,aZ,dA,a0,a1,a2,dB,dC,dD,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,dN,dO,dP,dQ,a3,a4,dR,a5,a6,j,dS,a7,a8 int32
var dT,a9,ba,dU,bb,bc,bd,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int32
var d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,bx int32
var by,bz,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew int64
var ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM int64
var eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2 int64
var e3,e4,e5,e6 int64
bA=m.G0
b=bA-288
m.G0=b
bh=4
bi= *_i32(a,uint32(l1+bh))
bj=8
bk= *_i32(a,uint32(l1+bj))
bl=12
bm= *_i32(a,uint32(l1+bl))
s= *_i32(a,uint32(l0+bh))
t= *_i32(a,uint32(l0+bj))
u= *_i32(a,uint32(l0+bl))
bn= *_i32(a,uint32(l1))
l=l2+112
v= *_i32(a,uint32(l0))
bo=v^33620224
*_i32(a,uint32(l))=bo
n=l2+96
*_i32(a,uint32(n))=v^1427652059
o=l2+80
*_i32(a,uint32(o))=bo
k=l2- -64
bp=v^bn
*_i32(a,uint32(k))=bp
by= -2510557285622673120
*_i64(a,uint32(l2+56))=by
p=l2+48
bz= -1067420811828642341
*_i64(a,uint32(p))=bz
*_i64(a,uint32(l2+40))=7095959494080274965
q=l2+32
*_i64(a,uint32(q))=939006032783409408
*_i64(a,uint32(l2+24))=by
r=l2+16
*_i64(a,uint32(r))=bz
*_i32(a,uint32(l2))=bp
bq=u^1652156816
*_i32(a,uint32(l2+124))=bq
br=t^1496785429
*_i32(a,uint32(l2+120))=br
bs=s^218629379
*_i32(a,uint32(l2+116))=bs
*_i32(a,uint32(l2+108))=u^ -584534669
*_i32(a,uint32(l2+104))=t^1110511904
*_i32(a,uint32(l2+100))=s^ -248528275
*_i32(a,uint32(l2+92))=bq
*_i32(a,uint32(l2+88))=br
*_i32(a,uint32(l2+84))=bs
be=l2+76
bt=u^bm
*_i32(a,uint32(be))=bt
bf=l2+72
bu=t^bk
*_i32(a,uint32(bf))=bu
bg=l2+68
bv=s^bi
*_i32(a,uint32(bg))=bv
*_i32(a,uint32(l2)+12)=bt
*_i32(a,uint32(l2)+8)=bu
*_i32(a,uint32(l2)+4)=bv
bw=10
for{ej= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+280)=ej
ek= *_i64(a,uint32(l))
*_i64(a,uint32(b)+272)=ek
el= *_i64(a,uint32(n))
*_i64(a,uint32(b)+240)=el
em= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+248)=em
en= *_i64(a,uint32(l))
*_i64(a,uint32(b)+224)=en
eo= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+232)=eo
w=b+256
x=b+240
y=b+224
bB= *_i32(a,uint32(y))
z= *_i32(a,uint32(x)+12)
A=22
c=1020
bC= *_i32(a,uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[146]))
B= *_i32(a,uint32(x)+8)
C=14
bD= *_i32(a,uint32(int32(uint32(B)>>(uint(C)%32))&c)+uint32(_consts[147]))
D= *_i32(a,uint32(x)+4)
E=6
bE= *_i32(a,uint32(int32(uint32(D)>>(uint(E)%32))&c)+uint32(_consts[148]))
F= *_i32(a,uint32(x))
G=255
H=2
bF= *_i32(a,uint32(F&G<<(uint(H)%32))+uint32(_consts[149]))
*_i32(a,uint32(w))=bB^(bC^(bD^(bE^bF)))
bG= *_i32(a,uint32(y)+4)
bH= *_i32(a,uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[146]))
bI= *_i32(a,uint32(int32(uint32(z)>>(uint(C)%32))&c)+uint32(_consts[147]))
bJ= *_i32(a,uint32(int32(uint32(B)>>(uint(E)%32))&c)+uint32(_consts[148]))
bK= *_i32(a,uint32(D&G<<(uint(H)%32))+uint32(_consts[149]))
*_i32(a,uint32(w)+4)=bG^(bH^(bI^(bJ^bK)))
bL= *_i32(a,uint32(y)+8)
bM= *_i32(a,uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[146]))
bN= *_i32(a,uint32(int32(uint32(F)>>(uint(C)%32))&c)+uint32(_consts[147]))
bO= *_i32(a,uint32(int32(uint32(z)>>(uint(E)%32))&c)+uint32(_consts[148]))
bP= *_i32(a,uint32(B&G<<(uint(H)%32))+uint32(_consts[149]))
*_i32(a,uint32(w)+8)=bL^(bM^(bN^(bO^bP)))
bQ= *_i32(a,uint32(y)+12)
bR= *_i32(a,uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[146]))
bS= *_i32(a,uint32(int32(uint32(D)>>(uint(C)%32))&c)+uint32(_consts[147]))
bT= *_i32(a,uint32(int32(uint32(F)>>(uint(E)%32))&c)+uint32(_consts[148]))
bU= *_i32(a,uint32(z&G<<(uint(H)%32))+uint32(_consts[149]))
*_i32(a,uint32(w)+12)=bQ^(bR^(bS^(bT^bU)))
ep= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l)+8)=ep
eq= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l))=eq
er= *_i64(a,uint32(o))
*_i64(a,uint32(b)+208)=er
es= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+216)=es
et= *_i64(a,uint32(n))
*_i64(a,uint32(b)+192)=et
eu= *_i64(a,uint32(n)+8)
*_i64(a,uint32(b)+200)=eu
I=b+256
J=b+208
K=b+192
bV= *_i32(a,uint32(K))
L= *_i32(a,uint32(J)+12)
N=22
d=1020
bW= *_i32(a,uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[146]))
O= *_i32(a,uint32(J)+8)
P=14
bX= *_i32(a,uint32(int32(uint32(O)>>(uint(P)%32))&d)+uint32(_consts[147]))
Q= *_i32(a,uint32(J)+4)
R=6
bY= *_i32(a,uint32(int32(uint32(Q)>>(uint(R)%32))&d)+uint32(_consts[148]))
S= *_i32(a,uint32(J))
T=255
U=2
bZ= *_i32(a,uint32(S&T<<(uint(U)%32))+uint32(_consts[149]))
*_i32(a,uint32(I))=bV^(bW^(bX^(bY^bZ)))
b0= *_i32(a,uint32(K)+4)
b1= *_i32(a,uint32(int32(uint32(S)>>(uint(N)%32))&d)+uint32(_consts[146]))
b2= *_i32(a,uint32(int32(uint32(L)>>(uint(P)%32))&d)+uint32(_consts[147]))
b3= *_i32(a,uint32(int32(uint32(O)>>(uint(R)%32))&d)+uint32(_consts[148]))
b4= *_i32(a,uint32(Q&T<<(uint(U)%32))+uint32(_consts[149]))
*_i32(a,uint32(I)+4)=b0^(b1^(b2^(b3^b4)))
b5= *_i32(a,uint32(K)+8)
b6= *_i32(a,uint32(int32(uint32(Q)>>(uint(N)%32))&d)+uint32(_consts[146]))
b7= *_i32(a,uint32(int32(uint32(S)>>(uint(P)%32))&d)+uint32(_consts[147]))
b8= *_i32(a,uint32(int32(uint32(L)>>(uint(R)%32))&d)+uint32(_consts[148]))
b9= *_i32(a,uint32(O&T<<(uint(U)%32))+uint32(_consts[149]))
*_i32(a,uint32(I)+8)=b5^(b6^(b7^(b8^b9)))
ca= *_i32(a,uint32(K)+12)
cb= *_i32(a,uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[146]))
cc= *_i32(a,uint32(int32(uint32(Q)>>(uint(P)%32))&d)+uint32(_consts[147]))
cd= *_i32(a,uint32(int32(uint32(S)>>(uint(R)%32))&d)+uint32(_consts[148]))
ce= *_i32(a,uint32(L&T<<(uint(U)%32))+uint32(_consts[149]))
*_i32(a,uint32(I)+12)=ca^(cb^(cc^(cd^ce)))
ev= *_i64(a,uint32(b)+264)
*_i64(a,uint32(n)+8)=ev
ew= *_i64(a,uint32(b)+256)
*_i64(a,uint32(n))=ew
ex= *_i64(a,uint32(k))
*_i64(a,uint32(b)+176)=ex
ey= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+184)=ey
ez= *_i64(a,uint32(o))
*_i64(a,uint32(b)+160)=ez
eA= *_i64(a,uint32(o)+8)
*_i64(a,uint32(b)+168)=eA
V=b+256
W=b+176
X=b+160
cf= *_i32(a,uint32(X))
Y= *_i32(a,uint32(W)+12)
Z=22
e=1020
cg= *_i32(a,uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[146]))
aa= *_i32(a,uint32(W)+8)
ab=14
ch= *_i32(a,uint32(int32(uint32(aa)>>(uint(ab)%32))&e)+uint32(_consts[147]))
ac= *_i32(a,uint32(W)+4)
ad=6
ci= *_i32(a,uint32(int32(uint32(ac)>>(uint(ad)%32))&e)+uint32(_consts[148]))
ae= *_i32(a,uint32(W))
af=255
ag=2
cj= *_i32(a,uint32(ae&af<<(uint(ag)%32))+uint32(_consts[149]))
*_i32(a,uint32(V))=cf^(cg^(ch^(ci^cj)))
ck= *_i32(a,uint32(X)+4)
cl= *_i32(a,uint32(int32(uint32(ae)>>(uint(Z)%32))&e)+uint32(_consts[146]))
cm= *_i32(a,uint32(int32(uint32(Y)>>(uint(ab)%32))&e)+uint32(_consts[147]))
cn= *_i32(a,uint32(int32(uint32(aa)>>(uint(ad)%32))&e)+uint32(_consts[148]))
co= *_i32(a,uint32(ac&af<<(uint(ag)%32))+uint32(_consts[149]))
*_i32(a,uint32(V)+4)=ck^(cl^(cm^(cn^co)))
cp= *_i32(a,uint32(X)+8)
cq= *_i32(a,uint32(int32(uint32(ac)>>(uint(Z)%32))&e)+uint32(_consts[146]))
cr= *_i32(a,uint32(int32(uint32(ae)>>(uint(ab)%32))&e)+uint32(_consts[147]))
cs= *_i32(a,uint32(int32(uint32(Y)>>(uint(ad)%32))&e)+uint32(_consts[148]))
ct= *_i32(a,uint32(aa&af<<(uint(ag)%32))+uint32(_consts[149]))
*_i32(a,uint32(V)+8)=cp^(cq^(cr^(cs^ct)))
cu= *_i32(a,uint32(X)+12)
cv= *_i32(a,uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[146]))
cw= *_i32(a,uint32(int32(uint32(ac)>>(uint(ab)%32))&e)+uint32(_consts[147]))
cx= *_i32(a,uint32(int32(uint32(ae)>>(uint(ad)%32))&e)+uint32(_consts[148]))
cy= *_i32(a,uint32(Y&af<<(uint(ag)%32))+uint32(_consts[149]))
*_i32(a,uint32(V)+12)=cu^(cv^(cw^(cx^cy)))
eB= *_i64(a,uint32(b)+264)
*_i64(a,uint32(o)+8)=eB
eC= *_i64(a,uint32(b)+256)
*_i64(a,uint32(o))=eC
eD= *_i64(a,uint32(p))
*_i64(a,uint32(b)+144)=eD
eE= *_i64(a,uint32(p)+8)
*_i64(a,uint32(b)+152)=eE
eF= *_i64(a,uint32(k))
*_i64(a,uint32(b)+128)=eF
eG= *_i64(a,uint32(k)+8)
*_i64(a,uint32(b)+136)=eG
ah=b+256
ai=b+144
aj=b+128
cz= *_i32(a,uint32(aj))
ak= *_i32(a,uint32(ai)+12)
al=22
f=1020
cA= *_i32(a,uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[146]))
am= *_i32(a,uint32(ai)+8)
an=14
cB= *_i32(a,uint32(int32(uint32(am)>>(uint(an)%32))&f)+uint32(_consts[147]))
ao= *_i32(a,uint32(ai)+4)
ap=6
cC= *_i32(a,uint32(int32(uint32(ao)>>(uint(ap)%32))&f)+uint32(_consts[148]))
aq= *_i32(a,uint32(ai))
ar=255
as=2
cD= *_i32(a,uint32(aq&ar<<(uint(as)%32))+uint32(_consts[149]))
*_i32(a,uint32(ah))=cz^(cA^(cB^(cC^cD)))
cE= *_i32(a,uint32(aj)+4)
cF= *_i32(a,uint32(int32(uint32(aq)>>(uint(al)%32))&f)+uint32(_consts[146]))
cG= *_i32(a,uint32(int32(uint32(ak)>>(uint(an)%32))&f)+uint32(_consts[147]))
cH= *_i32(a,uint32(int32(uint32(am)>>(uint(ap)%32))&f)+uint32(_consts[148]))
cI= *_i32(a,uint32(ao&ar<<(uint(as)%32))+uint32(_consts[149]))
*_i32(a,uint32(ah)+4)=cE^(cF^(cG^(cH^cI)))
cJ= *_i32(a,uint32(aj)+8)
cK= *_i32(a,uint32(int32(uint32(ao)>>(uint(al)%32))&f)+uint32(_consts[146]))
cL= *_i32(a,uint32(int32(uint32(aq)>>(uint(an)%32))&f)+uint32(_consts[147]))
cM= *_i32(a,uint32(int32(uint32(ak)>>(uint(ap)%32))&f)+uint32(_consts[148]))
cN= *_i32(a,uint32(am&ar<<(uint(as)%32))+uint32(_consts[149]))
*_i32(a,uint32(ah)+8)=cJ^(cK^(cL^(cM^cN)))
cO= *_i32(a,uint32(aj)+12)
cP= *_i32(a,uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[146]))
cQ= *_i32(a,uint32(int32(uint32(ao)>>(uint(an)%32))&f)+uint32(_consts[147]))
cR= *_i32(a,uint32(int32(uint32(aq)>>(uint(ap)%32))&f)+uint32(_consts[148]))
cS= *_i32(a,uint32(ak&ar<<(uint(as)%32))+uint32(_consts[149]))
*_i32(a,uint32(ah)+12)=cO^(cP^(cQ^(cR^cS)))
eH= *_i64(a,uint32(b)+264)
*_i64(a,uint32(k)+8)=eH
eI= *_i64(a,uint32(b)+256)
*_i64(a,uint32(k))=eI
eJ= *_i64(a,uint32(q))
*_i64(a,uint32(b)+112)=eJ
eK= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+120)=eK
eL= *_i64(a,uint32(p))
*_i64(a,uint32(b)+96)=eL
eM= *_i64(a,uint32(p)+8)
*_i64(a,uint32(b)+104)=eM
at=b+256
au=b+112
av=b+96
cT= *_i32(a,uint32(av))
aw= *_i32(a,uint32(au)+12)
ax=22
g=1020
cU= *_i32(a,uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[146]))
ay= *_i32(a,uint32(au)+8)
az=14
cV= *_i32(a,uint32(int32(uint32(ay)>>(uint(az)%32))&g)+uint32(_consts[147]))
aA= *_i32(a,uint32(au)+4)
aB=6
cW= *_i32(a,uint32(int32(uint32(aA)>>(uint(aB)%32))&g)+uint32(_consts[148]))
aC= *_i32(a,uint32(au))
aD=255
aE=2
cX= *_i32(a,uint32(aC&aD<<(uint(aE)%32))+uint32(_consts[149]))
*_i32(a,uint32(at))=cT^(cU^(cV^(cW^cX)))
cY= *_i32(a,uint32(av)+4)
cZ= *_i32(a,uint32(int32(uint32(aC)>>(uint(ax)%32))&g)+uint32(_consts[146]))
c0= *_i32(a,uint32(int32(uint32(aw)>>(uint(az)%32))&g)+uint32(_consts[147]))
c1= *_i32(a,uint32(int32(uint32(ay)>>(uint(aB)%32))&g)+uint32(_consts[148]))
c2= *_i32(a,uint32(aA&aD<<(uint(aE)%32))+uint32(_consts[149]))
*_i32(a,uint32(at)+4)=cY^(cZ^(c0^(c1^c2)))
c3= *_i32(a,uint32(av)+8)
c4= *_i32(a,uint32(int32(uint32(aA)>>(uint(ax)%32))&g)+uint32(_consts[146]))
c5= *_i32(a,uint32(int32(uint32(aC)>>(uint(az)%32))&g)+uint32(_consts[147]))
c6= *_i32(a,uint32(int32(uint32(aw)>>(uint(aB)%32))&g)+uint32(_consts[148]))
c7= *_i32(a,uint32(ay&aD<<(uint(aE)%32))+uint32(_consts[149]))
*_i32(a,uint32(at)+8)=c3^(c4^(c5^(c6^c7)))
c8= *_i32(a,uint32(av)+12)
c9= *_i32(a,uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[146]))
da= *_i32(a,uint32(int32(uint32(aA)>>(uint(az)%32))&g)+uint32(_consts[147]))
db= *_i32(a,uint32(int32(uint32(aC)>>(uint(aB)%32))&g)+uint32(_consts[148]))
dc= *_i32(a,uint32(aw&aD<<(uint(aE)%32))+uint32(_consts[149]))
*_i32(a,uint32(at)+12)=c8^(c9^(da^(db^dc)))
eN= *_i64(a,uint32(b)+264)
*_i64(a,uint32(p)+8)=eN
eO= *_i64(a,uint32(b)+256)
*_i64(a,uint32(p))=eO
eP= *_i64(a,uint32(r))
*_i64(a,uint32(b)+80)=eP
eQ= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+88)=eQ
eR= *_i64(a,uint32(q))
*_i64(a,uint32(b)+64)=eR
eS= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+72)=eS
aF=b+256
aG=b+80
aH=b- -64
dd= *_i32(a,uint32(aH))
aI= *_i32(a,uint32(aG)+12)
aJ=22
h=1020
de= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[146]))
aK= *_i32(a,uint32(aG)+8)
aL=14
df= *_i32(a,uint32(int32(uint32(aK)>>(uint(aL)%32))&h)+uint32(_consts[147]))
aM= *_i32(a,uint32(aG)+4)
aN=6
dg= *_i32(a,uint32(int32(uint32(aM)>>(uint(aN)%32))&h)+uint32(_consts[148]))
aO= *_i32(a,uint32(aG))
aP=255
aQ=2
dh= *_i32(a,uint32(aO&aP<<(uint(aQ)%32))+uint32(_consts[149]))
*_i32(a,uint32(aF))=dd^(de^(df^(dg^dh)))
di= *_i32(a,uint32(aH)+4)
dj= *_i32(a,uint32(int32(uint32(aO)>>(uint(aJ)%32))&h)+uint32(_consts[146]))
dk= *_i32(a,uint32(int32(uint32(aI)>>(uint(aL)%32))&h)+uint32(_consts[147]))
dl= *_i32(a,uint32(int32(uint32(aK)>>(uint(aN)%32))&h)+uint32(_consts[148]))
dm= *_i32(a,uint32(aM&aP<<(uint(aQ)%32))+uint32(_consts[149]))
*_i32(a,uint32(aF)+4)=di^(dj^(dk^(dl^dm)))
dn= *_i32(a,uint32(aH)+8)
do= *_i32(a,uint32(int32(uint32(aM)>>(uint(aJ)%32))&h)+uint32(_consts[146]))
dp= *_i32(a,uint32(int32(uint32(aO)>>(uint(aL)%32))&h)+uint32(_consts[147]))
dq= *_i32(a,uint32(int32(uint32(aI)>>(uint(aN)%32))&h)+uint32(_consts[148]))
dr= *_i32(a,uint32(aK&aP<<(uint(aQ)%32))+uint32(_consts[149]))
*_i32(a,uint32(aF)+8)=dn^(do^(dp^(dq^dr)))
ds= *_i32(a,uint32(aH)+12)
dt= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[146]))
du= *_i32(a,uint32(int32(uint32(aM)>>(uint(aL)%32))&h)+uint32(_consts[147]))
dv= *_i32(a,uint32(int32(uint32(aO)>>(uint(aN)%32))&h)+uint32(_consts[148]))
dw= *_i32(a,uint32(aI&aP<<(uint(aQ)%32))+uint32(_consts[149]))
*_i32(a,uint32(aF)+12)=ds^(dt^(du^(dv^dw)))
eT= *_i64(a,uint32(b)+264)
*_i64(a,uint32(q)+8)=eT
eU= *_i64(a,uint32(b)+256)
*_i64(a,uint32(q))=eU
eV= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+48)=eV
eW= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+56)=eW
eX= *_i64(a,uint32(r))
*_i64(a,uint32(b)+32)=eX
eY= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+40)=eY
aR=b+256
aS=b+48
aT=b+32
dx= *_i32(a,uint32(aT))
aU= *_i32(a,uint32(aS)+12)
aV=22
i=1020
dy= *_i32(a,uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[146]))
aW= *_i32(a,uint32(aS)+8)
aX=14
dz= *_i32(a,uint32(int32(uint32(aW)>>(uint(aX)%32))&i)+uint32(_consts[147]))
aY= *_i32(a,uint32(aS)+4)
aZ=6
dA= *_i32(a,uint32(int32(uint32(aY)>>(uint(aZ)%32))&i)+uint32(_consts[148]))
a0= *_i32(a,uint32(aS))
a1=255
a2=2
dB= *_i32(a,uint32(a0&a1<<(uint(a2)%32))+uint32(_consts[149]))
*_i32(a,uint32(aR))=dx^(dy^(dz^(dA^dB)))
dC= *_i32(a,uint32(aT)+4)
dD= *_i32(a,uint32(int32(uint32(a0)>>(uint(aV)%32))&i)+uint32(_consts[146]))
dE= *_i32(a,uint32(int32(uint32(aU)>>(uint(aX)%32))&i)+uint32(_consts[147]))
dF= *_i32(a,uint32(int32(uint32(aW)>>(uint(aZ)%32))&i)+uint32(_consts[148]))
dG= *_i32(a,uint32(aY&a1<<(uint(a2)%32))+uint32(_consts[149]))
*_i32(a,uint32(aR)+4)=dC^(dD^(dE^(dF^dG)))
dH= *_i32(a,uint32(aT)+8)
dI= *_i32(a,uint32(int32(uint32(aY)>>(uint(aV)%32))&i)+uint32(_consts[146]))
dJ= *_i32(a,uint32(int32(uint32(a0)>>(uint(aX)%32))&i)+uint32(_consts[147]))
dK= *_i32(a,uint32(int32(uint32(aU)>>(uint(aZ)%32))&i)+uint32(_consts[148]))
dL= *_i32(a,uint32(aW&a1<<(uint(a2)%32))+uint32(_consts[149]))
*_i32(a,uint32(aR)+8)=dH^(dI^(dJ^(dK^dL)))
dM= *_i32(a,uint32(aT)+12)
dN= *_i32(a,uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[146]))
dO= *_i32(a,uint32(int32(uint32(aY)>>(uint(aX)%32))&i)+uint32(_consts[147]))
dP= *_i32(a,uint32(int32(uint32(a0)>>(uint(aZ)%32))&i)+uint32(_consts[148]))
dQ= *_i32(a,uint32(aU&a1<<(uint(a2)%32))+uint32(_consts[149]))
*_i32(a,uint32(aR)+12)=dM^(dN^(dO^(dP^dQ)))
eZ= *_i64(a,uint32(b)+264)
*_i64(a,uint32(r)+8)=eZ
e0= *_i64(a,uint32(b)+256)
*_i64(a,uint32(r))=e0
e1= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=e1
e2= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=e2
e3= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=e3
e4= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=e4
a3=b+256
a4=b+16
dR= *_i32(a,uint32(b))
a5= *_i32(a,uint32(a4)+12)
a6=22
j=1020
dS= *_i32(a,uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[146]))
a7= *_i32(a,uint32(a4)+8)
a8=14
dT= *_i32(a,uint32(int32(uint32(a7)>>(uint(a8)%32))&j)+uint32(_consts[147]))
a9= *_i32(a,uint32(a4)+4)
ba=6
dU= *_i32(a,uint32(int32(uint32(a9)>>(uint(ba)%32))&j)+uint32(_consts[148]))
bb= *_i32(a,uint32(a4))
bc=255
bd=2
dV= *_i32(a,uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[149]))
*_i32(a,uint32(a3))=dR^(dS^(dT^(dU^dV)))
dW= *_i32(a,uint32(b)+4)
dX= *_i32(a,uint32(int32(uint32(bb)>>(uint(a6)%32))&j)+uint32(_consts[146]))
dY= *_i32(a,uint32(int32(uint32(a5)>>(uint(a8)%32))&j)+uint32(_consts[147]))
dZ= *_i32(a,uint32(int32(uint32(a7)>>(uint(ba)%32))&j)+uint32(_consts[148]))
d0= *_i32(a,uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[149]))
*_i32(a,uint32(a3)+4)=dW^(dX^(dY^(dZ^d0)))
d1= *_i32(a,uint32(b)+8)
d2= *_i32(a,uint32(int32(uint32(a9)>>(uint(a6)%32))&j)+uint32(_consts[146]))
d3= *_i32(a,uint32(int32(uint32(bb)>>(uint(a8)%32))&j)+uint32(_consts[147]))
d4= *_i32(a,uint32(int32(uint32(a5)>>(uint(ba)%32))&j)+uint32(_consts[148]))
d5= *_i32(a,uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[149]))
*_i32(a,uint32(a3)+8)=d1^(d2^(d3^(d4^d5)))
d6= *_i32(a,uint32(b)+12)
d7= *_i32(a,uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[146]))
d8= *_i32(a,uint32(int32(uint32(a9)>>(uint(a8)%32))&j)+uint32(_consts[147]))
d9= *_i32(a,uint32(int32(uint32(bb)>>(uint(ba)%32))&j)+uint32(_consts[148]))
ea= *_i32(a,uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[149]))
*_i32(a,uint32(a3)+12)=d6^(d7^(d8^(d9^ea)))
e5= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l2)+8)=e5
e6= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l2))=e6
eb= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=eb^bm
ec= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=ec^bk
ed= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=ed^bi
ee= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=ee^bn
ef= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ef^v
eg= *_i32(a,uint32(bg))
*_i32(a,uint32(bg))=eg^s
eh= *_i32(a,uint32(bf))
*_i32(a,uint32(bf))=eh^t
ei= *_i32(a,uint32(be))
*_i32(a,uint32(be))=ei^u
bx=bw-1
if bx!=0{bw=bx
continue
}
break
break
}
m.G0=b+288
return
}
func Fn36970(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,O,Y,P,Z,t,Q,aa,R,S,ab,ac,ad,ae,af,ag int32
var T,ah,h,U,ai,V,aj,ak,al int32
var i,u,b,c,k,d,n,v,r,e,w,x,K,f,o,y int64
var l,g,j,z,A,B,C,s,D,E,F,am,p,an,q,ao int64
var G,ap,H,aq,ar,I,aN,W,L,as,at,au,av,aw,ax,ay int64
var aO,X,az,aA,J,aP,aB,aC,aQ,aD,aE,aF,aR,aG,aH,aI int64
var aS,aT,aJ,aK,aU,aL,aM,aV,aW int64
N=24
O=4
Y= *_i32(a,uint32(l2+O))
i=base.I64_extend_i32_s(Y)
P=20
Z= *_i32(a,uint32(l1+P))
t=1
u=base.I64_extend_i32_s(Z<<(uint(t)%32))
b=int64(*_i32(a,uint32(l2)))
c=int64(*_i32(a,uint32(l1+N)))
Q=8
aa= *_i32(a,uint32(l2+Q))
k=base.I64_extend_i32_s(aa)
R=16
d=int64(*_i32(a,uint32(l1+R)))
S=12
ab= *_i32(a,uint32(l2+S))
n=base.I64_extend_i32_s(ab)
ac= *_i32(a,uint32(l1+S))
v=base.I64_extend_i32_s(ac<<(uint(t)%32))
ad= *_i32(a,uint32(l2+R))
r=base.I64_extend_i32_s(ad)
e=int64(*_i32(a,uint32(l1+Q)))
ae= *_i32(a,uint32(l2+P))
w=base.I64_extend_i32_s(ae)
af= *_i32(a,uint32(l1+O))
x=base.I64_extend_i32_s(af<<(uint(t)%32))
ag= *_i32(a,uint32(l2+N))
K=base.I64_extend_i32_s(ag)
f=int64(*_i32(a,uint32(l1)))
T=28
ah= *_i32(a,uint32(l2+T))
h=19
o=base.I64_extend_i32_s(ah*h)
U=36
ai= *_i32(a,uint32(l1+U))
y=base.I64_extend_i32_s(ai<<(uint(t)%32))
V=32
aj= *_i32(a,uint32(l2+V))
l=base.I64_extend_i32_s(aj*h)
g=int64(*_i32(a,uint32(l1+V)))
ak= *_i32(a,uint32(l2+U))
j=base.I64_extend_i32_s(ak*h)
al= *_i32(a,uint32(l1+T))
z=base.I64_extend_i32_s(al<<(uint(t)%32))
A=base.I64_extend_i32_s(Z)
B=base.I64_extend_i32_s(ac)
C=base.I64_extend_i32_s(af)
s=base.I64_extend_i32_s(ag*h)
D=base.I64_extend_i32_s(ai)
E=base.I64_extend_i32_s(al)
F=base.I64_extend_i32_s(ae*h)
am=i*v+b*d+e*k+n*x+f*r+F*y+g*s+o*z+l*c+j*u
p=33554432
an=am+p
q=26
ao=d*i+b*A+k*B+e*n+r*C+f*w+s*D+g*o+l*E+j*c+an>>(uint(q)%64)
G=16777216
ap=ao+G
H=25
aq=i*u+b*c+k*d+n*v+r*e+w*x+K*f+o*y+l*g+j*z+ap>>(uint(H)%64)
ar=aq+p
I=4227858432
aN=aq-ar&I
*_u32(a,uint32(l0+N))=uint32(aN)
W=base.I64_extend_i32_s(ab*h)
L=base.I64_extend_i32_s(ad*h)
as=base.I64_extend_i32_s(aa*h)
at=base.I64_extend_i32_s(Y*h)*y+b*f+g*as+W*z+c*L+u*F+d*s+o*v+l*e+j*x
au=at+p
av=f*i+b*C+as*D+g*W+L*E+c*F+s*A+d*o+l*B+j*e+au>>(uint(q)%64)
aw=av+G
ax=i*x+b*e+f*k+W*y+g*L+z*F+c*s+o*u+l*d+j*v+aw>>(uint(H)%64)
ay=ax+p
aO=ax-ay&I
*_u32(a,uint32(l0+Q))=uint32(aO)
X=base.I64_extend_i32_s(ah)
az=c*i+b*E+k*A+d*n+r*B+e*w+C*K+f*X+l*D+j*g+ar>>(uint(q)%64)
aA=az+G
J=4261412864
aP=az-aA&J
*_u32(a,uint32(l0+T))=uint32(aP)
aB=e*i+b*B+k*C+f*n+L*D+g*F+s*E+c*o+l*A+j*d+ay>>(uint(q)%64)
aC=aB+G
aQ=aB-aC&J
*_u32(a,uint32(l0+S))=uint32(aQ)
aD=base.I64_extend_i32_s(aj)
aE=i*z+b*g+c*k+n*u+d*r+v*w+e*K+X*x+f*aD+j*y+aA>>(uint(H)%64)
aF=aE+p
aR=aE-aF&I
*_u32(a,uint32(l0+V))=uint32(aR)
aG= -67108864
aH=am-an&aG+aC>>(uint(H)%64)
aI=aH+p
aS=ao-ap&J+int64(uint64(aI)>>(uint(q)%64))
*_u32(a,uint32(l0+P))=uint32(aS)
aT=aH-aI&I
*_u32(a,uint32(l0+R))=uint32(aT)
aJ=g*i+b*D+k*E+c*n+r*A+d*w+B*K+e*X+aD*C+f*base.I64_extend_i32_s(ak)+aF>>(uint(q)%64)
aK=aJ+G
aU=aJ-aK&J
*_u32(a,uint32(l0+U))=uint32(aU)
aL=at-au&aG+aK>>(uint(H)%64)*19
aM=aL+p
aV=av-aw&J+int64(uint64(aM)>>(uint(q)%64))
*_u32(a,uint32(l0+O))=uint32(aV)
aW=aL-aM&I
*_u32(a,uint32(l0))=uint32(aW)
return
}
func Fn37157(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var by,bz,bA,O,aG,b,D,E,P,Q,t,aH,F,c,aI,bB int32
var R,S,T,aJ,bC,aK,u,U,V,W,aL,bD,aM,v,n,q int32
var bE,G,aN,bF,aO,bG,bH,bI,bJ,aP,bK,bL,bM,bN,X,bO int32
var d,bP,bQ,bR,bS,bT,bU,bV,bW,w,bX,Y,bY,bZ,b0,H int32
var x,Z,b1,b2,b3,aQ,r,aa,ab,ac,ad,aR,b4,aS,y,z int32
var I,ae,af,aT,b5,aU,A,aV,aW,aX,b6,j,b7,J,b8,b9 int32
var ca,cb,cc,cd,ce,cf,K,ag,cg,s,ah,ch,e,aY,ci,cj int32
var f,ck,ai,cl,cm,cn,aj,ak,aZ,a0,co,cp,cq,cr,cs,a1 int32
var ct,cu,al,am,g,an,ao,B,o,a2,a3,a4,a5,a6,a7,ap int32
var a8,a9,aq,ba,bb,ar,bc,bd,be,bf,as,at,au,av,bg,bh int32
var aw,bi,bj,bk,k,bl,ax,bm,cv,cw,cx,cy,cz,cA,bn,ay int32
var az,bo,cB,l,aA,cC,cD,cE,cF,cG,cH,cI,cJ,cK,aB,bp int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,p,bq,cW,h,i int32
var cX,cY,cZ,c0,c1,c2,c3,c4,C,br,aC,bs,aD,bt,bu,L int32
var aE,bv,N,bw,c5,aF int32
var bx int64
_=cH
by=m.G0
bz=m.G4
if by-bz<65536{goto u
}
bA=m.G0
O=bA-16
m.G0=O
aG= *_i32(a,uint32(l0))
if aG!=0{goto v
}
aE=l0
bv=l1
N=O
w: *_i32(a,uint32(N))=bv
bw=0
Fn37099(m,aE,bw,bw,9736193,N)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(aE)+92)=2
aF=N
o:m.G0=aF+16
return
u:base.Wasm_trap_unreachable()
for{}
v:b=l0
D=l1
E=l2
P=0
Q=O
t=aG
x:aH= *_i32(a,uint32(t)+92)
if aH!=0{goto y
}
aC=P
z:if t!=0{goto A
}
p:L=0
q:if L!=0{P=aC
t=L
goto x
}
if aC!=0{aF=Q
goto o
}
aE=b
bv=D
N=Q
goto w
y:F=P
c=aH
B:aI=0
bB= *_i32(a,uint32(c)+12)
if base.B2i32(E==aI)==base.B2i32(bB!=aI){C=F
goto k
}
R= *_i32(a,uint32(c)+8)
if R==D{goto C
}
if R==0{goto D
}
if D==0{goto E
}
S=R
T=D
F:aJ=int32(*_u8(a,uint32(S)))
bC=int32(*_u8(a,uint32(T)))
if aJ!=bC{goto G
}
aK=1
if aJ!=0{S=S+aK
T=T+aK
goto F
}
u=1
e:if u==0{C=F
goto k
}
U= *_i32(a,uint32(c)+12)
if U==E{goto H
}
if U==0{goto I
}
if E==0{goto J
}
V=U
W=E
K:aL=int32(*_u8(a,uint32(V)))
bD=int32(*_u8(a,uint32(W)))
if aL!=bD{goto L
}
aM=1
if aL!=0{V=V+aM
W=W+aM
goto K
}
v=1
f:if v==0{C=F
goto k
}
n= *_i32(a,uint32(b)+68)
q=0
bE=m.G0
G=bE-16
m.G0=G
aN= *_i32(a,uint32(c)+24)
if aN==q{goto g
}
bF= *_i32(a,uint32(c)+28)
if bF==0{goto g
}
aO= *_i32(a,uint32(b)+252)
bG= *_i32(a,uint32(b)+216)
if bG<aO{goto M
}
aP=1
*_i32(a,uint32(b)+252)=aO+aP
bK= *_i32(a,uint32(b)+100)
bL= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+100)=bL
bM= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=n
bN= *_i32(a,uint32(b)+72)
X= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+72)=X
bO= *_i32(a,uint32(n)+24)
*_i32(a,uint32(n)+24)=bO+aP
d= *_i32(a,uint32(b)+88)
bP= *_i32(a,uint32(d))
*_i32(a,uint32(d))=X
bQ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=X
bR= *_i32(a,uint32(d)+72)
bS= *_i32(a,uint32(d)+68)
bT= *_i32(a,uint32(d)+60)
bU= *_i32(a,uint32(d)+56)
bV= *_i32(a,uint32(c)+32)
*_i32(a,uint32(d)+56)=bV
bW= *_i32(a,uint32(c)+36)
*_i32(a,uint32(d)+60)=bW
w=Fn16244(m,aN,d)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if w==0{goto N
}
b0= *_i32(a,uint32(w))
if b0==1{goto O
}
Z=0
b1= *_i32(a,uint32(c)+4)
Fn37099(m,b,Z,b1,9797278,Z)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(b)+92)=2
h=Z
i=q
b: *_i32(a,uint32(d)+4)=bQ
*_i32(a,uint32(d)+60)=bT
*_i32(a,uint32(d))=bP
*_i32(a,uint32(d)+72)=bR
*_i32(a,uint32(d)+56)=bU
*_i32(a,uint32(d)+68)=bS
*_i32(a,uint32(b)+72)=bN
*_i32(a,uint32(b)+100)=bK
*_i32(a,uint32(b)+68)=bM
cX= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+252)=cX-1
if h!=0{goto P
}
Q:if i!=0{goto R
}
S:if w==0{goto g
}
Fn16142(m,w)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
g:m.G0=G+16
c2= *_i32(a,uint32(b)+68)
c3= *_i32(a,uint32(c2)+24)
c4= *_i32(a,uint32(b)+216)
if c3==c4{aF=Q
goto o
}
C=1
k:br= *_i32(a,uint32(c))
if br!=0{F=C
c=br
goto B
}
aC=C
goto z
C:u=1
goto e
D:u=0
goto e
E:u=0
goto e
G:u=0
goto e
H:v=1
goto f
I:v=0
goto f
J:v=0
goto f
L:v=0
goto f
M:bH= *_i32(a,uint32(c)+4)
bI= *_i32(a,uint32(c)+8)
*_i32(a,uint32(G))=bI
Fn37099(m,b,0,bH,9757401,G)
a=m.M
bJ=m.ExcPending
if bJ==0{*_i32(a,uint32(b)+92)=2
goto g
}
a:return
N:Y=0
bY= *_i32(a,uint32(c)+4)
Fn37099(m,b,Y,bY,9805077,Y)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(b)+92)=2
h=Y
i=q
goto b
T:b3= *_i32(a,uint32(x))
if b3<=0{h=H
i=q
goto b
}
aQ= *_i32(a,uint32(n)+12)
if aQ!=0{goto U
}
V:aW= *_i32(a,uint32(c)+8)
aX= *_i32(a,uint32(c)+12)
b6= *(*int32)(unsafe.Add(a,_consts[150]))
j=m.T0[b6].(func(*base.Module,int32)int32)(m,16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if j==0{goto W
}
bx=0
*_i64(a,uint32(j)+8)=bx
*_i64(a,uint32(j))=bx
if aW!=0{goto X
}
Y:if aX!=0{goto Z
}
aa:cd=Fn15163(m,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(j)+12)=cd
ab:if j==0{goto ac
}
cf= *_i32(a,uint32(n)+12)
*_i32(a,uint32(j))=cf
*_i32(a,uint32(n)+12)=j
K=j
r: *_i64(a,uint32(d)+68)=4294967297
ag=0
cg= *_i32(a,uint32(x))
if cg<=ag{h=H
i=ag
goto b
}
s=ag
ah=q
ad:ch= *_i32(a,uint32(x)+8)
e= *_i32(a,uint32(ch+ah<<2))
if e==0{p=s
goto c
}
aY= *_i32(a,uint32(e)+4)
if 13<uint32(aY){p=s
goto c
}
if int32(1)<<(uint(aY)%32)&9118==0{p=s
goto c
}
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(b)+72)=e
if s!=0{goto ae
}
af:cj= *_i32(a,uint32(c)+28)
f=Fn16244(m,cj,d)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if f==0{goto ag
}
cn= *_i32(a,uint32(f))
switch cn-1{case 0:goto ah
default:case 3:goto ai
}
ct=Fn16151(m,f)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
al=ct
am=0
s:g=al
an=am
ao=4
aj:if g!=0{goto ak
}
al:if an==0{p=f
goto c
}
cR= *_i32(a,uint32(f)+4)
cS= *_i32(a,uint32(cR)+8)
cT= *_i32(a,uint32(cS+ao))
cU=Fn15408(m,cT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
g=cU
an=an-1
ao=ao+4
goto aj
O:H=0
x= *_i32(a,uint32(w)+4)
if x!=0{goto T
}
h=H
i=q
goto b
U:r=aQ
am:aa= *_i32(a,uint32(r)+4)
ab= *_i32(a,uint32(c)+8)
if aa==ab{goto an
}
if aa==0{goto ao
}
if ab==0{goto ap
}
ac=aa
ad=ab
aq:aR=int32(*_u8(a,uint32(ac)))
b4=int32(*_u8(a,uint32(ad)))
if aR!=b4{goto ar
}
aS=1
if aR!=0{ac=ac+aS
ad=ad+aS
goto aq
}
y=1
h:if y==0{goto l
}
z= *_i32(a,uint32(r)+8)
I= *_i32(a,uint32(c)+12)
if I==0{goto as
}
if z==0{goto l
}
if z==I{goto at
}
if z==0{goto au
}
if I==0{goto av
}
ae=z
af=I
aw:aT=int32(*_u8(a,uint32(ae)))
b5=int32(*_u8(a,uint32(af)))
if aT!=b5{goto ax
}
aU=1
if aT!=0{ae=ae+aU
af=af+aU
goto aw
}
A=1
i:if A!=0{K=r
goto r
}
l:aV= *_i32(a,uint32(r))
if aV!=0{r=aV
goto am
}
goto V
an:y=1
goto h
ao:y=0
goto h
ap:y=0
goto h
ar:y=0
goto h
as:if z!=0{goto l
}
K=r
goto r
at:A=1
goto i
au:A=0
goto i
av:A=0
goto i
ax:A=0
goto i
W:J=0
Fn37099(m,J,J,J,9768743,J)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto ab
X:b9=Fn15578(m,aW)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(j)+4)=b9
goto Y
Z:cb=Fn15578(m,aX)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(j)+8)=cb
goto aa
ac:h=H
i=0
goto b
ay:h=0
i=p
goto b
c:bq=ah+1
cW= *_i32(a,uint32(x))
if bq<cW{s=p
ah=bq
goto ad
}
goto ay
ae:Fn16142(m,s)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto af
ag:ai=0
cl= *_i32(a,uint32(c)+4)
Fn37099(m,b,ai,cl,9805121,ai)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(b)+92)=2
h=ai
i=0
goto b
ai:cs= *_i32(a,uint32(f)+24)
a1=0
*_i32(a,uint32(f)+24)=a1
al=cs
am=a1
goto s
ah:aj= *_i32(a,uint32(f)+4)
if aj==0{p=f
goto c
}
ak= *_i32(a,uint32(aj))
if ak==0{p=f
goto c
}
aZ=1
if ak<=aZ{goto az
}
a0=ak
aA:co= *_i32(a,uint32(aj)+8)
cp= *_i32(a,uint32(co))
cq=Fn15408(m,cp)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
al=cq
am=a0-1
goto s
az:a0=aZ
goto aA
ak:B= *_i32(a,uint32(K)+12)
o=0
if B==o{l=o
goto d
}
if g==0{l=o
goto d
}
a2= *_i32(a,uint32(B)+4)
if a2==0{l=o
goto d
}
a3= *_i32(a,uint32(B)+16)
a4=base.I32_rotl(a3,int32(15))
a5=a3^15104
a6=int32(*_u8(a,uint32(g)))
if a6!=0{goto aB
}
ar=a5
bc=a4
aC:bd= *_i32(a,uint32(B))
be=ar*81
bf=7
as=5
at=base.I32_rotl(be+base.I32_rotl(bc+ar*9,bf)*as,bf)*as
au=at^be+base.I32_rotl(at,int32(14))
av=au^at+base.I32_rotl(au,int32(26))
bg=av^au+base.I32_rotl(av,as)
bh=bg^av+base.I32_rotl(bg,int32(24))
aw=a2-1
bi=bh&aw
bj=bd+bi*20
bk= *_i32(a,uint32(bj))
if bk==0{l=o
goto d
}
k=bj
bl=bk
ax=0
aD:if bl!=bh|-2147483648{goto m
}
bm= *_i32(a,uint32(k)+4)
cv= *_i32(a,uint32(B)+12)
if cv==0{goto n
}
if g!=bm{goto n
}
cw= *_i32(a,uint32(k)+8)
if cw!=0{goto n
}
cx= *_i32(a,uint32(k)+12)
if cx==0{goto t
}
n:cy=Fn37990(m,bm,g)
a=m.M
if cy!=0{goto m
}
cz= *_i32(a,uint32(k)+8)
if cz!=0{goto m
}
cA= *_i32(a,uint32(k)+12)
if cA==0{goto t
}
m:bn=ax+(bi+1)
if bn&aw!=0{goto aE
}
ay=bd
aF:az= *_i32(a,uint32(ay))
if az==0{l=o
goto d
}
bo=ax+1
if uint32(bo)<=uint32((bn-az)&aw){k=ay
bl=az
ax=bo
goto aD
}
l=o
d:if l==0{goto aG
}
cH=Fn16160(m,l,e)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
aH:cJ= *_i32(a,uint32(e)+32)
cK= *_i32(a,uint32(b)+232)
if cJ==cK{goto aI
}
aJ:aB= *_i32(a,uint32(e)+4)
if 13<uint32(aB){goto j
}
bp=int32(1)<<(uint(aB)%32)
if bp&410==0{goto aK
}
cM=int32(*_u16(a,uint32(e)+58))
cN=cM|4096
*_u16(a,uint32(e)+58)=uint16(cN)
j:cP= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[cP].(func(*base.Module,int32))(m,g)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto al
aB:a7=a6
ap=g+1
a8=a5
a9=a4
aL:aq=(a8+a7&255)*9
ba=base.I32_rotl(aq+a9,int32(7))*5
bb=int32(*_u8(a,uint32(ap)))
if bb!=0{a7=bb
ap=ap+1
a8=aq
a9=ba
goto aL
}
ar=aq
bc=ba
goto aC
aM:cB= *_i32(a,uint32(k)+16)
l=cB
goto d
t:goto aM
aE:ay=k+20
goto aF
aG:aA=Fn16156(m,e)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if aA==0{h=g
i=f
goto b
}
cD= *_i32(a,uint32(K)+12)
cE=Fn15172(m,cD,g,aA)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if 0<=cE{goto aH
}
Fn16157(m,aA)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
h=g
i=f
goto b
aI: *_i32(a,uint32(b)+276)=1
goto aJ
aN:cO= *_i32(a,uint32(e)+92)
*_i32(a,uint32(e)+92)=cO|134217728
goto j
aK:if bp&8704!=0{goto aN
}
if aB!=2{goto j
}
cL= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+40)=cL|134217728
goto j
P:cY= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[cY].(func(*base.Module,int32))(m,h)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto Q
R:Fn16142(m,i)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto S
A:bs= *_i32(a,uint32(t)+8)
if bs!=0{L=bs
goto q
}
aD=t
aO:bt= *_i32(a,uint32(aD)+4)
if bt!=0{L=bt
goto q
}
bu= *_i32(a,uint32(aD))
if bu!=0{aD=bu
goto aO
}
goto p
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
