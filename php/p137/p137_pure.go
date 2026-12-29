//go:build !arm64 && !amd64

package p137
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p136"
"unsafe"
)
func Fn911(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,N,bQ,bR,bS,bT,bU,bV,O,aq,ar,bW,bX,as,bY,P int32
var at,au,Q,bZ,av,aw,ax,x,k,c,ay,az,R,b0,b1,b2 int32
var n,b3,y,b4,aA,aB,l,aC,b5,S,aD,b6,aE,b7,b8,o int32
var b9,aF,aG,aH,aI,T,g,aJ,U,ca,cb,z,aK,cc,cd,ce int32
var cf,aL,V,d,cg,ch,ci,aM,aN,p,b,A,cj,aO,aP,e int32
var ck,aQ,aR,W,X,cl,aS,aT,cm,aU,cn,aV,aW,aX,co,aY int32
var cp,cq,B,cr,cs,q,aZ,C,a0,ct,cu,a1,a2,Y,Z,a3 int32
var aa,cv,h,ab,D,a4,a5,cw,cx,cy,a6,a7,a8,a9,ac,ba int32
var ad,ae,bb,r,bc,bd,be,bf,E,cz,cA,cB,bg,F,cC,G int32
var i,H,bh,bi,cD,cE,cF,bj,bk,bl,bm,af,bn,ag,ah,bo int32
var s,bp,ai,cG,I,cH,cI,cJ,cK,t,cL,bq,br,bs,bt,aj int32
var j,bu,ak,cM,cN,J,bv,al,cO,f,am,K,bw,bx,cP,cQ int32
var cR,by,bz,bA,bB,an,bC,ao,ap,bD,u,bE,v int32
var cS,cT,cU,bF,bG,bH,cV,bI,cW,bJ,cX,bK,cY,cZ,bL,c0 int64
var c1,bM,c2,c3,c4,c5,bN,L,bO,c6,c7,bP,c8,c9,da,db int64
var dc float64
_,_,_=b3,b9,cL
w=0
N=1
if l0==w{v=N
goto c
}
bQ= *_i32(a,uint32(l0))
cS= *_i64(a,uint32(bQ)+48)
cT=Fn934(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[0]))
if bS==0{goto z
}
A:O= *_i32(a,uint32(l0))
cU= *_i64(a,uint32(O)+48)
aq=base.B2i32(cU<=cS)
if aq==0{goto B
}
bX= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(bX)+12)
dc= *_f64(a,uint32(l0)+40)
bY=base.I32_div_u_s(as,int32(100))
P=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(dc,base.F64_convert_i32_u(bY)),base.F64_convert_i32_u(l1)))
if uint32(P)<uint32(as){goto C
}
Fn910(m,l0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(l0))
cJ= *_i32(a,uint32(cI)+128)
if cJ==0{goto b
}
cK=m.G0
t=cK-16
m.G0=t
*_i64(a,uint32(t)+8)=0
bO=1000000000
cL=Fn37745(m,0,bO,t+8)
a=m.M
c6= *_i64(a,uint32(t)+8)
c7=base.I64_div_u_s(c6,bO)
m.G0=t+16
bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(bq)+128)
if br==0{goto b
}
bs=br
bt=bq+128
D:aj= *_i32(a,uint32(l0))
j=bs+aj
bP= *_i64(a,uint32(l0)+24)
if bP!=0{goto E
}
da= *_i64(a,uint32(j)+16)
if da<=0{goto e
}
J=j
j:bv= *_i32(a,uint32(J))
if bv!=0{bs=bv
bt=J
goto D
}
b:al= *_i32(a,uint32(l0))
db= *_i64(a,uint32(al)+48)
*_i64(a,uint32(al)+48)=db+1
cO= *(*int32)(unsafe.Add(a,_consts[0]))
if cO!=0{v=N
goto c
}
f=al
F:am=0
K= *_i32(a,uint32(f))
bw=K&128
bx=K&15
if bx==am{ao=am
ap=am
goto f
}
cP=28255056
cQ= *(*int32)(unsafe.Add(a,_consts[1]))
if cQ!=cP{goto G
}
H:cR= *(*int32)(unsafe.Add(a,_consts[2]))
by= *_i32(a,uint32(f)+4)
if cR!=by&1073741823{goto k
}
if K&3!=1{goto l
}
bz= *_i32(a,uint32(f)+20)
if bz==0{goto l
}
*_i32(a,uint32(f)+20)=bz-1
I:v=aq
c:return v
a:return 0
z:bT= *_i32(a,uint32(l0))
bU=Fn876(m,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{v=N
goto c
}
goto A
B:ar=0
bW= *(*int32)(unsafe.Add(a,_consts[0]))
if bW==ar{f=O
goto F
}
v=ar
goto c
C:at= *_i32(a,uint32(l0)+16)
if at!=0{goto J
}
aE=O
K:b7= *_i32(a,uint32(aE)+128)
if b7==0{goto m
}
b8=m.G0
o=b8-16
m.G0=o
*_i64(a,uint32(o)+8)=0
bL=1000000000
b9=Fn37745(m,0,bL,o+8)
a=m.M
c0= *_i64(a,uint32(o)+8)
c1=base.I64_div_u_s(c0,bL)
m.G0=o+16
aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF)+128)
if aG==0{goto m
}
aH=aG
aI=aF+128
L:T= *_i32(a,uint32(l0))
g=aH+T
bM= *_i64(a,uint32(l0)+24)
if bM!=0{goto M
}
c4= *_i64(a,uint32(g)+16)
if c4<=0{goto g
}
z=g
n:aK= *_i32(a,uint32(z))
if aK!=0{aH=aK
aI=z
goto L
}
m:cc= *_i32(a,uint32(l0)+8)
cd= *_i32(a,uint32(cc)+20)
ce= *_i32(a,uint32(cd)+28)
if uint32(ce)<uint32((P+23)&-8){goto N
}
aL= *_i32(a,uint32(l0))
c5= *_i64(a,uint32(aL)+56)
*_i64(a,uint32(aL)+56)=c5+1
V= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(V)+20)
cg=Fn876(m,d)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=0{goto O
}
P:bd=0
be=(P+23)& -8
bf= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(bf)+20)
cz= *_i32(a,uint32(E)+28)
if uint32(cz)<uint32(be){ai=bd
goto o
}
cA=Fn876(m,E)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{ai=bd
goto o
}
bg=32
Q:F= *_i32(a,uint32(bg+E)+8)
if F!=0{goto R
}
S:G=0
i= *_i32(a,uint32(bf)+20)
H= *_i32(a,uint32(i))
bh=H&128
bi=H&15
if bi==G{ag=G
ah=G
goto h
}
cD=28255056
cE= *(*int32)(unsafe.Add(a,_consts[1]))
if cE!=cD{goto T
}
U:cF= *(*int32)(unsafe.Add(a,_consts[2]))
bj= *_i32(a,uint32(i)+4)
if cF!=bj&1073741823{goto p
}
if H&3!=1{goto q
}
bk= *_i32(a,uint32(i)+20)
if bk==0{goto q
}
*_i32(a,uint32(i)+20)=bk-1
V:ai=base.B2i32(F!=G)
o:if ai==0{goto W
}
I= *_i32(a,uint32(l0))
L=0
*_i64(a,uint32(I)+120)=L
*_i64(a,uint32(I)+112)=L
*_i64(a,uint32(I)+104)=L
*_i64(a,uint32(I)+96)=L
goto b
J:au=at
Q=w
X:bZ= *_i32(a,uint32(l0)+4)
av=bZ+Q<<2
aw= *_i32(a,uint32(av))
if aw!=0{goto Y
}
S=au
Z:aD=Q+1
if uint32(aD)<uint32(S){au=S
Q=aD
goto X
}
b6= *_i32(a,uint32(l0))
aE=b6
goto K
Y:ax=aw
x=av
aa:k= *_i32(a,uint32(l0))
c=ax+k
bF= *_i64(a,uint32(c)+8)
if bF!=0{goto ab
}
bG= *_i64(a,uint32(l0)+32)
if bG==0{goto ac
}
bH=bG
ay=56
ad:cV= *_i64(a,uint32(c+ay))
if cT<=cV+bH{goto ae
}
az= *_i32(a,uint32(c)+4)
R= *_i32(a,uint32(c))
*_i32(a,uint32(az+k))=R
if R!=0{goto af
}
ag:bI= *_i64(a,uint32(k)+80)
if bI!=0{goto ah
}
ai:bJ= *_i64(a,uint32(k)+72)
if bJ!=0{goto aj
}
ak:cX= *_i64(a,uint32(c)+16)
if cX<=0{goto al
}
b2=m.G0
n=b2-16
m.G0=n
*_i64(a,uint32(n)+8)=0
bK=1000000000
b3=Fn37745(m,0,bK,n+8)
a=m.M
cY= *_i64(a,uint32(n)+8)
cZ=base.I64_div_u_s(cY,bK)
m.G0=n+16
y= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(y)+128)
*_i32(a,uint32(c))=b4
*_i32(a,uint32(c)+4)=128
aA=c-y
*_i32(a,uint32(y)+128)=aA
*_i64(a,uint32(c)+48)=cZ
aB= *_i32(a,uint32(c))
if aB==0{l=x
goto d
}
*_i32(a,uint32(y+aB)+4)=aA
l=x
d:aC= *_i32(a,uint32(l))
if aC!=0{ax=aC
x=l
goto aa
}
b5= *_i32(a,uint32(l0)+16)
S=b5
goto Z
ac:l=c
goto d
ab:bH=bF
ay=32
goto ad
ae:l=c
goto d
af: *_i32(a,uint32(k+R)+4)=az
goto ag
ah:cW= *_i64(a,uint32(c)+64)
*_i64(a,uint32(k)+80)=bI-cW
goto ai
aj: *_i64(a,uint32(k)+72)=bJ-1
goto ak
al:b0= *_i32(a,uint32(l0)+8)
Fn924(m,b0,c)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
l=x
goto d
g:aJ= *_i32(a,uint32(g)+4)
U= *_i32(a,uint32(g))
*_i32(a,uint32(aJ+T))=U
if U!=0{goto am
}
an:ca= *_i32(a,uint32(l0)+8)
Fn924(m,ca,g)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
z=aI
goto n
M:c2= *_i64(a,uint32(g)+16)
if c2<=0{goto g
}
c3= *_i64(a,uint32(g)+48)
if bM<c1-c3{goto g
}
z=g
goto n
am: *_i32(a,uint32(T+U)+4)=aJ
goto an
N:Fn910(m,l0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
O:ci= *_i32(a,uint32(V)+12)
aM=ci-16
*_i32(a,uint32(d)+40)=aM
*_i32(a,uint32(aM+d)+12)=32
aN= *_i32(a,uint32(d)+48)
if aN==0{aa=w
goto r
}
p=aN
b=d+48
A=w
s:cj= *_i32(a,uint32(b)+8)
if cj==0{goto ao
}
e=p+b
ck= *_i32(a,uint32(e))
if ck==0{goto ap
}
aR=16
W=e+aR
bN= *_i64(a,uint32(W)+16)
if 0<bN{goto t
}
X= *_i32(a,uint32(l0))
cl= *_i32(a,uint32(W)+4)
aS=b+aR-X
*_i32(a,uint32(X+cl))=aS
aT= *_i32(a,uint32(W))
if aT==0{goto t
}
*_i32(a,uint32(X+aT)+4)=aS
t:if bN<=0{goto aq
}
cm= *_i32(a,uint32(b))
aU= *_i32(a,uint32(e))
cn= *_i32(a,uint32(e+aU))
aV=cm
aW=aU
aX=cn
ar:co= *_i32(a,uint32(d)+40)
*_i32(a,uint32(b)+8)=co
*_i32(a,uint32(b)+4)=0
aY=b-d
*_i32(a,uint32(d)+40)=aY
*_i32(a,uint32(b)+12)=32
*_i32(a,uint32(e)+4)=aV
cp= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d+cp)+12)=aY
Y=aX
Z=A
a3=e+aW
as:if Y!=0{p=Y
b=a3
A=Z
goto s
}
aa=Z
r:cv= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=cv+aa
h= *_i32(a,uint32(V)+20)
ab=0
D= *_i32(a,uint32(h))
a4=D&128
a5=D&15
if a5==ab{ad=ab
ae=ab
goto i
}
cw=28255056
cx= *(*int32)(unsafe.Add(a,_consts[1]))
if cx!=cw{goto at
}
au:cy= *(*int32)(unsafe.Add(a,_consts[2]))
a6= *_i32(a,uint32(h)+4)
if cy!=a6&1073741823{goto u
}
if D&3!=1{goto v
}
a7= *_i32(a,uint32(h)+20)
if a7==0{goto v
}
*_i32(a,uint32(h)+20)=a7-1
av:goto P
ao:aO=p+b
aP= *_i32(a,uint32(aO))
if aP!=0{p=aP
b=aO
goto s
}
aa=A
goto r
aq:cq= *_i32(a,uint32(e))
B= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e))=B
cr= *_i32(a,uint32(b))
if B!=0{goto aw
}
ax:cs= *_i32(a,uint32(b))
q=b+cs
*_i32(a,uint32(q)+8)=1
*_i32(a,uint32(b)+4)=0
aZ=cq-B
C=cr+aZ
*_i32(a,uint32(q))=C
a0=C+q
ct= *_i32(a,uint32(a0)+8)
if ct!=0{goto ay
}
a2=C
az:Y=a2
Z=aZ+A
a3=q
goto as
ap:aQ=0
aV=p
aW=aQ
aX=aQ
goto ar
aw:base.MemoryCopy(m,b,e,B)
goto ax
ay:cu= *_i32(a,uint32(a0))
a1=cu+C
*_i32(a,uint32(q))=a1
a2=a1
goto az
u:goto av
i:bb=h+4
aA:r= *_i32(a,uint32(bb))
if r==r{goto aB
}
bc=r
aC: *_i32(a,uint32(bb))=bc
if r!=r{goto aA
}
if a5==0{goto w
}
if a4==0{goto w
}
*_i32(a,uint32(ae)+80)=0
w:goto u
at:Fn37797(m)
a=m.M
goto au
v:if a4!=0{goto aD
}
aE:a8=a6<<1&(D<<29)>>31&2147483647
a9= *_i32(a,uint32(h)+12)
ac= *_i32(a,uint32(h)+16)
*_i32(a,uint32(a9))=ac
ba=28255056
if ac==28255128{ad=a8
ae=ba
goto i
}
*_i32(a,uint32(ac-4))=a9
ad=a8
ae=ba
goto i
aD: *(*int32)(unsafe.Add(a,_consts[3]))=h+16
goto aE
aB:bc=ad
goto aC
R:cC= *_i32(a,uint32(F+E))
if uint32(cC)<uint32(be){bg=F
goto Q
}
goto S
p:goto V
h:bo=i+4
aF:s= *_i32(a,uint32(bo))
if s==s{goto aG
}
bp=s
aH: *_i32(a,uint32(bo))=bp
if s!=s{goto aF
}
if bi==0{goto x
}
if bh==0{goto x
}
*_i32(a,uint32(ah)+80)=0
x:goto p
T:Fn37797(m)
a=m.M
goto U
q:if bh!=0{goto aI
}
aJ:bl=bj<<1&(H<<29)>>31&2147483647
bm= *_i32(a,uint32(i)+12)
af= *_i32(a,uint32(i)+16)
*_i32(a,uint32(bm))=af
bn=28255056
if af==28255128{ag=bl
ah=bn
goto h
}
*_i32(a,uint32(af-4))=bm
ag=bl
ah=bn
goto h
aI: *(*int32)(unsafe.Add(a,_consts[3]))=i+16
goto aJ
aG:bp=ag
goto aH
W:Fn910(m,l0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto b
e:bu= *_i32(a,uint32(j)+4)
ak= *_i32(a,uint32(j))
*_i32(a,uint32(bu+aj))=ak
if ak!=0{goto aK
}
aL:cM= *_i32(a,uint32(l0)+8)
Fn924(m,cM,j)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
J=bt
goto j
E:c8= *_i64(a,uint32(j)+16)
if c8<=0{goto e
}
c9= *_i64(a,uint32(j)+48)
if bP<c7-c9{goto e
}
J=j
goto j
aK: *_i32(a,uint32(aj+ak)+4)=bu
goto aL
k:goto I
f:bD=f+4
aM:u= *_i32(a,uint32(bD))
if u==u{goto aN
}
bE=u
aO: *_i32(a,uint32(bD))=bE
if u!=u{goto aM
}
if bx==0{goto y
}
if bw==0{goto y
}
*_i32(a,uint32(ap)+80)=0
y:goto k
G:Fn37797(m)
a=m.M
goto H
l:if bw!=0{goto aP
}
aQ:bA=by<<1&(K<<29)>>31&2147483647
bB= *_i32(a,uint32(f)+12)
an= *_i32(a,uint32(f)+16)
*_i32(a,uint32(bB))=an
bC=28255056
if an==28255128{ao=bA
ap=bC
goto f
}
*_i32(a,uint32(an-4))=bB
ao=bA
ap=bC
goto f
aP: *(*int32)(unsafe.Add(a,_consts[3]))=f+16
goto aQ
aN:bE=ao
goto aO
}
func Fn2487(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,aK,aL,f,aM,aN,aO,aP,aQ,aR,e,aS,c,aT,Q,A int32
var aU,aV,d,R,aW,aX,w,aY,aZ,a0,x,h,B,i,S,g int32
var C,j,k,D,T,a1,a2,a3,U,a4,a5,V,a6,W,a7,a8 int32
var a9,l,E,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,X,bx,Y,F,by,b int32
var y,z,Z,G,aa,ab,ac,bz,bA,bB,bC,ad,bD,ae,bE,bF int32
var bG,bH,af,bI,bJ,ag,bK,ah,bL,ai,bM,bN,n,H,o,bO int32
var bP,aj,ak,bQ,bR,bS,bT,al,bU,am,bV,bW,bX,bY,an,bZ int32
var b0,ao,b1,ap,b2,aq,b3,b4,p,I,J,q,r,b5,ar,s int32
var as,K,b6,at,au,L,t,av,b7,N,b8,b9,O,aw,ax,ca int32
var u,ay,az,cb,cc,cd,ce,aA,cf,aB,cg,ch,ci,cj,aC,ck int32
var cl,aD,cm,aE,cn,aF,co,cp,v,P,aG,cq,cr,cs,ct,cu int32
var cv,cw,cx,aH,cy,cz,aI int32
_=a1
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto l
}
aL=m.G0
f=aL-32
m.G0=f
aM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f)+24)=0
aN= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(f)+4)=aN
*_i32(a,uint32(f)+8)=f+24
*_i32(a,uint32(f))=f+28
aO=Fn11538(m,aM,9599240,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!= -1{goto m
}
n:m.G0=f+32
return
l:base.Wasm_trap_unreachable()
for{}
a:return
m:aQ= *_i32(a,uint32(f)+28)
aR= *_i32(a,uint32(aQ))
e= *_i32(a,uint32(aR-8))
aS= *_i32(a,uint32(f)+24)
c=Fn2485(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if c!=0{goto o
}
aI=2
p: *_i32(a,uint32(l1)+8)=aI
goto n
o:Q= *_i32(a,uint32(e)+uint32(_consts[5]))
A= *_i32(a,uint32(e)+uint32(_consts[6]))
aU= *_i32(a,uint32(e)+uint32(_consts[7]))
if aU!=0{goto q
}
r:aV=m.G0
d=aV-30368
m.G0=d
R= *_i32(a,uint32(e)+uint32(_consts[8]))
aW= *_i32(a,uint32(e)+uint32(_consts[7]))
if aW!=0{goto s
}
h=e
B=0
t:i= *_i32(a,uint32(h)+12)
if i<3{g=1
goto b
}
if uint32(i)<5{g=2
goto b
}
if uint32(i)<9{g=3
goto b
}
if uint32(i)<17{g=4
goto b
}
if uint32(i)<33{g=5
goto b
}
if uint32(i)<65{g=6
goto b
}
if uint32(i)<129{g=7
goto b
}
if uint32(i)<257{goto u
}
S=0
v:g=S
b:C= *_i32(a,uint32(h)+uint32(_consts[9]))
j= *_i32(a,uint32(h)+8)
k= *_i32(a,uint32(h)+4)
D=0
base.MemoryFill(m,d+36,D,int32(30332))
*_i32(a,uint32(d)+uint32(_consts[10]))=1
*_i32(a,uint32(d)+32)=R
*_i32(a,uint32(d)+28)=D
*_i32(a,uint32(d)+24)=j*k
*_i32(a,uint32(d)+12)=j
*_i32(a,uint32(d)+8)=k
*_i64(a,uint32(d)+16)=0
if C<D{goto w
}
T=9154820
x:a1=Fn2654(m,T,6,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn2645(m,k&255,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
U=int32(uint32(k)>>8)
Fn2645(m,U&255,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn2645(m,j&255,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
V=int32(uint32(j)>>8)
Fn2645(m,V&255,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
W=g-1
Fn2645(m,(W<<4|W|128)&255,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn2645(m,0,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn2645(m,0,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
l=h+2064
E=1
y:ba=int32(*_u8(a,uint32(l-2048)))
Fn2645(m,ba,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(l-1024)))
Fn2645(m,bc,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(l)))
Fn2645(m,be,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if int32(uint32(E)>>(uint(g)%32))==0{l=l+4
E=E+1
goto y
}
if 0<=C{goto z
}
A:Fn2645(m,44,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn2645(m,0,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn2645(m,k&255,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn2645(m,U&255,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn2645(m,j&255,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn2645(m,V&255,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if R!=0{goto B
}
X=0
C:Fn2645(m,X,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Y=2
if uint32(g)<=uint32(Y){goto D
}
F=g
E:Fn2645(m,F,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
b=d+8
*_i32(a,uint32(d)+uint32(_consts[11]))=c
y=1
z=F+y
*_i32(a,uint32(d)+uint32(_consts[12]))=z
*_i64(a,uint32(d)+uint32(_consts[10]))=1
*_i64(a,uint32(d)+uint32(_consts[13]))=0
*_i32(a,uint32(b)+28)=z
Z=0
*_i32(a,uint32(d)+uint32(_consts[14]))=Z
G=y<<(uint(z-y)%32)
*_i32(a,uint32(d)+uint32(_consts[15]))=G
aa= -1
*_i32(a,uint32(b)+32)=int32(int64(aa<<(uint(z)%32))^int64(aa))
*_i32(a,uint32(d)+uint32(_consts[16]))=int32(int64(G)+int64(y))
*_i32(a,uint32(d)+uint32(_consts[17]))=int32(int64(G)+int64(int32(2)))
ab= *_i32(a,uint32(b)+16)
if ab==Z{goto F
}
ac=1
*_i32(a,uint32(b)+16)=ab-ac
bz= *_i32(a,uint32(b)+8)
bA= *_i32(a,uint32(b)+12)
bB=Fn2724(m,h,bz,bA)
a=m.M
bC= *_i32(a,uint32(b)+8)
ad=bC+ac
*_i32(a,uint32(b)+8)=ad
bD= *_i32(a,uint32(b))
if ad!=bD{goto c
}
ae=0
*_i32(a,uint32(b)+8)=ae
bE= *_i32(a,uint32(b)+24)
if bE==ae{goto G
}
bG= *_i32(a,uint32(b)+20)
switch bG{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
default:}
c:H=bB
L:o=d+44
base.MemoryFill(m,o,int32(255),int32(20012))
bO= *_i32(a,uint32(d)+uint32(_consts[15]))
Fn2599(m,bO,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aj= *_i32(a,uint32(b)+16)
if aj==0{goto M
}
ak=1
*_i32(a,uint32(b)+16)=aj-ak
bQ= *_i32(a,uint32(b)+8)
bR= *_i32(a,uint32(b)+12)
bS=Fn2724(m,h,bQ,bR)
a=m.M
bT= *_i32(a,uint32(b)+8)
al=bT+ak
*_i32(a,uint32(b)+8)=al
bU= *_i32(a,uint32(b))
if al!=bU{goto d
}
am=0
*_i32(a,uint32(b)+8)=am
bV= *_i32(a,uint32(b)+24)
if bV==am{goto N
}
bX= *_i32(a,uint32(b)+20)
switch bX{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
default:}
d:I=bS
S:if I!= -1{goto T
}
aG=H
U:Fn2599(m,aG,b)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(d)+uint32(_consts[18]))
*_i32(a,uint32(d)+uint32(_consts[18]))=cr+1
cs= *_i32(a,uint32(d)+uint32(_consts[16]))
Fn2599(m,cs,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn2645(m,0,c)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn2645(m,59,c)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if B==0{goto j
}
Fn2713(m,B)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
j:m.G0=d+30368
cx= *_i32(a,uint32(e)+uint32(_consts[7]))
if cx!=0{goto V
}
W:cy= *_i32(a,uint32(c)+24)
m.T0[cy].(func(*base.Module,int32))(m,c)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aI=3
goto p
q: *_i32(a,uint32(e)+uint32(_consts[6]))=1
*_i32(a,uint32(e)+uint32(_consts[5]))=0
goto r
s:aX=m.G0
w=aX-16
m.G0=w
aY=Fn2693(m,e,1,256,w+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(w)+12)
m.G0=w+16
if aY!=0{goto X
}
x=0
Y:if x==0{goto j
}
h=x
B=x
goto t
X:x=a0
goto Y
u:S=8
goto v
w:T=9154827
goto x
z:Fn2645(m,33,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn2645(m,249,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn2645(m,4,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn2645(m,1,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn2645(m,C&255,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn2645(m,0,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto A
B:X=64
goto C
D:F=Y
goto E
F:H= -1
goto L
e: *_i32(a,uint32(b)+12)=n
goto c
G:bF= *_i32(a,uint32(b)+12)
n=bF+1
goto e
K:bN= *_i32(a,uint32(b)+12)
n=bN+2
goto e
J:bL= *_i32(a,uint32(b)+12)
ai=bL+4
*_i32(a,uint32(b)+12)=ai
bM= *_i32(a,uint32(b)+4)
if ai<bM{goto c
}
*_i32(a,uint32(b)+20)=3
n=1
goto e
I:bJ= *_i32(a,uint32(b)+12)
ag=bJ+8
*_i32(a,uint32(b)+12)=ag
bK= *_i32(a,uint32(b)+4)
if ag<bK{goto c
}
ah=2
*_i32(a,uint32(b)+20)=ah
n=ah
goto e
H:bH= *_i32(a,uint32(b)+12)
af=bH+8
*_i32(a,uint32(b)+12)=af
bI= *_i32(a,uint32(b)+4)
if af<bI{goto c
}
*_i32(a,uint32(b)+20)=1
n=4
goto e
M:I= -1
goto S
f: *_i32(a,uint32(b)+12)=p
goto d
N:bW= *_i32(a,uint32(b)+12)
p=bW+1
goto f
R:b4= *_i32(a,uint32(b)+12)
p=b4+2
goto f
Q:b2= *_i32(a,uint32(b)+12)
aq=b2+4
*_i32(a,uint32(b)+12)=aq
b3= *_i32(a,uint32(b)+4)
if aq<b3{goto d
}
*_i32(a,uint32(b)+20)=3
p=1
goto f
P:b0= *_i32(a,uint32(b)+12)
ao=b0+8
*_i32(a,uint32(b)+12)=ao
b1= *_i32(a,uint32(b)+4)
if ao<b1{goto d
}
ap=2
*_i32(a,uint32(b)+20)=ap
p=ap
goto f
O:bY= *_i32(a,uint32(b)+12)
an=bY+8
*_i32(a,uint32(b)+12)=an
bZ= *_i32(a,uint32(b)+4)
if an<bZ{goto d
}
*_i32(a,uint32(b)+20)=1
p=4
goto f
T:J=d+20056
q=H
r=I
Z:b5= *_i32(a,uint32(d)+uint32(_consts[10]))
*_i32(a,uint32(d)+uint32(_consts[10]))=b5+1
ar=r<<4
s=ar^q
as= *_i32(a,uint32(o+s<<2))
K=r<<12+q
if as==K{goto aa
}
if 0<=as{goto ab
}
N=s
ac:Fn2599(m,q,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(d)+uint32(_consts[18]))
*_i32(a,uint32(d)+uint32(_consts[18]))=b9+1
O= *_i32(a,uint32(d)+uint32(_consts[17]))
if O<=4095{goto ad
}
base.MemoryFill(m,o,int32(255),int32(20012))
*_i32(a,uint32(d)+uint32(_consts[13]))=1
ax= *_i32(a,uint32(d)+uint32(_consts[15]))
*_i32(a,uint32(d)+uint32(_consts[17]))=ax+2
Fn2599(m,ax,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
u=r
i:ay= *_i32(a,uint32(b)+16)
if ay==0{goto ae
}
az=1
*_i32(a,uint32(b)+16)=ay-az
cb= *_i32(a,uint32(b)+8)
cc= *_i32(a,uint32(b)+12)
cd=Fn2724(m,h,cb,cc)
a=m.M
ce= *_i32(a,uint32(b)+8)
aA=ce+az
*_i32(a,uint32(b)+8)=aA
cf= *_i32(a,uint32(b))
if aA!=cf{goto g
}
aB=0
*_i32(a,uint32(b)+8)=aB
cg= *_i32(a,uint32(b)+24)
if cg==aB{goto af
}
ci= *_i32(a,uint32(b)+20)
switch ci{case 0:goto ag
case 1:goto ah
case 2:goto ai
case 3:goto aj
default:}
g:P=cd
ak:if P!= -1{q=u
r=P
goto Z
}
aG=u
goto U
aa:b6=int32(*_u16(a,uint32(J+s<<1)))
u=b6
goto i
ab:if q==ar{goto al
}
at=s-5003
am:au=s
an:L=au+at
if L<0{goto ao
}
t=L
ap:av= *_i32(a,uint32(o+t<<2))
if K==av{goto aq
}
if 0<av{au=t
goto an
}
N=t
goto ac
al:at= -1
goto am
ao:t=L+5003
goto ap
aq:b7=int32(*_u16(a,uint32(J+t<<1)))
u=b7
goto i
ad:aw=1
*_i32(a,uint32(d)+uint32(_consts[17]))=O+aw
*_u16(a,uint32(J+N<<(uint(aw)%32)))=uint16(O)
*_i32(a,uint32(o+N<<2))=K
u=r
goto i
ae:P= -1
goto ak
h: *_i32(a,uint32(b)+12)=v
goto g
af:ch= *_i32(a,uint32(b)+12)
v=ch+1
goto h
aj:cp= *_i32(a,uint32(b)+12)
v=cp+2
goto h
ai:cn= *_i32(a,uint32(b)+12)
aF=cn+4
*_i32(a,uint32(b)+12)=aF
co= *_i32(a,uint32(b)+4)
if aF<co{goto g
}
*_i32(a,uint32(b)+20)=3
v=1
goto h
ah:cl= *_i32(a,uint32(b)+12)
aD=cl+8
*_i32(a,uint32(b)+12)=aD
cm= *_i32(a,uint32(b)+4)
if aD<cm{goto g
}
aE=2
*_i32(a,uint32(b)+20)=aE
v=aE
goto h
ag:cj= *_i32(a,uint32(b)+12)
aC=cj+8
*_i32(a,uint32(b)+12)=aC
ck= *_i32(a,uint32(b)+4)
if aC<ck{goto g
}
*_i32(a,uint32(b)+20)=1
v=4
goto h
V:if A==3{goto k
}
if 3<uint32(A){goto k
}
*_i32(a,uint32(e)+uint32(_consts[6]))=A
if uint32(Q)<=10{goto ar
}
aH=0
as: *_i32(a,uint32(e)+uint32(_consts[5]))=aH
k:goto W
ar:aH=Q
goto as
}
func Fn4247(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aC,aD,aE,b,Y,Z,D,aa,i,E,ab,r,aF,ac,aG,ad int32
var F,s,ae,aH,aI,aJ,aK,G,aL,aM,aN,af,aO,aP,d,aQ int32
var aR,aS,t,f,u,j,k,H,ag,v,aT,ah,aU,I,ai,l int32
var J,aj,w,aV,ak,aW,K,al,am,x,an,L,aX,ao,ap,aq int32
var N,ar,n,O,as,y,aY,at,aZ,P,au,o,a0,p,a1,a2 int32
var a3,a4,a5,a6,Q,a7,a8,a9,av,ba,bb,e,bc,bd,be,aw int32
var R,ax,z,bf,A,bg,bh,bi,bj,B,S,bk,T,U,ay,V int32
var q,W,az,C,bl,aA,bm,X,aB,c,bn int32
var g,h int64
_=aX
aC=m.G0
aD=m.G4
if aC-aD<65536{goto d
}
aE=m.G0
m.G0=aE-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto e
}
b=l1
f:Y=int32(*_u8(a,uint32(b)))
switch Y{case 0:goto g
case 1,2,3,4,5,6,7,8,9,10,11,12:B=b
goto c
case 13:goto h
default:}
if Y!=62{B=b
goto c
}
*_i32(a,uint32(l0))=3087
Z= *_i32(a,uint32(l0)+72)
D= *_i32(a,uint32(l0)+68)
aa= *_i32(a,uint32(l0)+76)
i=b-aa
if uint32(Z)<uint32(D+i){goto i
}
ad=aa
F=D
j:if i!=0{goto k
}
l:s= *_i32(a,uint32(l0)+32)
ae=i+F
*_i32(a,uint32(s)+20)=ae
aH= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(s)+16)=aH
*_i32(a,uint32(s)+4)=b
*_i32(a,uint32(l0)+68)=ae
aI=int32(*_u8(a,uint32(l0)+120))
if aI&16==0{goto m
}
G=s
n:aL=int32(*_u8(a,uint32(G)+44))
if aL&1!=0{goto o
}
af=G
p:aO= *_i32(a,uint32(l0)+12)
aP= *_i32(a,uint32(l0)+8)
d=m.T0[aP].(func(*base.Module,int32,int32,int32)int32)(m,l0,af,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto q
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
aS= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aS
c=b+1
b:bn=m.G0
m.G0=bn+32
return c
d:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
t: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
u: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
v: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
e:T=l1
U=l1
x:ay= *_i32(a,uint32(l0)+72)
V= *_i32(a,uint32(l0)+68)
q=T-U
if uint32(ay)<uint32(V+q){goto y
}
X=V
aB=U
z:if q!=0{goto A
}
B: *_i32(a,uint32(l0)+68)=q+X
c=T
goto b
C:bk= *_i32(a,uint32(l0)+76)
T=S
U=bk
goto x
c:S=B+1
if S!=l2{b=S
goto f
}
goto C
g:aq= *_i32(a,uint32(l0)+72)
N= *_i32(a,uint32(l0)+68)
ar= *_i32(a,uint32(l0)+76)
n=b-ar
if uint32(aq)<uint32(N+n){goto D
}
P=N
au=ar
E:if n!=0{goto F
}
G:o=n+P
*_i32(a,uint32(l0)+68)=o
a0=int32(*_u8(a,uint32(l0)+128))
if a0==1{goto H
}
aw= *_i32(a,uint32(l0)+72)
if uint32(aw)<uint32(o+3){goto I
}
A=o
J:bg=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
*_u8(a,uint32(A)+2)=uint8(bg)
bh=int32(*(*uint16)(unsafe.Add(a,_consts[20])))
*_u16(a,uint32(A))=uint16(bh)
*_i32(a,uint32(l0)+76)=b+1
*_i32(a,uint32(l0)+68)=A+3
bi= *_i32(a,uint32(l0)+44)
Fn3912(m,bi,b,45)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
B=b
goto c
h:t= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
u= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto K
}
l=j-u
if uint32(t)<uint32(f+l){goto L
}
K=f
al=u
M:if l!=0{goto N
}
O:am=K+l
*_i32(a,uint32(l0)+68)=am
x=10
*_u8(a,uint32(am-1))=uint8(x)
an=b+2
*_i32(a,uint32(l0)+76)=an
L=int32(*_u8(a,uint32(b)+1))
aX=base.B2i32(L==x)
if L==x{goto P
}
ao=j
Q: *_i32(a,uint32(l0)+76)=ao
if L==x{goto R
}
ap=b
S:B=ap
goto c
i:E= *_i32(a,uint32(l0)+64)
ab=i+Z-E+4096
r=Fn4328(m,E,ab)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto w
}
*_i32(a,uint32(l0)+72)=r+ab
ac=r+(D-E)
*_i32(a,uint32(l0)+68)=ac
aG= *_i32(a,uint32(l0)+76)
ad=aG
F=ac
goto j
a:return 0
k:base.MemoryCopy(m,F,ad,i)
goto l
m:Fn4163(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+32)
G=aK
goto n
o:Fn4164(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0)+32)
af=aN
goto p
q:aR= *_i32(a,uint32(l0)+124)
if aR==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
K:k=b-u
if uint32(t)<uint32(f+k){goto T
}
I=f
ai=u
U:if k!=0{goto V
}
W: *_i32(a,uint32(l0)+4)=3176
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=k+I
c=j
goto b
T:H= *_i32(a,uint32(l0)+64)
ag=k+t-H+4096
v=Fn4328(m,H,ag)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto v
}
*_i32(a,uint32(l0)+72)=v+ag
ah=v+(f-H)
*_i32(a,uint32(l0)+68)=ah
aU= *_i32(a,uint32(l0)+76)
I=ah
ai=aU
goto U
V:base.MemoryCopy(m,I,ai,k)
goto W
L:J= *_i32(a,uint32(l0)+64)
aj=l+t-J+4096
w=Fn4328(m,J,aj)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto u
}
*_i32(a,uint32(l0)+72)=w+aj
ak=w+(f-J)
*_i32(a,uint32(l0)+68)=ak
aW= *_i32(a,uint32(l0)+76)
K=ak
al=aW
goto M
N:base.MemoryCopy(m,K,al,l)
goto O
P:ao=an
goto Q
R:ap=j
goto S
D:O= *_i32(a,uint32(l0)+64)
as=n+aq-O+4096
y=Fn4328(m,O,as)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto t
}
*_i32(a,uint32(l0)+72)=as+y
at=y+(N-O)
*_i32(a,uint32(l0)+68)=at
aZ= *_i32(a,uint32(l0)+76)
P=at
au=aZ
goto E
F:base.MemoryCopy(m,P,au,n)
goto G
H:p= *_i32(a,uint32(l0)+32)
a1= *_i32(a,uint32(p))
if a1!=0{goto X
}
Y: *_i32(a,uint32(p)+20)=o
a3= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(p)+16)=a3
a4=int32(*_u8(a,uint32(l0)+120))
if a4&16==0{goto Z
}
Q=p
aa:a7=int32(*_u8(a,uint32(Q)+44))
if a7&1!=0{goto ab
}
av=Q
ac:ba= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(l0)+8)
e=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,l0,av,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto ad
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
be= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=be
c=l2
goto b
X:a2= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(p)+4)=a2
goto Y
Z:Fn4163(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0)+32)
Q=a6
goto aa
ab:Fn4164(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0)+32)
av=a9
goto ac
ad:bd= *_i32(a,uint32(l0)+124)
if bd==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
I:R= *_i32(a,uint32(l0)+64)
ax=aw-R+4099
z=Fn4328(m,R,ax)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l0)+64)=z
if z==0{goto s
}
*_i32(a,uint32(l0)+72)=z+ax
A=z+(o-R)
goto J
y:W= *_i32(a,uint32(l0)+64)
az=q+ay-W+4096
C=Fn4328(m,W,az)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto r
}
*_i32(a,uint32(l0)+72)=C+az
aA=C+(V-W)
*_i32(a,uint32(l0)+68)=aA
bm= *_i32(a,uint32(l0)+76)
X=aA
aB=bm
goto z
A:base.MemoryCopy(m,X,aB,q)
goto B
}
func Fn4725(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,d,c,T,f,U,t,i,V,u,k,W,v,l,X,w int32
var H,Y,I,J,Z,aa,C,ab,n,ac,D,x,o,ad,y,p int32
var ae,z,K,af,L,N,ag,ah,E,ai,q,aj,ak,al,O,A int32
var F,r,am,an,ao,P,G,ap,Q,aq,ar,as,B,at,au,av int32
var s,R,S,aw,g,h,j,b int32
a=0
if l1==a{goto q
}
d=l0+l1
c=l0
T=a
f=a
r:U=1
t=c+U
i=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if T&U==0{goto s
}
V=i-65
if uint32(V&255)<26{u=V
goto c
}
if uint32((i-97)&255)<=25{goto t
}
if uint32((i-48)&255)<=9{goto u
}
switch i-43{case 0:u=62
goto c
case 1:goto v
case 2:goto w
default:b=a
}
a:return b
q:return 1
x:b=h^1
goto a
b:if uint32(g)<uint32(d){c=g
T=h
f=j
goto r
}
goto x
w:aw=0
if f&1!=0{b=a
goto a
}
g=t
h=aw
j=aw
goto b
i:if s==d{b=a
goto a
}
R=1
S=int32(*(*uint8)(unsafe.Add(e,uint32(s))))
if uint32((S-48)&255)<10{goto y
}
if uint32((S&223-65)&255)<26{goto z
}
switch S-43{case 0,1:g=s
h=R
j=f
goto b
case 2:goto A
default:b=a
goto a
}
B:B=t
C:at=int32(*(*uint8)(unsafe.Add(e,uint32(B))))
if at==38{goto D
}
if 95<=uint32((at-32)&255){b=a
goto a
}
au=B+1
if uint32(au)<uint32(d){B=au
goto C
}
return 1
s:if i==38{goto E
}
if 94<uint32((i-32)&255){b=a
goto a
}
if uint32(t)<uint32(d){goto B
}
return 1
E:av=c
s=t
goto i
c:if t==d{b=a
goto a
}
k=int32(*(*uint8)(unsafe.Add(e,uint32(c)+1)))
W=k-65
if uint32(W&255)<26{v=W
goto d
}
if uint32((k-97)&255)<=25{goto F
}
if uint32((k-48)&255)<=9{goto G
}
switch k-43{case 0:v=62
goto d
case 1:goto H
default:b=a
goto a
}
t:u=i-71
goto c
u:u=i+4
goto c
v:u=63
goto c
d:if c+2==d{b=a
goto a
}
l=int32(*(*uint8)(unsafe.Add(e,uint32(c)+2)))
X=l-65
if uint32(X&255)<26{w=X
goto e
}
if uint32((l-97)&255)<=25{goto I
}
if uint32((l-48)&255)<=9{goto J
}
switch l-43{case 0:w=62
goto e
case 1:goto K
default:b=a
goto a
}
F:v=k-71
goto d
G:v=k+4
goto d
H:v=63
goto d
e:H=255
Y=v&H<<4|u&H<<10
I=w&H
J=Y|int32(uint32(I)>>2)
Z=64512
aa=J&Z
if(f|base.B2i32(Y&Z==56320))&1==0{goto L
}
if(f^-1|base.B2i32(aa!=56320))&1!=0{b=a
goto a
}
j:if c+3==d{b=a
goto a
}
C=(f^1)&base.B2i32(aa==55296)
ab=c+4
n=int32(*(*uint8)(unsafe.Add(e,uint32(c)+3)))
ac=n-65
if uint32(ac&255)<26{x=ac
goto f
}
if uint32((n-97)&255)<=25{goto M
}
if uint32((n-48)&255)<=9{goto N
}
switch n-43{case 0:x=62
goto f
case 1:goto O
case 2:goto P
default:b=a
goto a
}
I:w=l-71
goto e
J:w=l+4
goto e
K:w=63
goto e
L:if J==38{goto j
}
if uint32((J-127)&65535)<65441{goto j
}
b=a
goto a
f:if ab==d{b=a
goto a
}
o=int32(*(*uint8)(unsafe.Add(e,uint32(c)+4)))
ad=o-65
if uint32(ad&255)<26{y=ad
goto g
}
if uint32((o-97)&255)<=25{goto Q
}
if uint32((o-48)&255)<=9{goto R
}
switch o-43{case 0:y=62
goto g
case 1:goto S
default:b=a
goto a
}
M:x=n-71
goto f
N:x=n+4
goto f
O:x=63
goto f
P:D=0
if C|base.B2i32(I&3!=D)==D{g=ab
h=D
j=D
goto b
}
b=a
goto a
g:if c+5==d{b=a
goto a
}
p=int32(*(*uint8)(unsafe.Add(e,uint32(c)+5)))
ae=p-65
if uint32(ae&255)<26{z=ae
goto h
}
if uint32((p-97)&255)<=25{goto T
}
if uint32((p-48)&255)<=9{goto U
}
switch p-43{case 0:z=62
goto h
case 1:goto V
default:b=a
goto a
}
Q:y=o-71
goto g
R:y=o+4
goto g
S:y=63
goto g
h:K=255
af=x&K<<8|I<<14
L=z&K
N=af|y&K<<2|int32(uint32(L)>>4)
ag=64512
ah=N&ag
if C|base.B2i32(af&ag==56320)==0{goto W
}
if C^1|base.B2i32(ah!=56320)!=0{b=a
goto a
}
k:if c+6==d{b=a
goto a
}
E=(C^1)&base.B2i32(ah==55296)
ai=c+7
q=int32(*(*uint8)(unsafe.Add(e,uint32(c)+6)))
aj=q-65
if uint32(aj&255)<26{O=aj
goto l
}
if uint32((q-97)&255)<=25{goto X
}
ak=255
if uint32((q-48)&ak)<=9{goto Y
}
al=q-43
if 2<uint32(al&255){O=ak
goto l
}
O=int32(base.Ui32(int32(16531262))>>(uint(al<<3&248)%32))
l:A=O&255
m:if 252<=uint32(A){goto Z
}
if ai==d{b=a
goto a
}
r=int32(*(*uint8)(unsafe.Add(e,uint32(c)+7)))
am=r-65
if uint32(am&255)<26{P=am
goto n
}
if uint32((r-97)&255)<=25{goto aa
}
an=255
if uint32((r-48)&an)<=9{goto ab
}
ao=r-43
if 2<uint32(ao&255){P=an
goto n
}
P=int32(base.Ui32(int32(16531262))>>(uint(ao<<3&248)%32))
n:G=P&255
o:if 251<uint32(G){b=a
goto a
}
ap=A<<6|L<<12
Q=ap|G
aq=64512
ar=Q&aq
if E|base.B2i32(ap&aq==56320)==0{goto ac
}
if E^1|base.B2i32(ar!=56320)!=0{b=a
goto a
}
p:as=1
g=c+8
h=as
j=(E^as)&base.B2i32(ar==55296)
goto b
T:z=p-71
goto h
U:z=p+4
goto h
V:z=63
goto h
W:if N&65535==38{goto k
}
if uint32((N-127)&65535)<65441{goto k
}
b=a
goto a
X:A=(q-71)&255
goto m
Y:A=(q+4)&255
goto m
Z:F=0
if E|(base.B2i32(L&15!=F)|base.B2i32(253<uint32(A)))==F{g=ai
h=F
j=F
goto b
}
b=a
goto a
aa:G=(r-71)&255
goto o
ab:G=(r+4)&255
goto o
ac:if Q&65535==38{goto p
}
if uint32((Q-127)&65535)<65441{goto p
}
b=a
goto a
D:av=B
s=B+1
goto i
y:g=s
h=R
j=f
goto b
z:g=s
h=R
j=f
goto b
A:g=av+2
h=0
j=f
goto b
}
func Fn5364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,a5,a6,a7,b,d,Z,aa,D,a8,a9,ba,bb,bc,bd,E int32
var ab,ac,be,ad,ae,bf,bg,F,af,c,G,bh,ag,q,ah,bi int32
var bj,bk,bl,bm,ai,i,aj,v,bn,bo,bp,bq,br,bs,H,bt int32
var I,J,bu,ak,w,bv,bw,bx,by,bz,K,al,L,N,O,bA int32
var bB,bC,am,x,an,ao,bD,bE,bF,bG,bH,g,l,y,ap,z int32
var j,aq,A,B,ar,as,bI,at,au,av,bJ,aw,P,Q,ax,R int32
var bK,k,bL,ay,r,az,aA,S,aB,aC,aD,aE,aF,aG,aH,T int32
var U,n,aI,aJ,aK,aL,aM,aN,bM,s,C,bN,aO,V,W,bO int32
var bP,aP,aQ,bQ,aR,aS,X,bR,bS,bT,bU,bV,bW,Y,bX,aT int32
var bY,e,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,f,aU int32
var cb,cc,cd,aV,o,ce,aW,cf,aX,cg,aY,t,ch,aZ,ci,cj int32
var ck,cl,cm,cn,a0,h,a1,co,cp,cq,cr,cs,ct,a2,a3,p int32
var a4 int64
u=0
a5=m.G0
a6=m.G4
if a5-a6<65536{goto i
}
a7=m.G0
b=a7-112
m.G0=b
d= *_i32(a,uint32(l0))
if d==0{p=u
goto c
}
Z= *_i32(a,uint32(d))
if Z==0{p=u
goto c
}
aa= *_i32(a,uint32(Z)+48)
if aa==0{p=u
goto c
}
D=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,d,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if D==0{p=u
goto c
}
a9=int32(*_u8(a,uint32(d)+16))
if a9&1!=0{goto j
}
bc=Fn11440(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
E=bc
k:ab=d+l1<<2+52
*_i32(a,uint32(ab))=E
ac=1
be=int32(*_u8(a,uint32(d)+16))
ad=be&ac
if ad!=0{goto l
}
ae=3974
m:Fn13253(m,E,8,ae,ad)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
base.MemoryFill(m,b+4,int32(0),int32(92))
bg= *(*int32)(unsafe.Add(a,_consts[21]))
F=bg<<2
af= *_i32(a,uint32(D))
if af==0{p=ac
goto c
}
c=D
G=af
n:bh= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+60)=bh
ag=1
*_u8(a,uint32(b)+4)=uint8(ag)
q=Fn37997(m,G)
a=m.M
ah=(q+28)& -8
bi=int32(*_u8(a,uint32(d)+16))
if bi&ag!=0{goto o
}
bl=Fn11462(m,ah)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ai=22
i=bl
p: *_i32(a,uint32(i)+16)=q
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+4)=ai
*_i32(a,uint32(i))=1
aj=i+20
if q!=0{goto q
}
r:v=0
*_u8(a,uint32(q+aj))=uint8(v)
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+20)=v
bn= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+16)=bn
if F==v{H=v
goto e
}
bo=int32(*_u8(a,uint32(d)+16))
if bo&1!=0{goto s
}
br=Fn11470(m,F,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
H=br
e: *_i32(a,uint32(b)+40)=H
*_i32(a,uint32(b)+44)=0
bt= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+48)=base.B2i32(bt!= -1)
a4= *_i64(a,uint32(c)+16)
if a4==0{goto t
}
I=base.I32_wrap_i64(a4)|524288
u: *_i32(a,uint32(b)+8)=I|2048
J= *_i32(a,uint32(c)+8)
if J!=0{goto v
}
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+32)=0
f:g=b+4
l=0
*_u8(a,uint32(g)+3)=uint8(l)
*_u16(a,uint32(g)+1)=uint16(l)
y= *_i32(a,uint32(g)+28)
if y==l{goto d
}
ap=12
z= *_i32(a,uint32(g)+20)
if uint32(ap)<=uint32(z){goto w
}
j=z
x:if z==0{k=l
goto g
}
aq= *_i32(a,uint32(g))
if z!=1{goto y
}
ax=aq
R=l
z:bK= *_i32(a,uint32(y+R*20)+8)
*_i32(a,uint32(g))=int32(int64(int32(uint32(bK)>>19)&192<<(uint(R<<1+2)%32))|int64(ax))
k=j
g:bL=int32(*_u8(a,uint32(g)+5))
if bL&64==0{goto d
}
ay= *_i32(a,uint32(y+k*20)+8)
if ay&100663296==0{goto d
}
if 11<uint32(k){goto d
}
r=int32(uint32(ay)>>19)&192
az= *_i32(a,uint32(g))
aA=(0-j)&3
if aA!=0{goto A
}
T=k
U=az
B:if 3<=uint32(j-9){goto C
}
aN=U
D: *_i32(a,uint32(g))=aN
d:bM= *_i32(a,uint32(c))
s=Fn37997(m,bM)
a=m.M
C=Fn11462(m,s+1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aO= *_i32(a,uint32(c))
if s!=0{goto E
}
F:bQ=0
*_u8(a,uint32(C+s))=uint8(bQ)
aR= *_i32(a,uint32(ab))
*_i32(a,uint32(b)+104)=13
aS=0
*_i32(a,uint32(b)+96)=aS
X=Fn13291(m,aR,C,s,b+96)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if X!=0{goto G
}
aT=aS
H:Fn11415(m,C)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
e= *_i32(a,uint32(c))
bZ=Fn37990(m,8423784,e)
a=m.M
if bZ==0{f=23278416
goto b
}
b0=Fn37990(m,8947539,e)
a=m.M
if b0==0{f=23278424
goto b
}
b1=Fn37990(m,8423732,e)
a=m.M
if b1==0{f=23278432
goto b
}
b2=Fn37990(m,8947490,e)
a=m.M
if b2==0{f=23278440
goto b
}
b3=Fn37990(m,8410353,e)
a=m.M
if b3==0{f=23278448
goto b
}
b4=Fn37990(m,9021104,e)
a=m.M
if b4==0{f=23278456
goto b
}
b5=Fn37990(m,8895434,e)
a=m.M
if b5==0{f=23278464
goto b
}
b6=Fn37990(m,8762248,e)
a=m.M
if b6==0{f=23278472
goto b
}
b7=Fn37990(m,8807825,e)
a=m.M
if b7==0{f=23278480
goto b
}
b8=Fn37990(m,8894987,e)
a=m.M
if b8==0{f=23278488
goto b
}
b9=Fn37990(m,8733231,e)
a=m.M
if b9==0{f=23278496
goto b
}
ca=Fn37990(m,8722135,e)
a=m.M
if ca!=0{goto h
}
f=23278504
b:aU= *_i32(a,uint32(f)+4)
if aU==0{goto h
}
cb= *(*int32)(unsafe.Add(a,_consts[24]))
cc= *_i32(a,uint32(cb)+336)
cd=int32(*_u8(a,uint32(d)+16))
aV=0
o=Fn11708(m,aT+32,cc,2,cd&1,aV,aV)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[24]))
cf= *_i32(a,uint32(aW)+340)
*_i32(a,uint32(o)+32)=cf
aX= *_i32(a,uint32(aW)+376)
*_i32(a,uint32(o)+40)=aX
cg= *_i32(a,uint32(aX)+4)
if cg&64!=0{goto I
}
aY=262
J: *_i32(a,uint32(o)+48)=aY
*_i32(a,uint32(b))=aU
t=Fn13850(m,b+96,0,9086856,b)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aZ=(t+28)& -8
ci= *_i32(a,uint32(b)+96)
cj=int32(*_u8(a,uint32(d)+16))
if cj&1!=0{goto K
}
cm=Fn11462(m,aZ)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
a0=22
h=cm
L: *_i32(a,uint32(h)+16)=t
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+4)=a0
*_i32(a,uint32(h))=1
a1=h+20
if t!=0{goto M
}
N:co=0
*_u8(a,uint32(t+a1))=uint8(co)
cp= *_i32(a,uint32(b)+96)
Fn11415(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *(*int32)(unsafe.Add(a,_consts[24]))
cs= *_i32(a,uint32(cr)+112)
*_i32(a,uint32(o)+64)=h
*_i32(a,uint32(o)+56)=cs
ct= *_i32(a,uint32(h)+4)
if ct&64!=0{goto O
}
a2=262
P: *_i32(a,uint32(o)+72)=a2
h:a3= *_i32(a,uint32(c)+32)
if a3!=0{c=c+32
G=a3
goto n
}
p=1
c:m.G0=b+112
return p
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:ba=Fn11413(m,56)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
E=ba
goto k
l:ae=3973
goto m
o:bj=Fn11413(m,ah)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ai=150
i=bj
goto p
q:base.MemoryCopy(m,aj,G,q)
goto r
s:bp=Fn11492(m,F,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
H=bp
goto e
t:I=524289
goto u
v:bu= *_i32(a,uint32(c)+12)
if I&16384!=0{goto Q
}
ak=1
R:w=bu+ak
bv=int32(*_u8(a,uint32(d)+16))
if bv&1!=0{goto S
}
by=Fn11465(m,w,20,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
K=by
T:if w!=0{goto U
}
V: *_i32(a,uint32(b)+32)=K+20
x= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+24)=x
an= *_i32(a,uint32(J))
if an== -1{goto W
}
ao=an
X: *_i32(a,uint32(b)+28)=ao
bD=int32(*_u8(a,uint32(J)+11))
if bD&6!=0{goto Y
}
Z:bF= *_i32(a,uint32(c)+8)
bG=int32(*_u8(a,uint32(bF+x<<4)+11))
if bG&8==0{goto f
}
*_i32(a,uint32(b)+24)=x-1
bH= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bH|16384
goto f
Q:ak=2
goto R
S:bw=Fn11466(m,w,20,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
K=bw
goto T
U:al=0
L=al
N=al
O=K
aa:bA= *_i32(a,uint32(c)+8)
bB=int32(*_u8(a,uint32(d)+16))
Fn11585(m,O,bA+L,base.B2i32(N==0),bB&1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
am=N+1
if w!=am{L=L+16
N=am
O=O+20
goto aa
}
goto V
W:ao=x
goto X
Y:bE= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bE|4096
goto Z
w:j=ap
goto x
y:A=y+28
B=2
ar=aq
as=l
ab:bI= *_i32(a,uint32(A-20))
at=19
au=192
av=int32(int64(int32(uint32(bI)>>(uint(at)%32))&au<<(uint(B)%32))|int64(ar))
*_i32(a,uint32(g))=av
bJ= *_i32(a,uint32(A))
aw=2
P=int32(int64(int32(uint32(bJ)>>(uint(at)%32))&au<<(uint(B+aw)%32))|int64(av))
*_i32(a,uint32(g))=P
Q=as+aw
if j&14!=Q{A=A+40
B=B+4
ar=P
as=Q
goto ab
}
if j&1==0{k=j
goto g
}
ax=P
R=Q
goto z
A:S=k<<1+2
aB=k
aC=az
aD=aA
ac:aE=1
aF=aB+aE
aG=int32(int64(aC)|int64(r<<(uint(S)%32)))
aH=aD-aE
if aH!=0{S=S+2
aB=aF
aC=aG
aD=aH
goto ac
}
T=aF
U=aG
goto B
C:n=T<<1+8
aI=U
aJ=T-12
ad:aK=4
aL=int32(int64(int32(int64(int32(int64(int32(int64(aI)|int64(r<<(uint(n-6)%32))))|int64(r<<(uint(n-aK)%32))))|int64(r<<(uint(n-2)%32))))|int64(r<<(uint(n)%32)))
aM=aJ+aK
if aM!=0{n=n+8
aI=aL
aJ=aM
goto ad
}
aN=aL
goto D
E:V=aO
W=C
ae:bO=int32(*_u8(a,uint32(V)))
bP=int32(*_u8(a,uint32(bO)+uint32(_consts[25])))
*_u8(a,uint32(W))=uint8(bP)
aP=1
aQ=V+aP
if uint32(aQ)<uint32(aO+s){V=aQ
W=W+aP
goto ae
}
goto F
G:bS=int32(*_u8(a,uint32(aR)+4))
if bS&128!=0{goto af
}
bV=Fn11443(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Y=bV
ag: *_i32(a,uint32(X))=Y
base.MemoryCopy(m,Y,b+4,int32(92))
bX= *_i32(a,uint32(X))
aT=bX
goto H
af:bT=Fn11413(m,92)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Y=bT
goto ag
I:aY=6
goto J
K:ck=Fn11413(m,aZ)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
a0=150
h=ck
goto L
M:base.MemoryCopy(m,a1,ci,t)
goto N
O:a2=6
goto P
}
func Fn5376(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aF,b,R,S,k,aG,aH,d,aI,aJ,g,aK,aL,aM,aN,aO int32
var aP,aQ,aR,c,T,U,w,V,x,y,aS,z,A,B,W,X int32
var Y,C,Z,D,aa,ab,aT,aU,aV,aW,aX,aY,aZ,a0,ac,h int32
var a1,a2,ad,ae,a3,af,l,i,a4,ag,ah,j,e,a5,ai,a6 int32
var a7,aj,a8,ak,a9,al,am,p,ba,an,E,q,r,bb,bc,bd int32
var be,ao,bf,bg,s,t,ap,bh,F,G,bi,H,I,J,aq,ar int32
var as,K,at,L,au,av,bj,bk,bl,bm,n,bn,bo,aw,bp,bq int32
var ax,br,bs,bt,bu,bv,o,bw,bx,ay,by,bz,bA,az,bB,bC int32
var bD,bE,bF,N,bG,bH,bI,bJ,bK,bL,bM,bN,O,bO,bP,bQ int32
var u,aA,bR,aB,bS,bT,bU,bV,bW,aC,bX,bY,bZ,b0,P,aD int32
var f int32
var b1,Q,b2,b3,v,b4,b5,b6,aE,b7,b8 int64
_,_,_,_=aT,bz,bX,bZ
aF=m.G0
b=aF-32
m.G0=b
if l2!=0{goto s
}
R=24
t:S= *_i32(a,uint32(l1+R))
if S!=0{d=S
goto h
}
k=Fn11440(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn13253(m,k,13,3995,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if l2!=0{goto u
}
*_i32(a,uint32(l1)+24)=k
d=k
h:aI=int32(*_u8(a,uint32(l0)+8))
if aI==10{goto v
}
g=l0
w:aK=int32(*_u16(a,uint32(l0)+64))
switch aK-1{case 0:goto x
case 1:goto y
default:case 4:goto z
}
b: *_i32(a,uint32(l0)+68)=l2
*_i32(a,uint32(l0)+60)=l1
c= *_i32(a,uint32(l0)+40)
if l2==0{goto A
}
if c==0{goto B
}
a0=int32(*_u8(a,uint32(c)+20))
if a0==58{goto f
}
ac= *_i32(a,uint32(c)+16)
h=Fn11462(m,(ac+29)&-8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=58
*_u8(a,uint32(h)+20)=uint8(a2)
ad=1
*_i32(a,uint32(h)+16)=ac+ad
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
ae= *_i32(a,uint32(l0)+40)
a3= *_i32(a,uint32(ae)+16)
af=a3+ad
if af!=0{goto C
}
D: *_i32(a,uint32(l0)+40)=h
j=h
i:e= *_i32(a,uint32(l1)+20)
if e==0{goto d
}
a5= *_i32(a,uint32(l1)+88)
if a5!=0{goto d
}
if j==0{goto E
}
ao= *_i32(a,uint32(e)+20)
if ao!=0{goto F
}
G:bj= *_i32(a,uint32(l1)+64)
Fn5342(m,bj,l1,9399926,9056163)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
j:n= *_i32(a,uint32(l0)+40)
if n==0{goto H
}
bn=int32(*_u8(a,uint32(n)+4))
if bn&64!=0{goto e
}
bo= *_i32(a,uint32(n))
aw=bo-1
*_i32(a,uint32(n))=aw
if aw!=0{goto e
}
Fn11415(m,n)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
e:aD=0
*_i32(a,uint32(l0)+40)=aD
f=aD
c:m.G0=b+32
return f
s:R=16
goto t
a:return 0
u: *_i32(a,uint32(l1)+16)=k
d=k
goto h
v:aJ= *_i32(a,uint32(l0))
g=aJ+8
goto w
z:aQ=int32(*_u8(a,uint32(g)+8))
if aQ!=4{goto b
}
Fn13645(m,g)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
x:aO=int32(*_u8(a,uint32(g)+8))
if aO&254!=2{goto b
}
Fn13640(m,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
y:b1= *_i64(a,uint32(l0)+48)
if 0<b1{goto b
}
aL=int32(*_u8(a,uint32(g)+8))
switch aL-1{case 0,5:goto b
default:}
aM=Fn13648(m,g)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto b
}
f=0
goto c
d:bq= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(bq)+20)
if ax==0{goto k
}
br=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,6)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto k
}
bt=Fn37990(m,l1+8,9432357)
a=m.M
if bt!=0{goto I
}
J:o= *_i32(a,uint32(l0)+40)
if o==0{goto K
}
bw=int32(*_u8(a,uint32(o)+4))
if bw&64!=0{goto e
}
bx= *_i32(a,uint32(o))
ay=bx-1
*_i32(a,uint32(o))=ay
if ay!=0{goto e
}
Fn11415(m,o)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto e
f:l= *_i32(a,uint32(c)+16)
i=Fn11462(m,(l+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(i)+16)=l
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ag=i+20
if l!=0{goto L
}
M: *_i32(a,uint32(l0)+40)=i
ah=0
*_u8(a,uint32(ag+l))=uint8(ah)
if l2==ah{goto d
}
j=i
goto i
A:if c==0{goto d
}
T= *_i32(a,uint32(l1)+28)
if T==0{goto f
}
U= *_i32(a,uint32(l1)+32)
if 0<U{goto N
}
b3= *_i64(a,uint32(l0)+32)
if b3!= -1{goto f
}
O: *_i32(a,uint32(b))=c+20
ab=0
aT=Fn13850(m,b+16,ab,9005605,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l1)+64)
aW= *_i32(a,uint32(b)+16)
Fn5342(m,aV,l1,9431854,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+16)
Fn11415(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=ab
goto c
N:w=T
V=U
Q=0
P:x= *_i32(a,uint32(w))
if c!=x{goto Q
}
R: *_i64(a,uint32(l0)+32)=Q
S:b2= *_i64(a,uint32(l0)+32)
if b2== -1{goto O
}
goto f
l:aa=V-1
if aa!=0{w=w+24
V=aa
Q=Q+1
goto P
}
goto S
Q:y= *_i32(a,uint32(x)+16)
aS= *_i32(a,uint32(c)+16)
if y!=aS{goto l
}
z=0
if y==z{D=z
goto m
}
A=x+20
B=c+20
W=y
T:X=int32(*_u8(a,uint32(A)))
Y=int32(*_u8(a,uint32(B)))
if X==Y{goto U
}
D=X-Y
m:if D!=0{goto l
}
goto R
U:C=1
Z=W-C
if Z!=0{A=A+C
B=B+C
W=Z
goto T
}
D=z
goto m
B:j=0
goto i
C:base.MemoryCopy(m,h+21,ae+20,af)
goto D
L:base.MemoryCopy(m,ag,c+20,l)
goto M
V: *_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(t)
goto d
E:v= *_i64(a,uint32(l0)+32)
ai=0
a6=int32(*_u8(a,uint32(e)+8))
if a6&4!=0{goto W
}
ak= *_i32(a,uint32(e)+16)
a9= *_i32(a,uint32(e)+12)
al= *_i32(a,uint32(ak+(a9|base.I32_wrap_i64(v))<<2))
if al== -1{E=ai
goto g
}
am=al
X:p=am+ak
b5= *_i64(a,uint32(p)+16)
if b5!=v{goto n
}
ba= *_i32(a,uint32(p)+24)
if ba!=0{goto n
}
q=p
o:if q!=0{goto Y
}
bd= *_i32(a,uint32(l1)+64)
Fn5342(m,bd,l1,9399926,9056163)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto j
g:q=E
goto o
W:b4=int64(*_u32(a,uint32(e)+20))
if uint64(v)<uint64(b4){goto Z
}
aa:q=0
goto o
Z:a7= *_i32(a,uint32(e)+16)
aj=a7+base.I32_wrap_i64(v)<<4
a8=int32(*_u8(a,uint32(aj)+8))
if a8!=0{E=aj
goto g
}
goto aa
ab:E=ai
goto g
n:an= *_i32(a,uint32(p)+12)
if an!= -1{am=an
goto X
}
goto ab
Y:r= *_i32(a,uint32(q))
bb=int32(*_u8(a,uint32(r)+4))
if bb&64==0{goto ac
}
ad: *_i32(a,uint32(l0)+40)=r
goto d
ac:bc= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bc+1
goto ad
p:b6= *_i64(a,uint32(l0)+32)
if b6<0{goto V
}
bl= *_i32(a,uint32(l1)+64)
Fn5342(m,bl,l1,9424061,9080636)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto j
F:bf= *_i32(a,uint32(e)+8)
bg= *_i32(a,uint32(e)+16)
s=bg
t=0
ap=ao
ae:bh=int32(*_u8(a,uint32(s+8)))
if bh!=0{goto af
}
au=t
ag:av=ap-1
if av!=0{s=s+(32-bf<<2&16)
t=au
ap=av
goto ae
}
goto G
af:F= *_i32(a,uint32(s))
if F==j{goto p
}
G= *_i32(a,uint32(F)+16)
bi= *_i32(a,uint32(j)+16)
if G==bi{goto ah
}
ai:au=t+1
goto ag
ah:H=0
if G==H{L=H
goto q
}
I=F+20
J=j+20
aq=G
aj:ar=int32(*_u8(a,uint32(I)))
as=int32(*_u8(a,uint32(J)))
if ar==as{goto ak
}
L=ar-as
q:if L==0{goto p
}
goto ai
ak:K=1
at=aq-K
if at!=0{I=I+K
J=J+K
aq=at
goto aj
}
L=H
goto q
H:f=0
goto c
k:aE= *_i64(a,uint32(l0)+32)
if 0<=aE{goto al
}
am:az= *_i32(a,uint32(l0)+40)
if az!=0{goto an
}
b7= *_i64(a,uint32(l0)+32)
bJ=int32(*_u8(a,uint32(d)+4))
if bJ&128!=0{goto ao
}
bM=Fn11442(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
O=bM
ap:base.MemoryCopy(m,O,l0,int32(72))
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=O
bO=Fn13303(m,d,b7,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(bO))
u=bQ
aq:aA=1
bR= *_i32(a,uint32(l1))
aB= *_i32(a,uint32(bR)+20)
if aB==0{f=aA
goto c
}
bS=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,l1,u,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{f=aA
goto c
}
bU=Fn37990(m,l1+8,9432357)
a=m.M
if bU!=0{goto ar
}
as:aC= *_i32(a,uint32(u)+40)
if aC!=0{goto at
}
b8= *_i64(a,uint32(u)+32)
bZ=Fn13312(m,d,b8)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
r:P=0
*_i32(a,uint32(l0)+8)=P
*_i32(a,uint32(l0)+24)=P
f=P
goto c
I:bu= *_i32(a,uint32(l1)+64)
Fn5343(m,bu,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto J
K:f=0
goto c
al:bz=Fn13312(m,d,aE)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto am
an:bB=int32(*_u8(a,uint32(d)+4))
if bB&128!=0{goto au
}
bE=Fn11442(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
N=bE
av:base.MemoryCopy(m,N,l0,int32(72))
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=N
bG=Fn13286(m,d,az,b+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(bG))
u=bI
goto aq
au:bC=Fn11413(m,72)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
N=bC
goto av
ao:bK=Fn11413(m,72)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
O=bK
goto ap
ar:bV= *_i32(a,uint32(l1)+64)
Fn5343(m,bV,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto as
at:bX=Fn13309(m,d,aC)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto r
goto r
}
func Fn5467(m*base.Module,l0 int32)int32{a:=m.M
var d,e,ah,ai,aj,G,q,ak,H,I,al,J,K,L,N,f int32
var aG,am,an,ao,r,aH,aI,ap,O,s,aJ,P,aK,aq,Q,ar int32
var R,t,aL,as,u,aM,S,aN,v,T,w,aO,U,i,at,V int32
var au,av,W,aP,aQ,aw,X,ax,j,k,x,y,g,aR,z,aS int32
var Y,Z,aa,A,ay,aT,aU,az,aA,ab,B,aV,ac,ad,aB,l int32
var n,C,D,h,aC,aW,E,aX,ae,af,ag,F,aD,aY,o,p int32
var aE,b,c,aF int32
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+8)=d
e= *_i32(a,uint32(l0)+12)
ah=e-d
if ah<=2{goto k
}
l:ai=int32(*_u8(a,uint32(d)))
switch ai-34{case 0:goto m
case 1:goto n
case 2,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61:goto o
case 5:goto p
case 11:goto q
case 13:goto r
case 24:goto s
case 29:goto t
case 62:goto u
default:}
if ai==0{goto b
}
o:aj=6
G=d+1
if uint32(e)<=uint32(G){b=G
c=aj
goto a
}
q=G
v:ak=int32(*_u8(a,uint32(q)))
switch ak-34{case 0,1,5,11,13,24,29,62:goto f
case 2,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61:goto w
default:}
if ak==0{goto f
}
w:H=q+1
if uint32(H)<uint32(e){q=H
goto v
}
b=H
c=aj
a: *_i32(a,uint32(l0)+4)=b
aF=c
x:return aF
k:if uint32(e-1)<=uint32(d){aF=6
goto x
}
goto l
b:aE=1
b=d+aE
c=aE
goto a
c:if p==0{goto b
}
b=o
c=1
goto a
m:ad=d+1
*_i32(a,uint32(l0))=ad
aB=int32(*_u8(a,uint32(d)+1))
if aB==0{goto b
}
l=ad
n=0
C=ad
D=aB
y:if D!=34{goto z
}
h=C+1
*_i32(a,uint32(l0))=h
if uint32(h)<uint32(e){goto A
}
b=h
c=6
goto a
g:aA=6
ab=az+1
if uint32(e)<=uint32(ab){b=ab
c=aA
goto a
}
B=ab
B:aV=int32(*_u8(a,uint32(B)))
if aV!=10{goto C
}
b=B
c=1
goto a
n:aU=int32(*_u8(a,uint32(d)+1))
if aU==10{goto b
}
az=d+1
goto g
p:X=d+1
*_i32(a,uint32(l0))=X
ax=int32(*_u8(a,uint32(d)+1))
if ax==0{goto b
}
j=X
k=0
x=X
y=ax
D:if y!=39{goto E
}
g=x+1
*_i32(a,uint32(l0))=g
if uint32(e)<=uint32(g){goto F
}
aR=int32(*_u8(a,uint32(g)))
if aR==39{goto G
}
b=g
c=1
goto a
q: *_i32(a,uint32(l0))=d+1
aP=int32(*_u8(a,uint32(d)+1))
if aP!=45{goto b
}
aQ=int32(*_u8(a,uint32(d)+2))
aw=aQ-9
if 23<uint32(aw){goto b
}
if int32(1)<<(uint(aw)%32)&8388637==0{goto b
}
az=d+2
goto g
r:aN=int32(*_u8(a,uint32(d)+1))
if aN!=42{goto b
}
v=6
T=d+2
if uint32(e)<=uint32(T){b=T
c=v
goto a
}
w=T
H:aO=int32(*_u8(a,uint32(w)))
if aO!=42{av=w
goto h
}
U=w+1
if uint32(e)<=uint32(U){b=U
c=v
goto a
}
i=U
I:at=int32(*_u8(a,uint32(i)))
if at==42{goto J
}
if at!=47{av=i
goto h
}
au=1
b=i+au
c=au
goto a
s:aK=int32(*_u8(a,uint32(d)+1))
switch aK-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto K
case 10:goto L
default:goto b
}
t:aI=int32(*_u8(a,uint32(d)+1))
if aI!=63{goto M
}
ap=6
O=d+2
if uint32(e)<=uint32(O){b=O
c=ap
goto a
}
s=O
N:aJ=int32(*_u8(a,uint32(s)))
if aJ==63{goto O
}
b=s
c=1
goto a
u:I=d+1
*_i32(a,uint32(l0))=I
al=int32(*_u8(a,uint32(d)+1))
if al==0{goto b
}
J=I
K=0
L=I
N=al
P:if N!=96{goto Q
}
f=L+1
*_i32(a,uint32(l0))=f
if uint32(e)<=uint32(f){goto R
}
aG=int32(*_u8(a,uint32(f)))
if aG!=96{goto S
}
am=f
an=3
ao=f
T:r=ao+1
if uint32(e)<=uint32(r){goto U
}
aH=int32(*_u8(a,uint32(r)))
J=am
K=an
L=r
N=aH
goto P
V:b=q
c=1
goto a
f:goto V
S:b=f
c=1
goto a
Q:if N==0{o=J
p=K
goto c
}
am=J
an=K
ao=L
goto T
R:b=f
c=6
goto a
U:b=r
c=6
goto a
M:b=d+1
c=3
goto a
O:P=s+1
if uint32(P)<uint32(e){s=P
goto N
}
b=P
c=ap
goto a
W:b=t
c=2
goto a
X:u=Q
Y:aM=int32(*_u8(a,uint32(u)))
if aM==58{goto Z
}
b=u
c=1
goto a
K:ar=6
R=d+2
if uint32(e)<=uint32(R){b=R
c=ar
goto a
}
t=R
aa:aL=int32(*_u8(a,uint32(t)))
switch aL-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto ab
default:goto W
}
L:aq=6
Q=d+2
if uint32(e)<=uint32(Q){b=Q
c=aq
goto a
}
goto X
ac:b=d+ah
c=ar
goto a
ab:as=t+1
if as!=e{t=as
goto aa
}
goto ac
Z:S=u+1
if uint32(S)<uint32(e){u=S
goto Y
}
b=S
c=aq
goto a
ad:b=W
c=v
goto a
h:W=av+1
if uint32(W)<uint32(e){w=W
goto H
}
goto ad
J:V=i+1
if uint32(V)<uint32(e){i=V
goto I
}
b=V
c=v
goto a
ae:aT=int32(*_u8(a,uint32(A)))
j=Y
k=Z
x=A
y=aT
goto D
i:b=ay
c=6
goto a
d:A=aa+1
if uint32(A)<uint32(e){goto ae
}
ay=A
goto i
af:z=x+1
if uint32(e)<=uint32(z){ay=z
goto i
}
aS=int32(*_u8(a,uint32(z)))
if aS==0{o=j
p=k
goto c
}
Y=j
Z=k
aa=z
goto d
E:if y==92{goto af
}
if y==0{o=j
p=k
goto c
}
Y=j
Z=k
aa=x
goto d
F:b=g
c=6
goto a
G:Y=g
Z=2
aa=g
goto d
C:ac=B+1
if uint32(ac)<uint32(e){B=ac
goto B
}
b=ac
c=aA
goto a
ag:aY=int32(*_u8(a,uint32(F)))
l=ae
n=af
C=F
D=aY
goto y
j:b=aD
c=6
goto a
e:F=ag+1
if uint32(F)<uint32(e){goto ag
}
aD=F
goto j
ah:E=C+1
if uint32(e)<=uint32(E){aD=E
goto j
}
aX=int32(*_u8(a,uint32(E)))
if aX==0{o=l
p=n
goto c
}
ae=l
af=n
ag=E
goto e
z:if D==92{goto ah
}
if D==0{o=l
p=n
goto c
}
ae=l
af=n
ag=C
goto e
A:aC=1
aW=int32(*_u8(a,uint32(h)))
if aW!=34{b=h
c=aC
goto a
}
ae=h
af=aC
ag=h
goto e
}
func Fn5692(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,c,K,aB,l,aC,n,f,aD,aE,o,aF,L,aG,w,x int32
var N,O,P,p,Q,q,R,aH,y,aI,aJ,aK,r,aL,S,aM int32
var aN,T,s,aO,aP,aQ,k,t,aR,aS,u,aT,aU,z,aV,aW int32
var aX,U,aY,aZ,a0,a1,a2,g,V,a3,a4,a5,W,a6,a7,b int32
var X,a8,a9,ba,bb,Y,bc,bd,Z,be,bf,bg,bh,bi,bj,aa int32
var ab,bk,bl,ac,bm,ad,bn,bo,bp,A,bq,br,B,ae,C,bs int32
var D,bt,bu,af,bv,ag,ah,ai,aj,bw,bx,by,ak,bz,bA,bB int32
var E,al,F,bC,G,bD,bE,am,bF,an,ao,ap,aq,bG,bH,bI int32
var ar,bJ,bK,bL,H,bM,I,bN,J,bO,bP,bQ,as,v,bR,at int32
var au,bS,bT,bU,av,d,h,bV,bW,j,bX,bY,aw,bZ,i,b0 int32
var ax,b1,ay int32
var b2,b3,e,az int64
_,_,_,_=bk,bt,bD,bO
aA=m.G0
c=aA-16
m.G0=c
*_i64(a,uint32(c)+8)=512
*_i32(a,uint32(c)+4)=0
K= *_i32(a,uint32(l0)+28)
if uint32(K-6)<=4294967293{goto j
}
n=l0+48
f= *(*int32)(unsafe.Add(a,_consts[26]))
aD=int32(*_u8(a,uint32(l0)+56))
if aD==8{goto k
}
y=f
l:if y==0{goto m
}
aJ= *_i32(a,uint32(y)+4)
Fn11503(m,3,1,aJ+20,0,n)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:m.G0=c+16
return
j:Fn11502(m,4,5)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
aC=m.ExcPending
if aC==0{goto b
}
a:return
e:r=l0- -64
aL=int32(*_u8(a,uint32(l0)+72))
if aL!=6{goto n
}
T= *_i32(a,uint32(r))
if T!=0{s=T
goto h
}
k=0
o:t=l0+80
aR=int32(*_u8(a,uint32(l0)+88))
if aR!=7{goto p
}
u=l0+96
aT=int32(*_u8(a,uint32(l0)+104))
if aT!=7{goto q
}
if K==4{goto f
}
z=l0+112
aV=int32(*_u8(a,uint32(l0)+120))
if aV==4{goto r
}
aW=Fn11526(m,z,c+8,5)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto f
}
U=0
Fn11503(m,9,5,U,U,z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
k:if f==0{goto e
}
aE= *_i32(a,uint32(n))
o= *_i32(a,uint32(aE)+16)
if o==f{goto e
}
aF=int32(*_u8(a,uint32(f)+16))
if aF&1!=0{goto s
}
P=o
t:p= *_i32(a,uint32(P)+8)
Q=base.B2i32(p==f)
if p==f{q=Q
goto g
}
if p!=0{P=p
goto t
}
q=Q
g:R=q
u:if R!=0{goto e
}
aH= *(*int32)(unsafe.Add(a,_consts[26]))
y=aH
goto l
s:L= *_i32(a,uint32(o)+312)
if L==0{goto v
}
aG= *_i32(a,uint32(o)+328)
w=aG
x=L-1
w:N= *_i32(a,uint32(w))
O=base.B2i32(N==f)
if N==f{q=O
goto g
}
if x!=0{w=w+4
x=x-1
goto w
}
q=O
goto g
v:R=0
goto u
m:Fn11503(m,9,1,0,18,n)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
h:aO= *_i32(a,uint32(s)+16)
aP=Fn37997(m,s+20)
a=m.M
if aO==aP{k=s
goto o
}
Fn11503(m,9,2,0,16,r)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
n:S=Fn11520(m,r,2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if S!=0{s=S
goto h
}
Fn11503(m,9,2,0,16,r)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
p:Fn11503(m,9,3,0,6,t)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
q:Fn11503(m,9,4,0,6,u)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
f:aZ= *_i32(a,uint32(k)+16)
if aZ==0{goto x
}
b3= *_i64(a,uint32(c)+8)
if b3&-6927!=0{goto y
}
a2= *_i32(a,uint32(n))
g= *_i32(a,uint32(a2-16))
if g==0{goto z
}
a4=Fn5686(m,g)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto A
}
B:e= *_i64(a,uint32(c)+8)
a7=m.G0
b=a7-48
m.G0=b
*_i64(a,uint32(b)+8)=0
X= -1
a8= *_i32(a,uint32(t))
a9= *_i32(a,uint32(a8)+24)
if a9==0{i=X
goto c
}
ba= *_i32(a,uint32(u))
bb= *_i32(a,uint32(ba)+24)
if bb==0{i=X
goto c
}
Y=0
*_i32(a,uint32(b)+24)=Y
*_i32(a,uint32(b)+40)=Y
if e&4352==0{goto C
}
aa=t
ab=u
D:bk=Fn13743(m,b+8,7,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ac= *_i32(a,uint32(b)+8)
bm= *_i32(a,uint32(ac)+16)
ad=ac+bm
bn= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(ad)+20)=bn
bo= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(ad)+23)=bo
bp= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bp)+16)=7
A= -1
bq=Fn5688(m,b+8,g,k)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq== -1{goto E
}
B= *_i32(a,uint32(b)+8)
if B==0{goto F
}
ae= *_i32(a,uint32(B)+16)
C=ae+5
bs= *_i32(a,uint32(b)+12)
if uint32(C)<uint32(bs){ag=B
ah=C
ai=ae
goto G
}
D=C
H:bt=Fn13743(m,b+8,D,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
af= *_i32(a,uint32(b)+8)
bv= *_i32(a,uint32(af)+16)
ag=af
ah=D
ai=bv
G:aj=ag+ai
bw=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
*_u8(a,uint32(aj)+24)=uint8(bw)
bx= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(aj)+20)=bx
by= *_i32(a,uint32(b)+8)
*_i32(a,uint32(by)+16)=ah
ak=1
bz= *_i32(a,uint32(aa))
bA=Fn5691(m,g,b+8,bz,0,9510910,ak,e)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{d=A
h=ak
goto d
}
E= *_i32(a,uint32(b)+8)
if E==0{goto I
}
al= *_i32(a,uint32(E)+16)
F=al+7
bC= *_i32(a,uint32(b)+12)
if uint32(F)<uint32(bC){an=E
ao=F
ap=al
goto J
}
G=F
K:bD=Fn13743(m,b+8,G,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
am= *_i32(a,uint32(b)+8)
bF= *_i32(a,uint32(am)+16)
an=am
ao=G
ap=bF
J:aq=an+ap
bG= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(aq)+23)=bG
bH= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(aq)+20)=bH
bI= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bI)+16)=ao
ar=1
bJ= *_i32(a,uint32(ab))
bK=Fn5691(m,g,b+8,bJ,ar,9609263,5,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{d=A
h=ar
goto d
}
H= *_i32(a,uint32(b)+8)
if H==0{goto L
}
bM= *_i32(a,uint32(H)+16)
I=bM+1
bN= *_i32(a,uint32(b)+12)
if uint32(I)<uint32(bN){as=H
v=I
goto M
}
J=I
N:bO=Fn13743(m,b+8,J,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+8)
as=bQ
v=J
M:bR=59
*_u8(a,uint32(as+v+19))=uint8(bR)
at= *_i32(a,uint32(b)+8)
*_i32(a,uint32(at)+16)=v
au=0
*_u8(a,uint32(at+v)+20)=uint8(au)
if e&512!=0{goto O
}
P:bU=base.B2i32(e&2048==0)
if e&2048==0{goto Q
}
av=0
R:d=av
h=bU
d:Fn13803(m,b+32)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn13803(m,b+16)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
j= *_i32(a,uint32(b)+8)
if e&2048==0{goto i
}
if h!=0{goto i
}
*_i32(a,uint32(c+4))=j
i=d
c:m.G0=b+48
if i== -1{goto S
}
b0=int32(*_u8(a,uint32(c)+9))
if b0&8!=0{goto T
}
*_i32(a,uint32(l1)+8)=3
goto b
r:b2= *_i64(a,uint32(z))
*_i64(a,uint32(c)+8)=b2
goto f
x:Fn11516(m,2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
y:Fn11511(m,5,9279925,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
z:V=0
Fn13876(m,V,9048978,V)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
A:W=0
Fn10898(m,W,8,8723608,W)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto B
C:bc=Fn13254(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=bc
Z=1
az=e&14
be=Fn5683(m,g,k,t,b+32,az)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be== -1{d= -1
h=Z
goto d
}
bg=Fn13254(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=bg
bi=Fn5683(m,g,k,u,b+16,az)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi== -1{d= -1
h=Z
goto d
}
aa=b+32
ab=b+16
goto D
E:d=A
h=1
goto d
F:D=5
goto H
I:G=7
goto K
L:J=1
goto N
O:bS=Fn5689(m,b+8,g,e)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{d=0
h=au
goto d
}
goto P
Q:av= -1
goto R
i:if j==0{i=d
goto c
}
bX=int32(*_u8(a,uint32(j)+4))
if bX&64!=0{i=d
goto c
}
bY= *_i32(a,uint32(j))
aw=bY-1
*_i32(a,uint32(j))=aw
if aw!=0{i=d
goto c
}
Fn11415(m,j)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
i=d
goto c
S: *_i32(a,uint32(l1)+8)=2
goto b
T:ax= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1))=ax
b1= *_i32(a,uint32(ax)+4)
if b1&64!=0{goto U
}
ay=262
V: *_i32(a,uint32(l1)+8)=ay
goto b
U:ay=6
goto V
}
func Fn5892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aW,b,aX,d,X,aY,l,n,o,Y,Z,aa,p,ab,q,r int32
var aZ,a0,s,t,u,ac,ad,ae,v,af,w,a1,ag,a2,a3,ah int32
var ai,a4,a5,aj,a6,a7,a8,a9,ba,bb,x,y,bc,bd,z,A int32
var B,ak,al,am,C,an,D,ao,be,ap,aq,bf,g,j,bg,E int32
var F,G,ar,as,at,H,au,I,bh,bi,bj,bk,bl,J,bm,bn int32
var av,bo,bp,aw,e,K,bq,br,L,N,O,ax,ay,az,P,aA int32
var Q,aB,bs,aC,bt,bu,aD,aE,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,aF,f,bF,bG,bH,bI,aG,R,S,T,aH,aI,aJ,U int32
var aK,V,aL,bJ,aM,bK,bL,aN,bM,aO,aP,k,bN,W,h,bO int32
var aQ,aR,bP,aS,aT,i,bQ,bR,bS,bT,bU,aU,aV,bV,c int32
var bW,bX,bY int64
_,_,_,_,_,_,_,_,_=a2,a8,ba,bh,bt,bz,bB,bK,bR
aW=m.G0
b=aW-80
m.G0=b
Fn5844(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if l4!=0{goto s
}
t:d= *(*int32)(unsafe.Add(a,_consts[33]))
if d==0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[34]))
aY= *_i32(a,uint32(X)+16)
if aY!=l1{goto c
}
l=0
if l1==l{q=l
goto e
}
n=X+20
o=l0
Y=l1
u:Z=int32(*_u8(a,uint32(n)))
aa=int32(*_u8(a,uint32(o)))
if Z==aa{goto v
}
q=Z-aa
e:if q!=0{goto c
}
if l2==0{c=d
goto a
}
if l3==0{c=d
goto a
}
r= *_i32(a,uint32(d)+16)
aZ=int32(*_u16(a,uint32(d)+268))
if aZ&1==0{goto w
}
if r==0{goto f
}
ah=r
x:ai=27992576
a4= *_i32(a,uint32(d)+12)
a5=Fn13251(m,ai,a4,ah)
a=m.M
if a5==0{goto f
}
aj= *(*int32)(unsafe.Add(a,_consts[33]))
a6= *_i32(a,uint32(aj)+12)
a7= *_i32(a,uint32(aj)+16)
a8=Fn13311(m,ai,a6,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
f: *_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=d
ba=Fn13291(m,27992576,l2,l3,b- -64)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[35]))=l2
*(*int32)(unsafe.Add(a,_consts[36]))=l3
c=d
a:m.G0=b+80
return c
b:return 0
s: *_i32(a,uint32(l4))=0
goto t
c:x=0
y=base.B2i32(l2!=x)&base.B2i32(l3!=x)
if y==x{goto d
}
if d==0{goto g
}
bc= *(*int32)(unsafe.Add(a,_consts[36]))
if l3!=bc{goto g
}
bd= *(*int32)(unsafe.Add(a,_consts[35]))
z=0
if l3==z{D=z
goto h
}
A=l2
B=bd
ak=l3
y:al=int32(*_u8(a,uint32(A)))
am=int32(*_u8(a,uint32(B)))
if al==am{goto z
}
D=al-am
h:if D==0{g=d
goto A
}
g:ao=Fn13251(m,27992576,l2,l3)
a=m.M
if ao==0{goto B
}
aq=ao
C:bf= *_i32(a,uint32(aq))
g=bf
A:j= *_i32(a,uint32(g))
bg= *_i32(a,uint32(j)+16)
if l1==bg{goto D
}
E:if l4!=0{goto F
}
G:bj= *_i32(a,uint32(g)+216)
if bj!=0{goto H
}
bk=int32(*_u8(a,uint32(g)+269))
if bk&1!=0{goto I
}
bl= *_i32(a,uint32(g))
J=0
bm=Fn13309(m,27992512,bl)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if bm!=0{c=J
goto a
}
*(*int64)(unsafe.Add(a,_consts[35]))=0
av=0
*(*int32)(unsafe.Add(a,_consts[34]))=av
if l4==av{c=J
goto a
}
bo= *_i32(a,uint32(l4))
Fn11415(m,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
*_i32(a,uint32(l4))=0
c=J
goto a
v:p=1
ab=Y-p
if ab!=0{n=n+p
o=o+p
Y=ab
goto u
}
q=l
goto e
w:if r==l3{goto J
}
K:if l4==0{goto L
}
a1= *_i32(a,uint32(d))
*_i32(a,uint32(b)+56)=l0
*_i32(a,uint32(b)+48)=l2
*_i32(a,uint32(b)+52)=a1+20
ag=0
a2=Fn13850(m,l4,ag,9590882,b+48)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
c=ag
goto a
J:a0= *_i32(a,uint32(d)+12)
s=0
if l3==s{w=s
goto i
}
t=a0
u=l2
ac=l3
M:ad=int32(*_u8(a,uint32(t)))
ae=int32(*_u8(a,uint32(u)))
if ad==ae{goto N
}
w=ad-ae
i:if w==0{ah=l3
goto x
}
goto K
N:v=1
af=ac-v
if af!=0{t=t+v
u=u+v
ac=af
goto M
}
w=s
goto i
L:c=0
goto a
d:if l0==0{goto O
}
if l1==0{goto P
}
aw=Fn13251(m,27992512,l0,l1)
a=m.M
if aw!=0{goto Q
}
bE=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if bE!=1{goto j
}
aF=Fn13251(m,27992888,l0,l1)
a=m.M
if aF==0{goto j
}
f= *_i32(a,uint32(aF))
if l3==0{goto k
}
if l2==0{goto k
}
bF=int32(*_u16(a,uint32(f)+268))
if bF&1==0{goto R
}
k:bG= *_i32(a,uint32(f)+16)
bH= *_i32(a,uint32(f)+12)
aU=bG
aV=bH
S: *(*int32)(unsafe.Add(a,_consts[33]))=f
*(*int32)(unsafe.Add(a,_consts[35]))=aV
*(*int32)(unsafe.Add(a,_consts[36]))=aU
bV= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[34]))=bV
c=f
goto a
z:C=1
an=ak-C
if an!=0{A=A+C
B=B+C
ak=an
goto y
}
D=z
goto h
B:be=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if be!=1{goto d
}
ap=Fn13251(m,27992832,l2,l3)
a=m.M
if ap==0{goto d
}
aq=ap
goto C
T: *(*int32)(unsafe.Add(a,_consts[35]))=l2
*(*int32)(unsafe.Add(a,_consts[34]))=j
*(*int32)(unsafe.Add(a,_consts[33]))=g
*(*int32)(unsafe.Add(a,_consts[36]))=l3
c=g
goto a
D:E=0
if l1==E{I=E
goto l
}
F=j+20
G=l0
ar=l1
U:as=int32(*_u8(a,uint32(F)))
at=int32(*_u8(a,uint32(G)))
if as==at{goto V
}
I=as-at
l:if I==0{goto T
}
goto E
V:H=1
au=ar-H
if au!=0{F=F+H
G=G+H
ar=au
goto U
}
I=E
goto l
F: *_i32(a,uint32(b)+8)=l0
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=j+20
bh=Fn13850(m,l4,0,9590882,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
goto G
H:c=0
goto a
I:c=0
goto a
O:c=0
goto a
P:c=0
goto a
Q:e= *_i32(a,uint32(aw))
if y!=0{goto W
}
X: *(*int32)(unsafe.Add(a,_consts[33]))=e
bD= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[34]))=bD
bW= *_i64(a,uint32(e)+12)
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_rotl(bW,int64(32))
c=e
goto a
W:K= *_i32(a,uint32(e)+16)
bq=int32(*_u16(a,uint32(e)+268))
if bq&1==0{goto Y
}
if K==0{goto m
}
aD=K
Z:aE=27992576
bv= *_i32(a,uint32(e)+12)
bw=Fn13251(m,aE,bv,aD)
a=m.M
if bw==0{goto m
}
bx= *_i32(a,uint32(e)+12)
by= *_i32(a,uint32(e)+16)
bz=Fn13311(m,aE,bx,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
m: *_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=e
bB=Fn13291(m,27992576,l2,l3,b- -64)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
goto X
Y:if l3==K{goto aa
}
ab:aB=0
if l4==aB{c=aB
goto a
}
bs= *_i32(a,uint32(e))
*_i32(a,uint32(b)+40)=l0
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+36)=bs+20
aC=0
bt=Fn13850(m,l4,aC,9590882,b+32)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
c=aC
goto a
aa:br= *_i32(a,uint32(e)+12)
L=0
if l3==L{Q=L
goto n
}
N=br
O=l2
ax=l3
ac:ay=int32(*_u8(a,uint32(N)))
az=int32(*_u8(a,uint32(O)))
if ay==az{goto ad
}
Q=ay-az
n:if Q==0{aD=l3
goto Z
}
goto ab
ad:P=1
aA=ax-P
if aA!=0{N=N+P
O=O+P
ax=aA
goto ac
}
Q=L
goto n
j:aN=Fn13251(m,27992576,l0,l1)
a=m.M
if aN==0{goto ae
}
aP=aN
af:k= *_i32(a,uint32(aP))
*(*int32)(unsafe.Add(a,_consts[33]))=k
bN= *_i32(a,uint32(k))
*(*int32)(unsafe.Add(a,_consts[34]))=bN
bX= *_i64(a,uint32(k)+12)
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_rotl(bX,int64(32))
c=k
goto a
R:bI= *_i32(a,uint32(f)+16)
if bI==l3{goto ag
}
ah:aL=0
if l4==aL{c=aL
goto a
}
bJ= *_i32(a,uint32(f))
*_i32(a,uint32(b)+24)=l0
*_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+20)=bJ+20
aM=0
bK=Fn13850(m,l4,aM,9590882,b+16)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
c=aM
goto a
ag:aG= *_i32(a,uint32(f)+12)
R=0
if l3==R{V=R
goto o
}
S=aG
T=l2
aH=l3
ai:aI=int32(*_u8(a,uint32(S)))
aJ=int32(*_u8(a,uint32(T)))
if aI==aJ{goto aj
}
V=aI-aJ
o:if V==0{aU=l3
aV=aG
goto S
}
goto ah
aj:U=1
aK=aH-U
if aK!=0{S=S+U
T=T+U
aH=aK
goto ai
}
V=R
goto o
p:W=0
h=Fn10879(m,l0,W)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if h==0{c=W
goto a
}
aQ=Fn37997(m,h)
a=m.M
aR=Fn13251(m,27992512,h,aQ)
a=m.M
if aR==0{goto ak
}
aT=aR
al:i= *_i32(a,uint32(aT))
Fn11415(m,h)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
if y!=0{goto am
}
q: *(*int32)(unsafe.Add(a,_consts[33]))=i
bT= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[34]))=bT
bY= *_i64(a,uint32(i)+12)
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_rotl(bY,int64(32))
c=i
goto a
ae:bM=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if bM!=1{goto p
}
aO=Fn13251(m,27992832,l0,l1)
a=m.M
if aO==0{goto p
}
aP=aO
goto af
r:Fn11415(m,h)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
c=W
goto a
ak:bP=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if bP!=1{goto r
}
aS=Fn13251(m,27992888,h,aQ)
a=m.M
if aS==0{goto r
}
aT=aS
goto al
am: *_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=i
bR=Fn13291(m,27992576,l2,l3,b- -64)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
goto q
goto q
}
func Fn6637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var B,a1,a2,a3,b,c,d,U,V,a4,a5,W,a6,X,a7,Y int32
var Z,t,a8,aa,C,i,a9,ab,ba,ac,ad,ae,af,bb,ag,bc int32
var e,D,E,j,bd,ah,be,f,bf,ai,bg,bh,k,u,aj,ak int32
var al,g,l,bi,am,an,bj,ao,F,bk,ap,aq,ar,bl,bm,bn int32
var as,bo,at,bp,bq,br,au,bs,av,bt,bu,n,aw,bv,ax,bw int32
var ay,bx,by,az,bz,h,bA,bB,aA,bC,G,bD,aB,bE,v,bF int32
var aC,H,I,J,aD,K,aE,bG,bH,aF,bI,bJ,bK,bL,bM,bN int32
var bO,aG,bP,aH,bQ,bR,bS,bT,bU,bV,L,bW,bX,bY,aI,N int32
var aJ,O,o,p,P,bZ,b0,aK,aL,aM,w,x,b1,b2,b3,b4 int32
var aN,b5,aO,b6,b7,b8,Q,aP,b9,ca,cb,cc,cd,aQ,R,aR int32
var S,q,r,T,ce,cf,aS,aT,aU,y,z,cg,ch,ci,cj,ck int32
var aV,cl,aW,cm,cn,s,aX,co,aY,cp,aZ,cq,cr,a0,cs int32
var A,ct,cu,cv,cw int64
_,_,_=bl,bM,bU
B=0
a1=m.G0
a2=m.G4
if a1-a2<65536{goto y
}
a3=m.G0
b=a3-16
m.G0=b
c= *_i32(a,uint32(l5))
d= *_i32(a,uint32(c)+24)
if d==0{goto z
}
U= *_i32(a,uint32(l2)+12)
if U!=0{e=U
D=B
E=B
goto j
}
A=0
V=0
a4=int32(*_u8(a,uint32(c)+8))
if a4&4!=0{goto A
}
X= *_i32(a,uint32(c)+16)
a7= *_i32(a,uint32(c)+12)
Y= *_i32(a,uint32(X+(a7|base.I32_wrap_i64(A))<<2))
if Y== -1{C=V
goto e
}
Z=Y
B:t=Z+X
cu= *_i64(a,uint32(t)+16)
if cu!=A{goto k
}
a8= *_i32(a,uint32(t)+24)
if a8!=0{goto k
}
i=t
l:if i!=0{goto C
}
D:ab=0
Fn10898(m,ab,1,8416122,ab)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
y:base.Wasm_trap_unreachable()
for{}
z: *_i32(a,uint32(l1)+8)=2
goto b
j:j=Fn11462(m,(l4+28)&-8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(j)+16)=l4
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
ah=j+20
if l4!=0{goto E
}
F:be=0
*_u8(a,uint32(l4+ah))=uint8(be)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=j
f=Fn11470(m,d,16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ai= *_i32(a,uint32(c)+20)
if ai!=0{goto G
}
H:ar= *_i32(a,uint32(l2)+12)
if ar!=0{goto I
}
v=Fn11462(m,l4+1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 0<l4{goto J
}
K:bG=0
*_u8(a,uint32(l4+v))=uint8(bG)
bH= *_i32(a,uint32(l2)+60)
aF=Fn13251(m,bH,v,l4)
a=m.M
Fn11415(m,v)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=base.B2i32(aF==0)
bK=int32(*_u8(a,uint32(l2)+16))
if bK!=1{goto m
}
if bJ==0{goto m
}
Fn6675(m,e,1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn12020(m,e,b,l1,d,f)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=int32(*_u8(a,uint32(l1)+9))
if bO==0{goto n
}
aG= *_i32(a,uint32(l1))
bP= *_i32(a,uint32(aG))
aH=bP-1
*_i32(a,uint32(aG))=aH
if aH!=0{goto n
}
bQ= *_i32(a,uint32(l1))
Fn13802(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
n:Fn6677(m,D,E,e)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn6678(m,e,l1,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
c:ck=int32(*_u8(a,uint32(b)+9))
if ck==0{goto o
}
aV= *_i32(a,uint32(b))
cl= *_i32(a,uint32(aV))
aW=cl-1
*_i32(a,uint32(aV))=aW
if aW!=0{goto o
}
cm= *_i32(a,uint32(b))
Fn13802(m,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
o:if 0<d{goto L
}
p:Fn11415(m,f)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
M:ac= *_i32(a,uint32(i))
ad=ac+20
ae= *_i32(a,uint32(ac)+16)
af=Fn6673(m,l2,ad,ae,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if af!=0{e=af
D=ad
E=ae
goto j
}
ag=0
Fn10898(m,ag,1,9441631,ag)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:i=C
goto l
A:ct=int64(*_u32(a,uint32(c)+20))
if uint64(A)<uint64(ct){goto N
}
O:i=0
goto l
N:a5= *_i32(a,uint32(c)+16)
W=a5+base.I32_wrap_i64(A)<<4
a6=int32(*_u8(a,uint32(W)+8))
if a6!=0{C=W
goto e
}
goto O
P:C=V
goto e
k:aa= *_i32(a,uint32(t)+12)
if aa!= -1{Z=aa
goto B
}
goto P
C:a9=int32(*_u8(a,uint32(i)+8))
if a9==6{goto M
}
goto D
a:return
E:base.MemoryCopy(m,ah,l3,l4)
goto F
G:bg= *_i32(a,uint32(c)+8)
bh= *_i32(a,uint32(c)+16)
k=bh
u=B
aj=ai
Q:ak=k+8
al=int32(*_u8(a,uint32(ak)))
if al!=0{goto R
}
ap=u
S:aq=aj-1
if aq!=0{k=k+(32-bg<<2&16)
u=ap
aj=aq
goto Q
}
goto H
R:g=f+u<<4
l= *_i32(a,uint32(k))
if al!=10{goto T
}
an= *_i32(a,uint32(l)+8)
bj= *_i32(a,uint32(l)+12)
ao= *_i32(a,uint32(l)+16)
*_i32(a,uint32(g)+8)=ao
*_i32(a,uint32(g)+4)=bj
*_i32(a,uint32(g))=an
if ao&65280==0{goto q
}
F=an
U:bk= *_i32(a,uint32(F))
*_i32(a,uint32(F))=bk+1
q:ap=u+1
goto S
T:bi= *_i32(a,uint32(k+4))
am= *_i32(a,uint32(ak))
*_i32(a,uint32(g)+8)=am
*_i32(a,uint32(g)+4)=bi
*_i32(a,uint32(g))=l
if am&65280!=0{F=l
goto U
}
goto q
I:bl=Fn12020(m,ar,b,l1,d,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=int32(*_u8(a,uint32(l1)+9))
if bn==0{goto r
}
as= *_i32(a,uint32(l1))
bo= *_i32(a,uint32(as))
at=bo-1
*_i32(a,uint32(as))=at
if at!=0{goto r
}
bp= *_i32(a,uint32(l1))
Fn13802(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
r:br=int32(*_u8(a,uint32(b)+9))
if br==0{goto s
}
au= *_i32(a,uint32(b))
bs= *_i32(a,uint32(au))
av=bs-1
*_i32(a,uint32(au))=av
if av!=0{goto s
}
bt= *_i32(a,uint32(b))
Fn13802(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s:if 0<d{goto V
}
W:Fn11415(m,f)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
h= *_i32(a,uint32(l0)+16)
bA=int32(*_u8(a,uint32(l0)+24))
if bA!=10{goto X
}
G= *_i32(a,uint32(h)+8)
bD= *_i32(a,uint32(h)+12)
aB= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=aB
*_i32(a,uint32(l1)+4)=bD
*_i32(a,uint32(l1))=G
if aB&65280==0{goto b
}
bE= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bE+1
goto b
V:n=f
aw=d
Y:bv=int32(*_u8(a,uint32(n+9)))
if bv==0{goto t
}
ax= *_i32(a,uint32(n))
bw= *_i32(a,uint32(ax))
ay=bw-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto t
}
bx= *_i32(a,uint32(n))
Fn13802(m,bx)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
t:az=aw-1
if az!=0{n=n+16
aw=az
goto Y
}
goto W
X:bB= *_i32(a,uint32(l0)+20)
aA= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aA
*_i32(a,uint32(l1)+4)=bB
*_i32(a,uint32(l1))=h
if aA&65280==0{goto b
}
bC= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bC+1
goto b
J:aC=l4
H=v
I=l3
Z:J=int32(*_i8(a,uint32(I)))
if uint32(J-97)<26{goto aa
}
aD=J
ab: *_u8(a,uint32(H))=uint8(aD)
K=1
aE=aC-K
if aE!=0{aC=aE
H=H+K
I=I+K
goto Z
}
goto K
aa:aD=J&95
goto ab
m:bU=Fn12020(m,e,b,l1,d,f)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aF==0{goto c
}
L= *_i32(a,uint32(l2)+84)
if L==0{goto d
}
bW=int32(*_u8(a,uint32(l1)+8))
switch bW-2{case 0:goto f
default:case 2:goto ac
case 5:goto ad
}
d:if l6==0{goto c
}
ca=int32(*_u8(a,uint32(l2)+17))
if ca&1==0{goto c
}
cb=int32(*_u8(a,uint32(l1)+8))
switch cb-2{case 0:goto c
default:case 2:goto ae
case 5:goto af
}
g:Fn6679(m,D,E,e,l6)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto c
f:b4=int32(*_u8(a,uint32(l1)+9))
if b4==0{Q=L
goto u
}
aN= *_i32(a,uint32(l1))
b5= *_i32(a,uint32(aN))
aO=b5-1
*_i32(a,uint32(aN))=aO
if aO!=0{Q=L
goto u
}
b6= *_i32(a,uint32(l1))
Fn13802(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l2)+84)
Q=b8
u:if l6!=0{goto ag
}
aP=e
ah:Fn6637(m,l0,l1,Q,l3,l4,l5,aP)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto d
ac:cv= *_i64(a,uint32(l1))
if cv!=0{goto d
}
aI=9297061
N=0
aJ=int32(*_u8(a,uint32(l3)))
if aJ==N{w=aI
x=N
goto h
}
O=l3+1
o=aI
p=aJ
ai:P=int32(*_u8(a,uint32(o)))
if P==0{goto aj
}
if p==P{goto v
}
bZ=Fn37838(m,p)
a=m.M
b0=Fn37838(m,P)
a=m.M
if bZ==b0{goto v
}
w=o
x=p
h:b1=Fn37838(m,x)
a=m.M
b2=int32(*_u8(a,uint32(w)))
b3=Fn37838(m,b2)
a=m.M
if b1-b3!=0{goto d
}
goto f
ad:bX= *_i32(a,uint32(l1))
bY= *_i32(a,uint32(bX)+24)
if bY==0{goto f
}
goto d
ak:w=aL
x=N
goto h
aj:w=o
x=p
goto h
v:aK=1
aL=o+aK
aM=int32(*_u8(a,uint32(O)))
if aM!=0{O=O+aK
o=aL
p=aM
goto ai
}
goto ak
ag:aP=l6
goto ah
ae:cw= *_i64(a,uint32(l1))
if cw!=0{goto g
}
aQ=9297061
R=0
aR=int32(*_u8(a,uint32(l3)))
if aR==R{y=aQ
z=R
goto i
}
S=l3+1
q=aQ
r=aR
al:T=int32(*_u8(a,uint32(q)))
if T==0{goto am
}
if r==T{goto w
}
ce=Fn37838(m,r)
a=m.M
cf=Fn37838(m,T)
a=m.M
if ce==cf{goto w
}
y=q
z=r
i:cg=Fn37838(m,z)
a=m.M
ch=int32(*_u8(a,uint32(y)))
ci=Fn37838(m,ch)
a=m.M
if cg-ci==0{goto c
}
goto g
af:cc= *_i32(a,uint32(l1))
cd= *_i32(a,uint32(cc)+24)
if cd!=0{goto g
}
goto c
an:y=aT
z=R
goto i
am:y=q
z=r
goto i
w:aS=1
aT=q+aS
aU=int32(*_u8(a,uint32(S)))
if aU!=0{S=S+aS
q=aT
r=aU
goto al
}
goto an
L:s=f
aX=d
ao:co=int32(*_u8(a,uint32(s+9)))
if co==0{goto x
}
aY= *_i32(a,uint32(s))
cp= *_i32(a,uint32(aY))
aZ=cp-1
*_i32(a,uint32(aY))=aZ
if aZ!=0{goto x
}
cq= *_i32(a,uint32(s))
Fn13802(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
x:a0=aX-1
if a0!=0{s=s+16
aX=a0
goto ao
}
goto p
goto p
}
func Fn7380(m*base.Module,l0 int32,l1 int32){a:=m.M
var aq,ar,as,b,at,au,av,v,i,aw,F,w,x,G,ax,ay int32
var H,az,aA,aB,aC,aD,aE,e,aF,aG,I,aH,aI,aJ,aK,aL int32
var aM,J,aN,aO,aP,f,aQ,aR,K,aS,aT,aU,aV,aW,aX,L int32
var aY,aZ,a0,g,a1,a2,N,a3,a4,a5,a6,a7,a8,O,a9,ba int32
var bb,bc,q,j,bd,P,Q,r,R,l,y,z,S,s,be,T int32
var U,V,W,bf,X,Y,Z,bg,aa,bh,bi,c,t,A,ab,B int32
var bj,C,bk,bl,ac,bm,ad,ae,af,ag,D,bn,bo,ah,bp,ai int32
var u,E,bq,d,h,br,bs,bt,n,bu,bv,o,bw,aj,ak,al int32
var am,bx,by,bz,k,bA,an,p,bB,bC,ao,bD,bE,ap,bF int32
_,_=ax,bk
aq=m.G0
ar=m.G4
if aq-ar<65536{goto n
}
as=m.G0
b=as-304
m.G0=b
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+32)=0
at= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+44
au=Fn11538(m,at,9236513,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{goto d
}
v= *_i32(a,uint32(b)+44)
if v==0{goto f
}
i= *_i32(a,uint32(v)+16)
if i==0{goto f
}
if 257<=uint32(i){goto o
}
F=v+20
w=0
p:x=int32(*_u8(a,uint32(w+F)))
if uint32((x&223-65)&255)<26{goto g
}
if uint32((x-48)&255)<10{goto g
}
if x&254!=44{goto q
}
g:G=w+1
if i!=G{w=G
goto p
}
ax=Fn13743(m,b+32,i,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if i!=0{goto r
}
s:aA= *_i32(a,uint32(b)+32)
*_i32(a,uint32(aA)+16)=i
f:aB=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if aB!=0{goto h
}
aC= *(*int32)(unsafe.Add(a,_consts[39]))
if aC!=2{goto h
}
aD= *(*int32)(unsafe.Add(a,_consts[40]))
aE= *_i32(a,uint32(aD)+28)
e=m.T0[aE].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if e==0{goto c
}
aG= *(*int32)(unsafe.Add(a,_consts[40]))
I= *_i32(a,uint32(aG)+32)
if I==0{c=e
goto b
}
aH=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if aH==1{goto t
}
u:aJ=m.T0[I].(func(*base.Module,int32,int32)int32)(m,27996956,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{c=e
goto b
}
aL=int32(*_u8(a,uint32(e)+4))
if aL&64!=0{goto i
}
aM= *_i32(a,uint32(e))
J=aM-1
*_i32(a,uint32(e))=J
if J!=0{goto i
}
Fn11415(m,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
i:aO= *(*int32)(unsafe.Add(a,_consts[40]))
aP= *_i32(a,uint32(aO)+28)
f=m.T0[aP].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if f==0{goto c
}
aR= *(*int32)(unsafe.Add(a,_consts[40]))
K= *_i32(a,uint32(aR)+32)
if K==0{c=f
goto b
}
aS=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if aS==1{goto v
}
w:aU=m.T0[K].(func(*base.Module,int32,int32)int32)(m,27996956,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{c=f
goto b
}
aW=int32(*_u8(a,uint32(f)+4))
if aW&64!=0{goto j
}
aX= *_i32(a,uint32(f))
L=aX-1
*_i32(a,uint32(f))=L
if L!=0{goto j
}
Fn11415(m,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
j:aZ= *(*int32)(unsafe.Add(a,_consts[40]))
a0= *_i32(a,uint32(aZ)+28)
g=m.T0[a0].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if g==0{goto c
}
a2= *(*int32)(unsafe.Add(a,_consts[40]))
N= *_i32(a,uint32(a2)+32)
if N==0{c=g
goto b
}
a3=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if a3==1{goto x
}
y:a5=m.T0[N].(func(*base.Module,int32,int32)int32)(m,27996956,g)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{c=g
goto b
}
a7=int32(*_u8(a,uint32(g)+4))
if a7&64!=0{goto c
}
a8= *_i32(a,uint32(g))
O=a8-1
*_i32(a,uint32(g))=O
if O!=0{goto c
}
Fn11415(m,g)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c:p= *_i32(a,uint32(b)+32)
if p!=0{goto z
}
A: *_i32(a,uint32(b)+36)=0
bE= *(*int32)(unsafe.Add(a,_consts[42]))
if bE!=0{goto d
}
ap=0
Fn10898(m,ap,2,9313920,ap)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
d:m.G0=b+304
return
n:base.Wasm_trap_unreachable()
for{}
a:return
b:t= *_i32(a,uint32(c)+16)
A= *_i32(a,uint32(b)+32)
if A!=0{goto B
}
C=t
C:bk=Fn13743(m,b+32,C,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ac= *_i32(a,uint32(b)+32)
bm= *_i32(a,uint32(ac)+16)
ad=ac
ae=C
af=bm
D:if t!=0{goto E
}
F:D= *_i32(a,uint32(b)+32)
*_i32(a,uint32(D)+16)=ae
bn=int32(*_u8(a,uint32(c)+4))
if bn&64!=0{u=D
goto k
}
bo= *_i32(a,uint32(c))
ah=bo-1
*_i32(a,uint32(c))=ah
if ah!=0{u=D
goto k
}
Fn11415(m,c)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ai= *_i32(a,uint32(b)+32)
if ai==0{goto G
}
u=ai
k:E=0
bq= *_i32(a,uint32(u)+16)
*_u8(a,uint32(u+bq)+20)=uint8(E)
d= *_i32(a,uint32(b)+32)
if d==E{k=E
goto e
}
h= *_i32(a,uint32(d)+16)
br= *_i32(a,uint32(b)+36)
if uint32(br)<=uint32(h){goto H
}
bs=int32(*_u8(a,uint32(d)+4))
if bs&64!=0{goto l
}
bt= *_i32(a,uint32(d))
if bt!=1{goto l
}
n=Fn11467(m,d,1,h,24)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+16)=h
bv= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=bv& -513
*_i32(a,uint32(b)+36)=h
k=n
e: *_i32(a,uint32(l1))=k
bA= *_i32(a,uint32(k)+4)
if bA&64!=0{goto I
}
an=262
J: *_i32(a,uint32(l1)+8)=an
goto d
K:bi=0
*_u8(a,uint32(P))=uint8(bi)
c=j
goto b
q:aa=0
Fn10898(m,aa,2,9025340,aa)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
o: *_i32(a,uint32(b))=256
Fn11511(m,1,8553906,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
r:H= *_i32(a,uint32(b)+32)
az= *_i32(a,uint32(H)+16)
base.MemoryCopy(m,H+az+20,F,i)
goto s
h:ba= *(*int32)(unsafe.Add(a,_consts[43]))
bb=Fn5951(m,b+48,ba,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb== -1{goto c
}
q= *(*int32)(unsafe.Add(a,_consts[43]))
j=Fn11462(m,(q+28)&-8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(j)+16)=q
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
P=j+20
if q==0{goto K
}
Q= -1
r=int32(*(*int8)(unsafe.Add(a,_consts[44])))
R=0
l=R
y=P
z=R
S=q
s=b+48
L:if l<r{goto M
}
T=l
U=z
V=s
N:W=U&65535
bf=int32(*_u8(a,uint32(W&int32(int64(Q<<(uint(r)%32))^int64(Q)))+uint32(_consts[45])))
*_u8(a,uint32(y))=uint8(bf)
X=1
Y=y+X
Z=S-X
if Z!=0{l=T-r
y=Y
z=int32(uint32(W)>>(uint(r)%32))
S=Z
s=V
goto L
}
bg=0
*_u8(a,uint32(Y))=uint8(bg)
c=j
goto b
t:aI=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if aI==0{c=e
goto b
}
goto u
v:aT=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if aT==0{c=f
goto b
}
goto w
x:a4=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if a4==0{c=g
goto b
}
goto y
M:be=int32(*_u8(a,uint32(s)))
T=l+8
U=int32(int64(z)|int64(be<<(uint(l)%32)))
V=s+1
goto N
B:ab= *_i32(a,uint32(A)+16)
B=ab+t
bj= *_i32(a,uint32(b)+36)
if uint32(B)<uint32(bj){ad=A
ae=B
af=ab
goto D
}
C=B
goto C
E:ag=20
base.MemoryCopy(m,ad+af+ag,c+ag,t)
goto F
G:bz= *(*int32)(unsafe.Add(a,_consts[47]))
k=bz
goto e
H:k=d
goto e
l:o=Fn11462(m,(h+28)&-8)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(o)+16)=h
*_i64(a,uint32(o))=94489280513
*_i64(a,uint32(o)+8)=0
aj= *_i32(a,uint32(d)+16)
if uint32(h)<uint32(aj){goto O
}
ak=aj
P:al=ak+1
if al!=0{goto Q
}
R:bx=int32(*_u8(a,uint32(d)+4))
if bx&64==0{goto S
}
T: *_i32(a,uint32(b)+36)=h
k=o
goto e
O:ak=h
goto P
Q:am=20
base.MemoryCopy(m,o+am,d+am,al)
goto R
S:by= *_i32(a,uint32(d))
*_i32(a,uint32(d))=by-1
goto T
I:an=6
goto J
z:bB=int32(*_u8(a,uint32(p)+4))
if bB&64!=0{goto m
}
bC= *_i32(a,uint32(p))
ao=bC-1
*_i32(a,uint32(p))=ao
if ao!=0{goto m
}
Fn11415(m,p)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
m: *_i32(a,uint32(b)+32)=0
goto A
}
func Fn8923(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,al,b,j,K,am,z,an,ao,L,N,ap,A,c,B,aq int32
var O,ar,as,P,Q,R,k,v,C,S,T,at,D,E,F,G int32
var au,l,n,g,h,H,w,o,av,aw,ax,ay,az,U,aA,e int32
var aB,x,aC,aD,V,y,aE,W,aF,aG,aH,p,aI,aJ,X,Y int32
var aK,Z,aL,q,aM,aN,aO,f,r,aP,aQ,aR,aa,aS,ab,ac int32
var aT,ad,aU,s,aV,aW,aX,t,aY,aZ,a0,a1,u,a2,a3,ae int32
var a4,a5,a6,a7,af,a8,ag,a9 int32
var ba,bb,bc,ah,I,bd,ai,aj,ak,be,bf,bg,bh int64
var J,bi,i float64
_=aw
d=0
al=m.G0
b=al-176
m.G0=b
*_i64(a,uint32(b)+136)= -1
*_i32(a,uint32(b)+132)=d
*_i32(a,uint32(b)+124)=d
j= *_i32(a,uint32(l0)+28)
if uint32(j-6)<=4294967290{goto r
}
z=l0+48
an=int32(*_u8(a,uint32(l0)+56))
if an==6{goto s
}
L=1
N=Fn11520(m,z,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if N!=0{A=N
goto i
}
D=9
E=z
F=L
G=4
j:Fn11503(m,D,F,0,G,E)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d:m.G0=b+176
return
t:ag=1
*_i32(a,uint32(b)+24)=ag
*_i64(a,uint32(b)+16)= -4294967295
Fn13872(m,ag,9513995,b+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u: *_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=c
af=1
*_i32(a,uint32(b))=af
Fn13872(m,af,9513995,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:w=A+20
if l2==0{goto f
}
o=Fn11204(m,w,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+96)=o
bc= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+104)=bc
aw=Fn13850(m,b+132,0,9010820,b+96)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u8(a,uint32(o)+4))
if ay&64!=0{goto f
}
az= *_i32(a,uint32(o))
U=az-1
*_i32(a,uint32(o))=U
if U!=0{goto f
}
Fn11415(m,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f:ah= *_i64(a,uint32(b)+136)
if ah<=0{goto v
}
*_i64(a,uint32(b)+80)=ah
e=Fn11088(m,b+144,32,9010864,b+80)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
I=base.I64_extend_i32_u(e)+base.I64_extend_i32_u(c)
if 4294967296<=uint64(I){goto u
}
if I==4294967295{goto t
}
x=Fn11462(m,base.I32_wrap_i64(I)+1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if c==0{goto k
}
if c==0{goto k
}
base.MemoryCopy(m,x,w,c)
k:if e==0{goto l
}
if e==0{goto l
}
base.MemoryCopy(m,c+x,b+144,e)
l:aD=0
*_u8(a,uint32(c+x+e))=uint8(aD)
V=e+c
y=x
w:if base.F64_eq(i,float64(-1))!=0{goto m
}
if base.F64_le(i,float64(1.844674407370955e+13))&base.F64_ge(i,float64(0))!=0{goto m
}
bd= *_i64(a,uint32(b)+136)
if 0<bd{goto x
}
y:W= *_i32(a,uint32(b)+132)
if W!=0{goto z
}
A: *_i64(a,uint32(b)+64)=18446744073709
Fn11511(m,5,8442234,b- -64)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
c: *_i32(a,uint32(l1)+8)=2
bb= *(*int64)(unsafe.Add(a,_consts[48]))
i=base.F64_convert_i64_s(bb)
g=l
h=n
H=l1+8
goto e
B:bi= *_f64(a,uint32(C))
*_i32(a,uint32(l1)+8)=2
i=bi
g=k
h=v
H=l1+8
goto e
C: *_i32(a,uint32(l1)+8)=2
i=J
g=k
h=v
H=l1+8
goto e
n:if uint32(j)<3{l=d
n=d
goto c
}
k=l0+80
if j==3{l=k
n=d
goto c
}
v=l0+96
if j!=5{l=k
n=v
goto c
}
C=l0+112
S=int32(*_u8(a,uint32(l0)+120))
if S==5{goto B
}
if S==1{l=k
n=v
goto c
}
T=5
J=Fn11529(m,C,T)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if base.F64_eq(J,J)!=0{goto C
}
D=9
E=C
F=T
G=21
goto j
o:D=P
E=Q
F=R
G=0
goto j
r:K=1
Fn11502(m,K,5)
a=m.M
am=m.ExcPending
if am==0{P=K
Q=d
R=d
goto o
}
a:return
i:c= *_i32(a,uint32(A)+16)
if j==1{l=d
n=d
goto c
}
B=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==4{goto D
}
O=2
ar=Fn11526(m,B,b+136,O)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto n
}
P=9
Q=B
R=O
goto o
s:ao= *_i32(a,uint32(z))
A=ao
goto i
D:ba= *_i64(a,uint32(B))
*_i64(a,uint32(b)+136)=ba
goto n
v:V=c
y=w
goto w
m:ai=base.I64_trunc_sat_f64_s(base.F64_mul(i,float64(1e+06)))
aj=1000000
ak=base.I64_div_s(ai,aj)
*_i64(a,uint32(b)+144)=ak
*_i64(a,uint32(b)+152)=ai-ak*aj
aH= *_i32(a,uint32(b)+132)
p=Fn11253(m,y,V,8,2,aH,b+144,0,b+124,b+128)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
be= *_i64(a,uint32(b)+136)
if 0<be{goto E
}
F:if p==0{goto G
}
H:Z= *_i32(a,uint32(b)+132)
if Z!=0{goto I
}
J:if p==0{goto K
}
if g==0{goto p
}
s= *_i32(a,uint32(g))
aV= *_i32(a,uint32(s)+24)
if aV!=0{goto L
}
Fn13804(m,s+8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(s)+16)=4
*_i64(a,uint32(s)+8)=0
p:if h==0{goto g
}
t= *_i32(a,uint32(h))
aY= *_i32(a,uint32(t)+24)
if aY!=0{goto M
}
Fn13804(m,t+8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(t)+16)=6
a1= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(t)+8)=a1
g:u= *_i32(a,uint32(b)+124)
if u==0{goto h
}
a2=int32(*_u8(a,uint32(u)+4))
if a2&64!=0{goto h
}
a3= *_i32(a,uint32(u))
ae=a3-1
*_i32(a,uint32(u))=ae
if ae!=0{goto h
}
Fn11415(m,u)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h:a5= *_i32(a,uint32(p)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=a5
a6=int32(*_u16(a,uint32(p)+80))
a7=a6|16
*_u16(a,uint32(p)+80)=uint16(a7)
goto d
x:Fn11415(m,y)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto y
z:Fn11415(m,W)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto A
E:Fn11415(m,y)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto F
G:X= *_i32(a,uint32(b)+124)
if X!=0{goto N
}
Y=8646096
O: *_i32(a,uint32(b+48))=Y
*_i32(a,uint32(b)+32)=w
bf= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=bf
Fn10898(m,0,2,9521622,b+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto H
N:Y=X+20
goto O
I:Fn11415(m,Z)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto J
K:if g==0{goto q
}
q= *_i32(a,uint32(g))
aM= *_i32(a,uint32(q)+24)
if aM!=0{goto P
}
Fn13804(m,q+8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(q)+16)=4
bh=int64(*_i32(a,uint32(b)+128))
*_i64(a,uint32(q)+8)=bh
q:f= *_i32(a,uint32(b)+124)
if f==0{goto b
}
if h!=0{goto Q
}
ac= *_i32(a,uint32(f)+4)
if ac&64!=0{goto b
}
aT= *_i32(a,uint32(f))
ad=aT-1
*_i32(a,uint32(f))=ad
if ad!=0{goto b
}
if ac&128!=0{goto R
}
Fn11415(m,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b: *_i32(a,uint32(H))=2
goto d
P:bg=int64(*_i32(a,uint32(b)+128))
Fn11616(m,q,bg)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto q
Q:r= *_i32(a,uint32(h))
aP= *_i32(a,uint32(r)+24)
if aP!=0{goto S
}
Fn13804(m,r+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aa= *_i32(a,uint32(b)+124)
*_i32(a,uint32(r)+8)=aa
aS= *_i32(a,uint32(aa)+4)
if aS&64!=0{goto T
}
ab=262
U: *_i32(a,uint32(r)+16)=ab
goto b
S:Fn11619(m,r,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
T:ab=6
goto U
R:Fn38023(m,f)
a=m.M
goto b
L:Fn11616(m,s,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto p
M:Fn11618(m,t)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto g
goto g
}
func Fn9050(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,aQ,aR,aS,b,C,aT,q,aU,X,r,Y,D,k,s,aV int32
var Z,aW,E,F,aa,ab,ac,t,ad,u,ae,aX,aY,af,ag,aZ int32
var a0,a1,g,G,ah,ai,a2,a3,a4,H,I,a5,a6,a7,aj,ak int32
var al,am,J,an,ao,K,ap,a8,a9,ba,v,aq,bb,bc,L,w int32
var ar,bd,N,as,be,bf,x,at,e,f,bg,y,bh,au,av,bi int32
var aw,bj,bk,bl,bm,bn,bo,z,O,h,i,ax,c,j,l,bp int32
var A,ay,az,aA,bq,br,bs,bt,bu,P,aB,bv,Q,bw,bx,by int32
var bz,bA,n,bB,bC,R,aC,o,S,bD,bE,bF,bG,aD,B,aE int32
var d,bH,bI,aF,bJ,bK,bL,bM,bN,bO,aG,T,aH,p,aI,bP int32
var bQ,bR,bS,bT,bU,aJ,bV,bW,bX int32
var bY,aK,bZ,aL,U,aM,aN,b0,b1,V,aO,aP int64
_,_,_=bz,bF,bN
W=0
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto p
}
aS=m.G0
b=aS-48
m.G0=b
*_i64(a,uint32(b)+40)=0
C= *_i32(a,uint32(l0)+28)
if 3<=uint32(C){goto q
}
if C==0{goto r
}
r=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==8{goto s
}
af=Y
t:if af&255==1{g=0
goto d
}
ag= *(*int32)(unsafe.Add(a,_consts[49]))
if ag==0{goto u
}
a0= *_i32(a,uint32(ag)+4)
Fn11503(m,4,1,a0+20,0,r)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b:m.G0=b+48
return
p:base.Wasm_trap_unreachable()
for{}
q:Fn11502(m,0,2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
aU=m.ExcPending
if aU==0{goto b
}
a:return
g:bd=int32(*_u8(a,uint32(L-8)))
if bd==1{goto v
}
w:c=0
V=aM
j=W
h:l=Fn11465(m,base.I32_wrap_i64(V),16,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aO= *_i64(a,uint32(b)+40)
if aO<=base.I64_extend_i32_s(c){n=0
goto e
}
aP=0
*_i64(a,uint32(b)+16)=aP
*_i64(a,uint32(b)+8)=aP
A= *_i32(a,uint32(w))
if ar!=0{goto x
}
ay=b+24
y:if c!=0{goto z
}
az=ay
A:aA=base.I32_wrap_i64(aO)-c
if aA<=0{goto i
}
if l==0{goto i
}
bq=int32(*_u8(a,uint32(A)+16))
if bq&1!=0{goto B
}
i: *_i32(a,uint32(A)+8)=3
P= -1
C:if 0<=P{n=P
goto e
}
aB= *_i32(a,uint32(w))
if aB==0{goto D
}
bv= *_i32(a,uint32(aB)+8)
Q=bv
E:if c!=0{goto F
}
G:Fn11415(m,l)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if j!=0{goto H
}
I:by= *(*int32)(unsafe.Add(a,_consts[50]))
bz=Fn11970(m,by,9058642,base.I64_extend_i32_u(Q))
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
J:U= *_i64(a,uint32(b)+40)
if U<=0{goto K
}
if uint64(U)<2147483648{L=I
aM=U
w=al
ar=ak
goto g
}
*_i32(a,uint32(b))=2147483647
Fn11511(m,2,9098301,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
j:ao= -1
K= *_i32(a,uint32(J))
if K==0{v=ao
goto k
}
ap= *_i32(a,uint32(K))
if ap==0{v=ao
goto k
}
a8= *_i32(a,uint32(ap)+36)
a9=m.T0[a8].(func(*base.Module,int32)int32)(m,K)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
v=a9
k:if v<=0{goto L
}
aq=v
M:aL=base.I64_extend_i32_s(aq)
*_i64(a,uint32(b)+40)=aL
L=am
aM=aL
w=J
ar=an
goto g
r:X= *_i32(a,uint32(l0)+16)
am=X
J=X-16
an=1
goto j
d:if C!=2{goto N
}
G=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah!=4{goto O
}
bY= *_i64(a,uint32(G))
aK=bY
ai=0
P: *_i64(a,uint32(b)+40)=aK
H=ai
l:I= *_i32(a,uint32(l0)+16)
if g!=0{goto Q
}
R:aj=0
ak=base.B2i32(g==aj)
al=I-16
if H==aj{goto J
}
am=I
J=al
an=ak
goto j
s:D= *_i32(a,uint32(r))
k= *(*int32)(unsafe.Add(a,_consts[49]))
if k==0{g=D
goto d
}
s= *_i32(a,uint32(D)+16)
if s==k{g=D
goto d
}
aV=int32(*_u8(a,uint32(k)+16))
if aV&1!=0{goto S
}
ac=s
T:t= *_i32(a,uint32(ac)+8)
ad=base.B2i32(t==k)
if t==k{u=ad
goto f
}
if t!=0{ac=t
goto T
}
u=ad
f:ae=u
U:if ae!=0{goto V
}
aY=int32(*_u8(a,uint32(l0)+56))
af=aY
goto t
S:Z= *_i32(a,uint32(s)+312)
if Z==0{goto W
}
aW= *_i32(a,uint32(s)+328)
E=aW
F=Z-1
X:aa= *_i32(a,uint32(E))
ab=base.B2i32(aa==k)
if aa==k{u=ab
goto f
}
if F!=0{E=E+4
F=F-1
goto X
}
u=ab
goto f
W:ae=0
goto U
V:aX= *_i32(a,uint32(r))
g=aX
goto d
u:Fn11503(m,9,1,0,19,r)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
N:H=1
goto l
Y:a2=Fn11526(m,G,b+40,2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{H=0
goto l
}
Fn11503(m,9,2,0,1,G)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
O:if ah!=1{goto Y
}
aK=0
ai=1
goto P
Q:a5=int32(*_u8(a,uint32(g-4)))
if a5!=1{bZ= *_i64(a,uint32(g-16))
*_i64(a,uint32(b)+24)=bZ
a7= *_i32(a,uint32(g-8))
*_i32(a,uint32(b)+32)=a7
goto R
}
Fn11511(m,1,8876852,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
L:aq=64
goto M
K:Fn11511(m,2,9435437,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
Z:be= *_i32(a,uint32(N)+8)
bf= *_i32(a,uint32(N)+16)
x=bf
at=as
e=0
f=W
aa:bg=int32(*_u8(a,uint32(x+8)))
if bg==0{h=e
i=f
goto c
}
y= *_i32(a,uint32(x))
bh=int32(*_u8(a,uint32(y-22)))
if bh!=0{h=e
i=f
goto c
}
au= *_i32(a,uint32(y-20))
if au==0{h=e
i=f
goto c
}
av= *_i32(a,uint32(au))
if av==0{h=e
i=f
goto c
}
bi= *_i32(a,uint32(y-52))
if bi&65!=1{h=e
i=f
goto c
}
aw=y-56
bj= *_i32(a,uint32(aw))
bk=m.T0[av].(func(*base.Module,int32)int32)(m,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{h=e
i=f
goto c
}
if f==0{goto ab
}
z=f
ac: *_i32(a,uint32(z+e<<2))=aw
O=e+1
aN=base.I64_extend_i32_s(O)
b0= *_i64(a,uint32(b)+40)
if aN==b0{c=O
V=aN
j=z
goto h
}
h=O
i=z
c:ax=at-1
if ax!=0{x=x+(32-be<<2&16)
at=ax
e=h
f=i
goto aa
}
b1= *_i64(a,uint32(b)+40)
c=h
V=b1
j=i
goto h
v:N= *_i32(a,uint32(L-12))
as= *_i32(a,uint32(N)+20)
if as!=0{goto Z
}
goto w
ab:bm= *_i32(a,uint32(b)+40)
bn=Fn11465(m,bm,4,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
z=bn
goto ac
e:bB=Fn13257(m,c+n)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bB
if 0<c{goto ad
}
ae:if n!=0{goto af
}
ag:if 0<c{goto ah
}
Fn11415(m,l)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if j==0{goto b
}
m:Fn11415(m,j)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
x:ay=0
goto y
z:az=b+8
goto A
B:br= *_i32(a,uint32(A))
bs= *_i32(a,uint32(br)+28)
bt=m.T0[bs].(func(*base.Module,int32,int32,int32,int32)int32)(m,A,l,aA,az)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
P=bt
goto C
D:Q=3
goto E
F:if Q==7{n=0
goto e
}
goto G
H:Fn11415(m,j)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto I
ad:R=j
aC=c
ai:o= *_i32(a,uint32(R))
S=1
*_u8(a,uint32(o)+35)=uint8(S)
*_i32(a,uint32(o)+8)=S
bD= *_i32(a,uint32(o)+56)
*_i32(a,uint32(o)+56)=bD+S
*_i32(a,uint32(b)+16)=776
*_i32(a,uint32(b)+8)=o+56
bE= *_i32(a,uint32(l1))
bF=Fn13301(m,bE,b+8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aD=aC-1
if aD!=0{R=R+4
aC=aD
goto ai
}
goto ae
af:B=l+8
aE=n
aj:d= *_i32(a,uint32(B+4))
if d==0{goto n
}
bH=int32(*_u8(a,uint32(d)+4))
if bH&32!=0{goto ak
}
al:aF= *_i32(a,uint32(B))
bJ=int32(*_u8(a,uint32(d)+35))
if bJ==1{goto am
}
*_i32(a,uint32(d)+8)=aF
bL= *_i32(a,uint32(d)+56)
*_i32(a,uint32(d)+56)=bL+1
*_i32(a,uint32(b)+16)=776
*_i32(a,uint32(b)+8)=d+56
bM= *_i32(a,uint32(l1))
bN=Fn13301(m,bM,b+8)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
n:aG=aE-1
if aG!=0{B=B+16
aE=aG
goto aj
}
goto ag
ak:bI=1
*_u8(a,uint32(d)+34)=uint8(bI)
goto al
am:bK= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=bK|aF
goto n
ah:T=j
aH=c
an:p= *_i32(a,uint32(T))
aI=0
*_u8(a,uint32(p)+35)=uint8(aI)
bP=int32(*_u8(a,uint32(p)+4))
if bP&32==aI{goto o
}
bQ=int32(*_u8(a,uint32(p)+34))
if bQ!=0{goto o
}
bR=1
*_u8(a,uint32(p)+34)=uint8(bR)
bS= *_i32(a,uint32(w))
bT= *_i32(a,uint32(p)+44)
Fn11106(m,bS,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
o:aJ=aH-1
if aJ!=0{T=T+4
aH=aJ
goto an
}
Fn11415(m,l)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto m
goto m
}
func Fn10057(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bB,b,bC,bD,bE,bF,E,bG,bH,ap,F,G,aq,H,ar,I int32
var J,bI,as,bJ,d,bK,j,g,bL,o,at,K,bM,au,av,aw int32
var bN,bO,bP,bQ,bR,bS,L,p,ax,N,bT,ay,O,k,az,bU int32
var bV,bW,aA,bX,bY,bZ,aB,P,b0,b1,c,b2,Q,R,b3,aC int32
var S,T,U,aD,aE,aF,V,aG,W,aH,b4,aI,aJ,b5,aK,b6 int32
var X,Y,b7,aL,Z,aa,ab,aM,aN,aO,ac,aP,ad,aQ,aR,b8 int32
var b9,ca,cb,aS,cc,cd,aT,aU,ce,cf,aV,aW,aX,cg,ch,ci int32
var cj,ck,cl,aY,aZ,a0,a1,a2,cm,cn,a3,co,a4,cp,a5,a6 int32
var a7,a8,a9,cq,cr,e,q,r,ba,ae,cs,bb,bc,bd,ct,cu int32
var cv,cw,cx,cy,af,s,be,ag,cz,bf,ah,l,bg,cA,cB,cC int32
var bh,cD,cE,cF,bi,ai,f,cG,cH,cI,h,cJ,t,u,cK,cL int32
var i,cM,cN,cO,cP,aj,cQ,cR,cS,cT,cU,cV,v,cW,bj,bk int32
var cX,cY,w,cZ,bl,bm,c0,c1,bn,ak,bo,al,am,c2,bp,c3 int32
var n,bq,br,x,an,c4,bs,y,c5,c6,c7,c8,c9,bt,da,db int32
var ao,z,dc,dd,de,A,df,bu,bv,dg,dh,di,dj,dk,dl,dm int32
var dn,do,dp,dq,B,dr,ds,dt,du,dv,C,dw,bw,bx,dx,dy int32
var dz,dA,dB,D,dC,by,bz,dD,dE,dF,dG int32
var bA int64
_,_,_,_=cm,cq,dz,dF
bB=m.G0
b=bB-80
m.G0=b
bC=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bC!=1{goto b
}
bD=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bD&1==0{goto b
}
bE=0
*_u8(a,uint32(b)+55)=uint8(bE)
bF=int32(*_u8(a,uint32(l0)+55))
if bF!=0{goto d
}
E= *(*int32)(unsafe.Add(a,_consts[53]))
if E==0{goto d
}
bG= *_i32(a,uint32(E)+12)
if bG==0{goto d
}
bH=int32(*_u8(a,uint32(l0)+28))
if bH&1==0{goto d
}
ap= *_i32(a,uint32(E))
if ap==0{goto d
}
F=ap
z:G= *_i32(a,uint32(F))
aq= *(*int32)(unsafe.Add(a,_consts[54]))
if aq!=0{d=aq
goto l
}
H=0
ar= *(*int32)(unsafe.Add(a,_consts[55]))
if ar==H{d=H
goto l
}
I=ar
A:J= *_i32(a,uint32(I)+12)
if J!=0{goto B
}
C:as= *_i32(a,uint32(I)+32)
if as!=0{I=as
goto A
}
d=H
l:if d==0{goto a
}
bK= *_i32(a,uint32(l0)+16)
if bK==16{goto D
}
X= *_i32(a,uint32(G)+28)
if X==d{goto h
}
Y= *_i32(a,uint32(X)+16)
b7= *_i32(a,uint32(d)+16)
if Y!=b7{goto a
}
aL=20
Z=0
if Y==Z{ad=Z
goto s
}
aa=X+aL
ab=d+aL
aM=Y
E:aN=int32(*_u8(a,uint32(aa)))
aO=int32(*_u8(a,uint32(ab)))
if aN==aO{goto F
}
ad=aN-aO
s:if ad!=0{goto a
}
h:aQ= *_i32(a,uint32(G)+36)
aR= *_i32(a,uint32(l0)+148)
b8= *_i32(a,uint32(aR)+108)
if uint32(aQ)<uint32(b8){goto a
}
b9= *_i32(a,uint32(aR)+112)
if uint32(b9)<uint32(aQ){goto a
}
ca=int32(*_u8(a,uint32(l0)+55))
if ca!=0{goto d
}
cb=1
*_u8(a,uint32(l0)+55)=uint8(cb)
aS= *_i32(a,uint32(l0)+8)
cc= *_i32(a,uint32(l0)+72)
cd= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+40)=cd
aT=20
*_i32(a,uint32(b)+36)=cc+aT
if aS!=0{goto G
}
aU=8390360
H: *_i32(a,uint32(b)+32)=aU
Fn9927(m,2,10,9325781,9534204,b+32)
a=m.M
ce=m.ExcPending
if ce!=0{goto c
}
d:aW=0
*_i32(a,uint32(b)+76)=aW
aX= *(*int32)(unsafe.Add(a,_consts[56]))
if aX==aW{goto i
}
cg= *_i32(a,uint32(aX)+16)
if cg==0{goto i
}
ch= *_i32(a,uint32(l0)+72)
ci= *_i32(a,uint32(l0)+68)
cj=Fn10055(m,ch,ci,b+72,b+68,b+67)
a=m.M
ck=m.ExcPending
if ck!=0{goto c
}
if cj==1{goto i
}
cl= *_i32(a,uint32(l0)+16)
switch cl-1{case 0:goto I
case 1,2:goto J
default:}
K:cY=int32(*_u8(a,uint32(b)+67))
if cY!=1{goto i
}
w= *_i32(a,uint32(b)+72)
cZ= *_i32(a,uint32(w)+12)
bl=cZ-1
*_i32(a,uint32(w)+12)=bl
if bl==0{goto L
}
i:c0= *(*int32)(unsafe.Add(a,_consts[57]))
if c0==0{goto b
}
if l2==0{goto b
}
if l1&8==0{goto b
}
c1=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if c1&1!=0{goto b
}
bn= *(*int32)(unsafe.Add(a,_consts[54]))
if bn!=0{n=bn
goto m
}
ak=0
bo= *(*int32)(unsafe.Add(a,_consts[55]))
if bo==ak{n=ak
goto m
}
al=bo
M:am= *_i32(a,uint32(al)+12)
if am!=0{goto N
}
O:bp= *_i32(a,uint32(al)+32)
if bp!=0{al=bp
goto M
}
n=ak
m:if n==0{goto n
}
bq=0
bA= *(*int64)(unsafe.Add(a,_consts[59]))
if bA== -1{goto P
}
z=base.I32_wrap_i64(bA)
o:dc=Fn10055(m,n,z,b+60,b+56,b+55)
a=m.M
dd=m.ExcPending
if dd!=0{goto c
}
if dc==1{goto b
}
de=int32(*_u8(a,uint32(b)+55))
if de!=1{goto n
}
A= *_i32(a,uint32(b)+60)
df= *_i32(a,uint32(A)+12)
bu=df-1
*_i32(a,uint32(A)+12)=bu
if bu==0{goto Q
}
n:dg= *_i32(a,uint32(l0)+72)
dh= *_i32(a,uint32(l0)+68)
di=Fn10055(m,dg,dh,b+60,b+56,b+55)
a=m.M
dj=m.ExcPending
if dj!=0{goto c
}
if di==1{goto b
}
dk= *(*int32)(unsafe.Add(a,_consts[60]))
if dk!=0{goto R
}
dl= *(*int32)(unsafe.Add(a,_consts[61]))
if dl==0{goto p
}
dm= *(*int32)(unsafe.Add(a,_consts[62]))
dn=int32(*_u16(a,uint32(l0)+28))
if dm<int32(uint32(dn)>>1){goto p
}
*(*int32)(unsafe.Add(a,_consts[61]))=0
S:do= *(*int32)(unsafe.Add(a,_consts[63]))
dp= *_i32(a,uint32(b)+60)
dq= *_i32(a,uint32(b)+56)
B=0
dr= *(*int32)(unsafe.Add(a,_consts[64]))
ds= *_i32(a,uint32(dr)+16)
dt=m.T0[ds].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,do,dp,dq,1,B,B,B,B,l2)
a=m.M
du=m.ExcPending
if du!=0{goto c
}
if dt!=0{goto p
}
dv=int32(*_u8(a,uint32(b)+55))
if dv!=1{goto q
}
C= *_i32(a,uint32(b)+60)
dw= *_i32(a,uint32(C)+12)
bw=dw-1
*_i32(a,uint32(C)+12)=bw
if bw==0{goto T
}
U:dx=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if dx==1{goto V
}
W: *(*int64)(unsafe.Add(a,_consts[65]))=0
dA=0
*(*uint8)(unsafe.Add(a,_consts[51]))=uint8(dA)
b:m.G0=b+80
return
a:aV= *_i32(a,uint32(F)+8)
if aV!=0{F=aV
goto z
}
goto d
X:bJ= *_i32(a,uint32(J)+104)
d=bJ
goto l
B:bI=int32(*_u8(a,uint32(J)))
if bI!=1{goto X
}
goto C
Y:Fn11415(m,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto c
}
goto a
D:j= *_i32(a,uint32(d)+16)
if j<13{goto a
}
g=d+20
bL=Fn37990(m,8984770,g+j-13)
a=m.M
if bL!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[66]))
if g!=0{goto Z
}
bQ= *_i32(a,uint32(o))
bR= *_i32(a,uint32(o)+12)
bS=base.I32_rem_u_s(int32(-1237862857),bR)
L=0
p=0
ax=bQ+bS<<2
aa:N=0
bT= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(bT))
if ay==N{P=N
goto t
}
O=ay
ab:k= *_i32(a,uint32(O))
az= *_i32(a,uint32(k)+12)
if g==0{goto ac
}
if az==1{goto e
}
bV= *_i32(a,uint32(k)+8)
if L!=bV{goto e
}
bW=int32(*_u8(a,uint32(p)))
aA= *_i32(a,uint32(k)+4)
bX=int32(*_u8(a,uint32(aA)))
if bW!=bX{goto e
}
bY=Fn37983(m,p,aA,L)
a=m.M
if bY!=0{goto e
}
ad:bZ= *_i32(a,uint32(k))
*_i32(a,uint32(b+76))=bZ
P=1
t:if P==0{goto a
}
b0= *_i32(a,uint32(b)+76)
b1= *_i32(a,uint32(b0))
*_i32(a,uint32(b)+48)=b1
c=Fn13852(m,0,8444718,b+48)
a=m.M
b2=m.ExcPending
if b2!=0{goto c
}
Q= *_i32(a,uint32(G)+28)
if c==Q{goto u
}
R= *_i32(a,uint32(Q)+16)
b3= *_i32(a,uint32(c)+16)
if R==b3{goto ae
}
af:aH= *_i32(a,uint32(c)+4)
if aH&64!=0{goto a
}
b4= *_i32(a,uint32(c))
aI=b4-1
*_i32(a,uint32(c))=aI
if aI!=0{goto a
}
if aH&128==0{goto Y
}
Fn38023(m,c)
a=m.M
goto a
Z:if j==0{goto ag
}
at=5381
K=g
ah:bM=int32(*_i8(a,uint32(K)))
au=bM^at*33
av=K+1
if uint32(av)<uint32(g+j){at=au
K=av
goto ah
}
aw=au
ai:bN= *_i32(a,uint32(o))
bO= *_i32(a,uint32(o)+12)
bP=base.I32_rem_u_s(aw,bO)
L=j
p=g
ax=bN+bP<<2
goto aa
ag:aw=5381
goto ai
aj:P=N
goto t
e:aB= *_i32(a,uint32(O)+8)
if aB!=0{O=aB
goto ab
}
goto aj
ac:if az==0{goto e
}
bU= *_i32(a,uint32(k)+4)
if bU==p{goto ad
}
goto e
u:aJ= *_i32(a,uint32(c)+4)
if aJ&64!=0{goto h
}
b5= *_i32(a,uint32(c))
aK=b5-1
*_i32(a,uint32(c))=aK
if aK!=0{goto h
}
if aJ&128!=0{goto ak
}
Fn11415(m,c)
a=m.M
b6=m.ExcPending
if b6==0{goto h
}
c:return
ae:aC=20
S=0
if R==S{W=S
goto v
}
T=Q+aC
U=c+aC
aD=R
al:aE=int32(*_u8(a,uint32(T)))
aF=int32(*_u8(a,uint32(U)))
if aE==aF{goto am
}
W=aE-aF
v:if W==0{goto u
}
goto af
am:V=1
aG=aD-V
if aG!=0{T=T+V
U=U+V
aD=aG
goto al
}
W=S
goto v
ak:Fn38023(m,c)
a=m.M
goto h
F:ac=1
aP=aM-ac
if aP!=0{aa=aa+ac
ab=ab+ac
aM=aP
goto E
}
ad=Z
goto s
G:aU=aS+aT
goto H
q:dD=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if dD==1{goto an
}
ao: *(*int64)(unsafe.Add(a,_consts[65]))=0
dG=0
*(*uint8)(unsafe.Add(a,_consts[51]))=uint8(dG)
goto b
w:r= *(*int32)(unsafe.Add(a,_consts[56]))
if e!=0{goto ap
}
cw= *_i32(a,uint32(r))
cx= *_i32(a,uint32(r)+12)
cy=base.I32_rem_u_s(int32(-1237862857),cx)
af=0
s=0
be=cw+cy<<2
aq:ag=0
cz= *_i32(a,uint32(be))
bf= *_i32(a,uint32(cz))
if bf==ag{ai=ag
goto x
}
ah=bf
ar:l= *_i32(a,uint32(ah))
bg= *_i32(a,uint32(l)+12)
if e==0{goto as
}
if bg==1{goto f
}
cB= *_i32(a,uint32(l)+8)
if af!=cB{goto f
}
cC=int32(*_u8(a,uint32(s)))
bh= *_i32(a,uint32(l)+4)
cD=int32(*_u8(a,uint32(bh)))
if cC!=cD{goto f
}
cE=Fn37983(m,s,bh,af)
a=m.M
if cE!=0{goto f
}
at:cF= *_i32(a,uint32(l))
*_i32(a,uint32(b+76))=cF
ai=1
x:if ai==0{goto g
}
f= *_i32(a,uint32(b)+76)
cG= *_i32(a,uint32(f)+44)
if cG!=0{goto g
}
cH= *_i32(a,uint32(f)+24)
if cH!=l1&63{goto g
}
cI= *_i32(a,uint32(f)+48)
if cI!=0{goto au
}
av:h=1
cJ= *_i32(a,uint32(f)+52)
t=cJ+h
*_i32(a,uint32(f)+52)=t
u= *_i32(a,uint32(f)+56)
if u==0{i=h
goto j
}
cK= *_i32(a,uint32(f)+60)
switch cK{case 0:i=h
goto j
case 1:goto aw
case 2:goto ax
case 3:goto ay
default:}
r:i=0
j:if i==0{goto g
}
if l1&8==0{goto az
}
aA:cN= *(*int32)(unsafe.Add(a,_consts[63]))
cO= *_i32(a,uint32(b)+72)
cP= *_i32(a,uint32(b)+68)
aj=0
cQ= *_i32(a,uint32(b)+76)
cR= *(*int32)(unsafe.Add(a,_consts[64]))
cS= *_i32(a,uint32(cR)+16)
cT=m.T0[cS].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,cN,cO,cP,1,aj,aj,aj,cQ,l2)
a=m.M
cU=m.ExcPending
if cU!=0{goto c
}
if cT!=0{goto g
}
Fn38023(m,e)
a=m.M
cV=int32(*_u8(a,uint32(b)+67))
if cV==0{goto q
}
v= *_i32(a,uint32(b)+72)
cW= *_i32(a,uint32(v)+12)
bj=cW-1
*_i32(a,uint32(v)+12)=bj
if bj==0{goto aB
}
aC:goto q
J:a3= *_i32(a,uint32(l0))
co= *_i32(a,uint32(a3)+16)
a4= *_i32(a,uint32(l0)+8)
cp= *_i32(a,uint32(a4)+16)
a5=co+cp
a6=a5+5
a7=Fn38022(m,a6)
a=m.M
a8=20
*_i32(a,uint32(b)+24)=a4+a8
*_i32(a,uint32(b)+20)=a3+a8
if l1&4!=0{goto aD
}
a9=82
aE: *_i32(a,uint32(b)+16)=a9
cq=Fn11088(m,a7,a6,8609432,b+16)
a=m.M
cr=m.ExcPending
if cr!=0{goto c
}
e=a7
q=a5+4
goto w
I:aY= *_i32(a,uint32(l0)+8)
aZ= *_i32(a,uint32(aY)+16)
a0=aZ+3
a1=Fn38022(m,a0)
a=m.M
*_i32(a,uint32(b)+4)=aY+20
if l1&4!=0{goto aF
}
a2=82
aG: *_i32(a,uint32(b))=a2
cm=Fn11088(m,a1,a0,8609645,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto c
}
e=a1
q=aZ+2
goto w
aF:a2=67
goto aG
aD:a9=67
goto aE
g:Fn38023(m,e)
a=m.M
goto K
ap:if q==0{goto aH
}
ba=5381
ae=e
aI:cs=int32(*_i8(a,uint32(ae)))
bb=cs^ba*33
bc=ae+1
if uint32(bc)<uint32(e+q){ba=bb
ae=bc
goto aI
}
bd=bb
aJ:ct= *_i32(a,uint32(r))
cu= *_i32(a,uint32(r)+12)
cv=base.I32_rem_u_s(bd,cu)
af=q
s=e
be=ct+cv<<2
goto aq
aH:bd=5381
goto aJ
aK:ai=ag
goto x
f:bi= *_i32(a,uint32(ah)+8)
if bi!=0{ah=bi
goto ar
}
goto aK
as:if bg==0{goto f
}
cA= *_i32(a,uint32(l)+4)
if cA==s{goto at
}
goto f
au: *_i32(a,uint32(f)+44)=1
goto av
ay:cL=base.I32_rem_s(t,u)
if cL==0{i=h
goto j
}
goto r
ax:if t!=u{goto r
}
i=h
goto j
aw:if t<u{goto r
}
i=h
goto j
aL: *(*int32)(unsafe.Add(a,_consts[67]))=1
cX= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[68]))=cX
goto g
az:cM=int32(*_u16(a,uint32(l0)+28))
if cM&1!=0{goto aL
}
goto aA
aB:bk= *_i32(a,uint32(v)+8)
if bk!=0{goto aM
}
aN:Fn38023(m,v)
a=m.M
goto aC
aM:Fn38023(m,bk)
a=m.M
goto aN
L:bm= *_i32(a,uint32(w)+8)
if bm!=0{goto aO
}
aP:Fn38023(m,w)
a=m.M
goto i
aO:Fn38023(m,bm)
a=m.M
goto aP
aQ:c3= *_i32(a,uint32(am)+104)
n=c3
goto m
N:c2=int32(*_u8(a,uint32(am)))
if c2!=1{goto aQ
}
goto O
P:br= *(*int32)(unsafe.Add(a,_consts[55]))
if br==0{ao=bq
goto y
}
x=br
aR:an= *_i32(a,uint32(x)+12)
if an!=0{goto aS
}
aT:bs= *_i32(a,uint32(x)+32)
if bs!=0{x=bs
goto aR
}
ao=bq
y:z=ao
goto o
aU:y= *_i32(a,uint32(x))
if y==0{goto aV
}
c7= *(*int32)(unsafe.Add(a,_consts[42]))
if c7==0{goto k
}
c8=int32(*_u8(a,uint32(y)+24))
if c8!=149{goto k
}
c9= *_i32(a,uint32(y)+20)
if c9!=0{goto k
}
bt= *(*int32)(unsafe.Add(a,_consts[69]))
if bt==0{goto k
}
da= *_i32(a,uint32(bt)+20)
z=da
goto o
aS:c4=int32(*_u8(a,uint32(an)))
if c4!=1{goto aU
}
goto aT
aV:c5= *_i32(a,uint32(an)+68)
c6= *_i32(a,uint32(c5)+20)
z=c6
goto o
k:db= *_i32(a,uint32(y)+20)
ao=db
goto y
Q:bv= *_i32(a,uint32(A)+8)
if bv!=0{goto aW
}
aX:Fn38023(m,A)
a=m.M
goto n
aW:Fn38023(m,bv)
a=m.M
goto aX
p:dB=int32(*_u8(a,uint32(b)+55))
if dB!=1{goto b
}
D= *_i32(a,uint32(b)+60)
dC= *_i32(a,uint32(D)+12)
by=dC-1
*_i32(a,uint32(D)+12)=by
if by==0{goto aY
}
aZ:goto b
R: *(*int32)(unsafe.Add(a,_consts[60]))=0
goto S
T:bx= *_i32(a,uint32(C)+8)
if bx!=0{goto a0
}
a1:Fn38023(m,C)
a=m.M
goto U
a0:Fn38023(m,bx)
a=m.M
goto a1
V:dy= *(*int32)(unsafe.Add(a,_consts[70]))
dz=Fn14042(m,dy)
a=m.M
goto W
aY:bz= *_i32(a,uint32(D)+8)
if bz!=0{goto a2
}
a3:Fn38023(m,D)
a=m.M
goto aZ
a2:Fn38023(m,bz)
a=m.M
goto a3
an:dE= *(*int32)(unsafe.Add(a,_consts[70]))
dF=Fn14042(m,dE)
a=m.M
goto ao
}
func Fn10178(m*base.Module,l0 int32){a:=m.M
var fr,b,fs,ft,fu,fv,P,aS,cN,fw,fx,cO,fy,Q,fz,R int32
var fA,fB,fC,fD,fE,cP,aT,cQ,fF,fG,K,S,fH,fI,T,fJ int32
var fK,fL,fM,N,aU,D,cR,aV,cS,fN,cT,cU,cV,aW,fO,fP int32
var c,U,aX,aY,fQ,fR,cW,V,fS,cX,cY,aZ,a0,fT,fU,fV int32
var fW,d,W,a1,a2,fX,fY,cZ,X,fZ,c0,c1,a3,a4,f0,f1 int32
var f2,f3,e,Y,a5,a6,f4,f5,c2,Z,f6,c3,c4,a7,a8,f7 int32
var f8,f9,ga,f,aa,a9,ba,gb,gc,c5,ab,gd,c6,c7,bb,bc int32
var ge,gf,gg,gh,gi,gj,g,ac,bd,be,gk,gl,c8,ad,gm,c9 int32
var da,bf,bg,gn,gp,gq,gr,gs,db,gt,h,gu,bh,bi,dc,gv int32
var gw,dd,ae,gx,de,df,bj,bk,gy,gz,dg,gA,gB,gC,dh,gD int32
var bl,di,dj,gE,dk,dl,i,dm,gF,af,dn,do,dp,bm,gG,E int32
var bn,bo,gH,gI,dq,ag,gJ,dr,ds,bp,bq,gK,gL,gM,gN,j int32
var gO,br,bs,dt,gP,gQ,du,ah,gR,dv,dw,bt,bu,gS,gT,dx int32
var gU,gV,k,dy,gW,ai,dz,dA,dB,bv,gX,F,bw,bx,gY,gZ int32
var dC,aj,g0,dD,dE,by,bz,g1,g2,g3,g4,l,g5,bA,bB,dF int32
var g6,g7,dG,ak,g8,dH,dI,bC,bD,g9,ha,dJ,hb,hc,n,dK int32
var dL,dM,dN,hd,al,dO,dP,dQ,bE,he,G,bF,bG,hf,hg,dR int32
var am,hh,dS,dT,bH,bI,hi,hj,hk,hl,o,hm,bJ,bK,dU,hn int32
var ho,dV,an,hp,dW,dX,bL,bM,hq,hr,dY,hs,ht,hu,dZ,bN int32
var L,hv,d0,d1,d2,bO,hw,hx,p,ao,bP,bQ,hy,hz,d3,ap int32
var hA,d4,d5,bR,bS,hB,hC,hD,hE,q,aq,bT,bU,hF,hG,d6 int32
var ar,hH,d7,d8,bV,bW,hI,hJ,hK,hL,r,as,bX,bY,hM,hN int32
var d9,at,hO,ea,eb,bZ,b0,hP,hQ,hR,hS,s,au,b1,b2,hT int32
var hU,ec,av,hV,ed,ee,b3,b4,hW,hX,hY,hZ,h0,h1,t,aw int32
var b5,b6,h2,h3,ef,ax,h4,eg,eh,b7,b8,h5,h6,h7,h8,h9 int32
var ei,ia,u,ib,b9,ca,ej,ic,id,ek,ay,ie,el,em,cb,cc int32
var ig,ih,en,ii,ij,v,az,cd,ce,ik,il,eo,aA,im,ep,eq int32
var cf,cg,in,io,ip,iq,w,er,ir,aB,es,et,eu,ch,is,H int32
var ci,cj,it,iu,ev,aC,iv,ew,ex,ck,cl,iw,ix,iy,iz,x int32
var iA,cm,cn,ey,iB,iC,ez,aD,iD,eA,eB,co,cp,iE,iF,eC int32
var iG,iH,y,eD,iI,aE,eE,eF,eG,cq,iJ,I,cr,cs,iK,iL int32
var eH,aF,iM,eI,eJ,ct,cu,iN,iO,iP,iQ,z,iR,cv,cw,eK int32
var iS,iT,eL,aG,iU,eM,eN,cx,cy,iV,iW,eO,iX,iY,A,eP int32
var eQ,eR,eS,iZ,aH,eT,eU,eV,cz,i0,J,cA,cB,i1,i2,eW int32
var aI,i3,eX,eY,cC,cD,i4,i5,i6,i7,B,i8,cE,cF,eZ,i9 int32
var ja,e0,aJ,jb,e1,e2,cG,cH,jc,jd,e3,je,jf,e4,C,jg int32
var cI,cJ,e5,jh,ji,e6,aK,jj,e7,e8,cK,cL,jk,jl,e9,jm int32
var jn,fa,cM,jo,aL,jp,jq,jr,js,O,jt,ju,jv,fb,jw,jx int32
var jy,jz,jA,fc int32
var jB,jC,jD,jE,jF,jG,jH,fd,jI,fe,jJ,aM,ff,fg,jK,jL int64
var aN,fh,fi,aO,fj,fk,jM,aP,fl,fm,jN,jO,aQ,fn,fo,aR int64
var fp,fq int64
_,_=jr,jx
fr=m.G0
b=fr-1056
m.G0=b
fs= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(b)+1048)=fs
jB= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(b)+1040)=jB
jC= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+1032)=jC
ft=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if ft==1{goto af
}
ag:m.G0=b+1056
return
af:fu=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
*_u8(a,uint32(b)+4)=uint8(fu)
fv= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b))=fv
P=l0-160
aS= *(*int32)(unsafe.Add(a,_consts[63]))
cN= *_i32(a,uint32(aS)+12)
if uint32(P)<uint32(cN){goto c
}
fw= *_i32(a,uint32(aS)+8)
fx= *_i32(a,uint32(aS)+4)
if uint32(cN+fw*(fx-1))<uint32(P){goto c
}
cO=l0-32
fy= *_i32(a,uint32(cO))
if fy!=0{goto c
}
Q=Fn38022(m,16)
a=m.M
*_i32(a,uint32(Q)+8)=7760
*_i32(a,uint32(Q)+12)=0
*_i64(a,uint32(Q))=0
*_i32(a,uint32(cO))=Q
c:fz= *_i32(a,uint32(l0)+128)
if fz==0{goto ah
}
ai:jD=Fn9959(m)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
jE= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+112)=0
jF= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l0)+104)=jF+(jD-jE)
fB= *(*int32)(unsafe.Add(a,_consts[77]))
fC= *_i32(a,uint32(fB+8))
fD= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l0)+124)=0
fE= *_i32(a,uint32(l0)+120)
cP=fE+(fC-fD)
*_i32(a,uint32(l0)+120)=cP
aT= *(*int32)(unsafe.Add(a,_consts[63]))
cQ= *_i32(a,uint32(aT)+12)
if uint32(P)<uint32(cQ){goto D
}
fF= *_i32(a,uint32(aT)+8)
fG= *_i32(a,uint32(aT)+4)
if uint32(cQ+fF*(fG-1))<uint32(P){goto D
}
K=Fn38022(m,40)
a=m.M
S= *_i32(a,uint32(l0)+140)
fH=int32(*_u8(a,uint32(S)+4))
if fH&64==0{goto aj
}
ak: *_i32(a,uint32(K)+8)=S
T= *_i32(a,uint32(l0)+144)
fJ=int32(*_u8(a,uint32(T)+4))
if fJ&64==0{goto al
}
am: *_i32(a,uint32(K)+12)=T
*_i32(a,uint32(K)+32)=cP
jG= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(K)+24)=jG
fL= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(K)+16)=fL
fM=int32(*_u16(a,uint32(l0)+28))
*_i32(a,uint32(K)+4)=fM&1
N= *_i32(a,uint32(l0-32))
aU= *_i32(a,uint32(N)+4)
D=Fn38022(m,12)
a=m.M
*_i32(a,uint32(D))=K
cR= *_i32(a,uint32(N)+12)
if cR==0{goto an
}
*_i32(a,uint32(D)+4)=aU
aV= *_i32(a,uint32(aU)+8)
*_i32(a,uint32(D)+8)=aV
if aV!=0{goto ao
}
cS=N
ap: *_i32(a,uint32(cS)+4)=D
*_i32(a,uint32(aU)+8)=D
aq: *_i32(a,uint32(N)+12)=cR+1
D:fN=int32(*_u8(a,uint32(l0)+28))
if fN&1==0{goto ar
}
f=b+1032
aa=3
a9= *_i32(a,uint32(f)+4)
if a9==0{goto d
}
ba= *_i32(a,uint32(f))
if ba==0{goto d
}
if uint32(a9-1)<uint32(aa+ba){goto d
}
gb= *_i32(a,uint32(f)+8)
bb=gb
bc=ba
E:base.MemoryCopy(m,bb+bc,int32(9358586),aa)
ge= *_i32(a,uint32(f)+8)
gf= *_i32(a,uint32(f))
gg=0
*_u8(a,uint32(ge+gf+aa))=uint8(gg)
gh= *_i32(a,uint32(f))
*_i32(a,uint32(f))=gh+aa
gi= *_i32(a,uint32(l0)+140)
Fn10180(m,b+1032,gi+20)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
g=b+1032
ac=4
bd= *_i32(a,uint32(g)+4)
if bd==0{goto e
}
be= *_i32(a,uint32(g))
if be==0{goto e
}
if uint32(bd-1)<uint32(ac+be){goto e
}
gk= *_i32(a,uint32(g)+8)
bf=gk
bg=be
F:base.MemoryCopy(m,bf+bg,int32(9358547),ac)
gn= *_i32(a,uint32(g)+8)
gp= *_i32(a,uint32(g))
gq=0
*_u8(a,uint32(gn+gp+ac))=uint8(gq)
gr= *_i32(a,uint32(g))
*_i32(a,uint32(g))=gr+ac
gs= *_i32(a,uint32(l0)+144)
db=gs+20
as:Fn10181(m,b+1032,db)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
h=b+1032
gu=10
bh= *_i32(a,uint32(h)+4)
if bh==0{goto f
}
bi= *_i32(a,uint32(h))
if bi==0{goto f
}
dc=1
if uint32(bh-dc)<uint32(bi+dc){goto f
}
gv= *_i32(a,uint32(h)+8)
bj=gv
bk=bi
G: *_u8(a,uint32(bj+bk))=uint8(gu)
gy= *_i32(a,uint32(h)+8)
gz= *_i32(a,uint32(h))
dg=1
gA=0
*_u8(a,uint32(gy+gz+dg))=uint8(gA)
gB= *_i32(a,uint32(h))
*_i32(a,uint32(h))=gB+dg
gC= *_i32(a,uint32(l0)+128)
dh= *_i32(a,uint32(gC))
if dh!=0{goto at
}
au:i=b+1032
jJ=int64(*_i32(a,uint32(l0)+136))
dm=0
gF=m.G0
af=gF-32
m.G0=af
*_u8(a,uint32(af)+20)=uint8(dm)
aM=jJ
dn=dm
do=af+20
av:dp=1
bm=do-dp
ff=10
fg=base.I64_div_u_s(aM,ff)
gG=base.I32_wrap_i64(aM-fg*ff)|48
*_u8(a,uint32(bm))=uint8(gG)
E=dn+dp
if 9<uint64(aM){aM=fg
dn=E
do=bm
goto av
}
bn= *_i32(a,uint32(i)+4)
if bn==0{goto g
}
bo= *_i32(a,uint32(i))
if bo==0{goto g
}
if uint32(bn-1)<uint32(E+bo){goto g
}
gH= *_i32(a,uint32(i)+8)
bp=bo
bq=gH
H:if E!=0{goto aw
}
ax:gK= *_i32(a,uint32(i)+8)
gL= *_i32(a,uint32(i))
gM=0
*_u8(a,uint32(gK+gL+E))=uint8(gM)
gN= *_i32(a,uint32(i))
*_i32(a,uint32(i))=gN+E
m.G0=af+32
j=b+1032
gO=32
br= *_i32(a,uint32(j)+4)
if br==0{goto h
}
bs= *_i32(a,uint32(j))
if bs==0{goto h
}
dt=1
if uint32(br-dt)<uint32(bs+dt){goto h
}
gP= *_i32(a,uint32(j)+8)
bt=gP
bu=bs
I: *_u8(a,uint32(bt+bu))=uint8(gO)
gS= *_i32(a,uint32(j)+8)
gT= *_i32(a,uint32(j))
dx=1
gU=0
*_u8(a,uint32(gS+gT+dx))=uint8(gU)
gV= *_i32(a,uint32(j))
*_i32(a,uint32(j))=gV+dx
k=b+1032
jK= *_i64(a,uint32(l0)+104)
jL=base.I64_div_u_s(jK+5,int64(10))
dy=0
gW=m.G0
ai=gW-32
m.G0=ai
*_u8(a,uint32(ai)+20)=uint8(dy)
aN=jL
dz=dy
dA=ai+20
ay:dB=1
bv=dA-dB
fh=10
fi=base.I64_div_u_s(aN,fh)
gX=base.I32_wrap_i64(aN-fi*fh)|48
*_u8(a,uint32(bv))=uint8(gX)
F=dz+dB
if 9<uint64(aN){aN=fi
dz=F
dA=bv
goto ay
}
bw= *_i32(a,uint32(k)+4)
if bw==0{goto i
}
bx= *_i32(a,uint32(k))
if bx==0{goto i
}
if uint32(bw-1)<uint32(F+bx){goto i
}
gY= *_i32(a,uint32(k)+8)
by=bx
bz=gY
J:if F!=0{goto az
}
aA:g1= *_i32(a,uint32(k)+8)
g2= *_i32(a,uint32(k))
g3=0
*_u8(a,uint32(g1+g2+F))=uint8(g3)
g4= *_i32(a,uint32(k))
*_i32(a,uint32(k))=g4+F
m.G0=ai+32
l=b+1032
g5=32
bA= *_i32(a,uint32(l)+4)
if bA==0{goto j
}
bB= *_i32(a,uint32(l))
if bB==0{goto j
}
dF=1
if uint32(bA-dF)<uint32(bB+dF){goto j
}
g6= *_i32(a,uint32(l)+8)
bC=g6
bD=bB
K: *_u8(a,uint32(bC+bD))=uint8(g5)
g9= *_i32(a,uint32(l)+8)
ha= *_i32(a,uint32(l))
dJ=1
hb=0
*_u8(a,uint32(g9+ha+dJ))=uint8(hb)
hc= *_i32(a,uint32(l))
*_i32(a,uint32(l))=hc+dJ
n=b+1032
dK= *_i32(a,uint32(l0)+120)
dL=0
if dL<dK{goto aB
}
dM=dL
aC:dN=0
hd=m.G0
al=hd-32
m.G0=al
*_u8(a,uint32(al)+20)=uint8(dN)
aO=base.I64_extend_i32_u(dM)
dO=dN
dP=al+20
aD:dQ=1
bE=dP-dQ
fj=10
fk=base.I64_div_u_s(aO,fj)
he=base.I32_wrap_i64(aO-fk*fj)|48
*_u8(a,uint32(bE))=uint8(he)
G=dO+dQ
if 9<uint64(aO){aO=fk
dO=G
dP=bE
goto aD
}
bF= *_i32(a,uint32(n)+4)
if bF==0{goto k
}
bG= *_i32(a,uint32(n))
if bG==0{goto k
}
if uint32(bF-1)<uint32(G+bG){goto k
}
hf= *_i32(a,uint32(n)+8)
bH=bG
bI=hf
L:if G!=0{goto aE
}
aF:hi= *_i32(a,uint32(n)+8)
hj= *_i32(a,uint32(n))
hk=0
*_u8(a,uint32(hi+hj+G))=uint8(hk)
hl= *_i32(a,uint32(n))
*_i32(a,uint32(n))=hl+G
m.G0=al+32
o=b+1032
hm=10
bJ= *_i32(a,uint32(o)+4)
if bJ==0{goto l
}
bK= *_i32(a,uint32(o))
if bK==0{goto l
}
dU=1
if uint32(bJ-dU)<uint32(bK+dU){goto l
}
hn= *_i32(a,uint32(o)+8)
bL=hn
bM=bK
M: *_u8(a,uint32(bL+bM))=uint8(hm)
hq= *_i32(a,uint32(o)+8)
hr= *_i32(a,uint32(o))
dY=1
hs=0
*_u8(a,uint32(hq+hr+dY))=uint8(hs)
ht= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ht+dY
hu= *_i32(a,uint32(l0)+128)
dZ= *_i32(a,uint32(hu))
if dZ!=0{goto aG
}
aH:C=b+1032
jg=10
cI= *_i32(a,uint32(C)+4)
if cI==0{goto m
}
cJ= *_i32(a,uint32(C))
if cJ==0{goto m
}
e5=1
if uint32(cI-e5)<uint32(cJ+e5){goto m
}
jh= *_i32(a,uint32(C)+8)
cK=jh
cL=cJ
N: *_u8(a,uint32(cK+cL))=uint8(jg)
jk= *_i32(a,uint32(C)+8)
jl= *_i32(a,uint32(C))
e9=1
jm=0
*_u8(a,uint32(jk+jl+e9))=uint8(jm)
jn= *_i32(a,uint32(C))
*_i32(a,uint32(C))=jn+e9
fa= *_i32(a,uint32(b)+1040)
cM= *_i32(a,uint32(b)+1032)
jo=m.G0
aL=jo-16
m.G0=aL
jp= *(*int32)(unsafe.Add(a,_consts[78]))
switch jp-1{case 0:goto aI
case 1:goto aJ
default:}
jz= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(aL))=jz
Fn9927(m,7,0,9296876,9567204,aL)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
O:m.G0=aL+16
fc= *_i32(a,uint32(b+1032)+8)
if fc!=0{goto aK
}
aL:goto ag
ah:R=Fn38022(m,16)
a=m.M
*_i32(a,uint32(R)+8)=7760
*_i32(a,uint32(R)+12)=0
*_i64(a,uint32(R))=0
*_i32(a,uint32(l0)+128)=R
goto ai
a:return
aj:fI= *_i32(a,uint32(S))
*_i32(a,uint32(S))=fI+1
goto ak
al:fK= *_i32(a,uint32(T))
*_i32(a,uint32(T))=fK+1
goto am
an: *_i64(a,uint32(D)+4)=0
*_i32(a,uint32(N))=D
*_i32(a,uint32(N)+4)=D
goto aq
ao:cS=aV
goto ap
ar:cT=1018
cU= *_i32(a,uint32(l0)+144)
cV= *_i32(a,uint32(cU)+16)
if uint32(cT)<uint32(cV){goto aM
}
aW=cV+1
aN:if aW!=0{goto aO
}
aP:fO=0
*_u8(a,uint32(b)+1023)=uint8(fO)
fP= *(*int32)(unsafe.Add(a,_consts[80]))
if fP!=0{goto aQ
}
d=b+1032
W=20
a1= *_i32(a,uint32(d)+4)
if a1==0{goto n
}
a2= *_i32(a,uint32(d))
if a2==0{goto n
}
if uint32(a1-1)<uint32(W+a2){goto n
}
fX= *_i32(a,uint32(d)+8)
a3=fX
a4=a2
P:base.MemoryCopy(m,a3+a4,int32(9754750),W)
f0= *_i32(a,uint32(d)+8)
f1= *_i32(a,uint32(d))
f2=0
*_u8(a,uint32(f0+f1+W))=uint8(f2)
f3= *_i32(a,uint32(d))
*_i32(a,uint32(d))=f3+W
*(*int32)(unsafe.Add(a,_consts[80]))=1
aR:e=b+1032
Y=3
a5= *_i32(a,uint32(e)+4)
if a5==0{goto o
}
a6= *_i32(a,uint32(e))
if a6==0{goto o
}
if uint32(a5-1)<uint32(Y+a6){goto o
}
f4= *_i32(a,uint32(e)+8)
a7=f4
a8=a6
Q:base.MemoryCopy(m,a7+a8,int32(9358548),Y)
f7= *_i32(a,uint32(e)+8)
f8= *_i32(a,uint32(e))
f9=0
*_u8(a,uint32(f7+f8+Y))=uint8(f9)
ga= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ga+Y
db=b
goto as
aM:aW=cT
goto aN
aO:base.MemoryCopy(m,b|5,cU+20,aW)
goto aP
aQ:c=b+1032
U=7
aX= *_i32(a,uint32(c)+4)
if aX==0{goto p
}
aY= *_i32(a,uint32(c))
if aY==0{goto p
}
if uint32(aX-1)<uint32(U+aY){goto p
}
fQ= *_i32(a,uint32(c)+8)
aZ=fQ
a0=aY
R:base.MemoryCopy(m,aZ+a0,int32(9825605),U)
fT= *_i32(a,uint32(c)+8)
fU= *_i32(a,uint32(c))
fV=0
*_u8(a,uint32(fT+fU+U))=uint8(fV)
fW= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fW+U
goto aR
p:fR= *_i32(a,uint32(c)+8)
cW=1031
V=Fn38025(m,fR,aX+cW)
a=m.M
*_i32(a,uint32(c)+8)=V
fS= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=fS+cW
cX= *_i32(a,uint32(c))
if cX!=0{aZ=V
a0=cX
goto R
}
cY=0
*_u8(a,uint32(V))=uint8(cY)
aZ=V
a0=cY
goto R
n:fY= *_i32(a,uint32(d)+8)
cZ=1044
X=Fn38025(m,fY,a1+cZ)
a=m.M
*_i32(a,uint32(d)+8)=X
fZ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=fZ+cZ
c0= *_i32(a,uint32(d))
if c0!=0{a3=X
a4=c0
goto P
}
c1=0
*_u8(a,uint32(X))=uint8(c1)
a3=X
a4=c1
goto P
o:f5= *_i32(a,uint32(e)+8)
c2=1027
Z=Fn38025(m,f5,a5+c2)
a=m.M
*_i32(a,uint32(e)+8)=Z
f6= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=f6+c2
c3= *_i32(a,uint32(e))
if c3!=0{a7=Z
a8=c3
goto Q
}
c4=0
*_u8(a,uint32(Z))=uint8(c4)
a7=Z
a8=c4
goto Q
d:gc= *_i32(a,uint32(f)+8)
c5=1027
ab=Fn38025(m,gc,a9+c5)
a=m.M
*_i32(a,uint32(f)+8)=ab
gd= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=gd+c5
c6= *_i32(a,uint32(f))
if c6!=0{bb=ab
bc=c6
goto E
}
c7=0
*_u8(a,uint32(ab))=uint8(c7)
bb=ab
bc=c7
goto E
e:gl= *_i32(a,uint32(g)+8)
c8=1028
ad=Fn38025(m,gl,bd+c8)
a=m.M
*_i32(a,uint32(g)+8)=ad
gm= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=gm+c8
c9= *_i32(a,uint32(g))
if c9!=0{bf=ad
bg=c9
goto F
}
da=0
*_u8(a,uint32(ad))=uint8(da)
bf=ad
bg=da
goto F
f:gw= *_i32(a,uint32(h)+8)
dd=1025
ae=Fn38025(m,gw,bh+dd)
a=m.M
*_i32(a,uint32(h)+8)=ae
gx= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=gx+dd
de= *_i32(a,uint32(h))
if de!=0{bj=ae
bk=de
goto G
}
df=0
*_u8(a,uint32(ae))=uint8(df)
bj=ae
bk=df
goto G
at:gD= *_i32(a,uint32(l0)+120)
jH= *_i64(a,uint32(l0)+104)
bl=dh
di=gD
fd=jH
aS:dj= *_i32(a,uint32(bl))
gE= *_i32(a,uint32(dj)+32)
dk=di-gE
jI= *_i64(a,uint32(dj)+24)
fe=fd-jI
dl= *_i32(a,uint32(bl)+8)
if dl!=0{bl=dl
di=dk
fd=fe
goto aS
}
*_i32(a,uint32(l0)+120)=dk
*_i64(a,uint32(l0)+104)=fe
goto au
g:gI= *_i32(a,uint32(i)+8)
dq=1024
ag=Fn38025(m,gI,E+bn+dq)
a=m.M
*_i32(a,uint32(i)+8)=ag
gJ= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=gJ+E+dq
dr= *_i32(a,uint32(i))
if dr!=0{bp=dr
bq=ag
goto H
}
ds=0
*_u8(a,uint32(ag))=uint8(ds)
bp=ds
bq=ag
goto H
aw:base.MemoryCopy(m,bp+bq,bm,E)
goto ax
h:gQ= *_i32(a,uint32(j)+8)
du=1025
ah=Fn38025(m,gQ,br+du)
a=m.M
*_i32(a,uint32(j)+8)=ah
gR= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=gR+du
dv= *_i32(a,uint32(j))
if dv!=0{bt=ah
bu=dv
goto I
}
dw=0
*_u8(a,uint32(ah))=uint8(dw)
bt=ah
bu=dw
goto I
i:gZ= *_i32(a,uint32(k)+8)
dC=1024
aj=Fn38025(m,gZ,F+bw+dC)
a=m.M
*_i32(a,uint32(k)+8)=aj
g0= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=g0+F+dC
dD= *_i32(a,uint32(k))
if dD!=0{by=dD
bz=aj
goto J
}
dE=0
*_u8(a,uint32(aj))=uint8(dE)
by=dE
bz=aj
goto J
az:base.MemoryCopy(m,by+bz,bv,F)
goto aA
j:g7= *_i32(a,uint32(l)+8)
dG=1025
ak=Fn38025(m,g7,bA+dG)
a=m.M
*_i32(a,uint32(l)+8)=ak
g8= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=g8+dG
dH= *_i32(a,uint32(l))
if dH!=0{bC=ak
bD=dH
goto K
}
dI=0
*_u8(a,uint32(ak))=uint8(dI)
bC=ak
bD=dI
goto K
aB:dM=dK
goto aC
k:hg= *_i32(a,uint32(n)+8)
dR=1024
am=Fn38025(m,hg,G+bF+dR)
a=m.M
*_i32(a,uint32(n)+8)=am
hh= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=hh+G+dR
dS= *_i32(a,uint32(n))
if dS!=0{bH=dS
bI=am
goto L
}
dT=0
*_u8(a,uint32(am))=uint8(dT)
bH=dT
bI=am
goto L
aE:base.MemoryCopy(m,bH+bI,bE,G)
goto aF
l:ho= *_i32(a,uint32(o)+8)
dV=1025
an=Fn38025(m,ho,bJ+dV)
a=m.M
*_i32(a,uint32(o)+8)=an
hp= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=hp+dV
dW= *_i32(a,uint32(o))
if dW!=0{bL=an
bM=dW
goto M
}
dX=0
*_u8(a,uint32(an))=uint8(dX)
bL=an
bM=dX
goto M
aG:bN=dZ
aT:L= *_i32(a,uint32(bN))
hv= *_i32(a,uint32(L)+4)
if hv==0{goto aU
}
s=b+1032
au=4
b1= *_i32(a,uint32(s)+4)
if b1==0{goto q
}
b2= *_i32(a,uint32(s))
if b2==0{goto q
}
if uint32(b1-1)<uint32(au+b2){goto q
}
hT= *_i32(a,uint32(s)+8)
b3=hT
b4=b2
S:base.MemoryCopy(m,b3+b4,int32(9358585),au)
hW= *_i32(a,uint32(s)+8)
hX= *_i32(a,uint32(s))
hY=0
*_u8(a,uint32(hW+hX+au))=uint8(hY)
hZ= *_i32(a,uint32(s))
*_i32(a,uint32(s))=hZ+au
h0= *_i32(a,uint32(L)+8)
Fn10180(m,b+1032,h0+20)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
t=b+1032
aw=5
b5= *_i32(a,uint32(t)+4)
if b5==0{goto r
}
b6= *_i32(a,uint32(t))
if b6==0{goto r
}
if uint32(b5-1)<uint32(aw+b6){goto r
}
h2= *_i32(a,uint32(t)+8)
b7=h2
b8=b6
T:base.MemoryCopy(m,b7+b8,int32(9358541),aw)
h5= *_i32(a,uint32(t)+8)
h6= *_i32(a,uint32(t))
h7=0
*_u8(a,uint32(h5+h6+aw))=uint8(h7)
h8= *_i32(a,uint32(t))
*_i32(a,uint32(t))=h8+aw
h9= *_i32(a,uint32(L)+12)
ei=h9+20
aV:Fn10181(m,b+1032,ei)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
u=b+1032
ib=10
b9= *_i32(a,uint32(u)+4)
if b9==0{goto s
}
ca= *_i32(a,uint32(u))
if ca==0{goto s
}
ej=1
if uint32(b9-ej)<uint32(ca+ej){goto s
}
ic= *_i32(a,uint32(u)+8)
cb=ic
cc=ca
U: *_u8(a,uint32(cb+cc))=uint8(ib)
ig= *_i32(a,uint32(u)+8)
ih= *_i32(a,uint32(u))
en=1
ii=0
*_u8(a,uint32(ig+ih+en))=uint8(ii)
ij= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ij+en
v=b+1032
az=12
cd= *_i32(a,uint32(v)+4)
if cd==0{goto t
}
ce= *_i32(a,uint32(v))
if ce==0{goto t
}
if uint32(cd-1)<uint32(az+ce){goto t
}
ik= *_i32(a,uint32(v)+8)
cf=ik
cg=ce
V:base.MemoryCopy(m,cf+cg,int32(9793827),az)
in= *_i32(a,uint32(v)+8)
io= *_i32(a,uint32(v))
ip=0
*_u8(a,uint32(in+io+az))=uint8(ip)
iq= *_i32(a,uint32(v))
*_i32(a,uint32(v))=iq+az
w=b+1032
jM=int64(*_i32(a,uint32(L)+16))
er=0
ir=m.G0
aB=ir-32
m.G0=aB
*_u8(a,uint32(aB)+20)=uint8(er)
aP=jM
es=er
et=aB+20
aW:eu=1
ch=et-eu
fl=10
fm=base.I64_div_u_s(aP,fl)
is=base.I32_wrap_i64(aP-fm*fl)|48
*_u8(a,uint32(ch))=uint8(is)
H=es+eu
if 9<uint64(aP){aP=fm
es=H
et=ch
goto aW
}
ci= *_i32(a,uint32(w)+4)
if ci==0{goto u
}
cj= *_i32(a,uint32(w))
if cj==0{goto u
}
if uint32(ci-1)<uint32(H+cj){goto u
}
it= *_i32(a,uint32(w)+8)
ck=cj
cl=it
W:if H!=0{goto aX
}
aY:iw= *_i32(a,uint32(w)+8)
ix= *_i32(a,uint32(w))
iy=0
*_u8(a,uint32(iw+ix+H))=uint8(iy)
iz= *_i32(a,uint32(w))
*_i32(a,uint32(w))=iz+H
m.G0=aB+32
x=b+1032
iA=32
cm= *_i32(a,uint32(x)+4)
if cm==0{goto v
}
cn= *_i32(a,uint32(x))
if cn==0{goto v
}
ey=1
if uint32(cm-ey)<uint32(cn+ey){goto v
}
iB= *_i32(a,uint32(x)+8)
co=iB
cp=cn
X: *_u8(a,uint32(co+cp))=uint8(iA)
iE= *_i32(a,uint32(x)+8)
iF= *_i32(a,uint32(x))
eC=1
iG=0
*_u8(a,uint32(iE+iF+eC))=uint8(iG)
iH= *_i32(a,uint32(x))
*_i32(a,uint32(x))=iH+eC
y=b+1032
jN= *_i64(a,uint32(L)+24)
jO=base.I64_div_u_s(jN+5,int64(10))
eD=0
iI=m.G0
aE=iI-32
m.G0=aE
*_u8(a,uint32(aE)+20)=uint8(eD)
aQ=jO
eE=eD
eF=aE+20
aZ:eG=1
cq=eF-eG
fn=10
fo=base.I64_div_u_s(aQ,fn)
iJ=base.I32_wrap_i64(aQ-fo*fn)|48
*_u8(a,uint32(cq))=uint8(iJ)
I=eE+eG
if 9<uint64(aQ){aQ=fo
eE=I
eF=cq
goto aZ
}
cr= *_i32(a,uint32(y)+4)
if cr==0{goto w
}
cs= *_i32(a,uint32(y))
if cs==0{goto w
}
if uint32(cr-1)<uint32(I+cs){goto w
}
iK= *_i32(a,uint32(y)+8)
ct=cs
cu=iK
Y:if I!=0{goto a0
}
a1:iN= *_i32(a,uint32(y)+8)
iO= *_i32(a,uint32(y))
iP=0
*_u8(a,uint32(iN+iO+I))=uint8(iP)
iQ= *_i32(a,uint32(y))
*_i32(a,uint32(y))=iQ+I
m.G0=aE+32
z=b+1032
iR=32
cv= *_i32(a,uint32(z)+4)
if cv==0{goto x
}
cw= *_i32(a,uint32(z))
if cw==0{goto x
}
eK=1
if uint32(cv-eK)<uint32(cw+eK){goto x
}
iS= *_i32(a,uint32(z)+8)
cx=iS
cy=cw
Z: *_u8(a,uint32(cx+cy))=uint8(iR)
iV= *_i32(a,uint32(z)+8)
iW= *_i32(a,uint32(z))
eO=1
iX=0
*_u8(a,uint32(iV+iW+eO))=uint8(iX)
iY= *_i32(a,uint32(z))
*_i32(a,uint32(z))=iY+eO
A=b+1032
eP= *_i32(a,uint32(L)+32)
eQ=0
if eQ<eP{goto a2
}
eR=eQ
a3:eS=0
iZ=m.G0
aH=iZ-32
m.G0=aH
*_u8(a,uint32(aH)+20)=uint8(eS)
aR=base.I64_extend_i32_u(eR)
eT=eS
eU=aH+20
a4:eV=1
cz=eU-eV
fp=10
fq=base.I64_div_u_s(aR,fp)
i0=base.I32_wrap_i64(aR-fq*fp)|48
*_u8(a,uint32(cz))=uint8(i0)
J=eT+eV
if 9<uint64(aR){aR=fq
eT=J
eU=cz
goto a4
}
cA= *_i32(a,uint32(A)+4)
if cA==0{goto y
}
cB= *_i32(a,uint32(A))
if cB==0{goto y
}
if uint32(cA-1)<uint32(J+cB){goto y
}
i1= *_i32(a,uint32(A)+8)
cC=cB
cD=i1
aa:if J!=0{goto a5
}
a6:i4= *_i32(a,uint32(A)+8)
i5= *_i32(a,uint32(A))
i6=0
*_u8(a,uint32(i4+i5+J))=uint8(i6)
i7= *_i32(a,uint32(A))
*_i32(a,uint32(A))=i7+J
m.G0=aH+32
B=b+1032
i8=10
cE= *_i32(a,uint32(B)+4)
if cE==0{goto z
}
cF= *_i32(a,uint32(B))
if cF==0{goto z
}
eZ=1
if uint32(cE-eZ)<uint32(cF+eZ){goto z
}
i9= *_i32(a,uint32(B)+8)
cG=i9
cH=cF
ab: *_u8(a,uint32(cG+cH))=uint8(i8)
jc= *_i32(a,uint32(B)+8)
jd= *_i32(a,uint32(B))
e3=1
je=0
*_u8(a,uint32(jc+jd+e3))=uint8(je)
jf= *_i32(a,uint32(B))
*_i32(a,uint32(B))=jf+e3
e4= *_i32(a,uint32(bN)+8)
if e4!=0{bN=e4
goto aT
}
goto aH
aU:d0=1018
d1= *_i32(a,uint32(L)+12)
d2= *_i32(a,uint32(d1)+16)
if uint32(d0)<uint32(d2){goto a7
}
bO=d2+1
a8:if bO!=0{goto a9
}
ba:hw=0
*_u8(a,uint32(b)+1023)=uint8(hw)
hx= *(*int32)(unsafe.Add(a,_consts[80]))
if hx!=0{goto bb
}
q=b+1032
aq=21
bT= *_i32(a,uint32(q)+4)
if bT==0{goto A
}
bU= *_i32(a,uint32(q))
if bU==0{goto A
}
if uint32(bT-1)<uint32(aq+bU){goto A
}
hF= *_i32(a,uint32(q)+8)
bV=hF
bW=bU
ac:base.MemoryCopy(m,bV+bW,int32(9754749),aq)
hI= *_i32(a,uint32(q)+8)
hJ= *_i32(a,uint32(q))
hK=0
*_u8(a,uint32(hI+hJ+aq))=uint8(hK)
hL= *_i32(a,uint32(q))
*_i32(a,uint32(q))=hL+aq
*(*int32)(unsafe.Add(a,_consts[80]))=1
bc:r=b+1032
as=4
bX= *_i32(a,uint32(r)+4)
if bX==0{goto B
}
bY= *_i32(a,uint32(r))
if bY==0{goto B
}
if uint32(bX-1)<uint32(as+bY){goto B
}
hM= *_i32(a,uint32(r)+8)
bZ=hM
b0=bY
ad:base.MemoryCopy(m,bZ+b0,int32(9358542),as)
hP= *_i32(a,uint32(r)+8)
hQ= *_i32(a,uint32(r))
hR=0
*_u8(a,uint32(hP+hQ+as))=uint8(hR)
hS= *_i32(a,uint32(r))
*_i32(a,uint32(r))=hS+as
ei=b
goto aV
a7:bO=d0
goto a8
a9:base.MemoryCopy(m,b|5,d1+20,bO)
goto ba
bb:p=b+1032
ao=8
bP= *_i32(a,uint32(p)+4)
if bP==0{goto C
}
bQ= *_i32(a,uint32(p))
if bQ==0{goto C
}
if uint32(bP-1)<uint32(ao+bQ){goto C
}
hy= *_i32(a,uint32(p)+8)
bR=hy
bS=bQ
ae:base.MemoryCopy(m,bR+bS,int32(9825604),ao)
hB= *_i32(a,uint32(p)+8)
hC= *_i32(a,uint32(p))
hD=0
*_u8(a,uint32(hB+hC+ao))=uint8(hD)
hE= *_i32(a,uint32(p))
*_i32(a,uint32(p))=hE+ao
goto bc
C:hz= *_i32(a,uint32(p)+8)
d3=1032
ap=Fn38025(m,hz,bP+d3)
a=m.M
*_i32(a,uint32(p)+8)=ap
hA= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=hA+d3
d4= *_i32(a,uint32(p))
if d4!=0{bR=ap
bS=d4
goto ae
}
d5=0
*_u8(a,uint32(ap))=uint8(d5)
bR=ap
bS=d5
goto ae
A:hG= *_i32(a,uint32(q)+8)
d6=1045
ar=Fn38025(m,hG,bT+d6)
a=m.M
*_i32(a,uint32(q)+8)=ar
hH= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=hH+d6
d7= *_i32(a,uint32(q))
if d7!=0{bV=ar
bW=d7
goto ac
}
d8=0
*_u8(a,uint32(ar))=uint8(d8)
bV=ar
bW=d8
goto ac
B:hN= *_i32(a,uint32(r)+8)
d9=1028
at=Fn38025(m,hN,bX+d9)
a=m.M
*_i32(a,uint32(r)+8)=at
hO= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=hO+d9
ea= *_i32(a,uint32(r))
if ea!=0{bZ=at
b0=ea
goto ad
}
eb=0
*_u8(a,uint32(at))=uint8(eb)
bZ=at
b0=eb
goto ad
q:hU= *_i32(a,uint32(s)+8)
ec=1028
av=Fn38025(m,hU,b1+ec)
a=m.M
*_i32(a,uint32(s)+8)=av
hV= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=hV+ec
ed= *_i32(a,uint32(s))
if ed!=0{b3=av
b4=ed
goto S
}
ee=0
*_u8(a,uint32(av))=uint8(ee)
b3=av
b4=ee
goto S
r:h3= *_i32(a,uint32(t)+8)
ef=1029
ax=Fn38025(m,h3,b5+ef)
a=m.M
*_i32(a,uint32(t)+8)=ax
h4= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=h4+ef
eg= *_i32(a,uint32(t))
if eg!=0{b7=ax
b8=eg
goto T
}
eh=0
*_u8(a,uint32(ax))=uint8(eh)
b7=ax
b8=eh
goto T
s:id= *_i32(a,uint32(u)+8)
ek=1025
ay=Fn38025(m,id,b9+ek)
a=m.M
*_i32(a,uint32(u)+8)=ay
ie= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=ie+ek
el= *_i32(a,uint32(u))
if el!=0{cb=ay
cc=el
goto U
}
em=0
*_u8(a,uint32(ay))=uint8(em)
cb=ay
cc=em
goto U
t:il= *_i32(a,uint32(v)+8)
eo=1036
aA=Fn38025(m,il,cd+eo)
a=m.M
*_i32(a,uint32(v)+8)=aA
im= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=im+eo
ep= *_i32(a,uint32(v))
if ep!=0{cf=aA
cg=ep
goto V
}
eq=0
*_u8(a,uint32(aA))=uint8(eq)
cf=aA
cg=eq
goto V
u:iu= *_i32(a,uint32(w)+8)
ev=1024
aC=Fn38025(m,iu,H+ci+ev)
a=m.M
*_i32(a,uint32(w)+8)=aC
iv= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=iv+H+ev
ew= *_i32(a,uint32(w))
if ew!=0{ck=ew
cl=aC
goto W
}
ex=0
*_u8(a,uint32(aC))=uint8(ex)
ck=ex
cl=aC
goto W
aX:base.MemoryCopy(m,ck+cl,ch,H)
goto aY
v:iC= *_i32(a,uint32(x)+8)
ez=1025
aD=Fn38025(m,iC,cm+ez)
a=m.M
*_i32(a,uint32(x)+8)=aD
iD= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=iD+ez
eA= *_i32(a,uint32(x))
if eA!=0{co=aD
cp=eA
goto X
}
eB=0
*_u8(a,uint32(aD))=uint8(eB)
co=aD
cp=eB
goto X
w:iL= *_i32(a,uint32(y)+8)
eH=1024
aF=Fn38025(m,iL,I+cr+eH)
a=m.M
*_i32(a,uint32(y)+8)=aF
iM= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=iM+I+eH
eI= *_i32(a,uint32(y))
if eI!=0{ct=eI
cu=aF
goto Y
}
eJ=0
*_u8(a,uint32(aF))=uint8(eJ)
ct=eJ
cu=aF
goto Y
a0:base.MemoryCopy(m,ct+cu,cq,I)
goto a1
x:iT= *_i32(a,uint32(z)+8)
eL=1025
aG=Fn38025(m,iT,cv+eL)
a=m.M
*_i32(a,uint32(z)+8)=aG
iU= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=iU+eL
eM= *_i32(a,uint32(z))
if eM!=0{cx=aG
cy=eM
goto Z
}
eN=0
*_u8(a,uint32(aG))=uint8(eN)
cx=aG
cy=eN
goto Z
a2:eR=eP
goto a3
y:i2= *_i32(a,uint32(A)+8)
eW=1024
aI=Fn38025(m,i2,J+cA+eW)
a=m.M
*_i32(a,uint32(A)+8)=aI
i3= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=i3+J+eW
eX= *_i32(a,uint32(A))
if eX!=0{cC=eX
cD=aI
goto aa
}
eY=0
*_u8(a,uint32(aI))=uint8(eY)
cC=eY
cD=aI
goto aa
a5:base.MemoryCopy(m,cC+cD,cz,J)
goto a6
z:ja= *_i32(a,uint32(B)+8)
e0=1025
aJ=Fn38025(m,ja,cE+e0)
a=m.M
*_i32(a,uint32(B)+8)=aJ
jb= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=jb+e0
e1= *_i32(a,uint32(B))
if e1!=0{cG=aJ
cH=e1
goto ab
}
e2=0
*_u8(a,uint32(aJ))=uint8(e2)
cG=aJ
cH=e2
goto ab
m:ji= *_i32(a,uint32(C)+8)
e6=1025
aK=Fn38025(m,ji,cI+e6)
a=m.M
*_i32(a,uint32(C)+8)=aK
jj= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=jj+e6
e7= *_i32(a,uint32(C))
if e7!=0{cK=aK
cL=e7
goto N
}
e8=0
*_u8(a,uint32(aK))=uint8(e8)
cK=aK
cL=e8
goto N
aJ:O= *(*int32)(unsafe.Add(a,_consts[81]))
if O==0{goto b
}
jt= *_i32(a,uint32(O)+16)
if jt!=31153{goto b
}
ju= *_i32(a,uint32(O)+104)
if ju!=0{goto bd
}
be:fb=0
Fn15027(m,O,fb,fb)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if cM==0{goto b
}
jx=Fn15034(m,O,fa,cM)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
b:goto O
aI:jq= *(*int32)(unsafe.Add(a,_consts[82]))
jr=Fn37951(m,fa,1,cM,jq)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
goto O
bd:jv= *_i32(a,uint32(O)+56)
if jv==0{goto b
}
goto be
aK:Fn38023(m,fc)
a=m.M
goto aL
}
func Fn10523(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var c,x,G,H,t,I,u,at,J,K,au,L,av,aw,ax,i int64
var y,ay,N,O,az,aA,P,aB,aC,aD,j,z,aE,b int64
var e,f,aF,Q,A,R,k,S,aG,T,aH,l,U,aI,V,aJ int32
var aK,aL,W,aM,X,B,aN,C,aO,Y,aP,aQ,aR,aS,n,Z int32
var aT,aa,aU,aV,ab,D,d,g,aW,aX,o,aY,aZ,h,a0,ac int32
var ad,ae,af,a1,a2,v,a3,ag,ah,E,a4,ai,a5,a6,p,aj int32
var a7,ak,a8,a9,ba,al,q,am,bb,an,bc,w,bd,be,bf,r int32
var ao,bg,ap,bh,bi,bj,bk,s,aq,bl,ar,bm,bn,as,F int32
c=0
e=m.G0
f=e+ -64
m.G0=f
switch l3{case 0:goto q
case 1:goto r
case 2:b=c
goto a
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8:goto x
case 9:goto y
case 10:goto z
case 11:goto A
case 12:goto B
case 13:goto C
case 14:goto D
case 15:goto E
default:}
as=28
F=l0+as
if F!=0{goto F
}
c:b= -1
a:m.G0=f- -64
return b
E:s= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(s)+4)
if aq&64!=0{goto d
}
bl= *_i32(a,uint32(s))
ar=bl-1
*_i32(a,uint32(s))=ar
if ar!=0{goto d
}
if aq&128!=0{goto G
}
Fn11415(m,s)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
d: *_i32(a,uint32(l0)+4)=0
bn= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l0))=bn
b=c
goto a
C:aE=int64(*_u32(a,uint32(l0)+20))
b=aE
goto a
B:aA=int64(*_u32(a,uint32(l0)+20))
bj= *_i32(a,uint32(l0)+16)
P=int64(*_u32(a,uint32(bj)+16))
if uint64(l2)<16{goto e
}
if l1==0{goto H
}
bk= *_i32(a,uint32(l1)+8)
switch bk{case 0:goto I
case 1:goto J
case 2:goto K
default:}
e:Fn37398(m,l0+28,18,0)
a=m.M
H:z= -1
L:if z<0{goto c
}
*_u32(a,uint32(l0)+20)=uint32(z)
b=c
goto a
z:r= *_i32(a,uint32(l0)+16)
ao= *_i32(a,uint32(r)+4)
if ao&64!=0{goto f
}
bg= *_i32(a,uint32(r))
ap=bg-1
*_i32(a,uint32(r))=ap
if ap!=0{goto f
}
if ao&128!=0{goto M
}
Fn11415(m,r)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
f:bi= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l0)+16)=bi
b=c
goto a
y:ai= *_i32(a,uint32(l0)+16)
a5= *_i32(a,uint32(ai)+16)
a6=0
*_u8(a,uint32(ai+a5)+20)=uint8(a6)
p= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(p)+4)
if aj&64!=0{goto g
}
a7= *_i32(a,uint32(p))
ak=a7-1
*_i32(a,uint32(p))=ak
if ak!=0{goto g
}
if aj&128!=0{goto N
}
Fn11415(m,p)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
g:a9= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0))=a9
ba= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l0)+16)=ba
al= *_i32(a,uint32(l0)+24)
if al==0{b=c
goto a
}
q= *_i32(a,uint32(al))
am= *_i32(a,uint32(q)+4)
if am&64!=0{goto h
}
bb= *_i32(a,uint32(q))
an=bb-1
*_i32(a,uint32(q))=an
if an!=0{goto h
}
if am&128!=0{goto O
}
Fn11415(m,q)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
h:w= *_i32(a,uint32(l0))
bd=int32(*_u8(a,uint32(w)+4))
if bd&64==0{goto P
}
Q:bf= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(bf))=w
b=c
goto a
A:ab= *_i32(a,uint32(l0)+20)
N=base.I64_extend_i32_u(ab)
if uint64(4294967295-l2)<uint64(N){goto R
}
O=l2+N
d= *_i32(a,uint32(l0)+16)
az=int64(*_u32(a,uint32(d)+16))
if uint64(O)<=uint64(az){goto S
}
g=base.I32_wrap_i64(O)
aW=int32(*_u8(a,uint32(d)+4))
if aW&64!=0{goto n
}
aX= *_i32(a,uint32(d))
if aX!=1{goto n
}
o=Fn11467(m,d,1,g,24)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+16)=g
aZ= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=aZ& -513
v=o
o: *_i32(a,uint32(l0)+16)=v
a3= *_i32(a,uint32(l0)+20)
ag=v
ah=a3
T:E=base.I32_wrap_i64(l2)
if E!=0{goto U
}
V:a4= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=a4+E
b=l2
goto a
x:n= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(n)+4)
if Z&64!=0{goto i
}
aT= *_i32(a,uint32(n))
aa=aT-1
*_i32(a,uint32(n))=aa
if aa!=0{goto i
}
if Z&128!=0{goto W
}
Fn11415(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
i:aV= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(l0)+16)=aV
b=c
goto a
w:ay=int64(*_u32(a,uint32(l0)+4))
b=ay
goto a
v:au=int64(*_u32(a,uint32(l0)+4))
aR= *_i32(a,uint32(l0))
L=int64(*_u32(a,uint32(aR)+16))
if uint64(l2)<16{goto j
}
if l1==0{goto X
}
aS= *_i32(a,uint32(l1)+8)
switch aS{case 0:goto Y
case 1:goto Z
case 2:goto aa
default:}
j:Fn37398(m,l0+28,18,0)
a=m.M
X:y= -1
ab:if y<0{goto c
}
*_u32(a,uint32(l0)+4)=uint32(y)
b=c
goto a
t:Y=l0+28
if 8<=uint64(l2){goto ac
}
K= -1
ad:b=K
goto a
s:if uint64(l2)<=63{goto ae
}
I= -1
*_i64(a,uint32(l1)+16)=I
*_i32(a,uint32(l1)+8)=0
u=0
*_i64(a,uint32(l1))=u
*_i64(a,uint32(l1)+48)=u
*_i64(a,uint32(l1)+40)=I
*_i64(a,uint32(l1)+24)=u
*_i64(a,uint32(l1)+32)=u
*_i32(a,uint32(l1)+52)=0
*_i64(a,uint32(l1))=220
at= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l1)+40)=at
aO= *_i32(a,uint32(l0))
J=int64(*_u32(a,uint32(aO)+16))
*_i64(a,uint32(l1)+32)=J
*_i64(a,uint32(l1)+24)=J
b=64
goto a
r:W= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(W)+16)
X= *_i32(a,uint32(l0)+4)
H=base.I64_extend_i32_u(aM-X)
if uint64(l2)<uint64(H){goto af
}
t=H
ag:if t==0{b=c
goto a
}
B=base.I32_wrap_i64(t)
if B!=0{goto ah
}
ai:aN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aN+B
b=t
goto a
q: *_i32(a,uint32(l0)+4)=0
b=c
goto a
u:k= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(k)+4)
if S&64!=0{goto k
}
aG= *_i32(a,uint32(k))
T=aG-1
*_i32(a,uint32(k))=T
if T!=0{goto k
}
if S&128!=0{goto aj
}
Fn11415(m,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
k:l= *_i32(a,uint32(l0))
U= *_i32(a,uint32(l)+4)
if U&64!=0{goto p
}
aI= *_i32(a,uint32(l))
V=aI-1
*_i32(a,uint32(l))=V
if V!=0{goto p
}
if U&128!=0{goto ak
}
Fn11415(m,l)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
p:Fn11415(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
b=c
goto a
D: *_i64(a,uint32(e+-8))= -4294967281
*_i64(a,uint32(e+-16))=55834574860
*_i64(a,uint32(e+-24))=42949672969
*_i64(a,uint32(e+-32))=47244640264
*_i64(a,uint32(e+-40))=30064771078
*_i64(a,uint32(e+-48))=17179869187
*_i64(a,uint32(f)+8)=8589934593
*_i64(a,uint32(f))=20
aF=m.G0
Q=aF-16
*_i32(a,uint32(Q)+12)=f
A=f
x=int64(1)<<(uint(base.I64_extend_i32_u(int32(5)))%64)
al:R=A+4
*_i32(a,uint32(Q)+12)=R
G=int64(*_i32(a,uint32(A)))
if 0<=G{A=R
x=x|int64(1)<<(uint(G)%64)
goto al
}
b=x
goto a
aj:Fn38023(m,k)
a=m.M
goto k
b:return 0
ak:Fn38023(m,l)
a=m.M
Fn11415(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
b=c
goto a
af:t=l2
goto ag
ah:base.MemoryCopy(m,l1,W+X+20,B)
goto ai
ae:C=l0+28
if C!=0{goto am
}
an:goto c
am: *_i32(a,uint32(C)+4)=0
*_i32(a,uint32(C))=18
goto an
ac:aP= *_i32(a,uint32(Y))
*_i32(a,uint32(l1))=aP
aQ= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(l1)+4)=aQ
K=8
goto ad
l:if i<0{goto j
}
if uint64(i)<=uint64(L){y=i
goto ab
}
goto j
Y:ax= *_i64(a,uint32(l1))
i=ax
goto l
aa:aw= *_i64(a,uint32(l1))
i=aw+L
goto l
Z:av= *_i64(a,uint32(l1))
i=av+au
goto l
W:Fn38023(m,n)
a=m.M
goto i
R:D=l0+28
if D!=0{goto ao
}
ap:goto c
ao: *_i32(a,uint32(D)+4)=0
*_i32(a,uint32(D))=14
goto ap
S:ag=d
ah=ab
goto T
n:h=Fn11462(m,(g+28)&-8)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
ac= *_i32(a,uint32(d)+16)
if uint32(ac)<uint32(g){goto aq
}
ad=g
ar:ae=ad+1
if ae!=0{goto as
}
at:a1=int32(*_u8(a,uint32(d)+4))
if a1&64!=0{v=h
goto o
}
a2= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a2-1
v=h
goto o
aq:ad=ac
goto ar
as:af=20
base.MemoryCopy(m,h+af,d+af,ae)
goto at
U:base.MemoryCopy(m,ag+ah+20,l1,E)
goto V
N:Fn38023(m,p)
a=m.M
goto g
O:Fn38023(m,q)
a=m.M
goto h
P:be= *_i32(a,uint32(w))
*_i32(a,uint32(w))=be+1
goto Q
M:Fn38023(m,r)
a=m.M
goto f
m:if j<0{goto e
}
if uint64(j)<=uint64(P){z=j
goto L
}
goto e
I:aD= *_i64(a,uint32(l1))
j=aD
goto m
K:aC= *_i64(a,uint32(l1))
j=aC+P
goto m
J:aB= *_i64(a,uint32(l1))
j=aB+aA
goto m
G:Fn38023(m,s)
a=m.M
goto d
F: *_i32(a,uint32(F)+4)=0
*_i32(a,uint32(F))=as
goto c
}
func Fn11225(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var z,aC,aD,aE,b,A,aF,aG,aH,aI,aJ,aK,B,C,c,aL int32
var D,aM,E,aN,aO,aP,F,aQ,G,aR,aS,t,n,H,I,o int32
var u,p,J,K,aT,aU,aV,L,N,aW,aX,e,O,P,aY,aZ int32
var a0,a1,Q,a2,v,w,f,R,a3,a4,a5,a6,S,a7,a8,T int32
var a9,q,U,g,V,W,ba,bb,bc,bd,X,Y,h,Z,aa,be int32
var bf,bg,bh,ab,ac,bi,bj,bk,x,ad,bl,ae,k,r,bm,bn int32
var af,bo,bp,ag,i,ah,ai,bq,br,bs,bt,aj,ak,j,al,am int32
var bu,bv,bw,bx,an,ao,by,bz,bA,ap,bB,bC,bD,aq,bE,ar int32
var bF,bG,bH,as,bI,bJ,bK,d int32
var bL,at,bM,y,bN,au,av,aw,ax,l,ay,s,az,aA,aB int64
_,_,_=aH,aN,aR
z=0
aC=m.G0
aD=m.G4
if aC-aD<65536{goto o
}
aE=m.G0
b=aE-1088
m.G0=b
A=int32(*_u16(a,uint32(l0)+80))
if A&352==64{goto p
}
q:B=base.B2i32(l1==0)
C=0
c=B&base.B2i32(l2==C)
aL= *_i32(a,uint32(l0)+32)
if aL==C{o=z
goto f
}
D= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(D))
if aM!=0{goto r
}
F=D
s:aQ= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=aQ&2147483647
G= *_i32(a,uint32(F)+12)
if G!=0{goto t
}
u:t= *_i32(a,uint32(l0)+32)
if t==0{o=z
goto f
}
n=t
v:H= *_i32(a,uint32(n)+36)
if H==0{goto w
}
if base.B2i32(H==1)&(c^-1)!=0{goto x
}
I= *_i32(a,uint32(n)+24)
if I!=0{n=I
goto v
}
o=t
f:u= *_i32(a,uint32(l0)+8)
if u!=0{goto y
}
z:N= *_i32(a,uint32(l0)+100)
if N&2!=0{goto d
}
switch l2{case 0:goto A
case 1:goto B
default:}
d:if N&1!=0{goto g
}
bl= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(bl)+20)
if ae==0{goto g
}
switch l2{case 0:goto C
case 1:goto D
default:l=l1
k=l2
}
h:r=m.T0[ae].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,l,k,l0+120)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=int32(*_u8(a,uint32(l0)+100))
if r!=0{goto E
}
af=0
F:if af!=0{goto e
}
if r==0{goto G
}
H:ay=0
*_i64(a,uint32(l0)+144)=ay
*_i64(a,uint32(l0)+136)=ay
ag= *_i32(a,uint32(l0)+32)
if ag!=0{goto I
}
J:ak= *_i32(a,uint32(l0)+8)
if ak==0{d=r
goto c
}
j=ak
K:al= *_i32(a,uint32(j)+32)
am=0
if base.B2i32(al!=2)&base.B2i32(c&base.B2i32(al==1)==am)==am{goto L
}
M:an= *_i32(a,uint32(j)+24)
if an!=0{j=an
goto K
}
d=r
c:m.G0=b+1088
return d
o:base.Wasm_trap_unreachable()
for{}
p:aF=A|256
*_u16(a,uint32(l0)+80)=uint16(aF)
aG= *_i32(a,uint32(l0)+108)
aH=Fn37926(m,aG)
a=m.M
aI=m.ExcPending
if aI==0{aJ=int32(*_u16(a,uint32(l0)+80))
aK=aJ&65279
*_u16(a,uint32(l0)+80)=uint16(aK)
goto q
}
a:return 0
b:d= -1
goto c
i:bI= *_i32(a,uint32(n))
bJ= *_i32(a,uint32(bI)+12)
*_i32(a,uint32(b)+48)=bJ
Fn10898(m,0,2,as,b+48)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto b
r:E=0
aN=Fn11208(m,l0,E,E,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0))
F=aP
goto s
t:aR=m.T0[G].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto u
w:as=8954558
goto i
x:as=8717384
goto i
y:p=u
N:J= *_i32(a,uint32(p)+32)
if J!=0{goto O
}
K=8954558
P:aT= *_i32(a,uint32(p))
aU= *_i32(a,uint32(aT)+12)
*_i32(a,uint32(b)+32)=aU
Fn10898(m,0,2,K,b+32)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
Q:L= *_i32(a,uint32(p)+24)
if L!=0{p=L
goto N
}
goto z
O:if(c^-1)&base.B2i32(J==1)==0{goto Q
}
K=8717384
goto P
j:bF= *_i32(a,uint32(ar))
bG= *_i32(a,uint32(bF)+12)
*_i32(a,uint32(b)+16)=bG
Fn10898(m,0,2,9059381,b+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
A:y= *_i64(a,uint32(l0)+120)
if l1<=y{goto d
}
bN= *_i64(a,uint32(l0)+144)
au= *_i64(a,uint32(l0)+136)
if bN+y-au<l1{goto d
}
*_i64(a,uint32(l0)+120)=l1
*_i64(a,uint32(l0)+136)=l1-y+au
a7=int32(*_u16(a,uint32(l0)+80))
a8=a7&65015
*_u16(a,uint32(l0)+80)=uint16(a8)
T=0
a9=m.G0
q=a9-16
m.G0=q
U= *_i32(a,uint32(l0)+32)
if U!=0{goto R
}
S:Y= *_i32(a,uint32(l0)+8)
if Y==0{x=T
goto k
}
h=Y
T:Z= *_i32(a,uint32(h)+32)
aa=0
if base.B2i32(Z!=2)&base.B2i32(c&base.B2i32(Z==1)==aa)==aa{goto U
}
V:ab= *_i32(a,uint32(h)+24)
if ab!=0{h=ab
goto T
}
x=T
k:m.G0=q+16
if x!=0{goto W
}
ad=0
X:d=ad
goto c
B:if l1<=0{goto d
}
bL= *_i64(a,uint32(l0)+144)
at= *_i64(a,uint32(l0)+136)
if bL-at<l1{goto d
}
*_i64(a,uint32(l0)+136)=l1+at
bM= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=bM+l1
aW=int32(*_u16(a,uint32(l0)+80))
aX=aW&65015
*_u16(a,uint32(l0)+80)=uint16(aX)
if o!=0{goto Y
}
v=u
Z:w=0
if v==w{d=w
goto c
}
f=v
aa:R= *_i32(a,uint32(f)+32)
if base.B2i32(R!=2)&base.B2i32(c&base.B2i32(R==1)==0)!=0{goto l
}
a3= *_i32(a,uint32(f))
a4= *_i32(a,uint32(a3)+4)
a5=m.T0[a4].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,f,l1,1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!= -1{goto l
}
ar=f
goto j
Y:e=o
ab:O= *_i32(a,uint32(e)+36)
P=0
if base.B2i32(O!=2)&base.B2i32(c&base.B2i32(O==1)==P)==P{goto ac
}
ad:Q= *_i32(a,uint32(e)+24)
if Q!=0{e=Q
goto ab
}
a2= *_i32(a,uint32(l0)+8)
v=a2
goto Z
ac:aY= *_i32(a,uint32(e))
aZ= *_i32(a,uint32(aY)+4)
a0=m.T0[aZ].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,e,l1,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{ar=e
goto j
}
goto ad
ae:d=w
goto c
l:S= *_i32(a,uint32(f)+24)
if S!=0{f=S
goto aa
}
goto ae
m:bi= *_i32(a,uint32(ac))
bj= *_i32(a,uint32(bi)+12)
*_i32(a,uint32(q))=bj
Fn10898(m,0,2,9059381,q)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
x= -1
goto k
R:g=U
af:V= *_i32(a,uint32(g)+36)
W=0
if base.B2i32(V!=2)&base.B2i32(c&base.B2i32(V==1)==W)==W{goto ag
}
ah:X= *_i32(a,uint32(g)+24)
if X!=0{g=X
goto af
}
goto S
ag:ba= *_i32(a,uint32(g))
bb= *_i32(a,uint32(ba)+4)
bc=m.T0[bb].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,g,l1,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc== -1{ac=g
goto m
}
goto ah
U:be= *_i32(a,uint32(h))
bf= *_i32(a,uint32(be)+4)
bg=m.T0[bf].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,h,l1,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg== -1{ac=h
goto m
}
goto V
W:ad= -1
goto X
e:aq=0
Fn11193(m,l0,aq,2,1,6,8854318,aq)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
g:if l1<0{goto e
}
if l2!=1{goto e
}
if B==0{goto ai
}
aj:bC=int32(*_u16(a,uint32(l0)+80))
bD=bC&65015
*_u16(a,uint32(l0)+80)=uint16(bD)
d=0
goto c
D:av=9223372036854775807
aw= *_i64(a,uint32(l0)+120)
if aw^av<l1{goto ak
}
ax=aw+l1
al:l=ax
k=0
goto h
C:if 0<=l1{l=l1
k=0
goto h
}
goto b
ak:ax=av
goto al
E:af=bn&1
goto F
G:bo=int32(*_u16(a,uint32(l0)+80))
bp=bo&65015
*_u16(a,uint32(l0)+80)=uint16(bp)
goto H
n:by= *_i32(a,uint32(ao))
bz= *_i32(a,uint32(by)+12)
*_i32(a,uint32(b))=bz
Fn10898(m,0,2,9059381,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
I:i=ag
am:ah= *_i32(a,uint32(i)+36)
ai=0
if base.B2i32(ah!=2)&base.B2i32(c&base.B2i32(ah==1)==ai)==ai{goto an
}
ao:aj= *_i32(a,uint32(i)+24)
if aj!=0{i=aj
goto am
}
goto J
an:bq= *_i32(a,uint32(i))
br= *_i32(a,uint32(bq)+4)
bs=m.T0[br].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,i,l,k)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs== -1{ao=i
goto n
}
goto ao
L:bu= *_i32(a,uint32(j))
bv= *_i32(a,uint32(bu)+4)
bw=m.T0[bv].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,j,l,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw== -1{ao=j
goto n
}
goto M
ai:s=l1
ap:az=1024
if uint64(az)<=uint64(s){goto aq
}
aA=s
ar:ap=Fn11211(m,l0,b- -64,base.I32_wrap_i64(aA))
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if ap<=0{goto b
}
aB=s-base.I64_extend_i32_u(ap)
if 0<aB{s=aB
goto ap
}
goto aj
aq:aA=az
goto ar
}
func Fn11369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,ah,ai,aj,b,A,ak,B,C,al,s,l,D,e,am,f int32
var g,an,ao,ap,aq,ar,as,at,au,av,E,aw,F,ax,G,t int32
var ay,az,aA,aB,aC,i,aD,aE,aF,u,aG,aH,H,I,v,J int32
var aI,K,L,aJ,aK,aL,aM,aN,j,aO,aP,aQ,w,aR,aS,N int32
var O,x,P,p,Q,aT,R,y,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,h,a3,a4,a5,a6,n,z,a7,a8,S,T,U,V,k,a9 int32
var W,ba,bb,bc,bd,be,bf,X,bg,Y,q,bh,Z,bi,bj,aa int32
var ab,c int32
var ac,ad,ae,o,r int64
var bk,bl,af,bm,bn,ag,bo float64
_,_=aW,aZ
d=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto m
}
aj=m.G0
b=aj-96
m.G0=b
A=l4+int32(uint32(l2)>>3)&536870904
ac= *_i64(a,uint32(A))
if base.I32_wrap_i64(int64(uint64(ac)>>(uint(base.I64_extend_i32_u(l2))%64)))&1!=0{goto d
}
ak= *_i32(a,uint32(l1)+40)
*_i64(a,uint32(A))=ac|int64(1)<<(uint(base.I64_extend_i32_u(l2&63))%64)
B=ak+l2<<5
C= *_i32(a,uint32(B)+12)
if 0<=C{goto n
}
o:V= *_i32(a,uint32(B)+20)
if V==0{goto d
}
k=V
p:a9= *_i32(a,uint32(l1)+44)
W= *_i32(a,uint32(k)+60)
ba=int32(*_u16(a,uint32(a9+W*40)))
if ba&974!=0{c=d
goto a
}
bb=Fn11369(m,l0,l1,W,l3,l4)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
if bb==0{c=d
goto a
}
bd= *_i32(a,uint32(k)+4)
if bd<0{goto q
}
bj= *_i32(a,uint32(k)+72)
aa=bj
r:ab= *_i32(a,uint32(aa))
if ab!=0{k=ab
goto p
}
d:c=1
a:m.G0=b+96
return c
m:base.Wasm_trap_unreachable()
for{}
n:al= *_i32(a,uint32(l1)+36)
s=C
l=al
s:D=s*36
e=l+D
am= *_i32(a,uint32(l0)+68)
f=am+s*28
g=int32(*_u8(a,uint32(f)+24))
if uint32(g)<=152{goto t
}
switch g-168{case 0,15:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto g
default:}
if g!=153{goto g
}
h:ap= *_i32(a,uint32(e))
if ap!=l2{goto e
}
aq= *_i32(a,uint32(e)+4)
if aq==l2{goto e
}
n=l
f:z=n+D
a7= *_i32(a,uint32(z))
if l2!=a7{goto u
}
T=24
v:U= *_i32(a,uint32(T+z))
if 0<=U{s=U
l=n
goto s
}
goto o
e:if 3<uint32((g-1)&255){c=d
goto a
}
au= *_i32(a,uint32(l1)+44)
av= *_i32(a,uint32(e)+20)
E= *_i32(a,uint32(au+av*40))
if E&1022==32{n=l
goto f
}
if E&974!=0{c=d
goto a
}
aw=int32(*_u8(a,uint32(l3)+8))
if aw==0{c=d
goto a
}
F=0
*_i32(a,uint32(b)+88)=F
*_i32(a,uint32(b)+40)=F
ax= *_i32(a,uint32(e))
if l2==ax{goto w
}
t=1
ay=int32(*_u8(a,uint32(f)+25))
if ay!=t{v=t
goto i
}
az=int32(*_u8(a,uint32(l0)+7))
if az&2!=0{goto x
}
aB= *_i32(a,uint32(l0)+124)
aC= *_i32(a,uint32(f)+4)
i=aB+aC<<4
y:aD=int32(*_u8(a,uint32(i)+8))
if aD&254!=4{v=t
goto i
}
aE= *_i32(a,uint32(i))
aF= *_i32(a,uint32(i)+4)
u= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+88)=u
*_i32(a,uint32(b)+84)=aF
*_i32(a,uint32(b)+80)=aE
aG= *_i32(a,uint32(i))
aH= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b)+36)=aH
*_i32(a,uint32(b)+32)=aG
H=u
I=u
z: *_i32(a,uint32(b)+40)=H
v=base.B2i32(I&255==0)
i:J=0
*_i32(a,uint32(b)+24)=J
*_i32(a,uint32(b)+72)=J
aI= *_i32(a,uint32(e)+4)
if l2==aI{goto A
}
L=0
aJ=int32(*_u8(a,uint32(f)+26))
if aJ!=1{x=L
goto j
}
aK=int32(*_u8(a,uint32(l0)+7))
if aK&2!=0{goto B
}
aM= *_i32(a,uint32(l0)+124)
aN= *_i32(a,uint32(f)+8)
j=aM+aN<<4
C:aO=int32(*_u8(a,uint32(j)+8))
if aO&254!=4{x=L
goto j
}
aP= *_i32(a,uint32(j))
aQ= *_i32(a,uint32(j)+4)
w= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+72)=w
*_i32(a,uint32(b)+68)=aQ
*_i32(a,uint32(b)+64)=aP
aR= *_i32(a,uint32(j))
aS= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+20)=aS
*_i32(a,uint32(b)+16)=aR
N=w
O=w
D: *_i32(a,uint32(b)+24)=O
x=N
j:if v!=0{goto E
}
p=int32(*_u8(a,uint32(f)+24))
Q=x&255
if Q==0{goto F
}
if p==26{goto G
}
R=p
H:y=R&255
if y==4{goto I
}
J:aV= *_i32(a,uint32(y<<2)+uint32(_consts[83]))
aW=m.T0[aV].(func(*base.Module,int32,int32,int32)int32)(m,b+48,b+80,b- -64)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
aY= *_i32(a,uint32(y<<2)+uint32(_consts[83]))
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,b,b+32,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
a1=int32(*_u8(a,uint32(b)+56))
if a1==5{goto K
}
bn=Fn13654(m,b+48)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
ag=bn
L:bo= *_f64(a,uint32(b))
if base.F64_eq(ag,bo)!=0{goto k
}
c=d
goto a
g:ar= *_i32(a,uint32(e)+8)
if ar!=l2{goto e
}
if g==72{c=d
goto a
}
if g==147{c=d
goto a
}
as= *_i32(a,uint32(e))
if as==l2{goto e
}
at= *_i32(a,uint32(e)+4)
if at!=l2{n=l
goto f
}
goto e
t:if g==22{goto h
}
if base.B2i32(g!=78)&base.B2i32(g!=126)!=0{goto g
}
an= *_i32(a,uint32(e)+4)
if an!=l2{c=d
goto a
}
ao= *_i32(a,uint32(e))
if ao!=l2{n=l
goto f
}
c=d
goto a
w:G= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+88)=G
ad= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+80)=ad
*_f64(a,uint32(b)+32)=base.F64_convert_i64_s(ad)
H=5
I=G
goto z
x:aA= *_i32(a,uint32(f)+4)
i=aA
goto y
A:K= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+72)=K
ae= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+64)=ae
*_f64(a,uint32(b)+16)=base.F64_convert_i64_s(ae)
N=K
O=5
goto D
B:aL= *_i32(a,uint32(f)+8)
j=aL
goto C
k:a3= *_i32(a,uint32(e)+20)
a4=Fn11369(m,l0,l1,a3,b+48,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if a4==0{c=d
goto a
}
a6= *_i32(a,uint32(l1)+36)
n=a6
goto f
b: *_i32(a,uint32(b)+56)=h
goto k
l: *_i64(a,uint32(b)+48)=0
h=4
goto b
E:o= *_i64(a,uint32(b)+64)
P=int32(*_u8(a,uint32(f)+24))
if base.B2i32(o==0)&base.B2i32(P==3)!=0{goto l
}
switch P-1{case 0:goto M
case 1:goto N
case 2:goto O
case 3:default:c=d
goto a
}
if o!=1{c=d
goto a
}
h=0
goto b
O:if o!=1{c=d
goto a
}
h=0
goto b
N:if o!=0{c=d
goto a
}
h=0
goto b
M:if o!=0{c=d
goto a
}
h=0
goto b
F:r= *_i64(a,uint32(b)+80)
if base.B2i32(r==0)&base.B2i32(p==3)!=0{goto l
}
switch p-1{case 0:goto P
case 1:goto Q
case 2:default:c=d
goto a
}
if r!=1{c=d
goto a
}
h=0
goto b
Q:if r!=0{c=d
goto a
}
h=0
goto b
P:if r!=0{c=d
goto a
}
h=0
goto b
G:aT= *_i32(a,uint32(f)+16)
R=aT
goto H
I:if Q==5{goto R
}
bl=Fn13654(m,b- -64)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
af=bl
S:if base.F64_eq(af,float64(0))!=0{c=d
goto a
}
goto J
R:bk= *_f64(a,uint32(b)+64)
af=bk
goto S
c:return 0
K:bm= *_f64(a,uint32(b)+48)
ag=bm
goto L
u:a8= *_i32(a,uint32(z)+4)
if a8==l2{goto T
}
S=32
U:T=S
goto v
T:S=28
goto U
q:be= *_i32(a,uint32(l1)+8)
bf= *_i32(a,uint32(k)+64)
X= *_i32(a,uint32(be+bf*56)+20)
if X==0{goto d
}
bg= *_i32(a,uint32(k)+80)
Y=X
q=0
V:bh= *_i32(a,uint32(bg+q))
if l2==bh{bi= *_i32(a,uint32(k)+72)
aa=bi+q
goto r
}
Z=Y-1
if Z!=0{Y=Z
q=q+4
goto V
}
goto d
goto d
}
func Fn12825(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,ar,as,l,at,o,A,B,au,b,p,C,av,e,D,E int32
var F,G,aw,H,I,ax,ay,az,J,c,aA,aB,K,aC,aD,q int32
var aE,L,aF,N,aG,aH,aI,aJ,O,aK,f,aL,aM,P,i,Q int32
var aN,R,aO,h,aP,S,aQ,aR,aS,aT,r,aU,aV,aW,aX,s int32
var aY,T,aZ,U,a0,a1,t,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var u,bb,V,bc,W,bd,be,bf,X,bg,g,bh,bi,Y,j,Z int32
var bj,aa,bk,v,k,ab,bl,bm,bn,ac,bo,bp,bq,br,n,bs int32
var bt,ad,bu,bv,bw,bx,w,by,ae,bz,af,bA,bB,bC,bD,bE int32
var bF,ag,ah,bG,bH,bI,bJ,bK,x,bL,ai,bM,aj,bN,bO,bP int32
var bQ,bR,bS,y,bT,ak,bU,al,bV,bW,bX,bY,bZ,b0,am,an int32
var b1,b2,b3,ao,ap,b4,z,b5,b6,d int32
var b7,b8,b9,ca int64
_,_,_,_=a5,bE,bZ,b2
aq=m.G0
ar=m.G4
if aq-ar<65536{goto n
}
as=m.G0
l=as-16
m.G0=l
*_i32(a,uint32(l0))=l1
at= *_i32(a,uint32(l1)+4)
o=l0+at
A=int32(*_u8(a,uint32(o)+8))
if A==12{goto o
}
b=o
p=A
p:if p&255==10{goto q
}
e=b
D=p
r:E=D&255
if E!=7{goto s
}
if b!=e{goto t
}
f=Fn11437(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i64(a,uint32(f))=111669149697
b7= *_i64(a,uint32(b))
aM= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+24)=0
*_i32(a,uint32(f)+16)=aM
*_i64(a,uint32(f)+8)=b7
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=f
P=f
i=f+8
Q=2
u: *_i32(a,uint32(P))=Q
b8= *_i64(a,uint32(b))
aN= *_i32(a,uint32(l1)+12)
R=l0+aN
aO= *_i32(a,uint32(b)+8)
*_i32(a,uint32(R)+8)=aO
*_i64(a,uint32(R))=b8
h= *_i32(a,uint32(i))
aP= *_i32(a,uint32(h))
if uint32(aP)<2{goto v
}
S=Fn13279(m,h)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=S
aR=int32(*_u8(a,uint32(h)+4))
if aR&64!=0{r=S
goto e
}
aS= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aS-1
aT= *_i32(a,uint32(i))
r=aT
e:aU=Fn13275(m,r,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aW)+12)=aU
aX= *_i32(a,uint32(l1)+4)
s=l0+aX
aY=int32(*_u8(a,uint32(s)+9))
if aY==0{goto f
}
T= *_i32(a,uint32(s))
aZ= *_i32(a,uint32(T))
U=aZ-1
*_i32(a,uint32(T))=U
if U!=0{goto f
}
a0= *_i32(a,uint32(s))
Fn13802(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f:d=l1+28
c:m.G0=l+16
return d
n:base.Wasm_trap_unreachable()
for{}
o:B= *_i32(a,uint32(o))
au=int32(*_u8(a,uint32(B)+8))
b=B
p=au
goto p
d:b5=Fn12112(m,l0,z)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=b5
goto c
w:b2=27830836
b3= *(*int32)(unsafe.Add(a,_consts[84]))
ao=b3-1
*(*int32)(unsafe.Add(a,_consts[84]))=ao
ap= *_i32(a,uint32(l1)+8)
if ao==0{goto x
}
y:b4=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if b4!=1{d=ap
goto c
}
z=ap
goto d
z:t= *_i32(a,uint32(e))
a2= *_i32(a,uint32(t)+16)
a3= *_i32(a,uint32(a2)+296)
if a3==0{goto A
}
bQ=Fn12562(m,e,1,l1,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l1)+4)
y=l0+bS
bT=int32(*_u8(a,uint32(y)+9))
if bT==0{goto g
}
ak= *_i32(a,uint32(y))
bU= *_i32(a,uint32(ak))
al=bU-1
*_i32(a,uint32(ak))=al
if al!=0{goto g
}
bV= *_i32(a,uint32(y))
Fn13802(m,bV)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
g:bX= *(*int32)(unsafe.Add(a,_consts[42]))
if bX!=0{goto B
}
if bQ!=0{goto C
}
d=l1+28
goto c
q:C= *_i32(a,uint32(b))
av=int32(*_u8(a,uint32(C)+16))
e=C+8
D=av
goto r
s:if E==8{goto z
}
F=int32(*_u8(a,uint32(e)+8))
if F==10{goto D
}
H=e
I=F
E:switch I&255-2{case 0:goto F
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
default:J=8793884
}
U:c=J
b: *_i32(a,uint32(l))=c
Fn13870(m,2,8753679,l)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1)+12)
K=0
*_i32(a,uint32(l0+aB)+8)=K
aC= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aC)+12)= -1
aD= *_i32(a,uint32(l1)+4)
q=l0+aD
aE=int32(*_u8(a,uint32(q)+9))
if aE==K{goto h
}
L= *_i32(a,uint32(q))
aF= *_i32(a,uint32(L))
N=aF-1
*_i32(a,uint32(L))=N
if N!=0{goto h
}
aG= *_i32(a,uint32(q))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h:aI= *(*int32)(unsafe.Add(a,_consts[42]))
if aI==0{goto w
}
aJ= *_i32(a,uint32(l0))
d=aJ
goto c
S:J=8787396
goto U
G:c=8879606
goto b
F:c=8905609
goto b
N:base.Wasm_trap_unreachable()
for{}
T:c=8524527
goto b
R:c=9023364
goto b
Q:c=9017202
goto b
K:c=8423666
goto b
P:c=8952703
goto b
O:c=8952984
goto b
M:c=8987399
goto b
J:c=8850815
goto b
I:c=8524692
goto b
H:c=8482294
goto b
L:ax= *_i32(a,uint32(H))
ay= *_i32(a,uint32(ax)+16)
az= *_i32(a,uint32(ay)+4)
c=az+20
goto b
D:G= *_i32(a,uint32(e))
aw=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aw
goto E
a:return 0
t:O= *_i32(a,uint32(b))
aK= *_i32(a,uint32(O))
P=O
i=e
Q=aK+1
goto u
v:r=h
goto e
A:a4= *_i32(a,uint32(t)+12)
if uint32(a4)<1073741824{goto i
}
a5=Fn13494(m,t)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[42]))
if a7==0{goto i
}
a8=int32(*_u8(a,uint32(l1)+27))
if a8&6!=0{goto V
}
W:ba= *_i32(a,uint32(l1)+4)
u=l0+ba
bb=int32(*_u8(a,uint32(u)+9))
if bb==0{goto j
}
V= *_i32(a,uint32(u))
bc= *_i32(a,uint32(V))
W=bc-1
*_i32(a,uint32(V))=W
if W!=0{goto j
}
bd= *_i32(a,uint32(u))
Fn13802(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j:bf= *_i32(a,uint32(l0))
d=bf
goto c
i:if b!=e{goto X
}
g=Fn11437(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i64(a,uint32(g))=111669149697
b9= *_i64(a,uint32(b))
bi= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+24)=0
*_i32(a,uint32(g)+16)=bi
*_i64(a,uint32(g)+8)=b9
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=g
Y=g
j=g+8
Z=2
Y: *_i32(a,uint32(Y))=Z
ca= *_i64(a,uint32(b))
bj= *_i32(a,uint32(l1)+12)
aa=l0+bj
bk= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aa)+8)=bk
*_i64(a,uint32(aa))=ca
v= *_i32(a,uint32(j))
k= *_i32(a,uint32(v)+24)
if k==0{n=v
goto k
}
ab= *_i32(a,uint32(k))
if uint32(ab)<2{n=v
goto k
}
bl=int32(*_u8(a,uint32(k)+4))
if bl&64!=0{goto Z
}
*_i32(a,uint32(k))=ab-1
bm= *_i32(a,uint32(j))
bn= *_i32(a,uint32(bm)+24)
ac=bn
aa:bo=Fn13279(m,ac)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(j))
*_i32(a,uint32(bq)+24)=bo
br= *_i32(a,uint32(j))
n=br
k:bs= *_i32(a,uint32(n)+20)
bt= *_i32(a,uint32(bs)+56)
ad=m.T0[bt].(func(*base.Module,int32)int32)(m,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(ad)+24)
if bv==0{goto ab
}
bH=Fn13275(m,ad,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bJ)+12)=bH
bK= *_i32(a,uint32(l1)+4)
x=l0+bK
bL=int32(*_u8(a,uint32(x)+9))
if bL==0{goto l
}
ai= *_i32(a,uint32(x))
bM= *_i32(a,uint32(ai))
aj=bM-1
*_i32(a,uint32(ai))=aj
if aj!=0{goto l
}
bN= *_i32(a,uint32(x))
Fn13802(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
l:bP= *_i32(a,uint32(l0))
d=bP+28
goto c
V:a9= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a9)+8)=0
goto W
X:X= *_i32(a,uint32(b))
bg= *_i32(a,uint32(X))
Y=X
j=e
Z=bg+1
goto Y
Z:ac=k
goto aa
ab:bw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bw)+12)= -1
bx= *_i32(a,uint32(l1)+4)
w=l0+bx
by=int32(*_u8(a,uint32(w)+9))
if by==0{goto m
}
ae= *_i32(a,uint32(w))
bz= *_i32(a,uint32(ae))
af=bz-1
*_i32(a,uint32(ae))=af
if af!=0{goto m
}
bA= *_i32(a,uint32(w))
Fn13802(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
m:bC= *(*int32)(unsafe.Add(a,_consts[42]))
if bC!=0{goto ac
}
bE=27830836
bF= *(*int32)(unsafe.Add(a,_consts[84]))
ag=bF-1
*(*int32)(unsafe.Add(a,_consts[84]))=ag
ah= *_i32(a,uint32(l1)+8)
if ag==0{goto ad
}
ae:bG=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if bG==1{z=ah
goto d
}
d=ah
goto c
ac:bD= *_i32(a,uint32(l0))
d=bD
goto c
ad: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto ae
B:bY= *_i32(a,uint32(l0))
d=bY
goto c
C:bZ=27830836
b0= *(*int32)(unsafe.Add(a,_consts[84]))
am=b0-1
*(*int32)(unsafe.Add(a,_consts[84]))=am
an= *_i32(a,uint32(l1)+8)
if am==0{goto af
}
ag:b1=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if b1==1{z=an
goto d
}
d=an
goto c
af: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto ag
x: *(*int32)(unsafe.Add(a,_consts[84]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn13569(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aO,aP,aQ,c,b,d,J,aR,aS,aT,aU,ag,K,aV,ah,L int32
var ai,y,z,aj,aW,aX,ak,N,al,O,A,aY,aZ,am,a0,n int32
var o,an,ao,P,Q,R,a1,ap,S,f,a2,B,aq,C,ar,T int32
var a3,a4,h,U,a5,a6,V,as,at,D,au,E,W,av,i,X int32
var aw,a7,a8,a9,ba,F,Y,j,e,g,p,G,bb,bc,bd,be int32
var Z,bf,bg,bh,s,t,bi,bj,bk,bl,u,bm,bn,ax,bo,aa int32
var bp,bq,br,bs,bt,ab,bu,v,bv,ay,bw,bx,by,bz,ac,bA int32
var az,aA,bB,aB,bC,aC,bD,bE,bF,aD,bG,aE,w,q,aF,bH int32
var aG,bI,aH,bJ,bK,r,bL,x,ad,bM,bN,bO,bP,bQ,H,bR int32
var bS,bT,bU,bV,bW,bX,bY,bZ,k,b0,b1,b2,b3,aI,aJ,b4 int32
var ae,b5,b6,b7,aK,b8,b9,ca,cb,cc,aL,cd,l,ce,cf,cg int32
var I,ch,aM,ci,cj int32
var aN,ck,cl,af,cm,cn,co int64
_=ck
aO=m.G0
aP=m.G4
if aO-aP<65536{goto C
}
aQ=m.G0
c=aQ-48
m.G0=c
b=l0
d:d= *_i32(a,uint32(b)+16)
J= *_i32(a,uint32(d)+248)
if l2==0{goto o
}
aR= *_i32(a,uint32(l2))
if d!=aR{goto o
}
aS= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(l2)+8)
j=aS
e=aT
p:if 16<=j{goto D
}
if j<0{goto E
}
aC=0
if j==aC{r=aC
goto c
}
q:bD= *_i32(a,uint32(b)+16)
bE= *_i32(a,uint32(bD)+4)
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=bE
Fn13876(m,0,9200053,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
b:m.G0=c+48
return
C:base.Wasm_trap_unreachable()
for{}
F: *_i32(a,uint32(I))=aM|4
Fn13569(m,l,l1,l2)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(I))
*_i32(a,uint32(I))=cj& -5
goto b
h:bM= *_i32(a,uint32(b)+12)
if bM&-1073741824!=1073741824{goto r
}
bN=int32(*_u8(a,uint32(b)+15))
if bN&64!=0{goto G
}
H=b
H:bR= *_i32(a,uint32(H)+16)
bS=int32(*_u8(a,uint32(bR)+19))
if bS&64==0{goto r
}
bT=Fn13551(m,H,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=int32(*_u8(a,uint32(bT)))
if bV&4!=0{b=H
goto d
}
r:bW= *_i32(a,uint32(b)+16)
bX= *_i32(a,uint32(bW)+248)
if bX==0{aL=x
goto s
}
if x==0{goto I
}
k=x
J:b0=int32(*_u8(a,uint32(k)))
if b0&4==0{goto K
}
if ad!=0{aL=k
goto s
}
cb= *_i32(a,uint32(b)+16)
Fn13557(m,cb,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
c:bL= *(*int32)(unsafe.Add(a,_consts[42]))
if bL!=0{goto b
}
x=0
ad=r
goto h
e:q= *_i32(a,uint32(b)+24)
if q==0{r=w
goto c
}
aF= *_i32(a,uint32(q))
if 2<=uint32(aF){goto L
}
aH=q
M:bJ=Fn13309(m,aH,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!= -1{goto b
}
x=0
ad=1
goto h
i:aE= -1
if l2==0{w=aE
goto e
}
*_i64(a,uint32(l2)+4)=4294967295
*_i32(a,uint32(l2))=d
w=aE
goto e
t:aD=0
if J!=0{r=aD
goto c
}
Fn13548(m,n,d,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
r=aD
goto c
u: *_i32(a,uint32(g)+12)=0
goto b
o:aU= *_i32(a,uint32(d)+128)
if aU!=0{goto N
}
O:aY=int32(*_u8(a,uint32(l1)+20))
if aY!=0{goto i
}
aZ= *_i32(a,uint32(l1)+16)
if aZ==0{goto i
}
am=0
if J!=0{r=am
goto c
}
Fn13545(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
r=am
goto c
P:n= *_i32(a,uint32(A))
o= *_i32(a,uint32(n)+4)
if o&14==0{goto j
}
an= *(*int32)(unsafe.Add(a,_consts[86]))
if an==0{goto Q
}
f=an
R:a2= *_i32(a,uint32(n)+20)
if a2==f{goto j
}
if o&8!=0{goto S
}
T:if o&4!=0{goto U
}
a6= *_i32(a,uint32(n)+32)
V= *_i32(a,uint32(a6)+20)
if f==0{goto V
}
as=1
if V==f{W=as
goto v
}
at=V
W:D= *_i32(a,uint32(at)+8)
if D!=0{goto X
}
Y:if D!=0{W=as
goto v
}
au=f
Z:E= *_i32(a,uint32(au)+8)
if V!=E{goto aa
}
ab:W=base.B2i32(E!=0)
v:av=W
ac:if av==0{goto t
}
j:i=n
X=o
w:if X&16!=0{goto ad
}
a9= *_i32(a,uint32(i)+36)
if a9!=0{goto ae
}
ba= *_i32(a,uint32(i)+28)
if ba&33554431!=0{goto af
}
F=0
ag:Y= *_i32(a,uint32(i))
if l2==0{j=Y
e=F
goto p
}
*_i32(a,uint32(l2)+8)=F
*_i32(a,uint32(l2)+4)=Y
*_i32(a,uint32(l2))=d
j=Y
e=F
goto p
N:ag=d+104
aN= *_i64(a,uint32(l1)+8)
if aN==0{goto ah
}
af=aN
ai:K= *_i32(a,uint32(ag)+16)
aV= *_i32(a,uint32(ag)+12)
ah= *_i32(a,uint32(K+(aV|base.I32_wrap_i64(af))<<2))
if ah== -1{goto aj
}
L=ah+K
ai= *_i32(a,uint32(L)+24)
if ai==l1{O=L
goto x
}
y=L
z=ai
ak:cm= *_i64(a,uint32(y)+16)
if cm!=af{goto k
}
if z==0{goto k
}
aj= *_i32(a,uint32(z)+16)
aW= *_i32(a,uint32(l1)+16)
if aj!=aW{goto k
}
aX=Fn37983(m,z+20,l1+20,aj)
a=m.M
if aX==0{O=y
goto x
}
k:ak= *_i32(a,uint32(y)+12)
if ak== -1{goto al
}
N=ak+K
al= *_i32(a,uint32(N)+24)
if al!=l1{y=N
z=al
goto ak
}
O=N
x:A=O
y:if A!=0{goto P
}
goto O
ah:ck=Fn13772(m,l1)
a=m.M
cl= *_i64(a,uint32(l1)+8)
af=cl
goto ai
aj:A=0
goto y
al:A=0
goto y
a:return
Q:ao= *(*int32)(unsafe.Add(a,_consts[55]))
if ao!=0{goto am
}
an:S=0
z:f=S
goto R
am:P=ao
ao:Q= *_i32(a,uint32(P)+12)
if Q!=0{goto ap
}
aq:ap= *_i32(a,uint32(P)+32)
if ap!=0{P=ap
goto ao
}
goto an
ap:R= *_i32(a,uint32(Q)+12)
a1=int32(*_u8(a,uint32(Q)))
if a1!=1{S=R
goto z
}
if R!=0{S=R
goto z
}
goto aq
S:B=0
if f==B{h=B
goto g
}
if f==d{h=B
goto g
}
aq=d
ar:C= *_i32(a,uint32(aq)+8)
if C!=0{goto as
}
at:if C==0{h=B
goto g
}
ar=Fn13325(m,f+104,l1)
a=m.M
if ar==0{goto A
}
T= *_i32(a,uint32(ar))
a3=int32(*_u8(a,uint32(T)+4))
if a3&4==0{goto A
}
a4= *_i32(a,uint32(T)+20)
if a4==f{h=T
goto g
}
A:h=0
g:if h!=0{goto au
}
av:if o&1!=0{goto j
}
goto T
as:if f!=C{aq=C
goto ar
}
goto at
au:U= *_i32(a,uint32(h)+4)
if o&16!=0{i=h
X=U
goto w
}
if U&16==0{i=h
X=U
goto w
}
goto av
U:a5= *_i32(a,uint32(n)+20)
if a5!=d{goto i
}
goto t
V:av=0
goto ac
X:if f!=D{at=D
goto W
}
goto Y
aa:if E!=0{au=E
goto Z
}
goto ab
ad:aw= -1
if J!=0{w=aw
goto e
}
a7= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+20)=l1
*_i32(a,uint32(c)+16)=a7
Fn13870(m,8,9113486,c+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
w=aw
goto e
ae:if l2==0{goto q
}
*_i32(a,uint32(l2)+8)=i
*_i32(a,uint32(l2)+4)=1
*_i32(a,uint32(l2))=d
goto q
af:F=i
goto ag
D:g=b+j
p=0
if e==p{v=p
goto f
}
G= *_i32(a,uint32(e)+4)
if G&7296==0{v=p
goto f
}
bb=int32(*_u8(a,uint32(g)+8))
if bb!=0{s=p
t=G
goto l
}
bc=int32(*_u8(a,uint32(g)+12))
if bc&1!=0{s=p
t=G
goto l
}
bd= *_i32(a,uint32(b)+16)
be= *_i32(a,uint32(bd)+248)
if be==0{s=p
t=G
goto l
}
Z=Fn13551(m,b,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=int32(*_u8(a,uint32(Z)))
if bg&4==0{v=Z
goto f
}
bh= *_i32(a,uint32(e)+4)
s=Z
t=bh
l:if t&128==0{goto m
}
bi=int32(*_u8(a,uint32(g)+8))
if bi==0{goto m
}
bj=int32(*_u8(a,uint32(g)+12))
if bj&2!=0{goto m
}
bk= *_i32(a,uint32(e)+20)
bl=m.G0
u=bl-16
m.G0=u
bm= *_i32(a,uint32(bk)+4)
*_i32(a,uint32(u)+4)=l1
*_i32(a,uint32(u))=bm
Fn13876(m,0,9199481,u)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
m.G0=u+16
goto b
f:bv=int32(*_u8(a,uint32(g)+8))
switch bv{case 0:goto aw
default:case 10:goto ax
}
n:cn= *_i64(a,uint32(g))
by= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+40)=by
*_i64(a,uint32(c)+32)=cn
*_i32(a,uint32(g)+8)=0
Fn13803(m,c+32)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ac= *_i32(a,uint32(b)+24)
if ac==0{goto b
}
bA= *_i32(a,uint32(ac)+8)
*_i32(a,uint32(ac)+8)=bA|32
goto b
m:if t&7168==0{v=s
goto f
}
ax= *(*int32)(unsafe.Add(a,_consts[86]))
if ax==0{goto ay
}
aa=ax
az:bp= *_i32(a,uint32(e)+20)
if aa==bp{goto aA
}
bq=int32(*_u8(a,uint32(e)+5))
if bq&8==0{goto aB
}
br= *_i32(a,uint32(e)+32)
bs= *_i32(a,uint32(br)+20)
bt=Fn13547(m,bs,aa)
a=m.M
ab=bt
B:if ab!=0{v=s
goto f
}
Fn12056(m,e,8506474)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
ay:bo=Fn12017(m)
a=m.M
aa=bo
goto az
aA:ab=1
goto B
aB:ab=0
goto B
aw:az=1
aA= *_i32(a,uint32(g)+12)
if aA&az==0{x=v
ad=az
goto h
}
if aA&4==0{goto u
}
bB= *_i32(a,uint32(b)+12)
if uint32(bB)<1073741824{goto u
}
aB=Fn13494(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if aB!=0{b=aB
goto d
}
goto b
ax:ay= *_i32(a,uint32(g))
bw= *_i32(a,uint32(ay)+24)
if bw==0{goto n
}
if e==0{goto n
}
Fn12097(m,ay+24,e)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto n
E:w=j
goto e
L:bH=int32(*_u8(a,uint32(q)+4))
if bH&64==0{goto aC
}
aD:aG=Fn13279(m,q)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b)+24)=aG
aH=aG
goto M
aC: *_i32(a,uint32(q))=aF-1
goto aD
G:co=int64(*_u32(a,uint32(b)+8))
bO=Fn13327(m,28089768,co)
a=m.M
bP= *_i32(a,uint32(bO))
bQ= *_i32(a,uint32(bP))
H=bQ
goto H
s:cd= *_i32(a,uint32(b)+12)
if uint32(cd)<1073741824{goto b
}
l=Fn13494(m,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if l==0{goto b
}
if aL==0{b=l
goto d
}
cf= *_i32(a,uint32(l)+16)
cg=int32(*_u8(a,uint32(cf)+19))
if cg&64==0{b=l
goto d
}
I=Fn13551(m,l,l1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aM= *_i32(a,uint32(I))
if aM&4!=0{b=l
goto d
}
goto F
I:bY=Fn13551(m,b,l1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
k=bY
goto J
K:b1= *_i32(a,uint32(b))
*_i32(a,uint32(b))=b1+1
b2= *_i32(a,uint32(k))
*_i32(a,uint32(k))=b2|4
*_i32(a,uint32(c)+32)=l1
b3= *_i32(a,uint32(l1)+4)
if b3&64!=0{goto aE
}
aI=262
aF: *_i32(a,uint32(c)+40)=aI
aJ= *_i32(a,uint32(b)+16)
b4= *_i32(a,uint32(aJ)+248)
ae=0
Fn12023(m,b4,b,aJ,ae,1,c+32,ae,ae)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(k))
*_i32(a,uint32(k))=b6& -5
b7= *_i32(a,uint32(b))
aK=b7-1
*_i32(a,uint32(b))=aK
if aK==0{goto aG
}
b9= *_i32(a,uint32(b)+4)
if b9&-1008!=0{goto b
}
Fn13207(m,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
aE:aI=6
goto aF
aG:Fn13596(m,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
goto b
}
func Fn13702(m*base.Module,l0 int32){a:=m.M
var Y,Z,aa,d,b,s,n,ab,ac,o,ad,ae,af,t,ag,u int32
var ah,ai,aj,v,ak,w,al,am,c,an,ao,ap,aq,ar,x,as int32
var y,at,au,av,z,A,g,aw,ax,i,ay,B,az,aA,j,aB int32
var C,aC,aD,aE,aF,p,l,f,aG,D,aH,E,F,G,q,H int32
var aI,I,h,aJ,k,r,aK,aL,J,aM,aN,aO,aP,aQ,K,L int32
var aR,aS,aT,aU,aV,aW,N,aX,O,P,aY,aZ,a0,a1,a2,Q int32
var R,a3,S,T,a4,a5,a6,U,e,a7 int32
var V,W,X,a8,a9 int64
var ba,bb float64
_=aH
Y=m.G0
Z=m.G4
if Y-Z<65536{goto l
}
aa=m.G0
d=aa-32
m.G0=d
b=l0
e:s=int32(*_u8(a,uint32(b)+8))
if s!=8{goto m
}
K= *_i32(a,uint32(b))
L= *_i32(a,uint32(K)+20)
aR= *_i32(a,uint32(L)+92)
if aR!=0{goto n
}
O=K
P=L
o:aY= *_i32(a,uint32(P)+72)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,O,d+8,19)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto f
}
Fn13803(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=a2
a9= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b))=a9
goto e
l:base.Wasm_trap_unreachable()
for{}
c:m.G0=d+32
return
p: *_i64(a,uint32(b))=W
goto c
q:base.Wasm_trap_unreachable()
for{}
r:Q=int32(*_u8(a,uint32(b)+8))
if Q==10{goto s
}
S=b
T=Q
t:switch T&255-2{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,13,15:goto C
case 10:goto D
case 11:goto E
case 12:goto F
case 14:goto G
case 16:goto H
case 17:goto I
default:U=8793884
}
J:e=U
b: *_i32(a,uint32(d))=e
Fn13878(m,8611466,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
f:goto r
m:switch s-2{case 0,1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5,7:goto f
case 6:goto q
case 8:goto O
default:}
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=1
goto c
O:aQ= *_i32(a,uint32(b))
b=aQ+8
goto e
K:a8= *_i64(a,uint32(b))
aN= *_i32(a,uint32(b)+8)
Fn13870(m,2,9239686,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn13803(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+8)=aN
*_i64(a,uint32(b))=a8
goto c
N:n= *_i32(a,uint32(b))
ab=int32(*_i8(a,uint32(n)+20))
if 57<ab{goto P
}
ac= *_i32(a,uint32(n)+16)
o=0
ad=Fn13637(m,n+20,ac,d+8,d+24,o,o,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
switch ad-4{case 0:goto Q
case 1:goto R
default:}
P:c= *_i32(a,uint32(b))
an=int32(*_u8(a,uint32(c)+4))
if an&64==0{goto S
}
T:ap= *_i32(a,uint32(c)+16)
Fn13870(m,8192,9084653,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *(*int32)(unsafe.Add(a,_consts[42]))
if ar!=0{goto U
}
Fn13803(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b))=c
av= *_i32(a,uint32(c)+4)
z=av&64
if z!=0{goto V
}
A=262
W: *_i32(a,uint32(b)+8)=A
g= *_i32(a,uint32(c)+16)
if g==0{goto X
}
if z!=0{goto Y
}
aA= *_i32(a,uint32(c))
if 2<=uint32(aA){goto Z
}
*_i64(a,uint32(c)+8)=0
aE= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aE& -513
g:aF= *_i32(a,uint32(b))
p=ap
aa:l=aF+19+p
f=int32(*_u8(a,uint32(l)))
if uint32((f-97)&255)<=25{goto ab
}
if uint32((f-65)&255)<=25{goto ac
}
if 9<uint32((f-48)&255){goto d
}
F=f&255
if F==57{goto ad
}
G=f+1
ae: *_u8(a,uint32(l))=uint8(G)
if F!=57{goto d
}
q=2
h:H=p-1
if H!=0{p=H
goto aa
}
aI= *_i32(a,uint32(b))
I= *_i32(a,uint32(aI)+16)
h=Fn11462(m,(I+29)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(h)+16)=I+1
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
k= *_i32(a,uint32(b))
r= *_i32(a,uint32(k)+16)
if r!=0{goto af
}
ag:aK=0
*_u8(a,uint32(h+r+21))=uint8(aK)
aL=int32(base.Ui32(int32(3228001))>>(uint(q<<3)%32))
*_u8(a,uint32(h)+20)=uint8(aL)
J= *_i32(a,uint32(k)+4)
if J&64!=0{goto i
}
if J&128!=0{goto ah
}
Fn11415(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i: *_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=h
d:goto c
M:ba= *_f64(a,uint32(b))
*_f64(a,uint32(b))=base.F64_add(ba,float64(1))
goto c
L:V= *_i64(a,uint32(b))
W=V+1
if V<=W{goto p
}
*_i32(a,uint32(b)+8)=5
*_i64(a,uint32(b))=4890909195324358656
goto c
ai: *_i64(a,uint32(b))=X+1
*_i32(a,uint32(b)+8)=4
goto c
R:aj=int32(*_u8(a,uint32(b)+9))
if aj==0{goto j
}
v= *_i32(a,uint32(b))
ak= *_i32(a,uint32(v))
w=ak-1
*_i32(a,uint32(v))=w
if w!=0{goto j
}
al= *_i32(a,uint32(b))
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j:bb= *_f64(a,uint32(d)+24)
*_f64(a,uint32(b))=base.F64_add(bb,float64(1))
*_i32(a,uint32(b)+8)=5
goto c
Q:af=int32(*_u8(a,uint32(b)+9))
if af==0{goto k
}
t= *_i32(a,uint32(b))
ag= *_i32(a,uint32(t))
u=ag-1
*_i32(a,uint32(t))=u
if u!=0{goto k
}
ah= *_i32(a,uint32(b))
Fn11415(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k:X= *_i64(a,uint32(d)+8)
if X!=9223372036854775807{goto ai
}
*_i64(a,uint32(b))=4890909195324358656
*_i32(a,uint32(b)+8)=5
goto c
a:return
S:ao= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ao+1
goto T
U:x= *_i32(a,uint32(c)+4)
if x&64!=0{goto d
}
as= *_i32(a,uint32(c))
y=as-1
*_i32(a,uint32(c))=y
if y!=0{goto d
}
if x&128!=0{goto aj
}
Fn11415(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
aj:Fn38023(m,c)
a=m.M
goto d
V:A=6
goto W
X:Fn13803(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *(*int32)(unsafe.Add(a,_consts[87]))
*_i32(a,uint32(b)+8)=6
*_i32(a,uint32(b))=ax
goto d
Y:i=Fn11462(m,(g+28)&-8)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(i)+16)=g
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if g!=0{goto ak
}
al: *_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=i
az=0
*_u8(a,uint32(g+B))=uint8(az)
goto g
ak:base.MemoryCopy(m,B,c+20,g)
goto al
Z:j=Fn11462(m,(g+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(j)+16)=g
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
C=j+20
if g!=0{goto am
}
an: *_i32(a,uint32(b))=j
aC=0
*_u8(a,uint32(g+C))=uint8(aC)
aD= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aD-1
goto g
am:base.MemoryCopy(m,C,c+20,g)
goto an
ab:aG=base.B2i32(f&255==122)
if f&255==122{goto ao
}
D=f+1
ap: *_u8(a,uint32(l))=uint8(D)
if aG==0{goto d
}
q=0
goto h
ao:D=97
goto ap
ac:aH=base.B2i32(f&255==90)
if f&255==90{goto aq
}
E=f+1
ar: *_u8(a,uint32(l))=uint8(E)
if f&255==90{q=1
goto h
}
goto d
aq:E=65
goto ar
ad:G=48
goto ae
af:base.MemoryCopy(m,h+21,k+20,r)
goto ag
ah:Fn38023(m,k)
a=m.M
goto i
n: *_i32(a,uint32(d)+16)=4
*_i64(a,uint32(d)+8)=1
aS= *_i32(a,uint32(b))
aT= *_i32(a,uint32(aS)+20)
aU= *_i32(a,uint32(aT)+92)
aV=m.T0[aU].(func(*base.Module,int32,int32,int32,int32)int32)(m,1,b,b,d+8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto c
}
N= *_i32(a,uint32(b))
aX= *_i32(a,uint32(N)+20)
O=N
P=aX
goto o
H:U=8787396
goto J
v:e=8879606
goto b
u:e=8905609
goto b
C:base.Wasm_trap_unreachable()
for{}
I:e=8524527
goto b
G:e=9023364
goto b
F:e=9017202
goto b
z:e=8423666
goto b
E:e=8952703
goto b
D:e=8952984
goto b
B:e=8987399
goto b
y:e=8850815
goto b
x:e=8524692
goto b
w:e=8482294
goto b
A:a4= *_i32(a,uint32(S))
a5= *_i32(a,uint32(a4)+16)
a6= *_i32(a,uint32(a5)+4)
e=a6+20
goto b
s:R= *_i32(a,uint32(b))
a3=int32(*_u8(a,uint32(R)+16))
S=R+8
T=a3
goto t
}
func Fn15246(m*base.Module,l0 int32,l1 int32){a:=m.M
var aU,c,i,aV,aW,aX,aY,aZ,a0,f,p,a1,a2,a3,V,a4 int32
var a5,a6,a7,j,C,a8,a9,k,ba,bb,bc,bd,be,bf,g,D int32
var W,d,E,F,X,Y,Z,aa,G,l,ab,ac,H,ad,ae,af int32
var bg,I,ag,ah,ai,aj,ak,bh,q,bi,bj,al,am,h,r,bk int32
var bl,bm,an,J,b,ao,bn,bo,bp,ap,s,t,K,u,aq,bq int32
var br,bs,bt,bu,bv,e,L,bw,bx,ar,by,bz,bA,bB,as,at int32
var N,bC,au,av,bD,bE,bF,bG,bH,bI,v,aw,ax,O,ay,az int32
var P,aA,aB,aC,w,bJ,aD,x,Q,aE,bK,aF,aG,y,aH,R int32
var aI,n,aJ,aK,o,aL,aM,bL,z,A,bM,aN,B,aO,aP,S int32
var aQ,aR,bN,bO,aS,T,aT,U,bP int32
_,_,_,_,_,_,_=aY,a6,bd,bn,bt,bA,bM
aU=m.G0
c=aU-32
m.G0=c
i= *_i32(a,uint32(l0)+36)
aV=int32(*_u8(a,uint32(i)+52))
if aV&64!=0{f=i
goto g
}
aW= *_i32(a,uint32(i)+20)
aX= *_i32(a,uint32(i)+16)
if 249<aW-aX{f=i
goto g
}
aY=Fn15280(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+36)
f=a0
g:p= *_i32(a,uint32(f)+16)
a1=int32(*_u8(a,uint32(p)))
if a1==60{goto o
}
p:Fn15278(m,l0,74,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h:m.G0=c+32
return
a:return
q:V=2
*_i32(a,uint32(f)+16)=p+V
a4= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=a4+V
a5=int32(*_u8(a,uint32(p)+2))
if a5==0{goto r
}
s:j= *_i32(a,uint32(l0)+184)
C= *_i32(a,uint32(l1))
if C==0{goto t
}
k= *_i32(a,uint32(l0)+36)
ba=int32(*_u8(a,uint32(k)+52))
if ba&64!=0{g=k
goto i
}
bb= *_i32(a,uint32(k)+20)
bc= *_i32(a,uint32(k)+16)
if 249<bb-bc{g=k
goto i
}
bd=Fn15280(m,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+36)
g=bf
i:D= *_i32(a,uint32(g)+16)
W=int32(*_u8(a,uint32(D)))
if W==0{goto b
}
d=D+1
E=C
F=W
u:X=int32(*_u8(a,uint32(E)))
if X==F&255{goto v
}
if F&255!=58{goto b
}
if X!=0{goto b
}
aa=int32(*_u8(a,uint32(d)))
if aa!=0{goto w
}
ae=d
af=j
x:bg=int32(*_u8(a,uint32(af)))
I=ae
ag=0
ah=bg
y:if ah&255!=0{goto b
}
ai=ag&255
aj=ai-9
if int32(1)<<(uint(aj)%32)&8388627!=0{goto z
}
ak=0
A:if ak!=0{goto j
}
if ai==62{goto j
}
b:Fn15270(m,c+16,l0,c+24)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
q= *_i32(a,uint32(c)+20)
if q!=0{goto B
}
h=0
c:r= *_i32(a,uint32(l0)+36)
bk=int32(*_u8(a,uint32(r)+52))
if bk&64!=0{goto k
}
bl= *_i32(a,uint32(r)+20)
bm= *_i32(a,uint32(r)+16)
if 249<bl-bm{goto k
}
an=0
C:J=an
b=r
ao=0
l:if J==0{goto D
}
ap= *_i32(a,uint32(b)+16)
s=ap
t=ao
K=ap
E:u=int32(*_u8(a,uint32(s)))
if u==32{goto d
}
if 2<=uint32((u-9)&255){goto F
}
if u!=10{goto d
}
aq=1
*_i32(a,uint32(b)+32)=aq
bq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=bq+aq
G:aS=t+1
if aS<t{goto H
}
T=aS
I:aT=1
U=s+aT
bP=int32(*_u8(a,uint32(U)))
if bP!=0{s=U
t=T
K=K+aT
goto E
}
*_i32(a,uint32(b)+16)=U
J=0
ao=T
goto l
o:a2=int32(*_u8(a,uint32(p)+1))
if a2==47{goto q
}
goto p
r:a6=Fn15280(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto s
t:a8=Fn15239(m,l0,j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
h=a8
goto c
B:bj= *_i32(a,uint32(c)+28)
if C==bj{goto J
}
al=q
K:if q==j{goto L
}
am=q
M:h=am
goto c
j: *_i32(a,uint32(g)+16)=I
bi= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=bi+(I-D)
h=1
goto c
v:Y=1
Z=int32(*_u8(a,uint32(d)))
if Z!=0{d=d+Y
E=E+Y
F=Z
goto u
}
goto b
N:I=d+l
ag=G
ah=ab
goto y
w:G=aa
l=0
O:ab=int32(*_u8(a,uint32(l+j)))
if ab!=G&255{goto N
}
ac=1
H=l+ac
ad=int32(*_u8(a,uint32(d+l+ac)))
if ad!=0{G=ad
l=H
goto O
}
ae=d+H
af=H+j
goto x
z:ak=base.B2i32(uint32(aj)<=23)
goto A
J:al=1
goto K
L:am=al
goto M
k:an=1
goto C
D:bn=Fn15280(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+36)
J=1
b=bp
goto l
d:bO= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=bO+1
goto G
P: *_i32(a,uint32(b)+16)=s
if t<5{e=b
goto e
}
br=int32(*_u8(a,uint32(b)+52))
if br&64!=0{e=b
goto e
}
bs= *_i32(a,uint32(b)+20)
if 249<bs-K{e=b
goto e
}
bt=Fn15280(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l0)+36)
e=bv
e:L= *_i32(a,uint32(e)+16)
bw=int32(*_u8(a,uint32(L)))
if bw!=62{goto Q
}
ar=1
*_i32(a,uint32(e)+16)=L+ar
by= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=by+ar
bz=int32(*_u8(a,uint32(L)+1))
if bz!=0{goto m
}
bA=Fn15280(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
m:if h!=1{goto R
}
S:au= *_i32(a,uint32(l0))
if au==0{goto f
}
av= *_i32(a,uint32(au)+120)
if av==0{goto f
}
bD= *_i32(a,uint32(l0)+212)
if bD!=0{goto f
}
bE= *_i32(a,uint32(l0)+4)
bF= *_i32(a,uint32(l0)+184)
bG= *_i32(a,uint32(l1))
bH= *_i32(a,uint32(l1)+4)
m.T0[av].(func(*base.Module,int32,int32,int32,int32))(m,bE,bF,bG,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f:v= *_i32(a,uint32(l0)+236)
if 0<v{goto T
}
U:P= *_i32(a,uint32(l1)+12)
if P==0{goto h
}
aA= *_i32(a,uint32(l0)+328)
aB=aA-P
if 0<P{goto V
}
W: *_i32(a,uint32(l0)+328)=aB
goto h
F:if u!=13{goto P
}
goto d
Q:Fn15278(m,l0,73,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto m
R:as= *_i32(a,uint32(l0)+184)
at= *_i32(a,uint32(l1)+8)
if h!=0{goto X
}
N=8952481
Y: *_i32(a,uint32(c)+8)=N
*_i32(a,uint32(c)+4)=at
*_i32(a,uint32(c))=as
Fn15275(m,l0,1,76,3,as,N,0,at,9738922,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto S
X:N=h
goto Y
T:aw=1
ax=v-aw
*_i32(a,uint32(l0)+236)=ax
O= *_i32(a,uint32(l0)+244)
ay=2
*_i32(a,uint32(O+ax<<(uint(ay)%32)))= -1
if v==aw{goto Z
}
az=O+v<<(uint(ay)%32)-8
aa: *_i32(a,uint32(l0)+232)=az
goto U
Z:az=O
goto aa
V:aC= *_i32(a,uint32(l0)+336)
w= *_i32(a,uint32(l0)+484)
bJ= *_i32(a,uint32(w))
aD=aA
ab:x=aD-1
Q=bJ+x*20
aE= *_i32(a,uint32(aC+x<<3))
if aE==0{goto ac
}
aF= *_i32(a,uint32(w)+12)
aG= *_i32(a,uint32(Q)+4)
y= *_i32(a,uint32(w)+4)
aH=aG&(y-1)
R=aF+aH<<3
aI= *_i32(a,uint32(R))
if aI==0{goto ad
}
n=R
aJ=aI
aK=aH
o=0
ae:aL= *_i32(a,uint32(n)+4)
if aL==2147483647{goto af
}
if aJ!=aG{z=o
goto n
}
bL= *_i32(a,uint32(aC+aL<<3))
if bL==aE{aR=n
goto ag
}
z=o
n:A=aK+1
bM=base.B2i32(A==y)
if A==y{goto ah
}
aN=A
ai:if A==y{goto aj
}
B=n+8
ak:aO= *_i32(a,uint32(B))
if aO!=0{n=B
aJ=aO
aK=aN
o=z
goto ae
}
aP=B
S=z
al:if S!=0{goto am
}
aQ=aP
an:aR=aQ
ag:bN= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(aR)+4)=bN
ao:if aB<x{aD=x
goto ab
}
goto W
ac:bK= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(w)+20)=bK
goto ao
ad:aP=R
S=0
goto al
af:if o!=0{goto ap
}
aM=n
aq:z=aM
goto n
ap:aM=o
goto aq
ah:aN=0
goto ai
aj:B=aF
goto ak
am:aQ=S
goto an
H:T=2147483647
goto I
}
func Fn15857(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cc,cd,ce,cf,cg,I,aR,J,K,aS,ch,aT,k,aU,L,aV int32
var N,O,aW,ci,aX,l,cj,aY,ck,P,aZ,Q,R,a0,cl,a1 int32
var n,a2,S,a3,T,U,a4,cm,a5,o,cn,a6,co,V,a7,W int32
var X,a8,cp,a9,p,cq,Y,ba,Z,aa,bb,cr,bc,q,cs,r int32
var ct,cu,bd,b,cv,cw,ab,be,ac,ad,bf,cx,bg,s,bh,ae int32
var bi,af,ag,bj,cy,bk,t,cz,bl,cA,ah,bm,ai,aj,bn,cB int32
var bo,u,bp,ak,bq,al,am,br,cC,bs,v,cD,bt,cE,an,bu int32
var ao,ap,bv,cF,bw,w,bx,aq,by,ar,as,bz,cG,bA,x,cH int32
var bB,cI,at,bC,au,av,bD,cJ,bE,y,cK,aw,bF,ax,ay,bG int32
var cL,bH,z,cM,A,cN,d,cO,bI,B,bJ,cP,bK,f,bL,bM int32
var az,bN,cQ,g,C,aA,aB,aC,bO,cR,bP,bQ,bR,aD,cS,aE int32
var aF,cT,aG,bS,bT,cU,cV,cW,e,cX,cY,bU,aH,aI,bV,cZ int32
var bW,D,c0,c1,c2,aJ,bX,aK,aL,bY,c3,bZ,E,c4,b0,c5 int32
var c6,c7,b1,c8,b2,c9,da,F,b3,aM,aN,b4,db,b5,G,dc int32
var dd,b6,de,df,dg,h,b7,aO,i,H,dh,aP,b8,di,dj,b9 int32
var dk,c,ca,aQ,cb,j,dl int32
cc=m.G0
cd=m.G4
if cc-cd<65536{goto H
}
ce=m.G0
m.G0=ce-32
cf= *_i32(a,uint32(l1)+36)
if cf==0{goto b
}
cg= *_i32(a,uint32(l1)+4)
if cg!=1{b=l2
goto d
}
I= *_i32(a,uint32(l1)+8)
aR=8939413
if I==aR{goto I
}
if I==0{goto J
}
J=I
K=aR
K:aS=int32(*_u8(a,uint32(J)))
ch=int32(*_u8(a,uint32(K)))
if aS!=ch{goto L
}
aT=1
if aS!=0{J=J+aT
K=K+aT
goto K
}
k=1
f:aU= *_i32(a,uint32(l1)+36)
if k!=0{goto M
}
aY=aU
N:if aY==0{goto b
}
ck= *_i32(a,uint32(l1)+4)
if ck!=1{b=l2
goto d
}
P= *_i32(a,uint32(l1)+8)
aZ=8939582
if P==aZ{goto O
}
if P==0{goto P
}
Q=P
R=aZ
Q:a0=int32(*_u8(a,uint32(Q)))
cl=int32(*_u8(a,uint32(R)))
if a0!=cl{goto R
}
a1=1
if a0!=0{Q=Q+a1
R=R+a1
goto Q
}
n=1
g:a2= *_i32(a,uint32(l1)+36)
if n!=0{goto S
}
a6=a2
T:if a6==0{goto b
}
co= *_i32(a,uint32(l1)+4)
if co!=1{b=l2
goto d
}
V= *_i32(a,uint32(l1)+8)
a7=8939880
if V==a7{goto U
}
if V==0{goto V
}
W=V
X=a7
W:a8=int32(*_u8(a,uint32(W)))
cp=int32(*_u8(a,uint32(X)))
if a8!=cp{goto X
}
a9=1
if a8!=0{W=W+a9
X=X+a9
goto W
}
p=1
h:if p==0{b=l2
goto d
}
cq= *_i32(a,uint32(l1)+36)
Y= *_i32(a,uint32(cq)+8)
ba=9433137
if Y==ba{goto Y
}
if Y==0{goto Z
}
Z=Y
aa=ba
aa:bb=int32(*_u8(a,uint32(Z)))
cr=int32(*_u8(a,uint32(aa)))
if bb!=cr{goto ab
}
bc=1
if bb!=0{Z=Z+bc
aa=aa+bc
goto aa
}
q=1
i:if q==0{b=l2
goto d
}
A:cs= *_i32(a,uint32(l2))
switch cs-4{case 0,5:b=l2
goto d
default:}
r=Fn15814(m,l0,l1)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if r==0{goto ac
}
*_i32(a,uint32(r)+28)=l2
cu= *_i32(a,uint32(l0)+32)
if cu&1!=0{goto ad
}
bd=4
ae: *_i32(a,uint32(r))=bd
b=r
d:cv= *_i32(a,uint32(l1)+36)
if cv==0{goto b
}
cw= *_i32(a,uint32(l1)+4)
if cw!=1{goto b
}
ab= *_i32(a,uint32(l1)+8)
be=8939413
if ab==be{goto af
}
if ab==0{goto ag
}
ac=ab
ad=be
ah:bf=int32(*_u8(a,uint32(ac)))
cx=int32(*_u8(a,uint32(ad)))
if bf!=cx{goto ai
}
bg=1
if bf!=0{ac=ac+bg
ad=ad+bg
goto ah
}
s=1
j:bh= *_i32(a,uint32(l1)+36)
if s!=0{goto aj
}
bl=bh
ak:if bl==0{goto b
}
cA= *_i32(a,uint32(l1)+4)
if cA!=1{goto b
}
ah= *_i32(a,uint32(l1)+8)
bm=8939582
if ah==bm{goto al
}
if ah==0{goto am
}
ai=ah
aj=bm
an:bn=int32(*_u8(a,uint32(ai)))
cB=int32(*_u8(a,uint32(aj)))
if bn!=cB{goto ao
}
bo=1
if bn!=0{ai=ai+bo
aj=aj+bo
goto an
}
u=1
k:bp= *_i32(a,uint32(l1)+36)
if u!=0{goto ap
}
bt=bp
aq:if bt==0{goto b
}
cE= *_i32(a,uint32(l1)+4)
if cE!=1{goto b
}
an= *_i32(a,uint32(l1)+8)
bu=8939880
if an==bu{goto ar
}
if an==0{goto as
}
ao=an
ap=bu
at:bv=int32(*_u8(a,uint32(ao)))
cF=int32(*_u8(a,uint32(ap)))
if bv!=cF{goto au
}
bw=1
if bv!=0{ao=ao+bw
ap=ap+bw
goto at
}
w=1
l:bx= *_i32(a,uint32(l1)+36)
if w!=0{goto av
}
bB=bx
aw:if bB==0{goto b
}
cI= *_i32(a,uint32(l1)+4)
if cI!=1{goto b
}
at= *_i32(a,uint32(l1)+8)
bC=8993268
if at==bC{goto ax
}
if at==0{goto ay
}
au=at
av=bC
az:bD=int32(*_u8(a,uint32(au)))
cJ=int32(*_u8(a,uint32(av)))
if bD!=cJ{goto aA
}
bE=1
if bD!=0{au=au+bE
av=av+bE
goto az
}
y=1
m:if y==0{goto b
}
cK= *_i32(a,uint32(l1)+36)
aw= *_i32(a,uint32(cK)+8)
bF=9433137
if aw==bF{goto aB
}
if aw==0{goto aC
}
ax=aw
ay=bF
aD:bG=int32(*_u8(a,uint32(ax)))
cL=int32(*_u8(a,uint32(ay)))
if bG!=cL{goto aE
}
bH=1
if bG!=0{ax=ax+bH
ay=ay+bH
goto aD
}
z=1
n:if z==0{goto b
}
cM= *_i32(a,uint32(l2))
if cM==17{h=l2
goto B
}
A=Fn15814(m,l0,l1)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if A!=0{goto aF
}
j=0
e:dl=m.G0
m.G0=dl+32
return j
H:base.Wasm_trap_unreachable()
for{}
c:if l2!=c{goto aG
}
aH:j=c
goto e
aI:b9=0
Fn15809(m,l0,l1,1007,9721439,b9,b9)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
c=h
goto c
b:di= *_i32(a,uint32(l1)+8)
Fn15809(m,l0,l1,1006,9734600,di,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
j=0
goto e
I:k=1
goto f
J:k=0
goto f
L:k=0
goto f
M:L= *_i32(a,uint32(aU)+8)
aV=9433137
if L==aV{goto aJ
}
if L==0{goto aK
}
N=L
O=aV
aL:aW=int32(*_u8(a,uint32(N)))
ci=int32(*_u8(a,uint32(O)))
if aW!=ci{goto aM
}
aX=1
if aW!=0{N=N+aX
O=O+aX
goto aL
}
l=1
o:if l!=0{goto A
}
cj= *_i32(a,uint32(l1)+36)
aY=cj
goto N
aJ:l=1
goto o
aK:l=0
goto o
aM:l=0
goto o
O:n=1
goto g
P:n=0
goto g
R:n=0
goto g
S:S= *_i32(a,uint32(a2)+8)
a3=9433137
if S==a3{goto aN
}
if S==0{goto aO
}
T=S
U=a3
aP:a4=int32(*_u8(a,uint32(T)))
cm=int32(*_u8(a,uint32(U)))
if a4!=cm{goto aQ
}
a5=1
if a4!=0{T=T+a5
U=U+a5
goto aP
}
o=1
p:if o!=0{goto A
}
cn= *_i32(a,uint32(l1)+36)
a6=cn
goto T
aN:o=1
goto p
aO:o=0
goto p
aQ:o=0
goto p
U:p=1
goto h
V:p=0
goto h
X:p=0
goto h
Y:q=1
goto i
Z:q=0
goto i
ab:q=0
goto i
a:return 0
ac:j=0
goto e
ad:bd=9
goto ae
af:s=1
goto j
ag:s=0
goto j
ai:s=0
goto j
B:b7= *_i32(a,uint32(l1)+12)
if b7==0{goto aI
}
aO=b7
i=0
aR:H=Fn15857(m,l0,aO,h)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if H==0{aP=i
goto C
}
if i!=0{goto aS
}
aT:aP=H
C:b8= *_i32(a,uint32(aO)+24)
if b8!=0{aO=b8
i=aP
goto aR
}
c=h
goto c
aF: *_i32(a,uint32(A))=17
*_i32(a,uint32(A)+28)=l2
h=A
goto B
aU: *_i32(a,uint32(b)+8)=0
b1=Fn15438(m,l1,8566279)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(b)+12)=b1
if b1==0{goto aV
}
aW:da=int32(*_u8(a,uint32(l0)+32))
if da&1==0{goto q
}
F= *_i32(a,uint32(b)+12)
if F==0{goto q
}
b3=8565578
if F==b3{goto aX
}
if F==0{goto aY
}
aM=F
aN=b3
aZ:b4=int32(*_u8(a,uint32(aM)))
db=int32(*_u8(a,uint32(aN)))
if b4!=db{goto a0
}
b5=1
if b4!=0{aM=aM+b5
aN=aN+b5
goto aZ
}
G=1
r:if G==0{goto q
}
dc= *_i32(a,uint32(b)+12)
Fn15809(m,l0,l1,1122,9764635,dc,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
q:b6= *_i32(a,uint32(l1)+12)
if b6==0{c=b
goto c
}
de= *_i32(a,uint32(l2))
df=Fn15860(m,l0,b6,base.B2i32(de==9))
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+40)=df
c=b
goto c
a1: *_i64(a,uint32(b)+8)=0
b0= *_i32(a,uint32(l1)+12)
if b0==0{c=b
goto c
}
c5= *_i32(a,uint32(l2))
c6=Fn15860(m,l0,b0,base.B2i32(c5==9))
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(b)+40)=c6
c=b
goto c
a2:d=Fn15408(m,l1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
bI=0
if d==bI{goto s
}
B=bI
a3:bJ=d+B
cP=int32(*_u8(a,uint32(bJ)))
bK=cP-9
if 23<uint32(bK){goto D
}
if int32(1)<<(uint(bK)%32)&8388627==0{goto D
}
B=B+1
goto a3
aj:ae= *_i32(a,uint32(bh)+8)
bi=9433137
if ae==bi{goto a4
}
if ae==0{goto a5
}
af=ae
ag=bi
a6:bj=int32(*_u8(a,uint32(af)))
cy=int32(*_u8(a,uint32(ag)))
if bj!=cy{goto a7
}
bk=1
if bj!=0{af=af+bk
ag=ag+bk
goto a6
}
t=1
t:if t!=0{goto a2
}
cz= *_i32(a,uint32(l1)+36)
bl=cz
goto ak
a4:t=1
goto t
a5:t=0
goto t
a7:t=0
goto t
al:u=1
goto k
am:u=0
goto k
ao:u=0
goto k
ap:ak= *_i32(a,uint32(bp)+8)
bq=9433137
if ak==bq{goto a8
}
if ak==0{goto a9
}
al=ak
am=bq
ba:br=int32(*_u8(a,uint32(al)))
cC=int32(*_u8(a,uint32(am)))
if br!=cC{goto bb
}
bs=1
if br!=0{al=al+bs
am=am+bs
goto ba
}
v=1
u:if v!=0{goto a1
}
cD= *_i32(a,uint32(l1)+36)
bt=cD
goto aq
a8:v=1
goto u
a9:v=0
goto u
bb:v=0
goto u
ar:w=1
goto l
as:w=0
goto l
au:w=0
goto l
av:aq= *_i32(a,uint32(bx)+8)
by=9433137
if aq==by{goto bc
}
if aq==0{goto bd
}
ar=aq
as=by
be:bz=int32(*_u8(a,uint32(ar)))
cG=int32(*_u8(a,uint32(as)))
if bz!=cG{goto bf
}
bA=1
if bz!=0{ar=ar+bA
as=as+bA
goto be
}
x=1
v:if x!=0{goto aU
}
cH= *_i32(a,uint32(l1)+36)
bB=cH
goto aw
bc:x=1
goto v
bd:x=0
goto v
bf:x=0
goto v
ax:y=1
goto m
ay:y=0
goto m
aA:y=0
goto m
aB:z=1
goto n
aC:z=0
goto n
aE:z=0
goto n
bg:if d==0{goto bh
}
aE=1
aF=Fn15204(m,d,-1,aE)
a=m.M
if aF==0{aG=aE
goto E
}
if d==aF{aG=aE
goto E
}
cT=int32(*_u8(a,uint32(aF)))
aG=base.B2i32(cT&255!=0)
E:bS=aG
bi:if bS==0{goto F
}
bT= *_i32(a,uint32(l1)+20)
if bT!=0{goto bj
}
Fn15809(m,l0,l1,1019,9761613,d,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
F: *_i32(a,uint32(b)+8)=d
e=Fn15438(m,l1,8566279)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(b)+12)=e
cY= *_i32(a,uint32(l0)+32)
if cY&1==0{goto w
}
if e==0{goto w
}
bU=8565578
if e==bU{goto bk
}
if e==0{goto bl
}
aH=e
aI=bU
bm:bV=int32(*_u8(a,uint32(aH)))
cZ=int32(*_u8(a,uint32(aI)))
if bV!=cZ{goto bn
}
bW=1
if bV!=0{aH=aH+bW
aI=aI+bW
goto bm
}
D=1
x:if D==0{goto w
}
Fn15809(m,l0,l1,1122,9764635,e,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
w:c1= *_i32(a,uint32(l0)+32)
if c1&1==0{c=b
goto c
}
if e==0{c=b
goto c
}
c2=int32(*_u8(a,uint32(e)))
if c2!=0{c=b
goto c
}
aJ= *_i32(a,uint32(b)+8)
bX=8565601
if aJ==bX{goto bo
}
if aJ==0{goto bp
}
aK=aJ
aL=bX
bq:bY=int32(*_u8(a,uint32(aK)))
c3=int32(*_u8(a,uint32(aL)))
if bY!=c3{goto br
}
bZ=1
if bY!=0{aK=aK+bZ
aL=aL+bZ
goto bq
}
E=1
y:if E==0{c=b
goto c
}
Fn15809(m,l0,l1,1121,9764590,e,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c=b
goto c
s:goto bg
bs:if B==0{goto bt
}
g=d
C=bJ
bu:aA=int32(*_u8(a,uint32(C)))
switch aA{case 0:aD=g
goto z
default:bP=aA
bQ=C
case 9,10,13,32:goto bv
}
bw: *_u8(a,uint32(g))=uint8(bP)
bR=1
g=g+bR
C=bQ+bR
goto bu
D:goto bs
z:cS=0
*_u8(a,uint32(aD))=uint8(cS)
goto s
bt:f=d
G:bL=int32(*_u8(a,uint32(f)))
switch bL{case 0:goto s
default:case 9,10,13,32:goto bx
}
f=f+1
goto G
bx:bM=bL
az=f
by:switch bM&255{case 0:aD=f
goto z
default:case 9,10,13,32:goto bz
}
f=az
goto G
bz:bN=az+1
cQ=int32(*_u8(a,uint32(bN)))
bM=cQ
az=bN
goto by
bv:aB=aA
aC=C
bA:switch aB&255{case 0:aD=g
goto z
default:bP=aB
bQ=aC
goto bw
case 9,10,13,32:}
bO=aC+1
cR=int32(*_u8(a,uint32(bO)))
aB=cR
aC=bO
goto bA
bh:bS= -1
goto bi
bj:cU= *_i32(a,uint32(bT)+8)
Fn15809(m,l0,l1,1019,9761497,cU,d)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto F
bk:D=1
goto x
bl:D=0
goto x
bn:D=0
goto x
bo:E=1
goto y
bp:E=0
goto y
br:E=0
goto y
aV:b2=0
Fn15809(m,l0,l1,1057,9758799,b2,b2)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto aW
aX:G=1
goto r
aY:G=0
goto r
a0:G=0
goto r
aS:if H==h{aP=i
goto C
}
*_i32(a,uint32(i)+32)=H
goto aT
aG:ca= *_i32(a,uint32(l2)+40)
if ca==0{goto bB
}
aQ=ca
bC:cb= *_i32(a,uint32(aQ)+32)
if cb!=0{aQ=cb
goto bC
}
*_i32(a,uint32(aQ)+32)=c
goto aH
bB: *_i32(a,uint32(l2)+40)=c
j=c
goto e
}
func Fn15860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,h,o,i,j,p,D,q,c,E,k,r,l,n,s int32
var F,t,d,u,G,H,v,I,J,w,K,e,L,x,y,f int32
var g,b,N,O,P,z,A int32
B= *_i32(a,uint32(l1)+36)
if B==0{goto b
}
C= *_i32(a,uint32(l1)+4)
if C!=1{goto b
}
h= *_i32(a,uint32(l1)+8)
o=8475477
if h==o{goto f
}
if h==0{goto g
}
i=h
j=o
h:p=int32(*_u8(a,uint32(i)))
D=int32(*_u8(a,uint32(j)))
if p!=D{goto i
}
q=1
if p!=0{i=i+q
j=j+q
goto h
}
c=1
c:if c==0{goto b
}
E= *_i32(a,uint32(l1)+36)
k= *_i32(a,uint32(E)+8)
r=9433137
if k==r{goto j
}
if k==0{goto k
}
l=k
n=r
l:s=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(n)))
if s!=F{goto m
}
t=1
if s!=0{l=l+t
n=n+t
goto l
}
d=1
d:if d!=0{goto n
}
b:u=0
Fn15809(m,l0,l1,1028,9762400,u,u)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
n:H= *_i32(a,uint32(l1)+24)
if H!=0{goto o
}
p:J= *_i32(a,uint32(l1)+12)
if J==0{goto q
}
e=Fn15814(m,l0,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if e==0{goto r
}
*_i32(a,uint32(e))=2
x= *_i32(a,uint32(l1)+12)
if x==0{goto e
}
if l2!=0{goto s
}
y=4
t:f=0
g=x
u:b=Fn15814(m,l0,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b))=y
O=Fn15857(m,l0,g,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto v
}
z=f
w:A= *_i32(a,uint32(g)+24)
if A!=0{f=z
g=A
goto u
}
e:return e
f:c=1
goto c
g:c=0
goto c
i:c=0
goto c
j:d=1
goto d
k:d=0
goto d
m:d=0
goto d
a:return 0
o:v=0
Fn15809(m,l0,l1,1029,9762426,v,v)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto p
q:w=0
Fn15809(m,l0,l1,1027,9725802,w,w)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
r:return 0
s:y=9
goto t
v:if f==0{goto x
}
*_i32(a,uint32(f)+32)=b
y:z=b
goto w
x: *_i32(a,uint32(e)+24)=b
goto y
}
func Fn17959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,cr,A,b,cs,ag,ct,cu,bn,bo,aM,ah,cv,cw,bp,cx int32
var bq,p,cy,cz,br,cA,cB,bs,bt,bu,cC,aN,ai,aj,bv,bw int32
var S,T,U,B,q,aO,cD,bx,w,cE,aP,cF,cG,cH,aQ,ak int32
var aR,by,bz,bA,bB,aS,bC,cI,bD,bE,aT,aU,aV,bF,al,am int32
var an,d,cJ,cK,cL,bG,V,C,ao,cM,bH,cN,D,aW,E,ap int32
var F,bI,cO,bJ,bK,cP,bL,W,cQ,bM,x,X,aX,bN,j,aq int32
var k,ar,Y,aY,G,bO,bP,aZ,as,at,bQ,a0,a1,a2,bR,bS int32
var a3,r,Z,s,au,bT,a4,av,a5,bU,e,f,g,bV,cR,H int32
var bW,bX,bY,aw,ax,ay,cS,cT,cU,cV,a6,a7,a8,a9,bZ,cW int32
var ba,b0,o,b1,cX,I,J,b2,b3,b4,az,aA,aB,cY,cZ,c0 int32
var c1,bb,b5,aC,b6,c2,b7,b8,aa,ab,K,L,aD,N,b9,c3 int32
var ca,cb,c4,cc,ac,c5,cd,y,ad,bc,ce,l,aE,n,aF,ae int32
var bd,O,cf,cg,be,aG,aH,ch,bf,bg,bh,ci,cj,bi,t,af int32
var u,aI,ck,bj,aJ,bk,cl,h,i,c,cm,c6,cn,co,v,c7 int32
var bl,aK,aL,z,P,cp,c8,c9,da,cq,Q int32
var bm int64
R=0
cr=m.G0
A=cr-16
m.G0=A
if l1==R{Q=R
goto d
}
b= *_i32(a,uint32(l0)+40)
if l0==0{goto w
}
cs= *_i32(a,uint32(l0)+44)
ag=cs
x:if b==0{Q=R
goto d
}
if ag==0{Q=R
goto d
}
ct= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=ct& -16
cu= *_i32(a,uint32(b)+16)
if cu!=2{goto y
}
z:aM= *_i32(a,uint32(b))
if aM<=0{aN=l1
ai=l2
aj=R
goto l
}
ah= *_i32(a,uint32(b)+4)
if aM<ah{goto A
}
bq=aM-ah
if bq<l2{goto B
}
p=l2
C:if 1502<=p+ah{goto D
}
if p!=0{goto E
}
F:cB= *_i32(a,uint32(b)+4)
bs=cB+p
*_i32(a,uint32(b)+4)=bs
bt=l2-p
bu=l1+p
cC= *_i32(a,uint32(b))
if cC!=bs{aN=bu
ai=bt
aj=p
goto l
}
*_i64(a,uint32(b))=0
aN=bu
ai=bt
aj=p
l:bv= *_i32(a,uint32(b)+24)
bw=bv&(bv>>31)
if ai<=0{z=aj
P=bw
goto e
}
S=b+1534
T=b+32
U=aN
B=ai
q=aj
aO=bw
G:cD= *_i32(a,uint32(b)+24)
if cD<=0{z=q
P=aO
goto e
}
bx= *_i32(a,uint32(b)+8)
w=Fn17207(m,ag,S+bx,1024-bx)
a=m.M
cE=m.ExcPending
if cE!=0{goto c
}
aP=0
cF=base.B2i32(w<=aP)
if cF==aP{goto H
}
cH= *_i32(a,uint32(ag)+28)
aQ= *_i32(a,uint32(b)+8)
if cH&8!=0{goto I
}
if aQ==0{goto J
}
bE=aQ
aT=w
K: *_i32(a,uint32(b)+24)=aT
aU=bE
aV=aT
L:bF=0
if aU==bF{z=q
P=aV
goto e
}
al=aU
am=aV
an=bF
M:d=al+an
*_i32(a,uint32(b)+8)=d
cJ= *_i32(a,uint32(b)+20)
if cJ==0{goto m
}
cK= *_i32(a,uint32(l0)+28)
if cK&-1&256!=0{I=d
goto f
}
cL= *_i32(a,uint32(b)+20)
if cL==0{goto m
}
bG=0
*_i32(a,uint32(A)+12)=bG
if d<=bG{goto h
}
V=0
C=1534
ao=S
N:cM=int32(*_u8(a,uint32(V+S)))
if cM!=10{o=C
goto i
}
bH=V+1535
cN= *_i32(a,uint32(b)+12)
if cN!=0{goto O
}
D= *_i32(a,uint32(b)+28)
aW=V-C+1535
E=0
ap=D+4
F= *_i32(a,uint32(D))
if F<=E{W=E
goto j
}
bI=F+ap
cO=int32(*_u8(a,uint32(bI-1)))
if cO!=61{W=0
goto j
}
bJ=1
if F==bJ{W=bJ
goto j
}
bK=2
cP=int32(*_u8(a,uint32(bI-bK)))
if cP==61{goto P
}
bL=1
Q:W=bL
j:if aW==0{goto R
}
if aW<=0{goto S
}
cQ=int32(*_u8(a,uint32(D)+88))
if cQ&2!=0{goto T
}
bM=24173504
U:x= -1
X=T
aX=ao
bN=aW
j=F
aq=W
k=E
V:ar=int32(*_i8(a,uint32(aX)))
if ar<0{e=j
f=k
g=x
goto a
}
Y=int32(*_u8(a,uint32(ar+bM)))
if Y==255{e=j
f=k
g=x
goto a
}
if ar==61{goto W
}
if aq<=0{goto X
}
if Y&236!=224{e=j
f=k
g=x
goto a
}
aY=aq
Y:if 2<aY{e=j
f=k
g=x
goto a
}
G=aY
Z:bO=242
bP=base.B2i32(Y!=bO)
if Y==bO{a3=X
r=j
Z=G
s=k
au=bP
goto n
}
if Y&236!=224{goto aa
}
aZ=j
ab:if aZ==64{goto ac
}
a0=X
a1=aZ
a2=k
ad:bR=1
bS=bN-bR
if bS!=0{X=a0
aX=aX+bR
bN=bS
j=a1
aq=G
k=a2
goto V
}
a3=a0
r=a1
Z=G
s=a2
au=bP
n:if r<=0{av=r
a5=s
goto o
}
if r&3==0{goto ae
}
if au==0{e=r
f=s
g= -1
goto a
}
av=r
a5=s
o:bU=0
e=av
f=a5
g=au&(base.B2i32(Z==bU)|base.B2i32(av!=bU))
a: *_i32(a,uint32(A+12))=f
*_i32(a,uint32(D))=e
bV= *_i32(a,uint32(b)+28)
*_i64(a,uint32(bV)+84)=0
*_i32(a,uint32(bV))=0
if g<=0{goto af
}
ag: *_i32(a,uint32(b)+20)=0
if C==1534{I=d
goto f
}
H=d-C+1534
if H<=0{I=H
goto f
}
bW=3
bX=H&bW
bY=0
if uint32(bW)<=uint32(al+an-C+1533){goto ah
}
a7=bY
ai:a8=a7+ao
a9=a7+S
bZ=bX
aj:cW=int32(*_u8(a,uint32(a8)))
*_u8(a,uint32(a9))=uint8(cW)
ba=1
b0=bZ-ba
if b0!=0{a8=a8+ba
a9=a9+ba
bZ=b0
goto aj
}
I=H
f: *_i32(a,uint32(b)+8)=0
ab=I
p:K= *_i32(a,uint32(b)+28)
L=0
aD=K+4
N= *_i32(a,uint32(K))
if N<=L{ac=L
goto k
}
b9=N+aD
c3=int32(*_u8(a,uint32(b9-1)))
if c3!=61{ac=0
goto k
}
ca=1
if N==ca{ac=ca
goto k
}
cb=2
c4=int32(*_u8(a,uint32(b9-cb)))
if c4==61{goto ak
}
cc=1
al:ac=cc
k:if ab==0{goto am
}
if ab<=0{goto an
}
c5=int32(*_u8(a,uint32(K)+88))
if c5&2!=0{goto ao
}
cd=24173504
ap:y= -1
ad=T
bc=S
ce=ab
l=N
aE=ac
n=L
aq:aF=int32(*_i8(a,uint32(bc)))
if aF<0{h=l
i=n
c=y
goto b
}
ae=int32(*_u8(a,uint32(aF+cd)))
if ae==255{h=l
i=n
c=y
goto b
}
if aF==61{goto ar
}
if aE<=0{goto as
}
if ae&236!=224{h=l
i=n
c=y
goto b
}
bd=aE
at:if 2<bd{h=l
i=n
c=y
goto b
}
O=bd
au:cf=242
cg=base.B2i32(ae!=cf)
if ae==cf{bi=ad
t=l
af=O
u=n
aI=cg
goto q
}
if ae&236!=224{goto av
}
be=l
aw:if be==64{goto ax
}
bf=ad
bg=be
bh=n
ay:ci=1
cj=ce-ci
if cj!=0{ad=bf
bc=bc+ci
ce=cj
l=bg
aE=O
n=bh
goto aq
}
bi=bf
t=bg
af=O
u=bh
aI=cg
q:if t<=0{aJ=t
bk=u
goto r
}
if t&3==0{goto az
}
if aI==0{h=t
i=u
c= -1
goto b
}
aJ=t
bk=u
r:cl=0
h=aJ
i=bk
c=aI&(base.B2i32(af==cl)|base.B2i32(aJ!=cl))
b: *_i32(a,uint32(b))=i
*_i32(a,uint32(K))=h
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+4)=0
if c<0{goto aA
}
co= *_i32(a,uint32(b))
if co<B{goto aB
}
v=B
aC:if v!=0{goto aD
}
aE: *_i32(a,uint32(b)+4)=v
c7= *_i32(a,uint32(b))
if c7==v{goto aF
}
aG:bl=U+v
aK=B-v
aL=v+q
s:if 0<aK{U=bl
B=aK
q=aL
aO=am
goto G
}
z=aL
P=am
e:cp= *_i32(a,uint32(l0)+44)
c8= *_i32(a,uint32(cp)+32)
*_i32(a,uint32(l0)+32)=c8
c9= *_i32(a,uint32(l0)+28)
da= *_i32(a,uint32(cp)+28)
*_i32(a,uint32(l0)+28)=c9|da&15
if z!=0{goto aH
}
cq=P
aI:Q=cq
d:m.G0=A+16
return Q
w:ag=0
goto x
y:bm=0
*_i64(a,uint32(b)+2568)=bm
bn=0
*_i32(a,uint32(b)+8)=bn
*_i64(a,uint32(b))=bm
*_i32(a,uint32(b)+16)=2
bo= *_i32(a,uint32(b)+28)
*_i64(a,uint32(bo)+84)=bm
*_i32(a,uint32(bo))=bn
goto z
A:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto c
}
Fn17929(m,9135073,220,9089787)
a=m.M
cw=m.ExcPending
if cw!=0{goto c
}
bp=0
Fn17930(m,32,786691,bp,bp)
a=m.M
cx=m.ExcPending
if cx==0{Q= -1
goto d
}
c:return 0
B:p=bq
goto C
D:Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto c
}
Fn17929(m,9135073,227,9089787)
a=m.M
cz=m.ExcPending
if cz!=0{goto c
}
br=0
Fn17930(m,32,786691,br,br)
a=m.M
cA=m.ExcPending
if cA!=0{goto c
}
Q= -1
goto d
E:base.MemoryCopy(m,l1,b+ah+32,p)
goto F
H:cG= *_i32(a,uint32(b)+8)
al=cG
am=aO
an=w
goto M
I:aU=aQ
aV=w
goto L
J:ak= *_i32(a,uint32(b)+28)
aR=0
by=A+12
*_i32(a,uint32(by))=aR
bz= *_i32(a,uint32(ak))
if bz==aR{aS=1
goto t
}
bA= -1
bB=Fn18024(m,ak,aR,ak+4,bz,bA)
a=m.M
if bB<0{aS=bA
goto t
}
*_i32(a,uint32(ak))=0
*_i32(a,uint32(by))=bB
aS=1
t:bC= *_i32(a,uint32(b)+28)
*_i64(a,uint32(bC)+84)=0
*_i32(a,uint32(bC))=0
cI= *_i32(a,uint32(b)+8)
if aS<0{goto aJ
}
bD=w
aK:bE=cI
aT=bD
goto K
aJ:bD= -1
goto aK
m:if w<=aP{ab=d
goto p
}
if d<1024{bl=U
aK=B
aL=q
goto s
}
ab=d
goto p
h:if 0<w{bl=U
aK=B
aL=q
goto s
}
z=q
P=am
goto e
aL:if o==1534{goto aM
}
if o==d+1534{aa=0
goto g
}
J=d-o+1534
if J<=0{aa=J
goto g
}
b2=3
b3=J&b2
b4=0
if uint32(b2)<=uint32(al+an-o+1533){goto aN
}
b5=b4
aO:aC=b5+b
b6=b3
aP:c2=int32(*_u8(a,uint32(aC+o)))
*_u8(a,uint32(aC+1534))=uint8(c2)
b7=1
b8=b6-b7
if b8!=0{aC=aC+b7
b6=b8
goto aP
}
aa=J
g: *_i32(a,uint32(b)+8)=aa
goto h
aQ:cX= *_i32(a,uint32(b)+20)
if cX!=0{goto aL
}
I=d
goto f
i:b1=V+1
if d!=b1{V=b1
C=o
ao=b+o
goto N
}
goto aQ
O: *_i32(a,uint32(b)+12)=0
o=bH
goto i
P:bL=bK
goto Q
R:e=F
f=E
g=E
goto a
S:a3=T
r=F
Z=W
s=E
au=1
goto n
T:bM=24173376
goto U
W:aY=aq+1
goto Y
X:G=0
goto Z
aa:if 63<j{e=j
f=k
g=x
goto a
}
*_u8(a,uint32(j+ap))=uint8(ar)
aZ=j+1
goto ab
ac:as=0
at=Fn18024(m,D,X,ap,64,G)
a=m.M
if at<as{e=as
f=k
g=x
goto a
}
bQ=0
if base.B2i32(at==bQ)&base.B2i32(bQ<G)!=0{e=as
f=k
g=x
goto a
}
a0=X+at
a1=as
a2=at+k
goto ad
ae:bT= -1
a4=Fn18024(m,D,a3,ap,r,Z)
a=m.M
if a4<0{goto aR
}
if Z<=0{goto u
}
if a4!=0{goto u
}
e=0
f=s
g=bT
goto a
aR:e=0
f=s
g=bT
goto a
u:av=0
a5=a4+s
goto o
af:cR= *_i32(a,uint32(A)+12)
if cR==0{o=bH
goto i
}
goto ag
ah:aw=bY
aS:ax=b+aw
ay=aw+ao
cS=int32(*_u8(a,uint32(ay)))
*_u8(a,uint32(ax+1534))=uint8(cS)
cT=int32(*_u8(a,uint32(ay+1)))
*_u8(a,uint32(ax+1535))=uint8(cT)
cU=int32(*_u8(a,uint32(ay+2)))
*_u8(a,uint32(ax+1536))=uint8(cU)
cV=int32(*_u8(a,uint32(ay+3)))
*_u8(a,uint32(ax+1537))=uint8(cV)
a6=aw+4
if H&2147483644!=a6{aw=a6
goto aS
}
if bX==0{I=H
goto f
}
a7=a6
goto ai
aM:if d!=1024{goto h
}
*_i32(a,uint32(b)+12)=1
aa=0
goto g
aN:az=b4
aT:aA=az+b
aB=az+(b+o)
cY=int32(*_u8(a,uint32(aB)))
*_u8(a,uint32(aA+1534))=uint8(cY)
cZ=int32(*_u8(a,uint32(aB+1)))
*_u8(a,uint32(aA+1535))=uint8(cZ)
c0=int32(*_u8(a,uint32(aB+2)))
*_u8(a,uint32(aA+1536))=uint8(c0)
c1=int32(*_u8(a,uint32(aB+3)))
*_u8(a,uint32(aA+1537))=uint8(c1)
bb=az+4
if J&2147483644!=bb{az=bb
goto aT
}
if b3==0{aa=J
goto g
}
b5=bb
goto aO
ak:cc=cb
goto al
am:h=N
i=L
c=L
goto b
an:bi=T
t=N
af=ac
u=L
aI=1
goto q
ao:cd=24173376
goto ap
ar:bd=aE+1
goto at
as:O=0
goto au
av:if 63<l{h=l
i=n
c=y
goto b
}
*_u8(a,uint32(l+aD))=uint8(aF)
be=l+1
goto aw
ax:aG=0
aH=Fn18024(m,K,ad,aD,64,O)
a=m.M
if aH<aG{h=aG
i=n
c=y
goto b
}
ch=0
if base.B2i32(aH==ch)&base.B2i32(ch<O)!=0{h=aG
i=n
c=y
goto b
}
bf=ad+aH
bg=aG
bh=aH+n
goto ay
az:ck= -1
bj=Fn18024(m,K,bi,aD,t,af)
a=m.M
if bj<0{goto aU
}
if af<=0{goto v
}
if bj!=0{goto v
}
h=0
i=u
c=ck
goto b
aU:h=0
i=u
c=ck
goto b
v:aJ=0
bk=bj+u
goto r
aA:cm=0
*_i32(a,uint32(b))=cm
c6= *_i32(a,uint32(b)+20)
if c6!=0{goto aV
}
cn=c
aW:z=q
P=cn
goto e
aV:cn=cm
goto aW
aB:v=co
goto aC
aD:base.MemoryCopy(m,U,T,v)
goto aE
aF: *_i64(a,uint32(b))=0
goto aG
aH:cq=z
goto aI
}
func Fn19795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var V,aM,b,e,q,g,h,r,W,aN,B,s,X,aO,aP,aQ int32
var aR,Y,C,aS,Z,D,aa,E,ab,i,c,j,ac,ad,k,t int32
var ae,af,ag,F,l,aT,ah,ai,aj,ak,al,u,f,G,H,am int32
var n,v,an,ao,ap,I,aq,ar,J,K,o,w,as,at,au,av int32
var aw,aU,ax,x,ay,aV,aW,aX,aY,az,L,aZ,aA,N,O,aB int32
var P,aC,a0,aD,Q,y,aE,R,aF,aG,S,T,aH,U,p,z int32
var aI,aJ,aK,A,aL,d int32
_=aT
V=0
if 2<=uint32(l3){goto n
}
if l1==0{goto a
}
o:b=1
e=l0
q=l1
g=V
h=V
p:r=int32(*_u8(a,uint32(e)))
if r==42{goto q
}
if 10<=uint32((r-48)&255){goto r
}
s:if uint32(q)<4{E=b
goto g
}
if b&1==0{E=b
goto g
}
s=0
t:X=e+s
aO=int32(*_i8(a,uint32(X)))
aP=Fn18778(m,aO)
a=m.M
aQ=int32(*_i8(a,uint32(s)+uint32(_consts[88])))
aR=Fn18778(m,aQ)
a=m.M
Y=aP-aR
if Y!=0{D=Y
goto h
}
C=0
aS=int32(*_u8(a,uint32(X)))
if aS==C{D=C
goto h
}
Z=s+1
if uint32(Z)<4{s=Z
goto t
}
D=C
h:if D!=0{goto u
}
aa=8
v:E=aa
g:i=g
c=h
j=E& -6
d:ac=1
ad=q-ac
if ad!=0{b=j
e=e+ac
q=ad
g=i
h=c
goto p
}
if j&5!=0{goto a
}
if i<2{goto a
}
if c!=0{goto w
}
a:if l4&32768!=0{goto x
}
aj=l0
ak=l1
y:if ak==l3{aG=aj
goto i
}
return 0
b:return d
i:if l3==0{goto z
}
S=aG
T=l2
aH=l3
A:U=0
p=int32(*_u8(a,uint32(S)))
if p==U{d=U
goto b
}
z=int32(*_u8(a,uint32(T)))
if z!=p{goto B
}
C:A=1
aL=aH-A
if aL!=0{S=S+A
T=T+A
aH=aL
goto A
}
d=A
goto b
w:al=l0+l1
u=al+(c^ -1)
f=c-l0
if uint32(l3)<uint32(u+f){goto D
}
if f!=0{goto E
}
F:ar=c+1
if u!=0{goto G
}
H:if f!=0{goto j
}
aU=int32(*_u8(a,uint32(ar)))
if aU!=46{goto j
}
if l3!=u{goto I
}
return 0
n:if l1==0{goto a
}
aM=int32(*_u8(a,uint32(l2)))
if aM!=46{goto o
}
goto a
q:W=1
if q!=W{goto J
}
B=W
K:if h!=0{goto a
}
if b&8|g!=0{goto a
}
if(base.B2i32(l4&4==0)|b&B)&1==0{goto a
}
if(b|B)&1==0{goto a
}
i=0
c=e
j=b& -10
goto d
J:aN=int32(*_u8(a,uint32(e+1)))
B=base.B2i32(aN==46)
goto K
L:switch r-45{case 0:goto M
case 1:goto N
default:goto a
}
r:if 25<uint32((r&223-65)&255){goto L
}
goto s
u:aa=b
goto v
M:if b&1!=0{goto a
}
i=g
c=h
j=b|4
goto d
N:if b&5!=0{goto a
}
ab=1
i=g+ab
c=h
j=ab
goto d
x:if uint32(l1)<=uint32(l3){F=l0
l=l1
goto e
}
k=l0
t=l1
O:ae=int32(*_u8(a,uint32(k)))
if ae==0{F=k
l=t
goto e
}
if base.B2i32(l4&16!=0)&base.B2i32(ae==46)!=0{F=k
l=t
goto e
}
af=1
ag=t-af
if uint32(l3)<uint32(ag){k=k+af
t=ag
goto O
}
aG=l0+(l1-l3)
goto i
e:aT=base.B2i32(l3==l)
if l3==l{goto P
}
ah=l1
Q:if l3==l{goto R
}
ai=l0
S:aj=ai
ak=ah
goto y
P:ah=l3
goto Q
R:ai=F
goto S
D:return 0
E:G=l0
H=l2
am=l0-c
T:n=int32(*_u8(a,uint32(G)))
if n==0{goto U
}
v=int32(*_u8(a,uint32(H)))
if n==v{goto k
}
if uint32((v-65)&255)<26{goto V
}
an=v
W:ao=255
if uint32((n-65)&ao)<26{goto X
}
ap=n
Y:if an&ao==ap{goto k
}
return 0
U:return 0
k:I=1
aq=am+I
if aq!=0{G=G+I
H=H+I
am=aq
goto T
}
goto F
V:an=v|32
goto W
X:ap=n|32
goto Y
G:J=c-al+1
K=ar
Z:o=int32(*_u8(a,uint32(J+(l2+l3))))
if o==0{goto aa
}
w=int32(*_u8(a,uint32(K)))
if o==w{goto l
}
if uint32((w-65)&255)<26{goto ab
}
as=w
ac:at=255
if uint32((o-65)&at)<26{goto ad
}
au=o
ae:if as&at==au{goto l
}
return 0
aa:return 0
l:av=1
aw=J+av
if aw!=0{J=aw
K=K+av
goto Z
}
goto H
ab:as=w|32
goto ac
ad:au=o|32
goto ae
f:aB=l2+f
P=1
aC=l3-u
if aC==f+P{goto af
}
if aC==f{d=P
goto b
}
ag:aD=l3-l1+1
Q=aB
ah:y=int32(*_u8(a,uint32(Q)))
if uint32((y-48)&255)<10{goto c
}
if uint32((y-65)&255)<26{goto c
}
aE=y&255
if O&base.B2i32(aE==46)!=0{goto c
}
if aE==45{goto c
}
if uint32((y-97)&255)<=25{goto c
}
return 0
I:O=int32(uint32(l4&8)>>3)
goto f
j:if uint32(l3)<4{O=0
goto f
}
ax=0
x=ax
ai:ay=l2+x
aV=int32(*_i8(a,uint32(ay)))
aW=Fn18778(m,aV)
a=m.M
aX=int32(*_i8(a,uint32(x)+uint32(_consts[88])))
aY=Fn18778(m,aX)
a=m.M
az=aW-aY
if az!=0{N=az
goto m
}
L=0
aZ=int32(*_u8(a,uint32(ay)))
if aZ==L{N=L
goto m
}
aA=x+1
if uint32(aA)<4{x=aA
goto ai
}
N=L
m:if N==0{d=ax
goto b
}
O=0
goto f
af:a0=int32(*_u8(a,uint32(aB)))
if a0!=42{goto ag
}
d=P
goto b
aj:d=R
goto b
c:R=1
aF=aD-R
if aF!=0{aD=aF
Q=Q+R
goto ah
}
goto aj
z:return 1
B:if uint32((z-65)&255)<26{goto ak
}
aI=z
al:aJ=255
if uint32((p-65)&aJ)<26{goto am
}
aK=p
an:if aI&aJ!=aK{d=U
goto b
}
goto C
ak:aI=z|32
goto al
am:aK=p|32
goto an
}
func Fn19962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,b,f,x,y,z,A,B,C,D,E,F,G,H,I,g int32
var J,K,L,N,O,P,h,Q,R,S,T,U,V,i,W,X int32
var Y,Z,aa,ab,j,ac,ad,k,ae,af,ag,ah,l,ai,aj,ak int32
var al,am,n,o,an,ao,ap,aq,p,ar,as,at,au,av,aw,d int32
var q,ax,e,ay,az,aA,aB,aC,aD,aE,aF,aG,r,aH,aI,aJ int32
var aK,s,aL,aM,aN,aO,t,aP,aQ,aR,aS,u,aT,aU,aV,aW int32
var v,aX,aY,aZ,a0,a1,a2,c int32
var a3 int64
_=az
w=m.G0
b=w-368
m.G0=b
f= *_i32(a,uint32(l2))
switch f-1{case 0:goto d
case 1,9:goto e
case 2:goto f
case 3,20:goto g
case 4:goto h
case 5:goto i
case 6,24,26:goto j
default:case 8:goto k
case 11:goto l
case 15:goto m
case 16:goto n
case 17,22,23,25:goto o
case 18:goto p
case 19:goto q
case 21:goto r
}
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
a1=Fn17237(m,l0,9342849,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
c=int32(uint32(a1^-1)>>31)
b:m.G0=b+368
return c
r:v= *_i32(a,uint32(l2)+4)
aX= *_i32(a,uint32(v))
aY= *_i32(a,uint32(v)+8)
*_i32(a,uint32(b)+284)=aY
*_i32(a,uint32(b)+280)=aX
*_i32(a,uint32(b)+276)=9844351
*_i32(a,uint32(b)+272)=l3
aZ=Fn17237(m,l0,8604527,b+272)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=int32(uint32(aZ^-1)>>31)
goto b
q:u= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(u))
aU= *_i32(a,uint32(u)+8)
*_i32(a,uint32(b)+268)=aU
*_i32(a,uint32(b)+264)=aT
*_i32(a,uint32(b)+260)=9844351
*_i32(a,uint32(b)+256)=l3
aV=Fn17237(m,l0,8604527,b+256)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c=int32(uint32(aV^-1)>>31)
goto b
p:t= *_i32(a,uint32(l2)+4)
aP= *_i32(a,uint32(t))
aQ= *_i32(a,uint32(t)+8)
*_i32(a,uint32(b)+252)=aQ
*_i32(a,uint32(b)+248)=aP
*_i32(a,uint32(b)+244)=9844351
*_i32(a,uint32(b)+240)=l3
aR=Fn17237(m,l0,8604527,b+240)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c=int32(uint32(aR^-1)>>31)
goto b
o:s= *_i32(a,uint32(l2)+4)
aL= *_i32(a,uint32(s))
aM= *_i32(a,uint32(s)+8)
*_i32(a,uint32(b)+236)=aM
*_i32(a,uint32(b)+232)=aL
*_i32(a,uint32(b)+228)=9844351
*_i32(a,uint32(b)+224)=l3
aN=Fn17237(m,l0,8604527,b+224)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=int32(uint32(aN^-1)>>31)
goto b
n:r= *_i32(a,uint32(l2)+4)
aH= *_i32(a,uint32(r)+8)
aI= *_i32(a,uint32(r))
aJ=Fn17058(m,l0,aH,aI,l3,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=base.B2i32(0<aJ)
goto b
m:d= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(d)+8)
switch l1-467{case 0,4,7,18,33:goto s
case 1,2,3,5,6,8,9,10,11,12,13,14,15,16,17,19,20,21,22,23,24,25,26,27,28,29,30,31,32:goto c
default:}
if 4<=uint32(l1-875){goto c
}
s: *_i32(a,uint32(b)+288)=q
ax= *_i32(a,uint32(d))
e=Fn19980(m,b+288,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if e==0{goto t
}
aB=Fn17025(m,l0,e,l3,131072)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn19982(m,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=base.B2i32(0<aB)
goto b
k: *_i32(a,uint32(b)+212)=9844351
*_i32(a,uint32(b)+208)=l3
av=Fn17237(m,l0,9265596,b+208)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=base.B2i32(3<av)
goto b
l:p= *_i32(a,uint32(l2)+4)
ar= *_i32(a,uint32(p))
as= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+204)=as
*_i32(a,uint32(b)+200)=ar
*_i32(a,uint32(b)+196)=9844351
*_i32(a,uint32(b)+192)=l3
at=Fn17237(m,l0,8604527,b+192)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=int32(uint32(at^-1)>>31)
goto b
j:o= *_i32(a,uint32(l2)+4)
an= *_i32(a,uint32(o))
ao= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+188)=ao
*_i32(a,uint32(b)+184)=an
*_i32(a,uint32(b)+180)=9844351
*_i32(a,uint32(b)+176)=l3
ap=Fn17237(m,l0,8604527,b+176)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=int32(uint32(ap^-1)>>31)
goto b
i: *_i32(a,uint32(b)+164)=9844351
*_i32(a,uint32(b)+160)=l3
j=0
ac=Fn17237(m,l0,8605332,b+160)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{c=j
goto b
}
k= *_i32(a,uint32(l2)+4)
ae=Fn19064(m,b+288,80,k,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<=0{c=j
goto b
}
ag=Fn19065(m,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
l=Fn19058(m,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if l!=0{goto u
}
*_i32(a,uint32(b)+128)=b+288
al=Fn17237(m,l0,8635152,b+128)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n=al
v:c=int32(uint32(n^-1)>>31)
goto b
h: *_i32(a,uint32(b)+116)=9844351
*_i32(a,uint32(b)+112)=l3
aa=Fn17237(m,l0,9259194,b+112)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=base.B2i32(3<aa)
goto b
g: *_i32(a,uint32(b)+100)=9844351
*_i32(a,uint32(b)+96)=l3
U=Fn17237(m,l0,8605332,b+96)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<0{c=0
goto b
}
i= *_i32(a,uint32(l2)+4)
W= *_i32(a,uint32(i)+8)
X= *_i32(a,uint32(i))
Y=Fn19804(m,l0,W,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto b
f: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l3
O=Fn17237(m,l0,8605332,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{c=0
goto b
}
h= *_i32(a,uint32(l2)+4)
Q= *_i32(a,uint32(h)+8)
R= *_i32(a,uint32(h))
S=Fn19804(m,l0,Q,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=S
goto b
e: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
C=Fn17237(m,l0,8605332,b- -64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<0{c=0
goto b
}
E= *_i32(a,uint32(l2)+4)
F=Fn17005(m,b+288,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<F{goto w
}
g= *_i32(a,uint32(l2)+4)
J= *_i32(a,uint32(g)+8)
K= *_i32(a,uint32(g))
L=Fn19804(m,l0,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=L
goto b
d:x= *_i32(a,uint32(l2)+4)
if x!=0{goto x
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
A=Fn17237(m,l0,9293935,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=base.B2i32(4<A)
goto b
x: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
y=Fn17237(m,l0,9289765,b+32)
a=m.M
z=m.ExcPending
if z==0{c=base.B2i32(3<y)
goto b
}
a:return 0
w:a3= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+48)=a3
H=Fn17237(m,l0,9012999,b+48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=base.B2i32(0<H)
goto b
u: *_i32(a,uint32(b)+148)=l
*_i32(a,uint32(b)+144)=b+288
aj=Fn17237(m,l0,9520668,b+144)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
n=aj
goto v
c:aE= *_i32(a,uint32(d))
aF=Fn17058(m,l0,q,aE,l3,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=base.B2i32(0<aF)
goto b
t:az=Fn17213(m,l0,9825459)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=0
goto b
}
func Fn20207(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ba,bb,bc,e,q,F,b,G,ag,H,c,I,bd,be,bf,bg int32
var ah,bh,bi,bj,ai,bk,bl,bm,aj,bn,bo,bp,ak,bq,br,bs int32
var al,bt,bu,bv,am,bw,bx,by,an,bz,bA,bB,ao,bC,bD,bE int32
var ap,bF,bG,bH,aq,bI,bJ,bK,ar,bL,bM,bN,as,bO,bP,bQ int32
var at,bR,bS,bT,au,bU,bV,bW,av,aw,bX,bY,bZ,J,ax,K int32
var L,r,N,g,O,ay,P,n,Q,b0,b1,b2,az,b3,b4,aA int32
var b5,b6,aB,b7,b8,R,aC,S,T,U,V,W,s,t,X,aD int32
var b9,i,aE,u,ca,aF,aG,aH,cb,aI,cc,cd,v,ce,aJ,cf int32
var cg,ch,aK,Y,aL,aM,Z,h,j,aN,ci,cj,ck,cl,aO,cm int32
var cn,co,aP,cp,cq,cr,aQ,cs,ct,cu,aa,aR,aS,ab,w,x int32
var o,f,k,d,cv,l,aT,cw,aU,ac,cx,aV,cy,cz,y,cA int32
var aW,cB,cC,cD,z,aX,p,aY,cE,aZ,cF,cG,cH,A,a0,a1 int32
var B,cI,a2,a3,a4,C,ad,ae,a5,D,E,cJ,a6,cK,a7,cL int32
var a8,cM,af,a9 int32
var cN,cO int64
ba=m.G0
bb=m.G4
if ba-bb<65536{goto e
}
bc=m.G0
e=bc-16
m.G0=e
if l2==0{goto c
}
if l0!=l1{goto f
}
if(l0|l4)&3!=0{goto g
}
if uint32(l2)<16{f=l0
k=l1
d=l2
goto b
}
h=l0
j=l1
aN=l2
h:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,h,e,l3)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(h))
ck= *_i32(a,uint32(l4))
cl= *_i32(a,uint32(e))
*_i32(a,uint32(j))=ck^cl
*_i32(a,uint32(l4))=cj
aO=4
cm= *_i32(a,uint32(h+aO))
cn= *_i32(a,uint32(l4)+4)
co= *_i32(a,uint32(e)+4)
*_i32(a,uint32(j+aO))=cn^co
*_i32(a,uint32(l4)+4)=cm
aP=8
cp= *_i32(a,uint32(h+aP))
cq= *_i32(a,uint32(l4)+8)
cr= *_i32(a,uint32(e)+8)
*_i32(a,uint32(j+aP))=cq^cr
*_i32(a,uint32(l4)+8)=cp
aQ=12
cs= *_i32(a,uint32(h+aQ))
ct= *_i32(a,uint32(l4)+12)
cu= *_i32(a,uint32(e)+12)
*_i32(a,uint32(j+aQ))=ct^cu
*_i32(a,uint32(l4)+12)=cs
aa=16
aR=j+aa
aS=h+aa
ab=aN-aa
if 15<uint32(ab){h=aS
j=aR
aN=ab
goto h
}
w=aS
x=aR
o=ab
d:if o==0{goto c
}
f=w
k=x
d=o
b:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,f,e,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if d==1{goto i
}
l=0
j:aT=f+l
cw=int32(*_u8(a,uint32(aT)))
aU=k+l
ac=l4+l
cx=int32(*_u8(a,uint32(ac)))
aV=l+e
cy=int32(*_u8(a,uint32(aV)))
cz=cx^cy
*_u8(a,uint32(aU))=uint8(cz)
*_u8(a,uint32(ac))=uint8(cw)
y=1
cA=int32(*_u8(a,uint32(aT+y)))
aW=ac+y
cB=int32(*_u8(a,uint32(aW)))
cC=int32(*_u8(a,uint32(aV+y)))
cD=cB^cC
*_u8(a,uint32(aU+y))=uint8(cD)
*_u8(a,uint32(aW))=uint8(cA)
z=l+2
if d&-2!=z{l=z
goto j
}
aX=z-d
if d&1==0{goto k
}
p=z
aY=aX+17
l:cE=int32(*_u8(a,uint32(f+p)))
aZ=l4+p
cF=int32(*_u8(a,uint32(aZ)))
cG=int32(*_u8(a,uint32(p+e)))
cH=cF^cG
*_u8(a,uint32(k+p))=uint8(cH)
*_u8(a,uint32(aZ))=uint8(cE)
A=aY
m:a0=(A-d)&3
if a0!=0{goto n
}
C=d
o:if 4294967292<uint32(d-A){goto c
}
ad=f
ae=l4
a5=A
p:D=ae+C
E=ad+C
cJ=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(cJ)
a6=1
cK=int32(*_u8(a,uint32(E+a6)))
*_u8(a,uint32(D+a6))=uint8(cK)
a7=2
cL=int32(*_u8(a,uint32(E+a7)))
*_u8(a,uint32(D+a7))=uint8(cL)
a8=3
cM=int32(*_u8(a,uint32(E+a8)))
*_u8(a,uint32(D+a8))=uint8(cM)
af=4
a9=a5-af
if C!=a9{ad=ad+af
ae=ae+af
a5=a9
goto p
}
c:m.G0=e+16
return
e:base.Wasm_trap_unreachable()
for{}
f:if(l1|l4|l0)&3!=0{goto q
}
if uint32(l2)<16{f=l0
k=l1
d=l2
goto b
}
N=l0
O=l1
P=l2
Q=l4
r=N
g=O
ay=P
n=Q
r:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,r,g,l3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(g))
b2= *_i32(a,uint32(n))
*_i32(a,uint32(g))=b1^b2
az=g+4
b3= *_i32(a,uint32(az))
b4= *_i32(a,uint32(n)+4)
*_i32(a,uint32(az))=b3^b4
aA=g+8
b5= *_i32(a,uint32(aA))
b6= *_i32(a,uint32(n)+8)
*_i32(a,uint32(aA))=b5^b6
aB=g+12
b7= *_i32(a,uint32(aB))
b8= *_i32(a,uint32(n)+12)
*_i32(a,uint32(aB))=b7^b8
R=16
aC=g+R
S=r+R
T=ay-R
if 15<uint32(T){N=S
O=aC
P=T
Q=r
r=N
g=O
ay=P
n=Q
goto r
}
U=S
V=aC
W=T
s=S-16
s:if s==l4{w=U
x=V
o=W
goto d
}
cN= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l4)+8)=cN
cO= *_i64(a,uint32(s))
*_i64(a,uint32(l4))=cO
w=U
x=V
o=W
goto d
q:if uint32(l2)<16{f=l0
k=l1
d=l2
goto b
}
F=l0
G=l1
H=l2
I=l4
q=F
b=G
ag=H
c=I
t:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,q,b,l3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(b)))
bf=int32(*_u8(a,uint32(c)))
bg=be^bf
*_u8(a,uint32(b))=uint8(bg)
ah=b+1
bh=int32(*_u8(a,uint32(ah)))
bi=int32(*_u8(a,uint32(c)+1))
bj=bh^bi
*_u8(a,uint32(ah))=uint8(bj)
ai=b+2
bk=int32(*_u8(a,uint32(ai)))
bl=int32(*_u8(a,uint32(c)+2))
bm=bk^bl
*_u8(a,uint32(ai))=uint8(bm)
aj=b+3
bn=int32(*_u8(a,uint32(aj)))
bo=int32(*_u8(a,uint32(c)+3))
bp=bn^bo
*_u8(a,uint32(aj))=uint8(bp)
ak=b+4
bq=int32(*_u8(a,uint32(ak)))
br=int32(*_u8(a,uint32(c)+4))
bs=bq^br
*_u8(a,uint32(ak))=uint8(bs)
al=b+5
bt=int32(*_u8(a,uint32(al)))
bu=int32(*_u8(a,uint32(c)+5))
bv=bt^bu
*_u8(a,uint32(al))=uint8(bv)
am=b+6
bw=int32(*_u8(a,uint32(am)))
bx=int32(*_u8(a,uint32(c)+6))
by=bw^bx
*_u8(a,uint32(am))=uint8(by)
an=b+7
bz=int32(*_u8(a,uint32(an)))
bA=int32(*_u8(a,uint32(c)+7))
bB=bz^bA
*_u8(a,uint32(an))=uint8(bB)
ao=b+8
bC=int32(*_u8(a,uint32(ao)))
bD=int32(*_u8(a,uint32(c)+8))
bE=bC^bD
*_u8(a,uint32(ao))=uint8(bE)
ap=b+9
bF=int32(*_u8(a,uint32(ap)))
bG=int32(*_u8(a,uint32(c)+9))
bH=bF^bG
*_u8(a,uint32(ap))=uint8(bH)
aq=b+10
bI=int32(*_u8(a,uint32(aq)))
bJ=int32(*_u8(a,uint32(c)+10))
bK=bI^bJ
*_u8(a,uint32(aq))=uint8(bK)
ar=b+11
bL=int32(*_u8(a,uint32(ar)))
bM=int32(*_u8(a,uint32(c)+11))
bN=bL^bM
*_u8(a,uint32(ar))=uint8(bN)
as=b+12
bO=int32(*_u8(a,uint32(as)))
bP=int32(*_u8(a,uint32(c)+12))
bQ=bO^bP
*_u8(a,uint32(as))=uint8(bQ)
at=b+13
bR=int32(*_u8(a,uint32(at)))
bS=int32(*_u8(a,uint32(c)+13))
bT=bR^bS
*_u8(a,uint32(at))=uint8(bT)
au=b+14
bU=int32(*_u8(a,uint32(au)))
bV=int32(*_u8(a,uint32(c)+14))
bW=bU^bV
*_u8(a,uint32(au))=uint8(bW)
av=15
aw=b+av
bX=int32(*_u8(a,uint32(aw)))
bY=int32(*_u8(a,uint32(c)+15))
bZ=bX^bY
*_u8(a,uint32(aw))=uint8(bZ)
J=16
ax=b+J
K=q+J
L=ag-J
if uint32(av)<uint32(L){F=K
G=ax
H=L
I=q
q=F
b=G
ag=H
c=I
goto t
}
U=K
V=ax
W=L
s=K-16
goto s
a:return
g:if uint32(l2)<16{f=l0
k=l1
d=l2
goto b
}
t=l0
X=l1
aD=l2
u:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,t,e,l3)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
i= -16
v:aE=t+i
u=16
ca=int32(*_u8(a,uint32(aE+u)))
aF=X+i
aG=l4+i
aH=aG+u
cb=int32(*_u8(a,uint32(aH)))
aI=i+e
cc=int32(*_u8(a,uint32(aI+u)))
cd=cb^cc
*_u8(a,uint32(aF+u))=uint8(cd)
*_u8(a,uint32(aH))=uint8(ca)
v=17
ce=int32(*_u8(a,uint32(aE+v)))
aJ=aG+v
cf=int32(*_u8(a,uint32(aJ)))
cg=int32(*_u8(a,uint32(aI+v)))
ch=cf^cg
*_u8(a,uint32(aF+v))=uint8(ch)
*_u8(a,uint32(aJ))=uint8(ce)
aK=i+2
if aK!=0{i=aK
goto v
}
Y=16
aL=X+Y
aM=t+Y
Z=aD-Y
if 15<uint32(Z){t=aM
X=aL
aD=Z
goto u
}
w=aM
x=aL
o=Z
goto d
k:A=aX+16
goto m
i:p=0
aY=17-d
goto l
n:a1=a0
B=d
w:cI=int32(*_u8(a,uint32(f+B)))
*_u8(a,uint32(l4+B))=uint8(cI)
a2=1
a3=B+a2
a4=a1-a2
if a4!=0{a1=a4
B=a3
goto w
}
C=a3
goto o
}
func Fn20778(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,X,aG,aH,aI,aJ,k,Y,aK,aL,aM,aN,l,b,e,Z int64
var n,aa,aO,aP,aQ,aR,o,f,ab,ac,p,aS,aT,aU,aV,q int64
var aW,aX,aY,aZ,r,g,s,c,h,ad,t,i,ae,u,a0,a1 int64
var a2,a3,af,v,a4,ag,w,a5,ah,x,ai,y,aj,z,a6,a7 int64
var a8,ak,A,a9,al,B,ba,am,C,an,D,ao,E,bb,bc,bd int64
var ap,F,be,aq,G,bf,ar,H,as,I,at,J,bg,bh,bi,au int64
var K,bj,av,L,bk,aw,N,ax,O,ay,P int64
var d,Q,j,az,R,S,T,U,aA,aB,aC,V,aD,aE,aF int32
W= *_i64(a,uint32(l1)+192)
X= *_i64(a,uint32(l1)+144)
aG= *_i64(a,uint32(l1)+184)
aH= *_i64(a,uint32(l1)+104)
aI= *_i64(a,uint32(l1)+64)
aJ= *_i64(a,uint32(l1)+24)
k=X^(aG^(aH^(aI^aJ)))
Y= *_i64(a,uint32(l1))
aK= *_i64(a,uint32(l1)+160)
aL= *_i64(a,uint32(l1)+120)
aM= *_i64(a,uint32(l1)+40)
aN= *_i64(a,uint32(l1)+80)
l=Y^(aK^(aL^(aM^aN)))
b=32
d=1
e=k^(l<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l)>>(uint(b)%64))),d)))
Z=W^e
Q=7
n=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Z)>>(uint(b)%64))),Q))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Z),Q))
aa= *_i64(a,uint32(l1)+96)
aO= *_i64(a,uint32(l1)+176)
aP= *_i64(a,uint32(l1)+136)
aQ= *_i64(a,uint32(l1)+56)
aR= *_i64(a,uint32(l1)+16)
o=aa^(aO^(aP^(aQ^aR)))
f=o<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o)>>(uint(b)%64))),d))^l
ab= *_i64(a,uint32(l1)+48)
ac=f^ab
j=22
p=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64))),j))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ac),j))
aS= *_i64(a,uint32(l1)+152)
aT= *_i64(a,uint32(l1)+112)
aU= *_i64(a,uint32(l1)+72)
aV= *_i64(a,uint32(l1)+32)
q=aS^(aT^(aU^aV))^W
aW= *_i64(a,uint32(l1)+168)
aX= *_i64(a,uint32(l1)+128)
aY= *_i64(a,uint32(l1)+8)
aZ= *_i64(a,uint32(l1)+88)
r=aW^(aX^(aY^aZ))^ab
g=q^(r<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(r)>>(uint(b)%64))),d)))
s=g^Y
c= -1
*_i64(a,uint32(l0)+32)=n^p&(s^c)
h=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k)>>(uint(b)%64))),d))|k<<(uint(b)%64)^r
ad=aa^h
az=21
t=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ad),az))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ad)>>(uint(b)%64))),j))
i=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(q)>>(uint(b)%64))),d))|q<<(uint(b)%64)^o
ae=X^i
R=10
u=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ae),R))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ae)>>(uint(b)%64))),int32(11)))
*_i64(a,uint32(l0)+16)=t^n&(u^c)
*_i64(a,uint32(l0)+8)=u&(t^c)^p
*_i64(a,uint32(l0)+24)=u^s&(n^c)
S=3
a0= *_i64(a,uint32(l2<<(uint(S)%32))+uint32(_consts[89]))
*_i64(a,uint32(l0))=a0^t&(p^c)^s
a1= *_i64(a,uint32(l1)+72)
a2= *_i64(a,uint32(l1)+80)
a3= *_i64(a,uint32(l1)+128)
af=a3^f
v=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(af),j))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64))),int32(23)))
a4= *_i64(a,uint32(l1)+24)
ag=a4^i
T=14
w=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64))),T))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ag),T))
a5= *_i64(a,uint32(l1)+176)
ah=a5^h
U=31
x=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ah),int32(30)))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64))),U))
*_i64(a,uint32(l0)+64)=v^w&(x^c)
ai=a2^g
y=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ai),d))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64))),int32(2)))
*_i64(a,uint32(l0)+56)=y^x&(v^c)
aj=a1^e
z=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64))),R))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aj),R))
*_i64(a,uint32(l0)+48)=v&(y^c)^z
*_i64(a,uint32(l0)+72)=x^z&(w^c)
*_i64(a,uint32(l0)+40)=y&(z^c)^w
a6= *_i64(a,uint32(l1)+152)
a7= *_i64(a,uint32(l1)+104)
a8= *_i64(a,uint32(l1)+160)
ak=a8^g
aA=9
A=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64))),aA))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ak),aA))
a9= *_i64(a,uint32(l1)+56)
al=a9^h
B=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64))),S))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(al),S))
ba= *_i64(a,uint32(l1)+8)
am=ba^f
C=am<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64))),d))
*_i64(a,uint32(l0)+112)=A^B&(C^c)
an=a6^e
aB=4
D=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64))),aB))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(an),aB))
ao=a7^i
aC=13
E=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ao),int32(12)))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64))),aC))
*_i64(a,uint32(l0)+88)=D&(E^c)^B
*_i64(a,uint32(l0)+104)=C&(A^c)^D
*_i64(a,uint32(l0)+96)=A&(D^c)^E
*_i64(a,uint32(l0)+80)=E&(B^c)^C
bb= *_i64(a,uint32(l1)+88)
bc= *_i64(a,uint32(l1)+136)
bd= *_i64(a,uint32(l1)+184)
ap=bd^i
V=28
F=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64))),V))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ap),V))
be= *_i64(a,uint32(l1)+40)
aq=be^g
aD=18
G=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64))),aD))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aq),aD))
bf= *_i64(a,uint32(l1)+32)
ar=bf^e
H=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ar),aC))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64))),T))
*_i64(a,uint32(l0)+152)=F^G&(H^c)
as=bb^f
aE=5
I=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64))),aE))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(as),aE))
at=bc^h
J=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(at),Q))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64))),int32(8)))
*_i64(a,uint32(l0)+136)=I^F&(J^c)
*_i64(a,uint32(l0)+144)=H&(F^c)^J
*_i64(a,uint32(l0)+128)=J&(I^c)^G
*_i64(a,uint32(l0)+120)=I&(G^c)^H
bg= *_i64(a,uint32(l1)+16)
bh= *_i64(a,uint32(l1)+64)
bi= *_i64(a,uint32(l1)+112)
au=bi^e
aF=20
K=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(au),int32(19)))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64))),aF))
bj= *_i64(a,uint32(l1)+168)
av=bj^f
L=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64))),d))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(av),d))
bk= *_i64(a,uint32(l1)+120)
aw=bk^g
N=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aw),aF))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64))),az))
*_i64(a,uint32(l0)+176)=K^L&(N^c)
ax=bh^i
O=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ax),int32(27)))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64))),V))
*_i64(a,uint32(l0)+168)=O^N&(K^c)
ay=bg^h
P=base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64))),U))<<(uint(b)%64)|base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ay),U))
*_i64(a,uint32(l0)+160)=K&(O^c)^P
*_i64(a,uint32(l0)+192)=L^O&(P^c)
*_i64(a,uint32(l0)+184)=P&(L^c)^N
return
}
func Fn21604(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,aH,aI,G,aJ,aK,H,aL,I,aM,aN,J,aO,K,aP,aQ int32
var aR,w,aS,aT,aU,L,x,y,N,O,aV,P,aW,aX,Q,aY int32
var aZ,a0,R,a1,a2,a3,S,a4,a5,a6,T,a7,a8,a9,U,ba int32
var bb,bc,V,bd,W,i,be,z,bf,bg,p,d,X,Y,A,q int32
var Z,aa,j,k,ab,bh,ac,bi,ad,bj,ae,af,ag,r,bk,bl int32
var e,l,s,bm,bn,B,bo,bp,C,bq,br,D,bs,bt,ah,bu int32
var n,o,bv,ai,bw,aj,bx,ak,by,al,bz,am,bA,bB,bC,bD int32
var E,bE,an,bF,f,bG,bH,ao,bI int32
var c,b,t,ap,bJ,aq,u,ar,bK,g,as,at,au,av,F,aw int64
var ax,ay,az,v,bL,bM,aA,aB,aC,aD,aE,aF,aG int64
h=0
aH=Fn21605(m,l0,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{f=h
goto b
}
G= *_i32(a,uint32(l0)+8)
if G==0{goto f
}
I= *_i32(a,uint32(l0)+16)
if I==0{goto g
}
K= *_i32(a,uint32(l0)+56)
if K==0{goto h
}
L=I
x=K
y=G
i:c= *_i64(a,uint32(l0)+24)
if uint64(c)<2{f=h
goto b
}
b= *_i64(a,uint32(l0)+32)
if b==0{f=h
goto b
}
t= *_i64(a,uint32(l0)+40)
if t==0{f=h
goto b
}
if 1<uint64(base.I64_popcnt(c)){f=h
goto b
}
N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0))
ap= *_i64(a,uint32(l0)+48)
aV= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+12)
bJ=base.I64_div_u_s(int64(1073741823),b)
if uint64(bJ)<uint64(t){goto j
}
aq=b<<4
if 63<uint64(aq){goto c
}
if int64(uint64(c)>>(uint(aq)%64))==0{goto c
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9121190,458,8859891)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
R=0
Fn17930(m,6,172,R,R)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
return 0
k:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9121190,170,8464315)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ao=0
Fn17930(m,57,147,ao,ao)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
return 0
b:return f
a:return 0
f:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9121190,197,8877444)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
H=0
Fn17930(m,57,130,H,H)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return 0
g:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121190,202,8877444)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
J=0
Fn17930(m,57,131,J,J)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
return 0
h:Fn17981(m,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(l0)+4)
w=Fn18003(m,aQ,9376522,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l0)+56)=w
if w==0{goto k
}
aT= *_i32(a,uint32(l0)+8)
aU= *_i32(a,uint32(l0)+16)
L=aU
x=w
y=aT
goto i
j:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9121190,447,8859891)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Q=0
Fn17930(m,6,172,Q,Q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
return 0
c:u=b*t<<7
if 2147483648<=uint64(u){goto l
}
ar=c+2
bK=base.I64_div_u_s(int64(144115188075855871),b)
if uint64(bK)<uint64(ar){goto m
}
g=b<<5
as=ar*g<<2
if uint64(as^-1)<uint64(u){goto n
}
at=u+as
au=4294967295
if uint64(au)<=uint64(ap){goto o
}
av=ap
p:if uint64(av)<uint64(at){goto q
}
if l1==0{goto r
}
W=base.I32_wrap_i64(at)
i=Fn18826(m,W,9121190,510)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if i==0{f=h
goto b
}
z=base.I32_wrap_i64(u)
bf=Fn18484(m,y,P,L,aV,1,x,z,i,O,N)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto s
}
t:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9121190,531,8859891)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
E=0
Fn17930(m,6,181,E,E)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
an=E
u:Fn18831(m,i,W,9121190,533)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
f=an
goto b
l:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9121190,476,8859891)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
S=0
Fn17930(m,6,172,S,S)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return 0
m:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9121190,486,8859891)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
T=0
Fn17930(m,6,172,T,T)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
return 0
n:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9121190,493,8859891)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
U=0
Fn17930(m,6,172,U,U)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
return 0
o:av=au
goto p
q:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9121190,502,8859891)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
V=0
Fn17930(m,6,172,V,V)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
return 0
r:return 1
s:p=base.I32_wrap_i64(b)<<7
d=i+z
X=2
Y=base.I32_wrap_i64(g)<<(uint(X)%32)
A=d+Y
q=A+Y
F=0
v:Z=i+base.I32_wrap_i64(F*(b<<7))
aa=base.B2i32(g==0)
if aa==0{goto w
}
ag=q
x:r=ag
ay=1
y:Fn21606(m,r,r+(0-p),b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
az=ay+1
if c!=az{r=r+p
ay=az
goto y
}
Fn21606(m,d,q+base.I32_wrap_i64((c<<5+4294967264)*b)<<(uint(X)%32),b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
v=0
d:if aa==0{goto z
}
Fn21606(m,d,A,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aF=v+1
if aF!=c{v=aF
goto d
}
e:aG=F+1
if aG!=t{F=aG
goto v
}
am=1
bA=Fn18484(m,y,P,i,z,am,x,l2,l1,O,N)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{an=am
goto u
}
goto t
w:j=q
k=Z
aw=g
A:ab=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(j))=ab
bh=int32(*_u8(a,uint32(k+1)))
ac=ab|bh<<8
*_i32(a,uint32(j))=ac
bi=int32(*_u8(a,uint32(k+2)))
ad=bi<<16|ac
*_i32(a,uint32(j))=ad
bj=int32(*_u8(a,uint32(k+3)))
*_i32(a,uint32(j))=bj<<24|ad
ae=4
af=j+ae
ax=aw-1
if ax!=0{j=af
k=k+ae
aw=ax
goto A
}
ag=af
goto x
z:bL=int64(*_u32(a,uint32(d+p+-64)))
bM=base.I64_rem_u_s(bL,c)
e=d
l=q+base.I32_wrap_i64(bM*g)<<2
aA=g
B:s=e+p
bm= *_i32(a,uint32(l))
bn= *_i32(a,uint32(e))
*_i32(a,uint32(s))=bm^bn
B=4
bo= *_i32(a,uint32(l+B))
bp= *_i32(a,uint32(e+B))
*_i32(a,uint32(s+B))=bo^bp
C=8
bq= *_i32(a,uint32(l+C))
br= *_i32(a,uint32(e+C))
*_i32(a,uint32(s+C))=bq^br
D=12
bs= *_i32(a,uint32(l+D))
bt= *_i32(a,uint32(e+D))
*_i32(a,uint32(s+D))=bs^bt
ah=16
aB=aA-4
if aB!=0{e=e+ah
l=l+ah
aA=aB
goto B
}
Fn21606(m,d,A,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aC=v+1
if aC!=c{v=aC
goto d
}
n=d
aD=g
o=Z
C:bv= *_i32(a,uint32(n))
*_i32(a,uint32(o))=bv
ai=4
bw= *_i32(a,uint32(n+ai))
*_i32(a,uint32(o+ai))=bw
aj=8
bx= *_i32(a,uint32(n+aj))
*_i32(a,uint32(o+aj))=bx
ak=12
by= *_i32(a,uint32(n+ak))
*_i32(a,uint32(o+ak))=by
al=16
aE=aD-4
if aE!=0{n=n+al
aD=aE
o=o+al
goto C
}
goto e
goto e
}
func Fn23373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,aN,aO,aP,l,aQ,aR,aS,p,aT,aU,t,Q,R,aV,aW int32
var aX,aY,aZ,n,q,B,a0,a1,S,a2,a3,a4,a5,w,o,T int32
var a6,a7,H,U,I,V,a8,J,b,e,W,a9,ba,C,X,Y int32
var bb,bc,bd,be,bf,bg,Z,aa,ab,bh,bi,bj,bk,x,K,D int32
var bl,ac,ad,ae,af,bm,bn,bo,bp,bq,L,br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,ag,y,ah,ai,bH int32
var bI,bJ,bK,h,bL,bM,N,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,bX,bY,bZ,b0,b1,b2,aj,b3,b4,ak,al,E,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce,cf,am,an,cg,ch,O,F,z,ci int32
var cj,G,ck,cl,cm,c,ao,i,r,ap,A,f,aq,ar,as,at int32
var cn,au,av,co,cp,aw,ax,cq,cr,cs,ct,ay,az,cu,aA,cv int32
var aB,cw,aC,cx,aD,cy,cz,cA,cB,u,v,cC,aE,aF,j,aG int32
var cD,cE,aH,cF,cG,cH,cI,aI,cJ,cK,cL,cM,k,cN,cO,d int32
var s,cP,aJ,aK,cQ,cR,aL,cS,aM,P int64
_,_,_,_=bv,bx,bR,bT
g=0
aN=m.G0
aO=m.G4
if aN-aO<65536{goto q
}
aP=m.G0
l=aP-32
m.G0=l
Fn23372(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if l1==0{d=g
goto c
}
s=0
*_i64(a,uint32(l0)+192)=s
*_i64(a,uint32(l0)+184)=s
*_i64(a,uint32(l0)+216)=s
*_i64(a,uint32(l0)+208)=s
*_i64(a,uint32(l0)+200)=s
*_i64(a,uint32(l0)+176)=s
*_i64(a,uint32(l0)+168)=s
*_i32(a,uint32(l0)+192)=1
aR= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+184)=aR
aS= *_i32(a,uint32(l4))
p=l0+168
aT=Fn23374(m,aS,p)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto i
}
t= *_i32(a,uint32(l4))
Q=int32(*_u16(a,uint32(t)+16))
R=514
if Q&R!=R{goto l
}
aV=int32(*_u8(a,uint32(t)+18))
if aV!=1{goto l
}
aW= *_i32(a,uint32(t)+8)
n=t
q=aW
m: *_i32(a,uint32(l0)+180)=q
B=int32(*_u16(a,uint32(n)+16))
if B&2==0{goto n
}
a0=int32(*_u8(a,uint32(n)+18))
if a0!=1{goto n
}
a1= *_i32(a,uint32(n)+12)
w=a1
o=q
f: *_i32(a,uint32(l0)+188)=w
if o==0{goto r
}
T=Fn23375(m,p,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=int32(*_u8(a,uint32(l0)+203))
if a7!=0{goto j
}
if T<=0{goto j
}
H=T-1
s:U=1
I=H+U
V=int32(*_u8(a,uint32(H+o+U)))
a8=int32(*_u8(a,uint32(V)+uint32(_consts[90])))
if a8!=0{H=I
goto s
}
if V==0{goto i
}
J=o+I
b=0
d:e=J+b
W=int32(*_u8(a,uint32(e)))
switch W-9{case 0,1,2,3,4,23:goto t
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto b
case 38:goto u
default:}
switch W-194{case 0:goto v
default:case 31:goto w
case 32:goto x
case 33:goto y
case 45:goto z
}
b:af=b+I
bm=int32(*_u8(a,uint32(af+o)))
if bm!=0{goto j
}
bn=1
*_u8(a,uint32(l0)+205)=uint8(bn)
if 0<af{goto i
}
j:Fn23377(m,p)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=int32(*_u8(a,uint32(l0)+203))
if bp!=0{d=7
goto c
}
bq= *_i32(a,uint32(l0))
L= *_i32(a,uint32(bq)+8)
if L!=0{goto A
}
B:bB=Fn22877(m,9243949,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(l0))
*_i32(a,uint32(bD)+8)=bB
Fn23372(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(l0))
bG= *_i32(a,uint32(bF)+8)
if bG!=0{goto C
}
ag=7
D:d=ag
c:m.G0=l+32
return d
q:base.Wasm_trap_unreachable()
for{}
a:return 0
i:if l1==3{goto E
}
G=0
*_u8(a,uint32(l0)+20)=uint8(G)
*_i32(a,uint32(l0)+8)=G
*_i32(a,uint32(l0)+16)=1
cR= *_i64(a,uint32(l0)+48)
aL= *_i64(a,uint32(l0)+56)
if uint64(cR)<=uint64(aL+1){goto F
}
cl= *_i32(a,uint32(l0)+44)
cm=36
*_u8(a,uint32(cl+base.I32_wrap_i64(aL)))=uint8(cm)
cS= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=cS+1
c=G
g:ao=0
*_i32(a,uint32(l0)+24)=ao
i=l+28
r= *_i32(a,uint32(p)+4)
if uint32(r)<=uint32(c){goto G
}
A= *_i32(a,uint32(p))
f=A+c
aq=int32(*_u8(a,uint32(f)))
ar=int32(uint32(aq)>>4)
if uint32(aq)<=191{u=ar
v=1
goto h
}
switch ar-12{case 0:goto H
case 1:goto I
case 2:goto J
default:}
ay=c+8
if uint32(r)<=uint32(ay){goto K
}
cu=int32(*_u8(a,uint32(f+1)))
if cu!=0{goto L
}
cv=int32(*_u8(a,uint32(f+2)))
if cv!=0{goto M
}
cw=int32(*_u8(a,uint32(f+3)))
if cw!=0{goto N
}
cx=int32(*_u8(a,uint32(f+4)))
if cx!=0{goto O
}
cy=int32(*_u8(a,uint32(ay+A)))
cz=int32(*_u8(a,uint32(f+6)))
cA=int32(*_u8(a,uint32(f+5)))
cB=int32(*_u8(a,uint32(f+7)))
u=cy|(cz<<16|cA<<24|cB<<8)
v=9
h:aM=base.I64_extend_i32_u(v)+(base.I64_extend_i32_u(u)+base.I64_extend_i32_u(c))
if uint64(base.I64_extend_i32_u(r))<uint64(aM){goto P
}
Q:aE=u
aF=v
R: *_i32(a,uint32(i))=aE
j=aF
e:aG=j+c
cD= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l0)+12)=aG+cD
cE= *_i32(a,uint32(l0)+168)
aH=cE+c
cF=int32(*_u8(a,uint32(aH)))
if uint32(cF&15)<11{d=g
goto c
}
cG=int32(*_u8(a,uint32(l0)+21))
if cG!=0{d=g
goto c
}
*_i32(a,uint32(l0)+8)=aG
cH=int32(*_u8(a,uint32(aH)))
cI=cH&15
*_u8(a,uint32(l0)+20)=uint8(cI)
aI= *_i32(a,uint32(l0)+36)
if aI!=0{goto S
}
cL=Fn22859(m,24)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
k=cL
T:if k==0{goto U
}
P=0
*_i64(a,uint32(k)+8)=P
*_i64(a,uint32(k))=P
*_i64(a,uint32(k)+16)=P
*_i64(a,uint32(l0)+24)=4294967297
*_i32(a,uint32(l0)+32)=k
*_i32(a,uint32(k)+4)=c
cN= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(k)+8)=cN
cO= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(k))=cO
d=g
goto c
l:if Q&1!=0{n=t
q=g
goto m
}
aX=Fn22866(m,t,1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l4))
n=aZ
q=aX
goto m
n:if B&16!=0{goto V
}
if B&1!=0{w=0
o=q
goto f
}
a3=Fn22983(m,n,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(l0)+180)
w=a3
o=a5
goto f
V:S= *_i32(a,uint32(n)+12)
if B&1024==0{w=S
o=q
goto f
}
a2= *_i32(a,uint32(n))
w=a2+S
o=q
goto f
r: *_i64(a,uint32(l0)+8)=0
d=g
goto c
W:x=b+2
X:K=J+x
D=int32(*_u8(a,uint32(K)))
if D!=226{goto Y
}
bl=int32(*_u8(a,uint32(K+1)))
if bl!=128{goto k
}
ac=int32(*_u8(a,uint32(K+2)))
if ac&254==168{goto Z
}
k:x=x+1
goto X
v:bk=int32(*_u8(a,uint32(e+1)))
if bk!=160{goto b
}
b=b+2
goto d
w:bi=int32(*_u8(a,uint32(e+1)))
if bi!=154{goto b
}
bj=int32(*_u8(a,uint32(e+2)))
if bj!=128{goto b
}
b=b+3
goto d
x:bg=int32(*_u8(a,uint32(e+1)))
switch bg-128{case 0:goto aa
case 1:goto ab
default:goto b
}
y:be=int32(*_u8(a,uint32(e+1)))
if be!=128{goto b
}
bf=int32(*_u8(a,uint32(e+2)))
if bf!=128{goto b
}
b=b+3
goto d
z:bc=int32(*_u8(a,uint32(e+1)))
if bc!=187{goto b
}
bd=int32(*_u8(a,uint32(e+2)))
if bd!=191{goto b
}
b=b+3
goto d
u:a9=int32(*_u8(a,uint32(e+1)))
switch a9-42{case 0:goto ac
default:goto b
case 5:goto W
}
t:b=b+1
goto d
ac:ba=int32(*_u8(a,uint32(e+2)))
if ba==0{goto b
}
C=b+4
ad:X=J+C
Y=int32(*_u8(a,uint32(X-1)))
if Y!=47{goto ae
}
bb=int32(*_u8(a,uint32(X-2)))
if bb==42{b=C
goto d
}
af:C=C+1
goto ad
ae:if Y==0{goto b
}
goto af
ab:bh=int32(*_u8(a,uint32(e+2)))
if bh!=159{goto b
}
b=b+3
goto d
aa:Z=int32(*_u8(a,uint32(e+2)))
if 0<=base.I32_extend8_s(Z){goto b
}
aa=Z&255
if 139<=uint32(aa){goto ag
}
ah:b=b+3
goto d
ag:ab=aa-168
if 7<uint32(ab){goto b
}
if int32(1)<<(uint(ab)%32)&131==0{goto b
}
goto ah
o:b=ad+base.B2i32(ae!=0)
goto d
Z:ad=x+2
ae=ac
goto o
Y:if 13<uint32(D){goto k
}
if int32(1)<<(uint(D)%32)&9217==0{goto k
}
ad=x
ae=D
goto o
A:br= *(*int32)(unsafe.Add(a,_consts[91]))
if br!=0{goto ai
}
aj:bz= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bz].(func(*base.Module,int32))(m,L)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto B
ai:bs= *(*int32)(unsafe.Add(a,_consts[93]))
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,L)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=28166848
bw= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=bw-bt
bx=28166884
by= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=by-1
goto aj
C:ag=1
goto D
E:y= *_i32(a,uint32(l4)+4)
if y==0{d=g
goto c
}
ah=int32(*_u16(a,uint32(y)+16))
ai=514
if ah&ai!=ai{goto p
}
bH=int32(*_u8(a,uint32(y)+18))
if bH!=1{goto p
}
bI= *_i32(a,uint32(y)+8)
h=bI
ak:if h==0{d=g
goto c
}
bL=int32(*_u8(a,uint32(h)))
if bL!=36{goto al
}
b3=Fn37997(m,h)
a=m.M
*_i32(a,uint32(l0)+16)=b3&1073741823
b4=int32(*_u8(a,uint32(h)+1))
if b4==0{goto am
}
al=0
E=Fn23378(m,p,al,h+1,al)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if 4294967291<=uint32(E){goto an
}
an= *_i32(a,uint32(l0)+216)
if an!=0{goto ao
}
ch=11
*_u8(a,uint32(l0)+20)=uint8(ch)
O=E
ap: *_i32(a,uint32(l0)+8)=O
F=O
aq:z= *_i32(a,uint32(l0)+16)
if z==0{c=F
goto g
}
cP= *_i64(a,uint32(l0)+48)
aJ= *_i64(a,uint32(l0)+56)
aK=base.I64_extend_i32_u(z)
if uint64(cP)<=uint64(aJ+aK){goto ar
}
if z!=0{goto as
}
at:cQ= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=cQ+aK
c=F
goto g
p:if ah&1!=0{d=g
goto c
}
bJ=Fn22866(m,y,1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
h=bJ
goto ak
al:bM= *_i32(a,uint32(l0))
N= *_i32(a,uint32(bM)+8)
if N!=0{goto au
}
av: *_i32(a,uint32(l)+16)=h
bX=Fn22877(m,9236457,l+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(l0))
*_i32(a,uint32(bZ)+8)=bX
Fn23372(m,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+8)
if b2!=0{goto aw
}
aj=7
ax:d=aj
goto c
au:bN= *(*int32)(unsafe.Add(a,_consts[91]))
if bN!=0{goto ay
}
az:bV= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bV].(func(*base.Module,int32))(m,N)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto av
ay:bO= *(*int32)(unsafe.Add(a,_consts[93]))
bP=m.T0[bO].(func(*base.Module,int32)int32)(m,N)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=28166848
bS= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=bS-bP
bT=28166884
bU= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=bU-1
goto az
aw:aj=1
goto ax
am:ak=0
*_u8(a,uint32(l0)+20)=uint8(ak)
O=ak
goto ap
an:if E== -2{goto aA
}
b7= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(b7)+8)
Fn22860(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l))=h
ca=Fn22877(m,9236457,l)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0))
*_i32(a,uint32(cc)+8)=ca
Fn23372(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(ce)+8)
if cf!=0{goto aB
}
am=7
aC:d=am
goto c
aA:b6=0
*_u8(a,uint32(l0)+20)=uint8(b6)
*_i64(a,uint32(l0)+8)=0
d=g
goto c
aB:am=1
goto aC
ao:cg=12
*_u8(a,uint32(l0)+20)=uint8(cg)
*_i32(a,uint32(l0)+8)=an
F=E
goto aq
ar:Fn23379(m,l0+40,h,z)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
c=F
goto g
as:cj= *_i32(a,uint32(l0)+44)
base.MemoryCopy(m,cj+base.I32_wrap_i64(aJ),h,z)
goto at
F:Fn23379(m,l0+40,9582906,1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
c=G
goto g
G:ap=0
*_i32(a,uint32(i))=ap
j=ap
goto e
J:aw=c+4
if uint32(r)<=uint32(aw){goto aD
}
cq=int32(*_u8(a,uint32(aw+A)))
cr=int32(*_u8(a,uint32(f+2)))
cs=int32(*_u8(a,uint32(f+1)))
ct=int32(*_u8(a,uint32(f+3)))
u=cq|(cr<<16|cs<<24|ct<<8)
v=5
goto h
I:au=c+2
if uint32(r)<=uint32(au){goto aE
}
co=int32(*_u8(a,uint32(au+A)))
cp=int32(*_u8(a,uint32(f+1)))
u=co|cp<<8
v=3
goto h
H:as=c+1
if!(uint32(r)<=uint32(as)){cn=int32(*_u8(a,uint32(as+A)))
u=cn
v=2
goto h
}
at=0
*_i32(a,uint32(i))=at
j=at
goto e
aE:av=0
*_i32(a,uint32(i))=av
j=av
goto e
aD:ax=0
*_i32(a,uint32(i))=ax
j=ax
goto e
K:az=0
*_i32(a,uint32(i))=az
j=az
goto e
L:aA=0
*_i32(a,uint32(i))=aA
j=aA
goto e
M:aB=0
*_i32(a,uint32(i))=aB
j=aB
goto e
N:aC=0
*_i32(a,uint32(i))=aC
j=aC
goto e
O:aD=0
*_i32(a,uint32(i))=aD
j=aD
goto e
P:cC= *_i32(a,uint32(p)+40)
if uint64(base.I64_extend_i32_u(r-cC))<uint64(aM){aE=ao
aF=0
goto R
}
goto Q
S:cJ=Fn22872(m,aI,24)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
k=cJ
goto T
U: *_i32(a,uint32(l0)+32)=0
d=7
goto c
}
func Fn23757(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,ak,al,bB,N,bC,d,am,bD,bE,b,bF,bG,w,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,bQ,an,ao,O,y,bR,P,ap,aq int32
var bS,Q,ar,bT,as,bU,bV,q,at,au,av,aw,ax,ay,az,x int32
var bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,aA,aB,R,z,b6,S int32
var aC,aD,b7,T,aE,b8,aF,b9,ca,r,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,k,cb,A,U,B,l,aP,s,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,h,V,W,X,C,Y,D,aZ,Z,E,aa,ab int32
var a0,a1,a2,F,a3,a4,a5,a6,a7,a8,G,a9,ac,ad,ba,ae int32
var bb,af,cc,cd,bc,t,ce,ag,bd,cf,ah,e,cg,ch,ci,cj int32
var ck,cl,be,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,bf,bg,H int32
var I,n,i,cw,cx,ai,cy,J,bh,cz,aj,f,cA,cB,cC,cD int32
var cE,cF,bi,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,bj,bk,K int32
var u,g,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3 int32
var c4,c5,c6,c7,c8,c9,c,da,bl,db,dc,dd,de,bm,df,dg int32
var bn,dh,di,bo,bp,o,dj,bq,dk,br,j int32
var L,dl,bs,bt,dm,bu,bv,bw,bx,dn,by,bz,bA,v,do,dp int64
var dq,dr,ds,dt int64
_,_=c3,c5
p=0
ak= *_i32(a,uint32(l0)+20)
if ak==p{goto E
}
N= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(N))
d= *_i32(a,uint32(bC))
*_i32(a,uint32(l0)+20)=ak-1
am= *_i32(a,uint32(N)+60)
if am==0{goto s
}
bD= *_i32(a,uint32(l1)+40)
if bD&512==0{goto s
}
bE=int32(*_u8(a,uint32(l1)+16))
b=am
F:bF=int32(*_u8(a,uint32(b)+16))
if bF!=bE{goto l
}
bG=int32(*_u8(a,uint32(b)+41))
if bG&2==0{goto l
}
w=0
bH=int32(*_i16(a,uint32(b)+20))
bI=int32(*_i16(a,uint32(l1)+20))
if bH<=bI{goto t
}
bJ=int32(*_i16(a,uint32(b)+22))
bK=int32(*_i16(a,uint32(l1)+22))
if bJ<=bK{goto t
}
at=0
G:if at!=0{goto H
}
x=0
bW=int32(*_i16(a,uint32(l1)+20))
bX=int32(*_i16(a,uint32(b)+20))
if bW<=bX{goto u
}
bY=int32(*_i16(a,uint32(l1)+22))
bZ=int32(*_i16(a,uint32(b)+22))
if bY<=bZ{goto u
}
aG=0
I:if aG==0{goto l
}
aH=int32(*_i16(a,uint32(b)+20))
aI=int32(*_i16(a,uint32(l1)+20))
if aI<aH{goto J
}
aJ=aI
K: *_u16(a,uint32(l1)+20)=uint16(aJ)
aK=int32(*_i16(a,uint32(l1)+22))
aL=int32(*_i16(a,uint32(b)+22))
if aL<aK{goto L
}
aM=aL+1
M:aN=aM
N: *_u16(a,uint32(l1)+22)=uint16(aN)
l:aO= *_i32(a,uint32(b)+56)
if aO!=0{b=aO
goto F
}
s:k= *_i32(a,uint32(l0)+12)
if k!=0{goto O
}
ag=N+60
bd= *_i32(a,uint32(ag))
if bd==0{H=ag
goto g
}
cf=int32(*_u8(a,uint32(l1)+16))
ah=ag
e=bd
P:cg=int32(*_u8(a,uint32(e)+16))
if cg!=cf{goto c
}
ch=int32(*_u8(a,uint32(e)+17))
ci=int32(*_u8(a,uint32(l1)+17))
if ch!=ci{goto c
}
cj=int32(*_u8(a,uint32(e)+41))
if cj&64==0{goto m
}
ck=int32(*_u16(a,uint32(l1)+46))
if ck!=0{goto m
}
cl= *_i32(a,uint32(l1)+40)
be=513
if cl&be!=be{goto m
}
bt= *_i64(a,uint32(l1))
dm= *_i64(a,uint32(e))
if bt&dm==bt{H=ah
goto g
}
m:bu= *_i64(a,uint32(l1))
bv= *_i64(a,uint32(e))
bw=bu&bv
if bw!=bv{goto h
}
cm=int32(*_i16(a,uint32(e)+18))
cn=int32(*_i16(a,uint32(l1)+18))
if cn<cm{goto h
}
co=int32(*_i16(a,uint32(e)+20))
cp=int32(*_i16(a,uint32(l1)+20))
if cp<co{goto h
}
cq=int32(*_i16(a,uint32(e)+22))
cr=int32(*_i16(a,uint32(l1)+22))
if cr<cq{goto h
}
I=0
Q:if I==0{goto R
}
n= *_i32(a,uint32(I))
if n==0{goto S
}
cy= *_i32(a,uint32(n)+56)
if cy==0{c=n
goto i
}
J=n+56
T:bh= *_i32(a,uint32(J))
if bh==0{K=J
goto j
}
cz=int32(*_u8(a,uint32(l1)+16))
aj=J
f=bh
U:cA=int32(*_u8(a,uint32(f)+16))
if cA!=cz{goto d
}
cB=int32(*_u8(a,uint32(f)+17))
cC=int32(*_u8(a,uint32(l1)+17))
if cB!=cC{goto d
}
cD=int32(*_u8(a,uint32(f)+41))
if cD&64==0{goto n
}
cE=int32(*_u16(a,uint32(l1)+46))
if cE!=0{goto n
}
cF= *_i32(a,uint32(l1)+40)
bi=513
if cF&bi!=bi{goto n
}
bx= *_i64(a,uint32(l1))
dn= *_i64(a,uint32(f))
if bx&dn==bx{K=aj
goto j
}
n:by= *_i64(a,uint32(l1))
bz= *_i64(a,uint32(f))
bA=by&bz
if bA!=bz{goto k
}
cG=int32(*_i16(a,uint32(f)+18))
cH=int32(*_i16(a,uint32(l1)+18))
if cH<cG{goto k
}
cI=int32(*_i16(a,uint32(f)+20))
cJ=int32(*_i16(a,uint32(l1)+20))
if cJ<cI{goto k
}
cK=int32(*_i16(a,uint32(f)+22))
cL=int32(*_i16(a,uint32(l1)+22))
if cL<cK{goto k
}
u=0
V:if u==0{c=n
goto i
}
g= *_i32(a,uint32(u))
if g==0{c=n
goto i
}
cQ= *_i32(a,uint32(g)+56)
*_i32(a,uint32(u))=cQ
Fn23714(m,d,g)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
cS= *_i32(a,uint32(d)+356)
if uint32(cS)<=uint32(g){goto v
}
cT= *_i32(a,uint32(d)+348)
if uint32(cT)<=uint32(g){goto W
}
cV= *_i32(a,uint32(d)+352)
if uint32(g)<uint32(cV){goto v
}
cW= *_i32(a,uint32(d)+336)
*_i32(a,uint32(g))=cW
*_i32(a,uint32(d)+336)=g
o:c9= *_i32(a,uint32(u))
if c9!=0{J=u
goto T
}
c=n
i:Fn23761(m,d,c)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
bl=int32(*_u16(a,uint32(l1)+44))
db=int32(*_u16(a,uint32(c)+48))
if uint32(bl)<=uint32(db){goto w
}
dc=Fn23741(m,d,c,bl)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
if dc==0{goto w
}
v=0
*_i64(a,uint32(c)+40)=v
*_i64(a,uint32(c)+32)=v
*_i64(a,uint32(c)+24)=v
*_i64(a,uint32(c)+16)=v
*_i64(a,uint32(c)+8)=v
*_i64(a,uint32(c))=v
o=7
p:dj=int32(*_u8(a,uint32(c)+41))
if dj&4!=0{j=o
goto a
}
bq= *_i32(a,uint32(c)+32)
if bq==0{j=o
goto a
}
dk=int32(*_u16(a,uint32(bq)+55))
br=3
if dk&br!=br{j=o
goto a
}
*_i32(a,uint32(c)+32)=0
j=o
a:return j
E:al= *_i32(a,uint32(l0)+12)
if al==0{j=101
goto a
}
bB=0
*_u16(a,uint32(al))=uint16(bB)
return 101
t:bL=int32(*_u16(a,uint32(b)+24))
bM=int32(*_u16(a,uint32(l1)+24))
if uint32(bM)<=uint32(bL){goto q
}
bN= *_i32(a,uint32(b)+32)
bO= *_i32(a,uint32(l1)+32)
if bN!=bO{goto q
}
bP=int32(*_u16(a,uint32(b)+46))
if bP!=0{goto q
}
bQ=int32(*_u16(a,uint32(l1)+46))
if bQ==0{goto x
}
q:an=int32(*_u16(a,uint32(l1)+46))
ao=int32(*_u16(a,uint32(b)+46))
if uint32(ao)<uint32(an){q=w
goto e
}
O=int32(*_u16(a,uint32(b)+44))
y=int32(*_u16(a,uint32(l1)+44))
if y-an<=O-ao{q=w
goto e
}
if O!=0{goto X
}
Y:bU=int32(*_u8(a,uint32(b)+40))
if bU&64==0{goto x
}
bV=int32(*_u8(a,uint32(l1)+40))
if bV&64==0{q=w
goto e
}
x:q=1
e:at=q
goto G
X:bR= *_i32(a,uint32(b)+52)
P=O
Z:ap=P-1
aq= *_i32(a,uint32(bR+ap<<2))
if aq==0{goto y
}
if y==0{q=w
goto e
}
bS= *_i32(a,uint32(l1)+52)
Q=bS+(y<<2-4)
ar=y+1
aa:bT= *_i32(a,uint32(Q))
if bT==aq{goto y
}
as=ar-1
if 2<=as{Q=Q-4
ar=as
goto aa
}
q=w
goto e
y:if 1<P{P=ap
goto Z
}
goto Y
H:au=int32(*_i16(a,uint32(b)+20))
av=int32(*_i16(a,uint32(l1)+20))
if au<av{goto ab
}
aw=av
ac: *_u16(a,uint32(l1)+20)=uint16(aw)
ax=int32(*_i16(a,uint32(l1)+22))
ay=int32(*_i16(a,uint32(b)+22))
if ax<ay{goto ad
}
az=ay-1
ae:aN=az
goto N
ab:aw=au
goto ac
ad:az=ax
goto ae
u:b0=int32(*_u16(a,uint32(l1)+24))
b1=int32(*_u16(a,uint32(b)+24))
if uint32(b1)<=uint32(b0){goto r
}
b2= *_i32(a,uint32(l1)+32)
b3= *_i32(a,uint32(b)+32)
if b2!=b3{goto r
}
b4=int32(*_u16(a,uint32(l1)+46))
if b4!=0{goto r
}
b5=int32(*_u16(a,uint32(b)+46))
if b5==0{goto z
}
r:aA=int32(*_u16(a,uint32(b)+46))
aB=int32(*_u16(a,uint32(l1)+46))
if uint32(aB)<uint32(aA){r=x
goto f
}
R=int32(*_u16(a,uint32(l1)+44))
z=int32(*_u16(a,uint32(b)+44))
if z-aA<=R-aB{r=x
goto f
}
if R!=0{goto af
}
ag:b9=int32(*_u8(a,uint32(l1)+40))
if b9&64==0{goto z
}
ca=int32(*_u8(a,uint32(b)+40))
if ca&64==0{r=x
goto f
}
z:r=1
f:aG=r
goto I
af:b6= *_i32(a,uint32(l1)+52)
S=R
ah:aC=S-1
aD= *_i32(a,uint32(b6+aC<<2))
if aD==0{goto A
}
if z==0{r=x
goto f
}
b7= *_i32(a,uint32(b)+52)
T=b7+(z<<2-4)
aE=z+1
ai:b8= *_i32(a,uint32(T))
if b8==aD{goto A
}
aF=aE-1
if 2<=aF{T=T-4
aE=aF
goto ai
}
r=x
goto f
A:if 1<S{S=aC
goto ah
}
goto ag
J:aJ=aH
goto K
L:aM=aK
goto M
O:cb=int32(*_u16(a,uint32(l1)+44))
if cb==0{j=p
goto a
}
A=k+8
U=int32(*_i16(a,uint32(l1)+22))
B=int32(*_i16(a,uint32(l1)+20))
L= *_i64(a,uint32(l1))
l=int32(*_u16(a,uint32(k)))
if l==0{goto B
}
aP=l
s=A
aj:aQ=int32(*_i16(a,uint32(s+8)))
if aQ<B{goto C
}
dl= *_i64(a,uint32(s))
if dl&L!=L{goto C
}
t=s
D: *_u16(a,uint32(t)+8)=uint16(B)
*_i64(a,uint32(t))=L
ce=int32(*_i16(a,uint32(t)+10))
if ce<=U{j=p
goto a
}
*_u16(a,uint32(t)+10)=uint16(U)
return 0
B:cd=l+1
*_u16(a,uint32(k))=uint16(cd)
bc=A+l<<4
*_u16(a,uint32(bc)+10)=uint16(U)
t=bc
goto D
ak:if uint32(l)<3{goto B
}
aS=1
aT=l-aS
aU=3
aV=aT&aU
aW=int32(*_u16(a,uint32(k)+16))
if uint32(aU)<=uint32((l-2)&65535){goto al
}
a4=A
a5=aW
a6=aS
am:a7=a4
a8=a5
G=k+a6<<4+8
a9=aV
an:ac=base.I32_extend16_s(a8)
ad=int32(*_i16(a,uint32(G+8)))
if ac<ad{goto ao
}
ba=ad
ap:if ad<ac{goto aq
}
ae=a7
ar:bb=a9-1
if bb!=0{a7=ae
a8=ba
G=G+16
a9=bb
goto an
}
af=ae
as:cc=int32(*_i16(a,uint32(af)+8))
if B<cc{t=af
goto D
}
j=p
goto a
C:if aQ<=B{goto at
}
au:aR=aP-1
if aR&65535!=0{aP=aR
s=s+16
goto aj
}
goto ak
at:bs= *_i64(a,uint32(s))
if bs&L==bs{j=p
goto a
}
goto au
al:aX=A
aY=aW
h=k
V=p
av:W=base.I32_extend16_s(aY)
X=int32(*_i16(a,uint32(h+32)))
if W<X{goto aw
}
C=X
ax:Y=int32(*_i16(a,uint32(h+48)))
if C<Y{goto ay
}
D=Y
az:aZ=h- -64
Z=int32(*_i16(a,uint32(aZ)))
if D<Z{goto aA
}
E=Z
aB:aa=int32(*_i16(a,uint32(h+80)))
if E<aa{goto aC
}
ab=aa
aD:if X<W{goto aE
}
a0=aX
aF:if Y<C{goto aG
}
a1=a0
aH:if Z<D{goto aI
}
a2=a1
aJ:if aa<E{goto aK
}
F=a2
aL:a3=V+4
if aT&-4!=a3{aX=F
aY=ab
h=aZ
V=a3
goto av
}
if aV==0{af=F
goto as
}
a4=F
a5=ab
a6=V+5
goto am
aw:C=W
goto ax
ay:D=C
goto az
aA:E=D
goto aB
aC:ab=E
goto aD
aE:a0=h+24
goto aF
aG:a1=h+40
goto aH
aI:a2=h+56
goto aJ
aK:F=h+72
goto aL
ao:ba=ac
goto ap
aq:ae=G
goto ar
g:I=H
goto Q
aM:H=bf
goto g
c:bf=e+56
bg= *_i32(a,uint32(e)+56)
if bg!=0{ah=bf
e=bg
goto P
}
goto aM
h:if bu!=bw{goto c
}
cs=int32(*_i16(a,uint32(e)+20))
ct=int32(*_i16(a,uint32(l1)+20))
if cs<ct{goto c
}
cu=int32(*_i16(a,uint32(e)+22))
cv=int32(*_i16(a,uint32(l1)+22))
if cv<=cu{H=ah
goto g
}
goto c
R:return 0
S:i=Fn22872(m,d,72)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
*_i32(a,uint32(I))=i
if i==0{goto aN
}
cx=3
*_u16(a,uint32(i)+48)=uint16(cx)
ai=0
*_u16(a,uint32(i)+44)=uint16(ai)
*_i32(a,uint32(i)+56)=ai
*_i32(a,uint32(i)+40)=ai
*_i32(a,uint32(i)+52)=i+60
c=i
goto i
b:return 0
aN:return 7
j:u=K
goto V
aO:K=bj
goto j
d:bj=f+56
bk= *_i32(a,uint32(f)+56)
if bk!=0{aj=bj
f=bk
goto U
}
goto aO
k:if by!=bA{goto d
}
cM=int32(*_i16(a,uint32(f)+20))
cN=int32(*_i16(a,uint32(l1)+20))
if cM<cN{goto d
}
cO=int32(*_i16(a,uint32(f)+22))
cP=int32(*_i16(a,uint32(l1)+22))
if cP<=cO{K=aj
goto j
}
goto d
v:cX= *_i32(a,uint32(d)+528)
if cX!=0{goto aP
}
cZ= *(*int32)(unsafe.Add(a,_consts[91]))
if cZ!=0{goto aQ
}
aR:c7= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[c7].(func(*base.Module,int32))(m,g)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
goto o
W:cU= *_i32(a,uint32(d)+344)
*_i32(a,uint32(g))=cU
*_i32(a,uint32(d)+344)=g
goto o
aP:Fn22852(m,d,g)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
goto o
aQ:c0= *(*int32)(unsafe.Add(a,_consts[93]))
c1=m.T0[c0].(func(*base.Module,int32)int32)(m,g)
a=m.M
c2=m.ExcPending
if c2!=0{goto b
}
c3=28166848
c4= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=c4-c1
c5=28166884
c6= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=c6-1
goto aR
w:do= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(c)+40)=do
dp= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(c)+32)=dp
dq= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+24)=dq
dr= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+16)=dr
ds= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+8)=ds
dt= *_i64(a,uint32(l1))
*_i64(a,uint32(c))=dt
de=int32(*_u16(a,uint32(c)+44))
bm=de<<2
if bm!=0{goto aS
}
aT:bn= *_i32(a,uint32(l1)+40)
if bn&1024!=0{goto aU
}
bo=0
if bn&16384==bo{o=bo
goto p
}
bp=0
*_i32(a,uint32(l1)+32)=bp
o=bp
goto p
aS:df= *_i32(a,uint32(c)+52)
dg= *_i32(a,uint32(l1)+52)
base.MemoryCopy(m,df,dg,bm)
goto aT
aU:dh=int32(*_u8(a,uint32(l1)+28))
di=dh&254
*_u8(a,uint32(l1)+28)=uint8(di)
o=0
goto p
}
func Fn23867(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,am,an,ao,b,ap,c,N,k,O,P,aq,ar,as,at,l int32
var n,Q,R,au,av,aw,ax,g,ay,S,p,T,q,U,x,az int32
var aA,y,aB,aC,z,V,A,aD,aE,W,aF,X,h,aG,r,aH int32
var Y,aI,aJ,aK,B,aL,aM,C,Z,D,s,aa,aN,aO,t,E int32
var ab,u,F,ac,aP,aQ,ad,aR,aS,aT,aU,G,ae,aV,aW,aX int32
var v,aY,e,H,af,aZ,I,a0,J,a1,ag,a2,a3,a4,f,ah int32
var a5,ai,a6,a7,w,aj,d,ak,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,i,bp,bq,br,bs,al,K int32
var bt,j,bu,bv int32
var L,bw int64
_,_,_,_,_=aL,aV,a2,bj,bl
o=0
am=m.G0
an=m.G4
if am-an<65536{goto u
}
ao=m.G0
b=ao-336
m.G0=b
ap= *_i32(a,uint32(l0))
c= *_i32(a,uint32(ap)+20)
N=0
k= *_i32(a,uint32(l2))
if k==N{l=N
goto e
}
O=int32(*_u16(a,uint32(k)+16))
P=514
if O&P!=P{goto n
}
aq=int32(*_u8(a,uint32(k)+18))
if aq!=1{goto n
}
ar= *_i32(a,uint32(k)+8)
l=ar
e:n= *_i32(a,uint32(l2)+4)
if n==0{g=o
goto f
}
Q=int32(*_u16(a,uint32(n)+16))
R=514
if Q&R!=R{goto o
}
au=int32(*_u8(a,uint32(n)+18))
if au!=1{goto o
}
av= *_i32(a,uint32(n)+8)
g=av
f:ay= *_i32(a,uint32(c)+364)
S=0
*_i32(a,uint32(c)+364)=S
p= *_i32(a,uint32(c)+20)
if p<=S{goto g
}
T= *_i32(a,uint32(c)+16)
if p!=1{goto v
}
V=o
w:A= *_i32(a,uint32(T+V<<4)+4)
if A==0{goto g
}
aD= *_i32(a,uint32(A)+4)
aE= *_i32(a,uint32(A))
*_i32(a,uint32(aD)+4)=aE
g:if l==0{goto p
}
if g==0{goto p
}
W=Fn23854(m,b+52,l,c,g,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if W==0{goto x
}
i=W
y:if i!=1{goto q
}
bw= *_i64(a,uint32(c)+32)
if bw&268435457!=1{goto q
}
bp= *_i32(a,uint32(l2)+4)
Fn23002(m,l0,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
h:Fn23861(m,b+52)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
p: *_i32(a,uint32(c)+364)=ay
m.G0=b+336
return
u:base.Wasm_trap_unreachable()
for{}
n:if O&1!=0{l=0
goto e
}
as=Fn22866(m,k,1)
a=m.M
at=m.ExcPending
if at==0{l=as
goto e
}
a:return
o:if Q&1!=0{g=o
goto f
}
aw=Fn22866(m,n,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g=aw
goto f
v:q=T+20
U=o
z:x= *_i32(a,uint32(q-16))
if x!=0{goto A
}
B:y= *_i32(a,uint32(q))
if y!=0{goto C
}
D:z=U+2
if p&2147483646!=z{q=q+32
U=z
goto z
}
if p&1==0{goto g
}
V=z
goto w
A:az= *_i32(a,uint32(x)+4)
aA= *_i32(a,uint32(x))
*_i32(a,uint32(az)+4)=aA
goto B
C:aB= *_i32(a,uint32(y)+4)
aC= *_i32(a,uint32(y))
*_i32(a,uint32(aB)+4)=aC
goto D
x:L=0
*_i64(a,uint32(b)+32)=L
*_i64(a,uint32(b)+40)=L
X=0
*_i32(a,uint32(b)+48)=X
*_i64(a,uint32(b)+16)=L
*_i32(a,uint32(b)+24)=X
*_i32(a,uint32(b)+12)=15681
*_i32(a,uint32(b)+8)=15685
*_i32(a,uint32(b)+28)=b+32
*_i32(a,uint32(b)+4)=b+52
h= *_i32(a,uint32(b)+300)
if h!=0{goto E
}
t= *_i32(a,uint32(b)+304)
if t!=0{goto F
}
ad=Fn23857(m,b+52)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ad!=0{w=ad
goto r
}
aS= *_i32(a,uint32(b)+308)
Fn23858(m,b+4,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b:ai=0
a6=Fn23859(m,l0,b+32,g,ai,ai)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w=a6
r:aj= *_i32(a,uint32(b)+32)
if aj!=0{goto G
}
H:if w==0{goto h
}
i=w
goto y
i:aY=int32(*_i16(a,uint32(v)+34))
if aY<=0{goto b
}
e=v
H=8
af=0
I:aZ= *_i32(a,uint32(e)+4)
I=int32(*_u16(a,uint32(aZ+H)))
if I==0{f=e
goto c
}
a0=int32(*_u8(a,uint32(e)+43))
if a0!=0{f=e
goto c
}
J= *_i32(a,uint32(e)+52)
if J==0{f=e
goto c
}
a1= *_i32(a,uint32(J))
if a1<I{f=e
goto c
}
ag= *_i32(a,uint32(J+I<<4-8))
if ag==0{f=e
goto c
}
a2=Fn23462(m,b+4,ag)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+300)
f=a4
c:ah=af+1
a5=int32(*_i16(a,uint32(f)+34))
if ah<a5{e=f
H=H+12
af=ah
goto I
}
goto b
j:aX= *_i32(a,uint32(b)+300)
v=aX
goto i
E:aG=int32(*_u8(a,uint32(h)+43))
if aG==2{goto J
}
C= *_i32(a,uint32(h)+16)
if C==0{v=h
goto i
}
Z= *_i32(a,uint32(C))
if Z<=0{v=h
goto i
}
D=C+8
s=Z
K:aa= *_i32(a,uint32(D))
if aa!=0{goto L
}
if s<2{goto j
}
M:D=D+16
s=s-1
goto K
J:r= *_i32(a,uint32(h)+44)
aH= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=aH& -2097153
Y=0
*_i32(a,uint32(b)+64)=Y
Fn23517(m,b+52,r,Y)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+64)
aK=int32(*_u8(a,uint32(c)+87))
if aK!=0{goto N
}
B=aJ
O:if B!=0{w=B
goto r
}
aL=Fn23505(m,b+4,r)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
N:B=7
goto O
L:aN=Fn23462(m,b+4,aa)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto j
}
if 1<s{goto M
}
goto j
k:ae= *_i32(a,uint32(G)+36)
if ae==0{goto b
}
aV=Fn23462(m,b+4,ae)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
l:aU= *_i32(a,uint32(b)+304)
G=aU
goto k
F:E= *_i32(a,uint32(t)+40)
if E==0{G=t
goto k
}
ab= *_i32(a,uint32(E))
if ab<=0{G=t
goto k
}
u=ab
F=E+8
P:ac= *_i32(a,uint32(F))
if ac!=0{goto Q
}
if u<2{goto l
}
R:u=u-1
F=F+16
goto P
Q:aP=Fn23462(m,b+4,ac)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto l
}
if 1<u{goto R
}
goto l
G:d=aj
S:ak= *_i32(a,uint32(d)+12)
if c==0{goto s
}
a8= *_i32(a,uint32(c)+356)
if uint32(a8)<=uint32(d){goto t
}
a9= *_i32(a,uint32(c)+348)
if uint32(a9)<=uint32(d){goto T
}
bb= *_i32(a,uint32(c)+352)
if uint32(d)<uint32(bb){goto t
}
bc= *_i32(a,uint32(c)+336)
*_i32(a,uint32(d))=bc
*_i32(a,uint32(c)+336)=d
m:if ak!=0{d=ak
goto S
}
goto H
s:bf= *(*int32)(unsafe.Add(a,_consts[91]))
if bf!=0{goto U
}
V:bn= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bn].(func(*base.Module,int32))(m,d)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto m
t:bd= *_i32(a,uint32(c)+528)
if bd==0{goto s
}
Fn22852(m,c,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto m
T:ba= *_i32(a,uint32(c)+344)
*_i32(a,uint32(d))=ba
*_i32(a,uint32(c)+344)=d
goto m
U:bg= *(*int32)(unsafe.Add(a,_consts[93]))
bh=m.T0[bg].(func(*base.Module,int32)int32)(m,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=28166848
bk= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=bk-bh
bl=28166884
bm= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=bm-1
goto V
q: *_i32(a,uint32(l0)+20)=i
br= *_i32(a,uint32(l0))
bs=int32(*_u8(a,uint32(br)+16))
if bs&1==0{goto h
}
switch i-100{case 0:goto W
case 1:goto X
default:}
if i==516{j=9269090
goto d
}
al=8646069
K=i&255
if 28<uint32(K){j=al
goto d
}
if int32(1)<<(uint(K)%32)&21037060!=0{j=al
goto d
}
bt= *_i32(a,uint32(K<<2)+uint32(_consts[96]))
j=bt
d:Fn22991(m,l0,j,-1,1,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto h
X:j=8953956
goto d
W:j=8953370
goto d
}
func Fn25932(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aI,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn int32
var co,cp,cq,h,cr,p,cs,ct,F,ab,ac,cu,cv,aJ,cw,G int32
var i,cx,q,cy,cz,H,ad,ae,cA,cB,aK,cC,I,j,cD,r int32
var cE,cF,J,af,ag,cG,cH,aL,cI,K,cJ,ah,aM,cK,aN,cL int32
var aO,cM,cN,aP,aQ,cO,L,cP,aR,aS,s,aT,cQ,cR,cS,cT int32
var aU,aV,cU,aW,aX,cV,aY,k,cW,aZ,cX,t,cY,cZ,N,ai int32
var aj,c0,c1,a0,c2,O,a1,c3,c4,c5,a2,c6,c7,c8,l,y int32
var ak,al,a3,am,an,c9,a4,a5,ao,a6,a7,a8,a9,da,ba,ap int32
var bb,db,bc,dc,bd,u,dd,de,be,z,aq,ar,bf,bg,as,df int32
var bh,dg,bi,n,bj,bk,bl,bm,dh,A,bn,B,bo,bp,at,di int32
var bq,au,dj,dk,dl,dm,dn,P,Q,R,br,av,C,bs,bt,bu int32
var bv,w,D,E,bw,bx,aw,ax,by,bz,S,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,ay,az,bL,bM,bN,x,bO,c,e,do int32
var dp,bP,bQ,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC int32
var dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS int32
var dT,dU,dV,bR,aA,dW,o,dX,v,dY,dZ,T,aB,aC,d0,d1 int32
var bS,d2,U,V,W,d3,d4,d5,d6,b,d7,bT,g,d8,d9,ea int32
var eb,bU,bV,bW,ec,ed,ee,X,bX,ef,eg,eh,ei,ej,ek,el int32
var bY,em,aD,bZ,en,b0,eo,ep,eq,er,d,es,et,eu,Y,b1 int32
var ev,ew,ex,ey,ez,eA,eB,b2,eC,aE,b3,eD,b4,eE,eF,eG int32
var b5,eH,f,Z,eI int32
var aF,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,b6,eT,b7,eU,aa int64
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa int64
var fb,fc,b8,aG,aH int64
aI=0
b9=m.G0
ca=m.G4
if b9-ca<65536{goto z
}
cb=m.G0
m.G0=cb-32
cc= *_i32(a,uint32(l0)+12)
if cc!=0{goto A
}
B:ch= *_i32(a,uint32(l0)+60)
if ch!=0{goto C
}
D:eJ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=eJ
*_i32(a,uint32(l0)+60)=0
*_i64(a,uint32(l0)+52)=0
eK= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=eK
eL= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=eL
cj= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=cj
ck=int32(*_u16(a,uint32(l1)+76))
*_u16(a,uint32(l0)+76)=uint16(ck)
cl=int32(*_u16(a,uint32(l1)+78))
*_u16(a,uint32(l0)+78)=uint16(cl)
cm=int32(*_u16(a,uint32(l1)+80))
*_u16(a,uint32(l0)+80)=uint16(cm)
cn= *_i32(a,uint32(l1)+82)
*_i32(a,uint32(l0)+82)=cn
co= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=co
eM= *_i64(a,uint32(l1)+92)
*_i64(a,uint32(l0)+92)=eM
eN= *_i64(a,uint32(l1)+100)
*_i64(a,uint32(l0)+100)=eN
eO= *_i64(a,uint32(l1)+108)
*_i64(a,uint32(l0)+108)=eO
eP= *_i64(a,uint32(l1)+116)
*_i64(a,uint32(l0)+116)=eP
eQ= *_i64(a,uint32(l1)+124)
*_i64(a,uint32(l0)+124)=eQ
cp=int32(*_u8(a,uint32(l1)+132))
*_u8(a,uint32(l0)+132)=uint8(cp)
cq=int32(*_u8(a,uint32(l1)+133))
*_u8(a,uint32(l0)+133)=uint8(cq)
h=l0+68
cr= *_i32(a,uint32(l1)+68)
p= *_i32(a,uint32(l1)+72)
if p!=0{goto E
}
cw= *_i32(a,uint32(h))
Fn38023(m,cw)
a=m.M
*_i64(a,uint32(h))=0
F:G=0
j:if G!=0{f=G
goto a
}
i=l0+136
cx= *_i32(a,uint32(l1)+136)
q= *_i32(a,uint32(l1)+140)
if q!=0{goto G
}
cC= *_i32(a,uint32(i))
Fn38023(m,cC)
a=m.M
*_i64(a,uint32(i))=0
H:I=0
k:if I!=0{f=I
goto a
}
j=l0+144
cD= *_i32(a,uint32(l1)+144)
r= *_i32(a,uint32(l1)+148)
if r!=0{goto I
}
cI= *_i32(a,uint32(j))
Fn38023(m,cI)
a=m.M
*_i64(a,uint32(j))=0
J:K=0
l:if K!=0{f=K
goto a
}
cJ= *_i32(a,uint32(l0)+156)
if cJ!=0{goto K
}
L:cN= *_i32(a,uint32(l0)+152)
Fn38023(m,cN)
a=m.M
*_i64(a,uint32(l0)+152)=0
aP= *_i32(a,uint32(l1)+156)
if aP==0{goto m
}
aQ=aP*28
if aQ==0{goto M
}
cO=Fn38022(m,aQ)
a=m.M
L=cO
N: *_i32(a,uint32(l0)+152)=L
if L==0{goto O
}
cP= *_i32(a,uint32(l1)+156)
aR=cP*28
if aR!=0{goto P
}
Q:aS= *_i32(a,uint32(l1)+156)
*_i32(a,uint32(l0)+156)=aS
if aS==0{goto m
}
s=0
aT=aI
R:cQ= *_i32(a,uint32(l0)+152)
cR= *_i32(a,uint32(l1)+152)
cS= *_i32(a,uint32(cR+s))
*_i32(a,uint32(cQ+s))=cS
cT= *_i32(a,uint32(l0)+152)
aU=cT+s
aV=12
cU= *_i32(a,uint32(l1)+152)
aW=cU+s
eR= *_i64(a,uint32(aW+aV))
*_i64(a,uint32(aU+aV))=eR
aX=4
eS= *_i64(a,uint32(aW+aX))
*_i64(a,uint32(aU+aX))=eS
cV= *_i32(a,uint32(l0)+152)
aY=20
k=cV+s+aY
cW= *_i32(a,uint32(l1)+152)
aZ=cW+s
cX= *_i32(a,uint32(aZ+aY))
t= *_i32(a,uint32(aZ+24))
if t!=0{goto S
}
c2= *_i32(a,uint32(k))
Fn38023(m,c2)
a=m.M
*_i64(a,uint32(k))=0
T:O=0
n:if O!=0{f=O
goto a
}
a1=aT+1
c3= *_i32(a,uint32(l1)+156)
if uint32(a1)<uint32(c3){s=s+28
aT=a1
goto R
}
m:if l2&1==0{goto o
}
c4= *_i32(a,uint32(l1)+24)
if c4==0{goto o
}
c5= *_i32(a,uint32(l1)+12)
if c5!=4{goto U
}
V:c8=m.G0
l=c8-16
m.G0=l
y=24
ak= *_i32(a,uint32(l0))
if ak==0{u=y
goto c
}
al= *_i32(a,uint32(l0)+4)
if al==0{u=y
goto c
}
a3= *_i32(a,uint32(l0)+8)
if uint32(a3-17)<4294967280{u=y
goto c
}
am=base.B2i32(8<uint32(a3))
if am&base.B2i32(ak<0)!=0{u=y
goto c
}
an=ak<<(uint(am)%32)
c9=base.I32_div_u_s(int32(2147483647),an)
if uint32(c9)<uint32(al){u=y
goto c
}
a4= *_i32(a,uint32(l0)+12)
if a4==0{goto f
}
a5=0
*_i32(a,uint32(l)+12)=a5
*_i32(a,uint32(l)+8)=a5
ao=1
switch a4-2{case 0:a7=ao
a8=l+12
goto p
case 1:a6=ao
goto q
case 2:goto W
default:a9=ao
}
X: *_i32(a,uint32(l0)+48)=1
da= *_i32(a,uint32(l0)+24)
if da==0{goto Y
}
Z:if a9==0{goto f
}
b6=int64(*_i32(a,uint32(l)+12))
eT=int64(*_u32(a,uint32(l0)))
ap=base.I32_wrap_i64(int64(uint64(b6+eT)>>(uint(b6)%64)))<<(uint(am)%32)
b7=int64(*_i32(a,uint32(l)+8))
eU=int64(*_u32(a,uint32(l0)+4))
bb=ap*base.I32_wrap_i64(int64(uint64(b7+eU)>>(uint(b7)%64)))
db= *_i32(a,uint32(l0)+28)
if db==0{goto aa
}
ab:dc= *_i32(a,uint32(l0)+32)
if dc!=0{goto f
}
bd=Fn25953(m,bb)
a=m.M
*_i32(a,uint32(l0)+32)=bd
if bd==0{goto g
}
*_i32(a,uint32(l0)+44)=ap
f:u=0
c:m.G0=l+16
if u!=0{f=u
goto a
}
o:if l2&2==0{goto r
}
dd= *_i32(a,uint32(l1)+52)
if dd==0{goto r
}
de=m.G0
be=de-16
m.G0=be
z=24
aq= *_i32(a,uint32(l0))
if aq==0{n=z
goto b
}
ar= *_i32(a,uint32(l0)+4)
if ar==0{n=z
goto b
}
bf= *_i32(a,uint32(l0)+8)
if uint32(bf-17)<4294967280{n=z
goto b
}
bg=base.B2i32(8<uint32(bf))
if bg&base.B2i32(aq<0)!=0{n=z
goto b
}
as=aq<<(uint(bg)%32)
df=base.I32_div_u_s(int32(2147483647),as)
if uint32(df)<uint32(ar){n=z
goto b
}
bh=0
*_i32(a,uint32(l0)+60)=1
dg= *_i32(a,uint32(l0)+52)
if dg!=0{n=bh
goto b
}
bi=Fn25953(m,as*ar)
a=m.M
*_i32(a,uint32(l0)+52)=bi
if bi==0{goto ac
}
*_i32(a,uint32(l0)+56)=as
n=bh
b:m.G0=be+16
if n!=0{f=n
goto a
}
r:bj=0
bk=36
bl=24
bm=56
dh= *_i32(a,uint32(l1)+8)
A=bj
ad:if A==3{goto ae
}
bn=l2^1
af:if bn&1!=0{goto d
}
switch A{case 0:goto ag
default:case 3:goto ah
}
B=0
bo= *_i32(a,uint32(l1)+12)
switch bo-2{case 0,1:goto ai
case 2:P=B
Q=B
goto h
default:at=B
}
aj:di= *_i32(a,uint32(l1))
bq=int32(uint32(di+at)>>(uint(at)%32))
switch bo-3{case 0:goto ak
case 1:P=B
Q=bq
goto h
default:au=B
}
al:dj= *_i32(a,uint32(l1)+4)
P=int32(uint32(dj+au)>>(uint(au)%32))
Q=bq
h:R=A<<2
br= *_i32(a,uint32(l1+bl+R))
if br==0{goto d
}
av=br
C=P
bs=Q
bt=R+(l1+bk)
bu=R+(l0+bk)
bv=R+(l0+bl)
am:if C==0{goto d
}
w=bs<<(uint(base.B2i32(8<uint32(dh)))%32)
D= *_i32(a,uint32(bt))
E= *_i32(a,uint32(bu))
bw=C&3
bx= *_i32(a,uint32(bv))
if 4<=uint32(C){goto an
}
bJ=av
bK=bx
ao:ay=bJ
az=bK
bL=bw
ap:if w!=0{goto aq
}
ar:bM=bL-1
if bM!=0{ay=ay+D
az=az+E
bL=bM
goto ap
}
d:bN=A+1
if bN!=4{A=bN
goto ad
}
as:x= *_i32(a,uint32(l0)+160)
bO= *_i32(a,uint32(l1)+160)
if bO!=0{goto at
}
if x==0{goto e
}
d= *_i32(a,uint32(x))
if d!=0{goto au
}
av:b5=x+144
eH= *_i32(a,uint32(b5))
Fn38023(m,eH)
a=m.M
*_i64(a,uint32(b5))=0
Fn38023(m,x)
a=m.M
*_i32(a,uint32(l0)+160)=0
e:f=0
a:Z=f
i:eI=m.G0
m.G0=eI+32
return Z
z:base.Wasm_trap_unreachable()
for{}
A:cd= *_i32(a,uint32(l0)+48)
if cd!=0{goto aw
}
ax: *_i32(a,uint32(l0)+48)=0
aF=0
*_i64(a,uint32(l0)+40)=aF
*_i64(a,uint32(l0)+32)=aF
*_i64(a,uint32(l0)+24)=aF
goto B
aw:ce= *_i32(a,uint32(l0)+24)
Fn38023(m,ce)
a=m.M
cf= *_i32(a,uint32(l0)+28)
Fn38023(m,cf)
a=m.M
cg= *_i32(a,uint32(l0)+32)
Fn38023(m,cg)
a=m.M
goto ax
C:ci= *_i32(a,uint32(l0)+52)
Fn38023(m,ci)
a=m.M
goto D
E:cs= *_i32(a,uint32(h)+4)
if p==cs{goto ay
}
F=Fn25953(m,p)
a=m.M
if F==0{goto az
}
ab= *_i32(a,uint32(h)+4)
if ab==0{goto s
}
if uint32(ab)<uint32(p){goto aA
}
ac=p
aB:if ac==0{goto s
}
cu= *_i32(a,uint32(h))
base.MemoryCopy(m,F,cu,ac)
s:cv= *_i32(a,uint32(h))
Fn38023(m,cv)
a=m.M
*_i32(a,uint32(h)+4)=p
*_i32(a,uint32(h))=F
aJ=F
aC:if p==0{goto F
}
base.MemoryCopy(m,aJ,cr,p)
G=0
goto j
ay:ct= *_i32(a,uint32(h))
aJ=ct
goto aC
az:G=26
goto j
aA:ac=ab
goto aB
G:cy= *_i32(a,uint32(i)+4)
if q==cy{goto aD
}
H=Fn25953(m,q)
a=m.M
if H==0{goto aE
}
ad= *_i32(a,uint32(i)+4)
if ad==0{goto t
}
if uint32(ad)<uint32(q){goto aF
}
ae=q
aG:if ae==0{goto t
}
cA= *_i32(a,uint32(i))
base.MemoryCopy(m,H,cA,ae)
t:cB= *_i32(a,uint32(i))
Fn38023(m,cB)
a=m.M
*_i32(a,uint32(i)+4)=q
*_i32(a,uint32(i))=H
aK=H
aH:if q==0{goto H
}
base.MemoryCopy(m,aK,cx,q)
I=0
goto k
aD:cz= *_i32(a,uint32(i))
aK=cz
goto aH
aE:I=26
goto k
aF:ae=ad
goto aG
I:cE= *_i32(a,uint32(j)+4)
if r==cE{goto aI
}
J=Fn25953(m,r)
a=m.M
if J==0{goto aJ
}
af= *_i32(a,uint32(j)+4)
if af==0{goto u
}
if uint32(af)<uint32(r){goto aK
}
ag=r
aL:if ag==0{goto u
}
cG= *_i32(a,uint32(j))
base.MemoryCopy(m,J,cG,ag)
u:cH= *_i32(a,uint32(j))
Fn38023(m,cH)
a=m.M
*_i32(a,uint32(j)+4)=r
*_i32(a,uint32(j))=J
aL=J
aM:if r==0{goto J
}
base.MemoryCopy(m,aL,cD,r)
K=0
goto l
aI:cF= *_i32(a,uint32(j))
aL=cF
goto aM
aJ:K=26
goto l
aK:ag=af
goto aL
K:ah=20
aM=aI
aN:cK= *_i32(a,uint32(l0)+152)
aN=cK+ah
cL= *_i32(a,uint32(aN))
Fn38023(m,cL)
a=m.M
*_i64(a,uint32(aN))=0
aO=aM+1
cM= *_i32(a,uint32(l0)+156)
if uint32(aO)<uint32(cM){ah=ah+28
aM=aO
goto aN
}
goto L
M:L=0
goto N
O:Z=26
goto i
P:base.MemoryFill(m,L,int32(0),aR)
goto Q
S:cY= *_i32(a,uint32(k)+4)
if t==cY{goto aO
}
N=Fn25953(m,t)
a=m.M
if N==0{goto aP
}
ai= *_i32(a,uint32(k)+4)
if ai==0{goto v
}
if uint32(ai)<uint32(t){goto aQ
}
aj=t
aR:if aj==0{goto v
}
c0= *_i32(a,uint32(k))
base.MemoryCopy(m,N,c0,aj)
v:c1= *_i32(a,uint32(k))
Fn38023(m,c1)
a=m.M
*_i32(a,uint32(k)+4)=t
*_i32(a,uint32(k))=N
a0=N
aS:if t==0{goto T
}
base.MemoryCopy(m,a0,cX,t)
O=0
goto n
aO:cZ= *_i32(a,uint32(k))
a0=cZ
goto aS
aP:O=26
goto n
aQ:aj=ai
goto aR
U:a2=24
c6= *_i32(a,uint32(l1)+28)
if c6==0{f=a2
goto a
}
c7= *_i32(a,uint32(l1)+32)
if c7==0{f=a2
goto a
}
goto V
g:u=26
goto c
p: *_i32(a,uint32(a8))=1
a9=a7
goto X
q: *_i32(a,uint32(l)+12)=1
a7=a6
a8=l+8
goto p
W:a6=0
goto q
Y:ba=Fn25953(m,an*al)
a=m.M
*_i32(a,uint32(l0)+24)=ba
if ba==0{goto g
}
*_i32(a,uint32(l0)+36)=an
goto Z
aa:bc=Fn25953(m,bb)
a=m.M
*_i32(a,uint32(l0)+28)=bc
if bc==0{goto g
}
*_i32(a,uint32(l0)+40)=ap
goto ab
ac:n=26
goto b
ae:bn=base.B2i32(l2&2==bj)
goto af
ag:dm= *_i32(a,uint32(l1)+4)
dn= *_i32(a,uint32(l1))
P=dm
Q=dn
goto h
aT:dk= *_i32(a,uint32(l1)+4)
dl= *_i32(a,uint32(l1))
av=bp
C=dk
bs=dl
bt=l1+bm
bu=l0+bm
bv=l0+52
goto am
ai:at=1
goto aj
ah:bp= *_i32(a,uint32(l1)+52)
if bp!=0{goto aT
}
goto as
ak:au=1
goto al
an:aw=av
ax=bx
by=C& -4
aU:bz=0
S=base.B2i32(w==bz)
if S==bz{goto aV
}
aW:bA=aw+D
bB=ax+E
if S==0{goto aX
}
aY:bC=bA+D
bD=bB+E
if S==0{goto aZ
}
a0:bE=bC+D
bF=bD+E
if S==0{goto a1
}
a2:bG=bF+E
bH=bE+D
bI=by-4
if bI!=0{aw=bH
ax=bG
by=bI
goto aU
}
if bw==0{goto d
}
bJ=bH
bK=bG
goto ao
aV:base.MemoryCopy(m,ax,aw,w)
goto aW
aX:base.MemoryCopy(m,bB,bA,w)
goto aY
aZ:base.MemoryCopy(m,bD,bC,w)
goto a0
a1:base.MemoryCopy(m,bF,bE,w)
goto a2
aq:base.MemoryCopy(m,az,ay,w)
goto ar
at:if x==0{goto a3
}
bP=x
bQ=bO
a4:eV= *_i64(a,uint32(bQ)+4)
*_i64(a,uint32(bP)+4)=eV
dq= *_i32(a,uint32(l0)+160)
dr= *_i32(a,uint32(l1)+160)
eW= *_i64(a,uint32(dr)+28)
*_i64(a,uint32(dq)+28)=eW
ds= *_i32(a,uint32(l0)+160)
dt= *_i32(a,uint32(l1)+160)
eX= *_i64(a,uint32(dt)+52)
*_i64(a,uint32(ds)+52)=eX
du= *_i32(a,uint32(l0)+160)
dv= *_i32(a,uint32(l1)+160)
eY= *_i64(a,uint32(dv)+76)
*_i64(a,uint32(du)+76)=eY
dw= *_i32(a,uint32(l0)+160)
dx= *_i32(a,uint32(l1)+160)
eZ= *_i64(a,uint32(dx)+100)
*_i64(a,uint32(dw)+100)=eZ
dy= *_i32(a,uint32(l0)+160)
dz= *_i32(a,uint32(l1)+160)
e0= *_i64(a,uint32(dz)+12)
*_i64(a,uint32(dy)+12)=e0
dA= *_i32(a,uint32(l0)+160)
dB= *_i32(a,uint32(l1)+160)
e1= *_i64(a,uint32(dB)+36)
*_i64(a,uint32(dA)+36)=e1
dC= *_i32(a,uint32(l0)+160)
dD= *_i32(a,uint32(l1)+160)
e2= *_i64(a,uint32(dD)+60)
*_i64(a,uint32(dC)+60)=e2
dE= *_i32(a,uint32(l0)+160)
dF= *_i32(a,uint32(l1)+160)
e3= *_i64(a,uint32(dF)+84)
*_i64(a,uint32(dE)+84)=e3
dG= *_i32(a,uint32(l0)+160)
dH= *_i32(a,uint32(l1)+160)
e4= *_i64(a,uint32(dH)+108)
*_i64(a,uint32(dG)+108)=e4
dI= *_i32(a,uint32(l0)+160)
dJ= *_i32(a,uint32(l1)+160)
e5= *_i64(a,uint32(dJ)+20)
*_i64(a,uint32(dI)+20)=e5
dK= *_i32(a,uint32(l0)+160)
dL= *_i32(a,uint32(l1)+160)
e6= *_i64(a,uint32(dL)+44)
*_i64(a,uint32(dK)+44)=e6
dM= *_i32(a,uint32(l0)+160)
dN= *_i32(a,uint32(l1)+160)
e7= *_i64(a,uint32(dN)+68)
*_i64(a,uint32(dM)+68)=e7
dO= *_i32(a,uint32(l0)+160)
dP= *_i32(a,uint32(l1)+160)
e8= *_i64(a,uint32(dP)+92)
*_i64(a,uint32(dO)+92)=e8
dQ= *_i32(a,uint32(l0)+160)
dR= *_i32(a,uint32(l1)+160)
e9= *_i64(a,uint32(dR)+116)
*_i64(a,uint32(dQ)+116)=e9
dS= *_i32(a,uint32(l0)+160)
dT= *_i32(a,uint32(l1)+160)
fa= *_i64(a,uint32(dT)+124)
*_i64(a,uint32(dS)+124)=fa
dU= *_i32(a,uint32(l0)+160)
dV= *_i32(a,uint32(l1)+160)
fb= *_i64(a,uint32(dV)+132)
*_i64(a,uint32(dU)+132)=fb
bR= *_i32(a,uint32(l0)+160)
aA= *_i32(a,uint32(l1)+160)
dW= *_i32(a,uint32(aA)+140)
*_i32(a,uint32(bR)+140)=dW
o=bR+144
dX= *_i32(a,uint32(aA)+144)
v= *_i32(a,uint32(aA)+148)
if v!=0{goto a5
}
d2= *_i32(a,uint32(o))
Fn38023(m,d2)
a=m.M
*_i64(a,uint32(o))=0
a6:U=0
w:if U!=0{f=U
goto a
}
V= *_i32(a,uint32(l0)+160)
W= *_i32(a,uint32(l1)+160)
d3=int32(*_u16(a,uint32(W)+152))
*_u16(a,uint32(V)+152)=uint16(d3)
d4= *_i32(a,uint32(W)+154)
*_i32(a,uint32(V)+154)=d4
fc= *_i64(a,uint32(W)+164)
*_i64(a,uint32(V)+164)=fc
d5= *_i32(a,uint32(W)+172)
*_i32(a,uint32(V)+172)=d5
d6= *_i32(a,uint32(l0)+160)
b= *_i32(a,uint32(d6))
d7= *_i32(a,uint32(l1)+160)
bT= *_i32(a,uint32(d7))
if bT!=0{goto a7
}
if b==0{goto e
}
ec=m.G0
ed=m.G4
if ec-ed<65536{goto a8
}
ee=m.G0
m.G0=ee-32
X= *_i32(a,uint32(b)+160)
if X!=0{goto a9
}
ba:ef= *_i32(a,uint32(b)+12)
if ef!=0{goto bb
}
bc:ek= *_i32(a,uint32(b)+60)
if ek!=0{goto bd
}
be:bY=0
*_i32(a,uint32(b)+60)=bY
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
em= *_i32(a,uint32(b)+156)
if em!=0{goto bf
}
bg:ep= *_i32(a,uint32(b)+152)
Fn38023(m,ep)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
eq=m.G0
m.G0=eq+32
er= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(er))=0
goto e
a3:c=Fn25953(m,176)
a=m.M
if c!=0{goto bh
}
bi: *_i32(a,uint32(l0)+160)=c
if c==0{goto bj
}
dp= *_i32(a,uint32(l1)+160)
bP=c
bQ=dp
goto a4
bh:base.MemoryFill(m,c,int32(0),int32(176))
e=1
*_i32(a,uint32(c)+160)=e
do=2
*_u16(a,uint32(c)+156)=uint16(do)
*_i32(a,uint32(c)+152)=131074
*_i32(a,uint32(c)+104)=e
*_i32(a,uint32(c)+80)=e
*_i32(a,uint32(c)+56)=e
*_i32(a,uint32(c)+32)=e
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+112)=e
*_i32(a,uint32(c)+88)=e
aa=4294967297
*_i64(a,uint32(c)+60)=aa
*_i32(a,uint32(c)+40)=e
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+136)=aa
*_i32(a,uint32(c)+128)=e
*_i32(a,uint32(c)+120)=e
*_i32(a,uint32(c)+96)=e
*_i64(a,uint32(c)+68)=aa
*_i64(a,uint32(c)+48)=aa
*_i32(a,uint32(c)+24)=e
goto bi
bj:Z=26
goto i
a5:dY= *_i32(a,uint32(o)+4)
if v==dY{goto bk
}
T=Fn25953(m,v)
a=m.M
if T==0{goto bl
}
aB= *_i32(a,uint32(o)+4)
if aB==0{goto x
}
if uint32(aB)<uint32(v){goto bm
}
aC=v
bn:if aC==0{goto x
}
d0= *_i32(a,uint32(o))
base.MemoryCopy(m,T,d0,aC)
x:d1= *_i32(a,uint32(o))
Fn38023(m,d1)
a=m.M
*_i32(a,uint32(o)+4)=v
*_i32(a,uint32(o))=T
bS=T
bo:if v==0{goto a6
}
base.MemoryCopy(m,bS,dX,v)
U=0
goto w
bk:dZ= *_i32(a,uint32(o))
bS=dZ
goto bo
bl:U=26
goto w
bm:aC=aB
goto bn
a7:if b==0{goto bp
}
bU=b
bV=bT
bq:bW=Fn25932(m,bU,bV,l2)
a=m.M
if bW==0{goto e
}
f=bW
goto a
bp:g=Fn25953(m,164)
a=m.M
if g!=0{goto br
}
bs:d9= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(d9))=g
if g==0{goto bt
}
ea= *_i32(a,uint32(l1)+160)
eb= *_i32(a,uint32(ea))
bU=g
bV=eb
goto bq
br:base.MemoryFill(m,g+20,int32(0),int32(144))
d8=2
*_u16(a,uint32(g)+80)=uint16(d8)
*_i32(a,uint32(g)+76)=131074
*_i32(a,uint32(g)+16)=1
b8=0
*_i64(a,uint32(g))=b8
*_i64(a,uint32(g)+8)=b8
goto bs
bt:Z=26
goto i
a8:base.Wasm_trap_unreachable()
for{}
a9:bX= *_i32(a,uint32(X))
if bX!=0{goto bu
}
bv:Fn25955(m,X+144)
a=m.M
Fn38023(m,X)
a=m.M
goto ba
bu:Fn25935(m,bX)
a=m.M
goto bv
bb:eg= *_i32(a,uint32(b)+48)
if eg!=0{goto bw
}
bx: *_i32(a,uint32(b)+48)=0
aG=0
*_i64(a,uint32(b)+40)=aG
*_i64(a,uint32(b)+32)=aG
*_i64(a,uint32(b)+24)=aG
goto bc
bw:eh= *_i32(a,uint32(b)+24)
Fn38023(m,eh)
a=m.M
ei= *_i32(a,uint32(b)+28)
Fn38023(m,ei)
a=m.M
ej= *_i32(a,uint32(b)+32)
Fn38023(m,ej)
a=m.M
goto bx
bd:el= *_i32(a,uint32(b)+52)
Fn38023(m,el)
a=m.M
goto be
bf:aD=20
bZ=bY
by:en= *_i32(a,uint32(b)+152)
Fn25955(m,en+aD)
a=m.M
b0=bZ+1
eo= *_i32(a,uint32(b)+156)
if uint32(b0)<uint32(eo){aD=aD+28
bZ=b0
goto by
}
goto bg
au:es=m.G0
et=m.G4
if es-et<65536{goto bz
}
eu=m.G0
m.G0=eu-32
Y= *_i32(a,uint32(d)+160)
if Y!=0{goto bA
}
bB:ev= *_i32(a,uint32(d)+12)
if ev!=0{goto bC
}
bD:eA= *_i32(a,uint32(d)+60)
if eA!=0{goto bE
}
bF:b2=0
*_i32(a,uint32(d)+60)=b2
*_i64(a,uint32(d)+52)=0
Fn25955(m,d+68)
a=m.M
Fn25955(m,d+136)
a=m.M
Fn25955(m,d+144)
a=m.M
eC= *_i32(a,uint32(d)+156)
if eC!=0{goto bG
}
y:eF= *_i32(a,uint32(d)+152)
Fn38023(m,eF)
a=m.M
*_i64(a,uint32(d)+152)=0
Fn38023(m,d)
a=m.M
eG=m.G0
m.G0=eG+32
goto av
bz:base.Wasm_trap_unreachable()
for{}
bA:b1= *_i32(a,uint32(Y))
if b1!=0{goto bH
}
bI:Fn25955(m,Y+144)
a=m.M
Fn38023(m,Y)
a=m.M
goto bB
bH:Fn25935(m,b1)
a=m.M
goto bI
bC:ew= *_i32(a,uint32(d)+48)
if ew!=0{goto bJ
}
bK: *_i32(a,uint32(d)+48)=0
aH=0
*_i64(a,uint32(d)+40)=aH
*_i64(a,uint32(d)+32)=aH
*_i64(a,uint32(d)+24)=aH
goto bD
bJ:ex= *_i32(a,uint32(d)+24)
Fn38023(m,ex)
a=m.M
ey= *_i32(a,uint32(d)+28)
Fn38023(m,ey)
a=m.M
ez= *_i32(a,uint32(d)+32)
Fn38023(m,ez)
a=m.M
goto bK
bE:eB= *_i32(a,uint32(d)+52)
Fn38023(m,eB)
a=m.M
goto bF
bG:aE=20
b3=b2
bL:eD= *_i32(a,uint32(d)+152)
Fn25955(m,eD+aE)
a=m.M
b4=b3+1
eE= *_i32(a,uint32(d)+156)
if uint32(b4)<uint32(eE){aE=aE+28
b3=b4
goto bL
}
goto y
goto y
}
func Fn27598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32){a:=m.M
var bb,d,bc,bd,r,am,an,ao,e,s,t,u,v,f,w,be int32
var bf,bg,x,ap,aq,ar,y,z,A,B,g,C,bh,bi,bj,as int32
var at,bk,au,av,D,aw,ax,E,ay,az,aA,bl,aB,aC,F,aD int32
var aE,aF,b,c,aG,G,aH,H,aI,aJ,aK,i,I,J,K,L int32
var N,bm,O,bn,aL,aM,aN,P,aO,aP,j,Q,R,k,S,bo int32
var aQ,bp,bq,aR,aS,aT,T,aU,aV,l,U,V,n,W,br,aW int32
var bs,bt,aX,h,aY,bu,X,Y,aZ,a0,a1,Z,aa,a2,a3,o int32
var ab,ac,ad,bv,a4,a5,ae,a6,af,ag,bw,a7,bx,ah,a8,a9 int32
var p,ba,q,ai,aj,ak,al int32
bb=m.G0
d=bb-128
m.G0=d
bc= *_i32(a,uint32(l0)+uint32(_consts[97]))
bd=int32(*_u8(a,uint32(bc)+140))
if bd&8!=0{goto h
}
x=0
if x<l1{goto i
}
ap=x
j:aq=0
if aq<l2{goto k
}
ar=aq
l:y=l3
z=l5
A=l7
B=x
m:if base.B2i32(B==ap)==0{goto n
}
o:if l14==0{goto a
}
as= *_i32(a,uint32(l0)+uint32(_consts[98]))
if 0<=as{goto p
}
bk=int32(*_u8(a,uint32(l10)+uint32(_consts[101])))
au=1
av= *_i32(a,uint32(l0+l9*1336+248))
D=bk-(l12<<2+(au<<(uint(av)%32)>>(uint(au)%32)-as)>>(uint(av)%32))
if D<l1{goto q
}
aw=l1
r:ax=0
if ax<=D{goto s
}
E=ax
t:ay= *_i32(a,uint32(l0)+uint32(_consts[99]))
if 0<=ay{b=E
c=l2
goto u
}
az=E
aA=ay
v:bl=int32(*_u8(a,uint32(l10)+uint32(_consts[100])))
aB=1
aC= *_i32(a,uint32(l0+l9*1336+244))
F=bl-(l11<<2+(aB<<(uint(aC)%32)>>(uint(aB)%32)-aA)>>(uint(aC)%32))
if F<l2{goto w
}
aD=l2
x:aE=0
if aE<=F{goto y
}
aF=aE
z:b=az
c=aF
u:if base.B2i32(l2<=c)&base.B2i32(l1<=b)!=0{goto a
}
aG=0
G=base.B2i32(b==aG)|base.B2i32(c==aG)
if uint32(l13)<=9{goto A
}
if int32(1)<<(uint(l13)%32)&22016!=0{goto B
}
if l2==c{goto b
}
base.MemoryFill(m,d,int32(0),int32(128))
if G!=0{goto C
}
aT=0
if aT<b{goto D
}
T=aT
E:aU=0
if aU<c{goto F
}
aV=aU
G:l=0
U=l3
H:if l==T{aX=T
goto c
}
V=aV
n=0
W=U
I:if V!=0{goto J
}
if n<0{goto K
}
aW=2
L:bs=base.I32_div_s(c,aW)
bt=base.I32_div_s(bs+n,c)
*_u16(a,uint32(d+l<<1))=uint16(bt)
l=l+1
U=U+l4<<1
goto H
h:r=0
if r<l1{goto M
}
am=r
N:an=0
if an<l2{goto O
}
ao=an
P:e=1
s=l3
t=l7<<(uint(e)%32)
u=l5<<(uint(e)%32)
v=r
Q:if base.B2i32(v==am)==0{goto R
}
goto o
M:am=l1
goto N
O:ao=l2
goto P
R:f=0
w=ao
S:if w==0{s=s+l4<<(uint(e)%32)
t=t+l8<<(uint(e)%32)
u=l6<<(uint(e)%32)+u
v=v+1
goto Q
}
be=int32(*_u16(a,uint32(f+u)))
bf=int32(*_u16(a,uint32(f+t)))
bg=be-bf
*_u16(a,uint32(f+s))=uint16(bg)
f=f+2
w=w-1
goto S
i:ap=l1
goto j
k:ar=l2
goto l
n:g=0
C=y
T:if base.B2i32(g==ar)!=0{y=y+l4<<1
z=z+l6
A=A+l8
B=B+1
goto m
}
bh=int32(*_u8(a,uint32(g+z)))
bi=int32(*_u8(a,uint32(g+A)))
bj=bh-bi
*_u16(a,uint32(C))=uint16(bj)
g=g+1
C=C+2
goto T
a:m.G0=d+128
return
p:at= *_i32(a,uint32(l0)+uint32(_consts[99]))
if 0<=at{goto a
}
az=l1
aA=at
goto v
q:aw=D
goto r
s:E=aw
goto t
w:aD=F
goto x
y:aF=aD
goto z
d:a8=0
if a8<l1{goto U
}
a9=a8
V:p=aH
W:if p==a9{goto X
}
ak=l2-c
al=l3+c<<1+l4*p<<1
Y:if ak!=0{goto Z
}
p=p+1
goto W
e:bx=base.I32_div_s(i+a7,O)
ah=bx
goto d
aa:bw=base.I32_div_s(O,int32(-2))
a7=bw
goto e
A:aH=0
if base.B2i32(l13==9)|G!=0{ah=aH
goto d
}
H=0
if H<b{goto ab
}
aI=H
ac:aJ=0
if aJ<c{goto ad
}
aK=aJ
ae:i=H
I=l3
J=0
af:if J!=aI{goto ag
}
O=c*b
if i<0{goto aa
}
bn=base.I32_div_s(O,int32(2))
a7=bn
goto e
ab:aI=b
goto ac
ad:aK=c
goto ae
ag:K=aK
L=i
N=I
ah:if K==0{i=L
I=I+l4<<1
J=J+1
goto af
}
bm=int32(*_i16(a,uint32(N)))
K=K-1
L=L+bm
N=N+2
goto ah
f:if l2==c{goto a
}
a4=0
if a4<l1{goto ai
}
a5=a4
aj:ae=1
a6=(l2-c)<<(uint(ae)%32)
af=a5
ag=l3+c<<(uint(ae)%32)
ak:if af==0{goto a
}
if a6!=0{goto al
}
am:af=af-1
ag=l4<<(uint(ae)%32)+ag
goto ak
g:a3=1
o=0
ab=l3+l4*b<<(uint(a3)%32)
an:if o==a2{goto f
}
ac=l1-b
ad=ab
ao:if ac!=0{goto ap
}
o=o+1
ab=ab+2
goto an
B:if l1<=b{goto f
}
base.MemoryFill(m,d,int32(0),int32(128))
if G!=0{goto aq
}
aN=0
if aN<c{goto ar
}
P=aN
as:aO=0
if aO<b{goto at
}
aP=aO
au:j=0
Q=l3
av:if P==j{a2=P
goto g
}
R=aP
k=0
S=Q
aw:if R!=0{goto ax
}
if k<0{goto ay
}
aQ=2
az:bp=base.I32_div_s(b,aQ)
bq=base.I32_div_s(bp+k,b)
*_u16(a,uint32(d+j<<1))=uint16(bq)
j=j+1
Q=Q+2
goto av
aq:aL=0
if aL<c{goto aA
}
aM=aL
aB:a2=aM
goto g
aA:aM=c
goto aB
ar:P=c
goto as
at:aP=b
goto au
ax:bo=int32(*_i16(a,uint32(S)))
R=R-1
k=k+bo
S=l4<<1+S
goto aw
ay:aQ= -2
goto az
b:aZ=1
a0=l2<<(uint(aZ)%32)
if l1<b{goto aC
}
a1=l1
aD:Z=a1-b
aa=l3+l4*b<<1
aE:if Z==0{goto a
}
if a0!=0{goto aF
}
aG:Z=Z-1
aa=l4<<(uint(aZ)%32)+aa
goto aE
c:h=0
aH:if h==aX{goto b
}
aY=1
bu=int32(*_u16(a,uint32(d+h<<(uint(aY)%32))))
X=l2-c
Y=l3+c<<1+l4*h<<(uint(aY)%32)
aI:if X!=0{goto aJ
}
h=h+1
goto aH
C:aR=0
if aR<b{goto aK
}
aS=aR
aL:aX=aS
goto c
aK:aS=b
goto aL
D:T=b
goto E
F:aV=c
goto G
J:br=int32(*_i16(a,uint32(W)))
V=V-1
n=n+br
W=W+2
goto I
K:aW= -2
goto L
aJ: *_u16(a,uint32(Y))=uint16(bu)
X=X-1
Y=Y+2
goto aI
aC:a1=b
goto aD
aF:base.MemoryFill(m,aa,int32(0),a0)
goto aG
ap:bv=int32(*_u16(a,uint32(d+o<<1)))
*_u16(a,uint32(ad))=uint16(bv)
ac=ac-1
ad=l4<<(uint(a3)%32)+ad
goto ao
ai:a5=l1
goto aj
al:base.MemoryFill(m,ag,int32(0),a6)
goto am
U:a9=l1
goto V
X:if l1<b{goto aM
}
ba=l1
aN:q=b
aO:if q==ba{goto a
}
ai=c
aj=l3+l4*q<<1
aP:if ai!=0{goto aQ
}
q=q+1
goto aO
aM:ba=b
goto aN
aQ: *_u16(a,uint32(aj))=uint16(ah)
ai=ai-1
aj=aj+2
goto aP
Z: *_u16(a,uint32(al))=uint16(ah)
ak=ak-1
al=al+2
goto Y
}
func Fn29061(m*base.Module,l0 int32){a:=m.M
var bE,bF,bG,an,bH,bI,ao,bJ,ap,bK,B,aq,ar,C,as,at int32
var D,E,F,G,bL,H,bM,bN,bO,bP,g,bQ,I,bR,k,bS int32
var bT,J,l,bU,bV,bW,K,L,au,bX,av,bY,bZ,N,b0,b1 int32
var b2,aw,b3,ax,b4,O,b5,ay,b6,az,b7,aA,b8,aB,b9,ca int32
var cb,cc,cd,aC,ce,aD,cf,aE,cg,aF,ch,ci,d,P,cj,n int32
var ck,aG,cl,aH,cm,aI,cn,aJ,co,aK,h,cp,aL,aM,b,Q int32
var o,aN,aO,i,aP,cq,aQ,cr,cs,ct,cu,p,cv,cw,cx,cy int32
var j,cz,cA,cB,cC,cD,aR,cE,c,cF,R,cG,cH,aS,cI,e int32
var cJ,cK,cL,cM,cN,cO,cP,q,cQ,cR,cS,cT,S,cU,cV,aT int32
var aU,r,aV,cW,cX,T,cY,s,U,cZ,c0,c1,aW,c2,c3,c4 int32
var t,u,V,c5,W,X,c6,c7,aX,aY,c8,v,aZ,c9,a0,Y int32
var da,db,a1,a2,Z,dc,dd,a3,a4,aa,de,df,a5,a6,ab,dg int32
var dh,a7,a8,ac,di,dj,a9,ba,bb,dk,bc,dl,ad,w,x,dm int32
var bd,dn,be,do,ae,dp,bf,dq,dr,ds,dt,du,dv,bg,dw,bh int32
var dx,y,f,dy,z,bi,dz,dA,af,dB,A,dC,bj,dD,dE,dF int32
var bk,dG,ag,ah,dH,dI,bl,bm,bn,dJ,bo,dK,bp,dL,bq,dM int32
var dN,br,dO,bs,dP,bt,dQ,ai,dR,aj,ak,bu,dS,bv,dT,bw int32
var dU,dV,dW,dX,dY,dZ,d0,bx,d1,by,bz,d2,bA,bB,d3,d4 int32
var al,am,bC,bD int64
bE=m.G0
bF=m.G4
if bE-bF<65536{goto k
}
bG=m.G0
m.G0=bG-32
if l0==0{goto e
}
an= *_i32(a,uint32(l0)+uint32(_consts[102]))
if an!=0{goto l
}
m:ap= *_i32(a,uint32(l0)+uint32(_consts[103]))
if ap!=0{goto n
}
o:B=0
aq= *_i32(a,uint32(l0)+uint32(_consts[104]))
if B<aq{goto p
}
ar=B
q:C= *_i32(a,uint32(l0)+uint32(_consts[105]))
as=0
if as<C{goto r
}
at=as
s:D=21276
E=B
t:if E!=ar{goto u
}
al=0
*_i64(a,uint32(l0)+uint32(_consts[104]))=al
bO= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26114(m,bO)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[109]))=al
*_i64(a,uint32(l0)+uint32(_consts[108]))=al
bP= *_i32(a,uint32(l0)+uint32(_consts[110]))
if 2<=bP{goto v
}
w:N=l0+243744
b0= *_i32(a,uint32(l0)+uint32(_consts[120]))
b1=int32(*_u8(a,uint32(b0)+77))
b2= *_i32(a,uint32(l0)+uint32(_consts[121]))
Fn26114(m,b2)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[121]))=0
aw= *_i32(a,uint32(l0)+uint32(_consts[106]))
if aw!=0{goto x
}
y: *_i64(a,uint32(l0)+uint32(_consts[106]))=0
ax= *_i32(a,uint32(l0)+uint32(_consts[122]))
if ax!=0{goto z
}
A: *_i32(a,uint32(l0)+uint32(_consts[122]))=0
O= *_i32(a,uint32(l0)+uint32(_consts[123]))
if O!=0{goto B
}
C: *_i32(a,uint32(l0)+uint32(_consts[123]))=0
ay= *_i32(a,uint32(l0)+uint32(_consts[124]))
if ay!=0{goto D
}
E: *_i32(a,uint32(l0)+uint32(_consts[124]))=0
az= *_i32(a,uint32(l0)+uint32(_consts[125]))
if az!=0{goto F
}
G: *_i32(a,uint32(l0)+uint32(_consts[125]))=0
aA= *_i32(a,uint32(l0)+uint32(_consts[126]))
if aA!=0{goto H
}
I: *_i32(a,uint32(l0)+uint32(_consts[126]))=0
aB= *_i32(a,uint32(l0)+uint32(_consts[127]))
if aB!=0{goto J
}
K: *_i32(a,uint32(l0)+uint32(_consts[127]))=0
ca= *_i32(a,uint32(l0)+uint32(_consts[128]))
Fn26114(m,ca)
a=m.M
cb= *_i32(a,uint32(l0)+uint32(_consts[129]))
Fn26114(m,cb)
a=m.M
cc= *_i32(a,uint32(l0)+uint32(_consts[130]))
Fn26114(m,cc)
a=m.M
cd= *_i32(a,uint32(l0)+uint32(_consts[131]))
Fn26114(m,cd)
a=m.M
bC=0
*_i64(a,uint32(l0)+uint32(_consts[129]))=bC
*_i64(a,uint32(l0)+uint32(_consts[131]))=bC
aC= *_i32(a,uint32(l0)+uint32(_consts[132]))
if aC!=0{goto L
}
M: *_i32(a,uint32(l0)+uint32(_consts[132]))=0
aD= *_i32(a,uint32(l0)+uint32(_consts[133]))
if aD!=0{goto N
}
O: *_i32(a,uint32(l0)+uint32(_consts[133]))=0
aE= *_i32(a,uint32(l0)+uint32(_consts[134]))
if aE!=0{goto P
}
Q: *_i32(a,uint32(l0)+uint32(_consts[134]))=0
aF= *_i32(a,uint32(l0)+uint32(_consts[135]))
if aF!=0{goto R
}
S: *_i32(a,uint32(l0)+uint32(_consts[135]))=0
ci= *_i32(a,uint32(l0)+uint32(_consts[136]))
if b1!=0{goto T
}
d=3
U:P=0
cj=int32(*_u8(a,uint32(l0)+uint32(_consts[137])))
Fn27549(m,ci,d,P,P,cj)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[136]))=P
n=207904
V:if n==207912{goto W
}
bA=l0+n
bB= *_i32(a,uint32(bA))
if bB!=0{goto X
}
Y: *_i32(a,uint32(bA))=0
n=n+4
goto V
k:base.Wasm_trap_unreachable()
for{}
Z:d4=m.G0
m.G0=d4+32
return
e:goto Z
l:base.MemoryFill(m,an+8,int32(65),int32(199))
bH= *_i32(a,uint32(l0)+uint32(_consts[102]))
bI=0
*_u8(a,uint32(bH)+207)=uint8(bI)
ao= *_i32(a,uint32(l0)+uint32(_consts[102]))
if ao!=0{goto aa
}
ab:goto m
aa:bJ= *_i32(a,uint32(ao-4))
Fn38023(m,bJ)
a=m.M
goto ab
n:bK= *_i32(a,uint32(ap-4))
Fn38023(m,bK)
a=m.M
goto o
p:ar=aq
goto q
r:at=C
goto s
u:F=at
G=D
ac:if F==0{D=D+C*23792
E=E+1
goto t
}
bL= *_i32(a,uint32(l0)+uint32(_consts[106]))
H=bL+G
Fn29123(m,H+2484)
a=m.M
bM=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if bM!=0{goto ad
}
ae:F=F-1
G=G+23792
goto ac
ad:bN= *_i32(a,uint32(H))
Fn26114(m,bN)
a=m.M
*_i32(a,uint32(H))=0
goto ae
v:g= *_i32(a,uint32(l0))
if g+80392!=0{goto af
}
ag:I=l0+581280
if I!=0{goto ah
}
ai:J=l0+581324
if J!=0{goto aj
}
ak: *_i32(a,uint32(l0)+uint32(_consts[119]))=0
goto w
af:bQ= *_i32(a,uint32(g)+uint32(_consts[111]))
Fn26114(m,bQ)
a=m.M
am=0
*_i64(a,uint32(g)+uint32(_consts[112]))=am
*_i64(a,uint32(g)+uint32(_consts[113]))=am
*_i64(a,uint32(g)+uint32(_consts[111]))=am
goto ag
ah:bR= *_i32(a,uint32(l0)+uint32(_consts[114]))
Fn26114(m,bR)
a=m.M
k=0
al:if k==12{bT= *_i32(a,uint32(l0)+uint32(_consts[115]))
Fn26114(m,bT)
a=m.M
base.MemoryFill(m,I,int32(0),int32(44))
goto ai
}
bS= *_i32(a,uint32(I+k))
Fn26114(m,bS)
a=m.M
k=k+4
goto al
aj:l=0
am:if l!=12{goto an
}
bV= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26114(m,bV)
a=m.M
bW= *_i32(a,uint32(l0)+uint32(_consts[117]))
if bW==0{goto f
}
K=0
L=4
ao:au= *_i32(a,uint32(l0)+uint32(_consts[117]))
bX= *_i32(a,uint32(l0)+uint32(_consts[118]))
if bX-1<=K{goto ap
}
av=au+L
bY= *_i32(a,uint32(av-4))
Fn26114(m,bY)
a=m.M
bZ= *_i32(a,uint32(av))
Fn26114(m,bZ)
a=m.M
K=K+1
L=L+392
goto ao
an:bU= *_i32(a,uint32(J+l))
Fn26114(m,bU)
a=m.M
l=l+4
goto am
f:base.MemoryFill(m,J,int32(0),int32(48))
goto ak
ap:Fn26114(m,au)
a=m.M
goto f
x:b3= *_i32(a,uint32(aw-4))
Fn38023(m,b3)
a=m.M
goto y
z:b4= *_i32(a,uint32(ax-4))
Fn38023(m,b4)
a=m.M
goto A
B:b5= *_i32(a,uint32(O)+40)
Fn26114(m,b5)
a=m.M
Fn26114(m,O)
a=m.M
goto C
D:b6= *_i32(a,uint32(ay-4))
Fn38023(m,b6)
a=m.M
goto E
F:b7= *_i32(a,uint32(az-4))
Fn38023(m,b7)
a=m.M
goto G
H:b8= *_i32(a,uint32(aA-4))
Fn38023(m,b8)
a=m.M
goto I
J:b9= *_i32(a,uint32(aB-4))
Fn38023(m,b9)
a=m.M
goto K
L:ce= *_i32(a,uint32(aC-4))
Fn38023(m,ce)
a=m.M
goto M
N:cf= *_i32(a,uint32(aD-4))
Fn38023(m,cf)
a=m.M
goto O
P:cg= *_i32(a,uint32(aE-4))
Fn38023(m,cg)
a=m.M
goto Q
R:ch= *_i32(a,uint32(aF-4))
Fn38023(m,ch)
a=m.M
goto S
T:d=1
goto U
W:Fn29218(m,l0+207912)
a=m.M
ck= *_i32(a,uint32(l0)+uint32(_consts[138]))
Fn26114(m,ck)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[138]))=0
aG= *_i32(a,uint32(l0)+uint32(_consts[139]))
if aG!=0{goto aq
}
ar: *_i32(a,uint32(l0)+uint32(_consts[139]))=0
aH= *_i32(a,uint32(l0)+uint32(_consts[140]))
if aH!=0{goto as
}
at: *_i32(a,uint32(l0)+uint32(_consts[140]))=0
aI= *_i32(a,uint32(l0)+uint32(_consts[141]))
if aI!=0{goto au
}
av: *_i32(a,uint32(l0)+uint32(_consts[141]))=0
aJ= *_i32(a,uint32(l0)+uint32(_consts[142]))
if aJ!=0{goto aw
}
ax:aK=0
*_i32(a,uint32(l0)+uint32(_consts[142]))=aK
h= *_i32(a,uint32(l0)+uint32(_consts[143]))
if h==aK{goto g
}
cp= *_i32(a,uint32(h)+312)
Fn26114(m,cp)
a=m.M
aL=0
if aL<d{goto ay
}
aM=aL
az:b=h+252
Q=aM
aA:if Q==0{goto aB
}
i=0
*_i32(a,uint32(b))=i
*_i32(a,uint32(b+24))=i
*_i32(a,uint32(b+12))=i
aP=b+36
cq= *_i32(a,uint32(aP))
Fn26114(m,cq)
a=m.M
*_i32(a,uint32(aP))=i
aQ=b+48
cr= *_i32(a,uint32(aQ))
Fn26114(m,cr)
a=m.M
*_i32(a,uint32(aQ))=i
b=b+4
Q=Q-1
goto aA
aq:cl= *_i32(a,uint32(aG-4))
Fn38023(m,cl)
a=m.M
goto ar
as:cm= *_i32(a,uint32(aH-4))
Fn38023(m,cm)
a=m.M
goto at
au:cn= *_i32(a,uint32(aI-4))
Fn38023(m,cn)
a=m.M
goto av
aw:co= *_i32(a,uint32(aJ-4))
Fn38023(m,co)
a=m.M
goto ax
aC: *_i32(a,uint32(l0)+uint32(_consts[143]))=0
cs= *_i32(a,uint32(l0)+uint32(_consts[144]))
if cs!=0{goto aD
}
aE:cu= *_i32(a,uint32(l0)+uint32(_consts[146]))
Fn26114(m,cu)
a=m.M
p=0
*_i32(a,uint32(l0)+uint32(_consts[146]))=p
cv= *_i32(a,uint32(l0)+uint32(_consts[147]))
Fn26114(m,cv)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[147]))=p
cw= *_i32(a,uint32(l0)+uint32(_consts[148]))
Fn26114(m,cw)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[148]))=p
cx= *_i32(a,uint32(l0)+uint32(_consts[145]))
Fn26114(m,cx)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[145]))=p
cy= *_i32(a,uint32(l0)+uint32(_consts[149]))
Fn26114(m,cy)
a=m.M
j=0
*_i32(a,uint32(l0)+uint32(_consts[149]))=j
cz= *_i32(a,uint32(l0)+uint32(_consts[150]))
Fn26114(m,cz)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[150]))=j
cA= *_i32(a,uint32(l0)+uint32(_consts[151]))
Fn26114(m,cA)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[151]))=j
cB= *_i32(a,uint32(l0)+uint32(_consts[152]))
Fn26114(m,cB)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[152]))=j
cC= *_i32(a,uint32(l0)+uint32(_consts[153]))
Fn26114(m,cC)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[153]))=j
cD= *_i32(a,uint32(l0)+uint32(_consts[154]))
Fn26114(m,cD)
a=m.M
aR=0
*_i32(a,uint32(l0)+uint32(_consts[154]))=aR
cE= *_i32(a,uint32(l0)+uint32(_consts[155]))
Fn26114(m,cE)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[155]))=aR
c= *_i32(a,uint32(l0)+uint32(_consts[156]))
if c!=0{goto aF
}
aG:aS= *_i32(a,uint32(l0)+uint32(_consts[156]))
if aS!=0{goto aH
}
aI:e=0
*_i32(a,uint32(l0)+uint32(_consts[156]))=e
cJ= *_i32(a,uint32(l0)+uint32(_consts[159]))
Fn26114(m,cJ)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[159]))=e
cK= *_i32(a,uint32(l0)+uint32(_consts[160]))
Fn26114(m,cK)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[160]))=e
Fn27594(m,l0+86064,d)
a=m.M
cL= *_i32(a,uint32(l0)+uint32(_consts[161]))
Fn26114(m,cL)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[161]))=e
cM= *_i32(a,uint32(l0)+uint32(_consts[162]))
Fn26114(m,cM)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[162]))=e
cN= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26114(m,cN)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[163]))=e
cO= *_i32(a,uint32(l0)+uint32(_consts[164]))
Fn26114(m,cO)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[164]))=0
cP= *_i32(a,uint32(l0)+uint32(_consts[165]))
Fn26114(m,cP)
a=m.M
q=0
*_i32(a,uint32(l0)+uint32(_consts[165]))=q
cQ= *_i32(a,uint32(l0)+uint32(_consts[166]))
Fn26114(m,cQ)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[166]))=q
cR= *_i32(a,uint32(l0)+uint32(_consts[167]))
Fn26114(m,cR)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[167]))=q
cS= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn26114(m,cS)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[168]))=q
Fn26218(m,N)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
S=l0+261992
if S==0{goto aJ
}
cU= *_i32(a,uint32(l0)+uint32(_consts[169]))
if cU!=0{goto aK
}
aL:aT= *_i32(a,uint32(l0)+uint32(_consts[171]))
if aT!=0{goto aM
}
aN:aU= *_i32(a,uint32(l0)+uint32(_consts[172]))
if aU!=0{goto aO
}
aP:Fn26182(m,S)
a=m.M
base.MemoryFill(m,S,int32(0),int32(148))
aJ:r=0
aQ:if r!=132{goto aR
}
cX= *_i32(a,uint32(l0)+uint32(_consts[173]))
Fn26114(m,cX)
a=m.M
T=0
*_i32(a,uint32(l0)+uint32(_consts[173]))=T
cY= *_i32(a,uint32(l0)+uint32(_consts[174]))
Fn26114(m,cY)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[174]))=T
s=T
aS:if s!=132{goto aT
}
Fn26181(m,l0+257740)
a=m.M
c1= *_i32(a,uint32(l0)+uint32(_consts[177]))
Fn26114(m,c1)
a=m.M
aW=0
*_i32(a,uint32(l0)+uint32(_consts[177]))=aW
c2= *_i32(a,uint32(l0)+uint32(_consts[178]))
Fn26114(m,c2)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[178]))=aW
c3= *_i32(a,uint32(l0)+uint32(_consts[179]))
if c3==1{goto b
}
c4=int32(*_u8(a,uint32(l0)+uint32(_consts[180])))
if c4==1{goto b
}
t= *_i32(a,uint32(l0))
u=0
aU:if u==12{goto aV
}
aY=u+(l0+257900)
c8= *_i32(a,uint32(aY))
Fn26114(m,c8)
a=m.M
*_i32(a,uint32(aY))=0
u=u+4
goto aU
g:goto aC
ay:aM=d
goto az
aB:o=244
aW:if o==252{goto aX
}
aN=h+o
aO= *_i32(a,uint32(aN))
if aO!=0{goto aY
}
aZ:o=o+4
goto aW
aX:Fn26114(m,h)
a=m.M
goto g
aY:Fn26114(m,aO)
a=m.M
*_i32(a,uint32(aN))=0
goto aZ
aD:ct= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(l0)+uint32(_consts[145]))=ct<<1
goto aE
aF:cF= *_i32(a,uint32(c)+uint32(_consts[9]))
Fn26114(m,cF)
a=m.M
R=0
*_i32(a,uint32(c)+uint32(_consts[9]))=R
cG= *_i32(a,uint32(c)+uint32(_consts[157]))
Fn26114(m,cG)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[157]))=R
cH= *_i32(a,uint32(c)+uint32(_consts[158]))
Fn26114(m,cH)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[158]))=R
goto aG
aH:cI= *_i32(a,uint32(aS-4))
Fn38023(m,cI)
a=m.M
goto aI
a:return
aK:cV= *_i32(a,uint32(l0)+uint32(_consts[170]))
Fn26114(m,cV)
a=m.M
goto aL
aM:Fn26177(m,aT)
a=m.M
goto aN
aO:Fn26180(m,aU)
a=m.M
goto aP
aR:aV=r+(l0+257600)
cW= *_i32(a,uint32(aV)+20)
Fn26114(m,cW)
a=m.M
*_i32(a,uint32(aV)+20)=0
r=r+44
goto aQ
aT:U=N+s
cZ= *_i32(a,uint32(U)+uint32(_consts[175]))
Fn26114(m,cZ)
a=m.M
c0= *_i32(a,uint32(U)+uint32(_consts[176]))
Fn26114(m,c0)
a=m.M
*_i64(a,uint32(U)+uint32(_consts[175]))=0
s=s+44
goto aS
b:v=0
a0:if v==d<<2{goto a1
}
by=l0+v
bz= *_i32(a,uint32(by)+uint32(_consts[183]))
if bz!=0{goto a2
}
a3: *_i32(a,uint32(by)+uint32(_consts[183]))=0
v=v+4
goto a0
c:goto b
aV:Fn26210(m,l0+257888,l0+257912)
a=m.M
Fn26211(m,l0+589656)
a=m.M
V= *_i32(a,uint32(l0)+uint32(_consts[181]))
if V<2{goto c
}
c5= *_i32(a,uint32(t)+uint32(_consts[182]))
if c5==0{goto c
}
W=V
X=V*420-412
a4:if!(W<=1){c7= *_i32(a,uint32(t)+uint32(_consts[182]))
aX=c7+X
Fn26210(m,aX,aX+12)
a=m.M
W=W-1
X=X-420
goto a4
}
c6= *_i32(a,uint32(t)+uint32(_consts[182]))
Fn26114(m,c6)
a=m.M
*_i32(a,uint32(t)+uint32(_consts[182]))=0
goto c
a1:aZ= *_i32(a,uint32(l0)+uint32(_consts[184]))
if aZ!=0{goto a5
}
a6:a0=0
*_i32(a,uint32(l0)+uint32(_consts[184]))=a0
Y=l0+262140
if Y==a0{goto a7
}
da= *_i32(a,uint32(l0)+uint32(_consts[185]))
if da!=0{goto a8
}
a9:a1= *_i32(a,uint32(l0)+uint32(_consts[187]))
if a1!=0{goto ba
}
bb:a2= *_i32(a,uint32(l0)+uint32(_consts[188]))
if a2!=0{goto bc
}
bd:Fn26182(m,Y)
a=m.M
base.MemoryFill(m,Y,int32(0),int32(148))
a7:Z=l0+260924
if Z==0{goto be
}
dc= *_i32(a,uint32(l0)+uint32(_consts[189]))
if dc!=0{goto bf
}
bg:a3= *_i32(a,uint32(l0)+uint32(_consts[191]))
if a3!=0{goto bh
}
bi:a4= *_i32(a,uint32(l0)+uint32(_consts[192]))
if a4!=0{goto bj
}
bk:Fn26182(m,Z)
a=m.M
base.MemoryFill(m,Z,int32(0),int32(148))
be:aa=l0+261076
if aa==0{goto bl
}
de= *_i32(a,uint32(l0)+uint32(_consts[193]))
if de!=0{goto bm
}
bn:a5= *_i32(a,uint32(l0)+uint32(_consts[195]))
if a5!=0{goto bo
}
bp:a6= *_i32(a,uint32(l0)+uint32(_consts[196]))
if a6!=0{goto bq
}
br:Fn26182(m,aa)
a=m.M
base.MemoryFill(m,aa,int32(0),int32(148))
bl:ab=l0+261228
if ab==0{goto bs
}
dg= *_i32(a,uint32(l0)+uint32(_consts[197]))
if dg!=0{goto bt
}
bu:a7= *_i32(a,uint32(l0)+uint32(_consts[199]))
if a7!=0{goto bv
}
bw:a8= *_i32(a,uint32(l0)+uint32(_consts[200]))
if a8!=0{goto bx
}
by:Fn26182(m,ab)
a=m.M
base.MemoryFill(m,ab,int32(0),int32(148))
bs:ac=l0+590088
if ac==0{goto bz
}
di= *_i32(a,uint32(l0)+uint32(_consts[201]))
if di!=0{goto bA
}
bB:a9= *_i32(a,uint32(l0)+uint32(_consts[203]))
if a9!=0{goto bC
}
bD:ba= *_i32(a,uint32(l0)+uint32(_consts[204]))
if ba!=0{goto bE
}
bF:Fn26182(m,ac)
a=m.M
base.MemoryFill(m,ac,int32(0),int32(148))
bz:bb= *_i32(a,uint32(l0)+uint32(_consts[205]))
if bb!=0{goto bG
}
bH: *_i32(a,uint32(l0)+uint32(_consts[205]))=0
bc= *_i32(a,uint32(l0)+uint32(_consts[206]))
if bc!=0{goto bI
}
bJ:ad=0
*_i32(a,uint32(l0)+uint32(_consts[207]))=ad
*_i32(a,uint32(l0)+uint32(_consts[206]))=ad
w=ad
bK:if w==12{goto bL
}
x=l0+239092+w
dm= *_i32(a,uint32(x))
Fn26114(m,dm)
a=m.M
bd=x+12
dn= *_i32(a,uint32(bd))
Fn26114(m,dn)
a=m.M
be=x+24
do= *_i32(a,uint32(be))
Fn26114(m,do)
a=m.M
ae=0
*_i32(a,uint32(be))=ae
*_i32(a,uint32(bd))=ae
*_i32(a,uint32(x))=ae
w=w+4
goto bK
a5:c9= *_i32(a,uint32(aZ-4))
Fn38023(m,c9)
a=m.M
goto a6
a8:db= *_i32(a,uint32(l0)+uint32(_consts[186]))
Fn26114(m,db)
a=m.M
goto a9
ba:Fn26177(m,a1)
a=m.M
goto bb
bc:Fn26180(m,a2)
a=m.M
goto bd
bf:dd= *_i32(a,uint32(l0)+uint32(_consts[190]))
Fn26114(m,dd)
a=m.M
goto bg
bh:Fn26177(m,a3)
a=m.M
goto bi
bj:Fn26180(m,a4)
a=m.M
goto bk
bm:df= *_i32(a,uint32(l0)+uint32(_consts[194]))
Fn26114(m,df)
a=m.M
goto bn
bo:Fn26177(m,a5)
a=m.M
goto bp
bq:Fn26180(m,a6)
a=m.M
goto br
bt:dh= *_i32(a,uint32(l0)+uint32(_consts[198]))
Fn26114(m,dh)
a=m.M
goto bu
bv:Fn26177(m,a7)
a=m.M
goto bw
bx:Fn26180(m,a8)
a=m.M
goto by
bA:dj= *_i32(a,uint32(l0)+uint32(_consts[202]))
Fn26114(m,dj)
a=m.M
goto bB
bC:Fn26177(m,a9)
a=m.M
goto bD
bE:Fn26180(m,ba)
a=m.M
goto bF
bG:dk= *_i32(a,uint32(bb-4))
Fn38023(m,dk)
a=m.M
goto bH
bI:dl= *_i32(a,uint32(bc-4))
Fn38023(m,dl)
a=m.M
goto bJ
bL:dp= *_i32(a,uint32(l0)+uint32(_consts[208]))
Fn26114(m,dp)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[208]))=0
bf= *_i32(a,uint32(l0)+uint32(_consts[209]))
if bf!=0{goto bM
}
bN:dr= *_i32(a,uint32(l0)+uint32(_consts[210]))
Fn26114(m,dr)
a=m.M
ds= *_i32(a,uint32(l0)+uint32(_consts[211]))
Fn26114(m,ds)
a=m.M
dt= *_i32(a,uint32(l0)+uint32(_consts[212]))
Fn26114(m,dt)
a=m.M
du= *_i32(a,uint32(l0)+uint32(_consts[213]))
Fn26114(m,du)
a=m.M
dv= *_i32(a,uint32(l0)+uint32(_consts[214]))
Fn26114(m,dv)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[214]))=0
bD=0
*_i64(a,uint32(l0)+uint32(_consts[212]))=bD
*_i64(a,uint32(l0)+uint32(_consts[210]))=bD
bg= *_i32(a,uint32(l0)+uint32(_consts[215]))
if bg!=0{goto bO
}
bP:bh= *_i32(a,uint32(l0)+uint32(_consts[216]))
if bh!=0{goto bQ
}
bR:y=98788
bS:if y==98796{goto bT
}
bx= *_i32(a,uint32(l0+y))
if bx!=0{goto bU
}
bV:y=y+4
goto bS
bM:dq= *_i32(a,uint32(bf-4))
Fn38023(m,dq)
a=m.M
goto bN
bO:dw= *_i32(a,uint32(bg-4))
Fn38023(m,dw)
a=m.M
goto bP
bQ:dx= *_i32(a,uint32(bh-4))
Fn38023(m,dx)
a=m.M
goto bR
bT:f= *_i32(a,uint32(l0)+uint32(_consts[217]))
if f!=0{goto bW
}
bX:af= *_i32(a,uint32(l0)+uint32(_consts[218]))
if af!=0{goto bY
}
bZ:dE= *_i32(a,uint32(l0))
dF= *_i32(a,uint32(dE)+uint32(_consts[219]))
if dF!=0{goto b0
}
b1:bn= *_i32(a,uint32(l0)+uint32(_consts[220]))
if bn!=0{goto b2
}
b3: *_i32(a,uint32(l0)+uint32(_consts[220]))=0
bo= *_i32(a,uint32(l0)+uint32(_consts[222]))
if bo!=0{goto b4
}
b5: *_i64(a,uint32(l0)+uint32(_consts[222]))=0
bp= *_i32(a,uint32(l0)+uint32(_consts[223]))
if bp!=0{goto b6
}
b7: *_i32(a,uint32(l0)+uint32(_consts[223]))=0
bq= *_i32(a,uint32(l0)+uint32(_consts[224]))
if bq!=0{goto b8
}
b9: *_i32(a,uint32(l0)+uint32(_consts[224]))=0
dN= *_i32(a,uint32(l0)+uint32(_consts[225]))
if dN!=0{goto ca
}
cb:bt= *_i32(a,uint32(l0)+uint32(_consts[228]))
if bt!=0{goto cc
}
cd:ai=0
*_i32(a,uint32(l0)+uint32(_consts[228]))=ai
if l0+591056==ai{goto d
}
dR= *_i32(a,uint32(l0)+uint32(_consts[229]))
if dR==0{goto d
}
aj=12
ak=ai
ce:bu= *_i32(a,uint32(l0)+uint32(_consts[229]))
dS= *_i32(a,uint32(l0)+uint32(_consts[230]))
if dS<=ak{goto cf
}
bv=bu+aj
dT= *_i32(a,uint32(bv))
Fn26114(m,dT)
a=m.M
*_i32(a,uint32(bv))=0
aj=aj+16
ak=ak+1
goto ce
bW:dy= *_i32(a,uint32(f)+60)
Fn26114(m,dy)
a=m.M
z=0
cg:if z==12{goto ch
}
bi=f+z
dz= *_i32(a,uint32(bi+48))
Fn26114(m,dz)
a=m.M
dA= *_i32(a,uint32(bi+36))
Fn26114(m,dA)
a=m.M
z=z+4
goto cg
ci: *_i32(a,uint32(l0)+uint32(_consts[217]))=0
goto bX
ch:Fn28561(m,f+96)
a=m.M
Fn28556(m,f- -64)
a=m.M
Fn26114(m,f)
a=m.M
goto ci
bY:dB= *_i32(a,uint32(af))
A=dB
cj:if A!=0{goto ck
}
*_i64(a,uint32(af))=0
bj= *_i32(a,uint32(l0)+uint32(_consts[218]))
if bj!=0{goto cl
}
cm: *_i32(a,uint32(l0)+uint32(_consts[218]))=0
goto bZ
ck:dC= *_i32(a,uint32(A)+664)
Fn26114(m,A)
a=m.M
A=dC
goto cj
cl:dD= *_i32(a,uint32(bj-4))
Fn38023(m,dD)
a=m.M
goto cm
b0:bk=0
dG= *_i32(a,uint32(l0)+uint32(_consts[220]))
if dG==bk{goto h
}
ag=13540
ah=bk
cn:dH= *_i32(a,uint32(l0)+uint32(_consts[221]))
if dH<=ah{goto h
}
dI= *_i32(a,uint32(l0)+uint32(_consts[220]))
bl=dI+ag
bm= *_i32(a,uint32(bl))
if bm!=0{goto co
}
cp:ag=ag+13568
ah=ah+1
goto cn
h:goto b1
co:Fn26114(m,bm)
a=m.M
*_i32(a,uint32(bl))=0
goto cp
b2:dJ= *_i32(a,uint32(bn-4))
Fn38023(m,dJ)
a=m.M
goto b3
b4:dK= *_i32(a,uint32(bo-4))
Fn38023(m,dK)
a=m.M
goto b5
b6:dL= *_i32(a,uint32(bp-4))
Fn38023(m,dL)
a=m.M
goto b7
b8:dM= *_i32(a,uint32(bq-4))
Fn38023(m,dM)
a=m.M
goto b9
ca:br= *_i32(a,uint32(l0)+uint32(_consts[226]))
if br!=0{goto cq
}
cr: *_i32(a,uint32(l0)+uint32(_consts[226]))=0
bs= *_i32(a,uint32(l0)+uint32(_consts[227]))
if bs!=0{goto cs
}
ct: *_i32(a,uint32(l0)+uint32(_consts[227]))=0
goto cb
cq:dO= *_i32(a,uint32(br-4))
Fn38023(m,dO)
a=m.M
goto cr
cs:dP= *_i32(a,uint32(bs-4))
Fn38023(m,dP)
a=m.M
goto ct
cc:dQ= *_i32(a,uint32(bt-4))
Fn38023(m,dQ)
a=m.M
goto cd
cu:bw=l0+590360
if bw==0{goto i
}
dU= *_i32(a,uint32(l0)+uint32(_consts[231]))
if dU==0{goto j
}
dV= *_i32(a,uint32(l0)+uint32(_consts[232]))
dW= *_i32(a,uint32(l0)+uint32(_consts[233]))
dX=m.T0[dW].(func(*base.Module,int32)int32)(m,dV)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX==0{goto j
}
i:Fn26221(m,N)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if l0!=0{goto cv
}
cw:goto e
d:goto cu
cf:Fn26114(m,bu)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[230]))=0
goto d
j:base.MemoryFill(m,bw,int32(0),int32(44))
goto i
cv:d0= *_i32(a,uint32(l0-4))
Fn38023(m,d0)
a=m.M
goto cw
bU:d1= *_i32(a,uint32(bx-4))
Fn38023(m,d1)
a=m.M
goto bV
a2:d2= *_i32(a,uint32(bz-4))
Fn38023(m,d2)
a=m.M
goto a3
X:d3= *_i32(a,uint32(bB-4))
Fn38023(m,d3)
a=m.M
goto Y
}
func Fn29126(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,a9,ai,aj,ba,ak,E,bb,d,bc,al,e,F,am,G,an int32
var b,bd,ao,be,ap,H,aq,h,bf,bg,bh,ar,bi,bj,as,I int32
var at,i,bk,j,bl,bm,bn,J,bo,au,bp,av,K,f,k,l int32
var aw,ax,L,N,O,bq,P,n,Q,R,ay,o,p,az,br,bs int32
var bt,aA,aB,aC,bu,q,bv,aD,S,T,bw,aE,U,aF,r,bx int32
var by,bz,aG,V,aH,s,bA,aI,W,aJ,t,bB,aK,X,aL,u int32
var bC,aM,Y,aN,v,bD,aO,Z,aP,w,bE,aQ,aa,aR,x,bF int32
var aS,ab,aT,y,bG,aU,ac,aV,z,bH,aW,bI,A,aX,ad,aY int32
var B,bJ,aZ,bK,bL,a0,bM,g,bN,bO,bP,bQ,bR,bS,a1,bT int32
var bU,a2,bV,bW,bX,bY,a3,a4,bZ,b0,b1,ae,af,b2,a5,ag int32
var a6,C,b3,b4,a7,ah,a8,D,b5,b6 int32
c=l0+51768
a9=int32(*_u8(a,uint32(l0)+uint32(_consts[234])))
ai=20480
aj=a9*ai
ba= *_i32(a,uint32(l0)+uint32(_consts[235]))
if 1<ba{goto y
}
ak=69640
z:E= *_i32(a,uint32(l0+ak))
bb= *_i32(a,uint32(l0)+uint32(_consts[236]))
d=bb
b:if 0<d{goto A
}
*_i32(a,uint32(l0)+uint32(_consts[237]))=E
return
y:ak=69620
goto z
A:bc= *_i32(a,uint32(l0)+uint32(_consts[238]))
al=1
e=d-al
F=bc+e*404
if d==al{goto c
}
am=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(157456))){b=am
goto e
}
G=Fn38022(m,157491)
a=m.M
if G==0{b=am
goto e
}
an=(G+35)& -32
*_i32(a,uint32(an-4))=G
b=an
e:if b==0{goto B
}
C:base.MemoryFill(m,b,int32(0),int32(157456))
*_i32(a,uint32(F)+8)=b
*_i32(a,uint32(F)+4)=b
ao=b+153028
Fn27543(m,l0+49808,ao,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ap=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){h=ap
goto f
}
H=Fn38022(m,32803)
a=m.M
if H==0{h=ap
goto f
}
aq=(H+35)& -32
*_i32(a,uint32(aq-4))=H
h=aq
f: *_i32(a,uint32(b)+uint32(_consts[239]))=h
if h==0{goto D
}
E:bg= *_i32(a,uint32(l0)+uint32(_consts[240]))
if bg<d{goto g
}
bh= *_i32(a,uint32(l0)+228)
ar=Fn27545(m,bh,6,ao)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[241]))=ar
if ar!=0{goto g
}
Fn26098(m,c,2,9180508,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
g:as=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(aj+ai)){i=as
goto h
}
I=Fn38022(m,aj+20499)
a=m.M
if I==0{i=as
goto h
}
at=(I+19)& -16
*_i32(a,uint32(at-4))=I
i=at
h: *_i32(a,uint32(b)+uint32(_consts[242]))=i
if i==0{goto F
}
G:if l1!=0{goto c
}
if E<d{goto c
}
j= *_i32(a,uint32(l0)+228)
bl= *_i32(a,uint32(j)+uint32(_consts[243]))
if bl!=0{goto H
}
I:aC=0
J:if aC!=0{goto K
}
L:q=0
M:if q==8{goto N
}
aZ=Fn26111(m,8,16384)
a=m.M
*_i32(a,uint32(q+(b+153072)))=aZ
if aZ==0{goto O
}
P:q=q+4
goto M
c:if l1!=0{d=e
goto b
}
b0= *_i32(a,uint32(l0)+228)
b1=int32(*_u8(a,uint32(b0)+uint32(_consts[244])))
if b1!=1{d=e
goto b
}
if E<d{d=e
goto b
}
if e==0{goto Q
}
a7=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(21244))){D=a7
goto i
}
ah=Fn38022(m,21263)
a=m.M
if ah==0{D=a7
goto i
}
a8=(ah+19)& -16
*_i32(a,uint32(a8-4))=ah
D=a8
i:b5= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b5)+uint32(_consts[245]))=D
if D!=0{d=e
goto b
}
Fn26098(m,c,2,8425178,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=e
goto b
B:Fn26098(m,c,2,8997738,0)
a=m.M
bd=m.ExcPending
if bd==0{goto C
}
a:return
D:Fn26098(m,c,2,8465271,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto E
F:Fn26098(m,c,2,9049993,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto G
H:bm= *_i32(a,uint32(j)+uint32(_consts[179]))
if bm!=1{goto R
}
J=0
S:bo= *_i32(a,uint32(j)+uint32(_consts[120]))
au=int32(*_u8(a,uint32(bo)+28))
bp= *_i32(a,uint32(b)+uint32(_consts[246]))
Fn26114(m,bp)
a=m.M
if au==15{goto T
}
av=341
U:if J!=0{goto V
}
K=1
W:f=Fn26113(m,K,100)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[246]))=f
if f==0{goto X
}
if J!=0{goto Y
}
bt=6
*_u8(a,uint32(f))=uint8(bt)
aA=f
Z:aB=100
*_i32(a,uint32(b)+uint32(_consts[247]))=aA+K*aB-aB
goto I
R:bn=int32(*_u8(a,uint32(j)+uint32(_consts[180])))
J=base.B2i32(bn!=1)
goto S
T:av=1365
goto U
V:K=av
goto W
X:aC= -1
goto J
Y:if au==15{goto aa
}
k=256
ab:l=0
ac:if l==k*100{goto ad
}
bs=0
*_u8(a,uint32(l+f))=uint8(bs)
l=l+100
goto ac
aa:k=1024
goto ab
ad:aw=f
ax=k
L=k
N=1
ae:O=int32(uint32(ax)>>2)
if O==0{br= *_i32(a,uint32(b)+uint32(_consts[246]))
aA=br
goto Z
}
bq=int32(*_u8(a,uint32(N)+uint32(_consts[248])))
P=aw
n=L
Q=L*100+4
R=0
af:if O==R{goto ag
}
ay= *_i32(a,uint32(b)+uint32(_consts[246]))
*_u8(a,uint32(ay+n*100))=uint8(bq)
o=0
p=P
ah:if o==16{goto ai
}
*_i32(a,uint32(o+(ay+Q)))=p
o=o+4
p=p+100
goto ah
ag:aw=P
ax=O
L=n
N=N+1
goto ae
ai:az=1
P=p
n=n+az
Q=Q+100
R=R+az
goto af
K:Fn26098(m,c,2,8967464,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto L
aj:bL=int32(*_u8(a,uint32(l0)+uint32(_consts[249])))
a0=Fn26111(m,8,int32(base.Ui32(int32(2))>>(uint(bL)%32))<<16)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[250]))=a0
if a0==0{goto ak
}
al:g= *_i32(a,uint32(l0)+228)
bN=int32(*_u8(a,uint32(g)+uint32(_consts[251])))
if bN!=2{goto d
}
bO=int32(*_u8(a,uint32(g)+uint32(_consts[137])))
if bO==0{goto j
}
bP= *_i32(a,uint32(g)+uint32(_consts[252]))
if base.F64_le(base.F64_add(base.F64_mul(base.F64_convert_i32_s(bP),float64(-0.25)),float64(1)),float64(0))!=0{goto d
}
bQ= *_i32(a,uint32(g)+uint32(_consts[253]))
if bQ==0{goto j
}
bR= *_i32(a,uint32(g)+uint32(_consts[254]))
if bR==0{goto d
}
j:bS= *_i32(a,uint32(g)+uint32(_consts[120]))
a1=int32(*_u8(a,uint32(bS)+28))
bT=int32(*_u8(a,uint32(a1)+uint32(_consts[255])))
bU=int32(*_u8(a,uint32(a1)+uint32(_consts[256])))
a2=Fn26111(m,8,bT*bU<<4)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[257]))=a2
if a2!=0{goto d
}
Fn26098(m,c,2,8572881,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d:bW= *_i32(a,uint32(l0)+228)
bX=int32(*_u8(a,uint32(bW)+uint32(_consts[137])))
if bX!=2{goto c
}
bY=int32(*_u8(a,uint32(l0)+uint32(_consts[258])))
if bY==12{goto am
}
a3=174656
an:a4=Fn26111(m,8,a3)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[259]))=a4
if a4!=0{goto c
}
Fn26098(m,c,2,9392731,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto c
k:goto aj
N:bv=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(bv)<192{goto l
}
aD=192
S=Fn26112(m,aD)
a=m.M
if S==0{goto l
}
base.MemoryFill(m,S,int32(0),aD)
T=S
ao: *_i32(a,uint32(b)+uint32(_consts[260]))=T
if T==0{goto ap
}
aq:aE=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(20480))){r=aE
goto m
}
U=Fn38022(m,20499)
a=m.M
if U==0{r=aE
goto m
}
aF=(U+19)& -16
*_i32(a,uint32(aF-4))=U
r=aF
m: *_i32(a,uint32(b)+uint32(_consts[261]))=r
if r==0{goto ar
}
as:by= *_i32(a,uint32(l0)+228)
bz= *_i32(a,uint32(by)+uint32(_consts[243]))
if bz==0{goto k
}
aG=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(65536))){s=aG
goto n
}
V=Fn38022(m,65555)
a=m.M
if V==0{s=aG
goto n
}
aH=(V+19)& -16
*_i32(a,uint32(aH-4))=V
s=aH
n: *_i32(a,uint32(b)+uint32(_consts[262]))=s
if s==0{goto at
}
au:aI=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(65536))){t=aI
goto o
}
W=Fn38022(m,65555)
a=m.M
if W==0{t=aI
goto o
}
aJ=(W+19)& -16
*_i32(a,uint32(aJ-4))=W
t=aJ
o: *_i32(a,uint32(b)+uint32(_consts[263]))=t
if t==0{goto av
}
aw:aK=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(49152))){u=aK
goto p
}
X=Fn38022(m,49171)
a=m.M
if X==0{u=aK
goto p
}
aL=(X+19)& -16
*_i32(a,uint32(aL-4))=X
u=aL
p: *_i32(a,uint32(b)+uint32(_consts[264]))=u
if u==0{goto ax
}
ay:aM=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(49152))){v=aM
goto q
}
Y=Fn38022(m,49171)
a=m.M
if Y==0{v=aM
goto q
}
aN=(Y+19)& -16
*_i32(a,uint32(aN-4))=Y
v=aN
q: *_i32(a,uint32(b)+uint32(_consts[265]))=v
if v==0{goto az
}
aA:aO=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){w=aO
goto r
}
Z=Fn38022(m,32787)
a=m.M
if Z==0{w=aO
goto r
}
aP=(Z+19)& -16
*_i32(a,uint32(aP-4))=Z
w=aP
r: *_i32(a,uint32(b)+uint32(_consts[266]))=w
if w==0{goto aB
}
aC:aQ=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){x=aQ
goto s
}
aa=Fn38022(m,32787)
a=m.M
if aa==0{x=aQ
goto s
}
aR=(aa+19)& -16
*_i32(a,uint32(aR-4))=aa
x=aR
s: *_i32(a,uint32(b)+uint32(_consts[267]))=x
if x==0{goto aD
}
aE:aS=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){y=aS
goto t
}
ab=Fn38022(m,32803)
a=m.M
if ab==0{y=aS
goto t
}
aT=(ab+35)& -32
*_i32(a,uint32(aT-4))=ab
y=aT
t: *_i32(a,uint32(b)+uint32(_consts[268]))=y
if y==0{goto aF
}
aG:aU=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){z=aU
goto u
}
ac=Fn38022(m,32803)
a=m.M
if ac==0{z=aU
goto u
}
aV=(ac+35)& -32
*_i32(a,uint32(aV-4))=ac
z=aV
u: *_i32(a,uint32(b)+uint32(_consts[269]))=z
if z==0{goto aH
}
aI:aW=Fn26111(m,8,32768)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[270]))=aW
if aW==0{goto aJ
}
aK:A=0
aL:if A==8{goto k
}
aX=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(98304))){B=aX
goto v
}
ad=Fn38022(m,98339)
a=m.M
if ad==0{B=aX
goto v
}
aY=(ad+35)& -32
*_i32(a,uint32(aY-4))=ad
B=aY
v: *_i32(a,uint32(A+(b+153136)))=B
if B==0{goto aM
}
aN:A=A+4
goto aL
l:T=0
goto ao
ap:Fn26098(m,c,2,8534688,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto aq
ar:Fn26098(m,c,2,8669496,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto as
at:Fn26098(m,c,2,9106997,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto au
av:Fn26098(m,c,2,8806041,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto aw
ax:Fn26098(m,c,2,9049914,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto ay
az:Fn26098(m,c,2,9049872,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aA
aB:Fn26098(m,c,2,9426843,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto aC
aD:Fn26098(m,c,2,9418720,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto aE
aF:Fn26098(m,c,2,9418025,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto aG
aH:Fn26098(m,c,2,9430738,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto aI
aJ:Fn26098(m,c,2,8863632,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto aK
aM:Fn26098(m,c,2,9159411,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto aN
O:Fn26098(m,c,2,9155697,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto P
ak:Fn26098(m,c,2,8701887,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto al
am:a3=43664
goto an
Q:ae=0
af=l0
aO:b2= *_i32(a,uint32(l0)+208)
if b2<=ae{d=e
goto b
}
a5=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(21244))){C=a5
goto w
}
ag=Fn38022(m,21263)
a=m.M
if ag==0{C=a5
goto w
}
a6=(ag+19)& -16
*_i32(a,uint32(a6-4))=ag
C=a6
w:b3= *_i32(a,uint32(af))
*_i32(a,uint32(b3)+uint32(_consts[103]))=C
if C==0{goto aP
}
x:ae=ae+1
af=af+4
goto aO
aP:Fn26098(m,c,2,8425219,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto x
goto x
}
func Fn30644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aL,u,aM,aN,aO,aP,K,j,c,aQ,h,v,d,k,L,aR int32
var D,aS,w,E,aT,x,aU,y,N,O,aV,aW,l,P,aX,aY int32
var Q,F,R,S,aZ,a0,n,a1,a2,z,T,U,V,a3,a4,o int32
var W,X,a5,a6,p,G,Y,Z,e,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,i,H,a7,f,q,an,A,ao,ap,r int32
var aq,s,I,ar,as,a8,at,B,C,au,b,t,av,J,aw,ax int32
var g,a9,ba,ay,az,aA,aB,aC,bb,bc,aD,aE,aF,bd,be,aG int32
var aH,bf,bg,aI,aJ,bh,bi,bj,aK int32
aL=m.G0
u=aL-352
m.G0=u
aM= *_i32(a,uint32(l0)+324)
aN= *_i32(a,uint32(l0)+420)
aO= *_i32(a,uint32(aN)+124)
if aO==8{aP= *_i32(a,uint32(l0)+212)
if aP==12{K=16
}else{K=1
}
j=K
}else{j=1
}
c=aM+4096
aQ= *_i32(a,uint32(l1)+80)
h=l2
v=0
for{d=v+u
k=v+aQ
L=192
aR= *_i32(a,uint32(k+L))
D=96
aS=int32(*_i16(a,uint32(h+D)))
w=aR*(j*aS)
E= -64
aT= *_i32(a,uint32(k-E))
x=32
aU=int32(*_i16(a,uint32(h+x)))
y=aT*(j*aU)
N=w+y
O=128
aV= *_i32(a,uint32(k+O))
aW=int32(*_i16(a,uint32(h-E)))
l=aV*(j*aW)
P=N-l
aX= *_i32(a,uint32(k))
aY=int32(*_i16(a,uint32(h)))
Q=aX*(j<<13*aY)|2048
F=P*11116+Q
R=(l-w)*20862
S=F+R+w*17333
aZ= *_i32(a,uint32(k+D))
a0=int32(*_i16(a,uint32(h+48)))
n=aZ*(j*a0)
a1= *_i32(a,uint32(k+x))
a2=int32(*_i16(a,uint32(h+16)))
z=a1*(j*a2)
T=n+z
U=T*7274
V=160
a3= *_i32(a,uint32(k+V))
a4=int32(*_i16(a,uint32(h+80)))
o=a3*(j*a4)
W=(o+z)*5492
X=224
a5= *_i32(a,uint32(k+X))
a6=int32(*_i16(a,uint32(h+112)))
p=a5*(j*a6)
G=(p+(o+T))*3264
Y=G+(p+z)*3000
Z=U+z*-7562+W+Y
e=12
*_i32(a,uint32(d+320))=(S-Z)>>(uint(e)%32)
*_i32(a,uint32(d))=(S+Z)>>(uint(e)%32)
aa=F+(l-y)*3529
ab=aa+l*-14924+R
ac=G+(n+o)*-9527
ad=(p+n)* -14731
ae=ac+(U+n*16984+ad)
*_i32(a,uint32(d+288))=(ab-ae)>>(uint(e)%32)
*_i32(a,uint32(d+x))=(ab+ae)>>(uint(e)%32)
af=W+o*-9766+ac
ag=F+N*-9467
ah=ag+w*-6461
*_i32(a,uint32(d-E))=(af+ah)>>(uint(e)%32)
*_i32(a,uint32(d+256))=(ah-af)>>(uint(e)%32)
ai=ad+p*17223+Y
aj=aa+y*-12399
*_i32(a,uint32(d+D))=(ai+aj)>>(uint(e)%32)
*_i32(a,uint32(d+X))=(aj-ai)>>(uint(e)%32)
ak=o*8203+n*-12019+p*-13802+G
al=l*15929+y*-11395+ag
*_i32(a,uint32(d+O))=(ak+al)>>(uint(e)%32)
*_i32(a,uint32(d+L))=(al-ak)>>(uint(e)%32)
*_i32(a,uint32(d+V))=(P*-11585+Q)>>(uint(e)%32)
am=v+4
if am!=x{h=h+2
v=am
continue
}
break
break
}
i=u
H=0
for{a7= *_i32(a,uint32(l3+H))
f=a7+l4<<1
q= *_i32(a,uint32(i+12))
an=4
A= *_i32(a,uint32(i+an))
ao=q+A
ap=ao*7274
r= *_i32(a,uint32(i+20))
aq=(r+A)*5492
s= *_i32(a,uint32(i+28))
I=(r+ao+s)*3264
ar=I+(s+A)*3000
as=ap+A*-7562+aq+ar
a8= *_i32(a,uint32(i))
at=a8<<13+65536
B= *_i32(a,uint32(i+24))
C= *_i32(a,uint32(i+8))
au=B+C
b=16
t= *_i32(a,uint32(i+b))
av=au-t
J=at+av*11116
aw=(t-B)*20862
ax=J+aw+B*17333
g=32766
a9=int32(*_u16(a,uint32(c+int32(uint32(as+ax)>>(uint(b)%32))&g)))
*_u16(a,uint32(f))=uint16(a9)
ba=int32(*_u16(a,uint32(c+int32(uint32(ax-as)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+20)=uint16(ba)
ay=I+(q+r)*-9527
az=(q+s)* -14731
aA=ay+(ap+q*16984+az)
aB=J+(t-C)*3529
aC=aB+t*-14924+aw
bb=int32(*_u16(a,uint32(c+int32(uint32(aA+aC)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+2)=uint16(bb)
bc=int32(*_u16(a,uint32(c+int32(uint32(aC-aA)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+18)=uint16(bc)
aD=aq+r*-9766+ay
aE=J+au*-9467
aF=aE+B*-6461
bd=int32(*_u16(a,uint32(c+int32(uint32(aD+aF)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+4)=uint16(bd)
be=int32(*_u16(a,uint32(c+int32(uint32(aF-aD)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+16)=uint16(be)
aG=az+s*17223+ar
aH=aB+C*-12399
bf=int32(*_u16(a,uint32(c+int32(uint32(aG+aH)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+6)=uint16(bf)
bg=int32(*_u16(a,uint32(c+int32(uint32(aH-aG)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+14)=uint16(bg)
aI=r*8203+q*-12019+s*-13802+I
aJ=t*15929+C*-11395+aE
bh=int32(*_u16(a,uint32(c+int32(uint32(aI+aJ)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+8)=uint16(bh)
bi=int32(*_u16(a,uint32(c+int32(uint32(aJ-aI)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+12)=uint16(bi)
bj=int32(*_u16(a,uint32(c+int32(uint32(av*2147472063+at)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+10)=uint16(bj)
aK=H+an
if aK!=44{i=i+32
H=aK
continue
}
break
break
}
m.G0=u+352
return
}
func Fn30692(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,g,j,aG,k,t,F,l,aH,v,G,W,aI,X,c int32
var n,aJ,w,H,Y,aK,Z,e,o,x,aL,I,aa,aM,ab,f int32
var p,y,aN,J,ac,aO,ad,i,q,z,aP,K,ae,aQ,af,h int32
var r,A,aR,L,ag,aS,ah,B,aT,u,N,aU,aV,ai,aW,aX int32
var aj,ak,al,aY,aZ,am,O,an,ao,ap,P,C,a0,Q,D,aq int32
var R,ar,as,at,au,av,aw,a1,ax,ay,az,aA,S,s,aB,aC int32
var a2,E,a3,aD,a4,a5,aE,aF,T,U,V int32
d= *_i32(a,uint32(l1)+20)
b= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+8)
aG= *_i32(a,uint32(l0)+460)
k= *_i32(a,uint32(aG)+28)
t= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(l1))
if t<=F{goto a
}
if g<j{goto a
}
if d<b{goto a
}
l=F
h:aH= *_i32(a,uint32(k+l<<2))
v=j
i:G=aH+b<<1+v<<6
W=d-b+1
j:aI=int32(*_u16(a,uint32(G)))
if aI!=0{goto k
}
X=W-1
if X!=0{G=G+2
W=X
goto j
}
if v!=g{v=v+1
goto i
}
if l!=t{l=l+1
goto h
}
a:c=F
l:if t<=c{goto b
}
if g<j{goto b
}
if d<b{goto b
}
n=t
m:aJ= *_i32(a,uint32(k+n<<2))
w=j
n:H=aJ+b<<1+w<<6
Y=d-b+1
o:aK=int32(*_u16(a,uint32(H)))
if aK!=0{goto p
}
Z=Y-1
if Z!=0{H=H+2
Y=Z
goto o
}
if w!=g{w=w+1
goto n
}
if c<n{n=n-1
goto m
}
b:e=t
q:if g<=j{goto c
}
if e<c{goto c
}
if d<b{goto c
}
o=j
r:x=c
s:aL= *_i32(a,uint32(k+x<<2))
I=aL+o<<6+b<<1
aa=d-b+1
t:aM=int32(*_u16(a,uint32(I)))
if aM!=0{goto u
}
ab=aa-1
if ab!=0{I=I+2
aa=ab
goto t
}
if e!=x{x=x+1
goto s
}
if g!=o{o=o+1
goto r
}
c:f=j
v:if g<=f{goto d
}
if e<c{goto d
}
if d<b{goto d
}
p=g
w:y=c
x:aN= *_i32(a,uint32(k+y<<2))
J=aN+p<<6+b<<1
ac=d-b+1
y:aO=int32(*_u16(a,uint32(J)))
if aO!=0{goto z
}
ad=ac-1
if ad!=0{J=J+2
ac=ad
goto y
}
if y!=e{y=y+1
goto x
}
if f<p{p=p-1
goto w
}
d:i=g
A:if d<=b{goto e
}
if e<c{goto e
}
if i<f{goto e
}
q=b
B:z=c
C:aP= *_i32(a,uint32(k+z<<2))
K=aP+f<<6+q<<1
ae=i-f+1
D:aQ=int32(*_u16(a,uint32(K)))
if aQ!=0{goto E
}
af=ae-1
if af!=0{K=K- -64
ae=af
goto D
}
if z!=e{z=z+1
goto C
}
if q!=d{q=q+1
goto B
}
e:h=b
F:if d<=h{goto f
}
if e<c{goto f
}
if i<f{goto f
}
r=d
G:A=c
H:aR= *_i32(a,uint32(k+A<<2))
L=aR+f<<6+r<<1
ag=i-f+1
I:aS=int32(*_u16(a,uint32(L)))
if aS!=0{goto J
}
ah=ag-1
if ah!=0{L=L- -64
ag=ah
goto I
}
if A!=e{A=A+1
goto H
}
if h<r{r=r-1
goto G
}
f:B=d
K:aT= *_i32(a,uint32(l0)+44)
u=2
N=aT<<(uint(u)%32)
aU= *_i32(a,uint32(N)+uint32(_consts[271]))
aV= *_i32(a,uint32(aU<<(uint(u)%32))+uint32(_consts[272]))
ai=aV*(i-f)<<(uint(u)%32)
aW= *_i32(a,uint32(N)+uint32(_consts[273]))
aX= *_i32(a,uint32(aW<<(uint(u)%32))+uint32(_consts[272]))
aj=3
ak=aX*(e-c)<<(uint(aj)%32)
al=B-h
aY= *_i32(a,uint32(N)+uint32(_consts[274]))
aZ= *_i32(a,uint32(aY<<(uint(u)%32))+uint32(_consts[272]))
am=al*aZ<<(uint(aj)%32)
*_i32(a,uint32(l1)+24)=ai*ai+ak*ak+am*am
O=0
if e<c{V=O
goto g
}
if i<f{V=O
goto g
}
an=B+1
ao=3
ap=(an-h)&ao
P=O
C=c
L:if h<=B{goto M
}
U=P
N:if C!=e{P=U
C=C+1
goto L
}
V=U
g: *_i32(a,uint32(l1)+28)=V
return
k: *_i32(a,uint32(l1))=l
c=l
goto l
p: *_i32(a,uint32(l1)+4)=n
e=n
goto q
u: *_i32(a,uint32(l1)+8)=o
f=o
goto v
z: *_i32(a,uint32(l1)+12)=p
i=p
goto A
E: *_i32(a,uint32(l1)+16)=q
h=q
goto F
J: *_i32(a,uint32(l1)+20)=r
B=r
goto K
M:a0= *_i32(a,uint32(k+C<<2))
Q=P
D=f
O:aq=a0+h<<1+D<<6
if ap==0{goto P
}
R=aq
ar=h
as=Q
at=ap
Q:au=R+2
av=1
aw=ar+av
a1=int32(*_u16(a,uint32(R)))
ax=as+base.B2i32(a1!=0)
ay=at-av
if ay!=0{R=au
ar=aw
as=ax
at=ay
goto Q
}
az=au
aA=aw
S=ax
R:if base.B2i32(uint32(al)<uint32(ao))==0{goto S
}
T=S
T:if D!=i{Q=T
D=D+1
goto O
}
U=T
goto N
P:az=aq
aA=h
S=Q
goto R
S:s=az
aB=an-aA
aC=S
U:a2=int32(*_u16(a,uint32(s)))
E=0
a3=int32(*_u16(a,uint32(s+2)))
aD=4
a4=int32(*_u16(a,uint32(s+aD)))
a5=int32(*_u16(a,uint32(s+6)))
aE=aC+base.B2i32(a2!=E)+base.B2i32(a3!=E)+base.B2i32(a4!=E)+base.B2i32(a5!=E)
aF=aB-aD
if aF!=0{s=s+8
aB=aF
aC=aE
goto U
}
T=aE
goto T
}
func Fn30699(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,g,j,aG,k,t,F,l,aH,u,G,W,aI,X,c int32
var n,aJ,v,H,Y,aK,Z,e,o,w,aL,I,aa,aM,ab,f int32
var p,x,aN,J,ac,aO,ad,i,q,y,aP,K,ae,aQ,af,h int32
var r,z,aR,L,ag,aS,ah,A,aT,B,N,aU,aV,ai,aW,aX int32
var aj,ak,al,aY,aZ,am,O,an,ao,ap,P,C,a0,Q,D,aq int32
var R,ar,as,at,au,av,aw,a1,ax,ay,az,aA,S,s,aB,aC int32
var a2,E,a3,aD,a4,a5,aE,aF,T,U,V int32
d= *_i32(a,uint32(l1)+20)
b= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(l1)+8)
aG= *_i32(a,uint32(l0)+460)
k= *_i32(a,uint32(aG)+28)
t= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(l1))
if t<=F{goto a
}
if g<j{goto a
}
if d<b{goto a
}
l=F
h:aH= *_i32(a,uint32(k+l<<2))
u=j
i:G=aH+b<<1+u<<6
W=d-b+1
j:aI=int32(*_u16(a,uint32(G)))
if aI!=0{goto k
}
X=W-1
if X!=0{G=G+2
W=X
goto j
}
if u!=g{u=u+1
goto i
}
if l!=t{l=l+1
goto h
}
a:c=F
l:if t<=c{goto b
}
if g<j{goto b
}
if d<b{goto b
}
n=t
m:aJ= *_i32(a,uint32(k+n<<2))
v=j
n:H=aJ+b<<1+v<<6
Y=d-b+1
o:aK=int32(*_u16(a,uint32(H)))
if aK!=0{goto p
}
Z=Y-1
if Z!=0{H=H+2
Y=Z
goto o
}
if v!=g{v=v+1
goto n
}
if c<n{n=n-1
goto m
}
b:e=t
q:if g<=j{goto c
}
if e<c{goto c
}
if d<b{goto c
}
o=j
r:w=c
s:aL= *_i32(a,uint32(k+w<<2))
I=aL+o<<6+b<<1
aa=d-b+1
t:aM=int32(*_u16(a,uint32(I)))
if aM!=0{goto u
}
ab=aa-1
if ab!=0{I=I+2
aa=ab
goto t
}
if e!=w{w=w+1
goto s
}
if g!=o{o=o+1
goto r
}
c:f=j
v:if g<=f{goto d
}
if e<c{goto d
}
if d<b{goto d
}
p=g
w:x=c
x:aN= *_i32(a,uint32(k+x<<2))
J=aN+p<<6+b<<1
ac=d-b+1
y:aO=int32(*_u16(a,uint32(J)))
if aO!=0{goto z
}
ad=ac-1
if ad!=0{J=J+2
ac=ad
goto y
}
if x!=e{x=x+1
goto x
}
if f<p{p=p-1
goto w
}
d:i=g
A:if d<=b{goto e
}
if e<c{goto e
}
if i<f{goto e
}
q=b
B:y=c
C:aP= *_i32(a,uint32(k+y<<2))
K=aP+f<<6+q<<1
ae=i-f+1
D:aQ=int32(*_u16(a,uint32(K)))
if aQ!=0{goto E
}
af=ae-1
if af!=0{K=K- -64
ae=af
goto D
}
if y!=e{y=y+1
goto C
}
if q!=d{q=q+1
goto B
}
e:h=b
F:if d<=h{goto f
}
if e<c{goto f
}
if i<f{goto f
}
r=d
G:z=c
H:aR= *_i32(a,uint32(k+z<<2))
L=aR+f<<6+r<<1
ag=i-f+1
I:aS=int32(*_u16(a,uint32(L)))
if aS!=0{goto J
}
ah=ag-1
if ah!=0{L=L- -64
ag=ah
goto I
}
if z!=e{z=z+1
goto H
}
if h<r{r=r-1
goto G
}
f:A=d
K:aT= *_i32(a,uint32(l0)+44)
B=2
N=aT<<(uint(B)%32)
aU= *_i32(a,uint32(N)+uint32(_consts[275]))
aV= *_i32(a,uint32(aU<<(uint(B)%32))+uint32(_consts[276]))
ai=aV*(i-f)<<6
aW= *_i32(a,uint32(N)+uint32(_consts[277]))
aX= *_i32(a,uint32(aW<<(uint(B)%32))+uint32(_consts[276]))
aj=7
ak=aX*(e-c)<<(uint(aj)%32)
al=A-h
aY= *_i32(a,uint32(N)+uint32(_consts[278]))
aZ= *_i32(a,uint32(aY<<(uint(B)%32))+uint32(_consts[276]))
am=al*aZ<<(uint(aj)%32)
*_i32(a,uint32(l1)+24)=ai*ai+ak*ak+am*am
O=0
if e<c{V=O
goto g
}
if i<f{V=O
goto g
}
an=A+1
ao=3
ap=(an-h)&ao
P=O
C=c
L:if h<=A{goto M
}
U=P
N:if C!=e{P=U
C=C+1
goto L
}
V=U
g: *_i32(a,uint32(l1)+28)=V
return
k: *_i32(a,uint32(l1))=l
c=l
goto l
p: *_i32(a,uint32(l1)+4)=n
e=n
goto q
u: *_i32(a,uint32(l1)+8)=o
f=o
goto v
z: *_i32(a,uint32(l1)+12)=p
i=p
goto A
E: *_i32(a,uint32(l1)+16)=q
h=q
goto F
J: *_i32(a,uint32(l1)+20)=r
A=r
goto K
M:a0= *_i32(a,uint32(k+C<<2))
Q=P
D=f
O:aq=a0+h<<1+D<<6
if ap==0{goto P
}
R=aq
ar=h
as=Q
at=ap
Q:au=R+2
av=1
aw=ar+av
a1=int32(*_u16(a,uint32(R)))
ax=as+base.B2i32(a1!=0)
ay=at-av
if ay!=0{R=au
ar=aw
as=ax
at=ay
goto Q
}
az=au
aA=aw
S=ax
R:if base.B2i32(uint32(al)<uint32(ao))==0{goto S
}
T=S
T:if D!=i{Q=T
D=D+1
goto O
}
U=T
goto N
P:az=aq
aA=h
S=Q
goto R
S:s=az
aB=an-aA
aC=S
U:a2=int32(*_u16(a,uint32(s)))
E=0
a3=int32(*_u16(a,uint32(s+2)))
aD=4
a4=int32(*_u16(a,uint32(s+aD)))
a5=int32(*_u16(a,uint32(s+6)))
aE=aC+base.B2i32(a2!=E)+base.B2i32(a3!=E)+base.B2i32(a4!=E)+base.B2i32(a5!=E)
aF=aB-aD
if aF!=0{s=s+8
aB=aF
aC=aE
goto U
}
T=aE
goto T
}
func Fn30925(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,bJ,b,g,c,bK,bL,bM,bN,bO,ae,bP,bQ,o,bR,N int32
var af,ag,ah,bS,w,ai,aj,ak,al,am,O,bT,x,an,ao,ap int32
var aq,ar,bU,P,bV,Q,as,at,au,bW,bX,bY,R,av,aw,ax int32
var ay,y,az,bZ,p,b0,b1,aA,b2,h,b3,b4,b5,aB,S,aC int32
var aD,z,aE,b6,A,aF,aG,aH,aI,b7,B,aJ,aK,aL,aM,q int32
var b8,T,aN,b9,C,aO,aP,aQ,aR,aS,aT,aU,ca,cb,aV,aW int32
var r,U,aX,cc,D,aY,aZ,a0,a1,a2,a3,V,a4,cd,E,a5 int32
var a6,a7,a8,a9,ce,s,ba,cf,i,j,bb,f,k,cg,d,bc int32
var ch,W,X,ci,cj,l,bd,ck,n,F,cl,Y,be,bf,bg,bh int32
var cm,cn,t,Z,G,co,bi,bj,H,cp,aa,ab,bk,bl,cq,bm int32
var cr,bn,cs,I,ac,bo,ct,bp,bq,cu,br,cv,cw,bs,bt,bu int32
var bv,J,bw,bx,K,by,u,cx,cy,bz,bA,bB,bC,cz,cA,bD int32
var ad,bE,bF,bG,cB,cC,cD,L,cE,cF,cG,cH,cI,v int32
var cJ,bH,cK,bI int64
e=0
bJ=m.G0
b=bJ-16
m.G0=b
g= *_i32(a,uint32(l1)+28)
c= *_i32(a,uint32(l0)+784)
*_i32(a,uint32(b))=e
if c==e{v=e
goto d
}
bK= *_i32(a,uint32(l0)+756)
if bK==0{v=e
goto d
}
bL= *_i32(a,uint32(l0)+556)
bM=m.T0[bL].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1668702578,l1,b+8)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{v=e
goto d
}
bO= *_i32(a,uint32(b)+8)
ae=Fn30819(m,l1,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+12)=ae
if ae!=0{v=e
goto d
}
bQ= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l1)+32)
bR= *_i32(a,uint32(l1)+36)
if uint32(o+3)<uint32(bR){goto k
}
ag=0
ah=o
l: *_i32(a,uint32(l1)+32)=ah
if ag!=65536{goto m
}
bS= *_i32(a,uint32(l1)+36)
w= *_i32(a,uint32(l1)+32)
if uint32(w+1)<uint32(bS){goto n
}
ak=0
al=w
o: *_i32(a,uint32(l1)+32)=al
am=ak&65535
O=am&4095
bT= *_i32(a,uint32(l1)+36)
x= *_i32(a,uint32(l1)+32)
if uint32(x+1)<uint32(bT){goto p
}
ap=0
aq=x
q: *_i32(a,uint32(l1)+32)=aq
ar=ap&65535
bU= *_i32(a,uint32(b)+8)
if uint32(bU)<uint32(O<<2+ar){goto r
}
P=o-bQ+ar
if 0<=base.I32_extend16_s(am){goto s
}
bV= *_i32(a,uint32(l1)+32)
Q= *_i32(a,uint32(l1))
as= *_i32(a,uint32(l1)+36)
if uint32(P)<uint32(as-Q){goto t
}
at=as
u: *_i32(a,uint32(l1)+32)=at
au=0
bW=Fn30927(m,l1,b,au,au)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l1)+32)
R= *_i32(a,uint32(l1))
av=bV-Q
aw= *_i32(a,uint32(l1)+36)
if uint32(av)<uint32(aw-R){goto v
}
ax=aw
w: *_i32(a,uint32(l1)+32)=ax
ay=bY-R
y=bW
x:az=0
bZ= *_i32(a,uint32(c))
p=Fn30786(m,g,4,az,bZ*3,az,b+12)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(b)+12)
if b1!=0{L=e
goto g
}
aA=0
b2= *_i32(a,uint32(l0)+752)
h=Fn30732(m,g,4,aA,b2,aA,b+12)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b)+12)
if b4!=0{L=h
goto g
}
if O==0{goto y
}
b5= *_i32(a,uint32(c))
aB=b5<<2
S=p+aB
aC=S+aB
aD= *_i32(a,uint32(b))
z=ay
aE=e
z:b6= *_i32(a,uint32(l1)+36)
A= *_i32(a,uint32(l1)+32)
if uint32(A+1)<uint32(b6){goto A
}
aH=0
aI=A
B: *_i32(a,uint32(l1)+32)=aI
b7= *_i32(a,uint32(l1)+36)
B= *_i32(a,uint32(l1)+32)
if uint32(B+1)<uint32(b7){goto C
}
aL=0
aM=B
D: *_i32(a,uint32(l1)+32)=aM
q=aL&65535
if base.I32_extend16_s(q)<0{goto E
}
aU=q&4095
ca= *_i32(a,uint32(c)+60)
if uint32(ca)<=uint32(aU){goto F
}
cb= *_i32(a,uint32(c)+64)
aV= *_i32(a,uint32(c))
aW=aV
r=cb+aV*aU<<2
G:if q&16384==0{s=r
goto e
}
if aW==0{s=r
goto e
}
U=S
aX=0
H:cc= *_i32(a,uint32(l1)+36)
D= *_i32(a,uint32(l1)+32)
if uint32(D+1)<uint32(cc){goto I
}
a0=0
a1=D
J: *_i32(a,uint32(l1)+32)=a1
*_i32(a,uint32(U))=base.I32_extend16_s(a0&65535)<<2
a2=aX+1
a3= *_i32(a,uint32(c))
if uint32(a2)<uint32(a3){U=U+4
aX=a2
goto H
}
if a3==0{s=r
goto e
}
V=aC
a4=0
K:cd= *_i32(a,uint32(l1)+36)
E= *_i32(a,uint32(l1)+32)
if uint32(E+1)<uint32(cd){goto L
}
a7=0
a8=E
M: *_i32(a,uint32(l1)+32)=a8
*_i32(a,uint32(V))=base.I32_extend16_s(a7&65535)<<2
a9=a4+1
ce= *_i32(a,uint32(c))
if uint32(a9)<uint32(ce){V=V+4
a4=a9
goto K
}
s=r
e:ba=0
cf= *_i32(a,uint32(c))
if cf==ba{goto N
}
i=0
j=65536
bb=ba
O:f= *_i32(a,uint32(i+s))
if f==0{l=j
goto f
}
k=0
cg= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(cg+i))
if d==k{n=k
goto b
}
if d==f{l=j
goto f
}
if q&16384==0{goto P
}
W= *_i32(a,uint32(i+S))
if d<=W{n=k
goto b
}
X= *_i32(a,uint32(i+aC))
if X<=d{n=k
goto b
}
if d<f{goto Q
}
cj=Fn30762(m,j,X-d,X-f)
a=m.M
l=cj
f:bd=bb+1
ck= *_i32(a,uint32(c))
if uint32(bd)<uint32(ck){i=i+4
j=l
bb=bd
goto O
}
n=l
b:F=n
R:if F!=0{goto S
}
T:bv=aE+1
if bv!=O{z=z+aH&65535
aE=bv
goto z
}
y:J= *_i32(a,uint32(l0)+752)
if J==0{goto h
}
bw= *_i32(a,uint32(l0)+756)
bx=0
if J!=1{goto U
}
bE=bx
V:bF=bE<<2
bG=bw+bF
cB= *_i32(a,uint32(bG))
cC= *_i32(a,uint32(bF+h))
*_i32(a,uint32(bG))=cB+(cC+512)>>10
h:Fn30842(m,l0+108,19692,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
L=h
g:if y!= -1{goto W
}
i:Fn30730(m,g,L)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn30730(m,g,p)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
j:Fn30821(m,l1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(b)+12)
v=cI
d:m.G0=b+16
return v
a:return 0
k:N= *_i32(a,uint32(o))
af=8
ag=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(af)%32))^base.I32_rotr(N,af)
ah=o+4
goto l
m: *_i32(a,uint32(b)+12)=0
goto j
n:ai=int32(*_u16(a,uint32(w)))
aj=8
ak=ai<<(uint(aj)%32)|int32(uint32(ai)>>(uint(aj)%32))
al=w+2
goto o
p:an=int32(*_u16(a,uint32(x)))
ao=8
ap=an<<(uint(ao)%32)|int32(uint32(an)>>(uint(ao)%32))
aq=x+2
goto q
r: *_i32(a,uint32(b)+12)=8
goto j
s:ay=P
y=e
goto x
t:at=Q+P
goto u
v:ax=R+av
goto w
F: *_i32(a,uint32(b)+12)=8
L=h
goto g
A:aF=int32(*_u16(a,uint32(A)))
aG=8
aH=aF<<(uint(aG)%32)|int32(uint32(aF)>>(uint(aG)%32))
aI=A+2
goto B
C:aJ=int32(*_u16(a,uint32(B)))
aK=8
aL=aJ<<(uint(aK)%32)|int32(uint32(aJ)>>(uint(aK)%32))
aM=B+2
goto D
E:b8= *_i32(a,uint32(c))
if b8==0{s=p
goto e
}
T=p
aN=0
X:b9= *_i32(a,uint32(l1)+36)
C= *_i32(a,uint32(l1)+32)
if uint32(C+1)<uint32(b9){goto Y
}
aQ=0
aR=C
Z: *_i32(a,uint32(l1)+32)=aR
*_i32(a,uint32(T))=base.I32_extend16_s(aQ&65535)<<2
aS=aN+1
aT= *_i32(a,uint32(c))
if uint32(aS)<uint32(aT){T=T+4
aN=aS
goto X
}
aW=aT
r=p
goto G
Y:aO=int32(*_u16(a,uint32(C)))
aP=8
aQ=aO<<(uint(aP)%32)|int32(uint32(aO)>>(uint(aP)%32))
aR=C+2
goto Z
I:aY=int32(*_u16(a,uint32(D)))
aZ=8
a0=aY<<(uint(aZ)%32)|int32(uint32(aY)>>(uint(aZ)%32))
a1=D+2
goto J
L:a5=int32(*_u16(a,uint32(E)))
a6=8
a7=a5<<(uint(a6)%32)|int32(uint32(a5)>>(uint(a6)%32))
a8=E+2
goto M
N:F=65536
goto R
P:bc=0
if base.B2i32(d<f)&base.B2i32(bc<d)==bc{goto aa
}
ab:ch=Fn30762(m,j,d,f)
a=m.M
l=ch
goto f
aa:if d<=f{n=k
goto b
}
if 0<=d{n=k
goto b
}
goto ab
Q:ci=Fn30762(m,j,d-W,f-W)
a=m.M
l=ci
goto f
S:cl= *_i32(a,uint32(l1)+32)
Y= *_i32(a,uint32(l1))
be= *_i32(a,uint32(l1)+36)
if uint32(z)<uint32(be-Y){goto ac
}
bf=be
ad: *_i32(a,uint32(l1)+32)=bf
if q&8192!=0{goto ae
}
*_i32(a,uint32(b)+4)=aD
t=aD
Z=0
G=y
af:if t!=0{goto ag
}
co= *_i32(a,uint32(l0)+752)
bi=co
ah:bj=0
H=Fn30929(m,l1,bi,bj,bj)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if G==0{goto c
}
if H==0{goto c
}
if G!= -1{goto ai
}
cs= *_i32(a,uint32(l0)+752)
if cs==0{goto c
}
I=h
ac=H
bo=0
aj:ct= *_i32(a,uint32(I))
cK=int64(*_i32(a,uint32(ac)))
bI=cK*base.I64_extend_i32_s(F)
*_i32(a,uint32(I))=ct+base.I32_wrap_i64(int64(uint64(bI+bI>>63+32768)>>16))
bp=4
bq=bo+1
cu= *_i32(a,uint32(l0)+752)
if uint32(bq)<uint32(cu){I=I+bp
ac=ac+bp
bo=bq
goto aj
}
c:br=cl-Y
if Z!= -1{goto ak
}
al:Fn30730(m,g,H)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bs= *_i32(a,uint32(l1))
bt= *_i32(a,uint32(l1)+36)
if uint32(br)<uint32(bt-bs){goto am
}
bu=bt
an: *_i32(a,uint32(l1)+32)=bu
goto T
ac:bf=Y+z
goto ad
ae:bg=0
bh=Fn30927(m,l1,b+4,bg,bg)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(b)+4)
t=cn
Z=bh
G=bh
goto af
ag:bi=t
goto ah
ai:if t==0{goto c
}
aa=G
ab=H
bk=t
ao:bl=int32(*_u16(a,uint32(aa)))
cq= *_i32(a,uint32(l0)+752)
if uint32(bl)<uint32(cq){goto ap
}
aq:bn=bk-1
if bn!=0{aa=aa+2
ab=ab+4
bk=bn
goto ao
}
goto c
ap:bm=h+bl<<2
cr= *_i32(a,uint32(bm))
cJ=int64(*_i32(a,uint32(ab)))
bH=cJ*base.I64_extend_i32_s(F)
*_i32(a,uint32(bm))=cr+base.I32_wrap_i64(int64(uint64(bH+bH>>63+32768)>>16))
goto aq
ak:Fn30730(m,g,Z)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto al
am:bu=bs+br
goto an
U:K=h
by=bx
u=bw
ar:cx= *_i32(a,uint32(u))
cy= *_i32(a,uint32(K))
bz=512
bA=10
*_i32(a,uint32(u))=cx+(cy+bz)>>(uint(bA)%32)
bB=4
bC=u+bB
cz= *_i32(a,uint32(bC))
cA= *_i32(a,uint32(K+bB))
*_i32(a,uint32(bC))=cz+(cA+bz)>>(uint(bA)%32)
bD=8
ad=by+2
if J&-2!=ad{K=K+bD
by=ad
u=u+bD
goto ar
}
if J&1==0{goto h
}
bE=ad
goto V
W:Fn30730(m,g,y)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto i
goto i
}
func Fn31168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,bc,bd,q,be,D,E,F,bf,G,bg,H,bh,k,V,I int32
var bi,v,r,bj,l,bk,bl,W,J,w,X,K,bm,L,bn,bo int32
var bp,bq,Y,br,bs,bt,bu,Z,bv,bw,b,aa,bx,N,ab,ac int32
var x,ad,ae,af,ag,ah,ai,aj,y,ak,by,al,am,an,ao,n int32
var ap,aq,c,z,ar,f,i,as,g,j,bz,at,au,av,aw,bA int32
var ax,ay,az,aA,bB,aB,aC,aD,aE,bC,aF,bD,t,aG,aH,aI int32
var O,A,aJ,aK,aL,bE,aM,aN,aO,aP,o,aQ,aR,d,bF,aS int32
var aT,bG,aU,aV,bH,aW,aX,bI,aY,aZ,a0,P,B,a1,Q,a2 int32
var a3,a4,a5,a6,p,a7,R,s,C,h,a8,S,a9,T,ba,U int32
var bb,u int32
e= *_i32(a,uint32(l1))
if e==0{goto f
}
bc= *_i32(a,uint32(e)+16)
if uint32(bc)<=uint32(l2){goto g
}
bd= *_i32(a,uint32(e)+292)
q=bd+l2<<4
be=int32(*_i16(a,uint32(q)+2))
D=int32(*_i16(a,uint32(q)))
E=be-D
F=int32(*_i16(a,uint32(q)+6))
bf=int32(*_i16(a,uint32(q)+8))
G=F+bf
if 0<=G{goto h
}
i:H=0
j:if 0<=E{goto k
}
l:k=0
m:V= *_i32(a,uint32(e)+104)
I=1
*_u8(a,uint32(l0)+94)=uint8(I)
*_u16(a,uint32(l0)+92)=uint16(I)
*_i32(a,uint32(l0)+80)=k
*_i32(a,uint32(l0)+76)=H
bi= *_i32(a,uint32(e)+312)
switch bi&3-I{case 0:goto n
case 1:goto o
case 2:goto p
default:}
v=int32(uint32(k+7)>>3)
c: *_i32(a,uint32(l0)+104)=F
*_i32(a,uint32(l0)+100)=D
*_i32(a,uint32(l0)+72)=1651078259
*_i32(a,uint32(l0)+84)=v
r=6
*_i32(a,uint32(l0)+36)=F<<(uint(r)%32)
*_i32(a,uint32(l0)+32)=D<<(uint(r)%32)
*_i32(a,uint32(l0)+28)=H<<(uint(r)%32)
*_i32(a,uint32(l0)+24)=k<<(uint(r)%32)
bj=int32(*_i16(a,uint32(q)+4))
*_i32(a,uint32(l0)+40)=bj<<(uint(r)%32)
l=l0+24
bk= *_i32(a,uint32(e)+208)
bl= *_i32(a,uint32(e)+204)
W=(bk+bl)<<(uint(r)%32)
J= *_i32(a,uint32(l)+4)
w= *_i32(a,uint32(l)+12)
if w<J{goto q
}
X=w
r:if w<0{goto s
}
K=J-w
t:if W==0{goto u
}
L=W
v: *_i32(a,uint32(l)+28)=L
bn=base.I32_div_s(L-K,int32(2))
*_i32(a,uint32(l)+24)=bn
bo= *_i32(a,uint32(l)+8)
bp= *_i32(a,uint32(l)+16)
bq=base.I32_div_s(bp,int32(-2))
*_i32(a,uint32(l)+20)=bo+bq
if l3&4194304!=0{goto a
}
Y=Fn30755(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto d
}
if Y!=0{u=Y
goto b
}
bs= *_i32(a,uint32(l0)+84)
bt= *_i32(a,uint32(l0)+76)
bu= *_i32(a,uint32(q)+12)
Z=Fn30803(m,V,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto d
}
if Z!=0{u=Z
goto b
}
bw= *_i32(a,uint32(l0)+88)
b=bs*bt
aa=Fn30801(m,V,bw,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto d
}
if aa!=0{u=aa
goto b
}
N= *_i32(a,uint32(e)+312)
if N&8!=0{t=N
goto e
}
if b==0{t=N
goto e
}
ab= *_i32(a,uint32(l0)+88)
ac=b&3
if ac==0{goto w
}
x=ab
ad=ac
x:ae=int32(*_u8(a,uint32(x)))
af=4
ag=int32(uint32(ae)>>(uint(af)%32))|ae&15<<(uint(af)%32)
ah=2
ai=51
aj=int32(uint32(ag)>>(uint(ah)%32))&ai|ag&ai<<(uint(ah)%32)
y=1
ak=85
by=int32(uint32(aj)>>(uint(y)%32))&ak|aj&ak<<(uint(y)%32)
*_u8(a,uint32(x))=uint8(by)
al=x+y
am=ad-y
if am!=0{x=al
ad=am
goto x
}
an=al
ao=b& -4
y:if 3<=uint32(b-1){goto z
}
A:bD= *_i32(a,uint32(e)+312)
t=bD
e:if(int32(uint32(t)>>2)^int32(uint32(t)>>3))&1==0{goto a
}
switch int32(1)<<(uint(int32(uint32(t)>>4)&3)%32)-2{case 0:goto B
default:u=0
case 2:goto C
}
b:return u
f:return 35
g:return 6
h:bg=int32(*_u16(a,uint32(l1)+14))
if uint32(G)<=uint32(bg<<2){H=G
goto j
}
goto i
k:bh=int32(*_u16(a,uint32(l1)+12))
if uint32(E)<=uint32(bh<<2){k=E
goto m
}
goto l
p:v=int32(uint32(k+63)>>3)&268435448
goto c
o:v=int32(uint32(k+31)>>3)&268435452
goto c
n:v=int32(uint32(k+15)>>3)&268435454
goto c
q:X=J
goto r
s:K=X
goto t
u:bm=base.I32_div_s(K*12,int32(10))
L=bm
goto v
a:u=0
goto b
d:return 0
w:an=ab
ao=b
goto y
z:n=an
ap=ao
D:aq=int32(*_u8(a,uint32(n)))
c=4
z=15
ar=int32(uint32(aq)>>(uint(c)%32))|aq&z<<(uint(c)%32)
f=2
i=51
as=int32(uint32(ar)>>(uint(f)%32))&i|ar&i<<(uint(f)%32)
g=1
j=85
bz=int32(uint32(as)>>(uint(g)%32))&j|as&j<<(uint(g)%32)
*_u8(a,uint32(n))=uint8(bz)
at=n+g
au=int32(*_u8(a,uint32(at)))
av=int32(uint32(au)>>(uint(c)%32))|au&z<<(uint(c)%32)
aw=int32(uint32(av)>>(uint(f)%32))&i|av&i<<(uint(f)%32)
bA=int32(uint32(aw)>>(uint(g)%32))&j|aw&j<<(uint(g)%32)
*_u8(a,uint32(at))=uint8(bA)
ax=n+f
ay=int32(*_u8(a,uint32(ax)))
az=int32(uint32(ay)>>(uint(c)%32))|ay&z<<(uint(c)%32)
aA=int32(uint32(az)>>(uint(f)%32))&i|az&i<<(uint(f)%32)
bB=int32(uint32(aA)>>(uint(g)%32))&j|aA&j<<(uint(g)%32)
*_u8(a,uint32(ax))=uint8(bB)
aB=n+3
aC=int32(*_u8(a,uint32(aB)))
aD=int32(uint32(aC)>>(uint(c)%32))|aC&z<<(uint(c)%32)
aE=int32(uint32(aD)>>(uint(f)%32))&i|aD&i<<(uint(f)%32)
bC=int32(uint32(aE)>>(uint(g)%32))&j|aE&j<<(uint(g)%32)
*_u8(a,uint32(aB))=uint8(bC)
aF=ap-c
if aF!=0{n=n+c
ap=aF
goto D
}
goto A
C:if uint32(b)<4{goto a
}
aZ= *_i32(a,uint32(l0)+88)
a0=b-4
P=(int32(uint32(a0)>>2)+1)&3
if P!=0{goto E
}
a5=aZ
a6=b
F:if uint32(a0)<12{goto a
}
p=a5
a7=a6
G:R= *_i32(a,uint32(p))
s=16
C= -16711936
h=8
*_i32(a,uint32(p))=int32(uint32((R^base.I32_rotr(R,s))&C)>>(uint(h)%32))^base.I32_rotr(R,h)
a8=p+4
S= *_i32(a,uint32(a8))
*_i32(a,uint32(a8))=int32(uint32((S^base.I32_rotr(S,s))&C)>>(uint(h)%32))^base.I32_rotr(S,h)
a9=p+h
T= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=int32(uint32((T^base.I32_rotr(T,s))&C)>>(uint(h)%32))^base.I32_rotr(T,h)
ba=p+12
U= *_i32(a,uint32(ba))
*_i32(a,uint32(ba))=int32(uint32((U^base.I32_rotr(U,s))&C)>>(uint(h)%32))^base.I32_rotr(U,h)
bb=a7-s
if 3<uint32(bb){p=p+s
a7=bb
goto G
}
goto a
B:if uint32(b)<2{goto a
}
aG= *_i32(a,uint32(l0)+88)
aH=b-2
aI=1
O=(int32(uint32(aH)>>(uint(aI)%32))+aI)&3
if O!=0{goto H
}
aO=aG
aP=b
I:if uint32(aH)<6{goto a
}
o=aO
aQ=aP
J:aR=int32(*_u16(a,uint32(o)))
d=8
bF=aR<<(uint(d)%32)|int32(uint32(aR)>>(uint(d)%32))
*_u16(a,uint32(o))=uint16(bF)
aS=o+2
aT=int32(*_u16(a,uint32(aS)))
bG=aT<<(uint(d)%32)|int32(uint32(aT)>>(uint(d)%32))
*_u16(a,uint32(aS))=uint16(bG)
aU=o+4
aV=int32(*_u16(a,uint32(aU)))
bH=aV<<(uint(d)%32)|int32(uint32(aV)>>(uint(d)%32))
*_u16(a,uint32(aU))=uint16(bH)
aW=o+6
aX=int32(*_u16(a,uint32(aW)))
bI=aX<<(uint(d)%32)|int32(uint32(aX)>>(uint(d)%32))
*_u16(a,uint32(aW))=uint16(bI)
aY=aQ-d
if 1<uint32(aY){o=o+d
aQ=aY
goto J
}
goto a
H:A=aG
aJ=0-O
K:aK=int32(*_u16(a,uint32(A)))
aL=8
bE=aK<<(uint(aL)%32)|int32(uint32(aK)>>(uint(aL)%32))
*_u16(a,uint32(A))=uint16(bE)
aM=A+2
aN=aJ+1
if aN!=0{A=aM
aJ=aN
goto K
}
aO=aM
aP=b-O<<1
goto I
E:B=aZ
a1=0-P
L:Q= *_i32(a,uint32(B))
a2=8
*_i32(a,uint32(B))=int32(uint32((Q^base.I32_rotr(Q,int32(16)))&-16711936)>>(uint(a2)%32))^base.I32_rotr(Q,a2)
a3=B+4
a4=a1+1
if a4!=0{B=a3
a1=a4
goto L
}
a5=a3
a6=b-P<<2
goto F
}
func Fn31657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aC,b,aD,aE,aF,aG,d,aH,v,n,o,aI,aJ,aK,J,K int32
var w,aL,x,p,y,aM,z,aN,L,N,aO,aP,aQ,aR,aS,aT int32
var aU,aV,aW,i,aX,aY,O,P,aZ,a0,Q,R,a1,a2,S,T int32
var a3,g,a4,a5,a6,U,V,a7,W,X,Y,Z,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,aa,ab,ac,ad,A,bh,ae,B,af,j,bi int32
var bj,bk,q,bl,bm,r,bn,bo,bp,ag,s,C,bq,br,bs,bt int32
var e,ah,bu,bv,bw,bx,by,t,D,ai,bz,bA,bB,bC,bD,aj int32
var bE,bF,bG,bH,bI,u,E,ak,bJ,bK,bL,bM,bN,bO,bP,al int32
var am,an,ao,bQ,k,bR,bS,bT,bU,ap,bV,F,aq,bW,bX,bY int32
var G,l,ar,as,bZ,b0,at,au,b1,H,b2,av,I,aw,c,b3 int32
var b4,ax,b5,b6,b7,b8,ay,b9,ca,az,cb,cc,cd,ce,aA,aB int32
var cf,cg,ch,f,h,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aR,a9,bb,bd,bj,bo,br,bA,bC,bK,bM,bS,cf,cr,ct
aC=m.G0
b=aC-304
m.G0=b
aD= *_i32(a,uint32(l3))
if aD<=0{goto E
}
F:m.G0=b+304
return
E:aE=1
*_u8(a,uint32(l0)+143)=uint8(aE)
*_i64(a,uint32(l0)+144)=371085174374400000
aF=int32(*_u16(a,uint32(l0)+141))
aG=aF&32775|2952
*_u16(a,uint32(l0)+141)=uint16(aG)
*_i32(a,uint32(b)+300)=0
d=Fn34402(m,b+264,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
v=m.G0
n=v+ -64
m.G0=n
o=b+300
aI= *_i32(a,uint32(o))
if 0<aI{goto h
}
aJ=int32(*_u8(a,uint32(d)+4))
switch aJ{case 0:w=9844351
goto i
case 1:goto G
case 2:goto H
default:}
base.Wasm_trap_unreachable()
for{}
a:return
h:m.G0=n- -64
i=Fn34399(m,b+228)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(l1)+4))
switch aY{case 0:O=9844351
goto l
case 1:goto I
case 2:goto J
default:}
base.Wasm_trap_unreachable()
for{}
i:aL=m.G0
x=aL-16
m.G0=x
p=v+ -56
y=0
*_i32(a,uint32(p)+52)=y
*_i32(a,uint32(p)+4)=40
*_u16(a,uint32(p)+8)=uint16(y)
*_i32(a,uint32(p))=v+ -47
aM= *_i32(a,uint32(o))
if aM<=y{goto K
}
L:m.G0=x+16
L= *_i32(a,uint32(o))
if 0<L{goto M
}
aQ= *_i32(a,uint32(n)+8)
aR=Fn34390(m,d,aQ,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(d)+4))
if aT!=0{goto j
}
*_i32(a,uint32(o))=1
j:aU=int32(*_u8(a,uint32(n)+16))
if aU==0{goto h
}
aV= *_i32(a,uint32(n)+8)
Fn34280(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto h
G:w=d+19
goto i
H:aK= *_i32(a,uint32(d)+28)
J= *_i32(a,uint32(aK)+4)
if J!=0{goto N
}
K=9844351
O:w=K
goto i
N:K=J
goto O
K:z=x+8
*_i32(a,uint32(z)+4)=p
*_i32(a,uint32(z))=25895284
Fn34445(m,w,z,o)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto L
M:if L!=7{goto j
}
N=d+4
Fn34395(m,N)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=0
*_u8(a,uint32(N))=uint8(aP)
goto j
m:bg=int32(*_u8(a,uint32(i)+4))
switch bg{case 0:B=9844351
goto k
case 1:goto P
case 2:goto Q
default:}
base.Wasm_trap_unreachable()
for{}
n:Fn34404(m,i,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto m
o:aZ=int32(*_u8(a,uint32(P)))
if aZ!=0{goto R
}
S: *_i32(a,uint32(b)+300)=0
g=Fn34402(m,b,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn34411(m,g,b+300)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(g)+4))
switch a6{case 0:U=9844351
goto p
case 1:goto T
case 2:goto U
default:}
base.Wasm_trap_unreachable()
for{}
l:P=O
goto o
I:O=l1+14
goto l
J:P=l1+23
goto o
R:a0=int32(*_u8(a,uint32(l1)+4))
switch a0{case 0:Q=9844351
goto q
case 1:goto V
case 2:goto W
default:}
base.Wasm_trap_unreachable()
for{}
r:a1=int32(*_u8(a,uint32(R)))
if a1==0{goto n
}
a2=int32(*_u8(a,uint32(d)+4))
switch a2{case 0:S=9844351
goto s
case 1:goto X
case 2:goto Y
default:}
base.Wasm_trap_unreachable()
for{}
q:R=Q
goto r
V:Q=l1+9
goto q
W:R=l1+17
goto r
t:a3=int32(*_u8(a,uint32(T)))
if a3!=0{goto n
}
goto S
s:T=S
goto t
X:S=d+9
goto s
Y:T=d+17
goto t
u:a7=int32(*_u8(a,uint32(g)+4))
switch a7{case 0:W=9844351
goto v
case 1:goto Z
case 2:goto aa
default:}
base.Wasm_trap_unreachable()
for{}
p:V=U
goto u
T:U=g+5
goto p
U:V=g+5
goto u
w:Y=0
Z=Fn34401(m,b+172,V,X,Y,Y)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn34405(m,i,Z)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn34397(m,Z)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn34397(m,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto m
v:X=W
goto w
Z:W=g+14
goto v
aa:X=g+23
goto w
x:j=Fn35658(m,0,af,l3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn35666(m,j,25829667,j,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
q=0
if l2==q{s=q
goto e
}
bl=int32(*_u8(a,uint32(l2)))
if bl==0{s=q
goto e
}
bm=Fn37990(m,l2,25833292)
a=m.M
if bm==0{s=q
goto e
}
r=Fn35660(m,j,l2,0,l3)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn35660(m,r,25832816,r,l3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if r==0{s=q
goto e
}
ag= *_i32(a,uint32(l3))
if ag!=2{e=r
ah=ag
goto ab
}
s=r
e: *_i32(a,uint32(l3))=0
C=Fn35660(m,j,25833292,s,l3)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn35660(m,C,25832816,C,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l3))
e=C
ah=bt
ab:if ah<=0{goto ac
}
*_i32(a,uint32(l3))= -128
y:if e!=0{goto ad
}
ae:if j!=0{goto af
}
z:cr=Fn34397(m,i)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn34397(m,d)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto F
k:af=B
goto x
P:B=i+19
goto k
Q:aa= *_i32(a,uint32(i)+28)
ab= *_i32(a,uint32(aa)+8)
if ab!=0{B=ab
goto k
}
ac=9844351
ad= *_i32(a,uint32(aa)+4)
if ad!=0{goto ag
}
A=ac
ah:bh=int32(*_u8(a,uint32(A)))
if bh==64{goto ai
}
ae=A
aj:af=ae
goto x
ag:A=ad
goto ah
ai:ae=ac
goto aj
ac:if l3==0{goto ak
}
bu= *_i32(a,uint32(l3))
if bu<=0{goto al
}
am:t=0
f:D=0
ai=Fn34401(m,b,t,D,D,D)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn34405(m,l0+160,ai)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn34397(m,ai)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aj=0
if l3==aj{goto an
}
bE= *_i32(a,uint32(l3))
if bE<=0{goto ao
}
ap:u=0
g:E=0
ak=Fn34401(m,b,u,E,E,E)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn34405(m,l0+196,ak)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn34397(m,ak)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=int32(*_u8(a,uint32(l1)+4))
switch bO{case 0:an=9844351
goto A
case 1:goto aq
case 2:goto ar
default:}
base.Wasm_trap_unreachable()
for{}
ak:t=0
goto f
al:if e==0{goto as
}
switch int32(1){case 0:goto at
case 1:goto au
default:}
*_i32(a,uint32(l3))=1
goto am
as: *_i32(a,uint32(l3))=1
t=0
goto f
au:bx= *_i32(a,uint32(e)+12)
by= *_i32(a,uint32(bx))
t=by
goto f
at:bv= *_i32(a,uint32(e)+4)
bw= *_i32(a,uint32(bv))
t=bw
goto f
an:u=0
goto g
ao:if e==0{goto av
}
switch aj{case 0:goto aw
case 1:goto ax
default:}
*_i32(a,uint32(l3))=1
goto ap
av: *_i32(a,uint32(l3))=1
u=0
goto g
ax:bH= *_i32(a,uint32(e)+12)
bI= *_i32(a,uint32(bH))
u=bI
goto g
aw:bF= *_i32(a,uint32(e)+4)
bG= *_i32(a,uint32(bF))
u=bG
goto g
B:Fn34446(m,b+172,ao,1,l3)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
k=Fn35679(m,0,9148276,l3)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn35666(m,k,9148328,k,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+172)
ap=Fn35666(m,k,bU,0,l3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
F= *_i32(a,uint32(l3))
if k==0{G=F
l=ap
goto C
}
if F!=2{G=F
l=ap
goto C
}
aq=0
*_i32(a,uint32(l3))=aq
bW=Fn35666(m,k,9424170,aq,l3)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l3))
G=bY
l=bW
C:if 0<G{goto ay
}
ar=b+168
as=0
if l3!=0{goto az
}
aA:c=0
D:b3= *_i32(a,uint32(l3))
if 0<b3{goto b
}
b4= *_i32(a,uint32(b)+168)
if b4!=6{goto b
}
ax= *_i32(a,uint32(c))
if 6<uint32(ax-1){goto b
}
b5= *_i32(a,uint32(c)+4)
if 6<uint32(b5-1){goto b
}
b6= *_i32(a,uint32(c)+8)
if 6<uint32(b6-1){goto b
}
b7= *_i32(a,uint32(c)+16)
if 6<uint32(b7-1){goto b
}
b8=int32(*_u16(a,uint32(l0)+141))
ay=b8&-121|ax<<3
*_u16(a,uint32(l0)+141)=uint16(ay)
b9= *_i32(a,uint32(c)+4)
ca=int32(*_u16(a,uint32(c)+8))
az=ca<<7&1920|ay&-1985
*_u16(a,uint32(l0)+141)=uint16(az)
cb= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+144)=cb
cc=int32(*_u16(a,uint32(c)+16))
cd=cc<<11&30720|az&34751
*_u16(a,uint32(l0)+141)=uint16(cd)
*_u8(a,uint32(l0)+143)=uint8(b9)
ce= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l0)+148)=ce
aB:aA=0
*_i32(a,uint32(b)+164)=aA
aB=157
base.MemoryFill(m,b,aA,aB)
cf=Fn34420(m,l1,8436085,b,aB,b+164)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(b)+164)
if 0<ch{goto d
}
f= *_i32(a,uint32(b))
if f<=7237484{goto aC
}
if f<=7627122{goto aD
}
if f==7627123{goto aE
}
if f!=7694452{goto d
}
h=40
c:ci=int32(*_u16(a,uint32(l0)+141))
cj=h|ci&65415
*_u16(a,uint32(l0)+141)=uint16(cj)
d:Fn35641(m,l)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn35641(m,k)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=int32(*_u8(a,uint32(b)+180))
if cm==0{goto y
}
cn= *_i32(a,uint32(b)+172)
Fn34280(m,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto y
A:ao=an
goto B
aq:an=l1+19
goto A
ar:bP= *_i32(a,uint32(l1)+28)
al= *_i32(a,uint32(bP)+4)
if al!=0{goto aF
}
am=9844351
aG:ao=am
goto B
aF:am=al
goto aG
ay: *_i32(a,uint32(l3))= -128
goto d
az:bZ= *_i32(a,uint32(l3))
if 0<bZ{c=as
goto D
}
if l!=0{goto aH
}
aw=1
aI: *_i32(a,uint32(l3))=aw
goto aA
aH:b0= *_i32(a,uint32(l)+4)
at= *_i32(a,uint32(l)+88)
if at&-268435456== -536870912{goto aJ
}
av=0
I=as
aK:if ar!=0{goto aL
}
aM:if I!=0{c=I
goto D
}
aw=17
goto aI
aJ:au=at&268435455
if au!=0{goto aN
}
H=26272376
aO:b2= *_i32(a,uint32(H))
av=b2
I=H+4
goto aK
aN:b1= *_i32(a,uint32(b0+20)+4)
H=b1+au<<2
goto aO
aL: *_i32(a,uint32(ar))=av
goto aM
b: *_i32(a,uint32(l3))=3
goto aB
aE:h=56
goto c
aP:h=32
goto c
aQ:h=24
goto c
aC:if f==6579575{goto aP
}
if f==6649204{goto aQ
}
if f!=6910566{goto d
}
h=48
goto c
aR:h=16
goto c
aD:if f==7237485{goto aR
}
if f==7239027{h=8
goto c
}
goto d
ad:Fn35641(m,e)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto ae
af:Fn35641(m,j)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto z
goto z
}
func Fn31907(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,B,x,C,d,D,E,F,G,H,s,q,I,r,J,y int32
var l,K,L,N,O,i,e,f,j,c,P,z,b,Q,g,h int32
var R,S,T,U,V,W,n,o,t,X,Y,Z,aa,ab,ac,u int32
var ad,ae,af,ag,v,ah,ai,aj,ak,al,am,an,A,ao,ap,aq int32
var p,w int64
_,_,_=N,T,V
k=Fn32755(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
x=0
*_i32(a,uint32(k)+112)=x
*_i32(a,uint32(k))=25838692
C= *_i32(a,uint32(l2))
if C<=x{goto f
}
g:if l1==0{goto b
}
E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(E)+4)
m.T0[F].(func(*base.Module,int32))(m,l1)
a=m.M
G=m.ExcPending
if G==0{return k
}
a:return 0
b:return k
h:Fn32438(m,d+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i64(a,uint32(d)+760)=0
*_i32(a,uint32(d)+756)=2
s=0
*_i32(a,uint32(d)+744)=s
q=d+768
I=17
*_u8(a,uint32(q)+10)=uint8(I)
*_u16(a,uint32(q)+8)=uint16(s)
*_i32(a,uint32(q)+4)=s
*_i32(a,uint32(q))=25849780
r=d+780
J=17
*_u8(a,uint32(r)+10)=uint8(J)
y=0
*_u16(a,uint32(r)+8)=uint16(y)
*_i32(a,uint32(r)+4)=y
*_i32(a,uint32(r))=25849780
l=0
*_u8(a,uint32(d)+860)=uint8(l)
*_i32(a,uint32(d)+840)= -2
K=65533
*_u16(a,uint32(d)+828)=uint16(K)
*_i32(a,uint32(d)+824)=4
*_i32(a,uint32(d)+816)=l
*_i32(a,uint32(d)+792)=l
p=0
*_i64(a,uint32(d)+920)=p
*_u16(a,uint32(d)+916)=uint16(l)
*_i64(a,uint32(d)+908)=p
*_i32(a,uint32(d)+884)=2
*_u8(a,uint32(d)+880)=uint8(l)
*_i64(a,uint32(d)+872)=38654705671
*_i64(a,uint32(d)+864)=p
L=65535
*_u16(a,uint32(d)+852)=uint16(L)
*_i64(a,uint32(d)+888)=p
*_i64(a,uint32(d)+896)=p
*_u16(a,uint32(d)+904)=uint16(l)
*_i64(a,uint32(d)+928)=12884901888
N=Fn34399(m,d+936)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
w=0
*_i64(a,uint32(d)+992)=w
*_i64(a,uint32(d)+984)=w
*_i64(a,uint32(d)+976)=w
i=1
*_u8(a,uint32(d)+1266)=uint8(i)
e=2
*_u16(a,uint32(d)+1204)=uint16(e)
f=26254004
*_i32(a,uint32(d)+1200)=f
*_u16(a,uint32(d)+1140)=uint16(e)
*_i32(a,uint32(d)+1136)=f
*_u16(a,uint32(d)+1076)=uint16(e)
*_i32(a,uint32(d)+1072)=f
*_u16(a,uint32(d)+1012)=uint16(e)
*_i32(a,uint32(d)+1008)=f
j=25857024
*_i32(a,uint32(d)+1004)=j
c=d+1268
*_u8(a,uint32(c)+2116)=uint8(i)
*_u8(a,uint32(c)+2114)=uint8(i)
*_u16(a,uint32(c)+2052)=uint16(e)
*_u16(a,uint32(c)+1988)=uint16(e)
*_u16(a,uint32(c)+1924)=uint16(e)
*_u16(a,uint32(c)+1860)=uint16(e)
*_u8(a,uint32(c)+1850)=uint8(i)
*_u16(a,uint32(c)+1788)=uint16(e)
*_u16(a,uint32(c)+1724)=uint16(e)
*_u16(a,uint32(c)+1660)=uint16(e)
*_u16(a,uint32(c)+1596)=uint16(e)
*_u8(a,uint32(c)+1586)=uint8(i)
*_u16(a,uint32(c)+1524)=uint16(e)
*_u16(a,uint32(c)+1460)=uint16(e)
*_u16(a,uint32(c)+1396)=uint16(e)
*_u16(a,uint32(c)+1332)=uint16(e)
*_u8(a,uint32(c)+1322)=uint8(i)
*_u16(a,uint32(c)+1260)=uint16(e)
*_u16(a,uint32(c)+1196)=uint16(e)
*_u16(a,uint32(c)+1132)=uint16(e)
*_u16(a,uint32(c)+1068)=uint16(e)
*_u8(a,uint32(c)+1058)=uint8(i)
*_u16(a,uint32(c)+996)=uint16(e)
*_u16(a,uint32(c)+932)=uint16(e)
*_u16(a,uint32(c)+868)=uint16(e)
*_u16(a,uint32(c)+804)=uint16(e)
*_u8(a,uint32(c)+794)=uint8(i)
*_u16(a,uint32(c)+732)=uint16(e)
*_u16(a,uint32(c)+668)=uint16(e)
*_u16(a,uint32(c)+604)=uint16(e)
*_u16(a,uint32(c)+540)=uint16(e)
*_u8(a,uint32(c)+530)=uint8(i)
*_u16(a,uint32(c)+468)=uint16(e)
*_u16(a,uint32(c)+404)=uint16(e)
*_u16(a,uint32(c)+340)=uint16(e)
*_u16(a,uint32(c)+276)=uint16(e)
*_u8(a,uint32(c)+266)=uint8(i)
*_u16(a,uint32(c)+204)=uint16(e)
*_u16(a,uint32(c)+140)=uint16(e)
*_u16(a,uint32(c)+76)=uint16(e)
*_u16(a,uint32(c)+12)=uint16(e)
*_i32(a,uint32(c)+2048)=f
*_i32(a,uint32(c)+1984)=f
*_i32(a,uint32(c)+1920)=f
*_i32(a,uint32(c)+1856)=f
*_i32(a,uint32(c)+1852)=j
*_i32(a,uint32(c)+1784)=f
*_i32(a,uint32(c)+1720)=f
*_i32(a,uint32(c)+1656)=f
*_i32(a,uint32(c)+1592)=f
*_i32(a,uint32(c)+1588)=j
*_i32(a,uint32(c)+1520)=f
*_i32(a,uint32(c)+1456)=f
*_i32(a,uint32(c)+1392)=f
*_i32(a,uint32(c)+1328)=f
*_i32(a,uint32(c)+1324)=j
*_i32(a,uint32(c)+1256)=f
*_i32(a,uint32(c)+1192)=f
*_i32(a,uint32(c)+1128)=f
*_i32(a,uint32(c)+1064)=f
*_i32(a,uint32(c)+1060)=j
*_i32(a,uint32(c)+992)=f
*_i32(a,uint32(c)+928)=f
*_i32(a,uint32(c)+864)=f
*_i32(a,uint32(c)+800)=f
*_i32(a,uint32(c)+796)=j
*_i32(a,uint32(c)+728)=f
*_i32(a,uint32(c)+664)=f
*_i32(a,uint32(c)+600)=f
*_i32(a,uint32(c)+536)=f
*_i32(a,uint32(c)+532)=j
*_i32(a,uint32(c)+464)=f
*_i32(a,uint32(c)+400)=f
*_i32(a,uint32(c)+336)=f
*_i32(a,uint32(c)+272)=f
*_i32(a,uint32(c)+268)=j
*_i32(a,uint32(c)+200)=f
*_i32(a,uint32(c)+136)=f
*_i32(a,uint32(c)+72)=f
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=j
*_i32(a,uint32(c))=25857168
*_i32(a,uint32(d)+3388)=0
Fn32438(m,d+3392)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
z=0
*_u8(a,uint32(d)+uint32(_consts[279]))=uint8(z)
*_i32(a,uint32(k)+112)=d
if l1==z{goto i
}
ag= *_i32(a,uint32(l2))
if ag<=0{goto j
}
ak= *_i32(a,uint32(l1))
al= *_i32(a,uint32(ak)+4)
m.T0[al].(func(*base.Module,int32))(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:an= *_i32(a,uint32(l2))
if an<=0{goto b
}
d:A= *_i32(a,uint32(k)+112)
if A!=0{goto k
}
e: *_i32(a,uint32(k)+112)=0
goto b
f:d=Fn34278(m,4144)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d!=0{goto h
}
*_i32(a,uint32(l2))=7
*_i32(a,uint32(k)+112)=0
goto g
i:b=Fn34278(m,2436)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b!=0{goto l
}
ac= *_i32(a,uint32(l2))
if 0<ac{goto d
}
m:u= *_i32(a,uint32(d)+744)
if u!=0{goto n
}
o: *_i32(a,uint32(d)+744)=b
if b!=0{goto c
}
*_i32(a,uint32(l2))=7
goto d
l:g=2
*_u16(a,uint32(b)+1864)=uint16(g)
*_u16(a,uint32(b)+1800)=uint16(g)
*_u16(a,uint32(b)+1736)=uint16(g)
*_u16(a,uint32(b)+1672)=uint16(g)
*_u16(a,uint32(b)+1608)=uint16(g)
*_u16(a,uint32(b)+1544)=uint16(g)
*_u16(a,uint32(b)+1480)=uint16(g)
*_u16(a,uint32(b)+1416)=uint16(g)
*_u16(a,uint32(b)+1352)=uint16(g)
*_u16(a,uint32(b)+1288)=uint16(g)
*_u16(a,uint32(b)+1224)=uint16(g)
*_u16(a,uint32(b)+1160)=uint16(g)
*_u16(a,uint32(b)+1096)=uint16(g)
*_u16(a,uint32(b)+1032)=uint16(g)
*_u16(a,uint32(b)+968)=uint16(g)
*_u16(a,uint32(b)+904)=uint16(g)
*_u16(a,uint32(b)+840)=uint16(g)
*_u16(a,uint32(b)+776)=uint16(g)
*_u16(a,uint32(b)+712)=uint16(g)
*_u16(a,uint32(b)+648)=uint16(g)
*_u16(a,uint32(b)+584)=uint16(g)
*_u16(a,uint32(b)+520)=uint16(g)
*_u16(a,uint32(b)+456)=uint16(g)
*_u16(a,uint32(b)+392)=uint16(g)
*_u16(a,uint32(b)+328)=uint16(g)
*_u16(a,uint32(b)+264)=uint16(g)
*_u16(a,uint32(b)+200)=uint16(g)
*_u16(a,uint32(b)+136)=uint16(g)
*_u16(a,uint32(b)+72)=uint16(g)
*_u16(a,uint32(b)+8)=uint16(g)
h=26254004
*_i32(a,uint32(b)+1860)=h
*_i32(a,uint32(b)+1796)=h
*_i32(a,uint32(b)+1732)=h
*_i32(a,uint32(b)+1668)=h
*_i32(a,uint32(b)+1604)=h
*_i32(a,uint32(b)+1540)=h
*_i32(a,uint32(b)+1476)=h
*_i32(a,uint32(b)+1412)=h
*_i32(a,uint32(b)+1348)=h
*_i32(a,uint32(b)+1284)=h
*_i32(a,uint32(b)+1220)=h
*_i32(a,uint32(b)+1156)=h
*_i32(a,uint32(b)+1092)=h
*_i32(a,uint32(b)+1028)=h
*_i32(a,uint32(b)+964)=h
*_i32(a,uint32(b)+900)=h
*_i32(a,uint32(b)+836)=h
*_i32(a,uint32(b)+772)=h
*_i32(a,uint32(b)+708)=h
*_i32(a,uint32(b)+644)=h
*_i32(a,uint32(b)+580)=h
*_i32(a,uint32(b)+516)=h
*_i32(a,uint32(b)+452)=h
*_i32(a,uint32(b)+388)=h
*_i32(a,uint32(b)+324)=h
*_i32(a,uint32(b)+260)=h
*_i32(a,uint32(b)+196)=h
*_i32(a,uint32(b)+132)=h
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=25837984
R=Fn34399(m,b+1928)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn34399(m,b+1964)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn34399(m,b+2000)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(b)+2426)=0
n=2
*_u16(a,uint32(b)+2364)=uint16(n)
o=26254004
*_i32(a,uint32(b)+2360)=o
*_u16(a,uint32(b)+2300)=uint16(n)
*_i32(a,uint32(b)+2296)=o
*_u16(a,uint32(b)+2236)=uint16(n)
*_i32(a,uint32(b)+2232)=o
*_u16(a,uint32(b)+2172)=uint16(n)
*_i32(a,uint32(b)+2168)=o
*_u16(a,uint32(b)+2108)=uint16(n)
*_i32(a,uint32(b)+2104)=o
*_u16(a,uint32(b)+2044)=uint16(n)
*_i32(a,uint32(b)+2040)=o
t=0
*_i32(a,uint32(b)+2036)=t
*_u8(a,uint32(b)+2434)=uint8(t)
Fn31886(m,b,R,l2,1,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l2))
if Y<=0{goto m
}
Z= *_i32(a,uint32(b))
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32))(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
n:ad= *_i32(a,uint32(u))
ae= *_i32(a,uint32(ad)+4)
m.T0[ae].(func(*base.Module,int32))(m,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto o
j:v= *_i32(a,uint32(d)+744)
if v!=0{goto p
}
q: *_i32(a,uint32(d)+744)=l1
goto c
p:ah= *_i32(a,uint32(v))
ai= *_i32(a,uint32(ah)+4)
m.T0[ai].(func(*base.Module,int32))(m,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto q
k:ao=Fn31909(m,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn33742(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
goto e
}
func Fn32738(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,p,h,ae,af,a9,ba,ag,ah,ai,y,aj,ak,bb,z,K int32
var bc,bd,al,e,am,q,an,r,ao,A,be,bf,o,bg,ap,L int32
var N,aq,bh,B,ar,dd,de,C,as,df,dg,dh,bi,bj,bk,bl int32
var di,bm,at,O,dj,dk,s,P,bn,au,bo,bp,bq,br,bs,D int32
var av,bt,bu,dl,bv,bw,bx,aw,by,bz,bA,bB,ax,E,bC,bD int32
var ay,az,bE,bF,bG,bH,bI,aA,aB,bJ,aC,bK,bL,bM,aD,bN int32
var aE,aF,aG,aH,aI,aJ,bO,t,Q,j,R,bP,dm,S,T,dn int32
var aK,bQ,F,b,do,dp,bR,aL,dq,U,d,bS,bT,aM,V,aN int32
var bU,dr,bV,bW,bX,bY,c,k,W,u,aO,bZ,aP,aQ,b0,ds int32
var aR,b1,b2,b3,b4,b5,b6,f,g,b7,dt,b8,du,b9,dv,ca int32
var dw,cb,dx,cc,dy,cd,dz,ce,dA,X,cf,dB,dC,dD,dE,cg int32
var Y,Z,ch,ci,cj,aS,ck,dF,aT,cl,dG,dH,v,cm,cn,dI int32
var co,cp,dJ,cq,cr,dK,cs,ct,dL,cu,aa,cv,cw,cx,cy,cz int32
var cA,aU,cB,dM,cC,aV,cD,cE,cF,cG,G,aW,cH,H,I,aX int32
var cI,cJ,cK,w,cL,cM,cN,aY,cO,aZ,a0,dN,cP,cQ,cR,cS int32
var cT,cU,ab,l,n,cV,dO,cW,dP,cX,dQ,cY,dR,cZ,dS,c0 int32
var dT,c1,dU,ac,dV,c2,c3,dW,a1,dX,c4,a2,dY,ad,c5,c6 int32
var c7,dZ,c8,d0,d1,a3,a4,a5,c9,da,a6,d2,a7,db,dc,d3 int32
var d4,d5,d6,d7,d8,d9,x,J,ea,a8,eb int32
i=0
p=m.G0
h=p+ -64
m.G0=h
*_i32(a,uint32(h)+8)=i
ae=int32(*_u8(a,uint32(l1)))
if uint32((ae-48)&255)<10{ag=l1
ah=1
ai=i
y=i
aj=l1
goto g
}
af=0
switch ae-43{case 0:goto w
default:o=l1
bg=ae
ap=af
L=i
N=i
case 2:goto x
case 3:goto y
}
z:aq=1
*_i32(a,uint32(h)+8)=aq
if bg==0{J=aq
goto b
}
if L!=0{J=aq
goto b
}
bh=0
*_u16(a,uint32(l0)+8)=uint16(bh)
*_i64(a,uint32(l0))=1
B=bh
A:ar=int32(*_u8(a,uint32(o+B)))
dd=int32(*_u8(a,uint32(B)+uint32(_consts[280])))
if ar==dd{goto m
}
de=int32(*_u8(a,uint32(B)+uint32(_consts[281])))
if ar==de{goto m
}
C=0
B:as=int32(*_u8(a,uint32(o+C)))
df=int32(*_u8(a,uint32(C)+uint32(_consts[282])))
if as!=df{goto C
}
D:if as==0{goto n
}
C=C+1
goto B
d:m.G0=h- -64
return
h:eb= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(l2)+20)=eb|a8
goto d
b: *_i64(a,uint32(l0))=1
ea=32
*_u16(a,uint32(l0)+8)=uint16(ea)
a8=J
goto h
a:x= *_i32(a,uint32(h)+8)
if x==0{goto d
}
if x&221==0{a8=x
goto h
}
if x&1073741824==0{J=x
goto b
}
a8=x& -1073741825
goto h
o:dm=int32(*_u8(a,uint32(t)))
if dm!=48{F=t
b=Q
goto i
}
if uint32(j)<=uint32(t){F=t
b=Q
goto i
}
S=t
T=Q
E:dn=int32(*_u8(a,uint32(S)))
switch dn-46{case 0:aK=T
goto p
default:F=S
b=T
case 2:goto F
}
i:do= *_i32(a,uint32(l2))
if b<=do{goto G
}
if b<=49{goto H
}
bR=b
I:aL=Fn34278(m,bR)
a=m.M
dq=m.ExcPending
if dq!=0{goto j
}
if aL!=0{U=aL
d=aL
goto k
}
J=16
goto b
l: *_i32(a,uint32(h)+8)=0
bO=aE
t=aF
Q=aG
j=aH
R=aI
bP=aJ
goto o
J:if A==0{goto K
}
bv=1
*_i32(a,uint32(h)+8)=bv
if A|32!=101{J=bv
goto b
}
bw=1
bx=e+bw
aw=int32(*_u8(a,uint32(bx)))
by=base.B2i32(aw==45)|base.B2i32(aw==43)
if by!=0{goto L
}
bz=bw
M:bA=int32(*_u8(a,uint32(e+bz)))
if bA==0{goto a
}
if by!=0{goto N
}
bB=bx
O:ax=bA
E=bB+1
P:if ax&255!=48{goto Q
}
bC=int32(*_u8(a,uint32(E)))
if bC!=0{ax=bC
E=E+1
goto P
}
Q:bD=0
ay=int32(*_u8(a,uint32(E-1)))
if uint32((ay-58)&255)<246{goto R
}
az=bD
bE=ay
bF=0
S:bG=255
bH=bF*10+bE&bG-48
bI=az+1
aA=int32(*_u8(a,uint32(E+az)))
if 245<uint32((aA-58)&bG){az=bI
bE=aA
bF=bH
goto S
}
aB=bI
bJ=aA
aC=bH
T:if bJ&255!=0{goto a
}
bK=1999999998
if aB!=10{goto U
}
bL=aC
V:if 50<=base.I32_extend8_s(ax){goto W
}
bM=bL
X:if uint32(aB)<10{goto Y
}
aD=bM
Z:if aw==45{goto aa
}
bN=aD
ab:aE=bN
aF=q
aG=z
aH=K
aI=r
aJ=y
goto l
g:ak=l1
bb=ag
z=ah
K=aj
bc=ai
ac:al=ak
am=ak+1
an=bb
ao=bc
bd=al
e=am
q=an
r=ao
ad:A=int32(*_u8(a,uint32(e)))
if uint32((A-48)&255)<=9{goto ae
}
if A!=46{goto q
}
if r!=0{goto q
}
be=1
bf=bd+be
al=bf
am=e+be
an=q+base.B2i32(e==q)
ao=bf
bd=al
e=am
q=an
r=ao
goto ad
r:ag=ba
ah=af
ai=a9
y=i
aj=0
goto g
y:a9=l1
ba=l1+1
goto r
x:ag=l1+1
ah=af
ai=i
y=128
aj=0
goto g
w:a9=i
ba=l1+1
goto r
af:if K!=0{goto J
}
o=e
bg=A
ap=z
L=r
N=y
goto z
ae:ak=e
bb=q
z=z+1
K=e
bc=r
goto ac
q:goto af
ag:bi=32
bj=N|bi
*_u8(a,uint32(l0)+8)=uint8(bj)
bk=int32(*_u8(a,uint32(o)))
if bk|bi!=115{goto ah
}
bl=N|16
*_u8(a,uint32(l0)+8)=uint8(bl)
di=int32(*_u8(a,uint32(o)+1))
bm=di
at=bl
O=o+1
ai:if(bm|32)&255!=110{goto a
}
dj=int32(*_u8(a,uint32(O)+1))
if dj|32!=97{goto a
}
dk=int32(*_u8(a,uint32(O)+2))
if dk|32!=110{goto a
}
s=O+3
aj:P=int32(*_u8(a,uint32(s)))
if P!=48{goto ak
}
s=s+1
goto aj
al:dh=N|64
*_u8(a,uint32(l0)+8)=uint8(dh)
goto d
n:goto al
m:if ar==0{goto n
}
B=B+1
goto A
C:dg=int32(*_u8(a,uint32(C)+uint32(_consts[283])))
if as!=dg{goto ag
}
goto D
ah:bm=bk
at=bj
O=o
goto ai
ak:if P==0{goto d
}
if 246<=uint32((P-58)&255){goto am
}
bs=P
D=ap
av=0
an:if bs&255!=0{goto a
}
bt=0
bu= *_i32(a,uint32(l2))
if D<bu{aE=bt
aF=s
aG=D
aH=av
aI=L
aJ=at
goto l
}
dl=int32(*_u8(a,uint32(l2)+24))
if dl!=0{goto a
}
if D<=bu{aE=bt
aF=s
aG=D
aH=av
aI=L
aJ=at
goto l
}
goto a
am:bn=ap
au=s-1
ao:bo=1
bp=au+bo
bq=bn+bo
br=int32(*_u8(a,uint32(au+2)))
if 245<uint32((br-58)&255){bn=bq
au=bp
goto ao
}
bs=br
D=bq
av=bp
goto an
K:bO=0
t=q
Q=z
j=K
R=r
bP=y
goto o
L:bz=2
goto M
N:bB=e+2
goto O
R:aB=bD
bJ=ay
aC=0
goto T
U:bL=bK
goto V
W:bM=bK
goto X
Y:aD=aC
goto Z
aa:bN=0-aD
goto ab
ap:F=j
b=aK
goto i
p:bQ=S+1
if bQ!=j{S=bQ
T=aK
goto E
}
goto ap
F:aK=T-1
goto p
k:if uint32(R)<uint32(j){goto aq
}
bS=0
ar:if R!=0{goto as
}
bT=0
at:aM=bT+bO
if uint32(F)<=uint32(j){goto au
}
av: *_i32(a,uint32(l0)+4)=aM
*_u8(a,uint32(l0)+8)=uint8(bP)
*_i32(a,uint32(l0))=b
bX= *_i32(a,uint32(l2))
if bX<b{goto aw
}
d6= *_i32(a,uint32(l2)+8)
if d6-b<aM{goto ax
}
s: *_i32(a,uint32(h)+12)=0
ay:Fn32740(m,l0,l2,p+-52,p+-56)
a=m.M
d8=m.ExcPending
if d8!=0{goto j
}
az:if U==0{goto a
}
Fn34280(m,U)
a=m.M
d9=m.ExcPending
if d9!=0{goto j
}
goto a
G:U=0
d=l0+9
goto k
H:if b<46{U=0
d=p+ -48
goto k
}
dp=int32(*_u8(a,uint32(b)+uint32(_consts[284])))
bR=dp
goto I
j:return
aq:bS=R-j
goto ar
as:bT=bS
goto at
au:V=d
aN=j
aA:bU=int32(*_u8(a,uint32(aN)))
if bU!=46{goto aB
}
bV=V
aC:bW=aN-1
if uint32(F)<=uint32(bW){V=bV
aN=bW
goto aA
}
goto av
aB:dr=bU-48
*_u8(a,uint32(V))=uint8(dr)
bV=V+1
goto aC
aw:bY=0
*_i32(a,uint32(h)+12)=bY
c=p+ -52
k=p+ -56
W= *_i32(a,uint32(l2))
u=b-W
if u<=bY{goto aD
}
dD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dD+u
dE= *_i32(a,uint32(k))
*_i32(a,uint32(k))=dE|2048
cg=1
Y= *_i32(a,uint32(c))
if Y<=cg{goto aE
}
*_i32(a,uint32(c))=1
if W<0{goto e
}
Z=cg
aF:if u==1{G=d
aW=Z
cH=0
goto aG
}
ch=b+(W^ -1)
ci=3
cj=ch&ci
if uint32(ci)<=uint32(u-2){goto aH
}
cy=d
cz=Z
aI:cA=cj
aU=cy
cB=cz
aJ:dM=int32(*_u8(a,uint32(aU)))
if dM!=0{goto aK
}
aV=cB
aL:cD=1
cE=cA-cD
if cE!=0{cA=cE
aU=aU+cD
cB=aV
goto aJ
}
cF=aV
aM:cG=u-1
G=d+cG
aW=cF
cH=cG
aG:H=int32(*_u8(a,uint32(G)))
I=u-cH
aX=I-1
if aX==0{goto aN
}
c3=aX<<2
dW= *_i32(a,uint32(c3)+uint32(_consts[285]))
a1=int32(uint32(dW*int32(uint32(H)>>(uint(aX)%32)))>>17)
dX= *_i32(a,uint32(c3)+uint32(_consts[286]))
if a1*dX!=H{goto aO
}
c4=aW
aP:a2=int32(uint32(a1*6554)>>16)
dY=int32(*_u8(a,uint32(a2*-10+a1)+uint32(_consts[287])))
*_i32(a,uint32(c))=c4+dY
ad= *_i32(a,uint32(l2))
if ad<=0{goto t
}
*_u8(a,uint32(l0)+9)=uint8(a2)
*_i32(a,uint32(l0))=ad
c5=1-I
if ad-c5<=0{goto c
}
c6=1
c7=2
dZ= *_i32(a,uint32(c5<<(uint(c7)%32))+uint32(_consts[286]))
c8=I<<(uint(c7)%32)
d0= *_i32(a,uint32(c8)+uint32(_consts[286]))
d1= *_i32(a,uint32(c8)+uint32(_consts[285]))
a3=G+c6
a4=l0+9
a5=ad-c6
c9=a2
aQ:da=int32(*_u8(a,uint32(a3)))
a6=int32(uint32(int32(uint32(da)>>(uint(I)%32))*d1)>>17)
d2=(da-a6*d0)*dZ+c9
*_u8(a,uint32(a4))=uint8(d2)
if a5<=0{goto c
}
a7=1
db=a4+a7
*_u8(a,uint32(db))=uint8(a6)
dc=a5-a7
if 0<I+dc{a3=a3+a7
a4=db
a5=dc
c9=a6
goto aQ
}
c:d4= *_i32(a,uint32(c))
if d4==0{goto f
}
d5= *_i32(a,uint32(k))
*_i32(a,uint32(k))=d5|32
f:goto ay
aD:aO=l0+9
if d!=aO{goto aR
}
aS:dB= *_i32(a,uint32(c))
if dB==0{goto f
}
dC= *_i32(a,uint32(k))
*_i32(a,uint32(k))=dC|2080
goto f
aR:if b<=0{goto u
}
bZ=b&7
if bZ==0{goto aT
}
aP=d
aQ=aO
b0=bZ
aU:ds=int32(*_u8(a,uint32(aP)))
*_u8(a,uint32(aQ))=uint8(ds)
aR=1
b1=aP+aR
b2=aQ+aR
b3=b0-aR
if b3!=0{aP=b1
aQ=b2
b0=b3
goto aU
}
b4=b1
b5=b2
b6=b& -8
aV:if uint32(b)<8{goto u
}
f=b4
g=b5
b7=b6+8
aW:dt=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(g))=uint8(dt)
b8=1
du=int32(*_u8(a,uint32(f+b8)))
*_u8(a,uint32(g+b8))=uint8(du)
b9=2
dv=int32(*_u8(a,uint32(f+b9)))
*_u8(a,uint32(g+b9))=uint8(dv)
ca=3
dw=int32(*_u8(a,uint32(f+ca)))
*_u8(a,uint32(g+ca))=uint8(dw)
cb=4
dx=int32(*_u8(a,uint32(f+cb)))
*_u8(a,uint32(g+cb))=uint8(dx)
cc=5
dy=int32(*_u8(a,uint32(f+cc)))
*_u8(a,uint32(g+cc))=uint8(dy)
cd=6
dz=int32(*_u8(a,uint32(f+cd)))
*_u8(a,uint32(g+cd))=uint8(dz)
ce=7
dA=int32(*_u8(a,uint32(f+ce)))
*_u8(a,uint32(g+ce))=uint8(dA)
X=8
cf=b7-X
if X<cf{f=f+X
g=g+X
b7=cf
goto aW
}
u: *_i32(a,uint32(l0))=b
goto aS
aT:b4=d
b5=aO
b6=b
goto aV
aH:v=d
cm=Z
cn=ch& -4
aX:dI=int32(*_u8(a,uint32(v)))
if dI!=0{goto aY
}
cp=cm
aZ:dJ=int32(*_u8(a,uint32(v+1)))
if dJ!=0{goto a0
}
cr=cp
a1:dK=int32(*_u8(a,uint32(v+2)))
if dK!=0{goto a2
}
ct=cr
a3:dL=int32(*_u8(a,uint32(v+3)))
if dL!=0{goto a4
}
aa=ct
a5:cv=4
cw=v+cv
cx=cn-cv
if cx!=0{v=cw
cm=aa
cn=cx
goto aX
}
if cj==0{cF=aa
goto aM
}
cy=cw
cz=aa
goto aI
v: *_i32(a,uint32(l0))=1
dH=0
*_u8(a,uint32(l0)+9)=uint8(dH)
goto f
e:dG= *_i32(a,uint32(k))
*_i32(a,uint32(k))=dG|32
goto v
a6:if Y==1{goto e
}
if 0<b{goto a7
}
a8:if Y==0{goto v
}
goto e
aE:if W<0{goto a6
}
Z=Y
goto aF
a7:aS=d
ck=b+1
a9:dF=int32(*_u8(a,uint32(aS)))
if dF!=0{goto ba
}
aT=1
cl=ck-aT
if aT<cl{aS=aS+aT
ck=cl
goto a9
}
goto a8
ba: *_i32(a,uint32(c))=1
goto e
aY:co=1
*_i32(a,uint32(c))=co
cp=co
goto aZ
a0:cq=1
*_i32(a,uint32(c))=cq
cr=cq
goto a1
a2:cs=1
*_i32(a,uint32(c))=cs
ct=cs
goto a3
a4:cu=1
*_i32(a,uint32(c))=cu
aa=cu
goto a5
aK:cC=1
*_i32(a,uint32(c))=cC
aV=cC
goto aL
t: *_i32(a,uint32(l0))=1
d3=0
*_u8(a,uint32(l0)+9)=uint8(d3)
goto c
aN:if 5<=uint32(H){goto bb
}
if H==0{goto bc
}
cK=3
bd: *_i32(a,uint32(c))=cK
bc:w= *_i32(a,uint32(l2))
if w<=0{goto t
}
*_i32(a,uint32(l0))=w
cL=l0+9
cM=w&7
if cM==0{goto be
}
cN=G
aY=cL
cO=cM
bf:aZ=1
a0=cN+aZ
dN=int32(*_u8(a,uint32(a0)))
*_u8(a,uint32(aY))=uint8(dN)
cP=aY+aZ
cQ=cO-aZ
if cQ!=0{cN=a0
aY=cP
cO=cQ
goto bf
}
cR=a0
cS=cP
cT=w& -8
bg:if uint32(w)<8{goto c
}
cU=cT+8
ab=0
bh:l=cS+ab
n=cR+ab
cV=1
dO=int32(*_u8(a,uint32(n+cV)))
*_u8(a,uint32(l))=uint8(dO)
cW=2
dP=int32(*_u8(a,uint32(n+cW)))
*_u8(a,uint32(l+cV))=uint8(dP)
cX=3
dQ=int32(*_u8(a,uint32(n+cX)))
*_u8(a,uint32(l+cW))=uint8(dQ)
cY=4
dR=int32(*_u8(a,uint32(n+cY)))
*_u8(a,uint32(l+cX))=uint8(dR)
cZ=5
dS=int32(*_u8(a,uint32(n+cZ)))
*_u8(a,uint32(l+cY))=uint8(dS)
c0=6
dT=int32(*_u8(a,uint32(n+c0)))
*_u8(a,uint32(l+cZ))=uint8(dT)
c1=7
dU=int32(*_u8(a,uint32(n+c1)))
*_u8(a,uint32(l+c0))=uint8(dU)
ac=8
dV=int32(*_u8(a,uint32(n+ac)))
*_u8(a,uint32(l+c1))=uint8(dV)
c2=cU-ac
if ac<c2{cU=c2
ab=ab+ac
goto bh
}
goto c
bb:cI=5
if H!=cI{goto bi
}
cJ=aW+cI
bj:cK=cJ
goto bd
bi:cJ=7
goto bj
be:cR=G
cS=cL
cT=w
goto bg
aO:c4=1
goto aP
ax:d7= *_i32(a,uint32(l2)+4)
if aM-1<=d7-bX{goto az
}
goto s
goto s
}
func Fn34452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ar,bt,bu,bv,d,bw,K,as,at,au,w,av,L,N,aw,O int32
var bx,by,ax,P,ay,Q,R,az,bz,S,T,U,x,V,bA,bB int32
var aA,aB,W,X,Y,Z,aC,aa,aD,bC,aE,bD,bE,aF,p,bF int32
var bG,bH,bI,bJ,ab,ac,bK,bL,bM,aG,ad,n,q,r,aH,e int32
var aI,bN,g,bO,ae,bP,y,aJ,aK,bQ,bR,af,bS,z,aL,aM int32
var bT,A,ag,aN,bU,aO,bV,bW,bX,bY,aP,bZ,b0,aQ,b1,b2 int32
var b3,b4,aR,b5,aS,b6,b7,b8,b9,ca,s,cb,cc,c,aT,cd int32
var h,ce,ah,cf,B,aU,aV,cg,ch,ai,ci,C,aW,aX,cj,aY int32
var aj,D,ck,cl,aZ,t,cm,ak,cn,E,a0,a1,co,cp,cq,a2 int32
var cr,cs,ct,cu,a3,cv,a4,cw,cx,cy,cz,cA,u,cB,cC,a5 int32
var cD,i,cE,al,cF,F,a6,a7,cG,a8,a9,j,b,cH,f,cI int32
var cJ,am,cK,G,ba,bb,cL,an,cM,bc,ao,bd,be,cN,bf,cO int32
var cP,bg,ap,cQ,cR,cS,cT,k,cU,H,cV,cW,cX,cY,cZ,o int32
var I,bh,c0,c1,aq,c2,J,bi,bj,c3,bk,bl,bm,c4,c5,c6 int32
var c7,bn,c8,c9,da,db,bo,dc,bp,dd,de,df,dg,dh,v,di int32
var dj,dk,bq,br,bs,l int32
_,_,_,_,_,_=bZ,cb,cp,cB,c6,di
ar=0
bt=m.G0
bu=m.G4
if bt-bu<65536{goto s
}
bv=m.G0
d=bv-208
m.G0=d
bw= *_i32(a,uint32(l7))
if 0<bw{l=ar
goto b
}
K=1
as=0
at= *_i32(a,uint32(l1))
if at!=0{goto t
}
az= *_i32(a,uint32(l1)+16)
if az<=0{goto u
}
bz= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l3)+4)
T=az
U=as
v:x=int32(uint32(T+U)>>1)
V= *_i32(a,uint32(bz+x<<2))
if 0<=V{goto w
}
bB= *_i32(a,uint32(S)+12)
aA=bB+V&2147483647
x:aB=Fn37990(m,l2,aA)
a=m.M
if aB<0{goto y
}
if aB==0{Y=x
Z=S
goto j
}
W=T
X=x+1
z:if X<W{T=W
U=X
goto v
}
p=0
c:if p==0{l=K
goto b
}
bF= *_i32(a,uint32(l3))
bG= *_i32(a,uint32(bF)+32)
bH=m.T0[bG].(func(*base.Module,int32,int32,int32)int32)(m,l3,l6,l7)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l7))
if 0<bJ{goto A
}
ab= *_i32(a,uint32(l6))
if ab==0{l=K
goto b
}
if ab<=0{goto k
}
ac=Fn34278(m,ab*12)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if ac==0{goto k
}
bL= *_i32(a,uint32(l5))
Fn34280(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l5))=ac
aG= *_i32(a,uint32(l6))
if aG<=0{bs=aG
goto l
}
ad=l0+60
n=l0+4
q=ac
r=bH
aH=ar
B:e=d+140
aI= *_i32(a,uint32(r))
bN=m.G0
g=bN-32
m.G0=g
switch aI{case 0:goto C
case 1:goto D
default:}
A=base.I32_rem_u_s(aI&16777215,int32(19683))
ag=27
aN=base.I32_div_u_s(A,ag)
bU=base.I32_rem_u_s(aN,ag)
aO=96
bV=bU|aO
*_u8(a,uint32(g)+22)=uint8(bV)
bW=A-aN*ag|aO
*_u8(a,uint32(g)+21)=uint8(bW)
if 729<=uint32(A){goto E
}
aP=2
F:bZ=Fn35512(m,e,g+21,aP)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
m:m.G0=g+32
aQ= -1
b1= *_i32(a,uint32(l7))
if 0<b1{s=aQ
goto d
}
b2=int32(*_u8(a,uint32(l0)+108))
if b2==1{goto G
}
b3=Fn35554(m,d+140)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aR=Fn35250(m,n,b3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if aR!=0{s=aR
goto d
}
aS=Fn34459(m,ad,d+140)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if aS==0{goto H
}
b7=Fn35554(m,aS)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn34435(m,n,b7,l7)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
s=b9
d: *_i32(a,uint32(q))=s
cb=Fn35521(m,d+140)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
c=d+76
aT= *_i32(a,uint32(r))
cd=m.G0
h=cd-32
m.G0=h
switch aT{case 0:goto I
case 1:goto J
default:}
aY=int32(uint32(aT)>>24)
aj=0
if 212<uint32(aY){t=aj
goto g
}
D= *_i32(a,uint32(aY<<2)+uint32(_consts[288]))
if D==0{t=aj
goto g
}
ck=int32(*_i8(a,uint32(D)+uint32(_consts[289])))
if ck<=0{t=aj
goto g
}
cl=int32(*_u8(a,uint32(D)+uint32(_consts[290])))
if cl!=0{goto K
}
aZ=0
L:t=aZ
g:if t==0{goto M
}
cp=Fn35512(m,c,t,4)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
h:m.G0=h+32
a2= -1
cr= *_i32(a,uint32(l7))
if 0<cr{u=a2
goto e
}
cs=int32(*_u8(a,uint32(l0)+108))
if cs==1{goto N
}
ct=Fn35554(m,d+76)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
a3=Fn35250(m,n,ct)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if a3!=0{u=a3
goto e
}
a4=Fn34459(m,ad,d+76)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if a4==0{goto O
}
cx=Fn35554(m,a4)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn34435(m,n,cx,l7)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
u=cz
e: *_i32(a,uint32(q+4))=u
cB=Fn35521(m,d+76)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a5= *_i32(a,uint32(r))
if 2<=uint32(a5){goto P
}
Q: *_i32(a,uint32(d)+204)=25898130
i=d+12
cE=8
*_u16(a,uint32(i)+4)=uint16(cE)
*_i32(a,uint32(i))=26254004
al= *_i32(a,uint32(d+204))
if al==0{goto R
}
F=Fn35766(m,al)
a=m.M
a6=int32(*_u16(a,uint32(i)+4))
if F<=1023{goto S
}
*_i32(a,uint32(i)+8)=F
a7=a6| -32
T: *_i32(a,uint32(i)+16)=al
*_u16(a,uint32(i)+4)=uint16(a7)
*_i32(a,uint32(i)+12)=F+1
U:cG= *_i32(a,uint32(d)+204)
*_i32(a,uint32(d)+8)=cG
n:bn= -1
c8= *_i32(a,uint32(l7))
if 0<c8{v=bn
goto f
}
c9=int32(*_u8(a,uint32(l0)+108))
if c9==1{goto V
}
da=Fn35554(m,d+12)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
bo=Fn35250(m,n,da)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bo!=0{v=bo
goto f
}
bp=Fn34459(m,ad,d+12)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if bp==0{goto W
}
de=Fn35554(m,bp)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=Fn34435(m,n,de,l7)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
v=dg
f: *_i32(a,uint32(q+8))=v
di=Fn35521(m,d+12)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(l7))
if dk<=0{goto X
}
l=0
b:m.G0=d+208
return l
s:base.Wasm_trap_unreachable()
for{}
j:aC= *_i32(a,uint32(l1)+8)
if aC!=0{goto Y
}
bD= *_i32(a,uint32(l1)+12)
bE= *_i32(a,uint32(bD+Y<<2))
aF=bE
Z: *_i32(a,uint32(l3)+12)=aF
p=1
goto c
t:au= *_i32(a,uint32(l1)+16)
if au<=0{goto aa
}
w= *_i32(a,uint32(l3)+4)
av= *_i32(a,uint32(w)+20)
L=au
N=as
ab:aw=L+N
O=int32(*_u16(a,uint32(at+aw&-2)))
if O<av{goto ac
}
by= *_i32(a,uint32(w)+12)
ax=by+O+(0-av)
ad:P=int32(uint32(aw)>>1)
ay=Fn37990(m,l2,ax)
a=m.M
if ay<0{goto ae
}
if ay==0{Y=P
Z=w
goto j
}
Q=L
R=P+1
af:if R<Q{L=Q
N=R
goto ab
}
p=0
goto c
aa:p=0
goto c
ac:bx= *_i32(a,uint32(w)+4)
ax=bx+O
goto ad
ae:Q=P
R=N
goto af
u:p=0
goto c
w:bA= *_i32(a,uint32(S)+4)
aA=bA+V
goto x
y:W=x
X=U
goto z
Y:aa=int32(*_u16(a,uint32(aC+Y<<1)))
aD= *_i32(a,uint32(Z)+32)
if aD<=aa{goto ag
}
aE=aa
ah:aF=aE|1610612736
goto Z
ag:bC= *_i32(a,uint32(Z)+28)
aE=bC+(aa-aD)
goto ah
a:return 0
A:l=0
goto b
l: *_i32(a,uint32(l6))=bs*3
l=K
goto b
k: *_i32(a,uint32(l7))=7
l=0
goto b
D: *_i32(a,uint32(g)+24)=25898132
bR=8
*_u16(a,uint32(e)+4)=uint16(bR)
*_i32(a,uint32(e))=26254004
af= *_i32(a,uint32(g+24))
if af==0{goto ai
}
z=Fn35766(m,af)
a=m.M
aL=int32(*_u16(a,uint32(e)+4))
if z<=1023{goto aj
}
*_i32(a,uint32(e)+8)=z
aM=aL| -32
ak: *_i32(a,uint32(e)+16)=af
*_u16(a,uint32(e)+4)=uint16(aM)
*_i32(a,uint32(e)+12)=z+1
al:bT= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+16)=bT
goto m
C: *_i32(a,uint32(g)+28)=25898130
bO=8
*_u16(a,uint32(e)+4)=uint16(bO)
*_i32(a,uint32(e))=26254004
ae= *_i32(a,uint32(g+28))
if ae==0{goto am
}
y=Fn35766(m,ae)
a=m.M
aJ=int32(*_u16(a,uint32(e)+4))
if y<=1023{goto an
}
*_i32(a,uint32(e)+8)=y
aK=aJ| -32
ao: *_i32(a,uint32(e)+16)=ae
*_u16(a,uint32(e)+4)=uint16(aK)
*_i32(a,uint32(e)+12)=y+1
ap:bQ= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+12)=bQ
goto m
am:bP=2
*_u16(a,uint32(e)+4)=uint16(bP)
goto ap
an:aK=aJ&31|y<<5
goto ao
ai:bS=2
*_u16(a,uint32(e)+4)=uint16(bS)
goto al
aj:aM=aL&31|z<<5
goto ak
E:bX=base.I32_div_u_s(A,int32(729))
bY=bX+96
*_u8(a,uint32(g)+23)=uint8(bY)
aP=3
goto F
G: *_i32(a,uint32(l7))=30
s=aQ
goto d
H: *_i32(a,uint32(l7))=7
s= -1
goto d
J: *_i32(a,uint32(h)+24)=25898142
ch=8
*_u16(a,uint32(c)+4)=uint16(ch)
*_i32(a,uint32(c))=26254004
ai= *_i32(a,uint32(h+24))
if ai==0{goto aq
}
C=Fn35766(m,ai)
a=m.M
aW=int32(*_u16(a,uint32(c)+4))
if C<=1023{goto ar
}
*_i32(a,uint32(c)+8)=C
aX=aW| -32
as: *_i32(a,uint32(c)+16)=ai
*_u16(a,uint32(c)+4)=uint16(aX)
*_i32(a,uint32(c)+12)=C+1
at:cj= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+16)=cj
goto h
I: *_i32(a,uint32(h)+28)=25898130
ce=8
*_u16(a,uint32(c)+4)=uint16(ce)
*_i32(a,uint32(c))=26254004
ah= *_i32(a,uint32(h+28))
if ah==0{goto au
}
B=Fn35766(m,ah)
a=m.M
aU=int32(*_u16(a,uint32(c)+4))
if B<=1023{goto av
}
*_i32(a,uint32(c)+8)=B
aV=aU| -32
aw: *_i32(a,uint32(c)+16)=ah
*_u16(a,uint32(c)+4)=uint16(aV)
*_i32(a,uint32(c)+12)=B+1
ax:cg= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+12)=cg
goto h
au:cf=2
*_u16(a,uint32(c)+4)=uint16(cf)
goto ax
av:aV=aU&31|B<<5
goto aw
aq:ci=2
*_u16(a,uint32(c)+4)=uint16(ci)
goto at
ar:aX=aW&31|C<<5
goto as
K:aZ=D+25958449
goto L
M: *_i32(a,uint32(h)+20)=25898130
cm=8
*_u16(a,uint32(c)+4)=uint16(cm)
*_i32(a,uint32(c))=26254004
ak= *_i32(a,uint32(h+20))
if ak==0{goto ay
}
E=Fn35766(m,ak)
a=m.M
a0=int32(*_u16(a,uint32(c)+4))
if E<=1023{goto az
}
*_i32(a,uint32(c)+8)=E
a1=a0| -32
aA: *_i32(a,uint32(c)+16)=ak
*_u16(a,uint32(c)+4)=uint16(a1)
*_i32(a,uint32(c)+12)=E+1
aB:co= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+8)=co
goto h
ay:cn=2
*_u16(a,uint32(c)+4)=uint16(cn)
goto aB
az:a1=a0&31|E<<5
goto aA
N: *_i32(a,uint32(l7))=30
u=a2
goto e
O: *_i32(a,uint32(l7))=7
u= -1
goto e
aC:a8=a5&16777215
a9=base.I32_div_u_s(a8,int32(19683))
if uint32(a8)<14348907{goto aD
}
j=a9-729
aE:if uint32(j)<=26{goto aF
}
bk=27
bl=base.I32_div_u_s(j&65535,bk)
bm=64
c4=bl|bm
*_u8(a,uint32(d)+205)=uint8(c4)
c5=j-bl*bk|bm
*_u8(a,uint32(d)+204)=uint8(c5)
c6=Fn35512(m,d+12,d+204,2)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto n
P:cD= *_i32(a,uint32(l7))
if cD<=0{goto aC
}
goto Q
R:cF=2
*_u16(a,uint32(i)+4)=uint16(cF)
goto U
S:a7=a6&31|F<<5
goto T
aD:j=a9
goto aE
aF:b=d+12
cH=m.G0
f=cH-32
m.G0=f
cI= *_i32(a,uint32(l7))
if 0<cI{goto aG
}
an=0
if j<an{ap=an
goto o
}
cM= *_i32(a,uint32(l4)+8)
if cM<=j{ap=an
goto o
}
bc= *_i32(a,uint32(l4))
if bc!=0{goto aH
}
cO= *_i32(a,uint32(l4)+4)
cP= *_i32(a,uint32(cO+j<<2))
bg=cP
aI: *_i32(a,uint32(l3)+12)=bg
ap=1
o:if ap!=0{goto aJ
}
*_i32(a,uint32(l7))=2
*_i32(a,uint32(f)+16)=25898130
c1=8
*_u16(a,uint32(b)+4)=uint16(c1)
*_i32(a,uint32(b))=26254004
aq= *_i32(a,uint32(f+16))
if aq==0{goto aK
}
J=Fn35766(m,aq)
a=m.M
bi=int32(*_u16(a,uint32(b)+4))
if J<=1023{goto aL
}
*_i32(a,uint32(b)+8)=J
bj=bi| -32
aM: *_i32(a,uint32(b)+16)=aq
*_u16(a,uint32(b)+4)=uint16(bj)
*_i32(a,uint32(b)+12)=J+1
aN:c3= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+4)=c3
p:m.G0=f+32
goto n
aG: *_i32(a,uint32(f)+20)=25898130
cJ=8
*_u16(a,uint32(b)+4)=uint16(cJ)
*_i32(a,uint32(b))=26254004
am= *_i32(a,uint32(f+20))
if am==0{goto aO
}
G=Fn35766(m,am)
a=m.M
ba=int32(*_u16(a,uint32(b)+4))
if G<=1023{goto aP
}
*_i32(a,uint32(b)+8)=G
bb=ba| -32
aQ: *_i32(a,uint32(b)+16)=am
*_u16(a,uint32(b)+4)=uint16(bb)
*_i32(a,uint32(b)+12)=G+1
aR:cL= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+12)=cL
goto p
aO:cK=2
*_u16(a,uint32(b)+4)=uint16(cK)
goto aR
aP:bb=ba&31|G<<5
goto aQ
aH:ao=int32(*_u16(a,uint32(bc+j<<1)))
bd= *_i32(a,uint32(l3)+4)
be= *_i32(a,uint32(bd)+32)
if be<=ao{goto aS
}
bf=ao
aT:bg=bf|1610612736
goto aI
aS:cN= *_i32(a,uint32(bd)+28)
bf=cN+(ao-be)
goto aT
aJ: *_i32(a,uint32(f)+28)=0
cQ= *_i32(a,uint32(l3))
cR= *_i32(a,uint32(cQ)+16)
cS=m.T0[cR].(func(*base.Module,int32,int32,int32)int32)(m,l3,f+28,l7)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(f)+24)=cS
k= *_i32(a,uint32(f)+28)
cU=8
*_u16(a,uint32(b)+4)=uint16(cU)
*_i32(a,uint32(b))=26254004
H= *_i32(a,uint32(f+24))
if H==0{goto aU
}
if k< -1{goto i
}
if 0&base.B2i32(k== -1)!=0{goto i
}
if k== -1{goto aV
}
cW=int32(*_u16(a,uint32(H+k<<1)))
if cW!=0{goto i
}
o=k
I=8
q:if o<=1023{goto aW
}
*_i32(a,uint32(b)+8)=o
bh=I| -32
aX: *_i32(a,uint32(b)+16)=H
*_u16(a,uint32(b)+4)=uint16(bh)
*_i32(a,uint32(b)+12)=o+1
r:c0= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+8)=c0
goto p
aU:cV=2
*_u16(a,uint32(b)+4)=uint16(cV)
goto r
aV:if k!= -1{o=k
I=8
goto q
}
cY=Fn35766(m,H)
a=m.M
cZ=int32(*_u16(a,uint32(b)+4))
o=cY
I=cZ
goto q
i:cX=1
*_u16(a,uint32(b)+4)=uint16(cX)
*_i64(a,uint32(b)+12)=0
goto r
aW:bh=I&31|o<<5
goto aX
aK:c2=2
*_u16(a,uint32(b)+4)=uint16(c2)
goto aN
aL:bj=bi&31|J<<5
goto aM
V: *_i32(a,uint32(l7))=30
v=bn
goto f
W: *_i32(a,uint32(l7))=7
v= -1
goto f
X:bq=aH+1
br= *_i32(a,uint32(l6))
if br<=bq{bs=br
goto l
}
q=q+12
r=r+4
aH=bq
goto B
}
func Fn36198(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aG,aH,aI,b,H,l,I,aJ,n,aK,J,K,o,L,p,aL int32
var N,aM,O,P,aN,aO,aP,q,aQ,Q,aR,R,aS,S,aT,T int32
var U,r,aU,s,aV,V,W,aW,aX,aY,aZ,e,a0,t,a1,X int32
var a2,a3,k,a4,Y,u,j,a5,Z,v,aa,ab,ac,g,ad,w int32
var a6,ae,af,ag,a7,ah,a8,ai,x,a9,ba,aj,h,bb,ak,y int32
var al,bc,am,an,bd,i,be,z,ao,bf,ap,A,aq,ar,bg,B int32
var bh,as,C,bi,at,au,av,bj,aw,ax,D,bk,f,E,ay,bl int32
var bm,az,F,bn,aA,bo,bp,bq,aB,G,br,aC,bs,bt,aD,bu int32
var aE,d,bv,aF,c,bw int32
aG=m.G0
aH=m.G4
if aG-aH<65536{goto l
}
aI=m.G0
m.G0=aI-32
b=l0
m:H= *_i32(a,uint32(b))
if H!=5{goto n
}
ah= *_i32(a,uint32(b)+16)
if ah==1{goto o
}
ai= *_i32(a,uint32(b)+12)
if ai==0{goto p
}
x=Fn36198(m,ai,l1,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
if x<0{goto q
}
ba= *_i32(a,uint32(b)+16)
aj=ba
h=x
r:switch aj{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:d= -6
}
b:c=d
a:bw=m.G0
m.G0=bw+32
return c
l:base.Wasm_trap_unreachable()
for{}
f:bv= *_i32(a,uint32(b)+40)
if bv!=0{goto w
}
aF=0
x:c=aF
goto a
g:c=h+5
goto a
h:c=1
goto a
y:bt= *_i32(a,uint32(b)+12)
switch bt{case 0,1,2:goto h
case 3:goto z
default:d= -6
goto b
}
A:ax= *_i32(a,uint32(b)+12)
if ax==0{goto B
}
D=Fn36198(m,ax,l1,l2)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if D<0{d=D
goto b
}
f=D
C:E=1
ay= *_i32(a,uint32(b)+16)
if base.I32_popcnt(ay)!=E{d=E
goto b
}
switch base.I32_ctz(ay){case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
default:d=E
goto b
}
t:c=0
goto a
H:d= -6
goto b
n:switch H{case 0:goto I
case 1,2,3,9:goto h
case 4:default:goto H
case 6:goto A
case 7:goto J
case 8:goto K
case 10:goto y
}
aX= *_i32(a,uint32(b)+28)
aY= *_i32(a,uint32(b)+20)
aZ= *_i32(a,uint32(b)+12)
e=Fn36198(m,aZ,l1,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
if e<0{goto L
}
if e==0{d=0
goto b
}
t= *_i32(a,uint32(b)+24)
if t==0{goto d
}
a1= *_i32(a,uint32(b)+20)
if a1!= -1{goto d
}
X= *_i32(a,uint32(b)+12)
a2= *_i32(a,uint32(X))
if a2!=2{goto d
}
a3= *_i32(a,uint32(X)+12)
if a3!= -1{goto d
}
k= *_i32(a,uint32(b)+16)
if 2<=k{goto M
}
N:c=k*e+1
goto a
I:aN=int32(*_u8(a,uint32(b)+20))
if aN&1!=0{goto O
}
q= *_i32(a,uint32(b)+12)
aQ= *_i32(a,uint32(b)+16)
if uint32(aQ)<=uint32(q){goto P
}
Q= *_i32(a,uint32(l1)+68)
aR= *_i32(a,uint32(Q))
R=m.T0[aR].(func(*base.Module,int32)int32)(m,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
S=q+R
aT= *_i32(a,uint32(b)+16)
if uint32(aT)<=uint32(S){goto Q
}
T=R
U=0
r=S
R:aU= *_i32(a,uint32(Q))
s=m.T0[aU].(func(*base.Module,int32)int32)(m,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
V=U+base.B2i32(s!=T)
W=r+s
aW= *_i32(a,uint32(b)+16)
if uint32(W)<uint32(aW){T=s
U=V
r=W
goto R
}
c=V+1
goto a
K:o=b
L= -2
p=0
S:aL= *_i32(a,uint32(o)+12)
N=Fn36198(m,aL,l1,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
O=L+2
P= *_i32(a,uint32(o)+16)
if P!=0{o=P
L=O
p=N+p
goto S
}
c=N+p+O
goto a
J:l=b
I=0
T:aJ= *_i32(a,uint32(l)+12)
n=Fn36198(m,aJ,l1,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
if n<0{goto U
}
J=I+n
K= *_i32(a,uint32(l)+16)
if K!=0{l=K
I=J
goto T
}
d=J
goto b
c:return 0
U:c=n
goto a
O:aO= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(b)+12)
c=base.B2i32(uint32(aP)<uint32(aO))
goto a
P:c=0
goto a
Q:c=1
goto a
L:c=e
goto a
d:Y=e+2
if aX!=0{goto V
}
u=e
W:if aY== -1{goto X
}
g= *_i32(a,uint32(b)+20)
if g==0{goto f
}
if t==0{ag=g
goto i
}
ad=1
w=e+ad
if g!=ad{goto Y
}
Z:ae= *_i32(a,uint32(b)+16)
c=(g-ae)*w+ae*e
goto a
M:a4=base.I32_div_u_s(int32(-1),k)
if 10<uint32(k*e){goto d
}
if uint32(a4)<=uint32(e){goto d
}
goto N
V:u=Y
goto W
e:c=u+2
goto a
i:if ag!=1{goto e
}
a7= *_i32(a,uint32(b)+16)
if a7==0{d=Y
goto b
}
goto e
j:af= *_i32(a,uint32(b)+20)
if af==0{goto f
}
if t!=0{goto e
}
ag=af
goto i
X:j= *_i32(a,uint32(b)+16)
if j<=1{goto aa
}
a5=base.I32_div_u_s(int32(-1),j)
Z=j*e
if 10<uint32(Z){goto j
}
if uint32(a5)<=uint32(e){goto j
}
v=Z
ab:aa=1
if j==aa{goto ac
}
ab=v
ad:if 10<uint32(e){goto ae
}
ac=v
af:c=u+ac+2
goto a
aa:v=j*e
goto ab
ac:ab=aa
goto ad
ae:ac=ab
goto af
Y:a6=base.I32_div_u_s(int32(-1),g)
if 10<uint32(g*w){goto e
}
if uint32(a6)<=uint32(w){goto e
}
goto Z
o:a8= *_i32(a,uint32(b)+12)
b=a8
goto m
p:aj=ah
h=0
goto r
q:c=x
goto a
v:aq= *_i32(a,uint32(b)+24)
ar= *_i32(a,uint32(b)+20)
bg= *_i32(a,uint32(b)+12)
B=Fn36198(m,bg,l1,l2)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
if B<0{d=B
goto b
}
as=B+3
if ar!=0{goto ag
}
at=as
ah:au=at+2
if aq==0{d=au
goto b
}
av=Fn36198(m,aq,l1,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto c
}
if 0<=av{goto ai
}
aw=0
aj:c=aw+av
goto a
u:bc=int32(*_u8(a,uint32(b)+4))
if bc&32!=0{goto ak
}
c=h+2
goto a
s:bb= *_i32(a,uint32(b)+4)
ak=bb&128
y= *_i32(a,uint32(b)+20)
if y!=0{goto al
}
if ak!=0{c=h+3
goto a
}
al:if ak==0{c=h+2
goto a
}
al= *_i32(a,uint32(l1)+52)
if uint32(y-1)<=30{goto am
}
if al&1==0{goto g
}
an:c=h+5
goto a
am:if int32(uint32(al)>>(uint(y)%32))&1!=0{goto an
}
goto g
ak:am=0
an= *_i32(a,uint32(b)+12)
bd= *_i32(a,uint32(an)+12)
i=Fn36198(m,bd,l1,l2)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
if i<0{goto ao
}
if i==0{A=am
goto k
}
z= *_i32(a,uint32(an)+16)
if z==0{A=am
goto k
}
ao= -201
bf=base.I32_div_u_s(int32(2147483647),i)
if bf<=z{d=ao
goto b
}
ap=i*z
if ap<0{d=ao
goto b
}
A=ap
k:c=i+A+3
goto a
ao:c=i
goto a
ag:C=Fn36198(m,ar,l1,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto c
}
if C<0{d=C
goto b
}
at=as+C
goto ah
ai:aw=au
goto aj
B:f=0
goto C
G:bp= *_i32(a,uint32(b)+20)
bq= *_i32(a,uint32(b)+24)
if bp==bq{goto ap
}
aB= *_i32(a,uint32(b)+32)
if aB!=0{goto aq
}
aC=f+14
ar:bs= *_i32(a,uint32(l2)+160)
c=aC+int32(uint32(bs)>>1)&2
goto a
F:bl= *_i32(a,uint32(b)+20)
bm= *_i32(a,uint32(b)+24)
if bl==bm{goto as
}
az= *_i32(a,uint32(b)+32)
if az!=0{goto at
}
aA=f+12
au:bo= *_i32(a,uint32(l2)+160)
c=aA+int32(uint32(bo)>>1)&2
goto a
E:c=f+5
goto a
D:c=f+2
goto a
as:c=f+3
goto a
at:F=Fn36198(m,az,l1,l2)
a=m.M
bn=m.ExcPending
if bn!=0{goto c
}
if F<0{d=F
goto b
}
aA=F+f+13
goto au
ap:c=f+6
goto a
aq:G=Fn36198(m,aB,l1,l2)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if G<0{d=G
goto b
}
aC=G+f+15
goto ar
z:aD=1
bu= *_i32(a,uint32(b)+16)
if uint32(aD)<uint32(bu){goto av
}
aE=aD
aw:c=aE
goto a
av:aE= -6
goto aw
w:aF=e+1
goto x
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
